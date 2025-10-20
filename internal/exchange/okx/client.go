package okx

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
	"time"

	"github.com/dennislee/grid-trading-bot/internal/exchange"
	"go.uber.org/zap"
)

const (
	baseURL = "https://www.okx.com"
)

// Client OKX 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	passphrase string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config OKX 客戶端配置
type Config struct {
	APIKey     string
	APISecret  string
	Passphrase string
	Logger     *zap.Logger
}

// NewClient 建立新的 OKX 客戶端
func NewClient(config *Config) *Client {
	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		passphrase: config.Passphrase,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(10), // OKX: 約 20 req/sec，保守設為 10
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "okx"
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
		Msg  string `json:"msg"`
		Data []struct {
			Ccy       string `json:"ccy"`
			AvailBal  string `json:"availBal"`
			FrozenBal string `json:"frozenBal"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/api/v5/account/balance", "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	if response.Code != "0" {
		return nil, fmt.Errorf("OKX API error: %s", response.Msg)
	}

	balances := make(map[string]*exchange.Balance)
	for _, b := range response.Data {
		avail, _ := strconv.ParseFloat(b.AvailBal, 64)
		frozen, _ := strconv.ParseFloat(b.FrozenBal, 64)

		balances[b.Ccy] = &exchange.Balance{
			Asset:  b.Ccy,
			Free:   avail,
			Locked: frozen,
			Total:  avail + frozen,
		}
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	body := map[string]interface{}{
		"instId":  symbol,
		"tdMode":  "cash",
		"side":    mapSide(side),
		"ordType": "limit",
		"sz":      strconv.FormatFloat(amount, 'f', 8, 64),
		"px":      strconv.FormatFloat(price, 'f', 8, 64),
	}

	bodyBytes, _ := json.Marshal(body)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			OrdId   string `json:"ordId"`
			ClOrdId string `json:"clOrdId"`
			SCode   string `json:"sCode"`
			SMsg    string `json:"sMsg"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/api/v5/trade/order", string(bodyBytes), &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if response.Code != "0" || len(response.Data) == 0 {
		return nil, fmt.Errorf("OKX API error: %s", response.Msg)
	}

	return &exchange.Order{
		ID:        response.Data[0].OrdId,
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
	body := map[string]interface{}{
		"instId": symbol,
		"ordId":  orderID,
	}

	bodyBytes, _ := json.Marshal(body)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
	}

	err := c.signedRequest(context.Background(), http.MethodPost, "/api/v5/trade/cancel-order", string(bodyBytes), &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	if response.Code != "0" {
		return fmt.Errorf("OKX API error: %s", response.Msg)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	endpoint := fmt.Sprintf("/api/v5/trade/order?instId=%s&ordId=%s", symbol, orderID)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			OrdId       string `json:"ordId"`
			InstId      string `json:"instId"`
			Side        string `json:"side"`
			OrdType     string `json:"ordType"`
			Px          string `json:"px"`
			Sz          string `json:"sz"`
			AccFillSz   string `json:"accFillSz"`
			State       string `json:"state"`
			CTime       string `json:"cTime"`
			UTime       string `json:"uTime"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	if response.Code != "0" || len(response.Data) == 0 {
		return nil, fmt.Errorf("OKX API error: %s", response.Msg)
	}

	data := response.Data[0]
	price, _ := strconv.ParseFloat(data.Px, 64)
	qty, _ := strconv.ParseFloat(data.Sz, 64)
	executedQty, _ := strconv.ParseFloat(data.AccFillSz, 64)
	cTime, _ := strconv.ParseInt(data.CTime, 10, 64)
	uTime, _ := strconv.ParseInt(data.UTime, 10, 64)

	return &exchange.Order{
		ID:          data.OrdId,
		Symbol:      data.InstId,
		Side:        unmapSide(data.Side),
		Type:        mapOrderType(data.OrdType),
		Price:       price,
		Quantity:    qty,
		ExecutedQty: executedQty,
		Status:      mapStatus(data.State),
		CreatedAt:   time.UnixMilli(cTime),
		UpdatedAt:   time.UnixMilli(uTime),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	endpoint := fmt.Sprintf("/api/v5/trade/orders-pending?instId=%s", symbol)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			OrdId     string `json:"ordId"`
			InstId    string `json:"instId"`
			Side      string `json:"side"`
			OrdType   string `json:"ordType"`
			Px        string `json:"px"`
			Sz        string `json:"sz"`
			AccFillSz string `json:"accFillSz"`
			State     string `json:"state"`
			CTime     string `json:"cTime"`
			UTime     string `json:"uTime"`
		} `json:"data"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, endpoint, "", &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	if response.Code != "0" {
		return nil, fmt.Errorf("OKX API error: %s", response.Msg)
	}

	orders := make([]*exchange.Order, 0, len(response.Data))
	for _, o := range response.Data {
		price, _ := strconv.ParseFloat(o.Px, 64)
		qty, _ := strconv.ParseFloat(o.Sz, 64)
		executedQty, _ := strconv.ParseFloat(o.AccFillSz, 64)
		cTime, _ := strconv.ParseInt(o.CTime, 10, 64)
		uTime, _ := strconv.ParseInt(o.UTime, 10, 64)

		orders = append(orders, &exchange.Order{
			ID:          o.OrdId,
			Symbol:      o.InstId,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.OrdType),
			Price:       price,
			Quantity:    qty,
			ExecutedQty: executedQty,
			Status:      mapStatus(o.State),
			CreatedAt:   time.UnixMilli(cTime),
			UpdatedAt:   time.UnixMilli(uTime),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	endpoint := fmt.Sprintf("/api/v5/market/ticker?instId=%s", symbol)

	var response struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			InstId    string `json:"instId"`
			Last      string `json:"last"`
			BidPx     string `json:"bidPx"`
			AskPx     string `json:"askPx"`
			Vol24h    string `json:"vol24h"`
			Ts        string `json:"ts"`
		} `json:"data"`
	}

	err := c.publicRequest(context.Background(), endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if response.Code != "0" || len(response.Data) == 0 {
		return nil, fmt.Errorf("OKX API error: %s", response.Msg)
	}

	data := response.Data[0]
	lastPrice, _ := strconv.ParseFloat(data.Last, 64)
	bidPrice, _ := strconv.ParseFloat(data.BidPx, 64)
	askPrice, _ := strconv.ParseFloat(data.AskPx, 64)
	volume, _ := strconv.ParseFloat(data.Vol24h, 64)
	ts, _ := strconv.ParseInt(data.Ts, 10, 64)

	return &exchange.Ticker{
		Symbol:    data.InstId,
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
		Data []struct {
			Ts string `json:"ts"`
		} `json:"data"`
	}

	err := c.publicRequest(context.Background(), "/api/v5/public/time", &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	if response.Code != "0" {
		return fmt.Errorf("OKX API error: %s", response.Msg)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, method, endpoint, body string, result interface{}) error {
	// 等待速率限制
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	prehash := timestamp + method + endpoint + body
	signature := c.sign(prehash)

	fullURL := baseURL + endpoint

	var req *http.Request
	var err error

	if method == http.MethodPost {
		req, err = http.NewRequestWithContext(ctx, method, fullURL, io.NopCloser(json.NewDecoder(nil)))
		if body != "" {
			req.Body = io.NopCloser(json.NewDecoder(nil))
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, method, fullURL, nil)
	}

	if err != nil {
		return err
	}

	req.Header.Set("OK-ACCESS-KEY", c.apiKey)
	req.Header.Set("OK-ACCESS-SIGN", signature)
	req.Header.Set("OK-ACCESS-TIMESTAMP", timestamp)
	req.Header.Set("OK-ACCESS-PASSPHRASE", c.passphrase)
	req.Header.Set("Content-Type", "application/json")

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
	// 等待速率限制
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	fullURL := baseURL + endpoint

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

// sign 生成 Base64 編碼的 HMAC SHA256 簽名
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
	return side // OKX 使用小寫，與我們的格式一致
}

func mapStatus(status string) string {
	switch status {
	case "live":
		return exchange.OrderStatusPending
	case "filled":
		return exchange.OrderStatusFilled
	case "canceled":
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

