package p67

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p66"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn1227(m *base.Module) {
	return
}
func Fn16130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, c, d, q, a8, P, ao, a9, ba, A, ap, bb, bc, aq, bd, be i
	var C, ar, bf, as, f, bg, bh, Q, at, bi, R, au, g, av, S, bj i
	var bk, bl, aw, r, bm, T, V, bn, bo, W, ax, D, ay, X, az, Y i
	var bp, Z, aa, bq, ab, ac, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var aA, bB, bC, bD, bE, bF, bG, e, bH, aB, bI, bJ, bK, bL, bM, bN i
	var bO, aC, bP, ad, bQ, ae, bR, bS, bT, aD, aE, bU, bV, aF, bW, bX i
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, aG, E, ca, cb i
	var cc, cd, ce, aH, cf, aI, cg, ch, ci, aJ, aK, aL, s, cj, ck, cl i
	var cm, cn, co, af, cp, F, G, ag, aM, aN, aO, aP, cq, aQ, cr, cs i
	var ct, cu, cv, cw, cx, aR, aS, ah, cy, aT, aU, cz, cA, cB, cC, t i
	var cD, cE, cF, cG, l, cH, cI, cJ, aV, cK, ai, cL, cM, cN, aW, cO i
	var aX, cP, z, cQ, K, cR, aj, cS, cT, cU, w, cV, cW, cX, cY, cZ i
	var L, c0, ak, c1, c2, c3, x, c4, c5, c6, aY, c7, aZ, c8, c9, da i
	var db, dc, dd, a0, de, al, df, a1, dg, dh, di, dj, dk, dl, dm, dn i
	var do, dp, dq, dr, ds, dt, du, a2, n, dv, dw, dx, dy, dz, dA, dB i
	var dC, dD, dE, dF, N, dG, dH, a3, dI, am, dJ, a4, dK, o, dL, dM i
	var dN, dO, dP, dQ, y, O, dR, dS, a5, dT i
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, an, a6, d3, d4, d5, d6, d7 j
	var d8, d9, ea, eb, ec, ed j
	_, _, _, _, _, _, _ = bs, bv, ck, cu, da, dp, dP
	a7 = m.G0
	c = a7 - 3552
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	q = Fn24176(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 1))) = b(P)
	ao = 2048
	*I(p.Add(a, v(u(c))+1464)) = ao
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+1460)) = a9
	*I(p.Add(a, v(u(c))+1456)) = ao
	*I(p.Add(a, v(u(c))+1452)) = c + 1472
	*I(p.Add(a, v(u(c))+1404)) = P
	*J(p.Add(a, v(u(c))+1396)) = 0
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 368, 4)))
	A = Fn15821(m, c+192, 305464, 228499, 2, 7)
	a = m.M
	if l2 == 0 {
		aq = P
		goto o
	}
	ap = 1
	bb = Fn15133(m, l0, ap, A, 0, -1, ap)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	aq = bb
o:
	*I(p.Add(a, v(u(c))+128)) = 10282684
	bd = Fn23974(m, l0, A, 2048, c+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == 0 {
		goto p
	}
	C = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 72, 4)))
	if bf != 3 {
		y = C
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 600, 4)))
	if as == 1100 {
		y = C
		goto c
	}
	if as == 1213 {
		y = C
		goto c
	}
	f = Fn9626(m, c+128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = 0
	at = Fn64572(m, bh, 65536, Q, Q)
	a = m.M
	if at == Q {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 1
q:
	bi = *I(p.Add(a, u(f)))
	R = 0
	au = Fn64572(m, bi, 2, R, R)
	a = m.M
	if au == R {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 10326
r:
	g = 0
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[0]))), 0, 1))))
	if av == 47 {
		goto j
	}
	if av == 92 {
		goto j
	}
	g = g + -1
	goto s
f:
	return 0
c:
	O = *I(p.Add(a, v(u(c))+1396))
	if O == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+1400)) = O
	dR = *I(p.Add(a, v(u(c))+1404))
	Fn9018(m, O, dR-O)
	a = m.M
t:
	dS = i(*B(p.Add(a, v(u(c))+1468)))
	if dS != 1 {
		goto u
	}
	a5 = 0
	*I(p.Add(a, v(u(c))+1464)) = a5
	*B(p.Add(a, v(u(c))+1468)) = b(a5)
	dT = *I(p.Add(a, v(u(c))+1452))
	Fn9058(m, dT)
	a = m.M
u:
	m.G0 = c + 3552
	return y
v:
	dP = Fn9629(m, f)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto f
	}
	y = C
	goto c
d:
	dL = i(*B(p.Add(a, v(u(c))+188)))
	if dL != 1 {
		y = o
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 9969724
	dM = *I(p.Add(a, v(u(c))+180))
	Fn15035(m, dM+776, c+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto w
	}
	y = o
	goto c
x:
	am = 1
	dJ = i(*B(p.Add(a, v(u(c))+144)))
	if dJ != am {
		o = am
		goto d
	}
	a4 = 0
	*I(p.Add(a, v(u(c))+140)) = a4
	*B(p.Add(a, v(u(c))+144)) = b(a4)
	dK = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, dK)
	a = m.M
	o = am
	goto d
b:
	dF = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1396, 4)))
	if N == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1400, 4))) = N
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1404, 4)))
	Fn9018(m, N, dG-N)
	a = m.M
y:
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 1))))
	if dH != 1 {
		goto z
	}
	a3 = 0
	*I(p.Add(a, v(u(c))+1464)) = a3
	*B(p.Add(a, v(u(c))+1468)) = b(a3)
	dI = *I(p.Add(a, v(u(c))+1452))
	Fn9058(m, dI)
	a = m.M
z:
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto f
p:
	bx = 0
	*B(p.Add(a, v(u(c))+188)) = b(bx)
	*I(p.Add(a, v(u(c))+184)) = 1
	*I(p.Add(a, v(u(c))+180)) = l0
	by = Fn15792(m, c+180, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto A
	}
	Fn23920(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = 1
	goto d
j:
	S = 0
	if g != -5 {
		r = S
		goto h
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 1))))
	if bj != 112 {
		r = S
		goto h
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 1))))
	if bk != 108 {
		r = S
		goto h
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if bl == 95 {
		goto B
	}
	aw = 0
C:
	r = aw
h:
	if r == 0 {
		goto k
	}
	bm = *I(p.Add(a, u(f)))
	T = 0
	V = Fn64572(m, bm, 512, T, T)
	a = m.M
	if V == T {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = r
	bn = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = bn
k:
	bo = *I(p.Add(a, u(f)))
	W = 0
	ax = Fn64572(m, bo, 128, W, W)
	a = m.M
	if ax == W {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 292
D:
	D = 33
E:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[4]))), 0, 1))))
	if ay == 47 {
		goto l
	}
	if ay == 92 {
		goto l
	}
	X = -1
	az = D + X
	if az != X {
		D = az
		goto E
	}
	Y = X
F:
	bp = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, bp, 64, Z, Z)
	a = m.M
	if aa == Z {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 32 - Y
	*I(p.Add(a, u(aa))) = Y + 508276
G:
	bq = *I(p.Add(a, u(f)))
	ab = 0
	ac = Fn64572(m, bq, 256, ab, ab)
	a = m.M
	if ac == ab {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 22
	*I(p.Add(a, u(ac))) = 228153
H:
	br = *I(p.Add(a, v(u(l0))+v(k[5])))
	*I(p.Add(a, u(c))) = br + 76
	bs = Fn9627(m, f, 10326, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto I
	}
	goto v
B:
	aw = 305676
	goto C
I:
	bu = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = Fn9629(m, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto b
l:
	Y = D
	goto F
a:
	dA = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))))
	if dB != 1 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3548, 4))) = 9969724
	dC = *I(p.Add(a, v(u(c))+180))
	Fn15035(m, dC+776, c+3548)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto K
	}
J:
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	goto b
A:
	aA = 1
	*I(p.Add(a, v(u(c))+176)) = aA
	*I(p.Add(a, v(u(c))+172)) = l0
	*B(p.Add(a, v(u(c))+168)) = b(aA)
	*I(p.Add(a, v(u(c))+164)) = 9969820
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 4)))
	bC = Fn28112(m, c+164, l0, bB, 9975088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto L
	}
	Fn23920(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	o = 1
	goto d
L:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bG = *I(p.Add(a, u(l1)))
	e = Fn15790(m, bF, bG, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if e != 0 {
		goto M
	}
	aB = 0
	*B(p.Add(a, v(u(c))+144)) = b(aB)
	*I(p.Add(a, v(u(c))+140)) = aB
	*I(p.Add(a, v(u(c))+136)) = 15060140
	*J(p.Add(a, v(u(c))+128)) = 0
	Fn16127(m, l0, c+128, l1, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	bJ = Fn11009(m, c+128)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+20)) = bJ
	*I(p.Add(a, v(u(c))+16)) = 827940
	Fn52178(m, 1396, 0, c+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto g
	}
	Fn23920(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto g
	}
	goto x
M:
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = dW
	dX = *J(p.Add(a, v(u(e))+68))
	*J(p.Add(a, v(u(l1))+72)) = dX
	ad = 0
	*H(p.Add(a, v(u(l1))+25)) = h(ad)
	bQ = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 2))) = h(bQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 118, 1))) = b(ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 228, 4)))
	if ae == ad {
		goto N
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 52, 4)))
	m.T0[bS].(func(*base.Module, i, i, i))(m, ae, l0, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
N:
	aD = d + 892
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	dZ = *J(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 8)))
	*J(p.Add(a, u(aD))) = dZ
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 884, 8)))
	d1 = *J(p.Add(a, v(u(e))+28))
	*J(p.Add(a, v(u(d))+884)) = d1
	aE = d + 900
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3544)), 0, 4))) = bU
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3536)), 0, 8))) = dY
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4)))
	*I(p.Add(a, u(aE))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3528, 8))) = d0
	aF = d + 884
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 896, 4)))
	if bW == 0 {
		goto O
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 900, 4)))
	*I(p.Add(a, v(u(d))+900)) = bX | 8
O:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bY == 0 {
		goto P
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 900, 4)))
	*I(p.Add(a, v(u(d))+900)) = bZ | 1
P:
	b0 = *I(p.Add(a, v(u(d))+888))
	if b0 == 0 {
		goto Q
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 900, 4)))
	*I(p.Add(a, v(u(d))+900)) = b1 | 2
Q:
	b2 = *I(p.Add(a, v(u(d))+892))
	if b2 == 0 {
		goto R
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 900, 4)))
	*I(p.Add(a, v(u(d))+900)) = b3 | 4
R:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 968, 4)))
	b5 = *I(p.Add(a, v(u(e))+52))
	*I(p.Add(a, v(u(d))+968)) = b5
	b6 = *I(p.Add(a, v(u(d))+124))
	b7 = *I(p.Add(a, v(u(e))+56))
	*I(p.Add(a, v(u(d))+124)) = b7
	b8 = *I(p.Add(a, v(u(d))+120))
	b9 = *I(p.Add(a, v(u(d))+116))
	d2 = *J(p.Add(a, v(u(e))+60))
	*J(p.Add(a, v(u(d))+116)) = base.I64_rotl(d2, j(32))
	aG = d + 156
	base.MemoryCopy(m, c+1408, aG, i(44))
	E = 1
	*B(p.Add(a, v(u(d))+162)) = b(E)
	*B(p.Add(a, v(u(d))+156)) = b(E)
	ca = i(*B(p.Add(a, v(u(e))+76)))
	*B(p.Add(a, v(u(d))+157)) = b(ca)
	cb = i(*B(p.Add(a, v(u(e))+124)))
	*B(p.Add(a, v(u(d))+158)) = b(cb)
	cc = *I(p.Add(a, v(u(e))+120))
	*H(p.Add(a, v(u(d))+160)) = h(cc)
	cd = i(*B(p.Add(a, v(u(e))+125)))
	*B(p.Add(a, v(u(d))+163)) = b(cd)
	ce = *I(p.Add(a, v(u(e))+128))
	*I(p.Add(a, v(u(d))+164)) = ce
	aH = i(*B(p.Add(a, v(u(e))+132)))
	*B(p.Add(a, v(u(d))+168)) = b(aH)
	cf = *I(p.Add(a, v(u(e))+136))
	*I(p.Add(a, v(u(d))+172)) = cf
	aI = i(*B(p.Add(a, v(u(e))+140)))
	*B(p.Add(a, v(u(d))+176)) = b(aI)
	cg = aH ^ E
	*B(p.Add(a, v(u(d))+169)) = b(cg)
	ch = aI ^ E
	*B(p.Add(a, v(u(d))+177)) = b(ch)
	ci = *I(p.Add(a, v(u(e))+144))
	*I(p.Add(a, v(u(d))+196)) = ci
	aJ = *I(p.Add(a, v(u(e))+216))
	*I(p.Add(a, v(u(d))+180)) = aJ
	aK = *I(p.Add(a, v(u(e))+212))
	*I(p.Add(a, v(u(d))+188)) = aK
	aL = 0
	*B(p.Add(a, v(u(d))+192)) = b(base.B2i32(aK != aL))
	*B(p.Add(a, v(u(d))+184)) = b(base.B2i32(aJ != aL))
	s = Fn9798(m, 128)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if s == 0 {
		goto S
	}
	ck = Fn11994(m, s, 9359917, 0, 15078284, 4, 3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 4))) = 256
	cm = *I(p.Add(a, u(l1)))
	cn = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+56)) = cn
	*I(p.Add(a, v(u(c))+52)) = 1015363
	*I(p.Add(a, v(u(c))+48)) = cm
	co = m.G0
	af = co - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4))) = c + 48
	cp = *I(p.Add(a, v(u(af))+12))
	F = c + 1472
	G = 1514886
	ag = cp
m:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aM)
	if aM == 0 {
		goto T
	}
	aN = 1
	F = F + aN
	G = G + aN
	goto m
g:
	bN = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if bO != 1 {
		goto U
	}
	aC = 0
	*I(p.Add(a, v(u(c))+140)) = aC
	*B(p.Add(a, v(u(c))+144)) = b(aC)
	bP = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, bP)
	a = m.M
U:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(dV)
		m.ExcPending = 1
	}
	goto a
V:
	aQ = c + 1472
	cr = Fn9478(m, aQ)
	a = m.M
	*I(p.Add(a, v(u(s))+60)) = cr
	*I(p.Add(a, v(u(s))+56)) = aQ
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = an
	cs = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 2))) = h(cs)
	*J(p.Add(a, v(u(c))+128)) = an
	ct = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+156)) = ct
	*I(p.Add(a, v(u(c))+108)) = s
	cu = Fn12334(m, c+128, c+108)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn24164(m, l0, c+128, 5)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		n = 1
		goto e
	}
	*I(p.Add(a, v(u(c))+1456)) = 0
	aR = *I(p.Add(a, v(u(d))+4))
	if aR == 136 {
		goto W
	}
	if aR != 84 {
		goto i
	}
W:
	aS = c + 108
	ah = *I(p.Add(a, v(u(e))+48))
	if ah != 0 {
		goto X
	}
	a6 = 0
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = a6 | base.I64_extend_i32_u(ah)
	d3 = j(*U(p.Add(a, v(u(e))+4)))
	aT = *I(p.Add(a, u(e)))
	if aT != 0 {
		goto Z
	}
	aU = 9359917
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8))) = d3<<32 | base.I64_extend_i32_u(aU)
	Fn15256(m, c+108, c+1396)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, v(u(c))+1400))
	cB = *I(p.Add(a, v(u(c))+1396))
	if cA == cB {
		goto i
	}
	cC = *I(p.Add(a, v(u(l0))+12))
	t = Fn9898(m, 12, cC, 9685386)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if t == 0 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = 0
	*I(p.Add(a, v(u(t))+4)) = t
ab:
	*I(p.Add(a, v(u(d))+368)) = t
	cE = m.G1
	cF = *I(p.Add(a, v(u(c))+1400))
	cG = *I(p.Add(a, v(u(c))+1396))
	l = cG
ac:
	if l == cF {
		goto i
	}
	cH = *I(p.Add(a, v(u(l0))+12))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aV = Fn27609(m, cH, cI, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ai = 1
	if aV == 0 {
		n = ai
		goto e
	}
	cL = *I(p.Add(a, v(u(l0))+12))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	aW = Fn27609(m, cL, cM, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if aW == 0 {
		n = ai
		goto e
	}
	aX = Fn28189(m, l0, aV, aW)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if aX == 0 {
		n = ai
		goto e
	}
	z = *I(p.Add(a, v(u(d))+368))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cE+380)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aj = *I(p.Add(a, v(u(K))+4))
	if u(cR-aj) < 8 {
		goto ad
	}
	*I(p.Add(a, v(u(K))+4)) = aj + 8
	w = aj
ae:
	if w != 0 {
		goto af
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4))) = 0
ag:
	l = l + 16
	goto ac
ah:
	cq = 0
	*B(p.Add(a, u(F))) = b(cq)
	goto V
T:
	aO = ag + 4
	*I(p.Add(a, v(u(af))+12)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if aP != 0 {
		G = aP
		ag = aO
		goto m
	}
	goto ah
e:
	Fn23920(m, l0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+368)) = ba
	ea = *J(p.Add(a, v(u(c))+3528))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = ea
	*I(p.Add(a, v(u(d))+968)) = b4
	*I(p.Add(a, v(u(d))+124)) = b6
	*I(p.Add(a, v(u(d))+120)) = b8
	*I(p.Add(a, v(u(d))+116)) = b9
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(c+3536)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+892)), 0, 8))) = eb
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(c+3544)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+900)), 0, 4))) = dw
	base.MemoryCopy(m, aG, c+1408, i(44))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 72, 4)))
	if dy == 3 {
		o = n
		goto d
	}
	Fn24192(m, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	o = n
	goto d
i:
	cY = m.G1
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY+380)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	ak = *I(p.Add(a, v(u(L))+4))
	if u(c0-ak) < 8 {
		goto ai
	}
	*I(p.Add(a, v(u(L))+4)) = ak + 8
	x = ak
aj:
	if x != 0 {
		goto ak
	}
	c4 = *I(p.Add(a, v(u(d))+336))
	*I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4))) = 0
al:
	aY = 0
	*B(p.Add(a, v(u(c))+124)) = b(aY)
	*I(p.Add(a, v(u(c))+120)) = aY
	*I(p.Add(a, v(u(c))+116)) = 15060140
	*J(p.Add(a, v(u(c))+108)) = 0
	d4 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+96)) = d4
	d5 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(c))+88)) = d5
	c7 = *I(p.Add(a, v(u(A))+100))
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	d7 = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+40)) = d7
	d8 = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+32)) = d8
	aZ = Fn16200(m, c+40, c+32, c+108, c7, base.I32_wrap_i64(j(v(d6&1048576)>>20)))
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto n
	}
	if aZ != 0 {
		al = 1
		goto am
	}
	*B(p.Add(a, v(u(c))+80)) = b(aq)
	*I(p.Add(a, v(u(c))+76)) = 9971200
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1945, 1))))
	*B(p.Add(a, v(u(c))+81)) = b(c9)
	*I(p.Add(a, v(u(c))+84)) = c + 108
	da = Fn26622(m, l0, 2, c+76, c+1452)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto n
	}
	al = 0
am:
	df = i(*B(p.Add(a, v(u(c))+124)))
	if df != 1 {
		goto an
	}
	a1 = 0
	*I(p.Add(a, v(u(c))+120)) = a1
	*B(p.Add(a, v(u(c))+124)) = b(a1)
	dg = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, dg)
	a = m.M
an:
	if aZ != 0 {
		n = al
		goto e
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 88, 4)))
	m.T0[di].(func(*base.Module, i))(m, q)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *I(p.Add(a, v(u(c))+1452))
	dl = *I(p.Add(a, v(u(c))+1456))
	dm = *I(p.Add(a, v(u(c))+1460))
	dn = *I(p.Add(a, u(q)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 48, 4)))
	dp = m.T0[do].(func(*base.Module, i, i, i, i) i)(m, q, dk, dl, dm)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *I(p.Add(a, u(q)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 92, 4)))
	dt = m.T0[ds].(func(*base.Module, i) i)(m, q)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		goto ao
	}
	a2 = al
ap:
	n = a2
	goto e
X:
	cy = Fn9478(m, ah)
	a = m.M
	a6 = base.I64_extend_i32_u(cy) << 32
	goto Y
Z:
	aU = aT
	goto aa
ad:
	cS = Fn52150(m, K, 8)
	a = m.M
	cT = m.ExcPending
	if cT == 0 {
		w = cS
		goto ae
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aX
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(z))+4)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4))) = w
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, v(u(z))+8)) = cX + 1
	goto ag
ai:
	c1 = Fn52150(m, L, 8)
	a = m.M
	c2 = m.ExcPending
	if c2 == 0 {
		x = c1
		goto aj
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = l1
	c5 = *I(p.Add(a, v(u(d))+336))
	*I(p.Add(a, v(u(d))+336)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4))) = x
	c6 = *I(p.Add(a, v(u(d))+340))
	*I(p.Add(a, v(u(d))+340)) = c6 + 1
	goto al
n:
	dc = i(m.ExcTag)
	d9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	if dd != 1 {
		goto aq
	}
	a0 = 0
	*I(p.Add(a, v(u(c))+120)) = a0
	*B(p.Add(a, v(u(c))+124)) = b(a0)
	de = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, de)
	a = m.M
aq:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(d9)
		m.ExcPending = 1
	}
	goto a
ao:
	a2 = 1
	goto ap
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, bl, c, ai, K, bm, bn, bo, bp, L, bq, br, aO, aP, bs, N i
	var bt, bu, bv, bw, aj, bx, by, ak, bz, aQ, O, bA, bB, bC, bD, P i
	var bE, bF, aR, aS, bG, Q, bH, bI, bJ, bK, al, aT, bL, bM, bN, bO i
	var bP, bQ, R, am, an, ao, T, n, bR, bS, bT, bU, q, bV, bW, ap i
	var bX, bY, aq, bZ, b0, D, b1, b2, b3, ar, b4, s, b5, t, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, E, ch, as, ci, aU, cj, ck i
	var cl, aV, aW, aX, aY, cm, aZ, U, V, cn, co, cp, at, W, au, av i
	var aw, ax, cq, cr, cs, X, ct, cu, x, cv, cw, cx, cy, a0, cz, Y i
	var cA, cB, cC, cD, cE, ay, az, cF, cG, cH, Z, cI, cJ, y, cK, cL i
	var cM, cN, a1, cO, aa, cP, cQ, cR, cS, cT, aA, cU, a2, cV, cW, cX i
	var a3, cY, cZ, c0, a4, c1, c2, aB, a5, aC, aD, a6, aE, c3, c4, c5 i
	var aF, aG, a7, aH, c6, c7, c8, ab, g, l, o, a8, w, c9, da, aI i
	var db, dc, dd, z, de, df, a9, dg, dh, di, dj, dk, dl, dm, A, dn i
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD i
	var dE, ba, bb, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, ac, ad, ae i
	var dP, dQ, d, e, f, dR, dS, dT, dU, dV, dW, aJ, aK, aL, aM, bc i
	var dX, dY, F, af, ag, ah, dZ, d0, d1, d2, d3, d4, bd, d5, be, d6 i
	var d7, C, d8, G, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek i
	var el, em, en, eo, ep, eq, bf, er, es, bg, et, eu, bh, ev, bi, ew i
	var ex, ey, ez, eA, eB, bj, eC, eD i
	var aN, eE, eF, eG, eH, eI, bk, eJ, eK, eL, eM, eN, eO, eP, eQ j
	_, _, _, _, _, _, _ = b8, cq, cF, dP, d3, eb, en
	r = 0
	bl = m.G0
	c = bl - 1104
	m.G0 = c
	if l3 != 0 {
		goto A
	}
	ai = 0
	R = ai
	am = ai
	an = ai
	ao = r
o:
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1096)), 0, 4))) = T
	aN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1088, 8))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1080)), 0, 4))) = T
	*J(p.Add(a, v(u(c))+1072)) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1064)), 0, 4))) = T
	*J(p.Add(a, v(u(c))+1056)) = aN
	*I(p.Add(a, v(u(c))+1052)) = T
	if R == 0 {
		goto B
	}
	n = 0
	bR = Fn21353(m, R, n, an, am, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		d = n
		e = n
		f = n
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	Fn16182(m, c+1052, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		d = n
		e = n
		f = n
		goto a
	}
	Fn16182(m, c, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		d = n
		e = n
		f = n
		goto a
	}
C:
	at = *I(p.Add(a, v(u(c))+1052))
	if at != 0 {
		goto D
	}
	W = 0
	F = W
	af = W
	ag = W
	ah = W
i:
	Fn16182(m, c+1052, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	d0 = i(*S(p.Add(a, v(u(c))+1083)))
	if -1 < d0 {
		goto E
	}
	d1 = *I(p.Add(a, v(u(c))+1072))
	d2 = *I(p.Add(a, v(u(c))+1080))
	Fn9018(m, d1, d2&2147483647)
	a = m.M
E:
	if -1 < base.I32_extend8_s(ah) {
		goto F
	}
	Fn9018(m, ag, af&2147483647)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+1044)) = F
	if F != 0 {
		goto G
	}
	d3 = Fn9646(m, l0, 9359917)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto j
	}
k:
	Fn16182(m, c+1044, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto b
	}
	m.G0 = c + 1104
	return
A:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, K)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 1 {
		aj = K
		goto H
	}
	L = K
I:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	aO = 2
	aP = *I(p.Add(a, v(u(L))+36))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bq+br<<(uint(aO)%32)+i(u(aP)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bs+aP&255<<(uint(aO)%32))), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv == 1 {
		L = N
		goto I
	}
	aj = N
H:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	ak = m.T0[by].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	O = *I(p.Add(a, v(u(l3))+16))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	bC = m.T0[bB].(func(*base.Module, i) i)(m, O)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC != 1 {
		al = O
		goto J
	}
	P = O
K:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	aR = 2
	aS = *I(p.Add(a, v(u(P))+36))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bE+bF<<(uint(aR)%32)+i(u(aS)>>6)&67108860)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bG+aS&255<<(uint(aR)%32))), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, Q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if bJ == 1 {
		P = Q
		goto K
	}
	al = Q
J:
	aT = base.B2i32(ak != 4)
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, al)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN == 4 {
		R = aQ
		am = aT
		an = 0
		ao = ak
		goto o
	}
	bP = *I(p.Add(a, v(u(l3))+12))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 300, 4)))
	R = aQ
	am = aT
	an = bQ
	ao = ak
	goto o
b:
	return
d:
	bc = 0
	Fn12039(m, c+1048, bc)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	Fn16182(m, c+1084, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	F = bc
	af = g
	ag = l
	ah = o
	goto i
l:
	*I(p.Add(a, v(u(c))+1052)) = 0
	F = aJ
	af = aK
	ag = aL
	ah = aM
	goto i
L:
	dW = *I(p.Add(a, v(u(c))+1052))
	aJ = dW
	aK = ac
	aL = ad
	aM = ae
	goto l
a:
	dR = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn16182(m, c+1052, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	dT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1083, 1))))
	if -1 < dT {
		goto M
	}
	dU = *I(p.Add(a, v(u(c))+1072))
	dV = *I(p.Add(a, v(u(c))+1080))
	Fn9018(m, dU, dV&2147483647)
	a = m.M
M:
	if -1 < base.I32_extend8_s(f) {
		goto N
	}
	Fn9018(m, e, d&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(dR)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto b
B:
	q = Fn52206(m, 24, 16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto O
	}
	if q == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10836904
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = ap
	*I(p.Add(a, v(u(q))+12)) = ap
	bX = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(q))+16)) = bX
	*I(p.Add(a, v(u(q))+8)) = q + 12
P:
	*I(p.Add(a, v(u(c))+1084)) = q
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4304, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 932, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	D = m.T0[b0].(func(*base.Module, i) i)(m, aq)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		E = aq
		goto c
	}
	if D == 40 {
		goto Q
	}
	if D != 5 {
		goto R
	}
Q:
	b2 = Fn21354(m, c+1084, 276267, 262665)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		E = D
		goto c
	}
	ar = Fn21354(m, c+1084, 389297, 262505)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		E = D
		goto c
	}
	if b2|ar != 0 {
		aV = ar
		aW = r
		goto p
	}
	aX = ar
	aY = r
S:
	cm = *I(p.Add(a, v(u(c))+1084))
	*I(p.Add(a, v(u(c))+1084)) = 0
	aZ = cm
	U = aX
	V = aY
T:
	Fn16182(m, c+1084, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		d = U
		e = r
		f = V
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	Fn16182(m, c+1052, aZ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		d = U
		e = r
		f = V
		goto a
	}
	Fn16182(m, c, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		d = U
		e = r
		f = V
		goto a
	}
	goto C
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		d = ao
		e = r
		f = r
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aZ = 0
	U = aV
	V = aW
	goto T
U:
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < cj {
		goto V
	}
	ck = *I(p.Add(a, u(s)))
	cl = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
V:
	if cb == 0 {
		aX = t
		aY = s
		goto S
	}
	aV = t
	aW = s
	goto p
c:
	ch = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = 0
	Fn16182(m, c+1084, as)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		d = E
		e = r
		f = as
		goto a
	}
	aU = 0
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	d = aU
	e = aU
	f = as
	goto a
R:
	s = Fn9646(m, c, 276267)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		E = D
		goto c
	}
	t = Fn52206(m, 20, 16)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto W
	}
	if t == 0 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 0
	b8 = Fn9646(m, t+8, 1017159)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto Y
	}
X:
	cb = Fn28845(m, q, s, t)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto q
	}
	goto U
W:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		E = D
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cd = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < ce {
		goto Z
	}
	cf = *I(p.Add(a, u(s)))
	cg = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	E = t
	goto c
Y:
	ca = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, t)
	a = m.M
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto q
D:
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4300, 4)))
	switch av {
	case 0:
		goto aa
	case 1, 2, 3:
		aJ = at
		aK = au
		aL = au
		aM = au
		goto l
	case 4:
		goto r
	case 5:
		goto ab
	case 6:
		goto s
	case 7:
		goto t
	default:
	}
	switch av + -40 {
	case 0:
		goto ac
	case 1:
		goto u
	default:
	}
	aw = 0
	switch av + -74 {
	case 0:
		goto t
	case 1:
		goto r
	default:
		aJ = at
		aK = aw
		aL = aw
		aM = aw
		goto l
	}
m:
	dP = Fn21355(m, c+1052, 388729, c+1056)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		d = ac
		e = ad
		f = ae
		goto a
	}
	goto L
g:
	o = i(u(g) >> 24)
	if g < 0 {
		goto ad
	}
	a8 = o
ae:
	if a8 == 0 {
		ac = g
		ad = l
		ae = o
		goto m
	}
	w = Fn52206(m, 24, 16)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto af
	}
	if w == 0 {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10836904
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4))) = aI
	*I(p.Add(a, v(u(w))+12)) = aI
	db = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(w))+16)) = db
	*I(p.Add(a, v(u(w))+8)) = w + 12
	*I(p.Add(a, v(u(c))+1084)) = w
	dc = Fn21355(m, c+1084, 276267, c+1088)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto e
	}
	if dc != 0 {
		goto v
	}
	z = Fn52206(m, 24, 16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto ah
	}
	if z != 0 {
		goto ai
	}
	*I(p.Add(a, v(u(c))+1048)) = 0
	goto d
aj:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*J(p.Add(a, u(Y))) = 0
	a7 = Y + 8
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, u(a7))) = 0
	*I(p.Add(a, v(u(c))+1092)) = aG
	*I(p.Add(a, v(u(c))+1088)) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1096, 4))) = aH
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < c6 {
		ab = aG
		g = aH
		l = aF
		goto g
	}
	c7 = *I(p.Add(a, u(x)))
	c8 = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, c7, c8&2147483647)
	a = m.M
	ab = aG
	g = aH
	l = aF
	goto g
ak:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*J(p.Add(a, u(aa))) = 0
	a6 = aa + 8
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	*I(p.Add(a, u(a6))) = 0
	*I(p.Add(a, v(u(c))+1092)) = aD
	*I(p.Add(a, v(u(c))+1088)) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1096, 4))) = aE
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < c3 {
		ab = aD
		g = aE
		l = aC
		goto g
	}
	c4 = *I(p.Add(a, u(y)))
	c5 = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
	ab = aD
	g = aE
	l = aC
	goto g
n:
	a5 = 0
	ac = aB
	ad = a5
	ae = a5
	goto m
t:
	c0 = 6
	*B(p.Add(a, v(u(c))+1067)) = b(c0)
	a4 = 0
	*B(p.Add(a, v(u(c))+1062)) = b(a4)
	c1 = *I(p.Add(a, base.MemoryEA(m, 0, 374163, 4)))
	*I(p.Add(a, v(u(c))+1056)) = c1
	c2 = i(*H(p.Add(a, base.MemoryEA(m, 0, 374167, 2))))
	*H(p.Add(a, v(u(c))+1060)) = h(c2)
	aB = a4
	goto n
r:
	cX = 6
	*B(p.Add(a, v(u(c))+1067)) = b(cX)
	a3 = 0
	*B(p.Add(a, v(u(c))+1062)) = b(a3)
	cY = *I(p.Add(a, base.MemoryEA(m, 0, 377770, 4)))
	*I(p.Add(a, v(u(c))+1056)) = cY
	cZ = i(*H(p.Add(a, base.MemoryEA(m, 0, 377774, 2))))
	*H(p.Add(a, v(u(c))+1060)) = h(cZ)
	aB = a3
	goto n
aa:
	cU = 6
	*B(p.Add(a, v(u(c))+1067)) = b(cU)
	a2 = 0
	*B(p.Add(a, v(u(c))+1062)) = b(a2)
	cV = *I(p.Add(a, base.MemoryEA(m, 0, 97661, 4)))
	*I(p.Add(a, v(u(c))+1056)) = cV
	cW = i(*H(p.Add(a, base.MemoryEA(m, 0, 97665, 2))))
	*H(p.Add(a, v(u(c))+1060)) = h(cW)
	aB = a2
	goto n
u:
	cH = 7
	*B(p.Add(a, v(u(c))+1067)) = b(cH)
	Z = 0
	*B(p.Add(a, v(u(c))+1063)) = b(Z)
	cI = *I(p.Add(a, base.MemoryEA(m, 0, 440977, 4)))
	*I(p.Add(a, v(u(c))+1056)) = cI
	cJ = *I(p.Add(a, base.MemoryEA(m, 0, 440980, 4)))
	*I(p.Add(a, v(u(c))+1059)) = cJ
	y = Fn9646(m, c, 1515695)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		d = Z
		e = Z
		f = Z
		goto a
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4304, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 312, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 100, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 232, 4)))
	cO = Fn9478(m, a1)
	a = m.M
	aa = Fn7953(m, y, a1, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto al
	}
	goto ak
ac:
	az = 0
	cF = Fn7950(m, c+1072, 142038, 14)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		d = az
		e = az
		f = az
		goto a
	}
	goto u
s:
	cs = 6
	*B(p.Add(a, v(u(c))+1067)) = b(cs)
	X = 0
	*B(p.Add(a, v(u(c))+1062)) = b(X)
	ct = *I(p.Add(a, base.MemoryEA(m, 0, 68420, 4)))
	*I(p.Add(a, v(u(c))+1056)) = ct
	cu = i(*H(p.Add(a, base.MemoryEA(m, 0, 68424, 2))))
	*H(p.Add(a, v(u(c))+1060)) = h(cu)
	x = Fn9646(m, c, 1515682)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		d = X
		e = X
		f = X
		goto a
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4304, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 312, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 100, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 232, 4)))
	cz = Fn9478(m, a0)
	a = m.M
	Y = Fn7953(m, x, a0, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto am
	}
	goto aj
ab:
	ax = 0
	cq = Fn7950(m, c+1072, 142001, 13)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		d = ax
		e = ax
		f = ax
		goto a
	}
	goto s
am:
	cB = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cC {
		goto an
	}
	cD = *I(p.Add(a, u(x)))
	cE = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, cD, cE&2147483647)
	a = m.M
an:
	ay = 0
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	d = ay
	e = ay
	f = ay
	goto a
al:
	cQ = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cR {
		goto ao
	}
	cS = *I(p.Add(a, u(y)))
	cT = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
ao:
	aA = 0
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	d = aA
	e = aA
	f = aA
	goto a
ad:
	a8 = ab
	goto ae
af:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		d = g
		e = l
		f = o
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dL = *I(p.Add(a, v(u(c))+1084))
	*I(p.Add(a, v(u(c))+1084)) = 0
	Fn16182(m, c+1052, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		d = g
		e = l
		f = o
		goto a
	}
	Fn12039(m, c+1048, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		d = g
		e = l
		f = o
		goto a
	}
	Fn16182(m, c+1084, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		d = g
		e = l
		f = o
		goto a
	}
	ac = g
	ad = l
	ae = o
	goto m
ap:
	if dF != 0 {
		goto d
	}
	goto w
e:
	dJ = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn16182(m, c+1084, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		d = g
		e = l
		f = o
		goto a
	}
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	d = g
	e = l
	f = o
	goto a
v:
	a9 = 0
	Fn16182(m, c+1084, a9)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto e
	}
	F = a9
	af = g
	ag = l
	ah = o
	goto i
ag:
	*I(p.Add(a, v(u(c))+1084)) = 0
	goto v
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10836944
	bk = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 8))) = bk
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 8))) = bk
	dh = 0
	di = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4))) = di
	*I(p.Add(a, v(u(c))+1048)) = z
	dj = *I(p.Add(a, v(u(c))+1052))
	*I(p.Add(a, v(u(c))+1052)) = dh
	dk = Fn28843(m, z, 0, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto h
	}
	if dk != 0 {
		goto d
	}
	dm = *I(p.Add(a, v(u(c))+1084))
	A = Fn9646(m, c, 104235)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto h
	}
	do = *I(p.Add(a, v(u(c))+1048))
	*I(p.Add(a, v(u(c))+1048)) = 0
	dp = Fn28845(m, dm, A, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto aq
	}
	dv = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < dv {
		goto ar
	}
	dw = *I(p.Add(a, u(A)))
	dx = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, dw, dx&2147483647)
	a = m.M
ar:
	if dp != 0 {
		goto d
	}
	dy = *I(p.Add(a, v(u(c))+1084))
	dz = *I(p.Add(a, v(u(l2))+v(k[7])))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 8, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 100, 4)))
	dC = Fn21356(m, dy, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto h
	}
	if dC != 0 {
		goto d
	}
	dE = *I(p.Add(a, v(u(c))+1076))
	ba = i(*S(p.Add(a, v(u(c))+1083)))
	if ba < 0 {
		goto as
	}
	bb = ba
at:
	if bb == 0 {
		goto w
	}
	dF = Fn21355(m, c+1084, 389297, c+1072)
	a = m.M
	dG = m.ExcPending
	if dG == 0 {
		goto ap
	}
h:
	dH = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn12039(m, c+1048, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto e
	}
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	goto e
aq:
	dr = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ds = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < ds {
		goto au
	}
	dt = *I(p.Add(a, u(A)))
	du = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, dt, du&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(dr)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	goto h
as:
	bb = dE
	goto at
av:
	eB = i(*B(p.Add(a, v(u(c))+16)))
	if eB != 1 {
		goto k
	}
	bj = 0
	*I(p.Add(a, v(u(c))+12)) = bj
	*B(p.Add(a, v(u(c))+16)) = b(bj)
	eC = *I(p.Add(a, u(c)))
	Fn9058(m, eC)
	a = m.M
	goto k
j:
	ez = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn16182(m, c+1044, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ez)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto b
G:
	if l1 != l2 {
		bh = F
		goto x
	}
	bd = 0
	*B(p.Add(a, v(u(c))+16)) = b(bd)
	*I(p.Add(a, v(u(c))+12)) = 1024
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*I(p.Add(a, v(u(c))+4)) = bd
	*I(p.Add(a, u(c))) = c + 17
	Fn21415(m, l2, l3, c)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto f
	}
	be = *I(p.Add(a, v(u(c))+4))
	if be == 0 {
		goto y
	}
	d6 = *I(p.Add(a, v(u(c))+1044))
	d7 = *I(p.Add(a, u(c)))
	C = Fn9646(m, c+1088, 22206)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto f
	}
	G = Fn52206(m, 20, 16)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto aw
	}
	if G == 0 {
		goto ax
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 0
	eb = Fn9782(m, G+8, d7, be)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto ay
	}
ax:
	ee = Fn28845(m, d6, C, G)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto z
	}
	ek = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < ek {
		goto az
	}
	el = *I(p.Add(a, u(C)))
	em = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, el, em&2147483647)
	a = m.M
az:
	if ee == 0 {
		goto y
	}
	en = Fn9646(m, l0, 9359917)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto f
	}
	goto av
x:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 1168, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 36, 4)))
	m.T0[ex].(func(*base.Module, i, i, i))(m, l0, bi, bh)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto j
	}
	goto k
y:
	es = i(*B(p.Add(a, v(u(c))+16)))
	if es != 1 {
		goto aA
	}
	bg = 0
	*I(p.Add(a, v(u(c))+12)) = bg
	*B(p.Add(a, v(u(c))+16)) = b(bg)
	et = *I(p.Add(a, u(c)))
	Fn9058(m, et)
	a = m.M
aA:
	eu = *I(p.Add(a, v(u(c))+1044))
	bh = eu
	goto x
f:
	ep = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if eq != 1 {
		goto aB
	}
	bf = 0
	*I(p.Add(a, v(u(c))+12)) = bf
	*B(p.Add(a, v(u(c))+16)) = b(bf)
	er = *I(p.Add(a, u(c)))
	Fn9058(m, er)
	a = m.M
	*J(p.Add(a, u(c))) = 0
aB:
	{
		m.ExcTag = u(ep)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto j
aw:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eg = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eh = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < eh {
		goto aC
	}
	ei = *I(p.Add(a, u(C)))
	ej = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
aC:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto f
ay:
	ed = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, G)
	a = m.M
	{
		m.ExcTag = u(ed)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto z
}
func Fn22714(m *base.Module, l0 int32) int32 {
	a := m.M
	var b3, c, b4, b5, n, b6, b7, ag, bg, b8, ah, bh, w, bi, ai, b9 i
	var ca, cb, bj, A, cc, aj, ak, cd, ce, al, bk, O, bl, am, bm, an i
	var cf, ao, ap, cg, aq, ar, ch, ci, cj, ck, cl, cm, cn, as, co, C i
	var cp, cq, cr, cs, ct, cu, D, h, cv, P, cw, at, cx, cy, cz, cA i
	var bn, cB, cC, cD, H, s, d, e, t, K, L, bo, cE, cF, bp, cG i
	var cH, au, cI, cJ, cK, bq, cL, cM, cN, cO, br, cP, cQ, bs, cR, cS i
	var av, cT, cU, cV, bt, cW, cX, cY, cZ, c0, aw, c1, o, c2, c3, ax i
	var bu, c4, ay, bv, x, bw, az, c5, c6, c7, bx, E, c8, aA, aB, c9 i
	var da, aC, by, Q, bz, aD, bA, aE, db, aF, aG, dc, aH, aI, bB, dd i
	var de, bC, df, dg, aJ, dh, di, dj, bD, dk, dl, dm, dn, do, R, bE i
	var aK, dp, aL, bF, bG, N, dq, dr, ds, aM, aN, bH, T, l, dt, du i
	var dv, dw, dx, dy, bI, aO, dz, bJ, dA, dB, dC, dD, dE, dF, dG, dH i
	var dI, dJ, dK, dL, q, dM, dN, aP, bK, dO, aQ, bL, y, bM, aR, dP i
	var dQ, dR, bN, F, dS, aS, aT, dT, dU, aU, bO, U, bP, aV, bQ, aW i
	var dV, aX, aY, dW, aZ, a0, dX, dY, bR, dZ, d0, d1, d2, d3, r, d4 i
	var d5, a1, bS, d6, a2, bT, z, bU, a3, d7, d8, d9, bV, G, ea, a4 i
	var a5, eb, ec, a6, bW, V, bX, a7, bY, a8, ed, a9, ba, ee, bb, bc i
	var ef, eg, bZ, eh, ei, ej, ek, el, em, en, eo, ep, eq, W, X, Y i
	var Z, aa, f, g, er, es, et, ab, eu, ev, bd, b0, ew, ex, ey, ez i
	var eA, ac, eB, eC, ad, ae, eD, be, b1, eE, eF, eG, af i
	var eH, eI, eJ, b2, bf, eK, eL, eM, eN, eO, eP j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ch, ck, cm, cz, dk, dn, dZ, d2, eh, ek, en, ep, es, ez, eB
	b3 = m.G0
	c = b3 - 128
	m.G0 = c
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))))
	if b4 != 1 {
		af = 0
		goto d
	}
	b5 = i(*B(p.Add(a, v(u(l0))+72)))
	if b5 != 0 {
		goto k
	}
	n = Fn9626(m, c+68)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = 0
	bg = Fn64572(m, b7, 65536, ag, ag)
	a = m.M
	if bg == ag {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = 3
F:
	b8 = *I(p.Add(a, u(n)))
	ah = 0
	bh = Fn64572(m, b8, 2, ah, ah)
	a = m.M
	if bh == ah {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = 10902
G:
	w = 57
H:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[8]))), 0, 1))))
	if bi == 47 {
		goto l
	}
	if bi == 92 {
		goto l
	}
	w = w + -1
	goto H
d:
	m.G0 = c + 128
	return af
k:
	as = Fn9013(m, 9272, 9685386)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if as != 0 {
		goto I
	}
	af = 1
	goto d
b:
	return 0
l:
	ai = 0
	if j(1)<<(uint(base.I64_extend_i32_u(w+-3))%64)&567489805287424 == 0 {
		A = ai
		goto e
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[9]))), 0, 1))))
	if b9 != 112 {
		A = ai
		goto e
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[10]))), 0, 1))))
	if ca != 108 {
		A = ai
		goto e
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[11]))), 0, 1))))
	if cb == 95 {
		goto J
	}
	bj = 0
K:
	A = bj
e:
	if A == 0 {
		goto m
	}
	cc = *I(p.Add(a, u(n)))
	aj = 0
	ak = Fn64572(m, cc, 512, aj, aj)
	a = m.M
	if ak == aj {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = A
	cd = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = cd
m:
	ce = *I(p.Add(a, u(n)))
	al = 0
	bk = Fn64572(m, ce, 128, al, al)
	a = m.M
	if bk == al {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = 295
L:
	O = 53
M:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(k[11]))), 0, 1))))
	if bl == 47 {
		goto n
	}
	if bl == 92 {
		goto n
	}
	am = -1
	bm = O + am
	if bm != am {
		O = bm
		goto M
	}
	an = am
N:
	cf = *I(p.Add(a, u(n)))
	ao = 0
	ap = Fn64572(m, cf, 64, ao, ao)
	a = m.M
	if ap == ao {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = 52 - an
	*I(p.Add(a, u(ap))) = an + 507718
O:
	cg = *I(p.Add(a, u(n)))
	aq = 0
	ar = Fn64572(m, cg, 256, aq, aq)
	a = m.M
	if ar == aq {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = 9
	*I(p.Add(a, u(ar))) = 85465
P:
	ch = Fn9627(m, n, 10902, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto Q
	}
	cm = Fn9629(m, n)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	goto k
J:
	bj = 305676
	goto K
Q:
	cj = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ck = Fn9629(m, n)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto b
n:
	an = O
	goto N
I:
	C = Fn24075(m, as, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 3380, 4))) = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = C
	cr = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cr+384)), 0, 4))) = C
	cs = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 4404, 1))) = b(cs)
	ct = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ct+380)), 0, 4))) = C + 12
	cu = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 6204, 4))) = cu
	D = 0
	h = *I(p.Add(a, v(u(c))+48))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6232, 1))) = b(D)
	*B(p.Add(a, v(u(h))+1716)) = b(D)
	*I(p.Add(a, v(u(h))+v(k[12]))) = 512
	cv = *I(p.Add(a, v(u(h))+v(k[13])))
	*I(p.Add(a, base.MemoryEA(m, v(u(cv)), 824, 4))) = 32768
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = D
	*J(p.Add(a, v(u(c))+116)) = 0
	P = *I(p.Add(a, v(u(h))+1028))
	*I(p.Add(a, v(u(c))+68)) = P
	base.MemoryFill(m, c+72, i(0), i(40))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 184, 4)))
	*I(p.Add(a, v(u(c))+112)) = cw
	*I(p.Add(a, v(u(P))+184)) = c + 68
	at = 0
	cx = Fn46823(m, P, c+116, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		f = D
		g = at
		goto a
	}
	if cx == 0 {
		goto S
	}
	cz = Fn46843(m, c+68)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		f = D
		g = at
		goto a
	}
	ad = 1
o:
	ae = *I(p.Add(a, v(u(c))+116))
	if ae == 0 {
		goto T
	}
	*I(p.Add(a, v(u(c))+120)) = ae
	eD = *I(p.Add(a, v(u(c))+124))
	Fn9018(m, ae, eD-ae)
	a = m.M
T:
	be = *I(p.Add(a, v(u(c))+48))
	b1 = 0
	*I(p.Add(a, v(u(c))+48)) = b1
	if be == b1 {
		af = ad
		goto d
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 4, 4)))
	m.T0[eF].(func(*base.Module, i))(m, be)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto b
	}
	af = ad
	goto d
R:
	cq = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, as)
	a = m.M
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto b
f:
	eB = Fn46843(m, c+68)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	if d == 0 {
		ad = ac
		goto o
	}
	Fn9018(m, d, e-d)
	a = m.M
	ad = ac
	goto o
p:
	ac = 1
	goto f
U:
	ez = Fn9629(m, o)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	goto p
q:
	ev = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	b0 = 0
	*I(p.Add(a, v(u(c))+48)) = b0
	if bd == b0 {
		goto V
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 4, 4)))
	m.T0[ex].(func(*base.Module, i))(m, bd)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
V:
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto b
a:
	er = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	es = Fn46843(m, c+68)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto q
	}
	if f == 0 {
		goto W
	}
	Fn9018(m, f, g-f)
	a = m.M
W:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if ab == 0 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = ab
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	Fn9018(m, ab, eu-ab)
	a = m.M
X:
	{
		m.ExcTag = u(er)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto q
S:
	bn = Fn22698(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		f = D
		g = at
		goto a
	}
	cC = *I(p.Add(a, v(u(c))+120))
	cD = *I(p.Add(a, v(u(c))+116))
	H = 0
	s = cD
	d = H
	e = H
	t = H
	K = H
	L = H
Y:
	if s == cC {
		goto Z
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+-48)), 0, 4)))
	bp = bo + cF
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 20, 4)))
	au = m.T0[cH].(func(*base.Module, i) i)(m, bp)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		f = d
		g = e
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(au)), 11, 1))))
	if cK < 0 {
		goto aa
	}
	bq = au
ab:
	cL = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 32, 4)))
	cN = m.T0[cM].(func(*base.Module, i, i, i) i)(m, 16043876, bq, 84411)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		f = d
		g = e
		goto a
	}
	if cN != 0 {
		goto ac
	}
	W = d
	X = e
	Y = t
	Z = K
	aa = 1
g:
	s = s + 4
	d = W
	e = X
	t = Y
	K = Z
	L = aa
	goto Y
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = bH
	X = aM + N<<2
	Y = aN + 4
	Z = K
	aa = L
	goto g
Z:
	T = d
ad:
	if T == t {
		goto ae
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(c))+52)) = dt
	du = Fn22733(m, l+20, c+52)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto af
	}
	if du == 0 {
		goto t
	}
	dw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))) = b(dw)
	if h != 0 {
		goto ag
	}
	bf = 0
ah:
	dx = *I(p.Add(a, u(l)))
	dy = i(*S(p.Add(a, v(u(l))+11)))
	if dy < 0 {
		goto ai
	}
	bI = l
aj:
	aO = Fn11138(m, c+52, bI)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	bJ = Fn46326(m, h, aO, l)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto ak
	}
	dK = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < dK {
		goto al
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	Fn9058(m, dL)
	a = m.M
al:
	if bJ == 0 {
		goto am
	}
	q = Fn9626(m, c+52)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto c
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aP = 0
	bK = Fn64572(m, dN, 65536, aP, aP)
	a = m.M
	if bK == aP {
		goto an
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = 2
an:
	dO = *I(p.Add(a, u(q)))
	aQ = 0
	bL = Fn64572(m, dO, 2, aQ, aQ)
	a = m.M
	if bL == aQ {
		goto ao
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = 10973
ao:
	y = 57
ap:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[8]))), 0, 1))))
	if bM == 47 {
		goto u
	}
	if bM == 92 {
		goto u
	}
	y = y + -1
	goto ap
aa:
	bq = cJ
	goto ab
ac:
	br = *I(p.Add(a, u(s)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+-48)), 0, 4)))
	bs = br + cQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 20, 4)))
	av = m.T0[cS].(func(*base.Module, i) i)(m, bs)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		f = d
		g = e
		goto a
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(av)), 11, 1))))
	if cV < 0 {
		goto aq
	}
	bt = av
ar:
	cW = *I(p.Add(a, k[14]))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 32, 4)))
	cY = m.T0[cX].(func(*base.Module, i, i, i) i)(m, 16043876, bt, 84399)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		f = d
		g = e
		goto a
	}
	if cY != 0 {
		goto as
	}
	W = d
	X = e
	Y = t
	Z = 1
	aa = L
	goto g
aq:
	bt = cU
	goto ar
as:
	c0 = *I(p.Add(a, u(s)))
	aw = Fn22702(m, s, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		f = d
		g = e
		goto a
	}
	if aw != 0 {
		goto at
	}
	o = Fn9626(m, c+52)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		f = d
		g = e
		goto a
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ax = 0
	bu = Fn64572(m, c3, 65536, ax, ax)
	a = m.M
	if bu == ax {
		goto au
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = 1
au:
	c4 = *I(p.Add(a, u(o)))
	ay = 0
	bv = Fn64572(m, c4, 2, ay, ay)
	a = m.M
	if bv == ay {
		goto av
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = 10972
av:
	x = 57
aw:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[8]))), 0, 1))))
	if bw == 47 {
		goto v
	}
	if bw == 92 {
		goto v
	}
	x = x + -1
	goto aw
at:
	if u(e) <= u(t) {
		goto ax
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = aw
	W = d
	X = e
	Y = t + 4
	Z = K
	aa = L
	goto g
v:
	az = 0
	if j(1)<<(uint(base.I64_extend_i32_u(x+-3))%64)&567489805287424 == 0 {
		E = az
		goto h
	}
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[9]))), 0, 1))))
	if c5 != 112 {
		E = az
		goto h
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[10]))), 0, 1))))
	if c6 != 108 {
		E = az
		goto h
	}
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[11]))), 0, 1))))
	if c7 == 95 {
		goto ay
	}
	bx = 0
az:
	E = bx
h:
	if E == 0 {
		goto w
	}
	c8 = *I(p.Add(a, u(o)))
	aA = 0
	aB = Fn64572(m, c8, 512, aA, aA)
	a = m.M
	if aB == aA {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = E
	c9 = Fn9478(m, E)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = c9
w:
	da = *I(p.Add(a, u(o)))
	aC = 0
	by = Fn64572(m, da, 128, aC, aC)
	a = m.M
	if by == aC {
		goto aA
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = 178
aA:
	Q = 53
aB:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[11]))), 0, 1))))
	if bz == 47 {
		goto x
	}
	if bz == 92 {
		goto x
	}
	aD = -1
	bA = Q + aD
	if bA != aD {
		Q = bA
		goto aB
	}
	aE = aD
aC:
	db = *I(p.Add(a, u(o)))
	aF = 0
	aG = Fn64572(m, db, 64, aF, aF)
	a = m.M
	if aG == aF {
		goto aD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = 52 - aE
	*I(p.Add(a, u(aG))) = aE + 507718
aD:
	dc = *I(p.Add(a, u(o)))
	aH = 0
	aI = Fn64572(m, dc, 256, aH, aH)
	a = m.M
	if aI == aH {
		goto aE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4))) = 27
	*I(p.Add(a, u(aI))) = 122854
aE:
	bB = *I(p.Add(a, u(s)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd+-48)), 0, 4)))
	bC = bB + de
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 20, 4)))
	aJ = m.T0[dg].(func(*base.Module, i) i)(m, bC)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto y
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	dj = i(*S(p.Add(a, base.MemoryEA(m, v(u(aJ)), 11, 1))))
	if dj < 0 {
		goto aF
	}
	bD = aJ
aG:
	*I(p.Add(a, v(u(c))+32)) = bD
	dk = Fn9627(m, o, 10972, c+32)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto y
	}
	goto U
ay:
	bx = 305676
	goto az
y:
	dm = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dn = Fn9629(m, o)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		f = d
		g = e
		goto a
	}
	{
		m.ExcTag = u(dm)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	f = d
	g = e
	goto a
x:
	aE = Q
	goto aC
aF:
	bD = di
	goto aG
ax:
	R = t - d
	bE = R >> 2
	aK = bE + 1
	if u(aK) < 1073741824 {
		goto aH
	}
	Fn22715(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		f = d
		g = e
		goto a
	}
	goto r
aH:
	aL = e - d
	bF = aL >> 1
	if u(aK) < u(bF) {
		goto aI
	}
	bG = aK
aJ:
	if u(aL) < 2147483644 {
		goto aK
	}
	N = 1073741823
aL:
	if N != 0 {
		goto aM
	}
	aM = 0
aN:
	aN = aM + R
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = aw
	bH = aN - bE<<2
	if R == 0 {
		goto aO
	}
	base.MemoryCopy(m, bH, d, R)
aO:
	if d == 0 {
		goto s
	}
	Fn9018(m, d, aL)
	a = m.M
	goto s
aM:
	if u(N) < 1073741824 {
		goto aP
	}
	Fn9770(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		f = d
		g = e
		goto a
	}
	goto r
aI:
	bG = bF
	goto aJ
aK:
	N = bG
	goto aL
aP:
	dr = Fn9012(m, N<<2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		f = d
		g = e
		goto a
	}
	aM = dr
	goto aN
t:
	T = T + 4
	goto ad
z:
	*J(p.Add(a, v(u(h))+1440)) = bf
	if bJ != 0 {
		goto p
	}
	goto t
aQ:
	ep = Fn9629(m, q)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		f = d
		g = e
		goto a
	}
	goto z
aR:
	en = Fn9629(m, r)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		f = d
		g = e
		goto a
	}
	goto z
c:
	em = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if h == 0 {
		goto aS
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 1440, 8))) = bf
aS:
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	f = d
	g = e
	goto a
ae:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 24, 4)))
	dF = Fn22716(m, h, dE, L&1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto aT
	}
	if dF != 0 {
		ac = 1
		goto f
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 28, 4)))
	dI = Fn22716(m, h, dH, K&1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto aU
	}
	ac = dI
	goto f
af:
	f = d
	g = e
	goto a
ag:
	b2 = *J(p.Add(a, v(u(h))+1440))
	*J(p.Add(a, v(u(h))+1440)) = b2&-524545 | 524288
	bf = b2
	goto ah
ai:
	bI = dx
	goto aj
ak:
	dB = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < dC {
		goto aV
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	Fn9058(m, dD)
	a = m.M
aV:
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	goto c
aT:
	f = d
	g = e
	goto a
aU:
	f = d
	g = e
	goto a
am:
	r = Fn9626(m, c+52)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto c
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a1 = 0
	bS = Fn64572(m, d5, 65536, a1, a1)
	a = m.M
	if bS == a1 {
		goto aW
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8))) = 2
aW:
	d6 = *I(p.Add(a, u(r)))
	a2 = 0
	bT = Fn64572(m, d6, 2, a2, a2)
	a = m.M
	if bT == a2 {
		goto aX
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8))) = 10974
aX:
	z = 57
aY:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[8]))), 0, 1))))
	if bU == 47 {
		goto A
	}
	if bU == 92 {
		goto A
	}
	z = z + -1
	goto aY
u:
	aR = 0
	if j(1)<<(uint(base.I64_extend_i32_u(y+-3))%64)&567489805287424 == 0 {
		F = aR
		goto i
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[9]))), 0, 1))))
	if dP != 112 {
		F = aR
		goto i
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[10]))), 0, 1))))
	if dQ != 108 {
		F = aR
		goto i
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[11]))), 0, 1))))
	if dR == 95 {
		goto aZ
	}
	bN = 0
a0:
	F = bN
i:
	if F == 0 {
		goto B
	}
	dS = *I(p.Add(a, u(q)))
	aS = 0
	aT = Fn64572(m, dS, 512, aS, aS)
	a = m.M
	if aT == aS {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = F
	dT = Fn9478(m, F)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4))) = dT
B:
	dU = *I(p.Add(a, u(q)))
	aU = 0
	bO = Fn64572(m, dU, 128, aU, aU)
	a = m.M
	if bO == aU {
		goto a1
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8))) = 196
a1:
	U = 53
a2:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+i(k[11]))), 0, 1))))
	if bP == 47 {
		goto C
	}
	if bP == 92 {
		goto C
	}
	aV = -1
	bQ = U + aV
	if bQ != aV {
		U = bQ
		goto a2
	}
	aW = aV
a3:
	dV = *I(p.Add(a, u(q)))
	aX = 0
	aY = Fn64572(m, dV, 64, aX, aX)
	a = m.M
	if aY == aX {
		goto a4
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4))) = 52 - aW
	*I(p.Add(a, u(aY))) = aW + 507718
a4:
	dW = *I(p.Add(a, u(q)))
	aZ = 0
	a0 = Fn64572(m, dW, 256, aZ, aZ)
	a = m.M
	if a0 == aZ {
		goto a5
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4))) = 27
	*I(p.Add(a, u(a0))) = 122854
a5:
	dX = *I(p.Add(a, u(l)))
	dY = i(*S(p.Add(a, v(u(l))+11)))
	if dY < 0 {
		goto a6
	}
	bR = l
a7:
	*I(p.Add(a, u(c))) = bR
	dZ = Fn9627(m, q, 10973, c)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a8
	}
	goto aQ
aZ:
	bN = 305676
	goto a0
a8:
	d1 = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d2 = Fn9629(m, q)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto c
	}
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto c
C:
	aW = U
	goto a3
a6:
	bR = dX
	goto a7
A:
	a3 = 0
	if j(1)<<(uint(base.I64_extend_i32_u(z+-3))%64)&567489805287424 == 0 {
		G = a3
		goto j
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[9]))), 0, 1))))
	if d7 != 112 {
		G = a3
		goto j
	}
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[10]))), 0, 1))))
	if d8 != 108 {
		G = a3
		goto j
	}
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[11]))), 0, 1))))
	if d9 == 95 {
		goto a9
	}
	bV = 0
ba:
	G = bV
j:
	if G == 0 {
		goto D
	}
	ea = *I(p.Add(a, u(r)))
	a4 = 0
	a5 = Fn64572(m, ea, 512, a4, a4)
	a = m.M
	if a5 == a4 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = G
	eb = Fn9478(m, G)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4))) = eb
D:
	ec = *I(p.Add(a, u(r)))
	a6 = 0
	bW = Fn64572(m, ec, 128, a6, a6)
	a = m.M
	if bW == a6 {
		goto bb
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 8))) = 201
bb:
	V = 53
bc:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[11]))), 0, 1))))
	if bX == 47 {
		goto E
	}
	if bX == 92 {
		goto E
	}
	a7 = -1
	bY = V + a7
	if bY != a7 {
		V = bY
		goto bc
	}
	a8 = a7
bd:
	ed = *I(p.Add(a, u(r)))
	a9 = 0
	ba = Fn64572(m, ed, 64, a9, a9)
	a = m.M
	if ba == a9 {
		goto be
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4))) = 52 - a8
	*I(p.Add(a, u(ba))) = a8 + 507718
be:
	ee = *I(p.Add(a, u(r)))
	bb = 0
	bc = Fn64572(m, ee, 256, bb, bb)
	a = m.M
	if bc == bb {
		goto bf
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4))) = 27
	*I(p.Add(a, u(bc))) = 122854
bf:
	ef = *I(p.Add(a, u(l)))
	eg = i(*S(p.Add(a, v(u(l))+11)))
	if eg < 0 {
		goto bg
	}
	bZ = l
bh:
	*I(p.Add(a, v(u(c))+16)) = bZ
	eh = Fn9627(m, r, 10974, c+16)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto bi
	}
	goto aR
a9:
	bV = 305676
	goto ba
bi:
	ej = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ek = Fn9629(m, r)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto c
	}
	{
		m.ExcTag = u(ej)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto c
E:
	a8 = V
	goto bd
bg:
	bZ = ef
	goto bh
}
func Fn26164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, c, P, bd, ac, s, ad, S, be, ae, t, bf, af, bg, bh, bi i
	var ag, aF, ah, bj, bk, l, V, bl, ai, bm, bn, bo, aj, aG, ak, bp i
	var bq, o, W, br, al, bs, bt, bu, am, aH, an, bv, bw, z, X, bx i
	var ao, by, bz, bA, ap, aI, aq, bB, bC, Q, bD, bE, bF, bG, bH, Y i
	var bI, aJ, R, ar, bJ, bK, bL, n, A, bM, bN, bO, bP, Z, bQ, bR i
	var aa, E, bS, aK, bT, bU, bV, bW, bX, aL, aM, aN, bY, aO, aP, bZ i
	var b0, b1, b2, aQ, aR, b3, b4, aS, ab, b5, b6, aT, b7, b8, b9, ca i
	var aU, F, cb, g, aV, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, w, co, cp, cq, cr, cs, aW, as, ct, cu, cv, cw, cx, cy, cz i
	var aX, cA, cB, cC, cD, cE, cF, cG, cH, cI, aY, cJ, cK, cL, cM, aZ i
	var cN, cO, a0, G, cP, a1, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ i
	var c0, c1, c2, c3, K, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de i
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, at, dt i
	var au, du, dv, dw, av, dx, a2, q, dy, dz, dA, d, dB, x, a3, aw i
	var a4, ax, ay, dC, az, dD, dE, dF, aA, dG, a5, r, dH, dI, dJ, e i
	var dK, y, a6, aB, a7, aC, dL, L, dM, dN, dO, dP, dQ, dR, dS, dT i
	var dU, dV, dW, dX, N, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 i
	var d9, a8, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en i
	var a9, eo, f, aD, ep, eq, er, es, O, et, eu, ev, ew, ex, ba, ey i
	var aE, bb, ez, eA, eB, eC, eD, C, D, eE, eF, eG j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cg, ck, cH, cL, cU, c5, dc, dg, dk, dv, dE, dR, dV, d3, d7
	bc = m.G0
	c = bc - 272
	m.G0 = c
	P = Fn24176(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	ac = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = ac
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = s
	*I(p.Add(a, v(u(c))+120)) = c + 116
	*I(p.Add(a, v(u(c))+104)) = ac
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+108)) = c + 104
	*I(p.Add(a, v(u(c))+92)) = ac
	*I(p.Add(a, v(u(c))+100)) = s
	*I(p.Add(a, v(u(c))+96)) = c + 92
	*B(p.Add(a, v(u(c))+88)) = b(s)
	*I(p.Add(a, v(u(c))+84)) = s
	ad = 15060140
	*I(p.Add(a, v(u(c))+80)) = ad
	aE = 0
	*J(p.Add(a, v(u(c))+72)) = aE
	*B(p.Add(a, v(u(c))+68)) = b(s)
	*I(p.Add(a, v(u(c))+64)) = s
	*I(p.Add(a, v(u(c))+60)) = ad
	*J(p.Add(a, v(u(c))+52)) = aE
	*B(p.Add(a, v(u(c))+48)) = b(s)
	*I(p.Add(a, v(u(c))+44)) = s
	*I(p.Add(a, v(u(c))+40)) = ad
	*J(p.Add(a, v(u(c))+32)) = aE
	S = Fn9478(m, l1)
	a = m.M
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 68, 4)))
	t = *I(p.Add(a, v(u(l0))+12))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	af = *I(p.Add(a, v(u(t))+4))
	if u(bf-af) < 1200 {
		goto m
	}
	*I(p.Add(a, v(u(t))+4)) = af + 1200
	ag = af
n:
	if ag == 0 {
		O = 1
		goto d
	}
	aF = 305464
	ah = 499677
	bj = Fn9478(m, aF)
	a = m.M
	bk = Fn9478(m, ah)
	a = m.M
	l = Fn15140(m, ag, aF, bj, ah, bk, ah, 2)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = l
	V = *I(p.Add(a, v(u(l0))+12))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	ai = *I(p.Add(a, v(u(V))+4))
	if u(bl-ai) < 1200 {
		goto o
	}
	*I(p.Add(a, v(u(V))+4)) = ai + 1200
	aj = ai
p:
	if aj == 0 {
		O = 1
		goto d
	}
	aG = 305464
	ak = 19372
	bp = Fn9478(m, aG)
	a = m.M
	bq = Fn9478(m, ak)
	a = m.M
	o = Fn15140(m, aj, aG, bp, ak, bq, ak, 2)
	a = m.M
	*I(p.Add(a, v(u(c))+20)) = o
	W = *I(p.Add(a, v(u(l0))+12))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	al = *I(p.Add(a, v(u(W))+4))
	if u(br-al) < 1200 {
		goto q
	}
	*I(p.Add(a, v(u(W))+4)) = al + 1200
	am = al
r:
	if am == 0 {
		O = 1
		goto d
	}
	aH = 305464
	an = 277969
	bv = Fn9478(m, aH)
	a = m.M
	bw = Fn9478(m, an)
	a = m.M
	z = Fn15140(m, am, aH, bv, an, bw, an, 2)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = z
	X = *I(p.Add(a, v(u(l0))+12))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	ao = *I(p.Add(a, v(u(X))+4))
	if u(bx-ao) < 1200 {
		goto s
	}
	*I(p.Add(a, v(u(X))+4)) = ao + 1200
	ap = ao
t:
	if ap == 0 {
		O = 1
		goto d
	}
	aI = 305464
	aq = 441484
	bB = Fn9478(m, aI)
	a = m.M
	bC = Fn9478(m, aq)
	a = m.M
	Q = Fn15140(m, ap, aI, bB, aq, bC, aq, 2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4))) = o
	*I(p.Add(a, u(l))) = o
	*I(p.Add(a, v(u(l))+4)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4))) = z
	*I(p.Add(a, u(o))) = z
	*I(p.Add(a, v(u(o))+4)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 92, 4))) = Q
	*I(p.Add(a, u(z))) = Q
	*I(p.Add(a, v(u(z))+4)) = Q
	*I(p.Add(a, v(u(c))+28)) = Q
	bD = Fn24007(m, l0, l)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		O = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 264, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 268, 4))) = l
	bF = Fn26501(m, ae, l0, l, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto h
	}
	base.MemoryCopy(m, c+128, i(10808016), i(144))
	bH = *I(p.Add(a, v(u(l0))+1024))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 268, 4))) = l
	bI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 288, 1))) = b(bI)
	*I(p.Add(a, v(u(Y))+264)) = l
	aJ = 12
	R = c + 128
u:
	ar = Fn9798(m, 212)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if ar == 0 {
		goto g
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	n = Fn13123(m, ar, Y+256, 305464, bK, bL)
	a = m.M
	bb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 8))) = bb
	*I(p.Add(a, u(n))) = 9921212
	A = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 208, 2))) = h(A)
	*I(p.Add(a, v(u(n))+204)) = A
	*B(p.Add(a, v(u(n))+200)) = b(A)
	*I(p.Add(a, v(u(n))+196)) = A
	bM = 65535
	*H(p.Add(a, v(u(n))+192)) = h(bM)
	*I(p.Add(a, v(u(n))+188)) = A
	*B(p.Add(a, v(u(n))+184)) = b(A)
	*I(p.Add(a, v(u(n))+180)) = A
	*J(p.Add(a, v(u(n))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(n+160)), 0, 8))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(n+168)), 0, 4))) = A
	*I(p.Add(a, v(u(n))+48)) = 2
	bN = m.G1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+384)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 1024, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 76, 4)))
	if Z == 0 {
		goto g
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 384, 4)))
	if u(bQ+-15) < 2 {
		goto g
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 400, 4)))
	*I(p.Add(a, v(u(Z))+400)) = bR + 1
g:
	aa = 0
	E = Fn23984(m, l0, ar, l, aa, aa, aa, aa, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = E
	if E == 0 {
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 220, 4)))
	bU = *I(p.Add(a, v(u(l0))+1024))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 168, 4))) = bV
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 340, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 2))))
	aM = 3
	aN = bX + i(u(aL)>>(uint(aM)%32))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	aO = 1
	aP = 7
	bZ = i(j(bY) | j(aO<<(uint(aL&aP)%32)))
	*B(p.Add(a, u(aN))) = b(bZ)
	b0 = *I(p.Add(a, v(u(E))+24))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 344, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	aQ = i(*H(p.Add(a, v(u(E))+104)))
	aR = b2 + i(u(aQ)>>(uint(aM)%32))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	b4 = i(j(b3) | j(aO<<(uint(aQ&aP)%32)))
	*B(p.Add(a, u(aR))) = b(b4)
	aS = aJ + -1
	if aS != 0 {
		aJ = aS
		R = R + 12
		goto u
	}
	ab = 0
v:
	if 3 < u(ab) {
		goto w
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+16+ab<<2)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 100, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 320, 4)))
	m.T0[b8].(func(*base.Module, i))(m, aT)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ab = ab + 1
	goto v
c:
	return 0
m:
	bg = Fn52150(m, t, 1200)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		ag = bg
		goto n
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = i(*B(p.Add(a, v(u(c))+48)))
	if et != 1 {
		goto x
	}
	eu = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, eu)
	a = m.M
x:
	ev = i(*B(p.Add(a, v(u(c))+68)))
	if ev != 1 {
		goto y
	}
	ew = *I(p.Add(a, v(u(c))+52))
	Fn9058(m, ew)
	a = m.M
y:
	ex = i(*B(p.Add(a, v(u(c))+88)))
	if ex != 1 {
		goto z
	}
	ba = 0
	*I(p.Add(a, v(u(c))+84)) = ba
	*B(p.Add(a, v(u(c))+88)) = b(ba)
	ey = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, ey)
	a = m.M
z:
	m.G0 = c + 272
	return O
b:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5848, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	eq = *I(p.Add(a, u(aD)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 4, 4)))
	m.T0[er].(func(*base.Module, i))(m, aD)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+v(k[15]))) = ep
	O = f
	goto d
h:
	f = 1
	goto b
A:
	f = 0
	goto b
a:
	ei = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if ej != 1 {
		goto B
	}
	ek = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, ek)
	a = m.M
B:
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if el != 1 {
		goto C
	}
	em = *I(p.Add(a, v(u(c))+52))
	Fn9058(m, em)
	a = m.M
C:
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	if en != 1 {
		goto D
	}
	a9 = 0
	*I(p.Add(a, v(u(c))+84)) = a9
	*B(p.Add(a, v(u(c))+88)) = b(a9)
	eo = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, eo)
	a = m.M
D:
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto c
o:
	bm = Fn52150(m, V, 1200)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		aj = bm
		goto p
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bs = Fn52150(m, W, 1200)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		am = bs
		goto r
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	by = Fn52150(m, X, 1200)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		ap = by
		goto t
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	F = Fn26165(m, l0, l1, S, ca, aU)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = 1
	if F == 0 {
		f = g
		goto b
	}
	aV = Fn26166(m, l0, F, c+128, c+116, c+72, c+52, c+32)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto E
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	ck = m.T0[cj].(func(*base.Module, i) i)(m, F)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	if aV != 0 {
		aZ = aV
		goto F
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 100, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	w = Fn26165(m, l0, l1, S, cm, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if w == 0 {
		f = g
		goto b
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 12, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, w)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	if cr != 0 {
		goto i
	}
	aW = *I(p.Add(a, v(u(c))+232))
	as = 1
G:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 52, 4)))
	eA = m.T0[cu].(func(*base.Module, i) j)(m, aW)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto e
	}
	cw = *I(p.Add(a, u(w)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 12, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, w)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto e
	}
	aX = 0
	if as&base.B2i32(cy == aX) != 0 {
		as = aX
		goto G
	}
	if as&1 == 0 {
		goto i
	}
	cA = *I(p.Add(a, v(u(l))+100))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 4)))
	cC = Fn26167(m, l0, cA, cB, c+128, base.I32_extend16_s(base.I32_wrap_i64(eA)), c+116, c+72, c+52, c+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
	aY = cC
H:
	cJ = *I(p.Add(a, u(w)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, w)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	aZ = aY
F:
	switch aZ {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	cY = Fn26170(m, l0, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		f = g
		goto b
	}
	c0 = Fn26171(m, t, P, c+116, 862720, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		f = g
		goto b
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	K = Fn26165(m, l0, l1, S, c2, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if K == 0 {
		f = g
		goto b
	}
	c5 = Fn26168(m, l0, K, c+128, c+104, 0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto j
	}
	c7 = Fn26171(m, t, P, c+104, 758812, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto j
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i) i)(m, K)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	if c7 != 0 {
		f = g
		goto b
	}
f:
	eg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if eg != 0 {
		f = g
		goto b
	}
	Fn24192(m, l0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto A
E:
	cd = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, F)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto a
i:
	aY = 0
	goto H
e:
	cE = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	cH = m.T0[cG].(func(*base.Module, i) i)(m, w)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
K:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4)))
	dk = m.T0[dj].(func(*base.Module, i) i)(m, G)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	if a1 != 0 {
		goto L
	}
	dm = Fn26170(m, l0, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		goto f
	}
	f = g
	goto b
J:
	cW = Fn26169(m, l0, c+72, c+52, c+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto f
	}
	f = g
	goto b
I:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	G = Fn26165(m, l0, l1, S, cO, a0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if G == 0 {
		f = g
		goto b
	}
	a1 = Fn26168(m, l0, G, c+128, c+104, c+14)
	a = m.M
	cQ = m.ExcPending
	if cQ == 0 {
		goto K
	}
	cR = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	cU = m.T0[cT].(func(*base.Module, i) i)(m, G)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto a
j:
	c9 = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
	dc = m.T0[db].(func(*base.Module, i) i)(m, K)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto c
	}
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto a
L:
	if a1 < 2 {
		goto M
	}
	do = Fn26170(m, l0, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 0 {
		f = g
		goto b
	}
	dq = Fn26171(m, t, P, c+104, 758812, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto f
	}
	f = g
	goto b
M:
	ds = *I(p.Add(a, v(u(c))+160))
	at = Fn9798(m, 296)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if at == 0 {
		goto N
	}
	au = Fn9798(m, 212)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if au == 0 {
		goto O
	}
	dv = Fn13131(m, au, ds)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
O:
	av = Fn9798(m, 128)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if av == 0 {
		goto P
	}
	a2 = i(*T(p.Add(a, v(u(c))+14)))
	q = Fn12990(m, av)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(q))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 120, 8))) = base.I64_extend_i32_s(a2)
	*I(p.Add(a, u(q))) = 9948728
	dy = 8
	*B(p.Add(a, v(u(q))+98)) = b(dy)
	*I(p.Add(a, v(u(q))+80)) = 11
	if a2 < 0 {
		goto k
	}
	dz = i(*B(p.Add(a, v(u(q))+107)))
	if dz&1 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(q))+80)) = 12
k:
	dA = 1
	*B(p.Add(a, v(u(q))+103)) = b(dA)
P:
	d = Fn10571(m, at, au, av)
	a = m.M
	dB = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(dB)
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(x)
	*B(p.Add(a, v(u(d))+104)) = b(x)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	a3 = 1
	*I(p.Add(a, v(u(d))+80)) = a3
	*I(p.Add(a, u(d))) = 9758276
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8))) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 1))) = b(x)
	*I(p.Add(a, v(u(d))+284)) = -1
	*J(p.Add(a, v(u(d))+276)) = C
	*B(p.Add(a, v(u(d))+272)) = b(x)
	*I(p.Add(a, v(u(d))+268)) = x
	aw = 15060140
	*I(p.Add(a, v(u(d))+264)) = aw
	*J(p.Add(a, v(u(d))+256)) = C
	*B(p.Add(a, v(u(d))+252)) = b(x)
	*I(p.Add(a, v(u(d))+248)) = x
	*I(p.Add(a, v(u(d))+244)) = aw
	*J(p.Add(a, v(u(d))+236)) = C
	*J(p.Add(a, v(u(d))+228)) = 12884901889
	*I(p.Add(a, v(u(d))+224)) = aw
	*I(p.Add(a, v(u(d))+220)) = x
	*B(p.Add(a, v(u(d))+216)) = b(a3)
	a4 = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+168)) = a4
	*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = C
	*H(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 2))) = h(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = C
	*I(p.Add(a, v(u(d))+172)) = a4 + 4
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 4))) = ax
	*I(p.Add(a, v(u(d))+136)) = ax
	*B(p.Add(a, v(u(d))+132)) = b(ax)
	*I(p.Add(a, u(d))) = 9737608
N:
	ay = Fn9798(m, 296)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if ay == 0 {
		goto Q
	}
	az = Fn9798(m, 212)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if az == 0 {
		goto R
	}
	dE = Fn13131(m, az, cN)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
R:
	aA = Fn9798(m, 128)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if aA == 0 {
		goto S
	}
	a5 = i(*T(p.Add(a, v(u(c))+14)))
	r = Fn12990(m, aA)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(r))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 120, 8))) = base.I64_extend_i32_s(a5)
	*I(p.Add(a, u(r))) = 9948728
	dH = 8
	*B(p.Add(a, v(u(r))+98)) = b(dH)
	*I(p.Add(a, v(u(r))+80)) = 11
	if a5 < 0 {
		goto l
	}
	dI = i(*B(p.Add(a, v(u(r))+107)))
	if dI&1 != 0 {
		goto l
	}
	*I(p.Add(a, v(u(r))+80)) = 12
l:
	dJ = 1
	*B(p.Add(a, v(u(r))+103)) = b(dJ)
S:
	e = Fn10571(m, ay, az, aA)
	a = m.M
	dK = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(dK)
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(y)
	*B(p.Add(a, v(u(e))+104)) = b(y)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	a6 = 1
	*I(p.Add(a, v(u(e))+80)) = a6
	*I(p.Add(a, u(e))) = 9758276
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 8))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 1))) = b(y)
	*I(p.Add(a, v(u(e))+284)) = -1
	*J(p.Add(a, v(u(e))+276)) = D
	*B(p.Add(a, v(u(e))+272)) = b(y)
	*I(p.Add(a, v(u(e))+268)) = y
	aB = 15060140
	*I(p.Add(a, v(u(e))+264)) = aB
	*J(p.Add(a, v(u(e))+256)) = D
	*B(p.Add(a, v(u(e))+252)) = b(y)
	*I(p.Add(a, v(u(e))+248)) = y
	*I(p.Add(a, v(u(e))+244)) = aB
	*J(p.Add(a, v(u(e))+236)) = D
	*J(p.Add(a, v(u(e))+228)) = 12884901889
	*I(p.Add(a, v(u(e))+224)) = aB
	*I(p.Add(a, v(u(e))+220)) = y
	*B(p.Add(a, v(u(e))+216)) = b(a6)
	a7 = *I(p.Add(a, v(u(e))+116))
	*I(p.Add(a, v(u(e))+168)) = a7
	*J(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 8))) = D
	*H(p.Add(a, base.MemoryEA(m, v(u(e+192)), 0, 2))) = h(y)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 8))) = D
	*I(p.Add(a, v(u(e))+172)) = a7 + 4
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 292, 4))) = aC
	*I(p.Add(a, v(u(e))+136)) = aC
	*B(p.Add(a, v(u(e))+132)) = b(aC)
	*I(p.Add(a, u(e))) = 9737608
Q:
	dL = *I(p.Add(a, v(u(l))+100))
	L = Fn26172(m, l0, at, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if L == 0 {
		f = g
		goto b
	}
	Fn26173(m, l0, L, aU, c+116)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto T
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 4)))
	dV = m.T0[dU].(func(*base.Module, i) i)(m, L)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	dX = *I(p.Add(a, v(u(o))+100))
	N = Fn26172(m, l0, ay, dX)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if N == 0 {
		f = g
		goto b
	}
	Fn26173(m, l0, N, a0, c+92)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto U
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 4)))
	d7 = m.T0[d6].(func(*base.Module, i) i)(m, N)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	d9 = *I(p.Add(a, v(u(c))+104))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 4, 4)))
	ea = Fn26170(m, l0, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		f = g
		goto b
	}
	ec = Fn26171(m, t, P, c+116, 862720, a8)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		f = g
		goto b
	}
	ee = Fn26171(m, t, P, c+92, 758812, a8)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee != 0 {
		f = g
		goto b
	}
	goto f
T:
	dO = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 4)))
	dR = m.T0[dQ].(func(*base.Module, i) i)(m, L)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto c
	}
	{
		m.ExcTag = u(dO)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
U:
	d0 = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 4)))
	d3 = m.T0[d2].(func(*base.Module, i) i)(m, N)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto c
	}
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto a
	goto c
}
func Fn28251(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, bO, c, bP, bQ, bR, F, bS, bT, bU, bV, bW, bX, bY, bZ, G i
	var b0, C, b1, b2, az, K, aA, f, D, w, aB, b3, aC, e, aD, b4 i
	var b5, b6, d, b7, b8, b9, ca, cb, Y, cc, cd, ce, cf, cg, x, ch i
	var ci, cj, aE, aF, ck, cl, cm, y, cn, Z, aa, co, cp, cq, cr, h i
	var cs, ct, aG, cu, cv, ab, cw, cx, aH, cy, cz, cA, cB, cC, cD, aI i
	var cE, cF, L, r, cG, ac, cH, aJ, aK, aL, aM, aN, aO, cI, cJ, cK i
	var cL, aP, N, ad, aQ, aR, ae, aS, af, cM, g, cN, cO, ag, cP, cQ i
	var O, cR, aT, cS, aU, cT, cU, cV, aV, ah, cW, cX, cY, cZ, c0, aW i
	var aX, c1, c2, c3, s, c4, P, c5, aY, aZ, c6, ai, c7, c8, aj, a0 i
	var c9, a1, a2, E, a3, da, db, dc, dd, de, a4, a5, df, a6, dg, a7 i
	var ak, a8, a9, dh, di, dj, dk, ba, bb, bc, dl, dm, dn, bd, do, be i
	var bf, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, al, dz, dA, dB, dC i
	var dD, dE, dF, dG, dH, dI, bg, bh, bi, dJ, dK, dL, dM, dN, dO, dP i
	var dQ, dR, dS, dT, dU, am, z, bj, bk, an, dV, dW, dX, dY, dZ, d0 i
	var ao, d1, d2, Q, d3, ap, d4, bl, A, d5, aq, d6, d7, d8, d9, ea i
	var eb, ar, ec, ed, ee, ef, eg, eh, ei, as, ej, ek, el, em, en, bm i
	var at, bn, eo, ep, au, bo, bp, eq, er, es, et, eu, ev, ew, ex, ey i
	var ez, bq, eA, eB, eC, eD, eE, br, bs, bt, eF, eG, eH, eI, eJ, eK i
	var eL, eM, eN, eO, eP, av, eQ, eR, eS, eT, eU, eV, eW, eX, aw, eY i
	var eZ, e0, e1, e2, e3, bu, e4, e5, e6, ax, e7, e8, e9, fa, fb, fc i
	var bv, o, fd, q, fe, ff, bw, R, fg, fh, fi, fj, fk, bx, by, bz i
	var bA, bB, S, bC, fl, bD, bE, bF, bG, bH, T, V, W, l, fm, fn i
	var fo, fp, fq, fr, fs, ft, n, fu, fv, bI, fw, t, X, fx, bJ, fy i
	var fz, bK, fA, bL, bM, fB, fC, fD, fE, bN, fF, fG, fH, fI, fJ, fK j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bQ, ck, cn, cE, cG, cR, cT, c5, c7, dl, dp, dr, du, dE, dG, dR
	_, _, _, _, _, _, _ = d3, eD, eU, e1, fa, ff, fn
	ay = 0
	bO = m.G0
	c = bO - 688
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(ay)
	*I(p.Add(a, v(u(c))+44)) = ay
	*I(p.Add(a, v(u(c))+40)) = 15060140
	*J(p.Add(a, v(u(c))+32)) = 0
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bQ = Fn28206(m, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		n = c
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9144, 4)))
	*I(p.Add(a, v(u(c))+28)) = F
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 188, 4)))
	fz = m.T0[bT].(func(*base.Module, i) j)(m, F)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		l = c
		goto k
	}
	if fz != 0 {
		goto B
	}
	bV = i(*B(p.Add(a, v(u(l0))+v(k[16]))))
	if bV&1 != 0 {
		goto u
	}
B:
	bW = Fn17311(m, c+28, 0, c+32, 414312, l0+544)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		l = c
		goto k
	}
	if bW == 0 {
		goto u
	}
	t = c
	X = 1
l:
	fx = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 1))))
	if fx != 1 {
		goto C
	}
	bJ = 0
	*I(p.Add(a, v(u(t))+44)) = bJ
	*B(p.Add(a, v(u(t))+48)) = b(bJ)
	fy = *I(p.Add(a, v(u(t))+32))
	Fn9058(m, fy)
	a = m.M
C:
	m.G0 = t + 688
	return X
e:
	fu = i(m.ExcTag)
	fK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	fv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 1))))
	if fv != 1 {
		goto D
	}
	bI = 0
	*I(p.Add(a, v(u(n))+44)) = bI
	*B(p.Add(a, v(u(n))+48)) = b(bI)
	fw = *I(p.Add(a, v(u(n))+32))
	Fn9058(m, fw)
	a = m.M
D:
	{
		m.ExcTag = u(fu)
		m.ExcVals[0] = v(fK)
		m.ExcPending = 1
	}
g:
	return 0
E:
	t = l
	X = 1
	goto l
k:
	fm = i(m.ExcTag)
	fI = j(m.ExcVals[0])
	m.ExcPending = 0
	if fm == 0 {
		goto F
	}
	m.ExcPending = 1
	n = l
	goto e
u:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))))
	if bY != 0 {
		t = c
		X = 0
		goto l
	}
	bZ = 1
	*B(p.Add(a, v(u(l0))+v(k[16]))) = b(bZ)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	G = c + 64
	bK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = bK
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = bK
	b0 = m.G1
	C = b0 + 384
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 6244, 4)))
	az = c + 176
	K = c + 168 | 4
	aA = 0
	f = aA
	D = aA
	w = 1
m:
	aB = *I(p.Add(a, v(u(l0))+v(k[17])))
	if u(aB) <= u(f) {
		goto G
	}
	b3 = *I(p.Add(a, v(u(l0))+v(k[18])))
	aC = f << 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b3+aC)), 0, 4)))
	*I(p.Add(a, v(u(c))+52)) = e
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if aD == 3 {
		goto H
	}
	b4 = *I(p.Add(a, v(u(l0))+4))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 48, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b5+b6<<2)), 0, 4)))
	switch aD {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
c:
	fc = *I(p.Add(a, v(u(e))+136))
	if fc != 3 {
		T = f
		V = 0
		W = w
		goto n
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	o = *I(p.Add(a, v(u(c))+60))
	fd = base.B2i32(o < 0)
	if o < 0 {
		goto L
	}
	q = o
M:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	ff = base.B2i32(-1 < o)
	if -1 < o {
		goto N
	}
	bw = fe
O:
	if q != bw {
		goto v
	}
	if q < 1 {
		goto v
	}
	R = Fn52206(m, q<<3, 16)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	if R == 0 {
		goto P
	}
	bz = 0
	bA = *I(p.Add(a, v(u(c))+64))
	if o < bz {
		goto Q
	}
	bB = G
R:
	S = bz
	bC = q
S:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(bB+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 4))) = fl
	bD = bC + -1
	if bD != 0 {
		S = S + 4
		bC = bD
		goto S
	}
	if -1 < o {
		goto T
	}
	Fn9058(m, bA)
	a = m.M
T:
	*I(p.Add(a, v(u(c))+72)) = q << 1
	*I(p.Add(a, v(u(c))+60)) = -1
	*I(p.Add(a, v(u(c))+64)) = R
	bE = q
	bF = R + q<<2
U:
	*I(p.Add(a, v(u(c))+68)) = bE + 1
	bG = bF
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4))) = f
P:
	bH = 0
	T = f
	V = bH
	W = bH
n:
	f = T + 1
	D = V
	w = W
	goto m
v:
	fk = *I(p.Add(a, v(u(c))+64))
	if o < 0 {
		goto W
	}
	bx = G
X:
	by = bx + q<<2
	if fd == 0 {
		goto Y
	}
	bE = bv
	bF = by
	goto U
b:
	fh = i(m.ExcTag)
	fH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if -1 < fi {
		goto Z
	}
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	Fn9058(m, fj)
	a = m.M
Z:
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(fH)
		m.ExcPending = 1
	}
	l = c
	goto k
f:
	fa = Fn17270(m, c+168)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	goto c
o:
	e5 = i(*B(p.Add(a, v(u(c))+160)))
	if e5 != 1 {
		goto f
	}
	e6 = i(*B(p.Add(a, v(u(c))+140)))
	if e6&1 != 0 {
		goto f
	}
	ax = *I(p.Add(a, v(u(c))+136))
	if ax == 0 {
		goto f
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 4, 4)))
	m.T0[e8].(func(*base.Module, i))(m, ax)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto g
	}
	goto f
w:
	if -1 < bu {
		goto aa
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	Fn9058(m, e4)
	a = m.M
aa:
	t = c
	X = base.B2i32(u(f) < u(aB))
	goto l
h:
	e3 = *I(p.Add(a, v(u(c))+60))
	bu = e3
	goto w
d:
	e1 = Fn17270(m, c+168)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	goto h
ab:
	eW = i(*B(p.Add(a, v(u(c))+160)))
	if eW != 1 {
		goto d
	}
	eX = i(*B(p.Add(a, v(u(c))+140)))
	if eX&1 != 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(c))+136))
	if aw == 0 {
		goto d
	}
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 4, 4)))
	m.T0[eZ].(func(*base.Module, i))(m, aw)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto g
	}
	goto d
i:
	eT = i(m.ExcTag)
	fG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eU = Fn17270(m, c+168)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto b
	}
	{
		m.ExcTag = u(eT)
		m.ExcVals[0] = v(fG)
		m.ExcPending = 1
	}
	goto b
a:
	eN = i(m.ExcTag)
	fF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))))
	if eO != 1 {
		goto p
	}
	eP = i(*B(p.Add(a, v(u(c))+140)))
	if eP&1 != 0 {
		goto p
	}
	av = *I(p.Add(a, v(u(c))+136))
	if av == 0 {
		goto p
	}
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 4, 4)))
	m.T0[eR].(func(*base.Module, i))(m, av)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto g
	}
p:
	{
		m.ExcTag = u(eN)
		m.ExcVals[0] = v(fF)
		m.ExcPending = 1
	}
	goto i
q:
	eC = i(*H(p.Add(a, v(u(e))+140)))
	switch eC {
	case 0:
		goto ab
	default:
	case 2:
		goto ac
	}
	br = 0
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if bs == br {
		goto ad
	}
	bt = bs + br
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	eH = eF | eG
	*B(p.Add(a, u(bt))) = b(eH)
ae:
	goto o
j:
	*I(p.Add(a, v(u(c))+128)) = 10831088
	bm = 0
	*I(p.Add(a, v(u(c))+132)) = bm
	at = i(*H(p.Add(a, v(u(e))+140)))
	if at == bm {
		goto af
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6944, 4)))
	if bn == 0 {
		goto ag
	}
	*I(p.Add(a, v(u(c))+132)) = bn
ag:
	*I(p.Add(a, v(u(x))+v(k[19]))) = c + 128
af:
	eo = Fn28892(m, c+136)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto ah
	}
	au = 0
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if bo == au {
		goto ai
	}
	bp = bo + au
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	es = eq | er
	*B(p.Add(a, u(bp))) = b(es)
aj:
	bq = au
ak:
	if at == 0 {
		goto al
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6944, 4)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 4, 4)))
	*I(p.Add(a, v(u(x))+v(k[19]))) = eB
al:
	if bq == 0 {
		goto o
	}
	goto q
am:
	if h == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10836944
	bN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = bN
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8))) = bN
	ao = 0
	d1 = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = d1
	d2 = *I(p.Add(a, v(u(c))+176))
	Q = *I(p.Add(a, v(u(c))+172))
	d3 = base.B2i32(Q < ao)
	if Q < ao {
		goto an
	}
	ap = az
ao:
	d4 = *I(p.Add(a, v(u(c))+180))
	if Q < ao {
		goto ap
	}
	bl = Q
aq:
	A = ap
ar:
	if A == ap+bl<<5 {
		goto as
	}
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 1))))
	if d5 != 1 {
		goto at
	}
	aq = *I(p.Add(a, u(A)))
	if aq != 0 {
		goto au
	}
	ar = 0
x:
	ec = *I(p.Add(a, v(u(h))+12))
	ed = *I(p.Add(a, v(u(h))+8))
	ee = Fn28843(m, h, (ec-ed)>>2, ar)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		A = A + 32
		goto ar
	}
	*I(p.Add(a, v(u(c))+128)) = h + 8
	Fn12948(m, c+128)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
	goto d
av:
	dY = i(*H(p.Add(a, v(u(e))+140)))
	if dY != 0 {
		goto q
	}
	dZ = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+16)) = dZ
	Fn52178(m, 3666, 0, c+16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto q
aw:
	am = *I(p.Add(a, v(u(c))+176))
	if y < 0 {
		goto ax
	}
	z = az
ay:
	if z == c+136 {
		goto j
	}
	if y < 0 {
		goto az
	}
	bj = c + 200
aA:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	*B(p.Add(a, v(u(c))+160)) = b(bk)
	if bk != 1 {
		goto aB
	}
	if y < 0 {
		goto aC
	}
	an = c + 180
aD:
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	*B(p.Add(a, v(u(c))+140)) = b(dV)
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	dX = 1
	*B(p.Add(a, u(an))) = b(dX)
	*I(p.Add(a, v(u(c))+136)) = dW
	goto j
aE:
	dI = i(*H(p.Add(a, v(u(e))+142)))
	switch dI {
	case 0:
		goto aF
	default:
	case 2:
		goto aG
	}
	bg = 0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if bh == bg {
		goto aH
	}
	bi = bh + bg
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	dL = dJ | dK
	*B(p.Add(a, u(bi))) = b(dL)
aI:
	goto f
K:
	bM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bM
	*J(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8))) = bM
	di = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = di
	dj = *I(p.Add(a, v(u(e))+316))
	dk = *I(p.Add(a, v(u(e))+244))
	ba = *I(p.Add(a, v(u(e))+236))
	if ba < 0 {
		goto aJ
	}
	bb = ba
aK:
	bc = 1
	dl = Fn28908(m, dj+528, e+232, bb, c+168, bc, bc)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto r
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 32, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	be = *I(p.Add(a, v(u(c))+172))
	if be < 0 {
		goto aL
	}
	bf = be
aM:
	if bf == 0 {
		goto aN
	}
	dp = m.T0[bd].(func(*base.Module, i, j, i) i)(m, d, 1, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto r
	}
aO:
	dw = *I(p.Add(a, u(C)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 8964, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 72, 4)))
	if dy == 3 {
		goto aP
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if al == 0 {
		goto aQ
	}
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	dB = dz & (dA ^ -1)
	*B(p.Add(a, u(al))) = b(dB)
y:
	dE = Fn17270(m, c+168)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto c
H:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 564, 1))))
	if cN == 0 {
		goto aR
	}
	cO = *I(p.Add(a, v(u(g))+520))
	ag = cO + 32
	*I(p.Add(a, v(u(g))+520)) = ag
	cP = *I(p.Add(a, v(u(g))+560))
	*I(p.Add(a, v(u(g))+560)) = cP + 1
	cQ = *I(p.Add(a, v(u(g))+8))
	O = *I(p.Add(a, v(u(g))+4))
	cR = base.B2i32(O < 0)
	if O < 0 {
		goto aS
	}
	aT = g + 8
aT:
	cS = *I(p.Add(a, v(u(g))+12))
	if O < 0 {
		goto aU
	}
	aU = O
aV:
	if ag == aT+aU<<5 {
		goto aW
	}
	cT = Fn28887(m, g+528, ag)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto c
G:
	if w&1 != 0 {
		goto s
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 56, 4)))
	ab = Fn14820(m, cu, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto aX
	}
	if ab == 0 {
		goto s
	}
	cx = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 116, 4)))
	cA = m.T0[cz].(func(*base.Module, i, i) i)(m, aH, ab)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if cA != 0 {
		goto s
	}
	cC = *I(p.Add(a, u(C)))
	cD = *I(p.Add(a, v(u(l0))+4))
	aI = 1
	cE = Fn27328(m, cC, cD, ab, aI, aI, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
s:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	r = *I(p.Add(a, v(u(c))+60))
	cG = base.B2i32(r < 0)
	if r < 0 {
		goto aY
	}
	ac = r
aZ:
	if ac != 0 {
		goto a0
	}
	N = r
	ad = f
	aQ = D
	aR = L
a1:
	ae = 0
	if N < ae {
		goto a2
	}
	aS = N
a3:
	af = 1
	if aQ != af {
		f = ad
		D = ae
		w = af
		goto m
	}
	if aS != 0 {
		f = ad
		D = ae
		w = af
		goto m
	}
	cM = *I(p.Add(a, u(C)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cM)), 6244, 4))) = b2
	bu = N
	goto w
J:
	x = *I(p.Add(a, u(C)))
	bL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8))) = bL
	ch = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = ch
	ci = *I(p.Add(a, v(u(e))+316))
	cj = *I(p.Add(a, v(u(e))+244))
	aE = *I(p.Add(a, v(u(e))+236))
	if aE < 0 {
		goto a4
	}
	aF = aE
a5:
	ck = Fn28908(m, ci+528, e+232, aF, c+168, 1, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto i
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	y = *I(p.Add(a, v(u(c))+172))
	cn = base.B2i32(y < 0)
	if y < 0 {
		goto a6
	}
	Z = y
a7:
	if Z == 0 {
		goto aE
	}
	aa = 1
	*B(p.Add(a, v(u(c))+160)) = b(aa)
	*B(p.Add(a, v(u(c))+140)) = b(aa)
	*I(p.Add(a, v(u(c))+136)) = 0
	if Z == aa {
		goto aw
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 168, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 245 {
		goto av
	}
	h = Fn52206(m, 24, 16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a8
	}
	goto am
I:
	b7 = *I(p.Add(a, v(u(e))+316))
	fA = j(*U(p.Add(a, base.MemoryEA(m, v(u(b7)), 560, 4))))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	ca = m.T0[b9].(func(*base.Module, i, j, i) i)(m, d, fA, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca != 0 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if Y != 0 {
		cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
		cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
		ce = cc & (cd ^ -1)
		*B(p.Add(a, u(Y))) = b(ce)
		goto c
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if cf != 1 {
		goto c
	}
	cg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(cg)
	goto c
a4:
	aF = cj
	goto a5
a6:
	Z = cm
	goto a7
a8:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	goto b
a0:
	cH = *I(p.Add(a, v(u(c))+64))
	if r < 0 {
		goto a9
	}
	aJ = G
ba:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+ac<<2+-4)), 0, 4)))
	if r < 0 {
		goto bb
	}
	aL = r + -1
	*I(p.Add(a, v(u(c))+60)) = aL
	aN = aL
	aO = L
bc:
	cI = *I(p.Add(a, v(u(l0))+v(k[18])))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+aK<<2)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 320, 4)))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(cK)), 564, 1))))
	if cL != 0 {
		goto bd
	}
	aP = D
be:
	N = aN
	ad = aK
	aQ = aP
	aR = aO
	goto a1
aY:
	ac = L
	goto aZ
a9:
	aJ = cH
	goto ba
bb:
	aM = L + -1
	*I(p.Add(a, v(u(c))+68)) = aM
	aN = r
	aO = aM
	goto bc
bd:
	aP = 0
	goto be
a2:
	aS = aR
	goto a3
z:
	a0 = c + 52
	c9 = *I(p.Add(a, v(u(e))+224))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if a2 == 0 {
		goto bf
	}
	E = a2
	a3 = a1
bg:
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = E
	da = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 136, 4)))
	if da != 3 {
		goto bh
	}
	Fn28250(m, l0, E, a0)
	a = m.M
bi:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	if a5 != 0 {
		E = a5
		a3 = a4
		goto bg
	}
bf:
	df = *I(p.Add(a, v(u(l0))+v(k[18])))
	a6 = df + aC
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a7 = *I(p.Add(a, v(u(c))+52))
	if dg == a7 {
		T = f
		V = aj
		W = w
		goto n
	}
	ak = a6 + 4
	a8 = f
bj:
	a9 = a8 + 1
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if dh != a7 {
		ak = ak + 4
		a8 = a9
		goto bj
	}
	T = a9
	V = aj
	W = w
	goto n
bk:
	aZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 564, 1))) = b(aZ)
	*I(p.Add(a, v(u(s))+560)) = aZ
	c6 = *I(p.Add(a, v(u(s))+8))
	if P < 0 {
		goto bl
	}
	ai = s + 8
bm:
	*I(p.Add(a, v(u(s))+520)) = ai
	c7 = Fn28887(m, s+528, ai)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto c
A:
	aj = 1
	goto z
aR:
	aV = e
bn:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 328, 4)))
	if ah == 0 {
		goto bo
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 320, 4)))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 564, 1))))
	if cX == 0 {
		aV = ah
		goto bn
	}
	aj = 2
	goto z
aW:
	cV = 0
	*B(p.Add(a, v(u(g))+564)) = b(cV)
	goto A
aS:
	aT = cQ
	goto aT
aU:
	aU = cS
	goto aV
bo:
	Fn17271(m, g)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	cZ = *I(p.Add(a, v(u(e))+316))
	c0 = *I(p.Add(a, v(u(e))+244))
	aW = *I(p.Add(a, v(u(e))+236))
	if aW < 0 {
		goto bp
	}
	aX = aW
bq:
	c1 = *I(p.Add(a, v(u(e))+320))
	c2 = Fn28908(m, cZ+528, e+232, aX, c1, 1, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	if c2 != 0 {
		goto h
	}
	s = *I(p.Add(a, v(u(e))+320))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	P = *I(p.Add(a, v(u(s))+4))
	c5 = base.B2i32(P < 0)
	if P < 0 {
		goto br
	}
	aY = P
bs:
	if aY != 0 {
		goto bk
	}
	goto A
bp:
	aX = c0
	goto bq
br:
	aY = c4
	goto bs
bl:
	ai = c6
	goto bm
bh:
	db = *I(p.Add(a, v(u(l0))+4))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 48, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 332, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dc+dd<<2)), 0, 4)))
	Fn10633(m, de, 0)
	a = m.M
	goto bi
r:
	dt = i(m.ExcTag)
	fB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	du = Fn17270(m, c+168)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	{
		m.ExcTag = u(dt)
		m.ExcVals[0] = v(fB)
		m.ExcPending = 1
	}
	goto b
aJ:
	bb = dk
	goto aK
aN:
	dr = m.T0[bd].(func(*base.Module, i, j, i) i)(m, d, 0, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto r
	}
	goto aO
aL:
	bf = do
	goto aM
aP:
	dG = Fn17270(m, c+168)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto h
aQ:
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if dC != 1 {
		goto y
	}
	dD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(dD)
	goto y
aF:
	dT = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, u(c))) = dT
	Fn52178(m, 3665, 0, c)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto i
	}
	goto d
aG:
	dR = Fn17406(m, x, d, e+152, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto i
	}
	goto f
aH:
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if dM != 1 {
		goto bt
	}
	dN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(dN)
	dO = m.G1
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO+384)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = dQ
bt:
	goto aI
ax:
	z = am
	goto ay
az:
	bj = am + 24
	goto aA
aB:
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(z+14)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+150)), 0, 8))) = fC
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = fD
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(c))+136)) = fE
	goto j
aC:
	an = am + 4
	goto aD
an:
	ap = d2
	goto ao
ap:
	bl = d4
	goto aq
as:
	eh = i(*B(p.Add(a, v(u(c))+160)))
	if eh != 1 {
		goto t
	}
	ei = i(*B(p.Add(a, v(u(c))+140)))
	if ei&1 != 0 {
		goto t
	}
	as = *I(p.Add(a, v(u(c))+136))
	if as == 0 {
		goto t
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 4, 4)))
	m.T0[ek].(func(*base.Module, i))(m, as)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto g
	}
t:
	em = 0
	*B(p.Add(a, v(u(c))+140)) = b(em)
	en = 1
	*B(p.Add(a, v(u(c))+160)) = b(en)
	*I(p.Add(a, v(u(c))+136)) = h
	goto j
at:
	ea = Fn28850(m, A)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ar = ea
	goto x
au:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 24, 4)))
	d8 = m.T0[d7].(func(*base.Module, i) i)(m, aq)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ar = d8
	goto x
ah:
	ey = Fn17406(m, x, d, c+136, base.B2i32(at != 0))
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bq = ey
	goto ak
ai:
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if et != 1 {
		goto bu
	}
	eu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(eu)
	ev = m.G1
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev+384)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = ex
bu:
	goto aj
ac:
	eD = Fn17406(m, x, d, e+192, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto o
ad:
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if eI != 1 {
		goto bv
	}
	eJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(eJ)
	eK = m.G1
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eK+384)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = eM
bv:
	goto ae
L:
	q = bv
	goto M
N:
	bw = 16
	goto O
W:
	bx = fk
	goto X
Y:
	*I(p.Add(a, v(u(c))+60)) = o + 1
	bG = by
	goto V
Q:
	bB = bA
	goto R
F:
	m.G0 = l
	fn = Fn9042(m, i(fI))
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		n = l
		goto e
	}
	Fn25232(m, 414312)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto bw
	}
	Fn9043(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		n = l
		goto e
	}
	goto E
bw:
	fq = i(m.ExcTag)
	fJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	Fn9043(m)
	a = m.M
	fr = m.ExcPending
	if fr == 0 {
		{
			m.ExcTag = u(fq)
			m.ExcVals[0] = v(fJ)
			m.ExcPending = 1
		}
		n = l
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		n = l
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn36230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var dC, c, aB, bm, dD, bn, bo, dE, aC, G, X, bp, bq, br, bs, bt i
	var aD, aE, dF, bu, dG, bv, dH, dI, dJ, dK, dL, bw, dM, bx, by, bz i
	var dN, bA, dO, dP, bB, dQ, dR, dS, dT, bC, aF, aG, bD, bE, bF, aH i
	var aI, e, bG, bH, bI, dU, dV, aJ, dW, dX, bJ, bK, dY, bL, aK, bM i
	var dZ, d0, bN, bO, aL, bP, d1, aM, aN, d2, d3, K, d4, bQ, bR, bS i
	var bT, L, d5, N, bU, d6, d7, bV, d8, bW, aO, d9, n, bX, bY, ea i
	var eb, ec, Y, Z, aa, aP, ed, ee, bZ, ef, eg, aQ, aR, eh, l, ei i
	var ej, ek, el, aS, w, aT, aU, O, em, b0, en, b1, b2, eo, ep, b3 i
	var b4, b5, b6, ab, b7, P, eq, b8, er, es, et, b9, eu, ev, ew, x i
	var aV, ca, ex, cb, ey, ez, eA, cc, eB, eC, cd, eD, eE, eF, ce, ac i
	var cf, eG, eH, aW, cg, eI, y, eJ, Q, z, A, aX, q, R, ch, eK i
	var eL, eM, eN, aY, ci, eO, eP, eQ, eR, aZ, cj, ck, eS, f, cl, cm i
	var ad, eT, eU, cn, a0, co, cp, eV, g, cq, cr, ae, eW, eX, cs, af i
	var ct, eY, ag, cu, eZ, e0, cv, e1, e2, e3, e4, e5, cw, cx, e6, cy i
	var e7, cz, e8, a1, a2, e9, cA, cB, fa, cC, fb, ah, fc, fd, fe, ff i
	var a3, cD, ai, S, cE, fg, fh, a4, cF, fi, fj, cG, aj, fk, fl, cH i
	var fm, a5, fn, a6, cI, cJ, cK, C, fo, cL, fp, ak, cM, cN, cO, cP i
	var fq, fr, T, al, U, am, an, fs, ft, fu, cQ, cR, cS, ao, ap, a7 i
	var cT, a8, a9, ba, o, fv, aq, cU, fw, cV, fx, fy, cW, cX, cY, fz i
	var cZ, c0, c1, fA, ar, fB, fC, fD, c2, c3, c4, c5, bb, as, c6, c7 i
	var c8, bc, fE, fF, s, fG, fH, fI, fJ, fK, bd, E, be, bf, V, fL i
	var c9, fM, da, db, fN, fO, dc, dd, de, df, at, fP, fQ, fR, fS, fT i
	var dg, au, fU, fV, fW, dh, av, fX, fY, fZ, di, aw, f0, f1, dj, r i
	var dk, dl, f2, f3, f4, dm, f5, ax, dn, f6, ay, f7, f8, f9, ga, gb i
	var az, do, gc, dp, dq, gd, bg, dr, ge, bh, bi, gf, gg, bj, gh, W i
	var ds, gi, gj, gk, dt, gl, aA, du, gm, bk, bl, gn, dv, dw, dx, gp i
	var gq, t i
	var gr, gs, dy, dz, F, gt, gu, dA, gv, gw, dB, gx, gy, gz, gA, gB j
	var gC j
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ d
	_, _, _, _, _, _, _, _, _ = eM, eY, eZ, fQ, fR, fU, fV, fX, fY
	dC = m.G0
	c = dC - 208
	m.G0 = c
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bo = dD + bn
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(bm+i(u(bo)>>2)&1073741820)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	G = dE + bo&15*248 + aC*104
	X = G + 40
	bp = -1
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	if bp < bq {
		aD = bq
		aE = bp
		goto p
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 56, 4)))
	if br < 0 {
		goto E
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 60, 4)))
	if -1 < bs {
		aD = bs
		aE = br
		goto p
	}
E:
	if l6 != 0 {
		goto F
	}
	bt = 2
G:
	t = bt
b:
	m.G0 = c + 208
	return t
p:
	*I(p.Add(a, u(l3))) = aD
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(G+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = gr
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(G+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = dF
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = gs
	if aE < 0 {
		bx = aB
		by = bm
		bz = aD
		goto H
	}
	bu = G + 44
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if dG != 0 {
		goto I
	}
	bv = 28
J:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bv)), 0, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31627(m, dH, bu, aE, dI, dJ, l5)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto f
	}
	dL = *I(p.Add(a, u(l3)))
	bw = *I(p.Add(a, v(u(l0))+36))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	bx = bw
	by = dM
	bz = dL
H:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 16, 4)))
	bA = dN + bz
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(by+i(u(bA)>>2)&1073741820)), 0, 4)))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO+bA&15*248)), 36, 1))))
	if dP != 1 {
		goto K
	}
	if l6 != 0 {
		goto L
	}
	bB = 4
M:
	t = bB
	goto b
F:
	bt = 1
	goto G
I:
	bv = 32
	goto J
f:
	return 0
K:
	if l6 == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 96, 4))) = 1
N:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 44, 4)))
	dS = m.T0[dR].(func(*base.Module, i) i)(m, l5)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto f
	}
	bC = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 16, 4)))
	bD = *I(p.Add(a, u(l3)))
	bE = aG + bD
	bF = 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(bE)>>(uint(bF)%32))&1073741820)), 0, 4)))
	aI = bE & 15
	e = aH + aI*248
	bG = 0
	if u(dS) < u(bF) {
		aJ = bG
		goto q
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if bH < 1 {
		aJ = bG
		goto q
	}
	bI = aG + l1
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(bI)>>2)&1073741820)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU+bI&15*248)), 32, 4)))
	aJ = base.B2i32(dV == bH)
q:
	if bD == l1 {
		goto r
	}
	if aJ != 0 {
		goto r
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	bO = dW
O:
	if bO < 1 {
		goto P
	}
	aL = *I(p.Add(a, v(u(l0))+12))
	bP = aH + aI*248 + 32
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aM = aL + 4
	aN = Fn31453(m, aL, bP, d1, aM)
	a = m.M
	if aN == aM {
		goto Q
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	if d3 <= d2 {
		K = aN
		goto R
	}
Q:
	K = aM
R:
	dy = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = dy
	*J(p.Add(a, v(u(c))+80)) = dy
	*I(p.Add(a, v(u(c))+64)) = 0
	dz = 0
	*J(p.Add(a, v(u(c))+56)) = dz
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = dz
	*I(p.Add(a, v(u(c))+72)) = 10841320
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	bQ = c + 144
	bR = c + 168
	bS = c + 120
	bT = *I(p.Add(a, u(l3)))
	L = d4
S:
	if L != K+24 {
		goto T
	}
	d5 = *I(p.Add(a, v(u(c))+96))
	if d5 == 0 {
		goto U
	}
	N = c + 56
	bU = *I(p.Add(a, v(u(l0))+8))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 16, 4)))
	bV = d7 + bT
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d6+i(u(bV)>>2)&1073741820)), 0, 4)))
	bW = d8 + bV&15*248
	aO = 0
	d9 = m.G0
	n = d9 - 32
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = bW
	bX = c + 104
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = bX
	bY = c + 72
	*I(p.Add(a, v(u(n))+4)) = bY
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = bX
	*I(p.Add(a, v(u(n))+20)) = bW
	*I(p.Add(a, v(u(n))+16)) = bY
	Fn36241(m, ea, eb, n+16)
	a = m.M
	ec = *I(p.Add(a, u(N)))
	Y = aO
	Z = aO
	aa = ec
	aP = aO
V:
	ed = *I(p.Add(a, v(u(N))+4))
	ee = base.I32_div_s(ed-aa, i(80))
	if u(ee) <= u(Y) {
		goto W
	}
	if Y == 0 {
		aQ = aa
		aR = aP
		goto X
	}
	bZ = aa + Z
	ef = Fn36242(m, n+4, bZ+-80, bZ)
	a = m.M
	eg = *I(p.Add(a, u(N)))
	aQ = eg
	aR = aP + ef
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+Z+24)), 0, 4))) = aR
	Y = Y + 1
	Z = Z + 80
	aa = aQ
	aP = aR
	goto V
L:
	bB = 3
	goto M
a:
	dk = 5
	dl = *I(p.Add(a, v(u(l0))+36))
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 16, 4)))
	f4 = *I(p.Add(a, u(l3)))
	dm = f3 + f4
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(f2+i(u(dm)>>2)&1073741820)), 0, 4)))
	ax = f5 + dm&15*248
	dn = ax + r*104
	f6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 141, 1))))
	if f6 != 0 {
		t = dk
		goto b
	}
	ay = dn + 40
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 96, 4)))
	if f7 == 2 {
		t = dk
		goto b
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l5, ax, f8, f9)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto f
	}
	gb = *I(p.Add(a, u(ay)))
	if gb != 4 {
		goto Y
	}
	az = 0
Z:
	if az == 208 {
		goto s
	}
	do = ax + 136 + az
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	if gc != 0 {
		goto aa
	}
	*I(p.Add(a, u(do))) = 2
aa:
	az = az + 104
	goto Z
r:
	dX = *I(p.Add(a, u(l4)))
	bJ = 104
	bK = e + dX*bJ
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bK+100)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bJ)), 0, 4)))
	if bL == -1 {
		goto ab
	}
	aK = bL
ac:
	if aK < 0 {
		goto ad
	}
	bM = aK + aG
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(bM)>>2)&1073741820)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ+bM&15*248)), 32, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if d0 != bN {
		bO = bN
		goto O
	}
ad:
	*I(p.Add(a, u(l4))) = l2
	*I(p.Add(a, u(l3))) = l1
	r = l2
	goto a
ab:
	aK = dY
	goto ac
ae:
	*I(p.Add(a, u(l4))) = aC
	r = aC
	goto a
d:
	if l6 != 0 {
		goto af
	}
	dj = 2
ag:
	t = dj
	goto b
t:
	if l6 == 0 {
		goto ah
	}
	f0 = *I(p.Add(a, u(l3)))
	if f0 == bn {
		goto ae
	}
ah:
	f1 = *I(p.Add(a, u(l4)))
	r = f1
	goto a
ai:
	fX = Fn36240(m, l+16)
	a = m.M
	fY = Fn36240(m, l+4)
	a = m.M
	fZ = m.G0
	di = 16
	aw = fZ - di
	m.G0 = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4))) = c + 56
	Fn31510(m, aw+12)
	a = m.M
	m.G0 = aw + di
	if at == 0 {
		goto d
	}
	goto t
u:
	fU = Fn36240(m, l+16)
	a = m.M
	fV = Fn36240(m, l+4)
	a = m.M
	fW = m.G0
	dh = 16
	av = fW - dh
	m.G0 = av
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4))) = c + 56
	Fn31510(m, av+12)
	a = m.M
	m.G0 = av + dh
	goto t
g:
	fS = i(m.ExcTag)
	gC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fT = m.G0
	dg = 16
	au = fT - dg
	m.G0 = au
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4))) = c + 56
	Fn31510(m, au+12)
	a = m.M
	m.G0 = au + dg
	{
		m.ExcTag = u(fS)
		m.ExcVals[0] = v(gC)
		m.ExcPending = 1
	}
	goto f
v:
	fP = i(m.ExcTag)
	gB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fQ = Fn36240(m, c+184)
	a = m.M
	fR = Fn36240(m, c+172)
	a = m.M
	{
		m.ExcTag = u(fP)
		m.ExcVals[0] = v(gB)
		m.ExcPending = 1
	}
	goto g
w:
	cT = b7
	a8 = 1
	a9 = 120
	ba = P
	o = 0
aj:
	fv = base.I32_div_s(cT-ba, i(80))
	if u(fv) <= u(a8) {
		goto x
	}
	aq = ba + a9
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aq+-16)), 0, 4)))
	if a7 < cU {
		goto x
	}
	if cU != a7 {
		s = o
		goto c
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if fw != 1 {
		s = o
		goto c
	}
	cV = *I(p.Add(a, v(u(l0))+8))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 4, 4)))
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 16, 4)))
	cW = aq + -8
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	cY = fy + cX
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(fx+i(u(cY)>>2)&1073741820)), 0, 4)))
	cZ = aq + -4
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	c1 = fz + cY&15*248 + c0*104
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c1)), 141, 1))))
	if fA != 0 {
		s = o
		goto c
	}
	ar = c1 + 40
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 72, 4)))
	if fB != 0 {
		s = o
		goto c
	}
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 76, 4)))
	if fC == 0 {
		s = o
		goto c
	}
	fD = *I(p.Add(a, v(u(ar))+60))
	c2 = *I(p.Add(a, v(u(ar))+64))
	if c2 == -1 {
		goto ak
	}
	c3 = c2
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = c3
	if c0 == l2 {
		goto am
	}
	c4 = 3
an:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4)))
	bb = K + 24
y:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if as != 0 {
		goto ao
	}
	c7 = 0
ap:
	if c7 != 0 {
		goto aq
	}
	c8 = 2
ar:
	if cX == l1 {
		goto as
	}
	bc = c8
at:
	if u(bc) <= u(o) {
		s = o
		goto c
	}
	fE = *I(p.Add(a, u(cW)))
	*I(p.Add(a, u(l3))) = fE
	fF = *I(p.Add(a, u(cZ)))
	*I(p.Add(a, u(l4))) = fF
	s = bc
c:
	fG = *I(p.Add(a, v(u(c))+56))
	fH = *I(p.Add(a, v(u(c))+60))
	cT = fH
	a8 = a8 + 1
	a9 = a9 + 80
	ba = fG
	o = s
	goto aj
P:
	cB = 1
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if fa == cB {
		goto au
	}
	cC = -1
av:
	fb = *I(p.Add(a, v(u(e))+136))
	if fb == 1 {
		goto aw
	}
	ah = cC
ax:
	*I(p.Add(a, u(l4))) = ah
	if ah != -1 {
		r = ah
		goto a
	}
	fc = *I(p.Add(a, v(u(e))+136))
	if fc != 3 {
		goto ay
	}
	fd = *I(p.Add(a, v(u(e))+240))
	if fd == 3 {
		goto d
	}
ay:
	*I(p.Add(a, u(l4))) = -1
	fe = *I(p.Add(a, v(u(e))+40))
	if fe != 4 {
		goto z
	}
	ff = *I(p.Add(a, v(u(e))+144))
	if ff != 4 {
		goto z
	}
	a3 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 2))) = h(a3)
	*H(p.Add(a, v(u(c))+24)) = h(a3)
	cD = *I(p.Add(a, v(u(l0))+8))
	ai = aI*248 + aH + 100
	S = a3
az:
	if S != 2 {
		goto aA
	}
	cE = i(*B(p.Add(a, v(u(c))+24)))
	fg = i(*B(p.Add(a, v(u(c))+25)))
	if cE != fg {
		goto aB
	}
	fh = i(*B(p.Add(a, v(u(c))+56)))
	if fh == 0 {
		goto aC
	}
	a4 = 0
	*I(p.Add(a, u(l4))) = a4
	cF = 1
	fi = i(*B(p.Add(a, v(u(c))+57)))
	if fi != cF {
		r = a4
		goto a
	}
	gP = *D(p.Add(a, v(u(e))+192))
	gQ = *D(p.Add(a, v(u(e))+88))
	if base.F64_gt(gP, gQ) != 0 {
		ak = cF
		goto l
	}
	r = a4
	goto a
T:
	cf = *I(p.Add(a, v(u(l0))+8))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	cg = eH + aW
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eG+i(u(cg)>>2)&1073741820)), 0, 4)))
	y = eI + cg&15*248
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 1))))
	if eJ != 0 {
		goto A
	}
	Q = 0
aD:
	if Q == 2 {
		goto A
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = F
	*J(p.Add(a, v(u(c))+120)) = F
	aX = 10841320
	*I(p.Add(a, v(u(c))+112)) = aX
	*J(p.Add(a, v(u(c))+40)) = F
	*J(p.Add(a, v(u(c))+32)) = F
	*I(p.Add(a, v(u(c))+24)) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = F
	*J(p.Add(a, v(u(c))+192)) = F
	*I(p.Add(a, v(u(c))+184)) = aX
	q = y + 40 + Q*104
	R = q + 4
	ch = 0
	eK = Fn36210(m, A, z, R, ch, c+112)
	a = m.M
	if eK == ch {
		goto B
	}
	eL = Fn36210(m, A, z, R, 1, c+24)
	a = m.M
	if eL == 0 {
		goto B
	}
	eM = Fn36210(m, A, z, R, 2, c+184)
	a = m.M
B:
	eN = Fn29370(m, q+24, q+32)
	a = m.M
	if eN != 0 {
		goto aE
	}
	aY = c + 32
aF:
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8))) = gt
	ci = c + 176
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(aY+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = gu
	*I(p.Add(a, v(u(c))+160)) = 10841320
	eO = base.AtomicLoad32_8u(m, i(0), i(18367888))
	if eO&1 != 0 {
		goto C
	}
	eP = Fn8947(m, 18367888)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto v
	}
	if eP == 0 {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367880, 8))) = 4636737291354636288
	Fn8949(m, 18367888)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto v
	}
C:
	aZ = 0
aG:
	cj = c + 112
	ck = 0
	eS = m.G0
	f = eS - 48
	m.G0 = f
	gD = *D(p.Add(a, base.MemoryEA(m, v(u(cj)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = gD
	gE = *D(p.Add(a, v(u(y))+8))
	*D(p.Add(a, v(u(f))+32)) = gE
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(cj)), 16, 8)))
	*D(p.Add(a, v(u(f))+24)) = gF
	gG = *D(p.Add(a, v(u(y))+16))
	*D(p.Add(a, v(u(f))+16)) = gG
	cl = f + 40
	cm = f + 32
	ad = Fn29573(m, f+8, cl, cm, f+24, f+16)
	a = m.M
	gH = *D(p.Add(a, base.MemoryEA(m, 18367880, 0, 8)))
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*D(p.Add(a, u(ad))) = base.F64_mul(gH, gI)
	eT = Fn29574(m, cl, cm, ad)
	a = m.M
	if eT == ck {
		cn = ck
		goto aH
	}
	eU = Fn29574(m, f+24, f+16, ad)
	a = m.M
	cn = eU
aH:
	m.G0 = f + 48
	if cn&base.B2i32(-10 < aZ) != 0 {
		goto aI
	}
	a0 = 0
aJ:
	co = c + 160
	cp = 0
	eV = m.G0
	g = eV - 48
	m.G0 = g
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = gJ
	gK = *D(p.Add(a, v(u(y))+8))
	*D(p.Add(a, v(u(g))+32)) = gK
	gL = *D(p.Add(a, base.MemoryEA(m, v(u(co)), 16, 8)))
	*D(p.Add(a, v(u(g))+24)) = gL
	gM = *D(p.Add(a, v(u(y))+16))
	*D(p.Add(a, v(u(g))+16)) = gM
	cq = g + 40
	cr = g + 32
	ae = Fn29573(m, g+8, cq, cr, g+24, g+16)
	a = m.M
	gN = *D(p.Add(a, k[20]))
	gO = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*D(p.Add(a, u(ae))) = base.F64_mul(gN, gO)
	eW = Fn29574(m, cq, cr, ae)
	a = m.M
	if eW == cp {
		cs = cp
		goto aK
	}
	eX = Fn29574(m, g+24, g+16, ae)
	a = m.M
	cs = eX
aK:
	m.G0 = g + 48
	if cs&base.B2i32(u(a0) < 10) != 1 {
		goto aL
	}
	af = c + 136
	ct = a0 + 1
	dA = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 8))) = dA
	*J(p.Add(a, v(u(af))+8)) = dA
	*I(p.Add(a, u(af))) = 10841320
	eY = Fn36210(m, A, z, q+4, ct, af)
	a = m.M
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8)))
	*J(p.Add(a, u(bR))) = gv
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8)))
	*J(p.Add(a, u(ci))) = gw
	a0 = ct
	goto aJ
U:
	eF = m.G0
	ce = 16
	ac = eF - ce
	m.G0 = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4))) = c + 56
	Fn31510(m, ac+12)
	a = m.M
	m.G0 = ac + ce
	goto d
aM:
	eh = *I(p.Add(a, v(u(l0))+8))
	l = Fn36232(m, c+24, eh, K+20, c+56)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto g
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 1))))
	if ej != 1 {
		ab = 0
		goto h
	}
	ek = *I(p.Add(a, v(u(l))+8))
	el = *I(p.Add(a, v(u(l))+4))
	aS = -1
	w = el
	aT = aS
	aU = aS
	O = aS
aN:
	if w == ek {
		goto aO
	}
	em = *I(p.Add(a, u(l)))
	b0 = w + 8
	en = Fn31572(m, em, b0)
	a = m.M
	if en != 0 {
		b3 = aT
		b4 = aU
		b5 = O
		goto aP
	}
	b1 = 0
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	if O < b1 {
		goto aQ
	}
	if aT != b2 {
		ab = b1
		goto h
	}
aQ:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b3 = b2
	b4 = eo
	b5 = ep
aP:
	w = w + 16
	aT = b3
	aU = b4
	O = b5
	goto aN
W:
	m.G0 = n + 32
	goto aM
aR:
	if ab != 0 {
		goto u
	}
	b7 = *I(p.Add(a, v(u(c))+60))
	P = *I(p.Add(a, v(u(c))+56))
	eq = base.I32_div_s(b7-P, i(80))
	b8 = *I(p.Add(a, v(u(l0))+8))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 16, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	b9 = es + et
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(er+i(u(b9)>>2)&1073741820)), 0, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(eu+b9&15*248+ev*104+40)), 88, 4)))
	x = P
	aV = eq
aS:
	if aV != 0 {
		goto aT
	}
	a7 = -1
	goto w
h:
	goto aR
aO:
	b6 = 0
	if O < b6 {
		ab = b6
		goto h
	}
	*I(p.Add(a, u(l4))) = aU
	*I(p.Add(a, u(l3))) = O
	ab = 1
	goto h
aT:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 4)))
	if ca == 0 {
		goto m
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(x+40)), 0, 4)))
	if ex == 0 {
		goto m
	}
	cb = *I(p.Add(a, v(u(l0))+8))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 16, 4)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	cc = ez + eA
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ey+i(u(cc)>>2)&1073741820)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	cd = eB + cc&15*248 + eC*104 + 40
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	switch eD + -1 {
	case 0, 3:
		goto aU
	default:
	}
m:
	x = x + 80
	aV = aV + -1
	goto aS
aU:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 88, 4)))
	if ew == eE {
		a7 = ca
		goto w
	}
	goto m
A:
	cz = *I(p.Add(a, v(u(L))+4))
	if cz == 0 {
		goto aV
	}
	e8 = Fn31424(m, cz)
	a = m.M
	cA = e8
aW:
	L = cA
	goto S
aE:
	aY = c + 192
	goto aF
aL:
	Fn36236(m, c+56, aW, Q, c+112, c+160, q, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto g
	}
	if aW != bT {
		goto i
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	e1 = *I(p.Add(a, u(c)))
	if cv != e1 {
		goto i
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	e3 = *I(p.Add(a, v(u(c))+8))
	if e2 != e3 {
		goto i
	}
	e4 = *I(p.Add(a, v(u(q))+8))
	e5 = *I(p.Add(a, v(u(c))+4))
	if e4 != e5 {
		goto i
	}
	if cv != 0 {
		goto aX
	}
	cw = A
aY:
	cx = Fn31338(m, cw, c, R)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto g
	}
	cy = *I(p.Add(a, v(u(c))+96))
	if cy == 0 {
		goto aZ
	}
	e7 = *I(p.Add(a, v(u(c))+100))
	if e7 <= cx {
		goto a0
	}
aZ:
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = gz
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = gA
	*I(p.Add(a, v(u(c))+100)) = cx
a0:
	*I(p.Add(a, v(u(c))+96)) = cy + 1
i:
	Q = Q + 1
	goto aD
aI:
	ag = c + 136
	cu = aZ + -1
	dB = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8))) = dB
	*J(p.Add(a, v(u(ag))+8)) = dB
	*I(p.Add(a, u(ag))) = 10841320
	eZ = Fn36210(m, A, z, q+4, cu, ag)
	a = m.M
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8))) = gx
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = gy
	aZ = cu
	goto aG
aX:
	cw = z
	goto aY
aV:
	a1 = L
a1:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if a1 != e9 {
		a1 = a2
		goto a1
	}
	cA = a2
	goto aW
au:
	cC = cB
	goto av
aw:
	ah = 0
	goto ax
z:
	cM = *I(p.Add(a, v(u(e))+128))
	cN = 0
	cO = *I(p.Add(a, v(u(c))+4))
	cP = *I(p.Add(a, u(c)))
	fq = *I(p.Add(a, v(u(e))+44))
	fr = *I(p.Add(a, v(u(e))+148))
	T = -1
	al = cN
	U = cN
	am = -208
a2:
	if am == 0 {
		goto a3
	}
	an = e + am
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(an+248)), 0, 4)))
	if fs != 1 {
		ao = T
		ap = U
		goto n
	}
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(an+344)), 0, 4)))
	if ft&-2 == 2 {
		ao = T
		ap = U
		goto n
	}
	if U&1 == 0 {
		goto e
	}
	fu = *I(p.Add(a, v(u(e))+232))
	cQ = base.B2i32(cM != -1) & base.B2i32(cM == fu)
	if fq != fr {
		goto a4
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(an+256)), 0, 4)))
	if cQ == 0 {
		goto a5
	}
	if cR != cO {
		goto e
	}
o:
	ao = T
	ap = 1
n:
	T = ao
	al = al + 1
	U = ap
	am = am + 104
	goto a2
l:
	*I(p.Add(a, u(l4))) = ak
	r = ak
	goto a
aC:
	cL = 1
	fp = i(*B(p.Add(a, v(u(c))+57)))
	if fp != cL {
		goto d
	}
	ak = cL
	goto l
aB:
	ak = cE ^ 1
	goto l
aA:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ai+4)), 0, 4)))
	if cG == -1 {
		goto a6
	}
	aj = cG
a7:
	if aj != -1 {
		goto a8
	}
	C = 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+56+S)), 0, 1))) = b(C)
	fo = base.B2i32(aj == l1) & C
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24+S)), 0, 1))) = b(fo)
	ai = ai + 104
	S = S + 1
	goto az
a8:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 16, 4)))
	cH = fl + aj
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fk+i(u(cH)>>2)&1073741820)), 0, 4)))
	a5 = fm + cH&15*248
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	if fn <= 0 {
		goto a9
	}
	C = 1
	goto j
a6:
	aj = fj
	goto a7
a9:
	a6 = 1
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	if cI == a6 {
		C = a6
		goto j
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 144, 4)))
	if cJ == 1 {
		C = a6
		goto j
	}
	cK = 4
	C = base.B2i32(cI == cK) | base.B2i32(cJ == cK)
	goto j
a3:
	if U&1 == 0 {
		goto d
	}
	r = T
	goto a
e:
	*I(p.Add(a, u(l4))) = al
	ao = al
	ap = 1
	goto n
a4:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(an+252)), 0, 4)))
	if cQ == 0 {
		goto ba
	}
	if cS == cP {
		goto o
	}
	goto e
a5:
	if cR != cO {
		goto o
	}
	goto e
ba:
	if cS != cP {
		goto o
	}
	goto e
x:
	if o != 0 {
		goto u
	}
	fI = i(*B(p.Add(a, v(u(l))+28)))
	if fI != 1 {
		at = 0
		goto k
	}
	fJ = *I(p.Add(a, v(u(l))+8))
	fK = *I(p.Add(a, v(u(l))+4))
	bd = -1
	E = fK
	be = bd
	bf = bd
	V = bd
bb:
	if E == fJ {
		goto bc
	}
	fL = *I(p.Add(a, u(l)))
	c9 = E + 8
	fM = Fn31572(m, fL, c9)
	a = m.M
	if fM != 0 {
		dc = be
		dd = bf
		de = V
		goto bd
	}
	da = 0
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
	if V < da {
		goto be
	}
	if be != db {
		at = da
		goto k
	}
be:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(E+4)), 0, 4)))
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	dc = db
	dd = fN
	de = fO
bd:
	E = E + 16
	be = dc
	bf = dd
	V = de
	goto bb
ak:
	c3 = fD
	goto al
am:
	c4 = 4
	goto an
ao:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	if c5 < c6 {
		bb = as
		goto y
	}
	if !(c6 < c5) {
		c7 = 1
		goto ap
	}
	bb = as + 4
	goto y
aq:
	c8 = 1
	goto ar
as:
	bc = c4
	goto at
k:
	goto ai
bc:
	df = 0
	if V < df {
		at = df
		goto k
	}
	*I(p.Add(a, u(l4))) = bf
	*I(p.Add(a, u(l3))) = V
	at = 1
	goto k
af:
	dj = 1
	goto ag
s:
	dp = 0
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	if dq < 1 {
		t = dp
		goto b
	}
	gd = *I(p.Add(a, v(u(ay))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = dq
	bg = *I(p.Add(a, v(u(l0))+12))
	dr = c + 56
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bh = bg + 4
	bi = Fn31453(m, bg, dr, ge, bh)
	a = m.M
	if bi == bh {
		goto bf
	}
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 4)))
	if gg <= gf {
		bj = bi
		goto bg
	}
bf:
	bj = bh
bg:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	W = gh
bh:
	if W == bj+24 {
		t = dp
		goto b
	}
	ds = *I(p.Add(a, v(u(l0))+8))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 4, 4)))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 16, 4)))
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	dt = gj + gk
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(gi+i(u(dt)>>2)&1073741820)), 0, 4)))
	aA = 0
bi:
	if aA != 208 {
		goto bj
	}
	du = *I(p.Add(a, v(u(W))+4))
	if du == 0 {
		goto bk
	}
	gm = Fn31424(m, du)
	a = m.M
	dv = gm
bl:
	W = dv
	goto bh
Y:
	*I(p.Add(a, v(u(ay))+96)) = 2
	goto s
bj:
	dw = gl + dt&15*248 + aA
	dx = dw + 136
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	if gp != 0 {
		goto D
	}
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(dw+120)), 0, 4)))
	if gq != gd {
		goto D
	}
	*I(p.Add(a, u(dx))) = 2
D:
	aA = aA + 104
	goto bi
bk:
	bk = W
bm:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if bk != gn {
		bk = bl
		goto bm
	}
	dv = bl
	goto bl
}
func Fn36353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var dC, c, aB, bm, dD, bn, bo, dE, aC, G, X, bp, bq, br, bs, bt i
	var aD, aE, dF, bu, dG, bv, dH, dI, dJ, dK, dL, bw, dM, bx, by, bz i
	var dN, bA, dO, dP, bB, dQ, dR, dS, dT, bC, aF, aG, bD, bE, bF, aH i
	var aI, e, bG, bH, bI, dU, dV, aJ, dW, dX, bJ, bK, dY, bL, aK, bM i
	var dZ, d0, bN, bO, aL, bP, d1, aM, aN, d2, d3, K, d4, bQ, bR, bS i
	var bT, L, d5, N, bU, d6, d7, bV, d8, bW, aO, d9, n, bX, bY, ea i
	var eb, ec, Y, Z, aa, aP, ed, ee, bZ, ef, eg, aQ, aR, eh, l, ei i
	var ej, ek, el, aS, w, aT, aU, O, em, b0, en, b1, b2, eo, ep, b3 i
	var b4, b5, b6, ab, b7, P, eq, b8, er, es, et, b9, eu, ev, ew, x i
	var aV, ca, ex, cb, ey, ez, eA, cc, eB, eC, cd, eD, eE, eF, ce, ac i
	var cf, eG, eH, aW, cg, eI, y, eJ, Q, z, A, aX, q, R, ch, eK i
	var eL, eM, eN, aY, ci, eO, eP, eQ, eR, aZ, cj, ck, eS, f, cl, cm i
	var ad, eT, eU, cn, a0, co, cp, eV, g, cq, cr, ae, eW, eX, cs, af i
	var ct, eY, ag, cu, eZ, e0, cv, e1, e2, e3, e4, e5, cw, cx, e6, cy i
	var e7, cz, e8, a1, a2, e9, cA, cB, fa, cC, fb, ah, fc, fd, fe, ff i
	var a3, cD, ai, S, cE, fg, fh, a4, cF, fi, fj, cG, aj, fk, fl, cH i
	var fm, a5, fn, a6, cI, cJ, cK, C, fo, cL, fp, ak, cM, cN, cO, cP i
	var fq, fr, T, al, U, am, an, fs, ft, fu, cQ, cR, cS, ao, ap, a7 i
	var cT, a8, a9, ba, o, fv, aq, cU, fw, cV, fx, fy, cW, cX, cY, fz i
	var cZ, c0, c1, fA, ar, fB, fC, fD, c2, c3, c4, c5, bb, as, c6, c7 i
	var c8, bc, fE, fF, s, fG, fH, fI, fJ, fK, bd, E, be, bf, V, fL i
	var c9, fM, da, db, fN, fO, dc, dd, de, df, at, fP, fQ, fR, fS, fT i
	var dg, au, fU, fV, fW, dh, av, fX, fY, fZ, di, aw, f0, f1, dj, r i
	var dk, dl, f2, f3, f4, dm, f5, ax, dn, f6, ay, f7, f8, f9, ga, gb i
	var az, do, gc, dp, dq, gd, bg, dr, ge, bh, bi, gf, gg, bj, gh, W i
	var ds, gi, gj, gk, dt, gl, aA, du, gm, bk, bl, gn, dv, dw, dx, gp i
	var gq, t i
	var gr, gs, dy, dz, F, gt, gu, dA, gv, gw, dB, gx, gy, gz, gA, gB j
	var gC j
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ d
	_, _, _, _, _, _, _, _, _ = eM, eY, eZ, fQ, fR, fU, fV, fX, fY
	dC = m.G0
	c = dC - 208
	m.G0 = c
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bo = dD + bn
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(bm+i(u(bo)>>2)&1073741820)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	G = dE + bo&15*248 + aC*104
	X = G + 40
	bp = -1
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	if bp < bq {
		aD = bq
		aE = bp
		goto p
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 56, 4)))
	if br < 0 {
		goto E
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 60, 4)))
	if -1 < bs {
		aD = bs
		aE = br
		goto p
	}
E:
	if l6 != 0 {
		goto F
	}
	bt = 2
G:
	t = bt
b:
	m.G0 = c + 208
	return t
p:
	*I(p.Add(a, u(l3))) = aD
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(G+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = gr
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(G+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = dF
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = gs
	if aE < 0 {
		bx = aB
		by = bm
		bz = aD
		goto H
	}
	bu = G + 44
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if dG != 0 {
		goto I
	}
	bv = 28
J:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bv)), 0, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn32560(m, dH, bu, aE, dI, dJ, l5)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto f
	}
	dL = *I(p.Add(a, u(l3)))
	bw = *I(p.Add(a, v(u(l0))+36))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	bx = bw
	by = dM
	bz = dL
H:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 16, 4)))
	bA = dN + bz
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(by+i(u(bA)>>2)&1073741820)), 0, 4)))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO+bA&15*248)), 36, 1))))
	if dP != 1 {
		goto K
	}
	if l6 != 0 {
		goto L
	}
	bB = 4
M:
	t = bB
	goto b
F:
	bt = 1
	goto G
I:
	bv = 32
	goto J
f:
	return 0
K:
	if l6 == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 96, 4))) = 1
N:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 44, 4)))
	dS = m.T0[dR].(func(*base.Module, i) i)(m, l5)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto f
	}
	bC = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 16, 4)))
	bD = *I(p.Add(a, u(l3)))
	bE = aG + bD
	bF = 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(bE)>>(uint(bF)%32))&1073741820)), 0, 4)))
	aI = bE & 15
	e = aH + aI*248
	bG = 0
	if u(dS) < u(bF) {
		aJ = bG
		goto q
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if bH < 1 {
		aJ = bG
		goto q
	}
	bI = aG + l1
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(bI)>>2)&1073741820)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU+bI&15*248)), 32, 4)))
	aJ = base.B2i32(dV == bH)
q:
	if bD == l1 {
		goto r
	}
	if aJ != 0 {
		goto r
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	bO = dW
O:
	if bO < 1 {
		goto P
	}
	aL = *I(p.Add(a, v(u(l0))+12))
	bP = aH + aI*248 + 32
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aM = aL + 4
	aN = Fn31453(m, aL, bP, d1, aM)
	a = m.M
	if aN == aM {
		goto Q
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	if d3 <= d2 {
		K = aN
		goto R
	}
Q:
	K = aM
R:
	dy = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = dy
	*J(p.Add(a, v(u(c))+80)) = dy
	*I(p.Add(a, v(u(c))+64)) = 0
	dz = 0
	*J(p.Add(a, v(u(c))+56)) = dz
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = dz
	*I(p.Add(a, v(u(c))+72)) = 10841320
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	bQ = c + 144
	bR = c + 168
	bS = c + 120
	bT = *I(p.Add(a, u(l3)))
	L = d4
S:
	if L != K+24 {
		goto T
	}
	d5 = *I(p.Add(a, v(u(c))+96))
	if d5 == 0 {
		goto U
	}
	N = c + 56
	bU = *I(p.Add(a, v(u(l0))+8))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 16, 4)))
	bV = d7 + bT
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d6+i(u(bV)>>2)&1073741820)), 0, 4)))
	bW = d8 + bV&15*248
	aO = 0
	d9 = m.G0
	n = d9 - 32
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = bW
	bX = c + 104
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = bX
	bY = c + 72
	*I(p.Add(a, v(u(n))+4)) = bY
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = bX
	*I(p.Add(a, v(u(n))+20)) = bW
	*I(p.Add(a, v(u(n))+16)) = bY
	Fn36241(m, ea, eb, n+16)
	a = m.M
	ec = *I(p.Add(a, u(N)))
	Y = aO
	Z = aO
	aa = ec
	aP = aO
V:
	ed = *I(p.Add(a, v(u(N))+4))
	ee = base.I32_div_s(ed-aa, i(80))
	if u(ee) <= u(Y) {
		goto W
	}
	if Y == 0 {
		aQ = aa
		aR = aP
		goto X
	}
	bZ = aa + Z
	ef = Fn36242(m, n+4, bZ+-80, bZ)
	a = m.M
	eg = *I(p.Add(a, u(N)))
	aQ = eg
	aR = aP + ef
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+Z+24)), 0, 4))) = aR
	Y = Y + 1
	Z = Z + 80
	aa = aQ
	aP = aR
	goto V
L:
	bB = 3
	goto M
a:
	dk = 5
	dl = *I(p.Add(a, v(u(l0))+36))
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 16, 4)))
	f4 = *I(p.Add(a, u(l3)))
	dm = f3 + f4
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(f2+i(u(dm)>>2)&1073741820)), 0, 4)))
	ax = f5 + dm&15*248
	dn = ax + r*104
	f6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 141, 1))))
	if f6 != 0 {
		t = dk
		goto b
	}
	ay = dn + 40
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 96, 4)))
	if f7 == 2 {
		t = dk
		goto b
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l5, ax, f8, f9)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto f
	}
	gb = *I(p.Add(a, u(ay)))
	if gb != 4 {
		goto Y
	}
	az = 0
Z:
	if az == 208 {
		goto s
	}
	do = ax + 136 + az
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	if gc != 0 {
		goto aa
	}
	*I(p.Add(a, u(do))) = 2
aa:
	az = az + 104
	goto Z
r:
	dX = *I(p.Add(a, u(l4)))
	bJ = 104
	bK = e + dX*bJ
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bK+100)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bJ)), 0, 4)))
	if bL == -1 {
		goto ab
	}
	aK = bL
ac:
	if aK < 0 {
		goto ad
	}
	bM = aK + aG
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(bM)>>2)&1073741820)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ+bM&15*248)), 32, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if d0 != bN {
		bO = bN
		goto O
	}
ad:
	*I(p.Add(a, u(l4))) = l2
	*I(p.Add(a, u(l3))) = l1
	r = l2
	goto a
ab:
	aK = dY
	goto ac
ae:
	*I(p.Add(a, u(l4))) = aC
	r = aC
	goto a
d:
	if l6 != 0 {
		goto af
	}
	dj = 2
ag:
	t = dj
	goto b
t:
	if l6 == 0 {
		goto ah
	}
	f0 = *I(p.Add(a, u(l3)))
	if f0 == bn {
		goto ae
	}
ah:
	f1 = *I(p.Add(a, u(l4)))
	r = f1
	goto a
ai:
	fX = Fn36240(m, l+16)
	a = m.M
	fY = Fn36240(m, l+4)
	a = m.M
	fZ = m.G0
	di = 16
	aw = fZ - di
	m.G0 = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4))) = c + 56
	Fn31510(m, aw+12)
	a = m.M
	m.G0 = aw + di
	if at == 0 {
		goto d
	}
	goto t
u:
	fU = Fn36240(m, l+16)
	a = m.M
	fV = Fn36240(m, l+4)
	a = m.M
	fW = m.G0
	dh = 16
	av = fW - dh
	m.G0 = av
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4))) = c + 56
	Fn31510(m, av+12)
	a = m.M
	m.G0 = av + dh
	goto t
g:
	fS = i(m.ExcTag)
	gC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fT = m.G0
	dg = 16
	au = fT - dg
	m.G0 = au
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4))) = c + 56
	Fn31510(m, au+12)
	a = m.M
	m.G0 = au + dg
	{
		m.ExcTag = u(fS)
		m.ExcVals[0] = v(gC)
		m.ExcPending = 1
	}
	goto f
v:
	fP = i(m.ExcTag)
	gB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fQ = Fn36240(m, c+184)
	a = m.M
	fR = Fn36240(m, c+172)
	a = m.M
	{
		m.ExcTag = u(fP)
		m.ExcVals[0] = v(gB)
		m.ExcPending = 1
	}
	goto g
w:
	cT = b7
	a8 = 1
	a9 = 120
	ba = P
	o = 0
aj:
	fv = base.I32_div_s(cT-ba, i(80))
	if u(fv) <= u(a8) {
		goto x
	}
	aq = ba + a9
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aq+-16)), 0, 4)))
	if a7 < cU {
		goto x
	}
	if cU != a7 {
		s = o
		goto c
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if fw != 1 {
		s = o
		goto c
	}
	cV = *I(p.Add(a, v(u(l0))+8))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 4, 4)))
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 16, 4)))
	cW = aq + -8
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	cY = fy + cX
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(fx+i(u(cY)>>2)&1073741820)), 0, 4)))
	cZ = aq + -4
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	c1 = fz + cY&15*248 + c0*104
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c1)), 141, 1))))
	if fA != 0 {
		s = o
		goto c
	}
	ar = c1 + 40
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 72, 4)))
	if fB != 0 {
		s = o
		goto c
	}
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 76, 4)))
	if fC == 0 {
		s = o
		goto c
	}
	fD = *I(p.Add(a, v(u(ar))+60))
	c2 = *I(p.Add(a, v(u(ar))+64))
	if c2 == -1 {
		goto ak
	}
	c3 = c2
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = c3
	if c0 == l2 {
		goto am
	}
	c4 = 3
an:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4)))
	bb = K + 24
y:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if as != 0 {
		goto ao
	}
	c7 = 0
ap:
	if c7 != 0 {
		goto aq
	}
	c8 = 2
ar:
	if cX == l1 {
		goto as
	}
	bc = c8
at:
	if u(bc) <= u(o) {
		s = o
		goto c
	}
	fE = *I(p.Add(a, u(cW)))
	*I(p.Add(a, u(l3))) = fE
	fF = *I(p.Add(a, u(cZ)))
	*I(p.Add(a, u(l4))) = fF
	s = bc
c:
	fG = *I(p.Add(a, v(u(c))+56))
	fH = *I(p.Add(a, v(u(c))+60))
	cT = fH
	a8 = a8 + 1
	a9 = a9 + 80
	ba = fG
	o = s
	goto aj
P:
	cB = 1
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if fa == cB {
		goto au
	}
	cC = -1
av:
	fb = *I(p.Add(a, v(u(e))+136))
	if fb == 1 {
		goto aw
	}
	ah = cC
ax:
	*I(p.Add(a, u(l4))) = ah
	if ah != -1 {
		r = ah
		goto a
	}
	fc = *I(p.Add(a, v(u(e))+136))
	if fc != 3 {
		goto ay
	}
	fd = *I(p.Add(a, v(u(e))+240))
	if fd == 3 {
		goto d
	}
ay:
	*I(p.Add(a, u(l4))) = -1
	fe = *I(p.Add(a, v(u(e))+40))
	if fe != 4 {
		goto z
	}
	ff = *I(p.Add(a, v(u(e))+144))
	if ff != 4 {
		goto z
	}
	a3 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 2))) = h(a3)
	*H(p.Add(a, v(u(c))+24)) = h(a3)
	cD = *I(p.Add(a, v(u(l0))+8))
	ai = aI*248 + aH + 100
	S = a3
az:
	if S != 2 {
		goto aA
	}
	cE = i(*B(p.Add(a, v(u(c))+24)))
	fg = i(*B(p.Add(a, v(u(c))+25)))
	if cE != fg {
		goto aB
	}
	fh = i(*B(p.Add(a, v(u(c))+56)))
	if fh == 0 {
		goto aC
	}
	a4 = 0
	*I(p.Add(a, u(l4))) = a4
	cF = 1
	fi = i(*B(p.Add(a, v(u(c))+57)))
	if fi != cF {
		r = a4
		goto a
	}
	gP = *D(p.Add(a, v(u(e))+192))
	gQ = *D(p.Add(a, v(u(e))+88))
	if base.F64_gt(gP, gQ) != 0 {
		ak = cF
		goto l
	}
	r = a4
	goto a
T:
	cf = *I(p.Add(a, v(u(l0))+8))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	cg = eH + aW
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eG+i(u(cg)>>2)&1073741820)), 0, 4)))
	y = eI + cg&15*248
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 1))))
	if eJ != 0 {
		goto A
	}
	Q = 0
aD:
	if Q == 2 {
		goto A
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = F
	*J(p.Add(a, v(u(c))+120)) = F
	aX = 10841320
	*I(p.Add(a, v(u(c))+112)) = aX
	*J(p.Add(a, v(u(c))+40)) = F
	*J(p.Add(a, v(u(c))+32)) = F
	*I(p.Add(a, v(u(c))+24)) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = F
	*J(p.Add(a, v(u(c))+192)) = F
	*I(p.Add(a, v(u(c))+184)) = aX
	q = y + 40 + Q*104
	R = q + 4
	ch = 0
	eK = Fn36342(m, A, z, R, ch, c+112)
	a = m.M
	if eK == ch {
		goto B
	}
	eL = Fn36342(m, A, z, R, 1, c+24)
	a = m.M
	if eL == 0 {
		goto B
	}
	eM = Fn36342(m, A, z, R, 2, c+184)
	a = m.M
B:
	eN = Fn29370(m, q+24, q+32)
	a = m.M
	if eN != 0 {
		goto aE
	}
	aY = c + 32
aF:
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8))) = gt
	ci = c + 176
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(aY+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = gu
	*I(p.Add(a, v(u(c))+160)) = 10841320
	eO = base.AtomicLoad32_8u(m, i(0), i(18367952))
	if eO&1 != 0 {
		goto C
	}
	eP = Fn8947(m, 18367952)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto v
	}
	if eP == 0 {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367944, 8))) = 4636737291354636288
	Fn8949(m, 18367952)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto v
	}
C:
	aZ = 0
aG:
	cj = c + 112
	ck = 0
	eS = m.G0
	f = eS - 48
	m.G0 = f
	gD = *D(p.Add(a, base.MemoryEA(m, v(u(cj)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = gD
	gE = *D(p.Add(a, v(u(y))+8))
	*D(p.Add(a, v(u(f))+32)) = gE
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(cj)), 16, 8)))
	*D(p.Add(a, v(u(f))+24)) = gF
	gG = *D(p.Add(a, v(u(y))+16))
	*D(p.Add(a, v(u(f))+16)) = gG
	cl = f + 40
	cm = f + 32
	ad = Fn29573(m, f+8, cl, cm, f+24, f+16)
	a = m.M
	gH = *D(p.Add(a, base.MemoryEA(m, 18367944, 0, 8)))
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*D(p.Add(a, u(ad))) = base.F64_mul(gH, gI)
	eT = Fn29574(m, cl, cm, ad)
	a = m.M
	if eT == ck {
		cn = ck
		goto aH
	}
	eU = Fn29574(m, f+24, f+16, ad)
	a = m.M
	cn = eU
aH:
	m.G0 = f + 48
	if cn&base.B2i32(-10 < aZ) != 0 {
		goto aI
	}
	a0 = 0
aJ:
	co = c + 160
	cp = 0
	eV = m.G0
	g = eV - 48
	m.G0 = g
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = gJ
	gK = *D(p.Add(a, v(u(y))+8))
	*D(p.Add(a, v(u(g))+32)) = gK
	gL = *D(p.Add(a, base.MemoryEA(m, v(u(co)), 16, 8)))
	*D(p.Add(a, v(u(g))+24)) = gL
	gM = *D(p.Add(a, v(u(y))+16))
	*D(p.Add(a, v(u(g))+16)) = gM
	cq = g + 40
	cr = g + 32
	ae = Fn29573(m, g+8, cq, cr, g+24, g+16)
	a = m.M
	gN = *D(p.Add(a, k[21]))
	gO = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*D(p.Add(a, u(ae))) = base.F64_mul(gN, gO)
	eW = Fn29574(m, cq, cr, ae)
	a = m.M
	if eW == cp {
		cs = cp
		goto aK
	}
	eX = Fn29574(m, g+24, g+16, ae)
	a = m.M
	cs = eX
aK:
	m.G0 = g + 48
	if cs&base.B2i32(u(a0) < 10) != 1 {
		goto aL
	}
	af = c + 136
	ct = a0 + 1
	dA = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 8))) = dA
	*J(p.Add(a, v(u(af))+8)) = dA
	*I(p.Add(a, u(af))) = 10841320
	eY = Fn36342(m, A, z, q+4, ct, af)
	a = m.M
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8)))
	*J(p.Add(a, u(bR))) = gv
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8)))
	*J(p.Add(a, u(ci))) = gw
	a0 = ct
	goto aJ
U:
	eF = m.G0
	ce = 16
	ac = eF - ce
	m.G0 = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4))) = c + 56
	Fn31510(m, ac+12)
	a = m.M
	m.G0 = ac + ce
	goto d
aM:
	eh = *I(p.Add(a, v(u(l0))+8))
	l = Fn36232(m, c+24, eh, K+20, c+56)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto g
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 1))))
	if ej != 1 {
		ab = 0
		goto h
	}
	ek = *I(p.Add(a, v(u(l))+8))
	el = *I(p.Add(a, v(u(l))+4))
	aS = -1
	w = el
	aT = aS
	aU = aS
	O = aS
aN:
	if w == ek {
		goto aO
	}
	em = *I(p.Add(a, u(l)))
	b0 = w + 8
	en = Fn31572(m, em, b0)
	a = m.M
	if en != 0 {
		b3 = aT
		b4 = aU
		b5 = O
		goto aP
	}
	b1 = 0
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	if O < b1 {
		goto aQ
	}
	if aT != b2 {
		ab = b1
		goto h
	}
aQ:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b3 = b2
	b4 = eo
	b5 = ep
aP:
	w = w + 16
	aT = b3
	aU = b4
	O = b5
	goto aN
W:
	m.G0 = n + 32
	goto aM
aR:
	if ab != 0 {
		goto u
	}
	b7 = *I(p.Add(a, v(u(c))+60))
	P = *I(p.Add(a, v(u(c))+56))
	eq = base.I32_div_s(b7-P, i(80))
	b8 = *I(p.Add(a, v(u(l0))+8))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 16, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	b9 = es + et
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(er+i(u(b9)>>2)&1073741820)), 0, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(eu+b9&15*248+ev*104+40)), 88, 4)))
	x = P
	aV = eq
aS:
	if aV != 0 {
		goto aT
	}
	a7 = -1
	goto w
h:
	goto aR
aO:
	b6 = 0
	if O < b6 {
		ab = b6
		goto h
	}
	*I(p.Add(a, u(l4))) = aU
	*I(p.Add(a, u(l3))) = O
	ab = 1
	goto h
aT:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 4)))
	if ca == 0 {
		goto m
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(x+40)), 0, 4)))
	if ex == 0 {
		goto m
	}
	cb = *I(p.Add(a, v(u(l0))+8))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 16, 4)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	cc = ez + eA
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ey+i(u(cc)>>2)&1073741820)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	cd = eB + cc&15*248 + eC*104 + 40
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	switch eD + -1 {
	case 0, 3:
		goto aU
	default:
	}
m:
	x = x + 80
	aV = aV + -1
	goto aS
aU:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 88, 4)))
	if ew == eE {
		a7 = ca
		goto w
	}
	goto m
A:
	cz = *I(p.Add(a, v(u(L))+4))
	if cz == 0 {
		goto aV
	}
	e8 = Fn31424(m, cz)
	a = m.M
	cA = e8
aW:
	L = cA
	goto S
aE:
	aY = c + 192
	goto aF
aL:
	Fn36236(m, c+56, aW, Q, c+112, c+160, q, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto g
	}
	if aW != bT {
		goto i
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	e1 = *I(p.Add(a, u(c)))
	if cv != e1 {
		goto i
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	e3 = *I(p.Add(a, v(u(c))+8))
	if e2 != e3 {
		goto i
	}
	e4 = *I(p.Add(a, v(u(q))+8))
	e5 = *I(p.Add(a, v(u(c))+4))
	if e4 != e5 {
		goto i
	}
	if cv != 0 {
		goto aX
	}
	cw = A
aY:
	cx = Fn31982(m, cw, c, R)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto g
	}
	cy = *I(p.Add(a, v(u(c))+96))
	if cy == 0 {
		goto aZ
	}
	e7 = *I(p.Add(a, v(u(c))+100))
	if e7 <= cx {
		goto a0
	}
aZ:
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = gz
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = gA
	*I(p.Add(a, v(u(c))+100)) = cx
a0:
	*I(p.Add(a, v(u(c))+96)) = cy + 1
i:
	Q = Q + 1
	goto aD
aI:
	ag = c + 136
	cu = aZ + -1
	dB = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8))) = dB
	*J(p.Add(a, v(u(ag))+8)) = dB
	*I(p.Add(a, u(ag))) = 10841320
	eZ = Fn36342(m, A, z, q+4, cu, ag)
	a = m.M
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8))) = gx
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = gy
	aZ = cu
	goto aG
aX:
	cw = z
	goto aY
aV:
	a1 = L
a1:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if a1 != e9 {
		a1 = a2
		goto a1
	}
	cA = a2
	goto aW
au:
	cC = cB
	goto av
aw:
	ah = 0
	goto ax
z:
	cM = *I(p.Add(a, v(u(e))+128))
	cN = 0
	cO = *I(p.Add(a, v(u(c))+4))
	cP = *I(p.Add(a, u(c)))
	fq = *I(p.Add(a, v(u(e))+44))
	fr = *I(p.Add(a, v(u(e))+148))
	T = -1
	al = cN
	U = cN
	am = -208
a2:
	if am == 0 {
		goto a3
	}
	an = e + am
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(an+248)), 0, 4)))
	if fs != 1 {
		ao = T
		ap = U
		goto n
	}
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(an+344)), 0, 4)))
	if ft&-2 == 2 {
		ao = T
		ap = U
		goto n
	}
	if U&1 == 0 {
		goto e
	}
	fu = *I(p.Add(a, v(u(e))+232))
	cQ = base.B2i32(cM != -1) & base.B2i32(cM == fu)
	if fq != fr {
		goto a4
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(an+256)), 0, 4)))
	if cQ == 0 {
		goto a5
	}
	if cR != cO {
		goto e
	}
o:
	ao = T
	ap = 1
n:
	T = ao
	al = al + 1
	U = ap
	am = am + 104
	goto a2
l:
	*I(p.Add(a, u(l4))) = ak
	r = ak
	goto a
aC:
	cL = 1
	fp = i(*B(p.Add(a, v(u(c))+57)))
	if fp != cL {
		goto d
	}
	ak = cL
	goto l
aB:
	ak = cE ^ 1
	goto l
aA:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ai+4)), 0, 4)))
	if cG == -1 {
		goto a6
	}
	aj = cG
a7:
	if aj != -1 {
		goto a8
	}
	C = 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+56+S)), 0, 1))) = b(C)
	fo = base.B2i32(aj == l1) & C
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24+S)), 0, 1))) = b(fo)
	ai = ai + 104
	S = S + 1
	goto az
a8:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 16, 4)))
	cH = fl + aj
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fk+i(u(cH)>>2)&1073741820)), 0, 4)))
	a5 = fm + cH&15*248
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	if fn <= 0 {
		goto a9
	}
	C = 1
	goto j
a6:
	aj = fj
	goto a7
a9:
	a6 = 1
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	if cI == a6 {
		C = a6
		goto j
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 144, 4)))
	if cJ == 1 {
		C = a6
		goto j
	}
	cK = 4
	C = base.B2i32(cI == cK) | base.B2i32(cJ == cK)
	goto j
a3:
	if U&1 == 0 {
		goto d
	}
	r = T
	goto a
e:
	*I(p.Add(a, u(l4))) = al
	ao = al
	ap = 1
	goto n
a4:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(an+252)), 0, 4)))
	if cQ == 0 {
		goto ba
	}
	if cS == cP {
		goto o
	}
	goto e
a5:
	if cR != cO {
		goto o
	}
	goto e
ba:
	if cS != cP {
		goto o
	}
	goto e
x:
	if o != 0 {
		goto u
	}
	fI = i(*B(p.Add(a, v(u(l))+28)))
	if fI != 1 {
		at = 0
		goto k
	}
	fJ = *I(p.Add(a, v(u(l))+8))
	fK = *I(p.Add(a, v(u(l))+4))
	bd = -1
	E = fK
	be = bd
	bf = bd
	V = bd
bb:
	if E == fJ {
		goto bc
	}
	fL = *I(p.Add(a, u(l)))
	c9 = E + 8
	fM = Fn31572(m, fL, c9)
	a = m.M
	if fM != 0 {
		dc = be
		dd = bf
		de = V
		goto bd
	}
	da = 0
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
	if V < da {
		goto be
	}
	if be != db {
		at = da
		goto k
	}
be:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(E+4)), 0, 4)))
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	dc = db
	dd = fN
	de = fO
bd:
	E = E + 16
	be = dc
	bf = dd
	V = de
	goto bb
ak:
	c3 = fD
	goto al
am:
	c4 = 4
	goto an
ao:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	if c5 < c6 {
		bb = as
		goto y
	}
	if !(c6 < c5) {
		c7 = 1
		goto ap
	}
	bb = as + 4
	goto y
aq:
	c8 = 1
	goto ar
as:
	bc = c4
	goto at
k:
	goto ai
bc:
	df = 0
	if V < df {
		at = df
		goto k
	}
	*I(p.Add(a, u(l4))) = bf
	*I(p.Add(a, u(l3))) = V
	at = 1
	goto k
af:
	dj = 1
	goto ag
s:
	dp = 0
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	if dq < 1 {
		t = dp
		goto b
	}
	gd = *I(p.Add(a, v(u(ay))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = dq
	bg = *I(p.Add(a, v(u(l0))+12))
	dr = c + 56
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bh = bg + 4
	bi = Fn31453(m, bg, dr, ge, bh)
	a = m.M
	if bi == bh {
		goto bf
	}
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 4)))
	if gg <= gf {
		bj = bi
		goto bg
	}
bf:
	bj = bh
bg:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	W = gh
bh:
	if W == bj+24 {
		t = dp
		goto b
	}
	ds = *I(p.Add(a, v(u(l0))+8))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 4, 4)))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 16, 4)))
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	dt = gj + gk
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(gi+i(u(dt)>>2)&1073741820)), 0, 4)))
	aA = 0
bi:
	if aA != 208 {
		goto bj
	}
	du = *I(p.Add(a, v(u(W))+4))
	if du == 0 {
		goto bk
	}
	gm = Fn31424(m, du)
	a = m.M
	dv = gm
bl:
	W = dv
	goto bh
Y:
	*I(p.Add(a, v(u(ay))+96)) = 2
	goto s
bj:
	dw = gl + dt&15*248 + aA
	dx = dw + 136
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	if gp != 0 {
		goto D
	}
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(dw+120)), 0, 4)))
	if gq != gd {
		goto D
	}
	*I(p.Add(a, u(dx))) = 2
D:
	aA = aA + 104
	goto bi
bk:
	bk = W
bm:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if bk != gn {
		bk = bl
		goto bm
	}
	dv = bl
	goto bl
}
func Fn41807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ch, b, ci, cj, e, ck, cl, o, cm, cn, co, cp, cq, cr, W, X i
	var cs, Y, ba, bb, ct, bc, bd, Z, cu, cv, cw, cx, cy, aa, cz, cA i
	var cB, cC, cD, cE, q, ab, cF, cG, be, cH, ac, bf, cI, bg, k, ad i
	var bh, cJ, bi, f, ae, cK, cL, cM, cN, c, cO, bj, bk, af, cP, cQ i
	var cR, cS, g, bl, ag, ah, ai, aj, bm, ak, al, r, s, cT, t, am i
	var cU, cV, cW, cX, an, l, ao, w, cY, cZ, c0, c1, c2, c3, x, c4 i
	var c5, bn, c6, bo, bp, ap, c7, c8, c9, da, db, aq, ar, dc, dd, de i
	var df, dg, dh, di, as, at, y, dj, au, bq, dk, av, aw, z, dl, ax i
	var br, dm, A, dn, do, bs, dp, bt, bu, ay, dq, dr, ds, dt, du, az i
	var aA, dv, dw, dx, dy, dz, dA, dB, aB, aC, C, dC, aD, bv, dD, aE i
	var aF, E, dE, aG, bw, aH, dF, dG, dH, dI, h, bx, aI, aJ, aK, aL i
	var by, aM, aN, F, dJ, aO, bz, dK, dL, dM, n, aP, G, dN, dO, dP i
	var dQ, dR, dS, dT, bA, H, dU, bB, K, dV, L, aQ, dW, N, dX, dY i
	var dZ, d0, d1, d2, aR, aS, d3, aT, bC, bD, d4, bE, bF, aU, d5, d6 i
	var d7, d8, d9, aV, ea, eb, ec, ed, ee, ef, eg, O, bG i
	var eh, bH, ei, bI, aW, bJ, ej, bK, ek, bL, el, em, en, eo, bM, ep j
	var bN j
	var eq, bO, bP, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD d
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bQ, bR, eP, eQ, P d
	var Q, R, S, bS, aX, bT, eR, bU, aY, bV, aZ, bW, bX, eS, eT, eU d
	var eV, eW, bY, eX, eY, eZ, e0, e1, T, e2, e3, bZ, a0, b0, a1, b1 d
	var a2, e4, b2, e5, e6, e7, e8, e9, b3, b4, b5, fa, fb, a3, a4, fc d
	var fd, a5, b6, fe, a6, b7, a7, b8, ff, b9, a8, ca, a9, cb, cc, fg d
	var fh, fi, fj, fk, cd, ce, fl, cf, cg, U, V d
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cq, cu, c1, c2, c7, dq, dQ, dR, d0, d1, d5
	ch = m.G0
	b = ch - 128
	m.G0 = b
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 44, 4)))
	e = m.T0[cj].(func(*base.Module, i) i)(m, l4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if cl != 1 {
		goto B
	}
	o = Fn41819(m, b+80, -45)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 551272
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, o, b+24)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto C
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	cr = i(*B(p.Add(a, v(u(l1))+235)))
	if cr != 0 {
		goto k
	}
	W = e
	X = 16
D:
	if W == 0 {
		goto k
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Y = cs + X
	ba = Y + -8
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	if base.F64_eq(eq, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto l
	}
	bb = Y + -16
	Fn41822(m, l0, l1, bb, bb)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto E
	}
l:
	W = W + -1
	X = X + 24
	goto D
C:
	co = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	cp = Fn8971(m, o+8)
	a = m.M
	cq = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto a
e:
	m.G0 = b + 128
	return
k:
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(bO, d(0)) != 0 {
		goto m
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	q = cE + 8
	ab = e
F:
	if ab == 0 {
		goto m
	}
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_eq(bP, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto G
	}
	*D(p.Add(a, u(q))) = base.F64_add(bO, bP)
G:
	q = q + 24
	ab = ab + -1
	goto F
E:
	bc = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	if bc != 0 {
		m.ExcPending = 1
		goto a
	}
	bd = i(bH)
	m.G0 = b
	Z = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 10891592
	*I(p.Add(a, u(Z))) = 0
	cu = Fn9026(m, bd)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if cw != 1 {
		goto H
	}
	cx = Fn9042(m, bd)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	if u(aa+-33) < 2 {
		goto n
	}
	if u(aa+-1) < 4294967251 {
		goto I
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-aa))%64)&876794552317460479 == 0 {
		goto n
	}
I:
	Fn9045(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
n:
	bI = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = bI
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = bI
	Fn9043(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if e != 1 {
		goto l
	}
	goto e
J:
	cA = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cB = m.ExcPending
	if cB == 0 {
		{
			m.ExcTag = u(cA)
			m.ExcVals[0] = v(ei)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cF == 0 {
		goto f
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cG == 0 {
		goto f
	}
	be = *I(p.Add(a, v(u(l1))+228))
	cH = *I(p.Add(a, v(u(l3))+228))
	if be != cH {
		goto c
	}
	er = *D(p.Add(a, v(u(l1))+56))
	es = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(er, es) != 0 {
		goto c
	}
	et = *D(p.Add(a, v(u(l1))+48))
	eu = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(et, eu)), d(5e-11)) != 0 {
		goto c
	}
	switch be + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		f = 1
	}
d:
	ae = f
o:
	if ae != 0 {
		goto f
	}
	bQ = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bQ
	bR = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = bR
	eP = *D(p.Add(a, v(u(l1))+48))
	eQ = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 44, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	c = Fn40313(m, b+28, cM, b+80)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l1))+228))
	if bj != 3 {
		P = bQ
		Q = eP
		goto N
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	P = d(6.378137e+06)
	Q = d(0.00669437999014133)
N:
	bk = *I(p.Add(a, v(u(l3))+228))
	if bk != 3 {
		R = bR
		S = eQ
		goto O
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	R = d(6.378137e+06)
	S = d(0.00669437999014133)
O:
	if base.F64_ne(Q, S) != 0 {
		goto j
	}
	if u(bk+-1) < 2 {
		goto j
	}
	if u(bj+-1) < 2 {
		goto j
	}
	if base.F64_eq(P, R) != 0 {
		goto p
	}
j:
	af = *I(p.Add(a, v(u(b))+24))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 44, 4)))
	cR = m.T0[cQ].(func(*base.Module, i) i)(m, af)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	if base.F64_eq(Q, d(0)) != 0 {
		goto P
	}
	bS = base.F64_mul(P, base.F64_sqrt(base.F64_sub(d(1), Q)))
Q:
	*D(p.Add(a, v(u(b))+8)) = bS
	g = b + 80
	bl = b + 48
	ag = b + 8
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	if base.F64_le(aX, d(0)) != 0 {
		goto R
	}
	ah = 0
S:
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	if base.F64_le(bT, d(0)) != 0 {
		goto T
	}
	ai = ah
U:
	if base.F64_lt(aX, bT) != 0 {
		goto V
	}
	aj = ai
W:
	if aj != 0 {
		goto X
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aX
	eR = *D(p.Add(a, u(ag)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = eR
	bU = *D(p.Add(a, u(bl)))
	aY = base.F64_mul(bU, bU)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aY
	bV = *D(p.Add(a, u(ag)))
	aZ = base.F64_mul(bV, bV)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = aZ
	bW = base.F64_sub(aY, aZ)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = base.F64_div(bW, aZ)
	*D(p.Add(a, v(u(g))+32)) = base.F64_div(bW, aY)
X:
	if aj != 0 {
		l = -45
		goto q
	}
	bm = 0
	ak = cR
	al = 16
	r = bm
	s = bm
Y:
	if ak == 0 {
		l = s
		goto q
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	t = cT + al
	am = t + -8
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_eq(bX, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		an = s
		goto r
	}
	aW = 0
	*J(p.Add(a, v(u(b))+72)) = aW
	*J(p.Add(a, v(u(b))+64)) = aW
	*J(p.Add(a, v(u(b))+56)) = aW
	eS = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	eT = *D(p.Add(a, base.MemoryEA(m, v(u(cU+r)), 0, 8)))
	cV = Fn41825(m, b+80, bX, eS, eT, b+72, b+64, b+56)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if cV == 0 {
		goto Z
	}
	bJ = 9218868437227405312
	*J(p.Add(a, u(t))) = bJ
	*J(p.Add(a, u(am))) = bJ
	an = -14
r:
	ak = ak + -1
	al = al + 24
	r = r + 8
	s = an
	goto Y
f:
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(cd, d(0)) != 0 {
		goto s
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	L = dV + 8
	aQ = e
aa:
	if aQ == 0 {
		goto s
	}
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if base.F64_eq(ce, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ab
	}
	*D(p.Add(a, u(L))) = base.F64_sub(ce, cd)
ab:
	L = L + 24
	aQ = aQ + -1
	goto aa
c:
	ae = 0
	goto o
M:
	ac = *I(p.Add(a, v(u(l1))+220))
	bf = *I(p.Add(a, v(u(l1))+216))
	cI = *I(p.Add(a, v(u(l3))+220))
	bg = *I(p.Add(a, v(u(l3))+216))
	if ac-bf != cI-bg {
		f = 0
		goto d
	}
	k = bf
	ad = bg
ac:
	bh = base.B2i32(k == ac)
	if k == ac {
		f = bh
		goto d
	}
	cJ = Fn41846(m, k, ad)
	a = m.M
	if cJ == 0 {
		f = bh
		goto d
	}
	bi = 12
	k = k + bi
	ad = ad + bi
	goto ac
L:
	eB = *D(p.Add(a, v(u(l1))+160))
	eC = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eB, eC) != 0 {
		goto c
	}
	eD = *D(p.Add(a, v(u(l1))+168))
	eE = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eD, eE) != 0 {
		goto c
	}
	eF = *D(p.Add(a, v(u(l1))+176))
	eG = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(eF, eG) != 0 {
		goto c
	}
	eH = *D(p.Add(a, v(u(l1))+184))
	eI = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(eH, eI) != 0 {
		goto c
	}
	eJ = *D(p.Add(a, v(u(l1))+192))
	eK = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(eJ, eK) != 0 {
		goto c
	}
	eL = *D(p.Add(a, v(u(l1))+200))
	eM = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(eL, eM) != 0 {
		f = 0
		goto d
	}
	eN = *D(p.Add(a, v(u(l1))+208))
	eO = *D(p.Add(a, v(u(l3))+208))
	f = base.F64_eq(eN, eO)
	goto d
K:
	ev = *D(p.Add(a, v(u(l1))+160))
	ew = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(ev, ew) != 0 {
		goto c
	}
	ex = *D(p.Add(a, v(u(l1))+168))
	ey = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(ex, ey) != 0 {
		f = 0
		goto d
	}
	ez = *D(p.Add(a, v(u(l1))+176))
	eA = *D(p.Add(a, v(u(l3))+176))
	ae = base.F64_eq(ez, eA)
	goto o
p:
	dU = m.G0
	bB = 16
	K = dU - bB
	m.G0 = K
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = c
	Fn40331(m, K+12)
	a = m.M
	m.G0 = K + bB
	goto f
b:
	dS = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dT = m.G0
	bA = 16
	H = dT - bA
	m.G0 = H
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4))) = c
	Fn40331(m, H+12)
	a = m.M
	m.G0 = H + bA
	{
		m.ExcTag = u(dS)
		m.ExcVals[0] = v(en)
		m.ExcPending = 1
	}
	goto a
P:
	bS = P
	goto Q
q:
	if l != 0 {
		goto ad
	}
	ao = 0
t:
	if ao == 0 {
		goto ae
	}
	w = Fn41819(m, b+80, l)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 550991
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, w, b+8)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto af
	}
	goto i
R:
	ah = 4
	goto S
T:
	ai = ah | 8
	goto U
V:
	aj = ai | 16
	goto W
Z:
	eU = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(am))) = eU
	eV = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(t))) = eV
	cX = *I(p.Add(a, u(c)))
	eW = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(cX+r)), 0, 8))) = eW
	an = s
	goto r
ae:
	c3 = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(c3+-1) {
		goto g
	}
	x = *I(p.Add(a, v(u(b))+24))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 44, 4)))
	bn = m.T0[c5].(func(*base.Module, i) i)(m, x)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto ag
	}
	dh = *I(p.Add(a, v(u(l1))+228))
	switch dh + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
g:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if 1 < u(dm+-1) {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 44, 4)))
	bs = m.T0[do].(func(*base.Module, i) i)(m, A)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aj
	}
	dA = *I(p.Add(a, v(u(l3))+228))
	switch dA + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
h:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 44, 4)))
	dH = m.T0[dG].(func(*base.Module, i) i)(m, aH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	if base.F64_eq(S, d(0)) != 0 {
		goto am
	}
	b7 = base.F64_mul(R, base.F64_sqrt(base.F64_sub(d(1), S)))
an:
	*D(p.Add(a, v(u(b))+8)) = b7
	h = b + 80
	bx = b + 40
	aI = b + 8
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	if base.F64_le(a7, d(0)) != 0 {
		goto ao
	}
	aJ = 0
ap:
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	if base.F64_le(b8, d(0)) != 0 {
		goto aq
	}
	aK = aJ
ar:
	if base.F64_lt(a7, b8) != 0 {
		goto as
	}
	aL = aK
at:
	if aL != 0 {
		goto au
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a7
	ff = *D(p.Add(a, u(aI)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ff
	b9 = *D(p.Add(a, u(bx)))
	a8 = base.F64_mul(b9, b9)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = a8
	ca = *D(p.Add(a, u(aI)))
	a9 = base.F64_mul(ca, ca)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = a9
	cb = base.F64_sub(a8, a9)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = base.F64_div(cb, a9)
	*D(p.Add(a, v(u(h))+32)) = base.F64_div(cb, a8)
au:
	if aL != 0 {
		n = -45
		goto u
	}
	by = 0
	aM = dH
	aN = 16
	F = by
av:
	if aM == 0 {
		n = by
		goto u
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aO = dJ + aN
	bz = aO + -8
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	if base.F64_eq(cc, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aw
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	fg = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fh = *D(p.Add(a, base.MemoryEA(m, v(u(dK+F)), 0, 8)))
	Fn41827(m, b+80, cc, fg, fh, b+72, b+64, b+56)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	fi = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, u(bz))) = fi
	fj = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aO))) = fj
	dM = *I(p.Add(a, u(c)))
	fk = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(dM+F)), 0, 8))) = fk
aw:
	aM = aM + -1
	aN = aN + 24
	F = F + 8
	goto av
ad:
	if !(l <= 0) {
		ao = 1
		goto t
	}
	ao = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-l))%64)&876794552317460479 != 0)
	goto t
af:
	c0 = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	c1 = Fn8971(m, w+8)
	a = m.M
	c2 = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto b
ag:
	bo = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	if bo != 0 {
		m.ExcPending = 1
		goto b
	}
	bp = i(bK)
	m.G0 = b
	ap = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = 10891592
	*I(p.Add(a, u(ap))) = 1
	c7 = Fn9026(m, bp)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	if c9 != 1 {
		goto ax
	}
	da = Fn9042(m, bp)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 4, 4)))
	if aq != 0 {
		goto ay
	}
	ar = 0
v:
	if ar == 0 {
		goto az
	}
	Fn9045(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto b
az:
	Fn9043(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	goto g
ay:
	if !(aq <= 0) {
		ar = 1
		goto v
	}
	ar = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-aq))%64)&876794552317460479 != 0)
	goto v
aA:
	dd = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		{
			m.ExcTag = u(dd)
			m.ExcVals[0] = v(ek)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	av = bn
	aw = 16
	z = dk
aB:
	if av == 0 {
		goto g
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ax = dl + aw
	br = ax + -8
	T = *D(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	if base.F64_eq(T, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aC
	}
	e2 = *D(p.Add(a, v(u(l1))+176))
	e3 = *D(p.Add(a, v(u(l1))+160))
	bZ = *D(p.Add(a, v(u(l1))+192))
	a0 = *D(p.Add(a, v(u(l1))+208))
	b0 = *D(p.Add(a, v(u(l1))+200))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	b1 = *D(p.Add(a, v(u(l1))+184))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	e4 = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(ax))) = base.F64_add(base.F64_mul(a0, base.F64_sub(base.F64_add(base.F64_mul(b0, T), a1), base.F64_mul(b1, a2))), e4)
	*D(p.Add(a, u(br))) = base.F64_add(e3, base.F64_mul(a0, base.F64_add(base.F64_mul(bZ, a2), base.F64_sub(T, base.F64_mul(b0, a1)))))
	*D(p.Add(a, u(z))) = base.F64_add(e2, base.F64_mul(a0, base.F64_add(a2, base.F64_sub(base.F64_mul(a1, b1), base.F64_mul(bZ, T)))))
aC:
	av = av + -1
	aw = aw + 24
	z = z + 8
	goto aB
ah:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	as = bn
	at = 16
	y = di
aD:
	if as == 0 {
		goto g
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	au = dj + at
	bq = au + -8
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8)))
	if base.F64_eq(bY, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aE
	}
	eX = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bq))) = base.F64_add(bY, eX)
	eY = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	eZ = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(au))) = base.F64_add(eY, eZ)
	e0 = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	e1 = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(y))) = base.F64_add(e0, e1)
aE:
	as = as + -1
	at = at + 24
	y = y + 8
	goto aD
aj:
	bt = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	if bt != 0 {
		m.ExcPending = 1
		goto b
	}
	bu = i(bL)
	m.G0 = b
	ay = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 10891592
	*I(p.Add(a, u(ay))) = 2
	dq = Fn9026(m, bu)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if ds != 1 {
		goto aF
	}
	dt = Fn9042(m, bu)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 4, 4)))
	if az != 0 {
		goto aG
	}
	aA = 0
w:
	if aA == 0 {
		goto aH
	}
	Fn9045(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto b
aH:
	Fn9043(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	goto h
aG:
	if !(az <= 0) {
		aA = 1
		goto w
	}
	aA = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-az))%64)&876794552317460479 != 0)
	goto w
aI:
	dw = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dx = m.ExcPending
	if dx == 0 {
		{
			m.ExcTag = u(dw)
			m.ExcVals[0] = v(el)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aE = bs
	aF = 16
	E = dD
aJ:
	if aE == 0 {
		goto h
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aG = dE + aF
	bw = aG + -8
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	if base.F64_eq(b3, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aK
	}
	b4 = *D(p.Add(a, v(u(l3))+192))
	b5 = *D(p.Add(a, v(u(l3))+184))
	fa = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	fb = *D(p.Add(a, v(u(l3))+176))
	a3 = *D(p.Add(a, v(u(l3))+208))
	a4 = base.F64_div(base.F64_sub(fa, fb), a3)
	fc = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	fd = *D(p.Add(a, v(u(l3))+168))
	a5 = base.F64_div(base.F64_sub(fc, fd), a3)
	b6 = *D(p.Add(a, v(u(l3))+200))
	fe = *D(p.Add(a, v(u(l3))+160))
	a6 = base.F64_div(base.F64_sub(b3, fe), a3)
	*D(p.Add(a, u(aG))) = base.F64_add(base.F64_mul(b5, a4), base.F64_sub(a5, base.F64_mul(b6, a6)))
	*D(p.Add(a, u(bw))) = base.F64_sub(base.F64_add(base.F64_mul(b6, a5), a6), base.F64_mul(b4, a4))
	*D(p.Add(a, u(E))) = base.F64_add(a4, base.F64_sub(base.F64_mul(b4, a6), base.F64_mul(b5, a5)))
aK:
	aE = aE + -1
	aF = aF + 24
	E = E + 8
	goto aJ
ak:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aB = bs
	aC = 16
	C = dB
aL:
	if aB == 0 {
		goto h
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aD = dC + aC
	bv = aD + -8
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	if base.F64_eq(b2, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aM
	}
	e5 = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bv))) = base.F64_sub(b2, e5)
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	e7 = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(aD))) = base.F64_sub(e6, e7)
	e8 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	e9 = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(C))) = base.F64_sub(e8, e9)
aM:
	aB = aB + -1
	aC = aC + 24
	C = C + 8
	goto aL
am:
	b7 = R
	goto an
u:
	if n != 0 {
		goto aN
	}
	aP = 0
x:
	if aP == 0 {
		goto p
	}
	G = Fn41819(m, b+80, n)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 550991
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, G, b+8)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto aO
	}
	goto i
ao:
	aJ = 4
	goto ap
aq:
	aK = aJ | 8
	goto ar
as:
	aL = aK | 16
	goto at
aN:
	if !(n <= 0) {
		aP = 1
		goto x
	}
	aP = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-n))%64)&876794552317460479 != 0)
	goto x
aO:
	dP = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 10891920
	dQ = Fn8971(m, G+8)
	a = m.M
	dR = Fn8959(m, G)
	a = m.M
	{
		m.ExcTag = u(dP)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
	goto b
s:
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if dW != 1 {
		goto aP
	}
	N = Fn41819(m, b+80, -45)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 551272
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, N, b+24)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto aQ
	}
	goto i
aP:
	d2 = i(*B(p.Add(a, v(u(l3))+235)))
	if d2 != 0 {
		goto aR
	}
	aR = e
	aS = 16
aS:
	if aR == 0 {
		goto e
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aT = d3 + aS
	bC = aT + -8
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
	if base.F64_eq(fl, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto y
	}
	bD = aT + -16
	Fn41828(m, l2, l3, bD, bD)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto aT
	}
y:
	aR = aR + -1
	aS = aS + 24
	goto aS
aQ:
	dZ = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	d0 = Fn8971(m, N+8)
	a = m.M
	d1 = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(dZ)
		m.ExcVals[0] = v(eo)
		m.ExcPending = 1
	}
	goto a
aR:
	ef = i(*B(p.Add(a, v(u(l3))+232)))
	if ef != 1 {
		goto e
	}
	cf = *D(p.Add(a, v(u(l3))+144))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	O = 0
aU:
	if O == e {
		goto e
	}
	bG = eg + O*24
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 8)))
	if base.F64_eq(cg, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto z
	}
	U = cg
aV:
	if base.F64_lt(U, base.F64_add(cf, d(-3.141592653589793))) == 0 {
		goto aW
	}
	U = base.F64_add(U, d(6.283185307179586))
	goto aV
aT:
	bE = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	if bE != 0 {
		m.ExcPending = 1
		goto a
	}
	bF = i(bM)
	m.G0 = b
	aU = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4))) = 10891592
	*I(p.Add(a, u(aU))) = 3
	d5 = Fn9026(m, bF)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	if d7 != 1 {
		goto aX
	}
	d8 = Fn9042(m, bF)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 4, 4)))
	if u(aV+-33) < 2 {
		goto A
	}
	if u(aV+-1) < 4294967251 {
		goto aY
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-aV))%64)&876794552317460479 == 0 {
		goto A
	}
aY:
	Fn9045(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
A:
	bN = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = bN
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = bN
	Fn9043(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if e != 1 {
		goto y
	}
	goto e
aZ:
	eb = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ec = m.ExcPending
	if ec == 0 {
		{
			m.ExcTag = u(eb)
			m.ExcVals[0] = v(ep)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	O = O + 1
	goto aU
aW:
	V = U
a0:
	if base.F64_gt(V, base.F64_add(cf, d(3.141592653589793))) != 0 {
		V = base.F64_add(V, d(-6.283185307179586))
		goto a0
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bG+8)), 0, 8))) = V
	goto z
}
func Fn41808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ch, b, ci, cj, e, ck, cl, o, cm, cn, co, cp, cq, cr, W, X i
	var cs, Y, ba, bb, ct, bc, bd, Z, cu, cv, cw, cx, cy, aa, cz, cA i
	var cB, cC, cD, cE, q, ab, cF, cG, be, cH, ac, bf, cI, bg, k, ad i
	var bh, cJ, bi, f, ae, cK, cL, cM, cN, c, cO, bj, bk, af, cP, cQ i
	var cR, cS, g, bl, ag, ah, ai, aj, bm, ak, al, r, s, cT, t, am i
	var cU, cV, cW, cX, an, l, ao, w, cY, cZ, c0, c1, c2, c3, x, c4 i
	var c5, bn, c6, bo, bp, ap, c7, c8, c9, da, db, aq, ar, dc, dd, de i
	var df, dg, dh, di, as, at, y, dj, au, bq, dk, av, aw, z, dl, ax i
	var br, dm, A, dn, do, bs, dp, bt, bu, ay, dq, dr, ds, dt, du, az i
	var aA, dv, dw, dx, dy, dz, dA, dB, aB, aC, C, dC, aD, bv, dD, aE i
	var aF, E, dE, aG, bw, aH, dF, dG, dH, dI, h, bx, aI, aJ, aK, aL i
	var by, aM, aN, F, dJ, aO, bz, dK, dL, dM, n, aP, G, dN, dO, dP i
	var dQ, dR, dS, dT, bA, H, dU, bB, K, dV, L, aQ, dW, N, dX, dY i
	var dZ, d0, d1, d2, aR, aS, d3, aT, bC, bD, d4, bE, bF, aU, d5, d6 i
	var d7, d8, d9, aV, ea, eb, ec, ed, ee, ef, eg, O, bG i
	var eh, bH, ei, bI, aW, bJ, ej, bK, ek, bL, el, em, en, eo, bM, ep j
	var bN j
	var eq, bO, bP, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD d
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bQ, bR, eP, eQ, P d
	var Q, R, S, bS, aX, bT, eR, bU, aY, bV, aZ, bW, bX, eS, eT, eU d
	var eV, eW, bY, eX, eY, eZ, e0, e1, T, e2, e3, bZ, a0, b0, a1, b1 d
	var a2, e4, b2, e5, e6, e7, e8, e9, b3, b4, b5, fa, fb, a3, a4, fc d
	var fd, a5, b6, fe, a6, b7, a7, b8, ff, b9, a8, ca, a9, cb, cc, fg d
	var fh, fi, fj, fk, cd, ce, fl, cf, cg, U, V d
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cq, cu, c1, c2, c7, dq, dQ, dR, d0, d1, d5
	ch = m.G0
	b = ch - 128
	m.G0 = b
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 44, 4)))
	e = m.T0[cj].(func(*base.Module, i) i)(m, l4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if cl != 1 {
		goto B
	}
	o = Fn41819(m, b+80, -45)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 552111
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, o, b+24)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto C
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	cr = i(*B(p.Add(a, v(u(l1))+235)))
	if cr != 0 {
		goto k
	}
	W = e
	X = 16
D:
	if W == 0 {
		goto k
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Y = cs + X
	ba = Y + -8
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	if base.F64_eq(eq, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto l
	}
	bb = Y + -16
	Fn41847(m, l0, l1, bb, bb)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto E
	}
l:
	W = W + -1
	X = X + 24
	goto D
C:
	co = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	cp = Fn8971(m, o+8)
	a = m.M
	cq = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto a
e:
	m.G0 = b + 128
	return
k:
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(bO, d(0)) != 0 {
		goto m
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	q = cE + 8
	ab = e
F:
	if ab == 0 {
		goto m
	}
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_eq(bP, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto G
	}
	*D(p.Add(a, u(q))) = base.F64_add(bO, bP)
G:
	q = q + 24
	ab = ab + -1
	goto F
E:
	bc = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	if bc != 0 {
		m.ExcPending = 1
		goto a
	}
	bd = i(bH)
	m.G0 = b
	Z = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 10891612
	*I(p.Add(a, u(Z))) = 0
	cu = Fn9026(m, bd)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if cw != 1 {
		goto H
	}
	cx = Fn9042(m, bd)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	if u(aa+-33) < 2 {
		goto n
	}
	if u(aa+-1) < 4294967251 {
		goto I
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-aa))%64)&876794552317460479 == 0 {
		goto n
	}
I:
	Fn9045(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
n:
	bI = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = bI
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = bI
	Fn9043(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if e != 1 {
		goto l
	}
	goto e
J:
	cA = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cB = m.ExcPending
	if cB == 0 {
		{
			m.ExcTag = u(cA)
			m.ExcVals[0] = v(ei)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cF == 0 {
		goto f
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cG == 0 {
		goto f
	}
	be = *I(p.Add(a, v(u(l1))+228))
	cH = *I(p.Add(a, v(u(l3))+228))
	if be != cH {
		goto c
	}
	er = *D(p.Add(a, v(u(l1))+56))
	es = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(er, es) != 0 {
		goto c
	}
	et = *D(p.Add(a, v(u(l1))+48))
	eu = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(et, eu)), d(5e-11)) != 0 {
		goto c
	}
	switch be + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		f = 1
	}
d:
	ae = f
o:
	if ae != 0 {
		goto f
	}
	bQ = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bQ
	bR = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = bR
	eP = *D(p.Add(a, v(u(l1))+48))
	eQ = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 44, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	c = Fn40313(m, b+28, cM, b+80)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l1))+228))
	if bj != 3 {
		P = bQ
		Q = eP
		goto N
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	P = d(6.378137e+06)
	Q = d(0.00669437999014133)
N:
	bk = *I(p.Add(a, v(u(l3))+228))
	if bk != 3 {
		R = bR
		S = eQ
		goto O
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	R = d(6.378137e+06)
	S = d(0.00669437999014133)
O:
	if base.F64_ne(Q, S) != 0 {
		goto j
	}
	if u(bk+-1) < 2 {
		goto j
	}
	if u(bj+-1) < 2 {
		goto j
	}
	if base.F64_eq(P, R) != 0 {
		goto p
	}
j:
	af = *I(p.Add(a, v(u(b))+24))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 44, 4)))
	cR = m.T0[cQ].(func(*base.Module, i) i)(m, af)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	if base.F64_eq(Q, d(0)) != 0 {
		goto P
	}
	bS = base.F64_mul(P, base.F64_sqrt(base.F64_sub(d(1), Q)))
Q:
	*D(p.Add(a, v(u(b))+8)) = bS
	g = b + 80
	bl = b + 48
	ag = b + 8
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	if base.F64_le(aX, d(0)) != 0 {
		goto R
	}
	ah = 0
S:
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	if base.F64_le(bT, d(0)) != 0 {
		goto T
	}
	ai = ah
U:
	if base.F64_lt(aX, bT) != 0 {
		goto V
	}
	aj = ai
W:
	if aj != 0 {
		goto X
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aX
	eR = *D(p.Add(a, u(ag)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = eR
	bU = *D(p.Add(a, u(bl)))
	aY = base.F64_mul(bU, bU)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aY
	bV = *D(p.Add(a, u(ag)))
	aZ = base.F64_mul(bV, bV)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = aZ
	bW = base.F64_sub(aY, aZ)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = base.F64_div(bW, aZ)
	*D(p.Add(a, v(u(g))+32)) = base.F64_div(bW, aY)
X:
	if aj != 0 {
		l = -45
		goto q
	}
	bm = 0
	ak = cR
	al = 16
	r = bm
	s = bm
Y:
	if ak == 0 {
		l = s
		goto q
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	t = cT + al
	am = t + -8
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	if base.F64_eq(bX, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		an = s
		goto r
	}
	aW = 0
	*J(p.Add(a, v(u(b))+72)) = aW
	*J(p.Add(a, v(u(b))+64)) = aW
	*J(p.Add(a, v(u(b))+56)) = aW
	eS = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	eT = *D(p.Add(a, base.MemoryEA(m, v(u(cU+r)), 0, 8)))
	cV = Fn41825(m, b+80, bX, eS, eT, b+72, b+64, b+56)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if cV == 0 {
		goto Z
	}
	bJ = 9218868437227405312
	*J(p.Add(a, u(t))) = bJ
	*J(p.Add(a, u(am))) = bJ
	an = -14
r:
	ak = ak + -1
	al = al + 24
	r = r + 8
	s = an
	goto Y
f:
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(cd, d(0)) != 0 {
		goto s
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	L = dV + 8
	aQ = e
aa:
	if aQ == 0 {
		goto s
	}
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if base.F64_eq(ce, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ab
	}
	*D(p.Add(a, u(L))) = base.F64_sub(ce, cd)
ab:
	L = L + 24
	aQ = aQ + -1
	goto aa
c:
	ae = 0
	goto o
M:
	ac = *I(p.Add(a, v(u(l1))+220))
	bf = *I(p.Add(a, v(u(l1))+216))
	cI = *I(p.Add(a, v(u(l3))+220))
	bg = *I(p.Add(a, v(u(l3))+216))
	if ac-bf != cI-bg {
		f = 0
		goto d
	}
	k = bf
	ad = bg
ac:
	bh = base.B2i32(k == ac)
	if k == ac {
		f = bh
		goto d
	}
	cJ = Fn41846(m, k, ad)
	a = m.M
	if cJ == 0 {
		f = bh
		goto d
	}
	bi = 12
	k = k + bi
	ad = ad + bi
	goto ac
L:
	eB = *D(p.Add(a, v(u(l1))+160))
	eC = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eB, eC) != 0 {
		goto c
	}
	eD = *D(p.Add(a, v(u(l1))+168))
	eE = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eD, eE) != 0 {
		goto c
	}
	eF = *D(p.Add(a, v(u(l1))+176))
	eG = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(eF, eG) != 0 {
		goto c
	}
	eH = *D(p.Add(a, v(u(l1))+184))
	eI = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(eH, eI) != 0 {
		goto c
	}
	eJ = *D(p.Add(a, v(u(l1))+192))
	eK = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(eJ, eK) != 0 {
		goto c
	}
	eL = *D(p.Add(a, v(u(l1))+200))
	eM = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(eL, eM) != 0 {
		f = 0
		goto d
	}
	eN = *D(p.Add(a, v(u(l1))+208))
	eO = *D(p.Add(a, v(u(l3))+208))
	f = base.F64_eq(eN, eO)
	goto d
K:
	ev = *D(p.Add(a, v(u(l1))+160))
	ew = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(ev, ew) != 0 {
		goto c
	}
	ex = *D(p.Add(a, v(u(l1))+168))
	ey = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(ex, ey) != 0 {
		f = 0
		goto d
	}
	ez = *D(p.Add(a, v(u(l1))+176))
	eA = *D(p.Add(a, v(u(l3))+176))
	ae = base.F64_eq(ez, eA)
	goto o
p:
	dU = m.G0
	bB = 16
	K = dU - bB
	m.G0 = K
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = c
	Fn40331(m, K+12)
	a = m.M
	m.G0 = K + bB
	goto f
b:
	dS = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dT = m.G0
	bA = 16
	H = dT - bA
	m.G0 = H
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4))) = c
	Fn40331(m, H+12)
	a = m.M
	m.G0 = H + bA
	{
		m.ExcTag = u(dS)
		m.ExcVals[0] = v(en)
		m.ExcPending = 1
	}
	goto a
P:
	bS = P
	goto Q
q:
	if l != 0 {
		goto ad
	}
	ao = 0
t:
	if ao == 0 {
		goto ae
	}
	w = Fn41819(m, b+80, l)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 551829
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, w, b+8)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto af
	}
	goto i
R:
	ah = 4
	goto S
T:
	ai = ah | 8
	goto U
V:
	aj = ai | 16
	goto W
Z:
	eU = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(am))) = eU
	eV = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(t))) = eV
	cX = *I(p.Add(a, u(c)))
	eW = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(cX+r)), 0, 8))) = eW
	an = s
	goto r
ae:
	c3 = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(c3+-1) {
		goto g
	}
	x = *I(p.Add(a, v(u(b))+24))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 44, 4)))
	bn = m.T0[c5].(func(*base.Module, i) i)(m, x)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto ag
	}
	dh = *I(p.Add(a, v(u(l1))+228))
	switch dh + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
g:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if 1 < u(dm+-1) {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 44, 4)))
	bs = m.T0[do].(func(*base.Module, i) i)(m, A)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aj
	}
	dA = *I(p.Add(a, v(u(l3))+228))
	switch dA + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
h:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 44, 4)))
	dH = m.T0[dG].(func(*base.Module, i) i)(m, aH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	if base.F64_eq(S, d(0)) != 0 {
		goto am
	}
	b7 = base.F64_mul(R, base.F64_sqrt(base.F64_sub(d(1), S)))
an:
	*D(p.Add(a, v(u(b))+8)) = b7
	h = b + 80
	bx = b + 40
	aI = b + 8
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	if base.F64_le(a7, d(0)) != 0 {
		goto ao
	}
	aJ = 0
ap:
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	if base.F64_le(b8, d(0)) != 0 {
		goto aq
	}
	aK = aJ
ar:
	if base.F64_lt(a7, b8) != 0 {
		goto as
	}
	aL = aK
at:
	if aL != 0 {
		goto au
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a7
	ff = *D(p.Add(a, u(aI)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ff
	b9 = *D(p.Add(a, u(bx)))
	a8 = base.F64_mul(b9, b9)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = a8
	ca = *D(p.Add(a, u(aI)))
	a9 = base.F64_mul(ca, ca)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = a9
	cb = base.F64_sub(a8, a9)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = base.F64_div(cb, a9)
	*D(p.Add(a, v(u(h))+32)) = base.F64_div(cb, a8)
au:
	if aL != 0 {
		n = -45
		goto u
	}
	by = 0
	aM = dH
	aN = 16
	F = by
av:
	if aM == 0 {
		n = by
		goto u
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aO = dJ + aN
	bz = aO + -8
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	if base.F64_eq(cc, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aw
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	fg = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fh = *D(p.Add(a, base.MemoryEA(m, v(u(dK+F)), 0, 8)))
	Fn41827(m, b+80, cc, fg, fh, b+72, b+64, b+56)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	fi = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, u(bz))) = fi
	fj = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aO))) = fj
	dM = *I(p.Add(a, u(c)))
	fk = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(dM+F)), 0, 8))) = fk
aw:
	aM = aM + -1
	aN = aN + 24
	F = F + 8
	goto av
ad:
	if !(l <= 0) {
		ao = 1
		goto t
	}
	ao = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-l))%64)&876794552317460479 != 0)
	goto t
af:
	c0 = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	c1 = Fn8971(m, w+8)
	a = m.M
	c2 = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto b
ag:
	bo = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	if bo != 0 {
		m.ExcPending = 1
		goto b
	}
	bp = i(bK)
	m.G0 = b
	ap = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = 10891612
	*I(p.Add(a, u(ap))) = 1
	c7 = Fn9026(m, bp)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	if c9 != 1 {
		goto ax
	}
	da = Fn9042(m, bp)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 4, 4)))
	if aq != 0 {
		goto ay
	}
	ar = 0
v:
	if ar == 0 {
		goto az
	}
	Fn9045(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto b
az:
	Fn9043(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	goto g
ay:
	if !(aq <= 0) {
		ar = 1
		goto v
	}
	ar = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-aq))%64)&876794552317460479 != 0)
	goto v
aA:
	dd = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		{
			m.ExcTag = u(dd)
			m.ExcVals[0] = v(ek)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	av = bn
	aw = 16
	z = dk
aB:
	if av == 0 {
		goto g
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ax = dl + aw
	br = ax + -8
	T = *D(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	if base.F64_eq(T, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aC
	}
	e2 = *D(p.Add(a, v(u(l1))+176))
	e3 = *D(p.Add(a, v(u(l1))+160))
	bZ = *D(p.Add(a, v(u(l1))+192))
	a0 = *D(p.Add(a, v(u(l1))+208))
	b0 = *D(p.Add(a, v(u(l1))+200))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	b1 = *D(p.Add(a, v(u(l1))+184))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	e4 = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(ax))) = base.F64_add(base.F64_mul(a0, base.F64_sub(base.F64_add(base.F64_mul(b0, T), a1), base.F64_mul(b1, a2))), e4)
	*D(p.Add(a, u(br))) = base.F64_add(e3, base.F64_mul(a0, base.F64_add(base.F64_mul(bZ, a2), base.F64_sub(T, base.F64_mul(b0, a1)))))
	*D(p.Add(a, u(z))) = base.F64_add(e2, base.F64_mul(a0, base.F64_add(a2, base.F64_sub(base.F64_mul(a1, b1), base.F64_mul(bZ, T)))))
aC:
	av = av + -1
	aw = aw + 24
	z = z + 8
	goto aB
ah:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	as = bn
	at = 16
	y = di
aD:
	if as == 0 {
		goto g
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	au = dj + at
	bq = au + -8
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8)))
	if base.F64_eq(bY, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aE
	}
	eX = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bq))) = base.F64_add(bY, eX)
	eY = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	eZ = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(au))) = base.F64_add(eY, eZ)
	e0 = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	e1 = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(y))) = base.F64_add(e0, e1)
aE:
	as = as + -1
	at = at + 24
	y = y + 8
	goto aD
aj:
	bt = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	if bt != 0 {
		m.ExcPending = 1
		goto b
	}
	bu = i(bL)
	m.G0 = b
	ay = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 10891612
	*I(p.Add(a, u(ay))) = 2
	dq = Fn9026(m, bu)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if ds != 1 {
		goto aF
	}
	dt = Fn9042(m, bu)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 4, 4)))
	if az != 0 {
		goto aG
	}
	aA = 0
w:
	if aA == 0 {
		goto aH
	}
	Fn9045(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto b
aH:
	Fn9043(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	goto h
aG:
	if !(az <= 0) {
		aA = 1
		goto w
	}
	aA = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-az))%64)&876794552317460479 != 0)
	goto w
aI:
	dw = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dx = m.ExcPending
	if dx == 0 {
		{
			m.ExcTag = u(dw)
			m.ExcVals[0] = v(el)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aE = bs
	aF = 16
	E = dD
aJ:
	if aE == 0 {
		goto h
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aG = dE + aF
	bw = aG + -8
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	if base.F64_eq(b3, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aK
	}
	b4 = *D(p.Add(a, v(u(l3))+192))
	b5 = *D(p.Add(a, v(u(l3))+184))
	fa = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	fb = *D(p.Add(a, v(u(l3))+176))
	a3 = *D(p.Add(a, v(u(l3))+208))
	a4 = base.F64_div(base.F64_sub(fa, fb), a3)
	fc = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	fd = *D(p.Add(a, v(u(l3))+168))
	a5 = base.F64_div(base.F64_sub(fc, fd), a3)
	b6 = *D(p.Add(a, v(u(l3))+200))
	fe = *D(p.Add(a, v(u(l3))+160))
	a6 = base.F64_div(base.F64_sub(b3, fe), a3)
	*D(p.Add(a, u(aG))) = base.F64_add(base.F64_mul(b5, a4), base.F64_sub(a5, base.F64_mul(b6, a6)))
	*D(p.Add(a, u(bw))) = base.F64_sub(base.F64_add(base.F64_mul(b6, a5), a6), base.F64_mul(b4, a4))
	*D(p.Add(a, u(E))) = base.F64_add(a4, base.F64_sub(base.F64_mul(b4, a6), base.F64_mul(b5, a5)))
aK:
	aE = aE + -1
	aF = aF + 24
	E = E + 8
	goto aJ
ak:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aB = bs
	aC = 16
	C = dB
aL:
	if aB == 0 {
		goto h
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aD = dC + aC
	bv = aD + -8
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	if base.F64_eq(b2, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aM
	}
	e5 = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bv))) = base.F64_sub(b2, e5)
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	e7 = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(aD))) = base.F64_sub(e6, e7)
	e8 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	e9 = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(C))) = base.F64_sub(e8, e9)
aM:
	aB = aB + -1
	aC = aC + 24
	C = C + 8
	goto aL
am:
	b7 = R
	goto an
u:
	if n != 0 {
		goto aN
	}
	aP = 0
x:
	if aP == 0 {
		goto p
	}
	G = Fn41819(m, b+80, n)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 551829
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, G, b+8)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto aO
	}
	goto i
ao:
	aJ = 4
	goto ap
aq:
	aK = aJ | 8
	goto ar
as:
	aL = aK | 16
	goto at
aN:
	if !(n <= 0) {
		aP = 1
		goto x
	}
	aP = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-n))%64)&876794552317460479 != 0)
	goto x
aO:
	dP = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 10891920
	dQ = Fn8971(m, G+8)
	a = m.M
	dR = Fn8959(m, G)
	a = m.M
	{
		m.ExcTag = u(dP)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
	goto b
s:
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if dW != 1 {
		goto aP
	}
	N = Fn41819(m, b+80, -45)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 552111
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, N, b+24)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto aQ
	}
	goto i
aP:
	d2 = i(*B(p.Add(a, v(u(l3))+235)))
	if d2 != 0 {
		goto aR
	}
	aR = e
	aS = 16
aS:
	if aR == 0 {
		goto e
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aT = d3 + aS
	bC = aT + -8
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
	if base.F64_eq(fl, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto y
	}
	bD = aT + -16
	Fn41848(m, l2, l3, bD, bD)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto aT
	}
y:
	aR = aR + -1
	aS = aS + 24
	goto aS
aQ:
	dZ = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	d0 = Fn8971(m, N+8)
	a = m.M
	d1 = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(dZ)
		m.ExcVals[0] = v(eo)
		m.ExcPending = 1
	}
	goto a
aR:
	ef = i(*B(p.Add(a, v(u(l3))+232)))
	if ef != 1 {
		goto e
	}
	cf = *D(p.Add(a, v(u(l3))+144))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	O = 0
aU:
	if O == e {
		goto e
	}
	bG = eg + O*24
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 8)))
	if base.F64_eq(cg, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto z
	}
	U = cg
aV:
	if base.F64_lt(U, base.F64_add(cf, d(-3.141592653589793))) == 0 {
		goto aW
	}
	U = base.F64_add(U, d(6.283185307179586))
	goto aV
aT:
	bE = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	if bE != 0 {
		m.ExcPending = 1
		goto a
	}
	bF = i(bM)
	m.G0 = b
	aU = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4))) = 10891612
	*I(p.Add(a, u(aU))) = 3
	d5 = Fn9026(m, bF)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	if d7 != 1 {
		goto aX
	}
	d8 = Fn9042(m, bF)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 4, 4)))
	if u(aV+-33) < 2 {
		goto A
	}
	if u(aV+-1) < 4294967251 {
		goto aY
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-aV))%64)&876794552317460479 == 0 {
		goto A
	}
aY:
	Fn9045(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
A:
	bN = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = bN
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = bN
	Fn9043(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if e != 1 {
		goto y
	}
	goto e
aZ:
	eb = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ec = m.ExcPending
	if ec == 0 {
		{
			m.ExcTag = u(eb)
			m.ExcVals[0] = v(ep)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	O = O + 1
	goto aU
aW:
	V = U
a0:
	if base.F64_gt(V, base.F64_add(cf, d(3.141592653589793))) != 0 {
		V = base.F64_add(V, d(-6.283185307179586))
		goto a0
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bG+8)), 0, 8))) = V
	goto z
}
func Fn41849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, b, cv, cw, e, cx, bf, cy, s, cz, cA, cB, cC, cD, cE, t i
	var ab, ac, cF, ad, bg, bh, cG, bi, bj, ae, cH, cI, cJ, cK, cL, af i
	var cM, cN, cO, cP, cQ, bk, bl, bm, g, cR, w, ag, cS, cT, bn, cU i
	var ah, bo, cV, bp, q, ai, bq, cW, br, f, aj, cX, cY, cZ, c0, c i
	var c1, bs, bt, ak, c2, c3, c4, c5, h, bu, al, am, an, ao, bv, ap i
	var aq, x, y, c6, z, ar, c7, c8, c9, da, as, k, at, A, db, dc i
	var dd, de, df, dg, C, dh, di, bw, dj, bx, by, au, dk, dl, dm, dn i
	var do, av, aw, dp, dq, dr, ds, dt, du, dv, ax, ay, E, dw, az, bz i
	var dx, aA, aB, F, dy, aC, bA, dz, G, dA, dB, bB, dC, bC, bD, aD i
	var dD, dE, dF, dG, dH, aE, aF, dI, dJ, dK, dL, dM, dN, dO, aG, aH i
	var H, dP, aI, bE, dQ, aJ, aK, K, dR, aL, bF, aM, dS, dT, dU, dV i
	var l, bG, aN, aO, aP, aQ, bH, aR, aS, L, dW, aT, bI, dX, dY, dZ i
	var n, aU, N, d0, d1, d2, d3, d4, d5, d6, bJ, O, bK, d7, bL, P i
	var o, d8, Q, aV, d9, R, ea, eb, ec, ed, ee, ef, S, aW, aX, eg i
	var aY, bM, bN, eh, bO, bP, aZ, ei, ej, ek, el, em, a0, en, eo, ep i
	var eq, er, bQ, bR, bS, es, et, T, bT, r i
	var eu, bU, ev, bV, a1, bW, ew, bX, ex, bY, ey, ez, eA, eB, bZ, eC j
	var b0 j
	var eD, b1, b2, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ d
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, b3, b4, e2, e3, U d
	var V, W, X, b5, a2, b6, e4, b7, a3, b8, a4, b9, ca, e5, e6, e7 d
	var e8, e9, cb, fa, fb, fc, fd, fe, Y, ff, fg, cc, a5, cd, a6, ce d
	var a7, fh, cf, fi, fj, fk, fl, fm, cg, ch, ci, fn, fo, a8, a9, fp d
	var fq, ba, cj, fr, bb, ck, bc, cl, fs, cm, bd, cn, be, co, cp, ft d
	var fu, fv, fw, fx, cq, cr, fy, cs, ct, Z, aa d
	_, _, _, _, _, _, _, _, _, _, _, _ = cC, cD, cH, de, df, dk, dD, d3, d4, ed, ee, ei
	cu = m.G0
	b = cu - 128
	m.G0 = b
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 44, 4)))
	e = m.T0[cw].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bf = 1
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if cy != bf {
		goto z
	}
	s = Fn41819(m, b+80, -45)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 552950
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, s, b+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto A
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
z:
	cE = i(*B(p.Add(a, v(u(l1))+235)))
	if cE != 0 {
		g = bf
		goto k
	}
	t = 1
	ab = e
	ac = 16
B:
	if ab == 0 {
		g = t
		goto k
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ad = cF + ac
	bg = ad + -8
	eD = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_eq(eD, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bm = t
		goto C
	}
	bh = ad + -16
	Fn41822(m, l0, l1, bh, bh)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto D
	}
	bl = t
E:
	bm = bl
C:
	t = bm
	ab = ab + -1
	ac = ac + 24
	goto B
A:
	cB = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	cC = Fn8971(m, s+8)
	a = m.M
	cD = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
e:
	m.G0 = b + 128
	return r & 1
k:
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(b1, d(0)) != 0 {
		goto l
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	w = cR + 8
	ag = e
F:
	if ag == 0 {
		goto l
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_eq(b2, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto G
	}
	*D(p.Add(a, u(w))) = base.F64_add(b1, b2)
G:
	w = w + 24
	ag = ag + -1
	goto F
D:
	bi = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	if bi != 0 {
		m.ExcPending = 1
		goto a
	}
	bj = i(bU)
	m.G0 = b
	ae = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10891372
	*I(p.Add(a, u(ae))) = 0
	cH = Fn9026(m, bj)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if cJ != 1 {
		goto H
	}
	cK = Fn9042(m, bj)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	if u(af+-33) < 2 {
		goto m
	}
	if u(af+-1) < 4294967251 {
		goto I
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-af))%64)&876794552317460479 == 0 {
		goto m
	}
I:
	Fn9045(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
m:
	bV = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = bV
	Fn9043(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bk = 0
	if e != 1 {
		bl = bk
		goto E
	}
	r = bk
	goto e
J:
	cN = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		{
			m.ExcTag = u(cN)
			m.ExcVals[0] = v(ev)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cS == 0 {
		o = g
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cT == 0 {
		o = g
		goto f
	}
	bn = *I(p.Add(a, v(u(l1))+228))
	cU = *I(p.Add(a, v(u(l3))+228))
	if bn != cU {
		goto c
	}
	eE = *D(p.Add(a, v(u(l1))+56))
	eF = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(eE, eF) != 0 {
		goto c
	}
	eG = *D(p.Add(a, v(u(l1))+48))
	eH = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(eG, eH)), d(5e-11)) != 0 {
		goto c
	}
	switch bn + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		f = 1
	}
d:
	aj = f
n:
	if aj != 0 {
		o = g
		goto f
	}
	b3 = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = b3
	b4 = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = b4
	e2 = *D(p.Add(a, v(u(l1))+48))
	e3 = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 44, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l4)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	c = Fn40313(m, b+28, cZ, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l1))+228))
	if bs != 3 {
		U = b3
		V = e2
		goto N
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	U = d(6.378137e+06)
	V = d(0.00669437999014133)
N:
	bt = *I(p.Add(a, v(u(l3))+228))
	if bt != 3 {
		W = b4
		X = e3
		goto O
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	W = d(6.378137e+06)
	X = d(0.00669437999014133)
O:
	if base.F64_ne(V, X) != 0 {
		goto j
	}
	if u(bt+-1) < 2 {
		goto j
	}
	if u(bs+-1) < 2 {
		goto j
	}
	if base.F64_eq(U, W) != 0 {
		bK = g
		goto o
	}
j:
	ak = *I(p.Add(a, v(u(b))+24))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 44, 4)))
	c4 = m.T0[c3].(func(*base.Module, i) i)(m, ak)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	if base.F64_eq(V, d(0)) != 0 {
		goto P
	}
	b5 = base.F64_mul(U, base.F64_sqrt(base.F64_sub(d(1), V)))
Q:
	*D(p.Add(a, v(u(b))+8)) = b5
	h = b + 80
	bu = b + 48
	al = b + 8
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	if base.F64_le(a2, d(0)) != 0 {
		goto R
	}
	am = 0
S:
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_le(b6, d(0)) != 0 {
		goto T
	}
	an = am
U:
	if base.F64_lt(a2, b6) != 0 {
		goto V
	}
	ao = an
W:
	if ao != 0 {
		goto X
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a2
	e4 = *D(p.Add(a, u(al)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = e4
	b7 = *D(p.Add(a, u(bu)))
	a3 = base.F64_mul(b7, b7)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = a3
	b8 = *D(p.Add(a, u(al)))
	a4 = base.F64_mul(b8, b8)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = a4
	b9 = base.F64_sub(a3, a4)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = base.F64_div(b9, a4)
	*D(p.Add(a, v(u(h))+32)) = base.F64_div(b9, a3)
X:
	if ao != 0 {
		k = -45
		goto p
	}
	bv = 0
	ap = c4
	aq = 16
	x = bv
	y = bv
Y:
	if ap == 0 {
		k = y
		goto p
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	z = c6 + aq
	ar = z + -8
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_eq(ca, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		as = y
		goto q
	}
	a1 = 0
	*J(p.Add(a, v(u(b))+72)) = a1
	*J(p.Add(a, v(u(b))+64)) = a1
	*J(p.Add(a, v(u(b))+56)) = a1
	e5 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(c7+x)), 0, 8)))
	c8 = Fn41825(m, b+80, ca, e5, e6, b+72, b+64, b+56)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 == 0 {
		goto Z
	}
	bW = 9218868437227405312
	*J(p.Add(a, u(z))) = bW
	*J(p.Add(a, u(ar))) = bW
	as = -14
q:
	ap = ap + -1
	aq = aq + 24
	x = x + 8
	y = as
	goto Y
f:
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(cq, d(0)) != 0 {
		goto r
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Q = d8 + 8
	aV = e
aa:
	if aV == 0 {
		goto r
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if base.F64_eq(cr, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ab
	}
	*D(p.Add(a, u(Q))) = base.F64_sub(cr, cq)
ab:
	Q = Q + 24
	aV = aV + -1
	goto aa
c:
	aj = 0
	goto n
M:
	ah = *I(p.Add(a, v(u(l1))+220))
	bo = *I(p.Add(a, v(u(l1))+216))
	cV = *I(p.Add(a, v(u(l3))+220))
	bp = *I(p.Add(a, v(u(l3))+216))
	if ah-bo != cV-bp {
		f = 0
		goto d
	}
	q = bo
	ai = bp
ac:
	bq = base.B2i32(q == ah)
	if q == ah {
		f = bq
		goto d
	}
	cW = Fn41846(m, q, ai)
	a = m.M
	if cW == 0 {
		f = bq
		goto d
	}
	br = 12
	q = q + br
	ai = ai + br
	goto ac
L:
	eO = *D(p.Add(a, v(u(l1))+160))
	eP = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eO, eP) != 0 {
		goto c
	}
	eQ = *D(p.Add(a, v(u(l1))+168))
	eR = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eQ, eR) != 0 {
		goto c
	}
	eS = *D(p.Add(a, v(u(l1))+176))
	eT = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(eS, eT) != 0 {
		goto c
	}
	eU = *D(p.Add(a, v(u(l1))+184))
	eV = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(eU, eV) != 0 {
		goto c
	}
	eW = *D(p.Add(a, v(u(l1))+192))
	eX = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(eW, eX) != 0 {
		goto c
	}
	eY = *D(p.Add(a, v(u(l1))+200))
	eZ = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(eY, eZ) != 0 {
		f = 0
		goto d
	}
	e0 = *D(p.Add(a, v(u(l1))+208))
	e1 = *D(p.Add(a, v(u(l3))+208))
	f = base.F64_eq(e0, e1)
	goto d
K:
	eI = *D(p.Add(a, v(u(l1))+160))
	eJ = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eI, eJ) != 0 {
		goto c
	}
	eK = *D(p.Add(a, v(u(l1))+168))
	eL = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eK, eL) != 0 {
		f = 0
		goto d
	}
	eM = *D(p.Add(a, v(u(l1))+176))
	eN = *D(p.Add(a, v(u(l3))+176))
	aj = base.F64_eq(eM, eN)
	goto n
o:
	d7 = m.G0
	bL = 16
	P = d7 - bL
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c
	Fn40331(m, P+12)
	a = m.M
	m.G0 = P + bL
	o = bK
	goto f
ad:
	bK = base.B2i32(n|k == 0) & g
	goto o
b:
	d5 = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d6 = m.G0
	bJ = 16
	O = d6 - bJ
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c
	Fn40331(m, O+12)
	a = m.M
	m.G0 = O + bJ
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
P:
	b5 = U
	goto Q
p:
	if k != 0 {
		goto ae
	}
	at = 0
s:
	if at == 0 {
		goto af
	}
	A = Fn41819(m, b+80, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 552669
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, A, b+8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto ag
	}
	goto i
R:
	am = 4
	goto S
T:
	an = am | 8
	goto U
V:
	ao = an | 16
	goto W
Z:
	e7 = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(ar))) = e7
	e8 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(z))) = e8
	da = *I(p.Add(a, u(c)))
	e9 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(da+x)), 0, 8))) = e9
	as = y
	goto q
af:
	dg = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(dg+-1) {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+24))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 44, 4)))
	bw = m.T0[di].(func(*base.Module, i) i)(m, C)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto ah
	}
	du = *I(p.Add(a, v(u(l1))+228))
	switch du + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
g:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if 1 < u(dz+-1) {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 44, 4)))
	bB = m.T0[dB].(func(*base.Module, i) i)(m, G)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto ak
	}
	dN = *I(p.Add(a, v(u(l3))+228))
	switch dN + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 44, 4)))
	dU = m.T0[dT].(func(*base.Module, i) i)(m, aM)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	if base.F64_eq(X, d(0)) != 0 {
		goto an
	}
	ck = base.F64_mul(W, base.F64_sqrt(base.F64_sub(d(1), X)))
ao:
	*D(p.Add(a, v(u(b))+8)) = ck
	l = b + 80
	bG = b + 40
	aN = b + 8
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	if base.F64_le(bc, d(0)) != 0 {
		goto ap
	}
	aO = 0
aq:
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if base.F64_le(cl, d(0)) != 0 {
		goto ar
	}
	aP = aO
as:
	if base.F64_lt(bc, cl) != 0 {
		goto at
	}
	aQ = aP
au:
	if aQ != 0 {
		goto av
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bc
	fs = *D(p.Add(a, u(aN)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = fs
	cm = *D(p.Add(a, u(bG)))
	bd = base.F64_mul(cm, cm)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bd
	cn = *D(p.Add(a, u(aN)))
	be = base.F64_mul(cn, cn)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = be
	co = base.F64_sub(bd, be)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8))) = base.F64_div(co, be)
	*D(p.Add(a, v(u(l))+32)) = base.F64_div(co, bd)
av:
	if aQ != 0 {
		n = -45
		goto t
	}
	bH = 0
	aR = dU
	aS = 16
	L = bH
aw:
	if aR == 0 {
		n = bH
		goto t
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aT = dW + aS
	bI = aT + -8
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	if base.F64_eq(cp, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	ft = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fu = *D(p.Add(a, base.MemoryEA(m, v(u(dX+L)), 0, 8)))
	Fn41827(m, b+80, cp, ft, fu, b+72, b+64, b+56)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	fv = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, u(bI))) = fv
	fw = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aT))) = fw
	dZ = *I(p.Add(a, u(c)))
	fx = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(dZ+L)), 0, 8))) = fx
ax:
	aR = aR + -1
	aS = aS + 24
	L = L + 8
	goto aw
ae:
	if !(k <= 0) {
		at = 1
		goto s
	}
	at = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-k))%64)&876794552317460479 != 0)
	goto s
ag:
	dd = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 10891920
	de = Fn8971(m, A+8)
	a = m.M
	df = Fn8959(m, A)
	a = m.M
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto b
ah:
	bx = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	if bx != 0 {
		m.ExcPending = 1
		goto b
	}
	by = i(bX)
	m.G0 = b
	au = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 10891372
	*I(p.Add(a, u(au))) = 1
	dk = Fn9026(m, by)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if dm != 1 {
		goto ay
	}
	dn = Fn9042(m, by)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	if av != 0 {
		goto az
	}
	aw = 0
u:
	if aw == 0 {
		goto aA
	}
	Fn9045(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
aA:
	Fn9043(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	goto g
az:
	if !(av <= 0) {
		aw = 1
		goto u
	}
	aw = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-av))%64)&876794552317460479 != 0)
	goto u
aB:
	dq = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dr = m.ExcPending
	if dr == 0 {
		{
			m.ExcTag = u(dq)
			m.ExcVals[0] = v(ex)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aA = bw
	aB = 16
	F = dx
aC:
	if aA == 0 {
		goto g
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aC = dy + aB
	bA = aC + -8
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	if base.F64_eq(Y, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aD
	}
	ff = *D(p.Add(a, v(u(l1))+176))
	fg = *D(p.Add(a, v(u(l1))+160))
	cc = *D(p.Add(a, v(u(l1))+192))
	a5 = *D(p.Add(a, v(u(l1))+208))
	cd = *D(p.Add(a, v(u(l1))+200))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	ce = *D(p.Add(a, v(u(l1))+184))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	fh = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(aC))) = base.F64_add(base.F64_mul(a5, base.F64_sub(base.F64_add(base.F64_mul(cd, Y), a6), base.F64_mul(ce, a7))), fh)
	*D(p.Add(a, u(bA))) = base.F64_add(fg, base.F64_mul(a5, base.F64_add(base.F64_mul(cc, a7), base.F64_sub(Y, base.F64_mul(cd, a6)))))
	*D(p.Add(a, u(F))) = base.F64_add(ff, base.F64_mul(a5, base.F64_add(a7, base.F64_sub(base.F64_mul(a6, ce), base.F64_mul(cc, Y)))))
aD:
	aA = aA + -1
	aB = aB + 24
	F = F + 8
	goto aC
ai:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = bw
	ay = 16
	E = dv
aE:
	if ax == 0 {
		goto g
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	az = dw + ay
	bz = az + -8
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	if base.F64_eq(cb, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aF
	}
	fa = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bz))) = base.F64_add(cb, fa)
	fb = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	fc = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(az))) = base.F64_add(fb, fc)
	fd = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	fe = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(E))) = base.F64_add(fd, fe)
aF:
	ax = ax + -1
	ay = ay + 24
	E = E + 8
	goto aE
ak:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	if bC != 0 {
		m.ExcPending = 1
		goto b
	}
	bD = i(bY)
	m.G0 = b
	aD = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 10891372
	*I(p.Add(a, u(aD))) = 2
	dD = Fn9026(m, bD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if dF != 1 {
		goto aG
	}
	dG = Fn9042(m, bD)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	if aE != 0 {
		goto aH
	}
	aF = 0
v:
	if aF == 0 {
		goto aI
	}
	Fn9045(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto b
aI:
	Fn9043(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	goto h
aH:
	if !(aE <= 0) {
		aF = 1
		goto v
	}
	aF = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-aE))%64)&876794552317460479 != 0)
	goto v
aJ:
	dJ = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dK = m.ExcPending
	if dK == 0 {
		{
			m.ExcTag = u(dJ)
			m.ExcVals[0] = v(ey)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aJ = bB
	aK = 16
	K = dQ
aK:
	if aJ == 0 {
		goto h
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aL = dR + aK
	bF = aL + -8
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	if base.F64_eq(cg, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aL
	}
	ch = *D(p.Add(a, v(u(l3))+192))
	ci = *D(p.Add(a, v(u(l3))+184))
	fn = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	fo = *D(p.Add(a, v(u(l3))+176))
	a8 = *D(p.Add(a, v(u(l3))+208))
	a9 = base.F64_div(base.F64_sub(fn, fo), a8)
	fp = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	fq = *D(p.Add(a, v(u(l3))+168))
	ba = base.F64_div(base.F64_sub(fp, fq), a8)
	cj = *D(p.Add(a, v(u(l3))+200))
	fr = *D(p.Add(a, v(u(l3))+160))
	bb = base.F64_div(base.F64_sub(cg, fr), a8)
	*D(p.Add(a, u(aL))) = base.F64_add(base.F64_mul(ci, a9), base.F64_sub(ba, base.F64_mul(cj, bb)))
	*D(p.Add(a, u(bF))) = base.F64_sub(base.F64_add(base.F64_mul(cj, ba), bb), base.F64_mul(ch, a9))
	*D(p.Add(a, u(K))) = base.F64_add(a9, base.F64_sub(base.F64_mul(ch, bb), base.F64_mul(ci, ba)))
aL:
	aJ = aJ + -1
	aK = aK + 24
	K = K + 8
	goto aK
al:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aG = bB
	aH = 16
	H = dO
aM:
	if aG == 0 {
		goto h
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aI = dP + aH
	bE = aI + -8
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	if base.F64_eq(cf, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aN
	}
	fi = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bE))) = base.F64_sub(cf, fi)
	fj = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	fk = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(aI))) = base.F64_sub(fj, fk)
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	fm = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(H))) = base.F64_sub(fl, fm)
aN:
	aG = aG + -1
	aH = aH + 24
	H = H + 8
	goto aM
an:
	ck = W
	goto ao
t:
	if n != 0 {
		goto aO
	}
	aU = 0
w:
	if aU == 0 {
		goto ad
	}
	N = Fn41819(m, b+80, n)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 552669
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, N, b+8)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto aP
	}
	goto i
ap:
	aO = 4
	goto aq
ar:
	aP = aO | 8
	goto as
at:
	aQ = aP | 16
	goto au
aO:
	if !(n <= 0) {
		aU = 1
		goto w
	}
	aU = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-n))%64)&876794552317460479 != 0)
	goto w
aP:
	d2 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	d3 = Fn8971(m, N+8)
	a = m.M
	d4 = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto b
r:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if d9 != 1 {
		goto aQ
	}
	R = Fn41819(m, b+80, -45)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 552950
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, R, b+24)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto aR
	}
	goto i
aQ:
	ef = i(*B(p.Add(a, v(u(l3))+235)))
	if ef != 0 {
		goto aS
	}
	S = o
	aW = e
	aX = 16
aT:
	if aW == 0 {
		r = S
		goto e
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aY = eg + aX
	bM = aY + -8
	fy = *D(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	if base.F64_eq(fy, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bS = S
		goto aU
	}
	bN = aY + -16
	Fn41828(m, l2, l3, bN, bN)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto aV
	}
	bR = S
aW:
	bS = bR
aU:
	S = bS
	aW = aW + -1
	aX = aX + 24
	goto aT
aR:
	ec = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 10891920
	ed = Fn8971(m, R+8)
	a = m.M
	ee = Fn8959(m, R)
	a = m.M
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
aS:
	es = i(*B(p.Add(a, v(u(l3))+232)))
	if es != 1 {
		r = o
		goto e
	}
	cs = *D(p.Add(a, v(u(l3))+144))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	T = 0
aX:
	if T == e {
		r = o
		goto e
	}
	bT = et + T*24
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 8)))
	if base.F64_eq(ct, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto x
	}
	Z = ct
aY:
	if base.F64_lt(Z, base.F64_add(cs, d(-3.141592653589793))) == 0 {
		goto aZ
	}
	Z = base.F64_add(Z, d(6.283185307179586))
	goto aY
aV:
	bO = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	if bO != 0 {
		m.ExcPending = 1
		goto a
	}
	bP = i(bZ)
	m.G0 = b
	aZ = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = 10891372
	*I(p.Add(a, u(aZ))) = 3
	ei = Fn9026(m, bP)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if ek != 1 {
		goto a0
	}
	el = Fn9042(m, bP)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	if u(a0+-33) < 2 {
		goto y
	}
	if u(a0+-1) < 4294967251 {
		goto a1
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-a0))%64)&876794552317460479 == 0 {
		goto y
	}
a1:
	Fn9045(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
y:
	b0 = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = b0
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = b0
	Fn9043(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bQ = 0
	if e != 1 {
		bR = bQ
		goto aW
	}
	r = bQ
	goto e
a2:
	eo = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ep = m.ExcPending
	if ep == 0 {
		{
			m.ExcTag = u(eo)
			m.ExcVals[0] = v(eC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = T + 1
	goto aX
aZ:
	aa = Z
a3:
	if base.F64_gt(aa, base.F64_add(cs, d(3.141592653589793))) != 0 {
		aa = base.F64_add(aa, d(-6.283185307179586))
		goto a3
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bT+8)), 0, 8))) = aa
	goto x
}
func Fn41850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, b, cv, cw, e, cx, bf, cy, s, cz, cA, cB, cC, cD, cE, t i
	var ab, ac, cF, ad, bg, bh, cG, bi, bj, ae, cH, cI, cJ, cK, cL, af i
	var cM, cN, cO, cP, cQ, bk, bl, bm, g, cR, w, ag, cS, cT, bn, cU i
	var ah, bo, cV, bp, q, ai, bq, cW, br, f, aj, cX, cY, cZ, c0, c i
	var c1, bs, bt, ak, c2, c3, c4, c5, h, bu, al, am, an, ao, bv, ap i
	var aq, x, y, c6, z, ar, c7, c8, c9, da, as, k, at, A, db, dc i
	var dd, de, df, dg, C, dh, di, bw, dj, bx, by, au, dk, dl, dm, dn i
	var do, av, aw, dp, dq, dr, ds, dt, du, dv, ax, ay, E, dw, az, bz i
	var dx, aA, aB, F, dy, aC, bA, dz, G, dA, dB, bB, dC, bC, bD, aD i
	var dD, dE, dF, dG, dH, aE, aF, dI, dJ, dK, dL, dM, dN, dO, aG, aH i
	var H, dP, aI, bE, dQ, aJ, aK, K, dR, aL, bF, aM, dS, dT, dU, dV i
	var l, bG, aN, aO, aP, aQ, bH, aR, aS, L, dW, aT, bI, dX, dY, dZ i
	var n, aU, N, d0, d1, d2, d3, d4, d5, d6, bJ, O, bK, d7, bL, P i
	var o, d8, Q, aV, d9, R, ea, eb, ec, ed, ee, ef, S, aW, aX, eg i
	var aY, bM, bN, eh, bO, bP, aZ, ei, ej, ek, el, em, a0, en, eo, ep i
	var eq, er, bQ, bR, bS, es, et, T, bT, r i
	var eu, bU, ev, bV, a1, bW, ew, bX, ex, bY, ey, ez, eA, eB, bZ, eC j
	var b0 j
	var eD, b1, b2, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ d
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, b3, b4, e2, e3, U d
	var V, W, X, b5, a2, b6, e4, b7, a3, b8, a4, b9, ca, e5, e6, e7 d
	var e8, e9, cb, fa, fb, fc, fd, fe, Y, ff, fg, cc, a5, cd, a6, ce d
	var a7, fh, cf, fi, fj, fk, fl, fm, cg, ch, ci, fn, fo, a8, a9, fp d
	var fq, ba, cj, fr, bb, ck, bc, cl, fs, cm, bd, cn, be, co, cp, ft d
	var fu, fv, fw, fx, cq, cr, fy, cs, ct, Z, aa d
	_, _, _, _, _, _, _, _, _, _, _, _ = cC, cD, cH, de, df, dk, dD, d3, d4, ed, ee, ei
	cu = m.G0
	b = cu - 128
	m.G0 = b
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 44, 4)))
	e = m.T0[cw].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bf = 1
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if cy != bf {
		goto z
	}
	s = Fn41819(m, b+80, -45)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 553789
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, s, b+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto A
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
z:
	cE = i(*B(p.Add(a, v(u(l1))+235)))
	if cE != 0 {
		g = bf
		goto k
	}
	t = 1
	ab = e
	ac = 16
B:
	if ab == 0 {
		g = t
		goto k
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ad = cF + ac
	bg = ad + -8
	eD = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_eq(eD, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bm = t
		goto C
	}
	bh = ad + -16
	Fn41847(m, l0, l1, bh, bh)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto D
	}
	bl = t
E:
	bm = bl
C:
	t = bm
	ab = ab + -1
	ac = ac + 24
	goto B
A:
	cB = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	cC = Fn8971(m, s+8)
	a = m.M
	cD = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
e:
	m.G0 = b + 128
	return r & 1
k:
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(b1, d(0)) != 0 {
		goto l
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	w = cR + 8
	ag = e
F:
	if ag == 0 {
		goto l
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_eq(b2, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto G
	}
	*D(p.Add(a, u(w))) = base.F64_add(b1, b2)
G:
	w = w + 24
	ag = ag + -1
	goto F
D:
	bi = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	if bi != 0 {
		m.ExcPending = 1
		goto a
	}
	bj = i(bU)
	m.G0 = b
	ae = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10891412
	*I(p.Add(a, u(ae))) = 0
	cH = Fn9026(m, bj)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if cJ != 1 {
		goto H
	}
	cK = Fn9042(m, bj)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	if u(af+-33) < 2 {
		goto m
	}
	if u(af+-1) < 4294967251 {
		goto I
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-af))%64)&876794552317460479 == 0 {
		goto m
	}
I:
	Fn9045(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
m:
	bV = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = bV
	Fn9043(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bk = 0
	if e != 1 {
		bl = bk
		goto E
	}
	r = bk
	goto e
J:
	cN = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		{
			m.ExcTag = u(cN)
			m.ExcVals[0] = v(ev)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cS == 0 {
		o = g
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cT == 0 {
		o = g
		goto f
	}
	bn = *I(p.Add(a, v(u(l1))+228))
	cU = *I(p.Add(a, v(u(l3))+228))
	if bn != cU {
		goto c
	}
	eE = *D(p.Add(a, v(u(l1))+56))
	eF = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(eE, eF) != 0 {
		goto c
	}
	eG = *D(p.Add(a, v(u(l1))+48))
	eH = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(eG, eH)), d(5e-11)) != 0 {
		goto c
	}
	switch bn + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		f = 1
	}
d:
	aj = f
n:
	if aj != 0 {
		o = g
		goto f
	}
	b3 = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = b3
	b4 = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = b4
	e2 = *D(p.Add(a, v(u(l1))+48))
	e3 = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 44, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l4)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	c = Fn40313(m, b+28, cZ, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l1))+228))
	if bs != 3 {
		U = b3
		V = e2
		goto N
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	U = d(6.378137e+06)
	V = d(0.00669437999014133)
N:
	bt = *I(p.Add(a, v(u(l3))+228))
	if bt != 3 {
		W = b4
		X = e3
		goto O
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	W = d(6.378137e+06)
	X = d(0.00669437999014133)
O:
	if base.F64_ne(V, X) != 0 {
		goto j
	}
	if u(bt+-1) < 2 {
		goto j
	}
	if u(bs+-1) < 2 {
		goto j
	}
	if base.F64_eq(U, W) != 0 {
		bK = g
		goto o
	}
j:
	ak = *I(p.Add(a, v(u(b))+24))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 44, 4)))
	c4 = m.T0[c3].(func(*base.Module, i) i)(m, ak)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	if base.F64_eq(V, d(0)) != 0 {
		goto P
	}
	b5 = base.F64_mul(U, base.F64_sqrt(base.F64_sub(d(1), V)))
Q:
	*D(p.Add(a, v(u(b))+8)) = b5
	h = b + 80
	bu = b + 48
	al = b + 8
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	if base.F64_le(a2, d(0)) != 0 {
		goto R
	}
	am = 0
S:
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_le(b6, d(0)) != 0 {
		goto T
	}
	an = am
U:
	if base.F64_lt(a2, b6) != 0 {
		goto V
	}
	ao = an
W:
	if ao != 0 {
		goto X
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a2
	e4 = *D(p.Add(a, u(al)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = e4
	b7 = *D(p.Add(a, u(bu)))
	a3 = base.F64_mul(b7, b7)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = a3
	b8 = *D(p.Add(a, u(al)))
	a4 = base.F64_mul(b8, b8)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = a4
	b9 = base.F64_sub(a3, a4)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = base.F64_div(b9, a4)
	*D(p.Add(a, v(u(h))+32)) = base.F64_div(b9, a3)
X:
	if ao != 0 {
		k = -45
		goto p
	}
	bv = 0
	ap = c4
	aq = 16
	x = bv
	y = bv
Y:
	if ap == 0 {
		k = y
		goto p
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	z = c6 + aq
	ar = z + -8
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_eq(ca, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		as = y
		goto q
	}
	a1 = 0
	*J(p.Add(a, v(u(b))+72)) = a1
	*J(p.Add(a, v(u(b))+64)) = a1
	*J(p.Add(a, v(u(b))+56)) = a1
	e5 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(c7+x)), 0, 8)))
	c8 = Fn41825(m, b+80, ca, e5, e6, b+72, b+64, b+56)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 == 0 {
		goto Z
	}
	bW = 9218868437227405312
	*J(p.Add(a, u(z))) = bW
	*J(p.Add(a, u(ar))) = bW
	as = -14
q:
	ap = ap + -1
	aq = aq + 24
	x = x + 8
	y = as
	goto Y
f:
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(cq, d(0)) != 0 {
		goto r
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Q = d8 + 8
	aV = e
aa:
	if aV == 0 {
		goto r
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if base.F64_eq(cr, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ab
	}
	*D(p.Add(a, u(Q))) = base.F64_sub(cr, cq)
ab:
	Q = Q + 24
	aV = aV + -1
	goto aa
c:
	aj = 0
	goto n
M:
	ah = *I(p.Add(a, v(u(l1))+220))
	bo = *I(p.Add(a, v(u(l1))+216))
	cV = *I(p.Add(a, v(u(l3))+220))
	bp = *I(p.Add(a, v(u(l3))+216))
	if ah-bo != cV-bp {
		f = 0
		goto d
	}
	q = bo
	ai = bp
ac:
	bq = base.B2i32(q == ah)
	if q == ah {
		f = bq
		goto d
	}
	cW = Fn41846(m, q, ai)
	a = m.M
	if cW == 0 {
		f = bq
		goto d
	}
	br = 12
	q = q + br
	ai = ai + br
	goto ac
L:
	eO = *D(p.Add(a, v(u(l1))+160))
	eP = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eO, eP) != 0 {
		goto c
	}
	eQ = *D(p.Add(a, v(u(l1))+168))
	eR = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eQ, eR) != 0 {
		goto c
	}
	eS = *D(p.Add(a, v(u(l1))+176))
	eT = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(eS, eT) != 0 {
		goto c
	}
	eU = *D(p.Add(a, v(u(l1))+184))
	eV = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(eU, eV) != 0 {
		goto c
	}
	eW = *D(p.Add(a, v(u(l1))+192))
	eX = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(eW, eX) != 0 {
		goto c
	}
	eY = *D(p.Add(a, v(u(l1))+200))
	eZ = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(eY, eZ) != 0 {
		f = 0
		goto d
	}
	e0 = *D(p.Add(a, v(u(l1))+208))
	e1 = *D(p.Add(a, v(u(l3))+208))
	f = base.F64_eq(e0, e1)
	goto d
K:
	eI = *D(p.Add(a, v(u(l1))+160))
	eJ = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eI, eJ) != 0 {
		goto c
	}
	eK = *D(p.Add(a, v(u(l1))+168))
	eL = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eK, eL) != 0 {
		f = 0
		goto d
	}
	eM = *D(p.Add(a, v(u(l1))+176))
	eN = *D(p.Add(a, v(u(l3))+176))
	aj = base.F64_eq(eM, eN)
	goto n
o:
	d7 = m.G0
	bL = 16
	P = d7 - bL
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c
	Fn40331(m, P+12)
	a = m.M
	m.G0 = P + bL
	o = bK
	goto f
ad:
	bK = base.B2i32(n|k == 0) & g
	goto o
b:
	d5 = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d6 = m.G0
	bJ = 16
	O = d6 - bJ
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c
	Fn40331(m, O+12)
	a = m.M
	m.G0 = O + bJ
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
P:
	b5 = U
	goto Q
p:
	if k != 0 {
		goto ae
	}
	at = 0
s:
	if at == 0 {
		goto af
	}
	A = Fn41819(m, b+80, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 553507
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, A, b+8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto ag
	}
	goto i
R:
	am = 4
	goto S
T:
	an = am | 8
	goto U
V:
	ao = an | 16
	goto W
Z:
	e7 = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(ar))) = e7
	e8 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(z))) = e8
	da = *I(p.Add(a, u(c)))
	e9 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(da+x)), 0, 8))) = e9
	as = y
	goto q
af:
	dg = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(dg+-1) {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+24))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 44, 4)))
	bw = m.T0[di].(func(*base.Module, i) i)(m, C)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto ah
	}
	du = *I(p.Add(a, v(u(l1))+228))
	switch du + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
g:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if 1 < u(dz+-1) {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 44, 4)))
	bB = m.T0[dB].(func(*base.Module, i) i)(m, G)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto ak
	}
	dN = *I(p.Add(a, v(u(l3))+228))
	switch dN + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 44, 4)))
	dU = m.T0[dT].(func(*base.Module, i) i)(m, aM)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	if base.F64_eq(X, d(0)) != 0 {
		goto an
	}
	ck = base.F64_mul(W, base.F64_sqrt(base.F64_sub(d(1), X)))
ao:
	*D(p.Add(a, v(u(b))+8)) = ck
	l = b + 80
	bG = b + 40
	aN = b + 8
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	if base.F64_le(bc, d(0)) != 0 {
		goto ap
	}
	aO = 0
aq:
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if base.F64_le(cl, d(0)) != 0 {
		goto ar
	}
	aP = aO
as:
	if base.F64_lt(bc, cl) != 0 {
		goto at
	}
	aQ = aP
au:
	if aQ != 0 {
		goto av
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bc
	fs = *D(p.Add(a, u(aN)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = fs
	cm = *D(p.Add(a, u(bG)))
	bd = base.F64_mul(cm, cm)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bd
	cn = *D(p.Add(a, u(aN)))
	be = base.F64_mul(cn, cn)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = be
	co = base.F64_sub(bd, be)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8))) = base.F64_div(co, be)
	*D(p.Add(a, v(u(l))+32)) = base.F64_div(co, bd)
av:
	if aQ != 0 {
		n = -45
		goto t
	}
	bH = 0
	aR = dU
	aS = 16
	L = bH
aw:
	if aR == 0 {
		n = bH
		goto t
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aT = dW + aS
	bI = aT + -8
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	if base.F64_eq(cp, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	ft = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fu = *D(p.Add(a, base.MemoryEA(m, v(u(dX+L)), 0, 8)))
	Fn41827(m, b+80, cp, ft, fu, b+72, b+64, b+56)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	fv = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, u(bI))) = fv
	fw = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aT))) = fw
	dZ = *I(p.Add(a, u(c)))
	fx = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(dZ+L)), 0, 8))) = fx
ax:
	aR = aR + -1
	aS = aS + 24
	L = L + 8
	goto aw
ae:
	if !(k <= 0) {
		at = 1
		goto s
	}
	at = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-k))%64)&876794552317460479 != 0)
	goto s
ag:
	dd = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 10891920
	de = Fn8971(m, A+8)
	a = m.M
	df = Fn8959(m, A)
	a = m.M
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto b
ah:
	bx = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	if bx != 0 {
		m.ExcPending = 1
		goto b
	}
	by = i(bX)
	m.G0 = b
	au = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 10891412
	*I(p.Add(a, u(au))) = 1
	dk = Fn9026(m, by)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if dm != 1 {
		goto ay
	}
	dn = Fn9042(m, by)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	if av != 0 {
		goto az
	}
	aw = 0
u:
	if aw == 0 {
		goto aA
	}
	Fn9045(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
aA:
	Fn9043(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	goto g
az:
	if !(av <= 0) {
		aw = 1
		goto u
	}
	aw = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-av))%64)&876794552317460479 != 0)
	goto u
aB:
	dq = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dr = m.ExcPending
	if dr == 0 {
		{
			m.ExcTag = u(dq)
			m.ExcVals[0] = v(ex)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aA = bw
	aB = 16
	F = dx
aC:
	if aA == 0 {
		goto g
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aC = dy + aB
	bA = aC + -8
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	if base.F64_eq(Y, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aD
	}
	ff = *D(p.Add(a, v(u(l1))+176))
	fg = *D(p.Add(a, v(u(l1))+160))
	cc = *D(p.Add(a, v(u(l1))+192))
	a5 = *D(p.Add(a, v(u(l1))+208))
	cd = *D(p.Add(a, v(u(l1))+200))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	ce = *D(p.Add(a, v(u(l1))+184))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	fh = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(aC))) = base.F64_add(base.F64_mul(a5, base.F64_sub(base.F64_add(base.F64_mul(cd, Y), a6), base.F64_mul(ce, a7))), fh)
	*D(p.Add(a, u(bA))) = base.F64_add(fg, base.F64_mul(a5, base.F64_add(base.F64_mul(cc, a7), base.F64_sub(Y, base.F64_mul(cd, a6)))))
	*D(p.Add(a, u(F))) = base.F64_add(ff, base.F64_mul(a5, base.F64_add(a7, base.F64_sub(base.F64_mul(a6, ce), base.F64_mul(cc, Y)))))
aD:
	aA = aA + -1
	aB = aB + 24
	F = F + 8
	goto aC
ai:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = bw
	ay = 16
	E = dv
aE:
	if ax == 0 {
		goto g
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	az = dw + ay
	bz = az + -8
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	if base.F64_eq(cb, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aF
	}
	fa = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bz))) = base.F64_add(cb, fa)
	fb = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	fc = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(az))) = base.F64_add(fb, fc)
	fd = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	fe = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(E))) = base.F64_add(fd, fe)
aF:
	ax = ax + -1
	ay = ay + 24
	E = E + 8
	goto aE
ak:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	if bC != 0 {
		m.ExcPending = 1
		goto b
	}
	bD = i(bY)
	m.G0 = b
	aD = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 10891412
	*I(p.Add(a, u(aD))) = 2
	dD = Fn9026(m, bD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if dF != 1 {
		goto aG
	}
	dG = Fn9042(m, bD)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	if aE != 0 {
		goto aH
	}
	aF = 0
v:
	if aF == 0 {
		goto aI
	}
	Fn9045(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto b
aI:
	Fn9043(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	goto h
aH:
	if !(aE <= 0) {
		aF = 1
		goto v
	}
	aF = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-aE))%64)&876794552317460479 != 0)
	goto v
aJ:
	dJ = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dK = m.ExcPending
	if dK == 0 {
		{
			m.ExcTag = u(dJ)
			m.ExcVals[0] = v(ey)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aJ = bB
	aK = 16
	K = dQ
aK:
	if aJ == 0 {
		goto h
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aL = dR + aK
	bF = aL + -8
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	if base.F64_eq(cg, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aL
	}
	ch = *D(p.Add(a, v(u(l3))+192))
	ci = *D(p.Add(a, v(u(l3))+184))
	fn = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	fo = *D(p.Add(a, v(u(l3))+176))
	a8 = *D(p.Add(a, v(u(l3))+208))
	a9 = base.F64_div(base.F64_sub(fn, fo), a8)
	fp = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	fq = *D(p.Add(a, v(u(l3))+168))
	ba = base.F64_div(base.F64_sub(fp, fq), a8)
	cj = *D(p.Add(a, v(u(l3))+200))
	fr = *D(p.Add(a, v(u(l3))+160))
	bb = base.F64_div(base.F64_sub(cg, fr), a8)
	*D(p.Add(a, u(aL))) = base.F64_add(base.F64_mul(ci, a9), base.F64_sub(ba, base.F64_mul(cj, bb)))
	*D(p.Add(a, u(bF))) = base.F64_sub(base.F64_add(base.F64_mul(cj, ba), bb), base.F64_mul(ch, a9))
	*D(p.Add(a, u(K))) = base.F64_add(a9, base.F64_sub(base.F64_mul(ch, bb), base.F64_mul(ci, ba)))
aL:
	aJ = aJ + -1
	aK = aK + 24
	K = K + 8
	goto aK
al:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aG = bB
	aH = 16
	H = dO
aM:
	if aG == 0 {
		goto h
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aI = dP + aH
	bE = aI + -8
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	if base.F64_eq(cf, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aN
	}
	fi = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bE))) = base.F64_sub(cf, fi)
	fj = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	fk = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(aI))) = base.F64_sub(fj, fk)
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	fm = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(H))) = base.F64_sub(fl, fm)
aN:
	aG = aG + -1
	aH = aH + 24
	H = H + 8
	goto aM
an:
	ck = W
	goto ao
t:
	if n != 0 {
		goto aO
	}
	aU = 0
w:
	if aU == 0 {
		goto ad
	}
	N = Fn41819(m, b+80, n)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 553507
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, N, b+8)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto aP
	}
	goto i
ap:
	aO = 4
	goto aq
ar:
	aP = aO | 8
	goto as
at:
	aQ = aP | 16
	goto au
aO:
	if !(n <= 0) {
		aU = 1
		goto w
	}
	aU = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-n))%64)&876794552317460479 != 0)
	goto w
aP:
	d2 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	d3 = Fn8971(m, N+8)
	a = m.M
	d4 = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto b
r:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if d9 != 1 {
		goto aQ
	}
	R = Fn41819(m, b+80, -45)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 553789
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, R, b+24)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto aR
	}
	goto i
aQ:
	ef = i(*B(p.Add(a, v(u(l3))+235)))
	if ef != 0 {
		goto aS
	}
	S = o
	aW = e
	aX = 16
aT:
	if aW == 0 {
		r = S
		goto e
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aY = eg + aX
	bM = aY + -8
	fy = *D(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	if base.F64_eq(fy, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bS = S
		goto aU
	}
	bN = aY + -16
	Fn41848(m, l2, l3, bN, bN)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto aV
	}
	bR = S
aW:
	bS = bR
aU:
	S = bS
	aW = aW + -1
	aX = aX + 24
	goto aT
aR:
	ec = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 10891920
	ed = Fn8971(m, R+8)
	a = m.M
	ee = Fn8959(m, R)
	a = m.M
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
aS:
	es = i(*B(p.Add(a, v(u(l3))+232)))
	if es != 1 {
		r = o
		goto e
	}
	cs = *D(p.Add(a, v(u(l3))+144))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	T = 0
aX:
	if T == e {
		r = o
		goto e
	}
	bT = et + T*24
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 8)))
	if base.F64_eq(ct, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto x
	}
	Z = ct
aY:
	if base.F64_lt(Z, base.F64_add(cs, d(-3.141592653589793))) == 0 {
		goto aZ
	}
	Z = base.F64_add(Z, d(6.283185307179586))
	goto aY
aV:
	bO = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	if bO != 0 {
		m.ExcPending = 1
		goto a
	}
	bP = i(bZ)
	m.G0 = b
	aZ = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = 10891412
	*I(p.Add(a, u(aZ))) = 3
	ei = Fn9026(m, bP)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if ek != 1 {
		goto a0
	}
	el = Fn9042(m, bP)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	if u(a0+-33) < 2 {
		goto y
	}
	if u(a0+-1) < 4294967251 {
		goto a1
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-a0))%64)&876794552317460479 == 0 {
		goto y
	}
a1:
	Fn9045(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
y:
	b0 = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = b0
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = b0
	Fn9043(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bQ = 0
	if e != 1 {
		bR = bQ
		goto aW
	}
	r = bQ
	goto e
a2:
	eo = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ep = m.ExcPending
	if ep == 0 {
		{
			m.ExcTag = u(eo)
			m.ExcVals[0] = v(eC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = T + 1
	goto aX
aZ:
	aa = Z
a3:
	if base.F64_gt(aa, base.F64_add(cs, d(3.141592653589793))) != 0 {
		aa = base.F64_add(aa, d(-6.283185307179586))
		goto a3
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bT+8)), 0, 8))) = aa
	goto x
}
func Fn41852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, b, cv, cw, e, cx, bf, cy, s, cz, cA, cB, cC, cD, cE, t i
	var ab, ac, cF, ad, bg, bh, cG, bi, bj, ae, cH, cI, cJ, cK, cL, af i
	var cM, cN, cO, cP, cQ, bk, bl, bm, g, cR, w, ag, cS, cT, bn, cU i
	var ah, bo, cV, bp, q, ai, bq, cW, br, f, aj, cX, cY, cZ, c0, c i
	var c1, bs, bt, ak, c2, c3, c4, c5, h, bu, al, am, an, ao, bv, ap i
	var aq, x, y, c6, z, ar, c7, c8, c9, da, as, k, at, A, db, dc i
	var dd, de, df, dg, C, dh, di, bw, dj, bx, by, au, dk, dl, dm, dn i
	var do, av, aw, dp, dq, dr, ds, dt, du, dv, ax, ay, E, dw, az, bz i
	var dx, aA, aB, F, dy, aC, bA, dz, G, dA, dB, bB, dC, bC, bD, aD i
	var dD, dE, dF, dG, dH, aE, aF, dI, dJ, dK, dL, dM, dN, dO, aG, aH i
	var H, dP, aI, bE, dQ, aJ, aK, K, dR, aL, bF, aM, dS, dT, dU, dV i
	var l, bG, aN, aO, aP, aQ, bH, aR, aS, L, dW, aT, bI, dX, dY, dZ i
	var n, aU, N, d0, d1, d2, d3, d4, d5, d6, bJ, O, bK, d7, bL, P i
	var o, d8, Q, aV, d9, R, ea, eb, ec, ed, ee, ef, S, aW, aX, eg i
	var aY, bM, bN, eh, bO, bP, aZ, ei, ej, ek, el, em, a0, en, eo, ep i
	var eq, er, bQ, bR, bS, es, et, T, bT, r i
	var eu, bU, ev, bV, a1, bW, ew, bX, ex, bY, ey, ez, eA, eB, bZ, eC j
	var b0 j
	var eD, b1, b2, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ d
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, b3, b4, e2, e3, U d
	var V, W, X, b5, a2, b6, e4, b7, a3, b8, a4, b9, ca, e5, e6, e7 d
	var e8, e9, cb, fa, fb, fc, fd, fe, Y, ff, fg, cc, a5, cd, a6, ce d
	var a7, fh, cf, fi, fj, fk, fl, fm, cg, ch, ci, fn, fo, a8, a9, fp d
	var fq, ba, cj, fr, bb, ck, bc, cl, fs, cm, bd, cn, be, co, cp, ft d
	var fu, fv, fw, fx, cq, cr, fy, cs, ct, Z, aa d
	_, _, _, _, _, _, _, _, _, _, _, _ = cC, cD, cH, de, df, dk, dD, d3, d4, ed, ee, ei
	cu = m.G0
	b = cu - 128
	m.G0 = b
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 44, 4)))
	e = m.T0[cw].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bf = 1
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if cy != bf {
		goto z
	}
	s = Fn41819(m, b+80, -45)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 554628
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, s, b+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto A
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
z:
	cE = i(*B(p.Add(a, v(u(l1))+235)))
	if cE != 0 {
		g = bf
		goto k
	}
	t = 1
	ab = e
	ac = 16
B:
	if ab == 0 {
		g = t
		goto k
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ad = cF + ac
	bg = ad + -8
	eD = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_eq(eD, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bm = t
		goto C
	}
	bh = ad + -16
	Fn41822(m, l0, l1, bh, bh)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto D
	}
	bl = t
E:
	bm = bl
C:
	t = bm
	ab = ab + -1
	ac = ac + 24
	goto B
A:
	cB = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	cC = Fn8971(m, s+8)
	a = m.M
	cD = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
e:
	m.G0 = b + 128
	return r & 1
k:
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(b1, d(0)) != 0 {
		goto l
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	w = cR + 8
	ag = e
F:
	if ag == 0 {
		goto l
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_eq(b2, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto G
	}
	*D(p.Add(a, u(w))) = base.F64_add(b1, b2)
G:
	w = w + 24
	ag = ag + -1
	goto F
D:
	bi = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	if bi != 0 {
		m.ExcPending = 1
		goto a
	}
	bj = i(bU)
	m.G0 = b
	ae = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10891492
	*I(p.Add(a, u(ae))) = 0
	cH = Fn9026(m, bj)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if cJ != 1 {
		goto H
	}
	cK = Fn9042(m, bj)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	if u(af+-33) < 2 {
		goto m
	}
	if u(af+-1) < 4294967251 {
		goto I
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-af))%64)&876794552317460479 == 0 {
		goto m
	}
I:
	Fn9045(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
m:
	bV = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = bV
	Fn9043(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bk = 0
	if e != 1 {
		bl = bk
		goto E
	}
	r = bk
	goto e
J:
	cN = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		{
			m.ExcTag = u(cN)
			m.ExcVals[0] = v(ev)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cS == 0 {
		o = g
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cT == 0 {
		o = g
		goto f
	}
	bn = *I(p.Add(a, v(u(l1))+228))
	cU = *I(p.Add(a, v(u(l3))+228))
	if bn != cU {
		goto c
	}
	eE = *D(p.Add(a, v(u(l1))+56))
	eF = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(eE, eF) != 0 {
		goto c
	}
	eG = *D(p.Add(a, v(u(l1))+48))
	eH = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(eG, eH)), d(5e-11)) != 0 {
		goto c
	}
	switch bn + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		f = 1
	}
d:
	aj = f
n:
	if aj != 0 {
		o = g
		goto f
	}
	b3 = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = b3
	b4 = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = b4
	e2 = *D(p.Add(a, v(u(l1))+48))
	e3 = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 44, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l4)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	c = Fn40313(m, b+28, cZ, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l1))+228))
	if bs != 3 {
		U = b3
		V = e2
		goto N
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	U = d(6.378137e+06)
	V = d(0.00669437999014133)
N:
	bt = *I(p.Add(a, v(u(l3))+228))
	if bt != 3 {
		W = b4
		X = e3
		goto O
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	W = d(6.378137e+06)
	X = d(0.00669437999014133)
O:
	if base.F64_ne(V, X) != 0 {
		goto j
	}
	if u(bt+-1) < 2 {
		goto j
	}
	if u(bs+-1) < 2 {
		goto j
	}
	if base.F64_eq(U, W) != 0 {
		bK = g
		goto o
	}
j:
	ak = *I(p.Add(a, v(u(b))+24))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 44, 4)))
	c4 = m.T0[c3].(func(*base.Module, i) i)(m, ak)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	if base.F64_eq(V, d(0)) != 0 {
		goto P
	}
	b5 = base.F64_mul(U, base.F64_sqrt(base.F64_sub(d(1), V)))
Q:
	*D(p.Add(a, v(u(b))+8)) = b5
	h = b + 80
	bu = b + 48
	al = b + 8
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	if base.F64_le(a2, d(0)) != 0 {
		goto R
	}
	am = 0
S:
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_le(b6, d(0)) != 0 {
		goto T
	}
	an = am
U:
	if base.F64_lt(a2, b6) != 0 {
		goto V
	}
	ao = an
W:
	if ao != 0 {
		goto X
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a2
	e4 = *D(p.Add(a, u(al)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = e4
	b7 = *D(p.Add(a, u(bu)))
	a3 = base.F64_mul(b7, b7)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = a3
	b8 = *D(p.Add(a, u(al)))
	a4 = base.F64_mul(b8, b8)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = a4
	b9 = base.F64_sub(a3, a4)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = base.F64_div(b9, a4)
	*D(p.Add(a, v(u(h))+32)) = base.F64_div(b9, a3)
X:
	if ao != 0 {
		k = -45
		goto p
	}
	bv = 0
	ap = c4
	aq = 16
	x = bv
	y = bv
Y:
	if ap == 0 {
		k = y
		goto p
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	z = c6 + aq
	ar = z + -8
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_eq(ca, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		as = y
		goto q
	}
	a1 = 0
	*J(p.Add(a, v(u(b))+72)) = a1
	*J(p.Add(a, v(u(b))+64)) = a1
	*J(p.Add(a, v(u(b))+56)) = a1
	e5 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(c7+x)), 0, 8)))
	c8 = Fn41825(m, b+80, ca, e5, e6, b+72, b+64, b+56)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 == 0 {
		goto Z
	}
	bW = 9218868437227405312
	*J(p.Add(a, u(z))) = bW
	*J(p.Add(a, u(ar))) = bW
	as = -14
q:
	ap = ap + -1
	aq = aq + 24
	x = x + 8
	y = as
	goto Y
f:
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(cq, d(0)) != 0 {
		goto r
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Q = d8 + 8
	aV = e
aa:
	if aV == 0 {
		goto r
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if base.F64_eq(cr, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ab
	}
	*D(p.Add(a, u(Q))) = base.F64_sub(cr, cq)
ab:
	Q = Q + 24
	aV = aV + -1
	goto aa
c:
	aj = 0
	goto n
M:
	ah = *I(p.Add(a, v(u(l1))+220))
	bo = *I(p.Add(a, v(u(l1))+216))
	cV = *I(p.Add(a, v(u(l3))+220))
	bp = *I(p.Add(a, v(u(l3))+216))
	if ah-bo != cV-bp {
		f = 0
		goto d
	}
	q = bo
	ai = bp
ac:
	bq = base.B2i32(q == ah)
	if q == ah {
		f = bq
		goto d
	}
	cW = Fn41846(m, q, ai)
	a = m.M
	if cW == 0 {
		f = bq
		goto d
	}
	br = 12
	q = q + br
	ai = ai + br
	goto ac
L:
	eO = *D(p.Add(a, v(u(l1))+160))
	eP = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eO, eP) != 0 {
		goto c
	}
	eQ = *D(p.Add(a, v(u(l1))+168))
	eR = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eQ, eR) != 0 {
		goto c
	}
	eS = *D(p.Add(a, v(u(l1))+176))
	eT = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(eS, eT) != 0 {
		goto c
	}
	eU = *D(p.Add(a, v(u(l1))+184))
	eV = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(eU, eV) != 0 {
		goto c
	}
	eW = *D(p.Add(a, v(u(l1))+192))
	eX = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(eW, eX) != 0 {
		goto c
	}
	eY = *D(p.Add(a, v(u(l1))+200))
	eZ = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(eY, eZ) != 0 {
		f = 0
		goto d
	}
	e0 = *D(p.Add(a, v(u(l1))+208))
	e1 = *D(p.Add(a, v(u(l3))+208))
	f = base.F64_eq(e0, e1)
	goto d
K:
	eI = *D(p.Add(a, v(u(l1))+160))
	eJ = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eI, eJ) != 0 {
		goto c
	}
	eK = *D(p.Add(a, v(u(l1))+168))
	eL = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eK, eL) != 0 {
		f = 0
		goto d
	}
	eM = *D(p.Add(a, v(u(l1))+176))
	eN = *D(p.Add(a, v(u(l3))+176))
	aj = base.F64_eq(eM, eN)
	goto n
o:
	d7 = m.G0
	bL = 16
	P = d7 - bL
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c
	Fn40331(m, P+12)
	a = m.M
	m.G0 = P + bL
	o = bK
	goto f
ad:
	bK = base.B2i32(n|k == 0) & g
	goto o
b:
	d5 = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d6 = m.G0
	bJ = 16
	O = d6 - bJ
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c
	Fn40331(m, O+12)
	a = m.M
	m.G0 = O + bJ
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
P:
	b5 = U
	goto Q
p:
	if k != 0 {
		goto ae
	}
	at = 0
s:
	if at == 0 {
		goto af
	}
	A = Fn41819(m, b+80, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 554347
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, A, b+8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto ag
	}
	goto i
R:
	am = 4
	goto S
T:
	an = am | 8
	goto U
V:
	ao = an | 16
	goto W
Z:
	e7 = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(ar))) = e7
	e8 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(z))) = e8
	da = *I(p.Add(a, u(c)))
	e9 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(da+x)), 0, 8))) = e9
	as = y
	goto q
af:
	dg = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(dg+-1) {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+24))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 44, 4)))
	bw = m.T0[di].(func(*base.Module, i) i)(m, C)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto ah
	}
	du = *I(p.Add(a, v(u(l1))+228))
	switch du + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
g:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if 1 < u(dz+-1) {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 44, 4)))
	bB = m.T0[dB].(func(*base.Module, i) i)(m, G)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto ak
	}
	dN = *I(p.Add(a, v(u(l3))+228))
	switch dN + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 44, 4)))
	dU = m.T0[dT].(func(*base.Module, i) i)(m, aM)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	if base.F64_eq(X, d(0)) != 0 {
		goto an
	}
	ck = base.F64_mul(W, base.F64_sqrt(base.F64_sub(d(1), X)))
ao:
	*D(p.Add(a, v(u(b))+8)) = ck
	l = b + 80
	bG = b + 40
	aN = b + 8
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	if base.F64_le(bc, d(0)) != 0 {
		goto ap
	}
	aO = 0
aq:
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if base.F64_le(cl, d(0)) != 0 {
		goto ar
	}
	aP = aO
as:
	if base.F64_lt(bc, cl) != 0 {
		goto at
	}
	aQ = aP
au:
	if aQ != 0 {
		goto av
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bc
	fs = *D(p.Add(a, u(aN)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = fs
	cm = *D(p.Add(a, u(bG)))
	bd = base.F64_mul(cm, cm)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bd
	cn = *D(p.Add(a, u(aN)))
	be = base.F64_mul(cn, cn)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = be
	co = base.F64_sub(bd, be)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8))) = base.F64_div(co, be)
	*D(p.Add(a, v(u(l))+32)) = base.F64_div(co, bd)
av:
	if aQ != 0 {
		n = -45
		goto t
	}
	bH = 0
	aR = dU
	aS = 16
	L = bH
aw:
	if aR == 0 {
		n = bH
		goto t
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aT = dW + aS
	bI = aT + -8
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	if base.F64_eq(cp, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	ft = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fu = *D(p.Add(a, base.MemoryEA(m, v(u(dX+L)), 0, 8)))
	Fn41827(m, b+80, cp, ft, fu, b+72, b+64, b+56)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	fv = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, u(bI))) = fv
	fw = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aT))) = fw
	dZ = *I(p.Add(a, u(c)))
	fx = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(dZ+L)), 0, 8))) = fx
ax:
	aR = aR + -1
	aS = aS + 24
	L = L + 8
	goto aw
ae:
	if !(k <= 0) {
		at = 1
		goto s
	}
	at = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-k))%64)&876794552317460479 != 0)
	goto s
ag:
	dd = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 10891920
	de = Fn8971(m, A+8)
	a = m.M
	df = Fn8959(m, A)
	a = m.M
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto b
ah:
	bx = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	if bx != 0 {
		m.ExcPending = 1
		goto b
	}
	by = i(bX)
	m.G0 = b
	au = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 10891492
	*I(p.Add(a, u(au))) = 1
	dk = Fn9026(m, by)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if dm != 1 {
		goto ay
	}
	dn = Fn9042(m, by)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	if av != 0 {
		goto az
	}
	aw = 0
u:
	if aw == 0 {
		goto aA
	}
	Fn9045(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
aA:
	Fn9043(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	goto g
az:
	if !(av <= 0) {
		aw = 1
		goto u
	}
	aw = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-av))%64)&876794552317460479 != 0)
	goto u
aB:
	dq = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dr = m.ExcPending
	if dr == 0 {
		{
			m.ExcTag = u(dq)
			m.ExcVals[0] = v(ex)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aA = bw
	aB = 16
	F = dx
aC:
	if aA == 0 {
		goto g
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aC = dy + aB
	bA = aC + -8
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	if base.F64_eq(Y, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aD
	}
	ff = *D(p.Add(a, v(u(l1))+176))
	fg = *D(p.Add(a, v(u(l1))+160))
	cc = *D(p.Add(a, v(u(l1))+192))
	a5 = *D(p.Add(a, v(u(l1))+208))
	cd = *D(p.Add(a, v(u(l1))+200))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	ce = *D(p.Add(a, v(u(l1))+184))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	fh = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(aC))) = base.F64_add(base.F64_mul(a5, base.F64_sub(base.F64_add(base.F64_mul(cd, Y), a6), base.F64_mul(ce, a7))), fh)
	*D(p.Add(a, u(bA))) = base.F64_add(fg, base.F64_mul(a5, base.F64_add(base.F64_mul(cc, a7), base.F64_sub(Y, base.F64_mul(cd, a6)))))
	*D(p.Add(a, u(F))) = base.F64_add(ff, base.F64_mul(a5, base.F64_add(a7, base.F64_sub(base.F64_mul(a6, ce), base.F64_mul(cc, Y)))))
aD:
	aA = aA + -1
	aB = aB + 24
	F = F + 8
	goto aC
ai:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = bw
	ay = 16
	E = dv
aE:
	if ax == 0 {
		goto g
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	az = dw + ay
	bz = az + -8
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	if base.F64_eq(cb, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aF
	}
	fa = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bz))) = base.F64_add(cb, fa)
	fb = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	fc = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(az))) = base.F64_add(fb, fc)
	fd = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	fe = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(E))) = base.F64_add(fd, fe)
aF:
	ax = ax + -1
	ay = ay + 24
	E = E + 8
	goto aE
ak:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	if bC != 0 {
		m.ExcPending = 1
		goto b
	}
	bD = i(bY)
	m.G0 = b
	aD = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 10891492
	*I(p.Add(a, u(aD))) = 2
	dD = Fn9026(m, bD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if dF != 1 {
		goto aG
	}
	dG = Fn9042(m, bD)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	if aE != 0 {
		goto aH
	}
	aF = 0
v:
	if aF == 0 {
		goto aI
	}
	Fn9045(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto b
aI:
	Fn9043(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	goto h
aH:
	if !(aE <= 0) {
		aF = 1
		goto v
	}
	aF = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-aE))%64)&876794552317460479 != 0)
	goto v
aJ:
	dJ = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dK = m.ExcPending
	if dK == 0 {
		{
			m.ExcTag = u(dJ)
			m.ExcVals[0] = v(ey)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aJ = bB
	aK = 16
	K = dQ
aK:
	if aJ == 0 {
		goto h
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aL = dR + aK
	bF = aL + -8
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	if base.F64_eq(cg, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aL
	}
	ch = *D(p.Add(a, v(u(l3))+192))
	ci = *D(p.Add(a, v(u(l3))+184))
	fn = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	fo = *D(p.Add(a, v(u(l3))+176))
	a8 = *D(p.Add(a, v(u(l3))+208))
	a9 = base.F64_div(base.F64_sub(fn, fo), a8)
	fp = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	fq = *D(p.Add(a, v(u(l3))+168))
	ba = base.F64_div(base.F64_sub(fp, fq), a8)
	cj = *D(p.Add(a, v(u(l3))+200))
	fr = *D(p.Add(a, v(u(l3))+160))
	bb = base.F64_div(base.F64_sub(cg, fr), a8)
	*D(p.Add(a, u(aL))) = base.F64_add(base.F64_mul(ci, a9), base.F64_sub(ba, base.F64_mul(cj, bb)))
	*D(p.Add(a, u(bF))) = base.F64_sub(base.F64_add(base.F64_mul(cj, ba), bb), base.F64_mul(ch, a9))
	*D(p.Add(a, u(K))) = base.F64_add(a9, base.F64_sub(base.F64_mul(ch, bb), base.F64_mul(ci, ba)))
aL:
	aJ = aJ + -1
	aK = aK + 24
	K = K + 8
	goto aK
al:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aG = bB
	aH = 16
	H = dO
aM:
	if aG == 0 {
		goto h
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aI = dP + aH
	bE = aI + -8
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	if base.F64_eq(cf, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aN
	}
	fi = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bE))) = base.F64_sub(cf, fi)
	fj = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	fk = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(aI))) = base.F64_sub(fj, fk)
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	fm = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(H))) = base.F64_sub(fl, fm)
aN:
	aG = aG + -1
	aH = aH + 24
	H = H + 8
	goto aM
an:
	ck = W
	goto ao
t:
	if n != 0 {
		goto aO
	}
	aU = 0
w:
	if aU == 0 {
		goto ad
	}
	N = Fn41819(m, b+80, n)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 554347
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, N, b+8)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto aP
	}
	goto i
ap:
	aO = 4
	goto aq
ar:
	aP = aO | 8
	goto as
at:
	aQ = aP | 16
	goto au
aO:
	if !(n <= 0) {
		aU = 1
		goto w
	}
	aU = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-n))%64)&876794552317460479 != 0)
	goto w
aP:
	d2 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	d3 = Fn8971(m, N+8)
	a = m.M
	d4 = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto b
r:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if d9 != 1 {
		goto aQ
	}
	R = Fn41819(m, b+80, -45)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 554628
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, R, b+24)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto aR
	}
	goto i
aQ:
	ef = i(*B(p.Add(a, v(u(l3))+235)))
	if ef != 0 {
		goto aS
	}
	S = o
	aW = e
	aX = 16
aT:
	if aW == 0 {
		r = S
		goto e
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aY = eg + aX
	bM = aY + -8
	fy = *D(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	if base.F64_eq(fy, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bS = S
		goto aU
	}
	bN = aY + -16
	Fn41828(m, l2, l3, bN, bN)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto aV
	}
	bR = S
aW:
	bS = bR
aU:
	S = bS
	aW = aW + -1
	aX = aX + 24
	goto aT
aR:
	ec = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 10891920
	ed = Fn8971(m, R+8)
	a = m.M
	ee = Fn8959(m, R)
	a = m.M
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
aS:
	es = i(*B(p.Add(a, v(u(l3))+232)))
	if es != 1 {
		r = o
		goto e
	}
	cs = *D(p.Add(a, v(u(l3))+144))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	T = 0
aX:
	if T == e {
		r = o
		goto e
	}
	bT = et + T*24
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 8)))
	if base.F64_eq(ct, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto x
	}
	Z = ct
aY:
	if base.F64_lt(Z, base.F64_add(cs, d(-3.141592653589793))) == 0 {
		goto aZ
	}
	Z = base.F64_add(Z, d(6.283185307179586))
	goto aY
aV:
	bO = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	if bO != 0 {
		m.ExcPending = 1
		goto a
	}
	bP = i(bZ)
	m.G0 = b
	aZ = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = 10891492
	*I(p.Add(a, u(aZ))) = 3
	ei = Fn9026(m, bP)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if ek != 1 {
		goto a0
	}
	el = Fn9042(m, bP)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	if u(a0+-33) < 2 {
		goto y
	}
	if u(a0+-1) < 4294967251 {
		goto a1
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-a0))%64)&876794552317460479 == 0 {
		goto y
	}
a1:
	Fn9045(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
y:
	b0 = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = b0
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = b0
	Fn9043(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bQ = 0
	if e != 1 {
		bR = bQ
		goto aW
	}
	r = bQ
	goto e
a2:
	eo = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ep = m.ExcPending
	if ep == 0 {
		{
			m.ExcTag = u(eo)
			m.ExcVals[0] = v(eC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = T + 1
	goto aX
aZ:
	aa = Z
a3:
	if base.F64_gt(aa, base.F64_add(cs, d(3.141592653589793))) != 0 {
		aa = base.F64_add(aa, d(-6.283185307179586))
		goto a3
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bT+8)), 0, 8))) = aa
	goto x
}
func Fn41854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, b, cv, cw, e, cx, bf, cy, s, cz, cA, cB, cC, cD, cE, t i
	var ab, ac, cF, ad, bg, bh, cG, bi, bj, ae, cH, cI, cJ, cK, cL, af i
	var cM, cN, cO, cP, cQ, bk, bl, bm, g, cR, w, ag, cS, cT, bn, cU i
	var ah, bo, cV, bp, q, ai, bq, cW, br, f, aj, cX, cY, cZ, c0, c i
	var c1, bs, bt, ak, c2, c3, c4, c5, h, bu, al, am, an, ao, bv, ap i
	var aq, x, y, c6, z, ar, c7, c8, c9, da, as, k, at, A, db, dc i
	var dd, de, df, dg, C, dh, di, bw, dj, bx, by, au, dk, dl, dm, dn i
	var do, av, aw, dp, dq, dr, ds, dt, du, dv, ax, ay, E, dw, az, bz i
	var dx, aA, aB, F, dy, aC, bA, dz, G, dA, dB, bB, dC, bC, bD, aD i
	var dD, dE, dF, dG, dH, aE, aF, dI, dJ, dK, dL, dM, dN, dO, aG, aH i
	var H, dP, aI, bE, dQ, aJ, aK, K, dR, aL, bF, aM, dS, dT, dU, dV i
	var l, bG, aN, aO, aP, aQ, bH, aR, aS, L, dW, aT, bI, dX, dY, dZ i
	var n, aU, N, d0, d1, d2, d3, d4, d5, d6, bJ, O, bK, d7, bL, P i
	var o, d8, Q, aV, d9, R, ea, eb, ec, ed, ee, ef, S, aW, aX, eg i
	var aY, bM, bN, eh, bO, bP, aZ, ei, ej, ek, el, em, a0, en, eo, ep i
	var eq, er, bQ, bR, bS, es, et, T, bT, r i
	var eu, bU, ev, bV, a1, bW, ew, bX, ex, bY, ey, ez, eA, eB, bZ, eC j
	var b0 j
	var eD, b1, b2, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ d
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, b3, b4, e2, e3, U d
	var V, W, X, b5, a2, b6, e4, b7, a3, b8, a4, b9, ca, e5, e6, e7 d
	var e8, e9, cb, fa, fb, fc, fd, fe, Y, ff, fg, cc, a5, cd, a6, ce d
	var a7, fh, cf, fi, fj, fk, fl, fm, cg, ch, ci, fn, fo, a8, a9, fp d
	var fq, ba, cj, fr, bb, ck, bc, cl, fs, cm, bd, cn, be, co, cp, ft d
	var fu, fv, fw, fx, cq, cr, fy, cs, ct, Z, aa d
	_, _, _, _, _, _, _, _, _, _, _, _ = cC, cD, cH, de, df, dk, dD, d3, d4, ed, ee, ei
	cu = m.G0
	b = cu - 128
	m.G0 = b
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 44, 4)))
	e = m.T0[cw].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bf = 1
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 1))))
	if cy != bf {
		goto z
	}
	s = Fn41819(m, b+80, -45)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547471
	*I(p.Add(a, v(u(b))+28)) = 555467
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, s, b+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto A
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
z:
	cE = i(*B(p.Add(a, v(u(l1))+235)))
	if cE != 0 {
		g = bf
		goto k
	}
	t = 1
	ab = e
	ac = 16
B:
	if ab == 0 {
		g = t
		goto k
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ad = cF + ac
	bg = ad + -8
	eD = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_eq(eD, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bm = t
		goto C
	}
	bh = ad + -16
	Fn41847(m, l0, l1, bh, bh)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto D
	}
	bl = t
E:
	bm = bl
C:
	t = bm
	ab = ab + -1
	ac = ac + 24
	goto B
A:
	cB = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	cC = Fn8971(m, s+8)
	a = m.M
	cD = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
e:
	m.G0 = b + 128
	return r & 1
k:
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_eq(b1, d(0)) != 0 {
		goto l
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	w = cR + 8
	ag = e
F:
	if ag == 0 {
		goto l
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_eq(b2, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto G
	}
	*D(p.Add(a, u(w))) = base.F64_add(b1, b2)
G:
	w = w + 24
	ag = ag + -1
	goto F
D:
	bi = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	if bi != 0 {
		m.ExcPending = 1
		goto a
	}
	bj = i(bU)
	m.G0 = b
	ae = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10891532
	*I(p.Add(a, u(ae))) = 0
	cH = Fn9026(m, bj)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if cJ != 1 {
		goto H
	}
	cK = Fn9042(m, bj)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	if u(af+-33) < 2 {
		goto m
	}
	if u(af+-1) < 4294967251 {
		goto I
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-af))%64)&876794552317460479 == 0 {
		goto m
	}
I:
	Fn9045(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
m:
	bV = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = bV
	Fn9043(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bk = 0
	if e != 1 {
		bl = bk
		goto E
	}
	r = bk
	goto e
J:
	cN = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		{
			m.ExcTag = u(cN)
			m.ExcVals[0] = v(ev)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if cS == 0 {
		o = g
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if cT == 0 {
		o = g
		goto f
	}
	bn = *I(p.Add(a, v(u(l1))+228))
	cU = *I(p.Add(a, v(u(l3))+228))
	if bn != cU {
		goto c
	}
	eE = *D(p.Add(a, v(u(l1))+56))
	eF = *D(p.Add(a, v(u(l3))+56))
	if base.F64_ne(eE, eF) != 0 {
		goto c
	}
	eG = *D(p.Add(a, v(u(l1))+48))
	eH = *D(p.Add(a, v(u(l3))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(eG, eH)), d(5e-11)) != 0 {
		goto c
	}
	switch bn + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		f = 1
	}
d:
	aj = f
n:
	if aj != 0 {
		o = g
		goto f
	}
	b3 = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = b3
	b4 = *D(p.Add(a, v(u(l3))+56))
	*D(p.Add(a, v(u(b))+40)) = b4
	e2 = *D(p.Add(a, v(u(l1))+48))
	e3 = *D(p.Add(a, v(u(l3))+48))
	*I(p.Add(a, v(u(b))+24)) = l4
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 44, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l4)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	c = Fn40313(m, b+28, cZ, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l1))+228))
	if bs != 3 {
		U = b3
		V = e2
		goto N
	}
	*J(p.Add(a, v(u(b))+48)) = 4708606483430899712
	U = d(6.378137e+06)
	V = d(0.00669437999014133)
N:
	bt = *I(p.Add(a, v(u(l3))+228))
	if bt != 3 {
		W = b4
		X = e3
		goto O
	}
	*J(p.Add(a, v(u(b))+40)) = 4708606483430899712
	W = d(6.378137e+06)
	X = d(0.00669437999014133)
O:
	if base.F64_ne(V, X) != 0 {
		goto j
	}
	if u(bt+-1) < 2 {
		goto j
	}
	if u(bs+-1) < 2 {
		goto j
	}
	if base.F64_eq(U, W) != 0 {
		bK = g
		goto o
	}
j:
	ak = *I(p.Add(a, v(u(b))+24))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 44, 4)))
	c4 = m.T0[c3].(func(*base.Module, i) i)(m, ak)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	if base.F64_eq(V, d(0)) != 0 {
		goto P
	}
	b5 = base.F64_mul(U, base.F64_sqrt(base.F64_sub(d(1), V)))
Q:
	*D(p.Add(a, v(u(b))+8)) = b5
	h = b + 80
	bu = b + 48
	al = b + 8
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	if base.F64_le(a2, d(0)) != 0 {
		goto R
	}
	am = 0
S:
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_le(b6, d(0)) != 0 {
		goto T
	}
	an = am
U:
	if base.F64_lt(a2, b6) != 0 {
		goto V
	}
	ao = an
W:
	if ao != 0 {
		goto X
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a2
	e4 = *D(p.Add(a, u(al)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = e4
	b7 = *D(p.Add(a, u(bu)))
	a3 = base.F64_mul(b7, b7)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = a3
	b8 = *D(p.Add(a, u(al)))
	a4 = base.F64_mul(b8, b8)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = a4
	b9 = base.F64_sub(a3, a4)
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = base.F64_div(b9, a4)
	*D(p.Add(a, v(u(h))+32)) = base.F64_div(b9, a3)
X:
	if ao != 0 {
		k = -45
		goto p
	}
	bv = 0
	ap = c4
	aq = 16
	x = bv
	y = bv
Y:
	if ap == 0 {
		k = y
		goto p
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	z = c6 + aq
	ar = z + -8
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_eq(ca, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		as = y
		goto q
	}
	a1 = 0
	*J(p.Add(a, v(u(b))+72)) = a1
	*J(p.Add(a, v(u(b))+64)) = a1
	*J(p.Add(a, v(u(b))+56)) = a1
	e5 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(c7+x)), 0, 8)))
	c8 = Fn41825(m, b+80, ca, e5, e6, b+72, b+64, b+56)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if c8 == 0 {
		goto Z
	}
	bW = 9218868437227405312
	*J(p.Add(a, u(z))) = bW
	*J(p.Add(a, u(ar))) = bW
	as = -14
q:
	ap = ap + -1
	aq = aq + 24
	x = x + 8
	y = as
	goto Y
f:
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8)))
	if base.F64_eq(cq, d(0)) != 0 {
		goto r
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Q = d8 + 8
	aV = e
aa:
	if aV == 0 {
		goto r
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if base.F64_eq(cr, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ab
	}
	*D(p.Add(a, u(Q))) = base.F64_sub(cr, cq)
ab:
	Q = Q + 24
	aV = aV + -1
	goto aa
c:
	aj = 0
	goto n
M:
	ah = *I(p.Add(a, v(u(l1))+220))
	bo = *I(p.Add(a, v(u(l1))+216))
	cV = *I(p.Add(a, v(u(l3))+220))
	bp = *I(p.Add(a, v(u(l3))+216))
	if ah-bo != cV-bp {
		f = 0
		goto d
	}
	q = bo
	ai = bp
ac:
	bq = base.B2i32(q == ah)
	if q == ah {
		f = bq
		goto d
	}
	cW = Fn41846(m, q, ai)
	a = m.M
	if cW == 0 {
		f = bq
		goto d
	}
	br = 12
	q = q + br
	ai = ai + br
	goto ac
L:
	eO = *D(p.Add(a, v(u(l1))+160))
	eP = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eO, eP) != 0 {
		goto c
	}
	eQ = *D(p.Add(a, v(u(l1))+168))
	eR = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eQ, eR) != 0 {
		goto c
	}
	eS = *D(p.Add(a, v(u(l1))+176))
	eT = *D(p.Add(a, v(u(l3))+176))
	if base.F64_ne(eS, eT) != 0 {
		goto c
	}
	eU = *D(p.Add(a, v(u(l1))+184))
	eV = *D(p.Add(a, v(u(l3))+184))
	if base.F64_ne(eU, eV) != 0 {
		goto c
	}
	eW = *D(p.Add(a, v(u(l1))+192))
	eX = *D(p.Add(a, v(u(l3))+192))
	if base.F64_ne(eW, eX) != 0 {
		goto c
	}
	eY = *D(p.Add(a, v(u(l1))+200))
	eZ = *D(p.Add(a, v(u(l3))+200))
	if base.F64_ne(eY, eZ) != 0 {
		f = 0
		goto d
	}
	e0 = *D(p.Add(a, v(u(l1))+208))
	e1 = *D(p.Add(a, v(u(l3))+208))
	f = base.F64_eq(e0, e1)
	goto d
K:
	eI = *D(p.Add(a, v(u(l1))+160))
	eJ = *D(p.Add(a, v(u(l3))+160))
	if base.F64_ne(eI, eJ) != 0 {
		goto c
	}
	eK = *D(p.Add(a, v(u(l1))+168))
	eL = *D(p.Add(a, v(u(l3))+168))
	if base.F64_ne(eK, eL) != 0 {
		f = 0
		goto d
	}
	eM = *D(p.Add(a, v(u(l1))+176))
	eN = *D(p.Add(a, v(u(l3))+176))
	aj = base.F64_eq(eM, eN)
	goto n
o:
	d7 = m.G0
	bL = 16
	P = d7 - bL
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c
	Fn40331(m, P+12)
	a = m.M
	m.G0 = P + bL
	o = bK
	goto f
ad:
	bK = base.B2i32(n|k == 0) & g
	goto o
b:
	d5 = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d6 = m.G0
	bJ = 16
	O = d6 - bJ
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c
	Fn40331(m, O+12)
	a = m.M
	m.G0 = O + bJ
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
P:
	b5 = U
	goto Q
p:
	if k != 0 {
		goto ae
	}
	at = 0
s:
	if at == 0 {
		goto af
	}
	A = Fn41819(m, b+80, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973324
	*I(p.Add(a, v(u(b))+12)) = 555185
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, A, b+8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto ag
	}
	goto i
R:
	am = 4
	goto S
T:
	an = am | 8
	goto U
V:
	ao = an | 16
	goto W
Z:
	e7 = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, u(ar))) = e7
	e8 = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(z))) = e8
	da = *I(p.Add(a, u(c)))
	e9 = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(da+x)), 0, 8))) = e9
	as = y
	goto q
af:
	dg = *I(p.Add(a, v(u(l1))+228))
	if 1 < u(dg+-1) {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+24))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 44, 4)))
	bw = m.T0[di].(func(*base.Module, i) i)(m, C)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto ah
	}
	du = *I(p.Add(a, v(u(l1))+228))
	switch du + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
g:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 228, 4)))
	if 1 < u(dz+-1) {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 44, 4)))
	bB = m.T0[dB].(func(*base.Module, i) i)(m, G)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto ak
	}
	dN = *I(p.Add(a, v(u(l3))+228))
	switch dN + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 44, 4)))
	dU = m.T0[dT].(func(*base.Module, i) i)(m, aM)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	if base.F64_eq(X, d(0)) != 0 {
		goto an
	}
	ck = base.F64_mul(W, base.F64_sqrt(base.F64_sub(d(1), X)))
ao:
	*D(p.Add(a, v(u(b))+8)) = ck
	l = b + 80
	bG = b + 40
	aN = b + 8
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	if base.F64_le(bc, d(0)) != 0 {
		goto ap
	}
	aO = 0
aq:
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if base.F64_le(cl, d(0)) != 0 {
		goto ar
	}
	aP = aO
as:
	if base.F64_lt(bc, cl) != 0 {
		goto at
	}
	aQ = aP
au:
	if aQ != 0 {
		goto av
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bc
	fs = *D(p.Add(a, u(aN)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = fs
	cm = *D(p.Add(a, u(bG)))
	bd = base.F64_mul(cm, cm)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bd
	cn = *D(p.Add(a, u(aN)))
	be = base.F64_mul(cn, cn)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = be
	co = base.F64_sub(bd, be)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8))) = base.F64_div(co, be)
	*D(p.Add(a, v(u(l))+32)) = base.F64_div(co, bd)
av:
	if aQ != 0 {
		n = -45
		goto t
	}
	bH = 0
	aR = dU
	aS = 16
	L = bH
aw:
	if aR == 0 {
		n = bH
		goto t
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aT = dW + aS
	bI = aT + -8
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	if base.F64_eq(cp, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	ft = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fu = *D(p.Add(a, base.MemoryEA(m, v(u(dX+L)), 0, 8)))
	Fn41827(m, b+80, cp, ft, fu, b+72, b+64, b+56)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	fv = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*D(p.Add(a, u(bI))) = fv
	fw = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, u(aT))) = fw
	dZ = *I(p.Add(a, u(c)))
	fx = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(dZ+L)), 0, 8))) = fx
ax:
	aR = aR + -1
	aS = aS + 24
	L = L + 8
	goto aw
ae:
	if !(k <= 0) {
		at = 1
		goto s
	}
	at = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-k))%64)&876794552317460479 != 0)
	goto s
ag:
	dd = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 10891920
	de = Fn8971(m, A+8)
	a = m.M
	df = Fn8959(m, A)
	a = m.M
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto b
ah:
	bx = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	if bx != 0 {
		m.ExcPending = 1
		goto b
	}
	by = i(bX)
	m.G0 = b
	au = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 10891532
	*I(p.Add(a, u(au))) = 1
	dk = Fn9026(m, by)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if dm != 1 {
		goto ay
	}
	dn = Fn9042(m, by)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	if av != 0 {
		goto az
	}
	aw = 0
u:
	if aw == 0 {
		goto aA
	}
	Fn9045(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
aA:
	Fn9043(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	goto g
az:
	if !(av <= 0) {
		aw = 1
		goto u
	}
	aw = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-av))%64)&876794552317460479 != 0)
	goto u
aB:
	dq = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dr = m.ExcPending
	if dr == 0 {
		{
			m.ExcTag = u(dq)
			m.ExcVals[0] = v(ex)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aA = bw
	aB = 16
	F = dx
aC:
	if aA == 0 {
		goto g
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aC = dy + aB
	bA = aC + -8
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	if base.F64_eq(Y, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aD
	}
	ff = *D(p.Add(a, v(u(l1))+176))
	fg = *D(p.Add(a, v(u(l1))+160))
	cc = *D(p.Add(a, v(u(l1))+192))
	a5 = *D(p.Add(a, v(u(l1))+208))
	cd = *D(p.Add(a, v(u(l1))+200))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	ce = *D(p.Add(a, v(u(l1))+184))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	fh = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(aC))) = base.F64_add(base.F64_mul(a5, base.F64_sub(base.F64_add(base.F64_mul(cd, Y), a6), base.F64_mul(ce, a7))), fh)
	*D(p.Add(a, u(bA))) = base.F64_add(fg, base.F64_mul(a5, base.F64_add(base.F64_mul(cc, a7), base.F64_sub(Y, base.F64_mul(cd, a6)))))
	*D(p.Add(a, u(F))) = base.F64_add(ff, base.F64_mul(a5, base.F64_add(a7, base.F64_sub(base.F64_mul(a6, ce), base.F64_mul(cc, Y)))))
aD:
	aA = aA + -1
	aB = aB + 24
	F = F + 8
	goto aC
ai:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = bw
	ay = 16
	E = dv
aE:
	if ax == 0 {
		goto g
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	az = dw + ay
	bz = az + -8
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
	if base.F64_eq(cb, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aF
	}
	fa = *D(p.Add(a, v(u(l1))+160))
	*D(p.Add(a, u(bz))) = base.F64_add(cb, fa)
	fb = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	fc = *D(p.Add(a, v(u(l1))+168))
	*D(p.Add(a, u(az))) = base.F64_add(fb, fc)
	fd = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	fe = *D(p.Add(a, v(u(l1))+176))
	*D(p.Add(a, u(E))) = base.F64_add(fd, fe)
aF:
	ax = ax + -1
	ay = ay + 24
	E = E + 8
	goto aE
ak:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	if bC != 0 {
		m.ExcPending = 1
		goto b
	}
	bD = i(bY)
	m.G0 = b
	aD = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 10891532
	*I(p.Add(a, u(aD))) = 2
	dD = Fn9026(m, bD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if dF != 1 {
		goto aG
	}
	dG = Fn9042(m, bD)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	if aE != 0 {
		goto aH
	}
	aF = 0
v:
	if aF == 0 {
		goto aI
	}
	Fn9045(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto b
aI:
	Fn9043(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	goto h
aH:
	if !(aE <= 0) {
		aF = 1
		goto v
	}
	aF = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-aE))%64)&876794552317460479 != 0)
	goto v
aJ:
	dJ = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	dK = m.ExcPending
	if dK == 0 {
		{
			m.ExcTag = u(dJ)
			m.ExcVals[0] = v(ey)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aJ = bB
	aK = 16
	K = dQ
aK:
	if aJ == 0 {
		goto h
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aL = dR + aK
	bF = aL + -8
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	if base.F64_eq(cg, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aL
	}
	ch = *D(p.Add(a, v(u(l3))+192))
	ci = *D(p.Add(a, v(u(l3))+184))
	fn = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	fo = *D(p.Add(a, v(u(l3))+176))
	a8 = *D(p.Add(a, v(u(l3))+208))
	a9 = base.F64_div(base.F64_sub(fn, fo), a8)
	fp = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	fq = *D(p.Add(a, v(u(l3))+168))
	ba = base.F64_div(base.F64_sub(fp, fq), a8)
	cj = *D(p.Add(a, v(u(l3))+200))
	fr = *D(p.Add(a, v(u(l3))+160))
	bb = base.F64_div(base.F64_sub(cg, fr), a8)
	*D(p.Add(a, u(aL))) = base.F64_add(base.F64_mul(ci, a9), base.F64_sub(ba, base.F64_mul(cj, bb)))
	*D(p.Add(a, u(bF))) = base.F64_sub(base.F64_add(base.F64_mul(cj, ba), bb), base.F64_mul(ch, a9))
	*D(p.Add(a, u(K))) = base.F64_add(a9, base.F64_sub(base.F64_mul(ch, bb), base.F64_mul(ci, ba)))
aL:
	aJ = aJ + -1
	aK = aK + 24
	K = K + 8
	goto aK
al:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aG = bB
	aH = 16
	H = dO
aM:
	if aG == 0 {
		goto h
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aI = dP + aH
	bE = aI + -8
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	if base.F64_eq(cf, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto aN
	}
	fi = *D(p.Add(a, v(u(l3))+160))
	*D(p.Add(a, u(bE))) = base.F64_sub(cf, fi)
	fj = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	fk = *D(p.Add(a, v(u(l3))+168))
	*D(p.Add(a, u(aI))) = base.F64_sub(fj, fk)
	fl = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	fm = *D(p.Add(a, v(u(l3))+176))
	*D(p.Add(a, u(H))) = base.F64_sub(fl, fm)
aN:
	aG = aG + -1
	aH = aH + 24
	H = H + 8
	goto aM
an:
	ck = W
	goto ao
t:
	if n != 0 {
		goto aO
	}
	aU = 0
w:
	if aU == 0 {
		goto ad
	}
	N = Fn41819(m, b+80, n)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 266287973360
	*I(p.Add(a, v(u(b))+12)) = 555185
	*I(p.Add(a, v(u(b))+8)) = 244478
	Fn41820(m, N, b+8)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto aP
	}
	goto i
ap:
	aO = 4
	goto aq
ar:
	aP = aO | 8
	goto as
at:
	aQ = aP | 16
	goto au
aO:
	if !(n <= 0) {
		aU = 1
		goto w
	}
	aU = base.B2i32(j(1)<<(uint(base.I64_extend_i32_u(0-n))%64)&876794552317460479 != 0)
	goto w
aP:
	d2 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 10891920
	d3 = Fn8971(m, N+8)
	a = m.M
	d4 = Fn8959(m, N)
	a = m.M
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto b
r:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 236, 1))))
	if d9 != 1 {
		goto aQ
	}
	R = Fn41819(m, b+80, -45)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 322122547664
	*I(p.Add(a, v(u(b))+28)) = 555467
	*I(p.Add(a, v(u(b))+24)) = 244478
	Fn41820(m, R, b+24)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto aR
	}
	goto i
aQ:
	ef = i(*B(p.Add(a, v(u(l3))+235)))
	if ef != 0 {
		goto aS
	}
	S = o
	aW = e
	aX = 16
aT:
	if aW == 0 {
		r = S
		goto e
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aY = eg + aX
	bM = aY + -8
	fy = *D(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	if base.F64_eq(fy, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		bS = S
		goto aU
	}
	bN = aY + -16
	Fn41848(m, l2, l3, bN, bN)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto aV
	}
	bR = S
aW:
	bS = bR
aU:
	S = bS
	aW = aW + -1
	aX = aX + 24
	goto aT
aR:
	ec = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 10891920
	ed = Fn8971(m, R+8)
	a = m.M
	ee = Fn8959(m, R)
	a = m.M
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
aS:
	es = i(*B(p.Add(a, v(u(l3))+232)))
	if es != 1 {
		r = o
		goto e
	}
	cs = *D(p.Add(a, v(u(l3))+144))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	T = 0
aX:
	if T == e {
		r = o
		goto e
	}
	bT = et + T*24
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 8)))
	if base.F64_eq(ct, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto x
	}
	Z = ct
aY:
	if base.F64_lt(Z, base.F64_add(cs, d(-3.141592653589793))) == 0 {
		goto aZ
	}
	Z = base.F64_add(Z, d(6.283185307179586))
	goto aY
aV:
	bO = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	if bO != 0 {
		m.ExcPending = 1
		goto a
	}
	bP = i(bZ)
	m.G0 = b
	aZ = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = 10891532
	*I(p.Add(a, u(aZ))) = 3
	ei = Fn9026(m, bP)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if ek != 1 {
		goto a0
	}
	el = Fn9042(m, bP)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	if u(a0+-33) < 2 {
		goto y
	}
	if u(a0+-1) < 4294967251 {
		goto a1
	}
	if j(1)<<(uint(base.I64_extend_i32_u(0-a0))%64)&876794552317460479 == 0 {
		goto y
	}
a1:
	Fn9045(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
y:
	b0 = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = b0
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = b0
	Fn9043(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bQ = 0
	if e != 1 {
		bR = bQ
		goto aW
	}
	r = bQ
	goto e
a2:
	eo = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ep = m.ExcPending
	if ep == 0 {
		{
			m.ExcTag = u(eo)
			m.ExcVals[0] = v(eC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = T + 1
	goto aX
aZ:
	aa = Z
a3:
	if base.F64_gt(aa, base.F64_add(cs, d(3.141592653589793))) != 0 {
		aa = base.F64_add(aa, d(-6.283185307179586))
		goto a3
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(bT+8)), 0, 8))) = aa
	goto x
}
func Fn43720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var s u
	a := m.M
	var b1, b2, c, b3, b4, l, b5, b6, T, aX, b7, W, aY, X, aZ, b8 i
	var Y, a0, z, a1, Z, a2, aa, b9, ab, ac, ca, ad, ae, cb, cc, cd i
	var ce, cf, cg, ch, A, ci, cj, ck, cl, n, cm, cn, af, a3, co, ag i
	var a4, ah, a5, cp, ai, a6, C, a7, aj, a8, ak, cq, al, am, cr, an i
	var ao, cs, ct, cu, cv, cw, cx, a9, cy, cz, ap, cA, cB, cC, ba, cD i
	var cE, aq, cF, bb, cG, cH, cI, cJ, cK, cL, cM, cN, o, cO, cP, ar i
	var bc, cQ, as, bd, at, be, cR, au, bf, D, bg, av, bh, aw, cS, ax i
	var ay, cT, az, aA, cU, cV, cW, cX, cY, cZ, c0, c1, c2, d, c3, aB i
	var c4, c5, c6, c7, bi, bj, c8, c9, da, db, dc, E, dd, de, df, dg i
	var dh, di, dj, dk, dl, dm, r, dn, do, aC, dp, bk, dq, bl, aD, t i
	var dr, ds, dt, bm, F, bn, du, dv, dw, G, w, dx, bo, aE, bp, aF i
	var dy, dz, dA, aG, K, e, dB, dC, bq, dD, dE, dF, L, x, dG, br i
	var aH, bs, aI, dH, dI, dJ, dK, dL, bt, dM, dN, dO, dP, dQ, bu, dR i
	var N, dS, dT, dU, bv, f, dV, bw, dW, dX, dY, O, y, dZ, bx, aJ i
	var by, aK, d0, d1, d2, d3, d4, bz, d5, bA, d6, bB, d7, d8, d9, ea i
	var eb, aL, ec, ed, ee, ef, eg, eh, ei, ej, bC, bD, ek, el, em, en i
	var bE, eo, ep, eq, er, es, et, eu, bF, g, ev, ew, bG, ex, bH, ey i
	var bI, ez, eA, eB, bJ, eC, eD, eE, eF, eG, bK, eH, eI, eJ, eK, eL i
	var eM, q, eN, eO, aM, bL, eP, aN, bM, aO, bN, eQ, aP, bO, P, bP i
	var aQ, bQ, bR, bS, aR, eR, aS, aT, eS, bT, aU, eT, aV, eU, eV, bU i
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, bV, e5, e6, bW, e7, Q, e8 i
	var aW, bX, e9, R, fa, fb, fc, fd, bY, fe, ff, fg, fh, fi, fj, S i
	var fk, fl, fm, bZ, fn, fo, fp, fq, b0, fr, fs, ft, fu, fv, fw, fx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb, ce, cs, cv, cH, cM, cW, cZ, dk, dr, dz, dI, dO, dS, d1, d8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ea, ev, eA, eC, eE, eF, eH, eJ, eY, e1, e3, fb, fe, fg, fi
	b1 = l4
	b2 = m.G0
	c = b2 - 672
	m.G0 = c
	b3 = Fn43708(m, l0, l1, l2, l8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto D
	}
	l = Fn9626(m, c+360)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = 0
	aX = Fn64572(m, b6, 65536, T, T)
	a = m.M
	if aX == T {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = 1
E:
	b7 = *I(p.Add(a, u(l)))
	W = 0
	aY = Fn64572(m, b7, 2, W, W)
	a = m.M
	if aY == W {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = 10822
F:
	X = 513253
G:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aZ == 47 {
		goto j
	}
	if aZ == 92 {
		goto j
	}
	X = X + -1
	goto G
d:
	m.G0 = c + 672
	return S
k:
	S = 1
	goto d
H:
	fi = Fn9629(m, l)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto k
D:
	cg = Fn43675(m, l0, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto l
	}
	A = l0 + 36
	ci = Fn43677(m, l0, A)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto l
	}
	ck = Fn43678(m, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto I
	}
l:
	n = Fn9626(m, c+360)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	af = 0
	a3 = Fn64572(m, cn, 65536, af, af)
	a = m.M
	if a3 == af {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = 1
J:
	co = *I(p.Add(a, u(n)))
	ag = 0
	a4 = Fn64572(m, co, 2, ag, ag)
	a = m.M
	if a4 == ag {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8))) = 10823
K:
	ah = 513253
L:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if a5 == 47 {
		goto m
	}
	if a5 == 92 {
		goto m
	}
	ah = ah + -1
	goto L
a:
	return 0
j:
	b8 = *I(p.Add(a, u(l)))
	Y = 0
	a0 = Fn64572(m, b8, 128, Y, Y)
	a = m.M
	if a0 == Y {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = 5051
M:
	z = 26
N:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[22]))), 0, 1))))
	if a1 == 47 {
		goto n
	}
	if a1 == 92 {
		goto n
	}
	Z = -1
	a2 = z + Z
	if a2 != Z {
		z = a2
		goto N
	}
	aa = Z
O:
	b9 = *I(p.Add(a, u(l)))
	ab = 0
	ac = Fn64572(m, b9, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 25 - aa
	*I(p.Add(a, u(ac))) = aa + 513228
P:
	ca = *I(p.Add(a, u(l)))
	ad = 0
	ae = Fn64572(m, ca, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 11
	*I(p.Add(a, u(ae))) = 341783
Q:
	cb = Fn9627(m, l, 10822, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto R
	}
	goto H
n:
	aa = z
	goto O
R:
	cd = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = Fn9629(m, l)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
S:
	fg = Fn9629(m, n)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto k
I:
	cx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 741, 1))) = b(cx)
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 828, 4)))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	cz = *I(p.Add(a, base.MemoryEA(m, 0, 17901544, 4)))
	ap = Fn52209(m, cz, l1, 16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = ap
	if ap == 0 {
		goto o
	}
	cB = Fn43708(m, l0, ap, l2, l8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto o
	}
	if cy != 0 {
		goto T
	}
	ba = 52
U:
	*I(p.Add(a, v(u(l0))+748)) = a9
	cD = 0
	*B(p.Add(a, v(u(l0))+548)) = b(cD)
	cE = i(*B(p.Add(a, v(u(l0))+3240)))
	if cE != 0 {
		goto p
	}
	aq = l0 + 928
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if cF&15 != 0 {
		goto V
	}
	bb = 0
	cG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aq, i(4), 4))), base.Ui32(bb), base.Ui32(i(10))))
	if cG == bb {
		goto p
	}
V:
	cH = Fn9547(m, aq, 0)
	a = m.M
p:
	cI = *I(p.Add(a, v(u(l0))+744))
	cJ = Fn43640(m, cI, a9, A, ba, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = i(*B(p.Add(a, v(u(l0))+3240)))
	if cL != 0 {
		goto W
	}
	cM = Fn9550(m, l0+928)
	a = m.M
W:
	if cJ == 0 {
		goto X
	}
o:
	cN = *I(p.Add(a, k[23]))
	if cN == 1 {
		goto Y
	}
	o = Fn9626(m, c+360)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ar = 0
	bc = Fn64572(m, cP, 65536, ar, ar)
	a = m.M
	if bc == ar {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = 1
Z:
	cQ = *I(p.Add(a, u(o)))
	as = 0
	bd = Fn64572(m, cQ, 2, as, as)
	a = m.M
	if bd == as {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 10816
aa:
	at = 513253
ab:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if be == 47 {
		goto q
	}
	if be == 92 {
		goto q
	}
	at = at + -1
	goto ab
m:
	cp = *I(p.Add(a, u(n)))
	ai = 0
	a6 = Fn64572(m, cp, 128, ai, ai)
	a = m.M
	if a6 == ai {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8))) = 5078
ac:
	C = 26
ad:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[22]))), 0, 1))))
	if a7 == 47 {
		goto r
	}
	if a7 == 92 {
		goto r
	}
	aj = -1
	a8 = C + aj
	if a8 != aj {
		C = a8
		goto ad
	}
	ak = aj
ae:
	cq = *I(p.Add(a, u(n)))
	al = 0
	am = Fn64572(m, cq, 64, al, al)
	a = m.M
	if am == al {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 25 - ak
	*I(p.Add(a, u(am))) = ak + 513228
af:
	cr = *I(p.Add(a, u(n)))
	an = 0
	ao = Fn64572(m, cr, 256, an, an)
	a = m.M
	if ao == an {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 11
	*I(p.Add(a, u(ao))) = 341783
ag:
	cs = Fn9627(m, n, 10823, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto ah
	}
	goto S
r:
	ak = C
	goto ae
ah:
	cu = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = Fn9629(m, n)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto a
ai:
	fb = Fn9629(m, o)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *I(p.Add(a, v(u(l0))+32))
	Fn9058(m, fd)
	a = m.M
	*I(p.Add(a, v(u(l0))+32)) = 0
	bY = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4))), u(bY))
	fe = Fn43682(m, l0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	S = bY
	goto d
X:
	c2 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4))), u(c2))
	*I(p.Add(a, v(u(l0))+3168)) = l3
	d = Fn44066(m, c+360)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+744))
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 8)))
	if bZ != 0 {
		goto aj
	}
	c4 = *I(p.Add(a, u(aB)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i, j) i)(m, aB, 289675, 4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	if c6 != 0 {
		goto c
	}
	fn = *J(p.Add(a, v(u(l0))+1072))
	*J(p.Add(a, v(u(l0))+1072)) = fn + 4
aj:
	bi = i(*B(p.Add(a, v(u(l0))+3240)))
	if bi != 0 {
		goto ak
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4)))
	c8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 2))))
	c9 = c8 | 1
	*H(p.Add(a, v(u(bj))+40)) = h(c9)
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4)))
	if E == 0 {
		goto c
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 42, 1))))
	if dd != 1 {
		goto c
	}
	*B(p.Add(a, v(u(d))+156)) = b(b1)
	if bi == 0 {
		goto al
	}
	de = i(*H(p.Add(a, v(u(E))+40)))
	df = de | 64
	*H(p.Add(a, v(u(E))+40)) = h(df)
al:
	dg = Fn43721(m, l0, d+176)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	if dg != 0 {
		goto c
	}
	di = m.G1
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di+384)), 0, 4)))
	if dj == 0 {
		goto am
	}
	dk = 0
	dl = *I(p.Add(a, k[24]))
	dm = *I(p.Add(a, k[25]))
	r = Fn44904(m, c+264, dl, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	do = i(*B(p.Add(a, v(u(l0))+3240)))
	if do != 1 {
		goto an
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3340, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	if l6 != 0 {
		aD = aC
		t = bk
		goto s
	}
	aG = aC
	K = bk
t:
	e = Fn44360(m, c+24, aG)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto e
	}
	dC = i(*B(p.Add(a, v(u(l0))+3240)))
	if dC != 1 {
		goto ao
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	dD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 40, 2))))
	dE = dD | 64
	*H(p.Add(a, v(u(bq))+40)) = h(dE)
ao:
	if l6 == 0 {
		goto g
	}
	dF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(dF)
	L = K + 4
ap:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	br = 0
	aH = x & 2147483647
	if aH == 1 {
		goto aq
	}
	bs = x + -1
ar:
	if aH == 2147483647 {
		goto as
	}
	aI = bs
at:
	dH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), base.Ui32(x), base.Ui32(aI)))
	if x != dH {
		goto ap
	}
	if aI != 0 {
		goto g
	}
	if dG != 0 {
		goto au
	}
	if -1 < x {
		goto g
	}
au:
	dI = Fn9368(m, L, aH)
	a = m.M
g:
	dJ = Fn43721(m, l0, e+104)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = 11011844
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if bB == 0 {
		goto u
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 1))))
	if d7&1 == 0 {
		goto u
	}
	Fn9058(m, bB)
	a = m.M
u:
	if dJ == 0 {
		goto aw
	}
v:
	d8 = Fn44910(m, r)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
c:
	eG = *I(p.Add(a, v(u(l0))+2496))
	if eG == 0 {
		goto ax
	}
	bK = 0
	eH = Fn43681(m, l0, bK, bK, l5)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
ax:
	eJ = Fn43682(m, l0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	eL = *I(p.Add(a, k[23]))
	if eL != 1 {
		goto ay
	}
	Fn43709(m, 1185837)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ba = 116
	goto U
Y:
	Fn43709(m, 1185837)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cR = *I(p.Add(a, u(o)))
	au = 0
	bf = Fn64572(m, cR, 128, au, au)
	a = m.M
	if bf == au {
		goto az
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = 4016
az:
	D = 26
aA:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[22]))), 0, 1))))
	if bg == 47 {
		goto w
	}
	if bg == 92 {
		goto w
	}
	av = -1
	bh = D + av
	if bh != av {
		D = bh
		goto aA
	}
	aw = av
aB:
	cS = *I(p.Add(a, u(o)))
	ax = 0
	ay = Fn64572(m, cS, 64, ax, ax)
	a = m.M
	if ay == ax {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 25 - aw
	*I(p.Add(a, u(ay))) = aw + 513228
aC:
	cT = *I(p.Add(a, u(o)))
	az = 0
	aA = Fn64572(m, cT, 256, az, az)
	a = m.M
	if aA == az {
		goto aD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = 4
	*I(p.Add(a, u(aA))) = 293941
aD:
	cU = m.G4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = cV
	*I(p.Add(a, u(c))) = l1
	cW = Fn9627(m, o, 10816, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto aE
	}
	goto ai
w:
	aw = D
	goto aB
aE:
	cY = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cZ = Fn9629(m, o)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4))) = 11011844
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4)))
	if bX == 0 {
		goto aF
	}
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 1))))
	if e9 != 1 {
		goto aG
	}
	Fn9058(m, bX)
	a = m.M
aG:
	*I(p.Add(a, v(u(d))+180)) = 0
aF:
	*I(p.Add(a, u(d))) = 11147356
	R = *I(p.Add(a, v(u(d))+160))
	if R == 0 {
		S = aW
		goto d
	}
	*I(p.Add(a, v(u(d))+164)) = R
	fa = *I(p.Add(a, v(u(d))+168))
	Fn9018(m, R, fa-R)
	a = m.M
	S = aW
	goto d
b:
	e6 = i(m.ExcTag)
	fx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4))) = 11011844
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4)))
	if bW == 0 {
		goto aH
	}
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 1))))
	if e7 != 1 {
		goto aI
	}
	Fn9058(m, bW)
	a = m.M
aI:
	*I(p.Add(a, v(u(d))+180)) = 0
aH:
	*I(p.Add(a, u(d))) = 11147356
	Q = *I(p.Add(a, v(u(d))+160))
	if Q == 0 {
		goto aJ
	}
	*I(p.Add(a, v(u(d))+164)) = Q
	e8 = *I(p.Add(a, v(u(d))+168))
	Fn9018(m, Q, e8-Q)
	a = m.M
aJ:
	{
		m.ExcTag = u(e6)
		m.ExcVals[0] = v(fx)
		m.ExcPending = 1
	}
	goto a
ak:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3244, 4)))
	if da != 255 {
		goto f
	}
	db = i(*B(p.Add(a, k[26])))
	if db == 0 {
		*I(p.Add(a, v(u(l0))+3244)) = 0
		goto f
	}
	dc = *I(p.Add(a, k[27]))
	*I(p.Add(a, v(u(l0))+3244)) = dc
	goto f
h:
	if l7 == 0 {
		goto aK
	}
	b0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l7)), 96, 8))) = b0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 216, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 8))) = b0
	ec = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 2))))
	ed = ec | 32
	*H(p.Add(a, v(u(aL))+40)) = h(ed)
	ee = *I(p.Add(a, v(u(l0))+744))
	ef = *I(p.Add(a, u(l7)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 8, 4)))
	eh = m.T0[eg].(func(*base.Module, i, i) i)(m, l7, ee)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if eh != 0 {
		goto c
	}
	fr = *J(p.Add(a, v(u(l0))+1072))
	ej = *I(p.Add(a, v(u(l7))+216))
	fs = j(*U(p.Add(a, base.MemoryEA(m, v(u(ej)), 24, 4))))
	*J(p.Add(a, v(u(l0))+1072)) = fr + fs
aK:
	bC = *I(p.Add(a, v(u(l0))+744))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 20, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 20, 4)))
	em = m.T0[el].(func(*base.Module, i) i)(m, bD)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto b
	}
	if em != 0 {
		goto c
	}
	bE = *I(p.Add(a, v(u(bC))+20))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 24, 4)))
	eq = m.T0[ep].(func(*base.Module, i) i)(m, bE)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	if eq != 0 {
		goto c
	}
	if bZ != 0 {
		goto aL
	}
	es = Fn9478(m, A)
	a = m.M
	et = Fn43722(m, l0, A, es, l5)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto b
	}
	if et != 0 {
		goto c
	}
aL:
	bF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4))), u(bF))
	g = l0 + 3248
	ev = 64
	ft = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(64), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = ft
	fu = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(64), 8)))))
	*J(p.Add(a, v(u(g))+8)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8))) = fu
	ew = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, v(u(g))+20)) = ew
	bG = *I(p.Add(a, v(u(g))+28))
	if bG == bF {
		goto y
	}
	ex = *I(p.Add(a, v(u(g))+32))
	bH = ex << 3
	if bH == 0 {
		goto y
	}
	base.MemoryFill(m, bG, i(0), bH)
y:
	ey = m.G1
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ey+384)), 0, 4)))
	if bI != 0 {
		goto aM
	}
aN:
	eA = Fn43682(m, l0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto b
	}
	bJ = l0 + 956
	eC = Fn9546(m, bJ)
	a = m.M
	eD = *I(p.Add(a, v(u(l0))+744))
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(eD)), 8, 8)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8))), v(fv))
	eE = Fn9514(m, l0+1012)
	a = m.M
	eF = Fn9550(m, bJ)
	a = m.M
	aW = 0
	goto x
aw:
	ea = Fn44910(m, r)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	goto h
am:
	dQ = i(*B(p.Add(a, v(u(l0))+3240)))
	if dQ != 1 {
		goto h
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3340, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 32, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4)))
	if l6 == 0 {
		bv = bu
		goto aO
	}
	dS = Fn9563(m, N+4, 0)
	a = m.M
	dT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(dT)
	dU = *I(p.Add(a, v(u(l0))+3340))
	bv = dU
aO:
	f = Fn44360(m, c+24, bv)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	dW = i(*H(p.Add(a, base.MemoryEA(m, v(u(bw)), 40, 2))))
	dX = dW | 64
	*H(p.Add(a, v(u(bw))+40)) = h(dX)
	if l6 == 0 {
		goto i
	}
	dY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(dY)
	O = N + 4
aP:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	bx = 0
	aJ = y & 2147483647
	if aJ == 1 {
		goto aQ
	}
	by = y + -1
aR:
	if aJ == 2147483647 {
		goto aS
	}
	aK = by
aT:
	d0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), base.Ui32(y), base.Ui32(aK)))
	if y != d0 {
		goto aP
	}
	if aK != 0 {
		goto i
	}
	if dZ != 0 {
		goto aU
	}
	if -1 < y {
		goto i
	}
aU:
	d1 = Fn9368(m, O, aJ)
	a = m.M
i:
	d2 = Fn43721(m, l0, f+104)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto aV
	}
	*I(p.Add(a, v(u(f))+104)) = 11011844
	bA = *I(p.Add(a, v(u(f))+108))
	if bA == 0 {
		goto z
	}
	d6 = i(*B(p.Add(a, v(u(f))+112)))
	if d6&1 == 0 {
		goto z
	}
	Fn9058(m, bA)
	a = m.M
z:
	if d2 != 0 {
		goto c
	}
	goto h
e:
	dN = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dO = Fn44910(m, r)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto b
A:
	bn = *I(p.Add(a, k[28]))
	du = Fn44920(m, r, bn+168)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto e
	}
	if du == 0 {
		goto aW
	}
	if l6 == 0 {
		goto v
	}
	dw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(dw)
	G = F + 4
aX:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	bo = 0
	aE = w & 2147483647
	if aE == 1 {
		goto aY
	}
	bp = w + -1
aZ:
	if aE == 2147483647 {
		goto a0
	}
	aF = bp
a1:
	dy = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(w), base.Ui32(aF)))
	if w != dy {
		goto aX
	}
	if aF != 0 {
		goto B
	}
	if dx != 0 {
		goto a2
	}
	if -1 < w {
		goto B
	}
a2:
	dz = Fn9368(m, G, aE)
	a = m.M
B:
	goto v
s:
	dr = Fn9563(m, t+4, 0)
	a = m.M
	ds = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ds)
	dt = i(*B(p.Add(a, v(u(l0))+3240)))
	if dt != 0 {
		aG = aD
		K = t
		goto t
	}
	bm = aD
	F = t
	goto A
an:
	dq = 0
	bl = *I(p.Add(a, k[25]))
	if l6 == dq {
		bm = r
		F = bl
		goto A
	}
	aD = r
	t = bl
	goto s
aW:
	Fn44921(m, r, bn+264)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto e
	}
	aG = bm
	K = F
	goto t
aY:
	bp = bo
	goto aZ
a0:
	aF = bo
	goto a1
av:
	dL = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = 11011844
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if bt == 0 {
		goto a3
	}
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 1))))
	if dM != 1 {
		goto a4
	}
	Fn9058(m, bt)
	a = m.M
a4:
	*I(p.Add(a, v(u(e))+108)) = 0
a3:
	{
		m.ExcTag = u(dL)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	goto e
aq:
	bs = br
	goto ar
as:
	aI = br
	goto at
aV:
	d4 = i(m.ExcTag)
	fq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4))) = 11011844
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	if bz == 0 {
		goto a5
	}
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 1))))
	if d5 != 1 {
		goto a6
	}
	Fn9058(m, bz)
	a = m.M
a6:
	*I(p.Add(a, v(u(f))+108)) = 0
a5:
	{
		m.ExcTag = u(d4)
		m.ExcVals[0] = v(fq)
		m.ExcPending = 1
	}
	goto b
aQ:
	by = bx
	goto aR
aS:
	aK = bx
	goto aT
aM:
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 5844, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ez)), 280, 8))) = 2
	goto aN
ay:
	q = Fn9626(m, c+24)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aM = 0
	bL = Fn64572(m, eO, 65536, aM, aM)
	a = m.M
	if bL == aM {
		goto a7
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = 1
a7:
	eP = *I(p.Add(a, u(q)))
	aN = 0
	bM = Fn64572(m, eP, 2, aN, aN)
	a = m.M
	if bM == aN {
		goto a8
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = 10824
a8:
	aO = 513253
a9:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if bN == 47 {
		goto ba
	}
	if bN != 92 {
		aO = aO + -1
		goto a9
	}
ba:
	eQ = *I(p.Add(a, u(q)))
	aP = 0
	bO = Fn64572(m, eQ, 128, aP, aP)
	a = m.M
	if bO == aP {
		goto bb
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8))) = 5299
bb:
	P = 26
bc:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+i(k[22]))), 0, 1))))
	if bP == 47 {
		goto C
	}
	if bP == 92 {
		goto C
	}
	aQ = -1
	bQ = P + aQ
	if bQ != aQ {
		P = bQ
		goto bc
	}
	bR = aQ
bd:
	bS = bR + 513228
	aR = 0
	eR = *I(p.Add(a, u(q)))
	aS = Fn64572(m, eR, 64, aR, aR)
	a = m.M
	if aS == aR {
		goto be
	}
	if bS != 0 {
		goto bf
	}
	aT = 9359917
bg:
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = aT
	eS = Fn9478(m, aT)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = eS
be:
	bT = 341783
	aU = 0
	eT = *I(p.Add(a, u(q)))
	aV = Fn64572(m, eT, 256, aU, aU)
	a = m.M
	if aV == aU {
		goto bh
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = bT
	eU = Fn9478(m, bT)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4))) = eU
bh:
	eV = *I(p.Add(a, v(u(l0))+32))
	if l2 != 0 {
		goto bi
	}
	bU = eV
bj:
	eW = m.G4
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = eX
	*I(p.Add(a, v(u(c))+16)) = bU
	eY = Fn9627(m, q, 10824, c+16)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto bk
	}
	e3 = Fn9629(m, q)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto b
	}
	bV = 1
	Fn43704(m, l0, bV, 0, l5)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	aW = bV
	goto x
C:
	bR = P
	goto bd
bk:
	e0 = i(m.ExcTag)
	fw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e1 = Fn9629(m, q)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	{
		m.ExcTag = u(e0)
		m.ExcVals[0] = v(fw)
		m.ExcPending = 1
	}
	goto b
bf:
	aT = bS
	goto bg
bi:
	bU = l2
	goto bj
}
func Fn45515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, cB, c, a0, a1, a2, T, a3, a4, a5, cC, t, cD, cE, cF, d i
	var cG, cH, cI, cJ, cK, cL, a6, cM, cN, cO, cP, cQ, cR, cS, cT, a7 i
	var a8, a9, cU, cV, cW, ba, bb, V, C, bc, bd, ao, be, cX, ap, bf i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, D, W, X, q i
	var r, da, Y, db, dc, bg, dd, bh, de, bi, df, bj, bk, e, dg, dh i
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx i
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, n, dJ, dK, aq, bl i
	var dL, ar, bm, o, bn, as, dM, dN, dO, bo, w, dP, at, au, dQ, dR i
	var av, bp, Z, bq, aw, br, ax, dS, ay, az, dT, aA, aB, dU, dV, bs i
	var dW, dX, dY, dZ, d0, d1, d2, bt, bu, bv, d3, d4, d5, bw, bx, aa i
	var E, by, bz, aC, bA, d6, aD, bB, d7, d8, s, F, bC, bD, aE, d9 i
	var aF, ea, eb, bE, bF, ab, G, bG, bH, aG, bI, ec, aH, bJ, ed, ee i
	var ef, eg, eh, ei, ej, ek, el, ac, em, en, eo, ep, eq, er, es, et i
	var eu, bK, ad, H, bL, bM, aI, bN, ev, aJ, bO, ew, ex, f, ey, ez i
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP i
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 i
	var e6, ae, bP, e7, e8, e9, bQ, bR, aK, fa, bS, bT, bU, K, fb, fc i
	var fd, af, aL, bV, bW, fe, ff, x, bX, bY, bZ, b0, b1, aM, fg, fh i
	var h, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw i
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, L, aN, b2, b3, fI i
	var y, b4, b5, b6, b7, b8, aO, fJ, b9, fK, fL, fM, fN, fO, fP, fQ i
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 i
	var f7, z, g, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, l, gi, ca i
	var ag, N, cb, cc, aP, cd, gj, aQ, ce, gk, gl, gm, gn, gp, gq, gr i
	var gs, gt, gu, ah, ai, aj, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE i
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, cf, ak, O, cg, ch, aR, ci i
	var gO, aS, cj, gP, ck, al, P, cl, cm, aT, cn, gQ, aU, co, gR, cp i
	var am, Q, cq, cr, aV, cs, gS, aW, ct, gT, cu, an, R, cv, cw, aX i
	var cx, gU, aY, cy, gV i
	var cz, aZ, cA, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 j
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl j
	_, _, _ = dW, dZ, d1
	A = 0
	cz = 0
	cB = m.G0
	c = cB - 384
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 4))) = A
	*J(p.Add(a, v(u(c))+352)) = cz
	*I(p.Add(a, v(u(c))+348)) = A
	*J(p.Add(a, v(u(c))+340)) = cz
	a0 = c + 28
	a1 = c + 44
	a2 = c + 60
	T = A
	a3 = A
	a4 = A
s:
	if T == 0 {
		goto t
	}
	*J(p.Add(a, v(u(c))+16)) = 1000000
	a5 = 16
	cC = m.G0
	t = cC - a5
	m.G0 = t
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c+a5)), 0, 8)))
	if aZ < 1 {
		goto h
	}
	cA = base.I64_div_u_s(aZ, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = cA
	gW = cA*3294967296 + aZ
	*U(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = u(gW)
	cD = m.G1
u:
	cE = Fn9094(m, t, t)
	a = m.M
	if cE != -1 {
		goto h
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cD+28)), 0, 4)))
	if cF == 27 {
		goto u
	}
h:
	m.G0 = t + 16
t:
	d = Fn45321(m, c+288, 2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if cH < 0 {
		goto v
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 4))) = cI
	gX = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+272)) = gX
w:
	a6 = Fn45351(m, d, c+272, c+340)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto x
	}
	cR = i(*S(p.Add(a, v(u(c))+283)))
	if -1 < cR {
		goto y
	}
	cS = *I(p.Add(a, v(u(c))+272))
	cT = *I(p.Add(a, v(u(c))+280))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	*B(p.Add(a, v(u(c))+16)) = b(a6)
	a7 = c + 20
	a8 = *I(p.Add(a, v(u(c))+352))
	a9 = *I(p.Add(a, v(u(c))+356))
	Fn45537(m, a7, a8, a9, (a9-a8)>>6)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	cV = i(*B(p.Add(a, v(u(c))+16)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(cV)
	cW = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = cW
	gZ = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = gZ
	ba = 0
	*I(p.Add(a, v(u(c))+20)) = ba
	*J(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+80)) = a7
	bb = c + 80
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if C == ba {
		goto A
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if C == bc {
		ap = C
		bf = V
		goto B
	}
	bd = bc
C:
	ao = bd + -64
	Fn45542(m, ao)
	a = m.M
	if ao != C {
		bd = ao
		goto C
	}
	be = *I(p.Add(a, u(bb)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	ap = cX
	bf = be
B:
	*I(p.Add(a, v(u(V))+4)) = C
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 4)))
	Fn9018(m, ap, cY-ap)
	a = m.M
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cZ {
		goto D
	}
	c0 = *I(p.Add(a, v(u(d))+36))
	c1 = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
D:
	c2 = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < c2 {
		goto E
	}
	c3 = *I(p.Add(a, v(u(d))+20))
	c4 = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
E:
	c5 = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < c5 {
		goto i
	}
	c6 = *I(p.Add(a, v(u(d))+8))
	c7 = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+16)) = c + 340
	cp = c + 16
	am = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if Q == 0 {
		goto F
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if Q == cq {
		aW = Q
		ct = am
		goto G
	}
	cr = cq
H:
	aV = cr + -44
	Fn45372(m, aV)
	a = m.M
	if aV != Q {
		cr = aV
		goto H
	}
	cs = *I(p.Add(a, u(cp)))
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4)))
	aW = gS
	ct = cs
G:
	*I(p.Add(a, v(u(am))+4)) = Q
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 8, 4)))
	Fn9018(m, aW, gT-aW)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+16)) = c + 352
	cu = c + 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if R == 0 {
		goto I
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if R == cv {
		aY = R
		cy = an
		goto J
	}
	cw = cv
K:
	aX = cw + -64
	Fn45542(m, aX)
	a = m.M
	if aX != R {
		cw = aX
		goto K
	}
	cx = *I(p.Add(a, u(cu)))
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	aY = gU
	cy = cx
J:
	*I(p.Add(a, v(u(an))+4)) = R
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 8, 4)))
	Fn9018(m, aY, gV-aY)
	a = m.M
I:
	m.G0 = c + 384
	return
b:
	gN = i(m.ExcTag)
	hl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = c + 340
	cf = c + 164
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if O == 0 {
		goto L
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if O == cg {
		aS = O
		cj = ak
		goto M
	}
	ch = cg
N:
	aR = ch + -44
	Fn45372(m, aR)
	a = m.M
	if aR != O {
		ch = aR
		goto N
	}
	ci = *I(p.Add(a, u(cf)))
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	aS = gO
	cj = ci
M:
	*I(p.Add(a, v(u(ak))+4)) = O
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 8, 4)))
	Fn9018(m, aS, gP-aS)
	a = m.M
L:
	*I(p.Add(a, v(u(c))+164)) = c + 352
	ck = c + 164
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if P == 0 {
		goto O
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if P == cl {
		aU = P
		co = al
		goto P
	}
	cm = cl
Q:
	aT = cm + -64
	Fn45542(m, aT)
	a = m.M
	if aT != P {
		cm = aT
		goto Q
	}
	cn = *I(p.Add(a, u(ck)))
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	aU = gQ
	co = cn
P:
	*I(p.Add(a, v(u(al))+4)) = P
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 4)))
	Fn9018(m, aU, gR-aU)
	a = m.M
O:
	{
		m.ExcTag = u(gN)
		m.ExcVals[0] = v(hl)
		m.ExcPending = 1
	}
	return
c:
	gD = i(m.ExcTag)
	hk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	gE = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < gE {
		goto R
	}
	gF = *I(p.Add(a, v(u(d))+36))
	gG = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, gF, gG&2147483647)
	a = m.M
R:
	gH = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < gH {
		goto S
	}
	gI = *I(p.Add(a, v(u(d))+20))
	gJ = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, gI, gJ&2147483647)
	a = m.M
S:
	gK = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < gK {
		goto T
	}
	gL = *I(p.Add(a, v(u(d))+8))
	gM = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, gL, gM&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(gD)
		m.ExcVals[0] = v(hk)
		m.ExcPending = 1
	}
	goto b
v:
	cJ = *I(p.Add(a, u(l2)))
	cK = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+272, cJ, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	goto w
x:
	cN = i(m.ExcTag)
	gY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 283, 1))))
	if -1 < cO {
		goto U
	}
	cP = *I(p.Add(a, v(u(c))+272))
	cQ = *I(p.Add(a, v(u(c))+280))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(gY)
		m.ExcPending = 1
	}
	goto c
z:
	c8 = *I(p.Add(a, v(u(c))+344))
	c9 = *I(p.Add(a, v(u(c))+340))
	D = 0
	W = c9
	X = a3
	q = a4
V:
	if W == c8 {
		goto W
	}
	r = Fn45538(m, c+228, W)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	Y = i(*S(p.Add(a, v(u(c))+263)))
	if D&1 == 0 {
		goto X
	}
	ah = Y
	ai = 1
	aj = q
e:
	if -1 < base.I32_extend8_s(ah) {
		goto Y
	}
	gv = *I(p.Add(a, v(u(c))+252))
	gw = *I(p.Add(a, v(u(c))+260))
	Fn9018(m, gv, gw&2147483647)
	a = m.M
Y:
	gx = i(*S(p.Add(a, v(u(c))+251)))
	if -1 < gx {
		goto Z
	}
	gy = *I(p.Add(a, v(u(c))+240))
	gz = *I(p.Add(a, v(u(c))+248))
	Fn9018(m, gy, gz&2147483647)
	a = m.M
Z:
	gA = i(*S(p.Add(a, v(u(c))+239)))
	if -1 < gA {
		goto aa
	}
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	gC = *I(p.Add(a, v(u(c))+236))
	Fn9018(m, gB, gC&2147483647)
	a = m.M
aa:
	D = ai
	W = W + 44
	X = r
	q = aj
	goto V
j:
	gi = i(m.ExcTag)
	hj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = c + 216
	ca = c + 164
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if N == 0 {
		goto ab
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if N == cb {
		aQ = N
		ce = ag
		goto ac
	}
	cc = cb
ad:
	aP = cc + -56
	Fn45325(m, aP)
	a = m.M
	if aP != N {
		cc = aP
		goto ad
	}
	cd = *I(p.Add(a, u(ca)))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	aQ = gj
	ce = cd
ac:
	*I(p.Add(a, v(u(ag))+4)) = N
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	Fn9018(m, aQ, gk-aQ)
	a = m.M
ab:
	gl = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 35, 1))))
	if -1 < gl {
		goto ae
	}
	gm = *I(p.Add(a, v(u(l))+24))
	gn = *I(p.Add(a, v(u(l))+32))
	Fn9018(m, gm, gn&2147483647)
	a = m.M
ae:
	gp = i(*S(p.Add(a, v(u(l))+23)))
	if -1 < gp {
		goto af
	}
	gq = *I(p.Add(a, v(u(l))+12))
	gr = *I(p.Add(a, v(u(l))+20))
	Fn9018(m, gq, gr&2147483647)
	a = m.M
af:
	gs = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < gs {
		goto ag
	}
	gt = *I(p.Add(a, u(l)))
	gu = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, gt, gu&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(gi)
		m.ExcVals[0] = v(hj)
		m.ExcPending = 1
	}
	goto c
a:
	f8 = i(m.ExcTag)
	hi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11015732
	f9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if -1 < f9 {
		goto ah
	}
	ga = *I(p.Add(a, v(u(g))+36))
	gb = *I(p.Add(a, v(u(g))+44))
	Fn9018(m, ga, gb&2147483647)
	a = m.M
ah:
	gc = i(*S(p.Add(a, v(u(g))+31)))
	if -1 < gc {
		goto ai
	}
	gd = *I(p.Add(a, v(u(g))+20))
	ge = *I(p.Add(a, v(u(g))+28))
	Fn9018(m, gd, ge&2147483647)
	a = m.M
ai:
	gf = i(*S(p.Add(a, v(u(g))+19)))
	if -1 < gf {
		goto aj
	}
	gg = *I(p.Add(a, v(u(g))+8))
	gh = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, gg, gh&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(f8)
		m.ExcVals[0] = v(hi)
		m.ExcPending = 1
	}
	l = z
	goto j
ak:
	d8 = i(*B(p.Add(a, v(u(c))+16)))
	s = c + 216
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if F == 0 {
		goto al
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if F == bC {
		aF = F
		goto am
	}
	bD = bC
an:
	aE = bD + -56
	Fn45325(m, aE)
	a = m.M
	if aE != F {
		bD = aE
		goto an
	}
	d9 = *I(p.Add(a, u(s)))
	aF = d9
am:
	*I(p.Add(a, v(u(s))+4)) = F
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Fn9018(m, aF, ea-aF)
	a = m.M
	*I(p.Add(a, v(u(s))+8)) = 0
	*J(p.Add(a, u(s))) = 0
al:
	eb = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+216)) = eb
	g6 = *J(p.Add(a, v(u(c))+24))
	bE = 0
	*I(p.Add(a, v(u(c))+28)) = bE
	*J(p.Add(a, v(u(c))+220)) = g6
	*J(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+80)) = c + 20
	bF = c + 80
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if G == bE {
		goto ao
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if G == bG {
		aH = G
		bJ = ab
		goto ap
	}
	bH = bG
aq:
	aG = bH + -56
	Fn45325(m, aG)
	a = m.M
	if aG != G {
		bH = aG
		goto aq
	}
	bI = *I(p.Add(a, u(bF)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	aH = ec
	bJ = bI
ap:
	*I(p.Add(a, v(u(ab))+4)) = G
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	Fn9018(m, aH, ed-aH)
	a = m.M
ao:
	ee = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < ee {
		goto ar
	}
	ef = *I(p.Add(a, v(u(c))+136))
	eg = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, ef, eg&2147483647)
	a = m.M
ar:
	eh = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < eh {
		goto as
	}
	ei = *I(p.Add(a, v(u(c))+152))
	ej = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
as:
	ek = *I(p.Add(a, v(u(c))+220))
	el = *I(p.Add(a, v(u(c))+216))
	ac = el
at:
	if ac != ek {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11015732
	em = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < em {
		goto av
	}
	en = *I(p.Add(a, v(u(e))+36))
	eo = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, en, eo&2147483647)
	a = m.M
av:
	ep = i(*S(p.Add(a, v(u(e))+31)))
	if -1 < ep {
		goto aw
	}
	eq = *I(p.Add(a, v(u(e))+20))
	er = *I(p.Add(a, v(u(e))+28))
	Fn9018(m, eq, er&2147483647)
	a = m.M
aw:
	es = i(*S(p.Add(a, v(u(e))+19)))
	if -1 < es {
		goto ax
	}
	et = *I(p.Add(a, v(u(e))+8))
	eu = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, et, eu&2147483647)
	a = m.M
ax:
	*I(p.Add(a, v(u(c))+16)) = c + 216
	bK = c + 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if H == 0 {
		goto ay
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if H == bL {
		aJ = H
		bO = ad
		goto az
	}
	bM = bL
aA:
	aI = bM + -56
	Fn45325(m, aI)
	a = m.M
	if aI != H {
		bM = aI
		goto aA
	}
	bN = *I(p.Add(a, u(bK)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	aJ = ev
	bO = bN
az:
	*I(p.Add(a, v(u(ad))+4)) = H
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	Fn9018(m, aJ, ew-aJ)
	a = m.M
ay:
	ex = i(*B(p.Add(a, v(u(c))+263)))
	ah = ex
	ai = d8
	aj = e
	goto e
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	dA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < dA {
		goto aB
	}
	dB = *I(p.Add(a, v(u(d))+36))
	dC = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, dB, dC&2147483647)
	a = m.M
aB:
	dD = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < dD {
		goto aC
	}
	dE = *I(p.Add(a, v(u(d))+20))
	dF = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, dE, dF&2147483647)
	a = m.M
aC:
	dG = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < dG {
		goto aD
	}
	dH = *I(p.Add(a, v(u(d))+8))
	dI = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, dH, dI&2147483647)
	a = m.M
aD:
	if D&1 == 0 {
		goto aE
	}
	if u(T) < 9 {
		T = T + 1
		a3 = X
		a4 = q
		goto s
	}
aE:
	if D&1 == 0 {
		goto k
	}
	n = Fn9626(m, c+16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aq = 0
	bl = Fn64572(m, dK, 65536, aq, aq)
	a = m.M
	if bl == aq {
		goto aF
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8))) = 2
aF:
	dL = *I(p.Add(a, u(n)))
	ar = 0
	bm = Fn64572(m, dL, 2, ar, ar)
	a = m.M
	if bm == ar {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = 13688
aG:
	o = 34
aH:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[29]))), 0, 1))))
	if bn == 47 {
		goto l
	}
	if bn == 92 {
		goto l
	}
	o = o + -1
	goto aH
X:
	db = *I(p.Add(a, v(u(c))+268))
	dc = *I(p.Add(a, v(u(c))+264))
	bg = 0
	dd = *I(p.Add(a, v(u(c))+252))
	if Y < bg {
		goto aI
	}
	bh = c + 252
aJ:
	de = Fn9471(m, bh, 279815)
	a = m.M
	if de != 0 {
		ah = Y
		ai = bg
		aj = q
		goto e
	}
	bi = 0
	df = *I(p.Add(a, v(u(c))+244))
	bj = i(*S(p.Add(a, v(u(c))+251)))
	if bj < bi {
		goto aK
	}
	bk = bj
aL:
	if bk == 0 {
		ah = Y
		ai = bi
		aj = q
		goto e
	}
	*I(p.Add(a, v(u(c))+224)) = 0
	*J(p.Add(a, v(u(c))+216)) = 0
	e = Fn45321(m, c+164, 2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto aM
	}
	dh = i(*S(p.Add(a, v(u(l2))+11)))
	if dh < 0 {
		goto aN
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = di
	g0 = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+152)) = g0
aO:
	dm = i(*S(p.Add(a, v(u(c))+251)))
	if dm < 0 {
		goto aP
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = dn
	g1 = *J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8)))
	*J(p.Add(a, v(u(c))+136)) = g1
aQ:
	Fn45362(m, c+16, e, c+152, c+136)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto aR
	}
	goto ak
aI:
	bh = dd
	goto aJ
aK:
	bk = df
	goto aL
aM:
	l = r
	goto j
aN:
	dj = *I(p.Add(a, u(l2)))
	dk = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+152, dj, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		z = r
		g = e
		goto a
	}
	goto aO
m:
	dw = i(m.ExcTag)
	g3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < dx {
		goto aS
	}
	dy = *I(p.Add(a, v(u(c))+152))
	dz = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, dy, dz&2147483647)
	a = m.M
aS:
	{
		m.ExcTag = u(dw)
		m.ExcVals[0] = v(g3)
		m.ExcPending = 1
	}
	z = r
	g = e
	goto a
aP:
	do = *I(p.Add(a, v(u(c))+240))
	dp = *I(p.Add(a, v(u(c))+244))
	Fn7948(m, c+136, do, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto m
	}
	goto aQ
aR:
	ds = i(m.ExcTag)
	g2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < dt {
		goto aT
	}
	du = *I(p.Add(a, v(u(c))+136))
	dv = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, du, dv&2147483647)
	a = m.M
aT:
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(g2)
		m.ExcPending = 1
	}
	goto m
k:
	*I(p.Add(a, v(u(c))+28)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	*B(p.Add(a, v(u(c))+16)) = b(D)
	bt = c + 20
	bu = *I(p.Add(a, v(u(c))+352))
	bv = *I(p.Add(a, v(u(c))+356))
	Fn45537(m, bt, bu, bv, (bv-bu)>>6)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	d4 = i(*B(p.Add(a, v(u(c))+16)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(d4)
	d5 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d5
	g5 = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g5
	bw = 0
	*I(p.Add(a, v(u(c))+20)) = bw
	*J(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+80)) = bt
	bx = c + 80
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if E == bw {
		goto aU
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if E == by {
		aD = E
		bB = aa
		goto aV
	}
	bz = by
aW:
	aC = bz + -64
	Fn45542(m, aC)
	a = m.M
	if aC != E {
		bz = aC
		goto aW
	}
	bA = *I(p.Add(a, u(bx)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	aD = d6
	bB = bA
aV:
	*I(p.Add(a, v(u(aa))+4)) = E
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 4)))
	Fn9018(m, aD, d7-aD)
	a = m.M
aU:
	goto i
l:
	as = 0
	if o == 29 {
		goto aX
	}
	if o != 16 {
		w = as
		goto f
	}
aX:
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[30]))), 0, 1))))
	if dM != 112 {
		w = as
		goto f
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[31]))), 0, 1))))
	if dN != 108 {
		w = as
		goto f
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[32]))), 0, 1))))
	if dO == 95 {
		goto aY
	}
	bo = 0
aZ:
	w = bo
f:
	if w == 0 {
		goto n
	}
	dP = *I(p.Add(a, u(n)))
	at = 0
	au = Fn64572(m, dP, 512, at, at)
	a = m.M
	if au == at {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = w
	dQ = Fn9478(m, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = dQ
n:
	dR = *I(p.Add(a, u(n)))
	av = 0
	bp = Fn64572(m, dR, 128, av, av)
	a = m.M
	if bp == av {
		goto a0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8))) = 1026
a0:
	Z = 34
a1:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+i(k[29]))), 0, 1))))
	if bq == 47 {
		goto o
	}
	if bq == 92 {
		goto o
	}
	aw = -1
	br = Z + aw
	if br != aw {
		Z = br
		goto a1
	}
	ax = aw
a2:
	dS = *I(p.Add(a, u(n)))
	ay = 0
	az = Fn64572(m, dS, 64, ay, ay)
	a = m.M
	if az == ay {
		goto a3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = 33 - ax
	*I(p.Add(a, u(az))) = ax + 507520
a3:
	dT = *I(p.Add(a, u(n)))
	aA = 0
	aB = Fn64572(m, dT, 256, aA, aA)
	a = m.M
	if aB == aA {
		goto a4
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = 19
	*I(p.Add(a, u(aB))) = 134293
a4:
	dU = *I(p.Add(a, u(l2)))
	dV = i(*S(p.Add(a, v(u(l2))+11)))
	if dV < 0 {
		goto a5
	}
	bs = l2
a6:
	*I(p.Add(a, u(c))) = bs
	dW = Fn9627(m, n, 13688, c)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a7
	}
	d1 = Fn9629(m, n)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		z = X
		g = q
		goto a
	}
	goto k
aY:
	bo = 305676
	goto aZ
a7:
	dY = i(m.ExcTag)
	g4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dZ = Fn9629(m, n)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		z = X
		g = q
		goto a
	}
	{
		m.ExcTag = u(dY)
		m.ExcVals[0] = v(g4)
		m.ExcPending = 1
	}
	goto b
o:
	ax = Z
	goto a2
a5:
	bs = dU
	goto a6
au:
	f = Fn45317(m, c+80, ac)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		z = r
		g = e
		goto a
	}
	ez = i(*S(p.Add(a, v(u(c))+91)))
	if ez < 0 {
		goto a8
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = eA
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = g7
a9:
	eE = i(*S(p.Add(a, v(u(c))+103)))
	if eE < 0 {
		goto ba
	}
	g8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = g8
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = eF
bb:
	eJ = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, v(u(c))+40)) = eJ
	eK = i(*S(p.Add(a, v(u(c))+119)))
	if eK < 0 {
		goto bc
	}
	g9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = g9
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = eL
bd:
	eP = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+56)) = eP
	eQ = i(*S(p.Add(a, v(u(c))+135)))
	if eQ < 0 {
		goto be
	}
	ha = *J(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = ha
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = eR
bf:
	*I(p.Add(a, v(u(c))+76)) = db
	*I(p.Add(a, v(u(c))+72)) = dc
	ae = *I(p.Add(a, v(u(c))+356))
	bP = *I(p.Add(a, v(u(c))+360))
	if u(bP) <= u(ae) {
		goto bg
	}
	e7 = Fn45519(m, ae, c+16)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto bh
	}
	b9 = e7 + 64
bi:
	*I(p.Add(a, v(u(c))+356)) = b9
	fK = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < fK {
		goto bj
	}
	fL = *I(p.Add(a, v(u(c))+60))
	fM = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, fL, fM&2147483647)
	a = m.M
bj:
	fN = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < fN {
		goto bk
	}
	fO = *I(p.Add(a, v(u(c))+44))
	fP = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, fO, fP&2147483647)
	a = m.M
bk:
	fQ = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < fQ {
		goto bl
	}
	fR = *I(p.Add(a, v(u(c))+28))
	fS = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, fR, fS&2147483647)
	a = m.M
bl:
	fT = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < fT {
		goto bm
	}
	fU = *I(p.Add(a, v(u(c))+16))
	fV = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, fU, fV&2147483647)
	a = m.M
bm:
	fW = i(*S(p.Add(a, v(u(c))+135)))
	if -1 < fW {
		goto bn
	}
	fX = *I(p.Add(a, v(u(c))+124))
	fY = *I(p.Add(a, v(u(c))+132))
	Fn9018(m, fX, fY&2147483647)
	a = m.M
bn:
	fZ = i(*S(p.Add(a, v(u(c))+119)))
	if -1 < fZ {
		goto bo
	}
	f0 = *I(p.Add(a, v(u(c))+108))
	f1 = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, f0, f1&2147483647)
	a = m.M
bo:
	f2 = i(*S(p.Add(a, v(u(c))+103)))
	if -1 < f2 {
		goto bp
	}
	f3 = *I(p.Add(a, v(u(c))+92))
	f4 = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, f3, f4&2147483647)
	a = m.M
bp:
	f5 = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < f5 {
		goto bq
	}
	f6 = *I(p.Add(a, u(f)))
	f7 = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, f6, f7&2147483647)
	a = m.M
bq:
	ac = ac + 56
	goto at
p:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	fH = *I(p.Add(a, v(u(c))+356))
	L = *I(p.Add(a, v(u(c))+352))
	aN = fH - L
	b2 = bW - aN
	if aN == 0 {
		goto bs
	}
	base.MemoryCopy(m, b2, L, aN)
bs:
	*I(p.Add(a, v(u(c))+368)) = L
	*I(p.Add(a, v(u(c))+352)) = b2
	b3 = bW + 64
	*I(p.Add(a, v(u(c))+356)) = b3
	*I(p.Add(a, v(u(c))+372)) = L
	*I(p.Add(a, v(u(c))+364)) = L
	fI = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = bV
	*I(p.Add(a, v(u(c))+376)) = fI
	y = c + 364
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if b4 == b5 {
		goto bt
	}
	b6 = b5
bu:
	b7 = b6 + -64
	*I(p.Add(a, v(u(y))+8)) = b7
	Fn45542(m, b7)
	a = m.M
	b8 = *I(p.Add(a, v(u(y))+8))
	if b4 != b8 {
		b6 = b8
		goto bu
	}
bt:
	aO = *I(p.Add(a, u(y)))
	if aO == 0 {
		goto bv
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Fn9018(m, aO, fJ-aO)
	a = m.M
bv:
	b9 = b3
	goto bi
g:
	fu = i(m.ExcTag)
	hh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fv = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	if -1 < fv {
		goto bw
	}
	fw = *I(p.Add(a, v(u(f))+44))
	fx = *I(p.Add(a, v(u(f))+52))
	Fn9018(m, fw, fx&2147483647)
	a = m.M
bw:
	fy = i(*S(p.Add(a, v(u(f))+39)))
	if -1 < fy {
		goto bx
	}
	fz = *I(p.Add(a, v(u(f))+28))
	fA = *I(p.Add(a, v(u(f))+36))
	Fn9018(m, fz, fA&2147483647)
	a = m.M
bx:
	fB = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < fB {
		goto by
	}
	fC = *I(p.Add(a, v(u(f))+12))
	fD = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, fC, fD&2147483647)
	a = m.M
by:
	fE = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < fE {
		goto bz
	}
	fF = *I(p.Add(a, u(f)))
	fG = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, fF, fG&2147483647)
	a = m.M
bz:
	{
		m.ExcTag = u(fu)
		m.ExcVals[0] = v(hh)
		m.ExcPending = 1
	}
	z = r
	g = e
	goto a
a8:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	eC = *I(p.Add(a, v(u(c))+84))
	Fn7948(m, c+16, eB, eC)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto g
	}
	goto a9
q:
	e3 = i(m.ExcTag)
	hd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < e4 {
		goto bA
	}
	e5 = *I(p.Add(a, v(u(c))+16))
	e6 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, e5, e6&2147483647)
	a = m.M
bA:
	{
		m.ExcTag = u(e3)
		m.ExcVals[0] = v(hd)
		m.ExcPending = 1
	}
	goto g
ba:
	eG = *I(p.Add(a, v(u(c))+92))
	eH = *I(p.Add(a, v(u(c))+96))
	Fn7948(m, a0, eG, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto q
	}
	goto bb
r:
	eZ = i(m.ExcTag)
	hc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < e0 {
		goto bB
	}
	e1 = *I(p.Add(a, v(u(c))+28))
	e2 = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, e1, e2&2147483647)
	a = m.M
bB:
	{
		m.ExcTag = u(eZ)
		m.ExcVals[0] = v(hc)
		m.ExcPending = 1
	}
	goto q
bc:
	eM = *I(p.Add(a, v(u(c))+108))
	eN = *I(p.Add(a, v(u(c))+112))
	Fn7948(m, a1, eM, eN)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto r
	}
	goto bd
be:
	eS = *I(p.Add(a, v(u(c))+124))
	eT = *I(p.Add(a, v(u(c))+128))
	Fn7948(m, a2, eS, eT)
	a = m.M
	eU = m.ExcPending
	if eU == 0 {
		goto bf
	}
	eV = i(m.ExcTag)
	hb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < eW {
		goto bC
	}
	eX = *I(p.Add(a, v(u(c))+44))
	eY = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, eX, eY&2147483647)
	a = m.M
bC:
	{
		m.ExcTag = u(eV)
		m.ExcVals[0] = v(hb)
		m.ExcPending = 1
	}
	goto r
d:
	fh = i(m.ExcTag)
	hg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 16
	fi = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 55, 1))))
	if -1 < fi {
		goto bD
	}
	fj = *I(p.Add(a, v(u(h))+44))
	fk = *I(p.Add(a, v(u(h))+52))
	Fn9018(m, fj, fk&2147483647)
	a = m.M
bD:
	fl = i(*S(p.Add(a, v(u(h))+39)))
	if -1 < fl {
		goto bE
	}
	fm = *I(p.Add(a, v(u(h))+28))
	fn = *I(p.Add(a, v(u(h))+36))
	Fn9018(m, fm, fn&2147483647)
	a = m.M
bE:
	fo = i(*S(p.Add(a, v(u(h))+23)))
	if -1 < fo {
		goto bF
	}
	fp = *I(p.Add(a, v(u(h))+12))
	fq = *I(p.Add(a, v(u(h))+20))
	Fn9018(m, fp, fq&2147483647)
	a = m.M
bF:
	fr = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < fr {
		goto bG
	}
	fs = *I(p.Add(a, u(h)))
	ft = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, fs, ft&2147483647)
	a = m.M
bG:
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(hg)
		m.ExcPending = 1
	}
	goto g
bg:
	bQ = *I(p.Add(a, v(u(c))+352))
	bR = ae - bQ
	aK = bR>>6 + 1
	if u(aK) < 67108864 {
		goto bH
	}
	Fn45539(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto d
	}
	goto p
bh:
	e9 = i(m.ExcTag)
	he = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = ae
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(he)
		m.ExcPending = 1
	}
	goto d
bH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = c + 352
	bS = bP - bQ
	bT = bS >> 5
	if u(aK) < u(bT) {
		goto bI
	}
	bU = aK
bJ:
	if u(bS) < 2147483584 {
		goto bK
	}
	K = 67108863
bL:
	if K != 0 {
		goto bM
	}
	af = 0
bN:
	*I(p.Add(a, v(u(c))+364)) = af
	aL = af + bR
	*I(p.Add(a, v(u(c))+372)) = aL
	bV = af + K<<6
	*I(p.Add(a, v(u(c))+376)) = bV
	*I(p.Add(a, v(u(c))+368)) = aL
	bW = Fn45519(m, aL, c+16)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto bO
	}
	goto br
bM:
	if u(K) < 67108864 {
		goto bP
	}
	Fn9770(m)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto d
	}
	goto p
bI:
	bU = bT
	goto bJ
bK:
	K = bU
	goto bL
bP:
	fc = Fn9012(m, K<<6)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto d
	}
	af = fc
	goto bN
bO:
	ff = i(m.ExcTag)
	hf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = c + 364
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if bX == bY {
		goto bQ
	}
	bZ = bY
bR:
	b0 = bZ + -64
	*I(p.Add(a, v(u(x))+8)) = b0
	Fn45542(m, b0)
	a = m.M
	b1 = *I(p.Add(a, v(u(x))+8))
	if bX != b1 {
		bZ = b1
		goto bR
	}
bQ:
	aM = *I(p.Add(a, u(x)))
	if aM == 0 {
		goto bS
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	Fn9018(m, aM, fg-aM)
	a = m.M
bS:
	{
		m.ExcTag = u(ff)
		m.ExcVals[0] = v(hf)
		m.ExcPending = 1
	}
	goto d
}
func Fn48141(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, d, c, ae, af, ag, f, ah, ai, W, g, aj, ak, X, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, h i
	var aB, aC, Y, l, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, n, aV, o, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, q, a8, a9, Z, r, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s, bs, bt, aa i
	var t, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, w, bM, bN, ab, x, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, y, b6, z, b7, b8, b9 i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, A, cj, B, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, ct, cu, cv, C, cw, D, cx, cy, cz, cA, cB i
	var cC, cD, cE, cF, cG, cH, cI, E, cJ, F, cK, cL, cM, cN, cO, cP i
	var cQ, cR, cS, cT, cU, cV, G, cW, H, cX, cY, cZ, c0, c1, c2, c3 i
	var c4, c5, c6, c7, c8, K, c9, L, da, db, dc, dd, de, df, dg, dh i
	var di, dj, dk, dl, N, dm, dn, do, dp, dq, dr, ds, O, dt, du, dv i
	var dw, dx, dy, dz, P, dA, dB, dC, dD, dE, dF, dG, Q, dH, dI, dJ i
	var dK, dL, dM, dN, R, dO, dP, dQ, dR, dS, dT, dU, T, dV, ac, dW i
	var dX, dY, dZ, d0, d1, U, d2, d3, d4, d5, d6, d7, d8, e, d9, ea i
	var eb, ec, ed, ee, ef, eg i
	var V, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev j
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL j
	var eM, eN, eO, eP, eQ, eR j
	_ = af
	ad = m.G0
	b = ad - 48
	m.G0 = b
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = V
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	d = l0 + 44
	base.MemoryFill(m, d, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11031248
	c = l0 + 4
	Fn48142(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn12400(m, l0+8, 18388860)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = Fn11138(m, b+36, 895344)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if ai != 0 {
		goto s
	}
	W = 9359917
t:
	g = Fn11138(m, b+12, W)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	Fn48047(m, b+24, 405052, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	X = 0
	Fn48023(m, c, X, f, b+24, X)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto u
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < av {
		goto v
	}
	aw = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aw)
	a = m.M
v:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ax {
		goto w
	}
	ay = *I(p.Add(a, u(g)))
	Fn9058(m, ay)
	a = m.M
w:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto x
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
x:
	h = Fn11138(m, b+36, 1011216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, k[33]))
	if aC != 0 {
		goto y
	}
	Y = 9359917
z:
	l = Fn11138(m, b+12, Y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	Fn48047(m, b+24, 405256, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	Fn48023(m, c, 1, h, b+24, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto A
	}
	aP = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < aP {
		goto B
	}
	aQ = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aQ)
	a = m.M
B:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto C
	}
	aS = *I(p.Add(a, u(l)))
	Fn9058(m, aS)
	a = m.M
C:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aT {
		goto D
	}
	aU = *I(p.Add(a, u(h)))
	Fn9058(m, aU)
	a = m.M
D:
	n = Fn11138(m, b+36, 928345)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = Fn11138(m, b+24, 928333)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto f
	}
	Fn48023(m, c, 2, n, o, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto E
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a4 {
		goto F
	}
	a5 = *I(p.Add(a, u(o)))
	Fn9058(m, a5)
	a = m.M
F:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a6 {
		goto G
	}
	a7 = *I(p.Add(a, u(n)))
	Fn9058(m, a7)
	a = m.M
G:
	q = Fn11138(m, b+36, 895551)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, k[33]))
	if a9 != 0 {
		goto H
	}
	Z = 9359917
I:
	r = Fn11138(m, b+12, Z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto g
	}
	Fn48047(m, b+24, 405052, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto h
	}
	Fn48023(m, c, 3, q, b+24, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto J
	}
	bm = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bm {
		goto K
	}
	bn = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bn)
	a = m.M
K:
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bo {
		goto L
	}
	bp = *I(p.Add(a, u(r)))
	Fn9058(m, bp)
	a = m.M
L:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bq {
		goto M
	}
	br = *I(p.Add(a, u(q)))
	Fn9058(m, br)
	a = m.M
M:
	s = Fn11138(m, b+36, 1011877)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, k[33]))
	if bt != 0 {
		goto N
	}
	aa = 9359917
O:
	t = Fn11138(m, b+12, aa)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto i
	}
	Fn48047(m, b+24, 405256, t)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto j
	}
	Fn48023(m, c, 4, s, b+24, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto P
	}
	bG = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bG {
		goto Q
	}
	bH = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bH)
	a = m.M
Q:
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bI {
		goto R
	}
	bJ = *I(p.Add(a, u(t)))
	Fn9058(m, bJ)
	a = m.M
R:
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bK {
		goto S
	}
	bL = *I(p.Add(a, u(s)))
	Fn9058(m, bL)
	a = m.M
S:
	w = Fn11138(m, b+36, 930565)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, k[33]))
	if bN != 0 {
		goto T
	}
	ab = 9359917
U:
	x = Fn11138(m, b+12, ab)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto k
	}
	Fn48047(m, b+24, 405247, x)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto l
	}
	Fn48023(m, c, 5, w, b+24, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto V
	}
	b0 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < b0 {
		goto W
	}
	b1 = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, b1)
	a = m.M
W:
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < b2 {
		goto X
	}
	b3 = *I(p.Add(a, u(x)))
	Fn9058(m, b3)
	a = m.M
X:
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < b4 {
		goto Y
	}
	b5 = *I(p.Add(a, u(w)))
	Fn9058(m, b5)
	a = m.M
Y:
	y = Fn11138(m, b+36, 929411)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	z = Fn11138(m, b+24, 323792)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto m
	}
	Fn48023(m, c, 6, y, z, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto Z
	}
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cf {
		goto aa
	}
	cg = *I(p.Add(a, u(z)))
	Fn9058(m, cg)
	a = m.M
aa:
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < ch {
		goto ab
	}
	ci = *I(p.Add(a, u(y)))
	Fn9058(m, ci)
	a = m.M
ab:
	A = Fn11138(m, b+36, 848329)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	B = Fn11138(m, b+24, 265249)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto n
	}
	Fn48023(m, c, 7, A, B, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto ac
	}
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < cs {
		goto ad
	}
	ct = *I(p.Add(a, u(B)))
	Fn9058(m, ct)
	a = m.M
ad:
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < cu {
		goto ae
	}
	cv = *I(p.Add(a, u(A)))
	Fn9058(m, cv)
	a = m.M
ae:
	C = Fn11138(m, b+36, 774922)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	D = Fn11138(m, b+24, 774910)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto o
	}
	Fn48023(m, c, 8, C, D, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto af
	}
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cF {
		goto ag
	}
	cG = *I(p.Add(a, u(D)))
	Fn9058(m, cG)
	a = m.M
ag:
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cH {
		goto ah
	}
	cI = *I(p.Add(a, u(C)))
	Fn9058(m, cI)
	a = m.M
ah:
	E = Fn11138(m, b+36, 1011848)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	F = Fn11138(m, b+24, 1011836)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto p
	}
	Fn48023(m, c, 9, E, F, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto ai
	}
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cS {
		goto aj
	}
	cT = *I(p.Add(a, u(F)))
	Fn9058(m, cT)
	a = m.M
aj:
	cU = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cU {
		goto ak
	}
	cV = *I(p.Add(a, u(E)))
	Fn9058(m, cV)
	a = m.M
ak:
	G = Fn11138(m, b+36, 930437)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	H = Fn11138(m, b+24, 930425)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto q
	}
	Fn48023(m, c, 10, G, H, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto al
	}
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < c5 {
		goto am
	}
	c6 = *I(p.Add(a, u(H)))
	Fn9058(m, c6)
	a = m.M
am:
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < c7 {
		goto an
	}
	c8 = *I(p.Add(a, u(G)))
	Fn9058(m, c8)
	a = m.M
an:
	K = Fn11138(m, b+36, 929383)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	L = Fn11138(m, b+24, 929371)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto r
	}
	Fn48023(m, c, 11, K, L, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto ao
	}
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < di {
		goto ap
	}
	dj = *I(p.Add(a, u(L)))
	Fn9058(m, dj)
	a = m.M
ap:
	dk = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < dk {
		goto aq
	}
	dl = *I(p.Add(a, u(K)))
	Fn9058(m, dl)
	a = m.M
aq:
	N = Fn11138(m, b+36, 311907)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn25388(m, d, N)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto ar
	}
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < dr {
		goto as
	}
	ds = *I(p.Add(a, u(N)))
	Fn9058(m, ds)
	a = m.M
as:
	O = Fn11138(m, b+36, 458956)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn25388(m, d, O)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto at
	}
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dy {
		goto au
	}
	dz = *I(p.Add(a, u(O)))
	Fn9058(m, dz)
	a = m.M
au:
	P = Fn11138(m, b+36, 455897)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn25388(m, d, P)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto av
	}
	dF = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < dF {
		goto aw
	}
	dG = *I(p.Add(a, u(P)))
	Fn9058(m, dG)
	a = m.M
aw:
	Q = Fn11138(m, b+36, 107780)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn25388(m, d, Q)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto ax
	}
	dM = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < dM {
		goto ay
	}
	dN = *I(p.Add(a, u(Q)))
	Fn9058(m, dN)
	a = m.M
ay:
	R = Fn11138(m, b+36, 458284)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn25388(m, d, R)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto az
	}
	dT = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < dT {
		goto aA
	}
	dU = *I(p.Add(a, u(R)))
	Fn9058(m, dU)
	a = m.M
aA:
	T = Fn11138(m, b+36, 1433054)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ac = l0 + 56
	Fn25388(m, ac, T)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto aB
	}
	d0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < d0 {
		goto aC
	}
	d1 = *I(p.Add(a, u(T)))
	Fn9058(m, d1)
	a = m.M
aC:
	U = Fn11138(m, b+36, 1418050)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn25388(m, ac, U)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto aD
	}
	ef = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if -1 < ef {
		goto aE
	}
	eg = *I(p.Add(a, u(U)))
	Fn9058(m, eg)
	a = m.M
aE:
	m.G0 = b + 48
	return l0
a:
	d7 = i(m.ExcTag)
	eR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11031296
	d8 = m.G0
	e = d8 - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	d9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < d9 {
		goto aF
	}
	ea = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, ea)
	a = m.M
aF:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 44
	Fn23093(m, e+12)
	a = m.M
	eb = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, eb)
	a = m.M
	ec = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, ec)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	ed = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < ed {
		goto aG
	}
	ee = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, ee)
	a = m.M
aG:
	m.G0 = e + 16
	{
		m.ExcTag = u(d7)
		m.ExcVals[0] = v(eR)
		m.ExcPending = 1
	}
	return 0
b:
	as = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < at {
		goto aH
	}
	au = *I(p.Add(a, u(f)))
	Fn9058(m, au)
	a = m.M
aH:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto a
s:
	W = 323968
	goto t
c:
	ap = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aq {
		goto aI
	}
	ar = *I(p.Add(a, u(g)))
	Fn9058(m, ar)
	a = m.M
aI:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto b
u:
	am = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < an {
		goto aJ
	}
	ao = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ao)
	a = m.M
aJ:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto c
d:
	aM = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aN {
		goto aK
	}
	aO = *I(p.Add(a, u(h)))
	Fn9058(m, aO)
	a = m.M
aK:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
	goto a
y:
	Y = 323968
	goto z
e:
	aJ = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aK {
		goto aL
	}
	aL = *I(p.Add(a, u(l)))
	Fn9058(m, aL)
	a = m.M
aL:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(el)
		m.ExcPending = 1
	}
	goto d
A:
	aG = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aH {
		goto aM
	}
	aI = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aI)
	a = m.M
aM:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	goto e
f:
	a1 = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a2 {
		goto aN
	}
	a3 = *I(p.Add(a, u(n)))
	Fn9058(m, a3)
	a = m.M
aN:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(eo)
		m.ExcPending = 1
	}
	goto a
E:
	aY = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aZ {
		goto aO
	}
	a0 = *I(p.Add(a, u(o)))
	Fn9058(m, a0)
	a = m.M
aO:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(en)
		m.ExcPending = 1
	}
	goto f
g:
	bj = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bk {
		goto aP
	}
	bl = *I(p.Add(a, u(q)))
	Fn9058(m, bl)
	a = m.M
aP:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto a
H:
	Z = 323968
	goto I
h:
	bg = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bh {
		goto aQ
	}
	bi = *I(p.Add(a, u(r)))
	Fn9058(m, bi)
	a = m.M
aQ:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(eq)
		m.ExcPending = 1
	}
	goto g
J:
	bd = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < be {
		goto aR
	}
	bf = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bf)
	a = m.M
aR:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
	goto h
i:
	bD = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bE {
		goto aS
	}
	bF = *I(p.Add(a, u(s)))
	Fn9058(m, bF)
	a = m.M
aS:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
N:
	aa = 323968
	goto O
j:
	bA = i(m.ExcTag)
	et = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bB {
		goto aT
	}
	bC = *I(p.Add(a, u(t)))
	Fn9058(m, bC)
	a = m.M
aT:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(et)
		m.ExcPending = 1
	}
	goto i
P:
	bx = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < by {
		goto aU
	}
	bz = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bz)
	a = m.M
aU:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto j
k:
	bX = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bY {
		goto aV
	}
	bZ = *I(p.Add(a, u(w)))
	Fn9058(m, bZ)
	a = m.M
aV:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
T:
	ab = 323968
	goto U
l:
	bU = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bV {
		goto aW
	}
	bW = *I(p.Add(a, u(x)))
	Fn9058(m, bW)
	a = m.M
aW:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto k
V:
	bR = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bS {
		goto aX
	}
	bT = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bT)
	a = m.M
aX:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto l
m:
	cc = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cd {
		goto aY
	}
	ce = *I(p.Add(a, u(y)))
	Fn9058(m, ce)
	a = m.M
aY:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto a
Z:
	b9 = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < ca {
		goto aZ
	}
	cb = *I(p.Add(a, u(z)))
	Fn9058(m, cb)
	a = m.M
aZ:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto m
n:
	cp = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < cq {
		goto a0
	}
	cr = *I(p.Add(a, u(A)))
	Fn9058(m, cr)
	a = m.M
a0:
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
ac:
	cm = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < cn {
		goto a1
	}
	co = *I(p.Add(a, u(B)))
	Fn9058(m, co)
	a = m.M
a1:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto n
o:
	cC = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cD {
		goto a2
	}
	cE = *I(p.Add(a, u(C)))
	Fn9058(m, cE)
	a = m.M
a2:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto a
af:
	cz = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cA {
		goto a3
	}
	cB = *I(p.Add(a, u(D)))
	Fn9058(m, cB)
	a = m.M
a3:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto o
p:
	cP = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cQ {
		goto a4
	}
	cR = *I(p.Add(a, u(E)))
	Fn9058(m, cR)
	a = m.M
a4:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto a
ai:
	cM = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cN {
		goto a5
	}
	cO = *I(p.Add(a, u(F)))
	Fn9058(m, cO)
	a = m.M
a5:
	{
		m.ExcTag = u(cM)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto p
q:
	c2 = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < c3 {
		goto a6
	}
	c4 = *I(p.Add(a, u(G)))
	Fn9058(m, c4)
	a = m.M
a6:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto a
al:
	cZ = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < c0 {
		goto a7
	}
	c1 = *I(p.Add(a, u(H)))
	Fn9058(m, c1)
	a = m.M
a7:
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto q
r:
	df = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dg = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < dg {
		goto a8
	}
	dh = *I(p.Add(a, u(K)))
	Fn9058(m, dh)
	a = m.M
a8:
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	goto a
ao:
	dc = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < dd {
		goto a9
	}
	de = *I(p.Add(a, u(L)))
	Fn9058(m, de)
	a = m.M
a9:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto r
ar:
	do = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dp = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < dp {
		goto ba
	}
	dq = *I(p.Add(a, u(N)))
	Fn9058(m, dq)
	a = m.M
ba:
	{
		m.ExcTag = u(do)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	goto a
at:
	dv = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dw {
		goto bb
	}
	dx = *I(p.Add(a, u(O)))
	Fn9058(m, dx)
	a = m.M
bb:
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto a
av:
	dC = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < dD {
		goto bc
	}
	dE = *I(p.Add(a, u(P)))
	Fn9058(m, dE)
	a = m.M
bc:
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto a
ax:
	dJ = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dK = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < dK {
		goto bd
	}
	dL = *I(p.Add(a, u(Q)))
	Fn9058(m, dL)
	a = m.M
bd:
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto a
az:
	dQ = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dR = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < dR {
		goto be
	}
	dS = *I(p.Add(a, u(R)))
	Fn9058(m, dS)
	a = m.M
be:
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto a
aB:
	dX = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dY = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < dY {
		goto bf
	}
	dZ = *I(p.Add(a, u(T)))
	Fn9058(m, dZ)
	a = m.M
bf:
	{
		m.ExcTag = u(dX)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto a
aD:
	d4 = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if -1 < d5 {
		goto bg
	}
	d6 = *I(p.Add(a, u(U)))
	Fn9058(m, d6)
	a = m.M
bg:
	{
		m.ExcTag = u(d4)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto a
}
func Fn51284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, b, bd, c, be, d, bf, bg, bh, l, bi, X, bj, Y, bk, bl i
	var bm, bn, bo, n, bp, Z, bq, aa, br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, o, bL, ab, bM i
	var ac, bN, bO, bP, bQ, bR, bS, bT, bU, q, bV, ad, bW, ae, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, r, ca, af, cb, ag i
	var cc, cd, ce, cf, cg, ch, ci, s, cj, ah, ck, ai, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE i
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU i
	var cV, cW, cX, cY, cZ, t, c0, aj, c1, ak, c2, c3, c4, c5, c6, c7 i
	var c8, w, c9, al, da, am, db, dc, dd, de, df, dg, dh, di, dj, dk i
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, x, dw, an, dx, ao i
	var dy, dz, dA, dB, dC, dD, dE, y, dF, ap, dG, aq, dH, dI, dJ, dK i
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, N i
	var d0, ar, as, e, O, at, d1, d2, au, d3, d4, d5, d6, z, d7, av i
	var d8, aw, d9, ea, eb, ec, ed, ee, ef, eg, eh, ax, A, ei, ay, az i
	var ej, ek, el, em, en, eo, ep, eq, er, es, P, et, aA, aB, f, Q i
	var aC, eu, ev, aD, ew, ex, ey, ez, C, eA, aE, eB, aF, eC, eD, eE i
	var eF, eG, eH, eI, eJ, eK, aG, D, eL, aH, aI, eM, eN, eO, eP, eQ i
	var eR, eS, eT, eU, eV, R, eW, aJ, aK, g, T, aL, eX, eY, aM, eZ i
	var e0, e1, e2, E, e3, aN, e4, aO, e5, e6, e7, e8, e9, fa, fb, fc i
	var fd, aP, F, fe, aQ, aR, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo i
	var U, fp, aS, aT, h, V, aU, fq, fr, aV, fs, ft, fu, fv, G, fw i
	var aW, fx, aX, fy, fz, fA, fB, fC, fD, fE, fF, fG, aY, H, fH, aZ i
	var a0, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, W, fS, a1, a2, k i
	var a3, fT, fU, a4, fV, fW, a5, fX, fY, fZ, f0, K, f1, a6, f2, a7 i
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, a8, L, gc, a9, ba, gd, ge i
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, bb, gr, gs, gt, gu i
	var gv, gw, gx, gy, gz i
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bi, bp, bL, bV, ca, cj, c0, c9, dw, dF, dR, d7, eb, ei, ep, eA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eE, eL, eS, e3, e7, fe, fl, fw, fA, fH, fO, f1, f5, gc, gd, gf
	_, _, _ = gj, gu, gw
	bc = m.G0
	b = bc - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = 0
	Fn48778(m, l0, b+160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	c = Fn23158(m, b+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	d = c + 8
	bf = Fn9639(m, d, 1509738, 16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *I(p.Add(a, v(u(b))+160))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	bi = base.B2i32(l < 0)
	if l < 0 {
		goto j
	}
	X = b + 160
k:
	bj = *I(p.Add(a, v(u(b))+164))
	if l < 0 {
		goto l
	}
	Y = l
m:
	bk = Fn9639(m, bf, X, Y)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = Fn9639(m, bk, 1544430, 10)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	bp = base.B2i32(n < 0)
	if n < 0 {
		goto n
	}
	Z = l0 + 136
o:
	bq = *I(p.Add(a, v(u(l0))+140))
	if n < 0 {
		goto p
	}
	aa = n
q:
	br = Fn9639(m, bm, Z, aa)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = Fn9639(m, br, 1536772, 2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = Fn9639(m, bt, 1546353, 39)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	by = Fn8119(m, bv, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = Fn9639(m, by, 1536772, 2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = Fn9639(m, bA, 1547815, 19)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	bE = Fn8127(m, bC, gA)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = Fn9639(m, bE, 1536637, 3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = Fn9639(m, bG, 1537651, 11)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *I(p.Add(a, v(u(l0))+148))
	o = i(*S(p.Add(a, v(u(l0))+159)))
	bL = base.B2i32(o < 0)
	if o < 0 {
		goto r
	}
	ab = l0 + 148
s:
	bM = *I(p.Add(a, v(u(l0))+152))
	if o < 0 {
		goto t
	}
	ac = o
u:
	bN = Fn9639(m, bI, ab, ac)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	bP = Fn9639(m, bN, 1536772, 2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = Fn9639(m, bP, 1528814, 18)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	Fn46547(m, b, l0+164)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, u(b)))
	q = i(*S(p.Add(a, v(u(b))+11)))
	bV = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	ad = b
w:
	bW = *I(p.Add(a, v(u(b))+4))
	if q < 0 {
		goto x
	}
	ae = q
y:
	bX = Fn9639(m, bR, ad, ae)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn9639(m, bX, 1536772, 2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn9639(m, bZ, 1547945, 23)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	gB = *J(p.Add(a, v(u(l0))+128))
	b3 = Fn8127(m, b1, gB)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn9639(m, b3, 1536637, 3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn9639(m, b5, 1543474, 20)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(l0))+196))
	r = i(*S(p.Add(a, v(u(l0))+207)))
	ca = base.B2i32(r < 0)
	if r < 0 {
		goto z
	}
	af = l0 + 196
A:
	cb = *I(p.Add(a, v(u(l0))+200))
	if r < 0 {
		goto B
	}
	ag = r
C:
	cc = Fn9639(m, b7, af, ag)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn9639(m, cc, 1536772, 2)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn9639(m, ce, 1543443, 30)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, v(u(l0))+208))
	s = i(*S(p.Add(a, v(u(l0))+219)))
	cj = base.B2i32(s < 0)
	if s < 0 {
		goto D
	}
	ah = l0 + 208
E:
	ck = *I(p.Add(a, v(u(l0))+212))
	if s < 0 {
		goto F
	}
	ai = s
G:
	cl = Fn9639(m, cg, ah, ai)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn9639(m, cl, 1536772, 2)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn9639(m, cn, 1537947, 14)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, v(u(l0))+220))
	cs = Fn8117(m, cp, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn9639(m, cs, 1536772, 2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn9639(m, cu, 1536956, 16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = i(*B(p.Add(a, v(u(l0))+224)))
	cz = Fn8113(m, cw, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn9639(m, cz, 1536772, 2)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn9639(m, cB, 1547868, 20)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	cF = Fn8127(m, cD, gC)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn9639(m, cF, 1536637, 3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn9639(m, cH, 1521922, 17)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, v(u(l0))+228))
	cM = Fn8117(m, cJ, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn9639(m, cM, 1536772, 2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn9639(m, cO, 1520120, 23)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *I(p.Add(a, v(u(l0))+256))
	cT = Fn8117(m, cQ, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn9639(m, cT, 1536772, 2)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn9639(m, cV, 1516832, 23)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, v(u(l0))+232))
	t = i(*S(p.Add(a, v(u(l0))+243)))
	c0 = base.B2i32(t < 0)
	if t < 0 {
		goto H
	}
	aj = l0 + 232
I:
	c1 = *I(p.Add(a, v(u(l0))+236))
	if t < 0 {
		goto J
	}
	ak = t
K:
	c2 = Fn9639(m, cX, aj, ak)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn9639(m, c2, 1536772, 2)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn9639(m, c4, 1550112, 28)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *I(p.Add(a, v(u(l0))+244))
	w = i(*S(p.Add(a, v(u(l0))+255)))
	c9 = base.B2i32(w < 0)
	if w < 0 {
		goto L
	}
	al = l0 + 244
M:
	da = *I(p.Add(a, v(u(l0))+248))
	if w < 0 {
		goto N
	}
	am = w
O:
	db = Fn9639(m, c6, al, am)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn9639(m, db, 1536772, 2)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn9639(m, dd, 1521901, 20)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *I(p.Add(a, v(u(l0))+260))
	di = Fn8117(m, df, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn9639(m, di, 1536772, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn9639(m, dk, 1520093, 26)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *I(p.Add(a, v(u(l0))+288))
	dp = Fn8117(m, dm, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn9639(m, dp, 1536772, 2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn9639(m, dr, 1516805, 26)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, v(u(l0))+264))
	x = i(*S(p.Add(a, v(u(l0))+275)))
	dw = base.B2i32(x < 0)
	if x < 0 {
		goto P
	}
	an = l0 + 264
Q:
	dx = *I(p.Add(a, v(u(l0))+268))
	if x < 0 {
		goto R
	}
	ao = x
S:
	dy = Fn9639(m, dt, an, ao)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = Fn9639(m, dy, 1536772, 2)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn9639(m, dA, 1550080, 31)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *I(p.Add(a, v(u(l0))+276))
	y = i(*S(p.Add(a, v(u(l0))+287)))
	dF = base.B2i32(y < 0)
	if y < 0 {
		goto T
	}
	ap = l0 + 276
U:
	dG = *I(p.Add(a, v(u(l0))+280))
	if y < 0 {
		goto V
	}
	aq = y
W:
	dH = Fn9639(m, dC, ap, aq)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = Fn9639(m, dH, 1536772, 2)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = Fn9639(m, dJ, 1538296, 14)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *I(p.Add(a, v(u(l0))+356))
	dO = *I(p.Add(a, v(u(l0))+352))
	dP = Fn8123(m, dL, (dN-dO)>>2)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = Fn9639(m, dP, 1529200, 3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dW = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < dW {
		goto X
	}
	dX = *I(p.Add(a, u(b)))
	Fn9058(m, dX)
	a = m.M
X:
	dY = *I(p.Add(a, u(l0)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 376, 4)))
	N = m.T0[dZ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if ar == as {
		goto Y
	}
	e = ar
Z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	if O != 0 {
		goto aa
	}
	at = 0
ab:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1+-20)), 0, 4)))
	au = at + d2
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4)))
	m.T0[d4].(func(*base.Module, i, i))(m, au, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto d
	}
	d6 = *I(p.Add(a, u(b)))
	z = i(*S(p.Add(a, v(u(b))+11)))
	d7 = base.B2i32(z < 0)
	if z < 0 {
		goto ac
	}
	av = b
ad:
	d8 = *I(p.Add(a, v(u(b))+4))
	if z < 0 {
		goto ae
	}
	aw = z
af:
	d9 = Fn9639(m, d, av, aw)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto d
	}
	eb = Fn9639(m, d9, 1509316, 3)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto d
	}
	eg = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < eg {
		goto ag
	}
	eh = *I(p.Add(a, u(b)))
	Fn9058(m, eh)
	a = m.M
ag:
	ax = e + 4
	A = *I(p.Add(a, v(u(N))+4))
	ei = base.B2i32(e == A)
	if e == A {
		goto ah
	}
	ay = ax
ai:
	if e == A {
		goto aj
	}
	az = ax
ak:
	if az != as {
		e = ay
		goto Z
	}
Y:
	ej = Fn9639(m, d, 1538438, 13)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	el = *I(p.Add(a, v(u(l0))+296))
	em = *I(p.Add(a, v(u(l0))+292))
	en = Fn8123(m, ej, (el-em)>>2)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	ep = Fn9639(m, en, 1529200, 3)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	er = *I(p.Add(a, u(l0)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 340, 4)))
	P = m.T0[es].(func(*base.Module, i) i)(m, l0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if aA == aB {
		goto al
	}
	f = aA
am:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	if Q != 0 {
		goto an
	}
	aC = 0
ao:
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu+-20)), 0, 4)))
	aD = aC + ev
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 4)))
	m.T0[ex].(func(*base.Module, i, i))(m, aD, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto e
	}
	ez = *I(p.Add(a, u(b)))
	C = i(*S(p.Add(a, v(u(b))+11)))
	eA = base.B2i32(C < 0)
	if C < 0 {
		goto ap
	}
	aE = b
aq:
	eB = *I(p.Add(a, v(u(b))+4))
	if C < 0 {
		goto ar
	}
	aF = C
as:
	eC = Fn9639(m, d, aE, aF)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto e
	}
	eE = Fn9639(m, eC, 1509316, 3)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto e
	}
	eJ = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < eJ {
		goto at
	}
	eK = *I(p.Add(a, u(b)))
	Fn9058(m, eK)
	a = m.M
at:
	aG = f + 4
	D = *I(p.Add(a, v(u(P))+4))
	eL = base.B2i32(f == D)
	if f == D {
		goto au
	}
	aH = aG
av:
	if f == D {
		goto aw
	}
	aI = aG
ax:
	if aI != aB {
		f = aH
		goto am
	}
al:
	eM = Fn9639(m, d, 1537983, 18)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	eO = *I(p.Add(a, v(u(l0))+320))
	eP = *I(p.Add(a, v(u(l0))+316))
	eQ = Fn8123(m, eM, (eO-eP)>>2)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	eS = Fn9639(m, eQ, 1529200, 3)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto b
	}
	eU = *I(p.Add(a, u(l0)))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 352, 4)))
	R = m.T0[eV].(func(*base.Module, i) i)(m, l0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if aJ == aK {
		goto ay
	}
	g = aJ
az:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	if T != 0 {
		goto aA
	}
	aL = 0
aB:
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(eX+-20)), 0, 4)))
	aM = aL + eY
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 4)))
	m.T0[e0].(func(*base.Module, i, i))(m, aM, b)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto f
	}
	e2 = *I(p.Add(a, u(b)))
	E = i(*S(p.Add(a, v(u(b))+11)))
	e3 = base.B2i32(E < 0)
	if E < 0 {
		goto aC
	}
	aN = b
aD:
	e4 = *I(p.Add(a, v(u(b))+4))
	if E < 0 {
		goto aE
	}
	aO = E
aF:
	e5 = Fn9639(m, d, aN, aO)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto f
	}
	e7 = Fn9639(m, e5, 1509316, 3)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto f
	}
	fc = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < fc {
		goto aG
	}
	fd = *I(p.Add(a, u(b)))
	Fn9058(m, fd)
	a = m.M
aG:
	aP = g + 4
	F = *I(p.Add(a, v(u(R))+4))
	fe = base.B2i32(g == F)
	if g == F {
		goto aH
	}
	aQ = aP
aI:
	if g == F {
		goto aJ
	}
	aR = aP
aK:
	if aR != aK {
		g = aQ
		goto az
	}
ay:
	ff = Fn9639(m, d, 1538064, 23)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	fh = *I(p.Add(a, v(u(l0))+416))
	fi = *I(p.Add(a, v(u(l0))+412))
	fj = Fn8123(m, ff, (fh-fi)>>2)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	fl = Fn9639(m, fj, 1529200, 3)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto b
	}
	fn = *I(p.Add(a, u(l0)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(fn)), 448, 4)))
	U = m.T0[fo].(func(*base.Module, i) i)(m, l0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if aS == aT {
		goto aL
	}
	h = aS
aM:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	if V != 0 {
		goto aN
	}
	aU = 0
aO:
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(fq+-20)), 0, 4)))
	aV = aU + fr
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 0, 4)))
	m.T0[ft].(func(*base.Module, i, i))(m, aV, b)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto g
	}
	fv = *I(p.Add(a, u(b)))
	G = i(*S(p.Add(a, v(u(b))+11)))
	fw = base.B2i32(G < 0)
	if G < 0 {
		goto aP
	}
	aW = b
aQ:
	fx = *I(p.Add(a, v(u(b))+4))
	if G < 0 {
		goto aR
	}
	aX = G
aS:
	fy = Fn9639(m, d, aW, aX)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto g
	}
	fA = Fn9639(m, fy, 1509316, 3)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto g
	}
	fF = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < fF {
		goto aT
	}
	fG = *I(p.Add(a, u(b)))
	Fn9058(m, fG)
	a = m.M
aT:
	aY = h + 4
	H = *I(p.Add(a, v(u(U))+4))
	fH = base.B2i32(h == H)
	if h == H {
		goto aU
	}
	aZ = aY
aV:
	if h == H {
		goto aW
	}
	a0 = aY
aX:
	if a0 != aT {
		h = aZ
		goto aM
	}
aL:
	fI = Fn9639(m, d, 1538240, 14)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	fK = *I(p.Add(a, v(u(l0))+392))
	fL = *I(p.Add(a, v(u(l0))+388))
	fM = Fn8123(m, fI, (fK-fL)>>2)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto b
	}
	fO = Fn9639(m, fM, 1529200, 3)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto b
	}
	fQ = *I(p.Add(a, u(l0)))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(fQ)), 408, 4)))
	W = m.T0[fR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if a1 == a2 {
		goto aY
	}
	k = a1
aZ:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(fT+-164)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	a4 = a3 + fU
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV+-20)), 0, 4)))
	a5 = a4 + fW
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	m.T0[fY].(func(*base.Module, i, i))(m, a5, b)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto h
	}
	f0 = *I(p.Add(a, u(b)))
	K = i(*S(p.Add(a, v(u(b))+11)))
	f1 = base.B2i32(K < 0)
	if K < 0 {
		goto a0
	}
	a6 = b
a1:
	f2 = *I(p.Add(a, v(u(b))+4))
	if K < 0 {
		goto a2
	}
	a7 = K
a3:
	f3 = Fn9639(m, d, a6, a7)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto h
	}
	f5 = Fn9639(m, f3, 1509316, 3)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto h
	}
	ga = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ga {
		goto a4
	}
	gb = *I(p.Add(a, u(b)))
	Fn9058(m, gb)
	a = m.M
a4:
	a8 = k + 4
	L = *I(p.Add(a, v(u(W))+4))
	gc = base.B2i32(k == L)
	if k == L {
		goto a5
	}
	a9 = a8
a6:
	if k == L {
		goto a7
	}
	ba = a8
a8:
	if ba != a2 {
		k = a9
		goto aZ
	}
aY:
	gd = Fn9639(m, d, 1529186, 2)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto b
	}
	gf = Fn9639(m, d, 10484, 2)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto b
	}
	Fn23159(m, b, c+12, b+175)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	gp = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < gp {
		goto a9
	}
	gq = *I(p.Add(a, u(l1)))
	Fn9058(m, gq)
	a = m.M
a9:
	gL = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l1))) = gL
	bb = 8
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(b+bb)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+bb)), 0, 4))) = gr
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	gs = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < gs {
		goto ba
	}
	gt = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, gt)
	a = m.M
ba:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	gu = Fn8423(m, c+16)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto i
	}
	gw = Fn8075(m, c+64)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto i
	}
	gy = i(*S(p.Add(a, v(u(b))+171)))
	if -1 < gy {
		goto bb
	}
	gz = *I(p.Add(a, v(u(b))+160))
	Fn9058(m, gz)
	a = m.M
bb:
	m.G0 = b + 176
	return
c:
	gl = i(m.ExcTag)
	gK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	gm = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < gm {
		goto bc
	}
	gn = *I(p.Add(a, v(u(b))+160))
	Fn9058(m, gn)
	a = m.M
bc:
	{
		m.ExcTag = u(gl)
		m.ExcVals[0] = v(gK)
		m.ExcPending = 1
	}
i:
	return
b:
	gi = i(m.ExcTag)
	gJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	gj = Fn23160(m, c)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto c
	}
	{
		m.ExcTag = u(gi)
		m.ExcVals[0] = v(gJ)
		m.ExcPending = 1
	}
	goto c
j:
	X = bh
	goto k
l:
	Y = bj
	goto m
n:
	Z = bo
	goto o
p:
	aa = bq
	goto q
r:
	ab = bK
	goto s
t:
	ac = bM
	goto u
a:
	dT = i(m.ExcTag)
	gD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dU = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < dU {
		goto bd
	}
	dV = *I(p.Add(a, u(b)))
	Fn9058(m, dV)
	a = m.M
bd:
	{
		m.ExcTag = u(dT)
		m.ExcVals[0] = v(gD)
		m.ExcPending = 1
	}
	goto b
v:
	ad = bU
	goto w
x:
	ae = bW
	goto y
z:
	af = b9
	goto A
B:
	ag = cb
	goto C
D:
	ah = ci
	goto E
F:
	ai = ck
	goto G
H:
	aj = cZ
	goto I
J:
	ak = c1
	goto K
L:
	al = c8
	goto M
N:
	am = da
	goto O
P:
	an = dv
	goto Q
R:
	ao = dx
	goto S
T:
	ap = dE
	goto U
V:
	aq = dG
	goto W
d:
	ed = i(m.ExcTag)
	gE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ee = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ee {
		goto be
	}
	ef = *I(p.Add(a, u(b)))
	Fn9058(m, ef)
	a = m.M
be:
	{
		m.ExcTag = u(ed)
		m.ExcVals[0] = v(gE)
		m.ExcPending = 1
	}
	goto b
aa:
	at = O + 32
	goto ab
ac:
	av = d6
	goto ad
ae:
	aw = d8
	goto af
ah:
	ay = e
	goto ai
aj:
	az = A
	goto ak
e:
	eG = i(m.ExcTag)
	gF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < eH {
		goto bf
	}
	eI = *I(p.Add(a, u(b)))
	Fn9058(m, eI)
	a = m.M
bf:
	{
		m.ExcTag = u(eG)
		m.ExcVals[0] = v(gF)
		m.ExcPending = 1
	}
	goto b
an:
	aC = Q + 32
	goto ao
ap:
	aE = ez
	goto aq
ar:
	aF = eB
	goto as
au:
	aH = f
	goto av
aw:
	aI = D
	goto ax
f:
	e9 = i(m.ExcTag)
	gG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < fa {
		goto bg
	}
	fb = *I(p.Add(a, u(b)))
	Fn9058(m, fb)
	a = m.M
bg:
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(gG)
		m.ExcPending = 1
	}
	goto b
aA:
	aL = T + 32
	goto aB
aC:
	aN = e2
	goto aD
aE:
	aO = e4
	goto aF
aH:
	aQ = g
	goto aI
aJ:
	aR = F
	goto aK
g:
	fC = i(m.ExcTag)
	gH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < fD {
		goto bh
	}
	fE = *I(p.Add(a, u(b)))
	Fn9058(m, fE)
	a = m.M
bh:
	{
		m.ExcTag = u(fC)
		m.ExcVals[0] = v(gH)
		m.ExcPending = 1
	}
	goto b
aN:
	aU = V + 32
	goto aO
aP:
	aW = fv
	goto aQ
aR:
	aX = fx
	goto aS
aU:
	aZ = h
	goto aV
aW:
	a0 = H
	goto aX
h:
	f7 = i(m.ExcTag)
	gI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < f8 {
		goto bi
	}
	f9 = *I(p.Add(a, u(b)))
	Fn9058(m, f9)
	a = m.M
bi:
	{
		m.ExcTag = u(f7)
		m.ExcVals[0] = v(gI)
		m.ExcPending = 1
	}
	goto b
a0:
	a6 = f0
	goto a1
a2:
	a7 = f2
	goto a3
a5:
	a9 = k
	goto a6
a7:
	ba = L
	goto a8
}
func Fn52203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var be, d, bf, bg, t, w, k, ap, aq, L, bh, b, ar, q, as, cI i
	var cJ, cK, bi, cL, cM, r, cN, bj, cO, cP, cQ, cR, cS, f, e, s i
	var bk, cT, cU, bl, bm, cV, cW, cX, cY, bn, bo, cZ, z, c0, c1, c2 i
	var c3, c4, c5, c6, c7, at, c8, c9, da, db, dc, dd, bp, de, df, dg i
	var dh, au, bq, Y, av, aw, ax, ay, az, aA, di, dj, dk, Z, br, bs i
	var bt, dl, dm, aB, bu, bv, aa, aC, aD, aE, aF, aG, aH, dn, do, dp i
	var x, dq, dr, bw, bx, aI, A, by, aJ, bz, bA, aK, B, bB, ds, bC i
	var bD, ab, dt, bE, bF, bG, bH, bI, bJ, aL, du, dv, aM, aN, N, aO i
	var bK, aP, bL, bM, aQ, C, bN, dw, bO, bP, ac, dx, bQ, bR, bS, bT i
	var bU, bV, dy, bW, O, aR, aS, bX, bY, bZ, b0, aT, b1, dz, b2, dA i
	var aU, dB, b3, b4, aV, n, ad, b5, b6, b7, dC, aW, dD, dE, aX, aY i
	var P, aZ, b8, a0, b9, ca, dF, dG, c, cb, cc, dH, dI, cd, dJ, dK i
	var dL, dM, dN, g, ce, dO, dP, dQ, cf, dR, dS, dT, dU, dV, cg, dW i
	var dX, dY, ch, dZ, d0, d1, d2, d3, ci, cj, d4, ck, cl, d5, d6, cm i
	var d7, d8, cn, d9, ea, eb, ec, ed, Q, ee, ef, o, eg, eh, ei, ej i
	var D, ek, el, co, a1, em, en, E, cp, a2, eo, ep, a3, ae, af, cq i
	var R, eq, er, cr, ag, es, et, ah, a4, h, l, a5, cs, eu, ev, ct i
	var cu, ew, ex, ey, ez, cv, cw, eA, F, eB, eC, eD, eE, eF, eG, eH i
	var eI, y, eJ, a6, cx, a7, eK, eL, S, ai, a8, eM, eN, cy, a9, eO i
	var eP, T, aj, ak, cz, U, eQ, eR, cA, al, eS, eT, G, H, cB, eU i
	var eV, eW, eX, eY, eZ, e0, am, e1, e2, e3, cC, e4, e5, e6, V, e7 j
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, an, fj, fk, fl, fm j
	var fn, cD, fo, fp, fq, fr, fs, ft, fu, ba, fv, fw, fx, fy, fz, fA j
	var fB, bb, fC, fD, fE, fF, fG, fH, fI, bc, fJ, fK, fL, cE, ao, cF j
	var W, fM, fN, fO, cG, K, fP, fQ, fR, fS, fT, bd, fU, fV, fW, fX j
	var fY, fZ, cH, f0, f1, f2, X, f3, f4, f5, f6, f7, f8, f9, ga, gb j
	var gc, gd, ge j
	_, _, _ = dt, dx, dB
	be = l0
	d = l1
	bf = l2
	bg = l3
r:
	t = d + -24
	w = d + -16
	k = d + -8
	ap = be
	aq = bf
	L = bg
m:
	bh = L & 1
	b = ap
	ar = aq
s:
	q = (d - b) >> 3
	switch q {
	case 0, 1:
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if 23 < q {
		goto x
	}
	au = b + 8
	bq = base.B2i32(b == d) | base.B2i32(au == d)
	if L&1 == 0 {
		goto y
	}
	if bq != 0 {
		goto a
	}
	av = b
	ax = au
	az = 0
	Y = av
	aw = ax
	ay = az
z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	di = *I(p.Add(a, u(Y)))
	dj = Fn9471(m, aA, di)
	a = m.M
	if -1 < dj {
		goto A
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	Z = ay
B:
	br = b + Z
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(br+8)), 0, 8))) = fl
	if Z != 0 {
		goto C
	}
	aB = b
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = dk
	*I(p.Add(a, u(aB))) = aA
A:
	bu = 8
	bv = aw + bu
	if bv != d {
		av = aw
		ax = bv
		az = ay + bu
		Y = av
		aw = ax
		ay = az
		goto z
	}
a:
	return
E:
	Fn52203(m, b, H, Q, bh)
	a = m.M
	ap = G
	aq = Q
	L = 0
	goto m
n:
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	a6 = 0
F:
	cx = 8
	a7 = a6 + cx
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(b+a6+cx)), 0, 4)))
	eL = Fn9471(m, eK, y)
	a = m.M
	if eL < 0 {
		a6 = a7
		goto F
	}
	S = b + a7
	if a7 != 8 {
		goto G
	}
	ai = d
H:
	if u(ai) <= u(S) {
		T = ai
		goto o
	}
	a8 = ai + -8
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	eN = Fn9471(m, eM, y)
	a = m.M
	if 0 <= eN {
		ai = a8
		goto H
	}
	T = a8
o:
	if u(T) <= u(S) {
		G = S
		goto I
	}
	aj = S
	ak = T
J:
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(aj))) = gd
	*J(p.Add(a, u(ak))) = gc
	cz = aj
K:
	U = cz + 8
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	eR = Fn9471(m, eQ, y)
	a = m.M
	if eR < 0 {
		cz = U
		goto K
	}
	cA = ak
L:
	al = cA + -8
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	eT = Fn9471(m, eS, y)
	a = m.M
	if -1 < eT {
		cA = al
		goto L
	}
	if u(U) < u(al) {
		aj = U
		ak = al
		goto J
	}
	G = U
I:
	H = G + -8
	if b == H {
		goto M
	}
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(b))) = ge
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(G+-4)), 0, 4))) = eJ
	if u(S) < u(T) {
		goto i
	}
	cB = Fn52205(m, b, H)
	a = m.M
	eU = Fn52205(m, G, d)
	a = m.M
	if eU == 0 {
		goto N
	}
	if cB == 0 {
		be = b
		d = H
		bf = Q
		bg = L
		goto r
	}
	goto a
v:
	h = b + 8
	l = b + 16
	a5 = d + -8
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ev = Fn9471(m, cs, eu)
	a = m.M
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cu = Fn9471(m, ct, cs)
	a = m.M
	if ev < 0 {
		goto O
	}
	if -1 < cu {
		F = ct
		goto b
	}
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(h))) = f0
	*J(p.Add(a, u(l))) = cH
	ew = *I(p.Add(a, u(h)))
	ex = *I(p.Add(a, u(b)))
	ey = Fn9471(m, ew, ex)
	a = m.M
	if ey <= -1 {
		goto P
	}
	F = base.I32_wrap_i64(cH)
b:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	eC = Fn9471(m, eB, F)
	a = m.M
	if -1 < eC {
		goto j
	}
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	*J(p.Add(a, u(l))) = f7
	*J(p.Add(a, u(a5))) = f6
	eD = *I(p.Add(a, u(l)))
	eE = *I(p.Add(a, u(h)))
	eF = Fn9471(m, eD, eE)
	a = m.M
	if -1 < eF {
		goto j
	}
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	f9 = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(h))) = f9
	*J(p.Add(a, u(l))) = f8
	eG = *I(p.Add(a, u(h)))
	eH = *I(p.Add(a, u(b)))
	eI = Fn9471(m, eG, eH)
	a = m.M
	if -1 < eI {
		goto j
	}
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	gb = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(b))) = gb
	*J(p.Add(a, u(h))) = ga
j:
	goto a
w:
	f = b + 8
	e = b + 16
	s = b + 24
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cU = Fn9471(m, bk, cT)
	a = m.M
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bm = Fn9471(m, bl, bk)
	a = m.M
	if cU < 0 {
		goto Q
	}
	if -1 < bm {
		z = bl
		goto c
	}
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(f))) = e4
	*J(p.Add(a, u(e))) = cC
	cV = *I(p.Add(a, u(f)))
	cW = *I(p.Add(a, u(b)))
	cX = Fn9471(m, cV, cW)
	a = m.M
	if cX <= -1 {
		goto R
	}
	z = base.I32_wrap_i64(cC)
c:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	c1 = Fn9471(m, c0, z)
	a = m.M
	if -1 < c1 {
		goto k
	}
	fa = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	fb = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(e))) = fb
	*J(p.Add(a, u(s))) = fa
	c2 = *I(p.Add(a, u(e)))
	c3 = *I(p.Add(a, u(f)))
	c4 = Fn9471(m, c2, c3)
	a = m.M
	if -1 < c4 {
		goto k
	}
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	fd = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(f))) = fd
	*J(p.Add(a, u(e))) = fc
	c5 = *I(p.Add(a, u(f)))
	c6 = *I(p.Add(a, u(b)))
	c7 = Fn9471(m, c5, c6)
	a = m.M
	if -1 < c7 {
		goto k
	}
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ff = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(b))) = ff
	*J(p.Add(a, u(f))) = fe
k:
	at = d + -8
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	da = Fn9471(m, c8, c9)
	a = m.M
	if -1 < da {
		goto a
	}
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	fh = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(s))) = fh
	*J(p.Add(a, u(at))) = fg
	db = *I(p.Add(a, u(s)))
	dc = *I(p.Add(a, u(e)))
	dd = Fn9471(m, db, dc)
	a = m.M
	if -1 < dd {
		goto a
	}
	fi = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	an = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(e))) = an
	*J(p.Add(a, u(s))) = fi
	bp = base.I32_wrap_i64(an)
	de = *I(p.Add(a, u(f)))
	df = Fn9471(m, bp, de)
	a = m.M
	if -1 < df {
		goto a
	}
	fj = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(b))+16)) = fj
	*J(p.Add(a, v(u(b))+8)) = an
	dg = *I(p.Add(a, u(b)))
	dh = Fn9471(m, bp, dg)
	a = m.M
	if -1 < dh {
		goto a
	}
	fk = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+8)) = fk
	*J(p.Add(a, u(b))) = an
	return
u:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	cL = *I(p.Add(a, u(b)))
	cM = Fn9471(m, bi, cL)
	a = m.M
	r = d + -8
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bj = Fn9471(m, cN, bi)
	a = m.M
	if cM < 0 {
		goto S
	}
	if -1 < bj {
		goto a
	}
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	eY = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = eY
	*J(p.Add(a, u(r))) = eX
	cO = *I(p.Add(a, v(u(b))+8))
	cP = *I(p.Add(a, u(b)))
	cQ = Fn9471(m, cO, cP)
	a = m.M
	if -1 < cQ {
		goto a
	}
	eZ = *J(p.Add(a, v(u(b))+8))
	e0 = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+8)) = e0
	*J(p.Add(a, u(b))) = eZ
	return
t:
	as = d + -8
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cK = Fn9471(m, cI, cJ)
	a = m.M
	if -1 < cK {
		goto a
	}
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(b))) = eW
	*J(p.Add(a, u(as))) = eV
	return
S:
	am = *J(p.Add(a, u(b)))
	if !(-1 < bj) {
		e1 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(b))) = e1
		*J(p.Add(a, u(r))) = am
		return
	}
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = am
	*J(p.Add(a, u(b))) = e2
	cR = *I(p.Add(a, u(r)))
	cS = Fn9471(m, cR, base.I32_wrap_i64(am))
	a = m.M
	if -1 < cS {
		goto a
	}
	e3 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = e3
	*J(p.Add(a, u(r))) = am
	return
Q:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if -1 < bm {
		goto T
	}
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = e7
	*J(p.Add(a, u(e))) = V
	z = base.I32_wrap_i64(V)
	goto c
R:
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e6 = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(b))) = e6
	*J(p.Add(a, u(f))) = e5
	cY = *I(p.Add(a, u(e)))
	z = cY
	goto c
T:
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(b))) = e8
	*J(p.Add(a, u(f))) = V
	bn = *I(p.Add(a, u(e)))
	bo = base.I32_wrap_i64(V)
	cZ = Fn9471(m, bn, bo)
	a = m.M
	if -1 < cZ {
		z = bn
		goto c
	}
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(f))) = e9
	*J(p.Add(a, u(e))) = V
	z = bo
	goto c
x:
	if ar != 0 {
		goto U
	}
	if b == d {
		goto a
	}
	aI = i(u(q+-2) >> 1)
	A = aI
V:
	if aI < A {
		goto p
	}
	by = 3
	aJ = b + A<<(uint(by)%32)
	bz = 1
	bA = A << (uint(bz) % 32)
	aK = bA | bz
	B = b + aK<<(uint(by)%32)
	bB = bA + 2
	if bB < q {
		goto W
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bH = aK
	bI = B
	bJ = ds
X:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	du = Fn9471(m, bJ, aL)
	a = m.M
	if du < 0 {
		goto p
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	aN = bH
	aO = bI
	aP = aJ
	aM = aN
	N = aO
	bK = aP
Y:
	fn = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = fn
	if aI < aM {
		goto Z
	}
	bL = 1
	bM = aM << (uint(bL) % 32)
	aQ = bM | bL
	C = b + aQ<<3
	bN = bM + 2
	if bN < q {
		goto aa
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bT = aQ
	bU = C
	bV = dw
ab:
	dy = Fn9471(m, bV, aL)
	a = m.M
	if -1 < dy {
		aN = bT
		aO = bU
		aP = N
		aM = aN
		N = aO
		bK = aP
		goto Y
	}
Z:
	*I(p.Add(a, v(u(N))+4)) = dv
	*I(p.Add(a, u(N))) = aL
p:
	if A != 0 {
		A = A + -1
		goto V
	}
	bW = d
	O = q
ac:
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aR = 0
	aS = b
ad:
	bX = 1
	bY = aR << (uint(bX) % 32)
	bZ = bY | bX
	b0 = aS + aR<<3
	aT = b0 + 8
	b1 = bY + 2
	if b1 < O {
		goto ae
	}
	aV = bZ
	n = aT
af:
	fo = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = fo
	if aV <= i(u(O+-2)>>1) {
		aR = aV
		aS = n
		goto ad
	}
	ad = bW + -8
	if n != ad {
		goto ag
	}
	*J(p.Add(a, u(n))) = cD
l:
	if 2 < O {
		bW = ad
		O = O + -1
		goto ac
	}
	goto a
y:
	if bq != 0 {
		goto a
	}
	aC = b
	aE = au
	aG = b + -8
	aa = aC
	aD = aE
	aF = aG
ah:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	dn = *I(p.Add(a, u(aa)))
	do = Fn9471(m, aH, dn)
	a = m.M
	if -1 < do {
		goto ai
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	x = aF
aj:
	fm = *J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = fm
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	dr = Fn9471(m, aH, dq)
	a = m.M
	if dr < 0 {
		x = x + -8
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 4))) = dp
	*I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4))) = aH
ai:
	bw = 8
	bx = aD + bw
	if bx != d {
		aC = aD
		aE = bx
		aG = aF + bw
		aa = aC
		aD = aE
		aF = aG
		goto ah
	}
	goto a
ak:
	aB = bt + 8
	goto D
C:
	bs = Z + -8
	bt = bs + b
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	dm = Fn9471(m, aA, dl)
	a = m.M
	if dm < 0 {
		Z = bs
		goto B
	}
	goto ak
U:
	c = b + q<<2&-8
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if u(q) < 129 {
		goto al
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dI = Fn9471(m, cc, dH)
	a = m.M
	cd = Fn9471(m, cb, cc)
	a = m.M
	if dI < 0 {
		goto am
	}
	if -1 < cd {
		goto f
	}
	fr = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(c))) = fs
	*J(p.Add(a, u(k))) = fr
	dJ = *I(p.Add(a, u(c)))
	dK = *I(p.Add(a, u(b)))
	dL = Fn9471(m, dJ, dK)
	a = m.M
	if -1 < dL {
		goto f
	}
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	fu = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = fu
	*J(p.Add(a, u(c))) = ft
f:
	g = c + -8
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	dP = Fn9471(m, ce, dO)
	a = m.M
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cf = Fn9471(m, dQ, ce)
	a = m.M
	if dP < 0 {
		goto an
	}
	if -1 < cf {
		goto g
	}
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(g))) = fz
	*J(p.Add(a, u(w))) = fy
	dR = *I(p.Add(a, u(g)))
	dS = *I(p.Add(a, v(u(b))+8))
	dT = Fn9471(m, dR, dS)
	a = m.M
	if -1 < dT {
		goto g
	}
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	fB = *J(p.Add(a, u(g)))
	*J(p.Add(a, v(u(b))+8)) = fB
	*J(p.Add(a, u(g))) = fA
g:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	dX = Fn9471(m, cg, dW)
	a = m.M
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ch = Fn9471(m, dY, cg)
	a = m.M
	if dX < 0 {
		goto ao
	}
	if -1 < ch {
		goto h
	}
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = fG
	*J(p.Add(a, u(t))) = fF
	dZ = *I(p.Add(a, v(u(c))+8))
	d0 = *I(p.Add(a, v(u(b))+16))
	d1 = Fn9471(m, dZ, d0)
	a = m.M
	if -1 < d1 {
		goto h
	}
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	fI = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(b))+16)) = fI
	*J(p.Add(a, v(u(c))+8)) = fH
h:
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, u(g)))
	d4 = Fn9471(m, ci, cj)
	a = m.M
	ck = *I(p.Add(a, v(u(c))+8))
	cl = Fn9471(m, ck, ci)
	a = m.M
	if d4 < 0 {
		goto ap
	}
	cE = *J(p.Add(a, u(c)))
	if -1 < cl {
		K = cE
		goto d
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = cE
	*J(p.Add(a, u(c))) = ao
	d5 = Fn9471(m, base.I32_wrap_i64(ao), cj)
	a = m.M
	if d5 <= -1 {
		goto aq
	}
	K = ao
d:
	fP = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = K
	*J(p.Add(a, u(c))) = fP
e:
	Q = ar + -1
	if bh == 0 {
		goto ar
	}
	ee = *I(p.Add(a, u(b)))
	y = ee
	goto n
W:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	ab = Fn9471(m, bC, bD)
	a = m.M
	dt = base.B2i32(ab < 0)
	if ab < 0 {
		goto as
	}
	bE = B
at:
	if ab < 0 {
		goto au
	}
	bF = aK
av:
	if ab < 0 {
		goto aw
	}
	bG = bC
ax:
	bH = bF
	bI = bE
	bJ = bG
	goto X
as:
	bE = B + 8
	goto at
au:
	bF = bB
	goto av
aw:
	bG = bD
	goto ax
aa:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ac = Fn9471(m, bO, bP)
	a = m.M
	dx = base.B2i32(ac < 0)
	if ac < 0 {
		goto ay
	}
	bQ = C
az:
	if ac < 0 {
		goto aA
	}
	bR = aQ
aB:
	if ac < 0 {
		goto aC
	}
	bS = bO
aD:
	bT = bR
	bU = bQ
	bV = bS
	goto ab
ay:
	bQ = C + 8
	goto az
aA:
	bR = bN
	goto aB
aC:
	bS = bP
	goto aD
ae:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	b2 = b0 + 16
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	aU = Fn9471(m, dz, dA)
	a = m.M
	dB = base.B2i32(aU < 0)
	if aU < 0 {
		goto aE
	}
	b3 = bZ
aF:
	if aU < 0 {
		goto aG
	}
	b4 = aT
aH:
	aV = b3
	n = b4
	goto af
aE:
	b3 = b1
	goto aF
aG:
	b4 = b2
	goto aH
ag:
	fp = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(n))) = fp
	*J(p.Add(a, u(ad))) = cD
	b5 = (n - b + 8) >> 3
	if b5 < 2 {
		goto l
	}
	b6 = i(u(b5+-2) >> 1)
	b7 = b + b6<<3
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	aW = *I(p.Add(a, u(n)))
	dD = Fn9471(m, dC, aW)
	a = m.M
	if -1 < dD {
		goto l
	}
	dE = *I(p.Add(a, v(u(n))+4))
	aY = b6
	aZ = b7
	a0 = n
	aX = aY
	P = aZ
	b8 = a0
aI:
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = fq
	if aX == 0 {
		goto aJ
	}
	b9 = i(u(aX+-1) >> 1)
	ca = b + b9<<3
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	dG = Fn9471(m, dF, aW)
	a = m.M
	if dG < 0 {
		aY = b9
		aZ = ca
		a0 = P
		aX = aY
		P = aZ
		b8 = a0
		goto aI
	}
aJ:
	*I(p.Add(a, v(u(P))+4)) = dE
	*I(p.Add(a, u(P))) = aW
	goto l
al:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d8 = Fn9471(m, cm, d7)
	a = m.M
	cn = Fn9471(m, cb, cm)
	a = m.M
	if d8 < 0 {
		goto aK
	}
	if -1 < cn {
		goto e
	}
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(b))) = fR
	*J(p.Add(a, u(k))) = fQ
	d9 = *I(p.Add(a, u(b)))
	ea = *I(p.Add(a, u(c)))
	eb = Fn9471(m, d9, ea)
	a = m.M
	if -1 < eb {
		goto e
	}
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fT = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(c))) = fT
	*J(p.Add(a, u(b))) = fS
	goto e
am:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if -1 < cd {
		goto aL
	}
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(b))) = fv
aM:
	*J(p.Add(a, u(k))) = ba
	goto f
aL:
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = fw
	*J(p.Add(a, u(c))) = ba
	dM = *I(p.Add(a, u(k)))
	dN = Fn9471(m, dM, base.I32_wrap_i64(ba))
	a = m.M
	if -1 < dN {
		goto f
	}
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(c))) = fx
	goto aM
an:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if -1 < cf {
		goto aN
	}
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = fC
aO:
	*J(p.Add(a, u(w))) = bb
	goto g
aN:
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = fD
	*J(p.Add(a, u(g))) = bb
	dU = *I(p.Add(a, u(w)))
	dV = Fn9471(m, dU, base.I32_wrap_i64(bb))
	a = m.M
	if -1 < dV {
		goto g
	}
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(g))) = fE
	goto aO
ao:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if -1 < ch {
		goto aP
	}
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = fJ
aQ:
	*J(p.Add(a, u(t))) = bc
	goto h
aP:
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+16)) = fK
	*J(p.Add(a, v(u(c))+8)) = bc
	d2 = *I(p.Add(a, u(t)))
	d3 = Fn9471(m, d2, base.I32_wrap_i64(bc))
	a = m.M
	if -1 < d3 {
		goto h
	}
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = fL
	goto aQ
ap:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if -1 < cl {
		goto aR
	}
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, u(g))) = fM
	*J(p.Add(a, v(u(c))+8)) = W
	fN = *J(p.Add(a, u(c)))
	K = fN
	goto d
aq:
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(c))) = cF
	*J(p.Add(a, u(g))) = ao
	K = cF
	goto d
aR:
	fO = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(g))) = fO
	*J(p.Add(a, u(c))) = W
	d6 = Fn9471(m, ck, base.I32_wrap_i64(W))
	a = m.M
	if !(d6 <= -1) {
		K = W
		goto d
	}
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = W
	*J(p.Add(a, u(c))) = cG
	K = cG
	goto d
aK:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if -1 < cn {
		goto aS
	}
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(c))) = fU
aT:
	*J(p.Add(a, u(k))) = bd
	goto e
aS:
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(c))) = fV
	*J(p.Add(a, u(b))) = bd
	ec = *I(p.Add(a, u(k)))
	ed = Fn9471(m, ec, base.I32_wrap_i64(bd))
	a = m.M
	if -1 < ed {
		goto e
	}
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(b))) = fW
	goto aT
ar:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
	o = *I(p.Add(a, u(b)))
	eg = Fn9471(m, ef, o)
	a = m.M
	if eg < 0 {
		y = o
		goto n
	}
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ei = *I(p.Add(a, u(k)))
	ej = Fn9471(m, o, ei)
	a = m.M
	if ej < 0 {
		goto aU
	}
	D = b + 8
aV:
	if u(d) <= u(D) {
		E = D
		goto q
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	el = Fn9471(m, o, ek)
	a = m.M
	if -1 < el {
		D = D + 8
		goto aV
	}
	E = D
q:
	if u(d) <= u(E) {
		a3 = d
		goto aW
	}
	cp = d
aX:
	a2 = cp + -8
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	ep = Fn9471(m, o, eo)
	a = m.M
	if ep < 0 {
		cp = a2
		goto aX
	}
	a3 = a2
aW:
	if u(a3) <= u(E) {
		ah = E
		goto aY
	}
	ae = E
	af = a3
aZ:
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, u(ae))) = fY
	*J(p.Add(a, u(af))) = fX
	cq = ae
a0:
	R = cq + 8
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	er = Fn9471(m, o, eq)
	a = m.M
	if -1 < er {
		cq = R
		goto a0
	}
	cr = af
a1:
	ag = cr + -8
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	et = Fn9471(m, o, es)
	a = m.M
	if et < 0 {
		cr = ag
		goto a1
	}
	if u(R) < u(ag) {
		ae = R
		af = ag
		goto aZ
	}
	ah = R
aY:
	a4 = ah + -8
	if b == a4 {
		goto a2
	}
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	*J(p.Add(a, u(b))) = fZ
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+-4)), 0, 4))) = eh
	ap = ah
	aq = Q
	L = 0
	goto m
aU:
	co = b
a3:
	a1 = co + 8
	em = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	en = Fn9471(m, o, em)
	a = m.M
	if 0 <= en {
		co = a1
		goto a3
	}
	E = a1
	goto q
O:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if -1 < cu {
		goto a4
	}
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(b))) = f3
	*J(p.Add(a, u(l))) = X
	F = base.I32_wrap_i64(X)
	goto b
P:
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	f2 = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(b))) = f2
	*J(p.Add(a, u(h))) = f1
	ez = *I(p.Add(a, u(l)))
	F = ez
	goto b
a4:
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(b))) = f4
	*J(p.Add(a, u(h))) = X
	cv = *I(p.Add(a, u(l)))
	cw = base.I32_wrap_i64(X)
	eA = Fn9471(m, cv, cw)
	a = m.M
	if -1 < eA {
		F = cv
		goto b
	}
	f5 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(h))) = f5
	*J(p.Add(a, u(l))) = X
	F = cw
	goto b
G:
	cy = d
a5:
	a9 = cy + -8
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	eP = Fn9471(m, eO, y)
	a = m.M
	if -1 < eP {
		cy = a9
		goto a5
	}
	T = a9
	goto o
i:
	goto E
N:
	if cB != 0 {
		b = G
		ar = Q
		goto s
	}
	goto i
	goto i
}
func Fn66518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f5, ak, o3, o4, cI, o5, aV, f6, K, o6, c, f7, o7, bO, o8, f8 i
	var o9, L, f9, ga, l, pa, pb, pc, pd, pe, pf, gb, pg, ph, pi, gc i
	var gd, aW, pj, pk, pl, ge, pm, cJ, gf, bP, gg, pn, gh, po, bQ, pp i
	var gi, pq, gj, pr, ps, pt, gk, bR, pu, gl, pv, gm, pw, px, gn, py i
	var gp, pz, gq, pA, N, gr, gs, n, pB, pC, pD, pE, pF, pG, gt, pH i
	var pI, pJ, cK, gu, cL, pK, pL, gv, pM, pN, gw, pO, pP, aX, gx, a7 i
	var pQ, a8, gy, pR, gz, pS, gA, pT, gB, pU, gC, gD, pV, gE, gF, gG i
	var gH, gI, pW, gJ, pX, pY, O, gK, gL, o, pZ, p0, p1, p2, p3, p4 i
	var gM, p5, p6, gN, gO, p7, p8, gP, p9, gQ, qa, gR, qb, gS, qc, gT i
	var qd, gU, bS, qe, qf, qg, gV, qh, qi, qj, qk, gW, ql, qm, qn, gX i
	var qo, qp, qq, gY, gZ, qr, g0, g1, g2, g3, g4, qs, g5, qt, qu, qv i
	var cM, qw, g6, g7, qx, qy, g8, qz, qA, qB, qC, qD, g9, qE, qF, aY i
	var bT, cN, cO, cP, cQ, cR, qG, qH, cS, ha, cT, cU, a9, bU, bV, cV i
	var hb, bW, bX, hc, hd, he, hf, hg, hh, as, qI, hi, ba, bb, qJ, qK i
	var hj, qL, qM, hk, qN, qO, hl, qP, qQ, hm, qR, at, au, hn, ho, hp i
	var hq, hr, bc, bd, qS, cW, qT, cX, qU, cY, qV, cZ, qW, c0, hs, ht i
	var av, hu, hv, hw, hx, hy, qX, c1, hz, qY, hA, hB, qZ, c2, hC, q0 i
	var hD, hE, q1, c3, hF, q2, hG, hH, q3, c4, hI, q4, hJ, hK, q5, hL i
	var c5, q6, hM, hN, c6, bY, c7, q, hO, c8, q7, al, P, q8, Q, hP i
	var q9, ra, hQ, rb, rc, hR, rd, re, hS, rf, rg, hT, rh, ri, hU, rj i
	var rk, hV, hW, rl, rm, hX, hY, c9, hZ, da, db, dc, h0, dd, rn, ro i
	var h1, h2, h3, h4, rp, bZ, h5, h6, rq, h7, de, df, h8, aZ, h9, ia i
	var b0, rr, rs, rt, ru, dg, rv, rw, rx, ry, a0, b1, dh, di, dj, dk i
	var dl, rz, rA, dm, ib, dn, do, be, b2, b3, dp, ic, b4, b5, id, ie i
	var ig, ih, ii, ij, aw, rB, ik, bf, bg, rC, rD, il, rE, rF, im, rG i
	var rH, in, rI, rJ, io, rK, ax, ay, ip, iq, ir, is, it, bh, bi, rL i
	var dq, rM, dr, rN, ds, rO, dt, rP, du, iu, iv, az, iw, ix, iy, iz i
	var iA, rQ, dv, iB, rR, iC, iD, rS, dw, iE, rT, iF, iG, rU, dx, iH i
	var rV, iI, iJ, rW, dy, iK, rX, iL, iM, rY, iN, dz, rZ, iO, iP, dA i
	var b6, dB, r, iQ, dC, r0, am, R, r1, S, iR, r2, r3, iS, r4, r5 i
	var iT, r6, r7, iU, r8, r9, iV, sa, sb, iW, sc, sd, iX, iY, se, sf i
	var iZ, i0, dD, i1, dE, dF, dG, i2, dH, sg, sh, i3, i4, i5, i6, si i
	var T, i7, i8, s, sj, sk, sl, sm, sn, so, i9, sp, sq, dI, ja, sr i
	var ss, st, bj, b7, jb, jc, su, sv, dJ, sw, sx, sy, sz, a1, b8, dK i
	var dL, dM, dN, dO, sA, sB, dP, jd, dQ, dR, bk, b9, ca, dS, je, cb i
	var cc, jf, jg, jh, ji, jj, jk, aA, sC, jl, bl, bm, sD, sE, jm, sF i
	var sG, jn, sH, sI, jo, sJ, sK, jp, sL, aB, aC, jq, jr, js, jt, ju i
	var bn, bo, sM, dT, sN, dU, sO, dV, sP, dW, sQ, dX, jv, jw, aD, jx i
	var jy, jz, jA, jB, sR, dY, jC, sS, jD, jE, sT, dZ, jF, sU, jG, jH i
	var sV, d0, jI, sW, jJ, jK, sX, d1, jL, sY, jM, jN, sZ, jO, d2, s0 i
	var jP, jQ, d3, cd, d4, t, jR, d5, s1, an, U, s2, V, jS, s3, s4 i
	var jT, s5, s6, jU, s7, s8, jV, s9, ta, jW, tb, tc, jX, td, te, jY i
	var jZ, tf, tg, j0, j1, d6, j2, d7, d8, d9, j3, ea, th, ti, j4, j5 i
	var j6, j7, tj, tk, tl, bp, j8, ce, tm, tn, to, tp, a2, cf, eb, ec i
	var ed, ee, ef, tq, tr, eg, j9, eh, ei, bq, cg, ch, ej, ka, ci, cj i
	var kb, kc, kd, ke, kf, kg, aE, ts, kh, br, bs, tt, tu, ki, tv, tw i
	var kj, tx, ty, kk, tz, tA, kl, tB, aF, aG, km, kn, ko, kp, kq, bt i
	var bu, tC, ek, tD, el, tE, em, tF, en, tG, eo, kr, ks, aH, kt, ku i
	var kv, kw, kx, tH, ep, ky, tI, kz, kA, tJ, eq, kB, tK, kC, kD, tL i
	var er, kE, tM, kF, kG, tN, es, kH, tO, kI, kJ, tP, kK, et, tQ, kL i
	var kM, eu, ck, ev, w, kN, ew, tR, ao, W, tS, X, kO, tT, tU, kP i
	var tV, tW, kQ, tX, tY, kR, tZ, t0, kS, t1, t2, kT, t3, t4, kU, kV i
	var t5, t6, kW, kX, ex, kY, ey, ez, eA, kZ, eB, t7, t8, k0, k1, k2 i
	var k3, Y, k4, k5, x, t9, ua, ub, uc, ud, ue, k6, uf, ug, uh, k7 i
	var eC, k8, bv, k9, la, ui, lb, uj, uk, ul, lc, um, un, a3, cl, eD i
	var eE, eF, eG, eH, uo, up, eI, ld, eJ, eK, bw, cm, cn, eL, le, co i
	var cp, lf, lg, lh, li, lj, lk, aI, uq, ll, bx, by, ur, us, lm, ut i
	var uu, ln, uv, uw, lo, ux, uy, lp, uz, aJ, aK, lq, lr, ls, lt, lu i
	var bz, bA, uA, eM, uB, eN, uC, eO, uD, eP, uE, eQ, lv, lw, aL, lx i
	var ly, lz, lA, lB, uF, eR, lC, uG, lD, lE, uH, eS, lF, uI, lG, lH i
	var uJ, eT, lI, uK, lJ, lK, uL, eU, lL, uM, lM, lN, uN, lO, eV, uO i
	var lP, lQ, eW, cq, eX, y, lR, eY, uP, ap, Z, uQ, aa, lS, uR, uS i
	var lT, uT, uU, lU, uV, uW, lV, uX, uY, lW, uZ, u0, lX, u1, u2, lY i
	var lZ, u3, u4, l2, l3, eZ, l4, e0, e1, e2, l5, e3, u5, u6, l6, l7 i
	var l8, l9, u7, u8, u9, bB, ma, cr, va, vb, vc, vd, a4, cs, e4, e5 i
	var e6, e7, e8, ve, vf, e9, mb, fa, fb, bC, ct, cu, fc, mc, cv, cw i
	var md, me, mf, mg, mh, mi, aM, vg, mj, bD, bE, vh, vi, mk, vj, vk i
	var ml, vl, vm, mm, vn, vo, mn, vp, aN, aO, mo, mp, mq, mr, ms, bF i
	var bG, vq, fd, vr, fe, vs, ff, vt, fg, vu, fh, mt, mu, aP, mv, mw i
	var mx, my, mz, vv, fi, mA, vw, mB, mC, vx, fj, mD, vy, mE, mF, vz i
	var fk, mG, vA, mH, mI, vB, fl, mJ, vC, mK, mL, vD, mM, fm, vE, mN i
	var mO, fn, cx, fo, z, mP, fp, vF, aq, ab, vG, ac, mQ, vH, vI, mR i
	var vJ, vK, mS, vL, vM, mT, vN, vO, mU, vP, vQ, mV, vR, vS, mW, mX i
	var vT, vU, mY, mZ, fq, m0, fr, fs, ft, m1, fu, vV, vW, m2, m3, m4 i
	var m5, ad, m6, m7, A, vX, vY, vZ, v0, v1, v2, m8, v3, v4, v5, m9 i
	var fv, na, bH, nb, nc, v6, nd, v7, v8, v9, ne, wa, wb, a5, cy, fw i
	var fx, fy, fz, fA, wc, wd, fB, nf, fC, fD, bI, cz, cA, fE, ng, cB i
	var cC, nh, ni, nj, nk, nl, nm, aQ, we, nn, bJ, bK, wf, wg, no, wh i
	var wi, np, wj, wk, nq, wl, wm, nr, wn, aR, aS, ns, nt, nu, nv, nw i
	var bL, bM, wo, fF, wp, fG, wq, fH, wr, fI, ws, fJ, nx, ny, aT, nz i
	var nA, nB, nC, nD, wt, fK, nE, wu, nF, nG, wv, fL, nH, ww, nI, nJ i
	var wx, fM, nK, wy, nL, nM, wz, fN, nN, wA, nO, nP, wB, nQ, fO, wC i
	var nR, nS, fP, cD, fQ, C, nT, fR, wD, ar, ae, wE, af, nU, wF, wG i
	var nV, wH, wI, nW, wJ, wK, nX, wL, wM, nY, wN, wO, nZ, wP, wQ, n0 i
	var n1, wR, wS, n2, n3, fS, n4, fT, fU, fV, n5, fW, wT, wU, n6, n7 i
	var n8, n9, wV, wW, oa, wX, ag, ob, oc, D, wY, wZ, w0, w1, w2, w3 i
	var od, w4, w5, fX, oe, w6, w7, of, w8, w9, xa, ah, og, oh, E, xb i
	var xc, xd, xe, xf, xg, oi, xh, xi, xj, xk, xl, g, F, d, oj, xm i
	var xn, xo, xp, xq, xr, xs, a6, xt, xu, fY, fZ, ok, ol, xv, om, xw i
	var xx, on, oo, cE, op, oq, or, xy, os, xz, xA, xB, xC, ot, cF, cG i
	var xD, ou, ov, ow, xE, ox, xF, xG, oy, xH, xI, xJ, oz, oA, cH, xK i
	var oB, xL, xM, oC, xN, xO, oD, xP, xQ, xR, xS, f0, oE, oF, xT, f1 i
	var ai, oG, oH, G, xU, xV, xW, xX, xY, xZ, oI, x0, x1, f, f2, e i
	var oJ, oK, f3, oL, aU, x2, oM, x3, x4, oN, x5, oO, x6, x7, oP, x8 i
	var x9, oQ, ya, yb, oR, yc, yd, ye, oS, yf, yg, yh, oT, f4, yi, yj i
	var oU, yk, yl, oV, ym, oW, yn, oX, oY, yo, aj, oZ, o0, J, yp, yq i
	var yr, ys, yt, yu, o1, yv, o2, yw, bN i
	f5 = -2
	ak = 1
	if l0 == 0 {
		K = ak
		goto b
	}
	o3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if o3 == 0 {
		K = ak
		goto b
	}
	o4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if o4 == 0 {
		K = ak
		goto b
	}
	cI = *I(p.Add(a, v(u(l0))+28))
	if cI == 0 {
		K = ak
		goto b
	}
	o5 = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	if o5 != l0 {
		K = ak
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 4, 4)))
	if 90 < aV {
		goto U
	}
	switch aV + -69 {
	case 0, 4:
		goto c
	case 1, 2, 3:
		K = ak
		goto b
	default:
	}
	if aV == 42 {
		goto c
	}
	if aV == 57 {
		goto c
	}
	K = ak
b:
	if 5 < u(l1) {
		bN = f5
		goto d
	}
	if K != 0 {
		bN = f5
		goto d
	}
	o6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o6 == 0 {
		goto m
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f7 = *I(p.Add(a, v(u(l0))+4))
	if f7 == 0 {
		goto V
	}
	o7 = *I(p.Add(a, u(l0)))
	if o7 == 0 {
		goto m
	}
V:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l1 == 4 {
		goto n
	}
	if bO != 666 {
		goto n
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 212533
	return -2
c:
	K = 0
	goto b
U:
	f6 = aV + -91
	if 22 < u(f6) {
		goto W
	}
	if i(1)<<(uint(f6)%32)&4198401 != 0 {
		goto c
	}
W:
	if aV != 666 {
		K = ak
		goto b
	}
	goto c
d:
	return bN
n:
	o8 = *I(p.Add(a, v(u(l0))+16))
	if o8 == 0 {
		*I(p.Add(a, v(u(l0))+24)) = 211724
		return -5
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+40)) = l1
	o9 = *I(p.Add(a, v(u(c))+20))
	if o9 == 0 {
		goto X
	}
	L = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, L)
	a = m.M
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	ga = *I(p.Add(a, v(u(l0))+16))
	if u(f9) < u(ga) {
		goto Y
	}
	l = ga
Z:
	if l == 0 {
		goto o
	}
	if l == 0 {
		goto aa
	}
	pa = *I(p.Add(a, v(u(l0))+12))
	pb = *I(p.Add(a, v(u(L))+16))
	base.MemoryCopy(m, pa, pb, l)
aa:
	pc = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = pc + l
	pd = *I(p.Add(a, v(u(L))+16))
	*I(p.Add(a, v(u(L))+16)) = pd + l
	pe = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = pe + l
	pf = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = pf - l
	gb = *I(p.Add(a, v(u(L))+20))
	*I(p.Add(a, v(u(L))+20)) = gb - l
	if gb != l {
		goto o
	}
	pg = *I(p.Add(a, v(u(L))+8))
	*I(p.Add(a, v(u(L))+16)) = pg
o:
	ph = *I(p.Add(a, v(u(l0))+16))
	if ph == 0 {
		goto ab
	}
	pi = *I(p.Add(a, v(u(c))+4))
	aW = pi
g:
	if aW == 42 {
		goto ac
	}
	if aW != 666 {
		cK = aW
		goto p
	}
	pj = *I(p.Add(a, v(u(l0))+4))
	if pj == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+24)) = 211724
	return -5
r:
	oY = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oY + 1
	yo = *I(p.Add(a, v(u(e))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(oY+yo)), 0, 1))) = b(oX)
	aj = *I(p.Add(a, v(u(f))+28))
	Fn66539(m, aj)
	a = m.M
	oZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	o0 = *I(p.Add(a, v(u(f))+16))
	if u(oZ) < u(o0) {
		goto ad
	}
	J = o0
ae:
	if J == 0 {
		goto s
	}
	if J == 0 {
		goto af
	}
	yp = *I(p.Add(a, v(u(f))+12))
	yq = *I(p.Add(a, v(u(aj))+16))
	base.MemoryCopy(m, yp, yq, J)
af:
	yr = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(f))+12)) = yr + J
	ys = *I(p.Add(a, v(u(aj))+16))
	*I(p.Add(a, v(u(aj))+16)) = ys + J
	yt = *I(p.Add(a, v(u(f))+20))
	*I(p.Add(a, v(u(f))+20)) = yt + J
	yu = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+16)) = yu - J
	o1 = *I(p.Add(a, v(u(aj))+20))
	*I(p.Add(a, v(u(aj))+20)) = o1 - J
	if o1 != J {
		goto s
	}
	yv = *I(p.Add(a, v(u(aj))+8))
	*I(p.Add(a, v(u(aj))+16)) = yv
s:
	o2 = *I(p.Add(a, v(u(e))+24))
	if o2 < 1 {
		goto ag
	}
	*I(p.Add(a, v(u(e))+24)) = 0 - o2
ag:
	yw = *I(p.Add(a, v(u(e))+20))
	bN = base.B2i32(yw == 0)
	goto d
ah:
	oT = *I(p.Add(a, v(u(e))+20))
	f4 = 1
	*I(p.Add(a, v(u(e))+20)) = oT + f4
	yi = *I(p.Add(a, v(u(e))+8))
	yj = i(u(f3) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(oT+yi)), 0, 1))) = b(yj)
	oU = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oU + f4
	yk = *I(p.Add(a, v(u(e))+8))
	yl = i(u(f3) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(oU+yk)), 0, 1))) = b(yl)
	oV = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oV + f4
	ym = *I(p.Add(a, v(u(e))+8))
	oW = *I(p.Add(a, v(u(f))+48))
	yn = i(u(oW) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(oV+ym)), 0, 1))) = b(yn)
	oX = oW
	goto r
a:
	return 0
X:
	if f7 != 0 {
		aW = bO
		goto g
	}
	if l1 == 4 {
		aW = bO
		goto g
	}
	if 4 < u(l1) {
		goto ai
	}
	gc = 0
aj:
	if 4 < f8 {
		goto ak
	}
	gd = 0
al:
	if gd+f8<<1 < gc+l1<<1 {
		aW = bO
		goto g
	}
	*I(p.Add(a, v(u(l0))+24)) = 211724
	return -5
Y:
	l = f9
	goto Z
ab:
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
ai:
	gc = -9
	goto aj
ak:
	gd = -9
	goto al
h:
	if f2 != 4 {
		goto a
	}
	oJ = 1
	oK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if oK < oJ {
		bN = oJ
		goto d
	}
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if oK != 2 {
		goto ah
	}
	oL = *I(p.Add(a, v(u(e))+20))
	aU = 1
	*I(p.Add(a, v(u(e))+20)) = oL + aU
	x2 = *I(p.Add(a, v(u(e))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(oL+x2)), 0, 1))) = b(f3)
	oM = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oM + aU
	x3 = *I(p.Add(a, v(u(e))+8))
	x4 = *I(p.Add(a, v(u(f))+48))
	oN = 8
	x5 = i(u(x4) >> (uint(oN) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(oM+x3)), 0, 1))) = b(x5)
	oO = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oO + aU
	x6 = *I(p.Add(a, v(u(e))+8))
	x7 = i(*H(p.Add(a, v(u(f))+50)))
	*B(p.Add(a, base.MemoryEA(m, v(u(oO+x6)), 0, 1))) = b(x7)
	oP = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oP + aU
	x8 = *I(p.Add(a, v(u(e))+8))
	x9 = i(*B(p.Add(a, v(u(f))+51)))
	*B(p.Add(a, base.MemoryEA(m, v(u(oP+x8)), 0, 1))) = b(x9)
	oQ = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oQ + aU
	ya = *I(p.Add(a, v(u(e))+8))
	yb = *I(p.Add(a, v(u(f))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(oQ+ya)), 0, 1))) = b(yb)
	oR = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oR + aU
	yc = *I(p.Add(a, v(u(e))+8))
	yd = *I(p.Add(a, v(u(f))+8))
	ye = i(u(yd) >> (uint(oN) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(oR+yc)), 0, 1))) = b(ye)
	oS = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = oS + aU
	yf = *I(p.Add(a, v(u(e))+8))
	yg = i(*H(p.Add(a, v(u(f))+10)))
	*B(p.Add(a, base.MemoryEA(m, v(u(oS+yf)), 0, 1))) = b(yg)
	yh = i(*B(p.Add(a, v(u(f))+11)))
	oX = yh
	goto r
i:
	oj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if oj != 0 {
		goto am
	}
	xm = Fn66520(m, d, F)
	a = m.M
	a6 = xm
j:
	if a6&-2 != 2 {
		goto an
	}
	*I(p.Add(a, v(u(d))+4)) = 666
an:
	if a6&-3 != 0 {
		goto ao
	}
	xt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if xt != 0 {
		bN = 0
		goto d
	}
	*I(p.Add(a, v(u(d))+40)) = -1
	return 0
q:
	xk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if xk != 0 {
		g = l0
		F = l1
		d = c
		goto i
	}
	if l1 == 0 {
		goto a
	}
	xl = *I(p.Add(a, v(u(c))+4))
	if xl == 666 {
		f = l0
		f2 = l1
		e = c
		goto h
	}
	g = l0
	F = l1
	d = c
	goto i
e:
	xj = *I(p.Add(a, v(u(l0))+4))
	if xj != 0 {
		g = l0
		F = l1
		d = c
		goto i
	}
	goto q
ap:
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
aq:
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
ar:
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
t:
	wV = *I(p.Add(a, v(u(c))+28))
	wW = *I(p.Add(a, base.MemoryEA(m, v(u(wV)), 44, 4)))
	if wW == 0 {
		goto as
	}
	oa = *I(p.Add(a, v(u(c))+20))
	wX = *I(p.Add(a, v(u(c))+12))
	if u(oa+2) <= u(wX) {
		fX = oa
		goto at
	}
	ag = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, ag)
	a = m.M
	ob = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	oc = *I(p.Add(a, v(u(l0))+16))
	if u(ob) < u(oc) {
		goto au
	}
	D = oc
av:
	if D == 0 {
		goto u
	}
	if D == 0 {
		goto aw
	}
	wY = *I(p.Add(a, v(u(l0))+12))
	wZ = *I(p.Add(a, v(u(ag))+16))
	base.MemoryCopy(m, wY, wZ, D)
aw:
	w0 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = w0 + D
	w1 = *I(p.Add(a, v(u(ag))+16))
	*I(p.Add(a, v(u(ag))+16)) = w1 + D
	w2 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = w2 + D
	w3 = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = w3 - D
	od = *I(p.Add(a, v(u(ag))+20))
	*I(p.Add(a, v(u(ag))+20)) = od - D
	if od != D {
		goto u
	}
	w4 = *I(p.Add(a, v(u(ag))+8))
	*I(p.Add(a, v(u(ag))+16)) = w4
u:
	w5 = *I(p.Add(a, v(u(c))+20))
	if w5 != 0 {
		goto ap
	}
	fX = 0
at:
	oe = 1
	*I(p.Add(a, v(u(c))+20)) = fX + oe
	w6 = *I(p.Add(a, v(u(c))+8))
	w7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(w6+fX)), 0, 1))) = b(w7)
	of = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = of + oe
	w8 = *I(p.Add(a, v(u(c))+8))
	w9 = *I(p.Add(a, v(u(l0))+48))
	xa = i(u(w9) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(of+w8)), 0, 1))) = b(xa)
	*I(p.Add(a, v(u(l0))+48)) = 0
as:
	*I(p.Add(a, v(u(c))+4)) = 113
	ah = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, ah)
	a = m.M
	og = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	oh = *I(p.Add(a, v(u(l0))+16))
	if u(og) < u(oh) {
		goto ax
	}
	E = oh
ay:
	if E == 0 {
		goto v
	}
	if E == 0 {
		goto az
	}
	xb = *I(p.Add(a, v(u(l0))+12))
	xc = *I(p.Add(a, v(u(ah))+16))
	base.MemoryCopy(m, xb, xc, E)
az:
	xd = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = xd + E
	xe = *I(p.Add(a, v(u(ah))+16))
	*I(p.Add(a, v(u(ah))+16)) = xe + E
	xf = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = xf + E
	xg = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = xg - E
	oi = *I(p.Add(a, v(u(ah))+20))
	*I(p.Add(a, v(u(ah))+20)) = oi - E
	if oi != E {
		goto v
	}
	xh = *I(p.Add(a, v(u(ah))+8))
	*I(p.Add(a, v(u(ah))+16)) = xh
v:
	xi = *I(p.Add(a, v(u(c))+20))
	if xi == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
w:
	u7 = *I(p.Add(a, v(u(c))+28))
	u8 = *I(p.Add(a, base.MemoryEA(m, v(u(u7)), 36, 4)))
	if u8 == 0 {
		goto k
	}
	u9 = *I(p.Add(a, v(u(c))+20))
	bB = u9
aA:
	ma = *I(p.Add(a, v(u(c))+28))
	cr = *I(p.Add(a, v(u(c))+20))
	va = *I(p.Add(a, v(u(c))+12))
	if cr != va {
		fv = cr
		na = ma
		bH = bB
		goto aB
	}
	vb = *I(p.Add(a, base.MemoryEA(m, v(u(ma)), 44, 4)))
	if vb == 0 {
		goto x
	}
	if u(cr) <= u(bB) {
		goto x
	}
	vc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	vd = *I(p.Add(a, v(u(c))+8))
	a4 = vd + bB
	cs = cr - bB
	if a4 != 0 {
		goto aC
	}
	m5 = 0
aD:
	*I(p.Add(a, v(u(l0))+48)) = m5
x:
	ad = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, ad)
	a = m.M
	m6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	m7 = *I(p.Add(a, v(u(l0))+16))
	if u(m6) < u(m7) {
		goto aE
	}
	A = m7
aF:
	if A == 0 {
		goto y
	}
	if A == 0 {
		goto aG
	}
	vX = *I(p.Add(a, v(u(l0))+12))
	vY = *I(p.Add(a, v(u(ad))+16))
	base.MemoryCopy(m, vX, vY, A)
aG:
	vZ = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = vZ + A
	v0 = *I(p.Add(a, v(u(ad))+16))
	*I(p.Add(a, v(u(ad))+16)) = v0 + A
	v1 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = v1 + A
	v2 = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = v2 - A
	m8 = *I(p.Add(a, v(u(ad))+20))
	*I(p.Add(a, v(u(ad))+20)) = m8 - A
	if m8 != A {
		goto y
	}
	v3 = *I(p.Add(a, v(u(ad))+8))
	*I(p.Add(a, v(u(ad))+16)) = v3
y:
	v4 = *I(p.Add(a, v(u(c))+20))
	if v4 != 0 {
		goto aq
	}
	v5 = *I(p.Add(a, v(u(c))+28))
	m9 = 0
	fv = m9
	na = v5
	bH = m9
aB:
	nb = *I(p.Add(a, v(u(c))+32))
	nc = 1
	*I(p.Add(a, v(u(c))+32)) = nb + nc
	v6 = *I(p.Add(a, base.MemoryEA(m, v(u(na)), 36, 4)))
	nd = i(*B(p.Add(a, base.MemoryEA(m, v(u(nb+v6)), 0, 1))))
	*I(p.Add(a, v(u(c))+20)) = fv + nc
	v7 = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(v7+fv)), 0, 1))) = b(nd)
	if nd != 0 {
		bB = bH
		goto aA
	}
	v8 = *I(p.Add(a, v(u(c))+28))
	v9 = *I(p.Add(a, base.MemoryEA(m, v(u(v8)), 44, 4)))
	if v9 == 0 {
		goto k
	}
	ne = *I(p.Add(a, v(u(c))+20))
	if u(ne) <= u(bH) {
		goto k
	}
	wa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	wb = *I(p.Add(a, v(u(c))+8))
	a5 = wb + bH
	cy = ne - bH
	if a5 != 0 {
		goto aH
	}
	n9 = 0
aI:
	*I(p.Add(a, v(u(l0))+48)) = n9
k:
	*I(p.Add(a, v(u(c))+4)) = 103
	goto t
z:
	tj = *I(p.Add(a, v(u(c))+28))
	tk = *I(p.Add(a, base.MemoryEA(m, v(u(tj)), 28, 4)))
	if tk == 0 {
		goto aJ
	}
	tl = *I(p.Add(a, v(u(c))+20))
	bp = tl
aK:
	j8 = *I(p.Add(a, v(u(c))+28))
	ce = *I(p.Add(a, v(u(c))+20))
	tm = *I(p.Add(a, v(u(c))+12))
	if ce != tm {
		eC = ce
		k8 = j8
		bv = bp
		goto aL
	}
	tn = *I(p.Add(a, base.MemoryEA(m, v(u(j8)), 44, 4)))
	if tn == 0 {
		goto A
	}
	if u(ce) <= u(bp) {
		goto A
	}
	to = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	tp = *I(p.Add(a, v(u(c))+8))
	a2 = tp + bp
	cf = ce - bp
	if a2 != 0 {
		goto aM
	}
	k3 = 0
aN:
	*I(p.Add(a, v(u(l0))+48)) = k3
A:
	Y = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, Y)
	a = m.M
	k4 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	k5 = *I(p.Add(a, v(u(l0))+16))
	if u(k4) < u(k5) {
		goto aO
	}
	x = k5
aP:
	if x == 0 {
		goto B
	}
	if x == 0 {
		goto aQ
	}
	t9 = *I(p.Add(a, v(u(l0))+12))
	ua = *I(p.Add(a, v(u(Y))+16))
	base.MemoryCopy(m, t9, ua, x)
aQ:
	ub = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ub + x
	uc = *I(p.Add(a, v(u(Y))+16))
	*I(p.Add(a, v(u(Y))+16)) = uc + x
	ud = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = ud + x
	ue = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = ue - x
	k6 = *I(p.Add(a, v(u(Y))+20))
	*I(p.Add(a, v(u(Y))+20)) = k6 - x
	if k6 != x {
		goto B
	}
	uf = *I(p.Add(a, v(u(Y))+8))
	*I(p.Add(a, v(u(Y))+16)) = uf
B:
	ug = *I(p.Add(a, v(u(c))+20))
	if ug != 0 {
		goto ar
	}
	uh = *I(p.Add(a, v(u(c))+28))
	k7 = 0
	eC = k7
	k8 = uh
	bv = k7
aL:
	k9 = *I(p.Add(a, v(u(c))+32))
	la = 1
	*I(p.Add(a, v(u(c))+32)) = k9 + la
	ui = *I(p.Add(a, base.MemoryEA(m, v(u(k8)), 28, 4)))
	lb = i(*B(p.Add(a, base.MemoryEA(m, v(u(k9+ui)), 0, 1))))
	*I(p.Add(a, v(u(c))+20)) = eC + la
	uj = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(uj+eC)), 0, 1))) = b(lb)
	if lb != 0 {
		bp = bv
		goto aK
	}
	uk = *I(p.Add(a, v(u(c))+28))
	ul = *I(p.Add(a, base.MemoryEA(m, v(u(uk)), 44, 4)))
	if ul == 0 {
		goto C
	}
	lc = *I(p.Add(a, v(u(c))+20))
	if u(lc) <= u(bv) {
		goto C
	}
	um = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	un = *I(p.Add(a, v(u(c))+8))
	a3 = un + bv
	cl = lc - bv
	if a3 != 0 {
		goto aR
	}
	l9 = 0
aS:
	*I(p.Add(a, v(u(l0))+48)) = l9
C:
	*I(p.Add(a, v(u(c))+32)) = 0
aJ:
	*I(p.Add(a, v(u(c))+4)) = 91
	goto w
D:
	h5 = *I(p.Add(a, v(u(c))+28))
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(h5)), 16, 4)))
	if h6 == 0 {
		goto E
	}
	rq = i(*H(p.Add(a, base.MemoryEA(m, v(u(h5)), 20, 2))))
	h7 = *I(p.Add(a, v(u(c))+32))
	de = rq - h7
	df = *I(p.Add(a, v(u(c))+20))
	h8 = *I(p.Add(a, v(u(c))+12))
	if u(de+df) <= u(h8) {
		bj = df
		b7 = de
		jb = h6
		jc = h7
		goto F
	}
	aZ = df
	h9 = h8
	ia = de
aT:
	b0 = h9 - aZ
	if b0 == 0 {
		goto aU
	}
	rr = *I(p.Add(a, v(u(c))+8))
	rs = *I(p.Add(a, v(u(c))+28))
	rt = *I(p.Add(a, base.MemoryEA(m, v(u(rs)), 16, 4)))
	ru = *I(p.Add(a, v(u(c))+32))
	base.MemoryCopy(m, rr+aZ, rt+ru, b0)
aU:
	dg = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+20)) = dg
	rv = *I(p.Add(a, v(u(c))+28))
	rw = *I(p.Add(a, base.MemoryEA(m, v(u(rv)), 44, 4)))
	if rw == 0 {
		goto G
	}
	if u(dg) <= u(aZ) {
		goto G
	}
	rx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ry = *I(p.Add(a, v(u(c))+8))
	a0 = ry + aZ
	b1 = dg - aZ
	if a0 != 0 {
		goto aV
	}
	i6 = 0
aW:
	*I(p.Add(a, v(u(l0))+48)) = i6
G:
	si = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = si + b0
	T = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, T)
	a = m.M
	i7 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	i8 = *I(p.Add(a, v(u(l0))+16))
	if u(i7) < u(i8) {
		goto aX
	}
	s = i8
aY:
	if s == 0 {
		goto H
	}
	if s == 0 {
		goto aZ
	}
	sj = *I(p.Add(a, v(u(l0))+12))
	sk = *I(p.Add(a, v(u(T))+16))
	base.MemoryCopy(m, sj, sk, s)
aZ:
	sl = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = sl + s
	sm = *I(p.Add(a, v(u(T))+16))
	*I(p.Add(a, v(u(T))+16)) = sm + s
	sn = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = sn + s
	so = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = so - s
	i9 = *I(p.Add(a, v(u(T))+20))
	*I(p.Add(a, v(u(T))+20)) = i9 - s
	if i9 != s {
		goto H
	}
	sp = *I(p.Add(a, v(u(T))+8))
	*I(p.Add(a, v(u(T))+16)) = sp
H:
	sq = *I(p.Add(a, v(u(c))+20))
	if sq == 0 {
		goto a0
	}
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
a1:
	*I(p.Add(a, v(u(c))+40)) = -1
	return 0
p:
	if cK != 57 {
		bZ = cK
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 0
	gu = *I(p.Add(a, v(u(c))+20))
	cL = 1
	*I(p.Add(a, v(u(c))+20)) = gu + cL
	pK = *I(p.Add(a, v(u(c))+8))
	pL = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(gu+pK)), 0, 1))) = b(pL)
	gv = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gv + cL
	pM = *I(p.Add(a, v(u(c))+8))
	pN = 139
	*B(p.Add(a, base.MemoryEA(m, v(u(gv+pM)), 0, 1))) = b(pN)
	gw = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gw + cL
	pO = *I(p.Add(a, v(u(c))+8))
	pP = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(gw+pO)), 0, 1))) = b(pP)
	aX = *I(p.Add(a, v(u(c))+28))
	if aX != 0 {
		goto a2
	}
	gx = *I(p.Add(a, v(u(c))+20))
	a7 = 1
	*I(p.Add(a, v(u(c))+20)) = gx + a7
	pQ = *I(p.Add(a, v(u(c))+8))
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(gx+pQ)), 0, 1))) = b(a8)
	gy = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gy + a7
	pR = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(gy+pR)), 0, 1))) = b(a8)
	gz = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gz + a7
	pS = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(gz+pS)), 0, 1))) = b(a8)
	gA = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gA + a7
	pT = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(gA+pT)), 0, 1))) = b(a8)
	gB = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gB + a7
	pU = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(gB+pU)), 0, 1))) = b(a8)
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if gC == 9 {
		gG = 2
		goto a3
	}
	gD = 4
	pV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	if 1 < pV {
		goto a4
	}
	gE = 0
a5:
	if gC < 2 {
		goto a6
	}
	gF = gE
a7:
	gG = gF
a3:
	gH = *I(p.Add(a, v(u(c))+20))
	gI = 1
	*I(p.Add(a, v(u(c))+20)) = gH + gI
	pW = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(gH+pW)), 0, 1))) = b(gG)
	gJ = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gJ + gI
	pX = *I(p.Add(a, v(u(c))+8))
	pY = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(gJ+pX)), 0, 1))) = b(pY)
	*I(p.Add(a, v(u(c))+4)) = 113
	O = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, O)
	a = m.M
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	gL = *I(p.Add(a, v(u(l0))+16))
	if u(gK) < u(gL) {
		goto a8
	}
	o = gL
a9:
	if o == 0 {
		goto J
	}
	if o == 0 {
		goto ba
	}
	pZ = *I(p.Add(a, v(u(l0))+12))
	p0 = *I(p.Add(a, v(u(O))+16))
	base.MemoryCopy(m, pZ, p0, o)
ba:
	p1 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = p1 + o
	p2 = *I(p.Add(a, v(u(O))+16))
	*I(p.Add(a, v(u(O))+16)) = p2 + o
	p3 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = p3 + o
	p4 = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = p4 - o
	gM = *I(p.Add(a, v(u(O))+20))
	*I(p.Add(a, v(u(O))+20)) = gM - o
	if gM != o {
		goto J
	}
	p5 = *I(p.Add(a, v(u(O))+8))
	*I(p.Add(a, v(u(O))+16)) = p5
J:
	p6 = *I(p.Add(a, v(u(c))+20))
	if p6 == 0 {
		goto bb
	}
	*I(p.Add(a, v(u(c))+40)) = -1
	goto a
ac:
	pk = *I(p.Add(a, v(u(c))+24))
	if pk == 0 {
		*I(p.Add(a, v(u(c))+4)) = 113
		goto e
	}
	pl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	ge = 0
	pm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	if 1 < pm {
		bP = ge
		goto l
	}
	cJ = *I(p.Add(a, v(u(c))+132))
	if cJ < 2 {
		bP = ge
		goto l
	}
	if u(cJ) < 6 {
		bP = 64
		goto l
	}
	if cJ == 6 {
		goto bc
	}
	gf = 192
bd:
	bP = gf
l:
	gg = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gg + 1
	pn = *I(p.Add(a, v(u(c))+8))
	gh = bP | (pl<<12 + -30720)
	po = *I(p.Add(a, v(u(c))+108))
	if po != 0 {
		goto be
	}
	bQ = gh
bf:
	pp = i(u(bQ) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(gg+pn)), 0, 1))) = b(pp)
	gi = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gi + 1
	pq = *I(p.Add(a, v(u(c))+8))
	gj = 31
	pr = base.I32_rem_u_s(bQ, gj)
	ps = pr | bQ ^ gj
	*B(p.Add(a, base.MemoryEA(m, v(u(gi+pq)), 0, 1))) = b(ps)
	pt = *I(p.Add(a, v(u(c))+108))
	if pt == 0 {
		goto bg
	}
	gk = *I(p.Add(a, v(u(c))+20))
	bR = 1
	*I(p.Add(a, v(u(c))+20)) = gk + bR
	pu = *I(p.Add(a, v(u(c))+8))
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	pv = i(u(gl) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(gk+pu)), 0, 1))) = b(pv)
	gm = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gm + bR
	pw = *I(p.Add(a, v(u(c))+8))
	px = i(u(gl) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(gm+pw)), 0, 1))) = b(px)
	gn = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gn + bR
	py = *I(p.Add(a, v(u(c))+8))
	gp = *I(p.Add(a, v(u(l0))+48))
	pz = i(u(gp) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(gn+py)), 0, 1))) = b(pz)
	gq = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gq + bR
	pA = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(gq+pA)), 0, 1))) = b(gp)
bg:
	*I(p.Add(a, v(u(c))+4)) = 113
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 1
	N = *I(p.Add(a, v(u(l0))+28))
	Fn66539(m, N)
	a = m.M
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	gs = *I(p.Add(a, v(u(l0))+16))
	if u(gr) < u(gs) {
		goto bh
	}
	n = gs
bi:
	if n == 0 {
		goto K
	}
	if n == 0 {
		goto bj
	}
	pB = *I(p.Add(a, v(u(l0))+12))
	pC = *I(p.Add(a, v(u(N))+16))
	base.MemoryCopy(m, pB, pC, n)
bj:
	pD = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = pD + n
	pE = *I(p.Add(a, v(u(N))+16))
	*I(p.Add(a, v(u(N))+16)) = pE + n
	pF = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = pF + n
	pG = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = pG - n
	gt = *I(p.Add(a, v(u(N))+20))
	*I(p.Add(a, v(u(N))+20)) = gt - n
	if gt != n {
		goto K
	}
	pH = *I(p.Add(a, v(u(N))+8))
	*I(p.Add(a, v(u(N))+16)) = pH
K:
	pI = *I(p.Add(a, v(u(c))+20))
	if pI != 0 {
		goto a1
	}
	pJ = *I(p.Add(a, v(u(c))+4))
	cK = pJ
	goto p
bc:
	gf = 128
	goto bd
be:
	bQ = gh | 32
	goto bf
bh:
	n = gr
	goto bi
I:
	switch bZ + -69 {
	case 0:
		goto D
	case 1, 2, 3:
		goto e
	case 4:
		goto z
	default:
	}
	if bZ == 91 {
		goto w
	}
	if bZ != 103 {
		goto e
	}
	goto t
bb:
	rp = *I(p.Add(a, v(u(c))+4))
	bZ = rp
	goto I
a2:
	gN = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gN + 1
	gO = 2
	p7 = *I(p.Add(a, v(u(c))+8))
	p8 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 44, 4)))
	if p8 != 0 {
		goto bk
	}
	gP = 0
bl:
	p9 = *I(p.Add(a, u(aX)))
	gQ = 0
	qa = *I(p.Add(a, v(u(aX))+16))
	if qa != 0 {
		goto bm
	}
	gR = gQ
bn:
	qb = *I(p.Add(a, v(u(aX))+28))
	if qb != 0 {
		goto bo
	}
	gS = 0
bp:
	qc = *I(p.Add(a, v(u(aX))+36))
	if qc != 0 {
		goto bq
	}
	gT = 0
br:
	qd = gP | base.B2i32(p9 != gQ) | gR | gS | gT
	*B(p.Add(a, base.MemoryEA(m, v(u(gN+p7)), 0, 1))) = b(qd)
	gU = *I(p.Add(a, v(u(c))+20))
	bS = 1
	*I(p.Add(a, v(u(c))+20)) = gU + bS
	qe = *I(p.Add(a, v(u(c))+8))
	qf = *I(p.Add(a, v(u(c))+28))
	qg = *I(p.Add(a, base.MemoryEA(m, v(u(qf)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(gU+qe)), 0, 1))) = b(qg)
	gV = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gV + bS
	qh = *I(p.Add(a, v(u(c))+8))
	qi = *I(p.Add(a, v(u(c))+28))
	qj = *I(p.Add(a, base.MemoryEA(m, v(u(qi)), 4, 4)))
	qk = i(u(qj) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(gV+qh)), 0, 1))) = b(qk)
	gW = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gW + bS
	ql = *I(p.Add(a, v(u(c))+8))
	qm = *I(p.Add(a, v(u(c))+28))
	qn = i(*H(p.Add(a, base.MemoryEA(m, v(u(qm)), 6, 2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(gW+ql)), 0, 1))) = b(qn)
	gX = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = gX + bS
	qo = *I(p.Add(a, v(u(c))+8))
	qp = *I(p.Add(a, v(u(c))+28))
	qq = i(*B(p.Add(a, base.MemoryEA(m, v(u(qp)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(gX+qo)), 0, 1))) = b(qq)
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if gY == 9 {
		g2 = gO
		goto bs
	}
	gZ = 4
	qr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	if 1 < qr {
		goto bt
	}
	g0 = 0
bu:
	if gY < 2 {
		goto bv
	}
	g1 = g0
bw:
	g2 = g1
bs:
	g3 = *I(p.Add(a, v(u(c))+20))
	g4 = 1
	*I(p.Add(a, v(u(c))+20)) = g3 + g4
	qs = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(g3+qs)), 0, 1))) = b(g2)
	g5 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = g5 + g4
	qt = *I(p.Add(a, v(u(c))+8))
	qu = *I(p.Add(a, v(u(c))+28))
	qv = *I(p.Add(a, base.MemoryEA(m, v(u(qu)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g5+qt)), 0, 1))) = b(qv)
	cM = *I(p.Add(a, v(u(c))+28))
	qw = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 16, 4)))
	if qw == 0 {
		g9 = cM
		goto bx
	}
	g6 = *I(p.Add(a, v(u(c))+20))
	g7 = 1
	*I(p.Add(a, v(u(c))+20)) = g6 + g7
	qx = *I(p.Add(a, v(u(c))+8))
	qy = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 20, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g6+qx)), 0, 1))) = b(qy)
	g8 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = g8 + g7
	qz = *I(p.Add(a, v(u(c))+8))
	qA = *I(p.Add(a, v(u(c))+28))
	qB = *I(p.Add(a, base.MemoryEA(m, v(u(qA)), 20, 4)))
	qC = i(u(qB) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(g8+qz)), 0, 1))) = b(qC)
	qD = *I(p.Add(a, v(u(c))+28))
	g9 = qD
bx:
	qE = *I(p.Add(a, base.MemoryEA(m, v(u(g9)), 44, 4)))
	if qE == 0 {
		goto by
	}
	qF = *I(p.Add(a, v(u(l0))+48))
	aY = *I(p.Add(a, v(u(c))+8))
	bT = *I(p.Add(a, v(u(c))+20))
	if aY != 0 {
		goto bz
	}
	h4 = 0
bA:
	*I(p.Add(a, v(u(l0))+48)) = h4
by:
	*I(p.Add(a, v(u(c))+4)) = 69
	*I(p.Add(a, v(u(c))+32)) = 0
	goto D
a4:
	gE = gD
	goto a5
a6:
	gF = gD
	goto a7
a8:
	o = gK
	goto a9
bk:
	gP = gO
	goto bl
bm:
	gR = 4
	goto bn
bo:
	gS = 8
	goto bp
bq:
	gT = 16
	goto br
bt:
	g0 = gZ
	goto bu
bv:
	g1 = gZ
	goto bw
bz:
	cN = qF ^ -1
	if u(bT) < 23 {
		c6 = aY
		bY = bT
		c7 = cN
		goto bB
	}
	if aY&3 != 0 {
		goto bC
	}
	a9 = aY
	bU = cN
	bV = bT
L:
	cV = base.I32_div_u_s(bV, i(20))
	hb = cV + -1
	if hb != 0 {
		goto bD
	}
	bW = 0
	av = a9
	hu = bU
	hv = bW
	hw = bW
	hx = bW
	hy = bW
bE:
	qX = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	c1 = qX ^ hu
	hz = 4
bF:
	qY = *I(p.Add(a, base.MemoryEA(m, v(u(c1&255<<2)), 14736624, 4)))
	hA = qY ^ i(u(c1)>>8)
	hB = hz + -1
	if hB != 0 {
		c1 = hA
		hz = hB
		goto bF
	}
	qZ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	c2 = hw ^ qZ ^ hA
	hC = 4
bG:
	q0 = *I(p.Add(a, base.MemoryEA(m, v(u(c2&255<<2)), 14736624, 4)))
	hD = q0 ^ i(u(c2)>>8)
	hE = hC + -1
	if hE != 0 {
		c2 = hD
		hC = hE
		goto bG
	}
	q1 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	c3 = hv ^ q1 ^ hD
	hF = 4
bH:
	q2 = *I(p.Add(a, base.MemoryEA(m, v(u(c3&255<<2)), 14736624, 4)))
	hG = q2 ^ i(u(c3)>>8)
	hH = hF + -1
	if hH != 0 {
		c3 = hG
		hF = hH
		goto bH
	}
	q3 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	c4 = hx ^ q3 ^ hG
	hI = 4
bI:
	q4 = *I(p.Add(a, base.MemoryEA(m, v(u(c4&255<<2)), 14736624, 4)))
	hJ = q4 ^ i(u(c4)>>8)
	hK = hI + -1
	if hK != 0 {
		c4 = hJ
		hI = hK
		goto bI
	}
	q5 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	hL = 4
	c5 = hy ^ q5 ^ hJ
bJ:
	q6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5&255<<2)), 14736624, 4)))
	hM = q6 ^ i(u(c5)>>8)
	hN = hL + -1
	if hN != 0 {
		hL = hN
		c5 = hM
		goto bJ
	}
	c6 = av + 20
	bY = cV*-20 + bV
	c7 = hM
bB:
	if u(bY) < 8 {
		hZ = c6
		da = bY
		db = c7
		goto bK
	}
	q = c6
	hO = bY
	c8 = c7
bL:
	q7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	al = 255
	P = 2
	q8 = *I(p.Add(a, base.MemoryEA(m, v(u((q7^c8)&al<<(uint(P)%32))), 14736624, 4)))
	Q = 8
	hP = q8 ^ i(u(c8)>>(uint(Q)%32))
	q9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+1)), 0, 1))))
	ra = *I(p.Add(a, base.MemoryEA(m, v(u((q9^hP)&al<<(uint(P)%32))), 14736624, 4)))
	hQ = i(u(hP)>>(uint(Q)%32)) ^ ra
	rb = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+P)), 0, 1))))
	rc = *I(p.Add(a, base.MemoryEA(m, v(u((rb^hQ)&al<<(uint(P)%32))), 14736624, 4)))
	hR = i(u(hQ)>>(uint(Q)%32)) ^ rc
	rd = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+3)), 0, 1))))
	re = *I(p.Add(a, base.MemoryEA(m, v(u((rd^hR)&al<<(uint(P)%32))), 14736624, 4)))
	hS = i(u(hR)>>(uint(Q)%32)) ^ re
	rf = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 1))))
	rg = *I(p.Add(a, base.MemoryEA(m, v(u((rf^hS)&al<<(uint(P)%32))), 14736624, 4)))
	hT = i(u(hS)>>(uint(Q)%32)) ^ rg
	rh = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+5)), 0, 1))))
	ri = *I(p.Add(a, base.MemoryEA(m, v(u((rh^hT)&al<<(uint(P)%32))), 14736624, 4)))
	hU = i(u(hT)>>(uint(Q)%32)) ^ ri
	rj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+6)), 0, 1))))
	rk = *I(p.Add(a, base.MemoryEA(m, v(u((rj^hU)&al<<(uint(P)%32))), 14736624, 4)))
	hV = i(u(hU)>>(uint(Q)%32)) ^ rk
	hW = 7
	rl = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+hW)), 0, 1))))
	rm = *I(p.Add(a, base.MemoryEA(m, v(u((rl^hV)&al<<(uint(P)%32))), 14736624, 4)))
	hX = i(u(hV)>>(uint(Q)%32)) ^ rm
	hY = q + Q
	c9 = hO + -8
	if u(hW) < u(c9) {
		q = hY
		hO = c9
		c8 = hX
		goto bL
	}
	hZ = hY
	da = c9
	db = hX
bK:
	if da == 0 {
		h3 = db
		goto bM
	}
	dc = hZ
	h0 = da
	dd = db
bN:
	rn = i(*B(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 1))))
	ro = *I(p.Add(a, base.MemoryEA(m, v(u((rn^dd)&255<<2)), 14736624, 4)))
	h1 = ro ^ i(u(dd)>>8)
	h2 = h0 + -1
	if h2 != 0 {
		dc = dc + 1
		h0 = h2
		dd = h1
		goto bN
	}
	h3 = h1
bM:
	h4 = h3 ^ -1
	goto bA
bC:
	cO = aY + 1
	cP = aY
	cQ = bT
	cR = cN
bO:
	qG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 1))))
	qH = *I(p.Add(a, base.MemoryEA(m, v(u((qG^cR)&255<<2)), 14736624, 4)))
	cS = qH ^ i(u(cR)>>8)
	ha = 1
	cT = cP + ha
	cU = cQ + -1
	if cQ == ha {
		a9 = cT
		bU = cS
		bV = cU
		goto L
	}
	if cO&3 != 0 {
		cO = cO + 1
		cP = cT
		cQ = cU
		cR = cS
		goto bO
	}
	a9 = cT
	bU = cS
	bV = cU
	goto L
bD:
	bX = 0
	hc = bU
	hd = bX
	he = hb
	hf = bX
	hg = bX
	hh = bX
	as = a9
bP:
	qI = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	hi = qI ^ hh
	ba = 255
	bb = 2
	qJ = *I(p.Add(a, base.MemoryEA(m, v(u(hi&ba<<(uint(bb)%32))), 14737648, 4)))
	qK = *I(p.Add(a, v(u(as))+12))
	hj = qK ^ hg
	qL = *I(p.Add(a, base.MemoryEA(m, v(u(hj&ba<<(uint(bb)%32))), 14737648, 4)))
	qM = *I(p.Add(a, v(u(as))+8))
	hk = qM ^ hd
	qN = *I(p.Add(a, base.MemoryEA(m, v(u(hk&ba<<(uint(bb)%32))), 14737648, 4)))
	qO = *I(p.Add(a, v(u(as))+4))
	hl = qO ^ hf
	qP = *I(p.Add(a, base.MemoryEA(m, v(u(hl&ba<<(uint(bb)%32))), 14737648, 4)))
	qQ = *I(p.Add(a, u(as)))
	hm = qQ ^ hc
	qR = *I(p.Add(a, base.MemoryEA(m, v(u(hm&ba<<(uint(bb)%32))), 14737648, 4)))
	at = 0
	au = 8
	hn = qR
	ho = qN
	hp = qP
	hq = qL
	hr = qJ
bQ:
	bc = 255
	bd = 2
	qS = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(hi)>>(uint(au)%32))&bc<<(uint(bd)%32)+i(k[34]))), 0, 4)))
	cW = qS ^ hr
	qT = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(hj)>>(uint(au)%32))&bc<<(uint(bd)%32)+i(k[34]))), 0, 4)))
	cX = qT ^ hq
	qU = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(hk)>>(uint(au)%32))&bc<<(uint(bd)%32)+i(k[34]))), 0, 4)))
	cY = qU ^ ho
	qV = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(hl)>>(uint(au)%32))&bc<<(uint(bd)%32)+i(k[34]))), 0, 4)))
	cZ = qV ^ hp
	qW = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(hm)>>(uint(au)%32))&bc<<(uint(bd)%32)+i(k[34]))), 0, 4)))
	c0 = qW ^ hn
	hs = at + 1024
	if hs != 3072 {
		at = hs
		au = au + 8
		hn = c0
		ho = cY
		hp = cZ
		hq = cX
		hr = cW
		goto bQ
	}
	ht = he + -1
	if ht != 0 {
		hc = c0
		hd = cY
		he = ht
		hf = cZ
		hg = cX
		hh = cW
		as = as + 20
		goto bP
	}
	av = a9 + cV*20 + -20
	hu = c0
	hv = cY
	hw = cZ
	hx = cX
	hy = cW
	goto bE
E:
	*I(p.Add(a, v(u(c))+4)) = 73
	goto z
F:
	if b7 == 0 {
		goto bR
	}
	su = *I(p.Add(a, v(u(c))+8))
	base.MemoryCopy(m, su+bj, jb+jc, b7)
bR:
	sv = *I(p.Add(a, v(u(c))+20))
	dJ = sv + b7
	*I(p.Add(a, v(u(c))+20)) = dJ
	sw = *I(p.Add(a, v(u(c))+28))
	sx = *I(p.Add(a, base.MemoryEA(m, v(u(sw)), 44, 4)))
	if sx == 0 {
		goto M
	}
	if u(dJ) <= u(bj) {
		goto M
	}
	sy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	sz = *I(p.Add(a, v(u(c))+8))
	a1 = sz + bj
	b8 = dJ - bj
	if a1 != 0 {
		goto bS
	}
	j7 = 0
bT:
	*I(p.Add(a, v(u(l0))+48)) = j7
M:
	*I(p.Add(a, v(u(c))+32)) = 0
	goto E
bU:
	sr = *I(p.Add(a, v(u(c))+32))
	ss = *I(p.Add(a, v(u(c))+28))
	st = *I(p.Add(a, base.MemoryEA(m, v(u(ss)), 16, 4)))
	bj = 0
	b7 = dI
	jb = st
	jc = sr
	goto F
aV:
	dh = rx ^ -1
	if u(b1) < 23 {
		dA = a0
		b6 = b1
		dB = dh
		goto bV
	}
	if a0&3 != 0 {
		goto bW
	}
	be = a0
	b2 = dh
	b3 = b1
N:
	dp = base.I32_div_u_s(b3, i(20))
	ic = dp + -1
	if ic != 0 {
		goto bX
	}
	b4 = 0
	az = be
	iw = b2
	ix = b4
	iy = b4
	iz = b4
	iA = b4
bY:
	rQ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dv = rQ ^ iw
	iB = 4
bZ:
	rR = *I(p.Add(a, base.MemoryEA(m, v(u(dv&255<<2)), 14736624, 4)))
	iC = rR ^ i(u(dv)>>8)
	iD = iB + -1
	if iD != 0 {
		dv = iC
		iB = iD
		goto bZ
	}
	rS = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	dw = iy ^ rS ^ iC
	iE = 4
b0:
	rT = *I(p.Add(a, base.MemoryEA(m, v(u(dw&255<<2)), 14736624, 4)))
	iF = rT ^ i(u(dw)>>8)
	iG = iE + -1
	if iG != 0 {
		dw = iF
		iE = iG
		goto b0
	}
	rU = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	dx = ix ^ rU ^ iF
	iH = 4
b1:
	rV = *I(p.Add(a, base.MemoryEA(m, v(u(dx&255<<2)), 14736624, 4)))
	iI = rV ^ i(u(dx)>>8)
	iJ = iH + -1
	if iJ != 0 {
		dx = iI
		iH = iJ
		goto b1
	}
	rW = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	dy = iz ^ rW ^ iI
	iK = 4
b2:
	rX = *I(p.Add(a, base.MemoryEA(m, v(u(dy&255<<2)), 14736624, 4)))
	iL = rX ^ i(u(dy)>>8)
	iM = iK + -1
	if iM != 0 {
		dy = iL
		iK = iM
		goto b2
	}
	rY = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	iN = 4
	dz = iA ^ rY ^ iL
b3:
	rZ = *I(p.Add(a, base.MemoryEA(m, v(u(dz&255<<2)), 14736624, 4)))
	iO = rZ ^ i(u(dz)>>8)
	iP = iN + -1
	if iP != 0 {
		iN = iP
		dz = iO
		goto b3
	}
	dA = az + 20
	b6 = dp*-20 + b3
	dB = iO
bV:
	if u(b6) < 8 {
		i1 = dA
		dE = b6
		dF = dB
		goto b4
	}
	r = dA
	iQ = b6
	dC = dB
b5:
	r0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	am = 255
	R = 2
	r1 = *I(p.Add(a, base.MemoryEA(m, v(u((r0^dC)&am<<(uint(R)%32))), 14736624, 4)))
	S = 8
	iR = r1 ^ i(u(dC)>>(uint(S)%32))
	r2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+1)), 0, 1))))
	r3 = *I(p.Add(a, base.MemoryEA(m, v(u((r2^iR)&am<<(uint(R)%32))), 14736624, 4)))
	iS = i(u(iR)>>(uint(S)%32)) ^ r3
	r4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+R)), 0, 1))))
	r5 = *I(p.Add(a, base.MemoryEA(m, v(u((r4^iS)&am<<(uint(R)%32))), 14736624, 4)))
	iT = i(u(iS)>>(uint(S)%32)) ^ r5
	r6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+3)), 0, 1))))
	r7 = *I(p.Add(a, base.MemoryEA(m, v(u((r6^iT)&am<<(uint(R)%32))), 14736624, 4)))
	iU = i(u(iT)>>(uint(S)%32)) ^ r7
	r8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 1))))
	r9 = *I(p.Add(a, base.MemoryEA(m, v(u((r8^iU)&am<<(uint(R)%32))), 14736624, 4)))
	iV = i(u(iU)>>(uint(S)%32)) ^ r9
	sa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+5)), 0, 1))))
	sb = *I(p.Add(a, base.MemoryEA(m, v(u((sa^iV)&am<<(uint(R)%32))), 14736624, 4)))
	iW = i(u(iV)>>(uint(S)%32)) ^ sb
	sc = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+6)), 0, 1))))
	sd = *I(p.Add(a, base.MemoryEA(m, v(u((sc^iW)&am<<(uint(R)%32))), 14736624, 4)))
	iX = i(u(iW)>>(uint(S)%32)) ^ sd
	iY = 7
	se = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+iY)), 0, 1))))
	sf = *I(p.Add(a, base.MemoryEA(m, v(u((se^iX)&am<<(uint(R)%32))), 14736624, 4)))
	iZ = i(u(iX)>>(uint(S)%32)) ^ sf
	i0 = r + S
	dD = iQ + -8
	if u(iY) < u(dD) {
		r = i0
		iQ = dD
		dC = iZ
		goto b5
	}
	i1 = i0
	dE = dD
	dF = iZ
b4:
	if dE == 0 {
		i5 = dF
		goto b6
	}
	dG = i1
	i2 = dE
	dH = dF
b7:
	sg = i(*B(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 1))))
	sh = *I(p.Add(a, base.MemoryEA(m, v(u((sg^dH)&255<<2)), 14736624, 4)))
	i3 = sh ^ i(u(dH)>>8)
	i4 = i2 + -1
	if i4 != 0 {
		dG = dG + 1
		i2 = i4
		dH = i3
		goto b7
	}
	i5 = i3
b6:
	i6 = i5 ^ -1
	goto aW
bW:
	di = a0 + 1
	dj = a0
	dk = b1
	dl = dh
b8:
	rz = i(*B(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 1))))
	rA = *I(p.Add(a, base.MemoryEA(m, v(u((rz^dl)&255<<2)), 14736624, 4)))
	dm = rA ^ i(u(dl)>>8)
	ib = 1
	dn = dj + ib
	do = dk + -1
	if dk == ib {
		be = dn
		b2 = dm
		b3 = do
		goto N
	}
	if di&3 != 0 {
		di = di + 1
		dj = dn
		dk = do
		dl = dm
		goto b8
	}
	be = dn
	b2 = dm
	b3 = do
	goto N
bX:
	b5 = 0
	id = b2
	ie = b5
	ig = ic
	ih = b5
	ii = b5
	ij = b5
	aw = be
b9:
	rB = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	ik = rB ^ ij
	bf = 255
	bg = 2
	rC = *I(p.Add(a, base.MemoryEA(m, v(u(ik&bf<<(uint(bg)%32))), 14737648, 4)))
	rD = *I(p.Add(a, v(u(aw))+12))
	il = rD ^ ii
	rE = *I(p.Add(a, base.MemoryEA(m, v(u(il&bf<<(uint(bg)%32))), 14737648, 4)))
	rF = *I(p.Add(a, v(u(aw))+8))
	im = rF ^ ie
	rG = *I(p.Add(a, base.MemoryEA(m, v(u(im&bf<<(uint(bg)%32))), 14737648, 4)))
	rH = *I(p.Add(a, v(u(aw))+4))
	in = rH ^ ih
	rI = *I(p.Add(a, base.MemoryEA(m, v(u(in&bf<<(uint(bg)%32))), 14737648, 4)))
	rJ = *I(p.Add(a, u(aw)))
	io = rJ ^ id
	rK = *I(p.Add(a, base.MemoryEA(m, v(u(io&bf<<(uint(bg)%32))), 14737648, 4)))
	ax = 0
	ay = 8
	ip = rK
	iq = rG
	ir = rI
	is = rE
	it = rC
ca:
	bh = 255
	bi = 2
	rL = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(u(ik)>>(uint(ay)%32))&bh<<(uint(bi)%32)+i(k[34]))), 0, 4)))
	dq = rL ^ it
	rM = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(u(il)>>(uint(ay)%32))&bh<<(uint(bi)%32)+i(k[34]))), 0, 4)))
	dr = rM ^ is
	rN = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(u(im)>>(uint(ay)%32))&bh<<(uint(bi)%32)+i(k[34]))), 0, 4)))
	ds = rN ^ iq
	rO = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(u(in)>>(uint(ay)%32))&bh<<(uint(bi)%32)+i(k[34]))), 0, 4)))
	dt = rO ^ ir
	rP = *I(p.Add(a, base.MemoryEA(m, v(u(ax+i(u(io)>>(uint(ay)%32))&bh<<(uint(bi)%32)+i(k[34]))), 0, 4)))
	du = rP ^ ip
	iu = ax + 1024
	if iu != 3072 {
		ax = iu
		ay = ay + 8
		ip = du
		iq = ds
		ir = dt
		is = dr
		it = dq
		goto ca
	}
	iv = ig + -1
	if iv != 0 {
		id = du
		ie = ds
		ig = iv
		ih = dt
		ii = dr
		ij = dq
		aw = aw + 20
		goto b9
	}
	az = be + dp*20 + -20
	iw = du
	ix = ds
	iy = dt
	iz = dr
	iA = dq
	goto bY
aX:
	s = i7
	goto aY
a0:
	dI = ia - b0
	ja = *I(p.Add(a, v(u(c))+12))
	if u(ja) < u(dI) {
		aZ = 0
		h9 = ja
		ia = dI
		goto aT
	}
	goto bU
bS:
	dK = sy ^ -1
	if u(b8) < 23 {
		d3 = a1
		cd = b8
		d4 = dK
		goto cb
	}
	if a1&3 != 0 {
		goto cc
	}
	bk = a1
	b9 = dK
	ca = b8
O:
	dS = base.I32_div_u_s(ca, i(20))
	je = dS + -1
	if je != 0 {
		goto cd
	}
	cb = 0
	aD = bk
	jx = b9
	jy = cb
	jz = cb
	jA = cb
	jB = cb
ce:
	sR = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	dY = sR ^ jx
	jC = 4
cf:
	sS = *I(p.Add(a, base.MemoryEA(m, v(u(dY&255<<2)), 14736624, 4)))
	jD = sS ^ i(u(dY)>>8)
	jE = jC + -1
	if jE != 0 {
		dY = jD
		jC = jE
		goto cf
	}
	sT = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	dZ = jz ^ sT ^ jD
	jF = 4
cg:
	sU = *I(p.Add(a, base.MemoryEA(m, v(u(dZ&255<<2)), 14736624, 4)))
	jG = sU ^ i(u(dZ)>>8)
	jH = jF + -1
	if jH != 0 {
		dZ = jG
		jF = jH
		goto cg
	}
	sV = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	d0 = jy ^ sV ^ jG
	jI = 4
ch:
	sW = *I(p.Add(a, base.MemoryEA(m, v(u(d0&255<<2)), 14736624, 4)))
	jJ = sW ^ i(u(d0)>>8)
	jK = jI + -1
	if jK != 0 {
		d0 = jJ
		jI = jK
		goto ch
	}
	sX = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	d1 = jA ^ sX ^ jJ
	jL = 4
ci:
	sY = *I(p.Add(a, base.MemoryEA(m, v(u(d1&255<<2)), 14736624, 4)))
	jM = sY ^ i(u(d1)>>8)
	jN = jL + -1
	if jN != 0 {
		d1 = jM
		jL = jN
		goto ci
	}
	sZ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 4)))
	jO = 4
	d2 = jB ^ sZ ^ jM
cj:
	s0 = *I(p.Add(a, base.MemoryEA(m, v(u(d2&255<<2)), 14736624, 4)))
	jP = s0 ^ i(u(d2)>>8)
	jQ = jO + -1
	if jQ != 0 {
		jO = jQ
		d2 = jP
		goto cj
	}
	d3 = aD + 20
	cd = dS*-20 + ca
	d4 = jP
cb:
	if u(cd) < 8 {
		j2 = d3
		d7 = cd
		d8 = d4
		goto ck
	}
	t = d3
	jR = cd
	d5 = d4
cl:
	s1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	an = 255
	U = 2
	s2 = *I(p.Add(a, base.MemoryEA(m, v(u((s1^d5)&an<<(uint(U)%32))), 14736624, 4)))
	V = 8
	jS = s2 ^ i(u(d5)>>(uint(V)%32))
	s3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+1)), 0, 1))))
	s4 = *I(p.Add(a, base.MemoryEA(m, v(u((s3^jS)&an<<(uint(U)%32))), 14736624, 4)))
	jT = i(u(jS)>>(uint(V)%32)) ^ s4
	s5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+U)), 0, 1))))
	s6 = *I(p.Add(a, base.MemoryEA(m, v(u((s5^jT)&an<<(uint(U)%32))), 14736624, 4)))
	jU = i(u(jT)>>(uint(V)%32)) ^ s6
	s7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+3)), 0, 1))))
	s8 = *I(p.Add(a, base.MemoryEA(m, v(u((s7^jU)&an<<(uint(U)%32))), 14736624, 4)))
	jV = i(u(jU)>>(uint(V)%32)) ^ s8
	s9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 1))))
	ta = *I(p.Add(a, base.MemoryEA(m, v(u((s9^jV)&an<<(uint(U)%32))), 14736624, 4)))
	jW = i(u(jV)>>(uint(V)%32)) ^ ta
	tb = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+5)), 0, 1))))
	tc = *I(p.Add(a, base.MemoryEA(m, v(u((tb^jW)&an<<(uint(U)%32))), 14736624, 4)))
	jX = i(u(jW)>>(uint(V)%32)) ^ tc
	td = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+6)), 0, 1))))
	te = *I(p.Add(a, base.MemoryEA(m, v(u((td^jX)&an<<(uint(U)%32))), 14736624, 4)))
	jY = i(u(jX)>>(uint(V)%32)) ^ te
	jZ = 7
	tf = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+jZ)), 0, 1))))
	tg = *I(p.Add(a, base.MemoryEA(m, v(u((tf^jY)&an<<(uint(U)%32))), 14736624, 4)))
	j0 = i(u(jY)>>(uint(V)%32)) ^ tg
	j1 = t + V
	d6 = jR + -8
	if u(jZ) < u(d6) {
		t = j1
		jR = d6
		d5 = j0
		goto cl
	}
	j2 = j1
	d7 = d6
	d8 = j0
ck:
	if d7 == 0 {
		j6 = d8
		goto cm
	}
	d9 = j2
	j3 = d7
	ea = d8
cn:
	th = i(*B(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 1))))
	ti = *I(p.Add(a, base.MemoryEA(m, v(u((th^ea)&255<<2)), 14736624, 4)))
	j4 = ti ^ i(u(ea)>>8)
	j5 = j3 + -1
	if j5 != 0 {
		d9 = d9 + 1
		j3 = j5
		ea = j4
		goto cn
	}
	j6 = j4
cm:
	j7 = j6 ^ -1
	goto bT
cc:
	dL = a1 + 1
	dM = a1
	dN = b8
	dO = dK
co:
	sA = i(*B(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 1))))
	sB = *I(p.Add(a, base.MemoryEA(m, v(u((sA^dO)&255<<2)), 14736624, 4)))
	dP = sB ^ i(u(dO)>>8)
	jd = 1
	dQ = dM + jd
	dR = dN + -1
	if dN == jd {
		bk = dQ
		b9 = dP
		ca = dR
		goto O
	}
	if dL&3 != 0 {
		dL = dL + 1
		dM = dQ
		dN = dR
		dO = dP
		goto co
	}
	bk = dQ
	b9 = dP
	ca = dR
	goto O
cd:
	cc = 0
	jf = b9
	jg = cc
	jh = je
	ji = cc
	jj = cc
	jk = cc
	aA = bk
cp:
	sC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	jl = sC ^ jk
	bl = 255
	bm = 2
	sD = *I(p.Add(a, base.MemoryEA(m, v(u(jl&bl<<(uint(bm)%32))), 14737648, 4)))
	sE = *I(p.Add(a, v(u(aA))+12))
	jm = sE ^ jj
	sF = *I(p.Add(a, base.MemoryEA(m, v(u(jm&bl<<(uint(bm)%32))), 14737648, 4)))
	sG = *I(p.Add(a, v(u(aA))+8))
	jn = sG ^ jg
	sH = *I(p.Add(a, base.MemoryEA(m, v(u(jn&bl<<(uint(bm)%32))), 14737648, 4)))
	sI = *I(p.Add(a, v(u(aA))+4))
	jo = sI ^ ji
	sJ = *I(p.Add(a, base.MemoryEA(m, v(u(jo&bl<<(uint(bm)%32))), 14737648, 4)))
	sK = *I(p.Add(a, u(aA)))
	jp = sK ^ jf
	sL = *I(p.Add(a, base.MemoryEA(m, v(u(jp&bl<<(uint(bm)%32))), 14737648, 4)))
	aB = 0
	aC = 8
	jq = sL
	jr = sH
	js = sJ
	jt = sF
	ju = sD
cq:
	bn = 255
	bo = 2
	sM = *I(p.Add(a, base.MemoryEA(m, v(u(aB+i(u(jl)>>(uint(aC)%32))&bn<<(uint(bo)%32)+i(k[34]))), 0, 4)))
	dT = sM ^ ju
	sN = *I(p.Add(a, base.MemoryEA(m, v(u(aB+i(u(jm)>>(uint(aC)%32))&bn<<(uint(bo)%32)+i(k[34]))), 0, 4)))
	dU = sN ^ jt
	sO = *I(p.Add(a, base.MemoryEA(m, v(u(aB+i(u(jn)>>(uint(aC)%32))&bn<<(uint(bo)%32)+i(k[34]))), 0, 4)))
	dV = sO ^ jr
	sP = *I(p.Add(a, base.MemoryEA(m, v(u(aB+i(u(jo)>>(uint(aC)%32))&bn<<(uint(bo)%32)+i(k[34]))), 0, 4)))
	dW = sP ^ js
	sQ = *I(p.Add(a, base.MemoryEA(m, v(u(aB+i(u(jp)>>(uint(aC)%32))&bn<<(uint(bo)%32)+i(k[34]))), 0, 4)))
	dX = sQ ^ jq
	jv = aB + 1024
	if jv != 3072 {
		aB = jv
		aC = aC + 8
		jq = dX
		jr = dV
		js = dW
		jt = dU
		ju = dT
		goto cq
	}
	jw = jh + -1
	if jw != 0 {
		jf = dX
		jg = dV
		jh = jw
		ji = dW
		jj = dU
		jk = dT
		aA = aA + 20
		goto cp
	}
	aD = bk + dS*20 + -20
	jx = dX
	jy = dV
	jz = dW
	jA = dU
	jB = dT
	goto ce
aM:
	eb = to ^ -1
	if u(cf) < 23 {
		eu = a2
		ck = cf
		ev = eb
		goto cr
	}
	if a2&3 != 0 {
		goto cs
	}
	bq = a2
	cg = eb
	ch = cf
P:
	ej = base.I32_div_u_s(ch, i(20))
	ka = ej + -1
	if ka != 0 {
		goto ct
	}
	ci = 0
	aH = bq
	kt = cg
	ku = ci
	kv = ci
	kw = ci
	kx = ci
cu:
	tH = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	ep = tH ^ kt
	ky = 4
cv:
	tI = *I(p.Add(a, base.MemoryEA(m, v(u(ep&255<<2)), 14736624, 4)))
	kz = tI ^ i(u(ep)>>8)
	kA = ky + -1
	if kA != 0 {
		ep = kz
		ky = kA
		goto cv
	}
	tJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	eq = kv ^ tJ ^ kz
	kB = 4
cw:
	tK = *I(p.Add(a, base.MemoryEA(m, v(u(eq&255<<2)), 14736624, 4)))
	kC = tK ^ i(u(eq)>>8)
	kD = kB + -1
	if kD != 0 {
		eq = kC
		kB = kD
		goto cw
	}
	tL = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	er = ku ^ tL ^ kC
	kE = 4
cx:
	tM = *I(p.Add(a, base.MemoryEA(m, v(u(er&255<<2)), 14736624, 4)))
	kF = tM ^ i(u(er)>>8)
	kG = kE + -1
	if kG != 0 {
		er = kF
		kE = kG
		goto cx
	}
	tN = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	es = kw ^ tN ^ kF
	kH = 4
cy:
	tO = *I(p.Add(a, base.MemoryEA(m, v(u(es&255<<2)), 14736624, 4)))
	kI = tO ^ i(u(es)>>8)
	kJ = kH + -1
	if kJ != 0 {
		es = kI
		kH = kJ
		goto cy
	}
	tP = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 16, 4)))
	kK = 4
	et = kx ^ tP ^ kI
cz:
	tQ = *I(p.Add(a, base.MemoryEA(m, v(u(et&255<<2)), 14736624, 4)))
	kL = tQ ^ i(u(et)>>8)
	kM = kK + -1
	if kM != 0 {
		kK = kM
		et = kL
		goto cz
	}
	eu = aH + 20
	ck = ej*-20 + ch
	ev = kL
cr:
	if u(ck) < 8 {
		kY = eu
		ey = ck
		ez = ev
		goto cA
	}
	w = eu
	kN = ck
	ew = ev
cB:
	tR = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ao = 255
	W = 2
	tS = *I(p.Add(a, base.MemoryEA(m, v(u((tR^ew)&ao<<(uint(W)%32))), 14736624, 4)))
	X = 8
	kO = tS ^ i(u(ew)>>(uint(X)%32))
	tT = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+1)), 0, 1))))
	tU = *I(p.Add(a, base.MemoryEA(m, v(u((tT^kO)&ao<<(uint(W)%32))), 14736624, 4)))
	kP = i(u(kO)>>(uint(X)%32)) ^ tU
	tV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+W)), 0, 1))))
	tW = *I(p.Add(a, base.MemoryEA(m, v(u((tV^kP)&ao<<(uint(W)%32))), 14736624, 4)))
	kQ = i(u(kP)>>(uint(X)%32)) ^ tW
	tX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+3)), 0, 1))))
	tY = *I(p.Add(a, base.MemoryEA(m, v(u((tX^kQ)&ao<<(uint(W)%32))), 14736624, 4)))
	kR = i(u(kQ)>>(uint(X)%32)) ^ tY
	tZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 1))))
	t0 = *I(p.Add(a, base.MemoryEA(m, v(u((tZ^kR)&ao<<(uint(W)%32))), 14736624, 4)))
	kS = i(u(kR)>>(uint(X)%32)) ^ t0
	t1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+5)), 0, 1))))
	t2 = *I(p.Add(a, base.MemoryEA(m, v(u((t1^kS)&ao<<(uint(W)%32))), 14736624, 4)))
	kT = i(u(kS)>>(uint(X)%32)) ^ t2
	t3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+6)), 0, 1))))
	t4 = *I(p.Add(a, base.MemoryEA(m, v(u((t3^kT)&ao<<(uint(W)%32))), 14736624, 4)))
	kU = i(u(kT)>>(uint(X)%32)) ^ t4
	kV = 7
	t5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+kV)), 0, 1))))
	t6 = *I(p.Add(a, base.MemoryEA(m, v(u((t5^kU)&ao<<(uint(W)%32))), 14736624, 4)))
	kW = i(u(kU)>>(uint(X)%32)) ^ t6
	kX = w + X
	ex = kN + -8
	if u(kV) < u(ex) {
		w = kX
		kN = ex
		ew = kW
		goto cB
	}
	kY = kX
	ey = ex
	ez = kW
cA:
	if ey == 0 {
		k2 = ez
		goto cC
	}
	eA = kY
	kZ = ey
	eB = ez
cD:
	t7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 1))))
	t8 = *I(p.Add(a, base.MemoryEA(m, v(u((t7^eB)&255<<2)), 14736624, 4)))
	k0 = t8 ^ i(u(eB)>>8)
	k1 = kZ + -1
	if k1 != 0 {
		eA = eA + 1
		kZ = k1
		eB = k0
		goto cD
	}
	k2 = k0
cC:
	k3 = k2 ^ -1
	goto aN
cs:
	ec = a2 + 1
	ed = a2
	ee = cf
	ef = eb
cE:
	tq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 1))))
	tr = *I(p.Add(a, base.MemoryEA(m, v(u((tq^ef)&255<<2)), 14736624, 4)))
	eg = tr ^ i(u(ef)>>8)
	j9 = 1
	eh = ed + j9
	ei = ee + -1
	if ee == j9 {
		bq = eh
		cg = eg
		ch = ei
		goto P
	}
	if ec&3 != 0 {
		ec = ec + 1
		ed = eh
		ee = ei
		ef = eg
		goto cE
	}
	bq = eh
	cg = eg
	ch = ei
	goto P
ct:
	cj = 0
	kb = cg
	kc = cj
	kd = ka
	ke = cj
	kf = cj
	kg = cj
	aE = bq
cF:
	ts = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	kh = ts ^ kg
	br = 255
	bs = 2
	tt = *I(p.Add(a, base.MemoryEA(m, v(u(kh&br<<(uint(bs)%32))), 14737648, 4)))
	tu = *I(p.Add(a, v(u(aE))+12))
	ki = tu ^ kf
	tv = *I(p.Add(a, base.MemoryEA(m, v(u(ki&br<<(uint(bs)%32))), 14737648, 4)))
	tw = *I(p.Add(a, v(u(aE))+8))
	kj = tw ^ kc
	tx = *I(p.Add(a, base.MemoryEA(m, v(u(kj&br<<(uint(bs)%32))), 14737648, 4)))
	ty = *I(p.Add(a, v(u(aE))+4))
	kk = ty ^ ke
	tz = *I(p.Add(a, base.MemoryEA(m, v(u(kk&br<<(uint(bs)%32))), 14737648, 4)))
	tA = *I(p.Add(a, u(aE)))
	kl = tA ^ kb
	tB = *I(p.Add(a, base.MemoryEA(m, v(u(kl&br<<(uint(bs)%32))), 14737648, 4)))
	aF = 0
	aG = 8
	km = tB
	kn = tx
	ko = tz
	kp = tv
	kq = tt
cG:
	bt = 255
	bu = 2
	tC = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(kh)>>(uint(aG)%32))&bt<<(uint(bu)%32)+i(k[34]))), 0, 4)))
	ek = tC ^ kq
	tD = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(ki)>>(uint(aG)%32))&bt<<(uint(bu)%32)+i(k[34]))), 0, 4)))
	el = tD ^ kp
	tE = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(kj)>>(uint(aG)%32))&bt<<(uint(bu)%32)+i(k[34]))), 0, 4)))
	em = tE ^ kn
	tF = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(kk)>>(uint(aG)%32))&bt<<(uint(bu)%32)+i(k[34]))), 0, 4)))
	en = tF ^ ko
	tG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+i(u(kl)>>(uint(aG)%32))&bt<<(uint(bu)%32)+i(k[34]))), 0, 4)))
	eo = tG ^ km
	kr = aF + 1024
	if kr != 3072 {
		aF = kr
		aG = aG + 8
		km = eo
		kn = em
		ko = en
		kp = el
		kq = ek
		goto cG
	}
	ks = kd + -1
	if ks != 0 {
		kb = eo
		kc = em
		kd = ks
		ke = en
		kf = el
		kg = ek
		aE = aE + 20
		goto cF
	}
	aH = bq + ej*20 + -20
	kt = eo
	ku = em
	kv = en
	kw = el
	kx = ek
	goto cu
aO:
	x = k4
	goto aP
aR:
	eD = um ^ -1
	if u(cl) < 23 {
		eW = a3
		cq = cl
		eX = eD
		goto cH
	}
	if a3&3 != 0 {
		goto cI
	}
	bw = a3
	cm = eD
	cn = cl
Q:
	eL = base.I32_div_u_s(cn, i(20))
	le = eL + -1
	if le != 0 {
		goto cJ
	}
	co = 0
	aL = bw
	lx = cm
	ly = co
	lz = co
	lA = co
	lB = co
cK:
	uF = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	eR = uF ^ lx
	lC = 4
cL:
	uG = *I(p.Add(a, base.MemoryEA(m, v(u(eR&255<<2)), 14736624, 4)))
	lD = uG ^ i(u(eR)>>8)
	lE = lC + -1
	if lE != 0 {
		eR = lD
		lC = lE
		goto cL
	}
	uH = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	eS = lz ^ uH ^ lD
	lF = 4
cM:
	uI = *I(p.Add(a, base.MemoryEA(m, v(u(eS&255<<2)), 14736624, 4)))
	lG = uI ^ i(u(eS)>>8)
	lH = lF + -1
	if lH != 0 {
		eS = lG
		lF = lH
		goto cM
	}
	uJ = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	eT = ly ^ uJ ^ lG
	lI = 4
cN:
	uK = *I(p.Add(a, base.MemoryEA(m, v(u(eT&255<<2)), 14736624, 4)))
	lJ = uK ^ i(u(eT)>>8)
	lK = lI + -1
	if lK != 0 {
		eT = lJ
		lI = lK
		goto cN
	}
	uL = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	eU = lA ^ uL ^ lJ
	lL = 4
cO:
	uM = *I(p.Add(a, base.MemoryEA(m, v(u(eU&255<<2)), 14736624, 4)))
	lM = uM ^ i(u(eU)>>8)
	lN = lL + -1
	if lN != 0 {
		eU = lM
		lL = lN
		goto cO
	}
	uN = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	lO = 4
	eV = lB ^ uN ^ lM
cP:
	uO = *I(p.Add(a, base.MemoryEA(m, v(u(eV&255<<2)), 14736624, 4)))
	lP = uO ^ i(u(eV)>>8)
	lQ = lO + -1
	if lQ != 0 {
		lO = lQ
		eV = lP
		goto cP
	}
	eW = aL + 20
	cq = eL*-20 + cn
	eX = lP
cH:
	if u(cq) < 8 {
		l4 = eW
		e0 = cq
		e1 = eX
		goto cQ
	}
	y = eW
	lR = cq
	eY = eX
cR:
	uP = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ap = 255
	Z = 2
	uQ = *I(p.Add(a, base.MemoryEA(m, v(u((uP^eY)&ap<<(uint(Z)%32))), 14736624, 4)))
	aa = 8
	lS = uQ ^ i(u(eY)>>(uint(aa)%32))
	uR = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+1)), 0, 1))))
	uS = *I(p.Add(a, base.MemoryEA(m, v(u((uR^lS)&ap<<(uint(Z)%32))), 14736624, 4)))
	lT = i(u(lS)>>(uint(aa)%32)) ^ uS
	uT = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+Z)), 0, 1))))
	uU = *I(p.Add(a, base.MemoryEA(m, v(u((uT^lT)&ap<<(uint(Z)%32))), 14736624, 4)))
	lU = i(u(lT)>>(uint(aa)%32)) ^ uU
	uV = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+3)), 0, 1))))
	uW = *I(p.Add(a, base.MemoryEA(m, v(u((uV^lU)&ap<<(uint(Z)%32))), 14736624, 4)))
	lV = i(u(lU)>>(uint(aa)%32)) ^ uW
	uX = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 1))))
	uY = *I(p.Add(a, base.MemoryEA(m, v(u((uX^lV)&ap<<(uint(Z)%32))), 14736624, 4)))
	lW = i(u(lV)>>(uint(aa)%32)) ^ uY
	uZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+5)), 0, 1))))
	u0 = *I(p.Add(a, base.MemoryEA(m, v(u((uZ^lW)&ap<<(uint(Z)%32))), 14736624, 4)))
	lX = i(u(lW)>>(uint(aa)%32)) ^ u0
	u1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))))
	u2 = *I(p.Add(a, base.MemoryEA(m, v(u((u1^lX)&ap<<(uint(Z)%32))), 14736624, 4)))
	lY = i(u(lX)>>(uint(aa)%32)) ^ u2
	lZ = 7
	u3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+lZ)), 0, 1))))
	u4 = *I(p.Add(a, base.MemoryEA(m, v(u((u3^lY)&ap<<(uint(Z)%32))), 14736624, 4)))
	l2 = i(u(lY)>>(uint(aa)%32)) ^ u4
	l3 = y + aa
	eZ = lR + -8
	if u(lZ) < u(eZ) {
		y = l3
		lR = eZ
		eY = l2
		goto cR
	}
	l4 = l3
	e0 = eZ
	e1 = l2
cQ:
	if e0 == 0 {
		l8 = e1
		goto cS
	}
	e2 = l4
	l5 = e0
	e3 = e1
cT:
	u5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e2)), 0, 1))))
	u6 = *I(p.Add(a, base.MemoryEA(m, v(u((u5^e3)&255<<2)), 14736624, 4)))
	l6 = u6 ^ i(u(e3)>>8)
	l7 = l5 + -1
	if l7 != 0 {
		e2 = e2 + 1
		l5 = l7
		e3 = l6
		goto cT
	}
	l8 = l6
cS:
	l9 = l8 ^ -1
	goto aS
cI:
	eE = a3 + 1
	eF = a3
	eG = cl
	eH = eD
cU:
	uo = i(*B(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 1))))
	up = *I(p.Add(a, base.MemoryEA(m, v(u((uo^eH)&255<<2)), 14736624, 4)))
	eI = up ^ i(u(eH)>>8)
	ld = 1
	eJ = eF + ld
	eK = eG + -1
	if eG == ld {
		bw = eJ
		cm = eI
		cn = eK
		goto Q
	}
	if eE&3 != 0 {
		eE = eE + 1
		eF = eJ
		eG = eK
		eH = eI
		goto cU
	}
	bw = eJ
	cm = eI
	cn = eK
	goto Q
cJ:
	cp = 0
	lf = cm
	lg = cp
	lh = le
	li = cp
	lj = cp
	lk = cp
	aI = bw
cV:
	uq = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4)))
	ll = uq ^ lk
	bx = 255
	by = 2
	ur = *I(p.Add(a, base.MemoryEA(m, v(u(ll&bx<<(uint(by)%32))), 14737648, 4)))
	us = *I(p.Add(a, v(u(aI))+12))
	lm = us ^ lj
	ut = *I(p.Add(a, base.MemoryEA(m, v(u(lm&bx<<(uint(by)%32))), 14737648, 4)))
	uu = *I(p.Add(a, v(u(aI))+8))
	ln = uu ^ lg
	uv = *I(p.Add(a, base.MemoryEA(m, v(u(ln&bx<<(uint(by)%32))), 14737648, 4)))
	uw = *I(p.Add(a, v(u(aI))+4))
	lo = uw ^ li
	ux = *I(p.Add(a, base.MemoryEA(m, v(u(lo&bx<<(uint(by)%32))), 14737648, 4)))
	uy = *I(p.Add(a, u(aI)))
	lp = uy ^ lf
	uz = *I(p.Add(a, base.MemoryEA(m, v(u(lp&bx<<(uint(by)%32))), 14737648, 4)))
	aJ = 0
	aK = 8
	lq = uz
	lr = uv
	ls = ux
	lt = ut
	lu = ur
cW:
	bz = 255
	bA = 2
	uA = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+i(u(ll)>>(uint(aK)%32))&bz<<(uint(bA)%32)+i(k[34]))), 0, 4)))
	eM = uA ^ lu
	uB = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+i(u(lm)>>(uint(aK)%32))&bz<<(uint(bA)%32)+i(k[34]))), 0, 4)))
	eN = uB ^ lt
	uC = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+i(u(ln)>>(uint(aK)%32))&bz<<(uint(bA)%32)+i(k[34]))), 0, 4)))
	eO = uC ^ lr
	uD = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+i(u(lo)>>(uint(aK)%32))&bz<<(uint(bA)%32)+i(k[34]))), 0, 4)))
	eP = uD ^ ls
	uE = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+i(u(lp)>>(uint(aK)%32))&bz<<(uint(bA)%32)+i(k[34]))), 0, 4)))
	eQ = uE ^ lq
	lv = aJ + 1024
	if lv != 3072 {
		aJ = lv
		aK = aK + 8
		lq = eQ
		lr = eO
		ls = eP
		lt = eN
		lu = eM
		goto cW
	}
	lw = lh + -1
	if lw != 0 {
		lf = eQ
		lg = eO
		lh = lw
		li = eP
		lj = eN
		lk = eM
		aI = aI + 20
		goto cV
	}
	aL = bw + eL*20 + -20
	lx = eQ
	ly = eO
	lz = eP
	lA = eN
	lB = eM
	goto cK
aC:
	e4 = vc ^ -1
	if u(cs) < 23 {
		fn = a4
		cx = cs
		fo = e4
		goto cX
	}
	if a4&3 != 0 {
		goto cY
	}
	bC = a4
	ct = e4
	cu = cs
R:
	fc = base.I32_div_u_s(cu, i(20))
	mc = fc + -1
	if mc != 0 {
		goto cZ
	}
	cv = 0
	aP = bC
	mv = ct
	mw = cv
	mx = cv
	my = cv
	mz = cv
c0:
	vv = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	fi = vv ^ mv
	mA = 4
c1:
	vw = *I(p.Add(a, base.MemoryEA(m, v(u(fi&255<<2)), 14736624, 4)))
	mB = vw ^ i(u(fi)>>8)
	mC = mA + -1
	if mC != 0 {
		fi = mB
		mA = mC
		goto c1
	}
	vx = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	fj = mx ^ vx ^ mB
	mD = 4
c2:
	vy = *I(p.Add(a, base.MemoryEA(m, v(u(fj&255<<2)), 14736624, 4)))
	mE = vy ^ i(u(fj)>>8)
	mF = mD + -1
	if mF != 0 {
		fj = mE
		mD = mF
		goto c2
	}
	vz = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	fk = mw ^ vz ^ mE
	mG = 4
c3:
	vA = *I(p.Add(a, base.MemoryEA(m, v(u(fk&255<<2)), 14736624, 4)))
	mH = vA ^ i(u(fk)>>8)
	mI = mG + -1
	if mI != 0 {
		fk = mH
		mG = mI
		goto c3
	}
	vB = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	fl = my ^ vB ^ mH
	mJ = 4
c4:
	vC = *I(p.Add(a, base.MemoryEA(m, v(u(fl&255<<2)), 14736624, 4)))
	mK = vC ^ i(u(fl)>>8)
	mL = mJ + -1
	if mL != 0 {
		fl = mK
		mJ = mL
		goto c4
	}
	vD = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4)))
	mM = 4
	fm = mz ^ vD ^ mK
c5:
	vE = *I(p.Add(a, base.MemoryEA(m, v(u(fm&255<<2)), 14736624, 4)))
	mN = vE ^ i(u(fm)>>8)
	mO = mM + -1
	if mO != 0 {
		mM = mO
		fm = mN
		goto c5
	}
	fn = aP + 20
	cx = fc*-20 + cu
	fo = mN
cX:
	if u(cx) < 8 {
		m0 = fn
		fr = cx
		fs = fo
		goto c6
	}
	z = fn
	mP = cx
	fp = fo
c7:
	vF = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aq = 255
	ab = 2
	vG = *I(p.Add(a, base.MemoryEA(m, v(u((vF^fp)&aq<<(uint(ab)%32))), 14736624, 4)))
	ac = 8
	mQ = vG ^ i(u(fp)>>(uint(ac)%32))
	vH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1)), 0, 1))))
	vI = *I(p.Add(a, base.MemoryEA(m, v(u((vH^mQ)&aq<<(uint(ab)%32))), 14736624, 4)))
	mR = i(u(mQ)>>(uint(ac)%32)) ^ vI
	vJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+ab)), 0, 1))))
	vK = *I(p.Add(a, base.MemoryEA(m, v(u((vJ^mR)&aq<<(uint(ab)%32))), 14736624, 4)))
	mS = i(u(mR)>>(uint(ac)%32)) ^ vK
	vL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+3)), 0, 1))))
	vM = *I(p.Add(a, base.MemoryEA(m, v(u((vL^mS)&aq<<(uint(ab)%32))), 14736624, 4)))
	mT = i(u(mS)>>(uint(ac)%32)) ^ vM
	vN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+4)), 0, 1))))
	vO = *I(p.Add(a, base.MemoryEA(m, v(u((vN^mT)&aq<<(uint(ab)%32))), 14736624, 4)))
	mU = i(u(mT)>>(uint(ac)%32)) ^ vO
	vP = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+5)), 0, 1))))
	vQ = *I(p.Add(a, base.MemoryEA(m, v(u((vP^mU)&aq<<(uint(ab)%32))), 14736624, 4)))
	mV = i(u(mU)>>(uint(ac)%32)) ^ vQ
	vR = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+6)), 0, 1))))
	vS = *I(p.Add(a, base.MemoryEA(m, v(u((vR^mV)&aq<<(uint(ab)%32))), 14736624, 4)))
	mW = i(u(mV)>>(uint(ac)%32)) ^ vS
	mX = 7
	vT = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+mX)), 0, 1))))
	vU = *I(p.Add(a, base.MemoryEA(m, v(u((vT^mW)&aq<<(uint(ab)%32))), 14736624, 4)))
	mY = i(u(mW)>>(uint(ac)%32)) ^ vU
	mZ = z + ac
	fq = mP + -8
	if u(mX) < u(fq) {
		z = mZ
		mP = fq
		fp = mY
		goto c7
	}
	m0 = mZ
	fr = fq
	fs = mY
c6:
	if fr == 0 {
		m4 = fs
		goto c8
	}
	ft = m0
	m1 = fr
	fu = fs
c9:
	vV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 1))))
	vW = *I(p.Add(a, base.MemoryEA(m, v(u((vV^fu)&255<<2)), 14736624, 4)))
	m2 = vW ^ i(u(fu)>>8)
	m3 = m1 + -1
	if m3 != 0 {
		ft = ft + 1
		m1 = m3
		fu = m2
		goto c9
	}
	m4 = m2
c8:
	m5 = m4 ^ -1
	goto aD
cY:
	e5 = a4 + 1
	e6 = a4
	e7 = cs
	e8 = e4
da:
	ve = i(*B(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 1))))
	vf = *I(p.Add(a, base.MemoryEA(m, v(u((ve^e8)&255<<2)), 14736624, 4)))
	e9 = vf ^ i(u(e8)>>8)
	mb = 1
	fa = e6 + mb
	fb = e7 + -1
	if e7 == mb {
		bC = fa
		ct = e9
		cu = fb
		goto R
	}
	if e5&3 != 0 {
		e5 = e5 + 1
		e6 = fa
		e7 = fb
		e8 = e9
		goto da
	}
	bC = fa
	ct = e9
	cu = fb
	goto R
cZ:
	cw = 0
	md = ct
	me = cw
	mf = mc
	mg = cw
	mh = cw
	mi = cw
	aM = bC
db:
	vg = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	mj = vg ^ mi
	bD = 255
	bE = 2
	vh = *I(p.Add(a, base.MemoryEA(m, v(u(mj&bD<<(uint(bE)%32))), 14737648, 4)))
	vi = *I(p.Add(a, v(u(aM))+12))
	mk = vi ^ mh
	vj = *I(p.Add(a, base.MemoryEA(m, v(u(mk&bD<<(uint(bE)%32))), 14737648, 4)))
	vk = *I(p.Add(a, v(u(aM))+8))
	ml = vk ^ me
	vl = *I(p.Add(a, base.MemoryEA(m, v(u(ml&bD<<(uint(bE)%32))), 14737648, 4)))
	vm = *I(p.Add(a, v(u(aM))+4))
	mm = vm ^ mg
	vn = *I(p.Add(a, base.MemoryEA(m, v(u(mm&bD<<(uint(bE)%32))), 14737648, 4)))
	vo = *I(p.Add(a, u(aM)))
	mn = vo ^ md
	vp = *I(p.Add(a, base.MemoryEA(m, v(u(mn&bD<<(uint(bE)%32))), 14737648, 4)))
	aN = 0
	aO = 8
	mo = vp
	mp = vl
	mq = vn
	mr = vj
	ms = vh
dc:
	bF = 255
	bG = 2
	vq = *I(p.Add(a, base.MemoryEA(m, v(u(aN+i(u(mj)>>(uint(aO)%32))&bF<<(uint(bG)%32)+i(k[34]))), 0, 4)))
	fd = vq ^ ms
	vr = *I(p.Add(a, base.MemoryEA(m, v(u(aN+i(u(mk)>>(uint(aO)%32))&bF<<(uint(bG)%32)+i(k[34]))), 0, 4)))
	fe = vr ^ mr
	vs = *I(p.Add(a, base.MemoryEA(m, v(u(aN+i(u(ml)>>(uint(aO)%32))&bF<<(uint(bG)%32)+i(k[34]))), 0, 4)))
	ff = vs ^ mp
	vt = *I(p.Add(a, base.MemoryEA(m, v(u(aN+i(u(mm)>>(uint(aO)%32))&bF<<(uint(bG)%32)+i(k[34]))), 0, 4)))
	fg = vt ^ mq
	vu = *I(p.Add(a, base.MemoryEA(m, v(u(aN+i(u(mn)>>(uint(aO)%32))&bF<<(uint(bG)%32)+i(k[34]))), 0, 4)))
	fh = vu ^ mo
	mt = aN + 1024
	if mt != 3072 {
		aN = mt
		aO = aO + 8
		mo = fh
		mp = ff
		mq = fg
		mr = fe
		ms = fd
		goto dc
	}
	mu = mf + -1
	if mu != 0 {
		md = fh
		me = ff
		mf = mu
		mg = fg
		mh = fe
		mi = fd
		aM = aM + 20
		goto db
	}
	aP = bC + fc*20 + -20
	mv = fh
	mw = ff
	mx = fg
	my = fe
	mz = fd
	goto c0
aE:
	A = m6
	goto aF
aH:
	fw = wa ^ -1
	if u(cy) < 23 {
		fP = a5
		cD = cy
		fQ = fw
		goto dd
	}
	if a5&3 != 0 {
		goto de
	}
	bI = a5
	cz = fw
	cA = cy
S:
	fE = base.I32_div_u_s(cA, i(20))
	ng = fE + -1
	if ng != 0 {
		goto df
	}
	cB = 0
	aT = bI
	nz = cz
	nA = cB
	nB = cB
	nC = cB
	nD = cB
dg:
	wt = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	fK = wt ^ nz
	nE = 4
dh:
	wu = *I(p.Add(a, base.MemoryEA(m, v(u(fK&255<<2)), 14736624, 4)))
	nF = wu ^ i(u(fK)>>8)
	nG = nE + -1
	if nG != 0 {
		fK = nF
		nE = nG
		goto dh
	}
	wv = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	fL = nB ^ wv ^ nF
	nH = 4
di:
	ww = *I(p.Add(a, base.MemoryEA(m, v(u(fL&255<<2)), 14736624, 4)))
	nI = ww ^ i(u(fL)>>8)
	nJ = nH + -1
	if nJ != 0 {
		fL = nI
		nH = nJ
		goto di
	}
	wx = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	fM = nA ^ wx ^ nI
	nK = 4
dj:
	wy = *I(p.Add(a, base.MemoryEA(m, v(u(fM&255<<2)), 14736624, 4)))
	nL = wy ^ i(u(fM)>>8)
	nM = nK + -1
	if nM != 0 {
		fM = nL
		nK = nM
		goto dj
	}
	wz = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	fN = nC ^ wz ^ nL
	nN = 4
dk:
	wA = *I(p.Add(a, base.MemoryEA(m, v(u(fN&255<<2)), 14736624, 4)))
	nO = wA ^ i(u(fN)>>8)
	nP = nN + -1
	if nP != 0 {
		fN = nO
		nN = nP
		goto dk
	}
	wB = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4)))
	nQ = 4
	fO = nD ^ wB ^ nO
dl:
	wC = *I(p.Add(a, base.MemoryEA(m, v(u(fO&255<<2)), 14736624, 4)))
	nR = wC ^ i(u(fO)>>8)
	nS = nQ + -1
	if nS != 0 {
		nQ = nS
		fO = nR
		goto dl
	}
	fP = aT + 20
	cD = fE*-20 + cA
	fQ = nR
dd:
	if u(cD) < 8 {
		n4 = fP
		fT = cD
		fU = fQ
		goto dm
	}
	C = fP
	nT = cD
	fR = fQ
dn:
	wD = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ar = 255
	ae = 2
	wE = *I(p.Add(a, base.MemoryEA(m, v(u((wD^fR)&ar<<(uint(ae)%32))), 14736624, 4)))
	af = 8
	nU = wE ^ i(u(fR)>>(uint(af)%32))
	wF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+1)), 0, 1))))
	wG = *I(p.Add(a, base.MemoryEA(m, v(u((wF^nU)&ar<<(uint(ae)%32))), 14736624, 4)))
	nV = i(u(nU)>>(uint(af)%32)) ^ wG
	wH = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+ae)), 0, 1))))
	wI = *I(p.Add(a, base.MemoryEA(m, v(u((wH^nV)&ar<<(uint(ae)%32))), 14736624, 4)))
	nW = i(u(nV)>>(uint(af)%32)) ^ wI
	wJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+3)), 0, 1))))
	wK = *I(p.Add(a, base.MemoryEA(m, v(u((wJ^nW)&ar<<(uint(ae)%32))), 14736624, 4)))
	nX = i(u(nW)>>(uint(af)%32)) ^ wK
	wL = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 1))))
	wM = *I(p.Add(a, base.MemoryEA(m, v(u((wL^nX)&ar<<(uint(ae)%32))), 14736624, 4)))
	nY = i(u(nX)>>(uint(af)%32)) ^ wM
	wN = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+5)), 0, 1))))
	wO = *I(p.Add(a, base.MemoryEA(m, v(u((wN^nY)&ar<<(uint(ae)%32))), 14736624, 4)))
	nZ = i(u(nY)>>(uint(af)%32)) ^ wO
	wP = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+6)), 0, 1))))
	wQ = *I(p.Add(a, base.MemoryEA(m, v(u((wP^nZ)&ar<<(uint(ae)%32))), 14736624, 4)))
	n0 = i(u(nZ)>>(uint(af)%32)) ^ wQ
	n1 = 7
	wR = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+n1)), 0, 1))))
	wS = *I(p.Add(a, base.MemoryEA(m, v(u((wR^n0)&ar<<(uint(ae)%32))), 14736624, 4)))
	n2 = i(u(n0)>>(uint(af)%32)) ^ wS
	n3 = C + af
	fS = nT + -8
	if u(n1) < u(fS) {
		C = n3
		nT = fS
		fR = n2
		goto dn
	}
	n4 = n3
	fT = fS
	fU = n2
dm:
	if fT == 0 {
		n8 = fU
		goto do
	}
	fV = n4
	n5 = fT
	fW = fU
dp:
	wT = i(*B(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 1))))
	wU = *I(p.Add(a, base.MemoryEA(m, v(u((wT^fW)&255<<2)), 14736624, 4)))
	n6 = wU ^ i(u(fW)>>8)
	n7 = n5 + -1
	if n7 != 0 {
		fV = fV + 1
		n5 = n7
		fW = n6
		goto dp
	}
	n8 = n6
do:
	n9 = n8 ^ -1
	goto aI
de:
	fx = a5 + 1
	fy = a5
	fz = cy
	fA = fw
dq:
	wc = i(*B(p.Add(a, base.MemoryEA(m, v(u(fy)), 0, 1))))
	wd = *I(p.Add(a, base.MemoryEA(m, v(u((wc^fA)&255<<2)), 14736624, 4)))
	fB = wd ^ i(u(fA)>>8)
	nf = 1
	fC = fy + nf
	fD = fz + -1
	if fz == nf {
		bI = fC
		cz = fB
		cA = fD
		goto S
	}
	if fx&3 != 0 {
		fx = fx + 1
		fy = fC
		fz = fD
		fA = fB
		goto dq
	}
	bI = fC
	cz = fB
	cA = fD
	goto S
df:
	cC = 0
	nh = cz
	ni = cC
	nj = ng
	nk = cC
	nl = cC
	nm = cC
	aQ = bI
dr:
	we = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 16, 4)))
	nn = we ^ nm
	bJ = 255
	bK = 2
	wf = *I(p.Add(a, base.MemoryEA(m, v(u(nn&bJ<<(uint(bK)%32))), 14737648, 4)))
	wg = *I(p.Add(a, v(u(aQ))+12))
	no = wg ^ nl
	wh = *I(p.Add(a, base.MemoryEA(m, v(u(no&bJ<<(uint(bK)%32))), 14737648, 4)))
	wi = *I(p.Add(a, v(u(aQ))+8))
	np = wi ^ ni
	wj = *I(p.Add(a, base.MemoryEA(m, v(u(np&bJ<<(uint(bK)%32))), 14737648, 4)))
	wk = *I(p.Add(a, v(u(aQ))+4))
	nq = wk ^ nk
	wl = *I(p.Add(a, base.MemoryEA(m, v(u(nq&bJ<<(uint(bK)%32))), 14737648, 4)))
	wm = *I(p.Add(a, u(aQ)))
	nr = wm ^ nh
	wn = *I(p.Add(a, base.MemoryEA(m, v(u(nr&bJ<<(uint(bK)%32))), 14737648, 4)))
	aR = 0
	aS = 8
	ns = wn
	nt = wj
	nu = wl
	nv = wh
	nw = wf
ds:
	bL = 255
	bM = 2
	wo = *I(p.Add(a, base.MemoryEA(m, v(u(aR+i(u(nn)>>(uint(aS)%32))&bL<<(uint(bM)%32)+i(k[34]))), 0, 4)))
	fF = wo ^ nw
	wp = *I(p.Add(a, base.MemoryEA(m, v(u(aR+i(u(no)>>(uint(aS)%32))&bL<<(uint(bM)%32)+i(k[34]))), 0, 4)))
	fG = wp ^ nv
	wq = *I(p.Add(a, base.MemoryEA(m, v(u(aR+i(u(np)>>(uint(aS)%32))&bL<<(uint(bM)%32)+i(k[34]))), 0, 4)))
	fH = wq ^ nt
	wr = *I(p.Add(a, base.MemoryEA(m, v(u(aR+i(u(nq)>>(uint(aS)%32))&bL<<(uint(bM)%32)+i(k[34]))), 0, 4)))
	fI = wr ^ nu
	ws = *I(p.Add(a, base.MemoryEA(m, v(u(aR+i(u(nr)>>(uint(aS)%32))&bL<<(uint(bM)%32)+i(k[34]))), 0, 4)))
	fJ = ws ^ ns
	nx = aR + 1024
	if nx != 3072 {
		aR = nx
		aS = aS + 8
		ns = fJ
		nt = fH
		nu = fI
		nv = fG
		nw = fF
		goto ds
	}
	ny = nj + -1
	if ny != 0 {
		nh = fJ
		ni = fH
		nj = ny
		nk = fI
		nl = fG
		nm = fF
		aQ = aQ + 20
		goto dr
	}
	aT = bI + fE*20 + -20
	nz = fJ
	nA = fH
	nB = fI
	nC = fG
	nD = fF
	goto dg
au:
	D = ob
	goto av
ax:
	E = og
	goto ay
am:
	xn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
	switch xn + -2 {
	case 0:
		goto dt
	case 1:
		goto du
	default:
	}
	xq = *I(p.Add(a, base.MemoryEA(m, v(u(oj*12+i(k[35]))), 0, 4)))
	xr = m.T0[xq].(func(*base.Module, i, i) i)(m, d, F)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto dv
	}
	a6 = xr
	goto j
du:
	xp = Fn66522(m, d, F)
	a = m.M
	a6 = xp
	goto j
dt:
	xo = Fn66521(m, d, F)
	a = m.M
	a6 = xo
	goto j
dv:
	return 0
ao:
	if a6 != 1 {
		f = g
		f2 = F
		e = d
		goto h
	}
	switch F + -1 {
	case 0:
		goto dw
	default:
	case 4:
		goto f
	}
	cF = 0
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5820, 4)))
	if cG < 14 {
		goto dx
	}
	xD = i(*H(p.Add(a, v(u(d))+v(k[36]))))
	ou = i(j(xD) | j(cF<<(uint(cG)%32)))
	*H(p.Add(a, v(u(d))+v(k[36]))) = h(ou)
	ov = *I(p.Add(a, v(u(d))+20))
	ow = 1
	*I(p.Add(a, v(u(d))+20)) = ov + ow
	xE = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ov+xE)), 0, 1))) = b(ou)
	ox = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = ox + ow
	xF = *I(p.Add(a, v(u(d))+8))
	xG = i(*B(p.Add(a, v(u(d))+v(k[37]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ox+xF)), 0, 1))) = b(xG)
	oy = *I(p.Add(a, v(u(d))+v(k[38])))
	xH = i(base.Ui32(i(0)) >> (uint(16-oy) % 32))
	*H(p.Add(a, v(u(d))+v(k[36]))) = h(xH)
	oz = oy + -13
dy:
	*I(p.Add(a, v(u(d))+v(k[38]))) = oz
	Fn66538(m, d)
	a = m.M
	oA = *I(p.Add(a, v(u(d))+20))
	cH = 1
	*I(p.Add(a, v(u(d))+20)) = oA + cH
	xK = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(oA+xK)), 0, 1))) = b(cF)
	oB = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = oB + cH
	xL = *I(p.Add(a, v(u(d))+8))
	xM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(oB+xL)), 0, 1))) = b(xM)
	oC = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = oC + cH
	xN = *I(p.Add(a, v(u(d))+8))
	xO = 65535
	*B(p.Add(a, base.MemoryEA(m, v(u(oC+xN)), 0, 1))) = b(xO)
	oD = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = oD + cH
	xP = *I(p.Add(a, v(u(d))+8))
	xQ = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(oD+xP)), 0, 1))) = b(xQ)
	xR = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = xR + cF
	if F != 3 {
		goto f
	}
	xS = *I(p.Add(a, v(u(d))+76))
	f0 = xS<<1 + -2
	oE = *I(p.Add(a, v(u(d))+68))
	oF = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f0+oE)), 0, 2))) = h(oF)
	if f0 == oF {
		goto dz
	}
	base.MemoryFill(m, oE, i(0), f0)
dz:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 5832, 4))) = 0
	xT = *I(p.Add(a, v(u(d))+116))
	if xT != 0 {
		goto f
	}
	f1 = 0
	*I(p.Add(a, v(u(d))+v(k[39]))) = f1
	*I(p.Add(a, v(u(d))+92)) = f1
	*I(p.Add(a, v(u(d))+108)) = f1
f:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	Fn66539(m, ai)
	a = m.M
	oG = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	oH = *I(p.Add(a, v(u(g))+16))
	if u(oG) < u(oH) {
		goto dA
	}
	G = oH
dB:
	if G == 0 {
		goto T
	}
	if G == 0 {
		goto dC
	}
	xU = *I(p.Add(a, v(u(g))+12))
	xV = *I(p.Add(a, v(u(ai))+16))
	base.MemoryCopy(m, xU, xV, G)
dC:
	xW = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, v(u(g))+12)) = xW + G
	xX = *I(p.Add(a, v(u(ai))+16))
	*I(p.Add(a, v(u(ai))+16)) = xX + G
	xY = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = xY + G
	xZ = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, v(u(g))+16)) = xZ - G
	oI = *I(p.Add(a, v(u(ai))+20))
	*I(p.Add(a, v(u(ai))+20)) = oI - G
	if oI != G {
		goto T
	}
	x0 = *I(p.Add(a, v(u(ai))+8))
	*I(p.Add(a, v(u(ai))+16)) = x0
T:
	x1 = *I(p.Add(a, v(u(g))+16))
	if x1 != 0 {
		f = g
		f2 = F
		e = d
		goto h
	}
	*I(p.Add(a, v(u(d))+40)) = -1
	goto a
dw:
	xu = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5816, 2))))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5820, 4)))
	fZ = i(j(xu) | j(i(2)<<(uint(fY)%32)))
	*H(p.Add(a, v(u(d))+v(k[36]))) = h(fZ)
	if fY < 14 {
		goto dD
	}
	ok = *I(p.Add(a, v(u(d))+20))
	ol = 1
	*I(p.Add(a, v(u(d))+20)) = ok + ol
	xv = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ok+xv)), 0, 1))) = b(fZ)
	om = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = om + ol
	xw = *I(p.Add(a, v(u(d))+8))
	xx = i(*B(p.Add(a, v(u(d))+v(k[37]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(om+xw)), 0, 1))) = b(xx)
	on = *I(p.Add(a, v(u(d))+v(k[38])))
	oo = i(base.Ui32(i(2)) >> (uint(16-on) % 32))
	*H(p.Add(a, v(u(d))+v(k[36]))) = h(oo)
	cE = on + -13
	op = oo
dE:
	*I(p.Add(a, v(u(d))+v(k[38]))) = cE
	if cE < 10 {
		goto dF
	}
	oq = *I(p.Add(a, v(u(d))+20))
	or = 1
	*I(p.Add(a, v(u(d))+20)) = oq + or
	xy = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(oq+xy)), 0, 1))) = b(op)
	os = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = os + or
	xz = *I(p.Add(a, v(u(d))+8))
	xA = i(*B(p.Add(a, v(u(d))+v(k[37]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(os+xz)), 0, 1))) = b(xA)
	xB = 0
	*H(p.Add(a, v(u(d))+v(k[36]))) = h(xB)
	xC = *I(p.Add(a, v(u(d))+v(k[38])))
	ot = xC + -9
dG:
	*I(p.Add(a, v(u(d))+v(k[38]))) = ot
	Fn66539(m, d)
	a = m.M
	goto f
dD:
	cE = fY + 3
	op = fZ
	goto dE
dF:
	ot = cE + 7
	goto dG
dx:
	xI = i(*H(p.Add(a, v(u(d))+v(k[36]))))
	xJ = i(j(xI) | j(cF<<(uint(cG)%32)))
	*H(p.Add(a, v(u(d))+v(k[36]))) = h(xJ)
	oz = cG + 3
	goto dy
dA:
	G = oG
	goto dB
ad:
	J = oZ
	goto ae
}
