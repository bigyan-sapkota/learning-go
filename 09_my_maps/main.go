package main

import "fmt"

func main(){
	fmt.Println("Maps in golang")

	languages := make(map[string]string)

	languages["JS"] = "Javascript"
	languages["rb"] = "Ruby"
	languages["py"] = "python"

	fmt.Println("List of languages is : ", languages)
	fmt.Println("Js shorts for: ", languages["JS"])

	delete(languages, "rb")

	fmt.Println("List of languages is : ", languages)

	// loops are interesting in golang

	for key , value := range languages{
		fmt.Printf("For key %v, value is %v\n", key, value)
	}
}