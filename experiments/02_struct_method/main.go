package main

import "fmt"

// go mod init 02_struct_method/main.go

type Counter struct {
	Value int
}

// Incrementa Value en la instancia original usando puntero (*Counter).
func (p *Counter) Add(n int) {
	p.Value += n
}

func main() {
	c := Counter{Value: 10}
	c.Add(5)

	fmt.Println(c.Value) // 15
}
