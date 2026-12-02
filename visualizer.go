package period

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// Block is one named visualizer row. A Collection with one element is a period.
type Block struct {
	Name    string
	Periods Collection
}

// Visualize draws ordered period and collection rows with width columns.
// Empty input is empty output. A point in an otherwise zero-length range uses '='.
func Visualize(width int, blocks ...Block) (string, error) {
	if width <= 0 {
		return "", fmt.Errorf("period: visualizer width must be positive")
	}
	var all Collection
	labelWidth := 0
	for _, block := range blocks {
		all = append(all, block.Periods...)
		labelWidth = max(labelWidth, utf8.RuneCountInString(block.Name))
	}
	if len(blocks) == 0 {
		return "", nil
	}
	bounds, err := all.Boundaries()
	if err != nil {
		return "", err
	}
	lines := make([]string, 0, len(blocks))
	for _, block := range blocks {
		row := make([]bool, width)
		for _, p := range block.Periods {
			if bounds == nil {
				continue
			}
			length := float64(bounds.end.Unix() - bounds.start.Unix())
			start, end := 0, 1
			if length != 0 {
				start = int(math.Floor(float64(p.start.Unix()-bounds.start.Unix()) * float64(width) / length))
				end = int(math.Ceil(float64(p.end.Unix()-bounds.start.Unix()) * float64(width) / length))
			}
			for i := max(0, start); i < min(width, end); i++ {
				row[i] = true
			}
		}
		bar := make([]byte, width)
		for i, active := range row {
			prev, next := i > 0 && row[i-1], i+1 < width && row[i+1]
			switch {
			case !active:
				bar[i] = ' '
			case !prev && next:
				bar[i] = '['
			case prev && !next:
				bar[i] = ']'
			default:
				bar[i] = '='
			}
		}
		lines = append(lines, block.Name+strings.Repeat(" ", labelWidth-utf8.RuneCountInString(block.Name))+"    "+string(bar))
	}
	return strings.Join(lines, "\n"), nil
}
