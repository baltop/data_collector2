#!/bin/bash

# O-OS Development Server with Serveo

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

BACKEND_PID=""
FRONTEND_PID=""
SERVEO_PID=""

cleanup() {
    echo -e "\n${YELLOW}Shutting down...${NC}"
    [ -n "$BACKEND_PID" ] && kill $BACKEND_PID 2>/dev/null
    [ -n "$FRONTEND_PID" ] && kill $FRONTEND_PID 2>/dev/null
    [ -n "$SERVEO_PID" ] && kill $SERVEO_PID 2>/dev/null
    exit 0
}

trap cleanup EXIT INT TERM

echo -e "${GREEN}=== O-OS with Serveo ===${NC}\n"

# Backend
echo -e "${YELLOW}Starting backend...${NC}"
cd backend-go
make run-dev > /tmp/oos_backend.log 2>&1 &
BACKEND_PID=$!
cd ..
echo -e "${GREEN}Backend started (PID: $BACKEND_PID, Port: 8000)${NC}"

sleep 3

# Frontend
echo -e "${YELLOW}Starting frontend...${NC}"
cd frontend
npm run dev > /tmp/oos_frontend.log 2>&1 &
FRONTEND_PID=$!
cd ..
echo -e "${GREEN}Frontend started (PID: $FRONTEND_PID, Port: 3000)${NC}"

sleep 5

# Serveo
echo -e "${YELLOW}Starting serveo tunnel...${NC}"
ssh -o StrictHostKeyChecking=no -R 80:localhost:3000 serveo.net 2>&1 | tee /tmp/oos_serveo.log &
SERVEO_PID=$!

echo -e "\n${GREEN}=== Servers Running ===${NC}"
echo -e "Local:    http://localhost:3000"
echo -e "Backend:  http://localhost:8000"
echo -e "\n${RED}Press Ctrl+C to stop${NC}\n"

wait
