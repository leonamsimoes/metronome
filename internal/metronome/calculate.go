package service

import "time"

// Calculate the time beat using the bpm
func (m *App) Calculate() {
	m.myMetronome.TimePerBeat = time.Minute / time.Duration(m.myMetronome.BPM)
}

// Beating returns the current beat
func (m *App) Beating(beatCount int) int {
	return (beatCount-1)%m.myMetronome.Beats + 1
}
