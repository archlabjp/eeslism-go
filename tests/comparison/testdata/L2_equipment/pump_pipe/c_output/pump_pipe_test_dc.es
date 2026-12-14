_dc#
-ver ES4.6
-t   L2-08  Pump  and  Pipe  Test    ;
-dtf pump_pipe_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
PIPE 2
 SupplyPipe 1 14
 ReturnPipe 1 14
PUMP  1
 CircPump 1 12
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

SupplyPipe_Ht H d SupplyPipe_T T f SupplyPipe_ttn h d SupplyPipe_Tn t f SupplyPipe_ttm h d SupplyPipe_Tm t f
SupplyPipe_Hh H d SupplyPipe_Qh Q f SupplyPipe_Hc H d SupplyPipe_Qc Q f
SupplyPipe_th h d SupplyPipe_qh q f SupplyPipe_tc h d SupplyPipe_qc q f

ReturnPipe_Ht H d ReturnPipe_T T f ReturnPipe_ttn h d ReturnPipe_Tn t f ReturnPipe_ttm h d ReturnPipe_Tm t f
ReturnPipe_Hh H d ReturnPipe_Qh Q f ReturnPipe_Hc H d ReturnPipe_Qc Q f
ReturnPipe_th h d ReturnPipe_qh q f ReturnPipe_tc h d ReturnPipe_qc q f

CircPump_Hq H d CircPump_Q Q f CircPump_tq h d CircPump_Qm q f
CircPump_He H d CircPump_E E f CircPump_te h d CircPump_Em e f
CircPump_Hg H d CircPump_G M f CircPump_tg h d CircPump_Gm m f

01 01
24 49.1 600 48.0 1200 50.4 24 11.0 0 0.0 600 501 -1  0 24 11.0 600 501 24 -24.0 -1  0
24 60.0 2400 60.0 2400 60.0 0 0.0 24 -5.9 -1  0 600 -271
24 54.1 600 53.5 1200 54.8 0 0.0 24 -5.3 -1  0 600 -240
24 0.2 2400 10 24 2.4 2400 100 24 0.0 2400  0
01 02
24 49.0 300 48.4 1300 50.2 24 11.0 0 0.0 300 485 -1  0 24 11.0 300 485 24 -24.0 -1  0
24 60.0 2400 60.0 2400 60.0 0 0.0 24 -6.0 -1  0 300 -263
24 54.1 300 53.7 1300 54.7 0 0.0 24 -5.3 -1  0 300 -233
24 0.2 2400 10 24 2.4 2400 100 24 0.0 2400  0
01 03
24 49.2 500 48.3 1300 50.3 24 10.9 0 0.0 500 490 -1  0 24 10.9 500 490 24 -24.0 -1  0
24 60.0 2400 60.0 2400 60.0 0 0.0 24 -5.9 -1  0 500 -265
24 54.1 500 53.7 1300 54.7 0 0.0 24 -5.2 -1  0 500 -235
24 0.2 2400 10 24 2.4 2400 100 24 0.0 2400  0
-999
