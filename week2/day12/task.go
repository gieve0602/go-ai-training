package main

type Task struct {
	ID       int
	Name     string
	Sentinel bool
}

type Result struct {
	TaskID int
	Output string
	Err    error
}
