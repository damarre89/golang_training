package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("Enter a float nr")
	var sInput string
	fmt.Scanf("%s", &sInput)
	var fInput, _ = strconv.ParseFloat(sInput, 64)
	fmt.Println(int(fInput))
}
