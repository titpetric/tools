package modproxy

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/goccy/go-yaml"
)

const CacheName = "splint/sizes.yml"

type Cache struct {
	Path string

	mu      sync.Mutex
	modules map[string]*cachedModule
	dirty   bool
}

type cachedModule struct {
	Size int64 `yaml:"size"`

	Versions map[string]int64 `yaml:"versions,omitempty"`
}

func DefaultCachePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, CacheName)
}

func OpenCache(path string) *Cache {
	cache := &Cache{Path: path, modules: map[string]*cachedModule{}}

	data, err := os.ReadFile(path)
	if err != nil {
		return cache
	}

	var modules map[string]*cachedModule
	if err := yaml.Unmarshal(data, &modules); err != nil {
		return cache
	}

	for path, module := range modules {
		if module != nil {
			cache.modules[path] = module
		}
	}

	return cache
}

func (c *Cache) Size(path, version string) (int64, bool) {
	if c == nil {
		return 0, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	module, known := c.modules[path]
	if !known {
		return 0, false
	}

	if size, exact := module.Versions[version]; exact && size > 0 {
		return size, true
	}
	if module.Size > 0 {
		return module.Size, true
	}
	return 0, false
}

func (c *Cache) Add(path, version string, size int64) {
	if c == nil || size <= 0 || path == "" || version == "" {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	module, known := c.modules[path]
	if !known {
		module = &cachedModule{Versions: map[string]int64{}}
		c.modules[path] = module
	}
	if module.Versions == nil {
		module.Versions = map[string]int64{}
	}

	if module.Versions[version] == size {
		return
	}

	module.Versions[version] = size
	module.Size = mean(module.Versions)
	c.dirty = true
}

func (c *Cache) Save() error {
	if c == nil || c.Path == "" {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.dirty {
		return nil
	}

	data, err := yaml.Marshal(c.modules)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
		return err
	}

	tmp := c.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}

	if err := validate(tmp, len(c.modules)); err != nil {
		os.Remove(tmp)
		return err
	}

	if err := os.Rename(tmp, c.Path); err != nil {
		os.Remove(tmp)
		return err
	}

	c.dirty = false
	return nil
}

func validate(path string, modules int) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var read map[string]*cachedModule
	if err := yaml.Unmarshal(data, &read); err != nil {
		return fmt.Errorf("the cache written to %s does not parse: %w", path, err)
	}
	if len(read) != modules {
		return fmt.Errorf("the cache written to %s holds %d modules, want %d", path, len(read), modules)
	}

	return nil
}

func mean(versions map[string]int64) int64 {
	var total, count int64

	for _, size := range versions {
		if size <= 0 {
			continue
		}
		total += size
		count++
	}

	if count == 0 {
		return 0
	}
	return total / count
}

func (c *Cache) Modules() []string {
	if c == nil {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	out := make([]string, 0, len(c.modules))
	for path := range c.modules {
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}
