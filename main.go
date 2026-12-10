package main

import(
	"fmt"
	"math"	
	cp "github.com/otiai10/copy"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println(math.Sqrt(16))
	err := cp.Copy("your/src", "your/dest")
	fmt.Println(err) // nil
}
