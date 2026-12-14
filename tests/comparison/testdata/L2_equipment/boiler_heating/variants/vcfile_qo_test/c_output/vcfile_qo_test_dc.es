_dc#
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

01 01
17 20.3 800 10.5 1200 29.6 17 44.0 0 0.0 2200 3500 -1  0 17 44.0 2200 3500 17 -17.0 -1  0
10 114.8 600 108.8 1300 119.2 10 30.0 0 0.0 2200 3000 -1  0 10 30.0 2200 3000 10 -10.0 -1  0
17 8.6 600 2.5 1200 13.7 17 44.0 0 0.0 2200 3500 -1  0 17 0.0037 1300 0.0030 1700 0.0042 9 0.0 0 0.0 2100  0 -1  0 17 82.2 800 46.3 1200 113.2 0 0.0 17 -44.0 -1  0 2200 -3500
10 8.5 600 2.5 1300 12.9 10 30.0 0 0.0 2200 3000 -1  0 10 0.0037 1300 0.0030 1500 0.0041 2 0.0 0 0.0 1100  0 -1  0 10 150.7 600 144.6 1300 155.0 0 0.0 10 -30.0 -1  0 2200 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
01 02
17 19.5 700 11.2 1600 25.8 17 42.5 0 0.0 2100 3500 -1  0 17 42.5 2100 3500 17 -17.0 -1  0
10 114.4 600 110.9 1300 119.0 10 30.0 0 0.0 1800 3000 -1  0 10 30.0 1800 3000 10 -10.0 -1  0
17 8.1 700 4.4 1300 12.7 17 42.5 0 0.0 2100 3500 -1  0 17 0.0041 1000 0.0035 1600 0.0048 7 0.0 0 0.0 1900  0 -1  0 17 79.2 700 47.0 1600 109.4 0 0.0 17 -42.5 -1  0 2100 -3500
10 8.1 600 4.6 1300 12.7 10 30.0 0 0.0 1500 3000 -1  0 10 0.0041 1000 0.0035 2200 0.0045 3 0.0 0 0.0 1300  0 -1  0 10 150.2 600 146.7 1300 154.8 0 0.0 10 -30.0 -1  0 1800 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
01 03
17 20.3 600 11.7 1500 28.0 17 41.0 0 0.0 2000 3500 -1  0 17 41.0 2000 3500 17 -17.0 -1  0
10 115.5 600 111.2 1300 119.5 10 30.0 0 0.0 2000 3000 -1  0 10 30.0 2000 3000 10 -10.0 -1  0
17 9.3 600 4.9 1300 13.2 17 41.0 0 0.0 2000 3500 -1  0 17 0.0034 2200 0.0028 1000 0.0040 11 0.0 0 0.0 2200  0 -1  0 17 77.9 600 47.5 1500 111.6 0 0.0 17 -41.0 -1  0 2000 -3500
10 9.2 600 4.9 1300 13.2 10 30.0 0 0.0 2200 3000 -1  0 10 0.0034 2200 0.0028 1000 0.0040 1 0.0 0 0.0 1200  0 -1  0 10 151.4 600 147.0 1300 155.3 0 0.0 10 -30.0 -1  0 2000 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
01 04
17 20.7 600 13.7 1400 29.3 17 42.0 0 0.0 1900 3500 -1  0 17 42.0 1900 3500 17 -17.0 -1  0
10 115.6 700 110.0 1400 119.7 10 30.0 0 0.0 1900 3000 -1  0 10 30.0 1900 3000 10 -10.0 -1  0
17 9.5 700 3.7 1400 13.4 17 42.0 0 0.0 1900 3500 -1  0 17 0.0034 2200 0.0025 1300 0.0043 5 0.0 0 0.0 2000  0 -1  0 17 79.8 2000 50.7 1400 112.9 0 0.0 17 -42.0 -1  0 1900 -3500
10 9.3 700 3.7 1400 13.4 10 30.0 0 0.0 2200 3000 -1  0 10 0.0034 2200 0.0025 1500 0.0042 3 0.0 0 0.0 1500  0 -1  0 10 151.4 700 145.8 1400 155.5 0 0.0 10 -30.0 -1  0 1900 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
01 05
17 18.6 1900 12.2 1300 25.7 17 43.0 0 0.0 1800 3500 -1  0 17 43.0 1800 3500 17 -17.0 -1  0
9 113.7 2100 111.0 1200 116.5 9 27.0 0 0.0 1700 3000 -1  0 9 27.0 1700 3000 9 -9.0 -1  0
17 7.1 2200 4.6 1200 10.2 17 43.0 0 0.0 1800 3500 -1  0 17 0.0024 2200 0.0022 1200 0.0028 4 0.0 0 0.0 2200  0 -1  0 17 79.0 1900 48.0 1300 109.3 0 0.0 17 -43.0 -1  0 1800 -3500
9 7.4 2100 4.7 1200 10.2 9 27.0 0 0.0 1700 3000 -1  0 9 0.0024 700 0.0022 1200 0.0028 0 0.0 0 0.0 -1  0 -1  0 9 149.5 2100 146.8 1200 152.3 0 0.0 9 -27.0 -1  0 1700 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
01 06
17 16.9 800 9.6 1200 23.0 17 44.0 0 0.0 2200 3500 -1  0 17 44.0 2200 3500 17 -17.0 -1  0
9 111.7 700 108.3 1400 113.9 9 27.0 0 0.0 2100 3000 -1  0 9 27.0 2100 3000 9 -9.0 -1  0
17 5.1 600 1.7 1300 8.1 17 44.0 0 0.0 1700 3500 -1  0 17 0.0024 1700 0.0021 2200 0.0027 1 0.0 0 0.0 1800  0 -1  0 17 78.7 800 45.4 1200 106.6 0 0.0 17 -44.0 -1  0 2200 -3500
9 5.4 700 2.0 1400 7.6 9 27.0 0 0.0 1600 3000 -1  0 9 0.0024 1400 0.0021 1100 0.0026 2 0.0 0 0.0 1400  0 -1  0 9 147.5 700 144.1 1400 149.7 0 0.0 9 -27.0 -1  0 2100 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
01 07
17 16.3 700 7.6 1600 22.6 17 42.5 0 0.0 2100 3500 -1  0 17 42.5 2100 3500 17 -17.0 -1  0
10 111.1 700 107.1 1400 114.4 10 30.0 0 0.0 700 3000 -1  0 10 30.0 700 3000 10 -10.0 -1  0
17 4.9 700 0.8 1400 8.1 17 42.5 0 0.0 1600 3500 -1  0 17 0.0028 600 0.0024 1600 0.0031 6 0.0 0 0.0 2200  0 -1  0 17 76.0 700 43.4 1600 106.2 0 0.0 17 -42.5 -1  0 2100 -3500
10 4.8 700 0.8 1400 8.1 10 30.0 0 0.0 1400 3000 -1  0 10 0.0027 600 0.0024 1600 0.0031 2 0.0 0 0.0 1600  0 -1  0 10 146.9 700 142.9 1400 150.2 0 0.0 10 -30.0 -1  0 700 -3000
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
17 0.0 2200  0 17 1.7 2200 100 17 1.7 2200 100
-999
