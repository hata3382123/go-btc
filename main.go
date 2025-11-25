package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	
	"go-BTC/config"
	"go-BTC/exchange"
	"go-BTC/models"
	"go-BTC/risk"
	"go-BTC/strategy"
)

type TradingBot struct {
	exchange      exchange.Exchange
	strategies    []strategy.Strategy
	riskManager   *risk.RiskManager
	config        *config.Config
	running       bool
}

func NewTradingBot(cfg *config.Config) (*TradingBot, error) {
	bot := &TradingBot{
		config: cfg,
		running: false,
	}
	
	// 初始化交易所
	switch cfg.Exchange.Type {
	case "mock":
		bot.exchange = exchange.NewMockExchange(
			cfg.Exchange.InitialBalance,
			cfg.Exchange.InitialPrice,
		)
	case "binance":
		if cfg.Exchange.Binance.APIKey == "" || cfg.Exchange.Binance.APISecret == "" {
			return nil, fmt.Errorf("币安API配置不完整，请设置api_key和api_secret")
		}
		bot.exchange = exchange.NewBinanceExchange(
			cfg.Exchange.Binance.APIKey,
			cfg.Exchange.Binance.APISecret,
			cfg.Exchange.Binance.Testnet,
		)
		networkType := " (正式网)"
		if cfg.Exchange.Binance.Testnet {
			networkType = " (测试网)"
		}
		log.Println("已连接到币安交易所" + networkType)
	default:
		return nil, fmt.Errorf("不支持的交易所类型: %s (支持: mock, binance)", cfg.Exchange.Type)
	}
	
	// 初始化策略
	bot.strategies = make([]strategy.Strategy, 0)
	for _, strategyConfig := range cfg.Strategies {
		if !strategyConfig.Enabled {
			continue
		}
		
		var s strategy.Strategy
		switch strategyConfig.Name {
		case "移动平均线策略":
			s = strategy.NewMAStrategy(&strategyConfig)
		case "RSI策略":
			s = strategy.NewRSIStrategy(&strategyConfig)
		case "MACD策略":
			s = strategy.NewMACDStrategy(&strategyConfig)
		default:
			log.Printf("未知策略: %s", strategyConfig.Name)
			continue
		}
		
		bot.strategies = append(bot.strategies, s)
		log.Printf("已加载策略: %s", s.Name())
	}
	
	// 初始化风险管理器
	bot.riskManager = risk.NewRiskManager(
		cfg.Risk.MaxPositionSize,
		cfg.Risk.MaxDailyLoss,
		cfg.Risk.StopLossPercent,
		cfg.Risk.TakeProfitPercent,
	)
	
	return bot, nil
}

func (bot *TradingBot) Start() {
	bot.running = true
	log.Println("交易机器人启动...")
	
	interval, err := time.ParseDuration(bot.config.Trading.Interval)
	if err != nil {
		interval = 10 * time.Second
		log.Printf("解析间隔时间失败，使用默认值: %v", interval)
	}
	
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	// 处理信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	for {
		select {
		case <-sigChan:
			log.Println("收到停止信号，正在关闭...")
			bot.Stop()
			return
		case <-ticker.C:
			bot.runStrategies()
		}
	}
}

func (bot *TradingBot) runStrategies() {
	symbol := bot.config.Trading.Symbol
	
	// 检查止损和止盈
	bot.checkStopLossAndTakeProfit(symbol)
	
	// 运行所有策略
	for _, s := range bot.strategies {
		if !s.GetConfig().Enabled {
			continue
		}
		
		signal, err := s.Analyze(bot.exchange, symbol)
		if err != nil {
			log.Printf("策略 %s 分析失败: %v", s.Name(), err)
			continue
		}
		
		if signal == nil {
			continue
		}
		
		// 检查信号强度
		if signal.Strength < bot.config.Trading.MinSignalStrength {
			log.Printf("策略 %s 信号强度不足: %.2f < %.2f", 
				s.Name(), signal.Strength, bot.config.Trading.MinSignalStrength)
			continue
		}
		
		// 执行交易
		bot.executeSignal(signal, s.Name())
	}
}

