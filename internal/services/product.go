package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang-gin-api/internal/database"
	"golang-gin-api/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ProductService handles product-related database operations
type ProductService struct {
	db *database.Database
}

// NewProductService creates a new product service
func NewProductService(db *database.Database) *ProductService {
	return &ProductService{
		db: db,
	}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, req *models.ProductCreateRequest, createdBy primitive.ObjectID) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	// Check if SKU already exists
	existingProduct := &models.Product{}
	err := collection.FindOne(ctx, bson.M{"sku": req.SKU}).Decode(existingProduct)
	if err == nil {
		return nil, errors.New("product with this SKU already exists")
	} else if err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("failed to check existing product: %w", err)
	}

	// Create product
	product := &models.Product{
		ID:          primitive.NewObjectID(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		Brand:       req.Brand,
		SKU:         req.SKU,
		Stock:       req.Stock,
		IsActive:    true,
		Tags:        req.Tags,
		Images:      req.Images,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = collection.InsertOne(ctx, product)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

// GetProductByID gets a product by ID
func (s *ProductService) GetProductByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	product := &models.Product{}
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

// GetProductBySKU gets a product by SKU
func (s *ProductService) GetProductBySKU(ctx context.Context, sku string) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	product := &models.Product{}
	err := collection.FindOne(ctx, bson.M{"sku": sku}).Decode(product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

// UpdateProduct updates a product
func (s *ProductService) UpdateProduct(ctx context.Context, id primitive.ObjectID, req *models.ProductUpdateRequest) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	// Build update document
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if req.Name != "" {
		update["$set"].(bson.M)["name"] = req.Name
	}

	if req.Description != "" {
		update["$set"].(bson.M)["description"] = req.Description
	}

	if req.Price != nil {
		update["$set"].(bson.M)["price"] = *req.Price
	}

	if req.Category != "" {
		update["$set"].(bson.M)["category"] = req.Category
	}

	if req.Brand != "" {
		update["$set"].(bson.M)["brand"] = req.Brand
	}

	if req.SKU != "" {
		// Check if SKU is already taken
		existingProduct := &models.Product{}
		err := collection.FindOne(ctx, bson.M{
			"sku": req.SKU,
			"_id": bson.M{"$ne": id},
		}).Decode(existingProduct)
		if err == nil {
			return nil, errors.New("SKU already taken")
		} else if err != mongo.ErrNoDocuments {
			return nil, fmt.Errorf("failed to check SKU: %w", err)
		}
		update["$set"].(bson.M)["sku"] = req.SKU
	}

	if req.Stock != nil {
		update["$set"].(bson.M)["stock"] = *req.Stock
	}

	if req.IsActive != nil {
		update["$set"].(bson.M)["is_active"] = *req.IsActive
	}

	if req.Tags != nil {
		update["$set"].(bson.M)["tags"] = req.Tags
	}

	if req.Images != nil {
		update["$set"].(bson.M)["images"] = req.Images
	}

	// Update product
	result, err := collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	if result.MatchedCount == 0 {
		return nil, errors.New("product not found")
	}

	// Get updated product
	return s.GetProductByID(ctx, id)
}

// DeleteProduct deletes a product
func (s *ProductService) DeleteProduct(ctx context.Context, id primitive.ObjectID) error {
	collection := s.db.GetCollection("products")

	result, err := collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	if result.DeletedCount == 0 {
		return errors.New("product not found")
	}

	return nil
}

// ListProducts lists products with filtering and pagination
func (s *ProductService) ListProducts(ctx context.Context, params *models.ProductQueryParams) ([]*models.Product, int64, error) {
	collection := s.db.GetCollection("products")

	// Build filter
	filter := bson.M{}

	if params.Category != "" {
		filter["category"] = bson.M{"$regex": params.Category, "$options": "i"}
	}

	if params.Brand != "" {
		filter["brand"] = bson.M{"$regex": params.Brand, "$options": "i"}
	}

	if params.MinPrice > 0 || params.MaxPrice > 0 {
		priceFilter := bson.M{}
		if params.MinPrice > 0 {
			priceFilter["$gte"] = params.MinPrice
		}
		if params.MaxPrice > 0 {
			priceFilter["$lte"] = params.MaxPrice
		}
		filter["price"] = priceFilter
	}

	if params.Search != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": params.Search, "$options": "i"}},
			{"description": bson.M{"$regex": params.Search, "$options": "i"}},
			{"tags": bson.M{"$in": []string{params.Search}}},
		}
	}

	if params.IsActive != nil {
		filter["is_active"] = *params.IsActive
	}

	// Calculate skip
	skip := (params.Page - 1) * params.Limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Build sort
	sort := bson.M{}
	sortDirection := 1
	if params.SortDir == "desc" {
		sortDirection = -1
	}
	sort[params.SortBy] = sortDirection

	// Find products
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(params.Limit)).
		SetSort(sort)

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// SearchProducts searches products by text
func (s *ProductService) SearchProducts(ctx context.Context, query string, page, limit int) ([]*models.Product, int64, error) {
	collection := s.db.GetCollection("products")

	// Build text search filter
	filter := bson.M{
		"$text": bson.M{
			"$search": query,
		},
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Find products with text search score
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.M{"score": bson.M{"$meta": "textScore"}})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// GetProductsByCategory gets products by category
func (s *ProductService) GetProductsByCategory(ctx context.Context, category string, page, limit int) ([]*models.Product, int64, error) {
	collection := s.db.GetCollection("products")

	filter := bson.M{
		"category":  bson.M{"$regex": category, "$options": "i"},
		"is_active": true,
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Find products
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.M{"created_at": -1})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// GetProductsByBrand gets products by brand
func (s *ProductService) GetProductsByBrand(ctx context.Context, brand string, page, limit int) ([]*models.Product, int64, error) {
	collection := s.db.GetCollection("products")

	filter := bson.M{
		"brand":     bson.M{"$regex": brand, "$options": "i"},
		"is_active": true,
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Find products
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.M{"created_at": -1})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// UpdateStock updates product stock
func (s *ProductService) UpdateStock(ctx context.Context, id primitive.ObjectID, quantity int) error {
	collection := s.db.GetCollection("products")

	result, err := collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{
		"$inc": bson.M{"stock": quantity},
		"$set": bson.M{"updated_at": time.Now()},
	})
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	if result.MatchedCount == 0 {
		return errors.New("product not found")
	}

	return nil
}

// GetCategories gets all unique categories
func (s *ProductService) GetCategories(ctx context.Context) ([]string, error) {
	collection := s.db.GetCollection("products")

	categories, err := collection.Distinct(ctx, "category", bson.M{"is_active": true})
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	var result []string
	for _, category := range categories {
		if str, ok := category.(string); ok {
			result = append(result, str)
		}
	}

	return result, nil
}

// GetBrands gets all unique brands
func (s *ProductService) GetBrands(ctx context.Context) ([]string, error) {
	collection := s.db.GetCollection("products")

	brands, err := collection.Distinct(ctx, "brand", bson.M{"is_active": true})
	if err != nil {
		return nil, fmt.Errorf("failed to get brands: %w", err)
	}

	var result []string
	for _, brand := range brands {
		if str, ok := brand.(string); ok {
			result = append(result, str)
		}
	}

	return result, nil
}
