_dc#
-ver ES4.6
-t   L1-04  Schedule  Control  Test    ;
-dtf simple_room_schedule_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
BOI  1
 Boiler1 1 22
*
#
Boiler1_Ht H d Boiler1_T T f Boiler1_ttn h d Boiler1_Tn t f Boiler1_ttm h d Boiler1_Tm t f
Boiler1_Hh H d Boiler1_Qh Q f Boiler1_Hc H d Boiler1_Qc Q f
Boiler1_th h d Boiler1_qh q f Boiler1_tc h d Boiler1_qc q f
Boiler1_He H d Boiler1_E E f Boiler1_te h d Boiler1_Em e f
Boiler1_Hp H d Boiler1_P E f Boiler1_tp h d Boiler1_Pm e f

01 01
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
01 02
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
01 03
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
01 04
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
01 05
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
01 06
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
01 07
17 45.0 2200 45.0 2200 45.0 0 0.0 0 0.0 -1  0 -1  0 17 0.0 2200  0 17 -17.0 -1  0
-999
