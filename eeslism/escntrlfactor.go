//This file is part of EESLISM.
//
//Foobar is free software : you can redistribute itand /or modify
//it under the terms of the GNU General Public License as published by
//the Free Software Foundation, either version 3 of the License, or
//(at your option) any later version.
//
//Foobar is distributed in the hope that it will be useful,
//but WITHOUT ANY WARRANTY; without even the implied warranty of
//MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.See the
//GNU General Public License for more details.
//
//You should have received a copy of the GNU General Public License
//along with Foobar.If not, see < https://www.gnu.org/licenses/>.

package eeslism

func CalcControlStatus(Eqsys *EQSYS, Rmvls *RMVLS, Wd *WDAT, Exsfs *EXSFS, ferr msgOut) {
	// 集熱器の相当外気温度を計算する
	CalcCollTe(Eqsys.Coll)
	CalcSolarWallTe(Rmvls, Wd, Exsfs, ferr)
}
