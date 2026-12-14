_mc#
-ver ES4.6
-t   L2-room  humidity  load  Tdp    ;
-dtf room_humidity_tdp_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
HCLD 1
AC 4 36 14 14 8
*
#
AC_Ht H d AC_T T f AC_ttn h d AC_Tn t f AC_ttm h d AC_Tm t f
AC_Hsh H d AC_Qsh Q f AC_Hsc H d AC_Qsc Q f
AC_tsh h d AC_qsh q f AC_tsc h d AC_qsc q f
AC_Hx H d AC_x X f AC_txn h d AC_xn x f AC_txm h d AC_xm c f
AC_Hlh H d AC_Qlh Q f AC_Hlc H d AC_Qlc Q f
AC_tlh h d AC_qlh q f AC_tlc h d AC_qlc q f
AC_Hth H d AC_Qth Q f AC_Htc H d AC_Qtc Q f
AC_tth h d AC_qth q f AC_ttc h d AC_qtc q f

08 03
36 26.0 8032000 26.0 8032000 26.0 0 0.0 36 -59.2 -1  0 8030900 -2064 36 0.0100 8032000 0.0100 8032000 0.0100 0 0.0 36 -527.5 -1  0 8012000 -18528 0 0.0 36 -586.6 -1  0 8012000 -19612
-999
