package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil || len(data) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	input := string(data)

	if input[len(input)-1] != '\n' {
		fmt.Println("Not a quad function")
		return
	}

	lines := strings.Split(input[:len(input)-1], "\n")
	height := len(lines)
	width := len(lines[0])

	for _, line := range lines {
		if len(line) != width {
			fmt.Println("Not a quad function")
			return
		}
	}

	matches := []string{}

	checkQuad("quadA", width, height, input, 'o', 'o', 'o', 'o', '-', '|', &matches)
	checkQuad("quadB", width, height, input, '/', '\\', '\\', '/', '*', '*', &matches)
	checkQuad("quadC", width, height, input, 'A', 'C', 'A', 'C', 'B', 'B', &matches)
	checkQuad("quadD", width, height, input, 'A', 'A', 'C', 'C', 'B', 'B', &matches)
	checkQuad("quadE", width, height, input, 'A', 'C', 'C', 'A', 'B', 'B', &matches)

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
		return
	}
	fmt.Println(strings.Join(matches, " || "))
}

func checkQuad(name string, width, height int, input string, tl, tr, bl, br, h, v rune, matches *[]string) {
	generated := generateQuad(width, height, tl, tr, bl, br, h, v)

	if generated == input {
		result := fmt.Sprintf("[%s] [%d] [%d]", name, width, height)
		*matches = append(*matches, result)
	}
}

func generateQuad(width, height int, tl, tr, bl, br, h, v rune) string {
	result := ""
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if x == 0 && y == 0 {
				result += string(tl)
			} else if x == width-1 && y == 0 {
				result += string(tr)
			} else if x == 0 && y == height-1 {
				result += string(bl)
			} else if x == width-1 && y == height-1 {
				result += string(br)
			} else if y == 0 || y == height-1 {
				result += string(h)
			} else if x == 0 || x == width-1 {
				result += string(v)
			} else {
				result += " "
			}
		}
		result += "\n"
	}
	return result
}
