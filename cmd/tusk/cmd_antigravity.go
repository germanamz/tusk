package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/germanamz/tusk/internal/antigravityplugin"
	"github.com/germanamz/tusk/internal/claudeplugin"
	"github.com/germanamz/tusk/internal/version"
	"github.com/germanamz/tusk/internal/workspace"
)

// newAntigravityCmd builds the `tusk antigravity` (alias `agy`) command group
// for the workspace plugin Antigravity auto-discovers under .agents/plugins/tusk/.
func newAntigravityCmd() *cobra.Command {
	agyCmd := &cobra.Command{
		Use:     "antigravity",
		Aliases: []string{"agy"},
		Short:   "Install and inspect the Antigravity plugin for this workspace",
		Long: `Manage the Antigravity plugin tusk ships for this workspace.

The plugin lives at <workspace>/.agents/plugins/tusk/, where Antigravity
discovers and enables it automatically for sessions inside the workspace.
It carries four things:

  * The tusk MCP server (mcp_config.json running "tusk mcp"), so the agent
    has the tusk_* tools.
  * The vault skill (skills/vault/SKILL.md) with workflows for querying,
    tracing path refs and updating notes.
  * A SessionStart hook that injects the vault orientation and [context]
    digest at session startup.
  * PostToolUse and PreInvocation hooks that remind the agent after it edits
    a file when vault pages name that file (edge types with paths = true).
    Each file is mentioned once per conversation.

Run "tusk antigravity install" once per workspace (or "tusk init --antigravity"),
and again after upgrading tusk to refresh the plugin.`,
	}

	agyCmd.AddCommand(newAntigravityInstallCmd())
	agyCmd.AddCommand(newAntigravityUninstallCmd())
	agyCmd.AddCommand(newAntigravityStatusCmd())
	agyCmd.AddCommand(newAntigravityContextCmd())
	agyCmd.AddCommand(newAntigravityRefsCmd())
	agyCmd.AddCommand(newAntigravityHookCmd())

	return agyCmd
}

func newAntigravityInstallCmd() *cobra.Command {
	var options antigravityplugin.InstallOptions

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install the Antigravity plugin into this workspace",
		Long: `Write the tusk Antigravity plugin to <workspace>/.agents/plugins/tusk/.

Antigravity auto-discovers plugins in .agents/plugins/ when a session opens in
the workspace or any subdirectory, so no extra approval file is needed.

Re-running install is safe: it rewrites the files it owns. It refuses an
.agents/plugins/tusk folder it did not write unless you pass --force.

The plugin runs the binary named by --bin, "tusk" on PATH by default. A
relative path resolves against the workspace root; hooks.json rebases it from
.agents/plugins/tusk automatically.`,
		Example: `  # Install for this workspace
  tusk antigravity install

  # Point the plugin at a locally built binary
  tusk antigravity install --bin ./bin/tusk`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, rootErr := antigravityWorkspaceRoot(cmd)

			if rootErr != nil {
				return rootErr
			}

			options.Root = root
			options.Version = version.Current

			return runAntigravityInstall(cmd.OutOrStdout(), options)
		},
	}

	installCmd.Flags().StringVar(&options.Bin, "bin", antigravityplugin.DefaultBin, "tusk binary the plugin runs")
	installCmd.Flags().BoolVar(&options.Force, "force", false, "replace an .agents/plugins/tusk folder tusk did not write")

	return installCmd
}

// runAntigravityInstall installs the Antigravity plugin and prints what
// changed. Shared by `tusk antigravity install` and `tusk init --antigravity`.
func runAntigravityInstall(out io.Writer, options antigravityplugin.InstallOptions) error {
	report, installErr := antigravityplugin.Install(options)

	if errors.Is(installErr, antigravityplugin.ErrForeignPlugin) {
		return fmt.Errorf("antigravity install: %s exists and tusk did not write it; pass --force to replace it", antigravityplugin.PluginDir(options.Root))
	}

	if installErr != nil {
		return fmt.Errorf("antigravity install: %w", installErr)
	}

	if warning := claudeBinaryWarning(options.Root, options.Bin); warning != "" {
		report.Warnings = append(report.Warnings, warning)
	}

	_, _ = fmt.Fprintf(out, "Installed the tusk plugin for Antigravity (%s).\n", options.Version)
	writeAntigravityReport(out, report)
	_, _ = fmt.Fprintf(out, "\nStart Antigravity inside %s: it auto-discovers .agents/plugins/tusk.\n", options.Root)

	return nil
}

func newAntigravityUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the Antigravity plugin from this workspace",
		Long:  `Remove <workspace>/.agents/plugins/tusk/ from this workspace.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, rootErr := antigravityWorkspaceRoot(cmd)

			if rootErr != nil {
				return rootErr
			}

			report, uninstallErr := antigravityplugin.Uninstall(root)

			if errors.Is(uninstallErr, antigravityplugin.ErrForeignPlugin) {
				return fmt.Errorf("antigravity uninstall: %s was not written by tusk; remove it yourself", antigravityplugin.PluginDir(root))
			}

			if uninstallErr != nil {
				return fmt.Errorf("antigravity uninstall: %w", uninstallErr)
			}

			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Removed the tusk plugin for Antigravity.")
			writeAntigravityReport(cmd.OutOrStdout(), report)

			return nil
		},
	}
}

func newAntigravityStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Report the Antigravity plugin installed in this workspace",
		Long: `Report whether the plugin is installed, the tusk version it was installed
by against this binary's, the binary it runs and whether that resolves, and
whether its hooks and vault skill are present.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, rootErr := antigravityWorkspaceRoot(cmd)

			if rootErr != nil {
				return rootErr
			}

			report, statusErr := antigravityplugin.Status(root)

			if statusErr != nil {
				return fmt.Errorf("antigravity status: %w", statusErr)
			}

			writeAntigravityStatus(cmd.OutOrStdout(), root, report)

			return nil
		},
	}
}

func writeAntigravityStatus(out io.Writer, root string, report *antigravityplugin.StatusReport) {
	switch {
	case !report.Installed:
		_, _ = fmt.Fprintf(out, "plugin:     not installed (run tusk antigravity install)\n")

		return
	case report.Foreign:
		_, _ = fmt.Fprintf(out, "plugin:     %s exists but tusk did not write it\n", report.PluginDir)

		return
	}

	_, _ = fmt.Fprintf(out, "plugin:     %s\n", report.PluginDir)

	current := strings.TrimPrefix(version.Current, "v")

	if report.Version == current {
		_, _ = fmt.Fprintf(out, "version:    %s (matches this binary)\n", report.Version)
	} else {
		_, _ = fmt.Fprintf(out, "version:    %s (this binary is %s; run tusk antigravity install)\n", report.Version, current)
	}

	binLine := report.Bin

	if warning := claudeBinaryWarning(root, report.Bin); warning != "" {
		binLine += " (" + warning + ")"
	}

	_, _ = fmt.Fprintf(out, "binary:     %s\n", binLine)
	_, _ = fmt.Fprintf(out, "hooks:      %s\n", presenceLabel(report.HasHooks))
	_, _ = fmt.Fprintf(out, "skill:      %s\n", presenceLabel(report.HasSkill))
}

func presenceLabel(present bool) string {
	if present {
		return "installed"
	}

	return "missing (run tusk antigravity install)"
}

func writeAntigravityReport(out io.Writer, report *antigravityplugin.Report) {
	for _, note := range report.Notes {
		_, _ = fmt.Fprintf(out, "  - %s\n", note)
	}

	for _, warning := range report.Warnings {
		_, _ = fmt.Fprintf(out, "warning: %s\n", warning)
	}
}

func antigravityWorkspaceRoot(cmd *cobra.Command) (string, error) {
	ws, findErr := findWorkspace(cmd)

	if findErr != nil {
		return "", fmt.Errorf("antigravity: %w", findErr)
	}

	return ws.Root, nil
}

