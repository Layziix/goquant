package circuit

import "slices"

// Matrix2 is the 2×2 unitary matrix of a single-qubit gate.
type Matrix2 [2][2]complex128

// Gate is one operation of a circuit
type Gate interface {
	Name() string  // used for errors, drawing, ...
	Qubits() []int // every qubit the gate touches, controls first, target last
}

// Single applies Matrix to the Target qubit.
type Single struct {
	Label  string
	Matrix Matrix2
	Target int
}

// Controlled applies Matrix to Target when every qubit in Controls is 1.
type Controlled struct {
	Label    string
	Matrix   Matrix2
	Controls []int
	Target   int
}

// Name returns the label of the gate.
func (g Single) Name() string {
	return g.Label
}

// Qubits returns the list of targeted qubit.
func (g Single) Qubits() []int {
	return []int{g.Target}
}

// Name returns the label of the gate.
func (g Controlled) Name() string {
	return g.Label
}

// Qubits returns the list of controlled qubits followed by the targeted qubit.
func (g Controlled) Qubits() []int {
	return slices.Concat(g.Controls, []int{g.Target}) // g.Controls cloned
}
