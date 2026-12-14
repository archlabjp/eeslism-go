_dc#
-ver ES4.6
-t   L2-HEAT_PUMP_COOLING  Cooling  Mode  Test    ;
-dtf heat_pump_cooling_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
REFA 1
 CoolingHP 1 22
*
#
CoolingHP_Ht H d CoolingHP_T T f CoolingHP_ttn h d CoolingHP_Tn t f CoolingHP_ttm h d CoolingHP_Tm t f
CoolingHP_Hh H d CoolingHP_Qh Q f CoolingHP_Hc H d CoolingHP_Qc Q f
CoolingHP_th h d CoolingHP_qh q f CoolingHP_tc h d CoolingHP_qc q f
CoolingHP_He H d CoolingHP_E E f CoolingHP_te h d CoolingHP_Em e f
CoolingHP_Hp H d CoolingHP_P E f CoolingHP_tp h d CoolingHP_Pm e f

07 20
11 -27.1 1800 -27.1 1300 -27.1 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
07 21
11 -27.1 800 -27.1 1400 -27.1 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
07 22
11 -27.1 800 -27.1 1200 -27.1 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
07 23
11 -27.1 800 -27.1 1500 -27.1 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
07 24
11 -27.1 1700 -27.1 1300 -27.1 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
07 25
11 -27.1 800 -27.1 1500 -27.1 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
07 26
11 -27.1 800 -27.1 1400 -27.0 0 0.0 0 0.0 -1  0 -1  0 11 0.0 1800  0 11 1.1 1800 100
-999
