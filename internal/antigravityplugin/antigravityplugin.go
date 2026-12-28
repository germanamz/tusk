// Package antigravityplugin installs, inspects and removes the Antigravity
// plugin tusk ships for a workspace, and handles its lifecycle hook payloads.
//
// The plugin lives at <workspace>/.agents/plugins/tusk/, where Antigravity
// discovers it automatically. It bundles the tusk MCP server (`mcp_config.json`),
// the vault skill (`skills/vault/SKILL.md`), and lifecycle hooks (`hooks.json`)
// for session-start vault orientation/context and post-edit path-ref reminders.
package antigravityplugin

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"
)

// PluginName is the plugin's manifest name and directory name under
// .agents/plugins/.
const PluginName = "tusk"

// DefaultBin is the binary the plugin runs when the installer is not told
// otherwise: whatever `tusk` resolves to on PATH.
const DefaultBin = "tusk"

//go:embed assets/plugin.json assets/mcp_config.json assets/hooks.json assets/vault_skill.md
var assets embed.FS

// pluginFile maps one embedded asset to its path inside the plugin folder.
type pluginFile struct {
	asset string
	path  string
}

var pluginFiles = []pluginFile{
	{asset: "assets/plugin.json", path: "plugin.json"},
	{asset: "assets/mcp_config.json", path: "mcp_config.json"},
	{asset: "assets/hooks.json", path: "hooks.json"},
	{asset: "assets/vault_skill.md", path: "skills/vault/SKILL.md"},
}

// renderAsset fills an asset's placeholders with JSON string literals.
// hookBin is the binary path as seen from the plugin directory (where
// Antigravity executes hooks.json commands).
func renderAsset(body []byte, bin, hookBin, version string) string {
	quotedBin := shellQuote(hookBin)
	sessionCmd := quotedBin + " antigravity hook session-start --plugin-version " + shellQuote(version)
	postToolCmd := quotedBin + " antigravity hook post-tool-use"
	preInvCmd := quotedBin + " antigravity hook pre-invocation"

	replacer := strings.NewReplacer(
		"__TUSK_BIN__", jsonString(bin),
		"__TUSK_PLUGIN_VERSION__", jsonString(pluginVersion(version)),
		"__TUSK_SESSION_START_CMD__", jsonString(sessionCmd),
		"__TUSK_POST_TOOL_USE_CMD__", jsonString(postToolCmd),
		"__TUSK_PRE_INVOCATION_CMD__", jsonString(preInvCmd),
	)

	return replacer.Replace(string(body))
}

// hookBinaryPath returns bin as resolved from the plugin directory
// (<root>/.agents/plugins/tusk). Bare names (resolved on PATH) and absolute
// paths stay unchanged; workspace-relative paths containing a path separator
// are rebased onto the plugin directory so hooks run from that cwd find them.
func hookBinaryPath(bin string) string {
	if filepath.IsAbs(bin) || !strings.ContainsAny(bin, `/\`) {
		return bin
	}

	cleaned := filepath.Clean(bin)

	return filepath.ToSlash(filepath.Join("..", "..", "..", cleaned))
}

// pluginVersion strips a leading "v" to match plugin manifest version strings.
func pluginVersion(version string) string {
	return strings.TrimPrefix(version, "v")
}

func jsonString(value string) string {
	encoded, _ := json.Marshal(value)

	return string(encoded)
}

// shellQuote wraps value in POSIX single quotes only when it contains
// characters outside the unquoted safe set, keeping simple commands readable.
func shellQuote(value string) string {
	if value == "" {
		return "''"
	}

	if isShellSafe(value) {
		return value
	}

	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func isShellSafe(value string) bool {
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			continue
		}

		switch char {
		case '-', '_', '.', '/', '+', ':', '@':
			continue
		default:
			return false
		}
	}

	return true
}
