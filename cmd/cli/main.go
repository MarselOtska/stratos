package main

import (
	"fmt"
	"os"
	"stratos/internal/gateway"
)

func main() {
	for i := 1; i <= 8; i++ {
		v := gateway.Lab(i)
		fmt.Printf("%02d   pass=%t   %s\n", i, v.Pass, v.Detail)
		if !v.Pass {
			os.Exit(1)
		}
	}
}
