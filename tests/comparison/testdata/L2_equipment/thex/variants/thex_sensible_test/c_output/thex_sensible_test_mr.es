_mr#
-ver ES4.6
-t   L2-04b  Sensible  Heat  Exchanger  Test    ;
-dtf thex_sensible_test.txt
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

01 03
72 11.37 1010800 10.69 1031600 11.93 72 0.0037 1032300 0.0028 1022300 0.0045
72 45 1032300 33 1022300 54 72 11.46 1010800 10.85 1031700 11.95
0.2 -4.3 0.3 -0.4 0.2 -4.4 

-999
