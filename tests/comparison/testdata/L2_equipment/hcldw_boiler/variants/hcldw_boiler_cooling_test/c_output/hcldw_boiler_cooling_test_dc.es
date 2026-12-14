_dc#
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

08 01
24 16.7 400 10.6 1500 22.9 0 0.0 24 -194.7 -1  0 1500 -13307 24 -194.7 -1  0 24 -24.0 -1  0
24 25.4 2200 25.0 2400 26.0 0 0.0 24 -81.9 -1  0 1400 -5717 24 0.0151 1400 0.0126 500 0.0175 0 0.0 24 -112.8 -1  0 1500 -7633 0 0.0 24 -194.7 -1  0 1500 -13307
08 02
24 17.6 200 10.1 1300 23.7 0 0.0 24 -212.8 -1  0 1300 -14006 24 -212.8 -1  0 24 -24.0 -1  0
24 25.4 2200 25.0 2400 26.0 0 0.0 24 -96.9 -1  0 1400 -6667 24 0.0138 1400 0.0103 600 0.0170 0 0.0 24 -115.9 -1  0 1100 -7789 0 0.0 24 -212.8 -1  0 1300 -14006
08 03
24 17.5 300 11.6 1400 24.7 0 0.0 24 -211.9 -1  0 1400 -14844 24 -211.9 -1  0 24 -24.0 -1  0
24 25.4 2200 25.0 2400 26.0 0 0.0 24 -98.4 -1  0 1400 -7022 24 0.0135 1400 0.0103 500 0.0160 0 0.0 24 -113.6 -1  0 1100 -7872 0 0.0 24 -211.9 -1  0 1400 -14844
-999
