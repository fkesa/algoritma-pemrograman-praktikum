package main

import "fmt"

func main() {
	var target, setoran, total, hari int

	fmt.Scan(&target)
	total = 0
	hari = 0
	for total < target {
		fmt.Scan(&setoran)
		total = (total + setoran)
		hari = (hari + 1)
	}
	fmt.Println(hari, total)
}
