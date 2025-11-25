package strategy

import (
	"go-BTC/exchange"
	"go-BTC/models"
)

// Strategy 交易策略接口
type Strategy interface {
	// Name 策略名称
	Name() string
	
	// Analyze 分析市场并生成交易信号
	Analyze(ex exchange.Exchange, symbol string) (*models.Signal, error)
	
	// GetConfig 获取策略配置
	GetConfig() *models.StrategyConfig
	
	// UpdateConfig 更新策略配置
	UpdateConfig(config *models.StrategyConfig)
}

