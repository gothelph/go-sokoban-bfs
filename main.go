// Solve small Sokoban levels with shortest-move BFS and corner deadlock pruning.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type state struct {
	player int
	boxes  []int
}
type level struct {
	width  int
	height int
	walls  []bool
	goals  []bool
	start  state
}
type node struct {
	state  state
	parent int
	move   byte
}
type report struct {
	Solved        bool
	Moves         string
	VisitedStates int
	Final         []string
}

var directions = []struct {
	move   byte
	dx, dy int
}{{'U', 0, -1}, {'R', 1, 0}, {'D', 0, 1}, {'L', -1, 0}}

func parse(text string) (level, error) {
	var l level
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	if len(lines) < 3 || len(lines) > 10 || len(lines[0]) < 3 || len(lines[0]) > 10 {
		return l, fmt.Errorf("level dimensions must be 3..10")
	}
	l.width, l.height = len(lines[0]), len(lines)
	l.walls = make([]bool, l.width*l.height)
	l.goals = make([]bool, len(l.walls))
	players, goals := 0, 0
	for y, line := range lines {
		if len(line) != l.width {
			return l, fmt.Errorf("ragged level")
		}
		for x, c := range []byte(line) {
			p := y*l.width + x
			if !strings.ContainsRune("# $.@*+", rune(c)) {
				return l, fmt.Errorf("unknown level character")
			}
			if (y == 0 || y == l.height-1 || x == 0 || x == l.width-1) && c != '#' {
				return l, fmt.Errorf("outer border must be walls")
			}
			if c == '#' {
				l.walls[p] = true
			}
			if c == '.' || c == '*' || c == '+' {
				l.goals[p] = true
				goals++
			}
			if c == '$' || c == '*' {
				l.start.boxes = append(l.start.boxes, p)
			}
			if c == '@' || c == '+' {
				l.start.player = p
				players++
			}
		}
	}
	if players != 1 || len(l.start.boxes) < 1 || len(l.start.boxes) > 3 || len(l.start.boxes) != goals {
		return l, fmt.Errorf("one player, 1..3 boxes and equally many goals required")
	}
	sort.Ints(l.start.boxes)
	return l, nil
}
func boxIndex(boxes []int, p int) int {
	for i, b := range boxes {
		if b == p {
			return i
		}
	}
	return -1
}
func key(s state) string {
	data := []byte{byte(s.player)}
	for _, p := range s.boxes {
		data = append(data, byte(p))
	}
	return string(data)
}
func completed(l level, s state) bool {
	for _, p := range s.boxes {
		if !l.goals[p] {
			return false
		}
	}
	return true
}
func corner(l level, p int) bool {
	return !l.goals[p] && (l.walls[p-l.width] || l.walls[p+l.width]) && (l.walls[p-1] || l.walls[p+1])
}
func render(l level, s state) []string {
	data := make([]byte, len(l.walls))
	for i := range data {
		data[i] = ' '
		if l.walls[i] {
			data[i] = '#'
		} else if l.goals[i] {
			data[i] = '.'
		}
	}
	for _, p := range s.boxes {
		data[p] = '$'
		if l.goals[p] {
			data[p] = '*'
		}
	}
	data[s.player] = '@'
	if l.goals[s.player] {
		data[s.player] = '+'
	}
	rows := []string{}
	for y := 0; y < l.height; y++ {
		rows = append(rows, string(data[y*l.width:(y+1)*l.width]))
	}
	return rows
}
func solve(l level, limit int) (report, error) {
	out := report{Final: render(l, l.start)}
	if limit < 1 || limit > 100000 {
		return out, fmt.Errorf("states must be 1..100000")
	}
	nodes := []node{{l.start, -1, 0}}
	seen := map[string]bool{key(l.start): true}
	finish := func(index int) report {
		moves := []byte{}
		for i := index; nodes[i].parent >= 0; i = nodes[i].parent {
			moves = append(moves, nodes[i].move)
		}
		for a, b := 0, len(moves)-1; a < b; a, b = a+1, b-1 {
			moves[a], moves[b] = moves[b], moves[a]
		}
		return report{true, string(moves), len(nodes), render(l, nodes[index].state)}
	}
	if completed(l, l.start) {
		return finish(0), nil
	}
	for head := 0; head < len(nodes); head++ {
		current := nodes[head].state
		for _, d := range directions {
			delta := d.dy*l.width + d.dx
			target := current.player + delta
			if l.walls[target] {
				continue
			}
			next := state{target, current.boxes}
			if index := boxIndex(current.boxes, target); index >= 0 {
				beyond := target + delta
				if l.walls[beyond] || boxIndex(current.boxes, beyond) >= 0 || corner(l, beyond) {
					continue
				}
				next.boxes = append([]int(nil), current.boxes...)
				next.boxes[index] = beyond
				sort.Ints(next.boxes)
			}
			identity := key(next)
			if seen[identity] {
				continue
			}
			if len(nodes) >= limit {
				return out, fmt.Errorf("state limit reached before search completed")
			}
			seen[identity] = true
			nodes = append(nodes, node{next, head, d.move})
			if completed(l, next) {
				return finish(len(nodes) - 1), nil
			}
		}
	}
	out.VisitedStates = len(nodes)
	return out, nil
}
func run() error {
	path := flag.String("input", "", "ASCII Sokoban level")
	limit := flag.Int("states", 50000, "maximum visited states, 1..100000")
	flag.Parse()
	if *path == "" || flag.NArg() != 0 {
		return fmt.Errorf("provide -input FILE")
	}
	file, e := os.Open(*path)
	if e != nil {
		return e
	}
	defer file.Close()
	data, e := io.ReadAll(io.LimitReader(file, 4097))
	if e != nil {
		return e
	}
	if len(data) > 4096 {
		return fmt.Errorf("input exceeds 4096 bytes")
	}
	l, e := parse(string(data))
	if e != nil {
		return e
	}
	out, e := solve(l, *limit)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
