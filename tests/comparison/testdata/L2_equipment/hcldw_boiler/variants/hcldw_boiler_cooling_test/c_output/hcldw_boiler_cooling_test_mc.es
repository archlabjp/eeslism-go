_mc#
-ver ES4.6
-t   L2-HCLDW  chilled  water  loop  (BOI  Qo<0)    ;
-dtf hcldw_boiler_cooling_test.txt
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

08 03
72 17.3 8020200 10.1 8031400 24.7 0 0.0 72 -619.4 -1  0 8031400 -14844 72 -619.4 -1  0 72 -71.9 -1  0
72 25.4 8032200 25.0 8032400 26.0 0 0.0 72 -277.2 -1  0 8031400 -7022 72 0.0142 8021400 0.0103 8010500 0.0175 0 0.0 72 -342.2 -1  0 8031100 -7872 0 0.0 72 -619.4 -1  0 8031400 -14844
-999
