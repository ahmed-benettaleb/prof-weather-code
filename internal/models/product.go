package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Product represents a product in the system
type Product struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name" binding:"required,min=1,max=200"`
	Description string             `json:"description" bson:"description" binding:"required,min=1,max=1000"`
	Price       float64            `json:"price" bson:"price" binding:"required,gt=0"`
	Category    string             `json:"category" bson:"category" binding:"required,min=1,max=100"`
	Brand       string             `json:"brand" bson:"brand" binding:"required,min=1,max=100"`
	SKU         string             `json:"sku" bson:"sku" binding:"required,min=1,max=50"`
	Stock       int                `json:"stock" bson:"stock" binding:"required,gte=0"`
	IsActive    bool               `json:"is_active" bson:"is_active"`
	Tags        []string           `json:"tags" bson:"tags"`
	Images      []string           `json:"images" bson:"images"`
	CreatedBy   primitive.ObjectID `json:"created_by" bson:"created_by"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

// ProductCreateRequest represents the request payload for creating a product
type ProductCreateRequest struct {
	Name        string   `json:"name" binding:"required,min=1,max=200"`
	Description string   `json:"description" binding:"required,min=1,max=1000"`
	Price       float64  `json:"price" binding:"required,gt=0"`
	Category    string   `json:"category" binding:"required,min=1,max=100"`
	Brand       string   `json:"brand" binding:"required,min=1,max=100"`
	SKU         string   `json:"sku" binding:"required,min=1,max=50"`
	Stock       int      `json:"stock" binding:"required,gte=0"`
	Tags        []string `json:"tags"`
	Images      []string `json:"images"`
}

// ProductUpdateRequest represents the request payload for updating a product
type ProductUpdateRequest struct {
	Name        string   `json:"name,omitempty" binding:"omitempty,min=1,max=200"`
	Description string   `json:"description,omitempty" binding:"omitempty,min=1,max=1000"`
	Price       *float64 `json:"price,omitempty" binding:"omitempty,gt=0"`
	Category    string   `json:"category,omitempty" binding:"omitempty,min=1,max=100"`
	Brand       string   `json:"brand,omitempty" binding:"omitempty,min=1,max=100"`
	SKU         string   `json:"sku,omitempty" binding:"omitempty,min=1,max=50"`
	Stock       *int     `json:"stock,omitempty" binding:"omitempty,gte=0"`
	IsActive    *bool    `json:"is_active,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Images      []string `json:"images,omitempty"`
}

// ProductResponse represents the response payload for product data
type ProductResponse struct {
	ID          primitive.ObjectID `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Price       float64            `json:"price"`
	Category    string             `json:"category"`
	Brand       string             `json:"brand"`
	SKU         string             `json:"sku"`
	Stock       int                `json:"stock"`
	IsActive    bool               `json:"is_active"`
	Tags        []string           `json:"tags"`
	Images      []string           `json:"images"`
	CreatedBy   primitive.ObjectID `json:"created_by"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// ToResponse converts Product to ProductResponse
func (p *Product) ToResponse() *ProductResponse {
	return &ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Category:    p.Category,
		Brand:       p.Brand,
		SKU:         p.SKU,
		Stock:       p.Stock,
		IsActive:    p.IsActive,
		Tags:        p.Tags,
		Images:      p.Images,
		CreatedBy:   p.CreatedBy,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// ProductQueryParams represents query parameters for product search
type ProductQueryParams struct {
	Page     int     `form:"page,default=1" binding:"min=1"`
	Limit    int     `form:"limit,default=10" binding:"min=1,max=100"`
	Category string  `form:"category"`
	Brand    string  `form:"brand"`
	MinPrice float64 `form:"min_price" binding:"gte=0"`
	MaxPrice float64 `form:"max_price" binding:"gte=0"`
	Search   string  `form:"search"`
	SortBy   string  `form:"sort_by,default=created_at" binding:"oneof=name price created_at updated_at"`
	SortDir  string  `form:"sort_dir,default=desc" binding:"oneof=asc desc"`
	IsActive *bool   `form:"is_active"`
}
