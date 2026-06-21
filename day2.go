package main

import (
	"fmt"
	"strconv"
)

func isPrime(n int) bool {
	if n == 0 || n == 1 {
		return false;
	} else {
		for i := 2; i*i <= n; i++ {
			if n % i == 0 {
				return false;
			}
		}
		return true;
	}
}

func fizzBuzz(n int) string {
	if n % 3 == 0 && n % 5 == 0 {
		return "FizzBuzz"
	} else if n % 3 == 0 {
		return "Fizz"
	} else if n % 5 == 0 {
		return "Buzz"
	} else {
		return strconv.Itoa(n)
	}
}

func main() {
	count := 1
	fmt.Printf("Primes: ")
	for count <= 50 {
		if isPrime(count) {
			fmt.Printf("%d ", count)
		}
		count++
	}

	fmt.Printf("\n")
	count = 1
	for count <= 20 {
		fmt.Println(fizzBuzz(count))
		count++
	}
}