package container

import (
	"errors"

	fulfillmentapp "github.com/dujiao-next/internal/modules/fulfillment/application"
	orderapp "github.com/dujiao-next/internal/modules/order/application"
)

// wireServiceDependencies 收口构造后才能建立的双向或延迟依赖。
func (c *Container) wireServiceDependencies() {
	c.UserAuthService.SetMemberLevelService(c.MemberLevelService)
	c.OrderRefundService.SetResellerAccounting(c.ResellerAccountingLedger)
	c.PaymentService.SetMemberLevelService(c.MemberLevelService)
	c.PaymentService.SetProcurementService(c.ProcurementOrderService)
	c.PaymentService.SetDownstreamCallbackService(c.DownstreamCallbackService)
	c.FulfillmentService.SetDownstreamCallbackService(c.DownstreamCallbackService)
	// 队列不可用时支付成功仍需发货：注入同步兜底交付（依赖两个服务都已构造）。
	c.PaymentService.SetAutoFulfillFallback(autoFulfillFallbackAdapter{svc: c.FulfillmentService})
}

// autoFulfillFallbackAdapter 为支付模块提供同步兜底交付能力。
// 异步队列不可用（未启用 Redis / 队列关闭 / 入队失败）时，支付成功回调
// 通过它直接驱动一次自动交付，避免「已付款却永不发货」。
type autoFulfillFallbackAdapter struct {
	svc *fulfillmentapp.Service
}

// AutoFulfillOrder 同步执行一次自动交付。
// 重复交付、非自动交付、订单状态不允许、订单不存在都属于可忽略情形，
// 与 worker consumer 的 handleOrderAutoFulfill 判定保持一致，返回 nil 让调用方继续。
func (a autoFulfillFallbackAdapter) AutoFulfillOrder(orderID uint) error {
	if a.svc == nil || orderID == 0 {
		return nil
	}
	_, err := a.svc.CreateAuto(orderID)
	switch {
	case err == nil,
		errors.Is(err, fulfillmentapp.ErrFulfillmentExists),
		errors.Is(err, fulfillmentapp.ErrFulfillmentNotAuto),
		errors.Is(err, orderapp.ErrOrderStatusInvalid),
		errors.Is(err, orderapp.ErrOrderNotFound):
		return nil
	default:
		return err
	}
}
