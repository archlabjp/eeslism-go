_dr#
-ver ES4.6
-t   L2-02b  Solar  Collector  Variable  Pointer  Test    ;
-dtf collvptr_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 2
-cat
ROOM 1
 MachineRoom 5 24 24 0 0 0
*
#
MachineRoom_Ht H d MachineRoom_Tr T f MachineRoom_ttn h d MachineRoom_Trn t f MachineRoom_ttm h d MachineRoom_Trm t f
MachineRoom_Hx H d MachineRoom_xr X f MachineRoom_txn h d MachineRoom_xrn x f MachineRoom_txm h d MachineRoom_xrm x f
MachineRoom_Hr H d MachineRoom_RH R f MachineRoom_trn h d MachineRoom_RHn r f MachineRoom_trm h d MachineRoom_RHm r f
MachineRoom_Hs H d MachineRoom_Ts T f MachineRoom_tsn h d MachineRoom_Tsn t f MachineRoom_tsm h d MachineRoom_Tsm t f

07 20
24 25.40 100 24.83 1600 25.83 24 0.0053 2400 0.0053 2400 0.0053
24 26 1600 26 100 27 24 25.40 100 24.83 1600 25.83

07 21
24 26.39 500 25.72 1800 26.96 24 0.0053 2400 0.0053 2400 0.0053
24 25 1800 24 500 26 24 26.39 500 25.72 1800 26.96

-999
