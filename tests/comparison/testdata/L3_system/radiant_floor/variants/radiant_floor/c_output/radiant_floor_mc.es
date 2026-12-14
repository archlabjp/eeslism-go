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
 LR_FloorPanel 1 20
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

LR_FloorPanel_Hto H d LR_FloorPanel_To T f LR_FloorPanel_ttno h d LR_FloorPanel_Ton t f LR_FloorPanel_ttm h d LR_FloorPanel_Tom t f LR_FloorPanel_Ht H d LR_FloorPanel_T T f LR_FloorPanel_ttn h d LR_FloorPanel_Tn t f LR_FloorPanel_ttm h d LR_FloorPanel_Tm t f LR_FloorPanel_Hh H d LR_FloorPanel_Qh Q f LR_FloorPanel_Hc H d LR_FloorPanel_Qc Q fLR_FloorPanel_th h d LR_FloorPanel_qh q f LR_FloorPanel_tc h d LR_FloorPanel_qc q f
01 31
0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0 0 0.0 -1  0
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0
-999
