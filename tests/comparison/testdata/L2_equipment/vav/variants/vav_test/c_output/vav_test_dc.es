_dc#
-ver ES4.6
-t   L2-10  VAV  Variable  Air  Volume  Test    ;
-dtf vav_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 6
-cat
HCLD 1
RoomAC 4 36 14 14 8
*
#
RoomAC_Ht H d RoomAC_T T f RoomAC_ttn h d RoomAC_Tn t f RoomAC_ttm h d RoomAC_Tm t f
RoomAC_Hsh H d RoomAC_Qsh Q f RoomAC_Hsc H d RoomAC_Qsc Q f
RoomAC_tsh h d RoomAC_qsh q f RoomAC_tsc h d RoomAC_qsc q f
RoomAC_Hx H d RoomAC_x X f RoomAC_txn h d RoomAC_xn x f RoomAC_txm h d RoomAC_xm c f
RoomAC_Hlh H d RoomAC_Qlh Q f RoomAC_Hlc H d RoomAC_Qlc Q f
RoomAC_tlh h d RoomAC_qlh q f RoomAC_tlc h d RoomAC_qlc q f
RoomAC_Hth H d RoomAC_Qth Q f RoomAC_Htc H d RoomAC_Qtc Q f
RoomAC_tth h d RoomAC_qth q f RoomAC_ttc h d RoomAC_qtc q f

04 20
24 33.3 100 32.9 2400 33.8 24 0.4 0 0.0 100 21 -1  0 24 0.0053 2400 0.0053 100 0.0053 0 0.0 0 0.0 -1  0 -1  0 24 0.4 0 0.0 100 21 -1  0
04 21
24 33.9 100 33.8 2300 34.1 24 0.3 0 0.0 100 12 -1  0 24 0.0053 2400 0.0053 100 0.0053 0 0.0 0 0.0 -1  0 -1  0 24 0.3 0 0.0 100 12 -1  0
04 22
24 34.1 800 34.1 1800 34.2 24 0.2 0 0.0 800  9 -1  0 24 0.0053 2400 0.0053 100 0.0053 0 0.0 0 0.0 -1  0 -1  0 24 0.2 0 0.0 800  9 -1  0
04 23
24 34.2 800 33.9 2100 34.5 24 0.2 0 0.0 800 12 -1  0 24 0.0053 2400 0.0053 100 0.0053 0 0.0 0 0.0 -1  0 -1  0 24 0.2 0 0.0 800 12 -1  0
04 24
24 34.6 800 34.4 2200 34.8 24 0.1 0 0.0 800  6 -1  0 24 0.0053 2400 0.0053 100 0.0053 0 0.0 0 0.0 -1  0 -1  0 24 0.1 0 0.0 800  6 -1  0
04 25
13 34.8 700 34.7 1300 35.0 13 0.0 0 0.0 700  3 -1  0 13 0.0053 1300 0.0053 100 0.0053 0 0.0 0 0.0 -1  0 -1  0 13 0.0 0 0.0 700  3 -1  0
-999
