package main

import "fmt"

func main() {
	for i := 1; i <= 10; i++{
		summ := 5 * i
		fmt.Printf("5 x %v = %v\n", i, summ)
	}
	
}