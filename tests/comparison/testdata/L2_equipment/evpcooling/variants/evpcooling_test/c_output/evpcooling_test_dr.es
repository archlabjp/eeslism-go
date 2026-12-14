_dr#
-ver ES4.6
-t   L2-10  EVPCOOLING  Evaporative  Cooler  Test    ;
-dtf evpcooling_test.txt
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

07 20
24 23.95 100 23.36 2400 24.39 24 0.0186 1700 0.0182 1500 0.0193
24 99 2400 94 900 102 24 23.89 100 23.36 2400 24.39
1.0 0.00 0.1 -0.12 1.0 -0.02 

07 21
24 24.89 100 24.39 2400 25.43 24 0.0167 1800 0.0147 1100 0.0186
24 84 2400 72 100 94 24 24.86 100 24.39 2400 25.43
0.5 -0.00 0.1 -0.41 0.2 -0.10 

07 22
24 25.77 100 25.44 2400 26.19 24 0.0148 1100 0.0142 2400 0.0154
24 71 1500 68 1800 72 24 25.78 100 25.44 2400 26.19
0.0 -0.13 0.1 -0.06 0.0 -0.11 

-999
