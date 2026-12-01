package main

import (
	"fmt"
	//"math"
	"os"
	//"strconv"
	"errors"
)

func main() {

	Revenue, err := getUserInput("Revenue: ")
	TaxRate, err2 := getUserInput("Tax rate: ")
	Expenses, err3 := getUserInput("Expenses: ")

	if err != nil || err2 != nil || err3 != nil {
		fmt.Println(err)
		return
	}

	EBT, Profit, Ratio := calculateFinancials(Revenue, Expenses, TaxRate)

	storeResults(EBT, Profit, Ratio)

	fmt.Printf("EBT : %.2f, Profit: %.2f, Ratio : %.2f\n", EBT, Profit, Ratio)
}

func calculateFinancials(Revenue, Expenses, TaxRate float64) (EBT float64, Profit float64, Ratio float64) {
	EBT = Revenue - Expenses
	Profit = EBT * (1 - TaxRate/100)
	Ratio = EBT / Profit
	return EBT, Profit, Ratio
}

func getUserInput(infoText string) (float64, error) {
	var userInput float64
	fmt.Print(infoText)
	fmt.Scan(&userInput)

	if userInput <= 0 {
		return 0, errors.New("invalid value")
	}
	return userInput, nil
}

func storeResults(ebt, profit, ratio float64) {
	results := fmt.Sprintf("EBT: %.2f\nProfit: %.2f\nRatio: %.2f\n", ebt, profit, ratio)
	os.WriteFile("results.txt", []byte(results), 0644)
}
