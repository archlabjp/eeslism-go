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
24 11.83 800 10.05 1400 14.38 24 0.0035 800 0.0030 2400 0.0041
24 41 1400 31 2400 50 24 11.51 800 10.14 1400 13.11
6.4 0.00 0.1 -0.04 6.5 0.00 
-0.00 -6.54

01 02
24 11.73 800 10.32 1400 13.84 24 0.0042 1000 0.0036 2400 0.0045
24 49 1200 41 2400 56 24 11.49 800 10.42 1500 12.83
5.0 0.00 0.1 -0.04 5.1 0.00 
-0.00 -5.40

01 03
24 11.90 800 10.14 1300 14.25 24 0.0038 2400 0.0031 800 0.0045
24 44 1700 32 800 59 24 11.59 800 10.24 1500 13.03
6.3 0.00 0.0 -0.13 6.2 0.00 
-0.00 -6.35

-999
