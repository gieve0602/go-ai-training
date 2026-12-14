package main

type Data struct {
	data *int
}

func storeStruct() {
	x := 100
	d := Data{
		data: &x,
	}
	globalPtr = d
}

var globalPtr Data

func main() {
	storeStruct()
}
