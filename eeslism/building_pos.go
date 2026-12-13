package eeslism

import (
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// 入力テキストの位置(ValidationError.Pos)
// ---------------------------------------------------------------------------
//
// テキストから作った Building(ParseBuilding)の Validate のエラーに、その要素を書いた
// 元の入力テキストの行番号を付ける仕組み(doc/library_api_design.md「Pos(行番号)」)。
//
//	テキスト ─eesprera(行対応表)→ eespre(トークンの元の行 inputSrc)→ EeTokens.lines
//	  → parseXxx が DTO 要素(のポインタ)の行を InputDocument.srcPos に記録(markLines)
//	  → lift が Building の位置表(Building.pos。要素のポインタ → 行)に写す
//	  → Validate がエラーのパスから要素を引いて Pos を埋める(fillPos)
//
// 位置は JSON に出さない(Building の公開モデルは位置を持たない)。JSON から作った Building・
// プログラムで追加した要素は位置が無く Pos は 0。Clone は位置表を引き継ぐ(複製の同じ要素は同じ行)。
//
// 機器・系統・制御の要素(EQPCAT のカタログ、SYSCMP の要素、SYSPTH の経路・末端経路・節点、
// CONTL の制御)も同じ方法で付ける: parseXxx(parseEqcat・parseCompo・parsePath・parseContl)が
// markLines で記録し、lift(building_system_lift.go)が addAt/b.setPos を呼び、posElements が
// その要素とパスを列挙する。STANK の -S、SYSCMP の -V/-S・-Tinit は語ごとの行も記録し(&toks[i])、
// 表せない語の *LiftError の位置に使う(tokenPos)。

// posTable は Building の要素(のポインタ)→ 元の入力テキストの行番号(1始まり)。
type posTable map[any]int

// set は key の行を記録する(表が nil か line が 0 以下なら何もしない)。
func (t posTable) set(key any, line int) {
	if t != nil && line > 0 && key != nil {
		t[key] = line
	}
}

// setPos は要素 key の位置を記録する(line が 0 以下なら何もしない)。
func (b *Building) setPos(key any, line int) {
	if line <= 0 || key == nil {
		return
	}
	if b.pos == nil {
		b.pos = posTable{}
	}
	b.pos[key] = line
}

// setPosIfNone は要素 key に位置が無ければ記録する(複数の行から作る要素は最初の行)。
func (b *Building) setPosIfNone(key any, line int) {
	if _, ok := b.pos[key]; !ok {
		b.setPos(key, line)
	}
}

// addAt は c に v を追加し、追加した要素の位置を line にする。
func addAt[T any, ID ~string](b *Building, c *Collection[T, ID], v T, line int) ID {
	id := c.Add(v)
	b.setPos(c.items[len(c.items)-1], line)
	return id
}

// posElements は位置を持ちうる要素を決まった順に訪れ、要素のポインタと、Validate が
// その要素(とその下)を指すのに使うパスを渡す。パスは Validate の書き方(elemPath)と同じで、
// 名前の形と添字の形の両方を渡す(名前の重複は添字の形で報告されるため)。
//
// 要素が nil なら訪れない。Clone は2つの Building をこの順で突き合わせるので、
// 訪れる順と数は Building の構造だけで決まらなければならない。
func (b *Building) posElements(visit func(key any, paths ...string)) {
	if b.Run != nil {
		visit(b.Run, "run")
		if b.Run.Run != nil {
			visit(b.Run.Run, "run.run")
		}
	}
	if b.WeekStart != nil {
		visit(b.WeekStart, "weekStart")
	}
	if b.Exterior != nil {
		visit(b.Exterior, "exterior")
	}
	collPos(&b.ExteriorSurfaces, "exteriorSurfaces", 0, visit)
	collPos(&b.Materials, "materials", 0, visit)
	collPos(&b.PCMs, "pcms", 0, visit)
	collPos(&b.Walls, "walls", 0, visit)
	collPos(&b.Windows, "windows", 0, visit)
	collPos(&b.Sunbreaks, "sunbreaks", 0, visit)
	for i, r := range b.Rooms.items {
		ps := []string{elemPath("rooms", i, r.Name), elemPath("rooms", i, "")}
		visit(r, ps...)
		sub := func(key any, name string) {
			visit(key, withSuffix(ps, name)...)
		}
		for j, s := range r.Surfaces {
			if s != nil {
				sub(s, ".surfaces["+strconv.Itoa(j)+"]")
			}
		}
		if v := r.Ventilation; v != nil {
			sub(v, ".ventilation")
			if v.Outdoor != nil {
				sub(v.Outdoor, ".ventilation.outdoor")
			}
			if v.Infiltration != nil {
				sub(v.Infiltration, ".ventilation.infiltration")
			}
		}
		if o := r.Occupants; o != nil {
			sub(o, ".occupants")
			if o.Human != nil {
				sub(o.Human, ".occupants.human")
			}
			if o.Comfort != nil {
				sub(o.Comfort, ".occupants.comfort")
			}
		}
		if a := r.Appliances; a != nil {
			sub(a, ".appliances")
			if a.Light != nil {
				sub(a.Light, ".appliances.light")
			}
			if a.Sensible != nil {
				sub(a.Sensible, ".appliances.sensible")
			}
			if a.Latent != nil {
				sub(a.Latent, ".appliances.latent")
			}
			if a.Electricity != nil {
				sub(a.Electricity, ".appliances.electricity")
			}
			if a.Gas != nil {
				sub(a.Gas, ".appliances.gas")
			}
		}
	}
	collPos(&b.InterRoomVents, "interRoomVents", 0, visit)
	collPos(&b.Seasons, "seasons", 0, visit)
	collPos(&b.WeekdaySets, "weekdaySets", 0, visit)
	// 設定値・切替スケジュールは Validate では1日と年間が同じ名前空間(添字は通し番号)
	collPos(&b.DaySchedules, "schedules", 0, visit)
	collPos(&b.Schedules, "schedules", b.DaySchedules.Len(), visit)
	collPos(&b.DaySwitches, "switchSchedules", 0, visit)
	collPos(&b.SwitchSchedules, "switchSchedules", b.DaySwitches.Len(), visit)

	// 機器カタログ(EQPCAT。機器種別キーワードの行)。圧縮機・ポンプ・ファンの特性はカタログファイルの
	// 内容なので位置を持たない(訪れない)。
	collPos(&b.Coils, "coils", 0, visit)
	collPos(&b.Boilers, "boilers", 0, visit)
	collPos(&b.Collectors, "collectors", 0, visit)
	collPos(&b.PVs, "pvs", 0, visit)
	collPos(&b.HeatPumps, "heatPumps", 0, visit)
	collPos(&b.Pipes, "pipes", 0, visit)
	collPos(&b.Tanks, "tanks", 0, visit)
	collPos(&b.HeatExchangers, "heatExchangers", 0, visit)
	collPos(&b.Pumps, "pumps", 0, visit)
	collPos(&b.VAVs, "vavs", 0, visit)
	collPos(&b.OMVAVs, "omvavs", 0, visit)
	collPos(&b.StorageHeaters, "storageHeaters", 0, visit)
	collPos(&b.TotalHeatExchangers, "totalHeatExchangers", 0, visit)
	collPos(&b.Desiccants, "desiccants", 0, visit)
	collPos(&b.EvapCoolers, "evapCoolers", 0, visit)
	// システム要素(SYSCMP。要素名の行)。名前の無い要素・重複名は添字の形(components[0])で引く。
	collPos(&b.Components, "components", 0, visit)
	// システム経路(SYSPTH。経路名の行)・末端経路(`>` の行)・節点(要素名の行)。
	// Validate は末端経路・節点を経路の下の添字(.branches[j].nodes[k])で指す。
	for i, sp := range b.SystemPaths.items {
		ps := []string{elemPath("systemPaths", i, sp.Name), elemPath("systemPaths", i, "")}
		visit(sp, ps...)
		for j, br := range sp.Branches {
			if br == nil {
				continue
			}
			bs := withSuffix(ps, ".branches["+strconv.Itoa(j)+"]")
			visit(br, bs...)
			for k, nd := range br.Nodes {
				if nd != nil {
					visit(nd, withSuffix(bs, ".nodes["+strconv.Itoa(k)+"]")...)
				}
			}
		}
	}
	// 制御(CONTL。先頭の語の行)。名前が無いので添字の形だけ(controls[0])。
	collPos(&b.Controls, "controls", 0, visit)
	// 日影計算の幾何(building_geometry_pos.go)
	b.geometryPosElements(visit)
}

// collPos はコレクションの各要素を訪れる(添字の形のパスは offset からの通し番号)。
func collPos[T any, ID ~string](c *Collection[T, ID], coll string, offset int, visit func(key any, paths ...string)) {
	for i, p := range c.items {
		visit(p, elemPath(coll, i, c.elem(p).elemName()), elemPath(coll, offset+i, ""))
	}
}

func withSuffix(ps []string, suffix string) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p + suffix
	}
	return out
}

