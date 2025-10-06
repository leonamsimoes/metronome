package service

import (
	"testing"
	"time"

	"github.com/leonamsimoes/metronome/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		description string
		input       domain.Metronome
		expected    time.Duration
	}{

		{
			description: "success - 60 bpm",
			input: domain.Metronome{
				BPM: 60,
			},
			expected: 1 * time.Second,
		},
		{
			description: "success - 30 bpm",
			input: domain.Metronome{
				BPM: 30,
			},
			expected: 2 * time.Second,
		},
		{
			description: "success - 1 bpm",
			input: domain.Metronome{
				BPM: 1,
			},
			expected: time.Minute,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			m := &App{
				myMetronome: tt.input,
			}

			m.Calculate()
			assert.Equal(t, tt.expected, m.myMetronome.TimePerBeat, "the values should be equal")
		})
	}
}

func TestBeating(t *testing.T) {
	tests := []struct {
		description string
		currentBeat int
		input       domain.Metronome
		expected    int
	}{

		{
			description: "success - 10 beats",
			input: domain.Metronome{
				Beats: 10,
			},
			expected: 0,
		},
		{
			description: "success - 4 beats",
			input: domain.Metronome{
				Beats: 4,
			},
			expected: 0,
		},
		{
			description: "success - 2 beats",
			input: domain.Metronome{
				Beats: 2,
			},
			expected: 0,
		},
		{
			description: "success - 12 beats",
			input: domain.Metronome{
				Beats: 12,
			},
			expected: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			m := &App{
				myMetronome: tt.input,
			}

			result := m.Beating(tt.currentBeat)
			assert.Equal(t, tt.expected, result, "the values should be equal")
		})
	}
}
