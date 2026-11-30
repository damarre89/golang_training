package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Animal struct {
	food       string
	locomotion string
	noise      string
}

func (a Animal) Eat()   { fmt.Println(a.food) }
func (a Animal) Move()  { fmt.Println(a.locomotion) }
func (a Animal) Speak() { fmt.Println(a.noise) }

func main() {
	animals := map[string]Animal{
		"cow":   {food: "grass", locomotion: "walk", noise: "moo"},
		"bird":  {food: "worms", locomotion: "fly", noise: "peep"},
		"snake": {food: "mice", locomotion: "slither", noise: "hsss"},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			// EOF (Ctrl-D) or read error: exit instead of spinning forever.
			fmt.Println()
			return
		}

		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 {
			fmt.Println("Invalid request: expected '<animal> <eat|move|speak>'")
			continue
		}

		animal, ok := animals[strings.ToLower(fields[0])]
		if !ok {
			fmt.Println("Unknown animal: use cow, bird, or snake")
			continue
		}

		switch strings.ToLower(fields[1]) {
		case "eat":
			animal.Eat()
		case "move":
			animal.Move()
		case "speak":
			animal.Speak()
		default:
			fmt.Println("Unknown request: use eat, move, or speak")
		}
	}
}
