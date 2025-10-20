package gridbot

import (
	"fmt"
	"math"

	"go.uber.org/zap"
)

// DGTStrategy 動態網格交易策略（基於論文實作）
type DGTStrategy struct {
	config           *GridConfig
	gridLevels       []PriceLevel
	centerPrice      float64
	recenterThreshold float64 // 重新中心化閾值，預設 0.10 (10%)
	logger           *zap.Logger
}

// NewDGTStrategy 建立新的 DGT 策略
func NewDGTStrategy(config *GridConfig, currentPrice float64, logger *zap.Logger) *DGTStrategy {
	return &DGTStrategy{
		config:            config,
		centerPrice:       currentPrice,
		recenterThreshold: 0.10, // 預設 10%
		logger:            logger,
	}
}

// CalculateGridLevels 計算網格層級
// 實作幾何網格公式：P_i = P_center * k^i
// 其中 k = (P_upper / P_lower)^(1/n)
func (s *DGTStrategy) CalculateGridLevels() []PriceLevel {
	if s.config.GridType == GridTypeArithmetic {
		return s.calculateArithmeticGrid()
	}
	return s.calculateGeometricGrid()
}

// calculateArithmeticGrid 計算等差網格
func (s *DGTStrategy) calculateArithmeticGrid() []PriceLevel {
	levels := make([]PriceLevel, 0, s.config.GridCount+1)
	step := (s.config.UpperPrice - s.config.LowerPrice) / float64(s.config.GridCount)

	for i := 0; i <= s.config.GridCount; i++ {
		price := s.config.LowerPrice + (step * float64(i))
		side := "buy"
		if price > s.centerPrice {
			side = "sell"
		}

		levels = append(levels, PriceLevel{
			Price: price,
			Side:  side,
		})
	}

	return levels
}

// calculateGeometricGrid 計算幾何網格（等比數列）
// 論文推薦使用幾何網格以獲得更好的風險調整收益
func (s *DGTStrategy) calculateGeometricGrid() []PriceLevel {
	levels := make([]PriceLevel, 0, s.config.GridCount+1)

	// 計算等比係數 k = (P_upper / P_lower)^(1/n)
	ratio := math.Pow(s.config.UpperPrice/s.config.LowerPrice, 1.0/float64(s.config.GridCount))

	for i := 0; i <= s.config.GridCount; i++ {
		// P_i = P_lower * k^i
		price := s.config.LowerPrice * math.Pow(ratio, float64(i))
		side := "buy"
		if price > s.centerPrice {
			side = "sell"
		}

		levels = append(levels, PriceLevel{
			Price: price,
			Side:  side,
		})
	}

	return levels
}

// ShouldRecenter 檢查是否需要重置網格中心
// 當價格偏離中心超過閾值時，需要重新中心化以維持策略有效性
func (s *DGTStrategy) ShouldRecenter(currentPrice float64) bool {
	deviation := math.Abs(currentPrice-s.centerPrice) / s.centerPrice
	shouldRecenter := deviation > s.recenterThreshold

	if shouldRecenter {
		s.logger.Info("Grid recenter triggered",
			zap.Float64("current_price", currentPrice),
			zap.Float64("center_price", s.centerPrice),
			zap.Float64("deviation", deviation),
		)
	}

	return shouldRecenter
}

// Recenter 重新設置網格中心
// 這是 DGT 策略的核心機制之一
func (s *DGTStrategy) Recenter(newCenterPrice float64) {
	s.logger.Info("Recentering grid",
		zap.Float64("old_center", s.centerPrice),
		zap.Float64("new_center", newCenterPrice),
	)

	s.centerPrice = newCenterPrice

	// 根據新中心價重新計算上下限（保持相同的價格範圍比例）
	priceRange := s.config.UpperPrice - s.config.LowerPrice
	s.config.LowerPrice = newCenterPrice - (priceRange / 2)
	s.config.UpperPrice = newCenterPrice + (priceRange / 2)

	// 重新計算網格層級
	s.gridLevels = s.CalculateGridLevels()
}

// ReinvestProfit 再投資利潤（DGT 核心機制）
// 將累積利潤均勻分配到每層網格，增加下單量
func (s *DGTStrategy) ReinvestProfit(accumulatedProfit float64) error {
	if accumulatedProfit <= 0 {
		return fmt.Errorf("no profit to reinvest")
	}

	// 計算每層網格增加的金額
	additionalAmountPerGrid := accumulatedProfit / float64(s.config.GridCount)

	// 更新每層網格的交易量
	s.config.AmountPerGrid += additionalAmountPerGrid

	s.logger.Info("Reinvesting profit",
		zap.Float64("profit", accumulatedProfit),
		zap.Float64("new_amount_per_grid", s.config.AmountPerGrid),
	)

	return nil
}

// GetGridLevels 獲取當前網格層級
func (s *DGTStrategy) GetGridLevels() []PriceLevel {
	if len(s.gridLevels) == 0 {
		s.gridLevels = s.CalculateGridLevels()
	}
	return s.gridLevels
}

// GetCenterPrice 獲取網格中心價格
func (s *DGTStrategy) GetCenterPrice() float64 {
	return s.centerPrice
}

// CalculateExpectedProfitPerTrade 計算每次交易的預期利潤
// 基於網格間距計算
func (s *DGTStrategy) CalculateExpectedProfitPerTrade(feeRate float64) float64 {
	levels := s.GetGridLevels()
	if len(levels) < 2 {
		return 0
	}

	// 計算平均網格間距
	avgSpacing := (levels[1].Price - levels[0].Price) / levels[0].Price

	// 預期利潤 = 網格間距 - 雙邊手續費
	expectedProfit := avgSpacing - (2 * feeRate)

	return expectedProfit
}

// ValidateConfig 驗證網格配置的合法性
func (s *DGTStrategy) ValidateConfig() error {
	if s.config.UpperPrice <= s.config.LowerPrice {
		return fmt.Errorf("upper price must be greater than lower price")
	}

	if s.config.GridCount <= 0 {
		return fmt.Errorf("grid count must be positive")
	}

	if s.config.AmountPerGrid <= 0 {
		return fmt.Errorf("amount per grid must be positive")
	}

	if s.centerPrice < s.config.LowerPrice || s.centerPrice > s.config.UpperPrice {
		return fmt.Errorf("center price must be within grid range")
	}

	return nil
}

