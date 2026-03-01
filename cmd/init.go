package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"music/src/auth"
	"music/src/login"
	"music/src/music"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	jwtmiddleware "github.com/auth0/go-jwt-middleware/v2"
	"github.com/auth0/go-jwt-middleware/v2/jwks"
	"github.com/auth0/go-jwt-middleware/v2/validator"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	HttpRequestTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "api_http_request_total",
		Help: "Total number of requests processed by the API",
	}, []string{"path", "status"})

	HttpRequestErrorTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "api_http_request_error_total",
		Help: "Total number of errors returned by the API",
	}, []string{"path", "status"})
)

var customRegistry = prometheus.NewRegistry()

var customErrorHandler jwtmiddleware.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")

	var status int
	var message string

	switch {
	case errors.Is(err, jwtmiddleware.ErrJWTMissing):
		status = http.StatusForbidden
		message = "JWT token is missing"
	case errors.Is(err, jwtmiddleware.ErrJWTInvalid):
		status = http.StatusForbidden
		message = "JWT token is invalid or expired"
	default:
		status = http.StatusForbidden
		message = "Authentication failed"
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func InitRoutes() {
	config := NewConfig()
	db := NewDatbase(config.Database)

	auth, err := auth.New(config.Auth)
	if err != nil {
		fmt.Errorf("Error setting up auth %v", err)
	}

	deps := NewDependencies(db, auth)

	// May not need this cookie for what i'm doing
	store := cookie.NewStore([]byte(config.Auth.CookieSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	issuerUrl, _ := url.Parse(config.Auth.DomainURL)
	provider := jwks.NewCachingProvider(issuerUrl, 5*time.Minute)
	keyFunc := provider.KeyFunc

	v, err := validator.New(
		keyFunc,
		validator.RS256,
		config.Auth.DomainURL+"/",
		[]string{config.Auth.AudienceURL},
		validator.WithAllowedClockSkew(30*time.Second),
	)
	if err != nil {
		log.Fatalf("Failed to create validator: %v", err)
	}

	middleware := jwtmiddleware.New(v.ValidateToken, jwtmiddleware.WithErrorHandler(customErrorHandler))

	r := gin.Default()
	r.Use(sessions.Sessions("music-store", store))

	r.GET("/metrics", PrometheusHandler())
	r.Use(LoggingMiddleware())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Up and running",
		})
	})

	protected := r.Group("/api/v1", AuthMiddleware(middleware))
	music.SetRouter(protected, deps.GetMusic(), db)
	login.SetRouter(r, deps.GetLogin(), db)

	if err := r.Run(); err != nil {
		log.Fatalf("Error running gin router %v", err)
	}
}

func PrometheusHandler() gin.HandlerFunc {
	h := promhttp.HandlerFor(customRegistry, promhttp.HandlerOpts{})
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		c.Next()
		status := c.Writer.Status()
		if status < 400 {
			HttpRequestTotal.WithLabelValues(path, strconv.Itoa(status)).Inc()
		} else {
			HttpRequestErrorTotal.WithLabelValues(path, strconv.Itoa(status)).Inc()
		}
	}
}

func AuthMiddleware(middleware *jwtmiddleware.JWTMiddleware) gin.HandlerFunc {
	return func(c *gin.Context) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Println("Token validated")
			if token, ok := r.Context().Value(jwtmiddleware.ContextKey{}).(*validator.ValidatedClaims); ok {
				c.Set("jwt_claims", token.CustomClaims)

				cleanUserID := strings.TrimPrefix(token.RegisteredClaims.Subject, "auth0|")
				c.Set("user_id", cleanUserID)
			}

			c.Next()
		})

		handler := middleware.CheckJWT(next)
		handler.ServeHTTP(c.Writer, c.Request)

		if _, exists := c.Get("jwt_claims"); !exists {
			c.Abort()
			return
		}
	}
}
