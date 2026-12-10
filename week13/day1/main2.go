package main

var result *int

func usePointer(p *int) {
	result = p
}

func testUse() {
	x := 100
	usePointer(&x)
}

func main() {
	testUse()
}
