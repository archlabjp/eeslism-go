//This file is part of EESLISM.
//
//Foobar is free software : you can redistribute itand /or modify
//it under the terms of the GNU General Public License as published by
//the Free Software Foundation, either version 3 of the License, or
//(at your option) any later version.
//
//Foobar is distributed in the hope that it will be useful,
//but WITHOUT ANY WARRANTY; without even the implied warranty of
//MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.See the
//GNU General Public License for more details.
//
//You should have received a copy of the GNU General Public License
//along with Foobar.If not, see < https://www.gnu.org/licenses/>.

/*  eqpcat.c  */

package eeslism

/*
eqpcat (Equipment Category Assignment)

この関数は、与えられた機器名称（`catname`）に基づいて、
その機器のタイプを識別し、対応する機器カテゴリ情報（`C`）と
システム全体の機器リスト（`Esys`）に登録します。
これにより、建物のエネルギーシミュレーションにおいて、
各機器の特性に応じた適切なモデルが適用されるようになります。

建築環境工学的な観点:
- **機器の分類と識別**: 建物には、冷温水コイル、ボイラー、太陽熱集熱器、ポンプ、ファン、デシカント空調機など、
  様々な種類の設備機器が導入されます。
  この関数は、機器名称からその種類を特定し、
  シミュレーションモデル内で一意に識別するための`Eqptype`（機器タイプ）と`Ncat`（カタログ番号）を設定します。
- **システム構成の定義**: 各機器がシステム内でどのような役割を果たすか（入出力ポートの数`Nout`, `Nin`、
  入出力データの種類`Idi`, `Ido`など）を定義します。
  例えば、冷温水コイルは空気の温度と湿度、水の温度を入出力として持ち、
  ボイラーは熱媒の温度を入出力として持つといった違いをモデル化します。
- **機器インスタンスの生成**: `Esys`は、シミュレーション対象となる建物に実際に設置される機器のインスタンスを管理します。
  この関数は、新しい機器が定義されるたびに、
  対応する機器タイプの新しいインスタンス（例: `NewHCC()`, `NewBOI()`）を生成し、
  `Esys`リストに追加します。
- **熱湿気同時交換の考慮 (Airpathcpy)**:
  `C.Airpathcpy = true` と設定される機器（冷温水コイル、集熱器の一部、パイプ・ダクトの一部、VAV、デシカント、気化冷却器、熱交換器など）は、
  空気の温度だけでなく、湿度も同時に変化させる熱湿気同時交換を行う機器であることを示唆します。
  これは、室内空気質や潜熱負荷の計算において重要な情報となります。
- **エネルギーシステム全体の統合**: この関数は、
  個々の機器を建物全体のエネルギーシステムモデルに統合するための重要なステップです。
  各機器の特性が適切に定義されることで、
  システム全体のエネルギー消費量、熱負荷、および室内環境の予測精度が向上します。

この関数は、建物のエネルギーシミュレーションにおいて、
多様な設備機器を正確にモデル化し、
システム全体のエネルギー消費量予測、省エネルギー対策の検討、
および最適な設備システム設計を行うための重要な役割を果たします。
*/
// 戻り値は「カタログが見つかったか」。
//
// 注意: C 版 `eqpcat()` は int を返し、**一致で 0 / 未発見で 1** という
// 逆向きの規約になっている(`if (eqpcat(...)) Eprint(...)` で未発見を報告する)。
// Go 版は bool なので「見つかったら true」という自然な向きに揃えてあり、
// 呼び出し側は `if !eqpcat(...) { Eprint(...) }` と書く。
func eqpcat(catname string, C *COMPNT, Ecat *EQCAT, Esys *EQSYS) bool {
	C.Airpathcpy = false
	C.Idi = nil
	C.Ido = nil

	// 以下、C 版 mceqpcat.c と同じ順にカタログを探し、最初に一致したものを採用する。

	// mceqpcat.c:71行〜 冷温水コイル
	if i, _ := eqpcatFind(Ecat.Hccca, catname, func(c *HCCCA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, HCCOIL_TYPE, i, &Esys.Hcc, NewHCC)
		C.Nout = 3
		C.Nin = 3
		C.Idi = []ELIOType{ELIO_t, ELIO_x, ELIO_W} // txW
		C.Ido = []ELIOType{ELIO_t, ELIO_x, ELIO_W} // txW
		C.Airpathcpy = true
		return true
	}

	// mceqpcat.c:87行〜 ボイラー
	if i, _ := eqpcatFind(Ecat.Boica, catname, func(c *BOICA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, BOILER_TYPE, i, &Esys.Boi, NewBOI)
		C.Nout = 1
		C.Nin = 1
		return true
	}

	// mceqpcat.c:100行〜 太陽熱集熱器
	if i, Collca := eqpcatFind(Ecat.Collca, catname, func(c *COLLCA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, COLLECTOR_TYPE, i, &Esys.Coll, NewCOLL)
		C.Ac = Collca.Ac

		if Collca.Type == COLLECTOR_PDT {
			C.Nout = 1
			C.Nin = 1
		} else {
			C.Nout = 2
			C.Nin = 2
			C.Airpathcpy = true
		}
		return true
	}

	// mceqpcat.c:121行〜 太陽電池
	if i, PVca := eqpcatFind(Ecat.PVca, catname, func(c *PVCA) string { return c.Name }); i >= 0 {
		eqpcatAdd(C, PV_TYPE, i, &Esys.PVcmp, NewPV)
		C.PVcap = PVca.PVcap
		C.Nout = 0
		C.Nin = 0
		C.Area = PVca.Area

		return true
	}

	// mceqpcat.c:137行〜 ヒートポンプ
	if i, _ := eqpcatFind(Ecat.Refaca, catname, func(c *REFACA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, REFACOMP_TYPE, i, &Esys.Refa, NewREFA)
		C.Nout = 1
		C.Nin = 1
		return true
	}

	// mceqpcat.c:150行〜 配管・ダクト
	if i, Pipeca := eqpcatFind(Ecat.Pipeca, catname, func(c *PIPECA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, PIPEDUCT_TYPE, i, &Esys.Pipe, NewPIPE)

		if Pipeca.Type == PIPE_PDT {
			C.Nout = 1
			C.Nin = 1
		} else {
			C.Nout = 2
			C.Nin = 2
			C.Airpathcpy = true
		}

		return true
	}

	// mceqpcat.c:171行〜 蓄熱槽
	if i, _ := eqpcatFind(Ecat.Stankca, catname, func(c *STANKCA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, STANK_TYPE, i, &Esys.Stank, NewSTANK)

		return true
	}

	// mceqpcat.c:184行〜 熱交換器
	if i, _ := eqpcatFind(Ecat.Hexca, catname, func(c *HEXCA) string { return c.Name }); i >= 0 {
		eqpcatAdd(C, HEXCHANGR_TYPE, i, &Esys.Hex, NewHEX)

		C.Nout = 2
		C.Nin = 2
		C.Idi = []ELIOType{ELIO_C, ELIO_H} // CH
		C.Ido = []ELIOType{ELIO_C, ELIO_H} // CH

		return true
	}

	// mceqpcat.c:201行〜 ポンプ・ファン
	if i, Pumpca := eqpcatFind(Ecat.Pumpca, catname, func(c *PUMPCA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, PUMP_TYPE, i, &Esys.Pump, NewPUMP)

		if Pumpca.pftype == PUMP_PF {
			C.Nout = 1
			C.Nin = 1
		} else {
			C.Nout = 2
			C.Nin = 2
			C.Airpathcpy = true
		}

		return true
	}

	/*---- Satoh Debug VAV  2000/12/5 ----*/
	// mceqpcat.c:222行〜 VAV / VWV ユニット
	if i, Vavca := eqpcatFind(Ecat.Vavca, catname, func(c *VAVCA) string { return c.Name }); i >= 0 {
		eqptype := VWV_TYPE
		if Vavca.Type == VAV_PDT {
			eqptype = VAV_TYPE
		}
		eqpcatAdd(C, eqptype, i, &Esys.Vav, NewVAV)

		if Vavca.Type == VAV_PDT {
			C.Nout = 2
			C.Nin = 2
			// 温湿度計算のために出入り口数は2
			C.Airpathcpy = true
		} else {
			C.Nout = 1
			C.Nin = 1
		}

		return true
	}

	// Satoh OMVAV  2010/12/16
	// mceqpcat.c:253行〜 OMVAV
	if i, _ := eqpcatFind(Ecat.OMvavca, catname, func(c *OMVAVCA) string { return c.Name }); i >= 0 {
		eqpcatAdd(C, OMVAV_TYPE, i, &Esys.OMvav, NewOMVAV)
		C.Nout = 0
		C.Nin = 0

		return true
	}

	// mceqpcat.c:267行〜 電気蓄熱式暖房器
	if i, _ := eqpcatFind(Ecat.Stheatca, catname, func(c *STHEATCA) string { return c.Name }); i >= 0 {
		eqpcatAdd(C, STHEAT_TYPE, i, &Esys.Stheat, NewSTHEAT)

		// NOTE: たぶんここは 2が正しいのでは
		C.Nout = 3
		C.Nin = 3
		// 温湿度計算のために出入り口数は2
		C.Airpathcpy = true

		return true
	}

	// Satoh追加　デシカント槽　2013/10/23
	// mceqpcat.c:289行〜 デシカント槽
	if i, _ := eqpcatFind(Ecat.Desica, catname, func(c *DESICA) string { return c.name }); i >= 0 {
		eqpcatAdd(C, DESI_TYPE, i, &Esys.Desi, NewDESI)

		C.Nout = 2
		C.Nin = 2
		// 温湿度計算のために出入り口数は2
		C.Airpathcpy = true

		return true
	}

	// Satoh追加　気化冷却器　2013/10/27
	// mceqpcat.c:311行〜 気化冷却器
	if i, _ := eqpcatFind(Ecat.Evacca, catname, func(c *EVACCA) string { return c.Name }); i >= 0 {
		eqpcatAdd(C, EVAC_TYPE, i, &Esys.Evac, NewEVAC)
		C.Airpathcpy = true
		C.Nout = 4
		C.Nin = 4
		C.Idi = []ELIOType{ELIO_D, ELIO_d, ELIO_W, ELIO_w} // DdWw
		C.Ido = []ELIOType{ELIO_D, ELIO_d, ELIO_W, ELIO_w} // DdWw

		return true
	}

	// mceqpcat.c:328行〜 全熱交換器
	if i, _ := eqpcatFind(Ecat.Thexca, catname, func(c *THEXCA) string { return c.Name }); i >= 0 {
		eqpcatAdd(C, THEX_TYPE, i, &Esys.Thex, NewTHEX)
		C.Airpathcpy = true
		C.Nout = 4
		C.Nin = 4
		C.Idi = []ELIOType{ELIO_E, ELIO_e, ELIO_O, ELIO_o} // EeOo
		C.Ido = []ELIOType{ELIO_E, ELIO_e, ELIO_O, ELIO_o} // EeOo

		return true
	}

	return false
}

// eqpcatFind はカタログ cats から名称が catname に一致する最初の要素を探し、
// その添字と要素を返す。見つからなければ添字 -1 を返す。
// C 版 eqpcat() の `for (i = 0; i < Ecat->Nxxxca; i++, Xxxca++) if (strcmp(catname, Xxxca->name) == 0)` に当たる。
func eqpcatFind[T any](cats []T, catname string, name func(T) string) (int, T) {
	for i, ca := range cats {
		if catname == name(ca) {
			return i, ca
		}
	}
	var zero T
	return -1, zero
}

// eqpcatAdd は機器実体を1つ生成して Esys の該当スライス eqps に追加し、
// 要素 C に機器種別・カタログ番号・機器番号を設定する。
// C 版 eqpcat() の各ブロック冒頭 `C->eqptype = ...; C->ncat = i; C->neqp = Esys->Nxxx; Esys->Nxxx++;` に当たる。
func eqpcatAdd[E any](C *COMPNT, eqptype EqpType, ncat int, eqps *[]E, newEqp func() E) {
	C.Eqptype = eqptype
	C.Ncat = ncat
	C.Neqp = len(*eqps)
	*eqps = append(*eqps, newEqp())
}
