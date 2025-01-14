# Halted

## 🔄 Project Status

**Current completion: ~50%**

✅ Completed:
- Basic authentication
- Product management
- Regional integration
- File upload structure

🚧 In Progress:
- Store management
- Transaction 

# Evermos E-commerce API

Developed scalable e-commerce backend service for Evermos using Go & MySQL. Implemented secure JWT authentication, RESTful APIs with advanced filtering, regional API integration, and file upload system. Applied clean architecture patterns for scalability.

## Features

### Core Services
- **Authentication**
  - User registration with automatic store creation
  - JWT-based authentication
  - Profile management
  
- **Product Management**
  - Product CRUD operations
  - Advanced filtering and pagination
  - Category-based organization
  - Price range filtering

- **Location Services**
  - Integration with Indonesian Regional API
  - Province and city data management
  - Address validation

- **File Management**
  - Product image upload
  - User avatar management

## Tech Stack

- **Backend:** Go 1.19+
- **Database:** MySQL
- **Authentication:** JWT
- **API Documentation:** Swagger/OpenAPI
- **Development Tools:** Git, Make

## Prerequisites

- Go 1.19 or higher
- MySQL 8.0+
- Make

## 📝 API Documentation

API documentation is available at `/swagger/index.html` when running the server.

Key endpoints:
- `POST /auth/register` - User registration
- `POST /auth/login` - User authentication
- `GET /products` - List products with filtering
- `POST /products` - Create new product
- `GET /regions` - Get regional data
