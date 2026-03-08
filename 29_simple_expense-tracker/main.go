package main

import "fmt"

type Expense struct{
	Title string
	Amount int
}

func addExpense(expenses []Expense) []Expense{
	var title string
	var amount int

	fmt.Println("Enter the title")
	fmt.Scanln(&title)


	fmt.Println("Enter expense amount")
	fmt.Scanln(&amount)

	expense := Expense{
		Title: title,
		Amount : amount,
	}

	return append(expenses, expense)
}

func showSummary(expenses []Expense){
	total := 0

	fmt.Println("\nExpense Summary")

	for i, e := range expenses {
		fmt.Printf("%d. %s - NPR %d\n", i+1, e.Title, e.Amount)
		total += e.Amount
	}

	if len(expenses) > 0{
		avg := total/ len(expenses)
		fmt.Println("----------------------")
        fmt.Println("Total:", total)
        fmt.Println("Average:", avg)
    } else {
        fmt.Println("No expenses added yet.")
    }
}


func main(){
	var expenses []Expense
	var choice int

	for{
		fmt.Println("\n1. Add expense")
        fmt.Println("2. View summary")
        fmt.Println("3. Exit")
        fmt.Print("Choose an option: ")

		fmt.Scanln(&choice)

		switch choice {
		case 1: 
			expenses = addExpense(expenses)
		case 2: 
			showSummary(expenses)
		case 3:
			return
		default: 
			fmt.Println("Invalid choice")
		}
	}
}