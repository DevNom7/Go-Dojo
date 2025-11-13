package main // "this file belongs to the 'main' package" (a build unit)
// func defines a function. main() is the entry point the Go runtime calls first.

func main() { // ( ) hold inputs; { } wrap the block of steps to run

	fizz()
	car("GTI", 152000)

	s, p := getStats(3, 4) // call getStats and receive its two return values and assign to s and p
	println("Sum:", s)
	println("Product:", p)
}
