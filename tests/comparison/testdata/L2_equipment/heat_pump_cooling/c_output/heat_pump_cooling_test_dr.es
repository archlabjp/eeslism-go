_dr#
-ver ES4.6
-t   L2-HEAT_PUMP_COOLING  Cooling  Mode  Test    ;
-dtf heat_pump_cooling_test.txt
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

07 20
24 25.40 100 24.83 1600 25.83 24 0.0053 2400 0.0053 2400 0.0053
24 26 1600 26 100 27 24 25.40 100 24.83 1600 25.83

07 21
24 26.39 500 25.72 1800 26.96 24 0.0053 2400 0.0053 2400 0.0053
24 25 1800 24 500 26 24 26.39 500 25.72 1800 26.96

07 22
24 27.33 500 26.79 1700 27.77 24 0.0053 2400 0.0053 2400 0.0053
24 23 1700 23 500 24 24 27.33 500 26.79 1700 27.78

07 23
24 27.43 800 27.28 1600 27.57 24 0.0053 2400 0.0053 2400 0.0053
24 23 1600 23 800 24 24 27.43 800 27.28 1600 27.57

07 24
24 27.42 600 27.12 1300 27.70 24 0.0053 2400 0.0053 2400 0.0053
24 23 1300 23 600 24 24 27.42 600 27.12 1300 27.71

07 25
24 27.54 600 27.15 1700 27.90 24 0.0053 2400 0.0053 2400 0.0053
24 23 1700 23 600 24 24 27.54 600 27.15 1700 27.90

07 26
24 28.07 600 27.52 1700 28.53 24 0.0053 2400 0.0053 2400 0.0053
24 22 1700 22 600 23 24 28.08 600 27.52 1700 28.53

-999
