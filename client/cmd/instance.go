//go:build !ios && !android

package cmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"text/tabwriter"

	"github.com/hashicorp/go-multierror"
	"github.com/kardianos/service"
	"github.com/spf13/cobra"

	nberrors "github.com/netbirdio/netbird/client/errors"
	"github.com/netbirdio/netbird/client/iface"
	"github.com/netbirdio/netbird/client/internal/instance"
	"github.com/netbirdio/netbird/client/internal/profilemanager"
)

const (
	purgeFlag           = "purge"
	applyDesktopEntries = "desktop-entries"

	stateNotInstalled = "not installed"
)

var purgeInstance bool

var instanceCmd = &cobra.Command{
	Use:   "instance",
	Short: "Manage the NetBird instances of this host",
	// netbird version reports the upstream release this build is based on.
	Version: instance.BuildVersion,
	Long: `Several NetBird instances can run side by side. Each named instance has its own
service, interface, profiles and connection, so one host can join several networks.

Every other command addresses the default instance unless --instance or the
NB_INSTANCE environment variable names another one:

  netbird instance add work
  netbird --instance work up
  netbird --instance work status`,
}

var instanceAddCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Create an instance and start its service",
	Long: `Creates an instance, then installs and starts its service. Names have up to 12
lowercase letters, digits and dashes. --management-url sets the management server
of the instance.`,
	Example: "  netbird instance add work --management-url https://netbird.example.com:443",
	Args:    cobra.ExactArgs(1),
	RunE:    instanceAdd,
}

var instanceListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List the instances of this host",
	Args:    cobra.NoArgs,
	RunE:    instanceList,
}

var instanceRemoveCmd = &cobra.Command{
	Use:     "remove <name>",
	Aliases: []string{"rm"},
	Short:   "Stop an instance and remove its service",
	Long: `Stops an instance and removes its service. The configuration stays on disk, so
adding the instance again restores its connection. --purge deletes it.
The peer stays registered in the management server. To remove it there too, first
run: netbird --instance <name> logout`,
	Args: cobra.ExactArgs(1),
	RunE: instanceRemove,
}

// instanceApplyAllCmd lets the installation packages handle the services of the
// named instances the way they handle the default one.
var instanceApplyAllCmd = &cobra.Command{
	Use:       "apply-all <install|uninstall|start|stop|desktop-entries>",
	Short:     "Run a service command, or add the desktop entry, for every named instance",
	Hidden:    true,
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"install", "uninstall", "start", "stop", applyDesktopEntries},
	RunE:      instanceApplyAll,
}

// instanceConfigureCmd writes the profile of the instance it runs in. The daemon
// ignores the URL that "service install" stores, so "instance add" needs this.
var instanceConfigureCmd = &cobra.Command{
	Use:    "configure",
	Short:  "Set the management server of the instance",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE:   instanceConfigure,
}

func init() {
	addManagementURLFlag(instanceAddCmd)
	addManagementURLFlag(instanceConfigureCmd)
	instanceRemoveCmd.Flags().BoolVar(&purgeInstance, purgeFlag, false, "also delete the configuration, profiles and logs of the instance")
	instanceCmd.AddCommand(instanceAddCmd, instanceListCmd, instanceRemoveCmd, instanceApplyAllCmd, instanceConfigureCmd)
}

// checkInstance fails when the command would address another instance than the
// user asked for.
func checkInstance(cmd *cobra.Command) error {
	if err := instance.Err(); err != nil {
		return err
	}
	f := cmd.Flag(instance.Flag)
	if f == nil || !f.Changed {
		return nil
	}
	name, err := instance.Normalize(f.Value.String())
	if err != nil {
		return err
	}
	if name != instance.Name() {
		return fmt.Errorf("--%s must stand directly after netbird, before the command", instance.Flag)
	}
	return nil
}

func instanceAdd(cmd *cobra.Command, args []string) error {
	name := args[0]
	if err := instance.ValidateName(name); err != nil {
		return err
	}
	exists, err := instanceExists(name)
	if err != nil {
		return err
	}
	if exists && instanceState(name) != stateNotInstalled {
		return fmt.Errorf("instance %q already exists", name)
	}

	if _, err := instance.Register(name); err != nil {
		return explainPermission(err)
	}
	if err := installInstance(cmd, name); err != nil {
		if exists {
			return err
		}
		if uerr := instance.Unregister(name); uerr != nil {
			cmd.PrintErrf("Warning: %v\n", uerr)
		}
		return err
	}
	if err := runForInstance(cmd, name, "service", "start"); err != nil {
		return err
	}
	if err := addDesktopEntry(name); err != nil {
		cmd.PrintErrf("Warning: failed to add the desktop entry: %v\n", err)
	}

	cmd.Printf("Instance %q is running. Connect it with:\n\n  netbird --%s %s up\n", name, instance.Flag, name)
	return nil
}

func installInstance(cmd *cobra.Command, name string) error {
	if managementURL != "" {
		if err := runForInstance(cmd, name, "instance", "configure", "--"+managementURLFlag, managementURL); err != nil {
			return err
		}
	}
	return runForInstance(cmd, name, "service", "install")
}

func instanceConfigure(*cobra.Command, []string) error {
	if instance.IsDefault() {
		return fmt.Errorf("--%s must name an instance", instance.Flag)
	}
	if err := instance.CheckRegistered(); err != nil {
		return err
	}
	_, err := profilemanager.UpdateOrCreateConfig(profilemanager.ConfigInput{
		ManagementURL: managementURL,
		ConfigPath:    profilemanager.DefaultConfigPath,
	})
	if err != nil {
		return fmt.Errorf("write the profile: %w", err)
	}
	return nil
}

