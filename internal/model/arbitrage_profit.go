package model

import "time"

// ArbitrageProfit 套利利潤模型
type ArbitrageProfit struct {
	ID               uint                 `gorm:"primaryKey"`
	OpportunityID    uint                 `gorm:"not null;index"`
	Opportunity      ArbitrageOpportunity `gorm:"foreignKey:OpportunityID"`
	GrossProfit      float64              `gorm:"type:decimal(20,8)"`
	TotalFees        float64              `gorm:"type:decimal(20,8)"`
	NetProfit        float64              `gorm:"type:decimal(20,8)"`
	ProfitPercentage float64              `gorm:"type:decimal(10,4)"`
	ExecutionTimeMs  int                  `gorm:"type:int"`
	CreatedAt        time.Time            `gorm:"default:now();index"`
}

// TableName 指定資料表名稱
func (ArbitrageProfit) TableName() string {
	return "arbitrage_profits"
}

// ROI 計算投資回報率
func (a *ArbitrageProfit) ROI(investmentAmount float64) float64 {
	if investmentAmount <= 0 {
		return 0
	}
	return (a.NetProfit / investmentAmount) * 100
}

