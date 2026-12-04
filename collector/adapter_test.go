package tccollector_test

import (
	tcexporter "github.com/fbegyn/tc_exporter/collector"
	"github.com/florianl/go-tc"
	"github.com/jsimonetti/rtnetlink"
	"github.com/prometheus/client_golang/prometheus"
)

// objectCollectorAdapter wraps an ObjectCollector and a fixed tc object so it
// can be used as a prometheus.Collector in tests
type objectCollectorAdapter struct {
	col    tcexporter.ObjectCollector
	interf rtnetlink.LinkMessage
	qd     tc.Object
}

func (a objectCollectorAdapter) Describe(ch chan<- *prometheus.Desc) { a.col.Describe(ch) }
func (a objectCollectorAdapter) Collect(ch chan<- prometheus.Metric) {
	a.col.CollectObject(ch, "host", "default", a.interf, a.qd)
}
