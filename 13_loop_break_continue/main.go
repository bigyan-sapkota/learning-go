package main

import "fmt"

func main(){
	fmt.Println("Welcome to loops in golang")

	days := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Saturday"}

	fmt.Println(days)

	// for d:=0; d<len(days); d++{
	// 	fmt.Println(days[d])
	// }

	// for i := range days{
	// 	fmt.Println(days[i])
	// }

	// for index, day := range days{
	// 	fmt.Printf("%v.%v\n", index + 1, day)
	// }

	rogueValue := 1

	for rogueValue < 10 {

		if rogueValue == 2 {
			goto lco
		}

		if rogueValue == 5{
			rogueValue++
			break
		}

		fmt.Println("Value is : ", rogueValue)
		rogueValue++
	}

	lco:
		fmt.Println("Jumping at sapkotabigyan.com.np")
}