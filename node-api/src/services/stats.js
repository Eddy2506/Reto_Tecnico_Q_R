'use strict';

function flattenMatrices(matrices) {
  const values = [];
  for (const [name, matrix] of Object.entries(matrices)) {
    validateMatrix(name, matrix);
    for (const row of matrix) {
      for (const value of row) {
        values.push(value);
      }
    }
  }
  return values;
}

function validateMatrix(name, matrix) {
  if (!Array.isArray(matrix) || matrix.length === 0) {
    const err = new Error(`matrix "${name}" must be a non-empty array of rows`);
    err.status = 400;
    throw err;
  }

  const cols = matrix[0].length;
  if (!cols) {
    const err = new Error(`matrix "${name}" must have at least one column`);
    err.status = 400;
    throw err;
  }

  for (let i = 0; i < matrix.length; i += 1) {
    const row = matrix[i];
    if (!Array.isArray(row) || row.length !== cols) {
      const err = new Error(`matrix "${name}" is jagged at row ${i}`);
      err.status = 400;
      throw err;
    }
    for (let j = 0; j < row.length; j += 1) {
      const value = row[j];
      if (typeof value !== 'number' || !Number.isFinite(value)) {
        const err = new Error(`matrix "${name}" has invalid value at [${i}][${j}]`);
        err.status = 400;
        throw err;
      }
    }
  }
}

/**
 * A matrix is considered diagonal when every off-diagonal entry is ~0.
 * Works for rectangular shapes: only existing (i,j) with i !== j are checked.
 */
function isDiagonal(matrix, epsilon) {
  for (let i = 0; i < matrix.length; i += 1) {
    for (let j = 0; j < matrix[i].length; j += 1) {
      if (i !== j && Math.abs(matrix[i][j]) > epsilon) {
        return false;
      }
    }
  }
  return true;
}

function computeStats(matrices, epsilon) {
  const values = flattenMatrices(matrices);
  let min = values[0];
  let max = values[0];
  let sum = 0;

  for (const value of values) {
    if (value < min) min = value;
    if (value > max) max = value;
    sum += value;
  }

  const diagonalMatrices = [];
  for (const [name, matrix] of Object.entries(matrices)) {
    if (isDiagonal(matrix, epsilon)) {
      diagonalMatrices.push(name);
    }
  }

  return {
    max,
    min,
    average: sum / values.length,
    sum,
    has_diagonal: diagonalMatrices.length > 0,
    diagonal_matrices: diagonalMatrices,
  };
}

module.exports = {
  computeStats,
  isDiagonal,
  flattenMatrices,
};
