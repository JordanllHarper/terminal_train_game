package main

import (
	"os"

	"golang.org/x/term"
)

type entity string
type controls string

const (
	togglePlayPause      controls = " "
	placeTrackHorizontal controls = "a"
	placeTrackVertical   controls = "s"
	deleteTrack          controls = "x"
	up                   controls = "k"
	down                 controls = "j"
	left                 controls = "h"
	right                controls = "l"
	quit                 controls = "q"
)

const (
	ground                               entity = "․"
	mountain                             entity = "△"
	lineHorizonal                        entity = "─"
	lineVertical                         entity = "│"
	lineIntersection                     entity = "┼"
	lineIntersectionHorizontalWithTop    entity = "┴"
	lineIntersectionHorizontalWithBottom entity = "┬"
	lineIntersectionVerticalWithLeft     entity = "┤"
	lineIntersectionVerticalWithRight    entity = "├"
	lineCornerLeftBottom                 entity = "┐"
	lineCornerRightBottom                entity = "┌"
	lineCornerLeftTop                    entity = "┘"
	lineCornerRightTop                   entity = "└"
)

const gridX, gridY = 10, 10

func main() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	mapState := make([][]entity, gridY)
	for i := range mapState {
		mapState[i] = make([]entity, gridX)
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

	renderMoveCursor(mapState, 0, 0)

	var b []byte = make([]byte, 1)

	for loop := true; loop; {
		_, err := os.Stdin.Read(b)
		if err != nil {
			panic(err)
		}
		input := controls(b)

		switch input {
		case quit:
			loop = false
		case up:
			sendEscapeSequence(cursorUp)
		case down:
			sendEscapeSequence(cursorDown)
		case left:
			sendEscapeSequence(cursorLeft)
		case right:
			sendEscapeSequence(cursorRight)
		case placeTrackHorizontal:
			placeTrackOnMap(mapState, true)
		case placeTrackVertical:
			placeTrackOnMap(mapState, false)
		case deleteTrack:
			x, y := getCursorPos()
			if x > gridX || y > gridY {
				continue
			}
			mapState[y][x] = ground
			renderMoveCursor(mapState, x, y)
		}
	}
	clearTerm()
}

func placeTrackOnMap(mapState [][]entity, isHorizontal bool) {
	x, y := getCursorPos()
	if x > gridX || y > gridY || x <= -1 || y <= -1 {
		return
	}

	if isHorizontal {
		handleHorizontal(mapState, x, y)
	} else {
		handleVertical(mapState, x, y)
	}

	renderMoveCursor(mapState, x, y)
}

func handleHorizontal(mapState [][]entity, x, y int) {

	hasSpaceLeft := x-1 >= 0
	if hasSpaceLeft {
		left := mapState[y][x-1]
		if left == lineVertical {
			// for now, assume intersection
			// note this will need more investigation with the rest of the pieces as it may change
			mapState[y][x-1] = lineIntersectionVerticalWithRight
		}

		canConnectToBottom := false
		canConnectToTop := false
		canConnectToLeft := false
		if y < gridY {
			s := mapState[y+1][x-1]
			canConnectToBottom = wouldConnectTopToBottom(s)
		}

		if y-1 >= 0 {
			s := mapState[y-1][x-1]
			canConnectToTop = s == lineVertical || s == lineIntersectionHorizontalWithBottom || s == lineIntersectionVerticalWithRight || s == lineIntersectionVerticalWithLeft
		}

		if x-2 >= 0 {
			// TODO: This could also be another intersection, such as a lineIntersectionHorizontalWithTop/Bottom or lineIntersection
			canConnectToLeft = mapState[y-1][x-2] == lineHorizonal
		}
		if canConnectToLeft && canConnectToBottom && canConnectToTop {
			mapState[y][x-1] = lineIntersection
			return
		}
		if canConnectToLeft && canConnectToBottom {
			mapState[y][x-1] = lineIntersectionHorizontalWithBottom
			return
		}
	}

	// right

	// top

	// bottom

	// then finally
	mapState[y][x] = lineHorizonal
}

func handleVertical(mapState [][]entity, x, y int) {

	// to left
	hasSpaceLeft := x-1 >= 0
	if hasSpaceLeft {
		left := mapState[y][x-1]
		if left == lineHorizonal {
			// for now, assume intersection
			mapState[y][x] = lineIntersectionVerticalWithLeft
			return
		}
	}

	// right

	// top

	// bottom

	// or default
	mapState[y][x] = lineVertical
}

/*

Below is connection logic for if a certain entity (applicably a track) can connect to another entity (applicably a track).
If it can it means, the src track point can connect to the dest track point

Examples to make this clearer for myself

the top of a vertical ( │ ) can connect to the bottom of another vertical:

│
│

Or the top of a vertical track point can connect to the bottom track point of a corner:

┌
│

TODO: These are not all done yet - make sure to do them me! Also add examples in function docs
*/

// Top track point of e would connect to bottom of the piece above it.
func wouldConnectTopToBottom(e entity) bool {
	switch e {
	case
		lineIntersection,
		lineVertical,
		lineIntersectionVerticalWithLeft,
		lineIntersectionVerticalWithRight,
		lineCornerLeftBottom,
		lineCornerRightBottom:
		return true
	default:
		return false
	}
}

// Bottom track point of e would connect to top of the piece below it
func wouldConnectBottomToTop(e entity) bool {
	switch e {
	case
		lineIntersection,
		lineVertical,
		lineIntersectionVerticalWithLeft,
		lineIntersectionVerticalWithRight,
		lineCornerLeftBottom,
		lineCornerRightBottom:
		return true
	default:
		return false
	}
}

// Left of e would connect to right of the piece to the left of it
func wouldConnectLeftToRight(e entity) bool {
	switch e {
	case
		lineHorizonal,
		lineIntersectionHorizontalWithBottom,
		lineIntersectionHorizontalWithTop,
		lineIntersectionVerticalWithLeft,
		lineIntersection:
		return true
	default:
		return false
	}
}

// Right of e would connect to left of the piece to the right of it
func wouldConnectFromRightToLeft(e entity) bool {
	switch e {
	case
		lineHorizonal,
		lineIntersectionHorizontalWithBottom,
		lineIntersectionHorizontalWithTop,
		lineIntersectionVerticalWithRight,
		lineIntersection:
		return true
	default:
		return false
	}
}
