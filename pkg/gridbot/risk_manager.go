package gridbot

import (
	"fmt"
	"time"

	"go.uber.org/zap"
)

// RiskManager 風險管理模組
type RiskManager struct {
	stopLoss         float64   // 總體停損閾值（如 -0.05 代表 -5%）
	takeProfit       float64   // 總體停利閾值（如 0.15 代表 15%）
	maxDailyLoss     float64   // 每日最大虧損閾值（如 -0.03 代表 -3%）
	safetyMargin     float64   // 安全邊際（如 0.05 代表保留 5%）
	dailyPnL         float64   // 當日損益
	dailyResetTime   time.Time // 每日重置時間
	initialBalance   float64   // 初始資金
	logger           *zap.Logger
}

// RiskConfig 風險管理配置
type RiskConfig struct {
	StopLoss       float64
	TakeProfit     float64
	MaxDailyLoss   float64
	SafetyMargin   float64
	InitialBalance float64
}

// NewRiskManager 建立新的風險管理器
func NewRiskManager(config *RiskConfig, logger *zap.Logger) *RiskManager {
	return &RiskManager{
		stopLoss:       config.StopLoss,
		takeProfit:     config.TakeProfit,
		maxDailyLoss:   config.MaxDailyLoss,
		safetyMargin:   config.SafetyMargin,
		initialBalance: config.InitialBalance,
		dailyPnL:       0,
		dailyResetTime: getNextDayStart(),
		logger:         logger,
	}
}

// CheckStopConditions 檢查停損/停利條件
// 返回是否應該停止交易以及原因
func (r *RiskManager) CheckStopConditions(totalPnL float64) (shouldStop bool, reason string) {
	// 計算收益率
	pnlPercentage := totalPnL / r.initialBalance

	// 檢查停損
	if pnlPercentage <= r.stopLoss {
		r.logger.Warn("Stop loss triggered",
			zap.Float64("total_pnl", totalPnL),
			zap.Float64("pnl_percentage", pnlPercentage),
			zap.Float64("stop_loss_threshold", r.stopLoss),
		)
		return true, fmt.Sprintf("stop loss triggered: %.2f%%", pnlPercentage*100)
	}

	// 檢查停利
	if pnlPercentage >= r.takeProfit {
		r.logger.Info("Take profit triggered",
			zap.Float64("total_pnl", totalPnL),
			zap.Float64("pnl_percentage", pnlPercentage),
			zap.Float64("take_profit_threshold", r.takeProfit),
		)
		return true, fmt.Sprintf("take profit triggered: %.2f%%", pnlPercentage*100)
	}

	return false, ""
}

// CheckDailyLoss 檢查每日損失是否超過限制
func (r *RiskManager) CheckDailyLoss() (shouldPause bool, reason string) {
	// 檢查是否需要重置每日統計
	if time.Now().After(r.dailyResetTime) {
		r.resetDailyStats()
	}

	// 計算每日損失百分比
	dailyLossPercentage := r.dailyPnL / r.initialBalance

	if dailyLossPercentage <= r.maxDailyLoss {
		r.logger.Warn("Daily loss limit exceeded",
			zap.Float64("daily_pnl", r.dailyPnL),
			zap.Float64("daily_loss_percentage", dailyLossPercentage),
			zap.Float64("max_daily_loss", r.maxDailyLoss),
		)
		return true, fmt.Sprintf("daily loss limit exceeded: %.2f%%", dailyLossPercentage*100)
	}

	return false, ""
}

// ValidateBalance 驗證餘額充足性（保留安全邊際）
// 實作論文中提到的 5-10% 安全邊際機制
func (r *RiskManager) ValidateBalance(required, available float64) error {
	// 計算考慮安全邊際後的可用餘額
	safeAvailable := available * (1.0 - r.safetyMargin)

	if required > safeAvailable {
		return fmt.Errorf(
			"insufficient balance: required=%.8f, available=%.8f (with %.0f%% safety margin)",
			required,
			safeAvailable,
			r.safetyMargin*100,
		)
	}

	r.logger.Debug("Balance validation passed",
		zap.Float64("required", required),
		zap.Float64("available", available),
		zap.Float64("safe_available", safeAvailable),
	)

	return nil
}

// RecordTrade 記錄交易損益
func (r *RiskManager) RecordTrade(pnl float64) {
	// 檢查是否需要重置每日統計
	if time.Now().After(r.dailyResetTime) {
		r.resetDailyStats()
	}

	r.dailyPnL += pnl

	r.logger.Info("Trade recorded",
		zap.Float64("trade_pnl", pnl),
		zap.Float64("daily_pnl", r.dailyPnL),
	)
}

// resetDailyStats 重置每日統計
func (r *RiskManager) resetDailyStats() {
	r.logger.Info("Resetting daily stats",
		zap.Float64("previous_daily_pnl", r.dailyPnL),
	)

	r.dailyPnL = 0
	r.dailyResetTime = getNextDayStart()
}

// GetDailyPnL 獲取當日損益
func (r *RiskManager) GetDailyPnL() float64 {
	return r.dailyPnL
}

// UpdateSafetyMargin 更新安全邊際
func (r *RiskManager) UpdateSafetyMargin(margin float64) {
	if margin < 0 || margin > 0.5 {
		r.logger.Warn("Invalid safety margin, keeping current value",
			zap.Float64("requested_margin", margin),
			zap.Float64("current_margin", r.safetyMargin),
		)
		return
	}

	r.safetyMargin = margin
	r.logger.Info("Safety margin updated",
		zap.Float64("new_margin", margin),
	)
}

// getNextDayStart 獲取下一天開始時間（UTC 00:00）
func getNextDayStart() time.Time {
	now := time.Now().UTC()
	tomorrow := now.AddDate(0, 0, 1)
	return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, time.UTC)
}

// CalculatePositionSize 根據風險參數計算倉位大小
// 確保單筆交易風險不超過總資金的特定比例
func (r *RiskManager) CalculatePositionSize(totalBalance, riskPerTrade float64) float64 {
	// 風險金額 = 總資金 * 單筆交易風險比例
	riskAmount := totalBalance * riskPerTrade

	// 考慮安全邊際
	safeRiskAmount := riskAmount * (1.0 - r.safetyMargin)

	return safeRiskAmount
}

