package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Only the sandbox build substitutes this file's endpoints at compile time.
const windowsReleaseAPI = "https://api.github.com/repos/" + DefaultRepo + "/releases"
const windowsAssets = "https://github.com/" + DefaultRepo + "/releases/download"
const maxSetupSize = 128 << 20

var (
	ErrNoNewVersion  = errors.New("no newer Windows release")
	ErrNoInstaller   = errors.New("no signed Windows installer")
	ErrInstallerHash = errors.New("Windows installer hash or size mismatch")
	versionPattern   = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)
)

type WindowsRelease struct {
	Manifest Manifest
	file     File
	url      string
}

func IsVersion(version string) bool { return versionPattern.MatchString(version) }

func Newer(candidate, current string) bool {
	if !IsVersion(candidate) || !IsVersion(current) {
		return false
	}
	a, b := strings.Split(candidate, "."), strings.Split(current, ".")
	for i := range a {
		left, _ := strconv.Atoi(a[i])
		right, _ := strconv.Atoi(b[i])
		if left != right {
			return left > right
		}
	}
	return false
}

func windowsSetupName(version string) string {
	return "Exitnode-" + version + "-windows-x64-setup.exe"
}

// GPT: Accept only the uniquely named Windows installer covered by a valid release signature.
func signedSetup(m *Manifest, version string) (File, error) {
	if !IsVersion(version) || m.Version != version {
		return File{}, ErrVersion
	}
	if err := Verify(PublicKey, m); err != nil {
		return File{}, err
	}
	name := windowsSetupName(version)
	var match File
	for _, f := range m.Files {
		if f.Name != name {
			continue
		}
		raw, err := hex.DecodeString(f.SHA256)
		if match.Name != "" || err != nil || len(raw) != sha256.Size || f.Size <= 0 || f.Size > maxSetupSize {
			return File{}, ErrNoInstaller
		}
		match = f
	}
	if match.Name == "" {
		return File{}, ErrNoInstaller
	}
	return match, nil
}

func windowsReleaseClient(timeout time.Duration) *http.Client {
	allowed := make(map[string]bool)
	for _, raw := range []string{windowsReleaseAPI, windowsAssets} {
		u, _ := url.Parse(raw)
		allowed[u.Scheme+"://"+u.Host] = true
	}
	if allowed["https://github.com"] {
		allowed["https://release-assets.githubusercontent.com"] = true
		allowed["https://objects.githubusercontent.com"] = true
	}
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 5 || r.URL.User != nil || !allowed[r.URL.Scheme+"://"+r.URL.Host] {
				return errors.New("unexpected release redirect")
			}
			return nil
		},
	}
}

// GPT: Resolve both sides of an update through the fixed release repository.
func WindowsInstaller(ctx context.Context, current string, rollback bool) (*WindowsRelease, error) {
	if !IsVersion(current) {
		return nil, ErrVersion
	}
	query := "/latest"
	if rollback {
		query = "/tags/v" + current
	}
	client := windowsReleaseClient(15 * time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, windowsReleaseAPI+query, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "exitnode-update")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release metadata: %s", resp.Status)
	}
	var release struct {
		Tag    string                  `json:"tag_name"`
		Assets []struct{ Name string } `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release); err != nil {
		return nil, err
	}
	version := strings.TrimPrefix(release.Tag, "v")
	if !IsVersion(version) || release.Tag != "v"+version || rollback && version != current {
		return nil, ErrVersion
	}
	if !rollback && !Newer(version, current) {
		return nil, ErrNoNewVersion
	}
	names := make([]string, 0, len(release.Assets))
	for _, asset := range release.Assets {
		names = append(names, asset.Name)
	}
	if !slices.Contains(names, ManifestName) || !slices.Contains(names, windowsSetupName(version)) {
		return nil, ErrNoInstaller
	}
	base := windowsAssets + "/" + release.Tag + "/"
	m, err := download(ctx, client, base+ManifestName)
	if err != nil {
		return nil, err
	}
	f, err := signedSetup(m, version)
	if err != nil {
		return nil, err
	}
	return &WindowsRelease{Manifest: *m, file: f, url: base + f.Name}, nil
}

// GPT: Stage a complete installer and its manifest for independent verification by the helper.
func (r *WindowsRelease) Stage(ctx context.Context, dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "exitnode-update")
	resp, err := windowsReleaseClient(90 * time.Second).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("installer download: %s", resp.Status)
	}
	path := filepath.Join(dir, r.file.Name)
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	verifyErr := copyVerified(dst, resp.Body, r.file)
	if closeErr := dst.Close(); closeErr != nil || verifyErr != nil {
		_ = os.Remove(path)
		return errors.Join(verifyErr, closeErr)
	}
	raw, err := json.Marshal(r.Manifest)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, ManifestName), raw, 0o600)
}

func copyVerified(dst io.Writer, src io.Reader, f File) error {
	sum := sha256.New()
	size, err := io.Copy(io.MultiWriter(dst, sum), io.LimitReader(src, f.Size+1))
	if err != nil {
		return err
	}
	if size != f.Size || !strings.EqualFold(hex.EncodeToString(sum.Sum(nil)), f.SHA256) {
		return ErrInstallerHash
	}
	return nil
}

// GPT: Verify exact bytes and the signed version again before running a staged installer.
func VerifiedSetup(dir, version string) (string, error) {
	manifest, err := os.Open(filepath.Join(dir, ManifestName))
	if err != nil {
		return "", err
	}
	defer manifest.Close()
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(manifest, maxManifest)).Decode(&m); err != nil {
		return "", err
	}
	f, err := signedSetup(&m, version)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, f.Name)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != f.Size {
		return "", ErrInstallerHash
	}
	src, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer src.Close()
	if err := copyVerified(io.Discard, src, f); err != nil {
		return "", err
	}
	return path, nil
}
