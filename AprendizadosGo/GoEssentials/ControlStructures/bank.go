package main

import (
	"fmt"
	//"math"
	"example.com/bank/communication"
	"example.com/bank/fileops"
	"github.com/Pallinder/go-randomdata"
)

const accountBalanceFile = "balance.txt"

func main() {
	var accountBalance, err = fileops.GetFloatFromFile(accountBalanceFile)
	var choice int = 0

	if err != nil {
		fmt.Println("Error!")
		fmt.Println(err)
		fmt.Println("---------")
		//panic("Can't continue")
	}

	fmt.Println("Welcome to BBank!")
	fmt.Println("Reach us 24/7 on: ", randomdata.PhoneNumber())

	for choice != 4 {
		communication.PresentOptions()

		fmt.Scan(&choice)

		//wantsCheckBalance := choice == 1

		switch choice {
		case 1:
			fmt.Printf("Your balance is: %.2f\n", accountBalance)
			fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
		case 2:
			fmt.Print("Deposit ammount:  ")
			var deposit float64
			fmt.Scan(&deposit)
			if deposit <= 0 {
				println("Invalid ammount")
				break
			} else {
				accountBalance += deposit
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
			}
			fmt.Printf("Your deposit was successful")
		case 3:
			fmt.Print("Withdrawal ammount: ")
			var withdrawal float64
			fmt.Scan(&withdrawal)
			if withdrawal <= 0 {
				println("Invalid ammount")
				break
			} else {
				accountBalance -= withdrawal
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
			}
			fmt.Printf("Your withdrawal was successful")
		case 4:
			println("Exiting...")
		default:
			println("Invalid number")
		}
	}
}
