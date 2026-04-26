package dto

type CreateOrderRequest struct {
	Items []OrderItem `json:"items" binding:"required"`
}

type OrderItem struct {
	VariantID uint  `json:"variant_id"`
	Quantity  int32 `json:"quantity"`
}
