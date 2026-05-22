package httpx

import (
	"fmt"
	"io"
	"net/http"
)

func ReadLimitedBody(w http.ResponseWriter, req *http.Request, maxBytes int64) ([]byte, error) {
	req.Body = http.MaxBytesReader(w, req.Body, maxBytes)
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	return body, nil
}
