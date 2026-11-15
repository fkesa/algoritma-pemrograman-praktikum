package main

import "fmt"

func ojek() {
	var jarak, tarif int
	fmt.Scan(&jarak)
	tarif = 0
	if jarak >= 1 && jarak <= 30 {
		if jarak <= 5 {
			tarif = 10000
		} else {
			tarif = 14000
		}
	}
	fmt.Println(tarif)
}

func UAS() {
	var t, h, k int
	fmt.Scan(&t, &h, &k)
	if (float64(h)/float64(t)*100.0) >= 75 && k >= 8 {
		fmt.Println("BOLEH UAS")
	} else {
		fmt.Println("TIDAK BOLEH UAS")
	}
}

func main() {
	for i := 1; i <= 4; i++ {
		ojek()
	}
	for i := 1; i <= 5; i++ {
		UAS()
	}
}
