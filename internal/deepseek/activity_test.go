package deepseek

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
)

func TestVisibleStream(t *testing.T) {
	text := "prior"
	s := answerStream{emit: func(v string) {
		if v == "" {
			text = ""
		} else {
			text += v
		}
	}}
	input := `event: message_start
data: {"type":"message_start"}
data: {"type":"content_block_delta","delta":{"type":"thinking_delta","text":"hidden"}}
data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Hi "}}
data: {"type":"content_block_delta","delta":{"type":"input_json_delta","text":"secret"}}
data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Привет"}}
`
	for _, b := range []byte(input) {
		s.observe([]byte{b})
	}
	if text != "Hi Привет" {
		t.Fatal(text)
	}
}

func TestActivity(t *testing.T) {
	var events []string
	turn := turn{ticket: "private-ticket", req: agent.Request{
		Event:    func(k, b string) error { events = append(events, k+" "+b); return nil },
		FileDiff: func(path string) string { return "diff " + path },
	}}
	for _, v := range []string{
		`{"sessionUpdate":"plan","entries":[{"content":"code","status":"in_progress"}]}`,
		`{"sessionUpdate":"tool_call","title":"bash","toolCallId":"a","rawInput":{"command":"go test"}}`,
		`{"sessionUpdate":"tool_call","title":"write","toolCallId":"b","rawInput":{"file_path":"sample.go","content":"ignored"}}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"a","status":"completed","content":[{"type":"content","content":{"text":"private-ticket [exit code: 1]"}}]}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"b","status":"completed"}`,
	} {
		var p packet
		if json.Unmarshal([]byte(v), &p.Params.Update) != nil || turn.activity(p) != nil {
			t.Fatal("decode")
		}
	}
	got := strings.Join(events, "|")
	if got != "plan -> code|command go test|files write sample.go|output failed bash\n[redacted] [exit code: 1]|diff diff sample.go|output completed write" {
		t.Fatal(got)
	}
}
