package eeslism

import (
	"fmt"
	"slices"
)

/*
building_geometry_validate.go (日影計算の幾何の Validate)

テキストに書けない値・C版が異常終了(Go 版は入力エラー)する組み合わせ・物理的に意味の無い値を検査する。
C版が名前を解決できなくても計算する参照("?名前" の rmp=・-exs・SHDSCHTB の対象)はエラーにしない
(forEachGeometryRef 参照)。名前の重複も C版は先頭一致で計算するのでエラーにしない(その代わり、
ハンドルの参照先が名前で引くと別の要素になる場合を ambiguous-ref にする)。
*/

// geometry は日影計算の幾何を検査する。
func (v *validator) geometry() {
	b := v.b
	if o := b.ShadowOptions; o != nil {
		v.positive("shadowOptions.cellSize", o.CellSize)
	}

	// 入れ子の要素の ID の重複
	seenID := map[string]string{}
	nestedID := func(path, id string) {
		if id == "" {
			return
		}
		if prev, ok := seenID[id]; ok {
			v.add(path+".id", "duplicate", "ID %s が %s と重複しています", id, prev)
			return
		}
		seenID[id] = path
	}

	for i, f := range b.Facades.items {
		p := elemPath("facades", i, f.Name)
		v.geomName(p, f.Name)
		v.nonNegativeWH(p+".size", f.Size)
		for j, s := range f.Sunblocks {
			sp := fmt.Sprintf("%s.sunblocks[%d]", p, j)
			if s == nil {
				v.add(sp, "required", "日よけが nil です")
				continue
			}
			nestedID(sp, string(s.ID))
			v.sunblock(sp, s)
		}
		for j, rf := range f.Faces {
			rp := fmt.Sprintf("%s.faces[%d]", p, j)
			if rf == nil {
				v.add(rp, "required", "受照面が nil です")
				continue
			}
			nestedID(rp, string(rf.ID))
			v.geomName(rp, rf.Name)
			if rf.WallName == "" {
				v.add(rp+".wallName", "required", "壁名称がありません")
			}
			v.nonNegativeWH(rp+".size", rf.Size)
			v.frac(rp+".reflectance", rf.Reflectance, 0, 1, false)
			v.nonNegative(rp+".groundDistance", rf.GroundDistance)
			for k, w := range rf.Windows {
				wp := fmt.Sprintf("%s.windows[%d]", rp, k)
				if w == nil {
					v.add(wp, "required", "窓が nil です")
					continue
				}
				nestedID(wp, string(w.ID))
				v.geomName(wp, w.Name)
				v.nonNegativeWH(wp+".size", w.Size)
				v.frac(wp+".reflectance", w.Reflectance, 0, 1, false)
				v.nonNegative(wp+".groundDistance", w.GroundDistance)
			}
		}
	}

	for i, o := range b.Obstacles.items {
		v.obstacle(elemPath("obstacles", i, o.Name), o)
	}

	for i, t := range b.Trees.items {
		p := elemPath("trees", i, t.Name)
		v.geomName(p, t.Name)
		if t.Type != TreeTypeA {
			v.add(p+".type", "invalid", "樹木の種類 %q は %q だけです", t.Type, TreeTypeA)
		}
		v.nonNegativeWH(p+".trunk", t.Trunk)
		v.nonNegativeWH(p+".canopyLower", t.CanopyLower)
		v.nonNegativeWH(p+".canopyUpper", t.CanopyUpper)
		v.nonNegative(p+".canopyTopWidth", t.CanopyTopWidth)
	}

	for i, pg := range b.Polygons.items {
		p := elemPath("polygons", i, pg.Name)
		v.geomName(p, pg.Name)
		if pg.Kind != PolygonKindRmp && pg.Kind != PolygonKindObs {
			v.add(p+".kind", "invalid", "多角形の種類 %q は %q か %q です", pg.Kind, PolygonKindRmp, PolygonKindObs)
		}
		if pg.WallName == "" {
			v.add(p+".wallName", "required", "壁名称がありません")
		}
		// 頂点が 3 個未満の多角形は、日影計算をするとき(外形面がある)に C版は配列の外を読み、
		// Go 版は panic する(LP_COORDNT・OP_COORDNT)。日影計算をしなければ使われない。
		if n := len(pg.Vertices); n < 3 && b.Facades.Len() > 0 {
			v.add(p+".vertices", "range", "頂点が %d 個です(日影計算には 3 個以上必要です)", n)
		} else if n > maxPolygonVertices {
			v.add(p+".vertices", "range", "頂点が %d 個です(%d 個まで)", n, maxPolygonVertices)
		}
		v.frac(p+".reflectance", pg.Reflectance, 0, 1, false)
		v.frac(p+".groundReflectance", pg.GroundReflectance, 0, 1, false)
		v.nonNegative(p+".groundDistance", pg.GroundDistance)
	}

	for i, s := range b.ShadingSchedules.items {
		p := fmt.Sprintf("shadingSchedules[%d]", i)
		v.shadingSchedule(p, s)
	}

	v.shadingFaces()
}

