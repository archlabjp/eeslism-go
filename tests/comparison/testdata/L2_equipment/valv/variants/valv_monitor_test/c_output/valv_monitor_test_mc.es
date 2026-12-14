_mc#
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

01 03
72 11.2 1010600 10.8 1011200 11.6 72 130.6 0 0.0 1010600 1838 -1  0 72 130.6 1010600 1838 72 -71.9 -1  0
72 11.4 1032400 11.4 1032400 11.4 14 0.0 57 -0.7 1011200  6 1010600 -22
72 11.4 1032400 11.4 1032400 11.4 14 0.0 57 -0.7 1011200  5 1010600 -21
72 40.0 1010600 40.0 1011600 40.0 0 0.0 72 -5.7 -1  0 1010600 -92
-999
