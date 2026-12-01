package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/aaronland/go-ucd/v17"
	"golang.org/x/text/unicode/runenames"
)

func main() {
	if len(os.Args) > 1 {
		handleStr(strings.Join(os.Args[1:], " "))
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		handleStr(scanner.Text())
	}
}

func handleStr(str string) {
	for i, rune := range str {
		fmt.Println("       rune:", string(rune))
		fmt.Println("        ord:", rune)
		fmt.Println("byte length:", utf8.RuneLen(rune))
		fmt.Println("       name:", runeName(rune))

		if i < len(str)-1 {
			fmt.Println()
		}
	}
}

func runeName(r rune) string {
	name := ucd.Name(string(r)).Name
	if name == "" {
		return runenames.Name(r)
	}
	return name
}
