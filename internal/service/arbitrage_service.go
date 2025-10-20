package service

import (
	"context"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"github.com/dennislee/grid-trading-bot/internal/model"
	"github.com/dennislee/grid-trading-bot/internal/repository"
	"github.com/dennislee/grid-trading-bot/pkg/arbitrage"
	"go.uber.org/zap"
)

// ArbitrageService 套利服務
type ArbitrageService struct {
	repo          *repository.ArbitrageRepository
	priceMonitor  *arbitrage.PriceMonitor
	oppFinder     *arbitrage.OpportunityFinder
	executor      *arbitrage.ArbitrageExecutor
	riskManager   *arbitrage.RiskManager
	config        *arbitrage.ArbitrageConfig
	logger        *zap.Logger
}

// NewArbitrageService 建立新的套利服務
func NewArbitrageService(
	repo *repository.ArbitrageRepository,
	exchanges map[string]exchange.Exchange,
	config *arbitrage.ArbitrageConfig,
	logger *zap.Logger,
) *ArbitrageService {
	priceMonitor := arbitrage.NewPriceMonitor(exchanges, logger)
	oppFinder := arbitrage.NewOpportunityFinder(priceMonitor, config, logger)
	executor := arbitrage.NewArbitrageExecutor(exchanges, config, logger)
	riskManager := arbitrage.NewRiskManager(config.MaxDailyLoss, config.MaxConcurrentTrades, logger)

	return &ArbitrageService{
		repo:         repo,
		priceMonitor: priceMonitor,
		oppFinder:    oppFinder,
		executor:     executor,
		riskManager:  riskManager,
		config:       config,
		logger:       logger,
	}
}

// Start 啟動套利服務
func (s *ArbitrageService) Start(ctx context.Context) error {
	if !s.config.Enabled {
		s.logger.Info("Arbitrage service is disabled")
		return nil
	}

	s.logger.Info("Starting arbitrage service",
		zap.Float64("min_spread", s.config.MinSpreadPercentage),
		zap.Float64("min_profit", s.config.MinProfitAmount),
		zap.Int("check_interval_ms", s.config.CheckIntervalMs),
	)

	// 啟動價格監控
	go s.priceMonitor.Start(ctx, s.config.EnabledSymbols, s.config.CheckIntervalMs)

	// 等待價格緩存建立
	time.Sleep(3 * time.Second)

	// 啟動套利循環
	go s.arbitrageLoop(ctx)

	return nil
}

// arbitrageLoop 套利主循環
func (s *ArbitrageService) arbitrageLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(s.config.CheckIntervalMs) * time.Millisecond)
	defer ticker.Stop()

	s.logger.Info("Arbitrage loop started")

	for {
		select {
		case <-ticker.C:
			s.checkAndExecuteArbitrage(ctx)

		case <-ctx.Done():
			s.logger.Info("Arbitrage loop stopped")
			return
		}
	}
}

// checkAndExecuteArbitrage 檢查並執行套利
func (s *ArbitrageService) checkAndExecuteArbitrage(ctx context.Context) {
	// 檢查是否可以執行
	if !s.riskManager.CanExecute() {
		return
	}

	// 遍歷所有啟用的交易對
	for _, symbol := range s.config.EnabledSymbols {
		opportunities := s.oppFinder.FindCrossExchangeOpportunities(symbol)

		if len(opportunities) == 0 {
			continue
		}

		s.logger.Info("Found arbitrage opportunities",
			zap.String("symbol", symbol),
			zap.Int("count", len(opportunities)),
		)

		// 篩選最佳機會
		bestOpps := s.oppFinder.FilterBestOpportunities(opportunities, 1)
		if len(bestOpps) == 0 {
			continue
		}

		// 執行第一個最佳機會
		opp := bestOpps[0]

		// 風險檢查
		if err := s.riskManager.CheckRisk(opp); err != nil {
			s.logger.Debug("Risk check failed",
				zap.Error(err),
				zap.String("symbol", symbol),
			)
			continue
		}

		// 驗證機會仍然有效
		if err := s.oppFinder.ValidateOpportunity(opp); err != nil {
			s.logger.Debug("Opportunity validation failed",
				zap.Error(err),
				zap.String("symbol", symbol),
			)
			continue
		}

		// 執行套利
		go s.executeArbitrage(ctx, opp)
	}
}

