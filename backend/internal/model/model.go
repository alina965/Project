package model

import (
	"regexp"
	"strings"
	"time"
)

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ExpiresAt   string `json:"expiresAt"`
	GTIN        string `json:"gtin,omitempty"`
}

type CatalogItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Recipe struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Minutes     int      `json:"minutes"`
	Ingredients []string `json:"ingredients"`
	Steps       []string `json:"steps"`
}

var gtinPattern = regexp.MustCompile(`^[0-9]{14}$`)

func ValidGTIN(value string) bool { return gtinPattern.MatchString(value) }

func ValidateProduct(p Product) map[string]string {
	fields := map[string]string{}
	if strings.TrimSpace(p.Name) == "" {
		fields["name"] = "Введите название"
	} else if len([]rune(p.Name)) > 120 {
		fields["name"] = "Не более 120 символов"
	}
	if _, err := time.Parse("2006-01-02", p.ExpiresAt); err != nil {
		fields["expiresAt"] = "Укажите корректную дату"
	}
	if len([]rune(p.Description)) > 500 {
		fields["description"] = "Не более 500 символов"
	}
	if p.GTIN != "" && !ValidGTIN(p.GTIN) {
		fields["gtin"] = "GTIN должен содержать 14 цифр"
	}
	return fields
}
