_dc#
-ver ES4.6
-t   L2-RMAC  Humidity  Load  Control  Test    ;
-dtf rmac_xout_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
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

07 20
24 19.9 500 19.6 1500 20.2 0 0.0 24 -11.8 -1  0 1500 -520 24 0.0053 100 0.0053 2400 0.0053 0 0.0 0 0.0 -1  0 -1  0 0 0.0 24 -11.8 -1  0 1500 -520
07 21
24 20.2 600 19.8 1700 20.5 0 0.0 24 -12.5 -1  0 1700 -554 24 0.0053 100 0.0053 2400 0.0053 0 0.0 0 0.0 -1  0 -1  0 0 0.0 24 -12.5 -1  0 1700 -554
-999
