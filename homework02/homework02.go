package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// 1. 题目 ：编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加10，然后在主函数中调用该函数并输出修改后的值。
//    - 考察点 ：指针的使用、值传递与引用传递的区别。
// 2. 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
//    - 考察点 ：指针运算、切片操作。

func testPointer(p *int) {
	*p += 10
}
func testSlicePointer(s *[]int) {
	for i := range *s {
		(*s)[i] *= 2
	}
}

// 1. 题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
//   - 考察点 ： go 关键字的使用、协程的并发执行。
//
// 2. 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
//   - 考察点 ：协程原理、并发任务调度。
func printOddAndEven() {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i += 2 {
			fmt.Printf("奇数: %d\n", i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 2; i <= 10; i += 2 {
			fmt.Printf("偶数: %d\n", i)
		}
	}()
	wg.Wait()
}

type Task func() (any, error)

func task(taskIndex int) int {
	for i := range 5 {
		fmt.Printf("Task 1  is running %d\n", i)
	}
	return taskIndex
}
func task2() {
	for j := range 5 {
		fmt.Printf("Task 2  is running %d\n", j)
	}
}
func taskScheduler(tasks []Task) {
	var wg sync.WaitGroup
	var ch = make(chan any, len(tasks))
	wg.Add(len(tasks))
	for index, task := range tasks {
		go func(i int, task Task) {
			defer wg.Done()
			start := time.Now()
			result, err := task()
			if err != nil {
				fmt.Printf("Task %d encountered an error: %v\n", i, err)
				return
			}
			ch <- result
			fmt.Printf("Task %d completed in %s with result: %v\n", i, time.Since(start), result)
		}(index, task)
	}
	go func() {
		fmt.Printf("Waiting for all tasks to complete...\n")

		wg.Wait()
		close(ch)
	}()

	for result := range ch {
		fmt.Printf("Received result from channel: %v\n", result)
	}
}

// 1. 题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
//   - 考察点 ：接口的定义与实现、面向对象编程风格。
//
// 2. 题目 ：使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。
//   - 考察点 ：组合的使用、方法接收者。
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	EmployeeID string
}

func (e Employee) PrintInfo() {
	fmt.Printf("Employee Info: %+v \n", e)
}

// 1. 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
//   - 考察点 ：通道的基本使用、协程间通信。
//
// 2. 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
//   - 考察点 ：通道的缓冲机制。
func printNum(ch chan int, nums []int) {
	for _, value := range nums {
		fmt.Printf("发送数字: %d\n", value)
		ch <- value
	}

}
func receiveNum(ch chan int) {
	for number := range ch {
		fmt.Printf("接收到数字: %d\n", number)

	}
}
func channelDemo() {
	nums := []int{100, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for index, value := range nums {
		nums[index] = value * 2
	}
	// ch := make(chan int)
	ch := make(chan int, len(nums)) // 创建一个带缓冲的通道，缓冲区大小为5
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		printNum(ch, nums)
		close(ch)
	}()
	go func() {
		defer wg.Done()
		receiveNum(ch)

	}()

	wg.Wait()
	fmt.Println("所有数字已发送和接收完成")

}

// 1. 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
//   - 考察点 ： sync.Mutex 的使用、并发数据安全。
//
// 2. 题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
//   - 考察点 ：原子操作、并发数据安全。
type Counter struct {
	mu    sync.Mutex
	count int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}
func mutexDemo() {
	fmt.Println("=== Mutex示例 ===")
	counter := &Counter{}
	var wg sync.WaitGroup
	wg.Add(10)
	for i := 0; i < 10; i++ {

		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				counter.Increment()
			}

		}()
	}
	wg.Wait()
	fmt.Printf("最终计数: %d (期望: 10000)\n\n", counter.count)

}

type CounterAtomic struct {
	count atomic.Int64
}

func (c *CounterAtomic) Increment() {
	c.count.Add(1)
}
func atomicDemo() {
	fmt.Println("=== Atomic示例 ===")
	counter := &CounterAtomic{}
	var wg sync.WaitGroup
	wg.Add(10)
	for i := 0; i < 10; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				counter.Increment()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("最终计数: %d (期望: 10000)\n\n", counter.count.Load())
}
func main() {
	// x := 5
	// testPointer(&x)
	// fmt.Printf("修改后的值: %d\n", x) // 输出修改后的值
	// slice := []int{1, 2, 3, 4, 5}
	// testSlicePointer(&slice)
	// fmt.Printf("修改后的切片: %v\n", slice) // 输出修改后的切片
	// printOddAndEven()
	// tasks := []Task{
	// 	func() (any, error) { return task(1), nil },
	// 	func() (any, error) {
	// 		task2()
	// 		return nil, nil
	// 	},
	// }
	// taskScheduler(tasks)

	// rect := Rectangle{Width: 10, Height: 5}
	// circle := Circle{Radius: 5}

	// fmt.Printf("Rectangle Area: %.2f, Perimeter: %.2f\n", rect.Area(), rect.Perimeter())
	// fmt.Printf("Circle Area: %.2f, Perimeter: %.2f\n", circle.Area(), circle.Perimeter())

	// employee := Employee{
	// 	Person:     Person{Name: "Alice", Age: 30},
	// 	EmployeeID: "E12345",
	// }
	// employee.PrintInfo()
	// channelDemo()
	mutexDemo()
	atomicDemo()

}
