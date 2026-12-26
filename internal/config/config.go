package config

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
)

var (
	errEmptyFlagServerAddress = errors.New("flag -a must not be empty")
	errParseURI               = errors.New("malformed URI")
	errInvalidScheme          = errors.New("scheme must be http or https")
	errInvalidHost            = errors.New("host is required")
	errInvalidPath            = errors.New("path must be empty or /")
	errInvalidQuery           = errors.New("query must be empty")
	errEmptyFlagStoragePath   = errors.New("flag -f must not be empty")
)

type Conf struct {
	BaseURL         string
	ServerAddress   string
	FileStoragePath string
}

func (conf *Conf) Init(args []string, getEnv func(string) string) error {
	flags := flag.NewFlagSet("shortener", flag.ContinueOnError)

	flags.StringVar(&conf.ServerAddress, "a", "localhost:8080", "address to run HTTP server on (e.g. localhost:8888), overridden by env SERVER_ADDRESS")
	flags.StringVar(&conf.BaseURL, "b", "http://localhost:8080", "base URL of resulting short links (e.g. http://localhost:8000), overridden by env BASE_URL")
	flags.StringVar(&conf.FileStoragePath, "f", "./shorten_data.json", "file to save shorten url with codes (e.g. ./file.json), overridden by env FILE_STORAGE_PATH")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if serverAddress := getEnv("SERVER_ADDRESS"); serverAddress != "" {
		conf.ServerAddress = serverAddress
	}

	if baseURL := getEnv("BASE_URL"); baseURL != "" {
		conf.BaseURL = baseURL
	}
	if err := validateBaseURL(conf.BaseURL); err != nil {
		return fmt.Errorf("invalid base url %q: %w", conf.BaseURL, err)
	}

	if fileStoragePath := getEnv("FILE_STORAGE_PATH"); fileStoragePath != "" {
		conf.FileStoragePath = fileStoragePath
	}

	if conf.ServerAddress == "" {
		return errEmptyFlagServerAddress
	}

	if conf.FileStoragePath == "" {
		return errEmptyFlagStoragePath
	}

	return nil
}

func validateBaseURL(str string) error {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return fmt.Errorf("%w: %w", errParseURI, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errInvalidScheme
	}
	if u.Host == "" {
		return errInvalidHost
	}
	if u.Path != "/" && u.Path != "" {
		return errInvalidPath
	}
	if u.RawQuery != "" || u.ForceQuery {
		return errInvalidQuery
	}
	return nil
}
