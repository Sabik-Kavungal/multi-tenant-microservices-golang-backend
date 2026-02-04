"""
AI Service - Main application entry point.
"""
from fastapi import FastAPI, Response
from fastapi.middleware.cors import CORSMiddleware
import logging
import os
import json
import uvicorn
from contextlib import asynccontextmanager

from app.api import predict
from app.db import mongo

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(name)s - %(levelname)s - %(message)s"
)
logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Application lifespan events."""
    # Startup
    logger.info("Starting AI Service...")
    try:
        await mongo.init_mongo()
        logger.info("AI Service started successfully")
    except Exception as e:
        logger.error(f"Failed to initialize AI Service: {str(e)}")
        raise
    
    yield
    
    # Shutdown
    logger.info("Shutting down AI Service...")
    await mongo.close_mongo()
    logger.info("AI Service shut down")


# Create FastAPI app
app = FastAPI(
    title="AI Service",
    description="AI/ML service for wait time prediction and slot recommendations",
    version="1.0.0",
    lifespan=lifespan
)

# CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # Configure appropriately for production
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Include routers
app.include_router(predict.router, prefix="/api/v1", tags=["AI"])


@app.get("/")
async def root():
    """Root endpoint."""
    return {
        "service": "ai-service",
        "status": "running",
        "version": "1.0.0"
    }


@app.get("/api/v1/health")
async def health_check():
    """Health check endpoint."""
    try:
        # Check MongoDB connection
        db = mongo.get_database()
        await db.command("ping")
        
        return {
            "status": "healthy",
            "service": "ai-service",
            "database": "connected"
        }
    except Exception as e:
        logger.error(f"Health check failed: {str(e)}")
        return Response(
            content=json.dumps({
                "status": "unhealthy",
                "service": "ai-service",
                "database": "disconnected",
                "error": str(e)
            }),
            status_code=503,
            media_type="application/json"
        )


if __name__ == "__main__":
    port = int(os.getenv("PORT", "8087"))
    uvicorn.run(
        "app.main:app",
        host="0.0.0.0",
        port=port,
        reload=os.getenv("ENVIRONMENT", "development") == "development"
    )
