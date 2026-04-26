# goAuth - Authentication & Authorization API

Project latihan (learning project) untuk memahami implementasi **REST API** dengan fitur:

- **Access Token & Refresh Token**
- **Role-Based Access Control (RBAC)**
- **Permission-Based Access Control (PBAC)**

---

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| **Language** | Go 1.25+ |
| **Framework** | Gin (HTTP Router) |
| **Database** | PostgreSQL |
| **ORM** | GORM |
| **Authentication** | JWT (golang-jwt) |
| **Caching** | In-memory (Permission Cache) |

---

## 📁 Project Structure

```
goAuth/
├── cmd/
│   └── main.go                 # Entry point
├── internal/
│   ├── bootstrap/
│   │   └── container.go        # Dependency Injection Container
│   ├── config/
│   │   └── config.go           # Environment configuration
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/        # HTTP Handlers
│   │       └── middleware/     # Auth Middleware
│   ├── domain/
│   │   ├── dto/                # Data Transfer Objects
│   │   ├── model/              # Database Models
│   │   ├── repository/         # Repository Pattern
│   │   └── service/            # Business Logic
│   ├── infrastructure/
│   │   ├── cache/              # Permission Cache
│   │   ├── database/           # DB Connection & Migration
│   │   └── security/           # JWT, Password, Token
│   └── routes/                 # Route Definitions
└── pkg/
    └── response/               # Response Helpers
```

---

## 🔐 Authentication Flow

### Login
```
POST /auth/login
Body: { "username": "admin", "password": "password123" }

Response:
{
  "access_token": "eyJhbG...",
  "refresh_token": "eyJhbG...",
  "expires_in": 900
}
```

### Refresh Token
```
POST /auth/refresh
Header: Authorization: Bearer <refresh_token>

Response:
{
  "access_token": "eyJhbG...",
  "refresh_token": "eyJhbG...",
  "expires_in": 900
}
```

### Access Token Usage
```
GET /api/products
Header: Authorization: Bearer <access_token>
```

---

## 👥 RBAC (Role-Based Access Control)

### Model Structure
- **User** memiliki banyak **Role**
- **Role** memiliki **Level** (hierarki)
- **Role** memiliki banyak **Permission**

### Default Roles
| Role | Level | Description |
|------|-------|-------------|
| Super Admin | 100 | Full access |
| Admin | 90 | Manage all resources |
| Manager | 80 | Manage specific resources |
| User | 10 | Basic access |
| Guest | 1 | Read-only access |

---

## 🔑 PBAC (Permission-Based Access Control)

### Model Structure
- **User** dapat memiliki **Permission** langsung
- **Role** memiliki banyak **Permission**
- Permission di-cache untuk performa (refresh every 5 menit)

### Permission Format
```
module:action
```

Examples:
- `user:read`, `user:create`, `user:update`, `user:delete`
- `product:read`, `product:create`
- `order:read`, `order:update`

---

## 📝 API Endpoints

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/register` | Register new user |
| POST | `/auth/login` | Login (get tokens) |
| POST | `/auth/refresh` | Refresh access token |

### Users
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/users` | List all users |
| GET | `/api/users/:id` | Get user by ID |
| POST | `/api/users` | Create user |
| PUT | `/api/users/:id` | Update user |
| DELETE | `/api/users/:id` | Delete user |

### Products
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/products` | List products |
| GET | `/api/products/:id` | Get product |
| POST | `/api/products` | Create product |
| PUT | `/api/products/:id` | Update product |
| DELETE | `/api/products/:id` | Delete product |

### Categories
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/categories` | List categories |
| POST | `/api/categories` | Create category |
| PUT | `/api/categories/:id` | Update category |
| DELETE | `/api/categories/:id` | Delete category |

### Orders
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/orders` | List orders |
| POST | `/api/orders` | Create order |
| PUT | `/api/orders/:id` | Update order |
| DELETE | `/api/orders/:id` | Delete order |

### Roles
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/roles` | List roles |
| POST | `/api/roles` | Create role |
| PUT | `/api/roles/:id` | Update role |
| DELETE | `/api/roles/:id` | Delete role |

### Permissions
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/permissions` | List permissions |
| POST | `/api/permissions` | Create permission |
| PUT | `/api/permissions/:id` | Update permission |
| DELETE | `/api/permissions/:id` | Delete permission |

---

## ⚙️ Configuration

Buat file `.env` di root directory:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=goauth

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRY=15m
REFRESH_TOKEN_EXPIRY=7d

# Server
PORT=8080
```

---

## 🚀 Running the Project

### 1. Install Dependencies
```bash
go mod tidy
```

### 2. Setup Database
Pastikan PostgreSQL running dan buat database:
```sql
CREATE DATABASE goauth;
```

### 3. Run
```bash
go run cmd/main.go
```

Server akan running di `http://localhost:8080`

---

## 📌 Key Features Explained

### 1. Access Token & Refresh Token
- **Access Token**: 15 menit, digunakan untuk authorize request
- **Refresh Token**: 7 hari, digunakan untuk mendapatkan access token baru
- Token disimpan di response JSON saat login

### 2. Permission Caching
- Permission di-load ke cache saat server start
- Cache di-refresh setiap 5 menit
- Menggunakan in-memory map untuk performa

### 3. Middleware Chain
```
Request → Authenticate Middleware → Permission Middleware → Handler
```

### 4. Many-to-Many Relationships
- User ↔ Role (many2many)
- Role ↔ Permission (many2many)
- User ↔ Permission (many2many)

---

## 📚 Learning Objectives

Setelah memahami project ini, Anda akan mengerti:

1. ✅ Implementasi JWT (access + refresh token)
2. ✅ Role-Based Access Control dengan GORM
3. ✅ Permission-Based Access Control
4. ✅ Middleware pattern di Gin
5. ✅ Repository Pattern
6. ✅ Dependency Injection Container
7. ✅ Caching strategy untuk permissions

---

## 📄 License

MIT License - Untuk keperluan pembelajaran.