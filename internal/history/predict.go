package history

import "sort"

const predictionRecords = 5

func Predict(directory, command, label, checkout string) (peak int64, known bool, err error) {
	records, err := Read(directory)
	if err != nil {
		return 0, false, err
	}
	if peak, known = peakOfTheCommand(records, command, checkout); known {
		return peak, true, nil
	}
	peak, known = peakOfANewCommandByItsLabel(records, label, checkout)
	return peak, known, nil
}

func peakOfTheCommand(records []Record, command, checkout string) (peak int64, known bool) {
	return highest(records, func(current Record) bool { return current.Command == command && current.Checkout == checkout })
}

func peakOfANewCommandByItsLabel(records []Record, label, checkout string) (peak int64, known bool) {
	return highest(records, func(current Record) bool { return current.Label == label && current.Checkout == checkout })
}

func highest(records []Record, matches func(Record) bool) (peak int64, known bool) {
	var matching []Record
	for _, current := range records {
		if matches(current) && current.PeakRSSBytes > 0 {
			matching = append(matching, current)
		}
	}
	sort.SliceStable(matching, func(left, right int) bool { return matching[left].Ended < matching[right].Ended })
	if len(matching) > predictionRecords {
		matching = matching[len(matching)-predictionRecords:]
	}
	for _, current := range matching {
		peak = max(peak, current.PeakRSSBytes)
	}
	return peak, len(matching) > 0
}
