#!/bin/bash
# Build and run Docker containers for Catalog Service

set -e

echo "🚀 Building and starting Docker containers..."

# Build and start services
docker-compose up -d --build

echo "⏳ Waiting for services to be healthy..."
sleep 10

# Check service status
echo ""
echo "📊 Service Status:"
docker-compose ps

echo ""
echo "✅ Services started!"
echo ""
echo "📍 Service Endpoints:"
echo "  - Catalog Service: http://localhost:8083"
echo "  - Kong Gateway: http://localhost:8000"
echo "  - Kong Admin: http://localhost:8001"
echo "  - PostgreSQL: localhost:5433"
echo "  - pgAdmin: http://localhost:5051"
echo ""
echo "📝 View logs: docker-compose logs -f catalog-service"
echo "🛑 Stop services: docker-compose down"
