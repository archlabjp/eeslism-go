//go:build !cmath

// TestComparisonBytes の許可リスト: Go の math パッケージで計算した場合(既定のビルド)
package eeslism

// comparisonByteAllowLibm は Go の math と C の libm(exp・log・pow 等)の最下位ビットの差が
// .es に現れたもの。物理量としての差は無い。現れ方は次の5通り:
//
//   - catPeakTime: 同じ値が複数の時刻に現れた最大値・最小値の時刻(種別 h)の選び方
//   - catNegZero: 0 に丸められる値の符号("-0.00" と "0.00")
//   - catHourCount: 0 に丸められる程度の値を時間数(種別 H)に数えるかどうか
//   - catLastDigit: 値の最終桁が 1 だけ違う(丸めの境目に当たった値)
//   - catCancelResidual: ほぼ打ち消し合う和の丸め残差(C・Go とも |値| < 1e-12)
//
// -tags cmath でビルドすると、ここにあるファイルはすべて C版とバイト一致する(2026-12 確認)。
// そのため cmath 版の同名変数(comparison_bytes_allow_cmath_test.go)は空にしてある。
// メインと variants に同じ入力の基準値があるケース(evpcooling・omvav・vav_cooling・L4_annual/standard_house)は両方に登録する。
var comparisonByteAllowLibm = []byteAllowEntry{
	// L2_equipment/air_collector
	{"L2_equipment/air_collector", "air_collector_test_dc.es", catHourCount, "2 字句(2026-12 時点)"},
	{"L2_equipment/air_collector", "air_collector_test_dc.es", catNegZero, "2 字句(2026-12 時点)"},
	{"L2_equipment/air_collector", "air_collector_test_dc.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/air_collector", "air_collector_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	{"L2_equipment/air_collector", "air_collector_test_sc.es", catNegZero, "4 字句(2026-12 時点)"},
	// L2_equipment/evpcooling
	{"L2_equipment/evpcooling", "evpcooling_test_dr.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L2_equipment/evpcooling/variants/evpcooling_test
	{"L2_equipment/evpcooling/variants/evpcooling_test", "evpcooling_test_dr.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L2_equipment/fan(ファンの Q は全時刻 150W。最大の時刻が最下位ビットで変わる)
	{"L2_equipment/fan", "fan_test_dc.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/fan", "fan_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L2_equipment/fan/variants/fan_test
	{"L2_equipment/fan/variants/fan_test", "fan_test_dc.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/fan/variants/fan_test", "fan_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L2_equipment/hcld_simple
	{"L2_equipment/hcld_simple", "hcld_simple_test_dr.es", catHourCount, "8 字句(2026-12 時点)"},
	{"L2_equipment/hcld_simple", "hcld_simple_test_dr.es", catPeakTime, "10 字句(2026-12 時点)"},
	{"L2_equipment/hcld_simple", "hcld_simple_test_mr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcld_simple", "hcld_simple_test_mr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcld_simple", "hcld_simple_test_rm.es", catNegZero, "30 字句(2026-12 時点)"},
	// L2_equipment/hcldw_boiler
	{"L2_equipment/hcldw_boiler", "hcldw_boiler_test_dr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler", "hcldw_boiler_test_dr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler", "hcldw_boiler_test_mr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler", "hcldw_boiler_test_rm.es", catNegZero, "2 字句(2026-12 時点)"},
	// L2_equipment/hcldw_boiler/variants/hcldw_boiler_cooling_test
	{"L2_equipment/hcldw_boiler/variants/hcldw_boiler_cooling_test", "hcldw_boiler_cooling_test_dr.es", catHourCount, "8 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler/variants/hcldw_boiler_cooling_test", "hcldw_boiler_cooling_test_dr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler/variants/hcldw_boiler_cooling_test", "hcldw_boiler_cooling_test_mr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler/variants/hcldw_boiler_cooling_test", "hcldw_boiler_cooling_test_mr.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/hcldw_boiler/variants/hcldw_boiler_cooling_test", "hcldw_boiler_cooling_test_rm.es", catNegZero, "6 字句(2026-12 時点)"},
	// L2_equipment/omvav
	{"L2_equipment/omvav", "omvav_test_dc.es", catNegZero, "1 字句(2026-12 時点)"},
	{"L2_equipment/omvav", "omvav_test_sc.es", catNegZero, "1 字句(2026-12 時点)"},
	// L2_equipment/omvav/variants/omvav_test
	{"L2_equipment/omvav/variants/omvav_test", "omvav_test_dc.es", catNegZero, "1 字句(2026-12 時点)"},
	{"L2_equipment/omvav/variants/omvav_test", "omvav_test_sc.es", catNegZero, "1 字句(2026-12 時点)"},
	// L2_equipment/pump_pipe/variants/pipe_room_test
	{"L2_equipment/pump_pipe/variants/pipe_room_test", "pipe_room_test_dc.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/pump_pipe/variants/pipe_room_test", "pipe_room_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L2_equipment/rmac_overload
	{"L2_equipment/rmac_overload", "rmac_overload_test_dr.es", catHourCount, "8 字句(2026-12 時点)"},
	{"L2_equipment/rmac_overload", "rmac_overload_test_dr.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/rmac_overload", "rmac_overload_test_mr.es", catHourCount, "2 字句(2026-12 時点)"},
	{"L2_equipment/rmac_overload", "rmac_overload_test_mr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/rmac_overload", "rmac_overload_test_rm.es", catNegZero, "4 字句(2026-12 時点)"},
	// L2_equipment/room_humidity_load
	{"L2_equipment/room_humidity_load", "room_humidity_load_test_dr.es", catHourCount, "9 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load", "room_humidity_load_test_dr.es", catPeakTime, "9 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load", "room_humidity_load_test_mr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load", "room_humidity_load_test_mr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load", "room_humidity_load_test_rm.es", catNegZero, "20 字句(2026-12 時点)"},
	// L2_equipment/room_humidity_load/variants/room_humidity_rh_test
	{"L2_equipment/room_humidity_load/variants/room_humidity_rh_test", "room_humidity_rh_test_dr.es", catHourCount, "8 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_rh_test", "room_humidity_rh_test_dr.es", catPeakTime, "9 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_rh_test", "room_humidity_rh_test_mr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_rh_test", "room_humidity_rh_test_mr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_rh_test", "room_humidity_rh_test_rm.es", catNegZero, "26 字句(2026-12 時点)"},
	// L2_equipment/room_humidity_load/variants/room_humidity_tdp_test
	{"L2_equipment/room_humidity_load/variants/room_humidity_tdp_test", "room_humidity_tdp_test_dr.es", catHourCount, "10 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_tdp_test", "room_humidity_tdp_test_dr.es", catPeakTime, "8 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_tdp_test", "room_humidity_tdp_test_mr.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_tdp_test", "room_humidity_tdp_test_mr.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/room_humidity_load/variants/room_humidity_tdp_test", "room_humidity_tdp_test_rm.es", catNegZero, "26 字句(2026-12 時点)"},
	// L2_equipment/solar_collector
	{"L2_equipment/solar_collector", "solar_collector_test_dc.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L2_equipment/vav_cooling
	{"L2_equipment/vav_cooling", "vav_cooling_test_dc.es", catHourCount, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling", "vav_cooling_test_dc.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling", "vav_cooling_test_dr.es", catPeakTime, "5 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling", "vav_cooling_test_mc.es", catHourCount, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling", "vav_cooling_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling", "vav_cooling_test_mr.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling", "vav_cooling_test_sc.es", catNegZero, "1 字句(2026-12 時点)"},
	// L2_equipment/vav_cooling/variants/vav_cooling_test
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_dc.es", catHourCount, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_dc.es", catPeakTime, "4 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_dr.es", catPeakTime, "5 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_mc.es", catHourCount, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_mr.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/vav_cooling/variants/vav_cooling_test", "vav_cooling_test_sc.es", catNegZero, "1 字句(2026-12 時点)"},
	// L2_equipment/vav_modulating
	{"L2_equipment/vav_modulating", "vav_modulating_test_dc.es", catHourCount, "4 字句(2026-12 時点)"},
	{"L2_equipment/vav_modulating", "vav_modulating_test_dc.es", catPeakTime, "5 字句(2026-12 時点)"},
	{"L2_equipment/vav_modulating", "vav_modulating_test_dr.es", catPeakTime, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_modulating", "vav_modulating_test_mc.es", catHourCount, "1 字句(2026-12 時点)"},
	{"L2_equipment/vav_modulating", "vav_modulating_test_mc.es", catPeakTime, "2 字句(2026-12 時点)"},
	{"L2_equipment/vav_modulating", "vav_modulating_test_sc.es", catNegZero, "4 字句(2026-12 時点)"},
	// L3_system/radiant_floor
	{"L3_system/radiant_floor", "radiant_floor_test_dc.es", catPeakTime, "6 字句(2026-12 時点)"},
	{"L3_system/radiant_floor", "radiant_floor_test_mc.es", catPeakTime, "3 字句(2026-12 時点)"},
	// L3_system/radiant_floor/variants/radiant_floor(ボイラは能力上限 3200W に張り付き、最大の時刻が最下位ビットで変わる)
	{"L3_system/radiant_floor/variants/radiant_floor", "radiant_floor_dc.es", catPeakTime, "42 字句(2026-12 時点)"},
	// L3_system/radiant_floor/variants/radiant_floor_debug
	{"L3_system/radiant_floor/variants/radiant_floor_debug", "radiant_floor_debug_dc.es", catPeakTime, "6 字句(2026-12 時点)"},
	{"L3_system/radiant_floor/variants/radiant_floor_debug", "radiant_floor_debug_mc.es", catPeakTime, "3 字句(2026-12 時点)"},
	// L3_system/radiant_floor/variants/radiant_floor_month
	{"L3_system/radiant_floor/variants/radiant_floor_month", "radiant_floor_month_dc.es", catPeakTime, "42 字句(2026-12 時点)"},
	{"L3_system/radiant_floor/variants/radiant_floor_month", "radiant_floor_month_mc.es", catPeakTime, "3 字句(2026-12 時点)"},
	// L3_system/radiant_floor/variants/radiant_floor_simple
	{"L3_system/radiant_floor/variants/radiant_floor_simple", "radiant_floor_simple_dc.es", catPeakTime, "9 字句(2026-12 時点)"},
	// L3_system/radiant_floor/variants/radiant_simple
	{"L3_system/radiant_floor/variants/radiant_simple", "radiant_simple_dc.es", catPeakTime, "3 字句(2026-12 時点)"},
	{"L3_system/radiant_floor/variants/radiant_simple", "radiant_simple_mc.es", catPeakTime, "3 字句(2026-12 時点)"},
	// L3_system/solar_wall(ファンの Q は運転中の全時刻 100W。最大の時刻が最下位ビットで変わる)
	{"L3_system/solar_wall", "solar_wall_test_dc.es", catPeakTime, "1 字句(2026-12 時点)"},
	{"L3_system/solar_wall", "solar_wall_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L3_system/solar_wall/variants/solar_wall_test
	{"L3_system/solar_wall/variants/solar_wall_test", "solar_wall_test_dc.es", catPeakTime, "1 字句(2026-12 時点)"},
	{"L3_system/solar_wall/variants/solar_wall_test", "solar_wall_test_mc.es", catPeakTime, "1 字句(2026-12 時点)"},
	// L4_annual/standard_house(HCLD 4台を運転させた入力。室温が設定値に張り付くので、日・月の最大最小の時刻、
	// 0 付近の符号と時間数が最下位ビットで分かれる。_sfq は 1 字句だけ最終桁が 1 違う。
	// _dqr は室の蓄熱量 LD_Qsto の日積算が日の始めと終わりの室温が設定値に張り付く日にほぼ 0 になり、その残差が違う)
	{"L4_annual/standard_house", "annual_test_dqr.es", catCancelResidual, "86 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_dr.es", catHourCount, "2240 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_dr.es", catNegZero, "154 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_dr.es", catPeakTime, "1722 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_mr.es", catHourCount, "132 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_mr.es", catNegZero, "4 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_mr.es", catPeakTime, "102 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_rm.es", catNegZero, "7873 字句(2026-12 時点)"},
	{"L4_annual/standard_house", "annual_test_sfq.es", catLastDigit, "1 字句(2026-12 時点)"},
	// L4_annual/standard_house/variants/annual_test(standard_house と同じ入力)
	{"L4_annual/standard_house/variants/annual_test", "annual_test_dqr.es", catCancelResidual, "86 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_dr.es", catHourCount, "2240 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_dr.es", catNegZero, "154 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_dr.es", catPeakTime, "1722 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_mr.es", catHourCount, "132 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_mr.es", catNegZero, "4 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_mr.es", catPeakTime, "102 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_rm.es", catNegZero, "7873 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/annual_test", "annual_test_sfq.es", catLastDigit, "1 字句(2026-12 時点)"},
	// L4_annual/standard_house/variants/vav_annual_test
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_dc.es", catHourCount, "128 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_dc.es", catNegZero, "32 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_dc.es", catPeakTime, "315 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_dr.es", catNegZero, "16 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_dr.es", catPeakTime, "367 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_mc.es", catHourCount, "11 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_mc.es", catPeakTime, "17 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_mr.es", catPeakTime, "16 字句(2026-12 時点)"},
	{"L4_annual/standard_house/variants/vav_annual_test", "vav_annual_test_sc.es", catNegZero, "96 字句(2026-12 時点)"},
}
