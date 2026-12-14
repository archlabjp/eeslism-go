_mr#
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

01 14
120 16.70 1140600 9.32 1101500 25.73 120 0.0031 1142300 0.0018 1102200 0.0048
120 27 1111400 13 1100200 50 120 17.37 1140700 9.35 1101400 28.89

120 18.26 1140600 11.02 1101500 22.92 120 0.0031 1142300 0.0018 1102200 0.0048
120 24 1142000 13 1100200 45 120 17.13 1140600 11.74 1101600 19.77
62 37.6 0 0.0 1140700 1814   -1  0 0 0.0 0 0.0   -1  0   -1  0 62 37.6 0 0.0 1140700 1814   -1  0

-999
