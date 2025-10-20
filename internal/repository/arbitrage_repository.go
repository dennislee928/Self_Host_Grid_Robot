package repository

import (
	"fmt"

	"github.com/dennislee/grid-trading-bot/internal/model"
	"gorm.io/gorm"
)

// ArbitrageRepository 套利資料存取層
type ArbitrageRepository struct {
	db *gorm.DB
}

// NewArbitrageRepository 建立新的套利資料倉庫
func NewArbitrageRepository(db *gorm.DB) *ArbitrageRepository {
	return &ArbitrageRepository{db: db}
}

// CreateOpportunity 建立套利機會
func (r *ArbitrageRepository) CreateOpportunity(opp *model.ArbitrageOpportunity) error {
	return r.db.Create(opp).Error
}

// GetOpportunity 根據 ID 獲取套利機會
func (r *ArbitrageRepository) GetOpportunity(id uint) (*model.ArbitrageOpportunity, error) {
	var opp model.ArbitrageOpportunity
	err := r.db.Preload("Trades").Preload("Profit").First(&opp, id).Error
	if err != nil {
		return nil, fmt.Errorf("get arbitrage opportunity failed: %w", err)
	}
	return &opp, nil
}

// UpdateOpportunity 更新套利機會
func (r *ArbitrageRepository) UpdateOpportunity(opp *model.ArbitrageOpportunity) error {
	return r.db.Save(opp).Error
}

// GetRecentOpportunities 獲取最近的套利機會
func (r *ArbitrageRepository) GetRecentOpportunities(limit int) ([]*model.ArbitrageOpportunity, error) {
	var opportunities []*model.ArbitrageOpportunity
	err := r.db.Order("created_at DESC").Limit(limit).Find(&opportunities).Error
	return opportunities, err
}

// GetOpportunitiesByStatus 根據狀態獲取套利機會
func (r *ArbitrageRepository) GetOpportunitiesByStatus(status string) ([]*model.ArbitrageOpportunity, error) {
	var opportunities []*model.ArbitrageOpportunity
	err := r.db.Where("status = ?", status).Order("created_at DESC").Find(&opportunities).Error
	return opportunities, err
}

// CreateTrade 建立套利交易記錄
func (r *ArbitrageRepository) CreateTrade(trade *model.ArbitrageTrade) error {
	return r.db.Create(trade).Error
}

// GetTradesByOpportunity 獲取指定套利機會的所有交易
func (r *ArbitrageRepository) GetTradesByOpportunity(opportunityID uint) ([]*model.ArbitrageTrade, error) {
	var trades []*model.ArbitrageTrade
	err := r.db.Where("opportunity_id = ?", opportunityID).Find(&trades).Error
	return trades, err
}

// CreateProfit 建立套利利潤記錄
func (r *ArbitrageRepository) CreateProfit(profit *model.ArbitrageProfit) error {
	return r.db.Create(profit).Error
}

// GetProfitByOpportunity 獲取指定套利機會的利潤記錄
func (r *ArbitrageRepository) GetProfitByOpportunity(opportunityID uint) (*model.ArbitrageProfit, error) {
	var profit model.ArbitrageProfit
	err := r.db.Where("opportunity_id = ?", opportunityID).First(&profit).Error
	if err != nil {
		return nil, fmt.Errorf("get arbitrage profit failed: %w", err)
	}
	return &profit, nil
}

// CalculateTotalProfit 計算總套利利潤
func (r *ArbitrageRepository) CalculateTotalProfit() (float64, error) {
	var totalProfit float64
	err := r.db.Model(&model.ArbitrageProfit{}).
		Select("COALESCE(SUM(net_profit), 0)").
		Scan(&totalProfit).Error

	return totalProfit, err
}

// CalculateDailyProfit 計算每日套利利潤
func (r *ArbitrageRepository) CalculateDailyProfit() (float64, error) {
	var dailyProfit float64
	err := r.db.Model(&model.ArbitrageProfit{}).
		Where("DATE(created_at) = CURRENT_DATE").
		Select("COALESCE(SUM(net_profit), 0)").
		Scan(&dailyProfit).Error

	return dailyProfit, err
}

// GetSuccessfulOpportunitiesCount 獲取成功的套利機會數量
func (r *ArbitrageRepository) GetSuccessfulOpportunitiesCount() (int64, error) {
	var count int64
	err := r.db.Model(&model.ArbitrageOpportunity{}).
		Where("status = ?", "completed").
		Count(&count).Error

	return count, err
}

// GetAverageExecutionTime 獲取平均執行時間
func (r *ArbitrageRepository) GetAverageExecutionTime() (float64, error) {
	var avgTime float64
	err := r.db.Model(&model.ArbitrageProfit{}).
		Select("COALESCE(AVG(execution_time_ms), 0)").
		Scan(&avgTime).Error

	return avgTime, err
}

// GetArbitrageStats 獲取套利統計數據
type ArbitrageStats struct {
	TotalOpportunities int64
	SuccessfulTrades   int64
	FailedTrades       int64
	TotalProfit        float64
	AverageProfit      float64
	SuccessRate        float64
	AvgExecutionTimeMs float64
}

// GetStats 獲取套利統計
func (r *ArbitrageRepository) GetStats() (*ArbitrageStats, error) {
	stats := &ArbitrageStats{}

	// 總機會數
	r.db.Model(&model.ArbitrageOpportunity{}).Count(&stats.TotalOpportunities)

	// 成功交易數
	r.db.Model(&model.ArbitrageOpportunity{}).
		Where("status = ?", "completed").
		Count(&stats.SuccessfulTrades)

	// 失敗交易數
	r.db.Model(&model.ArbitrageOpportunity{}).
		Where("status = ?", "failed").
		Count(&stats.FailedTrades)

	// 總利潤
	r.db.Model(&model.ArbitrageProfit{}).
		Select("COALESCE(SUM(net_profit), 0)").
		Scan(&stats.TotalProfit)

	// 平均利潤
	r.db.Model(&model.ArbitrageProfit{}).
		Select("COALESCE(AVG(net_profit), 0)").
		Scan(&stats.AverageProfit)

	// 成功率
	if stats.TotalOpportunities > 0 {
		stats.SuccessRate = float64(stats.SuccessfulTrades) / float64(stats.TotalOpportunities) * 100
	}

	// 平均執行時間
	r.db.Model(&model.ArbitrageProfit{}).
		Select("COALESCE(AVG(execution_time_ms), 0)").
		Scan(&stats.AvgExecutionTimeMs)

	return stats, nil
}

