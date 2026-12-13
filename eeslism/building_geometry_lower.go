package eeslism

/*
building_geometry_lower.go (日影計算の幾何の Building → InputDocument)

liftGeometry の逆。COORDNT は外形面1つを BDP ブロック1つ(CoordntInput 1つ)にする
(テキスト経路のパースと同じ形)。DIVID の DE は m → mm(unitInverse で元の値に戻す)。
空のコレクションのセクションは書かない(ShadowOptions は nil でなければ書く)。
*/

// geometrySection は日影計算の幾何のセクション k を作る。書くものが無ければ ok=false。
func (l *lowerer) geometrySection(k string) (InputSection, bool) {
	b := l.b
	sec := InputSection{Name: k}
	switch k {
	case "DIVID":
		if b.ShadowOptions == nil {
			return sec, false
		}
		sec.Divid = &DividInput{WallDivision: mmFromM(b.ShadowOptions.CellSize), MonteCarloRays: cloneI(b.ShadowOptions.MonteCarloRays)}
	case "COORDNT":
		if b.Facades.Len() == 0 {
			return sec, false
		}
		for _, f := range b.Facades.items {
			sec.Coordnt = append(sec.Coordnt, &CoordntInput{Bdps: []BdpDef{l.bdp(f)}})
		}
	case "OBS":
		if b.Obstacles.Len() == 0 {
			return sec, false
		}
		sec.Obs = &ObsInput{}
		for _, o := range b.Obstacles.items {
			sec.Obs.Obstacles = append(sec.Obs.Obstacles, cloneObsDef(o.ObsDef))
		}
	case "TREE":
		if b.Trees.Len() == 0 {
			return sec, false
		}
		sec.Tree = &TreeInput{}
		for _, t := range b.Trees.items {
			sec.Tree.Trees = append(sec.Tree.Trees, cloneTreeDef(t.TreeDef))
		}
	case "POLYGON":
		if b.Polygons.Len() == 0 {
			return sec, false
		}
		sec.Polygon = &PolygonInput{}
		for _, p := range b.Polygons.items {
			sec.Polygon.Polygons = append(sec.Polygon.Polygons, clonePolygonDef(p.PolygonDef))
		}
	case "SHDSCHTB":
		if b.ShadingSchedules.Len() == 0 {
			return sec, false
		}
		sec.Shdschtb = &ShdschtbInput{}
		for _, s := range b.ShadingSchedules.items {
			sec.Shdschtb.Schedules = append(sec.Shdschtb.Schedules, ShadScheduleDef{
				LpName:  l.casterName(s.Target, s.Part),
				Periods: append([]ShadPeriod(nil), s.Periods...),
			})
		}
	default:
		return sec, false
	}
	return sec, true
}

// bdp は外形面を BDP の DTO にする。
func (l *lowerer) bdp(f *Facade) BdpDef {
	d := BdpDef{
		Name:    f.Name,
		Origin:  clonePoint3D(f.Origin),
		Azimuth: cloneF(f.Azimuth),
		Tilt:    cloneF(f.Tilt),
		Size:    cloneSizeWH(f.Size),
	}
	if f.Exterior != "" {
		d.ExsfName = lowerName(l, &l.b.ExteriorSurfaces, f.Exterior, "外表面")
	}
	for _, s := range f.Sunblocks {
		if s == nil {
			l.fail("外形面 %s の日よけが nil です", f.Name)
			continue
		}
		d.Sunbreaks = append(d.Sunbreaks, cloneSunbreakDef(s.SunbreakDef))
	}
	for _, rf := range f.Faces {
		if rf == nil {
			l.fail("外形面 %s の受照面が nil です", f.Name)
			continue
		}
		r := RmpDef{
			Name:           rf.Name,
			WallName:       rf.WallName,
			Origin:         clonePoint2D(rf.Origin),
			Size:           cloneSizeWH(rf.Size),
			Reflectance:    cloneF(rf.Reflectance),
			GroundDistance: cloneF(rf.GroundDistance),
			Color:          cloneColor(rf.Color),
		}
		for _, w := range rf.Windows {
			if w == nil {
				l.fail("受照面 %s の窓が nil です", rf.Name)
				continue
			}
			r.Windows = append(r.Windows, cloneRmpWindowDef(w.RmpWindowDef))
		}
		d.Rmps = append(d.Rmps, r)
	}
	return d
}

// faceName は受照面 id の名前(rmp= に書く名前)。未解決の参照はその名前。
func (l *lowerer) faceName(id FaceID) string {
	if id == "" {
		return ""
	}
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if f, ok := l.b.faceByID(id); ok {
		return f.name
	}
	l.fail("受照面 %s がありません", id)
	return ""
}

// casterName は遮蔽率スケジュールの対象(要素 id の面 part)の被受照面名。未解決の参照はその名前。
func (l *lowerer) casterName(id CasterID, part string) string {
	if n, ok := unresolvedName(string(id)); ok {
		return n
	}
	if c, ok := l.b.casterByID(id); ok {
		return lpName(c, part)
	}
	l.fail("日射遮蔽率スケジュールの対象 %q がありません", id)
	return ""
}
