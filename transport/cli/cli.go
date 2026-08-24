package cli

import (
	"fmt"
	"orbitrelay/service"
	"orbitrelay/store"
)

// Run executes a small operational command set.
func Run(args []string, dir string) error {
	st, rs, e := store.Open(dir)
	if e != nil {
		return e
	}
	svc := service.New(st, rs)
	if len(args) == 0 {
		return nil
	}
	switch args[0] {
	case "init":
		return nil
	case "summary":
		for id, p := range svc.Plans {
			fmt.Printf("%s %s %d steps\n", id, p.Status, len(p.Steps))
		}
		return nil
	case "integrity", "reconcile", "events":
		return RunOperational(args, svc)
	default:
		return fmt.Errorf("unknown command %s", args[0])
	}
}
