package tccollector

import (
	"fmt"
	"log/slog"

	"github.com/florianl/go-tc"
	"github.com/jsimonetti/rtnetlink"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	fqLabels     []string = []string{"host", "netns", "linkindex", "link", "type", "handle", "parent"}
	fqBandLabels []string = []string{"host", "netns", "linkindex", "link", "type", "handle", "parent", "band"}
)

// FqCollector is the object that will collect FQ qdisc data for the interface
type FqCollector struct {
	logger slog.Logger
	netns  map[string][]rtnetlink.LinkMessage

	gcFlows             *prometheus.Desc // uint64
	highPrioPackets     *prometheus.Desc // uint64
	tcpRetrans          *prometheus.Desc // uint64
	throttled           *prometheus.Desc // uint64
	flowsPlimit         *prometheus.Desc // uint64
	pktsTooLong         *prometheus.Desc // uint64
	allocationErrors    *prometheus.Desc // uint64
	timeNextDelayedFlow *prometheus.Desc // int64
	flows               *prometheus.Desc // uint32
	inactiveFlows       *prometheus.Desc // uint32
	throttledFlows      *prometheus.Desc // uint32
	unthrottleLatencyNs *prometheus.Desc // uint32
	ceMark              *prometheus.Desc // uint64
	horizonDrops        *prometheus.Desc // uint64
	horizonCaps         *prometheus.Desc // uint64
	fastpathPackets     *prometheus.Desc // uint64
	bandDrops           *prometheus.Desc // [3]uint64
	bandPackets         *prometheus.Desc // [3]uint32
}

func init() {
	registerCollector("fq", false, NewFqCollector)
}

// NewFqCollector create a new QdiscCollector given a network interface
func NewFqCollector(netns map[string][]rtnetlink.LinkMessage, log *slog.Logger) (ObjectCollector, error) {
	// Setup logger for qdisc collector
	log = log.With("collector", "fq")
	log.Info("making fq collector")

	return &FqCollector{
		logger: *log,
		netns:  netns,
		gcFlows: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "gc_flows"),
			"FQ gc flow counter",
			fqLabels, nil,
		),
		highPrioPackets: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "high_prio_packets"),
			"FQ high prio packets",
			fqLabels, nil,
		),
		tcpRetrans: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "tcp_retrans"),
			"FQ TCP retransmits",
			fqLabels, nil,
		),
		throttled: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "throttled"),
			"FQ throttled",
			fqLabels, nil,
		),
		throttledFlows: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "throttled_flows"),
			"FQ throttled flows",
			fqLabels, nil,
		),
		flowsPlimit: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "flows_p_limit"),
			"FQ flows p limt",
			fqLabels, nil,
		),
		pktsTooLong: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "packets_too_long"),
			"FQ packets too long",
			fqLabels, nil,
		),
		allocationErrors: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "allocation_errors"),
			"FQ allocation errors",
			fqLabels, nil,
		),
		timeNextDelayedFlow: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "time_next_delayed_flow"),
			"FQ time nexted delayed flow",
			fqLabels, nil,
		),
		flows: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "flows"),
			"FQ flows",
			fqLabels, nil,
		),
		inactiveFlows: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "inactive_flows"),
			"FQ inactive flows",
			fqLabels, nil,
		),
		unthrottleLatencyNs: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "unthrottled_latency_ns"),
			"FQ unthrottled latency in ns",
			fqLabels, nil,
		),
		ceMark: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "ce_mark"),
			"FQ ce mark",
			fqLabels, nil,
		),
		horizonDrops: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "horizon_drops"),
			"FQ horizon drops",
			fqLabels, nil,
		),
		horizonCaps: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "horizon_caps"),
			"FQ horizon caps",
			fqLabels, nil,
		),
		fastpathPackets: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "fast_path_packets"),
			"FQ fast path packets",
			fqLabels, nil,
		),
		bandDrops: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "band_drops_total"),
			"FQ drops per priority band",
			fqBandLabels, nil,
		),
		bandPackets: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "fq", "band_packets"),
			"FQ packets queued per priority band",
			fqBandLabels, nil,
		),
	}, nil
}

// Describe implements Collector
func (col *FqCollector) Describe(ch chan<- *prometheus.Desc) {
	ds := []*prometheus.Desc{
		col.allocationErrors,
		col.ceMark,
		col.fastpathPackets,
		col.flows,
		col.flowsPlimit,
		col.gcFlows,
		col.highPrioPackets,
		col.horizonCaps,
		col.horizonDrops,
		col.inactiveFlows,
		col.pktsTooLong,
		col.tcpRetrans,
		col.throttled,
		col.throttledFlows,
		col.timeNextDelayedFlow,
		col.unthrottleLatencyNs,
		col.bandDrops,
		col.bandPackets,
	}

	for _, d := range ds {
		ch <- d
	}
}

// CollectObject fetches and updates the data the collector is exporting
func (col *FqCollector) CollectObject(ch chan<- prometheus.Metric, host, ns string, interf rtnetlink.LinkMessage, qd tc.Object) {
	xs := qd.XStats.Fq
	if xs == nil {
		col.logger.Debug("fq xstats are empty for this qdisc", "qdisc", qd)
		return
	}

	labels := objectLabels(host, ns, interf, qd)
	emit := func(desc *prometheus.Desc, vt prometheus.ValueType, v float64, labels []string) {
		ch <- prometheus.MustNewConstMetric(desc, vt, v, labels...)
	}

	emit(col.gcFlows, prometheus.CounterValue, float64(xs.GcFlows), labels)
	emit(col.highPrioPackets, prometheus.CounterValue, float64(xs.HighPrioPackets), labels)
	emit(col.tcpRetrans, prometheus.GaugeValue, float64(xs.TCPRetrans), labels)
	emit(col.throttled, prometheus.GaugeValue, float64(xs.Throttled), labels)
	emit(col.flowsPlimit, prometheus.CounterValue, float64(xs.FlowsPlimit), labels)
	emit(col.pktsTooLong, prometheus.CounterValue, float64(xs.PktsTooLong), labels)
	emit(col.allocationErrors, prometheus.CounterValue, float64(xs.AllocationErrors), labels)
	emit(col.timeNextDelayedFlow, prometheus.GaugeValue, float64(xs.TimeNextDelayedFlow), labels)
	emit(col.flows, prometheus.CounterValue, float64(xs.Flows), labels)
	emit(col.inactiveFlows, prometheus.CounterValue, float64(xs.InactiveFlows), labels)
	emit(col.throttledFlows, prometheus.CounterValue, float64(xs.ThrottledFlows), labels)
	emit(col.unthrottleLatencyNs, prometheus.GaugeValue, float64(xs.UnthrottleLatencyNs), labels)
	emit(col.ceMark, prometheus.CounterValue, float64(xs.CEMark), labels)
	emit(col.horizonDrops, prometheus.CounterValue, float64(xs.HorizonDrops), labels)
	emit(col.horizonCaps, prometheus.CounterValue, float64(xs.HorizonCaps), labels)
	emit(col.fastpathPackets, prometheus.CounterValue, float64(xs.FastpathPackets), labels)

	for band := range xs.BandDrops {
		bandLabels := append(labels[:len(labels):len(labels)], fmt.Sprintf("%d", band))
		emit(col.bandDrops, prometheus.CounterValue, float64(xs.BandDrops[band]), bandLabels)
		emit(col.bandPackets, prometheus.GaugeValue, float64(xs.BandPktCount[band]), bandLabels)
	}
}
