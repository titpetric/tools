package modproxy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/modfile"
)

const DefaultProxy = "https://proxy.golang.org"

type Info struct {
	Path    string `json:"Path"`
	Version string `json:"Version"`

	Size int64 `json:"Size,omitempty"`

	Published time.Time `json:"Published,omitzero"`
	Latest    string    `json:"Latest,omitempty"`

	LatestPublished time.Time `json:"LatestPublished,omitzero"`

	Requires []string `json:"Requires,omitempty"`

	Err string `json:"Err,omitempty"`
}

func (i Info) Behind() bool {
	return i.Latest != "" && i.Version != "" && i.Latest != i.Version
}

func (i Info) Age(now time.Time) time.Duration {
	if i.Published.IsZero() {
		return 0
	}
	return now.Sub(i.Published)
}

type Client struct {
	Proxy string
	HTTP  *http.Client

	Private []string

	Sizes *Cache

	Offline bool

	mu    sync.Mutex
	known map[string]Info
}

func New() *Client {
	return &Client{
		Proxy:   proxyFromEnv(),
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		Private: privateFromEnv(),
		Sizes:   OpenCache(DefaultCachePath()),
		known:   map[string]Info{},
	}
}

func (c *Client) Flush() error {
	return c.Sizes.Save()
}

func (c *Client) Lookup(ctx context.Context, path, version string) Info {
	key := path + "@" + version

	c.mu.Lock()
	if info, seen := c.known[key]; seen {
		c.mu.Unlock()
		return info
	}
	c.mu.Unlock()

	info := c.ask(ctx, path, version)

	c.mu.Lock()
	if c.known == nil {
		c.known = map[string]Info{}
	}
	c.known[key] = info
	c.mu.Unlock()

	return info
}

func (c *Client) LookupAll(ctx context.Context, modules map[string]string) map[string]Info {
	return each(ctx, modules, c.Lookup)
}

func (c *Client) SizeAll(ctx context.Context, modules map[string]string) map[string]int64 {
	return each(ctx, modules, c.SizeOf)
}

func (c *Client) SizeOf(ctx context.Context, path, version string) int64 {
	if size, known := c.Sizes.Size(path, version); known {
		return size
	}

	if c.Offline || c.Proxy == "" || c.private(path) {
		return 0
	}
	escaped, err := escapePath(path)
	if err != nil {
		return 0
	}

	size, err := c.size(ctx, escaped, version)
	if err != nil {
		return 0
	}

	c.Sizes.Add(path, version, size)
	return size
}

func each[T any](ctx context.Context, modules map[string]string, ask func(context.Context, string, string) T) map[string]T {
	const workers = 8

	type question struct{ path, version string }
	type answer struct {
		path string
		of   T
	}

	queue := make(chan question)
	out := make(chan answer)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for q := range queue {
				out <- answer{path: q.path, of: ask(ctx, q.path, q.version)}
			}
		}()
	}

	go func() {
		for path, version := range modules {
			queue <- question{path, version}
		}
		close(queue)
		wg.Wait()
		close(out)
	}()

	answers := make(map[string]T, len(modules))
	for one := range out {
		answers[one.path] = one.of
	}
	return answers
}

func (c *Client) ask(ctx context.Context, path, version string) Info {
	info := Info{Path: path, Version: version}

	if size, known := c.Sizes.Size(path, version); known {
		info.Size = size
	}

	if c.Offline || c.Proxy == "" || c.private(path) {
		info.Err = "not asked: the run is offline, the module is private, or no proxy is configured"
		return info
	}

	escaped, err := escapePath(path)
	if err != nil {
		info.Err = err.Error()
		return info
	}

	if info.Size == 0 {
		if size, err := c.size(ctx, escaped, version); err != nil {
			info.Err = err.Error()
		} else {
			info.Size = size
			c.Sizes.Add(path, version, size)
		}
	}

	if published, err := c.published(ctx, escaped, version); err == nil {
		info.Published = published
	}

	if latest, published, err := c.latest(ctx, escaped); err == nil {
		info.Latest = latest
		info.LatestPublished = published
	}

	if requires, err := c.requires(ctx, escaped, version); err == nil {
		info.Requires = requires
	}

	return info
}

func (c *Client) requires(ctx context.Context, escaped, version string) ([]string, error) {
	response, err := c.do(ctx, http.MethodGet, fmt.Sprintf("%s/%s/@v/%s.mod", c.Proxy, escaped, version))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	parsed, err := modfile.Parse("go.mod", body, nil)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(parsed.Require))
	for _, require := range parsed.Require {
		out = append(out, require.Mod.Path)
	}
	sort.Strings(out)

	return out, nil
}

func (c *Client) size(ctx context.Context, escaped, version string) (int64, error) {
	response, err := c.do(ctx, http.MethodHead, fmt.Sprintf("%s/%s/@v/%s.zip", c.Proxy, escaped, version))
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()

	length := response.Header.Get("Content-Length")
	if length == "" {
		return 0, fmt.Errorf("the proxy reported no size")
	}
	return strconv.ParseInt(length, 10, 64)
}

func (c *Client) published(ctx context.Context, escaped, version string) (time.Time, error) {
	var out struct{ Time time.Time }
	err := c.json(ctx, fmt.Sprintf("%s/%s/@v/%s.info", c.Proxy, escaped, version), &out)
	return out.Time, err
}

func (c *Client) latest(ctx context.Context, escaped string) (string, time.Time, error) {
	var out struct {
		Version string
		Time    time.Time
	}
	err := c.json(ctx, fmt.Sprintf("%s/%s/@latest", c.Proxy, escaped), &out)
	return out.Version, out.Time, err
}

func (c *Client) json(ctx context.Context, url string, into any) error {
	response, err := c.do(ctx, http.MethodGet, url)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, into)
}

func (c *Client) do(ctx context.Context, method, url string) (*http.Response, error) {
	if c.Offline {
		return nil, fmt.Errorf("the run is offline")
	}

	request, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}

	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("the proxy answered %s", response.Status)
	}
	return response, nil
}

func (c *Client) private(path string) bool {
	for _, prefix := range c.Private {
		if prefix == "" {
			continue
		}
		if path == prefix || strings.HasPrefix(path, strings.TrimSuffix(prefix, "/*")) {
			return true
		}
	}
	return false
}

func escapePath(path string) (string, error) {
	var out strings.Builder

	for _, r := range path {
		if r >= 'A' && r <= 'Z' {
			out.WriteByte('!')
			out.WriteRune(r + ('a' - 'A'))
			continue
		}
		out.WriteRune(r)
	}

	if _, err := url.Parse(out.String()); err != nil {
		return "", err
	}
	return out.String(), nil
}

func proxyFromEnv() string {
	value := os.Getenv("GOPROXY")
	if value == "" {
		return DefaultProxy
	}

	for _, entry := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '|' }) {
		entry = strings.TrimSpace(entry)
		switch entry {
		case "", "direct", "off":
			continue
		}
		return strings.TrimSuffix(entry, "/")
	}

	return ""
}

func privateFromEnv() []string {
	var out []string

	for _, name := range []string{"GOPRIVATE", "GONOPROXY"} {
		for _, entry := range strings.Split(os.Getenv(name), ",") {
			if entry = strings.TrimSpace(entry); entry != "" {
				out = append(out, entry)
			}
		}
	}

	return out
}
