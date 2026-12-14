_dc#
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
01 01
9 0.0 1400  0 9 0.9 1700 100 9 0.0 1700  0
9 23.7 1700 12.6 1200 31.7 9 11.0 900 6.4 1200 13.7 9 5.8 0 0.0 1200 905 -1  0
10 53.5 0 0.0 1200 9074 -1  0
01 02
9 -0.0 1500  0 9 0.9 1700 100 9 0.0 1700  0
9 20.5 1700 12.8 1200 27.1 9 10.0 900 6.5 1300 12.7 9 4.8 0 0.0 1200 776 -1  0
10 44.2 0 0.0 1200 8946 -1  0
01 03
9 0.0 900  0 9 0.9 1700 100 9 0.0 1700  0
9 23.2 1700 15.9 1300 29.9 9 11.3 900 8.2 1300 13.2 9 5.4 0 0.0 1200 843 -1  0
10 50.3 0 0.0 1200 8972 -1  0
01 04
9 0.0 900  0 9 0.9 1700 100 9 0.0 1700  0
9 24.1 1700 15.9 1200 30.3 9 11.9 900 8.7 1400 13.4 9 5.5 0 0.0 1200 893 -1  0
11 51.2 0 0.0 1200 8818 -1  0
01 05
9 -0.0 1700  0 9 0.9 1700 100 9 0.0 1700  0
9 23.3 1700 13.4 1200 30.1 9 8.7 1700 6.8 1200 10.2 9 6.6 0 0.0 1200 1000 -1  0
10 55.3 0 0.0 1200 9286 -1  0
01 06
9 0.0 1400  0 9 0.9 1700 100 9 0.0 1700  0
9 20.5 1700 12.6 1200 26.1 9 6.8 900 4.8 1300 8.1 9 6.2 0 0.0 1200 954 -1  0
11 56.4 0 0.0 1200 9411 -1  0
01 07
9 0.0 1700  0 9 0.9 1700 100 9 0.0 1700  0
9 19.7 1700 9.6 1200 26.7 9 6.4 900 3.6 1400 8.1 9 6.0 0 0.0 1200 990 -1  0
10 52.6 0 0.0 1200 8995 -1  0
-999
