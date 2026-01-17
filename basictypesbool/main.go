package main

import (
	 "fmt"
)

func main() {
	  isLogged := true; // inferred as boolean type
		isAdmin := false;
		hasSubscription := true;

		// AND && => both true so true otherwise false
		canOpenDashboard := isLogged && hasSubscription

		// OR || => If one is true then true
		canDeletePost := isAdmin || (isLogged && hasSubscription)

		fmt.Println(canOpenDashboard, canDeletePost)

		age := 25
		isAdult := age > 18 
		fmt.Println(isAdult)

}