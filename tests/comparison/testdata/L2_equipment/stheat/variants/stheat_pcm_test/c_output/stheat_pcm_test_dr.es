_dr#
-ver ES4.6
-t   L2-08b  STHEAT  with  PCM  Test    ;
-dtf stheat_pcm_test.txt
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
24 16.82 1100 15.99 700 18.54 24 0.0053 2300 0.0053 2400 0.0053
24 45 700 40 1100 47 24 16.08 100 15.51 700 16.54
8.3 0.00 0.0 0.00 8.3 0.00 

01 02
24 17.60 2300 16.75 700 19.32 24 0.0053 2300 0.0053 2400 0.0053
24 42 700 38 2300 45 24 16.88 2300 16.65 700 17.43
7.8 0.00 0.0 0.00 7.8 0.00 

01 03
24 18.14 1200 17.38 700 19.73 24 0.0053 2300 0.0053 2400 0.0053
24 41 700 37 1200 43 24 17.46 1200 17.28 700 17.92
7.5 0.00 0.0 0.00 7.5 0.00 

-999
