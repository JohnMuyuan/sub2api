package middleware

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagetrace"
	"github.com/gin-gonic/gin"
)

// AttachUsageTrace initializes a per-request payload trace collector on c.Request.
func AttachUsageTrace(c *gin.Context) {
	if c == nil || c.Request == nil {
		return
	}
	if usagetrace.FromContext(c.Request.Context()) != nil {
		return
	}
	collector := usagetrace.NewCollector()
	collector.ObserveInboundHTTP(c.Request)
	c.Request = c.Request.WithContext(usagetrace.WithCollector(c.Request.Context(), collector))
}

// UsageTrace attaches a lightweight per-request payload trace collector to the
// gateway request context so both inbound parameters and upstream traffic can
// be inspected from Admin Usage Logs.
func UsageTrace() gin.HandlerFunc {
	return func(c *gin.Context) {
		AttachUsageTrace(c)
		c.Next()
	}
}
