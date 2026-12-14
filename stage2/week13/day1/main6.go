package main

//go:noinline
func returnSlice() []int {
	s := make([]int, 0, 10)
	s = append(s, 100)
	return s
}

func main() {
	s := returnSlice()
	println(s[0])
}
