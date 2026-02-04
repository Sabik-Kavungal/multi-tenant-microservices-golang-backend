# AI Service

Python-based microservice for ML-powered predictions including wait time estimation and slot recommendations.

## Structure

```
ai-service/
├── app/
│   ├── main.py              # FastAPI application entry point
│   ├── api/
│   │   └── predict.py       # API endpoints
│   ├── ml/
│   │   ├── train.py         # Model training module
│   │   ├── predict.py       # Prediction logic
│   │   └── model.pkl        # Trained model (generated)
│   ├── db/
│   │   └── mongo.py         # MongoDB connection and operations
│   └── schemas/
│       └── prediction.py    # Pydantic schemas
├── requirements.txt
└── Dockerfile
```

## API Endpoints

### POST /api/v1/predict-wait-time

Predict wait time for a service booking.

**Request:**
```json
{
  "service_type": "consultation",
  "time_of_day": 14,
  "day_of_week": 1,
  "current_queue_length": 3
}
```

**Response:**
```json
{
  "predicted_wait_time_minutes": 45.5,
  "service_type": "consultation",
  "confidence": "high"
}
```

### POST /api/v1/recommend-slot

Recommend the best time slot for a booking.

**Request:**
```json
{
  "service_type": "checkup",
  "preferred_date": "2024-01-15",
  "preferred_time_range": [10, 14],
  "duration_minutes": 30,
  "flexibility_hours": 2
}
```

**Response:**
```json
{
  "recommended_time": "2024-01-15T11:00:00",
  "predicted_wait_time_minutes": 15.0,
  "service_type": "checkup",
  "confidence": "high"
}
```

## Environment Variables

- `PORT`: Service port (default: 8087)
- `ENVIRONMENT`: `development` or `production`
- `MONGODB_URL`: MongoDB connection string
- `MONGODB_DB`: Database name (default: `ai_service`)

## Model Training

The service uses a Random Forest Regressor for predictions. The model is automatically created on first run if no trained model exists.

To manually train the model:

```python
from app.ml.train import train_model, save_model

# Prepare training data
training_data = [
    {
        "service_type_encoded": 0,
        "time_of_day": 10,
        "day_of_week": 1,
        "current_queue_length": 3,
        "month": 6,
        "is_weekend": 0,
        "actual_wait_time": 45.0
    },
    # ... more examples
]

model = train_model(training_data)
save_model(model)
```

## Running Locally

```bash
# Install dependencies
pip install -r requirements.txt

# Set environment variables
export MONGODB_URL="mongodb://admin:admin@localhost:27017/?authSource=admin"
export PORT=8087

# Run the service
uvicorn app.main:app --host 0.0.0.0 --port 8087 --reload
```

## Docker

```bash
# Build
docker build -t ai-service -f ai-service/Dockerfile .

# Run
docker run -p 8087:8087 \
  -e MONGODB_URL="mongodb://admin:admin@mongodb:27017/?authSource=admin" \
  ai-service
```
