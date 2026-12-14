_dr#
-ver ES4.6
-t   L1-WINSW  Simple  Room  Window  Switching  Test    ;
-dtf simple_room_window_switch_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 5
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
24 15.57 700 14.54 1500 16.64 24 0.0053 2400 0.0053 2400 0.0053
24 48 1500 45 700 52 24 15.57 700 14.54 1500 16.64

01 02
24 15.80 800 15.09 1500 16.68 24 0.0053 2400 0.0053 2400 0.0053
24 48 1500 45 800 50 24 15.80 800 15.08 1500 16.69

01 03
24 16.16 700 15.35 1300 16.97 24 0.0053 2400 0.0053 2400 0.0053
24 46 1300 44 700 49 24 16.16 700 15.35 1300 16.99

01 04
24 16.68 700 15.78 1500 17.62 24 0.0053 2400 0.0053 2400 0.0053
24 45 1500 42 700 48 24 16.68 700 15.78 1500 17.62

01 05
24 17.25 700 16.45 1500 18.22 24 0.0053 2400 0.0053 2400 0.0053
24 43 1500 41 700 46 24 17.25 700 16.45 1500 18.22

-999
