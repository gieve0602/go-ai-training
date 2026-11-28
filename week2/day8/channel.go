package main

import "fmt"

//创建一个无缓冲 chan int。
//创建一个 Goroutine，向 Channel 发送 1 到 5。
//发送完毕后，由发送方关闭 Channel。
//主 Goroutine 使用 range 接收所有数据。
//每收到一个数字，打印一次。
//不使用 Mutex。
//不使用全局变量。
//

func RunChannel() {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	for num := range ch {
		fmt.Printf("receiver num: %d\n", num)
	}
}
