_dc#
-ver ES4.6
-t   L2-08b  STHEAT  with  PCM  Test    ;
-dtf stheat_pcm_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
STHEAT 1
 StorageHeaterPCM 1 32
*
#
StorageHeaterPCM_Ht H d StorageHeaterPCM_Ti T f StorageHeaterPCM_ttn h d StorageHeaterPCM_Tin t f StorageHeaterPCM_ttm h d StorageHeaterPCM_Tim t f
StorageHeaterPCM_Ht H d StorageHeaterPCM_To T f StorageHeaterPCM_ttn h d StorageHeaterPCM_Ton t f StorageHeaterPCM_ttm h d StorageHeaterPCM_Tom t f
StorageHeaterPCM_Ht H d StorageHeaterPCM_Ts T f StorageHeaterPCM_ttn h d StorageHeaterPCM_Tsn t f StorageHeaterPCM_ttm h d StorageHeaterPCM_Tsm t f
StorageHeaterPCM_Hh H d StorageHeaterPCM_Qh Q f StorageHeaterPCM_Hc H d StorageHeaterPCM_Qc Q f
StorageHeaterPCM_th h d StorageHeaterPCM_qh q f StorageHeaterPCM_tc h d StorageHeaterPCM_qc q f
StorageHeaterPCM_He H d StorageHeaterPCM_E E f StorageHeaterPCM_te h d StorageHeaterPCM_Em e f
StorageHeaterPCM_Qls Q f StorageHeaterPCM_Qst Q f

01 01
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -2.8 -11.1
01 02
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -2.7 -10.4
01 03
0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 -1 999.0 -1 -999.0 0 0.0 0 0.0 -1  0 -1  0 0 0.0 -1  0  -2.5 -10.0
-999
