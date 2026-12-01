package communication

import "fmt"

func PresentOptions() {
	fmt.Println("What action would you like to realize?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Withdraw money")
	fmt.Println("4. Exit")
}