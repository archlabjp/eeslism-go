_dr#
-ver ES4.6
-t   L2-08  STHEAT  Electric  Storage  Heater  Test    ;
-dtf stheat_test.txt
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
24 16.69 1100 15.90 700 18.22 24 0.0053 2300 0.0053 2400 0.0053
24 45 700 41 1100 47 24 16.00 100 15.51 700 16.42
7.7 0.00 0.0 0.00 7.7 0.00 

01 02
24 17.13 2300 16.40 700 18.48 24 0.0053 2300 0.0053 2400 0.0053
24 44 700 40 2300 46 24 16.56 2300 16.32 700 17.00
6.3 0.00 0.0 0.00 6.3 0.00 

01 03
24 17.27 1100 16.70 700 18.34 24 0.0053 2300 0.0053 2400 0.0053
24 43 700 40 1100 45 24 16.79 1100 16.63 700 17.10
5.3 0.00 0.0 0.00 5.3 0.00 

-999