func newAntigravityContextCmd() *cobra.Command {
	var maxBytes int

	contextCmd := &cobra.Command{
		Use:   "context",
		Short: "Print the context block the Antigravity plugin injects at session start",
		Long: `Print the block the plugin injects on SessionStart: a short orientation
(the vault's declared node types with counts, edge types, each alias with its
description or the command it runs, index state), then the [context] digest
("tusk context") when tusk.toml declares one.

The block stays within [context] max-bytes (default 16384). Over budget, it
drops alias sections first, then recent nodes, then pinned nodes, a whole node
at a time, and says so in its last line. The orientation is never cut.

It never fails a session: outside a workspace it prints nothing, a broken
tusk.toml prints a one-line notice, and a missing index prints the
orientation alone. It always exits 0.`,
		Example: `  # Preview what an Antigravity session sees at startup
  tusk antigravity context

  # Preview with a tighter budget
  tusk antigravity context --max-bytes 4096`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ws, findErr := findWorkspace(cmd)

			if findErr != nil {
				return nil
			}

			_, _ = io.WriteString(cmd.OutOrStdout(), buildVaultContextBlock(cmd, ws, maxBytes))

			return nil
		},
	}

	contextCmd.Flags().IntVar(&maxBytes, "max-bytes", 0, "override the block's byte budget ([context] max-bytes, default 16384)")

	return contextCmd
}

func newAntigravityRefsCmd() *cobra.Command {
	var limit int

	refsCmd := &cobra.Command{
		Use:   "refs <path>",
		Short: "Print the reminder the Antigravity plugin injects after an edit",
		Long: `Print the reminder the plugin injects after Antigravity edits a file: the
vault pages that name the file, or a directory above it, in inline code, a
link, or a frontmatter value, with the lines and sections they name it in.

Pages name paths through edge types that set paths = true in tusk.toml. The
path may be absolute or relative to the current directory (the --workspace
directory, when one is given); one outside the workspace prints nothing.

It always exits 0.`,
		Example: `  # Preview the reminder an edit to this file would trigger
  tusk antigravity refs server/ledger/core/service.go`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runClaudeRefs(cmd, args[0], limit)
		},
	}

	refsCmd.Flags().IntVar(&limit, "max", claudeplugin.DefaultMaxRefPages, "list at most N pages")

	return refsCmd
}

func newAntigravityHookCmd() *cobra.Command {
	hookCmd := &cobra.Command{
		Use:    "hook",
		Short:  "(internal) Antigravity lifecycle hook handlers",
		Hidden: true,
	}

	hookCmd.AddCommand(newAntigravityHookSessionStartCmd())
	hookCmd.AddCommand(newAntigravityHookPostToolUseCmd())
	hookCmd.AddCommand(newAntigravityHookPreInvocationCmd())

	return hookCmd
}

func newAntigravityHookSessionStartCmd() *cobra.Command {
	var (
		pluginVersion string
		maxBytes      int
	)

	sessionCmd := &cobra.Command{
		Use:   "session-start",
		Short: "Handle Antigravity SessionStart hook JSON on stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAntigravitySessionStartHook(cmd, pluginVersion, maxBytes)
		},
	}

	sessionCmd.Flags().StringVar(&pluginVersion, "plugin-version", "", "tusk version the calling plugin was installed by")
	sessionCmd.Flags().IntVar(&maxBytes, "max-bytes", 0, "override the block's byte budget")

	return sessionCmd
}

func runAntigravitySessionStartHook(cmd *cobra.Command, pluginVersion string, maxBytes int) error {
	driftWarning := ""

	if pluginVersion != "" && pluginVersion != version.Current {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "tusk plugin is %s, binary is %s; run tusk antigravity install\n", pluginVersion, version.Current)
		driftWarning = fmt.Sprintf("tusk Antigravity plugin is %s, binary is %s; run `tusk antigravity install` to update.", pluginVersion, version.Current)
	}

	input, decodeErr := antigravityplugin.DecodeHookInput(cmd.InOrStdin())

	if decodeErr != nil {
		return writeHookJSON(cmd.OutOrStdout(), antigravityplugin.SessionStartOutput("", driftWarning))
	}

	dir, dirErr := hookStartDir(cmd, input)

	if dirErr != nil {
		return writeHookJSON(cmd.OutOrStdout(), antigravityplugin.SessionStartOutput("", driftWarning))
	}

	ws, findErr := workspace.Find(dir)

	if findErr != nil {
		return writeHookJSON(cmd.OutOrStdout(), antigravityplugin.SessionStartOutput("", driftWarning))
	}

	block := buildVaultContextBlock(cmd, ws, maxBytes)

	return writeHookJSON(cmd.OutOrStdout(), antigravityplugin.SessionStartOutput(block, driftWarning))
}

