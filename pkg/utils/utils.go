package utils

import (
	"encoding/json"
	"io"
	"net/http"
)

// x interface{} → a pointer to some struct where you want to put the parsed JSON.
func ParseBody(r *http.Request, x interface{}) {
	if body, err := io.ReadAll(r.Body); err == nil {
		if err := json.Unmarshal([]byte(body), x); err != nil {
			return
		}
	}
}
