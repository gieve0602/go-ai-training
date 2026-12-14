package main

func counterEscape() func() int {
	n := 0
	return func() int {
		return n
	}
}

func counterNoEscape() int {
	n := 0
	f := func() int {
		n++
		return n
	}
	return f()
}

func main() {
	f := counterEscape()
	println(f())
	println(counterNoEscape())
}