// geomName は幾何の要素の名前(テキストでは必須の語)を検査する。
func (v *validator) geomName(p, name string) {
	if name == "" {
		v.add(p+".name", "required", "名前がありません")
	}
}

func (v *validator) nonNegativeWH(p string, s *SizeWH) {
	if s != nil {
		v.nonNegative(p+".w", &s.W)
		v.nonNegative(p+".h", &s.H)
	}
}

// sunblock は日よけを検査する(種類ごとに書けるキーが違う。HISASHI・BARUKO・SODEK・SCREEN)。
func (v *validator) sunblock(p string, s *Sunblock) {
	v.geomName(p, s.Name)
	var dims []string // 種類が使う寸法
	switch s.Type {
	case SunbreakHisasi:
		dims = []string{"depth", "width"}
	case SunbreakBarukoni:
		dims = []string{"depth", "height", "width", "floorThickness"}
	case SunbreakSodekabe:
		dims = []string{"depth", "height"}
	case SunbreakMadohiyoke:
		dims = []string{"depth", "height", "width"}
	default:
		v.add(p+".type", "invalid", "日よけの種類 %q は %s・%s・%s・%s のどれかです", s.Type,
			SunbreakHisasi, SunbreakBarukoni, SunbreakSodekabe, SunbreakMadohiyoke)
		return
	}
	if z := s.Size; z != nil {
		for _, d := range []struct {
			name string
			v    *float64
		}{{"depth", &z.Depth}, {"height", &z.Height}, {"width", &z.Width}, {"floorThickness", &z.FloorThickness}} {
			if !slices.Contains(dims, d.name) {
				if *d.v != 0 {
					v.add(p+".size."+d.name, "unsupported", "日よけ %s に %s は書けません", s.Type, d.name)
				}
				continue
			}
			v.nonNegative(p+".size."+d.name, d.v)
		}
	}
	if s.Angle != nil && s.Type != SunbreakHisasi && s.Type != SunbreakSodekabe {
		v.add(p+".angle", "unsupported", "日よけ %s に傾斜角(-a)は書けません", s.Type)
	}
	if s.Reflectance != nil {
		if s.Type != SunbreakBarukoni {
			v.add(p+".reflectance", "unsupported", "日よけ %s に反射率(-ref)は書けません", s.Type)
		} else {
			v.frac(p+".reflectance", s.Reflectance, 0, 1, false)
		}
	}
}

// obstacle は障害物を検査する(形状ごとに書けるキーが違う。rectdata・cubdata・tridata)。
func (v *validator) obstacle(p string, o *Obstacle) {
	v.geomName(p, o.Name)
	cube := o.Shape == ObsShapeCube
	switch o.Shape {
	case ObsShapeRect, ObsShapeCube, ObsShapeRTri, ObsShapeITri:
	default:
		v.add(p+".shape", "invalid", "障害物の形状 %q は %s・%s・%s・%s のどれかです", o.Shape,
			ObsShapeRect, ObsShapeCube, ObsShapeRTri, ObsShapeITri)
		return
	}
	if z := o.Size; z != nil {
		v.nonNegative(p+".size.width", &z.Width)
		v.nonNegative(p+".size.height", &z.Height)
		if cube {
			v.nonNegative(p+".size.depth", &z.Depth)
		} else if z.Depth != 0 {
			v.add(p+".size.depth", "unsupported", "障害物 %s に奥行きは書けません(cube だけ)", o.Shape)
		}
	}
	if cube && o.Orientation != nil && o.Orientation.Tilt != 0 {
		v.add(p+".orientation.tilt", "unsupported", "障害物 cube に傾斜角は書けません")
	}
	if cube {
		if o.Reflectance != nil {
			v.add(p+".reflectance", "unsupported", "障害物 cube の反射率は面ごと(faceReflectance0〜3)に書いてください")
		}
		v.frac(p+".faceReflectance0", o.FaceReflectance0, 0, 1, false)
		v.frac(p+".faceReflectance1", o.FaceReflectance1, 0, 1, false)
		v.frac(p+".faceReflectance2", o.FaceReflectance2, 0, 1, false)
		v.frac(p+".faceReflectance3", o.FaceReflectance3, 0, 1, false)
	} else {
		for k, r := range []*float64{o.FaceReflectance0, o.FaceReflectance1, o.FaceReflectance2, o.FaceReflectance3} {
			if r != nil {
				v.add(fmt.Sprintf("%s.faceReflectance%d", p, k), "unsupported", "障害物 %s に面ごとの反射率は書けません(cube だけ)", o.Shape)
			}
		}
		v.frac(p+".reflectance", o.Reflectance, 0, 1, false)
	}
}

