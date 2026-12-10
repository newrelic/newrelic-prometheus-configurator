//go:build integration_test

package mocks

import (
	"context"
	"sync"

	"github.com/prometheus/prometheus/model/exemplar"
	"github.com/prometheus/prometheus/model/histogram"
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/storage"
)

// AppendableSample represent a sample that the appendable.go would store.
type AppendableSample struct {
	Labels    labels.Labels
	Timestamp int64
	Value     float64
}

// Appendable implements the github.com/prometheus/prometheus/storage.AppendableV2 interface
// which is used by the remote write server to store the received samples.
type Appendable struct {
	latestSamples map[string]AppendableSample
	lock          sync.Mutex
}

func NewAppendable() *Appendable {
	return &Appendable{
		latestSamples: make(map[string]AppendableSample),
	}
}

func (m *Appendable) AppenderV2(_ context.Context) storage.AppenderV2 { //nolint: ireturn // External interface.
	return m
}

func (m *Appendable) Append(_ storage.SeriesRef, l labels.Labels, _, t int64, v float64, h *histogram.Histogram, fh *histogram.FloatHistogram, _ storage.AppendV2Options) (storage.SeriesRef, error) {
	if h != nil || fh != nil {
		return 0, nil
	}

	m.lock.Lock()
	defer m.lock.Unlock()
	m.latestSamples[l.Get("__name__")] = AppendableSample{l, t, v}

	return 0, nil
}

func (m *Appendable) AppendExemplars(_ storage.SeriesRef, _ labels.Labels, _ []exemplar.Exemplar) (storage.SeriesRef, error) {
	return 0, nil
}

func (m *Appendable) Commit() error {
	return nil
}

func (*Appendable) Rollback() error {
	return nil
}

// GetMetric returns the last sample stored by the appendable.
func (m *Appendable) GetMetric(metricName string) (AppendableSample, bool) {
	m.lock.Lock()
	defer m.lock.Unlock()
	s, ok := m.latestSamples[metricName]

	return s, ok
}
