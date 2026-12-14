_dr#
-ver ES4.6
-t   L2-10  DUCT  Humidity  Control  Test    ;
-dtf duct_test.txt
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
24 17.83 100 16.83 2400 18.59 24 0.0099 100 0.0089 2400 0.0100
24 78 2400 75 300 81 24 16.48 100 15.39 2400 17.38
17.3 0.00 0.3 0.00 17.6 0.00 

01 02
24 18.98 100 18.62 2400 19.38 24 0.0100 2400 0.0100 2400 0.0100
24 73 2400 71 100 75 24 17.85 100 17.42 2400 18.33
14.5 0.00 0.0 0.00 14.5 0.00 

01 03
24 19.68 100 19.40 2400 20.05 24 0.0100 2400 0.0100 2400 0.0100
24 70 2400 68 100 71 24 18.68 100 18.34 2400 19.12
12.8 0.00 0.0 0.00 12.8 0.00 

-999
