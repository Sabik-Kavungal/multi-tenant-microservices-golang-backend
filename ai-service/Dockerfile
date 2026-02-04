# Build stage
FROM python:3.11-slim AS builder

WORKDIR /app

# Install dependencies
COPY ai-service/requirements.txt .
RUN pip install --no-cache-dir --user -r requirements.txt

# Runtime stage
FROM python:3.11-slim

WORKDIR /app

# Copy Python dependencies from builder
COPY --from=builder /root/.local /root/.local

# Copy application code
COPY ai-service/app/ ./app/

# Make sure scripts in .local are usable
ENV PATH=/root/.local/bin:$PATH

# Expose port
EXPOSE 8087

# Run the application
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8087"]
