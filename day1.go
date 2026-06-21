package main 

import "fmt"

func main() {
	var name string = "Abdelatif"
	age := 23
	var city = "Algiers" 

	const birthYear = 2003

	fmt.Printf("My name is %s, I am %d years old, from %s, born in %d\n", name, age, city, birthYear)

	fmt.Printf("Type of name: %T\n", name)
	fmt.Printf("Type of age: %T\n", age)
	fmt.Printf("Type of city: %T\n", city)
	fmt.Printf("Type of birthYear: %T\n", birthYear)
}