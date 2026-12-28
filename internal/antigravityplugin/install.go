package antigravityplugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrForeignPlugin reports an .agents/plugins/tusk folder that tusk did not
// write. Install refuses it unless forced; Uninstall always refuses it.
var ErrForeignPlugin = errors.New("antigravityplugin: .agents/plugins/tusk is not a tusk-installed plugin")

// ErrNotInstalled reports that the workspace has no Antigravity plugin folder
// to remove.
var ErrNotInstalled = errors.New("antigravityplugin: the tusk plugin is not installed in this workspace")

// InstallOptions configures Install.
type InstallOptions struct {
	// Root is the workspace root (the folder holding tusk.toml).
	Root string
	// Bin is the binary the plugin runs; empty means DefaultBin.
	Bin string
	// Version is the running binary's version, baked into the plugin so a
	// session can spot drift after an upgrade.
	Version string
	// Force replaces a plugin folder tusk did not write.
	Force bool
}

// Report lists what an Install or Uninstall changed (Notes) and what the user
// should look at (Warnings), one human-readable line each.
type Report struct {
	PluginDir string
	Notes     []string
	Warnings  []string
}

// StatusReport describes the Antigravity plugin installed in a workspace.
type StatusReport struct {
	PluginDir string
	Installed bool
	// Foreign is true when the folder exists but tusk did not write it.
	Foreign bool
	// Version is the installed plugin's tusk version, without the leading "v".
	Version string
	// Bin is the binary the installed plugin's MCP server runs.
	Bin string
	// HasHooks reports whether hooks.json is present at the plugin root.
	HasHooks bool
	// HasSkill reports whether skills/vault/SKILL.md is present.
	HasSkill bool
}

// PluginDir returns the Antigravity plugin folder for a workspace root.
func PluginDir(root string) string {
	return filepath.Join(root, ".agents", "plugins", PluginName)
}

// Install writes the Antigravity plugin into <root>/.agents/plugins/tusk/.
// Re-running it is safe: it rewrites the files it owns.
func Install(options InstallOptions) (*Report, error) {
	bin := options.Bin

	if bin == "" {
		bin = DefaultBin
	}

	dir := PluginDir(options.Root)
	report := &Report{PluginDir: dir}

	if replaceErr := preparePluginDir(dir, options.Force, report); replaceErr != nil {
		return nil, replaceErr
	}

	hookBin := hookBinaryPath(bin)

	for _, file := range pluginFiles {
		if writeErr := writePluginFile(dir, file, bin, hookBin, options.Version); writeErr != nil {
			return nil, writeErr
		}
	}

	report.Notes = append(report.Notes, fmt.Sprintf("wrote the plugin to %s (runs %s)", dir, bin))

	return report, nil
}

func preparePluginDir(dir string, force bool, report *Report) error {
	manifest, exists, readErr := readPluginManifest(dir)

	if !exists || (readErr == nil && manifest.Name == PluginName) {
		return nil
	}

	if !force {
		return ErrForeignPlugin
	}

	if removeErr := os.RemoveAll(dir); removeErr != nil {
		return fmt.Errorf("antigravityplugin: replace %s: %w", dir, removeErr)
	}

	report.Notes = append(report.Notes, fmt.Sprintf("replaced a plugin folder tusk did not write: %s", dir))

	return nil
}

func writePluginFile(dir string, file pluginFile, bin, hookBin, version string) error {
	body, assetErr := assets.ReadFile(file.asset)

	if assetErr != nil {
		return assetErr
	}

	target := filepath.Join(dir, filepath.FromSlash(file.path))

	if mkdirErr := os.MkdirAll(filepath.Dir(target), 0o755); mkdirErr != nil {
		return mkdirErr
	}

	rendered := renderAsset(body, bin, hookBin, version)

	if writeErr := os.WriteFile(target, []byte(rendered), 0o644); writeErr != nil {
		return fmt.Errorf("antigravityplugin: write %s: %w", target, writeErr)
	}

	return nil
}

// Uninstall removes the Antigravity plugin folder from root.
func Uninstall(root string) (*Report, error) {
	dir := PluginDir(root)
	manifest, exists, readErr := readPluginManifest(dir)

	if !exists {
		return nil, ErrNotInstalled
	}

	if readErr != nil || manifest.Name != PluginName {
		return nil, ErrForeignPlugin
	}

	if removeErr := os.RemoveAll(dir); removeErr != nil {
		return nil, fmt.Errorf("antigravityplugin: remove %s: %w", dir, removeErr)
	}

	return &Report{
		PluginDir: dir,
		Notes:     []string{fmt.Sprintf("removed %s", dir)},
	}, nil
}

// Status inspects root's Antigravity plugin folder.
func Status(root string) (*StatusReport, error) {
	dir := PluginDir(root)
	report := &StatusReport{PluginDir: dir}
	manifest, exists, readErr := readPluginManifest(dir)

	if !exists {
		return report, nil
	}

	report.Installed = true
	report.Foreign = readErr != nil || manifest.Name != PluginName
	report.Version = manifest.Version
	report.Bin = readMCPCommand(dir)
	report.HasHooks = fileExists(filepath.Join(dir, "hooks.json"))
	report.HasSkill = fileExists(filepath.Join(dir, "skills", "vault", "SKILL.md"))

	return report, nil
}

type pluginManifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type mcpConfigFile struct {
	MCPServers map[string]mcpServerConfig `json:"mcpServers"`
}

type mcpServerConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func readPluginManifest(dir string) (pluginManifest, bool, error) {
	var manifest pluginManifest

	if _, statErr := os.Stat(dir); errors.Is(statErr, os.ErrNotExist) {
		return manifest, false, nil
	}

	raw, readErr := os.ReadFile(filepath.Join(dir, "plugin.json"))

	if readErr != nil {
		return manifest, true, readErr
	}

	if decodeErr := json.Unmarshal(raw, &manifest); decodeErr != nil {
		return manifest, true, decodeErr
	}

	return manifest, true, nil
}

func readMCPCommand(dir string) string {
	raw, readErr := os.ReadFile(filepath.Join(dir, "mcp_config.json"))

	if readErr != nil {
		return ""
	}

	var cfg mcpConfigFile

	if decodeErr := json.Unmarshal(raw, &cfg); decodeErr != nil {
		return ""
	}

	return cfg.MCPServers[PluginName].Command
}

func fileExists(path string) bool {
	info, statErr := os.Stat(path)

	return statErr == nil && !info.IsDir()
}
