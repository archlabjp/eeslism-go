_mc#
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
07 31
84 23.5 7252000 20.1 7311300 27.0 0 0.0 84 -299.1 -1  0 7311300 -5000 84 -299.1 -1  0 84 -83.9 -1  0
84 23.5 7252000 20.1 7311300 27.0 84 15.0 7312000 15.0 7311300 15.1 84 299.1 0 0.0 7311300 5000 -1  0
-999
