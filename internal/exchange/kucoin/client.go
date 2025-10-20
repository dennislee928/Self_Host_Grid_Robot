package kucoin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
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
	baseURL        = "https://api.kucoin.com"
	testnetBaseURL = "https://openapi-sandbox.kucoin.com"
)

// Client KuCoin 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	passphrase string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config KuCoin 客戶端配置
type Config struct {
	APIKey     string
	APISecret  string
	Passphrase string
	Testnet    bool
	Logger     *zap.Logger
}

// NewClient 建立新的 KuCoin 客戶端
func NewClient(config *Config) *Client {
	baseURL := baseURL
	if config.Testnet {
		baseURL = testnetBaseURL
	}

	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		passphrase: config.Passphrase,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(100), // KuCoin: 3000/30s ≈ 100 req/s
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "kucoin"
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
	var response struct {
		Code string `json:"code"`
		Data []struct {
			Currency  string `json:"currency"`
			Available string `json:"available"`
			Holds     string `json:"holds"`
			Balance   string `json:"balance"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/api/v1/accounts", "", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	if response.Code != "200000" {
		return nil, fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	balances := make(map[string]*exchange.Balance)
	for _, b := range response.Data {
		available, _ := strconv.ParseFloat(b.Available, 64)
		holds, _ := strconv.ParseFloat(b.Holds, 64)
		balance, _ := strconv.ParseFloat(b.Balance, 64)

		if _, exists := balances[b.Currency]; !exists {
			balances[b.Currency] = &exchange.Balance{
				Asset:  b.Currency,
				Free:   0,
				Locked: 0,
				Total:  0,
			}
		}

		balances[b.Currency].Free += available
		balances[b.Currency].Locked += holds
		balances[b.Currency].Total += balance
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	bodyMap := map[string]interface{}{
		"clientOid": fmt.Sprintf("%d", time.Now().UnixNano()),
		"side":      mapSide(side),
		"symbol":    symbol,
		"type":      "limit",
		"price":     strconv.FormatFloat(price, 'f', 8, 64),
		"size":      strconv.FormatFloat(amount, 'f', 8, 64),
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		Code string `json:"code"`
		Data struct {
			OrderID string `json:"orderId"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/api/v1/orders", string(bodyBytes), "application/json", &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if response.Code != "200000" {
		return nil, fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	return &exchange.Order{
		ID:        response.Data.OrderID,
		Symbol:    symbol,
		Side:      side,
		Type:      exchange.OrderTypeLimit,
		Price:     price,
		Quantity:  amount,
		Status:    exchange.OrderStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

// CancelOrder 取消訂單
func (c *Client) CancelOrder(orderID string, symbol string) error {
	var response struct {
		Code string `json:"code"`
	}

	endpoint := "/api/v1/orders/" + orderID
	err := c.signedRequest(context.Background(), http.MethodDelete, endpoint, "", "", &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	if response.Code != "200000" {
		return fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	var response struct {
		Code string `json:"code"`
		Data struct {
			ID            string `json:"id"`
			Symbol        string `json:"symbol"`
			Side          string `json:"side"`
			Type          string `json:"type"`
			Price         string `json:"price"`
			Size          string `json:"size"`
			DealSize      string `json:"dealSize"`
			IsActive      bool   `json:"isActive"`
			CancelExist   bool   `json:"cancelExist"`
			CreatedAt     int64  `json:"createdAt"`
		} `json:"data"`
	}

	endpoint := "/api/v1/orders/" + orderID
	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	if response.Code != "200000" {
		return nil, fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	data := response.Data
	price, _ := strconv.ParseFloat(data.Price, 64)
	size, _ := strconv.ParseFloat(data.Size, 64)
	dealSize, _ := strconv.ParseFloat(data.DealSize, 64)

	status := exchange.OrderStatusPending
	if !data.IsActive {
		if dealSize >= size {
			status = exchange.OrderStatusFilled
		} else if data.CancelExist {
			status = exchange.OrderStatusCancelled
		}
	}

	return &exchange.Order{
		ID:          data.ID,
		Symbol:      data.Symbol,
		Side:        unmapSide(data.Side),
		Type:        mapOrderType(data.Type),
		Price:       price,
		Quantity:    size,
		ExecutedQty: dealSize,
		Status:      status,
		CreatedAt:   time.UnixMilli(data.CreatedAt),
		UpdatedAt:   time.Now(),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	var response struct {
		Code string `json:"code"`
		Data struct {
			Items []struct {
				ID        string `json:"id"`
				Symbol    string `json:"symbol"`
				Side      string `json:"side"`
				Type      string `json:"type"`
				Price     string `json:"price"`
				Size      string `json:"size"`
				DealSize  string `json:"dealSize"`
				IsActive  bool   `json:"isActive"`
				CreatedAt int64  `json:"createdAt"`
			} `json:"items"`
		} `json:"data"`
	}

	endpoint := "/api/v1/orders?status=active&symbol=" + symbol
	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	if response.Code != "200000" {
		return nil, fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	orders := make([]*exchange.Order, 0, len(response.Data.Items))
	for _, o := range response.Data.Items {
		price, _ := strconv.ParseFloat(o.Price, 64)
		size, _ := strconv.ParseFloat(o.Size, 64)
		dealSize, _ := strconv.ParseFloat(o.DealSize, 64)

		orders = append(orders, &exchange.Order{
			ID:          o.ID,
			Symbol:      o.Symbol,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.Type),
			Price:       price,
			Quantity:    size,
			ExecutedQty: dealSize,
			Status:      exchange.OrderStatusPending,
			CreatedAt:   time.UnixMilli(o.CreatedAt),
			UpdatedAt:   time.Now(),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	var response struct {
		Code string `json:"code"`
		Data struct {
			Symbol      string `json:"symbol"`
			Last        string `json:"last"`
			Buy         string `json:"buy"`
			Sell        string `json:"sell"`
			Vol         string `json:"vol"`
			Time        int64  `json:"time"`
		} `json:"data"`
	}

	endpoint := "/api/v1/market/orderbook/level1?symbol=" + symbol
	err := c.publicRequest(context.Background(), endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if response.Code != "200000" {
		return nil, fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	data := response.Data
	lastPrice, _ := strconv.ParseFloat(data.Last, 64)
	bidPrice, _ := strconv.ParseFloat(data.Buy, 64)
	askPrice, _ := strconv.ParseFloat(data.Sell, 64)
	volume, _ := strconv.ParseFloat(data.Vol, 64)

	return &exchange.Ticker{
		Symbol:    data.Symbol,
		LastPrice: lastPrice,
		BidPrice:  bidPrice,
		AskPrice:  askPrice,
		Volume:    volume,
		Timestamp: time.UnixMilli(data.Time),
	}, nil
}

// TestConnection 測試連線是否正常
func (c *Client) TestConnection() error {
	var response struct {
		Code string `json:"code"`
		Data int64  `json:"data"`
	}

	err := c.publicRequest(context.Background(), "/api/v1/timestamp", &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	if response.Code != "200000" {
		return fmt.Errorf("KuCoin API error: %s", response.Code)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, method, endpoint, body, contentType string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	signStr := timestamp + method + endpoint + body
	signature := c.sign(signStr)
	passphrase := c.signPassphrase()

	fullURL := c.baseURL + endpoint

	var req *http.Request
	var err error

	if method == http.MethodPost {
		req, err = http.NewRequestWithContext(ctx, method, fullURL, strings.NewReader(body))
	} else {
		req, err = http.NewRequestWithContext(ctx, method, fullURL, nil)
	}

	if err != nil {
		return err
	}

	req.Header.Set("KC-API-KEY", c.apiKey)
	req.Header.Set("KC-API-SIGN", signature)
	req.Header.Set("KC-API-TIMESTAMP", timestamp)
	req.Header.Set("KC-API-PASSPHRASE", passphrase)
	req.Header.Set("KC-API-KEY-VERSION", "2")

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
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

// sign 生成 HMAC SHA256 簽名並 Base64 編碼
func (c *Client) sign(payload string) string {
	mac := hmac.New(sha256.New, []byte(c.apiSecret))
	mac.Write([]byte(payload))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// signPassphrase 生成 passphrase 簽名
func (c *Client) signPassphrase() string {
	mac := hmac.New(sha256.New, []byte(c.apiSecret))
	mac.Write([]byte(c.passphrase))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Helper functions

func mapSide(side string) string {
	if side == exchange.OrderSideBuy {
		return "buy"
	}
	return "sell"
}

func unmapSide(side string) string {
	return side // KuCoin 使用小寫，與我們的格式一致
}

func mapOrderType(orderType string) string {
	if orderType == "limit" {
		return exchange.OrderTypeLimit
	}
	return exchange.OrderTypeMarket
}

var _ exchange.Exchange = (*Client)(nil) // 確保實作了 Exchange 介面


