_dc#
-ver ES4.6
-t   L2-09b  VALV  Monitor  Option  Test    ;
-dtf valv_monitor_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
PIPE 3
 HotPipe 1 14
 ColdPipe 1 14
 OutPipe 1 14
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

HotPipe_Ht H d HotPipe_T T f HotPipe_ttn h d HotPipe_Tn t f HotPipe_ttm h d HotPipe_Tm t f
HotPipe_Hh H d HotPipe_Qh Q f HotPipe_Hc H d HotPipe_Qc Q f
HotPipe_th h d HotPipe_qh q f HotPipe_tc h d HotPipe_qc q f

ColdPipe_Ht H d ColdPipe_T T f ColdPipe_ttn h d ColdPipe_Tn t f ColdPipe_ttm h d ColdPipe_Tm t f
ColdPipe_Hh H d ColdPipe_Qh Q f ColdPipe_Hc H d ColdPipe_Qc Q f
ColdPipe_th h d ColdPipe_qh q f ColdPipe_tc h d ColdPipe_qc q f

OutPipe_Ht H d OutPipe_T T f OutPipe_ttn h d OutPipe_Tn t f OutPipe_ttm h d OutPipe_Tm t f
OutPipe_Hh H d OutPipe_Qh Q f OutPipe_Hc H d OutPipe_Qc Q f
OutPipe_th h d OutPipe_qh q f OutPipe_tc h d OutPipe_qc q f

01 01
24 11.1 600 10.8 1200 11.6 24 43.5 0 0.0 600 1838 -1  0 24 43.5 600 1838 24 -24.0 -1  0
24 11.4 2400 11.4 2400 11.4 6 0.0 18 -0.2 1200  6 600 -22
24 11.4 2400 11.4 2400 11.4 6 0.0 18 -0.2 1200  5 600 -21
24 40.0 600 40.0 1600 40.0 0 0.0 24 -1.9 -1  0 600 -92
01 02
24 11.1 300 10.9 1300 11.5 24 43.6 0 0.0 300 1830 -1  0 24 43.6 300 1830 24 -24.0 -1  0
24 11.4 2400 11.4 2400 11.4 4 0.0 20 -0.2 1300  3 300 -17
24 11.4 2400 11.4 2400 11.4 4 0.0 20 -0.2 1300  3 300 -17
24 40.0 300 40.0 1200 40.0 0 0.0 24 -1.9 -1  0 300 -87
01 03
24 11.2 500 10.9 1300 11.5 24 43.5 0 0.0 500 1832 -1  0 24 43.5 500 1832 24 -24.0 -1  0
24 11.4 2400 11.4 2400 11.4 4 0.0 19 -0.2 1300  4 500 -18
24 11.4 2400 11.4 2400 11.4 4 0.0 19 -0.2 1300  4 500 -18
24 40.0 500 40.0 1600 40.0 0 0.0 24 -1.9 -1  0 500 -89
-999
