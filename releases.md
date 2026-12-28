# Releases

Versions follow [Semantic Versioning](https://semver.org). A version with a suffix, such as
`-beta.1`, is a pre-release. A production version collects the notes of its pre-releases.

## v1.0.0

First production version. Based on NetBird v0.86.0. It concludes `v1.0.0-beta.1`, `v1.0.0-beta.2` and
`v1.0.0-beta.3`. The [guide](https://github.com/monarsh/Netbird-Multi-Instances/blob/main/guide.md) explains how to use it.

### Added

- Several NetBird instances run on one host. Each one has its own service, interface, port, routes, firewall rules, DNS entries and data.
- `netbird instance add`, `list` and `remove` manage the instances.
- `--instance <name>` and `NB_INSTANCE` select the instance for every command.
- The desktop UI opens one window and one tray icon per instance. The tray menu **Instances** opens the others.
- Packages: deb for Linux (client amd64 and arm64, UI amd64), installer and zip for Windows amd64.
- An upgrade keeps all instances and their data, and restarts their services.
- `guide.md` explains how to install, use, update and remove instances.

### Changed

- The client and the UI are based on NetBird [v0.86.0](https://github.com/netbirdio/netbird/releases/tag/v0.86.0). The first pre-releases used v0.85.2.
- Automatic updates are off, because an official update would remove the instances.

### Fixed

- Each instance writes the name of its routing table to its own file, so instances do not overwrite the names of each other.
- `netbird instance remove` and the package removal delete the routing table name and the SSH client configuration of the instance.

### Known limits

- The Windows files have no code signature, so SmartScreen shows a warning.
- The tests connect two networks at the same time on Linux only. On Windows they cover the installer, the services and the UI.
- Two instances cannot use the same subnet or two exit nodes at the same time.
- On Linux without `systemd-resolved`, only one instance at a time resolves the names of its network.

## v1.0.0-beta.3

Based on NetBird v0.86.0.

### Changed

- The client and the UI are updated from NetBird v0.85.2 to [v0.86.0](https://github.com/netbirdio/netbird/releases/tag/v0.86.0). An upgrade keeps all instances and their data.

### Fixed

- NetBird v0.86.0 writes the name of its routing table to one fixed file. Each instance now has its own file, so instances do not overwrite the names of each other.
- `netbird instance remove` and the package removal delete the routing table name and the SSH client configuration of the instance.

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
