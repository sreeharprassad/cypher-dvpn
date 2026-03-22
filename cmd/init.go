package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new Cypher DVPN node",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Init ===")

		// Generate keypair
		privateKey, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			fmt.Println("Error generating keys:", err)
			os.Exit(1)
		}

		publicKey := privateKey.PublicKey()

		fmt.Println("✅ Generated keypair")
		fmt.Println("Public Key:", publicKey.String())

		// Write config
		config := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = 10.0.0.1/24
ListenPort = 51820
`, privateKey.String())

		err = os.WriteFile("cypher0.conf", []byte(config), 0600)
		if err != nil {
			fmt.Println("Error writing config:", err)
			os.Exit(1)
		}

		fmt.Println("✅ Config saved to cypher0.conf")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
