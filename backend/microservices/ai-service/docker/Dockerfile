# Use Python 3.11 slim image
FROM python:3.11-slim

# Set working directory
WORKDIR /app

# Set environment variables
ENV PYTHONUNBUFFERED=1
ENV PYTHONDONTWRITEBYTECODE=1

# Install system dependencies
RUN apt-get update && apt-get install -y \
    gcc \
    && rm -rf /var/lib/apt/lists/*

# Copy requirements first (for better caching)
COPY requirements.txt .

# Install Python dependencies
RUN pip install --no-cache-dir -r requirements.txt

# Copy application code
COPY app/ ./app/
COPY run.py .

# Create a non-root user
RUN adduser --disabled-password --gecos '' appuser && \
    chown -R appuser:appuser /app

USER appuser

# Expose the port
EXPOSE 8084

# Health check
HEALTHCHECK --interval=30s --timeout=30s --start-period=5s --retries=3 \
    CMD python -c "import requests; requests.get('http://localhost:8084/health')" || exit 1

# Command to run the application
# Requests mostly wait on Ollama, so threads let chat answers through while an itinerary is generating.
# Timeout is above the Ollama client's own 580s call budget: on CPU a single itinerary can take minutes.
CMD ["gunicorn", "--bind", "0.0.0.0:8084", "--workers", "2", "--worker-class", "gthread", "--threads", "4", "--timeout", "630", "run:app"]
