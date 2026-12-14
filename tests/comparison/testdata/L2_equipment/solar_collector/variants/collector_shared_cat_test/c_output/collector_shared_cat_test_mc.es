_mc#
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

07 25
72 31.1 7230700 25.0 7211400 35.1 72 13.7 0 0.0 7241200 399 -1  0 90 31.1 7241200 881
72 35.0 7230700 25.7 7241200 42.8 72 9.6 0 0.0 7241200 282 -1  0 90 31.1 7241200 881
72 30.3 7230800 24.9 7211400 34.0 72 13.7 0 0.0 7241200 399 -1  0 72 0.0179 7221100 0.0139 7241600 0.0227 12 0.0 0 0.0 7251600  0 -1  0 72 35.7 7230700 25.8 7241200 44.1 0 0.0 72 -13.7 -1  0 7241200 -399
72 30.3 7230800 24.9 7211400 34.0 72 9.6 0 0.0 7241200 282 -1  0 72 0.0179 7221100 0.0139 7241600 0.0227 14 0.0 0 0.0 7251500  0 -1  0 72 36.6 7230700 25.9 7241200 46.1 0 0.0 72 -9.6 -1  0 7241200 -282
72 0.0 7251800  0 72 7.2 7251800 100 72 7.2 7251800 100
72 0.0 7251800  0 72 7.2 7251800 100 72 7.2 7251800 100
-999
