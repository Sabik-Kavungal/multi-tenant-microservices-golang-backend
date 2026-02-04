"""
API endpoints for AI predictions.
"""
from fastapi import APIRouter, HTTPException, status
import logging

from app.schemas.prediction import (
    WaitTimePredictionRequest,
    WaitTimePredictionResponse,
    SlotRecommendationRequest,
    SlotRecommendationResponse
)
from app.ml.predict import predict_wait_time, recommend_slot
from app.db import mongo

logger = logging.getLogger(__name__)

router = APIRouter()


@router.post("/predict-wait-time", response_model=WaitTimePredictionResponse)
async def predict_wait_time_endpoint(request: WaitTimePredictionRequest):
    """
    Predict wait time for a service booking.
    
    Args:
        request: Wait time prediction request with service details
    
    Returns:
        Predicted wait time in minutes
    """
    try:
        logger.info(f"Predicting wait time for service: {request.service_type}")
        
        # Get prediction from ML model
        predicted_minutes = await predict_wait_time(
            service_type=request.service_type,
            time_of_day=request.time_of_day,
            day_of_week=request.day_of_week,
            current_queue_length=request.current_queue_length,
            historical_data=request.historical_data
        )
        
        # Save prediction to MongoDB for future training
        try:
            await mongo.save_prediction({
                "service_type": request.service_type,
                "time_of_day": request.time_of_day,
                "day_of_week": request.day_of_week,
                "current_queue_length": request.current_queue_length,
                "predicted_wait_time": predicted_minutes,
                "prediction_type": "wait_time"
            })
        except Exception as e:
            logger.warning(f"Failed to save prediction to MongoDB: {str(e)}")
            # Don't fail the request if saving fails
        
        return WaitTimePredictionResponse(
            predicted_wait_time_minutes=predicted_minutes,
            service_type=request.service_type,
            confidence="high"  # TODO: Implement confidence scoring
        )
    
    except Exception as e:
        logger.error(f"Error predicting wait time: {str(e)}", exc_info=True)
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=f"Failed to predict wait time: {str(e)}"
        )


@router.post("/recommend-slot", response_model=SlotRecommendationResponse)
async def recommend_slot_endpoint(request: SlotRecommendationRequest):
    """
    Recommend the best time slot for a booking.
    
    Args:
        request: Slot recommendation request with preferences
    
    Returns:
        Recommended time slot with predicted wait time
    """
    try:
        logger.info(f"Recommending slot for service: {request.service_type}")
        
        # Get recommendation from ML model
        recommendation = await recommend_slot(
            service_type=request.service_type,
            preferred_date=request.preferred_date,
            preferred_time_range=request.preferred_time_range,
            duration_minutes=request.duration_minutes,
            flexibility_hours=request.flexibility_hours
        )
        
        # Save recommendation to MongoDB
        try:
            await mongo.save_prediction({
                "service_type": request.service_type,
                "recommended_slot": recommendation["recommended_time"],
                "predicted_wait_time": recommendation["predicted_wait_time"],
                "prediction_type": "slot_recommendation"
            })
        except Exception as e:
            logger.warning(f"Failed to save recommendation to MongoDB: {str(e)}")
        
        return SlotRecommendationResponse(
            recommended_time=recommendation["recommended_time"],
            predicted_wait_time_minutes=recommendation["predicted_wait_time"],
            service_type=request.service_type,
            confidence="high"  # TODO: Implement confidence scoring
        )
    
    except Exception as e:
        logger.error(f"Error recommending slot: {str(e)}", exc_info=True)
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=f"Failed to recommend slot: {str(e)}"
        )
