"""
MongoDB connection and operations for AI service.
"""
from motor.motor_asyncio import AsyncIOMotorClient
from typing import Optional
from datetime import datetime
import os
import logging
import asyncio

logger = logging.getLogger(__name__)

# Global MongoDB client
_client: Optional[AsyncIOMotorClient] = None
_database = None


async def init_mongo():
    """Initialize MongoDB connection."""
    global _client, _database
    
    mongo_url = os.getenv("MONGODB_URL", "mongodb://admin:admin@localhost:27017/?authSource=admin")
    
    try:
        _client = AsyncIOMotorClient(mongo_url)
        # Test connection
        await _client.admin.command('ping')
        
        # Get database name from URL or use default
        db_name = os.getenv("MONGODB_DB", "ai_service")
        _database = _client[db_name]
        
        logger.info(f"MongoDB connected successfully. Database: {db_name}")
        
        # Create indexes if needed
        await create_indexes()
        
    except Exception as e:
        logger.error(f"Failed to connect to MongoDB: {str(e)}")
        raise


async def close_mongo():
    """Close MongoDB connection."""
    global _client
    if _client:
        _client.close()
        await asyncio.sleep(0.1)  # Give time for cleanup
        logger.info("MongoDB connection closed")


def get_database():
    """Get the database instance."""
    if _database is None:
        raise RuntimeError("MongoDB not initialized. Call init_mongo() first.")
    return _database


async def create_indexes():
    """Create necessary indexes for collections."""
    try:
        db = get_database()
        
        # Indexes for predictions collection (if you store predictions)
        # await db.predictions.create_index([("timestamp", -1)])
        # await db.predictions.create_index([("service_type", 1), ("timestamp", -1)])
        
        logger.info("MongoDB indexes created")
    except Exception as e:
        logger.warning(f"Error creating indexes: {str(e)}")


async def save_prediction(prediction_data: dict):
    """
    Save a prediction to MongoDB for historical analysis.
    
    Args:
        prediction_data: Dictionary containing prediction details
    """
    try:
        db = get_database()
        collection = db.predictions
        
        prediction_data["created_at"] = datetime.utcnow()
        result = await collection.insert_one(prediction_data)
        
        logger.debug(f"Prediction saved with ID: {result.inserted_id}")
        return result.inserted_id
    except Exception as e:
        logger.error(f"Error saving prediction: {str(e)}")
        # Don't raise - prediction saving is not critical for the API response


async def get_historical_average(service_type: str, time_of_day: int, day_of_week: int) -> Optional[float]:
    """
    Get historical average wait time from MongoDB.
    
    Args:
        service_type: Type of service
        time_of_day: Hour of day (0-23)
        day_of_week: Day of week (0-6)
    
    Returns:
        Historical average wait time or None if not available
    """
    try:
        db = get_database()
        collection = db.predictions
        
        # Query recent predictions with similar conditions
        # This is a simplified query - in production, use more sophisticated aggregation
        pipeline = [
            {
                "$match": {
                    "service_type": service_type,
                    "time_of_day": time_of_day,
                    "day_of_week": day_of_week
                }
            },
            {
                "$group": {
                    "_id": None,
                    "avg_wait_time": {"$avg": "$predicted_wait_time"}
                }
            }
        ]
        
        result = await collection.aggregate(pipeline).to_list(length=1)
        
        if result and len(result) > 0:
            return float(result[0].get("avg_wait_time", 0))
        
        return None
    except Exception as e:
        logger.warning(f"Error getting historical average: {str(e)}")
        return None
