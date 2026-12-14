_dc#
-ver ES4.6
-t   L2-02v  Two  collectors  sharing  one  catalog    ;
-dtf collector_shared_cat_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 6
-cat
COL 2
 CollectorA 1 18
 CollectorB 1 18
HCC 2
HeatingCoilA 4 42 14 14 14
HeatingCoilB 4 42 14 14 14
PUMP  2
 SupplyFanA 1 12
 SupplyFanB 1 12
*
#
CollectorA_Ht H d CollectorA_T T f CollectorA_ttn h d CollectorA_Tn t f CollectorA_ttm h d CollectorA_Tm t f
CollectorA_Hh H d CollectorA_Qh Q f CollectorA_Hc H d CollectorA_Qc Q f
CollectorA_th h d CollectorA_qh q f CollectorA_tc h d CollectorA_qc q f
CollectorA_He H d CollectorA_S E f CollectorA_te h d CollectorA_Sm e f

CollectorB_Ht H d CollectorB_T T f CollectorB_ttn h d CollectorB_Tn t f CollectorB_ttm h d CollectorB_Tm t f
CollectorB_Hh H d CollectorB_Qh Q f CollectorB_Hc H d CollectorB_Qc Q f
CollectorB_th h d CollectorB_qh q f CollectorB_tc h d CollectorB_qc q f
CollectorB_He H d CollectorB_S E f CollectorB_te h d CollectorB_Sm e f

HeatingCoilA_Ht H d HeatingCoilA_T T f HeatingCoilA_ttn h d HeatingCoilA_Tn t f HeatingCoilA_ttm h d HeatingCoilA_Tm t f
HeatingCoilA_Hsh H d HeatingCoilA_Qsh Q f HeatingCoilA_Hsc H d HeatingCoilA_Qsc Q f
HeatingCoilA_tsh h d HeatingCoilA_qsh q f HeatingCoilA_tsc h d HeatingCoilA_qsc q f
HeatingCoilA_Hx H d HeatingCoilA_x X f HeatingCoilA_txn h d HeatingCoilA_xn x f HeatingCoilA_txm h d HeatingCoilA_xm c f
HeatingCoilA_Hlh H d HeatingCoilA_Qlh Q f HeatingCoilA_Hlc H d HeatingCoilA_Qlc Q f
HeatingCoilA_tlh h d HeatingCoilA_qlh q f HeatingCoilA_tlc h d HeatingCoilA_qlc q f
HeatingCoilA_Htw H d HeatingCoilA_Tw T f HeatingCoilA_ttwn h d HeatingCoilA_Twn t f HeatingCoilA_ttwm h d HeatingCoilA_Twm t f
HeatingCoilA_Hth H d HeatingCoilA_Qth Q f HeatingCoilA_Htc H d HeatingCoilA_Qtc Q f
HeatingCoilA_tth h d HeatingCoilA_qth q f HeatingCoilA_ttc h d HeatingCoilA_qtc q f

HeatingCoilB_Ht H d HeatingCoilB_T T f HeatingCoilB_ttn h d HeatingCoilB_Tn t f HeatingCoilB_ttm h d HeatingCoilB_Tm t f
HeatingCoilB_Hsh H d HeatingCoilB_Qsh Q f HeatingCoilB_Hsc H d HeatingCoilB_Qsc Q f
HeatingCoilB_tsh h d HeatingCoilB_qsh q f HeatingCoilB_tsc h d HeatingCoilB_qsc q f
HeatingCoilB_Hx H d HeatingCoilB_x X f HeatingCoilB_txn h d HeatingCoilB_xn x f HeatingCoilB_txm h d HeatingCoilB_xm c f
HeatingCoilB_Hlh H d HeatingCoilB_Qlh Q f HeatingCoilB_Hlc H d HeatingCoilB_Qlc Q f
HeatingCoilB_tlh h d HeatingCoilB_qlh q f HeatingCoilB_tlc h d HeatingCoilB_qlc q f
HeatingCoilB_Htw H d HeatingCoilB_Tw T f HeatingCoilB_ttwn h d HeatingCoilB_Twn t f HeatingCoilB_ttwm h d HeatingCoilB_Twm t f
HeatingCoilB_Hth H d HeatingCoilB_Qth Q f HeatingCoilB_Htc H d HeatingCoilB_Qtc Q f
HeatingCoilB_tth h d HeatingCoilB_qth q f HeatingCoilB_ttc h d HeatingCoilB_qtc q f

SupplyFanA_Hq H d SupplyFanA_Q Q f SupplyFanA_tq h d SupplyFanA_Qm q f
SupplyFanA_He H d SupplyFanA_E E f SupplyFanA_te h d SupplyFanA_Em e f
SupplyFanA_Hg H d SupplyFanA_G M f SupplyFanA_tg h d SupplyFanA_Gm m f

SupplyFanB_Hq H d SupplyFanB_Q Q f SupplyFanB_tq h d SupplyFanB_Qm q f
SupplyFanB_He H d SupplyFanB_E E f SupplyFanB_te h d SupplyFanB_Em e f
SupplyFanB_Hg H d SupplyFanB_G M f SupplyFanB_tg h d SupplyFanB_Gm m f

