"""
Pydantic schemas for prediction requests and responses.
"""
from pydantic import BaseModel, Field
from typing import Optional, List, Dict
from datetime import datetime


class WaitTimePredictionRequest(BaseModel):
    """Request schema for wait time prediction."""
    service_type: str = Field(..., description="Type of service (e.g., 'consultation', 'checkup')")
    time_of_day: int = Field(..., ge=0, le=23, description="Hour of day (0-23)")
    day_of_week: int = Field(..., ge=0, le=6, description="Day of week (0=Monday, 6=Sunday)")
    current_queue_length: int = Field(..., ge=0, description="Current number of people in queue")
    historical_data: Optional[Dict] = Field(None, description="Optional historical data for context")


class WaitTimePredictionResponse(BaseModel):
    """Response schema for wait time prediction."""
    predicted_wait_time_minutes: float = Field(..., description="Predicted wait time in minutes")
    service_type: str = Field(..., description="Type of service")
    confidence: str = Field(..., description="Confidence level: low, medium, high")


class SlotRecommendationRequest(BaseModel):
    """Request schema for slot recommendation."""
    service_type: str = Field(..., description="Type of service")
    preferred_date: str = Field(..., description="Preferred date (YYYY-MM-DD)")
    preferred_time_range: Optional[List[int]] = Field(
        None,
        description="Preferred time range [start_hour, end_hour] (0-23)"
    )
    duration_minutes: int = Field(..., ge=1, description="Required duration in minutes")
    flexibility_hours: int = Field(2, ge=0, le=24, description="Flexibility in hours from preferred time")


class SlotRecommendationResponse(BaseModel):
    """Response schema for slot recommendation."""
    recommended_time: str = Field(..., description="Recommended time slot (ISO format)")
    predicted_wait_time_minutes: float = Field(..., description="Predicted wait time in minutes")
    service_type: str = Field(..., description="Type of service")
    confidence: str = Field(..., description="Confidence level: low, medium, high")
