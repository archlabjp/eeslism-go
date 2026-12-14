_dc#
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

01 08
24 34.1 800 30.9 2300 37.5 24 218.9 0 0.0 800 11831 -1  0 24 218.9 800 11831 24 -24.0 -1  0
24 20.5 2400 18.0 2200 22.0 24 218.9 0 0.0 800 11831 -1  0 24 0.0038 700 0.0029 2100 0.0051 24 0.0 0 0.0 2400  0 -1  0 24 218.9 0 0.0 800 11831 -1  0
01 09
24 36.1 800 33.3 2300 39.0 24 179.3 0 0.0 800 9804 -1  0 24 179.3 800 9804 24 -24.0 -1  0
24 20.5 2400 18.0 2200 22.0 24 179.3 0 0.0 800 9804 -1  0 24 0.0054 2200 0.0043 1200 0.0064 24 0.0 0 0.0 2400  0 -1  0 24 179.3 0 0.0 800 9804 -1  0
01 10
24 36.9 800 33.3 2300 40.5 24 162.1 0 0.0 800 9791 -1  0 24 162.1 800 9791 24 -24.0 -1  0
24 20.5 2400 18.0 2200 22.0 24 162.1 0 0.0 800 9791 -1  0 24 0.0040 1200 0.0030 2200 0.0052 24 0.0 0 0.0 2400  0 -1  0 24 162.1 0 0.0 800 9791 -1  0
-999
