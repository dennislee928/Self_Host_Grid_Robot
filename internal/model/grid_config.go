package model

import "time"

// GridConfig 網格配置模型
type GridConfig struct {
	ID            uint         `gorm:"primaryKey"`
	TradingPairID uint         `gorm:"not null;index"`
	TradingPair   TradingPair  `gorm:"foreignKey:TradingPairID"`
	GridType      string       `gorm:"type:varchar(20);not null"` // arithmetic, geometric, dynamic
	LowerPrice    float64      `gorm:"type:decimal(20,8);not null"`
	UpperPrice    float64      `gorm:"type:decimal(20,8);not null"`
	GridCount     int          `gorm:"not null"`
	AmountPerGrid float64      `gorm:"type:decimal(20,8);not null"`
	GridSpacing   float64      `gorm:"type:decimal(10,4)"`
	Status        string       `gorm:"type:varchar(20);default:'active';index"` // active, paused, stopped
	StopLoss      float64      `gorm:"type:decimal(10,4);default:-0.05"`
	TakeProfit    float64      `gorm:"type:decimal(10,4);default:0.15"`
	MaxDailyLoss  float64      `gorm:"type:decimal(10,4);default:-0.03"`
	CreatedAt     time.Time    `gorm:"default:now()"`
	UpdatedAt     time.Time    `gorm:"default:now()"`
	Orders        []GridOrder  `gorm:"foreignKey:GridConfigID"`
	TradeHistory  []TradeHistory `gorm:"foreignKey:GridConfigID"`
}

// TableName 指定資料表名稱
func (GridConfig) TableName() string {
	return "grid_configs"
}

// IsActive 檢查網格是否啟用
func (g *GridConfig) IsActive() bool {
	return g.Status == "active"
}

// IsPaused 檢查網格是否暫停
func (g *GridConfig) IsPaused() bool {
	return g.Status == "paused"
}

// IsStopped 檢查網格是否停止
func (g *GridConfig) IsStopped() bool {
	return g.Status == "stopped"
}

