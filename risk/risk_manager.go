package risk

import (
	"fmt"
	"go-BTC/models"
)

// RiskManager 风险管理器
type RiskManager struct {
	maxPositionSize    float64 // 最大单次持仓比例
	maxDailyLoss       float64 // 最大单日亏损比例
	stopLossPercent    float64 // 止损百分比
	takeProfitPercent  float64 // 止盈百分比
	dailyLoss          float64 // 当日亏损
}

// NewRiskManager 创建风险管理器
func NewRiskManager(maxPositionSize, maxDailyLoss, stopLoss, takeProfit float64) *RiskManager {
	return &RiskManager{
		maxPositionSize:   maxPositionSize,
		maxDailyLoss:      maxDailyLoss,
		stopLossPercent:   stopLoss,
		takeProfitPercent: takeProfit,
		dailyLoss:         0,
	}
}

// ValidateOrder 验证订单是否符合风险管理规则
func (rm *RiskManager) ValidateOrder(order *models.Order, balance float64, position *models.Position) error {
	if order.Type == models.OrderTypeBuy {
		cost := order.Price * order.Quantity
		positionRatio := cost / balance
		
		// 检查单次持仓是否超过限制
		if positionRatio > rm.maxPositionSize {
			return &RiskError{
				Reason: "单次持仓超过最大限制",
				MaxRatio: rm.maxPositionSize,
				ActualRatio: positionRatio,
			}
		}
		
		// 检查是否超过单日亏损限制
		if rm.dailyLoss < -balance*rm.maxDailyLoss {
			return &RiskError{
				Reason: "已达到单日最大亏损限制",
			}
		}
	}
	
	return nil
}

// AdjustQuantity 根据风险管理规则调整订单数量
func (rm *RiskManager) AdjustQuantity(signal *models.Signal, balance float64, position *models.Position) float64 {
	if signal.Type == models.OrderTypeBuy {
		maxCost := balance * rm.maxPositionSize
		maxQuantity := maxCost / signal.Price
		if signal.Quantity > maxQuantity {
			return maxQuantity
		}
	}
	
	return signal.Quantity
}

// CheckStopLoss 检查是否需要止损
func (rm *RiskManager) CheckStopLoss(position *models.Position, currentPrice float64) bool {
	if position.Quantity <= 0 {
		return false
	}
	
	lossPercent := (currentPrice - position.AvgPrice) / position.AvgPrice * 100
	return lossPercent <= -rm.stopLossPercent
}

// CheckTakeProfit 检查是否需要止盈
func (rm *RiskManager) CheckTakeProfit(position *models.Position, currentPrice float64) bool {
	if position.Quantity <= 0 {
		return false
	}
	
	profitPercent := (currentPrice - position.AvgPrice) / position.AvgPrice * 100
	return profitPercent >= rm.takeProfitPercent
}

// UpdateDailyLoss 更新当日亏损
func (rm *RiskManager) UpdateDailyLoss(loss float64) {
	rm.dailyLoss += loss
}

// ResetDailyLoss 重置当日亏损（每日开始时调用）
func (rm *RiskManager) ResetDailyLoss() {
	rm.dailyLoss = 0
}

// RiskError 风险错误
type RiskError struct {
	Reason      string
	MaxRatio    float64
	ActualRatio float64
}

func (e *RiskError) Error() string {
	if e.MaxRatio > 0 {
		return fmt.Sprintf("%s: 最大比例=%.2f%%, 实际比例=%.2f%%", 
			e.Reason, e.MaxRatio*100, e.ActualRatio*100)
	}
	return e.Reason
}

