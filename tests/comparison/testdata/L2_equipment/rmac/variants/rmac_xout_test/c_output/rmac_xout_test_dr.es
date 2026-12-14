_dr#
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
24 19.89 500 19.63 1500 20.17 24 0.0053 100 0.0053 2400 0.0053
24 37 1500 36 500 37 24 20.63 500 20.33 1500 20.95
0.0 -11.80 0.0 0.00 0.0 -11.80 

07 21
24 20.17 600 19.78 1700 20.52 24 0.0053 100 0.0053 2400 0.0053
24 36 1700 35 600 37 24 20.95 600 20.50 1700 21.35
0.0 -12.47 0.0 0.00 0.0 -12.47 

-999
