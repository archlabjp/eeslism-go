_dr#
-ver ES4.6
-t   L2-COMFORT  Thermal  Comfort  Test    ;
-dtf comfort_test.txt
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
24 14.23 700 12.47 1400 16.41 24 0.0037 1400 0.0032 100 0.0044
24 37 1400 28 100 44 24 14.73 700 13.19 1400 16.67

01 02
24 13.25 700 12.22 1400 15.04 24 0.0040 100 0.0034 2300 0.0045
24 43 100 36 2300 50 24 13.70 800 12.76 1400 15.27

01 03
24 13.10 700 11.64 1300 15.12 24 0.0035 2300 0.0028 100 0.0043
24 38 1900 31 100 49 24 13.49 700 12.11 1300 15.28

01 04
24 13.35 700 11.55 1400 15.37 24 0.0033 2300 0.0025 1500 0.0042
24 35 2300 27 800 41 24 13.71 700 12.13 1400 15.53

01 05
24 13.39 700 12.18 1400 15.33 24 0.0023 2400 0.0021 1200 0.0027
24 25 1400 23 100 27 24 13.89 700 12.70 1400 15.77

01 06
24 12.33 700 11.10 1400 14.04 24 0.0024 100 0.0021 2300 0.0027
24 27 1400 23 2300 32 24 12.92 700 11.78 1400 14.53

01 07
24 11.31 700 10.02 1300 13.07 24 0.0027 600 0.0024 2300 0.0030
24 33 1100 29 2400 39 24 11.86 700 10.71 1300 13.47

-999
