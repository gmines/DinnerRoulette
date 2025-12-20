#!/bin/bash

# Quick test to verify backend is accessible
echo "=== Testing Backend Connection ==="
echo ""

echo "1. Checking if backend container is running..."
if docker ps | grep -q recipeasy-backend; then
    echo "   ✅ Backend container is running"
    BACKEND_RUNNING=true
else
    echo "   ❌ Backend container is NOT running!"
    echo "   Run: docker compose up -d backend"
    exit 1
fi
echo ""

echo "2. Checking backend logs for errors..."
docker logs recipeasy-backend --tail 10 2>&1 | grep -i "error\|failed\|panic" || echo "   No errors found in recent logs"
echo ""

echo "3. Testing backend endpoint from host..."
echo "   Testing GET http://localhost:8080/ingredients"
RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/ingredients 2>&1)
if [ "$RESPONSE" = "200" ] || [ "$RESPONSE" = "000" ]; then
    if [ "$RESPONSE" = "200" ]; then
        echo "   ✅ Backend is accessible (HTTP $RESPONSE)"
    else
        echo "   ❌ Backend is NOT accessible (Connection failed)"
        echo "   This means the backend isn't reachable on port 8080"
    fi
else
    echo "   ⚠️  Backend responded with HTTP $RESPONSE"
fi
echo ""

echo "4. Testing backend from inside frontend container..."
if docker ps | grep -q recipeasy-frontend; then
    echo "   Testing connection from frontend container to backend..."
    docker exec recipeasy-frontend wget -q -O- http://backend:8080/ingredients 2>&1 | head -5 || echo "   Connection test failed"
else
    echo "   Frontend container is not running"
fi
echo ""

echo "5. Checking backend port mapping..."
docker port recipeasy-backend 2>/dev/null | grep 8080 || echo "   Port 8080 not mapped correctly"
echo ""

echo "=== Troubleshooting ==="
echo ""
echo "If backend is not accessible:"
echo "  1. Check if backend is running: docker ps | grep backend"
echo "  2. Check backend logs: docker logs recipeasy-backend"
echo "  3. Check if port 8080 is in use: lsof -i :8080"
echo "  4. Restart backend: docker restart recipeasy-backend"
echo ""
echo "If you see CORS errors in browser:"
echo "  - The backend CORS should now allow all origins"
echo "  - Check browser console for specific CORS error"
echo ""
echo "To test backend directly in browser:"
echo "  Open: http://localhost:8080/ingredients"
echo "  You should see [] (empty array) if working"

