// Package authz is the shared authorization engine. It enforces a Casbin model
// with role links, matching an account role against a request path and method.
//
// The model and policy are embedded in the binary: the policy is the source of
// truth for route permissions and never depends on files at runtime.
package authz

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	"github.com/casbin/casbin/v3/persist"
)

//go:embed model.conf
var modelText string

//go:embed policy.csv
var policyText string

// Enforcer decides whether a role may perform an action on an object.
type Enforcer struct {
	enforcer *casbin.Enforcer
}

// New builds the enforcer from the embedded model and policy. It fails when the
// embedded files are malformed, which is a programming error caught by tests.
func New() (*Enforcer, error) {
	model, err := model.NewModelFromString(modelText)
	if err != nil {
		return nil, fmt.Errorf("load authz model: %w", err)
	}

	for _, line := range strings.Split(policyText, "\n") {
		if err := persist.LoadPolicyLine(line, model); err != nil {
			return nil, fmt.Errorf("load authz policy line %q: %w", line, err)
		}
	}

	enforcer, err := casbin.NewEnforcer(model)
	if err != nil {
		return nil, fmt.Errorf("build authz enforcer: %w", err)
	}
	// A nil adapter means LoadPolicy never runs, so build the role links the
	// policy declares here; otherwise `g, admin, user` would be inert.
	if err := enforcer.BuildRoleLinks(); err != nil {
		return nil, fmt.Errorf("build authz role links: %w", err)
	}
	return &Enforcer{enforcer: enforcer}, nil
}

// Authorize reports whether role may perform action on object. Objects are
// request paths and actions are HTTP methods.
func (e *Enforcer) Authorize(role, object, action string) (bool, error) {
	allowed, err := e.enforcer.Enforce(role, object, action)
	if err != nil {
		return false, fmt.Errorf("authorize %s %s: %w", action, object, err)
	}
	return allowed, nil
}
