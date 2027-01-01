// Command plot draws micrograd.F as an SVG line chart in plot.svg.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/shivamangina/go-micrograd/micrograd"
)

const (
	xMin, xMax = -5.0, 5.0
	yMin, yMax = 0.0, 100.0

	width, height            = 800.0, 500.0
	left, right, top, bottom = 60.0, 40.0, 60.0, 50.0
)

// px and py convert data coordinates to SVG pixels (SVG's y axis points down).
func px(x float64) float64 {
	return left + (x-xMin)/(xMax-xMin)*(width-left-right)
}

func py(y float64) float64 {
	return height - bottom - (y-yMin)/(yMax-yMin)*(height-top-bottom)
}

func main() {
	show := flag.Bool("show", false, "open the plot in a window (macOS only)")
	flag.Parse()

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g" font-family="system-ui, sans-serif" font-size="13" fill="#666666">`+"\n", width, height, width, height)
	fmt.Fprintln(&b, `<rect width="100%" height="100%" fill="#ffffff"/>`)
	fmt.Fprintf(&b, `<text x="%g" y="32" font-size="18" font-weight="600" fill="#191919">F(x) = 3x² − 4x + 5</text>`+"\n", left)

	// Grid lines and axis labels.
	for y := yMin; y <= yMax; y += 20 {
		fmt.Fprintf(&b, `<line x1="%g" x2="%g" y1="%.1f" y2="%.1f" stroke="#e1e0d9"/>`+"\n", left, width-right, py(y), py(y))
		fmt.Fprintf(&b, `<text x="%g" y="%.1f" text-anchor="end">%g</text>`+"\n", left-10, py(y)+4, y)
	}
	for x := xMin; x <= xMax; x++ {
		fmt.Fprintf(&b, `<text x="%.1f" y="%g" text-anchor="middle">%g</text>`+"\n", px(x), height-bottom+20, x)
	}
	fmt.Fprintf(&b, `<text x="%.1f" y="%g" text-anchor="middle">x</text>`+"\n", (left+width-right)/2, height-8)

	// The box around the plot, with tick marks pointing outwards.
	fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" fill="none" stroke="#191919"/>`+"\n", left, top, width-left-right, height-top-bottom)
	for y := yMin; y <= yMax; y += 20 {
		fmt.Fprintf(&b, `<line x1="%g" x2="%g" y1="%.1f" y2="%.1f" stroke="#191919"/>`+"\n", left-5, left, py(y), py(y))
	}
	for x := xMin; x <= xMax; x++ {
		fmt.Fprintf(&b, `<line x1="%.1f" x2="%.1f" y1="%g" y2="%g" stroke="#191919"/>`+"\n", px(x), px(x), height-bottom, height-bottom+5)
	}

	// The curve: many short segments, so it looks smooth.
	const steps = 200
	var points []string
	for i := 0; i <= steps; i++ {
		x := xMin + (xMax-xMin)*float64(i)/steps
		points = append(points, fmt.Sprintf("%.2f,%.2f", px(x), py(micrograd.F(x))))
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#257de0" stroke-width="2" stroke-linejoin="round"/>`+"\n", strings.Join(points, " "))

	// Mark F(3).
	x := 3.0
	y := micrograd.F(x)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="#257de0" stroke="#ffffff" stroke-width="2"/>`+"\n", px(x), py(y))
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#191919">F(%g) = %g</text>`+"\n", px(x)+12, py(y)+14, x, y)
	fmt.Fprintln(&b, `</svg>`)

	if err := os.WriteFile("plot.svg", []byte(b.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote plot.svg")

	if *show {
		// Quick Look opens a window and waits until it is closed.
		if err := exec.Command("qlmanage", "-p", "plot.svg").Run(); err != nil {
			log.Fatal(err)
		}
	}
}
