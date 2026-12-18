# Snapd Panel

Manage snaps on a Raspberry Pi from a browser on your local network. A single Go binary serves the web interface, reads CPU and storage metrics, and talks to the local snapd socket. The Pi keeps running the console when you close the browser.

![Snapd Panel desktop dashboard with CPU readings, installed snaps and recent changes](docs/dashboard.png)

*The [desktop](docs/dashboard.png) and [mobile](docs/mobile.png) screenshots use sample data.*

## What you can do

- Check CPU temperature and usage every five seconds. Select a card to see the last five minutes and Linux load averages.
- Browse installed snaps, retained revisions, publishers, channels and interface connections.
- Search the Snap Store, install strictly confined apps from stable channels, check for updates, revert or remove an app.
- Start, stop or restart snap services and inspect change progress by task.
- Switch between English and Simplified Chinese on the sign-in screen or in the toolbar. Each browser remembers its choice. Store descriptions and messages from snapd may retain their original language.

## Get started

Snapd Panel targets a Raspberry Pi running 64-bit Linux with systemd, OpenSSL 3, iproute2 and a working snapd installation. The tested device is a Raspberry Pi 4 Model B running a Debian 13 based system. Use a trusted private LAN and a stable IPv4 address.

### 1. Build on the Pi or another computer

From the repository root, use Go 1.26 or newer and Make.

```sh
make build
```

This creates `dist/snapd-panel` for Linux ARM64. The web assets are embedded. To build elsewhere and transfer a smaller installation bundle, see [Operations](docs/operations.md#build-on-another-computer).

### 2. Install on the Pi

```sh
ip -o -4 address show scope global
systemctl is-active snapd.socket
sudo bash scripts/install.sh 10.20.30.40/24
```

Replace `10.20.30.40/24` with the **device address and prefix** from the first command. In this example, Snapd Panel listens on `10.20.30.40:8443` and accepts clients on `10.20.30.0/24`. The installer creates a service account, generates a self-signed certificate on first use and enables the systemd services.

### 3. Set the password and sign in

```sh
sudo /opt/snapd-panel/snapd-panel passwd
```

Choose a unique password of **8 to 128 characters**. Open `https://10.20.30.40:8443/` with your own device address. Compare the certificate SHA-256 fingerprint shown by your browser with the one printed in the terminal before entering credentials. Stop if they differ.

Sign in as `admin`. There is no default password. Use the same terminal command to reset it. A reset or service restart ends all sessions. Otherwise sessions last up to seven days.

## How it works

```text
Browser on the LAN
     │ HTTPS
     ▼
Snapd Panel (unprivileged) ─── read requests ────► /run/snapd.socket
     │ confirmed change                                    ▲
     ▼                                                     │
/run/snapd-panel-write.sock ──► privileged helper ─────────┘
```

The helper checks the action, target and current snap state before submitting a change. Installation also checks the channel, confinement and revision. Device readings use Linux sysfs and procfs. The server keeps the latest 60 samples in memory.

## Project guide

| Path | Purpose |
| --- | --- |
| `cmd/snapd-panel/` | Entry point for the web service and local commands |
| `internal/server/` | HTTPS, request handling and change confirmations |
| `internal/auth/` | Admin credentials, sign-in limits and sessions |
| `internal/network/` | Private LAN configuration and validation |
| `internal/sensors/` | CPU sampling, memory, disk and device information |
| `internal/snapd/` | Snap queries, change validation and privileged helper |
| `web/` | Embedded browser UI, translations and illustrations |
| `scripts/`, `deploy/systemd/` | Installer and service units |
| `internal/*/*_test.go`, `tests/` | Go package tests and browser tests |

Read [Operations](docs/operations.md) for updates, backups and troubleshooting, [Security](SECURITY.md) for access boundaries, and [Contributing](CONTRIBUTING.md) for local checks.

Snapd Panel is an independent project. It is unaffiliated with Canonical and Raspberry Pi.
