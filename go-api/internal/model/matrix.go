package model

type MatrixRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

type QRResponse struct {
	Q     [][]float64  `json:"q"`
	R     [][]float64  `json:"r"`
	Stats *StatsResult `json:"stats,omitempty"`
}

type StatsResult struct {
	Max               float64  `json:"max"`
	Min               float64  `json:"min"`
	Average           float64  `json:"average"`
	Sum               float64  `json:"sum"`
	HasDiagonal       bool     `json:"has_diagonal"`
	DiagonalMatrices  []string `json:"diagonal_matrices"`
}

type TokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

type APIError struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}
