"""
ML model training module.
"""
import pickle
import os
import logging
from typing import List, Dict
import numpy as np
from sklearn.ensemble import RandomForestRegressor
from sklearn.model_selection import train_test_split
from sklearn.metrics import mean_absolute_error, r2_score

logger = logging.getLogger(__name__)

MODEL_PATH = os.path.join(os.path.dirname(__file__), "model.pkl")


def prepare_features(data: List[Dict]) -> tuple:
    """
    Prepare features from training data.
    
    Args:
        data: List of dictionaries with training data
    
    Returns:
        Tuple of (X, y) where X is features and y is target
    """
    features = []
    targets = []
    
    for record in data:
        # Extract features
        feature_vector = [
            record.get("service_type_encoded", 0),
            record.get("time_of_day", 0),
            record.get("day_of_week", 0),
            record.get("current_queue_length", 0),
            record.get("month", 0),
            record.get("is_weekend", 0),
        ]
        features.append(feature_vector)
        targets.append(record.get("actual_wait_time", 0))
    
    return np.array(features), np.array(targets)


def train_model(training_data: List[Dict]) -> RandomForestRegressor:
    """
    Train a Random Forest model on the provided data.
    
    Args:
        training_data: List of training examples with features and targets
    
    Returns:
        Trained RandomForestRegressor model
    """
    logger.info(f"Training model on {len(training_data)} samples")
    
    if len(training_data) < 10:
        logger.warning("Insufficient training data. Using default model.")
        return create_default_model()
    
    # Prepare features
    X, y = prepare_features(training_data)
    
    # Split data
    X_train, X_test, y_train, y_test = train_test_split(
        X, y, test_size=0.2, random_state=42
    )
    
    # Train model
    model = RandomForestRegressor(
        n_estimators=100,
        max_depth=10,
        random_state=42,
        n_jobs=-1
    )
    
    model.fit(X_train, y_train)
    
    # Evaluate
    y_pred = model.predict(X_test)
    mae = mean_absolute_error(y_test, y_pred)
    r2 = r2_score(y_test, y_pred)
    
    logger.info(f"Model trained. MAE: {mae:.2f}, R²: {r2:.2f}")
    
    return model


def create_default_model() -> RandomForestRegressor:
    """
    Create a default model with basic heuristics.
    
    Returns:
        Default RandomForestRegressor model
    """
    logger.info("Creating default model")
    
    # Create synthetic training data based on heuristics
    synthetic_data = []
    
    for service_type in [0, 1, 2]:  # Different service types
        for time_of_day in range(24):
            for day_of_week in range(7):
                for queue_length in [0, 1, 2, 3, 5, 10]:
                    # Heuristic: base wait time on queue length and time of day
                    base_wait = queue_length * 15  # 15 min per person
                    time_factor = 1.5 if 9 <= time_of_day <= 17 else 1.0  # Busier during day
                    day_factor = 1.2 if day_of_week < 5 else 0.8  # Weekdays busier
                    
                    wait_time = base_wait * time_factor * day_factor
                    
                    synthetic_data.append({
                        "service_type_encoded": service_type,
                        "time_of_day": time_of_day,
                        "day_of_week": day_of_week,
                        "current_queue_length": queue_length,
                        "month": 6,  # Default month
                        "is_weekend": 1 if day_of_week >= 5 else 0,
                        "actual_wait_time": wait_time
                    })
    
    X, y = prepare_features(synthetic_data)
    model = RandomForestRegressor(n_estimators=50, max_depth=8, random_state=42)
    model.fit(X, y)
    
    return model


def save_model(model: RandomForestRegressor):
    """
    Save the trained model to disk.
    
    Args:
        model: Trained model to save
    """
    try:
        os.makedirs(os.path.dirname(MODEL_PATH), exist_ok=True)
        with open(MODEL_PATH, "wb") as f:
            pickle.dump(model, f)
        logger.info(f"Model saved to {MODEL_PATH}")
    except Exception as e:
        logger.error(f"Failed to save model: {str(e)}")
        raise


def load_model() -> RandomForestRegressor:
    """
    Load the trained model from disk.
    
    Returns:
        Loaded RandomForestRegressor model
    """
    try:
        if os.path.exists(MODEL_PATH):
            with open(MODEL_PATH, "rb") as f:
                model = pickle.load(f)
            logger.info(f"Model loaded from {MODEL_PATH}")
            return model
        else:
            logger.warning("Model file not found. Creating default model.")
            model = create_default_model()
            save_model(model)
            return model
    except Exception as e:
        logger.error(f"Failed to load model: {str(e)}")
        logger.info("Creating default model as fallback")
        model = create_default_model()
        save_model(model)
        return model


if __name__ == "__main__":
    # Example: Train model with sample data
    sample_data = [
        {
            "service_type_encoded": 0,
            "time_of_day": 10,
            "day_of_week": 1,
            "current_queue_length": 3,
            "month": 6,
            "is_weekend": 0,
            "actual_wait_time": 45.0
        }
    ] * 20  # Repeat for more samples
    
    model = train_model(sample_data)
    save_model(model)
    print("Model trained and saved successfully")
