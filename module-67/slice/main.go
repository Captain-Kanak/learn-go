package main

import "fmt"

func main() {
	{
		numbers := [30]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

		// fmt.Println(numbers)

		slice1 := numbers[0:5]

		// fmt.Println(slice1)

		// fmt.Println("before add '800' length of the slice1:", len(slice1))

		slice1 = append(slice1, 800)

		// fmt.Println(slice1)
		// fmt.Println(numbers)

		// fmt.Println("after add '800' length of the slice1:", len(slice1))
		// fmt.Println("cap of the slice 1:", cap(slice1))
		// fmt.Println("length of source of truth / numbers:", len(numbers))
	}
	{
		numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

		fmt.Println(numbers)

		const size = 5

		fmt.Println(numbers)
		fmt.Println(size)

		// 65.4 => 8:50
	}
}
