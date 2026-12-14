_dc#
-ver ES4.6
-t   L2-03b  Storage  Tank  Variable  Pointer  Test    ;
-dtf stankvptr_test.txt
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
6 56.4 100 51.1 600 58.8 6 4.6 0 0.0 100 1861 -1  0 6 4.6 100 1861 6 -6.0 -1  0
55.2
6 60.0 600 60.0 600 60.0 0 0.0 6 -4.6 -1  0 100 -1861 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0  4.5 0.0
01 02
6 56.4 100 51.2 600 58.8 6 4.5 0 0.0 100 1844 -1  0 6 4.5 100 1844 6 -6.0 -1  0
55.2
6 60.0 600 60.0 600 60.0 0 0.0 6 -4.5 -1  0 100 -1844 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0  4.5 -0.0
01 03
6 56.4 100 51.1 600 58.8 6 4.6 0 0.0 100 1861 -1  0 6 4.6 100 1861 6 -6.0 -1  0
55.2
6 60.0 600 60.0 600 60.0 0 0.0 6 -4.6 -1  0 100 -1861 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0  4.5 0.1
-999
