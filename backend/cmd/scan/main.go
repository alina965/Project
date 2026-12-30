package main

import (
	"fmt"
	"log"
	"os"
	"smartfridge/internal/scanner"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Использование: go run ./cmd/scan path/to/photo.jpg")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	gtin, err := scanner.DecodeGTIN(file)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(gtin)
}
