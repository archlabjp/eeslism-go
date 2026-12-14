_dc#
-ver ES4.6
-t   L2-10b  VAV  Test  Version    ;
-dtf vwv_test_vav.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
PUMP  1
 SupplyFan 1 12
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

SupplyFan_Hq H d SupplyFan_Q Q f SupplyFan_tq h d SupplyFan_Qm q f
SupplyFan_He H d SupplyFan_E E f SupplyFan_te h d SupplyFan_Em e f
SupplyFan_Hg H d SupplyFan_G M f SupplyFan_tg h d SupplyFan_Gm m f

01 01
24 0.0 2400 0.0 2400 0.0 24 50.2 0 0.0 2400 2093 -1  0 24 50.2 2400 2093 24 -24.0 -1  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
01 02
24 0.0 2400 0.0 2400 0.0 24 50.2 0 0.0 2400 2093 -1  0 24 50.2 2400 2093 24 -24.0 -1  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
01 03
24 0.0 2400 0.0 2400 0.0 24 50.2 0 0.0 2400 2093 -1  0 24 50.2 2400 2093 24 -24.0 -1  0
24 0.0 2400  0 24 2.4 2400 100 24 0.0 2400  0
-999
