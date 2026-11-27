package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Product struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Quantity  float64 `json:"quantity"`
	Unit      string  `json:"unit"`
	ExpiresAt string  `json:"expires_at"`
	DaysLeft  int     `json:"days_left"`
}

type IngredientReq struct {
	Name string  `json:"name"`
	Qty  float64 `json:"qty"`
	Unit string  `json:"unit"`
}

type RecipeMatch struct {
	ID                 int             `json:"id"`
	Title              string          `json:"title"`
	Description        string          `json:"description"`
	CookingMinutes     int             `json:"cooking_minutes"`
	MatchedCount       int             `json:"matched_count"`
	TotalCount         int             `json:"total_count"`
	MatchPercent       int             `json:"match_percent"`
	UsesExpiringSoon   bool            `json:"uses_expiring_soon"`
	Ingredients        []IngredientReq `json:"ingredients"`
	MissingIngredients []IngredientReq `json:"missing_ingredients"`
}

type ShoppingItem struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
	IsBought bool    `json:"is_bought"`
}

var db *sql.DB

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://fridge_user:fridge_password@localhost:5432/fridgechef?sslmode=disable"
	}

	var err error
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dbURL)
		if err == nil && db.Ping() == nil {
			break
		}
		log.Println("Ожидание подключения к PostgreSQL...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	initDB()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/products", handleGetProducts)
	mux.HandleFunc("POST /api/products", handleCreateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", handleDeleteProduct)
	mux.HandleFunc("GET /api/recipes/match", handleMatchRecipes)
	mux.HandleFunc("POST /api/recipes/{id}/cook", handleCookRecipe)
	mux.HandleFunc("GET /api/shopping-list", handleGetShoppingList)
	mux.HandleFunc("POST /api/shopping-list", handleAddShoppingItems)
	mux.HandleFunc("PATCH /api/shopping-list/{id}", handleToggleShoppingItem)
	mux.HandleFunc("POST /api/shopping-list/move-to-fridge", handleMoveBoughtToFridge)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Сервер FridgeChef запущен на порту %s", port)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(mux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func initDB() {
	schema := `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		quantity NUMERIC NOT NULL,
		unit TEXT NOT NULL,
		expires_at DATE NOT NULL
	);

	CREATE TABLE IF NOT EXISTS recipes (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		cooking_minutes INT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS recipe_ingredients (
		id SERIAL PRIMARY KEY,
		recipe_id INT REFERENCES recipes(id) ON DELETE CASCADE,
		ingredient_name TEXT NOT NULL,
		required_qty NUMERIC NOT NULL,
		unit TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS shopping_list (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		quantity NUMERIC NOT NULL,
		unit TEXT NOT NULL,
		is_bought BOOLEAN DEFAULT FALSE
	);
	`
	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Ошибка создания таблиц: %v", err)
	}

	var count int
	_ = db.QueryRow("SELECT COUNT(*) FROM recipes").Scan(&count)
	if count == 0 {
		seedData()
	}
}

