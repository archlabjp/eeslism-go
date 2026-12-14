_dc#
-ver ES4.6
-t   L3-02  Radiant  Ceiling  Cooling  Test    ;
-dtf radiant_ceiling_cooling.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
BOI  1
 Chiller 1 22
RPNL 1
 CeilingPanel 1 20
*
#
Chiller_Ht H d Chiller_T T f Chiller_ttn h d Chiller_Tn t f Chiller_ttm h d Chiller_Tm t f
Chiller_Hh H d Chiller_Qh Q f Chiller_Hc H d Chiller_Qc Q f
Chiller_th h d Chiller_qh q f Chiller_tc h d Chiller_qc q f
Chiller_He H d Chiller_E E f Chiller_te h d Chiller_Em e f
Chiller_Hp H d Chiller_P E f Chiller_tp h d Chiller_Pm e f

CeilingPanel_Hto H d CeilingPanel_To T f CeilingPanel_ttno h d CeilingPanel_Ton t f CeilingPanel_ttm h d CeilingPanel_Tom t f CeilingPanel_Ht H d CeilingPanel_T T f CeilingPanel_ttn h d CeilingPanel_Tn t f CeilingPanel_ttm h d CeilingPanel_Tm t f CeilingPanel_Hh H d CeilingPanel_Qh Q f CeilingPanel_Hc H d CeilingPanel_Qc Q fCeilingPanel_th h d CeilingPanel_qh q f CeilingPanel_tc h d CeilingPanel_qc q f
07 25
12 23.3 2000 20.1 1200 25.6 0 0.0 12 -41.7 -1  0 1200 -4427 12 -41.7 -1  0 12 -12.0 -1  0
12 23.3 2000 20.1 1200 25.6 12 15.0 2000 15.0 2000 15.0 12 41.7 0 0.0 1200 4427 -1  0
07 26
12 24.5 2000 21.0 1300 26.7 0 0.0 12 -47.9 -1  0 1300 -4906 12 -47.9 -1  0 12 -12.0 -1  0
12 24.5 2000 21.0 1300 26.7 12 15.0 2000 15.0 2000 15.0 12 47.9 0 0.0 1300 4906 -1  0
07 27
12 24.6 2000 21.4 1200 26.4 0 0.0 12 -48.3 -1  0 1200 -4780 12 -48.3 -1  0 12 -12.0 -1  0
12 24.6 2000 21.4 1200 26.4 12 15.0 2000 15.0 2000 15.0 12 48.3 0 0.0 1200 4780 -1  0
07 28
12 23.2 2000 20.9 1300 25.0 0 0.0 12 -41.0 -1  0 1300 -4171 12 -41.0 -1  0 12 -12.0 -1  0
12 23.2 2000 20.9 1300 25.0 12 15.0 2000 15.0 2000 15.0 12 41.0 0 0.0 1300 4171 -1  0
07 29
12 22.4 2000 20.7 1200 23.4 0 0.0 12 -37.0 -1  0 1200 -3523 12 -37.0 -1  0 12 -12.0 -1  0
12 22.4 2000 20.7 1200 23.4 12 15.0 2000 15.0 2000 15.0 12 37.0 0 0.0 1200 3523 -1  0
07 30
12 22.3 2000 20.6 1300 25.8 0 0.0 12 -36.7 -1  0 1300 -4508 12 -36.7 -1  0 12 -12.0 -1  0
12 22.3 2000 20.6 1300 25.8 12 15.0 2000 15.0 2000 15.0 12 36.7 0 0.0 1300 4508 -1  0
07 31
12 24.2 2000 21.0 1300 27.0 0 0.0 12 -46.4 -1  0 1300 -5000 12 -46.4 -1  0 12 -12.0 -1  0
12 24.2 2000 21.0 1300 27.0 12 15.0 2000 15.0 1300 15.1 12 46.4 0 0.0 1300 5000 -1  0
-999
