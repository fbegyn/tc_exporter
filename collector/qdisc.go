package tccollector

import (
	"log/slog"

	"github.com/florianl/go-tc"
	"github.com/jsimonetti/rtnetlink"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	qdisclabels []string = []string{"host", "netns", "linkindex", "link", "type", "handle", "parent"}
)

// QdiscCollector is the object that will collect Qdisc data for the interface
type QdiscCollector struct {
	logger slog.Logger
	netns  map[string][]rtnetlink.LinkMessage
	stats  stats
}

func init() {
	registerCollector("qdisc", true, NewQdiscCollector)
}

// NewQdiscCollector create a new QdiscCollector given a network interface
func NewQdiscCollector(netns map[string][]rtnetlink.LinkMessage, qlog *slog.Logger) (ObjectCollector, error) {
	// Setup logger for qdisc collector
	qlog = qlog.With("collector", "qdisc")
	qlog.Info("making qdisc collector")

	return &QdiscCollector{
		logger: *qlog,
		netns:  netns,
		stats:  newStats("qdisc", "Qdisc", qdisclabels),
	}, nil
}

// Describe implements Collector
func (qc *QdiscCollector) Describe(ch chan<- *prometheus.Desc) {
	qc.stats.describe(ch)
}

// CollectObject fetches and updates the data the collector is exporting
func (qc *QdiscCollector) CollectObject(ch chan<- prometheus.Metric, host, ns string, interf rtnetlink.LinkMessage, qd tc.Object) {
	if qd.Stats == nil && qd.Stats2 == nil {
		qc.logger.Debug("stats and stats2 structs are empty for this qdisc", "qdisc", qd)
		return
	}
	qc.stats.collect(ch, qd, objectLabels(host, ns, interf, qd))
}
