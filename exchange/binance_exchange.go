package exchange

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	
	"go-BTC/models"
)

// BinanceExchange 币安交易所实现
type BinanceExchange struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	testnet    bool
	httpClient *http.Client
}

// NewBinanceExchange 创建币安交易所实例
func NewBinanceExchange(apiKey, apiSecret string, testnet bool) *BinanceExchange {
	baseURL := "https://api.binance.com"
	if testnet {
		baseURL = "https://testnet.binance.vision"
	}
	
	return &BinanceExchange{
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		baseURL:    baseURL,
		testnet:    testnet,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// convertSymbol 转换交易对格式 (BTC/USDT -> BTCUSDT)
func (b *BinanceExchange) convertSymbol(symbol string) string {
	return strings.ReplaceAll(symbol, "/", "")
}

// convertInterval 转换K线间隔格式
func (b *BinanceExchange) convertInterval(interval string) string {
	// 将常见格式转换为币安格式
	intervalMap := map[string]string{
		"1m":  "1m",
		"3m":  "3m",
		"5m":  "5m",
		"15m": "15m",
		"30m": "30m",
		"1h":  "1h",
		"2h":  "2h",
		"4h":  "4h",
		"6h":  "6h",
		"8h":  "8h",
		"12h": "12h",
		"1d":  "1d",
		"3d":  "3d",
		"1w":  "1w",
		"1M":  "1M",
	}
	
	if converted, ok := intervalMap[interval]; ok {
		return converted
	}
	return "1m" // 默认1分钟
}

// signRequest 对请求进行HMAC SHA256签名
func (b *BinanceExchange) signRequest(query string) string {
	mac := hmac.New(sha256.New, []byte(b.apiSecret))
	mac.Write([]byte(query))
	return hex.EncodeToString(mac.Sum(nil))
}

// makeRequest 发送HTTP请求
func (b *BinanceExchange) makeRequest(method, endpoint string, params url.Values, signed bool) ([]byte, error) {
	reqURL := b.baseURL + endpoint
	
	if params == nil {
		params = url.Values{}
	}
	
	// 如果是签名请求，添加时间戳和签名
	if signed {
		params.Set("timestamp", strconv.FormatInt(time.Now().Unix()*1000, 10))
		queryString := params.Encode()
		signature := b.signRequest(queryString)
		params.Set("signature", signature)
		reqURL += "?" + params.Encode()
	} else if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}
	
	req, err := http.NewRequest(method, reqURL, nil)
	if err != nil {
		return nil, err
	}
	
	// 添加API Key到请求头
	if signed {
		req.Header.Set("X-MBX-APIKEY", b.apiKey)
	}
	
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		if err := json.Unmarshal(body, &errResp); err == nil {
			return nil, fmt.Errorf("币安API错误 [%d]: %s", errResp.Code, errResp.Msg)
		}
		return nil, fmt.Errorf("HTTP错误 [%d]: %s", resp.StatusCode, string(body))
	}
	
	return body, nil
}

func (b *BinanceExchange) GetPrice(symbol string) (*models.Price, error) {
	symbolBinance := b.convertSymbol(symbol)
	params := url.Values{}
	params.Set("symbol", symbolBinance)
	
	body, err := b.makeRequest("GET", "/api/v3/ticker/price", params, false)
	if err != nil {
		return nil, err
	}
	
	var priceResp struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	
	if err := json.Unmarshal(body, &priceResp); err != nil {
		return nil, err
	}
	
	price, err := strconv.ParseFloat(priceResp.Price, 64)
	if err != nil {
		return nil, err
	}
	
	// 获取24小时交易量
	params24h := url.Values{}
	params24h.Set("symbol", symbolBinance)
	body24h, err := b.makeRequest("GET", "/api/v3/ticker/24hr", params24h, false)
	var volume float64
	if err == nil {
		var ticker24h struct {
			Volume string `json:"volume"`
		}
		if json.Unmarshal(body24h, &ticker24h) == nil {
			volume, _ = strconv.ParseFloat(ticker24h.Volume, 64)
		}
	}
	
	return &models.Price{
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: time.Now(),
	}, nil
}

