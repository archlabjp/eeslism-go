_dc#
-ver ES4.6
-t   Radiant  floor  heating  built  in  Go    ;
-dtf radiant_floor.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
BOI  1
 Boiler 1 22
PUMP  1
 CircPump 1 12
RPNL 1
 FloorPanel 1 20
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

CircPump_Hq H d CircPump_Q Q f CircPump_tq h d CircPump_Qm q f
CircPump_He H d CircPump_E E f CircPump_te h d CircPump_Em e f
CircPump_Hg H d CircPump_G M f CircPump_tg h d CircPump_Gm m f

FloorPanel_Hto H d FloorPanel_To T f FloorPanel_ttno h d FloorPanel_Ton t f FloorPanel_ttm h d FloorPanel_Tom t f FloorPanel_Ht H d FloorPanel_T T f FloorPanel_ttn h d FloorPanel_Tn t f FloorPanel_ttm h d FloorPanel_Tm t f FloorPanel_Hh H d FloorPanel_Qh Q f FloorPanel_Hc H d FloorPanel_Qc Q fFloorPanel_th h d FloorPanel_qh q f FloorPanel_tc h d FloorPanel_qc q f
01 01
8 35.0 100 27.7 1400 37.0 8 25.6 0 0.0 2300 3200 -1  0 8 25.6 2300 3200 8 -8.0 -1  0
8 0.0 700  6 8 0.5 2300 60 8 0.0 2300  0
8 35.0 100 27.7 1400 37.0 8 41.0 100 33.7 1400 43.0 0 0.0 8 -25.6 -1  0 700 -3206
01 02
6 35.9 700 35.2 1800 36.3 6 19.2 0 0.0 2200 3200 -1  0 6 19.2 2200 3200 6 -6.0 -1  0
6 0.0 1800  6 6 0.4 2200 60 6 0.0 2200  0
6 35.9 700 35.2 1800 36.3 6 41.9 700 41.1 1800 42.3 0 0.0 6 -19.2 -1  0 1800 -3206
-999
