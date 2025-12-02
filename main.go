// L1.14 — определение типа переменной в runtime
package main

import "fmt"

// detectType определяет тип значения
func detectType(v interface{}) string {
	switch v.(type) {
	case int:
		return "int"
	case string:
		return "string"
	case bool:
		return "bool"
	// здесь перечисляем несколько вариантов каналов
	case chan int, chan string, chan bool, chan struct{}:
		return "chan"
	default:
		return "unknown"
	}
}

func main() {
	// примеры значений разных типов
	values := []interface{}{
		42,
		"hello",
		true,
		make(chan int),
		3.14,
	}

	for _, v := range values {
		fmt.Printf("value=%v, type=%s\n", v, detectType(v))
	}
}
