_dr#
-ver ES4.6
-t   L3-01  Radiant  Floor  Heating  Test    ;
-dtf radiant_floor_debug.txt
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
24 21.28 100 17.66 2400 24.08 24 0.0053 2400 0.0053 2400 0.0053
24 34 2400 28 100 42 24 20.91 100 17.40 2400 23.69
44.80 -0.00

24 14.21 800 11.11 1600 17.30 24 0.0053 2400 0.0053 2400 0.0053
24 53 1600 43 800 64 24 14.15 800 11.09 1600 17.17
44.80 -0.00

01 02
24 23.91 100 22.60 2200 25.37 24 0.0053 2400 0.0053 2400 0.0053
24 29 2200 26 100 31 24 23.66 100 22.33 2200 25.07
28.80 -0.00

24 12.85 900 10.45 1600 15.46 24 0.0053 2400 0.0053 2400 0.0053
24 58 1600 49 900 67 24 12.80 900 10.41 1600 15.33
28.80 -0.00

-999
