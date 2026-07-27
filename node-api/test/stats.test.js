'use strict';

const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { computeStats, isDiagonal } = require('../src/services/stats');

describe('computeStats', () => {
  it('computes aggregates across named matrices', () => {
    const stats = computeStats(
      {
        Q: [
          [1, 0],
          [0, 1],
        ],
        R: [
          [2, 3],
          [0, 4],
        ],
      },
      1e-9,
    );

    assert.equal(stats.max, 4);
    assert.equal(stats.min, 0);
    assert.equal(stats.sum, 11);
    assert.equal(stats.average, 11 / 8);
    assert.equal(stats.has_diagonal, true);
    assert.deepEqual(stats.diagonal_matrices, ['Q']);
  });

  it('rejects jagged matrices', () => {
    assert.throws(
      () =>
        computeStats(
          {
            A: [
              [1, 2],
              [3],
            ],
          },
          1e-9,
        ),
      /jagged/,
    );
  });
});

describe('isDiagonal', () => {
  it('detects diagonal matrices', () => {
    assert.equal(
      isDiagonal(
        [
          [5, 0, 0],
          [0, 2, 0],
          [0, 0, 9],
        ],
        1e-9,
      ),
      true,
    );
  });

  it('rejects non-diagonal matrices', () => {
    assert.equal(
      isDiagonal(
        [
          [1, 2],
          [0, 1],
        ],
        1e-9,
      ),
      false,
    );
  });

  it('treats near-zero off-diagonals as zero', () => {
    assert.equal(
      isDiagonal(
        [
          [1, 1e-12],
          [0, 1],
        ],
        1e-9,
      ),
      true,
    );
  });
});
