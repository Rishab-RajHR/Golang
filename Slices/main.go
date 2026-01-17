package main 

import "fmt"

func main() {

	  // common collection type
		// dynamic means can grow
		// []type{...}

		results := []string{"Tovino", "john"}
		fmt.Println(results, results[0], results[len(results)-1])

		results[1] = "Alexa"
		fmt.Println(results)

		var nums []int

		nums = append(nums, 10)
		nums = append(nums, 20, 30)

		fmt.Println(nums)
}