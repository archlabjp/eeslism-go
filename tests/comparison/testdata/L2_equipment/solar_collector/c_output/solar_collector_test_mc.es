_mc#
-ver ES4.6
-t   L2-02  Solar  Collector  Test    ;
-dtf solar_collector_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 6
-cat
COL 1
 Collector 1 18
PUMP  1
 PVPump 1 12
*
#
Collector_Ht H d Collector_T T f Collector_ttn h d Collector_Tn t f Collector_ttm h d Collector_Tm t f
Collector_Hh H d Collector_Qh Q f Collector_Hc H d Collector_Qc Q f
Collector_th h d Collector_qh q f Collector_tc h d Collector_qc q f
Collector_He H d Collector_S E f Collector_te h d Collector_Sm e f

PVPump_Hq H d PVPump_Q Q f PVPump_tq h d PVPump_Qm q f
PVPump_He H d PVPump_E E f PVPump_te h d PVPump_Em e f
PVPump_Hg H d PVPump_G M f PVPump_tg h d PVPump_Gm m f

07 25
72 41.2 7230700 26.7 7241200 55.8 72 0.0 0 0.0 7201200  0 -1  0 90 31.1 7241200 881
72 0.0 7241100  0 72 0.0 7251800  0 72 -42.9 7241200  3
-999
