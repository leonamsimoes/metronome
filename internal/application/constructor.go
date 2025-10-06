package application

import (
	"context"
	"time"
)

type (
	// CLIMetronome interface to be implemented to create the metronome system
	CLIMetronome interface {
		Valid() error
		Calculate()
		Start(context.Context)
		Beating(int) int
		TimeOut() time.Duration
	}

	// Handle handles the cli execution
	Handle struct {
		myMetronome CLIMetronome
	}
)

// New returns a new metronome
func New(c CLIMetronome) Handle {
	return Handle{
		myMetronome: c,
	}
}

// Calculate defines the bpm and beats
func (m *Handle) Calculate() {
	m.myMetronome.Calculate()
}

// Valid returns nil if valid
func (m Handle) Valid() error {
	return m.myMetronome.Valid()
}

// Start starts the application
func (m Handle) Start(ctx context.Context) {
	m.myMetronome.Start(ctx)
}

// Beating returns the current beat
func (m *Handle) Beating(b int) int {
	return m.myMetronome.Beating(b)
}

// TimeOut returns the timeout set
func (m Handle) TimeOut() time.Duration {
	return m.myMetronome.TimeOut()
}
