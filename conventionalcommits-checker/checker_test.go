// SPDX-FileCopyrightText: 2026 UnionTech Software Technology Co., Ltd.
//
// SPDX-License-Identifier: LGPL-3.0-or-later

package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout runs f with os.Stdout redirected and returns what it printed.
func captureStdout(f func()) string {
	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		panic(err)
	}
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = original
	out, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	return string(out)
}

// The org commitlint workflow correlates error annotations back to the
// offending commit by parsing the SHA prefix from the error message, so the
// message MUST keep the "<sha> : <suggestion>" shape.
func TestPrintResultFailedCommitErrorCarriesSHA(t *testing.T) {
	sha := "0123456789abcdef0123456789abcdef01234567"
	checker := Checker{Options: Option{GitHubLogger: true}}
	result := Result{
		Passed: false,
		Details: []CheckedCommitMessage{
			{SHA: sha, Passed: false, Reason: "Body is empty", Suggestion: "add a body"},
		},
	}

	out := captureStdout(func() { checker.PrintResult(result) })

	if !strings.Contains(out, "::error title=Body is empty::"+sha+" : add a body") {
		t.Errorf("failed commit error annotation missing SHA prefix.\nwant substring: ::error title=Body is empty::%s : add a body\ngot:\n%s", sha, out)
	}
	if !strings.Contains(out, sha+" : Failed") {
		t.Errorf("failed commit notice annotation missing.\nwant substring: %s : Failed\ngot:\n%s", sha, out)
	}
}

func TestPrintResultPassedCommitNoErrorAnnotation(t *testing.T) {
	sha := "abcdefabcdefabcdefabcdefabcdefabcdefabcdef"
	checker := Checker{Options: Option{GitHubLogger: true}}
	result := Result{
		Passed: true,
		Details: []CheckedCommitMessage{
			{SHA: sha, Passed: true},
		},
	}

	out := captureStdout(func() { checker.PrintResult(result) })

	if strings.Contains(out, "::error") {
		t.Errorf("passed commit should not emit error annotations.\ngot:\n%s", out)
	}
	if !strings.Contains(out, sha+" : Passed") {
		t.Errorf("passed commit summary missing.\nwant substring: %s : Passed\ngot:\n%s", sha, out)
	}
}
