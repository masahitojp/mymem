package p84

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p83"
	"sync/atomic"
	p "unsafe"
)

func Fn22197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, c, be, bf, o, bg, bh, aj, bi, w, bj, ak, bk, bl, al, bm i
	var am, bn, an, ao, ap, bo, D, x, bp, bq, aq, ar, as, at, y, E i
	var br, bs, bt, bu, au, bv, bw, av, bx, F, by, aw, bz, bA, ax, bB i
	var ay, bC, bD, bE, s, z, az, aA, bF, aB, bG, bH, bI, bJ, aC, bK i
	var bL, bM, bN, bO, aD, bP, aE, bQ, aF, aG, bR, bS, bT, aH, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, aI, b4, b5, b6, b7, b8, G, b9 i
	var aJ, ca, cb, cc, cd, ce, t, cf, cg, ch, ci, e, cj, ck, H, aK i
	var cl, K, aL, h, aM, L, cm, cn, co, aN, q, cp, N, O, cq, cr i
	var P, aO, A, aP, Q, aQ, R, cs, S, T, ct, U, V, cu, cv, cw i
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aR, cH, cI, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, aS, cR, cS, aT, cT, cU, cV, cW, cX, cY, cZ i
	var c0, c1, aU, c2, c3, c4, c5, f, c6, c7, W, aV, c8, X, aW, l i
	var aX, Y, c9, da, db, aY, r, dc, Z, aa, dd, de, ab, aZ, C, a0 i
	var ac, a1, a2, a3, ad, df, ae, af, dg, a4, ag, dh, ah, di, dj, dk i
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, a5, dw, dx, dy, dz i
	var a6, dA, dB, a7, dC, d, dD, dE, dF, dG, a8, a9 i
	var ba, n, g, bb, dH, ai, dI, dJ, dK, bc, dL, dM j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bG, bI, bN, b0, cb, cd, cA, cD, cF, cN, dp, ds, dx
	bd = m.G0
	c = bd - 3264
	m.G0 = c
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	o = m.T0[bf].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1024, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 1042, 1))))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 340, 4)))
	if l2 == 0 {
		goto y
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ak = i(u(bj+31)>>3) & 536870908
	if ak == 0 {
		goto z
	}
	bk = *I(p.Add(a, u(w)))
	base.MemoryFill(m, bk, i(255), ak)
z:
	bl = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 344, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	am = i(u(bm+31)>>3) & 536870908
	if am == 0 {
		goto f
	}
	bn = *I(p.Add(a, u(al)))
	base.MemoryFill(m, bn, i(255), am)
f:
	bv = *I(p.Add(a, u(l0)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 64, 4)))
	av = m.T0[bw].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if av != 0 {
		a9 = av
		goto A
	}
	ba = 0
	F = aj & 1
	n = ba
	g = ba
d:
	by = *I(p.Add(a, v(u(l0))+8))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 56, 4)))
	bz = *I(p.Add(a, u(l0)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 68, 4)))
	ax = m.T0[bA].(func(*base.Module, i, i, i) i)(m, l0, l1, aw)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ax != 0 {
		s = ax
		goto B
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 176, 4)))
	if bC == 0 {
		goto k
	}
	bD = Fn28181(m, aw, ay, 64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = bD
B:
	if s == 134 {
		goto d
	}
	if s == 0 {
		goto k
	}
	if s != 137 {
		d = s
		goto c
	}
	z = 0
	if n == 0 {
		d = z
		goto c
	}
	if l2 == 0 {
		goto C
	}
	az = *I(p.Add(a, v(u(l0))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 232, 4)))
	bF = *I(p.Add(a, u(az)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 196, 4)))
	if g == 0 {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = g
	*J(p.Add(a, v(u(c))+96)) = n - g
	bG = Fn22198(m, l0, o, 1024, 350334, aB, aA, 215244, 102160, c+96)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = z
c:
	dD = *I(p.Add(a, u(l0)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 72, 4)))
	dF = m.T0[dE].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if d != 0 {
		goto E
	}
	a8 = dF
F:
	a9 = a8
A:
	m.G0 = c + 3264
	return a9
a:
	return 0
y:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if u(ap) < u(ao) {
		goto G
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 88, 4)))
	D = bo
	x = ao
H:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(x))) = bp | bq
	aq = 4
	ar = x + aq
	if u(ar) <= u(ap) {
		D = D + aq
		x = ar
		goto H
	}
G:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 84, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if at == 0 {
		goto f
	}
	y = at
	E = as + 4
I:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	if br == 0 {
		goto l
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 1))))
	if bs&1 != 0 {
		goto l
	}
	bt = *I(p.Add(a, v(u(l0))+8))
	Fn28160(m, bt, y)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
l:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if au != 0 {
		y = au
		E = E + 4
		goto I
	}
	goto f
J:
	d = -10
	goto c
k:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	aE = m.T0[bP].(func(*base.Module, i, i, i) i)(m, aD, c+3260, c+3248)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aE != 0 {
		d = aE
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3260, 4)))
	if aF == l1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	bb = n + 1
	if l2 != 0 {
		goto K
	}
	aG = 0
	*B(p.Add(a, v(u(c))+172)) = b(aG)
	*I(p.Add(a, v(u(c))+168)) = 3072
	bR = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+164)) = bR
	*I(p.Add(a, v(u(c))+160)) = aG
	*I(p.Add(a, v(u(c))+156)) = c + 176
	bS = *I(p.Add(a, v(u(l0))+8))
	Fn26246(m, c+156, 0, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 232, 4)))
	bV = *I(p.Add(a, u(aH)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 196, 4)))
	bX = *I(p.Add(a, v(u(c))+3260))
	bY = Fn11009(m, c+156)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+72)) = bY
	*I(p.Add(a, v(u(c))+68)) = bX
	*I(p.Add(a, v(u(c))+64)) = l1
	b0 = Fn22198(m, l0, o, 1024, 213874, bW, bU, 321415, 202431, c+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto g
	}
	dB = i(*B(p.Add(a, v(u(c))+172)))
	if dB != 1 {
		goto L
	}
	a7 = 0
	*I(p.Add(a, v(u(c))+168)) = a7
	*B(p.Add(a, v(u(c))+172)) = b(a7)
	dC = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, dC)
	a = m.M
L:
	if F != 0 {
		n = bb
		goto d
	}
	goto J
C:
	aC = *I(p.Add(a, v(u(l0))+8))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 232, 4)))
	bL = *I(p.Add(a, u(aC)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = l1
	*J(p.Add(a, v(u(c))+112)) = n
	bN = Fn22198(m, l0, o, 1024, 213874, bM, bK, 321415, 51784, c+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = z
	goto c
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = n
	bI = Fn22198(m, l0, o, 1024, 350334, aB, aA, 215244, 102459, c+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d = z
	goto c
K:
	b5 = *I(p.Add(a, v(u(l0))+8))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 56, 4)))
	b7 = *I(p.Add(a, u(l0)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 40, 4)))
	G = m.T0[b8].(func(*base.Module, i, i, i) i)(m, l0, aF, b6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if G == 0 {
		bc = g
		goto m
	}
	aJ = 0
	*B(p.Add(a, v(u(c))+172)) = b(aJ)
	*I(p.Add(a, v(u(c))+168)) = 3072
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+164)) = ca
	*I(p.Add(a, v(u(c))+160)) = aJ
	*I(p.Add(a, v(u(c))+156)) = c + 176
	if G != 121 {
		t = G
		ai = g
		goto n
	}
	if F == 0 {
		goto M
	}
	cb = Fn28764(m, c+156, 9325898, 42)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	t = 121
	ai = g + 1
n:
	cf = *I(p.Add(a, v(u(l0))+28))
	cg = *I(p.Add(a, v(u(l0))+8))
	Fn26246(m, c+156, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if t == -3 {
		goto o
	}
	ci = *I(p.Add(a, v(u(l0))+4))
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(ci)), 16, 8)))
	if base.I32_wrap_i64(dI&1) != 0 {
		goto o
	}
	if F == 0 {
		goto p
	}
o:
	e = Fn9626(m, c+140)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = 0
	aK = Fn64572(m, ck, 65536, H, H)
	a = m.M
	if aK == H {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 1
N:
	cl = *I(p.Add(a, u(e)))
	K = 0
	aL = Fn64572(m, cl, 2, K, K)
	a = m.M
	if aL == K {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 10969
O:
	h = 54
P:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[0]))), 0, 1))))
	if aM == 47 {
		goto q
	}
	if aM == 92 {
		goto q
	}
	h = h + -1
	goto P
g:
	b2 = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))))
	if b3 != 1 {
		goto Q
	}
	aI = 0
	*I(p.Add(a, v(u(c))+168)) = aI
	*B(p.Add(a, v(u(c))+172)) = b(aI)
	b4 = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, b4)
	a = m.M
Q:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto a
m:
	cU = *I(p.Add(a, v(u(l0))+8))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 56, 4)))
	cW = *I(p.Add(a, u(l0)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 48, 4)))
	cY = m.T0[cX].(func(*base.Module, i, i, i) i)(m, l0, l1, cV)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		n = bb
		g = bc
		goto d
	}
	c0 = *I(p.Add(a, v(u(l0))+4))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 16, 1))))
	if c1&1 == 0 {
		goto h
	}
	aU = 0
	*B(p.Add(a, v(u(c))+172)) = b(aU)
	*I(p.Add(a, v(u(c))+168)) = 3072
	c2 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+164)) = c2
	*I(p.Add(a, v(u(c))+160)) = aU
	*I(p.Add(a, v(u(c))+156)) = c + 176
	c3 = *I(p.Add(a, v(u(l0))+28))
	c4 = *I(p.Add(a, v(u(l0))+8))
	Fn26246(m, c+156, c3, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto e
	}
	f = Fn9626(m, c+140)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto e
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	W = 0
	aV = Fn64572(m, c7, 65536, W, W)
	a = m.M
	if aV == W {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 1
R:
	c8 = *I(p.Add(a, u(f)))
	X = 0
	aW = Fn64572(m, c8, 2, X, X)
	a = m.M
	if aW == X {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 10890
S:
	l = 54
T:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[0]))), 0, 1))))
	if aX == 47 {
		goto r
	}
	if aX == 92 {
		goto r
	}
	l = l + -1
	goto T
U:
	cS = i(*B(p.Add(a, v(u(c))+172)))
	if cS != 1 {
		goto V
	}
	aT = 0
	*I(p.Add(a, v(u(c))+168)) = aT
	*B(p.Add(a, v(u(c))+172)) = b(aT)
	cT = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, cT)
	a = m.M
V:
	if base.B2i32(t == 121)&aj == 0 {
		d = t
		goto c
	}
	bc = ai
	goto m
b:
	cP = i(m.ExcTag)
	dK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))))
	if cQ != 1 {
		goto W
	}
	aS = 0
	*I(p.Add(a, v(u(c))+168)) = aS
	*B(p.Add(a, v(u(c))+172)) = b(aS)
	cR = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, cR)
	a = m.M
W:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(dK)
		m.ExcPending = 1
	}
	goto a
M:
	cd = Fn28764(m, c+156, 9325941, 57)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	t = -3
	ai = g
	goto n
p:
	aR = *I(p.Add(a, v(u(l0))+8))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 232, 4)))
	cI = *I(p.Add(a, u(aR)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 196, 4)))
	cK = *I(p.Add(a, v(u(c))+3260))
	cL = Fn11009(m, c+156)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+40)) = cL
	*I(p.Add(a, v(u(c))+36)) = cK
	*I(p.Add(a, v(u(c))+32)) = l1
	cN = Fn22198(m, l0, o, 1024, 213874, cJ, cH, 215244, 202373, c+32)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	goto U
q:
	L = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&70373039669248 == 0 {
		q = L
		goto i
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 1))))
	if cm != 112 {
		q = L
		goto i
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if cn != 108 {
		q = L
		goto i
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if co == 95 {
		goto X
	}
	aN = 0
Y:
	q = aN
i:
	if q == 0 {
		goto s
	}
	cp = *I(p.Add(a, u(e)))
	N = 0
	O = Fn64572(m, cp, 512, N, N)
	a = m.M
	if O == N {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = q
	cq = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = cq
s:
	cr = *I(p.Add(a, u(e)))
	P = 0
	aO = Fn64572(m, cr, 128, P, P)
	a = m.M
	if aO == P {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 1210
Z:
	A = 50
aa:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[3]))), 0, 1))))
	if aP == 47 {
		goto t
	}
	if aP == 92 {
		goto t
	}
	Q = -1
	aQ = A + Q
	if aQ != Q {
		A = aQ
		goto aa
	}
	R = Q
ab:
	cs = *I(p.Add(a, u(e)))
	S = 0
	T = Fn64572(m, cs, 64, S, S)
	a = m.M
	if T == S {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 49 - R
	*I(p.Add(a, u(T))) = R + 508620
ac:
	ct = *I(p.Add(a, u(e)))
	U = 0
	V = Fn64572(m, ct, 256, U, U)
	a = m.M
	if V == U {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 20
	*I(p.Add(a, u(V))) = 101838
ad:
	cu = *I(p.Add(a, v(u(l0))+8))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 204, 4)))
	cx = *I(p.Add(a, v(u(c))+3260))
	cy = Fn11009(m, c+156)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+60)) = cy
	*I(p.Add(a, v(u(c))+56)) = cx
	*I(p.Add(a, v(u(c))+52)) = l1
	*I(p.Add(a, v(u(c))+48)) = cw
	cA = Fn9627(m, e, 10969, c+48)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto u
	}
	cF = Fn9629(m, e)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	goto p
X:
	aN = 305676
	goto Y
u:
	cC = i(m.ExcTag)
	dJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = Fn9629(m, e)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(dJ)
		m.ExcPending = 1
	}
	goto b
t:
	R = A
	goto ab
h:
	d = -3
	goto c
ae:
	dx = Fn9629(m, f)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = i(*B(p.Add(a, v(u(c))+172)))
	if dz != 1 {
		goto h
	}
	a6 = 0
	*I(p.Add(a, v(u(c))+168)) = a6
	*B(p.Add(a, v(u(c))+172)) = b(a6)
	dA = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, dA)
	a = m.M
	goto h
e:
	du = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))))
	if dv != 1 {
		goto af
	}
	a5 = 0
	*I(p.Add(a, v(u(c))+168)) = a5
	*B(p.Add(a, v(u(c))+172)) = b(a5)
	dw = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, dw)
	a = m.M
af:
	{
		m.ExcTag = u(du)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto a
r:
	Y = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&70373039669248 == 0 {
		r = Y
		goto j
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[1]))), 0, 1))))
	if c9 != 112 {
		r = Y
		goto j
	}
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[2]))), 0, 1))))
	if da != 108 {
		r = Y
		goto j
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if db == 95 {
		goto ag
	}
	aY = 0
ah:
	r = aY
j:
	if r == 0 {
		goto v
	}
	dc = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, dc, 512, Z, Z)
	a = m.M
	if aa == Z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = r
	dd = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = dd
v:
	de = *I(p.Add(a, u(f)))
	ab = 0
	aZ = Fn64572(m, de, 128, ab, ab)
	a = m.M
	if aZ == ab {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = 1237
ai:
	C = 50
aj:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[3]))), 0, 1))))
	if a0 == 47 {
		goto w
	}
	if a0 == 92 {
		goto w
	}
	ac = -1
	a1 = C + ac
	if a1 != ac {
		C = a1
		goto aj
	}
	a2 = ac
ak:
	a3 = a2 + 508620
	ad = 0
	df = *I(p.Add(a, u(f)))
	ae = Fn64572(m, df, 64, ad, ad)
	a = m.M
	if ae == ad {
		goto al
	}
	if a3 != 0 {
		goto am
	}
	af = 9359917
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = af
	dg = Fn9478(m, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = dg
al:
	a4 = 101838
	ag = 0
	dh = *I(p.Add(a, u(f)))
	ah = Fn64572(m, dh, 256, ag, ag)
	a = m.M
	if ah == ag {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = a4
	di = Fn9478(m, a4)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = di
ao:
	dj = *I(p.Add(a, v(u(l0))+8))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 204, 4)))
	dm = *I(p.Add(a, v(u(c))+3260))
	dn = Fn11009(m, c+156)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = dn
	*I(p.Add(a, v(u(c))+12)) = dm
	*I(p.Add(a, v(u(c))+8)) = -3
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = dl
	dp = Fn9627(m, f, 10890, c)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto x
	}
	goto ae
ag:
	aY = 305676
	goto ah
x:
	dr = i(m.ExcTag)
	dL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ds = Fn9629(m, f)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto e
	}
	{
		m.ExcTag = u(dr)
		m.ExcVals[0] = v(dL)
		m.ExcPending = 1
	}
	goto e
w:
	a2 = C
	goto ak
am:
	af = a3
	goto an
E:
	a8 = d
	goto F
}
func Fn23903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var y u
	a := m.M
	var a7, c, a8, P, a9, ak, ba, bb, bc, bd, be, bf, bg, bh, bi, n i
	var al, bj, bk, am, bl, bm, an, bn, ao, bo, bp, g, bq, br, bs, ap i
	var Q, aq, ar, bt, as, bu, bv, at, bw, R, bx, by, bz, T, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, au, bL, bM, d, bN, bO, o i
	var bP, bQ, h, bR, q, bS, e, av, bT, r, bU, aw, ax, G, z, bV i
	var W, H, ay, bW, X, Y, bX, Z, az, bY, aA, bZ, aB, b0, aC, aD i
	var A, l, b1, aE, b2, b3, K, aF, b4, b5, b6, aG, aH, aI, b7, b8 i
	var b9, ca, cb, cc, cd, ce, s, cf, t, L, aJ, aK, aa, cg, aL, N i
	var aM, ch, ab, ci, cj, ck, cl, cm, cn, aN, co, cp, O, cq, aO, cr i
	var C, cs, ct, cu, ac, cv, cw, D, cx, cy, E, cz, aP, cA, cB, cC i
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, ad, cO, cP, cQ, cR i
	var cS, ae, cT, cU, cV, cW, cX, cY, cZ, aQ, c0, c1, c2, c3, c4, c5 i
	var c6, c7, c8, aR, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk i
	var dl, af, dm, dn, do, dp, aS, dq, dr, ds, dt, du, dv, dw, dx, dy i
	var dz, aT, dA, aU, dB, dC, dD, dE, dF, dG, dH, aV, ag, dI, dJ, dK i
	var dL, aW, dM, aX, dN, dO, dP, dQ, dR, dS, dT, aY, ah, dU, dV, dW i
	var dX, aZ, dY, a0, dZ, d0, d1, d2, d3, d4, d5, a1, ai, d6, d7, d8 i
	var d9, ea, eb, ec, w, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en i
	var eo, ep, a2, eq, x i
	var er, es, aj, a3, et, eu, ev, ew, ex, ey, ez, a4, eA, eB, eC j
	var a5, a6 f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bk, bp, bt, bB, bK, bO, cp, dw, dy, dC, dG, dJ, dK, dO, dS, dV
	_, _, _, _, _, _, _ = dW, d0, d4, d7, ee, en, eA
	a7 = m.G0
	c = a7 - 160
	m.G0 = c
j:
	a8 = *I(p.Add(a, base.MemoryEA32(m, 0, 17902576, 17902580)))
	P = Fn9782(m, c+112, l3, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ak = Fn23904(m, a8, P)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto x
	}
	bf = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 123, 124))))
	if -1 < bf {
		goto y
	}
	bg = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	bh = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
y:
	if ak != 0 {
		goto z
	}
	bi = m.G0
	n = bi - 432
	m.G0 = n
	*J(p.Add(a, base.MemoryEA32(m, u(n), 416, 424))) = 0
	base.MemoryFill(m, n, i(0), i(413))
	Fn12245(m, n+20, 3, l1, 9359917)
	a = m.M
	*I(p.Add(a, v(u(n))+420)) = 4414
	*I(p.Add(a, v(u(n))+416)) = 512374
	al = 0
	*I(p.Add(a, v(u(n))+16)) = al
	*I(p.Add(a, v(u(n))+4)) = 1
	*I(p.Add(a, u(n))) = 0
	Fn15005(m, n+424, l0+860, n)
	a = m.M
	bj = *I(p.Add(a, base.MemoryEA32(m, u(n), 428, 432)))
	m.G0 = n + 432
	if bj != al {
		goto A
	}
	bk = Fn9550(m, 17903192)
	a = m.M
	am = 0
	bl = Fn46334(m, l0, l1, 1, am)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	an = 17903192
	bn = i(*B(p.Add(a, base.MemoryEA32(m, 17903192, 0, 1))))
	if bn&15 != 0 {
		goto B
	}
	ao = 0
	bo = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, an, i(4), 4))), base.Ui32(ao), base.Ui32(i(10))))
	if bo == ao {
		goto C
	}
