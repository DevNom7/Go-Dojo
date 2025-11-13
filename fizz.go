package main

import "fmt"

func fizz() {

	var num1, range1 int
	// Ask user for first number to start with
	fmt.Println("Enter the first number: ")
	fmt.Scanln(&num1)

	//ask user for the range of number they want to check
	fmt.Println("Enter the range of numbers to check: ")
	fmt.Scanln(&range1)

	//for each number in that range check if divisible by 2 and 6
	for i := num1; i <= range1; i++ {
		//if divisible by both print fizzbuzz
		if i%2 == 00 && i%6 == 0 {
			fmt.Println("fizzbuzz")
			//if divisible by 2 print fizz
		} else if i%2 == 0 {
			fmt.Println("fizz")
			//if divisible by 6 print buzz
		} else if i%6 == 0 {
			fmt.Println("buzz")
		} else {
			fmt.Println(i)
		}
	}

	//print the results and make user press enter before programe ends
	fmt.Println("\nPress Enter to exit...")
	fmt.Scanln()
}
