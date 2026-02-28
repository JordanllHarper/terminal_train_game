package main

import (
	"fmt"
	"os"
	"strconv"
)

const (
	moveCursorToTopLeft = ";H"
	clearTermFromCursor = "2J"
	cursorUp            = "A"
	cursorDown          = "B"
	cursorLeft          = "D"
	cursorRight         = "C"
)

func clearTerm() {
	sendEscapeSequence(moveCursorToTopLeft)
	sendEscapeSequence(clearTermFromCursor)
}

func render(state [][]entity) {
	clearTerm()
	for _, row := range state {
		for _, ent := range row {
			fmt.Print(string(ent))
		}
		fmt.Println()
	}
}

func renderMoveCursor(state [][]entity, curX, curY int) {
	clearTerm()
	for _, row := range state {
		for _, ent := range row {
			fmt.Print(string(ent))
		}
		fmt.Println()
	}
	moveCursor(curX, curY)
}

func getCursorPos() (x, y int) {
	fmt.Print("\x1b[6n")
	var b []byte
	buf := make([]byte, 1)
	for {
		_, err := os.Stdin.Read(buf)
		if err != nil {
			panic(err)
		}
		b = append(b, buf[0])
		if buf[0] == 'R' {
			break
		}
	}
	var rows, cols int
	fmt.Sscanf(string(b), "\x1b[%d;%dR", &rows, &cols)
	return cols - 1, rows - 1
}

func moveCursor(x, y int) {
	xStr := ""
	yStr := ""
	if x > -1 {
		xStr = strconv.Itoa(x + 1)
	}
	if y > -1 {
		yStr = strconv.Itoa(y + 1)
	}
	sendEscapeSequence(fmt.Sprintf("%s;%sH", yStr, xStr))
}

func sendEscapeSequence(cmd string) {
	fmt.Printf("\x1b[%s", cmd)
}
