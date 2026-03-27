package weightconv

import "fmt"

type Kg float64
type Pounds float64

func (k Kg) ToPounds() Pounds {
	return Pounds(k * 2.205)
}

func (k Kg) String() string {
	return fmt.Sprintf("%.2fkg", k)
}

func (p Pounds) ToKg() Kg {
	return Kg(p * 0.4536)
}

func (p Pounds) String() string {
	return fmt.Sprintf("%.2flb", p)
}
