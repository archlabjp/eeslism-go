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

/*

   壁面の法線ベクトルを求める
                 FILE=EOP.c
                 Create Date 1999.6.15

*/

package eeslism

func EOP(p []*P_MENN) {
	for j := range p {
		p[j].e.Z = mathCos(p[j].wb*M_pai/180.0)
		p[j].e.Y = -mathSin(p[j].wb*M_pai/180.0) * mathCos(p[j].wa*M_pai/180.0)
		p[j].e.X = -mathSin(p[j].wb*M_pai/180.0) * mathSin(p[j].wa*M_pai/180.0)
		CAT(&p[j].e.Z, &p[j].e.Y, &p[j].e.X)
	}
}
