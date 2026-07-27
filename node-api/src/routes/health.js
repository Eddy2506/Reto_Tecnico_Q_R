'use strict';

const express = require('express');

const router = express.Router();

router.get('/', (_req, res) => {
  res.json({ status: 'ok', service: 'node-api' });
});

module.exports = router;
