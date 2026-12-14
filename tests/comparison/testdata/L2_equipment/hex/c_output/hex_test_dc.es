_dc#
-ver ES4.6
-t   L2-11  HEX  Heat  Exchanger  Test    ;
-dtf hex_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
PIPE 4
 HotInPipe 1 14
 HotOutPipe 1 14
 ColdInPipe 1 14
 ColdOutPipe 1 14
HEX 1
 HeatExchanger 1 28
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

HotInPipe_Ht H d HotInPipe_T T f HotInPipe_ttn h d HotInPipe_Tn t f HotInPipe_ttm h d HotInPipe_Tm t f
HotInPipe_Hh H d HotInPipe_Qh Q f HotInPipe_Hc H d HotInPipe_Qc Q f
HotInPipe_th h d HotInPipe_qh q f HotInPipe_tc h d HotInPipe_qc q f

HotOutPipe_Ht H d HotOutPipe_T T f HotOutPipe_ttn h d HotOutPipe_Tn t f HotOutPipe_ttm h d HotOutPipe_Tm t f
HotOutPipe_Hh H d HotOutPipe_Qh Q f HotOutPipe_Hc H d HotOutPipe_Qc Q f
HotOutPipe_th h d HotOutPipe_qh q f HotOutPipe_tc h d HotOutPipe_qc q f

ColdInPipe_Ht H d ColdInPipe_T T f ColdInPipe_ttn h d ColdInPipe_Tn t f ColdInPipe_ttm h d ColdInPipe_Tm t f
ColdInPipe_Hh H d ColdInPipe_Qh Q f ColdInPipe_Hc H d ColdInPipe_Qc Q f
ColdInPipe_th h d ColdInPipe_qh q f ColdInPipe_tc h d ColdInPipe_qc q f

ColdOutPipe_Ht H d ColdOutPipe_T T f ColdOutPipe_ttn h d ColdOutPipe_Tn t f ColdOutPipe_ttm h d ColdOutPipe_Tm t f
ColdOutPipe_Hh H d ColdOutPipe_Qh Q f ColdOutPipe_Hc H d ColdOutPipe_Qc Q f
ColdOutPipe_th h d ColdOutPipe_qh q f ColdOutPipe_tc h d ColdOutPipe_qc q f

HeatExchanger:c_Ht H d HeatExchanger:c_T T f HeatExchanger:c_ttn h d HeatExchanger:c_Tn t f HeatExchanger:c_ttm h d HeatExchanger:c_Tm t f
HeatExchanger:c_Hh H d HeatExchanger:c_Qh Q f HeatExchanger:c_Hc H d HeatExchanger:c_Qc Q f
HeatExchanger:c_th h d HeatExchanger:c_qh q f HeatExchanger:c_tc h d HeatExchanger:c_qc q f
HeatExchanger:h_Ht H d HeatExchanger:h_T T f HeatExchanger:h_ttn h d HeatExchanger:h_Tn t f HeatExchanger:h_ttm h d HeatExchanger:h_Tm t f
HeatExchanger:h_Hh H d HeatExchanger:h_Qh Q f HeatExchanger:h_Hc H d HeatExchanger:h_Qc Q f
HeatExchanger:h_th h d HeatExchanger:h_qh q f HeatExchanger:h_tc h d HeatExchanger:h_qc q f
01 01
24 11.3 600 11.2 1200 11.4 24 97.8 0 0.0 600 4082 -1  0 24 97.8 600 4082 24 -24.0 -1  0
24 11.4 2400 11.4 2400 11.4 6 0.0 18 -0.1 1200  3 600 -13
24 25.9 600 25.9 1200 26.0 0 0.0 24 -0.7 -1  0 600 -35
24 11.4 2400 11.4 2400 11.4 6 0.0 18 -0.1 1200  3 600 -13
24 45.4 600 45.4 1200 45.4 0 0.0 24 -1.4 -1  0 600 -64
24 11.3 600 11.2 1200 11.4 24 68.5 0 0.0 600 2857 -1  0 24 60.0 2400 60.0 2400 60.0 0 0.0 24 -68.5 -1  0 600 -2857
01 02
24 11.3 300 11.3 1300 11.4 24 97.8 0 0.0 300 4079 -1  0 24 97.8 300 4079 24 -24.0 -1  0
24 11.4 2400 11.4 2400 11.4 4 0.0 20 -0.2 1300  2 300 -11
24 25.9 300 25.9 1300 26.0 0 0.0 24 -0.7 -1  0 300 -32
24 11.4 2400 11.4 2400 11.4 4 0.0 20 -0.2 1300  2 300 -11
24 45.4 300 45.4 1300 45.4 0 0.0 24 -1.4 -1  0 300 -61
24 11.3 300 11.3 1300 11.4 24 68.5 0 0.0 300 2856 -1  0 24 60.0 2400 60.0 2400 60.0 0 0.0 24 -68.5 -1  0 300 -2856
01 03
24 11.3 500 11.3 1300 11.4 24 97.8 0 0.0 500 4080 -1  0 24 97.8 500 4080 24 -24.0 -1  0
24 11.4 2400 11.4 2400 11.4 4 0.0 19 -0.1 1300  3 500 -11
24 25.9 500 25.9 1300 26.0 0 0.0 24 -0.6 -1  0 500 -33
24 11.4 2400 11.4 2400 11.4 4 0.0 19 -0.1 1300  3 500 -11
24 45.4 500 45.4 1300 45.4 0 0.0 24 -1.3 -1  0 500 -62
24 11.3 500 11.3 1300 11.4 24 68.4 0 0.0 500 2856 -1  0 24 60.0 2400 60.0 2400 60.0 0 0.0 24 -68.4 -1  0 500 -2856
-999
