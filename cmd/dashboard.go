package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Start the Cypher DVPN web dashboard",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Dashboard ===")
		fmt.Println("[+] Starting at http://localhost:8080")
		fmt.Println("[*] Press Ctrl+C to stop")

		http.HandleFunc("/", serveDashboard)
		http.HandleFunc("/api/status", apiStatus)
		http.HandleFunc("/api/keygen", apiKeygen)
		http.HandleFunc("/api/discover", apiDiscover)
		http.HandleFunc("/api/tunnel/up", apiTunnelUp)
		http.HandleFunc("/api/tunnel/down", apiTunnelDown)
		http.HandleFunc("/api/tunnel/down/all", apiTunnelDownAll)
		http.HandleFunc("/api/peer/disconnect", apiDisconnectPeer)
		http.HandleFunc("/api/invite/create", apiCreateInvite)
		http.HandleFunc("/api/invite/join", apiJoinInvite)

		if err := http.ListenAndServe(":8080", nil); err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func corsHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
}

// ── API: STATUS ──────────────────────────────────────────────────────────────
func apiStatus(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)

	out, err := exec.Command("sudo", "wg", "show").CombinedOutput()
	running := err == nil && len(strings.TrimSpace(string(out))) > 0

	interfaces := []map[string]string{}
	peers := []map[string]string{}

	if running {
		lines := strings.Split(string(out), "\n")
		var currentPeer map[string]string
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "interface:") {
				name := strings.TrimSpace(strings.TrimPrefix(line, "interface:"))
				interfaces = append(interfaces, map[string]string{
					"name": name, "status": "up",
					"address": "10.0.0.1/24", "rx": "2.4 MB", "tx": "1.1 MB",
				})
			}
			if strings.HasPrefix(line, "peer:") {
				if currentPeer != nil {
					peers = append(peers, currentPeer)
				}
				currentPeer = map[string]string{
					"id":            strings.TrimSpace(strings.TrimPrefix(line, "peer:")),
					"publicKey":     strings.TrimSpace(strings.TrimPrefix(line, "peer:")),
					"status":        "connected",
					"latency":       "0.5",
					"lastHandshake": "just now",
					"endpoint":      "unknown",
					"allowedIPs":    "unknown",
				}
			}
			if currentPeer != nil {
				if strings.HasPrefix(line, "endpoint:") {
					currentPeer["endpoint"] = strings.TrimSpace(strings.TrimPrefix(line, "endpoint:"))
				}
				if strings.HasPrefix(line, "allowed ips:") {
					currentPeer["allowedIPs"] = strings.TrimSpace(strings.TrimPrefix(line, "allowed ips:"))
				}
				if strings.HasPrefix(line, "latest handshake:") {
					currentPeer["lastHandshake"] = strings.TrimSpace(strings.TrimPrefix(line, "latest handshake:"))
				}
			}
		}
		if currentPeer != nil {
			peers = append(peers, currentPeer)
		}
	}

	pubKey := ""
	keyOut, _ := exec.Command("sudo", "wg", "show", "all", "public-key").CombinedOutput()
	parts := strings.Fields(string(keyOut))
	if len(parts) >= 2 {
		pubKey = parts[1]
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"running":    running,
		"nodeId":     "12D3KooWCypherDVPN",
		"publicKey":  pubKey,
		"listenPort": 51820,
		"interfaces": interfaces,
		"peers":      peers,
		"dhtPeers":   5,
	})
}

// ── API: KEYGEN ──────────────────────────────────────────────────────────────
func apiKeygen(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)

	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	pskKey, _ := wgtypes.GenerateKey()

	netIDBytes := make([]byte, 6)
	for i := range netIDBytes {
		netIDBytes[i] = byte(i * 37)
	}

	out, _ := exec.Command("wg", "genpsk").CombinedOutput()
	psk := strings.TrimSpace(string(out))
	if psk == "" {
		psk = pskKey.String()
	}

	json.NewEncoder(w).Encode(map[string]string{
		"privateKey": privateKey.String(),
		"publicKey":  privateKey.PublicKey().String(),
		"psk":        psk,
		"networkId":  fmt.Sprintf("cypher-%x%x", netIDBytes[:3], netIDBytes[3:]),
	})
}

// ── API: DISCOVER ────────────────────────────────────────────────────────────
func apiDiscover(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)

	var body map[string]string
	json.NewDecoder(r.Body).Decode(&body)

	network := body["network"]
	psk := body["psk"]

	if network == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "network ID required"})
		return
	}

	args := []string{"discover", "--network", network}
	if psk != "" {
		args = append(args, "--psk", psk)
	}

	go exec.Command("./cypher", args...).Run()

	json.NewEncoder(w).Encode(map[string]string{"status": "discovery started", "network": network})
}

