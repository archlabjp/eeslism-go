_dr#
-ver ES4.6
-t   L2-04b  Sensible  Heat  Exchanger  Test    ;
-dtf thex_sensible_test.txt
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
24 11.31 800 10.69 1600 11.84 24 0.0036 1400 0.0032 1700 0.0041
24 44 1400 37 1700 48 24 11.39 800 10.85 1600 11.84
0.1 -1.45 0.1 -0.14 0.1 -1.51 

01 02
24 11.33 800 10.98 1500 11.73 24 0.0040 100 0.0034 2300 0.0045
24 48 100 41 2300 54 24 11.43 900 11.09 1600 11.73
0.0 -1.51 0.2 -0.06 0.1 -1.47 

01 03
24 11.47 700 10.97 1600 11.93 24 0.0035 2300 0.0028 100 0.0043
24 42 2300 33 100 52 24 11.55 800 11.09 1700 11.95
0.1 -1.32 0.0 -0.17 0.0 -1.42 

-999
