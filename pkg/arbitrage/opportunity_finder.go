package arbitrage

import (
	"fmt"
	"math"
	"sort"

	"go.uber.org/zap"
)

// OpportunityFinder 套利機會識別器
type OpportunityFinder struct {
	priceMonitor *PriceMonitor
	config       *ArbitrageConfig
	logger       *zap.Logger
}

// NewOpportunityFinder 建立套利機會識別器
func NewOpportunityFinder(monitor *PriceMonitor, config *ArbitrageConfig, logger *zap.Logger) *OpportunityFinder {
	return &OpportunityFinder{
		priceMonitor: monitor,
		config:       config,
		logger:       logger,
	}
}

// FindCrossExchangeOpportunities 尋找跨交易所套利機會
func (of *OpportunityFinder) FindCrossExchangeOpportunities(symbol string) []*Opportunity {
	prices := of.priceMonitor.GetAllPrices(symbol)
	opportunities := make([]*Opportunity, 0)

	// 過濾啟用的交易所
	enabledPrices := make(map[string]*PriceData)
	for _, exchangeName := range of.config.EnabledExchanges {
		if price, exists := prices[exchangeName]; exists {
			// 檢查價格是否過期（超過 5 秒視為無效）
			if !of.priceMonitor.IsPriceStale(price, 5000) {
				enabledPrices[exchangeName] = price
			}
		}
	}

	// 比較所有交易所對
	exchanges := make([]string, 0, len(enabledPrices))
	for exchangeName := range enabledPrices {
		exchanges = append(exchanges, exchangeName)
	}

	of.logger.Debug("Finding arbitrage opportunities",
		zap.String("symbol", symbol),
		zap.Int("exchanges_count", len(exchanges)),
	)

	for i := 0; i < len(exchanges); i++ {
		for j := i + 1; j < len(exchanges); j++ {
			exchangeA := exchanges[i]
			exchangeB := exchanges[j]

			priceA := enabledPrices[exchangeA]
			priceB := enabledPrices[exchangeB]

			if priceA == nil || priceB == nil {
				continue
			}

			// 計算套利機會（買低賣高）
			opp := of.calculateOpportunity(exchangeA, exchangeB, priceA, priceB, symbol)
			if opp != nil && opp.SpreadPercentage >= of.config.MinSpreadPercentage {
				opportunities = append(opportunities, opp)
				
				of.logger.Info("Arbitrage opportunity found",
					zap.String("symbol", symbol),
					zap.String("buy_at", exchangeA),
					zap.String("sell_at", exchangeB),
					zap.Float64("spread", opp.SpreadPercentage),
					zap.Float64("expected_profit", opp.ExpectedProfit),
				)
			}

			// 反向檢查
			oppReverse := of.calculateOpportunity(exchangeB, exchangeA, priceB, priceA, symbol)
			if oppReverse != nil && oppReverse.SpreadPercentage >= of.config.MinSpreadPercentage {
				opportunities = append(opportunities, oppReverse)
				
				of.logger.Info("Arbitrage opportunity found",
					zap.String("symbol", symbol),
					zap.String("buy_at", exchangeB),
					zap.String("sell_at", exchangeA),
					zap.Float64("spread", oppReverse.SpreadPercentage),
					zap.Float64("expected_profit", oppReverse.ExpectedProfit),
				)
			}
		}
	}

	return opportunities
}

// calculateOpportunity 計算套利機會
func (of *OpportunityFinder) calculateOpportunity(
	buyExchange, sellExchange string,
	buyPrice, sellPrice *PriceData,
	symbol string,
) *Opportunity {
	// 在 buyExchange 買入價格（ask）
	buyAt := buyPrice.AskPrice
	// 在 sellExchange 賣出價格（bid）
	sellAt := sellPrice.BidPrice

	if buyAt <= 0 || sellAt <= 0 {
		return nil
	}

	if buyAt >= sellAt {
		return nil // 沒有套利空間
	}

	// 計算價差百分比
	spreadPercentage := ((sellAt - buyAt) / buyAt) * 100

	// 估算費用
	// MEXC 的 maker 手續費為 0%，其他交易所約 0.1%
	buyFee := buyAt * of.getFeeRate(buyExchange, "maker")
	sellFee := sellAt * of.getFeeRate(sellExchange, "taker")
	totalFees := buyFee + sellFee

	// 計算預期利潤（每單位）
	expectedProfit := (sellAt - buyAt) - totalFees

	// 如果考慮費用後仍有利潤
	if expectedProfit <= 0 {
		return nil
	}

	return &Opportunity{
		ID:                fmt.Sprintf("%s-%s-%s-%d", buyExchange, sellExchange, symbol, buyPrice.Timestamp.Unix()),
		Type:              CrossExchange,
		ExchangeA:         buyExchange,
		ExchangeB:         sellExchange,
		Symbol:            symbol,
		PriceA:            buyAt,
		PriceB:            sellAt,
		SpreadPercentage:  spreadPercentage,
		ExpectedProfit:    expectedProfit,
		MinProfitRequired: of.config.MinProfitAmount,
		Status:            StatusIdentified,
		CreatedAt:         buyPrice.Timestamp,
	}
}

