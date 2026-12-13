package eeslism

/*
building_geometry_lift.go (日影計算の幾何の InputDocument → Building)

DIVID・COORDNT・OBS・TREE・POLYGON・SHDSCHTB を Building に入れる。名前の解決:

  - BDP の -exs: 外表面の名前(buildCoordnt と同じく先頭一致)
  - SHDSCHTB の被受照面名: 日よけ・障害物・樹木・種類 OBS の多角形が作る被受照面の名前
    (C版 LP_COORDNT の並びで最初に一致する要素と面。casterByName)
  - ROOM の rmp=: 受照面(RMP・WD・種類 RMP の多角形。C版 MP 面の並びで先頭一致)。
    liftRoom が faceRefByName で引くので、幾何は ROOM より前に lift する。

単位: DIVID の DE は mm → m(SHADOW と同じ式 DE / 1000.)。他はテキストのまま(m・deg)。
*/

// liftGeometry は日影計算の幾何を Building に入れる(外表面の後、室の前に呼ぶ)。
func liftGeometry(b *Building, find func(string) *InputSection, src posTable) {
	if s := find("DIVID"); s != nil && s.Divid != nil {
		o := &ShadowOptions{CellSize: mmToM(s.Divid.WallDivision), MonteCarloRays: cloneI(s.Divid.MonteCarloRays),
			textCellMM: cloneF(s.Divid.WallDivision)}
		b.ShadowOptions = o
		b.setPos(o, src[s.Divid])
	}
	if s := find("COORDNT"); s != nil {
		for _, in := range s.Coordnt {
			if in == nil {
				continue
			}
			for i := range in.Bdps {
				liftFacade(b, &in.Bdps[i], src)
			}
		}
	}
	if s := find("OBS"); s != nil && s.Obs != nil {
		for i, d := range s.Obs.Obstacles {
			addAt(b, &b.Obstacles, Obstacle{ObsDef: cloneObsDef(d)}, src[&s.Obs.Obstacles[i]])
		}
	}
	if s := find("TREE"); s != nil && s.Tree != nil {
		for i, d := range s.Tree.Trees {
			addAt(b, &b.Trees, Tree{TreeDef: cloneTreeDef(d)}, src[&s.Tree.Trees[i]])
		}
	}
	if s := find("POLYGON"); s != nil && s.Polygon != nil {
		for i, d := range s.Polygon.Polygons {
			addAt(b, &b.Polygons, Polygon{PolygonDef: clonePolygonDef(d)}, src[&s.Polygon.Polygons[i]])
		}
	}
	b.assignGeometryIDs()
	if s := find("SHDSCHTB"); s != nil && s.Shdschtb != nil {
		for i, d := range s.Shdschtb.Schedules {
			sc := ShadingSchedule{Periods: append([]ShadPeriod(nil), d.Periods...)}
			if id, part, ok := b.casterByName(d.LpName); ok {
				sc.Target, sc.Part = id, part
			} else {
				sc.Target = CasterID(UnresolvedRef(d.LpName))
			}
			addAt(b, &b.ShadingSchedules, sc, src[&s.Shdschtb.Schedules[i]])
		}
	}
}

// liftFacade は BDP 1つを外形面にする。
func liftFacade(b *Building, d *BdpDef, src posTable) {
	f := Facade{
		Name:    d.Name,
		Origin:  clonePoint3D(d.Origin),
		Azimuth: cloneF(d.Azimuth),
		Tilt:    cloneF(d.Tilt),
		Size:    cloneSizeWH(d.Size),
	}
	if d.ExsfName != "" {
		f.Exterior = resolveName(&b.ExteriorSurfaces, d.ExsfName)
	}
	for j := range d.Sunbreaks {
		s := &Sunblock{SunbreakDef: cloneSunbreakDef(d.Sunbreaks[j])}
		f.Sunblocks = append(f.Sunblocks, s)
		b.setPos(s, src[&d.Sunbreaks[j]])
	}
	for j := range d.Rmps {
		f.Faces = append(f.Faces, liftRmp(b, &d.Rmps[j], src))
	}
	addAt(b, &b.Facades, f, src[d])
}

// liftRmp は RMP 1つを受照面にする。
func liftRmp(b *Building, r *RmpDef, src posTable) *ReceivingFace {
	rf := &ReceivingFace{
		Name:           r.Name,
		WallName:       r.WallName,
		Origin:         clonePoint2D(r.Origin),
		Size:           cloneSizeWH(r.Size),
		Reflectance:    cloneF(r.Reflectance),
		GroundDistance: cloneF(r.GroundDistance),
		Color:          cloneColor(r.Color),
	}
	for k := range r.Windows {
		w := &FaceWindow{RmpWindowDef: cloneRmpWindowDef(r.Windows[k])}
		rf.Windows = append(rf.Windows, w)
		b.setPos(w, src[&r.Windows[k]])
	}
	b.setPos(rf, src[r])
	return rf
}

// ---------------------------------------------------------------------------
// 深いコピー(DTO と Building がポインタを共有しないように)
// ---------------------------------------------------------------------------

func clonePoint3D(p *Point3D) *Point3D {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func clonePoint2D(p *Point2D) *Point2D {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneSizeWH(p *SizeWH) *SizeWH {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneColor(p *ColorRGB) *ColorRGB {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneSunbreakDef(d SunbreakDef) SunbreakDef {
	d.Origin = clonePoint2D(d.Origin)
	if d.Size != nil {
		v := *d.Size
		d.Size = &v
	}
	d.Angle = cloneF(d.Angle)
	d.Reflectance = cloneF(d.Reflectance)
	d.Color = cloneColor(d.Color)
	return d
}

func cloneRmpWindowDef(d RmpWindowDef) RmpWindowDef {
	d.Origin = clonePoint2D(d.Origin)
	d.Size = cloneSizeWH(d.Size)
	d.Reflectance = cloneF(d.Reflectance)
	d.GroundDistance = cloneF(d.GroundDistance)
	d.Color = cloneColor(d.Color)
	return d
}

func cloneObsDef(d ObsDef) ObsDef {
	d.Origin = clonePoint3D(d.Origin)
	if d.Size != nil {
		v := *d.Size
		d.Size = &v
	}
	if d.Orientation != nil {
		v := *d.Orientation
		d.Orientation = &v
	}
	d.Reflectance = cloneF(d.Reflectance)
	d.FaceReflectance0 = cloneF(d.FaceReflectance0)
	d.FaceReflectance1 = cloneF(d.FaceReflectance1)
	d.FaceReflectance2 = cloneF(d.FaceReflectance2)
	d.FaceReflectance3 = cloneF(d.FaceReflectance3)
	d.Color = cloneColor(d.Color)
	return d
}

func cloneTreeDef(d TreeDef) TreeDef {
	d.Origin = clonePoint3D(d.Origin)
	d.Trunk = cloneSizeWH(d.Trunk)
	d.CanopyLower = cloneSizeWH(d.CanopyLower)
	d.CanopyUpper = cloneSizeWH(d.CanopyUpper)
	d.CanopyTopWidth = cloneF(d.CanopyTopWidth)
	return d
}

func clonePolygonDef(d PolygonDef) PolygonDef {
	d.Vertices = append([]Point3D(nil), d.Vertices...)
	d.Reflectance = cloneF(d.Reflectance)
	d.GroundReflectance = cloneF(d.GroundReflectance)
	d.GroundDistance = cloneF(d.GroundDistance)
	d.Color = cloneColor(d.Color)
	return d
}
