package models

// OrderItem is a single line item inside a create-order request.
type OrderItem struct {
	ProductID int64 `json:"productId"`
	Quantity  int32 `json:"quantity"`
}

// CreateOrderRequest is the payload accepted by the place-order endpoint.
type CreateOrderRequest struct {
	CustomerID int64       `json:"customerId"`
	Items      []OrderItem `json:"items"`
}
