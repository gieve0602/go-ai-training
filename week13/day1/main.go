package main

import "fmt"

//func stackAlloc() int {
//	x := 100
//	return x
//}
//
//func heapAlloc() *int {
//	x := 100
//	return &x
//}

func localPointer() int {
	x := 100
	p := &x
	return *p
}

func returnPointer() *int {
	x := 100
	return &x
}

func noEscape(p *int) int {
	return *p
}

//func main() {
//	fmt.Println(stackAlloc())
//	fmt.Println(*heapAlloc())
//}

func main() {
	fmt.Println(localPointer())
	fmt.Println(*returnPointer())

	x := 200
	fmt.Println(noEscape(&x))
}
