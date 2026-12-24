package api

import (
	"fmt"
	"html/template"
	"strings"
)

// The name of an API is set as wide as its page allows and stands on the lower edge of
// the colour field. Names run from "OCR" to "Brand, stock and asset logos", so the line
// breaks, the width of the letters and the size are worked out here from the font's own
// advance widths. The page then needs no script for it, and nothing moves while loading.

// anekWidths holds the advance widths of Anek Latin at weight 800, in thousandths of an
// em, for the characters from space to ~, at font-stretch 75%, 100% and 125%. Between
// those the font is linear. Measured in Chrome from webfonts/anek-latin.woff2; measure
// again if that file changes.
var anekWidths = [3][95]int{
	{141, 220, 349, 460, 360, 601, 527, 179, 259, 259, 327, 367, 199, 284, 200, 306, 453, 298, 354, 356, 426, 390, 424, 353, 417, 424, 204, 204, 367, 368, 367, 299,
		680, 432, 434, 337, 452, 366, 346, 431, 470, 234, 285, 448, 338, 617, 496, 456, 433, 459, 439, 360, 383, 463, 439, 649, 421, 415, 373, 264, 306, 264, 340, 308,
		306, 399, 433, 321, 433, 403, 291, 405, 437, 221, 224, 423, 222, 640, 437, 422, 433, 433, 296, 331, 292, 437, 405, 612, 403, 405, 343, 288, 222, 288, 431},
	{202, 268, 431, 594, 547, 798, 689, 221, 338, 338, 402, 514, 245, 368, 254, 473, 625, 379, 506, 520, 588, 557, 594, 504, 593, 594, 259, 259, 514, 520, 514, 467,
		861, 638, 620, 526, 633, 554, 528, 641, 665, 286, 419, 617, 515, 813, 665, 647, 602, 647, 615, 547, 571, 655, 623, 875, 614, 599, 547, 325, 473, 325, 467, 438,
		365, 539, 576, 452, 576, 541, 388, 537, 578, 269, 275, 560, 269, 866, 578, 556, 576, 576, 405, 475, 410, 578, 537, 795, 546, 538, 483, 352, 269, 352, 557},
	{263, 316, 513, 728, 734, 996, 852, 262, 416, 416, 476, 661, 291, 451, 307, 639, 796, 459, 658, 684, 750, 725, 763, 657, 769, 763, 312, 312, 661, 671, 661, 635,
		1042, 843, 806, 730, 827, 742, 711, 844, 859, 337, 541, 786, 676, 1009, 859, 867, 770, 867, 792, 734, 759, 846, 807, 1100, 806, 781, 721, 386, 639, 386, 594, 568,
		423, 672, 743, 606, 743, 678, 485, 669, 720, 316, 327, 698, 317, 1086, 720, 713, 743, 743, 504, 620, 527, 720, 669, 977, 688, 670, 623, 416, 314, 416, 683},
}

// anekWidth is the width of text in ems at a font-stretch between 75 and 125. Kerning
// only ever makes it a little narrower.
func anekWidth(text string, stretch int) float64 {
	low, part := 0, float64(stretch-75)/25
	if stretch > 100 {
		low, part = 1, float64(stretch-100)/25
	}
	total := 0.0
	for _, r := range text {
		if r < ' ' || r > '~' {
			r = 'm' // no such name today; a wide letter keeps the guess safe
		}
		from, to := float64(anekWidths[low][r-' ']), float64(anekWidths[low+1][r-' '])
		total += from + (to-from)*part
	}
	return total / 1000
}

func widestLine(lines []string, stretch int) float64 {
	widest := 0.0
	for _, line := range lines {
		widest = max(widest, anekWidth(line, stretch))
	}
	return widest
}

// breakWords puts words on count lines so that the longest line is as short as it can be.
func breakWords(words []string, count int) []string {
	if count == 1 || len(words) == 1 {
		return []string{strings.Join(words, " ")}
	}
	var best []string
	for first := 1; first <= len(words)-count+1; first++ {
		lines := append([]string{strings.Join(words[:first], " ")}, breakWords(words[first:], count-1)...)
		if best == nil || widestLine(lines, 75) < widestLine(best, 75) {
			best = lines
		}
	}
	return best
}

// titleLayout is a name broken into lines, with the letter width to use and how many ems
// fit across the page: the font size is the page's width divided by Ems.
type titleLayout struct {
	Lines   []string
	Stretch int
	Ems     float64
	Tail    bool // the last line has letters that reach below the edge
}

// fitTitle breaks a name into the fewest lines that keep it large: a line may be at most
// widest ems long at the narrowest letters. fewest is, for each number of lines, how few
// ems the page's width may be, which keeps a short name from filling the screen.
func fitTitle(name string, widest float64, fewest []float64) titleLayout {
	words := strings.Fields(name)
	var layout titleLayout
	for count := 1; count <= min(len(fewest), len(words)); count++ {
		layout.Lines = breakWords(words, count)
		layout.Ems = max(widestLine(layout.Lines, 75), fewest[count-1])
		if widestLine(layout.Lines, 75) <= widest {
			break
		}
	}
	layout.Stretch = 75
	for layout.Stretch < 125 && widestLine(layout.Lines, layout.Stretch+1) <= layout.Ems {
		layout.Stretch++
	}
	layout.Tail = strings.ContainsAny(layout.Lines[len(layout.Lines)-1], "gjpqy,()")
	return layout
}

func (l titleLayout) css(prefix string) string {
	tail := 0.0
	if l.Tail {
		tail = 0.2
	}
	return fmt.Sprintf("--%sw:%.3f;--%ss:%d%%;--%sl:%d;--%st:%.1f", prefix, l.Ems+0.005, prefix, l.Stretch, prefix, len(l.Lines), prefix, tail)
}

// mastTitle is a name laid out twice, for wide screens and for phones. HTML holds the
// name with the line breaks of both; the styles show the right ones.
type mastTitle struct {
	HTML  template.HTML
	Style template.CSS
}

func layTitle(name string) mastTitle {
	wide := fitTitle(name, 10.4, []float64{4.7, 7.4})
	narrow := fitTitle(name, 5.4, []float64{2.4, 3.3, 4.2})
	words := strings.Fields(name)
	breaks := func(lines []string) map[int]bool {
		after, at := map[int]bool{}, 0
		for _, line := range lines[:len(lines)-1] {
			at += len(strings.Fields(line))
			after[at] = true
		}
		return after
	}
	inWide, inNarrow := breaks(wide.Lines), breaks(narrow.Lines)
	var out strings.Builder
	for i, word := range words {
		if i > 0 {
			out.WriteString(" ")
			switch {
			case inWide[i] && inNarrow[i]:
				out.WriteString("<br>")
			case inWide[i]:
				out.WriteString(`<br class="on-wide">`)
			case inNarrow[i]:
				out.WriteString(`<br class="on-narrow">`)
			}
		}
		out.WriteString(template.HTMLEscapeString(word))
	}
	// The space beside the first letter, so that its edge meets the edge of the text above.
	bearing := "0.045"
	switch {
	case strings.ContainsAny(name[:1], "ATVWY"):
		bearing = "0.01"
	case strings.ContainsAny(name[:1], "CGOQS"):
		bearing = "0.03"
	}
	return mastTitle{HTML: template.HTML(out.String()), Style: template.CSS(wide.css("") + ";" + narrow.css("n") + ";--b:" + bearing)}
}