B:
	bp = Fn9547(m, an, 0)
	a = m.M
C:
	if bl == 0 {
		goto j
	}
	x = am
c:
	m.G0 = c + 160
	return x
D:
	eo = *I(p.Add(a, v(u(g))+196))
	ep = *I(p.Add(a, v(u(g))+204))
	*I(p.Add(a, v(u(c))+52)) = ep
	*I(p.Add(a, v(u(c))+48)) = eo
	a2 = 0
	Fn52178(m, 1146, a2, c+48)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	x = a2
	goto c
x:
	bb = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 123, 124))))
	if -1 < bc {
		goto E
	}
	bd = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	be = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, bd, be&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
a:
	return 0
k:
	goto D
F:
	en = Fn9520(m, 17902524, 17903192, 0)
	a = m.M
	goto j
A:
	d = Fn28086(m, l1, l2, l3, l4, l6)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	bO = 0
	aj = *J(p.Add(a, base.MemoryEA32(m, 0, 17903184, 17903192)))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 488, 496))) = aj
	if aj == 281474976710655 {
		goto G
	}
	a3 = aj + 1
H:
	*J(p.Add(a, k[4])) = a3
	o = *I(p.Add(a, k[5]))
	bP = *I(p.Add(a, v(u(d))+188))
	bQ = *I(p.Add(a, v(u(d))+192))
	h = Fn9782(m, c+112, bP, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = d
	q = Fn12247(m, o, h)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA32(m, u(o), 4, 8)))
	if e != 0 {
		goto I
	}
	A = l2
d:
	l = Fn52206(m, 24, 1040)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto e
	}
	if l != 0 {
		goto J
	}
	aE = Fn9036(m, 4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aE), 0, 4))) = 9706628
	Fn9040(m, aE, 9706744, 3542)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g = *I(p.Add(a, base.MemoryEA32(m, u(ak), 20, 24)))
	bq = i(*B(p.Add(a, base.MemoryEA32(m, u(g), 480, 481))))
	if bq != 0 {
		goto F
	}
	br = i(*B(p.Add(a, v(u(g))+460)))
	if br != 0 {
		goto k
	}
	if l5 != 0 {
		goto K
	}
	bs = i(*B(p.Add(a, v(u(g))+479)))
	if bs&1 != 0 {
		goto k
	}
K:
	ap = *I(p.Add(a, base.MemoryEA32(m, u(g), 576, 580)))
	*I(p.Add(a, v(u(g))+576)) = ap + 1
	if ap != 0 {
		goto l
	}
	Q = *I(p.Add(a, v(u(g))+104))
	if Q == 0 {
		goto l
	}
	aq = *I(p.Add(a, v(u(g))+100))
	*I(p.Add(a, base.MemoryEA32(m, u(aq), 104, 108))) = Q
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4))) = aq
	ar = 0
	*I(p.Add(a, v(u(g))+104)) = ar
	*I(p.Add(a, v(u(g))+100)) = ar
l:
	bt = 0
	as = *I(p.Add(a, k[5]))
	bu = *I(p.Add(a, base.MemoryEA32(m, u(as), 20, 24)))
	bv = *I(p.Add(a, k[6]))
	if u(bu) <= u(bv) {
		x = g
		goto c
	}
	at = as
L:
	bw = 0
	R = *I(p.Add(a, base.MemoryEA32(m, 0, 17903176, 17903180)))
	bx = *I(p.Add(a, base.MemoryEA32(m, u(R), 100, 104)))
	if bx == bw {
		x = g
		goto c
	}
	by = *I(p.Add(a, base.MemoryEA32(m, u(R), 188, 192)))
	bz = *I(p.Add(a, base.MemoryEA32(m, u(R), 192, 196)))
	T = Fn9782(m, c+112, by, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn23897(m, at, T)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto M
	}
	bH = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < bH {
		goto N
	}
	bI = *I(p.Add(a, base.MemoryEA32(m, u(T), 0, 4)))
	bJ = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
N:
	bK = 0
	au = *I(p.Add(a, k[5]))
	bL = *I(p.Add(a, base.MemoryEA32(m, u(au), 20, 24)))
	bM = *I(p.Add(a, k[6]))
	if u(bM) < u(bL) {
		at = au
		goto L
	}
	x = g
	goto c
M:
	bD = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 123, 124))))
	if -1 < bE {
		goto O
	}
	bF = *I(p.Add(a, base.MemoryEA32(m, u(T), 0, 4)))
	bG = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto a
h:
	x = 0
	goto c
G:
	a3 = 0
	goto H
m:
	Fn23907(m, c+92, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if -1 < cl {
		goto P
	}
	cm = *I(p.Add(a, u(h)))
	cn = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
P:
	aN = 1
	*B(p.Add(a, v(u(d))+480)) = b(aN)
	co = *I(p.Add(a, base.MemoryEA32(m, u(d), 576, 580)))
	*I(p.Add(a, v(u(d))+576)) = co + aN
	cp = Fn9550(m, 17903192)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1028, 1032)))
	*I(p.Add(a, v(u(c))+112)) = O
	base.MemoryFill(m, c+116, i(0), i(40))
	cq = *I(p.Add(a, base.MemoryEA32(m, u(O), 184, 188)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 156, 160))) = cq
	*I(p.Add(a, v(u(O))+184)) = c + 112
	aO = 0
	*I(p.Add(a, v(u(c))+108)) = aO
	*I(p.Add(a, v(u(c))+104)) = aO
	cr = *I(p.Add(a, v(u(d))+196))
	C = Fn11138(m, c+92, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = Fn46840(m, O, C, c+108)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto i
	}
	ac = d + 196
	if ct != 0 {
		ad = 1
		goto n
	}
	cv = *I(p.Add(a, v(u(l0))+1028))
	cw = *I(p.Add(a, base.MemoryEA32(m, u(ac), 0, 4)))
	D = Fn11138(m, c+80, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto i
	}
	cy = *I(p.Add(a, v(u(d))+204))
	E = Fn11138(m, c+68, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto o
	}
	aP = Fn46839(m, cv, D, E, c+104)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto Q
	}
	cK = i(*S(p.Add(a, base.MemoryEA32(m, u(E), 11, 12))))
	if -1 < cK {
		goto R
	}
	cL = *I(p.Add(a, u(E)))
	Fn9058(m, cL)
	a = m.M
R:
	cM = i(*S(p.Add(a, base.MemoryEA32(m, u(D), 11, 12))))
	if -1 < cM {
		ad = aP
		goto n
	}
	cN = *I(p.Add(a, u(D)))
	Fn9058(m, cN)
	a = m.M
	ad = aP
n:
	cO = i(*S(p.Add(a, base.MemoryEA32(m, u(C), 11, 12))))
	if -1 < cO {
		goto S
	}
	cP = *I(p.Add(a, u(C)))
	Fn9058(m, cP)
	a = m.M
S:
	if ad != 0 {
		goto f
	}
	cQ = *I(p.Add(a, v(u(c))+108))
	if cQ != 0 {
		goto T
	}
	cR = *I(p.Add(a, base.MemoryEA32(m, u(ac), 0, 4)))
	*I(p.Add(a, u(c))) = cR
	Fn52178(m, 1049, 0, c)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
f:
	dW = Fn46843(m, c+112)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aZ = 17903192
	dY = i(*B(p.Add(a, base.MemoryEA32(m, 17903192, 0, 1))))
	if dY&15 != 0 {
		goto U
	}
	a0 = 0
	dZ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aZ, i(4), 4))), base.Ui32(a0), base.Ui32(i(10))))
	if dZ == a0 {
		goto V
	}
U:
	d0 = Fn9547(m, aZ, 0)
	a = m.M
V:
	d1 = 0
	*B(p.Add(a, v(u(d))+480)) = b(d1)
	d2 = 17902524
	d3 = *I(p.Add(a, base.MemoryEA32(m, 17902524, 0, 4)))
	if d3 != 0 {
		goto W
	}
	d4 = Fn9521(m, d2, -1)
	a = m.M
p:
	d8 = 1
	*B(p.Add(a, v(u(d))+460)) = b(d8)
	d9 = *I(p.Add(a, v(u(d))+576))
	*I(p.Add(a, v(u(d))+576)) = d9 + -1
	ea = *I(p.Add(a, k[5]))
	eb = *I(p.Add(a, v(u(d))+188))
	ec = *I(p.Add(a, v(u(d))+192))
	w = Fn9782(m, c+112, eb, ec)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = Fn23897(m, ea, w)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto X
	}
	ek = i(*S(p.Add(a, base.MemoryEA32(m, u(w), 11, 12))))
	if -1 < ek {
		goto h
	}
	el = *I(p.Add(a, u(w)))
	em = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, el, em&2147483647)
	a = m.M
	goto h
I:
	av = base.I32_popcnt(e)
	if 1 < u(av) {
		goto Y
	}
	r = (e + -1) & q
q:
	bU = *I(p.Add(a, u(o)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(bU+r<<2), 0, 4)))
	if aw == 0 {
		A = r
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA32(m, u(aw), 0, 4)))
	if ax == 0 {
		A = r
		goto d
	}
	G = ax
Z:
	z = *I(p.Add(a, base.MemoryEA32(m, u(G), 4, 8)))
	if z == q {
		goto aa
	}
	if 1 < u(av) {
		goto ab
	}
	W = z & (e + -1)
r:
	if W == r {
		goto s
	}
	A = r
	goto d
Y:
	if u(q) < u(e) {
		r = q
		goto q
	}
	bT = base.I32_rem_u_s(q, e)
	r = bT
	goto q
ac:
	A = r
	goto d
s:
	aD = *I(p.Add(a, u(G)))
	if aD != 0 {
		G = aD
		goto Z
	}
	goto ac
aa:
	H = G + 8
	ay = 0
	bW = *I(p.Add(a, base.MemoryEA32(m, u(H), 4, 8)))
	X = i(*S(p.Add(a, base.MemoryEA32(m, u(H), 11, 12))))
	if X < ay {
		goto ad
	}
	Y = X
ae:
	bX = *I(p.Add(a, base.MemoryEA32(m, u(h), 4, 8)))
	Z = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if Z < 0 {
		goto af
	}
	az = Z
ag:
	if Y != az {
		aC = ay
		goto ah
	}
	bY = *I(p.Add(a, u(H)))
	if X < 0 {
		goto ai
	}
	aA = H
aj:
	bZ = *I(p.Add(a, u(h)))
	if Z < 0 {
		goto ak
	}
	aB = h
al:
	b0 = Fn9463(m, aA, aB, Y)
	a = m.M
	aC = base.B2i32(b0 == 0)
ah:
	if aC != 0 {
		goto m
	}
	goto s
ab:
	if u(z) < u(e) {
		W = z
		goto r
	}
	bV = base.I32_rem_u_s(z, e)
	W = bV
	goto r
ad:
	Y = bW
	goto ae
af:
	az = bX
	goto ag
ai:
	aA = bY
	goto aj
ak:
	aB = bZ
	goto al
g:
	aJ = *I(p.Add(a, u(o)))
	aK = aJ + L<<2
	aa = *I(p.Add(a, base.MemoryEA32(m, u(aK), 0, 4)))
	if aa != 0 {
		goto am
	}
	cg = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, u(l))) = cg
	*I(p.Add(a, v(u(o))+12)) = l
	*I(p.Add(a, u(aK))) = o + 12
	aL = *I(p.Add(a, u(l)))
	if aL == 0 {
		goto t
	}
	N = *I(p.Add(a, base.MemoryEA32(m, u(aL), 4, 8)))
	aM = t + -1
	if t&aM != 0 {
		goto an
	}
	ab = N & aM
u:
	*I(p.Add(a, base.MemoryEA32(m, u(aJ+ab<<2), 0, 4))) = l
t:
	cj = *I(p.Add(a, v(u(o))+20))
	*I(p.Add(a, v(u(o))+20)) = cj + 1
	goto m
ao:
	s = *I(p.Add(a, v(u(o))+4))
	if s&(s+-1) != 0 {
		goto ap
	}
	t = s
	L = (s + -1) & q
	goto g
e:
	ca = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn23907(m, c+92, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = i(*S(p.Add(a, base.MemoryEA32(m, u(h), 11, 12))))
	if -1 < cc {
		goto aq
	}
	cd = *I(p.Add(a, u(h)))
	ce = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
aq:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
J:
	*I(p.Add(a, base.MemoryEA32(m, u(l), 4, 8))) = q
	K = 0
	*I(p.Add(a, u(l))) = K
	et = *J(p.Add(a, base.MemoryEA32(m, u(h), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(l), 8, 16))) = et
	aF = h + 8
	b4 = *I(p.Add(a, base.MemoryEA32(m, u(aF), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(l+16), 0, 4))) = b4
	b5 = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, base.MemoryEA32(m, u(l), 20, 24))) = b5
	*J(p.Add(a, u(h))) = 0
	*I(p.Add(a, u(aF))) = K
	*I(p.Add(a, v(u(c))+92)) = K
	a5 = *F(p.Add(a, base.MemoryEA32(m, u(o), 24, 28)))
	b6 = *I(p.Add(a, v(u(o))+20))
	a6 = base.F32_convert_i32_u(b6 + 1)
	if e == K {
		goto ar
	}
	if base.F32_lt(base.F32_mul(a5, base.F32_convert_i32_u(e)), a6) == 0 {
		t = e
		L = A
		goto g
	}
ar:
	aG = e<<1 | (base.B2i32(u(e) < 3) | base.B2i32(e&(e+-1) != 0))
	aH = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(a6, a5)))
	if u(aH) < u(aG) {
		goto as
	}
	aI = aH
at:
	Fn23905(m, o, aI)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto ao
	}
	b8 = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn23906(m, l+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto e
as:
	aI = aG
	goto at
ap:
	if !(u(s) <= u(q)) {
		t = s
		L = q
		goto g
	}
	cf = base.I32_rem_u_s(q, s)
	t = s
	L = cf
	goto g
am:
	ci = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	*I(p.Add(a, u(l))) = ci
	*I(p.Add(a, u(aa))) = l
	goto t
an:
	if u(N) < u(t) {
		ab = N
		goto u
	}
	ch = base.I32_rem_u_s(N, t)
	ab = ch
	goto u
v:
	*I(p.Add(a, v(u(d))+532)) = 0
	x = d
	goto c
w:
	dK = Fn46843(m, c+112)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aW = 17903192
	dM = i(*B(p.Add(a, base.MemoryEA32(m, 17903192, 0, 1))))
	if dM&15 != 0 {
		goto au
	}
	aX = 0
	dN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aW, i(4), 4))), base.Ui32(aX), base.Ui32(i(10))))
	if dN == aX {
		goto av
	}
au:
	dO = Fn9547(m, aW, 0)
	a = m.M
av:
	dP = 0
	*B(p.Add(a, v(u(d))+480)) = b(dP)
	dQ = 17902524
	dR = *I(p.Add(a, base.MemoryEA32(m, 17902524, 0, 4)))
	if dR != 0 {
		goto aw
	}
	dS = Fn9521(m, dQ, -1)
	a = m.M
ax:
	goto v
ay:
	dy = Fn46843(m, c+112)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aT = 17903192
	dA = i(*B(p.Add(a, base.MemoryEA32(m, 17903192, 0, 1))))
	if dA&15 != 0 {
		goto az
	}
	aU = 0
	dB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aT, i(4), 4))), base.Ui32(aU), base.Ui32(i(10))))
	if dB == aU {
		goto aA
	}
az:
	dC = Fn9547(m, aT, 0)
	a = m.M
aA:
	dD = 0
	*B(p.Add(a, v(u(d))+480)) = b(dD)
	dE = 17902524
	dF = *I(p.Add(a, base.MemoryEA32(m, 17902524, 0, 4)))
	if dF != 0 {
		goto aB
	}
	dG = Fn9521(m, dE, -1)
	a = m.M
aC:
	if dt == 0 {
		goto v
	}
	goto p
b:
	dv = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dw = Fn46843(m, c+112)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
i:
	cH = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cI = i(*S(p.Add(a, base.MemoryEA32(m, u(C), 11, 12))))
	if -1 < cI {
		goto aD
	}
	cJ = *I(p.Add(a, u(C)))
	Fn9058(m, cJ)
	a = m.M
aD:
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto b
o:
	cE = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = i(*S(p.Add(a, base.MemoryEA32(m, u(D), 11, 12))))
	if -1 < cF {
		goto aE
	}
	cG = *I(p.Add(a, u(D)))
	Fn9058(m, cG)
	a = m.M
aE:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto i
Q:
	cB = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cC = i(*S(p.Add(a, base.MemoryEA32(m, u(E), 11, 12))))
	if -1 < cC {
		goto aF
	}
	cD = *I(p.Add(a, u(E)))
	Fn9058(m, cD)
	a = m.M
aF:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto o
T:
	ae = *I(p.Add(a, v(u(c))+104))
	if ae != 0 {
		goto aG
	}
	cT = *I(p.Add(a, v(u(d))+196))
	cU = *I(p.Add(a, v(u(d))+204))
	*I(p.Add(a, v(u(c))+20)) = cU
	*I(p.Add(a, v(u(c))+16)) = cT
	Fn52178(m, 1146, 0, c+16)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	goto f
aG:
	cW = *I(p.Add(a, base.MemoryEA32(m, u(ae), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA32(m, u(cW), 92, 96)))
	cY = m.T0[cX].(func(*base.Module, i) i)(m, ae)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	if cY == 2 {
		goto aH
	}
	aQ = *I(p.Add(a, v(u(c))+104))
	c0 = *I(p.Add(a, base.MemoryEA32(m, u(aQ), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA32(m, u(c0), 92, 96)))
	c2 = m.T0[c1].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	if c2 != 3 {
		goto aI
	}
aH:
	if l5 != 0 {
		goto aJ
	}
	c4 = *I(p.Add(a, v(u(d))+196))
	c5 = *I(p.Add(a, v(u(d))+204))
	*I(p.Add(a, v(u(c))+36)) = c5
	*I(p.Add(a, v(u(c))+32)) = c4
	Fn52178(m, 1146, 0, c+32)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	goto f
aI:
	dh = *I(p.Add(a, v(u(c))+104))
	di = Fn8999(m, dh, 10282704, 10282752, -1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	dk = Fn16350(m, l0, d, di)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	if dk != 0 {
		goto f
	}
	af = *I(p.Add(a, v(u(c))+108))
	if af == 0 {
		goto aK
	}
	dm = *I(p.Add(a, base.MemoryEA32(m, u(af), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA32(m, u(dm), 80, 84)))
	do = m.T0[dn].(func(*base.Module, i) i)(m, af)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	if do != 0 {
		goto aL
	}
	aS = 1
aM:
	*I(p.Add(a, v(u(d))+572)) = aS
aK:
	dq = *I(p.Add(a, u(d)))
	if dq == 0 {
		goto w
	}
	dr = *I(p.Add(a, v(u(c))+108))
	ds = *I(p.Add(a, v(u(c))+104))
	dt = Fn23908(m, l0, d, dr, ds)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	goto ay
aJ:
	c7 = 1
	*B(p.Add(a, v(u(d))+479)) = b(c7)
	c8 = *I(p.Add(a, v(u(c))+104))
	aR = Fn8999(m, c8, 10282704, 10282788, -1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	da = *I(p.Add(a, base.MemoryEA32(m, u(aR), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA32(m, u(da), 236, 240)))
	dc = m.T0[db].(func(*base.Module, i) i)(m, aR)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+540)) = dc
	de = Fn28085(m, ac, d+204)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = de
	ez = *J(p.Add(a, base.MemoryEA32(m, u(l0), 2192, 2200)))
	a4 = 1
	*J(p.Add(a, v(u(l0))+2192)) = ez + a4
	dg = *I(p.Add(a, base.MemoryEA32(m, u(l0), 6208, 6212)))
	eA = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, dg&63*1680, i(17712632), 8))), base.Ui64(a4)))
	goto w
aL:
	aS = 2
	goto aM
