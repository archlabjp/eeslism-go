_dr#
-ver ES4.6
-t   L2-08e  Pipe  in  Room  Test    ;
-dtf pipe_room_test.txt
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
24 16.39 100 14.95 2300 17.07 24 0.0053 2400 0.0053 2400 0.0053
24 46 2300 44 100 50 24 16.04 100 14.94 2300 16.72

01 02
24 17.28 800 16.90 1700 17.61 24 0.0053 2400 0.0053 2400 0.0053
24 43 1700 42 800 44 24 16.92 700 16.54 1700 17.26

01 03
24 17.94 600 17.48 2100 18.38 24 0.0053 2400 0.0053 2400 0.0053
24 41 2100 40 600 43 24 17.59 600 17.12 2100 18.03

-999
