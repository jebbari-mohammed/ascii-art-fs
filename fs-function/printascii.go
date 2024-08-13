package fs

import (
	"fmt"
	"strings"
)

func PrintAscii(input string, table [][]string) {
	inputSplit := strings.Split(input, "\\n")
	for _, str := range inputSplit {
		for _, char := range str {
			if int(char) > 126 || int(char) < 32 {
				fmt.Println("invalid input")
				return
			}
		}
	}
	var allNewLine bool

	for i := 0; i < len(inputSplit); i++ {
		if inputSplit[i] != "" {
			allNewLine = true
		}
		
	}
	if !allNewLine {
			inputSplit = inputSplit[1:]
		}

	for _, str := range inputSplit {
		if str == "" {
			fmt.Println()
			continue
		}
		for i := 0; i < 8; i++ {
			for _, char := range str {
				fmt.Print(table[int(char)-32][i])
			}
			fmt.Println()
		}
	}
}
