package gateio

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
	baseURL = "https://api.gateio.ws"
)

// Client Gate.io 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config Gate.io 客戶端配置
type Config struct {
	APIKey    string
	APISecret string
	Logger    *zap.Logger
}

// NewClient 建立新的 Gate.io 客戶端
func NewClient(config *Config) *Client {
	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(15), // Gate.io: 900/min ≈ 15 req/s
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "gateio"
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
	var response []struct {
		Currency  string `json:"currency"`
		Available string `json:"available"`
		Locked    string `json:"locked"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/api/v4/spot/accounts", "", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	balances := make(map[string]*exchange.Balance)
	for _, b := range response {
		available, _ := strconv.ParseFloat(b.Available, 64)
		locked, _ := strconv.ParseFloat(b.Locked, 64)

		balances[b.Currency] = &exchange.Balance{
			Asset:  b.Currency,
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
		"currency_pair": symbol,
		"side":          mapSide(side),
		"amount":        strconv.FormatFloat(amount, 'f', 8, 64),
		"price":         strconv.FormatFloat(price, 'f', 8, 64),
		"type":          "limit",
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		ID             string `json:"id"`
		CurrencyPair   string `json:"currency_pair"`
		Side           string `json:"side"`
		Type           string `json:"type"`
		Price          string `json:"price"`
		Amount         string `json:"amount"`
		FilledAmount   string `json:"filled_amount"`
		Status         string `json:"status"`
		CreateTime     string `json:"create_time"`
		UpdateTime     string `json:"update_time"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/api/v4/spot/orders", string(bodyBytes), "application/json", &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	qty, _ := strconv.ParseFloat(response.Amount, 64)
	priceVal, _ := strconv.ParseFloat(response.Price, 64)
	filledQty, _ := strconv.ParseFloat(response.FilledAmount, 64)
	createTimeInt, _ := strconv.ParseInt(response.CreateTime, 10, 64)
	updateTimeInt, _ := strconv.ParseInt(response.UpdateTime, 10, 64)

	return &exchange.Order{
		ID:          response.ID,
		Symbol:      response.CurrencyPair,
		Side:        unmapSide(response.Side),
		Type:        exchange.OrderTypeLimit,
		Price:       priceVal,
		Quantity:    qty,
		ExecutedQty: filledQty,
		Status:      mapStatus(response.Status),
		CreatedAt:   time.Unix(createTimeInt, 0),
		UpdatedAt:   time.Unix(updateTimeInt, 0),
	}, nil
}

// CancelOrder 取消訂單
func (c *Client) CancelOrder(orderID string, symbol string) error {
	var response struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}

	endpoint := "/api/v4/spot/orders/" + orderID + "?currency_pair=" + symbol
	err := c.signedRequest(context.Background(), http.MethodDelete, endpoint, "", "", &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	var response struct {
		ID           string `json:"id"`
		CurrencyPair string `json:"currency_pair"`
		Side         string `json:"side"`
		Type         string `json:"type"`
		Price        string `json:"price"`
		Amount       string `json:"amount"`
		FilledAmount string `json:"filled_amount"`
		Status       string `json:"status"`
		CreateTime   string `json:"create_time"`
		UpdateTime   string `json:"update_time"`
	}

	endpoint := "/api/v4/spot/orders/" + orderID + "?currency_pair=" + symbol
	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	price, _ := strconv.ParseFloat(response.Price, 64)
	amount, _ := strconv.ParseFloat(response.Amount, 64)
	filledAmount, _ := strconv.ParseFloat(response.FilledAmount, 64)
	createTime, _ := strconv.ParseInt(response.CreateTime, 10, 64)
	updateTime, _ := strconv.ParseInt(response.UpdateTime, 10, 64)

	return &exchange.Order{
		ID:          response.ID,
		Symbol:      response.CurrencyPair,
		Side:        unmapSide(response.Side),
		Type:        mapOrderType(response.Type),
		Price:       price,
		Quantity:    amount,
		ExecutedQty: filledAmount,
		Status:      mapStatus(response.Status),
		CreatedAt:   time.Unix(createTime, 0),
		UpdatedAt:   time.Unix(updateTime, 0),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	var response []struct {
		ID           string `json:"id"`
		CurrencyPair string `json:"currency_pair"`
		Side         string `json:"side"`
		Type         string `json:"type"`
		Price        string `json:"price"`
		Amount       string `json:"amount"`
		FilledAmount string `json:"filled_amount"`
		Status       string `json:"status"`
		CreateTime   string `json:"create_time"`
		UpdateTime   string `json:"update_time"`
	}

	endpoint := "/api/v4/spot/orders?currency_pair=" + symbol + "&status=open"
	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	orders := make([]*exchange.Order, 0, len(response))
	for _, o := range response {
		price, _ := strconv.ParseFloat(o.Price, 64)
		amount, _ := strconv.ParseFloat(o.Amount, 64)
		filledAmount, _ := strconv.ParseFloat(o.FilledAmount, 64)
		createTime, _ := strconv.ParseInt(o.CreateTime, 10, 64)
		updateTime, _ := strconv.ParseInt(o.UpdateTime, 10, 64)

		orders = append(orders, &exchange.Order{
			ID:          o.ID,
			Symbol:      o.CurrencyPair,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.Type),
			Price:       price,
			Quantity:    amount,
			ExecutedQty: filledAmount,
			Status:      mapStatus(o.Status),
			CreatedAt:   time.Unix(createTime, 0),
			UpdatedAt:   time.Unix(updateTime, 0),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	var response []struct {
		CurrencyPair string `json:"currency_pair"`
		Last         string `json:"last"`
		HighestBid   string `json:"highest_bid"`
		LowestAsk    string `json:"lowest_ask"`
		BaseVolume   string `json:"base_volume"`
	}

	endpoint := "/api/v4/spot/tickers?currency_pair=" + symbol
	err := c.publicRequest(context.Background(), endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if len(response) == 0 {
		return nil, fmt.Errorf("ticker not found")
	}

	data := response[0]
	lastPrice, _ := strconv.ParseFloat(data.Last, 64)
	bidPrice, _ := strconv.ParseFloat(data.HighestBid, 64)
	askPrice, _ := strconv.ParseFloat(data.LowestAsk, 64)
	volume, _ := strconv.ParseFloat(data.BaseVolume, 64)

	return &exchange.Ticker{
		Symbol:    data.CurrencyPair,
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
		ServerTime int64 `json:"server_time"`
	}

	err := c.publicRequest(context.Background(), "/api/v4/spot/time", &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, method, endpoint, body, contentType string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	
	// Gate.io 簽名格式: method\nendpoint\nquery_string\nhashed_payload\ntimestamp
	hashedPayload := c.hashPayload(body)
	queryString := ""
	if strings.Contains(endpoint, "?") {
		parts := strings.Split(endpoint, "?")
		endpoint = parts[0]
		queryString = parts[1]
	}

	signStr := method + "\n" + endpoint + "\n" + queryString + "\n" + hashedPayload + "\n" + timestamp
	signature := c.sign(signStr)

	fullURL := c.baseURL + endpoint
	if queryString != "" {
		fullURL += "?" + queryString
	}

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

	req.Header.Set("KEY", c.apiKey)
	req.Header.Set("SIGN", signature)
	req.Header.Set("Timestamp", timestamp)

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

// hashPayload 對請求體進行 SHA512 哈希
func (c *Client) hashPayload(payload string) string {
	h := sha512.New()
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

// Helper functions

func mapSide(side string) string {
	if side == exchange.OrderSideBuy {
		return "buy"
	}
	return "sell"
}

func unmapSide(side string) string {
	return side // Gate.io 使用小寫，與我們的格式一致
}

func mapStatus(status string) string {
	switch status {
	case "open":
		return exchange.OrderStatusPending
	case "closed":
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


