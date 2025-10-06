package service

import "time"

// Calculate the time beat using the bpm
func (m *metronome) Calculate() {
	timeBeat := time.Minute / time.Duration(m.myMetronome.BPM)
	m.myMetronome.TimePerBeat = time.Duration(timeBeat)
}

// Beating returns the current beat
func (m *metronome) Beating(beatCount int) int {
	return beatCount % m.myMetronome.Beats
}
