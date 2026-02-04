# Features

## Core Features

**Authentication**
- JWT-based security
- Role-based access control
- Secure sessions

**Tenant Management**
- Multi-tenant support
- Custom settings
- Staff management

**Booking System**
- Real-time availability
- Conflict detection
- Booking history

**Queue Management**
- Real-time monitoring
- Token system
- Analytics

**Payment Processing**
- Secure payments
- Transaction history

**AI Features**
- Wait time prediction
- Smart slot recommendations

---

## API Endpoints

**Auth**
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/refresh`

**Tenants**
- `GET /api/v1/tenants`
- `POST /api/v1/tenants`
- `GET /api/v1/tenants/:id`

**AI**
- `POST /api/v1/predict-wait-time`
- `POST /api/v1/recommend-slot`

---

## Architecture

- API Gateway: Kong (port 8000)
- Microservices: Go-based
- Databases: PostgreSQL, MongoDB
- AI Service: Python/FastAPI
- Authentication: JWT

---

## Quick Start

```bash
docker-compose up -d
```

Access: `http://localhost:8000`
