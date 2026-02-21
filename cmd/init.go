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
	"strings"
	"time"

	jwtmiddleware "github.com/auth0/go-jwt-middleware/v2"
	"github.com/auth0/go-jwt-middleware/v2/jwks"
	"github.com/auth0/go-jwt-middleware/v2/validator"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

var customErrorHandler jwtmiddleware.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")

	var status int
	var message string

	switch {
	case errors.Is(err, jwtmiddleware.ErrJWTMissing):
		status = http.StatusForbidden // or keep 401 if you prefer semantic correctness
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
	//fmt.Print(config.Database.Host) // TODO: Remove when has functinality
	db := NewDatbase(config.Database)

	auth, err := auth.New(config.Auth)
	if err != nil {
		fmt.Errorf("Error setting up auth %v", err)
	}

	if auth == nil {
		fmt.Errorf("auth has not field")
	}

	deps := NewDependencies(db, auth)

	// May not need this cookie for what i'm doing
	store := cookie.NewStore([]byte(config.Auth.CookieSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		Secure:   false, // Set to true in prod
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

	protected := r.Group("/api/v1", AuthMiddleware(middleware))
	music.SetRouter(protected, deps.GetMusic(), db)
	login.SetRouter(r, deps.GetLogin(), db)

	if err := r.Run(); err != nil {
		log.Fatalf("Error running gin router %w", err)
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

func LoggingMiddleware(logger log.Logger) func(http.Handler) http.Handler {
	// return func(next http.Handler) http.Handler {

	// }()
	return nil
}
