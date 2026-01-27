package pkg

import "fmt"

func PrintAscii(str string, banner map[rune][]string) {
	for i := 0; i < 8; i++ {
		for _, char := range str {
			fmt.Print(banner[rune(char)][i])
		}
		fmt.Println()
	}
}