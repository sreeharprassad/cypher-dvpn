package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show active Cypher DVPN peers",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Status ===")

		out, err := exec.Command("sudo", "wg", "show").CombinedOutput()
		if err != nil {
			fmt.Println("Tunnel is not running.")
			return
		}

		fmt.Println(string(out))
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
