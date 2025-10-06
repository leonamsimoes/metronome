package service

import (
	"errors"
	"time"
)

const oneHour = 60 * time.Minute

// Valid returns nil in case of valid inputs
func (m metronome) Valid() error {
	if err := m.isValidBeat(); err != nil {
		return err
	}

	if err := m.isValidBPM(); err != nil {
		return err
	}

	return m.isValidTimer()
}

// TimeOut returns the metronome timer's timeout duration.
func (m metronome) TimeOut() time.Duration {
	return m.myMetronome.Timer
}

func (m metronome) isValidBeat() error {
	if m.myMetronome.Beats <= 0 || m.myMetronome.Beats > 12 {
		return errors.New("beat should be 1 to 12")
	}

	return nil
}

func (m metronome) isValidBPM() error {
	if m.myMetronome.BPM < 15 {
		return errors.New("bpm is to low, please check the input. (recommended values between 15 to 240)")
	}

	return nil
}

func (m metronome) isValidTimer() error {
	if m.myMetronome.Timer <= 0 || m.myMetronome.Timer > oneHour {
		return errors.New("timer is invalid, please check the input. (recommended values are less than 60 minutes)")
	}

	return nil
}
