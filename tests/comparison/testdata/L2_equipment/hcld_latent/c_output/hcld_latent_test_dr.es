_dr#
-ver ES4.6
-t   L2-HCLD  latent  load    ;
-dtf hcld_latent_test.txt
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
24 26.46 500 24.75 1500 28.35 24 0.0162 2400 0.0154 1800 0.0169
24 75 1400 65 500 83 24 27.19 600 25.91 1600 28.60
0.0 -61.19 0.0 -80.63 0.0 -141.81 

08 02
24 27.04 500 24.95 1400 29.17 24 0.0154 1400 0.0144 1100 0.0163
24 69 1400 57 600 81 24 27.60 600 26.04 1700 29.03
0.0 -65.43 0.0 -66.71 0.0 -132.15 

08 03
24 27.23 600 25.63 1400 29.62 24 0.0152 1300 0.0147 1100 0.0165
24 67 1400 57 500 75 24 27.98 600 26.74 1400 29.48
0.0 -66.80 0.0 -62.77 0.0 -129.57 

-999