// fillPos は errs のうち Pos が 0 のものに、パスが指す要素(パスの最も長い前置が一致する要素)の
// 位置を入れる。その要素が位置を持たなければ 0 のまま。位置の無い Building(JSON から作った等)では
// 何もしない。
func (b *Building) fillPos(errs ValidationErrors) {
	if len(b.pos) == 0 || len(errs) == 0 {
		return
	}
	type entry struct {
		path string
		line int
	}
	var ents []entry
	// 位置の無い要素(プログラムで追加した要素)も登録する: エラーのパスが指す最も内側の要素が
	// 位置を持たなければ、親の要素の行ではなく 0(不明)にする。
	b.posElements(func(key any, paths ...string) {
		l := b.pos[key]
		for _, p := range paths {
			ents = append(ents, entry{p, l})
		}
	})
	for i := range errs {
		if errs[i].Pos != 0 {
			continue
		}
		best := -1
		for _, e := range ents {
			// 同じ長さなら先に訪れた要素(名前が重複していれば最初の要素)
			if len(e.path) > best && hasPathPrefix(errs[i].Path, e.path) {
				best = len(e.path)
				errs[i].Pos = e.line
			}
		}
	}
}

// hasPathPrefix は path が prefix そのものか、prefix の下(prefix の直後が `.` か `[`)か。
func hasPathPrefix(path, prefix string) bool {
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	if len(path) == len(prefix) {
		return true
	}
	c := path[len(prefix)]
	return c == '.' || c == '['
}

// clonePos は b の位置表を、同じ構造の複製 c(Clone の JSON 往復で作ったもの)の要素に写す。
func (b *Building) clonePos(c *Building) {
	if len(b.pos) == 0 {
		return
	}
	var src, dst []any
	b.posElements(func(key any, _ ...string) { src = append(src, key) })
	c.posElements(func(key any, _ ...string) { dst = append(dst, key) })
	if len(src) != len(dst) {
		return
	}
	for i, k := range src {
		if l, ok := b.pos[k]; ok {
			c.setPos(dst[i], l)
		}
	}
}
