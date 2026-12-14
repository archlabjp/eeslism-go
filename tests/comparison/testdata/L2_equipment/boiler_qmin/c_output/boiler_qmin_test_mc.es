_mc#
-ver ES4.6
-t   L2-BOI  Qmin  blwQmin=OFF    ;
-dtf boiler_qmin_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
HCC 1
HeatingCoil 4 42 14 14 14
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

HeatingCoil_Ht H d HeatingCoil_T T f HeatingCoil_ttn h d HeatingCoil_Tn t f HeatingCoil_ttm h d HeatingCoil_Tm t f
HeatingCoil_Hsh H d HeatingCoil_Qsh Q f HeatingCoil_Hsc H d HeatingCoil_Qsc Q f
HeatingCoil_tsh h d HeatingCoil_qsh q f HeatingCoil_tsc h d HeatingCoil_qsc q f
HeatingCoil_Hx H d HeatingCoil_x X f HeatingCoil_txn h d HeatingCoil_xn x f HeatingCoil_txm h d HeatingCoil_xm c f
HeatingCoil_Hlh H d HeatingCoil_Qlh Q f HeatingCoil_Hlc H d HeatingCoil_Qlc Q f
HeatingCoil_tlh h d HeatingCoil_qlh q f HeatingCoil_tlc h d HeatingCoil_qlc q f
HeatingCoil_Htw H d HeatingCoil_Tw T f HeatingCoil_ttwn h d HeatingCoil_Twn t f HeatingCoil_ttwm h d HeatingCoil_Twm t f
HeatingCoil_Hth H d HeatingCoil_Qth Q f HeatingCoil_Htc H d HeatingCoil_Qtc Q f
HeatingCoil_tth h d HeatingCoil_qth q f HeatingCoil_ttc h d HeatingCoil_qtc q f

01 03
36 28.6 1010700 20.9 1031300 36.8 36 145.4 0 0.0 1021800 5000 -1  0 36 171.1 1021800 5882 36 2.9 1031800 80
72 7.6 1010600 2.5 1011200 13.7 36 145.4 7 -0.0 1031800 5000 1030100 -0 72 0.0037 1032300 0.0028 1021600 0.0048 37 0.0 0 0.0 1021900  0 -1  0 72 21.9 1010600 2.5 1031300 48.7 0 0.0 36 -145.4 -1  0 1021800 -5000
-999
