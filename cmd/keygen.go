package cmd

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/spf13/cobra"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var keygenCmd = &cobra.Command{
	Use:   "keygen",
	Short: "Generate keys for Cypher DVPN",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Key Generation ===")

		// Generate WireGuard keypair
		privateKey, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			fmt.Println("Error generating keypair:", err)
			return
		}

		// Generate pre-shared key
		pskBytes := make([]byte, 32)
		_, err = rand.Read(pskBytes)
		if err != nil {
			fmt.Println("Error generating pre-shared key:", err)
			return
		}
		psk := base64.StdEncoding.EncodeToString(pskBytes)

		// Generate a suggested network ID
		netIDBytes := make([]byte, 6)
		rand.Read(netIDBytes)
		netID := fmt.Sprintf("cypher-%x", netIDBytes)

		fmt.Println("")
		fmt.Println("┌─────────────────────────────────────────┐")
		fmt.Println("│         YOUR CYPHER DVPN KEYS           │")
		fmt.Println("└─────────────────────────────────────────┘")
		fmt.Println("")
		fmt.Println("[+] WireGuard Private Key (KEEP SECRET):")
		fmt.Println("   ", privateKey.String())
		fmt.Println("")
		fmt.Println("[+] WireGuard Public Key (share with peers):")
		fmt.Println("   ", privateKey.PublicKey().String())
		fmt.Println("")
		fmt.Println("[+] Pre-shared Key (share privately with peers):")
		fmt.Println("   ", psk)
		fmt.Println("")
		fmt.Println("[+] Suggested Network ID (share privately with peers):")
		fmt.Println("   ", netID)
		fmt.Println("")
		fmt.Println("┌─────────────────────────────────────────┐")
		fmt.Println("│              HOW TO USE                 │")
		fmt.Println("└─────────────────────────────────────────┘")
		fmt.Println("")
		fmt.Println("[*] Step 1 - Share these privately with your peer:")
		fmt.Println("    Network ID:     ", netID)
		fmt.Println("    Pre-shared Key: ", psk)
		fmt.Println("")
		fmt.Println("[*] Step 2 - Both sides run:")
		fmt.Printf("    ./cypher discover --network %s --psk %s\n", netID, psk)
		fmt.Println("")
		fmt.Println("[!] NEVER share your Private Key with anyone!")
		fmt.Println("[!] Share Network ID and Pre-shared Key via Signal or in person")
	},
}

func init() {
	rootCmd.AddCommand(keygenCmd)
}

