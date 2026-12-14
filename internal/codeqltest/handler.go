// Package codeqltest is a test input for CodeQL. Do not merge.
package codeqltest

import (
	"net/http"
	"os/exec"
)

// Handler runs a command taken from the request, which CodeQL should report
// as go/command-injection.
func Handler(w http.ResponseWriter, r *http.Request) {
	out, err := exec.Command("sh", "-c", r.URL.Query().Get("cmd")).CombinedOutput()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(out)
}
