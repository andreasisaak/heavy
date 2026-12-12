package main

import (
	"fmt"
	"io"

	"github.com/andreasisaak/heavy/internal/lists"
)

func unpredictedPeak(notes io.Writer) int64 {
	path, err := lists.PersonalPath()
	if err != nil {
		fmt.Fprintln(notes, err)
		return 0
	}
	personal := lists.LoadPersonal(path)
	for _, warning := range personal.Warnings {
		fmt.Fprintln(notes, warning)
	}
	return personal.Load.UnpredictedPeakBytes
}
