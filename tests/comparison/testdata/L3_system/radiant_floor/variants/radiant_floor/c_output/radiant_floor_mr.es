_mr#
-ver ES4.6
-t   Radiant  Floor  Heating  System  Example    ;
-dtf radiant_floor.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 31
-cat
ROOM 3
 LivingRoom 5 26 24 0 0 2
 Bedroom 5 24 24 0 0 0
 Foundation 5 26 24 0 0 2
*
#
LivingRoom_Ht H d LivingRoom_Tr T f LivingRoom_ttn h d LivingRoom_Trn t f LivingRoom_ttm h d LivingRoom_Trm t f
LivingRoom_Hx H d LivingRoom_xr X f LivingRoom_txn h d LivingRoom_xrn x f LivingRoom_txm h d LivingRoom_xrm x f
LivingRoom_Hr H d LivingRoom_RH R f LivingRoom_trn h d LivingRoom_RHn r f LivingRoom_trm h d LivingRoom_RHm r f
LivingRoom_Hs H d LivingRoom_Ts T f LivingRoom_tsn h d LivingRoom_Tsn t f LivingRoom_tsm h d LivingRoom_Tsm t f
LivingRoom:LRFloorPanel_Qh Q f LivingRoom:LRFloorPanel_Qc Q f 
Bedroom_Ht H d Bedroom_Tr T f Bedroom_ttn h d Bedroom_Trn t f Bedroom_ttm h d Bedroom_Trm t f
Bedroom_Hx H d Bedroom_xr X f Bedroom_txn h d Bedroom_xrn x f Bedroom_txm h d Bedroom_xrm x f
Bedroom_Hr H d Bedroom_RH R f Bedroom_trn h d Bedroom_RHn r f Bedroom_trm h d Bedroom_RHm r f
Bedroom_Hs H d Bedroom_Ts T f Bedroom_tsn h d Bedroom_Tsn t f Bedroom_tsm h d Bedroom_Tsm t f

Foundation_Ht H d Foundation_Tr T f Foundation_ttn h d Foundation_Trn t f Foundation_ttm h d Foundation_Trm t f
Foundation_Hx H d Foundation_xr X f Foundation_txn h d Foundation_xrn x f Foundation_txm h d Foundation_xrm x f
Foundation_Hr H d Foundation_RH R f Foundation_trn h d Foundation_RHn r f Foundation_trm h d Foundation_RHm r f
Foundation_Hs H d Foundation_Ts T f Foundation_tsn h d Foundation_Tsn t f Foundation_tsm h d Foundation_Tsm t f
Foundation:LRFloorPanel_Qh Q f Foundation:LRFloorPanel_Qc Q f 
01 31
744 17.73 1160600 8.62 1302100 24.18 744 0.0030 1241600 0.0012 1301100 0.0070
744 25 1241400 10 1090600 65 744 17.87 1160600 8.81 1302100 24.27
713.6 -0.0

744 11.72 1160700 6.05 1301700 17.32 744 0.0030 1241600 0.0012 1301100 0.0070
744 36 1241600 14 1090700 79 744 11.86 1160700 6.23 1301800 17.39

744 9.31 1160600 5.55 1301500 13.84 744 0.0030 1241400 0.0011 1301000 0.0080
744 41 1241400 15 1301000 90 744 10.05 1160600 7.37 1041600 12.90
713.6 -0.0

-999
