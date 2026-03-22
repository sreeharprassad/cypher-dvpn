package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Bring up the Cypher DVPN tunnel",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Bringing up Cypher DVPN ===")

		out, err := exec.Command("sudo", "wg-quick", "up", "./cypher0.conf").CombinedOutput()
		fmt.Println(string(out))
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("✅ Tunnel is up!")
	},
}

func init() {
	rootCmd.AddCommand(upCmd)
}
