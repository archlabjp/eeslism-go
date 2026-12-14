_dr#
-ver ES4.6
-t   L2-10b  VWV  Variable  Water  Volume  Test    ;
-dtf vwv_test.txt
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

01 01
24 13.48 2400 12.89 1400 14.00 24 0.0037 1400 0.0032 100 0.0043
24 38 1400 32 100 43 24 14.04 2400 13.59 100 14.77
0.0 -7.18 0.1 -0.23 0.0 -7.31 

01 02
24 12.42 2400 11.94 1300 12.87 24 0.0040 100 0.0034 1600 0.0045
24 45 100 37 2300 52 24 12.90 2400 12.48 100 13.49
0.0 -6.25 0.1 -0.06 0.0 -6.19 

01 03
24 11.78 500 11.34 1400 12.30 24 0.0035 2300 0.0028 100 0.0043
24 41 2300 33 100 50 24 12.14 800 11.89 100 12.38
0.1 -4.68 0.0 -0.14 0.1 -4.76 

-999
