package eeslism

import (
	"fmt"
	"strings"
)

// 外表面方位デ－タの入力
//
// EXSRF セクションのトークン列を読み、外表面方位データ `Exsf` を構築する。
// 処理は次の2段に分割されている(doc/library_api_design.md 判断1)。
//
//	parseExsrf : トークン列 → ExsrfInput (DTO)
//	liftedExsrf: ExsrfInput (DTO) → Building
//	buildExsrf : Building → EXSFS (内部モデル)
//
// Building から直接モデルを組み立てたい場合は buildExsrf を単独で呼べばよい。
// テキスト経路も必ずこの2段を通るため、比較テストが DTO→構築 を毎回検証する。
func Exsfdata(section *EeTokens, dsn string, Exsf *EXSFS, Schdl *SCHDL, Simc *SIMCONTL) {
	buildExsrf(liftedExsrf(parseExsrf(section, Simc.msg())), Exsf, Schdl, Simc)
}

// parseExsrf は EXSRF セクションのトークン列を解釈して DTO を返す。
//
// ここでは字句解釈だけを行い、スケジュール名の解決・既定値の適用・
// 方位角の相対参照の解決・日射パラメータの事前計算は一切行わない(buildExsrf の担当)。
func parseExsrf(section *EeTokens, ferr msgOut) *ExsrfInput {
	in := new(ExsrfInput)

	var lines []int // in.Surfaces の元の行
	marked := false
	// 全体設定より前に定義した外表面のうち、既定値を固定済みのものの数(alo・r ごと)
	aloFixed, rgFixed := 0, 0

	for section.IsEnd() == false {
		// 論理行を取得
		line := section.GetLogicalLine()
		if len(line) == 0 {
			// セクション終端の '*' が無いまま入力が終わった(C版は読み続けて落ちる)
			inputErrorExit(ferr, "<Exsfdata>", "*", 1)
		}

		// "*"が出てきたら終了
		if line[0] == "*" {
			break
		}

		// 全体に対する設定(外表面名の位置に alo= か r= がある行)
		//
		// C版 Exsfdata は行の位置によらず、外表面名の位置に alo=・r= が来たら全体の既定値を
		// 書き換え、それ以降に定義する外表面だけがその値を引き継ぐ(外表面は定義した時点の
		// 既定値を持つ)。DTO の既定値は1つなので、全体設定より前に定義した外表面には、
		// その時点の既定値を外表面ごとの指定として書き込んでおく。
		if strings.HasPrefix(line[0], "alo=") || strings.HasPrefix(line[0], "r=") {
			if !marked {
				section.markLine(in, section.lastLine())
				marked = true
			}
			for _, s := range line {
				if strings.HasPrefix(s, "alo=") {
					// 外表面総合伝達率[W/m2K]
					spec := parseAloSpec(s[4:])
					if spec.Kind == AloSpecCalc && (in.AloDefault.Kind == AloSpecValue || in.AloDefault.Kind == AloSpecName) {
						// C版の全体の alo=Calc は alotype を 'V' にするだけで既定値(Exsf->alosch)を
						// 変えない(Htrcf は alotype を読まない)。先に指定した既定値がそのまま残る。
						continue
					}
					for ; aloFixed < len(in.Surfaces); aloFixed++ {
						sf := &in.Surfaces[aloFixed]
						// alo=Calc は C版でも既定値(のポインタ)を引き継ぐだけで、熱伝達率を変えない
						if sf.Alo.Kind == AloSpecUnset || sf.Alo.Kind == AloSpecCalc {
							sf.Alo = in.AloDefault
							if sf.Alo.Kind == AloSpecUnset || sf.Alo.Kind == AloSpecCalc {
								sf.Alo = AloValue(ALO)
							}
						}
					}
					in.AloDefault = spec
				} else if strings.HasPrefix(s, "r=") {
					// 全面地物の日射反射率[-]
					dfrg, err := readFloat(s[2:])
					if err != nil || dfrg < 0.0 || dfrg > 1.0 {
						// C版はメッセージを作るだけで出さずに preexit する(旧 Go 版は標準エラーに書いて止めていた)
						inputErrorExit(ferr, "<Exsfdata>", fmt.Sprintf("%s の設置値が不適切です(地面の日射反射率は 0 以上 1 以下の数値にしてください)", s), 1)
					}
					for ; rgFixed < len(in.Surfaces); rgFixed++ {
						sf := &in.Surfaces[rgFixed]
						// Hor・EarthSf は既定値を引き継がない(buildExsrf)
						if sf.GroundReflectance == nil && sf.Name != "Hor" && sf.Name != "EarthSf" {
							rg := in.GroundReflectance
							sf.GroundReflectance = &rg
						}
					}
					in.GroundReflectance = dfrg
				} else if s != ";" && s != "*" {
					// 全体の設定(alo= r=)の行に、それ以外の語がある(旧 Go 版は黙って読み捨てていた)
					inputErrorExit(ferr, "<Exsfdata>", fmt.Sprintf("%s 全体の設定の行には alo= と r= だけを書いてください(外表面は別の行に <外表面名> ... ; と書きます)", s), 1)
				}
			}
			continue
		}

		// 外表面名
		sf := ExsrfSurface{Name: line[0]}
		lines = append(lines, section.lastLine())

		for _, s := range line[1:max(len(line)-1, 1)] {
			st := strings.IndexRune(s, '=')
			if st == -1 {
				// C版は strchr(s,'=') の NULL を参照して落ちる
				inputErrorExit(ferr, "<Exsfdata>", s, 1)
			}

			key := s[:st]
			value := s[st+1:]

			if key == "a" {
				// *** 方位角 a ***
				sf.Azimuth = parseAzimuth(s, value, ferr)
			} else if key == "alo" {
				// *** 外表面熱伝達率 alo ***
				//
				// 注意: 同一行に alo= が複数書かれた場合、DTO では後勝ちに
				// 正規化される。C版は逐次代入なので `alo=25 alo=Calc` のような
				// 不正入力では「Alotype=V かつ Alo=25」という中間状態が残るが、
				// 書式仕様上 alo= は1面に1つであり、実データにも存在しない。
				sf.Alo = parseAloSpec(value)
			} else {
				// *** 傾斜角 t,日射反射率 r,地中深さ Z,土の熱拡散率 d ***
				dt, err := readFloat(value)
				if err != nil {
					// C版は atof で黙って 0 にする
					inputErrorExit(ferr, "<Exsfdata>", s, 1)
				}
				switch key {
				case "t":
					// 傾斜角[°]
					sf.Tilt = &dt
				case "r":
					// 全面地物の日射反射率[-]
					sf.GroundReflectance = &dt
				case "Z":
					// 地中深さ [m] (地下扱いになる)
					sf.GroundDepth = &dt
				case "d":
					// 土の熱拡散率 [m2/s]
					sf.SoilDiffusivity = &dt
				default:
					// C版は警告して読み捨てる
					inputErrorExit(ferr, "<Exsfdata>", fmt.Sprintf("%s %s 不明なキーです(a= t= r= Z= d= alo= のいずれか)", sf.Name, s), 1)
				}
			}
		}

		in.Surfaces = append(in.Surfaces, sf)
	}

	markLines(section, in.Surfaces, lines)
	return in
}

