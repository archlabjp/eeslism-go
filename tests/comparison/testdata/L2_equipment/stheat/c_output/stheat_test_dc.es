_dc#
-ver ES4.6
-t   L2-08  STHEAT  Electric  Storage  Heater  Test    ;
-dtf stheat_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
STHEAT 1
 StorageHeater 1 32
*
#
StorageHeater_Ht H d StorageHeater_Ti T f StorageHeater_ttn h d StorageHeater_Tin t f StorageHeater_ttm h d StorageHeater_Tim t f
StorageHeater_Ht H d StorageHeater_To T f StorageHeater_ttn h d StorageHeater_Ton t f StorageHeater_ttm h d StorageHeater_Tom t f
StorageHeater_Ht H d StorageHeater_Ts T f StorageHeater_ttn h d StorageHeater_Tsn t f StorageHeater_ttm h d StorageHeater_Tsm t f
StorageHeater_Hh H d StorageHeater_Qh Q f StorageHeater_Hc H d StorageHeater_Qc Q f
StorageHeater_th h d StorageHeater_qh q f StorageHeater_tc h d StorageHeater_qc q f
StorageHeater_He H d StorageHeater_E E f StorageHeater_te h d StorageHeater_Em e f
StorageHeater_Qls Q f StorageHeater_Qst Q f

01 01
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -2.5 -10.2
01 02
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -2.1 -8.4
01 03
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -1.7 -7.0
-999
