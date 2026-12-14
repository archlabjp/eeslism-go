_dc#
-ver ES4.6
-t   L2-08b  STHEAT  Env  Pointer  Test    ;
-dtf stheat_env_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
PUMP  1
 Fan 1 12
STHEAT 1
 StorageHeater 1 32
*
#
Fan_Hq H d Fan_Q Q f Fan_tq h d Fan_Qm q f
Fan_He H d Fan_E E f Fan_te h d Fan_Em e f
Fan_Hg H d Fan_G M f Fan_tg h d Fan_Gm m f

StorageHeater_Ht H d StorageHeater_Ti T f StorageHeater_ttn h d StorageHeater_Tin t f StorageHeater_ttm h d StorageHeater_Tim t f
StorageHeater_Ht H d StorageHeater_To T f StorageHeater_ttn h d StorageHeater_Ton t f StorageHeater_ttm h d StorageHeater_Tom t f
StorageHeater_Ht H d StorageHeater_Ts T f StorageHeater_ttn h d StorageHeater_Tsn t f StorageHeater_ttm h d StorageHeater_Tsm t f
StorageHeater_Hh H d StorageHeater_Qh Q f StorageHeater_Hc H d StorageHeater_Qc Q f
StorageHeater_th h d StorageHeater_qh q f StorageHeater_tc h d StorageHeater_qc q f
StorageHeater_He H d StorageHeater_E E f StorageHeater_te h d StorageHeater_Em e f
StorageHeater_Qls Q f StorageHeater_Qst Q f

01 01
8 0.0 2400  0 8 0.8 2400 100 8 0.8 2400 100
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -3.6 -11.3
01 02
8 0.0 2400  0 8 0.8 2400 100 8 0.8 2400 100
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -3.2 -9.4
01 03
8 0.0 2400  0 8 0.8 2400 100 8 0.8 2400 100
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -2.7 -7.9
-999
