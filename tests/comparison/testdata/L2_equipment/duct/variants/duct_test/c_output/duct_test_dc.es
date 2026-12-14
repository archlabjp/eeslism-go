_dc#
-ver ES4.6
-t   L2-10  DUCT  Humidity  Control  Test    ;
-dtf duct_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PIPE 1
 SupplyDuct 1 14
PUMP  1
 SupplyFan 1 12
*
#
SupplyDuct_Ht H d SupplyDuct_T T f SupplyDuct_ttn h d SupplyDuct_Tn t f SupplyDuct_ttm h d SupplyDuct_Tm t f
SupplyDuct_Hh H d SupplyDuct_Qh Q f SupplyDuct_Hc H d SupplyDuct_Qc Q f
SupplyDuct_th h d SupplyDuct_qh q f SupplyDuct_tc h d SupplyDuct_qc q f

SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

01 01
24 7.5 600 2.5 1200 13.7 24 1.5 0 0.0 600 85 -1  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
01 02
24 7.2 300 4.3 1300 12.7 24 1.5 0 0.0 300 77 -1  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
01 03
24 8.0 500 3.8 1300 13.2 24 1.4 0 0.0 500 79 -1  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
-999
