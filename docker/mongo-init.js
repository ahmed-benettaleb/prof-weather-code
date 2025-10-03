// MongoDB initialization script
// This script runs when the MongoDB container starts for the first time

// Switch to the application database
db = db.getSiblingDB('golang_gin_api');

// Create application user with read/write permissions
db.createUser({
  user: 'app_user',
  pwd: 'app_password_123',
  roles: [
    {
      role: 'readWrite',
      db: 'golang_gin_api'
    }
  ]
});

// Create collections with validation schemas
db.createCollection('users', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['username', 'email', 'password_hash', 'role', 'created_at'],
      properties: {
        username: {
          bsonType: 'string',
          minLength: 3,
          maxLength: 50,
          description: 'Username must be a string between 3-50 characters'
        },
        email: {
          bsonType: 'string',
          pattern: '^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$',
          description: 'Email must be a valid email address'
        },
        password_hash: {
          bsonType: 'string',
          description: 'Password hash is required'
        },
        role: {
          bsonType: 'string',
          enum: ['user', 'admin'],
          description: 'Role must be either user or admin'
        },
        first_name: {
          bsonType: 'string',
          maxLength: 50
        },
        last_name: {
          bsonType: 'string',
          maxLength: 50
        },
        api_key: {
          bsonType: 'string'
        },
        is_active: {
          bsonType: 'bool'
        },
        created_at: {
          bsonType: 'date'
        },
        updated_at: {
          bsonType: 'date'
        }
      }
    }
  }
});

db.createCollection('products', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['name', 'price', 'category', 'sku', 'created_by', 'created_at'],
      properties: {
        name: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 200,
          description: 'Product name is required'
        },
        description: {
          bsonType: 'string',
          maxLength: 2000
        },
        price: {
          bsonType: 'double',
          minimum: 0,
          description: 'Price must be a positive number'
        },
        category: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 100
        },
        brand: {
          bsonType: 'string',
          maxLength: 100
        },
        sku: {
          bsonType: 'string',
          minLength: 1,
          maxLength: 100,
          description: 'SKU is required and must be unique'
        },
        stock: {
          bsonType: 'int',
          minimum: 0
        },
        tags: {
          bsonType: 'array',
          items: {
            bsonType: 'string'
          }
        },
        images: {
          bsonType: 'array',
          items: {
            bsonType: 'string'
          }
        },
        is_active: {
          bsonType: 'bool'
        },
        created_by: {
          bsonType: 'objectId'
        },
        created_at: {
          bsonType: 'date'
        },
        updated_at: {
          bsonType: 'date'
        }
      }
    }
  }
});

db.createCollection('orders', {
  validator: {
    $jsonSchema: {
      bsonType: 'object',
      required: ['order_number', 'user_id', 'items', 'total', 'status', 'created_at'],
      properties: {
        order_number: {
          bsonType: 'string',
          minLength: 1,
          description: 'Order number is required'
        },
        user_id: {
          bsonType: 'objectId',
          description: 'User ID is required'
        },
        items: {
          bsonType: 'array',
          minItems: 1,
          items: {
            bsonType: 'object',
            required: ['product_id', 'quantity', 'price'],
            properties: {
              product_id: {
                bsonType: 'objectId'
              },
              product_name: {
                bsonType: 'string'
              },
              quantity: {
                bsonType: 'int',
                minimum: 1
              },
              price: {
                bsonType: 'double',
                minimum: 0
              },
              subtotal: {
                bsonType: 'double',
                minimum: 0
              }
            }
          }
        },
        subtotal: {
          bsonType: 'double',
          minimum: 0
        },
        tax: {
          bsonType: 'double',
          minimum: 0
        },
        shipping: {
          bsonType: 'double',
          minimum: 0
        },
        total: {
          bsonType: 'double',
          minimum: 0
        },
        status: {
          bsonType: 'string',
          enum: ['pending', 'confirmed', 'processing', 'shipped', 'delivered', 'cancelled'],
          description: 'Status must be a valid order status'
        },
        payment_method: {
          bsonType: 'string'
        },
        shipping_address: {
          bsonType: 'object',
          properties: {
            first_name: { bsonType: 'string' },
            last_name: { bsonType: 'string' },
            address1: { bsonType: 'string' },
            address2: { bsonType: 'string' },
            city: { bsonType: 'string' },
            state: { bsonType: 'string' },
            zip_code: { bsonType: 'string' },
            country: { bsonType: 'string' },
            phone: { bsonType: 'string' }
          }
        },
        notes: {
          bsonType: 'string',
          maxLength: 1000
        },
        created_at: {
          bsonType: 'date'
        },
        updated_at: {
          bsonType: 'date'
        }
      }
    }
  }
});

