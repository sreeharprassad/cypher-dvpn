package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Bring down the Cypher DVPN tunnel",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Bringing down Cypher DVPN ===")

		out, err := exec.Command("sudo", "wg-quick", "down", "./cypher0.conf").CombinedOutput()
		fmt.Println(string(out))
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("✅ Tunnel is down!")
	},
}

func init() {
	rootCmd.AddCommand(downCmd)
}
