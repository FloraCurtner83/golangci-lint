package config

import (
	"io/ioutil"
	"os"
	"testing"
)

func TestReader_MigrateDeprecatedLinters(t *testing.T) {
	tests := []struct {
		name        string
		yamlContent string
		wantErr     bool
		validate    func(*testing.T, *Config)
	}{
		{
			name: "nil value for deprecated linter",
			yamlContent: `
linters-settings:
  deadcode:
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if _, ok := cfg.LintersSettings["deadcode"]; ok {
					t.Error("expected deadcode to be deleted")
				}
			},
		},
		{
			name: "empty map for deprecated linter",
			yamlContent: `
linters-settings:
  deadcode: {}
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if _, ok := cfg.LintersSettings["deadcode"]; ok {
					t.Error("expected deadcode to be deleted")
				}
			},
		},
		{
			name: "invalid type for deprecated linter",
			yamlContent: `
linters-settings:
  deadcode: "string-value"
`,
			wantErr: true,
		},
		{
			name: "valid migration to unused",
			yamlContent: `
linters-settings:
  deadcode:
    foo: bar
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if _, ok := cfg.LintersSettings["deadcode"]; ok {
					t.Error("expected deadcode to be deleted")
				}
				unused, ok := cfg.LintersSettings["unused"]
				if !ok {
					t.Fatal("expected unused settings to exist")
				}
				unusedMap, ok := unused.(map[string]interface{})
				if !ok {
					t.Fatal("expected unused settings to be a map")
				}
				if unusedMap["foo"] != "bar" {
					t.Errorf("expected unused.foo to be 'bar', got %v", unusedMap["foo"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile, err := ioutil.TempFile("", "config-*.yaml")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.Write([]byte(tt.yamlContent)); err != nil {
				t.Fatal(err)
			}
			tmpFile.Close()

			reader := NewReader(tmpFile.Name())
			cfg, err := reader.Read()
			if (err != nil) != tt.wantErr {
				t.Errorf("Read() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, cfg)
			}
		})
	}
}
