package main

import (
	"strings"
	"testing"
)

func TestSinglePush(t *testing.T) {
	l, e := parse("#####\n#@$.#\n#####")
	if e != nil {
		t.Fatal(e)
	}
	r, e := solve(l, 100)
	if e != nil || !r.Solved || r.Moves != "R" || r.Final[1] != "# @*#" {
		t.Fatal(r, e)
	}
}
func TestWalkBeforePush(t *testing.T) {
	l, e := parse("######\n# .  #\n# $@ #\n#    #\n######")
	if e != nil {
		t.Fatal(e)
	}
	r, e := solve(l, 10000)
	if e != nil || !r.Solved || len(r.Moves) != 3 || !strings.Contains(r.Final[1], "*") {
		t.Fatal(r, e)
	}
}
func TestDeadCornerAndAlreadySolved(t *testing.T) {
	l, _ := parse("#####\n#$@.#\n#   #\n#####")
	r, e := solve(l, 1000)
	if e != nil || r.Solved {
		t.Fatal(r, e)
	}
	l, e = parse("#####\n#@* #\n#####")
	if e != nil {
		t.Fatal(e)
	}
	r, e = solve(l, 10)
	if e != nil || !r.Solved || r.Moves != "" {
		t.Fatal(r, e)
	}
}
func TestInvalidAndLimit(t *testing.T) {
	for _, text := range []string{"...\n.@.\n...", "#####\n#@  #\n#####", "#####\n#@$$#\n# . #\n#####"} {
		if _, e := parse(text); e == nil {
			t.Fatal("invalid level accepted")
		}
	}
	l, _ := parse("#####\n#@$.#\n#####")
	if _, e := solve(l, 1); e == nil {
		t.Fatal("limit ignored")
	}
}
