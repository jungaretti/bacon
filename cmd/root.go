package cmd

import (
	"bacon/pkg/porkbun"
	"os"

	"github.com/spf13/cobra"
	"github.com/subosito/gotenv"
)

func Execute() {
	// Loads .env in the current directory
	gotenv.Load()

	var porkbunApiKey = os.Getenv("PORKBUN_API_KEY")
	var porkbunSecretApiKey = os.Getenv("PORKBUN_SECRET_KEY")
	var client, clientErr = porkbun.NewClient(porkbunApiKey, porkbunSecretApiKey)

	// clientErr = nil when creds are present
	root := newRootCmd(client, clientErr)
	err := root.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func newRootCmd(client *porkbun.Client, clientErr error) *cobra.Command {
	root := &cobra.Command{
		Use:   "bacon",
		Short: "Bacon is a tasty DNS manager for Porkbun",
	}

	// Every command here talks to Porkbun, so a client that failed to build
	// must stop them before they run
	requireClient := func(*cobra.Command, []string) error { return clientErr }

	for _, cmd := range []*cobra.Command{
		newPingCmd(client),
		newDeployCmd(client),
		newPrintCmd(client),
	} {
		cmd.PreRunE = requireClient
		root.AddCommand(cmd)
	}

	return root
}
