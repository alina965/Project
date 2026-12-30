// Package service contains validation, expiry ordering and ingredient matching.
package service

import (
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"smartfridge/internal/model"
)

type Repository interface {
	Products() ([]model.Product, error)
	Catalog() (map[string]model.CatalogItem, error)
	Recipes() ([]model.Recipe, error)
	Add(model.Product) error
	Delete(string) error
}

type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "Проверьте поля формы" }

type Fridge struct {
	store Repository
	now   func() time.Time
}

func New(store Repository, now func() time.Time) *Fridge {
	if now == nil {
		now = time.Now
	}
	return &Fridge{store: store, now: now}
}

func (f *Fridge) Products() ([]model.Product, string, error) {
	today := f.now().Format("2006-01-02")
	products, err := f.store.Products()
	if err != nil {
		return nil, today, err
	}
	sort.SliceStable(products, func(i, j int) bool {
		ei, ej := products[i].ExpiresAt < today, products[j].ExpiresAt < today
		if ei != ej {
			return !ei
		}
		return products[i].ExpiresAt < products[j].ExpiresAt
	})
	return products, today, nil
}

func (f *Fridge) Add(product model.Product) (model.Product, error) {
	product.Name = strings.TrimSpace(product.Name)
	product.Description = strings.TrimSpace(product.Description)
	if fields := model.ValidateProduct(product); len(fields) > 0 {
		return model.Product{}, &ValidationError{Fields: fields}
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return model.Product{}, err
	}
	product.ID = hex.EncodeToString(id)
	if err := f.store.Add(product); err != nil {
		return model.Product{}, err
	}
	return product, nil
}

func (f *Fridge) Delete(id string) error                         { return f.store.Delete(id) }
func (f *Fridge) Catalog() (map[string]model.CatalogItem, error) { return f.store.Catalog() }
func (f *Fridge) AllRecipes() ([]model.Recipe, error)            { return f.store.Recipes() }

func (f *Fridge) Recipes() ([]model.Recipe, error) {
	products, err := f.store.Products()
	if err != nil {
		return nil, err
	}
	recipes, err := f.store.Recipes()
	if err != nil {
		return nil, err
	}
	available := map[string]bool{}
	today := f.now().Format("2006-01-02")
	for _, p := range products {
		if p.ExpiresAt >= today {
			available[normalize(p.Name)] = true
		}
	}
	matched := []model.Recipe{}
	for _, recipe := range recipes {
		all := true
		for _, ingredient := range recipe.Ingredients {
			if !available[normalize(ingredient)] {
				all = false
				break
			}
		}
		if all {
			matched = append(matched, recipe)
		}
	}
	return matched, nil
}
func normalize(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
