package arbitrage

import (
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// RiskManager 套利風險管理器
type RiskManager struct {
	maxDailyLoss        float64
	maxConcurrentTrades int
	dailyPnL            float64
	activeTrades        int
	lastResetTime       time.Time
	logger              *zap.Logger
	mu                  sync.RWMutex
}

// NewRiskManager 建立風險管理器
func NewRiskManager(maxDailyLoss float64, maxConcurrent int, logger *zap.Logger) *RiskManager {
	return &RiskManager{
		maxDailyLoss:        maxDailyLoss,
		maxConcurrentTrades: maxConcurrent,
		dailyPnL:            0,
		activeTrades:        0,
		lastResetTime:       getNextDayStart(),
		logger:              logger,
	}
}

// CheckRisk 檢查風險是否允許執行
func (rm *RiskManager) CheckRisk(opp *Opportunity) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	// 檢查是否需要重置每日統計
	if time.Now().After(rm.lastResetTime) {
		rm.resetDailyStats()
	}

	// 檢查每日虧損限制
	if rm.dailyPnL <= rm.maxDailyLoss {
		return fmt.Errorf("daily loss limit reached: %.2f (limit: %.2f)", rm.dailyPnL, rm.maxDailyLoss)
	}

	// 檢查並發交易數量
	if rm.activeTrades >= rm.maxConcurrentTrades {
		return fmt.Errorf("max concurrent trades reached: %d", rm.activeTrades)
	}

	// 檢查價差是否過大（可能是數據異常）
	if opp.SpreadPercentage > 10.0 {
		return fmt.Errorf("spread too large, possible data error: %.2f%%", opp.SpreadPercentage)
	}

	// 檢查價差是否過小（不值得交易）
	if opp.SpreadPercentage < 0.1 {
		return fmt.Errorf("spread too small: %.2f%%", opp.SpreadPercentage)
	}

	return nil
}

// RecordTrade 記錄交易結果
func (rm *RiskManager) RecordTrade(result *ExecutionResult) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.dailyPnL += result.NetProfit

	rm.logger.Info("Trade recorded",
		zap.Float64("net_profit", result.NetProfit),
		zap.Float64("daily_pnl", rm.dailyPnL),
		zap.Duration("execution_time", result.ExecutionTime),
	)
}

// IncrementActiveTrades 增加活躍交易計數
func (rm *RiskManager) IncrementActiveTrades() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.activeTrades++
	rm.logger.Debug("Active trades incremented", zap.Int("count", rm.activeTrades))
}

// DecrementActiveTrades 減少活躍交易計數
func (rm *RiskManager) DecrementActiveTrades() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.activeTrades > 0 {
		rm.activeTrades--
	}
	rm.logger.Debug("Active trades decremented", zap.Int("count", rm.activeTrades))
}

// GetDailyPnL 獲取當日損益
func (rm *RiskManager) GetDailyPnL() float64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	return rm.dailyPnL
}

// GetActiveTrades 獲取活躍交易數
func (rm *RiskManager) GetActiveTrades() int {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	return rm.activeTrades
}

// resetDailyStats 重置每日統計
func (rm *RiskManager) resetDailyStats() {
	rm.logger.Info("Resetting daily stats",
		zap.Float64("previous_daily_pnl", rm.dailyPnL),
	)

	rm.dailyPnL = 0
	rm.lastResetTime = getNextDayStart()
}

// CanExecute 檢查是否可以執行新的套利交易
func (rm *RiskManager) CanExecute() bool {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	if time.Now().After(rm.lastResetTime) {
		return true // 新的一天開始
	}

	return rm.dailyPnL > rm.maxDailyLoss && rm.activeTrades < rm.maxConcurrentTrades
}

func getNextDayStart() time.Time {
	now := time.Now().UTC()
	tomorrow := now.AddDate(0, 0, 1)
	return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, time.UTC)
}

