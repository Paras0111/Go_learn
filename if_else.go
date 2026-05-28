package main

import "fmt"

func main() {

	if 7%2 == 0 {
		fmt.Println("7 is even")
	} else {
		fmt.Println("7 is odd")
	}

	if 8%4 == 0 {
		fmt.Println("8 is divisilbe by 4")
	}

	// here what num happens is where the num = 9 declared and shared with the current branching,
	// this will then be deleted after it scopes out
	if num := 9; 
		num < 0{
		fmt.Println(num, "is negative")  
	}else if num < 10 {
		fmt.Println(num, "has 1 digit")
	}else {
		fmt.Println(num, "has multiple Digits")
	
	}
	

}