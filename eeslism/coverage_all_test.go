package eeslism

import (
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

// runSingleTest runs a single test file with panic recovery
func runSingleTest(t *testing.T, testFile, eflPath string) {
	var entryErr error
	var stdout strings.Builder
	func() {
		// panic を回収して、それまでの stdout の検証まで到達できるようにする
		defer func() {
			if r := recover(); r != nil {
				t.Logf("Panic recovered: %v\nStack trace:\n%s", r, debug.Stack())
			}
		}()
		ResetGlobalState()
		entryErr = EntryWithOptions(testFile, eflPath, EntryOptions{Stdout: &stdout, Stderr: os.Stderr})
		if entryErr != nil {
			t.Logf("Entry returned error: %v", entryErr)
		}
	}()
	// C版が exit していた致命的エラー(*ExitError)で終わった場合、標準出力には
	// C版と同じ診断出力(Matinv の係数行列ダンプ等)が出るため allowlist 検証はしない
	var ee *ExitError
	if errors.As(entryErr, &ee) {
		return
	}
	// stdout がデバッグ print 等で汚染されていないことを検証(stdout_guard_test.go)
	assertStdoutClean(t, stdout.String())
}

// TestCoverage_AllComparisonCases runs all comparison test cases to measure coverage
func TestCoverage_AllComparisonCases(t *testing.T) {
	baseDir := "../tests/comparison/testdata"
	eflPath := "../Base"

	testFiles := []string{
		// L1_basic
		"L1_basic/control_variations/control_test.txt",
		"L1_basic/coordnt_sblk/sblk_test.txt",
		"L1_basic/debug_options/debug_test.txt",
		"L1_basic/simple_room_envelope/simple_room_test.txt",
		"L1_basic/simple_room_full/simple_room_full_test.txt",
		"L1_basic/simple_room_internal_heat/simple_room_internal_heat_test.txt",
		"L1_basic/simple_room_schedule/simple_room_schedule_test.txt",
		"L1_basic/simple_room_vent/simple_room_vent_test.txt",
		"L1_basic/simple_room_natural_convection/simple_room_natural_convection_test.txt",
		"L1_basic/simple_room_vent_scheduled/simple_room_vent_scheduled_test.txt",
		"L1_basic/simple_room_window_switch/simple_room_window_switch_test.txt",
		// L2_equipment
		"L2_equipment/air_collector/air_collector_test.txt",
		"L2_equipment/boiler_heating/boiler_test.txt",
		"L2_equipment/boiler_heating/pathvptr_plist_test.txt",
		"L2_equipment/boiler_heating/vcfile_qo_test.txt",
		"L2_equipment/cooling_coil/hcc_test.txt",
		"L2_equipment/cooling_coil/hcc_ka_test.txt",
		"L2_equipment/cooling_coil/hcc_wet_test.txt",
		"L2_equipment/coordnt/coordnt_test.txt",
		"L2_equipment/coordnt_sblk/coordnt_sblk_test.txt",
		"L2_equipment/coordnt_sblk/coordnt_sblk_test_barukoni.txt",
		"L2_equipment/coordnt_sblk/coordnt_sblk_test_hisasi.txt",
		"L2_equipment/coordnt_sblk/coordnt_sblk_test_madohiyoke.txt",
		"L2_equipment/coordnt_sblk/coordnt_sblk_test_sodekabe.txt",
		"L2_equipment/coordnt_wd/coordnt_wd_test.txt",
		"L2_equipment/coordnt_wd/coordnt_wd_test_bdp_exs.txt",
		"L2_equipment/coordnt_wd/coordnt_wd_test_multi_rmp.txt",
		"L2_equipment/desiccant/desiccant_test.txt",
		"L2_equipment/desiccant/desivptr_test.txt",
		"L2_equipment/divid/divid_test.txt",
		"L2_equipment/duct/duct_test.txt",
		"L2_equipment/evpcooling/evpcooling_test.txt",
		"L2_equipment/evpcooling/evpcooling_on_test.txt",
		"L2_equipment/fan/fan_test.txt",
		"L2_equipment/heat_pump/heat_pump_test.txt",
		"L2_equipment/heat_pump/refaswptr_test.txt",
		"L2_equipment/heat_pump_cooling/heat_pump_cooling_test.txt",
		"L2_equipment/helm/helm_test.txt",
		"L2_equipment/hex/hex_test.txt",
		"L2_equipment/obs/obs_test.txt",
		"L2_equipment/obs_triangle/obs_triangle_test.txt",
		"L2_equipment/omvav/omvav_test.txt",
		"L2_equipment/polygon/polygon_test.txt",
		"L2_equipment/polygon_rmp/polygon_rmp_test.txt",
		"L2_equipment/pump_pipe/pump_pipe_test.txt",
		"L2_equipment/pump_pipe/pipe_load_test.txt",
		"L2_equipment/pump_pipe/pipe_room_test.txt",
		"L2_equipment/pump_pipe/pipevptr_test.txt",
		"L2_equipment/pump_pipe/solar_pump_test.txt",
		"L2_equipment/pv/pv_test.txt",
		"L2_equipment/qmeas/qmeas_test.txt",
		"L2_equipment/qmeas/qmeas_air_test.txt",
		"L2_equipment/hcld_simple/hcld_simple_test.txt",
		"L2_equipment/rmac/rmac_test.txt",
		"L2_equipment/rmac/rmac_heating_test.txt",
		"L2_equipment/rmac/rmac_xout_test.txt",
		"L2_equipment/solar_collector/solar_collector_test.txt",
		"L2_equipment/solar_collector/collvptr_test.txt",
		"L2_equipment/solar_collector/minimal_collector_test.txt",
		"L2_equipment/stheat/stheat_test.txt",
		"L2_equipment/stheat/stheat_env_test.txt",
		"L2_equipment/stheat/stheat_pcm_test.txt",
		"L2_equipment/stheat/stheatvptr_test.txt",
		"L2_equipment/storage_tank/storage_tank_test.txt",
		"L2_equipment/storage_tank/storage_tank_stratified_test.txt",
		"L2_equipment/storage_tank/stankvptr_test.txt",
		"L2_equipment/storage_tank/storage_tank_coil_test.txt",
		"L2_equipment/comfort/comfort_test.txt",
		"L2_equipment/sunbrk/sunbrk_test.txt",
		"L2_equipment/sunbrk_type_hl/sunbrk_type_hl_test.txt",
		"L2_equipment/thex/thex_test.txt",
		"L2_equipment/thex/thex_sched_test.txt",
		"L2_equipment/thex/thex_sensible_test.txt",
		"L2_equipment/tree_shadow/tree_shadow_test.txt",
		"L2_equipment/tree_shadow_seasonal/tree_shadow_seasonal_test.txt",
		"L2_equipment/valv/valv_test.txt",
		"L2_equipment/valv/valv_monitor_test.txt",
		"L2_equipment/valv/valv_single_test.txt",
		"L2_equipment/valv/valvvptr_test.txt",
		"L2_equipment/vav/vav_test.txt",
		"L2_equipment/vav/basic_test.txt",
		"L2_equipment/vav/vwv_simple_test.txt",
		"L2_equipment/vav/vwv_test.txt",
		"L2_equipment/vav_cooling/vav_cooling_test.txt",
		"L2_equipment/vav_cooling/simple_cooling_test.txt", // 流量未設定で Pflow が EXIT_PFLOW(9) を返す入力(Entry は *ExitError を返す)
		"L2_equipment/vwv/vwv_test.txt",
		"L2_equipment/vwv/vwv_hcldw_test.txt", // C版・Go版とも Syseqv の特異行列で EXIT_MATINV(15) になる入力(Entry は *ExitError を返す)
		// L3_system
		"L3_system/pcm_wall/pcm_wall_test.txt",
		"L3_system/pcm_wall/pcm_wall_phase_change_test.txt",
		"L3_system/pcm_wall/pcm_wall_table_test.txt",
		"L3_system/pcm_wall/pcm_ctype3_test.txt",
		"L3_system/pcm_wall/pcm_ctype4_test.txt",
		"L3_system/pcm_wall/pcm_ctype5_test.txt",
		"L3_system/pcm_wall/pcm_ctype6_test.txt",
		"L3_system/pcm_wall/pcm_ctype7_test.txt",
		"L3_system/radiant_floor/radiant_floor_test.txt",
		"L3_system/solar_wall/solar_wall_test.txt",
		// L4_annual
		"L4_annual/standard_house/annual_test.txt",
		"L4_annual/standard_house/vav_annual_test.txt",
	}

	absEflPath, err := filepath.Abs(eflPath)
	if err != nil {
		t.Fatalf("Failed to get absolute efl path: %v", err)
	}
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}

	for _, tf := range testFiles {
		testFile := filepath.Join(baseDir, tf)
		t.Run(tf, func(t *testing.T) {
			if _, err := os.Stat(testFile); os.IsNotExist(err) {
				t.Skipf("Test file not found: %s", testFile)
				return
			}
			// 入力が参照するデータファイル(VCFILE の `-f` 等)は C版どおり
			// カレントディレクトリ起点で解決されるため、regenerate_c_output.sh /
			// snapshot.sh / TestComparison と同じくケースのディレクトリで実行する。
			if err := os.Chdir(filepath.Dir(testFile)); err != nil {
				t.Fatalf("Failed to change to test directory: %v", err)
			}
			defer os.Chdir(origDir)
			runSingleTest(t, filepath.Base(testFile), absEflPath)
		})
	}
}
