package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type name struct {
	fname string
	lname string
}

func main() {
	fmt.Println("Prompt file to read")
	readerStdIn := bufio.NewReader(os.Stdin)
	sFilename, _ := readerStdIn.ReadString('\n')
	sFilename, _ = strings.CutSuffix(sFilename, "\n")

	file, err := os.Open(sFilename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	slPeople := make([]name, 0)

	for scanner.Scan() {
		sCompleteLine := scanner.Text()
		arrNames := strings.Fields(sCompleteLine)
		var person name
		person.fname = arrNames[0]
		person.lname = arrNames[1]
		slPeople = append(slPeople, person)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for _, p := range slPeople {
		fmt.Printf("%s %s\n", p.fname, p.lname)
	}
}
