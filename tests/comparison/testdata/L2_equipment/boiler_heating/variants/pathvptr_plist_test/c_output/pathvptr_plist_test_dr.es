_dr#
-ver ES4.6
-t   L2-01v  PLIST  names  of  non-last  paths  in  CONTL  conditions    ;
-dtf pathvptr_plist_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
ROOM 1
 TestRoom 5 24 24 0 0 0
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f

01 01
24 13.69 800 13.33 1600 13.97 24 0.0053 2400 0.0053 2400 0.0053
24 54 1600 53 800 56 24 13.69 800 13.33 1600 13.97

01 02
24 13.34 900 13.11 100 13.62 24 0.0053 2400 0.0053 2400 0.0053
24 56 100 55 900 57 24 13.34 900 13.10 100 13.62

-999
