package antigravityplugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestDecodeHookInput_AndExtractEditedPath(test *testing.T) {
	cases := []struct {
		name     string
		payload  string
		wantPath string
	}{
		{
			name:     "edit_file Path",
			payload:  `{"conversationId":"conv-1","cwd":"/repo","toolCall":{"name":"edit_file","args":{"Path":"/repo/a.go"}}}`,
			wantPath: "/repo/a.go",
		},
		{
			name:     "replace_file_content TargetFile",
			payload:  `{"conversationId":"conv-1","cwd":"/repo","toolCall":{"name":"replace_file_content","args":{"TargetFile":"/repo/b.go"}}}`,
			wantPath: "/repo/b.go",
		},
		{
			name:     "lowercase file_path fallback",
			payload:  `{"conversationId":"conv-1","toolCall":{"name":"edit","args":{"file_path":"c.go"}}}`,
			wantPath: "c.go",
		},
		{
			name:     "no tool call",
			payload:  `{"conversationId":"conv-1"}`,
			wantPath: "",
		},
		{
			name:     "empty stdin",
			payload:  "",
			wantPath: "",
		},
	}

	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			input, decodeErr := DecodeHookInput(strings.NewReader(testCase.payload))

			if decodeErr != nil {
				test.Fatalf("DecodeHookInput: %v", decodeErr)
			}

			if got := ExtractEditedPath(input); got != testCase.wantPath {
				test.Errorf("ExtractEditedPath = %q, want %q", got, testCase.wantPath)
			}
		})
	}
}

func TestSessionStartOutput_StrictProtoJSON(test *testing.T) {
	out := SessionStartOutput("Vault orientation", "tusk plugin is v1.0.0, binary is v2.0.0; run tusk antigravity install")

	raw, marshalErr := json.Marshal(out)

	if marshalErr != nil {
		test.Fatalf("marshal: %v", marshalErr)
	}

	text := string(raw)

	if !strings.Contains(text, `"injectSteps"`) || !strings.Contains(text, `"user_markdown"`) || !strings.Contains(text, `"Vault orientation"`) {
		test.Errorf("unexpected SessionStartOutput JSON: %s", text)
	}

	emptyRaw, emptyErr := json.Marshal(SessionStartOutput("", ""))

	if emptyErr != nil {
		test.Fatalf("marshal empty: %v", emptyErr)
	}

	if string(emptyRaw) != "{}" {
		test.Errorf("empty SessionStartOutput = %s, want {}", emptyRaw)
	}
}

func TestRefState_RecordDedupsAndDrainClearsPendingOnly(test *testing.T) {
	artifactDir := test.TempDir()
	input := HookInput{
		ConversationID:        "conv-123",
		ArtifactDirectoryPath: artifactDir,
	}

	statePath := RefStatePath(input)

	if !strings.HasPrefix(statePath, filepath.Join(artifactDir, "scratch")) {
		test.Fatalf("RefStatePath = %q, want under artifactDir/scratch", statePath)
	}

	// Fast path: drain before any file exists returns empty without creating files.
	drained, drainErr := DrainRefReminders(statePath)

	if drainErr != nil || len(drained) != 0 {
		test.Fatalf("initial drain = %v, %v", drained, drainErr)
	}

	if _, statErr := os.Stat(statePath); !os.IsNotExist(statErr) {
		test.Fatalf("drain created state file when none existed")
	}

	// First edit computes and queues a reminder.
	calls := 0
	added, recordErr := RecordRefReminder(statePath, "internal/mcp/server.go", func() (string, error) {
		calls++

		return "tusk: 1 page names internal/mcp/server.go\n", nil
	})

	if recordErr != nil || !added || calls != 1 {
		test.Fatalf("first RecordRefReminder = added:%v err:%v calls:%d", added, recordErr, calls)
	}

	// Second edit to same path skips lookup and does not queue again.
	addedAgain, recordAgainErr := RecordRefReminder(statePath, "internal/mcp/server.go", func() (string, error) {
		calls++

		return "should not be called", nil
	})

	if recordAgainErr != nil || addedAgain || calls != 1 {
		test.Fatalf("duplicate RecordRefReminder = added:%v err:%v calls:%d", addedAgain, recordAgainErr, calls)
	}

	// Second distinct path queues a second reminder.
	addedSecond, secondErr := RecordRefReminder(statePath, "cmd/tusk/root.go", func() (string, error) {
		calls++

		return "tusk: 1 page names cmd/tusk/root.go\n", nil
	})

	if secondErr != nil || !addedSecond || calls != 2 {
		test.Fatalf("second path RecordRefReminder = added:%v err:%v calls:%d", addedSecond, secondErr, calls)
	}

	// Drain returns both reminders in order and clears pending.
	pending, pendingErr := DrainRefReminders(statePath)

	if pendingErr != nil {
		test.Fatalf("DrainRefReminders: %v", pendingErr)
	}

	if len(pending) != 2 || !strings.Contains(pending[0], "internal/mcp/server.go") || !strings.Contains(pending[1], "cmd/tusk/root.go") {
		test.Fatalf("pending = %#v", pending)
	}

	// Second drain returns nothing.
	pendingAgain, pendingAgainErr := DrainRefReminders(statePath)

	if pendingAgainErr != nil || len(pendingAgain) != 0 {
		test.Fatalf("second drain = %#v, %v", pendingAgain, pendingAgainErr)
	}

	// Already-reminded path still stays suppressed after drain.
	addedPostDrain, postDrainErr := RecordRefReminder(statePath, "internal/mcp/server.go", func() (string, error) {
		calls++

		return "duplicate", nil
	})

	if postDrainErr != nil || addedPostDrain || calls != 2 {
		test.Fatalf("post-drain duplicate = added:%v err:%v calls:%d", addedPostDrain, postDrainErr, calls)
	}
}

func TestRefState_ConcurrentRecordIsSafe(test *testing.T) {
	statePath := RefStatePath(HookInput{
		ConversationID:        "conv-race",
		ArtifactDirectoryPath: test.TempDir(),
	})

	paths := []string{"a.go", "b.go", "c.go", "d.go", "e.go"}

	var group sync.WaitGroup

	for _, target := range paths {
		targetPath := target

		group.Add(1)

		go func() {
			defer group.Done()

			_, recordErr := RecordRefReminder(statePath, targetPath, func() (string, error) {
				return "reminder for " + targetPath, nil
			})

			if recordErr != nil {
				test.Errorf("RecordRefReminder(%s): %v", targetPath, recordErr)
			}
		}()
	}

	group.Wait()

	pending, drainErr := DrainRefReminders(statePath)

	if drainErr != nil {
		test.Fatalf("DrainRefReminders: %v", drainErr)
	}

	if len(pending) != len(paths) {
		test.Fatalf("len(pending) = %d, want %d (%v)", len(pending), len(paths), pending)
	}
}
