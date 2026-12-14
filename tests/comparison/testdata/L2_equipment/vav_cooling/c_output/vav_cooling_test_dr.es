_dr#
-ver ES4.6
-t   L2-12  VAV  Cooling  Test    ;
-dtf vav_cooling_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
ROOM 1
 TestRoom 5 54 24 24 6 0
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f
TestRoom_Hsh H d TestRoom_Lsh Q f TestRoom_Hsc H d TestRoom_Lsc Q f TestRoom_tsh h d TestRoom_Lqsh q f TestRoom_tsc h d TestRoom_Lqsc q f
TestRoom_Hlh H d TestRoom_Llh Q f TestRoom_Hlc H d TestRoom_Llc Q f TestRoom_tlh h d TestRoom_Lqlh q f TestRoom_tlc h d TestRoom_Lqlc q f
TestRoom_Hth H d TestRoom_Lth Q f TestRoom_Htc H d TestRoom_Ltc Q f TestRoom_tth h d TestRoom_Lqth q f TestRoom_ttc h d TestRoom_Lqtc q f
TestRoom:(null)_Qash Q f TestRoom:(null)_Qasc Q f TestRoom:(null)_Qalh Q f TestRoom:(null)_Qalc Q f TestRoom:(null)_Qath Q f TestRoom:(null)_Qatc Q f

08 01
24 26.00 1900 26.00 2300 26.00 24 0.0096 2400 0.0096 100 0.0102
24 46 2400 46 100 48 24 26.89 2400 26.60 100 27.56
0 0.00 0 0.00   -1  0   -1  0 0 0.00 0 0.00   -1  0   -1  0 0 0.00 0 0.00   -1  0   -1  0
0.0 -11.40 0.0 -0.16 0.0 -11.56 

08 02
24 26.00 1100 26.00 2100 26.00 24 0.0096 2400 0.0096 100 0.0096
24 46 2400 46 100 46 24 26.50 800 26.40 1800 26.58
0 0.00 0 0.00   -1  0   -1  0 0 0.00 0 0.00   -1  0   -1  0 0 0.00 0 0.00   -1  0   -1  0
0.0 -6.42 0.0 -0.00 0.0 -6.42 

08 03
24 26.00 2100 26.00 600 26.00 24 0.0096 2100 0.0096 100 0.0096
24 46 2100 46 100 46 24 26.49 800 26.40 1800 26.58
0 0.00 0 0.00   -1  0   -1  0 0 0.00 0 0.00   -1  0   -1  0 0 0.00 0 0.00   -1  0   -1  0
0.0 -6.28 0.0 -0.00 0.0 -6.28 

-999
