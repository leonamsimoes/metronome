package service

import (
	"context"
	"fmt"
	"log"
	"time"
)

// Start performs the metronome functionality
func (m App) Start(ctx context.Context) {
	log.Printf("\n.:: starting metronome at %d BPM with %d beats (%s interval) for %v minute(s) ::.\n",
		m.myMetronome.BPM,
		m.myMetronome.Beats,
		m.myMetronome.TimePerBeat,
		m.myMetronome.Timer,
	)

	ticker := time.NewTicker(m.myMetronome.TimePerBeat)
	defer ticker.Stop()

	beatCount := 0
	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			beatCount++
			currentBeat := m.Beating(beatCount)
			if currentBeat == 0 {
				currentBeat = m.myMetronome.Beats
			}

			m.toBip(currentBeat)
		}
	}
}

func (m *App) toBip(b int) {
	format := "bip %d | "
	if b == 1 {
		format = "BIP %d | "
	}

	fmt.Printf(format, b)
}
