package main

import (
	"errors"
	"fmt"
)

type Product struct {
	Name  string
	Price float64
}

// Modifica el Price original usando un puntero (*Product).
// Devuelve el nuevo precio y un error si el porcentaje no es válido.
// func applyDiscount(p Product, percent float64) (float64, error) {
func applyDiscount(p *Product, percent float64) (float64, error) {
	if percent < 0 || percent > 100 {
		return 0, errors.New("el descuento debe estar entre 0 y 100")
	}

	p.Price = p.Price - (p.Price * percent / 100)
	return p.Price, nil
}

func main() {
	// Creamos el struct y tomamos su dirección en memoria con &
	// item := Product{Name: "Curso Go", Price: 50.0}
	item := &Product{Name: "Curso Go", Price: 50.0}

	finalPrice, err := applyDiscount(item, 20)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// item.Price quedó actualizado a 40.0 porque pasamos el puntero
	fmt.Printf("%s -> Precio final: %.2f (en struct: %.2f)\n", item.Name, finalPrice, item.Price)
}