func seedData() {
	recipes := []struct {
		Title       string
		Description string
		Minutes     int
		Ingredients []IngredientReq
	}{
		{
			Title:       "Омлет с помидорами и сыром",
			Description: "Взбейте яйца с молоком, вылейте на разогретую сковороду, добавьте нарезанные помидоры и тертый сыр. Готовьте под крышкой 7 минут.",
			Minutes:     12,
			Ingredients: []IngredientReq{
				{Name: "яйца", Qty: 3, Unit: "шт"},
				{Name: "помидоры", Qty: 150, Unit: "г"},
				{Name: "сыр", Qty: 50, Unit: "г"},
				{Name: "молоко", Qty: 50, Unit: "мл"},
			},
		},
		{
			Title:       "Куриное филе с гречкой",
			Description: "Отварите гречку. Куриное филе нарежьте кубиками и обжарьте с луком до золотистой корочки.",
			Minutes:     25,
			Ingredients: []IngredientReq{
				{Name: "куриное филе", Qty: 300, Unit: "г"},
				{Name: "гречка", Qty: 150, Unit: "г"},
				{Name: "лук", Qty: 1, Unit: "шт"},
			},
		},
		{
			Title:       "Салат с огурцами и помидорами",
			Description: "Нарежьте свежие овощи крупными дольками, добавьте зелень и заправьте оливковым маслом или сметаной.",
			Minutes:     10,
			Ingredients: []IngredientReq{
				{Name: "помидоры", Qty: 200, Unit: "г"},
				{Name: "огурцы", Qty: 200, Unit: "г"},
				{Name: "сметана", Qty: 50, Unit: "г"},
			},
		},
		{
			Title:       "Паста Карбонара по-домашнему",
			Description: "Отварите спагетти аль денте. Обжарьте бекон, смешайте с желтками, тертым сыром и горячей пастой.",
			Minutes:     20,
			Ingredients: []IngredientReq{
				{Name: "спагетти", Qty: 200, Unit: "г"},
				{Name: "бекон", Qty: 100, Unit: "г"},
				{Name: "яйца", Qty: 2, Unit: "шт"},
				{Name: "сыр", Qty: 60, Unit: "г"},
			},
		},
	}

	for _, r := range recipes {
		var recipeID int
		err := db.QueryRow(
			"INSERT INTO recipes (title, description, cooking_minutes) VALUES ($1, $2, $3) RETURNING id",
			r.Title, r.Description, r.Minutes,
		).Scan(&recipeID)
		if err != nil {
			continue
		}
		for _, ing := range r.Ingredients {
			_, _ = db.Exec(
				"INSERT INTO recipe_ingredients (recipe_id, ingredient_name, required_qty, unit) VALUES ($1, $2, $3, $4)",
				recipeID, strings.ToLower(strings.TrimSpace(ing.Name)), ing.Qty, ing.Unit,
			)
		}
	}

	today := time.Now()
	initialProducts := []struct {
		Name string
		Qty  float64
		Unit string
		Days int
	}{
		{"Яйца", 6, "шт", 5},
		{"Помидоры", 300, "г", 1},
		{"Сыр", 120, "г", 7},
		{"Куриное филе", 500, "г", 2},
	}

	for _, p := range initialProducts {
		exp := today.AddDate(0, 0, p.Days).Format("2006-01-02")
		_, _ = db.Exec(
			"INSERT INTO products (name, quantity, unit, expires_at) VALUES ($1, $2, $3, $4)",
			p.Name, p.Qty, p.Unit, exp,
		)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleGetProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, quantity, unit, expires_at::text FROM products ORDER BY expires_at ASC")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	products := []Product{}
	now := time.Now().Truncate(24 * time.Hour)

	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Quantity, &p.Unit, &p.ExpiresAt); err != nil {
			continue
		}
		if len(p.ExpiresAt) >= 10 {
			p.ExpiresAt = p.ExpiresAt[:10]
		}
		if expTime, err := time.Parse("2006-01-02", p.ExpiresAt); err == nil {
			p.DaysLeft = int(expTime.Sub(now).Hours() / 24)
		}
		products = append(products, p)
	}
	writeJSON(w, http.StatusOK, products)
}

func handleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный формат JSON"})
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || p.Quantity <= 0 || p.ExpiresAt == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Заполните все поля корректно"})
		return
	}
	if p.Unit == "" {
		p.Unit = "шт"
	}

	err := db.QueryRow(
		"INSERT INTO products (name, quantity, unit, expires_at) VALUES ($1, $2, $3, $4) RETURNING id",
		p.Name, p.Quantity, p.Unit, p.ExpiresAt,
	).Scan(&p.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный ID"})
		return
	}
	_, _ = db.Exec("DELETE FROM products WHERE id = $1", id)
	writeJSON(w, http.StatusOK, map[string]string{"deleted": "true"})
}

