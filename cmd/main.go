package main

import (
	"fmt"
	"clock/internal/time"
	"clock/internal/str"
)

func main() {
	var h string
	var m string

	fmt.Print("Enter h and m: ")
	fmt.Scan(&h, &m)

	hours := str.StrToInt8(h)
	minutes := str.StrToInt8(m)

	if hours < 0 || hours > 11 {
		fmt.Println("Hours must be in 0 to 11")
		return
	}

	if minutes < 0 || minutes > 59 {
		fmt.Println("Minutes should be in 0 from 59")
		return
	}

	r_h, r_m := time.ReverseTime(hours, minutes)

	fmt.Printf("%d %d\n", r_h, r_m)
}
