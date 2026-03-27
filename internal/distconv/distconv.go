package distconv

import "fmt"

type Kilometer float64
type Mile float64

func (k Kilometer) ToMile() Mile {
	return Mile(k / 1.609)
}

func (k Kilometer) String() string {
	return fmt.Sprintf("%.2fkm", k)
}

func (m Mile) ToKilometer() Kilometer {
	return Kilometer(m * 1.609)
}

func (m Mile) String() string {
	return fmt.Sprintf("%.2f miles", m)
}