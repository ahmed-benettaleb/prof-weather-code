package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// LoggingMiddleware creates a logging middleware
func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		logEntry := map[string]interface{}{
			"timestamp":    param.TimeStamp.Format(time.RFC3339),
			"method":       param.Method,
			"path":         param.Path,
			"status_code":  param.StatusCode,
			"latency":      param.Latency.String(),
			"client_ip":    param.ClientIP,
			"user_agent":   param.Request.UserAgent(),
			"request_id":   param.Request.Header.Get("X-Request-ID"),
		}

		if param.ErrorMessage != "" {
			logEntry["error"] = param.ErrorMessage
		}

		logJSON, _ := json.Marshal(logEntry)
		return string(logJSON) + "\n"
	})
}

// RequestIDMiddleware adds a unique request ID to each request
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)
		c.Next()
	}
}

// RequestResponseLoggingMiddleware logs request and response details
func RequestResponseLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Log request
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// Create a response writer to capture response
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		start := time.Now()
		c.Next()
		latency := time.Since(start)

		// Log the request and response
		logEntry := map[string]interface{}{
			"timestamp":     start.Format(time.RFC3339),
			"method":        c.Request.Method,
			"path":          c.Request.URL.Path,
			"query":         c.Request.URL.RawQuery,
			"status_code":   c.Writer.Status(),
			"latency":       latency.String(),
			"client_ip":     c.ClientIP(),
			"user_agent":    c.Request.UserAgent(),
			"request_id":    c.GetString("request_id"),
			"content_type":  c.Request.Header.Get("Content-Type"),
		}

		// Add request body if it's JSON and not too large
		if len(requestBody) > 0 && len(requestBody) < 1024 {
			if c.Request.Header.Get("Content-Type") == "application/json" {
				var requestJSON interface{}
				if json.Unmarshal(requestBody, &requestJSON) == nil {
					logEntry["request_body"] = requestJSON
				}
			}
		}

		// Add response body if it's JSON and not too large
		responseBody := blw.body.String()
		if len(responseBody) > 0 && len(responseBody) < 1024 {
			if c.Writer.Header().Get("Content-Type") == "application/json; charset=utf-8" {
				var responseJSON interface{}
				if json.Unmarshal([]byte(responseBody), &responseJSON) == nil {
					logEntry["response_body"] = responseJSON
				}
			}
		}

		logJSON, _ := json.Marshal(logEntry)
		log.Println(string(logJSON))
	}
}

// bodyLogWriter is a custom response writer that captures the response body
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}
