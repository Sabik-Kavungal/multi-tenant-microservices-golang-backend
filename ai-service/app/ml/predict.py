"""
ML prediction module for wait time and slot recommendations.
"""
import logging
from typing import Optional, Dict, List
from datetime import datetime, timedelta
import numpy as np

from app.ml.train import load_model
from app.db import mongo

logger = logging.getLogger(__name__)

# Service type encoding (can be expanded)
SERVICE_TYPE_ENCODING = {
    "consultation": 0,
    "checkup": 1,
    "procedure": 2,
    "followup": 3,
    "emergency": 4
}


def encode_service_type(service_type: str) -> int:
    """Encode service type to integer."""
    return SERVICE_TYPE_ENCODING.get(service_type.lower(), 0)


async def predict_wait_time(
    service_type: str,
    time_of_day: int,
    day_of_week: int,
    current_queue_length: int,
    historical_data: Optional[Dict] = None
) -> float:
    """
    Predict wait time in minutes.
    
    Args:
        service_type: Type of service
        time_of_day: Hour of day (0-23)
        day_of_week: Day of week (0-6)
        current_queue_length: Current queue length
        historical_data: Optional historical context
    
    Returns:
        Predicted wait time in minutes
    """
    try:
        # Load model
        model = load_model()
        
        # Prepare features
        now = datetime.now()
        features = np.array([[
            encode_service_type(service_type),
            time_of_day,
            day_of_week,
            current_queue_length,
            now.month,
            1 if day_of_week >= 5 else 0  # is_weekend
        ]])
        
        # Get prediction
        prediction = model.predict(features)[0]
        
        # Try to get historical average and blend
        historical_avg = await mongo.get_historical_average(
            service_type, time_of_day, day_of_week
        )
        
        if historical_avg:
            # Blend model prediction with historical average (70% model, 30% historical)
            prediction = 0.7 * prediction + 0.3 * historical_avg
        
        # Ensure non-negative
        prediction = max(0.0, prediction)
        
        logger.info(
            f"Predicted wait time: {prediction:.2f} minutes "
            f"for {service_type} at {time_of_day}:00 on day {day_of_week}"
        )
        
        return round(prediction, 2)
    
    except Exception as e:
        logger.error(f"Error in predict_wait_time: {str(e)}", exc_info=True)
        # Fallback: simple heuristic
        base_wait = current_queue_length * 15
        time_factor = 1.5 if 9 <= time_of_day <= 17 else 1.0
        return round(base_wait * time_factor, 2)


async def recommend_slot(
    service_type: str,
    preferred_date: str,
    preferred_time_range: Optional[List[int]] = None,
    duration_minutes: int = 30,
    flexibility_hours: int = 2
) -> Dict:
    """
    Recommend the best time slot for a booking.
    
    Args:
        service_type: Type of service
        preferred_date: Preferred date (YYYY-MM-DD)
        preferred_time_range: Optional [start_hour, end_hour]
        duration_minutes: Required duration
        flexibility_hours: Flexibility in hours
    
    Returns:
        Dictionary with recommended_time and predicted_wait_time
    """
    try:
        # Parse preferred date
        preferred_dt = datetime.strptime(preferred_date, "%Y-%m-%d")
        
        # Determine time range to check
        if preferred_time_range and len(preferred_time_range) >= 2:
            start_hour, end_hour = preferred_time_range[0], preferred_time_range[1]
        else:
            # Default: 9 AM to 5 PM
            start_hour, end_hour = 9, 17
        
        # Expand range based on flexibility
        check_start = max(0, start_hour - flexibility_hours)
        check_end = min(23, end_hour + flexibility_hours)
        
        day_of_week = preferred_dt.weekday()
        
        # Evaluate multiple time slots
        best_slot = None
        best_wait_time = float('inf')
        
        for hour in range(check_start, check_end + 1):
            # Skip if outside preferred range (unless no flexibility)
            if preferred_time_range and flexibility_hours == 0:
                if hour < start_hour or hour >= end_hour:
                    continue
            
            # Predict wait time for this slot
            predicted_wait = await predict_wait_time(
                service_type=service_type,
                time_of_day=hour,
                day_of_week=day_of_week,
                current_queue_length=0  # Assume fresh queue for future slot
            )
            
            # Prefer slots with lower wait time
            if predicted_wait < best_wait_time:
                best_wait_time = predicted_wait
                best_slot = preferred_dt.replace(hour=hour, minute=0, second=0, microsecond=0)
        
        # If no slot found, use preferred time
        if best_slot is None:
            best_slot = preferred_dt.replace(hour=start_hour, minute=0, second=0, microsecond=0)
            best_wait_time = await predict_wait_time(
                service_type=service_type,
                time_of_day=start_hour,
                day_of_week=day_of_week,
                current_queue_length=0
            )
        
        logger.info(
            f"Recommended slot: {best_slot.isoformat()} "
            f"with predicted wait time: {best_wait_time:.2f} minutes"
        )
        
        return {
            "recommended_time": best_slot.isoformat(),
            "predicted_wait_time": round(best_wait_time, 2)
        }
    
    except Exception as e:
        logger.error(f"Error in recommend_slot: {str(e)}", exc_info=True)
        # Fallback: use preferred time
        try:
            preferred_dt = datetime.strptime(preferred_date, "%Y-%m-%d")
            preferred_hour = preferred_time_range[0] if preferred_time_range and len(preferred_time_range) > 0 else 10
            fallback_time = preferred_dt.replace(hour=preferred_hour, minute=0)
            
            return {
                "recommended_time": fallback_time.isoformat(),
                "predicted_wait_time": 15.0  # Default fallback
            }
        except Exception as fallback_error:
            logger.error(f"Fallback error in recommend_slot: {str(fallback_error)}")
            # Ultimate fallback
            fallback_time = datetime.now() + timedelta(days=1)
            return {
                "recommended_time": fallback_time.isoformat(),
                "predicted_wait_time": 15.0
            }
