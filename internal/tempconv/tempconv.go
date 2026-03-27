package tempconv

import "fmt"

type Celsius float64
type Fahrenheit float64
type Kelvin float64

func (c Celsius) String() string {
	return fmt.Sprintf("%.2f °C", c)
}

func (c Celsius) ToF() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func (c Celsius) ToK() Kelvin {
	return Kelvin(c + 273.15)
}

func (f Fahrenheit) String() string {
	return fmt.Sprintf("%.2f °F", f)
}

func (f Fahrenheit) ToC() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

func (f Fahrenheit) ToK() Kelvin {
	return f.ToC().ToK()
}

func (k Kelvin) String() string {
	return fmt.Sprintf("%.2f K", k)
}

func (k Kelvin) ToF() Fahrenheit {
	return k.ToC().ToF()
}

func (k Kelvin) ToC() Celsius {
	return Celsius(k - 273.15)
}
