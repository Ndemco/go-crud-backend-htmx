// Package httpx holds the small set of helpers our net/http handlers share:
// writing JSON responses, decoding and validating request bodies, and the
// middleware every route runs behind.
package httpx

import (
	"encoding/json"
	"fmt"
	"log"
	"mime"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-playground/form/v4"
	"github.com/go-playground/validator/v10"
)

var (
	validate    = validator.New(validator.WithRequiredStructEnabled())
	formDecoder = form.NewDecoder()
)

// WriteJSON writes v as a JSON response body under the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("httpx: encoding response: %v", err)
	}
}

// Error writes a {"error": "..."} JSON body, the shape every one of our
// error responses uses.
func Error(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}

// WriteHTML writes a pre-rendered HTML body under the given status.
func WriteHTML(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := fmt.Fprint(w, body); err != nil {
		log.Printf("httpx: writing response: %v", err)
	}
}

// DecodeJSON decodes a JSON request body into dst, then validates it against
// dst's `validate` struct tags.
func DecodeJSON(r *http.Request, dst any) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return err
	}
	return validate.Struct(dst)
}

// Decode decodes a request body into dst based on its Content-Type — JSON for
// application/json, form values otherwise — then validates it. One handler
// can therefore serve both the JSON API and an HTMX form post, which is what
// we relied on Gin's ShouldBind for.
func Decode(r *http.Request, dst any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err == nil && mediaType == "application/json" {
		return DecodeJSON(r, dst)
	}

	if err := r.ParseForm(); err != nil {
		return err
	}
	// r.Form, not r.PostForm: query-string values bind too, matching what
	// Gin's form binding did.
	if err := formDecoder.Decode(dst, r.Form); err != nil {
		return err
	}
	return validate.Struct(dst)
}

// Chain wraps h in the given middleware, outermost first, so
// Chain(h, Log, Recover) logs around recovery around h.
func Chain(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		h = middleware[i](h)
	}
	return h
}

// Recover turns a panic in a handler into a 500 response. net/http already
// keeps a panicking handler from taking down the process, but it abandons the
// connection without a response; this sends the client an error instead.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			// ErrAbortHandler is a deliberate abort, not a bug: net/http
			// expects it to propagate and silences it itself.
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}
			log.Printf("panic: %v\n%s", recovered, debug.Stack())
			Error(w, http.StatusInternalServerError, "internal error")
		}()

		next.ServeHTTP(w, r)
	})
}

// Log writes one line per request with its method, path, status and duration.
func Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, recorder.status,
			time.Since(started).Round(time.Microsecond))
	})
}

// statusRecorder remembers the status code written through it so Log can
// report it.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (rec *statusRecorder) WriteHeader(status int) {
	if !rec.written {
		rec.status, rec.written = status, true
	}
	rec.ResponseWriter.WriteHeader(status)
}

func (rec *statusRecorder) Write(b []byte) (int, error) {
	rec.written = true
	return rec.ResponseWriter.Write(b)
}

// Unwrap exposes the underlying ResponseWriter to http.ResponseController, so
// wrapping a response here doesn't cost handlers access to flushing,
// hijacking or write deadlines — which the live-draft SSE/WebSocket routes
// will need.
func (rec *statusRecorder) Unwrap() http.ResponseWriter {
	return rec.ResponseWriter
}
