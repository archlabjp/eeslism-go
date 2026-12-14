_dc#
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
5 33.4 700 31.7 2100 35.1 5 16.0 0 0.0 2100 3200 -1  0 5 16.0 2100 3200 5 -5.0 -1  0
5 33.4 700 31.7 2100 35.1 5 39.4 700 37.6 2100 41.1 0 0.0 5 -16.0 -1  0 2100 -3200
01 02
6 33.6 700 31.7 2300 35.1 6 19.2 0 0.0 1900 3200 -1  0 6 19.2 1900 3200 6 -6.0 -1  0
6 33.6 700 31.7 2300 35.1 6 39.6 700 37.7 2300 41.1 0 0.0 6 -19.2 -1  0 1900 -3200
01 03
5 33.5 700 32.0 1900 34.7 5 16.0 0 0.0 1700 3200 -1  0 5 16.0 1700 3200 5 -5.0 -1  0
5 33.5 700 32.0 1900 34.7 5 39.5 700 38.0 1900 40.7 0 0.0 5 -16.0 -1  0 1700 -3200
01 04
5 33.7 700 32.1 1900 35.0 5 16.0 0 0.0 1900 3200 -1  0 5 16.0 1900 3200 5 -5.0 -1  0
5 33.7 700 32.1 1900 35.0 5 39.7 700 38.1 1900 40.9 0 0.0 5 -16.0 -1  0 1900 -3200
01 05
5 33.9 700 32.6 1900 35.0 5 16.0 0 0.0 1900 3200 -1  0 5 16.0 1900 3200 5 -5.0 -1  0
5 33.9 700 32.6 1900 35.0 5 39.9 700 38.5 1900 41.0 0 0.0 5 -16.0 -1  0 1900 -3200
01 06
6 33.8 700 32.1 2300 35.1 6 19.2 0 0.0 2300 3200 -1  0 6 19.2 2300 3200 6 -6.0 -1  0
6 33.8 700 32.1 2300 35.1 6 39.7 700 38.1 2300 41.1 0 0.0 6 -19.2 -1  0 2300 -3200
01 07
6 33.4 700 31.7 2300 34.7 6 19.2 0 0.0 2300 3200 -1  0 6 19.2 2300 3200 6 -6.0 -1  0
6 33.4 700 31.7 2300 34.7 6 39.3 700 37.7 2300 40.6 0 0.0 6 -19.2 -1  0 2300 -3200
-999
