_mc#
-ver ES4.6
-t   L2-06  Heating/Cooling  Coil  Test    ;
-dtf hcc_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
REFA 1
 Chiller 1 22
HCC 3
DryCoil 4 42 14 14 14
WetCoil 4 42 14 14 14
KACoil 4 42 14 14 14
PUMP  3
 Fan1 1 12
 Fan2 1 12
 Fan3 1 12
*
#
Chiller_Ht H d Chiller_T T f Chiller_ttn h d Chiller_Tn t f Chiller_ttm h d Chiller_Tm t f
Chiller_Hh H d Chiller_Qh Q f Chiller_Hc H d Chiller_Qc Q f
Chiller_th h d Chiller_qh q f Chiller_tc h d Chiller_qc q f
Chiller_He H d Chiller_E E f Chiller_te h d Chiller_Em e f
Chiller_Hp H d Chiller_P E f Chiller_tp h d Chiller_Pm e f

DryCoil_Ht H d DryCoil_T T f DryCoil_ttn h d DryCoil_Tn t f DryCoil_ttm h d DryCoil_Tm t f
DryCoil_Hsh H d DryCoil_Qsh Q f DryCoil_Hsc H d DryCoil_Qsc Q f
DryCoil_tsh h d DryCoil_qsh q f DryCoil_tsc h d DryCoil_qsc q f
DryCoil_Hx H d DryCoil_x X f DryCoil_txn h d DryCoil_xn x f DryCoil_txm h d DryCoil_xm c f
DryCoil_Hlh H d DryCoil_Qlh Q f DryCoil_Hlc H d DryCoil_Qlc Q f
DryCoil_tlh h d DryCoil_qlh q f DryCoil_tlc h d DryCoil_qlc q f
DryCoil_Htw H d DryCoil_Tw T f DryCoil_ttwn h d DryCoil_Twn t f DryCoil_ttwm h d DryCoil_Twm t f
DryCoil_Hth H d DryCoil_Qth Q f DryCoil_Htc H d DryCoil_Qtc Q f
DryCoil_tth h d DryCoil_qth q f DryCoil_ttc h d DryCoil_qtc q f

WetCoil_Ht H d WetCoil_T T f WetCoil_ttn h d WetCoil_Tn t f WetCoil_ttm h d WetCoil_Tm t f
WetCoil_Hsh H d WetCoil_Qsh Q f WetCoil_Hsc H d WetCoil_Qsc Q f
WetCoil_tsh h d WetCoil_qsh q f WetCoil_tsc h d WetCoil_qsc q f
WetCoil_Hx H d WetCoil_x X f WetCoil_txn h d WetCoil_xn x f WetCoil_txm h d WetCoil_xm c f
WetCoil_Hlh H d WetCoil_Qlh Q f WetCoil_Hlc H d WetCoil_Qlc Q f
WetCoil_tlh h d WetCoil_qlh q f WetCoil_tlc h d WetCoil_qlc q f
WetCoil_Htw H d WetCoil_Tw T f WetCoil_ttwn h d WetCoil_Twn t f WetCoil_ttwm h d WetCoil_Twm t f
WetCoil_Hth H d WetCoil_Qth Q f WetCoil_Htc H d WetCoil_Qtc Q f
WetCoil_tth h d WetCoil_qth q f WetCoil_ttc h d WetCoil_qtc q f

KACoil_Ht H d KACoil_T T f KACoil_ttn h d KACoil_Tn t f KACoil_ttm h d KACoil_Tm t f
KACoil_Hsh H d KACoil_Qsh Q f KACoil_Hsc H d KACoil_Qsc Q f
KACoil_tsh h d KACoil_qsh q f KACoil_tsc h d KACoil_qsc q f
KACoil_Hx H d KACoil_x X f KACoil_txn h d KACoil_xn x f KACoil_txm h d KACoil_xm c f
KACoil_Hlh H d KACoil_Qlh Q f KACoil_Hlc H d KACoil_Qlc Q f
KACoil_tlh h d KACoil_qlh q f KACoil_tlc h d KACoil_qlc q f
KACoil_Htw H d KACoil_Tw T f KACoil_ttwn h d KACoil_Twn t f KACoil_ttwm h d KACoil_Twm t f
KACoil_Hth H d KACoil_Qth Q f KACoil_Htc H d KACoil_Qtc Q f
KACoil_tth h d KACoil_qth q f KACoil_ttc h d KACoil_qtc q f

Fan1_Hq H d Fan1_Q Q f Fan1_tq h d Fan1_Qm q f
Fan1_He H d Fan1_E E f Fan1_te h d Fan1_Em e f
Fan1_Hg H d Fan1_G M f Fan1_tg h d Fan1_Gm m f

Fan2_Hq H d Fan2_Q Q f Fan2_tq h d Fan2_Qm q f
Fan2_He H d Fan2_E E f Fan2_te h d Fan2_Em e f
Fan2_Hg H d Fan2_G M f Fan2_tg h d Fan2_Gm m f

Fan3_Hq H d Fan3_Q Q f Fan3_tq h d Fan3_Qm q f
Fan3_He H d Fan3_E E f Fan3_te h d Fan3_Em e f
Fan3_Hg H d Fan3_G M f Fan3_tg h d Fan3_Gm m f

07 27
33 27.4 7250800 25.3 7261100 29.0 0 0.0 33 -169.1 -1  0 7261100 -5513 33 -16.0 -1  0 33 3.3 7271800 100
33 32.5 7250800 28.2 7261400 35.1 0 0.0 33 -59.2 -1  0 7261400 -1977 33 0.0190 7270800 0.0168 7261100 0.0206 8 0.0 0 0.0 7271100  0 -1  0 33 7.0 7271800 7.0 7271800 7.0 33 59.2 0 0.0 7261400 1977 -1  0
33 32.5 7250800 28.2 7261400 35.1 0 0.0 33 -42.6 -1  0 7261400 -1423 33 0.0190 7270800 0.0168 7261100 0.0206 0 0.0 33 -40.5 -1  0 7250800 -1567 33 14.1 7250800 12.9 7261400 14.9 33 83.1 0 0.0 7261100 2765 -1  0
33 32.5 7250800 28.2 7261400 35.1 0 0.0 33 -26.7 -1  0 7261400 -1070 33 0.0190 7270800 0.0168 7261100 0.0206 8 0.0 0 0.0 7271100  0 -1  0 33 24.2 7270800 22.8 7261100 25.6 33 26.7 0 0.0 7261400 1070 -1  0
33 0.0 7271800  0 33 3.3 7271800 100 33 0.0 7271800  0
33 0.0 7271800  0 33 3.3 7271800 100 33 0.0 7271800  0
33 0.0 7271800  0 33 3.3 7271800 100 33 0.0 7271800  0
-999
