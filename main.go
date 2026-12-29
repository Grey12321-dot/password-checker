package main

import (
	"fmt"
	"strings"
)


func main() {
	var s string

	gameloop:
		for {
			fmt.Println("Write password with", "\"!#\"")
			fmt.Scan(&s)
			if (strings.Contains(s, "!") || strings.Contains(s, "#")) && len(s) > 4 && {
				fmt.Println("Sucsess", len(s))
				break gameloop
			}
			
		}
	fmt.Println(len("qwert"), len("йцуке"))

}
