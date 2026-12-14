_mc#
-ver ES4.6
-t   L2-HCLDW  boiler  water  loop    ;
-dtf hcldw_boiler_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
HCLD 1
Coil 4 36 14 14 8
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

Coil_Ht H d Coil_T T f Coil_ttn h d Coil_Tn t f Coil_ttm h d Coil_Tm t f
Coil_Hsh H d Coil_Qsh Q f Coil_Hsc H d Coil_Qsc Q f
Coil_tsh h d Coil_qsh q f Coil_tsc h d Coil_qsc q f
Coil_Hx H d Coil_x X f Coil_txn h d Coil_xn x f Coil_txm h d Coil_xm c f
Coil_Hlh H d Coil_Qlh Q f Coil_Hlc H d Coil_Qlc Q f
Coil_tlh h d Coil_qlh q f Coil_tlc h d Coil_qlc q f
Coil_Hth H d Coil_Qth Q f Coil_Htc H d Coil_Qtc Q f
Coil_tth h d Coil_qth q f Coil_ttc h d Coil_qtc q f

01 10
72 35.7 1080800 30.9 1102300 40.5 72 560.4 0 0.0 1080800 11831 -1  0 72 560.4 1080800 11831 72 -71.9 -1  0
72 20.5 1102400 18.0 1102200 22.0 72 560.4 0 0.0 1080800 11831 -1  0 72 0.0044 1080700 0.0029 1091200 0.0064 72 0.0 0 0.0 1102400  0 -1  0 72 560.4 0 0.0 1080800 11831 -1  0
-999