// parseAloSpec は `alo=` の右辺を解釈する。
// 数値・"Calc"・スケジュール名/内部変数名のいずれもが書ける。
func parseAloSpec(value string) AloSpec {
	if value == "Calc" {
		// 風速から計算する
		return AloCalc()
	}
	if v, err := readFloat(value); err == nil {
		// 数値指定
		return AloValue(v)
	}
	// スケジュール名 or 内部変数名 (解決は buildExsrf)
	return AloRef(value)
}

// parseAzimuth は `a=` の右辺を解釈する。
// token は "a=..." を含むトークン全体、value はその右辺。
func parseAzimuth(token string, value string, ferr msgOut) Azimuth {
	if dt, err := readFloat(value); err == nil {
		// 数値指定
		return AzimuthDeg(dt)
	}

	// 既定義の外表面名を基準とした相対指定
	// (C 版と同様、'+' を '-' より優先して最初の出現位置で分割する)
	if st := strings.IndexRune(token, '+'); st >= 0 {
		dt, err := readFloat(token[st+1:])
		if err != nil {
			inputErrorExit(ferr, "<Exsfdata>", token, 1)
		}
		return AzimuthFrom(token[2:st], dt)
	}
	if st := strings.IndexRune(token, '-'); st >= 0 {
		dt, err := readFloat(token[st+1:])
		if err != nil {
			inputErrorExit(ferr, "<Exsfdata>", token, 1)
		}
		return AzimuthFrom(token[2:st], -dt)
	}
	return AzimuthFrom(token[2:], 0.0)
}

