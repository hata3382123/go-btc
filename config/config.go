package config

import (
	"encoding/json"
	"os"
	"go-BTC/models"
)

// Config 系统配置
type Config struct {
	Exchange struct {
		Type          string  `json:"type"`           // "mock" or "binance"
		InitialBalance float64 `json:"initial_balance"`
		InitialPrice  float64 `json:"initial_price"`
		// 币安API配置
		Binance struct {
			APIKey    string `json:"api_key"`
			APISecret string `json:"api_secret"`
			Testnet   bool   `json:"testnet"` // 是否使用测试网
		} `json:"binance"`
	} `json:"exchange"`
	
	Strategies []models.StrategyConfig `json:"strategies"`
	
	Risk struct {
		MaxPositionSize   float64 `json:"max_position_size"`   // 最大持仓比例 0-1
		MaxDailyLoss      float64 `json:"max_daily_loss"`      // 最大单日亏损比例 0-1
		StopLossPercent   float64 `json:"stop_loss_percent"`   // 止损百分比
		TakeProfitPercent float64 `json:"take_profit_percent"` // 止盈百分比
	} `json:"risk"`
	
	Trading struct {
		Symbol      string `json:"symbol"`       // 交易对
		Interval    string `json:"interval"`     // 检查间隔
		MinSignalStrength float64 `json:"min_signal_strength"` // 最小信号强度
	} `json:"trading"`
}

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}
	
	return &config, nil
}

// SaveConfig 保存配置文件
func SaveConfig(config *Config, path string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, data, 0644)
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *Config {
	config := &Config{}
	
	// 交易所配置
	config.Exchange.Type = "mock"
	config.Exchange.InitialBalance = 10000.0
	config.Exchange.InitialPrice = 50000.0
	
	// 策略配置
	config.Strategies = []models.StrategyConfig{
		{
			Name:        "移动平均线策略",
			Enabled:     true,
			Symbol:      "BTC/USDT",
			InitialCapital: 10000.0,
			Parameters: map[string]interface{}{
				"short_period": 5.0,
				"long_period":  20.0,
			},
		},
		{
			Name:        "RSI策略",
			Enabled:     true,
			Symbol:      "BTC/USDT",
			InitialCapital: 10000.0,
			Parameters: map[string]interface{}{
				"period":    14.0,
				"oversold":  30.0,
				"overbought": 70.0,
			},
		},
		{
			Name:        "MACD策略",
			Enabled:     false,
			Symbol:      "BTC/USDT",
			InitialCapital: 10000.0,
			Parameters: map[string]interface{}{
				"fast_period":   12.0,
				"slow_period":   26.0,
				"signal_period": 9.0,
			},
		},
	}
	
	// 风险管理配置
	config.Risk.MaxPositionSize = 0.2   // 最大20%资金用于单次交易
	config.Risk.MaxDailyLoss = 0.05     // 最大5%单日亏损
	config.Risk.StopLossPercent = 2.0   // 2%止损
	config.Risk.TakeProfitPercent = 5.0 // 5%止盈
	
	// 交易配置
	config.Trading.Symbol = "BTC/USDT"
	config.Trading.Interval = "10s"
	config.Trading.MinSignalStrength = 0.5
	
	return config
}

