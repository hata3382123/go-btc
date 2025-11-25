package exchange

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
	
	"go-BTC/models"
)

// MockExchange 模拟交易所（用于测试和演示）
type MockExchange struct {
	balance    float64
	positions  map[string]*models.Position
	orders     map[string]*models.Order
	currentPrice float64
	mu         sync.RWMutex
	priceHistory []float64
}

// NewMockExchange 创建模拟交易所
func NewMockExchange(initialBalance float64, initialPrice float64) *MockExchange {
	me := &MockExchange{
		balance:     initialBalance,
		positions:   make(map[string]*models.Position),
		orders:      make(map[string]*models.Order),
		currentPrice: initialPrice,
		priceHistory: []float64{initialPrice},
	}
	
	// 启动价格模拟
	go me.simulatePrice()
	
	return me
}

// simulatePrice 模拟价格波动
func (me *MockExchange) simulatePrice() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		me.mu.Lock()
		// 随机波动 -5% 到 +5%
		change := (rand.Float64() - 0.5) * 0.1
		me.currentPrice = me.currentPrice * (1 + change)
		me.priceHistory = append(me.priceHistory, me.currentPrice)
		if len(me.priceHistory) > 1000 {
			me.priceHistory = me.priceHistory[1:]
		}
		me.mu.Unlock()
	}
}

func (me *MockExchange) GetPrice(symbol string) (*models.Price, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()
	
	return &models.Price{
		Symbol:    symbol,
		Price:     me.currentPrice,
		Volume:    rand.Float64() * 1000,
		Timestamp: time.Now(),
	}, nil
}

func (me *MockExchange) GetKlines(symbol string, interval string, limit int) ([]models.Kline, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()
	
	if len(me.priceHistory) < limit {
		limit = len(me.priceHistory)
	}
	
	klines := make([]models.Kline, limit)
	startIdx := len(me.priceHistory) - limit
	
	for i := 0; i < limit; i++ {
		price := me.priceHistory[startIdx+i]
		// 生成模拟的OHLC数据
		high := price * (1 + rand.Float64()*0.02)
		low := price * (1 - rand.Float64()*0.02)
		open := price * (1 + (rand.Float64()-0.5)*0.01)
		close := price
		
		klines[i] = models.Kline{
			Symbol:    symbol,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     close,
			Volume:    rand.Float64() * 1000,
			Timestamp: time.Now().Add(-time.Duration(limit-i) * time.Minute),
		}
	}
	
	return klines, nil
}

func (me *MockExchange) PlaceOrder(order *models.Order) error {
	me.mu.Lock()
	defer me.mu.Unlock()
	
	if order.ID == "" {
		order.ID = fmt.Sprintf("order_%d", time.Now().UnixNano())
	}
	
	order.Status = models.OrderStatusPending
	order.Timestamp = time.Now()
	
	// 检查余额
	if order.Type == models.OrderTypeBuy {
		cost := order.Price * order.Quantity
		if cost > me.balance {
			order.Status = models.OrderStatusRejected
			me.orders[order.ID] = order
			return errors.New("余额不足")
		}
		me.balance -= cost
	} else if order.Type == models.OrderTypeSell {
		pos, exists := me.positions[order.Symbol]
		if !exists || pos.Quantity < order.Quantity {
			order.Status = models.OrderStatusRejected
			me.orders[order.ID] = order
			return errors.New("持仓不足")
		}
	}
	
	// 模拟订单立即成交
	order.Status = models.OrderStatusFilled
	me.orders[order.ID] = order
	
	// 更新持仓
	me.updatePosition(order)
	
	return nil
}

func (me *MockExchange) updatePosition(order *models.Order) {
	pos, exists := me.positions[order.Symbol]
	if !exists {
		pos = &models.Position{
			Symbol:   order.Symbol,
			Quantity: 0,
			AvgPrice: 0,
		}
		me.positions[order.Symbol] = pos
	}
	
	if order.Type == models.OrderTypeBuy {
		totalCost := pos.AvgPrice*pos.Quantity + order.Price*order.Quantity
		pos.Quantity += order.Quantity
		if pos.Quantity > 0 {
			pos.AvgPrice = totalCost / pos.Quantity
		}
	} else if order.Type == models.OrderTypeSell {
		pos.Quantity -= order.Quantity
		me.balance += order.Price * order.Quantity
		if pos.Quantity <= 0 {
			pos.Quantity = 0
			pos.AvgPrice = 0
		}
	}
	
	// 更新未实现盈亏
	if pos.Quantity > 0 {
		pos.UnrealizedPNL = (me.currentPrice - pos.AvgPrice) * pos.Quantity
	}
}

func (me *MockExchange) GetOrder(orderID string) (*models.Order, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()
	
	order, exists := me.orders[orderID]
	if !exists {
		return nil, errors.New("订单不存在")
	}
	
	return order, nil
}

func (me *MockExchange) CancelOrder(orderID string) error {
	me.mu.Lock()
	defer me.mu.Unlock()
	
	order, exists := me.orders[orderID]
	if !exists {
		return errors.New("订单不存在")
	}
	
	if order.Status != models.OrderStatusPending {
		return errors.New("只能取消待处理订单")
	}
	
	order.Status = models.OrderStatusCancelled
	return nil
}

func (me *MockExchange) GetBalance() (float64, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()
	return me.balance, nil
}

func (me *MockExchange) GetPosition(symbol string) (*models.Position, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()
	
	pos, exists := me.positions[symbol]
	if !exists {
		return &models.Position{
			Symbol:   symbol,
			Quantity: 0,
			AvgPrice: 0,
		}, nil
	}
	
	// 更新未实现盈亏
	if pos.Quantity > 0 {
		pos.UnrealizedPNL = (me.currentPrice - pos.AvgPrice) * pos.Quantity
	}
	
	return pos, nil
}

