package config

import (
	"flag"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func wantWith(change func(c *Conf)) Conf {
	c := Conf{
		BaseURL:         "http://localhost:8080",
		ServerAddress:   "localhost:8080",
		FileStoragePath: "./shorten_data.json",
	}
	if change != nil {
		change(&c)
	}
	return c
}

func TestConf_Init(t *testing.T) {

	tests := []struct {
		name        string
		withWant    func(c *Conf)
		commandLine string
		wantError   bool
		env         map[string]string
	}{
		{
			name:        "default flags",
			withWant:    nil,
			commandLine: "",
			env:         map[string]string{},
			wantError:   false,
		},
		{
			name: "correct flags a b f",
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8081"
				c.ServerAddress = "localhost:8081"
				c.FileStoragePath = "./my_data.json"
			},
			commandLine: "-a localhost:8081 -b http://localhost:8081 -f ./my_data.json",
			env:         map[string]string{},
			wantError:   false,
		},
		{
			name: "correct flag a",
			withWant: func(c *Conf) {
				c.ServerAddress = "localhost:8081"
			},
			commandLine: "-a localhost:8081",
			env:         map[string]string{},
			wantError:   false,
		},
		{
			name: "correct flag b",
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8081"
			},
			commandLine: "-b http://localhost:8081",
			env:         map[string]string{},
			wantError:   false,
		},
		{
			name: "correct flag f",
			withWant: func(c *Conf) {
				c.FileStoragePath = "./current_data.json"
			},
			commandLine: "-f ./current_data.json",
			env:         map[string]string{},
			wantError:   false,
		},
		{
			name:        "undefined flag",
			commandLine: "-x 123",
			env:         map[string]string{},
			wantError:   true,
		},
		{
			name: "env server address, base url and file path",
			env: map[string]string{
				"BASE_URL":          "http://localhost:8181",
				"SERVER_ADDRESS":    "localhost:8282",
				"FILE_STORAGE_PATH": "./new_data.json",
			},
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8181"
				c.ServerAddress = "localhost:8282"
				c.FileStoragePath = "./new_data.json"
			},
		},
		{
			name: "env server address",
			env: map[string]string{
				"SERVER_ADDRESS": "localhost:8282",
			},
			withWant: func(c *Conf) {
				c.ServerAddress = "localhost:8282"
			},
		},
		{
			name:        "server address env and command line flag",
			commandLine: "-a localhost:8383",
			env: map[string]string{
				"SERVER_ADDRESS": "localhost:8282",
			},
			withWant: func(c *Conf) {
				c.ServerAddress = "localhost:8282"
			},
		},
		{
			name:        "base url env and command line flag",
			commandLine: "-b http://localhost:8383",
			env: map[string]string{
				"BASE_URL": "http://localhost:8484",
			},
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8484"
			},
		},
		{
			name:        "base url env, server address command line flag",
			commandLine: "-a localhost:8585",
			env: map[string]string{
				"BASE_URL": "http://localhost:8484",
			},
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8484"
				c.ServerAddress = "localhost:8585"
			},
		},
		{
			name:        "empty env with flags",
			commandLine: "-a localhost:8585 -b http://localhost:8585 -f ./links.json",
			env: map[string]string{
				"BASE_URL":          "",
				"SERVER_ADDRESS":    "",
				"FILE_STORAGE_PATH": "",
			},
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8585"
				c.ServerAddress = "localhost:8585"
				c.FileStoragePath = "./links.json"
			},
		},
		{
			name:        "base url flag error",
			commandLine: "-a localhost:8585 -b localhost:8585",
			wantError:   true,
		},
		{
			name:        "priority env",
			commandLine: "-a localhost:8585 -b http://localhost:8585 -f ./links.json",
			env: map[string]string{
				"BASE_URL":          "http://localhost:8686",
				"SERVER_ADDRESS":    "localhost:8686",
				"FILE_STORAGE_PATH": "./new_data.json",
			},
			wantError: false,
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8686"
				c.ServerAddress = "localhost:8686"
				c.FileStoragePath = "./new_data.json"
			},
		},
		{
			name:        "base url: valid env, invalid flag",
			commandLine: "-b localhost:8585",
			env: map[string]string{
				"BASE_URL": "http://localhost:8686",
			},
			wantError: false,
			withWant: func(c *Conf) {
				c.BaseURL = "http://localhost:8686"
			},
		},
		{
			name: "invalid base url env",
			env: map[string]string{
				"BASE_URL": "localhost:8686",
			},
			wantError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := &Conf{}
			err := conf.Init(strings.Fields(tt.commandLine), func(key string) string {
				return tt.env[key]
			})
			if tt.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			want := wantWith(tt.withWant)
			assert.Equal(t, &want, conf)
		})
	}
}

func TestConf_HelpFlag(t *testing.T) {
	conf := &Conf{}
	err := conf.Init(strings.Fields("-h"), func(_ string) string {
		return ""
	})
	require.ErrorIs(t, err, flag.ErrHelp)
}

func TestConf_ValidateBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		err     error
	}{
		{
			name:    "valid without slash",
			baseURL: "http://localhost:8080",
			err:     nil,
		},
		{
			name:    "valid with slash",
			baseURL: "http://localhost:8080/",
			err:     nil,
		},
		{
			name:    "valid https",
			baseURL: "https://localhost:8080/",
			err:     nil,
		},
		{
			name:    "invalid schema",
			baseURL: "localhost:8080",
			err:     errInvalidScheme,
		},
		{
			name:    "invalid uri",
			baseURL: "testtest",
			err:     errParseURI,
		},
		{
			name:    "invalid host",
			baseURL: "http:///",
			err:     errInvalidHost,
		},
		{
			name:    "invalid path",
			baseURL: "http://localhost:8080/s",
			err:     errInvalidPath,
		},
		{
			name:    "invalid query",
			baseURL: "http://localhost:8080?x1",
			err:     errInvalidQuery,
		},
		{
			name:    "invalid query empty",
			baseURL: "http://localhost:8080?",
			err:     errInvalidQuery,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBaseURL(tt.baseURL)
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestConf_Init_EmptyServerAddress(t *testing.T) {
	conf := &Conf{}
	err := conf.Init([]string{"-a", ""}, func(_ string) string {
		return ""
	})
	require.ErrorIs(t, err, errEmptyFlagServerAddress)
}

func TestConf_Init_EmptyStoragePath(t *testing.T) {
	conf := &Conf{}
	err := conf.Init([]string{"-f", ""}, func(_ string) string {
		return ""
	})
	require.ErrorIs(t, err, errEmptyFlagStoragePath)
}
