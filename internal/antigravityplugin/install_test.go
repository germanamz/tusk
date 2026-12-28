package antigravityplugin

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(test *testing.T, path, body string) {
	test.Helper()

	if mkdirErr := os.MkdirAll(filepath.Dir(path), 0o755); mkdirErr != nil {
		test.Fatal(mkdirErr)
	}

	if writeErr := os.WriteFile(path, []byte(body), 0o644); writeErr != nil {
		test.Fatal(writeErr)
	}
}

func readFile(test *testing.T, path string) string {
	test.Helper()

	body, readErr := os.ReadFile(path)

	if readErr != nil {
		test.Fatal(readErr)
	}

	return string(body)
}

func installPlugin(test *testing.T, options InstallOptions) *Report {
	test.Helper()

	report, installErr := Install(options)

	if installErr != nil {
		test.Fatalf("Install: %v", installErr)
	}

	return report
}

func TestInstall_WritesPluginWithSubstitutions(test *testing.T) {
	root := test.TempDir()
	bin := `/opt/my "tusk"/bin/tusk`

	installPlugin(test, InstallOptions{Root: root, Bin: bin, Version: "v2.11.0"})

	dir := PluginDir(root)

	if dir != filepath.Join(root, ".agents", "plugins", PluginName) {
		test.Fatalf("PluginDir = %q", dir)
	}

	var manifest pluginManifest

	if decodeErr := json.Unmarshal([]byte(readFile(test, filepath.Join(dir, "plugin.json"))), &manifest); decodeErr != nil {
		test.Fatalf("plugin.json is not valid JSON: %v", decodeErr)
	}

	if manifest.Name != PluginName || manifest.Version != "2.11.0" {
		test.Errorf("manifest name/version = %q/%q", manifest.Name, manifest.Version)
	}

	var mcpCfg mcpConfigFile

	if decodeErr := json.Unmarshal([]byte(readFile(test, filepath.Join(dir, "mcp_config.json"))), &mcpCfg); decodeErr != nil {
		test.Fatalf("mcp_config.json is not valid JSON: %v", decodeErr)
	}

	server := mcpCfg.MCPServers[PluginName]

	if server.Command != bin || strings.Join(server.Args, " ") != "mcp" {
		test.Errorf("mcp server = %+v", server)
	}

	hooksRaw := readFile(test, filepath.Join(dir, "hooks.json"))

	if strings.Contains(hooksRaw, "__TUSK_") {
		test.Errorf("hooks.json kept a placeholder:\n%s", hooksRaw)
	}

	var hooksDoc map[string]struct {
		SessionStart []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
			Timeout int    `json:"timeout"`
		} `json:"SessionStart"`
		PostToolUse []struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
				Timeout int    `json:"timeout"`
			} `json:"hooks"`
		} `json:"PostToolUse"`
		PreInvocation []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
			Timeout int    `json:"timeout"`
		} `json:"PreInvocation"`
	}

	if decodeErr := json.Unmarshal([]byte(hooksRaw), &hooksDoc); decodeErr != nil {
		test.Fatalf("hooks.json is not valid JSON: %v", decodeErr)
	}

	entry, found := hooksDoc[PluginName]

	if !found {
		test.Fatalf("hooks.json missing %q key", PluginName)
	}

	if len(entry.SessionStart) != 1 || !strings.Contains(entry.SessionStart[0].Command, `'/opt/my "tusk"/bin/tusk'`) || !strings.Contains(entry.SessionStart[0].Command, "--plugin-version v2.11.0") {
		test.Errorf("SessionStart = %+v", entry.SessionStart)
	}

	if len(entry.PostToolUse) != 1 || !strings.Contains(entry.PostToolUse[0].Matcher, "edit_file") || len(entry.PostToolUse[0].Hooks) != 1 {
		test.Errorf("PostToolUse = %+v", entry.PostToolUse)
	}

	if len(entry.PreInvocation) != 1 || !strings.Contains(entry.PreInvocation[0].Command, "hook pre-invocation") {
		test.Errorf("PreInvocation = %+v", entry.PreInvocation)
	}

	skill := readFile(test, filepath.Join(dir, "skills", "vault", "SKILL.md"))

	for _, want := range []string{"name: vault", "tusk_query", "MCP server instructions", "lazy-load MCP tools"} {
		if !strings.Contains(skill, want) {
			test.Errorf("SKILL.md missing %q:\n%s", want, skill)
		}
	}

	if strings.Contains(skill, "tool description") {
		test.Errorf("SKILL.md should reference MCP server instructions, not tool description:\n%s", skill)
	}
}