func handleMatchRecipes(w http.ResponseWriter, r *http.Request) {
	// 1. Загружаем все продукты из холодильника
	prodRows, err := db.Query("SELECT name, quantity, expires_at::text FROM products")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer prodRows.Close()

	type fridgeInfo struct {
		Qty          float64
		ExpiringSoon bool
	}
	fridge := make(map[string]fridgeInfo)
	now := time.Now().Truncate(24 * time.Hour)

	for prodRows.Next() {
		var name, expStr string
		var qty float64
		if err := prodRows.Scan(&name, &qty, &expStr); err != nil {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(name))
		expSoon := false
		if len(expStr) >= 10 {
			if expTime, err := time.Parse("2006-01-02", expStr[:10]); err == nil {
				days := int(expTime.Sub(now).Hours() / 24)
				if days >= 0 && days <= 2 {
					expSoon = true
				}
			}
		}
		cur := fridge[key]
		cur.Qty += qty
		if expSoon {
			cur.ExpiringSoon = true
		}
		fridge[key] = cur
	}

	// 2. Загружаем рецепты
	recRows, err := db.Query("SELECT id, title, description, cooking_minutes FROM recipes")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer recRows.Close()

	var result []RecipeMatch
	for recRows.Next() {
		var rm RecipeMatch
		if err := recRows.Scan(&rm.ID, &rm.Title, &rm.Description, &rm.CookingMinutes); err != nil {
			continue
		}

		ingRows, err := db.Query(
			"SELECT ingredient_name, required_qty, unit FROM recipe_ingredients WHERE recipe_id = $1",
			rm.ID,
		)
		if err != nil {
			continue
		}

		rm.Ingredients = []IngredientReq{}
		rm.MissingIngredients = []IngredientReq{}

		for ingRows.Next() {
			var ing IngredientReq
			if err := ingRows.Scan(&ing.Name, &ing.Qty, &ing.Unit); err != nil {
				continue
			}
			rm.Ingredients = append(rm.Ingredients, ing)
			rm.TotalCount++

			key := strings.ToLower(strings.TrimSpace(ing.Name))
			if item, ok := fridge[key]; ok && item.Qty > 0 {
				rm.MatchedCount++
				if item.ExpiringSoon {
					rm.UsesExpiringSoon = true
				}
				if item.Qty < ing.Qty {
					rm.MissingIngredients = append(rm.MissingIngredients, IngredientReq{
						Name: ing.Name,
						Qty:  ing.Qty - item.Qty,
						Unit: ing.Unit,
					})
				}
			} else {
				rm.MissingIngredients = append(rm.MissingIngredients, ing)
			}
		}
		ingRows.Close()

		if rm.TotalCount > 0 {
			rm.MatchPercent = (rm.MatchedCount * 100) / rm.TotalCount
		}
		result = append(result, rm)
	}

	// Сортируем: сначала максимальный процент совпадения, затем те, что спасают скорые продукты
	sort.Slice(result, func(i, j int) bool {
		if result[i].MatchPercent == result[j].MatchPercent {
			return result[i].UsesExpiringSoon && !result[j].UsesExpiringSoon
		}
		return result[i].MatchPercent > result[j].MatchPercent
	})

	writeJSON(w, http.StatusOK, result)
}

func handleCookRecipe(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный ID рецепта"})
		return
	}

	rows, err := db.Query("SELECT ingredient_name, required_qty FROM recipe_ingredients WHERE recipe_id = $1", id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var reqQty float64
		if err := rows.Scan(&name, &reqQty); err != nil {
			continue
		}
		// Списываем ингредиенты с ближайшим сроком годности
		pRows, err := db.Query(
			"SELECT id, quantity FROM products WHERE LOWER(name) = LOWER($1) ORDER BY expires_at ASC",
			name,
		)
		if err != nil {
			continue
		}
		remaining := reqQty
		for pRows.Next() && remaining > 0 {
			var pID int
			var pQty float64
			if err := pRows.Scan(&pID, &pQty); err != nil {
				continue
			}
			if pQty <= remaining {
				_, _ = db.Exec("DELETE FROM products WHERE id = $1", pID)
				remaining -= pQty
			} else {
				_, _ = db.Exec("UPDATE products SET quantity = quantity - $1 WHERE id = $2", remaining, pID)
				remaining = 0
			}
		}
		pRows.Close()
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "cooked"})
}

func handleGetShoppingList(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, quantity, unit, is_bought FROM shopping_list ORDER BY is_bought ASC, id DESC")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	items := []ShoppingItem{}
	for rows.Next() {
		var item ShoppingItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Quantity, &item.Unit, &item.IsBought); err != nil {
			continue
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, items)
}

func handleAddShoppingItems(w http.ResponseWriter, r *http.Request) {
	var items []ShoppingItem
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ожидается массив покупок"})
		return
	}
	for _, it := range items {
		name := strings.TrimSpace(it.Name)
		if name == "" || it.Quantity <= 0 {
			continue
		}
		if it.Unit == "" {
			it.Unit = "шт"
		}
		_, _ = db.Exec(
			"INSERT INTO shopping_list (name, quantity, unit, is_bought) VALUES ($1, $2, $3, FALSE)",
			name, it.Quantity, it.Unit,
		)
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "added"})
}

func handleToggleShoppingItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный ID"})
		return
	}
	_, _ = db.Exec("UPDATE shopping_list SET is_bought = NOT is_bought WHERE id = $1", id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "toggled"})
}

func handleMoveBoughtToFridge(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, quantity, unit FROM shopping_list WHERE is_bought = TRUE")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	defaultExp := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	for rows.Next() {
		var id int
		var name, unit string
		var qty float64
		if err := rows.Scan(&id, &name, &qty, &unit); err != nil {
			continue
		}
		// Делаем первую букву заглавной для красоты
		runes := []rune(name)
		if len(runes) > 0 {
			name = strings.ToUpper(string(runes[0])) + string(runes[1:])
		}
		_, _ = db.Exec(
			"INSERT INTO products (name, quantity, unit, expires_at) VALUES ($1, $2, $3, $4)",
			name, qty, unit, defaultExp,
		)
		_, _ = db.Exec("DELETE FROM shopping_list WHERE id = $1", id)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "moved"})
}