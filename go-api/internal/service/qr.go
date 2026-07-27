package service

import (
	"errors"
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

var (
	ErrEmptyMatrix  = errors.New("matrix must not be empty")
	ErrJaggedMatrix = errors.New("all rows must have the same length")
	ErrInvalidValue = errors.New("matrix contains non-finite values")
	ErrZeroColumns  = errors.New("matrix must have at least one column")
	// gonum QR requires m >= n (tall or square). Wide matrices need LQ / QR(Aᵀ).
	ErrWideMatrix = errors.New("QR requires rows >= columns (tall or square matrix)")
)

type QRResult struct {
	Q [][]float64
	R [][]float64
}

type QRService struct{}

func NewQRService() *QRService {
	return &QRService{}
}

func (s *QRService) Factorize(input [][]float64) (*QRResult, error) {
	rows, cols, err := validateMatrix(input)
	if err != nil {
		return nil, err
	}

	data := make([]float64, rows*cols)
	for i := 0; i < rows; i++ {
		copy(data[i*cols:(i+1)*cols], input[i])
	}

	a := mat.NewDense(rows, cols, data)
	var qr mat.QR
	qr.Factorize(a)

	var q, r mat.Dense
	qr.QTo(&q)
	qr.RTo(&r)

	return &QRResult{
		Q: denseToSlices(&q),
		R: denseToSlices(&r),
	}, nil
}

func validateMatrix(m [][]float64) (rows, cols int, err error) {
	if len(m) == 0 {
		return 0, 0, ErrEmptyMatrix
	}
	cols = len(m[0])
	if cols == 0 {
		return 0, 0, ErrZeroColumns
	}
	for i, row := range m {
		if len(row) != cols {
			return 0, 0, fmt.Errorf("%w: row %d has %d columns, expected %d", ErrJaggedMatrix, i, len(row), cols)
		}
		for j, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return 0, 0, fmt.Errorf("%w at [%d][%d]", ErrInvalidValue, i, j)
			}
		}
	}
	rows = len(m)
	if rows < cols {
		return 0, 0, fmt.Errorf("%w: got %dx%d", ErrWideMatrix, rows, cols)
	}
	return rows, cols, nil
}

func denseToSlices(d *mat.Dense) [][]float64 {
	r, c := d.Dims()
	out := make([][]float64, r)
	for i := 0; i < r; i++ {
		out[i] = make([]float64, c)
		for j := 0; j < c; j++ {
			out[i][j] = d.At(i, j)
		}
	}
	return out
}
