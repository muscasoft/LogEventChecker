// Package cache persists LogEventChecker's parsed results across runs so
// that packages whose files haven't changed don't need to be re-analyzed.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"

	"logeventchecker/internal/model"
)

// CurrentSchemaVersion identifies the current on-disk cache format. Bump it
// whenever Cache, PackageCache, or the types they reference change in a way
// that makes an older cache file unsafe to reuse.
const CurrentSchemaVersion = 1

// Cache is the on-disk representation of a previous run's results, used to
// skip re-parsing packages whose files haven't changed. LogPkg and
// SchemaVersion record what the cache was built against, so a caller can
// detect a mismatch (e.g. a different -logpkg) and discard stale entries.
type Cache struct {
	path          string
	LogPkg        string                  `json:"log_pkg"`
	SchemaVersion int                     `json:"schema_version"`
	Packages      map[string]PackageCache `json:"packages"`
}

// PackageCache holds the cached parse results for a single package,
// together with the file hashes used to detect whether it has changed.
type PackageCache struct {
	PackagePath string                 `json:"package_path"`
	FileHashes  map[string]string      `json:"file_hashes"`
	Events      map[string]model.Event `json:"events"`
	Usages      []model.Usage          `json:"usages"`
}

// ── Cache ───────────────────────────────────────────────────────────────//

// NewCache returns an empty Cache, ready to be populated.
func NewCache(path string) *Cache {
	return &Cache{
		path:     path,
		Packages: map[string]PackageCache{},
	}
}

// Load reads the cache file at path. A missing file is not an error and
// yields an empty Cache ready to be populated.
func (c *Cache) Load() error {
	b, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if err := json.Unmarshal(b, c); err != nil {
		return err
	}
	if c.Packages == nil {
		c.Packages = map[string]PackageCache{}
	}
	return nil
}

// Save writes c to the cache file at path, creating parent directories as
// needed.
func (c *Cache) Save() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, b, 0o644)
}

// HashFile returns the hex-encoded SHA-256 hash of the file at path.
func HashFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// Prune removes any cached package entries whose path is not in keep. It's
// meant to be called once per run with the set of packages the current
// scan actually matched, so packages that were deleted or renamed since
// the last run don't linger in the cache file forever.
func (c *Cache) Prune(keep map[string]struct{}) {
	for path := range c.Packages {
		if _, ok := keep[path]; !ok {
			delete(c.Packages, path)
		}
	}
}

// ── PackageCache ────────────────────────────────────────────────────────//

// SameFileHashes reports whether pc's recorded file hashes are identical to
// other.
func (pc *PackageCache) SameFileHashes(other map[string]string) bool {
	if len(pc.FileHashes) != len(other) {
		return false
	}
	for file, hash := range pc.FileHashes {
		if other[file] != hash {
			return false
		}
	}
	return true
}
