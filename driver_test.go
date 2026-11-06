package s3storage

import (
	"strings"
	"testing"

	"github.com/kosatka-cms/kosatka/modulekit/testkit"
)

// publicSection - files.s3 of the tests (the keys come from the
// environment).
func publicSection(t *testing.T) map[string]any {
	t.Setenv("FILES_S3_ACCESS_KEY", "k")
	t.Setenv("FILES_S3_SECRET_KEY", "s")
	return map[string]any{"endpoint": "https://storage.example.com", "bucket": "site", "prefix": "public", "public_url": "https://cdn.example.com/site"}
}

// TestPublic - files.s3 gives the store of its bucket and the address the
// bucket serves the files at; no keys, no store.
func TestPublic(t *testing.T) {
	s, url, err := openPublic(testkit.FileStorageConfig(Name, map[string]any{"s3": publicSection(t)}))
	if err != nil || url != "https://cdn.example.com/site" || s.(*Store).String() != "s3://site/public/" {
		t.Fatalf("%v %q %v", s, url, err)
	}
	t.Setenv("FILES_S3_ACCESS_KEY", "")
	t.Setenv("FILES_S3_SECRET_KEY", "")
	if _, _, err := openPublic(testkit.FileStorageConfig(Name, map[string]any{"s3": map[string]any{"endpoint": "https://storage.example.com", "bucket": "b"}})); err == nil || !strings.Contains(err.Error(), "files.s3") {
		t.Errorf("no keys: %v", err)
	}
}

// TestPrivate - the private files' bucket is reached with files.s3's
// connection and never where the public files' address reaches.
func TestPrivate(t *testing.T) {
	for name, tc := range map[string]struct {
		publicStorage string
		priv          map[string]any
		ok            bool
	}{
		"another bucket":           {Name, map[string]any{"bucket": "site-private"}, true},
		"a prefix beside":          {Name, map[string]any{"bucket": "site", "prefix": "private"}, true},
		"public files on disk":     {"local", map[string]any{"bucket": "site"}, true},
		"the same prefix":          {Name, map[string]any{"bucket": "site", "prefix": "/public/"}, false},
		"inside the public prefix": {Name, map[string]any{"bucket": "site", "prefix": "public/forms"}, false},
		"the whole bucket":         {Name, map[string]any{"bucket": "site"}, false},
		"no bucket":                {Name, map[string]any{}, false},
	} {
		s, err := openPrivate(testkit.FileStorageConfig(tc.publicStorage, map[string]any{"s3": publicSection(t), "private_s3": tc.priv}))
		if (err == nil) != tc.ok || (tc.ok && s == nil) {
			t.Errorf("%s: %v %v", name, s, err)
		}
	}
}
