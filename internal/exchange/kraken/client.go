package kraken

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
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
	baseURL = "https://api.kraken.com"
)

// Client Kraken 交易所客戶端
type Client struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	limiter    *exchange.RateLimiter
	logger     *zap.Logger
	nonce      int64
}

// Config Kraken 客戶端配置
type Config struct {
	APIKey    string
	APISecret string
	Logger    *zap.Logger
}

// NewClient 建立新的 Kraken 客戶端
func NewClient(config *Config) *Client {
	return &Client{
		apiKey:     config.APIKey,
		apiSecret:  config.APISecret,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		limiter:    exchange.NewRateLimiter(5), // Kraken: 保守設定 5 req/s
		logger:     config.Logger,
		nonce:      time.Now().UnixNano(),
	}
}

// GetName 獲取交易所名稱
func (c *Client) GetName() string {
	return "kraken"
}

// getNonce 獲取遞增的 nonce
func (c *Client) getNonce() string {
	c.nonce++
	return strconv.FormatInt(c.nonce, 10)
}

// FetchBalance 獲取指定資產的餘額
func (c *Client) FetchBalance(asset string) (*exchange.Balance, error) {
	balances, err := c.FetchAllBalances()
	if err != nil {
		return nil, err
	}

	// Kraken 使用特殊的資產代碼（如 XXBT 代表 BTC）
	krakenAsset := mapAssetToKraken(asset)
	if balance, exists := balances[krakenAsset]; exists {
		return balance, nil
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
	params.Set("nonce", c.getNonce())

	var response struct {
		Error  []string           `json:"error"`
		Result map[string]string  `json:"result"`
	}

	err := c.signedRequest(context.Background(), "/0/private/Balance", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch balances failed: %w", err)
	}

	if len(response.Error) > 0 {
		return nil, fmt.Errorf("Kraken API error: %v", response.Error)
	}

	balances := make(map[string]*exchange.Balance)
	for asset, balStr := range response.Result {
		balance, _ := strconv.ParseFloat(balStr, 64)

		// 標準化資產名稱
		stdAsset := unmapAssetFromKraken(asset)

		balances[stdAsset] = &exchange.Balance{
			Asset:  stdAsset,
			Free:   balance, // Kraken 不區分 free 和 locked
			Locked: 0,
			Total:  balance,
		}
	}

	return balances, nil
}

// CreateLimitOrder 建立限價訂單
func (c *Client) CreateLimitOrder(symbol, side string, amount, price float64) (*exchange.Order, error) {
	params := url.Values{}
	params.Set("nonce", c.getNonce())
	params.Set("pair", symbol)
	params.Set("type", mapSide(side))
	params.Set("ordertype", "limit")
	params.Set("price", strconv.FormatFloat(price, 'f', 8, 64))
	params.Set("volume", strconv.FormatFloat(amount, 'f', 8, 64))

	var response struct {
		Error  []string `json:"error"`
		Result struct {
			Descr struct {
				Order string `json:"order"`
			} `json:"descr"`
			TxID []string `json:"txid"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), "/0/private/AddOrder", params, &response)
	if err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if len(response.Error) > 0 {
		return nil, fmt.Errorf("Kraken API error: %v", response.Error)
	}

	orderID := ""
	if len(response.Result.TxID) > 0 {
		orderID = response.Result.TxID[0]
	}

	return &exchange.Order{
		ID:        orderID,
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
	params := url.Values{}
	params.Set("nonce", c.getNonce())
	params.Set("txid", orderID)

	var response struct {
		Error  []string `json:"error"`
		Result struct {
			Count   int `json:"count"`
			Pending bool `json:"pending"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), "/0/private/CancelOrder", params, &response)
	if err != nil {
		return fmt.Errorf("cancel order failed: %w", err)
	}

	if len(response.Error) > 0 {
		return fmt.Errorf("Kraken API error: %v", response.Error)
	}

	return nil
}

// FetchOrder 獲取訂單資訊
func (c *Client) FetchOrder(orderID string, symbol string) (*exchange.Order, error) {
	params := url.Values{}
	params.Set("nonce", c.getNonce())
	params.Set("txid", orderID)

	var response struct {
		Error  []string `json:"error"`
		Result map[string]struct {
			Descr struct {
				Pair      string `json:"pair"`
				Type      string `json:"type"`
				OrderType string `json:"ordertype"`
				Price     string `json:"price"`
			} `json:"descr"`
			Vol        string  `json:"vol"`
			VolExec    string  `json:"vol_exec"`
			Status     string  `json:"status"`
			OpenTm     float64 `json:"opentm"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), "/0/private/QueryOrders", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch order failed: %w", err)
	}

	if len(response.Error) > 0 {
		return nil, fmt.Errorf("Kraken API error: %v", response.Error)
	}

	orderInfo, exists := response.Result[orderID]
	if !exists {
		return nil, fmt.Errorf("order not found: %s", orderID)
	}

	price, _ := strconv.ParseFloat(orderInfo.Descr.Price, 64)
	vol, _ := strconv.ParseFloat(orderInfo.Vol, 64)
	volExec, _ := strconv.ParseFloat(orderInfo.VolExec, 64)

	return &exchange.Order{
		ID:          orderID,
		Symbol:      orderInfo.Descr.Pair,
		Side:        unmapSide(orderInfo.Descr.Type),
		Type:        mapOrderType(orderInfo.Descr.OrderType),
		Price:       price,
		Quantity:    vol,
		ExecutedQty: volExec,
		Status:      mapStatus(orderInfo.Status),
		CreatedAt:   time.Unix(int64(orderInfo.OpenTm), 0),
		UpdatedAt:   time.Now(),
	}, nil
}

// FetchOpenOrders 獲取所有未完成訂單
func (c *Client) FetchOpenOrders(symbol string) ([]*exchange.Order, error) {
	params := url.Values{}
	params.Set("nonce", c.getNonce())

	var response struct {
		Error  []string `json:"error"`
		Result struct {
			Open map[string]struct {
				Descr struct {
					Pair      string `json:"pair"`
					Type      string `json:"type"`
					OrderType string `json:"ordertype"`
					Price     string `json:"price"`
				} `json:"descr"`
				Vol     string  `json:"vol"`
				VolExec string  `json:"vol_exec"`
				Status  string  `json:"status"`
				OpenTm  float64 `json:"opentm"`
			} `json:"open"`
		} `json:"result"`
	}

	err := c.signedRequest(context.Background(), "/0/private/OpenOrders", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch open orders failed: %w", err)
	}

	if len(response.Error) > 0 {
		return nil, fmt.Errorf("Kraken API error: %v", response.Error)
	}

	orders := make([]*exchange.Order, 0)
	for txid, o := range response.Result.Open {
		// 如果指定了 symbol，只返回該交易對的訂單
		if symbol != "" && o.Descr.Pair != symbol {
			continue
		}

		price, _ := strconv.ParseFloat(o.Descr.Price, 64)
		vol, _ := strconv.ParseFloat(o.Vol, 64)
		volExec, _ := strconv.ParseFloat(o.VolExec, 64)

		orders = append(orders, &exchange.Order{
			ID:          txid,
			Symbol:      o.Descr.Pair,
			Side:        unmapSide(o.Descr.Type),
			Type:        mapOrderType(o.Descr.OrderType),
			Price:       price,
			Quantity:    vol,
			ExecutedQty: volExec,
			Status:      mapStatus(o.Status),
			CreatedAt:   time.Unix(int64(o.OpenTm), 0),
			UpdatedAt:   time.Now(),
		})
	}

	return orders, nil
}

// FetchTicker 獲取市場行情
func (c *Client) FetchTicker(symbol string) (*exchange.Ticker, error) {
	params := url.Values{}
	params.Set("pair", symbol)

	var response struct {
		Error  []string `json:"error"`
		Result map[string]struct {
			C []string `json:"c"` // last trade closed [price, lot volume]
			B []string `json:"b"` // bid [price, whole lot volume, lot volume]
			A []string `json:"a"` // ask [price, whole lot volume, lot volume]
			V []string `json:"v"` // volume [today, last 24 hours]
		} `json:"result"`
	}

	err := c.publicRequest(context.Background(), "/0/public/Ticker", params, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch ticker failed: %w", err)
	}

	if len(response.Error) > 0 {
		return nil, fmt.Errorf("Kraken API error: %v", response.Error)
	}

	data, exists := response.Result[symbol]
	if !exists {
		return nil, fmt.Errorf("ticker not found for symbol: %s", symbol)
	}

	lastPrice, _ := strconv.ParseFloat(data.C[0], 64)
	bidPrice, _ := strconv.ParseFloat(data.B[0], 64)
	askPrice, _ := strconv.ParseFloat(data.A[0], 64)
	volume, _ := strconv.ParseFloat(data.V[1], 64)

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
		Error  []string `json:"error"`
		Result struct {
			ServerTime int64 `json:"unixtime"`
		} `json:"result"`
	}

	err := c.publicRequest(context.Background(), "/0/public/Time", nil, &response)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	if len(response.Error) > 0 {
		return fmt.Errorf("Kraken API error: %v", response.Error)
	}

	return nil
}

// signedRequest 發送簽名請求
func (c *Client) signedRequest(ctx context.Context, endpoint string, params url.Values, result interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	urlPath := endpoint
	signature := c.sign(urlPath, params)

	fullURL := c.baseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("API-Key", c.apiKey)
	req.Header.Set("API-Sign", signature)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.PostForm = params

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

// sign 生成 Kraken 特殊的簽名（最複雜的簽名方式）
func (c *Client) sign(urlPath string, params url.Values) string {
	// Kraken 簽名算法:
	// 1. SHA256(nonce + POST data)
	// 2. HMAC-SHA512(path + SHA256結果, base64DecodedSecret)
	// 3. Base64編碼最終結果

	nonce := params.Get("nonce")
	postData := params.Encode()

	// Step 1: SHA256(nonce + POST data)
	sha := sha256.New()
	sha.Write([]byte(nonce + postData))
	shaSum := sha.Sum(nil)

	// Step 2: HMAC-SHA512(path + SHA256結果, secret)
	secret, _ := base64.StdEncoding.DecodeString(c.apiSecret)
	mac := hmac.New(sha512.New, secret)
	mac.Write([]byte(urlPath))
	mac.Write(shaSum)

	// Step 3: Base64編碼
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
	return side // Kraken 使用小寫，與我們的格式一致
}

func mapStatus(status string) string {
	switch status {
	case "pending", "open":
		return exchange.OrderStatusPending
	case "closed":
		return exchange.OrderStatusFilled
	case "canceled", "expired":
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

// mapAssetToKraken 將標準資產代碼轉換為 Kraken 格式
func mapAssetToKraken(asset string) string {
	assetMap := map[string]string{
		"BTC": "XXBT",
		"ETH": "XETH",
		"USD": "ZUSD",
		"EUR": "ZEUR",
	}

	if krakenAsset, exists := assetMap[asset]; exists {
		return krakenAsset
	}
	return asset
}

// unmapAssetFromKraken 將 Kraken 資產代碼轉換為標準格式
func unmapAssetFromKraken(krakenAsset string) string {
	assetMap := map[string]string{
		"XXBT": "BTC",
		"XETH": "ETH",
		"ZUSD": "USD",
		"ZEUR": "EUR",
	}

	if asset, exists := assetMap[krakenAsset]; exists {
		return asset
	}
	return krakenAsset
}

var _ exchange.Exchange = (*Client)(nil) // 確保實作了 Exchange 介面

