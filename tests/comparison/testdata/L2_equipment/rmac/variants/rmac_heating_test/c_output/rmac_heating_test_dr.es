_dr#
-ver ES4.6
-t   L2-RMAC  Room  Air  Conditioner  Heating  Test    ;
-dtf rmac_heating_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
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

01 15
24 24.74 2400 24.57 1600 24.85 24 0.0053 100 0.0053 2400 0.0053
24 27 1600 27 2400 28 24 23.19 2400 22.99 1200 23.32
24.8 0.00 0.0 0.00 24.8 0.00 

01 16
24 24.73 800 24.37 1700 25.04 24 0.0053 100 0.0053 2400 0.0053
24 27 1700 27 800 28 24 23.18 800 22.76 1700 23.53
24.8 0.00 0.0 0.00 24.8 0.00 

-999
