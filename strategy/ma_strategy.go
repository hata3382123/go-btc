package strategy

import (
	"fmt"
	"go-BTC/exchange"
	"go-BTC/models"
)

// MAStrategy 移动平均线策略
type MAStrategy struct {
	config *models.StrategyConfig
	shortPeriod int
	longPeriod  int
}

// NewMAStrategy 创建移动平均线策略
func NewMAStrategy(config *models.StrategyConfig) *MAStrategy {
	shortPeriod := 5
	longPeriod := 20
	
	if val, ok := config.Parameters["short_period"].(float64); ok {
		shortPeriod = int(val)
	}
	if val, ok := config.Parameters["long_period"].(float64); ok {
		longPeriod = int(val)
	}
	
	return &MAStrategy{
		config:      config,
		shortPeriod: shortPeriod,
		longPeriod:  longPeriod,
	}
}

func (s *MAStrategy) Name() string {
	return "移动平均线策略"
}

func (s *MAStrategy) GetConfig() *models.StrategyConfig {
	return s.config
}

func (s *MAStrategy) UpdateConfig(config *models.StrategyConfig) {
	s.config = config
	if val, ok := config.Parameters["short_period"].(float64); ok {
		s.shortPeriod = int(val)
	}
	if val, ok := config.Parameters["long_period"].(float64); ok {
		s.longPeriod = int(val)
	}
}

func (s *MAStrategy) Analyze(ex exchange.Exchange, symbol string) (*models.Signal, error) {
	// 获取K线数据
	klines, err := ex.GetKlines(symbol, "1m", s.longPeriod+10)
	if err != nil {
		return nil, err
	}
	
	if len(klines) < s.longPeriod {
		return nil, fmt.Errorf("K线数据不足，需要至少%d根", s.longPeriod)
	}
	
	// 计算短期和长期移动平均线
	shortMA := calculateMA(klines, s.shortPeriod)
	longMA := calculateMA(klines, s.longPeriod)
	
	currentPrice := klines[len(klines)-1].Close
	prevShortMA := calculateMA(klines[:len(klines)-1], s.shortPeriod)
	prevLongMA := calculateMA(klines[:len(klines)-1], s.longPeriod)
	
	// 生成交易信号
	var signal *models.Signal
	
	// 金叉：短期均线上穿长期均线，买入信号
	if prevShortMA <= prevLongMA && shortMA > longMA {
		balance, _ := ex.GetBalance()
		quantity := balance * 0.1 / currentPrice // 使用10%的资金
		
		signal = &models.Signal{
			Type:      models.OrderTypeBuy,
			Price:     currentPrice,
			Quantity:  quantity,
			Strength:  0.7,
			Reason:    fmt.Sprintf("金叉信号：短期MA(%.2f)上穿长期MA(%.2f)", shortMA, longMA),
		}
	}
	
	// 死叉：短期均线下穿长期均线，卖出信号
	if prevShortMA >= prevLongMA && shortMA < longMA {
		position, _ := ex.GetPosition(symbol)
		quantity := position.Quantity * 0.5 // 卖出50%持仓
		
		if quantity > 0 {
			signal = &models.Signal{
				Type:      models.OrderTypeSell,
				Price:     currentPrice,
				Quantity:  quantity,
				Strength:  0.7,
				Reason:    fmt.Sprintf("死叉信号：短期MA(%.2f)下穿长期MA(%.2f)", shortMA, longMA),
			}
		}
	}
	
	return signal, nil
}

// calculateMA 计算移动平均线
func calculateMA(klines []models.Kline, period int) float64 {
	if len(klines) < period {
		period = len(klines)
	}
	
	sum := 0.0
	for i := len(klines) - period; i < len(klines); i++ {
		sum += klines[i].Close
	}
	
	return sum / float64(period)
}

