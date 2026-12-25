package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanamz/tusk/internal/antigravityplugin"
)

func runCLIWithStdin(test *testing.T, workdir, stdin string, args ...string) (string, string, error) {
	test.Helper()

	rootCmd := newRootCmd()
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	rootCmd.SetIn(strings.NewReader(stdin))
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	fullArgs := append([]string{"--workspace", workdir}, args...)
	rootCmd.SetArgs(fullArgs)

	execErr := rootCmd.Execute()

	return stdout.String(), stderr.String(), execErr
}

func TestAntigravityInstall_StatusUninstall(test *testing.T) {
	root := setupClaudeWorkspace(test)
	chdir(test, root)

	out, installErr := runCLI("antigravity", "install", "--bin", "tusk")

	if installErr != nil {
		test.Fatalf("install: %v\n%s", installErr, out)
	}

	for _, want := range []string{"Installed the tusk plugin for Antigravity", "wrote the plugin to", ".agents/plugins/tusk"} {
		if !strings.Contains(out, want) {
			test.Errorf("install output missing %q:\n%s", want, out)
		}
	}

	dir := antigravityplugin.PluginDir(root)

	for _, relPath := range []string{"plugin.json", "mcp_config.json", "hooks.json", "skills/vault/SKILL.md"} {
		if _, statErr := os.Stat(filepath.Join(dir, filepath.FromSlash(relPath))); statErr != nil {
			test.Errorf("missing installed file %s: %v", relPath, statErr)
		}
	}

	statusOut, statusErr := runCLI("antigravity", "status")

	if statusErr != nil {
		test.Fatalf("status: %v", statusErr)
	}

	for _, want := range []string{"(matches this binary)", "hooks:      installed", "skill:      installed"} {
		if !strings.Contains(statusOut, want) {
			test.Errorf("status output missing %q:\n%s", want, statusOut)
		}
	}

	// Alias `agy` should work too.
	aliasOut, aliasErr := runCLI("agy", "status")

	if aliasErr != nil || !strings.Contains(aliasOut, "(matches this binary)") {
		test.Errorf("agy status = %q (%v)", aliasOut, aliasErr)
	}

	uninstallOut, uninstallErr := runCLI("antigravity", "uninstall")

	if uninstallErr != nil {
		test.Fatalf("uninstall: %v\n%s", uninstallErr, uninstallOut)
	}

	statusOut, _ = runCLI("antigravity", "status")

	if !strings.Contains(statusOut, "not installed") {
		test.Errorf("status after uninstall:\n%s", statusOut)
	}
}

func TestAntigravityInstall_RefusesForeignPlugin(test *testing.T) {
	root := setupTempWorkspace(test)
	manifestPath := filepath.Join(antigravityplugin.PluginDir(root), "plugin.json")

	if mkdirErr := os.MkdirAll(filepath.Dir(manifestPath), 0o755); mkdirErr != nil {
		test.Fatal(mkdirErr)
	}

	if writeErr := os.WriteFile(manifestPath, []byte(`{"name": "mine"}`), 0o644); writeErr != nil {
		test.Fatal(writeErr)
	}

	chdir(test, root)

	_, installErr := runCLI("antigravity", "install")

	if installErr == nil || !strings.Contains(installErr.Error(), "--force") {
		test.Errorf("install over foreign plugin = %v, want --force hint", installErr)
	}
}

func TestAntigravityContext_AndRefs(test *testing.T) {
	root := setupPathRefsWorkspace(test)

	ctxOut, ctxErr, ctxOK := runCLISplit(root, "antigravity", "context")

	if !ctxOK {
		test.Fatalf("antigravity context: %s", ctxErr)
	}

	if !strings.Contains(ctxOut.String(), `This project is a tusk vault ("test")`) {
		test.Errorf("antigravity context missing orientation:\n%s", ctxOut.String())
	}

	refsOut, refsErr, refsOK := runCLISplit(root, "antigravity", "refs", filepath.Join(root, "server/ledger/core/service.go"))

	if !refsOK {
		test.Fatalf("antigravity refs: %s", refsErr)
	}

	want := `tusk: 2 pages name server/ledger/core/service.go. Check whether this edit changes what they say.
- technical/ledger "Ledger module": lines 10-11 (Core service)
- technical/arch "Architecture": line 8 (Modules), via server/ledger/
`

	if got := refsOut.String(); got != want {
		test.Errorf("antigravity refs =\n%s\nwant\n%s", got, want)
	}
}

func TestAntigravityHook_SessionStart(test *testing.T) {
	root := setupClaudeWorkspace(test)

	payload, _ := json.Marshal(antigravityplugin.HookInput{
		ConversationID: "conv-start",
		Cwd:            root,
		HookEventName:  "SessionStart",
	})

	// Run from plugin dir without --workspace so we verify Cwd from stdin works.
	pluginDir := antigravityplugin.PluginDir(root)

	if mkdirErr := os.MkdirAll(pluginDir, 0o755); mkdirErr != nil {
		test.Fatal(mkdirErr)
	}

	chdir(test, pluginDir)

	rootCmd := newRootCmd()
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	rootCmd.SetIn(strings.NewReader(string(payload)))
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)
	rootCmd.SetArgs([]string{"antigravity", "hook", "session-start", "--plugin-version", "v0.0.0-old"})

	if execErr := rootCmd.Execute(); execErr != nil {
		test.Fatalf("session-start: %v", execErr)
	}

	if !strings.Contains(stderr.String(), "run tusk antigravity install") {
		test.Errorf("stderr = %q, want drift warning", stderr.String())
	}

	var response antigravityplugin.InjectHookOutput

	if decodeErr := json.Unmarshal(stdout.Bytes(), &response); decodeErr != nil {
		test.Fatalf("decode stdout %q: %v", stdout.String(), decodeErr)
	}

	if len(response.InjectSteps) != 2 {
		test.Fatalf("len(InjectSteps) = %d, want 2 (drift warning + orientation): %s", len(response.InjectSteps), stdout.String())
	}

	if response.InjectSteps[0].SystemMessage == nil || !strings.Contains(response.InjectSteps[0].SystemMessage.Metadata["user_markdown"], "run `tusk antigravity install`") {
		test.Errorf("step 0 = %+v, want user_markdown drift warning", response.InjectSteps[0])
	}

	if response.InjectSteps[1].SystemMessage == nil || !strings.Contains(response.InjectSteps[1].SystemMessage.SystemMessage, `This project is a tusk vault ("test")`) {
		test.Errorf("step 1 = %+v, want vault orientation", response.InjectSteps[1])
	}
}

