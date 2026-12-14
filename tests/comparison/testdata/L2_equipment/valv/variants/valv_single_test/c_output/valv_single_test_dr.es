_dr#
-ver ES4.6
-t   L2-09c  Single  Valve  Test    ;
-dtf valv_single_test.txt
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
24 18.02 700 14.74 2000 21.05 24 0.0053 2400 0.0053 100 0.0053
24 42 2000 34 700 51 24 16.51 700 14.74 2000 18.36
19.4 0.00 0.0 0.00 19.4 0.00 

01 02
24 19.80 700 16.84 2000 22.48 24 0.0053 2400 0.0053 100 0.0053
24 37 2000 31 700 44 24 18.35 700 16.84 2000 19.90
18.5 0.00 0.0 0.00 18.5 0.00 

01 03
24 21.15 700 18.27 2000 23.75 24 0.0053 2400 0.0053 100 0.0053
24 34 2000 29 700 41 24 19.75 700 18.26 2000 21.26
17.9 0.00 0.0 0.00 17.9 0.00 

-999
