package exchange

// Exchange 交易所介面，定義所有交易所必須實作的方法
type Exchange interface {
	// GetName 獲取交易所名稱
	GetName() string

	// FetchBalance 獲取指定資產的餘額
	FetchBalance(asset string) (*Balance, error)

	// FetchAllBalances 獲取所有資產餘額
	FetchAllBalances() (map[string]*Balance, error)

	// CreateLimitOrder 建立限價訂單
	CreateLimitOrder(symbol, side string, amount, price float64) (*Order, error)

	// CancelOrder 取消訂單
	CancelOrder(orderID string, symbol string) error

	// FetchOrder 獲取訂單資訊
	FetchOrder(orderID string, symbol string) (*Order, error)

	// FetchOpenOrders 獲取所有未完成訂單
	FetchOpenOrders(symbol string) ([]*Order, error)

	// FetchTicker 獲取市場行情
	FetchTicker(symbol string) (*Ticker, error)

	// TestConnection 測試連線是否正常
	TestConnection() error
}

