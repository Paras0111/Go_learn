package main

import "fmt"

func main() {
	count := 0 
	i:=1
	for i <= 3 {
		fmt.Println(i)  // this is like while loop
		i = i + 1
	}

	for j:= 0 ; j < 3 ; j++ { // normal for loop
		fmt.Println(j)
	}

	for i:= range 3 {
		fmt.Println("range", i) // range based for loop 
	}

	for {
		count++ 
		fmt.Println("loop") // infinite loop till break called
		if(count == 10){
			break
		}
	}

	for n:= range 6 {
		if n%2 == 0 {  // this if even skip dont print else print odd numbers
			continue
		}
		fmt.Println(n)
	}

}