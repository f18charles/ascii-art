package main

import (
	"os"
	"fmt"
	ap "acii_art/pkg"
)
func main(){
	input := os.Args[1]
	if input == "" {
		return
	}
	if input == "\n" {
		fmt.Println()
		return
	}
	fmt.Printf(" %v\n", input)
	banner := ap.LoadBanner("../standard.txt")
	ap.PrintAcii(input, banner)

}