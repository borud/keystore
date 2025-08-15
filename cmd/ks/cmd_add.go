package main

import (
	"errors"
	"fmt"

	"github.com/99designs/keyring"
	"golang.org/x/term"
)

type addCmd struct {
	Key         string `kong:"arg,help='key'"`
	Data        string `kong:"help='the secret'"`
	Label       string `kong:"help='human readable label'"`
	Description string `kong:"help='description of key'"`
}

func (a *addCmd) Run() error {
	// if there is no label specified, use the value from key
	if a.Label == "" {
		a.Label = a.Key
	}

	if a.Data == "" {
		fmt.Print("Enter secret: ")
		secret, err := term.ReadPassword(0) // 0 = stdin
		if err != nil {
			return err
		}
		fmt.Println()
		a.Data = string(secret)
	}

	if len(a.Data) == 0 {
		return errors.New("must specify --data or --filename")
	}

	err := keyRing.Set(keyring.Item{
		Key:                         a.Key,
		Data:                        []byte(a.Data),
		Label:                       a.Label,
		Description:                 a.Description,
		KeychainNotTrustApplication: false,
		KeychainNotSynchronizable:   false,
	})

	if err != nil {
		return err
	}

	fmt.Printf("*** service [%s] added key [%s]\n", opt.ServiceName, a.Key)
	return nil
}
