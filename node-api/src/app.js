'use strict';

const express = require('express');
const cors = require('cors');
const morgan = require('morgan');

const { config } = require('./config');
const { authRequired } = require('./middleware/auth');
const healthRouter = require('./routes/health');
const statsRouter = require('./routes/stats');
const { errorHandler, notFound } = require('./middleware/errors');

function createApp() {
  const app = express();

  app.disable('x-powered-by');
  app.use(cors());
  app.use(express.json({ limit: '1mb' }));
  app.use(morgan(config.env === 'test' ? 'tiny' : 'dev'));

  app.use('/health', healthRouter);
  app.use('/api/v1/stats', authRequired, statsRouter);

  app.use(notFound);
  app.use(errorHandler);

  return app;
}

module.exports = createApp();
module.exports.createApp = createApp;
