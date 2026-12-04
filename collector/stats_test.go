package tccollector_test

import (
	"log/slog"
	"os"
	"strings"
	"testing"

	tcexporter "github.com/fbegyn/tc_exporter/collector"
	"github.com/florianl/go-tc"
	"github.com/jsimonetti/rtnetlink"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestGenericStats(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	interf := rtnetlink.LinkMessage{Index: 3, Attributes: &rtnetlink.LinkAttributes{Name: "eth0"}}

	stats2 := &tc.GenStats{
		Basic:     &tc.GenBasic{Bytes: 1000, Packets: 10},
		Queue:     &tc.GenQueue{QueueLen: 2, Backlog: 300, Drops: 4, Requeues: 5, Overlimits: 6},
		RateEst:   &tc.GenRateEst{BytePerSecond: 1, PacketPerSecond: 1},
		RateEst64: &tc.GenRateEst64{BytePerSecond: 5000000000, PacketPerSecond: 70},
		BasicHw:   &tc.GenBasic{Bytes: 800, Packets: 8},
	}
	// legacy stats with different values, Stats2 must take precedence
	legacy := &tc.Stats{Bytes: 1, Packets: 1, Drops: 1, Overlimits: 1, Bps: 1, Pps: 1, Qlen: 1, Backlog: 1}

	tests := []struct {
		name     string
		newCol   func(map[string][]rtnetlink.LinkMessage, *slog.Logger) (tcexporter.ObjectCollector, error)
		sub      string
		obj      tc.Attribute
		expected string
	}{
		{
			name:   "qdisc stats2 with rate est64 and hw counters",
			newCol: tcexporter.NewQdiscCollector,
			sub:    "qdisc",
			obj:    tc.Attribute{Kind: "htb", Stats: legacy, Stats2: stats2},
			expected: `
# HELP tc_qdisc_backlog_total Qdisc queue backlog
# TYPE tc_qdisc_backlog_total gauge
tc_qdisc_backlog_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 300
# HELP tc_qdisc_bps Qdisc byte rate
# TYPE tc_qdisc_bps gauge
tc_qdisc_bps{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 5e+09
# HELP tc_qdisc_bytes_total Qdisc byte counter
# TYPE tc_qdisc_bytes_total counter
tc_qdisc_bytes_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 1000
# HELP tc_qdisc_drops_total Qdisc queue drops
# TYPE tc_qdisc_drops_total counter
tc_qdisc_drops_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 4
# HELP tc_qdisc_hw_bytes_total Qdisc hardware offloaded byte counter
# TYPE tc_qdisc_hw_bytes_total counter
tc_qdisc_hw_bytes_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 800
# HELP tc_qdisc_hw_packets_total Qdisc hardware offloaded packet counter
# TYPE tc_qdisc_hw_packets_total counter
tc_qdisc_hw_packets_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 8
# HELP tc_qdisc_overlimits_total Qdisc queue overlimits
# TYPE tc_qdisc_overlimits_total counter
tc_qdisc_overlimits_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 6
# HELP tc_qdisc_packets_total Qdisc packet counter
# TYPE tc_qdisc_packets_total counter
tc_qdisc_packets_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 10
# HELP tc_qdisc_pps Qdisc packet rate
# TYPE tc_qdisc_pps gauge
tc_qdisc_pps{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 70
# HELP tc_qdisc_qlen_total Qdisc queue length
# TYPE tc_qdisc_qlen_total gauge
tc_qdisc_qlen_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 2
# HELP tc_qdisc_requeues_total Qdisc queue requeues
# TYPE tc_qdisc_requeues_total counter
tc_qdisc_requeues_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 5
`,
		},
		{
			name:   "class falls back to 32 bit rate estimator",
			newCol: tcexporter.NewClassCollector,
			sub:    "class",
			obj: tc.Attribute{Kind: "htb", Stats2: &tc.GenStats{
				Queue:   &tc.GenQueue{Requeues: 3},
				RateEst: &tc.GenRateEst{BytePerSecond: 1200, PacketPerSecond: 12},
			}},
			expected: `
# HELP tc_class_bps Class byte rate
# TYPE tc_class_bps gauge
tc_class_bps{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 1200
# HELP tc_class_pps Class packet rate
# TYPE tc_class_pps gauge
tc_class_pps{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 12
# HELP tc_class_requeues_total Class queue requeues
# TYPE tc_class_requeues_total counter
tc_class_requeues_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="htb"} 3
`,
		},
		{
			name:   "qdisc with only legacy stats",
			newCol: tcexporter.NewQdiscCollector,
			sub:    "qdisc",
			obj:    tc.Attribute{Kind: "pfifo", Stats: &tc.Stats{Bytes: 42, Packets: 2, Bps: 7, Pps: 1}},
			expected: `
# HELP tc_qdisc_bps Qdisc byte rate
# TYPE tc_qdisc_bps gauge
tc_qdisc_bps{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="pfifo"} 7
# HELP tc_qdisc_bytes_total Qdisc byte counter
# TYPE tc_qdisc_bytes_total counter
tc_qdisc_bytes_total{handle="1:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="pfifo"} 42
# HELP tc_qdisc_hw_bytes_total Qdisc hardware offloaded byte counter
# TYPE tc_qdisc_hw_bytes_total counter
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col, err := tt.newCol(nil, logger)
			if err != nil {
				t.Fatalf("failed to create collector: %v", err)
			}
			qd := tc.Object{Msg: tc.Msg{Handle: 0x10000, Parent: 0xffffffff}, Attribute: tt.obj}
			adapter := objectCollectorAdapter{col: col, interf: interf, qd: qd}
			names := metricNames(tt.expected)
			if err := testutil.CollectAndCompare(adapter, strings.NewReader(tt.expected), names...); err != nil {
				t.Errorf("unexpected %s metrics:\n%v", tt.sub, err)
			}
		})
	}
}

// metricNames returns the metric names declared by the TYPE lines of an
// exposition text, so only those metrics are compared
func metricNames(exp string) []string {
	var names []string
	for _, l := range strings.Split(exp, "\n") {
		if f := strings.Fields(l); len(f) >= 3 && f[1] == "TYPE" {
			names = append(names, f[2])
		}
	}
	return names
}
