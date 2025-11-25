# 比特币交易策略系统

一个用Go语言编写的比特币交易策略系统，支持多种技术指标策略，包含完整的风险管理和模拟交易功能。

## 功能特性

### 📊 交易策略
- **移动平均线策略 (MA)**: 基于短期和长期移动平均线的金叉死叉信号
- **RSI相对强弱指标策略**: 基于超买超卖区域的交易信号
- **MACD策略**: 基于MACD指标的金叉死叉信号

### 🛡️ 风险管理
- 最大持仓比例限制
- 单日最大亏损限制
- 自动止损功能
- 自动止盈功能

### 💱 交易所支持
- **模拟交易所**: 用于测试和演示，无需API密钥
- **币安交易所**: 支持币安正式网和测试网，完整的API集成

### ⚙️ 配置管理
- JSON配置文件
- 策略参数可配置
- 风险管理参数可配置

## 项目结构

```
go-BTC/
├── main.go                 # 主程序入口
├── go.mod                  # Go模块文件
├── config.json             # 配置文件（运行后自动生成）
├── config/                 # 配置管理模块
│   └── config.go
├── models/                 # 数据模型
│   ├── order.go           # 订单模型
│   ├── price.go           # 价格模型
│   └── strategy.go        # 策略模型
├── exchange/              # 交易所接口
│   ├── exchange.go        # 交易所接口定义
│   ├── mock_exchange.go   # 模拟交易所实现
│   └── binance_exchange.go # 币安交易所实现
├── strategy/              # 交易策略
│   ├── strategy.go        # 策略接口
│   ├── ma_strategy.go     # 移动平均线策略
│   ├── rsi_strategy.go    # RSI策略
│   └── macd_strategy.go   # MACD策略
└── risk/                  # 风险管理
    └── risk_manager.go    # 风险管理器
```

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 运行程序

```bash
go run main.go
```

首次运行会自动创建 `config.json` 配置文件。

### 3. 配置说明

编辑 `config.json` 文件来自定义策略和风险参数：

```json
{
  "exchange": {
    "type": "mock",
    "initial_balance": 10000.0,
    "initial_price": 50000.0,
    "binance": {
      "api_key": "your_api_key_here",
      "api_secret": "your_api_secret_here",
      "testnet": true
    }
  },
  "strategies": [
    {
      "name": "移动平均线策略",
      "enabled": true,
      "symbol": "BTC/USDT",
      "initial_capital": 10000.0,
      "parameters": {
        "short_period": 5.0,
        "long_period": 20.0
      }
    }
  ],
  "risk": {
    "max_position_size": 0.2,
    "max_daily_loss": 0.05,
    "stop_loss_percent": 2.0,
    "take_profit_percent": 5.0
  },
  "trading": {
    "symbol": "BTC/USDT",
    "interval": "10s",
    "min_signal_strength": 0.5
  }
}
```

### 配置参数说明

#### 交易所配置
- `type`: 交易所类型
  - `"mock"`: 模拟交易所（用于测试，无需API密钥）
  - `"binance"`: 币安交易所（需要API密钥）
- `initial_balance`: 初始余额（USDT，仅模拟交易所使用）
- `initial_price`: 初始BTC价格（USDT，仅模拟交易所使用）
- `binance`: 币安API配置（仅当type为"binance"时需要）
  - `api_key`: 币安API Key
  - `api_secret`: 币安API Secret
  - `testnet`: 是否使用测试网（true=测试网，false=正式网）

#### 策略配置
- `name`: 策略名称
- `enabled`: 是否启用该策略
- `symbol`: 交易对
- `parameters`: 策略特定参数

**移动平均线策略参数：**
- `short_period`: 短期均线周期（默认5）
- `long_period`: 长期均线周期（默认20）

**RSI策略参数：**
- `period`: RSI计算周期（默认14）
- `oversold`: 超卖阈值（默认30）
- `overbought`: 超买阈值（默认70）

**MACD策略参数：**
- `fast_period`: 快速EMA周期（默认12）
- `slow_period`: 慢速EMA周期（默认26）
- `signal_period`: 信号线周期（默认9）

#### 风险管理配置
- `max_position_size`: 最大单次持仓比例（0-1，默认0.2即20%）
- `max_daily_loss`: 最大单日亏损比例（0-1，默认0.05即5%）
- `stop_loss_percent`: 止损百分比（默认2.0%）
- `take_profit_percent`: 止盈百分比（默认5.0%）

#### 交易配置
- `symbol`: 交易对（默认"BTC/USDT"）
- `interval`: 策略检查间隔（默认"10s"）
- `min_signal_strength`: 最小信号强度阈值（0-1，默认0.5）

## 使用示例

### 使用模拟交易所（推荐用于测试）

1. 确保 `config.json` 中 `exchange.type` 设置为 `"mock"`
2. 运行程序：
```bash
go run main.go
```

### 使用币安交易所

#### 1. 获取币安API密钥

1. 登录币安账户
2. 进入 **API管理** 页面
3. 创建新的API密钥
4. **重要**: 
   - 建议先使用**测试网**进行测试（设置 `testnet: true`）
   - 正式网API密钥请妥善保管，不要泄露
   - 建议只开启**现货交易**权限，不要开启提币权限

#### 2. 配置币安API

编辑 `config.json`：

```json
{
  "exchange": {
    "type": "binance",
    "binance": {
      "api_key": "your_api_key_here",
      "api_secret": "your_api_secret_here",
      "testnet": true
    }
  }
}
```

#### 3. 运行程序

```bash
go run main.go
```

程序会：
1. 加载配置文件
2. 连接到币安交易所（测试网或正式网）
3. 初始化策略
4. 定期运行策略分析
5. 根据策略信号执行真实交易
6. 自动检查止损和止盈

⚠️ **警告**: 使用正式网时，程序会进行真实交易，请确保：
- 充分测试策略
- 设置合理的风险管理参数
- 使用小额资金测试
- 监控程序运行状态

### 停止程序

按 `Ctrl+C` 停止程序，程序会优雅关闭并显示最终状态。

## 策略说明

### 移动平均线策略 (MA)

当短期移动平均线上穿长期移动平均线时产生买入信号（金叉），下穿时产生卖出信号（死叉）。

### RSI策略

当RSI指标低于超卖阈值时产生买入信号，高于超买阈值时产生卖出信号。

### MACD策略

当MACD线上穿信号线时产生买入信号（金叉），下穿时产生卖出信号（死叉）。

## 扩展开发

### 添加新策略

1. 在 `strategy/` 目录下创建新策略文件
2. 实现 `strategy.Strategy` 接口
3. 在 `main.go` 的 `NewTradingBot` 函数中注册新策略

示例：

```go
case "新策略名称":
    s = strategy.NewYourStrategy(&strategyConfig)
```

### 接入其他交易所

1. 在 `exchange/` 目录下实现 `exchange.Exchange` 接口
2. 在 `main.go` 的 `NewTradingBot` 函数中添加新交易所类型
3. 在配置文件中添加相应的配置项

参考 `binance_exchange.go` 的实现方式。

## 注意事项

⚠️ **重要提示：**
- 本系统主要用于学习和测试目的
- 模拟交易所的价格是随机生成的，不代表真实市场
- **使用币安API前，强烈建议先在测试网测试**
- 实盘交易前请充分测试和验证策略
- 加密货币交易存在高风险，请谨慎使用
- 建议使用小额资金进行实盘测试
- 定期检查程序运行状态和交易记录
- API密钥请妥善保管，不要提交到代码仓库

## 依赖

- Go 1.21+
- github.com/shopspring/decimal (用于精确的数值计算)

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

