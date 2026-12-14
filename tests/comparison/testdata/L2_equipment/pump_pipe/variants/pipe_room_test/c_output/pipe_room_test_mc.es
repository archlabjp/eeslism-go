_mc#
-ver ES4.6
-t   L2-08e  Pipe  in  Room  Test    ;
-dtf pipe_room_test.txt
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

01 03
72 51.1 1010200 50.7 1032200 51.4 72 26.8 0 0.0 1010200 391 -1  0 72 26.8 1010200 391 72 -71.9 -1  0
72 60.0 1032400 60.0 1032400 60.0 0 0.0 72 -14.6 -1  0 1010200 -212
72 55.2 1010200 54.9 1032200 55.3 0 0.0 72 -13.0 -1  0 1010200 -188
72 0.7 1032400 10 72 7.2 1032400 100 72 0.0 1032400  0
-999
