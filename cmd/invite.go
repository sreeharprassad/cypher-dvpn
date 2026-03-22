package cmd

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

type InviteCode struct {
	Code      string    `json:"code"`
	NetworkID string    `json:"network_id"`
	PSK       string    `json:"psk"`
	ExpiresAt time.Time `json:"expires_at"`
	MaxUses   int       `json:"max_uses"`
	Uses      int       `json:"uses"`
}

var maxUses int
var expiryHours int

var inviteCmd = &cobra.Command{
	Use:   "invite",
	Short: "Generate a one-time invite code for peers",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Invite Code Generator ===")

		if networkID == "" {
			fmt.Println("[-] ERROR: Network ID required!")
			fmt.Println("    Usage: ./cypher invite --network myNetwork --psk myKey")
			return
		}

		// Generate random invite code
		codeBytes := make([]byte, 8)
		rand.Read(codeBytes)
		code := fmt.Sprintf("CYPHER-%X", codeBytes)

		invite := InviteCode{
			Code:      code,
			NetworkID: networkID,
			PSK:       presharedKey,
			ExpiresAt: time.Now().Add(time.Duration(expiryHours) * time.Hour),
			MaxUses:   maxUses,
			Uses:      0,
		}

		// Save invite to file
		invites := loadInvites()
		invites = append(invites, invite)
		saveInvites(invites)

		fmt.Println("")
		fmt.Println("┌─────────────────────────────────────────┐")
		fmt.Println("│         INVITE CODE GENERATED           │")
		fmt.Println("└─────────────────────────────────────────┘")
		fmt.Println("")
		fmt.Println("[+] Invite Code:", code)
		fmt.Println("[+] Network ID: ", networkID)
		fmt.Println("[+] Max Uses:   ", maxUses)
		fmt.Printf("[+] Expires:     %s\n", invite.ExpiresAt.Format("2006-01-02 15:04:05"))
		fmt.Println("")
		fmt.Println("[*] Share this with your peer:")
		fmt.Println("─────────────────────────────────────────")
		fmt.Printf("    ./cypher join --code %s\n", code)
		fmt.Println("─────────────────────────────────────────")
		fmt.Println("")
		fmt.Println("[!] Code expires in", expiryHours, "hours")
		fmt.Println("[!] Maximum", maxUses, "use(s)")
	},
}

var joinCmd = &cobra.Command{
	Use:   "join",
	Short: "Join a network using an invite code",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Join Network ===")

		code, _ := cmd.Flags().GetString("code")
		if code == "" {
			fmt.Println("[-] ERROR: Invite code required!")
			fmt.Println("    Usage: ./cypher join --code CYPHER-XXXXXXXXXXXXXXXX")
			return
		}

		// Load and validate invite
		invites := loadInvites()
		var validInvite *InviteCode

		for i, invite := range invites {
			if invite.Code == code {
				// Check expiry
				if time.Now().After(invite.ExpiresAt) {
					fmt.Println("[-] ERROR: Invite code has expired!")
					return
				}
				// Check max uses
				if invite.Uses >= invite.MaxUses {
					fmt.Println("[-] ERROR: Invite code has reached maximum uses!")
					return
				}
				// Valid! increment uses
				invites[i].Uses++
				saveInvites(invites)
				validInvite = &invites[i]
				break
			}
		}

		if validInvite == nil {
			fmt.Println("[-] ERROR: Invalid invite code!")
			return
		}

		fmt.Println("")
		fmt.Println("[+] Valid invite code!")
		fmt.Println("[+] Network ID:", validInvite.NetworkID)
		fmt.Printf("[+] Uses remaining: %d/%d\n", validInvite.Uses, validInvite.MaxUses)
		fmt.Println("")
		fmt.Println("[*] Joining network automatically...")
		fmt.Println("")

		// Auto discover with the invite's credentials
		networkID = validInvite.NetworkID
		presharedKey = validInvite.PSK

		fmt.Printf("[*] Run this command to connect:\n")
		fmt.Printf("    ./cypher discover --network %s", validInvite.NetworkID)
		if validInvite.PSK != "" {
			fmt.Printf(" --psk %s", validInvite.PSK)
		}
		fmt.Println("")
	},
}

func loadInvites() []InviteCode {
	data, err := os.ReadFile("invites.json")
	if err != nil {
		return []InviteCode{}
	}
	var invites []InviteCode
	json.Unmarshal(data, &invites)
	return invites
}

func saveInvites(invites []InviteCode) {
	data, _ := json.MarshalIndent(invites, "", "  ")
	os.WriteFile("invites.json", data, 0600)
}

func init() {
	rootCmd.AddCommand(inviteCmd)
	rootCmd.AddCommand(joinCmd)
	inviteCmd.Flags().StringVarP(&networkID, "network", "n", "", "Network ID")
	inviteCmd.Flags().StringVarP(&presharedKey, "psk", "p", "", "Pre-shared key")
	inviteCmd.Flags().IntVarP(&maxUses, "uses", "u", 1, "Maximum number of uses")
	inviteCmd.Flags().IntVarP(&expiryHours, "expiry", "e", 24, "Expiry in hours")
	joinCmd.Flags().String("code", "", "Invite code")
}
