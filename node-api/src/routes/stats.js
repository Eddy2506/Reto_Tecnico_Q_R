'use strict';

const express = require('express');
const { computeStats } = require('../services/stats');
const { config } = require('../config');

const router = express.Router();

router.post('/', (req, res, next) => {
  try {
    const { matrices } = req.body || {};
    if (!matrices || typeof matrices !== 'object' || Array.isArray(matrices)) {
      const err = new Error('body.matrices must be an object of named matrices');
      err.status = 400;
      throw err;
    }

    const names = Object.keys(matrices);
    if (names.length === 0) {
      const err = new Error('at least one matrix is required');
      err.status = 400;
      throw err;
    }

    const stats = computeStats(matrices, config.epsilon);
    return res.json(stats);
  } catch (err) {
    return next(err);
  }
});

module.exports = router;
