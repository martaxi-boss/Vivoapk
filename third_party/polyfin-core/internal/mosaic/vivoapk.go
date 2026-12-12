package mosaic

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
)

// Versioned, static customer library artwork, rendered by Polyfin.
const (
	EmblemVivoLive   = "vivoapk-live-v1"
	EmblemVivoMovies = "vivoapk-movies-v1"
	EmblemVivoSeries = "vivoapk-series-v1"
)

func commercialEmblem(name string) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, WideWidth, WideHeight))
	var from, to color.NRGBA
	var title string
	switch name {
	case EmblemVivoLive:
		from, to, title = color.NRGBA{R: 45, G: 202, B: 156, A: 255}, color.NRGBA{R: 57, G: 48, B: 222, A: 255}, "TV AO VIVO"
	case EmblemVivoMovies:
		from, to, title = color.NRGBA{R: 220, G: 44, B: 82, A: 255}, color.NRGBA{R: 250, G: 160, B: 55, A: 255}, "FILMES"
	case EmblemVivoSeries:
		from, to, title = color.NRGBA{R: 146, G: 52, B: 173, A: 255}, color.NRGBA{R: 69, G: 153, B: 220, A: 255}, "SÉRIES"
	}
	for y := range WideHeight {
		for x := range WideWidth {
			t := float64(x)/float64(WideWidth-1)*0.82 + float64(y)/float64(WideHeight-1)*0.18
			if name == EmblemVivoLive {
				t = float64(y) / float64(WideHeight-1)
			}
			at := canvas.PixOffset(x, y)
			canvas.Pix[at] = uint8(float64(from.R)*(1-t) + float64(to.R)*t)
			canvas.Pix[at+1] = uint8(float64(from.G)*(1-t) + float64(to.G)*t)
			canvas.Pix[at+2] = uint8(float64(from.B)*(1-t) + float64(to.B)*t)
			canvas.Pix[at+3] = 255
		}
	}
	white := color.NRGBA{R:255,G:255,B:255,A:255}
	ink := emblemInk{from:white,to:white,x1:1,alpha:255}
	var p pen
	switch name {
	case EmblemVivoLive:
		p.frame(middleX-220,320,middleX+220,610,42,30)
		p.fill(canvas,ink)
		p.stroke(middleX-84,232,middleX,303,25)
		p.stroke(middleX+84,232,middleX,303,25)
		p.fill(canvas,ink)
		p.play(middleX+8,465,135)
		p.fill(canvas,ink)
	case EmblemVivoMovies:
		p.arc(middleX,425,157,189,0,2*math.Pi)
		p.fill(canvas,ink)
		p.play(middleX+8,425,157)
		p.fill(canvas,ink)
	case EmblemVivoSeries:
		p.frame(middleX-202,362,middleX+202,597,15,29)
		p.fill(canvas,ink)
		p.stroke(middleX-200,425,middleX+200,425,25)
		p.stroke(middleX-202,345,middleX+171,238,29)
		p.stroke(middleX-151,316,middleX-96,357,19)
		p.stroke(middleX-18,279,middleX+38,319,19)
		p.stroke(middleX+103,243,middleX+159,282,19)
		p.fill(canvas,ink)
	}
	w := &writer{fonts:NewFonts(""),size:133,faces:map[*sfnt.Font]font.Face{}}
	w.draw(canvas,title,(float64(WideWidth)-w.width(title))/2,842,image.White)
	for _, face := range w.faces {
		if face != nil { _ = face.Close() }
	}
	return canvas
}
