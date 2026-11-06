package s3storage

import "testing"

// TestNewChecks - New refuses an endpoint that isn't an http(s) address,
// no bucket, no keys or a prefix that isn't a folder name.
func TestNewChecks(t *testing.T) {
	for _, cfg := range []Options{
		{Endpoint: "storage.example.com", Bucket: "b", AccessKey: "k", SecretKey: "s"},
		{Endpoint: "https://storage.example.com", AccessKey: "k", SecretKey: "s"},
		{Endpoint: "https://storage.example.com", Bucket: "b"},
		{Endpoint: "https://storage.example.com", Bucket: "b", AccessKey: "k", SecretKey: "s", Prefix: "../x"},
	} {
		if _, err := New(cfg); err == nil {
			t.Errorf("%+v: accepted", cfg)
		}
	}
}
