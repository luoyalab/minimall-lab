package middleware

import "github.com/gin-gonic/gin"

const gatewayMetricsKey = "gatewayMetrics"

// GatewayMetrics records api-gateway business counters (implemented by gateway.Metrics).
type GatewayMetrics interface {
	RecordAuth(result string)
	RecordRateLimited()
}

func WithGatewayMetrics(m GatewayMetrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		if m != nil {
			c.Set(gatewayMetricsKey, m)
		}
		c.Next()
	}
}

func gatewayMetricsFrom(c *gin.Context) GatewayMetrics {
	v, ok := c.Get(gatewayMetricsKey)
	if !ok {
		return nil
	}
	m, _ := v.(GatewayMetrics)
	return m
}
