// Package releaseupdate stages packages named by an authenticated release index.
package releaseupdate

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/tangoui/yingxia-player/internal/netget"
	"golang.org/x/mod/semver"
)

type Envelope struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"`
}

type Manifest struct {
	Version string  `json:"version"`
	Channel string  `json:"channel"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Release struct {
	Version string
	client  *Client
	asset   Asset
	name    string
}

type Client struct {
	http  http.Client
	index *url.URL
	key   ed25519.PublicKey
}

func New(client *http.Client, index string, key ed25519.PublicKey) (*Client, error) {
	u, err := url.Parse(index)
	if err != nil || !netget.IsHTTP(u) || u.Scheme != "https" || u.User != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("更新服务缺少可信配置")
	}
	if client == nil {
		client = http.DefaultClient
	}
	base := *client
	base.CheckRedirect = func(req *http.Request, from []*http.Request) error {
		if len(from) >= 8 || !sameOrigin(u, req.URL) {
			return errors.New("更新服务重定向至其他来源")
		}
		return nil
	}
	return &Client{http: base, index: u, key: append(ed25519.PublicKey(nil), key...)}, nil
}

func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && strings.EqualFold(a.Host, b.Host) && b.User == nil
}

func (c *Client) Check(ctx context.Context, channel, current, goos, arch string) (*Release, error) {
	index := *c.index
	query := index.Query()
	query.Set("channel", channel)
	index.RawQuery = query.Encode()
	body, _, err := netget.Get(ctx, &c.http, index.String(), "", 256<<10)
	if err != nil {
		return nil, err
	}
	var envelope Envelope
	if err := json.Unmarshal(body, &envelope); err != nil || !ed25519.Verify(c.key, envelope.Payload, envelope.Signature) {
		return nil, errors.New("更新清单验签失败")
	}
	var manifest Manifest
	if err := json.Unmarshal(envelope.Payload, &manifest); err != nil || manifest.Channel != channel {
		return nil, errors.New("更新清单渠道无效")
	}
	version, currentVersion := "v"+manifest.Version, "v"+current
	if !semver.IsValid(version) || !semver.IsValid(currentVersion) || semver.Canonical(version) != version ||
		channel == "stable" && semver.Prerelease(version) != "" {
		return nil, errors.New("更新版本无效")
	}
	if semver.Compare(version, currentVersion) <= 0 {
		return nil, nil
	}
	var release *Release
	for _, asset := range manifest.Assets {
		if asset.OS != goos || asset.Arch != arch {
			continue
		}
		u, err := url.Parse(asset.URL)
		if err != nil || !sameOrigin(c.index, u) {
			return nil, errors.New("更新包来源无效")
		}
		digest, digestErr := hex.DecodeString(asset.SHA256)
		ext := packageExtension(goos, u.Path)
		if release != nil || ext == "" || digestErr != nil || len(digest) != sha256.Size || asset.Size <= 0 || asset.Size > 2<<30 {
			return nil, errors.New("更新包平台、大小或校验信息无效")
		}
		release = &Release{Version: manifest.Version, client: c, asset: asset, name: "yingxia-" + manifest.Version + "-" + goos + "-" + arch + ext}
	}
	if release == nil {
		return nil, errors.New("没有适用于当前平台的更新包")
	}
	return release, nil
}

func packageExtension(goos, path string) string {
	extensions := map[string][]string{
		"darwin": {".dmg", ".zip"}, "windows": {".msi", ".exe", ".zip"},
		"linux": {".tar.gz", ".deb", ".rpm", ".AppImage"},
	}
	for _, ext := range extensions[goos] {
		if strings.HasSuffix(path, ext) {
			return ext
		}
	}
	return ""
}

func (c *Client) Download(ctx context.Context, release *Release, dir string) (string, error) {
	if release == nil || release.client != c {
		return "", errors.New("更新包缺少有效签名")
	}
	path := filepath.Join(dir, release.name)
	if cachedPackage(path, release.asset) {
		return path, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, release.asset.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("无法下载更新包")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	temp, err := os.CreateTemp(dir, ".download-")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(temp, hash), io.LimitReader(resp.Body, release.asset.Size+1))
	closeErr := temp.Close()
	if copyErr != nil || closeErr != nil {
		return "", errors.Join(copyErr, closeErr)
	}
	if written != release.asset.Size || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), release.asset.SHA256) {
		return "", errors.New("更新包校验失败")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

func cachedPackage(path string, asset Asset) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != asset.Size {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	hash := sha256.New()
	read, err := io.Copy(hash, io.LimitReader(file, asset.Size+1))
	return err == nil && read == asset.Size && strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), asset.SHA256)
}
