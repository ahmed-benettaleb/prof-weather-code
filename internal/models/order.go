package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID   primitive.ObjectID `json:"product_id" bson:"product_id" binding:"required"`
	ProductName string             `json:"product_name" bson:"product_name"`
	Quantity    int                `json:"quantity" bson:"quantity" binding:"required,gt=0"`
	Price       float64            `json:"price" bson:"price" binding:"required,gt=0"`
	Total       float64            `json:"total" bson:"total"`
}

// ShippingAddress represents a shipping address
type ShippingAddress struct {
	FirstName string `json:"first_name" bson:"first_name" binding:"required,min=1,max=50"`
	LastName  string `json:"last_name" bson:"last_name" binding:"required,min=1,max=50"`
	Address1  string `json:"address1" bson:"address1" binding:"required,min=1,max=200"`
	Address2  string `json:"address2" bson:"address2"`
	City      string `json:"city" bson:"city" binding:"required,min=1,max=100"`
	State     string `json:"state" bson:"state" binding:"required,min=1,max=100"`
	ZipCode   string `json:"zip_code" bson:"zip_code" binding:"required,min=1,max=20"`
	Country   string `json:"country" bson:"country" binding:"required,min=1,max=100"`
	Phone     string `json:"phone" bson:"phone" binding:"required,min=1,max=20"`
}

// Order represents an order in the system
type Order struct {
	ID              primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber     string             `json:"order_number" bson:"order_number"`
	UserID          primitive.ObjectID `json:"user_id" bson:"user_id" binding:"required"`
	Items           []OrderItem        `json:"items" bson:"items" binding:"required,dive"`
	Status          OrderStatus        `json:"status" bson:"status"`
	Subtotal        float64            `json:"subtotal" bson:"subtotal"`
	Tax             float64            `json:"tax" bson:"tax"`
	Shipping        float64            `json:"shipping" bson:"shipping"`
	Total           float64            `json:"total" bson:"total"`
	ShippingAddress ShippingAddress    `json:"shipping_address" bson:"shipping_address" binding:"required"`
	PaymentMethod   string             `json:"payment_method" bson:"payment_method" binding:"required"`
	Notes           string             `json:"notes" bson:"notes"`
	CreatedAt       time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at" bson:"updated_at"`
}

// OrderCreateRequest represents the request payload for creating an order
type OrderCreateRequest struct {
	Items           []OrderItemRequest `json:"items" binding:"required,dive"`
	ShippingAddress ShippingAddress    `json:"shipping_address" binding:"required"`
	PaymentMethod   string             `json:"payment_method" binding:"required,oneof=credit_card paypal bank_transfer"`
	Notes           string             `json:"notes"`
}

// OrderItemRequest represents an order item in the create request
type OrderItemRequest struct {
	ProductID primitive.ObjectID `json:"product_id" binding:"required"`
	Quantity  int                `json:"quantity" binding:"required,gt=0"`
}

// OrderUpdateRequest represents the request payload for updating an order
type OrderUpdateRequest struct {
	Status          OrderStatus      `json:"status,omitempty" binding:"omitempty,oneof=pending confirmed processing shipped delivered cancelled refunded"`
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
	PaymentMethod   string           `json:"payment_method,omitempty" binding:"omitempty,oneof=credit_card paypal bank_transfer"`
	Notes           string           `json:"notes,omitempty"`
}

// OrderResponse represents the response payload for order data
type OrderResponse struct {
	ID              primitive.ObjectID `json:"id"`
	OrderNumber     string             `json:"order_number"`
	UserID          primitive.ObjectID `json:"user_id"`
	Items           []OrderItem        `json:"items"`
	Status          OrderStatus        `json:"status"`
	Subtotal        float64            `json:"subtotal"`
	Tax             float64            `json:"tax"`
	Shipping        float64            `json:"shipping"`
	Total           float64            `json:"total"`
	ShippingAddress ShippingAddress    `json:"shipping_address"`
	PaymentMethod   string             `json:"payment_method"`
	Notes           string             `json:"notes"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

// ToResponse converts Order to OrderResponse
func (o *Order) ToResponse() *OrderResponse {
	return &OrderResponse{
		ID:              o.ID,
		OrderNumber:     o.OrderNumber,
		UserID:          o.UserID,
		Items:           o.Items,
		Status:          o.Status,
		Subtotal:        o.Subtotal,
		Tax:             o.Tax,
		Shipping:        o.Shipping,
		Total:           o.Total,
		ShippingAddress: o.ShippingAddress,
		PaymentMethod:   o.PaymentMethod,
		Notes:           o.Notes,
		CreatedAt:       o.CreatedAt,
		UpdatedAt:       o.UpdatedAt,
	}
}

// OrderQueryParams represents query parameters for order search
type OrderQueryParams struct {
	Page        int         `form:"page,default=1" binding:"min=1"`
	Limit       int         `form:"limit,default=10" binding:"min=1,max=100"`
	Status      OrderStatus `form:"status" binding:"omitempty,oneof=pending confirmed processing shipped delivered cancelled refunded"`
	UserID      string      `form:"user_id"`
	DateFrom    string      `form:"date_from"`
	DateTo      string      `form:"date_to"`
	SortBy      string      `form:"sort_by,default=created_at" binding:"oneof=created_at updated_at total order_number"`
	SortDir     string      `form:"sort_dir,default=desc" binding:"oneof=asc desc"`
	OrderNumber string      `form:"order_number"`
}
