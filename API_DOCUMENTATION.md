# API Documentation

## Overview

This document provides comprehensive documentation for the Golang Gin MongoDB REST API. The API follows RESTful principles and provides endpoints for user management, product catalog, order processing, and weather information.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Most endpoints require authentication via the `Authorization` header:

```
Authorization: Bearer <your-jwt-token>
```

### Token Types

- **Access Token**: Short-lived token (24 hours by default) for API access
- **Refresh Token**: Long-lived token (7 days by default) for obtaining new access tokens

## Response Format

All API responses follow a consistent format:

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response data here
  },
  "timestamp": "2023-12-01T12:00:00Z"
}
```

### Error Response
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": "Additional error details"
  },
  "timestamp": "2023-12-01T12:00:00Z"
}
```

### Paginated Response
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": [
    // Array of items
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 100,
    "pages": 10,
    "has_next": true,
    "has_prev": false
  },
  "timestamp": "2023-12-01T12:00:00Z"
}
```

## Endpoints

### Authentication Endpoints

#### Register User
```http
POST /api/v1/auth/register
```

**Request Body:**
```json
{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "user"
}
```

**Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": "507f1f77bcf86cd799439011",
      "username": "johndoe",
      "email": "john@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "user",
      "is_active": true,
      "created_at": "2023-12-01T12:00:00Z"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 86400
  }
}
```

#### Login
```http
POST /api/v1/auth/login
```

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response:** Same as register response.

#### Refresh Token
```http
POST /api/v1/auth/refresh
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### User Profile Endpoints

#### Get Profile
```http
GET /api/v1/profile
Authorization: Bearer <token>
```

#### Update Profile
```http
PUT /api/v1/profile
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "first_name": "John",
  "last_name": "Smith",
  "email": "johnsmith@example.com"
}
```

#### Change Password
```http
POST /api/v1/profile/change-password
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "current_password": "oldpassword123",
  "new_password": "newpassword123"
}
```

### Product Endpoints

#### List Products
```http
GET /api/v1/products?page=1&limit=10&category=Electronics&search=iPhone
Authorization: Bearer <token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10)
- `category` (optional): Filter by category
- `brand` (optional): Filter by brand
- `search` (optional): Search in name and description
- `sort_by` (optional): Sort field (default: created_at)
- `sort_dir` (optional): Sort direction (asc/desc, default: desc)

#### Get Product
```http
GET /api/v1/products/{id}
Authorization: Bearer <token>
```

#### Create Product (Admin Only)
```http
POST /api/v1/admin/products
Authorization: Bearer <admin-token>
```

**Request Body:**
```json
{
  "name": "iPhone 15 Pro",
  "description": "Latest iPhone with advanced features",
  "price": 999.99,
  "category": "Electronics",
  "brand": "Apple",
  "sku": "IPHONE-15-PRO-128GB",
  "stock": 100,
  "tags": ["smartphone", "apple", "electronics"],
  "images": ["image1.jpg", "image2.jpg"]
}
```

#### Update Product (Admin Only)
```http
PUT /api/v1/admin/products/{id}
Authorization: Bearer <admin-token>
```

#### Delete Product (Admin Only)
```http
DELETE /api/v1/admin/products/{id}
Authorization: Bearer <admin-token>
```

### Order Endpoints

#### Create Order
```http
POST /api/v1/orders
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "items": [
    {
      "product_id": "507f1f77bcf86cd799439011",
      "quantity": 2
    }
  ],
  "shipping_address": {
    "first_name": "John",
    "last_name": "Doe",
    "address1": "123 Main St",
    "city": "New York",
    "state": "NY",
    "zip_code": "10001",
    "country": "USA",
    "phone": "555-1234"
  },
  "payment_method": "credit_card",
  "notes": "Please deliver after 5 PM"
}
```

#### List User Orders
```http
GET /api/v1/orders?page=1&limit=10&status=pending
Authorization: Bearer <token>
```

#### Get Order
```http
GET /api/v1/orders/{id}
Authorization: Bearer <token>
```

#### Update Order
```http
PUT /api/v1/orders/{id}
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "status": "confirmed",
  "notes": "Updated delivery instructions"
}
```

#### Cancel Order
```http
DELETE /api/v1/orders/{id}
Authorization: Bearer <token>
```

### Weather Endpoints

#### Get Current Weather by City
```http
GET /api/v1/weather/current/city?city=London&country=GB&units=metric&lang=en
```

**Query Parameters:**
- `city` (required): City name
- `country` (optional): Country code (ISO 3166)
- `units` (optional): Temperature units (metric, imperial, kelvin)
- `lang` (optional): Language code for weather descriptions

