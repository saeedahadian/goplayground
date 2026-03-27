// cf converts its numeric arguments to Celsius and Fahrenheit
package main

import (
	"cf/internal/tempconv"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	for _, arg := range os.Args[1:] {
		in, err := strconv.ParseFloat(arg, 64)
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Printf("%.2f to Celsius is %.2f\n", in, tempconv.Fahrenheit(in).ToC())
		fmt.Printf("%.2f to Fahrenheit is %.2f\n", in, tempconv.Celsius(in).ToF())
	}
}
