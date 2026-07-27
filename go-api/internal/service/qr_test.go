package service

import (
	"math"
	"testing"
)

func TestQRFactorizeSquare(t *testing.T) {
	svc := NewQRService()
	input := [][]float64{
		{12, -51, 4},
		{6, 167, -68},
		{-4, 24, -41},
	}

	res, err := svc.Factorize(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Q) != 3 || len(res.R) != 3 {
		t.Fatalf("unexpected dims q=%d r=%d", len(res.Q), len(res.R))
	}

	// A ≈ Q * R
	recon := matMul(res.Q, res.R)
	assertAlmostEqualMatrices(t, input, recon, 1e-8)
}

func TestQRFactorizeTallRectangular(t *testing.T) {
	svc := NewQRService()
	input := [][]float64{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	res, err := svc.Factorize(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	recon := matMul(res.Q, res.R)
	assertAlmostEqualMatrices(t, input, recon, 1e-8)
}

func TestQRRejectsWideMatrix(t *testing.T) {
	svc := NewQRService()
	_, err := svc.Factorize([][]float64{
		{1, 2, 3},
		{4, 5, 6},
	})
	if err == nil {
		t.Fatal("expected wide-matrix error")
	}
}

func TestQRRejectsEmpty(t *testing.T) {
	svc := NewQRService()
	_, err := svc.Factorize(nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestQRRejectsJagged(t *testing.T) {
	svc := NewQRService()
	_, err := svc.Factorize([][]float64{
		{1, 2},
		{3},
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func matMul(a, b [][]float64) [][]float64 {
	rows := len(a)
	cols := len(b[0])
	inner := len(b)
	out := make([][]float64, rows)
	for i := 0; i < rows; i++ {
		out[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			var sum float64
			for k := 0; k < inner; k++ {
				sum += a[i][k] * b[k][j]
			}
			out[i][j] = sum
		}
	}
	return out
}

func assertAlmostEqualMatrices(t *testing.T, want, got [][]float64, eps float64) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("row mismatch: want %d got %d", len(want), len(got))
	}
	for i := range want {
		if len(want[i]) != len(got[i]) {
			t.Fatalf("col mismatch at row %d", i)
		}
		for j := range want[i] {
			if math.Abs(want[i][j]-got[i][j]) > eps {
				t.Fatalf("mismatch at [%d][%d]: want %v got %v", i, j, want[i][j], got[i][j])
			}
		}
	}
}
