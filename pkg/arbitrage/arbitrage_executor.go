package arbitrage

import (
	"context"
	"fmt"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"go.uber.org/zap"
)

// ArbitrageExecutor 套利執行引擎
type ArbitrageExecutor struct {
	exchanges map[string]exchange.Exchange
	config    *ArbitrageConfig
	logger    *zap.Logger
}

// NewArbitrageExecutor 建立套利執行器
func NewArbitrageExecutor(exchanges map[string]exchange.Exchange, config *ArbitrageConfig, logger *zap.Logger) *ArbitrageExecutor {
	return &ArbitrageExecutor{
		exchanges: exchanges,
		config:    config,
		logger:    logger,
	}
}

// Execute 執行套利交易
func (ae *ArbitrageExecutor) Execute(ctx context.Context, opp *Opportunity, quantity float64) (*ExecutionResult, error) {
	startTime := time.Now()

	result := &ExecutionResult{
		OpportunityID: opp.ID,
	}

	ae.logger.Info("Executing arbitrage opportunity",
		zap.String("type", string(opp.Type)),
		zap.String("buy_exchange", opp.ExchangeA),
		zap.String("sell_exchange", opp.ExchangeB),
		zap.String("symbol", opp.Symbol),
		zap.Float64("spread", opp.SpreadPercentage),
		zap.Float64("quantity", quantity),
	)

	// 同時在兩個交易所下單（並發執行以降低時間窗口風險）
	buyOrderChan := make(chan *TradeResult, 1)
	sellOrderChan := make(chan *TradeResult, 1)

	// 買單
	go func() {
		buyResult, err := ae.placeBuyOrder(ctx, opp.ExchangeA, opp.Symbol, quantity, opp.PriceA)
		if err != nil {
			ae.logger.Error("Buy order failed", zap.Error(err))
			buyOrderChan <- &TradeResult{Error: err}
			return
		}
		buyOrderChan <- buyResult
	}()

	// 賣單
	go func() {
		sellResult, err := ae.placeSellOrder(ctx, opp.ExchangeB, opp.Symbol, quantity, opp.PriceB)
		if err != nil {
			ae.logger.Error("Sell order failed", zap.Error(err))
			sellOrderChan <- &TradeResult{Error: err}
			return
		}
		sellOrderChan <- sellResult
	}()

	// 等待兩個訂單完成
	buyResult := <-buyOrderChan
	sellResult := <-sellOrderChan

	result.BuyOrder = buyResult
	result.SellOrder = sellResult
	result.ExecutionTime = time.Since(startTime)

	// 檢查執行狀態
	if buyResult.Error != nil || sellResult.Error != nil {
		result.Success = false
		if buyResult.Error != nil {
			result.Error = buyResult.Error
		} else {
			result.Error = sellResult.Error
		}

		// 如果一邊成功一邊失敗，需要處理風險（可能需要平倉）
		ae.handlePartialExecution(buyResult, sellResult)

		return result, result.Error
	}

	// 計算實際利潤
	result.GrossProfit = (sellResult.Price * sellResult.Quantity) - (buyResult.Price * buyResult.Quantity)
	result.TotalFees = buyResult.Fee + sellResult.Fee
	result.NetProfit = result.GrossProfit - result.TotalFees
	result.Success = true

	ae.logger.Info("Arbitrage executed successfully",
		zap.Float64("gross_profit", result.GrossProfit),
		zap.Float64("total_fees", result.TotalFees),
		zap.Float64("net_profit", result.NetProfit),
		zap.Duration("execution_time", result.ExecutionTime),
	)

	return result, nil
}

// placeBuyOrder 下買單
func (ae *ArbitrageExecutor) placeBuyOrder(ctx context.Context, exchangeName, symbol string, quantity, price float64) (*TradeResult, error) {
	exch, exists := ae.exchanges[exchangeName]
	if !exists {
		return nil, fmt.Errorf("exchange not found: %s", exchangeName)
	}

	// 調整價格以確保成交（加上滑點）
	adjustedPrice := price * (1 + ae.config.MaxSlippage)

	ae.logger.Debug("Placing buy order",
		zap.String("exchange", exchangeName),
		zap.String("symbol", symbol),
		zap.Float64("quantity", quantity),
		zap.Float64("price", adjustedPrice),
	)

	order, err := exch.CreateLimitOrder(symbol, exchange.OrderSideBuy, quantity, adjustedPrice)
	if err != nil {
		return &TradeResult{Error: err}, err
	}

	// 計算手續費
	fee := order.Price * quantity * ae.getFeeRate(exchangeName, "taker")

	return &TradeResult{
		Exchange:   exchangeName,
		OrderID:    order.ID,
		Side:       exchange.OrderSideBuy,
		Symbol:     symbol,
		Price:      order.Price,
		Quantity:   quantity,
		Fee:        fee,
		ExecutedAt: time.Now(),
		Error:      nil,
	}, nil
}

