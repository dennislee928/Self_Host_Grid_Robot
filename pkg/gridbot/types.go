package gridbot

// GridConfig 網格配置
type GridConfig struct {
	LowerPrice    float64
	UpperPrice    float64
	GridCount     int
	AmountPerGrid float64
	GridType      string // "arithmetic", "geometric", "dynamic"
	GridSpacing   float64
}

// PriceLevel 價格層級
type PriceLevel struct {
	Price float64
	Side  string // "buy" or "sell"
}

// GridType 常量
const (
	GridTypeArithmetic = "arithmetic"
	GridTypeGeometric  = "geometric"
	GridTypeDynamic    = "dynamic"
)