aB:
	dH = *I(p.Add(a, base.MemoryEA32(m, 17902524, 12, 16)))
	if dH == 0 {
		goto aN
	}
	aV = 17902532
aO:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	ag = *I(p.Add(a, base.MemoryEA32(m, 17902532, 0, 4)))
	dI = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aV, i(0), 4))), base.Ui32(ag), base.Ui32(ag+1)))
	if ag != dI {
		goto aO
	}
	dJ = Fn9368(m, aV, 2147483647)
	a = m.M
aN:
	goto aC
aw:
	dT = *I(p.Add(a, base.MemoryEA32(m, 17902524, 12, 16)))
	if dT == 0 {
		goto aP
	}
	aY = 17902532
aQ:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	ah = *I(p.Add(a, base.MemoryEA32(m, 17902532, 0, 4)))
	dU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aY, i(0), 4))), base.Ui32(ah), base.Ui32(ah+1)))
	if ah != dU {
		goto aQ
	}
	dV = Fn9368(m, aY, 2147483647)
	a = m.M
aP:
	goto ax
W:
	d5 = *I(p.Add(a, base.MemoryEA32(m, 17902524, 12, 16)))
	if d5 == 0 {
		goto aR
	}
	a1 = 17902532
aS:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	ai = *I(p.Add(a, base.MemoryEA32(m, 17902532, 0, 4)))
	d6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, a1, i(0), 4))), base.Ui32(ai), base.Ui32(ai+1)))
	if ai != d6 {
		goto aS
	}
	d7 = Fn9368(m, a1, 2147483647)
	a = m.M
aR:
	goto p
X:
	eg = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eh = i(*S(p.Add(a, base.MemoryEA32(m, u(w), 11, 12))))
	if -1 < eh {
		goto aT
	}
	ei = *I(p.Add(a, u(w)))
	ej = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
aT:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn28494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, x, O, P, Q, y, R, S, g, T, U, V, o, W, z i
	var d, X, A, Y, Z, q, aa, e, ab, ac, C, ad, ae, r, af, f i
	var ag, ah, D, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, E, F i
	var as, k, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, l i
	var aG, aH, aI, n, aJ, t i
	var w, G, aK, K, aL, L, aM, aN j
	_, _, _, _, _, _, _ = Y, ad, ai, al, an, aE, aH
	N = m.G0
	c = N - 240
	m.G0 = c
	x = 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, c+x, O, 859172, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if Q != 0 {
		goto e
	}
	y = 0
	Fn52178(m, 1401, y, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 859172
	Fn52178(m, 1227, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 1
c:
	m.G0 = c + 240
	return t
a:
	return 0
e:
	g = Fn24176(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = w
	U = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 2))) = h(U)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = w
	V = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = V
	o = Fn9798(m, 128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	z = 8
	*I(p.Add(a, v(u(c))+20)) = z
	*I(p.Add(a, v(u(c))+16)) = 964275
	G = 0
	d = Fn12990(m, o)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = G
	*I(p.Add(a, u(d))) = 9948728
	*B(p.Add(a, v(u(d))+98)) = b(z)
	*I(p.Add(a, v(u(d))+80)) = 11
	X = i(*B(p.Add(a, v(u(d))+107)))
	if X&1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+80)) = 12
g:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	A = 1
	*B(p.Add(a, v(u(d))+103)) = b(A)
	*B(p.Add(a, v(u(d))+64)) = b(A)
	*J(p.Add(a, v(u(d))+56)) = aK
f:
	*I(p.Add(a, v(u(c))+196)) = o
	Y = Fn12334(m, c+208, c+196)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = Fn9798(m, 128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+20)) = 12
	*I(p.Add(a, v(u(c))+16)) = 330076
	K = 0
	e = Fn12990(m, q)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = K
	*I(p.Add(a, u(e))) = 9948728
	ab = 8
	*B(p.Add(a, v(u(e))+98)) = b(ab)
	*I(p.Add(a, v(u(e))+80)) = 11
	ac = i(*B(p.Add(a, v(u(e))+107)))
	if ac&1 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(e))+80)) = 12
i:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	C = 1
	*B(p.Add(a, v(u(e))+103)) = b(C)
	*B(p.Add(a, v(u(e))+64)) = b(C)
	*J(p.Add(a, v(u(e))+56)) = aL
h:
	*I(p.Add(a, v(u(c))+196)) = q
	ad = Fn12334(m, c+208, c+196)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = Fn9798(m, 128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if r == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+20)) = 12
	*I(p.Add(a, v(u(c))+16)) = 330018
	L = 0
	f = Fn12990(m, r)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = L
	*I(p.Add(a, u(f))) = 9948728
	ag = 8
	*B(p.Add(a, v(u(f))+98)) = b(ag)
	*I(p.Add(a, v(u(f))+80)) = 11
	ah = i(*B(p.Add(a, v(u(f))+107)))
	if ah&1 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(f))+80)) = 12
k:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	D = 1
	*B(p.Add(a, v(u(f))+103)) = b(D)
	*B(p.Add(a, v(u(f))+64)) = b(D)
	*J(p.Add(a, v(u(f))+56)) = aM
j:
	*I(p.Add(a, v(u(c))+196)) = r
	ai = Fn12334(m, c+208, c+196)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = Fn9798(m, 128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if s == 0 {
		goto l
	}
	al = Fn14813(m, s, 538467, 258, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
l:
	*I(p.Add(a, v(u(c))+16)) = s
	an = Fn12334(m, c+208, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn24164(m, l1, c+208, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		t = 1
		goto c
	}
	Fn28524(m, c+196)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = 0
	*B(p.Add(a, v(u(c))+192)) = b(E)
	*I(p.Add(a, v(u(c))+188)) = E
	base.MemoryFill(m, c+20, i(0), i(165))
	*I(p.Add(a, v(u(c))+16)) = -1
	F = *I(p.Add(a, v(u(c))+200))
	as = *I(p.Add(a, v(u(c))+196))
	k = as
m:
	if k == F {
		goto n
	}
	base.MemoryCopy(m, c+16, k, i(140))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 88, 4)))
	m.T0[au].(func(*base.Module, i))(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	Fn28441(m, c+16, g, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, u(g)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 92, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		k = k + 140
		goto m
	}
d:
	aH = Fn8038(m, c+156)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+196))
	if n == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+200)) = n
	aJ = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, n, aJ-n)
	a = m.M
o:
	t = base.B2i32(k != F)
	goto c
b:
	aD = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn8038(m, c+156)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	if l == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = l
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	Fn9018(m, l, aG-l)
	a = m.M
p:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
n:
	Fn24192(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn35902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35904(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35904(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35904(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35904(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35904(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35904(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35904(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35905(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35905(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35905(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35905(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35905(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35905(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35905(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35907(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35908(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35908(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35908(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35908(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35908(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35908(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35908(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35905(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35905(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35905(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35905(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35905(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35905(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35905(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35902(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35955(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35955(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35955(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35955(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35955(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35955(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35955(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35956(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35956(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35956(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35956(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35956(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35956(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35956(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35958(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35959(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35959(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35959(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35959(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35959(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35959(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35959(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35956(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35956(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35956(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35956(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35956(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35956(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35956(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35953(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35973(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35973(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35973(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35973(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35973(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35973(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35973(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35974(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35974(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35974(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35974(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35974(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35974(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35974(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35976(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35977(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35977(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35977(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35977(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35977(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35977(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35977(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35974(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35974(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35974(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35974(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35974(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35974(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35974(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35971(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn36022(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn36022(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn36022(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn36022(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn36022(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn36022(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn36022(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn36023(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn36023(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn36023(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn36023(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn36023(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn36023(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn36023(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36025(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn36026(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn36026(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn36026(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn36026(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn36026(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn36026(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn36026(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn36023(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn36023(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn36023(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn36023(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn36023(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn36023(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn36023(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36020(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn36037(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn36037(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn36037(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn36037(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn36037(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn36037(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn36037(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn36038(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn36038(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn36038(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn36038(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn36038(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn36038(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn36038(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36040(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn36041(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn36041(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn36041(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn36041(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn36041(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn36041(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn36041(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn36038(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn36038(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn36038(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn36038(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn36038(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn36038(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn36038(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36035(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn36053(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn36053(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn36053(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn36053(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn36053(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn36053(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn36053(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn36054(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn36054(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn36054(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn36054(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn36054(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn36054(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn36054(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36056(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn36057(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn36057(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn36057(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn36057(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn36057(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn36057(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn36057(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn36054(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn36054(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn36054(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn36054(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn36054(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn36054(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn36054(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36051(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn38023(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn38023(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn38023(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn38023(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn38023(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn38023(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn38023(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn38024(m, a+76, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	at = Fn38024(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn38024(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn38024(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn38024(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn38024(m, a+100, a+64, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn38024(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38026(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn38027(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn38027(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn38027(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn38027(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn38027(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn38027(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn38027(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	al = Fn38024(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn38024(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn38024(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn38024(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn38024(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn38024(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn38024(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38021(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn38077(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn38077(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn38077(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn38077(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn38077(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn38077(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn38077(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn38078(m, a+76, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	at = Fn38078(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn38078(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn38078(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn38078(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn38078(m, a+100, a+64, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn38078(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38080(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn38081(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn38081(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn38081(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn38081(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn38081(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn38081(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn38081(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	al = Fn38078(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn38078(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn38078(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn38078(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn38078(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn38078(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn38078(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38075(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn38289(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn38289(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn38289(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn38289(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn38289(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn38289(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn38289(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn38290(m, a+76, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	at = Fn38290(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn38290(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn38290(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn38290(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn38290(m, a+100, a+64, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn38290(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38292(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn38293(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn38293(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn38293(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn38293(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn38293(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn38293(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn38293(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	al = Fn38290(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn38290(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn38290(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn38290(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn38290(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn38290(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn38290(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38287(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn38344(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn38344(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn38344(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn38344(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn38344(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn38344(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn38344(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn38345(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn38345(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn38345(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn38345(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn38345(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn38345(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn38345(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38347(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn38348(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn38348(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn38348(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn38348(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn38348(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn38348(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn38348(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn38345(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn38345(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn38345(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn38345(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn38345(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn38345(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn38345(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38342(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn38386(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn38386(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn38386(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn38386(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn38386(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn38386(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn38386(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn38387(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn38387(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn38387(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn38387(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn38387(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn38387(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn38387(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38389(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn38390(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn38390(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn38390(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn38390(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn38390(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn38390(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn38390(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn38387(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn38387(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn38387(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn38387(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn38387(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn38387(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn38387(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38384(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn38603(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn38603(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn38603(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn38603(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn38603(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn38603(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn38603(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn38604(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn38604(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn38604(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn38604(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn38604(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn38604(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn38604(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38606(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn38607(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn38607(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn38607(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn38607(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn38607(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn38607(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn38607(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn38604(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn38604(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn38604(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn38604(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn38604(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn38604(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn38604(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38601(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn38637(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn38637(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn38637(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn38637(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn38637(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn38637(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn38637(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn38638(m, a+76, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	at = Fn38638(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn38638(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn38638(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn38638(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn38638(m, a+100, a+64, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn38638(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38640(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn38641(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn38641(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn38641(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn38641(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn38641(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn38641(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn38641(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	al = Fn38638(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn38638(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn38638(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn38638(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn38638(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn38638(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn38638(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38635(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn38674(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn38674(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn38674(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn38674(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn38674(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn38674(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn38674(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn38675(m, a+76, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	at = Fn38675(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn38675(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn38675(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn38675(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn38675(m, a+100, a+64, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn38675(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38677(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn38678(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn38678(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn38678(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn38678(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn38678(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn38678(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn38678(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	al = Fn38675(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn38675(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn38675(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn38675(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn38675(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn38675(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn38675(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38672(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn38880(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn38880(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn38880(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn38880(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn38880(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn38880(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn38880(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn38881(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn38881(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn38881(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn38881(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn38881(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn38881(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn38881(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38883(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn38884(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn38884(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn38884(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn38884(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn38884(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn38884(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn38884(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn38881(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn38881(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn38881(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn38881(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn38881(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn38881(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn38881(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38878(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn38917(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn38917(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn38917(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn38917(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn38917(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn38917(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn38917(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn38918(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn38918(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn38918(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn38918(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn38918(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn38918(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn38918(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38920(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn38921(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn38921(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn38921(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn38921(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn38921(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn38921(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn38921(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn38918(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn38918(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn38918(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn38918(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn38918(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn38918(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn38918(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn38915(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn43244(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn43244(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn43244(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn43244(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn43244(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn43244(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn43244(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn43245(m, a+76, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	at = Fn43245(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn43245(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn43245(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn43245(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn43245(m, a+100, a+64, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn43245(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn43247(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn43248(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn43248(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn43248(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn43248(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn43248(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn43248(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn43248(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	al = Fn43245(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn43245(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn43245(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn43245(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn43245(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn43245(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn43245(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn43242(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn45041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aJ, b4, c, aK, w, b5, b6, aL, e, S, b7, aM, b8, aN, T, U i
	var aO, b9, aP, aQ, aR, ca, cb, cc, cd, ce, cf, f, cg, aS, ch, F i
	var aT, V, W, ci, aU, cj, ck, X, cl, cm, cn, co, cp, cq, cr, Y i
	var cs, ct, cu, cv, cw, cx, cy, G, cz, cA, cB, cC, Z, cD, aa, cE i
	var cF, cG, cH, ab, cI, cJ, x, aV, aW, aX, cK, aY, n, aZ, cL, cM i
	var cN, cO, cP, o, ac, a0, cQ, cR, cS, a1, ad, ae, cT, af, cU, cV i
	var a2, a3, ag, cW, a4, cX, cY, a5, ah, cZ, c0, a6, ai, a7, c1, c2 i
	var c3, c4, q, a8, c5, c6, c7, K, c8, c9, da, db, dc, dd, de, h i
	var aj, df, ak, dg, dh, di, dj, L, dk, dl, y, al, dm, dn, do, am i
	var a9, dp, dq, an, dr, ds, d, N, dt, ba, du, dv, dw, bb, bc, bd i
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, be, dH, dI, ao, ap, O i
	var bf, aq, dJ, bg, dK, bh, bi, dL, dM, dN, dO, dP, dQ, dR, dS, dT i
	var dU, bj, ar, bk, dV, as, dW, at, dX, bl, dY, bm, bn, au, dZ, d0 i
	var d1, bo, bp, d2, d3, d4, d5, d6, d7, bq, d8, d9, ea, eb, ec, ed i
	var ee, ef, eg, eh, ei, l, r, ej, br, ek, el, bs, em, en, eo, ep i
	var eq, er, es, P, av, et, bt, eu, bu, ev, aw, bv, ew, ex, bw, ey i
	var ez, bx, by, eA, bz, eB, eC, eD, eE, eF, eG, eH, eI, bA, ax, bB i
	var eJ, eK, eL, eM, bC, eN, ay, z, eO, A, g, eP, eQ, bD, az, bE i
	var eR, eS, bF, bG, eT, aA, bH, eU, aB, eV, aC, eW, bI, eX, bJ, bK i
	var aD, eY, eZ, e0, bL, bM, e1, aE, Q, bN, e2, e3, e4, e5, e6, e7 i
	var e8, e9, fa, aF, fb, fc, fd, fe, ff, fg, fh, bO, fi, fj, aG, bP i
	var fk, fl, fm, bQ, fn, fo, C, bR, bS, bT, fp, bU, s, bV, fq, fr i
	var fs, ft, fu, fv, bW, fw, R, D, bX, bY, bZ, fx, b0, t, b1, fy i
	var fz, fA, fB, fC, fD, fE, E, aH, fF, fG, fH, aI i
	var b2, fI, fJ, fK, b3, fL, fM, fN j
	_, _ = cO, dv
	aJ = 0
	b4 = m.G0
	c = b4 - 144
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8152, 4)))
	if aK == aJ {
		goto k
	}
	w = aK
G:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	if b5 != l1 {
		goto H
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1240, 4)))
	e = w + 1200
	S = b6
I:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b7 == l2 {
		goto J
	}
	aM = 0
	Fn52178(m, 1610, aM, aM)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	aI = 1
l:
	m.G0 = c + 144
	return aI
k:
	e = aJ
	S = 0
	goto I
H:
	aL = *I(p.Add(a, v(u(w))+4))
	if aL != 0 {
		w = aL
		goto G
	}
	goto k
J:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if u(T) <= u(aN) {
		aR = 7
		goto K
	}
	U = aN
	aO = 0
L:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aP = base.I32_popcnt(b9) + aO
	aQ = U + 4
	if u(aQ) < u(T) {
		U = aQ
		aO = aP
		goto L
	}
	aR = aP + 7
K:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 38, 1))))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cc = *I(p.Add(a, v(u(l4))+8))
	cd = Fn25460(m, l1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	cf = *I(p.Add(a, v(u(l0))+1492))
	f = Fn44229(m, cf, l1, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = l3
	b2 = 0
	*J(p.Add(a, v(u(c))+132)) = b2
	*J(p.Add(a, v(u(c))+120)) = b2
	if l8 == 0 {
		goto c
	}
	if l7 != 2 {
		goto c
	}
	aS = Fn45042(m, l3, l6-l3, e, c+132, c+120)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+140)) = aS
	if aS == 0 {
		goto d
	}
	if l9 != 0 {
		goto c
	}
	fI = *J(p.Add(a, v(u(c))+120))
	if fI&1 == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1824, 4)))
	if F != 0 {
		goto M
	}
	X = 0
m:
	if X == 0 {
		goto N
	}
	Fn28200(m, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
c:
	o = *I(p.Add(a, v(u(c))+140))
	if u(l6) < u(o) {
		goto O
	}
	ac = i(u(aR+base.I32_popcnt(cb&(cc^-1))) >> 3)
	if u(ac) <= u(l6-o) {
		goto P
	}
O:
	a0 = 0
	Fn52178(m, 1610, a0, a0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
d:
	E = 1
i:
	if f == 0 {
		aI = E
		goto l
	}
	aH = E
n:
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(fF)), 4, 4)))
	m.T0[fG].(func(*base.Module, i))(m, f)
	a = m.M
	fH = m.ExcPending
	if fH == 0 {
		aI = aH
		goto l
	}
b:
	return 0
e:
	aH = 1
	goto n
a:
	fB = i(m.ExcTag)
	fN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto Q
	}
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(fC)), 4, 4)))
	m.T0[fD].(func(*base.Module, i))(m, f)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto b
	}
Q:
	{
		m.ExcTag = u(fB)
		m.ExcVals[0] = v(fN)
		m.ExcPending = 1
	}
	goto b
M:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if u(V) <= u(aT) {
		goto R
	}
	W = aT
S:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if ci != 0 {
		goto T
	}
	aU = W + 4
	if !(u(V) <= u(aU)) {
		W = aU
		goto S
	}
R:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ck = *I(p.Add(a, v(u(F))+8))
	X = base.B2i32(cj&(ck^-1) != 0)
	goto m
T:
	X = 1
	goto m
N:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 16, 4)))
	m.T0[cn].(func(*base.Module, i, i))(m, c+24, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
U:
	cp = *I(p.Add(a, u(f)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 20, 4)))
	m.T0[cq].(func(*base.Module, i, i))(m, c+100, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+32))
	cs = *I(p.Add(a, v(u(c))+108))
	if Y != cs {
		goto V
	}
	ct = *I(p.Add(a, v(u(c))+28))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 4, 4)))
	cv = *I(p.Add(a, v(u(c))+104))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 4)))
	if cu == cw {
		goto o
	}
V:
	cx = *I(p.Add(a, v(u(c))+40))
	cy = *I(p.Add(a, v(u(c))+36))
	G = cx + cy
	if G == l2 {
		goto o
	}
	cz = *I(p.Add(a, v(u(e))+4))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz+G)), 0, 1))))
	if cA != 245 {
		goto p
	}
	cB = *I(p.Add(a, u(l4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB+i(u(G)>>3))), 0, 1))))
	if i(u(cC)>>(uint(G&7)%32))&1 == 0 {
		goto p
	}
	Z = 0
	cD = *I(p.Add(a, v(u(c))+28))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	if aa == Z {
		ab = Z
		goto q
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 364, 4)))
	if Y == cF {
		ab = Z
		goto q
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG+Y<<2)), 0, 4)))
	ab = cH
q:
	cI = Fn28191(m, l1, ab)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto e
	}
p:
	x = c + 24
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if aW == 0 {
		goto r
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 364, 4)))
	if aX == aY {
		goto r
	}
	n = aX + 1
W:
	*I(p.Add(a, v(u(x))+8)) = n
	if aY == n {
		goto X
	}
	aZ = 1
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 44, 4)))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>3)+cL)), 0, 1))))
	if i(u(cM)>>(uint(n&7)%32))&aZ != 0 {
		n = n + aZ
		goto W
	}
X:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	*I(p.Add(a, v(u(x))+12)) = cN + 1
r:
	goto U
Y:
	cO = Fn28198(m, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto c
o:
	goto Y
P:
	if (cd|(ca^-1))&1 != 0 {
		goto Z
	}
	cR = *I(p.Add(a, u(l4)))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 1))))
	a1 = 0
	*I(p.Add(a, v(u(c))+24)) = a1
	ad = o + ac
	ae = c + 24
	cT = *I(p.Add(a, v(u(e))+4))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT+a1)), 0, 1))))
	if af == 10 {
		goto aa
	}
	if af != 254 {
		ag = af
		goto s
	}
	cU = *I(p.Add(a, v(u(e))+12))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+0)), 0, 4)))
	a2 = i(u(cV) >> 8)
	if u(a2+-247) < 2 {
		goto ab
	}
	a3 = -2
ac:
	ag = a3
s:
	if ae != 0 {
		goto ad
	}
	a5 = 2
ae:
	if a5 == 0 {
		goto af
	}
	ah = 0
	Fn52178(m, 1610, ah, ah)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a6 = ah
ag:
	ai = a6
	a7 = cS & 1
ah:
	*I(p.Add(a, v(u(c))+140)) = ai
	if ai == 0 {
		goto d
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 16, 4)))
	m.T0[c2].(func(*base.Module, i, i))(m, c+80, f)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = m.G1
	q = a7
	a8 = 0
ai:
	c5 = *I(p.Add(a, u(f)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 20, 4)))
	m.T0[c6].(func(*base.Module, i, i))(m, c+60, f)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+88))
	c8 = *I(p.Add(a, v(u(c))+68))
	if K != c8 {
		goto aj
	}
	c9 = *I(p.Add(a, v(u(c))+84))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4)))
	db = *I(p.Add(a, v(u(c))+64))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 4, 4)))
	if da == dc {
		goto t
	}
aj:
	dd = *I(p.Add(a, v(u(c))+96))
	de = *I(p.Add(a, v(u(c))+92))
	h = dd + de
	if h == l2 {
		goto t
	}
	aj = 0
	df = *I(p.Add(a, v(u(c))+84))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	if ak == aj {
		L = aj
		goto u
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 364, 4)))
	if K == dh {
		L = 0
		goto u
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di+K<<2)), 0, 4)))
	L = dj
u:
	if S == 0 {
		y = aj
		goto ak
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk+K<<2)), 0, 4)))
	y = dl
ak:
	al = 0
	dm = i(*B(p.Add(a, v(u(c))+120)))
	if dm&1 == al {
		an = al
		goto v
	}
	dn = *I(p.Add(a, v(u(e))+4))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn+h)), 0, 1))))
	if do != 245 {
		an = al
		goto v
	}
	am = *I(p.Add(a, v(u(c))+136))
	a9 = 1
	*I(p.Add(a, v(u(c))+136)) = am + a9
	dp = *I(p.Add(a, v(u(c))+132))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp+i(u(am)>>3))), 0, 1))))
	an = i(u(dq)>>(uint(am&7)%32)) & a9
v:
	dr = *I(p.Add(a, u(l4)))
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(dr+i(u(h)>>3))), 0, 1))))
	if i(u(ds)>>(uint(h&7)%32))&1 == 0 {
		R = q
		goto j
	}
	if y != 0 {
		goto al
	}
	d = L
am:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(q)>>3))), 0, 1))))
	if i(u(dt)>>(uint(q&7)%32))&1 == 0 {
		goto an
	}
	ba = *I(p.Add(a, u(d)))
	if N == 0 {
		goto ao
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 136, 4)))
	dv = m.T0[du].(func(*base.Module, i) i)(m, d)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bb = 0
	bc = *I(p.Add(a, v(u(d))+12))
	if bc == bb {
		goto ap
	}
	bd = bc + bb
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	dz = dx | dy
	*B(p.Add(a, u(bd))) = b(dz)
g:
	ax = q + 1
	if y == 0 {
		R = ax
		goto j
	}
	b3 = 0
	*J(p.Add(a, v(u(c))+52)) = b3
	bB = 0
	*B(p.Add(a, v(u(c))+40)) = b(bB)
	*I(p.Add(a, v(u(c))+36)) = bB
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = b3
	Fn13800(m, c+24, L, y)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto w
	}
	Fn13799(m, c+24, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto w
	}
	fv = i(*B(p.Add(a, v(u(c))+40)))
	if fv != 1 {
		R = ax
		goto j
	}
	bW = 0
	*I(p.Add(a, v(u(c))+36)) = bW
	*B(p.Add(a, v(u(c))+40)) = b(bW)
	fw = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, fw)
	a = m.M
	R = ax
j:
	D = c + 80
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4)))
	if bY == 0 {
		goto x
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 364, 4)))
	if bZ == b0 {
		goto x
	}
	t = bZ + 1
aq:
	*I(p.Add(a, v(u(D))+8)) = t
	if b0 == t {
		goto ar
	}
	b1 = 1
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 44, 4)))
	fz = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>3)+fy)), 0, 1))))
	if i(u(fz)>>(uint(t&7)%32))&b1 != 0 {
		t = t + b1
		goto aq
	}
ar:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	*I(p.Add(a, v(u(D))+12)) = fA + 1
x:
	q = R
	a8 = h
	goto ai
Z:
	ai = o + ac
	a7 = 0
	goto ah
aa:
	ag = 14
	goto s
ab:
	a3 = a2
	goto ac
ad:
	cW = *I(p.Add(a, v(u(e))+12))
	a4 = 0
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW+a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a4
	cY = Fn52565(m, ag&255, ad, cX, l6-ad, 1, ae)
	a = m.M
	a5 = cY
	goto ae
af:
	c0 = *I(p.Add(a, v(u(c))+24))
	a6 = ad + c0
	goto ag
t:
	ay = a8
	z = q
y:
	fM = *J(p.Add(a, v(u(c))+120))
	eO = *I(p.Add(a, v(u(c))+136))
	A = eO
	g = ay + 1
as:
	if u(l2) <= u(g) {
		goto at
	}
	if fM&1 == 0 {
		az = A
		goto au
	}
	eP = *I(p.Add(a, v(u(e))+4))
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(eP+g)), 0, 1))))
	if eQ == 245 {
		goto av
	}
	bD = A
aw:
	az = bD
au:
	bE = 1
	eR = *I(p.Add(a, u(l4)))
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(eR+i(u(g)>>3))), 0, 1))))
	if i(u(eS)>>(uint(g&7)%32))&bE == 0 {
		A = az
		g = g + bE
		goto as
	}
	*I(p.Add(a, v(u(c))+136)) = az
	bF = 1
	bG = z + bF
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(z)>>3))), 0, 1))))
	if i(u(eT)>>(uint(z&7)%32))&bF != 0 {
		ay = g
		z = bG
		goto y
	}
	aA = *I(p.Add(a, v(u(c))+140))
	if u(aA) <= u(l6) {
		goto ax
	}
	bH = 0
	Fn52178(m, 1610, bH, bH)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto d
al:
	d = y
	goto am
an:
	if N == 0 {
		goto ay
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	dP = dN & (dO ^ -1)
	*B(p.Add(a, u(N))) = b(dP)
z:
	dS = *I(p.Add(a, v(u(e))+8))
	if dS != 0 {
		goto az
	}
	bj = 0
aA:
	ar = *I(p.Add(a, v(u(c))+140))
	if u(ar) <= u(l6) {
		goto aB
	}
	bk = 0
	Fn52178(m, 1610, bk, bk)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto e
ao:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 148, 4)))
	m.T0[dF].(func(*base.Module, i))(m, d)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c4+384)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 1756, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 52, 4)))
	ao = 1048
	ap = 0
	O = -40
aC:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(k[7]))), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(k[8]))), 0, 4)))
	if ao < aq {
		goto A
	}
	if bf+aq <= ao {
		goto A
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 4, 4)))
	bg = 2
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ+(ao-aq)<<(uint(bg)%32)+ap<<(uint(bg)%32))), 0, 4)))
	bi = dK
aD:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, u(c))) = dL
	Fn25222(m, be, 1, 1048, bi, c)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto g
ap:
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if dA != 1 {
		goto aE
	}
	dB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(dB)
	dC = m.G1
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC+384)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = dE
aE:
	goto g
aF:
	bi = 433701
	goto aD
A:
	bh = O + 4
	if bh != 0 {
		ap = bf + ap
		O = bh
		goto aC
	}
	goto aF
ay:
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if dQ != 1 {
		goto z
	}
	dR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(dR)
	goto z
az:
	dT = *I(p.Add(a, v(u(e))+12))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT+h<<2)), 0, 4)))
	bj = dU
	goto aA
aB:
	*I(p.Add(a, v(u(c))+24)) = 0
	as = c + 24
	dW = *I(p.Add(a, v(u(e))+4))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(dW+h)), 0, 1))))
	if at == 10 {
		goto aG
	}
	if at != 254 {
		au = at
		goto B
	}
	dX = *I(p.Add(a, v(u(e))+12))
	bl = 2
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX+h<<(uint(bl)%32))), 0, 4)))
	bm = i(u(dY) >> 8)
	if u(bm+-247) < u(bl) {
		goto aH
	}
	bn = -2
aI:
	au = bn
B:
	if as != 0 {
		goto aJ
	}
	bo = 2
aK:
	if bo == 0 {
		goto aL
	}
	bp = 0
	Fn52178(m, 1610, bp, bp)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto e
aG:
	au = 14
	goto B
aH:
	bn = bm
	goto aI
aJ:
	dZ = *I(p.Add(a, v(u(e))+12))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ+h<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 0
	d1 = Fn52565(m, au&255, ar, d0, l6-ar, 1, as)
	a = m.M
	bo = d1
	goto aK
aL:
	d3 = *I(p.Add(a, v(u(c))+24))
	d4 = *I(p.Add(a, u(d)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 296, 4)))
	d6 = m.T0[d5].(func(*base.Module, i) i)(m, d)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if u(d3) <= u(d6) {
		goto aM
	}
	bq = 0
	Fn52178(m, 1610, bq, bq)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto e
aM:
	if l9 == 0 {
		goto aN
	}
	d9 = *I(p.Add(a, v(u(c))+140))
	ea = *I(p.Add(a, v(u(c))+24))
	bA = d9 + ea
aO:
	*I(p.Add(a, v(u(c))+140)) = bA
	goto g
aN:
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))))
	if eb&16 != 0 {
		goto aP
	}
	ec = *I(p.Add(a, u(d)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 376, 4)))
	ee = m.T0[ed].(func(*base.Module, i) i)(m, d)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		goto h
	}
aP:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if eg == 0 {
		goto h
	}
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 1))))
	if eh&1 != 0 {
		goto h
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if ei != 1 {
		goto h
	}
	l = d + 180
	r = d + 160
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ej != 1 {
		goto aQ
	}
	br = 0
	*I(p.Add(a, v(u(l))+12)) = br
	*B(p.Add(a, v(u(l))+16)) = b(br)
	ek = *I(p.Add(a, u(l)))
	Fn9058(m, ek)
	a = m.M
	*J(p.Add(a, u(l))) = 0
aQ:
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, v(u(l))+8)) = fJ
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	*B(p.Add(a, v(u(l))+16)) = b(el)
	fK = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(l))) = fK
	bs = 0
	*I(p.Add(a, v(u(r))+12)) = bs
	*B(p.Add(a, v(u(r))+16)) = b(bs)
	*J(p.Add(a, u(r))) = 0
	em = 0
	*B(p.Add(a, v(u(d))+200)) = b(em)
h:
	if an == 0 {
		goto aR
	}
	en = Fn11026(m, d, c+140)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		goto e
	}
	goto g
aR:
	if l7 != 2 {
		goto f
	}
	ep = *I(p.Add(a, u(d)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 168, 4)))
	er = m.T0[eq].(func(*base.Module, i) i)(m, d)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 245 {
		goto f
	}
	P = *I(p.Add(a, v(u(d))+24))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 1828, 4)))
	if av == 0 {
		goto f
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(et+i(u(bt)>>3))), 0, 1))))
	if i(u(eu)>>(uint(bt&7)%32))&1 == 0 {
		by = av
		goto aS
	}
	bu = *I(p.Add(a, v(u(P))+1828))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 36, 4)))
	aw = i(*H(p.Add(a, v(u(d))+104)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ev+aw<<2)), 0, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	if ew == 0 {
		goto aT
	}
	*I(p.Add(a, v(u(bv))+8)) = 0
aT:
	ex = *I(p.Add(a, u(bu)))
	bw = ex + i(u(aw)>>3)
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	ez = ey & base.I32_rotl(i(-2), aw&7)
	*B(p.Add(a, u(bw))) = b(ez)
	bx = *I(p.Add(a, v(u(P))+1828))
	if bx == 0 {
		goto f
	}
	by = bx
aS:
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 16, 4)))
	bz = i(*H(p.Add(a, v(u(d))+104)))
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(eA+i(u(bz)>>3))), 0, 1))))
	if i(u(eB)>>(uint(bz&7)%32))&1 == 0 {
		goto f
	}
	Fn28203(m, P, d)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
f:
	eD = *I(p.Add(a, v(u(d))+4))
	eE = *I(p.Add(a, v(u(c))+140))
	eF = *I(p.Add(a, u(d)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 284, 4)))
	eH = m.T0[eG].(func(*base.Module, i, i, i, i) i)(m, d, eD, eE, bj)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bA = eH
	goto aO
w:
	eL = i(m.ExcTag)
	fL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if eM != 1 {
		goto aU
	}
	bC = 0
	*I(p.Add(a, v(u(c))+36)) = bC
	*B(p.Add(a, v(u(c))+40)) = b(bC)
	eN = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, eN)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
aU:
	{
		m.ExcTag = u(eL)
		m.ExcVals[0] = v(fL)
		m.ExcPending = 1
	}
	goto a
aV:
	ft = *I(p.Add(a, v(u(c))+140))
	fu = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+140)) = ft + fu
	ay = g
	z = bG
	goto y
at:
	aE = *I(p.Add(a, v(u(c))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aE
	*I(p.Add(a, v(u(c))+136)) = A
	Q = 0
	if l8 == Q {
		E = Q
		goto i
	}
	if l7 != 1 {
		E = Q
		goto i
	}
	bN = Fn45042(m, aE, l6-aE, e, c+132, c+120)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+140)) = bN
	if bN == 0 {
		goto d
	}
	e3 = i(*B(p.Add(a, v(u(c))+120)))
	if e3&1 == 0 {
		E = Q
		goto i
	}
	e4 = *I(p.Add(a, u(f)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e4)), 16, 4)))
	m.T0[e5].(func(*base.Module, i, i))(m, c+24, f)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *I(p.Add(a, v(u(c))+132))
C:
	e8 = *I(p.Add(a, u(f)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 20, 4)))
	m.T0[e9].(func(*base.Module, i, i))(m, c+4, f)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+32))
	fb = *I(p.Add(a, v(u(c))+12))
	if aF != fb {
		goto aW
	}
	fc = *I(p.Add(a, v(u(c))+28))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 4, 4)))
	fe = *I(p.Add(a, v(u(c))+8))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 4, 4)))
	if fd == ff {
		goto aX
	}
aW:
	fg = *I(p.Add(a, v(u(c))+40))
	fh = *I(p.Add(a, v(u(c))+36))
	bO = fg + fh
	if bO != l2 {
		goto aY
	}
aX:
	aH = 0
	goto n
av:
	bD = A + 1
	goto aw
ax:
	*I(p.Add(a, v(u(c))+24)) = 0
	aB = c + 24
	eV = *I(p.Add(a, v(u(e))+4))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(eV+g)), 0, 1))))
	if aC == 10 {
		goto aZ
	}
	if aC != 254 {
		aD = aC
		goto D
	}
	eW = *I(p.Add(a, v(u(e))+12))
	bI = 2
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW+g<<(uint(bI)%32))), 0, 4)))
	bJ = i(u(eX) >> 8)
	if u(bJ+-247) < u(bI) {
		goto a0
	}
	bK = -2
a1:
	aD = bK
D:
	if aB != 0 {
		goto a2
	}
	bL = 2
a3:
	if bL == 0 {
		goto aV
	}
	bM = 0
	Fn52178(m, 1610, bM, bM)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto d
aZ:
	aD = 14
	goto D
a0:
	bK = bJ
	goto a1
a2:
	eY = *I(p.Add(a, v(u(e))+12))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY+g<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = 0
	e0 = Fn52565(m, aD&255, aA, eZ, l6-aA, 1, aB)
	a = m.M
	bL = e0
	goto a3
aY:
	fi = *I(p.Add(a, v(u(e))+4))
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(fi+bO)), 0, 1))))
	if fj != 245 {
		goto E
	}
	aG = *I(p.Add(a, v(u(c))+136))
	bP = 1
	*I(p.Add(a, v(u(c))+136)) = aG + bP
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(e7+i(u(aG)>>3))), 0, 1))))
	if i(u(fk)>>(uint(aG&7)%32))&bP == 0 {
		goto E
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 4)))
	bQ = fm + i(u(aF)>>3)
	fn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	fo = i(j(fn) | j(i(1)<<(uint(aF&7)%32)))
	*B(p.Add(a, u(bQ))) = b(fo)
E:
	C = c + 24
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 4)))
	if bS == 0 {
		goto F
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(fp)), 364, 4)))
	if bT == bU {
		goto F
	}
	s = bT + 1
a4:
	*I(p.Add(a, v(u(C))+8)) = s
	if bU == s {
		goto a5
	}
	bV = 1
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 44, 4)))
	fr = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>3)+fq)), 0, 1))))
	if i(u(fr)>>(uint(s&7)%32))&bV != 0 {
		s = s + bV
		goto a4
	}
a5:
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	*I(p.Add(a, v(u(C))+12)) = fs + 1
F:
	goto C
	goto C
}
func Fn58762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var av u
	a := m.M
	var bp, c8, c, bq, br, aw, c9, ax, da, bs, db, bt, dc, bu, dd, ay i
	var de, ag, az, df, dg, bv, bw, dh, aA, aB, di, dj, bx, dk, by, dl i
	var bz, aC, dm, aD, z, bA, bB, dn, bC, aE, do, aF, dp, bD, dq, bE i
	var dr, bF, ds, aG, dt, ah, aH, du, dv, bG, bH, dw, aI, aJ, dx, dy i
	var bI, dz, bJ, dA, bK, aK, dB, aL, O, Y, dC, bL, bM, dD, dE, bN i
	var ai, aM, dF, dG, dH, dI, dJ, dK, bO, dL, dM, bP, dN, dO, dP, bQ i
	var aN, dQ, aO, dR, dS, dT, dU, dV, dW, dX, dY, bR, dZ, bS, d0, d1 i
	var d2, aP, e, q, A, P, aQ, f, r, C, Q, d3, bT, d4, bU, g i
	var bV, aR, aS, bW, s, R, d5, d6, d7, d8, d9, ea, aj, bX, bY, bZ i
	var eb, ec, ed, ee, ef, eg, b0, D, E, d, Z, t, T, eh, ei, ej i
	var ek, el, em, ak, b1, b2, b3, en, eo, ep, eq, er, es, b4, F, G i
	var l, w, V, et, eu, ev, ew, ex, ey, al, b5, b6, b7, ez, eA, eB i
	var eC, eD, eE, b8, x, K, b9, aa, ca, cb, eF, cc, eG, o, eH, eI i
	var eJ, cd, eK, ab, ce, eL, cf, eM, eN, eO, cg, ac, eP, ch, eQ, ci i
	var am, aT, eR, eS, cj, eT, eU, ck, cl, aU, cm, aV, eV, eW, aW, aX i
	var aY, eX, eY, eZ, aZ, cn, co, e0, e1, e2, e3, e4, e5, e6, e7, e8 i
	var a0, e9, fa, fb, fc, fd, fe, an, cp, ff, a1, cq, a2, fg, cr, ad i
	var y, fh, fi, fj, fk, fl, fm, fn, fo, fp, ae, cs, ct, cu, ao, cv i
	var cw, cx, cy, cz, a3, a4, cA, a5, a6, a7, a8, ap, cB, aq, fq, fr i
	var fs, ft, cC, ar, a9, ba, cD, cE, bb, fu, fv, bc, bd, cF, fw, fx i
	var af, fy, fz, be, fA, fB, cG, cH, fC, cI, as, fD, at, cJ, bf, cK i
	var bg, bh, cL, bi, fE, fF, bj, bk, n, cM, cN, cO, cP, bl, fG, fH i
	var cQ, au, cR, cS, fI, cT, fJ, fK, bm, fL, cU, cV, fM, cW, fN, bn i
	var cX, bo, fO, cY, cZ, fP i
	var fQ, fR, fS, fT, fU, fV, c0, fW, fX, fY, fZ, f0, f1, c1, c2, c3 j
	var f2, f3, W, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg j
	var gh, gi, gj, c4, L, gk, gl, gm, gn, c5, X, gp, gq, gr, gs, gt j
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, c6, N, gF, gG, gH j
	var gI, c7, gJ, gK, gL j
	_, _, _, _, _, _, _, _ = dE, dK, dR, dV, eQ, e4, e9, fd
	bp = 0
	c8 = m.G0
	c = c8 - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if bq&64 == bp {
		goto A
	}
	br = i(u(bq)>>16) & 4095
	if br != 0 {
		aD = br
		goto m
	}
	aw = *I(p.Add(a, v(u(l3))+20))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 49, 1))))
	if c9&128 != 0 {
		goto B
	}
	ax = -3
C:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 52, 4)))
	bs = i(u(da)>>10) & 1023
	db = i(*B(p.Add(a, v(u(l3))+32)))
	if db&64 == 0 {
		goto D
	}
	bt = -1
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	bu = dc & 1023
	if bu == 0 {
		aA = bt
		goto h
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 64, 4)))
	ay = 24
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	ag = de
	az = 0
E:
	df = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+8)), 0, 2))))
	if df&4095 != 0 {
		goto n
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if dg != dd+ax*ay+bs*ay+ay {
		goto n
	}
	aB = az
F:
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 47, 1))))
	if di&4 == 0 {
		aC = aB
		goto G
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	bx = dj + aB*12
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 16, 4)))
	dl = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 2))))
	if dl&4095 != 0 {
		goto H
	}
	bz = by & 32767
I:
	aC = bz
G:
	if aC != 0 {
		goto J
	}
	aD = 0
m:
	z = l2 + aD
	fQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	fR = j(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	fS = j(*B(p.Add(a, v(u(z))+10)))
	fT = j(*B(p.Add(a, v(u(z))+9)))
	fU = j(*B(p.Add(a, v(u(z))+8)))
	bA = i(*S(p.Add(a, v(u(z))+6)))
	fV = j(*B(p.Add(a, v(u(z))+7)))
	bB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = bB
	if bA < bB {
		goto b
	}
	dn = i(*H(p.Add(a, v(u(l3))+34)))
	bC = dn & 4095
	if bC != 0 {
		aL = bC
		goto o
	}
	aE = *I(p.Add(a, v(u(l3))+20))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 49, 1))))
	if do&128 != 0 {
		goto K
	}
	aF = -3
L:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 52, 4)))
	bD = i(u(dp)>>10) & 1023
	dq = i(*B(p.Add(a, v(u(l3))+32)))
	if dq&64 == 0 {
		goto M
	}
	bE = -1
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	bF = dr & 1023
	if bF == 0 {
		aI = bE
		goto i
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	aG = 24
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	ah = dt
	aH = 0
N:
	du = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+8)), 0, 2))))
	if du&4095 != 0 {
		goto p
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if dv != ds+aF*aG+bD*aG+aG {
		goto p
	}
	aJ = aH
O:
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 47, 1))))
	if dx&4 == 0 {
		aK = aJ
		goto P
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	bI = dy + aJ*12
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 16, 4)))
	dA = i(*H(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 2))))
	if dA&4095 != 0 {
		goto Q
	}
	bK = bJ & 32767
R:
	aK = bK
P:
	if aK != 0 {
		goto S
	}
	aL = 0
o:
	c0 = 8
	O = l2 + aL
	fW = j(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1, 1))))
	fX = j(*B(p.Add(a, u(O))))
	fY = j(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 2, 1))))
	fZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 3, 1))))
	f0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 1))))
	f1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 5, 1))))
	c1 = base.I64_extend_i32_u(i(518033))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	dC = 8
	bL = Y + dC
	bM = *I(p.Add(a, v(u(l3))+20))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 48, 4)))
	dE = base.AtomicFence(m)
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(8), 4)))))
	if bN < 1 {
		goto T
	}
	ai = bN
U:
	av++
	if av&16383 == 0 {
		base.SpinRelax()
	}
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bL, i(0), 4))), base.Ui32(ai), base.Ui32(ai+-1)))
	if aM == ai {
		goto V
	}
	if 0 < aM {
		ai = aM
		goto U
	}
T:
	c2 = c1 | 10432475561984
	*J(p.Add(a, v(u(c))+16)) = c2
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = c2
	Fn58609(m, bL, 0, c+16)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
W:
	c3 = fV<<40 | base.I64_extend_i32_u(bA)&255<<48 | fU<<32 | fT<<24 | fS<<16 | fR | fQ<<(uint(c0)%64)
	bO = dD & 256
	dL = 0
	dM = *I(p.Add(a, k[9]))
	bP = Fn54279(m, dM+104, fW<<32|fX<<40|fY<<24|fZ<<16|f0<<(uint(c0)%64)|f1, bM+20)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if bP != 0 {
		bQ = dL
		goto X
	}
	dO = Fn58763(m, c3, l5, base.B2i32(bO != 0))
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bQ = dO
X:
	aN = *I(p.Add(a, k[9]))
	dQ = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(dQ+376)), 0, 4)))
	dR = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, aN, i(28), 4))), base.Ui32(aO)))
	dS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aN, i(8), 4))), base.Ui32(i(1))))
	if dS|268435456 != -1 {
		goto Y
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 36, 4)))
	Fn57688(m, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = 0
	dW = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = dW + 1
Y:
	if bP == 0 {
		bR = bQ
		goto q
	}
	if l9&1 != 0 {
		goto Z
	}
	cZ = 0
aa:
	m.G0 = c + 80
	return cZ
r:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cZ = 1
	goto aa
V:
	dH = 2429
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 58, 2))) = h(dH)
	*I(p.Add(a, v(u(Y))+48)) = 518033
	dI = m.G1
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI+376)), 0, 4)))
	dK = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, Y, i(28), 4))), base.Ui32(dJ)))
	goto W
A:
	Fn58989(m, 1471016, 518033, 2474)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ax = -2
	goto C
h:
	aB = aA
	goto F
D:
	bw = 0
	dh = Fn54283(m, l3, bs+1+ax, bw, bw)
	a = m.M
	aA = dh
	goto h
n:
	bv = az + 1
	if bu != bv {
		ag = ag + 12
		az = bv
		goto E
	}
	aA = bt
	goto h
H:
	bz = i(u(by) >> 16)
	goto I
J:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l4+aC<<2)), 8, 4)))
	aD = dm & 268435455
	goto m
K:
	aF = -2
	goto L
i:
	aJ = aI
	goto O
M:
	bH = 0
	dw = Fn54283(m, l3, bD+1+aF, bH, bH)
	a = m.M
	aI = dw
	goto i
p:
	bG = aH + 1
	if bF != bG {
		ah = ah + 12
		aH = bG
		goto N
	}
	aI = bE
	goto i
Q:
	bK = i(u(bJ) >> 16)
	goto R
S:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l4+aK<<2)), 8, 4)))
	aL = dB & 268435455
	goto o
a:
	return 0
q:
	dZ = 0
	*B(p.Add(a, v(u(c))+30)) = b(dZ)
	bS = Fn58741(m, bR, c+60, c+32, c+31, c+48, c+40, c+30)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	d1 = *I(p.Add(a, v(u(l3))+20))
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(d1)), 8, 8)))
	if f2 != f3 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bS + 1
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	aP = c + 72
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	W = base.I64_extend_i32_u(q) & 255
	if q < 0 {
		goto ab
	}
	A = 1
	L = W
c:
	P = e + A
	*I(p.Add(a, u(aP))) = P
	gk = j(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	gl = j(*B(p.Add(a, v(u(P))+2)))
	gm = j(*B(p.Add(a, v(u(P))+1)))
	gn = j(*B(p.Add(a, u(P))))
	*I(p.Add(a, u(aP))) = P + 4
	c5 = gk | (gm<<16 | gn<<24 | gl<<8) | L<<32
	aQ = c + 72
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	X = base.I64_extend_i32_u(r) & 255
	if r < 0 {
		goto ac
	}
	C = 1
	N = X
d:
	Q = f + C
	*I(p.Add(a, u(aQ))) = Q
	gF = j(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	gG = j(*B(p.Add(a, v(u(Q))+2)))
	gH = j(*B(p.Add(a, v(u(Q))+1)))
	gI = j(*B(p.Add(a, u(Q))))
	*I(p.Add(a, u(aQ))) = Q + 4
	d3 = i(*B(p.Add(a, v(u(l3))+32)))
	if d3&64 == 0 {
		goto ad
	}
	bT = *I(p.Add(a, v(u(c))+72))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	bU = i(u(d4)>>13) & 1023
	if bU == 0 {
		cb = bT
		goto ae
	}
	g = bT
	bV = bU
af:
	aR = c + 72
	aS = c + 68
	bW = c + 64
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	R = s & 255
	if s < 0 {
		goto ag
	}
	D = 1
	E = R
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4))) = 0
	d = g + D
	Z = *I(p.Add(a, u(aS)))
	if Z == -16385 {
		goto ah
	}
	if Z != -1 {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = 0
	aa = d
j:
	ca = bV + -1
	if ca != 0 {
		g = aa
		bV = ca
		goto af
	}
	cb = aa
ae:
	eF = *I(p.Add(a, v(u(c))+60))
	cc = Fn58747(m, cb, l3, eF, c5, gF|(gH<<16|gI<<24|gG<<8)|N<<32, d2, l5, c+36, l10, c+30)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if cc == 0 {
		goto aj
	}
	o = *I(p.Add(a, v(u(c))+36))
	eH = Fn58425(m, l3, l4, o)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		goto ak
	}
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))))
	if eJ&32 == 0 {
		ad = o
		goto k
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if cd == 0 {
		ad = o
		goto k
	}
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	ab = eK + 36
	ce = cd
al:
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+-4)), 0, 1))))
	if eL != 1 {
		goto am
	}
	cf = -8
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(ab+cf)), 0, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	eO = i(*S(p.Add(a, base.MemoryEA(m, v(u(eM+eN+cf)), 0, 1))))
	if eO < 0 {
		goto an
	}
am:
	cg = ce + -1
	if cg != 0 {
		ab = ab + 96
		ce = cg
		goto al
	}
	ad = o
k:
	y = Fn58298(m, l2, l3, l4, l5)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn58436(m, y, l3, ad, l5)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *I(p.Add(a, v(u(l3))+20))
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(fj)), 48, 1))))
	if fk&1 == 0 {
		goto ao
	}
	fl = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	fn = i(*H(p.Add(a, v(u(y))+2)))
	fo = Fn57935(m, l3, fl&7, fm, fn, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	a9 = fo
ap:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	cE = (a9 + 7) & -8
	gK = j(*U(p.Add(a, v(u(ba))+28)))
	if v(base.I64_extend_i32_u(cD)+base.I64_extend_i32_u(cE)) <= v(gK) {
		bc = ba
		bd = cD
		goto s
	}
	bb = Fn59052(m, l5, a9)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if bb != 0 {
		goto aq
	}
	cF = 0
ar:
	fw = Fn57936(m, cF, l3, y)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*I(p.Add(a, u(l6))) = fw
	af = ad
as:
	if l9&2 == 0 {
		goto at
	}
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	fz = *I(p.Add(a, v(u(l3))+20))
	be = 0
	Fn58437(m, fy, fz, af, be, be, be)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
au:
	fB = i(*B(p.Add(a, v(u(c))+32)))
	if fB&1 != 0 {
		goto t
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if cG != 0 {
		bm = cG
		goto u
	}
	cH = *I(p.Add(a, v(u(l3))+20))
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 60, 4)))
	cI = 1023
	as = fC & cI
	fD = *I(p.Add(a, v(u(cH))+52))
	at = i(u(fD)>>10) & cI
	cJ = (as + at) * 20
	bf = cJ + 28
	cK = (cJ + 35) & 131064
	if l7 != 0 {
		goto av
	}
	bg = l5
aw:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 40, 4)))
	gL = j(*U(p.Add(a, v(u(bh))+28)))
	if v(base.I64_extend_i32_u(cK)+base.I64_extend_i32_u(cL)) <= v(gL) {
		bj = bh
		bk = cL
		goto v
	}
	bi = Fn59052(m, bg, bf)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if bi != 0 {
		goto ax
	}
	n = 0
ay:
	if bf == 0 {
		goto az
	}
	base.MemoryFill(m, n, i(0), bf)
az:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 2))) = h(as)
	*H(p.Add(a, v(u(n))+2)) = h(at)
	cM = 0
	*H(p.Add(a, u(n))) = h(cM)
	cN = n + 28
	*I(p.Add(a, v(u(n))+8)) = cN
	*H(p.Add(a, v(u(n))+4)) = h(at)
	*I(p.Add(a, u(l8))) = n
	if as != 0 {
		goto aA
	}
	cO = cM
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = cO
	if as == 0 {
		bm = n
		goto u
	}
	cP = 0
	bl = 8
aC:
	fG = *I(p.Add(a, v(u(n))+8))
	fH = i(*H(p.Add(a, v(u(n))+2)))
	cQ = 20
	au = fG + fH*cQ + bl
	cR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(au+4)), 0, 4))) = cR
	cS = au + 8
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	*I(p.Add(a, u(cS))) = fI & -256
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(au+-4)), 0, 1))) = b(cR)
	cT = cP + 1
	fJ = i(*H(p.Add(a, v(u(n))+12)))
	if u(cT) < u(fJ) {
		cP = cT
		bl = bl + cQ
		goto aC
	}
	fK = *I(p.Add(a, u(l8)))
	bm = fK
u:
	fL = *I(p.Add(a, v(u(l3))+20))
	cU = 0
	if l7 != 0 {
		goto aD
	}
	cV = l5
aE:
	Fn58764(m, fL, cc, bm, l9&1, cU, cU, cV)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
t:
	if af == 0 {
		goto b
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	if cW == 0 {
		goto b
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4)))
	bn = fN + 60
	cX = cW
aF:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if bo == 0 {
		goto aG
	}
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4))) = fO
aG:
	cY = cX + -1
	if cY != 0 {
		bn = bn + 96
		cX = cY
		goto aF
	}
	goto b
Z:
	dX = Fn58763(m, c3, l5, base.B2i32(bO != 0))
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bR = dX
	goto q
ab:
	if !(4294967231 < u(q)) {
		f4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		A = 2
		L = W<<8&16128 | f4
		goto c
	}
	if !(4294967263 < u(q)) {
		f5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		f6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		A = 3
		L = f5<<8 | W<<16&2031616 | f6
		goto c
	}
	if 4294967279 < u(q) {
		goto aH
	}
	f7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	f8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	f9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	c4 = f7<<16 | W<<24&251658240 | f8<<8 | f9
aI:
	A = 4
	L = c4
	goto c
aH:
	if !(4294967287 < u(q)) {
		ga = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		gb = j(*B(p.Add(a, v(u(e))+1)))
		gc = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		gd = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
		A = 5
		L = ga<<16 | gb<<24 | gc<<8 | gd
		goto c
	}
	if !(4294967291 < u(q)) {
		ge = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		A = 2
		L = W<<8 | ge | 4294966272
		goto c
	}
	if !(4294967293 < u(q)) {
		gf = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		gg = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		A = 3
		L = W<<16 | gf<<8 | gg | 4294836224
		goto c
	}
	gh = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	gi = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	gj = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	c4 = gh<<16 | gi<<8 | gj | 4278190080
	goto aI
ac:
	if !(4294967231 < u(r)) {
		gp = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
		C = 2
		N = X<<8&16128 | gp
		goto d
	}
	if !(4294967263 < u(r)) {
		gq = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
		gr = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
		C = 3
		N = gq<<8 | X<<16&2031616 | gr
		goto d
	}
	if 4294967279 < u(r) {
		goto aJ
	}
	gs = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	gt = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	gu = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	c6 = gs<<16 | X<<24&251658240 | gt<<8 | gu
aK:
	C = 4
	N = c6
	goto d
aJ:
	if !(4294967287 < u(r)) {
		gv = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
		gw = j(*B(p.Add(a, v(u(f))+1)))
		gx = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
		gy = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
		C = 5
		N = gv<<16 | gw<<24 | gx<<8 | gy
		goto d
	}
	if !(4294967291 < u(r)) {
		gz = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
		C = 2
		N = X<<8 | gz | 4294966272
		goto d
	}
	if !(4294967293 < u(r)) {
		gA = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
		gB = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
		C = 3
		N = X<<16 | gA<<8 | gB | 4294836224
		goto d
	}
	gC = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	gD = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	gE = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	c6 = gC<<16 | gD<<8 | gE | 4278190080
	goto aK
w:
	e5 = *I(p.Add(a, k[9]))
	e6 = *I(p.Add(a, v(u(l3))+20))
	e7 = Fn54279(m, e5+104, c5, e6+20)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	a0 = *I(p.Add(a, k[9]))
	e9 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, a0, i(28), 4))), base.Ui32(aO)))
	fa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, a0, i(8), 4))), base.Ui32(i(1))))
	if fa|268435456 != -1 {
		goto aL
	}
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 36, 4)))
	Fn57688(m, fb)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 0
	fe = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = fe + 1
aL:
	an = *I(p.Add(a, v(u(c))+36))
	if e7 == 0 {
		ad = an
		goto k
	}
	if an == 0 {
		goto b
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 4)))
	if cp == 0 {
		goto b
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 28, 4)))
	a1 = ff + 60
	cq = cp
aM:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		goto aN
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4))) = fg
aN:
	cr = cq + -1
	if cr != 0 {
		a1 = a1 + 96
		cq = cr
		goto aM
	}
	goto b
aO:
	e3 = 2568
	*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 58, 2))) = h(e3)
	*I(p.Add(a, v(u(ac))+48)) = 518033
	e4 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, ac, i(28), 4))), base.Ui32(aO)))
	goto w
aj:
	Fn58989(m, 207463, 518033, 2545)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn58989(m, 1471016, 518033, 733)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if !(4294967231 < u(s)) {
		d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		D = 2
		E = R<<8&16128 | d5
		goto e
	}
	if !(4294967263 < u(s)) {
		d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		D = 3
		E = d6<<8 | R<<16&2031616 | d7
		goto e
	}
	if 4294967279 < u(s) {
		goto aP
	}
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	b0 = d8<<16 | R<<24&251658240 | d9<<8 | ea
aQ:
	D = 4
	E = b0
	goto e
aP:
	if !(4294967287 < u(s)) {
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 4)))
		bX = 24
		bY = 65280
		bZ = 8
		D = 5
		E = aj<<(uint(bX)%32) | aj&bY<<(uint(bZ)%32) | (i(u(aj)>>(uint(bZ)%32))&bY | i(u(aj)>>(uint(bX)%32)))
		goto e
	}
	if !(4294967291 < u(s)) {
		eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		D = 2
		E = R<<8 | eb | -1024
		goto e
	}
	if !(4294967293 < u(s)) {
		ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
		D = 3
		E = R<<16 | ec<<8 | ed | -131072
		goto e
	}
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	b0 = ee<<16 | ef<<8 | eg | -16777216
	goto aQ
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = d
	if u(Z) < 4294950911 {
		goto aR
	}
	aa = d + (Z+16385)&-12289
	goto j
ah:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	T = t & 255
	if t < 0 {
		goto aS
	}
	F = 1
	G = T
f:
	*I(p.Add(a, u(bW))) = G
	l = d + F
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	V = w & 255
	if w < 0 {
		goto aT
	}
	x = V
	K = 1
g:
	*I(p.Add(a, u(aS))) = x + -16385
	b9 = l + K
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = b9
	aa = b9 + x&-12289
	goto j
aS:
	if !(4294967231 < u(t)) {
		eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		F = 2
		G = T<<8&16128 | eh
		goto f
	}
	if !(4294967263 < u(t)) {
		ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		F = 3
		G = ei<<8 | T<<16&2031616 | ej
		goto f
	}
	if 4294967279 < u(t) {
		goto aU
	}
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	b4 = ek<<16 | T<<24&251658240 | el<<8 | em
aV:
	F = 4
	G = b4
	goto f
aU:
	if !(4294967287 < u(t)) {
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		b1 = 24
		b2 = 65280
		b3 = 8
		F = 5
		G = ak<<(uint(b1)%32) | ak&b2<<(uint(b3)%32) | (i(u(ak)>>(uint(b3)%32))&b2 | i(u(ak)>>(uint(b1)%32)))
		goto f
	}
	if !(4294967291 < u(t)) {
		en = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		F = 2
		G = T<<8 | en | -1024
		goto f
	}
	if !(4294967293 < u(t)) {
		eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		F = 3
		G = T<<16 | eo<<8 | ep | -131072
		goto f
	}
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	b4 = eq<<16 | er<<8 | es | -16777216
	goto aV
aT:
	if !(4294967231 < u(w)) {
		et = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
		x = V<<8&16128 | et
		K = 2
		goto g
	}
	if !(4294967263 < u(w)) {
		eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
		ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
		x = eu<<8 | V<<16&2031616 | ev
		K = 3
		goto g
	}
	if 4294967279 < u(w) {
		goto aW
	}
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	b8 = ew<<16 | V<<24&251658240 | ex<<8 | ey
aX:
	x = b8
	K = 4
	goto g
aW:
	if !(4294967287 < u(w)) {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 4)))
		b5 = 24
		b6 = 65280
		b7 = 8
		x = al<<(uint(b5)%32) | al&b6<<(uint(b7)%32) | (i(u(al)>>(uint(b7)%32))&b6 | i(u(al)>>(uint(b5)%32)))
		K = 5
		goto g
	}
	if !(4294967291 < u(w)) {
		ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
		x = V<<8 | ez | -1024
		K = 2
		goto g
	}
	if !(4294967293 < u(w)) {
		eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
		eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
		x = V<<16 | eA<<8 | eB | -131072
		K = 3
		goto g
	}
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	b8 = eC<<16 | eD<<8 | eE | -16777216
	goto aX
aR:
	aa = d + Z
	goto j
ak:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	cj = l4 + 8
	eT = *I(p.Add(a, v(u(l4))+4))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(cj+eT<<2)), 0, 4)))
	ck = eS&1073741823 + eU&268435455
	cl = (ck + 7) & 2147483640
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	gJ = j(*U(p.Add(a, v(u(aU))+28)))
	if v(base.I64_extend_i32_u(cl)+base.I64_extend_i32_u(cm)) <= v(gJ) {
		aW = aU
		aX = cm
		goto x
	}
	aV = Fn59052(m, l5, ck)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if aV != 0 {
		goto aY
	}
	aY = 0
aZ:
	eX = *I(p.Add(a, v(u(l4))+4))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(cj+eX<<2)), 0, 4)))
	eZ = *I(p.Add(a, v(u(l4))+8))
	aZ = eZ & 1073741823
	cn = eY&268435455 + aZ
	if cn == 0 {
		goto a0
	}
	base.MemoryCopy(m, aY, l2-aZ, cn)
a0:
	co = aY + aZ
	*I(p.Add(a, u(l6))) = co
	Fn58426(m, co, l3, l4, o, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	af = o
	goto as
an:
	ac = *I(p.Add(a, k[9]))
	eP = 8
	ch = ac + eP
	eQ = base.AtomicFence(m)
	ci = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(8), 4)))))
	if ci < 1 {
		goto a1
	}
	am = ci
a2:
	av++
	if av&16383 == 0 {
		base.SpinRelax()
	}
	aT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ch, i(0), 4))), base.Ui32(am), base.Ui32(am+-1)))
	if aT == am {
		goto aO
	}
	if 0 < aT {
		am = aT
		goto a2
	}
a1:
	c7 = c1 | 11029476016128
	*J(p.Add(a, v(u(c))+8)) = c7
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = c7
	Fn58609(m, ch, 0, c+8)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto w
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 40, 4))) = aX + cl
	aY = aW + aX
	goto aZ
aY:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aW = aV
	aX = eW
	goto x
ao:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 2))))
	if ae != 0 {
		goto a3
	}
	cs = 0
	a8 = cs
	ap = cs
y:
	cB = ae << (uint(base.B2i32(127 < u(ap))|a8) % 32)
	aq = i(j(cB) + j(i(6)))
	fq = i(*B(p.Add(a, u(y))))
	if fq&3 != 0 {
		ar = aq
		goto l
	}
	fr = i(*B(p.Add(a, v(u(l3))+32)))
	if fr&64 == 0 {
		ar = aq
		goto l
	}
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 47, 1))))
	if fs&6 == 0 {
		ar = aq
		goto l
	}
	ft = *I(p.Add(a, v(u(l3))+40))
	if u(i(u(ft)>>10)&1023) <= u(ae) {
		goto a4
	}
	cC = aq
a5:
	ar = cC
l:
	a9 = ar + ap
	goto ap
a3:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	cu = ae
	ao = ct + 16
	cv = 0
a6:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-8)), 0, 4)))
	if cw != -1 {
		a3 = cw
		goto z
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cy = cx & 255
	if 16 < u(cy) {
		goto r
	}
	cz = i(1) << (uint(cy) % 32)
	if cz&42828 == 0 {
		goto a7
	}
	a3 = i(u(cx)>>8) & 65535
z:
	a4 = a3 + cv
	cA = cu + -1
	if cA != 0 {
		cu = cA
		ao = ao + 20
		cv = a4
		goto a6
	}
	a5 = ae + -1
	a6 = ct + 4
a8:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	if a7 != 0 {
		a8 = a7
		ap = a4
		goto y
	}
	if a5 != 0 {
		a5 = a5 + -1
		a6 = a6 + 20
		goto a8
	}
	a8 = a7
	ap = a4
	goto y
a7:
	if cz&88114 == 0 {
		goto r
	}
	a3 = 0
	goto z
a4:
	cC = i(j(cB) + j(i(7)))
	goto a5
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 4))) = bd + cE
	cF = bc + bd
	goto ar
aq:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4)))
	bc = bb
	bd = fv
	goto s
at:
	if l8 == 0 {
		goto t
	}
	goto au
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 4))) = bk + cK
	n = bj + bk
	goto ay
av:
	bg = l7
	goto aw
ax:
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 40, 4)))
	bj = bi
	bk = fF
	goto v
aA:
	cO = cN + at*20
	goto aB
aD:
	cV = l7
	goto aE
}
func Fn60976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e5, c, k, e6, e7, e8, e9, an, fa, b7, fb, fc, fd, fe, b8, ff i
	var b9, fg, fh, fi, fj, ca, fk, aT, fl, ao, cb, aU, cc, fm, aV, cd i
	var aW, fn, fo, fp, fq, fr, ce, fs, aX, ft, ap, cf, aY, cg, fu, aZ i
	var ch, a0, fv, fw, fx, ci, fy, a1, fz, aq, cj, a2, ck, fA, a3, cl i
	var a4, fB, fC, fD, cm, fE, a5, fF, ar, cn, a6, co, fG, a7, cp, a8 i
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, cq, cr, fR, cs, fS, a9 i
	var fT, as, ct, ba, cu, fU, bb, cv, bc, fV, fW, fX, cw, Q, fY, cx i
	var fZ, bd, f0, at, cy, be, cz, f1, bf, cA, bg, f2, f3, f4, f5, f6 i
	var f7, f8, f9, ga, cB, gb, gc, gd, cC, ge, cD, cE, gf, bh, cF, gg i
	var cG, cH, gh, cI, cJ, bi, R, o, au, av, l, V, gi, gj, bj, G i
	var cK, cL, gk, gl, gm, gn, K, cM, L, gp, bk, gq, gr, gs, gt, gu i
	var cN, gv, bl, gw, aw, cO, bm, cP, gx, bn, cQ, bo, gy, gz, gA, cR i
	var gB, gC, gD, gE, gF, gG, gH, cS, gI, bp, gJ, ax, cT, bq, cU, gK i
	var br, cV, bs, gL, gM, gN, cW, gO, bt, gP, ay, cX, bu, cY, gQ, bv i
	var cZ, bw, gR, gS, gT, c0, gU, gV, gW, gX, gY, gZ, g0, c1, g1, bx i
	var g2, g3, g4, g5, g6, c2, g7, g8, c3, g9, g, ha, c4, hb, hc, c5 i
	var c6, hd, c7, he, by, hf, az, c8, bz, c9, hg, bA, da, bB, hh, hi i
	var db, hj, bC, hk, aA, dc, bD, dd, hl, bE, de, bF, hm, hn, ho, hp i
	var bG, hq, hr, hs, df, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, dg i
	var dh, hD, aB, di, hE, dj, hF, dk, hG, hH, hI, hJ, aC, hK, hL, bH i
	var hM, hN, dl, dm, bI, bJ, bK, dn, do, bL, dp, dq, t, w, x, y i
	var dr, ds, dt, bM, hO, hP, hQ, hR, hS, hT, hU, hV, du, hW, W i
	var hX, bN, aD, X, Y, dv, dw, hY, e, bO, Z, dx, dy, dz, bP, dA j
	var dB, hZ, aa, dC, dD, dE, bQ, dF, dG, bR, ab, dH, dI, dJ, bS, dK j
	var dL, ac, dM, dN, dO, bT, dP, dQ, ad, dR, dS, dT, bU, dU, dV, z j
	var h0, dW, dX, dY, dZ, d0, d1, d2, ae, d3, N, af, d4, d5, d6, bV j
	var d7, d8, d9, h1, h2, h3, bW, ea, eb, ec, ed, aE, bX, aF, ee, aG j
	var q, r, s, O, h4, ef, h5, bY, ag, eg, eh, ei, bZ, ej, ek, h6 j
	var aH, h7, h8, aI, h9, ah, el, em, en, b0, eo, ep, b1, ai, eq, er j
	var es, b2, et, eu, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, P, ev j
	var ew, ex, n, aJ, aj, ey, ez, eA, b3, eB, eC, ak, eD, eE, eF, b4 j
	var eG, eH, eI, aK, eJ, eK, il, eL, eM, al, im, in, aL, io, aM, aN j
	var aO, eN, eO, eP, ip, aP, eQ, aQ, aR, iq, aS, eR, eS, A, C, E j
	var eT, ir, am, is, it, iu, iv j
	var eU, eV, eW, eX, eY, eZ, e0, b5, b6, e1 d
	var e2, e3, e4 f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e7, fc, fp, f4, f7, f9, gc, gm, g4, hq, hA, hI, hP, hQ, hS
	e5 = m.G0
	c = e5 - 272
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	if e6&64 != 0 {
		an = k
		goto s
	}
	e7 = Fn9419(m, 290661)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *I(p.Add(a, u(l1)))
	an = e9
s:
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 216, 8)))
	*J(p.Add(a, v(u(l0))+56)) = hX
	fa = i(*B(p.Add(a, v(u(an))+21)))
	if fa == 0 {
		goto l
	}
	b7 = an
	bN = 1024
	aD = 0
