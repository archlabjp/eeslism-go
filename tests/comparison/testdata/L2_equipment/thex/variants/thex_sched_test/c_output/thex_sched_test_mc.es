_mc#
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

01 03
48 0.0 1032200  0 48 4.8 1032200 100 48 0.0 1032200  0
48 0.0 1032200  0 48 4.8 1032200 100 48 0.0 1032200  0
48 11.9 1010800 11.2 1031600 12.3 48 9.0 1010700 2.8 1011200 13.7
48 0.0 1032200 0.0 1021600 0.0 48 0.0 1032200 0.0 1021600 0.0
10 0.3 38 -5.2 1011200 63 1010700 -296
41 1.8 7 -0.1 1010800 90 1011300 -32
10 0.3 38 -3.5 1011200 67 1010700 -219
-999
