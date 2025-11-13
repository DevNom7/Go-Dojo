// Multiple return function in go is a function that can return more than 1 value

package main // package for main program brings together all files in the folder

func getStats(a, b int) (int, int) {
	sum := a + b
	product := a * b // product is an int determined by multiplying a and b and by go's type inference
	return sum, product
}
