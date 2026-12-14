_dr#
-ver ES4.6
-t   L1-VENT-SCHED  Simple  Room  Scheduled  Ventilation  Test    ;
-dtf simple_room_vent_scheduled_test.txt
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
24 14.67 700 13.91 1400 15.42 24 0.0037 1400 0.0032 100 0.0046
24 36 1400 30 100 45 24 14.99 700 14.41 1400 15.53

01 02
24 14.33 800 13.94 1500 14.91 24 0.0040 100 0.0034 2300 0.0045
24 40 100 34 2300 45 24 14.65 900 14.31 1500 15.05

01 03
24 14.20 700 13.59 1300 14.86 24 0.0036 2300 0.0028 100 0.0043
24 36 2300 29 100 44 24 14.48 700 13.96 1300 14.94

01 04
24 14.32 700 13.55 1400 15.01 24 0.0033 2400 0.0025 1500 0.0041
24 33 2400 25 1500 39 24 14.58 700 13.99 1400 15.08

01 05
24 14.43 700 13.90 1400 15.10 24 0.0024 2400 0.0021 1200 0.0027
24 23 2400 21 1200 25 24 14.78 700 14.29 1400 15.35

01 06
24 13.97 700 13.50 1400 14.54 24 0.0024 100 0.0021 2300 0.0026
24 24 100 21 2400 27 24 14.40 700 14.01 1400 14.85

01 07
24 13.35 700 12.87 1300 13.91 24 0.0027 600 0.0024 2300 0.0030
24 29 1100 26 2400 33 24 13.77 2400 13.39 1300 14.19

-999
