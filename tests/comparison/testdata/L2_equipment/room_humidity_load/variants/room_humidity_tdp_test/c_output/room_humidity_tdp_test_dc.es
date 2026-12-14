_dc#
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

08 01
12 26.0 2000 26.0 2000 26.0 0 0.0 12 -18.5 -1  0 1300 -1772 12 0.0100 2000 0.0100 2000 0.0100 0 0.0 12 -188.7 -1  0 2000 -18528 0 0.0 12 -207.2 -1  0 2000 -19612
08 02
12 26.0 2000 26.0 2000 26.0 0 0.0 12 -20.2 -1  0 1400 -1913 12 0.0100 2000 0.0100 2000 0.0100 0 0.0 12 -171.5 -1  0 2000 -16643 0 0.0 12 -191.7 -1  0 2000 -17929
08 03
12 26.0 2000 26.0 2000 26.0 0 0.0 12 -20.5 -1  0 900 -2064 12 0.0100 2000 0.0100 2000 0.0100 0 0.0 12 -167.3 -1  0 2000 -16493 0 0.0 12 -187.8 -1  0 2000 -17728
-999
