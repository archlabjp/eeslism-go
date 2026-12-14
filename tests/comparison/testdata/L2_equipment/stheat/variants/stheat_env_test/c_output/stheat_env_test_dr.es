_dr#
-ver ES4.6
-t   L2-08b  STHEAT  Env  Pointer  Test    ;
-dtf stheat_env_test.txt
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
24 16.38 1100 15.60 700 17.98 24 0.0053 2300 0.0053 2400 0.0053
24 46 700 41 1100 48 24 15.78 100 15.51 700 16.27
7.7 0.00 0.0 0.00 7.7 0.00 

01 02
24 16.56 2300 15.74 700 17.96 24 0.0053 2300 0.0053 2400 0.0053
24 45 700 41 2300 48 24 16.07 2300 15.74 700 16.57
6.3 0.00 0.0 0.00 6.3 0.00 

01 03
24 16.54 2300 15.95 700 17.62 24 0.0053 2300 0.0053 2400 0.0053
24 45 700 42 2300 47 24 16.14 2300 15.95 700 16.47
5.2 0.00 0.0 0.00 5.2 0.00 

-999
