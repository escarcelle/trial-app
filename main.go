// Command trial-app is a throwaway that tries the CI of escarcelle: it greets
// whoever opens http://<host>:8080/<name>.
package main

import (
	"cmp"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const address = "127.0.0.1:8080"

// version is written into the image when it is published.
var version = cmp.Or(os.Getenv("BUILD_VERSION"), "dev")

func main() {
	var err error
	word := ""
	if len(os.Args) > 1 {
		word = os.Args[1]
	}
	switch word {
	case "version":
		_, err = fmt.Println(version)
	case "health":
		err = health("http://" + address + "/health")
	default:
		s := &http.Server{Addr: ":8080", Handler: http.HandlerFunc(greet), ReadHeaderTimeout: 5 * time.Second}
		log.Print("version ", version, ", listening on ", s.Addr)
		err = s.ListenAndServe()
	}
	if err != nil {
		log.Fatal(err)
	}
}

func greet(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "Hello, %s! This is %s.\n", name, version) //nolint:gosec // plain text, no page
}

func health(url string) error {
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(url) //nolint:noctx // one request with a timeout, and the program ends
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("answered %s", resp.Status)
	}
	return nil
}