func TestInstall_RelativeBinResolvesFromPluginDirForHooks(test *testing.T) {
	root := test.TempDir()

	installPlugin(test, InstallOptions{Root: root, Bin: "./bin/tusk", Version: "v2.11.0"})

	dir := PluginDir(root)

	var mcpCfg mcpConfigFile

	if decodeErr := json.Unmarshal([]byte(readFile(test, filepath.Join(dir, "mcp_config.json"))), &mcpCfg); decodeErr != nil {
		test.Fatalf("mcp_config.json: %v", decodeErr)
	}

	if mcpCfg.MCPServers[PluginName].Command != "./bin/tusk" {
		test.Errorf("mcp_config command = %q, want ./bin/tusk", mcpCfg.MCPServers[PluginName].Command)
	}

	hooksRaw := readFile(test, filepath.Join(dir, "hooks.json"))

	if !strings.Contains(hooksRaw, "../../../bin/tusk antigravity hook session-start") {
		test.Errorf("hooks.json should resolve relative --bin from .agents/plugins/tusk:\n%s", hooksRaw)
	}
}

func TestInstall_DefaultBinAndRerunIsSafe(test *testing.T) {
	root := test.TempDir()

	installPlugin(test, InstallOptions{Root: root, Version: "v1.0.0"})
	installPlugin(test, InstallOptions{Root: root, Version: "v1.1.0"})

	status, statusErr := Status(root)

	if statusErr != nil {
		test.Fatal(statusErr)
	}

	if !status.Installed || status.Foreign || status.Version != "1.1.0" || status.Bin != DefaultBin || !status.HasHooks || !status.HasSkill {
		test.Errorf("status after rerun = %+v", status)
	}
}

func TestInstall_RefusesForeignPluginUnlessForced(test *testing.T) {
	root := test.TempDir()
	dir := PluginDir(root)
	writeFile(test, filepath.Join(dir, "plugin.json"), `{"name": "someone-else"}`)
	writeFile(test, filepath.Join(dir, "keep.txt"), "mine")

	if _, installErr := Install(InstallOptions{Root: root, Version: "v1.0.0"}); !errors.Is(installErr, ErrForeignPlugin) {
		test.Fatalf("Install error = %v, want ErrForeignPlugin", installErr)
	}

	if readFile(test, filepath.Join(dir, "keep.txt")) != "mine" {
		test.Fatalf("refused install touched the foreign folder")
	}

	installPlugin(test, InstallOptions{Root: root, Version: "v1.0.0", Force: true})

	if _, statErr := os.Stat(filepath.Join(dir, "keep.txt")); !errors.Is(statErr, os.ErrNotExist) {
		test.Errorf("forced install kept the foreign folder's files")
	}
}

func TestUninstall_RemovesPluginAndRefusesMissingOrForeign(test *testing.T) {
	root := test.TempDir()

	if _, uninstallErr := Uninstall(root); !errors.Is(uninstallErr, ErrNotInstalled) {
		test.Errorf("Uninstall on empty root = %v, want ErrNotInstalled", uninstallErr)
	}

	installPlugin(test, InstallOptions{Root: root, Version: "v1.0.0"})

	if _, uninstallErr := Uninstall(root); uninstallErr != nil {
		test.Fatalf("Uninstall: %v", uninstallErr)
	}

	if _, statErr := os.Stat(PluginDir(root)); !errors.Is(statErr, os.ErrNotExist) {
		test.Errorf("plugin folder survived uninstall")
	}

	writeFile(test, filepath.Join(PluginDir(root), "plugin.json"), `{"name": "other"}`)

	if _, uninstallErr := Uninstall(root); !errors.Is(uninstallErr, ErrForeignPlugin) {
		test.Errorf("Uninstall on foreign plugin = %v, want ErrForeignPlugin", uninstallErr)
	}
}
