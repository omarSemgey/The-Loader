package gui

import (
	"math"

	"github.com/diamondburned/gotk4/pkg/cairo"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

type graphPoint struct {
	x, y float64
}

func newSpeedGraph(w *mainWindow) *gtk.DrawingArea {
	area := gtk.NewDrawingArea()
	area.SetContentWidth(180)
	area.SetContentHeight(graphHeight)
	area.SetHExpand(true)
	area.AddCSSClass("speed-graph")
	area.SetTooltipText("Download speed history")

	area.SetDrawFunc(func(
		area *gtk.DrawingArea,
		cr *cairo.Context,
		width, height int,
	) {
		drawSpeedGraph(area, cr, width, height, w.history, w.graphScale)
	})

	return area
}

func drawSpeedGraph(
	area *gtk.DrawingArea,
	cr *cairo.Context,
	width, height int,
	history []int64,
	scale float64,
) {
	if width < 2 || height < 2 || len(history) < 2 {
		return
	}

	color := area.StyleContext().Color()
	if color == nil {
		return
	}

	if scale < 1 {
		scale = 1
	}

	const horizontalInset = 2.0
	const verticalInset = 4.0

	left := horizontalInset
	right := float64(width) - horizontalInset
	top := verticalInset
	bottom := float64(height) - verticalInset

	plotWidth := right - left
	plotHeight := bottom - top

	points := make([]graphPoint, len(history))

	for i, speed := range history {
		x := left + float64(i)/float64(len(history)-1)*plotWidth

		ratio := math.Max(0, math.Min(float64(speed)/scale, 1))
		y := bottom - ratio*plotHeight

		points[i] = graphPoint{x: x, y: y}
	}

	red := float64(color.Red())
	green := float64(color.Green())
	blue := float64(color.Blue())

	cr.MoveTo(points[0].x, bottom)
	cr.LineTo(points[0].x, points[0].y)
	appendSmoothCurve(cr, points)
	cr.LineTo(points[len(points)-1].x, bottom)
	cr.ClosePath()

	cr.SetSourceRGBA(red, green, blue, 0.13)
	cr.Fill()

	cr.NewPath()
	cr.MoveTo(points[0].x, points[0].y)
	appendSmoothCurve(cr, points)

	cr.SetSourceRGBA(red, green, blue, 0.95)
	cr.SetLineWidth(2)
	cr.SetLineCap(cairo.LineCapRound)
	cr.SetLineJoin(cairo.LineJoinRound)
	cr.Stroke()

	last := points[len(points)-1]

	cr.NewPath()
	cr.Arc(last.x, last.y, 2.2, 0, 2*math.Pi)
	cr.SetSourceRGBA(red, green, blue, 1)
	cr.Fill()
}

func appendSmoothCurve(cr *cairo.Context, points []graphPoint) {
	for i := 0; i < len(points)-1; i++ {
		p0 := points[max(i-1, 0)]
		p1 := points[i]
		p2 := points[i+1]
		p3 := points[min(i+2, len(points)-1)]

		cr.CurveTo(
			p1.x+(p2.x-p0.x)/6,
			p1.y+(p2.y-p0.y)/6,
			p2.x-(p3.x-p1.x)/6,
			p2.y-(p3.y-p1.y)/6,
			p2.x,
			p2.y,
		)
	}
}
