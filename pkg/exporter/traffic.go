package exporter

import (
	"context"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	monthlyTrafficBytesDesc = prometheus.NewDesc(
		"zte_cpe_monthly_traffic_bytes",
		"Mobile WAN traffic bytes since the last monthly statistics reset.",
		[]string{"model", "direction"}, nil,
	)
	monthlyTrafficPacketsDesc = prometheus.NewDesc(
		"zte_cpe_monthly_traffic_packets",
		"Mobile WAN packets since the last monthly statistics reset.",
		[]string{"model", "direction"}, nil,
	)
	monthlyTrafficDroppedPacketsDesc = prometheus.NewDesc(
		"zte_cpe_monthly_traffic_dropped_packets",
		"Mobile WAN dropped packets since the last monthly statistics reset.",
		[]string{"model", "direction"}, nil,
	)
	monthlyTrafficErrorPacketsDesc = prometheus.NewDesc(
		"zte_cpe_monthly_traffic_error_packets",
		"Mobile WAN error packets since the last monthly statistics reset.",
		[]string{"model", "direction"}, nil,
	)
	monthlyConnectedTimeDesc = prometheus.NewDesc(
		"zte_cpe_monthly_connected_time_seconds",
		"Mobile WAN connected time since the last monthly statistics reset.",
		[]string{"model"}, nil,
	)
	monthlyLimitEnabledDesc = prometheus.NewDesc(
		"zte_cpe_monthly_limit_enabled",
		"Whether the monthly traffic limit is enabled (1) or disabled (0).",
		[]string{"model"}, nil,
	)
	monthlyLimitTypeDesc = prometheus.NewDesc(
		"zte_cpe_monthly_limit_type",
		"Monthly traffic limit type (1=connected time, 2=data volume).",
		[]string{"model"}, nil,
	)
	monthlyLimitValueDesc = prometheus.NewDesc(
		"zte_cpe_monthly_limit_value",
		"Monthly limit value: seconds for type=time, router-native units for type=data.",
		[]string{"model", "type"}, nil,
	)
	monthlyLimitAlertPercentDesc = prometheus.NewDesc(
		"zte_cpe_monthly_limit_alert_percent",
		"Monthly traffic limit alert threshold in percent.",
		[]string{"model"}, nil,
	)
	monthlyLimitOverflowDesc = prometheus.NewDesc(
		"zte_cpe_monthly_limit_overflow",
		"Whether the monthly traffic limit has been reached (1) or not (0).",
		[]string{"model"}, nil,
	)
	monthlyLimitDisconnectDesc = prometheus.NewDesc(
		"zte_cpe_monthly_limit_disconnect_enabled",
		"Whether the router disconnects when the monthly traffic limit is reached (1) or not (0).",
		[]string{"model"}, nil,
	)
	monthlyResetEnabledDesc = prometheus.NewDesc(
		"zte_cpe_monthly_reset_enabled",
		"Whether automatic monthly traffic statistics reset is enabled (1) or disabled (0).",
		[]string{"model"}, nil,
	)
	monthlyResetDayDesc = prometheus.NewDesc(
		"zte_cpe_monthly_reset_day",
		"Day of the month on which traffic statistics are automatically reset.",
		[]string{"model"}, nil,
	)

	trafficDescs = []*prometheus.Desc{
		monthlyTrafficBytesDesc,
		monthlyTrafficPacketsDesc,
		monthlyTrafficDroppedPacketsDesc,
		monthlyTrafficErrorPacketsDesc,
		monthlyConnectedTimeDesc,
		monthlyLimitEnabledDesc,
		monthlyLimitTypeDesc,
		monthlyLimitValueDesc,
		monthlyLimitAlertPercentDesc,
		monthlyLimitOverflowDesc,
		monthlyLimitDisconnectDesc,
		monthlyResetEnabledDesc,
		monthlyResetDayDesc,
	}
)

// trafficClient is implemented by G5TS. Keeping it optional means MF289F and
// older G5TS client implementations continue to scrape without traffic data.
type trafficClient interface {
	TrafficStats(ctx context.Context) (g5ts.TrafficStats, error)
	RawTrafficLimit(ctx context.Context) (g5ts.RawTrafficLimit, error)
	TrafficClearDay(ctx context.Context) (g5ts.TrafficClearDay, error)
}

