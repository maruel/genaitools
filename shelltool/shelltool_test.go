// Copyright 2025 Marc-Antoine Ruel. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Test shell sandboxing, command execution and network access.

package shelltool

import (
	"encoding/json/v2"
	"os"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/maruel/genai"
)

func TestGetSandbox(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("Please send a PR to enable back")
	}

	ipV4 := regexp.MustCompile(`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}`)
	for _, network := range []bool{true, false} {
		name := "no network access"
		if network {
			name = "with network access"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opts, err := New(network)
			if err != nil {
				if !network && runtime.GOOS == "windows" {
					t.Skip("please send a RP")
				}
				t.Fatal(err)
			} else if !network && runtime.GOOS == "windows" {
				t.Fatal("should have failed")
			}
			if opts == nil {
				t.Fatal("excepted opts")
			}

			t.Run("stderr", func(t *testing.T) {
				t.Parallel()

				script := "echo hi\necho hello >&2\n"
				want := "hi\nhello\n"
				if runtime.GOOS == "windows" {
					script = "Write-Output \"hi\"\n[System.Console]::Error.WriteLine(\"hello\")\n"
					want = "hi\r\nhello\r\n"
				}
				got, err := runScript(t, opts, script)
				if err != nil {
					t.Fatalf("Got error: %v", err)
				}
				if got != want {
					t.Fatalf("unexpected output\nwant: %q\ngot:  %q", want, got)
				}
			})

			t.Run("subprocess", func(t *testing.T) {
				t.Parallel()

				script := "/bin/ls\n"
				if runtime.GOOS == "windows" {
					// Intentionally use a subprocess to list the files.
					script = "cmd /c dir /b"
				}
				dirEntries, err := os.ReadDir(".")
				if err != nil {
					t.Fatal(err)
				}
				want := make([]string, 0, len(dirEntries))
				for _, entry := range dirEntries {
					want = append(want, entry.Name())
				}
				sort.Strings(want)
				out, err := runScript(t, opts, script)
				if err != nil {
					t.Fatalf("Got error: %v", err)
				}
				got := strings.Fields(strings.TrimSpace(out))
				sort.Strings(got)
				if !slices.Equal(got, want) {
					t.Fatalf("unexpected output\nwant: %q\ngot:  %q", want, got)
				}
			})

			t.Run("network", func(t *testing.T) {
				t.Parallel()

				script := "curl -sS https://checkip.amazonaws.com\n"
				if runtime.GOOS == "windows" {
					script = "(Invoke-WebRequest -Uri https://checkip.amazonaws.com).Content\n"
				}
				out, err := runScript(t, opts, script)
				got := strings.TrimSpace(out)
				switch {
				case network && err != nil:
					t.Fatalf("Got error: %v", err)
				case network && !ipV4.MatchString(got):
					t.Fatalf("unexpected output\nwant: IPv4\ngot:  %q", got)
				case !network && err != nil:
					// That's okay.
					t.Logf("Got error: %v", err)
				case !network && ipV4.MatchString(got):
					t.Fatalf("unexpected output\ndo not want: IPv4\ngot:  %q", got)
				}
			})
		})
	}
}

// runScript runs script through the shell tool in opts and returns its output.
func runScript(t *testing.T, opts *genai.GenOptionTools, script string) (string, error) {
	b, err := json.Marshal(&arguments{Script: script})
	if err != nil {
		t.Fatal(err)
	}
	msg := genai.Message{Replies: []genai.Reply{{ToolCall: genai.ToolCall{Name: opts.Tools[0].Name, Arguments: string(b)}}}}
	res, err := msg.DoToolCalls(t.Context(), opts.Tools)
	if err != nil {
		t.Log(res.ToolCallResults)
		return "", err
	}
	return res.ToolCallResults[0].Result, nil
}
