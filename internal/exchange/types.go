package exchange

import "time"

// Balance 餘額資訊
type Balance struct {
	Asset  string
	Free   float64
	Locked float64
	Total  float64
}

// Order 訂單資訊
type Order struct {
	ID            string
	Symbol        string
	Side          string // "buy" or "sell"
	Type          string // "limit", "market"
	Price         float64
	Quantity      float64
	ExecutedQty   float64
	Status        string // "pending", "filled", "cancelled", "failed"
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Ticker 市場行情
type Ticker struct {
	Symbol    string
	LastPrice float64
	BidPrice  float64
	AskPrice  float64
	Volume    float64
	Timestamp time.Time
}

// OrderSide 訂單方向常量
const (
	OrderSideBuy  = "buy"
	OrderSideSell = "sell"
)

// OrderStatus 訂單狀態常量
const (
	OrderStatusPending   = "pending"
	OrderStatusFilled    = "filled"
	OrderStatusCancelled = "cancelled"
	OrderStatusFailed    = "failed"
)

// OrderType 訂單類型常量
const (
	OrderTypeLimit  = "limit"
	OrderTypeMarket = "market"
)

