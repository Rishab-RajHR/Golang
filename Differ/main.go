package main

import (
	"errors"
	"fmt"
)

func main() {

	// defer resp.body.Close()

	fmt.Println("Case 1: success")
	if err := doWork(true); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("Case 1: Fail Early")
	if err := doWork(false); err != nil {
		fmt.Println("error:", err)
	}
}

func doWork(success bool) error {

	// resource related
	// start message -> resource acquired
	// cleanup message -> resource released

	fmt.Println("start: resource acquired")

	// defer guarantees this runs at the end of the function
	// both the paths
	// success return
	// failure return

	defer fmt.Println("Cleanup: resource released")

	if !success {
		return errors.New("Somehing went wrong. I am returning early")
	}

	fmt.Println("work: doing something imp")
	fmt.Println("work: this work is done")

	return nil
}
