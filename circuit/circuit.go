package circuit

import (
	"fmt"
	"reflect"
	"slices"
)

// MaxQubits bounds memory use: a state of n qubits needs 2^n × 16 bytes (30 qubits = 16 GiB).
const MaxQubits = 30

// Circuit is an ordered list of gates on a fixed number of qubits.
type Circuit struct {
	numQubits int
	gates     []Gate
	err       error // first error met while building
}

// New returns an empty circuit on numQubits qubits.
func New(numQubits int) *Circuit {
	if numQubits < 1 || numQubits > MaxQubits {
		return &Circuit{
			numQubits: numQubits,
			gates:     make([]Gate, 0),
			err:       fmt.Errorf("%w: got %d, want `numQubits` in [1; %d]", ErrQubitCount, numQubits, MaxQubits)}
	}
	return &Circuit{
		numQubits: numQubits,
		gates:     make([]Gate, 0),
		err:       nil,
	}
}

// Err returns the error field of the circuit.
func (c *Circuit) Err() error { return c.err }

// NumQubits returns the number of qubits of the circuit.
func (c *Circuit) NumQubits() int { return c.numQubits }

// Gates returns a copy of the list of gates in the circuit.
func (c *Circuit) Gates() []Gate {
	copiedGates := make([]Gate, 0, len(c.gates))
	for _, gate := range c.gates {
		switch gate := gate.(type) {
		case Single:
			copiedGates = append(copiedGates, gate)
		case Controlled:
			copiedGates = append(copiedGates, Controlled{Label: gate.Name(), Matrix: gate.Matrix, Controls: slices.Clone(gate.Controls), Target: gate.Target})
		default:
			copiedGates = append(copiedGates, gate)
		}
	}
	return copiedGates
}

// add validates g, then appends it. Once an error is recorded, add does nothing.
func (c *Circuit) add(g Gate) *Circuit {
	if c.err != nil {
		return c
	}

	for k, q := range g.Qubits() {
		if q < 0 || q >= c.numQubits {
			c.err = fmt.Errorf("%w: got gate %s on qubit %d", ErrInvalidQubit, g.Name(), q)
			break
		} else if slices.Contains(g.Qubits()[k+1:], q) {
			c.err = fmt.Errorf("%w: got duplicate qubit %d on gate %s", ErrDuplicateQubit, q, g.Name())
			break
		}
	}

	if c.err == nil {
		c.gates = append(c.gates, g)
	}

	return c
}

// T appends a pi/8 gate on qubit q.
func (c *Circuit) T(q int) *Circuit {
	return c.add(Single{Label: "T", Matrix: T(), Target: q})
}

// H appends a Hadamard gate on qubit q.
func (c *Circuit) H(q int) *Circuit {
	return c.add(Single{Label: "H", Matrix: H(), Target: q})
}

// S appends a phase gate on qubit q.
func (c *Circuit) S(q int) *Circuit {
	return c.add(Single{Label: "S", Matrix: S(), Target: q})
}

// X appends a NOT gate on qubit q.
func (c *Circuit) X(q int) *Circuit {
	return c.add(Single{Label: "NOT", Matrix: X(), Target: q})
}

// Y appends a Pauli-Y gate on qubit q.
func (c *Circuit) Y(q int) *Circuit {
	return c.add(Single{Label: "Y", Matrix: Y(), Target: q})
}

// Z appends a Pauli-Z gate on qubit q.
func (c *Circuit) Z(q int) *Circuit {
	return c.add(Single{Label: "Z", Matrix: Z(), Target: q})
}

// CNOT appends a controlled-X gate.
func (c *Circuit) CNOT(control, target int) *Circuit {
	return c.add(Controlled{Label: "CNOT", Matrix: X(), Controls: []int{control}, Target: target})
}

// CZ appends a controlled-Z gate.
func (c *Circuit) CZ(control, target int) *Circuit {
	return c.add(Controlled{Label: "CZ", Matrix: Z(), Controls: []int{control}, Target: target})
}

// CCNOT appends a Toffoli gate.
func (c *Circuit) CCNOT(c1, c2, target int) *Circuit {
	return c.add(Controlled{Label: "CCNOT", Matrix: X(), Controls: []int{c1, c2}, Target: target})
}

// Swap appends a SWAP gate (3 CNOT).
func (c *Circuit) Swap(a, b int) *Circuit {
	return c.add(Controlled{
		Label: "CNOT", Matrix: X(), Controls: []int{a}, Target: b,
	}).add(Controlled{
		Label: "CNOT", Matrix: X(), Controls: []int{b}, Target: a,
	}).add(Controlled{
		Label: "CNOT", Matrix: X(), Controls: []int{a}, Target: b,
	})
}

// Append allows to append (after) another circuit, independently of its size.
func (c *Circuit) Append(other *Circuit) *Circuit {
	// Making the circuit bigger or just adding a smaller one to it
	c.numQubits = max(c.numQubits, other.numQubits)

	// Updating error field before passing to add
	if other.err != nil {
		if c.err != nil {
			return c
		}
		c.err = other.err
	}

	for _, g := range other.gates {
		c.add(g)
	}

	return c
}

// Equals returns true if two circuits are identical in terms of value, not pointers.
// Err are not compared
func (c *Circuit) Equals(other *Circuit) bool {
	if c.numQubits != other.numQubits {
		return false
	}

	return reflect.DeepEqual(c.Gates(), other.Gates())
}
