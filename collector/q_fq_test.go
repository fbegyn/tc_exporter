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

func TestFqCollector(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	col, err := tcexporter.NewFqCollector(nil, logger)
	if err != nil {
		t.Fatalf("failed to create fq collector: %v", err)
	}

	qd := tc.Object{
		Msg: tc.Msg{Handle: 0x80010000, Parent: 0xffffffff},
		Attribute: tc.Attribute{
			Kind: "fq",
			XStats: &tc.XStats{Fq: &tc.FqQdStats{
				TimeNextDelayedFlow: 12345,
				UnthrottleLatencyNs: 250,
				BandDrops:           [3]uint64{1, 2, 3},
				BandPktCount:        [3]uint32{10, 0, 30},
			}},
		},
	}
	interf := rtnetlink.LinkMessage{Index: 3, Attributes: &rtnetlink.LinkAttributes{Name: "eth0"}}

	expected := `
# HELP tc_fq_band_drops_total FQ drops per priority band
# TYPE tc_fq_band_drops_total counter
tc_fq_band_drops_total{band="0",handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 1
tc_fq_band_drops_total{band="1",handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 2
tc_fq_band_drops_total{band="2",handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 3
# HELP tc_fq_band_packets FQ packets queued per priority band
# TYPE tc_fq_band_packets gauge
tc_fq_band_packets{band="0",handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 10
tc_fq_band_packets{band="1",handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 0
tc_fq_band_packets{band="2",handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 30
# HELP tc_fq_time_next_delayed_flow FQ time nexted delayed flow
# TYPE tc_fq_time_next_delayed_flow gauge
tc_fq_time_next_delayed_flow{handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 12345
# HELP tc_fq_unthrottled_latency_ns FQ unthrottled latency in ns
# TYPE tc_fq_unthrottled_latency_ns gauge
tc_fq_unthrottled_latency_ns{handle="8001:0",host="host",link="eth0",linkindex="3",netns="default",parent="ffff:ffff",type="fq"} 250
`
	adapter := objectCollectorAdapter{col: col, interf: interf, qd: qd}
	if err := testutil.CollectAndCompare(adapter, strings.NewReader(expected), metricNames(expected)...); err != nil {
		t.Errorf("unexpected fq metrics:\n%v", err)
	}
}
