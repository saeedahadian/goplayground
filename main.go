package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
	"uc/internal/distconv"
	"uc/internal/lenconv"
	"uc/internal/strutil"
	"uc/internal/tempconv"
	"uc/internal/weightconv"
)

func main() {
	numsStr := os.Args[1:]

	if len(numsStr) == 0 {
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalln(err)
		}

		numsStr = strings.Split(string(input), "\n")
	}

	nums := strutil.MapStrings(slices.Values(numsStr), strutil.AtoF)

	printChan := make(chan string)
	for _, num := range nums {
		go print(printChan, num)
	}

	for range len(nums) {
		fmt.Print(<-printChan)
	}
}

func print(printChan chan string, num float64) {
	out := make([]string, 0, 4)

	f := tempconv.Fahrenheit(num)
	c := tempconv.Celsius(num)
	out = append(out, fmt.Sprintf("%s = %s, %s = %s", f, f.ToC(), c, c.ToF()))

	m := lenconv.Meters(num)
	ft := lenconv.Feet(num)
	out = append(out, fmt.Sprintf("%s = %s, %s = %s", ft, ft.ToMeters(), m, m.ToFeet()))

	kg := weightconv.Kg(num)
	lb := weightconv.Pounds(num)
	out = append(out, fmt.Sprintf("%s = %s, %s = %s", kg, kg.ToPounds(), lb, lb.ToKg()))

	km := distconv.Kilometer(num)
	miles := distconv.Mile(num)
	out = append(out, fmt.Sprintf("%s = %s, %s = %s", km, km.ToMile(), miles, miles.ToKilometer()))

	out = append(out, "\n")

	printChan <- strings.Join(out, "\n")
}
