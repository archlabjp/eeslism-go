_mr#
-ver ES4.6
-t   L3-01  Radiant  Floor  Heating  Test    ;
-dtf radiant_floor_simple.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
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
01 07
168 22.50 1010600 20.36 1051900 25.25 168 0.0053 1072400 0.0053 1072400 0.0053
168 31 1051900 27 1010600 36 168 22.36 1010600 20.37 1051900 24.90
121.6 -0.0

168 12.69 1070800 8.18 1041700 17.11 168 0.0053 1072400 0.0053 1072400 0.0053
168 59 1041700 44 1070800 79 168 12.65 1070800 8.16 1041700 17.00
121.6 -0.0

-999
