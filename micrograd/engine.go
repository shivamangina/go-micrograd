package micrograd

import "math"

func micrograd() {}

func F(x float64) (y float64) {

	return 3*math.Pow(x, 2) - 4*x + 5

}
