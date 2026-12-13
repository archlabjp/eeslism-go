package eeslism

import (
	"fmt"
	"strconv"
)

/*
building_geometry_format.go (日影計算の幾何の InputDocument → 入力テキスト)

parseDivid・parseCoordnt(rmpdata)・parseObs・parseTree・parsePolygon・parseShdschtb の逆。
書いたテキストをパースすると同じ DTO に戻る(C版も同じ値で読む)。種類・形状ごとに書けるキーだけを
書く(書けない値は Validate が unsupported にする)。数値は指数表記を使わない最短の10進表記。
*/

// formatGeometry は日影計算の幾何のセクションを書く。
func formatGeometry(t *textWriter, sec *InputSection) error {
	f := &sysFormatter{t: t}
	t.raw(sec.Name + "\n")
	switch sec.Name {
	case "DIVID":
		var k []string
		if d := sec.Divid; d != nil {
			if d.WallDivision != nil {
				k = append(k, "DE", fmtF(*d.WallDivision))
			}
			if d.MonteCarloRays != nil {
				k = append(k, "MONT", strconv.Itoa(*d.MonteCarloRays))
			}
		}
		// parseDivid は最初の `;` までの1行だけを読む
		t.line(append(k, ";")...)
	case "COORDNT":
		for _, in := range sec.Coordnt {
			if in == nil {
				continue
			}
			for i := range in.Bdps {
				formatBdp(f, &in.Bdps[i])
			}
		}
	case "OBS":
		if sec.Obs != nil {
			for i := range sec.Obs.Obstacles {
				formatObs(f, &sec.Obs.Obstacles[i])
			}
		}
	case "TREE":
		if sec.Tree != nil {
			for i := range sec.Tree.Trees {
				d := &sec.Tree.Trees[i]
				k := []string{f.word("樹木の種類", d.Type), f.word("樹木名", d.Name)}
				k = xyzToks(k, "-xyz", d.Origin)
				k = whToks(k, "-WH1", d.Trunk)
				k = whToks(k, "-WH2", d.CanopyLower)
				k = whToks(k, "-WH3", d.CanopyUpper)
				k = numToks(k, "-W4", d.CanopyTopWidth)
				t.line(append(k, ";")...)
			}
		}
	case "POLYGON":
		if sec.Polygon != nil {
			for i := range sec.Polygon.Polygons {
				d := &sec.Polygon.Polygons[i]
				k := []string{f.word("多角形の種類", d.Kind), strconv.Itoa(len(d.Vertices)),
					f.word("多角形名", d.Name), f.word("壁名称", d.WallName)}
				if len(d.Vertices) > 0 {
					k = append(k, "-xyz")
					for _, p := range d.Vertices {
						k = append(k, fmtF(p.X), fmtF(p.Y), fmtF(p.Z))
					}
				}
				k = numToks(k, "-ref", d.Reflectance)
				k = numToks(k, "-refg", d.GroundReflectance)
				k = numToks(k, "-grpx", d.GroundDistance)
				k = rgbToks(k, d.Color)
				t.line(append(k, ";")...)
			}
		}
	case "SHDSCHTB":
		if sec.Shdschtb != nil {
			for _, d := range sec.Shdschtb.Schedules {
				k := []string{f.word("被受照面名", d.LpName)}
				for _, p := range d.Periods {
					k = append(k, fmt.Sprintf("%d/%d-%s-%d/%d", p.Start.Month, p.Start.Day, fmtF(p.ShadingRate), p.End.Month, p.End.Day))
				}
				t.line(append(k, ";")...)
			}
		}
	}
	t.raw("*\n")
	return f.err
}

