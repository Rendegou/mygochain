// Package lesson defines a course independent of the window and rendering engine.
package lesson

import (
	"fmt"
	"go/format"
	"strings"
)

type Card struct {
	Island, Title, Task, Body, Hint, Why string
	Options                              [3]string
}

func Parse(data string) ([]Card, error) {
	var cards []Card
	var island string
	seen := map[string]bool{}
	for i, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			island = strings.TrimSpace(line[1:])
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) != 8 || island == "" || strings.Count(parts[2], "@") != 1 || seen[parts[0]] {
			return nil, fmt.Errorf("第 %d 行：章节、字段、插槽或标题重复", i+1)
		}
		for _, p := range parts {
			if strings.TrimSpace(p) == "" {
				return nil, fmt.Errorf("第 %d 行有空字段", i+1)
			}
		}
		seen[parts[0]] = true
		cards = append(cards, Card{island, parts[0], parts[1], parts[2], parts[6], parts[7], [3]string(parts[3:6])})
	}
	if len(cards) == 0 {
		return nil, fmt.Errorf("课程为空")
	}
	return cards, nil
}
func (c Card) Source(answer string) string {
	// A placeholder alone may not be a valid Go operator. Format a marked
	// answer first, then replace just that span, keeping valid surrounding code.
	if answer == "PLACE_HERE" || answer == "SLOT" {
		marked := c.Source("/*start*/ " + c.Options[0] + " /*end*/")
		before, tail, _ := strings.Cut(marked, "/*start*/")
		_, after, _ := strings.Cut(tail, "/*end*/")
		return before + answer + after
	}
	body := strings.Replace(c.Body, "@", answer, 1)
	code, err := format.Source([]byte(Program(body)))
	if err != nil {
		panic(fmt.Sprintf("%s: %v", c.Title, err))
	}
	return strings.ReplaceAll(string(code), "\t", "  ")
}
func (c Card) Lines(answer string) string {
	s := c.Source(answer)
	_, s, _ = strings.Cut(s, "func main() {\n")
	s = strings.TrimSuffix(strings.TrimSpace(s), "\n}")
	lines := strings.Split(strings.ReplaceAll(s, "\n  ", "\n"), "\n")
	out := lines[:0]
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "_ = ") {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func Program(body string) string {
	imports := ""
	for _, pkg := range []string{"fmt", "crypto/sha256", "encoding/binary", "encoding/hex", "crypto/ed25519", "sync", "context"} {
		if strings.Contains(body, pkg[strings.LastIndex(pkg, "/")+1:]+".") {
			imports += fmt.Sprintf("%q\n", pkg)
		}
	}
	return "package main\nimport (\n" + imports + ")\nfunc main(){\n" + body + "\n}"
}
