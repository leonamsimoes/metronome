package service

import (
	"testing"
	"time"

	"github.com/leonamsimoes/metronome/internal/domain"
	"github.com/stretchr/testify/assert"
)

func Test_metronome_Valid(t *testing.T) {
	tests := []struct {
		description string
		input       domain.Metronome
		expected    assert.ErrorAssertionFunc
	}{
		{
			description: "success - default values",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: domain.BeatDefault,
				Timer: domain.TimerDefault,
			},
			expected: assert.NoError,
		},
		{
			description: "success - using bpm",
			input: domain.Metronome{
				BPM:   220,
				Beats: domain.BeatDefault,
				Timer: domain.TimerDefault,
			},
			expected: assert.NoError,
		},
		{
			description: "success - Value beats",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: 6,
				Timer: domain.TimerDefault,
			},
			expected: assert.NoError,
		},
		{
			description: "success - Value timer",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: domain.BeatDefault,
				Timer: time.Duration(2 * time.Minute),
			},
			expected: assert.NoError,
		},
		{
			description: "success - limit bpm",
			input: domain.Metronome{
				BPM:   15,
				Beats: domain.BeatDefault,
				Timer: domain.TimerDefault,
			},
			expected: assert.NoError,
		},
		{
			description: "success - limit timer",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: domain.BeatDefault,
				Timer: 60 * time.Minute,
			},
			expected: assert.NoError,
		},
		{
			description: "success - limit bps",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: 12,
				Timer: domain.TimerDefault,
			},
			expected: assert.NoError,
		},
		{
			description: "fail - invalid bpm too lower",
			input: domain.Metronome{
				BPM:   0,
				Beats: domain.BeatDefault,
				Timer: domain.TimerDefault,
			},
			expected: assert.Error,
		},
		{
			description: "fail - invalid bps too lower",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: 0,
				Timer: domain.TimerDefault,
			},
			expected: assert.Error,
		},
		{
			description: "fail - invalid bps too high",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: 14,
				Timer: domain.TimerDefault,
			},
			expected: assert.Error,
		},
		{
			description: "fail - invalid timer too lower",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: domain.BeatDefault,
				Timer: 0 * time.Minute,
			},
			expected: assert.Error,
		},
		{
			description: "fail - invalid timer too high",
			input: domain.Metronome{
				BPM:   domain.BPMDefault,
				Beats: domain.BeatDefault,
				Timer: 61 * time.Minute,
			},
			expected: assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			mtr := metronome{
				myMetronome: tt.input,
			}

			err := mtr.Valid()
			tt.expected(t, err, "error returned should be equal")
		})
	}
}

func TestTimeOut(t *testing.T) {
	tests := []struct {
		description string
		input       domain.Metronome
		expected    time.Duration
	}{
		{
			description: "success - one minute",
			input: domain.Metronome{
				Timer: 1 * time.Minute,
			},
			expected: 60 * time.Second,
		},
		{
			description: "success - zero",
			input: domain.Metronome{
				Timer: 0 * time.Minute,
			},
			expected: 0 * time.Second,
		},
		{
			description: "success - invalid",
			input: domain.Metronome{
				Timer: -1 * time.Minute,
			},
			expected: -60 * time.Second,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			m := metronome{
				myMetronome: tt.input,
			}
			result := m.TimeOut()
			assert.Equal(t, tt.expected.Seconds(), result.Seconds(), "timeout should be equal")
		})
	}
}
