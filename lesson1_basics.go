package main

import "fmt"

func main() {
	fmt.Println("=== Урок 1: Основы указателей ===\n")

	// Обычная переменная
	x := 42
	fmt.Printf("Значение x: %d\n", x)
	fmt.Printf("Адрес x в памяти: %p\n", &x)

	// Создаем указатель на x
	var p *int = &x
	fmt.Printf("\nУказатель p указывает на адрес: %p\n", p)
	fmt.Printf("Значение по указателю p: %d\n", *p)

	// Изменяем значение через указатель
	*p = 100
	fmt.Printf("\nПосле изменения через указатель:\n")
	fmt.Printf("Значение x: %d\n", x)
	fmt.Printf("Значение *p: %d\n", *p)

	// Создаем новый указатель через new()
	p2 := new(int)
	fmt.Printf("\nНовый указатель p2: %p\n", p2)
	fmt.Printf("Значение по умолчанию: %d\n", *p2)
	*p2 = 200
	fmt.Printf("После присваивания: %d\n", *p2)

	// Нулевой указатель
	var p3 *int
	fmt.Printf("\nНулевой указатель p3: %p\n", p3)
	if p3 == nil {
		fmt.Println("p3 равен nil - это нулевой указатель")
	}
}
