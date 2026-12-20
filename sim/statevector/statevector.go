package statevector

import (
	"fmt"
	"slices"
)

// MaxQubits bounds memory use: a state of n qubits needs 2^n × 16 bytes (30 qubits = 16 GiB).
const MaxQubits = 30

// StateVector is the state of a register of qubits, stored as 2^n amplitudes.
type StateVector struct {
	numQubits  int
	amplitudes []complex128
}

// New returns a register of numQubits qubits in |0..0> state.
func New(numQubits int) (*StateVector, error) {
	if numQubits < 1 || numQubits > MaxQubits {
		return nil, fmt.Errorf("%w: got %d, expected `numQubits` in [1; %d]", ErrQubitCount, numQubits, MaxQubits)
	}

	stateVector := StateVector{
		numQubits:  numQubits,
		amplitudes: make([]complex128, 1<<numQubits),
	}
	stateVector.amplitudes[0] = 1

	return &stateVector, nil
}

// NumQubits returns the number of qubits in the register.
func (s *StateVector) NumQubits() int { return s.numQubits }

// Amplitudes returns a copy of the amplitudes.
func (s *StateVector) Amplitudes() []complex128 { return slices.Clone(s.amplitudes) }

// Probabilities returns the probability of measuring each basis state.
func (s *StateVector) Probabilities() []float64 {
	probabilities := make([]float64, len(s.amplitudes))
	for i, a := range s.amplitudes {
		probabilities[i] = real(a)*real(a) + imag(a)*imag(a)
	}
	return probabilities
}
