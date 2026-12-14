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

/*  mecsys.c  */

package eeslism

// システム使用機器の初期設定
func (Eqsys *EQSYS) Mecsinit(Simc *SIMCONTL, Compnt []*COMPNT, Exsf []*EXSF, Wd *WDAT, Rmvls *RMVLS) {
	// ヒートポンプ
	Refaint(Eqsys.Refa, Wd, Compnt, Simc.msg())

	// 太陽熱集熱器
	Collint(Eqsys.Coll, Exsf, Wd, Simc.msg())

	// 配管・ダクト
	Pipeint(Eqsys.Pipe, Simc, Compnt, Wd)

	// 蓄熱槽
	Stankint(Eqsys.Stank, Simc, Compnt, Wd)

	// 定流量ポンプ、変流量ポンプおよび太陽電池駆動ポンプ
	Pumpint(Eqsys.Pump, Exsf, Simc.msg())

	// 電気蓄熱暖房器
	Stheatint(Eqsys.Stheat, Simc, Compnt, Wd, Rmvls.PCM)

	// 境界条件設定用仮想機器
	Flinint(Eqsys.Flin, Simc, Compnt, Wd)

	// VAVユニット
	VWVint(Eqsys.Vav, Compnt, Simc.msg())

	// 全熱交換器
	Thexint(Eqsys.Thex, Simc.msg())

	// 太陽電池
	PVint(Eqsys.PVcmp, Exsf, Wd, Simc.msg())

	// デシカント槽
	Desiint(Eqsys.Desi, Simc, Compnt, Wd)

	// 気化冷却器
	Evacint(Eqsys.Evac, Simc.msg())

	// 熱交換器(Go 独自。C版は Hexcfv の初回に判定する)
	Hexint(Eqsys.Hex, Simc.msg())
}

// システム使用機器特性式係数の計算
func (Eqsys *EQSYS) Mecscf(Simc *SIMCONTL) {
	// 合流要素
	Cnvrgcfv(Eqsys.Cnvrg)

	// 冷温水コイル
	Hccdwint(Eqsys.Hcc, Simc.msg())
	Hcccfv(Eqsys.Hcc, Simc.msg())

	// ボイラー
	Boicfv(Eqsys.Boi, Simc.msg())

	// 太陽熱集熱器
	Collcfv(Eqsys.Coll, Simc.msg())

	// ヒートポンプ
	Refacfv(Eqsys.Refa, Simc.msg())

	// 配管
	Pipecfv(Eqsys.Pipe, Simc.msg())

	// 熱交換器
	Hexcfv(Eqsys.Hex, Simc.msg())

	// 定流量ポンプ、変流量ポンプおよび太陽電池駆動ポンプ
	Pumpcfv(Eqsys.Pump, Simc.msg())

	// VAVユニット
	VAVcfv(Eqsys.Vav, Simc.msg())

	// 蓄熱槽
	Stheatcfv(Simc, Eqsys.Stheat)

	// 全熱交換器
	Thexcfv(Simc, Eqsys.Thex)

	// デシカント槽
	Desicfv(Simc, Eqsys.Desi)

	// 気化冷却器
	Evaccfv(Eqsys.Evac, Simc.msg())
}

// システム使用機器の供給熱量、エネルギーの計算
func (Eqsys *EQSYS) Mecsene(Simc *SIMCONTL) {
	// 冷温水コイル
	Hccene(Eqsys.Hcc)

	// 太陽熱集熱器
	Collene(Eqsys.Coll)

	// ヒートポンプ
	Refaene2(Eqsys.Refa)

	// 配管
	Pipeene(Eqsys.Pipe)

	// 熱交換器
	Hexene(Eqsys.Hex)

	// 蓄熱槽
	Stankene(Eqsys.Stank)

	// ポンプ
	Pumpene(Eqsys.Pump)

	// 電気蓄熱暖房器
	Stheatene(Simc, Eqsys.Stheat)

	// デシカント槽
	Desiene(Eqsys.Desi)

	// 全熱交換器
	Thexene(Eqsys.Thex)

	// カロリーメータ
	Qmeasene(Eqsys.Qmeas, Simc.msg())

	// 太陽電池
	PVene(Eqsys.PVcmp)
}
