package eeslism

/*
building_validate_expr.go (式・値の欄に書いた名前の検査)

Building の参照はハンドル(ID)で持つが、値の欄(ValueRef・VarRef)のうちハンドルを持たない Expr は
テキストの名前のまま運ぶ。ここでは Expr が build の名前解決で何に解決されるかを、欄ごとに C 版の
探索順で確かめる。

	欄                                         探索順(C 版)                         Building
	-----------------------------------------  -----------------------------------  ---------------------
	ValueRef(室・部位・VENT・RESI・APPL・         idsch → envptr(Compnt・Wd・Exsf      Schedule / Expr
	EXSRF の alo・BOI の Qo)                    なし: 数値・VCFILE の変数だけ)
	FlowSpec.Ref・ValveSetting.Init/Tout        idsch → envptr(要素・気象変数も)      VarRef(varCtxSchEnv)
	Component.Env・InflowParams                 envptr                               VarRef(varCtxEnv)
	Control の条件・設定、Curtain.Condition      ctlvptr / ctlrgtptr                  VarRef(varCtxCtl)

ValueRef.Expr に書けるのは数値(isStrDigit)と VCFILE の変数(先頭のキーが VCFILE の名前)だけで、
それ以外の名前は build で解決できない(envptr が "xxxx <名前>" を出し、Go 版は入力エラーで止まる。
C 版は NULL のまま続行し、欄によっては計算中に落ちる)。気象変数(Ta 等)も、この欄では気象データの
無い文脈で引かれるので使えない(kynameptr)。

VarRef.Expr は lift が「ハンドルに解決されなかった値」(数値・ON/OFF・気象変数・VCFILE の変数)を
入れる欄。プログラムで組んだ Building では、ここに要素名などを書くと改名に追随しない参照になるので、
名前に戻して読み直すと Expr のまま(resolveVar が同じ VarRef を返す)であることを確かめる。
*/

import "strings"

// valueExpr は ValueRef.Expr(数値か VCFILE の変数)を検査する。
// 設定値スケジュールと同じ名前の場合(ambiguous-ref)は validator.valueRef が報告する。
func (v *validator) valueExpr(path string, r *ValueRef) {
	if r == nil || r.Schedule != "" || r.Expr == "" {
		return
	}
	e := r.Expr
	if _, ok := v.b.scheduleByName(e); ok {
		return
	}
	if isStrDigit(e) {
		return
	}
	head, _, _ := splitVarName(e)
	if v.b.isVcfileName(head) {
		return
	}
	if isWeatherVar(head) {
		v.add(path+".expr", "dangling-ref", "気象データの変数 %q はこの欄には書けません(数値・設定値スケジュール・VCFILE の変数)", e)
		return
	}
	v.add(path+".expr", "dangling-ref", "%q は設定値スケジュールでも数値・VCFILE の変数でもありません", e)
}

// varRefValue は値の欄の VarRef(経路の流量、温調弁の -init・-Tout)を検査する。
func (v *validator) varRefValue(path string, r *VarRef, ctx varCtx) {
	if r == nil {
		return
	}
	if *r == (VarRef{}) {
		v.add(path, "required", "設定値スケジュールも変数名・数値もありません")
		return
	}
	v.varRefAmbiguous(path, r, ctx)
}

// varExpr は VarRef.Expr が名前に戻して読み直しても Expr のまま(値・気象変数・VCFILE の変数)かを
// 検査する。読み直すと未定義の名前になるなら dangling-ref、ハンドル(要素・スケジュール等)に
// 解決されるなら ambiguous-ref(Expr では改名に追随しないのでハンドルで書く)。
func (v *validator) varExpr(path, expr string, ctx varCtx) {
	if expr == "" {
		return
	}
	got := v.b.resolveVar(expr, ctx)
	if got == (VarRef{Expr: expr}) {
		return
	}
	if n, ok := unresolvedName(string(got.Element)); ok {
		if n == "" {
			n = expr
		}
		v.add(path+".expr", "dangling-ref", "%q が定義されていません", n)
		return
	}
	v.add(path+".expr", "ambiguous-ref", "%q は%sに解決されます(ハンドルで参照してください)", expr, varRefKind(got))
}

// varRefKind は VarRef のハンドルの種類(メッセージ用)。
func varRefKind(r VarRef) string {
	var k []string
	for _, h := range []struct {
		id, what string
	}{{string(r.Element), "システム要素"}, {string(r.Schedule), "設定値スケジュール"}, {string(r.Switch), "切替スケジュール"},
		{string(r.Exterior), "外表面"}, {string(r.Path), "システム経路"}, {string(r.Branch), "末端経路"}} {
		if h.id != "" {
			k = append(k, h.what)
		}
	}
	return strings.Join(k, "・")
}
