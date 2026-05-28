package main

import "fmt" 

func main() {
	var a[5] int // array declaration 

	fmt.Println("emp:", a)

	a[4] = 100 // 
	fmt.Println("set:",a) 
	fmt.Println("get:" , a[4])

	fmt.Println("len:", len(a))
	
	b:=[5]int{1,2,3,4,5} // declaring and initializing the array size 5 with elements
	fmt.Println("dcl:", b) 
	
	b = [...]int{1,2,3,4,5} // ... tells compiler to autocount elements
	fmt.Println("dcl:", b)

	b = [...]int{100, 3:400, 500} // ... auto counts with : no before it tell to shift this to 3 index and remaining cells become 
	fmt.Println("idx:", b)

	var twoD [2][3]int  // 2D array
	for i:= range 2 {
		for j := range 3 {
			twoD[i][j] = i+j
		}
	}
	fmt.Println("2d: ", twoD)

	twoD = [2][3]int { // initializing a 2D array and printing it
		{1,2,3}, 
		{1,2,3},

	}
	fmt.Println("2d: ", twoD)

}