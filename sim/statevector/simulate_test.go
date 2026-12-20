package statevector_test

import (
	"math"
	"testing"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/sim/statevector"
)

func TestSimulateBell(t *testing.T) {
	s := complex(1/math.Sqrt(2), 0.0)
	sv, err := statevector.Simulate(circuit.New(2).H(0).CNOT(0, 1))
	if err != nil {
		t.Fatalf("Unexpected error: want nile, got %v", err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{s, 0, 0, s})
}
