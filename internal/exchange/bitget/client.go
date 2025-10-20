package bitget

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
	baseURL        = "https://api.bitget.com"
	testnetBaseURL = "https://api.bitget.com" // Bitget 測試網使用相同 URL
)

// Client Bitget 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	passphrase string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config Bitget 客戶端配置
type Config struct {
	APIKey     string
	APISecret  string
	Passphrase string
	Testnet    bool
	Logger     *zap.Logger
}

// NewClient 建立新的 Bitget 客戶端
func NewClient(config *Config) *Client {
	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		passphrase: config.Passphrase,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(20), // Bitget: 20 req/s
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "bitget"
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
		Code    string `json:"code"`
		Msg     string `json:"msg"`
		Data    []struct {
			Coin      string `json:"coin"`
			Available string `json:"available"`
			Locked    string `json:"locked"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/api/spot/v1/account/assets", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	if response.Code != "00000" {
		return nil, fmt.Errorf("Bitget API error: %s", response.Msg)
	}

	balances := make(map[string]*exchange.Balance)
	for _, b := range response.Data {
		available, _ := strconv.ParseFloat(b.Available, 64)
		locked, _ := strconv.ParseFloat(b.Locked, 64)

		balances[b.Coin] = &exchange.Balance{
			Asset:  b.Coin,
			Free:   available,
			Locked: locked,
			Total:  available + locked,
		}
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	bodyMap := map[string]interface{}{
		"symbol":    symbol,
		"side":      mapSide(side),
		"orderType": "limit",
		"force":     "normal",
		"price":     strconv.FormatFloat(price, 'f', 8, 64),
		"quantity":  strconv.FormatFloat(amount, 'f', 8, 64),
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			OrderID   string `json:"orderId"`
			ClientOid string `json:"clientOid"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/api/spot/v1/trade/orders", string(bodyBytes), &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if response.Code != "00000" {
		return nil, fmt.Errorf("Bitget API error: %s", response.Msg)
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
	bodyMap := map[string]interface{}{
		"symbol":  symbol,
		"orderId": orderID,
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/api/spot/v1/trade/cancel-order", string(bodyBytes), &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	if response.Code != "00000" {
		return fmt.Errorf("Bitget API error: %s", response.Msg)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	endpoint := fmt.Sprintf("/api/spot/v1/trade/orderInfo?symbol=%s&orderId=%s", symbol, orderID)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			OrderID       string `json:"orderId"`
			Symbol        string `json:"symbol"`
			Side          string `json:"side"`
			OrderType     string `json:"orderType"`
			Price         string `json:"price"`
			Size          string `json:"size"`
			FilledQty     string `json:"filledQty"`
			Status        string `json:"status"`
			CTime         string `json:"cTime"`
			UTime         string `json:"uTime"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	if response.Code != "00000" {
		return nil, fmt.Errorf("Bitget API error: %s", response.Msg)
	}

	data := response.Data
	price, _ := strconv.ParseFloat(data.Price, 64)
	size, _ := strconv.ParseFloat(data.Size, 64)
	filledQty, _ := strconv.ParseFloat(data.FilledQty, 64)
	cTime, _ := strconv.ParseInt(data.CTime, 10, 64)
	uTime, _ := strconv.ParseInt(data.UTime, 10, 64)

	return &exchange.Order{
		ID:          data.OrderID,
		Symbol:      data.Symbol,
		Side:        unmapSide(data.Side),
		Type:        mapOrderType(data.OrderType),
		Price:       price,
		Quantity:    size,
		ExecutedQty: filledQty,
		Status:      mapStatus(data.Status),
		CreatedAt:   time.UnixMilli(cTime),
		UpdatedAt:   time.UnixMilli(uTime),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	endpoint := fmt.Sprintf("/api/spot/v1/trade/open-orders?symbol=%s", symbol)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			OrderID   string `json:"orderId"`
			Symbol    string `json:"symbol"`
			Side      string `json:"side"`
			OrderType string `json:"orderType"`
			Price     string `json:"price"`
			Size      string `json:"size"`
			FilledQty string `json:"filledQty"`
			Status    string `json:"status"`
			CTime     string `json:"cTime"`
			UTime     string `json:"uTime"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	if response.Code != "00000" {
		return nil, fmt.Errorf("Bitget API error: %s", response.Msg)
	}

	orders := make([]*exchange.Order, 0, len(response.Data))
	for _, o := range response.Data {
		price, _ := strconv.ParseFloat(o.Price, 64)
		size, _ := strconv.ParseFloat(o.Size, 64)
		filledQty, _ := strconv.ParseFloat(o.FilledQty, 64)
		cTime, _ := strconv.ParseInt(o.CTime, 10, 64)
		uTime, _ := strconv.ParseInt(o.UTime, 10, 64)

		orders = append(orders, &exchange.Order{
			ID:          o.OrderID,
			Symbol:      o.Symbol,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.OrderType),
			Price:       price,
			Quantity:    size,
			ExecutedQty: filledQty,
			Status:      mapStatus(o.Status),
			CreatedAt:   time.UnixMilli(cTime),
			UpdatedAt:   time.UnixMilli(uTime),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	endpoint := fmt.Sprintf("/api/spot/v1/market/ticker?symbol=%s", symbol)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			Symbol    string `json:"symbol"`
			Close     string `json:"close"`
			BidPr     string `json:"bidPr"`
			AskPr     string `json:"askPr"`
			BaseVol   string `json:"baseVol"`
			Ts        string `json:"ts"`
		} `json:"data"`
	}

	err := c.publicRequest(context.Background(), endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if response.Code != "00000" {
		return nil, fmt.Errorf("Bitget API error: %s", response.Msg)
	}

	data := response.Data
	lastPrice, _ := strconv.ParseFloat(data.Close, 64)
	bidPrice, _ := strconv.ParseFloat(data.BidPr, 64)
	askPrice, _ := strconv.ParseFloat(data.AskPr, 64)
	volume, _ := strconv.ParseFloat(data.BaseVol, 64)
	ts, _ := strconv.ParseInt(data.Ts, 10, 64)

	return &exchange.Ticker{
		Symbol:    data.Symbol,
		LastPrice: lastPrice,
		BidPrice:  bidPrice,
		AskPrice:  askPrice,
		Volume:    volume,
		Timestamp: time.UnixMilli(ts),
	}, nil
}

// TestConnection 測試連線是否正常
func (c *Client) TestConnection() error {
	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			ServerTime string `json:"serverTime"`
		} `json:"data"`
	}

	err := c.publicRequest(context.Background(), "/api/spot/v1/public/time", &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	if response.Code != "00000" {
		return fmt.Errorf("Bitget API error: %s", response.Msg)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, method, endpoint, body string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	signStr := timestamp + method + endpoint + body
	signature := c.sign(signStr)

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

	req.Header.Set("ACCESS-KEY", c.apiKey)
	req.Header.Set("ACCESS-SIGN", signature)
	req.Header.Set("ACCESS-TIMESTAMP", timestamp)
	req.Header.Set("ACCESS-PASSPHRASE", c.passphrase)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("locale", "en-US")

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

// Helper functions

func mapSide(side string) string {
	if side == exchange.OrderSideBuy {
		return "buy"
	}
	return "sell"
}

func unmapSide(side string) string {
	return side // Bitget 使用小寫，與我們的格式一致
}

func mapStatus(status string) string {
	switch status {
	case "new", "partial_fill":
		return exchange.OrderStatusPending
	case "full_fill":
		return exchange.OrderStatusFilled
	case "cancelled":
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
