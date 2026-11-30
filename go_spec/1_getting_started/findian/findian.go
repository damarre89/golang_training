package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Enter a string")
	var sInput string
	bFound := false
	fmt.Scanf("%s", &sInput)
	sInput = strings.ToLower(sInput)
	if strings.HasPrefix(sInput, "i") {
		if strings.HasSuffix(sInput, "n") {
			if strings.Contains(sInput, "a") {
				bFound = true
			}
		}
	}
	if bFound {
		fmt.Println("Found!")
	} else {
		fmt.Println("Not Found!")
	}
}
