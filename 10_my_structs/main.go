package main

import "fmt"

func main()  {
	fmt.Println("Structs in golang")

	// no inheritance in golang

	bigyan := User{"Bigyan Sapkota", "bigyan@go.dev", true, 16}
	fmt.Println(bigyan)
	fmt.Printf("Bigyan's details are : %+v\n", bigyan)
	fmt.Printf("Name is: %v and Email is : %v", bigyan.Name, bigyan.Email)
	
}

type User struct {
	Name string
	Email string
	Status bool
	Age int
}