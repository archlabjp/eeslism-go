_dc#
-ver ES4.6
-t   ideal  hvac    ;
-dtf heat.txt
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

01 08
24 18.6 600 14.1 2200 20.0 16 6.0 0 0.0 700 947 -1  0 24 0.0036 700 0.0029 2400 0.0049 0 0.0 0 0.0 -1  0 -1  0 16 6.0 0 0.0 700 947 -1  0
01 09
21 18.2 600 13.7 2200 20.0 14 3.4 0 0.0 700 1025 -1  0 21 0.0053 2400 0.0047 1300 0.0060 0 0.0 0 0.0 -1  0 -1  0 14 3.4 0 0.0 700 1025 -1  0
01 10
10 18.2 500 16.0 2300 20.6 4 0.9 0 0.0 700 646 -1  0 10 0.0042 900 0.0036 100 0.0046 0 0.0 0 0.0 -1  0 -1  0 4 0.9 0 0.0 700 646 -1  0
-999
