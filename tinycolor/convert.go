package tinycolor

import "math"

func rgbToHSL(red, green, blue float64) (h, s, l float64) {
	r := boundNumber(red, 255)
	g := boundNumber(green, 255)
	b := boundNumber(blue, 255)
	maxValue := math.Max(r, math.Max(g, b))
	minValue := math.Min(r, math.Min(g, b))
	l = (maxValue + minValue) / 2
	if maxValue == minValue {
		return 0, 0, l
	}
	delta := maxValue - minValue
	if l > 0.5 {
		s = delta / (2 - maxValue - minValue)
	} else {
		s = delta / (maxValue + minValue)
	}
	switch maxValue {
	case r:
		h = (g - b) / delta
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/delta + 2
	default:
		h = (r-g)/delta + 4
	}
	return h / 6, s, l
}

func hslToRGB(hDegrees, s, l float64) (r, g, b float64) {
	h := boundNumber(hDegrees, 360)
	s = clamp(s, 0, 1)
	l = clamp(l, 0, 1)
	if s == 0 {
		return l * 255, l * 255, l * 255
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	hue := func(p, q, t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		default:
			return p
		}
	}
	return hue(p, q, h+1.0/3) * 255, hue(p, q, h) * 255, hue(p, q, h-1.0/3) * 255
}

func rgbToHSV(red, green, blue float64) (h, s, v float64) {
	r := boundNumber(red, 255)
	g := boundNumber(green, 255)
	b := boundNumber(blue, 255)
	maxValue := math.Max(r, math.Max(g, b))
	minValue := math.Min(r, math.Min(g, b))
	v = maxValue
	delta := maxValue - minValue
	if maxValue != 0 {
		s = delta / maxValue
	}
	if maxValue == minValue {
		return 0, s, v
	}
	switch maxValue {
	case r:
		h = (g - b) / delta
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/delta + 2
	default:
		h = (r-g)/delta + 4
	}
	return h / 6, s, v
}

func hsvToRGB(hDegrees, s, v float64) (r, g, b float64) {
	h := boundNumber(hDegrees, 360) * 6
	s = clamp(s, 0, 1)
	v = clamp(v, 0, 1)
	i := int(math.Floor(h))
	f := h - float64(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}
	return r * 255, g * 255, b * 255
}
