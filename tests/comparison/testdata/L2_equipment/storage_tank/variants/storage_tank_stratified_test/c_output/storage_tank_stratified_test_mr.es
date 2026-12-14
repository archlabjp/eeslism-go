_mr#
-ver ES4.6
-t   L2-03b  Storage  Tank  Stratified  Init  Test    ;
-dtf storage_tank_stratified_test.txt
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

01 03
72 12.41 1010800 11.96 1031700 12.78 72 0.0053 1032400 0.0053 1032400 0.0053
72 59 1031700 58 1010800 61 72 12.41 1010800 11.96 1031700 12.78

-999
