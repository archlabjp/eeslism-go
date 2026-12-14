_dc#
-ver ES4.6
-t   L2-04  Total  Heat  Exchanger  Test    ;
-dtf thex_test.txt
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
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 11.3 800 10.7 1600 11.8 24 7.5 600 2.5 1200 13.7
24 0.0 700 0.0 1700 0.0 24 0.0 1300 0.0 1700 0.0
5 0.2 19 -3.4 1200 78 600 -291
22 1.2 2 -0.1 800 96 1300 -36
6 0.2 18 -2.3 1200 78 600 -205
01 02
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 11.3 800 11.0 1500 11.7 24 7.2 300 4.3 1300 12.7
24 0.0 200 0.0 1600 0.0 24 0.0 100 0.0 1600 0.0
4 0.1 20 -3.5 1300 41 200 -246
24 1.4 0 0.0 400 101 -1  0
4 0.1 20 -2.2 1300 62 100 -161
01 03
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 11.5 700 11.0 1600 11.9 24 8.0 500 3.8 1300 13.2
24 0.0 2300 0.0 100 0.0 24 0.0 2300 0.0 100 0.0
4 0.1 20 -3.1 1300 52 500 -253
18 0.9 6 -0.1 2400 80 1500 -25
4 0.1 20 -2.2 1300 43 100 -176
-999
