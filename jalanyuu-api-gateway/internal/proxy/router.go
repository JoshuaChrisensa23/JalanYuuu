package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// ServiceKey identifies each downstream microservice.
type ServiceKey string

const (
	ServiceAuth        ServiceKey = "auth"
	ServiceDestination ServiceKey = "destination"
	ServiceEngagement  ServiceKey = "engagement"
	ServiceGeo         ServiceKey = "geo"
	ServiceGovernance  ServiceKey = "governance"
)

// ResolveService maps an incoming API path to its owning microservice.
func ResolveService(path string) (ServiceKey, bool) {
	p := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(path)), "/")

	switch {
	case p == "/api/v1/auth" || strings.HasPrefix(p, "/api/v1/auth/"):
		return ServiceAuth, true

	case p == "/api/v1/geo" || strings.HasPrefix(p, "/api/v1/geo/") ||
		p == "/api/v1/geofences" || strings.HasPrefix(p, "/api/v1/geofences/") ||
		p == "/api/v1/owner/geofences" || strings.HasPrefix(p, "/api/v1/owner/geofences/"):
		return ServiceGeo, true

	case p == "/api/v1/owner-claims" || strings.HasPrefix(p, "/api/v1/owner-claims/") ||
		p == "/api/v1/admin" || strings.HasPrefix(p, "/api/v1/admin/"):
		return ServiceGovernance, true

	case p == "/api/v1/saved-destinations" || strings.HasPrefix(p, "/api/v1/saved-destinations/") ||
		p == "/api/v1/trips" || strings.HasPrefix(p, "/api/v1/trips/") ||
		p == "/api/v1/reports" || strings.HasPrefix(p, "/api/v1/reports/") ||
		strings.HasPrefix(p, "/api/v1/owner/reviews/"):
		return ServiceEngagement, true

	case strings.HasPrefix(p, "/api/v1/destinations/") &&
		(strings.HasSuffix(p, "/gallery") || strings.HasSuffix(p, "/reviews")):
		return ServiceEngagement, true

	case p == "/api/v1/categories" || strings.HasPrefix(p, "/api/v1/categories/") ||
		p == "/api/v1/maps" || strings.HasPrefix(p, "/api/v1/maps/") ||
		p == "/api/v1/destinations" || strings.HasPrefix(p, "/api/v1/destinations/") ||
		p == "/api/v1/owner/destinations" || strings.HasPrefix(p, "/api/v1/owner/destinations/"):
		return ServiceDestination, true

	default:
		return "", false
	}
}

// NewDispatcher builds a Gin handler that reverse-proxies /api/v1/* requests to downstream services.
func NewDispatcher(targets map[ServiceKey]string) (gin.HandlerFunc, error) {
	proxies := make(map[ServiceKey]*httputil.ReverseProxy, len(targets))
	for key, rawURL := range targets {
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, err
		}
		rp := httputil.NewSingleHostReverseProxy(u)
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"success":false,"message":"Upstream service unavailable","error":"` + err.Error() + `"}`))
		}
		proxies[key] = rp
	}

	return func(c *gin.Context) {
		key, ok := ResolveService(c.Request.URL.Path)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Route not found in API Gateway",
			})
			return
		}
		rp, exists := proxies[key]
		if !exists {
			c.JSON(http.StatusBadGateway, gin.H{
				"success": false,
				"message": "Target service not configured",
			})
			return
		}
		rp.ServeHTTP(c.Writer, c.Request)
	}, nil
}
