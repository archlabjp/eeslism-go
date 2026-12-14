_mc#
-ver ES4.6
-t   L2-01v  Boiler  Qo  and  CONTL  condition  read  from  a  VCFILE  time  series    ;
-dtf vcfile_qo_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
BOI  2
 BoilerA 1 22
 BoilerB 1 22
HCC 2
HeatingCoilA 4 42 14 14 14
HeatingCoilB 4 42 14 14 14
PUMP  2
 SupplyFanA 1 12
 SupplyFanB 1 12
*
#
BoilerA_Ht H d BoilerA_T T f BoilerA_ttn h d BoilerA_Tn t f BoilerA_ttm h d BoilerA_Tm t f
BoilerA_Hh H d BoilerA_Qh Q f BoilerA_Hc H d BoilerA_Qc Q f
BoilerA_th h d BoilerA_qh q f BoilerA_tc h d BoilerA_qc q f
BoilerA_He H d BoilerA_E E f BoilerA_te h d BoilerA_Em e f
BoilerA_Hp H d BoilerA_P E f BoilerA_tp h d BoilerA_Pm e f

BoilerB_Ht H d BoilerB_T T f BoilerB_ttn h d BoilerB_Tn t f BoilerB_ttm h d BoilerB_Tm t f
BoilerB_Hh H d BoilerB_Qh Q f BoilerB_Hc H d BoilerB_Qc Q f
BoilerB_th h d BoilerB_qh q f BoilerB_tc h d BoilerB_qc q f
BoilerB_He H d BoilerB_E E f BoilerB_te h d BoilerB_Em e f
BoilerB_Hp H d BoilerB_P E f BoilerB_tp h d BoilerB_Pm e f

HeatingCoilA_Ht H d HeatingCoilA_T T f HeatingCoilA_ttn h d HeatingCoilA_Tn t f HeatingCoilA_ttm h d HeatingCoilA_Tm t f
HeatingCoilA_Hsh H d HeatingCoilA_Qsh Q f HeatingCoilA_Hsc H d HeatingCoilA_Qsc Q f
HeatingCoilA_tsh h d HeatingCoilA_qsh q f HeatingCoilA_tsc h d HeatingCoilA_qsc q f
HeatingCoilA_Hx H d HeatingCoilA_x X f HeatingCoilA_txn h d HeatingCoilA_xn x f HeatingCoilA_txm h d HeatingCoilA_xm c f
HeatingCoilA_Hlh H d HeatingCoilA_Qlh Q f HeatingCoilA_Hlc H d HeatingCoilA_Qlc Q f
HeatingCoilA_tlh h d HeatingCoilA_qlh q f HeatingCoilA_tlc h d HeatingCoilA_qlc q f
HeatingCoilA_Htw H d HeatingCoilA_Tw T f HeatingCoilA_ttwn h d HeatingCoilA_Twn t f HeatingCoilA_ttwm h d HeatingCoilA_Twm t f
HeatingCoilA_Hth H d HeatingCoilA_Qth Q f HeatingCoilA_Htc H d HeatingCoilA_Qtc Q f
HeatingCoilA_tth h d HeatingCoilA_qth q f HeatingCoilA_ttc h d HeatingCoilA_qtc q f

HeatingCoilB_Ht H d HeatingCoilB_T T f HeatingCoilB_ttn h d HeatingCoilB_Tn t f HeatingCoilB_ttm h d HeatingCoilB_Tm t f
HeatingCoilB_Hsh H d HeatingCoilB_Qsh Q f HeatingCoilB_Hsc H d HeatingCoilB_Qsc Q f
HeatingCoilB_tsh h d HeatingCoilB_qsh q f HeatingCoilB_tsc h d HeatingCoilB_qsc q f
HeatingCoilB_Hx H d HeatingCoilB_x X f HeatingCoilB_txn h d HeatingCoilB_xn x f HeatingCoilB_txm h d HeatingCoilB_xm c f
HeatingCoilB_Hlh H d HeatingCoilB_Qlh Q f HeatingCoilB_Hlc H d HeatingCoilB_Qlc Q f
HeatingCoilB_tlh h d HeatingCoilB_qlh q f HeatingCoilB_tlc h d HeatingCoilB_qlc q f
HeatingCoilB_Htw H d HeatingCoilB_Tw T f HeatingCoilB_ttwn h d HeatingCoilB_Twn t f HeatingCoilB_ttwm h d HeatingCoilB_Twm t f
HeatingCoilB_Hth H d HeatingCoilB_Qth Q f HeatingCoilB_Htc H d HeatingCoilB_Qtc Q f
HeatingCoilB_tth h d HeatingCoilB_qth q f HeatingCoilB_ttc h d HeatingCoilB_qtc q f

SupplyFanA_Hq H d SupplyFanA_Q Q f SupplyFanA_tq h d SupplyFanA_Qm q f
SupplyFanA_He H d SupplyFanA_E E f SupplyFanA_te h d SupplyFanA_Em e f
SupplyFanA_Hg H d SupplyFanA_G M f SupplyFanA_tg h d SupplyFanA_Gm m f

SupplyFanB_Hq H d SupplyFanB_Q Q f SupplyFanB_tq h d SupplyFanB_Qm q f
SupplyFanB_He H d SupplyFanB_E E f SupplyFanB_te h d SupplyFanB_Em e f
SupplyFanB_Hg H d SupplyFanB_G M f SupplyFanB_tg h d SupplyFanB_Gm m f

01 07
119 18.9 1070700 7.6 1011200 29.6 119 299.0 0 0.0 1072100 3500 -1  0 119 299.0 1072100 3500 119 -118.9 -1  0
68 113.9 1070700 107.1 1041400 119.7 68 204.0 0 0.0 1070700 3000 -1  0 68 204.0 1070700 3000 68 -67.9 -1  0
119 7.5 1070700 0.8 1011200 13.7 119 299.0 0 0.0 1061700 3500 -1  0 119 0.0032 1061700 0.0021 1021600 0.0048 43 0.0 0 0.0 1021900  0 -1  0 119 79.0 1070700 43.4 1011200 113.2 0 0.0 119 -299.0 -1  0 1072100 -3500
68 7.5 1070700 0.8 1041400 13.4 68 204.0 0 0.0 1071400 3000 -1  0 68 0.0032 1061400 0.0021 1022200 0.0045 13 0.0 0 0.0 1041500  0 -1  0 68 149.7 1070700 142.9 1041400 155.5 0 0.0 68 -204.0 -1  0 1070700 -3000
119 0.0 1072200  0 119 11.9 1072200 100 119 11.9 1072200 100
119 0.0 1072200  0 119 11.9 1072200 100 119 11.9 1072200 100
-999
