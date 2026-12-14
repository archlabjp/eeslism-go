_dc#
-ver ES4.6
-t   L2-02b  Solar  Collector  Variable  Pointer  Test    ;
-dtf collvptr_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
COL 1
 Collector 1 18
*
#
Collector_Ht H d Collector_T T f Collector_ttn h d Collector_Tn t f Collector_ttm h d Collector_Tm t f
Collector_Hh H d Collector_Qh Q f Collector_Hc H d Collector_Qc Q f
Collector_th h d Collector_qh q f Collector_tc h d Collector_qc q f
Collector_He H d Collector_S E f Collector_te h d Collector_Sm e f

07 20
24 34.8 2400 25.9 1200 53.7 24 0.0 0 0.0 1200  0 -1  0 15 5.4 1200 837
07 21
24 35.3 400 25.7 1200 53.3 24 0.0 0 0.0 1500  0 -1  0 15 5.7 1200 840
-999
