<div align="center">

# 🔐 Cypher DVPN

### Decentralized VPN built with Go, WireGuard & libp2p

[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![WireGuard](https://img.shields.io/badge/WireGuard-Encrypted-88171A?style=for-the-badge&logo=wireguard)](https://wireguard.com)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Linux-FCC624?style=for-the-badge&logo=linux)](https://linux.org)

*A peer-to-peer encrypted VPN with no central server — peers discover each other via Kademlia DHT and connect through WireGuard tunnels automatically.*

![Dashboard Preview](static/preview.png)

</div>

---

## ✨ Features

- 🌐 **Decentralized** — No central server. Peers discover each other via DHT
- 🔐 **Encrypted** — WireGuard ChaCha20-Poly1305 encryption on all traffic  
- 🔑 **Private Networks** — Create isolated networks with Network ID + Pre-shared Keys
- 📨 **Invite System** — One-time invite codes with expiry and usage limits
- 🖥️ **Web Dashboard** — Full browser-based control panel, no CLI needed
- ⚡ **Multi-peer** — Connect to multiple peers simultaneously
- 🛡️ **Defense in Depth** — 3 layer security: Network ID + PSK + WireGuard crypto

---

## 🏗️ Architecture
```
┌─────────────────────────────────────────────────────┐
│                   Cypher DVPN                       │
├─────────────────────────────────────────────────────┤
│  Discovery Layer  │  Kademlia DHT (libp2p)          │
│  Transport Layer  │  WireGuard (ChaCha20-Poly1305)  │
│  Security Layer   │  Network ID + PSK + Crypto      │
│  Interface Layer  │  Web Dashboard + CLI            │
└─────────────────────────────────────────────────────┘

Your Node
    │
    ├── DHT Network (Bootstrap peers)
    │       │
    │       ├── Peer 1 ──── Encrypted Tunnel ──── cypher0
    │       ├── Peer 2 ──── Encrypted Tunnel ──── cypher1
    │       └── Peer 3 ──── Encrypted Tunnel ──── cypher2
    │
    └── Web Dashboard (localhost:8080)
```

---

## 🚀 Quick Install
```bash
git clone https://github.com/sreeharprassad/cypher-dvpn.git
cd cypher-dvpn
chmod +x install.sh
./install.sh
```

Or manually:
```bash
git clone https://github.com/sreeharprassad/cypher-dvpn.git
cd cypher-dvpn
go build -o cypher .
sudo ./cypher dashboard
```

---

## 📋 Requirements

- Linux (Ubuntu / Debian / Kali)
- Go 1.23+
- WireGuard (`sudo apt install wireguard`)
- Root/sudo access

---

## 🖥️ Web Dashboard

Start the dashboard:
```bash
sudo ./cypher dashboard
```

Open browser: **http://localhost:8080**

### Dashboard Features:
| Section | Description |
|---|---|
| **Dashboard** | Live network topology, peer status, system logs |
| **Connect to Network** | Join a private network with Network ID + PSK |
| **Invite Peers** | Generate invite codes for friends |
| **Join with Code** | Join a network using an invite code |
| **Key Generator** | Generate cryptographic keys |

---

## ⌨️ CLI Commands
```bash
# Generate cryptographic keys
./cypher keygen

# Initialize a new node
./cypher init

# Start encrypted tunnel
./cypher up

# Stop tunnel
./cypher down

# Discover peers on private network
./cypher discover --network <network-id> --psk <pre-shared-key>

# Generate invite code
./cypher invite --network <network-id> --psk <key> --uses 3 --expiry 24

# Join network via invite code
./cypher join --code CYPHER-XXXXXXXXXXXXXXXX

# Start web dashboard
./cypher dashboard

# Show tunnel status
./cypher status
```

---

## 🔐 Security Model

Cypher DVPN uses **Defense in Depth** with 3 security layers:
```
Layer 1 — Network ID
  → SHA-256 hashed namespace on DHT
  → Only nodes with same ID can discover each other
  → Raw ID never exposed on network

Layer 2 — Pre-shared Key (PSK)
  → WireGuard PresharedKey field
  → Quantum-resistant additional encryption
  → Even with network ID, PSK required to tunnel

Layer 3 — WireGuard Cryptography
  → Curve25519 key exchange
  → ChaCha20-Poly1305 encryption
  → Ed25519 authentication
```

---

## 👥 How to Connect with Friends

**Host (you):**
1. Run `sudo ./cypher dashboard`
2. Click **KEY GENERATOR** → Generate keys
3. Click **TUNNEL UP**
4. Click **INVITE PEERS** → Generate invite code
5. Share code with friend via WhatsApp/Signal

**Friend:**
1. Clone and build the project
2. Run `sudo ./cypher dashboard`
3. Click **TUNNEL UP**
4. Click **JOIN WITH CODE** → Enter invite code
5. Connected! 🎉

---

## 🛠️ Tech Stack

| Technology | Purpose |
|---|---|
| **Go** | Core application language |
| **WireGuard** | Encrypted VPN tunneling |
| **libp2p** | P2P networking framework |
| **Kademlia DHT** | Decentralized peer discovery |
| **Cobra** | CLI framework |
| **HTML/CSS/JS** | Web dashboard |

---

## 📁 Project Structure
```
cypher-dvpn/
├── cli.go              # Entry point
├── cmd/
│   ├── root.go         # Root CLI command
│   ├── init.go         # Node initialization
│   ├── up.go           # Tunnel up
│   ├── down.go         # Tunnel down
│   ├── status.go       # Show status
│   ├── discover.go     # DHT peer discovery
│   ├── dashboard.go    # Web dashboard + API
│   ├── keygen.go       # Key generation
│   └── invite.go       # Invite code system
├── static/
│   └── index.html      # Web dashboard UI
├── install.sh          # One-line installer
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

---

## 🔮 Roadmap

- [ ] Mobile app (Android/iOS)
- [ ] Multi-hop routing (Tor-like anonymity)
- [ ] QR code peer sharing
- [ ] Traffic routing through peers
- [ ] NAT traversal improvements
- [ ] Peer bandwidth monitoring

---

## ⚠️ Disclaimer

This project is for **educational purposes**. Use responsibly and in accordance with your local laws and regulations.

---

## 📄 License

MIT License — see [LICENSE](LICENSE) for details.

---

<div align="center">

Built by [sreeharprassad](https://github.com/sreeharprassad)

</div>
