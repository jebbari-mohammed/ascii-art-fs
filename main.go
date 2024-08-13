package main

import (
	"fmt"
	"os"

	"fs/fs-function"
)

func main() {
	args := os.Args[1:]
	if len(args) > 2 || len(args) == 0 {
		fmt.Println("Usage: go run . [STRING] [BANNER]\n\nEX: go run . something standard")
		return
	}

	input := args[0]
	Banner := "standard"
	if len(args) == 2 {
		Banner = args[1]
	}
	if Banner != "standard" && Banner != "thinkertoy" && Banner != "shadow" {
		fmt.Println("Invalid Banner !!!")
		return
	}

	var table [][]string
	var err error

	switch Banner {
	case "standard":
		table, err = fs.PutInTable("Banner/standard.txt")
	case "shadow":
		table, err = fs.PutInTable("Banner/shadow.txt")
	case "thinkertoy":
		table, err = fs.PutInTableT("Banner/thinkertoy.txt")
	}

	if err != nil {
		fmt.Println(err)
		return
	}

	fs.PrintAscii(input, table)
}