// shadingSchedule は日射遮蔽率のスケジュールを検査する。
func (v *validator) shadingSchedule(p string, s *ShadingSchedule) {
	b := v.b
	switch {
	case s.Target == "":
		v.add(p+".target", "required", "対象がありません")
	case isUnresolved(string(s.Target)):
		// C版は見つからない被受照面名を無視して計算する
		if s.Part != "" {
			v.add(p+".part", "invalid", "未解決の対象に面 %q は付けられません", s.Part)
		}
	default:
		c, ok := b.casterByID(s.Target)
		if !ok {
			if b.Polygons.Has(PolygonID(s.Target)) {
				v.add(p+".target", "kind-mismatch", "多角形 %s は種類 RMP なので影を落としません", s.Target)
			} else {
				v.add(p+".target", "dangling-ref", "参照先 %s がありません", s.Target)
			}
			break
		}
		if !slices.Contains(casterParts(c), s.Part) {
			v.add(p+".part", "kind-mismatch", "%s(%s)に面 %q はありません", c.path, c.shape, s.Part)
			break
		}
		if c.name == "" {
			break // 名前の欠けは要素の検査で報告する
		}
		if id, part, _ := b.casterByName(lpName(c, s.Part)); id != s.Target || part != s.Part {
			v.add(p+".target", "ambiguous-ref", "被受照面名 %q は先に並ぶ別の要素の面を指します", lpName(c, s.Part))
		}
	}
	if n := len(s.Periods); n > len(SHADTB{}.ndays) {
		v.add(p+".periods", "range", "期間が %d 個です(%d 個まで)", n, len(SHADTB{}.ndays))
	}
	for k, pr := range s.Periods {
		pp := fmt.Sprintf("%s.periods[%d]", p, k)
		v.date(pp+".start", pr.Start.Month, pr.Start.Day)
		v.date(pp+".end", pr.End.Month, pr.End.Day)
		r := pr.ShadingRate
		v.frac(pp+".shadingRate", &r, 0, 1, false)
	}
}

// shadingFaces は室の部位の受照面の参照と、日影計算が受照面に外表面を割り当てられるかを検査する。
//
// 日影計算(外形面がある場合)は受照面ごとに、その名前を rmp= に書いた最初の部位の外表面を使い、
// そういう部位が無ければ最初の外表面を使う。外表面が無いと C版は範囲外を読んで落ち、Go 版は入力エラー
// (newShadowCalc)になる。
func (v *validator) shadingFaces() {
	b := v.b
	type ref struct {
		path string
		s    *Surface
		name string // lower が rmp= に書く名前
	}
	var refs []ref
	for i, r := range b.Rooms.items {
		for j, s := range r.Surfaces {
			if s == nil || s.ShadingFace == "" {
				continue
			}
			p := fmt.Sprintf("%s.surfaces[%d].shadingFace", elemPath("rooms", i, r.Name), j)
			if n, ok := unresolvedName(string(s.ShadingFace)); ok {
				refs = append(refs, ref{p, s, n})
				continue
			}
			f, ok := b.faceByID(s.ShadingFace)
			if !ok {
				v.add(p, "dangling-ref", "参照先 %s がありません", s.ShadingFace)
				continue
			}
			refs = append(refs, ref{p, s, f.name})
			if f.name != "" && b.faceRefByName(f.name) != s.ShadingFace {
				v.add(p, "ambiguous-ref", "受照面名 %q は先に並ぶ別の受照面を指します", f.name)
			}
		}
	}
	if b.Facades.Len() == 0 {
		return // 日影計算をしない
	}
	for _, f := range b.faces() {
		var first *ref
		for k := range refs {
			if refs[k].name == f.name {
				first = &refs[k]
				break
			}
		}
		switch {
		case first == nil:
			if b.ExteriorSurfaces.Len() == 0 {
				v.add(f.path, "required", "受照面 %q を参照する部位が無く、外表面もありません", f.name)
			}
		case first.s.Exterior == "":
			v.add(first.path, "required", "受照面 %q を参照する最初の部位に外表面がありません", f.name)
		}
	}
}