func TestAntigravityHook_PostToolUseThenPreInvocation(test *testing.T) {
	root := setupPathRefsWorkspace(test)
	artifactDir := test.TempDir()
	editedPath := filepath.Join(root, "server/ledger/core/service.go")

	// Failed tool call must be ignored.
	failedPayload, _ := json.Marshal(antigravityplugin.HookInput{
		ConversationID:        "conv-edit",
		ArtifactDirectoryPath: artifactDir,
		Cwd:                   root,
		HookEventName:         "PostToolUse",
		Error:                 "edit failed",
		ToolCall: &antigravityplugin.HookToolCall{
			Name: "edit_file",
			Args: map[string]any{"Path": editedPath},
		},
	})

	out, _, failedErr := runCLIWithStdin(test, root, string(failedPayload), "antigravity", "hook", "post-tool-use")

	if failedErr != nil || strings.TrimSpace(out) != "{}" {
		test.Fatalf("failed tool post-tool-use = %q, %v", out, failedErr)
	}

	preOut, _, preErr := runCLIWithStdin(test, root, string(failedPayload), "antigravity", "hook", "pre-invocation")

	if preErr != nil || strings.TrimSpace(preOut) != "{}" {
		test.Fatalf("pre-invocation after failed edit = %q, %v", preOut, preErr)
	}

	// Successful edit queues a reminder; PostToolUse itself prints {}.
	editPayload, _ := json.Marshal(antigravityplugin.HookInput{
		ConversationID:        "conv-edit",
		ArtifactDirectoryPath: artifactDir,
		Cwd:                   root,
		HookEventName:         "PostToolUse",
		ToolCall: &antigravityplugin.HookToolCall{
			Name: "edit_file",
			Args: map[string]any{"Path": editedPath},
		},
	})

	postOut, _, postErr := runCLIWithStdin(test, root, string(editPayload), "antigravity", "hook", "post-tool-use")

	if postErr != nil || strings.TrimSpace(postOut) != "{}" {
		test.Fatalf("post-tool-use = %q, %v", postOut, postErr)
	}

	// PreInvocation drains and emits the path-ref reminder as a systemMessage.
	prePayload, _ := json.Marshal(antigravityplugin.HookInput{
		ConversationID:        "conv-edit",
		ArtifactDirectoryPath: artifactDir,
		Cwd:                   root,
		HookEventName:         "PreInvocation",
		InvocationNum:         1,
	})

	drainOut, _, drainErr := runCLIWithStdin(test, root, string(prePayload), "antigravity", "hook", "pre-invocation")

	if drainErr != nil {
		test.Fatalf("pre-invocation: %v", drainErr)
	}

	var response antigravityplugin.InjectHookOutput

	if decodeErr := json.Unmarshal([]byte(drainOut), &response); decodeErr != nil {
		test.Fatalf("decode pre-invocation %q: %v", drainOut, decodeErr)
	}

	if len(response.InjectSteps) != 1 || response.InjectSteps[0].SystemMessage == nil {
		test.Fatalf("unexpected pre-invocation response: %s", drainOut)
	}

	msg := response.InjectSteps[0].SystemMessage.SystemMessage

	if !strings.Contains(msg, "2 pages name server/ledger/core/service.go") || !strings.Contains(msg, "technical/ledger") {
		test.Errorf("unexpected reminder text:\n%s", msg)
	}

	// Editing the same file again in the same conversation does not re-remind.
	_, _, postAgainErr := runCLIWithStdin(test, root, string(editPayload), "antigravity", "hook", "post-tool-use")

	if postAgainErr != nil {
		test.Fatalf("second post-tool-use: %v", postAgainErr)
	}

	drainAgainOut, _, drainAgainErr := runCLIWithStdin(test, root, string(prePayload), "antigravity", "hook", "pre-invocation")

	if drainAgainErr != nil || strings.TrimSpace(drainAgainOut) != "{}" {
		test.Errorf("pre-invocation after duplicate edit = %q (%v), want {}", drainAgainOut, drainAgainErr)
	}
}

func TestInit_AntigravityFlagInstallsPlugin(test *testing.T) {
	root := test.TempDir()
	chdir(test, root)

	out, initErr := runCLI("init", "--name", "brain", "--antigravity")

	if initErr != nil {
		test.Fatalf("init --antigravity: %v\n%s", initErr, out)
	}

	if !strings.Contains(out, "Initialized Tusk workspace") || !strings.Contains(out, "Installed the tusk plugin for Antigravity") {
		test.Errorf("init --antigravity output:\n%s", out)
	}

	if _, statErr := os.Stat(filepath.Join(antigravityplugin.PluginDir(root), "plugin.json")); statErr != nil {
		test.Errorf("plugin not written: %v", statErr)
	}
}