t:
	X = aD<<10 + 1024
	fb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if fb&16 == 0 {
		b8 = b7
		goto u
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = u(X)
	fc = Fn9414(m, 1026756, c+192)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *I(p.Add(a, u(l1)))
	b8 = fe
u:
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 128, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(ff+base.I32_wrap_i64(aD)<<3)), 0, 8)))
	dv = -1
	b9 = base.B2i32(Y != dv)
	if Y == dv {
		N = Y
		Q = b9
		goto e
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(fg)), 32, 8)))
	if v(dw) < v(X) {
		N = Y
		Q = b9
		goto e
	}
	hY = base.I64_div_u_s(dw, bN)
	e = Y
	bO = hY + -1
v:
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18508, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(fh)), 6288, 4)))
	if fi != 0 {
		goto f
	}
	fj = i(*B(p.Add(a, v(u(l0))+171)))
	if fj&16 == 0 {
		goto w
	}
	ca = c + 240
	fk = m.G0
	aT = fk - 16
	m.G0 = aT
	if -1 < e {
		Z = e
		ao = ca
		goto x
	}
	fl = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))) = b(fl)
	Z = 0 - e
	ao = c + 241
x:
	cb = Fn65655(m, aT+15, Z)
	a = m.M
	aU = ao + cb
	if cb&1 != 0 {
		goto y
	}
	aV = aU
	dz = Z
