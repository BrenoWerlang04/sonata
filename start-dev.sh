#!/bin/bash

echo "Starting Word Cloud Application in Development Mode"
echo "=================================================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed"
    exit 1
fi

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "Error: Node.js is not installed"
    exit 1
fi

echo "Installing dependencies..."
echo ""

# Install Go dependencies
echo "Installing Go dependencies..."
cd server
go mod download
if [ $? -ne 0 ]; then
    echo "Error: Failed to install Go dependencies"
    exit 1
fi
cd ..

# Install Node dependencies
echo "Installing Node.js dependencies..."
cd client
npm install
if [ $? -ne 0 ]; then
    echo "Error: Failed to install Node.js dependencies"
    exit 1
fi
cd ..

echo ""
echo "Starting servers..."
echo ""

# Start Go server in background
echo "Starting Go server on port 8080..."
cd server
go run main.go &
GO_PID=$!
cd ..

# Wait a bit for Go server to start
sleep 2

# Start Vite dev server
echo "Starting Vite dev server..."
cd client
npm run dev &
VITE_PID=$!
cd ..

echo ""
echo "=================================================="
echo "Servers are running!"
echo "Go Backend: http://localhost:8080"
echo "Vite Frontend: http://localhost:5173"
echo ""
echo "Press Ctrl+C to stop all servers"
echo "=================================================="

# Wait for Ctrl+C
trap "kill $GO_PID $VITE_PID; exit" INT
wait
