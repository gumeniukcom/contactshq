package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// carddav.path_prefix no longer exists: the CardDAV server is always mounted at /dav. A key left
// behind with the old default is harmless. Anything else means the deployment had moved the
// mount, and starting anyway would serve /dav to clients that are still asking for the old path.
func TestLoad_RefusesARemovedPathPrefixThatMovedTheMount(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"the old default is harmless", "/dav", false},
		{"another mount is refused", "/carddav", true},
		{"an empty value is not a setting", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			body := "auth:\n  jwt_secret: \"" + validSecret + "\"\ncarddav:\n  path_prefix: \"" +
				tc.value + "\"\n  max_resource_bytes: 1048576\n"
			err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o600)
			if err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir) // load() looks for a config file relative to the working directory

			cfg, err := Load()
			if tc.wantErr {
				if !errors.Is(err, ErrRemovedSetting) {
					t.Fatalf("Load() = %v, want ErrRemovedSetting", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load(): %v", err)
			}
			if cfg.CardDAV.MaxResourceBytes != 1<<20 {
				t.Errorf("carddav.max_resource_bytes = %d, want the value from the file", cfg.CardDAV.MaxResourceBytes)
			}
		})
	}
}
