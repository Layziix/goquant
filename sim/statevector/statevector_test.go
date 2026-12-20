package statevector_test

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/internal/approx"
	"github.com/layziix/goquant/sim/statevector"
)

func assertAmplitudes(t *testing.T, got, want []complex128) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d amplitudes, want %d", len(got), len(want))
	}
	for i := range want {
		if !approx.Equal(got[i], want[i]) {
			t.Errorf("amplitude %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestHadamardIsSelfInverse(t *testing.T) {
	sv, err := statevector.New(1)
	if err != nil {
		t.Fatal(err)
	}

	if err := sv.Apply(circuit.Single{Label: "H", Matrix: circuit.H(), Target: 0}); err != nil {
		t.Fatal(err)
	}
	if err := sv.Apply(circuit.Single{Label: "H", Matrix: circuit.H(), Target: 0}); err != nil {
		t.Fatal(err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{1, 0})
}

func TestQubitOrdering(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}

	if err := sv.Apply(circuit.Single{Label: "X", Matrix: circuit.X(), Target: 1}); err != nil {
		t.Fatal(err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{0, 0, 1, 0})
}

func TestNormInvariance(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 2))
	gates := []circuit.Matrix2{circuit.T(), circuit.H(), circuit.S(), circuit.X(), circuit.Y(), circuit.Z()}
	sv, err := statevector.New(4)
	if err != nil {
		t.Fatal(err)
	}

	for range 1_000 {
		if err := sv.Apply(circuit.Single{Label: "RD", Matrix: gates[r.IntN(len(gates))], Target: r.IntN(4)}); err != nil {
			t.Fatal(err)
		}
	}

	sum := 0.0
	for _, p := range sv.Probabilities() {
		sum += p
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Fatalf("incorrect norm: want 1, got %v", sum)
	}
}

func TestNewRejectsInvalidSizes(t *testing.T) {
	for _, n := range []int{-1, 0, statevector.MaxQubits + 1} {
		if _, err := statevector.New(n); !errors.Is(err, statevector.ErrQubitCount) {
			t.Errorf("New(%d) error = %v, want ErrQubitCount", n, err)
		}
	}
}

func TestAmplitudeCopy(t *testing.T) {
	sv, err := statevector.New(1)
	if err != nil {
		t.Fatal(err)
	}

	ampl := sv.Amplitudes()
	ampl[1] = 1

	assertAmplitudes(t, sv.Amplitudes(), []complex128{1, 0})
}
