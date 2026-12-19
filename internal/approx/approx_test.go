package approx_test

import (
	"testing"

	"github.com/layziix/goquant/internal/approx"
)

func TestEqualApprox(t *testing.T) {
	a := complex128(1.0)
	b := a - approx.Tolerance*0.1
	if !approx.Equal(a, b) {
		t.Fatalf("Wrong tolerance (%f): want true, got false", approx.Tolerance)
	}

	c := a - approx.Tolerance*10
	if approx.Equal(a, c) {
		t.Fatalf("Wrong tolerance (%f): want false, got true", approx.Tolerance)
	}
}
