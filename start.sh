#!/bin/bash

# O-OS Development Startup Script
echo "======================================"
echo "  O-OS Development Environment"
echo "======================================"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 1. Start PostgreSQL
echo -e "${BLUE}[1/3] Starting PostgreSQL...${NC}"
docker compose up -d
sleep 3

# 2. Start Backend (Go)
echo -e "${BLUE}[2/3] Starting Backend (Go)...${NC}"
cd backend-go
go run ./cmd/server/ &
BACKEND_PID=$!
cd ..
sleep 2

# 3. Start Frontend
echo -e "${BLUE}[3/3] Starting Frontend (Next.js)...${NC}"
cd frontend
npm run dev &
FRONTEND_PID=$!
cd ..

echo ""
echo -e "${GREEN}======================================"
echo "  All services started!"
echo "======================================"
echo ""
echo "  PostgreSQL: localhost:5433"
echo "  Backend:    http://localhost:8000"
echo "  Frontend:   http://localhost:3000"
echo ""
echo "  Press Ctrl+C to stop all services"
echo "======================================${NC}"

# Wait for interrupt
trap "kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; docker compose down; exit 0" SIGINT SIGTERM
wait
