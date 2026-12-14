_dr#
-ver ES4.6
-t   L2-10b  EVPCOOLING  ON  State  Test    ;
-dtf evpcooling_on_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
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
24 24.41 100 23.90 2100 24.79 24 0.0187 2400 0.0176 700 0.0194
24 97 2400 89 700 102 24 24.33 100 23.83 2400 24.79
1.3 -0.01 0.2 -0.22 1.3 -0.08 

07 21
24 25.22 100 24.77 2200 25.65 24 0.0167 1800 0.0147 1100 0.0184
24 82 1800 71 1100 91 24 25.21 100 24.79 2400 25.71
0.4 -0.22 0.3 -0.47 0.4 -0.33 

-999
