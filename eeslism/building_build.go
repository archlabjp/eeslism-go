/*
building_build.go (buildModel の構築元。Go 独自)

buildModel は移行済みのセクション(builtFromBuilding)を Building の型から直接構築する
(doc/library_api_design.md「buildModel の Building 直受け(段階②)」)。

	Run・CLI(viaBuilding が通したとき): Building 全体 ─buildXxx(b)→ Model
	CLI(それ以外): InputSection ─lift(そのセクションだけ)→ Building ─buildXxx(b)→ Model

構築処理 buildXxx(b *Building, ...) はセクションごとに1つだけで、両方の経路が共有する。
テキスト経路で Building 全体を作れない入力(lift・Validate が拒む壊れた入力)は、そのセクションだけを
lift した Building から構築する。セクションの lift はセクション内の書き方(ラベルの引き継ぎ・単位)を
解くだけで失敗しない。他のセクションへの参照は未解決の "?名前" のまま残る。

構築は参照を必ず名前に戻してから、C版と同じ規則で内部モデルを名前で引く(refs)。ID で直接
引かないので、セクションだけの Building(参照が "?名前")と Building 全体(参照が ID)で同じ
内部モデルになり、入力エラーの文言・終了コードも C版と同じになる。Validate を通った Building は
名前が重複しないので、名前で引いても ID と同じ要素になる。
*/
package eeslism

// builtFromBuilding は buildModel が Building から直接構築するセクション。
// それ以外のセクションは InputDocument の DTO から構築する(移行中)。
var builtFromBuilding = map[string]bool{
	"EXSRF": true, "PCM": true, "WINDOW": true, "SUNBRK": true, "WALL": true,
}

// buildingFor は sec の構築元の Building を返す。文書が Building を lower したもの
// (Run・viaBuilding)ならその Building 全体、そうでなければ sec だけを lift した Building。
func (doc *InputDocument) buildingFor(sec *InputSection) *Building {
	if doc.building != nil {
		return doc.building
	}
	return sectionBuilding(sec)
}

// sectionBuilding は sec だけを lift した Building を返す(テキスト経路の構築元)。
// 他のセクションへの参照は未解決の "?名前" になる。
func sectionBuilding(sec *InputSection) *Building {
	b := &Building{}
	b.init()
	switch sec.Name {
	case "EXSRF":
		liftExsrf(b, sec.Exsrf, nil)
	case "PCM":
		liftPCM(b, sec.PCM, nil)
	case "WINDOW":
		liftWindow(b, sec.Window, nil)
	case "SUNBRK":
		liftSunbrk(b, sec.Sunbrk, nil)
	case "WALL":
		liftWall(b, sec.Wall, sec.WallCatalog, nil)
	}
	return b
}

// liftedExsrf は EXSRF の DTO だけを lift した Building(Exsfdata・テスト用)。
func liftedExsrf(in *ExsrfInput) *Building {
	return sectionBuilding(&InputSection{Name: "EXSRF", Exsrf: in})
}

// liftedPCM は PCM の DTO だけを lift した Building(PCMdata・テスト用)。
func liftedPCM(in *PCMInput) *Building {
	return sectionBuilding(&InputSection{Name: "PCM", PCM: in})
}

// liftedWindow は WINDOW の DTO だけを lift した Building(Windowdata・テスト用)。
func liftedWindow(in *WindowInput) *Building {
	return sectionBuilding(&InputSection{Name: "WINDOW", Window: in})
}

// liftedSunbrk は SUNBRK の DTO だけを lift した Building(Snbkdata・テスト用)。
func liftedSunbrk(in *SunbrkInput) *Building {
	return sectionBuilding(&InputSection{Name: "SUNBRK", Sunbrk: in})
}

// liftedWall は WALL の DTO と材料カタログだけを lift した Building(Walldata・テスト用)。
func liftedWall(in *WallInput, catalog []WallMaterial) *Building {
	return sectionBuilding(&InputSection{Name: "WALL", Wall: in, WallCatalog: catalog})
}

// refs は構築が参照を名前に戻すための表(lower と同じ規則。未解決の "?名前" はその名前)。
// 構築元の Building は lift か Validate を通っているので、参照先が無い ID は現れない。
func (b *Building) refs() *lowerer { return &lowerer{b: b} }
