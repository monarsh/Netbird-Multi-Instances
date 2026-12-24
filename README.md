# Netbird-Multi-Instances

NetBird client and desktop UI that run several instances on one host. Each instance
connects to its own network and its own management server at the same time.

Based on NetBird v0.85.2. The original README is [README.upstream.md](README.upstream.md).
This is not an official NetBird build.

**Read the [full guide](guide.md) to install and use it.**

## Install

Download the files from the [releases page](https://github.com/monarsh/Netbird-Multi-Instances/releases).

Debian, Ubuntu (the UI needs Ubuntu 24.04, Debian 13 or later):

```bash
sudo apt install ./netbird_*_linux_amd64.deb ./netbird-ui_*_linux_amd64.deb
```

Stop the official NetBird repository from replacing this build:

```bash
sudo apt-mark hold netbird netbird-ui
```

Windows: run `netbird_installer_*_windows_amd64.exe`. The installer has no code signature,
so Windows SmartScreen shows a warning.

## Use

Run `instance` commands with `sudo`, or in an elevated terminal on Windows.

| Task | Command |
| --- | --- |
| Create an instance | `netbird instance add work --management-url https://netbird.example.com` |
| Connect it | `netbird --instance work up` |
| Show its status | `netbird --instance work status` |
| Open its UI | `netbird-ui --instance work`, or tray menu **Instances** |
| List all instances | `netbird instance list` |
| Delete it | `netbird instance remove work --purge` |

Commands without `--instance` address the default instance. `NB_INSTANCE=work` does the
same as `--instance work`. Put `--instance` before the command name.

## What each instance owns

| Resource | Default | Instance `work` |
| --- | --- | --- |
| Service | `netbird` / `Netbird` | `netbird-work` / `Netbird-work` |
| Interface | `wt0` | `wt-work` |
| WireGuard port | 51820 | 51821 (next free number) |
| Linux data | `/var/lib/netbird` | `/var/lib/netbird-work` |
| Windows data | `%ProgramData%\Netbird` | `%ProgramData%\Netbird-work` |

Routing tables, firewall rules, DNS entries and the control socket are separate too.

## Limits

- Two instances cannot route the same subnet. A named instance wins against the default one.
- Two instances cannot use an exit node at the same time. The default instance wins.
- On Linux without systemd-resolved, one instance at a time resolves its network's names.
- Automatic updates are off, because an official update would remove the instances.
- macOS and FreeBSD are not supported.
