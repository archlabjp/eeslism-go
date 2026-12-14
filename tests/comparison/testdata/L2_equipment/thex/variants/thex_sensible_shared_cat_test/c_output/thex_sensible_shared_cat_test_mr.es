_mr#
-ver ES4.6
-t   L2-04w  Two  THEX  sharing  one  sensible  heat  exchanger  catalog    ;
-dtf thex_sensible_shared_cat_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 3
-cat
ROOM 2
 RoomA 5 30 24 0 6 0
 RoomB 5 30 24 0 6 0
*
#
RoomA_Ht H d RoomA_Tr T f RoomA_ttn h d RoomA_Trn t f RoomA_ttm h d RoomA_Trm t f
RoomA_Hx H d RoomA_xr X f RoomA_txn h d RoomA_xrn x f RoomA_txm h d RoomA_xrm x f
RoomA_Hr H d RoomA_RH R f RoomA_trn h d RoomA_RHn r f RoomA_trm h d RoomA_RHm r f
RoomA_Hs H d RoomA_Ts T f RoomA_tsn h d RoomA_Tsn t f RoomA_tsm h d RoomA_Tsm t f
RoomA:(null)_Qash Q f RoomA:(null)_Qasc Q f RoomA:(null)_Qalh Q f RoomA:(null)_Qalc Q f RoomA:(null)_Qath Q f RoomA:(null)_Qatc Q f

RoomB_Ht H d RoomB_Tr T f RoomB_ttn h d RoomB_Trn t f RoomB_ttm h d RoomB_Trm t f
RoomB_Hx H d RoomB_xr X f RoomB_txn h d RoomB_xrn x f RoomB_txm h d RoomB_xrm x f
RoomB_Hr H d RoomB_RH R f RoomB_trn h d RoomB_RHn r f RoomB_trm h d RoomB_RHm r f
RoomB_Hs H d RoomB_Ts T f RoomB_tsn h d RoomB_Tsn t f RoomB_tsm h d RoomB_Tsm t f
RoomB:(null)_Qash Q f RoomB:(null)_Qasc Q f RoomB:(null)_Qalh Q f RoomB:(null)_Qalc Q f RoomB:(null)_Qath Q f RoomB:(null)_Qatc Q f

01 03
72 11.37 1010800 10.69 1031600 11.93 72 0.0037 1032300 0.0028 1022300 0.0045
72 45 1032300 33 1022300 54 72 11.46 1010800 10.85 1031700 11.95
0.2 -4.3 0.3 -0.4 0.2 -4.4 

72 11.37 1010800 10.69 1031600 11.93 72 0.0037 1032300 0.0028 1022300 0.0045
72 45 1032300 33 1022300 54 72 11.46 1010800 10.85 1031700 11.95
0.2 -4.3 0.3 -0.4 0.2 -4.4 

-999