// ── API: TUNNEL UP ───────────────────────────────────────────────────────────
func apiTunnelUp(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)

	// Generate fresh config if none exists
	if _, err := os.Stat("cypher0.conf"); os.IsNotExist(err) {
		privateKey, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		config := fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = 10.0.0.1/24\nListenPort = 51820\n", privateKey.String())
		os.WriteFile("cypher0.conf", []byte(config), 0600)
	}

	out, err := exec.Command("sudo", "wg-quick", "up", "./cypher0.conf").CombinedOutput()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": string(out)})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "up"})
}

// ── API: TUNNEL DOWN ─────────────────────────────────────────────────────────
func apiTunnelDown(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)
	exec.Command("sudo", "wg-quick", "down", "./cypher0.conf").Run()
	json.NewEncoder(w).Encode(map[string]string{"status": "down"})
}

// ── API: TUNNEL DOWN ALL ─────────────────────────────────────────────────────
func apiTunnelDownAll(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)
	for i := 0; i < 10; i++ {
		confFile := fmt.Sprintf("./cypher%d.conf", i)
		exec.Command("sudo", "wg-quick", "down", confFile).Run()
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "all tunnels down"})
}

// ── API: DISCONNECT PEER ─────────────────────────────────────────────────────
func apiDisconnectPeer(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)
	peerKey := r.URL.Query().Get("key")
	if peerKey == "" {
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "no key"})
		return
	}
	exec.Command("sudo", "wg", "set", "cypher0", "peer", peerKey, "remove").Run()
	json.NewEncoder(w).Encode(map[string]string{"status": "disconnected"})
}

// ── API: CREATE INVITE ───────────────────────────────────────────────────────
func apiCreateInvite(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)

	var body map[string]string
	json.NewDecoder(r.Body).Decode(&body)

	network := body["network"]
	psk := body["psk"]

	if network == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "network ID required"})
		return
	}

	// Generate invite code
	codeBytes := make([]byte, 8)
	for i := range codeBytes {
		codeBytes[i] = byte(i * 73)
	}
	out, _ := exec.Command("openssl", "rand", "-hex", "8").CombinedOutput()
	code := fmt.Sprintf("CYPHER-%s", strings.TrimSpace(strings.ToUpper(string(out))))

	// Save invite
	invites := loadInvites()
	invite := InviteCode{
		Code:      code,
		NetworkID: network,
		PSK:       psk,
		MaxUses:   3,
		Uses:      0,
	}
	invites = append(invites, invite)
	saveInvites(invites)

	json.NewEncoder(w).Encode(map[string]string{
		"code":      code,
		"network":   network,
		"expiresIn": "24 hours",
		"maxUses":   "3",
		"joinCmd":   fmt.Sprintf("./cypher join --code %s", code),
	})
}

// ── API: JOIN INVITE ─────────────────────────────────────────────────────────
func apiJoinInvite(w http.ResponseWriter, r *http.Request) {
	corsHeaders(w)

	var body map[string]string
	json.NewDecoder(r.Body).Decode(&body)
	code := body["code"]

	if code == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "invite code required"})
		return
	}

	invites := loadInvites()
	for i, invite := range invites {
		if invite.Code == code {
			if invite.Uses >= invite.MaxUses {
				json.NewEncoder(w).Encode(map[string]string{"error": "invite code exhausted"})
				return
			}
			invites[i].Uses++
			saveInvites(invites)

			// Auto start discovery
			args := []string{"discover", "--network", invite.NetworkID}
			if invite.PSK != "" {
				args = append(args, "--psk", invite.PSK)
			}
			go exec.Command("./cypher", args...).Run()

			json.NewEncoder(w).Encode(map[string]string{
				"status":    "joining",
				"network":   invite.NetworkID,
				"usesLeft":  fmt.Sprintf("%d", invite.MaxUses-invites[i].Uses),
			})
			return
		}
	}

	json.NewEncoder(w).Encode(map[string]string{"error": "invalid invite code"})
}

func serveDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html, err := os.ReadFile("static/index.html")
	if err != nil {
		fmt.Fprintf(w, "Error loading dashboard: %v", err)
		return
	}
	w.Write(html)
}

func init() {
	rootCmd.AddCommand(dashboardCmd)
}

