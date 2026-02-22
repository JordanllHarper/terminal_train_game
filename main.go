package main

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

type entity rune
type cursorPos struct {
	row, col int
}

const (
	ground   entity = '.'
	mountain entity = 'X'
)

func main() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	rows, cols := 10, 10

	mapState := make([][]entity, cols)
	for i := range mapState {
		mapState[i] = make([]entity, rows)
	}
	for i, row := range mapState {
		for j := range row {
			mapState[i][j] = ground
		}
	}
	mapState[5][4] = mountain
	mapState[5][5] = mountain
	mapState[6][4] = mountain
	mapState[6][5] = mountain
	var b []byte = make([]byte, 1)
	go render(mapState)

	for loop := true; loop; {
		_, err := os.Stdin.Read(b)
		if err != nil {
			panic(err)
		}
		input := string(b)

		switch input {
		case "q":
			loop = false
		case "c":
			getCursorPos()
		case "k":
			sendEscapeSequence(cursorUp)
		case "j":
			sendEscapeSequence(cursorDown)
		case "h":
			sendEscapeSequence(cursorLeft)
		case "l":
			sendEscapeSequence(cursorRight)
		}
	}
	sendEscapeSequence(moveCursorToTopLeft)
	sendEscapeSequence(clearTermFromCursor)
}

func sendEscapeSequence(cmd string) {
	fmt.Printf("\x1b[%s", cmd)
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
	return rows, cols
}

const (
	moveCursorToTopLeft = ";H"
	clearTermFromCursor = "2J"
	cursorUp            = "A"
	cursorDown          = "B"
	cursorLeft          = "D"
	cursorRight         = "C"
)

func render(state [][]entity) {
	for _, row := range state {
		for _, ent := range row {
			fmt.Print(string(ent))
		}
		fmt.Println()
	}

}
