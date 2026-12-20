package statevector_test

import (
	"errors"
	"math"
	"testing"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/sim/statevector"
)

var invSqrt2 = complex(1/math.Sqrt(2), 0.0)

func TestInvalidCircuits(t *testing.T) {
	sv, err := statevector.Simulate(nil)
	if sv != nil || err == nil {
		t.Fatalf("nil circuit failed: got %v, %v, want nil, error", sv, err)
	}

	sv, err = statevector.Simulate(circuit.New(0))
	if sv != nil || !errors.Is(err, circuit.ErrQubitCount) {
		t.Fatalf("errored circuit failed: got %v, %v, want nil, %v", sv, err, circuit.ErrQubitCount)
	}

	sv, err = statevector.Simulate(&circuit.Circuit{})
	if sv != nil || err == nil {
		t.Fatalf("empty circuit failed: got %v, %v, want nil, error", sv, err)
	}
}

func TestSimulateBell(t *testing.T) {
	sv, err := statevector.Simulate(circuit.New(2).H(0).CNOT(0, 1))
	if err != nil {
		t.Fatalf("Unexpected error: want nile, got %v", err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{invSqrt2, 0, 0, invSqrt2})
}

func TestSimulateGHZ(t *testing.T) {
	sv, err := statevector.Simulate(circuit.New(3).H(0).CNOT(0, 1).CNOT(1, 2))
	if err != nil {
		t.Fatalf("Unexpected error: want nile, got %v", err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{invSqrt2, 0, 0, 0, 0, 0, 0, invSqrt2})
}

func TestGateCombination(t *testing.T) {
	sv, err := statevector.Simulate(circuit.New(1).H(0).Z(0).H(0))
	if err != nil {
		t.Fatalf("Unexpected error: want nile, got %v", err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{0, 1})

	sv, err = statevector.Simulate(circuit.New(1).H(0).S(0).S(0).H(0))
	if err != nil {
		t.Fatalf("Unexpected error: want nile, got %v", err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{0, 1})
}

func TestGatesValues(t *testing.T) {
	tests := []struct {
		label string
		c     *circuit.Circuit
		want  []complex128
	}{
		{"T gate", circuit.New(1).T(0), []complex128{1, 0}},
		{"H gate", circuit.New(1).H(0), []complex128{invSqrt2, invSqrt2}},
		{"S gate", circuit.New(1).S(0), []complex128{1, 0}},
		{"X gate", circuit.New(1).X(0), []complex128{0, 1}},
		{"Y gate", circuit.New(1).Y(0), []complex128{0, 1i}},
		{"Z gate", circuit.New(1).Z(0), []complex128{1, 0}},
		{"CNOT gate", circuit.New(2).CNOT(0, 1), []complex128{1, 0, 0, 0}},
		{"CZ gate", circuit.New(2).CZ(0, 1), []complex128{1, 0, 0, 0}},
		{"SWAP gate", circuit.New(2).SWAP(0, 1), []complex128{1, 0, 0, 0}},
		{"CCNOT gate", circuit.New(3).CCNOT(0, 1, 2), []complex128{1, 0, 0, 0, 0, 0, 0, 0}},
	}
	for _, test := range tests {
		t.Run(test.label, func(t *testing.T) {
			sv, err := statevector.Simulate(test.c)
			if err != nil {
				t.Errorf("Unexpected error occurred: want nil, got %v", err)
			}

			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}
