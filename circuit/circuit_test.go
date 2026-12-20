package circuit_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/layziix/goquant/circuit"
)

func TestNewInvalidArgs(t *testing.T) {
	for _, numQubits := range []int{-1, 0, circuit.MaxQubits + 1} {
		c := circuit.New(numQubits)
		if !errors.Is(c.Err(), circuit.ErrQubitCount) {
			t.Errorf("Unexpected error: got %v, want %v", c.Err(), circuit.ErrQubitCount)
		}
	}
}

func TestAddInvalidControlsArgs(t *testing.T) {
	// CNOT
	if err := circuit.New(2).CNOT(0, 0).Err(); !errors.Is(err, circuit.ErrDuplicateQubit) {
		t.Fatalf("(CNOT) duplicate qubit on control and target: got %v, want %v", err, circuit.ErrDuplicateQubit)
	}

	// CCNOT
	if err := circuit.New(3).CCNOT(0, 0, 9).Err(); !errors.Is(err, circuit.ErrDuplicateQubit) {
		t.Fatalf("(CCNOT) duplicate qubit on control and target: got %v, want %v", err, circuit.ErrDuplicateQubit)
	}
}

func TestAddDoNothingOnError(t *testing.T) {
	reference := circuit.New(2).T(0)
	other := circuit.New(2).T(0).X(3)
	if !reference.Equals(other) {
		t.Errorf("not adding gate after error failed: got %v, want %v", other, reference)
	}
	if !errors.Is(other.Err(), circuit.ErrInvalidQubit) {
		t.Fatalf("no error added in circuit: got %v, want %v", other.Err(), circuit.ErrInvalidQubit)
	}
}

func TestAddErrorManagement(t *testing.T) {
	// Keep initialisation error
	if err := circuit.New(-1).X(3).Err(); !errors.Is(err, circuit.ErrQubitCount) {
		t.Fatalf("initilisation error not passed down: got %v, want %v", err, circuit.ErrQubitCount)
	}

	// Keep the first circuit error
	if err := circuit.New(2).H(9).CNOT(0, 0).Err(); !errors.Is(err, circuit.ErrInvalidQubit) {
		t.Fatalf("first circuit error not passed down: got %v, want %v", err, circuit.ErrInvalidQubit)
	}
}

func TestAddNoErrors(t *testing.T) {
	c := circuit.New(2).X(0)
	if c.Err() != nil {
		t.Errorf("gate addition error: got %v, want nil", c.Err())
	}
	if len(c.Gates()) != 1 {
		t.Fatalf("gate not properly added: got %d gates, want 1", len(c.Gates()))
	}
}

func TestLabel(t *testing.T) {
	if (circuit.Controlled{Label: "CNOT", Matrix: circuit.X(), Controls: []int{0}, Target: 1}.Name()) != "CNOT" {
		t.Fatalf("Label now working")
	}
}

func TestGatesCloning(t *testing.T) {
	c := circuit.New(2).CNOT(0, 1)
	gates := c.Gates()

	gates[0].(circuit.Controlled).Controls[0] = 2
	if !slices.Equal(c.Gates()[0].Qubits(), []int{0, 1}) {
		t.Fatalf("could change Controls after cloning with Gates()")
	}

	gates[0] = circuit.Controlled{Label: "TEST", Matrix: circuit.T(), Controls: []int{1}, Target: 0}
	if c.Gates()[0].Name() == "TEST" {
		t.Fatalf("could change name after cloning with Gates()")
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
	errored := circuit.New(baseSize).X(baseSize)

	// new circuit retrieving other's error
	if retrieveErrors := circuit.New(baseSize).Append(errored); !errors.Is(retrieveErrors.Err(), circuit.ErrInvalidQubit) {
		t.Fatalf("Failed to retrieve other's error: got %v, want %v", retrieveErrors.Err(), circuit.ErrInvalidQubit)
	}

	// keeping base error
	if keepBase := circuit.New(-1).Append(errored); !errors.Is(keepBase.Err(), circuit.ErrQubitCount) {
		t.Fatalf("Failed to keep base error on other's error: got %v, want %v", keepBase.Err(), circuit.ErrQubitCount)
	}

	// error not cleared after concatenation
	if baseErrored := errored.Append(circuit.New(baseSize)); !errors.Is(baseErrored.Err(), circuit.ErrInvalidQubit) {
		t.Fatalf("Failed to keep base error on healthy other: got %v, want %v", baseErrored.Err(), circuit.ErrInvalidQubit)
	}
}

func TestEqualTrueAndFalse(t *testing.T) {
	c1 := circuit.New(3).X(0)
	c2 := circuit.New(3).X(0)
	// simmetry
	if !c1.Equals(c2) || !c2.Equals(c1) {
		t.Fatalf("Equal failed on similar circuits.")
	}

	// gates difference
	c3 := circuit.New(3).X(1)
	if c1.Equals(c3) {
		t.Fatalf("gates not checked: got equal circuit, want different")
	}

	// numQubits difference
	c4 := circuit.New(2).X(1)
	if c1.Equals(c4) {
		t.Fatalf("numQubits not checked: got equal, want different")
	}
}
