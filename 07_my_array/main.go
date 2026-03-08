package main

import "fmt"

func main()  {
	fmt.Println("Welcome to array in golangs")

	var fruitList [4]string;
	fruitList[0] = "mango"
	fruitList[1] = "orange"
	fruitList[3] = "apple"

	fmt.Println("Fruit list is : ", fruitList)
	fmt.Println("Fruit list is : ", len(fruitList))	

	var vegList = [3]string{"potato", "beans", "mushroom"}
	fmt.Printf("Vegy List is : ", vegList)
}