'''
# Golang Gin MongoDB REST API

This project is a comprehensive, production-ready RESTful API built with Golang, the Gin framework, and MongoDB. It serves as an educational tool to demonstrate best practices in backend development, including CRUD operations, authentication, security, Docker containerization, and third-party API integration.

## Features

*   **RESTful API:** A well-structured API with versioning (v1).
*   **CRUD Operations:** Full Create, Read, Update, and Delete functionality for multiple entities (Users, Products, Orders).
*   **MongoDB Integration:** Uses MongoDB as the database with `go-mongo-driver`.
*   **Authentication & Authorization:** Secure authentication using JWT (Access and Refresh tokens) and role-based access control (user and admin roles).
*   **API Security:** Implements various security best practices, including:
    *   Password hashing with `bcrypt`.
    *   API Key generation and management.
    *   Rate limiting.
    *   CORS middleware.
    *   Security headers (X-Frame-Options, X-Content-Type-Options, etc.).
*   **OpenWeatherMap Integration:** A dedicated endpoint to fetch weather data from the OpenWeatherMap API.
*   **Dockerized:** Fully containerized with Docker and Docker Compose for both development and production environments.
*   **Modular Architecture:** The code is organized into logical packages for better maintainability.
*   **Configuration Management:** Uses a `.env` file for easy configuration.
*   **Comprehensive Testing:** Includes unit and integration tests.
*   **Makefile:** A `Makefile` is provided for common development tasks.
*   **Documentation:** A detailed `README.md` file and API endpoint documentation.

## Tech Stack

*   **Backend:** Golang, Gin Web Framework
*   **Database:** MongoDB
*   **Containerization:** Docker, Docker Compose
*   **Testing:** Go's built-in testing package, `testify`
*   **Linting:** `golangci-lint`
*   **Security:** `gosec`

## Project Structure

```
/golang-gin-api
├── cmd
│   └── main.go             # Application entry point
├── internal
│   ├── auth                # Authentication logic
│   ├── config              # Configuration management
│   ├── database            # MongoDB connection and helpers
│   ├── handlers            # HTTP handlers for API endpoints
│   ├── middleware          # Gin middleware (auth, rate limiting, etc.)
│   ├── models              # Data models and structures
│   ├── services            # Business logic and database operations
│   └── utils               # Utility functions (JWT, password, etc.)
├── tests                   # Test files
├── docker                  # Docker-related files (mongo-init.js, nginx.conf)
├── .env.example            # Example environment file
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── docker-compose.prod.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## API Endpoints

All endpoints are prefixed with `/api/v1`.

### Authentication

*   `POST /auth/register`: Register a new user.
*   `POST /auth/login`: Log in and receive JWT tokens.
*   `POST /auth/refresh`: Refresh an expired access token.

### Users (Admin only)

*   `GET /admin/users`: List all users.
*   `POST /admin/users`: Create a new user.
*   `GET /admin/users/{id}`: Get a user by ID.
*   `PUT /admin/users/{id}`: Update a user.
*   `DELETE /admin/users/{id}`: Delete a user.

### Products

*   `GET /products`: List all products (authenticated users).
*   `POST /admin/products`: Create a new product (admin only).
*   `GET /products/{id}`: Get a product by ID (authenticated users).
*   `PUT /admin/products/{id}`: Update a product (admin only).
*   `DELETE /admin/products/{id}`: Delete a product (admin only).

### Orders

*   `GET /orders`: List orders for the authenticated user.
*   `POST /orders`: Create a new order.
*   `GET /orders/{id}`: Get an order by ID.
*   `PUT /orders/{id}`: Update an order.
*   `DELETE /orders/{id}`: Cancel an order.
*   `GET /admin/orders`: List all orders (admin only).

### Weather

*   `GET /weather/current/city?city=<city>`: Get current weather by city.
*   `GET /weather/current/coordinates?lat=<lat>&lon=<lon>`: Get current weather by coordinates.
*   `GET /weather/forecast/city?city=<city>`: Get weather forecast by city.
*   `GET /weather/forecast/coordinates?lat=<lat>&lon=<lon>`: Get weather forecast by coordinates.
*   `GET /weather/cities/search?q=<query>`: Search for cities.

## Getting Started

### Prerequisites

*   Go (version 1.21 or later)
*   Docker and Docker Compose
*   `make` (optional)

### Installation

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/your-username/golang-gin-api.git
    cd golang-gin-api
    ```

2.  **Create and configure the environment file:**

    ```bash
    cp .env.example .env
    ```

    Open the `.env` file and update the values, especially your `OPENWEATHER_API_KEY`.

3.  **Run the application:**

    You can run the application using either Go directly or Docker.

    **Using Go:**

    ```bash
    go run ./cmd/main.go
    ```

    **Using Docker (recommended):**

    ```bash
    make dev
    ```

    This will start the Go application and a MongoDB container.

    The API will be available at `http://localhost:8080`.

## Docker Deployment

This project is configured for both development and production Docker environments.

### Development

To start the development environment, run:

```bash
make dev
```

This command uses `docker-compose.yml` and `docker-compose.override.yml` to start the services.

### Production

For production, a separate `docker-compose.prod.yml` file is provided with production-ready configurations.

1.  **Create the production environment file:**

    ```bash
    cp .env.prod.example .env.prod
    ```

    Update the `.env.prod` file with your production secrets and configurations.

2.  **Build and start the production containers:**

    ```bash
    make prod-build
    ```

This will start the application in production mode with Nginx as a reverse proxy.

## Configuration

The application is configured using environment variables. The following variables are available:

| Variable                       | Description                                      |
| ------------------------------ | ------------------------------------------------ |
| `PORT`                         | The port for the API server to listen on.        |
| `GIN_MODE`                     | Gin framework mode (`debug` or `release`).       |
| `MONGODB_URI`                  | MongoDB connection URI.                          |
| `MONGODB_DATABASE`             | MongoDB database name.                           |
| `JWT_SECRET`                   | Secret key for signing JWT tokens.               |
| `JWT_EXPIRATION_HOURS`         | Expiration time for access tokens in hours.      |
| `JWT_REFRESH_EXPIRATION_HOURS` | Expiration time for refresh tokens in hours.     |
| `OPENWEATHER_API_KEY`          | Your API key for the OpenWeatherMap service.     |
| `RATE_LIMIT_REQUESTS_PER_MINUTE` | Maximum number of requests per minute.           |
| `CORS_ALLOWED_ORIGINS`         | Comma-separated list of allowed CORS origins.    |

## Testing

To run the tests, use the following command:

```bash
make test
```

This will run all unit and integration tests.

To view the test coverage, run:

```bash
make test-coverage
```

This will generate an HTML report named `coverage.html`.

## Security

This project implements several security best practices:

*   **Password Hashing:** Passwords are never stored in plaintext. They are hashed using the `bcrypt` algorithm.
*   **JWT Authentication:** Secure, stateless authentication is implemented using JSON Web Tokens (JWT).
*   **Role-Based Access Control (RBAC):** Endpoints are protected based on user roles (e.g., `admin` role required for user management).
*   **Rate Limiting:** Middleware is used to limit the number of requests a client can make in a given time frame, preventing abuse.
*   **CORS:** Cross-Origin Resource Sharing (CORS) is configured to control which domains can access the API.
*   **Security Headers:** The application includes important security headers like `X-Frame-Options`, `X-Content-Type-Options`, and `Content-Security-Policy` to protect against common web vulnerabilities.
*   **Input Validation:** All incoming data is validated to prevent injection attacks and ensure data integrity.

## Makefile Commands

A `Makefile` is provided with several useful commands:

*   `make dev`: Start the development environment.
*   `make prod`: Start the production environment.
*   `make test`: Run all tests.
*   `make lint`: Run the linter.
*   `make format`: Format the Go code.
*   `make clean`: Clean up build artifacts.
*   `make help`: Show all available commands.

## Contributing

Contributions are welcome! Please feel free to submit a pull request or open an issue.

## License

This project is licensed under the MIT License. See the `LICENSE` file for details.
'''
