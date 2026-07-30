package main

import "os"

// ANSI color codes.
const (
	cReset  = "\033[0m"
	cBold   = "\033[1m"
	cDim    = "\033[2m"
	cRed    = "\033[31m"
	cYellow = "\033[33m"
	cBlue   = "\033[34m"
	cCyan   = "\033[36m"
	cGray   = "\033[90m"
)

// useColor decides once, at startup, whether to emit ANSI colors. Colors are
// on when stdout is a terminal, unless NO_COLOR is set; TASKMAN_FORCE_COLOR
// forces them on (useful when piping into a pager or for demos).
var useColor = computeUseColor()

func computeUseColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TASKMAN_FORCE_COLOR") != "" {
		return true
	}
	return isTerminal(os.Stdout)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// paint wraps s in the given ANSI code(s) when color is enabled.
func paint(s, code string) string {
	if !useColor || code == "" {
		return s
	}
	return code + s + cReset
}
