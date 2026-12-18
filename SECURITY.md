# Security

Snapd Panel is a single-administrator console for a trusted private network. Anyone who can sign in can request software installation, removal and service changes. Keep port 8443 off the public internet.

## Access boundaries

- The web service runs as the dedicated `snapd-panel` user. It checks the client subnet, host and origin. State-changing browser requests use JSON over HTTPS.
- The `admin` account is independent of Linux accounts. Passwords are hashed with Argon2id and a random salt. Choose a long, unique password. The minimum is eight characters.
- A source address is temporarily rate limited after six failures in a one-minute window. Session cookies use Secure, HttpOnly and SameSite Strict. Sessions expire after seven days at most.
- Each confirmation belongs to a session and expires after two minutes. Removing an app also requires typing its name in the browser.
- A systemd socket restricts access to a short-lived root helper. The helper independently checks requests and does not accept shell commands. The web service can reach this helper, so protect its account and binary.
- Store access and software changes are delegated to snapd. Verify the publisher, version and system confinement before installing. Back up data before removing or reverting a snap.

## Reporting a problem

Use private vulnerability reporting on the repository if enabled. Otherwise contact the maintainer privately or request a private contact channel without posting sensitive details. Include the affected version, impact and a minimal reproduction. Remove credentials, cookies, private keys, device identifiers and network addresses from logs and screenshots.
