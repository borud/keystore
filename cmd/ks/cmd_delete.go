package main

import "fmt"

type deleteCmd struct {
	Key string `kong:"arg,help='key'"`
}

func (d *deleteCmd) Run() error {
	err := keyRing.Remove(d.Key)
	if err != nil {
		return err
	}

	fmt.Printf("*** service [%s] removed key [%s]\n", opt.ServiceName, d.Key)
	return nil
}
