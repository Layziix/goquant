package statevector

import (
	"fmt"

	"github.com/layziix/goquant/circuit"
)

// apply1 applies a single-qubit gate to the target qubit.
func (s *StateVector) apply1(gate circuit.Matrix2, target int) error {
	if target < 0 || target >= s.NumQubits() {
		return fmt.Errorf("%w: got %d, want `target` in [0; %d]", ErrQubitOutOfRange, target, s.numQubits-1)
	}

	bit := 1 << target
	for i := range s.amplitudes {
		if i&bit != 0 {
			continue
		}
		j := i | bit

		zero, one := s.amplitudes[i], s.amplitudes[j]
		s.amplitudes[i] = gate[0][0]*zero + gate[0][1]*one
		s.amplitudes[j] = gate[1][0]*zero + gate[1][1]*one
	}

	return nil
}

// applyControlled applies a controlled gate to the target qubit.
func (s *StateVector) applyControlled(gate circuit.Matrix2, controls []int, target int) error {
	if target < 0 || target >= s.NumQubits() {
		return fmt.Errorf("%w: got %d, want `target` in [0; %d]", ErrQubitOutOfRange, target, s.numQubits-1)
	}

	var controlMask int
	for k, c := range controls {
		if c < 0 || c >= s.NumQubits() {
			return fmt.Errorf("%w: got %d, want `controls`[%d] in [0; %d]", ErrQubitOutOfRange, c, k, s.numQubits-1)
		} else if c == target {
			return fmt.Errorf("%w: got target == `controls`[%d], want !=", ErrDuplicateQubit, k)
		}
		controlMask |= (1 << c)
	}

	bit := 1 << target
	for i := range s.amplitudes {
		if i&bit != 0 {
			continue
		}
		j := i | bit

		if i&controlMask != controlMask {
			continue
		}

		zero, one := s.amplitudes[i], s.amplitudes[j]
		s.amplitudes[i] = gate[0][0]*zero + gate[0][1]*one
		s.amplitudes[j] = gate[1][0]*zero + gate[1][1]*one
	}

	return nil
}

// Apply applies one gate to the state.
func (s *StateVector) Apply(g circuit.Gate) error {
	switch g := g.(type) {
	case circuit.Single:
		return s.apply1(g.Matrix, g.Target)
	case circuit.Controlled:
		return s.applyControlled(g.Matrix, g.Controls, g.Target)
	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedGate, g.Name())
	}
}
