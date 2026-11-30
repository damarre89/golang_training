package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Animal describes the behaviors common to all animals.
type Animal interface {
	Eat()
	Move()
	Speak()
}

type Cow struct{}
type Bird struct{}
type Snake struct{}

func (Cow) Eat()   { fmt.Println("grass") }
func (Cow) Move()  { fmt.Println("walk") }
func (Cow) Speak() { fmt.Println("moo") }

func (Bird) Eat()   { fmt.Println("worms") }
func (Bird) Move()  { fmt.Println("fly") }
func (Bird) Speak() { fmt.Println("peep") }

func (Snake) Eat()   { fmt.Println("mice") }
func (Snake) Move()  { fmt.Println("slither") }
func (Snake) Speak() { fmt.Println("hsss") }

func main() {
	animals := make(map[string]Animal)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return // EOF (e.g. Ctrl+D)
		}

		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			fmt.Println("Invalid command: expected 3 words")
			continue
		}

		cmd, name, arg := fields[0], fields[1], fields[2]

		switch cmd {
		case "newanimal":
			if _, exists := animals[name]; exists {
				fmt.Println("An animal with that name already exists")
				continue
			}
			var a Animal
			switch arg {
			case "cow":
				a = Cow{}
			case "bird":
				a = Bird{}
			case "snake":
				a = Snake{}
			default:
				fmt.Println("Unknown animal type: must be cow, bird, or snake")
				continue
			}
			animals[name] = a
			fmt.Println("Created it!")

		case "query":
			a, ok := animals[name]
			if !ok {
				fmt.Println("No animal with that name")
				continue
			}
			switch arg {
			case "eat":
				a.Eat()
			case "move":
				a.Move()
			case "speak":
				a.Speak()
			default:
				fmt.Println("Unknown query: must be eat, move, or speak")
			}

		default:
			fmt.Println("Unknown command: use newanimal or query")
		}
	}
}
