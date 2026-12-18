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

	childCommands := []*cobra.Command{
		newPingCmd(client),
		newDeployCmd(client),
		newPrintCmd(client),
	}

	checkClientError := func(*cobra.Command, []string) error { return clientErr }
	for _, cmd := range childCommands {
		cmd.PreRunE = checkClientError
		root.AddCommand(cmd)
	}

	return root
}
