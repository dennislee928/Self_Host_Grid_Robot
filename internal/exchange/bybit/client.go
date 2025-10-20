package bybit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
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
	baseURL        = "https://api.bybit.com"
	testnetBaseURL = "https://api-testnet.bybit.com"
	recvWindow     = "5000"
)

// Client Bybit 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
}

// Config Bybit 客戶端配置
type Config struct {
	APIKey    string
	APISecret string
	Testnet   bool
	Logger    *zap.Logger
}

// NewClient 建立新的 Bybit 客戶端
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
		limiter:    exchange.NewRateLimiter(50), // Bybit: 50 req/s (現貨)
		logger:     config.Logger,
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "bybit"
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
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	params := "accountType=UNIFIED&timestamp=" + timestamp + "&recvWindow=" + recvWindow

	var response struct {
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			List []struct {
				Coin []struct {
					Coin            string `json:"coin"`
					WalletBalance   string `json:"walletBalance"`
					AvailableToWithdraw string `json:"availableToWithdraw"`
				} `json:"coin"`
			} `json:"list"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/v5/account/wallet-balance", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	if response.RetCode != 0 {
		return nil, fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	balances := make(map[string]*exchange.Balance)
	if len(response.Result.List) > 0 {
		for _, coin := range response.Result.List[0].Coin {
			total, _ := strconv.ParseFloat(coin.WalletBalance, 64)
			free, _ := strconv.ParseFloat(coin.AvailableToWithdraw, 64)
			locked := total - free

			balances[coin.Coin] = &exchange.Balance{
				Asset:  coin.Coin,
				Free:   free,
				Locked: locked,
				Total:  total,
			}
		}
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	
	bodyMap := map[string]interface{}{
		"category":  "spot",
		"symbol":    symbol,
		"side":      mapSide(side),
		"orderType": "Limit",
		"qty":       strconv.FormatFloat(amount, 'f', 8, 64),
		"price":     strconv.FormatFloat(price, 'f', 8, 64),
		"timeInForce": "GTC",
	}

	bodyBytes, _ := json.Marshal(bodyMap)
	params := string(bodyBytes) + timestamp + recvWindow

	var response struct {
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			OrderID     string `json:"orderId"`
			OrderLinkID string `json:"orderLinkId"`
		} `json:"result"`
	}

	err := c.signedPostRequest(context.Background(), "/v5/order/create", bodyBytes, timestamp, &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if response.RetCode != 0 {
		return nil, fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	return &exchange.Order{
		ID:        response.Result.OrderID,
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
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	
	bodyMap := map[string]interface{}{
		"category": "spot",
		"symbol":   symbol,
		"orderId":  orderID,
	}

	bodyBytes, _ := json.Marshal(bodyMap)

	var response struct {
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
	}

	err := c.signedPostRequest(context.Background(), "/v5/order/cancel", bodyBytes, timestamp, &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	if response.RetCode != 0 {
		return fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	params := "category=spot&orderId=" + orderID + "&timestamp=" + timestamp + "&recvWindow=" + recvWindow

	var response struct {
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			List []struct {
				OrderID       string `json:"orderId"`
				Symbol        string `json:"symbol"`
				Side          string `json:"side"`
				OrderType     string `json:"orderType"`
				Price         string `json:"price"`
				Qty           string `json:"qty"`
				CumExecQty    string `json:"cumExecQty"`
				OrderStatus   string `json:"orderStatus"`
				CreatedTime   string `json:"createdTime"`
				UpdatedTime   string `json:"updatedTime"`
			} `json:"list"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/v5/order/realtime", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	if response.RetCode != 0 || len(response.Result.List) == 0 {
		return nil, fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	data := response.Result.List[0]
	price, _ := strconv.ParseFloat(data.Price, 64)
	qty, _ := strconv.ParseFloat(data.Qty, 64)
	executedQty, _ := strconv.ParseFloat(data.CumExecQty, 64)
	createdTime, _ := strconv.ParseInt(data.CreatedTime, 10, 64)
	updatedTime, _ := strconv.ParseInt(data.UpdatedTime, 10, 64)

	return &exchange.Order{
		ID:          data.OrderID,
		Symbol:      data.Symbol,
		Side:        unmapSide(data.Side),
		Type:        mapOrderType(data.OrderType),
		Price:       price,
		Quantity:    qty,
		ExecutedQty: executedQty,
		Status:      mapStatus(data.OrderStatus),
		CreatedAt:   time.UnixMilli(createdTime),
		UpdatedAt:   time.UnixMilli(updatedTime),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	params := "category=spot&symbol=" + symbol + "&openOnly=0&timestamp=" + timestamp + "&recvWindow=" + recvWindow

	var response struct {
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			List []struct {
				OrderID     string `json:"orderId"`
				Symbol      string `json:"symbol"`
				Side        string `json:"side"`
				OrderType   string `json:"orderType"`
				Price       string `json:"price"`
				Qty         string `json:"qty"`
				CumExecQty  string `json:"cumExecQty"`
				OrderStatus string `json:"orderStatus"`
				CreatedTime string `json:"createdTime"`
				UpdatedTime string `json:"updatedTime"`
			} `json:"list"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), http.MethodGet, "/v5/order/realtime", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	if response.RetCode != 0 {
		return nil, fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	orders := make([]*exchange.Order, 0, len(response.Result.List))
	for _, o := range response.Result.List {
		price, _ := strconv.ParseFloat(o.Price, 64)
		qty, _ := strconv.ParseFloat(o.Qty, 64)
		executedQty, _ := strconv.ParseFloat(o.CumExecQty, 64)
		createdTime, _ := strconv.ParseInt(o.CreatedTime, 10, 64)
		updatedTime, _ := strconv.ParseInt(o.UpdatedTime, 10, 64)

		orders = append(orders, &exchange.Order{
			ID:          o.OrderID,
			Symbol:      o.Symbol,
			Side:        unmapSide(o.Side),
			Type:        mapOrderType(o.OrderType),
			Price:       price,
			Quantity:    qty,
			ExecutedQty: executedQty,
			Status:      mapStatus(o.OrderStatus),
			CreatedAt:   time.UnixMilli(createdTime),
			UpdatedAt:   time.UnixMilli(updatedTime),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	params := "category=spot&symbol=" + symbol

	var response struct {
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			List []struct {
				Symbol    string `json:"symbol"`
				LastPrice string `json:"lastPrice"`
				Bid1Price string `json:"bid1Price"`
				Ask1Price string `json:"ask1Price"`
				Volume24h string `json:"volume24h"`
			} `json:"list"`
		} `json:"result"`
	}

	err := c.publicRequest(context.Background(), "/v5/market/tickers", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if response.RetCode != 0 || len(response.Result.List) == 0 {
		return nil, fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	data := response.Result.List[0]
	lastPrice, _ := strconv.ParseFloat(data.LastPrice, 64)
	bidPrice, _ := strconv.ParseFloat(data.Bid1Price, 64)
	askPrice, _ := strconv.ParseFloat(data.Ask1Price, 64)
	volume, _ := strconv.ParseFloat(data.Volume24h, 64)

	return &exchange.Ticker{
		Symbol:    data.Symbol,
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
		RetCode int    `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			TimeSecond string `json:"timeSecond"`
		} `json:"result"`
	}

	err := c.publicRequest(context.Background(), "/v5/market/time", "", &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	if response.RetCode != 0 {
		return fmt.Errorf("Bybit API error: %s", response.RetMsg)
	}

	return nil
}

// signedRequest 發送簽名 GET 請求
func (c *Client) signedRequest(ctx context.Context, method, endpoint, params string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	if !strings.Contains(params, "timestamp=") {
		if params != "" {
			params += "&"
		}
		params += "timestamp=" + timestamp + "&recvWindow=" + recvWindow
	}

	signature := c.sign(timestamp + c.apiKey + recvWindow + params)

	fullURL := c.baseURL + endpoint + "?" + params

	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("X-BAPI-API-KEY", c.apiKey)
	req.Header.Set("X-BAPI-SIGN", signature)
	req.Header.Set("X-BAPI-TIMESTAMP", timestamp)
	req.Header.Set("X-BAPI-RECV-WINDOW", recvWindow)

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

// signedPostRequest 發送簽名 POST 請求
func (c *Client) signedPostRequest(ctx context.Context, endpoint string, body []byte, timestamp string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	signature := c.sign(timestamp + c.apiKey + recvWindow + string(body))

	fullURL := c.baseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, strings.NewReader(string(body)))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-BAPI-API-KEY", c.apiKey)
	req.Header.Set("X-BAPI-SIGN", signature)
	req.Header.Set("X-BAPI-TIMESTAMP", timestamp)
	req.Header.Set("X-BAPI-RECV-WINDOW", recvWindow)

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
func (c *Client) publicRequest(ctx context.Context, endpoint, params string, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	fullURL := c.baseURL + endpoint
	if params != "" {
		fullURL += "?" + params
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
		return "Buy"
	}
	return "Sell"
}

func unmapSide(side string) string {
	if side == "Buy" {
		return exchange.OrderSideBuy
	}
	return exchange.OrderSideSell
}

func mapStatus(status string) string {
	switch status {
	case "New", "PartiallyFilled":
		return exchange.OrderStatusPending
	case "Filled":
		return exchange.OrderStatusFilled
	case "Cancelled", "Rejected":
		return exchange.OrderStatusCancelled
	default:
		return exchange.OrderStatusFailed
	}
}

func mapOrderType(orderType string) string {
	if orderType == "Limit" {
		return exchange.OrderTypeLimit
	}
	return exchange.OrderTypeMarket
}

var _ exchange.Exchange = (*Client)(nil) // 確保實作了 Exchange 介面

