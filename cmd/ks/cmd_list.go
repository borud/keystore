package main

import (
	"fmt"
)

type listCmd struct{}

func (a *listCmd) Run() error {
	keys, err := keyRing.Keys()
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		fmt.Printf("*** no keys for service [%s]\n", opt.ServiceName)
		return nil
	}

	fmt.Printf("\nkeys for service [%s]\n", opt.ServiceName)
	for _, key := range keys {
		fmt.Printf("  - %s\n", key)
	}
	fmt.Println()

	return nil
}
