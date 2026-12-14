/*
building_catalog.go (標準カタログの材料を Building に読み込む。Go 独自)

壁体の材料は C 版と同じくカタログ wbmlist.efl(「名前 熱伝導率[W/(m·K)] 容積比熱[kJ/(m3·K)]」の行)
にある。Building をコードで組み立てるとき、その値を手で書き写さずに

	ids, err := b.AddCatalogMaterials(os.DirFS("Base"), "GPB", "GWL", "RC")

で取り込めるようにする。取り込んだ値はテキストを lift したとき(liftWall)と同じ換算なので、
Format したテキスト(wbmlist= を書かない。C 版はカタログの wbmlist.efl を読む)を計算しても
Run と同じ材料の値になる。
*/

package eeslism

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// DefaultMaterialCatalog は壁体の材料カタログの既定のファイル名(カタログのディレクトリ内)。
const DefaultMaterialCatalog = "wbmlist.efl"

// LoadMaterials はカタログ fsys のファイル name(空なら DefaultMaterialCatalog)を壁体の材料カタログ
// (wbmlist.efl の書式)として読み、材料をファイルの並びで返す(ID は空。Building には加えない)。
// 容積比熱は J/(m3·K) にする(Building の単位)。`!` 以降は注釈、`*` で始まる行で終わる。
func LoadMaterials(fsys fs.FS, name string) ([]Material, error) {
	if name == "" {
		name = DefaultMaterialCatalog
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("eeslism: LoadMaterials: %w", err)
	}
	var ms []Material
	for _, line := range wbmlistcount(string(data)) {
		f := strings.Fields(line)
		if len(f) < 3 {
			return nil, fmt.Errorf("eeslism: LoadMaterials: %s: 行 %q に熱伝導率・容積比熱がありません", name, line)
		}
		cond, err1 := strconv.ParseFloat(f[1], 64)
		cro, err2 := strconv.ParseFloat(f[2], 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("eeslism: LoadMaterials: %s: 行 %q の数値が読めません", name, line)
		}
		ms = append(ms, Material{Name: f[0], Conductivity: cond, VolumetricHeatCapacity: croToSI(cro)})
	}
	return ms, nil
}

// AddCatalogMaterials はカタログ fsys の wbmlist.efl から名前 names の材料を b.Materials に加え、
// その ID を names の順に返す。names が空ならカタログの全材料を加える。
//
// 同じ名前の材料が b に既にあれば加えずに、その ID を返す(値は b の材料のまま)。
// カタログに無い名前があればエラーで、b は変更しない。
//
// 材料の値はカタログと同じなので、Format したテキスト(wbmlist= を書かない)を同じカタログで
// 計算しても Run と同じ結果になる。
func (b *Building) AddCatalogMaterials(fsys fs.FS, names ...string) ([]MaterialID, error) {
	if b == nil {
		return nil, errNilBuilding
	}
	all, err := LoadMaterials(fsys, DefaultMaterialCatalog)
	if err != nil {
		return nil, err
	}
	byName := map[string]Material{}
	for _, m := range all {
		if _, dup := byName[m.Name]; !dup { // C版と同じく先の行を使う
			byName[m.Name] = m
		}
	}
	if len(names) == 0 {
		for _, m := range all {
			names = append(names, m.Name)
		}
	}
	var missing []string
	for _, n := range names {
		if _, ok := byName[n]; !ok {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("eeslism: AddCatalogMaterials: %s に無い材料です: %s", DefaultMaterialCatalog, strings.Join(missing, ", "))
	}
	b.init()
	ids := make([]MaterialID, 0, len(names))
	for _, n := range names {
		if id, ok := b.Materials.IDByName(n); ok {
			ids = append(ids, id)
			continue
		}
		ids = append(ids, b.Materials.Add(byName[n]))
	}
	return ids, nil
}
