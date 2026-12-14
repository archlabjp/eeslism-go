_dc#
-ver ES4.6
-t   L2-VAV  modulating  airflow    ;
-dtf vav_modulating_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
HCLD 1
Heater 4 36 14 14 8
*
#
Heater_Ht H d Heater_T T f Heater_ttn h d Heater_Tn t f Heater_ttm h d Heater_Tm t f
Heater_Hsh H d Heater_Qsh Q f Heater_Hsc H d Heater_Qsc Q f
Heater_tsh h d Heater_qsh q f Heater_tsc h d Heater_qsc q f
Heater_Hx H d Heater_x X f Heater_txn h d Heater_xn x f Heater_txm h d Heater_xm c f
Heater_Hlh H d Heater_Qlh Q f Heater_Hlc H d Heater_Qlc Q f
Heater_tlh h d Heater_qlh q f Heater_tlc h d Heater_qlc q f
Heater_Hth H d Heater_Qth Q f Heater_Htc H d Heater_Qtc Q f
Heater_tth h d Heater_qth q f Heater_ttc h d Heater_qtc q f

01 08
24 20.1 600 18.3 1500 22.0 24 167.0 0 0.0 600 8376 -1  0 24 0.0038 700 0.0029 2100 0.0051 1 0.0 1 -0.0 1400  0 1200 -0 24 167.0 0 0.0 600 8376 -1  0
01 09
24 20.8 100 19.2 1900 22.0 24 141.0 0 0.0 100 7944 -1  0 24 0.0054 2200 0.0043 1200 0.0064 3 0.0 1 -0.0 1100  0 1400 -0 24 141.0 0 0.0 100 7944 -1  0
01 10
24 21.2 100 19.3 1300 22.5 24 127.3 0 0.0 100 7888 -1  0 24 0.0040 1200 0.0030 2200 0.0052 0 0.0 2 -0.0 -1  0 900 -0 24 127.3 0 0.0 100 7888 -1  0
-999
