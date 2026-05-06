// sl-dumpling: like `sl`, but a cute dumpling hops across your terminal.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	clearAll   = "\x1b[2J"
	homeCursor = "\x1b[H"

	spriteW = 23
	spriteH = 11
)

func moveTo(row, col int) string {
	return fmt.Sprintf("\x1b[%d;%dH", row, col)
}

func termSize() (rows, cols int) {
	rows, cols = 24, 80
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	if out, err := cmd.Output(); err == nil {
		fmt.Sscanf(string(out), "%d %d", &rows, &cols)
	}
	return
}

// A 23-wide, 11-tall plump steamed dumpling. Small pleated knot tucks
// into a wide round body — silhouette is squatter than tall, like a real
// bao. Stubby arms with `o` mitten hands and two rounded feet.
// Eye slot is 7 chars; mouth slot is 5 chars.
//
//	            _
//	          _/|\_
//	        _/  |  \_
//	       /           \
//	      /             \
//	     /    o     o    \
//	  o--|               |--o
//	     |     \___/     |
//	      \             /
//	       \___________/
//	        (___) (___)
func sprite(eyes, mouth string) [spriteH]string {
	return [spriteH]string{
		`           _           `,
		`         _/|\_         `,
		`       _/  |  \_       `,
		`     /           \     `,
		`    /             \    `,
		`   /    ` + eyes + `    \   `,
		`o--|               |--o`,
		`   |     ` + mouth + `     |   `,
		`    \             /    `,
		`     \___________/     `,
		`      (___) (___)      `,
	}
}

// One full hop: chill, crouch, launch, peak, descend, land, settle.
type phase struct {
	yOff  int    // rows above ground
	eyes  string // 5-char eye expression
	mouth string // 3-char mouth
	dx    int    // columns moved left this frame
}

var hopCycle = []phase{
	{0, "o     o", `\___/`, 0}, // chillin'
	{0, "-     -", `_____`, 0}, // crouch
	{2, "O     O", `  o  `, 2}, // launch (surprised)
	{4, "^     ^", `\_o_/`, 2}, // peak (delighted)
	{2, "^     ^", `\___/`, 2}, // descend
	{0, "u     u", `_____`, 2}, // landed (squished eyes)
	{0, "o     o", `\___/`, 0}, // rest
}

func main() {
	speed := flag.Float64("speed", 1.0, "animation speed multiplier (e.g. -speed=2 doubles the pace)")
	flag.Parse()
	if *speed <= 0 {
		*speed = 1.0
	}

	rows, cols := termSize()

	fmt.Print(hideCursor, clearAll, homeCursor)

	cleanup := func() {
		fmt.Print(clearAll, homeCursor, showCursor)
	}
	defer cleanup()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cleanup()
		os.Exit(130)
	}()

	// Vertically center the resting position. The hop arcs above this.
	groundTopRow := (rows - spriteH) / 2
	if groundTopRow < 1 {
		groundTopRow = 1
	}

	// Start fully past the right edge so the dumpling slides on stage.
	x := cols + spriteW
	prevTop, prevCol := -1, -1
	cycleIdx := 0

	frameDelay := time.Duration(float64(80*time.Millisecond) / *speed)

	for {
		ph := hopCycle[cycleIdx]
		top := groundTopRow - ph.yOff
		col := x

		var buf strings.Builder

		// Erase last frame's sprite (clipped to screen).
		if prevTop >= 0 {
			spaces := strings.Repeat(" ", spriteW)
			for i := 0; i < spriteH; i++ {
				row := prevTop + i
				if row < 1 || row > rows {
					continue
				}
				c, w := prevCol, spriteW
				if c < 1 {
					w += c - 1
					c = 1
				}
				if w <= 0 || c > cols {
					continue
				}
				if c+w-1 > cols {
					w = cols - c + 1
				}
				if w <= 0 {
					continue
				}
				buf.WriteString(moveTo(row, c))
				buf.WriteString(spaces[:w])
			}
		}

		// Draw the dumpling, clipping at both edges so it slides on and off.
		s := sprite(ph.eyes, ph.mouth)
		for i, line := range s {
			row := top + i
			if row < 1 || row > rows {
				continue
			}
			c, start, end := col, 0, len(line)
			if c < 1 {
				start = 1 - c
				c = 1
			}
			if start >= end {
				continue
			}
			if c+(end-start)-1 > cols {
				end = start + (cols - c + 1)
			}
			if start >= end {
				continue
			}
			buf.WriteString(moveTo(row, c))
			buf.WriteString(line[start:end])
		}

		os.Stdout.WriteString(buf.String())

		prevTop, prevCol = top, col
		x -= ph.dx
		cycleIdx = (cycleIdx + 1) % len(hopCycle)

		if x+spriteW < 1 {
			break
		}
		time.Sleep(frameDelay)
	}
}
