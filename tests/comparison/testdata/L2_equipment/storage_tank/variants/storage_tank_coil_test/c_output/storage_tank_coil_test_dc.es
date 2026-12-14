_dc#
-ver ES4.6
-t   L2-03c  Storage  Tank  Coil  HX  Test    ;
-dtf storage_tank_coil_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
STANK 1
Tank:2CD 1 31
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

Tank_Ts t f 
Tank:C_Ht H d Tank:C_T T f Tank:C_ttn h d Tank:C_Tn t f Tank:C_ttm h d Tank:C_Tm t f
Tank:C_Hh H d Tank:C_Qh Q f Tank:C_Hc H d Tank:C_Qc Q f
Tank:C_th h d Tank:C_qh q f Tank:C_tc h d Tank:C_qc q f
Tank:D_Ht H d Tank:D_T T f Tank:D_ttn h d Tank:D_Tn t f Tank:D_ttm h d Tank:D_Tm t f
Tank:D_Hh H d Tank:D_Qh Q f Tank:D_Hc H d Tank:D_Qc Q f
Tank:D_th h d Tank:D_qh q f Tank:D_tc h d Tank:D_qc q f
Tank_Qls Q f Tank_Qst Q f

01 01
6 58.8 100 56.3 600 59.6 6 1.5 0 0.0 100 774 -1  0 6 1.5 100 774 6 -6.0 -1  0
19.6
6 60.0 600 60.0 600 60.0 0 0.0 6 -1.5 -1  0 100 -774 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0  1.6 -0.1
01 02
6 58.8 100 56.3 600 59.6 6 1.5 0 0.0 100 768 -1  0 6 1.5 100 768 6 -6.0 -1  0
19.3
6 60.0 600 60.0 600 60.0 0 0.0 6 -1.5 -1  0 100 -768 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0  1.7 -0.1
01 03
6 58.8 100 56.3 600 59.6 6 1.5 0 0.0 100 775 -1  0 6 1.5 100 775 6 -6.0 -1  0
19.0
6 60.0 600 60.0 600 60.0 0 0.0 6 -1.5 -1  0 100 -775 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0  1.6 -0.1
-999
