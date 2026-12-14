_dc#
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

07 20
24 28.8 2400 25.9 1300 32.7 11 0.1 13 -0.1 2400 12 1300 -20
24 3.6 2400 150 24 3.6 2400 150 24 0.0 2400  0
07 21
24 29.4 500 25.7 1400 34.0 12 0.1 12 -0.2 2400 12 1400 -23
24 3.6 2400 150 24 3.6 2400 150 24 0.0 2400  0
07 22
24 28.8 400 25.5 1200 32.2 14 0.1 10 -0.1 400 16 1200 -13
24 3.6 2300 150 24 3.6 2400 150 24 0.0 2400  0
07 23
24 27.0 600 24.8 1500 29.9 20 0.3 4 -0.0 600 21 1500 -3
24 3.6 2200 150 24 3.6 2400 150 24 0.0 2400  0
07 24
24 28.1 300 25.2 1300 33.0 18 0.2 6 -0.1 300 16 1100 -17
24 3.6 2400 150 24 3.6 2400 150 24 0.0 2400  0
07 25
24 28.6 400 24.8 1500 32.6 15 0.1 9 -0.1 400 18 1200 -16
24 3.6 1800 150 24 3.6 2400 150 24 0.0 2400  0
07 26
24 30.3 400 26.1 1400 35.1 11 0.1 13 -0.2 2400 15 1400 -24
24 3.6 2300 150 24 3.6 2400 150 24 0.0 2400  0
-999
