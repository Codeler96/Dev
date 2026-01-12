package main

import "fmt"

var radius float64

const pi = 3.14

func area(r float64) float64 {
	return pi * r * r
}
func main() {
	fmt.Print("Enter the radius of a circle:")
	fmt.Scan(&radius)
	fmt.Printf("Area of circle is:%.2f", area(radius))
}
