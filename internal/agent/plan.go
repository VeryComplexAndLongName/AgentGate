package agent

import "strings"

type Step struct{ Step, Content, Status string }

func Plan(steps []Step) string {
	var lines []string
	for _, s := range steps {
		name := s.Step
		if name == "" {
			name = s.Content
		}
		if name == "" {
			continue
		}
		marker := "[ ]"
		switch s.Status {
		case "completed", "done":
			marker = "[x]"
		case "in_progress", "inProgress", "active":
			marker = "->"
		}
		lines = append(lines, marker+" "+name)
	}
	return strings.Join(lines, "\n")
}
