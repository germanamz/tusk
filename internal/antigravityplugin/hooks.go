package antigravityplugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gofrs/flock"
)

// HookInput is the camelCase protojson payload Antigravity pipes to hook
// commands on stdin across SessionStart, PostToolUse and PreInvocation events.
type HookInput struct {
	ConversationID        string        `json:"conversationId"`
	WorkspacePaths        []string      `json:"workspacePaths"`
	TranscriptPath        string        `json:"transcriptPath"`
	ArtifactDirectoryPath string        `json:"artifactDirectoryPath"`
	ModelName             string        `json:"modelName"`
	LastUserInput         string        `json:"lastUserInput"`
	HookEventName         string        `json:"hookEventName"`
	Cwd                   string        `json:"cwd"`
	InvocationNum         int           `json:"invocationNum"`
	InitialNumSteps       int           `json:"initialNumSteps"`
	StepIdx               int           `json:"stepIdx"`
	Error                 string        `json:"error"`
	ToolCall              *HookToolCall `json:"toolCall"`
}

// HookToolCall carries the tool name and arguments in PostToolUse payloads.
type HookToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// InjectHookOutput is the strict protojson response for SessionStart and
// PreInvocation hooks. An empty struct marshals to "{}".
type InjectHookOutput struct {
	InjectSteps []InjectStep `json:"injectSteps,omitempty"`
}

// InjectStep is one entry in InjectHookOutput.InjectSteps.
type InjectStep struct {
	SystemMessage *SystemMessageStep `json:"systemMessage,omitempty"`
}

