package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	mMap := make(map[string]string)
	var sName string
	var sAddr string
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Name?")
	fmt.Scanln(sName)
	sName, _ = reader.ReadString('\n')
	fmt.Println("Address?")
	sAddr, _ = reader.ReadString('\n')

	sName, _ = strings.CutSuffix(sName, "\n")
	sAddr, _ = strings.CutSuffix(sAddr, "\n")

	mMap["name"] = sName
	mMap["address"] = sAddr

	arrB, _ := json.Marshal(mMap)
	fmt.Println(string(arrB))
}
