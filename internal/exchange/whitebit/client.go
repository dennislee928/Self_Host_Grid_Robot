package whitebit

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"go.uber.org/zap"
)

const (
	baseURL = "https://whitebit.com"
)

// Client WhiteBit 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config WhiteBit 客戶端配置
type Config struct {
	APIKey    string
	APISecret string
	Logger    *zap.Logger
}

// NewClient 建立新的 WhiteBit 客戶端
func NewClient(config *Config) *Client {
	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(160), // WhiteBit: 10000/min ≈ 160 req/s
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "whitebit"
}

// FetchBalance 獲取指定資產的餘額
func (c *Client) FetchBalance(asset string) (*exchange.Balance, error) {
	balances, err := c.FetchAllBalances()
	if err != nil {
		return nil, err
	}

	if balance, exists := balances[asset]; exists {
		return balance, nil
	}

	return &exchange.Balance{
		Asset:  asset,
		Free:   0,
		Locked: 0,
		Total:  0,
	}, nil
}

// FetchAllBalances 獲取所有資產餘額
func (c *Client) FetchAllBalances() (map[string]*exchange.Balance, error) {
	bodyMap := map[string]interface{}{}
	bodyBytes, _ := json.Marshal(bodyMap)

	var response map[string]struct {
		Available string `json:"available"`
		Freeze    string `json:"freeze"`
	}

	err := c.signedRequest(context.Background(), "/api/v4/trade-account/balance", string(bodyBytes), &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	balances := make(map[string]*exchange.Balance)
	for asset, b := range response {
		available, _ := strconv.ParseFloat(b.Available, 64)
		freeze, _ := strconv.ParseFloat(b.Freeze, 64)

		balances[asset] = &exchange.Balance{
			Asset:  asset,
			Free:   available,
			Locked: freeze,
			Total:  available + freeze,
		}
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	bodyMap := map[string]interface{}{
		"market":     symbol,
		"side":       mapSide(side),
		"amount":     strconv.FormatFloat(amount, 'f', 8, 64),
		"price":      strconv.FormatFloat(price, 'f', 8, 64),
		"clientOrderId": fmt.Sprintf("%d", time.Now().UnixNano()),
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		OrderID        int64  `json:"orderId"`
		ClientOrderID  string `json:"clientOrderId"`
		Market         string `json:"market"`
		Side           string `json:"side"`
		Type           string `json:"type"`
		Timestamp      int64  `json:"timestamp"`
		Amount         string `json:"amount"`
		Price          string `json:"price"`
	}

	err := c.signedRequest(context.Background(), "/api/v4/order/new", string(bodyBytes), &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	qty, _ := strconv.ParseFloat(response.Amount, 64)
	priceVal, _ := strconv.ParseFloat(response.Price, 64)

	return &exchange.Order{
		ID:        strconv.FormatInt(response.OrderID, 10),
		Symbol:    response.Market,
		Side:      unmapSide(response.Side),
		Type:      exchange.OrderTypeLimit,
		Price:     priceVal,
		Quantity:  qty,
		Status:    exchange.OrderStatusPending,
		CreatedAt: time.Unix(response.Timestamp, 0),
		UpdatedAt: time.Unix(response.Timestamp, 0),
	}, nil
}

// CancelOrder 取消訂單
func (c *Client) CancelOrder(orderID string, symbol string) error {
	bodyMap := map[string]interface{}{
		"market":  symbol,
		"orderId": orderID,
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		OrderID int64  `json:"orderId"`
		Market  string `json:"market"`
	}

	err := c.signedRequest(context.Background(), "/api/v4/order/cancel", string(bodyBytes), &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	bodyMap := map[string]interface{}{
		"market":  symbol,
		"orderId": orderID,
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		OrderID    int64  `json:"id"`
		Market     string `json:"market"`
		Side       string `json:"side"`
		Type       string `json:"type"`
		Price      string `json:"price"`
		Amount     string `json:"amount"`
		DealStock  string `json:"dealStock"`
		Status     int    `json:"status"`
		CreatedAt  int64  `json:"ctime"`
		UpdatedAt  int64  `json:"mtime"`
	}

	err := c.signedRequest(context.Background(), "/api/v4/trade-account/order", string(bodyBytes), &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	price, _ := strconv.ParseFloat(response.Price, 64)
	amount, _ := strconv.ParseFloat(response.Amount, 64)
	dealStock, _ := strconv.ParseFloat(response.DealStock, 64)

	return &exchange.Order{
		ID:          strconv.FormatInt(response.OrderID, 10),
		Symbol:      response.Market,
		Side:        unmapSide(response.Side),
		Type:        mapOrderType(response.Type),
		Price:       price,
		Quantity:    amount,
		ExecutedQty: dealStock,
		Status:      mapStatus(response.Status),
		CreatedAt:   time.Unix(response.CreatedAt, 0),
		UpdatedAt:   time.Unix(response.UpdatedAt, 0),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	bodyMap := map[string]interface{}{
		"market": symbol,
		"limit":  100,
		"offset": 0,
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response []struct {
		OrderID   int64  `json:"id"`
		Market    string `json:"market"`
		Side      string `json:"side"`
		Type      string `json:"type"`
		Price     string `json:"price"`
		Amount    string `json:"amount"`
		DealStock string `json:"dealStock"`
		Status    int    `json:"status"`
		CreatedAt int64  `json:"ctime"`
		UpdatedAt int64  `json:"mtime"`
	}

	err := c.signedRequest(context.Background(), "/api/v4/trade-account/executed-history", string(bodyBytes), &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	orders := make([]*exchange.Order, 0, len(response))
	for _, o := range response {
		if o.Status != 1 { // 1 = active
			continue
		}

		price, _ := strconv.ParseFloat(o.Price, 64)
		amount, _ := strconv.ParseFloat(o.Amount, 64)
		dealStock, _ := strconv.ParseFloat(o.DealStock, 64)

		orders = append(orders, &exchange.Order{
			ID:          strconv.FormatInt(o.OrderID, 10),
			Symbol:      o.Market,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.Type),
			Price:       price,
			Quantity:    amount,
			ExecutedQty: dealStock,
			Status:      mapStatus(o.Status),
			CreatedAt:   time.Unix(o.CreatedAt, 0),
			UpdatedAt:   time.Unix(o.UpdatedAt, 0),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	var response map[string]struct {
		LastPrice string `json:"lastPrice"`
		Bid       string `json:"bid"`
		Ask       string `json:"ask"`
		Volume    string `json:"volume"`
	}

	endpoint := fmt.Sprintf("/api/v4/public/ticker?market=%s", symbol)
	err := c.publicRequest(context.Background(), endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	data, exists := response[symbol]
	if !exists {
		return nil, fmt.Errorf("ticker not found for symbol: %s", symbol)
	}

	lastPrice, _ := strconv.ParseFloat(data.LastPrice, 64)
	bidPrice, _ := strconv.ParseFloat(data.Bid, 64)
	askPrice, _ := strconv.ParseFloat(data.Ask, 64)
	volume, _ := strconv.ParseFloat(data.Volume, 64)

	return &exchange.Ticker{
		Symbol:    symbol,
		LastPrice: lastPrice,
		BidPrice:  bidPrice,
		AskPrice:  askPrice,
		Volume:    volume,
		Timestamp: time.Now(),
	}, nil
}

// TestConnection 測試連線是否正常
func (c *Client) TestConnection() error {
	var response struct {
		Time int64 `json:"time"`
	}

	err := c.publicRequest(context.Background(), "/api/v4/public/time", &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, endpoint, body string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	nonce := strconv.FormatInt(time.Now().UnixMilli(), 10)
	payload := endpoint + body + nonce
	signature := c.sign(payload)

	fullURL := c.baseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, strings.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TXC-APIKEY", c.apiKey)
	req.Header.Set("X-TXC-PAYLOAD", payload)
	req.Header.Set("X-TXC-SIGNATURE", signature)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error: %s", string(respBody))
	}

	return json.Unmarshal(respBody, result)
}

// publicRequest 發送公開請求
func (c *Client) publicRequest(ctx context.Context, endpoint string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	fullURL := c.baseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return json.Unmarshal(body, result)
}

// sign 生成 HMAC SHA512 簽名
func (c *Client) sign(payload string) string {
	mac := hmac.New(sha512.New, []byte(c.apiSecret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// Helper functions

func mapSide(side string) string {
	if side == exchange.OrderSideBuy {
		return "buy"
	}
	return "sell"
}

func unmapSide(side string) string {
	return side // WhiteBit 使用小寫，與我們的格式一致
}

func mapStatus(status int) string {
	switch status {
	case 1: // active
		return exchange.OrderStatusPending
	case 2: // finished
		return exchange.OrderStatusFilled
	case 3: // cancelled
		return exchange.OrderStatusCancelled
	default:
		return exchange.OrderStatusFailed
	}
}

func mapOrderType(orderType string) string {
	if orderType == "limit" {
		return exchange.OrderTypeLimit
	}
	return exchange.OrderTypeMarket
}

var _ exchange.Exchange = (*Client)(nil) // 確保實作了 Exchange 介面

