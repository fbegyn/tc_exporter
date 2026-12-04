package tccollector

import (
	"log/slog"

	"github.com/florianl/go-tc"
	"github.com/jsimonetti/rtnetlink"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	classlabels []string = []string{"host", "netns", "linkindex", "link", "type", "handle", "parent"}
	curvelabels []string = []string{"host", "netns", "linkindex", "link", "type", "handle", "parent"}
)

// ClassCollector is the object that will collect Class data for the interface
// It is a basic reperesentation of the Stats and Stats2 struct of iproute
type ClassCollector struct {
	logger slog.Logger
	netns  map[string][]rtnetlink.LinkMessage
	stats  stats
}

func init() {
	registerCollector("class", true, NewClassCollector)
}

// NewClassCollector create a new ClassCollector given a network interface
func NewClassCollector(netns map[string][]rtnetlink.LinkMessage, clog *slog.Logger) (ObjectCollector, error) {
	// Setup logger for the class collector
	clog = clog.With("collector", "class")
	clog.Info("making class collector")

	return &ClassCollector{
		logger: *clog,
		netns:  netns,
		stats:  newStats("class", "Class", classlabels),
	}, nil
}

// Describe implements Collector
func (cc *ClassCollector) Describe(ch chan<- *prometheus.Desc) {
	cc.stats.describe(ch)
}

// CollectObject fetches and updates the data the collector is exporting
func (cc *ClassCollector) CollectObject(ch chan<- prometheus.Metric, host, ns string, interf rtnetlink.LinkMessage, cl tc.Object) {
	if cl.Stats == nil && cl.Stats2 == nil {
		cc.logger.Debug("stats and stats2 structs are empty for this class", "class", cl)
		return
	}
	cc.stats.collect(ch, cl, objectLabels(host, ns, interf, cl))
}
