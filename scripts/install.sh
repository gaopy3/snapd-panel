#!/usr/bin/env bash
# Install a trusted ARM64 build from the project root on a Raspberry Pi.
set -euo pipefail
cd "$(dirname "$0")/.."
die() { printf '%s\n' "$*" >&2; exit 1; }
[[ $EUID == 0 ]] || die "Run this installer with sudo."
[[ $(uname -m) == aarch64 ]] || die "This installer targets 64-bit ARM Linux."
[[ -x dist/snapd-panel ]] || die "Build dist/snapd-panel with make build first."
[[ -S /run/snapd.socket ]] || die "Start snapd.socket first."
[[ $# -le 1 ]] || die "Usage: scripts/install.sh [ADDRESS/PREFIX]"
network=${1:-}
if [[ -z $network && -f /etc/snapd-panel/network ]]; then
  network=$(cat /etc/snapd-panel/network)
fi
[[ -n $network ]] || die "Pass the device IPv4 address and LAN prefix, e.g. 10.20.30.40/24."
address=$(dist/snapd-panel check-network "$network")
ip -o -4 address show | awk '{split($4,a,"/");print a[1]}' | grep -Fx "$address" >/dev/null \
  || die "This device does not own the selected address."
if ! id -u snapd-panel >/dev/null 2>&1; then
  useradd --system --user-group --home-dir /nonexistent --no-create-home --shell /usr/sbin/nologin snapd-panel
fi
[[ $(id -u snapd-panel) != 0 && $(id -gn snapd-panel) == snapd-panel && $(getent passwd snapd-panel | cut -d: -f7) == /usr/sbin/nologin ]] \
  || die "Expected a dedicated snapd-panel system account with a matching group."
install -d -o root -g root -m 755 /opt/snapd-panel
install -d -o root -g snapd-panel -m 750 /etc/snapd-panel
key=/etc/snapd-panel/key.pem
cert=/etc/snapd-panel/server.crt
if [[ ! -e $key && ! -e $cert ]]; then
  ( umask 077
    openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 365 -sha256 \
      -keyout "$key" -out "$cert" -subj "/CN=$address" \
      -addext "subjectAltName=IP:$address" -addext 'basicConstraints=critical,CA:FALSE' \
      -addext 'extendedKeyUsage=serverAuth' -addext 'keyUsage=critical,digitalSignature'
  )
fi
[[ -f $key && -f $cert ]] || die "Incomplete TLS key pair. See docs/operations.md."
openssl x509 -in "$cert" -noout -checkip "$address" | grep -F 'does match certificate' >/dev/null \
  || die "Certificate does not match the address. See docs/operations.md."
openssl x509 -in "$cert" -noout -checkend 0 >/dev/null || die "Certificate expired."
[[ $(openssl pkey -in "$key" -pubout) == "$(openssl x509 -in "$cert" -pubkey -noout)" ]] \
  || die "The certificate and private key do not match."
chown root:snapd-panel "$key"
chmod 640 "$key"
chmod 644 "$cert"
printf '%s\n' "$network" > /etc/snapd-panel/network.new
chown root:snapd-panel /etc/snapd-panel/network.new
chmod 640 /etc/snapd-panel/network.new
mv -f /etc/snapd-panel/network.new /etc/snapd-panel/network
install -m 755 dist/snapd-panel /opt/snapd-panel/snapd-panel.new
mv -f /opt/snapd-panel/snapd-panel.new /opt/snapd-panel/snapd-panel
install -m 644 deploy/systemd/snapd-panel.service deploy/systemd/snapd-panel-write.socket \
  deploy/systemd/snapd-panel-write@.service /etc/systemd/system/
systemctl daemon-reload
systemd-analyze verify snapd-panel.service snapd-panel-write.socket snapd-panel-write@.service
systemctl enable snapd-panel-write.socket snapd-panel.service
systemctl restart snapd-panel-write.socket
systemctl restart snapd-panel.service
systemctl is-active --quiet snapd-panel-write.socket
systemctl is-active --quiet snapd-panel.service
openssl x509 -in "$cert" -noout -fingerprint -sha256 -dates
printf 'Open https://%s:8443/ after verifying the fingerprint.\n' "$address"
if [[ ! -f /etc/snapd-panel/admin.json ]]; then
  echo "Set the initial admin password with sudo /opt/snapd-panel/snapd-panel passwd"
fi
