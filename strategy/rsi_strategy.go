package strategy

import (
	"fmt"
	"go-BTC/exchange"
	"go-BTC/models"
)

// RSIStrategy RSI相对强弱指标策略
type RSIStrategy struct {
	config    *models.StrategyConfig
	period    int
	oversold  float64 // 超卖阈值
	overbought float64 // 超买阈值
}

// NewRSIStrategy 创建RSI策略
func NewRSIStrategy(config *models.StrategyConfig) *RSIStrategy {
	period := 14
	oversold := 30.0
	overbought := 70.0
	
	if val, ok := config.Parameters["period"].(float64); ok {
		period = int(val)
	}
	if val, ok := config.Parameters["oversold"].(float64); ok {
		oversold = val
	}
	if val, ok := config.Parameters["overbought"].(float64); ok {
		overbought = val
	}
	
	return &RSIStrategy{
		config:     config,
		period:     period,
		oversold:   oversold,
		overbought: overbought,
	}
}

func (s *RSIStrategy) Name() string {
	return "RSI相对强弱指标策略"
}

func (s *RSIStrategy) GetConfig() *models.StrategyConfig {
	return s.config
}

func (s *RSIStrategy) UpdateConfig(config *models.StrategyConfig) {
	s.config = config
	if val, ok := config.Parameters["period"].(float64); ok {
		s.period = int(val)
	}
	if val, ok := config.Parameters["oversold"].(float64); ok {
		s.oversold = val
	}
	if val, ok := config.Parameters["overbought"].(float64); ok {
		s.overbought = val
	}
}

func (s *RSIStrategy) Analyze(ex exchange.Exchange, symbol string) (*models.Signal, error) {
	klines, err := ex.GetKlines(symbol, "1m", s.period+10)
	if err != nil {
		return nil, err
	}
	
	if len(klines) < s.period+1 {
		return nil, fmt.Errorf("K线数据不足，需要至少%d根", s.period+1)
	}
	
	// 计算RSI
	rsi := calculateRSI(klines, s.period)
	
	currentPrice := klines[len(klines)-1].Close
	var signal *models.Signal
	
	// RSI < 超卖阈值，买入信号
	if rsi < s.oversold {
		balance, _ := ex.GetBalance()
		quantity := balance * 0.15 / currentPrice // 使用15%的资金
		
		signal = &models.Signal{
			Type:      models.OrderTypeBuy,
			Price:     currentPrice,
			Quantity:  quantity,
			Strength:  (s.oversold - rsi) / s.oversold, // RSI越低，信号越强
			Reason:    fmt.Sprintf("RSI超卖信号：RSI=%.2f < %.2f", rsi, s.oversold),
		}
	}
	
	// RSI > 超买阈值，卖出信号
	if rsi > s.overbought {
		position, _ := ex.GetPosition(symbol)
		quantity := position.Quantity * 0.5
		
		if quantity > 0 {
			signal = &models.Signal{
				Type:      models.OrderTypeSell,
				Price:     currentPrice,
				Quantity:  quantity,
				Strength:  (rsi - s.overbought) / (100 - s.overbought),
				Reason:    fmt.Sprintf("RSI超买信号：RSI=%.2f > %.2f", rsi, s.overbought),
			}
		}
	}
	
	return signal, nil
}

// calculateRSI 计算RSI指标
func calculateRSI(klines []models.Kline, period int) float64 {
	if len(klines) < period+1 {
		return 50.0 // 默认值
	}
	
	var gains, losses float64
	
	for i := len(klines) - period; i < len(klines); i++ {
		change := klines[i].Close - klines[i-1].Close
		if change > 0 {
			gains += change
		} else {
			losses -= change
		}
	}
	
	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)
	
	if avgLoss == 0 {
		return 100.0
	}
	
	rs := avgGain / avgLoss
	rsi := 100 - (100 / (1 + rs))
	
	return rsi
}

