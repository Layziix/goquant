// Package approx compares floating-point values with a tolerance, for tests.
package approx

import "math/cmplx"

// Tolerance is the maximum difference for two amplitudes to count as equal.
const Tolerance = 1e-9

// Equal reports whether a and b differ by less than Tolerance.
func Equal(a, b complex128) bool {
	return cmplx.Abs(b-a) < Tolerance
}
