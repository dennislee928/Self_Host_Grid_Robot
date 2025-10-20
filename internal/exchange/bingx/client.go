package bingx

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"go.uber.org/zap"
)

const (
	baseURL        = "https://open-api.bingx.com"
	testnetBaseURL = "https://open-api-vst.bingx.com"
)

// Client BingX 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config BingX 客戶端配置
type Config struct {
	APIKey    string
	APISecret string
	Testnet   bool
	Logger    *zap.Logger
}

// NewClient 建立新的 BingX 客戶端
func NewClient(config *Config) *Client {
	baseURL := baseURL
	if config.Testnet {
		baseURL = testnetBaseURL
	}

	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(20), // BingX: 20 req/s
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "bingx"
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
	params := url.Values{}
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))

	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Balances []struct {
				Asset  string `json:"asset"`
				Free   string `json:"free"`
				Locked string `json:"locked"`
			} `json:"balances"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/openApi/spot/v1/account/balance", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("BingX API error: %s", response.Msg)
	}

	balances := make(map[string]*exchange.Balance)
	for _, b := range response.Data.Balances {
		free, _ := strconv.ParseFloat(b.Free, 64)
		locked, _ := strconv.ParseFloat(b.Locked, 64)

		balances[b.Asset] = &exchange.Balance{
			Asset:  b.Asset,
			Free:   free,
			Locked: locked,
			Total:  free + locked,
		}
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("side", mapSide(side))
	params.Set("type", "LIMIT")
	params.Set("quantity", strconv.FormatFloat(amount, 'f', 8, 64))
	params.Set("price", strconv.FormatFloat(price, 'f', 8, 64))
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))

	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			OrderID int64  `json:"orderId"`
			Symbol  string `json:"symbol"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/openApi/spot/v1/trade/order", params, &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("BingX API error: %s", response.Msg)
	}

	return &exchange.Order{
		ID:        strconv.FormatInt(response.Data.OrderID, 10),
		Symbol:    response.Data.Symbol,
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
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("orderId", orderID)
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))

	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}

	err := c.signedRequest(context.Background(), http.MethodDelete, "/openApi/spot/v1/trade/cancel", params, &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("BingX API error: %s", response.Msg)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("orderId", orderID)
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))

	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			OrderID       int64  `json:"orderId"`
			Symbol        string `json:"symbol"`
			Side          string `json:"side"`
			Type          string `json:"type"`
			Price         string `json:"price"`
			OrigQty       string `json:"origQty"`
			ExecutedQty   string `json:"executedQty"`
			Status        string `json:"status"`
			Time          int64  `json:"time"`
			UpdateTime    int64  `json:"updateTime"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/openApi/spot/v1/trade/query", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("BingX API error: %s", response.Msg)
	}

	data := response.Data
	price, _ := strconv.ParseFloat(data.Price, 64)
	qty, _ := strconv.ParseFloat(data.OrigQty, 64)
	executedQty, _ := strconv.ParseFloat(data.ExecutedQty, 64)

	return &exchange.Order{
		ID:          strconv.FormatInt(data.OrderID, 10),
		Symbol:      data.Symbol,
		Side:        unmapSide(data.Side),
		Type:        mapOrderType(data.Type),
		Price:       price,
		Quantity:    qty,
		ExecutedQty: executedQty,
		Status:      mapStatus(data.Status),
		CreatedAt:   time.UnixMilli(data.Time),
		UpdatedAt:   time.UnixMilli(data.UpdateTime),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))

	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Orders []struct {
				OrderID     int64  `json:"orderId"`
				Symbol      string `json:"symbol"`
				Side        string `json:"side"`
				Type        string `json:"type"`
				Price       string `json:"price"`
				OrigQty     string `json:"origQty"`
				ExecutedQty string `json:"executedQty"`
				Status      string `json:"status"`
				Time        int64  `json:"time"`
				UpdateTime  int64  `json:"updateTime"`
			} `json:"orders"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/openApi/spot/v1/trade/openOrders", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("BingX API error: %s", response.Msg)
	}

	orders := make([]*exchange.Order, 0, len(response.Data.Orders))
	for _, o := range response.Data.Orders {
		price, _ := strconv.ParseFloat(o.Price, 64)
		qty, _ := strconv.ParseFloat(o.OrigQty, 64)
		executedQty, _ := strconv.ParseFloat(o.ExecutedQty, 64)

		orders = append(orders, &exchange.Order{
			ID:          strconv.FormatInt(o.OrderID, 10),
			Symbol:      o.Symbol,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.Type),
			Price:       price,
			Quantity:    qty,
			ExecutedQty: executedQty,
			Status:      mapStatus(o.Status),
			CreatedAt:   time.UnixMilli(o.Time),
			UpdatedAt:   time.UnixMilli(o.UpdateTime),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	params := url.Values{}
	params.Set("symbol", symbol)

	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Symbol    string `json:"symbol"`
			LastPrice string `json:"lastPrice"`
			BidPrice  string `json:"bidPrice"`
			AskPrice  string `json:"askPrice"`
			Volume    string `json:"volume"`
			Time      int64  `json:"time"`
		} `json:"data"`
	}

	err := c.publicRequest(context.Background(), "/openApi/spot/v1/ticker/24hr", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("BingX API error: %s", response.Msg)
	}

	data := response.Data
	lastPrice, _ := strconv.ParseFloat(data.LastPrice, 64)
	bidPrice, _ := strconv.ParseFloat(data.BidPrice, 64)
	askPrice, _ := strconv.ParseFloat(data.AskPrice, 64)
	volume, _ := strconv.ParseFloat(data.Volume, 64)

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
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			ServerTime int64 `json:"serverTime"`
		} `json:"data"`
	}

	err := c.publicRequest(context.Background(), "/openApi/spot/v1/common/time", nil, &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("BingX API error: %s", response.Msg)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, method, endpoint string, params url.Values, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	signature := c.sign(params.Encode())
	params.Set("signature", signature)

	fullURL := c.baseURL + endpoint + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("X-BX-APIKEY", c.apiKey)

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

// publicRequest 發送公開請求
func (c *Client) publicRequest(ctx context.Context, endpoint string, params url.Values, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	fullURL := c.baseURL + endpoint
	if params != nil {
		fullURL += "?" + params.Encode()
	}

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

// sign 生成 HMAC SHA256 簽名
func (c *Client) sign(payload string) string {
	mac := hmac.New(sha256.New, []byte(c.apiSecret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// Helper functions

func mapSide(side string) string {
	if side == exchange.OrderSideBuy {
		return "BUY"
	}
	return "SELL"
}

func unmapSide(side string) string {
	if side == "BUY" {
		return exchange.OrderSideBuy
	}
	return exchange.OrderSideSell
}

func mapStatus(status string) string {
	switch status {
	case "NEW", "PENDING":
		return exchange.OrderStatusPending
	case "FILLED":
		return exchange.OrderStatusFilled
	case "CANCELED", "REJECTED", "EXPIRED":
		return exchange.OrderStatusCancelled
	default:
		return exchange.OrderStatusFailed
	}
}

func mapOrderType(orderType string) string {
	if orderType == "LIMIT" {
		return exchange.OrderTypeLimit
	}
	return exchange.OrderTypeMarket
}

var _ exchange.Exchange = (*Client)(nil) // 確保實作了 Exchange 介面

