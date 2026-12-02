package components

import (
	"github.com/egoist/mygo/ui"
)

var (
	LatencyGood = ui.Hex("#5fd48a")
	LatencyFair = ui.Hex("#f2c14e")
	LatencyPoor = ui.Hex("#ff7a7a")
)

func LatencyColor(ms int) ui.Color {
	switch {
	case ms <= 80:
		return LatencyGood
	case ms <= 200:
		return LatencyFair
	}
	return LatencyPoor
}

func Transfer(bytesPerSecond float64) string {
	switch {
	case bytesPerSecond <= 0:
		return "0.0MB"
	case bytesPerSecond >= 1<<30:
		return trim1(bytesPerSecond/(1<<30)) + "GB"
	case bytesPerSecond >= 1<<20:
		return trim1(bytesPerSecond/(1<<20)) + "MB"
	}
	return trim1(bytesPerSecond/(1<<10)) + "KB"
}

func Fixed1(v float64) string {
	whole := int64(v)
	tenth := int64((v-float64(whole))*10 + 0.5)
	if tenth >= 10 {
		return Itoa(int(whole)+1) + ".0"
	}
	return Itoa(int(whole)) + "." + Itoa(int(tenth))
}

func trim1(v float64) string {
	whole := int64(v)
	tenth := int64((v-float64(whole))*10 + 0.5)
	if tenth >= 10 {
		return Itoa(int(whole)+1) + ".0"
	}
	return Itoa(int(whole)) + "." + Itoa(int(tenth))
}

func ServerMOTD(motd string) string {
	if motd == "" {
		return "离线"
	}
	return motd
}