// formatBdp は BDP ブロック1つ(BDP 行・SBLK 行・RMP 行と WD 行・ブロック終端の `*`)を書く。
func formatBdp(f *sysFormatter, d *BdpDef) {
	t := f.t
	k := []string{"BDP", f.word("BDP 名", d.Name)}
	k = xyzToks(k, "-xyz", d.Origin)
	if d.ExsfName != "" {
		k = append(k, "-exs", f.word("外表面名", d.ExsfName))
	}
	k = numToks(k, "-WA", d.Azimuth)
	k = numToks(k, "-WB", d.Tilt)
	k = whToks(k, "-WH", d.Size)
	t.line(append(k, ";")...)
	for i := range d.Sunbreaks {
		s := &d.Sunbreaks[i]
		k := []string{"SBLK", f.word("日よけの種類", s.Type), f.word("日よけ名", s.Name)}
		if s.Origin != nil {
			k = append(k, "-xy", fmtF(s.Origin.X), fmtF(s.Origin.Y))
		}
		if z := s.Size; z != nil {
			switch s.Type {
			case SunbreakHisasi:
				k = append(k, "-DW", fmtF(z.Depth), fmtF(z.Width))
			case SunbreakBarukoni:
				k = append(k, "-DHWh", fmtF(z.Depth), fmtF(z.Height), fmtF(z.Width), fmtF(z.FloorThickness))
			case SunbreakSodekabe:
				k = append(k, "-DH", fmtF(z.Depth), fmtF(z.Height))
			case SunbreakMadohiyoke:
				k = append(k, "-DHW", fmtF(z.Depth), fmtF(z.Height), fmtF(z.Width))
			}
		}
		if s.Type == SunbreakHisasi || s.Type == SunbreakSodekabe {
			k = numToks(k, "-a", s.Angle)
		}
		if s.Type == SunbreakBarukoni {
			k = numToks(k, "-ref", s.Reflectance)
		}
		k = rgbToks(k, s.Color)
		t.line(append(k, ";")...)
	}
	for i := range d.Rmps {
		r := &d.Rmps[i]
		k := []string{"RMP", f.word("RMP 名", r.Name), f.word("壁名称", r.WallName)}
		if r.Origin != nil {
			k = append(k, "-xyb", fmtF(r.Origin.X), fmtF(r.Origin.Y))
		}
		k = whToks(k, "-WH", r.Size)
		k = numToks(k, "-ref", r.Reflectance)
		k = numToks(k, "-grpx", r.GroundDistance)
		k = rgbToks(k, r.Color)
		t.line(append(k, ";")...)
		for j := range r.Windows {
			w := &r.Windows[j]
			k := []string{"WD", f.word("窓名", w.Name)}
			if w.Origin != nil {
				k = append(k, "-xyr", fmtF(w.Origin.X), fmtF(w.Origin.Y))
			}
			k = whToks(k, "-WH", w.Size)
			k = numToks(k, "-ref", w.Reflectance)
			k = numToks(k, "-grpx", w.GroundDistance)
			k = rgbToks(k, w.Color)
			t.line(append([]string{"\t" + k[0]}, append(k[1:], ";")...)...)
		}
		if len(r.Windows) > 0 {
			// WD の並びの終端(C版は窓のある RMP の後に `;` の行か `*` を読む)
			t.line(";")
		}
	}
	t.line("*")
}

// formatObs は障害物1つを書く。
func formatObs(f *sysFormatter, d *ObsDef) {
	k := []string{f.word("障害物の形状", d.Shape), f.word("障害物名", d.Name)}
	k = xyzToks(k, "-xyz", d.Origin)
	cube := d.Shape == ObsShapeCube
	if z := d.Size; z != nil {
		if cube {
			k = append(k, "-WDH", fmtF(z.Width), fmtF(z.Depth), fmtF(z.Height))
		} else {
			k = append(k, "-WH", fmtF(z.Width), fmtF(z.Height))
		}
	}
	if o := d.Orientation; o != nil {
		if cube {
			k = append(k, "-Wa", fmtF(o.Azimuth))
		} else {
			k = append(k, "-WaWb", fmtF(o.Azimuth), fmtF(o.Tilt))
		}
	}
	if cube {
		k = numToks(k, "-ref0", d.FaceReflectance0)
		k = numToks(k, "-ref1", d.FaceReflectance1)
		k = numToks(k, "-ref2", d.FaceReflectance2)
		k = numToks(k, "-ref3", d.FaceReflectance3)
	} else {
		k = numToks(k, "-ref", d.Reflectance)
	}
	k = rgbToks(k, d.Color)
	f.t.line(append(k, ";")...)
}

func numToks(k []string, key string, p *float64) []string {
	if p != nil {
		k = append(k, key, fmtF(*p))
	}
	return k
}

func xyzToks(k []string, key string, p *Point3D) []string {
	if p != nil {
		k = append(k, key, fmtF(p.X), fmtF(p.Y), fmtF(p.Z))
	}
	return k
}

func whToks(k []string, key string, p *SizeWH) []string {
	if p != nil {
		k = append(k, key, fmtF(p.W), fmtF(p.H))
	}
	return k
}

func rgbToks(k []string, p *ColorRGB) []string {
	if p != nil {
		k = append(k, "-rgb", fmtF(p.R), fmtF(p.G), fmtF(p.B))
	}
	return k
}