type trafficData struct {
	stats *g5ts.TrafficStats
	limit *g5ts.RawTrafficLimit
	reset *g5ts.TrafficClearDay
}

func (e *Exporter) gatherTrafficData(ctx context.Context, cache *cachedData, check func(string, error)) {
	client, ok := e.client.(trafficClient)
	if !ok {
		return
	}

	data := &trafficData{}
	if stats, err := client.TrafficStats(ctx); err != nil {
		check("TrafficStats", err)
	} else {
		data.stats = &stats
	}
	if limit, err := client.RawTrafficLimit(ctx); err != nil {
		check("RawTrafficLimit", err)
	} else {
		data.limit = &limit
	}
	if reset, err := client.TrafficClearDay(ctx); err != nil {
		check("TrafficClearDay", err)
	} else {
		data.reset = &reset
	}

	if data.stats != nil || data.limit != nil || data.reset != nil {
		cache.traffic = data
	}
}

func (e *Exporter) collectTrafficMetrics(ch chan<- prometheus.Metric, data *trafficData) {
	if data == nil {
		return
	}

	if stats := data.stats; stats != nil {
		e.emitTrafficValue(ch, monthlyConnectedTimeDesc, stats.MonthTime)
		e.emitTrafficDirection(ch, monthlyTrafficBytesDesc, stats.MonthTxBytes, stats.MonthRxBytes)
		e.emitTrafficDirection(ch, monthlyTrafficPacketsDesc, stats.MonthTxPackets, stats.MonthRxPackets)
		e.emitTrafficDirection(ch, monthlyTrafficDroppedPacketsDesc, stats.MonthTxDropPackets, stats.MonthRxDropPackets)
		e.emitTrafficDirection(ch, monthlyTrafficErrorPacketsDesc, stats.MonthTxErrorPackets, stats.MonthRxErrorPackets)
	}

	if limit := data.limit; limit != nil {
		if limit.Enable != nil {
			ch <- prometheus.MustNewConstMetric(monthlyLimitEnabledDesc, prometheus.GaugeValue, boolToFloat(*limit.Enable), e.model)
		}
		if limit.LimitType != nil {
			ch <- prometheus.MustNewConstMetric(monthlyLimitTypeDesc, prometheus.GaugeValue, float64(*limit.LimitType), e.model)
		}
		if limit.Value != nil {
			limitType := "data"
			if limit.LimitType != nil && *limit.LimitType == int64(g5ts.TrafficLimitTime) {
				limitType = "time"
			}
			ch <- prometheus.MustNewConstMetric(monthlyLimitValueDesc, prometheus.GaugeValue, float64(*limit.Value), e.model, limitType)
		}
		if limit.Ratio != nil {
			ch <- prometheus.MustNewConstMetric(monthlyLimitAlertPercentDesc, prometheus.GaugeValue, float64(*limit.Ratio), e.model)
		}
		if limit.Overflow != nil {
			ch <- prometheus.MustNewConstMetric(monthlyLimitOverflowDesc, prometheus.GaugeValue, boolToFloat(*limit.Overflow), e.model)
		}
		if limit.FluxLimitedDisconnect != nil {
			ch <- prometheus.MustNewConstMetric(monthlyLimitDisconnectDesc, prometheus.GaugeValue, boolToFloat(*limit.FluxLimitedDisconnect), e.model)
		}
	}

	if reset := data.reset; reset != nil {
		if reset.Enable != nil {
			ch <- prometheus.MustNewConstMetric(monthlyResetEnabledDesc, prometheus.GaugeValue, boolToFloat(*reset.Enable), e.model)
		}
		if reset.ClearDay != nil {
			ch <- prometheus.MustNewConstMetric(monthlyResetDayDesc, prometheus.GaugeValue, float64(*reset.ClearDay), e.model)
		}
	}
}

func (e *Exporter) emitTrafficDirection(ch chan<- prometheus.Metric, desc *prometheus.Desc, tx, rx *uint64) {
	e.emitTrafficValue(ch, desc, tx, "tx")
	e.emitTrafficValue(ch, desc, rx, "rx")
}

func (e *Exporter) emitTrafficValue(ch chan<- prometheus.Metric, desc *prometheus.Desc, value *uint64, labels ...string) {
	if value == nil {
		return
	}
	labels = append([]string{e.model}, labels...)
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, float64(*value), labels...)
}
