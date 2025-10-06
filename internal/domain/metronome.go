package domain

import "time"

// Metronome information
type Metronome struct {
	BPM         int
	Beats       int
	Timer       time.Duration
	TimePerBeat time.Duration
}
