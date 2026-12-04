# TC exporter

[![builds.sr.ht status](https://builds.sr.ht/~fbegyn/tc_exporter.svg)](https://builds.sr.ht/~fbegyn/tc_exporter?) [![Go Report Card](https://goreportcard.com/badge/github.com/fbegyn/tc_exporter)](https://goreportcard.com/report/github.com/fbegyn/tc_exporter)

`tc_exporter` is an Prometheus exporter that is capable of exporting statisctics from `tc`
through the netlink library.

It was created from the need of being capable of monitoring the TC statistics that can be seen when
running `tc -s` in a modern way.

## config.toml

It is possible to configure the exporter through a `config.toml` with the following
structure and keys

* `listen-address`: specifies the address on which the exporter will be running
* `log-level`: specifies the log level. One of `debug`, `info`, `warn`, `error`.
* `[netns.<netns name>]`: Map that specifies which network namespaces to monitor by name
  * `interfaces`: string array with the names of the interfaces that should be exported
* `[collector]`: enable or disable individual collectors by name. Keys use the
  same names as the equivalent `--collector.<name>` CLI flags
  (e.g. `qdisc`, `class`, `fq_codel`, `htb_qdisc`, `htb_class`, `hfsc_qdisc`,
  `hfsc_class`, `service_curve`, `cake`, `cbq`, `choke`, `codel`, `fq`, `pie`, `red`,
  `sfb`, `sfq`).
  * `disable-defaults`: when true, disables every collector that isn't
    explicitly enabled (equivalent to `--collector.disable-defaults`).

CLI flags always win over the values in the config file. Unknown keys in the
`[collector]` section are logged at WARN level and otherwise ignored.

```
listen-address = ":9704"
log-level = "info"

[netns.default]
interfaces = ['dummy','eno1']

[netns.netns01]
interfaces = ['dummy01']

[collector]
disable-defaults = false
fq_codel = true
htb_qdisc = true
htb_class = true
```

## Metrics

The `qdisc` and `class` collectors export the generic statistics of every
qdisc and class as `tc_{qdisc,class}_*`:

* `bytes_total`, `packets_total`, `drops_total`, `overlimits_total`,
  `requeues_total` (counters)
* `qlen_total`, `backlog_total` (gauges)
* `bps`, `pps` (gauges): taken from the kernel's 64-bit rate estimator when
  available, then the 32-bit rate estimator, then the legacy stats.
* `hw_bytes_total`, `hw_packets_total` (counters): hardware-offloaded traffic,
  only exported when the driver reports it.

The qdisc-specific collectors (`cake`, `fq`, `fq_codel`, ...) export each
qdisc's extended statistics (`XStats`). Per-tin (`cake`) and per-band (`fq`)
statistics carry an extra `tin`/`band` label.

### Breaking changes

* `tc_class_requeque_total` was renamed to `tc_class_requeues_total`.
* `tc_{qdisc,class}_qlen_total` and `tc_{qdisc,class}_backlog_total` are now
  exported as gauges instead of counters.
* `tc_fq_time_next_delayed_flow` is now exported as a gauge instead of a counter.
