// Package main is the main package. Duh!
package main

import (
	"fmt"
	"log/slog"

	"github.com/99designs/keyring"
	"github.com/alecthomas/kong"
)

type opts struct {
	ServiceName  string `kong:"help='service name',default='no.borud.ks',required"`
	KeychainName string `kong:"help='what keychain to use',default='login'"`

	Add    addCmd    `kong:"cmd,help='add element'"`
	List   listCmd   `kong:"cmd,aliases='ls',help='list elements'"`
	Delete deleteCmd `kong:"cmd,aliases='del',help='delete element'"`
	Get    getCmd    `kong:"cmd,help='get element'"`
}

var opt opts
var keyRing keyring.Keyring

func main() {
	ktx := kong.Parse(&opt,
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact:             true,
			NoExpandSubcommands: true,
		}),
	)

	// open the
	var err error
	keyRing, err = opt.openKeyring()
	if err != nil {
		slog.Error("unable to open keyring", "err", err)
		return
	}

	err = ktx.Run()
	if err != nil {
		fmt.Printf("\nError: %v\n\n", err)
	}
}

func (o *opts) openKeyring() (keyring.Keyring, error) {
	return keyring.Open(keyring.Config{
		ServiceName: opt.ServiceName,
		AllowedBackends: []keyring.BackendType{
			keyring.KeychainBackend,      // macOS
			keyring.WinCredBackend,       // Windows
			keyring.SecretServiceBackend, // Linux (GNOME)
			keyring.PassBackend,          // headless option
			keyring.FileBackend,
		},
		// Optional niceties per-OS:
		KeychainName:             opt.KeychainName,      // macOS
		LibSecretCollectionName:  "default",             // or "login" on many distros
		KeychainTrustApplication: true,                  // avoid repeated prompts on macOS
		WinCredPrefix:            opt.ServiceName + "/", // groups entries on Windows

		// If FileBackend might be used, you MUST supply a password prompt:
		FilePasswordFunc:               keyring.TerminalPrompt, // or keyring.FixedStringPrompt("…")
		KeychainSynchronizable:         true,
		KeychainAccessibleWhenUnlocked: false,
	})
}
