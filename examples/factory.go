// Package notification mirrors the real-world case depx targets: a factory
// with many collaborators. Instead of a long positional constructor (where
// adding a dependency forces every call site, tests included, to pass another
// argument), depx generates a Deps struct + validated constructor + test
// builder. Run `make gen` to regenerate factory_deps.go.
package notification

import "time"

//go:generate depx -type factory -return Factory

// Factory is what the constructor returns.
type Factory interface {
	Build() string
}

// The types below stand in for the real collaborators (db, auth funcs,
// services).
type (
	// DB runs queries.
	DB interface{ Query() string }
	// CurrentProfileFunc returns the signed-in profile.
	CurrentProfileFunc func() string
	// AccountUserService looks up users.
	AccountUserService interface{ User() string }
	// FlagChecker reads feature flags.
	FlagChecker interface{ Enabled() bool }
	// Registry looks up templates by key.
	Registry interface{ Lookup(key string) string }
	// Enricher adds detail to a message.
	Enricher interface{ Enrich(msg string) string }
)

// factory is the implementation struct. Its fields are the injected
// dependencies; depx mirrors them into an exported FactoryDeps.
type factory struct {
	db                 DB
	profileAuth        CurrentProfileFunc
	accountUserService AccountUserService
	flagChecker        FlagChecker
	templates          Registry `depx:"name=Templates"` // field/Deps names differ
	enricher           Enricher `depx:"optional"`       // may be nil

	createdAt time.Time `depx:"-"` // internal state, not injected
}

// Created reports when the factory was made. The field is internal state,
// so the depx:"-" tag keeps it out of FactoryDeps.
func (f *factory) Created() time.Time { return f.createdAt }

// Build renders the factory's output.
func (f *factory) Build() string {
	out := f.db.Query() + ":" + f.profileAuth()
	if f.enricher != nil {
		out = f.enricher.Enrich(out)
	}
	return out
}
