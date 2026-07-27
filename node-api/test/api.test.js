'use strict';

const { describe, it, before, after } = require('node:test');
const assert = require('node:assert/strict');
const http = require('node:http');
const jwt = require('jsonwebtoken');

process.env.NODE_ENV = 'test';
process.env.JWT_SECRET = 'test-secret';
process.env.JWT_ISSUER = 'matrix-pipeline';

const { createApp } = require('../src/app');

function listen(app) {
  return new Promise((resolve) => {
    const server = http.createServer(app);
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address();
      resolve({ server, baseUrl: `http://127.0.0.1:${port}` });
    });
  });
}

async function request(baseUrl, path, options = {}) {
  const res = await fetch(`${baseUrl}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers || {}),
    },
  });
  const text = await res.text();
  let body;
  try {
    body = JSON.parse(text);
  } catch {
    body = text;
  }
  return { status: res.status, body };
}

describe('stats API', () => {
  let server;
  let baseUrl;
  let token;

  before(async () => {
    const app = createApp();
    ({ server, baseUrl } = await listen(app));
    token = jwt.sign({ username: 'demo' }, process.env.JWT_SECRET, {
      algorithm: 'HS256',
      issuer: process.env.JWT_ISSUER,
      expiresIn: '5m',
    });
  });

  after(async () => {
    await new Promise((resolve) => server.close(resolve));
  });

  it('healthcheck works', async () => {
    const res = await request(baseUrl, '/health');
    assert.equal(res.status, 200);
    assert.equal(res.body.status, 'ok');
  });

  it('rejects unauthenticated requests', async () => {
    const res = await request(baseUrl, '/api/v1/stats', {
      method: 'POST',
      body: JSON.stringify({ matrices: { A: [[1]] } }),
    });
    assert.equal(res.status, 401);
  });

  it('returns statistics for Q and R', async () => {
    const res = await request(baseUrl, '/api/v1/stats', {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}` },
      body: JSON.stringify({
        matrices: {
          Q: [
            [1, 0],
            [0, 1],
          ],
          R: [
            [3, 1],
            [0, 2],
          ],
        },
      }),
    });

    assert.equal(res.status, 200);
    assert.equal(res.body.max, 3);
    assert.equal(res.body.min, 0);
    assert.equal(res.body.has_diagonal, true);
    assert.deepEqual(res.body.diagonal_matrices, ['Q']);
  });
});
