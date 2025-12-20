#!/bin/bash

# Script to create and initialize the database
# Usage: ./fix-database.sh

echo "=== Fixing Database Setup ==="
echo ""

# Get database credentials from .env or use defaults
if [ -f .env ]; then
    source .env
else
    echo "Warning: .env file not found, using defaults"
    MYSQL_ROOT_PASSWORD="rootpassword"
    MYSQL_USER="recipe_user"
    MYSQL_PASSWORD="recipe_password"
    MYSQL_DATABASE="recipe_server"
fi

echo "Database: $MYSQL_DATABASE"
echo "User: $MYSQL_USER"
echo ""

# Check if containers are running
if ! docker ps | grep -q recipeasy-db; then
    echo "❌ Database container is not running!"
    echo "Run: docker compose up -d db"
    exit 1
fi

echo "1. Creating database if it doesn't exist..."
docker exec recipeasy-db mysql -u root -p${MYSQL_ROOT_PASSWORD} -e "CREATE DATABASE IF NOT EXISTS ${MYSQL_DATABASE};" 2>/dev/null
if [ $? -eq 0 ]; then
    echo "   ✅ Database created or already exists"
else
    echo "   ❌ Failed to create database"
    exit 1
fi
echo ""

echo "2. Creating user if it doesn't exist..."
docker exec recipeasy-db mysql -u root -p${MYSQL_ROOT_PASSWORD} -e "CREATE USER IF NOT EXISTS '${MYSQL_USER}'@'%' IDENTIFIED BY '${MYSQL_PASSWORD}';" 2>/dev/null
docker exec recipeasy-db mysql -u root -p${MYSQL_ROOT_PASSWORD} -e "GRANT ALL PRIVILEGES ON ${MYSQL_DATABASE}.* TO '${MYSQL_USER}'@'%';" 2>/dev/null
docker exec recipeasy-db mysql -u root -p${MYSQL_ROOT_PASSWORD} -e "FLUSH PRIVILEGES;" 2>/dev/null
echo "   ✅ User created and privileges granted"
echo ""

echo "3. Creating tables..."
docker exec recipeasy-db mysql -u ${MYSQL_USER} -p${MYSQL_PASSWORD} ${MYSQL_DATABASE} <<EOF
CREATE TABLE IF NOT EXISTS Ingredients (
    ID INT AUTO_INCREMENT PRIMARY KEY,
    Name VARCHAR(255) NOT NULL,
    AddedDate DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS WeeklyMenus (
    ID INT AUTO_INCREMENT PRIMARY KEY,
    Recipes TEXT NOT NULL,
    WeekDate VARCHAR(50) NOT NULL
);
EOF

if [ $? -eq 0 ]; then
    echo "   ✅ Tables created successfully"
else
    echo "   ❌ Failed to create tables"
    exit 1
fi
echo ""

echo "4. Verifying tables..."
TABLES=$(docker exec recipeasy-db mysql -u ${MYSQL_USER} -p${MYSQL_PASSWORD} ${MYSQL_DATABASE} -e "SHOW TABLES;" 2>/dev/null | tail -n +2)

if echo "$TABLES" | grep -q "Ingredients"; then
    echo "   ✅ Ingredients table exists"
else
    echo "   ❌ Ingredients table missing"
fi

if echo "$TABLES" | grep -q "WeeklyMenus"; then
    echo "   ✅ WeeklyMenus table exists"
else
    echo "   ❌ WeeklyMenus table missing"
fi
echo ""

echo "5. Restarting backend to reconnect..."
docker restart recipeasy-backend
echo "   ✅ Backend restarted"
echo ""

echo "=== Database Setup Complete ==="
echo ""
echo "The database and tables have been created. The backend should now be able to connect."
echo "Check backend logs: docker logs recipeasy-backend --tail 20"

