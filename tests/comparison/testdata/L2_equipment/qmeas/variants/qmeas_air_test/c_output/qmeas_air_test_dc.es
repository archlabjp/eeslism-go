_dc#
-ver ES4.6
-t   L2-12b  QMEAS  Air  Path  Heat  Meter  Test    ;
-dtf qmeas_air_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
HCC 1
HeatingCoil 4 42 14 14 14
PUMP  1
 SupplyFan 1 12
QMEAS 1
 AirHeatMeter 1 24
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

HeatingCoil_Ht H d HeatingCoil_T T f HeatingCoil_ttn h d HeatingCoil_Tn t f HeatingCoil_ttm h d HeatingCoil_Tm t f
HeatingCoil_Hsh H d HeatingCoil_Qsh Q f HeatingCoil_Hsc H d HeatingCoil_Qsc Q f
HeatingCoil_tsh h d HeatingCoil_qsh q f HeatingCoil_tsc h d HeatingCoil_qsc q f
HeatingCoil_Hx H d HeatingCoil_x X f HeatingCoil_txn h d HeatingCoil_xn x f HeatingCoil_txm h d HeatingCoil_xm c f
HeatingCoil_Hlh H d HeatingCoil_Qlh Q f HeatingCoil_Hlc H d HeatingCoil_Qlc Q f
HeatingCoil_tlh h d HeatingCoil_qlh q f HeatingCoil_tlc h d HeatingCoil_qlc q f
HeatingCoil_Htw H d HeatingCoil_Tw T f HeatingCoil_ttwn h d HeatingCoil_Twn t f HeatingCoil_ttwm h d HeatingCoil_Twm t f
HeatingCoil_Hth H d HeatingCoil_Qth Q f HeatingCoil_Htc H d HeatingCoil_Qtc Q f
HeatingCoil_tth h d HeatingCoil_qth q f HeatingCoil_ttc h d HeatingCoil_qtc q f

SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

AirHeatMeter_Hhs H d AirHeatMeter_Qsh Q f AirHeatMeter_Hcs H d AirHeatMeter_Qsc Q f
AirHeatMeter_ths h d AirHeatMeter_qsh q f AirHeatMeter_tcs h d AirHeatMeter_qsc q f
AirHeatMeter_Hhl H d AirHeatMeter_Qlh Q f AirHeatMeter_Hcl H d AirHeatMeter_Qlc Q f
AirHeatMeter_thl h d AirHeatMeter_qlh q f AirHeatMeter_tcl h d AirHeatMeter_qlc q f
AirHeatMeter_Hht H d AirHeatMeter_Qth Q f AirHeatMeter_Hct H d AirHeatMeter_Qtc Q f
AirHeatMeter_tht h d AirHeatMeter_qth q f AirHeatMeter_tct h d AirHeatMeter_qtc q f

01 01
24 13.5 600 9.3 1200 18.7 24 31.6 0 0.0 600 1495 -1  0 24 31.6 600 1495 24 -24.0 -1  0
24 7.5 600 2.5 1200 13.7 24 31.6 0 0.0 600 1495 -1  0 24 0.0036 1300 0.0030 1700 0.0042 14 0.0 0 0.0 2100  0 -1  0 24 45.0 2400 45.0 2400 45.0 0 0.0 24 -31.6 -1  0 600 -1495
24 4.8 2400 200 24 4.8 2400 200 24 0.0 2400  0
24 31.6 0 0.0 600 1495 -1  0
14 0.0 0 0.0 2100  0 -1  0
24 31.6 0 0.0 600 1495 -1  0
01 02
24 13.3 300 10.8 1300 17.9 24 31.9 0 0.0 300 1432 -1  0 24 31.9 300 1432 24 -24.0 -1  0
24 7.2 300 4.3 1300 12.7 24 31.9 0 0.0 300 1432 -1  0 24 0.0040 100 0.0034 1600 0.0048 10 0.0 0 0.0 1900  0 -1  0 24 45.0 2400 45.0 2400 45.0 0 0.0 24 -31.9 -1  0 300 -1432
24 4.8 2400 200 24 4.8 2400 200 24 0.0 2400  0
24 31.9 0 0.0 300 1432 -1  0
10 0.0 0 0.0 1900  0 -1  0
24 31.9 0 0.0 300 1432 -1  0
01 03
24 13.9 500 10.4 1300 18.3 24 31.2 0 0.0 500 1449 -1  0 24 31.2 500 1449 24 -24.0 -1  0
24 8.0 500 3.8 1300 13.2 24 31.2 0 0.0 500 1449 -1  0 24 0.0035 2300 0.0028 100 0.0042 13 0.0 0 0.0 2300  0 -1  0 24 45.0 2400 45.0 2400 45.0 0 0.0 24 -31.2 -1  0 500 -1449
24 4.8 2400 200 24 4.8 2400 200 24 0.0 2400  0
24 31.2 0 0.0 500 1449 -1  0
13 0.0 0 0.0 2300  0 -1  0
24 31.2 0 0.0 500 1449 -1  0
-999
