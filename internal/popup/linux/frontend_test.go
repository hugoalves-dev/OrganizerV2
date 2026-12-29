//go:build linux && cgo && amd64

package linuxpopup

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// This must run AFTER wails3 generate bindings in CI. A missing ES module
// previously produced an empty popup followed by a misleading native toast.
func TestEmbeddedFrontendHasWorkingBindings(t *testing.T) {
	content, err := fs.Sub(assets, "assets")
	if err != nil {
		t.Fatal(err)
	}
	const bindingPath = "bindings/github.com/vitorhugo-java/organizerv2/internal/popup/linux/popupservice.js"
	for _, name := range []string{
		"index.html",
		"main.js",
		bindingPath,
	} {
		data, err := fs.ReadFile(content, name)
		if err != nil || len(data) == 0 {
			t.Fatalf("required popup asset %s missing or empty: %v", name, err)
		}
	}
	main, err := fs.ReadFile(content, "main.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(main), bindingPath) {
		t.Fatalf("main.js does not import generated Wails binding %s", bindingPath)
	}
	bindings, err := fs.ReadFile(content, bindingPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"Details", "Ready", "Action", "StartDrag", "Close"} {
		if !strings.Contains(string(bindings), "function "+method+"(") {
			t.Errorf("missing Wails binding for %s", method)
		}
	}

	// There is no Vite/npm bundler in this popup. Go's embedded asset server
	// provides /wails/runtime.js, so imports must be browser-resolvable.
	// A bare @wailsio/runtime specifier fails at browser module resolution,
	// leaving the hidden popup without READY (issue #19).
	if strings.Contains(string(bindings), `"@wailsio/runtime"`) {
		t.Fatal("generated bindings require npm runtime; generate with -b")
	}
	if !strings.Contains(string(bindings), `"/wails/runtime.js"`) {
		t.Fatal("generated bindings must import the bundled Wails runtime")
	}

	server := popupDiagnosticHandler(application.BundledAssetFileServer(assets))
	for _, path := range []string{"/", "/main.js", "/bindings/github.com/vitorhugo-java/organizerv2/internal/popup/linux/popupservice.js", "/wails/runtime.js"} {
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Errorf("%s returned %d", path, response.Code)
		}
		if response.Body.Len() == 0 {
			t.Errorf("%s returned empty body", path)
		}
	}
}
