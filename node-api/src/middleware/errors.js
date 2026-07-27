'use strict';

function notFound(req, res) {
  res.status(404).json({ error: 'not found' });
}

function errorHandler(err, req, res, next) {
  if (res.headersSent) {
    return next(err);
  }

  const status = err.status || 500;
  res.status(status).json({
    error: err.message || 'internal server error',
    details: status >= 500 ? undefined : err.details,
  });
}

module.exports = { notFound, errorHandler };
