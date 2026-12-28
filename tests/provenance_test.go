package provenance

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseProvenance(t *testing.T) {
	const repository = "vhco-pro/helm-release-example"
	const signer = "vhco-pro/helm-release-workflow/.github/workflows/helm.yml"
	tag, commit := os.Getenv("GITHUB_REF_NAME"), os.Getenv("GITHUB_SHA")
	if os.Getenv("GITHUB_REF_TYPE") != "tag" || tag == "" || commit == "" {
		t.Skip("requires an exact release tag")
	}
	work := t.TempDir()
	run(t, work, "gh", "release", "download", tag, "--repo", repository, "--dir", work)
	archive := "helm-workflow-example-" + strings.TrimPrefix(tag, "v") + ".tgz"
	digestFile := "digest.txt"
	checksums := fmt.Sprintf("%x  %s\n%x  %s\n",
		sha256.Sum256(read(t, work, archive)), archive,
		sha256.Sum256(read(t, work, digestFile)), digestFile,
	)
	if got := string(read(t, work, "release-checksums.txt")); got != checksums {
		t.Fatalf("release checksums = %q, want %q", got, checksums)
	}

	t.Setenv("DOCKER_CONFIG", filepath.Join(work, "docker"))
	login := exec.CommandContext(t.Context(), "docker", "login", "ghcr.io", "--username", os.Getenv("GITHUB_ACTOR"), "--password-stdin")
	login.Stdin = strings.NewReader(os.Getenv("GH_TOKEN"))
	if out, err := login.CombinedOutput(); err != nil {
		t.Fatalf("registry login: %v\n%s", err, out)
	}
	registry := strings.TrimSpace(string(read(t, work, digestFile)))
	for _, subject := range []string{archive, "oci://" + registry} {
		run(t, work, "gh", "attestation", "verify", subject,
			"--repo", repository, "--signer-workflow", signer,
			"--source-ref", "refs/tags/"+tag, "--source-digest", commit)
	}
}

func read(t *testing.T, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func run(t *testing.T, dir, tool string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), tool, args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", tool, args, err, output)
	}
}
