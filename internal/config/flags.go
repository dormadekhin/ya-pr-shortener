package config

import (
	"flag"
)

type Conf struct {
	ServerAddress string
	ShortenerURL  string
}

func (conf *Conf) Init(args []string) error {
	flags := flag.NewFlagSet("shortener", flag.ContinueOnError)
	flags.StringVar(&conf.ServerAddress, "a", "localhost:8080", "address to run HTTP server on, e.g. localhost:8888")
	flags.StringVar(&conf.ShortenerURL, "b", "http://localhost:8080", "base URL of resulting short links, e.g. http://localhost:8000")
	return flags.Parse(args)
}
