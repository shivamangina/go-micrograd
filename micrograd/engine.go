package micrograd

import "math"


func F(x float64) (y float64) {

	return 3*math.Pow(x, 2) - 4*x + 5

}

type Value struct {
	Data float64
	Grad float64
}

func (v *Value) Add(other *Value) *Value {
	return &Value{Data: v.Data + other.Data}
}

func (v *Value) Sub(other *Value) *Value {
	return &Value{Data: v.Data - other.Data}
}

func (v *Value) Mul(other *Value) *Value {
	return &Value{Data: v.Data * other.Data}
}
