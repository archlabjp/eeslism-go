_dr#
-ver ES4.6
-t   L2-REFA  unlimited  capacity  -U  p=    ;
-dtf refa_unlim_test.txt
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
24 18.87 600 13.84 1800 25.68 24 0.0036 1400 0.0031 1700 0.0042
24 28 1400 16 500 36 24 18.23 600 15.24 1800 22.17
21.5 -11.29 0.1 -0.17 21.5 -11.36 

01 02
24 18.86 600 14.19 1800 25.57 24 0.0040 100 0.0034 1600 0.0047
24 31 1500 20 2300 39 24 18.25 600 15.50 1800 22.07
21.2 -11.44 0.2 -0.11 21.3 -11.37 

01 03
24 19.02 600 14.15 1800 25.97 24 0.0035 2300 0.0028 100 0.0042
24 27 1800 14 100 40 24 18.39 600 15.44 1800 22.40
21.6 -11.49 0.1 -0.18 21.6 -11.53 

-999