// Create indexes for better performance
db.users.createIndex({ 'username': 1 }, { unique: true });
db.users.createIndex({ 'email': 1 }, { unique: true });
db.users.createIndex({ 'api_key': 1 }, { unique: true, sparse: true });
db.users.createIndex({ 'created_at': 1 });

db.products.createIndex({ 'sku': 1 }, { unique: true });
db.products.createIndex({ 'name': 'text', 'description': 'text' });
db.products.createIndex({ 'category': 1 });
db.products.createIndex({ 'brand': 1 });
db.products.createIndex({ 'price': 1 });
db.products.createIndex({ 'created_at': 1 });
db.products.createIndex({ 'is_active': 1 });

db.orders.createIndex({ 'order_number': 1 }, { unique: true });
db.orders.createIndex({ 'user_id': 1 });
db.orders.createIndex({ 'status': 1 });
db.orders.createIndex({ 'created_at': 1 });
db.orders.createIndex({ 'user_id': 1, 'created_at': -1 });

// Insert sample data for testing
print('Creating sample admin user...');
db.users.insertOne({
  username: 'admin',
  email: 'admin@example.com',
  password_hash: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RK.s5uIoO', // password: admin123
  first_name: 'Admin',
  last_name: 'User',
  role: 'admin',
  is_active: true,
  api_key: 'admin-api-key-for-testing-purposes-only',
  created_at: new Date(),
  updated_at: new Date()
});

print('Creating sample regular user...');
db.users.insertOne({
  username: 'testuser',
  email: 'test@example.com',
  password_hash: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RK.s5uIoO', // password: admin123
  first_name: 'Test',
  last_name: 'User',
  role: 'user',
  is_active: true,
  api_key: 'test-user-api-key-for-testing-only',
  created_at: new Date(),
  updated_at: new Date()
});

print('Creating sample products...');
const adminUserId = db.users.findOne({ username: 'admin' })._id;

db.products.insertMany([
  {
    name: 'iPhone 15 Pro',
    description: 'Latest iPhone with advanced camera system and A17 Pro chip',
    price: 999.99,
    category: 'Electronics',
    brand: 'Apple',
    sku: 'IPHONE-15-PRO-128GB',
    stock: 50,
    tags: ['smartphone', 'apple', 'electronics', 'mobile'],
    images: ['iphone15pro-1.jpg', 'iphone15pro-2.jpg'],
    is_active: true,
    created_by: adminUserId,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    name: 'MacBook Air M2',
    description: 'Lightweight laptop with M2 chip and all-day battery life',
    price: 1199.99,
    category: 'Computers',
    brand: 'Apple',
    sku: 'MACBOOK-AIR-M2-256GB',
    stock: 25,
    tags: ['laptop', 'apple', 'computers', 'portable'],
    images: ['macbook-air-m2-1.jpg', 'macbook-air-m2-2.jpg'],
    is_active: true,
    created_by: adminUserId,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    name: 'Samsung Galaxy S24',
    description: 'Flagship Android smartphone with AI features',
    price: 799.99,
    category: 'Electronics',
    brand: 'Samsung',
    sku: 'GALAXY-S24-128GB',
    stock: 75,
    tags: ['smartphone', 'samsung', 'android', 'electronics'],
    images: ['galaxy-s24-1.jpg', 'galaxy-s24-2.jpg'],
    is_active: true,
    created_by: adminUserId,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    name: 'Sony WH-1000XM5',
    description: 'Premium noise-canceling wireless headphones',
    price: 399.99,
    category: 'Audio',
    brand: 'Sony',
    sku: 'SONY-WH1000XM5-BLACK',
    stock: 100,
    tags: ['headphones', 'sony', 'wireless', 'noise-canceling'],
    images: ['sony-wh1000xm5-1.jpg', 'sony-wh1000xm5-2.jpg'],
    is_active: true,
    created_by: adminUserId,
    created_at: new Date(),
    updated_at: new Date()
  },
  {
    name: 'Dell XPS 13',
    description: 'Ultra-portable laptop with InfinityEdge display',
    price: 1099.99,
    category: 'Computers',
    brand: 'Dell',
    sku: 'DELL-XPS13-512GB',
    stock: 30,
    tags: ['laptop', 'dell', 'ultrabook', 'portable'],
    images: ['dell-xps13-1.jpg', 'dell-xps13-2.jpg'],
    is_active: true,
    created_by: adminUserId,
    created_at: new Date(),
    updated_at: new Date()
  }
]);

print('MongoDB initialization completed successfully!');
print('Sample users created:');
print('  - Admin: admin@example.com / admin123');
print('  - Test User: test@example.com / admin123');
print('Sample products created: 5 products');
print('Database setup complete!');
