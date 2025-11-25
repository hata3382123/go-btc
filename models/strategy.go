package models

// StrategyConfig 策略配置
type StrategyConfig struct {
	Name        string            `json:"name"`
	Enabled     bool              `json:"enabled"`
	Parameters  map[string]interface{} `json:"parameters"`
	Symbol      string            `json:"symbol"`
	InitialCapital float64        `json:"initial_capital"`
}

// Signal 交易信号
type Signal struct {
	Type      OrderType `json:"type"`      // BUY or SELL
	Price     float64   `json:"price"`     // 建议价格
	Quantity  float64   `json:"quantity"`  // 建议数量
	Strength  float64   `json:"strength"`  // 信号强度 0-1
	Reason    string    `json:"reason"`    // 信号原因
	Timestamp int64     `json:"timestamp"`
}

