//go:build !linux

package repository

import (
	"context"
	"errors"
	"io"
)

func RunStage(context.Context, Operation, Result, PlanAgent) Result {
	return failure("Workbench requires Linux isolation.")
}
func PreviewPlan(context.Context, Operation, Result, PlanAgent) Result {
	return failure("Workbench requires Linux isolation.")
}
func PlanAdapter(io.Reader, io.Writer) error {
	return errors.New("Workbench requires Linux isolation.")
}

func (g checkout) workbench(op Operation) Result {
	if op.Action == "openspec-status" {
		return g.inspectProject()
	}
	return failure("Workbench operations require Linux isolation.")
}
