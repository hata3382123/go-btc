package strategy

import (
	"fmt"
	"go-BTC/exchange"
	"go-BTC/models"
)

// MACDStrategy MACD策略
type MACDStrategy struct {
	config      *models.StrategyConfig
	fastPeriod  int
	slowPeriod  int
	signalPeriod int
}

// NewMACDStrategy 创建MACD策略
func NewMACDStrategy(config *models.StrategyConfig) *MACDStrategy {
	fastPeriod := 12
	slowPeriod := 26
	signalPeriod := 9
	
	if val, ok := config.Parameters["fast_period"].(float64); ok {
		fastPeriod = int(val)
	}
	if val, ok := config.Parameters["slow_period"].(float64); ok {
		slowPeriod = int(val)
	}
	if val, ok := config.Parameters["signal_period"].(float64); ok {
		signalPeriod = int(val)
	}
	
	return &MACDStrategy{
		config:       config,
		fastPeriod:   fastPeriod,
		slowPeriod:   slowPeriod,
		signalPeriod: signalPeriod,
	}
}

func (s *MACDStrategy) Name() string {
	return "MACD策略"
}

func (s *MACDStrategy) GetConfig() *models.StrategyConfig {
	return s.config
}

func (s *MACDStrategy) UpdateConfig(config *models.StrategyConfig) {
	s.config = config
	if val, ok := config.Parameters["fast_period"].(float64); ok {
		s.fastPeriod = int(val)
	}
	if val, ok := config.Parameters["slow_period"].(float64); ok {
		s.slowPeriod = int(val)
	}
	if val, ok := config.Parameters["signal_period"].(float64); ok {
		s.signalPeriod = int(val)
	}
}

func (s *MACDStrategy) Analyze(ex exchange.Exchange, symbol string) (*models.Signal, error) {
	klines, err := ex.GetKlines(symbol, "1m", s.slowPeriod+s.signalPeriod+10)
	if err != nil {
		return nil, err
	}
	
	if len(klines) < s.slowPeriod+s.signalPeriod {
		return nil, fmt.Errorf("K线数据不足")
	}
	
	// 计算MACD
	macd, signal, histogram := calculateMACD(klines, s.fastPeriod, s.slowPeriod, s.signalPeriod)
	
	// 获取前一个周期的MACD值用于判断交叉
	prevKlines := klines[:len(klines)-1]
	prevMACD, prevSignal, _ := calculateMACD(prevKlines, s.fastPeriod, s.slowPeriod, s.signalPeriod)
	
	currentPrice := klines[len(klines)-1].Close
	var signalResult *models.Signal
	
	// MACD上穿信号线，买入
	if prevMACD <= prevSignal && macd > signal {
		balance, _ := ex.GetBalance()
		quantity := balance * 0.12 / currentPrice
		
		signalResult = &models.Signal{
			Type:      models.OrderTypeBuy,
			Price:     currentPrice,
			Quantity:  quantity,
			Strength:  min(histogram/currentPrice*100, 1.0),
			Reason:    fmt.Sprintf("MACD金叉：MACD(%.4f)上穿信号线(%.4f)", macd, signal),
		}
	}
	
	// MACD下穿信号线，卖出
	if prevMACD >= prevSignal && macd < signal {
		position, _ := ex.GetPosition(symbol)
		quantity := position.Quantity * 0.5
		
		if quantity > 0 {
			signalResult = &models.Signal{
				Type:      models.OrderTypeSell,
				Price:     currentPrice,
				Quantity:  quantity,
				Strength:  min(-histogram/currentPrice*100, 1.0),
				Reason:    fmt.Sprintf("MACD死叉：MACD(%.4f)下穿信号线(%.4f)", macd, signal),
			}
		}
	}
	
	return signalResult, nil
}

// calculateMACD 计算MACD指标
func calculateMACD(klines []models.Kline, fastPeriod, slowPeriod, signalPeriod int) (macd, signal, histogram float64) {
	// 计算快速和慢速EMA
	fastEMA := calculateEMA(klines, fastPeriod)
	slowEMA := calculateEMA(klines, slowPeriod)
	
	macd = fastEMA - slowEMA
	
	// 计算信号线（MACD的EMA）
	// 简化处理：使用最近几个周期的MACD值计算信号线
	if len(klines) >= signalPeriod {
		macdValues := make([]float64, signalPeriod)
		for i := 0; i < signalPeriod; i++ {
			subKlines := klines[:len(klines)-signalPeriod+i+1]
			fast := calculateEMA(subKlines, fastPeriod)
			slow := calculateEMA(subKlines, slowPeriod)
			macdValues[i] = fast - slow
		}
		signal = calculateEMAFromValues(macdValues, signalPeriod)
	}
	
	histogram = macd - signal
	return
}

// calculateEMA 计算指数移动平均线
func calculateEMA(klines []models.Kline, period int) float64 {
	if len(klines) == 0 {
		return 0
	}
	
	if len(klines) < period {
		// 如果数据不足，使用简单平均
		sum := 0.0
		for _, k := range klines {
			sum += k.Close
		}
		return sum / float64(len(klines))
	}
	
	multiplier := 2.0 / float64(period+1)
	ema := klines[len(klines)-period].Close
	
	for i := len(klines) - period + 1; i < len(klines); i++ {
		ema = (klines[i].Close * multiplier) + (ema * (1 - multiplier))
	}
	
	return ema
}

// calculateEMAFromValues 从数值数组计算EMA
func calculateEMAFromValues(values []float64, period int) float64 {
	if len(values) == 0 {
		return 0
	}
	
	multiplier := 2.0 / float64(period+1)
	ema := values[0]
	
	for i := 1; i < len(values); i++ {
		ema = (values[i] * multiplier) + (ema * (1 - multiplier))
	}
	
	return ema
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

