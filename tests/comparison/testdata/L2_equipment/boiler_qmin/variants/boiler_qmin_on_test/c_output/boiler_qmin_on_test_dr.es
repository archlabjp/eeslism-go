_dr#
-ver ES4.6
-t   L2-BOI  Qmin  blwQmin=ON    ;
-dtf boiler_qmin_on_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
ROOM 1
 TestRoom 5 30 24 0 6 0
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f
TestRoom:(null)_Qash Q f TestRoom:(null)_Qasc Q f TestRoom:(null)_Qalh Q f TestRoom:(null)_Qalc Q f TestRoom:(null)_Qath Q f TestRoom:(null)_Qatc Q f

01 01
24 18.97 600 14.23 1600 24.90 24 0.0036 1400 0.0031 1700 0.0042
24 27 1400 16 500 35 24 18.25 600 15.48 1600 21.45
19.4 -7.94 0.1 -0.17 19.5 -8.01 

01 02
24 19.00 600 15.16 1500 24.69 24 0.0040 100 0.0034 1600 0.0047
24 30 1500 21 2300 38 24 18.37 600 16.08 1800 21.31
18.5 -8.43 0.2 -0.11 18.6 -8.37 

01 03
24 19.30 500 15.00 1600 25.04 24 0.0035 2300 0.0028 100 0.0042
24 26 1800 15 100 38 24 18.60 600 16.00 1800 21.93
19.6 -8.35 0.1 -0.18 19.6 -8.40 

-999
