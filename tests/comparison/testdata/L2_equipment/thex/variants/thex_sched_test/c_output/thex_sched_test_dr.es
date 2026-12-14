_dr#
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

01 01
24 11.80 800 11.17 1600 12.23 24 0.0033 800 0.0029 1700 0.0037
24 39 800 35 1700 43 24 11.84 800 11.34 1600 12.24
0.1 -0.75 0.1 -0.08 0.1 -0.78 

01 02
24 11.81 900 11.43 1500 12.11 24 0.0036 800 0.0031 1600 0.0042
24 42 1000 37 1700 48 24 11.86 900 11.54 1600 12.12
0.0 -0.84 0.1 -0.03 0.1 -0.83 

01 03
24 11.94 800 11.42 1600 12.29 24 0.0034 2400 0.0025 600 0.0039
24 39 2300 28 600 47 24 11.98 800 11.54 1700 12.32
0.0 -0.62 0.0 -0.15 0.0 -0.74 

-999
