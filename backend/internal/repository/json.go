// Package repository owns JSON file access and serializes changes to packages.
package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"smartfridge/internal/model"
)

var ErrNotFound = errors.New("product not found")

type JSONStore struct {
	mu  sync.Mutex
	dir string
}

func Open(dir string) (*JSONStore, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	store := &JSONStore{dir: absolute}
	if _, err := store.Products(); err != nil {
		return nil, err
	}
	if _, err := store.Catalog(); err != nil {
		return nil, err
	}
	if _, err := store.Recipes(); err != nil {
		return nil, err
	}
	return store, nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err = json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

func (s *JSONStore) readProducts() ([]model.Product, error) {
	path := filepath.Join(s.dir, "products.json")
	products := []model.Product{}
	if err := readJSON(path, &products); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if products == nil {
		products = []model.Product{}
	}
	ids := map[string]bool{}
	for _, p := range products {
		if p.ID == "" || ids[p.ID] || len(model.ValidateProduct(p)) > 0 {
			return nil, fmt.Errorf("invalid package in %s (id %q)", path, p.ID)
		}
		ids[p.ID] = true
	}
	return products, nil
}

// Read on each call: editing a data file takes effect without restarting Go.
func (s *JSONStore) Products() ([]model.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readProducts()
}

func (s *JSONStore) Catalog() (map[string]model.CatalogItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.dir, "catalog.json")
	var catalog map[string]model.CatalogItem
	if err := readJSON(path, &catalog); err != nil {
		return nil, err
	}
	if catalog == nil {
		return nil, fmt.Errorf("%s: expected a JSON object", path)
	}
	for gtin, item := range catalog {
		if !model.ValidGTIN(gtin) || strings.TrimSpace(item.Name) == "" {
			return nil, fmt.Errorf("%s: invalid catalog entry %q", path, gtin)
		}
	}
	return catalog, nil
}

func (s *JSONStore) Recipes() ([]model.Recipe, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.dir, "recipes.json")
	var recipes []model.Recipe
	if err := readJSON(path, &recipes); err != nil {
		return nil, err
	}
	if recipes == nil {
		return nil, fmt.Errorf("%s: expected a JSON array", path)
	}
	ids := map[string]bool{}
	for _, recipe := range recipes {
		if recipe.ID == "" || ids[recipe.ID] || strings.TrimSpace(recipe.Name) == "" || len(recipe.Ingredients) == 0 || len(recipe.Steps) == 0 {
			return nil, fmt.Errorf("%s: invalid recipe %q", path, recipe.ID)
		}
		for _, ingredient := range recipe.Ingredients {
			if strings.TrimSpace(ingredient) == "" {
				return nil, fmt.Errorf("%s: empty ingredient in %q", path, recipe.ID)
			}
		}
		ids[recipe.ID] = true
	}
	return recipes, nil
}

func (s *JSONStore) Add(product model.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if product.ID == "" || len(model.ValidateProduct(product)) > 0 {
		return errors.New("invalid package")
	}
	products, err := s.readProducts()
	if err != nil {
		return err
	}
	for _, p := range products {
		if p.ID == product.ID {
			return errors.New("duplicate package id")
		}
	}
	return s.writeProducts(append(products, product))
}

func (s *JSONStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	products, err := s.readProducts()
	if err != nil {
		return err
	}
	next := make([]model.Product, 0, len(products))
	found := false
	for _, p := range products {
		if p.ID == id {
			found = true
			continue
		}
		next = append(next, p)
	}
	if !found {
		return ErrNotFound
	}
	return s.writeProducts(next)
}

// Write to a sibling temporary file and publish only after a successful sync.
func (s *JSONStore) writeProducts(products []model.Product) error {
	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(s.dir, "products-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(append(data, '\n')); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	if err = os.Rename(file.Name(), filepath.Join(s.dir, "products.json")); err != nil {
		return err
	}
	return nil
}
