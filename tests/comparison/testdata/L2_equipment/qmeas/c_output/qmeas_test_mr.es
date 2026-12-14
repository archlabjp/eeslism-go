_mr#
-ver ES4.6
-t   L2-12  QMEAS  Heat  Meter  Test    ;
-dtf qmeas_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
ROOM 1
 TestRoom 5 26 24 0 0 2
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f
TestRoom:FloorPanel_Qh Q f TestRoom:FloorPanel_Qc Q f 
01 07
168 13.57 1072400 12.83 1051600 14.43 168 0.0053 1072400 0.0053 1072400 0.0053
168 55 1051600 52 1072400 58 168 13.57 1072400 12.83 1051600 14.43
380.8 -0.0

-999
