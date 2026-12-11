package transitions

import (
	"path/filepath"

	"github.com/kuetix/engine/engine/domain"
	"github.com/kuetix/engine/engine/domain/interfaces"
	"github.com/kuetix/engine/engine/workflow"
)

// pathTransitions are pure string helpers: they never touch the disk and
// ignore FS_ROOT. They exist because workflow expressions cannot concatenate.
type pathTransitions struct {
	workflow.BaseServiceTransition
}

func NewPathTransitions() interfaces.ServiceTransitions {
	return &pathTransitions{}
}

func value(v string) (r domain.FlowStepResult) {
	return ok(map[string]interface{}{"value": v})
}

// Join joins two path elements with the OS separator and cleans the result.
func (t *pathTransitions) Join(base, name string) (r domain.FlowStepResult) {
	return value(filepath.Join(base, name))
}

// Base returns the last element of the path.
func (t *pathTransitions) Base(path string) (r domain.FlowStepResult) {
	return value(filepath.Base(path))
}

// Dir returns everything but the last element.
func (t *pathTransitions) Dir(path string) (r domain.FlowStepResult) {
	return value(filepath.Dir(path))
}

// Ext returns the file extension including the dot ("" if none).
func (t *pathTransitions) Ext(path string) (r domain.FlowStepResult) {
	return value(filepath.Ext(path))
}

// Clean returns the shortest equivalent path (resolves "." and "..").
func (t *pathTransitions) Clean(path string) (r domain.FlowStepResult) {
	return value(filepath.Clean(path))
}

// Abs returns the absolute form of path relative to the process working directory.
func (t *pathTransitions) Abs(path string) (r domain.FlowStepResult) {
	a, err := filepath.Abs(path)
	if err != nil {
		return fail(err)
	}
	return value(a)
}
