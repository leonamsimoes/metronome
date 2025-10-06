package service

import (
	"flag"
	"fmt"

	"github.com/leonamsimoes/metronome/internal/domain"
)

type metronome struct {
	myMetronome domain.Metronome
	bip         bool
}

func init() {
	flag.Usage = func() {
		_, err := fmt.Fprintln(flag.CommandLine.Output(), "A simple digital metronome utility for practicing rhythm and tempo.")
		if err != nil {
			return
		}

		_, err = fmt.Fprintln(flag.CommandLine.Output(), "\nOptions:")
		if err != nil {
			return
		}

		flag.PrintDefaults()
	}
}

// New returns a new metronome
func New() metronome {
	mtr := domain.Metronome{
		BPM:   domain.BPMDefault,
		Beats: domain.BeatDefault,
		Timer: domain.TimerDefault,
	}

	flag.IntVar(&mtr.BPM, domain.BPMKey, mtr.BPM, domain.BPMDescription)
	flag.IntVar(&mtr.Beats, domain.BeatsKey, mtr.Beats, domain.BeatsDescription)
	flag.DurationVar(&mtr.Timer, domain.TimerKey, mtr.Timer, domain.TimerDescription)
	flag.Parse()

	return metronome{
		myMetronome: mtr,
	}
}
