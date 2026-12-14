_dr#
-ver ES4.6
-t   L1-05  Internal  Heat  Gain  Test    ;
-dtf simple_room_internal_heat_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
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
24 15.46 700 14.75 1500 16.07 24 0.0053 2400 0.0053 2400 0.0053
24 49 1500 47 700 51 24 15.38 700 14.71 1500 15.95

01 02
24 15.63 700 15.23 1500 16.10 24 0.0053 2400 0.0053 2400 0.0053
24 48 1500 47 700 49 24 15.56 800 15.18 1500 15.99

01 03
24 15.84 700 15.24 1300 16.35 24 0.0053 2400 0.0053 2400 0.0053
24 47 1300 46 700 49 24 15.77 700 15.20 1300 16.24

01 04
24 16.22 700 15.57 1500 16.76 24 0.0053 2400 0.0053 2400 0.0053
24 46 1500 45 700 48 24 16.15 700 15.53 1400 16.65

01 05
24 16.68 700 16.08 1400 17.30 24 0.0053 2400 0.0053 2400 0.0053
24 45 1400 43 700 47 24 16.61 700 16.04 1400 17.19

01 06
24 16.66 700 16.17 1500 17.18 24 0.0053 2400 0.0053 2400 0.0053
24 45 1500 44 700 46 24 16.59 700 16.13 1400 17.07

01 07
24 16.34 700 15.90 1300 16.81 24 0.0053 2400 0.0053 2400 0.0053
24 46 1300 45 700 47 24 16.27 700 15.86 1300 16.70

-999
