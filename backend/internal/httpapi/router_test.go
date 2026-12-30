package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"smartfridge/internal/model"
	"smartfridge/internal/repository"
	"smartfridge/internal/service"
)

func setup(t *testing.T) (http.Handler, string) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"catalog.json", "recipes.json"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return handler(t, dir), dir
}
func handler(t *testing.T, dir string) http.Handler {
	t.Helper()
	store, err := repository.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return time.Date(2026, 12, 16, 12, 0, 0, 0, time.Local) }
	return New(service.New(store, clock), t.TempDir())
}
func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}
func add(t *testing.T, h http.Handler, name, date string) model.Product {
	t.Helper()
	data, _ := json.Marshal(model.Product{Name: name, ExpiresAt: date})
	w := request(h, "POST", "/api/products", string(data))
	if w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var p model.Product
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}
func products(t *testing.T, h http.Handler) []model.Product {
	t.Helper()
	w := request(h, "GET", "/api/products", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var data struct {
		Products []model.Product `json:"products"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	return data.Products
}
func TestPackagesPersistAndSort(t *testing.T) {
	h, dir := setup(t)
	expired := add(t, h, "Молоко", "2026-12-15")
	fresh := add(t, h, "Молоко", "2026-12-20")
	today := add(t, h, "Яйца", "2026-12-16")
	if expired.ID == fresh.ID {
		t.Fatal("package IDs must differ")
	}
	restored := handler(t, dir)
	got := products(t, restored)
	if len(got) != 3 || got[0].ID != today.ID || got[1].ID != fresh.ID || got[2].ID != expired.ID {
		t.Fatal(got)
	}
	w := request(restored, "DELETE", "/api/products/"+fresh.ID, "")
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
	if len(products(t, handler(t, dir))) != 2 {
		t.Fatal("delete did not persist")
	}
	if w := request(h, "DELETE", "/api/products/"+fresh.ID, ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
func TestRecipesIgnoreExpiredAndMatchToday(t *testing.T) {
	h, _ := setup(t)
	add(t, h, " МУКА ", "2026-12-20")
	add(t, h, "яйца", "2026-12-16")
	add(t, h, "Молоко", "2026-12-15")
	if w := request(h, "GET", "/api/recipes", ""); strings.Contains(w.Body.String(), "pancakes") {
		t.Fatal("expired milk matched")
	}
	milk := add(t, h, "мОлОкО", "2026-12-16")
	if w := request(h, "GET", "/api/recipes", ""); !strings.Contains(w.Body.String(), "pancakes") {
		t.Fatal(w.Body.String())
	}
	request(h, "DELETE", "/api/products/"+milk.ID, "")
	if w := request(h, "GET", "/api/recipes", ""); strings.Contains(w.Body.String(), "pancakes") {
		t.Fatal("deleted milk matched")
	}
}
func TestFilesAreReadThroughAPIWithoutRestart(t *testing.T) {
	h, dir := setup(t)
	stock := `[{"id":"from-file","name":"Молоко","description":"Из файла","expiresAt":"2026-12-20"}]`
	if err := os.WriteFile(filepath.Join(dir, "products.json"), []byte(stock), 0600); err != nil {
		t.Fatal(err)
	}
	if p := products(t, h); len(p) != 1 || p[0].ID != "from-file" {
		t.Fatal(p)
	}
	catalog := `{"04600605019351":{"name":"Йогурт из JSON","description":"Карточка"}}`
	if err := os.WriteFile(filepath.Join(dir, "catalog.json"), []byte(catalog), 0600); err != nil {
		t.Fatal(err)
	}
	if w := request(h, "GET", "/api/catalog", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Йогурт из JSON") {
		t.Fatal(w.Code, w.Body.String())
	}
	recipe := `[{"id":"milk-only","name":"Пример из JSON","ingredients":["молоко"],"steps":["Налейте молоко"]}]`
	if err := os.WriteFile(filepath.Join(dir, "recipes.json"), []byte(recipe), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/recipes", "/api/recipes/all"} {
		if w := request(h, "GET", path, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "milk-only") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
func TestValidationAndCorruptFileCannotBeOverwritten(t *testing.T) {
	h, dir := setup(t)
	for _, body := range []string{`{"name":" ","expiresAt":"2026-12-20"}`, `{"name":"Яйца","expiresAt":"2026-02-30"}`, `{"name":"Молоко","expiresAt":"2026-12-20","gtin":"123"}`} {
		if w := request(h, "POST", "/api/products", body); w.Code != 422 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if w := request(h, "POST", "/api/products", `{} {}`); w.Code != 400 {
		t.Fatal(w.Code)
	}
	p := add(t, h, "Яйца", "2026-12-20")
	corrupt := []byte("broken json")
	if err := os.WriteFile(filepath.Join(dir, "products.json"), corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	for _, req := range [][3]string{{"GET", "/api/products", ""}, {"POST", "/api/products", `{"name":"Молоко","expiresAt":"2026-12-20"}`}, {"DELETE", "/api/products/" + p.ID, ""}} {
		if w := request(h, req[0], req[1], req[2]); w.Code != 500 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "products.json"))
	if err != nil || !bytes.Equal(data, corrupt) {
		t.Fatal("corrupt data overwritten", err)
	}
	if _, err := repository.Open(dir); err == nil {
		t.Fatal("startup accepted broken JSON")
	}
}
func TestConcurrentAddsDoNotLoseUpdates(t *testing.T) {
	h, _ := setup(t)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := request(h, "POST", "/api/products", `{"name":"Яйца","expiresAt":"2026-12-20"}`)
			if w.Code != 201 {
				t.Errorf("%d %s", w.Code, w.Body.String())
			}
		}()
	}
	wg.Wait()
	if len(products(t, h)) != 10 {
		t.Fatal("lost packages")
	}
}
func upload(h http.Handler, data []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreateFormFile("photo", "code.jpg")
	_, _ = part.Write(data)
	_ = writer.Close()
	r := httptest.NewRequest("POST", "/api/scan", &body)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestScanUsesCatalogFromFileAndDoesNotSave(t *testing.T) {
	h, dir := setup(t)
	data, err := os.ReadFile("../../testdata/dairy-marking.jpg")
	if err != nil {
		t.Fatal(err)
	}
	w := upload(h, data)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"gtin":"04600605019351"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(products(t, h)) != 0 {
		t.Fatal("scan saved a package")
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.json"), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	w = upload(h, data)
	if w.Code != 404 || !strings.Contains(w.Body.String(), `"gtin":"04600605019351"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := upload(h, []byte("not image")); w.Code != 422 {
		t.Fatal(w.Code)
	}
}
