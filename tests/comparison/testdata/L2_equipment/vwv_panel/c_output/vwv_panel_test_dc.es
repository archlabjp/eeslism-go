_dc#
-ver ES4.6
-t   L2-VWV  floor  panel  (pfloor)    ;
-dtf vwv_panel_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
RPNL 1
 FloorPanel 1 20
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

FloorPanel_Hto H d FloorPanel_To T f FloorPanel_ttno h d FloorPanel_Ton t f FloorPanel_ttm h d FloorPanel_Tom t f FloorPanel_Ht H d FloorPanel_T T f FloorPanel_ttn h d FloorPanel_Tn t f FloorPanel_ttm h d FloorPanel_Tm t f FloorPanel_Hh H d FloorPanel_Qh Q f FloorPanel_Hc H d FloorPanel_Qc Q fFloorPanel_th h d FloorPanel_qh q f FloorPanel_tc h d FloorPanel_qc q f
01 08
24 33.2 200 30.7 800 35.3 24 52.5 0 0.0 800 3528 -1  0 24 52.5 800 3528 24 -24.0 -1  0
24 33.2 200 30.7 800 35.3 24 45.0 2400 45.0 2400 45.0 0 0.0 24 -52.5 -1  0 800 -3528
01 09
24 32.5 2400 30.5 800 35.2 24 44.0 0 0.0 800 3627 -1  0 24 44.0 800 3627 24 -24.0 -1  0
24 32.5 2400 30.5 800 35.2 24 45.0 2400 45.0 2400 45.0 0 0.0 24 -44.0 -1  0 800 -3627
01 10
24 32.2 300 30.3 800 35.2 24 37.8 0 0.0 800 3865 -1  0 24 37.8 800 3865 24 -24.0 -1  0
24 32.2 300 30.3 800 35.2 24 45.0 2400 45.0 2400 45.0 0 0.0 24 -37.8 -1  0 800 -3865
-999