07 20
12 31.5 700 28.7 1300 34.2 12 2.4 0 0.0 1200 380 -1  0 15 5.4 1200 837
12 35.5 1800 29.7 1200 41.3 12 1.7 0 0.0 1200 268 -1  0 15 5.4 1200 837
12 30.5 700 28.2 1300 32.7 12 2.4 0 0.0 1200 380 -1  0 12 0.0189 1700 0.0172 700 0.0197 0 0.0 0 0.0 -1  0 -1  0 12 36.2 1800 29.7 1200 42.6 0 0.0 12 -2.4 -1  0 1200 -380
12 30.5 700 28.2 1300 32.7 12 1.7 0 0.0 1200 268 -1  0 12 0.0189 1700 0.0172 700 0.0197 2 0.0 0 0.0 1500  0 -1  0 12 37.2 1800 29.8 1200 44.5 0 0.0 12 -1.7 -1  0 1200 -268
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
07 21
12 32.6 700 28.8 1400 35.1 12 2.4 0 0.0 1100 366 -1  0 15 5.7 1200 840
12 36.7 700 30.6 1200 41.5 12 1.7 0 0.0 1100 259 -1  0 15 5.7 1200 840
12 31.7 700 28.4 1400 34.0 12 2.4 0 0.0 1100 366 -1  0 12 0.0164 1700 0.0141 1000 0.0196 2 0.0 0 0.0 1800  0 -1  0 12 37.4 700 30.9 1200 42.8 0 0.0 12 -2.4 -1  0 1100 -366
12 31.7 700 28.4 1400 34.0 12 1.7 0 0.0 1100 259 -1  0 12 0.0164 1700 0.0141 1000 0.0196 1 0.0 0 0.0 800  0 -1  0 12 38.4 700 31.4 1200 44.6 0 0.0 12 -1.7 -1  0 1100 -259
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
07 22
12 31.6 700 28.4 1200 33.8 12 2.3 0 0.0 1200 356 -1  0 15 5.6 1200 841
12 35.5 700 30.0 1200 41.1 12 1.6 0 0.0 1200 251 -1  0 15 5.6 1200 841
12 30.8 700 28.1 1200 32.2 12 2.3 0 0.0 1200 356 -1  0 12 0.0146 1100 0.0139 1800 0.0158 6 0.0 0 0.0 1700  0 -1  0 12 36.1 700 30.2 1200 42.3 0 0.0 12 -2.3 -1  0 1200 -356
12 30.8 700 28.1 1200 32.2 12 1.6 0 0.0 1200 251 -1  0 12 0.0146 1100 0.0139 1800 0.0158 2 0.0 0 0.0 1600  0 -1  0 12 37.1 700 30.6 1200 44.1 0 0.0 12 -1.6 -1  0 1200 -251
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
07 23
12 28.4 700 25.0 1500 30.9 12 2.0 0 0.0 1200 296 -1  0 15 4.2 1200 610
12 31.9 700 25.7 1300 36.4 12 1.4 0 0.0 1200 209 -1  0 15 4.2 1200 610
12 27.7 800 24.9 1500 29.9 12 2.0 0 0.0 1200 296 -1  0 12 0.0180 1600 0.0168 700 0.0195 0 0.0 0 0.0 -1  0 -1  0 12 32.4 700 25.8 1300 37.3 0 0.0 12 -2.0 -1  0 1200 -296
12 27.7 800 24.9 1500 29.9 12 1.4 0 0.0 1200 209 -1  0 12 0.0180 1600 0.0168 700 0.0195 4 0.0 0 0.0 1700  0 -1  0 12 33.3 700 25.9 1200 38.8 0 0.0 12 -1.4 -1  0 1200 -209
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
07 24
12 30.7 1700 27.5 1200 34.6 12 2.1 0 0.0 1200 399 -1  0 15 4.7 1200 881
12 34.4 1700 28.3 1200 42.8 12 1.5 0 0.0 1200 282 -1  0 15 4.7 1200 881
12 29.9 1700 27.3 1300 33.0 12 2.1 0 0.0 1200 399 -1  0 12 0.0202 1000 0.0178 1600 0.0227 1 0.0 0 0.0 1600  0 -1  0 12 35.0 1700 28.5 1200 44.1 0 0.0 12 -2.1 -1  0 1200 -399
12 29.9 1700 27.3 1300 33.0 12 1.5 0 0.0 1200 282 -1  0 12 0.0202 1000 0.0178 1600 0.0227 2 0.0 0 0.0 1800  0 -1  0 12 35.8 1700 28.7 1200 46.1 0 0.0 12 -1.5 -1  0 1200 -282
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
07 25
12 31.8 700 28.3 1200 34.1 12 2.5 0 0.0 1200 371 -1  0 15 5.5 1200 832
12 36.1 700 30.6 1200 41.7 12 1.8 0 0.0 1200 262 -1  0 15 5.5 1200 832
12 30.8 700 27.8 1500 32.6 12 2.5 0 0.0 1200 371 -1  0 12 0.0193 1400 0.0181 900 0.0203 3 0.0 0 0.0 1600  0 -1  0 12 36.8 700 31.0 1200 42.9 0 0.0 12 -2.5 -1  0 1200 -371
12 30.8 700 27.8 1500 32.6 12 1.8 0 0.0 1200 262 -1  0 12 0.0193 1400 0.0181 900 0.0203 3 0.0 0 0.0 1500  0 -1  0 12 37.8 700 31.6 1200 44.8 0 0.0 12 -1.8 -1  0 1200 -262
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
12 0.0 1800  0 12 1.2 1800 100 12 1.2 1800 100
-999