**Response:**
```json
{
  "success": true,
  "message": "Weather data retrieved successfully",
  "data": {
    "location": {
      "name": "London",
      "country": "GB",
      "lat": 51.5074,
      "lon": -0.1278
    },
    "current": {
      "temperature": 15.5,
      "feels_like": 14.2,
      "humidity": 72,
      "pressure": 1013,
      "visibility": 10000,
      "uv_index": 3,
      "weather": {
        "main": "Clouds",
        "description": "scattered clouds",
        "icon": "03d"
      },
      "wind": {
        "speed": 3.6,
        "direction": 230
      }
    },
    "timestamp": "2023-12-01T12:00:00Z",
    "source": "OpenWeatherMap"
  }
}
```

#### Get Current Weather by Coordinates
```http
GET /api/v1/weather/current/coordinates?lat=51.5074&lon=-0.1278&units=metric
```

#### Get Weather Forecast by City
```http
GET /api/v1/weather/forecast/city?city=London&days=5&units=metric
```

#### Search Cities
```http
GET /api/v1/weather/cities/search?q=London&limit=10
```

**Response:**
```json
{
  "success": true,
  "message": "Cities search completed",
  "data": [
    {
      "name": "London",
      "country": "GB",
      "state": "England",
      "lat": 51.5074,
      "lon": -0.1278
    }
  ]
}
```

### Admin Endpoints

#### List All Users (Admin Only)
```http
GET /api/v1/admin/users?page=1&limit=10
Authorization: Bearer <admin-token>
```

#### Create User (Admin Only)
```http
POST /api/v1/admin/users
Authorization: Bearer <admin-token>
```

#### Get User by ID (Admin Only)
```http
GET /api/v1/admin/users/{id}
Authorization: Bearer <admin-token>
```

#### Update User (Admin Only)
```http
PUT /api/v1/admin/users/{id}
Authorization: Bearer <admin-token>
```

#### Delete User (Admin Only)
```http
DELETE /api/v1/admin/users/{id}
Authorization: Bearer <admin-token>
```

## Error Codes

| Code | Description |
|------|-------------|
| `VALIDATION_ERROR` | Request validation failed |
| `UNAUTHORIZED` | Authentication required |
| `FORBIDDEN` | Insufficient permissions |
| `NOT_FOUND` | Resource not found |
| `CONFLICT` | Resource already exists |
| `RATE_LIMIT_EXCEEDED` | Too many requests |
| `INTERNAL_ERROR` | Server error |
| `LOGIN_FAILED` | Invalid credentials |
| `TOKEN_EXPIRED` | JWT token expired |
| `INVALID_TOKEN` | Invalid JWT token |
| `WEATHER_API_ERROR` | OpenWeatherMap API error |

## Rate Limiting

The API implements rate limiting to prevent abuse:

- **General API**: 100 requests per minute
- **Authentication**: 10 requests per minute
- **Weather API**: 60 requests per minute

Rate limit headers are included in responses:
- `X-RateLimit-Limit`: Request limit
- `X-RateLimit-Remaining`: Remaining requests
- `X-RateLimit-Reset`: Reset time

## Status Codes

- `200 OK`: Successful GET, PUT requests
- `201 Created`: Successful POST requests
- `204 No Content`: Successful DELETE requests
- `400 Bad Request`: Invalid request data
- `401 Unauthorized`: Authentication required
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource conflict
- `429 Too Many Requests`: Rate limit exceeded
- `500 Internal Server Error`: Server error

## Testing the API

### Using cURL

```bash
# Register a new user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "role": "user"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'

# Get weather data
curl "http://localhost:8080/api/v1/weather/current/city?city=London&units=metric"

# Get products (with authentication)
curl -X GET http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Using Postman

1. Import the API endpoints into Postman
2. Set up environment variables for base URL and tokens
3. Use the authentication endpoints to get JWT tokens
4. Add the Bearer token to the Authorization header for protected endpoints

## SDK and Client Libraries

While no official SDKs are provided, the API follows standard REST conventions and can be easily integrated with any HTTP client library in various programming languages:

- **JavaScript**: axios, fetch
- **Python**: requests, httpx
- **Java**: OkHttp, Apache HttpClient
- **C#**: HttpClient
- **PHP**: Guzzle, cURL

## Webhooks (Future Enhancement)

Future versions may include webhook support for real-time notifications of order status changes, user registrations, and other events.

## Versioning

The API uses URL versioning (e.g., `/api/v1/`). Future versions will maintain backward compatibility where possible, with breaking changes introduced in new versions.
