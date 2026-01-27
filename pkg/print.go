package pkg

import "fmt"

func PrintAscii(str string, banner map[rune][]string) {
	if str == "\n" {
		fmt.Println()
	}
	for i := 0; i < 8; i++ {
		for _, char := range str {
			if char == '\n' {
				continue
			}
			fmt.Print(banner[rune(char)][i])
		}
		fmt.Println()
	}
}