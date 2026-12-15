package eeslism

import (
	"context"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// データセットが `*`(TITLE は `;`)で閉じられないまま入力が終わったときの入力エラー
// (parseInputDocument の sectionHasEnd・roomSectionClosed・sectionUnclosedError)。
// C版は eespre が入力の最後の語の末尾2文字を ` *` に書き換えたものを読むので、
// 落ちる(139)・止まらない(時間切れ)・最後の語を切り詰めたまま計算する、のどれかになる。

// covTruncate は path の中身のうち marker から後を tail に置き換える置換を返す(入力の最後を切る)。
func covTruncate(t *testing.T, path, marker, tail string) [][2]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, marker)
	if i < 0 {
		t.Fatalf("%s does not contain %q", path, marker)
	}
	return [][2]string{{s[i:], tail}}
}

func unclosedMsg(name string) string {
	return "xxx <Eeinput> xxx " + name + ": データセット " + name + " が * で閉じられないまま入力が終わっています。データセットの最後の文を ; で終え、次の行に * を書いてください\n"
}

func TestEntry_SectionUnclosedAtEOF(t *testing.T) {
	const tvalv = "\tTVALV HotValv -init 0.5 -Tout Tdhw ;\n"
	cases := []covCase{
		// 報告された形: 入力の最後が `TVALV ... -Tout Tdhw` で `;` も `*` も無い(C は 139)
		covEC("CONTL_TVALV_no_semicolon_no_star", covValv,
			[][2]string{{tvalv, ""}, {"2400 ;\n*\n*\n", "2400 ;\n\tTVALV HotValv -init 0.5 -Tout Tdhw\n"}},
			unclosedMsg("CONTL"), "C は Tdhw を Td に切り詰めて読み、セグメンテーション違反(139)"),
		covEC("CONTL_no_star", covValv,
			[][2]string{{tvalv, ""}, {"2400 ;\n*\n*\n", "2400 ;\n" + tvalv}},
			unclosedMsg("CONTL"), "C は ; を * に書き換えて読み、セグメンテーション違反(139)"),
		covEC("CONTL_no_star_vwv_test2", covVWV2, covR1("Boiler_Tout=50 ;\n*\n*\n", "Boiler_Tout=50 ;\n"),
			unclosedMsg("CONTL"), ""),
		covEC("GDAT", covVWV2, covTruncate(t, covVWV2, "*\n\nEXSRF", ""), unclosedMsg("GDAT"), "C は止まらない(時間切れ)"),
		covEC("SYSCMP", covVWV2, covTruncate(t, covVWV2, "*\n\nSYSPTH", ""), unclosedMsg("SYSCMP"), "C は止まらない(時間切れ)"),
		covEC("SYSPTH_no_semicolon", covVWV2, covTruncate(t, covVWV2, " > ;\n*\n\nCONTL", " >\n"), unclosedMsg("SYSPTH"), ""),
		// 室は `*` で閉じたが ROOM の `*` が無い(Go の旧実装は「Room= 部位がありません」)
		covEC("ROOM_outer", covVWV2, covTruncate(t, covVWV2, "\t*\n*\n\nEQPCAT", "\t*\n"), unclosedMsg("ROOM"), "C は正常終了する"),
		covEC("ROOM_room", covVWV2, covTruncate(t, covVWV2, "\t*\n*\n\nEQPCAT", ""), unclosedMsg("ROOM"), "C は止まらない(時間切れ)"),
		// データセット名だけで入力が終わった(以前は「データセット名ではありません」と出ていた)
		covEC("name_only", covVWV2, covTruncate(t, covVWV2, "CONTL\n", "CONTL\n"), unclosedMsg("CONTL"), ""),
		covEC("TITLE_no_semicolon", covVWV2, covTruncate(t, covVWV2, " ;\n\nGDAT", "\n"),
			"xxx <Eeinput> xxx TITLE: データセット TITLE が ; で閉じられないまま入力が終わっています。題目の後に ; を書いてください\n", "C は落ちる(139)"),
		// CONTL を閉じる `*` はあるが、最後の TVALV の文に `;` が無い
		covEC("CONTL_TVALV_no_semicolon_before_star", covValv,
			[][2]string{{tvalv, ""}, {"2400 ;\n*\n*\n", "2400 ;\n\tTVALV HotValv -init 0.5 -Tout Tdhw\n*\n"}},
			"xxx <Contrldata> xxx TVALV HotValv: 文の終わりの ; がありません(CONTL の文は ; で終えてください)\n", "C はセグメンテーション違反(139)"),
		covEC("CONTL_TVALV_no_semicolon_before_stars", covValv,
			[][2]string{{tvalv, ""}, {"2400 ;\n*\n*\n", "2400 ;\n\tTVALV HotValv -init 0.5 -Tout Tdhw\n*\n*\n"}},
			"xxx <Contrldata> xxx TVALV HotValv: 文の終わりの ; がありません(CONTL の文は ; で終えてください)\n", "C はセグメンテーション違反(139)"),
		// スケジュールの行が `;` で終わらない
		covEC("schedule_line_no_semicolon", covValv, covR1("2400 ;\n*\n*\n", "2400\n"),
			"xxx <eespre> xxx %s -v Tbo 000-(60.0)-2400: %s の行が ; で終わっていません(行の最後に ; を書いてください)\n", ""),
	}
	runCovCases(t, cases)
}

