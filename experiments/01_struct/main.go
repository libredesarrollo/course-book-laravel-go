package main

import (
	"encoding/json"
	"fmt"
)

// SIN COPILAR
// go.mod no es el archivo compilado; es un archivo de texto plano que define el
// nombre del módulo, la versión de Go y sus dependencias
// (equivalente al Cargo.toml en Rust o al composer.json en PHP).

// go mod init 01_struct.go

// go run .

// COMPILADO
// go build -o NAME

type StoreCategory struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

func main() {
	// Crear el struct
	cat := StoreCategory{
		Title: "Desarrollo Web",
		Slug:  "desarrollo-web",
	}
	fmt.Println(cat.Title, cat.Slug)

	// Pasar a JSON
	data, _ := json.Marshal(cat)
	fmt.Println(string(data))

	// Leer desde JSON
	var fromJSON StoreCategory
	_ = json.Unmarshal([]byte(`{"title":"Go","slug":"go"}`), &fromJSON)
	fmt.Println(fromJSON.Title)
}
