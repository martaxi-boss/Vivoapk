package mosaic

import "testing"

func TestVivoAPKCommercialEmblems(t *testing.T) {
	for _,name := range []string{EmblemVivoLive,EmblemVivoMovies,EmblemVivoSeries} {
		img:=DrawEmblem(name)
		if img.Bounds().Dx()!=WideWidth || img.Bounds().Dy()!=WideHeight { t.Fatal("wrong native tile size",name) }
		top,bottom:=img.RGBAAt(0,0),img.RGBAAt(WideWidth-1,WideHeight-1)
		if top==bottom || top.A!=255 || bottom.A!=255 { t.Fatal("missing opaque gradient",name) }
		var icon,label bool
		for y:=210;y<880;y+=3 {
			for x:=350;x<WideWidth-350;x+=3 {
				p:=img.RGBAAt(x,y)
				if p.R>248 && p.G>248 && p.B>248 {
					if y<630 { icon=true }
					if y>690 { label=true }
				}
			}
		}
		if !icon || !label { t.Fatal("missing icon or label",name) }
	}
}
