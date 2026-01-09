#!/bin/bash

# Disk Benchmark Server Startup Script
# Starts the server on port 8088

echo "Starting Disk Benchmark Server..."

# Kill any existing server processes
echo "Stopping existing servers..."
lsof -ti:8088 | xargs kill -9 2>/dev/null || true
pkill -f "disk-benchmark" 2>/dev/null || true

# Build frontend
echo "Building frontend..."
cd frontend && npm run build
if [ $? -ne 0 ]; then
    echo "Frontend build failed!"
    exit 1
fi
cd ..

# Start server
echo "Starting server on port 8088..."
cd backend && go run cmd/server/main.go -static ../frontend/dist -reports ../reports > ../server.log 2>&1 &

# Wait for server to start
sleep 3

# Check if server is running
if curl -s http://localhost:8088/api/v1/disks > /dev/null; then
    echo "✅ Server started successfully!"
    echo "🌐 Access the web interface at: http://localhost:8088"
    echo "📊 API endpoint: http://localhost:8088/api/v1"
    echo "📝 Server logs: server.log"
else
    echo "❌ Server failed to start. Check server.log for details."
    exit 1
fi