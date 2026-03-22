package cmd

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cypher",
	Short: "Cypher DVPN - Decentralized VPN CLI",
	Long:  "A decentralized VPN tool built with WireGuard and Go.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
