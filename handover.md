# Handover

Update this file after every change.

## Status

- Current version: see `multi/VERSION`. Upstream base: NetBird v0.86.0 (`multi/UPSTREAM_VERSION`).
- History: each upstream release has one import commit, "Import NetBird vX.Y.Z", without the upstream
  workflows. The imports follow each other, and `main` merges each one.
  `git diff $(git log --format=%H --grep='^Import NetBird' -1)` shows every change to upstream.
- `v1.0.0` is the production version, released on request of the owner. The next change starts `v1.0.1-beta.1`
  (fix) or `v1.1.0-beta.1` (new function).
- `v1.0.0-beta.1` passed the workflow on Ubuntu 24.04 and Windows: build, unit tests, two
  networks on one Linux host, and the life cycle of the packages on both systems.
- `v1.0.0-beta.2` adds the user guide `guide.md`. Update the guide when a command or limit changes.
- `v1.0.0-beta.3` moves to NetBird v0.86.0. Its test upgraded from `v1.0.0-beta.2`.
- The owner deleted the pre-releases `v1.0.0-beta.1` to `beta.3` from GitHub. Their notes remain in `releases.md`.
  A Claude Code session cannot delete releases (HTTP 403), so the owner does it.
  The package test downloads `v1.0.0` for its upgrade, so do not delete that release.

## Rules of the owner

1. Reply in English, in Simplified Technical English: answer, reason, steps; 15 lines at most.
2. Follow Semantic Versioning. Publish every fix or change as a tagged pre-release.
3. Release a production version only when the owner asks. Collect the pre-release notes in `releases.md`.
4. After every change, update `releases.md` and `handover.md`, commit, and push to `main`.
5. Use GitHub-hosted runners while the repository is public, self-hosted runners when it is private.

`AGENTS.md` (upstream) also applies: commit messages carry no attribution trailers.

## Release steps

1. Change `multi/VERSION`, for example to `1.0.0-beta.2`.
2. Add a section `## v1.0.0-beta.2` to `releases.md`. The workflow copies it to the release.
3. Commit and push to `main`. The workflow `.github/workflows/multi.yml` builds and tests.
4. The workflow then creates the tag `v1.0.0-beta.2` and publishes the pre-release. It publishes
   a version without a suffix as a production release, so write one only when the owner asks.

A Claude Code session cannot push tags (HTTP 403). That is why the workflow creates them.
A push that changes only `*.md` files at the top level does not start the workflow.

## Design

- `client/internal/instance` reads the name from `--instance` or `NB_INSTANCE` while packages
  initialise, and derives every host-wide name from it. The default instance keeps the original names.
- Each named instance has a slot number. Ports, routing tables and firewall marks add the slot.
  The registry is `/etc/netbird-instances.json`, or `HKLM\SOFTWARE\NetBird\Instances` on Windows.
- `client/cmd/instance.go` holds the `netbird instance` commands. They start a child process per
  instance, because a process cannot change its instance.
- All instances share one firewall mark for control traffic, so it never enters another tunnel.
- `client/internal/dns/file_owner_unix.go` lets one instance at a time manage `/etc/resolv.conf`.
- `client/server/server.go` creates no update manager. That turns automatic updates off.
- `client/ui/tray_instances.go` is the tray submenu. `client/ui/services/autostart_instance*.go`
  is the login entry of named instances.

- `netbird instance add --management-url` writes the URL to the profile with the hidden command
  `netbird instance configure`. The upstream daemon ignores the URL of `service install`.

- Each profile belongs to one user (upstream rule). `instance add` does not set the owner. A user at the
  console gets it automatically, an SSH user runs `sudo netbird --instance NAME profile claim default`.

## Build and test

| Task | Command |
| --- | --- |
| Build all packages into `dist/multi` | `multi/build.sh` |
| Unit tests | `multi/test/unit.sh` |
| Two instances on two networks (root, network namespaces) | `multi/test/e2e.sh <netbird> <combined server>` |
| deb life cycle (disposable systemd host, root) | `multi/test/packages.sh dist/multi` |
| Windows life cycle (disposable Windows host) | `multi/test/installer.ps1 -Packages dist\multi` |

Build packages on Ubuntu 24.04: Go, Node 22, pnpm, `libgtk-4-dev libwebkitgtk-6.0-dev
gcc-mingw-w64-x86-64 nsis p7zip-full zip unzip`.

## Move to a new upstream version

1. Fetch the tag: `git fetch --depth 1 upstream refs/tags/vX.Y.Z:refs/tags/vX.Y.Z`.
2. Create the import commit. Its tree is the tag without `.github/workflows`, `.github/dependabot.yml`
   and `.github/FUNDING.yml`. Its parent is the previous import commit. Use `git commit-tree`.
3. Run `git merge <import commit>` on `main` and solve the conflicts. In `client/server/server.go`,
   keep `updateManager` nil.
4. Search the new upstream code for fixed names: files, ports, sockets, `wt0`, table names. Two instances
   must not share them. Example: `rt_tables.d/netbird.conf` in v0.86.0.
5. Change `multi/UPSTREAM_VERSION`, `multi/VERSION` and the version in `README.md`. Run all tests.

## Open points

- Cinnamon 6.6.9 (Mint 22.3) freezes of about 0.5 s, reported by the owner. The Cinnamon process used 1.6 GB after
  22 hours. Test with the same version: with 1 GB in Cinnamon, its garbage collection stops the desktop for up to
  0.4 s, also without NetBird. So the memory growth is the problem to solve.
  First memory log of the owner: flat for 15 idle hours without the UI, then 1 MB per minute with 2 UIs in daytime.
  Controlled test of the owner (2026-12-30, 2 hours, 2 UIs switched on and off every 20 minutes): 435 MB, growth of
  0 to 7 KB per minute, on and off alike. So the running UI does not cause the growth. No fix in NetBird is planned.
  Limit: only 1 new window opened in that test, so use of NetBird windows was not covered on the owner's computer.
  Tests with 2 live UIs on Cinnamon 6.6.9: 213 tray icon updates, 60 tray menus and 40 window switches gave no
  growth. 40 window openings gave 35 KB each. An open, hidden or minimized window gave no growth in 75 s.
  Not tested: SSO session expiry, real peers, a real GPU. Earlier window tests are not valid: `xdotool windowclose`
  destroys the window and stops the UI. Use `wmctrl -c`.
  Next step: the owner records which programs open windows while the memory grows.
- Without `xapp-sn-watcher`, the UI provides the tray service itself and shows the icon of only one instance,
  because `RegisterStatusNotifierItem` in `client/ui/tray_watcher_linux.go` compares the path and not the sender.

- The Windows files have no code signature.
- `TestICEBind_*` and `TestModuleStatus` fail in containers without IPv6 or kernel modules, in upstream too.
- Windows tests cover services, pipes, data and UI start. No test connects two networks on Windows.
- No arm64 build of the Linux UI, and no arm64 build for Windows.
