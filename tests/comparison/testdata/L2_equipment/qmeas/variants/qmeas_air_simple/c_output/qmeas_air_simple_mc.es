_mc#
-ver ES4.6
-t   QMEAS  Air  Simple  Test    ;
-dtf qmeas_air_simple.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 1
-cat
PUMP  1
 SupplyFan 1 12
QMEAS 1
 AirMeter 1 24
*
#
SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

AirMeter_Hhs H d AirMeter_Qsh Q f AirMeter_Hcs H d AirMeter_Qsc Q f
AirMeter_ths h d AirMeter_qsh q f AirMeter_tcs h d AirMeter_qsc q f
AirMeter_Hhl H d AirMeter_Qlh Q f AirMeter_Hcl H d AirMeter_Qlc Q f
AirMeter_thl h d AirMeter_qlh q f AirMeter_tcl h d AirMeter_qlc q f
AirMeter_Hht H d AirMeter_Qth Q f AirMeter_Hct H d AirMeter_Qtc Q f
AirMeter_tht h d AirMeter_qth q f AirMeter_tct h d AirMeter_qtc q f

01 01
24 4.8 1011300 200 24 4.8 1012400 200 24 0.0 1012400  0
24 4.8 0 0.0 1011300 200 -1  0
14 0.0 0 0.0 1012100  0 -1  0
24 4.8 0 0.0 1011200 200 -1  0
-999
