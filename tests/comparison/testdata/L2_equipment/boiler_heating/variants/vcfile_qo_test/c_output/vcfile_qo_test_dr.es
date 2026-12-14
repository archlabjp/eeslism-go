_dr#
-ver ES4.6
-t   L2-01v  Boiler  Qo  and  CONTL  condition  read  from  a  VCFILE  time  series    ;
-dtf vcfile_qo_test.txt
-w tokyo_3column_SI.has
-tid d
-tmid MD
-u t_C x_kg/kg r_% q_W e_W Q_kWh E_kWh ;
-dtm 3600
-Ntime 7
-cat
ROOM 1
 TestRoom 5 24 24 0 0 0
*
#
TestRoom_Ht H d TestRoom_Tr T f TestRoom_ttn h d TestRoom_Trn t f TestRoom_ttm h d TestRoom_Trm t f
TestRoom_Hx H d TestRoom_xr X f TestRoom_txn h d TestRoom_xrn x f TestRoom_txm h d TestRoom_xrm x f
TestRoom_Hr H d TestRoom_RH R f TestRoom_trn h d TestRoom_RHn r f TestRoom_trm h d TestRoom_RHm r f
TestRoom_Hs H d TestRoom_Ts T f TestRoom_tsn h d TestRoom_Tsn t f TestRoom_tsm h d TestRoom_Tsm t f

01 01
24 12.38 800 11.96 1600 12.73 24 0.0053 2400 0.0053 2400 0.0053
24 59 1600 58 800 61 24 12.38 800 11.96 1600 12.73

01 02
24 12.38 900 12.11 1600 12.61 24 0.0053 2400 0.0053 2400 0.0053
24 59 1600 58 900 60 24 12.38 900 12.11 1600 12.61

01 03
24 12.46 800 12.09 1700 12.78 24 0.0053 2400 0.0053 2400 0.0053
24 59 1700 58 800 60 24 12.46 800 12.09 1700 12.78

01 04
24 12.75 800 12.32 1700 13.07 24 0.0053 2400 0.0053 2400 0.0053
24 58 1700 57 800 60 24 12.75 800 12.32 1700 13.07

01 05
24 13.08 700 12.85 1500 13.34 24 0.0053 2400 0.0053 2400 0.0053
24 57 1500 56 700 57 24 13.08 700 12.85 1500 13.35

01 06
24 12.67 2400 12.39 100 12.97 24 0.0053 2400 0.0053 2400 0.0053
24 58 100 57 2400 59 24 12.67 2400 12.39 100 12.97

01 07
24 12.03 2400 11.74 100 12.34 24 0.0053 2400 0.0053 2400 0.0053
24 61 100 59 2400 62 24 12.03 2400 11.73 100 12.34

-999
