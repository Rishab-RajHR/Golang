package main

import "fmt"

func main() {
	  // map[keyType]valueType
		ages := map[string]int{
			 "Alex" : 65,
			 "Tovino" : 35,
		}

		fmt.Println(ages["Alex"], len(ages))

		// make(map[k]v)

		var scores map[string]int // nil map

		fmt.Println(scores, scores["a"])

		scores = make(map[string]int)

		scores["math"] = 90

		fmt.Println(scores, scores["math"])

		users := map[string]string{
			  "u1" : "Alex",
				"u2" : "John",
				"u3" : "Rahul",
		}

		fmt.Println(users)

		delete(users, "u2")
		delete(users, "u100") // no error

		fmt.Println(users)
}