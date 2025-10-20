package arbitrage

import (
	"context"
	"sync"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"go.uber.org/zap"
)

// PriceMonitor 多交易所價格監控器
type PriceMonitor struct {
	exchanges  map[string]exchange.Exchange
	priceCache map[string]map[string]*PriceData // exchange -> symbol -> price
	mu         sync.RWMutex
	logger     *zap.Logger
	updateChan chan *PriceData
}

// NewPriceMonitor 建立價格監控器
func NewPriceMonitor(exchanges map[string]exchange.Exchange, logger *zap.Logger) *PriceMonitor {
	return &PriceMonitor{
		exchanges:  exchanges,
		priceCache: make(map[string]map[string]*PriceData),
		logger:     logger,
		updateChan: make(chan *PriceData, 1000),
	}
}

// Start 啟動價格監控
func (pm *PriceMonitor) Start(ctx context.Context, symbols []string, intervalMs int) {
	ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
	defer ticker.Stop()

	pm.logger.Info("Price monitor started",
		zap.Int("exchanges", len(pm.exchanges)),
		zap.Int("symbols", len(symbols)),
		zap.Int("interval_ms", intervalMs),
	)

	for {
		select {
		case <-ticker.C:
			pm.fetchAllPrices(symbols)
		case <-ctx.Done():
			pm.logger.Info("Price monitor stopped")
			return
		}
	}
}

// fetchAllPrices 獲取所有交易所的價格
func (pm *PriceMonitor) fetchAllPrices(symbols []string) {
	var wg sync.WaitGroup

	for exchangeName, exch := range pm.exchanges {
		for _, symbol := range symbols {
			wg.Add(1)

			go func(exName, sym string, ex exchange.Exchange) {
				defer wg.Done()

				ticker, err := ex.FetchTicker(sym)
				if err != nil {
					pm.logger.Debug("Failed to fetch ticker",
						zap.String("exchange", exName),
						zap.String("symbol", sym),
						zap.Error(err),
					)
					return
				}

				priceData := &PriceData{
					Exchange:  exName,
					Symbol:    sym,
					BidPrice:  ticker.BidPrice,
					AskPrice:  ticker.AskPrice,
					Timestamp: time.Now(),
				}

				pm.updatePrice(priceData)
				
				// 非阻塞式發送到更新頻道
				select {
				case pm.updateChan <- priceData:
				default:
					// 頻道滿了，跳過這次更新
				}
			}(exchangeName, symbol, exch)
		}
	}

	wg.Wait()
}

// updatePrice 更新價格緩存
func (pm *PriceMonitor) updatePrice(data *PriceData) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.priceCache[data.Exchange]; !exists {
		pm.priceCache[data.Exchange] = make(map[string]*PriceData)
	}

	pm.priceCache[data.Exchange][data.Symbol] = data
}

// GetPrice 獲取指定交易所的價格
func (pm *PriceMonitor) GetPrice(exchangeName, symbol string) *PriceData {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if exchangePrices, exists := pm.priceCache[exchangeName]; exists {
		return exchangePrices[symbol]
	}

	return nil
}

// GetAllPrices 獲取指定交易對在所有交易所的價格
func (pm *PriceMonitor) GetAllPrices(symbol string) map[string]*PriceData {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	prices := make(map[string]*PriceData)
	for exchangeName, symbolPrices := range pm.priceCache {
		if price, exists := symbolPrices[symbol]; exists {
			prices[exchangeName] = price
		}
	}

	return prices
}

// GetUpdateChannel 獲取價格更新頻道
func (pm *PriceMonitor) GetUpdateChannel() <-chan *PriceData {
	return pm.updateChan
}

// GetCachedExchanges 獲取已緩存價格的交易所列表
func (pm *PriceMonitor) GetCachedExchanges() []string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	exchanges := make([]string, 0, len(pm.priceCache))
	for exchangeName := range pm.priceCache {
		exchanges = append(exchanges, exchangeName)
	}

	return exchanges
}

// IsPriceStale 檢查價格是否過期
func (pm *PriceMonitor) IsPriceStale(price *PriceData, maxAgeMs int) bool {
	if price == nil {
		return true
	}

	age := time.Since(price.Timestamp)
	return age > time.Duration(maxAgeMs)*time.Millisecond
}

