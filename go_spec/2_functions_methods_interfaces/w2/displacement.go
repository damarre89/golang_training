package main

import (
	"fmt"
)

// GenDisplaceFn returns a closure that computes displacement
// s = ½·a·t² + vo·t + so for the captured a, vo, so.
func GenDisplaceFn(a, vo, so float64) func(float64) float64 {
	return func(t float64) float64 {
		return 0.5*a*t*t + vo*t + so
	}
}

func main() {
	var a, vo, so, t float64

	fmt.Print("Enter acceleration: ")
	if _, err := fmt.Scan(&a); err != nil {
		fmt.Println("Invalid acceleration:", err)
		return
	}

	fmt.Print("Enter initial velocity: ")
	if _, err := fmt.Scan(&vo); err != nil {
		fmt.Println("Invalid initial velocity:", err)
		return
	}

	fmt.Print("Enter initial displacement: ")
	if _, err := fmt.Scan(&so); err != nil {
		fmt.Println("Invalid initial displacement:", err)
		return
	}

	fn := GenDisplaceFn(a, vo, so)

	fmt.Print("Enter time: ")
	if _, err := fmt.Scan(&t); err != nil {
		fmt.Println("Invalid time:", err)
		return
	}

	fmt.Printf("Displacement after %v seconds: %v\n", t, fn(t))
}
