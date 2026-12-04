package tccollector

import (
	"fmt"
	"os"

	"github.com/florianl/go-tc"
	"github.com/jsimonetti/rtnetlink"
	"github.com/mdlayher/netlink"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/sys/unix"
)

// HandleStr is a simple helper function that construct human readable handles
func HandleStr(handle uint32) (uint32, uint32) {
	return ((handle & 0xffff0000) >> 16), (handle & 0x0000ffff)
}

// HandleStr is a simple helper function that construct human readable handles
func FmtHandleStr(handle uint32) string {
	return fmt.Sprintf("%d:%d", ((handle & 0xffff0000) >> 16), (handle & 0x0000ffff))
}

// GetNetlinkConn gets a rtnetlink connection for the specified network namespace
func GetNetlinkConn(ns string) (con *rtnetlink.Conn, err error) {
	if ns == "default" {
		con, err = rtnetlink.Dial(nil)
		if err != nil {
			return nil, err
		}
	} else {
		f, err := os.Open("/var/run/netns/" + ns)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		con, err = rtnetlink.Dial(&netlink.Config{
			NetNS: int(f.Fd()),
		})
		if err != nil {
			return nil, err
		}
	}
	return
}

// GetTcConn gets a TC connection for the specifed network namespace
func GetTcConn(ns string) (sock *tc.Tc, err error) {
	if ns == "default" {
		sock, err = tc.Open(&tc.Config{})
		if err != nil {
			return nil, err
		}
	} else {
		f, err := os.Open("/var/run/netns/" + ns)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		sock, err = tc.Open(&tc.Config{
			NetNS: int(f.Fd()),
		})
		if err != nil {
			return nil, err
		}
	}
	return
}

// getQdiscs fetches all qdiscs for a pecified interface in the netns
func getQdiscs(devid uint32, ns string) ([]tc.Object, error) {
	sock, err := GetTcConn(ns)
	if err != nil {
		return nil, err
	}
	defer sock.Close()
	qdiscs, err := sock.Qdisc().Get()
	if err != nil {
		return nil, err
	}
	var qd []tc.Object
	for _, qdisc := range qdiscs {
		if qdisc.Ifindex == devid {
			qd = append(qd, qdisc)
		}
	}
	return qd, nil
}

// getQdiscs fetches all qdiscs for a pecified interface in the netns
func getClasses(devid uint32, ns string) ([]tc.Object, error) {
	sock, err := GetTcConn(ns)
	if err != nil {
		return nil, err
	}
	defer sock.Close()

	classes, err := sock.Class().Get(&tc.Msg{
		Family:  unix.AF_UNSPEC,
		Info:    0,
		Handle:  tc.HandleRoot,
		Ifindex: devid,
	})
	if err != nil {
		return nil, err
	}
	var cl []tc.Object
	for _, class := range classes {
		if class.Ifindex == devid {
			cl = append(cl, class)
		}
	}
	return cl, nil
}

// getQdiscs fetches all qdiscs for a pecified interface in the netns
func getFilters(devid uint32, ns string) ([]tc.Object, error) {
	sock, err := GetTcConn(ns)
	if err != nil {
		return nil, err
	}
	defer sock.Close()

	filters, err := sock.Filter().Get(&tc.Msg{
		Family:  unix.AF_UNSPEC,
		Info:    0,
		Handle:  tc.HandleRoot,
		Ifindex: devid,
	})
	if err != nil {
		return nil, err
	}
	var fl []tc.Object
	for _, filter := range filters {
		if filter.Ifindex == devid {
			fl = append(fl, filter)
		}
	}

	return fl, nil
}

// stats holds the descriptions of the generic statistics (TCA_STATS and
// TCA_STATS2) the kernel reports for every qdisc and class
type stats struct {
	bytes      *prometheus.Desc
	packets    *prometheus.Desc
	drops      *prometheus.Desc
	overlimits *prometheus.Desc
	bps        *prometheus.Desc
	pps        *prometheus.Desc
	qlen       *prometheus.Desc
	backlog    *prometheus.Desc
	requeues   *prometheus.Desc
	hwBytes    *prometheus.Desc
	hwPackets  *prometheus.Desc
}

