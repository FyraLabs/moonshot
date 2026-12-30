package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
)

// OKLCH converts a CSS oklch(L C H) color to sRGB, so tokens keep the same
// source values as shadcn's CSS. L is 0..1, C is chroma, H is degrees.
func OKLCH(l, c, h float64) s.Color {
	hr := h * math.Pi / 180
	a, b := c*math.Cos(hr), c*math.Sin(hr)

	l_ := l + 0.3963377774*a + 0.2158037573*b
	m_ := l - 0.1055613458*a - 0.0638541728*b
	s_ := l - 0.0894841775*a - 1.2914855480*b
	l_, m_, s_ = l_*l_*l_, m_*m_*m_, s_*s_*s_

	lin := [3]float64{
		4.0767416621*l_ - 3.3077115913*m_ + 0.2309699292*s_,
		-1.2684380046*l_ + 2.6097574011*m_ - 0.3413193965*s_,
		-0.0041960863*l_ - 0.7034186147*m_ + 1.7076147010*s_,
	}
	var out [3]uint8
	for i, v := range lin {
		v = max(0, min(1, v))
		if v <= 0.0031308 {
			v = 12.92 * v
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		out[i] = uint8(math.Round(v * 255))
	}
	return s.RGB(out[0], out[1], out[2])
}

// OKLCHOf reports the oklch lightness, chroma and hue (degrees) of an sRGB
// color, the reverse of OKLCH, so a tint can derive from a token as CSS's
// oklch(from ...) does.
func OKLCHOf(c s.Color) (l, ch, h float64) {
	lin := func(v uint8) float64 {
		vf := float64(v) / 255
		if vf <= 0.04045 {
			return vf / 12.92
		}
		return math.Pow((vf+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	lm := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	mm := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	sm := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b
	l_, m_, s_ := math.Cbrt(lm), math.Cbrt(mm), math.Cbrt(sm)
	L := 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	a := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	bb := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_
	ch = math.Hypot(a, bb)
	h = math.Atan2(bb, a) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	return L, ch, h
}
