package service

import (
	"context"
	"fmt"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"github.com/dennislee/grid-trading-bot/internal/model"
	"github.com/dennislee/grid-trading-bot/internal/repository"
	"github.com/dennislee/grid-trading-bot/pkg/gridbot"
	"go.uber.org/zap"
)

// GridService 網格交易服務
type GridService struct {
	repo         *repository.GridRepository
	exchange     exchange.Exchange
	orderManager *OrderManager
	logger       *zap.Logger
}

// NewGridService 建立新的網格服務
func NewGridService(
	repo *repository.GridRepository,
	exch exchange.Exchange,
	logger *zap.Logger,
) *GridService {
	return &GridService{
		repo:         repo,
		exchange:     exch,
		orderManager: NewOrderManager(repo, exch, logger),
		logger:       logger,
	}
}

// StartGrid 啟動網格交易
func (s *GridService) StartGrid(ctx context.Context, configID uint) error {
	s.logger.Info("Starting grid", zap.Uint("config_id", configID))

	// 1. 獲取網格配置
	config, err := s.repo.GetConfig(configID)
	if err != nil {
		return fmt.Errorf("failed to get grid config: %w", err)
	}

	// 2. 獲取當前市場價格
	ticker, err := s.exchange.FetchTicker(config.TradingPair.Symbol)
	if err != nil {
		return fmt.Errorf("failed to fetch ticker: %w", err)
	}

	// 3. 驗證餘額
	if err := s.validateBalance(config, ticker.LastPrice); err != nil {
		return fmt.Errorf("balance validation failed: %w", err)
	}

	// 4. 建立策略實例
	gridConfig := &gridbot.GridConfig{
		LowerPrice:    config.LowerPrice,
		UpperPrice:    config.UpperPrice,
		GridCount:     config.GridCount,
		AmountPerGrid: config.AmountPerGrid,
		GridType:      config.GridType,
	}

	strategy := gridbot.NewDGTStrategy(gridConfig, ticker.LastPrice, s.logger)

	// 5. 驗證策略配置
	if err := strategy.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid grid configuration: %w", err)
	}

	// 6. 計算網格層級
	levels := strategy.CalculateGridLevels()
	s.logger.Info("Grid levels calculated",
		zap.Int("levels_count", len(levels)),
		zap.Float64("current_price", ticker.LastPrice),
	)

	// 7. 建立訂單
	orders := make([]*model.GridOrder, 0, len(levels))
	for _, level := range levels {
		order := &model.GridOrder{
			GridConfigID: config.ID,
			Price:        level.Price,
			Quantity:     config.AmountPerGrid,
			Side:         level.Side,
			Status:       "pending",
		}

		// 先保存到資料庫
		if err := s.repo.CreateOrder(order); err != nil {
			s.logger.Error("Failed to create order in database", zap.Error(err))
			continue
		}

		orders = append(orders, order)
	}

	// 8. 批次下單（避免速率限制）
	if err := s.orderManager.BatchPlaceOrders(ctx, orders, 5); err != nil {
		s.logger.Error("Batch place orders failed", zap.Error(err))
		// 不返回錯誤，因為部分訂單可能已成功
	}

	// 9. 更新網格狀態為啟用
	config.Status = "active"
	if err := s.repo.UpdateConfig(config); err != nil {
		return fmt.Errorf("failed to update config status: %w", err)
	}

	s.logger.Info("Grid started successfully", zap.Uint("config_id", configID))

	return nil
}

// MonitorGrid 監控網格狀態
func (s *GridService) MonitorGrid(ctx context.Context, configID uint) error {
	s.logger.Info("Starting grid monitoring", zap.Uint("config_id", configID))

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := s.monitorCycle(ctx, configID); err != nil {
				s.logger.Error("Monitor cycle failed", zap.Error(err))
			}

		case <-ctx.Done():
			s.logger.Info("Grid monitoring stopped", zap.Uint("config_id", configID))
			return ctx.Err()
		}
	}
}

