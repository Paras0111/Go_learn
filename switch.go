package main

import (
	"fmt"
	"time"
)

func main() {
// Normal Switch Case Statement

	i := 2
	fmt.Print("Write", i , " as ")
	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	// can be used as an or statement type switch case
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	}

	// simple if else 
	t:= time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("It's before noon")
	default:
		fmt.Println("It's afternoon")
	}
// whatAmI is a function where it takes a value

	whatAmI := func(i interface{}) {
		switch t := i.(type) {
		case bool:
			fmt.Println("this is a bool")
		case int:
			fmt.Println("This is a int type")
		default:
			fmt.Printf("Don't know type %T\n", t) 
		}

	}

	whatAmI(32)
	whatAmI("hello")
	whatAmI(23.34)
	whatAmI(true)




}