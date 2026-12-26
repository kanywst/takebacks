// Package check is a sample of the part that puts the results together. It asks a
// site by itself, which only the part for that may do.
package check

import (
	"context"
	"net/http"
)

// Ask makes a request.
func Ask() {
	request, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://a.example/", nil)
	_, _ = new(http.Client).Do(request)
}
