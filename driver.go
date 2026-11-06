// Package s3storage - the "s3" file storage of Kosatka: the site's public
// and private files in an S3-compatible bucket (AWS S3, Cloudflare R2,
// Yandex Object Storage, MinIO, ...). Importing the package registers it:
//
//	import _ "github.com/kosatka-cms/kosatka-storage-s3"
//
// (app module add github.com/kosatka-cms/kosatka-storage-s3 writes the
// import), then files.storage: s3 (FILES_STORAGE=s3) with files.s3, and
// files.private_storage: s3 with files.private_s3.
package s3storage

import (
	"fmt"
	"strings"

	"github.com/kosatka-cms/kosatka/modulekit"
	"github.com/kosatka-cms/kosatka/pkg/filestore"
)

// Name - files.storage's value choosing the storage.
const Name = "s3"

// Settings - the bucket of the public files: files.s3. The keys come only
// from the environment, never the config file.
type Settings struct {
	// Endpoint - the storage's address, e.g. https://storage.yandexcloud.net.
	Endpoint string `yaml:"endpoint" env:"FILES_S3_ENDPOINT"`
	Region   string `yaml:"region" env:"FILES_S3_REGION"`
	Bucket   string `yaml:"bucket" env:"FILES_S3_BUCKET"`
	// Prefix - the bucket's folder for this site's files ("" - its root).
	Prefix string `yaml:"prefix" env:"FILES_S3_PREFIX"`
	// PublicURL - where the bucket (or a CDN in front of it) serves the
	// files itself: the site redirects its files' addresses there. Empty -
	// the site serves them from the bucket.
	PublicURL string `yaml:"public_url" env:"FILES_S3_PUBLIC_URL"`
	// PathStyle - <endpoint>/<bucket> addresses (MinIO, some providers).
	PathStyle bool   `yaml:"path_style" env:"FILES_S3_PATH_STYLE"`
	AccessKey string `yaml:"-" env:"FILES_S3_ACCESS_KEY"`
	SecretKey string `yaml:"-" env:"FILES_S3_SECRET_KEY"`
}

// PrivateSettings - the bucket of the private files: files.private_s3,
// reached with files.s3's endpoint and keys. One the public files'
// address never reaches: another bucket, or a prefix outside theirs.
type PrivateSettings struct {
	Bucket string `yaml:"bucket" env:"FILES_PRIVATE_S3_BUCKET"`
	Prefix string `yaml:"prefix" env:"FILES_PRIVATE_S3_PREFIX"`
}

func init() {
	modulekit.AddFileStorage(modulekit.FileStorage{Name: Name, Public: openPublic, Private: openPrivate})
}

// openPublic - the public files' store and the address the bucket serves
// them at itself.
func openPublic(c modulekit.FileStorageConfig) (filestore.Store, string, error) {
	var s Settings
	if err := c.Decode("s3", &s); err != nil {
		return nil, "", err
	}
	store, err := New(Options{
		Endpoint: s.Endpoint, Region: s.Region, Bucket: s.Bucket, Prefix: s.Prefix,
		AccessKey: s.AccessKey, SecretKey: s.SecretKey, PathStyle: s.PathStyle,
		CacheControl: c.CacheControl,
	})
	if err != nil {
		return nil, "", fmt.Errorf("files.s3: %w", err)
	}
	return store, s.PublicURL, nil
}

// openPrivate - the private files' store: files.private_s3's bucket with
// files.s3's connection, never where the public files' address reaches.
func openPrivate(c modulekit.FileStorageConfig) (filestore.Store, error) {
	var s Settings
	if err := c.Decode("s3", &s); err != nil {
		return nil, err
	}
	var priv PrivateSettings
	if err := c.Decode("private_s3", &priv); err != nil {
		return nil, err
	}
	if c.PublicStorage == Name && priv.Bucket == s.Bucket && prefixesOverlap(s.Prefix, priv.Prefix) {
		return nil, fmt.Errorf("files.private_s3: the bucket %q and prefix %q reach the public files (files.s3): use another bucket or a prefix outside theirs", priv.Bucket, priv.Prefix)
	}
	store, err := New(Options{
		Endpoint: s.Endpoint, Region: s.Region, Bucket: priv.Bucket, Prefix: priv.Prefix,
		AccessKey: s.AccessKey, SecretKey: s.SecretKey, PathStyle: s.PathStyle,
	})
	if err != nil {
		return nil, fmt.Errorf("files.private_s3: %w", err)
	}
	return store, nil
}

// prefixesOverlap reports whether one bucket prefix holds the other
// ("" - the whole bucket - holds every one).
func prefixesOverlap(a, b string) bool {
	a, b = strings.Trim(a, "/"), strings.Trim(b, "/")
	return a == "" || b == "" || a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}
