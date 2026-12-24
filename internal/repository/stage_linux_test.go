package repository

import "testing"

func TestStageResponse(t *testing.T) {
	s := Stage{Kind: "apply", Change: "demo", Paths: []string{"test.txt"}}
	for _, answer := range []string{
		`{"edits":[{"path":"other.txt","content":"new"}]}`,
		`{"edits":[{"path":"test.txt","content":"new"},{"path":"test.txt","content":"other"}]}`,
		`{"edits":[{"path":"test.txt","content":null}]}`,
	} {
		if _, _, err := stageEdits(s, nil, answer); err == nil {
			t.Fatal("Accepted invalid edit")
		}
	}
	if !verifiedTasks("- [ ] Check\n", "- [x] Check\n") || verifiedTasks("- [ ] Check\n", "- [x] Changed\n") || verifiedTasks("- [ ] Human-only check", "- [x] Human-only check") {
		t.Fatal("Invalid verification")
	}
}
