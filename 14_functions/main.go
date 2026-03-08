package main

import "fmt"

func main(){
	fmt.Println("Welcome to functions in golang")
	greet("Bigyan")
	greeterTwo()

	result := add(1, 2)
	fmt.Println("Result is: ", result)

	proResult, myMsg := proAdder(2,5,8,7)
	fmt.Println(proResult, myMsg)
}

func add(num1 int, num2 int) int{
	return num1 + num2;
}

func proAdder(values ...int) (int, string){
	total := 0

	for _, value := range values{
		total += value
	}

	return total, "hi pro result function"
}


func greeterTwo(){
	fmt.Println("Another method")
}

func greet(name string){
	fmt.Println("Namaste", name)
}