//go:build !linux

package repository

func (g checkout) workbench(op Operation) Result {
	if op.Action == "openspec-status" {
		return g.inspectProject()
	}
	return failure("Workbench operations require Linux isolation.")
}
