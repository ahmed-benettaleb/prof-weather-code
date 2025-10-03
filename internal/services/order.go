package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"golang-gin-api/internal/database"
	"golang-gin-api/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// OrderService handles order-related database operations
type OrderService struct {
	db             *database.Database
	productService *ProductService
}

// NewOrderService creates a new order service
func NewOrderService(db *database.Database, productService *ProductService) *OrderService {
	return &OrderService{
		db:             db,
		productService: productService,
	}
}

// CreateOrder creates a new order
func (s *OrderService) CreateOrder(ctx context.Context, req *models.OrderCreateRequest, userID primitive.ObjectID) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	// Validate and calculate order items
	var orderItems []models.OrderItem
	var subtotal float64

	for _, item := range req.Items {
		// Get product details
		product, err := s.productService.GetProductByID(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %s not found: %w", item.ProductID.Hex(), err)
		}

		// Check if product is active
		if !product.IsActive {
			return nil, fmt.Errorf("product %s is not available", product.Name)
		}

		// Check stock availability
		if product.Stock < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s. Available: %d, Requested: %d", 
				product.Name, product.Stock, item.Quantity)
		}

		// Calculate item total
		itemTotal := product.Price * float64(item.Quantity)
		subtotal += itemTotal

		orderItem := models.OrderItem{
			ProductID:   item.ProductID,
			ProductName: product.Name,
			Quantity:    item.Quantity,
			Price:       product.Price,
			Total:       itemTotal,
		}

		orderItems = append(orderItems, orderItem)
	}

	// Calculate tax and shipping (simplified calculation)
	tax := subtotal * 0.1 // 10% tax
	shipping := 10.0      // Fixed shipping cost
	if subtotal > 100 {
		shipping = 0 // Free shipping for orders over $100
	}
	total := subtotal + tax + shipping

	// Generate order number
	orderNumber := s.generateOrderNumber()

	// Create order
	order := &models.Order{
		ID:              primitive.NewObjectID(),
		OrderNumber:     orderNumber,
		UserID:          userID,
		Items:           orderItems,
		Status:          models.OrderStatusPending,
		Subtotal:        math.Round(subtotal*100) / 100,
		Tax:             math.Round(tax*100) / 100,
		Shipping:        shipping,
		Total:           math.Round(total*100) / 100,
		ShippingAddress: req.ShippingAddress,
		PaymentMethod:   req.PaymentMethod,
		Notes:           req.Notes,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// Start transaction to ensure data consistency
	session, err := s.db.Client.StartSession()
	if err != nil {
		return nil, fmt.Errorf("failed to start session: %w", err)
	}
	defer session.EndSession(ctx)

	// Execute transaction
	err = mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
		// Insert order
		_, err := collection.InsertOne(sc, order)
		if err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		// Update product stock
		for _, item := range req.Items {
			err := s.productService.UpdateStock(sc, item.ProductID, -item.Quantity)
			if err != nil {
				return fmt.Errorf("failed to update stock for product %s: %w", item.ProductID.Hex(), err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

// GetOrderByID gets an order by ID
func (s *OrderService) GetOrderByID(ctx context.Context, id primitive.ObjectID) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	order := &models.Order{}
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("order not found")
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

// GetOrderByNumber gets an order by order number
func (s *OrderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	order := &models.Order{}
	err := collection.FindOne(ctx, bson.M{"order_number": orderNumber}).Decode(order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("order not found")
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

// UpdateOrder updates an order
func (s *OrderService) UpdateOrder(ctx context.Context, id primitive.ObjectID, req *models.OrderUpdateRequest) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	// Build update document
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if req.Status != "" {
		update["$set"].(bson.M)["status"] = req.Status
	}

	if req.ShippingAddress != nil {
		update["$set"].(bson.M)["shipping_address"] = req.ShippingAddress
	}

	if req.PaymentMethod != "" {
		update["$set"].(bson.M)["payment_method"] = req.PaymentMethod
	}

	if req.Notes != "" {
		update["$set"].(bson.M)["notes"] = req.Notes
	}

	// Update order
	result, err := collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	if err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	if result.MatchedCount == 0 {
		return nil, errors.New("order not found")
	}

	// Get updated order
	return s.GetOrderByID(ctx, id)
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(ctx context.Context, id primitive.ObjectID) error {
	// Get order first
	order, err := s.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	// Check if order can be cancelled
	if order.Status == models.OrderStatusCancelled || 
	   order.Status == models.OrderStatusDelivered ||
	   order.Status == models.OrderStatusRefunded {
		return errors.New("order cannot be cancelled")
	}

	collection := s.db.GetCollection("orders")

	// Start transaction to ensure data consistency
	session, err := s.db.Client.StartSession()
	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}
	defer session.EndSession(ctx)

	// Execute transaction
	err = mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
		// Update order status
		_, err := collection.UpdateOne(sc, bson.M{"_id": id}, bson.M{
			"$set": bson.M{
				"status":     models.OrderStatusCancelled,
				"updated_at": time.Now(),
			},
		})
		if err != nil {
			return fmt.Errorf("failed to cancel order: %w", err)
		}

		// Restore product stock
		for _, item := range order.Items {
			err := s.productService.UpdateStock(sc, item.ProductID, item.Quantity)
			if err != nil {
				return fmt.Errorf("failed to restore stock for product %s: %w", item.ProductID.Hex(), err)
			}
		}

		return nil
	})

	return err
}

// ListOrders lists orders with filtering and pagination
func (s *OrderService) ListOrders(ctx context.Context, params *models.OrderQueryParams) ([]*models.Order, int64, error) {
	collection := s.db.GetCollection("orders")

	// Build filter
	filter := bson.M{}

	if params.Status != "" {
		filter["status"] = params.Status
	}

	if params.UserID != "" {
		userID, err := primitive.ObjectIDFromHex(params.UserID)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid user ID: %w", err)
		}
		filter["user_id"] = userID
	}

	if params.OrderNumber != "" {
		filter["order_number"] = bson.M{"$regex": params.OrderNumber, "$options": "i"}
	}

	// Date range filter
	if params.DateFrom != "" || params.DateTo != "" {
		dateFilter := bson.M{}
		
		if params.DateFrom != "" {
			dateFrom, err := time.Parse("2006-01-02", params.DateFrom)
			if err != nil {
				return nil, 0, fmt.Errorf("invalid date_from format: %w", err)
			}
			dateFilter["$gte"] = dateFrom
		}
		
		if params.DateTo != "" {
			dateTo, err := time.Parse("2006-01-02", params.DateTo)
			if err != nil {
				return nil, 0, fmt.Errorf("invalid date_to format: %w", err)
			}
			// Add 24 hours to include the entire day
			dateTo = dateTo.Add(24 * time.Hour)
			dateFilter["$lt"] = dateTo
		}
		
		filter["created_at"] = dateFilter
	}

	// Calculate skip
	skip := (params.Page - 1) * params.Limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Build sort
	sort := bson.M{}
	sortDirection := 1
	if params.SortDir == "desc" {
		sortDirection = -1
	}
	sort[params.SortBy] = sortDirection

	// Find orders
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(params.Limit)).
		SetSort(sort)

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// GetUserOrders gets orders for a specific user
func (s *OrderService) GetUserOrders(ctx context.Context, userID primitive.ObjectID, page, limit int) ([]*models.Order, int64, error) {
	collection := s.db.GetCollection("orders")

	filter := bson.M{"user_id": userID}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Find orders
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.M{"created_at": -1})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// GetOrderStats gets order statistics
func (s *OrderService) GetOrderStats(ctx context.Context) (map[string]interface{}, error) {
	collection := s.db.GetCollection("orders")

	// Get total orders
	totalOrders, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to count total orders: %w", err)
	}

	// Get orders by status
	pipeline := []bson.M{
		{
			"$group": bson.M{
				"_id":   "$status",
				"count": bson.M{"$sum": 1},
				"total": bson.M{"$sum": "$total"},
			},
		},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate orders: %w", err)
	}
	defer cursor.Close(ctx)

	var statusStats []bson.M
	if err := cursor.All(ctx, &statusStats); err != nil {
		return nil, fmt.Errorf("failed to decode status stats: %w", err)
	}

	// Get total revenue
	revenuePipeline := []bson.M{
		{
			"$match": bson.M{
				"status": bson.M{"$in": []models.OrderStatus{
					models.OrderStatusConfirmed,
					models.OrderStatusProcessing,
					models.OrderStatusShipped,
					models.OrderStatusDelivered,
				}},
			},
		},
		{
			"$group": bson.M{
				"_id":           nil,
				"total_revenue": bson.M{"$sum": "$total"},
			},
		},
	}

	revenueCursor, err := collection.Aggregate(ctx, revenuePipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate revenue: %w", err)
	}
	defer revenueCursor.Close(ctx)

	var revenueResult []bson.M
	if err := revenueCursor.All(ctx, &revenueResult); err != nil {
		return nil, fmt.Errorf("failed to decode revenue: %w", err)
	}

	totalRevenue := 0.0
	if len(revenueResult) > 0 {
		if revenue, ok := revenueResult[0]["total_revenue"].(float64); ok {
			totalRevenue = revenue
		}
	}

	return map[string]interface{}{
		"total_orders":   totalOrders,
		"total_revenue":  totalRevenue,
		"status_stats":   statusStats,
	}, nil
}

// generateOrderNumber generates a unique order number
func (s *OrderService) generateOrderNumber() string {
	now := time.Now()
	return fmt.Sprintf("ORD-%d%02d%02d-%d", 
		now.Year(), now.Month(), now.Day(), now.Unix())
}
