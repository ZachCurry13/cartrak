package server

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"net/http"
	"strings"
)

func secHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains") // browsers act on it over https only
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") { // private vehicle data: never kept by a browser or a proxy unless a handler says otherwise (map tiles do)
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// asJSON writes a list with nothing in it as [], never as null: a page that asks a null for its length stops with an error, and a list
// that is empty is the case nobody tries (a trip where nothing stands out, a car with no charges yet).
func asJSON(v any) ([]byte, error) {
	return jsonv2.Marshal(v, json.DefaultOptionsV1(), jsonv2.FormatNilSliceAsNull(false))
}

func ok(w http.ResponseWriter, v any) {
	b, err := asJSON(v)
	if err != nil { // a number that is none, from a division by nothing
		fail(w, 500, "the answer could not be written")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(b, '\n'))
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// saved says whether a save went through, and answers with an error when it did not: a full or read-only disk must not look like success.
func saved(w http.ResponseWriter, err error) bool {
	if err != nil {
		fail(w, 500, "that could not be saved: the database did not take it")
	}
	return err == nil
}

func decode(r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v)
}
