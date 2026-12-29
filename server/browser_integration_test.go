package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestGojaBrowserHydration(t *testing.T) {
	if os.Getenv("WEBDAVAO_VERIFY_BROWSER") != "1" {
		t.Skip("set WEBDAVAO_VERIFY_BROWSER=1 and install Playwright Chromium")
	}
	distDir := requireBuiltWebDist(t)
	app := newTestApp(t)
	if err := runSeed(app, false); err != nil {
		t.Fatalf("runSeed: %v", err)
	}
	registerSEO(app)
	registerStatic(app, distDir)
	server := httptest.NewServer(newTestHandler(t, app))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", filepath.Join("..", "web", "e2e", "ssr.mjs"), server.URL)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("webDavao browser verification: %v\n%s", err, out)
	}
	t.Log(string(out))
}