// 入力末尾の `*`(最後のデータセットの後の `*`)は省略できる(C版も正常終了し、.es は同じ)。
func TestEntry_FinalStarOptional(t *testing.T) {
	for _, tc := range []inputErrorCase{
		{name: "valv_test", src: covValv, replace: covR1("2400 ;\n*\n*\n", "2400 ;\n*\n")},
		{name: "vwv_test2", src: covVWV2, replace: covR1("Boiler_Tout=50 ;\n*\n*\n", "Boiler_Tout=50 ;\n*\n")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			err := EntryContext(context.Background(), "fuzz.txt", ".", EntryOptions{
				Stdout:    &out,
				InputFS:   fstest.MapFS{"fuzz.txt": {Data: []byte(inputErrorInput(t, tc))}},
				CatalogFS: inputErrorCatalog(t, tc),
				Output:    NewMemOutput(),
			})
			if err != nil {
				t.Fatalf("Entry error = %v\n%s", err, out.String())
			}
		})
	}
}

// 水の流入境界 _CW を空気の経路(-f A・a)の先頭に置く・水の経路の途中や末尾に置くのは入力エラー
// (pelmco・pelmci。_OA の案内 pelmHint と揃える)。C版はどれも黙って計算して正常終了する。
func TestEntry_CityWaterPlacement(t *testing.T) {
	const midHint = "(流入境界 FLI は経路の先頭にしか置けません)"
	runCovCases(t, []covCase{
		covEC("CW_at_head_of_air_path", covVWV,
			covR1("> (0.05) _OA HeatingCoil", "> (0.05) _CW HeatingCoil"),
			"xxx Pathdata <pelmco> xxx _CW: 経路の流体に合う _CW の出口がありません(流入境界 _CW は水(-f W)の流入境界なので、空気(-f A)の経路には置けません)",
			"C は給水温度の空気として計算し、正常終了する"),
		covEC("CW_at_head_of_air_temperature_path", covVWV,
			[][2]string{{"AirPath -sys A -f A", "AirPath -sys A -f a"}, {"> (0.05) _OA HeatingCoil", "> (0.05) _CW HeatingCoil"}},
			"xxx Pathdata <pelmco> xxx _CW: 経路の流体に合う _CW の出口がありません(流入境界 _CW は水(-f W)の流入境界なので、温度だけの空気(-f a)の経路には置けません)",
			"C は給水温度の空気として計算し、正常終了する(利用者の `t=` だけの FLI は -f a に置ける)"),
		covEC("CW_in_middle_of_water_path", covVWV,
			covR1("> (0.01) Boiler VWVUnit HeatingCoil >", "> (0.01) Boiler _CW VWVUnit HeatingCoil >"),
			"xxx Pathdata <pelmci> xxx _CW: 経路の流体に合う _CW の入口がありません"+midHint,
			"C は正常終了する"),
		covEC("CW_at_tail_of_water_path", covVWV,
			covR1("> (0.01) Boiler VWVUnit HeatingCoil >", "> (0.01) Boiler VWVUnit HeatingCoil _CW >"),
			"xxx Pathdata <pelmci> xxx _CW: 経路の流体に合う _CW の入口がありません"+midHint,
			"C は正常終了する"),
		// 利用者の `t=` だけの FLI は、温度と湿度を計算する -f A の経路には置けない
		// (温度だけの -f a の経路には置ける。比較ケース L2_equipment/flin_air_temp)
		covEC("water_FLI_at_head_of_air_path", covVWV,
			[][2]string{{"\tVWVUnit -c vwvcat", "\tTin -type FLI -V t=Ta * ;\n\tVWVUnit -c vwvcat"}, {"> (0.05) _OA HeatingCoil", "> (0.05) Tin HeatingCoil"}},
			"xxx Pathdata <pelmco> xxx Tin: 経路の流体に合う Tin の出口がありません(流入境界 Tin は水(-f W)か温度だけの空気(-f a)の流入境界なので、空気(-f A)の経路には置けません)",
			"C は Tin の温度の空気として計算し、正常終了する(湿度の経路 .x には Tin が写されない)"),
	})
}
