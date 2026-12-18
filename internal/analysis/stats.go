package analysis

import (
	"slices"
	"time"

	"excad/internal/logs"
)

type Stats struct {
	Count, IPs, Errors int
	Sent, Received     int64
	Mean, P95          time.Duration
	First, Last        time.Time
}
type Group struct {
	Key     string
	Example *logs.Entry
	Stats
}

type accumulator struct {
	Group
	ips       map[string]struct{}
	durations []time.Duration
	sum       float64
}

func (a *accumulator) add(e *logs.Entry) {
	if a.Example == nil {
		a.Example = e
		a.First = e.At
		a.ips = make(map[string]struct{})
	}
	a.Last = e.At
	a.Count++
	if e.IP != "" {
		a.ips[e.IP] = struct{}{}
	}
	if Failed(e) {
		a.Errors++
	}
	a.Sent += e.Sent
	a.Received += e.Received
	a.sum += float64(e.Duration)
	a.durations = append(a.durations, e.Duration)
}
func (a *accumulator) finish() Group {
	a.IPs = len(a.ips)
	if a.Count > 0 {
		a.Mean = time.Duration(a.sum / float64(a.Count))
		slices.Sort(a.durations)
		a.P95 = a.durations[(95*a.Count-1)/100]
	}
	return a.Group
}
func Summary(rows []*logs.Entry) Stats {
	var a accumulator
	for _, e := range rows {
		a.add(e)
	}
	return a.finish().Stats
}

// Groups preserves the chronological order of first appearance for ties.
func Groups(rows []*logs.Entry, d Dimension) []Group {
	index := make(map[string]*accumulator)
	var list []*accumulator
	for _, e := range rows {
		key := d.Value(e)
		a := index[key]
		if a == nil {
			a = &accumulator{}
			a.Key = key
			index[key] = a
			list = append(list, a)
		}
		a.add(e)
	}
	out := make([]Group, len(list))
	for i, a := range list {
		out[i] = a.finish()
	}
	return out
}

type Overview struct {
	Dimension       Dimension
	Distinct, Count int
	Top             string
}

func Explore(rows []*logs.Entry) []Overview {
	out := make([]Overview, 0, len(Dimensions))
	counts := make(map[string]int)
	for _, d := range Dimensions {
		clear(counts)
		item := Overview{Dimension: d}
		for _, e := range rows {
			key := d.Value(e)
			counts[key]++
			if counts[key] > item.Count {
				item.Top = key
				item.Count = counts[key]
			}
		}
		item.Distinct = len(counts)
		out = append(out, item)
	}
	return out
}