// getFeeRate 獲取交易所的手續費率
func (of *OpportunityFinder) getFeeRate(exchangeName, orderType string) float64 {
	// 根據交易所返回實際費率
	feeRates := map[string]map[string]float64{
		"mexc":     {"maker": 0.0000, "taker": 0.0010},    // 0% / 0.1%
		"binance":  {"maker": 0.00075, "taker": 0.00075},  // 0.075% / 0.075% (BNB)
		"bybit":    {"maker": 0.00025, "taker": 0.00075},  // 0.025% / 0.075%
		"okx":      {"maker": 0.0006, "taker": 0.0008},    // 0.06% / 0.08%
		"kucoin":   {"maker": 0.0010, "taker": 0.0010},    // 0.1% / 0.1%
		"gateio":   {"maker": 0.0010, "taker": 0.0020},    // 0.1% / 0.2%
		"bitget":   {"maker": 0.0008, "taker": 0.0008},    // 0.08% / 0.08%
		"bingx":    {"maker": 0.0010, "taker": 0.0010},    // 0.1% / 0.1%
		"whitebit": {"maker": 0.0010, "taker": 0.0010},    // 0.1% / 0.1%
		"kraken":   {"maker": 0.0000, "taker": 0.0040},    // 0% / 0.4%
	}

	if rates, exists := feeRates[exchangeName]; exists {
		if rate, exists := rates[orderType]; exists {
			return rate
		}
	}

	// 預設費率 0.1%
	return 0.001
}

// CalculateOptimalQuantity 計算最優交易量
func (of *OpportunityFinder) CalculateOptimalQuantity(opp *Opportunity, availableBalance float64) float64 {
	// 考慮最大倉位限制
	maxQuantity := of.config.MaxPositionSize / opp.PriceA

	// 考慮可用餘額
	balanceQuantity := availableBalance / opp.PriceA

	// 取最小值
	quantity := math.Min(maxQuantity, balanceQuantity)

	// 確保利潤大於最小要求
	expectedTotalProfit := opp.ExpectedProfit * quantity
	if expectedTotalProfit < of.config.MinProfitAmount {
		return 0
	}

	return quantity
}

// FilterBestOpportunities 篩選最佳套利機會
func (of *OpportunityFinder) FilterBestOpportunities(opportunities []*Opportunity, topN int) []*Opportunity {
	if len(opportunities) == 0 {
		return opportunities
	}

	// 按預期利潤排序（從大到小）
	sort.Slice(opportunities, func(i, j int) bool {
		return opportunities[i].ExpectedProfit > opportunities[j].ExpectedProfit
	})

	// 返回前 N 個最佳機會
	if len(opportunities) <= topN {
		return opportunities
	}

	return opportunities[:topN]
}

// ValidateOpportunity 驗證套利機會的有效性
func (of *OpportunityFinder) ValidateOpportunity(opp *Opportunity) error {
	// 檢查價差是否仍然存在
	priceA := of.priceMonitor.GetPrice(opp.ExchangeA, opp.Symbol)
	priceB := of.priceMonitor.GetPrice(opp.ExchangeB, opp.Symbol)

	if priceA == nil || priceB == nil {
		return fmt.Errorf("price data not available")
	}

	// 檢查價格是否過期
	if of.priceMonitor.IsPriceStale(priceA, 3000) || of.priceMonitor.IsPriceStale(priceB, 3000) {
		return fmt.Errorf("price data is stale")
	}

	// 重新計算價差
	currentSpread := ((priceB.BidPrice - priceA.AskPrice) / priceA.AskPrice) * 100

	// 價差變化超過 20% 視為無效
	spreadChange := math.Abs(currentSpread - opp.SpreadPercentage)
	if spreadChange > 0.2 {
		return fmt.Errorf("spread changed significantly: %.2f%% -> %.2f%%", opp.SpreadPercentage, currentSpread)
	}

	return nil
}

