#!/bin/bash

echo "==================================="
echo "   CYPHER DVPN - INSTALLER"
echo "==================================="

# Check OS
if [ -f /etc/debian_version ]; then
    echo "[+] Debian/Ubuntu/Kali detected"
else
    echo "[!] Warning: Tested on Debian/Ubuntu/Kali only"
fi

# Install dependencies
echo "[*] Installing dependencies..."
sudo apt update -q
sudo apt install -y wireguard wireguard-tools git curl

# Install Go
echo "[*] Installing Go..."
wget -q https://go.dev/dl/go1.23.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.23.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
export PATH=$PATH:/usr/local/go/bin
rm go1.23.0.linux-amd64.tar.gz
echo "[+] Go installed!"

# Build
echo "[*] Building Cypher DVPN..."
go build -o cypher .

# Install globally
echo "[*] Installing globally..."
sudo cp cypher /usr/local/bin/cypher
sudo mkdir -p /opt/cypher-dvpn
sudo cp -r static /opt/cypher-dvpn/
sudo cp cypher /opt/cypher-dvpn/

echo ""
echo "==================================="
echo "[+] Cypher DVPN installed!"
echo "==================================="
echo ""
echo "Quick Start:"
echo "  cd /opt/cypher-dvpn"
echo "  sudo cypher dashboard"
echo ""
echo "Then open: http://localhost:8080"
echo "==================================="
