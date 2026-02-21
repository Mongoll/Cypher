package main

import "fmt"

func ShiftBy(r rune, step int) rune {
	return rune((step % 26) + int(r))

func main(){
	fmt.Println(string(ShiftBy('a', 4)))
}

