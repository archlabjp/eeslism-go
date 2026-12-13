package eeslism

import "strconv"

// geometryPosElements は日影計算の幾何の要素を posElements の約束で訪れる。行は
// DIVID: 最初の語、外形面: `BDP`、日よけ: `SBLK`、受照面: `RMP`、窓: `WD`、障害物・樹木・多角形・
// 遮蔽率スケジュール: 行の先頭の語(parseDivid・parseCoordnt・rmpdata・parseObs・parseTree・
// parsePolygon・parseShdschtb が記録する)。
func (b *Building) geometryPosElements(visit func(key any, paths ...string)) {
	if b.ShadowOptions != nil {
		visit(b.ShadowOptions, "shadowOptions")
	}
	for i, f := range b.Facades.items {
		ps := []string{elemPath("facades", i, f.Name), elemPath("facades", i, "")}
		visit(f, ps...)
		for j, s := range f.Sunblocks {
			if s != nil {
				visit(s, withSuffix(ps, ".sunblocks["+strconv.Itoa(j)+"]")...)
			}
		}
		for j, rf := range f.Faces {
			if rf == nil {
				continue
			}
			rs := withSuffix(ps, ".faces["+strconv.Itoa(j)+"]")
			visit(rf, rs...)
			for k, w := range rf.Windows {
				if w != nil {
					visit(w, withSuffix(rs, ".windows["+strconv.Itoa(k)+"]")...)
				}
			}
		}
	}
	collPos(&b.Obstacles, "obstacles", 0, visit)
	collPos(&b.Trees, "trees", 0, visit)
	collPos(&b.Polygons, "polygons", 0, visit)
	collPos(&b.ShadingSchedules, "shadingSchedules", 0, visit)
}