func newAntigravityHookPostToolUseCmd() *cobra.Command {
	var limit int

	postCmd := &cobra.Command{
		Use:   "post-tool-use",
		Short: "Handle Antigravity PostToolUse hook JSON on stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAntigravityPostToolUseHook(cmd, limit)
		},
	}

	postCmd.Flags().IntVar(&limit, "max", claudeplugin.DefaultMaxRefPages, "list at most N pages")

	return postCmd
}

func runAntigravityPostToolUseHook(cmd *cobra.Command, limit int) error {
	input, decodeErr := antigravityplugin.DecodeHookInput(cmd.InOrStdin())

	if decodeErr != nil || strings.TrimSpace(input.Error) != "" {
		return writeEmptyHookJSON(cmd.OutOrStdout())
	}

	rawPath := antigravityplugin.ExtractEditedPath(input)
	statePath := antigravityplugin.RefStatePath(input)

	if rawPath == "" || statePath == "" {
		return writeEmptyHookJSON(cmd.OutOrStdout())
	}

	dir, dirErr := hookStartDir(cmd, input)

	if dirErr != nil {
		return writeEmptyHookJSON(cmd.OutOrStdout())
	}

	ws, target, ok := resolvePathRefTarget(dir, rawPath)

	if !ok {
		return writeEmptyHookJSON(cmd.OutOrStdout())
	}

	_, recordErr := antigravityplugin.RecordRefReminder(statePath, target, func() (string, error) {
		return lookupPathRefs(ws, target, limit)
	})

	if recordErr != nil {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "tusk antigravity hook post-tool-use: %v\n", recordErr)
	}

	return writeEmptyHookJSON(cmd.OutOrStdout())
}

func newAntigravityHookPreInvocationCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pre-invocation",
		Short: "Handle Antigravity PreInvocation hook JSON on stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAntigravityPreInvocationHook(cmd)
		},
	}
}

func runAntigravityPreInvocationHook(cmd *cobra.Command) error {
	input, decodeErr := antigravityplugin.DecodeHookInput(cmd.InOrStdin())

	if decodeErr != nil {
		return writeEmptyHookJSON(cmd.OutOrStdout())
	}

	statePath := antigravityplugin.RefStatePath(input)
	pending, drainErr := antigravityplugin.DrainRefReminders(statePath)

	if drainErr != nil {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "tusk antigravity hook pre-invocation: %v\n", drainErr)

		return writeEmptyHookJSON(cmd.OutOrStdout())
	}

	return writeHookJSON(cmd.OutOrStdout(), antigravityplugin.PreInvocationOutput(pending))
}

func hookStartDir(cmd *cobra.Command, input antigravityplugin.HookInput) (string, error) {
	if _, setting := workspaceSetting(cmd); setting != "" {
		return startDir(cmd)
	}

	if strings.TrimSpace(input.Cwd) != "" {
		return input.Cwd, nil
	}

	if len(input.WorkspacePaths) > 0 && strings.TrimSpace(input.WorkspacePaths[0]) != "" {
		return input.WorkspacePaths[0], nil
	}

	return startDir(cmd)
}

func writeHookJSON(out io.Writer, payload antigravityplugin.InjectHookOutput) error {
	encoded, marshalErr := json.Marshal(payload)

	if marshalErr != nil {
		return writeEmptyHookJSON(out)
	}

	_, _ = out.Write(append(encoded, '\n'))

	return nil
}

func writeEmptyHookJSON(out io.Writer) error {
	_, _ = io.WriteString(out, "{}\n")

	return nil
}
