package circuit

import (
	"math"
)

var invSqrt2 = complex(1/math.Sqrt2, 0)

// T returns the pi/8 gate [[1, 0], [0, e^(i*pi/4)]].
// It adds a relative phase shift of pi/4 between contributing basis states.
func T() Matrix2 {
	return Matrix2{
		{1, 0},
		{0, invSqrt2 * (1 + 1i)},
	}
}

// H returns the Hadamard gate 1/sqrt(2)[[1, 1], [1, -1]].
// It maps |0> to (|0> + |1>) / sqrt(2) = |+> and helps transforming a basis state into a superposition of two of them.
func H() Matrix2 {
	return Matrix2{
		{invSqrt2, invSqrt2},
		{invSqrt2, -invSqrt2},
	}
}

// S returns the phase gate [[1, 0], [0, i]].
// It adds a relative phase shift of pi/2 beetween contributing basis states.
func S() Matrix2 {
	return Matrix2{
		{1, 0},
		{0, 1i},
	}
}

// X returns the Pauli-X (Not) gate [[0, 1], [1, 0]].
// It swaps |0> and |1>, just like classical not gates.
func X() Matrix2 {
	return Matrix2{
		{0, 1},
		{1, 0},
	}
}

// Y returns the Pauli-Y gate [[0, -i], [i, 0]]
// It flips |0> and |1> with a complex phase i.
func Y() Matrix2 {
	return Matrix2{
		{0, -1i},
		{1i, 0},
	}
}

// Z returns the Pauli-Z (Phase flip) gate [[1, 0], [0, -1]].
// It keeps |0> on itself but sends |1> to -|1>.
func Z() Matrix2 {
	return Matrix2{
		{1, 0},
		{0, -1},
	}
}