func (b *BinanceExchange) GetKlines(symbol string, interval string, limit int) ([]models.Kline, error) {
	symbolBinance := b.convertSymbol(symbol)
	intervalBinance := b.convertInterval(interval)
	
	params := url.Values{}
	params.Set("symbol", symbolBinance)
	params.Set("interval", intervalBinance)
	params.Set("limit", strconv.Itoa(limit))
	
	body, err := b.makeRequest("GET", "/api/v3/klines", params, false)
	if err != nil {
		return nil, err
	}
	
	// 币安K线数据格式: [Open time, Open, High, Low, Close, Volume, ...]
	var rawKlines [][]interface{}
	if err := json.Unmarshal(body, &rawKlines); err != nil {
		return nil, err
	}
	
	klines := make([]models.Kline, 0, len(rawKlines))
	for _, raw := range rawKlines {
		if len(raw) < 6 {
			continue
		}
		
		openTime := int64(raw[0].(float64)) / 1000
		open, _ := strconv.ParseFloat(raw[1].(string), 64)
		high, _ := strconv.ParseFloat(raw[2].(string), 64)
		low, _ := strconv.ParseFloat(raw[3].(string), 64)
		close, _ := strconv.ParseFloat(raw[4].(string), 64)
		volume, _ := strconv.ParseFloat(raw[5].(string), 64)
		
		klines = append(klines, models.Kline{
			Symbol:    symbol,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     close,
			Volume:    volume,
			Timestamp: time.Unix(openTime, 0),
		})
	}
	
	return klines, nil
}

func (b *BinanceExchange) PlaceOrder(order *models.Order) error {
	symbolBinance := b.convertSymbol(order.Symbol)
	
	params := url.Values{}
	params.Set("symbol", symbolBinance)
	
	// 币安订单类型: MARKET 或 LIMIT
	// 这里使用 MARKET 市价单
	params.Set("side", string(order.Type))
	params.Set("type", "MARKET")
	
	// 数量精度处理
	if order.Type == models.OrderTypeBuy {
		// 买入时使用quoteOrderQty（USDT数量）
		quoteQty := order.Price * order.Quantity
		params.Set("quoteOrderQty", strconv.FormatFloat(quoteQty, 'f', 2, 64))
	} else {
		// 卖出时使用quantity（BTC数量）
		params.Set("quantity", strconv.FormatFloat(order.Quantity, 'f', 8, 64))
	}
	
	body, err := b.makeRequest("POST", "/api/v3/order", params, true)
	if err != nil {
		return err
	}
	
	var orderResp struct {
		OrderID       int64  `json:"orderId"`
		Symbol        string `json:"symbol"`
		Status        string `json:"status"`
		ExecutedQty   string `json:"executedQty"`
		Price         string `json:"price"`
		CummulativeQuoteQty string `json:"cummulativeQuoteQty"`
	}
	
	if err := json.Unmarshal(body, &orderResp); err != nil {
		return err
	}
	
	// 更新订单信息
	order.ID = strconv.FormatInt(orderResp.OrderID, 10)
	if orderResp.Status == "FILLED" {
		order.Status = models.OrderStatusFilled
	} else {
		order.Status = models.OrderStatusPending
	}
	
	// 更新实际成交价格和数量
	if orderResp.Price != "" {
		order.Price, _ = strconv.ParseFloat(orderResp.Price, 64)
	}
	if orderResp.ExecutedQty != "" {
		order.Quantity, _ = strconv.ParseFloat(orderResp.ExecutedQty, 64)
	}
	
	return nil
}

func (b *BinanceExchange) GetOrder(orderID string) (*models.Order, error) {
	// 需要从订单ID反推symbol，这里简化处理
	// 实际使用时应该保存订单的symbol信息
	return nil, errors.New("需要symbol信息才能查询订单，请使用GetOrderWithSymbol")
}

