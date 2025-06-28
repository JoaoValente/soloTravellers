#!/usr/bin/env python3
"""
AI Service Entry Point
This file provides a simple entry point for the AI service that can be easily imported by gunicorn.
"""
import sys
import os

# Add the current directory to Python path
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
# Also add the app directory for module imports
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), 'app'))

# Import the app from the app module
from app.main import app

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=8084, debug=False)
