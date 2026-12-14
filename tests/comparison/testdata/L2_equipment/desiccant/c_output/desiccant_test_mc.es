_mc#
-ver ES4.6
-t   L2-09  DESICCANT  Batch-type  Desiccant  Test    ;
-dtf desiccant_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  1
 SupplyFan 1 12
*
#
SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

07 22
30 0.0 7221800  0 30 3.0 7221800 100 30 0.0 7221800  0
-999