// monitorCycle 執行一次監控循環
func (s *GridService) monitorCycle(ctx context.Context, configID uint) error {
	// 1. 獲取網格配置
	config, err := s.repo.GetConfig(configID)
	if err != nil {
		return err
	}

	// 如果網格不是啟用狀態，跳過
	if !config.IsActive() {
		return nil
	}

	// 2. 同步待處理訂單狀態
	if err := s.orderManager.SyncPendingOrders(ctx, configID); err != nil {
		s.logger.Error("Failed to sync pending orders", zap.Error(err))
	}

	// 3. 檢查已成交訂單
	filledOrders, err := s.repo.GetFilledOrders(configID)
	if err != nil {
		return err
	}

	// 4. 處理已成交訂單（重新掛對稱訂單）
	for _, order := range filledOrders {
		if err := s.handleFilledOrder(ctx, order); err != nil {
			s.logger.Error("Failed to handle filled order",
				zap.Error(err),
				zap.Uint("order_id", order.ID),
			)
		}
	}

	// 5. 檢查是否需要重新中心化
	ticker, err := s.exchange.FetchTicker(config.TradingPair.Symbol)
	if err != nil {
		return err
	}

	gridConfig := &gridbot.GridConfig{
		LowerPrice:    config.LowerPrice,
		UpperPrice:    config.UpperPrice,
		GridCount:     config.GridCount,
		AmountPerGrid: config.AmountPerGrid,
		GridType:      config.GridType,
	}

	centerPrice := (config.LowerPrice + config.UpperPrice) / 2
	strategy := gridbot.NewDGTStrategy(gridConfig, centerPrice, s.logger)

	if strategy.ShouldRecenter(ticker.LastPrice) {
		if err := s.recenterGrid(ctx, config, ticker.LastPrice); err != nil {
			s.logger.Error("Failed to recenter grid", zap.Error(err))
		}
	}

	// 6. 風控檢查
	if err := s.performRiskCheck(config); err != nil {
		s.logger.Warn("Risk check triggered action", zap.Error(err))
	}

	return nil
}

// handleFilledOrder 處理已成交訂單
func (s *GridService) handleFilledOrder(ctx context.Context, order *model.GridOrder) error {
	// 檢查是否已經處理過
	if order.Status != "filled" {
		return nil
	}

	// 計算對稱訂單價格
	var newPrice float64
	var newSide string

	config, err := s.repo.GetConfig(order.GridConfigID)
	if err != nil {
		return err
	}

	// 計算網格間距
	gridSpacing := (config.UpperPrice - config.LowerPrice) / float64(config.GridCount)

	if order.IsBuy() {
		// 買單成交，掛賣單
		newPrice = order.Price + gridSpacing
		newSide = "sell"
	} else {
		// 賣單成交，掛買單
		newPrice = order.Price - gridSpacing
		newSide = "buy"
	}

	// 確保新價格在網格範圍內
	if newPrice < config.LowerPrice || newPrice > config.UpperPrice {
		s.logger.Debug("New order price out of grid range, skipping",
			zap.Float64("price", newPrice),
		)
		return nil
	}

	// 建立新訂單
	newOrder := &model.GridOrder{
		GridConfigID: order.GridConfigID,
		Price:        newPrice,
		Quantity:     config.AmountPerGrid,
		Side:         newSide,
		Status:       "pending",
	}

	if err := s.repo.CreateOrder(newOrder); err != nil {
		return err
	}

	// 下單
	if err := s.orderManager.PlaceOrderWithRetry(ctx, newOrder); err != nil {
		return err
	}

	// 記錄交易歷史（如果有配對的買賣單）
	if err := s.recordTradeIfPaired(order, newOrder); err != nil {
		s.logger.Error("Failed to record trade", zap.Error(err))
	}

	return nil
}

// recordTradeIfPaired 如果訂單配對，記錄交易歷史
func (s *GridService) recordTradeIfPaired(order1, order2 *model.GridOrder) error {
	// 簡化邏輯：計算利潤
	var buyOrder, sellOrder *model.GridOrder
	if order1.IsBuy() {
		buyOrder = order1
		sellOrder = order2
	} else {
		buyOrder = order2
		sellOrder = order1
	}

	// 計算利潤
	profit := (sellOrder.Price - buyOrder.Price) * buyOrder.Quantity
	profitPercentage := (sellOrder.Price - buyOrder.Price) / buyOrder.Price

	// 假設手續費為 0.1%
	fee := (buyOrder.Price*buyOrder.Quantity + sellOrder.Price*sellOrder.Quantity) * 0.001

	trade := &model.TradeHistory{
		GridConfigID:     order1.GridConfigID,
		BuyOrderID:       &buyOrder.ID,
		SellOrderID:      &sellOrder.ID,
		Profit:           profit,
		ProfitPercentage: profitPercentage,
		Fee:              fee,
		ExecutedAt:       time.Now(),
	}

	return s.repo.CreateTradeHistory(trade)
}

