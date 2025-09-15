package main

import "fmt"

func main() {
	fmt.Println(ConcatAny(42, "Hello", 3, "World"))
	fmt.Println(ConcatAny("Go", "Lang", 2025))
	fmt.Println(ConcatAny())
}

func ConcatAny(args ...interface{}) string {
	result := ""
	for i, v := range args {
		result += fmt.Sprint(v)
		if i < len(args)-1 {
			result += "\n"
		}
	}
	return result
}