// GetOrderWithSymbol 通过订单ID和交易对查询订单
func (b *BinanceExchange) GetOrderWithSymbol(orderID string, symbol string) (*models.Order, error) {
	symbolBinance := b.convertSymbol(symbol)
	
	params := url.Values{}
	params.Set("symbol", symbolBinance)
	params.Set("orderId", orderID)
	
	body, err := b.makeRequest("GET", "/api/v3/order", params, true)
	if err != nil {
		return nil, err
	}
	
	var orderResp struct {
		OrderID       int64  `json:"orderId"`
		Symbol        string `json:"symbol"`
		Status        string `json:"status"`
		Side          string `json:"side"`
		Type          string `json:"type"`
		Price         string `json:"price"`
		ExecutedQty   string `json:"executedQty"`
		OrigQty       string `json:"origQty"`
		Time          int64  `json:"time"`
	}
	
	if err := json.Unmarshal(body, &orderResp); err != nil {
		return nil, err
	}
	
	price, _ := strconv.ParseFloat(orderResp.Price, 64)
	quantity, _ := strconv.ParseFloat(orderResp.ExecutedQty, 64)
	
	var orderType models.OrderType
	if orderResp.Side == "BUY" {
		orderType = models.OrderTypeBuy
	} else {
		orderType = models.OrderTypeSell
	}
	
	var status models.OrderStatus
	switch orderResp.Status {
	case "FILLED":
		status = models.OrderStatusFilled
	case "CANCELED":
		status = models.OrderStatusCancelled
	case "REJECTED":
		status = models.OrderStatusRejected
	default:
		status = models.OrderStatusPending
	}
	
	return &models.Order{
		ID:        strconv.FormatInt(orderResp.OrderID, 10),
		Symbol:    symbol,
		Type:      orderType,
		Price:     price,
		Quantity:  quantity,
		Status:    status,
		Timestamp: time.Unix(orderResp.Time/1000, 0),
	}, nil
}

func (b *BinanceExchange) CancelOrder(orderID string) error {
	// 需要symbol信息，这里返回错误提示
	return errors.New("取消订单需要symbol信息，请使用CancelOrderWithSymbol")
}

// CancelOrderWithSymbol 通过订单ID和交易对取消订单
func (b *BinanceExchange) CancelOrderWithSymbol(orderID string, symbol string) error {
	symbolBinance := b.convertSymbol(symbol)
	
	params := url.Values{}
	params.Set("symbol", symbolBinance)
	params.Set("orderId", orderID)
	
	_, err := b.makeRequest("DELETE", "/api/v3/order", params, true)
	return err
}

func (b *BinanceExchange) GetBalance() (float64, error) {
	body, err := b.makeRequest("GET", "/api/v3/account", nil, true)
	if err != nil {
		return 0, err
	}
	
	var accountResp struct {
		Balances []struct {
			Asset  string `json:"asset"`
			Free   string `json:"free"`
			Locked string `json:"locked"`
		} `json:"balances"`
	}
	
	if err := json.Unmarshal(body, &accountResp); err != nil {
		return 0, err
	}
	
	// 查找USDT余额
	for _, balance := range accountResp.Balances {
		if balance.Asset == "USDT" {
			free, _ := strconv.ParseFloat(balance.Free, 64)
			locked, _ := strconv.ParseFloat(balance.Locked, 64)
			return free + locked, nil
		}
	}
	
	return 0, nil
}

func (b *BinanceExchange) GetPosition(symbol string) (*models.Position, error) {
	symbolBinance := b.convertSymbol(symbol)
	baseAsset := strings.Split(symbolBinance, "USDT")[0] // 提取基础资产，如BTC
	
	body, err := b.makeRequest("GET", "/api/v3/account", nil, true)
	if err != nil {
		return nil, err
	}
	
	var accountResp struct {
		Balances []struct {
			Asset  string `json:"asset"`
			Free   string `json:"free"`
			Locked string `json:"locked"`
		} `json:"balances"`
	}
	
	if err := json.Unmarshal(body, &accountResp); err != nil {
		return nil, err
	}
	
	// 查找基础资产余额（如BTC）
	var quantity float64
	for _, balance := range accountResp.Balances {
		if balance.Asset == baseAsset {
			free, _ := strconv.ParseFloat(balance.Free, 64)
			locked, _ := strconv.ParseFloat(balance.Locked, 64)
			quantity = free + locked
			break
		}
	}
	
	if quantity == 0 {
		return &models.Position{
			Symbol:   symbol,
			Quantity: 0,
			AvgPrice: 0,
		}, nil
	}
	
	// 获取当前价格计算未实现盈亏
	// 注意：币安API不直接提供平均成本价，这里简化处理
	// 实际应用中应该自己记录买入成本
	currentPrice, err := b.GetPrice(symbol)
	if err != nil {
		return nil, err
	}
	
	// 简化：假设平均成本价为当前价格的95%（仅用于演示）
	avgPrice := currentPrice.Price * 0.95
	unrealizedPNL := (currentPrice.Price - avgPrice) * quantity
	
	return &models.Position{
		Symbol:      symbol,
		Quantity:    quantity,
		AvgPrice:    avgPrice,
		UnrealizedPNL: unrealizedPNL,
	}, nil
}

