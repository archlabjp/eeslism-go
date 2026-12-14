_mc#
-ver ES4.6
-t   L2-FAN  Fan  Test    ;
-dtf fan_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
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

07 26
168 28.7 7250400 24.8 7261400 35.1 101 1.0 67 -0.7 7230600 21 7261400 -24
168 25.2 7262300 150 168 25.2 7262400 150 168 0.0 7262400  0
-999
