# Deployment Guide

This guide provides step-by-step instructions for deploying the Golang Gin MongoDB REST API in various environments.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Local Development](#local-development)
3. [Docker Development](#docker-development)
4. [Production Deployment](#production-deployment)
5. [Cloud Deployment](#cloud-deployment)
6. [Monitoring and Maintenance](#monitoring-and-maintenance)
7. [Troubleshooting](#troubleshooting)

## Prerequisites

### System Requirements

- **CPU**: 2+ cores recommended
- **RAM**: 4GB minimum, 8GB recommended
- **Storage**: 20GB minimum free space
- **Network**: Internet connection for API dependencies

### Software Requirements

- **Go**: Version 1.21 or later
- **Docker**: Version 20.10 or later
- **Docker Compose**: Version 2.0 or later
- **Git**: For cloning the repository
- **Make**: For using the provided Makefile (optional)

## Local Development

### 1. Clone the Repository

```bash
git clone https://github.com/your-username/golang-gin-api.git
cd golang-gin-api
```

### 2. Install Go Dependencies

```bash
go mod download
go mod tidy
```

### 3. Configure Environment

```bash
cp .env.example .env
```

Edit the `.env` file with your configuration:

```env
# Server Configuration
PORT=8080
GIN_MODE=debug
HOST=localhost

# Database Configuration
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=golang_gin_api_dev
MONGODB_TIMEOUT=10

# JWT Configuration
JWT_SECRET=your-development-secret-key
JWT_EXPIRATION_HOURS=24
JWT_REFRESH_EXPIRATION_HOURS=168

# OpenWeatherMap API
OPENWEATHER_API_KEY=your-api-key-here
OPENWEATHER_BASE_URL=https://api.openweathermap.org/data/2.5

# Rate Limiting
RATE_LIMIT_REQUESTS_PER_MINUTE=100
RATE_LIMIT_BURST=10

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Origin,Content-Type,Accept,Authorization,X-Requested-With

# Security
BCRYPT_COST=10
API_KEY_LENGTH=32

# Logging
LOG_LEVEL=debug
LOG_FORMAT=text
```

### 4. Start MongoDB

If you have MongoDB installed locally:

```bash
mongod --dbpath /path/to/your/db
```

Or use Docker:

```bash
docker run -d --name mongodb -p 27017:27017 mongo:7.0
```

### 5. Run the Application

```bash
go run ./cmd/main.go
```

The API will be available at `http://localhost:8080`.

## Docker Development

### 1. Quick Start

```bash
make dev
```

This command will:
- Build the Docker image
- Start MongoDB container
- Start the API container
- Set up networking between containers

### 2. Manual Docker Setup

```bash
# Build the image
docker build -t golang-gin-api .

# Start with Docker Compose
docker-compose up -d
```

### 3. Access Services

- **API**: http://localhost:8080
- **MongoDB Express**: http://localhost:8081 (admin/admin123)
- **Health Check**: http://localhost:8080/health

### 4. View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f api
```

### 5. Stop Services

```bash
make dev-stop
# or
docker-compose down
```

## Production Deployment

### 1. Prepare Production Environment

Create production environment file:

```bash
cp .env.prod .env.prod.local
```

Update `.env.prod.local` with production values:

```env
# MongoDB Configuration
MONGO_ROOT_USERNAME=your_secure_username
MONGO_ROOT_PASSWORD=your_secure_password
MONGO_DATABASE=golang_gin_api_prod

# JWT Configuration (Use strong secrets!)
JWT_SECRET=your-super-secure-jwt-secret-key-at-least-32-characters-long
JWT_EXPIRATION_HOURS=24
JWT_REFRESH_EXPIRATION_HOURS=168

# OpenWeatherMap API
OPENWEATHER_API_KEY=your_production_api_key

# Rate Limiting (Stricter for production)
RATE_LIMIT_REQUESTS_PER_MINUTE=60
RATE_LIMIT_BURST=5

# CORS (Restrict to your domains)
CORS_ALLOWED_ORIGINS=https://yourdomain.com,https://www.yourdomain.com

# Redis Configuration
REDIS_PASSWORD=your_secure_redis_password

# Monitoring
GRAFANA_PASSWORD=your_secure_grafana_password

# Logging
LOG_LEVEL=warn
```

### 2. SSL Certificates

For HTTPS support, place your SSL certificates in the `docker/ssl/` directory:

```bash
mkdir -p docker/ssl
# Copy your certificates
cp /path/to/your/cert.pem docker/ssl/
cp /path/to/your/key.pem docker/ssl/
```

Or use Let's Encrypt:

```bash
# Install certbot
sudo apt-get install certbot

# Generate certificates
sudo certbot certonly --standalone -d yourdomain.com -d www.yourdomain.com

# Copy to project
sudo cp /etc/letsencrypt/live/yourdomain.com/fullchain.pem docker/ssl/cert.pem
sudo cp /etc/letsencrypt/live/yourdomain.com/privkey.pem docker/ssl/key.pem
```

### 3. Deploy Production Stack

```bash
# Build and start production services
make prod-build

# Or manually
docker-compose -f docker-compose.yml -f docker-compose.prod.yml --env-file .env.prod.local up -d --build
```

### 4. Verify Deployment

```bash
# Check service status
docker-compose -f docker-compose.yml -f docker-compose.prod.yml ps

# Check health
curl https://yourdomain.com/health

# View logs
make prod-logs
```

### 5. Set Up Monitoring (Optional)

```bash
# Start monitoring stack
docker-compose -f docker-compose.yml -f docker-compose.prod.yml --profile monitoring up -d
```

Access monitoring:
- **Prometheus**: http://yourdomain.com:9090
- **Grafana**: http://yourdomain.com:3000 (admin/your_password)

## Cloud Deployment

### AWS Deployment

#### Using EC2

1. **Launch EC2 Instance**
   - Choose Ubuntu 22.04 LTS
   - Instance type: t3.medium or larger
   - Configure security groups (ports 80, 443, 22)

2. **Install Dependencies**
   ```bash
   sudo apt update
   sudo apt install -y docker.io docker-compose-plugin git make
   sudo usermod -aG docker ubuntu
   ```

3. **Deploy Application**
   ```bash
   git clone https://github.com/your-username/golang-gin-api.git
   cd golang-gin-api
   cp .env.prod .env.prod.local
   # Edit .env.prod.local with your values
   make prod-build
   ```

#### Using ECS (Elastic Container Service)

1. **Build and Push Image**
   ```bash
   # Build image
   docker build -t golang-gin-api .
   
   # Tag for ECR
   docker tag golang-gin-api:latest 123456789012.dkr.ecr.us-east-1.amazonaws.com/golang-gin-api:latest
   
   # Push to ECR
   docker push 123456789012.dkr.ecr.us-east-1.amazonaws.com/golang-gin-api:latest
   ```

2. **Create ECS Task Definition**
   ```json
   {
     "family": "golang-gin-api",
     "networkMode": "awsvpc",
     "requiresCompatibilities": ["FARGATE"],
     "cpu": "512",
     "memory": "1024",
     "containerDefinitions": [
       {
         "name": "api",
         "image": "123456789012.dkr.ecr.us-east-1.amazonaws.com/golang-gin-api:latest",
         "portMappings": [
           {
             "containerPort": 8080,
             "protocol": "tcp"
           }
         ],
         "environment": [
           {
             "name": "MONGODB_URI",
             "value": "mongodb://your-atlas-uri"
           }
         ]
       }
     ]
   }
   ```

### Google Cloud Platform

#### Using Cloud Run

1. **Build and Deploy**
   ```bash
   # Build and push to Container Registry
   gcloud builds submit --tag gcr.io/your-project-id/golang-gin-api
   
   # Deploy to Cloud Run
   gcloud run deploy golang-gin-api \
     --image gcr.io/your-project-id/golang-gin-api \
     --platform managed \
     --region us-central1 \
     --allow-unauthenticated \
     --set-env-vars MONGODB_URI=your-mongodb-uri
   ```

### Digital Ocean

#### Using App Platform

1. **Create App Spec**
   ```yaml
   name: golang-gin-api
   services:
   - name: api
     source_dir: /
     github:
       repo: your-username/golang-gin-api
       branch: main
     run_command: ./main
     environment_slug: go
     instance_count: 1
     instance_size_slug: basic-xxs
     http_port: 8080
     envs:
     - key: MONGODB_URI
       value: your-mongodb-uri
   ```

## Monitoring and Maintenance

### Health Checks

Set up automated health checks:

```bash
# Simple health check script
#!/bin/bash
response=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/health)
if [ $response -eq 200 ]; then
    echo "API is healthy"
    exit 0
else
    echo "API is unhealthy (HTTP $response)"
    exit 1
fi
```

### Log Management

#### Centralized Logging

```bash
# Using ELK Stack
docker run -d --name elasticsearch -p 9200:9200 -e "discovery.type=single-node" elasticsearch:7.14.0
docker run -d --name kibana -p 5601:5601 --link elasticsearch:elasticsearch kibana:7.14.0
```

#### Log Rotation

```bash
# Configure logrotate
sudo tee /etc/logrotate.d/golang-gin-api << EOF
/var/log/golang-gin-api/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    create 644 root root
    postrotate
        docker-compose restart api
    endscript
}
EOF
```

### Database Backups

#### Automated MongoDB Backups

```bash
#!/bin/bash
# backup-mongodb.sh
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups/mongodb"
mkdir -p $BACKUP_DIR

docker exec mongodb mongodump \
  --uri="mongodb://admin:password@localhost:27017/golang_gin_api?authSource=admin" \
  --out=/backups/$DATE

# Compress backup
tar -czf $BACKUP_DIR/backup_$DATE.tar.gz -C /backups $DATE
rm -rf /backups/$DATE

# Keep only last 30 days
find $BACKUP_DIR -name "backup_*.tar.gz" -mtime +30 -delete
```

#### Cron Job for Backups

```bash
# Add to crontab
0 2 * * * /path/to/backup-mongodb.sh
```

### Performance Monitoring

#### Application Metrics

```bash
# Install monitoring tools
make monitor

# Access dashboards
# Prometheus: http://localhost:9090
# Grafana: http://localhost:3000
```

#### System Monitoring

```bash
# Install system monitoring
sudo apt install -y htop iotop nethogs

# Monitor resources
htop
docker stats
```

## Troubleshooting

### Common Issues

#### 1. Database Connection Issues

**Problem**: Cannot connect to MongoDB

**Solutions**:
```bash
# Check MongoDB status
docker-compose ps mongo

# Check MongoDB logs
docker-compose logs mongo

# Test connection
docker exec -it mongo mongosh -u admin -p password123
```

#### 2. Port Already in Use

**Problem**: Port 8080 is already in use

**Solutions**:
```bash
# Find process using port
sudo lsof -i :8080

# Kill process
sudo kill -9 <PID>

# Or change port in .env file
PORT=8081
```

#### 3. Memory Issues

**Problem**: Out of memory errors

**Solutions**:
```bash
# Check memory usage
free -h
docker stats

# Increase swap space
sudo fallocate -l 2G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
```

#### 4. SSL Certificate Issues

**Problem**: HTTPS not working

**Solutions**:
```bash
# Check certificate files
ls -la docker/ssl/

# Verify certificate
openssl x509 -in docker/ssl/cert.pem -text -noout

# Test SSL
curl -I https://yourdomain.com/health
```

### Debug Mode

Enable debug mode for troubleshooting:

```bash
# Set environment variables
export GIN_MODE=debug
export LOG_LEVEL=debug

# Restart application
make dev-stop
make dev
```

### Log Analysis

```bash
# View application logs
docker-compose logs -f api

# Search for errors
docker-compose logs api | grep ERROR

# Monitor real-time logs
tail -f logs/app.log
```

### Performance Issues

```bash
# Check resource usage
docker stats

# Profile the application
go tool pprof http://localhost:8080/debug/pprof/profile

# Check database performance
docker exec mongo mongostat
```

## Security Checklist

Before deploying to production:

- [ ] Change all default passwords
- [ ] Use strong JWT secrets
- [ ] Enable HTTPS with valid certificates
- [ ] Configure firewall rules
- [ ] Set up rate limiting
- [ ] Enable security headers
- [ ] Configure CORS properly
- [ ] Set up monitoring and alerting
- [ ] Regular security updates
- [ ] Database access restrictions
- [ ] API key rotation policy
- [ ] Backup and recovery procedures

## Maintenance Tasks

### Regular Maintenance

- **Daily**: Check application health and logs
- **Weekly**: Review performance metrics and resource usage
- **Monthly**: Update dependencies and security patches
- **Quarterly**: Review and rotate secrets and API keys

### Update Procedures

```bash
# Update application
git pull origin main
make prod-stop
make prod-build

# Update dependencies
go get -u ./...
go mod tidy

# Update Docker images
docker-compose pull
docker-compose up -d --build
```

This deployment guide provides comprehensive instructions for deploying the Golang Gin MongoDB REST API in various environments. Follow the appropriate section based on your deployment target and requirements.
