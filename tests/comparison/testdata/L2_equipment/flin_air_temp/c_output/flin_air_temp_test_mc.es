_mc#
-ver ES4.6
-t   L2  FLI  temperature-only  air  path  Test    ;
-dtf flin_air_temp_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PIPE 1
 SupplyDuct 1 14
*
#
SupplyDuct_Ht H d SupplyDuct_T T f SupplyDuct_ttn h d SupplyDuct_Tn t f SupplyDuct_ttm h d SupplyDuct_Tm t f
SupplyDuct_Hh H d SupplyDuct_Qh Q f SupplyDuct_Hc H d SupplyDuct_Qc Q f
SupplyDuct_th h d SupplyDuct_qh q f SupplyDuct_tc h d SupplyDuct_qc q f

01 03
72 7.6 1010600 2.5 1011200 13.7 72 4.4 0 0.0 1010600 85 -1  0
-999
