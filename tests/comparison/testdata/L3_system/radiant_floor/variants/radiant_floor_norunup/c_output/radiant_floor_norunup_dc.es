_dc#
-ver ES4.6
-t   L3-01  Radiant  Floor  Heating  Test    ;
-dtf radiant_floor_norunup.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
BOI  1
 Boiler 1 22
RPNL 1
 FloorPanel 1 20
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

FloorPanel_Hto H d FloorPanel_To T f FloorPanel_ttno h d FloorPanel_Ton t f FloorPanel_ttm h d FloorPanel_Tom t f FloorPanel_Ht H d FloorPanel_T T f FloorPanel_ttn h d FloorPanel_Tn t f FloorPanel_ttm h d FloorPanel_Tm t f FloorPanel_Hh H d FloorPanel_Qh Q f FloorPanel_Hc H d FloorPanel_Qc Q fFloorPanel_th h d FloorPanel_qh q f FloorPanel_tc h d FloorPanel_qc q f
01 01
7 30.2 700 26.1 900 32.4 7 22.4 0 0.0 2000 3200 -1  0 7 22.4 2000 3200 7 -7.0 -1  0
7 30.2 700 26.1 900 32.4 7 36.2 700 32.0 900 38.3 0 0.0 7 -22.4 -1  0 2000 -3200
01 02
6 31.4 700 28.4 1800 33.3 6 19.2 0 0.0 1800 3200 -1  0 6 19.2 1800 3200 6 -6.0 -1  0
6 31.4 700 28.4 1800 33.3 6 37.4 700 34.3 1800 39.3 0 0.0 6 -19.2 -1  0 1800 -3200
-999
