package config

import "flag"

// Config contains runtime settings.
type Config struct {
	DataDir string
	Addr    string
}

// Flags parses command-line settings.
func Flags() Config {
	d := flag.String("data", "./data", "data directory")
	a := flag.String("addr", ":8080", "listen address")
	flag.Parse()
	return Config{*d, *a}
}
