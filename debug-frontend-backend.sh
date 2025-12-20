#!/bin/bash

# Script to debug frontend-backend connection
# Usage: ./debug-frontend-backend.sh

echo "=== Frontend-Backend Connection Debug ==="
echo ""

echo "1. Checking if containers are running..."
if docker ps | grep -q recipeasy-backend; then
    echo "   ✅ Backend container is running"
else
    echo "   ❌ Backend container is not running!"
    exit 1
fi

if docker ps | grep -q recipeasy-frontend; then
    echo "   ✅ Frontend container is running"
else
    echo "   ❌ Frontend container is not running!"
    exit 1
fi
echo ""

echo "2. Checking backend logs (last 30 lines)..."
echo "   Look for incoming requests:"
docker logs recipeasy-backend --tail 30 2>&1 | grep -E "(ingredients|POST|GET|error|Error|ERROR)" || echo "   No relevant log entries"
echo ""

echo "3. Testing backend endpoint directly..."
echo "   Testing GET /ingredients:"
curl -v http://localhost:8080/ingredients 2>&1 | head -20
echo ""
echo ""

echo "4. Testing backend POST endpoint..."
echo "   Testing POST /ingredients:"
curl -v -X POST http://localhost:8080/ingredients \
  -H "Content-Type: application/json" \
  -H "Origin: http://localhost:3000" \
  -d '{"name":"test-ingredient"}' 2>&1 | head -30
echo ""
echo ""

echo "5. Checking backend environment variables..."
echo "   CORS_ALLOWED_ORIGINS:"
docker exec recipeasy-backend printenv CORS_ALLOWED_ORIGINS || echo "   (not set, using defaults)"
echo ""

echo "6. Checking frontend build configuration..."
echo "   Backend URL used in frontend build:"
docker exec recipeasy-frontend cat /usr/share/nginx/html/static/js/*.js 2>/dev/null | grep -o "http://[^\"']*:8080" | head -1 || echo "   (could not find in built files)"
echo ""

echo "7. Testing frontend accessibility..."
echo "   Frontend is accessible at: http://localhost:3000"
curl -s http://localhost:3000 | head -5
echo ""
echo ""

echo "=== Debugging Tips ==="
echo ""
echo "To see real-time backend logs:"
echo "  docker logs -f recipeasy-backend"
echo ""
echo "To see real-time frontend logs:"
echo "  docker logs -f recipeasy-frontend"
echo ""
echo "To test backend from inside frontend container:"
echo "  docker exec recipeasy-frontend wget -O- http://backend:8080/ingredients"
echo ""
echo "Check browser console (F12) for CORS or network errors"
echo "Check Network tab in browser DevTools to see the actual request/response"

