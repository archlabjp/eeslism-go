_dr#
-ver ES4.6
-t   L3-01  Radiant  Floor  Heating  Test    ;
-dtf radiant_simple.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
ROOM 2
 LivingRoom 5 26 24 0 0 2
 Foundation 5 26 24 0 0 2
*
#
LivingRoom_Ht H d LivingRoom_Tr T f LivingRoom_ttn h d LivingRoom_Trn t f LivingRoom_ttm h d LivingRoom_Trm t f
LivingRoom_Hx H d LivingRoom_xr X f LivingRoom_txn h d LivingRoom_xrn x f LivingRoom_txm h d LivingRoom_xrm x f
LivingRoom_Hr H d LivingRoom_RH R f LivingRoom_trn h d LivingRoom_RHn r f LivingRoom_trm h d LivingRoom_RHm r f
LivingRoom_Hs H d LivingRoom_Ts T f LivingRoom_tsn h d LivingRoom_Tsn t f LivingRoom_tsm h d LivingRoom_Tsm t f
LivingRoom:FloorPanel_Qh Q f LivingRoom:FloorPanel_Qc Q f 
Foundation_Ht H d Foundation_Tr T f Foundation_ttn h d Foundation_Trn t f Foundation_ttm h d Foundation_Trm t f
Foundation_Hx H d Foundation_xr X f Foundation_txn h d Foundation_xrn x f Foundation_txm h d Foundation_xrm x f
Foundation_Hr H d Foundation_RH R f Foundation_trn h d Foundation_RHn r f Foundation_trm h d Foundation_RHm r f
Foundation_Hs H d Foundation_Ts T f Foundation_tsn h d Foundation_Tsn t f Foundation_tsm h d Foundation_Tsm t f
Foundation:FloorPanel_Qh Q f Foundation:FloorPanel_Qc Q f 
01 01
24 25.27 100 17.66 2400 29.32 24 0.0053 2400 0.0053 2400 0.0053
24 27 2400 21 100 42 24 24.67 100 17.40 2400 28.77
73.00 -0.00

24 14.87 800 11.60 1600 18.15 24 0.0053 2400 0.0053 2400 0.0053
24 51 1600 41 800 62 24 14.76 800 11.54 1600 17.98
73.00 -0.00

01 02
24 31.37 100 29.49 2400 32.94 24 0.0053 2400 0.0053 2400 0.0053
24 19 2400 17 100 21 24 30.91 100 28.95 2400 32.53
56.40 -0.00

24 13.91 900 11.45 1600 16.51 24 0.0053 2400 0.0053 2400 0.0053
24 54 1600 45 900 63 24 13.79 900 11.35 1700 16.35
56.40 -0.00

-999