func (bot *TradingBot) executeSignal(sig *models.Signal, strategyName string) {
	balance, _ := bot.exchange.GetBalance()
	position, _ := bot.exchange.GetPosition(bot.config.Trading.Symbol)
	
	// 调整数量
	quantity := bot.riskManager.AdjustQuantity(sig, balance, position)
	if quantity <= 0 {
		return
	}
	
	// 创建订单
	order := &models.Order{
		Symbol:   bot.config.Trading.Symbol,
		Type:     sig.Type,
		Price:    sig.Price,
		Quantity: quantity,
	}
	
	// 风险检查
	err := bot.riskManager.ValidateOrder(order, balance, position)
	if err != nil {
		log.Printf("策略 %s 订单被风险管理器拒绝: %v", strategyName, err)
		return
	}
	
	// 下单
	err = bot.exchange.PlaceOrder(order)
	if err != nil {
		log.Printf("策略 %s 下单失败: %v", strategyName, err)
		return
	}
	
	log.Printf("✅ 策略 %s 执行交易: %s %.4f @ %.2f (原因: %s, 强度: %.2f)",
		strategyName, sig.Type, quantity, sig.Price, sig.Reason, sig.Strength)
	
	// 更新持仓信息
	bot.printStatus()
}

func (bot *TradingBot) checkStopLossAndTakeProfit(symbol string) {
	position, _ := bot.exchange.GetPosition(symbol)
	if position.Quantity <= 0 {
		return
	}
	
	price, _ := bot.exchange.GetPrice(symbol)
	
	// 检查止损
	if bot.riskManager.CheckStopLoss(position, price.Price) {
		log.Printf("⚠️ 触发止损，当前价格: %.2f, 成本价: %.2f", price.Price, position.AvgPrice)
		order := &models.Order{
			Symbol:   symbol,
			Type:     models.OrderTypeSell,
			Price:    price.Price,
			Quantity: position.Quantity,
		}
		bot.exchange.PlaceOrder(order)
		log.Println("已执行止损订单")
		return
	}
	
	// 检查止盈
	if bot.riskManager.CheckTakeProfit(position, price.Price) {
		log.Printf("🎉 触发止盈，当前价格: %.2f, 成本价: %.2f", price.Price, position.AvgPrice)
		order := &models.Order{
			Symbol:   symbol,
			Type:     models.OrderTypeSell,
			Price:    price.Price,
			Quantity: position.Quantity * 0.5, // 止盈50%
		}
		bot.exchange.PlaceOrder(order)
		log.Println("已执行止盈订单")
	}
}

func (bot *TradingBot) printStatus() {
	balance, _ := bot.exchange.GetBalance()
	position, _ := bot.exchange.GetPosition(bot.config.Trading.Symbol)
	price, _ := bot.exchange.GetPrice(bot.config.Trading.Symbol)
	
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Printf("💰 余额: %.2f USDT\n", balance)
	fmt.Printf("📊 当前价格: %.2f USDT\n", price.Price)
	if position.Quantity > 0 {
		fmt.Printf("📈 持仓: %.4f BTC\n", position.Quantity)
		fmt.Printf("💵 成本价: %.2f USDT\n", position.AvgPrice)
		fmt.Printf("📉 未实现盈亏: %.2f USDT (%.2f%%)\n", 
			position.UnrealizedPNL, 
			(position.UnrealizedPNL/(position.AvgPrice*position.Quantity))*100)
	} else {
		fmt.Println("📈 持仓: 0 BTC")
	}
	fmt.Println(strings.Repeat("=", 50) + "\n")
}

func (bot *TradingBot) Stop() {
	bot.running = false
	log.Println("交易机器人已停止")
	bot.printStatus()
}

func main() {
	// 加载配置
	cfgPath := "config.json"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		log.Printf("加载配置文件失败，使用默认配置: %v", err)
		cfg = config.GetDefaultConfig()
		// 保存默认配置
		config.SaveConfig(cfg, cfgPath)
		log.Println("已创建默认配置文件: config.json")
	}
	
	// 打印配置信息
	cfgJSON, _ := json.MarshalIndent(cfg, "", "  ")
	log.Printf("当前配置:\n%s\n", string(cfgJSON))
	
	// 创建交易机器人
	bot, err := NewTradingBot(cfg)
	if err != nil {
		log.Fatalf("创建交易机器人失败: %v", err)
	}
	
	// 启动机器人
	bot.Start()
}

