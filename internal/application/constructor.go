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

func (m *Handle) Calculate() {
	m.myMetronome.Calculate()
}

func (m Handle) Valid() error {
	return m.myMetronome.Valid()
}

func (m Handle) Start(ctx context.Context) {
	m.myMetronome.Start(ctx)
}

func (m *Handle) Beating(b int) int {
	return m.myMetronome.Beating(b)
}

func (m Handle) TimeOut() time.Duration {
	return m.myMetronome.TimeOut()
}
