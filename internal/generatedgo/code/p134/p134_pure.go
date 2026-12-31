package p134

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p133"
	"sync/atomic"
	p "unsafe"
)

func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, t, c, o, q, f, F, w, G, H, n, K, L, N, d i
	var g, O, x, P, Q, r, R, S, T, e, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, h, ah, ai, aj, ak, al, l, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, k, aX, aY, y, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, s, bf, bg, bh, bi, bj, bk, bl, z i
	var bm, A, bn, bo, bp, bq, B, br, C, bs, bt, bu, bv, bw, bx, by i
	var bz i
	var D j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, P, V, Y, aa, ad, af, ah, ak, an, aq, as, au, aw, aA, aD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aK, aN, aQ, aS, aV, a3, a6, a9, bb, bi, bs, bw, by
	E = m.G0
	b = E - 288
	m.G0 = b
	t = l3 + 12
	c = l3 + 8
	o = l3 + 6
	q = l3 + 4
	f = 0
g:
	if l1 != 0 {
		goto h
	}
	w = -1
i:
	if w <= f {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = 9359917
	*I(p.Add(a, v(u(b))+256)) = l3
	G = Fn1302(m, l2, 9324652, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	if l1 == n {
		d = n
		goto e
	}
	if f < 0 {
		d = n
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K <= f {
		d = 0
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+f<<2)), 0, 4)))
	d = N
e:
	g = n
k:
	if d != 0 {
		goto l
	}
	x = -1
m:
	if x <= g {
		goto n
	}
	*I(p.Add(a, v(u(b))+244)) = 9359917
	*I(p.Add(a, v(u(b))+240)) = l3 + 2
	P = Fn1302(m, l2, 9324582, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	if d == r {
		e = r
		goto f
	}
	if g < 0 {
		e = r
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if R <= g {
		e = 0
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+g<<2)), 0, 4)))
	e = T
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch U {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
r:
	g = g + 1
	goto k
j:
	m.G0 = b + 288
	return 1
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = F
	goto i
a:
	return 0
n:
	f = f + 1
	goto g
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = O
	goto m
b:
	by = Fn1278(m, l2, 9359890)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
q:
	*I(p.Add(a, v(u(b))+228)) = 9359917
	*I(p.Add(a, v(u(b))+224)) = q
	af = Fn1302(m, l2, 9324551, b+224)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(b))+212)) = 9359917
	*I(p.Add(a, v(u(b))+208)) = o
	ah = Fn1302(m, l2, 172469, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aj == 0 {
		goto c
	}
	ak = Fn1278(m, l2, 9325632)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = *I(p.Add(a, u(h)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if am == 0 {
		goto s
	}
	*I(p.Add(a, v(u(b))+196)) = 9359917
	*I(p.Add(a, v(u(b))+192)) = c
	an = Fn1302(m, l2, 9324863, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l)))
	aq = Fn5323(m, l2, ap, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn1278(m, l2, 9359890)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
t:
	*I(p.Add(a, v(u(b))+164)) = 9359917
	*I(p.Add(a, v(u(b))+160)) = c
	aw = Fn1302(m, l2, 1542089, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn4516(m, l2, l+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 1 {
		goto c
	}
	aA = Fn1278(m, l2, 9359890)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if aC == 0 {
		goto u
	}
	*I(p.Add(a, v(u(b))+148)) = 9359917
	*I(p.Add(a, v(u(b))+144)) = c
	aD = Fn1302(m, l2, 1547648, b+144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l))+20))
	aG = Fn5098(m, l2, aF, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 1 {
		goto c
	}
	aI = Fn1278(m, l2, 9359890)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
c:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if aM == 0 {
		goto v
	}
	*I(p.Add(a, v(u(b))+116)) = 9359917
	*I(p.Add(a, v(u(b))+112)) = o
	aN = Fn1302(m, l2, 1544994, b+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(h))+4))
	aQ = Fn5241(m, l2, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn1278(m, l2, 9359890)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
v:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if aU == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+100)) = 9359917
	*I(p.Add(a, v(u(b))+96)) = o
	aV = Fn1302(m, l2, 9325306, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(h))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 8))) = 0
	if k != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 522938, 112, 839020)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 13, 786690, y, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
p:
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = q
	aa = Fn1302(m, l2, 1540042, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ad = Fn5241(m, l2, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = q
	V = Fn1302(m, l2, 1544994, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Y = Fn5241(m, l2, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	*I(p.Add(a, v(u(b))+180)) = 9359917
	*I(p.Add(a, v(u(b))+176)) = c
	au = Fn1302(m, l2, 1861680, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto t
u:
	*I(p.Add(a, v(u(b))+132)) = 9359917
	*I(p.Add(a, v(u(b))+128)) = c
	aK = Fn1302(m, l2, 1861705, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
w:
	a0 = Fn1029(m, b+280, k)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	D = *J(p.Add(a, v(u(b))+280))
	if 2 < v(D) {
		goto x
	}
	*I(p.Add(a, v(u(b))+84)) = 9359917
	*I(p.Add(a, v(u(b))+80)) = c
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(D)<<2)), 9595248, 4)))
	a3 = Fn1302(m, l2, a2, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
x:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if a5 == 0 {
		goto y
	}
	*I(p.Add(a, v(u(b))+68)) = 9359917
	*I(p.Add(a, v(u(b))+64)) = c
	a6 = Fn1302(m, l2, 1539812, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(k))+16))
	a9 = Fn1106(m, l2, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn1278(m, l2, 9359890)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
y:
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = c
	bd = Fn1302(m, l2, 1541342, b+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd < 1 {
		goto b
	}
	s = k + 20
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bg = Fn1106(m, l2, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 1 {
		goto b
	}
	bi = Fn1278(m, l2, 9359890)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = c
	bk = Fn1302(m, l2, 1543407, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 1 {
		goto b
	}
	z = k + 28
	bm = *I(p.Add(a, u(s)))
	A = Fn4149(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	bo = Fn4168(m, A, b+272, b+276)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto d
	}
	bq = *I(p.Add(a, v(u(b))+276))
	B = Fn1057(m, 0, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 84, 4)))
	if C == 0 {
		goto d
	}
	bs = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, l2, s, z, t, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
d:
	bu = Fn1274(m, l2, 9359890, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 1 {
		goto b
	}
	bw = Fn4944(m, l2, z, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dV, c, b0, dW, g, dX, b1, dY, b2, F, aE, G, dZ, b3, b4, b5 i
	var an, n, aF, aG, b6, d0, aH, d1, d2, d3, b7, b8, d4, d5, d6, aI i
	var d7, b9, d8, d9, ea, ca, eb, K, aJ, L, ec, cb, cc, cd, ao, o i
	var aK, aL, ce, ed, aM, ee, ef, eg, cf, cg, eh, ei, ej, aN, ek, ch i
	var ci, el, em, cj, ck, cl, en, eo, ep, N, aO, O, eq, cm, cn, co i
	var ap, q, aP, aQ, cp, er, aR, es, et, eu, cq, cr, ev, ew, ex, aS i
	var ey, P, Q, aT, R, ez, cs, ct, cu, aq, r, aU, aV, cv, eA, aW i
	var eB, eC, eD, cw, cx, eE, eF, eG, aX, eH, S, aY, T, eI, cy, cz i
	var cA, ar, s, aZ, a0, cB, eJ, a1, eK, eL, eM, cC, cD, eN, eO, eP i
	var a2, eQ, U, a3, V, eR, cE, cF, cG, as, t, a4, a5, cH, eS, a6 i
	var eT, eU, eV, cI, cJ, eW, eX, eY, a7, eZ, W, a8, X, e0, cK, cL i
	var cM, at, w, a9, ba, cN, e1, bb, e2, e3, e4, cO, cP, e5, e6, e7 i
	var bc, e8, cQ, e9, fa, cR, fb, fc, fd, bd, fe, x, cS, cT, ff, fg i
	var Y, be, Z, fh, cU, cV, cW, au, y, bf, bg, cX, fi, bh, fj, fk i
	var fl, cY, cZ, fm, fn, fo, l, aa, bi, ab, fp, c0, c1, c2, av, z i
	var bj, bk, c3, fq, bl, fr, fs, ft, c4, c5, fu, fv, fw, bm, ac, bn i
	var ad, fx, c6, c7, c8, aw, A, bo, bp, c9, fy, bq, fz, fA, fB, da i
	var db, fC, fD, fE, br, ae, bs, af, fF, dc, dd, de, ax, C, bt, bu i
	var df, fG, bv, fH, fI, fJ, dg, dh, fK, fL, fM, bw, ag, bx, ah, fN i
	var di, dj, dk, ay, D, by, bz, dl, fO, bA, fP, fQ, fR, dm, dn, fS i
	var fT, fU, bB, fV, fW, do, fX, bC, bD, dp, dq, dr, k, ds, ai, dt i
	var du, az, dv, aA, bE, bF, bG, fY, d, fZ, dw, f0, dx, f1, dy, f2 i
	var f3, f4, f5, dz, dA, e, f6, f7, f8, aB, f9, ga, dB, dC, dD, gb i
	var gc, gd, ge, dE, gf, bH, gg, gh, gi, gj, dF, dG, gk, gl, dH, dI i
	var dJ, gm, gn, gp, bI, gq, f, gr, gs, gt, bJ, gu, gv, gw, gx, bK i
	var gy, gz, gA, gB, bL, gC, gD, gE, gF, bM, gG, gH, gI, gJ, bN, gK i
	var gL, gM, gN, bO, gO, aj, dK, dL, gP, gQ, ak, bP, al, gR, dM, dN i
	var dO, aC, E, bQ, bR, dP, gS, bS, gT, gU, gV, dQ, dR, gW, gX, gY i
	var bT, bU, gZ, am, g0, g1, g2, g3, dS, dT, g4, bV, g5, g6, g7, g8 i
	var bW, dU, g9, bX, ha, hb, hc, bY, hd, aD i
	var bZ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, ed, er, eA, eJ, eS, e1, fi, fq, fy, fG, fO, gf, gi, gs, gw
	_, _, _, _, _, _, _, _, _ = gA, gE, gI, gM, gS, g1, g4, g7, hb
	dV = m.G0
	c = dV - 48
	m.G0 = c
	b0 = Fn3258(m, l1, 1010958)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if b0 == 0 {
		goto z
	}
	g = Fn3127(m, l1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b1 = c + 44
	if b1 == 0 {
		goto A
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4))) = dY
A:
	b2 = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = aE + -1
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 1))))
	if dZ&4 == b2 {
		goto B
	}
	b3 = *I(p.Add(a, v(u(F))+8))
	b4 = 0
	if b4 < b3 {
		goto C
	}
	b5 = b4
D:
	an = 0
	n = an
	aF = an
	aG = an
	b6 = an
E:
	if b5 == n {
		goto F
	}
	d0 = base.B2i32(G == n)
	if G == n {
		goto G
	}
	aH = b6
H:
	d1 = *I(p.Add(a, u(F)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1+aF)), 0, 4)))
	d3 = Fn1357(m, d2)
	a = m.M
	if G == n {
		goto I
	}
	b7 = 0
J:
	n = n + 1
	aF = aF + 4
	aG = (aH^-1)&32 + aG + b7
	b6 = aH
	goto E
d:
	m.G0 = c + 48
	return aD
t:
	du = -1
	if k == 0 {
		aD = du
		goto d
	}
	az = i(u(k+7) >> 3)
	if ds == 0 {
		goto K
	}
	if l2 == 0 {
		goto L
	}
	aA = az*3 + 44
e:
	bE = aA + 16
	if l0 == 0 {
		goto u
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if bF != 0 {
		d = bF
		goto M
	}
	bG = Fn3730(m, bE, 522781, 592)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if bG == 0 {
		aD = du
		goto d
	}
	*I(p.Add(a, u(l0))) = bG
	d = bG
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(ai)
	fZ = 0
	*H(p.Add(a, v(u(d))+6)) = h(fZ)
	*B(p.Add(a, v(u(d))+5)) = b(dt)
	*I(p.Add(a, v(u(d))+1)) = 2
	dw = 24
	f0 = i(u(k) >> (uint(dw) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(f0)
	dx = 16
	f1 = i(u(k) >> (uint(dx) % 32))
	*B(p.Add(a, v(u(d))+14)) = b(f1)
	dy = 8
	f2 = i(u(k) >> (uint(dy) % 32))
	*B(p.Add(a, v(u(d))+13)) = b(f2)
	f3 = i(u(ai) >> (uint(dw) % 32))
	*B(p.Add(a, v(u(d))+11)) = b(f3)
	f4 = i(u(ai) >> (uint(dx) % 32))
	*B(p.Add(a, v(u(d))+10)) = b(f4)
	f5 = i(u(ai) >> (uint(dy) % 32))
	*B(p.Add(a, v(u(d))+9)) = b(f5)
	if l2 != 0 {
		goto N
	}
	dz = 7
O:
	*B(p.Add(a, u(d))) = b(dz)
	dA = d + 16
	*I(p.Add(a, v(u(c))+12)) = dA
	if b0 == 0 {
		goto P
	}
	e = Fn3127(m, l1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	f8 = Fn1358(m, f7)
	a = m.M
	aB = base.I32_div_s(f8+7, i(8))
	f9 = *I(p.Add(a, v(u(e))+20))
	ga = Fn1358(m, f9)
	a = m.M
	dB = c + 44
	dC = c + 36
	dD = c + 40
	if dB == 0 {
		goto Q
	}
	gb = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4))) = gb
Q:
	if dC == 0 {
		goto R
	}
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4))) = gc
R:
	if dD == 0 {
		goto S
	}
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4))) = gd
S:
	ge = *I(p.Add(a, v(u(c))+36))
	dE = 1
	gf = Fn1378(m, ge, dA, 4, dE, dE)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = d + 20
	bH = c + 12
	gg = *I(p.Add(a, v(u(c))+44))
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	gi = Fn1382(m, gg, gh, aB)
	a = m.M
	gj = *I(p.Add(a, u(bH)))
	*I(p.Add(a, u(bH))) = gj + aB
	if l2 != 0 {
		goto v
	}
	dF = c + 32
	dG = c + 28
	if dF == 0 {
		goto T
	}
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 4))) = gk
T:
	if dG == 0 {
		goto U
	}
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 4))) = gl
U:
	dH = c + 20
	dI = c + 16
	dJ = c + 24
	if dH == 0 {
		goto V
	}
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 4))) = gm
V:
	if dI == 0 {
		goto W
	}
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4))) = gn
W:
	if dJ == 0 {
		goto X
	}
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 4))) = gp
X:
	bI = c + 12
	gq = *I(p.Add(a, v(u(c))+32))
	f = (ga + 15) >> 4
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	gs = Fn1382(m, gq, gr, f)
	a = m.M
	gt = *I(p.Add(a, u(bI)))
	*I(p.Add(a, u(bI))) = gt + f
	bJ = c + 12
	gu = *I(p.Add(a, v(u(c))+28))
	gv = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	gw = Fn1382(m, gu, gv, f)
	a = m.M
	gx = *I(p.Add(a, u(bJ)))
	*I(p.Add(a, u(bJ))) = gx + f
	bK = c + 12
	gy = *I(p.Add(a, v(u(c))+20))
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	gA = Fn1382(m, gy, gz, f)
	a = m.M
	gB = *I(p.Add(a, u(bK)))
	*I(p.Add(a, u(bK))) = gB + f
	bL = c + 12
	gC = *I(p.Add(a, v(u(c))+16))
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	gE = Fn1382(m, gC, gD, f)
	a = m.M
	gF = *I(p.Add(a, u(bL)))
	*I(p.Add(a, u(bL))) = gF + f
	bM = c + 12
	gG = *I(p.Add(a, v(u(c))+24))
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	gI = Fn1382(m, gG, gH, f)
	a = m.M
	gJ = *I(p.Add(a, u(bM)))
	*I(p.Add(a, u(bM))) = gJ + f
	bN = c + 12
	gK = *I(p.Add(a, v(u(c))+40))
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	gM = Fn1382(m, gK, gL, aB)
	a = m.M
	gN = *I(p.Add(a, u(bN)))
	*I(p.Add(a, u(bN))) = gN + aB
v:
	if bF == 0 {
		goto u
	}
	hd = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = hd + bE
u:
	aD = bE
	goto d
w:
	k = dq
	ds = 0
	ai = dr
	dt = 164
	goto t
x:
	dq = b9
	dr = dp
	goto w
Y:
	dp = 843141970
	goto x
z:
	fc = Fn3258(m, l1, 1010989)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 0 {
		goto Z
	}
	aD = -1
	goto d
a:
	return 0
y:
	Fn2571(m)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	Fn2573(m, 522781, 672, 539126)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cR = 0
	Fn2574(m, 9, 126, cR, cR)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	dq = 0
	dr = cQ
	goto w
f:
	if 32 < aI {
		cQ = b2
		goto y
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	b9 = Fn1358(m, d7)
	a = m.M
	d8 = *I(p.Add(a, v(u(g))+20))
	d9 = Fn1358(m, d8)
	a = m.M
	ea = base.I32_div_s(d9+7, i(8))
	if l2 != 0 {
		dp = 826364754
		goto x
	}
	ca = c + 40
	if ca == 0 {
		goto aa
	}
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4))) = eb
aa:
	K = *I(p.Add(a, v(u(c))+40))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = aJ + -1
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 1))))
	if ec&4 == 0 {
		goto ab
	}
	cb = *I(p.Add(a, v(u(K))+8))
	cc = 0
	if cc < cb {
		goto ac
	}
	cd = cc
ad:
	ao = 0
	o = ao
	aK = ao
	aL = ao
	ce = ao
ae:
	if cd == o {
		goto af
	}
	ed = base.B2i32(L == o)
	if L == o {
		goto ag
	}
	aM = ce
ah:
	ee = *I(p.Add(a, u(K)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee+aK)), 0, 4)))
	eg = Fn1357(m, ef)
	a = m.M
	if L == o {
		goto ai
	}
	cf = 0
aj:
	o = o + 1
	aK = aK + 4
	aL = (aM^-1)&32 + aL + cf
	ce = aM
	goto ae
B:
	if aE != 0 {
		goto ak
	}
	aI = 0
	goto f
C:
	b5 = b3
	goto D
F:
	if aE != 0 {
		goto al
	}
	b8 = 0
am:
	aI = b8
	goto f
G:
	aH = -1
	goto H
I:
	b7 = d3
	goto J
al:
	b8 = aG
	goto am
ak:
	d4 = *I(p.Add(a, u(F)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4+G<<2)), 0, 4)))
	d6 = Fn1357(m, d5)
	a = m.M
	aI = d6 + G<<5
	goto f
b:
	cQ = 843141970
	goto y
g:
	ek = base.I32_div_s(aN+7, i(8))
	if ea < ek {
		goto b
	}
	ch = c + 36
	ci = c + 32
	if ch == 0 {
		goto an
	}
	el = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4))) = el
an:
	if ci == 0 {
		goto ao
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4))) = em
ao:
	cj = c + 24
	ck = c + 20
	cl = c + 28
	if cj == 0 {
		goto ap
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4))) = en
ap:
	if ck == 0 {
		goto aq
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4))) = eo
aq:
	if cl == 0 {
		goto ar
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4))) = ep
ar:
	N = *I(p.Add(a, v(u(c))+28))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = aO + -1
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 1))))
	if eq&4 == 0 {
		goto as
	}
	cm = *I(p.Add(a, v(u(N))+8))
	cn = 0
	if cn < cm {
		goto at
	}
	co = cn
au:
	ap = 0
	q = ap
	aP = ap
	aQ = ap
	cp = ap
av:
	if co == q {
		goto aw
	}
	er = base.B2i32(O == q)
	if O == q {
		goto ax
	}
	aR = cp
ay:
	es = *I(p.Add(a, u(N)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es+aP)), 0, 4)))
	eu = Fn1357(m, et)
	a = m.M
	if O == q {
		goto az
	}
	cq = 0
aA:
	q = q + 1
	aP = aP + 4
	aQ = (aR^-1)&32 + aQ + cq
	cp = aR
	goto av
ab:
	if aJ != 0 {
		goto aB
	}
	aN = 0
	goto g
ac:
	cd = cb
	goto ad
af:
	if aJ != 0 {
		goto aC
	}
	cg = 0
aD:
	aN = cg
	goto g
ag:
	aM = -1
	goto ah
ai:
	cf = eg
	goto aj
aC:
	cg = aL
	goto aD
aB:
	eh = *I(p.Add(a, u(K)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh+L<<2)), 0, 4)))
	ej = Fn1357(m, ei)
	a = m.M
	aN = ej + L<<5
	goto g
h:
	ey = base.I32_div_s(aS+7, i(8))
	P = (b9 + 15) >> 4
	if P < ey {
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+36))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = aT + -1
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 1))))
	if ez&4 == 0 {
		goto aE
	}
	cs = *I(p.Add(a, v(u(Q))+8))
	ct = 0
	if ct < cs {
		goto aF
	}
	cu = ct
aG:
	aq = 0
	r = aq
	aU = aq
	aV = aq
	cv = aq
aH:
	if cu == r {
		goto aI
	}
	eA = base.B2i32(R == r)
	if R == r {
		goto aJ
	}
	aW = cv
aK:
	eB = *I(p.Add(a, u(Q)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB+aU)), 0, 4)))
	eD = Fn1357(m, eC)
	a = m.M
	if R == r {
		goto aL
	}
	cw = 0
aM:
	r = r + 1
	aU = aU + 4
	aV = (aW^-1)&32 + aV + cw
	cv = aW
	goto aH
as:
	if aO != 0 {
		goto aN
	}
	aS = 0
	goto h
at:
	co = cm
	goto au
aw:
	if aO != 0 {
		goto aO
	}
	cr = 0
aP:
	aS = cr
	goto h
ax:
	aR = -1
	goto ay
az:
	cq = eu
	goto aA
aO:
	cr = aQ
	goto aP
aN:
	ev = *I(p.Add(a, u(N)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev+O<<2)), 0, 4)))
	ex = Fn1357(m, ew)
	a = m.M
	aS = ex + O<<5
	goto h
i:
	eH = base.I32_div_s(aX+7, i(8))
	if P < eH {
		goto b
	}
	S = *I(p.Add(a, v(u(c))+32))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	T = aY + -1
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 1))))
	if eI&4 == 0 {
		goto aQ
	}
	cy = *I(p.Add(a, v(u(S))+8))
	cz = 0
	if cz < cy {
		goto aR
	}
	cA = cz
aS:
	ar = 0
	s = ar
	aZ = ar
	a0 = ar
	cB = ar
aT:
	if cA == s {
		goto aU
	}
	eJ = base.B2i32(T == s)
	if T == s {
		goto aV
	}
	a1 = cB
aW:
	eK = *I(p.Add(a, u(S)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eK+aZ)), 0, 4)))
	eM = Fn1357(m, eL)
	a = m.M
	if T == s {
		goto aX
	}
	cC = 0
aY:
	s = s + 1
	aZ = aZ + 4
	a0 = (a1^-1)&32 + a0 + cC
	cB = a1
	goto aT
aE:
	if aT != 0 {
		goto aZ
	}
	aX = 0
	goto i
aF:
	cu = cs
	goto aG
aI:
	if aT != 0 {
		goto a0
	}
	cx = 0
a1:
	aX = cx
	goto i
aJ:
	aW = -1
	goto aK
aL:
	cw = eD
	goto aM
a0:
	cx = aV
	goto a1
aZ:
	eE = *I(p.Add(a, u(Q)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE+R<<2)), 0, 4)))
	eG = Fn1357(m, eF)
	a = m.M
	aX = eG + R<<5
	goto i
j:
	eQ = base.I32_div_s(a2+7, i(8))
	if P < eQ {
		goto b
	}
	U = *I(p.Add(a, v(u(c))+24))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	V = a3 + -1
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 1))))
	if eR&4 == 0 {
		goto a2
	}
	cE = *I(p.Add(a, v(u(U))+8))
	cF = 0
	if cF < cE {
		goto a3
	}
	cG = cF
a4:
	as = 0
	t = as
	a4 = as
	a5 = as
	cH = as
a5:
	if cG == t {
		goto a6
	}
	eS = base.B2i32(V == t)
	if V == t {
		goto a7
	}
	a6 = cH
a8:
	eT = *I(p.Add(a, u(U)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT+a4)), 0, 4)))
	eV = Fn1357(m, eU)
	a = m.M
	if V == t {
		goto a9
	}
	cI = 0
ba:
	t = t + 1
	a4 = a4 + 4
	a5 = (a6^-1)&32 + a5 + cI
	cH = a6
	goto a5
aQ:
	if aY != 0 {
		goto bb
	}
	a2 = 0
	goto j
aR:
	cA = cy
	goto aS
aU:
	if aY != 0 {
		goto bc
	}
	cD = 0
bd:
	a2 = cD
	goto j
aV:
	a1 = -1
	goto aW
aX:
	cC = eM
	goto aY
bc:
	cD = a0
	goto bd
bb:
	eN = *I(p.Add(a, u(S)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(eN+T<<2)), 0, 4)))
	eP = Fn1357(m, eO)
	a = m.M
	a2 = eP + T<<5
	goto j
k:
	eZ = base.I32_div_s(a7+7, i(8))
	if P < eZ {
		goto b
	}
	W = *I(p.Add(a, v(u(c))+20))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = a8 + -1
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 1))))
	if e0&4 == 0 {
		goto be
	}
	cK = *I(p.Add(a, v(u(W))+8))
	cL = 0
	if cL < cK {
		goto bf
	}
	cM = cL
bg:
	at = 0
	w = at
	a9 = at
	ba = at
	cN = at
bh:
	if cM == w {
		goto bi
	}
	e1 = base.B2i32(X == w)
	if X == w {
		goto bj
	}
	bb = cN
bk:
	e2 = *I(p.Add(a, u(W)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(e2+a9)), 0, 4)))
	e4 = Fn1357(m, e3)
	a = m.M
	if X == w {
		goto bl
	}
	cO = 0
bm:
	w = w + 1
	a9 = a9 + 4
	ba = (bb^-1)&32 + ba + cO
	cN = bb
	goto bh
a2:
	if a3 != 0 {
		goto bn
	}
	a7 = 0
	goto k
a3:
	cG = cE
	goto a4
a6:
	if a3 != 0 {
		goto bo
	}
	cJ = 0
bp:
	a7 = cJ
	goto k
a7:
	a6 = -1
	goto a8
a9:
	cI = eV
	goto ba
bo:
	cJ = a5
	goto bp
bn:
	eW = *I(p.Add(a, u(U)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW+V<<2)), 0, 4)))
	eY = Fn1357(m, eX)
	a = m.M
	a7 = eY + V<<5
	goto k
l:
	e8 = base.I32_div_s(bc+7, i(8))
	if e8 <= P {
		goto Y
	}
	goto b
be:
	if a8 != 0 {
		goto bq
	}
	bc = 0
	goto l
bf:
	cM = cK
	goto bg
bi:
	if a8 != 0 {
		goto br
	}
	cP = 0
bs:
	bc = cP
	goto l
bj:
	bb = -1
	goto bk
bl:
	cO = e4
	goto bm
br:
	cP = ba
	goto bs
bq:
	e5 = *I(p.Add(a, u(W)))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e5+X<<2)), 0, 4)))
	e7 = Fn1357(m, e6)
	a = m.M
	bc = e7 + X<<5
	goto l
Z:
	bd = Fn3241(m, l1)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = x
	*I(p.Add(a, v(u(c))+40)) = x
	*I(p.Add(a, v(u(c))+36)) = x
	*I(p.Add(a, v(u(c))+32)) = x
	*I(p.Add(a, v(u(c))+28)) = x
	Fn3414(m, bd+8, c+44, c+40, c+36)
	a = m.M
	cS = c + 32
	cT = c + 28
	if cS == 0 {
		goto bt
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4))) = ff
bt:
	if cT == 0 {
		goto bu
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4))) = fg
bu:
	Y = *I(p.Add(a, v(u(c))+44))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	Z = be + -1
	fh = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 1))))
	if fh&4 == 0 {
		goto bv
	}
	cU = *I(p.Add(a, v(u(Y))+8))
	cV = 0
	if cV < cU {
		goto bw
	}
	cW = cV
bx:
	au = 0
	y = au
	bf = au
	bg = au
	cX = au
by:
	if cW == y {
		goto bz
	}
	fi = base.B2i32(Z == y)
	if Z == y {
		goto bA
	}
	bh = cX
bB:
	fj = *I(p.Add(a, u(Y)))
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(fj+bf)), 0, 4)))
	fl = Fn1357(m, fk)
	a = m.M
	if Z == y {
		goto bC
	}
	cY = 0
bD:
	y = y + 1
	bf = bf + 4
	bg = (bh^-1)&32 + bg + cY
	cX = bh
	goto by
m:
	k = bC
	ds = 1
	ai = bD
	dt = 34
	goto t
c:
	Fn2571(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn2573(m, 522781, 723, 539592)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	do = 0
	Fn2574(m, 9, 126, do, do)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bC = 0
	bD = x
	goto m
n:
	if l&7 != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+40))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = bi + -1
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 1))))
	if fp&4 == 0 {
		goto bE
	}
	c0 = *I(p.Add(a, v(u(aa))+8))
	c1 = 0
	if c1 < c0 {
		goto bF
	}
	c2 = c1
bG:
	av = 0
	z = av
	bj = av
	bk = av
	c3 = av
bH:
	if c2 == z {
		goto bI
	}
	fq = base.B2i32(ab == z)
	if ab == z {
		goto bJ
	}
	bl = c3
bK:
	fr = *I(p.Add(a, u(aa)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr+bj)), 0, 4)))
	ft = Fn1357(m, fs)
	a = m.M
	if ab == z {
		goto bL
	}
	c4 = 0
bM:
	z = z + 1
	bj = bj + 4
	bk = (bl^-1)&32 + bk + c4
	c3 = bl
	goto bH
bv:
	if be != 0 {
		goto bN
	}
	l = 0
	goto n
bw:
	cW = cU
	goto bx
bz:
	if be != 0 {
		goto bO
	}
	cZ = 0
bP:
	l = cZ
	goto n
bA:
	bh = -1
	goto bB
bC:
	cY = fl
	goto bD
bO:
	cZ = bg
	goto bP
bN:
	fm = *I(p.Add(a, u(Y)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(fm+Z<<2)), 0, 4)))
	fo = Fn1357(m, fn)
	a = m.M
	l = fo + Z<<5
	goto n
o:
	if bm != 160 {
		goto c
	}
	ac = *I(p.Add(a, v(u(c))+36))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = bn + -1
	fx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 1))))
	if fx&4 == 0 {
		goto bQ
	}
	c6 = *I(p.Add(a, v(u(ac))+8))
	c7 = 0
	if c7 < c6 {
		goto bR
	}
	c8 = c7
bS:
	aw = 0
	A = aw
	bo = aw
	bp = aw
	c9 = aw
bT:
	if c8 == A {
		goto bU
	}
	fy = base.B2i32(ad == A)
	if ad == A {
		goto bV
	}
	bq = c9
bW:
	fz = *I(p.Add(a, u(ac)))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(fz+bo)), 0, 4)))
	fB = Fn1357(m, fA)
	a = m.M
	if ad == A {
		goto bX
	}
	da = 0
bY:
	A = A + 1
	bo = bo + 4
	bp = (bq^-1)&32 + bp + da
	c9 = bq
	goto bT
bE:
	if bi != 0 {
		goto bZ
	}
	bm = 0
	goto o
bF:
	c2 = c0
	goto bG
bI:
	if bi != 0 {
		goto b0
	}
	c5 = 0
b1:
	bm = c5
	goto o
bJ:
	bl = -1
	goto bK
bL:
	c4 = ft
	goto bM
b0:
	c5 = bk
	goto b1
bZ:
	fu = *I(p.Add(a, u(aa)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(fu+ab<<2)), 0, 4)))
	fw = Fn1357(m, fv)
	a = m.M
	bm = fw + ab<<5
	goto o
p:
	if l < br {
		goto c
	}
	if l2 == 0 {
		goto b2
	}
	ae = *I(p.Add(a, v(u(c))+32))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	af = bs + -1
	fF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 1))))
	if fF&4 == 0 {
		goto b3
	}
	dc = *I(p.Add(a, v(u(ae))+8))
	dd = 0
	if dd < dc {
		goto b4
	}
	de = dd
b5:
	ax = 0
	C = ax
	bt = ax
	bu = ax
	df = ax
b6:
	if de == C {
		goto b7
	}
	fG = base.B2i32(af == C)
	if af == C {
		goto b8
	}
	bv = df
b9:
	fH = *I(p.Add(a, u(ae)))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(fH+bt)), 0, 4)))
	fJ = Fn1357(m, fI)
	a = m.M
	if af == C {
		goto ca
	}
	dg = 0
cb:
	C = C + 1
	bt = bt + 4
	bu = (bv^-1)&32 + bu + dg
	df = bv
	goto b6
bQ:
	if bn != 0 {
		goto cc
	}
	br = 0
	goto p
bR:
	c8 = c6
	goto bS
bU:
	if bn != 0 {
		goto cd
	}
	db = 0
ce:
	br = db
	goto p
bV:
	bq = -1
	goto bW
bX:
	da = fB
	goto bY
cd:
	db = bp
	goto ce
cc:
	fC = *I(p.Add(a, u(ac)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(fC+ad<<2)), 0, 4)))
	fE = Fn1357(m, fD)
	a = m.M
	br = fE + ad<<5
	goto p
b2:
	ag = *I(p.Add(a, v(u(c))+28))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = bx + -1
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 1))))
	if fN&4 == 0 {
		goto cf
	}
	di = *I(p.Add(a, v(u(ag))+8))
	dj = 0
	if dj < di {
		goto cg
	}
	dk = dj
ch:
	ay = 0
	D = ay
	by = ay
	bz = ay
	dl = ay
ci:
	if dk == D {
		goto cj
	}
	fO = base.B2i32(ah == D)
	if ah == D {
		goto ck
	}
	bA = dl
cl:
	fP = *I(p.Add(a, u(ag)))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(fP+by)), 0, 4)))
	fR = Fn1357(m, fQ)
	a = m.M
	if ah == D {
		goto cm
	}
	dm = 0
cn:
	D = D + 1
	by = by + 4
	bz = (bA^-1)&32 + bz + dm
	dl = bA
	goto ci
q:
	if l < bw {
		goto c
	}
	bC = l
	bD = 827544388
	goto m
b3:
	if bs != 0 {
		goto co
	}
	bw = 0
	goto q
b4:
	de = dc
	goto b5
b7:
	if bs != 0 {
		goto cp
	}
	dh = 0
cq:
	bw = dh
	goto q
b8:
	bv = -1
	goto b9
ca:
	dg = fJ
	goto cb
cp:
	dh = bu
	goto cq
co:
	fK = *I(p.Add(a, u(ae)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(fK+af<<2)), 0, 4)))
	fM = Fn1357(m, fL)
	a = m.M
	bw = fM + af<<5
	goto q
r:
	if 161 <= bB {
		goto c
	}
	bC = l
	bD = 844321604
	goto m
cf:
	if bx != 0 {
		goto cr
	}
	bB = 0
	goto r
cg:
	dk = di
	goto ch
cj:
	if bx != 0 {
		goto cs
	}
	dn = 0
ct:
	bB = dn
	goto r
ck:
	bA = -1
	goto cl
cm:
	dm = fR
	goto cn
cs:
	dn = bz
	goto ct
cr:
	fS = *I(p.Add(a, u(ag)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(fS+ah<<2)), 0, 4)))
	fU = Fn1357(m, fT)
	a = m.M
	bB = fU + ah<<5
	goto r
K:
	if l2 == 0 {
		goto cu
	}
	aA = az + 4
	goto e
L:
	aA = az<<1 + 64
	goto e
cu:
	dv = 4
	aA = az<<1 + i(u(k+15)>>(uint(dv)%32))*5 + dv
	goto e
N:
	dz = 6
	goto O
P:
	bO = Fn3241(m, l1)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	aj = 0
	*I(p.Add(a, v(u(c))+44)) = aj
	*I(p.Add(a, v(u(c))+40)) = aj
	*I(p.Add(a, v(u(c))+36)) = aj
	*I(p.Add(a, v(u(c))+32)) = aj
	*I(p.Add(a, v(u(c))+28)) = aj
	Fn3414(m, bO+8, c+44, c+40, c+36)
	a = m.M
	dK = c + 32
	dL = c + 28
	if dK == 0 {
		goto cv
	}
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4))) = gP
cv:
	if dL == 0 {
		goto cw
	}
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 4))) = gQ
cw:
	ak = *I(p.Add(a, v(u(c))+44))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	al = bP + -1
	gR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 1))))
	if gR&4 == 0 {
		goto cx
	}
	dM = *I(p.Add(a, v(u(ak))+8))
	dN = 0
	if dN < dM {
		goto cy
	}
	dO = dN
cz:
	aC = 0
	E = aC
	bQ = aC
	bR = aC
	dP = aC
cA:
	if dO == E {
		goto cB
	}
	gS = base.B2i32(al == E)
	if al == E {
		goto cC
	}
	bS = dP
cD:
	gT = *I(p.Add(a, u(ak)))
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(gT+bQ)), 0, 4)))
	gV = Fn1357(m, gU)
	a = m.M
	if al == E {
		goto cE
	}
	dQ = 0
cF:
	E = E + 1
	bQ = bQ + 4
	bR = (bS^-1)&32 + bR + dQ
	dP = bS
	goto cA
s:
	bU = c + 12
	gZ = *I(p.Add(a, v(u(c))+44))
	am = base.I32_div_s(bT+7, i(8))
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	g1 = Fn1382(m, gZ, g0, am)
	a = m.M
	g2 = *I(p.Add(a, u(bU)))
	*I(p.Add(a, u(bU))) = g2 + am
	g3 = *I(p.Add(a, v(u(c))+40))
	dS = *I(p.Add(a, v(u(c))+12))
	dT = 1
	g4 = Fn1378(m, g3, dS, 20, dT, dT)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = dS + 20
	bV = c + 12
	g5 = *I(p.Add(a, v(u(c))+36))
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	g7 = Fn1382(m, g5, g6, am)
	a = m.M
	g8 = *I(p.Add(a, u(bV)))
	*I(p.Add(a, u(bV))) = g8 + am
	bW = c + 12
	if l2 != 0 {
		goto cG
	}
	dU = c + 28
cH:
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4)))
	if l2 != 0 {
		goto cI
	}
	bX = 20
cJ:
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	hb = Fn1382(m, g9, ha, bX)
	a = m.M
	hc = *I(p.Add(a, u(bW)))
	*I(p.Add(a, u(bW))) = hc + bX
	bY = *I(p.Add(a, v(u(c))+12))
	bZ = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8))) = bZ
	*J(p.Add(a, base.MemoryEA(m, v(u(bY+8)), 0, 8))) = bZ
	*J(p.Add(a, base.MemoryEA(m, v(u(bY+16)), 0, 8))) = bZ
	goto v
cx:
	if bP != 0 {
		goto cK
	}
	bT = 0
	goto s
cy:
	dO = dM
	goto cz
cB:
	if bP != 0 {
		goto cL
	}
	dR = 0
cM:
	bT = dR
	goto s
cC:
	bS = -1
	goto cD
cE:
	dQ = gV
	goto cF
cL:
	dR = bR
	goto cM
cK:
	gW = *I(p.Add(a, u(ak)))
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(gW+al<<2)), 0, 4)))
	gY = Fn1357(m, gX)
	a = m.M
	bT = gY + al<<5
	goto s
cG:
	dU = c + 32
	goto cH
cI:
	bX = am
	goto cJ
}
func Fn8304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ar, e, as, O, at, au, av, P, aw, Q, b, ax, ay, az, aA, aB i
	var aC, R, s, t, f, S, aD, aE, aF, aG, aH, aI, A, aJ, T, c i
	var B, C, V, aK, aL, aM, aN, aO, aP, D, aQ, E, g, aR, aS, aT i
	var aU, aV, W, X, aW, aX, aY, x, aZ, Y, a0, a1, a2, a3, a4, Z i
	var aa, ab, a5, a6, a7, a8, a9, ba, bb, bc, bd, w, be, bf, bg, bh i
	var bi, n, o, ac, bj, bk, bl, bm, bn, bo, F, bp, ad, d, G, H i
	var ae, bq, br, bs, bt, bu, bv, J, bw, K, y, af, bx, by, bz, bA i
	var bB, bC, ag, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, bM, bN i
	var bO, bP, bQ, bR, aj, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ak, b1 i
	var b2, b3, b4, b5, al, h, k, q, b6, z, l, r, am, b7, b8, b9 i
	var ca, cb, cc, L, cd, an, N, ao, ap, ce, cf, cg, ch, ci, cj, aq i
	var ck i
	var cl j
	_, _, _, _, _ = as, az, aB, bK, b4
	ar = m.G0
	e = ar - 16
	m.G0 = e
	as = Fn8422(m, e, l3+28)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 17640408
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if at == -1 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = e + 4
	*I(p.Add(a, v(u(e))+8)) = e + 12
	Fn7918(m, 17640408, e+8, 3642)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
l:
	av = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	P = av + -1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, v(u(O))+8))
	if u((aw-Q)>>2) <= u(P) {
		goto m
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(Q+P<<2)), 0, 4)))
	if b != 0 {
		goto n
	}
m:
	Fn8163(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = Fn8423(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = R
	if l6 == l7 {
		l = l1
		r = l2
		goto c
	}
	s = l1
	t = l2
	f = l6
o:
	if s != 0 {
		goto p
	}
	c = 0
	B = 1
q:
	if t != 0 {
		goto r
	}
	C = 0
	if B == C {
		g = C
		goto f
	}
	z = C
d:
	*I(p.Add(a, u(l4))) = 4
	l = c
	r = z
c:
	if l != 0 {
		goto s
	}
	N = 1
	ao = R
t:
	if r != 0 {
		goto u
	}
	if N != 0 {
		goto g
	}
h:
	m.G0 = e + 16
	return ao
e:
	ay = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	az = Fn8423(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
a:
	return 0
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if S != aD {
		goto v
	}
	aE = *I(p.Add(a, u(s)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 36, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = aG
w:
	aJ = base.B2i32(A == -1)
	if A == -1 {
		goto x
	}
	T = s
y:
	c = T
	B = aJ
	goto q
v:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	A = aI
	goto w
x:
	T = 0
	goto y
f:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 52, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i) i)(m, b, aR, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 37 {
		goto z
	}
	W = f + 4
	if W == l7 {
		z = g
		goto d
	}
	X = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aX = *I(p.Add(a, u(b)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	x = m.T0[aY].(func(*base.Module, i, i, i) i)(m, b, aW, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if x == 69 {
		goto i
	}
	if x&255 == 48 {
		goto i
	}
	Z = X
	aa = 4
	ab = x
A:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 36, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, c, g, l3, l4, l5, ab, Z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = a7
	k = g
	q = f + aa + 4
b:
	if q == l7 {
		l = h
		r = k
		goto c
	}
	b6 = *I(p.Add(a, u(l4)))
	if b6 == 0 {
		s = h
		t = k
		f = q
		goto o
	}
	l = h
	r = k
	goto c
r:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if V != aK {
		goto B
	}
	aL = *I(p.Add(a, u(t)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 36, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, t)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	D = aN
C:
	aQ = base.B2i32(D == -1)
	if D == -1 {
		goto D
	}
	E = t
E:
	if B^aQ == 0 {
		z = E
		goto d
	}
	g = E
	goto f
B:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	D = aP
	goto C
D:
	E = 0
	goto E
z:
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, u(b)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 12, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i, i) i)(m, b, 1, a9)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto F
	}
	w = f + 4
G:
	if w == l7 {
		goto H
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bf = *I(p.Add(a, u(b)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i) i)(m, b, 1, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		w = w + 4
		goto G
	}
H:
	n = c
	o = g
j:
	if n != 0 {
		goto I
	}
	d = 0
	G = 1
J:
	if o != 0 {
		goto K
	}
	H = 0
	if G == H {
		y = H
		goto k
	}
	h = d
	k = H
	q = w
	goto b
i:
	Y = f + 8
	if Y == l7 {
		z = g
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a1 = *I(p.Add(a, u(b)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 52, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, b, a0, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = x
	aa = 8
	ab = a3
	goto A
F:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if ai != bM {
		goto L
	}
	bN = *I(p.Add(a, u(c)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 36, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aj = bP
M:
	bS = *I(p.Add(a, u(b)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 28, 4)))
	bU = m.T0[bT].(func(*base.Module, i, i) i)(m, b, aj)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, u(f)))
	bX = *I(p.Add(a, u(b)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 28, 4)))
	bZ = m.T0[bY].(func(*base.Module, i, i) i)(m, b, bW)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bU != bZ {
		goto N
	}
	ak = *I(p.Add(a, v(u(c))+12))
	b1 = *I(p.Add(a, v(u(c))+16))
	if ak != b1 {
		goto O
	}
	b2 = *I(p.Add(a, u(c)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 40, 4)))
	b4 = m.T0[b3].(func(*base.Module, i) i)(m, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	h = c
	k = g
	q = f + 4
	goto b
I:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if ac != bj {
		goto P
	}
	bk = *I(p.Add(a, u(n)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 36, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, n)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	F = bm
Q:
	bp = base.B2i32(F == -1)
	if F == -1 {
		goto R
	}
	ad = n
S:
	d = ad
	G = bp
	goto J
P:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	F = bo
	goto Q
R:
	ad = 0
	goto S
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if af != bx {
		goto T
	}
	by = *I(p.Add(a, u(d)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 36, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ag = bA
U:
	bD = *I(p.Add(a, u(b)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 12, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, b, 1, ag)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		h = d
		k = y
		q = w
		goto b
	}
	ah = *I(p.Add(a, v(u(d))+12))
	bH = *I(p.Add(a, v(u(d))+16))
	if ah != bH {
		goto V
	}
	bI = *I(p.Add(a, u(d)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 40, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	n = d
	o = y
	goto j
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ae != bq {
		goto W
	}
	br = *I(p.Add(a, u(o)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 36, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, o)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = bt
X:
	bw = base.B2i32(J == -1)
	if J == -1 {
		goto Y
	}
	K = o
Z:
	if G == bw {
		h = d
		k = K
		q = w
		goto b
	}
	y = K
	goto k
W:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	J = bv
	goto X
Y:
	K = 0
	goto Z
T:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = bC
	goto U
V:
	*I(p.Add(a, v(u(d))+12)) = ah + 4
	n = d
	o = y
	goto j
L:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = bR
	goto M
N:
	*I(p.Add(a, u(l4))) = 4
	h = c
	k = g
	q = f
	goto b
O:
	al = 4
	*I(p.Add(a, v(u(c))+12)) = ak + al
	h = c
	k = g
	q = f + al
	goto b
s:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if am != b7 {
		goto aa
	}
	b8 = *I(p.Add(a, u(l)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 36, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, l)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	L = ca
ab:
	cd = base.B2i32(L == -1)
	if L == -1 {
		goto ac
	}
	an = l
ad:
	N = cd
	ao = an
	goto t
aa:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	L = cc
	goto ab
ac:
	an = 0
	goto ad
g:
	ck = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = ck | 2
	goto h
u:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if ap != ce {
		goto ae
	}
	cf = *I(p.Add(a, u(r)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 36, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, r)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aq = ch
af:
	if N^base.B2i32(aq == -1) != 0 {
		goto h
	}
	goto g
ae:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = cj
	goto af
}
func Fn8527(m *base.Module) {
	a := m.M
	var y, z, A, C, D, E, F, G, K, L, c, N, O, P, Q, R i
	var T, U, d, V, W, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag i
	var ah, ai, f, aj, ak, al, am, an, ao, w, ap, aq, ar, as, at, g i
	var au, av, aw, ax, ay, az, aA, x, aB, aC, aD, aE, aF, l, aG, aH i
	var aI, aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR, aS, aT, o, aU, aV i
	var aW, aX, aY, aZ, a0, q, a1, a2, a3, a4, a5, a6, a7, r, a8, a9 i
	var ba, bb, bc, bd, be, s, bf, bg, bh, bi, bj, bk, bl, t, bm, bn i
	var bo i
	var bp j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C, G, R, Z, ag, am, ar, ay, aD, aK, aR, aY, a5, bc, bj
	y = base.AtomicLoad32_8u(m, i(0), i(17640808))
	if y&1 != 0 {
		goto b
	}
	z = Fn8947(m, 17640808)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	C = Fn9255(m, 3645, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn8949(m, 17640808)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640651, 1))))
	if -1 < F {
		goto c
	}
	G = 0
	*I(p.Add(a, k[1])) = 6
	K = *I(p.Add(a, k[2]))
	c = K
d:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(N)
	O = i(*H(p.Add(a, k[3])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 2))) = h(O)
	P = *I(p.Add(a, k[4]))
	*I(p.Add(a, u(c))) = P
	Q = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640663, 1))))
	if -1 < Q {
		goto e
	}
	R = 0
	*I(p.Add(a, k[6])) = 6
	T = *I(p.Add(a, k[7]))
	d = T
f:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(V)
	W = i(*H(p.Add(a, k[8])))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 2))) = h(W)
	X = *I(p.Add(a, k[9]))
	*I(p.Add(a, u(d))) = X
	Y = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640675, 1))))
	if -1 < Y {
		goto g
	}
	Z = 0
	*I(p.Add(a, k[11])) = 7
	aa = *I(p.Add(a, k[12]))
	e = aa
h:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(ac)
	ad = *I(p.Add(a, k[13]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 4))) = ad
	ae = *I(p.Add(a, k[14]))
	*I(p.Add(a, u(e))) = ae
	af = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640687, 1))))
	if -1 < af {
		goto i
	}
	ag = 0
	*I(p.Add(a, k[16])) = 9
	ah = *I(p.Add(a, k[17]))
	f = ah
j:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(aj)
	ak = i(*B(p.Add(a, k[18])))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 1))) = b(ak)
	bp = *J(p.Add(a, k[19]))
	*J(p.Add(a, u(f))) = bp
	al = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640699, 1))))
	if -1 < al {
		goto k
	}
	am = 0
	*I(p.Add(a, k[21])) = 8
	an = *I(p.Add(a, k[22]))
	w = an
l:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(ap)
	*J(p.Add(a, u(w))) = 8746382398334527572
	aq = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640711, 1))))
	if -1 < aq {
		goto m
	}
	ar = 0
	*I(p.Add(a, k[24])) = 6
	as = *I(p.Add(a, k[25]))
	g = as
n:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(au)
	av = i(*H(p.Add(a, k[26])))
	*H(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 2))) = h(av)
	aw = *I(p.Add(a, k[27]))
	*I(p.Add(a, u(g))) = aw
	ax = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640723, 1))))
	if -1 < ax {
		goto o
	}
	ay = 0
	*I(p.Add(a, k[29])) = 8
	az = *I(p.Add(a, k[30]))
	x = az
p:
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(aB)
	*J(p.Add(a, u(x))) = 8746382394089824595
	aC = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640735, 1))))
	if -1 < aC {
		goto q
	}
	aD = 0
	*I(p.Add(a, k[32])) = 3
	aE = *I(p.Add(a, k[33]))
	l = aE
r:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))) = b(aG)
	aH = i(*B(p.Add(a, k[34])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+2)), 0, 1))) = b(aH)
	aI = i(*H(p.Add(a, k[35])))
	*H(p.Add(a, u(l))) = h(aI)
	aJ = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640747, 1))))
	if -1 < aJ {
		goto s
	}
	aK = 0
	*I(p.Add(a, k[37])) = 3
	aL = *I(p.Add(a, k[38]))
	n = aL
t:
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))) = b(aN)
	aO = i(*B(p.Add(a, k[39])))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 1))) = b(aO)
	aP = i(*H(p.Add(a, k[40])))
	*H(p.Add(a, u(n))) = h(aP)
	aQ = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640759, 1))))
	if -1 < aQ {
		goto u
	}
	aR = 0
	*I(p.Add(a, k[42])) = 3
	aS = *I(p.Add(a, k[43]))
	o = aS
v:
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))) = b(aU)
	aV = i(*B(p.Add(a, k[44])))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))) = b(aV)
	aW = i(*H(p.Add(a, k[45])))
	*H(p.Add(a, u(o))) = h(aW)
	aX = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640771, 1))))
	if -1 < aX {
		goto w
	}
	aY = 0
	*I(p.Add(a, k[47])) = 3
	aZ = *I(p.Add(a, k[48]))
	q = aZ
x:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))) = b(a1)
	a2 = i(*B(p.Add(a, k[49])))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+2)), 0, 1))) = b(a2)
	a3 = i(*H(p.Add(a, k[50])))
	*H(p.Add(a, u(q))) = h(a3)
	a4 = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640783, 1))))
	if -1 < a4 {
		goto y
	}
	a5 = 0
	*I(p.Add(a, k[52])) = 3
	a6 = *I(p.Add(a, k[53]))
	r = a6
z:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))) = b(a8)
	a9 = i(*B(p.Add(a, k[54])))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+2)), 0, 1))) = b(a9)
	ba = i(*H(p.Add(a, k[55])))
	*H(p.Add(a, u(r))) = h(ba)
	bb = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640795, 1))))
	if -1 < bb {
		goto A
	}
	bc = 0
	*I(p.Add(a, k[57])) = 3
	bd = *I(p.Add(a, k[58]))
	s = bd
B:
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 1))) = b(bf)
	bg = i(*B(p.Add(a, k[59])))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+2)), 0, 1))) = b(bg)
	bh = i(*H(p.Add(a, k[60])))
	*H(p.Add(a, u(s))) = h(bh)
	bi = i(*S(p.Add(a, base.MemoryEA(m, 0, 17640807, 1))))
	if -1 < bi {
		goto C
	}
	bj = 0
	*I(p.Add(a, k[62])) = 3
	bk = *I(p.Add(a, k[63]))
	t = bk
D:
	bm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(bm)
	bn = i(*B(p.Add(a, k[64])))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+2)), 0, 1))) = b(bn)
	bo = i(*H(p.Add(a, k[65])))
	*H(p.Add(a, u(t))) = h(bo)
	return
a:
	return
c:
	L = 6
	*B(p.Add(a, k[0])) = b(L)
	c = 17640640
	goto d
e:
	U = 6
	*B(p.Add(a, k[5])) = b(U)
	d = 17640652
	goto f
g:
	ab = 7
	*B(p.Add(a, k[10])) = b(ab)
	e = 17640664
	goto h
i:
	ai = 9
	*B(p.Add(a, k[15])) = b(ai)
	f = 17640676
	goto j
k:
	ao = 8
	*B(p.Add(a, k[20])) = b(ao)
	w = 17640688
	goto l
m:
	at = 6
	*B(p.Add(a, k[23])) = b(at)
	g = 17640700
	goto n
o:
	aA = 8
	*B(p.Add(a, k[28])) = b(aA)
	x = 17640712
	goto p
q:
	aF = 3
	*B(p.Add(a, k[31])) = b(aF)
	l = 17640724
	goto r
s:
	aM = 3
	*B(p.Add(a, k[36])) = b(aM)
	n = 17640736
	goto t
u:
	aT = 3
	*B(p.Add(a, k[41])) = b(aT)
	o = 17640748
	goto v
w:
	a0 = 3
	*B(p.Add(a, k[46])) = b(a0)
	q = 17640760
	goto x
y:
	a7 = 3
	*B(p.Add(a, k[51])) = b(a7)
	r = 17640772
	goto z
A:
	be = 3
	*B(p.Add(a, k[56])) = b(be)
	s = 17640784
	goto B
C:
	bl = 3
	*B(p.Add(a, k[61])) = b(bl)
	t = 17640796
	goto D
}
func Fn11679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ag, c, f, ah, q, ai, aj, ak, r, al, s, am, an, t, ao i
	var ap, w, aq, ar, as, at, x, au, av, aw, ax, y, ay, az, g, aA i
	var aB, z, aC, aD, l, aE, aF, A, aG, aH, n, aI, aJ, aK, aL, C i
	var aM, aN, aO, aP, aQ, aR, D, aS, aT, aU, aV, e, aW, aX, aY, E i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, bb, bc, bd i
	var be, bf, G, bg, bh, bi, bj, o, H, K, bk, bl, L, N, O, bm i
	var bn, P, bo, Q, R, bp, bq, br, bs, bt, S, bu, bv, T, bw, U i
	var bx, by, V, bz, bA, W, bB, bC, X, bD, Y, Z, bE, aa, bF, bG i
	var ab, bH, bI, ac, bJ, bK, ad, bL, bM, ae, bN i
	var h, bO, bP, bQ, bR, bS, af, bT, bU j
	_, _, _, _ = aL, a2, a4, a6
	d = 0
	h = 0
	ag = m.G0
	c = ag - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(d)
	*I(p.Add(a, v(u(c))+168)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+164)) = f
	*J(p.Add(a, v(u(c))+156)) = h
	*B(p.Add(a, v(u(c))+152)) = b(d)
	*I(p.Add(a, v(u(c))+148)) = d
	*I(p.Add(a, v(u(c))+144)) = f
	*J(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+124)) = f
	*J(p.Add(a, v(u(c))+116)) = h
	*B(p.Add(a, v(u(c))+112)) = b(d)
	*I(p.Add(a, v(u(c))+108)) = d
	*I(p.Add(a, v(u(c))+104)) = f
	*J(p.Add(a, v(u(c))+96)) = h
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 132, 4)))
	bO = m.T0[aj].(func(*base.Module, i) j)(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		T = d
		goto c
	}
	r = 0
	*B(p.Add(a, v(u(c))+92)) = b(r)
	*I(p.Add(a, v(u(c))+88)) = r
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	al = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 144, 4)))
	t = m.T0[an].(func(*base.Module, i, i) i)(m, s, c+76)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 132, 4)))
	bP = m.T0[ar].(func(*base.Module, i) j)(m, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 132, 4)))
	bQ = m.T0[av].(func(*base.Module, i) j)(m, x)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+64)) = bQ
	ax = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 144, 4)))
	g = m.T0[az].(func(*base.Module, i, i) i)(m, y, c+156)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	l = m.T0[aD].(func(*base.Module, i, i) i)(m, z, c+136)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 144, 4)))
	n = m.T0[aH].(func(*base.Module, i, i) i)(m, A, c+116)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	aJ = Fn11009(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aM = *I(p.Add(a, k[66]))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, C, aM, aJ)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if bO != 0 {
		goto b
	}
	if aP == 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 132, 4)))
	bR = m.T0[aT].(func(*base.Module, i) j)(m, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	aW = 1
	*B(p.Add(a, v(u(c))+23)) = b(aW)
	aX = Fn27284(m, bP, c+24, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	bS = m.T0[a0].(func(*base.Module, i, i, i) j)(m, E, c+24, c+23)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn11009(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn11009(m, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn11009(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	switch a8 + -9 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	a9 = *I(p.Add(a, v(u(e))+1024))
	K = a9
g:
	L = K
	N = 0
h:
	O = 0
	if t == O {
		P = O
		goto i
	}
	bm = Fn11009(m, t)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = bm
i:
	*J(p.Add(a, v(u(c))+8)) = bS
	af = Fn11677(m, L+1184, e, g, l, n, N, bR, P, 0, c+8, c+64, 9)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	Q = 0
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	R = *I(p.Add(a, v(u(e))+1764))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i, i, j))(m, R, l1, af)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Z = Q
j:
	bE = i(*B(p.Add(a, v(u(c))+92)))
	if bE != 1 {
		goto k
	}
	aa = 0
	*I(p.Add(a, v(u(c))+88)) = aa
	*B(p.Add(a, v(u(c))+92)) = b(aa)
	bF = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, bF)
	a = m.M
k:
	bG = i(*B(p.Add(a, v(u(c))+112)))
	if bG != 1 {
		goto l
	}
	ab = 0
	*I(p.Add(a, v(u(c))+108)) = ab
	*B(p.Add(a, v(u(c))+112)) = b(ab)
	bH = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, bH)
	a = m.M
l:
	bI = i(*B(p.Add(a, v(u(c))+132)))
	if bI != 1 {
		goto m
	}
	ac = 0
	*I(p.Add(a, v(u(c))+128)) = ac
	*B(p.Add(a, v(u(c))+132)) = b(ac)
	bJ = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bJ)
	a = m.M
m:
	bK = i(*B(p.Add(a, v(u(c))+152)))
	if bK != 1 {
		goto n
	}
	ad = 0
	*I(p.Add(a, v(u(c))+148)) = ad
	*B(p.Add(a, v(u(c))+152)) = b(ad)
	bL = *I(p.Add(a, v(u(c))+136))
	Fn9058(m, bL)
	a = m.M
n:
	bM = i(*B(p.Add(a, v(u(c))+172)))
	if bM != 1 {
		goto o
	}
	ae = 0
	*I(p.Add(a, v(u(c))+168)) = ae
	*B(p.Add(a, v(u(c))+172)) = b(ae)
	bN = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bN)
	a = m.M
o:
	m.G0 = c + 176
	return Z
b:
	Y = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	Z = Y
	goto j
c:
	bw = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if T&1 == 0 {
		goto p
	}
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = U
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(U)
	bx = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, bx)
	a = m.M
p:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))))
	if by != 1 {
		goto q
	}
	V = 0
	*I(p.Add(a, v(u(c))+128)) = V
	*B(p.Add(a, v(u(c))+132)) = b(V)
	bz = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bz)
	a = m.M
q:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if bA != 1 {
		goto r
	}
	W = 0
	*I(p.Add(a, v(u(c))+148)) = W
	*B(p.Add(a, v(u(c))+152)) = b(W)
	bB = *I(p.Add(a, v(u(c))+136))
	Fn9058(m, bB)
	a = m.M
r:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))))
	if bC != 1 {
		goto s
	}
	X = 0
	*I(p.Add(a, v(u(c))+168)) = X
	*B(p.Add(a, v(u(c))+172)) = b(X)
	bD = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bD)
	a = m.M
s:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	return 0
a:
	bs = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if bt != 1 {
		goto t
	}
	S = 0
	*I(p.Add(a, v(u(c))+88)) = S
	*B(p.Add(a, v(u(c))+92)) = b(S)
	bu = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, bu)
	a = m.M
	*J(p.Add(a, v(u(c))+76)) = 0
t:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	T = bv
	goto c
u:
	bk = Fn11009(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	L = H
	N = bk
	goto h
d:
	H = *I(p.Add(a, v(u(e))+1024))
	if o != 0 {
		goto u
	}
	K = H
	goto g
e:
	bf = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 32, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 144, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, G, c+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = bi
	goto d
f:
	ba = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 36, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 144, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, F, c+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = bd
	goto d
}
func Fn12339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, O, P, aB, aC, t, aD, aE, Q, aF, aG, aH, aI, w, aJ i
	var aK, aL, aM, R, k, S, T, aN, U, aO, aP, e, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, V, a0, a1, a2, a3, a4, W, a5, a6, a7 i
	var a8, X, Y, a9, h, x, ba, bb, bc, bd, be, l, bf, bg, Z, y i
	var bh, aa, bi, bj, ab, z, ac, bk, bl, A, C, bm, bn, ad, ae, af i
	var ag, bo, ah, bp, n, bq, ai, D, aj, br, bs, E, F, bt, bu, ak i
	var al, am, an, bv, ao, bw, G, bx, by, ap, aq, ar, as, bz, bA, K i
	var o, at, L, bB, bC, bD, au, N, av, c, q, r, s, g, bE, aw i
	var bF, bG, bH, ax, bI, bJ, bK, bL, bM, bN, ay, bO, f i
	var bP, bQ, bR, bS, az, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 j
	_ = a7
	aA = m.G0
	d = aA - 48
	m.G0 = d
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1012, 4)))
	*I(p.Add(a, v(u(l1))+1012)) = 0
	aB = Fn12002(m, l0, l1, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	t = l0 + 160
	aD = Fn12003(m, l0, l1, t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 188, 4)))
	bP = m.T0[aG].(func(*base.Module, i) j)(m, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if bP&-2305843009213693953 == 0 {
		goto g
	}
e:
	*I(p.Add(a, v(u(l1))+1012)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 768503
	Fn52178(m, 1210, 0, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = O
b:
	m.G0 = d + 48
	return f
g:
	*I(p.Add(a, v(u(l1))+1012)) = P
	w = 0
	aJ = *I(p.Add(a, u(t)))
	aK = Fn9863(m, aJ, l1, 15, w, w)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		f = 1
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if aM != 0 {
		goto h
	}
	h = w
	x = 1
i:
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 188, 4)))
	bS = m.T0[bb].(func(*base.Module, i) j)(m, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bR&-2305843009213693953 != bS {
		goto j
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if (base.B2i32(bd != -1)|x)&1 == 0 {
		goto f
	}
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = l
	if l == 0 {
		goto l
	}
	bf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 493, 1))) = b(bf)
	Z = l + 100
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 8)))
	if az&2097152 != 0 {
		goto n
	}
	aa = 0
	Fn52178(m, 1214, aa, aa)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		f = 1
		goto b
	}
a:
	return 0
h:
	R = 0
	k = R
	S = 1
	T = R
o:
	aN = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aN+k)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 280, 4)))
	e = m.T0[aP].(func(*base.Module, i) i)(m, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+k)), 0, 4))) = e
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 116, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 1 {
		goto p
	}
	aW = *I(p.Add(a, u(e)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 188, 4)))
	bQ = m.T0[aX].(func(*base.Module, i) j)(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if bQ&4611686018427387904 == 0 {
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 891243
	Fn52178(m, 1210, 0, d+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = 1
	goto b
r:
	h = e
	x = X
	goto i
q:
	V = 0
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if a0&1 == V {
		W = V
		goto s
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 24, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 1))))
	W = base.B2i32(a4&128 == 0)
s:
	a5 = *I(p.Add(a, u(e)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 472, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, e, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	X = S & W
	Y = T + 1
	a9 = *I(p.Add(a, v(u(l0))+128))
	if u(Y) < u(a9) {
		k = k + 4
		S = X
		T = Y
		goto o
	}
	goto r
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 891243
	Fn52178(m, 1210, 0, d+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = 1
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = -1
	if x != 0 {
		goto k
	}
	goto f
l:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4)))
	Z = bg + 24
	goto m
n:
	if az&549755813888 != 0 {
		goto t
	}
	bj = *I(p.Add(a, v(u(l0))+128))
	if bj == 0 {
		goto c
	}
	ab = 0
	z = ab
	ac = ab
u:
	bk = *I(p.Add(a, v(u(l0))+116))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 156, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 340, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 2))))
	ae = bn + i(u(ad)>>3)
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	ag = i(1) << (uint(ad&7) % 32)
	bo = i(j(af) | j(ag))
	*B(p.Add(a, u(ae))) = b(bo)
	if af&ag != 0 {
		goto v
	}
	bT = *J(p.Add(a, v(u(C))+104))
	bU = *J(p.Add(a, v(u(A))+64))
	*J(p.Add(a, v(u(C))+104)) = bT & bU
v:
	ah = ac + 1
	bp = *I(p.Add(a, v(u(l0))+128))
	if u(ah) < u(bp) {
		z = z + 4
		ac = ah
		goto u
	}
c:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if bA != 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(l1))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if at == 3 {
		au = 0
		goto w
	}
	L = *I(p.Add(a, v(u(o))+8))
	if K != L {
		goto x
	}
	au = 0
w:
	N = 0
	av = K
	c = N
	q = N
	r = au
	s = N
y:
	g = Fn9898(m, 24, av, 9685386)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if g != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = 0
	aw = 0
	Fn52178(m, 1214, aw, aw)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto A
	}
	ay = 1
	if c == 0 {
		f = ay
		goto b
	}
	b2 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = b2
	bO = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = bO
	*I(p.Add(a, v(u(l1))+8)) = s
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	f = ay
	goto b
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 212, 4)))
	if n != 0 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l0))+128))
	if bq == 0 {
		goto C
	}
	ai = 0
	D = ai
	aj = ai
D:
	br = *I(p.Add(a, v(u(l0))+116))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 156, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 340, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 2))))
	al = bu + i(u(ak)>>3)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	an = i(1) << (uint(ak&7) % 32)
	bv = i(j(am) | j(an))
	*B(p.Add(a, u(al))) = b(bv)
	if am&an != 0 {
		goto E
	}
	bV = *J(p.Add(a, v(u(F))+104))
	bW = *J(p.Add(a, v(u(E))+64))
	*J(p.Add(a, v(u(F))+104)) = bV & bW
E:
	ao = aj + 1
	bw = *I(p.Add(a, v(u(l0))+128))
	if u(ao) < u(bw) {
		D = D + 4
		aj = ao
		goto D
	}
C:
	*J(p.Add(a, v(u(y))+104)) = 0
	goto c
B:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 340, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 2))))
	aq = by + i(u(ap)>>3)
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	as = i(1) << (uint(ap&7) % 32)
	bz = i(j(ar) | j(as))
	*B(p.Add(a, u(aq))) = b(bz)
	if ar&as != 0 {
		goto F
	}
	bX = *J(p.Add(a, v(u(G))+104))
	bY = *J(p.Add(a, v(u(n))+64))
	*J(p.Add(a, v(u(G))+104)) = bX & bY
F:
	goto c
d:
	bK = *I(p.Add(a, v(u(l0))+116))
	bL = *I(p.Add(a, v(u(l0))+128))
	bM = Fn13117(m, l0+176, 336272, bK, bL, 4, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = bM
	goto b
x:
	*I(p.Add(a, v(u(l1))+12)) = L
	bB = *I(p.Add(a, v(u(l1))+8))
	bC = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, v(u(l1))+8)) = bC
	bD = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = at
	av = L
	c = o
	q = K
	r = bD
	s = bB
	goto y
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = -1
	*J(p.Add(a, v(u(g))+8)) = 0
	ax = 0
	*I(p.Add(a, v(u(g))+4)) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = g
	bI = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, u(g))) = bI
	if c == ax {
		goto d
	}
	b1 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = b1
	bJ = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = bJ
	*I(p.Add(a, v(u(l1))+8)) = s
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	goto d
A:
	bG = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if c == 0 {
		goto G
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = b0
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = bH
	*I(p.Add(a, v(u(l1))+8)) = s
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
G:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
}
func Fn15458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bq, c, br, bs, as, R, bt, bu, bv, bw, at, au, y, bx, T, by i
	var bz, bA, bB, av, aw, bC, U, bD, bE, bF, q, bG, bH, bI, bJ, bK i
	var bL, ax, bM, r, V, ay, az, z, aA, aB, aC, k, aD, aE, aF, aG i
	var W, A, bN, bO, bP, C, s, D, bQ, E, F, aH, bR, aI, bS, aJ i
	var bT, X, aK, bU, aL, bV, aM, bW, Y, aN, d, aO, aP, bX, Z, aa i
	var aQ, aR, ab, aS, aT, G, aU, ac, aV, bY, aW, aX, ad, t, H, bZ i
	var b0, b1, b2, b3, K, b4, ae, b5, aY, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, g, aZ, ck, af, cl, cm, a0, l, ag i
	var ah, ai, w, L, N, O, a1, aj, ak, a2, al, a3, cn, a4, a5, co i
	var a6, a7, a8, a9, ba, bb, bc, e, bd, be, cp, am, an, bf, bg, ao i
	var bh, bi, P, bj, ap, bk, cq, bl, bm, aq, x, cr, f, h, cs, ct i
	var ar, cu, cv, cw, n, Q, bn, cx, bo, bp, cy, cz, o, cA, cB, cC i
	var cD, cE, cF, cG i
	var cH, cI, cJ, cK, cL, cM j
	_, _, _, _, _ = bF, b4, cg, cu, cC
	bq = m.G0
	c = bq - 64
	m.G0 = c
	br = Fn15456(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if R != 0 {
		goto q
	}
	at = 9707648
r:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 4, 9707700, 4)))
	if au == y {
		goto s
	}
	bx = Fn9471(m, au, y)
	a = m.M
	if bx != 0 {
		goto t
	}
s:
	T = *I(p.Add(a, u(l2)))
	if T != 0 {
		goto u
	}
	av = 9707648
v:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if aw == y {
		goto k
	}
	bC = Fn9471(m, aw, y)
	a = m.M
	if bC == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	U = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 9707204
	*I(p.Add(a, u(U))) = 9962960
	Fn15426(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto w
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, R)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	at = bv
	goto r
c:
	cD = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cE {
		goto y
	}
	cF = *I(p.Add(a, v(u(c))+8))
	cG = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
l:
	o = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9707204
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = 9707700
	*I(p.Add(a, v(u(o))+4)) = 9963196
	*I(p.Add(a, u(o))) = 9964328
	Fn15460(m, o)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto z
	}
	goto x
g:
	m.G0 = c + 64
	return
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = bo
	if -1 < base.I32_extend8_s(bp) {
		goto g
	}
	cy = *I(p.Add(a, v(u(c))+8))
	cz = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
	goto g
h:
	if aB == 45 {
		goto A
	}
	if Q&base.B2i32(-1 < n) != 0 {
		bn = n
		goto n
	}
	goto l
i:
	cu = Fn8423(m, A)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	cw = *I(p.Add(a, v(u(c))+44))
	n = cw
	Q = ar
	goto h
b:
	if -1 < base.I32_extend8_s(h) {
		ar = f
		goto i
	}
	cs = *I(p.Add(a, v(u(c))+48))
	ct = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
	ar = f
	goto i
o:
	f = 1
	h = g
	goto b
j:
	e = c + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	be = *I(p.Add(a, v(u(e))+12))
	if u(bd) < u(be) {
		goto B
	}
	cp = i(*B(p.Add(a, u(e))))
	am = *I(p.Add(a, v(u(e))+8))
	an = bd
	bf = cp
C:
	bg = *I(p.Add(a, v(u(e))+4))
	ao = bg * 10
	*I(p.Add(a, v(u(e))+4)) = ao
	bh = bf | base.B2i32(429496729 < u(bg))
	bi = bh & 1
	*B(p.Add(a, u(e))) = b(bi)
	P = 0
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if u((bj+-58)&255) < 246 {
		x = P
		goto d
	}
	ap = bj + -48
	bk = ap * ao
	if ap != 0 {
		goto D
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bm = cq
E:
	aq = an + -1
	*I(p.Add(a, v(u(e))+16)) = aq
	*I(p.Add(a, u(am))) = bm + bk
	if u(be) <= u(aq) {
		an = aq
		bf = bh
		goto C
	}
B:
	x = 1
d:
	cr = i(*B(p.Add(a, v(u(c))+59)))
	f = x
	h = cr
	goto b
F:
	g = i(*S(p.Add(a, v(u(c))+59)))
	if u(W) < u(k) {
		goto o
	}
	aZ = 0
	ck = *I(p.Add(a, v(u(c))+48))
	if g < aZ {
		goto G
	}
	af = c + 48
H:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	cm = *I(p.Add(a, v(u(c))+44))
	a0 = 0
	l = W
	ag = aZ
	ah = cl + -1
	ai = a0
	w = 1
	L = cm
	N = a0
I:
	if ah&255 == 0 {
		goto J
	}
	O = 0
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if u((a1+-58)&255) < 246 {
		f = O
		h = g
		goto b
	}
	aj = a1 + -48
	ak = w * 10
	a2 = aj * ak
	al = ai | base.B2i32(429496729 < u(w))
	if aj == 0 {
		goto K
	}
	if al&1 != 0 {
		f = O
		h = g
		goto b
	}
	if base.I32_wrap_i64(j(v(base.I64_extend_i32_u(aj)*base.I64_extend_i32_u(ak))>>32)) != 0 {
		f = O
		h = g
		goto b
	}
	if u(a2^-1) < u(L) {
		f = O
		h = g
		goto b
	}
K:
	a3 = a2 + L
	*I(p.Add(a, v(u(c))+44)) = a3
	a6 = al & 1
	a7 = ah + -1
	a8 = al
	a9 = ak
	ba = a3
	bb = N
L:
	bc = l + -1
	if u(bc) < u(k) {
		goto o
	}
	l = bc
	ag = a6
	ah = a7
	ai = a8
	w = a9
	L = ba
	N = bb
	goto I
k:
	ci = *I(p.Add(a, u(l2)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = cj
	goto g
t:
	q = Fn15423(m, l2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if bH < 0 {
		goto M
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = bI
	cI = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = cI
N:
	ax = 0
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if r < ax {
		goto O
	}
	V = r
P:
	if V == 0 {
		bo = ax
		bp = r
		goto m
	}
	ay = 0
	az = *I(p.Add(a, v(u(c))+8))
	if r < ay {
		goto Q
	}
	z = c + 8
R:
	aA = z + V
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	switch aB + -43 {
	case 0, 2:
		goto S
	default:
		k = z
	}
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 1
	aD = 0
	*B(p.Add(a, v(u(c))+24)) = b(aD)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = k
	*I(p.Add(a, v(u(c))+32)) = c + 44
	aE = aA + -1
	if u(aE) < u(k) {
		n = ay
		Q = aD
		goto h
	}
	aF = 0
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if u((aG+-58)&255) < 246 {
		n = aF
		Q = aF
		goto h
	}
	W = aA + -2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = (aG + -48) & 255
	A = Fn8421(m, c+60)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	bO = Fn8417(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	if C != s {
		goto U
	}
	aN = 1
V:
	if aN == 0 {
		goto W
	}
	d = c + 24
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aP = *I(p.Add(a, v(u(d))+12))
	if u(aO) < u(aP) {
		goto X
	}
	bX = i(*B(p.Add(a, u(d))))
	Z = *I(p.Add(a, v(u(d))+8))
	aa = aO
	aQ = bX
Y:
	aR = *I(p.Add(a, v(u(d))+4))
	ab = aR * 10
	*I(p.Add(a, v(u(d))+4)) = ab
	aS = aQ | base.B2i32(429496729 < u(aR))
	aT = aS & 1
	*B(p.Add(a, u(d))) = b(aT)
	G = 0
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if u((aU+-58)&255) < 246 {
		t = G
		goto f
	}
	ac = aU + -48
	aV = ac * ab
	if ac != 0 {
		goto Z
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aX = bY
aa:
	ad = aa + -1
	*I(p.Add(a, v(u(d))+16)) = ad
	*I(p.Add(a, u(Z))) = aX + aV
	if u(aP) <= u(ad) {
		aa = ad
		aQ = aS
		goto Y
	}
X:
	t = 1
f:
	ar = t
	goto i
u:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, T)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = bA
	goto v
w:
	bE = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn8959(m, U)
	a = m.M
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto a
M:
	bJ = *I(p.Add(a, u(q)))
	bK = *I(p.Add(a, v(u(q))+4))
	Fn7948(m, c+8, bJ, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto N
O:
	V = bM
	goto P
Q:
	z = az
	goto R
S:
	if r < 0 {
		goto ab
	}
	aC = c + 8
ac:
	k = aC + 1
	goto T
ab:
	aC = az
	goto ac
e:
	cf = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = Fn8423(m, A)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto c
U:
	D = C + 144
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 148, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 155, 1))))
	if E < 0 {
		goto ad
	}
	F = E
ae:
	if F != 1 {
		goto af
	}
	aH = 0
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E < aH {
		goto ag
	}
	aI = D
ah:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bS == 42 {
		Y = aH
		goto p
	}
af:
	aJ = 0
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 148, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 155, 1))))
	if X < aJ {
		goto ai
	}
	aK = X
aj:
	if F != aK {
		Y = aJ
		goto p
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E < 0 {
		goto ak
	}
	aL = D
al:
	bV = *I(p.Add(a, v(u(s))+144))
	if X < 0 {
		goto am
	}
	aM = s + 144
an:
	bW = Fn9463(m, aL, aM, F)
	a = m.M
	Y = base.B2i32(bW == 0)
p:
	aN = Y
	goto V
ad:
	F = bQ
	goto ae
ag:
	aI = bR
	goto ah
ai:
	aK = bT
	goto aj
ak:
	aL = bU
	goto al
am:
	aM = bV
	goto an
W:
	H = Fn8427(m, A, 17640472)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 20, 4)))
	m.T0[b1].(func(*base.Module, i, i))(m, c+48, H)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	b4 = base.B2i32(K < 0)
	if K < 0 {
		goto ao
	}
	ae = K
ap:
	if ae == 0 {
		goto j
	}
	b5 = *I(p.Add(a, v(u(c))+48))
	if K < 0 {
		goto aq
	}
	aY = c + 48
ar:
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	if b6 < 1 {
		goto j
	}
	b7 = *I(p.Add(a, u(H)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 16, 4)))
	b9 = m.T0[b8].(func(*base.Module, i) i)(m, H)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto as
	}
	goto F
Z:
	if aT != 0 {
		t = G
		goto f
	}
	if base.I32_wrap_i64(j(v(base.I64_extend_i32_u(ac)*base.I64_extend_i32_u(ab))>>32)) != 0 {
		t = G
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if u(aV^-1) < u(aW) {
		t = G
		goto f
	}
	aX = aW
	goto aa
ao:
	ae = b3
	goto ap
aq:
	aY = b5
	goto ar
as:
	cb = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < cc {
		goto at
	}
	cd = *I(p.Add(a, v(u(c))+48))
	ce = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto e
G:
	af = ck
	goto H
au:
	*I(p.Add(a, v(u(c))+40)) = l
	*B(p.Add(a, v(u(c))+24)) = b(ag)
	*I(p.Add(a, v(u(c))+28)) = w
	goto j
J:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if cn != b9&255 {
		goto au
	}
	if l == k {
		f = 0
		h = g
		goto b
	}
	a4 = 255
	a5 = N + base.B2i32(u(N&a4) < u(ae+-1))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+a5&a4)), 0, 1))))
	a6 = ag
	a7 = co
	a8 = ai
	a9 = w
	ba = L
	bb = a5
	goto L
D:
	if bi != 0 {
		x = P
		goto d
	}
	if base.I32_wrap_i64(j(v(base.I64_extend_i32_u(ap)*base.I64_extend_i32_u(ao))>>32)) != 0 {
		x = P
		goto d
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if u(bk^-1) < u(bl) {
		x = P
		goto d
	}
	bm = bl
	goto E
n:
	cx = i(*B(p.Add(a, v(u(c))+19)))
	bo = bn
	bp = cx
	goto m
A:
	if Q&base.B2i32(u(n) < 2147483649) == 0 {
		goto l
	}
	bn = 0 - n
	goto n
z:
	cB = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cC = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto c
}
func Fn16101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, c, F, al, q, am, an, ao, ap, s, aq, t, ar, as, at, au i
	var av, G, aw, K, L, ax, N, O, ay, P, e, az, aA, Q, aB, aC i
	var aD, R, aE, aF, T, aG, aH, aI, aJ, U, aK, aL, V, aM, aN, aO i
	var aP, aQ, W, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n, a2 i
	var a3, o, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, z, l, X, A, w, Y, x, bm, C, f, bn i
	var Z, bo, bp, bq, y, br, aa, bs, ab, bt, bu, D, bv, bw, ac, ad i
	var bx, ae, af, ag, by, ah, ai, bz, aj, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, b3, b4, E, b5, b6, b7, r i
	var b8, b9, g, ca, cb, cc, cd, ce j
	_, _, _ = aC, aU, aZ
	ak = m.G0
	c = ak - 880
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	if al != l2 {
		r = 0
		goto d
	}
	q = Fn26321(m, 0, F, 7)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if q != 0 {
		goto k
	}
	an = *I(p.Add(a, v(u(l0))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ao
	Fn52178(m, 1524, 0, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	r = 1
d:
	m.G0 = c + 880
	return r
k:
	s = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 1))))
	if ar&4 != 0 {
		goto l
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = as
	Fn52178(m, 4054, 0, c+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn26325(m, 0, q)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		r = 1
		goto d
	}
b:
	return 0
l:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if av == 0 {
		goto m
	}
	G = *I(p.Add(a, v(u(t))+4))
	aw = *I(p.Add(a, v(u(l0))+4))
	K = Fn9478(m, G)
	a = m.M
	L = Fn52155(m, aw, G, K)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4))) = L
	N = 0
	if L != 0 {
		goto n
	}
	O = N
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4))) = O
	Fn26325(m, 0, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	r = N
	goto d
m:
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4))) = P
	*I(p.Add(a, v(u(c))+872)) = P
	e = Fn9646(m, c+860, 1214205)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = Fn9478(m, Q)
	a = m.M
	aC = Fn7953(m, e, Q, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	R = 0
	*I(p.Add(a, v(u(c))+856)) = R
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if aF < R {
		goto p
	}
	T = e
q:
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i) i)(m, T, c+856)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto f
	}
	U = *I(p.Add(a, v(u(c))+856))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	m.T0[aK].(func(*base.Module, i))(m, c+872)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+872))
	aM = Fn9014(m, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+876)) = aM
	aO = *I(p.Add(a, u(U)))
	aP = m.T0[aO].(func(*base.Module, i, i) i)(m, c+876, V)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto f
	}
	W = *I(p.Add(a, v(u(c))+876))
	if W != 0 {
		Fn9016(m, W)
		a = m.M
	}
	aR = *I(p.Add(a, v(u(c))+856))
	aS = *I(p.Add(a, k[67]))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, aR)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = 1
r:
	b5 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < b5 {
		r = E
		goto d
	}
	b6 = *I(p.Add(a, u(e)))
	b7 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
	r = E
	goto d
n:
	O = K
	goto o
g:
	bT = i(*S(p.Add(a, v(u(c))+819)))
	if -1 < bT {
		goto s
	}
	bU = *I(p.Add(a, v(u(c))+808))
	bV = *I(p.Add(a, v(u(c))+816))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
s:
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bW {
		goto t
	}
	bX = *I(p.Add(a, v(u(d))+24))
	bY = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
t:
	bZ = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bZ {
		goto u
	}
	b0 = *I(p.Add(a, v(u(d))+12))
	b1 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
u:
	b2 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < b2 {
		goto v
	}
	b3 = *I(p.Add(a, u(d)))
	b4 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
v:
	E = base.B2i32(ab != 0)
	goto r
a:
	bP = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bQ {
		goto w
	}
	bR = *I(p.Add(a, u(e)))
	bS = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto b
p:
	T = aE
	goto q
f:
	aW = *I(p.Add(a, v(u(c))+856))
	aX = *I(p.Add(a, k[67]))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	n = Fn9646(m, c+32, a1+100)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l1))+v(k[68])))
	o = Fn9646(m, c+808, a3+564)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	d = Fn15510(m, c+820, n, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto x
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < be {
		goto y
	}
	bf = *I(p.Add(a, u(o)))
	bg = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
y:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bh {
		goto z
	}
	bi = *I(p.Add(a, u(n)))
	bj = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
z:
	Fn15515(m, c+808, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto i
	}
	bl = *I(p.Add(a, v(u(c))+812))
	z = i(*S(p.Add(a, v(u(c))+819)))
	if z < 0 {
		goto A
	}
	l = z
B:
	if 251 <= u(l) {
		goto C
	}
	A = 1
j:
	w = *I(p.Add(a, v(u(c))+872))
	Y = A + l + w
	x = Fn9014(m, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(c))+876))
	if w == 0 {
		goto D
	}
	base.MemoryCopy(m, x, C, w)
D:
	g = base.I64_extend_i32_u(l)
	f = x + w
	if C == 0 {
		Z = z
		goto E
	}
	Fn9016(m, C)
	a = m.M
	bn = i(*B(p.Add(a, v(u(c))+819)))
	Z = bn
E:
	if 250 < v(g) {
		goto F
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	y = 1
e:
	if l == 0 {
		goto G
	}
	br = *I(p.Add(a, v(u(c))+808))
	if base.I32_extend8_s(Z) < 0 {
		goto H
	}
	aa = c + 808
I:
	base.MemoryCopy(m, f+y, aa, l)
G:
	base.MemoryFill(m, c+32, i(0), i(766))
	*I(p.Add(a, v(u(c))+28)) = 766
	bs = *I(p.Add(a, v(u(t))+12))
	ab = m.T0[bs].(func(*base.Module, i, i, i, i) i)(m, c+32, c+28, x, Y)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	Fn9016(m, x)
	a = m.M
	if ab == 0 {
		goto J
	}
	Fn26325(m, 0, q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	goto g
h:
	ba = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bb {
		goto K
	}
	bc = *I(p.Add(a, u(n)))
	bd = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
x:
	a6 = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a7 {
		goto L
	}
	a8 = *I(p.Add(a, u(o)))
	a9 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto h
i:
	bF = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bG {
		goto M
	}
	bH = *I(p.Add(a, v(u(d))+24))
	bI = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
M:
	bJ = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bJ {
		goto N
	}
	bK = *I(p.Add(a, v(u(d))+12))
	bL = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
N:
	bM = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bM {
		goto O
	}
	bN = *I(p.Add(a, u(d)))
	bO = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
C:
	if 65536 <= u(l) {
		goto P
	}
	A = 3
	goto j
A:
	l = bl
	goto B
P:
	if u(l) < 16777216 {
		goto Q
	}
	X = 9
R:
	A = X
	goto j
Q:
	X = 4
	goto R
c:
	bB = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 819, 1))))
	if -1 < bC {
		goto S
	}
	bD = *I(p.Add(a, v(u(c))+808))
	bE = *I(p.Add(a, v(u(c))+816))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto i
F:
	if !(65535 < v(g)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(g)
		bo = 252
		*B(p.Add(a, u(f))) = b(bo)
		y = 3
		goto e
	}
	if !(16777215 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(g)
		bp = 253
		*B(p.Add(a, u(f))) = b(bp)
		ca = j(v(g) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(ca)
		cb = j(v(g) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(cb)
		y = 4
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = g
	bq = 254
	*B(p.Add(a, u(f))) = b(bq)
	y = 9
	goto e
H:
	aa = br
	goto I
J:
	D = *I(p.Add(a, v(u(l0))+8))
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 54, 1))) = b(bv)
	bw = *I(p.Add(a, v(u(l0))+4))
	ac = *I(p.Add(a, v(u(c))+28))
	ad = Fn52155(m, bw, c+32, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	*I(p.Add(a, v(u(D))+8)) = ad
	if ad != 0 {
		goto T
	}
	ae = 0
U:
	*I(p.Add(a, v(u(D))+12)) = ae
	af = *I(p.Add(a, v(u(t))+4))
	ag = *I(p.Add(a, v(u(l0))+8))
	by = *I(p.Add(a, v(u(l0))+4))
	ah = Fn9478(m, af)
	a = m.M
	ai = Fn52155(m, by, af, ah)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4))) = ai
	if ai != 0 {
		goto V
	}
	aj = 0
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 36, 4))) = aj
	Fn26325(m, 0, q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	goto g
T:
	ae = ac
	goto U
V:
	aj = ah
	goto W
}
func Fn16282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, aL, c, aM, aN, aO, aP, aQ, ae, h, aR, d, af, aS, k, aT i
	var ag, ah, y, s, aU, U, ai, z, A, aj, aV, V, W, aW, X, ak i
	var aX, al, aY, am, aZ, an, ao, t, e, a0, ap, aq, ar, a1, as, a2 i
	var at, au, r, a3, a4, l, w, a5, C, av, a6, a7, Y, D, g, a8 i
	var Z, aw, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ax, ay, bj, az i
	var bk, bl, E, G, H, aA, bm, K, aB, n, L, N, O, bn, x, P i
	var bo, bp, bq, br, bs, aa, Q, aC, o, aD, bt, q, R, aE, aF, ab i
	var bu, aG, T, aH, bv, ac, bw, bx, aI, by, bz, bA i
	var bB, bC, bD, bE j
	var aJ, aK, bF f
	ad = 0
	aL = m.G0
	c = aL - 96
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aM < ad {
		goto r
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aN
	bB = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bB
s:
	ae = c + 20
	base.MemoryCopy(m, ae, l2, i(64))
	h = Fn12247(m, l0, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 0 {
		goto t
	}
	t = ad
b:
	e = Fn9012(m, 84)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	ap = 0
	*I(p.Add(a, u(e))) = ap
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bC
	aq = 16
	ar = c + aq
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aq)), 0, 4))) = a1
	*J(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l0
	base.MemoryCopy(m, e+20, ae, i(64))
	aJ = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(as)
	a2 = *I(p.Add(a, v(u(l0))+12))
	aK = base.F32_convert_i32_u(a2 + as)
	if d == 0 {
		goto u
	}
	if base.F32_lt(base.F32_mul(aJ, base.F32_convert_i32_u(d)), aK) == 0 {
		q = d
		R = t
		goto c
	}
u:
	at = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	au = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aK, aJ)))
	if u(au) < u(at) {
		goto v
	}
	r = au
w:
	if r == 1 {
		l = 2
		goto g
	}
	if r&(r+-1) != 0 {
		goto x
	}
	l = r
g:
	w = *I(p.Add(a, v(u(l0))+4))
	if u(w) < u(l) {
		g = l
		goto y
	}
	if u(w) <= u(l) {
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+12))
	bF = *F(p.Add(a, v(u(l0))+16))
	C = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(a5), bF)))
	if u(w) < 3 {
		goto h
	}
	if 1 < u(base.I32_popcnt(w)) {
		goto h
	}
	if u(C) < 2 {
		goto z
	}
	av = i(1) << (uint(32-base.I32_clz(C+-1)) % 32)
A:
	Y = av
B:
	if u(Y) < u(l) {
		goto C
	}
	D = Y
D:
	if u(w) <= u(D) {
		goto a
	}
	if D == 0 {
		goto E
	}
	g = D
y:
	if u(g) < 1073741824 {
		goto F
	}
	Fn9770(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aO = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+8, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto s
	}
e:
	return 0
i:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < by {
		goto G
	}
	bz = *I(p.Add(a, v(u(c))+8))
	bA = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
G:
	m.G0 = c + 96
	return aI
t:
	af = base.I32_popcnt(d)
	if 1 < u(af) {
		goto H
	}
	k = (d + -1) & h
j:
	aT = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aT+k<<2)), 0, 4)))
	if ag == 0 {
		t = k
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah == 0 {
		t = k
		goto b
	}
	y = ah
I:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if s == h {
		goto J
	}
	if 1 < u(af) {
		goto K
	}
	U = s & (d + -1)
k:
	if U != k {
		t = k
		goto b
	}
L:
	ao = *I(p.Add(a, u(y)))
	if ao != 0 {
		y = ao
		goto I
	}
	t = k
	goto b
H:
	if u(h) < u(d) {
		k = h
		goto j
	}
	aS = base.I32_rem_u_s(h, d)
	k = aS
	goto j
J:
	ai = 8
	z = y + ai
	A = c + ai
	aj = 0
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if V < aj {
		goto M
	}
	W = V
N:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if X < 0 {
		goto O
	}
	ak = X
P:
	if W != ak {
		an = aj
		goto Q
	}
	aX = *I(p.Add(a, u(z)))
	if V < 0 {
		goto R
	}
	al = z
S:
	aY = *I(p.Add(a, u(A)))
	if X < 0 {
		goto T
	}
	am = A
U:
	aZ = Fn9463(m, al, am, W)
	a = m.M
	an = base.B2i32(aZ == 0)
Q:
	if an == 0 {
		goto L
	}
	aI = 1
	goto i
K:
	if u(s) < u(d) {
		U = s
		goto k
	}
	aU = base.I32_rem_u_s(s, d)
	U = aU
	goto k
M:
	W = aV
	goto N
O:
	ak = aW
	goto P
R:
	al = aX
	goto S
T:
	am = aY
	goto U
c:
	aE = *I(p.Add(a, u(l0)))
	aF = aE + R<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if ab != 0 {
		goto V
	}
	bu = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, u(e))) = bu
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, u(aF))) = l0 + 8
	aG = *I(p.Add(a, u(e)))
	if aG == 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aH = q + -1
	if q&aH != 0 {
		goto W
	}
	ac = T & aH
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+ac<<2)), 0, 4))) = e
l:
	bx = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = bx + 1
	aI = 0
	goto i
a:
	o = *I(p.Add(a, v(u(l0))+4))
	aD = o + -1
	if o&aD != 0 {
		goto X
	}
	q = o
	R = aD & h
	goto c
Y:
	az = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = aw
	if az == 0 {
		E = aw
		goto Z
	}
	bk = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, az, bk<<2)
	a = m.M
	bl = *I(p.Add(a, u(l0)))
	E = bl
Z:
	*I(p.Add(a, v(u(l0))+4)) = g
	if Z == 0 {
		goto aa
	}
	base.MemoryFill(m, E, i(0), Z)
aa:
	G = *I(p.Add(a, v(u(l0))+8))
	if G == 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aA = base.I32_popcnt(g)
	if 1 < u(aA) {
		goto ab
	}
	K = H & (g + -1)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+K<<2)), 0, 4))) = l0 + 8
	aB = *I(p.Add(a, u(G)))
	if aB == 0 {
		goto a
	}
	n = aB
	L = K
	N = G
ac:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(aA) {
		goto ad
	}
	x = O & (g + -1)
o:
	if x != L {
		goto ae
	}
	aa = L
	Q = n
p:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aC != 0 {
		n = aC
		L = aa
		N = Q
		goto ac
	}
	goto a
E:
	ax = *I(p.Add(a, u(l0)))
	ay = 0
	*I(p.Add(a, u(l0))) = ay
	if ax == ay {
		goto af
	}
	bj = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, ax, bj<<2)
	a = m.M
af:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
f:
	bf = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bg {
		goto ag
	}
	bh = *I(p.Add(a, v(u(c))+8))
	bi = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto e
d:
	ba = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 0
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 4, 1))))
	if bb != 1 {
		goto q
	}
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < bc {
		goto q
	}
	bd = *I(p.Add(a, v(u(e))+8))
	be = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, bd, be&2147483647)
	a = m.M
q:
	Fn9018(m, e, 84)
	a = m.M
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto f
v:
	r = at
	goto w
x:
	a3 = Fn7927(m, r)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	l = a3
	goto g
h:
	a6 = Fn7927(m, C)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	Y = a6
	goto B
z:
	av = C
	goto A
C:
	D = l
	goto D
F:
	Z = g << 2
	aw = Fn9012(m, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	goto Y
ab:
	if u(H) < u(g) {
		K = H
		goto n
	}
	bm = base.I32_rem_u_s(H, g)
	K = bm
	goto n
ad:
	if u(O) < u(g) {
		x = O
		goto o
	}
	bn = base.I32_rem_u_s(O, g)
	x = bn
	goto o
ae:
	P = E + x<<2
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if bo == 0 {
		*I(p.Add(a, u(P))) = N
		aa = x
		Q = n
		goto p
	}
	bp = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bp
	bq = *I(p.Add(a, u(P)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	*I(p.Add(a, u(n))) = br
	bs = *I(p.Add(a, u(P)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4))) = n
	aa = L
	Q = N
	goto p
X:
	if !(u(o) <= u(h)) {
		q = o
		R = h
		goto c
	}
	bt = base.I32_rem_u_s(h, o)
	q = o
	R = bt
	goto c
V:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(e))) = bw
	*I(p.Add(a, u(ab))) = e
	goto l
W:
	if u(T) < u(q) {
		ac = T
		goto m
	}
	bv = base.I32_rem_u_s(T, q)
	ac = bv
	goto m
}
func Fn18723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c, a3, a4, a5, a6, a7, a8, w, a9, an, ba, N, ao, bb, bc i
	var bd, be, bf, bg, e, bh, bi, bj, x, bk, ap, bl, aq, bm, bn, bo i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, y, t, by, z, bz, O, A i
	var bA, h, bB, C, bC, D, bD, E, P, ar, bE, as, at, F, bF, au i
	var av, Q, aw, ax, ay, bG, az, bH, bI, G, aA, bJ, R, T, bK, bL i
	var U, V, aB, f, W, n, d, bM, X, aC, o, aD, r, bN, Y, aE i
	var aF, aG, s, aH, H, aI, aJ, K, aK, aL, q, aM, Z, aN, L, aO i
	var aa, bO, bP, aP, aQ, aR, bQ, bR, aS, aT, aU, aV, g, k, l, ab i
	var bS, bT, aW, ac, ad, bU, bV, ae, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var aX, af, ag, ah, ai, b4, b5, aj, ak, al, b6, b7, b8, aY, am, b9 i
	var ca, aZ, cb, a0, a1 i
	var cc, cd, ce j
	_, _, _, _, _, _, _ = a9, bk, bm, bw, bz, bC, bJ
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 != 13 {
		goto t
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	a9 = base.B2i32(w < 0)
	if w < 0 {
		goto u
	}
	an = l1 + 12
v:
	ba = *I(p.Add(a, v(u(l1))+16))
	if w < 0 {
		goto w
	}
	N = w
x:
	ao = Fn52155(m, a7, an, N)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ao != 0 {
		aY = ao
		am = N
		goto f
	}
g:
	a1 = 1
y:
	m.G0 = c + 32
	return a1
f:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if ca != 1 {
		goto z
	}
	aZ = 0
	*I(p.Add(a, v(u(l2))+12)) = aZ
	*B(p.Add(a, v(u(l2))+16)) = b(aZ)
	cb = *I(p.Add(a, u(l2)))
	Fn9058(m, cb)
	a = m.M
z:
	*I(p.Add(a, v(u(l2))+12)) = am
	*I(p.Add(a, u(l2))) = aY
	a0 = 0
	*B(p.Add(a, v(u(l2))+16)) = b(a0)
	*I(p.Add(a, v(u(l2))+4)) = am
	*I(p.Add(a, v(u(l2))+8)) = b9
	a1 = a0
	goto y
t:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if bc != 0 {
		goto h
	}
	bd = *I(p.Add(a, u(l1)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf != 5 {
		goto h
	}
	e = Fn9646(m, c+20, 389902)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	Fn7981(m, c, 254)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	bk = base.B2i32(x < 0)
	if x < 0 {
		goto A
	}
	ap = c
B:
	bl = *I(p.Add(a, v(u(c))+4))
	if x < 0 {
		goto C
	}
	aq = x
D:
	bm = Fn7953(m, e, ap, aq)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto E
	}
	bt = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bt {
		goto F
	}
	bu = *I(p.Add(a, u(c)))
	bv = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
F:
	bw = Fn7953(m, e, 1028868, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	y = 0
	t = l1 + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	bz = base.B2i32(z < y)
	if z < y {
		goto G
	}
	O = e
H:
	A = 0
	bA = *I(p.Add(a, v(u(e))+4))
	if z < y {
		goto I
	}
	h = z
J:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	bC = base.B2i32(C < 0)
	if C < 0 {
		goto K
	}
	D = C
L:
	if u(D) < u(A) {
		ax = -1
		goto i
	}
	if h != 0 {
		goto M
	}
	ay = A
N:
	if ay != -1 {
		goto O
	}
	Fn18714(m, l3, l1, 27)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	az = 0
	aj = az
	ak = az
	al = y
j:
	b6 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < b6 {
		goto P
	}
	b7 = *I(p.Add(a, u(e)))
	b8 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
P:
	if al == 0 {
		goto g
	}
	aY = aj
	am = ak
	goto f
b:
	return 0
u:
	an = a8
	goto v
w:
	N = ba
	goto x
k:
	b4 = i(*B(p.Add(a, v(u(c))+16)))
	if b4 != 1 {
		aj = ag
		ak = ah
		al = ai
		goto j
	}
	b5 = *I(p.Add(a, u(c)))
	Fn9058(m, b5)
	a = m.M
	aj = ag
	ak = ah
	al = ai
	goto j
l:
	af = 0
	ag = af
	ah = af
	ai = af
	goto k
Q:
	if ae != 0 {
		goto R
	}
	aX = 0
S:
	ag = ae
	ah = aX
	ai = base.B2i32(ae != 0)
	goto k
c:
	b0 = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < b1 {
		goto T
	}
	b2 = *I(p.Add(a, u(e)))
	b3 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto b
h:
	Fn18714(m, l3, l1, 16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto g
E:
	bo = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bp {
		goto U
	}
	bq = *I(p.Add(a, u(c)))
	br = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto c
A:
	ap = bj
	goto B
C:
	aq = bl
	goto D
O:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bI = *I(p.Add(a, v(u(l1))+8))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(aA)
	*I(p.Add(a, v(u(c))+12)) = aA
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*J(p.Add(a, u(c))) = 0
	bJ = base.B2i32(G < 0)
	if G < 0 {
		goto V
	}
	R = G
W:
	T = R - h
	bK = Fn28751(m, c, base.I32_wrap_i64(j(v(base.I64_extend_i32_u(T)*3)>>2)), 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	if bK != 0 {
		goto l
	}
	if G < 0 {
		goto X
	}
	U = t
Y:
	V = U + h
	aB = T + V
	f = U + R
	W = *I(p.Add(a, u(c)))
	n = V
	d = W
m:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(bM)), 10109072, 1))))
	if X != -2 {
		goto Z
	}
	aC = n + 1
	if aC != f {
		n = aC
		goto m
	}
	L = 0
e:
	g = aB
	k = d
	l = L
a:
	if u(f) <= u(g) {
		ac = g
		goto aa
	}
	ab = g
ab:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 10109072, 1))))
	if bT != 254 {
		goto n
	}
	aW = ab + 1
	if aW != f {
		ab = aW
		goto ab
	}
	ac = aB
aa:
	ad = k - W
	if l|base.B2i32(ad < 0) != 0 {
		goto n
	}
	if ac == 0 {
		goto o
	}
	if ac-V == T {
		goto o
	}
n:
	Fn18714(m, l3, l1, 27)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto d
	}
	goto l
G:
	O = by
	goto H
I:
	h = bA
	goto J
i:
	ay = ax
	goto N
K:
	D = bB
	goto L
M:
	bD = *I(p.Add(a, u(t)))
	if C < 0 {
		goto ac
	}
	E = t
ad:
	P = E + D
	ar = D - A
	if ar < h {
		goto p
	}
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	as = ar
	at = E + A
ae:
	F = Fn9462(m, at, bE, as-h+1)
	a = m.M
	if F == 0 {
		goto p
	}
	bF = Fn9463(m, F, O, h)
	a = m.M
	if bF == 0 {
		Q = F
		goto af
	}
	au = F + 1
	av = P - au
	if h <= av {
		as = av
		at = au
		goto ae
	}
p:
	Q = P
af:
	if Q == P {
		goto ag
	}
	aw = Q - E
ah:
	ax = aw
	goto i
ac:
	E = bD
	goto ad
ag:
	aw = -1
	goto ah
d:
	bX = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if bY != 1 {
		goto ai
	}
	bZ = *I(p.Add(a, u(c)))
	Fn9058(m, bZ)
	a = m.M
ai:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto c
V:
	R = bH
	goto W
X:
	U = bI
	goto Y
q:
	aV = 1
	g = aU + aV
	k = d
	l = aV
	goto a
r:
	g = aS
	k = aT
	l = 0
	goto a
aj:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aO)
	bQ = i(u(K) >> 2)
	*B(p.Add(a, v(u(d))+1)) = b(bQ)
	bR = i(u(K) >> 10)
	*B(p.Add(a, u(d))) = b(bR)
	aS = q + 1
	aT = d + aK + 3
	goto r
s:
	g = q
	k = d
	l = aR
	goto a
ak:
	if aM == 61 {
		goto aj
	}
	aR = 1
	goto s
al:
	aS = q + 1
	aT = aP
	goto r
am:
	aO = K << 6
	if Z < 0 {
		goto ak
	}
	if H <= -1 {
		aR = o
		goto s
	}
	aa = aO + Z
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aa)
	bO = i(u(aa) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(bO)
	bP = i(u(aa) >> 16)
	*B(p.Add(a, u(d))) = b(bP)
	aP = d + 3
	aQ = q + 1
	if u(aQ) < u(f) {
		n = aQ
		d = aP
		goto m
	}
	goto al
Z:
	o = 1
	if X < 0 {
		g = n
		k = d
		l = o
		goto a
	}
	aD = n + 1
	if u(f) <= u(aD) {
		aU = n
		goto q
	}
	r = aD
an:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(bN)), 10109072, 1))))
	if Y != -2 {
		goto ao
	}
	aE = r + 1
	if aE != f {
		r = aE
		goto an
	}
	L = o
	goto e
ao:
	if !(0 <= Y) {
		g = r
		k = d
		l = o
		goto a
	}
	aF = r + 1
	if !(u(aF) < u(f)) {
		aG = 1
		g = r + aG
		k = d
		l = aG
		goto a
	}
	s = aF
ap:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(aH)), 10109072, 1))))
	if H != -2 {
		goto aq
	}
	aI = s + 1
	if aI != f {
		s = aI
		goto ap
	}
	L = o
	goto e
aq:
	aJ = Y<<6 + X<<12
	if H < 0 {
		goto ar
	}
	K = aJ + H
	aK = -1
as:
	aL = s + 1
	if u(f) <= u(aL) {
		aU = s
		goto q
	}
	q = aL
at:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(aM)), 10109072, 1))))
	if Z != -2 {
		goto am
	}
	aN = q + 1
	if aN != f {
		q = aN
		goto at
	}
	L = o
	goto e
ar:
	if aH != 61 {
		g = s
		k = d
		l = o
		goto a
	}
	K = aJ
	aK = -2
	goto as
o:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ae = Fn52155(m, bV, W, ad)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
	goto Q
R:
	aX = ad
	goto S
}
func Fn21407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, c, Z, q, z, aa, ab, ac, ad, ae, af, A, ag, ah, ai, aj i
	var k, ak, r, al, am, an, e, C, D, s, n, ao, t, ap, aq, ar i
	var d, E, F, as, at, au, G, K, f, av, aw, ax, ay, az, aA, L i
	var aB, aC, aD, aE, w, aF, N, o, aG, O, P, aH, aI, Q, aJ, R i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, l, aW, S, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var T, be, bf, bg, bh, bi, x, bj, bk, bl, bm, bn, U, bo, bp, V i
	var bq, br, bs, bt, bu, g i
	var y, W, bv, X, bw, bx, by, bz j
	_, _, _, _ = aD, bh, bk, bt
	Y = m.G0
	c = Y - 1088
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1168, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	aa = *I(p.Add(a, u(q)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto h
	}
	ae = Fn21408(m, l0, l1, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = ae
b:
	m.G0 = c + 1088
	return g
h:
	A = 1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 97, 1))))
	if ah != A {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 99943
	Fn52178(m, 3999, 0, c)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		g = A
		goto b
	}
a:
	return 0
i:
	aj = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+1080)), 0, 2))) = h(aj)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1072)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1064)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1056, 8))) = y
	k = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = k
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	r = *I(p.Add(a, v(u(k))+4))
	if u(ak-r) < 32 {
		goto j
	}
	*I(p.Add(a, v(u(k))+4)) = r + 32
	e = r
k:
	if e == 0 {
		goto g
	}
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = W
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(C)
	D = 10269440
	*I(p.Add(a, u(e))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = W
	s = 1
	if z&s != 0 {
		goto l
	}
	K = D
	f = e
m:
	av = *I(p.Add(a, v(u(l0))+1024))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 64, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, f, l0, c+1056, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		g = s
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+1024))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 1168, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, L, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = base.B2i32(l1 != l0)
	if l1 != l0 {
		goto d
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 598, 1))))
	if aF != 0 {
		goto d
	}
	N = *I(p.Add(a, v(u(l3))+528))
	if N == 0 {
		goto d
	}
	o = N
n:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 25, 1))))
	if aG != 0 {
		goto o
	}
	O = 1
	P = 0
	aH = Fn27396(m, o, l0, P, P, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		g = O
		goto b
	}
o:
	Q = *I(p.Add(a, u(o)))
	if Q != 0 {
		o = Q
		goto n
	}
d:
	if l2 == 0 {
		goto p
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 1))))
	if aJ != 1 {
		goto q
	}
	R = l2 + 44
r:
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+32)) = 7
	*J(p.Add(a, v(u(c))+48)) = -1
	*I(p.Add(a, v(u(c))+8)) = 10229732
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, v(u(c))+40)) = aK
	aL = 0
	*B(p.Add(a, v(u(c))+36)) = b(aL)
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = aM
	*I(p.Add(a, v(u(c))+12)) = l0
	*I(p.Add(a, v(u(c))+16)) = l1
	*B(p.Add(a, v(u(c))+37)) = b(w)
	aN = *I(p.Add(a, v(u(l0))+1024))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 1168, 4)))
	*I(p.Add(a, v(u(c))+28)) = aO
	if l1 != l0 {
		goto s
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 140, 4)))
	*B(p.Add(a, v(u(c))+36)) = b(base.B2i32(aP != 0))
s:
	aQ = Fn21409(m, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto c
	}
t:
	if l1 != l0 {
		goto e
	}
	if z&1 != 0 {
		goto e
	}
	T = 0
	*B(p.Add(a, v(u(c))+24)) = b(T)
	*I(p.Add(a, v(u(c))+20)) = 1024
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*I(p.Add(a, v(u(c))+12)) = T
	*I(p.Add(a, v(u(c))+8)) = c + 25
	be = *I(p.Add(a, v(u(l1))+1024))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 64, 4)))
	Fn25513(m, bf, l0, c+8, 1033)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	bh = Fn9813(m, c+8, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto f
	}
	x = 0
	bj = *I(p.Add(a, v(u(c))+8))
	bk = Fn24115(m, l0, 1003, x, x, bj, x)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	bp = i(*B(p.Add(a, v(u(c))+24)))
	if bp != 1 {
		goto e
	}
	V = 0
	*I(p.Add(a, v(u(c))+20)) = V
	*B(p.Add(a, v(u(c))+24)) = b(V)
	bq = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, bq)
	a = m.M
e:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 44, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = 0
	goto b
j:
	al = Fn52150(m, k, 32)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		e = al
		goto k
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = 1
	goto b
u:
	Fn10997(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n = *I(p.Add(a, v(u(l0))+12))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, v(u(n))+4))
	if u(ao-t) < 40 {
		goto v
	}
	*I(p.Add(a, v(u(n))+4)) = t + 40
	d = t
w:
	if d == 0 {
		g = s
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+1024))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1168, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 1))))
	if as == 0 {
		goto u
	}
	bv = *J(p.Add(a, v(u(F))+8))
	at = *I(p.Add(a, v(u(E))+64))
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))) = b(au)
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = e
	*I(p.Add(a, v(u(d))+4)) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = bv
	G = 10229376
	*I(p.Add(a, u(d))) = G
	K = G
	f = d
	goto m
v:
	ap = Fn52150(m, n, 40)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		d = ap
		goto w
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 52, 4)))
	m.T0[bb].(func(*base.Module, i, i))(m, f, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto g
q:
	if l1 == l0 {
		goto x
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4304, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	aU = Fn21410(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto c
	}
x:
	l = 0
	*H(p.Add(a, v(u(c))+68)) = h(l)
	*I(p.Add(a, v(u(c))+64)) = l
	*I(p.Add(a, v(u(c))+40)) = l
	*I(p.Add(a, v(u(c))+32)) = 7
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = aW
	S = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(c))+44)) = S
	*I(p.Add(a, v(u(c))+12)) = l0
	*I(p.Add(a, v(u(c))+16)) = l1
	*B(p.Add(a, v(u(c))+37)) = b(w)
	aX = *I(p.Add(a, v(u(l0))+1024))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 1168, 4)))
	*I(p.Add(a, v(u(c))+28)) = aY
	*I(p.Add(a, v(u(c))+24)) = l3
	bw = *J(p.Add(a, v(u(l2))+12))
	aZ = *I(p.Add(a, v(u(l2))+20))
	a0 = i(*B(p.Add(a, v(u(l2))+42)))
	a1 = i(*H(p.Add(a, v(u(l2))+40)))
	a2 = *I(p.Add(a, v(u(l2))+44))
	a3 = *I(p.Add(a, v(u(l2))+4))
	bx = *J(p.Add(a, v(u(l2))+32))
	a4 = *I(p.Add(a, v(u(l2))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(c))+8)) = 10229892
	*I(p.Add(a, v(u(c))+80)) = a4
	*J(p.Add(a, v(u(c))+88)) = bx
	*I(p.Add(a, v(u(c))+100)) = a3
	*I(p.Add(a, v(u(c))+108)) = a2
	*H(p.Add(a, v(u(c))+96)) = h(a1)
	*B(p.Add(a, v(u(c))+104)) = b(a0)
	*I(p.Add(a, v(u(c))+56)) = aZ
	*J(p.Add(a, v(u(c))+48)) = bw
	by = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 128, 8)))
	*J(p.Add(a, v(u(c))+72)) = by
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 140, 4)))
	*B(p.Add(a, v(u(c))+36)) = b(base.B2i32(a5 != l))
	a6 = Fn21409(m, c+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto c
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 72, 4)))
	if a9 != 3 {
		goto t
	}
	goto c
p:
	R = w<<2 + 10229360
	goto r
f:
	bm = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if bn != 1 {
		goto y
	}
	U = 0
	*I(p.Add(a, v(u(c))+20)) = U
	*B(p.Add(a, v(u(c))+24)) = b(U)
	bo = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, bo)
	a = m.M
y:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
}
func Fn22198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aC, c, d, aD, g, aE, ac, aF, ad, aG, ae, aH, aI, aJ, aK, aL i
	var e, aM, aN, w, af, aO, x, ag, h, ah, y, aP, aQ, aR, ai, n i
	var aS, z, A, aT, aU, C, aj, q, ak, D, al, E, aV, F, G, aW i
	var H, K, aX, aY, aZ, a0, a1, am, an, ao, a2, L, a3, r, s, N i
	var ap, aq, ar, as, O, a4, a5, a6, a7, at, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, f, bH, bI i
	var P, au, bJ, Q, av, l, aw, R, bK, bL, bM, ax, o, bN, S, T i
	var bO, bP, U, ay, t, az, V, aA, W, bQ, X, Y, bR, Z, aa, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, ab, aB i
	var b1, b2 j
	_, _, _, _, _, _, _, _, _, _, _, _ = aX, a0, bb, bh, bl, br, bv, bB, bS, bV, bX, bZ
	aC = m.G0
	c = aC - 464
	m.G0 = c
	d = Fn24176(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = Fn52206(m, l2, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	aB = 1
o:
	m.G0 = c + 464
	return aB
a:
	return 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = l8
	ac = Fn9444(m, g, l2, l7, l8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ad = l2 + -1
	if u(ad) <= u(ac) {
		ab = 1
		goto b
	}
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+ad)), 0, 1))) = b(aG)
	ae = Fn24176(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 84, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, ae)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto p
	}
	e = Fn9626(m, c+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	af = Fn64572(m, aN, 65536, w, w)
	a = m.M
	if af == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 1
q:
	aO = *I(p.Add(a, u(e)))
	x = 0
	ag = Fn64572(m, aO, 2, x, x)
	a = m.M
	if ag == x {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 11058
r:
	h = 54
s:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[69]))), 0, 1))))
	if ah == 47 {
		goto e
	}
	if ah == 92 {
		goto e
	}
	h = h + -1
	goto s
b:
	Fn9058(m, g)
	a = m.M
	aB = ab
	goto o
f:
	ab = 1
	goto b
t:
	bZ = Fn9629(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto f
p:
	*I(p.Add(a, v(u(c))+20)) = l5
	*I(p.Add(a, v(u(c))+16)) = 1409169
	am = 0
	*I(p.Add(a, v(u(c))+24)) = am
	an = c + 64
	ao = 16
	a2 = m.G0
	L = a2 - ao
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4))) = c + ao
	if l4 == am {
		O = an
		goto g
	}
	a3 = *I(p.Add(a, v(u(L))+12))
	r = an
	s = l4
	N = a3
h:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ap)
	if ap == 0 {
		goto u
	}
	aq = 1
	r = r + aq
	s = s + aq
	goto h
e:
	y = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&70373039669248 == 0 {
		n = y
		goto c
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[70]))), 0, 1))))
	if aP != 112 {
		n = y
		goto c
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[71]))), 0, 1))))
	if aQ != 108 {
		n = y
		goto c
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[72]))), 0, 1))))
	if aR == 95 {
		goto v
	}
	ai = 0
w:
	n = ai
c:
	if n == 0 {
		goto i
	}
	aS = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, aS, 512, z, z)
	a = m.M
	if A == z {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	aT = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aT
i:
	aU = *I(p.Add(a, u(e)))
	C = 0
	aj = Fn64572(m, aU, 128, C, C)
	a = m.M
	if aj == C {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 1332
x:
	q = 50
y:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[72]))), 0, 1))))
	if ak == 47 {
		goto j
	}
	if ak == 92 {
		goto j
	}
	D = -1
	al = q + D
	if al != D {
		q = al
		goto y
	}
	E = D
z:
	aV = *I(p.Add(a, u(e)))
	F = 0
	G = Fn64572(m, aV, 64, F, F)
	a = m.M
	if G == F {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 49 - E
	*I(p.Add(a, u(G))) = E + 508620
A:
	aW = *I(p.Add(a, u(e)))
	H = 0
	K = Fn64572(m, aW, 256, H, H)
	a = m.M
	if K == H {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 15
	*I(p.Add(a, u(K))) = 341532
B:
	*I(p.Add(a, v(u(c))+32)) = g
	aX = Fn9627(m, e, 11058, c+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto C
	}
	goto t
v:
	ai = 305676
	goto w
C:
	aZ = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn9629(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
j:
	E = q
	goto z
D:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 88, 4)))
	m.T0[a6].(func(*base.Module, i))(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	at = c + 64
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a9 = *I(p.Add(a, u(d)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 48, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i, i, i) i)(m, d, at, O-at, a8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if l6 == 0 {
		goto E
	}
	bd = Fn9478(m, l6)
	a = m.M
	be = *I(p.Add(a, k[73]))
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 48, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i, i) i)(m, d, l6, bd, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
F:
	if l3 == 0 {
		goto G
	}
	bn = Fn9478(m, l3)
	a = m.M
	bo = *I(p.Add(a, k[73]))
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 48, 4)))
	br = m.T0[bq].(func(*base.Module, i, i, i, i) i)(m, d, l3, bn, bo)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
H:
	bx = 0
	by = *I(p.Add(a, k[73]))
	bz = *I(p.Add(a, u(d)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 48, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i, i, i) i)(m, d, g, ac, by)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, u(d)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 92, 4)))
	bF = m.T0[bE].(func(*base.Module, i) i)(m, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		ab = bx
		goto b
	}
	f = Fn9626(m, c+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = 0
	au = Fn64572(m, bI, 65536, P, P)
	a = m.M
	if au == P {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1
I:
	bJ = *I(p.Add(a, u(f)))
	Q = 0
	av = Fn64572(m, bJ, 2, Q, Q)
	a = m.M
	if av == Q {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 10750
J:
	l = 54
K:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[69]))), 0, 1))))
	if aw == 47 {
		goto k
	}
	if aw == 92 {
		goto k
	}
	l = l + -1
	goto K
g:
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(a4)
	goto D
L:
	O = r
	goto g
u:
	ar = N + 4
	*I(p.Add(a, v(u(L))+12)) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if as != 0 {
		s = as
		N = ar
		goto h
	}
	goto L
E:
	bj = *I(p.Add(a, u(d)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 24, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto F
G:
	bt = *I(p.Add(a, u(d)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 24, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto H
k:
	R = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&70373039669248 == 0 {
		o = R
		goto d
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[70]))), 0, 1))))
	if bK != 112 {
		o = R
		goto d
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[71]))), 0, 1))))
	if bL != 108 {
		o = R
		goto d
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[72]))), 0, 1))))
	if bM == 95 {
		goto M
	}
	ax = 0
N:
	o = ax
d:
	if o == 0 {
		goto l
	}
	bN = *I(p.Add(a, u(f)))
	S = 0
	T = Fn64572(m, bN, 512, S, S)
	a = m.M
	if T == S {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = o
	bO = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = bO
l:
	bP = *I(p.Add(a, u(f)))
	U = 0
	ay = Fn64572(m, bP, 128, U, U)
	a = m.M
	if ay == U {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 1353
O:
	t = 50
P:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[72]))), 0, 1))))
	if az == 47 {
		goto m
	}
	if az == 92 {
		goto m
	}
	V = -1
	aA = t + V
	if aA != V {
		t = aA
		goto P
	}
	W = V
Q:
	bQ = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bQ, 64, X, X)
	a = m.M
	if Y == X {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 49 - W
	*I(p.Add(a, u(Y))) = W + 508620
R:
	bR = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, bR, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 15
	*I(p.Add(a, u(aa))) = 341532
S:
	*I(p.Add(a, u(c))) = g
	bS = Fn9627(m, f, 10750, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto T
	}
	bX = Fn9629(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto f
M:
	ax = 305676
	goto N
T:
	bU = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = Fn9629(m, f)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
m:
	W = t
	goto Q
}
func Fn22727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, aF, c, aG, s, aH, aj, aI, aJ, aK, d, aL, aM, y, ak, aN i
	var z, al, f, am, A, aO, aP, aQ, an, n, aR, C, D, aS, aT, E i
	var ao, t, ap, F, aq, G, aU, H, K, aV, L, N, aW, aX, aY, aZ i
	var a0, g, a1, h, a2, a3, a4, a5, a6, a7, a8, a9, ar, ba, bb, bc i
	var bd, be, o, bf, as, bg, bh, bi, q, bj, bk, at, O, bl, bm, bn i
	var bo, P, Q, bp, bq, br, e, bs, bt, R, au, bu, T, av, l, aw i
	var V, bv, bw, bx, ax, r, by, W, X, bz, bA, Y, ay, w, az, Z i
	var aA, aB, aC, aa, bB, ab, ac, bC, aD, ad, bD, ae, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, aE, bN, bO, af, ag, ah, ai i
	var bP, bQ, bR j
	_, _, _, _, _, _, _, _, _, _ = aW, aZ, bh, bj, br, bF, bI, bK, bM, bN
	x = 0
	aF = m.G0
	c = aF - 48
	m.G0 = c
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if aG != 0 {
		ai = x
		goto b
	}
	s = l1 + 1084
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aH == 0 {
		ai = x
		goto b
	}
	aj = Fn22698(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn22711(m, x, l1, s, 2, l4, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto p
	}
	d = Fn9626(m, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = 0
	ak = Fn64572(m, aM, 65536, y, y)
	a = m.M
	if ak == y {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 2
q:
	aN = *I(p.Add(a, u(d)))
	z = 0
	al = Fn64572(m, aN, 2, z, z)
	a = m.M
	if al == z {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 10980
r:
	f = 57
s:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[74]))), 0, 1))))
	if am == 47 {
		goto f
	}
	if am == 92 {
		goto f
	}
	f = f + -1
	goto s
b:
	m.G0 = c + 48
	return ai
a:
	return 0
c:
	ai = ah & ag
	goto b
g:
	af = 0
	*B(p.Add(a, u(s))) = b(af)
	ag = af
	ah = af
	goto c
t:
	bN = Fn9629(m, d)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto g
p:
	g = Fn9646(m, c+32, s)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = Fn22723(m, aj, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto u
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a7 {
		goto v
	}
	a8 = *I(p.Add(a, u(g)))
	a9 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
v:
	if h != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1152, 4))) = 8
h:
	aE = 0
	ag = aE
	ah = aE
	goto c
f:
	A = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&567489805287424 == 0 {
		n = A
		goto d
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[75]))), 0, 1))))
	if aO != 112 {
		n = A
		goto d
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[76]))), 0, 1))))
	if aP != 108 {
		n = A
		goto d
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[77]))), 0, 1))))
	if aQ == 95 {
		goto x
	}
	an = 0
y:
	n = an
d:
	if n == 0 {
		goto i
	}
	aR = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aR, 512, C, C)
	a = m.M
	if D == C {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = n
	aS = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = aS
i:
	aT = *I(p.Add(a, u(d)))
	E = 0
	ao = Fn64572(m, aT, 128, E, E)
	a = m.M
	if ao == E {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 550
z:
	t = 53
A:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[77]))), 0, 1))))
	if ap == 47 {
		goto j
	}
	if ap == 92 {
		goto j
	}
	F = -1
	aq = t + F
	if aq != F {
		t = aq
		goto A
	}
	G = F
B:
	aU = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, aU, 64, H, H)
	a = m.M
	if K == H {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 52 - G
	*I(p.Add(a, u(K))) = G + 507718
C:
	aV = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, aV, 256, L, L)
	a = m.M
	if N == L {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 31
	*I(p.Add(a, u(N))) = 485930
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
	aW = Fn9627(m, d, 10980, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto E
	}
	goto t
x:
	an = 305676
	goto y
E:
	aY = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = Fn9629(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
j:
	G = t
	goto B
u:
	a3 = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a4 {
		goto F
	}
	a5 = *I(p.Add(a, u(g)))
	a6 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, c+32, ar, 859213, 20)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if bb != 0 {
		goto k
	}
	Fn15659(m, c+30, ar, 827511, 19)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = i(*B(p.Add(a, v(u(c))+30)))
	if bd != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l1))+1152)) = 16
k:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if be == 1 {
		*I(p.Add(a, v(u(l1))+1152)) = 4
		goto h
	}
	o = l1 + 3128
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bf&15 != 0 {
		goto G
	}
	as = 0
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(as), base.Ui32(i(10))))
	if bg == as {
		goto H
	}
G:
	bh = Fn9547(m, o, 0)
	a = m.M
H:
	bi = *I(p.Add(a, v(u(l1))+1080))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bi
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
	q = *I(p.Add(a, u(l2)))
	if q == h {
		bj = Fn9550(m, o)
		a = m.M
		goto h
	}
	if q != 0 {
		goto I
	}
	P = 0
	Q = h
l:
	bp = Fn22699(m, aj, P, Q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn9550(m, o)
	a = m.M
	ag = bp
	ah = 1
	goto c
J:
	e = Fn9626(m, c+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = 0
	au = Fn64572(m, bt, 65536, R, R)
	a = m.M
	if au == R {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 2
K:
	bu = *I(p.Add(a, u(e)))
	T = 0
	av = Fn64572(m, bu, 2, T, T)
	a = m.M
	if av == T {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 10980
L:
	l = 57
M:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[74]))), 0, 1))))
	if aw == 47 {
		goto m
	}
	if aw == 92 {
		goto m
	}
	l = l + -1
	goto M
I:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if bk <= -1 {
		goto N
	}
	O = q
O:
	bl = Fn22711(m, h, l1, O, 2, l5, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto J
	}
	bn = *I(p.Add(a, u(l3)))
	bo = *I(p.Add(a, u(l2)))
	P = bo
	Q = bn
	goto l
N:
	at = *I(p.Add(a, u(q)))
	if at == 0 {
		P = q
		Q = h
		goto l
	}
	O = at
	goto O
m:
	V = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&567489805287424 == 0 {
		r = V
		goto e
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[75]))), 0, 1))))
	if bv != 112 {
		r = V
		goto e
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[76]))), 0, 1))))
	if bw != 108 {
		r = V
		goto e
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[77]))), 0, 1))))
	if bx == 95 {
		goto P
	}
	ax = 0
Q:
	r = ax
e:
	if r == 0 {
		goto n
	}
	by = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, by, 512, W, W)
	a = m.M
	if X == W {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = r
	bz = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = bz
n:
	bA = *I(p.Add(a, u(e)))
	Y = 0
	ay = Fn64572(m, bA, 128, Y, Y)
	a = m.M
	if ay == Y {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 592
R:
	w = 53
S:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[77]))), 0, 1))))
	if az == 47 {
		goto o
	}
	if az == 92 {
		goto o
	}
	Z = -1
	aA = w + Z
	if aA != Z {
		w = aA
		goto S
	}
	aB = Z
T:
	aC = aB + 507718
	aa = 0
	bB = *I(p.Add(a, u(e)))
	ab = Fn64572(m, bB, 64, aa, aa)
	a = m.M
	if ab == aa {
		goto U
	}
	if aC != 0 {
		goto V
	}
	ac = 9359917
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ac
	bC = Fn9478(m, ac)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = bC
U:
	aD = 485930
	ad = 0
	bD = *I(p.Add(a, u(e)))
	ae = Fn64572(m, bD, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = aD
	bE = Fn9478(m, aD)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = bE
X:
	*I(p.Add(a, v(u(c))+16)) = O
	bF = Fn9627(m, e, 10980, c+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto Y
	}
	bK = Fn9629(m, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9550(m, o)
	a = m.M
	goto g
P:
	ax = 305676
	goto Q
Y:
	bH = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = Fn9629(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
o:
	aB = w
	goto T
V:
	ac = aC
	goto W
}
func Fn23142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, d, h, C, j, b, c, D, E, f, k, l, n, F, o, G i
	var H, q, r, s, t, w, J, g, x, e, K, y, L, z, N, A i
	B = m.G0
	d = B - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	if l1 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	j = 0
	b = j
	c = j
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+b)), 0, 4)))
	if D != l2 {
		goto c
	}
	Fn23140(m, l0, d+12, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(l1))+4))
	k = f + -1
	*I(p.Add(a, v(u(l1))+4)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1672, 4)))
	n = (f-c)<<2 + -4
	if n == 0 {
		goto e
	}
	F = *I(p.Add(a, u(l1)))
	o = F + b
	base.MemoryCopy(m, o, o+4, n)
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	H = *I(p.Add(a, v(u(l2))+1672))
	q = *I(p.Add(a, v(u(l2))+1668))
	r = H + q
	s = (G - r) << 2
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = 2
	base.MemoryCopy(m, t+q<<(uint(w)%32), t+r<<(uint(w)%32), s)
f:
	if u(k) <= u(c) {
		goto g
	}
	J = *I(p.Add(a, u(l1)))
	g = J + b
	x = c ^ -1 + f
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1664, 4)))
	y = -1
	*I(p.Add(a, v(u(e))+1664)) = K + y
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1668, 4)))
	*I(p.Add(a, v(u(e))+1668)) = L - l
	z = x + y
	if z != 0 {
		g = g + 4
		x = z
		goto h
	}
g:
	N = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = N - l
a:
	m.G0 = d + 16
	return
c:
	A = c + 1
	if h != A {
		b = b + 4
		c = A
		goto b
	}
	goto a
d:
	return
}
func Fn23147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, c, au, K, av, G, q, aw, ax, ay, az, aA, r, aB, s, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, t, aO, w, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, x, a1, y, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, L, bh, d, N i
	var e, O, P, bi, D, z, Q, R, T, bj, bk, bl, bm, V, f, bn i
	var g, W, X, bo, E, A, Y, Z, aa, bp, bq, br, bs, ab, ac, ad i
	var bt, ae, af, ag, ah, ai, aj, bu, ak, l, n, al, am, bv, F, C i
	var an, ao, ap, bw, bx, by, bz, aq, bA, bB, ar, bC, bD, bE, bF, o i
	var as, bG, bH, bI, bJ, bK, bL, bM, bN j
	at = m.G0
	c = at - 2128
	m.G0 = c
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2120, 8))) = as
	*J(p.Add(a, v(u(c))+2112)) = as
	base.MemoryFill(m, c+1696, i(0), i(413))
	*J(p.Add(a, v(u(c))+1688)) = 0
	base.MemoryFill(m, c+1272, i(0), i(413))
	*J(p.Add(a, v(u(c))+1264)) = 0
	base.MemoryFill(m, c+848, i(0), i(413))
	*J(p.Add(a, v(u(c))+840)) = 0
	base.MemoryFill(m, c+424, i(0), i(413))
	base.MemoryFill(m, c+30, i(0), i(393))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if au == 0 {
		goto g
	}
	K = 0
	Fn52178(m, 1192, K, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 1
c:
	m.G0 = c + 2128
	return o
g:
	G = 1
	switch l1 + -5 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		o = G
		goto c
	case 3:
		goto j
	default:
	}
	if l1 != 15 {
		o = G
		goto c
	}
	q = Fn11138(m, c+16, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn50429(m, q, c+30)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto k
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < be {
		goto b
	}
	bf = *I(p.Add(a, u(q)))
	Fn9058(m, bf)
	a = m.M
b:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if bg == 0 {
		goto l
	}
	L = 0
	Fn52178(m, 1223, L, L)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		o = G
		goto c
	}
a:
	return 0
h:
	x = Fn11138(m, c+16, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = Fn11138(m, c+4, l3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	Fn50492(m, 1, x, y, c+30)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto m
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < ba {
		goto n
	}
	bb = *I(p.Add(a, u(y)))
	Fn9058(m, bb)
	a = m.M
n:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bc {
		goto b
	}
	bd = *I(p.Add(a, u(x)))
	Fn9058(m, bd)
	a = m.M
	goto b
i:
	t = Fn11138(m, c+16, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = Fn11138(m, c+4, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	Fn50492(m, 2, t, w, c+30)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto o
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aX {
		goto p
	}
	aY = *I(p.Add(a, u(w)))
	Fn9058(m, aY)
	a = m.M
p:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aZ {
		goto b
	}
	a0 = *I(p.Add(a, u(t)))
	Fn9058(m, a0)
	a = m.M
	goto b
j:
	r = Fn11138(m, c+16, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = Fn11138(m, c+4, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	Fn49291(m, r, s, c+30)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto q
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aK {
		goto r
	}
	aL = *I(p.Add(a, u(s)))
	Fn9058(m, aL)
	a = m.M
r:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aM {
		goto b
	}
	aN = *I(p.Add(a, u(r)))
	Fn9058(m, aN)
	a = m.M
	goto b
k:
	ay = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < az {
		goto s
	}
	aA = *I(p.Add(a, u(q)))
	Fn9058(m, aA)
	a = m.M
s:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
f:
	aH = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aI {
		goto t
	}
	aJ = *I(p.Add(a, u(r)))
	Fn9058(m, aJ)
	a = m.M
t:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
q:
	aE = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aF {
		goto u
	}
	aG = *I(p.Add(a, u(s)))
	Fn9058(m, aG)
	a = m.M
u:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto f
e:
	aU = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aV {
		goto v
	}
	aW = *I(p.Add(a, u(t)))
	Fn9058(m, aW)
	a = m.M
v:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
o:
	aR = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aS {
		goto w
	}
	aT = *I(p.Add(a, u(w)))
	Fn9058(m, aT)
	a = m.M
w:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto e
d:
	a7 = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < a8 {
		goto x
	}
	a9 = *I(p.Add(a, u(x)))
	Fn9058(m, a9)
	a = m.M
x:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
m:
	a4 = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < a5 {
		goto y
	}
	a6 = *I(p.Add(a, u(y)))
	Fn9058(m, a6)
	a = m.M
y:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto d
l:
	d = c + 1716
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(N)
	e = N
z:
	O = d + e
	if e == 192 {
		goto A
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[78]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(P)
	if P != 0 {
		e = e + 1
		goto z
	}
B:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	D = 0
	z = e + 8
C:
	Q = d + z
	if D == 192 {
		goto D
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[78]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	T = 1
	if R != 0 {
		D = D + T
		z = z + T
		goto C
	}
E:
	bk = z + -5
	*H(p.Add(a, u(d))) = h(bk)
	bl = i(*H(p.Add(a, v(u(d))+2)))
	bm = z - bl + -8
	*H(p.Add(a, v(u(d))+4)) = h(bm)
	*I(p.Add(a, v(u(c))+2116)) = 885
	*I(p.Add(a, v(u(c))+2112)) = 512845
	V = 0
	*I(p.Add(a, v(u(c))+1712)) = V
	*J(p.Add(a, v(u(c))+1696)) = 0
	f = c + 1292
	bn = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(bn)
	g = V
F:
	W = f + g
	if g == 192 {
		goto G
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W+7)), 0, 1))) = b(X)
	if X != 0 {
		g = g + 1
		goto F
	}
H:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	E = 0
	A = g + 8
I:
	Y = f + A
	if E == 192 {
		goto J
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(k[78]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(Z)
	aa = 1
	if Z != 0 {
		E = E + aa
		A = A + aa
		goto I
	}
K:
	bq = A + -5
	*H(p.Add(a, u(f))) = h(bq)
	br = i(*H(p.Add(a, v(u(f))+2)))
	bs = A - br + -8
	*H(p.Add(a, v(u(f))+4)) = h(bs)
	*I(p.Add(a, v(u(c))+1692)) = 887
	*I(p.Add(a, v(u(c))+1688)) = 512845
	*I(p.Add(a, v(u(c))+1288)) = 0
	*J(p.Add(a, v(u(c))+1272)) = 4294967296
	ab = i(*B(p.Add(a, v(u(c))+36)))
	if u(ab+-5) < 4 {
		goto L
	}
	if ab != 15 {
		goto M
	}
L:
	ac = i(*H(p.Add(a, v(u(c))+30)))
	ad = i(*H(p.Add(a, v(u(c))+34)))
	af = ad
	ag = ac + ad + 1
	ah = ac
N:
	ai = ag & 65535
	if ai == 0 {
		goto O
	}
	base.MemoryCopy(m, c+874, c+36, ai)
O:
	*H(p.Add(a, v(u(c))+868)) = h(ah)
	*H(p.Add(a, v(u(c))+872)) = h(af)
	*I(p.Add(a, v(u(c))+1268)) = 889
	*I(p.Add(a, v(u(c))+1264)) = 512845
	aj = 0
	*I(p.Add(a, v(u(c))+864)) = aj
	*J(p.Add(a, v(u(c))+848)) = 4294967306
	bu = i(*H(p.Add(a, v(u(c))+32)))
	*H(p.Add(a, v(u(c))+870)) = h(bu)
	ak = 1
	l = c + 444
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(ak)
	n = aj
P:
	al = l + n
	if n == 192 {
		goto Q
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[78]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(al+7)), 0, 1))) = b(am)
	if am != 0 {
		n = n + 1
		goto P
	}
R:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	F = 0
	C = n + 8
S:
	an = l + C
	if F == 192 {
		goto T
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[78]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(ao)
	ap = 1
	if ao != 0 {
		F = F + ap
		C = C + ap
		goto S
	}
U:
	bx = C + -5
	*H(p.Add(a, u(l))) = h(bx)
	by = i(*H(p.Add(a, v(u(l))+2)))
	bz = C - by + -8
	*H(p.Add(a, v(u(l))+4)) = h(bz)
	*I(p.Add(a, v(u(c))+844)) = 891
	*I(p.Add(a, v(u(c))+840)) = 512845
	aq = 0
	*I(p.Add(a, v(u(c))+440)) = aq
	*J(p.Add(a, v(u(c))+424)) = 4294967296
	*I(p.Add(a, v(u(c))+856)) = aq
	*I(p.Add(a, v(u(c))+860)) = c + 1280
	*I(p.Add(a, v(u(c))+1284)) = c + 1704
	*I(p.Add(a, v(u(c))+1708)) = c + 432
	*I(p.Add(a, v(u(c))+436)) = c + 2124
	*I(p.Add(a, v(u(c))+2120)) = 4
	*I(p.Add(a, v(u(c))+1280)) = c + 848
	*I(p.Add(a, v(u(c))+1704)) = c + 1272
	*I(p.Add(a, v(u(c))+432)) = c + 1696
	*I(p.Add(a, v(u(c))+2124)) = c + 424
	bN = j(*U(p.Add(a, v(u(l0))+1500)))
	bA = Fn15020(m, l0+776, c+2120, bN)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		o = ak
		goto c
	}
	ar = 1
	bC = Fn15141(m, l0, ar)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		o = ar
		goto c
	}
	bE = Fn25108(m, l0, l2, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	o = bE
	goto c
A:
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(bi)
	goto B
D:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bj)
	goto E
G:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W+7)), 0, 1))) = b(bo)
	goto H
J:
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(bp)
	goto K
M:
	bt = i(*H(p.Add(a, v(u(c))+34)))
	ae = i(*H(p.Add(a, v(u(c))+30)))
	af = bt
	ag = ae
	ah = ae
	goto N
Q:
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al+7)), 0, 1))) = b(bv)
	goto R
T:
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(bw)
	goto U
}
func Fn24866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 109 < b {
		goto c
	}
	if b == 34 {
		goto d
	}
	if b == 91 {
		goto e
	}
	if b != 102 {
		goto b
	}
	Fn24867(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
b:
	Fn24873(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
e:
	Fn24872(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	Fn24871(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	Fn24870(m, l0, l1, l2, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
c:
	if b == 123 {
		goto f
	}
	if b == 116 {
		goto g
	}
	if b != 110 {
		goto b
	}
	Fn24868(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
g:
	Fn24869(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
}
func Fn24871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, W, X, Y, Z, z, e, c, aa, A, C, ab, D, ac, ad, o i
	var d, q, f, ae, E, r, af, ag, ah, F, s, t, ai, G, K, aj i
	var ak, al, w, x, b, g, am, L, y, an, N, ao, ap, aq, ar, O i
	var k, l, as, P, Q, at, au, av, R, aw, n, ax i
	var S, T, U j
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = V + 1
	W = Fn17618(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 16
		Y = *I(p.Add(a, u(l1)))
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = Y - Z
		return
	}
	z = *I(p.Add(a, u(l1)))
	e = z
	c = z
g:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	A = aa + -9
	if 23 < u(A) {
		goto c
	}
	if i(1)<<(uint(A)%32)&8388627 == 0 {
		goto c
	}
	C = 1
	e = e + C
	c = c + C
	goto g
b:
	return
c:
	*I(p.Add(a, u(l1))) = e
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if ab != 0 {
		goto a
	}
	D = i(*B(p.Add(a, u(c))))
	if D == 125 {
		goto h
	}
	if D != 34 {
		R = e
		goto d
	}
	S = 0
i:
	Fn24870(m, l0, l1, l2, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+24))
	if ad != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	d = o
	q = o + 1
	f = o
j:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	E = ae + -9
	if 23 < u(E) {
		goto e
	}
	if i(1)<<(uint(E)%32)&8388627 == 0 {
		goto e
	}
	r = 1
	d = d + r
	q = q + r
	f = f + r
	goto j
h:
	*I(p.Add(a, u(l1))) = c + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 8))) = U
	ax = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(n+-2)), 0, 2))) = h(ax)
	*J(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 4))) = 0
	return
a:
	return
d:
	*I(p.Add(a, v(u(l0))+24)) = 4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = R - aw
	return
k:
	R = k
	goto d
e:
	*I(p.Add(a, u(l1))) = f
	af = *I(p.Add(a, v(u(l0))+24))
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, u(d))))
	if ag != 58 {
		*I(p.Add(a, v(u(l0))+24)) = 5
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f - ah
		return
	}
	F = d + 1
	*I(p.Add(a, u(l1))) = F
	s = F
	t = q
l:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	G = ai + -9
	if 23 < u(G) {
		goto m
	}
	if i(1)<<(uint(G)%32)&8388627 != 0 {
		K = 1
		s = s + K
		t = t + K
		goto l
	}
m:
	*I(p.Add(a, u(l1))) = t
	aj = *I(p.Add(a, v(u(l0))+24))
	if aj != 0 {
		goto a
	}
	Fn24866(m, l0, l1, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+24))
	if al != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	x = w + 1
	b = w
	g = w
n:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	L = am + -9
	if 23 < u(L) {
		goto o
	}
	if i(1)<<(uint(L)%32)&8388627 != 0 {
		y = 1
		x = x + y
		b = b + y
		g = g + y
		goto n
	}
o:
	*I(p.Add(a, u(l1))) = g
	an = *I(p.Add(a, v(u(l0))+24))
	if an != 0 {
		goto a
	}
	T = S + 1
	N = i(*B(p.Add(a, u(b))))
	if N == 44 {
		goto p
	}
	if N != 125 {
		goto q
	}
	*I(p.Add(a, u(l1))) = b + 1
	ao = Fn17619(m, l2, T)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 16
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = aq - ar
	return
f:
	*I(p.Add(a, u(l1))) = k
	au = *I(p.Add(a, v(u(l0))+24))
	if au != 0 {
		goto a
	}
	av = i(*B(p.Add(a, u(l))))
	if av == 34 {
		S = T
		goto i
	}
	goto k
q:
	*I(p.Add(a, v(u(l0))+24)) = 6
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = g - at
	goto a
p:
	O = b + 1
	*I(p.Add(a, u(l1))) = O
	k = x
	l = O
r:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	P = as + -9
	if 23 < u(P) {
		goto f
	}
	if i(1)<<(uint(P)%32)&8388627 == 0 {
		goto f
	}
	Q = 1
	k = k + Q
	l = l + Q
	goto r
}
func Fn24872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, G, K, L, q, f, c, N, r, s, O, P, Q, R, g i
	var b, k, d, S, t, l, T, w, U, V, W, X, x, n, o, Y i
	var y, z, Z, aa, e, ab i
	var A, C, D j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = E + 1
	F = Fn17625(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 16
		K = *I(p.Add(a, u(l1)))
		L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = K - L
		return
	}
	q = *I(p.Add(a, u(l1)))
	f = q
	c = q
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	r = N + -9
	if 23 < u(r) {
		goto c
	}
	if i(1)<<(uint(r)%32)&8388627 == 0 {
		goto c
	}
	s = 1
	f = f + s
	c = c + s
	goto e
b:
	return
c:
	*I(p.Add(a, u(l1))) = f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if O != 0 {
		goto a
	}
	P = i(*B(p.Add(a, u(c))))
	if P == 93 {
		goto f
	}
	A = 0
g:
	Fn24866(m, l0, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+24))
	if R != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	b = g
	k = g + 1
	d = g
h:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	t = S + -9
	if 23 < u(t) {
		goto d
	}
	if i(1)<<(uint(t)%32)&8388627 == 0 {
		goto d
	}
	l = 1
	b = b + l
	k = k + l
	d = d + l
	goto h
f:
	*I(p.Add(a, u(l1))) = c + 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 8))) = D
	ab = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))) = h(ab)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = 0
	return
a:
	return
i:
	*I(p.Add(a, v(u(l0))+24)) = 7
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d - aa
	goto a
d:
	*I(p.Add(a, u(l1))) = d
	T = *I(p.Add(a, v(u(l0))+24))
	if T != 0 {
		goto a
	}
	C = A + 1
	w = i(*B(p.Add(a, u(b))))
	if w == 44 {
		goto j
	}
	if w != 93 {
		goto i
	}
	*I(p.Add(a, u(l1))) = b + 1
	U = Fn17626(m, l2, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 16
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = W - X
	return
j:
	x = b + 1
	*I(p.Add(a, u(l1))) = x
	n = x
	o = k
k:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	y = Y + -9
	if 23 < u(y) {
		goto l
	}
	if i(1)<<(uint(y)%32)&8388627 != 0 {
		z = 1
		n = n + z
		o = o + z
		goto k
	}
l:
	*I(p.Add(a, u(l1))) = o
	Z = *I(p.Add(a, v(u(l0))+24))
	if Z == 0 {
		A = C
		goto g
	}
	goto a
	goto a
}
func Fn26836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a0, c, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, ba, w, bb, bc i
	var bd, be, an, ao, bf, x, bg, bh, bi, bj, bk, bl, bm, bn, ap, aq i
	var bo, bp, bq, y, br, bs, bt, bu, bv, bw, bx, by, ar, bz, as, at i
	var au, bA, bB, bC, av, aw, bD, bE, bF, e, bG, z, R, ax, T, ay i
	var V, az, W, aA, X, aB, aC, Y, aD, Z, aE, n, f, g, A, bH i
	var D, aa, E, ab, aF, aG, aH, aI, ac, ad, F, G, aJ, aK, aL, ae i
	var af, K, aM, aN, aO, aP, ag, o, l, aQ, bI, bJ, bK, bL, bM, ah i
	var bN, aR, ai, bO, L, N, bP, aj, bQ, bR, bS, ak, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, q, b2, b3, r, b4, b5, b6, b7, al, b8, b9 i
	var ca, am, cb, cc, cd, s, ce, t, aS, aT, cf, O, C, aU, aV, aW i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, aX, aY i
	var cu, aZ, cv, cw, cx, cy, cz, cA, cB, P, cC, cD, cE, Q i
	var cF, cG, cH, cI, cJ j
	_, _, _, _, _ = bK, bY, b0, b4, b6
	a0 = m.G0
	c = a0 - 576
	m.G0 = c
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 1088, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(a2) < 193 {
		goto m
	}
	a3 = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a3
	Fn52178(m, 1059, 0, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
k:
	Q = 1
h:
	m.G0 = c + 576
	return Q
m:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 868, 4)))
	a6 = *I(p.Add(a, v(u(l1))+860))
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, v(u(d))+8))
	a9 = Fn27334(m, l1, a7, a8, 2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		Q = 1
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 0
	*I(p.Add(a, v(u(c))+136)) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+88)) = w
	base.MemoryFill(m, c+92, i(0), i(40))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	*I(p.Add(a, v(u(c))+132)) = bb
	*I(p.Add(a, v(u(w))+184)) = c + 88
	*I(p.Add(a, v(u(c))+84)) = 0
	bc = *I(p.Add(a, u(d)))
	bd = Fn46334(m, l1, bc, 2, c+140)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto e
	}
	an = d + 8
	ao = 0
	if bd != 0 {
		r = ao
		goto f
	}
	bf = *I(p.Add(a, u(d)))
	x = Fn11138(m, c+144, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto e
	}
	bh = Fn46840(m, w, x, c+84)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto n
	}
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bm {
		goto o
	}
	bn = *I(p.Add(a, u(x)))
	Fn9058(m, bn)
	a = m.M
o:
	if bh != 0 {
		r = ao
		goto f
	}
	ap = *I(p.Add(a, v(u(c))+84))
	if ap != 0 {
		goto p
	}
	aq = 0
	bo = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+64)) = bo
	Fn52178(m, 1049, aq, c+64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	r = aq
f:
	b4 = Fn46843(m, c+88)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn46335(m, c+136)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+72)) = r
	if r == 0 {
		goto k
	}
	al = 1
	b8 = Fn15133(m, l1, 134217728, r, 0, al, al)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+16)) = 830222
	Fn52178(m, 1227, 0, c+16)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		Q = al
		goto h
	}
a:
	return 0
c:
	b2 = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < b2 {
		r = q
		goto f
	}
	b3 = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, b3)
	a = m.M
	r = q
	goto f
e:
	bX = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = Fn46843(m, c+88)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn46335(m, c+136)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
n:
	bj = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bk {
		goto r
	}
	bl = *I(p.Add(a, u(x)))
	Fn9058(m, bl)
	a = m.M
r:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto e
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+72)) = 0
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	y = Fn11138(m, c+144, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bs = Fn47102(m, w, ap, y, c+72)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto s
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bx {
		goto t
	}
	by = *I(p.Add(a, u(y)))
	Fn9058(m, by)
	a = m.M
t:
	if bs != 0 {
		q = 0
		goto c
	}
	ar = 0
	bz = *I(p.Add(a, v(u(c))+76))
	as = i(*S(p.Add(a, v(u(c))+83)))
	if as < ar {
		goto u
	}
	at = as
v:
	if at != 0 {
		goto w
	}
	au = 0
	Fn52178(m, 1360, au, au)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	q = ar
	goto c
x:
	q = bT
	goto c
b:
	bU = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < bV {
		goto y
	}
	bW = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, bW)
	a = m.M
y:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto e
s:
	bu = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bv {
		goto z
	}
	bw = *I(p.Add(a, u(y)))
	Fn9058(m, bw)
	a = m.M
z:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto b
w:
	bB = *I(p.Add(a, v(u(l1))+12))
	bC = *I(p.Add(a, u(d)))
	av = *I(p.Add(a, v(u(d))+4))
	aw = Fn52155(m, bB, bC, av)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = *I(p.Add(a, v(u(c))+72))
	bF = i(*S(p.Add(a, v(u(c))+83)))
	if bF < 0 {
		goto A
	}
	e = c + 72
B:
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if bG != 2 {
		ah = e
		goto C
	}
	z = c + 144
	R = 192
	if (e^z)&3 == 0 {
		goto D
	}
	ad = e
	F = R
	G = z
l:
	if F == 0 {
		ag = G
		goto i
	}
	aJ = ad
	aK = F
	aL = G
E:
	ae = aJ
	af = aK
	K = aL
F:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aM)
	if aM != 0 {
		goto G
	}
	o = K
	l = af
d:
	if l == 0 {
		goto H
	}
	base.MemoryFill(m, o, i(0), l)
H:
	aQ = *I(p.Add(a, k[79]))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 108, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 48, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i) i)(m, aQ, c+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 1))) = b(bM)
	ah = c + 144
C:
	bN = *I(p.Add(a, v(u(l1))+12))
	aR = Fn9478(m, ah)
	a = m.M
	ai = Fn52155(m, bN, ah, aR)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	L = 0
	if aw == L {
		q = L
		goto c
	}
	if ai == 0 {
		q = L
		goto c
	}
	N = *I(p.Add(a, v(u(l1))+12))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	aj = *I(p.Add(a, v(u(N))+4))
	if u(bP-aj) < 1200 {
		goto I
	}
	*I(p.Add(a, v(u(N))+4)) = aj + 1200
	ak = aj
J:
	if ak == 0 {
		q = L
		goto c
	}
	bT = Fn15140(m, ak, aw, av, ai, aR, ai, -1)
	a = m.M
	goto x
u:
	at = bz
	goto v
A:
	e = bE
	goto B
i:
	o = ag
	l = 0
	goto d
D:
	if e&3 != 0 {
		goto K
	}
	n = e
	f = R
	g = z
	A = 1
g:
	if A == 0 {
		ag = g
		goto i
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bH != 0 {
		goto L
	}
	o = g
	l = f
	goto d
K:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ax)
	if ax == 0 {
		o = z
		l = R
		goto d
	}
	T = c + 145
	ay = 191
	V = e + 1
	if V&3 == 0 {
		goto M
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(az)
	if az == 0 {
		o = T
		l = ay
		goto d
	}
	W = c + 146
	aA = 190
	X = e + 2
	if X&3 == 0 {
		goto N
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(aB)
	if aB == 0 {
		o = W
		l = aA
		goto d
	}
	aC = 3
	Y = c + 147
	aD = 189
	Z = e + aC
	if Z&aC == 0 {
		goto O
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aE)
	if aE == 0 {
		o = Y
		l = aD
		goto d
	}
	n = e + 4
	f = 188
	g = c + 148
	A = 1
	goto g
M:
	n = V
	f = ay
	g = T
	A = 1
	goto g
N:
	n = X
	f = aA
	g = W
	A = 1
	goto g
O:
	n = Z
	f = aD
	g = Y
	A = 1
	goto g
L:
	if u(f) < 4 {
		ad = n
		F = f
		G = g
		goto l
	}
	D = n
	aa = f
	E = g
P:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aF = -2139062144
	if (16843008-ab|ab)&aF != aF {
		aJ = D
		aK = aa
		aL = E
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = ab
	aG = 4
	aH = E + aG
	aI = D + aG
	ac = aa + -4
	if 3 < u(ac) {
		D = aI
		aa = ac
		E = aH
		goto P
	}
	ad = aI
	F = ac
	G = aH
	goto l
Q:
	ag = aO
	goto i
G:
	aN = 1
	aO = K + aN
	aP = af + -1
	if aP != 0 {
		ae = ae + aN
		af = aP
		K = aO
		goto F
	}
	goto Q
I:
	bQ = Fn52150(m, N, 1200)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		ak = bQ
		goto J
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	am = l1 + 776
	cb = *I(p.Add(a, v(u(c))+72))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 16, 4)))
	cd = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = 0
	base.MemoryFill(m, c+144, i(0), i(413))
	s = c + 164
	ce = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6, 1))) = b(ce)
	t = 0
R:
	aS = s + t
	if t == 192 {
		goto S
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS+7)), 0, 1))) = b(aT)
	if aT != 0 {
		t = t + 1
		goto R
	}
T:
	*H(p.Add(a, v(u(s))+2)) = h(t)
	O = 0
	C = t + 8
U:
	aU = s + C
	if O == 192 {
		goto V
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc+O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(aV)
	aW = 1
	if aV != 0 {
		O = O + aW
		C = C + aW
		goto U
	}
W:
	ch = C + -5
	*H(p.Add(a, u(s))) = h(ch)
	ci = i(*H(p.Add(a, v(u(s))+2)))
	cj = C - ci + -8
	*H(p.Add(a, v(u(s))+4)) = h(cj)
	*I(p.Add(a, v(u(c))+564)) = 5367
	*I(p.Add(a, v(u(c))+560)) = 503812
	*I(p.Add(a, v(u(c))+160)) = 0
	*J(p.Add(a, v(u(c))+144)) = 4294967297
	cJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	ck = Fn15017(m, am, c+144, cJ)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+144)) = 10282684
	cm = Fn23960(m, l1, c+72, c+88, 1024, c+144)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto X
	}
	co = *I(p.Add(a, v(u(c))+72))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 16, 4)))
	cq = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+32)) = cq
	*I(p.Add(a, v(u(c))+36)) = cp
	Fn52178(m, 1606, 0, c+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	P = 1
j:
	Fn23920(m, l1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15023(m, am, 0, a6)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15023(m, am, 1, a5)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Q = P
	goto h
S:
	cf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aS+7)), 0, 1))) = b(cf)
	goto T
V:
	cg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(cg)
	goto W
X:
	cs = *I(p.Add(a, v(u(c))+72))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 100, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 216, 4)))
	if aX != 0 {
		goto Y
	}
	aY = 0
	Fn52178(m, 1360, aY, aY)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	P = 1
	goto j
Y:
	aZ = Fn28269(m, aX, an)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if aZ != 0 {
		goto Z
	}
	cw = *I(p.Add(a, v(u(c))+72))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 16, 4)))
	cy = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+48)) = cy
	*I(p.Add(a, v(u(c))+52)) = cx
	Fn52178(m, 1602, 0, c+48)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	P = 1
	goto j
Z:
	cA = Fn26837(m, l1, aZ)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	P = cA
	goto j
}
func Fn28411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, c, Z, ax, ay, az, aA, aB, aC, x, aD, aa, aE, ab, aF, y i
	var aG, aH, aI, z, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, ac i
	var aT, aU, q, A, C, r, k, aV, aW, aX, s, ad, g, h, aY, t i
	var D, aZ, a0, a1, a2, a3, a4, l, d, E, e, F, w, G, ae, a5 i
	var a6, af, a7, a8, ag, ah, H, ai, K, a9, ba, aj, L, N, O, bb i
	var bc, bd, be, P, bf, ak, al, Q, bg, am, an, ao, R, S, T, bh i
	var V, bi, ap, aq, ar, as, bj, bk, at, au, bl, bm, W, bn, bo, n i
	var bp, bq, av, br, bs, o i
	var X, bt, bu, bv, bw, Y, bx, by, bz, bA, bB, bC, bD j
	_, _, _, _, _, _ = aH, aT, aY, bf, bg, bi
	aw = m.G0
	c = aw - 320
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1380, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1464, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1792, 8))) = base.I64_extend_i32_u(Z + ax)
	ay = *I(p.Add(a, v(u(l0))+920))
	az = *I(p.Add(a, v(u(l0))+968))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = *I(p.Add(a, v(u(l0))+948))
	aC = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	if aB != aA+ay {
		goto e
	}
	aD = *I(p.Add(a, v(u(l0))+1460))
	aa = Fn52206(m, aD*Z, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l1))+1784))
	*I(p.Add(a, v(u(l1))+1784)) = aa
	if ab == 0 {
		y = aa
		goto f
	}
	Fn9058(m, ab)
	a = m.M
	aF = *I(p.Add(a, v(u(l1))+1784))
	y = aF
f:
	*I(p.Add(a, v(u(l0))+1456)) = y
	if y == 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(l0))+1104))
	aH = Fn52318(m, l0+1104, aG, 15916, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = 0
b:
	m.G0 = c + 320
	return o
e:
	z = 1
	aJ = Fn28405(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		o = z
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+8))
	aM = *I(p.Add(a, v(u(l0))+4))
	f = Fn52206(m, 184, 32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+1776)) = f
	if f == 0 {
		o = z
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if aO != 0 {
		goto g
	}
	aP = Fn52143(m, 17820760)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn52065(m, f, aP, 752877, 32768, 16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		o = z
		goto b
	}
g:
	ac = 0
	aT = Fn52084(m, f, 2, 0, ac, ac)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = X
	bt = j(*U(p.Add(a, v(u(l0))+1464)))
	*J(p.Add(a, v(u(c))+72)) = bt
	q = *I(p.Add(a, v(u(l0))+1460))
	*I(p.Add(a, v(u(c))+64)) = q
	A = 1
	*B(p.Add(a, v(u(c))+84)) = b(A)
	bu = *J(p.Add(a, v(u(l0))+912))
	bv = base.I64_div_u_s(bu, base.I64_extend_i32_u(q))
	C = base.I32_wrap_i64(bv)
	*I(p.Add(a, v(u(c))+68)) = C
	r = q * (C + A)
	k = Fn52206(m, r, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if k == 0 {
		o = A
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 15917
	bw = *J(p.Add(a, v(u(l0))+1396))
	*J(p.Add(a, v(u(c))+88)) = bw
	*I(p.Add(a, v(u(c))+80)) = k + q*C
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, c+136, i(0), i(56))
	base.MemoryFill(m, c+216, i(0), i(52))
	ad = l0 + 8
	g = l0 + 920
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = Y
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+308)), 0, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = h
	*B(p.Add(a, v(u(c))+276)) = b(h)
	*J(p.Add(a, v(u(c))+268)) = 4294967295
	*J(p.Add(a, v(u(c))+280)) = Y
	*J(p.Add(a, v(u(c))+300)) = Y
	aY = base.B2i32(s < h)
	if s < h {
		goto h
	}
	t = s
i:
	if u(t) <= 15 {
		ar = t
		goto j
	}
	D = 1
	aZ = Fn52085(m, g, D)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		n = D
		goto c
	}
	a1 = Fn52143(m, 17820760)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn52065(m, c+136, a1, 752877, 65536, 16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		n = D
		goto c
	}
	if s < h {
		goto k
	}
	l = ad
l:
	E = c + 136
	F = g
	G = t
	d = E
	e = F
	w = G
m:
	ae = 0
	a5 = Fn52084(m, e, 1, 0, ae, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto d
	}
	af = 0
	a7 = Fn52084(m, d, 2, 0, af, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto d
	}
	ag = 0
	ah = w + -10
	if ah != 0 {
		goto n
	}
	N = l
	O = ag
o:
	*I(p.Add(a, v(u(c))+116)) = r
	*I(p.Add(a, v(u(c))+112)) = k
	*I(p.Add(a, v(u(c))+108)) = w - O
	*I(p.Add(a, v(u(c))+104)) = l + O*56
	bz = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+24)) = bz
	bA = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+16)) = bA
	bb = Fn28413(m, x, c+64, e, d, c+24, N, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto d
	}
	bd = Fn52085(m, d, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	bf = base.B2i32(P == 2)
	if P == 2 {
		goto p
	}
	ak = 20
q:
	*I(p.Add(a, v(u(d))+52)) = d + ak
	if P == 2 {
		goto r
	}
	al = 16
s:
	*I(p.Add(a, v(u(d))+48)) = d + al
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	bg = base.B2i32(Q == 2)
	if Q == 2 {
		goto t
	}
	am = 20
u:
	*I(p.Add(a, v(u(e))+52)) = e + am
	if Q == 2 {
		goto v
	}
	an = 16
w:
	*I(p.Add(a, v(u(e))+48)) = e + an
	ao = 56
	R = base.I32_div_s(N+ao-l, ao)
	if 15 < u(R) {
		E = e
		F = d
		G = R
		d = E
		e = F
		w = G
		goto m
	}
	S = R
	T = e
x:
	Fn52066(m, T)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if T != g {
		goto y
	}
	base.MemoryCopy(m, g, c+136, i(180))
	V = *I(p.Add(a, v(u(l0))+1016))
	bi = base.B2i32(V == 2)
	if V == 2 {
		goto z
	}
	ap = 20
A:
	*I(p.Add(a, v(u(l0))+972)) = g + ap
	if V == 2 {
		goto B
	}
	aq = 16
C:
	*I(p.Add(a, v(u(l0))+968)) = g + aq
y:
	if 15 < u(S) {
		n = 1
		goto c
	}
	ar = S
j:
	as = 1
	bj = Fn52085(m, g, as)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		n = as
		goto c
	}
	at = 1
	au = 0
	bl = Fn52084(m, g, at, 0, au, au)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		n = at
		goto c
	}
	*I(p.Add(a, v(u(c))+60)) = r
	*I(p.Add(a, v(u(c))+56)) = k
	*I(p.Add(a, v(u(c))+52)) = ar
	if aM < 0 {
		goto D
	}
	W = ad
E:
	*I(p.Add(a, v(u(c))+48)) = W
	bB = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = bB
	bC = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(c))) = bC
	bn = Fn28413(m, x, c+64, g, f, c+8, W, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = base.B2i32(bn != 0)
c:
	Fn9058(m, k)
	a = m.M
	bp = Fn52085(m, f, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bD = *J(p.Add(a, u(f)))
	av = 0
	br = Fn52084(m, f, 1, 0, av, av)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		*J(p.Add(a, v(u(f))+8)) = bD
		o = br | (n | base.B2i32(bp != 0))
		goto b
	}
a:
	return 0
h:
	t = aW
	goto i
k:
	l = aX
	goto l
d:
	S = w
	T = d
	goto x
n:
	H = l
	ai = ag
	K = l
F:
	*I(p.Add(a, v(u(c))+132)) = r
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+124)) = 7
	*I(p.Add(a, v(u(c))+120)) = K
	bx = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, v(u(c))+40)) = bx
	by = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+32)) = by
	a9 = Fn28413(m, x, c+64, e, d, c+40, H, c+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto d
	}
	aj = H + 56
	L = ai + 7
	if u(L) < u(ah) {
		H = aj
		ai = L
		K = K + 392
		goto F
	}
	N = aj
	O = L
	goto o
p:
	ak = 44
	goto q
r:
	al = 40
	goto s
t:
	am = 44
	goto u
v:
	an = 40
	goto w
z:
	ap = 44
	goto A
B:
	aq = 40
	goto C
D:
	W = aL
	goto E
}
func Fn30171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, aP, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, E, F, aY, aZ, Z, G, K i
	var aa, ab, a0, a1, L, ac, k, N, ad, ae, af, a2, a3, s, a4, a5 i
	var O, ag, ah, a6, a7, a8, ai, P, a9, aj, ba, z, bb, ak, bc, bd i
	var be, bf, A, bg, bh, bi, bj, bk, al, bl, bm, am, l, Q, an, ao i
	var ap, bn, bo, t, bp, bq, R, aq, ar, br, bs, bt, as, S, bu, at i
	var bv, au, bw, av, bx, by, bz, bA, w, bB, bC, bD, bE, bF, aw, bG i
	var bH, bI, bJ, bK, bL, bM, bN, n, ax, ay, az, bO, bP, bQ, bR, aA i
	var bS, bT, bU, bV, bW, aB, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3 i
	var o i
	var aF, aG, aH, T, aI, b4, aJ, aK, aL, aM, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b4, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = V
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != W {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = W
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+12))
	Z = aY + aZ*20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a1
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto k
	}
	a7 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(N)))
	ai = a8
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bb = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bb
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bc = *I(p.Add(a, v(u(c))+352))
	bd = *I(p.Add(a, v(u(c))+348))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+356))
	bf = Fn29994(m, 0-ab, be, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b9
	al = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + bo*t
	bp = *I(p.Add(a, u(am)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bp + bq*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(an)))
	if ar == br {
		as = aq
		goto o
	}
	bs = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bs != 0 {
		goto p
	}
	bt = *I(p.Add(a, u(Q)))
	as = bt
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29994(m, 0-aa, bz, f, e, r)
	a = m.M
	if bA != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bC
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	*I(p.Add(a, v(u(c))+160)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cb
	cc = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aQ
	bG = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	n = bM + (bI - bJ)
s:
	if n == bN {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bO+-58)&255) {
		goto b
	}
	bP = 49
	*B(p.Add(a, u(az))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(N))) = P
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bu + at
	*I(p.Add(a, u(Q))) = S
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + at
	aq = S
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b0 + aD
	b1 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b2 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bY + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bZ + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn33643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aI, c, S, aJ, aK, aL, aM, T, aN, aO, U, aP, x, y, z, V i
	var aQ, A, C, D, W, X, aR, aS, E, Y, e, F, Z, aa, ab, g i
	var G, aT, aU, aV, aW, K, ac, ad, aX, aY, aZ, ae, L, a0, af, a1 i
	var o, a2, ag, ah, N, a3, a4, a5, a6, ai, q, a7, a8, a9, ba, bb i
	var bc, bd, aj, f, O, ak, al, am, be, bf, k, bg, bh, P, an, ao i
	var bi, bj, bk, ap, Q, bl, aq, bm, ar, bn, as, bo, bp, bq, br, bs i
	var bt, bu, bv, r, at, bw, s, bx, by, bz, bA, l, bB, bC, bD, bE i
	var d, bF, au, bG, bH, bI, bJ, bK, R, av, bL, t, bM, aw, ax, bN i
	var bO, ay, az, aA, bP, bQ, aB, aC, bR, bS, w, bT, aD, bU, aE, bV i
	var bW, aF, bX, bY, aG, bZ, n i
	var b0, b1, b2, b3, aH, b4, b5, b6, b7, b8 j
	_, _, _ = bF, bJ, bM
	aI = m.G0
	c = aI - 416
	m.G0 = c
	S = 1
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aJ != S {
		goto f
	}
	aK = *I(p.Add(a, v(u(l2))+80))
	aL = *I(p.Add(a, v(u(l2))+84))
	if u(aK+1) < u(aL) {
		n = S
		goto b
	}
f:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if aM != 1 {
		goto g
	}
	T = 1
	aN = *I(p.Add(a, v(u(l5))+80))
	aO = *I(p.Add(a, v(u(l5))+84))
	if u(aN+T) < u(aO) {
		n = T
		goto b
	}
g:
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto h
	}
	x = l1 + 4
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = z
	*I(p.Add(a, v(u(c))+408)) = y
	V = *I(p.Add(a, v(u(l5))+16))
	if -1 < V {
		goto j
	}
	A = l4 + 4
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = D
	*I(p.Add(a, v(u(c))+400)) = C
	W = *I(p.Add(a, u(l5)))
	X = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aS
	E = 0
	*I(p.Add(a, v(u(c))+388)) = E
	*I(p.Add(a, v(u(c))+384)) = E
	*I(p.Add(a, v(u(c))+380)) = E
	Y = c + 408
	e = c + 388
	F = c + 384
	Z = c + 380
	aa = c + 396
	ab = c + 392
	g = 24
	G = l5 + g
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aU = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aT + aU*g
	aV = *I(p.Add(a, u(Y)))
	aW = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aV + aW*g + g
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = K
	ac = K
l:
	ad = *I(p.Add(a, u(e)))
	aX = *I(p.Add(a, u(Z)))
	if ad == aX {
		ae = ac
		goto m
	}
	aY = Fn32925(m, X, ad, l2+g, G, l9)
	a = m.M
	if aY != 0 {
		goto n
	}
	aZ = *I(p.Add(a, u(F)))
	ae = aZ
m:
	*I(p.Add(a, u(e))) = ae
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = z
	*I(p.Add(a, v(u(c))+368)) = y
	a2 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = a2
	Fn30113(m, c+364, o)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ag
	ah = 24
	*I(p.Add(a, v(u(c))+384)) = ag + ah
	N = l2 + ah
	Fn30113(m, c+364, 1)
	a = m.M
o:
	a3 = *I(p.Add(a, v(u(c))+384))
	a4 = *I(p.Add(a, v(u(c))+380))
	if a3 == a4 {
		n = o
		goto b
	}
	a5 = *I(p.Add(a, v(u(c))+388))
	a6 = Fn32925(m, 0-X, a5, N, G, l9)
	a = m.M
	if a6 != 0 {
		n = o
		goto b
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = b0
	ai = l8 + 8
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = b1
	q = 0
	*B(p.Add(a, v(u(c))+328)) = b(q)
	a7 = 1
	*B(p.Add(a, v(u(c))+324)) = b(a7)
	*I(p.Add(a, v(u(c))+320)) = z
	*I(p.Add(a, v(u(c))+316)) = y
	a8 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = a8
	a9 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = a9
	ba = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = ba
	bb = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bb
	*I(p.Add(a, v(u(c))+296)) = l2
	bc = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+292)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+288)) = bd
	*I(p.Add(a, v(u(c))+284)) = q
	*I(p.Add(a, v(u(c))+280)) = q
	*I(p.Add(a, v(u(c))+276)) = q
	aj = c + 400
	f = c + 284
	O = c + 280
	ak = c + 276
	al = c + 292
	am = c + 288
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bf = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = be + bf*k
	bg = *I(p.Add(a, u(aj)))
	bh = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = bg + bh*k + k
	P = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = P + k
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	an = P
p:
	ao = *I(p.Add(a, u(f)))
	bi = *I(p.Add(a, u(ak)))
	if ao == bi {
		ap = an
		goto q
	}
	bj = Fn32925(m, W, ao, l5+k, N, l9)
	a = m.M
	if bj != 0 {
		goto r
	}
	bk = *I(p.Add(a, u(O)))
	ap = bk
q:
	*I(p.Add(a, u(f))) = ap
	ar = 1
	*B(p.Add(a, v(u(c))+272)) = b(ar)
	*I(p.Add(a, v(u(c))+268)) = D
	*I(p.Add(a, v(u(c))+264)) = C
	bn = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bn
	Fn30113(m, c+260, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = as
	*I(p.Add(a, v(u(c))+280)) = as + 24
	Fn30113(m, c+260, 1)
	a = m.M
s:
	bo = *I(p.Add(a, v(u(c))+280))
	bp = *I(p.Add(a, v(u(c))+276))
	if bo == bp {
		goto d
	}
	bq = *I(p.Add(a, v(u(c))+284))
	br = Fn32925(m, 0-W, bq, G, N, l9)
	a = m.M
	if br != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l2))+12))
	bt = *I(p.Add(a, v(u(l5))+12))
	if bs != bt {
		goto a
	}
	bu = *I(p.Add(a, v(u(l2))+16))
	bv = *I(p.Add(a, v(u(l5))+16))
	if bu != bv {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	r = *I(p.Add(a, v(u(c))+292))
	at = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if at < r {
		s = r
		goto e
	}
u:
	if at < r {
		goto a
	}
	w = r
c:
	bT = *I(p.Add(a, v(u(c))+284))
	aD = 24
	*I(p.Add(a, v(u(c))+284)) = bT + aD
	bU = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bU + aD
	aE = 1
	*I(p.Add(a, v(u(c))+292)) = w + aE
	Fn30113(m, c+260, aE)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bV + 1
	goto s
b:
	m.G0 = c + 416
	return n
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	x = aP + U*24
	goto i
j:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	A = aQ + V*24
	goto k
n:
	L = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = L + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	af = 1
	*I(p.Add(a, u(aa))) = a0 + af
	*I(p.Add(a, u(F))) = L
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = a1 + af
	ac = L
	goto l
v:
	n = 0
	goto b
r:
	Q = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = Q + 24
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(al))) = bl + aq
	*I(p.Add(a, u(O))) = Q
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = bm + aq
	an = Q
	goto p
d:
	bW = *I(p.Add(a, v(u(c))+388))
	aF = 24
	*I(p.Add(a, v(u(c))+388)) = bW + aF
	bX = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bX + aF
	bY = *I(p.Add(a, v(u(c))+396))
	aG = 1
	*I(p.Add(a, v(u(c))+396)) = bY + aG
	Fn30113(m, c+364, aG)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bZ + 1
	goto o
a:
	b2 = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = b2
	b3 = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = b3
	l = 0
	*B(p.Add(a, v(u(c))+224)) = b(l)
	*B(p.Add(a, v(u(c))+220)) = b(l)
	*I(p.Add(a, v(u(c))+216)) = D
	*I(p.Add(a, v(u(c))+212)) = C
	bB = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bB
	bC = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+204)) = bC
	bD = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bD
	bE = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bE
	*I(p.Add(a, v(u(c))+192)) = l5
	d = c + 40
	aH = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aH
	*J(p.Add(a, v(u(d))+8)) = aH
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	bF = Fn33658(m, c+80)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+100)) = au
	*I(p.Add(a, v(u(c))+84)) = l0
	*I(p.Add(a, v(u(c))+156)) = au
	*I(p.Add(a, v(u(c))+140)) = l3
	bG = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+96)) = bG
	b4 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+88)) = b4
	bH = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+152)) = bH
	b5 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+144)) = b5
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bJ = Fn33655(m, c+296, c+192, d, l8, l9, l10)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto w
	}
	R = 16
	av = c + R
	bL = m.G0
	t = bL - R
	m.G0 = t
	Fn33633(m, t+8, l10)
	a = m.M
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = b6
	bM = Fn33670(m, av, bI)
	a = m.M
	m.G0 = t + R
	aw = c + 8
	ax = *I(p.Add(a, v(u(l10))+4))
	bN = *I(p.Add(a, v(u(l10))+16))
	bO = *I(p.Add(a, v(u(l10))+20))
	ay = bN + bO
	az = base.I32_div_u_s(ay, i(26))
	aA = ax + az<<2
	bP = *I(p.Add(a, v(u(l10))+8))
	if bP != ax {
		goto x
	}
	aB = 0
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = aB
	*I(p.Add(a, u(aw))) = aA
	b7 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+24)) = b7
	b8 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+32)) = b8
	aC = Fn33669(m, c+24)
	a = m.M
	if aC == 0 {
		goto z
	}
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bR)
z:
	if aC != 0 {
		goto v
	}
	bS = *I(p.Add(a, v(u(c))+292))
	w = bS
	goto c
e:
	bx = *I(p.Add(a, v(u(c))+288))
	by = *I(p.Add(a, v(u(c))+392))
	if bx == by+1 {
		w = s
		goto c
	}
	bz = *I(p.Add(a, v(u(c))+396))
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(l2))+84))
	if bA+-2 <= s {
		w = s
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(c))+292))
	s = bw
	goto e
w:
	return 0
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = bQ + (ay-az*26)*152
	goto y
}
func Fn36652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, c, ai, aj, x, ak, al, am, y, z, A, C, an, ao, ap, aq i
	var ar, as, at, au, av, aw, D, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, E, aI, aJ, aK, aL, aM, aN, aO, F, aP, G, aQ, aR, aS i
	var aT, H, aU, aV, aW, aX, aY, aZ, a0, a1, K, a2, L, a3, a4, a5 i
	var a6, a7, N, a8, O, d, P, a9, ba, bb, bc, bd, n, be, bf, bg i
	var bh, bi, Q, bj, R, bk, bl, bm, bn, bo, e, bp, bq, br, o, bs i
	var bt, S, bu, T, V, bv, W, bw, q, bx, by, bz, X, bA, Y, bB i
	var Z, bC, bD, bE, bF, r, s, bG, bH, t, bI, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, aa, bS, ab, bT, f, bU, ac, bV, bW, bX, bY, g i
	var h, bZ, ad, b0, k, b1, b2, ae, b3, af, l i
	var w, ag, b4, b5, b6, b7, b8, b9 j
	_, _, _, _, _, _ = ao, ap, bD, bG, bX, b1
	ah = m.G0
	c = ah - 144
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(ai) < 2 {
		goto f
	}
	aj = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	w = m.T0[al].(func(*base.Module, i) j)(m, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	C = 0
	if A != 0 {
		l = C
		goto g
	}
	ag = w + -1
	if v(ag) < 4 {
		goto l
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 107, 1))))
	if an != 1 {
		goto m
	}
	ao = Fn65654(m, w, c+112, 10)
	a = m.M
n:
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 664, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = as
	*I(p.Add(a, v(u(c))+48)) = 263946
	*I(p.Add(a, v(u(c))+52)) = c + 112
	Fn52178(m, 1411, 0, c+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	ae = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ae)
	if ae != 0 {
		af = 0
		goto o
	}
	b3 = Fn9923(m, l0)
	a = m.M
	af = b3
o:
	l = af
g:
	m.G0 = c + 144
	return l
f:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(E)
	*B(p.Add(a, v(u(c))+116)) = b(E)
	*I(p.Add(a, v(u(c))+112)) = 0
	aI = *I(p.Add(a, v(u(l0))+116))
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 664, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = Fn17311(m, aI, 0, l1, aL, c+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN == 0 {
		goto p
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		G = 0
		goto q
	}
	aP = Fn9923(m, l0)
	a = m.M
	G = aP
q:
	k = G
e:
	b1 = Fn28885(m, c+112)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		l = k
		goto g
	}
a:
	return 0
l:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = u(ag)
	av = *I(p.Add(a, v(u(l0))+128))
	if u(av) < 3 {
		goto f
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	D = l0 + 106
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 664, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn36646(m, aw, l0+168, D, az)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto h
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aD != 0 {
		l = C
		goto g
	}
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(aE)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	aG = Fn36655(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto h
	}
	goto f
m:
	ap = Fn65654(m, w, c+112, -10)
	a = m.M
	goto n
d:
	h = c + 92
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bZ != 1 {
		goto r
	}
	ad = 0
	*I(p.Add(a, v(u(h))+12)) = ad
	*B(p.Add(a, v(u(h))+16)) = b(ad)
	b0 = *I(p.Add(a, u(h)))
	Fn9058(m, b0)
	a = m.M
	*J(p.Add(a, u(h))) = 0
r:
	k = g
	goto e
b:
	bW = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn28885(m, c+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
p:
	aQ = *I(p.Add(a, v(u(l0))+116))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 106, 1))))
	if aS != 1 {
		goto s
	}
	aT = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aT)
t:
	k = 0
	goto e
u:
	aV = Fn28892(m, c+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 6 {
		goto v
	}
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 664, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+32)) = aZ
	Fn52178(m, 3072, 0, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 0 {
		L = 0
		goto w
	}
	a2 = Fn9923(m, l0)
	a = m.M
	L = a2
w:
	k = L
	goto e
s:
	H = Fn28892(m, c+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(H == 0))
	if H != 0 {
		goto u
	}
	goto t
v:
	a3 = Fn28888(m, c+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = Fn28774(m, l1, 9, 512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto x
	}
	Fn52178(m, 1037, 9, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if N != 0 {
		O = 0
		goto y
	}
	a8 = Fn9923(m, l0)
	a = m.M
	O = a8
y:
	k = O
	goto e
x:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	P = 15060140
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = P
	a9 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4))) = 4326
	ba = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ba + 4
	*B(p.Add(a, v(u(c))+108)) = b(d)
	*I(p.Add(a, v(u(c))+104)) = d
	*I(p.Add(a, v(u(c))+100)) = P
	*J(p.Add(a, v(u(c))+92)) = 0
	*B(p.Add(a, v(u(c))+91)) = b(d)
	bb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))) = b(bb)
	*J(p.Add(a, v(u(l0))+176)) = -1
	*I(p.Add(a, v(u(c))+84)) = d
	bc = Fn36656(m, l0, a3, c+91, c+92, 0, c+84)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	if bc == 0 {
		goto z
	}
	n = *I(p.Add(a, v(u(c))+84))
	if n == 0 {
		goto A
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	m.T0[bf].(func(*base.Module, i))(m, n)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
A:
	bh = i(*B(p.Add(a, v(u(c))+91)))
	if bh != 1 {
		goto B
	}
	bi = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bi)
	g = 0
	goto d
C:
	g = ab
	goto d
c:
	bT = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 92
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bU != 1 {
		goto D
	}
	ac = 0
	*I(p.Add(a, v(u(f))+12)) = ac
	*B(p.Add(a, v(u(f))+16)) = b(ac)
	bV = *I(p.Add(a, u(f)))
	Fn9058(m, bV)
	a = m.M
	*J(p.Add(a, u(f))) = 0
D:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto b
z:
	bk = i(*B(p.Add(a, v(u(l0))+164)))
	if bk != 1 {
		goto E
	}
	bl = *I(p.Add(a, u(l1)))
	bm = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4))) = bm
i:
	t = *I(p.Add(a, v(u(c))+84))
	bI = Fn23493(m, t, l1, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	m.T0[bL].(func(*base.Module, i))(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bI == 0 {
		g = l1
		goto d
	}
	bN = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 664, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = bP
	Fn52178(m, 3037, 0, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		ab = 0
		goto F
	}
	bS = Fn9923(m, l0)
	a = m.M
	ab = bS
F:
	goto C
B:
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto G
	}
	bj = Fn9923(m, l0)
	a = m.M
	R = bj
G:
	g = R
	goto d
E:
	b4 = *J(p.Add(a, v(u(l0))+176))
	if b4 < 0 {
		goto i
	}
	bn = m.G1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+80)) = bo
	*I(p.Add(a, v(u(c))+76)) = 0
	e = Fn9012(m, 48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	bq = m.G1
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	base.MemoryFill(m, e+4, i(0), i(40))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = bs
	*I(p.Add(a, v(u(o))+184)) = e
	*I(p.Add(a, v(u(c))+72)) = e
	bt = *I(p.Add(a, v(u(l0))+176))
	S = Fn43026(m, c+80, bt, c+76)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto j
	}
	if S == 0 {
		goto H
	}
	T = 0
	V = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	if V != 0 {
		W = T
		goto I
	}
	bv = Fn9923(m, l0)
	a = m.M
	W = bv
I:
	r = W
	s = T
k:
	bG = Fn35208(m, c+72)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	if s == 0 {
		g = r
		goto d
	}
	goto i
J:
	bF = *I(p.Add(a, u(l1)))
	b7 = *J(p.Add(a, v(u(l0))+176))
	*U(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4))) = u(b7)
	r = S
	s = 1
	goto k
j:
	bC = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = Fn35208(m, c+72)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto c
H:
	bw = *I(p.Add(a, v(u(c))+76))
	if bw != 0 {
		goto J
	}
	q = *I(p.Add(a, v(u(c))+84))
	if q == 0 {
		goto K
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	m.T0[by].(func(*base.Module, i))(m, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
K:
	b5 = *J(p.Add(a, v(u(l0))+176))
	*J(p.Add(a, v(u(c))+16)) = b5
	X = 0
	Fn52178(m, 3548, X, c+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto j
	}
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y != 0 {
		Z = 0
		goto L
	}
	bB = Fn9923(m, l0)
	a = m.M
	Z = bB
L:
	r = Z
	s = X
	goto k
	goto a
}
func Fn37068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, c, g, ae, k, l, t, a3, a4, C, af, a5, N, a6, n, w i
	var a7, a8, ag, O, P, ah, a9, Q, R, S, ai, aj, ba, bb, T, ak i
	var o, U, al, am, an, bc, bd, x, be, bf, V, ao, ap, bg, bh, bi i
	var aq, W, bj, ar, bk, E, bl, as, bm, bn, bo, bp, F, bq, br, bs i
	var bt, bu, bv, bw, at, q, X, au, av, aw, bx, by, y, bz, bA, Y i
	var ax, ay, bB, bC, bD, az, Z, bE, aA, bF, aB, bG, aC, bH, bI, bJ i
	var bK, bL, bM, bN, r, bO, bP, bQ, bR, bS, bT, z, A, bU, bV, bW i
	var f, bX, aD, bY, bZ, b0, b1, b2, aa, aE, b3, G, b4, aF, aG, b5 i
	var b6, aH, aI, aJ, b7, b8, aK, aL, ab, K, e, aM, ac, b9, ca, aN i
	var aO, cb, cc, L, aP, aQ, cd, aR, ce, aS, cf, ad, cg, aT, ch, aU i
	var ci, cj, aV, ck, cl, aW, cm, s i
	var cn, co, cp, cq, cr, cs, ct, cu d
	var aX, cv, cw, cx, aY, aZ, a0, cy, a1 j
	_, _, _ = bX, b1, b4
	a2 = m.G0
	c = a2 - 336
	m.G0 = c
	g = 1
	ae = 24
	k = l1 + ae
	l = l2 + ae
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	co = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(cn, co) != 0 {
		t = g
		goto b
	}
	cp = *D(p.Add(a, v(u(k))+8))
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8)))
	if base.F64_gt(cp, cq) != 0 {
		t = g
		goto b
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	cs = *D(p.Add(a, v(u(l))+16))
	if base.F64_lt(cr, cs) != 0 {
		t = g
		goto b
	}
	ct = *D(p.Add(a, v(u(k))+16))
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	if base.F64_gt(ct, cu) != 0 {
		t = g
		goto b
	}
	t = 0
b:
	if t != 0 {
		s = g
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if a3&1 != 0 {
		s = g
		goto a
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if a4&1 != 0 {
		s = g
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, v(u(l1))+16))
	if -1 < af {
		goto i
	}
	N = C + 4
j:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l0))+8))
	a7 = *I(p.Add(a, v(u(l0))+4))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	ag = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = P
	*I(p.Add(a, v(u(c))+328)) = O
	ah = *I(p.Add(a, v(u(l2))+16))
	if -1 < ah {
		goto k
	}
	Q = C + 4
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(c))+324)) = S
	*I(p.Add(a, v(u(c))+320)) = R
	ai = *I(p.Add(a, u(l2)))
	aj = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+316)) = ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+312)) = bb
	T = 0
	*I(p.Add(a, v(u(c))+308)) = T
	*I(p.Add(a, v(u(c))+304)) = T
	*I(p.Add(a, v(u(c))+300)) = T
	ak = c + 328
	o = c + 308
	U = c + 304
	al = c + 300
	am = c + 316
	an = c + 312
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bd = *I(p.Add(a, v(u(l1))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bc + bd*x
	be = *I(p.Add(a, u(ak)))
	bf = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = be + bf*x + x
	V = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = V + x
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = V
	ao = V
m:
	ap = *I(p.Add(a, u(o)))
	bg = *I(p.Add(a, u(al)))
	if ap == bg {
		aq = ao
		goto n
	}
	bh = Fn30875(m, aj, ap, l1+x, l, w)
	a = m.M
	if bh != 0 {
		goto o
	}
	bi = *I(p.Add(a, u(U)))
	aq = bi
n:
	*I(p.Add(a, u(o))) = aq
	E = 1
	*B(p.Add(a, v(u(c))+296)) = b(E)
	*I(p.Add(a, v(u(c))+292)) = P
	*I(p.Add(a, v(u(c))+288)) = O
	bl = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = bl
	Fn29670(m, c+284, E)
	a = m.M
	as = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = as
	*I(p.Add(a, v(u(c))+304)) = as + 24
	Fn29670(m, c+284, 1)
	a = m.M
p:
	bm = *I(p.Add(a, v(u(c))+304))
	bn = *I(p.Add(a, v(u(c))+300))
	if bm == bn {
		s = E
		goto a
	}
	bo = *I(p.Add(a, v(u(c))+308))
	bp = Fn30875(m, 0-aj, bo, k, l, w)
	a = m.M
	if bp != 0 {
		s = E
		goto a
	}
	F = 0
	*B(p.Add(a, v(u(c))+280)) = b(F)
	bq = 1
	*B(p.Add(a, v(u(c))+276)) = b(bq)
	*I(p.Add(a, v(u(c))+272)) = P
	*I(p.Add(a, v(u(c))+268)) = O
	br = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = br
	bs = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = bs
	bt = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bt
	bu = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bu
	*I(p.Add(a, v(u(c))+248)) = l1
	bv = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+244)) = bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+240)) = bw
	*I(p.Add(a, v(u(c))+236)) = F
	*I(p.Add(a, v(u(c))+232)) = F
	*I(p.Add(a, v(u(c))+228)) = F
	at = c + 320
	q = c + 236
	X = c + 232
	au = c + 228
	av = c + 244
	aw = c + 240
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	by = *I(p.Add(a, v(u(l2))+72))
	y = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bx + by*y
	bz = *I(p.Add(a, u(at)))
	bA = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = bz + bA*y + y
	Y = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = Y + y
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = Y
	ax = Y
q:
	ay = *I(p.Add(a, u(q)))
	bB = *I(p.Add(a, u(au)))
	if ay == bB {
		az = ax
		goto r
	}
	bC = Fn30875(m, ai, ay, l2+y, k, w)
	a = m.M
	if bC != 0 {
		goto s
	}
	bD = *I(p.Add(a, u(X)))
	az = bD
r:
	*I(p.Add(a, u(q))) = az
	aB = 1
	*B(p.Add(a, v(u(c))+224)) = b(aB)
	*I(p.Add(a, v(u(c))+220)) = S
	*I(p.Add(a, v(u(c))+216)) = R
	bG = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bG
	Fn29670(m, c+212, aB)
	a = m.M
	aC = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aC
	*I(p.Add(a, v(u(c))+232)) = aC + 24
	Fn29670(m, c+212, 1)
	a = m.M
t:
	bH = *I(p.Add(a, v(u(c))+232))
	bI = *I(p.Add(a, v(u(c))+228))
	if bH == bI {
		goto f
	}
	bJ = *I(p.Add(a, v(u(c))+236))
	bK = Fn30875(m, 0-ai, bJ, l, k, w)
	a = m.M
	if bK != 0 {
		goto f
	}
	bL = *I(p.Add(a, v(u(l1))+12))
	bM = *I(p.Add(a, v(u(l2))+12))
	if bL == bM {
		goto u
	}
	bN = *I(p.Add(a, v(u(c))+244))
	z = bN
c:
	A = 0
	*B(p.Add(a, v(u(c))+208)) = b(A)
	*B(p.Add(a, v(u(c))+204)) = b(A)
	*I(p.Add(a, v(u(c))+200)) = S
	*I(p.Add(a, v(u(c))+196)) = R
	bU = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bU
	bV = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+188)) = bV
	bW = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bW
	*I(p.Add(a, v(u(c))+180)) = z
	*I(p.Add(a, v(u(c))+176)) = l2
	f = c + 24
	aX = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aX
	*J(p.Add(a, v(u(f))+8)) = aX
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 2))) = h(A)
	*I(p.Add(a, v(u(f))+32)) = -1
	*B(p.Add(a, v(u(f))+28)) = b(A)
	*I(p.Add(a, v(u(f))+24)) = A
	*I(p.Add(a, u(f))) = 10841320
	bX = Fn31732(m, c+64)
	a = m.M
	aD = -1
	*I(p.Add(a, v(u(c))+84)) = aD
	*I(p.Add(a, v(u(c))+68)) = ag
	*I(p.Add(a, v(u(c))+140)) = aD
	*I(p.Add(a, v(u(c))+124)) = ag
	bY = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = bY
	cv = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = cv
	bZ = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+136)) = bZ
	cw = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = cw
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	b1 = Fn31729(m, c+248, c+176, f, a7, w, n)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto v
	}
	aa = 16
	aE = c + aa
	b3 = m.G0
	G = b3 - aa
	m.G0 = G
	Fn31705(m, G+8, n)
	a = m.M
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = cx
	b4 = Fn31744(m, aE, b0)
	a = m.M
	m.G0 = G + aa
	aF = c + 8
	aG = *I(p.Add(a, v(u(n))+4))
	b5 = *I(p.Add(a, v(u(n))+16))
	b6 = *I(p.Add(a, v(u(n))+20))
	aH = b5 + b6
	aI = base.I32_div_u_s(aH, i(26))
	aJ = aG + aI<<2
	b7 = *I(p.Add(a, v(u(n))+8))
	if b7 != aG {
		goto w
	}
	aK = 0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = aK
	*I(p.Add(a, u(aF))) = aJ
	aY = *J(p.Add(a, v(u(c))+16))
	aZ = 32
	a0 = j(v(aY) >> (uint(aZ) % 64))
	cy = *J(p.Add(a, v(u(c))+8))
	a1 = j(v(cy) >> (uint(aZ) % 64))
	aL = base.I32_wrap_i64(a1)
	ab = base.I32_wrap_i64(a0)
	K = base.I32_wrap_i64(aY)
y:
	e = ab
	aM = ab + -3952
z:
	if e == aL {
		goto g
	}
	ac = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if b9 == ca {
		L = ac
		goto d
	}
	aN = *I(p.Add(a, v(u(e))+40))
	aO = *I(p.Add(a, v(u(e))+24))
	if aO != 4 {
		goto h
	}
	if aN != 1 {
		goto h
	}
	cb = *I(p.Add(a, v(u(e))+96))
	aP = base.B2i32(cb == 1)
A:
	if aP == 0 {
		goto g
	}
	aQ = 152
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aR = aM + aQ
	if cd != aR {
		e = e + aQ
		aM = aR
		goto z
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	ab = ce
	K = K + 4
	goto y
a:
	m.G0 = c + 336
	return s
i:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	N = a5 + af*24
	goto j
k:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	Q = a9 + ah*24
	goto l
o:
	W = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = W + 24
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bj + ar
	*I(p.Add(a, u(U))) = W
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bk + ar
	ao = W
	goto m
B:
	s = 0
	goto a
s:
	Z = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = Z + 24
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aA = 1
	*I(p.Add(a, u(av))) = bE + aA
	*I(p.Add(a, u(X))) = Z
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, u(aw))) = bF + aA
	ax = Z
	goto q
f:
	cj = *I(p.Add(a, v(u(c))+308))
	aV = 24
	*I(p.Add(a, v(u(c))+308)) = cj + aV
	ck = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = ck + aV
	cl = *I(p.Add(a, v(u(c))+316))
	aW = 1
	*I(p.Add(a, v(u(c))+316)) = cl + aW
	Fn29670(m, c+284, aW)
	a = m.M
	cm = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = cm + 1
	goto p
e:
	cg = *I(p.Add(a, v(u(c))+236))
	aT = 24
	*I(p.Add(a, v(u(c))+236)) = cg + aT
	ch = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = ch + aT
	aU = 1
	*I(p.Add(a, v(u(c))+244)) = ad + aU
	Fn29670(m, c+212, aU)
	a = m.M
	ci = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = ci + 1
	goto t
u:
	r = *I(p.Add(a, v(u(c))+244))
	bO = *I(p.Add(a, v(u(l1))+16))
	bP = *I(p.Add(a, v(u(l2))+16))
	if bO != bP {
		z = r
		goto c
	}
	if a8&1 == 0 {
		z = r
		goto c
	}
	bQ = *I(p.Add(a, v(u(c))+240))
	bR = *I(p.Add(a, v(u(c))+312))
	if bQ == bR+1 {
		ad = r
		goto e
	}
	bS = *I(p.Add(a, v(u(c))+316))
	if bS != 0 {
		z = r
		goto c
	}
	bT = *I(p.Add(a, v(u(l1))+84))
	if bT+-2 <= r {
		ad = r
		goto e
	}
	z = r
	goto c
v:
	return 0
w:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = b8 + (aH-aI*26)*152
	goto x
C:
	aS = base.B2i32(e != aL) & base.B2i32(a0 != a1)
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(aS)
	if aS != 0 {
		goto B
	}
	cf = *I(p.Add(a, v(u(c))+244))
	ad = cf
	goto e
g:
	goto C
d:
	aP = L
	goto A
h:
	if aO != 3 {
		L = ac
		goto d
	}
	if aN != 1 {
		L = ac
		goto d
	}
	cc = *I(p.Add(a, v(u(e))+96))
	L = base.B2i32(cc == 1)
	goto d
}
func Fn39041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, c, W, e, f, aS, g, X, y, Y, n, r, s, z, Z, aT i
	var aU, aV, aW, aX, aY, aZ, aa, a0, a1, a2, a3, ab, G, K, ac, a4 i
	var L, N, O, ad, ae, a5, a6, P, af, k, Q, ag, ah, ai, a7, a8 i
	var t, a9, ba, R, aj, ak, bb, bc, bd, al, S, be, am, bf, A, bg i
	var an, bh, bi, bj, bk, o, bl, bm, bn, bo, bp, ao, bq, br, ap, l i
	var T, aq, ar, as, bs, bt, U, bu, bv, at, au, av, bw, bx, aw, by i
	var ax, bz, bA, ay, bB, az, bC, bD, bE, bF, w, bG, bH, bI, aA, bJ i
	var bK, aB, bL, bM, bN, bO, bP, bQ, bR, bS, x, bT, aC, bU, bV, C i
	var bW, aD, bX, bY, bZ, E, b0, aE, b1, b2, b3, b4, b5, F, b6, b7 i
	var b8, b9, ca, cb, cc, cd, aF, ce, cf, aG, cg, ch, aH, ci, cj, aI i
	var ck, q i
	var aJ, aK, aL, V, aM, cl, aN, aO, aP, aQ, cm, cn, co, cp d
	var cq, cr, cs, ct, cu, cv j
	_, _ = bK, bP
	aR = m.G0
	c = aR - 384
	m.G0 = c
	W = 24
	e = l1 + W
	f = l2 + W
	aS = m.G0
	g = aS - 16
	m.G0 = g
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aL
	if base.F64_lt(base.F64_sub(aK, aJ), d(6.283185307179586)) == 0 {
		goto c
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aM = base.F64_sub(V, aL)
	if base.F64_lt(aM, d(6.283185307179586)) == 0 {
		goto c
	}
	cl = Fn29993(m, g+8, g)
	a = m.M
	aN = *D(p.Add(a, v(u(g))+8))
	aO = base.F64_add(cl, aN)
	if base.F64_gt(aO, aK) == 0 {
		goto c
	}
	aP = base.F64_add(aM, base.F64_add(aO, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aP, V)), d(3.141592653589793)) != 0 {
		goto g
	}
	aQ = aP
h:
	if base.F64_lt(aQ, aN) != 0 {
		y = 1
		goto d
	}
c:
	X = 1
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cm, cn) != 0 {
		y = X
		goto d
	}
	co = *D(p.Add(a, v(u(e))+8))
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(co, cp) != 0 {
		y = X
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		q = 1
		goto a
	}
	Y = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, v(u(l0))+8))
	aU = *I(p.Add(a, v(u(l0))+4))
	aV = *I(p.Add(a, u(l0)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aW != Y {
		goto i
	}
	aX = *I(p.Add(a, v(u(l1))+64))
	aY = *I(p.Add(a, v(u(l1))+68))
	if u(aX+1) < u(aY) {
		q = Y
		goto a
	}
i:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aZ != 1 {
		goto j
	}
	aa = 1
	a0 = *I(p.Add(a, v(u(l2))+64))
	a1 = *I(p.Add(a, v(u(l2))+68))
	if u(a0+aa) < u(a1) {
		q = aa
		goto a
	}
j:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l1))+12))
	ab = a2 + a3*20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = K
	*I(p.Add(a, v(u(c))+376)) = G
	ac = *I(p.Add(a, v(u(l2))+16))
	if -1 < ac {
		goto k
	}
	L = Z + 4
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = O
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a6
	P = 0
	*I(p.Add(a, v(u(c))+356)) = P
	*I(p.Add(a, v(u(c))+352)) = P
	*I(p.Add(a, v(u(c))+348)) = P
	af = c + 376
	k = c + 356
	Q = c + 352
	ag = c + 348
	ah = c + 364
	ai = c + 360
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a7 + a8*t
	a9 = *I(p.Add(a, u(af)))
	ba = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = a9 + ba*t + t
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aj = R
m:
	ak = *I(p.Add(a, u(k)))
	bb = *I(p.Add(a, u(ag)))
	if ak == bb {
		al = aj
		goto n
	}
	bc = Fn29994(m, ae, ak, l1+t, f, s)
	a = m.M
	if bc != 0 {
		goto o
	}
	bd = *I(p.Add(a, u(Q)))
	al = bd
n:
	*I(p.Add(a, u(k))) = al
	A = 1
	*B(p.Add(a, v(u(c))+344)) = b(A)
	*I(p.Add(a, v(u(c))+340)) = K
	*I(p.Add(a, v(u(c))+336)) = G
	bg = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bg
	Fn30113(m, c+332, A)
	a = m.M
	an = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = an
	*I(p.Add(a, v(u(c))+352)) = an + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	bh = *I(p.Add(a, v(u(c))+352))
	bi = *I(p.Add(a, v(u(c))+348))
	if bh == bi {
		q = A
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+356))
	bk = Fn29994(m, 0-ae, bj, e, f, s)
	a = m.M
	if bk != 0 {
		q = A
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(c))+296)) = b(o)
	bl = 1
	*B(p.Add(a, v(u(c))+292)) = b(bl)
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = G
	bm = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bm
	bn = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bn
	bo = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bo
	bp = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bp
	*I(p.Add(a, v(u(c))+264)) = l1
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cq
	ao = z + 8
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = cr
	bq = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bq
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = br
	*I(p.Add(a, v(u(c))+252)) = o
	*I(p.Add(a, v(u(c))+248)) = o
	*I(p.Add(a, v(u(c))+244)) = o
	ap = c + 368
	l = c + 252
	T = c + 248
	aq = c + 244
	ar = c + 260
	as = c + 256
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bt = *I(p.Add(a, v(u(l2))+56))
	U = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bs + (o-bt)*U
	bu = *I(p.Add(a, u(ap)))
	bv = *I(p.Add(a, v(u(l2))+60))
	at = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = bu + (o-bv)*U + at
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + at
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = au
q:
	av = *I(p.Add(a, u(l)))
	bw = *I(p.Add(a, u(aq)))
	if av == bw {
		goto e
	}
	bx = Fn29994(m, ad, av+-24, l2+U, e, s)
	a = m.M
	if bx == 0 {
		goto e
	}
	aw = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aw + -24
	*I(p.Add(a, u(T))) = aw
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ax = 1
	*I(p.Add(a, u(ar))) = by + ax
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(as))) = bz + ax
	goto q
a:
	m.G0 = c + 384
	return q
g:
	aQ = V
	goto h
k:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	L = a4 + ac*24
	goto l
o:
	S = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = S + 24
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	am = 1
	*I(p.Add(a, u(ah))) = be + am
	*I(p.Add(a, u(Q))) = S
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ai))) = bf + am
	aj = S
	goto m
r:
	q = 0
	goto a
s:
	ay = 1
	*B(p.Add(a, v(u(c))+240)) = b(ay)
	*I(p.Add(a, v(u(c))+236)) = N
	*I(p.Add(a, v(u(c))+232)) = O
	bB = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bB
	Fn30283(m, c+228, ay)
	a = m.M
	az = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = az
	*I(p.Add(a, v(u(c))+248)) = az + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bC = *I(p.Add(a, v(u(c))+248))
	bD = *I(p.Add(a, v(u(c))+244))
	if bC == bD {
		goto f
	}
	bE = *I(p.Add(a, v(u(c))+252))
	bF = Fn29994(m, 0-ad, bE+-24, f, e, s)
	a = m.M
	if bF != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = N
	*I(p.Add(a, v(u(c))+180)) = O
	bG = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bG
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bH
	bI = *I(p.Add(a, v(u(c))+248))
	aA = -24
	*I(p.Add(a, v(u(c))+172)) = bI + aA
	bJ = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bJ + aA
	*I(p.Add(a, v(u(c))+160)) = l2
	cs = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cs
	ct = *J(p.Add(a, u(ao)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ct
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bK = Fn29995(m, c+32)
	a = m.M
	aB = -1
	*I(p.Add(a, v(u(c))+52)) = aB
	*I(p.Add(a, v(u(c))+36)) = aV
	*I(p.Add(a, v(u(c))+116)) = aB
	*I(p.Add(a, v(u(c))+100)) = aT
	bL = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bL
	cu = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cu
	bM = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bM
	cv = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cv
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bO = *I(p.Add(a, u(r)))
	bP = Fn39051(m, c+264, c+160, c, z, s, r)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto u
	}
	bR = *I(p.Add(a, u(r)))
	bS = *I(p.Add(a, v(u(r))+4))
	x = bR + (bN - bO)
v:
	if x == bS {
		goto w
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bT + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
b:
	x = x + 160
	goto v
e:
	bA = *I(p.Add(a, u(T)))
	*I(p.Add(a, u(l))) = bA
	goto s
f:
	ch = *I(p.Add(a, v(u(c))+356))
	aH = 24
	*I(p.Add(a, v(u(c))+356)) = ch + aH
	ci = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = ci + aH
	cj = *I(p.Add(a, v(u(c))+364))
	aI = 1
	*I(p.Add(a, v(u(c))+364)) = cj + aI
	Fn30113(m, c+332, aI)
	a = m.M
	ck = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = ck + 1
	goto p
u:
	return 0
w:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cb)), 9, 1))))
	if cc != 0 {
		goto r
	}
	cd = *I(p.Add(a, v(u(c))+252))
	aF = -24
	*I(p.Add(a, v(u(c))+252)) = cd + aF
	ce = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = ce + aF
	cf = *I(p.Add(a, v(u(c))+260))
	aG = 1
	*I(p.Add(a, v(u(c))+260)) = cf + aG
	Fn30283(m, c+228, aG)
	a = m.M
	cg = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = cg + 1
	goto t
x:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if b5 != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 3, 1))))
	if b7 != 70 {
		goto A
	}
	b8 = 1
	*B(p.Add(a, v(u(F))+9)) = b(b8)
B:
	goto b
z:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 3, 1))))
	if aE == 70 {
		goto C
	}
	if aE != 48 {
		goto D
	}
C:
	b1 = 1
	*B(p.Add(a, v(u(E))+9)) = b(b1)
E:
	b4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))) = b(b4)
	goto b
y:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	bV = *I(p.Add(a, v(u(aC))+28))
	if bU != bV {
		goto b
	}
	C = *I(p.Add(a, u(n)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))))
	if aD == 70 {
		goto F
	}
	if aD != 48 {
		goto G
	}
F:
	bX = 1
	*B(p.Add(a, v(u(C))+9)) = b(bX)
H:
	goto b
G:
	bY = i(*B(p.Add(a, u(C))))
	if 246 < u((bY+-58)&255) {
		goto I
	}
	bZ = 49
	*B(p.Add(a, u(C))) = b(bZ)
I:
	goto H
D:
	b2 = i(*B(p.Add(a, v(u(E))+3)))
	if 246 < u((b2+-58)&255) {
		goto J
	}
	b3 = 49
	*B(p.Add(a, v(u(E))+3)) = b(b3)
J:
	goto E
A:
	b9 = i(*B(p.Add(a, v(u(F))+3)))
	if 245 < u((b9+-58)&255) {
		goto K
	}
	ca = 48
	*B(p.Add(a, v(u(F))+3)) = b(ca)
K:
	goto B
}
func Fn39170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, q, P, e, f, r, Q, k, s, t, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, R, aL, aM, aN, aO, S, y, z, aP, aQ, T, U i
	var aR, A, C, E, V, W, aS, aT, F, X, g, G, Y, Z, aa, aU i
	var aV, w, aW, aX, H, ab, ac, aY, aZ, a0, ad, K, a1, ae, a2, x i
	var a3, af, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, bd, be, ag, h i
	var L, ah, ai, aj, bf, bg, N, bh, bi, ak, al, am, bj, bk, an, bl i
	var ao, bm, bn, ap, bo, aq, bp, bq, br, bs, O, bt, bu, bv, ar, bw i
	var as, at, bx, by, bz, bA, bB, bC, bD, bE, n, bF, bG, bH, bI, au i
	var bJ, bK, bL, bM, av, bN, bO, bP, bQ, aw, bR, bS, bT, bU, bV, ax i
	var bW, bX, ay, bY, bZ, az, b0, b1, aA, b2, o i
	var b3, b4, b5, b6, b7, b8, b9, ca d
	var cb, cc j
	_ = bB
	aB = m.G0
	c = aB - 336
	m.G0 = c
	q = 1
	P = 24
	e = l1 + P
	f = l2 + P
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b3, b4) != 0 {
		r = q
		goto c
	}
	b5 = *D(p.Add(a, u(e)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b5, b6) != 0 {
		r = q
		goto c
	}
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b8 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b7, b8) != 0 {
		r = q
		goto c
	}
	b9 = *D(p.Add(a, v(u(e))+8))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b9, ca) != 0 {
		r = q
		goto c
	}
	r = 0
c:
	if r != 0 {
		o = q
		goto a
	}
	Q = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aH != Q {
		goto f
	}
	aI = *I(p.Add(a, v(u(l1))+64))
	aJ = *I(p.Add(a, v(u(l1))+68))
	if u(aI+1) < u(aJ) {
		o = Q
		goto a
	}
f:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aK != 1 {
		goto g
	}
	R = 1
	aL = *I(p.Add(a, v(u(l2))+64))
	aM = *I(p.Add(a, v(u(l2))+68))
	if u(aL+R) < u(aM) {
		o = R
		goto a
	}
g:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+12))
	S = aN + aO*20
	y = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = z
	*I(p.Add(a, v(u(c))+328)) = y
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aQ = *I(p.Add(a, v(u(l2))+12))
	T = aP + aQ*44
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto h
	}
	A = T + 4
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = E
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aT
	F = 0
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = F
	*I(p.Add(a, v(u(c))+300)) = F
	X = c + 328
	g = c + 308
	G = c + 304
	Y = c + 300
	Z = c + 316
	aa = c + 312
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aV = *I(p.Add(a, v(u(l1))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aU + aV*w
	aW = *I(p.Add(a, u(X)))
	aX = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aW + aX*w + w
	H = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = H + w
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = H
	ab = H
j:
	ac = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, u(Y)))
	if ac == aY {
		ad = ab
		goto k
	}
	aZ = Fn29510(m, W, ac, l1+w, f, t)
	a = m.M
	if aZ != 0 {
		goto l
	}
	a0 = *I(p.Add(a, u(G)))
	ad = a0
k:
	*I(p.Add(a, u(g))) = ad
	x = 1
	*B(p.Add(a, v(u(c))+296)) = b(x)
	*I(p.Add(a, v(u(c))+292)) = z
	*I(p.Add(a, v(u(c))+288)) = y
	a3 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = a3
	Fn29670(m, c+284, x)
	a = m.M
	af = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = af
	*I(p.Add(a, v(u(c))+304)) = af + 24
	Fn29670(m, c+284, 1)
	a = m.M
m:
	a4 = *I(p.Add(a, v(u(c))+304))
	a5 = *I(p.Add(a, v(u(c))+300))
	if a4 == a5 {
		o = x
		goto a
	}
	a6 = *I(p.Add(a, v(u(c))+308))
	a7 = Fn29510(m, 0-W, a6, e, f, t)
	a = m.M
	if a7 != 0 {
		o = x
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+280)) = b(l)
	a8 = 1
	*B(p.Add(a, v(u(c))+276)) = b(a8)
	*I(p.Add(a, v(u(c))+272)) = z
	*I(p.Add(a, v(u(c))+268)) = y
	a9 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = a9
	ba = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = ba
	bb = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bb
	bc = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bc
	*I(p.Add(a, v(u(c))+248)) = l1
	bd = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bd
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = be
	*I(p.Add(a, v(u(c))+236)) = l
	*I(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+228)) = l
	ag = c + 320
	h = c + 236
	L = c + 232
	ah = c + 228
	ai = c + 244
	aj = c + 240
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bg = *I(p.Add(a, v(u(l2))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bf + (l-bg)*N
	bh = *I(p.Add(a, u(ag)))
	bi = *I(p.Add(a, v(u(l2))+60))
	ak = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bh + (l-bi)*N + ak
	al = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = al + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
n:
	am = *I(p.Add(a, u(h)))
	bj = *I(p.Add(a, u(ah)))
	if am == bj {
		goto d
	}
	bk = Fn29510(m, V, am+-24, l2+N, e, t)
	a = m.M
	if bk == 0 {
		goto d
	}
	an = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = an + -24
	*I(p.Add(a, u(L))) = an
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(ai))) = bl + ao
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bm + ao
	goto n
a:
	m.G0 = c + 336
	return o
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	A = aR + U*24
	goto i
l:
	K = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = K + 24
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = a1 + ae
	*I(p.Add(a, u(G))) = K
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = a2 + ae
	ab = K
	goto j
o:
	o = 0
	goto a
p:
	ap = 1
	*B(p.Add(a, v(u(c))+224)) = b(ap)
	*I(p.Add(a, v(u(c))+220)) = C
	*I(p.Add(a, v(u(c))+216)) = E
	bo = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bo
	Fn30981(m, c+212, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aq
	*I(p.Add(a, v(u(c))+232)) = aq + -24
	Fn30981(m, c+212, 1)
	a = m.M
q:
	bp = *I(p.Add(a, v(u(c))+232))
	bq = *I(p.Add(a, v(u(c))+228))
	if bp == bq {
		goto e
	}
	br = *I(p.Add(a, v(u(c))+236))
	bs = Fn29510(m, 0-V, br+-24, f, e, t)
	a = m.M
	if bs != 0 {
		goto e
	}
	O = 0
	*B(p.Add(a, v(u(c))+208)) = b(O)
	*B(p.Add(a, v(u(c))+204)) = b(O)
	*I(p.Add(a, v(u(c))+200)) = C
	*I(p.Add(a, v(u(c))+196)) = E
	bt = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bt
	bu = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bu
	bv = *I(p.Add(a, v(u(c))+232))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = bv + ar
	bw = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bw + ar
	*I(p.Add(a, v(u(c))+176)) = l2
	as = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 160, 4))) = O
	at = -1
	*I(p.Add(a, v(u(c))+60)) = at
	*I(p.Add(a, v(u(c))+44)) = aG
	*I(p.Add(a, v(u(c))+124)) = at
	*I(p.Add(a, v(u(c))+108)) = aE
	bx = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = bx
	cb = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = cb
	by = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = by
	cc = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cc
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bA = *I(p.Add(a, u(s)))
	bB = Fn38085(m, c+248, c+176, as, aC, t, s)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto r
	}
	bD = *I(p.Add(a, u(s)))
	bE = *I(p.Add(a, v(u(s))+4))
	n = bD + (bz - bA)
s:
	if n == bE {
		goto t
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	switch bF + -1 {
	case 0, 2:
		goto u
	case 1:
		goto v
	case 3:
		goto w
	default:
	}
b:
	n = n + 168
	goto s
d:
	bn = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(h))) = bn
	goto p
e:
	bZ = *I(p.Add(a, v(u(c))+308))
	az = 24
	*I(p.Add(a, v(u(c))+308)) = bZ + az
	b0 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = b0 + az
	b1 = *I(p.Add(a, v(u(c))+316))
	aA = 1
	*I(p.Add(a, v(u(c))+316)) = b1 + aA
	Fn29670(m, c+284, aA)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = b2 + 1
	goto m
r:
	return 0
t:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 9, 1))))
	if bU != 0 {
		goto o
	}
	bV = *I(p.Add(a, v(u(c))+236))
	ax = -24
	*I(p.Add(a, v(u(c))+236)) = bV + ax
	bW = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bW + ax
	bX = *I(p.Add(a, v(u(c))+244))
	ay = 1
	*I(p.Add(a, v(u(c))+244)) = bX + ay
	Fn30981(m, c+212, ay)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bY + 1
	goto q
u:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))))
	if 245 < u((bR+-58)&255) {
		goto b
	}
	bS = 48
	*B(p.Add(a, v(u(aw))+1)) = b(bS)
	goto b
w:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	if 246 < u((bN+-58)&255) {
		goto x
	}
	bO = 49
	*B(p.Add(a, v(u(av))+1)) = b(bO)
x:
	bP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))) = b(bP)
	goto b
v:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n+104)), 0, 4)))
	au = bH + bI*44
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	bK = *I(p.Add(a, v(u(au))+28))
	if bJ != bK {
		goto b
	}
	bL = *I(p.Add(a, u(k)))
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 9, 1))) = b(bM)
	goto b
}
func Fn39272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, X, aP i
	var aQ, aR, aS, aT, aU, aV, Y, aW, aX, aY, aZ, Z, E, F, G, K i
	var aa, ab, a0, a1, L, ac, k, N, ad, ae, af, a2, a3, s, a4, a5 i
	var O, ag, ah, a6, a7, a8, ai, P, a9, aj, ba, z, bb, ak, bc, bd i
	var be, bf, A, bg, bh, bi, bj, bk, al, bl, bm, am, l, Q, an, ao i
	var ap, bn, bo, t, bp, bq, R, aq, ar, br, bs, bt, as, S, bu, at i
	var bv, au, bw, av, bx, by, bz, bA, w, bB, bC, bD, bE, bF, aw, bG i
	var bH, bI, bJ, bK, bL, bM, bN, n, ax, ay, az, bO, bP, bQ, bR, aA i
	var bS, bT, bU, bV, bW, aB, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3 i
	var o i
	var aF, aG, aH, T, aI, b4, aJ, aK, aL, aM, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b4, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = V
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != W {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = W
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
i:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	Z = aY + aZ*20
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a1
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto k
	}
	a7 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(N)))
	ai = a8
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bb = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bb
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bc = *I(p.Add(a, v(u(c))+352))
	bd = *I(p.Add(a, v(u(c))+348))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+356))
	bf = Fn29994(m, 0-ab, be, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b9
	al = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + bo*t
	bp = *I(p.Add(a, u(am)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bp + bq*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(an)))
	if ar == br {
		as = aq
		goto o
	}
	bs = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bs != 0 {
		goto p
	}
	bt = *I(p.Add(a, u(Q)))
	as = bt
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29994(m, 0-aa, bz, f, e, r)
	a = m.M
	if bA != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bC
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	*I(p.Add(a, v(u(c))+160)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cb
	cc = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aP
	bG = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	n = bM + (bI - bJ)
s:
	if n == bN {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bO+-58)&255) {
		goto b
	}
	bP = 49
	*B(p.Add(a, u(az))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(N))) = P
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bu + at
	*I(p.Add(a, u(Q))) = S
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + at
	aq = S
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b0 + aD
	b1 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b2 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bY + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bZ + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn39300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, R, e, f, aN, g, S, t, T, w, o, q, x, aO, aP i
	var U, aQ, aR, aS, aT, aU, V, aV, aW, z, A, aX, aY, W, X, aZ i
	var C, E, F, Y, Z, a0, a1, G, aa, h, H, ab, ac, ad, a2, a3 i
	var r, a4, a5, K, ae, af, a6, a7, a8, ag, L, a9, ah, ba, y, bb i
	var ai, bc, bd, be, bf, l, bg, bh, bi, bj, bk, aj, bl, bm, ak, k i
	var N, al, am, an, bn, bo, O, bp, bq, ao, ap, aq, br, bs, ar, bt i
	var as, bu, bv, at, bw, au, bx, by, bz, bA, P, bB, bC, bD, av, bE i
	var aw, ax, bF, bG, bH, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, ay i
	var bR, bS, az, bT, bU, bV, bW, bX, bY, aA, bZ, b0, aB, b1, b2, aC i
	var b3, b4, aD, b5, n i
	var aE, aF, aG, Q, aH, b6, aI, aJ, aK, aL, b7, b8, b9, ca d
	var cb, cc, cd, ce, cf, cg j
	_ = bJ
	aM = m.G0
	c = aM - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
	aN = m.G0
	g = aN - 16
	m.G0 = g
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aG
	if base.F64_lt(base.F64_sub(aF, aE), d(6.283185307179586)) == 0 {
		goto c
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(Q, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b6 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b6, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aL = aK
h:
	if base.F64_lt(aL, aI) != 0 {
		t = 1
		goto d
	}
c:
	S = 1
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b7, b8) != 0 {
		t = S
		goto d
	}
	b9 = *D(p.Add(a, v(u(e))+8))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b9, ca) != 0 {
		t = S
		goto d
	}
	t = 0
d:
	m.G0 = g + 16
	if t != 0 {
		n = 1
		goto a
	}
	T = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != T {
		goto i
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		n = T
		goto a
	}
i:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto j
	}
	V = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+V) < u(aW) {
		n = V
		goto a
	}
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aY = *I(p.Add(a, v(u(l2))+12))
	W = aX + aY*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a1
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a2 + a3*r
	a4 = *I(p.Add(a, u(aa)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a4 + a5*r + r
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + r
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	a6 = *I(p.Add(a, u(ab)))
	if af == a6 {
		ag = ae
		goto n
	}
	a7 = Fn29994(m, Z, af, l1+r, f, q)
	a = m.M
	if a7 != 0 {
		goto o
	}
	a8 = *I(p.Add(a, u(H)))
	ag = a8
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	bb = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bb
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bc = *I(p.Add(a, v(u(c))+368))
	bd = *I(p.Add(a, v(u(c))+364))
	if bc == bd {
		n = y
		goto a
	}
	be = *I(p.Add(a, v(u(c))+372))
	bf = Fn29994(m, 0-Z, be, e, f, q)
	a = m.M
	if bf != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+312)) = b(l)
	bg = 1
	*B(p.Add(a, v(u(c))+308)) = b(bg)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bh = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bh
	bi = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bi
	bj = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bj
	bk = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bk
	*I(p.Add(a, v(u(c))+280)) = l1
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cb
	aj = x + 8
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cc
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bm
	*I(p.Add(a, v(u(c))+268)) = l
	*I(p.Add(a, v(u(c))+264)) = l
	*I(p.Add(a, v(u(c))+260)) = l
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bn + (l-bo)*O
	bp = *I(p.Add(a, u(ak)))
	bq = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bp + (l-bq)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	br = *I(p.Add(a, u(al)))
	if aq == br {
		goto e
	}
	bs = Fn29994(m, Y, aq+-24, l2+O, e, q)
	a = m.M
	if bs == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = bt + as
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bu + as
	goto q
a:
	m.G0 = c + 400
	return n
g:
	aL = Q
	goto h
k:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = aZ + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a9 + ah
	*I(p.Add(a, u(H))) = L
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = ba + ah
	ae = L
	goto m
r:
	n = 0
	goto a
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bw
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bx = *I(p.Add(a, v(u(c))+264))
	by = *I(p.Add(a, v(u(c))+260))
	if bx == by {
		goto f
	}
	bz = *I(p.Add(a, v(u(c))+268))
	bA = Fn29994(m, 0-Y, bz+-24, f, e, q)
	a = m.M
	if bA != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bB = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bB
	bC = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bC
	bD = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bD + av
	bE = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bE + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cd = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cd
	ce = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = ce
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aQ
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aP
	bF = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bF
	cf = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = cf
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bG
	cg = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cg
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bI = *I(p.Add(a, u(o)))
	bJ = Fn38925(m, c+280, c+176, aw, x, q, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto u
	}
	bL = *I(p.Add(a, u(o)))
	bM = *I(p.Add(a, v(u(o))+4))
	s = bL + (bH - bI)
v:
	if s == bM {
		goto w
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(s+32)), 0, 4)))
	switch bN + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	s = s + 168
	goto v
e:
	bv = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = bv
	goto s
f:
	b2 = *I(p.Add(a, v(u(c))+372))
	aC = 24
	*I(p.Add(a, v(u(c))+372)) = b2 + aC
	b3 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b3 + aC
	b4 = *I(p.Add(a, v(u(c))+380))
	aD = 1
	*I(p.Add(a, v(u(c))+380)) = b4 + aD
	Fn30113(m, c+348, aD)
	a = m.M
	b5 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b5 + 1
	goto p
u:
	return 0
w:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 9, 1))))
	if bX != 0 {
		goto r
	}
	bY = *I(p.Add(a, v(u(c))+268))
	aA = -24
	*I(p.Add(a, v(u(c))+268)) = bY + aA
	bZ = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bZ + aA
	b0 = *I(p.Add(a, v(u(c))+276))
	aB = 1
	*I(p.Add(a, v(u(c))+276)) = b0 + aB
	Fn30283(m, c+244, aB)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b1 + 1
	goto t
y:
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(bV)
	goto b
x:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 4)))
	ay = bP + bQ*44
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bS = *I(p.Add(a, v(u(ay))+28))
	if bR != bS {
		goto b
	}
	az = *I(p.Add(a, u(w)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bT+-58)&255) {
		goto b
	}
	bU = 49
	*B(p.Add(a, u(az))) = b(bU)
	goto b
}
func Fn39302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, aP, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, E, F, aY, aZ, Z, G, K i
	var aa, ab, a0, a1, L, ac, k, N, ad, ae, af, a2, a3, s, a4, a5 i
	var O, ag, ah, a6, a7, a8, ai, P, a9, aj, ba, z, bb, ak, bc, bd i
	var be, bf, A, bg, bh, bi, bj, bk, al, bl, bm, am, l, Q, an, ao i
	var ap, bn, bo, t, bp, bq, R, aq, ar, br, bs, bt, as, S, bu, at i
	var bv, au, bw, av, bx, by, bz, bA, w, bB, bC, bD, bE, bF, aw, bG i
	var bH, bI, bJ, bK, bL, bM, bN, n, ax, ay, az, bO, bP, bQ, bR, aA i
	var bS, bT, bU, bV, bW, aB, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3 i
	var o i
	var aF, aG, aH, T, aI, b4, aJ, aK, aL, aM, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b4, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = V
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != W {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = W
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+12))
	Z = aY + aZ*20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a1
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto k
	}
	a7 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(N)))
	ai = a8
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bb = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bb
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bc = *I(p.Add(a, v(u(c))+352))
	bd = *I(p.Add(a, v(u(c))+348))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+356))
	bf = Fn29994(m, 0-ab, be, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b9
	al = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + bo*t
	bp = *I(p.Add(a, u(am)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bp + bq*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(an)))
	if ar == br {
		as = aq
		goto o
	}
	bs = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bs != 0 {
		goto p
	}
	bt = *I(p.Add(a, u(Q)))
	as = bt
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29994(m, 0-aa, bz, f, e, r)
	a = m.M
	if bA != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bC
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	*I(p.Add(a, v(u(c))+160)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cb
	cc = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aQ
	bG = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	n = bM + (bI - bJ)
s:
	if n == bN {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bO+-58)&255) {
		goto b
	}
	bP = 49
	*B(p.Add(a, u(az))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(N))) = P
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bu + at
	*I(p.Add(a, u(Q))) = S
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + at
	aq = S
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b0 + aD
	b1 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b2 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bY + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bZ + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn39490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, o, R, e, f, q, S, y, r, s, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, T, aM, aN, aO, aP, U, V, aQ, C, E, F, aR i
	var aS, W, X, aT, G, K, L, Y, Z, aU, aV, t, aa, g, N, ab i
	var ac, ad, aW, aX, O, aY, aZ, ae, af, ag, a0, a1, ah, a2, ai, a3 i
	var a4, z, a5, aj, a6, a7, a8, a9, l, ba, bb, bc, bd, A, be, bf i
	var bg, ak, k, P, al, am, an, bh, bi, Q, bj, bk, ao, ap, bl, bm i
	var aq, bn, ar, bo, bp, as, bq, at, br, bs, bt, bu, w, bv, bw, bx i
	var au, by, bz, av, bA, bB, bC, bD, bE, bF, bG, bH, x, bI, aw, bJ i
	var bK, bL, bM, bN, ax, bO, bP, bQ, bR, bS, ay, bT, bU, az, bV, bW i
	var aA, bX, bY, aB, bZ, n i
	var b0, b1, b2, b3, b4, b5, b6, b7 d
	var b8, b9 j
	_, _ = bz, bE
	aC = m.G0
	c = aC - 304
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b0, b1) != 0 {
		q = o
		goto b
	}
	b2 = *D(p.Add(a, u(e)))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b2, b3) != 0 {
		q = o
		goto b
	}
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b5 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b4, b5) != 0 {
		q = o
		goto b
	}
	b6 = *D(p.Add(a, v(u(e))+8))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b6, b7) != 0 {
		q = o
		goto b
	}
	q = 0
b:
	if q != 0 {
		n = o
		goto a
	}
	S = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aD = *I(p.Add(a, v(u(l0))+16))
	aE = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aI != S {
		goto h
	}
	aJ = *I(p.Add(a, v(u(l1))+64))
	aK = *I(p.Add(a, v(u(l1))+68))
	if u(aJ+1) < u(aK) {
		n = S
		goto a
	}
h:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aL != 1 {
		goto i
	}
	T = 1
	aM = *I(p.Add(a, v(u(l2))+64))
	aN = *I(p.Add(a, v(u(l2))+68))
	if u(aM+T) < u(aN) {
		n = T
		goto a
	}
i:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aP = *I(p.Add(a, v(u(l1))+12))
	U = aO + aP*44
	V = *I(p.Add(a, v(u(l1))+16))
	if -1 < V {
		goto j
	}
	C = U + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aS = *I(p.Add(a, v(u(l2))+12))
	W = aR + aS*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto l
	}
	G = W + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aU = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aV
	t = 0
	*I(p.Add(a, v(u(c))+276)) = t
	*I(p.Add(a, v(u(c))+272)) = t
	*I(p.Add(a, v(u(c))+268)) = t
	aa = c + 296
	g = c + 276
	N = c + 272
	ab = c + 268
	ac = c + 284
	ad = c + 280
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aX = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aW + (t-aX)*O
	aY = *I(p.Add(a, u(aa)))
	aZ = *I(p.Add(a, v(u(l1))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aY + (t-aZ)*O + ae
	af = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = af
n:
	ag = *I(p.Add(a, u(g)))
	a0 = *I(p.Add(a, u(ab)))
	if ag == a0 {
		goto d
	}
	a1 = Fn29510(m, Z, ag+-24, l1+O, f, s)
	a = m.M
	if a1 == 0 {
		goto d
	}
	ah = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ah + -24
	*I(p.Add(a, u(N))) = ah
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = a2 + ai
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a3 + ai
	goto n
a:
	m.G0 = c + 304
	return n
j:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	C = aQ + V*24
	goto k
l:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	G = aT + X*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	a5 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = a5
	Fn30981(m, c+252, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = aj
	*I(p.Add(a, v(u(c))+272)) = aj + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a6 = *I(p.Add(a, v(u(c))+272))
	a7 = *I(p.Add(a, v(u(c))+268))
	if a6 == a7 {
		n = z
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+276))
	a9 = Fn29510(m, 0-Z, a8+-24, e, f, s)
	a = m.M
	if a9 != 0 {
		n = z
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+248)) = b(l)
	ba = 1
	*B(p.Add(a, v(u(c))+244)) = b(ba)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	bb = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = bb
	bc = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = bc
	*I(p.Add(a, v(u(c))+216)) = l1
	bd = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = bd + A
	be = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = be + A
	bf = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bg
	*I(p.Add(a, v(u(c))+204)) = l
	*I(p.Add(a, v(u(c))+200)) = l
	*I(p.Add(a, v(u(c))+196)) = l
	ak = c + 288
	k = c + 204
	P = c + 200
	al = c + 196
	am = c + 212
	an = c + 208
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bi = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bh + (l-bi)*Q
	bj = *I(p.Add(a, u(ak)))
	bk = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bj + (l-bk)*Q + A
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
q:
	ap = *I(p.Add(a, u(k)))
	bl = *I(p.Add(a, u(al)))
	if ap == bl {
		goto e
	}
	bm = Fn29510(m, Y, ap+-24, l2+Q, e, s)
	a = m.M
	if bm == 0 {
		goto e
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bn + ar
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bo + ar
	goto q
d:
	a4 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a4
	goto o
r:
	n = 0
	goto a
s:
	as = 1
	*B(p.Add(a, v(u(c))+192)) = b(as)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bq = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bq
	Fn30981(m, c+180, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = at
	*I(p.Add(a, v(u(c))+200)) = at + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	br = *I(p.Add(a, v(u(c))+200))
	bs = *I(p.Add(a, v(u(c))+196))
	if br == bs {
		goto f
	}
	bt = *I(p.Add(a, v(u(c))+204))
	bu = Fn29510(m, 0-Y, bt+-24, f, e, s)
	a = m.M
	if bu != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bv = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bv
	bw = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bw
	bx = *I(p.Add(a, v(u(c))+200))
	au = -24
	*I(p.Add(a, v(u(c))+156)) = bx + au
	by = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = by + au
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bz = Fn35543(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aH
	*I(p.Add(a, v(u(c))+108)) = av
	*I(p.Add(a, v(u(c))+92)) = aF
	bA = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bA
	b8 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b8
	bB = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bB
	b9 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = b9
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bD = *I(p.Add(a, u(r)))
	bE = Fn37211(m, c+216, c+144, c, aD, s, r)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto u
	}
	bG = *I(p.Add(a, u(r)))
	bH = *I(p.Add(a, v(u(r))+4))
	x = bG + (bC - bD)
v:
	if x == bH {
		goto w
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bI + -3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
c:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bN != 4 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if 247 < u((bO+-58)&255) {
		goto g
	}
	bP = 50
	*B(p.Add(a, u(ax))) = b(bP)
g:
	x = x + 144
	goto v
e:
	bp = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bp
	goto s
f:
	bW = *I(p.Add(a, v(u(c))+276))
	aA = -24
	*I(p.Add(a, v(u(c))+276)) = bW + aA
	bX = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bX + aA
	bY = *I(p.Add(a, v(u(c))+284))
	aB = 1
	*I(p.Add(a, v(u(c))+284)) = bY + aB
	Fn30981(m, c+252, aB)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bZ + 1
	goto p
u:
	return 0
w:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 9, 1))))
	if bR != 0 {
		goto r
	}
	bS = *I(p.Add(a, v(u(c))+204))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bS + ay
	bT = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = bT + ay
	bU = *I(p.Add(a, v(u(c))+212))
	az = 1
	*I(p.Add(a, v(u(c))+212)) = bU + az
	Fn30981(m, c+180, az)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bV + 1
	goto t
x:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 9, 1))) = b(bM)
	goto c
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 247 < u((bJ+-58)&255) {
		goto c
	}
	bK = 50
	*B(p.Add(a, u(aw))) = b(bK)
	goto c
}
func Fn39584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, X, aP i
	var aQ, aR, aS, aT, aU, aV, Y, aW, aX, aY, aZ, Z, E, F, G, K i
	var aa, ab, a0, a1, L, ac, k, N, ad, ae, af, a2, a3, s, a4, a5 i
	var O, ag, ah, a6, a7, a8, ai, P, a9, aj, ba, z, bb, ak, bc, bd i
	var be, bf, A, bg, bh, bi, bj, bk, al, bl, bm, am, l, Q, an, ao i
	var ap, bn, bo, t, bp, bq, R, aq, ar, br, bs, bt, as, S, bu, at i
	var bv, au, bw, av, bx, by, bz, bA, w, bB, bC, bD, bE, bF, aw, bG i
	var bH, bI, bJ, bK, bL, bM, bN, n, ax, ay, az, bO, bP, bQ, bR, aA i
	var bS, bT, bU, bV, bW, aB, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3 i
	var o i
	var aF, aG, aH, T, aI, b4, aJ, aK, aL, aM, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b4, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = V
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != W {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = W
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
i:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	Z = aY + aZ*20
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a1
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto k
	}
	a7 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(N)))
	ai = a8
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bb = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bb
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bc = *I(p.Add(a, v(u(c))+352))
	bd = *I(p.Add(a, v(u(c))+348))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+356))
	bf = Fn29994(m, 0-ab, be, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b9
	al = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + bo*t
	bp = *I(p.Add(a, u(am)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bp + bq*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(an)))
	if ar == br {
		as = aq
		goto o
	}
	bs = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bs != 0 {
		goto p
	}
	bt = *I(p.Add(a, u(Q)))
	as = bt
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29994(m, 0-aa, bz, f, e, r)
	a = m.M
	if bA != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bC
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	*I(p.Add(a, v(u(c))+160)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cb
	cc = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aP
	bG = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	n = bM + (bI - bJ)
s:
	if n == bN {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bO+-58)&255) {
		goto b
	}
	bP = 49
	*B(p.Add(a, u(az))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(N))) = P
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bu + at
	*I(p.Add(a, u(Q))) = S
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + at
	aq = S
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b0 + aD
	b1 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b2 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bY + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bZ + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn43159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, aP, aQ i
	var aR, aS, aT, aU, aV, aW, X, aX, aY, aZ, a0, Y, Z, E, F, a1 i
	var a2, aa, G, K, ab, ac, a3, a4, L, ad, k, N, ae, af, ag, a5 i
	var a6, s, a7, a8, O, ah, ai, a9, ba, bb, aj, P, bc, ak, bd, z i
	var be, al, bf, bg, bh, bi, A, bj, bk, bl, bm, bn, am, bo, bp, an i
	var l, Q, ao, ap, aq, bq, br, t, bs, bt, R, ar, as, bu, bv, bw i
	var at, S, bx, au, by, av, bz, aw, bA, bB, bC, bD, w, bE, bF, bG i
	var bH, bI, ax, bJ, bK, bL, bM, bN, bO, bP, bQ, n, ay, az, bR, bS i
	var bT, bU, aA, bV, bW, bX, bY, bZ, aB, b0, b1, aC, b2, b3, aD, b4 i
	var b5, aE, b6, o i
	var aF, aG, aH, T, aI, b7, aJ, aK, aL, aM, b8, b9, ca, cb d
	var cc, cd, ce, cf, cg, ch j
	_, _ = bI, bN
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b7 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b7, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b8, b9) != 0 {
		x = V
		goto d
	}
	ca = *D(p.Add(a, v(u(e))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ca, cb) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != W {
		goto h
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = W
		goto a
	}
h:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto i
	}
	X = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+X) < u(aY) {
		o = X
		goto a
	}
i:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l1))+12))
	Y = 20
	Z = aZ + a0*Y
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	a2 = *I(p.Add(a, v(u(l2))+12))
	aa = a1 + a2*Y
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a4
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ad = c + 376
	k = c + 356
	N = c + 352
	ae = c + 348
	af = c + 364
	ag = c + 360
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a5 + a6*s
	a7 = *I(p.Add(a, u(ad)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a7 + a8*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
j:
	ai = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, u(ae)))
	if ai == a9 {
		aj = ah
		goto k
	}
	ba = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if ba != 0 {
		goto l
	}
	bb = *I(p.Add(a, u(N)))
	aj = bb
k:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	be = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = be
	Fn30113(m, c+332, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = al
	*I(p.Add(a, v(u(c))+352)) = al + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bf = *I(p.Add(a, v(u(c))+352))
	bg = *I(p.Add(a, v(u(c))+348))
	if bf == bg {
		o = z
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+356))
	bi = Fn29994(m, 0-ac, bh, e, f, r)
	a = m.M
	if bi != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bj = 1
	*B(p.Add(a, v(u(c))+292)) = b(bj)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bk = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bk
	bl = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bl
	bm = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bm
	bn = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bn
	*I(p.Add(a, v(u(c))+264)) = l1
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cc
	am = y + 8
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = cd
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bp
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	an = c + 368
	l = c + 252
	Q = c + 248
	ao = c + 244
	ap = c + 260
	aq = c + 256
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bq + br*t
	bs = *I(p.Add(a, u(an)))
	bt = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bs + bt*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	ar = R
n:
	as = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, u(ao)))
	if as == bu {
		at = ar
		goto o
	}
	bv = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bv != 0 {
		goto p
	}
	bw = *I(p.Add(a, u(Q)))
	at = bw
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bz = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bz
	Fn30113(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bA = *I(p.Add(a, v(u(c))+248))
	bB = *I(p.Add(a, v(u(c))+244))
	if bA == bB {
		goto e
	}
	bC = *I(p.Add(a, v(u(c))+252))
	bD = Fn29994(m, 0-ab, bC, f, e, r)
	a = m.M
	if bD != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bE = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bE
	bF = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bF
	bG = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bG
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bH
	*I(p.Add(a, v(u(c))+160)) = l2
	ce = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = ce
	cf = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cf
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bI = Fn29995(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aS
	*I(p.Add(a, v(u(c))+116)) = ax
	*I(p.Add(a, v(u(c))+100)) = aQ
	bJ = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bJ
	cg = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cg
	bK = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bK
	ch = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ch
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bM = *I(p.Add(a, u(q)))
	bN = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto r
	}
	bP = *I(p.Add(a, u(q)))
	bQ = *I(p.Add(a, v(u(q))+4))
	n = bP + (bL - bM)
s:
	if n == bQ {
		goto t
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ay == 2 {
		goto u
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if az != 2 {
		goto v
	}
u:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 9, 1))) = b(bS)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bc + ak
	*I(p.Add(a, u(N))) = P
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bd + ak
	ah = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bx + au
	*I(p.Add(a, u(Q))) = S
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = by + au
	ar = S
	goto n
e:
	b3 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b3 + aD
	b4 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b4 + aD
	b5 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b5 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b6 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b6 + 1
	goto m
r:
	return 0
t:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 9, 1))))
	if bY != 0 {
		goto w
	}
	bZ = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bZ + aB
	b0 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b0 + aB
	b1 = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = b1 + aC
	Fn30113(m, c+228, aC)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b2 + 1
	goto q
v:
	switch ay + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch az + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bU != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bV+-58)&255) {
		goto b
	}
	bW = 48
	*B(p.Add(a, u(aA))) = b(bW)
	goto b
}
func Fn43172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, R, e, f, aN, g, S, t, T, w, o, q, x, aO, aP i
	var U, aQ, aR, aS, aT, aU, V, aV, aW, z, A, aX, aY, W, X, aZ i
	var C, E, F, Y, Z, a0, a1, G, aa, h, H, ab, ac, ad, a2, a3 i
	var r, a4, a5, K, ae, af, a6, a7, a8, ag, L, a9, ah, ba, y, bb i
	var ai, bc, bd, be, bf, l, bg, bh, bi, bj, bk, aj, bl, bm, ak, k i
	var N, al, am, an, bn, bo, O, bp, bq, ao, ap, aq, br, bs, ar, bt i
	var as, bu, bv, at, bw, au, bx, by, bz, bA, P, bB, bC, bD, av, bE i
	var aw, ax, bF, bG, bH, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, ay i
	var bR, bS, az, bT, bU, bV, bW, bX, bY, aA, bZ, b0, aB, b1, b2, aC i
	var b3, b4, aD, b5, n i
	var aE, aF, aG, Q, aH, b6, aI, aJ, aK, aL, b7, b8, b9, ca d
	var cb, cc, cd, ce, cf, cg j
	_ = bJ
	aM = m.G0
	c = aM - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
	aN = m.G0
	g = aN - 16
	m.G0 = g
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aG
	if base.F64_lt(base.F64_sub(aF, aE), d(6.283185307179586)) == 0 {
		goto c
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(Q, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b6 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b6, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aL = aK
h:
	if base.F64_lt(aL, aI) != 0 {
		t = 1
		goto d
	}
c:
	S = 1
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b7, b8) != 0 {
		t = S
		goto d
	}
	b9 = *D(p.Add(a, v(u(e))+8))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b9, ca) != 0 {
		t = S
		goto d
	}
	t = 0
d:
	m.G0 = g + 16
	if t != 0 {
		n = 1
		goto a
	}
	T = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != T {
		goto i
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		n = T
		goto a
	}
i:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto j
	}
	V = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+V) < u(aW) {
		n = V
		goto a
	}
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aY = *I(p.Add(a, v(u(l2))+12))
	W = aX + aY*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a1
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a2 + a3*r
	a4 = *I(p.Add(a, u(aa)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a4 + a5*r + r
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + r
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	a6 = *I(p.Add(a, u(ab)))
	if af == a6 {
		ag = ae
		goto n
	}
	a7 = Fn29994(m, Z, af, l1+r, f, q)
	a = m.M
	if a7 != 0 {
		goto o
	}
	a8 = *I(p.Add(a, u(H)))
	ag = a8
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	bb = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bb
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bc = *I(p.Add(a, v(u(c))+368))
	bd = *I(p.Add(a, v(u(c))+364))
	if bc == bd {
		n = y
		goto a
	}
	be = *I(p.Add(a, v(u(c))+372))
	bf = Fn29994(m, 0-Z, be, e, f, q)
	a = m.M
	if bf != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+312)) = b(l)
	bg = 1
	*B(p.Add(a, v(u(c))+308)) = b(bg)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bh = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bh
	bi = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bi
	bj = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bj
	bk = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bk
	*I(p.Add(a, v(u(c))+280)) = l1
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cb
	aj = x + 8
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cc
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bm
	*I(p.Add(a, v(u(c))+268)) = l
	*I(p.Add(a, v(u(c))+264)) = l
	*I(p.Add(a, v(u(c))+260)) = l
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bn + (l-bo)*O
	bp = *I(p.Add(a, u(ak)))
	bq = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bp + (l-bq)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	br = *I(p.Add(a, u(al)))
	if aq == br {
		goto e
	}
	bs = Fn29994(m, Y, aq+-24, l2+O, e, q)
	a = m.M
	if bs == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = bt + as
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bu + as
	goto q
a:
	m.G0 = c + 400
	return n
g:
	aL = Q
	goto h
k:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = aZ + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a9 + ah
	*I(p.Add(a, u(H))) = L
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = ba + ah
	ae = L
	goto m
r:
	n = 0
	goto a
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bw
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bx = *I(p.Add(a, v(u(c))+264))
	by = *I(p.Add(a, v(u(c))+260))
	if bx == by {
		goto f
	}
	bz = *I(p.Add(a, v(u(c))+268))
	bA = Fn29994(m, 0-Y, bz+-24, f, e, q)
	a = m.M
	if bA != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bB = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bB
	bC = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bC
	bD = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bD + av
	bE = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bE + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cd = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cd
	ce = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = ce
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aQ
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aP
	bF = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bF
	cf = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = cf
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bG
	cg = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cg
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bI = *I(p.Add(a, u(o)))
	bJ = Fn38925(m, c+280, c+176, aw, x, q, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto u
	}
	bL = *I(p.Add(a, u(o)))
	bM = *I(p.Add(a, v(u(o))+4))
	s = bL + (bH - bI)
v:
	if s == bM {
		goto w
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(s+32)), 0, 4)))
	switch bN + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	s = s + 168
	goto v
e:
	bv = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = bv
	goto s
f:
	b2 = *I(p.Add(a, v(u(c))+372))
	aC = 24
	*I(p.Add(a, v(u(c))+372)) = b2 + aC
	b3 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b3 + aC
	b4 = *I(p.Add(a, v(u(c))+380))
	aD = 1
	*I(p.Add(a, v(u(c))+380)) = b4 + aD
	Fn30113(m, c+348, aD)
	a = m.M
	b5 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b5 + 1
	goto p
u:
	return 0
w:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 9, 1))))
	if bX != 0 {
		goto r
	}
	bY = *I(p.Add(a, v(u(c))+268))
	aA = -24
	*I(p.Add(a, v(u(c))+268)) = bY + aA
	bZ = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bZ + aA
	b0 = *I(p.Add(a, v(u(c))+276))
	aB = 1
	*I(p.Add(a, v(u(c))+276)) = b0 + aB
	Fn30283(m, c+244, aB)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b1 + 1
	goto t
y:
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(bV)
	goto b
x:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 4)))
	ay = bP + bQ*44
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bS = *I(p.Add(a, v(u(ay))+28))
	if bR != bS {
		goto b
	}
	az = *I(p.Add(a, u(w)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bT+-58)&255) {
		goto b
	}
	bU = 49
	*B(p.Add(a, u(az))) = b(bU)
	goto b
}
func Fn43353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, X, aP i
	var aQ, aR, aS, aT, aU, aV, Y, aW, aX, aY, aZ, Z, E, F, G, K i
	var aa, ab, a0, a1, L, ac, k, N, ad, ae, af, a2, a3, s, a4, a5 i
	var O, ag, ah, a6, a7, a8, ai, P, a9, aj, ba, z, bb, ak, bc, bd i
	var be, bf, A, bg, bh, bi, bj, bk, al, bl, bm, am, l, Q, an, ao i
	var ap, bn, bo, t, bp, bq, R, aq, ar, br, bs, bt, as, S, bu, at i
	var bv, au, bw, av, bx, by, bz, bA, w, bB, bC, bD, bE, bF, aw, bG i
	var bH, bI, bJ, bK, bL, bM, bN, n, ax, ay, az, bO, bP, bQ, bR, aA i
	var bS, bT, bU, bV, bW, aB, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3 i
	var o i
	var aF, aG, aH, T, aI, b4, aJ, aK, aL, aM, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b4, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = V
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != W {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = W
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
i:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	Z = aY + aZ*20
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a1
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto k
	}
	a7 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(N)))
	ai = a8
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bb = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bb
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bc = *I(p.Add(a, v(u(c))+352))
	bd = *I(p.Add(a, v(u(c))+348))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+356))
	bf = Fn29994(m, 0-ab, be, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b9
	al = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + bo*t
	bp = *I(p.Add(a, u(am)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bp + bq*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(an)))
	if ar == br {
		as = aq
		goto o
	}
	bs = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bs != 0 {
		goto p
	}
	bt = *I(p.Add(a, u(Q)))
	as = bt
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29994(m, 0-aa, bz, f, e, r)
	a = m.M
	if bA != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bC
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	*I(p.Add(a, v(u(c))+160)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cb
	cc = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aP
	bG = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	n = bM + (bI - bJ)
s:
	if n == bN {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bO+-58)&255) {
		goto b
	}
	bP = 49
	*B(p.Add(a, u(az))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(N))) = P
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bu + at
	*I(p.Add(a, u(Q))) = S
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + at
	aq = S
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b0 + aD
	b1 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b2 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bY + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bZ + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn43398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, aP, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, E, F, aY, aZ, Z, G, K i
	var aa, ab, a0, a1, L, ac, k, N, ad, ae, af, a2, a3, s, a4, a5 i
	var O, ag, ah, a6, a7, a8, ai, P, a9, aj, ba, z, bb, ak, bc, bd i
	var be, bf, A, bg, bh, bi, bj, bk, al, bl, bm, am, l, Q, an, ao i
	var ap, bn, bo, t, bp, bq, R, aq, ar, br, bs, bt, as, S, bu, at i
	var bv, au, bw, av, bx, by, bz, bA, w, bB, bC, bD, bE, bF, aw, bG i
	var bH, bI, bJ, bK, bL, bM, bN, n, ax, ay, az, bO, bP, bQ, bR, aA i
	var bS, bT, bU, bV, bW, aB, bX, bY, aC, bZ, b0, aD, b1, b2, aE, b3 i
	var o i
	var aF, aG, aH, T, aI, b4, aJ, aK, aL, aM, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b4, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = V
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != W {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = W
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+12))
	Z = aY + aZ*20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a1
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto k
	}
	a7 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, u(N)))
	ai = a8
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bb = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bb
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bc = *I(p.Add(a, v(u(c))+352))
	bd = *I(p.Add(a, v(u(c))+348))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+356))
	bf = Fn29994(m, 0-ab, be, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b9
	al = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + bo*t
	bp = *I(p.Add(a, u(am)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bp + bq*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(an)))
	if ar == br {
		as = aq
		goto o
	}
	bs = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bs != 0 {
		goto p
	}
	bt = *I(p.Add(a, u(Q)))
	as = bt
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29994(m, 0-aa, bz, f, e, r)
	a = m.M
	if bA != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bC
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bE
	*I(p.Add(a, v(u(c))+160)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cb
	cc = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bF = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aQ
	bG = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	n = bM + (bI - bJ)
s:
	if n == bN {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bO+-58)&255) {
		goto b
	}
	bP = 49
	*B(p.Add(a, u(az))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(N))) = P
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bu + at
	*I(p.Add(a, u(Q))) = S
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + at
	aq = S
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b0 + aD
	b1 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b2 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bY + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bZ + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn43870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dL, K, dM, dN, dO, c, dP, dQ, dR, dS, dT, dU, dV, dW, dX, aN i
	var dY, y, dZ, G, ba, bb, bD, bE, bF, bG, bH, bI, bJ, L, r, aO i
	var bK, d0, ac, bL, bM, ad, d1, ae, bN, bO, af, d2, ag, bP, bQ, bR i
	var ah, d3, bS, z, d, e, d4, aP, bc, d5, bT, bU, bV, bd, be, aQ i
	var N, O, aR, bW, d6, bX, ai, bf, bg, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, s, P, aS, b6, d7, aj, b7, b8, ak, d8, al, b9, ca, am, d9 i
	var an, cb, cc, cd, ao, ea, ce, A, f, g, eb, aT, bh, ec, cf, cg i
	var ch, bi, bj, aU, Q, R, aV, ci, ed, cj, ap, bk, bl, ck, cl, cm i
	var cn, co, cp, cq, cr, ee, ef, aW, eg, aq, eh, ar, bm, bn, cs, ct i
	var cu, cv, cw, cx, T, t, aX, cy, ei, as, cz, cA, at, ej, au, cB i
	var cC, av, ek, aw, cD, cE, cF, ax, el, cG, C, h, k, em, aY, bo i
	var en, cH, cI, cJ, bp, bq, aZ, U, V, a0, cK, eo, cL, ay, cM, cN i
	var cO, ep, eq, er, es, et, eu, ev, ew, cP, ex, ey, a1, ez, D, eA i
	var H, cQ, eB, eC, eD, cR, eE, eF, eG, eH, eI, br, bs, cS, cT, cU i
	var cV, cW, cX, cY, eJ, eK, eL, eM, cZ, eN, eO, eP, eQ, c0, W, w i
	var a2, c1, eR, az, c2, c3, aA, eS, aB, c4, c5, aC, eT, aD, c6, c7 i
	var c8, aE, eU, c9, E, l, n, eV, a3, bt, eW, da, db, dc, bu, bv i
	var a4, X, Y, a5, dd, eX, de, aF, bw, bx, df, dg, dh, di, dj, dk i
	var dl, dm, dn, eY, eZ, e0, e1, e2, e3, e4, x, Z, a6, do, e5, aG i
	var dp, dq, aH, e6, aI, dr, ds, aJ, e7, aK, dt, du, dv, aL, e8, dw i
	var F, o, q, e9, a7, by, fa, dx, dy, dz, bz, bA, a8, aa, ab, a9 i
	var dA, fb, dB, aM, bB, bC, dC, dD, dE, dF, dG, dH, dI, dJ, dK, fc i
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp i
	var fq, fr, fs, ft, fu, fv j
	_, _, _, _, _, _, _, _, _, _, _, _ = dY, eg, ep, ez, eB, eH, eK, eO, eZ, e3, fd, fh
	dL = m.G0
	K = dL - 32
	m.G0 = K
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM+-12)), 0, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(l1+dN)), 92, 4)))
	c = Fn9646(m, K+12, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto t
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if dQ != 0 {
		goto G
	}
	dR = *I(p.Add(a, u(l1)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 20, 4)))
	dT = m.T0[dS].(func(*base.Module, i) i)(m, l1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	if dT != 2 {
		goto H
	}
	dV = *I(p.Add(a, u(l1)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV+-12)), 0, 4)))
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(l1+dW)), 3280, 8)))
	if fq != -1 {
		goto h
	}
H:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	dY = base.B2i32(aN < 0)
	if aN < 0 {
		goto I
	}
	y = c
J:
	dZ = *I(p.Add(a, v(u(c))+4))
	if aN < 0 {
		goto K
	}
	G = aN
L:
	switch G + -6 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	if G < 9 {
		goto a
	}
	bJ = y + G
	L = G
	r = y
O:
	aO = L + -8
	bK = 0
	if r&3 == bK {
		goto u
	}
	if aO == 0 {
		goto u
	}
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if d0 != 88 {
		goto P
	}
	N = r
	O = aO
i:
	aR = N
	bW = O
Q:
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if d6 != 88 {
		goto R
	}
	ai = aR
S:
	if ai == 0 {
		goto v
	}
	bf = ai
	bg = 781865
	bY = 9
T:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if bZ != b0 {
		goto U
	}
	b1 = 1
	b2 = bY + -1
	if b2 != 0 {
		bf = bf + b1
		bg = bg + b1
		bY = b2
		goto T
	}
	b3 = 0
V:
	if b3 == 0 {
		goto W
	}
	b4 = ai + 1
	b5 = bJ - b4
	if 9 <= b5 {
		L = b5
		r = b4
		goto O
	}
v:
	if G < 11 {
		goto a
	}
	s = y
	P = G
X:
	aS = P + -10
	b6 = 0
	if s&3 == b6 {
		goto w
	}
	if aS == 0 {
		goto w
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if d7 != 88 {
		goto Y
	}
	Q = s
	R = aS
j:
	aV = Q
	ci = R
Z:
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if ed != 88 {
		goto aa
	}
	ap = aV
ab:
	if ap == 0 {
		goto a
	}
	bk = ap
	bl = 886418
	ck = 11
ac:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if cl != cm {
		goto ad
	}
	cn = 1
	co = ck + -1
	if co != 0 {
		bk = bk + cn
		bl = bl + cn
		ck = co
		goto ac
	}
	cp = 0
ae:
	if cp == 0 {
		goto af
	}
	cq = ap + 1
	cr = bJ - cq
	if 11 <= cr {
		s = cq
		P = cr
		goto X
	}
a:
	fn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < fn {
		goto ag
	}
	fo = *I(p.Add(a, u(c)))
	fp = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, fo, fp&2147483647)
	a = m.M
ag:
	m.G0 = K + 32
	return
t:
	return
b:
	fj = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = K
	fk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < fk {
		goto ah
	}
	fl = *I(p.Add(a, u(c)))
	fm = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, fl, fm&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(fj)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
	goto t
G:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	eg = base.B2i32(aW < 0)
	if aW < 0 {
		goto ai
	}
	aq = c
aj:
	eh = *I(p.Add(a, v(u(c))+4))
	if aW < 0 {
		goto ak
	}
	ar = aW
al:
	if ar != 5 {
		goto am
	}
	bm = aq
	bn = 860367
	cs = 5
an:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	if ct != cu {
		goto ao
	}
	cv = 1
	cw = cs + -1
	if cw != 0 {
		bm = bm + cv
		bn = bn + cv
		cs = cw
		goto an
	}
	cx = 0
ap:
	if cx != 0 {
		goto k
	}
aq:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(cO)
	if cO != 1 {
		goto ar
	}
	ep = Fn7950(m, l0+52, 271602, 122)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
ar:
	er = 1
	*B(p.Add(a, v(u(l0))+48)) = b(er)
	goto a
h:
	ee = 1
	*B(p.Add(a, v(u(l0))+4)) = b(ee)
	goto a
I:
	y = dX
	goto J
N:
	fr = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if fr == 5423250129287925586 {
		goto h
	}
	goto a
M:
	ba = y
	bb = 781868
	bD = 6
as:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if bE != bF {
		goto at
	}
	bG = 1
	bH = bD + -1
	if bH != 0 {
		ba = ba + bG
		bb = bb + bG
		bD = bH
		goto as
	}
	bI = 0
au:
	if bI == 0 {
		goto h
	}
	goto a
K:
	G = dZ
	goto L
at:
	bI = bE - bF
	goto au
W:
	if ai == y {
		goto h
	}
	goto v
o:
	ai = 0
	goto S
c:
	if z == 0 {
		goto o
	}
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if d4 == 88 {
		be = d
		aQ = e
		goto x
	}
	if u(e) < 4 {
		be = d
		aQ = e
		goto x
	}
	aP = d
	bc = e
av:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bT = d5 ^ 1482184792
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		N = aP
		O = bc
		goto i
	}
	bV = aP + 4
	bd = bc + -4
	if 3 < u(bd) {
		aP = bV
		bc = bd
		goto av
	}
	be = bV
	aQ = bd
x:
	if aQ == 0 {
		goto o
	}
	N = be
	O = aQ
	goto i
u:
	z = base.B2i32(aO != bK)
	d = r
	e = aO
	goto c
P:
	ac = L + -9
	bL = 0
	bM = base.B2i32(ac != bL)
	ad = r + 1
	if ad&3 == bL {
		z = bM
		d = ad
		e = ac
		goto c
	}
	if ac == 0 {
		z = bM
		d = ad
		e = ac
		goto c
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if d1 == 88 {
		N = ad
		O = ac
		goto i
	}
	ae = L + -10
	bN = 0
	bO = base.B2i32(ae != bN)
	af = r + 2
	if af&3 == bN {
		z = bO
		d = af
		e = ae
		goto c
	}
	if ae == 0 {
		z = bO
		d = af
		e = ae
		goto c
	}
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if d2 == 88 {
		N = af
		O = ae
		goto i
	}
	ag = L + -11
	bP = 0
	bQ = base.B2i32(ag != bP)
	bR = 3
	ah = r + bR
	if ah&bR == bP {
		z = bQ
		d = ah
		e = ag
		goto c
	}
	if ag == 0 {
		z = bQ
		d = ah
		e = ag
		goto c
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if d3 == 88 {
		N = ah
		O = ag
		goto i
	}
	bS = L + -12
	z = base.B2i32(bS != 0)
	d = r + 4
	e = bS
	goto c
R:
	bX = bW + -1
	if bX != 0 {
		aR = aR + 1
		bW = bX
		goto Q
	}
	goto o
U:
	b3 = bZ - b0
	goto V
af:
	if ap != y {
		goto a
	}
	goto h
p:
	ap = 0
	goto ab
d:
	if A == 0 {
		goto p
	}
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if eb == 88 {
		bj = f
		aU = g
		goto y
	}
	if u(g) < 4 {
		bj = f
		aU = g
		goto y
	}
	aT = f
	bh = g
aw:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cf = ec ^ 1482184792
	cg = -2139062144
	if (16843008-cf|cf)&cg != cg {
		Q = aT
		R = bh
		goto j
	}
	ch = aT + 4
	bi = bh + -4
	if 3 < u(bi) {
		aT = ch
		bh = bi
		goto aw
	}
	bj = ch
	aU = bi
y:
	if aU == 0 {
		goto p
	}
	Q = bj
	R = aU
	goto j
w:
	A = base.B2i32(aS != b6)
	f = s
	g = aS
	goto d
Y:
	aj = P + -11
	b7 = 0
	b8 = base.B2i32(aj != b7)
	ak = s + 1
	if ak&3 == b7 {
		A = b8
		f = ak
		g = aj
		goto d
	}
	if aj == 0 {
		A = b8
		f = ak
		g = aj
		goto d
	}
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if d8 == 88 {
		Q = ak
		R = aj
		goto j
	}
	al = P + -12
	b9 = 0
	ca = base.B2i32(al != b9)
	am = s + 2
	if am&3 == b9 {
		A = ca
		f = am
		g = al
		goto d
	}
	if al == 0 {
		A = ca
		f = am
		g = al
		goto d
	}
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if d9 == 88 {
		Q = am
		R = al
		goto j
	}
	an = P + -13
	cb = 0
	cc = base.B2i32(an != cb)
	cd = 3
	ao = s + cd
	if ao&cd == cb {
		A = cc
		f = ao
		g = an
		goto d
	}
	if an == 0 {
		A = cc
		f = ao
		g = an
		goto d
	}
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if ea == 88 {
		Q = ao
		R = an
		goto j
	}
	ce = P + -14
	A = base.B2i32(ce != 0)
	f = s + 4
	g = ce
	goto d
aa:
	cj = ci + -1
	if cj != 0 {
		aV = aV + 1
		ci = cj
		goto Z
	}
	goto p
ad:
	cp = cl - cm
	goto ae
ai:
	aq = ef
	goto aj
k:
	es = *I(p.Add(a, u(l1)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 20, 4)))
	eu = m.T0[et].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto b
	}
	if eu != 2 {
		goto ax
	}
	ew = *I(p.Add(a, u(l1)))
	cP = ew + -12
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 4)))
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(l1+ex)), 3280, 8)))
	if ft != -1 {
		goto ay
	}
ax:
	ey = *I(p.Add(a, u(c)))
	a1 = i(*S(p.Add(a, v(u(c))+11)))
	ez = base.B2i32(a1 < 0)
	if a1 < 0 {
		goto az
	}
	D = c
aA:
	eA = *I(p.Add(a, v(u(c))+4))
	if a1 < 0 {
		goto aB
	}
	H = a1
aC:
	switch H + -6 {
	case 0:
		goto aD
	default:
	case 2:
		goto aE
	}
	if H < 9 {
		goto a
	}
	c0 = D + H
	W = H
	w = D
aF:
	a2 = W + -8
	c1 = 0
	if w&3 == c1 {
		goto z
	}
	if a2 == 0 {
		goto z
	}
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if eR != 88 {
		goto aG
	}
	X = w
	Y = a2
l:
	a5 = X
	dd = Y
aH:
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if eX != 88 {
		goto aI
	}
	aF = a5
aJ:
	if aF == 0 {
		goto A
	}
	bw = aF
	bx = 781865
	df = 9
aK:
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if dg != dh {
		goto aL
	}
	di = 1
	dj = df + -1
	if dj != 0 {
		bw = bw + di
		bx = bx + di
		df = dj
		goto aK
	}
	dk = 0
aM:
	if dk == 0 {
		goto aN
	}
	dl = aF + 1
	dm = c0 - dl
	if 9 <= dm {
		W = dm
		w = dl
		goto aF
	}
A:
	if H < 11 {
		goto a
	}
	x = D
	Z = H
aO:
	a6 = Z + -10
	do = 0
	if x&3 == do {
		goto B
	}
	if a6 == 0 {
		goto B
	}
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if e5 != 88 {
		goto aP
	}
	aa = x
	ab = a6
m:
	a9 = aa
	dA = ab
aQ:
	fb = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	if fb != 88 {
		goto aR
	}
	aM = a9
aS:
	if aM == 0 {
		goto a
	}
	bB = aM
	bC = 886418
	dC = 11
aT:
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))))
	if dD != dE {
		goto aU
	}
	dF = 1
	dG = dC + -1
	if dG != 0 {
		bB = bB + dF
		bC = bC + dF
		dC = dG
		goto aT
	}
	dH = 0
aV:
	if dH == 0 {
		goto aW
	}
	dI = aM + 1
	dJ = c0 - dI
	if 11 <= dJ {
		x = dI
		Z = dJ
		goto aO
	}
	goto a
am:
	if ar < 8 {
		goto k
	}
	T = ar
	t = aq
aX:
	aX = T + -7
	cy = 0
	if t&3 == cy {
		goto C
	}
	if aX == 0 {
		goto C
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ei != 88 {
		goto aY
	}
	U = t
	V = aX
n:
	a0 = U
	cK = V
aZ:
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if eo != 88 {
		goto a0
	}
	ay = a0
a1:
	if ay == 0 {
		goto k
	}
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	if fs == 6075990677703901528 {
		goto a2
	}
	cM = ay + 1
	cN = aq + ar - cM
	if 8 <= cN {
		T = cN
		t = cM
		goto aX
	}
	goto k
ak:
	ar = eh
	goto al
ao:
	cx = ct - cu
	goto ap
a2:
	if ay != aq {
		goto k
	}
	goto aq
q:
	ay = 0
	goto a1
e:
	if C == 0 {
		goto q
	}
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if em == 88 {
		bq = h
		aZ = k
		goto D
	}
	if u(k) < 4 {
		bq = h
		aZ = k
		goto D
	}
	aY = h
	bo = k
a3:
	en = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cH = en ^ 1482184792
	cI = -2139062144
	if (16843008-cH|cH)&cI != cI {
		U = aY
		V = bo
		goto n
	}
	cJ = aY + 4
	bp = bo + -4
	if 3 < u(bp) {
		aY = cJ
		bo = bp
		goto a3
	}
	bq = cJ
	aZ = bp
D:
	if aZ == 0 {
		goto q
	}
	U = bq
	V = aZ
	goto n
C:
	C = base.B2i32(aX != cy)
	h = t
	k = aX
	goto e
aY:
	as = T + -8
	cz = 0
	cA = base.B2i32(as != cz)
	at = t + 1
	if at&3 == cz {
		C = cA
		h = at
		k = as
		goto e
	}
	if as == 0 {
		C = cA
		h = at
		k = as
		goto e
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if ej == 88 {
		U = at
		V = as
		goto n
	}
	au = T + -9
	cB = 0
	cC = base.B2i32(au != cB)
	av = t + 2
	if av&3 == cB {
		C = cC
		h = av
		k = au
		goto e
	}
	if au == 0 {
		C = cC
		h = av
		k = au
		goto e
	}
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if ek == 88 {
		U = av
		V = au
		goto n
	}
	aw = T + -10
	cD = 0
	cE = base.B2i32(aw != cD)
	cF = 3
	ax = t + cF
	if ax&cF == cD {
		C = cE
		h = ax
		k = aw
		goto e
	}
	if aw == 0 {
		C = cE
		h = ax
		k = aw
		goto e
	}
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if el == 88 {
		U = ax
		V = aw
		goto n
	}
	cG = T + -11
	C = base.B2i32(cG != 0)
	h = t + 4
	k = cG
	goto e
a0:
	cL = cK + -1
	if cL != 0 {
		a0 = a0 + 1
		cK = cL
		goto aZ
	}
	goto q
aE:
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	if fu != 5423250129287925586 {
		goto a
	}
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	eN = cZ ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(eN)
	if cZ != 0 {
		goto a4
	}
	eO = Fn7950(m, l0+52, 271484, 117)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto b
	}
a4:
	eQ = 0
	*B(p.Add(a, v(u(l0))+48)) = b(eQ)
	goto a
aD:
	br = D
	bs = 781868
	cS = 6
a5:
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	if cT != cU {
		goto a6
	}
	cV = 1
	cW = cS + -1
	if cW != 0 {
		br = br + cV
		bs = bs + cV
		cS = cW
		goto a5
	}
	cX = 0
a7:
	if cX != 0 {
		goto a
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	eJ = cY ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(eJ)
	if cY != 0 {
		goto a8
	}
	eK = Fn7950(m, l0+52, 271368, 115)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
a8:
	eM = 0
	*B(p.Add(a, v(u(l0))+48)) = b(eM)
	goto a
ay:
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(cQ)
	if cQ != 1 {
		goto a9
	}
	eB = Fn7950(m, l0+52, 271725, 111)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	goto a
az:
	D = ey
	goto aA
aB:
	H = eA
	goto aC
a9:
	eD = *I(p.Add(a, u(cP)))
	cR = l1 + eD + 3280
	Fn28293(m, K+24, l0+112, cR, cR)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 1))))
	if eF != 0 {
		goto a
	}
	eG = 1
	*B(p.Add(a, v(u(l0))+49)) = b(eG)
	eH = Fn7950(m, l0+52, 967750, 53)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	goto a
a6:
	cX = cT - cU
	goto a7
aN:
	if aF != D {
		goto A
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(dn)
	eY = 0
	*B(p.Add(a, v(u(l0))+48)) = b(eY)
	if dn != 1 {
		goto ba
	}
	eZ = Fn7950(m, l0+52, 375007, 135)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	goto a
r:
	aF = 0
	goto aJ
f:
	if E == 0 {
		goto r
	}
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if eV == 88 {
		bv = l
		a4 = n
		goto E
	}
	if u(n) < 4 {
		bv = l
		a4 = n
		goto E
	}
	a3 = l
	bt = n
bb:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	da = eW ^ 1482184792
	db = -2139062144
	if (16843008-da|da)&db != db {
		X = a3
		Y = bt
		goto l
	}
	dc = a3 + 4
	bu = bt + -4
	if 3 < u(bu) {
		a3 = dc
		bt = bu
		goto bb
	}
	bv = dc
	a4 = bu
E:
	if a4 == 0 {
		goto r
	}
	X = bv
	Y = a4
	goto l
z:
	E = base.B2i32(a2 != c1)
	l = w
	n = a2
	goto f
aG:
	az = W + -9
	c2 = 0
	c3 = base.B2i32(az != c2)
	aA = w + 1
	if aA&3 == c2 {
		E = c3
		l = aA
		n = az
		goto f
	}
	if az == 0 {
		E = c3
		l = aA
		n = az
		goto f
	}
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if eS == 88 {
		X = aA
		Y = az
		goto l
	}
	aB = W + -10
	c4 = 0
	c5 = base.B2i32(aB != c4)
	aC = w + 2
	if aC&3 == c4 {
		E = c5
		l = aC
		n = aB
		goto f
	}
	if aB == 0 {
		E = c5
		l = aC
		n = aB
		goto f
	}
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if eT == 88 {
		X = aC
		Y = aB
		goto l
	}
	aD = W + -11
	c6 = 0
	c7 = base.B2i32(aD != c6)
	c8 = 3
	aE = w + c8
	if aE&c8 == c6 {
		E = c7
		l = aE
		n = aD
		goto f
	}
	if aD == 0 {
		E = c7
		l = aE
		n = aD
		goto f
	}
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if eU == 88 {
		X = aE
		Y = aD
		goto l
	}
	c9 = W + -12
	E = base.B2i32(c9 != 0)
	l = w + 4
	n = c9
	goto f
aI:
	de = dd + -1
	if de != 0 {
		a5 = a5 + 1
		dd = de
		goto aH
	}
	goto r
aL:
	dk = dg - dh
	goto aM
ba:
	Fn43871(m, l0, c, 3)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	e2 = i(*B(p.Add(a, v(u(l0))+49)))
	if e2 != 1 {
		goto a
	}
	e3 = Fn7950(m, l0+52, 967628, 59)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto b
	}
	goto a
aW:
	if aM != D {
		goto a
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(dK)
	fc = 0
	*B(p.Add(a, v(u(l0))+48)) = b(fc)
	if dK != 1 {
		goto bc
	}
	fd = Fn7950(m, l0+52, 375143, 137)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto b
	}
	goto a
s:
	aM = 0
	goto aS
g:
	if F == 0 {
		goto s
	}
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if e9 == 88 {
		bA = o
		a8 = q
		goto F
	}
	if u(q) < 4 {
		bA = o
		a8 = q
		goto F
	}
	a7 = o
	by = q
bd:
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	dx = fa ^ 1482184792
	dy = -2139062144
	if (16843008-dx|dx)&dy != dy {
		aa = a7
		ab = by
		goto m
	}
	dz = a7 + 4
	bz = by + -4
	if 3 < u(bz) {
		a7 = dz
		by = bz
		goto bd
	}
	bA = dz
	a8 = bz
F:
	if a8 == 0 {
		goto s
	}
	aa = bA
	ab = a8
	goto m
B:
	F = base.B2i32(a6 != do)
	o = x
	q = a6
	goto g
aP:
	aG = Z + -11
	dp = 0
	dq = base.B2i32(aG != dp)
	aH = x + 1
	if aH&3 == dp {
		F = dq
		o = aH
		q = aG
		goto g
	}
	if aG == 0 {
		F = dq
		o = aH
		q = aG
		goto g
	}
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if e6 == 88 {
		aa = aH
		ab = aG
		goto m
	}
	aI = Z + -12
	dr = 0
	ds = base.B2i32(aI != dr)
	aJ = x + 2
	if aJ&3 == dr {
		F = ds
		o = aJ
		q = aI
		goto g
	}
	if aI == 0 {
		F = ds
		o = aJ
		q = aI
		goto g
	}
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if e7 == 88 {
		aa = aJ
		ab = aI
		goto m
	}
	aK = Z + -13
	dt = 0
	du = base.B2i32(aK != dt)
	dv = 3
	aL = x + dv
	if aL&dv == dt {
		F = du
		o = aL
		q = aK
		goto g
	}
	if aK == 0 {
		F = du
		o = aL
		q = aK
		goto g
	}
	e8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if e8 == 88 {
		aa = aL
		ab = aK
		goto m
	}
	dw = Z + -14
	F = base.B2i32(dw != 0)
	o = x + 4
	q = dw
	goto g
aR:
	dB = dA + -1
	if dB != 0 {
		a9 = a9 + 1
		dA = dB
		goto aQ
	}
	goto s
aU:
	dH = dD - dE
	goto aV
bc:
	Fn43871(m, l0, c, 4)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	fg = i(*B(p.Add(a, v(u(l0))+49)))
	if fg != 1 {
		goto a
	}
	fh = Fn7950(m, l0+52, 967688, 61)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn43974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, c, q, at, au, W, w, av, aw, ax, X, ay, Y, Z, az, aA i
	var x, aB, aa, ab, y, ac, aC, aD, aE, ad, aF, aG, ae, aH, z, aI i
	var aJ, aK, aL, A, af, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var e, aX, aY, C, ag, aZ, D, ah, g, ai, E, a0, a1, a2, aj, l i
	var a3, F, G, a4, a5, K, ak, s, al, L, am, N, a6, O, P, a7 i
	var Q, R, a8, a9, ba, bb, bc, T, bd, be, bf, bg, an, ao, ap, bh i
	var bi, bj, bk, bl, bm, bn, U, f, bo, n, bp, bq, d, br, bs, bt i
	var bu, r, bv, bw, bx, by, V, aq, bz, bA, bB, o, t, bC, bD, bE i
	var bF, bG, bH i
	var bI, ar, bJ, bK j
	_, _, _ = a8, bb, bl
	as = m.G0
	c = as - 576
	m.G0 = c
	q = Fn9012(m, 44)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		r = l1
		goto d
	}
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))) = b(au)
	W = 11013432
	*I(p.Add(a, u(q))) = W
	base.MemoryFill(m, q+8, i(0), i(36))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q
	if w == 0 {
		Y = q
		Z = W
		goto j
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	m.T0[aw].(func(*base.Module, i))(m, w)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = X
	Z = ay
j:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	m.T0[az].(func(*base.Module, i, i))(m, c+564, Y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		r = l1
		goto d
	}
	x = 1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 575, 1))))
	if aa < 0 {
		goto k
	}
	ab = aa
l:
	if ab == 0 {
		o = l1
		t = x
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = 0
	*I(p.Add(a, v(u(l0))+12)) = ac
	if y == ac {
		goto m
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	m.T0[aD].(func(*base.Module, i))(m, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
m:
	ad = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 28, 4)))
	ae = m.T0[aG].(func(*base.Module, i) i)(m, ad)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		d = l1
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ae
	if z == 0 {
		A = ae
		goto n
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, z)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+12))
	A = aL
n:
	af = *I(p.Add(a, v(u(l0))+8))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, af)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		d = l1
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i) i)(m, A, c+564, aO)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		d = l1
		goto a
	}
	if aS == 0 {
		goto o
	}
	aU = Fn2553(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		d = l1
		goto a
	}
	Fn2562(m, aU, c+48, 512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		d = l1
		goto a
	}
	e = Fn9626(m, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		d = l1
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = 0
	ag = Fn64572(m, aY, 65536, C, C)
	a = m.M
	if ag == C {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 1
p:
	aZ = *I(p.Add(a, u(e)))
	D = 0
	ah = Fn64572(m, aZ, 2, D, D)
	a = m.M
	if ah == D {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 13323
q:
	g = 0
r:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[80]))), 0, 1))))
	if ai == 47 {
		goto f
	}
	if ai == 92 {
		goto f
	}
	g = g + -1
	goto r
c:
	bC = i(*S(p.Add(a, v(u(c))+575)))
	if -1 < bC {
		goto s
	}
	bD = *I(p.Add(a, v(u(c))+564))
	bE = *I(p.Add(a, v(u(c))+572))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	m.T0[bG].(func(*base.Module, i))(m, o)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
t:
	m.G0 = c + 576
	return t
g:
	V = *I(p.Add(a, v(u(l0))+12))
	aq = 0
	*I(p.Add(a, v(u(l0))+12)) = aq
	if V == aq {
		o = l1
		t = x
		goto c
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	m.T0[bA].(func(*base.Module, i))(m, V)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	o = l1
	t = x
	goto c
d:
	bv = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if r == 0 {
		goto u
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 4)))
	m.T0[bx].(func(*base.Module, i))(m, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
u:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
b:
	return 0
k:
	ab = aB
	goto l
a:
	br = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 575, 1))))
	if -1 < bs {
		goto v
	}
	bt = *I(p.Add(a, v(u(c))+564))
	bu = *I(p.Add(a, v(u(c))+572))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	r = d
	goto d
w:
	bl = Fn9629(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		d = l1
		goto a
	}
	bn = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bn+384)), 0, 4)))
	if U == 0 {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8964, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if bo == 3 {
		goto x
	}
y:
	*I(p.Add(a, u(c))) = c + 48
	Fn52178(m, 3801, 0, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		d = l1
		goto a
	}
	goto g
o:
	T = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l1
	if T == 0 {
		an = l1
		goto z
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	m.T0[be].(func(*base.Module, i))(m, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *I(p.Add(a, v(u(l0))+4))
	an = bg
z:
	ao = 0
	ap = *I(p.Add(a, v(u(l0))+8))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i) i)(m, ap, an)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		d = ao
		goto a
	}
	o = ao
	t = bj
	goto c
f:
	E = 0
	if g != -8 {
		l = E
		goto e
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[81]))), 0, 1))))
	if a0 != 112 {
		l = E
		goto e
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[82]))), 0, 1))))
	if a1 != 108 {
		l = E
		goto e
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[83]))), 0, 1))))
	if a2 == 95 {
		goto A
	}
	aj = 0
B:
	l = aj
e:
	if l == 0 {
		goto h
	}
	a3 = *I(p.Add(a, u(e)))
	F = 0
	G = Fn64572(m, a3, 512, F, F)
	a = m.M
	if G == F {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = l
	a4 = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = a4
h:
	a5 = *I(p.Add(a, u(e)))
	K = 0
	ak = Fn64572(m, a5, 128, K, K)
	a = m.M
	if ak == K {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 289
C:
	s = 34
D:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[84]))), 0, 1))))
	if al == 47 {
		goto i
	}
	if al == 92 {
		goto i
	}
	L = -1
	am = s + L
	if am != L {
		s = am
		goto D
	}
	N = L
E:
	a6 = *I(p.Add(a, u(e)))
	O = 0
	P = Fn64572(m, a6, 64, O, O)
	a = m.M
	if P == O {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 33 - N
	*I(p.Add(a, u(P))) = N + 511564
F:
	a7 = *I(p.Add(a, u(e)))
	Q = 0
	R = Fn64572(m, a7, 256, Q, Q)
	a = m.M
	if R == Q {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 4
	*I(p.Add(a, u(R))) = 293941
G:
	*I(p.Add(a, v(u(c))+16)) = c + 48
	a8 = Fn9627(m, e, 13323, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto H
	}
	goto w
A:
	aj = 305676
	goto B
H:
	ba = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn9629(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		d = l1
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	d = l1
	goto a
i:
	N = s
	goto E
I:
	bp = 0
	*B(p.Add(a, v(u(U))+v(k[85]))) = b(bp)
	goto y
x:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = n
	*I(p.Add(a, v(u(f))+588)) = n
	*B(p.Add(a, v(u(f))+76)) = b(n)
	*H(p.Add(a, v(u(f))+68)) = h(n)
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = ar
	*I(p.Add(a, v(u(f))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = n
	goto I
}
func Fn45801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var aV u
	a := m.M
	var aW, d, aX, aY, c, aZ, an, f, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, ao, be, ap, bf, bg, bh, C, bi, bj, bk i
	var bl, s, bm, aq, bn, bo, bp, D, bq, ar, br, bs, bt, bu, as, bv i
	var bw, E, bx, by, bz, F, bA, at, G, bB, K, au, bC, bD, bE, bF i
	var bG, bH, L, N, t, av, O, bI, aw, bJ, ax, ay, az, bK, e, bL i
	var bM, bN, w, aA, bO, bP, P, x, aB, Q, bQ, aC, bR, aD, aE, bS i
	var bT, bU, bV, bW, bX, aF, bY, y, q, bZ, aG, R, aH, T, b0, b1 i
	var V, b2, b3, W, z, aI, X, b4, aJ, b5, aK, aL, b6, b7, g, b8 i
	var b9, Y, aM, ca, Z, aN, n, aO, aa, cb, cc, cd, aP, o, ce, ab i
	var ac, cf, cg, ad, aQ, A, aR, ae, aS, af, ch, ag, ah, ci, ai, aj i
	var cj, ck, cl, cm, cn, ak, l, co, al, cp, cq, cr, aT, cs, r i
	var ct, cu, am, cv, aU j
	_, _, _, _, _, _, _, _, _, _, _, _ = bf, bo, bs, bt, bS, bW, bX, b1, b6, cj, cm, cq
	aW = m.G0
	d = aW - 48
	m.G0 = d
	if l0 != 0 {
		c = l0
		goto o
	}
	aX = m.G1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+384)), 0, 4)))
	c = aY
o:
	aZ = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5172, 2))) = h(aZ)
	an = *I(p.Add(a, v(u(c))+v(k[68])))
	f = Fn9646(m, d+28, 9359917)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 825, 1))))
	if a1&128 != 0 {
		goto p
	}
	Fn15659(m, d+46, an, 859448, 23)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto q
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bb {
		goto r
	}
	bc = *I(p.Add(a, u(f)))
	bd = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
r:
	ao = 1
	if ba&ao != 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+16)) = 859439
	Fn52178(m, 1227, 0, d+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = ao
b:
	m.G0 = d + 48
	return r
a:
	return 0
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9708, 4)))
	bf = Fn9563(m, ap+4, 0)
	a = m.M
	bg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(bg)
	bh = 0
	cu = *J(p.Add(a, base.MemoryEA(m, 0, 14769936, 8)))
	*J(p.Add(a, v(u(c))+v(k[86]))) = cu
	C = *I(p.Add(a, v(u(c))+v(k[87])))
	if C == bh {
		goto s
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 108, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, C)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3300), 4))), u(bk))
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6096, 4))) = 0
	s = l1 + 1168
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if bm&15 != 0 {
		goto t
	}
	aq = 0
	bn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(aq), base.Ui32(i(10))))
	if bn == aq {
		goto u
	}
t:
	bo = Fn9547(m, s, 0)
	a = m.M
u:
	bp = *I(p.Add(a, v(u(l1))+v(k[88])))
	D = bp + 1168
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if bq&15 != 0 {
		goto v
	}
	ar = 0
	br = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(ar), base.Ui32(i(10))))
	if br == ar {
		goto w
	}
v:
	bs = Fn9547(m, D, 0)
	a = m.M
w:
	bt = 1500
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1500), 4)))))
	as = base.B2i32(bu != 0)
	bv = *I(p.Add(a, v(u(l1))+v(k[88])))
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bv, i(1500), 4)))))
	if bw != 0 {
		goto x
	}
	E = as
y:
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 17703612, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 100, 4)))
	if u(by+-4) < 4294967293 {
		F = E
		goto z
	}
	bz = i(*B(p.Add(a, v(u(l1))+v(k[89]))))
	F = E | bz<<3&8
z:
	bA = *I(p.Add(a, v(u(c))+1024))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 1008, 4)))
	if at == 0 {
		K = F
		goto e
	}
	G = at & F
	if G&1 == 0 {
		K = G
		goto e
	}
	bB = i(*B(p.Add(a, v(u(l1))+v(k[89]))))
	au = G | bB<<3&8
A:
	bC = 0
	bD = *I(p.Add(a, k[90]))
	bE = Fn45796(m, l1, au, bD, bC)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = bE
B:
	bL = *I(p.Add(a, v(u(l1))+v(k[88])))
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bL, i(5252), 4)))))
	if bM == 0 {
		goto f
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if bN != 1 {
		goto f
	}
	w = 3022
	aA = 0
	bO = *I(p.Add(a, v(u(c))+1756))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 52, 4)))
	P = aA
	x = -40
C:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[91]))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[92]))), 0, 4)))
	if w < Q {
		goto g
	}
	if aB+Q <= w {
		goto g
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	aC = 2
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+(w-Q)<<(uint(aC)%32)+P<<(uint(aC)%32))), 0, 4)))
	aE = bR
D:
	bS = Fn24115(m, c, w, aA, 1, aE, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	*B(p.Add(a, u(l3))) = b(bU)
f:
	bV = *I(p.Add(a, v(u(l1))+v(k[88])))
	bW = Fn9550(m, bV+1168)
	a = m.M
	bX = Fn9550(m, s)
	a = m.M
	aF = *I(p.Add(a, v(u(l1))+v(k[93])))
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))) = b(bY)
	y = aF + 4
E:
	aV++
	if aV&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aG = 0
	R = q & 2147483647
	if R == 1 {
		goto F
	}
	aH = q + -1
G:
	if R == 2147483647 {
		goto H
	}
	T = aH
I:
	b0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(q), base.Ui32(T)))
	if q != b0 {
		goto E
	}
	if T != 0 {
		goto h
	}
	if bZ != 0 {
		goto J
	}
	if -1 < q {
		goto h
	}
J:
	b1 = Fn9368(m, y, R)
	a = m.M
h:
	if u(e+-1875) < 2 {
		goto K
	}
	if e == 0 {
		goto L
	}
	if e != 4011 {
		goto i
	}
K:
	V = 0
	b2 = *I(p.Add(a, v(u(c))+1756))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 52, 4)))
	W = V
	z = -40
M:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[91]))), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[92]))), 0, 4)))
	if e < X {
		goto j
	}
	if aI+X <= e {
		goto j
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	aJ = 2
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+(e-X)<<(uint(aJ)%32)+W<<(uint(aJ)%32))), 0, 4)))
	aL = b5
N:
	b6 = Fn24115(m, c, e, V, V, aL, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	g = Fn9626(m, d+28)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = 0
	aM = Fn64572(m, b9, 65536, Y, Y)
	a = m.M
	if aM == Y {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 2
O:
	if e == 1875 {
		goto P
	}
	am = 13097
Q:
	ca = *I(p.Add(a, u(g)))
	Z = 0
	aN = Fn64572(m, ca, 2, Z, Z)
	a = m.M
	if aN == Z {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = am
R:
	n = 35
S:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[94]))), 0, 1))))
	if aO == 47 {
		goto k
	}
	if aO == 92 {
		goto k
	}
	n = n + -1
	goto S
p:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a7 {
		goto c
	}
	a8 = *I(p.Add(a, u(f)))
	a9 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
	goto c
q:
	a3 = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a4 {
		goto T
	}
	a5 = *I(p.Add(a, u(f)))
	a6 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
x:
	E = as | 2
	goto y
U:
	bG = *I(p.Add(a, v(u(c))+1756))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 52, 4)))
	L = 3084
	N = 0
	t = -40
V:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[91]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[92]))), 0, 4)))
	if L < O {
		goto l
	}
	if av+O <= L {
		goto l
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	aw = 2
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+(L-O)<<(uint(aw)%32)+N<<(uint(aw)%32))), 0, 4)))
	ay = bJ
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l1 + 1516
	az = 0
	Fn25222(m, c, az, 3084, ay, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = az
	goto B
e:
	if K == 0 {
		goto U
	}
	au = K
	goto A
X:
	ay = 433701
	goto W
l:
	ax = t + 4
	if ax != 0 {
		N = av + N
		t = ax
		goto V
	}
	goto X
Y:
	aE = 433701
	goto D
g:
	aD = x + 4
	if aD != 0 {
		P = aB + P
		x = aD
		goto C
	}
	goto Y
F:
	aH = aG
	goto G
H:
	T = aG
	goto I
i:
	aT = 0
	Fn52178(m, e, aT, aT)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	r = 1
	goto b
Z:
	cq = Fn9629(m, g)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto i
L:
	ak = 0
	if l2 == ak {
		r = ak
		goto b
	}
	*J(p.Add(a, v(u(c))+v(k[95]))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8964, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if u(co+-3) < 2 {
		r = ak
		goto b
	}
	aU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 608, 8))) = aU
	al = 0
	*I(p.Add(a, v(u(l))+588)) = al
	*B(p.Add(a, v(u(l))+76)) = b(al)
	*I(p.Add(a, v(u(l))+72)) = 1
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 628, 4)))
	*I(p.Add(a, v(u(l))+624)) = cp
	*J(p.Add(a, base.MemoryEA(m, v(u(l+616)), 0, 8))) = aU
	r = al
	goto b
aa:
	aL = 433701
	goto N
j:
	aK = z + 4
	if aK != 0 {
		W = aI + W
		z = aK
		goto M
	}
	goto aa
P:
	am = 13096
	goto Q
k:
	aa = 0
	if (n+-3)&-5 != 17 {
		o = aa
		goto d
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[96]))), 0, 1))))
	if cb != 112 {
		o = aa
		goto d
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[97]))), 0, 1))))
	if cc != 108 {
		o = aa
		goto d
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[98]))), 0, 1))))
	if cd == 95 {
		goto ab
	}
	aP = 0
ac:
	o = aP
d:
	if o == 0 {
		goto m
	}
	ce = *I(p.Add(a, u(g)))
	ab = 0
	ac = Fn64572(m, ce, 512, ab, ab)
	a = m.M
	if ac == ab {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = o
	cf = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = cf
m:
	cg = *I(p.Add(a, u(g)))
	ad = 0
	aQ = Fn64572(m, cg, 128, ad, ad)
	a = m.M
	if aQ == ad {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 9226
ad:
	A = 31
ae:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[98]))), 0, 1))))
	if aR == 47 {
		goto n
	}
	if aR == 92 {
		goto n
	}
	ae = -1
	aS = A + ae
	if aS != ae {
		A = aS
		goto ae
	}
	af = ae
af:
	ch = *I(p.Add(a, u(g)))
	ag = 0
	ah = Fn64572(m, ch, 64, ag, ag)
	a = m.M
	if ah == ag {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = 30 - af
	*I(p.Add(a, u(ah))) = af + 519067
ag:
	ci = *I(p.Add(a, u(g)))
	ai = 0
	aj = Fn64572(m, ci, 256, ai, ai)
	a = m.M
	if aj == ai {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 10
	*I(p.Add(a, u(aj))) = 369148
ah:
	cj = Fn9627(m, g, am, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto ai
	}
	goto Z
ab:
	aP = 305676
	goto ac
ai:
	cl = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cm = Fn9629(m, g)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
n:
	af = A
	goto af
}
func Fn52039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bL, aA, y, bM, aB, aC, aD, aE, aF, k, z, bN, A, bO, aG, aH i
	var aI, aJ, aK, l, C, bP, bQ, bR, R, D, E, c, aL, aM, aN, aO i
	var aP, aQ, aR, aS, F, S, T, V, G, H, d, aT, aU, aV, aW, aX i
	var aY, aZ, a0, K, L, W, a1, X, Y, a2, Z, f, N, r, bS, e i
	var aa, g, a3, a4, a5, O, a6, a7, a8, a9, ba, ab, P, ac, ad, bb i
	var bc, bd, be, bf, ae, bg, bh, bi, bj, s, bk, bl, bm, bn, af, ag i
	var ah, ai, bo, aj, ak, bp, al, am, bT, bU, bq, br, an, bs, ao, bt i
	var bV, bW, bu, bv, t, bw, bX, w, bY, bx, ap, by, n, bZ, bz, aq i
	var b0, bA, bB, b1, b2, b3, b4, ar, as, at, bC, bD, au, b5, av, aw i
	var bE, ax, ay, b6, bF, bG, az, b7, Q i
	var b8, b9, ca, bH, bI, x, o, bJ, cb, q, h, bK j
	_, _, _, _ = bU, bV, bW, bY
	bL = m.G0
	aA = bL - 16
	m.G0 = aA
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bM = *I(p.Add(a, u(l0)))
	aB = 8
	aC = 9
	aD = base.I32_div_s(bM+aB, aC)
	aE = 2
	aF = *I(p.Add(a, v(u(l0))+4))
	k = base.I32_div_s(aF+aB, aC)
	z = y
l:
	if u(y+aD<<(uint(aE)%32)+k<<(uint(aE)%32)) <= u(z) {
		goto g
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bN == 0 {
		z = z + 4
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bO = *I(p.Add(a, u(l1)))
	aG = 8
	aH = 9
	aI = base.I32_div_s(bO+aG, aH)
	aJ = 2
	aK = *I(p.Add(a, v(u(l1))+4))
	l = base.I32_div_s(aK+aG, aH)
	C = A
m:
	if u(A+aI<<(uint(aJ)%32)+l<<(uint(aJ)%32)) <= u(C) {
		goto g
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bP == 0 {
		C = C + 4
		goto m
	}
	bQ = i(*B(p.Add(a, v(u(l1))+12)))
	bR = i(*B(p.Add(a, v(u(l0))+12)))
	R = aD * 9
	if 1 <= R {
		goto n
	}
	S = R
	T = y
h:
	V = aI * 9
	if 1 <= V {
		goto o
	}
	L = V
	W = A
i:
	a1 = 8
	X = 9
	Y = base.I32_div_s(L+a1, X)
	a2 = S + a1
	Z = base.I32_div_s(a2, X)
	f = base.I32_div_s(L+a2, X)
	N = l + k
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	bS = base.B2i32(f+N <= r)
	if bS == 0 {
		goto p
	}
	e = f
	aa = 0
	g = N
j:
	*I(p.Add(a, u(l2))) = e * 9
	a3 = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(base.B2i32(bR&a3 != bQ&a3))
	a4 = aK + aF
	a5 = 31
	if a4 < a5 {
		goto q
	}
	O = a5
r:
	*I(p.Add(a, v(u(l2))+4)) = O
	if f+N <= r {
		ac = k
		ad = l
		goto a
	}
	a6 = g * 9
	if a6 < O {
		goto s
	}
	a7 = O
t:
	*I(p.Add(a, v(u(l2))+4)) = a7
	if f <= e {
		goto u
	}
	a8 = f - e
	a9 = i(u(a8) >> 1)
	ba = 0
	bb = Y - a8 + a9
	bc = ba
	bd = Z - a9
	be = ba
v:
	bf = T + Z<<2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bg = (g + e) << 2
	if bg == 0 {
		goto w
	}
	base.MemoryFill(m, ae, i(0), bg)
w:
	bh = 2
	bi = bf + bc<<(uint(bh)%32) + -4
	bj = bf - bd<<(uint(bh)%32)
	if u(bi) < u(bj) {
		goto x
	}
	s = 2
	bk = W + Y<<(uint(s)%32)
	bl = bk - bb<<(uint(s)%32)
	bm = e << (uint(s) % 32)
	bn = g << (uint(s) % 32)
	af = bk + be<<(uint(s)%32) + -4
	ag = bi
	ah = bn + bm + ae + -12
	ai = ae + bm + bn
y:
	if u(af) < u(bl) {
		goto b
	}
	bo = 0
	aj = ah
	ak = bo
	bp = bo
z:
	al = ak + -4
	am = al + ai
	b8 = j(*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))))
	b9 = j(*I(p.Add(a, base.MemoryEA(m, v(u(af+ak)), 0, 4))))
	ca = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	bH = b9 * ca
	bI = base.I64_div_s(bH, j(1000000000))
	x = b8 + base.I64_extend_i32_s(bp) + base.I64_extend32_s(bI*3294967296+bH)
	bT = base.B2i32(999999999 < x)
	if 999999999 < x {
		goto A
	}
	o = x
B:
	bU = base.B2i32(999999999 < o)
	if 999999999 < o {
		goto C
	}
	bJ = o
D:
	*U(p.Add(a, u(am))) = u(bJ)
	if 999999999 < x {
		goto E
	}
	bq = 1
F:
	if 999999999 < o {
		goto G
	}
	br = bT
H:
	an = br + base.I32_wrap_i64(bI)
	if u(bl) <= u(af+al) {
		aj = aj + -4
		ak = al
		bp = an
		goto z
	}
	if an == 0 {
		goto b
	}
	bs = 2
	ao = am + -4
	bt = *I(p.Add(a, v(u(l2))+16))
	if u(ao) < u(bt) {
		Q = bs
		goto c
	}
	cb = j(*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))))
	q = cb + base.I64_extend_i32_s(an)
	bV = base.B2i32(999999999 < q)
	if 999999999 < q {
		goto I
	}
	h = q
J:
	bW = base.B2i32(999999999 < h)
	if 999999999 < h {
		goto K
	}
	bK = h
L:
	*U(p.Add(a, u(ao))) = u(bK)
	if 999999999 < q {
		goto M
	}
	if h < 1000000000 {
		goto b
	}
M:
	if 999999999 < h {
		goto N
	}
	bu = 1
O:
	if 999999999 < q {
		goto P
	}
	bv = 1
Q:
	t = aj
	bw = bv
R:
	if u(t) < u(bt) {
		Q = bs
		goto c
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = bX + bw
	bY = base.B2i32(999999999 < w)
	if 999999999 < w {
		goto S
	}
	bx = w
T:
	*I(p.Add(a, u(t))) = bx
	if 999999999 < w {
		t = t + -4
		bw = 1
		goto R
	}
b:
	ap = -4
	by = ag + ap
	if u(bj) <= u(by) {
		ag = by
		ah = ah + ap
		ai = ai + ap
		goto y
	}
x:
	n = *I(p.Add(a, v(u(l2))+16))
	bZ = i(*B(p.Add(a, v(u(l2))+12)))
	if bZ != 1 {
		goto k
	}
	bz = 2
	aq = 0
U:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(n+aq)), 0, 4)))
	if b0 != 0 {
		goto k
	}
	bA = aq + 4
	if e<<(uint(bz)%32)+g<<(uint(bz)%32) != bA {
		aq = bA
		goto U
	}
	bB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bB
	*B(p.Add(a, v(u(l2))+12)) = b(bB)
	*J(p.Add(a, u(l2))) = 1
k:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b1 != 0 {
		goto d
	}
	b2 = *I(p.Add(a, v(u(l2))+4))
	b3 = base.I32_div_s(b2+8, i(9))
	b4 = *I(p.Add(a, u(l2)))
	ar = b4
	as = b3 + e
	at = n
V:
	if ar < 10 {
		av = as
		aw = at
		goto W
	}
	bC = ar + -9
	*I(p.Add(a, u(l2))) = bC
	bD = as + -1
	au = at + 4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if b5 == 0 {
		ar = bC
		as = bD
		at = au
		goto V
	}
	av = bD
	aw = au
W:
	if u(aw) <= u(n) {
		goto d
	}
	if av == 0 {
		goto d
	}
	bE = av
	ax = aw
	ay = n
X:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = b6
	bF = 4
	bG = bE + -1
	if bG != 0 {
		bE = bG
		ax = ax + bF
		ay = ay + bF
		goto X
	}
d:
	Q = aa
c:
	m.G0 = aA + 16
	return Q
g:
	az = 0
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4))) = az
	*B(p.Add(a, v(u(l2))+12)) = b(az)
	*J(p.Add(a, u(l2))) = 1
	Q = az
	goto c
n:
	D = y
	E = R
Y:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c != 0 {
		goto Z
	}
	aL = D + 4
	aM = E + -9
	if 9 < E {
		D = aL
		E = aM
		goto Y
	}
	S = aM
	T = aL
	goto h
Z:
	if 99999 < u(c) {
		goto aa
	}
	if 999 < u(c) {
		goto ab
	}
	if u(c) < 10 {
		goto ac
	}
	aN = 2
ad:
	if u(c) < 100 {
		goto ae
	}
	aO = 3
af:
	F = aO
e:
	S = F + E + -9
	T = D
	goto h
aa:
	if 99999999 < u(c) {
		goto ag
	}
	if u(c) < 1000000 {
		goto ah
	}
	aQ = 7
ai:
	if u(c) < 10000000 {
		goto aj
	}
	aR = 8
ak:
	F = aR
	goto e
ab:
	if u(c) < 10000 {
		goto al
	}
	aP = 5
am:
	F = aP
	goto e
ac:
	aN = 1
	goto ad
ae:
	aO = aN
	goto af
al:
	aP = 4
	goto am
ag:
	if u(c) < 1000000000 {
		goto an
	}
	aS = 10
ao:
	F = aS
	goto e
ah:
	aQ = 6
	goto ai
aj:
	aR = aQ
	goto ak
an:
	aS = 9
	goto ao
o:
	G = V
	H = A
ap:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if d != 0 {
		goto aq
	}
	aT = H + 4
	aU = G + -9
	if 9 < G {
		G = aU
		H = aT
		goto ap
	}
	L = aU
	W = aT
	goto i
aq:
	if 99999 < u(d) {
		goto ar
	}
	if 999 < u(d) {
		goto as
	}
	if u(d) < 10 {
		goto at
	}
	aV = 2
au:
	if u(d) < 100 {
		goto av
	}
	aW = 3
aw:
	K = aW
f:
	L = K + G + -9
	W = H
	goto i
ar:
	if 99999999 < u(d) {
		goto ax
	}
	if u(d) < 1000000 {
		goto ay
	}
	aY = 7
az:
	if u(d) < 10000000 {
		goto aA
	}
	aZ = 8
aB:
	K = aZ
	goto f
as:
	if u(d) < 10000 {
		goto aC
	}
	aX = 5
aD:
	K = aX
	goto f
at:
	aV = 1
	goto au
av:
	aW = aV
	goto aw
aC:
	aX = 4
	goto aD
ax:
	if u(d) < 1000000000 {
		goto aE
	}
	a0 = 10
aF:
	K = a0
	goto f
ay:
	aY = 6
	goto az
aA:
	aZ = aY
	goto aB
aE:
	a0 = 9
	goto aF
p:
	if !(f <= r) {
		e = r
		aa = 2
		g = 0
		goto j
	}
	e = f
	aa = 1
	g = r - f
	goto j
q:
	O = a4
	goto r
a:
	bb = Y
	bc = ac
	bd = Z
	be = ad
	goto v
s:
	a7 = a6
	goto t
u:
	ab = N - g
	P = ab >> 1
	if !(l < k) {
		ac = k - P
		ad = l - ab + P
		goto a
	}
	ac = k - ab + P
	ad = l - P
	goto a
A:
	o = x + -1000000000
	goto B
C:
	bJ = o + 3294967296
	goto D
E:
	bq = 2
	goto F
G:
	br = bq
	goto H
I:
	h = q + -1000000000
	goto J
K:
	bK = h + 3294967296
	goto L
N:
	bu = 2
	goto O
P:
	bv = bu
	goto Q
S:
	bx = w + -1000000000
	goto T
}
func Fn53353(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, b, ai, g, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var c, h, av, aw, e, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var l, aI, E, aJ, aK, n, aL, F, aM, o, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, G, H, K, L, N, a0, O, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, P, ba, Q, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, d, bl, bm, q, R, bn, r, T, bo, s, t, bp i
	var w, U, f, V, x, W, y, bq, z, A, br, C, D, bs, bt, X i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, Y, Z, aa, ab, ac, bE i
	var bF, bG, bH, bI, bJ, ad, bK, ae, bL, bM, bN, bO, bP, af, ag i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ j
	_, _, _, _, _, _, _ = ao, a3, a8, bu, bx, bF, bN
	ah = m.G0
	b = ah - 96
	m.G0 = b
	Fn53359(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = Fn53594(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn53595(m, b+84, l0, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if al != 0 {
		goto i
	}
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ag = 1
j:
	m.G0 = b + 96
	return ag
a:
	return 0
i:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	m.T0[ar].(func(*base.Module, i, i))(m, b+72, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = *I(p.Add(a, v(u(b))+76))
	au = *I(p.Add(a, v(u(b))+72))
	c = au
	h = 1
k:
	if c == at {
		goto l
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if aw < 0 {
		goto m
	}
	e = c
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aB = *I(p.Add(a, v(u(b))+84))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i, i, i) i)(m, e, ax, ay, az, aA)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		ad = h
		goto o
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, b+28, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	l = Fn7953(m, b+28, 1496823, 41)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	E = l + 8
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = aJ
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = bQ
	*J(p.Add(a, u(l))) = 0
	*I(p.Add(a, u(E))) = 0
	aK = Fn9478(m, e)
	a = m.M
	n = Fn7953(m, b+40, e, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	F = n + 8
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = aM
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = bR
	*J(p.Add(a, u(n))) = 0
	*I(p.Add(a, u(F))) = 0
	o = Fn7953(m, b+8, 1498852, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto p
	}
	Q = o + 8
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = bb
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, v(u(b))+56)) = bV
	*J(p.Add(a, u(o))) = 0
	*I(p.Add(a, u(Q))) = 0
	bc = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bc {
		goto q
	}
	bd = *I(p.Add(a, v(u(b))+8))
	be = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bd, be&2147483647)
	a = m.M
q:
	bf = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bf {
		goto r
	}
	bg = *I(p.Add(a, v(u(b))+40))
	bh = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
r:
	bi = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < bi {
		goto s
	}
	bj = *I(p.Add(a, v(u(b))+28))
	bk = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
s:
	d = Fn9626(m, b+8)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = 0
	R = Fn64572(m, bm, 65536, q, q)
	a = m.M
	if R == q {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 1
t:
	bn = *I(p.Add(a, u(d)))
	r = 0
	T = Fn64572(m, bn, 2, r, r)
	a = m.M
	if T == r {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 11066
u:
	bo = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, bo, 512, s, s)
	a = m.M
	if t == s {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 6
	*I(p.Add(a, u(t))) = 1007706
v:
	bp = *I(p.Add(a, u(d)))
	w = 0
	U = Fn64572(m, bp, 128, w, w)
	a = m.M
	if U == w {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 122
w:
	f = 62
x:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[99]))), 0, 1))))
	if V == 47 {
		goto g
	}
	if V == 92 {
		goto g
	}
	x = -1
	W = f + x
	if W != x {
		f = W
		goto x
	}
	y = x
y:
	bq = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, bq, 64, z, z)
	a = m.M
	if A == z {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 61 - y
	*I(p.Add(a, u(A))) = y + 338383
z:
	br = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, br, 256, C, C)
	a = m.M
	if D == C {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 19
	*I(p.Add(a, u(D))) = 147500
A:
	bs = *I(p.Add(a, v(u(b))+56))
	bt = i(*S(p.Add(a, v(u(b))+67)))
	if bt < 0 {
		goto B
	}
	X = b + 56
C:
	*I(p.Add(a, u(b))) = X
	bu = Fn9627(m, d, 11066, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto D
	}
	bF = Fn9629(m, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bH = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < bH {
		goto E
	}
	bI = *I(p.Add(a, v(u(b))+56))
	bJ = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
E:
	ad = 0
o:
	c = c + 28
	h = ad
	goto k
h:
	ag = af
	goto j
c:
	bK = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if ae == 0 {
		goto F
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto G
	}
F:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
b:
	bD = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = b + 72
	Y = b + 92
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aa == 0 {
		goto H
	}
	Fn53610(m, Z, aa)
	a = m.M
	ab = *I(p.Add(a, u(Y)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	Fn9018(m, ac, bE-ac)
	a = m.M
H:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto c
l:
	*I(p.Add(a, v(u(b))+8)) = b + 72
	G = b + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if K == 0 {
		goto I
	}
	Fn53610(m, H, K)
	a = m.M
	L = *I(p.Add(a, u(G)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Fn9018(m, N, a0-N)
	a = m.M
I:
	O = *I(p.Add(a, v(u(b))+84))
	if O == 0 {
		goto J
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, O)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto K
	}
J:
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto L
	}
	P = 1
	if h&P != 0 {
		af = P
		goto h
	}
	Fn53359(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = 0
	goto h
m:
	e = av
	goto n
e:
	aW = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < aX {
		goto M
	}
	aY = *I(p.Add(a, v(u(b))+28))
	aZ = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto b
f:
	aS = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aT {
		goto N
	}
	aU = *I(p.Add(a, v(u(b))+40))
	aV = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto e
p:
	aO = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aP {
		goto O
	}
	aQ = *I(p.Add(a, v(u(b))+8))
	aR = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto f
K:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto a
d:
	bz = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 67, 1))))
	if -1 < bA {
		goto P
	}
	bB = *I(p.Add(a, v(u(b))+56))
	bC = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
g:
	y = f
	goto y
B:
	X = bs
	goto C
D:
	bw = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = Fn9629(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto d
G:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var be, b, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, N, e, o, bp i
	var bq, ac, O, ad, f, ae, af, ag, ah, br, d, P, q, bs, g, ai i
	var r, aj, ak, al, am, h, s, an, ao, ap, aq, t, bt, j, Q, w i
	var ar, as, at, au, av, aw, l, x, ax, ay, az, aA, y, bu, n, R i
	var T, U, aB, aC, aD, bv, aE, bw, aF, aG, aH, bx, by, z, aI, aJ i
	var aK, A, aL, aM, aN, C, aO, aP, aQ, D, aR, aS, aT, bz, bA, bB i
	var bC, E, aU, aV, aW, F, aX, aY, aZ, bD, bE, bF, bG, G, a0, a1 i
	var a2, J, a3, a4, a5, bH, bI, bJ, bK, V, W, X, Y, K, L, bL i
	var a6, a7, Z, bM, bN, a8, a9, aa, ba, ab, bO, bP, bQ, bb, bc, bd i
	var c i
	_, _, _, _ = bA, bE, bI, bL
	be = m.G0
	b = be - 96
	m.G0 = b
	if u(l2) < 2 {
		goto h
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 41, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	bi = i(*B(p.Add(a, v(u(l1))+46)))
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	bk = i(*B(p.Add(a, v(u(l1))+42)))
	V = bh
	W = bf<<8 | bg
	X = bi
	Y = bj
	K = bk
i:
	L = 0
	bL = base.B2i32(base.I32_extend8_s(K) < L)
	if base.I32_extend8_s(K) < L {
		goto j
	}
	a6 = -137
k:
	a7 = Y + a6
	if base.I32_extend8_s(K) < L {
		goto l
	}
	Z = -125
m:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	bN = i(*B(p.Add(a, v(u(l1))+54)))
	a8 = i(u(bM<<1|bN<<9+7) >> 2)
	a9 = a7 - (Z + W - (X<<8 | V) + a8)
	if u(a7) < u(a9) {
		goto n
	}
	aa = a9
o:
	if u(aa) < u(i(u(Y)>>5)+l4) {
		goto c
	}
	ba = l4 << 1
	if u(aa) < u(ba) {
		goto c
	}
	ab = 0
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 6, 1))))
	if bO&2 == ab {
		c = ab
		goto a
	}
	bP = *I(p.Add(a, u(l5)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	bb = bP&131071 - i(u(bQ)>>9)&2046
	bc = 121
	if bc < bb {
		goto p
	}
	bd = bc
q:
	if u(W+ba+Z-(X<<8|V)+a8+1) <= u(bd+-121) {
		c = ab
		goto a
	}
c:
	c = 1
a:
	m.G0 = b + 96
	return c
h:
	if l2 == 1 {
		goto r
	}
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 42, 1))))
	T = bl
	U = bm
	aB = l4
s:
	aC = 1
	if base.I32_extend8_s(U) < 0 {
		goto t
	}
	aD = -125
u:
	bv = i(*B(p.Add(a, v(u(l1))+40)))
	aE = 8
	bw = i(*B(p.Add(a, v(u(l1))+41)))
	aF = bv<<(uint(aE)%32) | bw
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 46, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	by = base.I32_div_u_s(bx&63*T, i(100))
	if u(aD+aF-(aG<<(uint(aE)%32)|aH)) < u(by+aB) {
		c = aC
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+12))
	aI = 24
	aJ = 65280
	aK = 8
	if z<<(uint(aI)%32)|z&aJ<<(uint(aK)%32)|(i(u(z)>>(uint(aK)%32))&aJ|i(u(z)>>(uint(aI)%32))) != -1 {
		goto v
	}
	A = *I(p.Add(a, v(u(l1))+8))
	aL = 24
	aM = 65280
	aN = 8
	if A<<(uint(aL)%32)|A&aM<<(uint(aN)%32)|(i(u(A)>>(uint(aN)%32))&aM|i(u(A)>>(uint(aL)%32))) == -1 {
		c = aC
		goto a
	}
v:
	if l2 != 0 {
		V = aH
		W = aF
		X = aG
		Y = T
		K = U
		goto i
	}
	c = 0
	goto a
w:
	G = *I(p.Add(a, v(u(y))+34))
	a0 = 24
	a1 = 65280
	a2 = 8
	J = *I(p.Add(a, v(u(y))+4))
	a3 = 24
	a4 = 65280
	a5 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = J<<(uint(a3)%32) | J&a4<<(uint(a5)%32) | (i(u(J)>>(uint(a5)%32))&a4 | i(u(J)>>(uint(a3)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = G<<(uint(a0)%32) | G&a1<<(uint(a2)%32) | (i(u(G)>>(uint(a2)%32))&a1 | i(u(G)>>(uint(a0)%32)))
	*I(p.Add(a, u(b))) = n
	*I(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, v(u(b))+4)) = aw & l
	bH = *I(p.Add(a, k[100]))
	bI = Fn9386(m, bH, 1557723, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = *I(p.Add(a, v(u(t))+34))
	aU = 24
	aV = 65280
	aW = 8
	F = *I(p.Add(a, v(u(t))+4))
	aX = 24
	aY = 65280
	aZ = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = F<<(uint(aX)%32) | F&aY<<(uint(aZ)%32) | (i(u(F)>>(uint(aZ)%32))&aY | i(u(F)>>(uint(aX)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = E<<(uint(aU)%32) | E&aV<<(uint(aW)%32) | (i(u(E)>>(uint(aW)%32))&aV | i(u(E)>>(uint(aU)%32)))
	*I(p.Add(a, v(u(b))+32)) = j
	*I(p.Add(a, v(u(b))+40)) = h
	*I(p.Add(a, v(u(b))+36)) = am & h
	bD = *I(p.Add(a, k[100]))
	bE = Fn9386(m, bD, 1557723, b+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	C = *I(p.Add(a, v(u(q))+34))
	aO = 24
	aP = 65280
	aQ = 8
	D = *I(p.Add(a, v(u(q))+4))
	aR = 24
	aS = 65280
	aT = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = D<<(uint(aR)%32) | D&aS<<(uint(aT)%32) | (i(u(D)>>(uint(aT)%32))&aS | i(u(D)>>(uint(aR)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = C<<(uint(aO)%32) | C&aP<<(uint(aQ)%32) | (i(u(C)>>(uint(aQ)%32))&aP | i(u(C)>>(uint(aO)%32)))
	*I(p.Add(a, v(u(b))+64)) = g
	*I(p.Add(a, v(u(b))+72)) = f
	*I(p.Add(a, v(u(b))+68)) = (d + -1) & f
	bz = *I(p.Add(a, k[100]))
	bA = Fn9386(m, bz, 1557723, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 65, 1))))
	N = bn<<8 | bo
	if u(N) <= 7 {
		goto z
	}
	e = 64
d:
	o = 1
	bp = i(*B(p.Add(a, v(u(l1))+54)))
	bq = i(*B(p.Add(a, v(u(l1))+55)))
	if u(bp<<8|bq) <= u(e<<(uint(o)%32)) {
		c = o
		goto a
	}
	ac = 0
	O = i(*S(p.Add(a, v(u(l1))+42)))
	if O < ac {
		goto A
	}
	ad = 101
B:
	f = l1 + ad
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	af = 8
	ag = ae<<(uint(af)%32) | i(u(ae)>>(uint(af)%32))
	ah = ag & 65535
	br = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	P = br - d
	q = f & P
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 42, 1))))
	if bs <= -1 {
		goto C
	}
	g = ah
e:
	if u(d) <= u(g) {
		goto y
	}
	if g != 0 {
		goto D
	}
	ai = 0
E:
	if ai == l3 {
		c = o
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+8))
	aj = 24
	ak = 65280
	al = 8
	if r<<(uint(aj)%32)|r&ak<<(uint(al)%32)|(i(u(r)>>(uint(al)%32))&ak|i(u(r)>>(uint(aj)%32))) == -1 {
		goto F
	}
	if f == l3 {
		c = o
		goto a
	}
	am = d + -1
	h = f
	s = 0
G:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 2))))
	ao = 8
	ap = an<<(uint(ao)%32) | i(u(an)>>(uint(ao)%32))
	aq = ap & 65535
	t = h & P
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if -1 < bt {
		j = aq
		goto f
	}
	if ap&65535 != 0 {
		goto H
	}
	j = 0
f:
	if u(d) <= u(j) {
		goto x
	}
	if u(e) <= u(s) {
		goto I
	}
	if j != 0 {
		goto J
	}
	Q = 0
K:
	if Q != l3 {
		h = Q
		s = s + 1
		goto G
	}
I:
	if u(s) < u(e) {
		goto c
	}
F:
	w = *I(p.Add(a, v(u(l1))+12))
	ar = 24
	as = 65280
	at = 8
	if w<<(uint(ar)%32)|w&as<<(uint(at)%32)|(i(u(w)>>(uint(at)%32))&as|i(u(w)>>(uint(ar)%32))) == -1 {
		goto L
	}
	if O < 0 {
		goto M
	}
	au = 116
N:
	av = l1 + au
	if l3 == av {
		c = o
		goto a
	}
	aw = d + -1
	l = l3
	x = 0
O:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 2))))
	ay = 8
	az = ax<<(uint(ay)%32) | i(u(ax)>>(uint(ay)%32))
	aA = az & 65535
	y = l & P
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 42, 1))))
	if -1 < bu {
		n = aA
		goto g
	}
	if az&65535 != 0 {
		goto P
	}
	n = 0
g:
	if u(d) <= u(n) {
		goto w
	}
	if u(e) <= u(x) {
		goto Q
	}
	if n != 0 {
		goto R
	}
	R = 0
S:
	if R != av {
		l = R
		x = x + 1
		goto O
	}
Q:
	if u(x) < u(e) {
		goto c
	}
L:
	T = d
	U = O
	aB = e * l4
	goto s
z:
	if N == 0 {
		e = 0
		goto d
	}
	e = i(1) << (uint(N+-1) % 32)
	goto d
A:
	ad = 99
	goto B
C:
	if ag&65535 == 0 {
		g = ac
		goto e
	}
	g = (d + -1) & (f + ah)
	goto e
D:
	ai = q + g
	goto E
H:
	j = am & (h + aq)
	goto f
J:
	Q = t + j
	goto K
M:
	au = 112
	goto N
P:
	n = aw & (l + aA)
	goto g
R:
	R = y + n
	goto S
t:
	aD = -120
	goto u
b:
	return 0
j:
	a6 = -132
	goto k
l:
	Z = -120
	goto m
n:
	aa = L
	goto o
p:
	bd = bb
	goto q
}
func Fn56413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var W, b, l, y, n, X, z, Y, f, A, o, g, e, c, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, B, C, at, au, av, aw, ax, ay, az, aA, D, E, h, F i
	var q, G, r, H, s, K, L, t, N, d, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, O, w, a2, a3, a4, a5, a6, P, Q, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, R, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, T, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH i
	var bI, bJ, x, bK, bL, V j
	_, _, _, _, _, _, _, _, _, _ = ao, az, a2, bd, bf, bp, br, bt, bE, bG
	W = m.G0
	b = W - 464
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32964, 4))) = l4
	*I(p.Add(a, v(u(l0))+v(k[101]))) = l1
	*I(p.Add(a, v(u(l0))+v(k[102]))) = l2
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(l) < 32769 {
		goto e
	}
	y = 4194304
f:
	if u(l) < 16385 {
		goto g
	}
	n = y
h:
	X = base.I32_rem_u_s(n, l)
	z = n - X
	Y = base.I32_div_u_s(l3, z)
	f = i(u(Y) >> 6)
	A = l4 << 3
	if u(A) < u(f) {
		goto i
	}
	o = A
j:
	g = f << 2
	if u(o) < u(g) {
		goto k
	}
	e = g
l:
	if l5 != 0 {
		goto d
	}
	if u(e) < u(l4<<1) {
		goto d
	}
	if 3 < u(e) {
		goto m
	}
d:
	c = Fn15420(m, b+320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = Fn9639(m, c, 1545468, 34)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = Fn8123(m, aa, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = Fn9639(m, ac, 1541072, 7)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn8123(m, ae, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = Fn9639(m, ag, 1537221, 7)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = Fn8123(m, ai, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = Fn9639(m, ak, 1538928, 11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = Fn8123(m, am, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	Fn15195(m, b+152, c+4, b+463)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 163, 1))))
	if as < 0 {
		goto n
	}
	B = b + 152
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = B
	C = Fn52841(m, b+168, 3, 13966, b+164)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150376
	bt = Fn59015(m, C)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = i(*S(p.Add(a, v(u(b))+163)))
	if -1 < bv {
		goto q
	}
	bw = *I(p.Add(a, v(u(b))+152))
	bx = *I(p.Add(a, v(u(b))+160))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
q:
	by = 0
	T = *I(p.Add(a, k[103]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = T
	*I(p.Add(a, v(u(l0))+32)) = by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(T+-12)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bz)), 0, 4))) = bA
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < bB {
		goto r
	}
	bC = *I(p.Add(a, v(u(c))+36))
	bD = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
r:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	bE = Fn8423(m, c+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = Fn8075(m, c+56)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	V = 0
s:
	m.G0 = b + 464
	return V
e:
	y = 2097152
	goto f
g:
	n = 1048576
	goto h
i:
	o = f
	goto j
k:
	e = o
	goto l
m:
	*I(p.Add(a, v(u(l0))+32)) = 1
	D = i(u(e) >> 4)
	E = 2
	if u(E) < u(D) {
		goto t
	}
	h = E
u:
	F = e - h
	if u(e) < u(F) {
		goto v
	}
	q = F
w:
	G = 2
	if u(G) < u(q) {
		goto x
	}
	r = G
y:
	H = 2048
	if u(r) < u(H) {
		goto z
	}
	s = H
A:
	*I(p.Add(a, v(u(l0))+v(k[104]))) = s
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16424), 4))), u(K))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16428), 4))), u(K))
	L = 2048
	if u(h) < u(L) {
		goto B
	}
	t = L
C:
	*I(p.Add(a, v(u(l0))+v(k[105]))) = t
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32820), 4))), u(N))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32824), 4))), u(N))
	x = 0
	*J(p.Add(a, v(u(l0))+16)) = x
	*J(p.Add(a, v(u(l0))+4)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = x
	d = Fn15420(m, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn9639(m, d, 1545431, 36)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn8123(m, aC, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9639(m, aE, 1541072, 7)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn8123(m, aG, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9639(m, aI, 1537221, 7)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn8123(m, aK, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9639(m, aM, 1543051, 9)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn8123(m, aO, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9639(m, aQ, 1543061, 12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn8123(m, aS, t)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9639(m, aU, 1538928, 11)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn8123(m, aW, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9639(m, aY, 1546142, 9)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	O = 64
	if u(e) < u(O) {
		goto D
	}
	w = O
E:
	a2 = Fn8123(m, a0, w)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15195(m, b+152, d+4, b+463)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 163, 1))))
	if a6 < 0 {
		goto F
	}
	P = b + 152
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = P
	Q = Fn52841(m, b, 3, 13966, b+164)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 11150376
	bf = Fn59015(m, Q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = i(*S(p.Add(a, v(u(b))+163)))
	if -1 < bh {
		goto I
	}
	bi = *I(p.Add(a, v(u(b))+152))
	bj = *I(p.Add(a, v(u(b))+160))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
I:
	R = *I(p.Add(a, k[103]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = R
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(R+-12)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+bk)), 0, 4))) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < bm {
		goto J
	}
	bn = *I(p.Add(a, v(u(d))+36))
	bo = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
J:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	bp = Fn8423(m, d+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = Fn8075(m, d+56)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	V = base.I64_extend_i32_u(w * z)
	goto s
c:
	ay = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn15421(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
b:
	return 0
n:
	B = ar
	goto o
p:
	au = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 163, 1))))
	if -1 < av {
		goto K
	}
	aw = *I(p.Add(a, v(u(b))+152))
	ax = *I(p.Add(a, v(u(b))+160))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto c
t:
	h = D
	goto u
v:
	q = 0
	goto w
x:
	r = q
	goto y
z:
	s = r
	goto A
B:
	t = h
	goto C
a:
	bc = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = Fn15421(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto b
D:
	w = e
	goto E
F:
	P = a5
	goto G
H:
	a8 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 163, 1))))
	if -1 < a9 {
		goto L
	}
	ba = *I(p.Add(a, v(u(b))+152))
	bb = *I(p.Add(a, v(u(b))+160))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
}
func Fn57353(m *base.Module, l0 int32) int32 {
	a := m.M
	var a0, c, d, a1, ah, o, a2, ai, aj, a3, C, D, g, a4, a5, a6 i
	var a7, a8, a9, q, r, ba, s, ak, bb, al, bc, am, E, F, G, an i
	var ao, ap, aq, ar, H, J, bd, be, bf, K, L, bg, bh, N, bi, bj i
	var bk, bl, bm, as, bn, at, bo, bp, bq, e, br, au, bs, av, aw, bt i
	var O, P, h, bu, bv, bw, bx, by, bz, bA, ax, ay, bB, bC, bD, bE i
	var t, w, bF, x, az, bG, aA, bH, aB, Q, R, T, aC, aD, aE, aF i
	var aG, U, V, bI, bJ, bK, W, X, bL, bM, bN, bO, aH, bP, aI, bQ i
	var bR, bS, aJ, aK, bT, bU, bV, aL, bW, bX, bY, f, bZ, aM, b0, aN i
	var aO, b1, Y, Z, l, b2, b3, b4, b5, b6, b7, y, z, b8, A, aP i
	var b9, aQ, ca, aR, aa, ab, ac, aS, aT, aU, aV, aW, ad, ae, cb, cc i
	var cd, af, ag, ce, cf, aX, cg, ch, aY, aZ, ci, cj, ck, n i
	var cl, cm, cn j
	_, _, _, _, _, _, _, _ = bl, bp, bC, bN, bR, bU, bX, cj
	a0 = m.G0
	c = a0 - 944
	m.G0 = c
	d = Fn9646(m, c+916, 1007472)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = 0
	o = l0 + 2612
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2623, 1))))
	if ai < ah {
		goto j
	}
	aj = ai
k:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if C < 0 {
		goto l
	}
	D = C
m:
	if u(aj) < u(D) {
		K = ah
		L = C
		goto e
	}
	g = Fn7955(m, c+928, o, 0, D, c+943)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto n
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if q < 0 {
		goto o
	}
	r = q
p:
	ba = *I(p.Add(a, v(u(d))+4))
	s = i(*S(p.Add(a, v(u(d))+11)))
	if s < 0 {
		goto q
	}
	ak = s
r:
	if r != ak {
		J = 0
		goto s
	}
	bb = *I(p.Add(a, u(g)))
	if q < 0 {
		goto t
	}
	al = g
u:
	bc = *I(p.Add(a, u(d)))
	if s < 0 {
		goto v
	}
	am = d
w:
	E = 0
	if r == E {
		H = E
		goto f
	}
	F = al
	G = am
	an = r
x:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ao != ap {
		goto y
	}
	aq = 1
	ar = an + -1
	if ar != 0 {
		F = F + aq
		G = G + aq
		an = ar
		goto x
	}
	H = E
f:
	J = base.B2i32(H == 0)
s:
	if -1 < q {
		K = J
		L = s
		goto e
	}
	bd = *I(p.Add(a, u(g)))
	be = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
	bf = i(*B(p.Add(a, v(u(d))+11)))
	K = J
	L = bf
e:
	if -1 < base.I32_extend8_s(L) {
		goto z
	}
	bg = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
z:
	if K == 0 {
		goto A
	}
	N = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	bj = *I(p.Add(a, k[106]))
	*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 156, 1))) = b(base.B2i32(bj != N))
	*I(p.Add(a, k[106])) = N
	Fn54599(m, N)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *I(p.Add(a, k[107]))
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 155, 1))) = b(as)
	bn = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bn != as {
		goto B
	}
	at = Fn52838(m, c+764, 1, 12554)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 11150416
	bp = Fn59015(m, at)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	n = 11
b:
	m.G0 = c + 944
	return n
a:
	return 0
j:
	aj = a2
	goto k
l:
	D = a3
	goto m
n:
	a5 = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a6 {
		goto C
	}
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
o:
	r = a9
	goto p
q:
	ak = ba
	goto r
t:
	al = bb
	goto u
v:
	am = bc
	goto w
y:
	H = ao - ap
	goto f
c:
	if -1 < base.I32_extend8_s(ag) {
		goto D
	}
	ce = *I(p.Add(a, u(f)))
	cf = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
D:
	aX = 10
	if af != 0 {
		n = aX
		goto b
	}
	cg = *I(p.Add(a, v(u(l0))+2612))
	ch = i(*S(p.Add(a, v(u(l0))+2623)))
	if ch < 0 {
		goto E
	}
	aY = o
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 928, 4))) = aY
	aZ = Fn52841(m, c+4, 2, 13892, c+928)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = 11150336
	cj = Fn59015(m, aZ)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	n = aX
	goto b
G:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if y < 0 {
		goto H
	}
	z = y
I:
	b8 = *I(p.Add(a, v(u(f))+4))
	A = i(*S(p.Add(a, v(u(f))+11)))
	if A < 0 {
		goto J
	}
	aP = A
K:
	if z != aP {
		ae = 0
		goto L
	}
	b9 = *I(p.Add(a, u(l)))
	if y < 0 {
		goto M
	}
	aQ = l
N:
	ca = *I(p.Add(a, u(f)))
	if A < 0 {
		goto O
	}
	aR = f
P:
	aa = 0
	if z == aa {
		ad = aa
		goto g
	}
	ab = aQ
	ac = aR
	aS = z
Q:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if aT != aU {
		goto R
	}
	aV = 1
	aW = aS + -1
	if aW != 0 {
		ab = ab + aV
		ac = ac + aV
		aS = aW
		goto Q
	}
	ad = aa
g:
	ae = base.B2i32(ad == 0)
L:
	if -1 < y {
		af = ae
		ag = A
		goto c
	}
	cb = *I(p.Add(a, u(l)))
	cc = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
	cd = i(*B(p.Add(a, v(u(f))+11)))
	af = ae
	ag = cd
	goto c
h:
	n = 10
	goto b
d:
	if -1 < base.I32_extend8_s(X) {
		goto S
	}
	bL = *I(p.Add(a, u(e)))
	bM = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	bN = 0
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 154, 1))) = b(aH)
	bP = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bP != aH {
		goto U
	}
	aI = Fn52838(m, c+460, 1, 13863)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = 11150416
	bR = Fn59015(m, aI)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	n = 11
	goto b
V:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if t < 0 {
		goto W
	}
	w = t
X:
	bF = *I(p.Add(a, v(u(e))+4))
	x = i(*S(p.Add(a, v(u(e))+11)))
	if x < 0 {
		goto Y
	}
	az = x
Z:
	if w != az {
		V = 0
		goto aa
	}
	bG = *I(p.Add(a, u(h)))
	if t < 0 {
		goto ab
	}
	aA = h
ac:
	bH = *I(p.Add(a, u(e)))
	if x < 0 {
		goto ad
	}
	aB = e
ae:
	Q = 0
	if w == Q {
		U = Q
		goto i
	}
	R = aA
	T = aB
	aC = w
af:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aD != aE {
		goto ag
	}
	aF = 1
	aG = aC + -1
	if aG != 0 {
		R = R + aF
		T = T + aF
		aC = aG
		goto af
	}
	U = Q
i:
	V = base.B2i32(U == 0)
aa:
	if -1 < t {
		W = V
		X = x
		goto d
	}
	bI = *I(p.Add(a, u(h)))
	bJ = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
	bK = i(*B(p.Add(a, v(u(e))+11)))
	W = V
	X = bK
	goto d
B:
	bz = *I(p.Add(a, v(u(l0))+2612))
	bA = i(*S(p.Add(a, v(u(l0))+2623)))
	if bA < 0 {
		goto ah
	}
	ax = o
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 928, 4))) = ax
	ay = Fn52841(m, c+612, 3, 12555, c+928)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 11150376
	bC = Fn59015(m, ay)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto h
A:
	e = Fn9646(m, c+916, 393670)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = 0
	bs = *I(p.Add(a, v(u(l0))+2616))
	av = i(*S(p.Add(a, v(u(l0))+2623)))
	if av < au {
		goto aj
	}
	aw = av
ak:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if O < 0 {
		goto al
	}
	P = O
am:
	if u(aw) < u(P) {
		W = au
		X = O
		goto d
	}
	h = Fn7955(m, c+928, o, 0, P, c+943)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto an
	}
	goto V
aj:
	aw = bs
	goto ak
al:
	P = bt
	goto am
an:
	bv = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bw {
		goto ao
	}
	bx = *I(p.Add(a, u(e)))
	by = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
ah:
	ax = bz
	goto ai
W:
	w = bE
	goto X
Y:
	az = bF
	goto Z
ab:
	aA = bG
	goto ac
ad:
	aB = bH
	goto ae
ag:
	U = aD - aE
	goto i
T:
	f = Fn9646(m, c+916, 1532032)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aM = 0
	b0 = *I(p.Add(a, v(u(l0))+2616))
	aN = i(*S(p.Add(a, v(u(l0))+2623)))
	if aN < aM {
		goto ap
	}
	aO = aN
aq:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if Y < 0 {
		goto ar
	}
	Z = Y
as:
	if u(aO) < u(Z) {
		af = aM
		ag = Y
		goto c
	}
	l = Fn7955(m, c+928, o, 0, Z, c+943)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto at
	}
	goto G
U:
	aJ = *I(p.Add(a, v(u(l0))+2608))
	if 5 < u(aJ) {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 928, 4))) = aJ
	aK = Fn53425(m, c+308, 1, 13873, c+928)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 11150416
	bU = Fn59015(m, aK)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	n = 11
	goto b
au:
	aL = Fn52838(m, c+156, 3, 12556)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 11150376
	bX = Fn59015(m, aL)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto h
ap:
	aO = b0
	goto aq
ar:
	Z = b1
	goto as
at:
	b3 = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < b4 {
		goto av
	}
	b5 = *I(p.Add(a, u(f)))
	b6 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
H:
	z = b7
	goto I
J:
	aP = b8
	goto K
M:
	aQ = b9
	goto N
O:
	aR = ca
	goto P
R:
	ad = aT - aU
	goto g
E:
	aY = cg
	goto F
}
func Fn59828(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, ag, c, ah, ai, aj, ak, al, am, an, e, ao, F, G, J, ap i
	var aq, ar, as, at, K, L, N, x, au, O, av, aw, ax, y, ay, P i
	var az, z, aA, Q, r, aB, R, aC, aD, aE, aF, aG, aH, S, aI, aJ i
	var d, aK, T, aL, V, W, aM, aN, aO, aP, aQ, A, aR, X, aS, Y i
	var aT, aU, aV, Z, n, aW, g, C, aa, ab, aX, l, aY, aZ, o, a0 i
	var a1, a2, a3, a4, a5, ac, a6, s, D, ad, a7, a8, a9, ba, E, bb i
	var bc, bd, ae, be, bf, bg, bh, bi, bj, t, bk, af, bl, bm, bn, bo i
	var bp, bq, br, f, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, q i
	var bD, bE, bF, bG, bH, bI j
	_, _, _, _, _, _, _, _, _ = ap, aM, a2, bg, bn, bt, bw, by, bB
	w = 0
	ag = m.G0
	c = ag - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = w
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(18525928), 4)))))
	if ah == 2 {
		goto h
	}
	ai = Fn60174(m, 18525928)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto h
	}
	Fn60173(m, 18526348)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526064, 4))) = 24702
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, al, i(18526372), 4)))))
	Fn8040(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = Fn60392(m, 56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	F = *I(p.Add(a, v(u(c))+144))
	if F < 1 {
		goto n
	}
	*I(p.Add(a, k[108])) = e
	y = F
i:
	Fn60393(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = y
o:
	az = 0
	*I(p.Add(a, k[108])) = az
	z = P
j:
	*I(p.Add(a, k[109])) = z
	Fn60175(m, 18525928)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	Q = 0
	r = *I(p.Add(a, k[108]))
	if r == Q {
		q = Q
		goto d
	}
	Fn60173(m, 18526348)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, v(u(c))+88)) = l0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = l0
	aD = m.T0[aC].(func(*base.Module, i) i)(m, c+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+8)) = aF
	aG = Fn60056(m, R, c+8, aD)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if S != 0 {
		q = S
		goto d
	}
	d = Fn60392(m, 56)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d == 0 {
		q = 0
		goto d
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = T
	aL = *I(p.Add(a, v(u(c))+144))
	if T < aL {
		goto l
	}
	V = 4
	W = d + V
	aM = Fn60052(m, W, 24356, 24357, 0, V, c+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto p
	}
	aQ = *I(p.Add(a, v(u(c))+144))
	if 0 < aQ {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 24359
	*I(p.Add(a, u(d))) = W
	A = c + 88
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))) = b(aR)
	*I(p.Add(a, v(u(A))+4)) = 40
	*I(p.Add(a, u(A))) = c + 97
	X = 0
	*I(p.Add(a, v(u(c))+140)) = X
	aS = *I(p.Add(a, v(u(c))+88))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(X)
	Y = Fn59305(m, c+88, l0, c+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aV = *I(p.Add(a, v(u(c))+140))
	if aV != 0 {
		goto q
	}
	Z = 0
r:
	n = Fn60477(m, Z, c+144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+84)) = n
	g = w
s:
	C = *I(p.Add(a, v(u(c))+144))
	if n == 0 {
		s = C
		goto f
	}
	if 0 < C {
		s = C
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if aa == 0 {
		goto t
	}
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, n, 0, c+144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+80)) = ab
	if ab == 0 {
		goto u
	}
	l = Fn59252(m, c+16, c+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = *I(p.Add(a, u(d)))
	o = Fn60392(m, 64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		f = l
		goto b
	}
	if o == 0 {
		goto v
	}
	a1 = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 2))) = h(a1)
	*I(p.Add(a, u(o))) = 11515044
	a2 = Fn60348(m, o, l, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto w
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = o
	*I(p.Add(a, v(u(c))+148)) = d
	bp = *I(p.Add(a, v(u(c))+152))
	*I(p.Add(a, v(u(c))+4)) = bp
	bq = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, u(c))) = bq
	Fn60059(m, c+156, aZ, c+4, c, 3, c+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		f = l
		goto b
	}
	by = Fn60353(m, l)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto e
	}
	g = l
	goto s
x:
	x = *I(p.Add(a, v(u(c))+144))
	if x <= 0 {
		goto y
	}
	au = 0
	*I(p.Add(a, k[108])) = e
	O = *I(p.Add(a, u(e)))
	if O == au {
		y = x
		goto i
	}
	Fn60054(m, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto z
	}
	ax = *I(p.Add(a, v(u(c))+144))
	y = ax
	goto i
h:
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18525932, 4)))
	if N < 1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+144)) = N
	goto k
a:
	return 0
m:
	at = 0
	*I(p.Add(a, k[108])) = at
	K = *I(p.Add(a, v(u(c))+144))
	if 1 <= K {
		P = K
		goto o
	}
	L = 7
	*I(p.Add(a, v(u(c))+144)) = L
	z = L
	goto j
n:
	G = 4
	J = e + G
	ap = Fn60052(m, J, 24356, 24357, 0, G, c+144)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto x
	}
	ar = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 24359
	*I(p.Add(a, u(e))) = J
	*I(p.Add(a, k[108])) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 24703
	z = x
	goto j
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 160
	return q
l:
	q = d
	goto d
p:
	aO = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
e:
	bA = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = Fn59114(m, c+88)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
q:
	Z = aU
	goto r
c:
	bv = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = Fn59830(m, c+84)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto e
b:
	bs = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = Fn60353(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto c
f:
	if s < 1 {
		goto A
	}
	D = 0
	ad = *I(p.Add(a, u(d)))
	if ad == D {
		t = D
		goto g
	}
	Fn60054(m, ad)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto B
	}
	t = D
g:
	Fn60393(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		f = g
		goto b
	}
	af = t
C:
	if n == 0 {
		goto D
	}
	Fn60049(m, n)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto E
	}
D:
	bn = Fn59114(m, Y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto F
	}
	q = af
	goto d
u:
	a6 = *I(p.Add(a, v(u(c))+144))
	s = a6
	goto f
t:
	ac = 16
	*I(p.Add(a, v(u(c))+144)) = ac
	s = ac
	goto f
w:
	a4 = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		f = l
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	f = l
	goto b
A:
	Fn60173(m, 18526348)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto G
	}
	ba = *I(p.Add(a, u(r)))
	E = Fn60057(m, ba, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if E == 0 {
		goto H
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		f = g
		goto b
	}
	ae = *I(p.Add(a, u(d)))
	if ae == 0 {
		t = E
		goto g
	}
	Fn60054(m, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto I
	}
	t = E
	goto g
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		f = g
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto c
H:
	bg = Fn59794(m, r, l0, d, c+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto J
	}
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		f = g
		goto b
	}
	af = d
	goto C
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		f = g
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto c
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		f = g
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto a
}
func Fn60821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, c, ac, d, aC, aD, aE, aF, ad, aG, aH, aI, aJ, aK, e, aL i
	var aM, t, ae, aN, w, af, g, ag, x, aO, aP, aQ, ah, l, aR, y i
	var z, aS, aT, A, ai, o, aj, C, ak, D, aU, E, F, aV, G, H i
	var aW, aX, aY, aZ, a0, a1, a2, a3, al, a4, am, an, ao, a5, K, a6 i
	var q, r, L, ap, aq, ar, as, N, a7, a8, a9, ba, at, bb, bc, bd i
	var be, bf, O, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var f, bJ, bK, P, au, bL, Q, av, h, aw, R, bM, bN, bO, ax, n i
	var bP, S, T, bQ, bR, V, ay, s, az, W, aA, X, bS, Y, Z, bT i
	var aa, ab, bU, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var b3, b4 j
	_, _, _, _, _, _, _, _, _, _, _, _ = aW, aZ, be, bk, bo, bu, by, bD, bU, bX, bZ, b1
	aB = m.G0
	c = aB - 1488
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18508, 4)))
	d = Fn24176(m, ac)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9444(m, c+464, 1024, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1487, 1))) = b(aF)
	ad = Fn24176(m, ac)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 84, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, ad)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto m
	}
	e = Fn9626(m, c+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = 0
	ae = Fn64572(m, aM, 65536, t, t)
	a = m.M
	if ae == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 1
n:
	aN = *I(p.Add(a, u(e)))
	w = 0
	af = Fn64572(m, aN, 2, w, w)
	a = m.M
	if af == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 11062
o:
	g = 25
p:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[110]))), 0, 1))))
	if ag == 47 {
		goto e
	}
	if ag == 92 {
		goto e
	}
	g = g + -1
	goto p
a:
	return
b:
	m.G0 = c + 1488
	return
q:
	b1 = Fn9629(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
m:
	a1 = *I(p.Add(a, v(u(l0))+168))
	if a1&2097218 == 0 {
		goto r
	}
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	m.T0[a2].(func(*base.Module, i, i, i))(m, 1034, c+464, 16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
e:
	x = 0
	if g != 0 {
		l = x
		goto c
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[111]))), 0, 1))))
	if aO != 112 {
		l = x
		goto c
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[112]))), 0, 1))))
	if aP != 108 {
		l = x
		goto c
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[113]))), 0, 1))))
	if aQ == 95 {
		goto s
	}
	ah = 0
t:
	l = ah
c:
	if l == 0 {
		goto f
	}
	aR = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, aR, 512, y, y)
	a = m.M
	if z == y {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = l
	aS = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = aS
f:
	aT = *I(p.Add(a, u(e)))
	A = 0
	ai = Fn64572(m, aT, 128, A, A)
	a = m.M
	if ai == A {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 191
u:
	o = 40
v:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[114]))), 0, 1))))
	if aj == 47 {
		goto g
	}
	if aj == 92 {
		goto g
	}
	C = -1
	ak = o + C
	if ak != C {
		o = ak
		goto v
	}
	D = C
w:
	aU = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, aU, 64, E, E)
	a = m.M
	if F == E {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 39 - D
	*I(p.Add(a, u(F))) = D + 511425
x:
	aV = *I(p.Add(a, u(e)))
	G = 0
	H = Fn64572(m, aV, 256, G, G)
	a = m.M
	if H == G {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 18
	*I(p.Add(a, u(H))) = 341513
y:
	*I(p.Add(a, v(u(c))+32)) = c + 464
	aW = Fn9627(m, e, 11062, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	goto q
s:
	ah = 305676
	goto t
z:
	aY = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = Fn9629(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
g:
	D = o
	goto w
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18512, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18516, 4)))
	*I(p.Add(a, v(u(c))+20)) = a4
	*I(p.Add(a, v(u(c))+16)) = 1409169
	am = 0
	*I(p.Add(a, v(u(c))+24)) = am
	an = c + 64
	ao = 16
	a5 = m.G0
	K = a5 - ao
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = c + ao
	if al == am {
		N = an
		goto h
	}
	a6 = *I(p.Add(a, v(u(K))+12))
	q = an
	r = al
	L = a6
i:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ap)
	if ap == 0 {
		goto A
	}
	aq = 1
	q = q + aq
	r = r + aq
	goto i
B:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 88, 4)))
	m.T0[a9].(func(*base.Module, i))(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	at = c + 64
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bc = *I(p.Add(a, u(d)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 48, 4)))
	be = m.T0[bd].(func(*base.Module, i, i, i, i) i)(m, d, at, N-at, bb)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18520, 4)))
	if O == 0 {
		goto C
	}
	bg = Fn9478(m, O)
	a = m.M
	bh = *I(p.Add(a, k[73]))
	bi = *I(p.Add(a, u(d)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 48, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i, i, i) i)(m, d, O, bg, bh)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
D:
	if l1 == 0 {
		goto E
	}
	bq = Fn9478(m, l1)
	a = m.M
	br = *I(p.Add(a, k[73]))
	bs = *I(p.Add(a, u(d)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i, i) i)(m, d, l1, bq, br)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
F:
	bA = *I(p.Add(a, k[73]))
	bB = *I(p.Add(a, u(d)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 48, 4)))
	bD = m.T0[bC].(func(*base.Module, i, i, i, i) i)(m, d, c+464, aD, bA)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, u(d)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 92, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto b
	}
	f = Fn9626(m, c+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = 0
	au = Fn64572(m, bK, 65536, P, P)
	a = m.M
	if au == P {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1
G:
	bL = *I(p.Add(a, u(f)))
	Q = 0
	av = Fn64572(m, bL, 2, Q, Q)
	a = m.M
	if av == Q {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 10750
H:
	h = 25
I:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[110]))), 0, 1))))
	if aw == 47 {
		goto j
	}
	if aw == 92 {
		goto j
	}
	h = h + -1
	goto I
h:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(a7)
	goto B
J:
	N = q
	goto h
A:
	ar = L + 4
	*I(p.Add(a, v(u(K))+12)) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if as != 0 {
		r = as
		L = ar
		goto i
	}
	goto J
C:
	bm = *I(p.Add(a, u(d)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 24, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto D
E:
	bw = *I(p.Add(a, u(d)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 24, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto F
j:
	R = 0
	if h != 0 {
		n = R
		goto d
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[111]))), 0, 1))))
	if bM != 112 {
		n = R
		goto d
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[112]))), 0, 1))))
	if bN != 108 {
		n = R
		goto d
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[113]))), 0, 1))))
	if bO == 95 {
		goto K
	}
	ax = 0
L:
	n = ax
d:
	if n == 0 {
		goto k
	}
	bP = *I(p.Add(a, u(f)))
	S = 0
	T = Fn64572(m, bP, 512, S, S)
	a = m.M
	if T == S {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = n
	bQ = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = bQ
k:
	bR = *I(p.Add(a, u(f)))
	V = 0
	ay = Fn64572(m, bR, 128, V, V)
	a = m.M
	if ay == V {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 213
M:
	s = 40
N:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[114]))), 0, 1))))
	if az == 47 {
		goto l
	}
	if az == 92 {
		goto l
	}
	W = -1
	aA = s + W
	if aA != W {
		s = aA
		goto N
	}
	X = W
O:
	bS = *I(p.Add(a, u(f)))
	Y = 0
	Z = Fn64572(m, bS, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 39 - X
	*I(p.Add(a, u(Z))) = X + 511425
P:
	bT = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, bT, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 18
	*I(p.Add(a, u(ab))) = 341513
Q:
	*I(p.Add(a, u(c))) = c + 464
	bU = Fn9627(m, f, 10750, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto R
	}
	bZ = Fn9629(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
K:
	ax = 305676
	goto L
R:
	bW = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn9629(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
l:
	X = s
	goto O
}
func Fn60829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c, z, o, h, A, Z, d, q, aa, ab, ac, ad, ae, C, af i
	var ag, ah, D, E, ai, aj, ak, al, am, an, ao, ap, F, r, aq, G i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, e, aJ, aK, H, aL, aM, K, aN, aO, L, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, s, N, a0, a1, l, a2, n, a3, O i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, P, Q, bd, be, bf, bg, bh i
	var t, bi, bj, bk, bl, R, S, bm, bn, bo, T, bp, f, V, w, bq i
	var br, bs, bt, x i
	var g, W, y, X, bu j
	_, _, _, _, _, _ = ai, ax, aW, a5, bd, bg
	Y = m.G0
	c = Y - 18528
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if z != 0 {
		goto j
	}
	x = -4
d:
	m.G0 = c + 18528
	return x
j:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = g
	W = -1
	*J(p.Add(a, v(u(c))+40)) = W
	*J(p.Add(a, v(u(c))+32)) = g
	*J(p.Add(a, v(u(c))+24)) = 9223372036854775807
	*J(p.Add(a, v(u(c))+16)) = W
	base.MemoryFill(m, c+72, i(0), i(100))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 704, 4))) = 0
	*J(p.Add(a, v(u(c))+696)) = 0
	*J(p.Add(a, v(u(c))+172)) = 72057594037928960
	base.MemoryFill(m, c+180, i(0), i(514))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = 52
	o = c + 712
	base.MemoryFill(m, o, i(0), i(56))
	base.MemoryFill(m, c+792, i(0), i(52))
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+864)), 0, 8))) = y
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+884)), 0, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 888, 4))) = h
	*B(p.Add(a, v(u(c))+852)) = b(h)
	*J(p.Add(a, v(u(c))+844)) = 4294967295
	*J(p.Add(a, v(u(c))+856)) = y
	*J(p.Add(a, v(u(c))+876)) = y
	base.MemoryFill(m, c+896, i(0), i(17632))
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4316, 4))) = A
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4320, 4)))
	*I(p.Add(a, v(u(l1))+v(k[115]))) = 416854
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	q = *I(p.Add(a, v(u(l1))+v(k[87])))
	if q == A {
		goto k
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 108, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(ac))
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = 0
	base.MemoryFill(m, c+8, i(0), i(18504))
	*J(p.Add(a, v(u(c))+704)) = 223673892864
	X = -1
	*J(p.Add(a, v(u(c))+40)) = X
	*J(p.Add(a, v(u(c))+16)) = X
	ae = 1
	*B(p.Add(a, v(u(c))+179)) = b(ae)
	*J(p.Add(a, v(u(c))+128)) = 1125865547366392
	*J(p.Add(a, v(u(c))+120)) = 520192
	*J(p.Add(a, u(c))) = 0
	*J(p.Add(a, v(u(c))+32)) = 2097144
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18520, 4))) = 321415
	*I(p.Add(a, v(u(c))+v(k[116]))) = l1
	*I(p.Add(a, v(u(c))+172)) = 1024
	*J(p.Add(a, v(u(c))+24)) = 9223372036854775807
	C = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 232, 4)))
	*I(p.Add(a, v(u(c))+v(k[117]))) = af
	ag = *I(p.Add(a, u(C)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 196, 4)))
	*I(p.Add(a, v(u(c))+v(k[118]))) = ah
	*I(p.Add(a, v(u(c))+136)) = 16
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = D | 4194320
	*I(p.Add(a, v(u(c))+168)) = E
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 14887460, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 14887468, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, l1, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18524, 4))) = an
	ao = *I(p.Add(a, v(u(l0))+8))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 1676, 1))))
	if ap&16 != 0 {
		r = E
		goto l
	}
	F = D | 37748752
	*I(p.Add(a, v(u(c))+168)) = F
	r = F
l:
	aq = 1
	*B(p.Add(a, v(u(c))+178)) = b(aq)
	G = *I(p.Add(a, v(u(l0))+472))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 200, 1))))
	if as&2 != 0 {
		goto e
	}
	if r&32 == 0 {
		goto f
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if at&7 != 0 {
		goto f
	}
	au = *I(p.Add(a, v(u(d))+196))
	if au == 0 {
		goto g
	}
f:
	if r&1024 == 0 {
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 598, 1))))
	if av == aw {
		goto g
	}
e:
	ax = Fn60973(m, c, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+472))
	aA = Fn60975(m, c, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+472))
	aD = *I(p.Add(a, v(u(c))+168))
	aE = Fn60974(m, c, aC, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+472))
	aH = Fn60976(m, c, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+168))
	if e&32768 != 0 {
		goto h
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4)))
	if aJ&5|e&16896 == 0 {
		goto h
	}
	aK = *I(p.Add(a, v(u(l0))+472))
	K = aK
m:
	*I(p.Add(a, v(u(c))+168)) = e | 16384
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 292, 4)))
	aO = *I(p.Add(a, k[119]))
	L = 1
	bu = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 428, 4))))
	aP = *I(p.Add(a, v(u(c))+848))
	aQ = Fn52077(m, o, aN, aO, L, bu, L, 16, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto n
	}
	aS = *I(p.Add(a, v(u(l0))+472))
	aT = *I(p.Add(a, v(u(c))+168))
	aU = Fn60982(m, c, aS, aT&512)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn52094(m, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+168)) = e
	if aU != 0 {
		goto b
	}
o:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if aY&15 == 0 {
		goto p
	}
	aZ = *I(p.Add(a, v(u(l0))+472))
	l = aZ
i:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 300, 4)))
	*I(p.Add(a, v(u(l))+300)) = a2 | 1025
	n = d + 704
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if a3&15 != 0 {
		goto q
	}
	O = 0
	a4 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if a4 == O {
		goto r
	}
q:
	a5 = Fn9547(m, n, 0)
	a = m.M
r:
	a6 = i(*B(p.Add(a, v(u(d))+200)))
	a7 = a6 & 248
	*B(p.Add(a, v(u(d))+200)) = b(a7)
	a8 = *I(p.Add(a, v(u(l0))+8))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 1676, 1))))
	if a9&16 != 0 {
		Q = 0
		goto s
	}
	ba = *I(p.Add(a, v(u(l0))+472))
	bb = Fn61003(m, c, ba, 19)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto t
	}
	P = 0
u:
	Q = P
s:
	bd = Fn9550(m, n)
	a = m.M
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 252, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i) i)(m, l0, 30)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = Q
c:
	*I(p.Add(a, v(u(l1))+v(k[115]))) = Z
	V = 0
	*I(p.Add(a, v(u(l1))+v(k[86]))) = V
	w = *I(p.Add(a, v(u(l1))+v(k[87])))
	if w == V {
		goto v
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 108, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, w)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(bs))
v:
	*I(p.Add(a, v(u(l1))+v(k[120]))) = 0
	x = f
	goto d
a:
	return 0
g:
	x = 1
	goto d
b:
	t = -3
	bi = *I(p.Add(a, v(u(l0))+472))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 200, 1))))
	if bk&2 != 0 {
		f = t
		goto c
	}
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bl != 0 {
		f = t
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+472))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 200, 1))))
	bn = bm | 2
	*B(p.Add(a, v(u(S))+200)) = b(bn)
	Fn60824(m, R, 0, 511424, 898)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+472))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 300, 4)))
	*I(p.Add(a, v(u(T))+300)) = bp | 1025
	f = t
	goto c
n:
	*I(p.Add(a, v(u(c))+168)) = e
	goto b
h:
	H = *I(p.Add(a, v(u(l0))+472))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 200, 1))))
	if aM&2 == 0 {
		goto o
	}
	K = H
	goto m
p:
	s = *I(p.Add(a, v(u(l0))+472))
	if e&33554432 != 0 {
		l = s
		goto i
	}
	N = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 200, 1))))
	if a1&2 == N {
		f = N
		goto c
	}
	l = s
	goto i
t:
	P = -3
	goto u
}
func Fn60988(m *base.Module, l0 int32) int32 {
	a := m.M
	var a0, c, g, D, d, a1, q, a2, X, Y, s, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, Z, bg, t, aa, ab, bh, w, bi i
	var bj, bk, bl, bm, bn, r, ac, ad, ae, af, bo, bp, bq, K, br, ag i
	var L, bs, ah, ai, bt, E, f, aj, ak, al, x, bu, bv, bw, bx, by i
	var bz, y, bA, am, bB, bC, an, ao, N, ap, aq, ar, as, bD, at, au i
	var bE, av, O, bF, aw, ax, ay, az, aA, P, bG, bH, bI, bJ, bK, aB i
	var aC, e, aD, bL, aE, bM, bN, k, l, bO, n, bP, aF, bQ, bR, F i
	var o, aG, aH, bS, bT, aI, bU, bV, bW, bX, Q, aJ, bY, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, aK, aL, R, b7, aM, b8, aN, b9, S, ca, G i
	var aO, T, aP, cb, U, aQ, V, cc, cd, ce, cf, cg, ch, ci, cj, z i
	var ck, aR, cl, aS, aT, cm, aU, cn, co, cp, cq, A, cr, C, aV, aW j
	var aX, W, aY, aZ j
	_, _ = ce, ci
	a0 = m.G0
	c = a0 - 112
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	d = *I(p.Add(a, v(u(g))+48))
	a1 = i(*B(p.Add(a, v(u(l0))+948)))
	if a1 != 1 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a2 = *I(p.Add(a, v(u(g))+44))
	switch a2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
f:
	R = 0
	b7 = i(*B(p.Add(a, v(u(l0))+949)))
	if b7 != 1 {
		z = R
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	A = cq + 1
	*J(p.Add(a, u(aM))) = A
	cr = base.I64_rem_u_s(A, j(1000))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 168, 4)))
	if -1 < b8 {
		z = R
		goto b
	}
	if cr != 0 {
		z = R
		goto b
	}
	aN = c + 64
	b9 = m.G0
	S = b9 - 16
	m.G0 = S
	if -1 < A {
		C = A
		G = aN
		goto o
	}
	ca = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))) = b(ca)
	C = 0 - A
	G = c + 65
o:
	aO = Fn65655(m, S+15, C)
	a = m.M
	T = G + aO
	if aO&1 != 0 {
		goto p
	}
	U = T
	aX = C
q:
	if u(U) <= u(G) {
		goto r
	}
	aQ = U
	W = aX
s:
	V = aQ + -2
	aY = 100
	aZ = base.I64_div_u_s(W, aY)
	cc = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(W-aZ*aY)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))) = h(cc)
	if u(G) < u(V) {
		aQ = V
		W = aZ
		goto s
	}
r:
	cd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(cd)
	m.G0 = S + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 64
	ce = Fn9414(m, 1555662, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 0
	ch = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	ci = Fn9376(m, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	z = cg
b:
	m.G0 = c + 112
	return z
i:
	co = *J(p.Add(a, v(u(l0))+904))
	*J(p.Add(a, v(u(l0))+904)) = co + base.I64_extend_i32_u(aK)
	aL = *I(p.Add(a, u(d)))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 80, 8)))
	*J(p.Add(a, v(u(aL))+80)) = cp + 1
	goto f
j:
	b6 = *I(p.Add(a, v(u(q))+272))
	aK = b6
	goto i
c:
	z = 1
	goto b
n:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = e
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 436, 1))))
	if 253 < u(e) {
		goto t
	}
	*B(p.Add(a, v(u(c))+92)) = b(e)
	k = 1
	l = c + 93
g:
	bO = *I(p.Add(a, v(u(q))+312))
	if bO == 0 {
		o = k
		goto u
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	if 253 < u(n) {
		goto v
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c+92+k)), 0, 1))) = b(n)
	F = 1
h:
	o = F + k
u:
	aG = d + 368
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 408, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 412, 4)))
	if u(bS) < u(aH+o) {
		goto w
	}
	if o == 0 {
		goto x
	}
	base.MemoryCopy(m, aH, c+92, o)
x:
	bT = *I(p.Add(a, v(u(d))+408))
	aI = bT + o
	*I(p.Add(a, v(u(d))+408)) = aI
	Q = aI
y:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	bY = *I(p.Add(a, v(u(d))+412))
	if u(bY) < u(Q+e) {
		goto z
	}
	if e == 0 {
		goto A
	}
	base.MemoryCopy(m, Q, aJ, e)
A:
	bZ = *I(p.Add(a, v(u(d))+408))
	*I(p.Add(a, v(u(d))+408)) = bZ + e
B:
	aK = o + e
	goto i
m:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if bb != 0 {
		goto C
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	L = bc
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = L
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 288, 4)))
	if ai != 0 {
		goto E
	}
	au = 0
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 280, 4))) = au
	bE = *I(p.Add(a, v(u(l0))+1020))
	av = Fn61038(m, d, L, bE)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = av
	cl = *J(p.Add(a, v(u(l0))+904))
	O = av
	aS = cl
G:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 300, 4)))
	*I(p.Add(a, v(u(d))+300)) = bF | 256
	aw = O + base.B2i32(65516 < u(O)) + 3
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 284, 4)))
	if u(ax) < u(aw) {
		goto H
	}
	ay = ax
I:
	az = (ay + 3) & -4
	aA = 16777212
	if u(az) < u(aA) {
		goto J
	}
	P = aA
K:
	aT = base.I64_extend_i32_u(P)
	bG = Fn61041(m, d, 0, P, aS+aT, c+100, c+104, c+108)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto L
	}
	bI = m.G1
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+496)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = bJ
	Fn60820(m, D, 408051, c+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 408, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 272, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 412, 4)))
	if u(a3) < u(Y+s) {
		goto M
	}
	if s == 0 {
		goto N
	}
	base.MemoryCopy(m, Y, X, s)
N:
	a4 = *I(p.Add(a, v(u(d))+408))
	*I(p.Add(a, v(u(d))+408)) = a4 + s
	goto j
M:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 460, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i) i)(m, d+368, X, s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto j
	}
	a8 = m.G1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+496)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = a9
	Fn60820(m, D, 408051, c+16)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		goto c
	}
a:
	return 0
C:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 272, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	bf = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 312, 4)))
	if Z != 0 {
		goto O
	}
	ae = 0
P:
	ck = *J(p.Add(a, v(u(g))+16))
	af = bd + ae + 92
	aR = base.I64_extend_i32_u(af)
	if v(ck) < v(aR) {
		goto Q
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	ag = bo
R:
	L = ag + 24
	goto D
O:
	bg = *I(p.Add(a, v(u(d))+64))
	t = bg
	aa = Z * 12
	ab = 0
S:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = be + bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4)))
	switch bi + -1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
		r = 0
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 4))) = r
	ac = r + ab
	ad = aa + -12
	if ad != 0 {
		t = t + 12
		aa = ad
		ab = ac
		goto S
	}
	ae = ac
	goto P
W:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	r = bn
	goto d
V:
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	r = bl | bm<<16
	goto d
U:
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	r = bk
	goto d
T:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	r = bj
	goto d
Q:
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 18527732, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	K = Fn52207(m, bp, bq, af, 192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+56)) = K
	if K == 0 {
		goto c
	}
	*J(p.Add(a, v(u(g))+16)) = aR
	ag = K
	goto R
E:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 424, 4)))
	E = bt
	f = bs
	aj = ai
	ak = 0
X:
	al = E + 2
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	switch bu + -4 {
	case 0:
		goto Y
	default:
	case 4:
		goto Z
	}
	ao = x
	N = f
aa:
	if N != 0 {
		goto ab
	}
	ap = 9359917
ac:
	aq = ap
	ar = ao
ad:
	as = Fn66510(m, ak, aq, ar)
	a = m.M
	bD = i(*H(p.Add(a, u(al))))
	at = aj + -1
	if at != 0 {
		E = E + 32
		f = f + bD
		aj = at
		ak = as
		goto X
	}
	au = as
	goto F
Z:
	if u(x) < 257 {
		goto ae
	}
	am = 2
af:
	if 256 < u(x) {
		goto ag
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	an = bB
ah:
	aq = f + am
	ar = an
	goto ad
Y:
	switch x + -9 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	default:
		y = 0
	}
e:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(f+x+-8)), 0, 4)))
	ao = y
	N = bA
	goto aa
al:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = bz
	goto e
ak:
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	y = bx | by<<16
	goto e
aj:
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	y = bw
	goto e
ai:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	y = bv
	goto e
ae:
	am = 1
	goto af
ag:
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	an = bC
	goto ah
ab:
	ap = N
	goto ac
L:
	cm = *J(p.Add(a, v(u(l0))+904))
	aU = cm + aT
	*J(p.Add(a, v(u(l0))+904)) = aU
	aB = *I(p.Add(a, u(d)))
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 80, 8)))
	*J(p.Add(a, v(u(aB))+80)) = cn + 1
	aC = *I(p.Add(a, v(u(c))+104))
	if aC != 0 {
		O = aC
		aS = aU
		goto G
	}
	goto f
H:
	ay = aw
	goto I
J:
	P = az
	goto K
t:
	if !(65535 < u(e)) {
		*H(p.Add(a, v(u(c))+93)) = h(e)
		bL = 254
		*B(p.Add(a, v(u(c))+92)) = b(bL)
		k = 3
		l = c + 95
		goto g
	}
	aE = 255
	*B(p.Add(a, v(u(c))+92)) = b(aE)
	if aD&aE == 1 {
		*B(p.Add(a, v(u(c))+93)) = b(e)
		bM = i(u(e) >> 16)
		*B(p.Add(a, v(u(c))+95)) = b(bM)
		bN = i(u(e) >> 8)
		*B(p.Add(a, v(u(c))+94)) = b(bN)
		k = 4
		l = c + 96
		goto g
	}
	*I(p.Add(a, v(u(c))+93)) = e
	k = 5
	l = c + 97
	goto g
v:
	if !(65535 < u(n)) {
		bP = 254
		*B(p.Add(a, base.MemoryEA(m, v(u(c+92+k)), 0, 1))) = b(bP)
		*H(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 2))) = h(n)
		F = 3
		goto h
	}
	aF = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(c+92+k)), 0, 1))) = b(aF)
	if aD&aF == 1 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(n)
		bQ = i(u(n) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))) = b(bQ)
		bR = i(u(n) >> 8)
		*B(p.Add(a, v(u(l))+2)) = b(bR)
		F = 4
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 4))) = n
	F = 5
	goto h
k:
	b3 = m.G1
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+496)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = b4
	Fn60820(m, D, 408051, c+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto c
w:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 460, 4)))
	bV = m.T0[bU].(func(*base.Module, i, i, i) i)(m, aG, c+92, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto k
	}
	bX = *I(p.Add(a, v(u(d))+408))
	Q = bX
	goto y
z:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 460, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, i, i) i)(m, aG, aJ, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto B
	}
	goto k
p:
	aP = T + -1
	aV = 10
	aW = base.I64_div_u_s(C, aV)
	cb = base.I32_wrap_i64(C-aW*aV) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(cb)
	U = aP
	aX = aW
	goto q
}
func Fn61017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a5, c, a6, a7, a8, e, x, q, y, z, A, aa, C, a9, ba, E i
	var ab, bb, d, F, bc, bd, be, bf, bg, ac, bh, bi, bj, bk, bl, bm i
	var bn, bo, ad, ae, bp, bq, br, bs, bt, bu, r, af, ag, ah, bv, bw i
	var s, ai, aj, ak, bx, by, al, bz, bA, am, an, bB, bC, bD, bE, bF i
	var bG, bH, t, ao, ap, aq, bI, bJ, bK, bL, ar, bM, G, bN, w, as i
	var K, at, bO, L, au, N, bP, bQ, bR, bS, O, bT, P, av, Q, aw i
	var bU, R, ax, T, bV, bW, bX, bY, bZ, b0, b1, U, b2, b3, b4, ay i
	var b5, az, b6, b7, V, W, b8, b9, ca, cb, l, cc, cd, ce i
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, aJ, aK, aL, aM, aN j
	var X, n, aO, aP, aQ, Y, aR, aS, k, aT, aU, aV, aW, aX, aY, aZ j
	var o, a0, a1, a2, Z, a3, a4 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, a9, be, bh, bk, bn, bp, bt, bv, bx, bB, bG, bI, bK, bR, bX
	_, _, _, _, _ = bZ, b3, b8, ca, cd
	a5 = m.G0
	c = a5 - 256
	m.G0 = c
	a6 = Fn9391(m, 1500681, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if a8&255 == 0 {
		goto d
	}
	x = l1
	y = l2
	A = 0
	C = l1 + 20
	e = x
	q = y
	z = A
	aa = C
f:
	if z == 0 {
		goto g
	}
	a9 = Fn9415(m, 45, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if E&16 == 0 {
		d = q
		goto h
	}
	ab = q + 1
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bb == 0 {
		goto i
	}
	d = ab
h:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 2))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	switch bc + -1 {
	case 0, 6:
		goto e
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14, 15, 16, 17:
		goto v
	case 18:
		goto w
	default:
		l = d
	}
c:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))))
	if cc == 0 {
		goto d
	}
	if u(l) < u(l2+l3) {
		x = e + 28
		y = l
		A = z + 1
		C = e + 48
		e = x
		q = y
		z = A
		aa = C
		goto f
	}
d:
	cd = Fn9391(m, 9340469, l0)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		m.G0 = c + 256
		return
	}
a:
	return
b:
	l = d + F
	goto c
i:
	ca = Fn9405(m, 878768, 4, 1, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	l = ab
	goto c
v:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if az == 255 {
		goto x
	}
	V = az
	W = d + 1
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = W
	*I(p.Add(a, v(u(c))+208)) = V
	b8 = Fn9386(m, l0, 172435, c+208)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	l = W + V
	goto c
w:
	bZ = Fn9391(m, 40081, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = i(*H(p.Add(a, v(u(e))+16)))
	if b1 == 0 {
		goto b
	}
	U = 0
z:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = b2
	b3 = Fn9386(m, l0, 39984, c+192)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ay = U + 1
	b5 = i(*H(p.Add(a, v(u(e))+16)))
	if u(ay) < u(b5) {
		U = ay
		goto z
	}
	goto b
r:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aT = 56
	aU = 65280
	aV = 40
	aW = 16711680
	aX = 24
	aY = 4278190080
	aZ = 8
	o = k<<(uint(aT)%64) | k&aU<<(uint(aV)%64) | (k&aW<<(uint(aX)%64) | k&aY<<(uint(aZ)%64)) | (j(v(k)>>(uint(aZ)%64))&aY | j(v(k)>>(uint(aX)%64))&aW | (j(v(k)>>(uint(aV)%64))&aU | j(v(k)>>(uint(aT)%64))))
	O = c + 224
	bT = m.G0
	P = bT - 16
	m.G0 = P
	if !(-1 < o) {
	}
	av = Fn65655(m, P+15, o)
	a = m.M
	Q = O + av
	if av&1 != 0 {
		goto A
	}
	R = Q
	a2 = o
B:
	if u(R) <= u(O) {
		goto C
	}
	ax = R
	Z = a2
D:
	T = ax + -2
	a3 = 100
	a4 = base.I64_div_u_s(Z, a3)
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(Z-a4*a3)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))) = h(bV)
	if u(O) < u(T) {
		ax = T
		Z = a4
		goto D
	}
C:
	bW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bW)
	m.G0 = P + 16
	bX = Fn9391(m, c+224, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
q:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	X = g<<(uint(aH)%64) | g&aI<<(uint(aJ)%64) | (g&aK<<(uint(aL)%64) | g&aM<<(uint(aN)%64)) | (j(v(g)>>(uint(aN)%64))&aM | j(v(g)>>(uint(aL)%64))&aK | (j(v(g)>>(uint(aJ)%64))&aI | j(v(g)>>(uint(aH)%64))))
	ar = c + 224
	bM = m.G0
	G = bM - 16
	m.G0 = G
	if -1 < X {
		n = X
		w = ar
		goto E
	}
	bN = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bN)
	n = 0 - X
	w = c + 225
E:
	as = Fn65655(m, G+15, n)
	a = m.M
	K = w + as
	if as&1 != 0 {
		goto F
	}
	L = K
	aQ = n
G:
	if u(L) <= u(w) {
		goto H
	}
	au = L
	Y = aQ
I:
	N = au + -2
	aR = 100
	aS = base.I64_div_u_s(Y, aR)
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(Y-aS*aR)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))) = h(bP)
	if u(w) < u(N) {
		au = N
		Y = aS
		goto I
	}
H:
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(bQ)
	m.G0 = G + 16
	bR = Fn9391(m, c+224, l0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
n:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = f<<(uint(aA)%64) | f&aB<<(uint(aC)%64) | (f&aD<<(uint(aE)%64) | f&aF<<(uint(aG)%64)) | (j(v(f)>>(uint(aG)%64))&aF | j(v(f)>>(uint(aE)%64))&aD | (j(v(f)>>(uint(aC)%64))&aB | j(v(f)>>(uint(aA)%64))))
	bK = Fn9386(m, l0, 356818, c+176)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ao = 24
	ap = 65280
	aq = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = base.F64_promote_f32(base.F32_reinterpret_i32(t<<(uint(ao)%32) | t&ap<<(uint(aq)%32) | (i(u(t)>>(uint(aq)%32))&ap | i(u(t)>>(uint(ao)%32)))))
	bI = Fn9386(m, l0, 356818, c+160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
t:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bF = i(*B(p.Add(a, u(d))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = bD<<8 | bE | bF<<16
	bG = Fn9386(m, l0, 50283, c+144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
s:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bA = i(*B(p.Add(a, v(u(d))+1)))
	am = al&255<<16 | bz | bA<<8
	if al < 0 {
		goto J
	}
	an = am
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = an
	bB = Fn9386(m, l0, 452372, c+128)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
p:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = 24
	aj = 65280
	ak = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = s<<(uint(ai)%32) | s&aj<<(uint(ak)%32) | (i(u(s)>>(uint(ak)%32))&aj | i(u(s)>>(uint(ai)%32)))
	bx = Fn9386(m, l0, 50283, c+112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = 24
	ag = 65280
	ah = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = r<<(uint(af)%32) | r&ag<<(uint(ah)%32) | (i(u(r)>>(uint(ah)%32))&ag | i(u(r)>>(uint(af)%32)))
	bv = Fn9386(m, l0, 452372, c+96)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
o:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = br<<8 | bs
	bt = Fn9386(m, l0, 53951, c+80)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
k:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	ae = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = base.I32_extend16_s(ad<<(uint(ae)%32) | i(u(ad)>>(uint(ae)%32)))
	bp = Fn9386(m, l0, 497770, c+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
u:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bm
	bn = Fn9386(m, l0, 497770, c+48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
e:
	if E&1 == 0 {
		goto L
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = bg
	ac = d + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = ac
	bh = Fn9386(m, l0, 172435, c+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = i(*B(p.Add(a, u(d))))
	l = ac + bj
	goto c
j:
	if E&1 != 0 {
		goto e
	}
	if F != 1 {
		goto e
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bd
	be = Fn9386(m, l0, 497770, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	l = d + 1
	goto c
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = d
	*I(p.Add(a, v(u(c))+16)) = F
	bk = Fn9386(m, l0, 172435, c+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
J:
	an = am | -16777216
	goto K
F:
	at = K + -1
	aO = 10
	aP = base.I64_div_u_s(n, aO)
	bO = base.I32_wrap_i64(n-aP*aO) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bO)
	L = at
	aQ = aP
	goto G
A:
	aw = Q + -1
	a0 = 10
	a1 = base.I64_div_u_s(o, a0)
	bU = base.I32_wrap_i64(o-a1*a0) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(bU)
	R = aw
	a2 = a1
	goto B
x:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	V = b6<<8 | b7
	W = d + 3
	goto y
}
