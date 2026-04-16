package main

import "fmt"

func main() {
	числа := [5]int{1, 2, 3, 4, 5}
	четные := []int{}
	for _, num := range числа{
		if(num % 2 == 0){
			четные = append(четные, num) 
		}
	}
	fmt.Println(четные)
}


