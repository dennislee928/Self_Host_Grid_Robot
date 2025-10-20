package arbitrage

import "time"

// OpportunityType 套利機會類型
type OpportunityType string

const (
	// CrossExchange 跨交易所套利
	CrossExchange OpportunityType = "cross_exchange"
	// Triangular 三角套利
	Triangular OpportunityType = "triangular"
	// Statistical 統計套利
	Statistical OpportunityType = "statistical"
)

// Opportunity 套利機會
type Opportunity struct {
	ID                string
	Type              OpportunityType
	ExchangeA         string
	ExchangeB         string
	Symbol            string
	PriceA            float64
	PriceB            float64
	SpreadPercentage  float64
	ExpectedProfit    float64
	MinProfitRequired float64
	Status            string
	CreatedAt         time.Time
}

// PriceData 價格數據
type PriceData struct {
	Exchange  string
	Symbol    string
	BidPrice  float64
	AskPrice  float64
	Timestamp time.Time
}

// ArbitrageConfig 套利配置
type ArbitrageConfig struct {
	Enabled             bool     // 是否啟用套利
	MinSpreadPercentage float64  // 最小價差百分比（如 0.5%）
	MinProfitAmount     float64  // 最小利潤金額
	MaxPositionSize     float64  // 最大倉位大小
	MaxSlippage         float64  // 最大滑點容忍度
	EnabledExchanges    []string // 啟用的交易所
	EnabledSymbols      []string // 啟用的交易對
	CheckIntervalMs     int      // 檢查間隔（毫秒）
	MaxDailyLoss        float64  // 每日最大虧損
	MaxConcurrentTrades int      // 最大並發交易數
}

// ExecutionResult 執行結果
type ExecutionResult struct {
	Success       bool
	OpportunityID string
	BuyOrder      *TradeResult
	SellOrder     *TradeResult
	GrossProfit   float64
	TotalFees     float64
	NetProfit     float64
	ExecutionTime time.Duration
	Error         error
}

// TradeResult 交易結果
type TradeResult struct {
	Exchange   string
	OrderID    string
	Side       string
	Symbol     string
	Price      float64
	Quantity   float64
	Fee        float64
	ExecutedAt time.Time
	Error      error
}

// OpportunityStatus 套利機會狀態
const (
	StatusIdentified = "identified"
	StatusExecuting  = "executing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

