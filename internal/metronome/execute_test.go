package service

import (
	"context"
	"testing"
	"time"

	"github.com/leonamsimoes/metronome/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestStart(t *testing.T) {
	ctx := context.Background()
	m := &App{
		myMetronome: domain.Metronome{
			BPM:   domain.BPMDefault,
			Beats: domain.BeatDefault,
			Timer: 1 * time.Microsecond,
		},
	}
	m.Calculate()
	ctx, cancelCtx := context.WithTimeout(ctx, m.myMetronome.Timer)

	m.Start(ctx)
	_, ok := ctx.Deadline()
	assert.Equal(t, true, ok)

	cancelCtx()
}
