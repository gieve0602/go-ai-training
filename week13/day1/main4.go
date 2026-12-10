package main

var globalSlice []*int

func storeSlice() {
	x := 100
	s := make([]*int, 1)
	s[0] = &x
	globalSlice = s
}

func main() {
	storeSlice()
}
