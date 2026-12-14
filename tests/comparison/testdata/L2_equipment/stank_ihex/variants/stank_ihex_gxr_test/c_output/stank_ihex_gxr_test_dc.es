_dc#
-ver ES4.6
-t   L2  Storage  Tank  Internal  Heat  Exchanger  gxr  Test    ;
-dtf stank_ihex_gxr_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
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
11 51.8 100 45.7 600 56.2 11 18.9 0 0.0 100 2986 -1  0 11 18.9 100 2986 11 -11.0 -1  0
38.8
11 60.0 1700 60.0 1700 60.0 0 0.0 11 -18.9 -1  0 100 -2986 5 11.4 2100 11.4 2100 11.4 5 16.3 0 0.0 700 4641 -1  0  3.0 -0.4
01 02
11 51.6 100 45.3 600 56.1 11 19.3 0 0.0 100 3086 -1  0 11 19.3 100 3086 11 -11.0 -1  0
38.7
11 60.0 1700 60.0 1700 60.0 0 0.0 11 -19.3 -1  0 100 -3086 5 11.4 2100 11.4 2100 11.4 5 16.3 0 0.0 700 4628 -1  0  3.0 -0.0
-999
