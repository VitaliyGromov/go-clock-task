package str

import (
	"fmt"
	"strconv"
)

func StrToInt8(str string) int8 {
	v, err := strconv.ParseInt(str, 10, 8)

	if err != nil {
		fmt.Println("Error! ",  err)
		panic("AAAAAAA")
	}

	return int8(v)
}
