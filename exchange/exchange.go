package exchange

import (
	"go-BTC/models"
)

// Exchange 交易所接口
type Exchange interface {
	// GetPrice 获取当前价格
	GetPrice(symbol string) (*models.Price, error)
	
	// GetKlines 获取K线数据
	GetKlines(symbol string, interval string, limit int) ([]models.Kline, error)
	
	// PlaceOrder 下单
	PlaceOrder(order *models.Order) error
	
	// GetOrder 查询订单
	GetOrder(orderID string) (*models.Order, error)
	
	// CancelOrder 取消订单
	CancelOrder(orderID string) error
	
	// GetBalance 获取余额
	GetBalance() (float64, error)
	
	// GetPosition 获取持仓
	GetPosition(symbol string) (*models.Position, error)
}

