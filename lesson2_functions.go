package main

import "fmt"

// Функция, которая НЕ изменяет значение (передача по значению)
func changeValue(x int) {
	x = 100
	fmt.Printf("Внутри changeValue: x = %d\n", x)
}

// Функция, которая изменяет значение (передача по указателю)
func changeValueByPointer(x *int) {
	*x = 100
	fmt.Printf("Внутри changeValueByPointer: *x = %d\n", *x)
}

// Функция, которая возвращает указатель
func createPointer(value int) *int {
	return &value
}

func main() {
	fmt.Println("=== Урок 2: Указатели в функциях ===\n")

	// Пример 1: Передача по значению
	fmt.Println("Пример 1: Передача по значению")
	num := 42
	fmt.Printf("До вызова функции: num = %d\n", num)
	changeValue(num)
	fmt.Printf("После вызова функции: num = %d\n", num)
	fmt.Println("(Значение не изменилось, так как передали копию)\n")

	// Пример 2: Передача по указателю
	fmt.Println("Пример 2: Передача по указателю")
	num2 := 42
	fmt.Printf("До вызова функции: num2 = %d\n", num2)
	changeValueByPointer(&num2)
	fmt.Printf("После вызова функции: num2 = %d\n", num2)
	fmt.Println("(Значение изменилось, так как передали указатель)\n")

	// Пример 3: Возврат указателя
	fmt.Println("Пример 3: Возврат указателя из функции")
	p := createPointer(999)
	fmt.Printf("Указатель p: %p\n", p)
	fmt.Printf("Значение *p: %d\n", *p)

	// Пример 4: Слайсы и указатели
	fmt.Println("\nПример 4: Слайсы всегда передаются по ссылке")
	numbers := []int{1, 2, 3}
	fmt.Printf("До изменения: %v\n", numbers)
	modifySlice(numbers)
	fmt.Printf("После изменения: %v\n", numbers)
	fmt.Println("(Слайсы изменяются, так как они содержат указатель на массив)")
}

func modifySlice(s []int) {
	s[0] = 999
}
