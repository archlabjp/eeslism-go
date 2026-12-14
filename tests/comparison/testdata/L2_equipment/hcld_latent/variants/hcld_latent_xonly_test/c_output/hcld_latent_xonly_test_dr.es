_dr#
-ver ES4.6
-t   L2-HCLD  xout  only    ;
-dtf hcld_latent_xonly_test.txt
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

08 01
24 30.96 500 28.64 1500 33.51 24 0.0158 2400 0.0149 1800 0.0164
24 56 1400 47 500 64 24 31.25 600 29.65 1600 32.99
0.0 -0.00 0.0 -94.62 0.0 -94.62 

08 02
24 31.78 500 28.91 1400 34.61 24 0.0150 1400 0.0140 1100 0.0159
24 51 1400 40 600 62 24 31.81 600 29.83 1800 33.63
0.0 -0.00 0.0 -80.71 0.0 -80.71 

08 03
24 32.12 600 29.92 1400 35.31 24 0.0148 1300 0.0142 1100 0.0160
24 49 1400 40 500 57 24 32.39 600 30.81 1400 34.21
0.0 -0.00 0.0 -76.77 0.0 -76.77 

-999
