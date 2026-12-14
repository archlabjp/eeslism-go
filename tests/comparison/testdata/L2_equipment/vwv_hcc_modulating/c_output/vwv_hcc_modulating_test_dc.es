_dc#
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

08 01
24 22.5 1600 16.7 1900 26.0 0 0.0 24 -48.6 -1  0 1600 -4193 24 -48.6 -1  0 24 -24.0 -1  0
24 25.7 600 25.2 1500 26.0 0 0.0 24 -48.6 -1  0 1600 -4193 24 0.0190 2400 0.0184 2000 0.0196 0 0.0 24 -0.0 -1  0 1900 -0 24 7.0 2400 7.0 2400 7.0 24 48.6 0 0.0 1600 4193 -1  0
08 02
24 22.3 1400 16.0 2200 26.0 0 0.0 24 -49.6 -1  0 1400 -4265 24 -49.6 -1  0 24 -24.0 -1  0
24 25.8 600 25.3 2000 26.0 0 0.0 24 -49.6 -1  0 1400 -4265 24 0.0177 1500 0.0170 1100 0.0183 0 0.0 24 -0.0 -1  0 2400 -0 24 7.0 2400 7.0 2400 7.0 24 49.6 0 0.0 1400 4265 -1  0
08 03
24 22.1 1400 14.9 2200 26.0 0 0.0 24 -50.6 -1  0 1400 -4374 24 -50.6 -1  0 24 -24.0 -1  0
24 25.9 600 25.6 1900 26.0 0 0.0 24 -50.6 -1  0 1400 -4374 24 0.0173 1500 0.0169 1200 0.0181 0 0.0 24 -0.0 -1  0 2400 -0 24 7.0 2400 7.0 2400 7.0 24 50.6 0 0.0 1400 4374 -1  0
-999