// placeSellOrder 下賣單
func (ae *ArbitrageExecutor) placeSellOrder(ctx context.Context, exchangeName, symbol string, quantity, price float64) (*TradeResult, error) {
	exch, exists := ae.exchanges[exchangeName]
	if !exists {
		return nil, fmt.Errorf("exchange not found: %s", exchangeName)
	}

	// 調整價格以確保成交（減去滑點）
	adjustedPrice := price * (1 - ae.config.MaxSlippage)

	ae.logger.Debug("Placing sell order",
		zap.String("exchange", exchangeName),
		zap.String("symbol", symbol),
		zap.Float64("quantity", quantity),
		zap.Float64("price", adjustedPrice),
	)

	order, err := exch.CreateLimitOrder(symbol, exchange.OrderSideSell, quantity, adjustedPrice)
	if err != nil {
		return &TradeResult{Error: err}, err
	}

	// 計算手續費
	fee := order.Price * quantity * ae.getFeeRate(exchangeName, "taker")

	return &TradeResult{
		Exchange:   exchangeName,
		OrderID:    order.ID,
		Side:       exchange.OrderSideSell,
		Symbol:     symbol,
		Price:      order.Price,
		Quantity:   quantity,
		Fee:        fee,
		ExecutedAt: time.Now(),
		Error:      nil,
	}, nil
}

// getFeeRate 獲取交易所的手續費率
func (ae *ArbitrageExecutor) getFeeRate(exchangeName, orderType string) float64 {
	feeRates := map[string]map[string]float64{
		"mexc":     {"maker": 0.0000, "taker": 0.0010},
		"binance":  {"maker": 0.00075, "taker": 0.00075},
		"bybit":    {"maker": 0.00025, "taker": 0.00075},
		"okx":      {"maker": 0.0006, "taker": 0.0008},
		"kucoin":   {"maker": 0.0010, "taker": 0.0010},
		"gateio":   {"maker": 0.0010, "taker": 0.0020},
		"bitget":   {"maker": 0.0008, "taker": 0.0008},
		"bingx":    {"maker": 0.0010, "taker": 0.0010},
		"whitebit": {"maker": 0.0010, "taker": 0.0010},
		"kraken":   {"maker": 0.0000, "taker": 0.0040},
	}

	if rates, exists := feeRates[exchangeName]; exists {
		if rate, exists := rates[orderType]; exists {
			return rate
		}
	}

	return 0.001 // 預設費率 0.1%
}

// handlePartialExecution 處理部分執行（風險管理）
func (ae *ArbitrageExecutor) handlePartialExecution(buyResult, sellResult *TradeResult) {
	ae.logger.Warn("Partial execution detected - manual intervention may be required",
		zap.Bool("buy_success", buyResult.Error == nil),
		zap.Bool("sell_success", sellResult.Error == nil),
	)

	// 記錄詳細資訊以便手動處理
	if buyResult.Error == nil {
		ae.logger.Warn("Buy order succeeded but sell failed",
			zap.String("buy_exchange", buyResult.Exchange),
			zap.String("buy_order_id", buyResult.OrderID),
			zap.Float64("quantity", buyResult.Quantity),
		)
	}

	if sellResult.Error == nil {
		ae.logger.Warn("Sell order succeeded but buy failed",
			zap.String("sell_exchange", sellResult.Exchange),
			zap.String("sell_order_id", sellResult.OrderID),
			zap.Float64("quantity", sellResult.Quantity),
		)
	}

	// TODO: 實作自動平倉邏輯
	// - 如果買單成功但賣單失敗，在買單交易所賣出
	// - 如果賣單成功但買單失敗，在賣單交易所買入
	// - 或發送緊急通知要求人工干預
}

// ValidateBalances 驗證兩個交易所的餘額是否充足
func (ae *ArbitrageExecutor) ValidateBalances(ctx context.Context, opp *Opportunity, quantity float64) error {
	// 獲取買入交易所的 USDT 餘額
	buyExch, exists := ae.exchanges[opp.ExchangeA]
	if !exists {
		return fmt.Errorf("buy exchange not found: %s", opp.ExchangeA)
	}

	// 假設使用 USDT 作為報價貨幣
	quoteAsset := "USDT" // TODO: 從 symbol 中解析
	buyBalance, err := buyExch.FetchBalance(quoteAsset)
	if err != nil {
		return fmt.Errorf("failed to fetch buy exchange balance: %w", err)
	}

	requiredAmount := opp.PriceA * quantity * 1.01 // 加 1% 緩衝
	if buyBalance.Free < requiredAmount {
		return fmt.Errorf("insufficient balance on %s: required=%.2f, available=%.2f",
			opp.ExchangeA, requiredAmount, buyBalance.Free)
	}

	// 獲取賣出交易所的基礎貨幣餘額
	sellExch, exists := ae.exchanges[opp.ExchangeB]
	if !exists {
		return fmt.Errorf("sell exchange not found: %s", opp.ExchangeB)
	}

	baseAsset := "BTC" // TODO: 從 symbol 中解析
	sellBalance, err := sellExch.FetchBalance(baseAsset)
	if err != nil {
		return fmt.Errorf("failed to fetch sell exchange balance: %w", err)
	}

	if sellBalance.Free < quantity {
		return fmt.Errorf("insufficient %s balance on %s: required=%.8f, available=%.8f",
			baseAsset, opp.ExchangeB, quantity, sellBalance.Free)
	}

	return nil
}