// newStats builds the generic statistic descriptions for the given subsystem
// (qdisc or class), title is used as prefix for the help text
func newStats(subsystem, title string, labels []string) stats {
	desc := func(name, help string) *prometheus.Desc {
		return prometheus.NewDesc(
			prometheus.BuildFQName(namespace, subsystem, name),
			title+" "+help,
			labels, nil,
		)
	}
	return stats{
		bytes:      desc("bytes_total", "byte counter"),
		packets:    desc("packets_total", "packet counter"),
		drops:      desc("drops_total", "queue drops"),
		overlimits: desc("overlimits_total", "queue overlimits"),
		bps:        desc("bps", "byte rate"),
		pps:        desc("pps", "packet rate"),
		qlen:       desc("qlen_total", "queue length"),
		backlog:    desc("backlog_total", "queue backlog"),
		requeues:   desc("requeues_total", "queue requeues"),
		hwBytes:    desc("hw_bytes_total", "hardware offloaded byte counter"),
		hwPackets:  desc("hw_packets_total", "hardware offloaded packet counter"),
	}
}

func (s stats) describe(ch chan<- *prometheus.Desc) {
	for _, d := range []*prometheus.Desc{
		s.bytes, s.packets, s.drops, s.overlimits, s.bps, s.pps,
		s.qlen, s.backlog, s.requeues, s.hwBytes, s.hwPackets,
	} {
		ch <- d
	}
}

// objectLabels returns the label values shared by all metrics of a tc object
func objectLabels(host, ns string, interf rtnetlink.LinkMessage, obj tc.Object) []string {
	handleMaj, handleMin := HandleStr(obj.Handle)
	parentMaj, parentMin := HandleStr(obj.Parent)
	return []string{
		host,
		ns,
		fmt.Sprintf("%d", interf.Index),
		interf.Attributes.Name,
		obj.Kind,
		fmt.Sprintf("%x:%x", handleMaj, handleMin),
		fmt.Sprintf("%x:%x", parentMaj, parentMin),
	}
}

// collect emits the generic statistics of a tc object. The TCA_STATS2 values
// are preferred, the legacy TCA_STATS struct is used as a fallback. The rate
// is taken from the 64 bit rate estimator when present.
func (s stats) collect(ch chan<- prometheus.Metric, obj tc.Object, labels []string) {
	st, st2 := obj.Stats, obj.Stats2
	if st == nil && st2 == nil {
		return
	}
	emit := func(desc *prometheus.Desc, vt prometheus.ValueType, v float64) {
		ch <- prometheus.MustNewConstMetric(desc, vt, v, labels...)
	}

	var basic *tc.GenBasic
	var queue *tc.GenQueue
	if st2 != nil {
		basic, queue = st2.Basic, st2.Queue
	}

	switch {
	case basic != nil:
		emit(s.bytes, prometheus.CounterValue, float64(basic.Bytes))
		emit(s.packets, prometheus.CounterValue, float64(basic.Packets))
	case st != nil:
		emit(s.bytes, prometheus.CounterValue, float64(st.Bytes))
		emit(s.packets, prometheus.CounterValue, float64(st.Packets))
	}

	switch {
	case queue != nil:
		emit(s.drops, prometheus.CounterValue, float64(queue.Drops))
		emit(s.overlimits, prometheus.CounterValue, float64(queue.Overlimits))
		emit(s.qlen, prometheus.GaugeValue, float64(queue.QueueLen))
		emit(s.backlog, prometheus.GaugeValue, float64(queue.Backlog))
		emit(s.requeues, prometheus.CounterValue, float64(queue.Requeues))
	case st != nil:
		emit(s.drops, prometheus.CounterValue, float64(st.Drops))
		emit(s.overlimits, prometheus.CounterValue, float64(st.Overlimits))
		emit(s.qlen, prometheus.GaugeValue, float64(st.Qlen))
		emit(s.backlog, prometheus.GaugeValue, float64(st.Backlog))
	}

	switch {
	case st2 != nil && st2.RateEst64 != nil:
		emit(s.bps, prometheus.GaugeValue, float64(st2.RateEst64.BytePerSecond))
		emit(s.pps, prometheus.GaugeValue, float64(st2.RateEst64.PacketPerSecond))
	case st2 != nil && st2.RateEst != nil:
		emit(s.bps, prometheus.GaugeValue, float64(st2.RateEst.BytePerSecond))
		emit(s.pps, prometheus.GaugeValue, float64(st2.RateEst.PacketPerSecond))
	case st != nil:
		emit(s.bps, prometheus.GaugeValue, float64(st.Bps))
		emit(s.pps, prometheus.GaugeValue, float64(st.Pps))
	}

	if st2 != nil && st2.BasicHw != nil {
		emit(s.hwBytes, prometheus.CounterValue, float64(st2.BasicHw.Bytes))
		emit(s.hwPackets, prometheus.CounterValue, float64(st2.BasicHw.Packets))
	}
}
