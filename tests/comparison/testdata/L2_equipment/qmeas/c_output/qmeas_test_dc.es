_dc#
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
PIPE 1
 ReturnPipe 1 14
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

ReturnPipe_Ht H d ReturnPipe_T T f ReturnPipe_ttn h d ReturnPipe_Tn t f ReturnPipe_ttm h d ReturnPipe_Tm t f
ReturnPipe_Hh H d ReturnPipe_Qh Q f ReturnPipe_Hc H d ReturnPipe_Qc Q f
ReturnPipe_th h d ReturnPipe_qh q f ReturnPipe_tc h d ReturnPipe_qc q f

HeatMeter_Hht H d HeatMeter_Qth Q f HeatMeter_Hct H d HeatMeter_Qtc Q f
HeatMeter_tht h d HeatMeter_qth q f HeatMeter_tct h d HeatMeter_qtc q f

FloorPanel_Hto H d FloorPanel_To T f FloorPanel_ttno h d FloorPanel_Ton t f FloorPanel_ttm h d FloorPanel_Tom t f FloorPanel_Ht H d FloorPanel_T T f FloorPanel_ttn h d FloorPanel_Tn t f FloorPanel_ttm h d FloorPanel_Tm t f FloorPanel_Hh H d FloorPanel_Qh Q f FloorPanel_Hc H d FloorPanel_Qc Q fFloorPanel_th h d FloorPanel_qh q f FloorPanel_tc h d FloorPanel_qc q f
01 01
17 27.5 600 24.3 2200 28.3 17 54.4 0 0.0 1600 3200 -1  0 17 54.4 1600 3200 17 -17.0 -1  0
17 27.6 600 24.4 2200 28.5 0 0.0 17 -0.5 -1  0 2200 -34
17 53.9 0 0.0 600 3177 -1  0
17 27.6 600 24.4 2200 28.5 17 42.8 600 39.6 2200 43.6 0 0.0 17 -53.9 -1  0 600 -3177
01 02
17 27.4 600 24.2 2200 28.2 17 54.4 0 0.0 2100 3200 -1  0 17 54.4 2100 3200 17 -17.0 -1  0
17 27.5 600 24.3 2200 28.4 0 0.0 17 -0.5 -1  0 2200 -33
17 53.9 0 0.0 600 3177 -1  0
17 27.5 600 24.3 2200 28.4 17 42.7 600 39.5 2200 43.5 0 0.0 17 -53.9 -1  0 600 -3177
01 03
17 27.3 600 24.1 2200 28.2 17 54.4 0 0.0 2200 3200 -1  0 17 54.4 2200 3200 17 -17.0 -1  0
17 27.4 600 24.2 2200 28.3 0 0.0 17 -0.5 -1  0 2200 -33
17 53.9 0 0.0 600 3177 -1  0
17 27.4 600 24.2 2200 28.3 17 42.6 600 39.4 2200 43.4 0 0.0 17 -53.9 -1  0 600 -3177
01 04
17 27.2 600 24.0 2200 28.1 17 54.4 0 0.0 1400 3200 -1  0 17 54.4 1400 3200 17 -17.0 -1  0
17 27.3 600 24.1 2200 28.2 0 0.0 17 -0.5 -1  0 2200 -33
17 53.9 0 0.0 600 3177 -1  0
17 27.3 600 24.1 2200 28.2 17 42.5 600 39.3 2200 43.4 0 0.0 17 -53.9 -1  0 600 -3177
01 05
17 27.1 600 23.9 2200 28.0 17 54.4 0 0.0 2000 3200 -1  0 17 54.4 2000 3200 17 -17.0 -1  0
17 27.3 600 24.0 2200 28.1 0 0.0 17 -0.5 -1  0 2200 -33
17 53.9 0 0.0 600 3178 -1  0
17 27.3 600 24.0 2200 28.1 17 42.4 600 39.2 2200 43.3 0 0.0 17 -53.9 -1  0 600 -3178
01 06
17 27.0 600 23.8 2200 27.9 17 54.4 0 0.0 2100 3200 -1  0 17 54.4 2100 3200 17 -17.0 -1  0
17 27.1 600 23.9 2200 28.0 0 0.0 17 -0.5 -1  0 2200 -32
17 53.9 0 0.0 600 3178 -1  0
17 27.1 600 23.9 2200 28.0 17 42.3 600 39.1 2200 43.2 0 0.0 17 -53.9 -1  0 600 -3178
01 07
17 26.9 600 23.7 2200 27.8 17 54.4 0 0.0 1100 3200 -1  0 17 54.4 1100 3200 17 -17.0 -1  0
17 27.0 600 23.8 2200 27.9 0 0.0 17 -0.5 -1  0 2200 -32
17 53.9 0 0.0 600 3178 -1  0
17 27.0 600 23.8 2200 27.9 17 42.2 600 39.0 2200 43.0 0 0.0 17 -53.9 -1  0 600 -3178
-999
