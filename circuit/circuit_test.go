package circuit_test

import (
	"errors"
	"testing"

	"github.com/layziix/goquant/circuit"
)

func TestNewInvalidArgs(t *testing.T) {
	for _, numQubits := range []int{-1, 0, circuit.MaxQubits + 1} {
		c := circuit.New(numQubits)
		if !errors.Is(c.Err(), circuit.ErrQubitCount) {
			t.Errorf("Unexpected error: got %v, want circuit.ErrQubitCount", c.Err())
		}
	}
}

func TestGatesCloning(t *testing.T) {
	c := circuit.New(1).X(0)
	gates := c.Gates()
	gates[0] = circuit.Single{Label: "TEST", Matrix: circuit.T(), Target: 0}

	if c.Gates()[0].Name() == "TEST" {
		t.Fatalf("Gates() not cloning gates of the circuit")
	}
}

func TestAppendAcceptation(t *testing.T) {
	const baseSize int = 2
	tests := []struct {
		name        string
		other, want circuit.Circuit
	}{
		{"Same size", *circuit.New(baseSize).X(0), *circuit.New(baseSize).X(0)},
		{"Lower size", *circuit.New(baseSize - 1).X(0), *circuit.New(baseSize).X(0)},
		{"Bigger size", *circuit.New(baseSize + 1).X(baseSize), *circuit.New(baseSize + 1).X(baseSize)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			newCircuit := circuit.New(baseSize).Append(&test.other)
			if newCircuit.Err() != nil {
				t.Errorf("Unexpected error: got %v, want nil", newCircuit.Err())
			}
			if !newCircuit.Equals(&test.want) {
				t.Errorf("circuitNotEquals: got %v, want %v", newCircuit, test.want)
			}
		})
	}
}

func TestAppendErrorPassingAndMerging(t *testing.T) {
	const baseSize int = 2
	base := circuit.New(baseSize)
	if base.Err() != nil {
		t.Fatalf("Unexpected error: got %v, want nil", base.Err())
	}
	errored := circuit.New(baseSize).X(baseSize)
	if errored.Err() == nil {
		t.Fatalf("Unexpected error: got %v, want circuit.ErrInvalidQubit", errored.Err())
	}

	newBase := base.Append(errored)
	if newBase.Err() != errored.Err() {
		t.Fatalf("Error passing failed: got %v, want %v", newBase.Err(), errored.Err())
	}

	erroredBase := circuit.New(-1)
	if erroredBase.Err() == nil {
		t.Fatalf("Unexpected error: got %v, want circuit.ErrQubitCount", erroredBase.Err())
	}
	newErrored := erroredBase.Append(errored)
	if newErrored.Err() != erroredBase.Err() {
		t.Fatalf("Unexpected error: got %v, want circuit.ErrQubitCount", erroredBase.Err())
	}
}

func TestEqualTrueAndFalse(t *testing.T) {
	c1 := circuit.New(3).X(0)
	c2 := circuit.New(3).X(0)
	if !c1.Equals(c2) || !c2.Equals(c1) {
		t.Fatalf("Equal failed on similar circuits.")
	}

	c3 := circuit.New(3).X(1)
	if c1.Equals(c3) {
		t.Fatalf("gates not checked: got equal circuit, want different")
	}

	c4 := circuit.New(2).X(1)
	if c1.Equals(c4) {
		t.Fatalf("numQubits not checked: got equal, want different")
	}
}

func TestAddDoNothing(t *testing.T) {
	reference := circuit.New(2).T(0)
	other := circuit.New(2).T(0).X(3)
	if !reference.Equals(other) {
		t.Errorf("addition error guard failed: got %v, want %v", other, reference)
	}
	if !errors.Is(other.Err(), circuit.ErrInvalidQubit) {
		t.Fatalf("no error added in circuit: got %v, want circuit.ErrInvalidQubit", other.Err())
	}

	// non ajout en erreur d'ajout
	if err := circuit.New(-1).X(3).Err(); !errors.Is(err, circuit.ErrQubitCount) {
		t.Fatalf("error not passed down without modifying it: got %v, want %v", err, circuit.ErrQubitCount)
	}
}

func TestAddWithoutError(t *testing.T) {
	c := circuit.New(2).X(0)
	if c.Err() != nil {
		t.Errorf("gate addition error: got %v, want nil", c.Err())
	}
	if len(c.Gates()) != 1 {
		t.Fatalf("gate not properly added: got %d gates, want 1", len(c.Gates()))
	}
}
