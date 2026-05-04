package generics

import (
	"sort"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(n int) int { return n * 2 })
	want := []int{2, 4, 6}
	for i, v := range want {
		if got[i] != v {
			t.Errorf("Map[%d] = %d, want %d", i, got[i], v)
		}
	}
}

func TestMapStringToUpper(t *testing.T) {
	got := Map([]string{"go", "lang"}, strings.ToUpper)
	if got[0] != "GO" || got[1] != "LANG" {
		t.Errorf("got %v, want [GO LANG]", got)
	}
}

func TestFilter(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4, 5}, func(n int) bool { return n%2 == 0 })
	if len(got) != 2 || got[0] != 2 || got[1] != 4 {
		t.Errorf("got %v, want [2 4]", got)
	}
}

func TestReduce(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4, 5}, 0, func(acc, n int) int { return acc + n })
	if sum != 15 {
		t.Errorf("Reduce sum = %d, want 15", sum)
	}
}

func TestContains(t *testing.T) {
	s := []string{"go", "python", "rust"}
	if !Contains(s, "go") {
		t.Error("expected Contains to return true for 'go'")
	}
	if Contains(s, "java") {
		t.Error("expected Contains to return false for 'java'")
	}
}

func TestMinMax(t *testing.T) {
	if Min(3, 5) != 3 {
		t.Error("Min(3,5) should be 3")
	}
	if Max(3, 5) != 5 {
		t.Error("Max(3,5) should be 5")
	}
	if Min("apple", "banana") != "apple" {
		t.Error("Min strings failed")
	}
}

func TestStack(t *testing.T) {
	s := &Stack[int]{}
	if !s.Empty() {
		t.Error("new stack should be empty")
	}

	s.Push(1)
	s.Push(2)
	s.Push(3)

	if s.Len() != 3 {
		t.Errorf("Len() = %d, want 3", s.Len())
	}

	if v, ok := s.Peek(); !ok || v != 3 {
		t.Errorf("Peek() = (%d, %v), want (3, true)", v, ok)
	}

	popped := []int{}
	for !s.Empty() {
		v, _ := s.Pop()
		popped = append(popped, v)
	}
	if popped[0] != 3 || popped[1] != 2 || popped[2] != 1 {
		t.Errorf("LIFO order wrong: %v", popped)
	}
}

func TestSet(t *testing.T) {
	a := NewSet(1, 2, 3, 4)
	b := NewSet(3, 4, 5, 6)

	if !a.Contains(2) {
		t.Error("set should contain 2")
	}
	if a.Contains(5) {
		t.Error("set should not contain 5")
	}

	union := a.Union(b)
	if union.Len() != 6 {
		t.Errorf("union size = %d, want 6", union.Len())
	}

	inter := a.Intersection(b)
	if inter.Len() != 2 || !inter.Contains(3) || !inter.Contains(4) {
		t.Errorf("intersection wrong, got size %d", inter.Len())
	}
}

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := Keys(m)
	sort.Strings(keys)
	if len(keys) != 3 || keys[0] != "a" {
		t.Errorf("Keys = %v, unexpected", keys)
	}
}
