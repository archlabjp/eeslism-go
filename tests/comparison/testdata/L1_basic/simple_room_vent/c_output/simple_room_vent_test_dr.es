_dr#
-ver ES4.6
-t   L1-03  Simple  Room  with  Ventilation  Test    ;
-dtf simple_room_vent_test.txt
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
24 14.31 700 13.45 1400 15.20 24 0.0037 1400 0.0032 100 0.0044
24 36 1400 30 100 44 24 14.82 700 14.25 1400 15.37

01 02
24 13.78 700 13.34 1400 14.50 24 0.0040 100 0.0034 2300 0.0045
24 41 100 35 2300 47 24 14.28 900 13.94 1500 14.69

01 03
24 13.56 500 12.88 1300 14.36 24 0.0035 2300 0.0028 100 0.0043
24 37 2300 30 100 46 24 13.98 700 13.45 1300 14.46

01 04
24 13.63 700 12.73 1400 14.45 24 0.0033 2300 0.0025 1500 0.0042
24 34 2300 26 1500 41 24 14.01 700 13.40 1400 14.53

01 05
24 13.62 700 13.06 1400 14.36 24 0.0023 2400 0.0021 1200 0.0027
24 24 2300 22 1200 27 24 14.13 700 13.65 1400 14.72

01 06
24 12.97 700 12.44 1400 13.61 24 0.0024 100 0.0021 2300 0.0027
24 26 100 23 2300 30 24 13.61 2400 13.17 1400 14.06

01 07
24 12.25 700 11.68 1300 12.90 24 0.0027 600 0.0024 2300 0.0030
24 31 1100 28 2400 35 24 12.86 2400 12.45 1300 13.28

-999