z:
	if u(aV) <= u(ao) {
		goto A
	}
	cd = aV
	bP = dz
B:
	aW = cd + -2
	dA = 100
	dB = base.I64_div_u_s(bP, dA)
	fn = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bP-dB*dA)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 2))) = h(fn)
	if u(ao) < u(aW) {
		cd = aW
		bP = dB
		goto B
	}
A:
	fo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(fo)
	m.G0 = aT + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = c + 240
	fp = Fn9414(m, 169600, c+176)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
w:
	fr = *I(p.Add(a, v(u(l1))+4))
	hZ = *J(p.Add(a, base.MemoryEA(m, v(u(fr)), 32, 8)))
	if v(e+X) <= v(hZ) {
		goto C
	}
	ce = c + 240
	fs = m.G0
	aX = fs - 16
	m.G0 = aX
	if -1 < e {
		aa = e
		ap = ce
		goto D
	}
	ft = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 1))) = b(ft)
	aa = 0 - e
	ap = c + 241
D:
	cf = Fn65655(m, aX+15, aa)
	a = m.M
	aY = ap + cf
	if cf&1 != 0 {
		goto E
	}
	aZ = aY
	dE = aa
F:
	if u(aZ) <= u(ap) {
		goto G
	}
	ch = aZ
	bQ = dE
H:
	a0 = ch + -2
	dF = 100
	dG = base.I64_div_u_s(bQ, dF)
	fv = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bQ-dG*dF)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 2))) = h(fv)
	if u(ap) < u(a0) {
		ch = a0
		bQ = dG
		goto H
	}
G:
	fw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(fw)
	m.G0 = aX + 16
	fx = *I(p.Add(a, v(u(l1))+4))
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(fx)), 32, 8)))
	ci = c + 208
	fy = m.G0
	a1 = fy - 16
	m.G0 = a1
	if -1 < bR {
		ab = bR
		aq = ci
		goto I
	}
	fz = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))) = b(fz)
	ab = 0 - bR
	aq = c + 209
I:
	cj = Fn65655(m, a1+15, ab)
	a = m.M
	a2 = aq + cj
	if cj&1 != 0 {
		goto J
	}
	a3 = a2
	dJ = ab
K:
	if u(a3) <= u(aq) {
		goto L
	}
	cl = a3
	bS = dJ
M:
	a4 = cl + -2
	dK = 100
	dL = base.I64_div_u_s(bS, dK)
	fB = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bS-dL*dK)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 2))) = h(fB)
	if u(aq) < u(a4) {
		cl = a4
		bS = dL
		goto M
	}
L:
	fC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))) = b(fC)
	m.G0 = a1 + 16
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = u(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = c + 208
	*I(p.Add(a, v(u(c))+112)) = c + 240
	Fn60820(m, l0, 192424, c+112)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
f:
	f6 = i(*B(p.Add(a, v(u(l0))+171)))
	if f6&16 == 0 {
		goto m
	}
	f7 = Fn9417(m, 10)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
m:
	Fn60820(m, l0, 466638, 0)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
N:
	W = -1
g:
	m.G0 = c + 272
	return W
a:
	return 0
l:
	gb = i(*B(p.Add(a, v(u(l0))+170)))
	if gb&64 != 0 {
		goto O
	}
	gc = Fn9419(m, 436182)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
O:
	cC = 0
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 528, 1))))
	if ge&5 != 0 {
		bh = cC
		goto P
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(cD)), 8, 8)))
	h3 = *J(p.Add(a, u(cD)))
	bW = h2 + h3
	if base.B2i32(bW == 0) == 0 {
		goto Q
	}
	cE = 0
R:
	gf = *I(p.Add(a, v(u(k))+272))
	bh = gf * cE
P:
	cF = *I(p.Add(a, v(u(l0))+112))
	gg = *I(p.Add(a, v(u(k))+304))
	if gg != 0 {
		goto S
	}
	eU = d(0)
	cG = 0
	am = 0
	dr = cC
	ds = bh
	b5 = eU
	dt = cG
	b6 = eU
	bM = cG
T:
	hO = i(*B(p.Add(a, v(u(l0))+169)))
	if hO&32 == 0 {
		goto h
	}
	hP = base.B2i32(am == 0)
	if am == 0 {
		goto n
	}
	if bM == 0 {
		goto n
	}
	e1 = d(100)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(b5, e1), base.F64_convert_i64_u(am)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_sub(b6, b5), e1), b6))
	hQ = Fn9414(m, 9359808, c)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
h:
	it = *J(p.Add(a, v(u(l0))+56))
	hU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	iu = *J(p.Add(a, base.MemoryEA(m, v(u(hU)), 32, 8)))
	if it == iu {
		goto o
	}
	iv = *J(p.Add(a, v(u(l0))+16))
	if iv == -1 {
		goto o
	}
	Fn60823(m, l0, 407701, 0)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
o:
	if bM == dt {
		goto U
	}
	du = ds - cF
V:
	*I(p.Add(a, v(u(l0))+112)) = du
	W = dr
	goto g
p:
	d9 = aD + 1
	cB = *I(p.Add(a, u(l1)))
	h1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 21, 1))))
	if v(d9) < v(h1) {
		b7 = cB
		bN = bN + 1024
		aD = d9
		goto t
	}
	goto l
W:
	if Q != 0 {
		goto m
	}
	goto p
X:
	f9 = Fn9417(m, 10)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto p
e:
	fY = i(*B(p.Add(a, v(u(l0))+171)))
	if fY&16 == 0 {
		goto W
	}
	if Q == 0 {
		goto X
	}
	cx = c + 240
	fZ = m.G0
	bd = fZ - 16
	m.G0 = bd
	if -1 < N {
		af = N
		at = cx
		goto Y
	}
	f0 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))) = b(f0)
	af = 0 - N
	at = c + 241
Y:
	cy = Fn65655(m, bd+15, af)
	a = m.M
	be = at + cy
	if cy&1 != 0 {
		goto Z
	}
	bf = be
	d6 = af
aa:
	if u(bf) <= u(at) {
		goto ab
	}
	cA = bf
	bV = d6
ac:
	bg = cA + -2
	d7 = 100
	d8 = base.I64_div_u_s(bV, d7)
	f2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bV-d8*d7)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 2))) = h(f2)
	if u(at) < u(bg) {
		cA = bg
		bV = d8
		goto ac
	}
ab:
	f3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))) = b(f3)
	m.G0 = bd + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = c + 240
	f4 = Fn9414(m, 1560581, c+144)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto f
ad:
	N = ae
	Q = cw
	goto e
y:
	cc = aU + -1
	dx = 10
	dy = base.I64_div_u_s(Z, dx)
	fm = base.I32_wrap_i64(Z-dy*dx) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))) = b(fm)
	aV = cc
	dz = dy
	goto z
C:
	if e&1023 == 0 {
		goto ae
	}
	cm = c + 240
	fE = m.G0
	a5 = fE - 16
	m.G0 = a5
	if -1 < e {
		ac = e
		ar = cm
		goto af
	}
	fF = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))) = b(fF)
	ac = 0 - e
	ar = c + 241
af:
	cn = Fn65655(m, a5+15, ac)
	a = m.M
	a6 = ar + cn
	if cn&1 != 0 {
		goto ag
	}
	a7 = a6
	dO = ac
ah:
	if u(a7) <= u(ar) {
		goto ai
	}
	cp = a7
	bT = dO
aj:
	a8 = cp + -2
	dP = 100
	dQ = base.I64_div_u_s(bT, dP)
	fH = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bT-dQ*dP)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))) = h(fH)
	if u(ar) < u(a8) {
		cp = a8
		bT = dQ
		goto aj
	}
ai:
	fI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(fI)
	m.G0 = a5 + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 1024
	*I(p.Add(a, v(u(c))+160)) = c + 240
	Fn60820(m, l0, 53873, c+160)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto f
