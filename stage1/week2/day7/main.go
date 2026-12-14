package main

func main() {
	//var wg sync.WaitGroup
	//tasks := make([]*Task, 0)
	//for i := 1; i <= 5; i++ {
	//	task := &Task{
	//		ID:   i,
	//		Name: fmt.Sprintf("Task-%d", i),
	//	}
	//	tasks = append(tasks, task)
	//}

	//for _, task := range tasks {
	//	wg.Add(1)
	//	go func(task *Task) {
	//		defer wg.Done()
	//		ExecuteTask(task)
	//	}(task)
	//}

	//wg.Wait()
	//fmt.Println("All tasks completed")
	RunMutex()
}