// buildExsrf は Building の外表面(Exterior・ExteriorSurfaces)から内部モデル `Exsf` を構築する。
//
// テキスト経路(Exsfdata・buildModel。EXSRF の DTO を lift した Building)と Building 経路(Run)が
// 共有する唯一の構築処理(building_build.go)。ここで行うこと:
//   - スケジュール名 → `&Schdl.Val[k]` の名前解決
//   - 既定値の適用(セクション既定値、"Hor"/"EarthSf" の特別扱い、Exsfinit の初期値)
//   - 方位角の相対参照(`a=<name>±<deg>`)の解決(参照は名前に戻して前の外表面から探す)
//   - 日射計算用の三角関数値・天空形態係数の事前計算
func buildExsrf(b *Building, Exsf *EXSFS, Schdl *SCHDL, Simc *SIMCONTL) {
	var wa, wb, swa, cwa, swb, cwb float64
	refs := b.refs()

	// 外表面総合伝達率のデフォルト値
	Exsf.Alosch = envptr(fmt.Sprintf("%f", ALO), Simc, nil, nil, nil)
	Exsf.Alotype = Alotype_Fix // 固定値
	Exsf.Exs = make([]*EXSF, 0)

	var defaults ExteriorDefaults
	if b.Exterior != nil {
		defaults = *b.Exterior
	}

	// 全体に対する設定: 外表面総合伝達率[W/m2K]
	switch defaults.Alo.Kind {
	case AloSpecCalc:
		// 風速から計算する
		Exsf.Alotype = Alotype_V
	case AloSpecValue:
		Exsf.Alosch = CreateConstantValuePointer(defaults.Alo.Value)
		Exsf.Alotype = Alotype_Schedule
	case AloSpecName:
		name := refs.valuePtr(defaults.Alo.Ref)
		if p := schdlValPtr(Schdl, name, Simc.msg()); p != nil {
			// スケジュールに基づいて値を変化させる
			Exsf.Alosch = p
			Exsf.Alotype = Alotype_Schedule
		} else {
			// 内部変数名
			Exsf.Alosch = envptr(name, Simc, nil, nil, nil)
			if Exsf.Alosch == nil {
				// envptr が C版と同じ "xxxx  <名前>" を出し済み。C版は NULL のまま続行し、
				// 既定値を引き継いだ外表面の対流熱伝達率の計算(Htrcf)で落ちる。Go 版はここで停止する。
				Preexit(Simc.stdout())
				eeslismExit(1)
			}
			Exsf.Alotype = Alotype_Schedule
		}
	}

	// 全面地物の日射反射率（デフォルト値）
	dfrg := defaults.GroundReflectance

	for _, sf := range b.ExteriorSurfaces.items {

		// 外表面データの初期化
		ex := new(EXSF)
		Exsfinit(ex)
		ex.Name = sf.Name    // 外表面名
		ex.Alo = Exsf.Alosch // 外表面総合伝達率=デフォルト値

		// 特殊名 Hor, EarthSf への対応
		if sf.Name == "Hor" {
			// 水平面なので、傾斜角は0
			ex.Wb = 0.0
		} else if sf.Name == "EarthSf" {
			// 地表面境界を含むことをフラグに書き込む
			Exsf.EarthSrfFlg = true

			// 種別: 地表面
			ex.Typ = EXSFType_e
		} else {
			// 通常の表面の定義
			ex.Wb = 90.0 // 傾斜角=90°
			ex.Rg = dfrg // 日射反射率=デフォルト値
		}

		// *** 方位角 a ***
		switch sf.Azimuth.Kind {
		case AzimuthAbsolute:
			ex.Wa = sf.Azimuth.Degrees
		case AzimuthRelative:
			ref := lowerName(refs, &b.ExteriorSurfaces, sf.Azimuth.Ref, "外表面")
			var found_flag = false
			for _, exj := range Exsf.Exs {
				if exj.Name == ref {
					ex.Wa = exj.Wa + sf.Azimuth.Degrees
					found_flag = true
					break
				}
			}
			if !found_flag {
				// 方位角が数値でも、先に定義した外表面名(+/-角度)でもない。
				// C版は警告して方位角 0(南)のまま続ける。
				inputErrorExit(Simc.msg(), "<Exsfdata>", fmt.Sprintf("%s %s 方位角は数値か、先に定義した外表面名(<外表面名>+<角度> など)で書いてください",
					sf.Name, Azimuth{Kind: AzimuthRelative, Ref: ref, Degrees: sf.Azimuth.Degrees}.token()), 1)
			}
		}

		// *** 外表面熱伝達率 alo ***
		switch sf.Alo.Kind {
		case AloSpecCalc:
			// 風速から計算(C版も面ごとの alotype は記録するだけで読まない)
		case AloSpecValue:
			ex.Alo = CreateConstantValuePointer(sf.Alo.Value)
		case AloSpecName:
			// スケジュール
			name := refs.valuePtr(sf.Alo.Ref)
			if p := schdlValPtr(Schdl, name, Simc.msg()); p != nil {
				ex.Alo = p
			} else {
				ex.Alo = envptr(name, Simc, nil, nil, nil)
				if ex.Alo == nil {
					// envptr が C版と同じ "xxxx  <名前>" を出し済み。C版は NULL のまま
					// 続行して対流熱伝達率の計算で落ちる。Go 版はここで停止する。
					Preexit(Simc.stdout())
					eeslismExit(1)
				}
			}
		}

		// *** 傾斜角 t,日射反射率 r,地中深さ Z,土の熱拡散率 d ***
		if sf.Tilt != nil {
			// 傾斜角[°]
			ex.Wb = *sf.Tilt
		}
		if sf.GroundReflectance != nil {
			// 全面地物の日射反射率[-]
			ex.Rg = *sf.GroundReflectance
		}
		if sf.GroundDepth != nil {
			// 地中深さ [m]
			ex.Z = *sf.GroundDepth
			ex.Typ = EXSFType_E // 地下扱いにする
		}
		if sf.SoilDiffusivity != nil {
			// 土の熱拡散率 [m2/s]
			ex.Erdff = *sf.SoilDiffusivity
		}

		Exsf.Exs = append(Exsf.Exs, ex)
	}

	for _, ex := range Exsf.Exs {

		// 一般外表面 の場合は、日射に関するパラメータを計算する
		if ex.Typ == EXSFType_S {
			rad := PI / 180.
			wa = ex.Wa * rad          // 方位角	[rad]
			wb = ex.Wb * rad          // 傾斜角	[rad]
			cwa = mathCos(wa)         // 方位角の余弦
			swa = mathSin(wa)         // 方位角の正弦
			cwb = mathCos(wb)         // 傾斜角の余弦
			swb = mathSin(wb)         // 傾斜角の正弦
			ex.Cwa = cwa              // = 方位角の余弦
			ex.Swa = swa              // = 方位角の正弦
			ex.Swb = swb              // = 傾斜角の正弦
			ex.Wz = cwb               // = 傾斜角の余弦
			ex.Ww = swb * swa         // = 傾斜角の正弦 ×  方位角の正弦
			ex.Ws = swb * cwa         // = 傾斜角の正弦 ×  方位角の余弦
			ex.CbSa = cwb * swa       // = 傾斜角の余弦 ×  方位角の正弦
			ex.CbCa = cwb * cwa       // = 傾斜角の余弦 ×  方位角の正弦
			ex.Fs = 0.5 * (1.0 + cwb) // 天空を見る形態係数
		}
	}
}

