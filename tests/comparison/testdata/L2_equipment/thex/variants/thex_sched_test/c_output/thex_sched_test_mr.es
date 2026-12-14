_mr#
-ver ES4.6
-t   L2-04b  Total  Heat  Exchanger  Schedule  Test    ;
-dtf thex_sched_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
ROOM 1
 TestRoom 5 30 24 0 6 0
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f
TestRoom:(null)_Qash Q f TestRoom:(null)_Qasc Q f TestRoom:(null)_Qalh Q f TestRoom:(null)_Qalc Q f TestRoom:(null)_Qath Q f TestRoom:(null)_Qatc Q f

01 03
72 11.85 1010800 11.17 1031600 12.29 72 0.0034 1032400 0.0025 1021600 0.0042
72 40 1032300 28 1021700 48 72 11.89 1010800 11.34 1031700 12.32
0.1 -2.2 0.2 -0.3 0.2 -2.4 

-999
