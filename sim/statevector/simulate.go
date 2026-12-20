package statevector

import (
	"fmt"

	"github.com/layziix/goquant/circuit"
)

// Simulate runs circuit c from the initial state |0…0> and returns its final state.
func Simulate(c *circuit.Circuit) (*StateVector, error) {
	if c == nil {
		return nil, fmt.Errorf("circuit not provided: got empty pointer, want *circuit.Circuit")
	}

	if err := c.Err(); err != nil {
		return nil, err
	}

	sv, err := New(c.NumQubits())
	if err != nil {
		return nil, err
	}

	for _, gate := range c.Gates() {
		err = sv.Apply(gate)
		if err != nil {
			return nil, err
		}
	}

	return sv, nil
}
