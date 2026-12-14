_mc#
-ver ES4.6
-t   L2-11  OMVAV  Solar  Air  Collector  Test    ;
-dtf omvav_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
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
01 07
63 0.0 1061400  0 63 6.3 1071700 100 63 0.0 1071700  0
63 22.1 1071700 9.6 1011200 31.7 63 9.5 1070900 3.6 1011200 13.7 63 40.2 0 0.0 1051200 1000 -1  0
72 363.5 0 0.0 1061200 9411 -1  0
-999