E:
	cg = aY + -1
	dC = 10
	dD = base.I64_div_u_s(aa, dC)
	fu = base.I32_wrap_i64(aa-dD*dC) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))) = b(fu)
	aZ = cg
	dE = dD
	goto F
J:
	ck = a2 + -1
	dH = 10
	dI = base.I64_div_u_s(ab, dH)
	fA = base.I32_wrap_i64(ab-dI*dH) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 1))) = b(fA)
	a3 = ck
	dJ = dI
	goto K
ae:
	fK = *I(p.Add(a, u(l1)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 464, 4)))
	fM = Fn60877(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *I(p.Add(a, u(l1)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(fO)), 556, 4)))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	cq = 1024
	cr = Fn52101(m, fL, fM, fP, e, 3, fQ, cq, cq, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if cr != 0 {
		goto ak
	}
	cs = c + 240
	fS = m.G0
	a9 = fS - 16
	m.G0 = a9
	if -1 < e {
		ad = e
		as = cs
		goto al
	}
	fT = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 1))) = b(fT)
	ad = 0 - e
	as = c + 241
al:
	ct = Fn65655(m, a9+15, ad)
	a = m.M
	ba = as + ct
	if ct&1 != 0 {
		goto am
	}
	bb = ba
	dT = ad
an:
	if u(bb) <= u(as) {
		goto ao
	}
	cv = bb
	bU = dT
ap:
	bc = cv + -2
	dU = 100
	dV = base.I64_div_u_s(bU, dU)
	fV = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bU-dV*dU)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 2))) = h(fV)
	if u(as) < u(bc) {
		cv = bc
		bU = dV
		goto ap
	}
ao:
	fW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))) = b(fW)
	m.G0 = a9 + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = c + 240
	Fn60820(m, l0, 192222, c+128)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto f
ag:
	co = a6 + -1
	dM = 10
	dN = base.I64_div_u_s(ac, dM)
	fG = base.I32_wrap_i64(ac-dN*dM) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))) = b(fG)
	a7 = co
	dO = dN
	goto ah
ak:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	h0 = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(l0))+56)) = h0 + X
	dW = 56
	dX = 65280
	dY = 40
	dZ = 16711680
	d0 = 24
	d1 = 4278190080
	d2 = 8
	ae = z<<(uint(dW)%64) | z&dX<<(uint(dY)%64) | (z&dZ<<(uint(d0)%64) | z&d1<<(uint(d2)%64)) | (j(v(z)>>(uint(d2)%64))&d1 | j(v(z)>>(uint(d0)%64))&dZ | (j(v(z)>>(uint(dY)%64))&dX | j(v(z)>>(uint(dW)%64))))
	d3 = -1
	cw = base.B2i32(ae != d3)
	if ae == d3 {
		N = ae
		Q = cw
		goto e
	}
	if bO != 0 {
		e = ae
		bO = bO + -1
		goto v
	}
	goto ad
am:
	cu = ba + -1
	dR = 10
	dS = base.I64_div_u_s(ad, dR)
	fU = base.I32_wrap_i64(ad-dS*dR) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 1))) = b(fU)
	bb = cu
	dT = dS
	goto an
Z:
	cz = be + -1
	d4 = 10
	d5 = base.I64_div_u_s(af, d4)
	f1 = base.I32_wrap_i64(af-d5*d4) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 1))) = b(f1)
	bf = cz
	d6 = d5
	goto aa
Q:
	ea = bW + -1
	eb = 1
	ec = ea & eb
	ed = 0
	aE = j(v(bW) >> (uint(ec) % 64))
	bX = j(v(ea) >> (uint(ec^eb) % 64))
aq:
	aF = 1
	ee = (0-aE&aF)&bX + ed
	if v(aF) < v(aE) {
		ed = ee
		aE = j(v(aE) >> (uint(aF) % 64))
		bX = bX << (uint(aF) % 64)
		goto aq
	}
	cE = base.I32_wrap_i64(ee)
	goto R
S:
	cH = l0 + 896
	gh = *I(p.Add(a, v(u(k))+412))
	cI = l0 + 64
	aG = 0
	cJ = l0 + 2188
	bi = 0
	q = aG
	r = aG
	s = aG
	O = aG
	R = bi
	o = bh
	au = bi
	av = bi
	l = gh
	V = cJ
ar:
	gi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if gi&4 != 0 {
		bj = 1
		goto as
	}
	gj = i(*H(p.Add(a, v(u(l))+4)))
	bj = gj
as:
	G = base.I32_wrap_i64(O)
	cK = l0 + 1168 + G<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4))) = 0
	h4 = *J(p.Add(a, v(u(k))+152))
	if base.I32_wrap_i64(j(v(h4)>>(uint(O)%64)))&1 != 0 {
		goto at
	}
	cL = bj << 2
	if cL == 0 {
		A = q
		C = r
		E = s
		t = R
		w = o
		x = au
		y = av
		goto c
	}
	gk = *I(p.Add(a, v(u(k))+120))
	base.MemoryCopy(m, V, gk+(V-cJ), cL)
	A = q
	C = r
	E = s
	t = R
	w = o
	x = au
	y = av
c:
	eT = O + 1
	ir = j(*U(p.Add(a, v(u(k))+304)))
	if v(eT) < v(ir) {
		q = A
		r = C
		s = E
		O = eT
		R = t
		o = w
		au = x
		av = y
		l = l + 68
		V = V + bj<<2
		goto ar
	}
	am = E
	dr = t
	ds = w
	b5 = base.F64_convert_i64_u(A)
	dt = x
	b6 = base.F64_convert_i64_u(C)
	bM = y
	goto T
at:
	*I(p.Add(a, v(u(l0))+112)) = cF
	base.MemoryFill(m, cH, i(0), i(272))
	gl = i(*B(p.Add(a, v(u(l0))+170)))
	if gl&64 != 0 {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = G + 1
	gm = Fn9414(m, 1573245, c+96)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
au:
	K = av + 1
	cM = i(*H(p.Add(a, v(u(l))+6)))
	L = au + base.B2i32(cM&1152 != 0)
	gp = *I(p.Add(a, v(u(k))+124))
	bk = G << 3
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(gp+bk)), 0, 8)))
	if ef != -1 {
		goto av
	}
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h5 = *J(p.Add(a, base.MemoryEA(m, v(u(gq)), 0, 8)))
	if h5 == 0 {
		aM = q
		aN = r
		aO = s
		aC = o
		goto i
	}
	if cM&128 != 0 {
		aM = q
		aN = r
		aO = s
		aC = o
		goto i
	}
av:
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	gs = Fn61133(m, l1, l, ef, 3, gr, 0)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		goto aw
	}
	gu = *I(p.Add(a, v(u(k))+124))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(gu+bk)), 0, 8)))
	cN = c + 240
	gv = m.G0
	bl = gv - 16
	m.G0 = bl
	if -1 < bY {
		ag = bY
		aw = cN
		goto ax
	}
	gw = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))) = b(gw)
	ag = 0 - bY
	aw = c + 241
ax:
	cO = Fn65655(m, bl+15, ag)
	a = m.M
	bm = aw + cO
	if cO&1 != 0 {
		goto ay
	}
	bn = bm
	ei = ag
az:
	if u(bn) <= u(aw) {
		goto aA
	}
	cQ = bn
	bZ = ei
aB:
	bo = cQ + -2
	ej = 100
	ek = base.I64_div_u_s(bZ, ej)
	gy = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bZ-ek*ej)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 2))) = h(gy)
	if u(aw) < u(bo) {
		cQ = bo
		bZ = ek
		goto aB
	}
aA:
	gz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))) = b(gz)
	m.G0 = bl + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 240
	Fn60820(m, l0, 187618, c+16)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cR = -1
	gB = i(*B(p.Add(a, v(u(l0))+169)))
	if gB&32 != 0 {
		A = q
		C = r
		E = s
		t = cR
		w = o
		x = L
		y = K
		goto c
	}
	W = cR
	goto g
i:
	hK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if hK&2 == 0 {
		A = aM
		C = aN
		E = aO
		t = R
		w = aC
		x = L
		y = K
		goto c
	}
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18524, 4)))
	if hL == 2 {
		goto aC
	}
	bH = 0
aD:
	hM = *I(p.Add(a, v(u(l1))+4))
	eN = *J(p.Add(a, base.MemoryEA(m, v(u(hM)), 0, 8)))
	hN = i(*B(p.Add(a, v(u(l))+7)))
	if hN&4 != 0 {
		dm = 1
		goto aE
	}
	dl = i(*H(p.Add(a, v(u(l))+4)))
	if dl == 0 {
		goto aF
	}
	dm = dl
aE:
	bI = bH
	bJ = V
	bK = cH
	dn = dm
	eO = 0
	eP = eN
aG:
	ip = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8)))
	aP = ip + eO
	if bH != 0 {
		goto aH
	}
	aQ = eP
	aR = aP + 1
aI:
	do = 1
	if aR == 0 {
		bL = do
		goto q
	}
	if aP == 0 {
		aS = aQ
		goto aJ
	}
	iq = base.I64_div_u_s(aQ+j(v(aR)>>1), aR)
	aS = iq
aJ:
	if aS == 0 {
		bL = do
		goto q
	}
	eR = 4294967295
	if v(aS) < v(eR) {
		goto aK
	}
	eS = eR
aL:
	bL = base.I32_wrap_i64(eS)
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = bL
	dp = 8
	dq = dn + -1
	if dq != 0 {
		bI = bI + dp
		bJ = bJ + 4
		bK = bK + dp
		dn = dq
		eO = aP
		eP = aQ
		goto aG
	}
aF:
	A = aM
	C = aN
	E = aO
	t = R
	w = aC
	x = L
	y = K
	goto c
aw:
	h6 = j(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 10, 2))))
	aH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = aH
	h7 = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(l0))+56)) = h6 + h7
	*I(p.Add(a, v(u(l0))+164)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = aH
	gC = *I(p.Add(a, v(u(k))+124))
	h8 = *J(p.Add(a, base.MemoryEA(m, v(u(gC+bk)), 0, 8)))
	gD = *I(p.Add(a, v(u(l1))+164))
	gE = Fn60977(m, l0, l1, l, h8, gD, c+264, cK, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 0 {
		goto N
	}
	gG = i(*H(p.Add(a, v(u(l))+6)))
	if gG&1152 != 0 {
		bx = o
		goto j
	}
	aI = *J(p.Add(a, v(u(c))+264))
	gH = *I(p.Add(a, v(u(l1))+4))
	h9 = *J(p.Add(a, base.MemoryEA(m, v(u(gH)), 0, 8)))
	if aI == h9 {
		goto aM
	}
	cS = c + 240
	gI = m.G0
	bp = gI - 16
	m.G0 = bp
	if -1 < aI {
		ah = aI
		ax = cS
		goto aN
	}
	gJ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 1))) = b(gJ)
	ah = 0 - aI
	ax = c + 241
aN:
	cT = Fn65655(m, bp+15, ah)
	a = m.M
	bq = ax + cT
	if cT&1 != 0 {
		goto aO
	}
	br = bq
	en = ah
aP:
	if u(br) <= u(ax) {
		goto aQ
	}
	cV = br
	b0 = en
aR:
	bs = cV + -2
	eo = 100
	ep = base.I64_div_u_s(b0, eo)
	gL = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(b0-ep*eo)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 2))) = h(gL)
	if u(ax) < u(bs) {
		cV = bs
		b0 = ep
		goto aR
	}
aQ:
	gM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))) = b(gM)
	m.G0 = bp + 16
	gN = *I(p.Add(a, v(u(l1))+4))
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(gN)), 0, 8)))
	cW = c + 208
	gO = m.G0
	bt = gO - 16
	m.G0 = bt
	if -1 < b1 {
		ai = b1
		ay = cW
		goto aS
	}
	gP = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 1))) = b(gP)
	ai = 0 - b1
	ay = c + 209
aS:
	cX = Fn65655(m, bt+15, ai)
	a = m.M
	bu = ay + cX
	if cX&1 != 0 {
		goto aT
	}
	bv = bu
	es = ai
aU:
	if u(bv) <= u(ay) {
		goto aV
	}
	cZ = bv
	b2 = es
aW:
	bw = cZ + -2
	et = 100
	eu = base.I64_div_u_s(b2, et)
	gR = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(b2-eu*et)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 2))) = h(gR)
	if u(ay) < u(bw) {
		cZ = bw
		b2 = eu
		goto aW
	}
aV:
	gS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))) = b(gS)
	m.G0 = bt + 16
	*I(p.Add(a, v(u(c))+84)) = c + 208
	*I(p.Add(a, v(u(c))+80)) = c + 240
	Fn60820(m, l0, 182951, c+80)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	c0 = -1
	gU = i(*B(p.Add(a, v(u(l0))+169)))
	if gU&32 != 0 {
		A = q
		C = r
		E = s
		t = c0
		w = o
		x = L
		y = K
		goto c
	}
	W = c0
	goto g
ay:
	cP = bm + -1
	eg = 10
	eh = base.I64_div_u_s(ag, eg)
	gx = base.I32_wrap_i64(ag-eh*eg) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 1))) = b(gx)
	bn = cP
	ei = eh
	goto az
j:
	g2 = *I(p.Add(a, v(u(k))+308))
	if O != base.I64_extend_i32_u(g2+-1) {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 304, 4))) = G
	g3 = *I(p.Add(a, v(u(l1))+184))
	g4 = Fn61064(m, l1, 0, g3)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *I(p.Add(a, v(u(l1))+184))
	c2 = *I(p.Add(a, u(l1)))
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 412, 4)))
	g8 = *I(p.Add(a, v(u(c2))+308))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(g7+g8*68+-36)), 0, 4)))
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 4, 4)))
	g = g6 + g9
	ha = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 20, 1))))
	switch ha + -2 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	default:
		ex = 0
	case 6:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	case 9:
		goto a6
	case 10:
		goto a7
	case 11:
		goto a8
	case 12:
		goto a9
	}
ba:
	n = ex
b:
	hd = *I(p.Add(a, u(l1)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(hd)), 96, 8)))
	if v(n) <= v(aJ) {
		goto bb
	}
	c7 = c + 208
	he = m.G0
	by = he - 16
	m.G0 = by
	if -1 < aJ {
		aj = aJ
		az = c7
		goto bc
	}
	hf = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))) = b(hf)
	aj = 0 - aJ
	az = c + 209
bc:
	c8 = Fn65655(m, by+15, aj)
	a = m.M
	bz = az + c8
	if c8&1 != 0 {
		goto bd
	}
	bA = bz
	eA = aj
be:
	if u(bA) <= u(az) {
		goto bf
	}
	da = bA
	b3 = eA
bg:
	bB = da + -2
	eB = 100
	eC = base.I64_div_u_s(b3, eB)
	hh = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(b3-eC*eB)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 2))) = h(hh)
	if u(az) < u(bB) {
		da = bB
		b3 = eC
		goto bg
	}
bf:
	hi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))) = b(hi)
	m.G0 = by + 16
	db = c + 240
	hj = m.G0
	bC = hj - 16
	m.G0 = bC
	if -1 < n {
		ak = n
		aA = db
		goto bh
	}
	hk = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 1))) = b(hk)
	ak = 0 - n
	aA = c + 241
bh:
	dc = Fn65655(m, bC+15, ak)
	a = m.M
	bD = aA + dc
	if dc&1 != 0 {
		goto bi
	}
	bE = bD
	eF = ak
bj:
	if u(bE) <= u(aA) {
		goto bk
	}
	de = bE
	b4 = eF
bl:
	bF = de + -2
	eG = 100
	eH = base.I64_div_u_s(b4, eG)
	hm = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(b4-eH*eG)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 2))) = h(hm)
	if u(aA) < u(bF) {
		de = bF
		b4 = eH
		goto bl
	}
bk:
	hn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))) = b(hn)
	m.G0 = bC + 16
	*I(p.Add(a, v(u(c))+52)) = c + 240
	*I(p.Add(a, v(u(c))+48)) = c + 208
	Fn60823(m, l0, 192927, c+48)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
bb:
	hp = i(*B(p.Add(a, v(u(l0))+168)))
	if hp&1 == 0 {
		goto bm
	}
	bG = *I(p.Add(a, u(l1)))
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 96, 8)))
	if v(n) < v(eI) {
		goto bn
	}
	aK = n
bo:
	*J(p.Add(a, v(u(bG))+96)) = aK
	eJ = *J(p.Add(a, u(l0)))
	if v(eJ) < v(aK) {
		goto bp
	}
	eK = eJ
bq:
	*J(p.Add(a, v(u(bG))+96)) = eK
bm:
	hq = Fn61058(m, l1, 7, 0)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	df = i(*H(p.Add(a, base.MemoryEA(m, v(u(hs)), 16, 2))))
	if df == 0 {
		goto br
	}
	ht = *I(p.Add(a, v(u(l1))+168))
	base.MemoryFill(m, ht, i(0), df)
br:
	hu = *I(p.Add(a, v(u(l1))+184))
	hv = *I(p.Add(a, v(u(l1))+168))
	hw = Fn61144(m, l1, hu, G, hv, 1, 0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if hw != 0 {
		goto bs
	}
	hy = *I(p.Add(a, v(u(l0))+144))
	Fn60823(m, l0, 1081943, 0)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+144)) = hy
bs:
	hA = Fn61058(m, l1, 8, 0)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
aX:
	hC = *I(p.Add(a, u(l1)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(hC)), 544, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	hD = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 20, 1))))
	if hD == 0 {
		dk = dg
		goto bt
	}
	aB = dh + 48
	di = dg
bu:
	hE = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB+-32)), 0, 2))))
	dj = di + hE
	hF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if hF != 0 {
		aB = aB + 28
		di = dj
		goto bu
	}
	dk = dj
bt:
	il = *J(p.Add(a, v(u(l0))+80))
	eL = *J(p.Add(a, v(u(c))+264))
	eM = il<<1 + eL*base.I64_extend_i32_u(dk)
	al = *J(p.Add(a, v(u(l0))+72))
	hG = i(*B(p.Add(a, v(u(l0))+169)))
	if hG&32 == 0 {
		aL = al
		goto k
	}
	if al == 0 {
		aL = al
		goto k
	}
	if eL == 0 {
		aL = al
		goto k
	}
	im = *J(p.Add(a, v(u(l0))+64))
	hH = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, v(u(c))+44)) = hH
	*I(p.Add(a, v(u(c))+32)) = G + 1
	eY = base.F64_convert_i64_u(im)
	eZ = d(100)
	*I(p.Add(a, v(u(c))+36)) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(eY, eZ), base.F64_convert_i64_u(al)))
	e0 = base.F64_convert_i64_u(eM)
	*I(p.Add(a, v(u(c))+40)) = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_sub(e0, eY), eZ), e0))
	hI = Fn9414(m, 1573051, c+32)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	in = *J(p.Add(a, v(u(l0))+72))
	aL = in
k:
	io = *J(p.Add(a, u(cI)))
	aM = io + q
	aN = eM + r
	aO = aL + s
	aC = bx
	goto i
aM:
	if K-L != 1 {
		goto r
	}
	gV = i(*B(p.Add(a, v(u(k))+528)))
	if gV&5 != 0 {
		goto bv
	}
	gW = i(*B(p.Add(a, v(u(l0))+169)))
	if gW&1 == 0 {
		goto r
	}
bv:
	gX = *I(p.Add(a, v(u(l0))+112))
	bx = gX
	goto j
aO:
	cU = bq + -1
	el = 10
	em = base.I64_div_u_s(ah, el)
	gK = base.I32_wrap_i64(ah-em*el) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 1))) = b(gK)
	br = cU
	en = em
	goto aP
aT:
	cY = bu + -1
	eq = 10
	er = base.I64_div_u_s(ai, eq)
	gQ = base.I32_wrap_i64(ai-er*eq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 1))) = b(gQ)
	bv = cY
	es = er
	goto aU
r:
	gY = *I(p.Add(a, v(u(l0))+112))
	if o == gY {
		bx = o
		goto j
	}
	if O == 0 {
		goto bw
	}
	*I(p.Add(a, v(u(c))+64)) = G + 1
	Fn60820(m, l0, 1075902, c+64)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
bx:
	c1 = -1
	g1 = i(*B(p.Add(a, v(u(l0))+169)))
	if g1&32 == 0 {
		W = c1
		goto g
	}
	A = q
	C = r
	E = s
	t = c1
	w = o
	x = L
	y = K
	goto c
