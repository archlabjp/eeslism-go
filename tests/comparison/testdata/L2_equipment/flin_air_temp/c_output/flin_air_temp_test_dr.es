_dr#
-ver ES4.6
-t   L2  FLI  temperature-only  air  path  Test    ;
-dtf flin_air_temp_test.txt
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

01 01
24 14.79 1000 14.64 100 14.99 24 0.0053 2400 0.0053 2400 0.0053
24 51 100 50 1000 51 24 14.79 1000 14.64 100 14.99

01 02
24 14.39 2400 14.23 100 14.70 24 0.0053 2400 0.0053 2400 0.0053
24 52 100 51 2400 53 24 14.39 2400 14.23 100 14.70

01 03
24 14.04 1000 13.90 100 14.20 24 0.0053 2400 0.0053 2400 0.0053
24 53 100 53 1000 54 24 14.04 1000 13.90 100 14.20

-999
