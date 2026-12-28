package provenance

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	repository      = "vhco-pro/crossplane-release-example"
	signer          = "vhco-pro/crossplane-release-workflow/.github/workflows/crossplane.yml"
	rehearsalTag    = "v0.0.1"
	rehearsalCommit = "c254cf8332746ed8c4f9f3096b58bfee894c9ce3"
)

func TestReleaseProvenance(t *testing.T) {
	tag, commit := rehearsalTag, rehearsalCommit
	if os.Getenv("GITHUB_REF_TYPE") == "tag" {
		tag, commit = os.Getenv("GITHUB_REF_NAME"), os.Getenv("GITHUB_SHA")
	}
	work := t.TempDir()
	run(t, work, "gh", "release", "download", tag, "--repo", repository, "--dir", work)
	checksums(t, work)

	chart := filepath.Join(work, "crossplane-provenance-example-"+strings.TrimPrefix(tag, "v")+".tgz")
	bundle := filepath.Join(work, "sha256:"+digest(t, chart)+".jsonl")
	run(t, work, "gh", "attestation", "download", chart, "--repo", repository, "--limit", "1")
	root := filepath.Join(work, "trusted_root.jsonl")
	trustedRoot := run(t, work, "gh", "attestation", "trusted-root")
	if err := os.WriteFile(root, trustedRoot, 0o600); err != nil {
		t.Fatal(err)
	}
	bundleFlags := []string{"--bundle", bundle, "--custom-trusted-root", root}
	policy := []string{"--repo", repository, "--signer-workflow", signer, "--source-ref", "refs/tags/" + tag, "--source-digest", commit}
	verify := func(subject string, flags ...string) []string {
		return append(append([]string{"attestation", "verify", subject}, policy...), flags...)
	}
	run(t, work, "gh", verify(chart, bundleFlags...)...)
	run(t, work, "gh", verify(filepath.Join(work, "docs.zip"))...)
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Setenv("DOCKER_CONFIG", filepath.Join(work, "docker"))
		cmd := exec.CommandContext(t.Context(), "docker", "login", "ghcr.io", "--username", os.Getenv("GITHUB_ACTOR"), "--password-stdin")
		cmd.Stdin = strings.NewReader(os.Getenv("GH_TOKEN"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("registry login: %v\n%s", err, out)
		}
	}
	registry := strings.TrimSpace(string(read(t, filepath.Join(work, "digest.txt"))))
	run(t, work, "gh", verify("oci://"+registry)...)

	if err := os.WriteFile(chart, append(read(t, chart), []byte("\nmodified\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "gh", verify(chart, bundleFlags...)...)
	var denied *exec.ExitError
	if out, err := cmd.CombinedOutput(); !errors.As(err, &denied) || denied.ExitCode() != 1 {
		t.Fatalf("expected the original attestation to reject a modified chart digest, got %v\n%s", err, out)
	}
}

func run(t *testing.T, dir, tool string, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), tool, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("%s %v: %v\n%s", tool, args, err, exit.Stderr)
		}
		t.Fatal(err)
	}
	return out
}

func checksums(t *testing.T, work string) {
	t.Helper()
	count := 0
	for line := range strings.Lines(string(read(t, filepath.Join(work, "checksums.txt")))) {
		fields := strings.Fields(line)
		if len(fields) != 2 || !filepath.IsLocal(fields[1]) || filepath.Base(fields[1]) != fields[1] {
			t.Fatalf("invalid checksum entry %q", line)
		}
		if got := digest(t, filepath.Join(work, fields[1])); got != fields[0] {
			t.Errorf("%s digest = %s, want %s", fields[1], got, fields[0])
		}
		count++
	}
	if count != 3 {
		t.Fatalf("expected checksums for three release files, got %d", count)
	}
}

func digest(t *testing.T, path string) string {
	t.Helper()
	return fmt.Sprintf("%x", sha256.Sum256(read(t, path)))
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
