_dc#
-ver ES4.6
-t   L2-HCLD  latent  load    ;
-dtf hcld_latent_test.txt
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
24 26.5 500 24.8 1500 28.4 0 0.0 24 -61.2 -1  0 1500 -3121 24 0.0162 2400 0.0154 1800 0.0169 0 0.0 24 -80.6 -1  0 1800 -3859 0 0.0 24 -141.8 -1  0 1500 -6734
08 02
24 27.0 500 24.9 1400 29.2 0 0.0 24 -65.4 -1  0 1400 -3368 24 0.0154 1400 0.0144 1100 0.0163 0 0.0 24 -66.7 -1  0 1100 -3455 0 0.0 24 -132.1 -1  0 1100 -6559
08 03
24 27.2 600 25.6 1400 29.6 0 0.0 24 -66.8 -1  0 1400 -3503 24 0.0152 1300 0.0147 1100 0.0165 0 0.0 24 -62.8 -1  0 1100 -3550 0 0.0 24 -129.6 -1  0 1100 -6711
-999
