_dc#
-ver ES4.6
-t   L2  Storage  Tank  Batch  Operation  Test    ;
-dtf stank_batch_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
STANK 1
Tank:1B 1 17
*
#
Tank_Ts t f 
Tank:B_Ht H d Tank:B_T T f Tank:B_ttn h d Tank:B_Tn t f Tank:B_ttm h d Tank:B_Tm t f
Tank:B_Hh H d Tank:B_Qh Q f Tank:B_Hc H d Tank:B_Qc Q f
Tank:B_th h d Tank:B_qh q f Tank:B_tc h d Tank:B_qc q f
Tank_Qls Q f Tank_Qst Q f

01 01
-50.6
24 10.5 1900 0.0 2400 11.4 0 0.0 0 0.0 -1  0 -1  0  -1.3 -0.5
01 02
-52.9
24 10.5 1900 0.0 2400 11.4 0 0.0 0 0.0 -1  0 -1  0  -1.5 1.3
-999
