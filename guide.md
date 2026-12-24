# Guide: use several NetBird instances

An instance is a separate NetBird client on the same computer. Each instance connects to its
own network, and all instances run at the same time.

- [1. Install](#1-install)
- [2. Create and connect an instance](#2-create-and-connect-an-instance)
- [3. Use an instance](#3-use-an-instance)
- [4. Desktop UI](#4-desktop-ui)
- [5. Remove an instance](#5-remove-an-instance)
- [6. Update or uninstall](#6-update-or-uninstall)
- [7. Instance or profile](#7-instance-or-profile)
- [8. Rules and limits](#8-rules-and-limits)
- [9. Solve problems](#9-solve-problems)
- [10. Reference](#10-reference)

Administrator rights: use `sudo` on Linux. On Windows, open the terminal with
**Run as administrator** and type the same commands without `sudo`.

## 1. Install

Download the files from the [releases page](https://github.com/monarsh/Netbird-Multi-Instances/releases).

**Linux with desktop** (Ubuntu 24.04, Debian 13 or later):

```bash
sudo apt install ./netbird_*_linux_amd64.deb ./netbird-ui_*_linux_amd64.deb
```

**Linux server** (no UI, use the `arm64` file on ARM):

```bash
sudo apt install ./netbird_*_linux_amd64.deb
```

Stop official updates, because the official package has no instances. Hold `netbird-ui` only if
you installed it:

```bash
sudo apt-mark hold netbird netbird-ui
```

**Windows:** run `netbird_installer_*_windows_amd64.exe`. The file has no code signature. If
SmartScreen shows a warning, select **More info**, then **Run anyway**. Open a new terminal afterwards.

An existing official NetBird installation becomes the **default** instance and keeps its connection.

Check the installation:

```bash
netbird instance --version
```

## 2. Create and connect an instance

The examples use the name `work`.

1. Create the instance. Leave out `--management-url` for NetBird Cloud.

   ```bash
   sudo netbird instance add work --management-url https://netbird.example.com
   ```

2. Connect it. NetBird opens a browser for the login.

   ```bash
   netbird --instance work up
   ```

   On a server without a browser, use a setup key from the NetBird dashboard:

   ```bash
   netbird --instance work up --setup-key YOUR_SETUP_KEY
   ```

   If the message `this profile has no owner` appears, for example in an SSH session, claim the
   profile for your user. Then connect again.

   ```bash
   sudo netbird --instance work profile claim default
   ```

   On Windows, run the command that the message shows in an administrator terminal.

3. Check the connection.

   ```bash
   netbird --instance work status
   ```

4. List all instances.

   ```bash
   netbird instance list
   ```

   ```text
   NAME     SERVICE       STATE    INTERFACE
   default  netbird       running  wt0
   work     netbird-work  running  wt-work
   ```

   STATE is the state of the service. Use `status` to see the network connection.

Repeat the steps with another name for each further network. The instances start with the computer.

**Names:** 1 to 12 characters. Use lowercase letters, digits and dashes. A dash cannot be first or last.
Some names are reserved, for example `default` and `ui`.

## 3. Use an instance

Put `--instance NAME` directly after `netbird`. The rest of the command stays the same.
A command without `--instance` addresses the default instance.

| Task | Command |
| --- | --- |
| Connect | `netbird --instance work up` |
| Disconnect | `netbird --instance work down` |
| Show details of all peers | `netbird --instance work status -d` |
| List networks | `netbird --instance work networks list` |
| Open SSH to a peer | `netbird --instance work ssh user@peer` |
| Set the device name | `netbird --instance work up --hostname my-laptop-work` |
| Restart the service (administrator) | `netbird --instance work service restart` |
| Delete the device from the network | `netbird --instance work deregister` |

To use one instance for a whole terminal, set `NB_INSTANCE`.

Linux:

```bash
export NB_INSTANCE=work
```

Windows PowerShell:

```powershell
$env:NB_INSTANCE = "work"
```

`--instance` has priority over `NB_INSTANCE`. Use `--instance default` to address the default
instance in that terminal.

## 4. Desktop UI

Each instance has its own window and tray icon. The window title shows the name, for example
**NetBird (work)**.

- **From the tray:** open the tray menu, select **Instances**, then select the name.
  The menu shows **Instances** only when a named instance exists. Restart the UI if a new name is missing.
- **From a terminal on Linux:**

  ```bash
  netbird-ui --instance work
  ```

- **From PowerShell on Windows:**

  ```powershell
  & "$env:ProgramFiles\Netbird\netbird-ui.exe" --instance work
  ```

- **From the application menu on Linux:** select **NetBird (work)**.

To open the UI at login, open **Settings** in the window of that instance and turn on
**Launch NetBird UI at Login**. Each instance has its own setting. The service of an instance always
starts with the computer, also without the UI.

## 5. Remove an instance

1. Delete the device from the network. Skip this step to keep the device in the dashboard.

   ```bash
   netbird --instance work deregister
   ```

2. Remove the instance and its data.

   ```bash
   sudo netbird instance remove work --purge
   ```

Without `--purge`, the data stays on the computer. Then `netbird instance add work` restores the instance.

`--purge` deletes the data permanently. It does not affect other instances.

## 6. Update or uninstall

**Update:** download the new files and install them as in step 1. All instances keep their data and
restart. Automatic updates are off in this build.

**Uninstall:** all services stop. The data and the list of instances stay, so a new installation
restores them. To delete everything, first remove each instance with `--purge`.

**Go back to official NetBird:**

1. Remove every named instance, as in step 5. The official version cannot run them.
2. On Linux, run `sudo apt-mark unhold netbird netbird-ui`.
3. Uninstall this build and install the official one. The default instance keeps its data.

## 7. Instance or profile

| | Profile | Instance |
| --- | --- | --- |
| Networks at the same time | one | several |
| Administrator rights to create | no | yes |
| Use it to | switch between accounts | stay connected to several networks |

Each instance also has its own profiles: `netbird --instance work profile list`.

## 8. Rules and limits

- **Same subnet:** two networks must not route the same subnet, for example `192.168.1.0/24`.
  On Linux, the named instance gets the traffic, not the default one. Turn the route off in one instance:
  `netbird --instance work networks deselect NETWORK_ID`.
- **Exit node:** use an exit node in one instance only. On Linux, the default instance has priority.
- **Same NetBird range:** each network uses a part of `100.64.0.0/10`. If two networks use the same
  part, change the network range of one in its dashboard.
- **DNS on Linux:** use `systemd-resolved`. Without it, only one instance at a time resolves the names of its network.
- **DNS for all names:** set a nameserver for all domains in one network only.
- **Tests:** the project tests two connected networks on Linux. On Windows it tests the services, the UI
  and the installer, but not two connected networks.
- **Not supported:** macOS, FreeBSD, Android and iOS.

## 9. Solve problems

| Problem | Solution |
| --- | --- |
| `instance does not exist` | Create it: `sudo netbird instance add work` |
| `instance "work" already exists` | Use it, or remove it first |
| `permission denied` with `instance add` | Use `sudo`, or an administrator terminal |
| `flag provided but not defined: -instance` with `ssh` | Write `netbird --instance work ssh …`, not `netbird ssh --instance work …` |
| `unknown flag: --instance` | The official version replaced this build. Install this build again. Your instances are still there. |
| `failed to connect to daemon` | Start the service: `sudo netbird --instance work service start` |
| `this profile has no owner` | Claim the profile, see section 2, step 2 |
| Status is `NeedsLogin` | Run `netbird --instance work up` |
| Wrong network answers | Check for the same subnet in two networks, see section 8 |
| Names do not resolve on Linux | Check that `systemctl is-active systemd-resolved` prints `active` |

Read the log on Linux:

```bash
sudo tail -n 100 /var/log/netbird-work/client.log
```

Read the log on Windows, in an administrator PowerShell:

```powershell
Get-Content "$env:ProgramData\Netbird-work\client.log" -Tail 100
```

Create a file with logs for support:

```bash
netbird --instance work debug bundle
```

## 10. Reference

### Management commands

| Command | Result |
| --- | --- |
| `netbird instance add NAME [--management-url URL]` | Create an instance and start its service |
| `netbird instance list` | List all instances |
| `netbird instance remove NAME [--purge]` | Remove an instance; `--purge` also deletes its data |
| `netbird instance --version` | Show the version of this build |
| `netbird version` | Show the NetBird version it is based on |

### Resources of an instance

| Resource | Default instance | Instance `work` |
| --- | --- | --- |
| Service on Linux | `netbird` | `netbird-work` |
| Service on Windows | `Netbird` | `Netbird-work` |
| Interface | `wt0` | `wt-work` |
| WireGuard port (UDP) | 51820 | 51821, the next instance 51822 |
| Data on Linux | `/var/lib/netbird` | `/var/lib/netbird-work` |
| Log on Linux | `/var/log/netbird` | `/var/log/netbird-work` |
| Service variables on Linux | `/etc/sysconfig/netbird` | `/etc/sysconfig/netbird-work` |
| Data and log on Windows | `%ProgramData%\Netbird` | `%ProgramData%\Netbird-work` |
| Control socket on Linux | `/var/run/netbird.sock` | `/var/run/netbird-work.sock` |

The list of instances is in `/etc/netbird-instances.json`, or in the Windows registry key
`HKLM\SOFTWARE\NetBird\Instances`. Do not edit it.
