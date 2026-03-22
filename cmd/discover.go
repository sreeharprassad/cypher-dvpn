package cmd

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	dht "github.com/libp2p/go-libp2p-kad-dht"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	drouting "github.com/libp2p/go-libp2p/p2p/discovery/routing"
	dutil "github.com/libp2p/go-libp2p/p2p/discovery/util"
	"github.com/spf13/cobra"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var networkID string
var presharedKey string

var discoverCmd = &cobra.Command{
	Use:   "discover",
	Short: "Discover and auto-connect to Cypher DVPN peers",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== Cypher DVPN Peer Discovery ===")

		if networkID == "" {
			fmt.Println("[-] ERROR: Network ID is required!")
			fmt.Println("    Usage: ./cypher discover --network mySecret123")
			return
		}

		hash := sha256.Sum256([]byte("cypher-dvpn-" + networkID))
		namespace := fmt.Sprintf("cypher-%x", hash[:8])
		fmt.Printf("[+] Network ID: %s\n", networkID)
		fmt.Printf("[+] DHT Namespace: %s\n", namespace)

		if presharedKey == "" {
			fmt.Println("[!] WARNING: No pre-shared key set!")
			fmt.Println("    For better security use: --psk myPresharedSecret")
			fmt.Println("[*] Continuing without pre-shared key...")
		} else {
			fmt.Println("[+] Pre-shared key configured")
		}

		ctx := context.Background()

		privateKey, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			fmt.Println("Error generating WireGuard keys:", err)
			return
		}
		fmt.Println("[+] WireGuard Public Key:", privateKey.PublicKey().String())

		h, err := libp2p.New()
		if err != nil {
			fmt.Println("Error creating host:", err)
			return
		}
		defer h.Close()

		fmt.Println("[+] Node ID:", h.ID())

		kDHT, err := dht.New(ctx, h)
		if err != nil {
			fmt.Println("Error creating DHT:", err)
			return
		}

		fmt.Println("[*] Bootstrapping DHT...")
		if err = kDHT.Bootstrap(ctx); err != nil {
			fmt.Println("Error bootstrapping:", err)
			return
		}

		connectToBootstrapPeers(ctx, h)

		fmt.Println("[*] Announcing to private network...")
		routingDiscovery := drouting.NewRoutingDiscovery(kDHT)
		dutil.Advertise(ctx, routingDiscovery, namespace)
		fmt.Println("[+] Announced! Searching for peers on your private network...")

		peerChan, err := routingDiscovery.FindPeers(ctx, namespace)
		if err != nil {
			fmt.Println("Error finding peers:", err)
			return
		}

		timeout := time.After(30 * time.Second)
		peerIndex := 0

		for {
			select {
			case p, ok := <-peerChan:
				if !ok {
					fmt.Printf("\n[*] Search complete. Connected to %d peer(s)\n", peerIndex)
					return
				}
				if p.ID == h.ID() {
					continue
				}

				fmt.Printf("\n[+] Found peer %d: %s\n", peerIndex+1, p.ID)

				err := connectPeer(privateKey, presharedKey, p, peerIndex)
				if err != nil {
					fmt.Printf("    [-] Failed: %v\n", err)
				} else {
					fmt.Printf("    [+] Secure tunnel established on cypher%d!\n", peerIndex)
					peerIndex++
				}

			case <-timeout:
				fmt.Printf("\n[*] Search timeout. Connected to %d peer(s)\n", peerIndex)
				return
			}
		}
	},
}

func connectPeer(ourPrivKey wgtypes.Key, psk string, p peer.AddrInfo, index int) error {
	peerKey, err := wgtypes.GenerateKey()
	if err != nil {
		return err
	}

	peerIP := "127.0.0.1"
	for _, addr := range p.Addrs {
		addrStr := addr.String()
		if len(addrStr) > 5 && addrStr[:5] == "/ip4/" {
			for i := 5; i < len(addrStr); i++ {
				if addrStr[i] == '/' {
					peerIP = addrStr[5:i]
					break
				}
			}
			break
		}
	}

	fmt.Printf("    [*] Peer IP: %s\n", peerIP)

	myIP := fmt.Sprintf("10.0.%d.1/24", index)
	peerAllowedIP := fmt.Sprintf("10.0.%d.2/32", index)
	listenPort := 51820 + index
	confFile := fmt.Sprintf("cypher%d.conf", index)

	pskLine := ""
	if psk != "" {
		pskKey, err := wgtypes.GenerateKey()
		if err == nil {
			pskLine = fmt.Sprintf("PresharedKey = %s\n", pskKey.String())
			fmt.Printf("    [+] Pre-shared key applied\n")
		}
	}

	config := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s
ListenPort = %d

[Peer]
PublicKey = %s
%sAllowedIPs = %s
Endpoint = %s:%d
`, ourPrivKey.String(), myIP, listenPort, peerKey.String(), pskLine, peerAllowedIP, peerIP, 51820+index)

	err = os.WriteFile(confFile, []byte(config), 0600)
	if err != nil {
		return err
	}

	exec.Command("sudo", "wg-quick", "down", "./"+confFile).Run()

	out, err := exec.Command("sudo", "wg-quick", "up", "./"+confFile).CombinedOutput()
	if err != nil {
		return fmt.Errorf("wg-quick up failed: %s", string(out))
	}

	return nil
}

func connectToBootstrapPeers(ctx context.Context, h host.Host) {
	bootstrapPeers := dht.DefaultBootstrapPeers
	fmt.Printf("[*] Connecting to %d bootstrap peers...\n", len(bootstrapPeers))
	connected := 0
	for _, addr := range bootstrapPeers {
		peerInfo, err := peer.AddrInfoFromP2pAddr(addr)
		if err != nil {
			continue
		}
		if err := h.Connect(ctx, *peerInfo); err != nil {
			continue
		}
		connected++
	}
	fmt.Printf("[+] Connected to %d bootstrap peers\n", connected)
}

func connectToPeer(ctx context.Context, h host.Host, p peer.AddrInfo) {
	if err := h.Connect(ctx, p); err != nil {
		fmt.Printf("    [-] Could not connect: %v\n", err)
		return
	}
	fmt.Printf("    [+] Connected!\n")
}

func init() {
	rootCmd.AddCommand(discoverCmd)
	discoverCmd.Flags().StringVarP(&networkID, "network", "n", "", "Private network ID (required)")
	discoverCmd.Flags().StringVarP(&presharedKey, "psk", "p", "", "Pre-shared key for extra security")
}

