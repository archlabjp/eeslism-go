_dc#
-ver ES4.6
-t   L2-04v  Two  THEX  sharing  one  total  heat  exchanger  catalog    ;
-dtf thex_shared_cat_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  4
 SupplyFanA 1 12
 ExhaustFanA 1 12
 SupplyFanB 1 12
 ExhaustFanB 1 12
THEX 2
 HexA 1 48
 HexB 1 48
*
#
SupplyFanA_Hq H d SupplyFanA_Q Q f SupplyFanA_tq h d SupplyFanA_Qm q f
SupplyFanA_He H d SupplyFanA_E E f SupplyFanA_te h d SupplyFanA_Em e f
SupplyFanA_Hg H d SupplyFanA_G M f SupplyFanA_tg h d SupplyFanA_Gm m f

ExhaustFanA_Hq H d ExhaustFanA_Q Q f ExhaustFanA_tq h d ExhaustFanA_Qm q f
ExhaustFanA_He H d ExhaustFanA_E E f ExhaustFanA_te h d ExhaustFanA_Em e f
ExhaustFanA_Hg H d ExhaustFanA_G M f ExhaustFanA_tg h d ExhaustFanA_Gm m f

SupplyFanB_Hq H d SupplyFanB_Q Q f SupplyFanB_tq h d SupplyFanB_Qm q f
SupplyFanB_He H d SupplyFanB_E E f SupplyFanB_te h d SupplyFanB_Em e f
SupplyFanB_Hg H d SupplyFanB_G M f SupplyFanB_tg h d SupplyFanB_Gm m f

ExhaustFanB_Hq H d ExhaustFanB_Q Q f ExhaustFanB_tq h d ExhaustFanB_Qm q f
ExhaustFanB_He H d ExhaustFanB_E E f ExhaustFanB_te h d ExhaustFanB_Em e f
ExhaustFanB_Hg H d ExhaustFanB_G M f ExhaustFanB_tg h d ExhaustFanB_Gm m f

HexA_Hte H d HexA_Te T f HexA_ttne h d HexA_Ten t f HexA_ttme h d HexA_Tem t f
HexA_Hto H d HexA_To T f HexA_ttno h d HexA_Ton t f HexA_ttmo h d HexA_Tom t f
HexA_Hxe H d HexA_xe T f HexA_txne h d HexA_xen t f HexA_txme h d HexA_xem t f
HexA_Hxo H d HexA_xo T f HexA_txno h d HexA_xon t f HexA_txmo h d HexA_xom t f
HexA_Hhs H d HexA_Qsh Q f HexA_Hcs H d HexA_Qsc Q f
HexA_ths h d HexA_qsh q f HexA_tcs h d HexA_qsc q f

HexA_Hhl H d HexA_Qlh Q f HexA_Hcl H d HexA_Qlc Q f
HexA_thl h d HexA_qlh q f HexA_tcl h d HexA_qlc q f

HexA_Hht H d HexA_Qth Q f HexA_Hct H d HexA_Qtc Q f
HexA_tht h d HexA_qth q f HexA_tct h d HexA_qtc q f

HexB_Hte H d HexB_Te T f HexB_ttne h d HexB_Ten t f HexB_ttme h d HexB_Tem t f
HexB_Hto H d HexB_To T f HexB_ttno h d HexB_Ton t f HexB_ttmo h d HexB_Tom t f
HexB_Hxe H d HexB_xe T f HexB_txne h d HexB_xen t f HexB_txme h d HexB_xem t f
HexB_Hxo H d HexB_xo T f HexB_txno h d HexB_xon t f HexB_txmo h d HexB_xom t f
HexB_Hhs H d HexB_Qsh Q f HexB_Hcs H d HexB_Qsc Q f
HexB_ths h d HexB_qsh q f HexB_tcs h d HexB_qsc q f

HexB_Hhl H d HexB_Qlh Q f HexB_Hcl H d HexB_Qlc Q f
HexB_thl h d HexB_qlh q f HexB_tcl h d HexB_qlc q f

HexB_Hht H d HexB_Qth Q f HexB_Hct H d HexB_Qtc Q f
HexB_tht h d HexB_qth q f HexB_tct h d HexB_qtc q f

01 01
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 11.3 800 10.7 1600 11.8 24 7.5 600 2.5 1200 13.7
24 0.0 700 0.0 1700 0.0 24 0.0 1300 0.0 1700 0.0
5 0.2 19 -3.4 1200 78 600 -291
22 1.2 2 -0.1 800 96 1300 -36
6 0.2 18 -2.3 1200 78 600 -205
24 11.3 800 10.7 1600 11.8 24 7.5 600 2.5 1200 13.7
24 0.0 700 0.0 1700 0.0 24 0.0 1300 0.0 1700 0.0
5 0.2 19 -3.4 1200 78 600 -291
22 1.2 2 -0.1 800 96 1300 -36
6 0.2 18 -2.3 1200 78 600 -205
01 02
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 11.3 800 11.0 1500 11.7 24 7.2 300 4.3 1300 12.7
24 0.0 200 0.0 1600 0.0 24 0.0 100 0.0 1600 0.0
4 0.1 20 -3.5 1300 41 200 -246
24 1.4 0 0.0 400 101 -1  0
4 0.1 20 -2.2 1300 62 100 -161
24 11.3 800 11.0 1500 11.7 24 7.2 300 4.3 1300 12.7
24 0.0 200 0.0 1600 0.0 24 0.0 100 0.0 1600 0.0
4 0.1 20 -3.5 1300 41 200 -246
24 1.4 0 0.0 400 101 -1  0
4 0.1 20 -2.2 1300 62 100 -161
01 03
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
24 11.5 700 11.0 1600 11.9 24 8.0 500 3.8 1300 13.2
24 0.0 2300 0.0 100 0.0 24 0.0 2300 0.0 100 0.0
4 0.1 20 -3.1 1300 52 500 -253
18 0.9 6 -0.1 2400 80 1500 -25
4 0.1 20 -2.2 1300 43 100 -176
24 11.5 700 11.0 1600 11.9 24 8.0 500 3.8 1300 13.2
24 0.0 2300 0.0 100 0.0 24 0.0 2300 0.0 100 0.0
4 0.1 20 -3.1 1300 52 500 -253
18 0.9 6 -0.1 2400 80 1500 -25
4 0.1 20 -2.2 1300 43 100 -176
-999
