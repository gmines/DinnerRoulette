# Dinner Roulette

Plan a week of dinners your kids will actually eat, in about a minute.

1. Open the app and it spins up 7 kid-friendly dinners, Monday to Sunday.
2. Tap the circle on the ones you like. Tap a meal to see its description, ingredients and prep time.
3. Hit **Spin** to swap out everything you didn't check. Repeat as often as you like.
4. Once all 7 are checked, **Save this week**.

Saved weeks live under **Past weeks** with no limit on how far back you can go, and any of them can be reused with **Use this week again**. **My meals** is where you add your own family favorites, edit any meal, or take one out of rotation.

Forked from [Recipeasy](https://github.com/gmines/Recipeasy).

## Running it

Needs Docker or Podman with Compose.

```bash
cp .env.example .env     # then change the passwords
docker compose up --build
```

Open http://localhost:3000. The first start creates the tables and loads 51 built-in meals.

There is no login. Anyone who can reach the app can change the meal list and saved weeks, so keep it on your home network or put it behind something that handles auth.

## How it's put together

```
web/     React 19 + TypeScript (Vite), served by nginx
server/  Go API (standard library + MySQL driver)
k8s/     Kubernetes manifests
```

nginx serves the web app and forwards `/api/*` to the Go server with the `/api` prefix removed.

### API

| Method | Path | What it does |
|---|---|---|
| GET | `/meals` | Every meal in rotation, A–Z |
| POST | `/meals` | Add a meal `{name, description, ingredients[], prep_minutes}` |
| PUT | `/meals/{id}` | Edit a meal |
| DELETE | `/meals/{id}` | Take a meal out of rotation (saved weeks still show it) |
| GET | `/meals/spin?count=N&keep=1,2&avoid=3,4` | N random meals, never one in `keep`, and avoiding `avoid` (the ones being replaced) unless the pool is too small |
| GET | `/weeks?page=1&size=10` | Saved weeks, newest first, `{weeks, has_more}` |
| GET | `/weeks/{monday}` | One saved week, 404 if none |
| PUT | `/weeks/{monday}` | Save or replace a week `{meal_ids: [7 ids, Monday first]}` |
| GET | `/healthz` | Liveness check |

### Data

- **Meals**: built-in and user-added meals share one table (`Source` is `builtin` or `user`). Removing a meal sets `Active = false` and keeps the row. Names only have to be unique among active meals, case-insensitively.
- **Weeks** / **WeekMeals**: one row per saved week (keyed by its Monday) and seven rows for its meals.

The built-in meals are in `server/database/seed_meals.json`. They only load into an empty `Meals` table, so editing the file after the first run has no effect on an existing database. Use the My meals screen instead.

## Development

```bash
# API (needs a MySQL you can reach)
cd server
DATABASE_URL='user:pass@tcp(127.0.0.1:3306)/dinner_roulette' go run .

# Web, proxies /api to localhost:8080
cd web
npm install
npm run dev
```

### Tests

```bash
cd web && npm test

cd server && go test ./...    # unit tests only

# With integration tests, against a throwaway MySQL. The tests DROP their tables.
podman run -d --name dr-test-mysql -e MYSQL_ROOT_PASSWORD=testpw \
  -e MYSQL_DATABASE=dinner_roulette_test -p 127.0.0.1:33061:3306 mysql:8.0
TEST_DATABASE_URL='root:testpw@tcp(127.0.0.1:33061)/dinner_roulette_test' go test -p 1 ./...
```
