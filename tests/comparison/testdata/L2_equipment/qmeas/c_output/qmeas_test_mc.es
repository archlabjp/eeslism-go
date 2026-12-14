_mc#
-ver ES4.6
-t   L2-12  QMEAS  Heat  Meter  Test    ;
-dtf qmeas_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
BOI  1
 Boiler 1 22
QMEAS 1
 HeatMeter 1 8
RPNL 1
 FloorPanel 1 20
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

HeatMeter_Hht H d HeatMeter_Qth Q f HeatMeter_Hct H d HeatMeter_Qtc Q f
HeatMeter_tht h d HeatMeter_qth q f HeatMeter_tct h d HeatMeter_qtc q f

FloorPanel_Hto H d FloorPanel_To T f FloorPanel_ttno h d FloorPanel_Ton t f FloorPanel_ttm h d FloorPanel_Tom t f FloorPanel_Ht H d FloorPanel_T T f FloorPanel_ttn h d FloorPanel_Tn t f FloorPanel_ttm h d FloorPanel_Tm t f FloorPanel_Hh H d FloorPanel_Qh Q f FloorPanel_Hc H d FloorPanel_Qc Q fFloorPanel_th h d FloorPanel_qh q f FloorPanel_tc h d FloorPanel_qc q f
01 07
119 27.5 1070600 23.9 1012200 28.7 119 380.8 0 0.0 1051800 3200 -1  0 119 380.8 1051800 3200 119 -118.9 -1  0
0 0.0 0 0.0 -1  0 -1  0
119 27.5 1070600 23.9 1012200 28.7 119 42.7 1070600 39.2 1012200 43.9 0 0.0 119 -380.8 -1  0 1051800 -3200
-999
