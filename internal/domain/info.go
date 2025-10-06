package domain

import "time"

// Default values for the system
const (
	BPMDefault   int           = 120
	BeatDefault  int           = 2
	TimerDefault time.Duration = 5 * time.Minute
)

// Parameters for the cli
const (
	BPMKey   = "bpm"
	BeatsKey = "beats"
	TimerKey = "timer"
	HelpKey  = "help"
)

// Output messages
const (
	// Parameter information
	BPMDescription   = "set the number of beats per minute."
	BeatsDescription = "specify the number of beats per measure, which must be a value between 1 and 12." +
		"\nIf you are unsure, the recommended and default value is 2."
	TimerDescription = "set the duration (in minutes) for metronome execution. (eg: 1m, 10m... 60m)"
)
