package middleware

import (
	"net/http"
	"strings"

	"github.com/goku-m/gemini/internal/errs"
	"github.com/goku-m/gemini/internal/server"
	"github.com/goku-m/gemini/internal/sqlerr"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type ErrorPageRenderer struct {
	Render404 func(c echo.Context) error
	Render500 func(c echo.Context) error
}

type GlobalMiddlewares struct {
	server     *server.Server
	ErrorPages ErrorPageRenderer
}

func NewGlobalMiddlewares(s *server.Server, errorPages ErrorPageRenderer) *GlobalMiddlewares {
	return &GlobalMiddlewares{
		server:     s,
		ErrorPages: errorPages,
	}
}

func (global *GlobalMiddlewares) CORS() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: global.server.Config.Server.CORSAllowedOrigins,
	})
}

func (global *GlobalMiddlewares) RequestLogger() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:     true,
		LogStatus:  true,
		LogError:   true,
		LogLatency: true,
		LogHost:    true,
		LogMethod:  true,
		LogURIPath: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			statusCode := v.Status

			// note that the status code is not set yet as it gets picked up by the global err handler
			// see here: https://github.com/labstack/echo/issues/2310#issuecomment-1288196898
			if v.Error != nil {
				var httpErr *errs.HTTPError
				var echoErr *echo.HTTPError
				if errors.As(v.Error, &httpErr) {
					statusCode = httpErr.Status
				} else if errors.As(v.Error, &echoErr) {
					statusCode = echoErr.Code
				}
			}

			// Get enhanced logger from context
			logger := GetLogger(c)

			var e *zerolog.Event

			switch {
			case statusCode >= 500:
				e = logger.Error().Err(v.Error)
			case statusCode >= 400:
				e = logger.Warn()
			default:
				e = logger.Info()
			}

			// Add request ID if available
			if requestID := GetRequestID(c); requestID != "" {
				e = e.Str("request_id", requestID)
			}

			// Add user context if available
			if userID := GetUserID(c); userID != "" {
				e = e.Str("user_id", userID)
			}

			e.
				Dur("latency", v.Latency).
				Int("status", statusCode).
				Str("method", v.Method).
				Str("uri", v.URI).
				Str("host", v.Host).
				Str("ip", c.RealIP()).
				Str("user_agent", c.Request().UserAgent()).
				Msg("API")

			return nil
		},
	})
}

func (global *GlobalMiddlewares) Recover() echo.MiddlewareFunc {
	return middleware.Recover()
}

func (global *GlobalMiddlewares) Secure() echo.MiddlewareFunc {
	return middleware.Secure()
}

func wantsHTML(c echo.Context) bool {
	path := c.Path()
	if path == "" {
		path = c.Request().URL.Path
	}

	// API routes always get JSON
	if strings.HasPrefix(path, "/api") {
		return false
	}

	accept := c.Request().Header.Get("Accept")
	if strings.Contains(accept, "text/html") {
		return true
	}

	// HTMX requests usually want HTML
	if c.Request().Header.Get("HX-Request") == "true" {
		return true
	}

	return false
}

func (global *GlobalMiddlewares) GlobalErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	originalErr := err

	// ----------------------------------
	// 1) Normalize / convert errors
	// ----------------------------------
	var httpErr *errs.HTTPError
	if !errors.As(err, &httpErr) {
		var echoErr *echo.HTTPError
		if errors.As(err, &echoErr) {
			if echoErr.Code == http.StatusNotFound {
				err = errs.NewNotFoundError("Route not found", false, nil)
			}
		} else {
			err = sqlerr.HandleError(err)
		}
	}

	// ----------------------------------
	// 2) Resolve status + metadata
	// ----------------------------------
	var echoErr *echo.HTTPError

	var status int
	var code string
	var message string
	var fieldErrors []errs.FieldError
	var action *errs.Action

	switch {
	case errors.As(err, &httpErr):
		status = httpErr.Status
		code = httpErr.Code
		message = httpErr.Message
		fieldErrors = httpErr.Errors
		action = httpErr.Action

	case errors.As(err, &echoErr):
		status = echoErr.Code
		code = errs.MakeUpperCaseWithUnderscores(http.StatusText(status))
		if msg, ok := echoErr.Message.(string); ok {
			message = msg
		} else {
			message = http.StatusText(echoErr.Code)
		}

	default:
		status = http.StatusInternalServerError
		code = errs.MakeUpperCaseWithUnderscores(
			http.StatusText(http.StatusInternalServerError),
		)
		message = http.StatusText(http.StatusInternalServerError)
	}

	// ----------------------------------
	// 3) Log original error
	// ----------------------------------
	logger := *GetLogger(c)
	logger.Error().
		Stack().
		Err(originalErr).
		Int("status", status).
		Str("error_code", code).
		Msg(message)

	// ----------------------------------
	// 4) HTML error pages (adapter-based)
	// ----------------------------------
	if wantsHTML(c) && global.ErrorPages.Render404 != nil && global.ErrorPages.Render500 != nil {
		c.Response().WriteHeader(status)

		switch status {
		case http.StatusNotFound:
			_ = global.ErrorPages.Render404(c)
			return

		case http.StatusInternalServerError:
			_ = global.ErrorPages.Render500(c)
			return
		}
	}

	// ----------------------------------
	// 5) Default JSON response (API)
	// ----------------------------------
	_ = c.JSON(status, errs.HTTPError{
		Code:     code,
		Message:  message,
		Status:   status,
		Override: httpErr != nil && httpErr.Override,
		Errors:   fieldErrors,
		Action:   action,
	})
}
