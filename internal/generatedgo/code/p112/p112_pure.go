package p112

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p111"
	"sync/atomic"
	p "unsafe"
)

func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var ai, a1, c, aj, a2, ak, a3, a4, S, a5, a6, y, a7, a8, z, a9 i
	var ba, h, bb, bc, k, al, am, an, ao, T, U, V, W, q, s, d i
	var e, t, X, A, ap, f, w, l, F, aq, bd, be, bf, ar, as, at i
	var G, au, H, bg, C, K, bh, bi, Y, av, aw, ax, ay, L, bj, bk i
	var N, az, bl, aA, aB, aC, Z, aa, bm, ab, bn, aD, aE, aF, ac, ad i
	var bo, ae, aG, n, O, aH, aI, bp, aJ, bq, aK, aL, aM, g, af, br i
	var bs, ag, aN, aO, aP, bt, P, bu, bv, aQ, aR, aS, aT, bw, bx, Q i
	var by, bz, aU, bA, bB, D, aV, bC, bD, aW, bE, r, bF, E, bG, bH i
	var R, aX, bI, bJ, bK, bL, bM, bN, bO, bP, aY, bQ, bR, bS, bT, ah i
	var bU, bV, bW, o, bX, x i
	var aZ, a0, bY, bZ j
	_, _ = bg, bp
	ai = 0
	a1 = m.G0
	c = a1 - 688
	m.G0 = c
	if 1048575 < u(l6) {
		x = ai
		goto c
	}
	aj = Fn2816(m, l0, 1047563)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
	ak = c + 472
	base.MemoryFill(m, c+488, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8))) = 1167088121787636990
	*J(p.Add(a, u(ak))) = -1167088121787636991
	W = 3474
	q = 3475
	s = 16
	d = 64
	e = 8
	t = 48
e:
	X = l8 + t + 11
	if l9 != 0 {
		goto k
	}
	A = 13
l:
	if l9 == 0 {
		goto m
	}
	f = base.I32_ctz(d)
	w = 2
n:
	l = A + l5
	if l9 != 0 {
		ar = l
		goto f
	}
	if d == 0 {
		goto o
	}
	base.MemoryFill(m, c+320, i(0), d)
o:
	if u(l8) <= 128 {
		goto p
	}
	x = 0
c:
	m.G0 = c + 688
	return x
j:
	a3 = Fn2816(m, l0, 1072115)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto q
	}
	S = c + 472
	base.MemoryFill(m, c+492, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4))) = -1009589776
	*J(p.Add(a, v(u(S))+8)) = 1167088121787636990
	*J(p.Add(a, u(S))) = -1167088121787636991
	T = 3476
	U = 3477
	V = 20
g:
	W = T
	q = U
	s = V
	d = 64
	e = 8
	t = 40
	goto e
a:
	return 0
q:
	a5 = Fn2816(m, l0, 1055785)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		y = c + 472
		base.MemoryFill(m, c+504, i(0), i(76))
		*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = 28
		*J(p.Add(a, v(u(y))+24)) = -4685344894838272089
		*J(p.Add(a, v(u(y))+16)) = 7518782744944446257
		*J(p.Add(a, v(u(y))+8)) = -644479594506691305
		*J(p.Add(a, u(y))) = 3926247204440088280
		T = 3478
		U = 3479
		V = 28
		goto g
	}
	a7 = Fn2816(m, l0, 1045207)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		z = c + 472
		base.MemoryFill(m, c+504, i(0), i(76))
		*I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4))) = 32
		*J(p.Add(a, v(u(z))+24)) = 6620516960021240235
		*J(p.Add(a, v(u(z))+16)) = -7276294671082564993
		*J(p.Add(a, v(u(z))+8)) = -6534734903820487822
		*J(p.Add(a, u(z))) = -4942790177982912921
		T = 3478
		U = 3479
		V = 32
		goto g
	}
	a9 = Fn2816(m, l0, 1053960)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto r
	}
	h = c + 472
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = 5167115440072839076
	*J(p.Add(a, v(u(h))+48)) = -2662702644619276377
	*J(p.Add(a, v(u(h))+40)) = -8163818279084223215
	*J(p.Add(a, v(u(h))+32)) = 7436329637833083697
	*J(p.Add(a, v(u(h))+24)) = 1526699215303891257
	*J(p.Add(a, v(u(h))+16)) = -7973340178411365097
	*J(p.Add(a, v(u(h))+8)) = 7105036623409894663
	*J(p.Add(a, u(h))) = -3766243637369397544
	aZ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 208, 8))) = 206158430208
	*J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8))) = aZ
	am = 3480
	an = 3481
	ao = 48
s:
	W = am
	q = an
	s = ao
	d = 128
	e = 16
	t = 40
	goto e
r:
	bb = Fn2816(m, l0, 1067515)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		k = c + 472
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8))) = 6620516959819538809
		*J(p.Add(a, v(u(k))+48)) = 2270897969802886507
		*J(p.Add(a, v(u(k))+40)) = -7276294671716946913
		*J(p.Add(a, v(u(k))+32)) = 5840696475078001361
		*J(p.Add(a, v(u(k))+24)) = -6534734903238641935
		*J(p.Add(a, v(u(k))+16)) = 4354685564936845355
		*J(p.Add(a, v(u(k))+8)) = -4942790177534073029
		*J(p.Add(a, u(k))) = 7640891576956012808
		a0 = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = a0
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 8))) = 274877906944
		*J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8))) = a0
		am = 3480
		an = 3481
		ao = 64
		goto s
	}
	if l2 == 0 {
		x = ai
		goto c
	}
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = al
	x = al
	goto c
k:
	A = X
	goto l
m:
	ap = base.I32_ctz(d)
	f = ap
	w = i(u(d+s+255)>>(uint(ap)%32)) + 1
	goto n
f:
	as = d + -1
	at = A + l6
	G = i(u(as+e-s+at) >> (uint(f) % 32))
	au = G - w
	H = 0
	bg = base.B2i32(u(w+base.B2i32(l9 != H)) < u(G))
	if u(w+base.B2i32(l9 != H)) < u(G) {
		goto t
	}
	C = H
u:
	K = ar << 3
	bh = i(u(K) >> 8)
	bi = i(u(K) >> 16)
	if aj != 0 {
		goto v
	}
	Y = e + -4
	if Y == 0 {
		goto w
	}
	base.MemoryFill(m, c+448, i(0), Y)
w:
	av = Y
	aw = -1
	ax = -2
	ay = -3
x:
	L = c + 448
	bj = i(u(K) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(L+av)), 0, 1))) = b(bj)
	*B(p.Add(a, base.MemoryEA(m, v(u(L+(e+ax))), 0, 1))) = b(bh)
	*B(p.Add(a, base.MemoryEA(m, v(u(L+(e+ay))), 0, 1))) = b(bi)
	*B(p.Add(a, base.MemoryEA(m, v(u(L+(e+aw))), 0, 1))) = b(K)
	if C == 0 {
		goto d
	}
	if l9 == 0 {
		goto y
	}
	if u(X) <= u(d) {
		x = 0
		goto c
	}
	m.T0[q].(func(*base.Module, i, i))(m, c+472, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	N = X - d
	if N == 0 {
		goto z
	}
	base.MemoryCopy(m, c+192, l3+d, N)
z:
	az = d - N
	if az == 0 {
		goto A
	}
	base.MemoryCopy(m, c+192+N, l4, az)
A:
	m.T0[q].(func(*base.Module, i, i))(m, c+472, c+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aA = i(u(C)>>(uint(f)%32)) + -1
	aB = 1
	if u(aB) < u(aA) {
		goto B
	}
	aC = aB
C:
	Z = d<<1 - t - l8 + l4 + -11
	aa = aC + -1
D:
	if aa == 0 {
		goto d
	}
	m.T0[q].(func(*base.Module, i, i))(m, c+472, Z)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Z = Z + d
	aa = aa + -1
	goto D
p:
	if l8 == 0 {
		goto E
	}
	base.MemoryCopy(m, c+320, l7, l8)
E:
	F = 0
F:
	if d != F {
		aq = c + 320 + F
		bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
		be = bd ^ 54
		*B(p.Add(a, u(aq))) = b(be)
		F = F + 1
		goto F
	}
	m.T0[q].(func(*base.Module, i, i))(m, c+472, c+320)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = l + d
	goto f
t:
	C = au * d
	goto u
v:
	if e == 0 {
		goto G
	}
	base.MemoryFill(m, c+448, i(0), e)
G:
	av = e + -5
	aw = -8
	ax = -7
	ay = -6
	goto x
d:
	if u(w+base.B2i32(l9 != H)) < u(G) {
		goto H
	}
	ae = 0
I:
	base.MemoryFill(m, c+128, i(0), i(64))
	aG = l & as
	n = ae
	O = C
J:
	if u(ae+w) < u(n) {
		goto K
	}
	aH = 0
	aI = -1
	bp = base.B2i32(n == i(u(l+e)>>(uint(f)%32)))
	if n == i(u(l+e)>>(uint(f)%32)) {
		goto L
	}
	aJ = aI
M:
	bq = base.B2i32(n == i(u(l)>>(uint(f)%32)))
	if n == i(u(l)>>(uint(f)%32)) {
		goto N
	}
	aK = aJ
O:
	if n == i(u(l+e)>>(uint(f)%32)) {
		goto P
	}
	aL = 0
Q:
	aM = aL & 255
	g = aH
R:
	af = O + g
	if d == g {
		goto S
	}
	if u(A) <= u(af) {
		goto T
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+O+g)), 0, 1))))
	ag = br
h:
	aN = 0
	aO = 255
	aP = (aN - bq&base.B2i32(u(aG) <= u(g))) & aO
	bt = m.G0
	P = bt - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = aP
	bu = *I(p.Add(a, v(u(P))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = aP ^ -1
	bv = *I(p.Add(a, v(u(P))+12))
	aQ = bv&(ag&aO) | bu&128
	if u(aG) < u(g) {
		goto U
	}
	aR = aQ
V:
	if n == i(u(l)>>(uint(f)%32)) {
		goto W
	}
	aS = aQ
X:
	aT = aS & aK
	if u(g) < u(d-e) {
		aU = aT
		goto Y
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+448+(e-d)+g)), 0, 1))))
	bx = m.G0
	Q = bx - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4))) = aM
	by = *I(p.Add(a, v(u(Q))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = aM ^ -1
	bz = *I(p.Add(a, v(u(Q))+12))
	aU = bz&aT | by&bw
Y:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(aU)
	g = g + 1
	goto R
y:
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 197, 8))) = bZ
	ab = d + -13
	if ab == 0 {
		goto Z
	}
	base.MemoryCopy(m, c+192|13, l4, ab)
Z:
	m.T0[q].(func(*base.Module, i, i))(m, c+472, c+192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aD = i(u(C) >> (uint(f) % 32))
	aE = 1
	if u(aE) < u(aD) {
		goto aa
	}
	aF = aE
ab:
	ac = l4 + ab
	ad = aF + -1
ac:
	if ad == 0 {
		goto d
	}
	m.T0[q].(func(*base.Module, i, i))(m, c+472, ac)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ac = ac + d
	ad = ad + -1
	goto ac
B:
	aC = aA
	goto C
aa:
	aF = aD
	goto ab
H:
	ae = au
	goto I
K:
	r = Fn2607(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if r != 0 {
		goto ad
	}
	o = 0
b:
	Fn2608(m, r)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	x = o
	goto c
L:
	aJ = aH
	goto M
N:
	aK = aI
	goto O
P:
	aL = -1
	goto Q
S:
	m.T0[q].(func(*base.Module, i, i))(m, c+472, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.T0[W].(func(*base.Module, i, i))(m, c+472, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	D = 0
ae:
	if s == D {
		goto af
	}
	aV = c + 128 + D
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 1))))
	if n == i(u(l+e)>>(uint(f)%32)) {
		goto ag
	}
	aW = 0
ah:
	bE = bC | aW
	*B(p.Add(a, u(aV))) = b(bE)
	D = D + 1
	goto ae
T:
	if u(at) <= u(af) {
		ag = 0
		goto h
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4-A+O+g)), 0, 1))))
	ag = bs
	goto h
U:
	aR = aN
	goto V
W:
	aS = aR
	goto X
af:
	n = n + 1
	O = af
	goto J
ag:
	aW = bD
	goto ah
ad:
	E = 0
	bG = Fn2614(m, r, l0, E)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG < 1 {
		o = E
		goto b
	}
	if l9 != 0 {
		goto ai
	}
	R = 0
aj:
	if d == R {
		goto ak
	}
	aX = c + 320 + R
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	bJ = bI ^ 106
	*B(p.Add(a, u(aX))) = b(bJ)
	R = R + 1
	goto aj
i:
	ah = 1
	bU = Fn2616(m, r, l1, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if l2 == 0 {
		o = ah
		goto b
	}
	if bU == 0 {
		o = ah
		goto b
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bW
	o = ah
	goto b
ak:
	aY = 0
	bQ = Fn2615(m, r, c+320, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ < 1 {
		o = aY
		goto b
	}
	bS = Fn2615(m, r, c+128, s)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS < 1 {
		o = aY
		goto b
	}
	goto i
ai:
	if t == 0 {
		goto al
	}
	base.MemoryFill(m, c+320, i(92), t)
al:
	bK = Fn2615(m, r, l7, l8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK < 1 {
		o = E
		goto b
	}
	bM = Fn2615(m, r, c+320, t)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM < 1 {
		o = E
		goto b
	}
	bO = Fn2615(m, r, c+128, s)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 1 <= bO {
		goto i
	}
	o = E
	goto b
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var kC, ab, aw, f, ax, ay, r, az, aA, c, bD, ac, aB, eR, aC, eS i
	var eT, eU, eV, aD, eW, eX, eY, eZ, e0, C, e1, e2, e3, e4, e5, e6 i
	var e7, e8, bE, e9, bF, bG, bH, bI, bJ, bK, aE, fa, fb, fc, fd, fe i
	var bL, bM, aF, bN, aG, ff, fg, fh, o, bO, E, fi, fj, fk, fl, bP i
	var ad, fm, aH, bQ, bR, bS, fn, bT, bU, bV, fo, fp, bW, ae, fq, aI i
	var bX, fr, bY, aJ, fs, aK, bZ, b0, b1, ft, b2, b3, b4, fu, fv, b5 i
	var af, fw, aL, b6, fx, fy, ag, b7, b8, fz, fA, fB, b9, fC, fD, fE i
	var aM, l, aN, fF, fG, fH, ca, cb, cc, cd, fI, ce, fJ, fK, h, fL i
	var fM, fN, x, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, ah i
	var f0, F, f1, cf, y, f2, cg, aO, ch, ci, f3, ai, f4, aP, cj, ck i
	var f5, G, f6, cl, q, f7, cm, H, kD, aQ, cn, f8, aR, aS, J, aT i
	var K, f9, ga, gb, co, gc, aj, gd, ak, ge, gf, gg, gh, gi, gj, gk i
	var gl, gm, gn, gp, aU, gq, al, gr, L, aV, gs, gt, cp, gu, am, N i
	var O, cq, P, gv, gw, cr, gx, gy, gz, kE, gA, gB, kF, cs, gC, an i
	var ct, gD, kG, cu, gE, gF, Q, gG, cv, aW, aX, k, kH, cw, gH, aY i
	var gI, gJ, gK, gL, aZ, gM, gN, gO, gP, gQ, R, gR, gS, gT, gU, gV i
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, cx, ao, cy, cz, cA, cB, cC i
	var a0, g5, g6, g7, g8, g9, ha, hb, a1, z, e, cD, hc, a2, hd, he i
	var hf, hg, a3, hh, hi, hj, hk, hl, S, hm, hn, ho, hp, hq, hr, hs i
	var ht, hu, hv, hw, hx, hy, cE, ap, cF, cG, cH, cI, cJ, a4, hz, hA i
	var hB, hC, hD, hE, hF, a5, T i
	var hG, hH, cK, cL, hI, hJ, cM, cN, hK, cO, cP, hL, kI, hM, cQ, cR d
	var hN, hO, cS, cT, hP, a6, cU, hQ, hR, cV, cW, hS, a7, cX, hT, hU d
	var cY, cZ, hV, hW, c0, c1, hX, hY, c2, c3, hZ, c4, c5, h0, kJ, h1 d
	var c6, c7, h2, aq, a8, c8, a9, h3, c9, da, h4, ba, db, h5, h6, dc d
	var h7, h8, h9, dd, ia, ib, ic, kK, kL, id, de, ie, df, kM, kN, ig d
	var ar, ih, kO, kP, ii, ij, dg, kQ, kR, ik, il, kS, kT, kU, kV, im d
	var dh, in, di, io, U, dj, ip, iq, dk, dl, ir, kW, is, dm, it, kX d
	var iu, dn, do, iv, iw, dp, dq, ix, kY, iy, dr, iz, kZ, iA, ds, dt d
	var iB, iC, du, dv, iD, k0, iE, dw, iF, bb, k1, bc, dx, bd, iG, be d
	var dy, dz, iH, k2, dA, iI, iJ, dB, dC, iK, k3, iL, dD, iM, k4, iN d
	var k5, s, k6, k7, k8, k9, la, lb, iO, iP, iQ, iR, lc, g, ld, le d
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu d
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, iS d
	var iT, dE, dF, iU, iV, dG, dH, iW, dI, dJ, iX, lK, iY, dK, dL, iZ d
	var i0, dM, dN, i1, bf, dO, i2, i3, dP, dQ, i4, bg, dR, i5, i6, dS d
	var dT, i7, i8, dU, dV, i9, ja, dW, dX, jb, dY, dZ, jc, lL, jd, d0 d
	var d1, je, as, bh, d2, bi, jf, d3, d4, jg, bj, d5, jh, ji, bk, d6 d
	var d7, bl, jj, bm, d8, jk, jl, d9, jm, jn, jo, jp, jq, ea, eb, jr d
	var js, ec, ed, jt, ee, ef, ju, lM, jv, eg, eh, jw, jx, ei, ej, jy d
	var bn, ek, jz, jA, el, em, jB, bo, en, jC, jD, eo, ep, jE, jF, eq d
	var er, jG, jH, es, et, jI, eu, ev, jJ, lN, jK, ew, ex, jL, at, bp d
	var ey, bq, jM, ez, eA, jN, br, eB, jO, jP, bs, eC, eD, bt, jQ, bu d
	var eE, jR, jS, eF, jT, jU, jV d
	var jW, eG, eH, jX, jY, V, jZ, j0, au, j1, j2, W, j3, j4, av, bv j
	var bw, j5, bx, by, n, t, j6, j7, j8, j9, ka, kb, kc, X, kd, eI j
	var eJ, ke, kf, eK, kg, kh, ki, eL, kj, w, kk, kl, km, kn, ko, Y j
	var kp, eM, eN, kq, kr, eO, ks, kt, ku, Z, bz, bA, kv, bB, bC, A j
	var aa, eP, kw, kx, ky, kz, eQ, kA, kB j
	_ = kE
	kC = m.G0
	ab = kC - 16
	m.G0 = ab
	aw = l0
	f = l1
	ax = l2
	ay = l3
f:
	r = f + -8
	az = f + -24
	aA = f + -16
	c = aw
	bD = ax
	ac = ay
E:
	aB = (f - c) >> 3
	switch aB {
	case 0, 1:
		goto a
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	default:
	}
	if 23 < aB {
		goto J
	}
	bE = c + 8
	e9 = base.B2i32(c == f) | base.B2i32(bE == f)
	if ac&1 == 0 {
		goto K
	}
	if e9 != 0 {
		goto a
	}
	bG = 0
	bI = c
	bK = bE
	bF = bG
	bH = bI
	bJ = bK
L:
	dc = *D(p.Add(a, base.MemoryEA(m, v(u(bH)), 8, 8)))
	h7 = *D(p.Add(a, u(bH)))
	if base.F64_lt(dc, h7) == 0 {
		goto M
	}
	aE = bF
	h8 = h7
N:
	*D(p.Add(a, base.MemoryEA(m, v(u(c+aE+8)), 0, 8))) = h8
	if aE != 0 {
		goto O
	}
	fc = c
P:
	*D(p.Add(a, base.MemoryEA(m, v(u(fc)), 0, 8))) = dc
M:
	fd = 8
	fe = bJ + fd
	if fe == f {
		goto a
	}
	bG = bF + fd
	bI = bJ
	bK = fe
	bF = bG
	bH = bI
	bJ = bK
	goto L
Q:
	m.G0 = ab + 16
	return
a:
	goto Q
R:
	f5 = ab + 4
	g = *D(p.Add(a, u(c)))
	ld = *D(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
	if base.F64_lt(g, ld) != 0 {
		goto S
	}
	G = c + 8
T:
	if u(f) <= u(G) {
		q = G
		goto l
	}
	le = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if base.F64_lt(g, le) == 0 {
		G = G + 8
		goto T
	}
	q = G
l:
	if u(f) <= u(q) {
		H = f
		goto U
	}
	f7 = f
V:
	cm = f7 + -8
	lg = *D(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 8)))
	if base.F64_lt(g, lg) != 0 {
		f7 = cm
		goto V
	}
	H = cm
U:
	kD = base.B2i32(u(H) <= u(q))
	if u(H) <= u(q) {
		aQ = q
		goto W
	}
	lh = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	li = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*D(p.Add(a, u(q))) = li
	*D(p.Add(a, u(H))) = lh
	aQ = q + 8
W:
	cn = H + -8
	f8 = cn - aQ
	if f8 < 1009 {
		goto X
	}
	jW = 0
	aR = aQ
	aS = cn
	eG = jW
	eH = jW
Y:
	if eH != 0 {
		au = eH
		goto Z
	}
	jX = 0
	J = aR
	jY = jX
	V = jX
aa:
	lj = *D(p.Add(a, base.MemoryEA(m, v(u(J+24)), 0, 8)))
	aT = 1
	lk = *D(p.Add(a, base.MemoryEA(m, v(u(J+16)), 0, 8)))
	ll = *D(p.Add(a, base.MemoryEA(m, v(u(J+8)), 0, 8)))
	lm = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 8)))
	jZ = base.I64_extend_i32_u(base.F64_lt(lj, g)^aT)<<(uint(V+3)%64) | (base.I64_extend_i32_u(base.F64_lt(lk, g)^aT)<<(uint(V+2)%64) | (base.I64_extend_i32_u(base.F64_lt(ll, g)^aT)<<(uint(V+1)%64) | (base.I64_extend_i32_u(base.F64_lt(lm, g)^aT)<<(uint(V)%64) | jY)))
	j0 = V + 4
	if j0 != 64 {
		J = J + 32
		jY = jZ
		V = j0
		goto aa
	}
	au = jZ
Z:
	if eG != 0 {
		av = eG
		goto ab
	}
	j1 = 0
	K = aS
	j2 = j1
	W = j1
ac:
	ln = *D(p.Add(a, base.MemoryEA(m, v(u(K+-24)), 0, 8)))
	lo = *D(p.Add(a, base.MemoryEA(m, v(u(K+-16)), 0, 8)))
	lp = *D(p.Add(a, base.MemoryEA(m, v(u(K+-8)), 0, 8)))
	lq = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	j3 = base.I64_extend_i32_u(base.F64_lt(ln, g))<<(uint(W+3)%64) | (base.I64_extend_i32_u(base.F64_lt(lo, g))<<(uint(W+2)%64) | (base.I64_extend_i32_u(base.F64_lt(lp, g))<<(uint(W+1)%64) | (base.I64_extend_i32_u(base.F64_lt(lq, g))<<(uint(W)%64) | j2)))
	j4 = W + 4
	if j4 != 64 {
		K = K + -32
		j2 = j3
		W = j4
		goto ac
	}
	av = j3
ab:
	if au == 0 {
		n = av
		t = au
		goto g
	}
	if av == 0 {
		n = av
		t = au
		goto g
	}
	bv = av
	bw = au
ad:
	f9 = 3
	ga = aR + base.I32_wrap_i64(base.I64_ctz(bw))<<(uint(f9)%32)
	lr = *D(p.Add(a, base.MemoryEA(m, v(u(ga)), 0, 8)))
	gb = aS - base.I32_wrap_i64(base.I64_ctz(bv))<<(uint(f9)%32)
	ls = *D(p.Add(a, base.MemoryEA(m, v(u(gb)), 0, 8)))
	*D(p.Add(a, u(ga))) = ls
	*D(p.Add(a, u(gb))) = lr
	j5 = -1
	bx = (bw + j5) & bw
	by = (bv + j5) & bv
	if by == 0 {
		n = by
		t = bx
		goto g
	}
	if bx != 0 {
		bv = by
		bw = bx
		goto ad
	}
	n = by
	t = bx
g:
	co = base.B2i32(n == 0)
	if n == 0 {
		goto ae
	}
	gc = 0
af:
	aj = aS + gc
	if t == 0 {
		goto ag
	}
	gd = 0
ah:
	ak = aR + gd
	ge = aj - ak
	if 1008 < ge {
		aR = ak
		aS = aj
		eG = n
		eH = t
		goto Y
	}
	gf = ge >> 3
	if t|n == 0 {
		gi = gf
		gj = co
		gk = ak
		gl = aj
		j6 = n
		goto m
	}
	gg = gf + -63
	gh = 64
	if t == 0 {
		gp = co
		aU = ak
		gq = aj
		j7 = n
		al = gg
		gr = gh
		goto n
	}
	gu = co
	am = ak
	N = aj
	kj = n
	w = t
	O = gg
	cq = gh
ai:
	if gu == 0 {
		Z = kj
		goto o
	}
	if O < 1 {
		goto aj
	}
	kk = base.I64_extend_i32_u(O)
	kl = kk & 3
	if 4 <= u(O) {
		goto ak
	}
	km = 0
	gw = N
	eN = km
	kq = km
al:
	if kl == 0 {
		Z = eN
		goto o
	}
	cr = gw
	kr = eN
	eO = kq
	ks = kl
am:
	lC = *D(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	kt = base.I64_extend_i32_u(base.F64_lt(lC, g))<<(uint(eO)%64) | kr
	ku = ks + -1
	if ku != 0 {
		cr = cr + -8
		kr = kt
		eO = eO + 1
		ks = ku
		goto am
	}
	Z = kt
o:
	if w == 0 {
		A = Z
		aa = w
		goto h
	}
	if Z == 0 {
		A = Z
		aa = w
		goto h
	}
	bz = Z
	bA = w
an:
	gx = 3
	gy = am + base.I32_wrap_i64(base.I64_ctz(bA))<<(uint(gx)%32)
	lD = *D(p.Add(a, base.MemoryEA(m, v(u(gy)), 0, 8)))
	gz = N - base.I32_wrap_i64(base.I64_ctz(bz))<<(uint(gx)%32)
	lE = *D(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 8)))
	*D(p.Add(a, u(gy))) = lE
	*D(p.Add(a, u(gz))) = lD
	kv = -1
	bB = (bA + kv) & bA
	bC = (bz + kv) & bz
	if bC == 0 {
		A = bC
		aa = bB
		goto h
	}
	if bB != 0 {
		bz = bC
		bA = bB
		goto an
	}
	A = bC
	aa = bB
h:
	kE = base.B2i32(A == 0)
	if A == 0 {
		goto ao
	}
	gA = 0
ap:
	gB = N - gA<<3
	kF = base.B2i32(aa == 0)
	if aa == 0 {
		goto aq
	}
	cs = 0
ar:
	if kF == 0 {
		gE = gB
		gF = cs
		kz = aa
		goto p
	}
	gC = am + cs<<3
	if A == 0 {
		aW = gC
		goto i
	}
	an = gC
	eP = A
as:
	kw = -1
	kx = base.I64_clz(eP)
	ky = eP & (kw<<(uint(kx^63)%64) ^ kw)
	ct = gB + -504 + base.I32_wrap_i64(kx)<<3
	if an == ct {
		goto at
	}
	lF = *D(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8)))
	lG = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*D(p.Add(a, u(ct))) = lG
	*D(p.Add(a, u(an))) = lF
at:
	gD = an + 8
	if base.B2i32(ky == 0) == 0 {
		an = gD
		eP = ky
		goto as
	}
	aW = gD
i:
	aX = aW + -8
	if c == aX {
		goto au
	}
	lJ = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	*D(p.Add(a, u(c))) = lJ
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(f5)), 0, 4))) = aX
	*D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(f5)), 4, 1))) = b(kD)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	kH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 1))))
	if kH != 1 {
		goto q
	}
	cw = 1
	switch (k - c) >> 3 {
	case 0, 1:
		a1 = cw
		goto d
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	default:
	}
	bk = *D(p.Add(a, u(c)))
	d6 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	d7 = *D(p.Add(a, v(u(c))+8))
	gZ = base.F64_lt(d7, d6)
	if gZ != 0 {
		goto az
	}
	bl = d7
aA:
	g0 = base.F64_lt(bl, bk)
	if g0 != 0 {
		goto aB
	}
	jj = bl
aC:
	*D(p.Add(a, v(u(c))+16)) = jj
	if gZ != 0 {
		goto aD
	}
	bm = d6
aE:
	if g0 != 0 {
		goto aF
	}
	d8 = bk
aG:
	g1 = base.F64_lt(d8, bm)
	if g1 != 0 {
		goto aH
	}
	jk = d8
aI:
	*D(p.Add(a, v(u(c))+8)) = jk
	if g1 != 0 {
		goto aJ
	}
	jl = bm
aK:
	*D(p.Add(a, u(c))) = jl
	g2 = c + 24
	if g2 == k {
		a1 = cw
		goto d
	}
	g3 = 16
	cx = c + g3
	cy = g2
	cA = g3
	cC = 0
	g4 = cx
	ao = cy
	cz = cA
	cB = cC
aL:
	d9 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	jm = *D(p.Add(a, base.MemoryEA(m, v(u(g4)), 0, 8)))
	if base.F64_lt(d9, jm) == 0 {
		g9 = cB
		goto r
	}
	a0 = cz
	jn = jm
aM:
	*D(p.Add(a, base.MemoryEA(m, v(u(c+a0+8)), 0, 8))) = jn
	if a0 != 0 {
		goto aN
	}
	g7 = c
aO:
	*D(p.Add(a, base.MemoryEA(m, v(u(g7)), 0, 8))) = d9
	g8 = cB + 1
	if g8 != 8 {
		g9 = g8
		goto r
	}
	z = base.B2i32(ao+8 == k)
b:
	e = k + 8
	cD = 1
	switch (f - e) >> 3 {
	case 0, 1:
		a5 = cD
		goto e
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	case 5:
		goto aS
	default:
	}
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	eC = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	eD = *D(p.Add(a, v(u(e))+8))
	hu = base.F64_lt(eD, eC)
	if hu != 0 {
		goto aT
	}
	bt = eD
aU:
	hv = base.F64_lt(bt, bs)
	if hv != 0 {
		goto aV
	}
	jQ = bt
aW:
	*D(p.Add(a, v(u(e))+16)) = jQ
	if hu != 0 {
		goto aX
	}
	bu = eC
aY:
	if hv != 0 {
		goto aZ
	}
	eE = bs
a0:
	hw = base.F64_lt(eE, bu)
	if hw != 0 {
		goto a1
	}
	jR = eE
a2:
	*D(p.Add(a, v(u(e))+8)) = jR
	if hw != 0 {
		goto a3
	}
	jS = bu
a4:
	*D(p.Add(a, u(e))) = jS
	hx = k + 32
	if hx == f {
		a5 = cD
		goto e
	}
	cE = k + 24
	cF = hx
	cH = 16
	cJ = 0
	hy = cE
	ap = cF
	cG = cH
	cI = cJ
a5:
	eF = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	jT = *D(p.Add(a, base.MemoryEA(m, v(u(hy)), 0, 8)))
	if base.F64_lt(eF, jT) == 0 {
		hD = cI
		goto s
	}
	a4 = cG
	jU = jT
a6:
	*D(p.Add(a, base.MemoryEA(m, v(u(e+a4+8)), 0, 8))) = jU
	if a4 != 0 {
		goto a7
	}
	hB = e
a8:
	*D(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 8))) = eF
	hC = cI + 1
	if hC != 8 {
		hD = hC
		goto s
	}
	T = base.B2i32(ap+8 == f)
c:
	if T == 0 {
		goto a9
	}
	if z == 0 {
		aw = c
		f = k
		ax = ah
		ay = ac
		goto f
	}
	goto a
I:
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	cZ = *D(p.Add(a, u(c)))
	e0 = base.F64_lt(cZ, cY)
	if e0 != 0 {
		goto ba
	}
	hV = cZ
bb:
	*D(p.Add(a, v(u(c))+8)) = hV
	if e0 != 0 {
		goto bc
	}
	hW = cY
bd:
	*D(p.Add(a, u(c))) = hW
	C = f + -8
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	e1 = base.F64_lt(c1, c0)
	if e1 != 0 {
		goto be
	}
	hX = c1
bf:
	*D(p.Add(a, u(C))) = hX
	if e1 != 0 {
		goto bg
	}
	hY = c0
bh:
	*D(p.Add(a, v(u(c))+24)) = hY
	c2 = *D(p.Add(a, v(u(c))+16))
	c3 = *D(p.Add(a, u(C)))
	e2 = base.F64_lt(c3, c2)
	if e2 != 0 {
		goto bi
	}
	hZ = c3
bj:
	*D(p.Add(a, u(C))) = hZ
	c4 = *D(p.Add(a, v(u(c))+24))
	if e2 != 0 {
		goto bk
	}
	c5 = c2
bl:
	e3 = base.F64_lt(c5, c4)
	if e3 != 0 {
		goto bm
	}
	h0 = c5
bn:
	*D(p.Add(a, v(u(c))+24)) = h0
	kJ = *D(p.Add(a, v(u(c))+16))
	if e3 != 0 {
		goto bo
	}
	h1 = c4
bp:
	*D(p.Add(a, v(u(c))+16)) = h1
	c6 = *D(p.Add(a, u(C)))
	c7 = *D(p.Add(a, v(u(c))+8))
	e4 = base.F64_lt(c7, c6)
	if e4 != 0 {
		goto bq
	}
	h2 = c7
br:
	*D(p.Add(a, u(C))) = h2
	if e4 != 0 {
		goto bs
	}
	aq = c6
bt:
	a8 = *D(p.Add(a, u(c)))
	c8 = *D(p.Add(a, v(u(c))+24))
	e5 = base.F64_lt(c8, a8)
	if e5 != 0 {
		goto bu
	}
	a9 = c8
bv:
	e6 = base.F64_lt(a9, aq)
	if e6 != 0 {
		goto bw
	}
	h3 = a9
bx:
	*D(p.Add(a, v(u(c))+24)) = h3
	c9 = *D(p.Add(a, v(u(c))+16))
	if e5 != 0 {
		goto by
	}
	da = a8
bz:
	e7 = base.F64_lt(da, c9)
	if e7 != 0 {
		goto bA
	}
	h4 = c9
bB:
	*D(p.Add(a, u(c))) = h4
	if e7 != 0 {
		goto bC
	}
	ba = da
bD:
	if e6 != 0 {
		goto bE
	}
	db = aq
bF:
	e8 = base.F64_lt(db, ba)
	if e8 != 0 {
		goto bG
	}
	h5 = db
bH:
	*D(p.Add(a, v(u(c))+16)) = h5
	if e8 != 0 {
		goto bI
	}
	h6 = ba
bJ:
	*D(p.Add(a, v(u(c))+8)) = h6
	goto a
H:
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	cR = *D(p.Add(a, u(c)))
	eV = base.F64_lt(cR, cQ)
	if eV != 0 {
		goto bK
	}
	hN = cR
bL:
	*D(p.Add(a, v(u(c))+16)) = hN
	if eV != 0 {
		goto bM
	}
	hO = cQ
bN:
	*D(p.Add(a, u(c))) = hO
	aD = f + -8
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	cT = *D(p.Add(a, v(u(c))+8))
	eW = base.F64_lt(cT, cS)
	if eW != 0 {
		goto bO
	}
	hP = cT
bP:
	*D(p.Add(a, u(aD))) = hP
	if eW != 0 {
		goto bQ
	}
	a6 = cS
bR:
	cU = *D(p.Add(a, u(c)))
	eX = base.F64_lt(cU, a6)
	if eX != 0 {
		goto bS
	}
	hQ = cU
bT:
	*D(p.Add(a, v(u(c))+8)) = hQ
	if eX != 0 {
		goto bU
	}
	hR = a6
bV:
	*D(p.Add(a, u(c))) = hR
	cV = *D(p.Add(a, u(aD)))
	cW = *D(p.Add(a, v(u(c))+16))
	eY = base.F64_lt(cW, cV)
	if eY != 0 {
		goto bW
	}
	hS = cW
bX:
	*D(p.Add(a, u(aD))) = hS
	if eY != 0 {
		goto bY
	}
	a7 = cV
bZ:
	cX = *D(p.Add(a, v(u(c))+8))
	eZ = base.F64_lt(cX, a7)
	if eZ != 0 {
		goto b0
	}
	hT = cX
b1:
	*D(p.Add(a, v(u(c))+16)) = hT
	if eZ != 0 {
		goto b2
	}
	hU = a7
b3:
	*D(p.Add(a, v(u(c))+8)) = hU
	goto a
G:
	aC = f + -8
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	eS = base.F64_lt(cL, cK)
	if eS != 0 {
		goto b4
	}
	hI = cL
b5:
	*D(p.Add(a, u(aC))) = hI
	if eS != 0 {
		goto b6
	}
	hJ = cK
b7:
	*D(p.Add(a, v(u(c))+8)) = hJ
	cM = *D(p.Add(a, u(c)))
	cN = *D(p.Add(a, u(aC)))
	eT = base.F64_lt(cN, cM)
	if eT != 0 {
		goto b8
	}
	hK = cN
b9:
	*D(p.Add(a, u(aC))) = hK
	cO = *D(p.Add(a, v(u(c))+8))
	if eT != 0 {
		goto ca
	}
	cP = cM
cb:
	eU = base.F64_lt(cP, cO)
	if eU != 0 {
		goto cc
	}
	hL = cP
cd:
	*D(p.Add(a, v(u(c))+8)) = hL
	kI = *D(p.Add(a, u(c)))
	if eU != 0 {
		goto ce
	}
	hM = cO
cf:
	*D(p.Add(a, u(c))) = hM
	goto a
F:
	eR = f + -8
	hG = *D(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 8)))
	hH = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if base.F64_lt(hG, hH) == 0 {
		goto a
	}
	*D(p.Add(a, u(c))) = hG
	*D(p.Add(a, u(eR))) = hH
	goto a
b4:
	hI = cK
	goto b5
b6:
	hJ = cL
	goto b7
b8:
	hK = cM
	goto b9
ca:
	cP = cN
	goto cb
cc:
	hL = cO
	goto cd
ce:
	hM = kI
	goto cf
bK:
	hN = cQ
	goto bL
bM:
	hO = cR
	goto bN
bO:
	hP = cS
	goto bP
bQ:
	a6 = cT
	goto bR
bS:
	hQ = a6
	goto bT
bU:
	hR = cU
	goto bV
bW:
	hS = cV
	goto bX
bY:
	a7 = cW
	goto bZ
b0:
	hT = a7
	goto b1
b2:
	hU = cX
	goto b3
ba:
	hV = cY
	goto bb
bc:
	hW = cZ
	goto bd
be:
	hX = c0
	goto bf
bg:
	hY = c1
	goto bh
bi:
	hZ = c2
	goto bj
bk:
	c5 = c3
	goto bl
bm:
	h0 = c4
	goto bn
bo:
	h1 = kJ
	goto bp
bq:
	h2 = c6
	goto br
bs:
	aq = c7
	goto bt
bu:
	a9 = a8
	goto bv
bw:
	h3 = aq
	goto bx
by:
	da = c8
	goto bz
bA:
	h4 = a8
	goto bB
bC:
	ba = c9
	goto bD
bE:
	db = a9
	goto bF
bG:
	h5 = ba
	goto bH
bI:
	h6 = aq
	goto bJ
J:
	if bD != 0 {
		goto cg
	}
	if c == f {
		goto a
	}
	if c == f {
		goto t
	}
	fh = f - c
	o = fh >> 3
	if o < 2 {
		goto ch
	}
	bO = i(u(o+-2) >> 1)
	E = bO
ci:
	if u(bO) < u(E) {
		goto u
	}
	fi = 3
	fj = c + E<<(uint(fi)%32)
	fk = 1
	fl = E << (uint(fk) % 32)
	bP = fl | fk
	ad = c + bP<<(uint(fi)%32)
	fm = fl + 2
	if fm < o {
		goto cj
	}
	aH = ad
	bQ = bP
v:
	id = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	de = *D(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 8)))
	if base.F64_lt(id, de) != 0 {
		goto u
	}
	bS = aH
	bT = fj
	bV = bQ
	df = id
	bR = bS
	fn = bT
	bU = bV
	ie = df
ck:
	*D(p.Add(a, base.MemoryEA(m, v(u(fn)), 0, 8))) = ie
	if bO < bU {
		goto cl
	}
	fo = 1
	fp = bU << (uint(fo) % 32)
	bW = fp | fo
	ae = c + bW<<3
	fq = fp + 2
	if fq < o {
		goto cm
	}
	aI = ae
	bX = bW
w:
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	if base.F64_lt(ig, de) == 0 {
		bS = aI
		bT = bR
		bV = bX
		df = ig
		bR = bS
		fn = bT
		bU = bV
		ie = df
		goto ck
	}
cl:
	*D(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8))) = de
u:
	if 0 < E {
		E = E + -1
		goto ci
	}
ch:
	if f == f {
		goto cn
	}
	fr = c + 16
	bY = c + 8
	aJ = f
co:
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if base.F64_lt(ar, ih) == 0 {
		goto j
	}
	*D(p.Add(a, u(aJ))) = ih
	*D(p.Add(a, u(c))) = ar
	if o < 2 {
		goto j
	}
	fs = 1
	if fh != 16 {
		goto cp
	}
	aK = bY
	bZ = fs
x:
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
	if base.F64_lt(ii, ar) != 0 {
		goto j
	}
	b1 = aK
	b2 = c
	b4 = bZ
	dg = ii
	b0 = b1
	ft = b2
	b3 = b4
	ij = dg
cq:
	*D(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 8))) = ij
	if i(u(o+-2)>>1) < b3 {
		goto cr
	}
	fu = 1
	fv = b3 << (uint(fu) % 32)
	b5 = fv | fu
	af = c + b5<<3
	fw = fv + 2
	if fw < o {
		goto cs
	}
	aL = af
	b6 = b5
y:
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	if base.F64_lt(ik, ar) == 0 {
		b1 = aL
		b2 = b0
		b4 = b6
		dg = ik
		b0 = b1
		ft = b2
		b3 = b4
		ij = dg
		goto cq
	}
cr:
	*D(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8))) = ar
j:
	fx = aJ + 8
	if fx != f {
		aJ = fx
		goto co
	}
cn:
	if o < 2 {
		goto t
	}
	fy = f
	ag = o
ct:
	il = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	b7 = 0
	b8 = c
cu:
	fz = 1
	fA = b7 << (uint(fz) % 32)
	fB = fA | fz
	b9 = b8 + b7<<3
	fC = b9 + 8
	fD = fA + 2
	if fD < ag {
		goto cv
	}
	aM = fB
	l = fC
z:
	kU = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = kU
	if aM <= i(u(ag+-2)>>1) {
		b7 = aM
		b8 = l
		goto cu
	}
	aN = fy + -8
	if l != aN {
		goto cw
	}
	*D(p.Add(a, u(l))) = il
k:
	if 2 < ag {
		fy = aN
		ag = ag + -1
		goto ct
	}
t:
	goto a
K:
	if e9 != 0 {
		goto a
	}
	bM = c
	bN = bE
	bL = bM
	aF = bN
cx:
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 8)))
	ia = *D(p.Add(a, u(bL)))
	if base.F64_lt(dd, ia) == 0 {
		goto cy
	}
	aG = aF
	ib = ia
cz:
	*D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = ib
	ff = aG + -8
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(aG+-16)), 0, 8)))
	if base.F64_lt(dd, ic) != 0 {
		aG = ff
		ib = ic
		goto cz
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ff)), 0, 8))) = dd
cy:
	fg = aF + 8
	if fg == f {
		goto a
	}
	bM = aF
	bN = fg
	bL = bM
	aF = bN
	goto cx
cA:
	fc = fb + 8
	goto P
O:
	fa = aE + -8
	fb = fa + c
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 8)))
	if base.F64_lt(dc, h9) != 0 {
		aE = fa
		h8 = h9
		goto N
	}
	goto cA
cg:
	h = c + aB<<2&-8
	U = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if u(aB) < 129 {
		goto cB
	}
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	fL = base.F64_lt(dj, U)
	if fL != 0 {
		goto cC
	}
	ip = dj
cD:
	*D(p.Add(a, u(r))) = ip
	if fL != 0 {
		goto cE
	}
	iq = U
cF:
	*D(p.Add(a, u(h))) = iq
	dk = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	dl = *D(p.Add(a, u(r)))
	fM = base.F64_lt(dl, dk)
	if fM != 0 {
		goto cG
	}
	ir = dl
cH:
	*D(p.Add(a, u(r))) = ir
	kW = *D(p.Add(a, u(c)))
	is = *D(p.Add(a, u(h)))
	if fM != 0 {
		goto cI
	}
	dm = dk
cJ:
	fN = base.F64_lt(dm, is)
	if fN != 0 {
		goto cK
	}
	it = is
cL:
	*D(p.Add(a, u(c))) = it
	kX = *D(p.Add(a, u(h)))
	if fN != 0 {
		goto cM
	}
	iu = dm
cN:
	*D(p.Add(a, u(h))) = iu
	dn = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	x = h + -8
	do = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	fO = base.F64_lt(do, dn)
	if fO != 0 {
		goto cO
	}
	iv = do
cP:
	*D(p.Add(a, u(aA))) = iv
	if fO != 0 {
		goto cQ
	}
	iw = dn
cR:
	*D(p.Add(a, u(x))) = iw
	dp = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	dq = *D(p.Add(a, u(aA)))
	fP = base.F64_lt(dq, dp)
	if fP != 0 {
		goto cS
	}
	ix = dq
cT:
	*D(p.Add(a, u(aA))) = ix
	kY = *D(p.Add(a, v(u(c))+8))
	iy = *D(p.Add(a, u(x)))
	if fP != 0 {
		goto cU
	}
	dr = dp
cV:
	fQ = base.F64_lt(dr, iy)
	if fQ != 0 {
		goto cW
	}
	iz = iy
cX:
	*D(p.Add(a, v(u(c))+8)) = iz
	kZ = *D(p.Add(a, u(x)))
	if fQ != 0 {
		goto cY
	}
	iA = dr
cZ:
	*D(p.Add(a, u(x))) = iA
	ds = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	dt = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	fR = base.F64_lt(dt, ds)
	if fR != 0 {
		goto c0
	}
	iB = dt
c1:
	*D(p.Add(a, u(az))) = iB
	if fR != 0 {
		goto c2
	}
	iC = ds
c3:
	*D(p.Add(a, v(u(h))+8)) = iC
	du = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	dv = *D(p.Add(a, u(az)))
	fS = base.F64_lt(dv, du)
	if fS != 0 {
		goto c4
	}
	iD = dv
c5:
	*D(p.Add(a, u(az))) = iD
	k0 = *D(p.Add(a, v(u(c))+16))
	iE = *D(p.Add(a, v(u(h))+8))
	if fS != 0 {
		goto c6
	}
	dw = du
c7:
	fT = base.F64_lt(dw, iE)
	if fT != 0 {
		goto c8
	}
	iF = iE
c9:
	*D(p.Add(a, v(u(c))+16)) = iF
	bb = *D(p.Add(a, u(x)))
	k1 = *D(p.Add(a, v(u(h))+8))
	if fT != 0 {
		goto da
	}
	bc = dw
db:
	dx = *D(p.Add(a, u(h)))
	fU = base.F64_lt(dx, bc)
	if fU != 0 {
		goto dc
	}
	bd = dx
dd:
	fV = base.F64_lt(bd, bb)
	if fV != 0 {
		goto de
	}
	iG = bd
df:
	*D(p.Add(a, v(u(h))+8)) = iG
	if fU != 0 {
		goto dg
	}
	be = bc
dh:
	if fV != 0 {
		goto di
	}
	dy = bb
dj:
	fW = base.F64_lt(dy, be)
	if fW != 0 {
		goto dk
	}
	dz = dy
dl:
	*D(p.Add(a, u(h))) = dz
	if fW != 0 {
		goto dm
	}
	iH = be
dn:
	*D(p.Add(a, u(x))) = iH
	k2 = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = dz
	*D(p.Add(a, u(h))) = k2
do:
	ah = bD + -1
	f0 = ac & 1
	if f0 != 0 {
		goto A
	}
	k5 = *D(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	s = *D(p.Add(a, u(c)))
	if base.F64_lt(k5, s) != 0 {
		goto A
	}
	k6 = *D(p.Add(a, u(r)))
	if base.F64_lt(s, k6) != 0 {
		goto dp
	}
	F = c + 8
dq:
	if u(f) <= u(F) {
		y = F
		goto B
	}
	k7 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	if base.F64_lt(s, k7) == 0 {
		F = F + 8
		goto dq
	}
	y = F
B:
	if u(f) <= u(y) {
		aO = f
		goto dr
	}
	f2 = f
ds:
	cg = f2 + -8
	k9 = *D(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8)))
	if base.F64_lt(s, k9) != 0 {
		f2 = cg
		goto ds
	}
	aO = cg
dr:
	if u(aO) <= u(y) {
		cj = y
		goto dt
	}
	la = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	lb = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ch = aO
	ci = y
	iO = la
	iP = lb
du:
	*D(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = iO
	*D(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8))) = iP
	f3 = ci
dv:
	ai = f3 + 8
	iQ = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	if base.F64_lt(s, iQ) == 0 {
		f3 = ai
		goto dv
	}
	f4 = ch
dw:
	aP = f4 + -8
	iR = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	if base.F64_lt(s, iR) != 0 {
		f4 = aP
		goto dw
	}
	if u(ai) < u(aP) {
		ch = aP
		ci = ai
		iO = iR
		iP = iQ
		goto du
	}
	cj = ai
dt:
	ck = cj + -8
	if c == ck {
		goto dx
	}
	lc = *D(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8)))
	*D(p.Add(a, u(c))) = lc
dx:
	*D(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8))) = s
	c = cj
	bD = ah
	ac = 0
	goto E
cj:
	kK = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	kL = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	if base.F64_lt(kK, kL) == 0 {
		aH = ad
		bQ = bP
		goto v
	}
	aH = ad + 8
	bQ = fm
	goto v
cm:
	kM = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	kN = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	if base.F64_lt(kM, kN) == 0 {
		aI = ae
		bX = bW
		goto w
	}
	aI = ae + 8
	bX = fq
	goto w
cp:
	kO = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	kP = *D(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 8)))
	if base.F64_lt(kO, kP) == 0 {
		aK = bY
		bZ = fs
		goto x
	}
	aK = fr
	bZ = 2
	goto x
cs:
	kQ = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	kR = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	if base.F64_lt(kQ, kR) == 0 {
		aL = af
		b6 = b5
		goto y
	}
	aL = af + 8
	b6 = fw
	goto y
cv:
	kS = *D(p.Add(a, base.MemoryEA(m, v(u(b9+8)), 0, 8)))
	fE = b9 + 16
	kT = *D(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 8)))
	if base.F64_lt(kS, kT) == 0 {
		aM = fB
		l = fC
		goto z
	}
	aM = fD
	l = fE
	goto z
cw:
	kV = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	*D(p.Add(a, u(l))) = kV
	*D(p.Add(a, u(aN))) = il
	fF = (l - c + 8) >> 3
	if fF < 2 {
		goto k
	}
	fG = i(u(fF+-2) >> 1)
	fH = c + fG<<3
	im = *D(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 8)))
	dh = *D(p.Add(a, u(l)))
	if base.F64_lt(im, dh) == 0 {
		goto k
	}
	cb = fG
	cd = fH
	ce = l
	di = im
	ca = cb
	cc = cd
	fI = ce
	in = di
dy:
	*D(p.Add(a, base.MemoryEA(m, v(u(fI)), 0, 8))) = in
	if ca == 0 {
		goto dz
	}
	fJ = i(u(ca+-1) >> 1)
	fK = c + fJ<<3
	io = *D(p.Add(a, base.MemoryEA(m, v(u(fK)), 0, 8)))
	if base.F64_lt(io, dh) != 0 {
		cb = fJ
		cd = fK
		ce = cc
		di = io
		ca = cb
		cc = cd
		fI = ce
		in = di
		goto dy
	}
dz:
	*D(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8))) = dh
	goto k
cB:
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fX = base.F64_lt(dA, U)
	if fX != 0 {
		goto dA
	}
	iI = dA
dB:
	*D(p.Add(a, u(r))) = iI
	if fX != 0 {
		goto dC
	}
	iJ = U
dD:
	*D(p.Add(a, u(c))) = iJ
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	dC = *D(p.Add(a, u(r)))
	fY = base.F64_lt(dC, dB)
	if fY != 0 {
		goto dE
	}
	iK = dC
dF:
	*D(p.Add(a, u(r))) = iK
	k3 = *D(p.Add(a, u(h)))
	iL = *D(p.Add(a, u(c)))
	if fY != 0 {
		goto dG
	}
	dD = dB
dH:
	fZ = base.F64_lt(dD, iL)
	if fZ != 0 {
		goto dI
	}
	iM = iL
dJ:
	*D(p.Add(a, u(h))) = iM
	k4 = *D(p.Add(a, u(c)))
	if fZ != 0 {
		goto dK
	}
	iN = dD
dL:
	*D(p.Add(a, u(c))) = iN
	goto do
cC:
	ip = U
	goto cD
cE:
	iq = dj
	goto cF
cG:
	ir = dk
	goto cH
cI:
	dm = dl
	goto cJ
cK:
	it = kW
	goto cL
cM:
	iu = kX
	goto cN
cO:
	iv = dn
	goto cP
cQ:
	iw = do
	goto cR
cS:
	ix = dp
	goto cT
cU:
	dr = dq
	goto cV
cW:
	iz = kY
	goto cX
cY:
	iA = kZ
	goto cZ
c0:
	iB = ds
	goto c1
c2:
	iC = dt
	goto c3
c4:
	iD = du
	goto c5
c6:
	dw = dv
	goto c7
c8:
	iF = k0
	goto c9
da:
	bc = k1
	goto db
dc:
	bd = bc
	goto dd
de:
	iG = bb
	goto df
dg:
	be = dx
	goto dh
di:
	dy = bd
	goto dj
dk:
	dz = be
	goto dl
dm:
	iH = bb
	goto dn
dA:
	iI = U
	goto dB
dC:
	iJ = dA
	goto dD
dE:
	iK = dB
	goto dF
dG:
	dD = dC
	goto dH
dI:
	iM = k3
	goto dJ
dK:
	iN = k4
	goto dL
A:
	goto R
dp:
	f1 = c
dM:
	cf = f1 + 8
	k8 = *D(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 8)))
	if base.F64_lt(s, k8) == 0 {
		f1 = cf
		goto dM
	}
	y = cf
	goto B
S:
	f6 = c
dN:
	cl = f6 + 8
	lf = *D(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 8)))
	if base.F64_lt(g, lf) == 0 {
		f6 = cl
		goto dN
	}
	q = cl
	goto l
n:
	if 1 <= al {
		goto dO
	}
	eL = 0
C:
	gu = gp
	am = aU
	N = gq
	kj = j7
	w = eL
	O = gr
	cq = al
	goto ai
m:
	gm = gi + 1
	gn = base.I32_div_s(gm, i(2))
	gp = gj
	aU = gk
	gq = gl
	j7 = j6
	al = gn
	gr = gm - gn
	goto n
X:
	gi = f8 >> 3
	gj = 1
	gk = aQ
	gl = cn
	j6 = 0
	goto m
ae:
	gc = -512
	goto af
ag:
	gd = 512
	goto ah
dO:
	j8 = base.I64_extend_i32_u(al)
	j9 = j8 & 3
	if 4 <= u(al) {
		goto dP
	}
	ka = 0
	gt = aU
	eJ = ka
	ke = ka
dQ:
	if j9 == 0 {
		eL = eJ
		goto C
	}
	cp = gt
	kf = eJ
	eK = ke
	kg = j9
dR:
	lx = *D(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	kh = base.I64_extend_i32_u(base.F64_lt(lx, g)^1)<<(uint(eK)%64) | kf
	ki = kg + -1
	if ki != 0 {
		cp = cp + 8
		kf = kh
		eK = eK + 1
		kg = ki
		goto dR
	}
	eL = kh
	goto C
dP:
	kb = 0
	L = aU
	kc = kb
	X = kb
dS:
	lt = *D(p.Add(a, base.MemoryEA(m, v(u(L+24)), 0, 8)))
	aV = 1
	lu = *D(p.Add(a, base.MemoryEA(m, v(u(L+16)), 0, 8)))
	lv = *D(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 8)))
	lw = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	kd = base.I64_extend_i32_u(base.F64_lt(lt, g)^aV)<<(uint(X+3)%64) | (base.I64_extend_i32_u(base.F64_lt(lu, g)^aV)<<(uint(X+2)%64) | (base.I64_extend_i32_u(base.F64_lt(lv, g)^aV)<<(uint(X+1)%64) | (base.I64_extend_i32_u(base.F64_lt(lw, g)^aV)<<(uint(X)%64) | kc)))
	gs = L + 32
	eI = X + 4
	if eI != j8&2147483644 {
		L = gs
		kc = kd
		X = eI
		goto dS
	}
	gt = gs
	eJ = kd
	ke = eI
	goto dQ
p:
	Q = gE
	eQ = kz
dT:
	kA = -1
	gG = base.I32_wrap_i64(base.I64_clz(eQ)) ^ 63
	kB = eQ & (kA<<(uint(base.I64_extend_i32_u(gG))%64) ^ kA)
	cv = am + gF<<3 + gG<<3
	if Q == cv {
		goto dU
	}
	lH = *D(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 8)))
	lI = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*D(p.Add(a, u(cv))) = lI
	*D(p.Add(a, u(Q))) = lH
dU:
	if base.B2i32(kB == 0) == 0 {
		Q = Q + -8
		eQ = kB
		goto dT
	}
	aW = Q + 0
	goto i
aj:
	kG = base.B2i32(w == 0)
	if w == 0 {
		goto dV
	}
	cu = 0
dW:
	if kG == 0 {
		goto dX
	}
	aW = am + cu<<3
	goto i
ak:
	kn = 0
	P = N
	ko = kn
	Y = kn
dY:
	ly = *D(p.Add(a, base.MemoryEA(m, v(u(P+-24)), 0, 8)))
	lz = *D(p.Add(a, base.MemoryEA(m, v(u(P+-16)), 0, 8)))
	lA = *D(p.Add(a, base.MemoryEA(m, v(u(P+-8)), 0, 8)))
	lB = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	kp = base.I64_extend_i32_u(base.F64_lt(ly, g))<<(uint(Y+3)%64) | (base.I64_extend_i32_u(base.F64_lt(lz, g))<<(uint(Y+2)%64) | (base.I64_extend_i32_u(base.F64_lt(lA, g))<<(uint(Y+1)%64) | (base.I64_extend_i32_u(base.F64_lt(lB, g))<<(uint(Y)%64) | ko)))
	gv = P + -32
	eM = Y + 4
	if eM != kk&2147483644 {
		P = gv
		ko = kp
		Y = eM
		goto dY
	}
	gw = gv
	eN = kp
	kq = eM
	goto al
ao:
	gA = O
	goto ap
aq:
	cs = cq
	goto ar
dV:
	cu = cq
	goto dW
dX:
	gE = N - O<<3
	gF = cu
	kz = w
	goto p
q:
	Fn7914(m, c, k, ah, f0)
	a = m.M
	aw = k + 8
	ax = ah
	ay = 0
	goto f
d:
	z = a1
	goto b
ay:
	dS = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	dT = *D(p.Add(a, u(c)))
	gQ = base.F64_lt(dT, dS)
	if gQ != 0 {
		goto dZ
	}
	i7 = dT
d0:
	*D(p.Add(a, v(u(c))+8)) = i7
	if gQ != 0 {
		goto d1
	}
	i8 = dS
d2:
	*D(p.Add(a, u(c))) = i8
	R = k + -8
	dU = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	gR = base.F64_lt(dV, dU)
	if gR != 0 {
		goto d3
	}
	i9 = dV
d4:
	*D(p.Add(a, u(R))) = i9
	if gR != 0 {
		goto d5
	}
	ja = dU
d6:
	*D(p.Add(a, v(u(c))+24)) = ja
	dW = *D(p.Add(a, v(u(c))+16))
	dX = *D(p.Add(a, u(R)))
	gS = base.F64_lt(dX, dW)
	if gS != 0 {
		goto d7
	}
	jb = dX
d8:
	*D(p.Add(a, u(R))) = jb
	dY = *D(p.Add(a, v(u(c))+24))
	if gS != 0 {
		goto d9
	}
	dZ = dW
ea:
	gT = base.F64_lt(dZ, dY)
	if gT != 0 {
		goto eb
	}
	jc = dZ
ec:
	*D(p.Add(a, v(u(c))+24)) = jc
	lL = *D(p.Add(a, v(u(c))+16))
	if gT != 0 {
		goto ed
	}
	jd = dY
ee:
	*D(p.Add(a, v(u(c))+16)) = jd
	d0 = *D(p.Add(a, u(R)))
	d1 = *D(p.Add(a, v(u(c))+8))
	gU = base.F64_lt(d1, d0)
	if gU != 0 {
		goto ef
	}
	je = d1
eg:
	*D(p.Add(a, u(R))) = je
	if gU != 0 {
		goto eh
	}
	as = d0
ei:
	bh = *D(p.Add(a, u(c)))
	d2 = *D(p.Add(a, v(u(c))+24))
	gV = base.F64_lt(d2, bh)
	if gV != 0 {
		goto ej
	}
	bi = d2
ek:
	gW = base.F64_lt(bi, as)
	if gW != 0 {
		goto el
	}
	jf = bi
em:
	*D(p.Add(a, v(u(c))+24)) = jf
	d3 = *D(p.Add(a, v(u(c))+16))
	if gV != 0 {
		goto en
	}
	d4 = bh
eo:
	gX = base.F64_lt(d4, d3)
	if gX != 0 {
		goto ep
	}
	jg = d3
eq:
	*D(p.Add(a, u(c))) = jg
	if gX != 0 {
		goto er
	}
	bj = d4
es:
	if gW != 0 {
		goto et
	}
	d5 = as
eu:
	gY = base.F64_lt(d5, bj)
	if gY != 0 {
		goto ev
	}
	jh = d5
ew:
	*D(p.Add(a, v(u(c))+16)) = jh
	if gY != 0 {
		goto ex
	}
	ji = bj
ey:
	*D(p.Add(a, v(u(c))+8)) = ji
	z = 1
	goto b
ax:
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	dL = *D(p.Add(a, u(c)))
	gL = base.F64_lt(dL, dK)
	if gL != 0 {
		goto ez
	}
	iZ = dL
eA:
	*D(p.Add(a, v(u(c))+16)) = iZ
	if gL != 0 {
		goto eB
	}
	i0 = dK
eC:
	*D(p.Add(a, u(c))) = i0
	aZ = k + -8
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	dN = *D(p.Add(a, v(u(c))+8))
	gM = base.F64_lt(dN, dM)
	if gM != 0 {
		goto eD
	}
	i1 = dN
eE:
	*D(p.Add(a, u(aZ))) = i1
	if gM != 0 {
		goto eF
	}
	bf = dM
eG:
	dO = *D(p.Add(a, u(c)))
	gN = base.F64_lt(dO, bf)
	if gN != 0 {
		goto eH
	}
	i2 = dO
eI:
	*D(p.Add(a, v(u(c))+8)) = i2
	if gN != 0 {
		goto eJ
	}
	i3 = bf
eK:
	*D(p.Add(a, u(c))) = i3
	dP = *D(p.Add(a, u(aZ)))
	dQ = *D(p.Add(a, v(u(c))+16))
	gO = base.F64_lt(dQ, dP)
	if gO != 0 {
		goto eL
	}
	i4 = dQ
eM:
	*D(p.Add(a, u(aZ))) = i4
	if gO != 0 {
		goto eN
	}
	bg = dP
eO:
	dR = *D(p.Add(a, v(u(c))+8))
	gP = base.F64_lt(dR, bg)
	if gP != 0 {
		goto eP
	}
	i5 = dR
eQ:
	*D(p.Add(a, v(u(c))+16)) = i5
	if gP != 0 {
		goto eR
	}
	i6 = bg
eS:
	*D(p.Add(a, v(u(c))+8)) = i6
	z = 1
	goto b
aw:
	aY = k + -8
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	gI = base.F64_lt(dF, dE)
	if gI != 0 {
		goto eT
	}
	iU = dF
eU:
	*D(p.Add(a, u(aY))) = iU
	if gI != 0 {
		goto eV
	}
	iV = dE
eW:
	*D(p.Add(a, v(u(c))+8)) = iV
	dG = *D(p.Add(a, u(c)))
	dH = *D(p.Add(a, u(aY)))
	gJ = base.F64_lt(dH, dG)
	if gJ != 0 {
		goto eX
	}
	iW = dH
eY:
	*D(p.Add(a, u(aY))) = iW
	dI = *D(p.Add(a, v(u(c))+8))
	if gJ != 0 {
		goto eZ
	}
	dJ = dG
e0:
	gK = base.F64_lt(dJ, dI)
	if gK != 0 {
		goto e1
	}
	iX = dJ
e2:
	*D(p.Add(a, v(u(c))+8)) = iX
	lK = *D(p.Add(a, u(c)))
	if gK != 0 {
		goto e3
	}
	iY = dI
e4:
	*D(p.Add(a, u(c))) = iY
	z = 1
	goto b
av:
	gH = k + -8
	iS = *D(p.Add(a, base.MemoryEA(m, v(u(gH)), 0, 8)))
	iT = *D(p.Add(a, u(c)))
	if base.F64_lt(iS, iT) == 0 {
		a1 = cw
		goto d
	}
	*D(p.Add(a, u(c))) = iS
	*D(p.Add(a, u(gH))) = iT
	z = 1
	goto b
eT:
	iU = dE
	goto eU
eV:
	iV = dF
	goto eW
eX:
	iW = dG
	goto eY
eZ:
	dJ = dH
	goto e0
e1:
	iX = dI
	goto e2
e3:
	iY = lK
	goto e4
ez:
	iZ = dK
	goto eA
eB:
	i0 = dL
	goto eC
eD:
	i1 = dM
	goto eE
eF:
	bf = dN
	goto eG
eH:
	i2 = bf
	goto eI
eJ:
	i3 = dO
	goto eK
eL:
	i4 = dP
	goto eM
eN:
	bg = dQ
	goto eO
eP:
	i5 = bg
	goto eQ
eR:
	i6 = dR
	goto eS
dZ:
	i7 = dS
	goto d0
d1:
	i8 = dT
	goto d2
d3:
	i9 = dU
	goto d4
d5:
	ja = dV
	goto d6
d7:
	jb = dW
	goto d8
d9:
	dZ = dX
	goto ea
eb:
	jc = dY
	goto ec
ed:
	jd = lL
	goto ee
ef:
	je = d0
	goto eg
eh:
	as = d1
	goto ei
ej:
	bi = bh
	goto ek
el:
	jf = as
	goto em
en:
	d4 = d2
	goto eo
ep:
	jg = bh
	goto eq
er:
	bj = d3
	goto es
et:
	d5 = bi
	goto eu
ev:
	jh = bj
	goto ew
ex:
	ji = as
	goto ey
az:
	bl = d6
	goto aA
aB:
	jj = bk
	goto aC
aD:
	bm = d7
	goto aE
aF:
	d8 = bl
	goto aG
aH:
	jk = bm
	goto aI
aJ:
	jl = bk
	goto aK
e5:
	a1 = 1
	goto d
r:
	ha = 8
	hb = ao + ha
	if hb != k {
		cx = ao
		cy = hb
		cA = cz + ha
		cC = g9
		g4 = cx
		ao = cy
		cz = cA
		cB = cC
		goto aL
	}
	goto e5
e6:
	g7 = g6 + 8
	goto aO
aN:
	g5 = a0 + -8
	g6 = g5 + c
	jo = *D(p.Add(a, base.MemoryEA(m, v(u(g6)), 0, 8)))
	if base.F64_lt(d9, jo) != 0 {
		a0 = g5
		jn = jo
		goto aM
	}
	goto e6
a9:
	if z == 0 {
		goto q
	}
	aw = e
	ax = ah
	ay = ac
	goto f
e:
	T = a5
	goto c
aS:
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	ep = *D(p.Add(a, u(e)))
	hl = base.F64_lt(ep, eo)
	if hl != 0 {
		goto e7
	}
	jE = ep
e8:
	*D(p.Add(a, v(u(e))+8)) = jE
	if hl != 0 {
		goto e9
	}
	jF = eo
fa:
	*D(p.Add(a, u(e))) = jF
	S = f + -8
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	er = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	hm = base.F64_lt(er, eq)
	if hm != 0 {
		goto fb
	}
	jG = er
fc:
	*D(p.Add(a, u(S))) = jG
	if hm != 0 {
		goto fd
	}
	jH = eq
fe:
	*D(p.Add(a, v(u(e))+24)) = jH
	es = *D(p.Add(a, v(u(e))+16))
	et = *D(p.Add(a, u(S)))
	hn = base.F64_lt(et, es)
	if hn != 0 {
		goto ff
	}
	jI = et
fg:
	*D(p.Add(a, u(S))) = jI
	eu = *D(p.Add(a, v(u(e))+24))
	if hn != 0 {
		goto fh
	}
	ev = es
fi:
	ho = base.F64_lt(ev, eu)
	if ho != 0 {
		goto fj
	}
	jJ = ev
fk:
	*D(p.Add(a, v(u(e))+24)) = jJ
	lN = *D(p.Add(a, v(u(e))+16))
	if ho != 0 {
		goto fl
	}
	jK = eu
fm:
	*D(p.Add(a, v(u(e))+16)) = jK
	ew = *D(p.Add(a, u(S)))
	ex = *D(p.Add(a, v(u(e))+8))
	hp = base.F64_lt(ex, ew)
	if hp != 0 {
		goto fn
	}
	jL = ex
fo:
	*D(p.Add(a, u(S))) = jL
	if hp != 0 {
		goto fp
	}
	at = ew
fq:
	bp = *D(p.Add(a, u(e)))
	ey = *D(p.Add(a, v(u(e))+24))
	hq = base.F64_lt(ey, bp)
	if hq != 0 {
		goto fr
	}
	bq = ey
fs:
	hr = base.F64_lt(bq, at)
	if hr != 0 {
		goto ft
	}
	jM = bq
fu:
	*D(p.Add(a, v(u(e))+24)) = jM
	ez = *D(p.Add(a, v(u(e))+16))
	if hq != 0 {
		goto fv
	}
	eA = bp
fw:
	hs = base.F64_lt(eA, ez)
	if hs != 0 {
		goto fx
	}
	jN = ez
fy:
	*D(p.Add(a, u(e))) = jN
	if hs != 0 {
		goto fz
	}
	br = eA
fA:
	if hr != 0 {
		goto fB
	}
	eB = at
fC:
	ht = base.F64_lt(eB, br)
	if ht != 0 {
		goto fD
	}
	jO = eB
fE:
	*D(p.Add(a, v(u(e))+16)) = jO
	if ht != 0 {
		goto fF
	}
	jP = br
fG:
	*D(p.Add(a, v(u(e))+8)) = jP
	T = 1
	goto c
aR:
	eg = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	eh = *D(p.Add(a, u(e)))
	hg = base.F64_lt(eh, eg)
	if hg != 0 {
		goto fH
	}
	jw = eh
fI:
	*D(p.Add(a, v(u(e))+16)) = jw
	if hg != 0 {
		goto fJ
	}
	jx = eg
fK:
	*D(p.Add(a, u(e))) = jx
	a3 = f + -8
	ei = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	ej = *D(p.Add(a, v(u(e))+8))
	hh = base.F64_lt(ej, ei)
	if hh != 0 {
		goto fL
	}
	jy = ej
fM:
	*D(p.Add(a, u(a3))) = jy
	if hh != 0 {
		goto fN
	}
	bn = ei
fO:
	ek = *D(p.Add(a, u(e)))
	hi = base.F64_lt(ek, bn)
	if hi != 0 {
		goto fP
	}
	jz = ek
fQ:
	*D(p.Add(a, v(u(e))+8)) = jz
	if hi != 0 {
		goto fR
	}
	jA = bn
fS:
	*D(p.Add(a, u(e))) = jA
	el = *D(p.Add(a, u(a3)))
	em = *D(p.Add(a, v(u(e))+16))
	hj = base.F64_lt(em, el)
	if hj != 0 {
		goto fT
	}
	jB = em
fU:
	*D(p.Add(a, u(a3))) = jB
	if hj != 0 {
		goto fV
	}
	bo = el
fW:
	en = *D(p.Add(a, v(u(e))+8))
	hk = base.F64_lt(en, bo)
	if hk != 0 {
		goto fX
	}
	jC = en
fY:
	*D(p.Add(a, v(u(e))+16)) = jC
	if hk != 0 {
		goto fZ
	}
	jD = bo
f0:
	*D(p.Add(a, v(u(e))+8)) = jD
	T = 1
	goto c
aQ:
	a2 = f + -8
	ea = *D(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	eb = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	hd = base.F64_lt(eb, ea)
	if hd != 0 {
		goto f1
	}
	jr = eb
f2:
	*D(p.Add(a, u(a2))) = jr
	if hd != 0 {
		goto f3
	}
	js = ea
f4:
	*D(p.Add(a, v(u(e))+8)) = js
	ec = *D(p.Add(a, u(e)))
	ed = *D(p.Add(a, u(a2)))
	he = base.F64_lt(ed, ec)
	if he != 0 {
		goto f5
	}
	jt = ed
f6:
	*D(p.Add(a, u(a2))) = jt
	ee = *D(p.Add(a, v(u(e))+8))
	if he != 0 {
		goto f7
	}
	ef = ec
f8:
	hf = base.F64_lt(ef, ee)
	if hf != 0 {
		goto f9
	}
	ju = ef
ga:
	*D(p.Add(a, v(u(e))+8)) = ju
	lM = *D(p.Add(a, u(e)))
	if hf != 0 {
		goto gb
	}
	jv = ee
gc:
	*D(p.Add(a, u(e))) = jv
	T = 1
	goto c
aP:
	hc = f + -8
	jp = *D(p.Add(a, base.MemoryEA(m, v(u(hc)), 0, 8)))
	jq = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_lt(jp, jq) == 0 {
		a5 = cD
		goto e
	}
	*D(p.Add(a, u(e))) = jp
	*D(p.Add(a, u(hc))) = jq
	T = 1
	goto c
f1:
	jr = ea
	goto f2
f3:
	js = eb
	goto f4
f5:
	jt = ec
	goto f6
f7:
	ef = ed
	goto f8
f9:
	ju = ee
	goto ga
gb:
	jv = lM
	goto gc
fH:
	jw = eg
	goto fI
fJ:
	jx = eh
	goto fK
fL:
	jy = ei
	goto fM
fN:
	bn = ej
	goto fO
fP:
	jz = bn
	goto fQ
fR:
	jA = ek
	goto fS
fT:
	jB = el
	goto fU
fV:
	bo = em
	goto fW
fX:
	jC = bo
	goto fY
fZ:
	jD = en
	goto f0
e7:
	jE = eo
	goto e8
e9:
	jF = ep
	goto fa
fb:
	jG = eq
	goto fc
fd:
	jH = er
	goto fe
ff:
	jI = es
	goto fg
fh:
	ev = et
	goto fi
fj:
	jJ = eu
	goto fk
fl:
	jK = lN
	goto fm
fn:
	jL = ew
	goto fo
fp:
	at = ex
	goto fq
fr:
	bq = bp
	goto fs
ft:
	jM = at
	goto fu
fv:
	eA = ey
	goto fw
fx:
	jN = bp
	goto fy
fz:
	br = ez
	goto fA
fB:
	eB = bq
	goto fC
fD:
	jO = br
	goto fE
fF:
	jP = at
	goto fG
aT:
	bt = eC
	goto aU
aV:
	jQ = bs
	goto aW
aX:
	bu = eD
	goto aY
aZ:
	eE = bt
	goto a0
a1:
	jR = bu
	goto a2
a3:
	jS = bs
	goto a4
gd:
	a5 = 1
	goto e
s:
	hE = 8
	hF = ap + hE
	if hF != f {
		cE = ap
		cF = hF
		cH = cG + hE
		cJ = hD
		hy = cE
		ap = cF
		cG = cH
		cI = cJ
		goto a5
	}
	goto gd
D:
	hB = hA + 8
	goto a8
a7:
	hz = a4 + -8
	hA = hz + e
	jV = *D(p.Add(a, base.MemoryEA(m, v(u(hA)), 0, 8)))
	if base.F64_lt(eF, jV) != 0 {
		a4 = hz
		jU = jV
		goto a6
	}
	goto D
	goto D
}
func Fn10659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, bS, d, aN, bT, bU, aO, bV, bW, bX, bY, r, s, aj, e, g i
	var bZ, aP, G, H, b0, aQ, aR, aS, aT, b1, b2, aU, aV, b3, b4, aW i
	var o, q, w, U, b5, aX, c, b6, aY, J, aZ, b7, a0, k, f, a1 i
	var ak, b8, a2, l, a3, b9, a4, a5, a6, a7, V, a8, K, W, a9, L i
	var al, ba, ca, X, bb, am, an, h, x, y, n, cb, cc, ao, cd, ce i
	var bc, ap, bd, cf, cg, z, N, aq, be, ar, bf, bg, bh, O, as, bi i
	var bj, Y, ch, bk, at, au, av, aw, bl, bm, bn, bo, bp, ax, Z, bq i
	var aa, ay, P, Q, ab, br, ci, R, bs, az, aA, cj, bt, bu, bv, ac i
	var aB, aC, ck, bw, bx, by, ad, aD, cl, ae, bz, bA, bB, bC, bD, aE i
	var bE, bF, A, bG, cm, C, af, bH, aF, aG, cn, ag, S, ah, bI, co i
	var bJ, cp, bK, bL, aH, D, T, bM, aI, bN, cq, cr, bO, aJ, aK, E i
	var F, aL, bP, bQ, ai, cs, ct, aM, cu, cv, cw, t, cx, cy i
	var cz j
	_, _, _, _, _ = bV, b1, cf, cq, cs
	bR = 0
	bS = m.G0
	d = bS - 112
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(bR)
	aN = 80
	*I(p.Add(a, v(u(d))+24)) = aN
	*I(p.Add(a, v(u(d))+20)) = 15060140
	*I(p.Add(a, v(u(d))+16)) = aN
	*I(p.Add(a, v(u(d))+12)) = d + 32
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 4)))
	bU = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bU+384)), 0, 4)))
	if u(bT) < 2 {
		r = l1
		s = l2
		goto u
	}
	bV = Fn28756(m, d+12, l1, l2, 15060140)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, v(u(d))+16))
	bY = *I(p.Add(a, v(u(d))+12))
	r = bY
	s = bX
u:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	e = r + s
	g = *I(p.Add(a, v(u(l0))+4))
	if s == 0 {
		aR = r
		goto v
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	aP = s
	G = r
w:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ+1+H)), 0, 1))))
	if b0&8 == 0 {
		goto x
	}
	aQ = aP + -1
	if aQ != 0 {
		aP = aQ
		G = G + 1
		goto w
	}
	aR = e
v:
	aS = 1
	aT = 0
	b1 = Fn10626(m, l0, aS, 1265, aS, aT, aT)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	o = aR
	q = 0
	w = 1
f:
	if o != e {
		goto y
	}
	c = o
k:
	if c == e {
		k = c
		f = c
		goto l
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	aY = c + (r + s - c)
	J = c
z:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6+1+aZ)), 0, 1))))
	if b7&4 == 0 {
		goto A
	}
	a0 = J + 1
	if a0 != e {
		J = a0
		goto z
	}
	k = aY
	f = aY
l:
	if f != e {
		goto B
	}
	a1 = 0
	h = a1
	x = f
	y = e
	n = a1
d:
	if x == e {
		z = w
		goto e
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 6244, 4)))
	if cb == 0 {
		z = w
		goto e
	}
	cc = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	ao = x
C:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc+1+cd)), 0, 1))))
	if ce&8 == 0 {
		goto D
	}
	bc = ao + 1
	if bc == e {
		z = w
		goto e
	}
	ao = bc
	goto C
b:
	cx = i(*B(p.Add(a, v(u(d))+28)))
	if cx != 1 {
		goto E
	}
	cy = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, cy)
	a = m.M
E:
	m.G0 = d + 112
	return t
m:
	t = 3
	goto b
g:
	t = 0
	goto b
a:
	cu = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if cv != 1 {
		goto F
	}
	cw = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, cw)
	a = m.M
F:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	return 0
x:
	switch H + -43 {
	case 0, 2:
		goto G
	default:
	}
	aW = 0
	o = G
	q = aW
	w = aW
	goto f
G:
	aU = G + 1
	aV = 0
	if H != 45 {
		o = aU
		q = H
		w = aV
		goto f
	}
	b3 = i(*B(p.Add(a, v(u(l0))+144)))
	if b3&1 == 0 {
		o = aU
		q = H
		w = aV
		goto f
	}
	Fn10658(m, l0, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto m
y:
	U = o
H:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if b5 != 48 {
		c = U
		goto k
	}
	aX = U + 1
	if aX != e {
		U = aX
		goto H
	}
	c = r + s
	goto k
A:
	k = J
	f = J + base.B2i32(aZ == 46)
	goto l
B:
	ak = r + s
	b8 = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	a2 = b8 + 1
	l = f
I:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+a3)), 0, 1))))
	if b9&4 == 0 {
		goto J
	}
	a4 = l + 1
	if a4 != e {
		l = a4
		goto I
	}
	a5 = 0
	h = a5
	x = ak
	y = ak
	n = a5
	goto d
J:
	if a3|32 != 101 {
		a6 = 0
		h = a6
		x = l
		y = l
		n = a6
		goto d
	}
	a7 = 43
	V = l + 1
	if V == e {
		K = V
		W = a7
		goto n
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	switch a8 + -43 {
	case 0, 2:
		goto K
	default:
		K = V
		W = a7
	}
n:
	a9 = 0
	if K == e {
		am = K
		an = a9
		goto h
	}
	L = K
	al = a9
L:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+ba)), 0, 1))))
	if ca&4 == 0 {
		am = L
		an = al
		goto h
	}
	X = al*10 + ba + -48
	if 1024 < u(X) {
		am = L
		an = X
		goto h
	}
	bb = L + 1
	if bb != e {
		L = bb
		al = X
		goto L
	}
	h = X
	x = ak
	y = l
	n = W
	goto d
K:
	K = l + 2
	W = a8
	goto n
h:
	h = an
	x = am
	y = l
	n = W
	goto d
e:
	if aj != 0 {
		goto M
	}
	N = 0
N:
	if n != 0 {
		goto O
	}
	aq = 0
	bl = aq
	bm = aq
	bn = f
	bo = N - c + k
	bp = aq
P:
	ax = bl
	Z = k
	bq = bm
	aa = bn
	ay = 0
	P = bo
	Q = bp
Q:
	ab = *I(p.Add(a, v(u(l0))+96))
	br = base.B2i32(q == 45)
	if u(P+br) <= u(ab) {
		goto R
	}
	Fn10658(m, l0, br)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto m
D:
	ap = 1
	bd = 0
	cf = Fn10626(m, l0, ap, 1265, ap, bd, bd)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	z = ap
	goto e
M:
	N = aj + 1
	goto N
O:
	if n != 45 {
		goto S
	}
	be = k - c
	if u(be) < u(h) {
		goto T
	}
	ar = h
U:
	bf = k - ar
	bg = 0
	ax = bg
	Z = bf
	bq = k
	aa = f
	ay = h - ar
	P = N - c + bf
	Q = bg
	goto Q
S:
	bh = y - f
	if u(bh) < u(h) {
		goto V
	}
	O = h
W:
	as = f + O
	bi = h - O
	if c != k {
		at = f
		au = bi
		goto o
	}
	if O != 0 {
		goto X
	}
	at = f
	au = 0
o:
	av = at
	aw = au
Y:
	bl = av
	bm = 0
	bn = as
	bo = N - c + k + as - av + aw
	bp = aw
	goto P
T:
	ar = be
	goto U
V:
	O = bh
	goto W
X:
	bj = O
	Y = f
Z:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if ch != 48 {
		at = Y
		au = bi
		goto o
	}
	bk = bj + -1
	if bk != 0 {
		bj = bk
		Y = Y + 1
		goto Z
	}
	av = as
	aw = 0
	goto Y
R:
	R = ab - P
	bs = g + R
	if c == Z {
		ac = bs
		goto aa
	}
	az = bs
	aA = c
ab:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(cj)
	bt = 1
	bu = az + bt
	bv = aA + bt
	if bv != Z {
		az = bu
		aA = bv
		goto ab
	}
	ac = bu
aa:
	if n != 43 {
		aD = ac
		goto p
	}
	if ax == aa {
		ad = ac
		goto ac
	}
	aB = ax
	aC = ac
ad:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(ck)
	bw = 1
	bx = aC + bw
	by = aB + bw
	if by != aa {
		aB = by
		aC = bx
		goto ad
	}
	ad = bx
ac:
	if Q == 0 {
		aD = ad
		goto p
	}
	if Q == 0 {
		goto ae
	}
	base.MemoryFill(m, ad, i(48), Q)
ae:
	aD = ad + Q
p:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if cl != 1 {
		goto af
	}
	if R < 1 {
		goto c
	}
	if R == 0 {
		goto c
	}
	base.MemoryFill(m, g, i(48), R)
c:
	aF = *I(p.Add(a, v(u(l0))+96))
	aG = g + (aF - N)
	if aj == 0 {
		ag = aG
		goto ag
	}
	cn = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(cn)
	ag = aG + 1
ag:
	S = g + aF
	if n != 45 {
		aJ = ag
		goto q
	}
	if ay == 0 {
		aH = ag
		goto i
	}
	ah = ag
	bI = ay
ah:
	if ah != S {
		goto ai
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 6244, 4)))
	bJ = 0
	if z|base.B2i32(co == bJ) == bJ {
		aH = S
		goto i
	}
	goto g
af:
	ae = R + -1
	if n != 0 {
		A = ae
		goto j
	}
	if o == c {
		A = ae
		goto j
	}
	if u(g+ae) <= u(g+base.B2i32(q != 0)+-1) {
		A = ae
		goto j
	}
	bz = -1
	bA = c + (o ^ bz)
	if q != 0 {
		goto aj
	}
	bB = 0
ak:
	bC = ab + -1
	bD = bB - P + bC
	if u(bA) < u(bD) {
		goto al
	}
	aE = bD
am:
	bE = aE + P
	bF = aE + 1
	if bF == 0 {
		goto an
	}
	base.MemoryFill(m, g+(bC-bE), i(48), bF)
an:
	A = ab - bE + -2
j:
	bG = g + A
	if bG != aD+-1 {
		C = A
		goto ao
	}
	cm = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))) = b(cm)
	C = A + -1
ao:
	if q == 0 {
		af = C
		goto r
	}
	if C == -1 {
		af = C
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 1))) = b(q)
	af = C + -1
r:
	if af == -1 {
		goto c
	}
	bH = af + 1
	if bH == 0 {
		goto c
	}
	base.MemoryFill(m, g, i(32), bH)
	goto c
aj:
	bB = bz
	goto ak
al:
	aE = bA
	goto am
q:
	aK = 0
	E = aJ
	F = aa
s:
	if F != y {
		goto ap
	}
	aL = 0
	if E == S {
		t = aL
		goto b
	}
	bP = g + aF - (aK + aJ)
	if bP == 0 {
		t = aL
		goto b
	}
	base.MemoryFill(m, E, i(48), bP)
	t = aL
	goto b
i:
	D = Z
	T = aH
t:
	if D == bq {
		aJ = T
		goto q
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if T != S {
		goto aq
	}
	if bM&255 == 48 {
		D = D + 1
		goto t
	}
	if z != 0 {
		goto g
	}
	aI = 0
	bN = 1
	cq = Fn10626(m, l0, bN, 1265, bN, aI, aI)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	t = aI
	goto b
ar:
	aH = bK
	goto i
ai:
	cp = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(cp)
	bK = ah + 1
	bL = bI + -1
	if bL != 0 {
		ah = bK
		bI = bL
		goto ah
	}
	goto ar
aq:
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(bM)
	bO = 1
	D = D + bO
	T = T + bO
	goto t
ap:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if E != S {
		goto as
	}
	if bQ&255 == 48 {
		F = F + 1
		goto s
	}
	if z != 0 {
		goto g
	}
	ai = 0
	cs = Fn10626(m, l0, ai, 1265, 1, ai, ai)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	t = ai
	goto b
as:
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(bQ)
	aM = 1
	aK = aK + aM
	E = E + aM
	F = F + aM
	goto s
}
func Fn17406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, c, f, T, U, V, W, X, Y, Z, aa, ab, ac, ad, q, r i
	var ae, af, ag, ah, ai, s, aj, ak, t, w, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF i
	var x, aG, y, aH, aI, aJ, aK, aL, aM, aN, z, aO, aP, aQ, A, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, C, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, D, h, bv, bw, bx, by, E, bz i
	var bA, bB, bC, F, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, G, bQ, bR, bS, H, bT, bU, K, bV, bW, bX, bY, L, bZ, b0 i
	var b1, b2, b3, b4, b5, b6, N, l, b7, b8, b9, ca, cb, O, cc, cd i
	var ce, cf, n, e, cg, P, ch, ci, cj, o i
	var ck, Q, cl, cm, R, cn, co, cp, cq j
	var cr d
	_ = aR
	S = m.G0
	c = S - 144
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f == 0 {
		goto p
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	V = T & (U ^ -1)
	*B(p.Add(a, u(f))) = b(V)
i:
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 168, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if aa != 245 {
		goto q
	}
	ac = Fn11014(m, l1, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	o = base.B2i32(ac != 0)
j:
	m.G0 = c + 144
	return o & 1
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if W != 1 {
		goto i
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(X)
	goto i
q:
	if l3 != 0 {
		goto r
	}
	q = 10034776
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = q
	if l3 != 0 {
		goto t
	}
	r = 9772
u:
	*I(p.Add(a, v(u(c))+136)) = r
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, v(u(c))+128)) = ae
	af = Fn28892(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	if af == 7 {
		goto v
	}
	ah = Fn28892(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	if ah != 6 {
		goto w
	}
v:
	s = 1
	if l3 != 0 {
		e = s
		goto k
	}
	aj = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, u(c))) = aj
	Fn52178(m, 3666, 0, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	e = s
k:
	cg = *I(p.Add(a, v(u(c))+140))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	if P == 0 {
		o = e
		goto j
	}
	ch = *I(p.Add(a, v(u(c))+128))
	m.T0[P].(func(*base.Module, i))(m, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto x
	}
	o = e
	goto j
d:
	return 0
r:
	q = 9780968
	goto s
t:
	r = 5071
	goto u
h:
	*I(p.Add(a, v(u(l0))+v(k[0]))) = t
	e = n
	goto k
y:
	cf = i(*B(p.Add(a, v(u(c))+127)))
	n = cf
	goto h
e:
	ca = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	if O == 0 {
		goto z
	}
	cc = *I(p.Add(a, v(u(c))+128))
	m.T0[O].(func(*base.Module, i))(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto A
	}
z:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto d
w:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	if l3 != 0 {
		goto B
	}
	w = 2
C:
	*I(p.Add(a, v(u(l0))+v(k[0]))) = w
	al = 0
	*B(p.Add(a, v(u(c))+127)) = b(al)
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 84, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch ao {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	case 4:
		goto G
	}
b:
	l = i(*B(p.Add(a, v(u(c))+127)))
	if l3 != 0 {
		n = l
		goto h
	}
	if l&1 == 0 {
		n = l
		goto h
	}
	b7 = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(c))+16)) = b7
	Fn52178(m, 3669, 0, c+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto y
B:
	w = 0
	goto C
a:
	b9 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4))) = t
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto e
f:
	b2 = i(*B(p.Add(a, v(u(c))+127)))
	if b2 != 0 {
		N = 1
		goto H
	}
	b3 = *I(p.Add(a, u(l1)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 44, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, i, i) i)(m, l1, c+32, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	N = base.B2i32(b5 != 0)
H:
	*B(p.Add(a, v(u(c))+127)) = b(N)
	goto b
I:
	*B(p.Add(a, v(u(c))+127)) = b(aK)
	bY = *I(p.Add(a, v(u(c))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	if L == 0 {
		goto f
	}
	bZ = *I(p.Add(a, v(u(c))+104))
	m.T0[L].(func(*base.Module, i))(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto J
	}
	goto f
K:
	*B(p.Add(a, v(u(c))+127)) = b(bc)
	bU = *I(p.Add(a, v(u(c))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	if K == 0 {
		goto f
	}
	bV = *I(p.Add(a, v(u(c))+104))
	m.T0[K].(func(*base.Module, i))(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto L
	}
	goto f
g:
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+113)), 0, 8))) = R
	*J(p.Add(a, v(u(c))+108)) = R
	*I(p.Add(a, v(u(c))+104)) = 9359917
	bj = Fn17408(m, l1, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if bj == 0 {
		goto M
	}
	bl = Fn28897(m, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	bn = Fn28898(m, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 308, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = i(*B(p.Add(a, v(u(c))+120)))
	if bt != 1 {
		goto N
	}
	bu = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bu)
	a = m.M
N:
	D = 0
	*B(p.Add(a, v(u(c))+120)) = b(D)
	*I(p.Add(a, v(u(c))+116)) = D
	*I(p.Add(a, v(u(c))+108)) = bn
	*I(p.Add(a, v(u(c))+104)) = bl
	*I(p.Add(a, v(u(c))+112)) = br
l:
	bG = i(*B(p.Add(a, v(u(c))+127)))
	if bG != 0 {
		goto m
	}
	bH = *I(p.Add(a, v(u(c))+104))
	bI = *I(p.Add(a, v(u(c))+108))
	bJ = *I(p.Add(a, v(u(c))+112))
	bK = *I(p.Add(a, u(l1)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 24, 4)))
	bM = m.T0[bL].(func(*base.Module, i, i, i, i) i)(m, l1, bH, bI, bJ)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	if bM < 3 {
		goto m
	}
	bR = 1
	*B(p.Add(a, v(u(c))+127)) = b(bR)
m:
	bS = i(*B(p.Add(a, v(u(c))+120)))
	if bS != 1 {
		goto b
	}
	H = 0
	*I(p.Add(a, v(u(c))+116)) = H
	*B(p.Add(a, v(u(c))+120)) = b(H)
	bT = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bT)
	a = m.M
	goto b
n:
	a6 = *I(p.Add(a, u(l1)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 168, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 11 {
		goto g
	}
	ba = Fn28892(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 10 {
		goto g
	}
	*I(p.Add(a, v(u(c))+116)) = 9781020
	*I(p.Add(a, v(u(c))+112)) = 5072
	bc = Fn28923(m, l2, c+128, c+104, c+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto O
	}
	goto K
E:
	cr = Fn28920(m, l2, c+128, c+127)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = i(*B(p.Add(a, v(u(c))+127)))
	if a0 != 0 {
		goto b
	}
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 28, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, d) i)(m, l1, cr)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 3 {
		goto b
	}
	a5 = 1
	*B(p.Add(a, v(u(c))+127)) = b(a5)
	goto b
G:
	A = 0
	*I(p.Add(a, v(u(c))+52)) = A
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(A)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	aR = Fn28921(m, l2, c+128, c+32, c+127)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = i(*B(p.Add(a, v(u(c))+127)))
	if aT != 0 {
		goto b
	}
	aU = *I(p.Add(a, u(l1)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 3 {
		goto b
	}
	aY = 1
	*B(p.Add(a, v(u(c))+127)) = b(aY)
	goto b
D:
	aE = *I(p.Add(a, u(l1)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 168, 4)))
	x = m.T0[aF].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 12 < u(x) {
		goto n
	}
	if i(1)<<(uint(x)%32)&5248 == 0 {
		goto n
	}
	y = Fn28892(m, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 12 < u(y) {
		goto g
	}
	if i(1)<<(uint(y)%32)&6656 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+116)) = 9781020
	*I(p.Add(a, v(u(c))+112)) = 5072
	aI = m.G1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 1432, 8)))
	aK = Fn28922(m, l2, c+128, c+104, c+32, i(u(base.I32_wrap_i64(Q))>>19)&112|base.I32_wrap_i64(j(v(Q)>>30))&4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto P
	}
	goto I
F:
	ck = Fn28919(m, l2, c+128, c+127, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn28892(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 2 {
		goto Q
	}
	g = 0
o:
	az = i(*B(p.Add(a, v(u(c))+127)))
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aC = m.T0[aB].(func(*base.Module, i, j, i) i)(m, l1, ck, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+127)) = b(base.B2i32(2 < aC))
	goto b
Q:
	at = Fn28892(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 3 {
		g = 1
		goto o
	}
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = ax
	goto o
P:
	aM = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if z == 0 {
		goto R
	}
	aO = *I(p.Add(a, v(u(c))+104))
	m.T0[z].(func(*base.Module, i))(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto S
	}
R:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
S:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	be = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	if C == 0 {
		goto T
	}
	bg = *I(p.Add(a, v(u(c))+104))
	m.T0[C].(func(*base.Module, i))(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto U
	}
T:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
U:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bO = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if bP != 1 {
		goto V
	}
	G = 0
	*I(p.Add(a, v(u(c))+116)) = G
	*B(p.Add(a, v(u(c))+120)) = b(G)
	bQ = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bQ)
	a = m.M
V:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
M:
	*I(p.Add(a, v(u(c))+100)) = 9780912
	*I(p.Add(a, v(u(c))+96)) = 5069
	*I(p.Add(a, v(u(c))+88)) = 5070
	*I(p.Add(a, v(u(c))+112)) = 16044356
	h = 0
	bv = Fn28891(m, l2, c+104, h, h, 938199, h, c+88)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto W
	}
	*B(p.Add(a, v(u(c))+127)) = b(bv)
	bC = *I(p.Add(a, v(u(c))+100))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	if F == 0 {
		goto l
	}
	bD = *I(p.Add(a, v(u(c))+88))
	m.T0[F].(func(*base.Module, i))(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto X
	}
	goto l
W:
	bx = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	if E == 0 {
		goto Y
	}
	bz = *I(p.Add(a, v(u(c))+88))
	m.T0[E].(func(*base.Module, i))(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto Z
	}
Y:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto c
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, al, c, E, am, g, an, ao, ap, aq, ar, as, at, F, G, au i
	var av, aw, ax, ay, az, K, L, N, aA, l, s, O, P, aB, aC, aD i
	var aE, Q, aF, aG, aH, aI, R, aJ, aK, aL, aM, S, aN, aO, t, T i
	var aP, aQ, aR, aS, aT, U, aU, aV, aW, aX, V, aY, aZ, a0, a1, W i
	var a2, a3, a4, a5, X, a6, a7, a8, a9, Y, ba, bb, bc, bd, w, be i
	var Z, bf, bg, bh, aa, bi, bj, bk, bl, bm, ab, ac, bn, bo, x, bp i
	var bq, br, ad, bs, n, y, z, bt, bu, bv, o, q, bw, ae, bx, by i
	var bz, af, ag, bA, bB, bC, f, bD, r, bE, ah, bF, ai, bG, bH, bI i
	var bJ, aj, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX i
	var A, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc i
	var d, cd, ce, e, cf, cg, C, ch, ci, cj, h i
	var ck, cl, ak, cm, cn, co, cp j
	_, _, _, _ = bE, bT, b2, cd
	D = 0
	al = m.G0
	c = al - 640
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 1))) = b(E)
	*B(p.Add(a, v(u(c))+612)) = b(E)
	*I(p.Add(a, v(u(c))+608)) = D
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if an != 245 {
		goto n
	}
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 160, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, g, c+608)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if aq == 0 {
		goto o
	}
	e = 1
g:
	cf = i(*B(p.Add(a, v(u(c))+632)))
	if cf != 1 {
		h = e
		goto e
	}
	cg = i(*B(p.Add(a, v(u(c))+612)))
	if cg&1 != 0 {
		h = e
		goto e
	}
	C = *I(p.Add(a, v(u(c))+608))
	if C == 0 {
		h = e
		goto e
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	m.T0[ci].(func(*base.Module, i))(m, C)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	h = e
e:
	m.G0 = c + 640
	return h
b:
	cd = Fn17270(m, c+32)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	e = d
	goto g
p:
	cc = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(cc)
	d = 1
	goto b
q:
	cb = 1
	*B(p.Add(a, v(u(l0))+106)) = b(cb)
	d = f
	goto b
r:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, u(l2))) = ca
	d = f
	goto b
c:
	bV = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 1))))
	if bW != 1 {
		goto h
	}
	bX = i(*B(p.Add(a, v(u(c))+612)))
	if bX&1 != 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(c))+608))
	if A == 0 {
		goto h
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, A)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
h:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	b1 = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	if b1 == 0 {
		goto s
	}
	m.ExcPending = 1
a:
	return 0
l:
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = ak
	*J(p.Add(a, v(u(c))+36)) = ak
	by = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+32)) = by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	af = *I(p.Add(a, v(u(l0))+164))
	if af < 0 {
		goto t
	}
	ag = af
u:
	bA = Fn28908(m, c+608, l0+160, ag, c+32, 1, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	if bA == 0 {
		goto v
	}
	bC = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bC)
	d = 1
	goto b
n:
	G = 0
	*B(p.Add(a, v(u(c))+48)) = b(G)
	*I(p.Add(a, v(u(c))+44)) = G
	*I(p.Add(a, v(u(c))+40)) = 15060140
	*J(p.Add(a, v(u(c))+32)) = 0
	au = *I(p.Add(a, u(g)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 144, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, g, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	ay = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	L = 0
	if K != 0 {
		o = L
		q = L
		goto i
	}
	N = 0
	*I(p.Add(a, v(u(c))+604)) = N
	*B(p.Add(a, v(u(c))+603)) = b(N)
	aA = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aA+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+592)) = l
	*I(p.Add(a, v(u(c))+584)) = 9975864
	s = 0
	*I(p.Add(a, v(u(c))+588)) = s
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 246, 2))))
	*B(p.Add(a, v(u(c))+596)) = b(base.B2i32(O != s))
	if O == s {
		goto w
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6944, 4)))
	if P == 0 {
		goto x
	}
	*I(p.Add(a, v(u(c))+588)) = P
x:
	*I(p.Add(a, v(u(l))+v(k[1]))) = c + 584
w:
	*I(p.Add(a, v(u(c))+580)) = 10034828
	*I(p.Add(a, v(u(c))+576)) = 9773
	*I(p.Add(a, v(u(c))+568)) = 369753
	*I(p.Add(a, v(u(c))+572)) = c + 603
	*I(p.Add(a, v(u(c))+564)) = 9780912
	*I(p.Add(a, v(u(c))+560)) = 5069
	*I(p.Add(a, v(u(c))+552)) = 5070
	aB = Fn17268(m, aw, c+604, 1, c+568, c+552)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto y
	}
	if aB == 0 {
		goto z
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 72, 4)))
	aX = *I(p.Add(a, v(u(c))+564))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if V == 0 {
		goto A
	}
	aY = *I(p.Add(a, v(u(c))+552))
	m.T0[V].(func(*base.Module, i))(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto B
	}
A:
	a9 = *I(p.Add(a, v(u(c))+580))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if Y == 0 {
		goto C
	}
	ba = *I(p.Add(a, v(u(c))+568))
	m.T0[Y].(func(*base.Module, i))(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto D
	}
C:
	if aW != 3 {
		goto j
	}
	bd = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bd)
	w = 1
	be = i(*B(p.Add(a, v(u(c))+596)))
	if be != w {
		n = w
		goto m
	}
	Z = *I(p.Add(a, v(u(c))+592))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 6944, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	*I(p.Add(a, v(u(Z))+v(k[1]))) = bg
	n = w
m:
	y = 0
	z = *I(p.Add(a, v(u(c))+604))
	if z == y {
		o = n
		q = y
		goto i
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	m.T0[bu].(func(*base.Module, i))(m, z)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	o = n
	q = y
i:
	bw = i(*B(p.Add(a, v(u(c))+48)))
	if bw != 1 {
		goto E
	}
	ae = 0
	*I(p.Add(a, v(u(c))+44)) = ae
	*B(p.Add(a, v(u(c))+48)) = b(ae)
	bx = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, bx)
	a = m.M
E:
	if q == 0 {
		e = o
		goto g
	}
	goto l
o:
	as = *I(p.Add(a, v(u(l0))+116))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F == 0 {
		goto l
	}
	e = 0
	goto g
f:
	aS = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if aT != 1 {
		goto F
	}
	U = 0
	*I(p.Add(a, v(u(c))+44)) = U
	*B(p.Add(a, v(u(c))+48)) = b(U)
	aU = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aU)
	a = m.M
	*J(p.Add(a, v(u(c))+32)) = 0
F:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto c
y:
	aD = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	if Q == 0 {
		goto G
	}
	aF = *I(p.Add(a, v(u(c))+552))
	m.T0[Q].(func(*base.Module, i))(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto H
	}
G:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if R == 0 {
		goto I
	}
	aJ = *I(p.Add(a, v(u(c))+568))
	m.T0[R].(func(*base.Module, i))(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto J
	}
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4))) = 9975864
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 1))))
	if aM != 1 {
		goto K
	}
	S = *I(p.Add(a, v(u(c))+592))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 6944, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	*I(p.Add(a, v(u(S))+v(k[1]))) = aO
K:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4)))
	T = 0
	*I(p.Add(a, v(u(c))+604)) = T
	if t == T {
		goto L
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto M
	}
L:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto f
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto a
j:
	bh = i(*B(p.Add(a, v(u(c))+596)))
	if bh != 1 {
		goto N
	}
	aa = *I(p.Add(a, v(u(c))+592))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 6944, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	*I(p.Add(a, v(u(aa))+v(k[1]))) = bj
N:
	bk = i(*B(p.Add(a, v(u(c))+603)))
	if bk != 1 {
		goto O
	}
	bl = i(*H(p.Add(a, v(u(l0))+246)))
	if bl != 2 {
		goto P
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, u(l2))) = bm
Q:
	n = 0
	goto m
z:
	a1 = *I(p.Add(a, v(u(c))+564))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if W == 0 {
		goto R
	}
	a2 = *I(p.Add(a, v(u(c))+552))
	m.T0[W].(func(*base.Module, i))(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto S
	}
R:
	a5 = *I(p.Add(a, v(u(c))+580))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if X == 0 {
		goto j
	}
	a6 = *I(p.Add(a, v(u(c))+568))
	m.T0[X].(func(*base.Module, i))(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto T
	}
	goto j
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bs = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bs)
	goto Q
O:
	ab = 1
	ac = *I(p.Add(a, v(u(c))+604))
	bn = i(*B(p.Add(a, v(u(c))+632)))
	if bn != ab {
		goto k
	}
	bo = i(*B(p.Add(a, v(u(c))+612)))
	if bo&1 != 0 {
		goto k
	}
	x = *I(p.Add(a, v(u(c))+608))
	if x == 0 {
		goto k
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, x)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
k:
	*B(p.Add(a, v(u(c))+612)) = b(base.B2i32(ac == 0))
	ad = 1
	*B(p.Add(a, v(u(c))+632)) = b(ad)
	*I(p.Add(a, v(u(c))+608)) = ac
	o = ab
	q = ad
	goto i
d:
	bS = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = Fn17270(m, c+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto c
t:
	ag = bz
	goto u
v:
	f = 0
	bD = *I(p.Add(a, v(u(c))+44))
	r = *I(p.Add(a, v(u(c))+36))
	bE = base.B2i32(r < f)
	if r < f {
		goto U
	}
	ah = r
V:
	switch ah {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 246, 2))))
	switch bQ {
	case 0:
		goto Z
	case 1, 3:
		goto q
	case 2:
		goto r
	default:
		d = f
		goto b
	}
W:
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 2))))
	switch bL {
	case 0:
		goto aa
	case 1, 3:
		goto ab
	case 2:
		goto ac
	default:
		goto Y
	}
X:
	bF = *I(p.Add(a, v(u(c))+40))
	if r < f {
		goto ad
	}
	ai = c + 40
ae:
	bG = Fn28887(m, l1, ai)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	bI = Fn28892(m, bG)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	aj = 0
	if bI != 0 {
		d = aj
		goto b
	}
	bK = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bK)
	d = aj
	goto b
U:
	ah = bD
	goto V
ad:
	ai = bF
	goto ae
ab:
	bP = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bP)
	d = 0
	goto b
aa:
	*I(p.Add(a, v(u(c))+16)) = 369753
	Fn52178(m, 3966, 0, c+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	bO = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bO)
	d = 1
	goto b
ac:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	*I(p.Add(a, u(l2))) = bM
	d = 0
	goto b
Z:
	*I(p.Add(a, u(c))) = 369753
	Fn52178(m, 3967, 0, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	goto p
s:
	m.G0 = c
	b2 = Fn9042(m, i(co))
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn25232(m, 369753)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto af
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(b8)
	Fn9043(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	h = 1
	goto e
af:
	b5 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		{
			m.ExcTag = u(b5)
			m.ExcVals[0] = v(cp)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, ag, c, ah, L, ai, aj, t, ak, g, al, d, am, an, ao, ap i
	var aq, ar, as, at, au, av, n, aw, e, ax, ay, az, aA, aB, aC, aD i
	var aE, f, aF, aG, w, N, aH, x, O, h, P, y, aI, aJ, aK, Q i
	var l, aL, z, A, aM, aN, C, R, r, T, D, U, E, aO, F, G i
	var aP, H, K, aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, q, a7, a8, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, V, bn, bo, bp, bq, W, br, X, Y, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, Z, bL, bM, bN, bO, aa, bP, ab, ac, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ad i
	var ca, cb, cc, cd, ce, cf, cg, ae, ch, ci, cj, ck, cl, cm, cn, co i
	var cp, cq, af, cr i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	_, _, _, _, _, _, _, _, _, _, _, _ = aB, aS, aV, a8, bd, bi, bt, bJ, bR, b6, cm, co
	s = 0
	ag = m.G0
	c = ag - 208
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(s)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(s)
	*I(p.Add(a, v(u(c))+196)) = s
	*I(p.Add(a, v(u(c))+192)) = 15060140
	*J(p.Add(a, v(u(c))+184)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	t = m.T0[aj].(func(*base.Module, i, i) i)(m, L, c+184)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	g = Fn9646(m, c+28, 9359917)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	d = Fn12430(m, c+44, g, 16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, u(g)))
	at = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	au = Fn11009(m, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	n = Fn11138(m, c+28, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	e = Fn46546(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto q
	}
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aD {
		goto r
	}
	aE = *I(p.Add(a, u(n)))
	Fn9058(m, aE)
	a = m.M
r:
	if e != 0 {
		goto s
	}
	f = Fn9626(m, c+28)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = 0
	N = Fn64572(m, aG, 65536, w, w)
	a = m.M
	if N == w {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 2
t:
	aH = *I(p.Add(a, u(f)))
	x = 0
	O = Fn64572(m, aH, 2, x, x)
	a = m.M
	if O == x {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 13320
u:
	h = 0
v:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if P == 47 {
		goto g
	}
	if P == 92 {
		goto g
	}
	h = h + -1
	goto v
e:
	ae = *I(p.Add(a, k[3]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ae
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-12)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+ch)), 0, 4))) = ci
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cj {
		goto w
	}
	ck = *I(p.Add(a, v(u(d))+36))
	cl = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
w:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	cm = Fn8423(m, d+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto d
	}
	co = Fn8075(m, d+56)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto d
	}
	cq = i(*B(p.Add(a, v(u(c))+200)))
	if cq != 1 {
		goto x
	}
	af = 0
	*I(p.Add(a, v(u(c))+196)) = af
	*B(p.Add(a, v(u(c))+200)) = b(af)
	cr = *I(p.Add(a, v(u(c))+184))
	Fn9058(m, cr)
	a = m.M
x:
	m.G0 = c + 208
	return l1
y:
	cb = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < cb {
		goto z
	}
	cc = *I(p.Add(a, v(u(c))+16))
	cd = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
z:
	ce = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < ce {
		goto e
	}
	cf = *I(p.Add(a, v(u(c))+28))
	cg = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
	goto e
c:
	b8 = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))))
	if b9 != 1 {
		goto A
	}
	ad = 0
	*I(p.Add(a, v(u(c))+196)) = ad
	*B(p.Add(a, v(u(c))+200)) = b(ad)
	ca = *I(p.Add(a, v(u(c))+184))
	Fn9058(m, ca)
	a = m.M
A:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
d:
	return 0
n:
	an = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ao {
		goto B
	}
	ap = *I(p.Add(a, u(g)))
	aq = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto c
b:
	b5 = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = Fn15421(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto c
a:
	b1 = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto C
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 64, 4)))
	m.T0[b3].(func(*base.Module, i))(m, e)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto d
	}
C:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto b
D:
	bJ = Fn9629(m, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Z = d + 4
	Fn15195(m, c+28, Z, c+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = i(*S(p.Add(a, v(u(c))+39)))
	bN = *I(p.Add(a, v(u(c))+28))
	Fn15195(m, c+16, Z, c+207)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto h
	}
	if bM < 0 {
		goto E
	}
	aa = c + 28
F:
	bP = *I(p.Add(a, v(u(c))+20))
	ab = i(*S(p.Add(a, v(u(c))+27)))
	if ab < 0 {
		goto G
	}
	ac = ab
H:
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bR = Fn28756(m, l1, aa, ac, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto I
	}
	goto y
i:
	V = d + 4
	Fn15195(m, c+28, V, c+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = i(*S(p.Add(a, v(u(c))+39)))
	bp = *I(p.Add(a, v(u(c))+28))
	Fn15195(m, c+16, V, c+207)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto j
	}
	if bo < 0 {
		goto J
	}
	W = c + 28
K:
	br = *I(p.Add(a, v(u(c))+20))
	X = i(*S(p.Add(a, v(u(c))+27)))
	if X < 0 {
		goto L
	}
	Y = X
M:
	bs = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bt = Fn28756(m, l1, W, Y, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto N
	}
	bD = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bD {
		goto O
	}
	bE = *I(p.Add(a, v(u(c))+16))
	bF = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
O:
	bG = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bG {
		goto e
	}
	bH = *I(p.Add(a, v(u(c))+28))
	bI = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
	goto e
p:
	aB = Fn9639(m, d, 84561, 7)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto i
q:
	ay = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto P
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
P:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto b
s:
	o = Fn11138(m, c+28, 454617)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, e, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto Q
	}
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a5 {
		goto R
	}
	a6 = *I(p.Add(a, u(o)))
	Fn9058(m, a6)
	a = m.M
R:
	if a0 == 0 {
		goto S
	}
	q = Fn11138(m, c+28, 454617)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn46405(m, e, q, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto T
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bf {
		goto U
	}
	bg = *I(p.Add(a, u(q)))
	Fn9058(m, bg)
	a = m.M
U:
	bh = *I(p.Add(a, v(u(c))+16))
	bi = Fn8119(m, d, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
V:
	bk = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 64, 4)))
	m.T0[bl].(func(*base.Module, i))(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	goto i
g:
	y = 0
	if h != -9 {
		l = y
		goto f
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 1))))
	if aI != 112 {
		l = y
		goto f
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 0, 1))))
	if aJ != 108 {
		l = y
		goto f
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[6]))), 0, 1))))
	if aK == 95 {
		goto W
	}
	Q = 0
X:
	l = Q
f:
	if l == 0 {
		goto k
	}
	aL = *I(p.Add(a, u(f)))
	z = 0
	A = Fn64572(m, aL, 512, z, z)
	a = m.M
	if A == z {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = l
	aM = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aM
k:
	aN = *I(p.Add(a, u(f)))
	C = 0
	R = Fn64572(m, aN, 128, C, C)
	a = m.M
	if R == C {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 4776
Y:
	r = 32
Z:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[7]))), 0, 1))))
	if T == 47 {
		goto l
	}
	if T == 92 {
		goto l
	}
	D = -1
	U = r + D
	if U != D {
		r = U
		goto Z
	}
	E = D
aa:
	aO = *I(p.Add(a, u(f)))
	F = 0
	G = Fn64572(m, aO, 64, F, F)
	a = m.M
	if G == F {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 31 - E
	*I(p.Add(a, u(G))) = E + 517836
ab:
	aP = *I(p.Add(a, u(f)))
	H = 0
	K = Fn64572(m, aP, 256, H, H)
	a = m.M
	if K == H {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 7
	*I(p.Add(a, u(K))) = 203116
ac:
	aQ = Fn11009(m, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto m
	}
	*I(p.Add(a, u(c))) = aQ
	aS = Fn9627(m, f, 13320, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto m
	}
	goto D
W:
	Q = 305676
	goto X
m:
	aU = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn9629(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
l:
	E = r
	goto aa
Q:
	a2 = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a3 {
		goto ad
	}
	a4 = *I(p.Add(a, u(o)))
	Fn9058(m, a4)
	a = m.M
ad:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
S:
	bd = Fn9639(m, d, 84561, 7)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto V
T:
	ba = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bb {
		goto ae
	}
	bc = *I(p.Add(a, u(q)))
	Fn9058(m, bc)
	a = m.M
ae:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
j:
	bz = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < bA {
		goto af
	}
	bB = *I(p.Add(a, v(u(c))+28))
	bC = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto b
N:
	bv = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bw {
		goto ag
	}
	bx = *I(p.Add(a, v(u(c))+16))
	by = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bx, by&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto j
J:
	W = bp
	goto K
L:
	Y = br
	goto M
h:
	bX = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < bY {
		goto ah
	}
	bZ = *I(p.Add(a, v(u(c))+28))
	b0 = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
I:
	bT = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bU {
		goto ai
	}
	bV = *I(p.Add(a, v(u(c))+16))
	bW = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto h
E:
	aa = bN
	goto F
G:
	ac = bP
	goto H
	goto d
}
func Fn18746(m *base.Module, l0 int32) int32 {
	a := m.M
	var aB, b, aC, aD, aE, aF, aG, aH, V, W, aI, aJ, aK, aL, h, aM i
	var aN, aO, aP, aQ, l, aR, aS, aT, aU, aV, X, aW, aX, f, aY, aZ i
	var x, a0, Y, a1, a2, o, a3, Z, a4, aa, y, a5, ab, a6, z, a7 i
	var ac, a8, a9, ba, q, bb, bc, r, bd, ad, be, ae, A, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, af, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, d, bQ, ag, bR, C, ah, bS, D, ai, e, aj, E, bT i
	var bU, bV, ak, g, bW, F, G, bX, bY, H, al, s, am, K, an, L i
	var bZ, N, O, b0, P, Q, b1, b2, t, b3, ao, ap, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, n, cx, cy, R, cz, cA, cB i
	var aq, cC, cD, c, cE, w, ar, as, at, cF, T, au, av, aw, ax, cG i
	var U, ay, cH i
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, az, aA, cT, cU, cV j
	var cW j
	_, _, _, _, _, _ = a3, bd, b3, b4, b7, ch
	aB = m.G0
	b = aB - 128
	m.G0 = b
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aC != 0 {
		goto f
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	Fn23920(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	V = aH + 776
	W = 0
	Fn15023(m, V, W, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15023(m, V, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if aM < 0 {
		goto q
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = aN
	cI = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = cI
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aR < 0 {
		goto s
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = aS
	cJ = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = cJ
t:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8964, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	if aW == 0 {
		goto g
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	f = aX
u:
	if f == 0 {
		goto g
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4)))
	Fn7974(m, b+68, 1517019, b+24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	x = Fn7953(m, b+68, 1409169, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto h
	}
	Y = x + 8
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = a1
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = cK
	*J(p.Add(a, u(x))) = 0
	*I(p.Add(a, u(Y))) = 0
	a2 = *I(p.Add(a, v(u(b))+8))
	o = i(*S(p.Add(a, v(u(b))+19)))
	a3 = base.B2i32(o < 0)
	if o < 0 {
		goto v
	}
	Z = b + 8
w:
	a4 = *I(p.Add(a, v(u(b))+12))
	if o < 0 {
		goto x
	}
	aa = o
y:
	y = Fn7953(m, b+80, Z, aa)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto i
	}
	ab = y + 8
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = a6
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = cL
	*J(p.Add(a, u(y))) = 0
	*I(p.Add(a, u(ab))) = 0
	z = Fn7953(m, b+96, 1550077, 2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto j
	}
	ac = z + 8
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = a8
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = cM
	*J(p.Add(a, u(z))) = 0
	*I(p.Add(a, u(ac))) = 0
	a9 = *I(p.Add(a, v(u(f))+200))
	ba = *I(p.Add(a, v(u(f))+204))
	q = Fn9782(m, b+56, a9, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto k
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = i(*S(p.Add(a, v(u(b))+67)))
	bd = base.B2i32(r < 0)
	if r < 0 {
		goto z
	}
	ad = q
A:
	be = *I(p.Add(a, v(u(b))+60))
	if r < 0 {
		goto B
	}
	ae = r
C:
	A = Fn7953(m, b+40, ad, ae)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto D
	}
	af = A + 8
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = bA
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = cS
	*J(p.Add(a, u(A))) = 0
	*I(p.Add(a, u(af))) = 0
	bB = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < bB {
		goto E
	}
	bC = *I(p.Add(a, u(q)))
	bD = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
E:
	bE = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bE {
		goto F
	}
	bF = *I(p.Add(a, v(u(b))+40))
	bG = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
F:
	bH = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < bH {
		goto G
	}
	bI = *I(p.Add(a, v(u(b))+96))
	bJ = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
G:
	bK = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < bK {
		goto H
	}
	bL = *I(p.Add(a, v(u(b))+80))
	bM = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
H:
	bN = i(*S(p.Add(a, v(u(b))+79)))
	if -1 < bN {
		goto I
	}
	bO = *I(p.Add(a, v(u(b))+68))
	bP = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
I:
	d = Fn9626(m, b+40)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	ag = *I(p.Add(a, v(u(f))+232))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = 0
	ah = Fn64572(m, bR, 65536, C, C)
	a = m.M
	if ah == C {
		goto J
	}
	if ag == 1 {
		goto K
	}
	az = 1
L:
	if ag != 0 {
		goto M
	}
	aA = 3
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = aA
J:
	bS = *I(p.Add(a, u(d)))
	D = 0
	ai = Fn64572(m, bS, 2, D, D)
	a = m.M
	if ai == D {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 15116
O:
	e = 40
P:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 1))))
	if aj == 47 {
		goto l
	}
	if aj == 92 {
		goto l
	}
	e = e + -1
	goto P
f:
	m.G0 = b + 128
	return l0
m:
	goto f
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aO = *I(p.Add(a, u(h)))
	aP = *I(p.Add(a, v(u(h))+4))
	Fn7948(m, b+24, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
g:
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < cq {
		goto R
	}
	cr = *I(p.Add(a, v(u(b))+8))
	cs = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cr, cs&2147483647)
	a = m.M
R:
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ct {
		goto S
	}
	cu = *I(p.Add(a, v(u(b))+24))
	cv = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
S:
	cw = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	Fn18604(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(n))+1024))
	Fn25478(m, R)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1084, 4)))
	Fn23201(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aq = 0
	*I(p.Add(a, v(u(R))+1084)) = aq
	cC = *I(p.Add(a, v(u(n))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 132, 4))) = aq
	Fn24135(m, n)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(n))+12))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if 999999 < u(cE) {
		goto T
	}
	w = *I(p.Add(a, u(c)))
	if w == 0 {
		goto n
	}
	ar = w + 8
	*I(p.Add(a, v(u(c))+4)) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	at = 0
	*I(p.Add(a, u(w))) = at
	cF = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+24)) = cF - ar
	if as == at {
		goto n
	}
	T = as
U:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, T)
	a = m.M
	if au != 0 {
		T = au
		goto U
	}
n:
	goto m
d:
	cm = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cn {
		goto V
	}
	co = *I(p.Add(a, v(u(b))+24))
	cp = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, co, cp&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
s:
	aT = *I(p.Add(a, u(l)))
	aU = *I(p.Add(a, v(u(l))+4))
	Fn7948(m, b+8, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	goto t
W:
	ch = Fn9629(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	cj = i(*S(p.Add(a, v(u(b))+123)))
	if -1 < cj {
		goto X
	}
	ck = *I(p.Add(a, v(u(b))+112))
	cl = *I(p.Add(a, v(u(b))+120))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
X:
	f = aY
	goto u
b:
	cd = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < ce {
		goto Y
	}
	cf = *I(p.Add(a, v(u(b))+8))
	cg = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto d
h:
	bw = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bx {
		goto Z
	}
	by = *I(p.Add(a, v(u(b))+68))
	bz = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, by, bz&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto b
i:
	bs = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < bt {
		goto aa
	}
	bu = *I(p.Add(a, v(u(b))+80))
	bv = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto h
v:
	Z = a2
	goto w
x:
	aa = a4
	goto y
j:
	bo = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < bp {
		goto ab
	}
	bq = *I(p.Add(a, v(u(b))+96))
	br = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, bq, br&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto i
k:
	bk = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bl {
		goto ac
	}
	bm = *I(p.Add(a, v(u(b))+40))
	bn = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto j
D:
	bg = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 67, 1))))
	if -1 < bh {
		goto ad
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bj = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto k
z:
	ad = bc
	goto A
B:
	ae = be
	goto C
c:
	b9 = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	if -1 < ca {
		goto ae
	}
	cb = *I(p.Add(a, v(u(b))+112))
	cc = *I(p.Add(a, v(u(b))+120))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
ae:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto b
K:
	az = 2
	goto L
M:
	aA = az
	goto N
l:
	E = 0
	if e == 33 {
		goto af
	}
	if e != 22 {
		g = E
		goto e
	}
af:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[9]))), 0, 1))))
	if bT != 112 {
		g = E
		goto e
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 1))))
	if bU != 108 {
		g = E
		goto e
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 1))))
	if bV == 95 {
		goto ag
	}
	ak = 0
ah:
	g = ak
e:
	if g == 0 {
		goto o
	}
	bW = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, bW, 512, F, F)
	a = m.M
	if G == F {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = g
	bX = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = bX
o:
	bY = *I(p.Add(a, u(d)))
	H = 0
	al = Fn64572(m, bY, 128, H, H)
	a = m.M
	if al == H {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 1687
ai:
	s = 40
aj:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[8]))), 0, 1))))
	if am == 47 {
		goto p
	}
	if am == 92 {
		goto p
	}
	K = -1
	an = s + K
	if an != K {
		s = an
		goto aj
	}
	L = K
ak:
	bZ = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, bZ, 64, N, N)
	a = m.M
	if O == N {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 39 - L
	*I(p.Add(a, u(O))) = L + 511466
al:
	b0 = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, b0, 256, P, P)
	a = m.M
	if Q == P {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 35
	*I(p.Add(a, u(Q))) = 342367
am:
	b1 = *I(p.Add(a, v(u(b))+116))
	b2 = *I(p.Add(a, v(u(b))+112))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	b3 = base.B2i32(t < 0)
	if t < 0 {
		goto an
	}
	ao = b + 112
ao:
	*I(p.Add(a, v(u(b))+4)) = ao
	if t < 0 {
		goto ap
	}
	ap = t
aq:
	*I(p.Add(a, u(b))) = ap
	b4 = Fn9627(m, d, 15116, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto ar
	}
	goto W
ag:
	ak = 305676
	goto ah
ar:
	b6 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b7 = Fn9629(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto c
p:
	L = s
	goto ak
an:
	ao = b2
	goto ao
ap:
	ap = b1
	goto aq
T:
	av = *I(p.Add(a, u(c)))
	if av == 0 {
		goto as
	}
	aw = 0
	*I(p.Add(a, u(c))) = aw
	*I(p.Add(a, v(u(c))+24)) = aw
	ax = 18399584
	*I(p.Add(a, v(u(c))+8)) = ax
	*I(p.Add(a, v(u(c))+4)) = ax
	cG = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = cG
	U = av
at:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn9058(m, U)
	a = m.M
	if ay != 0 {
		U = ay
		goto at
	}
as:
	goto m
Q:
	return 0
}
func Fn23643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, c, V, W, aX, X, aY, aZ, t, h, a0, Y, Z, a1, w, a2 i
	var a3, k, a4, d, x, aa, ab, e, a5, ac, a6, ad, a7, a8, a9, ae i
	var ba, af, bb, bc, bd, be, bf, ag, ah, bg, bh, ai, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, aj, y, bu, z, ak, bv, al, bw i
	var am, an, ao, o, q, ap, aq, bx, by, ar, A, as, bz, bA, C, at i
	var bB, bC, bD, bE, bF, au, bG, bH, bI, av, bJ, r, bK, bL, bM, bN i
	var aw, ax, bO, bP, ay, D, az, bQ, bR, bS, bT, bU, aA, bV, E, g i
	var aB, F, aC, G, aD, aE, bW, aF, aG, H, aH, K, l, s, aI, L i
	var N, aJ, aK, aL, aM, f, bX, bY, bZ, b0, aN, O, b1, b2, aO, P i
	var aP, Q, b3, b4, b5, aQ, R, S, b6, b7, b8, b9 i
	var ca, n, cb, cc, aR, aS, aT, cd, ce, cf, T, cg, ch, aU, ci, cj j
	var ck, cl, cm, U, cn, co, cp, cq, cr, aV j
	_, _, _, _, _, _ = bs, bM, bO, bT, bZ, b7
	aW = m.G0
	c = aW - 64
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if V != 0 {
		t = V
		goto k
	}
	W = Fn9012(m, 24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	X = Fn23537(m, W, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+28)) = X
	t = X
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	n = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = n | 2199023255552
	if l1 == h {
		goto f
	}
	if u(h) <= u(l1) {
		goto m
	}
	Fn23495(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Y = 0
	Z = h
n:
	a1 = *I(p.Add(a, v(u(l0))+28))
	w = Z + -1
	a2 = Fn23549(m, a1, w)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 16, 8)))
	k = base.I32_wrap_i64(j(v(cb)>>9))&1073741823 + Y
	if u(l1) < u(w) {
		Y = k
		Z = w
		goto n
	}
	if k == 0 {
		goto o
	}
	a4 = *I(p.Add(a, v(u(l0))+8))
	cc = *J(p.Add(a, v(u(l0))+16))
	base.MemoryFill(m, a4+base.I32_wrap_i64(j(v(cc)>>9))&1073741823-k, i(255), k)
o:
	if k == 0 {
		goto p
	}
	aR = *J(p.Add(a, v(u(l0))+16))
	aS = 9
	*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_u((base.I32_wrap_i64(j(v(aR)>>(uint(aS)%64)))-k)&1073741823)<<(uint(aS)%64) | aR&-4947802324481
p:
	d = *I(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 2199023255595
	aT = 0
	*J(p.Add(a, v(u(c))+12)) = aT
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aT
	*I(p.Add(a, v(u(c))+8)) = 10279472
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(l1) <= u(x) {
		goto q
	}
	aa = x
r:
	ab = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+16)) = ab + 1
	e = Fn23549(m, d, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = ac
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = cd&-9007199254740992 | 11
	ce = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(e))+16)) = ce
	*I(p.Add(a, u(e))) = 10278312
	a6 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(e))+4)) = a6
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ad
	a7 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(e))+24)) = a7
	a8 = i(*B(p.Add(a, v(u(c))+29)))
	if a8&2 == ad {
		goto g
	}
	a9 = *I(p.Add(a, v(u(c))+36))
	if ac|a9 == 0 {
		goto g
	}
	ae = Fn9012(m, 24)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto e
	}
	af = Fn23618(m, ae, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto s
	}
	*I(p.Add(a, v(u(e))+28)) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = af
	Fn23635(m, c+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto h
	}
	T = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(e))+16)) = T
	if T&549755813376 == 0 {
		goto g
	}
	be = Fn52206(m, base.I32_wrap_i64(j(v(T)>>9))&1073741823+11, 8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	ag = be + 9
	*I(p.Add(a, v(u(e))+8)) = ag
	cg = *J(p.Add(a, v(u(c))+24))
	ah = base.I32_wrap_i64(j(v(cg)>>9)) & 1073741823
	if ah == 0 {
		goto t
	}
	bg = *I(p.Add(a, v(u(c))+16))
	base.MemoryCopy(m, ag, bg, ah)
t:
	bh = *I(p.Add(a, v(u(e))+8))
	ch = *J(p.Add(a, v(u(e))+16))
	aU = 9
	ai = 1073741823
	bi = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(bh+base.I32_wrap_i64(j(v(ch)>>(uint(aU)%64)))&ai)), 0, 1))) = b(bi)
	bj = *I(p.Add(a, v(u(e))+8))
	ci = *J(p.Add(a, v(u(e))+16))
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bj+base.I32_wrap_i64(j(v(ci)>>(uint(aU)%64)))&ai+1)), 0, 1))) = b(bk)
	bl = *I(p.Add(a, v(u(e))+8))
	bm = *I(p.Add(a, v(u(c))+36))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 16, 4)))
	Fn23538(m, e, bl, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto h
	}
	cl = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = cl & -9
g:
	*I(p.Add(a, u(e))) = 10279472
	aj = aa + 1
	if aj != l1 {
		aa = aj
		goto r
	}
c:
	b7 = Fn23553(m, c+8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cr = *J(p.Add(a, v(u(l0))+16))
	aV = 496
	if cr&aV == aV {
		goto f
	}
	b9 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4))) = l1
f:
	m.G0 = c + 64
	return
l:
	aZ = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, W, 24)
	a = m.M
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
a:
	return
u:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	O = L << 2
	if O == 0 {
		goto v
	}
	base.MemoryFill(m, aN, i(0), O)
v:
	*I(p.Add(a, v(u(f))+8)) = aN + O
	b1 = *I(p.Add(a, v(u(f))+4))
	b2 = *I(p.Add(a, v(u(d))+4))
	aO = *I(p.Add(a, u(d)))
	P = b2 - aO
	aP = b1 - P
	if P == 0 {
		goto w
	}
	base.MemoryCopy(m, aP, aO, P)
w:
	Q = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = aP
	*I(p.Add(a, v(u(f))+4)) = Q
	b3 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(d))+4)) = b3
	*I(p.Add(a, v(u(f))+8)) = Q
	b4 = *I(p.Add(a, v(u(d))+8))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(d))+8)) = b5
	*I(p.Add(a, u(f))) = Q
	*I(p.Add(a, v(u(f))+12)) = b4
	aQ = *I(p.Add(a, v(u(f))+4))
	R = *I(p.Add(a, v(u(f))+8))
	if aQ == R {
		goto x
	}
	*I(p.Add(a, v(u(f))+8)) = R + (aQ-R+3)&-4
x:
	S = *I(p.Add(a, u(f)))
	if S == 0 {
		goto y
	}
	b6 = *I(p.Add(a, v(u(f))+12))
	Fn9018(m, S, b6-S)
	a = m.M
y:
	goto c
z:
	if u(l) <= u(g) {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = K + g<<2
	goto c
b:
	bY = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = Fn23553(m, c+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
q:
	if u(x) <= u(l1) {
		goto c
	}
	D = l1
A:
	az = Fn23549(m, d, D)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, az)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = D + 1
	bV = *I(p.Add(a, v(u(d))+16))
	if u(aA) < u(bV) {
		D = aA
		goto A
	}
	E = i(u(l1) >> 4)
	g = E + 1
	aB = *I(p.Add(a, v(u(d))+4))
	F = *I(p.Add(a, u(d)))
	aC = (aB - F) >> 2
	if u(aC) <= u(g) {
		K = F
		l = aC
		s = aB
		goto B
	}
	G = E<<2 + 4
	aD = F
	aE = g
C:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aD+G)), 0, 4)))
	Fn9058(m, bW)
	a = m.M
	aF = aE + 1
	aG = *I(p.Add(a, v(u(d))+4))
	H = *I(p.Add(a, u(d)))
	aH = (aG - H) >> 2
	if u(aF) < u(aH) {
		G = G + 4
		aD = H
		aE = aF
		goto C
	}
	K = H
	l = aH
	s = aG
B:
	*I(p.Add(a, v(u(d))+16)) = l1
	if u(E) < u(l) {
		goto z
	}
	aI = *I(p.Add(a, v(u(d))+8))
	L = g - l
	if u((aI-s)>>2) < u(L) {
		goto D
	}
	N = L << 2
	if N == 0 {
		goto E
	}
	base.MemoryFill(m, s, i(0), N)
E:
	*I(p.Add(a, v(u(d))+4)) = s + N
	goto c
m:
	y = i(u(base.I32_wrap_i64(n))>>4) & 31
	switch y + -2 {
	case 0, 2:
		goto F
	default:
	}
	*J(p.Add(a, v(u(l0))+16)) = n | 10995116277760
d:
	au = h - l1
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = l0
	*I(p.Add(a, v(u(c))+8)) = 10279472
	cn = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+24)) = cn&-9007199254740992 | 2199023255595
	bG = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 108, 4)))
	m.T0[bH].(func(*base.Module, i, i))(m, l0, c+8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto i
	}
	co = *J(p.Add(a, v(u(c))+24))
	if co&496 != 48 {
		goto j
	}
	av = *I(p.Add(a, v(u(l0))+28))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	r = Fn23549(m, av, bJ+-1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto i
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aw == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = r
H:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	if ax == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4))) = r
j:
	bO = Fn23553(m, c+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	ay = au + 1
	if ay != 0 {
		au = ay
		goto G
	}
	goto f
e:
	br = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = Fn23508(m, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto b
s:
	bc = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, ae, 24)
	a = m.M
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto e
h:
	bp = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn23644(m, c+44, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto e
F:
	bu = *I(p.Add(a, v(u(t))+16))
	if bu == 0 {
		goto I
	}
	z = base.I32_wrap_i64(j(v(n)>>9)) & 1073741823
	if z != 0 {
		goto J
	}
I:
	if y == 4 {
		goto K
	}
	ak = 16
L:
	bv = *I(p.Add(a, v(u(l0))+8))
	o = base.I32_wrap_i64(j(v(n)>>9)) & 1073741823
	q = bv
	ap = ak * (l1 - h)
	aq = 0
M:
	bx = 0
	by = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	if q != 0 {
		goto N
	}
	ar = bx
O:
	A = (aq + ap) << 5
	as = A + o
	bz = Fn52207(m, by, ar, as+9, 8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	C = bz + 9
	*I(p.Add(a, v(u(l0))+8)) = C
	if A == 0 {
		goto P
	}
	base.MemoryFill(m, C+o, i(255), A)
P:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+as+-1)), 0, 1))) = b(at)
	if o == at {
		goto Q
	}
	cm = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cm & -9
	bB = *I(p.Add(a, v(u(l0))+8))
	if q == bB {
		goto d
	}
	Fn23541(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *I(p.Add(a, v(u(l0))+8))
	Fn23538(m, l0, bD, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto d
J:
	al = *I(p.Add(a, v(u(l0))+8))
	bw = Fn9478(m, al+z)
	a = m.M
	am = bw + 1
	if y == 4 {
		goto R
	}
	an = 16
S:
	ao = an * (l1 - h)
	if u(ao) < u(am) {
		goto d
	}
	o = z
	q = al
	ap = ao
	aq = am
	goto M
K:
	ak = 21
	goto L
R:
	an = 21
	goto S
N:
	ar = q + -9
	goto O
Q:
	bF = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4))) = 0
	U = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = U & -9
	if U&549755813376 == 2048 {
		goto d
	}
	*J(p.Add(a, v(u(l0))+16)) = U&-4947802324489 | 2048
	goto d
i:
	bL = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = Fn23553(m, c+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
D:
	aJ = aI - K
	aK = aJ >> 1
	if u(g) < u(aK) {
		goto T
	}
	aL = g
U:
	if u(aJ) < 2147483644 {
		goto V
	}
	aM = 1073741823
W:
	f = Fn23645(m, c+44, aM, l, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto u
T:
	aL = aK
	goto U
V:
	aM = aL
	goto W
}
func Fn25262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aU, g, af, f, ag, aV, aW, aX, aY, ah, ai, aj, aZ, a0, a1, a2 i
	var N, a3, a4, a5, a6, a7, ak, a8, a9, al, ba, am, z, bb, O, bc i
	var bd, be, k, s, bf, bg, bh, bi, bj, bk, P, t, A, bl, bm, bn i
	var bo, bp, bq, an, br, ao, bs, bt, bu, ap, aq, bv, bw, bx, by, w i
	var bz, bA, C, bB, Q, bC, bD, bE, c, bF, ar, bG, bH, as, at, bI i
	var R, bJ, bK, bL, bM, r, bN, au, av, aw, ax, ay, az, E, bO, S i
	var bP, bQ, bR, e, bS, T, bT, bU, aA, U, bV, aB, bW, aC, bX, n i
	var bY, bZ, b0, b1, F, b2, b3, b4, b5, G, b6, b7, aD, aE, b8, K i
	var b9, ca, cb, cc, V, cd, ce, cf, cg, ch, ci, aF, cj, ck, cl, x i
	var cm, cn, co, aG, cp, cq, cr, cs, ct, cu, l, aH i
	var o, W, cv, cw, aI, cx, y, X, aJ, Y, cy, cz, cA, cB, Z, aa j
	var ab, aK, cC, cD j
	var L, aL, aM, aN, ac, q, cE, ad, aO, aP, aQ, cF, aR, aS, aT, cG d
	var ae, cH, cI, cJ, cK, cL, cM d
	_, _ = a1, a6
	aU = m.G0
	g = aU - 32
	m.G0 = g
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	if af != 0 {
		aH = af
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto h
	}
	ah = *I(p.Add(a, v(u(f))+12))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 300, 4)))
	P = ah + 372
	t = ai + 272
	A = ai
d:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bm = Fn27411(m, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	Fn25249(m, bm, bo+bp<<2, t)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if an == 0 {
		goto i
	}
	br = *I(p.Add(a, v(u(f))+44))
	ao = *I(p.Add(a, v(u(f))+40))
	W = 0
	*J(p.Add(a, v(u(f))+40)) = W
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 8))) = W
	*I(p.Add(a, v(u(f))+40)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = an
	*I(p.Add(a, v(u(g))+16)) = ao
	*I(p.Add(a, v(u(g))+20)) = br
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = bs
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 8)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
	if cw != W {
		ap = 0
		goto j
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	ap = bu
j:
	aq = Fn25263(m, l0, g+16, l4, l2, l6, bt, f, -1, l3, cv, ap&1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(g))+24))
	if bw == 0 {
		goto k
	}
	*I(p.Add(a, v(u(g))+24)) = 0
k:
	Fn18667(m, l0, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(f))+8))
	w = Fn25258(m, l0, aq, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = *J(p.Add(a, v(u(f))+104))
	if base.B2i32(aI == 0) == 0 {
		goto l
	}
	l = w
c:
	*I(p.Add(a, v(u(l1))+124)) = l
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 8))) = cL
	cM = *D(p.Add(a, v(u(l))+56))
	*D(p.Add(a, v(u(l))+16)) = cM
	aH = l
g:
	m.G0 = g + 32
	return aH
h:
	aj = *I(p.Add(a, v(u(f))+16))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, aj)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(f))+16))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 80, 1))))
	if a3 != 1 {
		goto m
	}
	a4 = *I(p.Add(a, u(N)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, N)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(f))+16))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 40, 4)))
	al = m.T0[a9].(func(*base.Module, i) i)(m, ak)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 300, 4)))
		P = al + 372
		t = am + 272
		A = am
		goto d
	}
a:
	return 0
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	O = *I(p.Add(a, v(u(z))+4))
	if u(bb-O) < 104 {
		goto n
	}
	*I(p.Add(a, v(u(z))+4)) = O + 104
	k = O
o:
	if k == 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8))) = -1
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 1))) = b(s)
	*I(p.Add(a, v(u(k))+68)) = s
	bf = 1
	*B(p.Add(a, v(u(k))+64)) = b(bf)
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = s
	bg = m.G1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+380)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	o = 0
	*J(p.Add(a, v(u(k))+4)) = o
	*I(p.Add(a, u(k))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(k+20)), 0, 8))) = o
	*J(p.Add(a, v(u(k))+40)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(k+56)), 0, 8))) = o
	*J(p.Add(a, v(u(k))+76)) = o
	bj = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(k+84)), 0, 2))) = h(bj)
	*I(p.Add(a, v(u(k))+86)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(k+89)), 0, 4))) = s
p:
	bk = *I(p.Add(a, v(u(f))+12))
	P = bk + 372
	t = k
	A = 0
	goto d
n:
	bc = Fn52150(m, z, 104)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		k = bc
		goto o
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l3 == 0 {
		goto b
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	if bN != 0 {
		goto b
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if au != 29 {
		ay = au
		goto q
	}
	av = l6
r:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 96, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if ax == 29 {
		av = aw
		goto r
	}
	ay = ax
q:
	if l5 != 0 {
		goto b
	}
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(f))+36))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	S = *I(p.Add(a, v(u(E))+4))
	if u(bO-S) < 136 {
		goto s
	}
	*I(p.Add(a, v(u(E))+4)) = S + 136
	e = S
t:
	if e != 0 {
		goto u
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	U = bS & -3
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4))) = -1
	*I(p.Add(a, v(u(e))+108)) = l2
	*I(p.Add(a, v(u(e))+104)) = A + 272
	*I(p.Add(a, v(u(e))+100)) = A
	*I(p.Add(a, v(u(e))+96)) = az
	bV = 34
	*B(p.Add(a, u(e))) = b(bV)
	aB = 0
	*B(p.Add(a, v(u(e))+112)) = b(aB)
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 2, 1))))
	aC = 2
	bX = bW&aC | U
	*B(p.Add(a, v(u(e))+2)) = b(bX)
	n = *I(p.Add(a, v(u(f))+36))
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	*D(p.Add(a, v(u(e))+56)) = cH
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*D(p.Add(a, v(u(e))+64)) = cI
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 8)))
	*D(p.Add(a, v(u(e))+72)) = cJ
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 8)))
	*D(p.Add(a, v(u(e))+80)) = cK
	cC = *J(p.Add(a, v(u(n))+40))
	*J(p.Add(a, v(u(e))+40)) = cC
	bY = i(*B(p.Add(a, v(u(n))+1)))
	*B(p.Add(a, v(u(e))+1)) = b(bY)
	bZ = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, v(u(e))+4)) = bZ
	b0 = i(*B(p.Add(a, v(u(n))+2)))
	*I(p.Add(a, v(u(e))+4)) = aB
	b1 = b0&aC | U
	*B(p.Add(a, v(u(e))+2)) = b(b1)
	l = e
	goto c
l:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	cx = *J(p.Add(a, v(u(f))+96))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Q = *I(p.Add(a, v(u(C))+4))
	if u(bB-Q) < 136 {
		goto w
	}
	*I(p.Add(a, v(u(C))+4)) = Q + 136
	c = Q
x:
	if c != 0 {
		goto y
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	at = bF & -3
z:
	bI = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bI)
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = R
	*B(p.Add(a, v(u(c))+121)) = b(bA)
	*B(p.Add(a, v(u(c))+120)) = b(R)
	*J(p.Add(a, v(u(c))+112)) = aI
	*J(p.Add(a, v(u(c))+104)) = cx
	*I(p.Add(a, v(u(c))+96)) = w
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = bK
	bL = i(*B(p.Add(a, v(u(w))+2)))
	bM = bL&2 | at
	*B(p.Add(a, v(u(c))+2)) = b(bM)
	r = *I(p.Add(a, v(u(c))+96))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 8)))
	if base.F64_ge(L, d(0)) == R {
		ac = d(-1)
		goto e
	}
	cy = *J(p.Add(a, v(u(c))+112))
	aL = base.F64_convert_i64_u(cy)
	if base.F64_le(L, aL) != 0 {
		ac = d(0)
		goto e
	}
	cz = *J(p.Add(a, v(u(c))+104))
	aM = base.F64_convert_i64_u(cz)
	if base.F64_gt(L, aM) != 0 {
		goto A
	}
	aN = L
B:
	ac = base.F64_sub(aN, aL)
e:
	*D(p.Add(a, v(u(c))+56)) = ac
	q = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 8)))
	if base.F64_lt(q, d(0)) == 0 {
		goto C
	}
	cE = *D(p.Add(a, v(u(r))+64))
	*D(p.Add(a, v(u(c))+64)) = cE
	ae = d(-1e+12)
f:
	*D(p.Add(a, v(u(c))+72)) = ae
	l = c
	goto c
w:
	bC = Fn52150(m, C, 136)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		c = bC
		goto x
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(ar)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = y
	X = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = X
	*J(p.Add(a, v(u(c))+80)) = y
	*J(p.Add(a, v(u(c))+72)) = X
	*J(p.Add(a, v(u(c))+64)) = X
	aJ = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = aJ
	*I(p.Add(a, v(u(c))+48)) = ar
	*J(p.Add(a, v(u(c))+40)) = y
	Y = 1
	*J(p.Add(a, v(u(c))+32)) = Y
	*J(p.Add(a, v(u(c))+24)) = Y
	*J(p.Add(a, v(u(c))+16)) = aJ
	*J(p.Add(a, v(u(c))+4)) = y
	bG = 255
	*B(p.Add(a, v(u(c))+3)) = b(bG)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = y
	bH = i(*B(p.Add(a, v(u(c))+2)))
	as = bH & -4
	*B(p.Add(a, v(u(c))+2)) = b(as)
	at = as
	goto z
A:
	aN = aM
	goto B
C:
	ad = *D(p.Add(a, v(u(r))+56))
	if base.F64_lt(ad, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = q
		ae = q
		goto f
	}
	cA = *J(p.Add(a, v(u(c))+104))
	aO = base.F64_div(base.F64_convert_i64_u(cA), ad)
	aP = d(1)
	if base.F64_lt(aO, aP) != 0 {
		goto D
	}
	aQ = aP
E:
	cF = *D(p.Add(a, v(u(r))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(aQ, base.F64_sub(cF, q)), q)
	cB = *J(p.Add(a, v(u(c))+112))
	aR = base.F64_div(base.F64_convert_i64_u(cB), ad)
	aS = d(1)
	if base.F64_lt(aR, aS) != 0 {
		goto F
	}
	aT = aS
G:
	cG = *D(p.Add(a, v(u(r))+64))
	ae = base.F64_add(base.F64_mul(aT, base.F64_sub(cG, q)), q)
	goto f
D:
	aQ = aO
	goto E
F:
	aT = aR
	goto G
b:
	F = *I(p.Add(a, v(u(f))+16))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b4 = m.T0[b3].(func(*base.Module, i) i)(m, F)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 1 {
		V = F
		goto H
	}
	G = F
I:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	aD = 2
	aE = *I(p.Add(a, v(u(G))+36))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6+b7<<(uint(aD)%32)+i(u(aE)>>6)&67108860)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b8+aE&255<<(uint(aD)%32))), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = m.T0[ca].(func(*base.Module, i) i)(m, K)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 1 {
		G = K
		goto I
	}
	V = K
H:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, V)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if u(cf+-2) < 3 {
		aF = 0
		goto J
	}
	ch = *I(p.Add(a, v(u(f))+12))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 300, 4)))
	aF = ci
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	*J(p.Add(a, v(u(g))+4)) = 0
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, u(g))) = cj
	ck = *I(p.Add(a, v(u(f))+36))
	Fn25264(m, g, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = t
	cm = 256
	*H(p.Add(a, v(u(x))+12)) = h(cm)
	*I(p.Add(a, v(u(x))+8)) = aF
	*I(p.Add(a, v(u(x))+4)) = bl
	*I(p.Add(a, u(x))) = ck
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 8)))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	aG = Fn25263(m, l0, g, l4, l2, l6, cn, f, -1, l3, cD, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, v(u(g))+8))
	if cq == 0 {
		goto K
	}
	*I(p.Add(a, v(u(g))+8)) = 0
K:
	Fn18667(m, l0, aG)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, v(u(f))+8))
	ct = Fn25258(m, l0, aG, cs)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	l = ct
	goto c
s:
	bP = Fn52150(m, E, 136)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		e = bP
		goto t
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(T)
	Z = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = Z
	*I(p.Add(a, v(u(e))+112)) = T
	aa = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = aa
	ab = 0
	*J(p.Add(a, v(u(e))+80)) = ab
	*J(p.Add(a, v(u(e))+72)) = aa
	*J(p.Add(a, v(u(e))+64)) = aa
	aK = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = aK
	*I(p.Add(a, v(u(e))+48)) = T
	*J(p.Add(a, v(u(e))+40)) = ab
	*J(p.Add(a, v(u(e))+32)) = Z
	*J(p.Add(a, v(u(e))+24)) = Z
	*J(p.Add(a, v(u(e))+16)) = aK
	*J(p.Add(a, v(u(e))+4)) = ab
	bT = 255
	*B(p.Add(a, v(u(e))+3)) = b(bT)
	bU = i(*B(p.Add(a, v(u(e))+2)))
	aA = bU & -4
	*B(p.Add(a, v(u(e))+2)) = b(aA)
	U = aA
	goto v
}
func Fn25436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, c, aU, t, e, w, aV, x, aW, aX, aY, aZ, S, a0, T, a1 i
	var V, a2, a3, y, a4, W, a5, a6, z, a7, a8, d, A, n, a9, X i
	var ba, bb, bc, bd, be, Y, bf, bg, o, Z, aa, ab, bh, ac, bi, bj i
	var ad, C, bk, bl, ae, bm, bn, bo, af, ag, bp, bq, br, bs, ah, bt i
	var ai, bu, aj, bv, bw, D, bx, by, E, ak, al, am, F, bz, bA, bB i
	var an, ao, ap, bC, aq, ar, bD, bE, bF, bG, bH, as, at, bI, bJ, au i
	var av, aw, ax, ay, bK, bL, az, aA, bM, bN, G, q, bO, bP, aB, aC i
	var aD, aE, bQ, bR, aF, aG, bS, bT, K, r, bU, bV, aH, aI, s, bW i
	var aJ, aK, bX, bY, aL, bZ, b0, b1, aM, b2, b3, b4, b5, aN, L, N i
	var b6, b7, b8, O, P, b9, ca, cb, aO, aP, cc, Q, cd, ce, cf, cg i
	var ch, aQ, ci, cj, ck, cl, cm, cn, l i
	var aR, g, co, f, R, cp, aS j
	_, _ = b4, ca
	aT = m.G0
	c = aT - 3280
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 1716, 4))) = 11
	t = 1
	e = l0 + 28
	w = Fn23134(m, l1, e, t, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if w == 0 {
		l = t
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	*I(p.Add(a, v(u(x))+4)) = aX
	aY = Fn43760(m, l1, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+244))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = aW
	if aY != 0 {
		goto h
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 100, 4)))
	T = 0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if a1&4 == T {
		y = T
		goto g
	}
	V = 0
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(18379848), 4)))))
	if a2 == 1 {
		y = V
		goto g
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	y = base.B2i32(a3 != 2)
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 1832, 1))) = b(y)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	if a4 != 2 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 332, 4)))
	if a6 != 0 {
		goto d
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 1))) = b(z)
	*I(p.Add(a, v(u(c))+1224)) = 2048
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+1220)) = a7
	*I(p.Add(a, v(u(c))+1212)) = c + 1232
	aR = 0
	*J(p.Add(a, v(u(c))+100)) = aR
	*B(p.Add(a, v(u(c))+84)) = b(z)
	*I(p.Add(a, v(u(c))+80)) = z
	*J(p.Add(a, v(u(c))+72)) = aR
	base.MemoryFill(m, c+8, i(0), i(61))
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 1))) = b(a8)
	*J(p.Add(a, v(u(c))+88)) = 0
	*I(p.Add(a, v(u(c))+108)) = W
	base.MemoryFill(m, c+112, i(0), i(61))
	base.MemoryFill(m, c+176, i(0), i(84))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 8))) = g
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+283)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+348)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+356)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+364)), 0, 8))) = g
	*H(p.Add(a, v(u(c))+288)) = h(d)
	*J(p.Add(a, v(u(c))+260)) = g
	*I(p.Add(a, v(u(c))+328)) = d
	A = 1
	*B(p.Add(a, v(u(c))+300)) = b(A)
	*B(p.Add(a, v(u(c))+290)) = b(A)
	*I(p.Add(a, v(u(c))+320)) = d
	*I(p.Add(a, v(u(c))+312)) = d
	*I(p.Add(a, v(u(c))+304)) = d
	*J(p.Add(a, v(u(c))+292)) = g
	co = *J(p.Add(a, k[12]))
	*J(p.Add(a, v(u(c))+332)) = co
	*B(p.Add(a, v(u(c))+324)) = b(d)
	*B(p.Add(a, v(u(c))+316)) = b(d)
	*J(p.Add(a, v(u(c))+340)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+376)) = g
	*I(p.Add(a, v(u(c))+372)) = A
	*I(p.Add(a, v(u(c))+396)) = d
	*I(p.Add(a, v(u(c))+388)) = 14814388
	*I(p.Add(a, v(u(c))+392)) = c + 388
	*I(p.Add(a, v(u(c))+468)) = d
	*I(p.Add(a, v(u(c))+476)) = d
	*B(p.Add(a, v(u(c))+472)) = b(d)
	*B(p.Add(a, v(u(c))+400)) = b(d)
	base.MemoryFill(m, c+408, i(0), i(57))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+492)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+497)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+533)), 0, 8))) = f
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+547)), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 1))) = b(n)
	*I(p.Add(a, v(u(c))+628)) = n
	*H(p.Add(a, v(u(c))+480)) = h(n)
	*I(p.Add(a, v(u(c))+460)) = -2147483648
	*J(p.Add(a, v(u(c))+484)) = f
	*J(p.Add(a, v(u(c))+512)) = f
	*I(p.Add(a, v(u(c))+544)) = n
	*J(p.Add(a, v(u(c))+552)) = f
	base.MemoryFill(m, c+580, i(0), i(38))
	a9 = 0
	*H(p.Add(a, v(u(c))+632)) = h(a9)
	*I(p.Add(a, v(u(c))+624)) = c + 620
	*I(p.Add(a, v(u(c))+620)) = 14814388
	base.MemoryFill(m, c+636, i(0), i(413))
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1060)), 0, 1))) = b(X)
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1071)), 0, 8))) = R
	*J(p.Add(a, v(u(c))+1052)) = R
	*I(p.Add(a, v(u(c))+1080)) = X
	*J(p.Add(a, v(u(c))+1064)) = R
	base.MemoryFill(m, c+1088, i(0), i(116))
	*I(p.Add(a, v(u(c))+1216)) = 0
	ba = *I(p.Add(a, v(u(l0))+248))
	bb = Fn26833(m, l1, c+8, c+1212, ba, 1, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if bd == 1 {
		ai = bb
		goto i
	}
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if be != 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 72, 4)))
	if bf != 3 {
		o = 0
		goto k
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 600, 4)))
	o = bg
k:
	Z = 0
	if o == 1317 {
		goto l
	}
	aa = o
m:
	if o == 1053 {
		goto n
	}
	ab = aa
o:
	ac = ab
p:
	bi = *I(p.Add(a, v(u(l1))+1024))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 524, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 144, 4)))
	if ad != 0 {
		ae = ad
		goto q
	}
	C = 0
	bk = Fn14664(m, l1, C, C, C)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	ae = bk
q:
	bm = *I(p.Add(a, v(u(c))+1212))
	bn = *I(p.Add(a, v(u(c))+1216))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 192, 4)))
	af = bo & 4096
	ag = 0
	bp = Fn43746(m, l1, 1, bm, bn, i(u(af)>>12), base.B2i32(af == ag), ag, ac)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	ai = bp
i:
	bu = i(*B(p.Add(a, v(u(c))+1228)))
	if bu != 1 {
		goto r
	}
	aj = 0
	*I(p.Add(a, v(u(c))+1224)) = aj
	*B(p.Add(a, v(u(c))+1228)) = b(aj)
	bv = *I(p.Add(a, v(u(c))+1212))
	Fn9058(m, bv)
	a = m.M
r:
	if ai == 0 {
		goto d
	}
h:
	Fn23139(m, l1, w)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	l = t
b:
	m.G0 = c + 3280
	return l
a:
	return 0
d:
	D = 1
	bx = *I(p.Add(a, v(u(l0))+248))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 156, 4)))
	if by&D != 0 {
		goto s
	}
	E = l1 + 60
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = w
	ak = *I(p.Add(a, v(u(l0))+264))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if al == 0 {
		goto u
	}
	am = al
	F = ak
v:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 344, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 104, 2))))
	ao = 3
	ap = bB + i(u(an)>>(uint(ao)%32))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	aq = 1
	ar = 7
	bD = i(j(bC) | j(aq<<(uint(an&ar)%32)))
	*B(p.Add(a, u(ap))) = b(bD)
	bE = *I(p.Add(a, u(e)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 364, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(bH)), 104, 2))))
	at = bG + i(u(as)>>(uint(ao)%32))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	bJ = i(j(bI) | j(aq<<(uint(as&ar)%32)))
	*B(p.Add(a, u(at))) = b(bJ)
	au = F + 4
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if av != 0 {
		am = av
		F = au
		goto v
	}
u:
	aw = *I(p.Add(a, v(u(l0))+28))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 344, 4)))
	ay = l0 + 48
	bK = Fn25103(m, ay, aw)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		l = D
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	if u(aA) < u(az) {
		goto w
	}
	bM = *I(p.Add(a, v(u(l0))+68))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	G = bN
	q = az
x:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(q))) = bO | bP
	aB = 4
	aC = q + aB
	if u(aC) <= u(aA) {
		G = G + aB
		q = aC
		goto x
	}
w:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 364, 4)))
	bQ = Fn25103(m, ay, aD)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		l = D
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	if u(aG) < u(aF) {
		goto y
	}
	bS = *I(p.Add(a, v(u(l0))+68))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	K = bT
	r = aF
z:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(r))) = bU | bV
	aH = 4
	aI = r + aH
	if u(aI) <= u(aG) {
		K = K + aH
		r = aI
		goto z
	}
y:
	s = *I(p.Add(a, v(u(l0))+28))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 172, 4)))
	*I(p.Add(a, v(u(s))+168)) = bW
	aJ = *I(p.Add(a, u(s)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 304, 4)))
	if aK == 0 {
		goto A
	}
	bX = *I(p.Add(a, v(u(s))+56))
	bY = *I(p.Add(a, v(u(aJ))+128))
	base.MemoryCopy(m, bX, bY, aK)
A:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6064, 8))) = 0
	aL = *I(p.Add(a, v(u(l0))+72))
	if aL != 0 {
		goto B
	}
	bZ = *I(p.Add(a, v(u(l1))+1024))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 1042, 1))))
	if b0&1 == 0 {
		goto c
	}
B:
	b1 = *I(p.Add(a, u(e)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 260, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, aM, 25)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	switch aL + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
c:
	aO = 1
	aP = *I(p.Add(a, u(e)))
	cc = *I(p.Add(a, v(u(l1))+64))
	if aO < cc {
		aQ = aP
		goto E
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 8))) = aS
	cd = *I(p.Add(a, u(Q)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 524, 4)))
	m.T0[ce].(func(*base.Module, i, j))(m, Q, aS)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 1
	*B(p.Add(a, v(u(l0))+36)) = b(cg)
	ch = *I(p.Add(a, v(u(l0))+28))
	aQ = ch
E:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6244, 4)))
	*I(p.Add(a, v(u(l1))+v(k[0]))) = 1
	cj = *I(p.Add(a, v(u(l0))+24))
	ck = Fn25411(m, l1, aQ, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		l = aO
		goto b
	}
	*I(p.Add(a, v(u(l1))+v(k[0]))) = ci
	cm = *I(p.Add(a, u(e)))
	Fn28170(m, cm, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	l = 0
	goto b
e:
	br = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 1))))
	if bs != 1 {
		goto F
	}
	ah = 0
	*I(p.Add(a, v(u(c))+1224)) = ah
	*B(p.Add(a, v(u(c))+1228)) = b(ah)
	bt = *I(p.Add(a, v(u(c))+1212))
	Fn9058(m, bt)
	a = m.M
F:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
j:
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	ac = bh
	goto p
l:
	aa = Z
	goto m
n:
	ab = Z
	goto o
s:
	E = l0 + 268
	goto t
f:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	ca = Fn14790(m, b9, P)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
D:
	b8 = *I(p.Add(a, u(e)))
	O = b8
	P = 40
	goto f
C:
	aN = 36
	L = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 216, 4)))
	if N == 0 {
		O = L
		P = aN
		goto f
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	if b6|b7 == 0 {
		O = L
		P = aN
		goto f
	}
	goto c
	goto c
}
func Fn26911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aj, d, e, be, ak, K, bf, bg, bh, bi, bj, bk, al, am, an, L i
	var ao, bl, bm, bn, c, ap, bo, aq, bp, ar, g, h, N, as, at, bq i
	var br, bs, au, bt, bu, bv, bw, bx, av, by, aw, bz, bA, bB, bC, ax i
	var bD, ay, bE, bF, bG, bH, bI, bJ, az, bK, bL, bM, bN, O, bO, bP i
	var P, bQ, aA, bR, bS, bT, bU, bV, bW, n, Q, bX, bY, bZ, b0, b1 i
	var b2, k, aB, aC, aD, b3, b4, b5, b6, b7, b8, b9, ca, R, cb, cc i
	var cd, ce, cf, aE, cg, aF, ch, ci, cj, ck, cl, o, S, cm, cn, co i
	var cp, cq, cr, T, V, aG, cs, ct, cu, aH, aI, aJ, cv, aK, cw, cx i
	var cy, cz, cA, q, W, cB, cC, cD, cE, cF, cG, cH, aL, cI, r, cJ i
	var aM, cK, cL, cM, cN, cO, cP, cQ, aN, cR, cS, cT, cU, aO, cV, cW i
	var cX, cY, cZ, aP, c0, aQ, c1, c2, c3, c4, c5, c6, c7, c8, c9, da i
	var db, s, X, dc, dd, de, df, dg, aR, dh, Y, di, aS, dj, dk, dl i
	var dm, dn, do, dp, dq, aT, dr, ds, dt, du, dv, aU, dw, dx, dy, dz i
	var Z, t, aa, dA, dB, dC, dD, dE, dF, w, dG, aV, dH, dI, dJ, dK i
	var dL, dM, dN, aW, aX, aY, aZ, a0, dO, dP, dQ, dR, dS, x, ab, dT i
	var dU, dV, dW, dX, ac, dY, ad, dZ, ae, a1, d0, d1, d2, d3, d4, d5 i
	var d6, y, af, d7, d8, d9, ea, eb, ag, l, a2, a3, a4, ec, ed, ee i
	var ef, eg, eh, ei, ej, ek, el, em, ah i
	var z, a5, A, en, eo, ep, a6, eq j
	var a7, er, ai, a8, a9, C, D, E, ba, G, bb, bc, bd f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh, bv, bB, bH, bM, bU, cj, cy, cN, c9, dm, dt, dy, dL, dQ, d4
	if l3 != 0 {
		goto g
	}
	aj = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 120, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if K == aj {
		goto p
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 252, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i) i)(m, K, 22)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
p:
	bj = Fn25460(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		an = ak
		L = aj
		goto q
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1934, 1))))
	if al != 0 {
		goto r
	}
	am = 112
s:
	an = ak + am
	L = al ^ 1
q:
	ao = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 372, 4)))
	if u(bl) <= u(L) {
		goto t
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	bn = *I(p.Add(a, u(l5)))
	c = an
	ap = ao
	z = base.I64_extend_i32_u(L)
u:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if bo == 0 {
		ah = ap
		goto v
	}
	a5 = 1
	aq = base.I32_wrap_i64(z)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ar = 0
	g = bp
	h = ar
	A = a5
	N = ar
w:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 304, 4)))
	if at == 0 {
		goto x
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	br = *I(p.Add(a, v(u(as))+128))
	base.MemoryCopy(m, bq, br, at)
x:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 24, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i, i, i) i)(m, au, bn, bm, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(l2))+48))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	by = *I(p.Add(a, v(u(c))+4))
	aw = 1
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 32, 4)))
	bB = m.T0[bA].(func(*base.Module, i, j, i) i)(m, av, base.I64_extend_i32_u((by^-1)&aw), aw)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	bD = *I(p.Add(a, v(u(l2))+48))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 12, 4)))
	bE = Fn9478(m, ax)
	a = m.M
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 24, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i, i, i) i)(m, ay, ax, bE, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(l2))+48))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 16, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 32, 4)))
	bM = m.T0[bL].(func(*base.Module, i, j, i) i)(m, az, A, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if O != 0 {
		goto y
	}
	P = 1016425
z:
	bQ = *I(p.Add(a, v(u(l2))+48))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 20, 4)))
	bR = Fn9478(m, P)
	a = m.M
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 24, 4)))
	bU = m.T0[bT].(func(*base.Module, i, i, i, i) i)(m, aA, P, bR, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, v(u(l2))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if Q == 0 {
		goto A
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	bZ = bX & (bY ^ -1)
	*B(p.Add(a, u(Q))) = b(bZ)
e:
	R = *I(p.Add(a, v(u(e))+4))
	if R == 0 {
		goto b
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 328, 4)))
	cd = m.T0[cc].(func(*base.Module, i, i, i, i) i)(m, R, aq, N, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd&4 == 0 {
		goto f
	}
	cf = *I(p.Add(a, v(u(l2))+48))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 24, 4)))
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+18)), 0, 2))))
	if cg&128 != 0 {
		goto B
	}
	aF = 1015256
C:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 24, 4)))
	cj = m.T0[ci].(func(*base.Module, i, i, i, i) i)(m, aE, aF, 1, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, v(u(l2))+48))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 24, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if S == 0 {
		goto D
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	co = cm & (cn ^ -1)
	*B(p.Add(a, u(S))) = b(co)
f:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	T = cr + aq*112
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 88, 4)))
	if V == 0 {
		goto E
	}
	a7 = *F(p.Add(a, base.MemoryEA(m, v(u(V+h)), 0, 4)))
	if base.F32_ne(a7, f(-1)) != 0 {
		ai = a7
		goto F
	}
E:
	aG = *I(p.Add(a, v(u(T))+60))
	if aG == 0 {
		goto b
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aG+h)), 0, 4)))
	if cs == 0 {
		goto b
	}
	er = *F(p.Add(a, base.MemoryEA(m, v(u(V+h)), 0, 4)))
	ai = er
F:
	ct = *I(p.Add(a, v(u(e))+4))
	en = *J(p.Add(a, base.MemoryEA(m, v(u(ct)), 96, 8)))
	if base.F32_ne(ai, f(-1)) != 0 {
		a9 = ai
		goto G
	}
	cu = *I(p.Add(a, v(u(T))+60))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(cu+h)), 0, 4)))
	if aH != 0 {
		goto H
	}
	a8 = f(-1)
I:
	a9 = a8
G:
	C = base.F32_div(base.F32_convert_i64_u(en), a9)
	aI = base.I32_reinterpret_f32(C)
	aJ = i(u(aI)>>23) & 255
	if 149 < u(aJ) {
		bc = C
		goto h
	}
	if 125 < u(aJ) {
		goto J
	}
	bd = base.F32_mul(C, f(0))
K:
	cv = *I(p.Add(a, v(u(l2))+48))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 28, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 32, 4)))
	cy = m.T0[cx].(func(*base.Module, i, j, i) i)(m, aK, base.I64_trunc_sat_f32_s(bd), 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, v(u(l2))+48))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 28, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if W == 0 {
		goto L
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	cD = cB & (cC ^ -1)
	*B(p.Add(a, u(W))) = b(cD)
b:
	cG = i(*B(p.Add(a, v(u(c))+5)))
	if cG&4 == 0 {
		goto M
	}
	r = 883018
i:
	cJ = *I(p.Add(a, v(u(l2))+48))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 44, 4)))
	cK = Fn9478(m, r)
	a = m.M
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 24, 4)))
	cN = m.T0[cM].(func(*base.Module, i, i, i, i) i)(m, aM, r, cK, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = i(*B(p.Add(a, v(u(c))+4)))
	if cP&128 != 0 {
		goto c
	}
	cQ = *I(p.Add(a, u(g)))
	if cQ == 0 {
		goto j
	}
	aN = g + 12
	cR = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 2))))
	cS = *I(p.Add(a, u(e)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 112, 4)))
	cU = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 2))))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(cT+cU<<2+-4)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 164, 4)))
	cX = m.T0[cW].(func(*base.Module, i) i)(m, aO)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cR == cX {
		goto c
	}
	cZ = *I(p.Add(a, v(u(l2))+48))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 32, 4)))
	c0 = i(*H(p.Add(a, u(aN))))
	aQ = *I(p.Add(a, u(g)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 308, 4)))
	c3 = m.T0[c2].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 88, 4)))
	c6 = base.I32_div_u_s(c0, c5)
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 32, 4)))
	c9 = m.T0[c8].(func(*base.Module, i, j, i) i)(m, aP, base.I64_extend_i32_u(c6), 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *I(p.Add(a, v(u(l2))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if X == 0 {
		goto N
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	de = dc & (dd ^ -1)
	*B(p.Add(a, u(X))) = b(de)
c:
	aR = *I(p.Add(a, u(g)))
	if aR == 0 {
		goto j
	}
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 100, 1))))
	if dh&1 != 0 {
		Y = 9359917
		goto O
	}
j:
	Y = 801962
O:
	di = *I(p.Add(a, v(u(l2))+48))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 40, 4)))
	dj = Fn9478(m, Y)
	a = m.M
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 24, 4)))
	dm = m.T0[dl].(func(*base.Module, i, i, i, i) i)(m, aS, Y, dj, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *I(p.Add(a, u(e)))
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(do)), 256, 8)))
	if eo&(a5<<(uint(z)%64)) != 0 {
		goto k
	}
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if dp != 1 {
		goto k
	}
	dq = *I(p.Add(a, v(u(l2))+48))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 48, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 24, 4)))
	dt = m.T0[ds].(func(*base.Module, i, i, i, i) i)(m, aT, 481183, 8, d)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
P:
	Z = *I(p.Add(a, v(u(l2))+48))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if aa == 0 {
		goto Q
	}
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	dC = dA & (dB ^ -1)
	*B(p.Add(a, u(aa))) = b(dC)
	dD = *I(p.Add(a, v(u(l2))+48))
	w = dD
l:
	dG = i(*B(p.Add(a, v(u(c))+5)))
	if dG&16 == 0 {
		aW = w
		goto R
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 24, 4)))
	dL = m.T0[dK].(func(*base.Module, i, i, i, i) i)(m, aV, dH, dI, d)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *I(p.Add(a, v(u(l2))+48))
	aW = dN
R:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 56, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if aY != 0 {
		goto S
	}
	aZ = 838778
T:
	if aY != 0 {
		goto U
	}
	a0 = 2
V:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 24, 4)))
	dQ = m.T0[dP].(func(*base.Module, i, i, i, i) i)(m, aX, aZ, a0, d)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *I(p.Add(a, v(u(l2))+48))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 56, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if ab == 0 {
		goto W
	}
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	dV = dT & (dU ^ -1)
	*B(p.Add(a, u(ab))) = b(dV)
m:
	ac = *I(p.Add(a, u(g)))
	if ac != 0 {
		goto X
	}
	dY = *I(p.Add(a, v(u(l2))+48))
	ag = dY
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 60, 4)))
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if a3 == a2 {
		goto Y
	}
	a4 = a3 + a2
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	ee = ec | ed
	*B(p.Add(a, u(a4))) = b(ee)
d:
	ek = Fn26892(m, l0, l2)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		goto g
	}
	ep = j(*U(p.Add(a, v(u(c))+12)))
	if base.B2i32(v(ep) <= v(A)) == 0 {
		g = g + 24
		h = h + 4
		A = A + 1
		N = N + 1
		goto w
	}
	em = *I(p.Add(a, u(e)))
	ah = em
v:
	a6 = z + 1
	eq = j(*U(p.Add(a, base.MemoryEA(m, v(u(ah)), 372, 4))))
	if v(a6) < v(eq) {
		c = c + 112
		ap = ah
		z = a6
		goto u
	}
t:
	return 0
g:
	return 1
a:
	return 0
r:
	am = 0
	goto s
Z:
	b2 = *I(p.Add(a, v(u(l2))+48))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 20, 4)))
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aC == aB {
		goto aa
	}
	aD = aC + aB
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	b5 = b3 | b4
	*B(p.Add(a, u(aD))) = b(b5)
ab:
	goto e
y:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if bO&-2 == 2 {
		goto Z
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	P = bP
	goto z
A:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if b0 != 1 {
		goto e
	}
	b1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 17, 1))) = b(b1)
	goto e
aa:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if b6 != 1 {
		goto ac
	}
	b7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(b7)
	b8 = m.G1
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+384)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4))) = ca
ac:
	goto ab
B:
	aF = 1002598
	goto C
D:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if cp != 1 {
		goto f
	}
	cq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 17, 1))) = b(cq)
	goto f
H:
	a8 = base.F32_convert_i32_u(aH)
	goto I
h:
	bd = bc
	goto K
J:
	D = base.F32_abs(C)
	E = base.F32_sub(base.F32_add(base.F32_add(D, f(8.388608e+06)), f(-8.388608e+06)), D)
	if base.F32_gt(E, f(0.5)) == 0 {
		goto ad
	}
	G = base.F32_add(base.F32_add(D, E), f(-1))
o:
	if aI < 0 {
		goto ae
	}
	bb = G
af:
	bc = bb
	goto h
ad:
	ba = base.F32_add(D, E)
	if base.F32_le(E, f(-0.5)) == 0 {
		G = ba
		goto o
	}
	G = base.F32_add(ba, f(1))
	goto o
ae:
	bb = base.F32_neg(G)
	goto af
L:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if cE != 1 {
		goto b
	}
	cF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 17, 1))) = b(cF)
	goto b
M:
	cH = *I(p.Add(a, v(u(c))+32))
	aL = cH + -1
	if !(u(aL) <= 3) {
		r = 9359917
		goto i
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aL<<2)), 10817660, 4)))
	r = cI
	goto i
N:
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if df != 1 {
		goto c
	}
	dg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 17, 1))) = b(dg)
	goto c
k:
	dv = *I(p.Add(a, v(u(l2))+48))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 48, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 24, 4)))
	dy = m.T0[dx].(func(*base.Module, i, i, i, i) i)(m, aU, 9359917, 0, d)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto P
Q:
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if dE != 1 {
		w = Z
		goto l
	}
	dF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 17, 1))) = b(dF)
	w = Z
	goto l
S:
	aZ = 801962
	goto T
U:
	a0 = 3
	goto V
W:
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if dW != 1 {
		goto m
	}
	dX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 17, 1))) = b(dX)
	goto m
X:
	ad = *I(p.Add(a, v(u(l2))+48))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	if dZ != 3 {
		ag = ad
		goto n
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 132, 4)))
	if ae == 0 {
		ag = ad
		goto n
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 60, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d2)), 24, 4)))
	d4 = m.T0[d3].(func(*base.Module, i, i, i, i) i)(m, a1, d0, d1, d)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *I(p.Add(a, v(u(l2))+48))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 60, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if af != 0 {
		d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
		d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
		d9 = d7 & (d8 ^ -1)
		*B(p.Add(a, u(af))) = b(d9)
		goto d
	}
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	if ea != 1 {
		goto d
	}
	eb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 17, 1))) = b(eb)
	goto d
Y:
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ef != 1 {
		goto ag
	}
	eg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(eg)
	eh = m.G1
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh+384)), 0, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = ej
ag:
	goto d
}
func Fn27066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, bi, ae, o, c, bj, bk, bl, bm, n, bn, L, bo, bp, x, bq i
	var af, br, d, ag, bs, bt, bu, bv, y, ah, bw, ai, z, q, bx, by i
	var aj, bz, bA, ak, bB, bC, bD, bE, al, bF, bG, bH, bI, A, bJ, bK i
	var N, bL, am, an, f, O, b, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, ao, b1, b2, b3, b4, b5, ap, b6, b7, P i
	var b8, aq, ar, g, as, at, b9, ca, cb, cc, au, C, cd, av, aw, ax i
	var ay, az, ce, cf, Q, cg, aA, aB, h, r, aC, s, ch, ci, cj, ck i
	var cl, cm, cn, co, aD, cp, cq, aE, cr, cs, ct, aF, cu, cv, R, cw i
	var cx, cy, aG, cz, cA, cB, cC, cD, cE, D, aH, E, cF, aI, aJ, cG i
	var cH, cI, cJ, cK, cL, aK, cM, cN, cO, aL, cP, cQ, T, cR, aM, aN i
	var U, j, aO, t, cS, cT, cU, cV, aP, V, W, aQ, cW, cX, aR, cY i
	var cZ, c0, aS, c1, c2, X, c3, c4, c5, aT, c6, c7, c8, c9, da, db i
	var aU, aV, dc, dd, de, df, Y, aW, F, dg, aX, aY, aZ, a0, G, dh i
	var di, dj, a1, dk, dl, dm, a2, dn, do, Z, dp, a3, a4, k, l, dq i
	var e, dr, ds, dt, du, a5, dv, dw, a6, dx, dy, dz, a7, dA, dB, aa i
	var dC, dD, dE, a8, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ i
	var dR, dS, ab, a9, H, dT, ba, bb, J, dU, dV, dW, dX, dY, dZ, d0 i
	var d1, d2, d3, d4, d5, bc, d6, d7, ac, d8, d9, ea, bd, be, K, eb i
	var bf, bg, ec, ed, ee, bh, ef, ad i
	_, _, _, _, _, _, _ = br, bw, cd, cF, dg, dT, eb
	w = 0
	bi = m.G0
	ae = 16
	o = bi - ae
	m.G0 = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	bj = *I(p.Add(a, u(l3)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 1))))
	if bk&ae == w {
		A = w
		goto d
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 304, 4)))
	n = m.T0[bm].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bo = *I(p.Add(a, u(l2)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 304, 4)))
	x = m.T0[bp].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	br = base.B2i32(n != x)
	if n != x {
		goto m
	}
	if L == af {
		q = L
		goto i
	}
m:
	d = L
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 52, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, ag+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		q = d
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ah = d + 4
	bw = base.B2i32(d == y)
	if d == y {
		goto n
	}
	ai = ah
o:
	if d == y {
		goto p
	}
	z = ah
q:
	if n != x {
		d = z
		goto j
	}
	if ai != af {
		d = z
		goto j
	}
	q = z
i:
	bx = *I(p.Add(a, u(l2)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 304, 4)))
	aj = m.T0[by].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if n != aj {
		goto r
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if q == bA {
		A = w
		goto d
	}
r:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 116, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, ak+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 1 {
		goto s
	}
	al = *I(p.Add(a, u(q)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 188, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, al+32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		A = w
		goto d
	}
s:
	A = 1
d:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 304, 4)))
	N = m.T0[bK].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if am == an {
		goto e
	}
	f = am
t:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = O + 32
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 116, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 4 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 116, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 5 {
		goto b
	}
	bU = *I(p.Add(a, u(b)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 52, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 4)))
	bZ = *I(p.Add(a, u(b)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 116, 4)))
	ao = m.T0[b0].(func(*base.Module, i) i)(m, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY&1 == 0 {
		goto u
	}
	if ao == 1 {
		goto v
	}
	b2 = *I(p.Add(a, u(b)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 116, 4)))
	b4 = m.T0[b3].(func(*base.Module, i) i)(m, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 2 {
		G = 0
		goto f
	}
v:
	ap = 0
	b6 = *I(p.Add(a, u(b)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 168, 4)))
	P = m.T0[b7].(func(*base.Module, i) i)(m, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if aq == ar {
		ay = ap
		goto w
	}
	g = aq
	as = 0
x:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 56, 4)))
	cb = m.T0[ca].(func(*base.Module, i) i)(m, at+4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	au = g + 4
	C = *I(p.Add(a, v(u(P))+4))
	cd = base.B2i32(g == C)
	if g == C {
		goto y
	}
	av = au
z:
	aw = as + (cb ^ 1)
	if g == C {
		goto A
	}
	ax = au
B:
	if ax != ar {
		g = av
		as = aw
		goto x
	}
	ay = aw
w:
	if c != ay {
		G = ap
		goto f
	}
	az = 0
	ce = *I(p.Add(a, u(b)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 168, 4)))
	Q = m.T0[cf].(func(*base.Module, i) i)(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if aA == aB {
		a0 = az
		goto k
	}
	h = aA
	r = az
C:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = aC + 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 56, 4)))
	cj = m.T0[ci].(func(*base.Module, i) i)(m, s)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		D = r
		goto l
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 72, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, s)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		D = r
		goto l
	}
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cp = *I(p.Add(a, u(s)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 20, 4)))
	aE = m.T0[cq].(func(*base.Module, i) i)(m, s)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs+-48)), 0, 4)))
	aF = aE + ct
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 20, 4)))
	R = m.T0[cv].(func(*base.Module, i) i)(m, aF)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if cy < 0 {
		goto D
	}
	aG = R
E:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+r<<3)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 112, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 32, 4)))
	cD = m.T0[cC].(func(*base.Module, i, i, i) i)(m, aD, aG, cA)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	D = r + base.B2i32(cD == 0)
l:
	aH = h + 4
	E = *I(p.Add(a, v(u(Q))+4))
	cF = base.B2i32(h == E)
	if h == E {
		goto F
	}
	aI = aH
G:
	if h == E {
		goto H
	}
	aJ = aH
I:
	if aJ == aB {
		a0 = D
		goto k
	}
	h = aI
	r = D
	goto C
a:
	return 0
n:
	ai = y
	goto o
p:
	z = d
	goto q
g:
	m.G0 = o + 16
	return ad
e:
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 1))))
	ed = *I(p.Add(a, u(l3)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = ee
	*I(p.Add(a, u(o))) = ed
	if ec != 0 {
		goto J
	}
	bh = 1822
K:
	Fn52178(m, bh, 0, o)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ad = 1
	goto g
b:
	be = f + 4
	K = *I(p.Add(a, v(u(N))+4))
	eb = base.B2i32(f == K)
	if f == K {
		goto L
	}
	bf = be
M:
	if f == K {
		goto N
	}
	bg = be
O:
	if bg != an {
		f = bf
		goto t
	}
	goto e
c:
	if O == 0 {
		goto e
	}
	dW = *I(p.Add(a, u(b)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 116, 4)))
	dY = m.T0[dX].(func(*base.Module, i) i)(m, b)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 1 {
		goto P
	}
	d0 = *I(p.Add(a, u(b)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 116, 4)))
	d2 = m.T0[d1].(func(*base.Module, i) i)(m, b)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 2 {
		ad = 0
		goto g
	}
P:
	d4 = *I(p.Add(a, u(b)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4+-48)), 0, 4)))
	bc = b + d5
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 20, 4)))
	ac = m.T0[d7].(func(*base.Module, i) i)(m, bc)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 11, 1))))
	if ea < 0 {
		goto Q
	}
	bd = ac
R:
	*I(p.Add(a, v(u(l3))+4)) = bd
	ad = 0
	goto g
f:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 1))))
	if dh != 1 {
		goto S
	}
	if G != 0 {
		goto c
	}
	goto b
k:
	G = base.B2i32(a0 == c)
	goto f
u:
	if ao == 1 {
		goto T
	}
	cG = *I(p.Add(a, u(b)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 116, 4)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 2 {
		goto b
	}
T:
	cK = *I(p.Add(a, u(b)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 168, 4)))
	aK = m.T0[cL].(func(*base.Module, i) i)(m, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	cO = *I(p.Add(a, u(aK)))
	if u((cN-cO)>>2) < u(c) {
		goto b
	}
	aL = 0
	cP = *I(p.Add(a, u(b)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 168, 4)))
	T = m.T0[cQ].(func(*base.Module, i) i)(m, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if aM == aN {
		aZ = aL
		goto U
	}
	U = aL
	j = aM
V:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = aO + 4
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 56, 4)))
	cU = m.T0[cT].(func(*base.Module, i) i)(m, t)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		Y = U
		goto W
	}
	if c != 0 {
		goto X
	}
	aV = 0
Y:
	if aV == c {
		goto b
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 72, 4)))
	de = m.T0[dd].(func(*base.Module, i) i)(m, t)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		goto b
	}
	Y = U + 1
W:
	aW = j + 4
	F = *I(p.Add(a, v(u(T))+4))
	dg = base.B2i32(j == F)
	if j == F {
		goto Z
	}
	aX = aW
aa:
	if j == F {
		goto ab
	}
	aY = aW
ac:
	if aY != aN {
		U = Y
		j = aX
		goto V
	}
	aZ = Y
U:
	if aZ == c {
		goto c
	}
	goto b
y:
	av = g
	goto z
A:
	ax = C
	goto B
D:
	aG = cx
	goto E
F:
	aI = h
	goto G
H:
	aJ = E
	goto I
X:
	aP = 0
	V = aP
	W = aP
ad:
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 20, 4)))
	aR = m.T0[cX].(func(*base.Module, i) i)(m, t)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+-48)), 0, 4)))
	aS = aR + c0
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 20, 4)))
	X = m.T0[c2].(func(*base.Module, i) i)(m, aS)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if c5 < 0 {
		goto ae
	}
	aT = X
af:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6+W)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 112, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 32, 4)))
	da = m.T0[c9].(func(*base.Module, i, i, i) i)(m, aQ, aT, c7)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		aV = V
		goto Y
	}
	aU = V + 1
	if c != aU {
		V = aU
		W = W + 8
		goto ad
	}
	goto b
ae:
	aT = c4
	goto af
Z:
	aX = j
	goto aa
ab:
	aY = F
	goto ac
S:
	di = *I(p.Add(a, u(b)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 168, 4)))
	a1 = m.T0[dj].(func(*base.Module, i) i)(m, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	dm = *I(p.Add(a, u(a1)))
	if u((dl-dm)>>2) < u(c) {
		goto b
	}
	a2 = 0
	dn = *I(p.Add(a, u(b)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 168, 4)))
	Z = m.T0[do].(func(*base.Module, i) i)(m, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if a3 == a4 {
		J = a2
		goto h
	}
	k = a2
	l = a3
ag:
	if k == c {
		goto ah
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = dq + 4
	if A != 0 {
		goto ai
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 56, 4)))
	dt = m.T0[ds].(func(*base.Module, i) i)(m, e)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		ab = k
		goto aj
	}
ai:
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 20, 4)))
	a6 = m.T0[dw].(func(*base.Module, i) i)(m, e)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy+-48)), 0, 4)))
	a7 = a6 + dz
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 20, 4)))
	aa = m.T0[dB].(func(*base.Module, i) i)(m, a7)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	dE = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if dE < 0 {
		goto ak
	}
	a8 = aa
al:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF+k<<3)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 112, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 32, 4)))
	dJ = m.T0[dI].(func(*base.Module, i, i, i) i)(m, a5, a8, dG)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != 0 {
		J = k
		goto h
	}
	dL = *I(p.Add(a, u(e)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 56, 4)))
	dN = m.T0[dM].(func(*base.Module, i) i)(m, e)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto am
	}
	dP = *I(p.Add(a, u(e)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 72, 4)))
	dR = m.T0[dQ].(func(*base.Module, i) i)(m, e)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		J = k
		goto h
	}
am:
	ab = k + 1
aj:
	a9 = l + 4
	H = *I(p.Add(a, v(u(Z))+4))
	dT = base.B2i32(l == H)
	if l == H {
		goto an
	}
	ba = a9
ao:
	if l == H {
		goto ap
	}
	bb = a9
aq:
	if bb != a4 {
		k = ab
		l = ba
		goto ag
	}
	J = ab
h:
	if J != c {
		goto b
	}
ah:
	if G != 0 {
		goto c
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if dU != 0 {
		goto c
	}
	Fn27042(m, l0, bj)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto c
ak:
	a8 = dD
	goto al
an:
	ba = l
	goto ao
ap:
	bb = H
	goto aq
Q:
	bd = d9
	goto R
L:
	bf = f
	goto M
N:
	bg = K
	goto O
J:
	bh = 6125
	goto K
}
func Fn46536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, c, E, g, ac, l, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, F, n, as, o, at, au, av, z, aw, ax, ay i
	var A, x, G, C, az, K, aA, L, N, aB, aC, aD, aE, aF, aG, aH i
	var d, aI, e, O, P, aJ, y, q, Q, R, T, aK, aL, aM, aN, V i
	var aO, aP, W, aQ, aR, D, r, aS, s, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, X, Y, a6, a7, t, a8, w, a9, Z, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f, bo, bp i
	var bq, br, bs, bt, aa i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD j
	_, _ = bi, bo
	ab = m.G0
	c = ab - 480
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	g = Fn11138(m, c+44, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = Fn11138(m, c+468, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, E, g, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ao {
		goto k
	}
	ap = *I(p.Add(a, u(l)))
	Fn9058(m, ap)
	a = m.M
k:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aq {
		goto l
	}
	ar = *I(p.Add(a, u(g)))
	Fn9058(m, ar)
	a = m.M
l:
	if ag == 0 {
		goto m
	}
	F = *I(p.Add(a, k[13]))
	n = Fn11138(m, c+44, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = Fn11138(m, c+468, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	z = m.T0[av].(func(*base.Module, i, i, i) i)(m, F, n, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto f
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 52, 4)))
	A = 0
	x = -40
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[14]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[15]))), 0, 4)))
	if z < C {
		goto g
	}
	if G+C <= z {
		goto g
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	K = 2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+(z-C)<<(uint(K)%32)+A<<(uint(K)%32))), 0, 4)))
	N = aA
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = N
	Fn52178(m, 3554, 0, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bq {
		goto p
	}
	br = *I(p.Add(a, u(o)))
	Fn9058(m, br)
	a = m.M
p:
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bs {
		goto q
	}
	bt = *I(p.Add(a, u(n)))
	Fn9058(m, bt)
	a = m.M
q:
	aa = 1
r:
	m.G0 = c + 480
	return aa
a:
	return 0
d:
	al = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto s
	}
	an = *I(p.Add(a, u(g)))
	Fn9058(m, an)
	a = m.M
s:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
j:
	ai = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto d
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 8))) = 0
	base.MemoryFill(m, c+44, i(0), i(413))
	d = c + 64
	aI = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(aI)
	e = 0
u:
	O = d + e
	if e == 192 {
		goto v
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(P)
	if P != 0 {
		e = e + 1
		goto u
	}
w:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	y = 0
	q = e + 8
x:
	Q = d + q
	if y == 192 {
		goto y
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	T = 1
	if R != 0 {
		y = y + T
		q = q + T
		goto x
	}
z:
	aL = q + -5
	*H(p.Add(a, u(d))) = h(aL)
	aM = i(*H(p.Add(a, v(u(d))+2)))
	aN = q - aM + -8
	*H(p.Add(a, v(u(d))+4)) = h(aN)
	*I(p.Add(a, v(u(c))+464)) = 661
	*I(p.Add(a, v(u(c))+460)) = 511775
	V = 0
	*I(p.Add(a, v(u(c))+60)) = V
	*J(p.Add(a, v(u(c))+44)) = 4294967306
	*I(p.Add(a, v(u(c))+40)) = V
	*I(p.Add(a, v(u(c))+36)) = l0
	aO = Fn46334(m, l0, l1, 2, c+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	W = 1
	if aO != 0 {
		f = W
		goto c
	}
	by = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aQ = Fn15017(m, l0+776, c+44, by)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		f = W
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+32)) = 0
	r = Fn11138(m, c+468, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	s = Fn11138(m, c+20, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto h
	}
	aU = Fn46957(m, D, r, s, c+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto A
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a2 {
		goto B
	}
	a3 = *I(p.Add(a, u(s)))
	Fn9058(m, a3)
	a = m.M
B:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto C
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
C:
	X = 1
	if aU != 0 {
		f = X
		goto c
	}
	Y = *I(p.Add(a, v(u(c))+32))
	if Y != 0 {
		goto D
	}
	f = 0
c:
	bo = Fn46335(m, c+36)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aa = f
	goto r
e:
	aF = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto E
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
E:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
f:
	aC = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aD {
		goto F
	}
	aE = *I(p.Add(a, u(o)))
	Fn9058(m, aE)
	a = m.M
F:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto e
G:
	N = 433701
	goto o
g:
	L = x + 4
	if L != 0 {
		A = G + A
		x = L
		goto n
	}
	goto G
v:
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(aJ)
	goto w
y:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aK)
	goto z
H:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bk {
		goto I
	}
	bl = *I(p.Add(a, u(w)))
	Fn9058(m, bl)
	a = m.M
I:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bm {
		f = Z
		goto c
	}
	bn = *I(p.Add(a, u(t)))
	Fn9058(m, bn)
	a = m.M
	f = Z
	goto c
b:
	bh = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn46335(m, c+36)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
h:
	aZ = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a0 {
		goto J
	}
	a1 = *I(p.Add(a, u(r)))
	Fn9058(m, a1)
	a = m.M
J:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto b
A:
	aW = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aX {
		goto K
	}
	aY = *I(p.Add(a, u(s)))
	Fn9058(m, aY)
	a = m.M
K:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto h
D:
	a6 = Fn46959(m, D, Y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 != 0 {
		f = X
		goto c
	}
	t = Fn11138(m, c+468, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	w = Fn11138(m, c+20, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto i
	}
	Z = Fn47099(m, D, t, w)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto L
	}
	goto H
i:
	be = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bf {
		goto M
	}
	bg = *I(p.Add(a, u(t)))
	Fn9058(m, bg)
	a = m.M
M:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto b
L:
	bb = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bc {
		goto N
	}
	bd = *I(p.Add(a, u(w)))
	Fn9058(m, bd)
	a = m.M
N:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto i
}
func Fn48033(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, c, H, d, N, O, P, Q, R, T, U, V, W, f, X, g i
	var Y, K, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, h, ak, k i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, l, ax, n, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, o, aK, q, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, r, aX, s, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, t, ba, w, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, x, bn, y, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, by, bz, z, bA, A, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, C, bN, D, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, E, b0, b1, b2, b3, b4, b5, b6, F, b7, b8 i
	var b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl i
	var G, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA j
	var cB, cC, cD, cE, cF, cG j
	_, _, _ = P, T, V
	L = m.G0
	c = L - 32
	m.G0 = c
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = G
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	H = l0 + 44
	base.MemoryFill(m, H, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11028912
	d = l0 + 4
	N = Fn46603(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn12400(m, l0+8, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(R)
	T = Fn48030(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn12400(m, l0+68, 18388492)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = Fn11138(m, c+20, 827964)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = Fn11138(m, c+8, 228021)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	K = 0
	Fn48023(m, d, K, f, g, K)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
l:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ai {
		goto m
	}
	aj = *I(p.Add(a, u(f)))
	Fn9058(m, aj)
	a = m.M
m:
	h = Fn11138(m, c+20, 768276)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = Fn11138(m, c+8, 61086)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	Fn48023(m, d, 1, h, k, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, u(k)))
	Fn9058(m, au)
	a = m.M
o:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto p
	}
	aw = *I(p.Add(a, u(h)))
	Fn9058(m, aw)
	a = m.M
p:
	l = Fn11138(m, c+20, 946764)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = Fn11138(m, c+8, 228106)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	Fn48023(m, d, 2, l, n, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto q
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto r
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
r:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
s:
	o = Fn11138(m, c+20, 768235)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = Fn11138(m, c+8, 61114)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	Fn48023(m, d, 3, o, q, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto t
	}
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto u
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
u:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aV {
		goto v
	}
	aW = *I(p.Add(a, u(o)))
	Fn9058(m, aW)
	a = m.M
v:
	r = Fn11138(m, c+20, 930166)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = Fn11138(m, c+8, 228116)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	Fn48023(m, d, 4, r, s, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto w
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto x
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
x:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a8 {
		goto y
	}
	a9 = *I(p.Add(a, u(r)))
	Fn9058(m, a9)
	a = m.M
y:
	t = Fn11138(m, c+20, 768225)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = Fn11138(m, c+8, 61318)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto g
	}
	Fn48023(m, d, 5, t, w, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto z
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bj {
		goto A
	}
	bk = *I(p.Add(a, u(w)))
	Fn9058(m, bk)
	a = m.M
A:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bl {
		goto B
	}
	bm = *I(p.Add(a, u(t)))
	Fn9058(m, bm)
	a = m.M
B:
	x = Fn11138(m, c+20, 940695)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = Fn11138(m, c+8, 1473332)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto h
	}
	Fn48023(m, d, 6, x, y, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto C
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bw {
		goto D
	}
	bx = *I(p.Add(a, u(y)))
	Fn9058(m, bx)
	a = m.M
D:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < by {
		goto E
	}
	bz = *I(p.Add(a, u(x)))
	Fn9058(m, bz)
	a = m.M
E:
	z = Fn11138(m, c+20, 780104)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	A = Fn11138(m, c+8, 1554049)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto i
	}
	Fn48023(m, d, 7, z, A, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto F
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bJ {
		goto G
	}
	bK = *I(p.Add(a, u(A)))
	Fn9058(m, bK)
	a = m.M
G:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bL {
		goto H
	}
	bM = *I(p.Add(a, u(z)))
	Fn9058(m, bM)
	a = m.M
H:
	C = Fn11138(m, c+20, 750930)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	D = Fn11138(m, c+8, 1554613)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto j
	}
	Fn48023(m, d, 8, C, D, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto I
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bW {
		goto J
	}
	bX = *I(p.Add(a, u(D)))
	Fn9058(m, bX)
	a = m.M
J:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bY {
		goto K
	}
	bZ = *I(p.Add(a, u(C)))
	Fn9058(m, bZ)
	a = m.M
K:
	E = Fn11138(m, c+20, 333822)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn25388(m, H, E)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto L
	}
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b5 {
		goto M
	}
	b6 = *I(p.Add(a, u(E)))
	Fn9058(m, b6)
	a = m.M
M:
	F = Fn11138(m, c+20, 1494531)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn25388(m, l0+56, F)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto N
	}
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < ck {
		goto O
	}
	cl = *I(p.Add(a, u(F)))
	Fn9058(m, cl)
	a = m.M
O:
	m.G0 = c + 32
	return l0
a:
	cc = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11028960
	cd = m.G0
	e = cd - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11028624
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 75, 1))))
	if -1 < ce {
		goto P
	}
	cf = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, cf)
	a = m.M
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 44
	Fn23093(m, e+12)
	a = m.M
	cg = *I(p.Add(a, v(u(d))+32))
	Fn46651(m, l0+32, cg)
	a = m.M
	ch = *I(p.Add(a, v(u(d))+20))
	Fn46652(m, l0+20, ch)
	a = m.M
	*I(p.Add(a, u(d))) = 11028864
	ci = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < ci {
		goto Q
	}
	cj = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, cj)
	a = m.M
Q:
	m.G0 = e + 16
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	return 0
b:
	ad = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ae {
		goto R
	}
	af = *I(p.Add(a, u(f)))
	Fn9058(m, af)
	a = m.M
R:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
k:
	aa = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto S
	}
	ac = *I(p.Add(a, u(g)))
	Fn9058(m, ac)
	a = m.M
S:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto b
c:
	aq = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto T
	}
	as = *I(p.Add(a, u(h)))
	Fn9058(m, as)
	a = m.M
T:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
n:
	an = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ao {
		goto U
	}
	ap = *I(p.Add(a, u(k)))
	Fn9058(m, ap)
	a = m.M
U:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto c
d:
	aD = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aE {
		goto V
	}
	aF = *I(p.Add(a, u(l)))
	Fn9058(m, aF)
	a = m.M
V:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
q:
	aA = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aB {
		goto W
	}
	aC = *I(p.Add(a, u(n)))
	Fn9058(m, aC)
	a = m.M
W:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto d
e:
	aQ = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto X
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
X:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
t:
	aN = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aO {
		goto Y
	}
	aP = *I(p.Add(a, u(q)))
	Fn9058(m, aP)
	a = m.M
Y:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto e
f:
	a3 = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto Z
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
Z:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
w:
	a0 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a1 {
		goto aa
	}
	a2 = *I(p.Add(a, u(s)))
	Fn9058(m, a2)
	a = m.M
aa:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto f
g:
	bg = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bh {
		goto ab
	}
	bi = *I(p.Add(a, u(t)))
	Fn9058(m, bi)
	a = m.M
ab:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
z:
	bd = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < be {
		goto ac
	}
	bf = *I(p.Add(a, u(w)))
	Fn9058(m, bf)
	a = m.M
ac:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto g
h:
	bt = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bu {
		goto ad
	}
	bv = *I(p.Add(a, u(x)))
	Fn9058(m, bv)
	a = m.M
ad:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
C:
	bq = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < br {
		goto ae
	}
	bs = *I(p.Add(a, u(y)))
	Fn9058(m, bs)
	a = m.M
ae:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto h
i:
	bG = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto af
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
af:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
F:
	bD = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bE {
		goto ag
	}
	bF = *I(p.Add(a, u(A)))
	Fn9058(m, bF)
	a = m.M
ag:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto i
j:
	bT = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bU {
		goto ah
	}
	bV = *I(p.Add(a, u(C)))
	Fn9058(m, bV)
	a = m.M
ah:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
I:
	bQ = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bR {
		goto ai
	}
	bS = *I(p.Add(a, u(D)))
	Fn9058(m, bS)
	a = m.M
ai:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto j
L:
	b2 = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b3 {
		goto aj
	}
	b4 = *I(p.Add(a, u(E)))
	Fn9058(m, b4)
	a = m.M
aj:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
N:
	b9 = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < ca {
		goto ak
	}
	cb = *I(p.Add(a, u(F)))
	Fn9058(m, cb)
	a = m.M
ak:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto a
}
func Fn48113(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, b, e, c, L, N, O, f, P, Q, G, g, R, T, H, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, h i
	var ak, k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, l, ax i
	var n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, o, aK, q i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, r, aX, s, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, t, ba, bb, bc, bd i
	var be, bf, bg, w, bh, bi, bj, bk, bl, bm, bn, x, bo, bp, bq, br i
	var bs, bt, bu, y, bv, bw, bx, by, bz, bA, bB, z, bC, A, bD, bE i
	var bF, bG, bH, bI, B, bJ, bK, bL, bM, bN, bO, bP, C, bQ, bR, bS i
	var bT, bU, bV, bW, D, bX, bY, bZ, b0, b1, b2, b3, E, b4, b5, b6 i
	var b7, b8, b9, ca, d, cb, cc, cd, ce, cf, cg, ch, ci i
	var F, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx j
	var cy, cz, cA, cB, cC, cD j
	_ = N
	K = m.G0
	b = K - 48
	m.G0 = b
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = F
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	e = l0 + 44
	base.MemoryFill(m, e, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11030652
	c = l0 + 4
	Fn48114(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn12400(m, l0+8, 18388764)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = Fn11138(m, b+36, 970926)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if Q != 0 {
		goto h
	}
	G = 9359917
i:
	g = Fn11138(m, b+12, G)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn48047(m, b+24, 1433214, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	H = 0
	Fn48023(m, c, H, f, b+24, H)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, af)
	a = m.M
k:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto l
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
l:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ai {
		goto m
	}
	aj = *I(p.Add(a, u(f)))
	Fn9058(m, aj)
	a = m.M
m:
	h = Fn11138(m, b+36, 928503)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = Fn11138(m, b+24, 1433182)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	Fn48023(m, c, 1, h, k, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, u(k)))
	Fn9058(m, au)
	a = m.M
o:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto p
	}
	aw = *I(p.Add(a, u(h)))
	Fn9058(m, aw)
	a = m.M
p:
	l = Fn11138(m, b+36, 929854)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = Fn11138(m, b+24, 1432312)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	Fn48023(m, c, 2, l, n, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto q
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto r
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
r:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
s:
	o = Fn11138(m, b+36, 800478)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = Fn11138(m, b+24, 1455537)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	Fn48023(m, c, 3, o, q, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto t
	}
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto u
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
u:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aV {
		goto v
	}
	aW = *I(p.Add(a, u(o)))
	Fn9058(m, aW)
	a = m.M
v:
	r = Fn11138(m, b+36, 924474)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = Fn11138(m, b+24, 1454629)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	Fn48023(m, c, 4, r, s, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto w
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto x
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
x:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a8 {
		goto y
	}
	a9 = *I(p.Add(a, u(r)))
	Fn9058(m, a9)
	a = m.M
y:
	t = Fn11138(m, b+36, 316946)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn25388(m, e, t)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto z
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bf {
		goto A
	}
	bg = *I(p.Add(a, u(t)))
	Fn9058(m, bg)
	a = m.M
A:
	w = Fn11138(m, b+36, 458664)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn25388(m, e, w)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto B
	}
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bm {
		goto C
	}
	bn = *I(p.Add(a, u(w)))
	Fn9058(m, bn)
	a = m.M
C:
	x = Fn11138(m, b+36, 459004)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn25388(m, e, x)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto D
	}
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bt {
		goto E
	}
	bu = *I(p.Add(a, u(x)))
	Fn9058(m, bu)
	a = m.M
E:
	y = Fn11138(m, b+36, 453951)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn25388(m, e, y)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto F
	}
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bA {
		goto G
	}
	bB = *I(p.Add(a, u(y)))
	Fn9058(m, bB)
	a = m.M
G:
	z = Fn11138(m, b+36, 1493308)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	A = l0 + 56
	Fn25388(m, A, z)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto H
	}
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto I
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
I:
	B = Fn11138(m, b+36, 1492415)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn25388(m, A, B)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto J
	}
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bO {
		goto K
	}
	bP = *I(p.Add(a, u(B)))
	Fn9058(m, bP)
	a = m.M
K:
	C = Fn11138(m, b+36, 870831)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn25388(m, A, C)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto L
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bV {
		goto M
	}
	bW = *I(p.Add(a, u(C)))
	Fn9058(m, bW)
	a = m.M
M:
	D = Fn11138(m, b+36, 1493767)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn25388(m, A, D)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto N
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b2 {
		goto O
	}
	b3 = *I(p.Add(a, u(D)))
	Fn9058(m, b3)
	a = m.M
O:
	E = Fn11138(m, b+36, 458798)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn25388(m, A, E)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto P
	}
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < ch {
		goto Q
	}
	ci = *I(p.Add(a, u(E)))
	Fn9058(m, ci)
	a = m.M
Q:
	m.G0 = b + 48
	return l0
a:
	b9 = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11030700
	ca = m.G0
	d = ca - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < cb {
		goto R
	}
	cc = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, cc)
	a = m.M
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	cd = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, cd)
	a = m.M
	ce = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, ce)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	cf = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < cf {
		goto S
	}
	cg = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, cg)
	a = m.M
S:
	m.G0 = d + 16
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	return 0
b:
	ab = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto T
	}
	ad = *I(p.Add(a, u(f)))
	Fn9058(m, ad)
	a = m.M
T:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
h:
	G = 323968
	goto i
c:
	Y = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto U
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
U:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto b
j:
	V = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < W {
		goto V
	}
	X = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, X)
	a = m.M
V:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto c
d:
	aq = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto W
	}
	as = *I(p.Add(a, u(h)))
	Fn9058(m, as)
	a = m.M
W:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
n:
	an = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ao {
		goto X
	}
	ap = *I(p.Add(a, u(k)))
	Fn9058(m, ap)
	a = m.M
X:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto d
e:
	aD = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aE {
		goto Y
	}
	aF = *I(p.Add(a, u(l)))
	Fn9058(m, aF)
	a = m.M
Y:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
q:
	aA = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aB {
		goto Z
	}
	aC = *I(p.Add(a, u(n)))
	Fn9058(m, aC)
	a = m.M
Z:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto e
f:
	aQ = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto aa
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
aa:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
t:
	aN = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aO {
		goto ab
	}
	aP = *I(p.Add(a, u(q)))
	Fn9058(m, aP)
	a = m.M
ab:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto f
g:
	a3 = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto ac
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
ac:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
w:
	a0 = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a1 {
		goto ad
	}
	a2 = *I(p.Add(a, u(s)))
	Fn9058(m, a2)
	a = m.M
ad:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto g
z:
	bc = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bd {
		goto ae
	}
	be = *I(p.Add(a, u(t)))
	Fn9058(m, be)
	a = m.M
ae:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
B:
	bj = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bk {
		goto af
	}
	bl = *I(p.Add(a, u(w)))
	Fn9058(m, bl)
	a = m.M
af:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
D:
	bq = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < br {
		goto ag
	}
	bs = *I(p.Add(a, u(x)))
	Fn9058(m, bs)
	a = m.M
ag:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
F:
	bx = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < by {
		goto ah
	}
	bz = *I(p.Add(a, u(y)))
	Fn9058(m, bz)
	a = m.M
ah:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
H:
	bE = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bF {
		goto ai
	}
	bG = *I(p.Add(a, u(z)))
	Fn9058(m, bG)
	a = m.M
ai:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
J:
	bL = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bM {
		goto aj
	}
	bN = *I(p.Add(a, u(B)))
	Fn9058(m, bN)
	a = m.M
aj:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
L:
	bS = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bT {
		goto ak
	}
	bU = *I(p.Add(a, u(C)))
	Fn9058(m, bU)
	a = m.M
ak:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
N:
	bZ = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b0 {
		goto al
	}
	b1 = *I(p.Add(a, u(D)))
	Fn9058(m, b1)
	a = m.M
al:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
P:
	b6 = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b7 {
		goto am
	}
	b8 = *I(p.Add(a, u(E)))
	Fn9058(m, b8)
	a = m.M
am:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
}
func Fn48489(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, c, O, g, P, Q, R, T, U, V, W, X, h, Y, k i
	var Z, d, e, f, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l i
	var al, am, n, an, F, ao, G, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, o, aG, q, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, r, aT, s, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, t, a6, w, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, x, bj, y, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, z, bw, A, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, B, bJ, C, bK, H, K, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, D, bW, E, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, L, b7, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	var cv, cw, cx, cy, cz, cA j
	_, _, _, _ = Q, b6, b9, ca
	N = m.G0
	b = N - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11050116)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 11050048
	*I(p.Add(a, u(c))) = 11049924
	g = Fn11138(m, b+100, 122866)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn12400(m, c+24, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(g)))
	Fn9058(m, X)
	a = m.M
n:
	h = Fn11138(m, b+100, 967009)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = Fn11138(m, b+88, 778036)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	d = c + 8
	e = c + 48
	f = c + 60
	Fn46625(m, d, 0, h, k, e, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto o
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ah {
		goto p
	}
	ai = *I(p.Add(a, u(k)))
	Fn9058(m, ai)
	a = m.M
p:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto q
	}
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
q:
	l = Fn11138(m, b+100, 928967)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, 20, 16043876, 4)))
	n = Fn11138(m, b+60, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	F = Fn12957(m, n, 0, 1533984, 49)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	G = F + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = ap
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ci
	*J(p.Add(a, u(F))) = 0
	*I(p.Add(a, u(G))) = 0
	Fn46625(m, d, 1, l, b+72, e, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < aA {
		goto s
	}
	aB = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aB)
	a = m.M
s:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aC {
		goto t
	}
	aD = *I(p.Add(a, u(n)))
	Fn9058(m, aD)
	a = m.M
t:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, u(l)))
	Fn9058(m, aF)
	a = m.M
u:
	o = Fn11138(m, b+100, 923340)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = Fn11138(m, b+48, 873742)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	Fn46625(m, d, 2, o, q, e, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto v
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aP {
		goto w
	}
	aQ = *I(p.Add(a, u(q)))
	Fn9058(m, aQ)
	a = m.M
w:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto x
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
x:
	r = Fn11138(m, b+100, 996653)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = Fn11138(m, b+36, 870475)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	Fn46625(m, d, 3, r, s, e, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto y
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a2 {
		goto z
	}
	a3 = *I(p.Add(a, u(s)))
	Fn9058(m, a3)
	a = m.M
z:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto A
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
A:
	t = Fn11138(m, b+100, 883725)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = Fn11138(m, b+24, 873398)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto h
	}
	Fn46625(m, d, 4, t, w, e, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto B
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bf {
		goto C
	}
	bg = *I(p.Add(a, u(w)))
	Fn9058(m, bg)
	a = m.M
C:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bh {
		goto D
	}
	bi = *I(p.Add(a, u(t)))
	Fn9058(m, bi)
	a = m.M
D:
	x = Fn11138(m, b+100, 749180)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	y = Fn11138(m, b+12, 870446)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto i
	}
	Fn46625(m, d, 5, x, y, e, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto E
	}
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bs {
		goto F
	}
	bt = *I(p.Add(a, u(y)))
	Fn9058(m, bt)
	a = m.M
F:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bu {
		goto G
	}
	bv = *I(p.Add(a, u(x)))
	Fn9058(m, bv)
	a = m.M
G:
	z = Fn11138(m, b+100, 798041)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = Fn11138(m, b, 766470)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto j
	}
	Fn46625(m, d, 6, z, A, e, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto H
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bF {
		goto I
	}
	bG = *I(p.Add(a, u(A)))
	Fn9058(m, bG)
	a = m.M
I:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto J
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
J:
	B = Fn11138(m, b+100, 966515)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	C = Fn11138(m, b+60, 1439473)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto k
	}
	H = c + 72
	K = c + 84
	Fn46625(m, d, 0, B, C, H, K)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto K
	}
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bS {
		goto L
	}
	bT = *I(p.Add(a, u(C)))
	Fn9058(m, bT)
	a = m.M
L:
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bU {
		goto M
	}
	bV = *I(p.Add(a, u(B)))
	Fn9058(m, bV)
	a = m.M
M:
	D = Fn11138(m, b+100, 928938)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = Fn11138(m, b+60, 1431914)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto l
	}
	Fn46625(m, d, 1, D, E, H, K)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto N
	}
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cb {
		goto O
	}
	cc = *I(p.Add(a, u(E)))
	Fn9058(m, cc)
	a = m.M
O:
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cd {
		goto P
	}
	ce = *I(p.Add(a, u(D)))
	Fn9058(m, ce)
	a = m.M
P:
	m.G0 = b + 112
	return c
b:
	return 0
a:
	b5 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = 11050112
	L = *I(p.Add(a, base.MemoryEA(m, 11050112, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = L
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(L+-60)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, 11050112, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+b7)), 0, 4))) = b8
	b9 = Fn46627(m, c+160)
	a = m.M
	ca = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto b
m:
	T = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < U {
		goto Q
	}
	V = *I(p.Add(a, u(g)))
	Fn9058(m, V)
	a = m.M
Q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
c:
	ae = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < af {
		goto R
	}
	ag = *I(p.Add(a, u(h)))
	Fn9058(m, ag)
	a = m.M
R:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
o:
	ab = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ac {
		goto S
	}
	ad = *I(p.Add(a, u(k)))
	Fn9058(m, ad)
	a = m.M
S:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto c
d:
	ax = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ay {
		goto T
	}
	az = *I(p.Add(a, u(l)))
	Fn9058(m, az)
	a = m.M
T:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
e:
	au = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < av {
		goto U
	}
	aw = *I(p.Add(a, u(n)))
	Fn9058(m, aw)
	a = m.M
U:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto d
r:
	ar = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < as {
		goto V
	}
	at = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, at)
	a = m.M
V:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto e
f:
	aM = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		goto W
	}
	aO = *I(p.Add(a, u(o)))
	Fn9058(m, aO)
	a = m.M
W:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
v:
	aJ = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aK {
		goto X
	}
	aL = *I(p.Add(a, u(q)))
	Fn9058(m, aL)
	a = m.M
X:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto f
g:
	aZ = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a0 {
		goto Y
	}
	a1 = *I(p.Add(a, u(r)))
	Fn9058(m, a1)
	a = m.M
Y:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
y:
	aW = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aX {
		goto Z
	}
	aY = *I(p.Add(a, u(s)))
	Fn9058(m, aY)
	a = m.M
Z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto g
h:
	bc = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bd {
		goto aa
	}
	be = *I(p.Add(a, u(t)))
	Fn9058(m, be)
	a = m.M
aa:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
B:
	a9 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < ba {
		goto ab
	}
	bb = *I(p.Add(a, u(w)))
	Fn9058(m, bb)
	a = m.M
ab:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto h
i:
	bp = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bq {
		goto ac
	}
	br = *I(p.Add(a, u(x)))
	Fn9058(m, br)
	a = m.M
ac:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
E:
	bm = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bn {
		goto ad
	}
	bo = *I(p.Add(a, u(y)))
	Fn9058(m, bo)
	a = m.M
ad:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto i
j:
	bC = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bD {
		goto ae
	}
	bE = *I(p.Add(a, u(z)))
	Fn9058(m, bE)
	a = m.M
ae:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
H:
	bz = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bA {
		goto af
	}
	bB = *I(p.Add(a, u(A)))
	Fn9058(m, bB)
	a = m.M
af:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto j
k:
	bP = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bQ {
		goto ag
	}
	bR = *I(p.Add(a, u(B)))
	Fn9058(m, bR)
	a = m.M
ag:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
K:
	bM = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bN {
		goto ah
	}
	bO = *I(p.Add(a, u(C)))
	Fn9058(m, bO)
	a = m.M
ah:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto k
l:
	b2 = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b3 {
		goto ai
	}
	b4 = *I(p.Add(a, u(D)))
	Fn9058(m, b4)
	a = m.M
ai:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
N:
	bZ = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b0 {
		goto aj
	}
	b1 = *I(p.Add(a, u(E)))
	Fn9058(m, b1)
	a = m.M
aj:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto l
}
func Fn48564(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, c, O, g, P, Q, R, T, U, V, W, X, h, Y, k i
	var Z, d, e, f, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l i
	var al, am, n, an, F, ao, G, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, o, aG, q, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, r, aT, s, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, t, a6, w, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, x, bj, y, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, z, bw, A, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, B, bJ, C, bK, H, K, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, D, bW, E, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, L, b7, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	var cv, cw, cx, cy, cz, cA j
	_, _, _, _ = Q, b6, b9, ca
	N = m.G0
	b = N - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11056896)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 11056828
	*I(p.Add(a, u(c))) = 11056704
	g = Fn11138(m, b+100, 162456)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn12400(m, c+24, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(g)))
	Fn9058(m, X)
	a = m.M
n:
	h = Fn11138(m, b+100, 967009)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = Fn11138(m, b+88, 778036)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	d = c + 8
	e = c + 48
	f = c + 60
	Fn46625(m, d, 0, h, k, e, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto o
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ah {
		goto p
	}
	ai = *I(p.Add(a, u(k)))
	Fn9058(m, ai)
	a = m.M
p:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto q
	}
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
q:
	l = Fn11138(m, b+100, 930682)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, 20, 16044116, 4)))
	n = Fn11138(m, b+60, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	F = Fn12957(m, n, 0, 1533847, 35)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	G = F + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = ap
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ci
	*J(p.Add(a, u(F))) = 0
	*I(p.Add(a, u(G))) = 0
	Fn46625(m, d, 1, l, b+72, e, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < aA {
		goto s
	}
	aB = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aB)
	a = m.M
s:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aC {
		goto t
	}
	aD = *I(p.Add(a, u(n)))
	Fn9058(m, aD)
	a = m.M
t:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, u(l)))
	Fn9058(m, aF)
	a = m.M
u:
	o = Fn11138(m, b+100, 798041)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = Fn11138(m, b+48, 766470)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	Fn46625(m, d, 2, o, q, e, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto v
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aP {
		goto w
	}
	aQ = *I(p.Add(a, u(q)))
	Fn9058(m, aQ)
	a = m.M
w:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto x
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
x:
	r = Fn11138(m, b+100, 1009460)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = Fn11138(m, b+36, 766489)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	Fn46625(m, d, 3, r, s, e, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto y
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a2 {
		goto z
	}
	a3 = *I(p.Add(a, u(s)))
	Fn9058(m, a3)
	a = m.M
z:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto A
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
A:
	t = Fn11138(m, b+100, 777348)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = Fn11138(m, b+24, 873108)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto h
	}
	Fn46625(m, d, 4, t, w, e, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto B
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bf {
		goto C
	}
	bg = *I(p.Add(a, u(w)))
	Fn9058(m, bg)
	a = m.M
C:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bh {
		goto D
	}
	bi = *I(p.Add(a, u(t)))
	Fn9058(m, bi)
	a = m.M
D:
	x = Fn11138(m, b+100, 927083)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	y = Fn11138(m, b+12, 325435)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto i
	}
	Fn46625(m, d, 5, x, y, e, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto E
	}
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bs {
		goto F
	}
	bt = *I(p.Add(a, u(y)))
	Fn9058(m, bt)
	a = m.M
F:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bu {
		goto G
	}
	bv = *I(p.Add(a, u(x)))
	Fn9058(m, bv)
	a = m.M
G:
	z = Fn11138(m, b+100, 914065)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = Fn11138(m, b, 845414)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto j
	}
	Fn46625(m, d, 6, z, A, e, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto H
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bF {
		goto I
	}
	bG = *I(p.Add(a, u(A)))
	Fn9058(m, bG)
	a = m.M
I:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto J
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
J:
	B = Fn11138(m, b+100, 966515)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	C = Fn11138(m, b+60, 1439473)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto k
	}
	H = c + 72
	K = c + 84
	Fn46625(m, d, 0, B, C, H, K)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto K
	}
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bS {
		goto L
	}
	bT = *I(p.Add(a, u(C)))
	Fn9058(m, bT)
	a = m.M
L:
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bU {
		goto M
	}
	bV = *I(p.Add(a, u(B)))
	Fn9058(m, bV)
	a = m.M
M:
	D = Fn11138(m, b+100, 929505)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = Fn11138(m, b+60, 1433302)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto l
	}
	Fn46625(m, d, 1, D, E, H, K)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto N
	}
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cb {
		goto O
	}
	cc = *I(p.Add(a, u(E)))
	Fn9058(m, cc)
	a = m.M
O:
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cd {
		goto P
	}
	ce = *I(p.Add(a, u(D)))
	Fn9058(m, ce)
	a = m.M
P:
	m.G0 = b + 112
	return c
b:
	return 0
a:
	b5 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = 11056892
	L = *I(p.Add(a, base.MemoryEA(m, 11056892, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = L
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(L+-60)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, 11056892, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+b7)), 0, 4))) = b8
	b9 = Fn46627(m, c+160)
	a = m.M
	ca = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto b
m:
	T = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < U {
		goto Q
	}
	V = *I(p.Add(a, u(g)))
	Fn9058(m, V)
	a = m.M
Q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
c:
	ae = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < af {
		goto R
	}
	ag = *I(p.Add(a, u(h)))
	Fn9058(m, ag)
	a = m.M
R:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
o:
	ab = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ac {
		goto S
	}
	ad = *I(p.Add(a, u(k)))
	Fn9058(m, ad)
	a = m.M
S:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto c
d:
	ax = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ay {
		goto T
	}
	az = *I(p.Add(a, u(l)))
	Fn9058(m, az)
	a = m.M
T:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
e:
	au = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < av {
		goto U
	}
	aw = *I(p.Add(a, u(n)))
	Fn9058(m, aw)
	a = m.M
U:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto d
r:
	ar = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < as {
		goto V
	}
	at = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, at)
	a = m.M
V:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto e
f:
	aM = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		goto W
	}
	aO = *I(p.Add(a, u(o)))
	Fn9058(m, aO)
	a = m.M
W:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
v:
	aJ = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aK {
		goto X
	}
	aL = *I(p.Add(a, u(q)))
	Fn9058(m, aL)
	a = m.M
X:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto f
g:
	aZ = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a0 {
		goto Y
	}
	a1 = *I(p.Add(a, u(r)))
	Fn9058(m, a1)
	a = m.M
Y:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
y:
	aW = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aX {
		goto Z
	}
	aY = *I(p.Add(a, u(s)))
	Fn9058(m, aY)
	a = m.M
Z:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto g
h:
	bc = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bd {
		goto aa
	}
	be = *I(p.Add(a, u(t)))
	Fn9058(m, be)
	a = m.M
aa:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
B:
	a9 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < ba {
		goto ab
	}
	bb = *I(p.Add(a, u(w)))
	Fn9058(m, bb)
	a = m.M
ab:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto h
i:
	bp = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bq {
		goto ac
	}
	br = *I(p.Add(a, u(x)))
	Fn9058(m, br)
	a = m.M
ac:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
E:
	bm = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bn {
		goto ad
	}
	bo = *I(p.Add(a, u(y)))
	Fn9058(m, bo)
	a = m.M
ad:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto i
j:
	bC = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bD {
		goto ae
	}
	bE = *I(p.Add(a, u(z)))
	Fn9058(m, bE)
	a = m.M
ae:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
H:
	bz = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bA {
		goto af
	}
	bB = *I(p.Add(a, u(A)))
	Fn9058(m, bB)
	a = m.M
af:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto j
k:
	bP = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bQ {
		goto ag
	}
	bR = *I(p.Add(a, u(B)))
	Fn9058(m, bR)
	a = m.M
ag:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
K:
	bM = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bN {
		goto ah
	}
	bO = *I(p.Add(a, u(C)))
	Fn9058(m, bO)
	a = m.M
ah:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto k
l:
	b2 = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b3 {
		goto ai
	}
	b4 = *I(p.Add(a, u(D)))
	Fn9058(m, b4)
	a = m.M
ai:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
N:
	bZ = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b0 {
		goto aj
	}
	b1 = *I(p.Add(a, u(E)))
	Fn9058(m, b1)
	a = m.M
aj:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto l
}
func Fn54936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, S, an, ao, ap, E, aq, h, F, ar, as, at, au, av, e i
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, T, aJ, aK i
	var aL, aM, aN, f, G, aO, aP, H, aQ, W, aR, X, Y, y, Z, aa i
	var ab, s, z, A, aS, aT, C, o, aU, aV, t, w, K, g, q, aW i
	var aX, L, c, aY, ac, aZ, a0, a1, d, a2, a3, a4, a5, N, a6, a7 i
	var a8, ad, a9, ae, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, O, bk i
	var bl, bm, bn, bo, bp, bq, br, P, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, l, af, n i
	var bN, ag, Q, bO, bP, ah, bQ, x, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5 i
	var b6, ai, aj, ak, r, al, b7, b8, b9, ca, cb, D, cc, cd, ce, cf j
	var R, cg, ch, ci j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aL, aO, aW, bf, bi, bm, bq, bE, bL, bO, bQ, bZ
	am = m.G0
	b = am - 80
	m.G0 = b
	if l1 != 0 {
		h = 0
		goto h
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if u(S+-1) < 2 {
		goto q
	}
	if S != 0 {
		goto r
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if 7 < u(F) {
		goto s
	}
	if i(1)<<(uint(F)%32)&166 != 0 {
		goto t
	}
	if F == 0 {
		goto u
	}
s:
	Fn58989(m, 889639, 504076, 1642)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 1632
	*I(p.Add(a, v(u(b))+52)) = 504076
	b6 = *J(p.Add(a, v(u(b))+52))
	*J(p.Add(a, v(u(b))+24)) = b6
	Fn53641(m, E, b+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = E
	goto h
r:
	E = l0 + 240
	goto i
q:
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	E = ao + ap*9120 + 192
	goto i
a:
	return
v:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	as = Fn54925(m, l0, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto z
	}
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	e = au + av*9120
	if l1 != 0 {
		goto A
	}
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), u(aw))
	ax = base.AtomicLoad32_8u(m, e, i(60))
	if ax != 1 {
		goto B
	}
	ay = 0
	base.AtomicStore32_8(m, e, i(60), ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	Fn57688(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = aC + 1
B:
	ai = *J(p.Add(a, u(l0)))
	aD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(aD))
	aE = base.AtomicLoad32_8u(m, h, i(16))
	if aE != 1 {
		r = ai
		goto j
	}
	aF = 0
	base.AtomicStore32_8(m, h, i(16), aF)
	T = h + 4
	ak = ai
C:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn57688(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = aM + 1
	r = ak
j:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	f = base.I32_wrap_i64(j(v(r) >> 32))
	G = base.I32_wrap_i64(r)
	aO = 0
	aP = *I(p.Add(a, k[17]))
	al = r & 4294967295 * 1048577
	b7 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	b8 = base.I64_rem_u_s(al+j(v(r)>>38)^1653893711, b7)
	H = aP + base.I32_wrap_i64(b8)*9120
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(9016), 4)))))
	if u(aQ) < 512 {
		goto D
	}
	W = *I(p.Add(a, k[18]))
	if W != 0 {
		goto E
	}
D:
	t = f
	w = f + 1
f:
	if u(w) <= u(t) {
		x = 0
		goto d
	}
	K = t
	g = 0
F:
	if u(g+aN) < u(l2) {
		q = K
		goto G
	}
	if u(f) < u(K) {
		n = g
		goto k
	}
	q = f
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = q
	aW = 0
	aX = *I(p.Add(a, k[17]))
	b9 = j(*U(p.Add(a, k[19])))
	ca = base.I64_rem_u_s(al+base.I64_extend_i32_u(i(u(q)>>6))^1653893711, b9)
	L = aX + base.I32_wrap_i64(ca)*9120
	c = Fn54533(m, L, b+72, b+68)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if c == 0 {
		l = g
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if u(ac+-1) < 2 {
		goto H
	}
	if ac != 0 {
		goto I
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 80
	return
z:
	if l1 != 0 {
		goto c
	}
	bU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(bU))
	bV = base.AtomicLoad32_8u(m, h, i(16))
	if bV != 1 {
		goto c
	}
	bW = 0
	base.AtomicStore32_8(m, h, i(16), bW)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = b0 + 1
	goto c
A:
	aj = *J(p.Add(a, u(l0)))
	aG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(8816), 4))), u(aG))
	aH = base.AtomicLoad32_8u(m, e, i(8844))
	if aH != 1 {
		r = aj
		goto j
	}
	aI = 0
	base.AtomicStore32_8(m, e, i(8844), aI)
	T = e + 8820
	ak = aj
	goto C
E:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 240, 4)))
	X = i(u(aR) >> 4)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 248, 4)))
	if u(X) < u(Y) {
		goto J
	}
	y = Y
K:
	Z = base.I32_div_u_s(f, y)
	aa = 1
	ab = (Z + aa) * y
	s = Z * y
	if W == aa {
		goto L
	}
	t = s
	w = ab
	goto f
J:
	y = X
	goto K
L:
	if f-s == 0 {
		goto M
	}
	z = f
N:
	A = z + -1
	if u(A) < u(s) {
		C = z
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = A
	*I(p.Add(a, v(u(b))+72)) = G
	aS = Fn54961(m, b+72, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		C = z
		goto l
	}
	if s != A {
		z = A
		goto N
	}
M:
	C = s
l:
	o = f + 1
O:
	if u(ab) <= u(o) {
		t = C
		w = o
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = o
	aU = Fn54961(m, b+72, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		o = o + 1
		goto O
	}
	t = C
	w = o
	goto f
d:
	bR = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = bR + x
	if l1 != 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 1668
	*I(p.Add(a, v(u(b))+44)) = 504076
	ch = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, u(b))) = ch
	Fn52839(m, e+32, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto c
k:
	if u(n) < 2 {
		x = n
		goto d
	}
	bN = 0
	ag = *I(p.Add(a, k[20]))
	if ag&4194304 == bN {
		x = n
		goto d
	}
	D = base.I64_extend_i32_u(n + -1)
	Q = 0
	bO = 18432376
	cc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18432376), 8)))))
	cd = cc + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18432376), 8))), v(cd))
	if ag&16777216 == Q {
		goto m
	}
	bP = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bP, i(18432472), 8))), v(D))
	ce = *J(p.Add(a, k[21]))
	if D <= ce {
		goto m
	}
	*J(p.Add(a, k[21])) = D
m:
	ah = 0
	bQ = 18432280
	cf = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ah, i(18432280), 8)))))
	R = cf + D
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ah, i(18432280), 8))), v(R))
	cg = *J(p.Add(a, k[22]))
	if R <= cg {
		x = n
		goto d
	}
	*J(p.Add(a, k[22])) = R
	x = n
	goto d
Q:
	n = l
	goto k
b:
	af = q + 1
	if u(af) < u(w) {
		K = af
		g = l
		goto F
	}
	goto Q
n:
	*I(p.Add(a, v(u(b))+64)) = 1559
	*I(p.Add(a, v(u(b))+60)) = 504076
	cb = *J(p.Add(a, v(u(b))+60))
	*J(p.Add(a, v(u(b))+16)) = cb
	Fn53641(m, d, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	a3 = Fn54925(m, c, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto e
	}
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
	if a5 != 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if N == 0 {
		goto y
	}
	a6 = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	if a6 != a7 {
		goto x
	}
	a8 = base.AtomicLoad32_8u(m, N, i(32))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	a9 = *I(p.Add(a, v(u(c))+80))
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a9, i(24), 4)))))
	if ad != ae {
		goto R
	}
	if a8 != 0 {
		goto w
	}
R:
	if ad == ae {
		goto e
	}
	ba = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(ba))
	bb = base.AtomicLoad32_8u(m, d, i(16))
	if bb != 1 {
		goto S
	}
	bc = 0
	base.AtomicStore32_8(m, d, i(16), bc)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = bg + 1
S:
	bh = *I(p.Add(a, v(u(b))+68))
	bi = Fn53742(m, L, c, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	l = g
	goto b
I:
	d = c + 240
	goto n
H:
	a0 = *I(p.Add(a, k[17]))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	d = a0 + a1*9120 + 192
	goto n
e:
	O = *I(p.Add(a, v(u(b))+68))
	bk = m.G1
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+376)), 0, 4)))
	bm = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, O, i(20), 4))), base.Ui32(bl)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), base.Ui32(i(1))))
	if bn|268435456 != -1 {
		goto T
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	Fn57688(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = br + 1
T:
	P = i(*B(p.Add(a, v(u(c))+21)))
	if u(P+-1) < 2 {
		goto o
	}
	if P == 5 {
		goto o
	}
	if P == 0 {
		goto v
	}
	Fn58989(m, 1434845, 504076, 1571)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l1 != 0 {
		goto p
	}
	if q == f {
		goto p
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if bt != 1 {
		goto g
	}
p:
	bu = Fn54925(m, c, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto g
	}
	if q == f {
		goto U
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
	if bw != 0 {
		goto g
	}
U:
	bx = Fn54933(m, L, c, l1, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto V
	}
	l = g + 1
	goto b
g:
	bG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bG))
	bH = base.AtomicLoad32_8u(m, d, i(16))
	if bH != 1 {
		l = g
		goto b
	}
	bI = 0
	base.AtomicStore32_8(m, d, i(16), bI)
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = bM + 1
	l = g
	goto b
V:
	bz = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bz))
	bA = base.AtomicLoad32_8u(m, d, i(16))
	if bA != 1 {
		l = g
		goto b
	}
	bB = 0
	base.AtomicStore32_8(m, d, i(16), bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = bF + 1
	l = g
	goto b
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 1670
	*I(p.Add(a, v(u(b))+36)) = 504076
	ci = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+8)) = ci
	Fn52839(m, e+8816, b+8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, c, d, aw, A, ax, P, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, Q, aI, aJ, R, aK, aL, aM, aN, T, g, aO, aP, aQ, aR, aS i
	var aT, C, aU, h, aV, aW, l, W, X, aX, aY, aZ, n, a0, a1, Y i
	var e, a2, Z, a3, a4, aa, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, f, bk, o, bl, q, ab, ac, bm, ad, D, r i
	var bn, bo, bp, bq, br, bs, E, bt, F, bu, bv, bw, G, ae, bx, by i
	var bz, af, s, bA, bB, bC, bD, bE, bF, bG, bH, bI, ag, t, ah, bJ i
	var ai, bK, bL, aj, bM, bN, bO, bP, H, K, L, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ak, b8, al i
	var b9, ca, cb, cc, cd, ce, am, an, cf, cg, w, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, ao, cq, cr, ap, N, cs, ct, cu, cv, cw, aq, cx i
	var cy, ar, O i
	var x, cz, cA, cB, y, as, cC, z, at, cD, cE, cF, cG, au, cH, cI j
	var cJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aK, aL, aS, aW, aZ, bg, bl, bx, bB, bE, bH, bM, bO, bT, cc
	_, _, _, _, _, _ = ci, cl, co, cs, cv, cC
	av = m.G0
	c = av - 1840
	m.G0 = c
	d = Fn44939(m, c+104, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+56), 0, 8))) = x
	A = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c+92), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 40, 44))) = d
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+8)) = A
	*J(p.Add(a, base.MemoryEA32(m, u(c), 48, 56))) = x
	ax = *I(p.Add(a, base.MemoryEA32(m, 0, 18380688, 18380692)))
	*I(p.Add(a, v(u(c))+44)) = ax
	*J(p.Add(a, base.MemoryEA32(m, u(c), 96, 104))) = x
	*J(p.Add(a, v(u(c))+84)) = x
	P = base.AtomicLoad32_8u(m, l0, i(86))
	if P != 0 {
		goto d
	}
	ay = i(*B(p.Add(a, k[23])))
	if ay&1 != 0 {
		goto d
	}
	az = *I(p.Add(a, k[24]))
	aA = Fn44898(m, az, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	aC = base.AtomicLoad32_8u(m, l0, i(40))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 212, 216))) = 617
	*I(p.Add(a, v(u(c))+208)) = 338297
	aD = *I(p.Add(a, base.MemoryEA32(m, 0, 18516648, 18516652)))
	cz = *J(p.Add(a, v(u(c))+208))
	*J(p.Add(a, u(c))) = cz
	Fn52839(m, aD+256, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, k[25]))
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aG, i(296), 4)))))
	Q = *I(p.Add(a, k[25]))
	if aH == aF {
		goto p
	}
	aI = *I(p.Add(a, base.MemoryEA32(m, u(Q), 288, 292)))
	cA = *J(p.Add(a, base.MemoryEA32(m, u(aI), 56, 64)))
	y = cA
q:
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	if aJ == 0 {
		goto r
	}
	R = 1
	base.AtomicStore32_8(m, l0, i(84), R)
	aK = 24
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8)))))
	cC = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8))), base.Ui64(j(1))))
	aL = 80
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	aN = *I(p.Add(a, base.MemoryEA32(m, u(l0), 64, 68)))
	*I(p.Add(a, v(u(l0))+64)) = aM + aN
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), u(T))
	g = *I(p.Add(a, k[25]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(256), 4))), u(T))
	aO = base.AtomicLoad32_8u(m, g, i(284))
	if aO != R {
		goto s
	}
	aP = 0
	base.AtomicStore32_8(m, g, i(284), aP)
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(g), 260, 264)))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[16])) = aT + 1
s:
	z = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+1792), 0, 8))) = z
	C = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c+1828), 0, 1))) = b(C)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1776, 1780))) = d
	*I(p.Add(a, v(u(c))+1772)) = C
	*I(p.Add(a, v(u(c))+1744)) = C
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1784, 1792))) = z
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1832, 1840))) = z
	*J(p.Add(a, v(u(c))+1820)) = z
	aU = *I(p.Add(a, k[26]))
	*I(p.Add(a, v(u(c))+1780)) = aU
	h = c + 1744
	aV = *I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4)))
	if aV == 0 {
		goto t
	}
	aW = Fn9546(m, c+1748)
	a = m.M
t:
	l = c + 224
	W = 63
u:
	*I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4))) = l + 8
	X = W + -1
	if X != 0 {
		l = l + 24
		W = X
		goto u
	}
	aX = *I(p.Add(a, base.MemoryEA32(m, u(h), 76, 80)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+1720), 16, 20))) = aX
	*I(p.Add(a, v(u(h))+76)) = c + 208
	aY = *I(p.Add(a, u(h)))
	if aY == 0 {
		goto v
	}
	aZ = Fn9550(m, c+1748)
	a = m.M
v:
	n = l0 + base.I32_wrap_i64(as)&1*12
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(n), 4, 8)))
	a1 = *I(p.Add(a, u(n)))
	Y = c + 168 | 4
	e = a1
w:
	if e == a0 {
		goto x
	}
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(e), 68, 72)))
	if a2 != 1 {
		goto y
	}
	Z = 0
	a3 = Fn44906(m, c+1744, e+1, Z, Z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	G = a3
e:
	if G == 0 {
		e = e + 72
		goto w
	}
	ae = 0
z:
	bx = Fn44910(m, c+1744)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = 0
	base.AtomicStore32_8(m, l0, i(84), bz)
	af = base.AtomicLoad32_8u(m, l0, i(86))
	if af != 0 {
		goto A
	}
	s = Fn52838(m, c+208, 3, 11980)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4))) = 11150376
	bB = Fn9639(m, s+4, 1550780, 33)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto B
	}
	bO = Fn59015(m, s)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
A:
	H = ae
	K = af ^ 1
f:
	if P != 0 {
		goto g
	}
	L = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1744, 1748))) = L
	bQ = Fn44923(m, c+8, c+1744, L, L)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c+216), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+208)) = 0
	if bQ < 1 {
		goto C
	}
	bS = *I(p.Add(a, v(u(c))+1744))
	bT = Fn7951(m, c+208, bS)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto h
	}
C:
	Fn55482(m, c+208)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto h
	}
	b0 = *I(p.Add(a, v(u(c))+1744))
	Fn9058(m, b0)
	a = m.M
	b1 = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < b1 {
		goto g
	}
	b2 = *I(p.Add(a, v(u(c))+208))
	b3 = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
g:
	au = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	if au == -1 {
		goto D
	}
	if v(y) <= v(au) {
		goto E
	}
D:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(y))
	Fn58834(m, y)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn58523(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
E:
	if H == 0 {
		goto F
	}
	if K == 0 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 60, 68))) = 0
	b6 = i(*B(p.Add(a, k[27])))
	if b6 != 0 {
		goto i
	}
j:
	ce = 0
	am = *I(p.Add(a, k[24]))
	*B(p.Add(a, v(u(c))+208)) = b(ce)
H:
	an = Fn44893(m, am, l1, c+208)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if an != 0 {
		goto I
	}
	cg = i(*B(p.Add(a, v(u(c))+208)))
	if cg&1 == 0 {
		goto H
	}
I:
	cH = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, am, i(8), 8))), v(cH))
	if an == 0 {
		goto k
	}
F:
	w = Fn52838(m, c+208, 1, 11980)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4))) = 11150416
	ci = Fn9639(m, w+4, 416145, 31)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto J
	}
	cs = Fn59015(m, w)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
k:
	if aC == 0 {
		goto K
	}
	cu = 0
	base.AtomicStore32_8(m, l0, i(40), cu)
K:
	cv = Fn44910(m, c+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	aq = 0
	cx = *I(p.Add(a, base.MemoryEA32(m, u(d), 52, 56)))
	Fn44942(m, d+48, cx)
	a = m.M
	cy = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, cy)
	a = m.M
	ar = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = aq
	if ar == aq {
		goto L
	}
	Fn9058(m, ar)
	a = m.M
L:
	O = *I(p.Add(a, v(u(d))+4))
	if O == 0 {
		goto M
	}
	*I(p.Add(a, v(u(d))+8)) = O
	Fn9058(m, O)
	a = m.M
M:
	m.G0 = c + 1840
	return
c:
	return
a:
	cn = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = Fn44910(m, c+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	ao = 0
	cq = *I(p.Add(a, base.MemoryEA32(m, u(d), 52, 56)))
	Fn44942(m, d+48, cq)
	a = m.M
	cr = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, cr)
	a = m.M
	ap = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = ao
	if ap == ao {
		goto N
	}
	Fn9058(m, ap)
	a = m.M
N:
	N = *I(p.Add(a, v(u(d))+4))
	if N == 0 {
		goto O
	}
	*I(p.Add(a, v(u(d))+8)) = N
	Fn9058(m, N)
	a = m.M
O:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto c
p:
	cB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(184), 8)))))
	y = cB
	goto q
r:
	ag = 0
	t = *I(p.Add(a, k[25]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(256), 4))), u(ag))
	ah = 1
	bJ = base.AtomicLoad32_8u(m, t, i(284))
	if bJ != ah {
		H = ah
		K = ag
		goto f
	}
	ai = 0
	base.AtomicStore32_8(m, t, i(284), ai)
	bK = *I(p.Add(a, base.MemoryEA32(m, u(t), 260, 264)))
	Fn57688(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aj = 1
	bM = 0
	bN = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[16])) = bN + aj
	H = aj
	K = ai
	goto f
b:
	bG = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = Fn44910(m, c+1744)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto a
l:
	*I(p.Add(a, v(u(c))+168)) = 14721240
	bu = i(*S(p.Add(a, v(u(c))+199)))
	if -1 < bu {
		G = F
		goto e
	}
	bv = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	bw = *I(p.Add(a, v(u(c))+196))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
	G = F
	goto e
x:
	be = base.AtomicLoad32_8u(m, l0, i(86))
	if be != 0 {
		goto P
	}
	Fn44921(m, c+1744, c+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = Fn44920(m, c+8, c+1744)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
Q:
	f = 0
	bk = *I(p.Add(a, v(u(c))+1792))
	o = *I(p.Add(a, v(u(c))+1784))
	bl = base.B2i32(o < f)
	if o < f {
		goto R
	}
	q = o
S:
	ab = 0
	if ab < q {
		goto T
	}
	ac = ab
U:
	bm = *I(p.Add(a, v(u(c))+1788))
	if o < f {
		goto V
	}
	ad = c + 1788
W:
	D = ad
	r = 0
X:
	if ac == r {
		E = f
		goto m
	}
	bn = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	if bn == 0 {
		D = D + 4
		r = r + 1
		goto X
	}
	if q <= r {
		E = f
		goto m
	}
	bo = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = bo + 1
	bp = 0
	bq = *I(p.Add(a, k[24]))
	br = Fn44890(m, bq, c+1744, bp)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	E = br
m:
	bt = *I(p.Add(a, u(n)))
	*I(p.Add(a, v(u(n))+4)) = bt
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8))), v(as))
	ae = base.B2i32(E == 0)
	goto z
y:
	at = 0
	*J(p.Add(a, base.MemoryEA32(m, u(Y), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA32(m, u(Y+8), 0, 8))) = at
	*I(p.Add(a, v(u(c))+168)) = 14721240
	aa = Fn9646(m, c+188, 9359917)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+200)) = 0
	a6 = Fn65730(m, c+168, e+1, 64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto n
	}
	if a6 != 0 {
		goto Y
	}
	F = 1
	goto l
n:
	ba = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 168, 172))) = 14721240
	bb = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 199, 200))))
	if -1 < bb {
		goto Z
	}
	bc = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	bd = *I(p.Add(a, v(u(c))+196))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto b
Y:
	a8 = Fn44915(m, c+1744, c+168)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto n
	}
	F = a8
	goto l
P:
	bi = *I(p.Add(a, k[28]))
	Fn44990(m, bi, c+1744)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto Q
R:
	q = bk
	goto S
T:
	ac = q
	goto U
V:
	ad = bm
	goto W
B:
	bD = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = Fn59015(m, s)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
h:
	bW = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 219, 220))))
	if -1 < bX {
		goto aa
	}
	bY = *I(p.Add(a, v(u(c))+208))
	bZ = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
i:
	cb = *I(p.Add(a, k[28]))
	cc = Fn44994(m, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto j
G:
	b7 = base.AtomicLoad32_8u(m, l0, i(40))
	ak = i(*B(p.Add(a, k[27])))
	if b7 != 0 {
		goto o
	}
	b8 = 0
	al = *I(p.Add(a, k[29]))
	b9 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 64, 68)))
	if (ak^-1)&base.B2i32(al != b8)&base.B2i32(u(al) < u(b9)) != 0 {
		goto o
	}
	ca = *I(p.Add(a, v(u(l0))+60))
	if u(ca) < 50 {
		goto k
	}
o:
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 60, 68))) = 0
	if ak&1 == 0 {
		goto j
	}
	goto i
J:
	ck = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn59015(m, w)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
}
func Fn56062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, c, K, L, as, at, e, f, au, av, aw, ax, ay, N, az, n i
	var aA, aB, aC, aD, o, aE, s, O, P, Q, t, q, R, T, aF, aG i
	var aH, U, aI, aJ, aK, r, w, V, aL, x, aM, y, aN, W, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, X, a3, a4 i
	var a5, a6, a7, Y, Z, a8, a9, ba, bb, bc, bd, be, bf, bg, aa, z i
	var A, bh, bi, bj, bk, bl, bm, ab, bn, bo, bp, C, ac, ad, ae, af i
	var bq, ag, D, ah, ai, aj, br, ak, E, al, bs, bt, bu, bv, bw, bx i
	var by, am, an, bz, ao, F, ap, bA, bB, bC, bD, G i
	var g, aq, l, d, bE, bF, bG, bH, bI j
	_, _, _, _, _ = a4, bn, bs, bx, bA
	ar = m.G0
	c = ar - 3056
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if K == 0 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	if L != 0 {
		e = L
		goto k
	}
j:
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	e = at
k:
	f = Fn52812(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if aw == av {
		goto l
	}
	G = 165
d:
	m.G0 = c + 3056
	return G
a:
	return 0
l:
	ax = Fn52861(m, c+2544, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		G = 207
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	az = m.G0
	n = az - 16
	m.G0 = n
	Fn14679(m, e, 0, N, n+8)
	a = m.M
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 225, 1))))
	if aA != 0 {
		goto e
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1442, 1))))
	if aB&24 == 0 {
		goto e
	}
	Fn14679(m, e, 1, N, n+8)
	a = m.M
e:
	aC = 1
	*B(p.Add(a, v(u(f))+225)) = b(aC)
	m.G0 = n + 16
	Fn52818(m, f, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2496, 4))) = o
	base.MemoryFill(m, c+2500, i(0), i(40))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2540, 4))) = aE
	*I(p.Add(a, v(u(o))+184)) = c + 2496
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1940)), 0, 1))) = b(s)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1960)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1968)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+1932)) = g
	*J(p.Add(a, v(u(c))+1924)) = 2199023256064
	O = 18399584
	*I(p.Add(a, v(u(c))+1920)) = O
	*I(p.Add(a, v(u(c))+1916)) = O
	*I(p.Add(a, v(u(c))+1912)) = s
	*J(p.Add(a, v(u(c))+1904)) = g
	*I(p.Add(a, v(u(c))+1948)) = s
	*J(p.Add(a, v(u(c))+1952)) = g
	*I(p.Add(a, v(u(c))+1944)) = 4192
	base.MemoryFill(m, c+2000, i(0), i(69))
	base.MemoryFill(m, c+2072, i(0), i(68))
	aq = *J(p.Add(a, k[30]))
	*J(p.Add(a, v(u(c))+2148)) = aq
	*J(p.Add(a, v(u(c))+2140)) = aq
	base.MemoryFill(m, c+2160, i(0), i(137))
	base.MemoryFill(m, c+2300, i(0), i(65))
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2384)), 0, 1))) = b(P)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2376)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2400)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2408)), 0, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2416)), 0, 1))) = b(P)
	*J(p.Add(a, v(u(c))+2368)) = l
	*J(p.Add(a, v(u(c))+2392)) = l
	base.MemoryFill(m, c+2420, i(0), i(69))
	Q = 0
	*B(p.Add(a, v(u(c))+164)) = b(Q)
	*I(p.Add(a, v(u(c))+160)) = Q
	*J(p.Add(a, v(u(c))+152)) = 0
	base.MemoryFill(m, c+64, i(0), i(84))
	base.MemoryFill(m, c+168, i(0), i(84))
	t = 0
	*I(p.Add(a, v(u(c))+1788)) = t
	*H(p.Add(a, v(u(c))+268)) = h(t)
	*I(p.Add(a, v(u(c))+264)) = t
	*J(p.Add(a, v(u(c))+256)) = -1
	base.MemoryFill(m, c+272, i(0), i(1514))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1816)), 0, 1))) = b(q)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1836)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1844)), 0, 1))) = b(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1856)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1861)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1880)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1888)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1896)), 0, 1))) = b(q)
	*J(p.Add(a, v(u(c))+1808)) = d
	*J(p.Add(a, v(u(c))+1800)) = 2199023256064
	R = 18399584
	*I(p.Add(a, v(u(c))+1796)) = R
	*I(p.Add(a, v(u(c))+1792)) = R
	*I(p.Add(a, v(u(c))+1824)) = q
	*J(p.Add(a, v(u(c))+1828)) = d
	*I(p.Add(a, v(u(c))+1820)) = 4192
	*J(p.Add(a, v(u(c))+1848)) = d
	*J(p.Add(a, v(u(c))+1872)) = d
	T = Fn54105(m, e, o, l2, c+2544, c+1904, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if T != 0 {
		C = T
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 344, 4)))
	U = m.T0[aH].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	aK = *I(p.Add(a, u(U)))
	r = aK
	w = 0
m:
	if r == aJ {
		ab = w
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	Fn54116(m, V, c+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	x = Fn9646(m, c+20, 9359917)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	y = Fn9646(m, c+8, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto h
	}
	W = 0
	Fn54117(m, x, y, c+48, W, W, c+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto o
	}
	aX = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aX {
		goto p
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aZ = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
p:
	a0 = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < a0 {
		goto q
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a2 = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
q:
	X = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < X {
		goto i
	}
	a3 = *I(p.Add(a, v(u(c))+36))
	if u(a3) < 512 {
		goto i
	}
	a4 = Fn28100(m, c+64, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	Fn28089(m, c+1904)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	z = 1
	A = w
r:
	bh = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bh {
		goto s
	}
	bi = *I(p.Add(a, v(u(c))+32))
	bj = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
s:
	bk = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < bk {
		goto t
	}
	bl = *I(p.Add(a, v(u(c))+48))
	bm = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	if z != 4 {
		goto v
	}
	ab = A
n:
	bn = Fn28100(m, c+64, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	Fn28089(m, c+1904)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	C = ab
f:
	ac = *I(p.Add(a, v(u(c))+1848))
	ad = 0
	*I(p.Add(a, v(u(c))+1848)) = ad
	if ac == ad {
		goto w
	}
	Fn9058(m, ac)
	a = m.M
w:
	ae = *I(p.Add(a, v(u(c))+1788))
	if ae == 0 {
		goto x
	}
	af = 0
	*I(p.Add(a, v(u(c))+1788)) = af
	bq = *I(p.Add(a, v(u(c))+1804))
	*I(p.Add(a, v(u(c))+1800)) = bq
	*I(p.Add(a, v(u(c))+1812)) = af
	ag = 18399584
	*I(p.Add(a, v(u(c))+1796)) = ag
	*I(p.Add(a, v(u(c))+1792)) = ag
	D = ae
y:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if ah != 0 {
		D = ah
		goto y
	}
x:
	ai = *I(p.Add(a, v(u(c))+1912))
	if ai == 0 {
		goto z
	}
	aj = 0
	*I(p.Add(a, v(u(c))+1912)) = aj
	br = *I(p.Add(a, v(u(c))+1928))
	*I(p.Add(a, v(u(c))+1924)) = br
	*I(p.Add(a, v(u(c))+1936)) = aj
	ak = 18399584
	*I(p.Add(a, v(u(c))+1920)) = ak
	*I(p.Add(a, v(u(c))+1916)) = ak
	E = ai
A:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, E)
	a = m.M
	if al != 0 {
		E = al
		goto A
	}
z:
	bs = Fn46843(m, c+2496)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	Fn52819(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto B
	}
	G = C
	goto d
b:
	bw = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = Fn14699(m, c+64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1912, 4)))
	if am == 0 {
		goto C
	}
	an = 0
	*I(p.Add(a, v(u(c))+1912)) = an
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1928, 4)))
	*I(p.Add(a, v(u(c))+1924)) = bz
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1936, 4))) = an
	ao = 18399584
	*I(p.Add(a, v(u(c))+1920)) = ao
	*I(p.Add(a, v(u(c))+1916)) = ao
	F = am
D:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	if ap != 0 {
		F = ap
		goto D
	}
C:
	bA = Fn46843(m, c+2496)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn52819(m, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto E
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
v:
	C = 122
	goto f
u:
	r = r + 4
	w = A
	goto m
F:
	if Z != 0 {
		goto G
	}
	aa = 0
H:
	z = aa
	A = Z
	goto r
g:
	bd = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < be {
		goto I
	}
	bf = *I(p.Add(a, v(u(c))+48))
	bg = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto b
c:
	a9 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ba {
		goto J
	}
	bb = *I(p.Add(a, v(u(c))+32))
	bc = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto g
h:
	aT = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aU {
		goto K
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aW = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto c
o:
	aP = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aQ {
		goto L
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aS = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto h
i:
	a7 = *I(p.Add(a, v(u(c))+32))
	if X < 0 {
		goto M
	}
	Y = c + 32
N:
	Z = Fn52971(m, e, Y, V, c+64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	goto F
M:
	Y = a7
	goto N
G:
	aa = 4
	goto H
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58539(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, c, d, Y, Z, bc, aa, ab, bd, ac, be, l, w, bf, bg, bh i
	var bi, bj, bk, bl, ad, x, bm, y, ae, af, ag, bn, bo, E, z, ah i
	var F, ai, aj, ak, bp, al, G, am, bq, br, an, ao, bs, bt, bu, bv i
	var bw, bx, by, n, bz, bA, bB, bC, bD, ap, aq, K, ar, as, at, L i
	var bE, bF, N, au, av, aw, ax, bG, O, bH, ay, bI, bJ, bK, bL, az i
	var bM, bN, bO, bP, bQ, g, r, A, P, bR, aA, aB, aC, Q, aD, aE i
	var aF, bS, bT, aG, s, e, C, bU, bV, bW, aH, bX, bY, bZ, b0, D i
	var aI, b1, aJ, aK, aL, aM, b2, aN, R, aO, b3, T, aP, aQ, aR, aS i
	var b4, b5, V, W, aT, aU, aV, aW, aX, aY, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, aZ, cf, cg, ch, ci, o, cj, ck, a0, cl, cm, cn, co i
	var a1, a2, X, cp, a3, cq, cr, a4, cs, ct, cu, cv, cw, cx, t, a5 i
	var a6, cy, a7, a8, cz, cA, cB, cC, cD, cE, f, cF, cG, cH, cI, cJ i
	var cK, cL, cM, q i
	var cN, a9, cO, ba, cP, cQ, cR, cS, cT j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bK, bN, bY, cc, cg, cm, co, cy, cz, cG, cL, cP
	bb = m.G0
	c = bb - 8816
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if Y != 0 {
		aa = Y
		goto m
	}
	Z = Fn58696(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Z
	aa = Z
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if ab != 0 {
		l = ab
		goto n
	}
	bd = *I(p.Add(a, u(l0)))
	ac = Fn58697(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = ac
	l = ac
n:
	w = Fn53374(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if w == 0 {
		goto o
	}
	Fn53490(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn53412(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
o:
	bi = 0
	bj = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	bk = Fn57624(m, l, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ad = i(*B(p.Add(a, k[31])))
	if bk != 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+324)) = 11200428
	x = Fn15420(m, c+328)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+468)) = 4294980202
	y = 12906
	ae = 0
	af = *I(p.Add(a, k[32]))
	if af == ae {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if bn == 0 {
		goto f
	}
	bo = Fn11504(m, ag, y)
	a = m.M
	G = bo
g:
	*I(p.Add(a, u(c))) = l
	if ad&1 != 0 {
		goto q
	}
	am = 1506319
r:
	*I(p.Add(a, v(u(c))+4)) = am
	bq = Fn9423(m, c+624, 8192, G, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		f = x
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 8))) = 0
	if u(bq+-1) <= 8190 {
		goto s
	}
	an = 0
	t = an
	a5 = an
	a6 = bi
t:
	cy = base.B2i32(base.I32_extend8_s(t) < 0)
	if base.I32_extend8_s(t) < 0 {
		goto u
	}
	a7 = c + 584
v:
	if base.I32_extend8_s(t) < 0 {
		goto w
	}
	a8 = t & 255
x:
	cz = Fn9639(m, x, a7, a8)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto y
	}
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))))
	if -1 < cI {
		goto z
	}
	cJ = *I(p.Add(a, v(u(c))+584))
	cK = *I(p.Add(a, v(u(c))+592))
	Fn9018(m, cJ, cK&2147483647)
	a = m.M
z:
	*I(p.Add(a, v(u(c))+324)) = 11150416
	cL = Fn59015(m, c+324)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	q = 57
c:
	m.G0 = c + 8816
	return q
a:
	return 0
b:
	cF = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cG = Fn15421(m, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
A:
	cv = *I(p.Add(a, v(u(c))+588))
	cw = *I(p.Add(a, v(u(c))+584))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))))
	t = cx
	a5 = cw
	a6 = cv
	goto t
p:
	n = Fn57598(m, l, 439, 100, ad&1, c+483)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 483, 1))))
	if bA != 1 {
		q = 65
		goto c
	}
	if w != 0 {
		goto B
	}
	bB = 0
	bC = i(*H(p.Add(a, k[33])))
	bD = i(*B(p.Add(a, k[34])))
	ap = bC | bD<<16
	aq = ap & 131071
	if aq == 16384 {
		L = bB
		goto C
	}
	K = 10
	ar = 0
D:
	as = ar + 64
	at = 1
	if u(at<<(uint(K)%32)) < u(aq) {
		K = K + at
		ar = as
		goto D
	}
	L = as
C:
	if ap&131072 == 0 {
		ax = L
		goto E
	}
	bE = 0
	bF = *I(p.Add(a, k[35]))
	N = 10
	au = bE
F:
	av = au + 2
	aw = 1
	if u(aw<<(uint(N)%32)) < u(bF&131071) {
		N = N + aw
		au = av
		goto F
	}
	ax = av | L
E:
	bG = *I(p.Add(a, v(u(c))+476))
	O = Fn53399(m, bG, d, ax, 4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if O == 0 {
		goto G
	}
	a9 = 0
	cO = Fn9101(m, n, a9, 1)
	a = m.M
	ba = Fn9101(m, n, a9, 2)
	a = m.M
	cP = Fn9101(m, n, cO, 0)
	a = m.M
	if ba == -1 {
		goto H
	}
	ay = 0
	cQ = j(*U(p.Add(a, k[36])))
	cR = base.I64_div_u_s(ba, cQ)
	bI = Fn53379(m, l, base.I32_wrap_i64(cR), O, ay, ay, -2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		g = O
		goto h
	}
	bK = Fn57604(m, n)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto i
	}
	az = Fn53384(m, c+172, 1, 12907, c+476)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = 11150416
	bN = Fn59015(m, az)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		f = d
		goto b
	}
	q = 11
	goto c
f:
	E = ae
	z = -40
I:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[14]))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[15]))), 0, 4)))
	if y < F {
		goto J
	}
	if y < ah+F {
		goto K
	}
J:
	ai = z + 4
	if ai != 0 {
		E = ah + E
		z = ai
		goto I
	}
	G = 0
	goto g
K:
	aj = 0
	ak = E + y - F
	if ak < aj {
		al = aj
		goto L
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ak*24+i(k[37]))), 0, 4)))
	al = bp
L:
	G = al
	goto g
q:
	am = 1506410
	goto r
s:
	ao = c + 624
	bs = Fn9478(m, ao)
	a = m.M
	bt = Fn7953(m, c+584, ao, bs)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		goto A
	}
	bv = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))))
	if -1 < bw {
		goto M
	}
	bx = *I(p.Add(a, v(u(c))+584))
	by = *I(p.Add(a, v(u(c))+592))
	Fn9018(m, bx, by&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	f = x
	goto b
e:
	*I(p.Add(a, v(u(c))+588)) = 33
	C = Fn57617(m, c+584, l, n, e, 0, 65536, c+580, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if C == 10 {
		goto N
	}
	bV = Fn59013(m, C)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+528)) = bV
	aH = Fn52938(m, c+624, 3, 12901, g+16, c+528)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = 11150376
	bY = Fn59015(m, aH)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		f = d
		goto b
	}
	if e == 0 {
		o = C
		goto d
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-b0)
	a = m.M
	o = C
d:
	cj = Fn57604(m, n)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+483)) = b(cj)
	if o == 10 {
		goto O
	}
	a0 = Fn53384(m, c+20, 1, 12908, c+476)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = 11150416
	cm = Fn59015(m, a0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		f = d
		goto b
	}
	q = o
	goto c
P:
	aG = 0
	s = *I(p.Add(a, v(u(c))+624))
	if s == aG {
		e = aG
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 4))) = 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4))) = s - P
	e = s
	goto e
G:
	Fn58989(m, 206920, 504676, 589)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn58989(m, 1075847, 504676, 593)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = r
	*J(p.Add(a, v(u(c))+612)) = 0
	*I(p.Add(a, v(u(c))+596)) = r
	*B(p.Add(a, v(u(c))+592)) = b(r)
	*I(p.Add(a, v(u(c))+584)) = 512
	*I(p.Add(a, v(u(c))+580)) = r
	A = *I(p.Add(a, k[36]))
	P = Fn9055(m, A+65536)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		f = d
		goto b
	}
	if P == 0 {
		e = r
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4))) = P + 1
	*I(p.Add(a, v(u(c))+528)) = A + 65535
	aA = 65536
	aB = c + 624
	aC = c + 528
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if u(Q) < u(aA) {
		goto k
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aE = (aD + A + -1) & (0 - A)
	aF = aE - aD
	if u(Q-aA) < u(aF) {
		goto k
	}
	*I(p.Add(a, u(aB))) = aE
	*I(p.Add(a, u(aC))) = Q - aF
k:
	goto P
B:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4)))
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 88, 1))) = b(bQ)
	g = w
	goto h
i:
	goto a
N:
	D = c + 572
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+578)), 0, 1))))
	aJ = i(u(aI)>>6) & 15
	if aJ != 0 {
		goto Q
	}
	aK = 16384
R:
	aL = aK & 130560
	aM = b1<<16&-131072 | aL
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aN = i(u(aI)>>1) & 15
	if aN != 0 {
		goto S
	}
	R = aM & 16645632
	aO = aL
T:
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 2))) = h(R)
	b3 = i(u(R) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+578)), 0, 1))) = b(b3)
	*I(p.Add(a, u(D))) = aO | b2&-131072
	T = *I(p.Add(a, k[36]))
	if u(T) < 32769 {
		goto U
	}
	aP = 4194304
V:
	if u(T) < 16385 {
		goto W
	}
	aQ = aP
X:
	aR = base.I32_div_u_s(aQ, T)
	aS = 3
	b4 = *I(p.Add(a, u(D)))
	b5 = base.I32_div_u_s(b4&131071, aR)
	V = e + (i(u(aR<<1+7)>>(uint(aS)%32))+24)*b5 + 150
	W = 11179342
	aT = aS
Y:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aU != aV {
		goto Z
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		V = V + aW
		W = W + aW
		aT = aX
		goto Y
	}
	aY = 0
aa:
	if aY == 0 {
		goto ab
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-b6)
	a = m.M
	o = 10
	goto d
j:
	goto a
Q:
	aK = i(512) << (uint(aJ) % 32)
	goto R
S:
	R = aM | 131072
	aO = i(512) << (uint(aN) % 32) & 130048
	goto T
ab:
	*I(p.Add(a, v(u(c))+492)) = 0
	*I(p.Add(a, v(u(c))+488)) = c + 496
	*I(p.Add(a, v(u(c))+484)) = c + 528
	b7 = *I(p.Add(a, v(u(g))+112))
	b8 = Fn53293(m, b7, c+484, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		f = d
		goto b
	}
	if b8 == 0 {
		goto ac
	}
	ca = *I(p.Add(a, v(u(g))+112))
	*I(p.Add(a, v(u(g))+112)) = ca | 8192
	cb = *I(p.Add(a, v(u(g))+20))
	cc = Fn53471(m, cb, 1, c+528, c+496)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto l
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-ce)
	a = m.M
	aZ = Fn53384(m, c+624, 3, 13795, g+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = 11150376
	cg = Fn59015(m, aZ)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		f = d
		goto b
	}
	o = 10
	goto d
U:
	aP = 2097152
	goto V
W:
	aQ = 1048576
	goto X
Z:
	aY = aU - aV
	goto aa
ac:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-ci)
	a = m.M
	o = 1000
	goto d
l:
	goto a
O:
	co = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18516408, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 18516412, 4)))
	if a1 == a2 {
		goto ad
	}
	X = a1
ae:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if cp == d {
		goto af
	}
	a3 = X + 4
	if a3 != a2 {
		X = a3
		goto ae
	}
ad:
	cq = Fn53411(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto ag
	}
	if cq == 0 {
		goto ah
	}
af:
	a4 = 10
	if 50799999 < u(d+50800016) {
		q = a4
		goto c
	}
	cs = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	Fn58723(m, cs, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	q = a4
	goto c
ah:
	Fn58989(m, 116002, 504676, 631)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	goto a
y:
	cB = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))))
	if -1 < cC {
		goto ai
	}
	cD = *I(p.Add(a, v(u(c))+584))
	cE = *I(p.Add(a, v(u(c))+592))
	Fn9018(m, cD, cE&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	f = x
	goto b
u:
	a7 = a5
	goto v
w:
	a8 = a6
	goto x
}
func Fn59111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ba, b, am, an, bb, ao, ap, bc, aq, bd, X, n, ar, f, l, be i
	var G, bf, k, as, at, bg, bh, bi, Y, bj, au, bk, Z, av, bl, bm i
	var bn, bo, K, aa, aw, ab, ac, ad, bp, bq, ax, ay, az, br, bs, bt i
	var bu, L, d, t, N, aA, w, ae, aB, A, bv, bw, aC, bx, af, by i
	var aD, s, bz, aE, aF, g, bA, aG, bB, bC, bD, O, bE, bF, bG, bH i
	var aH, x, P, ag, aI, o, aJ, aK, aL, c, bI, aM, bJ, bK, bL, Q i
	var bM, bN, aN, bO, bP, bQ, R, aO, aP, aQ, ah, y, bR, aR, C, aS i
	var ai, bS, S, aT, aj, D, aU, q, bT, bU, aV, bV, bW, aW, aX, bX i
	var bY, bZ, b0, T, b1, b2, b3, E, U, aY, aZ, a0, a1, a2, b4, b5 i
	var a3, a4, V, F, ak, al, a5, W, z, a6, e, b6, b7, b8, a7, b9 i
	var a8, ca, a9, cb, r i
	var cc, cd, ce, cf, cg, ch j
	_, _, _, _, _ = bz, bT, bZ, b1, b9
	ba = m.G0
	b = ba - 80
	m.G0 = b
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	an = base.B2i32(l4 == 0) | base.B2i32(am != 15)
	if an != 0 {
		goto B
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if bb != 0 {
		r = 0
		goto a
	}
	*I(p.Add(a, u(l5))) = 0
C:
	ap = 1
	if l0 == 0 {
		X = ap
		goto u
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if bc != 1919252592 {
		X = ap
		goto u
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aq != 0 {
		goto v
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if bd != 0 {
		goto v
	}
	X = 66306
u:
	*I(p.Add(a, u(l5))) = X
	r = 0
a:
	m.G0 = b + 80
	return r
B:
	ao = 0
	if ao < am {
		r = ao
		goto a
	}
	goto C
v:
	if l1 == 0 {
		goto c
	}
	if l2 < -1 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ar = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if base.B2i32(n == ar)&base.B2i32(ar < f) != 0 {
		goto c
	}
	if -1 < f {
		goto D
	}
c:
	*I(p.Add(a, u(l5))) = 1
	r = 0
	goto a
D:
	l = *I(p.Add(a, v(u(l0))+20))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if be == 0 {
		*I(p.Add(a, u(l5))) = 66306
		r = 0
		goto a
	}
	if l2 != -1 {
		k = l2
		goto E
	}
	G = 0
F:
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+G)), 0, 2))))
	if bf != 0 {
		G = G + 2
		goto F
	}
	k = G >> 1
E:
	if aq == 0 {
		goto G
	}
	as = *I(p.Add(a, v(u(l))+16))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 52, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 44, 4)))
	if bg != 0 {
		goto H
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	K = bi
	aa = bh
I:
	if aa <= K {
		L = 0
		goto w
	}
	aw = aa - K
	ab = 0
	ac = n
	ad = K << 1
J:
	if f <= ab {
		goto K
	}
	bp = *I(p.Add(a, v(u(l0))+24))
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp+ad)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))) = h(bq)
K:
	ax = 2
	ay = ab + 1
	if aw != ay {
		ab = ay
		ac = ac + ax
		ad = ad + ax
		goto J
	}
	L = aw
w:
	if k < 1 {
		e = L
		goto d
	}
	d = L
	t = 0
L:
	N = *I(p.Add(a, u(l5)))
	if 0 < N {
		e = d
		goto d
	}
	aA = 1
	w = t + aA
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = w
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+t<<(uint(aA)%32))), 0, 2))))
	if ae == 36 {
		goto M
	}
	if ae == 92 {
		goto N
	}
	if f <= d {
		goto h
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(n+d<<1)), 0, 2))) = h(ae)
h:
	a5 = 1
	W = a5
	z = d + a5
i:
	if W == 0 {
		e = z
		goto d
	}
	a6 = *I(p.Add(a, v(u(b))+76))
	if a6 < k {
		d = z
		t = a6
		goto L
	}
	e = z
d:
	if f <= e {
		goto O
	}
	b6 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n+e<<1)), 0, 2))) = h(b6)
j:
	if e < 1 {
		goto x
	}
	a7 = *I(p.Add(a, u(l4)))
	if a7 < 1 {
		goto x
	}
	b9 = base.B2i32(e < f)
	if e < f {
		goto P
	}
	a8 = 0
Q:
	*I(p.Add(a, u(l4))) = a8
	ca = *I(p.Add(a, u(l3)))
	if e < f {
		goto R
	}
	a9 = f
S:
	*I(p.Add(a, u(l3))) = ca + a9<<1
x:
	if an != 0 {
		r = e
		goto a
	}
	cb = *I(p.Add(a, u(l5)))
	if 0 < cb {
		r = e
		goto a
	}
	*I(p.Add(a, u(l5))) = 15
	r = e
	goto a
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	az = *I(p.Add(a, v(u(l))+16))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8)))
	cg = *J(p.Add(a, v(u(l))+112))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 28, 4)))
	bt = m.T0[bs].(func(*base.Module, i, j, j, i, i, i) i)(m, az, cf, cg, n, f, b+12)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	L = bt
	goto w
H:
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = Y
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8)))
	bj = *I(p.Add(a, v(u(at))+28))
	au = m.T0[bj].(func(*base.Module, i, j, j, i, i, i) i)(m, as, 0, cc, Y, Y, b+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	Z = 0
	*I(p.Add(a, v(u(b))+12)) = Z
	av = *I(p.Add(a, v(u(l))+16))
	cd = *J(p.Add(a, v(u(l))+128))
	ce = *J(p.Add(a, v(u(l))+112))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 28, 4)))
	bn = m.T0[bm].(func(*base.Module, i, j, j, i, i, i) i)(m, av, cd, ce, Z, Z, b+12)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		K = au
		aa = au + bn
		goto I
	}
b:
	return 0
M:
	aD = 66325
	if k <= w {
		V = d
		F = aD
		goto k
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+w<<1)), 0, 2))))
	bz = base.B2i32(s&64512 != 55296)
	if s&64512 != 55296 {
		g = s
		goto l
	}
	aE = t + 2
	if aE == k {
		g = s
		goto l
	}
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aE<<1)), 0, 2))))
	if aF&64512 != 56320 {
		g = s
		goto l
	}
	g = s<<10 + aF + -56613888
l:
	if 55295 < u(g) {
		goto T
	}
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>4)&268435454)), 11355840, 2))))
	O = bA<<2 + g&31
m:
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(O<<1)), 11355840, 2))))
	if base.B2i32(bE&31 == 9) == 0 {
		goto U
	}
	bF = *I(p.Add(a, v(u(l))+4))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 108, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	aH = 0
	x = w
	P = aH
	ag = aH
V:
	aI = l1 + x<<1
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 2))))
	if o&63488 != 55296 {
		goto n
	}
	if o&1024 != 0 {
		goto W
	}
	aJ = x + 1
	if aJ == k {
		goto n
	}
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aJ<<1)), 0, 2))))
	if aK&64512 != 56320 {
		c = o
		goto e
	}
	c = o<<10 + aK + -56613888
e:
	if 55295 < u(c) {
		goto X
	}
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&268435454)), 11355840, 2))))
	Q = bI<<2 + c&31
o:
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q<<1)), 11355840, 2))))
	if base.B2i32(bM&31 == 9) == 0 {
		E = N
		U = P
		goto p
	}
	if 55295 < u(c) {
		goto Y
	}
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&268435454)), 11355840, 2))))
	R = bN<<2 + c&31
q:
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(R<<1)), 11355840, 2))))
	aP = -1
	if u(aO) < 704 {
		goto Z
	}
	aQ = aP
aa:
	ah = aQ + P*10
	if bH < ah {
		goto ab
	}
	y = x + 1
	*I(p.Add(a, v(u(b))+76)) = y
	if o&64512 != 55296 {
		C = y
		goto r
	}
	if y == k {
		C = y
		goto r
	}
	bR = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+y<<1)), 0, 2))))
	if bR&64512 != 56320 {
		C = y
		goto r
	}
	aR = x + 2
	*I(p.Add(a, v(u(b))+76)) = aR
	C = aR
r:
	if C < k {
		x = C
		P = ah
		ag = ag + -1
		goto V
	}
	E = N
	U = ah
p:
	if 0 < E {
		ak = d
		al = E
		goto y
	}
	aY = 0
	if n != 0 {
		goto ac
	}
	aZ = aY
ad:
	a0 = f - d
	a1 = 0
	if a1 < a0 {
		goto ae
	}
	a2 = a1
af:
	b4 = Fn59107(m, l0, U, aZ, a2, l5)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	a3 = b4 + d
	a4 = *I(p.Add(a, u(l5)))
	if a4 != 15 {
		ak = a3
		al = a4
		goto y
	}
	V = a3
	F = aY
k:
	*I(p.Add(a, u(l5))) = F
	ak = V
	al = F
y:
	W = base.B2i32(al < 1)
	z = ak
	goto i
N:
	if k <= w {
		e = d
		goto d
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+w<<1)), 0, 2))))
	if aB&65503 != 85 {
		goto z
	}
	A = Fn60554(m, 24292, b+76, k, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if A == -1 {
		goto z
	}
	if 65535 < A {
		goto ag
	}
	if f <= d {
		goto h
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(n+d<<1)), 0, 2))) = h(A)
	goto h
z:
	if f <= d {
		goto ah
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(n+d<<1)), 0, 2))) = h(aB)
ah:
	af = 1
	by = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, v(u(b))+76)) = by + af
	W = af
	z = d + af
	goto i
ag:
	if f <= d {
		goto ai
	}
	bw = i(u(A)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(n+d<<1)), 0, 2))) = h(bw)
ai:
	aC = d + 1
	if f <= aC {
		goto aj
	}
	bx = A&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(n+aC<<1)), 0, 2))) = h(bx)
aj:
	W = 1
	z = d + 2
	goto i
U:
	if g != 123 {
		V = d
		F = aD
		goto k
	}
	*I(p.Add(a, v(u(b))+12)) = 11515044
	aS = 2
	*H(p.Add(a, v(u(b))+16)) = h(aS)
	ai = t + aS
	*I(p.Add(a, v(u(b))+76)) = ai
	if s&64512 != 55296 {
		goto f
	}
	if ai == k {
		goto f
	}
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+ai<<1)), 0, 2))))
	if bS&64512 != 56320 {
		goto f
	}
	*I(p.Add(a, v(u(b))+76)) = t + 3
f:
	S = *I(p.Add(a, v(u(b))+76))
	if k <= S {
		goto g
	}
	aT = 1
	aj = S + aT
	*I(p.Add(a, v(u(b))+76)) = aj
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+S<<(uint(aT)%32))), 0, 2))))
	if D&64512 != 55296 {
		q = D
		goto s
	}
	if aj == k {
		q = D
		goto s
	}
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aj<<1)), 0, 2))))
	if aU&64512 != 56320 {
		q = D
		goto s
	}
	*I(p.Add(a, v(u(b))+76)) = S + 2
	q = D<<10 + aU + -56613888
s:
	if u(q&-33+-65) < 26 {
		goto ak
	}
	if 8 < u(q+-49) {
		goto al
	}
ak:
	bT = Fn60361(m, b+12, q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto A
	}
	aV = 0
	if q == 125 {
		T = aV
		goto t
	}
	bV = *I(p.Add(a, u(l5)))
	if bV < 1 {
		goto f
	}
	T = aV
t:
	b1 = Fn60353(m, b+12)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = *I(p.Add(a, u(l5)))
	E = b3
	U = T
	goto p
T:
	if 65535 < u(g) {
		goto am
	}
	if u(g) < 56320 {
		goto an
	}
	aG = 0
ao:
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG+i(u(g)>>4)&268435454)), 11355840, 2))))
	O = bB<<2 + g&31
	goto m
am:
	if 1114111 < u(g) {
		O = 4876
		goto m
	}
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>10)&4194302)), 11360000, 2))))
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>4)&126+bC<<1)), 11355840, 2))))
	O = bD<<2 + g&31
	goto m
an:
	aG = 640
	goto ao
ab:
	if ag != 0 {
		E = N
		U = P
		goto p
	}
	V = d
	F = 8
	goto k
n:
	c = o
	goto e
W:
	if x < 1 {
		goto n
	}
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI+-2)), 0, 2))))
	if aL&64512 != 55296 {
		c = o
		goto e
	}
	c = o + aL<<10 + -56613888
	goto e
X:
	if 65535 < u(c) {
		goto ap
	}
	if u(c) < 56320 {
		goto aq
	}
	aM = 0
ar:
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM+i(u(c)>>4)&268435454)), 11355840, 2))))
	Q = bJ<<2 + c&31
	goto o
ap:
	if 1114111 < u(c) {
		Q = 4876
		goto o
	}
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>10)&4194302)), 11360000, 2))))
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&126+bK<<1)), 11355840, 2))))
	Q = bL<<2 + c&31
	goto o
aq:
	aM = 640
	goto ar
Y:
	if 65535 < u(c) {
		goto as
	}
	if u(c) < 56320 {
		goto at
	}
	aN = 0
au:
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN+i(u(c)>>4)&268435454)), 11355840, 2))))
	R = bO<<2 + c&31
	goto q
as:
	if 1114111 < u(c) {
		R = 4876
		goto q
	}
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>10)&4194302)), 11360000, 2))))
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&126+bP<<1)), 11355840, 2))))
	R = bQ<<2 + c&31
	goto q
at:
	aN = 640
	goto au
Z:
	aQ = i(u(aO)>>6) + aP
	goto aa
g:
	*I(p.Add(a, u(l5))) = 66325
	T = 0
	goto t
av:
	if aX != 0 {
		T = aX
		goto t
	}
	goto g
A:
	bY = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = Fn60353(m, b+12)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto b
al:
	if q != 125 {
		goto g
	}
	bW = *I(p.Add(a, v(u(l0))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 140, 4)))
	if aW == 0 {
		goto g
	}
	aX = Fn60058(m, aW, b+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto A
	}
	goto av
ac:
	aZ = n + d<<1
	goto ad
ae:
	a2 = a0
	goto af
O:
	b7 = *I(p.Add(a, u(l5)))
	if 0 < b7 {
		goto j
	}
	b8 = *I(p.Add(a, u(l4)))
	if e == b8 {
		*I(p.Add(a, u(l5))) = -124
		goto j
	}
	*I(p.Add(a, u(l5))) = 15
	goto j
P:
	a8 = a7 - e
	goto Q
R:
	a9 = e
	goto S
}
func Fn60831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bv, c, bw, bx, aI, aJ, by, bz, bA, bB, bC, bD, bE, t, bF, aK i
	var aL, bG, aM, bH, z, aN, d, bI, bJ, N, aO, bK, O, aP, g, aQ i
	var P, bL, bM, bN, aR, o, bO, Q, R, bP, bQ, S, aS, A, aT, T i
	var aU, U, bR, V, W, bS, X, Y, bT, bU, bV, bW, bX, bY, bZ, b0 i
	var e, b1, b2, Z, aV, b3, aa, aW, l, aX, ab, b4, b5, b6, aY, q i
	var b7, ac, ad, b8, b9, ae, aZ, C, a0, af, a1, ag, ca, ah, ai, cb i
	var aj, ak, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, w, co i
	var a2, a3, cp, D, E, a4, cq, cr, cs, f, ct, cu, al, a5, cv, am i
	var a6, n, a7, an, cw, cx, cy, a8, r, cz, ao, ap, cA, cB, aq, a9 i
	var F, ba, ar, bb, as, cC, at, au, cD, av, aw, cE, cF, bc, cG, ax i
	var cH, G, bd, ay, be, cI, az, bf, aA, cJ, cK, bg, cL, aB, cM, K i
	var bh, aC, bi, cN, aD, bj, aE, cO, cP, cQ, cR, cS, cT, cU, cV, cW i
	var cX, cY, cZ, s i
	var bk, c0, L, c1, c2, c3, aF, x, bl, bm, bn, aG, bo, bp, y, bq j
	var br, bs, aH, bt, bu, c4 j
	_, _, _, _, _, _, _, _, _, _ = by, bW, bZ, cf, ci, ck, cm, cT, cW, cY
	bv = m.G0
	c = bv - 18656
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = 0
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if bw != 0 {
		goto q
	}
	s = -4
b:
	m.G0 = c + 18656
	return s
q:
	base.MemoryFill(m, c+136, i(0), i(18520))
	bk = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = bk
	*J(p.Add(a, v(u(c))+144)) = bk
	bx = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 307, 1))) = b(bx)
	*J(p.Add(a, v(u(c))+256)) = 1125865547366392
	*J(p.Add(a, v(u(c))+248)) = 520192
	*J(p.Add(a, v(u(c))+128)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 8))) = 223673892864
	*I(p.Add(a, v(u(c))+264)) = 16
	*J(p.Add(a, v(u(c))+160)) = 2097144
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18648, 4))) = 215244
	*I(p.Add(a, v(u(c))+v(k[38]))) = l1
	*I(p.Add(a, v(u(c))+300)) = 1024
	*J(p.Add(a, v(u(c))+152)) = 9223372036854775807
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aI&512 != 0 {
		goto r
	}
	aJ = 262144
s:
	*I(p.Add(a, v(u(c))+296)) = aI&-4196873 | aJ | 4196360
	by = 0
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 14887500, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 14887536, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i) i)(m, l1, bz)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	*J(p.Add(a, v(u(c))+160)) = c0
	bD = *I(p.Add(a, v(u(l0))+472))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	t = Fn60832(m, l0, l1, c+128, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aK = 0
	aL = base.B2i32(t != aK)
	if t == aK {
		D = t
		E = aL
		goto c
	}
	bG = i(*B(p.Add(a, v(u(c))+308)))
	if bG&1 == 0 {
		D = t
		E = aL
		goto c
	}
	aM = t
t:
	bH = 0
	*B(p.Add(a, v(u(c))+308)) = b(bH)
	z = *I(p.Add(a, v(u(c))+296))
	aN = 1081344
	if z&aN != aN {
		goto u
	}
	*I(p.Add(a, v(u(c))+296)) = z & -1048577
	d = Fn9626(m, c+96)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = 0
	aO = Fn64572(m, bJ, 65536, N, N)
	a = m.M
	if aO == N {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 3
v:
	bK = *I(p.Add(a, u(d)))
	O = 0
	aP = Fn64572(m, bK, 2, O, O)
	a = m.M
	if aP == O {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 10751
w:
	g = 25
x:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[39]))), 0, 1))))
	if aQ == 47 {
		goto g
	}
	if aQ == 92 {
		goto g
	}
	g = g + -1
	goto x
r:
	aJ = 131072
	goto s
a:
	return 0
c:
	if E != 0 {
		s = D
		goto b
	}
	a4 = 0
	cq = *I(p.Add(a, v(u(l0))+472))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 4, 4)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	if L == c3 {
		s = a4
		goto b
	}
	cs = i(*B(p.Add(a, v(u(l2))+3)))
	if cs&32 != 0 {
		s = a4
		goto b
	}
	f = Fn9626(m, c+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	al = 0
	a5 = Fn64572(m, cu, 65536, al, al)
	a = m.M
	if a5 == al {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = 3
y:
	cv = *I(p.Add(a, u(f)))
	am = 0
	a6 = Fn64572(m, cv, 2, am, am)
	a = m.M
	if a6 == am {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8))) = 10753
z:
	n = 25
A:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[39]))), 0, 1))))
	if a7 == 47 {
		goto h
	}
	if a7 == 92 {
		goto h
	}
	n = n + -1
	goto A
B:
	D = w
	E = a3
	goto c
i:
	w = Fn60832(m, l0, l1, c+128, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a2 = 0
	a3 = base.B2i32(w != a2)
	if w == a2 {
		D = w
		E = a3
		goto c
	}
	cp = i(*B(p.Add(a, v(u(c))+308)))
	if cp&1 != 0 {
		aM = w
		goto t
	}
	goto B
C:
	cm = Fn9629(m, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto i
u:
	if z&262144 == 0 {
		s = aM
		goto b
	}
	*I(p.Add(a, v(u(c))+296)) = z&-425985 | 131072
	e = Fn9626(m, c+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = 0
	aV = Fn64572(m, b2, 65536, Z, Z)
	a = m.M
	if aV == Z {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 3
D:
	b3 = *I(p.Add(a, u(e)))
	aa = 0
	aW = Fn64572(m, b3, 2, aa, aa)
	a = m.M
	if aW == aa {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 10752
E:
	l = 25
F:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[39]))), 0, 1))))
	if aX == 47 {
		goto j
	}
	if aX == 92 {
		goto j
	}
	l = l + -1
	goto F
g:
	P = 0
	if g != 0 {
		o = P
		goto d
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[40]))), 0, 1))))
	if bL != 112 {
		o = P
		goto d
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[41]))), 0, 1))))
	if bM != 108 {
		o = P
		goto d
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[42]))), 0, 1))))
	if bN == 95 {
		goto G
	}
	aR = 0
H:
	o = aR
d:
	if o == 0 {
		goto k
	}
	bO = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, bO, 512, Q, Q)
	a = m.M
	if R == Q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = o
	bP = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = bP
k:
	bQ = *I(p.Add(a, u(d)))
	S = 0
	aS = Fn64572(m, bQ, 128, S, S)
	a = m.M
	if aS == S {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 961
I:
	A = 40
J:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[43]))), 0, 1))))
	if aT == 47 {
		goto l
	}
	if aT == 92 {
		goto l
	}
	T = -1
	aU = A + T
	if aU != T {
		A = aU
		goto J
	}
	U = T
K:
	bR = *I(p.Add(a, u(d)))
	V = 0
	W = Fn64572(m, bR, 64, V, V)
	a = m.M
	if W == V {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 39 - U
	*I(p.Add(a, u(W))) = U + 511425
L:
	bS = *I(p.Add(a, u(d)))
	X = 0
	Y = Fn64572(m, bS, 256, X, X)
	a = m.M
	if Y == X {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 6
	*I(p.Add(a, u(Y))) = 215244
M:
	bT = *I(p.Add(a, v(u(l0))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 212, 4)))
	*I(p.Add(a, v(u(c))+16)) = bV
	bW = Fn9627(m, d, 10751, c+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto N
	}
	goto C
G:
	aR = 305676
	goto H
N:
	bY = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = Fn9629(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
l:
	U = A
	goto K
j:
	ab = 0
	if l != 0 {
		q = ab
		goto e
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[40]))), 0, 1))))
	if b4 != 112 {
		q = ab
		goto e
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[41]))), 0, 1))))
	if b5 != 108 {
		q = ab
		goto e
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[42]))), 0, 1))))
	if b6 == 95 {
		goto O
	}
	aY = 0
P:
	q = aY
e:
	if q == 0 {
		goto m
	}
	b7 = *I(p.Add(a, u(e)))
	ac = 0
	ad = Fn64572(m, b7, 512, ac, ac)
	a = m.M
	if ad == ac {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = q
	b8 = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = b8
m:
	b9 = *I(p.Add(a, u(e)))
	ae = 0
	aZ = Fn64572(m, b9, 128, ae, ae)
	a = m.M
	if aZ == ae {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = 968
Q:
	C = 40
R:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[43]))), 0, 1))))
	if a0 == 47 {
		goto n
	}
	if a0 == 92 {
		goto n
	}
	af = -1
	a1 = C + af
	if a1 != af {
		C = a1
		goto R
	}
	ag = af
S:
	ca = *I(p.Add(a, u(e)))
	ah = 0
	ai = Fn64572(m, ca, 64, ah, ah)
	a = m.M
	if ai == ah {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 39 - ag
	*I(p.Add(a, u(ai))) = ag + 511425
T:
	cb = *I(p.Add(a, u(e)))
	aj = 0
	ak = Fn64572(m, cb, 256, aj, aj)
	a = m.M
	if ak == aj {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = 6
	*I(p.Add(a, u(ak))) = 215244
U:
	cc = *I(p.Add(a, v(u(l0))+8))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 212, 4)))
	*I(p.Add(a, v(u(c))+32)) = ce
	cf = Fn9627(m, e, 10752, c+32)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto V
	}
	ck = Fn9629(m, e)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto i
O:
	aY = 305676
	goto P
V:
	ch = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = Fn9629(m, e)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto a
n:
	ag = C
	goto S
h:
	an = 0
	if n != 0 {
		r = an
		goto f
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[40]))), 0, 1))))
	if cw != 112 {
		r = an
		goto f
	}
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[41]))), 0, 1))))
	if cx != 108 {
		r = an
		goto f
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[42]))), 0, 1))))
	if cy == 95 {
		goto W
	}
	a8 = 0
X:
	r = a8
f:
	if r == 0 {
		goto o
	}
	cz = *I(p.Add(a, u(f)))
	ao = 0
	ap = Fn64572(m, cz, 512, ao, ao)
	a = m.M
	if ap == ao {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = r
	cA = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = cA
o:
	cB = *I(p.Add(a, u(f)))
	aq = 0
	a9 = Fn64572(m, cB, 128, aq, aq)
	a = m.M
	if a9 == aq {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 978
Y:
	F = 40
Z:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[43]))), 0, 1))))
	if ba == 47 {
		goto p
	}
	if ba == 92 {
		goto p
	}
	ar = -1
	bb = F + ar
	if bb != ar {
		F = bb
		goto Z
	}
	as = ar
aa:
	cC = *I(p.Add(a, u(f)))
	at = 0
	au = Fn64572(m, cC, 64, at, at)
	a = m.M
	if au == at {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 39 - as
	*I(p.Add(a, u(au))) = as + 511425
ab:
	cD = *I(p.Add(a, u(f)))
	av = 0
	aw = Fn64572(m, cD, 256, av, av)
	a = m.M
	if aw == av {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = 6
	*I(p.Add(a, u(aw))) = 215244
ac:
	cE = *I(p.Add(a, v(u(l0))+472))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 4, 4)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 8)))
	bc = c + 96
	cG = m.G0
	ax = cG - 16
	m.G0 = ax
	if -1 < aF {
		x = aF
		G = bc
		goto ad
	}
	cH = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))) = b(cH)
	x = 0 - aF
	G = c + 97
ad:
	bd = Fn65655(m, ax+15, x)
	a = m.M
	ay = G + bd
	if bd&1 != 0 {
		goto ae
	}
	az = ay
	bn = x
af:
	if u(az) <= u(G) {
		goto ag
	}
	bf = az
	aG = bn
ah:
	aA = bf + -2
	bo = 100
	bp = base.I64_div_u_s(aG, bo)
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aG-bp*bo)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))) = h(cJ)
	if u(G) < u(aA) {
		bf = aA
		aG = bp
		goto ah
	}
ag:
	cK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(cK)
	m.G0 = ax + 16
	bg = c + 64
	cL = m.G0
	aB = cL - 16
	m.G0 = aB
	if -1 < L {
		y = L
		K = bg
		goto ai
	}
	cM = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))) = b(cM)
	y = 0 - L
	K = c + 65
ai:
	bh = Fn65655(m, aB+15, y)
	a = m.M
	aC = K + bh
	if bh&1 != 0 {
		goto aj
	}
	aD = aC
	bs = y
ak:
	if u(aD) <= u(K) {
		goto al
	}
	bj = aD
	aH = bs
am:
	aE = bj + -2
	bt = 100
	bu = base.I64_div_u_s(aH, bt)
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aH-bu*bt)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))) = h(cO)
	if u(K) < u(aE) {
		bj = aE
		aH = bu
		goto am
	}
al:
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(cP)
	m.G0 = aB + 16
	cQ = *I(p.Add(a, v(u(l0))+8))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 212, 4)))
	*I(p.Add(a, v(u(c))+8)) = cS
	*I(p.Add(a, v(u(c))+4)) = c + 64
	*I(p.Add(a, u(c))) = c + 96
	cT = Fn9627(m, f, 10753, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto an
	}
	cY = Fn9629(m, f)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	s = 0
	goto b
W:
	a8 = 305676
	goto X
an:
	cV = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cW = Fn9629(m, f)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
p:
	as = F
	goto aa
ae:
	be = ay + -1
	bl = 10
	bm = base.I64_div_u_s(x, bl)
	cI = base.I32_wrap_i64(x-bm*bl) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))) = b(cI)
	az = be
	bn = bm
	goto af
aj:
	bi = aC + -1
	bq = 10
	br = base.I64_div_u_s(y, bq)
	cN = base.I32_wrap_i64(y-br*bq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))) = b(cN)
	aD = bi
	bs = br
	goto ak
}
func Fn62483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, q, aq, ar, w, as, L, at, au, av, c, N, r, O, ag, aw i
	var ax, x, ay, P, az, aA, aB, d, Q, s, ah, aC, aD, y, aE, R i
	var aF, aG, aH, e, S, t, ai, aI, aJ, z, aK, T, aL, aM, aN, f i
	var U, A, aj, aO, aP, C, aQ, V, aR, aS, aT, g, W, D, ak, aU i
	var aV, E, aW, X, aX, aY, aZ, k, Y, Z, al, a0, a1, F, a2, aa i
	var a3, a4, a5, l, ab, ac, am, n, o i
	var an, ao, ap, ad, ae, G, K j
	af = 0
	q = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
		n = af
		o = af
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4))) = n
	*I(p.Add(a, v(u(l0))+364)) = o
	*I(p.Add(a, v(u(l0))+356)) = n
	*I(p.Add(a, v(u(l0))+16)) = n
	return 0
j:
	n = c
	o = c
	goto a
i:
	a0 = m.G1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+380)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aa = *I(p.Add(a, v(u(F))+4))
	if u(a2-aa) < 88 {
		goto k
	}
	*I(p.Add(a, v(u(F))+4)) = aa + 88
	l = aa
l:
	ab = 0
	if l == ab {
		n = ab
		o = ab
		goto a
	}
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = ac
	K = 0
	*J(p.Add(a, v(u(l))+24)) = K
	*I(p.Add(a, v(u(l))+12)) = ac
	*J(p.Add(a, v(u(l))+4)) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = K
	am = 1
	*B(p.Add(a, v(u(l))+52)) = b(am)
	*I(p.Add(a, v(u(l))+44)) = 967156
	*I(p.Add(a, u(l))) = 11549260
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 8))) = K
	*B(p.Add(a, v(u(l))+76)) = b(am)
	*I(p.Add(a, v(u(l))+68)) = 964884
	*I(p.Add(a, v(u(l))+40)) = 11549156
	*I(p.Add(a, v(u(l))+64)) = 11549208
	*I(p.Add(a, v(u(l))+20)) = l + 64
	*I(p.Add(a, v(u(l))+16)) = l + 40
	n = l
	o = ac
	goto a
h:
	aU = m.G1
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+380)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	X = *I(p.Add(a, v(u(E))+4))
	if u(aW-X) < 88 {
		goto m
	}
	*I(p.Add(a, v(u(E))+4)) = X + 88
	k = X
n:
	Y = 0
	if k == Y {
		n = Y
		o = Y
		goto a
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = Z
	G = 0
	*J(p.Add(a, v(u(k))+24)) = G
	*I(p.Add(a, v(u(k))+12)) = Z
	*J(p.Add(a, v(u(k))+4)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8))) = G
	al = 1
	*B(p.Add(a, v(u(k))+52)) = b(al)
	*I(p.Add(a, v(u(k))+44)) = 967135
	*I(p.Add(a, u(k))) = 11549044
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 8))) = G
	*B(p.Add(a, v(u(k))+76)) = b(al)
	*I(p.Add(a, v(u(k))+68)) = 964864
	*I(p.Add(a, v(u(k))+40)) = 11549156
	*I(p.Add(a, v(u(k))+64)) = 11549208
	*I(p.Add(a, v(u(k))+20)) = k + 64
	*I(p.Add(a, v(u(k))+16)) = k + 40
	n = k
	o = Z
	goto a
g:
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+380)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	V = *I(p.Add(a, v(u(C))+4))
	if u(aQ-V) < 248 {
		goto o
	}
	*I(p.Add(a, v(u(C))+4)) = V + 248
	g = V
p:
	W = 0
	if g == W {
		n = W
		o = W
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = D
	ae = 0
	*J(p.Add(a, v(u(g))+24)) = ae
	*I(p.Add(a, v(u(g))+12)) = D
	*J(p.Add(a, v(u(g))+4)) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = ae
	ak = 1
	*B(p.Add(a, v(u(g))+52)) = b(ak)
	*I(p.Add(a, v(u(g))+44)) = 965518
	*I(p.Add(a, u(g))) = 11548928
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 240, 4))) = D
	*I(p.Add(a, v(u(g))+68)) = 927126
	*I(p.Add(a, v(u(g))+40)) = 11548832
	*H(p.Add(a, v(u(g))+76)) = h(ak)
	*I(p.Add(a, v(u(g))+64)) = 11548400
	*I(p.Add(a, v(u(g))+20)) = g + 64
	*I(p.Add(a, v(u(g))+16)) = g + 40
	n = g
	o = D
	goto a
f:
	aI = m.G1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+380)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	T = *I(p.Add(a, v(u(z))+4))
	if u(aK-T) < 248 {
		goto q
	}
	*I(p.Add(a, v(u(z))+4)) = T + 248
	f = T
r:
	U = 0
	if f == U {
		n = U
		o = U
		goto a
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = A
	ad = 0
	*J(p.Add(a, v(u(f))+24)) = ad
	*I(p.Add(a, v(u(f))+12)) = A
	*J(p.Add(a, v(u(f))+4)) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = ad
	aj = 1
	*B(p.Add(a, v(u(f))+52)) = b(aj)
	*I(p.Add(a, v(u(f))+44)) = 965485
	*I(p.Add(a, u(f))) = 11548712
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 240, 4))) = A
	*I(p.Add(a, v(u(f))+68)) = 927126
	*I(p.Add(a, v(u(f))+40)) = 11548832
	*H(p.Add(a, v(u(f))+76)) = h(aj)
	*I(p.Add(a, v(u(f))+64)) = 11548400
	*I(p.Add(a, v(u(f))+20)) = f + 64
	*I(p.Add(a, v(u(f))+16)) = f + 40
	n = f
	o = A
	goto a
e:
	aC = m.G1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+380)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	R = *I(p.Add(a, v(u(y))+4))
	if u(aE-R) < 880 {
		goto s
	}
	*I(p.Add(a, v(u(y))+4)) = R + 880
	e = R
t:
	S = 0
	if e == S {
		n = S
		o = S
		goto a
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = t
	ap = 0
	*J(p.Add(a, v(u(e))+24)) = ap
	*I(p.Add(a, v(u(e))+12)) = t
	*J(p.Add(a, v(u(e))+4)) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 692, 4))) = t
	*I(p.Add(a, v(u(e))+40)) = 966589
	*I(p.Add(a, u(e))) = 11548604
	ai = 1
	*H(p.Add(a, v(u(e))+48)) = h(ai)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 872, 4))) = t
	*I(p.Add(a, v(u(e))+700)) = 927126
	*I(p.Add(a, v(u(e))+36)) = 11548300
	*H(p.Add(a, v(u(e))+708)) = h(ai)
	*I(p.Add(a, v(u(e))+696)) = 11548400
	*I(p.Add(a, v(u(e))+20)) = e + 696
	*I(p.Add(a, v(u(e))+16)) = e + 36
	n = e
	o = t
	goto a
d:
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+380)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	P = *I(p.Add(a, v(u(x))+4))
	if u(ay-P) < 880 {
		goto u
	}
	*I(p.Add(a, v(u(x))+4)) = P + 880
	d = P
v:
	Q = 0
	if d == Q {
		n = Q
		o = Q
		goto a
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = s
	ao = 0
	*J(p.Add(a, v(u(d))+24)) = ao
	*I(p.Add(a, v(u(d))+12)) = s
	*J(p.Add(a, v(u(d))+4)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 692, 4))) = s
	*I(p.Add(a, v(u(d))+40)) = 966563
	*I(p.Add(a, u(d))) = 11548492
	ah = 1
	*H(p.Add(a, v(u(d))+48)) = h(ah)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 872, 4))) = s
	*I(p.Add(a, v(u(d))+700)) = 927126
	*I(p.Add(a, v(u(d))+36)) = 11548300
	*H(p.Add(a, v(u(d))+708)) = h(ah)
	*I(p.Add(a, v(u(d))+696)) = 11548400
	*I(p.Add(a, v(u(d))+20)) = d + 696
	*I(p.Add(a, v(u(d))+16)) = d + 36
	n = d
	o = s
	goto a
c:
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+380)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	L = *I(p.Add(a, v(u(w))+4))
	if u(as-L) < 1800 {
		goto w
	}
	*I(p.Add(a, v(u(w))+4)) = L + 1800
	c = L
x:
	N = 0
	if c == N {
		n = N
		o = N
		goto a
	}
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = an
	r = 0
	*I(p.Add(a, v(u(c))+12)) = r
	*J(p.Add(a, v(u(c))+4)) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4))) = r
	*I(p.Add(a, v(u(c))+40)) = 966563
	*I(p.Add(a, u(c))) = 11548172
	O = 1
	*H(p.Add(a, v(u(c))+48)) = h(O)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4))) = r
	*I(p.Add(a, v(u(c))+700)) = 966589
	ag = 11548300
	*I(p.Add(a, v(u(c))+36)) = ag
	*H(p.Add(a, v(u(c))+708)) = h(O)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1532, 4))) = r
	*B(p.Add(a, v(u(c))+1368)) = b(O)
	*I(p.Add(a, v(u(c))+1360)) = 927126
	*I(p.Add(a, v(u(c))+696)) = ag
	*I(p.Add(a, v(u(c))+24)) = c + 1356
	*I(p.Add(a, v(u(c))+20)) = c + 696
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1356)) = 11548400
	*B(p.Add(a, v(u(c))+1369)) = b(r)
	base.MemoryFill(m, c+1536, i(0), i(264))
	goto j
w:
	at = Fn52150(m, w, 1800)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		c = at
		goto x
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
u:
	az = Fn52150(m, x, 880)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		d = az
		goto v
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aF = Fn52150(m, y, 880)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		e = aF
		goto t
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aL = Fn52150(m, z, 248)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		f = aL
		goto r
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aR = Fn52150(m, C, 248)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		g = aR
		goto p
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = Fn52150(m, E, 88)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		k = aX
		goto n
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a3 = Fn52150(m, F, 88)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		l = a3
		goto l
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63458(m *base.Module, l0 int32) int32 {
	a := m.M
	var aM, c, d, aN, W, X, aO, aP, aQ, aR, s, C, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, Y, a2, a3, a4, a5, a6, a7, Z, a8, a9 i
	var ba, bb, D, aa, ab, bc, bd, be, bf, bg, e, bh, l, bi, q, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, f, E, w, ac, bC, ad, bD, ae, bE, F, r, G, bF, H i
	var bG, af, ag, ah, K, bH, ai, aj, bI, bJ, bK, bL, bM, bN, bO, bP i
	var bQ, bR, bS, n, x, ak, bT, L, al, bU, am, bV, bW, an, ao, N i
	var h, o, ap, aq, bX, O, ar, as, bY, at, au, av, aw, bZ, ax, ay i
	var az, aA, g, b0, b1, b2, b3, b4, b5, b6, b7, b8, aB, b9, ca, aC i
	var y, P, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, aD, cu, cv, cw, cx, cy, cz, aE, cA, cB, cC i
	var cD, cE, cF, aF, z, t, aG, aH, Q, aI, cG, R, aJ, cH, aK, cI i
	var cJ, cK, cL, cM, aL, cN, cO, cP, cQ, cR i
	var A, cS, cT, cU, cV, cW, T, cX, cY, U, cZ, c0, c1, V, c2, c3 j
	var c4, c5, c6 j
	_, _, _, _, _, _, _, _ = bd, bv, bA, cr, cw, cC, cK, cP
	aM = m.G0
	c = aM - 832
	m.G0 = c
	d = Fn9012(m, 44)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = A
	*I(p.Add(a, v(u(d))+4)) = 15048500
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = A
	*I(p.Add(a, u(d))) = 11562696
	W = d + 36
	*I(p.Add(a, v(u(d))+8)) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = A
	base.MemoryFill(m, c+576, i(0), i(256))
	base.MemoryFill(m, c+320, i(0), i(256))
	base.MemoryFill(m, c+64, i(0), i(256))
	X = d + 20
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, 13504, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if aQ != 0 {
		goto k
	}
	C = s
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = C
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, 208696, c+56)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+56)) = 0
m:
	*I(p.Add(a, v(u(c))+52)) = C
	aV = *I(p.Add(a, u(s)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, 454019, c+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	if aW == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+48)) = 0
n:
	*I(p.Add(a, v(u(c))+44)) = 0
	aY = *I(p.Add(a, v(u(c))+56))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, c+44)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto o
	}
	Y = 1
p:
	a2 = *I(p.Add(a, v(u(c))+44))
	a3 = *I(p.Add(a, v(u(c))+56))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, a2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if (Y^-1|base.B2i32(a5 == 0))&1 != 0 {
		goto f
	}
	base.MemoryFill(m, c+576, i(0), i(256))
	base.MemoryFill(m, c+320, i(0), i(256))
	a7 = *I(p.Add(a, v(u(c))+44))
	Z = 256
	a8 = *I(p.Add(a, v(u(c))+56))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i, i, i) i)(m, a7, c+576, Z, c+320, Z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto f
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 1))) = b(D)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 1))) = b(D)
	aa = *I(p.Add(a, v(u(c))+48))
	if aa == D {
		goto q
	}
	ab = 64
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i, i) i)(m, c+576, c+320, c+ab, ab)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	*B(p.Add(a, v(u(c))+128)) = b(bf)
r:
	e = Fn9646(m, c+8, c+576)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = Fn9646(m, c+20, c+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto g
	}
	q = Fn9646(m, c+32, c+64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto s
	}
	f = *I(p.Add(a, v(u(d))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if u(E) <= u(f) {
		goto t
	}
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = cU
	w = 8
	ac = e + w
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4))) = bC
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = cV
	ad = l + w
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = bD
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = cW
	ae = q + w
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = bE
	T = 0
	*J(p.Add(a, u(e))) = T
	F = 0
	*I(p.Add(a, u(ac))) = F
	*I(p.Add(a, u(ad))) = F
	*J(p.Add(a, u(l))) = T
	*I(p.Add(a, u(ae))) = F
	*J(p.Add(a, u(q))) = T
	P = f + 36
h:
	*I(p.Add(a, v(u(d))+24)) = P
	cb = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < cb {
		goto u
	}
	cc = *I(p.Add(a, u(q)))
	cd = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
u:
	ce = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < ce {
		goto v
	}
	cf = *I(p.Add(a, u(l)))
	cg = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
v:
	ch = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ch {
		goto w
	}
	ci = *I(p.Add(a, u(e)))
	cj = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
w:
	ck = *I(p.Add(a, v(u(c))+44))
	cl = *I(p.Add(a, v(u(c))+56))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 12, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, ck)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Y = base.B2i32(cn == 0)
	goto p
b:
	return 0
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = *I(p.Add(a, v(u(c))+48))
	if aK == 0 {
		goto x
	}
	cI = *I(p.Add(a, v(u(c))+52))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 8, 4)))
	cK = m.T0[cJ].(func(*base.Module, i) i)(m, aK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto y
	}
x:
	aL = *I(p.Add(a, v(u(c))+56))
	if aL == 0 {
		goto z
	}
	cN = *I(p.Add(a, v(u(c))+60))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 8, 4)))
	cP = m.T0[cO].(func(*base.Module, i) i)(m, aL)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto A
	}
z:
	m.G0 = c + 832
	return d
c:
	cF = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = X
	aF = c + 48
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if t == 0 {
		goto B
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if t == aG {
		R = t
		aJ = z
		goto C
	}
	aH = aG
D:
	Q = aH + -36
	Fn63461(m, Q)
	a = m.M
	if Q != t {
		aH = Q
		goto D
	}
	aI = *I(p.Add(a, u(aF)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	R = cG
	aJ = aI
C:
	*I(p.Add(a, v(u(z))+4)) = t
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 4)))
	Fn9018(m, R, cH-R)
	a = m.M
B:
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto b
k:
	C = 0
	goto l
d:
	cz = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if aE == 0 {
		goto E
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, aE)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto F
	}
E:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto c
a:
	ct = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if aD == 0 {
		goto G
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 8, 4)))
	cw = m.T0[cv].(func(*base.Module, i) i)(m, aD)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto H
	}
G:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto d
o:
	cp = *I(p.Add(a, k[44]))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, s)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto j
f:
	bs = *I(p.Add(a, v(u(c))+44))
	bt = *I(p.Add(a, v(u(c))+56))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 0
	*I(p.Add(a, v(u(c))+44)) = bx
	by = *I(p.Add(a, k[44]))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, s)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto j
q:
	bg = 0
	*B(p.Add(a, v(u(c))+64)) = b(bg)
	goto r
g:
	bo = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bp {
		goto I
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	br = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bq, br&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
s:
	bk = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bl {
		goto J
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bn = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto g
t:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	G = f - r
	bF = base.I32_div_s(G, i(36))
	H = bF + 1
	if u(H) < 119304648 {
		goto K
	}
	Fn63459(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto e
	}
	goto i
L:
	n = aj + G
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = cY
	U = 0
	*J(p.Add(a, u(e))) = U
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8))) = cZ
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = c0
	*J(p.Add(a, u(q))) = U
	x = 8
	ak = e + x
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+x)), 0, 4))) = bT
	L = 0
	*I(p.Add(a, u(ak))) = L
	al = l + x
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 4))) = bU
	am = q + x
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4))) = bV
	*I(p.Add(a, u(am))) = L
	bW = base.I32_div_s(G, i(-36))
	an = 36
	ao = n + bW*an
	N = n + an
	if r == f {
		aC = E
		y = r
		goto M
	}
	h = r
	o = ao
N:
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = c1
	ap = 8
	aq = h + ap
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+ap)), 0, 4))) = bX
	V = 0
	*J(p.Add(a, u(h))) = V
	O = 0
	*I(p.Add(a, u(aq))) = O
	ar = 20
	as = h + ar
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+ar)), 0, 4))) = bY
	at = 12
	au = h + at
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+at)), 0, 8))) = c2
	*J(p.Add(a, u(au))) = V
	*I(p.Add(a, u(as))) = O
	av = 32
	aw = h + av
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+av)), 0, 4))) = bZ
	ax = 24
	ay = h + ax
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+ax)), 0, 8))) = c3
	*J(p.Add(a, u(ay))) = V
	*I(p.Add(a, u(aw))) = O
	az = 36
	aA = h + az
	if aA != f {
		h = aA
		o = o + az
		goto N
	}
	g = r
O:
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < b0 {
		goto P
	}
	b1 = *I(p.Add(a, v(u(g))+24))
	b2 = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
P:
	b3 = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < b3 {
		goto Q
	}
	b4 = *I(p.Add(a, v(u(g))+12))
	b5 = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, b4, b5&2147483647)
	a = m.M
Q:
	b6 = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < b6 {
		goto R
	}
	b7 = *I(p.Add(a, u(g)))
	b8 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
R:
	aB = g + 36
	if aB != f {
		g = aB
		goto O
	}
	b9 = *I(p.Add(a, v(u(d))+28))
	ca = *I(p.Add(a, v(u(d))+20))
	aC = b9
	y = ca
M:
	*I(p.Add(a, v(u(d))+28)) = aj + ai
	*I(p.Add(a, v(u(d))+24)) = N
	*I(p.Add(a, v(u(d))+20)) = ao
	if y == 0 {
		P = N
		goto h
	}
	Fn9018(m, y, aC-y)
	a = m.M
	P = N
	goto h
e:
	bJ = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < bK {
		goto S
	}
	bL = *I(p.Add(a, v(u(e))+24))
	bM = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
S:
	bN = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < bN {
		goto T
	}
	bO = *I(p.Add(a, v(u(e))+12))
	bP = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
T:
	bQ = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bQ {
		goto U
	}
	bR = *I(p.Add(a, u(e)))
	bS = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
K:
	af = base.I32_div_s(E-r, i(36))
	ag = af << 1
	if u(H) < u(ag) {
		goto V
	}
	ah = H
W:
	if u(af) < 59652323 {
		goto X
	}
	K = 119304647
Y:
	if u(K) < 119304648 {
		goto Z
	}
	Fn9770(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto e
	}
	goto i
Z:
	ai = K * 36
	aj = Fn9012(m, ai)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto e
	}
	goto L
V:
	ah = ag
	goto W
X:
	K = ah
	goto Y
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, g, d, c, cH, aR, ao, aS, cI, h, cJ, cK, aT, cL, aU, ap i
	var aV, cM, aW, aX, aY, aq, V, W, cN, X, A, Y, aZ, a0, a1, cO i
	var cP, a2, ar, a3, a4, a5, as, a6, a7, cQ, cR, at, au, k, a8, a9 i
	var ba, bb, bc, bd, av, cS, cT, Z, be, cU, bf, aa, aw, ax, cV, cW i
	var C, bg, bh, cX, cY, bi, ay, bj, bk, bl, az, bm, bn, bo, cZ, c0 i
	var D, bp, bq, ab, br, c1, bs, ac, E, aA, c2, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, F, ad, bC, bD, bE, ae, G, K, L, bF, bG, aB i
	var bH, bI, bJ, bK, bL, aC, l, aD, aE, c3, c4, bM, bN, af, bO, aF i
	var bP, bQ, bR, n, N, c5, c6, bS, o, aG, c7, c8, bT, q, ag, bU i
	var r, aH, aI, bV, c9, aJ, da, bW, bX, bY, bZ, b0, b1, b2, b3, O i
	var aK, b4, b5, b6, ah, aL, ai, e, db, b7, aM, aj, b8, aN, dc, P i
	var b9, ak, ca, cb, cc, s, cd, ce, cf, cg, ch, Q, t, dd, de, ci i
	var aO, w, df, dg, cj, f, al, ck, cl, cm, cn, co, x, cp, cq, cr i
	var cs, ct, R, y, dh, di, cu, aP, z, dj, dk, cv, aQ, cw, am, an i
	var cx, S, cy i
	var cz, cA, cB, T, cC, cD, cE, U, cF j
	cG = m.G0
	g = cG - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aR = i(1) << (uint(cH) % 32)
	ao = *I(p.Add(a, v(u(l0))+16))
	if u(aR) < u(c-ao) {
		goto o
	}
	aS = ao
p:
	cI = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aT = cK * -1640531535
	cL = *I(p.Add(a, v(u(h))+36))
	aU = i(u(aT) >> (uint(24-cL) % 32))
	ap = 4
	aV = i(u(aU)>>(uint(ap)%32)) & 268435440
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if u(aX) < u(ap) {
		goto q
	}
	aY = ap
r:
	cz = *J(p.Add(a, v(u(l0))+80))
	aq = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	W = *I(p.Add(a, v(u(l0))+92))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cN != 0 {
		goto s
	}
	X = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	aa = A
	aw = V
	ax = W
c:
	if u(c) <= u(aa) {
		goto u
	}
	cV = *I(p.Add(a, v(u(l0))+4))
	cW = *I(p.Add(a, v(u(l0))+36))
	C = aa
v:
	bg = X + C&7<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cV+8+C)), 0, 4)))
	cY = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bg))) = i(u(cX*-1640531535^cY) >> (uint(24-cW) % 32))
	bi = i(u(bh)>>4) & 268435440
	ay = aw + bi
	bj = 15
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bk&bj == 1 {
		goto w
	}
	bl = 0
x:
	az = bl + (bk+-1)&15
	*B(p.Add(a, u(ay))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(ay+az)), 0, 1))) = b(bh)
	bm = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+bi<<(uint(bm)%32)+az<<(uint(bm)%32))), 0, 4))) = C
	bn = C + 1
	if u(bn) < u(c) {
		C = bn
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bo = X + c&7<<2
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(bo))) = i(u(c0*-1640531535^base.I32_wrap_i64(cz)) >> (uint(24-aq) % 32))
	D = cZ
y:
	if cI != 0 {
		goto z
	}
	bp = aS
A:
	bq = cJ + aV
	ab = d + aW
	br = i(1) << (uint(aY) % 32)
	c1 = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = c1 + D
	bs = i(u(D)>>4) & 268435440
	ac = V + bs
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aA = 20
	cA = 0
B:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aA+-8)), 0, 4)))
	bt = c2 ^ D&255*16843009
	bu = -2139062144
	cB = cA<<4 | base.I64_extend_i32_u(i(u((bt|bu+-16843009|bt)&bu*2113665)>>28))
	bv = aA + -4
	if 7 < u(bv) {
		aA = bv
		cA = cB
		goto B
	}
	bw = W + bs<<2
	bx = base.I32_wrap_i64(cB)
	by = 65535
	if bx&by != by {
		goto C
	}
	K = 0
	L = br
b:
	bF = 15
	if E&bF == 1 {
		goto D
	}
	bG = 0
E:
	aB = bG + (E+-1)&15
	*B(p.Add(a, u(ac))) = b(aB)
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aB)), 0, 1))) = b(D)
	bH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bH + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bw+aB<<2)), 0, 4))) = bH
	if K != 0 {
		goto F
	}
	r = 3
d:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	aI = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+4))
	c9 = *I(p.Add(a, v(u(h))+12))
	aJ = 20
	cD = 0
G:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bq+aJ+-8)), 0, 4)))
	bW = da ^ aU&255*16843009
	bX = -2139062144
	cE = cD<<4 | base.I64_extend_i32_u(i(u((bW|bX+-16843009|bW)&bX*2113665)>>28))
	bY = aJ + -4
	if 7 < u(bY) {
		aJ = bY
		cD = cE
		goto G
	}
	bZ = base.I32_wrap_i64(cE)
	b0 = 65535
	if bZ&b0 == b0 {
		S = r
		goto a
	}
	if L == 0 {
		S = r
		goto a
	}
	b1 = bZ ^ -1
	b2 = 15
	b3 = 0
	O = b3
	U = base.I64_extend_i32_u(i(j(i(u(b1&65535)>>(uint(aH&b2)%32)))|j(b1<<(uint((b3-aH)&b2)%32)))) & 65535
	aK = L
H:
	if U == 0 {
		goto I
	}
	b4 = base.I32_ctz(base.I32_wrap_i64(U))
J:
	b5 = (b4 + aH) & 15
	if b5 == 0 {
		ah = O
		aL = aK
		goto K
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(cM+aV<<2+b5<<2)), 0, 4)))
	if u(b6) < u(c9) {
		ai = O
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+O<<2)), 0, 4))) = b6
	ah = O + 1
	aL = aK + -1
K:
	cF = (U + -1) & U
	if cF == 0 {
		ai = ah
		goto e
	}
	if aL != 0 {
		O = ah
		U = cF
		aK = aL
		goto H
	}
	ai = ah
e:
	if ai == 0 {
		S = r
		goto a
	}
	e = l1 + 4
	db = *I(p.Add(a, u(l1)))
	b7 = ai
	aM = g
	aj = r
L:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = bV + b8
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if dc != db {
		an = aj
		goto f
	}
	P = aN + 4
	b9 = e + (aI - P)
	if u(b9) < u(l2) {
		goto M
	}
	ak = l2
N:
	ca = ak + -3
	if u(ca) <= u(e) {
		Q = P
		t = e
		goto g
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if cb != cc {
		goto O
	}
	cy = 8
	s = 0
P:
	cd = l1 + cy + s
	if u(ca) <= u(cd) {
		goto Q
	}
	ce = s + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aN+cy+s)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if cf == cg {
		s = ce
		goto P
	}
	f = i(u(base.I32_ctz(cg^cf))>>3) + ce
h:
	if P+f != aI {
		cw = f
		goto R
	}
	al = e + f
	ck = l2 + -3
	if u(al) < u(ck) {
		goto S
	}
	R = ab
	y = al
T:
	if u(l2+-1) <= u(y) {
		aP = R
		z = y
		goto i
	}
	dh = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	di = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dh != di {
		aP = R
		z = y
		goto i
	}
	cu = 2
	aP = R + cu
	z = y + cu
i:
	if u(l2) <= u(z) {
		cv = z
		goto U
	}
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cv = z + base.B2i32(dj == dk)
U:
	aQ = cv - al
j:
	cw = aQ + f
R:
	am = cw + 4
	if u(am) <= u(aj) {
		an = aj
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aI + 3 - (aW + bV + b8)
	if l1+am == l2 {
		S = am
		goto a
	}
	an = am
f:
	cx = b7 + -1
	if cx != 0 {
		b7 = cx
		aM = aM + 4
		aj = an
		goto L
	}
	S = an
a:
	m.G0 = g + 256
	return S
o:
	aS = c - aR
	goto p
q:
	aY = aX
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = i(u(aT^base.I32_wrap_i64(cz)) >> (uint(24-aq) % 32))
	goto y
t:
	if 4294967199 < u(A) {
		at = V
		au = W
		goto V
	}
	Y = 0
W:
	aZ = A + Y
	a0 = X + aZ&7<<2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Y)), 0, 4)))
	cP = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(a0))) = i(u(cO*-1640531535^cP) >> (uint(24-aq) % 32))
	a2 = i(u(a1)>>4) & 268435440
	ar = V + a2
	a3 = 15
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a4&a3 == 1 {
		goto X
	}
	a5 = 0
Y:
	as = a5 + (a4+-1)&15
	*B(p.Add(a, u(ar))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 1))) = b(a1)
	a6 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+a2<<(uint(a6)%32)+as<<(uint(a6)%32))), 0, 4))) = aZ
	a7 = Y + 1
	if a7 != 96 {
		Y = a7
		goto W
	}
	cQ = *I(p.Add(a, v(u(l0))+40))
	cR = *I(p.Add(a, v(u(l0))+92))
	at = cQ
	au = cR
V:
	k = c + -32
	a8 = 1
	a9 = l1 + a8
	ba = d + k
	bb = a9 - ba + a8
	bc = 8
	if u(bb) < u(bc) {
		goto Z
	}
	bd = bc
aa:
	if u(a9) < u(ba) {
		goto ab
	}
	av = bd
ac:
	if u(k+av) <= u(k) {
		aa = k
		aw = at
		ax = au
		goto c
	}
	cS = *I(p.Add(a, v(u(l0))+36))
	cT = *I(p.Add(a, v(u(l0))+80))
	Z = k
	be = av
ad:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X+Z&7<<2)), 0, 4))) = i(u(cU*-1640531535^cT) >> (uint(24-cS) % 32))
	bf = be + -1
	if bf != 0 {
		Z = Z + 1
		be = bf
		goto ad
	}
	aa = k
	aw = at
	ax = au
	goto c
X:
	a5 = a3
	goto Y
Z:
	bd = bb
	goto aa
ab:
	av = 0
	goto ac
w:
	bl = bj
	goto x
z:
	bp = ao
	goto A
C:
	bz = bx ^ -1
	bA = 15
	bB = 0
	T = base.I64_extend_i32_u(i(j(i(u(bz&65535)>>(uint(E&bA)%32)))|j(bz<<(uint((bB-E)&bA)%32)))) & 65535
	F = bB
	ad = br
ae:
	if T == 0 {
		goto af
	}
	bC = base.I32_ctz(base.I32_wrap_i64(T))
ag:
	bD = (bC + E) & 15
	if bD == 0 {
		ae = F
		G = ad
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bw+bD<<2)), 0, 4)))
	if u(bE) < u(bp) {
		K = F
		L = ad
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+F<<2)), 0, 4))) = bE
	ae = F + 1
	G = ad + -1
ah:
	cC = (T + -1) & T
	if cC == 0 {
		K = ae
		L = G
		goto b
	}
	if G != 0 {
		T = cC
		F = ae
		ad = G
		goto ae
	}
	K = ae
	L = G
	goto b
af:
	bC = 0
	goto ag
D:
	bG = bF
	goto E
F:
	bI = -3
	bJ = 4
	bK = 3
	bL = l2 + bI
	aC = 0
	l = bK
ai:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g+aC<<2)), 0, 4)))
	aE = d + aD
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(aE+l+-3)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bI+l)), 0, 4)))
	if c3 != c4 {
		ag = l
		goto k
	}
	if u(l1) < u(bL) {
		goto aj
	}
	n = l1
	N = aE
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aG = N
		goto l
	}
	c5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	c6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if c5 != c6 {
		o = n
		aG = N
		goto l
	}
	bS = 2
	o = n + bS
	aG = N + bS
l:
	if u(l2) <= u(o) {
		bT = o
		goto al
	}
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bT = o + base.B2i32(c7 == c8)
al:
	q = bT - l1
m:
	if u(q) <= u(l) {
		ag = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bK - aD
	if l1+q == l2 {
		r = q
		goto d
	}
	ag = q
k:
	bU = aC + 1
	if bU != K {
		aC = bU
		l = ag
		goto ai
	}
	r = ag
	goto d
aj:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bN = *I(p.Add(a, u(l1)))
	if bM != bN {
		goto am
	}
	af = 0
an:
	bO = d + bJ + aD + af
	aF = l1 + bJ + af
	if u(bL) <= u(aF) {
		n = aF
		N = bO
		goto ak
	}
	bP = af + 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bQ == bR {
		af = bP
		goto an
	}
	q = i(u(base.I32_ctz(bR^bQ))>>3) + bP
	goto m
am:
	q = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto m
I:
	b4 = 0
	goto J
O:
	f = i(u(base.I32_ctz(cc^cb)) >> 3)
	goto h
g:
	if u(ak+-1) <= u(t) {
		aO = Q
		w = t
		goto n
	}
	dd = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	de = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dd != de {
		aO = Q
		w = t
		goto n
	}
	ci = 2
	aO = Q + ci
	w = t + ci
n:
	if u(ak) <= u(w) {
		cj = w
		goto ao
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cj = w + base.B2i32(df == dg)
ao:
	f = cj - e
	goto h
M:
	ak = b9
	goto N
Q:
	ch = 4
	Q = P + s + ch
	t = e + s + ch
	goto g
ap:
	aQ = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto j
S:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if cl != cm {
		goto ap
	}
	cn = 4
	co = e + f
	x = 0
aq:
	cp = co + cn + x
	if u(ck) <= u(cp) {
		goto ar
	}
	cq = x + 4
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ab+cn+x)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	if cr == cs {
		x = cq
		goto aq
	}
	aQ = i(u(base.I32_ctz(cs^cr))>>3) + cq
	goto j
ar:
	ct = 4
	R = ab + x + ct
	y = co + x + ct
	goto T
}
func Fn65868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, g, d, c, cF, aS, ap, aT, cG, h, cH, cI, aU, aV, aW, cJ i
	var aX, aY, aZ, a0, aq, V, W, cK, X, A, Y, a1, a2, a3, a4, a5 i
	var ar, a6, a7, a8, as, a9, ba, cL, cM, at, au, k, bb, bc, bd, be i
	var bf, bg, av, cN, Z, bh, bi, aa, aw, ax, cO, cP, C, bj, bk, bl i
	var bm, ay, bn, bo, bp, az, bq, br, bs, cQ, D, bt, bu, ab, bv, cR i
	var bw, ac, ad, aA, cS, bx, by, bz, bA, E, ae, bB, bC, bD, bE, af i
	var F, G, K, bF, bG, aB, bH, bI, bJ, bK, bL, aC, l, aD, aE, cT i
	var cU, bM, bN, ag, bO, aF, bP, bQ, bR, n, L, cV, cW, bS, o, aG i
	var cX, cY, bT, q, ah, bU, r, aH, aI, bV, cZ, aJ, c0, bW, bX, bY i
	var N, aK, bZ, b0, b1, b2, ai, aL, aj, e, c1, b3, aM, ak, b4, aN i
	var c2, O, b5, al, b6, b7, b8, s, b9, ca, cb, cc, cd, P, t, c3 i
	var c4, ce, aO, w, c5, c6, cf, f, am, cg, ch, ci, cj, ck, x, cl i
	var cm, cn, co, cp, Q, y, c7, c8, cq, aP, z, c9, da, cr, aQ, cs i
	var an, ao, ct, R, cu i
	var db, cv, cw, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, cx, aR j
	var S, cy, cz, cA, cB, cC, T, cD j
	cE = m.G0
	g = cE - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aS = i(1) << (uint(cF) % 32)
	ap = *I(p.Add(a, v(u(l0))+16))
	if u(aS) < u(c-ap) {
		goto o
	}
	aT = ap
p:
	cG = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	cv = db * -3523014627271114752
	cI = *I(p.Add(a, v(u(h))+36))
	aU = base.I32_wrap_i64(j(v(cv) >> (uint(base.I64_extend_i32_u(56-cI)) % 64)))
	aV = 2
	aW = i(u(aU)>>(uint(aV)%32)) & 1073741760
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aX = *I(p.Add(a, v(u(l0))+12))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aZ = 6
	if u(aY) < u(aZ) {
		goto q
	}
	a0 = aZ
r:
	cw = *J(p.Add(a, v(u(l0))+80))
	aq = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	W = *I(p.Add(a, v(u(l0))+92))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cK != 0 {
		goto s
	}
	X = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	aa = A
	aw = V
	ax = W
c:
	if u(c) <= u(aa) {
		goto u
	}
	cO = *I(p.Add(a, v(u(l0))+4))
	cP = *I(p.Add(a, v(u(l0))+36))
	C = aa
v:
	bj = 2
	bk = X + C&7<<(uint(bj)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	di = *J(p.Add(a, base.MemoryEA(m, v(u(cO+8+C)), 0, 8)))
	dj = *J(p.Add(a, v(u(l0))+80))
	dk = j(v(di*-3523014627271114752^dj) >> (uint(base.I64_extend_i32_u(56-cP)) % 64))
	*U(p.Add(a, u(bk))) = u(dk)
	bm = i(u(bl)>>(uint(bj)%32)) & 1073741760
	ay = aw + bm
	bn = 63
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bo&bn == 1 {
		goto w
	}
	bp = 0
x:
	az = bp + (bo+-1)&63
	*B(p.Add(a, u(ay))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(ay+az)), 0, 1))) = b(bl)
	bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+bm<<(uint(bq)%32)+az<<(uint(bq)%32))), 0, 4))) = C
	br = C + 1
	if u(br) < u(c) {
		C = br
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bs = X + c&7<<2
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	dm = j(v(dl*-3523014627271114752^cw) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(bs))) = u(dm)
	D = cQ
y:
	if cG != 0 {
		goto z
	}
	bt = aT
A:
	bu = cH + aW
	ab = d + aX
	bv = i(1) << (uint(a0) % 32)
	cR = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cR + D
	bw = i(u(D)>>2) & 1073741760
	ac = V + bw
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aA = 68
	cx = 0
B:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aA+-8)), 0, 4)))
	bx = cS ^ D&255*16843009
	by = -2139062144
	aR = cx<<4 | base.I64_extend_i32_u(i(u((bx|by+-16843009|bx)&by*2113665)>>28))
	bz = aA + -4
	if 7 < u(bz) {
		aA = bz
		cx = aR
		goto B
	}
	bA = W + bw<<2
	if aR != -1 {
		goto C
	}
	G = 0
	K = bv
b:
	bF = 63
	if ad&bF == 1 {
		goto D
	}
	bG = 0
E:
	aB = bG + (ad+-1)&63
	*B(p.Add(a, u(ac))) = b(aB)
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aB)), 0, 1))) = b(D)
	bH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bH + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bA+aB<<2)), 0, 4))) = bH
	if G != 0 {
		goto F
	}
	r = 3
d:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	aI = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+4))
	cZ = *I(p.Add(a, v(u(h))+12))
	aJ = 68
	cz = 0
G:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bu+aJ+-8)), 0, 4)))
	bW = c0 ^ aU&255*16843009
	bX = -2139062144
	cA = cz<<4 | base.I64_extend_i32_u(i(u((bW|bX+-16843009|bW)&bX*2113665)>>28))
	bY = aJ + -4
	if 7 < u(bY) {
		aJ = bY
		cz = cA
		goto G
	}
	cB = cA ^ -1
	cC = cB<<(uint(base.I64_extend_i32_u((0-aH)&63))%64) | j(v(cB)>>(uint(base.I64_extend_i32_u(aH))%64))
	if cC == 0 {
		R = r
		goto a
	}
	if K == 0 {
		R = r
		goto a
	}
	N = 0
	T = cC
	aK = K
H:
	bZ = base.I32_wrap_i64(T)
	if bZ != 0 {
		goto I
	}
	b0 = base.I32_ctz(base.I32_wrap_i64(j(v(T)>>32))) ^ 32
J:
	b1 = (b0 + aH&63) & 63
	if b1 == 0 {
		ai = N
		aL = aK
		goto K
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+aW<<(uint(aV)%32)+b1<<2)), 0, 4)))
	if u(b2) < u(cZ) {
		aj = N
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N<<2)), 0, 4))) = b2
	ai = N + 1
	aL = aK + -1
K:
	cD = (T + -1) & T
	if cD == 0 {
		aj = ai
		goto e
	}
	if aL != 0 {
		N = ai
		T = cD
		aK = aL
		goto H
	}
	aj = ai
e:
	if aj == 0 {
		R = r
		goto a
	}
	e = l1 + 4
	c1 = *I(p.Add(a, u(l1)))
	b3 = aj
	aM = g
	ak = r
L:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = bV + b4
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if c2 != c1 {
		ao = ak
		goto f
	}
	O = aN + 4
	b5 = e + (aI - O)
	if u(b5) < u(l2) {
		goto M
	}
	al = l2
N:
	b6 = al + -3
	if u(b6) <= u(e) {
		P = O
		t = e
		goto g
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b7 != b8 {
		goto O
	}
	cu = 8
	s = 0
P:
	b9 = l1 + cu + s
	if u(b6) <= u(b9) {
		goto Q
	}
	ca = s + 4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aN+cu+s)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	if cb == cc {
		s = ca
		goto P
	}
	f = i(u(base.I32_ctz(cc^cb))>>3) + ca
h:
	if O+f != aI {
		cs = f
		goto R
	}
	am = e + f
	cg = l2 + -3
	if u(am) < u(cg) {
		goto S
	}
	Q = ab
	y = am
T:
	if u(l2+-1) <= u(y) {
		aP = Q
		z = y
		goto i
	}
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	c8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if c7 != c8 {
		aP = Q
		z = y
		goto i
	}
	cq = 2
	aP = Q + cq
	z = y + cq
i:
	if u(l2) <= u(z) {
		cr = z
		goto U
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cr = z + base.B2i32(c9 == da)
U:
	aQ = cr - am
j:
	cs = aQ + f
R:
	an = cs + 4
	if u(an) <= u(ak) {
		ao = ak
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aI + 3 - (aX + bV + b4)
	if l1+an == l2 {
		R = an
		goto a
	}
	ao = an
f:
	ct = b3 + -1
	if ct != 0 {
		b3 = ct
		aM = aM + 4
		ak = ao
		goto L
	}
	R = ao
a:
	m.G0 = g + 256
	return R
o:
	aT = c - aS
	goto p
q:
	a0 = aY
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = base.I32_wrap_i64(j(v(cv^cw) >> (uint(base.I64_extend_i32_u(56-aq)) % 64)))
	goto y
t:
	if 4294967199 < u(A) {
		at = V
		au = W
		goto V
	}
	Y = 0
W:
	a1 = A + Y
	a2 = 2
	a3 = X + a1&7<<(uint(a2)%32)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Y)), 0, 8)))
	dd = *J(p.Add(a, v(u(l0))+80))
	de = j(v(dc*-3523014627271114752^dd) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(a3))) = u(de)
	a5 = i(u(a4)>>(uint(a2)%32)) & 1073741760
	ar = V + a5
	a6 = 63
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a7&a6 == 1 {
		goto X
	}
	a8 = 0
Y:
	as = a8 + (a7+-1)&63
	*B(p.Add(a, u(ar))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 1))) = b(a4)
	a9 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+a5<<(uint(a9)%32)+as<<(uint(a9)%32))), 0, 4))) = a1
	ba = Y + 1
	if ba != 96 {
		Y = ba
		goto W
	}
	cL = *I(p.Add(a, v(u(l0))+40))
	cM = *I(p.Add(a, v(u(l0))+92))
	at = cL
	au = cM
V:
	k = c + -32
	bb = 1
	bc = l1 + bb
	bd = d + k
	be = bc - bd + bb
	bf = 8
	if u(be) < u(bf) {
		goto Z
	}
	bg = bf
aa:
	if u(bc) < u(bd) {
		goto ab
	}
	av = bg
ac:
	if u(k+av) <= u(k) {
		aa = k
		aw = at
		ax = au
		goto c
	}
	cN = *I(p.Add(a, v(u(l0))+36))
	df = *J(p.Add(a, v(u(l0))+80))
	Z = k
	bh = av
ad:
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	dh = j(v(dg*-3523014627271114752^df) >> (uint(base.I64_extend_i32_u(56-cN)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(X+Z&7<<2)), 0, 4))) = u(dh)
	bi = bh + -1
	if bi != 0 {
		Z = Z + 1
		bh = bi
		goto ad
	}
	aa = k
	aw = at
	ax = au
	goto c
X:
	a8 = a6
	goto Y
Z:
	bg = be
	goto aa
ab:
	av = 0
	goto ac
w:
	bp = bn
	goto x
z:
	bt = ap
	goto A
C:
	S = base.I64_rotr(aR^-1, base.I64_extend_i32_u(ad))
	E = 0
	ae = bv
ae:
	bB = base.I32_wrap_i64(S)
	if bB != 0 {
		goto af
	}
	bC = base.I32_ctz(base.I32_wrap_i64(j(v(S)>>32))) ^ 32
ag:
	bD = (bC + ad) & 63
	if bD == 0 {
		af = E
		F = ae
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bA+bD<<2)), 0, 4)))
	if u(bE) < u(bt) {
		G = E
		K = ae
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+E<<2)), 0, 4))) = bE
	af = E + 1
	F = ae + -1
ah:
	cy = (S + -1) & S
	if cy == 0 {
		G = af
		K = F
		goto b
	}
	if F != 0 {
		S = cy
		E = af
		ae = F
		goto ae
	}
	G = af
	K = F
	goto b
af:
	bC = base.I32_ctz(bB)
	goto ag
D:
	bG = bF
	goto E
F:
	bI = -3
	bJ = 4
	bK = 3
	bL = l2 + bI
	aC = 0
	l = bK
ai:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g+aC<<2)), 0, 4)))
	aE = d + aD
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aE+l+-3)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bI+l)), 0, 4)))
	if cT != cU {
		ah = l
		goto k
	}
	if u(l1) < u(bL) {
		goto aj
	}
	n = l1
	L = aE
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aG = L
		goto l
	}
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cV != cW {
		o = n
		aG = L
		goto l
	}
	bS = 2
	o = n + bS
	aG = L + bS
l:
	if u(l2) <= u(o) {
		bT = o
		goto al
	}
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bT = o + base.B2i32(cX == cY)
al:
	q = bT - l1
m:
	if u(q) <= u(l) {
		ah = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bK - aD
	if l1+q == l2 {
		r = q
		goto d
	}
	ah = q
k:
	bU = aC + 1
	if bU != G {
		aC = bU
		l = ah
		goto ai
	}
	r = ah
	goto d
aj:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bN = *I(p.Add(a, u(l1)))
	if bM != bN {
		goto am
	}
	ag = 0
an:
	bO = d + bJ + aD + ag
	aF = l1 + bJ + ag
	if u(bL) <= u(aF) {
		n = aF
		L = bO
		goto ak
	}
	bP = ag + 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bQ == bR {
		ag = bP
		goto an
	}
	q = i(u(base.I32_ctz(bR^bQ))>>3) + bP
	goto m
am:
	q = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto m
I:
	b0 = base.I32_ctz(bZ)
	goto J
O:
	f = i(u(base.I32_ctz(b8^b7)) >> 3)
	goto h
g:
	if u(al+-1) <= u(t) {
		aO = P
		w = t
		goto n
	}
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	c4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if c3 != c4 {
		aO = P
		w = t
		goto n
	}
	ce = 2
	aO = P + ce
	w = t + ce
n:
	if u(al) <= u(w) {
		cf = w
		goto ao
	}
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cf = w + base.B2i32(c5 == c6)
ao:
	f = cf - e
	goto h
M:
	al = b5
	goto N
Q:
	cd = 4
	P = O + s + cd
	t = e + s + cd
	goto g
ap:
	aQ = i(u(base.I32_ctz(ci^ch)) >> 3)
	goto j
S:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if ch != ci {
		goto ap
	}
	cj = 4
	ck = e + f
	x = 0
aq:
	cl = ck + cj + x
	if u(cg) <= u(cl) {
		goto ar
	}
	cm = x + 4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ab+cj+x)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	if cn == co {
		x = cm
		goto aq
	}
	aQ = i(u(base.I32_ctz(co^cn))>>3) + cm
	goto j
ar:
	cp = 4
	Q = ab + x + cp
	y = ck + x + cp
	goto T
}
func Fn65871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, g, d, c, cF, aS, ap, aT, cG, h, cH, cI, aU, aV, aW, cJ i
	var aX, aY, aZ, a0, aq, V, W, cK, X, A, Y, a1, a2, a3, a4, a5 i
	var ar, a6, a7, a8, as, a9, ba, cL, cM, at, au, k, bb, bc, bd, be i
	var bf, bg, av, cN, Z, bh, bi, aa, aw, ax, cO, cP, C, bj, bk, bl i
	var bm, ay, bn, bo, bp, az, bq, br, bs, cQ, D, bt, bu, ab, bv, cR i
	var bw, ac, ad, aA, cS, bx, by, bz, bA, E, ae, bB, bC, bD, bE, af i
	var F, G, K, bF, bG, aB, bH, bI, bJ, bK, bL, aC, l, aD, aE, cT i
	var cU, bM, bN, ag, bO, aF, bP, bQ, bR, n, L, cV, cW, bS, o, aG i
	var cX, cY, bT, q, ah, bU, r, aH, aI, bV, cZ, aJ, c0, bW, bX, bY i
	var N, aK, bZ, b0, b1, b2, ai, aL, aj, e, c1, b3, aM, ak, b4, aN i
	var c2, O, b5, al, b6, b7, b8, s, b9, ca, cb, cc, cd, P, t, c3 i
	var c4, ce, aO, w, c5, c6, cf, f, am, cg, ch, ci, cj, ck, x, cl i
	var cm, cn, co, cp, Q, y, c7, c8, cq, aP, z, c9, da, cr, aQ, cs i
	var an, ao, ct, R, cu i
	var db, cv, cw, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, cx, aR j
	var S, cy, cz, cA, cB, cC, T, cD j
	cE = m.G0
	g = cE - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aS = i(1) << (uint(cF) % 32)
	ap = *I(p.Add(a, v(u(l0))+16))
	if u(aS) < u(c-ap) {
		goto o
	}
	aT = ap
p:
	cG = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	cv = db * -3523014627193847808
	cI = *I(p.Add(a, v(u(h))+36))
	aU = base.I32_wrap_i64(j(v(cv) >> (uint(base.I64_extend_i32_u(56-cI)) % 64)))
	aV = 2
	aW = i(u(aU)>>(uint(aV)%32)) & 1073741760
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aX = *I(p.Add(a, v(u(l0))+12))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aZ = 6
	if u(aY) < u(aZ) {
		goto q
	}
	a0 = aZ
r:
	cw = *J(p.Add(a, v(u(l0))+80))
	aq = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	W = *I(p.Add(a, v(u(l0))+92))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cK != 0 {
		goto s
	}
	X = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	aa = A
	aw = V
	ax = W
c:
	if u(c) <= u(aa) {
		goto u
	}
	cO = *I(p.Add(a, v(u(l0))+4))
	cP = *I(p.Add(a, v(u(l0))+36))
	C = aa
v:
	bj = 2
	bk = X + C&7<<(uint(bj)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	di = *J(p.Add(a, base.MemoryEA(m, v(u(cO+8+C)), 0, 8)))
	dj = *J(p.Add(a, v(u(l0))+80))
	dk = j(v(di*-3523014627193847808^dj) >> (uint(base.I64_extend_i32_u(56-cP)) % 64))
	*U(p.Add(a, u(bk))) = u(dk)
	bm = i(u(bl)>>(uint(bj)%32)) & 1073741760
	ay = aw + bm
	bn = 63
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bo&bn == 1 {
		goto w
	}
	bp = 0
x:
	az = bp + (bo+-1)&63
	*B(p.Add(a, u(ay))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(ay+az)), 0, 1))) = b(bl)
	bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+bm<<(uint(bq)%32)+az<<(uint(bq)%32))), 0, 4))) = C
	br = C + 1
	if u(br) < u(c) {
		C = br
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bs = X + c&7<<2
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	dm = j(v(dl*-3523014627193847808^cw) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(bs))) = u(dm)
	D = cQ
y:
	if cG != 0 {
		goto z
	}
	bt = aT
A:
	bu = cH + aW
	ab = d + aX
	bv = i(1) << (uint(a0) % 32)
	cR = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cR + D
	bw = i(u(D)>>2) & 1073741760
	ac = V + bw
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aA = 68
	cx = 0
B:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aA+-8)), 0, 4)))
	bx = cS ^ D&255*16843009
	by = -2139062144
	aR = cx<<4 | base.I64_extend_i32_u(i(u((bx|by+-16843009|bx)&by*2113665)>>28))
	bz = aA + -4
	if 7 < u(bz) {
		aA = bz
		cx = aR
		goto B
	}
	bA = W + bw<<2
	if aR != -1 {
		goto C
	}
	G = 0
	K = bv
b:
	bF = 63
	if ad&bF == 1 {
		goto D
	}
	bG = 0
E:
	aB = bG + (ad+-1)&63
	*B(p.Add(a, u(ac))) = b(aB)
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aB)), 0, 1))) = b(D)
	bH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bH + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bA+aB<<2)), 0, 4))) = bH
	if G != 0 {
		goto F
	}
	r = 3
d:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	aI = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+4))
	cZ = *I(p.Add(a, v(u(h))+12))
	aJ = 68
	cz = 0
G:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bu+aJ+-8)), 0, 4)))
	bW = c0 ^ aU&255*16843009
	bX = -2139062144
	cA = cz<<4 | base.I64_extend_i32_u(i(u((bW|bX+-16843009|bW)&bX*2113665)>>28))
	bY = aJ + -4
	if 7 < u(bY) {
		aJ = bY
		cz = cA
		goto G
	}
	cB = cA ^ -1
	cC = cB<<(uint(base.I64_extend_i32_u((0-aH)&63))%64) | j(v(cB)>>(uint(base.I64_extend_i32_u(aH))%64))
	if cC == 0 {
		R = r
		goto a
	}
	if K == 0 {
		R = r
		goto a
	}
	N = 0
	T = cC
	aK = K
H:
	bZ = base.I32_wrap_i64(T)
	if bZ != 0 {
		goto I
	}
	b0 = base.I32_ctz(base.I32_wrap_i64(j(v(T)>>32))) ^ 32
J:
	b1 = (b0 + aH&63) & 63
	if b1 == 0 {
		ai = N
		aL = aK
		goto K
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+aW<<(uint(aV)%32)+b1<<2)), 0, 4)))
	if u(b2) < u(cZ) {
		aj = N
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N<<2)), 0, 4))) = b2
	ai = N + 1
	aL = aK + -1
K:
	cD = (T + -1) & T
	if cD == 0 {
		aj = ai
		goto e
	}
	if aL != 0 {
		N = ai
		T = cD
		aK = aL
		goto H
	}
	aj = ai
e:
	if aj == 0 {
		R = r
		goto a
	}
	e = l1 + 4
	c1 = *I(p.Add(a, u(l1)))
	b3 = aj
	aM = g
	ak = r
L:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = bV + b4
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if c2 != c1 {
		ao = ak
		goto f
	}
	O = aN + 4
	b5 = e + (aI - O)
	if u(b5) < u(l2) {
		goto M
	}
	al = l2
N:
	b6 = al + -3
	if u(b6) <= u(e) {
		P = O
		t = e
		goto g
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b7 != b8 {
		goto O
	}
	cu = 8
	s = 0
P:
	b9 = l1 + cu + s
	if u(b6) <= u(b9) {
		goto Q
	}
	ca = s + 4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aN+cu+s)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	if cb == cc {
		s = ca
		goto P
	}
	f = i(u(base.I32_ctz(cc^cb))>>3) + ca
h:
	if O+f != aI {
		cs = f
		goto R
	}
	am = e + f
	cg = l2 + -3
	if u(am) < u(cg) {
		goto S
	}
	Q = ab
	y = am
T:
	if u(l2+-1) <= u(y) {
		aP = Q
		z = y
		goto i
	}
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	c8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if c7 != c8 {
		aP = Q
		z = y
		goto i
	}
	cq = 2
	aP = Q + cq
	z = y + cq
i:
	if u(l2) <= u(z) {
		cr = z
		goto U
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cr = z + base.B2i32(c9 == da)
U:
	aQ = cr - am
j:
	cs = aQ + f
R:
	an = cs + 4
	if u(an) <= u(ak) {
		ao = ak
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aI + 3 - (aX + bV + b4)
	if l1+an == l2 {
		R = an
		goto a
	}
	ao = an
f:
	ct = b3 + -1
	if ct != 0 {
		b3 = ct
		aM = aM + 4
		ak = ao
		goto L
	}
	R = ao
a:
	m.G0 = g + 256
	return R
o:
	aT = c - aS
	goto p
q:
	a0 = aY
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = base.I32_wrap_i64(j(v(cv^cw) >> (uint(base.I64_extend_i32_u(56-aq)) % 64)))
	goto y
t:
	if 4294967199 < u(A) {
		at = V
		au = W
		goto V
	}
	Y = 0
W:
	a1 = A + Y
	a2 = 2
	a3 = X + a1&7<<(uint(a2)%32)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Y)), 0, 8)))
	dd = *J(p.Add(a, v(u(l0))+80))
	de = j(v(dc*-3523014627193847808^dd) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(a3))) = u(de)
	a5 = i(u(a4)>>(uint(a2)%32)) & 1073741760
	ar = V + a5
	a6 = 63
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a7&a6 == 1 {
		goto X
	}
	a8 = 0
Y:
	as = a8 + (a7+-1)&63
	*B(p.Add(a, u(ar))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 1))) = b(a4)
	a9 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+a5<<(uint(a9)%32)+as<<(uint(a9)%32))), 0, 4))) = a1
	ba = Y + 1
	if ba != 96 {
		Y = ba
		goto W
	}
	cL = *I(p.Add(a, v(u(l0))+40))
	cM = *I(p.Add(a, v(u(l0))+92))
	at = cL
	au = cM
V:
	k = c + -32
	bb = 1
	bc = l1 + bb
	bd = d + k
	be = bc - bd + bb
	bf = 8
	if u(be) < u(bf) {
		goto Z
	}
	bg = bf
aa:
	if u(bc) < u(bd) {
		goto ab
	}
	av = bg
ac:
	if u(k+av) <= u(k) {
		aa = k
		aw = at
		ax = au
		goto c
	}
	cN = *I(p.Add(a, v(u(l0))+36))
	df = *J(p.Add(a, v(u(l0))+80))
	Z = k
	bh = av
ad:
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	dh = j(v(dg*-3523014627193847808^df) >> (uint(base.I64_extend_i32_u(56-cN)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(X+Z&7<<2)), 0, 4))) = u(dh)
	bi = bh + -1
	if bi != 0 {
		Z = Z + 1
		bh = bi
		goto ad
	}
	aa = k
	aw = at
	ax = au
	goto c
X:
	a8 = a6
	goto Y
Z:
	bg = be
	goto aa
ab:
	av = 0
	goto ac
w:
	bp = bn
	goto x
z:
	bt = ap
	goto A
C:
	S = base.I64_rotr(aR^-1, base.I64_extend_i32_u(ad))
	E = 0
	ae = bv
ae:
	bB = base.I32_wrap_i64(S)
	if bB != 0 {
		goto af
	}
	bC = base.I32_ctz(base.I32_wrap_i64(j(v(S)>>32))) ^ 32
ag:
	bD = (bC + ad) & 63
	if bD == 0 {
		af = E
		F = ae
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bA+bD<<2)), 0, 4)))
	if u(bE) < u(bt) {
		G = E
		K = ae
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+E<<2)), 0, 4))) = bE
	af = E + 1
	F = ae + -1
ah:
	cy = (S + -1) & S
	if cy == 0 {
		G = af
		K = F
		goto b
	}
	if F != 0 {
		S = cy
		E = af
		ae = F
		goto ae
	}
	G = af
	K = F
	goto b
af:
	bC = base.I32_ctz(bB)
	goto ag
D:
	bG = bF
	goto E
F:
	bI = -3
	bJ = 4
	bK = 3
	bL = l2 + bI
	aC = 0
	l = bK
ai:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g+aC<<2)), 0, 4)))
	aE = d + aD
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aE+l+-3)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bI+l)), 0, 4)))
	if cT != cU {
		ah = l
		goto k
	}
	if u(l1) < u(bL) {
		goto aj
	}
	n = l1
	L = aE
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aG = L
		goto l
	}
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cV != cW {
		o = n
		aG = L
		goto l
	}
	bS = 2
	o = n + bS
	aG = L + bS
l:
	if u(l2) <= u(o) {
		bT = o
		goto al
	}
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bT = o + base.B2i32(cX == cY)
al:
	q = bT - l1
m:
	if u(q) <= u(l) {
		ah = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bK - aD
	if l1+q == l2 {
		r = q
		goto d
	}
	ah = q
k:
	bU = aC + 1
	if bU != G {
		aC = bU
		l = ah
		goto ai
	}
	r = ah
	goto d
aj:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bN = *I(p.Add(a, u(l1)))
	if bM != bN {
		goto am
	}
	ag = 0
an:
	bO = d + bJ + aD + ag
	aF = l1 + bJ + ag
	if u(bL) <= u(aF) {
		n = aF
		L = bO
		goto ak
	}
	bP = ag + 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bQ == bR {
		ag = bP
		goto an
	}
	q = i(u(base.I32_ctz(bR^bQ))>>3) + bP
	goto m
am:
	q = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto m
I:
	b0 = base.I32_ctz(bZ)
	goto J
O:
	f = i(u(base.I32_ctz(b8^b7)) >> 3)
	goto h
g:
	if u(al+-1) <= u(t) {
		aO = P
		w = t
		goto n
	}
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	c4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if c3 != c4 {
		aO = P
		w = t
		goto n
	}
	ce = 2
	aO = P + ce
	w = t + ce
n:
	if u(al) <= u(w) {
		cf = w
		goto ao
	}
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cf = w + base.B2i32(c5 == c6)
ao:
	f = cf - e
	goto h
M:
	al = b5
	goto N
Q:
	cd = 4
	P = O + s + cd
	t = e + s + cd
	goto g
ap:
	aQ = i(u(base.I32_ctz(ci^ch)) >> 3)
	goto j
S:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if ch != ci {
		goto ap
	}
	cj = 4
	ck = e + f
	x = 0
aq:
	cl = ck + cj + x
	if u(cg) <= u(cl) {
		goto ar
	}
	cm = x + 4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ab+cj+x)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	if cn == co {
		x = cm
		goto aq
	}
	aQ = i(u(base.I32_ctz(co^cn))>>3) + cm
	goto j
ar:
	cp = 4
	Q = ab + x + cp
	y = ck + x + cp
	goto T
}
func Fn65873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, ad, d, c, dm, bc, aE, bd, dn, ae, aF, do, be, K, dp, bf i
	var bg, aG, af, ag, dq, ah, L, ai, bh, bi, bj, dr, ds, bk, aH, bl i
	var bm, bn, aI, bo, bp, dt, du, aJ, aK, l, bq, br, bs, bt, bu, bv i
	var aL, dv, dw, aj, bw, dx, bx, ak, aM, aN, dy, dz, N, by, bz, dA i
	var dB, bA, aO, bB, bC, bD, aP, bE, bF, bG, dC, dD, O, bH, bI, e i
	var bJ, dE, bK, al, P, aQ, dF, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var Q, am, bU, bV, bW, an, R, S, ao, bX, bY, aR, bZ, b0, b1, b2 i
	var b3, aS, n, aT, aU, dG, dH, b4, b5, ap, b6, aV, b7, b8, b9, o i
	var T, dI, dJ, ca, q, aW, dK, dL, cb, r, aq, cc, ar, dM, cd, U i
	var aX, ce, cf, cg, ch, dN, as, f, aY, aZ, a0, V, ci, a1, a2, dO i
	var dP, W, cj, at, ck, cl, cm, s, cn, co, cp, cq, cr, X, t, dQ i
	var dR, cs, a3, w, dS, dT, ct, h, au, cu, cv, cw, cx, cy, x, cz i
	var cA, cB, cC, cD, Y, y, dU, dV, cE, a4, z, dW, dX, cF, a5, cG i
	var av, aw, cH, cI, a6, cJ, cK, ax, cL, cM, g, dY, a7, cN, ay, cO i
	var a8, dZ, Z, cP, az, cQ, cR, cS, A, cT, cU, cV, cW, cX, aa, C i
	var d0, d1, cY, a9, D, d2, d3, cZ, k, aA, c0, c1, c2, c3, c4, E i
	var c5, c6, c7, c8, c9, ab, F, d4, d5, da, ba, G, d6, d7, db, bb i
	var dc, aB, aC, dd, de, aD, df, dg i
	var dh, di, dj, ac, dk j
	dl = m.G0
	ad = dl - 256
	m.G0 = ad
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	bc = i(1) << (uint(dm) % 32)
	aE = *I(p.Add(a, v(u(l0))+16))
	if u(bc) < u(c-aE) {
		goto u
	}
	bd = aE
v:
	dn = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aF = 4
	do = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	be = do * -1640531535
	K = *I(p.Add(a, v(u(l0))+180))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bf = *I(p.Add(a, v(u(l0))+12))
	if u(ae) < u(aF) {
		goto w
	}
	bg = aF
x:
	dh = *J(p.Add(a, v(u(l0))+80))
	aG = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, v(u(l0))+40))
	ag = *I(p.Add(a, v(u(l0))+92))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dq != 0 {
		goto y
	}
	ah = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	ak = L
	aM = af
	aN = ag
c:
	if u(c) <= u(ak) {
		goto A
	}
	dy = *I(p.Add(a, v(u(l0))+4))
	dz = *I(p.Add(a, v(u(l0))+36))
	N = ak
B:
	by = ah + N&7<<2
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dy+8+N)), 0, 4)))
	dB = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(by))) = i(u(dA*-1640531535^dB) >> (uint(24-dz) % 32))
	bA = i(u(bz)>>4) & 268435440
	aO = aM + bA
	bB = 15
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if bC&bB == 1 {
		goto C
	}
	bD = 0
D:
	aP = bD + (bC+-1)&15
	*B(p.Add(a, u(aO))) = b(aP)
	*B(p.Add(a, base.MemoryEA(m, v(u(aO+aP)), 0, 1))) = b(bz)
	bE = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+bA<<(uint(bE)%32)+aP<<(uint(bE)%32))), 0, 4))) = N
	bF = N + 1
	if u(bF) < u(c) {
		N = bF
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bG = ah + c&7<<2
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(bG))) = i(u(dD*-1640531535^base.I32_wrap_i64(dh)) >> (uint(24-aG) % 32))
	O = dC
E:
	if dn != 0 {
		goto F
	}
	bH = bd
G:
	if u(aF) < u(ae) {
		goto H
	}
	bI = 0
I:
	e = d + bf
	bJ = i(1) << (uint(bg) % 32)
	dE = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dE + O
	bK = i(u(O)>>4) & 268435440
	al = af + bK
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aQ = 20
	di = 0
J:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(al+aQ+-8)), 0, 4)))
	bL = dF ^ O&255*16843009
	bM = -2139062144
	dj = di<<4 | base.I64_extend_i32_u(i(u((bL|bM+-16843009|bL)&bM*2113665)>>28))
	bN = aQ + -4
	if 7 < u(bN) {
		aQ = bN
		di = dj
		goto J
	}
	bO = ag + bK<<2
	bP = base.I32_wrap_i64(dj)
	bQ = 65535
	if bP&bQ != bQ {
		goto K
	}
	S = 0
	ao = bJ
a:
	bX = 15
	if P&bX == 1 {
		goto L
	}
	bY = 0
M:
	aR = bY + (P+-1)&15
	*B(p.Add(a, u(al))) = b(aR)
	*B(p.Add(a, base.MemoryEA(m, v(u(al+aR)), 0, 1))) = b(O)
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bO+aR<<2)), 0, 4))) = bZ
	if S != 0 {
		goto N
	}
	ar = 3
d:
	dM = *I(p.Add(a, v(u(K))+92))
	cd = dM + i(u(be)>>(uint(34-dp)%32))<<2<<2
	U = *I(p.Add(a, u(K)))
	aX = *I(p.Add(a, v(u(K))+4))
	ce = 0
O:
	cf = ce + 4
	if cf != 12 {
		ce = cf
		goto O
	}
	cg = U - (bf + aX)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	dN = *I(p.Add(a, v(u(K))+100))
	as = ao + bI
	if as != 0 {
		goto P
	}
	cI = 0
	a6 = ar
Q:
	cJ = as - cI
	cK = ch & 255
	if u(cJ) < u(cK) {
		goto R
	}
	ax = cK
S:
	if ax == 0 {
		de = a6
		goto e
	}
	cL = ax
T:
	cM = cL + -1
	if cM != 0 {
		cL = cM
		goto T
	}
	g = l1 + 4
	dY = *I(p.Add(a, u(l1)))
	a7 = dN + i(u(ch)>>8)<<2
	cN = ax
	ay = a6
U:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a8 = aX + cO
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if dZ != dY {
		aC = ay
		goto f
	}
	Z = a8 + 4
	cP = g + (U - Z)
	if u(cP) < u(l2) {
		goto V
	}
	az = l2
W:
	cQ = az + -3
	if u(cQ) <= u(g) {
		aa = Z
		C = g
		goto g
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cR != cS {
		goto X
	}
	dg = 8
	A = 0
Y:
	cT = l1 + dg + A
	if u(cQ) <= u(cT) {
		goto Z
	}
	cU = A + 4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a8+dg+A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if cV == cW {
		A = cU
		goto Y
	}
	k = i(u(base.I32_ctz(cW^cV))>>3) + cU
h:
	if Z+k != U {
		dc = k
		goto aa
	}
	aA = g + k
	c0 = l2 + -3
	if u(aA) < u(c0) {
		goto ab
	}
	ab = e
	F = aA
ac:
	if u(l2+-1) <= u(F) {
		ba = ab
		G = F
		goto i
	}
	d4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if d4 != d5 {
		ba = ab
		G = F
		goto i
	}
	da = 2
	ba = ab + da
	G = F + da
i:
	if u(l2) <= u(G) {
		db = G
		goto ad
	}
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	db = G + base.B2i32(d6 == d7)
ad:
	bb = db - aA
j:
	dc = bb + k
aa:
	aB = dc + 4
	if u(aB) <= u(ay) {
		aC = ay
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + 3 - cO
	if l1+aB == l2 {
		aD = aB
		goto b
	}
	aC = aB
f:
	dd = cN + -1
	if dd != 0 {
		a7 = a7 + 4
		cN = dd
		ay = aC
		goto U
	}
	aD = aC
b:
	m.G0 = ad + 256
	return aD
u:
	bd = c - bc
	goto v
w:
	bg = ae
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = i(u(be^base.I32_wrap_i64(dh)) >> (uint(24-aG) % 32))
	goto E
z:
	if 4294967199 < u(L) {
		aJ = af
		aK = ag
		goto ae
	}
	ai = 0
af:
	bh = L + ai
	bi = ah + bh&7<<2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ai)), 0, 4)))
	ds = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bi))) = i(u(dr*-1640531535^ds) >> (uint(24-aG) % 32))
	bk = i(u(bj)>>4) & 268435440
	aH = af + bk
	bl = 15
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bm&bl == 1 {
		goto ag
	}
	bn = 0
ah:
	aI = bn + (bm+-1)&15
	*B(p.Add(a, u(aH))) = b(aI)
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+aI)), 0, 1))) = b(bj)
	bo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+bk<<(uint(bo)%32)+aI<<(uint(bo)%32))), 0, 4))) = bh
	bp = ai + 1
	if bp != 96 {
		ai = bp
		goto af
	}
	dt = *I(p.Add(a, v(u(l0))+40))
	du = *I(p.Add(a, v(u(l0))+92))
	aJ = dt
	aK = du
ae:
	l = c + -32
	bq = 1
	br = l1 + bq
	bs = d + l
	bt = br - bs + bq
	bu = 8
	if u(bt) < u(bu) {
		goto ai
	}
	bv = bu
aj:
	if u(br) < u(bs) {
		goto ak
	}
	aL = bv
al:
	if u(l+aL) <= u(l) {
		ak = l
		aM = aJ
		aN = aK
		goto c
	}
	dv = *I(p.Add(a, v(u(l0))+36))
	dw = *I(p.Add(a, v(u(l0))+80))
	aj = l
	bw = aL
am:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+aj&7<<2)), 0, 4))) = i(u(dx*-1640531535^dw) >> (uint(24-dv) % 32))
	bx = bw + -1
	if bx != 0 {
		aj = aj + 1
		bw = bx
		goto am
	}
	ak = l
	aM = aJ
	aN = aK
	goto c
ag:
	bn = bl
	goto ah
ai:
	bv = bt
	goto aj
ak:
	aL = 0
	goto al
C:
	bD = bB
	goto D
F:
	bH = aE
	goto G
H:
	bI = i(1) << (uint(ae+-4) % 32)
	goto I
K:
	bR = bP ^ -1
	bS = 15
	bT = 0
	ac = base.I64_extend_i32_u(i(j(i(u(bR&65535)>>(uint(P&bS)%32)))|j(bR<<(uint((bT-P)&bS)%32)))) & 65535
	Q = bT
	am = bJ
an:
	if ac == 0 {
		goto ao
	}
	bU = base.I32_ctz(base.I32_wrap_i64(ac))
ap:
	bV = (bU + P) & 15
	if bV == 0 {
		an = Q
		R = am
		goto aq
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bO+bV<<2)), 0, 4)))
	if u(bW) < u(bH) {
		S = Q
		ao = am
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+Q<<2)), 0, 4))) = bW
	an = Q + 1
	R = am + -1
aq:
	dk = (ac + -1) & ac
	if dk == 0 {
		S = an
		ao = R
		goto a
	}
	if R != 0 {
		ac = dk
		Q = an
		am = R
		goto an
	}
	S = an
	ao = R
	goto a
ao:
	bU = 0
	goto ap
L:
	bY = bX
	goto M
N:
	b0 = -3
	b1 = 4
	b2 = 3
	b3 = l2 + b0
	aS = 0
	n = b2
ar:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aS<<2)), 0, 4)))
	aU = d + aT
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aU+n+-3)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b0+n)), 0, 4)))
	if dG != dH {
		aq = n
		goto k
	}
	if u(l1) < u(b3) {
		goto as
	}
	o = l1
	T = aU
at:
	if u(l2+-1) <= u(o) {
		q = o
		aW = T
		goto l
	}
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dI != dJ {
		q = o
		aW = T
		goto l
	}
	ca = 2
	q = o + ca
	aW = T + ca
l:
	if u(l2) <= u(q) {
		cb = q
		goto au
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cb = q + base.B2i32(dK == dL)
au:
	r = cb - l1
m:
	if u(r) <= u(n) {
		aq = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b2 - aT
	if l1+r == l2 {
		ar = r
		goto d
	}
	aq = r
k:
	cc = aS + 1
	if cc != S {
		aS = cc
		n = aq
		goto ar
	}
	ar = aq
	goto d
as:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	b5 = *I(p.Add(a, u(l1)))
	if b4 != b5 {
		goto av
	}
	ap = 0
aw:
	b6 = d + b1 + aT + ap
	aV = l1 + b1 + ap
	if u(b3) <= u(aV) {
		o = aV
		T = b6
		goto at
	}
	b7 = ap + 4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if b8 == b9 {
		ap = b7
		goto aw
	}
	r = i(u(base.I32_ctz(b9^b8))>>3) + b7
	goto m
av:
	r = i(u(base.I32_ctz(b5^b4)) >> 3)
	goto m
e:
	aD = de
	goto b
P:
	f = l1 + 4
	aY = 3
	if u(as) < u(aY) {
		goto ax
	}
	aZ = aY
ay:
	a0 = cd
	V = ar
	ci = aZ
az:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if a1 == 0 {
		de = V
		goto e
	}
	a2 = aX + a1
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dP = *I(p.Add(a, u(l1)))
	if dO != dP {
		aw = V
		goto n
	}
	W = a2 + 4
	cj = f + (U - W)
	if u(cj) < u(l2) {
		goto aA
	}
	at = l2
aB:
	ck = at + -3
	if u(ck) <= u(f) {
		X = W
		t = f
		goto o
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cl != cm {
		goto aC
	}
	df = 8
	s = 0
aD:
	cn = l1 + df + s
	if u(ck) <= u(cn) {
		goto aE
	}
	co = s + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a2+df+s)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		s = co
		goto aD
	}
	h = i(u(base.I32_ctz(cq^cp))>>3) + co
p:
	if W+h != U {
		cG = h
		goto aF
	}
	au = f + h
	cu = l2 + -3
	if u(au) < u(cu) {
		goto aG
	}
	Y = e
	y = au
aH:
	if u(l2+-1) <= u(y) {
		a4 = Y
		z = y
		goto q
	}
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dV = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dU != dV {
		a4 = Y
		z = y
		goto q
	}
	cE = 2
	a4 = Y + cE
	z = y + cE
q:
	if u(l2) <= u(z) {
		cF = z
		goto aI
	}
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cF = z + base.B2i32(dW == dX)
aI:
	a5 = cF - au
r:
	cG = a5 + h
aF:
	av = cG + 4
	if u(av) <= u(V) {
		aw = V
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + aY - a1
	if l1+av == l2 {
		aD = av
		goto b
	}
	aw = av
n:
	cH = ci + -1
	if cH != 0 {
		a0 = a0 + 4
		V = aw
		ci = cH
		goto az
	}
	cI = aZ
	a6 = aw
	goto Q
ax:
	aZ = as
	goto ay
aC:
	h = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto p
o:
	if u(at+-1) <= u(t) {
		a3 = X
		w = t
		goto s
	}
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dR = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dQ != dR {
		a3 = X
		w = t
		goto s
	}
	cs = 2
	a3 = X + cs
	w = t + cs
s:
	if u(at) <= u(w) {
		ct = w
		goto aJ
	}
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ct = w + base.B2i32(dS == dT)
aJ:
	h = ct - f
	goto p
aA:
	at = cj
	goto aB
aE:
	cr = 4
	X = W + s + cr
	t = f + s + cr
	goto o
aK:
	a5 = i(u(base.I32_ctz(cw^cv)) >> 3)
	goto r
aG:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if cv != cw {
		goto aK
	}
	cx = 4
	cy = f + h
	x = 0
aL:
	cz = cy + cx + x
	if u(cu) <= u(cz) {
		goto aM
	}
	cA = x + 4
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e+cx+x)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cB == cC {
		x = cA
		goto aL
	}
	a5 = i(u(base.I32_ctz(cC^cB))>>3) + cA
	goto r
aM:
	cD = 4
	Y = e + x + cD
	y = cy + x + cD
	goto aH
R:
	ax = cJ
	goto S
X:
	k = i(u(base.I32_ctz(cS^cR)) >> 3)
	goto h
g:
	if u(az+-1) <= u(C) {
		a9 = aa
		D = C
		goto t
	}
	d0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	d1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if d0 != d1 {
		a9 = aa
		D = C
		goto t
	}
	cY = 2
	a9 = aa + cY
	D = C + cY
t:
	if u(az) <= u(D) {
		cZ = D
		goto aN
	}
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cZ = D + base.B2i32(d2 == d3)
aN:
	k = cZ - g
	goto h
V:
	az = cP
	goto W
Z:
	cX = 4
	aa = Z + A + cX
	C = g + A + cX
	goto g
aO:
	bb = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto j
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if c1 != c2 {
		goto aO
	}
	c3 = 4
	c4 = g + k
	E = 0
aP:
	c5 = c4 + c3 + E
	if u(c0) <= u(c5) {
		goto aQ
	}
	c6 = E + 4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c3+E)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c7 == c8 {
		E = c6
		goto aP
	}
	bb = i(u(base.I32_ctz(c8^c7))>>3) + c6
	goto j
aQ:
	c9 = 4
	ab = e + E + c9
	F = c4 + E + c9
	goto ac
}
func Fn65877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dh, ad, d, c, di, be, aF, bf, dj, ae, aG, K, dk, bg, bh, aH i
	var af, ag, dl, ah, L, ai, bi, bj, bk, bl, aI, bm, bn, bo, aJ, bp i
	var bq, dm, dn, aK, aL, l, br, bs, bt, bu, bv, bw, aM, do, aj, bx i
	var by, ak, aN, aO, dp, dq, N, bz, bA, bB, aP, bC, bD, bE, aQ, bF i
	var bG, bH, dr, O, bI, bJ, e, bK, ds, bL, al, am, aR, bM, dt, bN i
	var bO, aS, bP, bQ, P, an, bR, bS, bT, ao, Q, R, ap, bU, bV, aT i
	var bW, bX, bY, bZ, b0, aU, n, aV, aW, du, dv, b1, b2, aq, b3, aX i
	var b4, b5, b6, o, S, dw, dx, b7, q, aY, dy, dz, b8, r, ar, b9 i
	var as, dA, ca, T, aZ, cb, cc, cd, ce, dB, at, f, a0, a1, a2, V i
	var cf, a3, a4, dC, dD, W, cg, au, ch, ci, cj, s, ck, cl, cm, cn i
	var co, X, t, dE, dF, cp, a5, w, dG, dH, cq, h, av, cr, cs, ct i
	var cu, cv, x, cw, cx, cy, cz, cA, Y, y, dI, dJ, cB, a6, z, dK i
	var dL, cC, a7, cD, aw, ax, cE, cF, a8, cG, cH, ay, cI, cJ, g, dM i
	var a9, cK, az, cL, ba, dN, Z, cM, aA, cN, cO, cP, A, cQ, cR, cS i
	var cT, cU, aa, C, dO, dP, cV, bb, D, dQ, dR, cW, k, aB, cX, cY i
	var cZ, c0, c1, E, c2, c3, c4, c5, c6, ab, F, dS, dT, c7, bc, G i
	var dU, dV, c8, bd, c9, aC, aD, da, db, aE, dc, dd i
	var dW, de, df, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, ac, dg j
	dh = m.G0
	ad = dh - 256
	m.G0 = ad
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	be = i(1) << (uint(di) % 32)
	aF = *I(p.Add(a, v(u(l0))+16))
	if u(be) < u(c-aF) {
		goto u
	}
	bf = aF
v:
	dj = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 5
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	de = dW * -3523014627271114752
	K = *I(p.Add(a, v(u(l0))+180))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bg = *I(p.Add(a, v(u(l0))+12))
	if u(ae) < u(aG) {
		goto w
	}
	bh = aG
x:
	df = *J(p.Add(a, v(u(l0))+80))
	aH = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, v(u(l0))+40))
	ag = *I(p.Add(a, v(u(l0))+92))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dl != 0 {
		goto y
	}
	ah = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	ak = L
	aN = af
	aO = ag
c:
	if u(c) <= u(ak) {
		goto A
	}
	dp = *I(p.Add(a, v(u(l0))+4))
	dq = *I(p.Add(a, v(u(l0))+36))
	N = ak
B:
	bz = ah + N&7<<2
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(dp+8+N)), 0, 8)))
	d4 = *J(p.Add(a, v(u(l0))+80))
	d5 = j(v(d3*-3523014627271114752^d4) >> (uint(base.I64_extend_i32_u(56-dq)) % 64))
	*U(p.Add(a, u(bz))) = u(d5)
	bB = i(u(bA)>>3) & 536870880
	aP = aN + bB
	bC = 31
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bD&bC == 1 {
		goto C
	}
	bE = 0
D:
	aQ = bE + (bD+-1)&31
	*B(p.Add(a, u(aP))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(bA)
	bF = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+bB<<(uint(bF)%32)+aQ<<(uint(bF)%32))), 0, 4))) = N
	bG = N + 1
	if u(bG) < u(c) {
		N = bG
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bH = ah + c&7<<2
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	d7 = j(v(d6*-3523014627271114752^df) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bH))) = u(d7)
	O = dr
E:
	if dj != 0 {
		goto F
	}
	bI = bf
G:
	if u(aG) < u(ae) {
		goto H
	}
	bJ = 0
I:
	e = d + bg
	bK = i(1) << (uint(bh) % 32)
	ds = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = ds + O
	bL = i(u(O)>>3) & 536870880
	al = af + bL
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aR = 36
	bM = 0
J:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(al+aR+-8)), 0, 4)))
	bN = dt ^ O&255*16843009
	bO = -2139062144
	aS = bM<<4 | i(u((bN|bO+-16843009|bN)&bO*2113665)>>28)
	bP = aR + -4
	if 7 < u(bP) {
		aR = bP
		bM = aS
		goto J
	}
	bQ = ag + bL<<2
	if aS != -1 {
		goto K
	}
	R = 0
	ap = bK
a:
	bU = 31
	if am&bU == 1 {
		goto L
	}
	bV = 0
M:
	aT = bV + (am+-1)&31
	*B(p.Add(a, u(al))) = b(aT)
	*B(p.Add(a, base.MemoryEA(m, v(u(al+aT)), 0, 1))) = b(O)
	bW = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bW + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ+aT<<2)), 0, 4))) = bW
	if R != 0 {
		goto N
	}
	as = 3
d:
	dA = *I(p.Add(a, v(u(K))+92))
	ca = dA + base.I32_wrap_i64(j(v(de)>>(uint(base.I64_extend_i32_u(66-dk))%64)))<<2<<2
	T = *I(p.Add(a, u(K)))
	aZ = *I(p.Add(a, v(u(K))+4))
	cb = 0
O:
	cc = cb + 4
	if cc != 12 {
		cb = cc
		goto O
	}
	cd = T - (bg + aZ)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	dB = *I(p.Add(a, v(u(K))+100))
	at = ap + bJ
	if at != 0 {
		goto P
	}
	cF = 0
	a8 = as
Q:
	cG = at - cF
	cH = ce & 255
	if u(cG) < u(cH) {
		goto R
	}
	ay = cH
S:
	if ay == 0 {
		db = a8
		goto e
	}
	cI = ay
T:
	cJ = cI + -1
	if cJ != 0 {
		cI = cJ
		goto T
	}
	g = l1 + 4
	dM = *I(p.Add(a, u(l1)))
	a9 = dB + i(u(ce)>>8)<<2
	cK = ay
	az = a8
U:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	ba = aZ + cL
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if dN != dM {
		aD = az
		goto f
	}
	Z = ba + 4
	cM = g + (T - Z)
	if u(cM) < u(l2) {
		goto V
	}
	aA = l2
W:
	cN = aA + -3
	if u(cN) <= u(g) {
		aa = Z
		C = g
		goto g
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cO != cP {
		goto X
	}
	dd = 8
	A = 0
Y:
	cQ = l1 + dd + A
	if u(cN) <= u(cQ) {
		goto Z
	}
	cR = A + 4
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ba+dd+A)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	if cS == cT {
		A = cR
		goto Y
	}
	k = i(u(base.I32_ctz(cT^cS))>>3) + cR
h:
	if Z+k != T {
		c9 = k
		goto aa
	}
	aB = g + k
	cX = l2 + -3
	if u(aB) < u(cX) {
		goto ab
	}
	ab = e
	F = aB
ac:
	if u(l2+-1) <= u(F) {
		bc = ab
		G = F
		goto i
	}
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dS != dT {
		bc = ab
		G = F
		goto i
	}
	c7 = 2
	bc = ab + c7
	G = F + c7
i:
	if u(l2) <= u(G) {
		c8 = G
		goto ad
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	c8 = G + base.B2i32(dU == dV)
ad:
	bd = c8 - aB
j:
	c9 = bd + k
aa:
	aC = c9 + 4
	if u(aC) <= u(az) {
		aD = az
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cd + 3 - cL
	if l1+aC == l2 {
		aE = aC
		goto b
	}
	aD = aC
f:
	da = cK + -1
	if da != 0 {
		a9 = a9 + 4
		cK = da
		az = aD
		goto U
	}
	aE = aD
b:
	m.G0 = ad + 256
	return aE
u:
	bf = c - be
	goto v
w:
	bh = ae
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = base.I32_wrap_i64(j(v(de^df) >> (uint(base.I64_extend_i32_u(56-aH)) % 64)))
	goto E
z:
	if 4294967199 < u(L) {
		aK = af
		aL = ag
		goto ae
	}
	ai = 0
af:
	bi = L + ai
	bj = ah + bi&7<<2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ai)), 0, 8)))
	dY = *J(p.Add(a, v(u(l0))+80))
	dZ = j(v(dX*-3523014627271114752^dY) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bj))) = u(dZ)
	bl = i(u(bk)>>3) & 536870880
	aI = af + bl
	bm = 31
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bn&bm == 1 {
		goto ag
	}
	bo = 0
ah:
	aJ = bo + (bn+-1)&31
	*B(p.Add(a, u(aI))) = b(aJ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 1))) = b(bk)
	bp = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+bl<<(uint(bp)%32)+aJ<<(uint(bp)%32))), 0, 4))) = bi
	bq = ai + 1
	if bq != 96 {
		ai = bq
		goto af
	}
	dm = *I(p.Add(a, v(u(l0))+40))
	dn = *I(p.Add(a, v(u(l0))+92))
	aK = dm
	aL = dn
ae:
	l = c + -32
	br = 1
	bs = l1 + br
	bt = d + l
	bu = bs - bt + br
	bv = 8
	if u(bu) < u(bv) {
		goto ai
	}
	bw = bv
aj:
	if u(bs) < u(bt) {
		goto ak
	}
	aM = bw
al:
	if u(l+aM) <= u(l) {
		ak = l
		aN = aK
		aO = aL
		goto c
	}
	do = *I(p.Add(a, v(u(l0))+36))
	d0 = *J(p.Add(a, v(u(l0))+80))
	aj = l
	bx = aM
am:
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 8)))
	d2 = j(v(d1*-3523014627271114752^d0) >> (uint(base.I64_extend_i32_u(56-do)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ah+aj&7<<2)), 0, 4))) = u(d2)
	by = bx + -1
	if by != 0 {
		aj = aj + 1
		bx = by
		goto am
	}
	ak = l
	aN = aK
	aO = aL
	goto c
ag:
	bo = bm
	goto ah
ai:
	bw = bu
	goto aj
ak:
	aM = 0
	goto al
C:
	bE = bC
	goto D
F:
	bI = aF
	goto G
H:
	bJ = i(1) << (uint(ae+-5) % 32)
	goto I
K:
	ac = base.I64_extend_i32_u(base.I32_rotr(aS^-1, am))
	P = 0
	an = bK
an:
	if ac == 0 {
		goto ao
	}
	bR = base.I32_ctz(base.I32_wrap_i64(ac))
ap:
	bS = (bR + am) & 31
	if bS == 0 {
		ao = P
		Q = an
		goto aq
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+bS<<2)), 0, 4)))
	if u(bT) < u(bI) {
		R = P
		ap = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+P<<2)), 0, 4))) = bT
	ao = P + 1
	Q = an + -1
aq:
	dg = (ac + -1) & ac
	if dg == 0 {
		R = ao
		ap = Q
		goto a
	}
	if Q != 0 {
		ac = dg
		P = ao
		an = Q
		goto an
	}
	R = ao
	ap = Q
	goto a
ao:
	bR = 0
	goto ap
L:
	bV = bU
	goto M
N:
	bX = -3
	bY = 4
	bZ = 3
	b0 = l2 + bX
	aU = 0
	n = bZ
ar:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aU<<2)), 0, 4)))
	aW = d + aV
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aW+n+-3)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bX+n)), 0, 4)))
	if du != dv {
		ar = n
		goto k
	}
	if u(l1) < u(b0) {
		goto as
	}
	o = l1
	S = aW
at:
	if u(l2+-1) <= u(o) {
		q = o
		aY = S
		goto l
	}
	dw = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	dx = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dw != dx {
		q = o
		aY = S
		goto l
	}
	b7 = 2
	q = o + b7
	aY = S + b7
l:
	if u(l2) <= u(q) {
		b8 = q
		goto au
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	b8 = q + base.B2i32(dy == dz)
au:
	r = b8 - l1
m:
	if u(r) <= u(n) {
		ar = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bZ - aV
	if l1+r == l2 {
		as = r
		goto d
	}
	ar = r
k:
	b9 = aU + 1
	if b9 != R {
		aU = b9
		n = ar
		goto ar
	}
	as = ar
	goto d
as:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	b2 = *I(p.Add(a, u(l1)))
	if b1 != b2 {
		goto av
	}
	aq = 0
aw:
	b3 = d + bY + aV + aq
	aX = l1 + bY + aq
	if u(b0) <= u(aX) {
		o = aX
		S = b3
		goto at
	}
	b4 = aq + 4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if b5 == b6 {
		aq = b4
		goto aw
	}
	r = i(u(base.I32_ctz(b6^b5))>>3) + b4
	goto m
av:
	r = i(u(base.I32_ctz(b2^b1)) >> 3)
	goto m
e:
	aE = db
	goto b
P:
	f = l1 + 4
	a0 = 3
	if u(at) < u(a0) {
		goto ax
	}
	a1 = a0
ay:
	a2 = ca
	V = as
	cf = a1
az:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if a3 == 0 {
		db = V
		goto e
	}
	a4 = aZ + a3
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	dD = *I(p.Add(a, u(l1)))
	if dC != dD {
		ax = V
		goto n
	}
	W = a4 + 4
	cg = f + (T - W)
	if u(cg) < u(l2) {
		goto aA
	}
	au = l2
aB:
	ch = au + -3
	if u(ch) <= u(f) {
		X = W
		t = f
		goto o
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ci != cj {
		goto aC
	}
	dc = 8
	s = 0
aD:
	ck = l1 + dc + s
	if u(ch) <= u(ck) {
		goto aE
	}
	cl = s + 4
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(a4+dc+s)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	if cm == cn {
		s = cl
		goto aD
	}
	h = i(u(base.I32_ctz(cn^cm))>>3) + cl
p:
	if W+h != T {
		cD = h
		goto aF
	}
	av = f + h
	cr = l2 + -3
	if u(av) < u(cr) {
		goto aG
	}
	Y = e
	y = av
aH:
	if u(l2+-1) <= u(y) {
		a6 = Y
		z = y
		goto q
	}
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dI != dJ {
		a6 = Y
		z = y
		goto q
	}
	cB = 2
	a6 = Y + cB
	z = y + cB
q:
	if u(l2) <= u(z) {
		cC = z
		goto aI
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cC = z + base.B2i32(dK == dL)
aI:
	a7 = cC - av
r:
	cD = a7 + h
aF:
	aw = cD + 4
	if u(aw) <= u(V) {
		ax = V
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cd + a0 - a3
	if l1+aw == l2 {
		aE = aw
		goto b
	}
	ax = aw
n:
	cE = cf + -1
	if cE != 0 {
		a2 = a2 + 4
		V = ax
		cf = cE
		goto az
	}
	cF = a1
	a8 = ax
	goto Q
ax:
	a1 = at
	goto ay
aC:
	h = i(u(base.I32_ctz(cj^ci)) >> 3)
	goto p
o:
	if u(au+-1) <= u(t) {
		a5 = X
		w = t
		goto s
	}
	dE = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dF = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dE != dF {
		a5 = X
		w = t
		goto s
	}
	cp = 2
	a5 = X + cp
	w = t + cp
s:
	if u(au) <= u(w) {
		cq = w
		goto aJ
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cq = w + base.B2i32(dG == dH)
aJ:
	h = cq - f
	goto p
aA:
	au = cg
	goto aB
aE:
	co = 4
	X = W + s + co
	t = f + s + co
	goto o
aK:
	a7 = i(u(base.I32_ctz(ct^cs)) >> 3)
	goto r
aG:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if cs != ct {
		goto aK
	}
	cu = 4
	cv = f + h
	x = 0
aL:
	cw = cv + cu + x
	if u(cr) <= u(cw) {
		goto aM
	}
	cx = x + 4
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(e+cu+x)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	if cy == cz {
		x = cx
		goto aL
	}
	a7 = i(u(base.I32_ctz(cz^cy))>>3) + cx
	goto r
aM:
	cA = 4
	Y = e + x + cA
	y = cv + x + cA
	goto aH
R:
	ay = cG
	goto S
X:
	k = i(u(base.I32_ctz(cP^cO)) >> 3)
	goto h
g:
	if u(aA+-1) <= u(C) {
		bb = aa
		D = C
		goto t
	}
	dO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dO != dP {
		bb = aa
		D = C
		goto t
	}
	cV = 2
	bb = aa + cV
	D = C + cV
t:
	if u(aA) <= u(D) {
		cW = D
		goto aN
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cW = D + base.B2i32(dQ == dR)
aN:
	k = cW - g
	goto h
V:
	aA = cM
	goto W
Z:
	cU = 4
	aa = Z + A + cU
	C = g + A + cU
	goto g
aO:
	bd = i(u(base.I32_ctz(cZ^cY)) >> 3)
	goto j
ab:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if cY != cZ {
		goto aO
	}
	c0 = 4
	c1 = g + k
	E = 0
aP:
	c2 = c1 + c0 + E
	if u(cX) <= u(c2) {
		goto aQ
	}
	c3 = E + 4
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c0+E)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	if c4 == c5 {
		E = c3
		goto aP
	}
	bd = i(u(base.I32_ctz(c5^c4))>>3) + c3
	goto j
aQ:
	c6 = 4
	ab = e + E + c6
	F = c1 + E + c6
	goto ac
}
func Fn65878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, ad, d, c, dm, be, aF, bf, dn, ae, aG, K, do, bg, bh, aH i
	var af, ag, dp, ah, L, ai, bi, bj, bk, bl, bm, aI, bn, bo, bp, aJ i
	var bq, br, dq, dr, aK, aL, l, bs, bt, bu, bv, bw, bx, aM, ds, aj i
	var by, bz, ak, aN, aO, dt, du, N, bA, bB, bC, bD, aP, bE, bF, bG i
	var aQ, bH, bI, bJ, dv, O, bK, bL, bM, e, bN, dw, bO, al, am, aR i
	var dx, bP, bQ, bR, bS, P, an, bT, bU, bV, bW, ao, Q, R, ap, bX i
	var bY, aS, bZ, b0, b1, b2, b3, aT, n, aU, aV, dy, dz, b4, b5, aq i
	var b6, aW, b7, b8, b9, o, S, dA, dB, ca, q, aX, dC, dD, cb, r i
	var ar, cc, as, dE, cd, T, aY, ce, cf, cg, ch, dF, at, f, aZ, a0 i
	var a1, V, ci, a2, a3, dG, dH, W, cj, au, ck, cl, cm, s, cn, co i
	var cp, cq, cr, X, t, dI, dJ, cs, a4, w, dK, dL, ct, h, av, cu i
	var cv, cw, cx, cy, x, cz, cA, cB, cC, cD, Y, y, dM, dN, cE, a5 i
	var z, dO, dP, cF, a6, cG, aw, ax, cH, cI, a7, cJ, cK, ay, cL, cM i
	var g, dQ, a8, cN, az, cO, a9, dR, Z, cP, aA, cQ, cR, cS, A, cT i
	var cU, cV, cW, cX, aa, C, dS, dT, cY, ba, D, dU, dV, cZ, k, aB i
	var c0, c1, c2, c3, c4, E, c5, c6, c7, c8, c9, ab, F, dW, dX, da i
	var bb, G, dY, dZ, db, bc, dc, aC, aD, dd, de, aE, df, dg i
	var d0, dh, di, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, dj, bd j
	var ac, dk j
	dl = m.G0
	ad = dl - 256
	m.G0 = ad
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	be = i(1) << (uint(dm) % 32)
	aF = *I(p.Add(a, v(u(l0))+16))
	if u(be) < u(c-aF) {
		goto u
	}
	bf = aF
v:
	dn = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 6
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	dh = d0 * -3523014627271114752
	K = *I(p.Add(a, v(u(l0))+180))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bg = *I(p.Add(a, v(u(l0))+12))
	if u(ae) < u(aG) {
		goto w
	}
	bh = aG
x:
	di = *J(p.Add(a, v(u(l0))+80))
	aH = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, v(u(l0))+40))
	ag = *I(p.Add(a, v(u(l0))+92))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dp != 0 {
		goto y
	}
	ah = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	ak = L
	aN = af
	aO = ag
c:
	if u(c) <= u(ak) {
		goto A
	}
	dt = *I(p.Add(a, v(u(l0))+4))
	du = *I(p.Add(a, v(u(l0))+36))
	N = ak
B:
	bA = 2
	bB = ah + N&7<<(uint(bA)%32)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(dt+8+N)), 0, 8)))
	d8 = *J(p.Add(a, v(u(l0))+80))
	d9 = j(v(d7*-3523014627271114752^d8) >> (uint(base.I64_extend_i32_u(56-du)) % 64))
	*U(p.Add(a, u(bB))) = u(d9)
	bD = i(u(bC)>>(uint(bA)%32)) & 1073741760
	aP = aN + bD
	bE = 63
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bF&bE == 1 {
		goto C
	}
	bG = 0
D:
	aQ = bG + (bF+-1)&63
	*B(p.Add(a, u(aP))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(bC)
	bH = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+bD<<(uint(bH)%32)+aQ<<(uint(bH)%32))), 0, 4))) = N
	bI = N + 1
	if u(bI) < u(c) {
		N = bI
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bJ = ah + c&7<<2
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	eb = j(v(ea*-3523014627271114752^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bJ))) = u(eb)
	O = dv
E:
	if dn != 0 {
		goto F
	}
	bK = bf
G:
	if u(aG) < u(ae) {
		goto H
	}
	bL = 0
I:
	bM = 2
	e = d + bg
	bN = i(1) << (uint(bh) % 32)
	dw = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dw + O
	bO = i(u(O)>>(uint(bM)%32)) & 1073741760
	al = af + bO
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aR = 68
	dj = 0
J:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(al+aR+-8)), 0, 4)))
	bP = dx ^ O&255*16843009
	bQ = -2139062144
	bd = dj<<4 | base.I64_extend_i32_u(i(u((bP|bQ+-16843009|bP)&bQ*2113665)>>28))
	bR = aR + -4
	if 7 < u(bR) {
		aR = bR
		dj = bd
		goto J
	}
	bS = ag + bO<<2
	if bd != -1 {
		goto K
	}
	R = 0
	ap = bN
a:
	bX = 63
	if am&bX == 1 {
		goto L
	}
	bY = 0
M:
	aS = bY + (am+-1)&63
	*B(p.Add(a, u(al))) = b(aS)
	*B(p.Add(a, base.MemoryEA(m, v(u(al+aS)), 0, 1))) = b(O)
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+aS<<2)), 0, 4))) = bZ
	if R != 0 {
		goto N
	}
	as = 3
d:
	dE = *I(p.Add(a, v(u(K))+92))
	cd = dE + base.I32_wrap_i64(j(v(dh)>>(uint(base.I64_extend_i32_u(66-do))%64)))<<(uint(bM)%32)<<2
	T = *I(p.Add(a, u(K)))
	aY = *I(p.Add(a, v(u(K))+4))
	ce = 0
O:
	cf = ce + 4
	if cf != 12 {
		ce = cf
		goto O
	}
	cg = T - (bg + aY)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	dF = *I(p.Add(a, v(u(K))+100))
	at = ap + bL
	if at != 0 {
		goto P
	}
	cI = 0
	a7 = as
Q:
	cJ = at - cI
	cK = ch & 255
	if u(cJ) < u(cK) {
		goto R
	}
	ay = cK
S:
	if ay == 0 {
		de = a7
		goto e
	}
	cL = ay
T:
	cM = cL + -1
	if cM != 0 {
		cL = cM
		goto T
	}
	g = l1 + 4
	dQ = *I(p.Add(a, u(l1)))
	a8 = dF + i(u(ch)>>8)<<2
	cN = ay
	az = a7
U:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = aY + cO
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if dR != dQ {
		aD = az
		goto f
	}
	Z = a9 + 4
	cP = g + (T - Z)
	if u(cP) < u(l2) {
		goto V
	}
	aA = l2
W:
	cQ = aA + -3
	if u(cQ) <= u(g) {
		aa = Z
		C = g
		goto g
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cR != cS {
		goto X
	}
	dg = 8
	A = 0
Y:
	cT = l1 + dg + A
	if u(cQ) <= u(cT) {
		goto Z
	}
	cU = A + 4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a9+dg+A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if cV == cW {
		A = cU
		goto Y
	}
	k = i(u(base.I32_ctz(cW^cV))>>3) + cU
h:
	if Z+k != T {
		dc = k
		goto aa
	}
	aB = g + k
	c0 = l2 + -3
	if u(aB) < u(c0) {
		goto ab
	}
	ab = e
	F = aB
ac:
	if u(l2+-1) <= u(F) {
		bb = ab
		G = F
		goto i
	}
	dW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	dX = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dW != dX {
		bb = ab
		G = F
		goto i
	}
	da = 2
	bb = ab + da
	G = F + da
i:
	if u(l2) <= u(G) {
		db = G
		goto ad
	}
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	db = G + base.B2i32(dY == dZ)
ad:
	bc = db - aB
j:
	dc = bc + k
aa:
	aC = dc + 4
	if u(aC) <= u(az) {
		aD = az
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + 3 - cO
	if l1+aC == l2 {
		aE = aC
		goto b
	}
	aD = aC
f:
	dd = cN + -1
	if dd != 0 {
		a8 = a8 + 4
		cN = dd
		az = aD
		goto U
	}
	aE = aD
b:
	m.G0 = ad + 256
	return aE
u:
	bf = c - be
	goto v
w:
	bh = ae
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = base.I32_wrap_i64(j(v(dh^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64)))
	goto E
z:
	if 4294967199 < u(L) {
		aK = af
		aL = ag
		goto ae
	}
	ai = 0
af:
	bi = L + ai
	bj = 2
	bk = ah + bi&7<<(uint(bj)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ai)), 0, 8)))
	d2 = *J(p.Add(a, v(u(l0))+80))
	d3 = j(v(d1*-3523014627271114752^d2) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bk))) = u(d3)
	bm = i(u(bl)>>(uint(bj)%32)) & 1073741760
	aI = af + bm
	bn = 63
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bo&bn == 1 {
		goto ag
	}
	bp = 0
ah:
	aJ = bp + (bo+-1)&63
	*B(p.Add(a, u(aI))) = b(aJ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 1))) = b(bl)
	bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+bm<<(uint(bq)%32)+aJ<<(uint(bq)%32))), 0, 4))) = bi
	br = ai + 1
	if br != 96 {
		ai = br
		goto af
	}
	dq = *I(p.Add(a, v(u(l0))+40))
	dr = *I(p.Add(a, v(u(l0))+92))
	aK = dq
	aL = dr
ae:
	l = c + -32
	bs = 1
	bt = l1 + bs
	bu = d + l
	bv = bt - bu + bs
	bw = 8
	if u(bv) < u(bw) {
		goto ai
	}
	bx = bw
aj:
	if u(bt) < u(bu) {
		goto ak
	}
	aM = bx
al:
	if u(l+aM) <= u(l) {
		ak = l
		aN = aK
		aO = aL
		goto c
	}
	ds = *I(p.Add(a, v(u(l0))+36))
	d4 = *J(p.Add(a, v(u(l0))+80))
	aj = l
	by = aM
am:
	d5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 8)))
	d6 = j(v(d5*-3523014627271114752^d4) >> (uint(base.I64_extend_i32_u(56-ds)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ah+aj&7<<2)), 0, 4))) = u(d6)
	bz = by + -1
	if bz != 0 {
		aj = aj + 1
		by = bz
		goto am
	}
	ak = l
	aN = aK
	aO = aL
	goto c
ag:
	bp = bn
	goto ah
ai:
	bx = bv
	goto aj
ak:
	aM = 0
	goto al
C:
	bG = bE
	goto D
F:
	bK = aF
	goto G
H:
	bL = i(1) << (uint(ae+-6) % 32)
	goto I
K:
	ac = base.I64_rotr(bd^-1, base.I64_extend_i32_u(am))
	P = 0
	an = bN
an:
	bT = base.I32_wrap_i64(ac)
	if bT != 0 {
		goto ao
	}
	bU = base.I32_ctz(base.I32_wrap_i64(j(v(ac)>>32))) ^ 32
ap:
	bV = (bU + am) & 63
	if bV == 0 {
		ao = P
		Q = an
		goto aq
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bS+bV<<2)), 0, 4)))
	if u(bW) < u(bK) {
		R = P
		ap = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+P<<2)), 0, 4))) = bW
	ao = P + 1
	Q = an + -1
aq:
	dk = (ac + -1) & ac
	if dk == 0 {
		R = ao
		ap = Q
		goto a
	}
	if Q != 0 {
		ac = dk
		P = ao
		an = Q
		goto an
	}
	R = ao
	ap = Q
	goto a
ao:
	bU = base.I32_ctz(bT)
	goto ap
L:
	bY = bX
	goto M
N:
	b0 = -3
	b1 = 4
	b2 = 3
	b3 = l2 + b0
	aT = 0
	n = b2
ar:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aT<<2)), 0, 4)))
	aV = d + aU
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aV+n+-3)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b0+n)), 0, 4)))
	if dy != dz {
		ar = n
		goto k
	}
	if u(l1) < u(b3) {
		goto as
	}
	o = l1
	S = aV
at:
	if u(l2+-1) <= u(o) {
		q = o
		aX = S
		goto l
	}
	dA = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	dB = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dA != dB {
		q = o
		aX = S
		goto l
	}
	ca = 2
	q = o + ca
	aX = S + ca
l:
	if u(l2) <= u(q) {
		cb = q
		goto au
	}
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cb = q + base.B2i32(dC == dD)
au:
	r = cb - l1
m:
	if u(r) <= u(n) {
		ar = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b2 - aU
	if l1+r == l2 {
		as = r
		goto d
	}
	ar = r
k:
	cc = aT + 1
	if cc != R {
		aT = cc
		n = ar
		goto ar
	}
	as = ar
	goto d
as:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	b5 = *I(p.Add(a, u(l1)))
	if b4 != b5 {
		goto av
	}
	aq = 0
aw:
	b6 = d + b1 + aU + aq
	aW = l1 + b1 + aq
	if u(b3) <= u(aW) {
		o = aW
		S = b6
		goto at
	}
	b7 = aq + 4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if b8 == b9 {
		aq = b7
		goto aw
	}
	r = i(u(base.I32_ctz(b9^b8))>>3) + b7
	goto m
av:
	r = i(u(base.I32_ctz(b5^b4)) >> 3)
	goto m
e:
	aE = de
	goto b
P:
	f = l1 + 4
	aZ = 3
	if u(at) < u(aZ) {
		goto ax
	}
	a0 = aZ
ay:
	a1 = cd
	V = as
	ci = a0
az:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		de = V
		goto e
	}
	a3 = aY + a2
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dH = *I(p.Add(a, u(l1)))
	if dG != dH {
		ax = V
		goto n
	}
	W = a3 + 4
	cj = f + (T - W)
	if u(cj) < u(l2) {
		goto aA
	}
	au = l2
aB:
	ck = au + -3
	if u(ck) <= u(f) {
		X = W
		t = f
		goto o
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cl != cm {
		goto aC
	}
	df = 8
	s = 0
aD:
	cn = l1 + df + s
	if u(ck) <= u(cn) {
		goto aE
	}
	co = s + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a3+df+s)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		s = co
		goto aD
	}
	h = i(u(base.I32_ctz(cq^cp))>>3) + co
p:
	if W+h != T {
		cG = h
		goto aF
	}
	av = f + h
	cu = l2 + -3
	if u(av) < u(cu) {
		goto aG
	}
	Y = e
	y = av
aH:
	if u(l2+-1) <= u(y) {
		a5 = Y
		z = y
		goto q
	}
	dM = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dN = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dM != dN {
		a5 = Y
		z = y
		goto q
	}
	cE = 2
	a5 = Y + cE
	z = y + cE
q:
	if u(l2) <= u(z) {
		cF = z
		goto aI
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cF = z + base.B2i32(dO == dP)
aI:
	a6 = cF - av
r:
	cG = a6 + h
aF:
	aw = cG + 4
	if u(aw) <= u(V) {
		ax = V
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + aZ - a2
	if l1+aw == l2 {
		aE = aw
		goto b
	}
	ax = aw
n:
	cH = ci + -1
	if cH != 0 {
		a1 = a1 + 4
		V = ax
		ci = cH
		goto az
	}
	cI = a0
	a7 = ax
	goto Q
ax:
	a0 = at
	goto ay
aC:
	h = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto p
o:
	if u(au+-1) <= u(t) {
		a4 = X
		w = t
		goto s
	}
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dI != dJ {
		a4 = X
		w = t
		goto s
	}
	cs = 2
	a4 = X + cs
	w = t + cs
s:
	if u(au) <= u(w) {
		ct = w
		goto aJ
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ct = w + base.B2i32(dK == dL)
aJ:
	h = ct - f
	goto p
aA:
	au = cj
	goto aB
aE:
	cr = 4
	X = W + s + cr
	t = f + s + cr
	goto o
aK:
	a6 = i(u(base.I32_ctz(cw^cv)) >> 3)
	goto r
aG:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if cv != cw {
		goto aK
	}
	cx = 4
	cy = f + h
	x = 0
aL:
	cz = cy + cx + x
	if u(cu) <= u(cz) {
		goto aM
	}
	cA = x + 4
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e+cx+x)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cB == cC {
		x = cA
		goto aL
	}
	a6 = i(u(base.I32_ctz(cC^cB))>>3) + cA
	goto r
aM:
	cD = 4
	Y = e + x + cD
	y = cy + x + cD
	goto aH
R:
	ay = cJ
	goto S
X:
	k = i(u(base.I32_ctz(cS^cR)) >> 3)
	goto h
g:
	if u(aA+-1) <= u(C) {
		ba = aa
		D = C
		goto t
	}
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dS != dT {
		ba = aa
		D = C
		goto t
	}
	cY = 2
	ba = aa + cY
	D = C + cY
t:
	if u(aA) <= u(D) {
		cZ = D
		goto aN
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cZ = D + base.B2i32(dU == dV)
aN:
	k = cZ - g
	goto h
V:
	aA = cP
	goto W
Z:
	cX = 4
	aa = Z + A + cX
	C = g + A + cX
	goto g
aO:
	bc = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto j
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if c1 != c2 {
		goto aO
	}
	c3 = 4
	c4 = g + k
	E = 0
aP:
	c5 = c4 + c3 + E
	if u(c0) <= u(c5) {
		goto aQ
	}
	c6 = E + 4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c3+E)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c7 == c8 {
		E = c6
		goto aP
	}
	bc = i(u(base.I32_ctz(c8^c7))>>3) + c6
	goto j
aQ:
	c9 = 4
	ab = e + E + c9
	F = c4 + E + c9
	goto ac
}
func Fn65880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dh, ad, d, c, di, be, aF, bf, dj, ae, aG, K, dk, bg, bh, aH i
	var af, ag, dl, ah, L, ai, bi, bj, bk, bl, aI, bm, bn, bo, aJ, bp i
	var bq, dm, dn, aK, aL, l, br, bs, bt, bu, bv, bw, aM, do, aj, bx i
	var by, ak, aN, aO, dp, dq, N, bz, bA, bB, aP, bC, bD, bE, aQ, bF i
	var bG, bH, dr, O, bI, bJ, e, bK, ds, bL, al, am, aR, bM, dt, bN i
	var bO, aS, bP, bQ, P, an, bR, bS, bT, ao, Q, R, ap, bU, bV, aT i
	var bW, bX, bY, bZ, b0, aU, n, aV, aW, du, dv, b1, b2, aq, b3, aX i
	var b4, b5, b6, o, S, dw, dx, b7, q, aY, dy, dz, b8, r, ar, b9 i
	var as, dA, ca, T, aZ, cb, cc, cd, ce, dB, at, f, a0, a1, a2, V i
	var cf, a3, a4, dC, dD, W, cg, au, ch, ci, cj, s, ck, cl, cm, cn i
	var co, X, t, dE, dF, cp, a5, w, dG, dH, cq, h, av, cr, cs, ct i
	var cu, cv, x, cw, cx, cy, cz, cA, Y, y, dI, dJ, cB, a6, z, dK i
	var dL, cC, a7, cD, aw, ax, cE, cF, a8, cG, cH, ay, cI, cJ, g, dM i
	var a9, cK, az, cL, ba, dN, Z, cM, aA, cN, cO, cP, A, cQ, cR, cS i
	var cT, cU, aa, C, dO, dP, cV, bb, D, dQ, dR, cW, k, aB, cX, cY i
	var cZ, c0, c1, E, c2, c3, c4, c5, c6, ab, F, dS, dT, c7, bc, G i
	var dU, dV, c8, bd, c9, aC, aD, da, db, aE, dc, dd i
	var dW, de, df, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, ac, dg j
	dh = m.G0
	ad = dh - 256
	m.G0 = ad
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	be = i(1) << (uint(di) % 32)
	aF = *I(p.Add(a, v(u(l0))+16))
	if u(be) < u(c-aF) {
		goto u
	}
	bf = aF
v:
	dj = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 5
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	de = dW * -3523014627193847808
	K = *I(p.Add(a, v(u(l0))+180))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bg = *I(p.Add(a, v(u(l0))+12))
	if u(ae) < u(aG) {
		goto w
	}
	bh = aG
x:
	df = *J(p.Add(a, v(u(l0))+80))
	aH = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, v(u(l0))+40))
	ag = *I(p.Add(a, v(u(l0))+92))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dl != 0 {
		goto y
	}
	ah = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	ak = L
	aN = af
	aO = ag
c:
	if u(c) <= u(ak) {
		goto A
	}
	dp = *I(p.Add(a, v(u(l0))+4))
	dq = *I(p.Add(a, v(u(l0))+36))
	N = ak
B:
	bz = ah + N&7<<2
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(dp+8+N)), 0, 8)))
	d4 = *J(p.Add(a, v(u(l0))+80))
	d5 = j(v(d3*-3523014627193847808^d4) >> (uint(base.I64_extend_i32_u(56-dq)) % 64))
	*U(p.Add(a, u(bz))) = u(d5)
	bB = i(u(bA)>>3) & 536870880
	aP = aN + bB
	bC = 31
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bD&bC == 1 {
		goto C
	}
	bE = 0
D:
	aQ = bE + (bD+-1)&31
	*B(p.Add(a, u(aP))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(bA)
	bF = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+bB<<(uint(bF)%32)+aQ<<(uint(bF)%32))), 0, 4))) = N
	bG = N + 1
	if u(bG) < u(c) {
		N = bG
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bH = ah + c&7<<2
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	d7 = j(v(d6*-3523014627193847808^df) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bH))) = u(d7)
	O = dr
E:
	if dj != 0 {
		goto F
	}
	bI = bf
G:
	if u(aG) < u(ae) {
		goto H
	}
	bJ = 0
I:
	e = d + bg
	bK = i(1) << (uint(bh) % 32)
	ds = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = ds + O
	bL = i(u(O)>>3) & 536870880
	al = af + bL
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aR = 36
	bM = 0
J:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(al+aR+-8)), 0, 4)))
	bN = dt ^ O&255*16843009
	bO = -2139062144
	aS = bM<<4 | i(u((bN|bO+-16843009|bN)&bO*2113665)>>28)
	bP = aR + -4
	if 7 < u(bP) {
		aR = bP
		bM = aS
		goto J
	}
	bQ = ag + bL<<2
	if aS != -1 {
		goto K
	}
	R = 0
	ap = bK
a:
	bU = 31
	if am&bU == 1 {
		goto L
	}
	bV = 0
M:
	aT = bV + (am+-1)&31
	*B(p.Add(a, u(al))) = b(aT)
	*B(p.Add(a, base.MemoryEA(m, v(u(al+aT)), 0, 1))) = b(O)
	bW = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bW + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ+aT<<2)), 0, 4))) = bW
	if R != 0 {
		goto N
	}
	as = 3
d:
	dA = *I(p.Add(a, v(u(K))+92))
	ca = dA + base.I32_wrap_i64(j(v(de)>>(uint(base.I64_extend_i32_u(66-dk))%64)))<<2<<2
	T = *I(p.Add(a, u(K)))
	aZ = *I(p.Add(a, v(u(K))+4))
	cb = 0
O:
	cc = cb + 4
	if cc != 12 {
		cb = cc
		goto O
	}
	cd = T - (bg + aZ)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	dB = *I(p.Add(a, v(u(K))+100))
	at = ap + bJ
	if at != 0 {
		goto P
	}
	cF = 0
	a8 = as
Q:
	cG = at - cF
	cH = ce & 255
	if u(cG) < u(cH) {
		goto R
	}
	ay = cH
S:
	if ay == 0 {
		db = a8
		goto e
	}
	cI = ay
T:
	cJ = cI + -1
	if cJ != 0 {
		cI = cJ
		goto T
	}
	g = l1 + 4
	dM = *I(p.Add(a, u(l1)))
	a9 = dB + i(u(ce)>>8)<<2
	cK = ay
	az = a8
U:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	ba = aZ + cL
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if dN != dM {
		aD = az
		goto f
	}
	Z = ba + 4
	cM = g + (T - Z)
	if u(cM) < u(l2) {
		goto V
	}
	aA = l2
W:
	cN = aA + -3
	if u(cN) <= u(g) {
		aa = Z
		C = g
		goto g
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cO != cP {
		goto X
	}
	dd = 8
	A = 0
Y:
	cQ = l1 + dd + A
	if u(cN) <= u(cQ) {
		goto Z
	}
	cR = A + 4
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ba+dd+A)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	if cS == cT {
		A = cR
		goto Y
	}
	k = i(u(base.I32_ctz(cT^cS))>>3) + cR
h:
	if Z+k != T {
		c9 = k
		goto aa
	}
	aB = g + k
	cX = l2 + -3
	if u(aB) < u(cX) {
		goto ab
	}
	ab = e
	F = aB
ac:
	if u(l2+-1) <= u(F) {
		bc = ab
		G = F
		goto i
	}
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dS != dT {
		bc = ab
		G = F
		goto i
	}
	c7 = 2
	bc = ab + c7
	G = F + c7
i:
	if u(l2) <= u(G) {
		c8 = G
		goto ad
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	c8 = G + base.B2i32(dU == dV)
ad:
	bd = c8 - aB
j:
	c9 = bd + k
aa:
	aC = c9 + 4
	if u(aC) <= u(az) {
		aD = az
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cd + 3 - cL
	if l1+aC == l2 {
		aE = aC
		goto b
	}
	aD = aC
f:
	da = cK + -1
	if da != 0 {
		a9 = a9 + 4
		cK = da
		az = aD
		goto U
	}
	aE = aD
b:
	m.G0 = ad + 256
	return aE
u:
	bf = c - be
	goto v
w:
	bh = ae
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = base.I32_wrap_i64(j(v(de^df) >> (uint(base.I64_extend_i32_u(56-aH)) % 64)))
	goto E
z:
	if 4294967199 < u(L) {
		aK = af
		aL = ag
		goto ae
	}
	ai = 0
af:
	bi = L + ai
	bj = ah + bi&7<<2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ai)), 0, 8)))
	dY = *J(p.Add(a, v(u(l0))+80))
	dZ = j(v(dX*-3523014627193847808^dY) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bj))) = u(dZ)
	bl = i(u(bk)>>3) & 536870880
	aI = af + bl
	bm = 31
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bn&bm == 1 {
		goto ag
	}
	bo = 0
ah:
	aJ = bo + (bn+-1)&31
	*B(p.Add(a, u(aI))) = b(aJ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 1))) = b(bk)
	bp = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+bl<<(uint(bp)%32)+aJ<<(uint(bp)%32))), 0, 4))) = bi
	bq = ai + 1
	if bq != 96 {
		ai = bq
		goto af
	}
	dm = *I(p.Add(a, v(u(l0))+40))
	dn = *I(p.Add(a, v(u(l0))+92))
	aK = dm
	aL = dn
ae:
	l = c + -32
	br = 1
	bs = l1 + br
	bt = d + l
	bu = bs - bt + br
	bv = 8
	if u(bu) < u(bv) {
		goto ai
	}
	bw = bv
aj:
	if u(bs) < u(bt) {
		goto ak
	}
	aM = bw
al:
	if u(l+aM) <= u(l) {
		ak = l
		aN = aK
		aO = aL
		goto c
	}
	do = *I(p.Add(a, v(u(l0))+36))
	d0 = *J(p.Add(a, v(u(l0))+80))
	aj = l
	bx = aM
am:
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 8)))
	d2 = j(v(d1*-3523014627193847808^d0) >> (uint(base.I64_extend_i32_u(56-do)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ah+aj&7<<2)), 0, 4))) = u(d2)
	by = bx + -1
	if by != 0 {
		aj = aj + 1
		bx = by
		goto am
	}
	ak = l
	aN = aK
	aO = aL
	goto c
ag:
	bo = bm
	goto ah
ai:
	bw = bu
	goto aj
ak:
	aM = 0
	goto al
C:
	bE = bC
	goto D
F:
	bI = aF
	goto G
H:
	bJ = i(1) << (uint(ae+-5) % 32)
	goto I
K:
	ac = base.I64_extend_i32_u(base.I32_rotr(aS^-1, am))
	P = 0
	an = bK
an:
	if ac == 0 {
		goto ao
	}
	bR = base.I32_ctz(base.I32_wrap_i64(ac))
ap:
	bS = (bR + am) & 31
	if bS == 0 {
		ao = P
		Q = an
		goto aq
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+bS<<2)), 0, 4)))
	if u(bT) < u(bI) {
		R = P
		ap = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+P<<2)), 0, 4))) = bT
	ao = P + 1
	Q = an + -1
aq:
	dg = (ac + -1) & ac
	if dg == 0 {
		R = ao
		ap = Q
		goto a
	}
	if Q != 0 {
		ac = dg
		P = ao
		an = Q
		goto an
	}
	R = ao
	ap = Q
	goto a
ao:
	bR = 0
	goto ap
L:
	bV = bU
	goto M
N:
	bX = -3
	bY = 4
	bZ = 3
	b0 = l2 + bX
	aU = 0
	n = bZ
ar:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aU<<2)), 0, 4)))
	aW = d + aV
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aW+n+-3)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bX+n)), 0, 4)))
	if du != dv {
		ar = n
		goto k
	}
	if u(l1) < u(b0) {
		goto as
	}
	o = l1
	S = aW
at:
	if u(l2+-1) <= u(o) {
		q = o
		aY = S
		goto l
	}
	dw = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	dx = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dw != dx {
		q = o
		aY = S
		goto l
	}
	b7 = 2
	q = o + b7
	aY = S + b7
l:
	if u(l2) <= u(q) {
		b8 = q
		goto au
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	b8 = q + base.B2i32(dy == dz)
au:
	r = b8 - l1
m:
	if u(r) <= u(n) {
		ar = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bZ - aV
	if l1+r == l2 {
		as = r
		goto d
	}
	ar = r
k:
	b9 = aU + 1
	if b9 != R {
		aU = b9
		n = ar
		goto ar
	}
	as = ar
	goto d
as:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	b2 = *I(p.Add(a, u(l1)))
	if b1 != b2 {
		goto av
	}
	aq = 0
aw:
	b3 = d + bY + aV + aq
	aX = l1 + bY + aq
	if u(b0) <= u(aX) {
		o = aX
		S = b3
		goto at
	}
	b4 = aq + 4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if b5 == b6 {
		aq = b4
		goto aw
	}
	r = i(u(base.I32_ctz(b6^b5))>>3) + b4
	goto m
av:
	r = i(u(base.I32_ctz(b2^b1)) >> 3)
	goto m
e:
	aE = db
	goto b
P:
	f = l1 + 4
	a0 = 3
	if u(at) < u(a0) {
		goto ax
	}
	a1 = a0
ay:
	a2 = ca
	V = as
	cf = a1
az:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if a3 == 0 {
		db = V
		goto e
	}
	a4 = aZ + a3
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	dD = *I(p.Add(a, u(l1)))
	if dC != dD {
		ax = V
		goto n
	}
	W = a4 + 4
	cg = f + (T - W)
	if u(cg) < u(l2) {
		goto aA
	}
	au = l2
aB:
	ch = au + -3
	if u(ch) <= u(f) {
		X = W
		t = f
		goto o
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ci != cj {
		goto aC
	}
	dc = 8
	s = 0
aD:
	ck = l1 + dc + s
	if u(ch) <= u(ck) {
		goto aE
	}
	cl = s + 4
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(a4+dc+s)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	if cm == cn {
		s = cl
		goto aD
	}
	h = i(u(base.I32_ctz(cn^cm))>>3) + cl
p:
	if W+h != T {
		cD = h
		goto aF
	}
	av = f + h
	cr = l2 + -3
	if u(av) < u(cr) {
		goto aG
	}
	Y = e
	y = av
aH:
	if u(l2+-1) <= u(y) {
		a6 = Y
		z = y
		goto q
	}
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dI != dJ {
		a6 = Y
		z = y
		goto q
	}
	cB = 2
	a6 = Y + cB
	z = y + cB
q:
	if u(l2) <= u(z) {
		cC = z
		goto aI
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cC = z + base.B2i32(dK == dL)
aI:
	a7 = cC - av
r:
	cD = a7 + h
aF:
	aw = cD + 4
	if u(aw) <= u(V) {
		ax = V
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cd + a0 - a3
	if l1+aw == l2 {
		aE = aw
		goto b
	}
	ax = aw
n:
	cE = cf + -1
	if cE != 0 {
		a2 = a2 + 4
		V = ax
		cf = cE
		goto az
	}
	cF = a1
	a8 = ax
	goto Q
ax:
	a1 = at
	goto ay
aC:
	h = i(u(base.I32_ctz(cj^ci)) >> 3)
	goto p
o:
	if u(au+-1) <= u(t) {
		a5 = X
		w = t
		goto s
	}
	dE = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dF = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dE != dF {
		a5 = X
		w = t
		goto s
	}
	cp = 2
	a5 = X + cp
	w = t + cp
s:
	if u(au) <= u(w) {
		cq = w
		goto aJ
	}
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cq = w + base.B2i32(dG == dH)
aJ:
	h = cq - f
	goto p
aA:
	au = cg
	goto aB
aE:
	co = 4
	X = W + s + co
	t = f + s + co
	goto o
aK:
	a7 = i(u(base.I32_ctz(ct^cs)) >> 3)
	goto r
aG:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if cs != ct {
		goto aK
	}
	cu = 4
	cv = f + h
	x = 0
aL:
	cw = cv + cu + x
	if u(cr) <= u(cw) {
		goto aM
	}
	cx = x + 4
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(e+cu+x)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	if cy == cz {
		x = cx
		goto aL
	}
	a7 = i(u(base.I32_ctz(cz^cy))>>3) + cx
	goto r
aM:
	cA = 4
	Y = e + x + cA
	y = cv + x + cA
	goto aH
R:
	ay = cG
	goto S
X:
	k = i(u(base.I32_ctz(cP^cO)) >> 3)
	goto h
g:
	if u(aA+-1) <= u(C) {
		bb = aa
		D = C
		goto t
	}
	dO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dO != dP {
		bb = aa
		D = C
		goto t
	}
	cV = 2
	bb = aa + cV
	D = C + cV
t:
	if u(aA) <= u(D) {
		cW = D
		goto aN
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cW = D + base.B2i32(dQ == dR)
aN:
	k = cW - g
	goto h
V:
	aA = cM
	goto W
Z:
	cU = 4
	aa = Z + A + cU
	C = g + A + cU
	goto g
aO:
	bd = i(u(base.I32_ctz(cZ^cY)) >> 3)
	goto j
ab:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if cY != cZ {
		goto aO
	}
	c0 = 4
	c1 = g + k
	E = 0
aP:
	c2 = c1 + c0 + E
	if u(cX) <= u(c2) {
		goto aQ
	}
	c3 = E + 4
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c0+E)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	if c4 == c5 {
		E = c3
		goto aP
	}
	bd = i(u(base.I32_ctz(c5^c4))>>3) + c3
	goto j
aQ:
	c6 = 4
	ab = e + E + c6
	F = c1 + E + c6
	goto ac
}
func Fn65881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, ad, d, c, dm, be, aF, bf, dn, ae, aG, K, do, bg, bh, aH i
	var af, ag, dp, ah, L, ai, bi, bj, bk, bl, bm, aI, bn, bo, bp, aJ i
	var bq, br, dq, dr, aK, aL, l, bs, bt, bu, bv, bw, bx, aM, ds, aj i
	var by, bz, ak, aN, aO, dt, du, N, bA, bB, bC, bD, aP, bE, bF, bG i
	var aQ, bH, bI, bJ, dv, O, bK, bL, bM, e, bN, dw, bO, al, am, aR i
	var dx, bP, bQ, bR, bS, P, an, bT, bU, bV, bW, ao, Q, R, ap, bX i
	var bY, aS, bZ, b0, b1, b2, b3, aT, n, aU, aV, dy, dz, b4, b5, aq i
	var b6, aW, b7, b8, b9, o, S, dA, dB, ca, q, aX, dC, dD, cb, r i
	var ar, cc, as, dE, cd, T, aY, ce, cf, cg, ch, dF, at, f, aZ, a0 i
	var a1, V, ci, a2, a3, dG, dH, W, cj, au, ck, cl, cm, s, cn, co i
	var cp, cq, cr, X, t, dI, dJ, cs, a4, w, dK, dL, ct, h, av, cu i
	var cv, cw, cx, cy, x, cz, cA, cB, cC, cD, Y, y, dM, dN, cE, a5 i
	var z, dO, dP, cF, a6, cG, aw, ax, cH, cI, a7, cJ, cK, ay, cL, cM i
	var g, dQ, a8, cN, az, cO, a9, dR, Z, cP, aA, cQ, cR, cS, A, cT i
	var cU, cV, cW, cX, aa, C, dS, dT, cY, ba, D, dU, dV, cZ, k, aB i
	var c0, c1, c2, c3, c4, E, c5, c6, c7, c8, c9, ab, F, dW, dX, da i
	var bb, G, dY, dZ, db, bc, dc, aC, aD, dd, de, aE, df, dg i
	var d0, dh, di, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, dj, bd j
	var ac, dk j
	dl = m.G0
	ad = dl - 256
	m.G0 = ad
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	be = i(1) << (uint(dm) % 32)
	aF = *I(p.Add(a, v(u(l0))+16))
	if u(be) < u(c-aF) {
		goto u
	}
	bf = aF
v:
	dn = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 6
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	dh = d0 * -3523014627193847808
	K = *I(p.Add(a, v(u(l0))+180))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bg = *I(p.Add(a, v(u(l0))+12))
	if u(ae) < u(aG) {
		goto w
	}
	bh = aG
x:
	di = *J(p.Add(a, v(u(l0))+80))
	aH = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, v(u(l0))+40))
	ag = *I(p.Add(a, v(u(l0))+92))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dp != 0 {
		goto y
	}
	ah = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	ak = L
	aN = af
	aO = ag
c:
	if u(c) <= u(ak) {
		goto A
	}
	dt = *I(p.Add(a, v(u(l0))+4))
	du = *I(p.Add(a, v(u(l0))+36))
	N = ak
B:
	bA = 2
	bB = ah + N&7<<(uint(bA)%32)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(dt+8+N)), 0, 8)))
	d8 = *J(p.Add(a, v(u(l0))+80))
	d9 = j(v(d7*-3523014627193847808^d8) >> (uint(base.I64_extend_i32_u(56-du)) % 64))
	*U(p.Add(a, u(bB))) = u(d9)
	bD = i(u(bC)>>(uint(bA)%32)) & 1073741760
	aP = aN + bD
	bE = 63
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if bF&bE == 1 {
		goto C
	}
	bG = 0
D:
	aQ = bG + (bF+-1)&63
	*B(p.Add(a, u(aP))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(bC)
	bH = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+bD<<(uint(bH)%32)+aQ<<(uint(bH)%32))), 0, 4))) = N
	bI = N + 1
	if u(bI) < u(c) {
		N = bI
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bJ = ah + c&7<<2
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	eb = j(v(ea*-3523014627193847808^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bJ))) = u(eb)
	O = dv
E:
	if dn != 0 {
		goto F
	}
	bK = bf
G:
	if u(aG) < u(ae) {
		goto H
	}
	bL = 0
I:
	bM = 2
	e = d + bg
	bN = i(1) << (uint(bh) % 32)
	dw = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dw + O
	bO = i(u(O)>>(uint(bM)%32)) & 1073741760
	al = af + bO
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aR = 68
	dj = 0
J:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(al+aR+-8)), 0, 4)))
	bP = dx ^ O&255*16843009
	bQ = -2139062144
	bd = dj<<4 | base.I64_extend_i32_u(i(u((bP|bQ+-16843009|bP)&bQ*2113665)>>28))
	bR = aR + -4
	if 7 < u(bR) {
		aR = bR
		dj = bd
		goto J
	}
	bS = ag + bO<<2
	if bd != -1 {
		goto K
	}
	R = 0
	ap = bN
a:
	bX = 63
	if am&bX == 1 {
		goto L
	}
	bY = 0
M:
	aS = bY + (am+-1)&63
	*B(p.Add(a, u(al))) = b(aS)
	*B(p.Add(a, base.MemoryEA(m, v(u(al+aS)), 0, 1))) = b(O)
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+aS<<2)), 0, 4))) = bZ
	if R != 0 {
		goto N
	}
	as = 3
d:
	dE = *I(p.Add(a, v(u(K))+92))
	cd = dE + base.I32_wrap_i64(j(v(dh)>>(uint(base.I64_extend_i32_u(66-do))%64)))<<(uint(bM)%32)<<2
	T = *I(p.Add(a, u(K)))
	aY = *I(p.Add(a, v(u(K))+4))
	ce = 0
O:
	cf = ce + 4
	if cf != 12 {
		ce = cf
		goto O
	}
	cg = T - (bg + aY)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	dF = *I(p.Add(a, v(u(K))+100))
	at = ap + bL
	if at != 0 {
		goto P
	}
	cI = 0
	a7 = as
Q:
	cJ = at - cI
	cK = ch & 255
	if u(cJ) < u(cK) {
		goto R
	}
	ay = cK
S:
	if ay == 0 {
		de = a7
		goto e
	}
	cL = ay
T:
	cM = cL + -1
	if cM != 0 {
		cL = cM
		goto T
	}
	g = l1 + 4
	dQ = *I(p.Add(a, u(l1)))
	a8 = dF + i(u(ch)>>8)<<2
	cN = ay
	az = a7
U:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = aY + cO
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if dR != dQ {
		aD = az
		goto f
	}
	Z = a9 + 4
	cP = g + (T - Z)
	if u(cP) < u(l2) {
		goto V
	}
	aA = l2
W:
	cQ = aA + -3
	if u(cQ) <= u(g) {
		aa = Z
		C = g
		goto g
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cR != cS {
		goto X
	}
	dg = 8
	A = 0
Y:
	cT = l1 + dg + A
	if u(cQ) <= u(cT) {
		goto Z
	}
	cU = A + 4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a9+dg+A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if cV == cW {
		A = cU
		goto Y
	}
	k = i(u(base.I32_ctz(cW^cV))>>3) + cU
h:
	if Z+k != T {
		dc = k
		goto aa
	}
	aB = g + k
	c0 = l2 + -3
	if u(aB) < u(c0) {
		goto ab
	}
	ab = e
	F = aB
ac:
	if u(l2+-1) <= u(F) {
		bb = ab
		G = F
		goto i
	}
	dW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	dX = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dW != dX {
		bb = ab
		G = F
		goto i
	}
	da = 2
	bb = ab + da
	G = F + da
i:
	if u(l2) <= u(G) {
		db = G
		goto ad
	}
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	db = G + base.B2i32(dY == dZ)
ad:
	bc = db - aB
j:
	dc = bc + k
aa:
	aC = dc + 4
	if u(aC) <= u(az) {
		aD = az
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + 3 - cO
	if l1+aC == l2 {
		aE = aC
		goto b
	}
	aD = aC
f:
	dd = cN + -1
	if dd != 0 {
		a8 = a8 + 4
		cN = dd
		az = aD
		goto U
	}
	aE = aD
b:
	m.G0 = ad + 256
	return aE
u:
	bf = c - be
	goto v
w:
	bh = ae
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = base.I32_wrap_i64(j(v(dh^di) >> (uint(base.I64_extend_i32_u(56-aH)) % 64)))
	goto E
z:
	if 4294967199 < u(L) {
		aK = af
		aL = ag
		goto ae
	}
	ai = 0
af:
	bi = L + ai
	bj = 2
	bk = ah + bi&7<<(uint(bj)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ai)), 0, 8)))
	d2 = *J(p.Add(a, v(u(l0))+80))
	d3 = j(v(d1*-3523014627193847808^d2) >> (uint(base.I64_extend_i32_u(56-aH)) % 64))
	*U(p.Add(a, u(bk))) = u(d3)
	bm = i(u(bl)>>(uint(bj)%32)) & 1073741760
	aI = af + bm
	bn = 63
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bo&bn == 1 {
		goto ag
	}
	bp = 0
ah:
	aJ = bp + (bo+-1)&63
	*B(p.Add(a, u(aI))) = b(aJ)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 1))) = b(bl)
	bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+bm<<(uint(bq)%32)+aJ<<(uint(bq)%32))), 0, 4))) = bi
	br = ai + 1
	if br != 96 {
		ai = br
		goto af
	}
	dq = *I(p.Add(a, v(u(l0))+40))
	dr = *I(p.Add(a, v(u(l0))+92))
	aK = dq
	aL = dr
ae:
	l = c + -32
	bs = 1
	bt = l1 + bs
	bu = d + l
	bv = bt - bu + bs
	bw = 8
	if u(bv) < u(bw) {
		goto ai
	}
	bx = bw
aj:
	if u(bt) < u(bu) {
		goto ak
	}
	aM = bx
al:
	if u(l+aM) <= u(l) {
		ak = l
		aN = aK
		aO = aL
		goto c
	}
	ds = *I(p.Add(a, v(u(l0))+36))
	d4 = *J(p.Add(a, v(u(l0))+80))
	aj = l
	by = aM
am:
	d5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 8)))
	d6 = j(v(d5*-3523014627193847808^d4) >> (uint(base.I64_extend_i32_u(56-ds)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ah+aj&7<<2)), 0, 4))) = u(d6)
	bz = by + -1
	if bz != 0 {
		aj = aj + 1
		by = bz
		goto am
	}
	ak = l
	aN = aK
	aO = aL
	goto c
ag:
	bp = bn
	goto ah
ai:
	bx = bv
	goto aj
ak:
	aM = 0
	goto al
C:
	bG = bE
	goto D
F:
	bK = aF
	goto G
H:
	bL = i(1) << (uint(ae+-6) % 32)
	goto I
K:
	ac = base.I64_rotr(bd^-1, base.I64_extend_i32_u(am))
	P = 0
	an = bN
an:
	bT = base.I32_wrap_i64(ac)
	if bT != 0 {
		goto ao
	}
	bU = base.I32_ctz(base.I32_wrap_i64(j(v(ac)>>32))) ^ 32
ap:
	bV = (bU + am) & 63
	if bV == 0 {
		ao = P
		Q = an
		goto aq
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bS+bV<<2)), 0, 4)))
	if u(bW) < u(bK) {
		R = P
		ap = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+P<<2)), 0, 4))) = bW
	ao = P + 1
	Q = an + -1
aq:
	dk = (ac + -1) & ac
	if dk == 0 {
		R = ao
		ap = Q
		goto a
	}
	if Q != 0 {
		ac = dk
		P = ao
		an = Q
		goto an
	}
	R = ao
	ap = Q
	goto a
ao:
	bU = base.I32_ctz(bT)
	goto ap
L:
	bY = bX
	goto M
N:
	b0 = -3
	b1 = 4
	b2 = 3
	b3 = l2 + b0
	aT = 0
	n = b2
ar:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ad+aT<<2)), 0, 4)))
	aV = d + aU
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aV+n+-3)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b0+n)), 0, 4)))
	if dy != dz {
		ar = n
		goto k
	}
	if u(l1) < u(b3) {
		goto as
	}
	o = l1
	S = aV
at:
	if u(l2+-1) <= u(o) {
		q = o
		aX = S
		goto l
	}
	dA = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	dB = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dA != dB {
		q = o
		aX = S
		goto l
	}
	ca = 2
	q = o + ca
	aX = S + ca
l:
	if u(l2) <= u(q) {
		cb = q
		goto au
	}
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cb = q + base.B2i32(dC == dD)
au:
	r = cb - l1
m:
	if u(r) <= u(n) {
		ar = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b2 - aU
	if l1+r == l2 {
		as = r
		goto d
	}
	ar = r
k:
	cc = aT + 1
	if cc != R {
		aT = cc
		n = ar
		goto ar
	}
	as = ar
	goto d
as:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	b5 = *I(p.Add(a, u(l1)))
	if b4 != b5 {
		goto av
	}
	aq = 0
aw:
	b6 = d + b1 + aU + aq
	aW = l1 + b1 + aq
	if u(b3) <= u(aW) {
		o = aW
		S = b6
		goto at
	}
	b7 = aq + 4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if b8 == b9 {
		aq = b7
		goto aw
	}
	r = i(u(base.I32_ctz(b9^b8))>>3) + b7
	goto m
av:
	r = i(u(base.I32_ctz(b5^b4)) >> 3)
	goto m
e:
	aE = de
	goto b
P:
	f = l1 + 4
	aZ = 3
	if u(at) < u(aZ) {
		goto ax
	}
	a0 = aZ
ay:
	a1 = cd
	V = as
	ci = a0
az:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		de = V
		goto e
	}
	a3 = aY + a2
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dH = *I(p.Add(a, u(l1)))
	if dG != dH {
		ax = V
		goto n
	}
	W = a3 + 4
	cj = f + (T - W)
	if u(cj) < u(l2) {
		goto aA
	}
	au = l2
aB:
	ck = au + -3
	if u(ck) <= u(f) {
		X = W
		t = f
		goto o
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cl != cm {
		goto aC
	}
	df = 8
	s = 0
aD:
	cn = l1 + df + s
	if u(ck) <= u(cn) {
		goto aE
	}
	co = s + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a3+df+s)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		s = co
		goto aD
	}
	h = i(u(base.I32_ctz(cq^cp))>>3) + co
p:
	if W+h != T {
		cG = h
		goto aF
	}
	av = f + h
	cu = l2 + -3
	if u(av) < u(cu) {
		goto aG
	}
	Y = e
	y = av
aH:
	if u(l2+-1) <= u(y) {
		a5 = Y
		z = y
		goto q
	}
	dM = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	dN = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dM != dN {
		a5 = Y
		z = y
		goto q
	}
	cE = 2
	a5 = Y + cE
	z = y + cE
q:
	if u(l2) <= u(z) {
		cF = z
		goto aI
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cF = z + base.B2i32(dO == dP)
aI:
	a6 = cF - av
r:
	cG = a6 + h
aF:
	aw = cG + 4
	if u(aw) <= u(V) {
		ax = V
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + aZ - a2
	if l1+aw == l2 {
		aE = aw
		goto b
	}
	ax = aw
n:
	cH = ci + -1
	if cH != 0 {
		a1 = a1 + 4
		V = ax
		ci = cH
		goto az
	}
	cI = a0
	a7 = ax
	goto Q
ax:
	a0 = at
	goto ay
aC:
	h = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto p
o:
	if u(au+-1) <= u(t) {
		a4 = X
		w = t
		goto s
	}
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dI != dJ {
		a4 = X
		w = t
		goto s
	}
	cs = 2
	a4 = X + cs
	w = t + cs
s:
	if u(au) <= u(w) {
		ct = w
		goto aJ
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ct = w + base.B2i32(dK == dL)
aJ:
	h = ct - f
	goto p
aA:
	au = cj
	goto aB
aE:
	cr = 4
	X = W + s + cr
	t = f + s + cr
	goto o
aK:
	a6 = i(u(base.I32_ctz(cw^cv)) >> 3)
	goto r
aG:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if cv != cw {
		goto aK
	}
	cx = 4
	cy = f + h
	x = 0
aL:
	cz = cy + cx + x
	if u(cu) <= u(cz) {
		goto aM
	}
	cA = x + 4
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e+cx+x)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cB == cC {
		x = cA
		goto aL
	}
	a6 = i(u(base.I32_ctz(cC^cB))>>3) + cA
	goto r
aM:
	cD = 4
	Y = e + x + cD
	y = cy + x + cD
	goto aH
R:
	ay = cJ
	goto S
X:
	k = i(u(base.I32_ctz(cS^cR)) >> 3)
	goto h
g:
	if u(aA+-1) <= u(C) {
		ba = aa
		D = C
		goto t
	}
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dS != dT {
		ba = aa
		D = C
		goto t
	}
	cY = 2
	ba = aa + cY
	D = C + cY
t:
	if u(aA) <= u(D) {
		cZ = D
		goto aN
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cZ = D + base.B2i32(dU == dV)
aN:
	k = cZ - g
	goto h
V:
	aA = cP
	goto W
Z:
	cX = 4
	aa = Z + A + cX
	C = g + A + cX
	goto g
aO:
	bc = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto j
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if c1 != c2 {
		goto aO
	}
	c3 = 4
	c4 = g + k
	E = 0
aP:
	c5 = c4 + c3 + E
	if u(c0) <= u(c5) {
		goto aQ
	}
	c6 = E + 4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c3+E)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c7 == c8 {
		E = c6
		goto aP
	}
	bc = i(u(base.I32_ctz(c8^c7))>>3) + c6
	goto j
aQ:
	c9 = 4
	ab = e + E + c9
	F = c4 + E + c9
	goto ac
}