bw:
	Fn60820(m, l0, 163267, 0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto bx
d:
	ev = 0
	if ev < P {
		goto by
	}
	ew = ev
bz:
	ex = ew
	goto ba
a9:
	ik = j(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	P = ik
	goto d
a6:
	ij = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	n = ij
	goto b
a5:
	ii = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	P = ii
	goto d
a2:
	eV = d(0)
	eW = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_le(eW, eV) != 0 {
		goto bA
	}
	eX = eW
bB:
	n = base.I64_trunc_sat_f64_u(eX)
	goto b
a1:
	e2 = f(0)
	e3 = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if base.F32_le(e3, e2) != 0 {
		goto bC
	}
	e4 = e3
bD:
	n = base.I64_trunc_sat_f32_u(e4)
	goto b
a8:
	ig = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	ih = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	n = ig | ih<<16
	goto b
a7:
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	hb = i(*B(p.Add(a, u(g))))
	hc = i(*B(p.Add(a, v(u(g))+1)))
	c5 = c4&255<<16 | hb | hc<<8
	if c4 < 0 {
		goto bE
	}
	c6 = c5
bF:
	P = base.I64_extend_i32_s(c6)
	goto d
a4:
	ie = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	n = ie
	goto b
a0:
	id = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	P = id
	goto d
a3:
	ic = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	n = ic
	goto b
aZ:
	ib = j(*T(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	P = ib
	goto d
aY:
	ia = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = ia
	goto b
bE:
	c6 = c5 | -16777216
	goto bF
bC:
	e4 = e2
	goto bD
bA:
	eX = eV
	goto bB
by:
	ew = P
	goto bz
bd:
	c9 = bz + -1
	ey = 10
	ez = base.I64_div_u_s(aj, ey)
	hg = base.I32_wrap_i64(aj-ez*ey) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 1))) = b(hg)
	bA = c9
	eA = ez
	goto be
bi:
	dd = bD + -1
	eD = 10
	eE = base.I64_div_u_s(ak, eD)
	hl = base.I32_wrap_i64(ak-eE*eD) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 1))) = b(hl)
	bE = dd
	eF = eE
	goto bj
bn:
	aK = eI
	goto bo
bp:
	eK = aK
	goto bq
aC:
	bH = l0 + 1032
	goto aD
aH:
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	aQ = eQ
	aR = aP - eN + eQ + 1
	goto aI
aK:
	eS = aS
	goto aL
n:
	if am == 0 {
		goto h
	}
	is = *J(p.Add(a, v(u(k))+152))
	if is == 0 {
		goto h
	}
	hS = Fn9417(m, 10)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto h
U:
	du = 0
	goto V
}
func Fn64469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bi, bj, c, f, bk, av, o, Y, aw, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, g, bw, ax, ay, bx, by, bz, bA, bB, bC, bD, bE i
	var h, bF, az, aA, bG, bH, bI, bJ, bK, bL, bM, e, aB, d, z, A i
	var bN, bO, C, aC, r, aD, bP, bQ, D, Z, aa, bR, ab, bS, aE, bT i
	var bU, ac, bV, aF, k, bW, E, ad, ae, F, G, aG, aH, aI, bX, af i
	var bY, bZ, b0, b1, b2, b3, b4, H, aJ, aK, K, b5, b6, aL, L, aM i
	var b7, b8, b9, aN, aO, ca, aP, aQ, aR, cb, s, cc, aS, cd, ce, ag i
	var cf, aT, l, cg, N, ah, ai, aj, ak, aU, aV, ch, al, ci, cj, ck i
	var cl, cm, cn, co, am, cp, cq, w, cr, aW, cs, ct, q, cu, cv, cw i
	var cx, cy, cz, cA, aX, cB, cC, an, cD, cE, cF, cG, cH, cI, aY, cJ i
	var cK, ao, cL, cM, cN, cO, cP, cQ, x, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, y, c5, c6, c7, c8, c9, da, db, dc i
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds i
	var dt, du, dv, dw, aZ, dx, a0, dy, dz, dA, a1, dB, a2, ap, O, dC i
	var a3, a4, P, Q, a5, dD, a6, a7, dE, R, dF, dG, dH, a8, a9, aq i
	var dI, ba, bb, bc, S, dJ, dK, T, ar, dL, dM, dN, dO, dP, n, dQ i
	var V, as, at, W, X, bd, be, bf, dR, au, dS, dT, dU, dV, dW, dX i
	var dY, dZ, bg, bh, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea i
	var t, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep j
	var eq, er, es, et, eu, ev j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn, bo, bp, bw, bx, by, bF, bG, bH, b3, cn, cu, cy, cD, cH, cL
	_, _, _, _, _, _, _, _, _, _, _ = cP, cY, dc, dq, dG, dO, dY, d1, d3, d5, d9
	bi = l3
	bj = m.G0
	c = bj - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = l4
	f = Fn9012(m, 20)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = t
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = t
	*I(p.Add(a, u(f))) = 11578068
	*J(p.Add(a, v(u(f))+4)) = t
	o = l0 + 8
	*I(p.Add(a, v(u(l0))+24)) = o
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = f
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 57, 1))) = b(Y)
	*B(p.Add(a, v(u(l0))+56)) = b(bi)
	aw = f + 12
	*I(p.Add(a, v(u(l0))+8)) = aw
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 368, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = bm
	*I(p.Add(a, v(u(l0))+20)) = l0
	bn = 4
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(Y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = f
	*I(p.Add(a, v(u(l0))+76)) = aw
	*I(p.Add(a, v(u(l0))+72)) = av
	*J(p.Add(a, v(u(l0))+64)) = t
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(Y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = l0
	bq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(-1))))
	if bq != 0 {
		goto u
	}
	br = *I(p.Add(a, u(f)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	m.T0[bs].(func(*base.Module, i))(m, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	Fn7929(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
u:
	bv = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, v(u(l0))+12))
	if g == 0 {
		goto v
	}
	bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = g
	*I(p.Add(a, v(u(l0))+104)) = bv
	*I(p.Add(a, v(u(l0))+100)) = 0
	*J(p.Add(a, v(u(l0))+92)) = 0
	ax = *I(p.Add(a, v(u(l0))+20))
	ay = *I(p.Add(a, v(u(l0))+16))
	if g != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = ax
	*I(p.Add(a, v(u(l0))+112)) = ay
k:
	bE = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, v(u(l0))+12))
	if h == 0 {
		goto x
	}
	bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(1))))
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = h
	*I(p.Add(a, v(u(l0))+132)) = bE
	*I(p.Add(a, v(u(l0))+128)) = 0
	*J(p.Add(a, v(u(l0))+120)) = 0
	az = *I(p.Add(a, v(u(l0))+20))
	aA = *I(p.Add(a, v(u(l0))+16))
	if h != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = az
	*I(p.Add(a, v(u(l0))+140)) = aA
l:
	e = l0 + 64
	aB = l0 + 92
	d = l0 + 120
	z = l0 + 132
	A = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = A
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = bO
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 372, 4)))
	aC = 0
	r = *I(p.Add(a, v(u(A))+364))
	if r == 0 {
		H = aC
		goto i
	}
	aD = *I(p.Add(a, v(u(A))+368))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if u(D) < u(Z) {
		goto z
	}
	if u(D) < u(Z+aD) {
		ab = Z
		goto m
	}
z:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if u(D) < u(aa) {
		goto A
	}
	if u(D) < u(aa+aD) {
		ab = aa
		goto m
	}
A:
	Fn52199(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
w:
	bx = 4
	by = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = ax
	*I(p.Add(a, v(u(l0))+112)) = ay
	bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if bz != 0 {
		goto k
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	m.T0[bB].(func(*base.Module, i))(m, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	Fn7929(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto k
y:
	bG = 4
	bH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = az
	*I(p.Add(a, v(u(l0))+140)) = aA
	bI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if bI != 0 {
		goto l
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	m.T0[bK].(func(*base.Module, i))(m, h)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	Fn7929(m, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto l
a:
	d0 = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = Fn64484(m, d)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	d3 = Fn64485(m, aB)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	d5 = Fn64486(m, e)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	Fn64388(m, l0+24)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto B
	}
	d9 = Fn64478(m, o)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto b
i:
	aJ = l0 + 76
	aK = l0 + 104
	K = aC
C:
	if u(K) < u(r) {
		goto D
	}
	b5 = i(*B(p.Add(a, v(u(l0))+56)))
	if b5 != 0 {
		goto E
	}
	aP = 16
	aQ = 12
	aR = 4095
F:
	*I(p.Add(a, v(u(l0))+36)) = aR
	*I(p.Add(a, v(u(l0))+32)) = aP
	*I(p.Add(a, v(u(l0))+28)) = aQ
	cb = *I(p.Add(a, v(u(l0))+148))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 372, 4)))
	cc = *I(p.Add(a, v(u(l0))+72))
	aS = *I(p.Add(a, v(u(l0))+64))
	if u(s) <= u((cc-aS)>>3) {
		goto G
	}
	if u(s) < 536870912 {
		goto H
	}
	Fn64474(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto c
m:
	bS = *I(p.Add(a, v(u(l0))+128))
	aE = *I(p.Add(a, v(u(l0))+120))
	if u(r) <= u((bS-aE)>>4) {
		H = ab
		goto i
	}
	if u(r) < 268435456 {
		goto I
	}
	Fn64470(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = z
	bU = *I(p.Add(a, v(u(l0))+124))
	ac = Fn64471(m, z, r)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = ac
	aF = ac + (bU - aE)
	*I(p.Add(a, v(u(c))+20)) = aF
	*I(p.Add(a, v(u(c))+24)) = ac + r<<4
	*I(p.Add(a, v(u(c))+16)) = aF
	k = c + 12
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ae = bW + (E - ad)
	if E == ad {
		af = E
		goto J
	}
	F = E
	G = ae
K:
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = eb
	aG = 8
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(F+aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+aG)), 0, 8))) = ec
	aH = 16
	aI = F + aH
	if aI != ad {
		F = aI
		G = G + aH
		goto K
	}
	bX = *I(p.Add(a, u(d)))
	af = bX
J:
	*I(p.Add(a, v(u(k))+4)) = ae
	*I(p.Add(a, v(u(d))+4)) = af
	*I(p.Add(a, u(d))) = ae
	*I(p.Add(a, v(u(k))+4)) = af
	bY = *I(p.Add(a, v(u(d))+4))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(d))+4)) = bZ
	*I(p.Add(a, v(u(k))+8)) = bY
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	*I(p.Add(a, v(u(d))+8)) = b1
	*I(p.Add(a, v(u(k))+12)) = b0
	b2 = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, u(k))) = b2
	b3 = Fn64473(m, c+12)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	H = ab
	goto i
n:
	*I(p.Add(a, v(u(l0))+124)) = bh
	K = K + 1
	goto C
L:
	bg = b7 + 16
	*I(p.Add(a, v(u(l0))+124)) = bg
	bh = bg
	goto n
M:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a9 = L - a8
	aq = a9>>4 + 1
	if u(aq) < 268435456 {
		goto N
	}
	Fn64470(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto c
E:
	aN = *I(p.Add(a, v(u(l0))+60))
	aO = aN&-4 + 4
	ca = base.I32_div_u_s(i(65528), aO)
	aP = aO
	aQ = aN
	aR = ca
	goto F
D:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b6+K<<2)), 0, 4)))
	L = *I(p.Add(a, v(u(l0))+124))
	aM = *I(p.Add(a, v(u(l0))+128))
	if u(aM) <= u(L) {
		goto M
	}
	b7 = Fn64499(m, L, H, l1, aL)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		goto L
	}
	b9 = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = L
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto a
o:
	dx = *I(p.Add(a, v(u(l0))+100))
	a0 = *I(p.Add(a, v(u(l0))+92))
	dy = base.I32_div_s(dx-a0, i(12))
	if u(C) <= u(dy) {
		goto p
	}
	if u(C) < 357913942 {
		goto O
	}
	Fn64481(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
q:
	am = 0
P:
	cp = *I(p.Add(a, v(u(l0))+148))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 120, 4)))
	w = cq + am*112
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	switch cr + -1 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	}
j:
	aZ = am + 1
	if aZ != s {
		am = aZ
		goto P
	}
	goto o
G:
	if s == 0 {
		goto o
	}
	goto q
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aJ
	ce = *I(p.Add(a, v(u(l0))+68))
	ag = Fn64475(m, aJ, s)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = ag
	aT = ag + (ce - aS)
	*I(p.Add(a, v(u(c))+20)) = aT
	*I(p.Add(a, v(u(c))+24)) = ag + s<<3
	*I(p.Add(a, v(u(c))+16)) = aT
	l = c + 12
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ai = cg + (N - ah)
	if N == ah {
		al = N
		goto S
	}
	aj = N
	ak = ai
T:
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = ee
	aU = 8
	aV = aj + aU
	if aV != ah {
		aj = aV
		ak = ak + aU
		goto T
	}
	ch = *I(p.Add(a, u(e)))
	al = ch
S:
	*I(p.Add(a, v(u(l))+4)) = ai
	*I(p.Add(a, v(u(e))+4)) = al
	*I(p.Add(a, u(e))) = ai
	*I(p.Add(a, v(u(l))+4)) = al
	ci = *I(p.Add(a, v(u(e))+4))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(e))+4)) = cj
	*I(p.Add(a, v(u(l))+8)) = ci
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(e))+8)) = cl
	*I(p.Add(a, v(u(l))+12)) = ck
	cm = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, u(l))) = cm
	cn = Fn64477(m, c+12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto q
d:
	dp = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	if dp == 0 {
		goto U
	}
	m.ExcPending = 1
	goto a
V:
	*I(p.Add(a, v(u(c))+4)) = cv
	if q == 0 {
		goto r
	}
	dj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(i(-1))))
	if dj != 0 {
		goto r
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 8, 4)))
	m.T0[dl].(func(*base.Module, i))(m, q)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto W
	}
	Fn7929(m, q)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto d
	}
r:
	Fn64479(m, e, c+4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto d
	}
	goto j
R:
	cA = i(*B(p.Add(a, v(u(w))+4)))
	if cA&1 == 0 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 460
	aX = Fn64460(m, o, 460)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = cC
	an = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = an
	if an == 0 {
		goto Y
	}
	cD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, an, i(4), 4))), base.Ui32(i(1))))
Y:
	eh = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = eh
	cE = Fn64530(m, aX, l0, w, c+12)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+4)) = cE
	y = *I(p.Add(a, v(u(c))+16))
	if y == 0 {
		goto s
	}
	c5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(i(-1))))
	if c5 != 0 {
		goto s
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 8, 4)))
	m.T0[c7].(func(*base.Module, i))(m, y)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto aa
	}
	Fn7929(m, y)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto e
	}
s:
	Fn64479(m, e, c+4)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto e
	}
	goto j
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 436
	aW = Fn64460(m, o, 436)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ct
	q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = q
	if q == 0 {
		goto ab
	}
	cu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(i(1))))
ab:
	ef = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = ef
	cv = Fn64503(m, aW, l0, w, c+12)
	a = m.M
	cw = m.ExcPending
	if cw == 0 {
		goto V
	}
	cx = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = Fn64478(m, c+12)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto d
	}
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	goto d
f:
	goto a
e:
	db = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	if db == 0 {
		goto ac
	}
	m.ExcPending = 1
	goto f
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 460
	aY = Fn64460(m, o, 460)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = cK
	ao = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ao
	if ao == 0 {
		goto ad
	}
	cL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ao, i(4), 4))), base.Ui32(i(1))))
ad:
	ej = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = ej
	cM = Fn64513(m, aY, l0, w, c+12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto ae
	}
	*I(p.Add(a, v(u(c))+4)) = cM
	x = *I(p.Add(a, v(u(c))+16))
	if x == 0 {
		goto t
	}
	cR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(i(-1))))
	if cR != 0 {
		goto t
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 8, 4)))
	m.T0[cT].(func(*base.Module, i))(m, x)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	Fn7929(m, x)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto g
	}
t:
	Fn64479(m, e, c+4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto g
	}
	goto j
Z:
	cG = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = Fn64478(m, c+12)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto e
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto e
h:
	goto a
g:
	cX = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	if cX == 0 {
		goto af
	}
	m.ExcPending = 1
	goto h
ae:
	cO = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = Fn64478(m, c+12)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto g
	}
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	goto g
af:
	m.G0 = c
	cY = Fn9042(m, i(el))
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto h
	}
	Fn64480(m, o, aY, 460)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto h
	}
	Fn9045(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c2 = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		{
			m.ExcTag = u(c2)
			m.ExcVals[0] = v(em)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto b
ac:
	m.G0 = c
	dc = Fn9042(m, i(en))
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto f
	}
	Fn64480(m, o, aX, 460)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto f
	}
	Fn9045(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dg = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	dh = m.ExcPending
	if dh == 0 {
		{
			m.ExcTag = u(dg)
			m.ExcVals[0] = v(eo)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	goto b
U:
	m.G0 = c
	dq = Fn9042(m, i(ep))
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn64480(m, o, aW, 436)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn9045(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	du = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	dv = m.ExcPending
	if dv == 0 {
		{
			m.ExcTag = u(du)
			m.ExcVals[0] = v(eq)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = c + 32
	return l0
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aK
	dA = *I(p.Add(a, v(u(l0))+96))
	a1 = Fn64482(m, aK, C)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	a2 = a1 + (dA - a0)
	ap = *I(p.Add(a, v(u(l0))+96))
	O = *I(p.Add(a, v(u(l0))+92))
	dC = base.I32_div_s(ap-O, i(-12))
	a3 = 12
	a4 = a2 + dC*a3
	if ap == O {
		R = O
		goto aj
	}
	P = a4
	Q = O
ak:
	er = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = er
	a5 = 8
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(Q+a5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+a5)), 0, 4))) = dD
	a6 = 12
	a7 = Q + a6
	if a7 != ap {
		P = P + a6
		Q = a7
		goto ak
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	R = dE
aj:
	*I(p.Add(a, v(u(l0))+92)) = a4
	*I(p.Add(a, v(u(l0))+96)) = a2
	dF = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = a1 + C*a3
	*I(p.Add(a, v(u(c))+16)) = R
	*I(p.Add(a, v(u(c))+20)) = R
	*I(p.Add(a, v(u(c))+12)) = R
	*I(p.Add(a, v(u(c))+24)) = dF
	dG = Fn64483(m, c+12)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto p
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = z
	ba = aM - a8
	bb = ba >> 3
	if u(aq) < u(bb) {
		goto al
	}
	bc = aq
am:
	if u(ba) < 2147483632 {
		goto an
	}
	S = 268435455
ao:
	if S != 0 {
		goto ap
	}
	T = 0
aq:
	*I(p.Add(a, v(u(c))+12)) = T
	ar = T + a9
	*I(p.Add(a, v(u(c))+20)) = ar
	*I(p.Add(a, v(u(c))+24)) = T + S<<4
	*I(p.Add(a, v(u(c))+16)) = ar
	dL = Fn64499(m, ar, H, l1, aL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto ar
	}
	*I(p.Add(a, v(u(c))+20)) = dL + 16
	n = c + 12
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	V = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	at = dQ + (V - as)
	if V == as {
		au = V
		goto as
	}
	W = V
	X = at
at:
	et = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = et
	bd = 8
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(W+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X+bd)), 0, 8))) = eu
	be = 16
	bf = W + be
	if bf != as {
		W = bf
		X = X + be
		goto at
	}
	dR = *I(p.Add(a, u(d)))
	au = dR
as:
	*I(p.Add(a, v(u(n))+4)) = at
	*I(p.Add(a, v(u(d))+4)) = au
	*I(p.Add(a, u(d))) = at
	*I(p.Add(a, v(u(n))+4)) = au
	dS = *I(p.Add(a, v(u(d))+4))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(d))+4)) = dT
	*I(p.Add(a, v(u(n))+8)) = dS
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*I(p.Add(a, v(u(d))+8)) = dV
	*I(p.Add(a, v(u(n))+12)) = dU
	dW = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, u(n))) = dW
	dX = *I(p.Add(a, v(u(l0))+124))
	dY = Fn64473(m, c+12)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bh = dX
	goto n
ap:
	dJ = Fn64471(m, z, S)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	T = dJ
	goto aq
al:
	bc = bb
	goto am
an:
	S = bc
	goto ao
ar:
	dN = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dO = Fn64473(m, c+12)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto a
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
