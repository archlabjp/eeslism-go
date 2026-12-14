_dc#
-ver ES4.6
-t   L2-05  Heat  Pump  (REFA)  Test    ;
-dtf heat_pump_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
REFA 1
 HeatPump 1 22
HCC 1
HeatingCoil 4 42 14 14 14
PUMP  1
 SupplyFan 1 12
*
#
HeatPump_Ht H d HeatPump_T T f HeatPump_ttn h d HeatPump_Tn t f HeatPump_ttm h d HeatPump_Tm t f
HeatPump_Hh H d HeatPump_Qh Q f HeatPump_Hc H d HeatPump_Qc Q f
HeatPump_th h d HeatPump_qh q f HeatPump_tc h d HeatPump_qc q f
HeatPump_He H d HeatPump_E E f HeatPump_te h d HeatPump_Em e f
HeatPump_Hp H d HeatPump_P E f HeatPump_tp h d HeatPump_Pm e f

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

01 01
17 14.4 600 9.3 1200 18.7 17 21.8 0 0.0 600 1495 -1  0 17 0.0 2200  0 17 1.7 2200 100
17 8.6 600 2.5 1200 13.7 17 21.8 0 0.0 600 1495 -1  0 17 0.0037 1300 0.0030 1700 0.0042 9 0.0 0 0.0 2100  0 -1  0 17 45.0 2200 45.0 2200 45.0 0 0.0 17 -21.8 -1  0 600 -1495
17 0.0 2200  0 17 1.7 2200 100 17 0.0 2200  0
01 02
17 14.0 700 10.9 1300 17.9 17 22.1 0 0.0 700 1428 -1  0 17 0.0 2200  0 17 1.7 2200 100
17 8.1 700 4.4 1300 12.7 17 22.1 0 0.0 700 1428 -1  0 17 0.0041 1000 0.0035 1600 0.0048 7 0.0 0 0.0 1900  0 -1  0 17 45.0 2200 45.0 2200 45.0 0 0.0 17 -22.1 -1  0 700 -1428
17 0.0 2200  0 17 1.7 2200 100 17 0.0 2200  0
01 03
17 15.0 600 11.3 1300 18.3 17 21.3 0 0.0 600 1411 -1  0 17 0.0 2200  0 17 1.7 2200 100
17 9.3 600 4.9 1300 13.2 17 21.3 0 0.0 600 1411 -1  0 17 0.0034 2200 0.0028 1000 0.0040 11 0.0 0 0.0 2200  0 -1  0 17 45.0 2200 45.0 2200 45.0 0 0.0 17 -21.3 -1  0 600 -1411
17 0.0 2200  0 17 1.7 2200 100 17 0.0 2200  0
-999
