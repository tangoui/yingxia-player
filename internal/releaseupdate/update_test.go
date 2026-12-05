package releaseupdate

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestSignedReleaseDownload(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("synthetic package")
	digest := sha256.Sum256(content)
	var assetRequests atomic.Int32
	var index, response atomic.Value
	response.Store(content)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.json" {
			_, _ = w.Write(index.Load().([]byte))
			return
		}
		assetRequests.Add(1)
		_, _ = w.Write(response.Load().([]byte))
	}))
	defer server.Close()
	manifest := Manifest{Version: "1.2.0", Channel: "stable", Assets: []Asset{{
		OS: "darwin", Arch: "arm64", URL: server.URL + "/test.zip", Size: int64(len(content)), SHA256: hex.EncodeToString(digest[:]),
	}}}
	sign := func(m Manifest) {
		t.Helper()
		payload, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		signed, err := json.Marshal(Envelope{Payload: payload, Signature: ed25519.Sign(private, payload)})
		if err != nil {
			t.Fatal(err)
		}
		index.Store(signed)
	}
	client, err := New(server.Client(), server.URL+"/index.json", public)
	if err != nil {
		t.Fatal(err)
	}
	sign(manifest)
	release, err := client.Check(t.Context(), "stable", "1.1.0", "darwin", "arm64")
	if err != nil || release == nil {
		t.Fatalf("check: %+v %v", release, err)
	}
	if assetRequests.Load() != 0 {
		t.Fatal("checking the version downloaded an asset")
	}
	dir := t.TempDir()
	path, err := client.Download(t.Context(), release, dir)
	if err != nil {
		t.Fatal(err)
	}
	if downloaded, err := os.ReadFile(path); err != nil || string(downloaded) != string(content) {
		t.Fatalf("downloaded %q, %v", downloaded, err)
	}
	if same, err := client.Download(t.Context(), release, dir); err != nil || same != path {
		t.Fatalf("cached package: %q, %v", same, err)
	}
	if assetRequests.Load() != 1 || filepath.Ext(path) != ".zip" {
		t.Fatalf("asset requests %d, path %q", assetRequests.Load(), path)
	}
	if _, err := client.Check(t.Context(), "stable", "1.1.0", "windows", "amd64"); err == nil {
		t.Fatal("accepted missing platform package")
	}
	if got, err := client.Check(t.Context(), "stable", "1.2.0", "darwin", "arm64"); got != nil || err != nil {
		t.Fatalf("same version: %+v %v", got, err)
	}
	response.Store([]byte("Synthetic package"))
	if _, err := client.Download(t.Context(), release, t.TempDir()); err == nil {
		t.Fatal("accepted a mismatched hash")
	}
	var envelope Envelope
	if err := json.Unmarshal(index.Load().([]byte), &envelope); err != nil {
		t.Fatal(err)
	}
	envelope.Signature[0] ^= 1
	tampered, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	index.Store(tampered)
	if _, err := client.Check(t.Context(), "stable", "1.1.0", "darwin", "arm64"); err == nil {
		t.Fatal("accepted a bad signature")
	}
}
