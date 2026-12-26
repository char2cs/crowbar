package contrastrule

import (
	"math"
)

const (
	halfTurnDegrees = 180
	cubeExponent    = 3
	linearCutoff    = 0.0031308
	linearSlope     = 12.92
	gammaScale      = 1.055
	gammaOffset     = 0.055
	gammaExponent   = 2.4
)

func oklchColor(
	lightness float64,
	chroma float64,
	hue float64,
) color {
	radians := hue * math.Pi / halfTurnDegrees
	lab := [3]float64{lightness, chroma * math.Cos(radians), chroma * math.Sin(radians)}
	cone := apply(lmsFromLab(), lab)
	cubed := [3]float64{math.Pow(cone[0], cubeExponent), math.Pow(cone[1], cubeExponent), math.Pow(cone[2], cubeExponent)}
	linear := apply(linearFromLms(), cubed)
	return color{red: encode(linear[0]), green: encode(linear[1]), blue: encode(linear[2])}
}

func apply(
	rows [3][3]float64,
	vector [3]float64,
) (product [3]float64) {
	for index, row := range rows {
		product[index] = row[0]*vector[0] + row[1]*vector[1] + row[2]*vector[2]
	}
	return product
}

func encode(linear float64) int {
	encoded := linearSlope * linear
	if linear > linearCutoff {
		encoded = gammaScale*math.Pow(linear, 1/gammaExponent) - gammaOffset
	}
	return int(math.Max(0, math.Min(byteMax, math.Round(encoded*byteMax))))
}

func lmsFromLab() [3][3]float64 {
	return [3][3]float64{
		{1, 0.3963377774, 0.2158037573},
		{1, -0.1055613458, -0.0638541728},
		{1, -0.0894841775, -1.291485548},
	}
}

func linearFromLms() [3][3]float64 {
	return [3][3]float64{
		{4.0767416621, -3.3077115913, 0.2309699292},
		{-1.2684380046, 2.6097574011, -0.3413193965},
		{-0.0041960863, -0.7034186147, 1.707614701},
	}
}