// schdlValPtr は設定値スケジュール名 name に対応する値へのポインタを返す。
// 見つからない場合(および Schdl が未設定の場合)は nil を返す。
//
// DTO が持つのは名前だけなので、`&Schdl.Val[k]` というアドレス共有は
// この関数(=構築側)に閉じ込められる。
func schdlValPtr(Schdl *SCHDL, name string, ferr msgOut) *float64 {
	if Schdl == nil {
		return nil
	}
	k, err := idsch(name, Schdl.Sch, "", ferr)
	if err != nil {
		return nil
	}
	return &Schdl.Val[k]
}

/*  外表面入射日射量の計算    */
func (exsf *EXSFS) Exsfsol(Wd *WDAT) {
	for _, ex := range exsf.Exs {

		if ex.Typ == EXSFType_S {
			// 入射角のcos
			cinc := Wd.Sh*ex.Wz + Wd.Sw*ex.Ww + Wd.Ss*ex.Ws

			if cinc > 0.0 {
				// 太陽が出ている場合

				// プロファイル角の計算
				ex.Tprof = (Wd.Sh*ex.Swb - Wd.Sw*ex.CbSa - Wd.Ss*ex.CbCa) / cinc
				ex.Prof = mathAtan(ex.Tprof)

				// 見かけの方位角の計算
				ex.Tazm = (Wd.Sw*ex.Cwa - Wd.Ss*ex.Swa) / cinc
				ex.Gamma = mathAtan(ex.Tazm)
				ex.Cinc = cinc
			} else {
				// 太陽が出ていない場合
				ex.Prof = 0.0
				ex.Gamma = 0.0
				ex.Cinc = 0.0
			}

			// 日射量の計算
			ex.Idre = Wd.Idn * ex.Cinc                         // 直逹日射  [W/m2]
			ex.Idf = Wd.Isky*ex.Fs + ex.Rg*Wd.Ihor*(1.0-ex.Fs) // 拡散日射  [W/m2]
			ex.Iw = ex.Idre + ex.Idf                           // 全日射    [W/m2]
			ex.Rn = Wd.RN * ex.Fs                              // 夜間輻射  [W/m2]
		}
	}
}

