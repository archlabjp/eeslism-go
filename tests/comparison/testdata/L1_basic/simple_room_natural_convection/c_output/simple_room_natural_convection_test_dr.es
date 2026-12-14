_dr#
-ver ES4.6
-t   L1-03  Simple  Room  with  Ventilation  Test    ;
-dtf simple_room_natural_convection_test.txt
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
24 13.44 100 9.23 1200 15.24 24 0.0037 1400 0.0032 100 0.0044
24 39 1400 30 100 60 24 14.89 700 14.30 1400 15.45

01 02
24 13.09 700 12.38 1300 14.58 24 0.0040 100 0.0034 2300 0.0045
24 43 100 37 2300 49 24 14.40 900 14.07 1500 14.83

01 03
24 13.00 500 11.94 1300 14.55 24 0.0035 2300 0.0028 100 0.0043
24 38 2300 31 100 49 24 14.15 700 13.62 1300 14.64

01 04
24 13.13 700 11.81 1400 14.61 24 0.0033 2300 0.0025 1500 0.0042
24 35 2300 27 1500 41 24 14.21 700 13.59 1400 14.74

01 05
24 12.92 700 12.23 1200 14.00 24 0.0023 2400 0.0021 1200 0.0027
24 26 2300 24 1200 27 24 14.35 700 13.86 1400 14.95

01 06
24 12.18 700 11.46 1300 13.21 24 0.0024 100 0.0021 2300 0.0027
24 27 1400 24 2300 31 24 13.86 2400 13.43 1400 14.34

01 07
24 11.54 700 10.71 1300 12.62 24 0.0027 600 0.0024 2300 0.0030
24 32 1100 29 2400 37 24 13.15 2400 12.73 1300 13.59

-999
