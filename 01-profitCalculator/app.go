package main

import "fmt"

func main (){
	var revenue, expenses, taxRate float64

	fmt.Print("Whats your revenue: ")
	fmt.Scan(&revenue)
	fmt.Print("Whats your expenses: ")
	fmt.Scan(&expenses)
	fmt.Print("Whats your taxRate: ")
	fmt.Scan(&taxRate)

	earningsBeforeTax := revenue - expenses
	earningsAfterTax := earningsBeforeTax - (earningsBeforeTax * (taxRate/100))
	ratio := earningsBeforeTax / earningsAfterTax

	fmt.Println("earningsBeforeTax", earningsBeforeTax)
	fmt.Println("earningsAfterTax", earningsAfterTax)
	fmt.Println("ratio", ratio)
}