func instanceList(cmd *cobra.Command, _ []string) error {
	entries, err := instance.List()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "NAME\tSERVICE\tSTATE\tINTERFACE")
	for _, e := range append([]instance.Entry{{}}, entries...) {
		name := e.Name
		if name == "" {
			name = instance.DefaultName
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, instance.ServiceName(e.Name), instanceState(e.Name), e.InterfaceName(iface.WgInterfaceDefault))
	}
	return w.Flush()
}

func instanceRemove(cmd *cobra.Command, args []string) error {
	name := args[0]
	if err := instance.ValidateName(name); err != nil {
		return err
	}
	exists, err := instanceExists(name)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("instance %q does not exist", name)
	}
	// Registering an existing instance changes nothing, but fails without the
	// permission to remove it. That must surface before the service stops.
	if _, err := instance.Register(name); err != nil {
		return explainPermission(err)
	}

	if state := instanceState(name); state != stateNotInstalled {
		if err := runForInstance(cmd, name, "service", "stop"); err != nil {
			cmd.PrintErrf("Warning: failed to stop instance %q: %v\n", name, err)
		}
		if err := runForInstance(cmd, name, "service", "uninstall"); err != nil {
			return err
		}
	}
	if err := removeDesktopEntry(name); err != nil {
		cmd.PrintErrf("Warning: failed to remove the desktop entry: %v\n", err)
	}
	if err := removeHostFiles(name); err != nil {
		cmd.PrintErrf("Warning: failed to remove files of the instance: %v\n", err)
	}
	if purgeInstance {
		if err := purgeInstanceData(name); err != nil {
			return err
		}
	}
	if err := instance.Unregister(name); err != nil {
		return err
	}

	cmd.Printf("Instance %q has been removed\n", name)
	return nil
}

func instanceApplyAll(cmd *cobra.Command, args []string) error {
	entries, err := instance.List()
	if err != nil {
		return err
	}
	var merr *multierror.Error
	for _, e := range entries {
		// One broken instance must not keep the others from starting.
		if args[0] == applyDesktopEntries {
			err = addDesktopEntry(e.Name)
		} else {
			err = runForInstance(cmd, e.Name, "service", args[0])
		}
		if err != nil {
			merr = multierror.Append(merr, err)
		}
	}
	return nberrors.FormatErrorOrNil(merr)
}

func instanceExists(name string) (bool, error) {
	entries, err := instance.List()
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.Name == name {
			return true, nil
		}
	}
	return false, nil
}

// runForInstance runs a netbird command in a process of the named instance, since
// a process cannot change the instance it belongs to.
func runForInstance(cmd *cobra.Command, name string, args ...string) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the netbird executable: %w", err)
	}
	child := exec.CommandContext(cmd.Context(), self, append([]string{"--" + instance.Flag, name}, args...)...) //nolint:gosec // own executable, validated name
	child.Stdout = cmd.OutOrStdout()
	child.Stderr = cmd.ErrOrStderr()
	if err := child.Run(); err != nil {
		return fmt.Errorf("%s %s of instance %q: %w", args[0], args[1], name, err)
	}
	return nil
}

func instanceState(name string) string {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s, err := newSVC(newProgram(ctx, cancel), &service.Config{Name: instance.ServiceName(name)})
	if err != nil {
		return "unknown"
	}
	status, err := s.Status()
	switch {
	case errors.Is(err, service.ErrNotInstalled):
		return stateNotInstalled
	case err != nil:
		return "unknown"
	case status == service.StatusRunning:
		return "running"
	case status == service.StatusStopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// removeHostFiles removes what the daemon of a named instance leaves outside its
// own directories. The package removal does the same for all instances.
func removeHostFiles(name string) error {
	if runtime.GOOS != "linux" || name == "" {
		return nil
	}
	service := instance.ServiceName(name)
	var merr *multierror.Error
	for _, path := range []string{
		"/etc/iproute2/rt_tables.d/" + service + ".conf",
		"/etc/ssh/ssh_config.d/99-" + service + ".conf",
	} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			merr = multierror.Append(merr, err)
		}
	}
	return nberrors.FormatErrorOrNil(merr)
}

func purgeInstanceData(name string) error {
	var merr *multierror.Error
	for _, dir := range instanceDataDirs(name) {
		if err := os.RemoveAll(dir); err != nil {
			merr = multierror.Append(merr, fmt.Errorf("delete %s: %w", dir, err))
		}
	}
	return nberrors.FormatErrorOrNil(merr)
}

// instanceDataDirs returns nothing for the default instance, whose data only the
// package removal may delete.
func instanceDataDirs(name string) []string {
	if name == "" {
		return nil
	}
	dirName := instance.ServiceName(name)
	switch runtime.GOOS {
	case "windows":
		programData := os.Getenv("PROGRAMDATA")
		if programData == "" {
			return nil
		}
		return []string{filepath.Join(programData, dirName)}
	case "freebsd":
		return []string{filepath.Join("/var/db", dirName), filepath.Join("/var/log", dirName)}
	default:
		return []string{
			filepath.Join("/etc", dirName),
			filepath.Join("/var/lib", dirName),
			filepath.Join("/var/log", dirName),
		}
	}
}

func explainPermission(err error) error {
	if errors.Is(err, fs.ErrPermission) {
		if runtime.GOOS == "windows" {
			return fmt.Errorf("%w: run the command in an elevated terminal", err)
		}
		return fmt.Errorf("%w: run the command with sudo", err)
	}
	return err
}
