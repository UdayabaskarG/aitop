package inference

import "time"

type counterPoint struct {
	value float64
	at    time.Time
}

type histPoint struct {
	sum   float64
	count float64
	at    time.Time
}

// rateState remembers the previous scrape so counters become per-second rates
// and histograms become the mean of samples seen since that scrape.
type rateState struct {
	counters map[string]counterPoint
	hists    map[string]histPoint
}

func newRateState() *rateState {
	return &rateState{
		counters: map[string]counterPoint{},
		hists:    map[string]histPoint{},
	}
}

// PerSec returns the increase of a counter per second.
// The first observation, and a counter reset, produce no rate.
func (s *rateState) PerSec(name string, value float64, ok bool, now time.Time) (float64, bool) {
	if s == nil || !ok {
		return 0, false
	}
	prev, seen := s.counters[name]
	s.counters[name] = counterPoint{value: value, at: now}
	if !seen {
		return 0, false
	}
	dt := now.Sub(prev.at).Seconds()
	if dt <= 0 || value < prev.value {
		return 0, false
	}
	return (value - prev.value) / dt, true
}

// Mean returns the average of a histogram since the previous scrape.
// When the interval has no new observations, the lifetime mean is used so a
// quiet server still shows the last known TTFT or TPOT.
func (s *rateState) Mean(name string, sum, count float64, ok bool, now time.Time) (float64, bool) {
	if s == nil || !ok || count < 0 || sum < 0 {
		return 0, false
	}
	prev, seen := s.hists[name]
	s.hists[name] = histPoint{sum: sum, count: count, at: now}
	if count == 0 {
		return 0, false
	}
	if seen {
		dCount := count - prev.count
		dSum := sum - prev.sum
		if dCount >= 1 && dSum >= 0 {
			return dSum / dCount, true
		}
		if dCount < 0 || dSum < 0 {
			return sum / count, true
		}
	}
	return sum / count, true
}

func firstSum(text Text, names ...string) (float64, bool) {
	for _, name := range names {
		if v, ok := text.Sum(name); ok {
			return v, true
		}
	}
	return 0, false
}

func firstMean(text Text, st *rateState, now time.Time, names ...string) (float64, bool) {
	for _, name := range names {
		sum, okS := text.Sum(name + "_sum")
		count, okC := text.Sum(name + "_count")
		if !okS || !okC {
			continue
		}
		return st.Mean(name, sum, count, true, now)
	}
	return 0, false
}

// asPercent converts a 0–1 utilization gauge to 0–100.
// Values already expressed as a percent (greater than 1.5) are kept.
func asPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v <= 1.5 {
		return v * 100
	}
	return v
}
