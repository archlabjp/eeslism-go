_dc#
-ver ES4.6
-t   L2-09  DESICCANT  Batch-type  Desiccant  Test    ;
-dtf desiccant_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  1
 SupplyFan 1 12
DESICCANT 1
 Desiccant 1 68
*
#
SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

Desiccant_Ht H d Desiccant_Ti T f Desiccant_ttn h d Desiccant_Tin t f Desiccant_ttm h d Desiccant_Tim t f
Desiccant_Ht H d Desiccant_To T f Desiccant_ttn h d Desiccant_Ton t f Desiccant_ttm h d Desiccant_Tom t f
Desiccant_Ht H d Desiccant_Ts T f Desiccant_ttn h d Desiccant_Tsn t f Desiccant_ttm h d Desiccant_Tsm t f
Desiccant_Ht H d Desiccant_xi T f Desiccant_ttn h d Desiccant_xin t f Desiccant_ttm h d Desiccant_xim t f
Desiccant_Ht H d Desiccant_xo T f Desiccant_ttn h d Desiccant_xon t f Desiccant_ttm h d Desiccant_xom t f
Desiccant_Ht H d Desiccant_xs T f Desiccant_ttn h d Desiccant_xsn t f Desiccant_ttm h d Desiccant_xsm t f
Desiccant_Hsh H d Desiccant_Qsh Q f Desiccant_Hsc H d Desiccant_Qsc Q f
Desiccant_tsh h d Desiccant_qsh q f Desiccant_tsc h d Desiccant_qsc q f
Desiccant_Hlh H d Desiccant_Qlh Q f Desiccant_Hlc H d Desiccant_Qlc Q f
Desiccant_tlh h d Desiccant_qlh q f Desiccant_tlc h d Desiccant_qlc q f
Desiccant_Hth H d Desiccant_Qth Q f Desiccant_Htc H d Desiccant_Qtc Q f
Desiccant_tth h d Desiccant_qth q f Desiccant_ttc h d Desiccant_qtc q f
Desiccant_Hlsh H d Desiccant_Qlsh Q f Desiccant_Hlsc H d Desiccant_Qlsc Q f
Desiccant_tlsh h d Desiccant_qlsh q f Desiccant_tlsc h d Desiccant_qlsc q f
07 20
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
10 30.8 1800 29.2 1300 32.7 10 25.6 900 25.4 1500 25.9 10 25.6 900 25.4 1500 25.9 10 0.0188 1700 0.0172 1500 0.0195 10 0.0207 900 0.0204 1500 0.0211 10 0.0207 900 0.0204 1500 0.0211 0 0.0 10 -2.6 -1  0 1300 -350 10 2.4 0 0.0 1700 429 -1  0 3 0.4 7 -0.6 1700 246 1300 -176 0 0.0 10 -0.0 -1  0 1300 -3 07 21
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
10 32.3 1800 30.8 1400 34.0 10 25.1 1800 24.4 1100 25.5 10 25.1 1800 24.4 1100 25.5 10 0.0162 1700 0.0141 1000 0.0196 10 0.0200 1800 0.0189 1100 0.0206 10 0.0200 1800 0.0189 1100 0.0206 0 0.0 10 -3.6 -1  0 1400 -445 10 4.7 0 0.0 1400 650 -1  0 8 1.3 2 -0.3 1700 252 1000 -188 4 0.0 6 -0.0 1800  2 1100 -2 07 22
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
10 31.2 1800 29.4 1200 32.2 10 23.8 1600 23.7 900 24.2 10 23.8 1600 23.7 900 24.2 10 0.0146 1100 0.0139 1800 0.0158 10 0.0181 1600 0.0179 900 0.0186 10 0.0181 1600 0.0179 900 0.0186 0 0.0 10 -3.7 -1  0 1200 -421 10 4.4 0 0.0 900 552 -1  0 7 0.7 3 -0.1 900 239 1700 -38 10 0.0 0 0.0 1800  4 -1  0 -999
