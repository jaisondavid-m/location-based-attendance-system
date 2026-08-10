package middleware

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"pcdp-server/config"
	"pcdp-server/models"

	"github.com/gin-gonic/gin"
)

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w bodyLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func sanitizeUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	v := make([]rune, 0, len(s))
	for i, r := range s {
		if r == utf8.RuneError {
			_, size := utf8.DecodeRuneInString(s[i:])
			if size == 1 {
				continue
			}
		}
		v = append(v, r)
	}
	return string(v)
}

// HTTPLogger intercepts every HTTP request to store method, endpoint, status, duration & payload in MySQL database
func HTTPLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Skip OPTIONS preflight requests
		if c.Request.Method == "OPTIONS" || strings.HasPrefix(c.Request.URL.Path, "/favicon") {
			c.Next()
			return
		}

		// Capture Request Body
		var reqBody string
		if c.Request.Body != nil {
			buf, err := io.ReadAll(c.Request.Body)
			if err == nil {
				reqBody = string(buf)
				c.Request.Body = io.NopCloser(bytes.NewBuffer(buf))
			}
		}

		// Wrap Response Writer to Capture Response Body & Status
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		duration := time.Since(start).Milliseconds()
		statusCode := c.Writer.Status()
		if statusCode == 0 {
			statusCode = 200
		}
		statusText := http.StatusText(statusCode)
		if statusText == "" {
			statusText = "OK"
		}

		// Store HTTP request log in MySQL `http_logs` table
		if config.DB != nil {
			reqBodyLog := sanitizeUTF8(reqBody)
			if len(reqBodyLog) > 1500 {
				reqBodyLog = reqBodyLog[:1500] + "..."
			}

			respBodyLog := sanitizeUTF8(blw.body.String())
			if len(respBodyLog) > 1500 {
				respBodyLog = respBodyLog[:1500] + "..."
			}

			logEntry := models.HTTPLog{
				Method:       c.Request.Method,
				Endpoint:     c.Request.URL.Path,
				StatusCode:   statusCode,
				StatusText:   statusText,
				DurationMs:   duration,
				IPAddress:    c.ClientIP(),
				RequestBody:  reqBodyLog,
				ResponseBody: respBodyLog,
				CreatedAt:    start,
			}

			if err := config.DB.Create(&logEntry).Error; err != nil {
				log.Printf("❌ ERROR saving HTTP log to MySQL: %v\n", err)
			} else {
				log.Printf("📥 HTTP LOG SAVED: [%d] %s %s (%dms)\n", statusCode, c.Request.Method, c.Request.URL.Path, duration)
			}

			// Also record an AuditLog entry for every HTTP request!
			statusCategory := "SUCCESS"
			if statusCode >= 400 {
				statusCategory = "FAILED"
			}

			auditAction := fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path)
			auditDetails := fmt.Sprintf("%s %s -> Status %d %s (%dms)", c.Request.Method, c.Request.URL.Path, statusCode, statusText, duration)

			audit := models.AuditLog{
				Action:    auditAction,
				Role:      "system/user",
				ActorName: c.ClientIP(),
				ActorID:   0,
				Details:   auditDetails,
				Status:    statusCategory,
				IPAddress: c.ClientIP(),
				CreatedAt: start,
			}
			_ = config.DB.Create(&audit)
		}
	}
}
