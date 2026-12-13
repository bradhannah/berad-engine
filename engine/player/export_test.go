package player

// Fitting is how a canvas reaches a scale, as the screen works it out, for
// tests: the whole number it is enlarged by with hard edges, and what that is
// then shrunk by.
func Fitting(scale float64) (int, float64) { return fitting(scale) }
