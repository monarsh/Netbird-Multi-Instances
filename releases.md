# Releases

Versions follow [Semantic Versioning](https://semver.org). A version with a suffix, such as
`-beta.1`, is a pre-release. A production version collects the notes of its pre-releases.

## v1.0.0-beta.2

Based on NetBird v0.85.2. The program is the same as in v1.0.0-beta.1.

### Added

- [guide.md](https://github.com/monarsh/Netbird-Multi-Instances/blob/main/guide.md) explains how to install, use, update and remove instances.

## v1.0.0-beta.1

Based on NetBird v0.85.2.

### Added

- Several NetBird instances run on one host. Each one has its own service, interface, port, routes, firewall rules, DNS entries and data.
- `netbird instance add`, `list` and `remove` manage the instances.
- `--instance <name>` and `NB_INSTANCE` select the instance for every command.
- The desktop UI opens one window and one tray icon per instance. The tray menu **Instances** opens the others.
- Packages: deb for Linux (client amd64 and arm64, UI amd64), installer and zip for Windows amd64.
- Package upgrades keep all instances and restart their services.

### Changed

- Automatic updates are off, because an official update would remove the instances.

### Known limits

- Two instances cannot route the same subnet, or use an exit node, at the same time.
- On Linux without systemd-resolved, one instance at a time resolves its network's names.
- The Windows files have no code signature.
