_dc#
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

07 01
14 0.8 1200 148
14 0.3 1200 50
07 02
15 2.1 800 327
15 0.7 800 112
07 03
14 1.1 1400 154
14 0.4 1400 53
-999
