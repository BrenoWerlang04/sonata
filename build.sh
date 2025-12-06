#!/bin/bash

echo "Building Word Cloud Application for Production"
echo "=============================================="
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

echo "Building frontend..."
cd client
npm install
npm run build
if [ $? -ne 0 ]; then
    echo "Error: Failed to build frontend"
    exit 1
fi
cd ..

echo ""
echo "Building backend..."
cd server
go build -o wordcloud main.go
if [ $? -ne 0 ]; then
    echo "Error: Failed to build backend"
    exit 1
fi
cd ..

echo ""
echo "=============================================="
echo "Build completed successfully!"
echo ""
echo "To run the application:"
echo "  cd server"
echo "  ./wordcloud"
echo ""
echo "Then access: http://localhost:8080"
echo "=============================================="
