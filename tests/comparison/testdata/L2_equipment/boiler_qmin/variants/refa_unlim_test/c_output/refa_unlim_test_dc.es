_dc#
-ver ES4.6
-t   L2-REFA  unlimited  capacity  -U  p=    ;
-dtf refa_unlim_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
REFA 1
 HeatPump 1 22
HCC 1
HeatingCoil 4 42 14 14 14
*
#
HeatPump_Ht H d HeatPump_T T f HeatPump_ttn h d HeatPump_Tn t f HeatPump_ttm h d HeatPump_Tm t f
HeatPump_Hh H d HeatPump_Qh Q f HeatPump_Hc H d HeatPump_Qc Q f
HeatPump_th h d HeatPump_qh q f HeatPump_tc h d HeatPump_qc q f
HeatPump_He H d HeatPump_E E f HeatPump_te h d HeatPump_Em e f
HeatPump_Hp H d HeatPump_P E f HeatPump_tp h d HeatPump_Pm e f

HeatingCoil_Ht H d HeatingCoil_T T f HeatingCoil_ttn h d HeatingCoil_Tn t f HeatingCoil_ttm h d HeatingCoil_Tm t f
HeatingCoil_Hsh H d HeatingCoil_Qsh Q f HeatingCoil_Hsc H d HeatingCoil_Qsc Q f
HeatingCoil_tsh h d HeatingCoil_qsh q f HeatingCoil_tsc h d HeatingCoil_qsc q f
HeatingCoil_Hx H d HeatingCoil_x X f HeatingCoil_txn h d HeatingCoil_xn x f HeatingCoil_txm h d HeatingCoil_xm c f
HeatingCoil_Hlh H d HeatingCoil_Qlh Q f HeatingCoil_Hlc H d HeatingCoil_Qlc Q f
HeatingCoil_tlh h d HeatingCoil_qlh q f HeatingCoil_tlc h d HeatingCoil_qlc q f
HeatingCoil_Htw H d HeatingCoil_Tw T f HeatingCoil_ttwn h d HeatingCoil_Twn t f HeatingCoil_ttwm h d HeatingCoil_Twm t f
HeatingCoil_Hth H d HeatingCoil_Qth Q f HeatingCoil_Htc H d HeatingCoil_Qtc Q f
HeatingCoil_tth h d HeatingCoil_qth q f HeatingCoil_ttc h d HeatingCoil_qtc q f

01 01
24 20.3 600 8.8 1400 37.6 24 64.9 0 0.0 1800 5938 -1  0 24 0.0 2400  0 24 2.4 2400 100
24 7.5 600 2.5 1200 13.7 24 64.9 0 0.0 1800 5938 -1  0 24 0.0036 1300 0.0030 1700 0.0042 14 0.0 0 0.0 2100  0 -1  0 24 26.8 600 12.0 1800 50.0 0 0.0 24 -64.9 -1  0 1800 -5938
01 02
24 20.2 300 9.4 1300 37.5 24 65.9 0 0.0 1800 6008 -1  0 24 0.0 2400  0 24 2.4 2400 100
24 7.2 300 4.3 1300 12.7 24 65.9 0 0.0 1800 6008 -1  0 24 0.0040 100 0.0034 1600 0.0048 10 0.0 0 0.0 1900  0 -1  0 24 26.8 600 12.0 1800 50.0 0 0.0 24 -65.9 -1  0 1800 -6008
01 03
24 20.4 500 9.2 1300 37.6 24 63.3 0 0.0 1800 5698 -1  0 24 0.0 2400  0 24 2.4 2400 100
24 8.0 500 3.8 1300 13.2 24 63.3 0 0.0 1800 5698 -1  0 24 0.0035 2300 0.0028 100 0.0042 13 0.0 0 0.0 2300  0 -1  0 24 26.8 600 12.0 1800 50.0 0 0.0 24 -63.3 -1  0 1800 -5698
-999
