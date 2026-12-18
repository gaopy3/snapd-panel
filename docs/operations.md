# Operations

## Build on another computer

Run these commands from the repository root. Substitute your SSH destination for `user@device`.

```sh
make package
scp dist/snapd-panel-linux-arm64.tar.gz user@device:
ssh user@device
```

On the Pi, unpack the bundle in a new directory. Use the device address and prefix from `ip` in place of the example.

```sh
mkdir -p ~/snapd-panel-install
cd ~/snapd-panel-install
tar xzf ~/snapd-panel-linux-arm64.tar.gz
ip -o -4 address show scope global
sudo bash scripts/install.sh 10.20.30.40/24
sudo /opt/snapd-panel/snapd-panel passwd
```

The installer needs administrator rights. Review the scripts and install only a build you trust. The CLI and installation messages are in English. Language selection applies to the web interface.

## Files on the device

| Location | Contents |
| --- | --- |
| `/opt/snapd-panel/snapd-panel` | Web service, password command and change helper |
| `/etc/snapd-panel/network` | One private IPv4 address with its LAN prefix |
| `/etc/snapd-panel/admin.json` | Argon2id parameters, random salt and password hash |
| `/etc/snapd-panel/server.crt` | TLS certificate |
| `/etc/snapd-panel/key.pem` | Private key |
| `/etc/systemd/system/snapd-panel*` | Service and socket units |

Keep backups of device configuration private. No device configuration belongs in a source archive.

## Check service health

```sh
systemctl status snapd-panel.service snapd-panel-write.socket snapd.socket
sudo journalctl -u snapd-panel.service -n 50 --no-pager
sudo openssl x509 -in /etc/snapd-panel/server.crt -noout -dates -fingerprint -sha256
```

Use the exact IPv4 address and port in the certificate and configuration. Requests through aliases or proxies can fail the host, origin or subnet checks. If the password is lost, run `sudo /opt/snapd-panel/snapd-panel passwd` in an interactive terminal. The password has no effect on Linux accounts.

CPU usage needs two samples. The first percentage appears after about five seconds. A dash indicates missing data. The sampler checks the CPU thermal zone and falls back to a CPU hwmon temperature channel. The web interface displays times in the browser's time zone.

## Upgrade or roll back

Keep the previous trusted build and its matching units. Back up `/etc/snapd-panel` in a root-only location before upgrading. Build or unpack the new version and run `sudo bash scripts/install.sh` from its root. The installer reads the saved address, preserves the certificate and account, replaces the executable and units and restarts the console. On versions without a saved network file, pass the device address and prefix again.

To roll back, reinstall the previous trusted bundle with the same device address. If that version uses different configuration files, restore its matching private backup before restarting. Verify the certificate and service status again.

## Replace the certificate or change address

The generated certificate lasts 365 days. To renew it, first check that a trusted installer and build are available on the Pi. From the directory containing the installer, stop the service and save the old pair in a new root-only directory.

```sh
sudo systemctl stop snapd-panel.service snapd-panel-write.socket
backup=$(sudo mktemp -d /var/backups/snapd-panel-tls.XXXXXXXX)
sudo mv /etc/snapd-panel/server.crt /etc/snapd-panel/key.pem "$backup/"
sudo bash scripts/install.sh 10.20.30.40/24
```

Substitute the current or new device address. Verify the new fingerprint in every browser. If installation fails, retain the backup and inspect the error before restoring the previous pair and matching address.

## Stop or resume

```sh
sudo systemctl disable --now snapd-panel.service snapd-panel-write.socket
sudo systemctl enable --now snapd-panel-write.socket snapd-panel.service
```

Stopping the dashboard leaves installed snaps alone.
