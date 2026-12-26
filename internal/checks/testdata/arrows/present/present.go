// Package present is a sample of an output that decides something by itself.
package present

import (
	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/rules"
)

// Show asks the engine, which an output must not do.
func Show() engine.Answer {
	return engine.Ask(engine.Question{}, rules.Shipped())
}
