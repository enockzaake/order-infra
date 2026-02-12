package domain

const (
	EventOrderCreated  = "order.created"
	EventOrderPaid     = "order.paid"
	EventOrderShipped  = "order.shipped"
	EventPaymentFailed = "payment.failed"
)

type OrderEvent struct {
	EventType     string `json:"event_type"`
	OrderID       string `json:"order_id"`
	Order         *Order `json:"order,omitempty"`
	CustomerEmail string `json:"customer_email,omitempty"` // For payment.failed when Order not included
	Timestamp     string `json:"timestamp"`
}
