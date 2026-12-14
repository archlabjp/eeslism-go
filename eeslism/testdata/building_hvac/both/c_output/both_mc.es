_mc#
-ver ES4.6
-t   ideal  hvac    ;
-dtf both.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
HCLD 1
LivingAC 4 36 14 14 8
*
#
LivingAC_Ht H d LivingAC_T T f LivingAC_ttn h d LivingAC_Tn t f LivingAC_ttm h d LivingAC_Tm t f
LivingAC_Hsh H d LivingAC_Qsh Q f LivingAC_Hsc H d LivingAC_Qsc Q f
LivingAC_tsh h d LivingAC_qsh q f LivingAC_tsc h d LivingAC_qsc q f
LivingAC_Hx H d LivingAC_x X f LivingAC_txn h d LivingAC_xn x f LivingAC_txm h d LivingAC_xm c f
LivingAC_Hlh H d LivingAC_Qlh Q f LivingAC_Hlc H d LivingAC_Qlc Q f
LivingAC_tlh h d LivingAC_qlh q f LivingAC_tlc h d LivingAC_qlc q f
LivingAC_Hth H d LivingAC_Qth Q f LivingAC_Htc H d LivingAC_Qtc Q f
LivingAC_tth h d LivingAC_qth q f LivingAC_ttc h d LivingAC_qtc q f

01 10
58 18.9 1090600 13.7 1101600 26.0 32 10.4 4 -0.7 1090700 1025 1101400 -255 58 0.0043 1080700 0.0029 1091300 0.0060 0 0.0 0 0.0 -1  0 -1  0 32 10.4 4 -0.7 1090700 1025 1101400 -255
-999
