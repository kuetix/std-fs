package transitions

import (
	"os"

	"github.com/kuetix/engine/engine/domain"
	"github.com/kuetix/engine/engine/domain/interfaces"
	"github.com/kuetix/engine/engine/workflow"
)

type linkTransitions struct {
	workflow.BaseServiceTransition
}

func NewLinkTransitions() interfaces.ServiceTransitions {
	return &linkTransitions{}
}

// Symlink creates link as a symbolic link pointing to target (target is stored as given).
func (t *linkTransitions) Symlink(target, link string) (r domain.FlowStepResult) {
	l, err := resolve(link)
	if err != nil {
		return fail(err)
	}
	if target == "" {
		return fail(errEmptyPath)
	}
	if err := os.Symlink(target, l); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"target": target, "link": link})
}

// Hardlink creates link as an additional hard link to the existing file target.
func (t *linkTransitions) Hardlink(target, link string) (r domain.FlowStepResult) {
	tg, l, err := resolve2(target, link)
	if err != nil {
		return fail(err)
	}
	if err := os.Link(tg, l); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"target": target, "link": link})
}

// Readlink returns the target a symbolic link points to.
func (t *linkTransitions) Readlink(link string) (r domain.FlowStepResult) {
	l, err := resolve(link)
	if err != nil {
		return fail(err)
	}
	target, err := os.Readlink(l)
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"link": link, "target": target})
}