// recenterGrid 重新中心化網格
func (s *GridService) recenterGrid(ctx context.Context, config *model.GridConfig, newCenterPrice float64) error {
	s.logger.Info("Recentering grid",
		zap.Uint("config_id", config.ID),
		zap.Float64("new_center", newCenterPrice),
	)

	// 1. 取消所有未成交訂單
	pendingOrders, err := s.repo.GetPendingOrders(config.ID)
	if err != nil {
		return err
	}

	for _, order := range pendingOrders {
		if err := s.orderManager.CancelOrder(ctx, order); err != nil {
			s.logger.Error("Failed to cancel order during recenter", zap.Error(err))
		}
	}

	// 2. 更新網格配置
	priceRange := config.UpperPrice - config.LowerPrice
	config.LowerPrice = newCenterPrice - (priceRange / 2)
	config.UpperPrice = newCenterPrice + (priceRange / 2)

	if err := s.repo.UpdateConfig(config); err != nil {
		return err
	}

	// 3. 重新啟動網格
	return s.StartGrid(ctx, config.ID)
}

// validateBalance 驗證餘額是否充足
func (s *GridService) validateBalance(config *model.GridConfig, currentPrice float64) error {
	// 獲取報價資產餘額（用於買入）
	quoteBalance, err := s.exchange.FetchBalance(config.TradingPair.QuoteAsset)
	if err != nil {
		return err
	}

	// 計算所需資金
	requiredQuote := 0.0
	for i := 0; i < config.GridCount; i++ {
		price := config.LowerPrice + (config.UpperPrice-config.LowerPrice)/float64(config.GridCount)*float64(i)
		if price < currentPrice {
			requiredQuote += price * config.AmountPerGrid
		}
	}

	// 5% 安全邊際
	safetyMargin := 0.05
	availableQuote := quoteBalance.Free * (1.0 - safetyMargin)

	if requiredQuote > availableQuote {
		return fmt.Errorf(
			"insufficient %s balance: required=%.8f, available=%.8f",
			config.TradingPair.QuoteAsset,
			requiredQuote,
			availableQuote,
		)
	}

	return nil
}

// performRiskCheck 執行風險檢查
func (s *GridService) performRiskCheck(config *model.GridConfig) error {
	// 計算總利潤
	totalProfit, err := s.repo.CalculateTotalProfit(config.ID)
	if err != nil {
		return err
	}

	// 建立風險管理器
	riskConfig := &gridbot.RiskConfig{
		StopLoss:     config.StopLoss,
		TakeProfit:   config.TakeProfit,
		MaxDailyLoss: config.MaxDailyLoss,
		SafetyMargin: 0.05,
		InitialBalance: config.AmountPerGrid * float64(config.GridCount), // 簡化計算
	}

	riskManager := gridbot.NewRiskManager(riskConfig, s.logger)

	// 檢查停損/停利條件
	if shouldStop, reason := riskManager.CheckStopConditions(totalProfit); shouldStop {
		config.Status = "stopped"
		if err := s.repo.UpdateConfig(config); err != nil {
			return err
		}
		return fmt.Errorf("grid stopped: %s", reason)
	}

	return nil
}

// StopGrid 停止網格交易
func (s *GridService) StopGrid(ctx context.Context, configID uint) error {
	s.logger.Info("Stopping grid", zap.Uint("config_id", configID))

	config, err := s.repo.GetConfig(configID)
	if err != nil {
		return err
	}

	// 取消所有未成交訂單
	pendingOrders, err := s.repo.GetPendingOrders(configID)
	if err != nil {
		return err
	}

	for _, order := range pendingOrders {
		if err := s.orderManager.CancelOrder(ctx, order); err != nil {
			s.logger.Error("Failed to cancel order", zap.Error(err))
		}
	}

	// 更新狀態
	config.Status = "stopped"
	return s.repo.UpdateConfig(config)
}

