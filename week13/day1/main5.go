package main

func localSlice() int {
	s := make([]int, 0, 10)
	s = append(s, 100)
	return s[0]
}

var globalInts []int

func globalSliceEscape() {
	s := make([]int, 0, 10)
	s = append(s, 100)
	globalInts = s
}
