package config

import (
	"flag"
)

type Conf struct {
	ServerAddress string
	ShortenerURL  string
}

func (conf *Conf) Init() {
	flag.StringVar(&conf.ServerAddress, "a", "localhost:8080", "address to run HTTP server on, e.g. localhost:8888")
	flag.StringVar(&conf.ShortenerURL, "b", "http://localhost:8080", "base URL of resulting short links, e.g. http://localhost:8000")
	flag.Parse()
}
