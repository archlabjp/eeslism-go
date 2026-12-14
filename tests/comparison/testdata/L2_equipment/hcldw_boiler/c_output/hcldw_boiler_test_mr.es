_mr#
-ver ES4.6
-t   L2-HCLDW  boiler  water  loop    ;
-dtf hcldw_boiler_test.txt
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

01 10
72 20.50 1102400 18.00 1102200 22.00 72 0.0044 1080700 0.0029 1091200 0.0064
72 30 1080800 18 1090700 43 72 19.46 1090700 17.70 1102200 20.76
11 0.0 31 -0.0 1091700  0 1081400 -0 0 0.0 0 0.0   -1  0   -1  0 11 0.0 31 -0.0 1091700  0 1081400 -0
560.4 0.0 0.0 0.0 560.4 0.0 

-999
