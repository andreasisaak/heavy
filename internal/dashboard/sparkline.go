package dashboard

import (
	"math"
	"slices"
	"strings"
)

var blocks = []rune("▁▂▃▄▅▆▇█")

const flatBlock = '▄'

func Sparkline(values []int64) string {
	if len(values) == 0 {
		return ""
	}
	lowest, highest := slices.Min(values), slices.Max(values)
	var line strings.Builder
	for _, value := range values {
		if lowest == highest {
			line.WriteRune(flatBlock)
			continue
		}
		height := math.Round(float64(value-lowest) * float64(len(blocks)-1) / float64(highest-lowest))
		line.WriteRune(blocks[int(height)])
	}
	return line.String()
}
