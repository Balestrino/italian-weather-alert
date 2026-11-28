//go:build integration

package documents

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRustFSUpgradeKeepsObjects stores objects with one RustFS version, starts
// another on the same volume and requires identical content. It is opt-in
// because it needs both images present locally:
//
//	IWA_RUSTFS_UPGRADE_FROM=<current image> IWA_RUSTFS_UPGRADE_TO=<new image> \
//	  go test -tags=integration ./internal/backend/documents -run TestRustFSUpgradeKeepsObjects -v
//
// RustFS migrates data when a newer release starts, so the upgrade is treated
// as one-way: this test does not start the older version again.
func TestRustFSUpgradeKeepsObjects(t *testing.T) {
	from, to := os.Getenv("IWA_RUSTFS_UPGRADE_FROM"), os.Getenv("IWA_RUSTFS_UPGRADE_TO")
	if from == "" || to == "" {
		t.Skip("set IWA_RUSTFS_UPGRADE_FROM and IWA_RUSTFS_UPGRADE_TO to locally present RustFS images to run the upgrade rehearsal")
	}
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		t.Fatal(err)
	}
	name := "iwa-rustfs-upgrade-" + hex.EncodeToString(token[:6])
	key := hex.EncodeToString(token)
	dir := t.TempDir()
	for _, file := range []string{"access", "secret"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(key), 0644); err != nil {
			t.Fatal(err)
		}
	}
	docker := func(args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("isolated RustFS operation failed: %v: %s", err, strings.ReplaceAll(string(output), key, "[redacted]"))
		}
		return strings.TrimSpace(string(output))
	}
	volume := name + "-data"
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-fv", name).Run()
		_ = exec.Command("docker", "volume", "rm", volume).Run()
	})
	start := func(image string) *S3 {
		t.Helper()
		docker("run", "--pull=never", "-d", "--name", name, "-p", "127.0.0.1::9000", "--volume", volume+":/data",
			"--mount", "type=bind,src="+filepath.Join(dir, "access")+",dst=/run/secrets/access,readonly",
			"--mount", "type=bind,src="+filepath.Join(dir, "secret")+",dst=/run/secrets/secret,readonly",
			"-e", "RUSTFS_ACCESS_KEY_FILE=/run/secrets/access", "-e", "RUSTFS_SECRET_KEY_FILE=/run/secrets/secret",
			"-e", "RUSTFS_CONSOLE_ENABLE=false", image)
		objects, err := NewS3("http://"+docker("port", name, "9000/tcp"), "iwa-upgrade-originals", key, key)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		for objects.Initialize(ctx) != nil {
			if ctx.Err() != nil {
				logs, _ := exec.Command("docker", "logs", "--tail", "30", name).CombinedOutput()
				t.Fatalf("%s did not become ready: %s", image, strings.ReplaceAll(string(logs), key, "[redacted]"))
			}
			time.Sleep(200 * time.Millisecond)
		}
		return objects
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	// Retained originals of different sizes, written by the version in use.
	stored := map[string][]byte{}
	for _, size := range []int{0, 1, 4096, 1 << 20, 5 << 20, MaxAcquisitionBytes} {
		content := make([]byte, size)
		if _, err := rand.Read(content); err != nil {
			t.Fatal(err)
		}
		stored[digest(content)] = content
	}
	before := start(from)
	for hash, content := range stored {
		if err := before.Ensure(ctx, hash, content); err != nil {
			t.Fatalf("store %d bytes with %s: %v", len(content), from, err)
		}
	}
	docker("stop", "--time", "20", name)
	docker("rm", name)

	after := start(to)
	for hash, content := range stored {
		read, err := after.Read(ctx, hash, int64(len(content)))
		if err != nil || !bytes.Equal(read, content) {
			t.Fatalf("object of %d bytes written by %s is not identical under %s: %v", len(content), from, to, err)
		}
	}
	// New originals can be stored, read and removed after the upgrade.
	fresh := []byte("original stored after the upgrade")
	if err := after.Ensure(ctx, digest(fresh), fresh); err != nil {
		t.Fatalf("store after upgrade: %v", err)
	}
	if read, err := after.Read(ctx, digest(fresh), int64(len(fresh))); err != nil || !bytes.Equal(read, fresh) {
		t.Fatalf("read after upgrade: %v", err)
	}
	if err := after.Delete(ctx, digest(fresh)); err != nil {
		t.Fatalf("delete after upgrade: %v", err)
	}
	// The upgraded data also survives a restart of the new version.
	docker("restart", "--time", "20", name)
	restarted, err := NewS3("http://"+docker("port", name, "9000/tcp"), "iwa-upgrade-originals", key, key)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(90 * time.Second)
	for restarted.Initialize(ctx) != nil {
		if time.Now().After(deadline) {
			t.Fatalf("%s did not return after a restart", to)
		}
		time.Sleep(200 * time.Millisecond)
	}
	for hash, content := range stored {
		if read, err := restarted.Read(ctx, hash, int64(len(content))); err != nil || !bytes.Equal(read, content) {
			t.Fatalf("object of %d bytes not identical after restarting %s: %v", len(content), to, err)
		}
	}
}
