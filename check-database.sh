#!/bin/bash

# Script to check database initialization
# Usage: ./check-database.sh

echo "=== Checking Database Connection and Tables ==="
echo ""

# Get database credentials from .env or use defaults
if [ -f .env ]; then
    source .env
else
    echo "Warning: .env file not found, using defaults"
    MYSQL_USER="recipe_user"
    MYSQL_PASSWORD="recipe_password"
    MYSQL_DATABASE="recipe_server"
fi

echo "Connecting to database: $MYSQL_DATABASE"
echo "User: $MYSQL_USER"
echo ""

# Check if containers are running
echo "1. Checking if containers are running..."
if ! docker ps | grep -q recipeasy-db; then
    echo "   ❌ Database container is not running!"
    echo "   Run: docker compose up -d"
    exit 1
fi
echo "   ✅ Database container is running"

if ! docker ps | grep -q recipeasy-backend; then
    echo "   ❌ Backend container is not running!"
    exit 1
fi
echo "   ✅ Backend container is running"
echo ""

# Check database connection
echo "2. Testing database connection..."
if docker exec recipeasy-db mysqladmin ping -h localhost -u root -p${MYSQL_ROOT_PASSWORD:-rootpassword} --silent; then
    echo "   ✅ Database is accepting connections"
else
    echo "   ❌ Database is not accepting connections"
    exit 1
fi
echo ""

# Check if database exists
echo "3. Checking if database exists..."
DB_EXISTS=$(docker exec recipeasy-db mysql -u root -p${MYSQL_ROOT_PASSWORD:-rootpassword} -e "SHOW DATABASES LIKE '${MYSQL_DATABASE}';" 2>/dev/null | grep -c "${MYSQL_DATABASE}" || echo "0")
if [ "$DB_EXISTS" -eq "1" ]; then
    echo "   ✅ Database '${MYSQL_DATABASE}' exists"
else
    echo "   ❌ Database '${MYSQL_DATABASE}' does not exist!"
    echo "   The database should be created automatically by MySQL container."
    exit 1
fi
echo ""

# Check if tables exist
echo "4. Checking if tables exist..."
TABLES=$(docker exec recipeasy-db mysql -u ${MYSQL_USER} -p${MYSQL_PASSWORD} ${MYSQL_DATABASE} -e "SHOW TABLES;" 2>/dev/null | tail -n +2)

if echo "$TABLES" | grep -q "Ingredients"; then
    echo "   ✅ Ingredients table exists"
else
    echo "   ❌ Ingredients table does NOT exist!"
    echo "   This means the schema initialization failed."
fi

if echo "$TABLES" | grep -q "WeeklyMenus"; then
    echo "   ✅ WeeklyMenus table exists"
else
    echo "   ❌ WeeklyMenus table does NOT exist!"
    echo "   This means the schema initialization failed."
fi
echo ""

# Show table structure if they exist
if echo "$TABLES" | grep -q "Ingredients"; then
    echo "5. Ingredients table structure:"
    docker exec recipeasy-db mysql -u ${MYSQL_USER} -p${MYSQL_PASSWORD} ${MYSQL_DATABASE} -e "DESCRIBE Ingredients;" 2>/dev/null
    echo ""
    
    echo "6. Current ingredients count:"
    COUNT=$(docker exec recipeasy-db mysql -u ${MYSQL_USER} -p${MYSQL_PASSWORD} ${MYSQL_DATABASE} -e "SELECT COUNT(*) FROM Ingredients;" 2>/dev/null | tail -1)
    echo "   Ingredients in database: $COUNT"
    echo ""
fi

# Check backend logs for errors
echo "7. Recent backend logs (last 20 lines):"
echo "   (Look for 'Database schema initialized successfully!' or any errors)"
docker logs recipeasy-backend --tail 20 2>&1 | grep -E "(Database|schema|error|Error|ERROR|Failed|failed)" || echo "   No relevant log entries found"
echo ""

echo "=== Summary ==="
echo "If tables are missing, check backend logs for initialization errors:"
echo "  docker logs recipeasy-backend"
echo ""
echo "To manually initialize tables, connect to the database:"
echo "  docker exec -it recipeasy-db mysql -u ${MYSQL_USER} -p${MYSQL_PASSWORD} ${MYSQL_DATABASE}"

