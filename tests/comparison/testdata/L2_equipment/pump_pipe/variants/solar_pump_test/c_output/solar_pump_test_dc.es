_dc#
-ver ES4.6
-t   L2-08b  Solar  PV  Driven  Pump  Test    ;
-dtf solar_pump_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
BOI  1
 Boiler 1 22
PIPE 1
 SupplyPipe 1 14
PUMP  1
 SolarPump 1 12
*
#
Boiler_Ht H d Boiler_T T f Boiler_ttn h d Boiler_Tn t f Boiler_ttm h d Boiler_Tm t f
Boiler_Hh H d Boiler_Qh Q f Boiler_Hc H d Boiler_Qc Q f
Boiler_th h d Boiler_qh q f Boiler_tc h d Boiler_qc q f
Boiler_He H d Boiler_E E f Boiler_te h d Boiler_Em e f
Boiler_Hp H d Boiler_P E f Boiler_tp h d Boiler_Pm e f

SupplyPipe_Ht H d SupplyPipe_T T f SupplyPipe_ttn h d SupplyPipe_Tn t f SupplyPipe_ttm h d SupplyPipe_Tm t f
SupplyPipe_Hh H d SupplyPipe_Qh Q f SupplyPipe_Hc H d SupplyPipe_Qc Q f
SupplyPipe_th h d SupplyPipe_qh q f SupplyPipe_tc h d SupplyPipe_qc q f

SolarPump_Hq H d SolarPump_Q Q f SolarPump_tq h d SolarPump_Qm q f
SolarPump_He H d SolarPump_E E f SolarPump_te h d SolarPump_Em e f
SolarPump_Hg H d SolarPump_G M f SolarPump_tg h d SolarPump_Gm m f

07 20
24 56.5 2400 56.2 1300 56.9 24 3.5 0 0.0 2400 161 -1  0 24 3.5 2400 161 24 -24.0 -1  0
24 60.0 2400 60.0 2400 60.0 0 0.0 24 -3.5 -1  0 2400 -161
24 0.0 2400  0 24 0.0 2400  0 24 -9.0 1900  0
07 21
24 56.6 500 56.1 1400 57.1 24 3.5 0 0.0 500 162 -1  0 24 3.5 500 162 24 -24.0 -1  0
24 60.0 2400 60.0 2400 60.0 0 0.0 24 -3.5 -1  0 500 -162
24 0.0 2400  0 24 0.0 2400  0 24 -9.0 1900  0
07 22
24 56.5 400 56.1 1200 56.9 24 3.5 0 0.0 400 163 -1  0 24 3.5 400 163 24 -24.0 -1  0
24 60.0 2400 60.0 2400 60.0 0 0.0 24 -3.5 -1  0 400 -163
24 0.0 2400  0 24 0.0 2400  0 24 -9.0 1900  0
-999
