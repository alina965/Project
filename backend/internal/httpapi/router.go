// Package httpapi translates HTTP requests into fridge service operations.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"smartfridge/internal/model"
	"smartfridge/internal/repository"
	"smartfridge/internal/scanner"
	"smartfridge/internal/service"
)

type API struct{ fridge *service.Fridge }

func New(fridge *service.Fridge, staticDir string) http.Handler {
	api := &API{fridge: fridge}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products", api.products)
	mux.HandleFunc("POST /api/products", api.addProduct)
	mux.HandleFunc("DELETE /api/products/{id}", api.deleteProduct)
	mux.HandleFunc("GET /api/catalog", api.catalog)
	mux.HandleFunc("GET /api/recipes", api.recipes)
	mux.HandleFunc("GET /api/recipes/all", api.allRecipes)
	mux.HandleFunc("POST /api/scan", api.scan)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { fail(w, 404, "Метод API не найден") })
	mux.Handle("/", staticFiles(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func (a *API) products(w http.ResponseWriter, r *http.Request) {
	products, today, err := a.fridge.Products()
	if err != nil {
		serverError(w, err, "Не удалось прочитать продукты")
		return
	}
	writeJSON(w, 200, map[string]any{"products": products, "today": today})
}

func (a *API) addProduct(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var product model.Product
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&product); err != nil {
		fail(w, 400, "Некорректные данные продукта")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		fail(w, 400, "Некорректные данные продукта")
		return
	}
	created, err := a.fridge.Add(product)
	if err != nil {
		var invalid *service.ValidationError
		if errors.As(err, &invalid) {
			writeJSON(w, 422, map[string]any{"error": invalid.Error(), "fields": invalid.Fields})
			return
		}
		serverError(w, err, "Не удалось сохранить продукт")
		return
	}
	writeJSON(w, 201, created)
}

func (a *API) deleteProduct(w http.ResponseWriter, r *http.Request) {
	if err := a.fridge.Delete(r.PathValue("id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			fail(w, 404, "Продукт уже удалён или не найден")
			return
		}
		serverError(w, err, "Не удалось удалить продукт. Попробуйте ещё раз")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) catalog(w http.ResponseWriter, r *http.Request) {
	catalog, err := a.fridge.Catalog()
	if err != nil {
		serverError(w, err, "Не удалось прочитать каталог")
		return
	}
	writeJSON(w, 200, map[string]any{"catalog": catalog})
}

func (a *API) recipes(w http.ResponseWriter, r *http.Request) {
	recipes, err := a.fridge.Recipes()
	if err != nil {
		serverError(w, err, "Не удалось подобрать рецепты")
		return
	}
	writeJSON(w, 200, map[string]any{"recipes": recipes})
}

func (a *API) allRecipes(w http.ResponseWriter, r *http.Request) {
	recipes, err := a.fridge.AllRecipes()
	if err != nil {
		serverError(w, err, "Не удалось прочитать рецепты")
		return
	}
	writeJSON(w, 200, map[string]any{"recipes": recipes})
}

func (a *API) scan(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, scanner.MaxPhotoBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		fail(w, 400, "Не удалось загрузить фото. Максимум 10 МБ")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("photo")
	if err != nil {
		fail(w, 400, "Выберите фото в JPG или PNG")
		return
	}
	defer file.Close()
	if header.Size > scanner.MaxPhotoBytes {
		fail(w, 413, "Фото слишком большое. Максимум 10 МБ")
		return
	}
	gtin, err := scanner.DecodeGTIN(file)
	if err != nil {
		fail(w, 422, err.Error())
		return
	}
	catalog, err := a.fridge.Catalog()
	if err != nil {
		serverError(w, err, "Не удалось прочитать каталог")
		return
	}
	item, found := catalog[gtin]
	if !found {
		writeJSON(w, 404, map[string]any{"error": "Товар не найден в каталоге", "gtin": gtin})
		return
	}
	writeJSON(w, 200, map[string]any{"gtin": gtin, "name": item.Name, "description": item.Description})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write response: %v", err)
	}
}
func fail(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message})
}
func serverError(w http.ResponseWriter, err error, message string) {
	log.Print(err)
	fail(w, 500, message)
}

func staticFiles(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", 405)
			return
		}
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
			http.Error(w, "Сначала соберите фронтенд: npm --prefix frontend run build", 503)
			return
		}
		files.ServeHTTP(w, r)
	})
}
