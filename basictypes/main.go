package main

import(
	"fmt"
	"strings"
)

func main(){
	 firstName := "Alex"
	 lastName := "Pandian"
	 fullName := firstName + " " + lastName

	 fmt.Println(fullName)
	 fmt.Println(strings.ToUpper(fullName))
}