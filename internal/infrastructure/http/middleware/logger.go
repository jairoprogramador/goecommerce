package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type responseWriter struct {
	gin.ResponseWriter
	status int
	size   int
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.size += n
	return n, err
}

func Logger(log *slog.Logger) gin.HandlerFunc {
	if log == nil {
		log = slog.Default()
	}
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		blw := &responseWriter{ResponseWriter: c.Writer, status: http.StatusOK}
		c.Writer = blw

		c.Next()

		status := blw.status
		duration := time.Since(start)
		args := []any{
			"method", method,
			"path", path,
			"status", status,
			"duration", duration,
		}

		switch {
		case status >= 500:
			log.Error("request completado con error", args...)
		case status >= 400:
			log.Warn("request con validación o recurso no encontrado", args...)
		default:
			log.Info("request completado", args...)
		}
	}
}
