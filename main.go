package main

import (
	"flag"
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

const (
	Temperature = "temp"
	Length      = "len"
	Weight      = "weight"
	Distance    = "dist"
	All         = "all"
)

var (
	unitFlag = flag.String("u", All, "unit to convert")
	units    = []string{Temperature, Length, Weight, Distance, All}
)

func main() {
	flag.Parse()

	if !slices.Contains(units, *unitFlag) {
		log.Fatalf("Wrong unit flag %s. Acceptable values are: temp,len,dist,weight\n", *unitFlag)
	}

	numsStr := flag.Args()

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
		go print(printChan, num, *unitFlag)
	}

	for range len(nums) {
		fmt.Print(<-printChan)
	}
}

func print(printChan chan string, num float64, unit string) {
	out := make([]string, 0, 4)

	if unit == All || unit == Temperature {
		f := tempconv.Fahrenheit(num)
		c := tempconv.Celsius(num)
		out = append(out, fmt.Sprintf("%s = %s, %s = %s", f, f.ToC(), c, c.ToF()))
	}

	if unit == All || unit == Length {
		m := lenconv.Meters(num)
		ft := lenconv.Feet(num)
		out = append(out, fmt.Sprintf("%s = %s, %s = %s", ft, ft.ToMeters(), m, m.ToFeet()))
	}

	if unit == All || unit == Weight {
		kg := weightconv.Kg(num)
		lb := weightconv.Pounds(num)
		out = append(out, fmt.Sprintf("%s = %s, %s = %s", kg, kg.ToPounds(), lb, lb.ToKg()))
	}

	if unit == All || unit == Distance {
		km := distconv.Kilometer(num)
		miles := distconv.Mile(num)
		out = append(out, fmt.Sprintf("%s = %s, %s = %s", km, km.ToMile(), miles, miles.ToKilometer()))
	}

	out = append(out, "\n")

	printChan <- strings.Join(out, "\n")
}