// SystemMessageStep injects a system message for the model and/or inline
// user-visible markdown via Metadata["user_markdown"].
type SystemMessageStep struct {
	SystemMessage string            `json:"systemMessage"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// DecodeHookInput decodes an Antigravity hook stdin payload. Empty input
// returns a zero HookInput and a nil error so hooks fail open when invoked
// without stdin.
func DecodeHookInput(reader io.Reader) (HookInput, error) {
	var input HookInput

	raw, readErr := io.ReadAll(reader)

	if readErr != nil {
		return input, fmt.Errorf("read hook stdin: %w", readErr)
	}

	if strings.TrimSpace(string(raw)) == "" {
		return input, nil
	}

	if decodeErr := json.Unmarshal(raw, &input); decodeErr != nil {
		return input, fmt.Errorf("decode hook stdin: %w", decodeErr)
	}

	return input, nil
}

// ExtractEditedPath returns the edited file path from a PostToolUse toolCall's
// args, supporting Antigravity CLI, IDE and App file-editing tool schemas.
func ExtractEditedPath(input HookInput) string {
	if input.ToolCall == nil || len(input.ToolCall.Args) == 0 {
		return ""
	}

	keys := []string{"Path", "TargetFile", "path", "target_file", "file_path", "notebook_path"}

	for _, key := range keys {
		raw, found := input.ToolCall.Args[key]

		if !found {
			continue
		}

		if text, ok := raw.(string); ok && strings.TrimSpace(text) != "" {
			return text
		}
	}

	return ""
}

// SessionStartOutput builds the strict protojson SessionStart hook response.
// A non-empty driftWarning is rendered to the user via metadata.user_markdown
// without sending it to the model; contextText is injected as a systemMessage.
func SessionStartOutput(contextText, driftWarning string) InjectHookOutput {
	var steps []InjectStep

	if strings.TrimSpace(driftWarning) != "" {
		steps = append(steps, InjectStep{
			SystemMessage: &SystemMessageStep{
				SystemMessage: "",
				Metadata:      map[string]string{"user_markdown": driftWarning},
			},
		})
	}

	if strings.TrimSpace(contextText) != "" {
		steps = append(steps, InjectStep{
			SystemMessage: &SystemMessageStep{
				SystemMessage: contextText,
			},
		})
	}

	return InjectHookOutput{InjectSteps: steps}
}

// PreInvocationOutput builds the strict protojson PreInvocation response for
// pending path-ref reminders. Returns an empty output when reminders is empty.
func PreInvocationOutput(reminders []string) InjectHookOutput {
	if len(reminders) == 0 {
		return InjectHookOutput{}
	}

	joined := strings.TrimSpace(strings.Join(reminders, "\n"))

	if joined == "" {
		return InjectHookOutput{}
	}

	return InjectHookOutput{
		InjectSteps: []InjectStep{
			{SystemMessage: &SystemMessageStep{SystemMessage: joined}},
		},
	}
}

// refState persists per-conversation reminded paths and queued reminders
// between PostToolUse and the next PreInvocation hook call.
type refState struct {
	Reminded []string `json:"reminded,omitempty"`
	Pending  []string `json:"pending,omitempty"`
}

const refStateFilename = ".tusk-antigravity-refs.json"

// RefStatePath returns the per-conversation scratch state file path for input.
// Prefers <artifactDirectoryPath>/scratch/.tusk-antigravity-refs.json as
// recommended by Antigravity hooks; falls back to os.TempDir keyed by
// conversationId, or "" when neither is present.
func RefStatePath(input HookInput) string {
	if strings.TrimSpace(input.ArtifactDirectoryPath) != "" {
		return filepath.Join(input.ArtifactDirectoryPath, "scratch", refStateFilename)
	}

	if id := sanitizeID(input.ConversationID); id != "" {
		return filepath.Join(os.TempDir(), "tusk-antigravity-refs-"+id+".json")
	}

	return ""
}

// RecordRefReminder checks whether target was already reminded in statePath;
// if not, it invokes compute to build the reminder text. When compute returns
// non-empty text, target is added to Reminded and the reminder is queued in
// Pending for the next PreInvocation call. Reports whether a reminder was queued.
func RecordRefReminder(statePath, target string, compute func() (string, error)) (bool, error) {
	if statePath == "" || target == "" {
		return false, nil
	}

	if mkdirErr := os.MkdirAll(filepath.Dir(statePath), 0o755); mkdirErr != nil {
		return false, mkdirErr
	}

	fileLock := flock.New(statePath + ".lock")

	if lockErr := fileLock.Lock(); lockErr != nil {
		return false, lockErr
	}

	defer func() {
		// Unlock error on a scratch lockfile cannot be acted on after state write.
		_ = fileLock.Unlock()
	}()

	state, readErr := readRefState(statePath)

	if readErr != nil {
		return false, readErr
	}

	if slices.Contains(state.Reminded, target) {
		return false, nil
	}

	reminder, computeErr := compute()

	if computeErr != nil {
		return false, computeErr
	}

	if strings.TrimSpace(reminder) == "" {
		return false, nil
	}

	state.Reminded = append(state.Reminded, target)
	state.Pending = append(state.Pending, reminder)

	if writeErr := writeRefStateAtomic(statePath, state); writeErr != nil {
		return false, writeErr
	}

	return true, nil
}

// DrainRefReminders returns and clears all pending reminders in statePath
// while keeping the Reminded set intact. Fast-paths when statePath does not
// exist so PreInvocation incurs no lock or write on turns without edits.
func DrainRefReminders(statePath string) ([]string, error) {
	if statePath == "" {
		return nil, nil
	}

	if _, statErr := os.Stat(statePath); errors.Is(statErr, os.ErrNotExist) {
		return nil, nil
	}

	fileLock := flock.New(statePath + ".lock")

	if lockErr := fileLock.Lock(); lockErr != nil {
		return nil, lockErr
	}

	defer func() {
		// Unlock error on a scratch lockfile cannot be acted on after state drain.
		_ = fileLock.Unlock()
	}()

	state, readErr := readRefState(statePath)

	if readErr != nil {
		return nil, readErr
	}

	if len(state.Pending) == 0 {
		return nil, nil
	}

	pending := state.Pending
	state.Pending = nil

	if writeErr := writeRefStateAtomic(statePath, state); writeErr != nil {
		return nil, writeErr
	}

	return pending, nil
}

func readRefState(path string) (refState, error) {
	var state refState

	raw, readErr := os.ReadFile(path)

	if errors.Is(readErr, os.ErrNotExist) {
		return state, nil
	}

	if readErr != nil {
		return state, readErr
	}

	if strings.TrimSpace(string(raw)) == "" {
		return state, nil
	}

	if decodeErr := json.Unmarshal(raw, &state); decodeErr != nil {
		// Corrupt scratch state resets cleanly rather than blocking hooks.
		return refState{}, nil
	}

	return state, nil
}

func writeRefStateAtomic(path string, state refState) error {
	encoded, marshalErr := json.Marshal(state)

	if marshalErr != nil {
		return marshalErr
	}

	tmp, createErr := os.CreateTemp(filepath.Dir(path), ".tusk-antigravity-refs-*.tmp")

	if createErr != nil {
		return createErr
	}

	tmpName := tmp.Name()

	if _, writeErr := tmp.Write(encoded); writeErr != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)

		return writeErr
	}

	if closeErr := tmp.Close(); closeErr != nil {
		_ = os.Remove(tmpName)

		return closeErr
	}

	return os.Rename(tmpName, path)
}

func sanitizeID(raw string) string {
	var builder strings.Builder

	for _, char := range raw {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' {
			builder.WriteRune(char)
		}
	}

	return builder.String()
}
