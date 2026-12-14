_dc#
-ver ES4.6
-t   L2  OMVAV  Throttling  Test    ;
-dtf omvav_throttle_test.txt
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
9 0.7 1200 150 9 1.4 1700 150 9 0.0 1700  0
9 20.1 1700 13.2 1200 24.3 9 11.0 900 6.4 1200 13.7 9 16.9 0 0.0 1200 3189 -1  0
10 53.5 0 0.0 1200 9074 -1  0
01 02
9 0.6 1300 150 9 1.4 1700 150 9 0.0 1700  0
9 18.3 1700 13.3 1300 21.2 9 10.0 900 6.5 1300 12.7 9 12.6 0 0.0 1200 2716 -1  0
10 44.2 0 0.0 1200 8946 -1  0
01 03
9 0.7 1200 150 9 1.4 1700 150 9 0.0 1700  0
9 20.1 1700 16.5 1300 23.1 9 11.3 900 8.2 1300 13.2 9 15.3 0 0.0 1300 2979 -1  0
10 50.3 0 0.0 1200 8972 -1  0
01 04
9 0.8 1400 150 9 1.4 1700 150 9 0.0 1700  0
9 20.5 1700 16.5 1200 22.9 9 11.9 900 8.7 1400 13.4 9 16.7 0 0.0 1200 3141 -1  0
11 51.2 0 0.0 1200 8818 -1  0
01 05
9 0.7 1300 150 9 1.4 1700 150 9 0.0 1700  0
9 19.3 1700 13.9 1200 21.7 9 8.7 1700 6.8 1200 10.2 9 18.6 0 0.0 1200 3454 -1  0
10 55.3 0 0.0 1200 9286 -1  0
01 06
9 0.3 1300 63 9 1.4 1700 150 9 0.0 1700  0
9 18.2 1700 13.0 1100 20.1 9 6.8 900 4.8 1300 8.1 9 14.2 0 0.0 1200 2895 -1  0
11 56.4 0 0.0 1200 9411 -1  0
01 07
9 0.3 1300 69 9 1.4 1700 150 9 0.0 1700  0
9 17.5 1700 10.0 1200 20.1 9 6.4 900 3.6 1400 8.1 9 13.7 0 0.0 1200 3058 -1  0
10 52.6 0 0.0 1200 8995 -1  0
-999