// ガラス日射熱取得の計算
// 入力:
//
//	面積 Ag [m2]
//	日射総合取得率 tgtn [-]
//	吸収日射取得率 Bn [-]
//	入射角のcos cinc [-]
//	********** Fsdw
//	直逹日射 Idr [W/m2]
//	拡散日射 Idf [W/m2]
//
// 出力:
//
//	透過日射熱取得 Qgt [W]
//	吸収日射熱取得 Qga [W]
func Glasstga(Ag, tgtn, Bn, cinc, Fsdw, Idr, Idf float64, Cidtype string, Profile, Gamma float64, ferr msgOut) (Qgt, Qga float64) {
	var Cid, Cidf, Bid, Bidf float64

	Cid = 0.0
	Bid = 0.0
	Cidf = 0.01
	Bidf = 0.0

	// 標準
	if Cidtype == "N" {
		Cid = Glscid(cinc)
		Cidf = 0.91

		Bid = Cid
		Bidf = Cidf
	} else {
		fmt.Fprintf(ferr.stdout(), "xxxxx <eebslib.c  CidType=%s\n", Cidtype)
	}

	// 透過日射量の計算
	Qt := Ag * (Cid*Idr*(1.0-Fsdw) + Cidf*Idf)

	// 吸収日射量の計算
	Qb := Ag * (Bid*Idr*(1.0-Fsdw) + Bidf*Idf)

	Qgt = Qt * tgtn
	Qga = Qb * Bn

	return Qgt, Qga
}

// ガラスの直達日射透過率標準特性
// 入力:
//
//	入射角のcos cinc [-]
//
// 出力:
//
//	ガラスの直達日射透過率標準特性 Cid [-]
func Glscid(cinc float64) float64 {
	return dmax(0, cinc*(3.4167+cinc*(-4.389+cinc*(2.4948-0.5224*cinc))))
}
