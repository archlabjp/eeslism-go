_dc#
-ver ES4.6
-t   L2-09c  Single  Valve  Test    ;
-dtf valv_single_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
PIPE 1
 Pipe 1 14
PUMP  1
 Fan 1 12
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

Pipe_Ht H d Pipe_T T f Pipe_ttn h d Pipe_Tn t f Pipe_ttm h d Pipe_Tm t f
Pipe_Hh H d Pipe_Qh Q f Pipe_Hc H d Pipe_Qc Q f
Pipe_th h d Pipe_qh q f Pipe_tc h d Pipe_qc q f

Fan_Hq H d Fan_Q Q f Fan_tq h d Fan_Qm q f
Fan_He H d Fan_E E f Fan_te h d Fan_Em e f
Fan_Hg H d Fan_G M f Fan_tg h d Fan_Gm m f

01 01
13 19.8 800 18.2 2000 21.0 13 21.0 0 0.0 800 1682 -1  0 13 21.0 800 1682 13 -13.0 -1  0
13 60.0 2000 60.0 2000 60.0 0 0.0 13 -1.6 -1  0 800 -136
13 0.0 2000  0 13 1.3 2000 100 13 1.3 2000 100
01 02
13 21.5 800 20.1 2000 22.5 13 20.1 0 0.0 800 1605 -1  0 13 20.1 800 1605 13 -13.0 -1  0
13 60.0 2000 60.0 2000 60.0 0 0.0 13 -1.6 -1  0 800 -132
13 0.0 2000  0 13 1.3 2000 100 13 1.3 2000 100
01 03
13 22.8 800 21.4 2000 23.7 13 19.5 0 0.0 800 1553 -1  0 13 19.5 800 1553 13 -13.0 -1  0
13 60.0 2000 60.0 2000 60.0 0 0.0 13 -1.6 -1  0 800 -132
13 0.0 2000  0 13 1.3 2000 100 13 1.3 2000 100
-999
