_dc#
-ver ES4.6
-t   L2-10  EVPCOOLING  Evaporative  Cooler  Test    ;
-dtf evpcooling_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  2
 DryFan 1 12
 WetFan 1 12
*
#
DryFan_Hq H d DryFan_Q Q f DryFan_tq h d DryFan_Qm q f
DryFan_He H d DryFan_E E f DryFan_te h d DryFan_Em e f
DryFan_Hg H d DryFan_G M f DryFan_tg h d DryFan_Gm m f

WetFan_Hq H d WetFan_Q Q f WetFan_tq h d WetFan_Qm q f
WetFan_He H d WetFan_E E f WetFan_te h d WetFan_Em e f
WetFan_Hg H d WetFan_G M f WetFan_tg h d WetFan_Gm m f

07 20
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
07 21
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
07 22
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
10 0.0 1800  0 10 1.0 1800 100 10 0.0 1800  0
-999
