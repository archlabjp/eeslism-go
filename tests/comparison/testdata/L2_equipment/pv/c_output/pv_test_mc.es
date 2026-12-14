_mc#
-ver ES4.6
-t   L2-07  PV  Test    ;
-dtf pv_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PV 1
 PVmodule1 1 8
*
#
PVmodule1_Hh H d PVmodule1_E E f 
PVmodule1_th h d PVmodule1_Em e f 
PVmodule1_He H d PVmodule1_S E f PVmodule1_te h d PVmodule1_Sm e f

07 03
43 4.1 7020800 327
43 1.4 7020800 112
-999
