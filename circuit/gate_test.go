package circuit_test

import (
	"slices"
	"testing"

	"github.com/layziix/goquant/circuit"
)

func TestQubitCloning(t *testing.T) {
	g := circuit.Controlled{Label: "TEST", Matrix: circuit.T(), Controls: []int{0, 1}, Target: 2}
	qubits := g.Qubits()
	qubits[0] = 1

	if slices.Compare(g.Qubits(), []int{0, 1, 2}) != 0 {
		t.Fatalf("Qubits() not cloning controls and target")
	}
}
