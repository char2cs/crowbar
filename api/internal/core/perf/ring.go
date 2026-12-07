package perf

import (
	"sync"
	"sync/atomic"
	"time"
)

const (
	Cap           = 4096
	nanosPerMilli = 1e6
)

type Ring struct {
	enabled atomic.Bool

	mu      sync.Mutex
	samples []Sample
}

func New() *Ring {
	return &Ring{}
}

func (r *Ring) Enable() {
	r.enabled.Store(true)
}

func (r *Ring) Disable() {
	r.enabled.Store(false)
}

func (r *Ring) Enabled() bool {
	return r.enabled.Load()
}

func (r *Ring) Record(
	name string,
	d time.Duration,
) {
	if !r.enabled.Load() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.samples = append(r.samples, Sample{
		Name:       name,
		DurationMS: float64(d.Nanoseconds()) / nanosPerMilli,
		At:         time.Now(),
	})
	if len(r.samples) > Cap {
		r.samples = r.samples[len(r.samples)-Cap:]
	}
}

func (r *Ring) Snapshot() (out []Sample) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out = make([]Sample, len(r.samples))
	copy(out, r.samples)
	return out
}

func (r *Ring) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.samples = nil
}
