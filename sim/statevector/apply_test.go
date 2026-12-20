package statevector_test

import (
	"errors"
	"math"
	"testing"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/sim/statevector"
)

type UnknownGate struct {
	label  string
	target int
}

func (g UnknownGate) Name() string { return g.label }

func (g UnknownGate) Qubits() []int { return []int{g.target} }

func TestUnkownGateType(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}

	g := UnknownGate{"unk", 0}
	if err = sv.Apply(g); !errors.Is(err, statevector.ErrUnsupportedGate) {
		t.Fatalf("Unknown type gate was parsed: got %v, want %v", err, statevector.ErrUnsupportedGate)
	}
}

func TestApplySingleOnOne(t *testing.T) {
	s := complex(1/math.Sqrt2, 0)
	tests := []struct {
		name string
		gate circuit.Matrix2
		want []complex128
	}{
		{"T adds a phase to |1>", circuit.T(), []complex128{0, s * (1 + 1i)}},
		{"H makes |->", circuit.H(), []complex128{s, -s}},
		{"S adds a phase to |1>", circuit.S(), []complex128{0, 1i}},
		{"X flips |1> to |0>", circuit.X(), []complex128{1, 0}},
		{"Y flips |1> to |0> with phase", circuit.Y(), []complex128{-1i, 0}},
		{"Z send |1> to -|1>", circuit.Z(), []complex128{0, -1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sv, err := statevector.New(1)
			if err != nil {
				t.Fatal(err)
			}
			if err = sv.Apply(circuit.Single{Label: "X", Matrix: circuit.X(), Target: 0}); err != nil {
				t.Fatal(err)
			}
			if err = sv.Apply(circuit.Single{Label: "X", Matrix: test.gate, Target: 0}); err != nil {
				t.Fatal(err)
			}
			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}

func TestApplySongleOnZero(t *testing.T) {
	s := complex(1/math.Sqrt2, 0)
	tests := []struct {
		name string
		gate circuit.Matrix2
		want []complex128
	}{
		{"T does nothing to |0>", circuit.T(), []complex128{1, 0}},
		{"H makes |+>", circuit.H(), []complex128{s, s}},
		{"S does nothing to |0>", circuit.S(), []complex128{1, 0}},
		{"X flips |0> to |1>", circuit.X(), []complex128{0, 1}},
		{"Y flips |0> to |1> with phase", circuit.Y(), []complex128{0, 1i}},
		{"Z does nothing to |0>", circuit.Z(), []complex128{1, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sv, err := statevector.New(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := sv.Apply(circuit.Single{Label: "X", Matrix: test.gate, Target: 0}); err != nil {
				t.Fatal(err)
			}
			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}

func TestApplySingleRejectsInvalidTargets(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []int{-1, 2} { // 2 = NumQubits: the first invalid index
		if err := sv.Apply(circuit.Single{Label: "X", Matrix: circuit.X(), Target: target}); !errors.Is(err, statevector.ErrQubitOutOfRange) {
			t.Errorf("sv.Apply(X) error on target qubit %d: got %v, want %v", target, err, statevector.ErrQubitOutOfRange)
		}
	}
}

func TestApplyControlledNOT(t *testing.T) {
	tests := []struct {
		name  string
		gates []circuit.Single
		want  []complex128
	}{
		{"CNOT(0, 1) on |00> gives |00> ",
			[]circuit.Single{}, []complex128{1, 0, 0, 0}},
		{"CNOT(0, 1) on |01> gives |11> ",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 0}}, []complex128{0, 0, 0, 1}},
		{"CNOT(0, 1) on |10> gives |10> ",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 1}}, []complex128{0, 0, 1, 0}},
		{"CNOT(0, 1) on |11> gives |01> ",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 0}, {Label: "X", Matrix: circuit.X(), Target: 1}},
			[]complex128{0, 1, 0, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sv, err := statevector.New(2)
			if err != nil {
				t.Fatal(err)
			}
			for _, gate := range test.gates {
				if err = sv.Apply(gate); err != nil {
					t.Fatal(err)
				}
			}
			if err = sv.Apply(circuit.Controlled{Label: "CNOT", Matrix: circuit.X(), Controls: []int{0}, Target: 1}); err != nil {
				t.Fatal(err)
			}
			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}

func TestApplyControlledCNOT(t *testing.T) {
	tests := []struct {
		name  string
		gates []circuit.Single
		want  []complex128
	}{
		{"CCNOT([0, 1], 2) on |000> gives |000>",
			[]circuit.Single{},
			[]complex128{1, 0, 0, 0, 0, 0, 0, 0}},
		{"CCNOT([0, 1], 2) on |001> gives |001> ",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 0}},
			[]complex128{0, 1, 0, 0, 0, 0, 0, 0}},
		{"CCNOT([0, 1], 2) on |010> gives |010>",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 1}},
			[]complex128{0, 0, 1, 0, 0, 0, 0, 0}},
		{"CCNOT([0, 1], 2) on |011> gives |111>",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 0}, {Label: "X", Matrix: circuit.X(), Target: 1}},
			[]complex128{0, 0, 0, 0, 0, 0, 0, 1}},
		{"CCNOT([0, 1], 2) on |100> gives |100>",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 2}},
			[]complex128{0, 0, 0, 0, 1, 0, 0, 0}},
		{"CCNOT([0, 1], 2) on |101> gives |101>",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 2}, {Label: "X", Matrix: circuit.X(), Target: 0}},
			[]complex128{0, 0, 0, 0, 0, 1, 0, 0}},
		{"CCNOT([0, 1], 2) on |110> gives |110>",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 2}, {Label: "X", Matrix: circuit.X(), Target: 1}},
			[]complex128{0, 0, 0, 0, 0, 0, 1, 0}},
		{"CCNOT([0, 1], 2) on |111> gives |011>",
			[]circuit.Single{{Label: "X", Matrix: circuit.X(), Target: 2},
				{Label: "X", Matrix: circuit.X(), Target: 0}, {Label: "X", Matrix: circuit.X(), Target: 1}},
			[]complex128{0, 0, 0, 1, 0, 0, 0, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sv, err := statevector.New(3)
			if err != nil {
				t.Fatal(err)
			}
			for _, gate := range test.gates {
				if err = sv.Apply(gate); err != nil {
					t.Fatal(err)
				}
			}
			if err = sv.Apply(circuit.Controlled{Label: "CNOT", Matrix: circuit.X(), Controls: []int{0, 1}, Target: 2}); err != nil {
				t.Fatal(err)
			}
			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}

func TestApplyControlledRejectsInvalidTargets(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []int{-1, 2} { // 2 = NumQubits: the first invalid index
		if err := sv.Apply(circuit.Controlled{
			Label: "CNOT", Matrix: circuit.X(),
			Controls: []int{0}, Target: target}); !errors.Is(err, statevector.ErrQubitOutOfRange) {
			t.Errorf("sv.Apply(CNOT) error on target qubit %d: got %v, want %v", target, err, statevector.ErrQubitOutOfRange)
		}
	}
}

func TestApplyControlledRejectsInvalidControls(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range []int{-1, 0, 2} { // 2 = NumQubits: the first invalid index
		if err := sv.Apply(circuit.Controlled{
			Label: "X", Matrix: circuit.X(),
			Controls: []int{control}, Target: 0}); !errors.Is(err, statevector.ErrQubitOutOfRange) && !errors.Is(err, statevector.ErrDuplicateQubit) {
			t.Errorf("sv.Apply(CNOT) error on control qubit %d: got %v, want %v or %v", control, err, statevector.ErrQubitOutOfRange, statevector.ErrDuplicateQubit)
		}
	}
}
