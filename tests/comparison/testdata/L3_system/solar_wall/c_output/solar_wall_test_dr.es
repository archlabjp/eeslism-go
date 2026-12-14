_dr#
-ver ES4.6
-t   L3-04  Solar  Wall  Test    ;
-dtf solar_wall_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
ROOM 1
 TestRoom 5 32 24 0 6 2
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f
TestRoom:(null)_Qash Q f TestRoom:(null)_Qasc Q f TestRoom:(null)_Qalh Q f TestRoom:(null)_Qalc Q f TestRoom:(null)_Qath Q f TestRoom:(null)_Qatc Q f
TestRoom:SolarPanel_Qh Q f TestRoom:SolarPanel_Qc Q f 
01 01
24 -419.82 1700 -543.99 800 -331.22 24 0.0035 800 0.0030 2400 0.0041
24 -nan -1 999 -1 -999 24 -377.85 1700 -437.63 800 -328.39
0.0 -718.27 0.1 -0.04 0.0 -718.17 
62.55 -0.00

01 02
24 -429.15 1700 -550.27 800 -342.43 24 0.0042 1000 0.0036 2400 0.0045
24 -nan -1 999 -1 -999 24 -387.27 1700 -444.64 800 -339.49
0.0 -717.76 0.1 -0.04 0.0 -717.72 
65.40 -0.00

01 03
24 -434.65 1000 -552.97 800 -350.59 24 0.0038 2400 0.0031 800 0.0045
24 -nan -1 999 -1 -999 24 -393.03 1700 -445.81 800 -347.56
0.0 -715.85 0.0 -0.13 0.0 -715.97 
66.55 -0.00

-999
