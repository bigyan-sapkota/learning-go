package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main(){
	fmt.Println("Switch and case in golang")

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	diceNumber := r.Intn(6) + 1

	fmt.Println("Dice Number: ", diceNumber)

	switch diceNumber{
	case 1: 
		fmt.Println("Dice value is 1 and you can open")
	case 2: 
		fmt.Println("Dice value is 2")
	case 3: 
		fmt.Println("Dice value is 3")
		fallthrough
	case 4: 
		fmt.Println("Dice value is 4")
		fallthrough
	case 5: 
		fmt.Println("Dice value is 5")
	case 6: 
		fmt.Println("You can move to 6 spot and roll the dice again.")
	}
}