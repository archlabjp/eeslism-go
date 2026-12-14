_dc#
-ver ES4.6
-t   L3-04  Solar  Wall  Test    ;
-dtf solar_wall_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  1
 SupplyFan 1 12
RPNL 1
 SolarPanel 1 28
*
#
SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

SolarPanel_Hto H d SolarPanel_To T f SolarPanel_ttno h d SolarPanel_Ton t f SolarPanel_ttm h d SolarPanel_Tom t f SolarPanel_Ht H d SolarPanel_T T f SolarPanel_ttn h d SolarPanel_Tn t f SolarPanel_ttm h d SolarPanel_Tm t f SolarPanel_Hh H d SolarPanel_Qh Q f SolarPanel_Hc H d SolarPanel_Qc Q fSolarPanel_th h d SolarPanel_qh q f SolarPanel_tc h d SolarPanel_qc q f
SolarPanel_ScolHh H d SolarPanel_ScolQh Q f SolarPanel_ScolHc H d SolarPanel_ScolQc Q fSolarPanel_Scolth h d SolarPanel_Scolqh q f SolarPanel_Scoltc h d SolarPanel_Scolqc q f
01 01
9 -899.1 -1  0 9 0.9 1700 100 9 0.0 1700  0
9 -127.3 1000 -158.0 900 0.0 9 11.0 900 6.4 1200 13.7 0 0.0 9 -62.5 -1  0 1000 -8406
10 53.5 0 0.0 1200 9074 -1  0
01 02
9 -899.1 -1  0 9 0.9 1700 100 9 0.0 1700  0
9 -134.6 1000 -167.5 900 0.0 9 10.0 900 6.5 1300 12.7 0 0.0 9 -65.4 -1  0 1000 -8803
10 44.2 0 0.0 1200 8946 -1  0
01 03
9 -899.1 -1  0 9 0.9 1700 100 9 0.0 1700  0
9 -135.8 1000 -167.0 900 0.0 9 11.3 900 8.2 1300 13.2 0 0.0 9 -66.6 -1  0 1000 -8888
10 50.3 0 0.0 1200 8972 -1  0
-999
