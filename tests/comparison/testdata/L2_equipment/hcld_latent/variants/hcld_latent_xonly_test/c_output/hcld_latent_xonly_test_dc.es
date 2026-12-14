_dc#
-ver ES4.6
-t   L2-HCLD  xout  only    ;
-dtf hcld_latent_xonly_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
HCLD 1
Cooler 4 36 14 14 8
*
#
Cooler_Ht H d Cooler_T T f Cooler_ttn h d Cooler_Tn t f Cooler_ttm h d Cooler_Tm t f
Cooler_Hsh H d Cooler_Qsh Q f Cooler_Hsc H d Cooler_Qsc Q f
Cooler_tsh h d Cooler_qsh q f Cooler_tsc h d Cooler_qsc q f
Cooler_Hx H d Cooler_x X f Cooler_txn h d Cooler_xn x f Cooler_txm h d Cooler_xm c f
Cooler_Hlh H d Cooler_Qlh Q f Cooler_Hlc H d Cooler_Qlc Q f
Cooler_tlh h d Cooler_qlh q f Cooler_tlc h d Cooler_qlc q f
Cooler_Hth H d Cooler_Qth Q f Cooler_Htc H d Cooler_Qtc Q f
Cooler_tth h d Cooler_qth q f Cooler_ttc h d Cooler_qtc q f

08 01
24 31.0 500 28.6 1500 33.5 1 0.0 3 -0.0 500  0 2000 -0 24 0.0158 2400 0.0149 1800 0.0164 0 0.0 24 -94.6 -1  0 1800 -4443 0 0.0 24 -94.6 -1  0 1800 -4443
08 02
24 31.8 500 28.9 1400 34.6 4 0.0 3 -0.0 1300  0 2100 -0 24 0.0150 1400 0.0140 1100 0.0159 0 0.0 24 -80.7 -1  0 1100 -4038 0 0.0 24 -80.7 -1  0 1100 -4038
08 03
24 32.1 600 29.9 1400 35.3 1 0.0 2 -0.0 900  0 400 -0 24 0.0148 1300 0.0142 1100 0.0160 0 0.0 24 -76.8 -1  0 1100 -4133 0 0.0 24 -76.8 -1  0 1100 -4133
-999
