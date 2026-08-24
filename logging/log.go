package logging

import (
	"log"
	"os"
)

// New returns a structured standard-library logger.
func New() *log.Logger { return log.New(os.Stdout, "orbitrelay ", log.LstdFlags|log.Lmicroseconds) }
