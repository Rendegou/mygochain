package main

import (
	"go/scanner"
	"go/token"
)

// Ignore comments and blank lines, including multi-line block comments.
// A statement split over several lines counts the physical code lines.
func countLines(src string) int {
	var sc scanner.Scanner
	fs := token.NewFileSet()
	f := fs.AddFile("draft", -1, len(src))
	sc.Init(f, []byte(src), func(token.Position, string) {}, 0)
	last, n := 0, 0
	for {
		pos, tok, lit := sc.Scan()
		if tok == token.EOF {
			return n
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}
		line := f.PositionFor(pos, false).Line
		if line != last {
			last = line
			n++
		}
	}
}
func (g *Game) limit() int { return max(6, countLines(g.class.solution)+4) }
