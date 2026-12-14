_mc#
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
BOI  1
 Boiler 1 22
RPNL 1
 LRFloorPanel 1 20
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

LRFloorPanel_Hto H d LRFloorPanel_To T f LRFloorPanel_ttno h d LRFloorPanel_Ton t f LRFloorPanel_ttm h d LRFloorPanel_Tom t f LRFloorPanel_Ht H d LRFloorPanel_T T f LRFloorPanel_ttn h d LRFloorPanel_Tn t f LRFloorPanel_ttm h d LRFloorPanel_Tm t f LRFloorPanel_Hh H d LRFloorPanel_Qh Q f LRFloorPanel_Hc H d LRFloorPanel_Qc Q fLRFloorPanel_th h d LRFloorPanel_qh q f LRFloorPanel_tc h d LRFloorPanel_qc q f
01 31
223 31.7 1160700 22.1 1302300 36.5 223 713.6 0 0.0 1312300 3200 -1  0 223 713.6 1312300 3200 223 -222.8 -1  0
223 31.7 1160700 22.1 1302300 36.5 223 37.7 1160700 28.1 1302300 42.5 0 0.0 223 -713.6 -1  0 1312300 -3200
-999
