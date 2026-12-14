_dc#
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

07 20
12 42.0 1800 30.3 1200 53.7 12 0.0 0 0.0 1200  0 -1  0 15 5.4 1200 837
12 0.0 1700  0 12 0.0 1800  0 12 -7.0 1200  3
07 21
12 43.2 1800 32.7 1200 53.3 12 0.0 0 0.0 1500  0 -1  0 15 5.7 1200 840
12 0.0 1100  0 12 0.0 1800  0 12 -6.0 1200  3
07 22
12 41.7 1800 31.7 1200 52.7 12 0.0 0 0.0 1500  0 -1  0 15 5.6 1200 841
12 0.0 1300  0 12 0.0 1800  0 12 -7.0 1200  3
07 23
12 37.3 700 26.7 1200 45.9 12 0.0 0 0.0 1400  0 -1  0 15 4.2 1200 610
12 0.0 1600  0 12 0.0 1800  0 12 -9.0 1200  2
07 24
12 40.1 1700 29.7 1200 55.8 12 0.0 0 0.0 1300  0 -1  0 15 4.7 1200 881
12 0.0 1100  0 12 0.0 1800  0 12 -7.0 1200  3
07 25
12 42.9 1800 32.5 1200 53.8 12 0.0 0 0.0 1500  0 -1  0 15 5.5 1200 832
12 0.0 1800  0 12 0.0 1800  0 12 -7.0 1200  3
-999
