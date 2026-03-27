package lenconv

import "fmt"

type Feet float64
type Meters float64

func (f Feet) String() string {
	return fmt.Sprintf("%.2fft", f)
}

func (f Feet) ToMeters() Meters {
	return Meters(f * 0.3048)
}

func (m Meters) String() string {
	return fmt.Sprintf("%.2fm", m)
}

func (m Meters) ToFeet() Feet {
	return Feet(m / 0.3048)
}
