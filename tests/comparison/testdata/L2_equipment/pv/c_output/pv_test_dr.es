_dr#
-ver ES4.6
-t   L2-07  PV  Test    ;
-dtf pv_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
ROOM 1
 TestRoom 5 24 24 0 0 0
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f

07 01
24 22.22 2400 21.97 100 22.56 24 0.0053 2400 0.0053 2400 0.0053
24 32 100 31 2400 32 24 22.22 2400 21.96 100 22.56

07 02
24 21.99 500 21.86 1900 22.09 24 0.0053 2400 0.0053 2400 0.0053
24 32 1900 32 500 33 24 21.99 500 21.86 1900 22.09

07 03
24 21.90 2400 21.80 100 22.04 24 0.0053 2400 0.0053 2400 0.0053
24 32 100 32 2400 33 24 21.90 2400 21.80 100 22.04

-999
