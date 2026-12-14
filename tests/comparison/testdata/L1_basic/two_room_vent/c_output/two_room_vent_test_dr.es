_dr#
-ver ES4.6
-t   L1-two  room  vent    ;
-dtf two_room_vent_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 5
-cat
ROOM 2
 RoomA 5 24 24 0 0 0
 RoomB 5 48 24 24 0 0
*
#
RoomA_Ht H d RoomA_Tr T f RoomA_ttn h d RoomA_Trn t f RoomA_ttm h d RoomA_Trm t f
RoomA_Hx H d RoomA_xr X f RoomA_txn h d RoomA_xrn x f RoomA_txm h d RoomA_xrm x f
RoomA_Hr H d RoomA_RH R f RoomA_trn h d RoomA_RHn r f RoomA_trm h d RoomA_RHm r f
RoomA_Hs H d RoomA_Ts T f RoomA_tsn h d RoomA_Tsn t f RoomA_tsm h d RoomA_Tsm t f

RoomB_Ht H d RoomB_Tr T f RoomB_ttn h d RoomB_Trn t f RoomB_ttm h d RoomB_Trm t f
RoomB_Hx H d RoomB_xr X f RoomB_txn h d RoomB_xrn x f RoomB_txm h d RoomB_xrm x f
RoomB_Hr H d RoomB_RH R f RoomB_trn h d RoomB_RHn r f RoomB_trm h d RoomB_RHm r f
RoomB_Hs H d RoomB_Ts T f RoomB_tsn h d RoomB_Tsn t f RoomB_tsm h d RoomB_Tsm t f
RoomB_Hsh H d RoomB_Lsh Q f RoomB_Hsc H d RoomB_Lsc Q f RoomB_tsh h d RoomB_Lqsh q f RoomB_tsc h d RoomB_Lqsc q f
RoomB_Hlh H d RoomB_Llh Q f RoomB_Hlc H d RoomB_Llc Q f RoomB_tlh h d RoomB_Lqlh q f RoomB_tlc h d RoomB_Lqlc q f
RoomB_Hth H d RoomB_Lth Q f RoomB_Htc H d RoomB_Ltc Q f RoomB_tth h d RoomB_Lqth q f RoomB_ttc h d RoomB_Lqtc q f

01 10
24 17.92 600 11.27 1500 25.73 24 0.0040 1200 0.0034 2200 0.0048
24 34 1400 18 200 50 24 19.00 600 11.54 1400 28.89

24 18.57 600 12.49 1500 22.92 24 0.0040 1200 0.0034 2200 0.0048
24 31 1500 21 200 45 24 17.39 600 13.02 1600 19.77
10 5.00 0 0.00  700 1432   -1  0 0 0.00 0 0.00   -1  0   -1  0 10 5.00 0 0.00  700 1432   -1  0

01 11
24 18.42 600 12.80 1500 25.54 24 0.0030 2400 0.0026 100 0.0039
24 24 1400 13 100 36 24 19.55 700 12.90 1400 28.80

24 18.74 600 13.38 1500 22.70 24 0.0030 2400 0.0026 100 0.0039
24 23 1400 16 100 35 24 17.66 600 14.05 1600 19.67
10 4.84 0 0.00  700 1247   -1  0 0 0.00 0 0.00   -1  0   -1  0 10 4.84 0 0.00  700 1247   -1  0

01 12
24 17.20 600 10.63 1400 24.50 24 0.0028 400 0.0025 1700 0.0032
24 24 1400 15 600 33 24 18.18 700 10.66 1400 27.63

24 18.22 600 11.79 1500 21.41 24 0.0028 400 0.0025 1700 0.0032
24 22 1400 18 600 31 24 17.19 600 12.53 1500 19.34
12 6.15 0 0.00  700 1624   -1  0 0 0.00 0 0.00   -1  0   -1  0 12 6.15 0 0.00  700 1624   -1  0

01 13
24 16.49 600 10.73 1300 23.26 24 0.0031 2000 0.0028 1600 0.0032
24 27 1300 17 600 38 24 17.19 700 10.84 1300 26.41

24 18.04 600 11.89 1300 20.38 24 0.0031 2000 0.0028 1600 0.0032
24 25 2000 20 600 35 24 17.02 600 12.62 1400 18.72
14 7.03 0 0.00  700 1584   -1  0 0 0.00 0 0.00   -1  0   -1  0 14 7.03 0 0.00  700 1584   -1  0

01 14
24 13.49 600 9.32 1500 17.33 24 0.0025 2300 0.0018 900 0.0029
24 26 1700 18 600 39 24 12.91 700 9.35 1400 16.42

24 17.73 600 11.02 2200 20.00 24 0.0025 2300 0.0018 900 0.0029
24 20 2000 13 600 35 24 16.40 600 11.74 1500 18.04
16 14.56 0 0.00  700 1814   -1  0 0 0.00 0 0.00   -1  0   -1  0 16 14.56 0 0.00  700 1814   -1  0

-999
