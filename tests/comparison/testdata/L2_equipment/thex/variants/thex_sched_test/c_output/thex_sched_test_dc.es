_dc#
-ver ES4.6
-t   L2-04b  Total  Heat  Exchanger  Schedule  Test    ;
-dtf thex_sched_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  2
 SupplyFan 1 12
 ExhaustFan 1 12
THEX 1
 HeatExchanger 1 48
*
#
SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

ExhaustFan_Hq H d ExhaustFan_Q Q f ExhaustFan_tq h d ExhaustFan_Qm q f
ExhaustFan_He H d ExhaustFan_E E f ExhaustFan_te h d ExhaustFan_Em e f
ExhaustFan_Hg H d ExhaustFan_G M f ExhaustFan_tg h d ExhaustFan_Gm m f

HeatExchanger_Hte H d HeatExchanger_Te T f HeatExchanger_ttne h d HeatExchanger_Ten t f HeatExchanger_ttme h d HeatExchanger_Tem t f
HeatExchanger_Hto H d HeatExchanger_To T f HeatExchanger_ttno h d HeatExchanger_Ton t f HeatExchanger_ttmo h d HeatExchanger_Tom t f
HeatExchanger_Hxe H d HeatExchanger_xe T f HeatExchanger_txne h d HeatExchanger_xen t f HeatExchanger_txme h d HeatExchanger_xem t f
HeatExchanger_Hxo H d HeatExchanger_xo T f HeatExchanger_txno h d HeatExchanger_xon t f HeatExchanger_txmo h d HeatExchanger_xom t f
HeatExchanger_Hhs H d HeatExchanger_Qsh Q f HeatExchanger_Hcs H d HeatExchanger_Qsc Q f
HeatExchanger_ths h d HeatExchanger_qsh q f HeatExchanger_tcs h d HeatExchanger_qsc q f

HeatExchanger_Hhl H d HeatExchanger_Qlh Q f HeatExchanger_Hcl H d HeatExchanger_Qlc Q f
HeatExchanger_thl h d HeatExchanger_qlh q f HeatExchanger_tcl h d HeatExchanger_qlc q f

HeatExchanger_Hht H d HeatExchanger_Qth Q f HeatExchanger_Hct H d HeatExchanger_Qtc Q f
HeatExchanger_tht h d HeatExchanger_qth q f HeatExchanger_tct h d HeatExchanger_qtc q f

01 01
16 0.0 2200  0 16 1.6 2200 100 16 0.0 2200  0
16 0.0 2200  0 16 1.6 2200 100 16 0.0 2200  0
16 11.8 800 11.2 1600 12.2 16 9.0 700 2.8 1200 13.7
16 0.0 800 0.0 1700 0.0 16 0.0 1300 0.0 1700 0.0
5 0.1 11 -1.7 1200 63 700 -296
14 0.6 2 -0.1 800 90 1300 -32
4 0.1 12 -1.2 1200 67 700 -219
01 02
16 0.0 2200  0 16 1.6 2200 100 16 0.0 2200  0
16 0.0 2200  0 16 1.6 2200 100 16 0.0 2200  0
16 11.8 900 11.4 1500 12.1 16 8.3 700 4.4 1300 12.7
16 0.0 800 0.0 1600 0.0 16 0.0 1000 0.0 1600 0.0
2 0.0 14 -2.0 1300 27 700 -249
16 0.8 0 0.0 700 76 -1  0
3 0.1 13 -1.2 1300 53 700 -173
01 03
16 0.0 2200  0 16 1.6 2200 100 16 0.0 2200  0
16 0.0 2200  0 16 1.6 2200 100 16 0.0 2200  0
16 12.0 800 11.4 1600 12.3 16 9.6 700 5.4 1300 13.2
16 0.0 2200 0.0 1300 0.0 16 0.0 2200 0.0 1000 0.0
3 0.1 13 -1.4 1300 38 700 -213
11 0.4 5 -0.1 800 52 1500 -21
3 0.1 13 -1.1 1300 32 700 -178
-999
