'use strict';

function env(key, fallback) {
  const value = process.env[key];
  return value === undefined || value === '' ? fallback : value;
}

const config = {
  env: env('NODE_ENV', 'development'),
  port: Number(env('PORT', '3000')),
  jwtSecret: env('JWT_SECRET', 'change-me-in-production-use-long-random-string'),
  jwtIssuer: env('JWT_ISSUER', 'matrix-pipeline'),
  epsilon: Number(env('STATS_EPSILON', '1e-9')),
};

module.exports = { config };
