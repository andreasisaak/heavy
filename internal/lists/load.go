package lists

import "encoding/json"

type Load struct {
	MaxParallel          *int
	ReserveBytes         int64
	VMPressureBytes      int64
	VMRecoveredBytes     int64
	HostPressurePercent  int
	HostRecoveredPercent int
	LoadPerCore          float64
	SwapBytesPer2s       int64
	UnpredictedPeakBytes int64
}

const defaultMaxParallel = 3

func (l Load) ParallelLimit() int {
	if l.MaxParallel == nil {
		return defaultMaxParallel
	}
	return *l.MaxParallel
}

func DefaultLoad() Load {
	return Load{
		ReserveBytes:         2 << 30,
		VMPressureBytes:      3 << 29,
		VMRecoveredBytes:     5 << 29,
		HostPressurePercent:  10,
		HostRecoveredPercent: 20,
		LoadPerCore:          0.8,
		SwapBytesPer2s:       4 << 20,
	}
}

func decodeLoad(raw json.RawMessage, n *notes) Load {
	load := DefaultLoad()
	fields, isObject := decodeObject(raw)
	if !isObject {
		n.unusable("load", raw, "an object", "heavy uses the default thresholds")
		return load
	}
	percents := map[string]*int{"host_pressure_percent": &load.HostPressurePercent, "host_recovered_percent": &load.HostRecoveredPercent}
	sizes := map[string]*int64{"reserve_bytes": &load.ReserveBytes, "vm_pressure_bytes": &load.VMPressureBytes, "vm_recovered_bytes": &load.VMRecoveredBytes,
		"swap_bytes_per_2s": &load.SwapBytesPer2s, "unpredicted_peak_bytes": &load.UnpredictedPeakBytes}
	for _, key := range sortedKeys(fields) {
		value := fields[key]
		var whole int64
		var number float64
		isWhole := !isNull(value) && json.Unmarshal(value, &whole) == nil
		switch {
		case key == "max_parallel" && isWhole && whole >= 1:
			named := int(whole)
			load.MaxParallel = &named
		case key == "max_parallel":
			n.unusable("load."+key, value, "a whole number from 1", "heavy uses its default")
		case percents[key] != nil && isWhole && whole >= 0 && whole <= 100:
			*percents[key] = int(whole)
		case percents[key] != nil:
			n.unusable("load."+key, value, "a whole number from 0 to 100", "heavy uses its default")
		case sizes[key] != nil && isWhole && whole >= 0:
			*sizes[key] = whole
		case sizes[key] != nil:
			n.unusable("load."+key, value, "whole bytes from 0", "heavy uses its default")
		case key == "load_per_core" && !isNull(value) && json.Unmarshal(value, &number) == nil && number >= 0:
			load.LoadPerCore = number
		case key == "load_per_core":
			n.unusable("load."+key, value, "a number from 0", "heavy uses its default")
		default:
			n.unknown("load." + key)
		}
	}
	return load
}
