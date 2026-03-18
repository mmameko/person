package person

import (
	"math"
)

type Person struct {
	Weight float64
	Height float64
}

func (p Person) GetWeightIndex() float64 {
	return p.Weight / (math.Pow(p.Height, 2))
}

func (p Person) GetNormalWeight() float64 {
	return 24.9 * math.Pow(p.Height, 2)
}
