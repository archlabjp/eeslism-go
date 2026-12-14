_dr#
-ver ES4.6
-t   L2-BOI  Qmin  blwQmin=OFF    ;
-dtf boiler_qmin_test.txt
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
24 16.22 600 9.89 1600 23.66 24 0.0036 1400 0.0031 1700 0.0042
24 33 1400 18 500 46 24 15.80 600 12.09 1800 19.87
23.0 -16.29 0.1 -0.17 23.1 -16.35 

01 02
24 16.20 600 10.76 1500 23.36 24 0.0040 100 0.0034 1600 0.0047
24 37 1500 23 2300 49 24 15.85 600 12.60 1800 19.75
22.3 -16.64 0.2 -0.11 22.3 -16.58 

01 03
24 16.48 500 10.62 1600 23.73 24 0.0035 2300 0.0028 100 0.0042
24 32 1800 16 100 50 24 16.05 600 12.49 1800 20.34
23.4 -16.51 0.1 -0.18 23.3 -16.55 

-999
