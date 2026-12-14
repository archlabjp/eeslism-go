_mc#
-ver ES4.6
-t   L2-VWV  modulating  (HCC,  cooling)    ;
-dtf vwv_hcc_modulating_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Chiller 1 22
HCC 1
Coil 4 42 14 14 14
*
#
Chiller_Ht H d Chiller_T T f Chiller_ttn h d Chiller_Tn t f Chiller_ttm h d Chiller_Tm t f
Chiller_Hh H d Chiller_Qh Q f Chiller_Hc H d Chiller_Qc Q f
Chiller_th h d Chiller_qh q f Chiller_tc h d Chiller_qc q f
Chiller_He H d Chiller_E E f Chiller_te h d Chiller_Em e f
Chiller_Hp H d Chiller_P E f Chiller_tp h d Chiller_Pm e f

Coil_Ht H d Coil_T T f Coil_ttn h d Coil_Tn t f Coil_ttm h d Coil_Tm t f
Coil_Hsh H d Coil_Qsh Q f Coil_Hsc H d Coil_Qsc Q f
Coil_tsh h d Coil_qsh q f Coil_tsc h d Coil_qsc q f
Coil_Hx H d Coil_x X f Coil_txn h d Coil_xn x f Coil_txm h d Coil_xm c f
Coil_Hlh H d Coil_Qlh Q f Coil_Hlc H d Coil_Qlc Q f
Coil_tlh h d Coil_qlh q f Coil_tlc h d Coil_qlc q f
Coil_Htw H d Coil_Tw T f Coil_ttwn h d Coil_Twn t f Coil_ttwm h d Coil_Twm t f
Coil_Hth H d Coil_Qth Q f Coil_Htc H d Coil_Qtc Q f
Coil_tth h d Coil_qth q f Coil_ttc h d Coil_qtc q f

08 03
72 22.3 8031400 14.9 8022200 26.0 0 0.0 72 -148.8 -1  0 8031400 -4374 72 -148.8 -1  0 72 -71.9 -1  0
72 25.8 8010600 25.2 8022000 26.0 0 0.0 72 -148.8 -1  0 8031400 -4374 72 0.0180 8031500 0.0169 8012000 0.0196 0 0.0 72 -0.0 -1  0 8011900 -0 72 7.0 8032400 7.0 8032400 7.0 72 148.8 0 0.0 8031400 4374 -1  0
-999
