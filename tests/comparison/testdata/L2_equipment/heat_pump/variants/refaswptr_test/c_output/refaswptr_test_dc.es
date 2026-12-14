_dc#
-ver ES4.6
-t   L2-05b  Heat  Pump  Variable  Pointer  Test    ;
-dtf refaswptr_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
REFA 1
 HeatPump 1 22
*
#
HeatPump_Ht H d HeatPump_T T f HeatPump_ttn h d HeatPump_Tn t f HeatPump_ttm h d HeatPump_Tm t f
HeatPump_Hh H d HeatPump_Qh Q f HeatPump_Hc H d HeatPump_Qc Q f
HeatPump_th h d HeatPump_qh q f HeatPump_tc h d HeatPump_qc q f
HeatPump_He H d HeatPump_E E f HeatPump_te h d HeatPump_Em e f
HeatPump_Hp H d HeatPump_P E f HeatPump_tp h d HeatPump_Pm e f

01 01
24 45.0 2400 45.0 2400 45.0 0 0.0 0 0.0 -1  0 -1  0 24 0.0 2400  0 24 2.4 2400 100
01 02
24 45.0 2400 45.0 2400 45.0 0 0.0 0 0.0 -1  0 -1  0 24 0.0 2400  0 24 2.4 2400 100
01 03
24 45.0 2400 45.0 2400 45.0 0 0.0 0 0.0 -1  0 -1  0 24 0.0 2400  0 24 2.4 2400 100
-999
