package config

import (
	"flag"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConf_Init(t *testing.T) {
	tests := []struct {
		name        string
		want        Conf
		commandLine string
		wantError   bool
	}{
		{
			name: "default flags",
			want: Conf{
				ServerAddress: "localhost:8080",
				ShortenerURL:  "http://localhost:8080",
			},
			commandLine: "",
			wantError:   false,
		},
		{
			name: "correct flags a b",
			want: Conf{
				ServerAddress: "localhost:8081",
				ShortenerURL:  "http://localhost:8081",
			},
			commandLine: "-a localhost:8081 -b http://localhost:8081",
			wantError:   false,
		},
		{
			name: "correct flag a",
			want: Conf{
				ServerAddress: "localhost:8081",
				ShortenerURL:  "http://localhost:8080",
			},
			commandLine: "-a localhost:8081",
			wantError:   false,
		},
		{
			name: "correct flag b",
			want: Conf{
				ServerAddress: "localhost:8080",
				ShortenerURL:  "http://localhost:8081",
			},
			commandLine: "-b http://localhost:8081",
			wantError:   false,
		},
		{
			name:        "undefined flag",
			commandLine: "-x 123",
			wantError:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := &Conf{}
			err := conf.Init(strings.Fields(tt.commandLine))
			if tt.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want.ServerAddress, conf.ServerAddress)
			assert.Equal(t, tt.want.ShortenerURL, conf.ShortenerURL)
		})
	}
}

func TestConf_HelpFlag(t *testing.T) {
	conf := &Conf{}
	err := conf.Init(strings.Fields("-h"))
	require.ErrorIs(t, err, flag.ErrHelp)
}