// executeArbitrage 執行單個套利機會
func (s *ArbitrageService) executeArbitrage(ctx context.Context, opp *arbitrage.Opportunity) {
	// 增加活躍交易計數
	s.riskManager.IncrementActiveTrades()
	defer s.riskManager.DecrementActiveTrades()

	// 保存套利機會到資料庫
	oppModel := &model.ArbitrageOpportunity{
		Type:             string(opp.Type),
		ExchangeA:        opp.ExchangeA,
		ExchangeB:        opp.ExchangeB,
		Symbol:           opp.Symbol,
		PriceA:           opp.PriceA,
		PriceB:           opp.PriceB,
		SpreadPercentage: opp.SpreadPercentage,
		ExpectedProfit:   opp.ExpectedProfit,
		Status:           "executing",
		CreatedAt:        time.Now(),
	}

	if err := s.repo.CreateOpportunity(oppModel); err != nil {
		s.logger.Error("Failed to save opportunity", zap.Error(err))
		return
	}

	// 計算最優交易量（假設有 $1000 可用）
	quantity := s.oppFinder.CalculateOptimalQuantity(opp, s.config.MaxPositionSize)
	if quantity <= 0 {
		s.logger.Debug("Optimal quantity is zero, skipping",
			zap.String("symbol", opp.Symbol),
		)
		oppModel.Status = "failed"
		s.repo.UpdateOpportunity(oppModel)
		return
	}

	// 執行套利交易
	result, err := s.executor.Execute(ctx, opp, quantity)

	now := time.Now()
	oppModel.ExecutedAt = &now

	if err != nil {
		oppModel.Status = "failed"
		s.repo.UpdateOpportunity(oppModel)

		s.logger.Error("Arbitrage execution failed",
			zap.Error(err),
			zap.String("symbol", opp.Symbol),
		)
		return
	}

	// 保存交易記錄
	if result.BuyOrder != nil && result.BuyOrder.Error == nil {
		buyTrade := &model.ArbitrageTrade{
			OpportunityID: oppModel.ID,
			Exchange:      result.BuyOrder.Exchange,
			OrderID:       result.BuyOrder.OrderID,
			Side:          result.BuyOrder.Side,
			Symbol:        result.BuyOrder.Symbol,
			Price:         result.BuyOrder.Price,
			Quantity:      result.BuyOrder.Quantity,
			Fee:           result.BuyOrder.Fee,
			Status:        "completed",
			ExecutedAt:    result.BuyOrder.ExecutedAt,
		}
		s.repo.CreateTrade(buyTrade)
	}

	if result.SellOrder != nil && result.SellOrder.Error == nil {
		sellTrade := &model.ArbitrageTrade{
			OpportunityID: oppModel.ID,
			Exchange:      result.SellOrder.Exchange,
			OrderID:       result.SellOrder.OrderID,
			Side:          result.SellOrder.Side,
			Symbol:        result.SellOrder.Symbol,
			Price:         result.SellOrder.Price,
			Quantity:      result.SellOrder.Quantity,
			Fee:           result.SellOrder.Fee,
			Status:        "completed",
			ExecutedAt:    result.SellOrder.ExecutedAt,
		}
		s.repo.CreateTrade(sellTrade)
	}

	// 保存利潤記錄
	profitModel := &model.ArbitrageProfit{
		OpportunityID:    oppModel.ID,
		GrossProfit:      result.GrossProfit,
		TotalFees:        result.TotalFees,
		NetProfit:        result.NetProfit,
		ProfitPercentage: (result.NetProfit / (opp.PriceA * quantity)) * 100,
		ExecutionTimeMs:  int(result.ExecutionTime.Milliseconds()),
		CreatedAt:        time.Now(),
	}
	s.repo.CreateProfit(profitModel)

	// 更新機會狀態
	oppModel.Status = "completed"
	oppModel.CompletedAt = &now
	s.repo.UpdateOpportunity(oppModel)

	// 記錄到風險管理器
	s.riskManager.RecordTrade(result)

	s.logger.Info("Arbitrage opportunity completed",
		zap.Uint("opportunity_id", oppModel.ID),
		zap.Float64("net_profit", result.NetProfit),
	)
}

// GetStats 獲取套利統計資料
func (s *ArbitrageService) GetStats() (*repository.ArbitrageStats, error) {
	return s.repo.GetStats()
}

// GetRecentOpportunities 獲取最近的套利機會
func (s *ArbitrageService) GetRecentOpportunities(limit int) ([]*model.ArbitrageOpportunity, error) {
	return s.repo.GetRecentOpportunities(limit)
}

// GetDailyProfit 獲取每日利潤
func (s *ArbitrageService) GetDailyProfit() (float64, error) {
	return s.repo.CalculateDailyProfit()
}

// Stop 停止套利服務
func (s *ArbitrageService) Stop() {
	s.logger.Info("Stopping arbitrage service")
	// 等待所有活躍交易完成
	for s.riskManager.GetActiveTrades() > 0 {
		s.logger.Info("Waiting for active trades to complete",
			zap.Int("active", s.riskManager.GetActiveTrades()),
		)
		time.Sleep(1 * time.Second)
	}
}

