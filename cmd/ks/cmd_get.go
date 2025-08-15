package main

import "fmt"

type getCmd struct {
	Key string `kong:"arg,help='key'"`
}

func (g *getCmd) Run() error {
	item, err := keyRing.Get(g.Key)
	if err != nil {
		return err
	}

	fmt.Printf("Service     : %s\n", opt.ServiceName)
	fmt.Printf("Key         : %s\n", item.Key)
	fmt.Printf("Label       : %s\n", item.Label)
	fmt.Printf("Description : %s\n", item.Description)
	fmt.Printf("Data        : %s\n", string(item.Data))

	return nil
}
