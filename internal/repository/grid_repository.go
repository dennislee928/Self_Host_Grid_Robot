package repository

import (
	"fmt"

	"github.com/dennislee/grid-trading-bot/internal/model"
	"gorm.io/gorm"
)

// GridRepository 網格資料存取層
type GridRepository struct {
	db *gorm.DB
}

// NewGridRepository 建立新的網格資料倉庫
func NewGridRepository(db *gorm.DB) *GridRepository {
	return &GridRepository{db: db}
}

// CreateConfig 建立網格配置
func (r *GridRepository) CreateConfig(config *model.GridConfig) error {
	return r.db.Create(config).Error
}

// GetConfig 根據 ID 獲取網格配置
func (r *GridRepository) GetConfig(id uint) (*model.GridConfig, error) {
	var config model.GridConfig
	err := r.db.Preload("TradingPair").First(&config, id).Error
	if err != nil {
		return nil, fmt.Errorf("get grid config failed: %w", err)
	}
	return &config, nil
}

// UpdateConfig 更新網格配置
func (r *GridRepository) UpdateConfig(config *model.GridConfig) error {
	return r.db.Save(config).Error
}

// GetActiveConfigs 獲取所有啟用的網格配置
func (r *GridRepository) GetActiveConfigs() ([]*model.GridConfig, error) {
	var configs []*model.GridConfig
	err := r.db.Where("status = ?", "active").Preload("TradingPair").Find(&configs).Error
	return configs, err
}

// CreateOrder 建立網格訂單
func (r *GridRepository) CreateOrder(order *model.GridOrder) error {
	return r.db.Create(order).Error
}

// GetOrder 根據 ID 獲取訂單
func (r *GridRepository) GetOrder(id uint) (*model.GridOrder, error) {
	var order model.GridOrder
	err := r.db.First(&order, id).Error
	if err != nil {
		return nil, fmt.Errorf("get order failed: %w", err)
	}
	return &order, nil
}

// UpdateOrder 更新訂單
func (r *GridRepository) UpdateOrder(order *model.GridOrder) error {
	return r.db.Save(order).Error
}

// GetPendingOrders 獲取指定網格的待處理訂單
func (r *GridRepository) GetPendingOrders(gridConfigID uint) ([]*model.GridOrder, error) {
	var orders []*model.GridOrder
	err := r.db.Where("grid_config_id = ? AND status = ?", gridConfigID, "pending").
		Find(&orders).Error
	return orders, err
}

// GetFilledOrders 獲取指定網格的已成交訂單
func (r *GridRepository) GetFilledOrders(gridConfigID uint) ([]*model.GridOrder, error) {
	var orders []*model.GridOrder
	err := r.db.Where("grid_config_id = ? AND status = ?", gridConfigID, "filled").
		Order("filled_at DESC").
		Find(&orders).Error
	return orders, err
}

// CreateTradeHistory 建立交易歷史記錄
func (r *GridRepository) CreateTradeHistory(trade *model.TradeHistory) error {
	return r.db.Create(trade).Error
}

// GetTradeHistory 獲取指定網格的交易歷史
func (r *GridRepository) GetTradeHistory(gridConfigID uint, limit int) ([]*model.TradeHistory, error) {
	var trades []*model.TradeHistory
	query := r.db.Where("grid_config_id = ?", gridConfigID).
		Order("executed_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&trades).Error
	return trades, err
}

// CalculateTotalProfit 計算指定網格的總利潤
func (r *GridRepository) CalculateTotalProfit(gridConfigID uint) (float64, error) {
	var totalProfit float64
	err := r.db.Model(&model.TradeHistory{}).
		Where("grid_config_id = ?", gridConfigID).
		Select("COALESCE(SUM(profit - fee), 0)").
		Scan(&totalProfit).Error

	return totalProfit, err
}

// CreateBalanceSnapshot 建立餘額快照
func (r *GridRepository) CreateBalanceSnapshot(snapshot *model.BalanceSnapshot) error {
	return r.db.Create(snapshot).Error
}

// GetLatestBalance 獲取最新的餘額快照
func (r *GridRepository) GetLatestBalance(exchange, asset string) (*model.BalanceSnapshot, error) {
	var snapshot model.BalanceSnapshot
	err := r.db.Where("exchange = ? AND asset = ?", exchange, asset).
		Order("snapshot_at DESC").
		First(&snapshot).Error

	if err != nil {
		return nil, fmt.Errorf("get latest balance failed: %w", err)
	}

	return &snapshot, nil
}

// CreateTradingPair 建立交易對
func (r *GridRepository) CreateTradingPair(pair *model.TradingPair) error {
	return r.db.Create(pair).Error
}

// GetTradingPair 獲取交易對
func (r *GridRepository) GetTradingPair(exchange, symbol string) (*model.TradingPair, error) {
	var pair model.TradingPair
	err := r.db.Where("exchange = ? AND symbol = ?", exchange, symbol).
		First(&pair).Error

	if err != nil {
		return nil, fmt.Errorf("get trading pair failed: %w", err)
	}

	return &pair, nil
}

// GetOrCreateTradingPair 獲取或建立交易對
func (r *GridRepository) GetOrCreateTradingPair(pair *model.TradingPair) error {
	err := r.db.Where("exchange = ? AND symbol = ?", pair.Exchange, pair.Symbol).
		FirstOrCreate(pair).Error
	return err
}

