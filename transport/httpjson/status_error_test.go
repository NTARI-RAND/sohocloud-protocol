package httpjson_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/NTARI-RAND/sohocloud-protocol/transport/httpjson"
)

func TestNewHTTPStatusError(t *testing.T) {
	const diagnostic = "fake coordinator conflict"
	err := fmt.Errorf("submit listing: %w", httpjson.NewHTTPStatusError(http.StatusConflict, diagnostic))
	var statusErr *httpjson.HTTPStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("error %v does not expose an HTTP status", err)
	}
	if statusErr.StatusCode() != http.StatusConflict || statusErr.Error() != diagnostic {
		t.Fatalf("status error = %d %q; want %d %q", statusErr.StatusCode(), statusErr.Error(), http.StatusConflict, diagnostic)
	}
}
