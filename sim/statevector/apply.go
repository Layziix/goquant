package statevector

import (
	"fmt"

	"github.com/layziix/goquant/circuit"
)

// Apply1 applies a single-qubit gate to the target qubit.
func (s *StateVector) Apply1(gate circuit.Matrix2, target int) error {
	if target < 0 || target >= s.NumQubits() {
		return fmt.Errorf("%w: target %d, state has %d qubits", ErrQubitOutOfRange, target, s.numQubits)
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
