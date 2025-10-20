package service

import (
	"context"
	"fmt"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"github.com/dennislee/grid-trading-bot/internal/model"
	"github.com/dennislee/grid-trading-bot/internal/repository"
	"go.uber.org/zap"
)

// OrderManager 訂單管理器
type OrderManager struct {
	repo       *repository.GridRepository
	exchange   exchange.Exchange
	retryConfig *exchange.RetryConfig
	logger     *zap.Logger
}

// NewOrderManager 建立新的訂單管理器
func NewOrderManager(
	repo *repository.GridRepository,
	exch exchange.Exchange,
	logger *zap.Logger,
) *OrderManager {
	return &OrderManager{
		repo:       repo,
		exchange:   exch,
		retryConfig: exchange.DefaultRetryConfig(),
		logger:     logger,
	}
}

// PlaceOrderWithRetry 使用指數退避重試機制下單
func (m *OrderManager) PlaceOrderWithRetry(ctx context.Context, order *model.GridOrder) error {
	m.logger.Info("Placing order with retry",
		zap.String("symbol", order.GridConfig.TradingPair.Symbol),
		zap.String("side", order.Side),
		zap.Float64("price", order.Price),
		zap.Float64("quantity", order.Quantity),
	)

	var exchangeOrder *exchange.Order
	var err error

	// 使用指數退避重試
	err = exchange.ExponentialBackoff(ctx, m.retryConfig, func() error {
		exchangeOrder, err = m.exchange.CreateLimitOrder(
			order.GridConfig.TradingPair.Symbol,
			order.Side,
			order.Quantity,
			order.Price,
		)
		return err
	})

	if err != nil {
		// 記錄失敗訂單
		order.Status = "failed"
		order.ErrorMessage = err.Error()
		if updateErr := m.repo.UpdateOrder(order); updateErr != nil {
			m.logger.Error("Failed to update failed order", zap.Error(updateErr))
		}
		return fmt.Errorf("place order failed after retries: %w", err)
	}

	// 更新訂單資訊
	order.ExchangeOrderID = exchangeOrder.ID
	order.Status = "pending"
	if err := m.repo.UpdateOrder(order); err != nil {
		m.logger.Error("Failed to update order", zap.Error(err))
		return err
	}

	m.logger.Info("Order placed successfully",
		zap.String("order_id", exchangeOrder.ID),
		zap.String("symbol", order.GridConfig.TradingPair.Symbol),
	)

	return nil
}

// CheckOrderStatus 檢查訂單狀態
func (m *OrderManager) CheckOrderStatus(ctx context.Context, order *model.GridOrder) error {
	if order.ExchangeOrderID == "" {
		return fmt.Errorf("order has no exchange order ID")
	}

	exchangeOrder, err := m.exchange.FetchOrder(
		order.ExchangeOrderID,
		order.GridConfig.TradingPair.Symbol,
	)
	if err != nil {
		return fmt.Errorf("fetch order status failed: %w", err)
	}

	// 更新訂單狀態
	order.Status = exchangeOrder.Status
	if exchangeOrder.Status == exchange.OrderStatusFilled {
		now := time.Now()
		order.FilledAt = &now
	}

	return m.repo.UpdateOrder(order)
}

// CancelOrder 取消訂單
func (m *OrderManager) CancelOrder(ctx context.Context, order *model.GridOrder) error {
	if order.ExchangeOrderID == "" {
		return fmt.Errorf("order has no exchange order ID")
	}

	m.logger.Info("Cancelling order",
		zap.String("order_id", order.ExchangeOrderID),
		zap.String("symbol", order.GridConfig.TradingPair.Symbol),
	)

	err := exchange.ExponentialBackoff(ctx, m.retryConfig, func() error {
		return m.exchange.CancelOrder(
			order.ExchangeOrderID,
			order.GridConfig.TradingPair.Symbol,
		)
	})

	if err != nil {
		order.ErrorMessage = fmt.Sprintf("cancel failed: %v", err)
		m.repo.UpdateOrder(order)
		return fmt.Errorf("cancel order failed: %w", err)
	}

	order.Status = "cancelled"
	return m.repo.UpdateOrder(order)
}

// BatchPlaceOrders 批次下單（避免速率限制）
func (m *OrderManager) BatchPlaceOrders(ctx context.Context, orders []*model.GridOrder, batchSize int) error {
	m.logger.Info("Batch placing orders",
		zap.Int("total_orders", len(orders)),
		zap.Int("batch_size", batchSize),
	)

	for i := 0; i < len(orders); i += batchSize {
		end := i + batchSize
		if end > len(orders) {
			end = len(orders)
		}

		batch := orders[i:end]

		// 並發處理批次中的訂單
		for _, order := range batch {
			if err := m.PlaceOrderWithRetry(ctx, order); err != nil {
				m.logger.Error("Failed to place order in batch",
					zap.Error(err),
					zap.Uint("order_id", order.ID),
				)
				// 繼續處理其他訂單
				continue
			}
		}

		// 批次間延遲，避免速率限制
		if end < len(orders) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(1 * time.Second):
			}
		}
	}

	return nil
}

// HandleInsufficientBalance 處理餘額不足錯誤
func (m *OrderManager) HandleInsufficientBalance(gridID uint) error {
	m.logger.Warn("Handling insufficient balance",
		zap.Uint("grid_id", gridID),
	)

	// 獲取網格配置
	config, err := m.repo.GetConfig(gridID)
	if err != nil {
		return err
	}

	// 暫停網格
	config.Status = "paused"
	if err := m.repo.UpdateConfig(config); err != nil {
		return err
	}

	m.logger.Info("Grid paused due to insufficient balance",
		zap.Uint("grid_id", gridID),
	)

	// TODO: 發送通知給用戶

	return nil
}

// SyncPendingOrders 同步待處理訂單狀態
func (m *OrderManager) SyncPendingOrders(ctx context.Context, gridConfigID uint) error {
	orders, err := m.repo.GetPendingOrders(gridConfigID)
	if err != nil {
		return err
	}

	m.logger.Info("Syncing pending orders",
		zap.Int("count", len(orders)),
	)

	for _, order := range orders {
		if err := m.CheckOrderStatus(ctx, order); err != nil {
			m.logger.Error("Failed to check order status",
				zap.Error(err),
				zap.Uint("order_id", order.ID),
			)
			continue
		}
	}

	return nil
}

