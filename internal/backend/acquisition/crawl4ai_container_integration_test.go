//go:build integration

package acquisition

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestCrawl4AIContainerContract runs the application's crawler client against a
// real Crawl4AI container and a fixture page. It is opt-in because the image is
// several gigabytes:
//
//	IWA_CRAWL4AI_IMAGE=<image> go test -tags=integration \
//	  ./internal/backend/acquisition -run TestCrawl4AIContainerContract -v
//
// IWA_CRAWL4AI_RUN_FLAGS replaces the container restrictions (space separated
// docker run flags); by default the test applies the ones in compose.yaml.
func TestCrawl4AIContainerContract(t *testing.T) {
	image := os.Getenv("IWA_CRAWL4AI_IMAGE")
	if image == "" {
		t.Skip("set IWA_CRAWL4AI_IMAGE to a locally present Crawl4AI image to run the container contract")
	}
	restrictions := []string{"--cap-drop=ALL", "--security-opt=no-new-privileges:true", "--pids-limit=512"}
	if raw, set := os.LookupEnv("IWA_CRAWL4AI_RUN_FLAGS"); set {
		restrictions = strings.Fields(raw)
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	name := "iwa-crawl-contract-" + hex.EncodeToString(random[:6])
	token := hex.EncodeToString(random)
	tokenFile := filepath.Join(t.TempDir(), "api_token")
	if err := os.WriteFile(tokenFile, []byte(token+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	docker := func(timeout time.Duration, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		return strings.TrimSpace(strings.ReplaceAll(string(output), token, "[redacted]")), err
	}
	must := func(args ...string) string {
		t.Helper()
		output, err := docker(60*time.Second, args...)
		if err != nil {
			t.Fatalf("docker %s failed: %v: %s", args[0], err, output)
		}
		return output
	}
	must("network", "create", name)
	t.Cleanup(func() { _, _ = docker(30*time.Second, "network", "rm", name) })
	gateway := must("network", "inspect", "--format", "{{(index .IPAM.Config 0).Gateway}}", name)

	// The fixture is served on the disposable network's gateway address, which
	// only containers on that network can route to.
	listener, err := net.Listen("tcp", net.JoinHostPort(gateway, "0"))
	if err != nil {
		t.Fatalf("fixture listener on the disposable network gateway: %v", err)
	}
	fixture := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/":
			// A realistic page: Crawl4AI reports a nearly empty document as
			// unsuccessful (its structural anti-bot heuristic).
			fmt.Fprint(w, `<!doctype html><html lang="it"><head><meta charset="utf-8"><title>Albo pretorio di prova</title></head><body>`+
				`<header><h1>iwa-contract-marker</h1><nav><a href="/second">Second fixture page</a></nav></header><main>`+
				strings.Repeat(`<article><h2>Avviso di prova</h2><p>Questo documento sintetico descrive un avviso pubblicato da un ente di prova, con un testo abbastanza lungo da rappresentare una pagina ordinaria di un albo pretorio.</p></article>`, 12)+
				`</main><footer><p>Ente di prova, pagina sintetica per la verifica del contratto di raccolta.</p></footer></body></html>`)
		case "/second":
			fmt.Fprint(w, `<!doctype html><html><body><p>second</p></body></html>`)
		default:
			http.NotFound(w, r)
		}
	})}
	go func() { _ = fixture.Serve(listener) }()
	t.Cleanup(func() { _ = fixture.Close() })
	fixtureURL := "http://" + listener.Addr().String() + "/"

	args := []string{"run", "--pull=never", "--detach", "--name", name, "--network", name,
		"--publish", "127.0.0.1::11235", "--shm-size=1g", "--env", "GUNICORN_BIND=0.0.0.0:11235",
		// Test only: the crawler refuses internal addresses by default, and the
		// fixture lives on a private network. compose.yaml never sets this.
		"--env", "CRAWL4AI_ALLOW_INTERNAL_URLS=true",
		"--mount", "type=bind,src=" + tokenFile + ",dst=/run/secrets/api_token,readonly"}
	args = append(args, restrictions...)
	// The same start command as compose.yaml.
	args = append(args, image, "bash", "-c", "read -r CRAWL4AI_API_TOKEN < /run/secrets/api_token; export CRAWL4AI_API_TOKEN; exec bash entrypoint.sh")
	must(args...)
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := docker(30*time.Second, "logs", "--tail", "40", name)
			t.Logf("crawler logs:\n%s", logs)
		}
		_, _ = docker(60*time.Second, "rm", "--force", "--volumes", name)
	})
	binding := must("port", name, "11235/tcp")
	base := "http://" + strings.Fields(binding)[0]

	deadline := time.Now().Add(3 * time.Minute)
	for {
		response, err := http.Get(base + "/health")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				break
			}
		}
		if state := must("inspect", "--format", "{{.State.Status}}", name); state != "running" {
			t.Fatalf("crawler container is %s under %v", state, restrictions)
		}
		if time.Now().After(deadline) {
			t.Fatalf("crawler did not become healthy under %v", restrictions)
		}
		time.Sleep(2 * time.Second)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	crawler := &Crawl4AI{BaseURL: base, Token: token, Client: &http.Client{Timeout: 90 * time.Second}}
	page, err := crawler.Crawl(ctx, fixtureURL)
	if err != nil {
		var failure *CrawlFailure
		if errors.As(err, &failure) {
			t.Fatalf("crawl through %s under %v failed: %s reachable=%t status=%d html=%q", image, restrictions, failure.Code, failure.Reachable, failure.StatusCode, page.HTML)
		}
		t.Fatalf("crawl through %s under %v failed: %v", image, restrictions, err)
	}
	if page.StatusCode != http.StatusOK || !strings.Contains(string(page.HTML), "iwa-contract-marker") {
		t.Fatalf("unrecognized page: status=%d html=%q", page.StatusCode, page.HTML)
	}
	linked := false
	for _, link := range page.Links {
		if strings.HasSuffix(link.URL, "/second") && strings.Contains(link.Text, "Second fixture page") {
			linked = true
		}
	}
	if !linked {
		t.Fatalf("internal link missing from %+v", page.Links)
	}
	// A wrong token is refused by the service, not silently accepted.
	if _, err := (&Crawl4AI{BaseURL: base, Token: "wrong-" + token, Client: crawler.Client}).Crawl(ctx, fixtureURL); err == nil {
		t.Fatal("crawl with a wrong token succeeded")
	}
}
