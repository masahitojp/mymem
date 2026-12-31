package p74

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p73"
	"sync/atomic"
	p "unsafe"
)

func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var H, br, x, bs, am, c, an, bt, bu, ao, j, bv, bw, ap, bx, aq i
	var ar, k, K, as, at, t, au, by, bz, bA, bB, bC, av, bD, L, bE i
	var bF, N, bG, O, bH, aw, bI, ax, bJ, ay, P, az, bK, aA, Q, bL i
	var l, bM, bN, bO, bP, aB, bQ, bR, bS, bT, bU, bV, bW, aC, bX, R i
	var d, S, w, aD, bY, bZ, aE, b0, b1, aF, b2, aG, y, T, b3, aH i
	var b4, b5, z, n, A, aI, aJ, C, U, b6, b7, V, b8, b9, ca, cb i
	var aK, cc, cd, ce, cf, cg, aL, ch, ci, cj, ck, cl, cm, W, f, X i
	var aM, aN, aO, h, cn, co, cp, cq, cr, cs, ct, aP, D, aQ, aR, aS i
	var aT, cu, aU, aV, cv, cw, aW, cx, cy, cz, cA, cB, cC, aX, cD, Y i
	var cE, cF, aY, cG, cH, cI, Z, o, g, aZ, cJ, cK, cL, a0, cM, a1 i
	var aa, ab, cN, ac, cO, a2, a3, cP, cQ, cR, a4, cS, cT, a5, cU, a6 i
	var a7, cV, cW, cX, a8, cY, cZ, c0, a9, c1, ba, c2, c3, bb, bc, c4 i
	var c5, c6, ad, c7, c8, q, c9, da, db, dc, dd, de, bd, be, df, ae i
	var bf, r, dg, dh, di, dj, dk, dl, af, dm, ag, bg, dn, do, bh, dp i
	var dq, dr, bi, ds, dt, du, ah, dv, ai, dw, dx, dy, dz, dA, dB, aj i
	var dC, dD, s, dE, dF, dG, dH, bj, dI, dJ, dK, bk, dL, E, dM, dN i
	var dO, ak, dP, F, bl, al, dQ, dR, dS, dT, G, bm, dU, dV, dW, dX i
	var dY, dZ, d0, bn, d1, d2, d3, bo, d4, bp, d5, d6, d7, d8, d9, ea i
	var eb, ec, ed, bq, ee, e i
	_, _ = bJ, ea
	H = 0
	br = m.G0
	x = br - 16
	m.G0 = x
	if l0 == H {
		c = H
		goto F
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if bs != 0 {
		goto G
	}
	am = l0
H:
	c = am
F:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 116, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 1))))
	if bu&8 != 0 {
		j = H
		goto I
	}
	ao = *I(p.Add(a, u(an)))
	j = base.B2i32(771 < ao) & base.B2i32(ao != 65536)
I:
	if 23 < u(l1) {
		goto l
	}
	if i(1)<<(uint(l1)%32)&12582913 == 0 {
		goto l
	}
	if l1 == 23 {
		goto m
	}
	if l5 == 0 {
		goto m
	}
l:
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 532120, 639, 142780)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ap = 0
	Fn863(m, c, 80, 786691, ap, ap)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	e = -1
c:
	m.G0 = x + 16
	return e
G:
	am = 0
	goto H
m:
	if l1 != 22 {
		goto n
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2360, 4)))
	if aq == 0 {
		goto n
	}
	ar = c + 2356
	k = 0
	K = aq
J:
	as = ar + k
	if l4 == k {
		at = l4
		goto K
	}
	if K != 0 {
		goto L
	}
	at = k
K:
	t = 0
	au = K
M:
	if u(au) <= u(t) {
		goto N
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+t)), 0, 1))) = b(by)
	bz = *I(p.Add(a, v(u(c))+2360))
	t = t + 1
	au = bz
	goto M
a:
	return 0
n:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if bD != 0 {
		goto o
	}
	L = 0
	if l0 == L {
		N = L
		goto p
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if bE != 0 {
		N = L
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	N = bF
p:
	if N == 0 {
		goto o
	}
	bG = *I(p.Add(a, v(u(c))+56))
	O = m.T0[bG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if O < 0 {
		e = O
		goto c
	}
	if O == 0 {
		goto b
	}
o:
	aw = 0
	bI = base.B2i32(l1 != 22)
	ax = c + 2408
	bJ = base.B2i32(l1 != 23)
	ay = l3
	P = aw
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = 1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2404, 4)))
	bK = *I(p.Add(a, v(u(c))+2400))
	if u(az) < u(bK) {
		R = az
		goto O
	}
	*J(p.Add(a, v(u(c))+2400)) = 0
	aA = 0
P:
	Q = 0
	bL = *I(p.Add(a, v(u(c))+2332))
	l = ax + aA*40
	bM = *I(p.Add(a, v(u(c))+2324))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 32, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, bL, l, l+4, l+8, l+12, l+20, Q, Q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aB = Fn614(m, c, Q, bO, 532120, 703)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aB < 1 {
		e = aB
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = 0
	bR = *I(p.Add(a, v(u(c))+2400))
	*I(p.Add(a, v(u(c))+2400)) = bR + 1
	bS = *I(p.Add(a, v(u(c))+2332))
	bT = *I(p.Add(a, v(u(c))+2324))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	bV = m.T0[bU].(func(*base.Module, i) i)(m, bS)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto Q
	}
	aC = *I(p.Add(a, v(u(c))+2400))
	if u(aC) < 32 {
		aA = aC
		goto P
	}
Q:
	bX = *I(p.Add(a, v(u(c))+2404))
	R = bX
O:
	d = ax + R*40
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	w = *I(p.Add(a, v(u(c))+2360))
	if w == 0 {
		goto f
	}
	if S&255 != 22 {
		goto R
	}
	y = 22
	T = d + 8
S:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if b3 == 0 {
		goto T
	}
	*I(p.Add(a, v(u(c))+2376)) = 0
T:
	aH = 0
	if y&255 == 22 {
		z = y
		n = T
		A = aH
		goto i
	}
	b4 = *I(p.Add(a, v(u(c))+296))
	if b4 == 0 {
		z = y
		n = T
		A = aH
		goto i
	}
U:
	Fn2571(m)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	Fn2573(m, 532120, 736, 142780)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bq = 0
	Fn863(m, c, 10, 145, bq, bq)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
L:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+k)), 0, 1))) = b(bB)
	bC = *I(p.Add(a, v(u(c))+2360))
	av = bC + -1
	*I(p.Add(a, v(u(c))+2360)) = av
	k = k + 1
	K = av
	goto J
N:
	if l2 == 0 {
		goto V
	}
	bA = 22
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(bA)
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = at
	e = 1
	goto c
e:
	e = 0
	goto c
q:
	*I(p.Add(a, v(u(c))+304)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = 1
	Fn2571(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn2573(m, 532120, 918, 142780)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	bo = -1
	Fn863(m, c, bo, g+1000, 494698, x)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bp = c + 72
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*I(p.Add(a, u(bp))) = d5 | 2
	d6 = Fn613(m, c, d, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		e = bo
		goto c
	}
	d8 = *I(p.Add(a, v(u(c))+2264))
	d9 = *I(p.Add(a, v(u(c))+1880))
	ea = Fn467(m, d8, d9)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto e
r:
	Fn2571(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn2573(m, 532120, 1119, 142780)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bn = 0
	Fn863(m, c, 10, 245, bn, bn)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto b
i:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	if aI&2 == 0 {
		goto W
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aJ
	*I(p.Add(a, v(u(c))+2404)) = R + aJ
	goto e
X:
	b5 = *I(p.Add(a, v(u(c))+296))
	if b5 != 0 {
		goto U
	}
	z = 21
	n = aG
	A = 1
	goto i
f:
	aG = d + 8
	if S&255 == 21 {
		goto X
	}
	y = S
	T = aG
	goto S
R:
	aD = *I(p.Add(a, v(u(c))+12))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 116, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 40, 1))))
	if bZ&8 != 0 {
		goto f
	}
	aE = *I(p.Add(a, u(aD)))
	if aE < 772 {
		goto f
	}
	if aE == 65536 {
		goto f
	}
	Fn2571(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn2573(m, 532120, 719, 142780)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aF = 0
	Fn863(m, c, 10, 293, aF, aF)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
W:
	C = z & 255
	if l1 == C {
		goto Y
	}
	if base.B2i32(C != 20)|(j|base.B2i32(l2 == aw)|bI) != 0 {
		goto Z
	}
Y:
	U = 0
	if l0 == U {
		V = U
		goto s
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b6 != 0 {
		V = U
		goto s
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	V = b7
s:
	if l1 != 23 {
		goto t
	}
	if V == 0 {
		goto t
	}
	b8 = *I(p.Add(a, v(u(c))+460))
	if b8 == 0 {
		goto aa
	}
	b9 = *I(p.Add(a, v(u(c))+592))
	if b9 != 0 {
		goto g
	}
aa:
	Fn2571(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn2573(m, 532120, 765, 142780)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aK = 0
	Fn863(m, c, 10, 100, aK, aK)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
Z:
	aV = *I(p.Add(a, v(u(d))+4))
	if aV != 2 {
		goto ab
	}
	Fn2571(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn2573(m, 532120, 842, 142780)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aW = 0
	Fn863(m, c, 80, 786691, aW, aW)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
g:
	if l2 == 0 {
		goto ac
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ci)
ac:
	if l4 != 0 {
		goto ad
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if cj != 0 {
		goto e
	}
	ck = Fn613(m, c, d, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto b
	}
	goto e
t:
	if l1 != 22 {
		goto g
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cd != 20 {
		goto g
	}
	ce = *I(p.Add(a, v(u(c))+2360))
	if ce == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn2573(m, 532120, 772, 142780)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aL = 0
	Fn863(m, c, 10, 133, aL, aL)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
ad:
	cm = *I(p.Add(a, v(u(c))+2404))
	W = ay
	f = d
	X = 0
	aM = cm
ae:
	aN = l4 - X
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(aN) < u(aO) {
		goto af
	}
	h = aO
ag:
	if h == 0 {
		goto ah
	}
	cn = *I(p.Add(a, v(u(f))+12))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	base.MemoryCopy(m, W, cn+co, h)
ah:
	if l5 == 0 {
		goto ai
	}
	cp = *I(p.Add(a, v(u(f))+20))
	if cp != 0 {
		goto j
	}
	cq = Fn613(m, c, f, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto j
	}
	goto b
aj:
	if D == 0 {
		ay = aP
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = D
	e = 1
	goto c
af:
	h = aN
	goto ag
j:
	aP = W + h
	D = h + X
	if l1 != 23 {
		goto u
	}
	aQ = *I(p.Add(a, v(u(f))+20))
	aR = 0
	aS = base.B2i32(aQ == aR) | base.B2i32(l5 != aR)&base.B2i32(h == aQ)
	aT = aM + aS
	cu = *I(p.Add(a, v(u(c))+2400))
	if u(cu) <= u(aT) {
		goto u
	}
	if aS != 0 {
		goto ak
	}
	aU = 0
al:
	if u(D) < u(l4) {
		W = aP
		f = f + aU
		X = D
		aM = aT
		goto ae
	}
u:
	goto aj
ai:
	cs = Fn613(m, c, f, h)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto b
	}
	goto j
ak:
	aU = 40
	goto al
ab:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	if cz != 65536 {
		goto am
	}
	cA = *I(p.Add(a, v(u(c))+60))
	if A&base.B2i32(cA == 0) != 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+36)) = aV
	Fn2571(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn2573(m, 532120, 855, 142780)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aX = 0
	Fn863(m, c, 10, 244, aX, aX)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
an:
	if aI&1 == 0 {
		goto ao
	}
	if C != 22 {
		goto ap
	}
	ba = *I(p.Add(a, v(u(c))+12))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 116, 4)))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 40, 1))))
	if c3&8 != 0 {
		goto w
	}
	bb = *I(p.Add(a, u(ba)))
	if bb < 772 {
		goto w
	}
	if bb != 65536 {
		goto x
	}
w:
	bc = -1
	c4 = Fn613(m, c, d, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		e = bc
		goto c
	}
	c6 = i(*B(p.Add(a, v(u(c))+1992)))
	if c6&4 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = 3
	ad = 0
	if l0 == ad {
		q = ad
		goto y
	}
	c7 = *I(p.Add(a, u(l0)))
	if c7 != 0 {
		q = ad
		goto y
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = c8
y:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	*I(p.Add(a, v(u(q))+28)) = c9 & -16
	da = *I(p.Add(a, v(u(q))+28))
	*I(p.Add(a, v(u(q))+28)) = da | 9
	e = bc
	goto c
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if Y < 1 {
		goto z
	}
	if Y == 1 {
		goto z
	}
	if Y == 2 {
		goto aq
	}
z:
	Fn2571(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn2573(m, 532120, 873, 142780)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aY = 0
	Fn863(m, c, 10, 205, aY, aY)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
am:
	if A == 0 {
		goto an
	}
	goto v
aq:
	cH = *I(p.Add(a, v(u(d))+12))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Z = cH + cI
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1, 1))))
	aZ = *I(p.Add(a, v(u(c))+928))
	if aZ == 0 {
		goto ar
	}
	cJ = *I(p.Add(a, v(u(c))+36))
	cK = *I(p.Add(a, v(u(c))+932))
	m.T0[aZ].(func(*base.Module, i, i, i, i, i, i, i))(m, 0, cJ, 21, Z, 2, l0, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
ar:
	a0 = *I(p.Add(a, v(u(c))+1944))
	if a0 != 0 {
		ab = a0
		goto A
	}
	cM = *I(p.Add(a, v(u(l0))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 176, 4)))
	if a1 != 0 {
		goto as
	}
	aa = P
at:
	if aa != 0 {
		ab = aa
		goto A
	}
	ac = 0
au:
	cO = base.B2i32(o == 1)
	if j != 0 {
		goto av
	}
	a2 = cO
aw:
	if a2 != 1 {
		goto B
	}
	*I(p.Add(a, v(u(c))+300)) = g
	a3 = -1
	cP = Fn613(m, c, d, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		e = a3
		goto c
	}
	cR = *I(p.Add(a, v(u(c))+2376))
	a4 = cR + 1
	*I(p.Add(a, v(u(c))+2376)) = a4
	if a4 != 5 {
		goto B
	}
	Fn2571(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn2573(m, 532120, 900, 142780)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a5 = 0
	Fn863(m, c, 10, 409, a5, a5)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = a3
	goto c
A:
	m.T0[ab].(func(*base.Module, i, i, i))(m, l0, 16388, o<<8|g)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ac = ab
	goto au
as:
	aa = a1
	goto at
B:
	if j&base.B2i32(g&255 == 90) != 0 {
		P = ac
		goto d
	}
	if g != 0 {
		goto ax
	}
	a6 = 1
	if j|base.B2i32(o&255 == a6) != a6 {
		goto ay
	}
	a7 = c + 72
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, u(a7))) = cV | 2
	goto e
av:
	a2 = base.B2i32(g == 90)
	goto aw
C:
	Fn2571(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn2573(m, 532120, 942, 142780)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = 0
	Fn863(m, c, 47, 246, a9, a9)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
ax:
	if j|base.B2i32(o == 2) != 0 {
		goto q
	}
	if g != 100 {
		goto az
	}
	Fn2571(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn2573(m, 532120, 935, 142780)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a8 = 0
	Fn863(m, c, 40, 339, a8, a8)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
ay:
	if o != 2 {
		goto C
	}
	goto q
az:
	if o == 1 {
		P = ac
		goto d
	}
	goto C
D:
	if ag&255 != 20 {
		goto aA
	}
	Fn2571(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn2573(m, 532120, 1018, 142780)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bh = 0
	Fn863(m, c, 10, 133, bh, bh)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
x:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	bf = 4 - w
	if u(ae) < u(bf) {
		goto aB
	}
	r = bf
aC:
	if r == 0 {
		goto aD
	}
	if r == 0 {
		goto aE
	}
	dg = *I(p.Add(a, v(u(d))+12))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	base.MemoryCopy(m, c+2356+w, dg+dh, r)
aE:
	di = *I(p.Add(a, v(u(c))+2360))
	*I(p.Add(a, v(u(c))+2360)) = di + r
aF:
	dj = Fn613(m, c, d, r)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto b
	}
	dl = *I(p.Add(a, v(u(c))+2360))
	af = dl
aG:
	if u(af) < 4 {
		goto d
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	ag = dm
	bg = af
	goto D
ao:
	if C != 22 {
		ag = z
		bg = w
		goto D
	}
	goto x
ap:
	db = Fn613(m, c, d, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn2573(m, 532120, 981, 142780)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bd = -1
	be = 0
	Fn863(m, c, bd, 291, be, be)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	e = bd
	goto c
aD:
	if ae != 0 {
		af = w
		goto aG
	}
	goto aF
aB:
	r = ae
	goto aC
aA:
	if u(bg) < 4 {
		bi = ag
		goto aH
	}
	dq = *I(p.Add(a, v(u(c))+132))
	if dq == 0 {
		goto aI
	}
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	bi = dr
aH:
	switch bi&255 + -20 {
	case 0, 1, 2:
		goto aJ
	case 3:
		goto aK
	default:
	}
	Fn2571(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn2573(m, 532120, 1077, 142780)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bj = 0
	Fn863(m, c, 10, 245, bj, bj)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
aK:
	E = 0
	dM = *I(p.Add(a, v(u(c))+96))
	if dM == E {
		F = E
		goto h
	}
	dN = *I(p.Add(a, v(u(c))+328))
	if dN == 0 {
		F = E
		goto h
	}
	dO = *I(p.Add(a, v(u(c))+320))
	if dO == 0 {
		F = E
		goto h
	}
	ak = *I(p.Add(a, v(u(c))+116))
	dP = *I(p.Add(a, v(u(c))+60))
	if dP == 0 {
		goto aL
	}
	bl = base.B2i32(ak == 0) | base.B2i32(ak == 22)
aM:
	if bl == 0 {
		goto aN
	}
	*I(p.Add(a, v(u(c))+328)) = 2
	goto b
aJ:
	Fn2571(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn2573(m, 532120, 1087, 142780)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bk = 0
	Fn863(m, c, 10, 786691, bk, bk)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
aI:
	ds = *I(p.Add(a, v(u(c))+164))
	Fn860(m, c, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *I(p.Add(a, v(u(c))+56))
	ah = m.T0[du].(func(*base.Module, i) i)(m, l0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if !(0 <= ah) {
		e = ah
		goto c
	}
	ai = -1
	if ah == 0 {
		e = ai
		goto c
	}
	if ds == 11 {
		e = ai
		goto c
	}
	dw = i(*B(p.Add(a, v(u(c))+1992)))
	if dw&4 != 0 {
		goto d
	}
	dx = *I(p.Add(a, v(u(c))+2332))
	dy = *I(p.Add(a, v(u(c))+2324))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 8, 4)))
	dA = m.T0[dz].(func(*base.Module, i) i)(m, dx)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = 3
	aj = 0
	if l0 == aj {
		s = aj
		goto E
	}
	dC = *I(p.Add(a, u(l0)))
	if dC != 0 {
		s = aj
		goto E
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = dD
E:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	*I(p.Add(a, v(u(s))+28)) = dE & -16
	dF = *I(p.Add(a, v(u(s))+28))
	*I(p.Add(a, v(u(s))+28)) = dF | 9
	e = ai
	goto c
aN:
	al = 0
	dQ = *I(p.Add(a, v(u(c))+2204))
	if dQ != 1 {
		G = al
		goto k
	}
	dR = *I(p.Add(a, v(u(c))+60))
	if dR == 0 {
		G = al
		goto k
	}
	dS = *I(p.Add(a, v(u(c))+116))
	if dS != 50 {
		G = al
		goto k
	}
	dT = *I(p.Add(a, v(u(c))+1840))
	G = base.B2i32(dT != 2)
k:
	if G == 0 {
		goto r
	}
	bm = -1
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	dV = Fn623(m, c, dU, 104, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		e = bm
		goto c
	}
	dX = Fn613(m, c, d, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		goto d
	}
	e = bm
	goto c
h:
	bl = F
	goto aM
aL:
	F = base.B2i32(ak == 13)
	goto h
	goto r
}
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, c, j, k, l, x, f, y, J, n, K, L, N, O, o, P i
	var Q, q, z, r, d, A, g, B, C, b, R, S, s, D, e, E i
	var t, w, h, F, T, G i
	_, _ = Q, R
	H = m.G0
	c = H - 496
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	if l3 <= 1 {
		goto a
	}
	j = l3
	k = c | 4
	l = 1
	x = l0
c:
	f = x + (0 - l1)
	y = j + -2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l4+y<<2)), 0, 4)))
	n = f - J
	K = m.T0[l2].(func(*base.Module, i, i) i)(m, l0, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K < 0 {
		goto d
	}
	N = m.T0[l2].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if -1 < N {
		d = l
		goto e
	}
d:
	o = m.T0[l2].(func(*base.Module, i, i) i)(m, n, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = base.B2i32(-1 < o)
	if -1 < o {
		goto f
	}
	q = f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = q
	z = l + 1
	if -1 < o {
		goto h
	}
	r = y
i:
	if 1 < r {
		j = r
		k = k + 4
		l = z
		x = q
		goto c
	}
	d = z
e:
	if u(d) < 2 {
		goto a
	}
	A = c + d<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = c + 240
	if l1 == 0 {
		goto a
	}
	g = l1
j:
	B = *I(p.Add(a, u(c)))
	C = 256
	if u(g) < u(C) {
		goto k
	}
	b = C
l:
	R = base.B2i32(b == 0)
	if b == 0 {
		goto m
	}
	S = *I(p.Add(a, u(A)))
	base.MemoryCopy(m, S, B, b)
m:
	s = B
	D = d & -2
	e = c
n:
	E = e + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if b == 0 {
		goto o
	}
	base.MemoryCopy(m, s, t, b)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = s + b
	w = e + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if b == 0 {
		goto p
	}
	base.MemoryCopy(m, t, h, b)
p:
	*I(p.Add(a, u(E))) = t + b
	F = D + -2
	if F != 0 {
		s = h
		D = F
		e = w
		goto n
	}
	if d&1 == 0 {
		goto q
	}
	if b == 0 {
		goto r
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	base.MemoryCopy(m, h, T, b)
r:
	*I(p.Add(a, u(w))) = h + b
q:
	G = g - b
	if G != 0 {
		g = G
		goto j
	}
a:
	m.G0 = c + 496
	return
b:
	return
f:
	q = n
	goto g
h:
	r = j + -1
	goto i
k:
	b = g
	goto l
}
func Fn18328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, c, g, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, s, aZ, R i
	var a0, a1, T, a2, U, a3, V, a4, a5, t, a6, a7, W, a8, a9, ba i
	var bb, bc, X, bd, be, bf, bg, bh, Y, bi, bj, bk, bl, bm, Z, bn i
	var bo, bp, bq, br, aa, bs, bt, bu, bv, bw, bx, ab, by, bz, bA, bB i
	var ac, bC, bD, bE, bF, ad, bG, bH, bI, bJ, ae, bK, bL, bM, bN, af i
	var bO, bP, bQ, bR, bS, bT, bU, w, ag, bV, bW, bX, bY, bZ, b0, ah i
	var b1, b2, b3, b4, b5, b6, x, ai, b7, b8, b9, ca, cb, cc, cd, aj i
	var ak, ce, cf, cg, ch, n, ci, f, cj, ck, cl, cm, cn, co, e, cp i
	var cq, y, al, cr, z, am, h, an, A, cs, ct, cu, ao, l, cv, C i
	var D, cw, cx, E, ap, r, aq, F, ar, as, at, G, cy, H, K, cz i
	var au, L, cA, N, cB, cC, cD, cE, cF, cG, cH, cI, o, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, O, av, cV, cW, cX, cY, cZ i
	var c0, c1, c2, c3, aw, c4, ax, c5, c6, ay, c7, c8, c9, da, db, dc i
	var P, az, dd, de, df, dg, dh, di, aA, dj, dk, dl, dm, aB, dn, aC i
	var aD, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aE, dB i
	var dC, dD, dE, dF, dG, dH, dI, aF, dJ, dK, dL, aG, dM, dN, dO, dP i
	var aH, dQ, aI, aJ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 i
	var d3, d4, d5, d6, d7, aK, d8, d9, ea, aL, eb, ec, ed, ee, ef, eg i
	var eh, ei, ej, q, ek, aM, el, em, aN, en, aO, eo, ep, eq, er, es i
	var et, eu, ev, ew i
	var ex, ey, Q, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL j
	var eM j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bX, b3, b9, cb, cd, ce, cE, cH, cX, cZ, df, dh, dp, dK, dS
	_, _, _ = ec, et, ev
	aP = m.G0
	c = aP - 240
	m.G0 = c
	g = Fn9646(m, c+76, 9359917)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	d = Fn12430(m, c+96, g, 16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto r
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aW {
		goto s
	}
	aX = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
s:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(s)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(s)
	*I(p.Add(a, v(u(c))+88)) = s
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 144, 4)))
	T = m.T0[a1].(func(*base.Module, i, i) i)(m, R, c+76)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto i
	}
	U = 0
	*B(p.Add(a, v(u(c))+72)) = b(U)
	*I(p.Add(a, v(u(c))+68)) = U
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*J(p.Add(a, v(u(c))+56)) = 0
	a3 = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 144, 4)))
	t = m.T0[a5].(func(*base.Module, i, i) i)(m, V, c+56)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 244, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, W)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto e
	}
	bc = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 244, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto e
	}
	bh = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 244, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto e
	}
	bm = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 16, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 244, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto e
	}
	br = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 24, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 244, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto t
	}
e:
	bw = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bw)
	q = 0
f:
	ek = i(*B(p.Add(a, v(u(c))+72)))
	if ek != 1 {
		goto u
	}
	aM = 0
	*I(p.Add(a, v(u(c))+68)) = aM
	*B(p.Add(a, v(u(c))+72)) = b(aM)
	el = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, el)
	a = m.M
u:
	em = i(*B(p.Add(a, v(u(c))+92)))
	if em != 1 {
		goto v
	}
	aN = 0
	*I(p.Add(a, v(u(c))+88)) = aN
	*B(p.Add(a, v(u(c))+92)) = b(aN)
	en = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, en)
	a = m.M
v:
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aO
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(aO+-12)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+eo)), 0, 4))) = ep
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	eq = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < eq {
		goto w
	}
	er = *I(p.Add(a, v(u(d))+36))
	es = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, er, es&2147483647)
	a = m.M
w:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	et = Fn8423(m, d+8)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto c
	}
	ev = Fn8075(m, d+56)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto c
	}
	m.G0 = c + 240
	return q
r:
	aS = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aT {
		goto x
	}
	aU = *I(p.Add(a, u(g)))
	aV = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
c:
	return 0
y:
	ee = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ee {
		goto z
	}
	ef = *I(p.Add(a, v(u(c))+44))
	eg = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ef, eg&2147483647)
	a = m.M
z:
	eh = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < eh {
		q = l1
		goto f
	}
	ei = *I(p.Add(a, v(u(c))+24))
	ej = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
	q = l1
	goto f
i:
	d9 = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if ea != 1 {
		goto A
	}
	aL = 0
	*I(p.Add(a, v(u(c))+88)) = aL
	*B(p.Add(a, v(u(c))+92)) = b(aL)
	eb = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, eb)
	a = m.M
A:
	ec = Fn15421(m, d)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto c
	}
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto c
a:
	d6 = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if d7 != 1 {
		goto B
	}
	aK = 0
	*I(p.Add(a, v(u(c))+68)) = aK
	*B(p.Add(a, v(u(c))+72)) = b(aK)
	d8 = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, d8)
	a = m.M
	*J(p.Add(a, v(u(c))+56)) = 0
B:
	{
		m.ExcTag = u(d6)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto i
t:
	bx = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 132, 4)))
	ey = m.T0[bz].(func(*base.Module, i) j)(m, ab)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, v(u(l0))+116))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 132, 4)))
	Q = m.T0[bD].(func(*base.Module, i) j)(m, ac)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 132, 4)))
	ez = m.T0[bH].(func(*base.Module, i) j)(m, ad)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 16, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 132, 4)))
	eA = m.T0[bL].(func(*base.Module, i) j)(m, ae)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(l0))+116))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 24, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 132, 4)))
	eB = m.T0[bP].(func(*base.Module, i) j)(m, af)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if ey == 0 {
		goto C
	}
	if eA == 0 {
		goto D
	}
	bR = Fn9639(m, d, 977645, 17)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
D:
	if T == 0 {
		goto E
	}
	Fn15195(m, c+24, d+4, c+44)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(c))+28))
	w = i(*S(p.Add(a, v(u(c))+35)))
	if w < 0 {
		goto F
	}
	ag = w
G:
	if -1 < w {
		goto H
	}
	bV = *I(p.Add(a, v(u(c))+24))
	bW = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
H:
	if ag == 0 {
		goto I
	}
	bX = Fn9639(m, d, 1555618, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
I:
	bZ = Fn9639(m, d, 1521601, 10)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ah = Fn11009(m, T)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9478(m, ah)
	a = m.M
	b3 = Fn9639(m, bZ, ah, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
E:
	if ez == 0 {
		goto j
	}
	Fn15195(m, c+24, d+4, c+44)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, v(u(c))+28))
	x = i(*S(p.Add(a, v(u(c))+35)))
	if x < 0 {
		goto J
	}
	ai = x
K:
	if -1 < x {
		goto L
	}
	b7 = *I(p.Add(a, v(u(c))+24))
	b8 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
L:
	if ai == 0 {
		goto M
	}
	b9 = Fn9639(m, d, 1555618, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
M:
	cb = Fn9639(m, d, 82221, 14)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
j:
	if t == 0 {
		goto k
	}
	cg = Fn11009(m, t)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	n = Fn11138(m, c+24, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	f = Fn46546(m, n)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto N
	}
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cn {
		goto O
	}
	co = *I(p.Add(a, u(n)))
	Fn9058(m, co)
	a = m.M
O:
	if f != 0 {
		goto P
	}
	e = Fn9626(m, c+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
	al = Fn64572(m, cq, 65536, y, y)
	a = m.M
	if al == y {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 2
Q:
	cr = *I(p.Add(a, u(e)))
	z = 0
	am = Fn64572(m, cr, 2, z, z)
	a = m.M
	if am == z {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 13320
R:
	h = 0
S:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[0]))), 0, 1))))
	if an == 47 {
		goto l
	}
	if an == 92 {
		goto l
	}
	h = h + -1
	goto S
C:
	cd = base.B2i32(Q == 0)
	if Q == 0 {
		goto T
	}
	aj = 977811
U:
	if Q == 0 {
		goto V
	}
	ak = 17
W:
	ce = Fn9639(m, d, aj, ak)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto j
F:
	ag = bU
	goto G
J:
	ai = b6
	goto K
T:
	aj = 977829
	goto U
V:
	ak = 16
	goto W
b:
	d2 = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto X
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 64, 4)))
	m.T0[d4].(func(*base.Module, i))(m, f)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto c
	}
X:
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	goto a
Y:
	dK = Fn9629(m, e)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	aG = d + 4
	Fn15195(m, c+24, aG, c+44)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	dN = i(*S(p.Add(a, v(u(c))+35)))
	dO = *I(p.Add(a, v(u(c))+24))
	Fn15195(m, c+44, aG, c+12)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto m
	}
	if dN < 0 {
		goto Z
	}
	aH = c + 24
aa:
	dQ = *I(p.Add(a, v(u(c))+48))
	aI = i(*S(p.Add(a, v(u(c))+55)))
	if aI < 0 {
		goto ab
	}
	aJ = aI
ac:
	dR = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dS = Fn28756(m, l1, aH, aJ, dR)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto ad
	}
	goto y
k:
	aw = 0
	*B(p.Add(a, v(u(c))+40)) = b(aw)
	*I(p.Add(a, v(u(c))+36)) = aw
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	c4 = *I(p.Add(a, v(u(l0))+116))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 28, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 144, 4)))
	ay = m.T0[c6].(func(*base.Module, i, i) i)(m, ax, c+24)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto d
	}
	if ay == 0 {
		goto g
	}
	c8 = Fn11009(m, ay)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto d
	}
	da = Fn9471(m, c8, 941413)
	a = m.M
	if base.I32_wrap_i64(eB) != 4 {
		goto g
	}
	if da != 0 {
		goto g
	}
	Fn15195(m, c+44, d+4, c+12)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	dc = *I(p.Add(a, v(u(c))+48))
	P = i(*S(p.Add(a, v(u(c))+55)))
	if P < 0 {
		goto ae
	}
	az = P
af:
	if -1 < P {
		goto ag
	}
	dd = *I(p.Add(a, v(u(c))+44))
	de = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, dd, de&2147483647)
	a = m.M
ag:
	if az == 0 {
		goto ah
	}
	df = Fn9639(m, d, 1555618, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto d
	}
ah:
	dh = Fn9639(m, d, 936338, 9)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto d
	}
g:
	aA = d + 4
	Fn15195(m, c+44, aA, c+12)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	dk = i(*S(p.Add(a, v(u(c))+55)))
	dl = *I(p.Add(a, v(u(c))+44))
	Fn15195(m, c+12, aA, c+239)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto n
	}
	if dk < 0 {
		goto ai
	}
	aB = c + 44
aj:
	dn = *I(p.Add(a, v(u(c))+16))
	aC = i(*S(p.Add(a, v(u(c))+23)))
	if aC < 0 {
		goto ak
	}
	aD = aC
al:
	do = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dp = Fn28756(m, l1, aB, aD, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto am
	}
	dC = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < dC {
		goto an
	}
	dD = *I(p.Add(a, v(u(c))+12))
	dE = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, dD, dE&2147483647)
	a = m.M
an:
	dF = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < dF {
		goto ao
	}
	dG = *I(p.Add(a, v(u(c))+44))
	dH = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, dG, dH&2147483647)
	a = m.M
ao:
	dI = i(*B(p.Add(a, v(u(c))+40)))
	if dI != 1 {
		q = l1
		goto f
	}
	aF = 0
	*I(p.Add(a, v(u(c))+36)) = aF
	*B(p.Add(a, v(u(c))+40)) = b(aF)
	dJ = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, dJ)
	a = m.M
	q = l1
	goto f
N:
	ck = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cl {
		goto ap
	}
	cm = *I(p.Add(a, u(n)))
	Fn9058(m, cm)
	a = m.M
ap:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto a
P:
	o = Fn11138(m, c+24, 23229)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 40, 4)))
	cM = m.T0[cL].(func(*base.Module, i, i) i)(m, f, o)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto aq
	}
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cR {
		goto ar
	}
	cS = *I(p.Add(a, u(o)))
	Fn9058(m, cS)
	a = m.M
ar:
	if cM == 0 {
		goto as
	}
	Fn15195(m, c+24, d+4, c+44)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	cU = *I(p.Add(a, v(u(c))+28))
	O = i(*S(p.Add(a, v(u(c))+35)))
	if O < 0 {
		goto at
	}
	av = O
au:
	if -1 < O {
		goto av
	}
	cV = *I(p.Add(a, v(u(c))+24))
	cW = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cV, cW&2147483647)
	a = m.M
av:
	if av == 0 {
		goto aw
	}
	cX = Fn9639(m, d, 1555618, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
aw:
	cZ = Fn9639(m, d, 752324, 13)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
as:
	c1 = *I(p.Add(a, u(f)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 64, 4)))
	m.T0[c2].(func(*base.Module, i))(m, f)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	goto k
l:
	A = 0
	if h != -9 {
		l = A
		goto h
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 1))))
	if cs != 112 {
		l = A
		goto h
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if ct != 108 {
		l = A
		goto h
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if cu == 95 {
		goto ax
	}
	ao = 0
ay:
	l = ao
h:
	if l == 0 {
		goto o
	}
	cv = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, cv, 512, C, C)
	a = m.M
	if D == C {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = l
	cw = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = cw
o:
	cx = *I(p.Add(a, u(e)))
	E = 0
	ap = Fn64572(m, cx, 128, E, E)
	a = m.M
	if ap == E {
		goto az
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 5506
az:
	r = 32
aA:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[4]))), 0, 1))))
	if aq == 47 {
		goto p
	}
	if aq == 92 {
		goto p
	}
	F = -1
	ar = r + F
	if ar != F {
		r = ar
		goto aA
	}
	as = F
aB:
	at = as + 517836
	G = 0
	cy = *I(p.Add(a, u(e)))
	H = Fn64572(m, cy, 64, G, G)
	a = m.M
	if H == G {
		goto aC
	}
	if at != 0 {
		goto aD
	}
	K = 9359917
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	cz = Fn9478(m, K)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = cz
aC:
	au = 203116
	L = 0
	cA = *I(p.Add(a, u(e)))
	N = Fn64572(m, cA, 256, L, L)
	a = m.M
	if N == L {
		goto aF
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = au
	cB = Fn9478(m, au)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = cB
aF:
	cC = Fn11009(m, t)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto q
	}
	*I(p.Add(a, u(c))) = cC
	cE = Fn9627(m, e, 13320, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto q
	}
	goto Y
ax:
	ao = 305676
	goto ay
q:
	cG = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = Fn9629(m, e)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto b
p:
	as = r
	goto aB
aD:
	K = at
	goto aE
aq:
	cO = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cP {
		goto aG
	}
	cQ = *I(p.Add(a, u(o)))
	Fn9058(m, cQ)
	a = m.M
aG:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto b
at:
	av = cU
	goto au
d:
	dz = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if dA != 1 {
		goto aH
	}
	aE = 0
	*I(p.Add(a, v(u(c))+36)) = aE
	*B(p.Add(a, v(u(c))+40)) = b(aE)
	dB = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, dB)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
aH:
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto a
ae:
	az = dc
	goto af
n:
	dv = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < dw {
		goto aI
	}
	dx = *I(p.Add(a, v(u(c))+44))
	dy = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, dx, dy&2147483647)
	a = m.M
aI:
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto d
am:
	dr = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ds = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < ds {
		goto aJ
	}
	dt = *I(p.Add(a, v(u(c))+12))
	du = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, dt, du&2147483647)
	a = m.M
aJ:
	{
		m.ExcTag = u(dr)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto n
ai:
	aB = dl
	goto aj
ak:
	aD = dn
	goto al
m:
	dY = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < dZ {
		goto aK
	}
	d0 = *I(p.Add(a, v(u(c))+24))
	d1 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, d0, d1&2147483647)
	a = m.M
aK:
	{
		m.ExcTag = u(dY)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	goto b
ad:
	dU = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < dV {
		goto aL
	}
	dW = *I(p.Add(a, v(u(c))+44))
	dX = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, dW, dX&2147483647)
	a = m.M
aL:
	{
		m.ExcTag = u(dU)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto m
Z:
	aH = dO
	goto aa
ab:
	aJ = dQ
	goto ac
	goto c
}
func Fn21468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, c, aZ, L, a0, a1, N, a2, O, a3, a4, a5, a6, a7, a8, a9 i
	var P, ba, bb, bc, bd, be, bf, bg, bh, Q, bi, R, bj, S, bk, bl i
	var T, bm, bn, r, bo, bp, s, bq, U, V, h, W, t, br, X, Y i
	var bs, bt, w, bu, bv, Z, bw, aa, bx, x, y, ab, k, ac, z, ad i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, ae, af, bJ, bK, bL i
	var bM, bN, bO, bP, ag, bQ, ah, bR, ai, bS, aj, bT, bU, bV, ak, bW i
	var bX, bY, bZ, al, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var am, cc, cd, an, ce, ao, A, ap, cf, cg, ch, aq, ci, cj, ck, cl i
	var cm, cn, co, cp, cq, cr, ar, cs, ct, as, cu, cv, C, cw, cx, cy i
	var at, au, E, cz, l, cA, av, cB, cC, cD, cE, cF, cG, cH, cI, cJ i
	var aw, cK, cL, cM, cN, cO, cP, n, cQ, F, cR, cS, cT, g, cU, cV i
	var cW, ax, cX, cY, ay, cZ, G, c0, az, c1, aA, c2, c3, c4, c5, H i
	var aB, c6, c7, c8, c9, da, db, dc, dd, de, df, aC, dg, aD, dh, aE i
	var di, aF, aG, dj, dk, aH, dl, dm, dn, do, aI, dp, dq, dr, ds, dt i
	var aJ, du, dv, dw, dx, dy, dz, aK, dA, dB, dC, dD, f, aL, dE, dF i
	var dG, dH, dI, dJ, dK, dL, aM, aN, aO, dM, dN, aP, dO, dP, dQ, aQ i
	var dR, dS, aR, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aS, d2, d3, aT i
	var d4, o, d5, d6, d7, aU, d8, d9, ea, eb, ec, ed, ee, K, ef, aV i
	var eg, e i
	var eh, ei, ej, ek, el, q, em, en, eo, ep, eq, aW, aX, er j
	var es d
	_, _, _, _, _, _, _, _, _, _, _ = bK, ck, cC, dE, dG, dJ, dP, dR, dW, dY, ed
	aY = m.G0
	c = aY - 416
	m.G0 = c
	if l2 == 64 {
		goto h
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 304, 4)))
	if l2 != a0 {
		goto h
	}
	a1 = *I(p.Add(a, v(u(L))+300))
	if a1 == 0 {
		goto h
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(N)
	*I(p.Add(a, v(u(c))+248)) = 160
	a2 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = a2
	*I(p.Add(a, v(u(c))+240)) = N
	*I(p.Add(a, v(u(c))+236)) = c + 253
	O = *I(p.Add(a, v(u(l0))+20))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, O)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto i
	}
	if a5 == 0 {
		goto p
	}
	a7 = i(*B(p.Add(a, v(u(l0))+29)))
	if a7&1 != 0 {
		goto p
	}
	a8 = *I(p.Add(a, v(u(l0))+36))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 300, 4)))
	ba = *I(p.Add(a, v(u(l0))+4))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 220, 4)))
	m.T0[bc].(func(*base.Module, i, i, i, i))(m, P, ba, c+236, 8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto i
	}
p:
	be = Fn21476(m, l0, 3, c+236)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto i
	}
	R = 1
	bj = i(*B(p.Add(a, v(u(c))+252)))
	if bj != R {
		goto A
	}
	S = 0
	*I(p.Add(a, v(u(c))+248)) = S
	*B(p.Add(a, v(u(c))+252)) = b(S)
	bk = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, bk)
	a = m.M
A:
	if be != 0 {
		e = R
		goto b
	}
h:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 404, 4)))
	r = m.T0[bn].(func(*base.Module, i) i)(m, T)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if r == 0 {
		goto j
	}
	bp = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 300, 4)))
	if s == 0 {
		goto j
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 608, 4)))
	if bq != 3 {
		goto j
	}
	U = *I(p.Add(a, v(u(s))+12))
	V = *I(p.Add(a, v(u(l0))+32))
	if u(V) < u(U) {
		k = 0
		goto q
	}
	h = U
	W = V
	t = 0
B:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	if X == 0 {
		x = W
		y = t
		goto C
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 404, 4)))
	w = m.T0[bt].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, u(h)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	bw = base.B2i32(w == Z)
	aa = t + bw
	if w != r {
		goto D
	}
	if w == Z {
		k = aa
		goto q
	}
D:
	bx = *I(p.Add(a, v(u(l0))+32))
	x = bx
	y = aa
C:
	ab = h + 88
	if u(ab) <= u(x) {
		h = ab
		W = x
		t = y
		goto B
	}
	k = y
q:
	ac = *I(p.Add(a, v(u(l0))+36))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if r != ac {
		goto E
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 400, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, z)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = k
	*I(p.Add(a, v(u(c))+32)) = bz
	bB = Fn9423(m, c+96, 127, 493414, c+32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = bB
F:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(af)
	*I(p.Add(a, v(u(c))+248)) = 128
	*I(p.Add(a, v(u(c))+240)) = af
	bJ = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = bJ
	*I(p.Add(a, v(u(c))+236)) = c + 253
	bK = Fn28764(m, c+236, c+96, ae)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto r
	}
	bM = Fn21476(m, l0, 27, c+236)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto r
	}
	ah = 1
	bR = i(*B(p.Add(a, v(u(c))+252)))
	if bR != ah {
		goto G
	}
	ai = 0
	*I(p.Add(a, v(u(c))+248)) = ai
	*B(p.Add(a, v(u(c))+252)) = b(ai)
	bS = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, bS)
	a = m.M
G:
	if bM != 0 {
		e = ah
		goto b
	}
j:
	if 2 < u(l1+-13) {
		goto k
	}
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(aj)
	*I(p.Add(a, v(u(c))+248)) = 32
	*I(p.Add(a, v(u(c))+240)) = aj
	bT = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = bT
	*I(p.Add(a, v(u(c))+236)) = c + 253
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn21477(m, bU, c+236)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	ak = *I(p.Add(a, v(u(l0))+20))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	if bY == 0 {
		goto H
	}
	al = *I(p.Add(a, v(u(l0))+20))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 32, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, al)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto d
	}
	b4 = *I(p.Add(a, v(u(c))+236))
	b5 = *I(p.Add(a, v(u(c))+240))
	b6 = Fn21516(m, b2+68, b4, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	if b6 == 0 {
		goto s
	}
I:
	K = 1
	ef = i(*B(p.Add(a, v(u(c))+252)))
	if ef != K {
		e = K
		goto b
	}
	aV = 0
	*I(p.Add(a, v(u(c))+248)) = aV
	*B(p.Add(a, v(u(c))+252)) = b(aV)
	eg = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, eg)
	a = m.M
	e = K
b:
	m.G0 = c + 416
	return e
i:
	bg = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if bh != 1 {
		goto J
	}
	Q = 0
	*I(p.Add(a, v(u(c))+248)) = Q
	*B(p.Add(a, v(u(c))+252)) = b(Q)
	bi = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, bi)
	a = m.M
J:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
a:
	return 0
E:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 408, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, z)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 232, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = k
	*I(p.Add(a, v(u(c))+48)) = bG
	bH = Fn9423(m, c+96, 127, 493382, c+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ae = bH
	goto F
r:
	bO = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if bP != 1 {
		goto K
	}
	ag = 0
	*I(p.Add(a, v(u(c))+248)) = ag
	*B(p.Add(a, v(u(c))+252)) = b(ag)
	bQ = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, bQ)
	a = m.M
K:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto a
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if ao == 0 {
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 120, 4)))
	if A == 0 {
		goto l
	}
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(ap)
	*I(p.Add(a, v(u(c))+248)) = 64
	*I(p.Add(a, v(u(c))+240)) = ap
	cf = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = cf
	*I(p.Add(a, v(u(c))+236)) = c + 253
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 20, 4)))
	aq = m.T0[ch].(func(*base.Module, i) i)(m, A)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto e
	}
	cj = Fn9478(m, aq)
	a = m.M
	ck = Fn28764(m, c+236, aq, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto e
	}
	cm = Fn21476(m, l0, 31, c+236)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto e
	}
	if cm != 0 {
		goto t
	}
	co = Fn21473(m, l0, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto e
	}
	if co != 0 {
		goto t
	}
	ct = i(*B(p.Add(a, v(u(c))+252)))
	if ct != 1 {
		goto l
	}
	as = 0
	*I(p.Add(a, v(u(c))+248)) = as
	*B(p.Add(a, v(u(c))+252)) = b(as)
	cu = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, cu)
	a = m.M
l:
	cv = i(*B(p.Add(a, v(u(l0))+52)))
	if cv != 1 {
		goto L
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(C)
	*I(p.Add(a, v(u(c))+248)) = C
	*I(p.Add(a, v(u(c))+240)) = 13
	*I(p.Add(a, v(u(c))+236)) = 40033
	cw = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = cw
	cx = *I(p.Add(a, v(u(l0))+32))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	el = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 128, 8)))
	at = C
	au = c + 161
	q = el
M:
	E = au + -1
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(q)&15)), 14720596, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(cz)
	l = at + 1
	if 15 < v(q) {
		at = l
		au = E
		q = j(v(q) >> 4)
		goto M
	}
	if l == 0 {
		goto N
	}
	base.MemoryCopy(m, c+64, E, l)
N:
	cA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64+l)), 0, 1))) = b(cA)
	av = c + 64
	cB = Fn9478(m, av)
	a = m.M
	cC = Fn28764(m, c+236, av, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto u
	}
	cE = Fn21476(m, l0, 5, c+236)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto u
	}
	aA = 1
	c2 = i(*B(p.Add(a, v(u(c))+252)))
	if c2 != aA {
		goto O
	}
	c3 = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, c3)
	a = m.M
O:
	if cE != 0 {
		e = aA
		goto b
	}
m:
	c4 = *I(p.Add(a, v(u(l0))+36))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 296, 4)))
	if H == 0 {
		goto P
	}
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(aB)
	*I(p.Add(a, v(u(c))+248)) = 64
	*I(p.Add(a, v(u(c))+240)) = aB
	c6 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = c6
	*I(p.Add(a, v(u(c))+236)) = c + 253
	c7 = i(*B(p.Add(a, v(u(l0))+29)))
	if c7 != 0 {
		goto Q
	}
	c8 = *I(p.Add(a, v(u(l0))+4))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 220, 4)))
	m.T0[da].(func(*base.Module, i, i, i, i))(m, H, c8, c+236, 8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto v
	}
Q:
	dc = Fn21476(m, l0, 6, c+236)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto v
	}
	aD = 1
	dh = i(*B(p.Add(a, v(u(c))+252)))
	if dh != aD {
		goto R
	}
	aE = 0
	*I(p.Add(a, v(u(c))+248)) = aE
	*B(p.Add(a, v(u(c))+252)) = b(aE)
	di = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, di)
	a = m.M
R:
	if dc != 0 {
		e = aD
		goto b
	}
P:
	aF = 0
	if l1 < aF {
		goto S
	}
	aG = *I(p.Add(a, v(u(l0))+44))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if dj != 12 {
		aH = aF
		goto T
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 124, 1))))
	aH = i(u(dk&32) >> 5)
T:
	if aH != 0 {
		goto n
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 61, 1))))
	if dl&1 != 0 {
		goto n
	}
w:
	aI = 1
	dp = *I(p.Add(a, v(u(l0))+36))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 1720, 1))))
	if dq != aI {
		goto U
	}
	dr = Fn21473(m, l0, 8)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 0 {
		e = aI
		goto b
	}
U:
	if l1 != 12 {
		goto o
	}
	dt = *I(p.Add(a, v(u(l0))+44))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 108, 4)))
	if aJ&264 == 8 {
		goto o
	}
	if aJ&64 != 0 {
		goto o
	}
	du = Fn21473(m, l0, 9)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto f
	}
o:
	dw = *I(p.Add(a, v(u(l0))+40))
	if dw != 8 {
		goto g
	}
	dx = *I(p.Add(a, v(u(l0))+36))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(dy)), 21, 1))))
	if dz&8 == 0 {
		goto g
	}
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))) = b(aK)
	*I(p.Add(a, v(u(c))+248)) = 64
	*I(p.Add(a, v(u(c))+240)) = aK
	dA = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+244)) = dA
	*I(p.Add(a, v(u(c))+236)) = c + 253
	dB = *I(p.Add(a, v(u(l0))+32))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 168, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 244, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aL&2 == 0 {
		goto V
	}
	dE = Fn28764(m, c+236, 463218, 6)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto c
	}
W:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(dI) < 2 {
		goto X
	}
	dJ = Fn28764(m, c+236, 1553880, 2)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto c
	}
	dL = *I(p.Add(a, v(u(f))+4))
	aN = dL
Y:
	switch aN + -2 {
	case 0:
		aO = 356758
		goto x
	case 1:
		goto Z
	default:
		aP = 0
	}
aa:
	dO = *I(p.Add(a, v(u(l0))+12))
	dP = Fn28767(m, c+236, c+96, aP, dO)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto c
	}
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if eo == -1 {
		goto y
	}
	aQ = f + 16
ab:
	dR = Fn28764(m, c+236, 1553880, 2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto c
	}
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	aX = eq
ac:
	*J(p.Add(a, u(c))) = aX
	aR = c + 96
	dT = Fn9423(m, aR, 63, 46781, c)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto c
	}
	dV = *I(p.Add(a, v(u(l0))+12))
	dW = Fn28767(m, c+236, aR, dT, dV)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto c
	}
y:
	dY = Fn21476(m, l0, 28, c+236)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto c
	}
	d3 = i(*B(p.Add(a, v(u(c))+252)))
	if d3 != 1 {
		goto g
	}
	aT = 0
	*I(p.Add(a, v(u(c))+248)) = aT
	*B(p.Add(a, v(u(c))+252)) = b(aT)
	d4 = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, d4)
	a = m.M
g:
	o = 0
	d5 = *I(p.Add(a, v(u(l0))+4))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 1024, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 4, 4)))
	if d7 != 135 {
		e = o
		goto b
	}
	aU = *I(p.Add(a, v(u(l0))+20))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 8, 4)))
	ea = m.T0[d9].(func(*base.Module, i) i)(m, aU)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		e = o
		goto b
	}
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))))
	if ec&1 == 0 {
		e = o
		goto b
	}
	ed = Fn21473(m, l0, 32)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	e = o
	goto b
s:
	cd = i(*B(p.Add(a, v(u(c))+252)))
	if cd != 1 {
		goto k
	}
	an = 0
	*I(p.Add(a, v(u(c))+248)) = an
	*B(p.Add(a, v(u(c))+252)) = b(an)
	ce = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, ce)
	a = m.M
	goto k
ad:
	if b8 != 0 {
		goto I
	}
	goto s
d:
	ca = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if cb != 1 {
		goto ae
	}
	am = 0
	*I(p.Add(a, v(u(c))+248)) = am
	*B(p.Add(a, v(u(c))+252)) = b(am)
	cc = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, cc)
	a = m.M
ae:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto a
H:
	b8 = Fn21476(m, l0, 4, c+236)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	goto ad
f:
	e = 1
	goto b
t:
	G = 1
	c0 = i(*B(p.Add(a, v(u(c))+252)))
	if c0 != G {
		e = G
		goto b
	}
	az = 0
	*I(p.Add(a, v(u(c))+248)) = az
	*B(p.Add(a, v(u(c))+252)) = b(az)
	c1 = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, c1)
	a = m.M
	e = G
	goto b
e:
	cq = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if cr != 1 {
		goto af
	}
	ar = 0
	*I(p.Add(a, v(u(c))+248)) = ar
	*B(p.Add(a, v(u(c))+252)) = b(ar)
	cs = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, cs)
	a = m.M
af:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	goto a
L:
	cJ = *I(p.Add(a, v(u(l0))+48))
	if cJ == 0 {
		goto m
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, aw)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto z
	}
	cO = i(*B(p.Add(a, v(u(l0))+29)))
	if cO&1 != 0 {
		goto z
	}
	cP = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 12, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	F = *I(p.Add(a, v(u(n))+4))
	if u(cQ-F) < 8 {
		goto ag
	}
	*I(p.Add(a, v(u(n))+4)) = F + 8
	g = F
ah:
	if g != 0 {
		goto ai
	}
	goto f
u:
	cG = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if cH != 1 {
		goto aj
	}
	cI = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, cI)
	a = m.M
aj:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
	goto a
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10230068
	cW = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = cW
	ax = *I(p.Add(a, v(u(l0))+20))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 32, 4)))
	ay = m.T0[cY].(func(*base.Module, i) i)(m, ax)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 136, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 144, 4))) = g
	goto m
z:
	cU = Fn21473(m, l0, 7)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		goto f
	}
	goto m
ag:
	cR = Fn52150(m, n, 8)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		g = cR
		goto ah
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	de = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if df != 1 {
		goto ak
	}
	aC = 0
	*I(p.Add(a, v(u(c))+248)) = aC
	*B(p.Add(a, v(u(c))+252)) = b(aC)
	dg = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, dg)
	a = m.M
ak:
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(en)
		m.ExcPending = 1
	}
	goto a
n:
	dn = Fn21473(m, l0, 29)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		goto f
	}
	goto w
S:
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 61, 1))))
	if dm != 1 {
		goto w
	}
	goto n
c:
	d0 = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 1))))
	if d1 != 1 {
		goto al
	}
	aS = 0
	*I(p.Add(a, v(u(c))+248)) = aS
	*B(p.Add(a, v(u(c))+252)) = b(aS)
	d2 = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, d2)
	a = m.M
al:
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto a
am:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if aW == -1 {
		goto g
	}
	aX = aW
	goto ac
X:
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if ep == -1 {
		goto y
	}
	aQ = f + 16
	goto ab
an:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(aM) < 2 {
		goto am
	}
	aN = aM
	goto Y
V:
	if aL&8 == 0 {
		goto an
	}
	dG = Fn28764(m, c+236, 352362, 10)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
	goto W
x:
	es = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = es
	dM = Fn9423(m, c+96, 63, aO, c+16)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto c
	}
	aP = dM
	goto aa
Z:
	aO = 356770
	goto x
}
func Fn21493(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, bf, c, Y, f, Z, bg, bh, bi, bj, bk, bl, aa, bm, bn, bo i
	var bp, bq, br, ab, ac, bs, ad, bt, q, x, bu, bv, bw, ae, af, ag i
	var bx, by, y, bz, bA, bB, bC, bD, z, ah, bE, bF, bG, bH, bI, bJ i
	var bK, bL, bM, bN, ai, bO, bP, bQ, bR, bS, aj, bT, ak, bU, bV, bW i
	var al, bX, bY, bZ, b0, am, b1, b2, b3, b4, b5, A, b6, b7, b8, b9 i
	var ca, r, cb, cc, cd, ce, an, cf, ao, cg, ch, ci, cj, ck, cl, ap i
	var cm, aq, cn, co, cp, cq, cr, cs, ar, ct, cu, as, cv, cw, cx, cy i
	var cz, cA, cB, cC, cD, cE, cF, at, cG, cH, cI, cJ, au, cK, cL, av i
	var cM, cN, cO, cP, aw, cQ, cR, cS, cT, ax, cU, C, cV, ay, cW, az i
	var aA, cX, aB, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aC, c8, c9 i
	var da, db, dc, dd, de, aD, df, aE, dg, aF, dh, di, dj, aG, dk, dl i
	var dm, E, dn, aH, do, s, aI, aJ, dp, F, aK, dq, aL, dr, ds, dt i
	var G, aM, aN, du, dv, dw, dx, dy, dz, dA, dB, dC, aO, dD, aP, dE i
	var aQ, dF, aR, dG, dH, dI, dJ, K, L, aS, N, O, dK, aT, dL, dM i
	var P, aU, Q, R, dN, aV, dO, dP, aW, aX, dQ, aY, S, T, aZ, a0 i
	var a1, dR, dS, a2, dT, dU, dV, dW, dX, a3, dY, a4, dZ, d0, l, d1 i
	var d2, t, d3, V, d4, d5, d6, g, d7, d8, d9, ea, a5, eb, ec, a6 i
	var ed, a7, ee, ef, n, eg, eh, w, ei, W, ej, ek, el, k, em, en i
	var eo, a8, a9, ba, bb, ep, eq, bc, er, es, et, eu, ev, ew, e i
	var ex, bd d
	var ey, ez, eA, eB, be, o, eC, eD, eE j
	_, _, _, _ = bI, c0, dv, dx
	X = 0
	bf = m.G0
	c = bf - 128
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if Y == X {
		e = X
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	switch Z + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
h:
	bq = *I(p.Add(a, v(u(f))+44))
	if bq == 0 {
		goto y
	}
	br = *I(p.Add(a, v(u(f))+52))
	q = br
i:
	x = 1
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	bv = Fn21468(m, l0, bu, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		e = x
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+32))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	if ag == 7 {
		goto z
	}
	if ag != 2 {
		goto p
	}
z:
	bx = *I(p.Add(a, v(u(l0))+36))
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 104, 8)))
	ez = j(*U(p.Add(a, v(u(af))+112)))
	if j(v(ey)>>(uint(ez)%64))&1 == 0 {
		goto p
	}
	by = *I(p.Add(a, v(u(l0))+80))
	z = by
q:
	switch z + -16 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
C:
	bR = Fn21473(m, l0, 10)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		e = x
		goto b
	}
j:
	bV = i(*B(p.Add(a, v(u(l0))+73)))
	bW = i(*B(p.Add(a, v(u(l0))+72)))
	al = *I(p.Add(a, v(u(l0))+20))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 8, 4)))
	bZ = m.T0[bY].(func(*base.Module, i) i)(m, al)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto r
	}
	am = 1
	if bW&am == 0 {
		goto D
	}
	b1 = Fn21473(m, l0, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		e = am
		goto b
	}
D:
	if bV&1 == 0 {
		goto r
	}
	b3 = Fn21473(m, l0, 2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto c
	}
r:
	b5 = 0
	*H(p.Add(a, v(u(l0))+72)) = h(b5)
	A = *I(p.Add(a, v(u(l0))+32))
	b6 = i(*B(p.Add(a, v(u(l0))+74)))
	if b6 != 1 {
		r = A
		goto s
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 38, 1))))
	if b7 != 1 {
		r = A
		goto s
	}
	b8 = Fn21473(m, l0, 14)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto c
	}
	ca = *I(p.Add(a, v(u(l0))+32))
	r = ca
s:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if cb == 0 {
		an = r
		goto E
	}
	cc = Fn21473(m, l0, 15)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto c
	}
	ce = *I(p.Add(a, v(u(l0))+32))
	an = ce
E:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	if cf == 0 {
		goto t
	}
	ao = *I(p.Add(a, v(u(l0))+20))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 8, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, ao)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto t
	}
	ck = Fn21473(m, l0, 16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto c
	}
t:
	ap = *I(p.Add(a, v(u(l0))+32))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	if cm == 0 {
		goto F
	}
	aq = *I(p.Add(a, v(u(l0))+20))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 8, 4)))
	cp = m.T0[co].(func(*base.Module, i) i)(m, aq)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto d
	}
	cr = Fn21473(m, l0, 17)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto c
	}
d:
	az = *I(p.Add(a, v(u(l0))+32))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 72, 8)))
	if be == 0 {
		s = az
		goto u
	}
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(aA)
	*I(p.Add(a, v(u(c))+56)) = 64
	*I(p.Add(a, v(u(c))+48)) = aA
	cX = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+52)) = cX
	*I(p.Add(a, v(u(c))+44)) = c + 61
	aB = 1
	o = be
G:
	if o == 0 {
		goto H
	}
	cY = *I(p.Add(a, v(u(l0))+76))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 12, 4)))
	if aB&1 != 0 {
		goto I
	}
	c0 = Fn28764(m, c+44, 1409934, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto f
	}
I:
	*I(p.Add(a, v(u(c))+24)) = 10230444
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+base.I32_wrap_i64(base.I64_ctz(o))*88)), 4, 4)))
	*I(p.Add(a, v(u(c))+20)) = 12617
	*I(p.Add(a, v(u(c))+12)) = c + 44
	c3 = *I(p.Add(a, v(u(l0))+20))
	c4 = Fn21488(m, c2, c3, c+12)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto J
	}
	dj = *I(p.Add(a, v(u(c))+24))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 4, 4)))
	if aG == 0 {
		goto K
	}
	dk = *I(p.Add(a, v(u(c))+12))
	m.T0[aG].(func(*base.Module, i))(m, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto L
	}
K:
	if c4 != 0 {
		goto M
	}
	aB = 0
	o = (o + -1) & o
	goto G
b:
	m.G0 = c + 128
	return e
c:
	e = 1
	goto b
e:
	aR = *I(p.Add(a, v(u(l0))+20))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 8, 4)))
	dI = m.T0[dH].(func(*base.Module, i) i)(m, aR)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 340, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	if u(N) <= u(aS) {
		goto N
	}
	O = aS
O:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if dK != 0 {
		goto l
	}
	aT = O + 4
	if u(aT) < u(N) {
		O = aT
		goto O
	}
N:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	dM = *I(p.Add(a, v(u(L))+8))
	if dL&(dM^-1) != 0 {
		goto l
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 344, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if u(Q) <= u(aU) {
		goto P
	}
	R = aU
Q:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if dN != 0 {
		goto l
	}
	aV = R + 4
	if u(aV) < u(Q) {
		R = aV
		goto Q
	}
P:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	dP = *I(p.Add(a, v(u(P))+8))
	if dO&(dP^-1) == 0 {
		goto k
	}
l:
	aW = *I(p.Add(a, v(u(K))+48))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if aX == 0 {
		goto k
	}
	dQ = m.G1
	aY = dQ + 380
	S = aX
	T = aW
R:
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 104, 2))))
	a0 = i(1) << (uint(aZ&7) % 32)
	a1 = *I(p.Add(a, v(u(l0))+36))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 340, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4)))
	a2 = i(u(aZ) >> 3)
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(dS+a2)), 0, 1))))
	if a0&dT != 0 {
		goto S
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 344, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4)))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(dV+a2)), 0, 1))))
	if a0&dW == 0 {
		goto g
	}
S:
	dX = *I(p.Add(a, v(u(l0))+4))
	a3 = Fn11142(m, dX, S)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(l0))+20))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 32, 4)))
	l = m.T0[d0].(func(*base.Module, i) i)(m, a4)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, v(u(t))+4))
	if u(d3-V) < 8 {
		goto T
	}
	*I(p.Add(a, v(u(t))+4)) = V + 8
	g = V
U:
	if g != 0 {
		goto V
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 248, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d7)), 0, 4))) = 0
W:
	ea = *I(p.Add(a, v(u(l0))+36))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 1828, 4)))
	if a5 == 0 {
		goto g
	}
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ec)), 104, 2))))
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(eb+i(u(a6)>>3))), 0, 1))))
	if i(u(ed)>>(uint(a6&7)%32))&1 == 0 {
		goto g
	}
	a7 = *I(p.Add(a, v(u(l0))+20))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 32, 4)))
	n = m.T0[ef].(func(*base.Module, i) i)(m, a7)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *I(p.Add(a, u(aY)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	W = *I(p.Add(a, v(u(w))+4))
	if u(ei-W) < 8 {
		goto X
	}
	*I(p.Add(a, v(u(w))+4)) = W + 8
	k = W
Y:
	if k != 0 {
		goto Z
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 4))) = 0
g:
	a8 = T + 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if a9 != 0 {
		S = a9
		T = a8
		goto R
	}
k:
	ba = 1
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ep)), 584, 1))))
	if eq != ba {
		goto aa
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 324, 4)))
	et = m.T0[es].(func(*base.Module, i) i)(m, bc)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn21472(m, l0, 33, et)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev != 0 {
		e = ba
		goto b
	}
aa:
	e = 0
	goto b
x:
	bj = *I(p.Add(a, v(u(f))+12))
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	if base.F64_ne(bd, d(0)) != 0 {
		goto ab
	}
	bk = Fn21473(m, l0, 25)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto c
	}
	goto e
w:
	bg = *I(p.Add(a, v(u(f))+12))
	ex = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if base.F64_ne(ex, d(0)) != 0 {
		goto h
	}
	bh = Fn21473(m, l0, 24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto e
	}
	goto c
a:
	return 0
ab:
	if base.F64_ne(bd, d(1)) != 0 {
		goto h
	}
	aa = 1
	bm = *I(p.Add(a, v(u(f))+8))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 1690, 1))))
	if bn != aa {
		goto h
	}
	bo = Fn21473(m, l0, 26)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		e = aa
		goto b
	}
	goto e
y:
	ab = 64
	switch Z + -6 {
	case 0, 4:
	default:
		q = ab
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	switch bs + -12 {
	case 0:
		ad = 116
	default:
		q = ab
		goto i
	case 4, 5:
		goto ac
	}
ad:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad)), 0, 4)))
	q = bt
	goto i
ac:
	ad = 100
	goto ad
ae:
	aj = 1
	bT = i(*B(p.Add(a, v(u(c))+60)))
	if bT != aj {
		goto af
	}
	ak = 0
	*I(p.Add(a, v(u(c))+56)) = ak
	*B(p.Add(a, v(u(c))+60)) = b(ak)
	bU = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bU)
	a = m.M
af:
	if bK != 0 {
		e = aj
		goto b
	}
	goto j
p:
	y = *I(p.Add(a, v(u(l0))+80))
	if y != 14 {
		goto ag
	}
	bz = *I(p.Add(a, v(u(l0))+44))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 112, 1))))
	if bA != 0 {
		goto C
	}
ag:
	bB = *I(p.Add(a, v(u(l0))+36))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 1697, 1))))
	if bC != 0 {
		z = y
		goto q
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 68, 1))))
	if bD != 1 {
		goto j
	}
	z = y
	goto q
A:
	bP = Fn21473(m, l0, 13)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto j
	}
	e = x
	goto b
B:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(ah)
	*I(p.Add(a, v(u(c))+56)) = 64
	*I(p.Add(a, v(u(c))+48)) = ah
	bE = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+52)) = bE
	*I(p.Add(a, v(u(c))+44)) = c + 61
	bF = *I(p.Add(a, v(u(l0))+44))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 112, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 60, 1))))
	if bH != 1 {
		goto ah
	}
	bI = Fn28764(m, c+44, 351350, 8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto ai
	}
ah:
	bK = Fn21476(m, l0, 12, c+44)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		goto ae
	}
ai:
	bM = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if bN != 1 {
		goto aj
	}
	ai = 0
	*I(p.Add(a, v(u(c))+56)) = ai
	*B(p.Add(a, v(u(c))+60)) = b(ai)
	bO = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bO)
	a = m.M
aj:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto a
F:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	switch ar + 2 {
	case 0:
		goto d
	case 1:
		goto ak
	default:
	}
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(as)
	*I(p.Add(a, v(u(c))+56)) = 64
	*I(p.Add(a, v(u(c))+48)) = as
	*I(p.Add(a, v(u(c))+40)) = 10230364
	cv = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+52)) = cv
	*I(p.Add(a, v(u(c))+44)) = c + 61
	cw = *I(p.Add(a, v(u(l0))+76))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 12, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+ar*88)), 4, 4)))
	*I(p.Add(a, v(u(c))+36)) = 12616
	*I(p.Add(a, v(u(c))+28)) = c + 44
	cz = *I(p.Add(a, v(u(l0))+20))
	cA = Fn21488(m, cy, cz, c+28)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto v
	}
	if cA != 0 {
		goto al
	}
	cC = Fn21476(m, l0, 18, c+44)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto v
	}
	cP = *I(p.Add(a, v(u(c))+40))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 4, 4)))
	if aw == 0 {
		goto am
	}
	cQ = *I(p.Add(a, v(u(c))+28))
	m.T0[aw].(func(*base.Module, i))(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto an
	}
am:
	if cC != 0 {
		goto m
	}
	cT = i(*B(p.Add(a, v(u(c))+60)))
	if cT != 1 {
		goto d
	}
	ax = 0
	*I(p.Add(a, v(u(c))+56)) = ax
	*B(p.Add(a, v(u(c))+60)) = b(ax)
	cU = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, cU)
	a = m.M
	goto d
ak:
	ct = Fn21473(m, l0, 18)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto c
	}
	goto d
m:
	C = 1
	cV = i(*B(p.Add(a, v(u(c))+60)))
	if cV != C {
		e = C
		goto b
	}
	ay = 0
	*I(p.Add(a, v(u(c))+56)) = ay
	*B(p.Add(a, v(u(c))+60)) = b(ay)
	cW = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, cW)
	a = m.M
	e = C
	goto b
al:
	cL = *I(p.Add(a, v(u(c))+40))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 4, 4)))
	if av == 0 {
		goto m
	}
	cM = *I(p.Add(a, v(u(c))+28))
	m.T0[av].(func(*base.Module, i))(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto ao
	}
	goto m
v:
	cE = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 4, 4)))
	if at == 0 {
		goto ap
	}
	cG = *I(p.Add(a, v(u(c))+28))
	m.T0[at].(func(*base.Module, i))(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto aq
	}
ap:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if cJ == 0 {
		goto ar
	}
	au = 0
	*I(p.Add(a, v(u(c))+56)) = au
	*B(p.Add(a, v(u(c))+60)) = b(au)
	cK = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, cK)
	a = m.M
ar:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto a
aq:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 44, 4)))
	if aJ == 0 {
		G = s
		goto n
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 72, 4)))
	F = dp
	aK = aJ
as:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if dq != 0 {
		goto at
	}
	aL = aK + -1
	if aL == 0 {
		G = s
		goto n
	}
	F = F + 4
	aK = aL
	goto as
au:
	E = 1
	dn = i(*B(p.Add(a, v(u(c))+60)))
	if dn != E {
		e = E
		goto b
	}
	aH = 0
	*I(p.Add(a, v(u(c))+56)) = aH
	*B(p.Add(a, v(u(c))+60)) = b(aH)
	do = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, do)
	a = m.M
	e = E
	goto b
av:
	aE = 1
	dg = i(*B(p.Add(a, v(u(c))+60)))
	if dg != aE {
		goto aw
	}
	aF = 0
	*I(p.Add(a, v(u(c))+56)) = aF
	*B(p.Add(a, v(u(c))+60)) = b(aF)
	dh = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, dh)
	a = m.M
aw:
	if db != 0 {
		e = aE
		goto b
	}
	di = *I(p.Add(a, v(u(l0))+32))
	s = di
	goto u
f:
	dd = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if de != 1 {
		goto ax
	}
	aD = 0
	*I(p.Add(a, v(u(c))+56)) = aD
	*B(p.Add(a, v(u(c))+60)) = b(aD)
	df = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, df)
	a = m.M
ax:
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto a
H:
	db = Fn21476(m, l0, 34, c+44)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto f
	}
	goto av
J:
	c6 = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 4, 4)))
	if aC == 0 {
		goto ay
	}
	c8 = *I(p.Add(a, v(u(c))+12))
	m.T0[aC].(func(*base.Module, i))(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto az
	}
ay:
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto f
az:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto au
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	if aM&-2 != 6 {
		goto e
	}
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(aN)
	*I(p.Add(a, v(u(c))+56)) = 64
	*I(p.Add(a, v(u(c))+48)) = aN
	du = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+52)) = du
	*I(p.Add(a, v(u(c))+44)) = c + 61
	if aM != 6 {
		goto aA
	}
	dv = Fn28764(m, c+44, 287687, 9)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto o
	}
aB:
	dz = Fn21476(m, l0, 23, c+44)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto o
	}
	aP = 1
	dE = i(*B(p.Add(a, v(u(c))+60)))
	if dE != aP {
		goto aC
	}
	aQ = 0
	*I(p.Add(a, v(u(c))+56)) = aQ
	*B(p.Add(a, v(u(c))+60)) = b(aQ)
	dF = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, dF)
	a = m.M
aC:
	if dz != 0 {
		e = aP
		goto b
	}
	goto e
at:
	dr = Fn21473(m, l0, 11)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 0 {
		goto c
	}
	dt = *I(p.Add(a, v(u(l0))+32))
	G = dt
	goto n
o:
	dB = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if dC != 1 {
		goto aD
	}
	aO = 0
	*I(p.Add(a, v(u(c))+56)) = aO
	*B(p.Add(a, v(u(c))+60)) = b(aO)
	dD = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, dD)
	a = m.M
aD:
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
aA:
	dx = Fn28764(m, c+44, 116215, 18)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto o
	}
	goto aB
T:
	d4 = Fn52150(m, t, 8)
	a = m.M
	d5 = m.ExcPending
	if d5 == 0 {
		g = d4
		goto U
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = a3
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 248, 4)))
	*I(p.Add(a, v(u(l))+248)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4))) = g
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 252, 4)))
	*I(p.Add(a, v(u(l))+252)) = d9 + 1
	goto W
X:
	ej = Fn52150(m, w, 8)
	a = m.M
	ek = m.ExcPending
	if ek == 0 {
		k = ej
		goto Y
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = a3
	en = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 260, 4)))
	*I(p.Add(a, v(u(n))+260)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 4))) = k
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 264, 4)))
	*I(p.Add(a, v(u(n))+264)) = eo + 1
	goto g
}
func Fn22497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b5, c, E, b6, b7, b8, b9, ca, aL, aM, aN, Y, aO, y, cb, aP i
	var Z, cc, cd, ce, aQ, aa, ab, cf, cg, aR, ch, ci, ac, cj, aS, ad i
	var ae, aT, aU, aV, aW, aX, aY, ck, af, g, R, F, r, k, cl, cm i
	var aZ, cn, e, co, cp, cq, cr, cs, x, ct, cu, cv, ag, cw, cx, cy i
	var cz, cA, cB, cC, cD, S, cE, cF, a0, cG, cH, cI, cJ, cK, cL, cM i
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, T i
	var ah, a1, a2, c2, c3, c4, a3, c5, c6, c7, a4, c8, c9, ai, a5, da i
	var db, aj, dc, dd, de, a6, df, dg, dh, z, di, dj, dk, dl, dm, a7 i
	var dn, ak, d, do, G, dp, A, dq, a8, a9, ba, K, dr, ds, dt, bb i
	var bc, bd, al, am, an, U, be, du, dv, dw, dx, C, dy, dz, bf, dA i
	var ao, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bg i
	var dP, dQ, bh, bi, dR, dS, dT, dU, bj, dV, bk, dW, dX, dY, dZ, D i
	var V, d0, d1, bl, d2, ap, bm, d3, d4, d5, bn, d6, d7, aq, d8, bo i
	var d9, ea, eb, ec, ar, bp, bq, br, bs, as, at, ed, bt, bu, au, ee i
	var bv, av, ef, eg, bw, bx, eh, ei, by, ej, ek, el, bz, bA, em, bB i
	var en, aw, eo, ep, eq, er, es, L, bC, et, bD, eu, ev, ew, ex, bE i
	var ey, ez, bF, eA, eB, eC, eD, eE, eF, eG, eH, eI, bG, eJ, eK, eL i
	var eM, eN, eO, eP, eQ, eR, eS, bH, eT, eU, eV, eW, eX, eY, eZ, e0 i
	var e1, e2, e3, e4, e5, e6, e7, bI, e8, e9, fa, fb, fc, fd, bJ, fe i
	var ff, fg, fh, bK, bL, fi, fj, fk, fl, fm, fn, bM, fo, fp, fq, ax i
	var ay, s, n, o, t, bN, bO, bP, bQ, fr, fs, az, aA, bR, bS, N i
	var ft, fu, fv, aB, O, P i
	var bT, bU, bV, bW, aC, aD, aE, bX, fw, aF, aG, bY, fx, aH, bZ, b0 j
	var W, f, l, fy, b1, fz, Q, b2, fA, X, fB, b3, fC, fD, fE, fF j
	var b4, fG, aI, aJ, q, w, aK j
	_, _, _, _, _, _, _, _, _, _, _ = cY, dY, eb, eC, eF, eL, eO, eV, eY, e6, fg
	b5 = m.G0
	c = b5 - 3168
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	if l3 != 0 {
		goto v
	}
	bU = 0
w:
	b9 = *I(p.Add(a, v(u(l1))+104))
	ca = *I(p.Add(a, v(u(l1))+100))
	if b9 != ca {
		N = c
		goto d
	}
	if E != 0 {
		goto x
	}
	aL = 1
	bV = 0
	bZ = 1
	aU = aL
	aV = 0
	b0 = bV
	W = bV
	aW = aL
y:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if aX == aY {
		aK = 0
		bP = 0
		bQ = 0
		goto z
	}
	ck = m.G1
	af = 0
	f = 0
	l = bZ
	g = aW
	R = aX
	F = af
	r = af
	k = af
A:
	cl = *I(p.Add(a, u(l2)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aZ = 2
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cl+cm<<(uint(aZ)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(cn+R&255<<(uint(aZ)%32))), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 116, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, e)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 3 {
		goto o
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 1))))
	if cs != 0 {
		goto o
	}
	x = 1
	ct = *I(p.Add(a, u(e)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 188, 4)))
	fy = m.T0[cu].(func(*base.Module, i) j)(m, e)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if fy&4611686018427387904 != 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	ag = 0
	if l3 == ag {
		S = ag
		goto p
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 116, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 2 {
		S = ag
		goto p
	}
	cA = *I(p.Add(a, u(l3)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 672, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	S = cC
p:
	cE = *I(p.Add(a, u(e)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 732, 4)))
	a0 = m.T0[cF].(func(*base.Module, i) i)(m, e)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if u(a0+-6) < 2 {
		goto B
	}
	if a0 != 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	if l3 != 0 {
		goto q
	}
	cH = *I(p.Add(a, u(e)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 676, 4)))
	cJ = m.T0[cI].(func(*base.Module, i, i) i)(m, e, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 105, 1))))
	if (cL^-1)&base.B2i32(W == 0)&aU != 1 {
		goto q
	}
	if aV&1 == 0 {
		goto C
	}
	q = f
	w = l
	s = g
	n = F
	o = 1
	t = k
b:
	bN = R + 1
	if bN != aY {
		f = q
		l = w
		g = s
		R = bN
		F = n
		r = o
		k = t
		goto A
	}
	if o&1 != 0 {
		goto D
	}
	bO = 0
E:
	aK = q
	bP = bO
	bQ = n
z:
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 72, 4)))
	if fs == 3 {
		aB = c
		goto f
	}
	az = 1
	if bQ&az != 0 {
		goto F
	}
	aA = bP
G:
	if b0 != aK {
		goto H
	}
	bR = aA
I:
	if aK != 0 {
		goto J
	}
	bS = aA
K:
	*I(p.Add(a, u(l4))) = bS
	N = c
d:
	O = 0
	P = N
e:
	m.G0 = P + 3168
	return O
f:
	O = 1
	P = aB
	goto e
L:
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 48, 4)))
	m.T0[fu].(func(*base.Module, i, i, i))(m, ac, aR, 1024)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aB = c
	goto f
v:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 188, 4)))
	bT = m.T0[b7].(func(*base.Module, i) j)(m, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 4611686018427387903 < v(bT) {
		N = c
		goto d
	}
	bU = bT
	goto w
a:
	return 0
x:
	bW = 0
	aM = 1
	aC = 1
	aN = aM
	Y = 0
	aD = bW
	aE = bW
	aO = aM
	y = E
M:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 472, 1))))
	if cb != 0 {
		goto N
	}
	aP = y
O:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 524, 4)))
	if Z == 0 {
		goto P
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 472, 1))))
	if cc != 1 {
		aP = Z
		goto O
	}
N:
	bX = *J(p.Add(a, v(u(y))+48))
	if base.B2i32(bX&bU == 0) == 0 {
		N = c
		goto d
	}
	aF = aD
	aG = bX | aE
Q:
	cd = *I(p.Add(a, v(u(y))+156))
	if cd != 0 {
		aQ = 0
		goto R
	}
	ce = *I(p.Add(a, v(u(y))+432))
	aQ = base.B2i32(ce != 1)
R:
	aa = aN & aQ
	ab = *I(p.Add(a, v(u(y))+100))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 8)))
	if bY&8192 == 0 {
		goto g
	}
	if aa == 0 {
		goto g
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1692, 1))))
	if cg != 0 {
		goto g
	}
	aR = Fn28175(m, y, 2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, v(u(y))+100))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	if aR != 0 {
		goto L
	}
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 96, 8)))
	aH = fx * aC
	ad = Y
	ae = aO
S:
	aT = *I(p.Add(a, v(u(y))+212))
	if aT != 0 {
		aC = aH
		aN = aa
		Y = ad
		aD = aF
		aE = aG
		aO = ae
		y = aT
		goto M
	}
	bZ = aH
	aU = aa
	aV = ad
	b0 = aF
	W = aG
	aW = ae
	goto y
P:
	fw = *J(p.Add(a, v(u(y))+48))
	aF = fw | aD
	aG = aE
	goto Q
g:
	if bY&4294967296 == 0 {
		aS = 1
		goto T
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1692, 1))))
	aS = cj
T:
	aH = aC
	ad = aS | Y&1
	ae = 0
	goto S
h:
	q = aI
	w = aJ
	s = ax
	n = F
	o = r
	t = ay
	goto b
U:
	bM = *I(p.Add(a, v(u(d))+4))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(fo)), 48, 4)))
	m.T0[fp].(func(*base.Module, i, i, i))(m, bM, L, 0)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aB = c
	goto f
o:
	bL = 1
	if F&bL != 0 {
		q = f
		w = l
		s = g
		n = bL
		o = r
		t = k
		goto b
	}
	if k&1 == 0 {
		goto V
	}
	fi = *I(p.Add(a, u(e)))
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(fi)), 224, 4)))
	m.T0[fj].(func(*base.Module, i))(m, e)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
V:
	fl = *I(p.Add(a, u(e)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 188, 4)))
	fG = m.T0[fm].(func(*base.Module, i) j)(m, e)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	q = f
	w = l
	s = g
	n = base.B2i32(fG&-2305843009213693953 != 0)
	o = r
	t = k
	goto b
B:
	da = *I(p.Add(a, u(e)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 732, 4)))
	aj = m.T0[db].(func(*base.Module, i) i)(m, e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *I(p.Add(a, u(e)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 676, 4)))
	a6 = m.T0[de].(func(*base.Module, i, i) i)(m, e, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 280, 4)))
	z = m.T0[dh].(func(*base.Module, i) i)(m, a6)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 116, 4)))
	dl = m.T0[dk].(func(*base.Module, i) i)(m, z)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 1 {
		goto W
	}
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = a7
	*B(p.Add(a, v(u(c))+72)) = b(a7)
	b2 = 0
	*J(p.Add(a, v(u(c))+64)) = b2
	*I(p.Add(a, v(u(c))+20)) = -1
	*J(p.Add(a, v(u(c))+12)) = b2
	dn = 1
	*B(p.Add(a, v(u(c))+8)) = b(dn)
	base.MemoryFill(m, c+24, i(0), i(36))
	*I(p.Add(a, v(u(c))+24)) = c + 80
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 152, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 100, 4)))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1695, 1))))
	if do != 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	fA = *J(p.Add(a, v(u(ak))+48))
	if fA&W != 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 156, 4)))
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 101, 1))))
	if dp&64 == 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	A = *I(p.Add(a, v(u(G))+24))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 372, 4)))
	if a8 == 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	ba = base.B2i32(aj == 7)
	X = 0
	K = a9
X:
	fB = *J(p.Add(a, v(u(A))+136))
	b3 = j(1) << (uint(X) % 64)
	if fB&b3 == 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 0
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ck+384)), 0, 4)))
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ds)), 1394, 1))))
	if dt&1 != 0 {
		goto Y
	}
	bb = 12
Z:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(K+bb)), 0, 4)))
	if bc == 0 {
		goto c
	}
	bd = base.I32_wrap_i64(X)
	al = 0
	am = al
	an = al
	U = al
aa:
	be = *I(p.Add(a, v(u(A))+4))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 328, 4)))
	dw = m.T0[dv].(func(*base.Module, i, i, i, i) i)(m, be, bd, am, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw&4 == 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	C = dr + an
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+18)), 0, 1))))
	if dy&128 != 0 {
		goto c
	}
	dz = *I(p.Add(a, v(u(A))+48))
	bf = 16
	dA = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+bf)), 0, 2))))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(dz+dA<<2+-4)), 0, 4)))
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 100, 1))))
	if dB&bf != 0 {
		goto c
	}
	dC = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 2))))
	dD = *I(p.Add(a, u(ao)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 164, 4)))
	dF = m.T0[dE].(func(*base.Module, i) i)(m, ao)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if u(dC) < u(dF) {
		goto c
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dI = *I(p.Add(a, u(G)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 100, 4)))
	dK = m.T0[dJ].(func(*base.Module, i, i) i)(m, G, dH)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+20)) = bd
	*J(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+4)) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3164, 4))) = 0
	dM = *I(p.Add(a, v(u(z))+152))
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 48, 8)))
	dN = Fn22499(m, ba, c+8, K, C, l3, fC, c+3164, c+4, c)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		goto i
	}
	bg = *I(p.Add(a, v(u(c))+3164))
	if U&(bg^-1) != 0 {
		goto i
	}
	if aj == 7 {
		goto j
	}
	if bg != U {
		goto j
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+21)), 0, 1))))
	if dP == 0 {
		goto j
	}
	dQ = *I(p.Add(a, v(u(c))+24))
	bh = *I(p.Add(a, v(u(c))+16))
	bi = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dQ+bh)), 0, 1))) = b(bi)
	dR = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = dR + bi
	dS = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = dS&-6 | 4
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+14)), 0, 2))))
	*I(p.Add(a, v(u(c))+16)) = bh + dT
j:
	fD = *J(p.Add(a, v(u(G))+64))
	if fD&b3 == 0 {
		goto k
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1697, 1))))
	if dU != 0 {
		goto k
	}
	bj = 1
	*B(p.Add(a, v(u(A))+1697)) = b(bj)
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1706, 1))))
	if dV != bj {
		goto k
	}
	bk = *I(p.Add(a, v(u(A))+4))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 260, 4)))
	dY = m.T0[dX].(func(*base.Module, i, i) i)(m, bk, 7)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
k:
	D = *I(p.Add(a, v(u(d))+4))
	V = *I(p.Add(a, v(u(c))+20))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 468, 4)))
	bl = m.T0[d1].(func(*base.Module, i, i, i) i)(m, D, V, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if bl == 0 {
		goto ab
	}
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 260, 4))) = ap
	*B(p.Add(a, v(u(D))+177)) = b(ap)
	bm = *I(p.Add(a, v(u(d))+4))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 48, 4)))
	m.T0[d4].(func(*base.Module, i, i, i))(m, bm, bl, ap)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bn = 1
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if d6 != bn {
		O = bn
		P = c
		goto e
	}
	d7 = 0
	*B(p.Add(a, v(u(d))+1697)) = b(d7)
	aq = 1
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if d8 != aq {
		O = aq
		P = c
		goto e
	}
	bo = *I(p.Add(a, v(u(d))+4))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 260, 4)))
	eb = m.T0[ea].(func(*base.Module, i, i) i)(m, bo, 8)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	O = aq
	P = c
	goto e
l:
	a4 = 1
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 1168, 4)))
	if (base.B2i32(c9 != 0)|F|r)&a4 != 0 {
		aI = f
		aJ = Q
		ax = a4
		ay = k
		goto h
	}
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))) = b(ai)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 216, 8))) = Q
	a5 = 0
	q = f
	w = Q
	s = ai
	n = a5
	o = a5
	t = ai
	goto b
q:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 212, 4)))
	if cN != 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	if S&-2 != 8 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	cO = *I(p.Add(a, v(u(E))+100))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 4, 4)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 20, 1))))
	if cQ&128 == 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	cR = *I(p.Add(a, u(e)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 676, 4)))
	cT = m.T0[cS].(func(*base.Module, i, i) i)(m, e, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 105, 1))))
	if cV != 0 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	if S == 8 {
		T = l3
		goto ac
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 668, 4)))
	cY = m.T0[cX].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	T = c1
ac:
	ah = T
ad:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 196, 4)))
	if a1 != 0 {
		ah = a1
		goto ad
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 244, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	*I(p.Add(a, u(a2))) = c2 | 8
	c3 = Fn12333(m, T, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		aI = f
		aJ = l
		ax = g
		ay = k
		goto h
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 188, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 12, 4)))
	fz = m.T0[c6].(func(*base.Module, i) j)(m, a3)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Q = fz
	goto l
C:
	if g&1 != 0 {
		Q = l
		goto l
	}
	b1 = Fn22498(m, E)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if b1 != -1 {
		Q = b1
		goto l
	}
	q = f
	w = -1
	s = 0
	n = 1
	o = r
	t = k
	goto b
r:
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 170, 1))))
	e4 = *I(p.Add(a, u(e)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e4)), 772, 4)))
	e6 = m.T0[e5].(func(*base.Module, i, i) i)(m, e, e3)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bI = *I(p.Add(a, v(u(e))+160))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 16, 4)))
	m.T0[e9].(func(*base.Module, i))(m, bI)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if g&1 == 0 {
		goto m
	}
	if l != 0 {
		goto m
	}
	if W != 0 {
		goto m
	}
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 268, 4)))
	m.T0[fc].(func(*base.Module, i))(m, e)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
ae:
	bK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))) = b(bK)
	aI = b4
	aJ = l
	ax = g
	ay = bK
	goto h
W:
	e0 = *I(p.Add(a, u(z)))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 188, 4)))
	fF = m.T0[e1].(func(*base.Module, i) j)(m, z)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if base.B2i32(l3 == 0)&base.B2i32(fF&-2305843009213693953 == 0)&g != 1 {
		q = f
		w = l
		s = g
		n = 1
		o = r
		t = k
		goto b
	}
	b4 = f
	goto r
ab:
	br = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 260, 4))) = br
	*B(p.Add(a, v(u(D))+177)) = b(br)
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 288, 4))) = 1
	bs = d + 276
	*I(p.Add(a, v(u(d))+340)) = bs
	as = *I(p.Add(a, v(u(c))+12))
	at = *I(p.Add(a, v(u(d))+160))
	if as != 0 {
		goto af
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(at+V*112)), 12, 4)))
	au = ed
ag:
	if au == 0 {
		goto ah
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(at+V*112)), 52, 4)))
	bv = au * 24
	av = ee + 16
ai:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	eg = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	bw = eg + -1
	bx = ef + i(u(bw)>>3)
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	ei = i(j(eh) | j(i(1)<<(uint(bw&7)%32)))
	*B(p.Add(a, u(bx))) = b(ei)
	by = bv + -24
	if by != 0 {
		bv = by
		av = av + 24
		goto ai
	}
ah:
	ej = *I(p.Add(a, v(u(d))+340))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	el = *I(p.Add(a, v(u(z))+156))
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(el)), 104, 2))))
	bA = ek + i(u(bz)>>3)
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	bB = 7
	en = i(j(em) | j(i(1)<<(uint(bz&bB)%32)))
	*B(p.Add(a, u(bA))) = b(en)
	aw = *I(p.Add(a, v(u(c))+4))
	if aj != bB {
		goto aj
	}
	eo = Fn22500(m, d, c+8, aw)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	L = eo
ak:
	bC = 3
	*H(p.Add(a, v(u(d))+1689)) = h(bC)
	*I(p.Add(a, v(u(d))+340)) = d + 244
	et = *I(p.Add(a, v(u(d))+280))
	bD = i(u(et+31)>>(uint(bC)%32)) & 536870908
	if bD == 0 {
		goto al
	}
	eu = *I(p.Add(a, v(u(d))+276))
	base.MemoryFill(m, eu, i(0), bD)
al:
	if L != 0 {
		goto am
	}
	ev = *I(p.Add(a, u(c)))
	ew = Fn22502(m, ba, c+8, z, l3, aw, ev)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if ew != 0 {
		goto an
	}
	if bE&1 == 0 {
		goto s
	}
	ey = 0
	*B(p.Add(a, v(u(d))+1697)) = b(ey)
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if ez != 1 {
		goto s
	}
	bF = *I(p.Add(a, v(u(d))+4))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 260, 4)))
	eC = m.T0[eB].(func(*base.Module, i, i) i)(m, bF, 8)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
s:
	eE = *I(p.Add(a, v(u(d))+4))
	eF = Fn14703(m, eE)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	fE = *J(p.Add(a, v(u(ak))+48))
	b4 = fE | f
	goto r
c:
	bq = K + 112
	if bq == a9+a8*112 {
		q = f
		w = l
		s = g
		n = x
		o = r
		t = k
		goto b
	}
	X = X + 1
	K = bq
	goto X
Y:
	bb = 16
	goto Z
i:
	ar = 1
	bp = an + 24
	if bc*24 != bp {
		am = am + ar
		an = bp
		U = U<<(uint(ar)%32) | ar
		goto aa
	}
	goto c
af:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(at+V*112)), 16, 4)))
	if u(as) < u(bt) {
		goto ao
	}
	bu = bt
ap:
	au = bu
	goto ag
ao:
	bu = as
	goto ap
aj:
	eq = *I(p.Add(a, u(c)))
	er = Fn22501(m, d, c+8, z, aw, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	L = er
	goto ak
n:
	*I(p.Add(a, u(l4))) = 3
	N = c
	goto d
am:
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if eQ != 1 {
		goto t
	}
	eR = 0
	*B(p.Add(a, v(u(d))+1697)) = b(eR)
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if eS != 1 {
		goto t
	}
	bH = *I(p.Add(a, v(u(d))+4))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 260, 4)))
	eV = m.T0[eU].(func(*base.Module, i, i) i)(m, bH, 8)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
t:
	eX = *I(p.Add(a, v(u(d))+4))
	eY = Fn14703(m, eX)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if L == 137 {
		goto n
	}
	if L != 120 {
		goto U
	}
	goto n
an:
	if bE&1 == 0 {
		goto u
	}
	eH = 0
	*B(p.Add(a, v(u(d))+1697)) = b(eH)
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if eI != 1 {
		goto u
	}
	bG = *I(p.Add(a, v(u(d))+4))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 260, 4)))
	eL = m.T0[eK].(func(*base.Module, i, i) i)(m, bG, 8)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
u:
	eN = *I(p.Add(a, v(u(d))+4))
	eO = Fn14703(m, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto n
m:
	bJ = *I(p.Add(a, v(u(e))+160))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 20, 4)))
	fg = m.T0[ff].(func(*base.Module, i) i)(m, bJ)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto ae
D:
	bO = 2
	goto E
F:
	aA = az
	goto G
H:
	bR = az
	goto I
J:
	bS = bR
	goto K
}
func Fn23096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, c, aR, aS, aT, aU, f, aV, aW, g, aX, aY, l, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, n, a9, ba, o, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, d, bs, bt, bu i
	var s, bv, bw, bx, by, bz, t, bA, T, bB, bC, U, V, bD, bE, bF i
	var bG, bH, bI, bJ, W, bK, bL, bM, X, bN, bO, w, bP, bQ, bR, bS i
	var bT, Y, bU, bV, Z, bW, aa, bX, bY, bZ, x, b0, b1, b2, b3, b4 i
	var ab, b5, q, b6, ac, b7, b8, b9, ca, y, cb, cc, cd, ce, cf, ad i
	var cg, ae, ch, ci, cj, z, ck, cl, cm, af, cn, co, ag, cp, cq, ah i
	var ai, cr, cs, A, ct, cu, cv, aj, cw, cx, ak, cy, cz, al, am, cA i
	var cB, cC, C, an, ao, ap, aq, cD, ar, as, at, au, cE, cF, cG, cH i
	var cI, cJ, cK, cL, av, cM, cN, D, cO, aw, cP, cQ, cR, cS, E, cT i
	var cU, cV, cW, cX, cY, cZ, c0, ax, ay, az, aA, aB, c1, c2, c3, c4 i
	var F, c5, c6, c7, c8, c9, G, da, db, dc, dd, de, K, df, dg, dh i
	var di, dj, dk, dl, aC, e, dm, dn, do, dp, dq, dr, aD, ds, dt, L i
	var du, dv, dw, dx, dy, aE, dz, dA, aF, dB, aG, dC, aH, aI, dD, dE i
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aJ, dR, dS, dT i
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, N, d5, d6, d7, d8 i
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, O, ek, el, em, en i
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, P, ez, eA, eB, eC i
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, aK, eQ, eR i
	var aL, eS, eT, eU, eV, r, eW, aM, eX, eY, eZ, aN, e0, aO, e1, e2 i
	var e3, e4, Q, e5, e6, aP i
	var e7, e8, e9, fa, fb, fc, R, fd, fe, ff, fg, fh, fi, fj j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cD, cJ, cP, cR, cV, cX, c3, c6, c8, db, dd, dg, di, dG, dM, dX
	_, _, _, _, _, _, _, _, _ = d3, d9, ed, eo, es, eD, eH, e3, e5
	aQ = m.G0
	c = aQ - 208
	m.G0 = c
	aR = Fn23097(m, l0, l1, l2, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	if aR == 0 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aT
	Fn52178(m, 3512, 0, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	aP = 1
m:
	m.G0 = c + 208
	return aP
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = f
	base.MemoryFill(m, c+56, i(0), i(40))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = aV
	*I(p.Add(a, v(u(f))+184)) = c + 52
	*I(p.Add(a, v(u(c))+48)) = 0
	if l1 != 1 {
		goto n
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn11138(m, c+104, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = Fn11138(m, c+180, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	a0 = Fn47050(m, f, g, l, c+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto o
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bo {
		goto p
	}
	bp = *I(p.Add(a, u(l)))
	Fn9058(m, bp)
	a = m.M
p:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bq {
		goto q
	}
	br = *I(p.Add(a, u(g)))
	Fn9058(m, br)
	a = m.M
q:
	if a0 != 0 {
		goto h
	}
r:
	d = *I(p.Add(a, v(u(c))+48))
	if d == 0 {
		goto e
	}
	bs = *I(p.Add(a, u(l2)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 128, 4)))
	s = m.T0[bu].(func(*base.Module, i) i)(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	by = *I(p.Add(a, u(d)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 132, 4)))
	t = m.T0[bz].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	if bx < 0 {
		goto s
	}
	T = s
t:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if bC < 0 {
		goto u
	}
	U = t
v:
	V = Fn15149(m, l0, bs, T, U)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	if V != 0 {
		goto w
	}
	bE = *I(p.Add(a, u(l2)))
	bF = *I(p.Add(a, v(u(l2))+8))
	bG = Fn15150(m, l0, bE, bF, base.B2i32(l1 == 2))
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	if bG == 0 {
		goto e
	}
w:
	Fn23153(m, d, c+180)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 0
	Fn23154(m, l0, d, c+168)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto i
	}
	W = 0
	*B(p.Add(a, v(u(c))+164)) = b(W)
	*I(p.Add(a, v(u(c))+160)) = W
	*J(p.Add(a, v(u(c))+148)) = 0
	bK = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+156)) = bK
	bL = *I(p.Add(a, u(d)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+-48)), 0, 4)))
	X = d + bM
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 20, 4)))
	w = m.T0[bO].(func(*base.Module, i) i)(m, X)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	bR = *I(p.Add(a, u(w)))
	bS = *I(p.Add(a, u(d)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+-48)), 0, 4)))
	Y = d + bT
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 20, 4)))
	Z = m.T0[bV].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	bX = *I(p.Add(a, v(u(Z))+4))
	bY = *I(p.Add(a, u(d)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 80, 4)))
	x = m.T0[bZ].(func(*base.Module, i) i)(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	b2 = *I(p.Add(a, u(x)))
	b3 = *I(p.Add(a, u(d)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 80, 4)))
	ab = m.T0[b4].(func(*base.Module, i) i)(m, d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 179, 1))))
	b6 = *I(p.Add(a, v(u(c))+172))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	b7 = *I(p.Add(a, v(u(ab))+4))
	b8 = *I(p.Add(a, v(u(c))+168))
	b9 = *I(p.Add(a, u(d)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 64, 4)))
	y = m.T0[ca].(func(*base.Module, i) i)(m, d)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	cd = *I(p.Add(a, u(y)))
	ce = *I(p.Add(a, u(d)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 64, 4)))
	ad = m.T0[cf].(func(*base.Module, i) i)(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 11, 1))))
	ch = *I(p.Add(a, v(u(ad))+4))
	ci = *I(p.Add(a, u(d)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 128, 4)))
	z = m.T0[cj].(func(*base.Module, i) i)(m, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if cm < 0 {
		goto x
	}
	af = z
y:
	*I(p.Add(a, v(u(c))+104)) = af
	cn = *I(p.Add(a, u(d)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 128, 4)))
	ag = m.T0[co].(func(*base.Module, i) i)(m, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 11, 1))))
	if ah < 0 {
		goto z
	}
	ai = ah
A:
	*I(p.Add(a, v(u(c))+108)) = ai
	cr = *I(p.Add(a, u(d)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 132, 4)))
	A = m.T0[cs].(func(*base.Module, i) i)(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if cv < 0 {
		goto B
	}
	aj = A
C:
	*I(p.Add(a, v(u(c))+140)) = aj
	cw = *I(p.Add(a, u(d)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 132, 4)))
	ak = m.T0[cx].(func(*base.Module, i) i)(m, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 11, 1))))
	if al < 0 {
		goto D
	}
	am = al
E:
	*I(p.Add(a, v(u(c))+144)) = am
	cA = *I(p.Add(a, u(d)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 120, 4)))
	fb = m.T0[cB].(func(*base.Module, i) j)(m, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	C = 0
	if bQ < C {
		goto F
	}
	an = w
G:
	if aa < 0 {
		goto H
	}
	ao = aa
I:
	if b1 < 0 {
		goto J
	}
	ap = x
K:
	if ac < 0 {
		goto L
	}
	aq = ac
M:
	cD = base.B2i32(q < 0)
	if q < 0 {
		goto N
	}
	ar = c + 168
O:
	if q < 0 {
		goto P
	}
	as = q
Q:
	if cc < 0 {
		goto R
	}
	at = y
S:
	if ae < 0 {
		goto T
	}
	au = ae
U:
	cE = Fn23086(m, l0, c+148, l1, C, C, an, ao, ap, aq, ar, as, at, au, c+180, c+104, c+140, fb, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if cE == 0 {
		r = 1
		goto f
	}
	cG = *I(p.Add(a, u(d)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 120, 4)))
	fc = m.T0[cH].(func(*base.Module, i) j)(m, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	cJ = Fn27607(m, l0, c+140, fc, 14840416, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *I(p.Add(a, v(u(c))+140))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = R
	av = 128
	cM = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 2))) = h(cM)
	*J(p.Add(a, v(u(c))+104)) = R
	cN = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+132)) = cN
	D = Fn9798(m, av)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if D == 0 {
		goto V
	}
	if l1 == 2 {
		goto W
	}
	aw = 268855
X:
	cP = Fn14813(m, D, aw, 64, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
V:
	*I(p.Add(a, v(u(c))+100)) = D
	cR = Fn12334(m, c+104, c+100)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	E = Fn9798(m, 128)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if E == 0 {
		goto Y
	}
	cU = *I(p.Add(a, v(u(c))+144))
	cV = Fn14813(m, E, 428288, cU, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
Y:
	*I(p.Add(a, v(u(c))+100)) = E
	cX = Fn12334(m, c+104, c+100)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn9798(m, 128)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if l1 == 2 {
		goto Z
	}
	ax = 268848
aa:
	ay = *I(p.Add(a, v(u(c))+152))
	az = 1024
	if u(az) < u(ay) {
		goto ab
	}
	aA = az
ac:
	aB = Fn14813(m, cZ, ax, aA, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 105, 1))) = b(c2)
	*I(p.Add(a, v(u(c))+100)) = aB
	c3 = Fn12334(m, c+104, c+100)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	F = Fn9798(m, 128)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if F == 0 {
		goto ad
	}
	c6 = Fn14813(m, F, 82633, 32, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
ad:
	*I(p.Add(a, v(u(c))+100)) = F
	c8 = Fn12334(m, c+104, c+100)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	G = Fn9798(m, 128)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if G == 0 {
		goto ae
	}
	db = Fn14813(m, G, 269729, 32, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
ae:
	*I(p.Add(a, v(u(c))+100)) = G
	dd = Fn12334(m, c+104, c+100)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	K = Fn9798(m, 128)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if K == 0 {
		goto af
	}
	dg = Fn14813(m, K, 277950, 32, 0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
af:
	*I(p.Add(a, v(u(c))+100)) = K
	di = Fn12334(m, c+104, c+100)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn24164(m, l0, c+104, 5)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aC = 1
	if dk != 0 {
		r = aC
		goto f
	}
	e = Fn24176(m, l0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 88, 4)))
	m.T0[do].(func(*base.Module, i))(m, e)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *I(p.Add(a, u(d)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq+-48)), 0, 4)))
	aD = d + dr
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 20, 4)))
	L = m.T0[dt].(func(*base.Module, i) i)(m, aD)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	dx = *I(p.Add(a, u(d)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx+-48)), 0, 4)))
	aE = d + dy
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 20, 4)))
	aF = m.T0[dA].(func(*base.Module, i) i)(m, aE)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dw < 0 {
		goto ag
	}
	aG = L
ah:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(aF)), 11, 1))))
	if aH < 0 {
		goto ai
	}
	aI = aH
aj:
	dD = *I(p.Add(a, k[5]))
	dE = *I(p.Add(a, u(e)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 48, 4)))
	dG = m.T0[dF].(func(*base.Module, i, i, i, i) i)(m, e, aG, aI, dD)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, v(u(c))+144))
	dJ = *I(p.Add(a, k[5]))
	dK = *I(p.Add(a, u(e)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 48, 4)))
	dM = m.T0[dL].(func(*base.Module, i, i, i, i) i)(m, e, cL, dI, dJ)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *I(p.Add(a, u(d)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 140, 4)))
	fd = m.T0[dP].(func(*base.Module, i) j)(m, d)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aJ = Fn52007(m, base.I32_wrap_i64(fd), 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if V == 0 {
		goto ak
	}
	dS = Fn9694(m, c+148)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *I(p.Add(a, v(u(c))+152))
	dV = *I(p.Add(a, u(e)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 48, 4)))
	dX = m.T0[dW].(func(*base.Module, i, i, i, i) i)(m, e, dS, dU, aJ)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
al:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	if N == 0 {
		goto am
	}
	d5 = Fn9478(m, N)
	a = m.M
	d6 = *I(p.Add(a, k[5]))
	d7 = *I(p.Add(a, u(e)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 48, 4)))
	d9 = m.T0[d8].(func(*base.Module, i, i, i, i) i)(m, e, N, d5, d6)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
an:
	ef = *I(p.Add(a, u(d)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 148, 4)))
	fe = m.T0[eg].(func(*base.Module, i) j)(m, d)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn52007(m, base.I32_wrap_i64(fe), 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 20, 4)))
	if O == 0 {
		goto ao
	}
	ek = Fn9478(m, O)
	a = m.M
	el = *I(p.Add(a, k[5]))
	em = *I(p.Add(a, u(e)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 48, 4)))
	eo = m.T0[en].(func(*base.Module, i, i, i, i) i)(m, e, O, ek, el)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
ap:
	eu = *I(p.Add(a, u(d)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 156, 4)))
	ff = m.T0[ev].(func(*base.Module, i) j)(m, d)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = Fn52007(m, base.I32_wrap_i64(ff), 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 20, 4)))
	if P == 0 {
		goto aq
	}
	ez = Fn9478(m, P)
	a = m.M
	eA = *I(p.Add(a, k[5]))
	eB = *I(p.Add(a, u(e)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 48, 4)))
	eD = m.T0[eC].(func(*base.Module, i, i, i, i) i)(m, e, P, ez, eA)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
ar:
	eJ = *I(p.Add(a, u(e)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 92, 4)))
	eL = m.T0[eK].(func(*base.Module, i) i)(m, e)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL != 0 {
		r = aC
		goto f
	}
	Fn24192(m, l0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	r = 0
f:
	eW = i(*B(p.Add(a, v(u(c))+164)))
	if eW != 1 {
		goto as
	}
	aM = 0
	*I(p.Add(a, v(u(c))+160)) = aM
	*B(p.Add(a, v(u(c))+164)) = b(aM)
	eX = *I(p.Add(a, v(u(c))+148))
	Fn9058(m, eX)
	a = m.M
as:
	eY = i(*S(p.Add(a, v(u(c))+179)))
	if -1 < eY {
		goto at
	}
	eZ = *I(p.Add(a, v(u(c))+168))
	Fn9058(m, eZ)
	a = m.M
at:
	if r != 0 {
		goto e
	}
	Q = 0
j:
	e5 = Fn46843(m, c+52)
	a = m.M
	e6 = m.ExcPending
	if e6 == 0 {
		aP = Q
		goto m
	}
d:
	return 0
c:
	e2 = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e3 = Fn46843(m, c+52)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto d
	}
	{
		m.ExcTag = u(e2)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto d
e:
	aN = 1
	e0 = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(c))+36)) = e0
	if l1 == aN {
		goto au
	}
	aO = 921903
av:
	*I(p.Add(a, v(u(c))+32)) = aO
	Fn52178(m, 1305, 0, c+32)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto c
	}
	Q = aN
	goto j
i:
	eT = i(m.ExcTag)
	fi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 179, 1))))
	if -1 < eU {
		goto aw
	}
	eV = *I(p.Add(a, v(u(c))+168))
	Fn9058(m, eV)
	a = m.M
aw:
	{
		m.ExcTag = u(eT)
		m.ExcVals[0] = v(fi)
		m.ExcPending = 1
	}
	goto c
b:
	eQ = i(m.ExcTag)
	fh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 1))))
	if eR != 1 {
		goto ax
	}
	aL = 0
	*I(p.Add(a, v(u(c))+160)) = aL
	*B(p.Add(a, v(u(c))+164)) = b(aL)
	eS = *I(p.Add(a, v(u(c))+148))
	Fn9058(m, eS)
	a = m.M
ax:
	{
		m.ExcTag = u(eQ)
		m.ExcVals[0] = v(fh)
		m.ExcPending = 1
	}
	goto i
a:
	eO = i(m.ExcTag)
	fg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	aK = i(u(eP) >> 1)
	*I(p.Add(a, v(u(c))+112)) = aK
	*I(p.Add(a, v(u(c))+108)) = aK
	{
		m.ExcTag = u(eO)
		m.ExcVals[0] = v(fg)
		m.ExcPending = 1
	}
	goto b
ak:
	d1 = *I(p.Add(a, u(e)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 24, 4)))
	d3 = m.T0[d2].(func(*base.Module, i) i)(m, e)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto al
h:
	dZ = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(c))+16)) = dZ
	Fn52178(m, 3512, 0, c+16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto c
	}
	Q = 1
	goto j
n:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = Fn11138(m, c+104, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	o = Fn11138(m, c+180, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto k
	}
	bc = Fn47051(m, f, n, o, c+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto ay
	}
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bk {
		goto az
	}
	bl = *I(p.Add(a, u(o)))
	Fn9058(m, bl)
	a = m.M
az:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bm {
		goto aA
	}
	bn = *I(p.Add(a, u(n)))
	Fn9058(m, bn)
	a = m.M
aA:
	if bc == 0 {
		goto r
	}
	goto h
g:
	a5 = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a6 {
		goto aB
	}
	a7 = *I(p.Add(a, u(g)))
	Fn9058(m, a7)
	a = m.M
aB:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto c
o:
	a2 = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a3 {
		goto aC
	}
	a4 = *I(p.Add(a, u(l)))
	Fn9058(m, a4)
	a = m.M
aC:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto g
k:
	bh = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bi {
		goto aD
	}
	bj = *I(p.Add(a, u(n)))
	Fn9058(m, bj)
	a = m.M
aD:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto c
ay:
	be = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bf {
		goto aE
	}
	bg = *I(p.Add(a, u(o)))
	Fn9058(m, bg)
	a = m.M
aE:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto k
s:
	T = bw
	goto t
u:
	U = bB
	goto v
x:
	af = cl
	goto y
z:
	ai = cq
	goto A
B:
	aj = cu
	goto C
D:
	am = cz
	goto E
F:
	an = bR
	goto G
H:
	ao = bX
	goto I
J:
	ap = b2
	goto K
L:
	aq = b7
	goto M
N:
	ar = b8
	goto O
P:
	as = b6
	goto Q
R:
	at = cd
	goto S
T:
	au = ch
	goto U
W:
	aw = 386827
	goto X
Z:
	ax = 386820
	goto aa
ab:
	aA = ay
	goto ac
ag:
	aG = dv
	goto ah
ai:
	aI = dC
	goto aj
am:
	eb = *I(p.Add(a, u(e)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 24, 4)))
	ed = m.T0[ec].(func(*base.Module, i) i)(m, e)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto an
ao:
	eq = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 24, 4)))
	es = m.T0[er].(func(*base.Module, i) i)(m, e)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto ap
aq:
	eF = *I(p.Add(a, u(e)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 24, 4)))
	eH = m.T0[eG].(func(*base.Module, i) i)(m, e)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto ar
au:
	aO = 849189
	goto av
}
func Fn26563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ck, c, aC, aD, h, H, e, cl, cm, aE, cn, d, f, aF, co, aG i
	var cp, cq, K, cr, cs, ct, cu, cv, cw, aH, aI, cx, aJ, aK, cy, aL i
	var cz, cA, af, cB, cC, cD, aM, L, aN, cE, cF, A, cG, C, cH, cI i
	var aO, aP, aQ, aR, aS, aT, aU, cJ, l, cK, aV, cL, cM, cN, cO, cP i
	var ag, cQ, cR, cS, cT, cU, aW, cV, cW, cX, aX, cY, ah, aY, aZ, cZ i
	var c0, c1, a0, a1, a2, a3, ai, o, c2, c3, a4, c4, w, a5, n, c5 i
	var c6, c7, a6, a7, c8, c9, da, db, N, dc, O, a8, a9, ba, bb, dd i
	var de, bc, bd, df, dg, P, Q, be, bf, dh, bg, bh, di, dj, bi, bj i
	var bk, bl, bm, x, y, dk, R, dl, dm, bn, dn, do, dp, bo, dq, bp i
	var q, bq, T, D, g, dr, ds, br, V, dt, du, aj, W, bs, bt, dv i
	var bu, bv, bw, dw, dx, bx, by, bz, dy, dz, bA, E, X, dA, bB, Y i
	var bC, bD, dB, bE, bF, Z, dC, dD, F, bG, dE, dF, bH, ak, G, bI i
	var bJ, dG, bK, bL, bM, dH, bN, dI, bO, dJ, bP, bQ, bR, al, aa, am i
	var bS, dK, dL, an, bT, s, dM, dN, z, ao, ap, aq, bU, bV, dO, bW i
	var bX, dP, bY, dQ, bZ, ar, as, at, ab, dR, dS, au, av, ac, dT, ad i
	var dU, aw, dV, dW, b0, b1, b2, dX, dY, b3, b4, dZ, d0, b5, d1, d2 i
	var d3, ax, d4, d5, d6, ay, d7, d8, d9, b6, ea, eb, ec, ed, ee, ef i
	var eg, eh, ei, ej, b7, ek, el, em, en, eo, ep, eq, er, es, et, eu i
	var ev, ew, ex, ey, b8, ez, eA, eB, eC, eD, eE, eF, eG, b9, eH, eI i
	var eJ, r, ca i
	var eK, eL, cb, eM, eN, cc, eO, ae, t, eP, eQ, eR, eS, eT, eU, eV j
	var eW, eX, eY, eZ, e0, e1, e2, e3, cd, ce, cf, e4, e5, az, aA, aB j
	var cg, ch, ci, cj, e6, e7, e8, e9 j
	_, _, _, _, _, _, _, _, _ = dk, do, d1, d4, d7, ea, ed, ep, es
	ck = m.G0
	c = ck - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if aC == aD {
		goto k
	}
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	if l6 != 0 {
		goto q
	}
	h = c + 52
r:
	H = aC
	e = 0
s:
	cl = *I(p.Add(a, u(l2)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aE = 2
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cl+cm<<(uint(aE)%32)+i(u(H)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(cn+H&255<<(uint(aE)%32))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if f == 0 {
		goto t
	}
	aF = *I(p.Add(a, v(u(d))+56))
	if aF == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = aF
	if l4 != 0 {
		aG = 1
		goto u
	}
	co = i(*B(p.Add(a, v(u(d))+60)))
	aG = co
u:
	cp = Fn26563(m, l0, l1, f, 0, aG&1, c+56, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto v
	}
	K = *I(p.Add(a, v(u(c))+56))
	cr = *I(p.Add(a, v(u(d))+56))
	if K == cr {
		goto e
	}
	*I(p.Add(a, v(u(d))+56)) = K
	cs = i(*B(p.Add(a, v(u(d))+60)))
	if cs != 1 {
		goto e
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 188, 4)))
	eL = m.T0[cu].(func(*base.Module, i) j)(m, K)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if eL != 0 {
		goto e
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	aH = 1
	aI = i(u(cw) >> (uint(aH) % 32))
	*I(p.Add(a, v(u(f))+104)) = aI
	*I(p.Add(a, v(u(f))+100)) = aI
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 140, 4)))
	aJ = i(u(cx) >> (uint(aH) % 32))
	*I(p.Add(a, v(u(f))+136)) = aJ
	*I(p.Add(a, v(u(f))+132)) = aJ
e:
	cb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = cb
	*J(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 8))) = cb
	aK = 1
	if l4 != 0 {
		aL = aK
		goto w
	}
	cy = i(*B(p.Add(a, v(u(d))+60)))
	aL = cy
w:
	cz = Fn26563(m, l0, l1, f, l3, aL&1, l5, h)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		r = aK
		goto b
	}
	eM = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	eN = *J(p.Add(a, v(u(f))+32))
	ae = eM
	t = eN
l:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	if aM == 0 {
		goto x
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 520, 4)))
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 8)))
	*J(p.Add(a, v(u(L))+32)) = eP | t
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 8)))
	*J(p.Add(a, v(u(L))+40)) = eQ | ae
x:
	aN = i(*B(p.Add(a, v(u(d))+472)))
	if aN != 1 {
		goto y
	}
	if t&ae == 0 {
		goto m
	}
y:
	if aN == 0 {
		goto z
	}
	cE = 0
	*B(p.Add(a, v(u(d))+472)) = b(cE)
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = cF | 1
z:
	A = *I(p.Add(a, v(u(d))+56))
	if A == 0 {
		goto m
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = cG | 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if C == 0 {
		goto A
	}
	cH = *I(p.Add(a, v(u(d))+172))
	if cH != 0 {
		goto B
	}
	aR = A
	aS = C
C:
	aT = 1
	aU = Fn9798(m, 200)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if aU == 0 {
		r = aT
		goto b
	}
	l = Fn10092(m, aU, aS, aR)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 196, 4))) = aV
	*I(p.Add(a, u(l))) = 9761284
	*I(p.Add(a, v(u(l))+188)) = 14814388
	*I(p.Add(a, v(u(l))+184)) = aV
	*I(p.Add(a, v(u(l))+192)) = l + 188
	cL = 1
	*B(p.Add(a, v(u(l))+176)) = b(cL)
	cM = 1
	*B(p.Add(a, v(u(l))+176)) = b(cM)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l
	cN = Fn10071(m, l, l1, c+56)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		r = aT
		goto b
	}
	cP = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, u(l5))) = cP
D:
	*I(p.Add(a, v(u(d))+56)) = 0
m:
	if l3 == 0 {
		a0 = e
		goto E
	}
	ag = *I(p.Add(a, v(u(d))+56))
	if ag == 0 {
		goto F
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 188, 4)))
	eR = m.T0[cR].(func(*base.Module, i) j)(m, ag)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eS = *J(p.Add(a, v(u(d))+504))
	cT = *I(p.Add(a, v(u(d))+524))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 520, 4)))
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(cU)), 32, 8)))
	*J(p.Add(a, v(u(d))+504)) = (eR | eS) & (eT ^ -1)
	aW = *I(p.Add(a, v(u(d))+56))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 188, 4)))
	eU = m.T0[cW].(func(*base.Module, i) j)(m, aW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(d))+524))
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 512, 8)))
	*J(p.Add(a, v(u(aX))+512)) = eU | eV
F:
	if e == 0 {
		goto g
	}
	if eK&2 != 0 {
		goto G
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 494, 1))))
	if cY&1 == 0 {
		goto H
	}
G:
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	*J(p.Add(a, v(u(e))+504)) = eW | t
H:
	ah = *I(p.Add(a, v(u(e))+56))
	if ah == 0 {
		goto g
	}
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	eY = *J(p.Add(a, v(u(d))+512))
	*J(p.Add(a, v(u(e))+504)) = eX | eY
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if aY != 0 {
		goto I
	}
	aZ = e + 48
J:
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 188, 4)))
	e0 = m.T0[c0].(func(*base.Module, i) j)(m, ah)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if t&(eZ^-1)&e0&2305843009213693951 != 0 {
		goto g
	}
	e1 = *J(p.Add(a, v(u(e))+504))
	*J(p.Add(a, v(u(e))+504)) = e1 | t
g:
	a0 = d
E:
	a1 = H + 1
	if aD != a1 {
		H = a1
		e = a0
		goto s
	}
	a2 = *I(p.Add(a, v(u(l2))+4))
	a3 = *I(p.Add(a, v(u(l2))+8))
	if a2 == a3 {
		goto k
	}
	ai = a3
	o = a2
K:
	c2 = *I(p.Add(a, u(l2)))
	c3 = *I(p.Add(a, v(u(l2))+20))
	a4 = 2
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+c3<<(uint(a4)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c4+o&255<<(uint(a4)%32))), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 520, 4)))
	if l4 != 0 {
		goto h
	}
	c5 = i(*B(p.Add(a, v(u(w))+60)))
	if c5&1 == 0 {
		goto h
	}
	if a5 != 0 {
		goto h
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = c6 | 8
n:
	au = ai
	av = o + 1
L:
	if av != au {
		ai = au
		o = av
		goto K
	}
k:
	ac = 0
	dT = *I(p.Add(a, v(u(c))+52))
	if dT == ac {
		r = ac
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if ad == 0 {
		r = ac
		goto b
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if dU == 0 {
		r = ac
		goto b
	}
	ca = l1 + i(k[6])
	aw = l1 + 6936
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	dV = *I(p.Add(a, u(ad)))
	if dV != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	b2 = ad
N:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	if dX == 0 {
		goto o
	}
	Fn20658(m, c+40, aw, 1, 131009, 128)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto i
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	b4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = b4
	*J(p.Add(a, v(u(c))+24)) = 0
	if b3 == b4 {
		goto j
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	if dZ == 0 {
		goto j
	}
	Fn20658(m, c+24, aw, 0, 129032, 128)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto c
	}
j:
	b5 = *I(p.Add(a, v(u(c))+52))
	if b5&8 == 0 {
		ax = b5
		goto O
	}
	d1 = Fn20660(m, c+24, 287448)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto f
	}
	d3 = *I(p.Add(a, v(u(c))+52))
	ax = d3
O:
	if ax&1 == 0 {
		ay = ax
		goto P
	}
	d4 = Fn20660(m, c+24, 287468)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto f
	}
	d6 = *I(p.Add(a, v(u(c))+52))
	ay = d6
P:
	if ay&2 == 0 {
		b6 = ay
		goto Q
	}
	d7 = Fn20660(m, c+24, 922273)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto f
	}
	d9 = *I(p.Add(a, v(u(c))+52))
	b6 = d9
Q:
	if b6&4 == 0 {
		goto R
	}
	ea = Fn20660(m, c+24, 312222)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto f
	}
R:
	ef = i(*B(p.Add(a, v(u(c))+24)))
	if ef&1 == 0 {
		goto S
	}
	eg = *I(p.Add(a, v(u(c))+28))
	eh = *I(p.Add(a, v(u(c))+32))
	ei = i(*B(p.Add(a, v(u(c))+26)))
	ej = i(*B(p.Add(a, v(u(c))+25)))
	if ej != 0 {
		goto T
	}
	b7 = 2
U:
	ek = i(*S(p.Add(a, base.MemoryEA(m, v(u(b7)), 10214465, 1))))
	Fn20663(m, eg, eh, ei, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto V
	}
S:
	Fn23257(m, l1, l0, c+40)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto c
	}
	eu = i(*B(p.Add(a, v(u(c))+40)))
	if eu&1 == 0 {
		goto W
	}
	ev = *I(p.Add(a, v(u(c))+44))
	ew = *I(p.Add(a, v(u(c))+48))
	ex = i(*B(p.Add(a, v(u(c))+42)))
	ey = i(*B(p.Add(a, v(u(c))+41)))
	if ey != 0 {
		goto X
	}
	b8 = 2
Y:
	ez = i(*S(p.Add(a, base.MemoryEA(m, v(u(b8)), 10214465, 1))))
	Fn20663(m, ev, ew, ex, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto Z
	}
W:
	eC = i(*B(p.Add(a, v(u(c))+56)))
	if eC&1 == 0 {
		goto aa
	}
	eD = *I(p.Add(a, v(u(c))+60))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	eF = i(*B(p.Add(a, v(u(c))+58)))
	eG = i(*B(p.Add(a, v(u(c))+57)))
	if eG != 0 {
		goto ab
	}
	b9 = 2
ac:
	eH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b9)), 10214465, 1))))
	Fn20663(m, eD, eE, eF, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto ad
	}
aa:
	r = 0
b:
	m.G0 = c + 80
	return r
q:
	h = l6
	goto r
v:
	r = 1
	goto b
t:
	cc = *J(p.Add(a, v(u(d))+48))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if af != 0 {
		goto ae
	}
	ae = 0
	t = cc
	goto l
a:
	return 0
ae:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 192, 4)))
	eO = m.T0[cC].(func(*base.Module, i) j)(m, af)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ae = eO
	t = cc
	goto l
A:
	*I(p.Add(a, u(l5))) = A
	goto D
B:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 111, 1))))
	aO = cI & 2
	if aO != 0 {
		goto af
	}
	aP = C
ag:
	if aO != 0 {
		goto ah
	}
	aQ = A
ai:
	aR = aQ
	aS = aP
	goto C
af:
	aP = A
	goto ag
ah:
	aQ = C
	goto ai
I:
	aZ = aY + 32
	goto J
h:
	if n == 0 {
		goto n
	}
	if a5 != 0 {
		goto n
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = c7 | 4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if a6 == a7 {
		goto aj
	}
	c8 = *I(p.Add(a, u(n)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 528, 4)))
	db = *I(p.Add(a, v(u(w))+524))
	N = a6
ak:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(c8+c9<<2+i(u(N)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(dc+N&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 528, 4))) = da
	*I(p.Add(a, v(u(O))+524)) = db
	e2 = *J(p.Add(a, v(u(O))+504))
	e3 = *J(p.Add(a, v(u(w))+504))
	*J(p.Add(a, v(u(O))+504)) = e2 | e3
	a8 = N + 1
	if a7 != a8 {
		N = a8
		goto ak
	}
aj:
	cd = 32
	ce = base.I64_extend_i32_u(o)<<(uint(cd)%64) + 4294967296
	if o == base.I32_wrap_i64(j(v(ce)>>(uint(cd)%64))) {
		goto al
	}
	*I(p.Add(a, v(u(c))+28)) = ai
	*I(p.Add(a, v(u(c))+24)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = o
	*I(p.Add(a, v(u(c))+72)) = l2
	cf = ce | base.I64_extend_i32_u(l2)
	*J(p.Add(a, v(u(c))+40)) = cf
	*J(p.Add(a, v(u(c))+16)) = cf
	e4 = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = e4
	e5 = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, u(c))) = e5
	a9 = c + 56
	az = *J(p.Add(a, u(c)))
	aA = 32
	ba = base.I32_wrap_i64(j(v(az) >> (uint(aA) % 64)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	cg = j(v(aB) >> (uint(aA) % 64))
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	ci = j(v(ch) >> (uint(aA) % 64))
	if cg == ci {
		bl = ba
		goto am
	}
	bb = base.I32_wrap_i64(az)
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 20, 4)))
	bc = 2
	bd = base.I32_wrap_i64(aB)
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	P = base.I32_wrap_i64(cg)
	Q = ba
an:
	be = 6
	bf = 67108860
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dd+de<<(uint(bc)%32)+i(u(Q)>>(uint(be)%32))&bf)), 0, 4)))
	bg = 255
	bh = 2
	di = *I(p.Add(a, base.MemoryEA(m, v(u(df+dg<<(uint(bc)%32)+i(u(P)>>(uint(be)%32))&bf)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di+P&bg<<(uint(bh)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dh+Q&bg<<(uint(bh)%32))), 0, 4))) = dj
	bi = 1
	bj = Q + bi
	bk = P + bi
	if base.I32_wrap_i64(ci) != bk {
		P = bk
		Q = bj
		goto an
	}
	bl = bj
am:
	cj = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = ch&-4294967296 | aB&cj
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 8))) = base.I64_extend_i32_u(bl)<<32 | az&cj
	e6 = j(*U(p.Add(a, v(u(c))+68)))
	*U(p.Add(a, v(u(l2))+8)) = u(e6)
al:
	bm = *I(p.Add(a, v(u(l2))+4))
	x = *I(p.Add(a, v(u(n))+4))
	y = *I(p.Add(a, v(u(n))+8))
	dk = base.B2i32(x == y)
	if x == y {
		bp = bm
		goto ao
	}
	R = x
ap:
	dl = *I(p.Add(a, u(n)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	bn = 2
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dl+dm<<(uint(bn)%32)+i(u(R)>>6)&67108860)), 0, 4)))
	do = Fn25685(m, l2, dn+R&255<<(uint(bn)%32))
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bo = R + 1
	if y != bo {
		R = bo
		goto ap
	}
	dq = *I(p.Add(a, v(u(l2))+4))
	bp = dq
ao:
	q = *I(p.Add(a, v(u(l2))+8))
	bq = o - bm
	if x == y {
		goto d
	}
	T = x - y
	D = q + T
	g = bp + bq
	if D == g {
		goto d
	}
	if g+1 != D {
		goto aq
	}
	dr = *I(p.Add(a, u(l2)))
	ds = *I(p.Add(a, v(u(l2))+20))
	br = 2
	V = dr + ds<<(uint(br)%32)
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(g)>>6)&67108860)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt+g&255<<(uint(br)%32))), 0, 4)))
	aj = T
	W = g
ar:
	bs = 6
	bt = 67108860
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(W)>>(uint(bs)%32))&bt)), 0, 4)))
	bu = 255
	bv = 2
	bw = q + aj
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(bw)>>(uint(bs)%32))&bt)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw+bw&bu<<(uint(bv)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dv+W&bu<<(uint(bv)%32))), 0, 4))) = dx
	bx = 1
	by = W + bx
	bz = aj + bx
	if bz != 0 {
		aj = bz
		W = by
		goto ar
	}
	as = du
	at = V
	ab = by
p:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(ab)>>6)&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dR+ab&255<<2)), 0, 4))) = as
d:
	dS = *I(p.Add(a, v(u(l2))+4))
	au = q
	av = dS + bq
	goto L
aq:
	if D+1 != q {
		goto as
	}
	dy = *I(p.Add(a, u(l2)))
	dz = *I(p.Add(a, v(u(l2))+20))
	bA = 2
	E = dy + dz<<(uint(bA)%32)
	X = q + -1
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(X)>>6)&67108860)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(dA+X&255<<(uint(bA)%32))), 0, 4)))
	if g == X {
		as = bB
		at = E
		ab = g
		goto p
	}
	Y = X
at:
	bC = 6
	bD = 67108860
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(Y)>>(uint(bC)%32))&bD)), 0, 4)))
	bE = 255
	bF = 2
	Z = Y + -1
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(Z)>>(uint(bC)%32))&bD)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC+Z&bE<<(uint(bF)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dB+Y&bE<<(uint(bF)%32))), 0, 4))) = dD
	if g != Z {
		Y = Z
		goto at
	}
	as = bB
	at = E
	ab = g
	goto p
as:
	F = D - g
	bG = 0 - T
	if F != bG {
		goto au
	}
	dE = *I(p.Add(a, u(l2)))
	dF = *I(p.Add(a, v(u(l2))+20))
	bH = dE + dF<<2
	ak = T
	G = g
av:
	bI = 6
	bJ = 67108860
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bH+i(u(G)>>(uint(bI)%32))&bJ)), 0, 4)))
	bK = 255
	bL = 2
	bM = dG + G&bK<<(uint(bL)%32)
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bN = q + ak
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(bH+i(u(bN)>>(uint(bI)%32))&bJ)), 0, 4)))
	bO = dI + bN&bK<<(uint(bL)%32)
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	*I(p.Add(a, u(bM))) = dJ
	*I(p.Add(a, u(bO))) = dH
	if y-x-q+G == -1 {
		goto d
	}
	bP = 1
	bQ = ak + bP
	if bQ != 0 {
		ak = bQ
		G = G + bP
		goto av
	}
	goto d
au:
	al = F
	am = bG
	bR = al
	aa = am
aw:
	bS = base.I32_rem_s(bR, aa)
	if bS != 0 {
		al = aa
		am = bS
		bR = al
		aa = am
		goto aw
	}
	dK = *I(p.Add(a, u(l2)))
	dL = *I(p.Add(a, v(u(l2))+20))
	an = dK + dL<<2
	bT = aa + g
ax:
	s = bT + -1
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(an+i(u(s)>>6)&67108860)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM+s&255<<2)), 0, 4)))
	ao = s + F
	aq = s
	z = ao
	ap = aq
ay:
	bU = 6
	bV = 67108860
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(an+i(u(ap)>>(uint(bU)%32))&bV)), 0, 4)))
	bW = 255
	bX = 2
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(an+i(u(z)>>(uint(bU)%32))&bV)), 0, 4)))
	bY = dP + z&bW<<(uint(bX)%32)
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dO+ap&bW<<(uint(bX)%32))), 0, 4))) = dQ
	bZ = q - z
	if F < bZ {
		goto az
	}
	ar = D - bZ
aA:
	if ar != s {
		ao = ar
		aq = z
		z = ao
		ap = aq
		goto ay
	}
	*I(p.Add(a, u(bY))) = dN
	if s != g {
		bT = s
		goto ax
	}
	goto d
az:
	ar = z + F
	goto aA
i:
	er = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	es = Fn10058(m, c+56)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	{
		m.ExcTag = u(er)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto a
c:
	eo = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ep = Fn10058(m, c+40)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto i
	}
	{
		m.ExcTag = u(eo)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto i
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	goto j
M:
	Fn20658(m, c+56, aw, 1, 0, 128)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	b1 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = b1
	*J(p.Add(a, v(u(c))+40)) = 0
	if b0 == b1 {
		goto o
	}
	b2 = b0
	goto N
f:
	ec = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ed = Fn10058(m, c+24)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto c
	}
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto c
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b7 = 3
	goto U
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b8 = 3
	goto Y
ad:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	b9 = 3
	goto ac
}
func Fn26859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, r, S, k, by, bz, dR, bA, dS, G, ar, bB, as, at, T i
	var bC, bD, dT, bE, dU, bF, dV, bG, s, U, H, au, t, av, aw, bH i
	var ax, ay, az, aA, aB, aC, bI, bJ, bK, dW, bL, V, bM, bN, bO, dX i
	var bP, bQ, bR, aD, aE, W, aF, bS, bT, bU, dY, bV, X, bW, bX, dZ i
	var bY, aG, w, aH, bZ, b0, b1, aI, J, Y, b2, d0, x, b3, y, d1 i
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aJ, aK, aL, aM, aN i
	var cf, aO, cg, ch, aP, ci, K, Z, cj, d2, z, ck, A, d3, cl, cm i
	var cn, co, cp, cq, cr, cs, ct, L, cu, aQ, aR, cv, cw, cx, cy, cz i
	var aS, aT, cA, cB, aa, cC, ab, d4, cD, cE, cF, cG, aU, l, ac, d5 i
	var cH, cI, cJ, cK, cL, d6, cM, cN, aV, aW, cO, aX, aY, aZ, cP, a0 i
	var cQ, cR, cS, d7, cT, c, n, N, ad, a1, a2, a3, cU, cV, d8, cW i
	var d9, cX, ea, ae, a4, cY, h, a5, a6, a7, cZ, c0, eb, c1, ec, c2 i
	var ed, af, a8, c3, a9, ba, bb, c4, c5, ee, c6, ef, c7, eg, B, ag i
	var ah, bc, o, bd, be, bf, bg, c8, c9, eh, da, ei, db, ej, e, f i
	var C, dc, ai, dd, aj, bh, ak, de, df, ek, dg, el, em, bi, en, D i
	var dh, eo, ep, di, eq, dj, er, dk, es, dl, et, dm, eu, dn, ev, do i
	var ew, dp, ex, dq, ey, dr, ez, ds, eA, dt, eB, al, eC, O, bj, g i
	var du, eD, eE, eF, eG, E, eH, eI, dv, bk, eJ, eK, q, dw, bl, eL i
	var eM, am, eN, eO, bm, dx, bn, dy, dz, P, dA, eP, dB, an, dC, eQ i
	var bo, bp, eR, bq, dD, br, dE, eS, Q, ao, bs, eT, eU, dF, bt, eV i
	var eW, F, eX, bu, dG, bv, dH, bw, ap, dI, eY, dJ, aq, dK, eZ, j i
	var e0, dL, dM, e1, R, dN, e2, e3, bx, dO, dP, e4, dQ, e5 i
	_, _, _ = d1, d3, d4
	b = l0
	d = l1
	r = l2
	S = l3
c:
	k = (d - b) >> 2
	switch k {
	case 0, 1:
		goto a
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	default:
	}
	if 23 < k {
		goto y
	}
	aw = b + 4
	bH = base.B2i32(b == d) | base.B2i32(aw == d)
	if S&1 == 0 {
		goto z
	}
	if bH != 0 {
		goto a
	}
	ay = b
	aA = aw
	aC = 0
	ax = ay
	az = aA
	aB = aC
A:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bK = *I(p.Add(a, u(ax)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if u(dW) <= u(bJ) {
		goto B
	}
	bL = bK
	V = aB
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+V+4)), 0, 4))) = bL
	if V != 0 {
		goto D
	}
	bP = b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4))) = bI
B:
	bQ = 4
	bR = az + bQ
	if bR != d {
		ay = az
		aA = bR
		aC = aB + bQ
		ax = ay
		az = aA
		aB = aC
		goto A
	}
a:
	return
d:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if u(e3) <= u(e2) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = dN
	*I(p.Add(a, u(bG))) = R
	bx = *I(p.Add(a, v(u(b))+8))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	dP = *I(p.Add(a, v(u(b))+4))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 4)))
	if u(e4) <= u(dO) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = dP
	*I(p.Add(a, v(u(b))+4)) = bx
	dQ = *I(p.Add(a, u(b)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	if u(e5) <= u(dO) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = dQ
	*I(p.Add(a, u(b))) = bx
	return
n:
	R = s
	goto d
b:
	O = r + -1
	bj = *I(p.Add(a, u(b)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	du = S & 1
	if du != 0 {
		goto o
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 4)))
	if u(eE) < u(g) {
		goto o
	}
	eF = *I(p.Add(a, u(n)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4)))
	if u(g) < u(eG) {
		goto F
	}
	E = b + 4
G:
	if u(d) <= u(E) {
		q = E
		goto p
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 4)))
	if u(eI) <= u(g) {
		E = E + 4
		goto G
	}
	q = E
p:
	if u(d) <= u(q) {
		am = d
		goto H
	}
	dw = d
I:
	bl = dw + -4
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 4)))
	if u(g) < u(eM) {
		dw = bl
		goto I
	}
	am = bl
H:
	if u(am) <= u(q) {
		bo = q
		goto J
	}
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bm = q
	dx = eN
	bn = am
	dy = eO
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4))) = dx
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = dy
	dz = bm
L:
	P = dz + 4
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 4)))
	if u(eP) <= u(g) {
		dz = P
		goto L
	}
	dB = bn
M:
	an = dB + -4
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	if u(g) < u(eQ) {
		dB = an
		goto M
	}
	if u(P) < u(an) {
		bm = P
		dx = dC
		bn = an
		dy = dA
		goto K
	}
	bo = P
J:
	bp = bo + -4
	if b == bp {
		goto N
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*I(p.Add(a, u(b))) = eR
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = bj
	b = bo
	r = O
	S = 0
	goto c
e:
	eC = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = al
	*I(p.Add(a, u(c))) = eC
	goto b
q:
	al = ah
	goto e
x:
	e = b + 4
	f = b + 8
	C = b + 12
	dc = d + -4
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if u(bh) < u(de) {
		goto O
	}
	if u(dd) < u(bh) {
		goto P
	}
	D = ai
f:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if u(ep) <= u(eo) {
		goto k
	}
	*I(p.Add(a, u(f))) = dh
	*I(p.Add(a, u(C))) = D
	di = *I(p.Add(a, u(f)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4)))
	dj = *I(p.Add(a, u(e)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	if u(er) <= u(eq) {
		goto k
	}
	*I(p.Add(a, u(e))) = di
	*I(p.Add(a, u(f))) = dj
	dk = *I(p.Add(a, u(e)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 4)))
	dl = *I(p.Add(a, u(b)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 4)))
	if u(et) <= u(es) {
		goto k
	}
	*I(p.Add(a, u(b))) = dk
	*I(p.Add(a, u(e))) = dl
k:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	dn = *I(p.Add(a, u(C)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4)))
	if u(ev) <= u(eu) {
		goto g
	}
	*I(p.Add(a, u(C))) = dm
	*I(p.Add(a, u(dc))) = dn
	do = *I(p.Add(a, u(C)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	dp = *I(p.Add(a, u(f)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	if u(ex) <= u(ew) {
		goto g
	}
	*I(p.Add(a, u(f))) = do
	*I(p.Add(a, u(C))) = dp
	dq = *I(p.Add(a, u(f)))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4)))
	dr = *I(p.Add(a, u(e)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	if u(ez) <= u(ey) {
		goto g
	}
	*I(p.Add(a, u(e))) = dq
	*I(p.Add(a, u(f))) = dr
	ds = *I(p.Add(a, u(e)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4)))
	dt = *I(p.Add(a, u(b)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 4)))
	if u(eB) <= u(eA) {
		goto g
	}
	*I(p.Add(a, u(b))) = ds
	*I(p.Add(a, u(e))) = dt
g:
	goto a
w:
	bG = d + -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	H = *I(p.Add(a, v(u(b))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	t = *I(p.Add(a, u(b)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if u(au) < u(av) {
		goto Q
	}
	if u(au) <= u(U) {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = H
	*I(p.Add(a, v(u(b))+4)) = s
	if u(av) <= u(U) {
		R = H
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = s
	R = H
	goto d
v:
	G = d + -4
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	T = *I(p.Add(a, u(b)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if u(at) < u(bC) {
		goto R
	}
	if u(at) <= u(bB) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = ar
	*I(p.Add(a, u(G))) = as
	bD = *I(p.Add(a, v(u(b))+4))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bE = *I(p.Add(a, u(b)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	if u(dU) <= u(dT) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = bE
	*I(p.Add(a, u(b))) = bD
	return
u:
	by = d + -4
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	if u(dS) <= u(dR) {
		goto a
	}
	*I(p.Add(a, u(b))) = bz
	*I(p.Add(a, u(by))) = bA
	return
R:
	if !(u(at) <= u(bB)) {
		*I(p.Add(a, u(b))) = ar
		*I(p.Add(a, u(G))) = T
		return
	}
	*I(p.Add(a, v(u(b))+4)) = T
	*I(p.Add(a, u(b))) = as
	bF = *I(p.Add(a, u(G)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	if u(bC) <= u(dV) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = bF
	*I(p.Add(a, u(G))) = T
	return
Q:
	if u(au) <= u(U) {
		goto S
	}
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, u(b))) = s
T:
	R = t
	goto d
S:
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = H
	if u(av) <= u(U) {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+4)) = s
	goto T
y:
	if r != 0 {
		goto U
	}
	if b == d {
		goto a
	}
	aG = i(u(k+-2) >> 1)
	w = aG
V:
	if aG < w {
		goto r
	}
	aH = 2
	bZ = b + w<<(uint(aH)%32)
	b0 = 1
	b1 = w << (uint(b0) % 32)
	aI = b1 | b0
	J = b + aI<<(uint(aH)%32)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	b2 = b1 + aH
	if b2 < k {
		goto W
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	b8 = Y
	b9 = J
	ca = aI
	cb = d0
X:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	if u(cb) < u(cd) {
		goto r
	}
	aJ = b8
	aL = b9
	aN = ca
	aO = bZ
	ce = aJ
	aK = aL
	aM = aN
	cf = aO
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4))) = ce
	if aG < aM {
		goto Z
	}
	cg = 1
	ch = aM << (uint(cg) % 32)
	aP = ch | cg
	ci = 2
	K = b + aP<<(uint(ci)%32)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cj = ch + ci
	if cj < k {
		goto aa
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cp = Z
	cq = K
	cr = aP
	cs = d2
ab:
	if u(cd) <= u(cs) {
		aJ = cp
		aL = cq
		aN = cr
		aO = aK
		ce = aJ
		aK = aL
		aM = aN
		cf = aO
		goto Y
	}
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = cc
r:
	if w != 0 {
		w = w + -1
		goto V
	}
	ct = d
	L = k
ac:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aQ = b
	aR = 0
ad:
	cv = 1
	cw = aR << (uint(cv) % 32)
	cx = cw | cv
	cy = 2
	cz = aQ + aR<<(uint(cy)%32)
	aS = cz + 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cA = cw + cy
	if cA < L {
		goto ae
	}
	cG = aT
	aU = cx
	l = aS
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = cG
	if aU <= i(u(L+-2)>>1) {
		aQ = l
		aR = aU
		goto ad
	}
	ac = ct + -4
	if l != ac {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = cu
l:
	if 2 < L {
		ct = ac
		L = L + -1
		goto ac
	}
	goto a
z:
	if bH != 0 {
		goto a
	}
	aE = b
	aF = aw
	aD = aE
	W = aF
ah:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bU = *I(p.Add(a, u(aD)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	if u(dY) <= u(bT) {
		goto ai
	}
	bV = bU
	X = W
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = bV
	bW = X + -4
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(X+-8)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	if u(bT) < u(dZ) {
		bV = bX
		X = bW
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4))) = bS
ai:
	bY = W + 4
	if bY != d {
		aE = W
		aF = bY
		aD = aE
		W = aF
		goto ah
	}
	goto a
ak:
	bP = bN + 4
	goto E
D:
	bM = V + -4
	bN = bM + b
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	if u(bJ) < u(dX) {
		bL = bO
		V = bM
		goto C
	}
	goto ak
U:
	cT = -4
	c = b + k<<1&cT
	n = d + cT
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if u(k) < 129 {
		goto al
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if u(a2) < u(cU) {
		goto am
	}
	if u(a2) <= u(ad) {
		goto h
	}
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, u(n))) = a1
	cV = *I(p.Add(a, u(c)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	cW = *I(p.Add(a, u(b)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	if u(d9) <= u(d8) {
		goto h
	}
	*I(p.Add(a, u(b))) = cV
	*I(p.Add(a, u(c))) = cW
h:
	ae = d + -8
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	h = c + -4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if u(a6) < u(cZ) {
		goto an
	}
	if u(a6) <= u(cY) {
		goto i
	}
	*I(p.Add(a, u(h))) = a4
	*I(p.Add(a, u(ae))) = a5
	c0 = *I(p.Add(a, u(h)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	c1 = *I(p.Add(a, v(u(b))+4))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	if u(ec) <= u(eb) {
		goto i
	}
	*I(p.Add(a, v(u(b))+4)) = c0
	*I(p.Add(a, u(h))) = c1
i:
	af = d + -12
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if u(ba) < u(c4) {
		goto ao
	}
	if u(ba) <= u(c3) {
		goto j
	}
	*I(p.Add(a, v(u(c))+4)) = a8
	*I(p.Add(a, u(af))) = a9
	c5 = *I(p.Add(a, v(u(c))+4))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	c6 = *I(p.Add(a, v(u(b))+8))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	if u(ef) <= u(ee) {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = c5
	*I(p.Add(a, v(u(c))+4)) = c6
j:
	B = *I(p.Add(a, v(u(c))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ah = *I(p.Add(a, u(c)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	o = *I(p.Add(a, u(h)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(bc) < u(bd) {
		goto ap
	}
	if u(bc) <= u(ag) {
		goto q
	}
	*I(p.Add(a, v(u(c))+4)) = ah
	*I(p.Add(a, u(c))) = B
	if u(bd) <= u(ag) {
		goto s
	}
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, u(h))) = B
	al = o
	goto e
W:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	d1 = base.B2i32(u(x) < u(y))
	if u(x) < u(y) {
		goto aq
	}
	b4 = J
ar:
	if u(x) < u(y) {
		goto as
	}
	b5 = aI
at:
	if u(x) < u(y) {
		goto au
	}
	b6 = Y
av:
	if u(y) < u(x) {
		goto aw
	}
	b7 = y
ax:
	b8 = b6
	b9 = b4
	ca = b5
	cb = b7
	goto X
aq:
	b4 = J + 4
	goto ar
as:
	b5 = b2
	goto at
au:
	b6 = b3
	goto av
aw:
	b7 = x
	goto ax
aa:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	d3 = base.B2i32(u(z) < u(A))
	if u(z) < u(A) {
		goto ay
	}
	cl = K
az:
	if u(z) < u(A) {
		goto aA
	}
	cm = aP
aB:
	if u(z) < u(A) {
		goto aC
	}
	cn = Z
aD:
	if u(A) < u(z) {
		goto aE
	}
	co = A
aF:
	cp = cn
	cq = cl
	cr = cm
	cs = co
	goto ab
ay:
	cl = K + 4
	goto az
aA:
	cm = cj
	goto aB
aC:
	cn = ck
	goto aD
aE:
	co = z
	goto aF
ae:
	cB = cz + 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	d4 = base.B2i32(u(aa) < u(ab))
	if u(aa) < u(ab) {
		goto aG
	}
	cD = aS
aH:
	if u(aa) < u(ab) {
		goto aI
	}
	cE = aT
aJ:
	if u(aa) < u(ab) {
		goto aK
	}
	cF = cx
aL:
	cG = cE
	aU = cF
	l = cD
	goto af
aG:
	cD = cB
	goto aH
aI:
	cE = cC
	goto aJ
aK:
	cF = cA
	goto aL
ag:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = d5
	*I(p.Add(a, u(ac))) = cu
	cH = 2
	cI = (l - b + 4) >> (uint(cH) % 32)
	if cI < cH {
		goto l
	}
	cJ = i(u(cI+-2) >> 1)
	cK = b + cJ<<2
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	cM = *I(p.Add(a, u(l)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if u(cN) <= u(d6) {
		goto l
	}
	aW = cK
	aX = cL
	aZ = cJ
	a0 = l
	aV = aW
	cO = aX
	aY = aZ
	cP = a0
aM:
	*I(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 4))) = cO
	if aY == 0 {
		goto aN
	}
	cQ = i(u(aY+-1) >> 1)
	cR = b + cQ<<2
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	if u(d7) < u(cN) {
		aW = cR
		aX = cS
		aZ = cQ
		a0 = aV
		aV = aW
		cO = aX
		aY = aZ
		cP = a0
		goto aM
	}
aN:
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = cM
	goto l
al:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if u(bf) < u(c8) {
		goto aO
	}
	if u(bf) <= u(ad) {
		goto b
	}
	*I(p.Add(a, u(b))) = N
	*I(p.Add(a, u(n))) = be
	c9 = *I(p.Add(a, u(b)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
	da = *I(p.Add(a, u(c)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
	if u(ei) <= u(eh) {
		goto b
	}
	*I(p.Add(a, u(c))) = c9
	*I(p.Add(a, u(b))) = da
	goto b
am:
	if u(a2) <= u(ad) {
		goto aP
	}
	*I(p.Add(a, u(b))) = N
aQ:
	*I(p.Add(a, u(n))) = a3
	goto h
aP:
	*I(p.Add(a, u(b))) = a1
	*I(p.Add(a, u(c))) = a3
	cX = *I(p.Add(a, u(n)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	if u(cU) <= u(ea) {
		goto h
	}
	*I(p.Add(a, u(c))) = cX
	goto aQ
an:
	if u(a6) <= u(cY) {
		goto aR
	}
	*I(p.Add(a, v(u(b))+4)) = a4
aS:
	*I(p.Add(a, u(ae))) = a7
	goto i
aR:
	*I(p.Add(a, v(u(b))+4)) = a5
	*I(p.Add(a, u(h))) = a7
	c2 = *I(p.Add(a, u(ae)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	if u(cZ) <= u(ed) {
		goto i
	}
	*I(p.Add(a, u(h))) = c2
	goto aS
ao:
	if u(ba) <= u(c3) {
		goto aT
	}
	*I(p.Add(a, v(u(b))+8)) = a8
aU:
	*I(p.Add(a, u(af))) = bb
	goto j
aT:
	*I(p.Add(a, v(u(b))+8)) = a9
	*I(p.Add(a, v(u(c))+4)) = bb
	c7 = *I(p.Add(a, u(af)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 4)))
	if u(c4) <= u(eg) {
		goto j
	}
	*I(p.Add(a, v(u(c))+4)) = c7
	goto aU
s:
	al = B
	goto e
ap:
	if !(u(bc) <= u(ag)) {
		*I(p.Add(a, v(u(c))+4)) = o
		*I(p.Add(a, u(h))) = B
		goto q
	}
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, u(h))) = ah
	if u(bd) <= u(ag) {
		al = o
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = B
	goto s
aO:
	if u(bf) <= u(ad) {
		goto aV
	}
	*I(p.Add(a, u(c))) = N
aW:
	*I(p.Add(a, u(n))) = bg
	goto b
aV:
	*I(p.Add(a, u(c))) = be
	*I(p.Add(a, u(b))) = bg
	db = *I(p.Add(a, u(n)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	if u(c8) <= u(ej) {
		goto b
	}
	*I(p.Add(a, u(b))) = db
	goto aW
O:
	if u(bh) <= u(dd) {
		goto aX
	}
	*I(p.Add(a, u(b))) = ai
aY:
	*I(p.Add(a, u(f))) = ak
	D = ak
	goto f
P:
	*I(p.Add(a, u(e))) = ai
	*I(p.Add(a, u(f))) = aj
	df = *I(p.Add(a, u(e)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 4)))
	dg = *I(p.Add(a, u(b)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 4)))
	if u(el) <= u(ek) {
		D = aj
		goto f
	}
	*I(p.Add(a, u(b))) = df
	*I(p.Add(a, u(e))) = dg
	em = *I(p.Add(a, u(f)))
	D = em
	goto f
aX:
	*I(p.Add(a, u(b))) = aj
	*I(p.Add(a, u(e))) = ak
	bi = *I(p.Add(a, u(f)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	if u(de) <= u(en) {
		D = bi
		goto f
	}
	*I(p.Add(a, u(e))) = bi
	goto aY
o:
	bq = 0
aZ:
	dD = 4
	br = bq + dD
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(b+bq+dD)), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 4)))
	if u(eS) < u(g) {
		bq = br
		goto aZ
	}
	Q = b + br
	if br != 4 {
		goto a0
	}
	ao = d
a1:
	if u(ao) <= u(Q) {
		F = ao
		goto t
	}
	bs = ao + -4
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 0, 4)))
	if u(g) <= u(eU) {
		ao = bs
		goto a1
	}
	F = bs
t:
	if u(Q) < u(F) {
		goto a2
	}
	j = Q + -4
a3:
	if b == j {
		goto a4
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(b))) = e0
a4:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = bj
	if u(Q) < u(F) {
		goto m
	}
	dL = Fn26946(m, b, j)
	a = m.M
	dM = j + 4
	e1 = Fn26946(m, dM, d)
	a = m.M
	if e1 == 0 {
		goto a5
	}
	if dL == 0 {
		d = j
		r = O
		goto c
	}
	goto a
F:
	dv = b
a6:
	bk = dv + 4
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 0, 4)))
	if u(eK) <= u(g) {
		dv = bk
		goto a6
	}
	q = bk
	goto p
a0:
	dF = d
a7:
	bt = dF + -4
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 4)))
	if u(g) <= u(eW) {
		dF = bt
		goto a7
	}
	F = bt
	goto t
a2:
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bu = Q
	dG = dE
	bv = F
	dH = eX
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4))) = dH
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4))) = dG
	bw = bu
a9:
	ap = bw + 4
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4)))
	if u(eY) < u(g) {
		bw = ap
		goto a9
	}
	dJ = bv
ba:
	aq = dJ + -4
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4)))
	if u(g) <= u(eZ) {
		dJ = aq
		goto ba
	}
	if u(ap) < u(aq) {
		bu = ap
		dG = dI
		bv = aq
		dH = dK
		goto a8
	}
	j = bw + 0
	goto a3
m:
	Fn26859(m, b, j, O, du)
	a = m.M
	b = j + 4
	r = O
	S = 0
	goto c
a5:
	if dL != 0 {
		b = dM
		r = O
		goto c
	}
	goto m
	goto m
}
func Fn29129(m *base.Module, l0 int32) int32 {
	var bI u
	a := m.M
	var bJ, c, D, bK, d, aU, N, bL, E, bM, bN, bO, bP, bQ, O, P i
	var bR, bS, bT, l, e, bU, bV, Q, aV, bW, R, aW, o, aX, S, bX i
	var bY, bZ, aY, x, b0, T, V, b1, b2, W, aZ, F, a0, X, a1, Y i
	var b3, Z, aa, b4, ab, ac, b5, b6, b7, b8, b9, ca, a2, cb, cc, cd i
	var ce, a3, ad, cf, cg, ch, ci, cj, ck, cl, cm, a4, cn, co, a5, cp i
	var cq, cr, cs, ct, cu, a6, cv, cw, n, ae, cx, a7, cy, cz, cA, cB i
	var cC, cD, cE, cF, f, cG, cH, af, a8, cI, ag, a9, q, ba, ah, cJ i
	var cK, cL, bb, y, cM, ai, aj, cN, cO, ak, bc, G, bd, al, be, am i
	var cP, an, ao, cQ, ap, aq, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 i
	var bf, c1, c2, c3, c4, bg, c5, z, bh, c6, r, c7, c8, c9, ar, da i
	var db, bi, dc, bj, dd, bk, de, bl, df, dg, dh, di, g, dj, dk, as i
	var bm, dl, at, bn, s, bo, au, dm, dn, do, bp, A, dp, av, aw, dq i
	var dr, ax, bq, H, br, ay, bs, az, ds, aA, aB, dt, aC, aD, du, dv i
	var dw, dx, dy, t, bt, bu, bv, dz, aE, bw, dA, bx, dB, dC, by, dD i
	var dE, dF, dG, dH, bz, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, h, dR i
	var dS, aF, bA, dT, aG, bB, w, bC, aH, dU, dV, dW, bD, C, dX, aI i
	var aJ, dY, dZ, aK, bE, K, bF, aL, bG, aM, d0, aN, aO, d1, aP, aQ i
	var d2, d3, d4, d5, d6, d7, d8, L, d9, ea, eb, bH, ec, ed, ee, ef i
	var aR, eg, eh, ei, aS, aT, ej, ek, el, em, en, eo, ep i
	var eq, er, es, et, eu, ev, ew, ex j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b6, b9, ci, co, cr, cz, cE, cU, cX, c2, da, dd, dg, di, du, dx
	_, _, _, _, _, _, _, _, _, _ = dC, dF, dG, d2, d5, d7, ed, eh, ek, em
	bJ = m.G0
	c = bJ - 896
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 3380, 4))) = c + 40
	bK = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aU = bK + 544
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if N == 0 {
		goto y
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 520, 4))) = bL
y:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, D, i(6932), 4))), u(N))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4260, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 60, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 64, 4)))
	Fn61438(m, bM, bN, bO, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+40))
	P = *I(p.Add(a, u(aU)))
	if P == 0 {
		goto z
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4500, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 2184, 4))) = bR
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 2192, 8))) = eq
z:
	bS = Fn29121(m, O)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn9058(m, l0)
	a = m.M
	l = *I(p.Add(a, v(u(c))+40))
	if bS != 0 {
		goto A
	}
	e = Fn9626(m, c+80)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = 0
	aV = Fn64572(m, bV, 65536, Q, Q)
	a = m.M
	if aV == Q {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 3
B:
	bW = *I(p.Add(a, u(e)))
	R = 0
	aW = Fn64572(m, bW, 2, R, R)
	a = m.M
	if aW == R {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 10051
C:
	o = 0
D:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[7]))), 0, 1))))
	if aX == 47 {
		goto j
	}
	if aX == 92 {
		goto j
	}
	o = o + -1
	goto D
a:
	return 0
d:
	en = *I(p.Add(a, base.MemoryEA(m, 0, 14844844, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 92, 4)))
	m.T0[eo].(func(*base.Module))(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.G0 = c + 896
	return 0
E:
	ci = Fn9629(m, e)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	Fn29112(m, ck, l)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = i(*B(p.Add(a, u(d))))
	if cm&15 != 0 {
		goto F
	}
	a4 = 0
	cn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(a4), base.Ui32(i(10))))
	if cn == a4 {
		goto G
	}
F:
	co = Fn9547(m, d, 0)
	a = m.M
G:
	a5 = 350913
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4))) = a5
	cp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 1))) = b(cp)
	*J(p.Add(a, v(u(d))+92)) = 3173980832481
	*I(p.Add(a, v(u(d))+104)) = a5
	cq = *I(p.Add(a, v(u(d))+28))
	cr = Fn9550(m, d)
	a = m.M
	if cq != 1 {
		goto b
	}
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 892, 4))) = 0
	cs = *I(p.Add(a, v(u(d))+88))
	ct = Fn29116(m, cs, l, c+892)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto I
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 44, 4)))
	if cv == 0 {
		goto k
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 52, 4)))
	n = cw
e:
	if n == 0 {
		goto k
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 236, 4)))
	cx = *I(p.Add(a, v(u(n))+232))
	if cx != 2 {
		n = ae
		goto e
	}
	a7 = 0
	*B(p.Add(a, v(u(c))+76)) = b(a7)
	*I(p.Add(a, v(u(c))+72)) = 800
	cy = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+68)) = cy
	*I(p.Add(a, v(u(c))+64)) = a7
	*I(p.Add(a, v(u(c))+60)) = c + 80
	cz = Fn28764(m, c+60, 1537594, 43)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	cB = *I(p.Add(a, v(u(n))+200))
	cC = *I(p.Add(a, v(u(n))+204))
	cD = *I(p.Add(a, k[5]))
	cE = Fn28767(m, c+60, cB, cC, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	f = Fn9626(m, c+44)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	af = 0
	a8 = Fn64572(m, cH, 65536, af, af)
	a = m.M
	if a8 == af {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = 1
J:
	cI = *I(p.Add(a, u(f)))
	ag = 0
	a9 = Fn64572(m, cI, 2, ag, ag)
	a = m.M
	if a9 == ag {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 10045
K:
	q = 0
L:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[7]))), 0, 1))))
	if ba == 47 {
		goto l
	}
	if ba == 92 {
		goto l
	}
	q = q + -1
	goto L
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4320, 4))) = 349723
	a2 = Fn24124(m, l)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	Fn28731(m, cc+5216)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, v(u(a2))+12))
	a3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ce)), 5216, 4))) = a3
	ad = *I(p.Add(a, v(u(c))+40))
	if ad == a3 {
		goto d
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	m.T0[cg].(func(*base.Module, i))(m, ad)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto d
j:
	S = 0
	if o != -5 {
		x = S
		goto f
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[8]))), 0, 1))))
	if bX != 112 {
		x = S
		goto f
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[9]))), 0, 1))))
	if bY != 108 {
		x = S
		goto f
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[10]))), 0, 1))))
	if bZ == 95 {
		goto M
	}
	aY = 0
N:
	x = aY
f:
	if x == 0 {
		goto m
	}
	b0 = *I(p.Add(a, u(e)))
	T = 0
	V = Fn64572(m, b0, 512, T, T)
	a = m.M
	if V == T {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = x
	b1 = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = b1
m:
	b2 = *I(p.Add(a, u(e)))
	W = 0
	aZ = Fn64572(m, b2, 128, W, W)
	a = m.M
	if aZ == W {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = 592
O:
	F = 35
P:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[11]))), 0, 1))))
	if a0 == 47 {
		goto n
	}
	if a0 == 92 {
		goto n
	}
	X = -1
	a1 = F + X
	if a1 != X {
		F = a1
		goto P
	}
	Y = X
Q:
	b3 = *I(p.Add(a, u(e)))
	Z = 0
	aa = Fn64572(m, b3, 64, Z, Z)
	a = m.M
	if aa == Z {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 34 - Y
	*I(p.Add(a, u(aa))) = Y + 508540
R:
	b4 = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, b4, 256, ab, ab)
	a = m.M
	if ac == ab {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 3
	*I(p.Add(a, u(ac))) = 259219
S:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6208, 4)))
	*I(p.Add(a, v(u(c))+32)) = b5
	b6 = Fn9627(m, e, 10051, c+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto T
	}
	goto E
M:
	aY = 305676
	goto N
T:
	b8 = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = Fn9629(m, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto a
n:
	Y = F
	goto Q
b:
	eb = i(*B(p.Add(a, u(d))))
	if eb&15 != 0 {
		goto U
	}
	bH = 0
	ec = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(bH), base.Ui32(i(10))))
	if ec == bH {
		goto V
	}
U:
	ed = Fn9547(m, d, 0)
	a = m.M
V:
	ee = 1
	*B(p.Add(a, v(u(d))+108)) = b(ee)
	*I(p.Add(a, v(u(d))+92)) = 642
	*I(p.Add(a, v(u(d))+100)) = 259219
	Fn29122(m, l)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*J(p.Add(a, v(u(d))+28)) = 0
	aR = d + 36
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if eg != 0 {
		goto W
	}
	eh = Fn9521(m, aR, -1)
	a = m.M
X:
	el = 0
	*B(p.Add(a, v(u(d))+108)) = b(el)
	*I(p.Add(a, v(u(d))+96)) = 648
	*I(p.Add(a, v(u(d))+104)) = 259219
	em = Fn9550(m, d)
	a = m.M
	goto d
k:
	h = Fn9626(m, c+80)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aF = 0
	bA = Fn64572(m, dS, 65536, aF, aF)
	a = m.M
	if bA == aF {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8))) = 3
Y:
	dT = *I(p.Add(a, u(h)))
	aG = 0
	bB = Fn64572(m, dT, 2, aG, aG)
	a = m.M
	if bB == aG {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8))) = 10052
Z:
	w = 0
aa:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[7]))), 0, 1))))
	if bC == 47 {
		goto o
	}
	if bC == 92 {
		goto o
	}
	w = w + -1
	goto aa
ab:
	dG = Fn9629(m, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(r))+v(k[12]))) = 349723
	bz = Fn24124(m, r)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 12, 4)))
	Fn28731(m, dJ+5216)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *I(p.Add(a, v(u(bz))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(dL)), 5216, 4))) = 0
	dM = *I(p.Add(a, u(r)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 4, 4)))
	m.T0[dN].(func(*base.Module, i))(m, r)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *I(p.Add(a, u(z)))
	Fn9058(m, dP)
	a = m.M
	dQ = *I(p.Add(a, v(u(z))+8))
	Fn9058(m, dQ)
	a = m.M
	Fn9018(m, z, 24)
	a = m.M
	goto b
I:
	z = *I(p.Add(a, v(u(c))+892))
	if z == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	bh = Fn9012(m, 9272)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	r = Fn24075(m, bh, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto ac
	}
	Fn29123(m, r)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 6224, 4))) = 16
	ar = 0
	da = m.Wasi_snapshot_preview1.Mysql_command_gate(m, ar, i(6), ar)
	a = m.M
	db = *I(p.Add(a, base.MemoryEA(m, 0, 18367204, 4)))
	bi = Fn61424(m, db, ar, c+60, 17704384, 16118, z)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bi == 0 {
		goto ad
	}
	bj = 0
	dd = m.Wasi_snapshot_preview1.Mysql_command_gate(m, bj, i(7), bj)
	a = m.M
	bk = 17820852
	de = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if de&15 != 0 {
		goto ae
	}
	bl = 0
	df = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bk, i(4), 4))), base.Ui32(bl), base.Ui32(i(10))))
	if df == bl {
		goto af
	}
ae:
	dg = Fn9547(m, bk, 0)
	a = m.M
af:
	dh = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18367208, 4))) = dh
	di = Fn9550(m, 17820852)
	a = m.M
	g = Fn9626(m, c+80)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	as = 0
	bm = Fn64572(m, dk, 65536, as, as)
	a = m.M
	if bm == as {
		goto ag
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = 1
ag:
	dl = *I(p.Add(a, u(g)))
	at = 0
	bn = Fn64572(m, dl, 2, at, at)
	a = m.M
	if bn == at {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = 10053
ah:
	s = 0
ai:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[7]))), 0, 1))))
	if bo == 47 {
		goto q
	}
	if bo == 92 {
		goto q
	}
	s = s + -1
	goto ai
aj:
	c2 = Fn9629(m, f)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = i(*B(p.Add(a, v(u(c))+76)))
	if c4 != 1 {
		n = ae
		goto e
	}
	bg = 0
	*I(p.Add(a, v(u(c))+72)) = bg
	*B(p.Add(a, v(u(c))+76)) = b(bg)
	c5 = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, c5)
	a = m.M
	n = ae
	goto e
c:
	cZ = i(m.ExcTag)
	et = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if c0 != 1 {
		goto ak
	}
	bf = 0
	*I(p.Add(a, v(u(c))+72)) = bf
	*B(p.Add(a, v(u(c))+76)) = b(bf)
	c1 = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, c1)
	a = m.M
ak:
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(et)
		m.ExcPending = 1
	}
	goto a
l:
	ah = 0
	if q != -5 {
		y = ah
		goto g
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[8]))), 0, 1))))
	if cJ != 112 {
		y = ah
		goto g
	}
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[9]))), 0, 1))))
	if cK != 108 {
		y = ah
		goto g
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[10]))), 0, 1))))
	if cL == 95 {
		goto al
	}
	bb = 0
am:
	y = bb
g:
	if y == 0 {
		goto r
	}
	cM = *I(p.Add(a, u(f)))
	ai = 0
	aj = Fn64572(m, cM, 512, ai, ai)
	a = m.M
	if aj == ai {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = y
	cN = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = cN
r:
	cO = *I(p.Add(a, u(f)))
	ak = 0
	bc = Fn64572(m, cO, 128, ak, ak)
	a = m.M
	if bc == ak {
		goto an
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = 619
an:
	G = 35
ao:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[11]))), 0, 1))))
	if bd == 47 {
		goto s
	}
	if bd == 92 {
		goto s
	}
	al = -1
	be = G + al
	if be != al {
		G = be
		goto ao
	}
	am = al
ap:
	cP = *I(p.Add(a, u(f)))
	an = 0
	ao = Fn64572(m, cP, 64, an, an)
	a = m.M
	if ao == an {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 34 - am
	*I(p.Add(a, u(ao))) = am + 508540
aq:
	cQ = *I(p.Add(a, u(f)))
	ap = 0
	aq = Fn64572(m, cQ, 256, ap, ap)
	a = m.M
	if aq == ap {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = 3
	*I(p.Add(a, u(aq))) = 259219
ar:
	cR = *I(p.Add(a, v(u(c))+64))
	cS = Fn9694(m, c+60)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+4)) = cS
	*I(p.Add(a, u(c))) = cR
	cU = Fn9627(m, f, 10045, c)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto t
	}
	goto aj
al:
	bb = 305676
	goto am
t:
	cW = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = Fn9629(m, f)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto c
s:
	am = G
	goto ap
p:
	t = *I(p.Add(a, v(u(l))+12))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bt == 0 {
		goto as
	}
	bu = 0
	*I(p.Add(a, u(t))) = bu
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4))) = bu
	bv = 18399584
	*I(p.Add(a, v(u(t))+8)) = bv
	*I(p.Add(a, v(u(t))+4)) = bv
	dz = *I(p.Add(a, v(u(t))+16))
	*I(p.Add(a, v(u(t))+12)) = dz
	aE = bt
at:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Fn9058(m, aE)
	a = m.M
	if bw != 0 {
		aE = bw
		goto at
	}
as:
	dA = i(*B(p.Add(a, u(d))))
	if dA&15 != 0 {
		goto au
	}
	bx = 0
	dB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(bx), base.Ui32(i(10))))
	if dB == bx {
		goto av
	}
au:
	dC = Fn9547(m, d, 0)
	a = m.M
av:
	by = 350913
	*I(p.Add(a, v(u(d))+100)) = by
	dD = 0
	*B(p.Add(a, v(u(d))+108)) = b(dD)
	*J(p.Add(a, v(u(d))+92)) = 3173980832481
	*I(p.Add(a, v(u(d))+104)) = by
	dE = *I(p.Add(a, v(u(d))+28))
	dF = Fn9550(m, d)
	a = m.M
	if dE == 1 {
		goto H
	}
	goto b
ac:
	c8 = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, bh, 9272)
	a = m.M
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
ad:
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	*J(p.Add(a, v(u(d))+112)) = ew + 1
	goto p
q:
	au = 0
	if s != -5 {
		A = au
		goto h
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[8]))), 0, 1))))
	if dm != 112 {
		A = au
		goto h
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[9]))), 0, 1))))
	if dn != 108 {
		A = au
		goto h
	}
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[10]))), 0, 1))))
	if do == 95 {
		goto aw
	}
	bp = 0
ax:
	A = bp
h:
	if A == 0 {
		goto u
	}
	dp = *I(p.Add(a, u(g)))
	av = 0
	aw = Fn64572(m, dp, 512, av, av)
	a = m.M
	if aw == av {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = A
	dq = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = dq
u:
	dr = *I(p.Add(a, u(g)))
	ax = 0
	bq = Fn64572(m, dr, 128, ax, ax)
	a = m.M
	if bq == ax {
		goto ay
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8))) = 704
ay:
	H = 35
az:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+i(k[11]))), 0, 1))))
	if br == 47 {
		goto v
	}
	if br == 92 {
		goto v
	}
	ay = -1
	bs = H + ay
	if bs != ay {
		H = bs
		goto az
	}
	az = ay
aA:
	ds = *I(p.Add(a, u(g)))
	aA = 0
	aB = Fn64572(m, ds, 64, aA, aA)
	a = m.M
	if aB == aA {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = 34 - az
	*I(p.Add(a, u(aB))) = az + 508540
aB:
	dt = *I(p.Add(a, u(g)))
	aC = 0
	aD = Fn64572(m, dt, 256, aC, aC)
	a = m.M
	if aD == aC {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = 11
	*I(p.Add(a, u(aD))) = 248767
aC:
	*I(p.Add(a, v(u(c))+16)) = bi
	du = Fn9627(m, g, 10053, c+16)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto aD
	}
	goto ab
aw:
	bp = 305676
	goto ax
aD:
	dw = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dx = Fn9629(m, g)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	{
		m.ExcTag = u(dw)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
v:
	az = H
	goto aA
o:
	aH = 0
	if w != -5 {
		C = aH
		goto i
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[8]))), 0, 1))))
	if dU != 112 {
		C = aH
		goto i
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[9]))), 0, 1))))
	if dV != 108 {
		C = aH
		goto i
	}
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[10]))), 0, 1))))
	if dW == 95 {
		goto aE
	}
	bD = 0
aF:
	C = bD
i:
	if C == 0 {
		goto w
	}
	dX = *I(p.Add(a, u(h)))
	aI = 0
	aJ = Fn64572(m, dX, 512, aI, aI)
	a = m.M
	if aJ == aI {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = C
	dY = Fn9478(m, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4))) = dY
w:
	dZ = *I(p.Add(a, u(h)))
	aK = 0
	bE = Fn64572(m, dZ, 128, aK, aK)
	a = m.M
	if bE == aK {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8))) = 624
aG:
	K = 35
aH:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+i(k[11]))), 0, 1))))
	if bF == 47 {
		goto x
	}
	if bF == 92 {
		goto x
	}
	aL = -1
	bG = K + aL
	if bG != aL {
		K = bG
		goto aH
	}
	aM = aL
aI:
	d0 = *I(p.Add(a, u(h)))
	aN = 0
	aO = Fn64572(m, d0, 64, aN, aN)
	a = m.M
	if aO == aN {
		goto aJ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4))) = 34 - aM
	*I(p.Add(a, u(aO))) = aM + 508540
aJ:
	d1 = *I(p.Add(a, u(h)))
	aP = 0
	aQ = Fn64572(m, d1, 256, aP, aP)
	a = m.M
	if aQ == aP {
		goto aK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4))) = 3
	*I(p.Add(a, u(aQ))) = 259219
aK:
	d2 = Fn9627(m, h, 10052, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto aL
	}
	d7 = Fn9629(m, h)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+892))
	if L == 0 {
		goto b
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, d9)
	a = m.M
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Fn9058(m, ea)
	a = m.M
	Fn9018(m, L, 24)
	a = m.M
	goto b
aE:
	bD = 305676
	goto aF
aL:
	d4 = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d5 = Fn9629(m, h)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(d4)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
x:
	aM = K
	goto aI
W:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	if ei == 0 {
		goto aM
	}
	aS = d + 44
aN:
	bI++
	if bI&16383 == 0 {
		base.SpinRelax()
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	ej = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aS, i(0), 4))), base.Ui32(aT), base.Ui32(aT+1)))
	if aT != ej {
		goto aN
	}
	ek = Fn9368(m, aS, 2147483647)
	a = m.M
aM:
	goto X
}
func Fn39323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var du, dv, c, d, dw, az, dx, dy, bm, bn, aA, dz, dA, dB, dC, bo i
	var dD, bp, s, dE, dF, bq, br, dG, dH, dI, dJ, bs, W, dK, bt, X i
	var Y, bu, dL, Z, dM, dN, dO, dP, dQ, dR, bv, aa, dS, bw, ab, dT i
	var bx, ac, dU, by, ad, dV, bz, ae, dW, bA, af, dX, dY, bB, dZ, bC i
	var bD, d0, ag, d1, d2, d3, d4, d5, d6, d7, d8, H, d9, ea, ah, bE i
	var K, aB, eb, ec, ed, ee, ef, eg, eh, ei, bF, ai, ej, bG, aj, bH i
	var bI, ek, el, bJ, bK, em, ak, en, eo, ep, eq, er, es, et, eu, L i
	var ev, ew, al, bL, N, aC, ex, ey, ez, eA, eB, eC, eD, eE, bM, am i
	var eF, bN, an, bO, bP, eG, eH, bQ, bR, eI, bS, aD, bT, bU, e, O i
	var bV, aE, bW, aF, eJ, eK, eL, eM, ao, x, eN, ap, eO, eP, eQ, eR i
	var eS, eT, eU, eV, eW, eX, P, eY, eZ, e0, e1, e2, e3, e4, e5, e6 i
	var e7, e8, Q, aq, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, R, fj i
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, bX, bY, fu, fv, aG, bZ i
	var fw, g, t, fx, fy, fz, fA, k, aH, b0, b1, y, aI, aJ, fB, fC i
	var b2, fD, b3, b4, aK, fE, fF, fG, fH, aL, b5, b6, fI, fJ, fK, b7 i
	var b8, aM, fL, fM, b9, ca, fN, fO, cb, fP, fQ, fR, fS, l, aN, cc i
	var cd, z, aO, aP, fT, fU, ce, fV, cf, cg, aQ, fW, fX, fY, fZ, aR i
	var ch, ci, f0, f1, f2, cj, ck, aS, f3, f4, cl, cm, f5, f6, cn, f7 i
	var f8, f9, ga, n, aT, co, cp, A, aU, aV, gb, gc, cq, gd, cr, cs i
	var aW, ge, gf, gg, gh, aX, ct, cu, gi, gj, gk, cv, cw, aY, gl, gm i
	var cx, cy, gn, gp, cz, gq, gr, gs, gt, gu, gv, cA, aZ, cB, cC, f i
	var S, cD, a0, cE, a1, gw, gx, gy, gz, ar, C, gA, as, gB, gC, gD i
	var gE, gF, gG, gH, gI, gJ, gK, T, gL, gM, gN, gO, gP, gQ, gR, gS i
	var gT, U, at, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, V, g4, g5 i
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, cF, a2, hh, h, w i
	var hi, hj, hk, hl, o, a3, cG, cH, D, a4, a5, hm, hn, cI, ho, cJ i
	var cK, a6, hp, hq, hr, hs, au, cL, cM, ht, hu, hv, hw, cN, cO, hx i
	var cP, a7, cQ, cR, hy, hz, cS, hA, hB, hC, hD, q, a8, cT, cU, E i
	var a9, ba, hE, hF, cV, hG, cW, cX, bb, hH, hI, hJ, hK, av, cY, cZ i
	var hL, hM, hN, hO, c0, c1, hP, c2, bc, c3, c4, hQ, hR, c5, hS, hT i
	var hU, hV, r, bd, c6, c7, F, be, bf, hW, hX, c8, hY, c9, da, bg i
	var hZ, h0, h1, h2, aw, db, dc, h3, h4, h5, h6, dd, de, h7, df, bh i
	var dg, dh, h8, h9, di, ia, ib, ic, id, dj, ax, ie, dk, ay, ig, ih i
	var dl, bi, ii, dm, dn, bj, bk, do, dp, dq, G i
	var bl, dr, ij, ik, il, im, ds, dt, in j
	_ = dG
	du = 0
	dv = m.G0
	c = dv - 176
	m.G0 = c
	d = Fn29445(m, c+10)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(du)
	dw = i(*B(p.Add(a, v(u(d))+9)))
	if dw != 0 {
		goto R
	}
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = az
	bl = 0
	*J(p.Add(a, v(u(c))+48)) = bl
	*I(p.Add(a, v(u(c))+44)) = l1
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = az
	*J(p.Add(a, v(u(c))+116)) = bl
	*I(p.Add(a, v(u(c))+112)) = az
	*J(p.Add(a, v(u(c))+104)) = bl
	Fn35506(m, l0, c+63, c+116, c+9, 0, 10)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto e
	}
	Fn35506(m, l1, c+63, c+104, c+9, 1, 10)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+84)) = l1
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, v(u(c))+76)) = l0
	*I(p.Add(a, v(u(c))+72)) = 0
	bm = *I(p.Add(a, v(u(c))+116))
	bn = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+100)) = c + 36
	*I(p.Add(a, v(u(c))+96)) = c + 48
	*I(p.Add(a, v(u(c))+92)) = c + 63
	aA = c + 9
	*I(p.Add(a, v(u(c))+88)) = aA
	*I(p.Add(a, v(u(c))+68)) = aA
	*I(p.Add(a, v(u(c))+64)) = aA
	dz = base.I32_div_s(bn-bm, i(88))
	if u(dz) < 17 {
		goto t
	}
	dA = *I(p.Add(a, v(u(c))+108))
	dB = *I(p.Add(a, v(u(c))+104))
	dC = base.I32_div_s(dA-dB, i(88))
	if u(dC) < 17 {
		goto t
	}
	bo = 0
	*I(p.Add(a, v(u(c))+28)) = bo
	dr = 0
	*J(p.Add(a, v(u(c))+20)) = dr
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = bo
	*J(p.Add(a, v(u(c))+164)) = dr
	dD = m.G0
	bp = 32
	s = dD - bp
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(s))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = c + 128
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = s
	*I(p.Add(a, v(u(s))+20)) = s + 8
	Fn29462(m, s+16)
	a = m.M
	m.G0 = s + bp
	Fn29289(m, c+116, c+128, c+20, c+68)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto p
	}
	Fn29289(m, c+104, c+128, c+164, c+68)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto p
	}
	bq = c + 68
	br = c + 64
	dG = Fn39437(m, c+128, c+20, c+164, 0, c+72, bq, br, bq, br)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto p
	}
	dT = m.G0
	bx = 16
	ac = dT - bx
	m.G0 = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4))) = c + 164
	Fn29485(m, ac+12)
	a = m.M
	m.G0 = ac + bx
	dU = m.G0
	by = 16
	ad = dU - by
	m.G0 = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4))) = c + 20
	Fn29485(m, ad+12)
	a = m.M
	m.G0 = ad + by
u:
	dV = m.G0
	bz = 16
	ae = dV - bz
	m.G0 = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4))) = c + 104
	Fn29451(m, ae+12)
	a = m.M
	m.G0 = ae + bz
	dW = m.G0
	bA = 16
	af = dW - bA
	m.G0 = af
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4))) = c + 116
	Fn29451(m, af+12)
	a = m.M
	m.G0 = af + bA
	dX = i(*B(p.Add(a, v(u(d))+9)))
	if dX != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = l1
	*I(p.Add(a, v(u(c))+72)) = d
	dY = i(*B(p.Add(a, u(d))))
	bB = 70
	dZ = i(*B(p.Add(a, v(u(d))+3)))
	*I(p.Add(a, v(u(c))+84)) = base.B2i32(dY != bB) & base.B2i32(dZ&255 != bB)
	bC = *I(p.Add(a, v(u(c))+52))
	bD = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+76)) = c + 9
	if bD != bC {
		goto S
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ag = d0
T:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ag == d1 {
		goto v
	}
	d2 = Fn39439(m, c+72, ag)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		ag = ag + 44
		goto T
	}
v:
	el = i(*B(p.Add(a, v(u(d))+9)))
	if el != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+32)) = 2
	*I(p.Add(a, v(u(c))+28)) = l0
	*I(p.Add(a, v(u(c))+20)) = d
	bJ = *I(p.Add(a, v(u(c))+52))
	bK = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+24)) = c + 9
	if bK != bJ {
		goto U
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ak = em
V:
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if ak == en {
		goto w
	}
	eo = Fn39415(m, c+20, ak)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		ak = ak + 44
		goto V
	}
w:
	eH = i(*B(p.Add(a, v(u(d))+9)))
	if eH != 0 {
		goto b
	}
	bQ = *I(p.Add(a, v(u(c))+48))
	bR = *I(p.Add(a, v(u(c))+52))
	if bQ == bR {
		goto b
	}
	eI = m.G0
	bS = 16
	aD = eI - bS
	m.G0 = aD
	Fn37205(m, bQ, bR, aD+15)
	a = m.M
	m.G0 = aD + bS
	ds = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 134, 8))) = ds
	*J(p.Add(a, v(u(c))+128)) = ds
	bT = *I(p.Add(a, v(u(c))+48))
	bU = *I(p.Add(a, v(u(c))+52))
	if bT == bU {
		goto f
	}
	e = bT
W:
	if e == bU {
		goto X
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(O+-5) < 4294967292 {
		goto Y
	}
	bV = c + 128
	aE = e + 36
	bW = 1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	if aF == 0 {
		ao = bW
		goto x
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if eJ != eK {
		ao = bW
		goto x
	}
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	ao = base.B2i32(eL != eM)
x:
	*I(p.Add(a, u(bV))) = aE
	x = *I(p.Add(a, v(u(c))+132))
	if x == 0 {
		goto y
	}
	eN = i(*B(p.Add(a, v(u(c))+141)))
	if eN != 1 {
		goto Z
	}
	if ao != 0 {
		goto aa
	}
	ap = 0
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if eO != eP {
		P = ap
		goto g
	}
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if eQ != eR {
		P = ap
		goto g
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if eS == eT {
		goto ab
	}
	eU = Fn29699(m, e+56)
	a = m.M
	if eU == 0 {
		P = ap
		goto g
	}
	eV = *I(p.Add(a, v(u(x))+48))
	eW = *I(p.Add(a, v(u(e))+48))
	if eV+1 != eW {
		P = ap
		goto g
	}
ab:
	eX = Fn29651(m, x, e)
	a = m.M
	P = eX
g:
	if P != 0 {
		goto ac
	}
aa:
	eY = 1
	*B(p.Add(a, v(u(d))+9)) = b(eY)
ad:
	eZ = 0
	*B(p.Add(a, v(u(c))+141)) = b(eZ)
Z:
	e0 = i(*B(p.Add(a, v(u(c))+140)))
	if e0 == 0 {
		goto y
	}
	if ao != 0 {
		goto ae
	}
af:
	Q = *I(p.Add(a, v(u(c))+132))
	aq = 0
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if e9 != fa {
		R = aq
		goto h
	}
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 44, 4)))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if fb != fc {
		R = aq
		goto h
	}
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if fd == fe {
		goto ag
	}
	ff = Fn29699(m, e+56)
	a = m.M
	if ff == 0 {
		R = aq
		goto h
	}
	fg = *I(p.Add(a, v(u(Q))+48))
	fh = *I(p.Add(a, v(u(e))+48))
	if fg+1 != fh {
		R = aq
		goto h
	}
ag:
	fi = Fn29651(m, Q, e)
	a = m.M
	R = fi
h:
	if R != 0 {
		goto ah
	}
ae:
	fj = i(*B(p.Add(a, u(d))))
	if 247 < u((fj+-58)&255) {
		goto ai
	}
	fk = 50
	*B(p.Add(a, u(d))) = b(fk)
ai:
	fl = i(*B(p.Add(a, v(u(d))+3)))
	if 246 < u((fl+-58)&255) {
		goto z
	}
	fm = 49
	*B(p.Add(a, v(u(d))+3)) = b(fm)
z:
	fn = 0
	*B(p.Add(a, v(u(c))+140)) = b(fn)
y:
	switch O + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
q:
	*I(p.Add(a, v(u(c))+136)) = O
	*I(p.Add(a, v(u(c))+132)) = e
Y:
	fr = i(*B(p.Add(a, v(u(d))+9)))
	if fr == 0 {
		e = e + 144
		goto W
	}
f:
	fs = i(*B(p.Add(a, v(u(d))+9)))
	if fs != 0 {
		goto b
	}
	ft = i(*B(p.Add(a, u(d))))
	bX = 70
	bY = base.B2i32(ft != bX)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = bY
	*I(p.Add(a, v(u(c))+140)) = d
	fu = 0
	*B(p.Add(a, v(u(c))+136)) = b(fu)
	*I(p.Add(a, v(u(c))+132)) = l1
	*I(p.Add(a, v(u(c))+128)) = l0
	fv = i(*B(p.Add(a, v(u(d))+3)))
	*I(p.Add(a, v(u(c))+144)) = c + 9
	if fv == bX {
		goto aj
	}
	*I(p.Add(a, v(u(c))+148)) = bY | 4
aj:
	aG = *I(p.Add(a, v(u(c))+48))
	bZ = *I(p.Add(a, v(u(c))+52))
	if aG == bZ {
		goto C
	}
	Fn39440(m, c+128, aG)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	g = aG
ak:
	t = g + 144
	if t == bZ {
		goto al
	}
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	if fx != fy {
		goto am
	}
	fz = *I(p.Add(a, v(u(g))+44))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	if fz == fA {
		goto D
	}
	k = c + 128
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	b0 = 6
	if aH&b0 == b0 {
		goto i
	}
	b1 = 0
	y = g
	aI = b1
	aJ = b1
an:
	if y == t {
		goto ao
	}
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch fB + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
i:
	fQ = *I(p.Add(a, v(u(g))+44))
	fR = *I(p.Add(a, v(u(g))+188))
	Fn39442(m, c+128, t, fQ+1, fR)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
D:
	ga = i(*B(p.Add(a, v(u(c))+136)))
	if ga == 0 {
		g = t
		goto ak
	}
C:
	gs = i(*B(p.Add(a, v(u(d))+9)))
	if gs != 0 {
		goto b
	}
	gt = *I(p.Add(a, v(u(c))+48))
	gu = *I(p.Add(a, v(u(c))+52))
	gv = m.G0
	cA = 16
	aZ = gv - cA
	m.G0 = aZ
	Fn37206(m, gt, gu, aZ+15)
	a = m.M
	m.G0 = aZ + cA
	dt = 0
	*J(p.Add(a, v(u(c))+134)) = dt
	*J(p.Add(a, v(u(c))+128)) = dt
	cB = *I(p.Add(a, v(u(c))+48))
	cC = *I(p.Add(a, v(u(c))+52))
	if cB == cC {
		goto r
	}
	f = cB
ar:
	if f == cC {
		goto as
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if u(S+-5) < 4294967292 {
		goto at
	}
	cD = c + 128
	a0 = f + 92
	cE = 1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	if a1 == 0 {
		ar = cE
		goto E
	}
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if gw != gx {
		ar = cE
		goto E
	}
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	ar = base.B2i32(gy != gz)
E:
	*I(p.Add(a, u(cD))) = a0
	C = *I(p.Add(a, v(u(c))+132))
	if C == 0 {
		goto F
	}
	gA = i(*B(p.Add(a, v(u(c))+141)))
	if gA != 1 {
		goto au
	}
	if ar != 0 {
		goto av
	}
	as = 0
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if gB != gC {
		T = as
		goto j
	}
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 100, 4)))
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	if gD != gE {
		T = as
		goto j
	}
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if gF == gG {
		goto aw
	}
	gH = Fn29699(m, f+112)
	a = m.M
	if gH == 0 {
		T = as
		goto j
	}
	gI = *I(p.Add(a, v(u(C))+104))
	gJ = *I(p.Add(a, v(u(f))+104))
	if gI+1 != gJ {
		T = as
		goto j
	}
aw:
	gK = Fn29651(m, C, f)
	a = m.M
	T = gK
j:
	if base.B2i32(S == 1)&T != 0 {
		goto ax
	}
av:
	gL = 0
	*B(p.Add(a, v(u(c))+141)) = b(gL)
au:
	gM = i(*B(p.Add(a, v(u(c))+140)))
	if gM == 0 {
		goto F
	}
	if ar != 0 {
		goto ay
	}
az:
	U = *I(p.Add(a, v(u(c))+132))
	at = 0
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 96, 4)))
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if gU != gV {
		V = at
		goto k
	}
	gW = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 100, 4)))
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	if gW != gX {
		V = at
		goto k
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 104, 4)))
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if gY == gZ {
		goto aA
	}
	g0 = Fn29699(m, f+112)
	a = m.M
	if g0 == 0 {
		V = at
		goto k
	}
	g1 = *I(p.Add(a, v(u(U))+104))
	g2 = *I(p.Add(a, v(u(f))+104))
	if g1+1 != g2 {
		V = at
		goto k
	}
aA:
	g3 = Fn29651(m, U, f)
	a = m.M
	V = g3
k:
	if V != 0 {
		goto aB
	}
ay:
	g4 = i(*B(p.Add(a, u(d))))
	if 247 < u((g4+-58)&255) {
		goto aC
	}
	g5 = 50
	*B(p.Add(a, u(d))) = b(g5)
aC:
	g6 = i(*B(p.Add(a, v(u(d))+1)))
	if 246 < u((g6+-58)&255) {
		goto aD
	}
	g7 = 49
	*B(p.Add(a, v(u(d))+1)) = b(g7)
aD:
	g8 = 1
	*B(p.Add(a, v(u(d))+9)) = b(g8)
aE:
	g9 = 0
	*B(p.Add(a, v(u(c))+140)) = b(g9)
F:
	switch S + -1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
s:
	*I(p.Add(a, v(u(c))+136)) = S
	*I(p.Add(a, v(u(c))+132)) = f
at:
	hd = i(*B(p.Add(a, v(u(d))+9)))
	if hd == 0 {
		f = f + 144
		goto ar
	}
r:
	he = i(*B(p.Add(a, v(u(d))+9)))
	if he != 0 {
		goto b
	}
	hf = i(*B(p.Add(a, u(d))))
	*I(p.Add(a, v(u(c))+140)) = d
	hg = 0
	*B(p.Add(a, v(u(c))+136)) = b(hg)
	*I(p.Add(a, v(u(c))+132)) = l0
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+148)) = base.B2i32(hf != 70) | 2
	cF = *I(p.Add(a, v(u(c))+52))
	a2 = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+144)) = c + 9
	if a2 == cF {
		goto b
	}
	Fn39444(m, c+128, a2)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	h = a2
aF:
	w = h + 144
	if w == cF {
		goto aG
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 240, 4)))
	if hi != hj {
		goto aH
	}
	hk = *I(p.Add(a, v(u(h))+100))
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 244, 4)))
	if hk == hl {
		goto I
	}
	o = c + 128
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	cG = 6
	if a3&cG == cG {
		goto l
	}
	cH = 0
	D = h
	a4 = cH
	a5 = cH
aI:
	if D == w {
		goto aJ
	}
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(D+32)), 0, 4)))
	switch hm + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
l:
	hB = *I(p.Add(a, v(u(h))+100))
	hC = *I(p.Add(a, v(u(h))+244))
	Fn39446(m, c+128, w, hB+1, hC)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
I:
	hV = i(*B(p.Add(a, v(u(c))+136)))
	if hV == 0 {
		h = w
		goto aF
	}
b:
	ie = m.G0
	dk = 16
	ay = ie - dk
	m.G0 = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4))) = c + 48
	Fn37207(m, ay+12)
	a = m.M
	m.G0 = ay + dk
R:
	ig = i(*B(p.Add(a, v(u(d))+9)))
	if ig != 0 {
		G = 0
		goto c
	}
	ih = Fn39368(m, d)
	a = m.M
	if ih != 0 {
		G = 1
		goto c
	}
	dl = i(*B(p.Add(a, v(u(d))+1)))
	bi = 255
	ii = i(*B(p.Add(a, v(u(d))+2)))
	dm = ii & bi
	dn = 70
	bj = i(*B(p.Add(a, v(u(d))+5)))
	bk = (base.B2i32(dl == 84) | base.B2i32(u((dl+-48)&bi) < 10)) & base.B2i32(dm == dn) & base.B2i32(bj&bi == dn)
	if bk != 0 {
		G = bk
		goto c
	}
	if dm != 70 {
		G = bk
		goto c
	}
	do = i(*B(p.Add(a, v(u(d))+3)))
	if base.B2i32(do != 84)&base.B2i32(9 < u((do+-48)&255)) != 0 {
		goto aM
	}
	if bj&255 == 70 {
		G = 1
		goto c
	}
aM:
	dp = i(*B(p.Add(a, v(u(d))+4)))
	dq = 255
	G = (base.B2i32(dp == 84) | base.B2i32(u((dp+-48)&dq) < 10)) & base.B2i32(bj&dq == 70)
c:
	m.G0 = c + 176
	return G
a:
	ic = i(m.ExcTag)
	in = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	id = m.G0
	dj = 16
	ax = id - dj
	m.G0 = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4))) = c + 48
	Fn37207(m, ax+12)
	a = m.M
	m.G0 = ax + dj
	{
		m.ExcTag = u(ic)
		m.ExcVals[0] = v(in)
		m.ExcPending = 1
	}
	return 0
e:
	dQ = i(m.ExcTag)
	ik = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dR = m.G0
	bv = 16
	aa = dR - bv
	m.G0 = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4))) = c + 104
	Fn29451(m, aa+12)
	a = m.M
	m.G0 = aa + bv
	dS = m.G0
	bw = 16
	ab = dS - bw
	m.G0 = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4))) = c + 116
	Fn29451(m, ab+12)
	a = m.M
	m.G0 = ab + bw
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(ik)
		m.ExcPending = 1
	}
	goto a
t:
	Y = bm
	bu = bn
aN:
	if Y == bu {
		goto u
	}
	dL = *I(p.Add(a, v(u(c))+104))
	Z = dL
aO:
	dM = *I(p.Add(a, v(u(c))+108))
	if Z == dM {
		goto aP
	}
	dN = Fn39438(m, c+72, Y, Z)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto e
	}
	if dN != 0 {
		Z = Z + 88
		goto aO
	}
	goto u
p:
	dI = i(m.ExcTag)
	ij = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dJ = m.G0
	bs = 16
	W = dJ - bs
	m.G0 = W
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = c + 164
	Fn29485(m, W+12)
	a = m.M
	m.G0 = W + bs
	dK = m.G0
	bt = 16
	X = dK - bt
	m.G0 = X
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = c + 20
	Fn29485(m, X+12)
	a = m.M
	m.G0 = X + bt
	{
		m.ExcTag = u(dI)
		m.ExcVals[0] = v(ij)
		m.ExcPending = 1
	}
	goto e
aP:
	dP = *I(p.Add(a, v(u(c))+120))
	Y = Y + 88
	bu = dP
	goto aN
S:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 44, 4)))
	d6 = m.T0[d5].(func(*base.Module, i) i)(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 0
	*B(p.Add(a, v(u(c))+20)) = b(d8)
	H = Fn13838(m, c+128, d6, c+20)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ah = bD
aQ:
	if ah != bC {
		goto aR
	}
	bE = 0
	K = bE
	aB = bE
aS:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if u(eb) <= u(K) {
		goto J
	}
	ec = *I(p.Add(a, u(H)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec+i(u(K)>>3)&536870908)), 0, 4)))
	if i(u(ed)>>(uint(K)%32))&1 != 0 {
		goto aT
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ef = Fn39439(m, c+72, ee+aB)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto aU
	}
	if ef == 0 {
		goto J
	}
aT:
	K = K + 1
	aB = aB + 44
	goto aS
aR:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ah+40)), 0, 4)))
	bI = ea + i(u(bH)>>3)&536870908
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	*I(p.Add(a, u(bI))) = i(j(i(1)<<(uint(bH)%32)) | j(ek))
	ah = ah + 144
	goto aQ
J:
	ej = m.G0
	bG = 16
	aj = ej - bG
	m.G0 = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = H
	Fn29780(m, aj+12)
	a = m.M
	m.G0 = aj + bG
	goto v
aU:
	eh = i(m.ExcTag)
	il = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ei = m.G0
	bF = 16
	ai = ei - bF
	m.G0 = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4))) = H
	Fn29780(m, ai+12)
	a = m.M
	m.G0 = ai + bF
	{
		m.ExcTag = u(eh)
		m.ExcVals[0] = v(il)
		m.ExcPending = 1
	}
	goto a
U:
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 44, 4)))
	es = m.T0[er].(func(*base.Module, i) i)(m, l1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 1))) = b(eu)
	L = Fn13838(m, c+128, es, c+164)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	al = bK
aV:
	if al != bJ {
		goto aW
	}
	bL = 0
	N = bL
	aC = bL
aX:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if u(ex) <= u(N) {
		goto K
	}
	ey = *I(p.Add(a, u(L)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey+i(u(N)>>3)&536870908)), 0, 4)))
	if i(u(ez)>>(uint(N)%32))&1 != 0 {
		goto aY
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	eB = Fn39415(m, c+20, eA+aC)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto aZ
	}
	if eB == 0 {
		goto K
	}
aY:
	N = N + 1
	aC = aC + 44
	goto aX
aW:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(al+96)), 0, 4)))
	bP = ew + i(u(bO)>>3)&536870908
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	*I(p.Add(a, u(bP))) = i(j(i(1)<<(uint(bO)%32)) | j(eG))
	al = al + 144
	goto aV
K:
	eF = m.G0
	bN = 16
	an = eF - bN
	m.G0 = an
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4))) = L
	Fn29780(m, an+12)
	a = m.M
	m.G0 = an + bN
	goto w
aZ:
	eD = i(m.ExcTag)
	im = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eE = m.G0
	bM = 16
	am = eE - bM
	m.G0 = am
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4))) = L
	Fn29780(m, am+12)
	a = m.M
	m.G0 = am + bM
	{
		m.ExcTag = u(eD)
		m.ExcVals[0] = v(im)
		m.ExcPending = 1
	}
	goto a
B:
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if fp == 2 {
		goto q
	}
	fq = 1
	*B(p.Add(a, v(u(c))+140)) = b(fq)
	goto q
A:
	fo = 1
	*B(p.Add(a, v(u(c))+141)) = b(fo)
	goto q
ah:
	if O == 2 {
		goto B
	}
	goto z
X:
	e2 = i(*B(p.Add(a, v(u(c))+141)))
	if e2 != 1 {
		goto a0
	}
	e3 = 1
	*B(p.Add(a, v(u(d))+9)) = b(e3)
a0:
	e4 = i(*B(p.Add(a, v(u(c))+140)))
	if e4 != 1 {
		goto f
	}
	e5 = i(*B(p.Add(a, u(d))))
	if 247 < u((e5+-58)&255) {
		goto a1
	}
	e6 = 50
	*B(p.Add(a, u(d))) = b(e6)
a1:
	e7 = i(*B(p.Add(a, v(u(d))+3)))
	if 246 < u((e7+-58)&255) {
		goto f
	}
	e8 = 49
	*B(p.Add(a, v(u(d))+3)) = b(e8)
	goto f
a2:
	e1 = i(*B(p.Add(a, v(u(c))+140)))
	if e1 != 0 {
		goto af
	}
	goto A
ac:
	if O == 1 {
		goto a2
	}
	goto ad
al:
	n = c + 128
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	co = 6
	if aT&co == co {
		goto m
	}
	cp = 0
	A = g
	aU = cp
	aV = cp
a3:
	if A == t {
		goto a4
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(A+32)), 0, 4)))
	switch gb + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
m:
	Fn39443(m, c+128, g)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto C
am:
	l = c + 128
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	cc = 6
	if aN&cc == cc {
		goto n
	}
	cd = 0
	z = g
	aO = cd
	aP = cd
a7:
	if z == t {
		goto a8
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(z+32)), 0, 4)))
	switch fT + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
n:
	Fn39443(m, c+128, g)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	Fn39440(m, c+128, t)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto D
ao:
	if aI&1 == 0 {
		aM = aH
		goto bb
	}
	aK = *I(p.Add(a, v(u(k))+12))
	fE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if 247 < u((fE+-58)&255) {
		aL = aK
		b5 = aH
		goto bc
	}
	fF = 50
	*B(p.Add(a, u(aK))) = b(fF)
	fG = *I(p.Add(a, v(u(k))+12))
	fH = *I(p.Add(a, v(u(k))+20))
	aL = fG
	b5 = fH
bc:
	b6 = b5 | 1
	*I(p.Add(a, v(u(k))+20)) = b6
	fI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 3, 1))))
	if 246 < u((fI+-58)&255) {
		b7 = b6
		goto bd
	}
	fJ = 49
	*B(p.Add(a, v(u(aL))+3)) = b(fJ)
	fK = *I(p.Add(a, v(u(k))+20))
	b7 = fK
bd:
	b8 = b7 | 4
	*I(p.Add(a, v(u(k))+20)) = b8
	aM = b8
bb:
	if aJ&1 == 0 {
		ca = aM
		goto be
	}
	fL = *I(p.Add(a, v(u(k))+12))
	fM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(fL)), 9, 1))) = b(fM)
	b9 = aM | 2
	*I(p.Add(a, v(u(k))+20)) = b9
	ca = b9
be:
	if ca == 7 {
		cb = 1
		goto bf
	}
	fN = *I(p.Add(a, v(u(k))+12))
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(fN)), 9, 1))))
	cb = fO
bf:
	fP = cb & 1
	*B(p.Add(a, v(u(k))+8)) = b(fP)
	goto i
L:
	y = y + 144
	aI = b3
	aJ = b4
	goto an
ap:
	b2 = 1
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	if fD != b2 {
		goto i
	}
	b3 = aI
	b4 = b2
	goto L
aq:
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	if fC == 2 {
		b3 = 1
		b4 = aJ
		goto L
	}
	goto i
a8:
	if aO&1 == 0 {
		aS = aN
		goto bg
	}
	aQ = *I(p.Add(a, v(u(l))+12))
	fW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if 247 < u((fW+-58)&255) {
		aR = aQ
		ch = aN
		goto bh
	}
	fX = 50
	*B(p.Add(a, u(aQ))) = b(fX)
	fY = *I(p.Add(a, v(u(l))+12))
	fZ = *I(p.Add(a, v(u(l))+20))
	aR = fY
	ch = fZ
bh:
	ci = ch | 1
	*I(p.Add(a, v(u(l))+20)) = ci
	f0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 3, 1))))
	if 246 < u((f0+-58)&255) {
		cj = ci
		goto bi
	}
	f1 = 49
	*B(p.Add(a, v(u(aR))+3)) = b(f1)
	f2 = *I(p.Add(a, v(u(l))+20))
	cj = f2
bi:
	ck = cj | 4
	*I(p.Add(a, v(u(l))+20)) = ck
	aS = ck
bg:
	if aP&1 == 0 {
		cm = aS
		goto bj
	}
	f3 = *I(p.Add(a, v(u(l))+12))
	f4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f3)), 9, 1))) = b(f4)
	cl = aS | 2
	*I(p.Add(a, v(u(l))+20)) = cl
	cm = cl
bj:
	if cm == 7 {
		cn = 1
		goto bk
	}
	f5 = *I(p.Add(a, v(u(l))+12))
	f6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f5)), 9, 1))))
	cn = f6
bk:
	f7 = cn & 1
	*B(p.Add(a, v(u(l))+8)) = b(f7)
	goto n
M:
	z = z + 144
	aO = cf
	aP = cg
	goto a7
a9:
	ce = 1
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(z+88)), 0, 4)))
	if fV != ce {
		goto n
	}
	cf = aO
	cg = ce
	goto M
ba:
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(z+88)), 0, 4)))
	if fU == 2 {
		cf = 1
		cg = aP
		goto M
	}
	goto n
a4:
	if aU&1 == 0 {
		aY = aT
		goto bl
	}
	aW = *I(p.Add(a, v(u(n))+12))
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if 247 < u((ge+-58)&255) {
		aX = aW
		ct = aT
		goto bm
	}
	gf = 50
	*B(p.Add(a, u(aW))) = b(gf)
	gg = *I(p.Add(a, v(u(n))+12))
	gh = *I(p.Add(a, v(u(n))+20))
	aX = gg
	ct = gh
bm:
	cu = ct | 1
	*I(p.Add(a, v(u(n))+20)) = cu
	gi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 3, 1))))
	if 246 < u((gi+-58)&255) {
		cv = cu
		goto bn
	}
	gj = 49
	*B(p.Add(a, v(u(aX))+3)) = b(gj)
	gk = *I(p.Add(a, v(u(n))+20))
	cv = gk
bn:
	cw = cv | 4
	*I(p.Add(a, v(u(n))+20)) = cw
	aY = cw
bl:
	if aV&1 == 0 {
		cy = aY
		goto bo
	}
	gl = *I(p.Add(a, v(u(n))+12))
	gm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(gl)), 9, 1))) = b(gm)
	cx = aY | 2
	*I(p.Add(a, v(u(n))+20)) = cx
	cy = cx
bo:
	if cy == 7 {
		cz = 1
		goto bp
	}
	gn = *I(p.Add(a, v(u(n))+12))
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(gn)), 9, 1))))
	cz = gp
bp:
	gq = cz & 1
	*B(p.Add(a, v(u(n))+8)) = b(gq)
	goto m
N:
	A = A + 144
	aU = cr
	aV = cs
	goto a3
a5:
	cq = 1
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(A+88)), 0, 4)))
	if gd != cq {
		goto m
	}
	cr = aU
	cs = cq
	goto N
a6:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(A+88)), 0, 4)))
	if gc == 2 {
		cr = 1
		cs = aV
		goto N
	}
	goto m
H:
	hb = *I(p.Add(a, v(u(f))+32))
	if hb == 2 {
		goto s
	}
	hc = 1
	*B(p.Add(a, v(u(c))+140)) = b(hc)
	goto s
G:
	ha = 1
	*B(p.Add(a, v(u(c))+141)) = b(ha)
	goto s
aB:
	if S == 2 {
		goto H
	}
	goto aE
as:
	gO = i(*B(p.Add(a, v(u(c))+140)))
	if gO != 1 {
		goto r
	}
	gP = i(*B(p.Add(a, u(d))))
	if 247 < u((gP+-58)&255) {
		goto bq
	}
	gQ = 50
	*B(p.Add(a, u(d))) = b(gQ)
bq:
	gR = i(*B(p.Add(a, v(u(d))+1)))
	if 246 < u((gR+-58)&255) {
		goto br
	}
	gS = 49
	*B(p.Add(a, v(u(d))+1)) = b(gS)
br:
	gT = 1
	*B(p.Add(a, v(u(d))+9)) = b(gT)
	goto r
ax:
	gN = i(*B(p.Add(a, v(u(c))+140)))
	if gN != 0 {
		goto az
	}
	goto G
aG:
	r = c + 128
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	c6 = 6
	if bd&c6 == c6 {
		goto d
	}
	c7 = 0
	F = h
	be = c7
	bf = c7
bs:
	if F == w {
		goto bt
	}
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(F+32)), 0, 4)))
	switch hW + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
d:
	Fn39447(m, c+128, h)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
aH:
	q = c + 128
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	cT = 6
	if a8&cT == cT {
		goto o
	}
	cU = 0
	E = h
	a9 = cU
	ba = cU
bw:
	if E == w {
		goto bx
	}
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(E+32)), 0, 4)))
	switch hE + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
o:
	Fn39447(m, c+128, h)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	Fn39444(m, c+128, w)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto I
aJ:
	if a4&1 == 0 {
		a7 = a3
		goto bA
	}
	a6 = *I(p.Add(a, v(u(o))+12))
	hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	if 247 < u((hp+-58)&255) {
		au = a6
		cL = a3
		goto bB
	}
	hq = 50
	*B(p.Add(a, u(a6))) = b(hq)
	hr = *I(p.Add(a, v(u(o))+12))
	hs = *I(p.Add(a, v(u(o))+20))
	au = hr
	cL = hs
bB:
	cM = cL | 1
	*I(p.Add(a, v(u(o))+20)) = cM
	ht = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))))
	if 246 < u((ht+-58)&255) {
		cN = au
		cO = cM
		goto bC
	}
	hu = 49
	*B(p.Add(a, v(u(au))+1)) = b(hu)
	hv = *I(p.Add(a, v(u(o))+20))
	hw = *I(p.Add(a, v(u(o))+12))
	cN = hw
	cO = hv
bC:
	hx = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 9, 1))) = b(hx)
	cP = cO | 4
	*I(p.Add(a, v(u(o))+20)) = cP
	a7 = cP
bA:
	if a5&1 == 0 {
		cR = a7
		goto bD
	}
	cQ = a7 | 2
	*I(p.Add(a, v(u(o))+20)) = cQ
	cR = cQ
bD:
	if cR == 7 {
		cS = 1
		goto bE
	}
	hy = *I(p.Add(a, v(u(o))+12))
	hz = i(*B(p.Add(a, base.MemoryEA(m, v(u(hy)), 9, 1))))
	cS = hz
bE:
	hA = cS & 1
	*B(p.Add(a, v(u(o))+8)) = b(hA)
	goto l
O:
	D = D + 144
	a4 = cJ
	a5 = cK
	goto aI
aK:
	cI = 1
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(D+88)), 0, 4)))
	if ho != cI {
		goto l
	}
	cJ = a4
	cK = cI
	goto O
aL:
	hn = *I(p.Add(a, base.MemoryEA(m, v(u(D+88)), 0, 4)))
	if hn == 2 {
		cJ = 1
		cK = a5
		goto O
	}
	goto l
bx:
	if a9&1 == 0 {
		bc = a8
		goto bF
	}
	bb = *I(p.Add(a, v(u(q))+12))
	hH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if 247 < u((hH+-58)&255) {
		av = bb
		cY = a8
		goto bG
	}
	hI = 50
	*B(p.Add(a, u(bb))) = b(hI)
	hJ = *I(p.Add(a, v(u(q))+12))
	hK = *I(p.Add(a, v(u(q))+20))
	av = hJ
	cY = hK
bG:
	cZ = cY | 1
	*I(p.Add(a, v(u(q))+20)) = cZ
	hL = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	if 246 < u((hL+-58)&255) {
		c0 = av
		c1 = cZ
		goto bH
	}
	hM = 49
	*B(p.Add(a, v(u(av))+1)) = b(hM)
	hN = *I(p.Add(a, v(u(q))+20))
	hO = *I(p.Add(a, v(u(q))+12))
	c0 = hO
	c1 = hN
bH:
	hP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 9, 1))) = b(hP)
	c2 = c1 | 4
	*I(p.Add(a, v(u(q))+20)) = c2
	bc = c2
bF:
	if ba&1 == 0 {
		c4 = bc
		goto bI
	}
	c3 = bc | 2
	*I(p.Add(a, v(u(q))+20)) = c3
	c4 = c3
bI:
	if c4 == 7 {
		c5 = 1
		goto bJ
	}
	hQ = *I(p.Add(a, v(u(q))+12))
	hR = i(*B(p.Add(a, base.MemoryEA(m, v(u(hQ)), 9, 1))))
	c5 = hR
bJ:
	hS = c5 & 1
	*B(p.Add(a, v(u(q))+8)) = b(hS)
	goto o
P:
	E = E + 144
	a9 = cW
	ba = cX
	goto bw
by:
	cV = 1
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 4)))
	if hG != cV {
		goto o
	}
	cW = a9
	cX = cV
	goto P
bz:
	hF = *I(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 4)))
	if hF == 2 {
		cW = 1
		cX = ba
		goto P
	}
	goto o
bt:
	if be&1 == 0 {
		bh = bd
		goto bK
	}
	bg = *I(p.Add(a, v(u(r))+12))
	hZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if 247 < u((hZ+-58)&255) {
		aw = bg
		db = bd
		goto bL
	}
	h0 = 50
	*B(p.Add(a, u(bg))) = b(h0)
	h1 = *I(p.Add(a, v(u(r))+12))
	h2 = *I(p.Add(a, v(u(r))+20))
	aw = h1
	db = h2
bL:
	dc = db | 1
	*I(p.Add(a, v(u(r))+20)) = dc
	h3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))))
	if 246 < u((h3+-58)&255) {
		dd = aw
		de = dc
		goto bM
	}
	h4 = 49
	*B(p.Add(a, v(u(aw))+1)) = b(h4)
	h5 = *I(p.Add(a, v(u(r))+20))
	h6 = *I(p.Add(a, v(u(r))+12))
	dd = h6
	de = h5
bM:
	h7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 9, 1))) = b(h7)
	df = de | 4
	*I(p.Add(a, v(u(r))+20)) = df
	bh = df
bK:
	if bf&1 == 0 {
		dh = bh
		goto bN
	}
	dg = bh | 2
	*I(p.Add(a, v(u(r))+20)) = dg
	dh = dg
bN:
	if dh == 7 {
		di = 1
		goto bO
	}
	h8 = *I(p.Add(a, v(u(r))+12))
	h9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h8)), 9, 1))))
	di = h9
bO:
	ia = di & 1
	*B(p.Add(a, v(u(r))+8)) = b(ia)
	goto d
Q:
	F = F + 144
	be = c9
	bf = da
	goto bs
bu:
	c8 = 1
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(F+88)), 0, 4)))
	if hY != c8 {
		goto d
	}
	c9 = be
	da = c8
	goto Q
bv:
	hX = *I(p.Add(a, base.MemoryEA(m, v(u(F+88)), 0, 4)))
	if hX == 2 {
		c9 = 1
		da = bf
		goto Q
	}
	goto d
	goto d
}
func Fn40302(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var a0, b, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, r, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, br, t i
	var bs, h, bt, c, aa, ab, e, w, bu, ac, bv, ad, bw, ae, af, ag i
	var bx, ah, ai, aj, x, ak, al, am, by, bz, an, bA, bB, ao, bC, ap i
	var o, y, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, z i
	var bQ, bR, bS, bT, bU, bV, bW, bX, aq, bY, bZ, b0, b1, A, b2, b3 i
	var b4, B, b5, k, b6, f, ar, as, g, C, b7, at, b8, au, b9, av i
	var aw, ax, ca, ay, az, aA, E, aB, aC, aD, cb, cc, aE, F, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, G, cm, cn, co, cp, cq, cr, cs, ct i
	var cu, H, cv, cw, cx, cy, cz, cA, cB, cC, cD, K, cE, cF, cG, cH i
	var cI, cJ, cK, cL, cM, L, cN, cO, cP, cQ, cR, cS, cT, cU, cV, N i
	var cW, cX, cY, cZ, c0, O, c1, c2, c3, c4, c5, c6, c7, aF, c8, aG i
	var q, c9, P, da, db, dc, dd, de, df, dg, dh, di, Q, dj, dk, dl i
	var dm, dn, do, dp, dq, dr, R, ds, dt, du, dv, dw, dx, dy, dz, dA i
	var S, dB, dC, dD, dE, dF, dG, dH, dI, dJ, T, dK, dL, dM, dN, dO i
	var dP, dQ, dR, dS, U, dT, dU, dV, dW, dX, dY, V, dZ, d0, d1, d2 i
	var d3, d4 i
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek j
	var el, em, en j
	var eo, ep, aH, eq, er, aI, l, aJ, aK, aL, aM, aN, aO, W, aP, X d
	var aQ, es, et, eu, ev, ew, n, aR, aS, aT, aU, aV, aW, Y, aX, Z d
	var aY, ex, aZ d
	a0 = m.G0
	b = a0 - 48
	m.G0 = b
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	switch a3 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	y = Fn9036(m, 20)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn29284(m, y, l1, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto n
	}
	Fn9040(m, y, 10755152, 16196)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9040(m, r, 10755152, 16196)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	V = Fn9036(m, 20)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn29284(m, V, l1, l2)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto q
	}
	Fn9040(m, V, 10755152, 16196)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn9040(m, U, 10755152, 16196)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn40307(m, l1, l2)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 12, 4)))
	dR = m.T0[dQ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	switch dR + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	U = Fn9036(m, 20)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn29284(m, U, l1, l2)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto t
	}
	goto r
u:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 12, 4)))
	dI = m.T0[dH].(func(*base.Module, i) i)(m, l2)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	switch dI + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	T = Fn9036(m, 20)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn29284(m, T, l1, l2)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto v
	}
	Fn9040(m, T, 10755152, 16196)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 12, 4)))
	dz = m.T0[dy].(func(*base.Module, i) i)(m, l2)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	switch dz + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	S = Fn9036(m, 20)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn29284(m, S, l1, l2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto x
	}
	Fn9040(m, S, 10755152, 16196)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 12, 4)))
	dq = m.T0[dp].(func(*base.Module, i) i)(m, l2)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	switch dq + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	R = Fn9036(m, 20)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn29284(m, R, l1, l2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto z
	}
	Fn9040(m, R, 10755152, 16196)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 12, 4)))
	dh = m.T0[dg].(func(*base.Module, i) i)(m, l2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	switch dh + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	Q = Fn9036(m, 20)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn29284(m, Q, l1, l2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto B
	}
	Fn9040(m, Q, 10755152, 16196)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	P = Fn9036(m, 20)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn29284(m, P, l1, l2)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto D
	}
	Fn9040(m, P, 10755152, 16196)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn9040(m, z, 10755152, 16196)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 48
	return aZ
m:
	bI = *I(p.Add(a, u(l1)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 12, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	switch bK + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	default:
	}
	F = Fn9036(m, 20)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn29284(m, F, l1, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto M
	}
	Fn9040(m, F, 10755152, 16196)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a5 = *I(p.Add(a, u(l1)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	switch a7 + -1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto s
	case 3:
		goto w
	case 4:
		goto y
	case 5:
		goto A
	case 6:
		goto u
	default:
		goto C
	}
a:
	return d(0)
O:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 12, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	switch bj + -1 {
	case 0, 2, 3, 4, 5, 6:
		goto b
	case 1:
		goto P
	default:
		goto p
	}
N:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	switch bb + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	r = Fn9036(m, 20)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn29284(m, r, l1, l2)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto o
	}
	bf = i(m.ExcTag)
	d5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(d5)
		m.ExcPending = 1
	}
	goto a
P:
	Fn40303(m, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn40303(m, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, u(l1)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 44, 4)))
	s = m.T0[bo].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, u(l2)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 44, 4)))
	t = m.T0[br].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = Fn40304(m, b+12, s, t)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = 0
Q:
	if c == s {
		goto R
	}
	aa = 0
	ab = (c + -1) << 3
	e = aa
	w = aa
S:
	if t != e {
		goto T
	}
	c = c + 1
	goto Q
R:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ao = 3
	es = *D(p.Add(a, base.MemoryEA(m, v(u(bA+bB*(t+-1)<<(uint(ao)%32)+s<<(uint(ao)%32)+-8)), 0, 8)))
	bC = m.G0
	ap = 16
	o = bC - ap
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = h
	Fn40331(m, o+12)
	a = m.M
	m.G0 = o + ap
	aZ = es
	goto e
T:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ac = bu + c*24
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ad = bv + w
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	ep = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	aH = base.F64_sub(eo, ep)
	eq = *D(p.Add(a, v(u(ac))+8))
	er = *D(p.Add(a, v(u(ad))+8))
	aI = base.F64_sub(eq, er)
	l = base.F64_sqrt(base.F64_add(base.F64_mul(aH, aH), base.F64_add(base.F64_mul(aI, aI), d(0))))
	if e|c != 0 {
		goto U
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8))) = l
c:
	e = e + 1
	w = w + 24
	goto S
U:
	if c != 0 {
		goto f
	}
	if e == 0 {
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = 3
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(ae+af*(e+-1)<<(uint(ag)%32))), 0, 8)))
	if base.F64_lt(aJ, l) != 0 {
		goto V
	}
	aK = aJ
W:
	*D(p.Add(a, base.MemoryEA(m, v(u(ae+af*e<<(uint(ag)%32))), 0, 8))) = aK
	goto c
f:
	if c == 0 {
		goto g
	}
	if e != 0 {
		goto g
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ah = bx + c<<3
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(ah+-8)), 0, 8)))
	if base.F64_lt(aL, l) != 0 {
		goto X
	}
	aM = aL
Y:
	*D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = aM
	goto c
V:
	aK = l
	goto W
g:
	if c == 0 {
		goto h
	}
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	x = 3
	ak = ai + aj*e<<(uint(x)%32)
	al = c << (uint(x) % 32)
	am = ai + aj*(e+-1)<<(uint(x)%32)
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(am+ab)), 0, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(ak+ab)), 0, 8)))
	if base.F64_lt(aN, aO) != 0 {
		goto Z
	}
	W = aO
aa:
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(am+al)), 0, 8)))
	if base.F64_lt(W, aP) != 0 {
		goto ab
	}
	X = aP
ac:
	if base.F64_lt(X, l) != 0 {
		goto ad
	}
	aQ = X
ae:
	*D(p.Add(a, base.MemoryEA(m, v(u(ak+al)), 0, 8))) = aQ
	goto c
X:
	aM = l
	goto Y
h:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	an = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(by+bz*e<<(uint(an)%32)+c<<(uint(an)%32))), 0, 8))) = -4586634745500139520
	goto c
Z:
	W = aN
	goto aa
ab:
	X = W
	goto ac
ad:
	aQ = l
	goto ae
n:
	bF = i(m.ExcTag)
	d6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, y)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(d6)
		m.ExcPending = 1
	}
	goto a
af:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	aF = 3
	ex = *D(p.Add(a, base.MemoryEA(m, v(u(c6+c7*(B+-1)<<(uint(aF)%32)+A<<(uint(aF)%32)+-8)), 0, 8)))
	c8 = m.G0
	aG = 16
	q = c8 - aG
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = k
	Fn40331(m, q+12)
	a = m.M
	m.G0 = q + aG
	aZ = ex
	goto e
ag:
	O = Fn9036(m, 20)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn29284(m, O, l1, l2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto ah
	}
	Fn9040(m, O, 10755152, 16196)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 12, 4)))
	cU = m.T0[cT].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	switch cU + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	N = Fn9036(m, 20)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn29284(m, N, l1, l2)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto ai
	}
	Fn9040(m, N, 10755152, 16196)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 12, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	switch cL + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	L = Fn9036(m, 20)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn29284(m, L, l1, l2)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto aj
	}
	Fn9040(m, L, 10755152, 16196)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	switch cC + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	K = Fn9036(m, 20)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn29284(m, K, l1, l2)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto ak
	}
	Fn9040(m, K, 10755152, 16196)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 12, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	switch ct + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	H = Fn9036(m, 20)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn29284(m, H, l1, l2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto al
	}
	Fn9040(m, H, 10755152, 16196)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 12, 4)))
	ck = m.T0[cj].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	switch ck + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	G = Fn9036(m, 20)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn29284(m, G, l1, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto am
	}
	Fn9040(m, G, 10755152, 16196)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 12, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	switch bW + -1 {
	case 0, 2, 3, 4, 5, 6:
		goto b
	case 1:
		goto an
	default:
		goto ag
	}
F:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	switch bO + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	z = Fn9036(m, 20)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn29284(m, z, l1, l2)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		goto E
	}
	bS = i(m.ExcTag)
	d7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, z)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(d7)
		m.ExcPending = 1
	}
	goto a
an:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(aq+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d8
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = d9
	Fn40306(m, l1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn40306(m, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, u(l1)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 44, 4)))
	A = m.T0[b1].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, u(l2)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 44, 4)))
	B = m.T0[b4].(func(*base.Module, i) i)(m, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = Fn40304(m, b+12, A, B)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	f = 0
ao:
	if f == A {
		goto af
	}
	ar = 0
	as = (f + -1) << 3
	g = ar
	C = ar
ap:
	if B == g {
		f = f + 1
		goto ao
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = b7 + f*24
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	au = b8 + C
	et = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	eu = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 8)))
	ev = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	ew = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	n = Fn40216(m, et, eu, ev, ew, b+32)
	a = m.M
	if g|f != 0 {
		goto aq
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8))) = n
d:
	g = g + 1
	C = C + 24
	goto ap
aq:
	if f != 0 {
		goto i
	}
	if g == 0 {
		goto i
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ax = 3
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(av+aw*(g+-1)<<(uint(ax)%32))), 0, 8)))
	if base.F64_lt(aR, n) != 0 {
		goto ar
	}
	aS = aR
as:
	*D(p.Add(a, base.MemoryEA(m, v(u(av+aw*g<<(uint(ax)%32))), 0, 8))) = aS
	goto d
i:
	if f == 0 {
		goto j
	}
	if g != 0 {
		goto j
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ay = ca + f<<3
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(ay+-8)), 0, 8)))
	if base.F64_lt(aT, n) != 0 {
		goto at
	}
	aU = aT
au:
	*D(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = aU
	goto d
ar:
	aS = n
	goto as
j:
	if f == 0 {
		goto k
	}
	if g == 0 {
		goto k
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	E = 3
	aB = az + aA*g<<(uint(E)%32)
	aC = f << (uint(E) % 32)
	aD = az + aA*(g+-1)<<(uint(E)%32)
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(aD+as)), 0, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(aB+as)), 0, 8)))
	if base.F64_lt(aV, aW) != 0 {
		goto av
	}
	Y = aW
aw:
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(aD+aC)), 0, 8)))
	if base.F64_lt(Y, aX) != 0 {
		goto ax
	}
	Z = aX
ay:
	if base.F64_lt(Z, n) != 0 {
		goto az
	}
	aY = Z
aA:
	*D(p.Add(a, base.MemoryEA(m, v(u(aB+aC)), 0, 8))) = aY
	goto d
at:
	aU = n
	goto au
k:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	aE = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(cb+cc*g<<(uint(aE)%32)+f<<(uint(aE)%32))), 0, 8))) = -4586634745500139520
	goto d
av:
	Y = aV
	goto aw
ax:
	Z = Y
	goto ay
az:
	aY = n
	goto aA
M:
	cf = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, F)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	goto a
am:
	co = i(m.ExcTag)
	eb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, G)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(eb)
		m.ExcPending = 1
	}
	goto a
al:
	cx = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, H)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	goto a
ak:
	cG = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, K)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto a
aj:
	cP = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, L)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
	goto a
ai:
	cY = i(m.ExcTag)
	ef = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, N)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(ef)
		m.ExcPending = 1
	}
	goto a
ah:
	c3 = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, O)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	goto a
D:
	dc = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, P)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto a
B:
	dl = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, Q)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	{
		m.ExcTag = u(dl)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto a
z:
	du = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, R)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	{
		m.ExcTag = u(du)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto a
x:
	dD = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, S)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	goto a
v:
	dM = i(m.ExcTag)
	el = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, T)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	{
		m.ExcTag = u(dM)
		m.ExcVals[0] = v(el)
		m.ExcPending = 1
	}
	goto a
t:
	dV = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, U)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	{
		m.ExcTag = u(dV)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
	goto a
q:
	d1 = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, V)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(en)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn40445(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var U, bH, c, bI, bJ, as, at, bK, bL, bM, bN, au, bO, av, f, bP i
	var bQ, bR, bS, bT, bU, aw, o, bV, ax, q, ay, r, bW, s, bX, bY i
	var bZ, b0, b1, b2, az, t, b3, aA, w, x, b4, b5, y, b6, b7, b8 i
	var aB, z, b9, aC, A, ca, aD, C, cb, aE, E, cc, F, cd, ce, G i
	var cf, cg, ch, l, ci, V, cj, ck, cl, cm, cn, W, co, cp, cq, cr i
	var cs, ct, cu, cv, aF, cw, aG, cx, cy, cz, cA, cB, cC, aH, aI, H i
	var aJ, cD, cE, aK, aL, cF, cG, cH, X, K, Y, cI, aM, cJ, cK, Z i
	var aN, cL, cM, aO, h, aP, cN, cO, cP, cQ, aa, ab, ac, ad, aQ, ae i
	var cR, aR, cS, aS, cT, aT, cU, aU, cV, af, ag, cW, cX, aV, aW, cY i
	var aX, ah, cZ, aY, aZ, a0, a1, c0, c1, L, a2, a3, a4, a5, a6, N i
	var a7, a8, ai, a9, c2, c3, ba, aj, bb, bc, c4, c5, bd, c6, be, c7 i
	var c8, bf, bg, bh, g, c9, da, db, dc, bi, bj, ak, al, dd, de, O i
	var am, df, P, bk, dg, bl, bm, bn, dh, di, bo, bp, bq, an, dj, br i
	var dk, dl, dm, bs, ao, dn, bt, bu, do, dp, Q, bv, bw, bx, R, by i
	var S, ap, dq, bz, dr, ds, aq, bA, dt i
	var n, bB, du, dv, dw, T, dx, dy, dz, dA, dB, dC, ar, dD, bC, dE j
	var bD, dF, e, dG, dH, dI, dJ, dK, dL, dM, dN, dO j
	var bE, dP, dQ, dR, dS, dT, bF, dU, dV, dW, bG, dX, dY, k d
	_, _, _, _, _, _, _, _ = bR, b7, cg, cu, cI, df, dl, dq
	U = 0
	n = 0
	bH = m.G0
	c = bH - 496
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = n
	*B(p.Add(a, v(u(c))+184)) = b(U)
	*I(p.Add(a, v(u(c))+224)) = U
	*J(p.Add(a, v(u(c))+216)) = n
	*I(p.Add(a, v(u(c))+208)) = U
	*J(p.Add(a, v(u(c))+200)) = n
	Fn40710(m, l0, c+216)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	Fn40446(m, l1, c+200, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4))) = l2
	*I(p.Add(a, v(u(c))+404)) = l1
	*I(p.Add(a, v(u(c))+400)) = 1
	*I(p.Add(a, v(u(c))+396)) = l0
	*I(p.Add(a, v(u(c))+392)) = 0
	as = *I(p.Add(a, v(u(c))+216))
	at = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = c + 184
	*I(p.Add(a, v(u(c))+416)) = c + 304
	*I(p.Add(a, v(u(c))+412)) = c + 476
	bK = base.I32_div_s(at-as, i(88))
	if u(bK) < 17 {
		goto g
	}
	bL = *I(p.Add(a, v(u(c))+204))
	bM = *I(p.Add(a, v(u(c))+200))
	bN = base.I32_div_s(bL-bM, i(88))
	if u(bN) < 17 {
		goto g
	}
	au = 0
	*I(p.Add(a, v(u(c))+384)) = au
	bB = 0
	*J(p.Add(a, v(u(c))+376)) = bB
	*I(p.Add(a, v(u(c))+368)) = au
	*J(p.Add(a, v(u(c))+360)) = bB
	bO = m.G0
	av = 32
	f = bO - av
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(f))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 232
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = f
	*I(p.Add(a, v(u(f))+20)) = f + 8
	Fn29462(m, f+16)
	a = m.M
	m.G0 = f + av
	Fn40379(m, c+216, c+232, c+376)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	Fn40379(m, c+200, c+232, c+360)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	bR = Fn40722(m, c+232, c+376, c+360, 0, c+392)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	b8 = m.G0
	aB = 16
	z = b8 - aB
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = c + 360
	Fn29485(m, z+12)
	a = m.M
	m.G0 = z + aB
	b9 = m.G0
	aC = 16
	A = b9 - aC
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = c + 376
	Fn29485(m, A+12)
	a = m.M
	m.G0 = A + aC
h:
	ca = m.G0
	aD = 16
	C = ca - aD
	m.G0 = C
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = c + 200
	Fn29451(m, C+12)
	a = m.M
	m.G0 = C + aD
	cb = m.G0
	aE = 16
	E = cb - aE
	m.G0 = E
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = c + 216
	Fn29451(m, E+12)
	a = m.M
	m.G0 = E + aE
	cc = i(*B(p.Add(a, v(u(c))+184)))
	F = c + 304
	Fn35328(m, F)
	a = m.M
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	ce = *I(p.Add(a, v(u(F))+4))
	G = ce
m:
	if G == cd {
		goto n
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9018(m, cf, 4000)
	a = m.M
	G = G + 4
	goto m
c:
	b1 = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = m.G0
	az = 16
	t = b2 - az
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = c + 200
	Fn29451(m, t+12)
	a = m.M
	m.G0 = t + az
	b3 = m.G0
	aA = 16
	w = b3 - aA
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = c + 216
	Fn29451(m, w+12)
	a = m.M
	m.G0 = w + aA
	x = c + 304
	Fn35328(m, x)
	a = m.M
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	b5 = *I(p.Add(a, v(u(x))+4))
	y = b5
o:
	if y == b4 {
		goto p
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9018(m, b6, 4000)
	a = m.M
	y = y + 4
	goto o
g:
	ay = at
	r = as
q:
	if r == ay {
		goto h
	}
	bW = *I(p.Add(a, v(u(c))+200))
	s = bW
r:
	bX = *I(p.Add(a, v(u(c))+204))
	if s == bX {
		goto s
	}
	bY = Fn40723(m, c+392, r, s)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	if bY != 0 {
		s = s + 88
		goto r
	}
	goto h
d:
	bT = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = m.G0
	aw = 16
	o = bU - aw
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = c + 360
	Fn29485(m, o+12)
	a = m.M
	m.G0 = o + aw
	bV = m.G0
	ax = 16
	q = bV - ax
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 376
	Fn29485(m, q+12)
	a = m.M
	m.G0 = q + ax
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto c
s:
	b0 = *I(p.Add(a, v(u(c))+220))
	ay = b0
	r = r + 88
	goto q
t:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
a:
	return d(0)
p:
	b7 = Fn35329(m, x)
	a = m.M
	goto t
u:
	bE = d(0)
	if cc != 0 {
		k = bE
		goto b
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = ch
v:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == ci {
		goto w
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	if V == cj {
		goto x
	}
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	*D(p.Add(a, v(u(c))+232)) = dP
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	*D(p.Add(a, v(u(c))+240)) = dQ
x:
	ck = Fn40677(m, c+232, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		l = l + 20
		goto v
	}
	k = bE
b:
	m.G0 = c + 496
	return k
n:
	cg = Fn35329(m, F)
	a = m.M
	goto u
w:
	cm = Fn40456(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 1 {
		goto y
	}
	W = c + 232
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = 0
	dw = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, u(W))) = dw
	Fn40665(m, W)
	a = m.M
	co = *I(p.Add(a, v(u(c))+240))
	dR = Fn40372(m, co, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	k = dR
	goto b
y:
	cq = Fn40450(m, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 1 {
		goto z
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	cu = Fn32111(m, c+232, cs, ct)
	a = m.M
	cv = *I(p.Add(a, v(u(c))+268))
	aF = *I(p.Add(a, v(u(c))+240))
	cw = *I(p.Add(a, v(u(c))+244))
	if aF == cw {
		goto A
	}
	aG = aF
B:
	dS = Fn40370(m, aG, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = dS
	goto b
z:
	cy = Fn40451(m, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn40458(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if u(cA) <= u(cy) {
		goto C
	}
	Fn40452(m, c+304, l1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aH = c + 224
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = T
	aI = c + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = T
	*J(p.Add(a, v(u(c))+219)) = T
	dx = *J(p.Add(a, u(aH)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+421)), 0, 8))) = dx
	*J(p.Add(a, v(u(c))+203)) = T
	dy = *J(p.Add(a, u(aI)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+437)), 0, 8))) = dy
	H = 0
	*B(p.Add(a, v(u(c))+412)) = b(H)
	*I(p.Add(a, v(u(c))+408)) = H
	*B(p.Add(a, v(u(c))+404)) = b(H)
	*I(p.Add(a, v(u(c))+400)) = H
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+396)) = aJ
	*I(p.Add(a, v(u(c))+392)) = aJ
	dz = *J(p.Add(a, v(u(c))+216))
	*J(p.Add(a, v(u(c))+413)) = dz
	dA = *J(p.Add(a, v(u(c))+200))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 429, 8))) = dA
	base.MemoryCopy(m, c+232, c+304, i(56))
	cD = Fn40496(m, c+304, c+392)
	a = m.M
	if cD^1 == 0 {
		goto i
	}
	Fn40494(m, c+232)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aK = c + 232
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 4)))
	if aL == cF {
		goto D
	}
	X = 0
j:
	if X == 0 {
		goto i
	}
	K = *I(p.Add(a, v(u(c))+312))
	Y = *I(p.Add(a, v(u(c))+320))
	cI = base.B2i32(K == Y)
	if K == Y {
		goto E
	}
	aM = c + 316
F:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	cK = *I(p.Add(a, v(u(c))+352))
	if K == Y {
		goto G
	}
	Z = K
H:
	*I(p.Add(a, v(u(c))+232)) = Z
	if cJ&1 != 0 {
		goto I
	}
	aN = 24
J:
	*I(p.Add(a, v(u(c))+236)) = Z + aN
	dT = Fn40664(m, c+232, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	k = dT
	goto b
A:
	aG = cv
	goto B
C:
	Fn32263(m, c+184, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+8))
	aj = c + 224
	bb = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bb
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = bC
	bc = c + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = bC
	*B(p.Add(a, v(u(c))+228)) = b(bb)
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = dE
	*I(p.Add(a, v(u(c))+220)) = ba
	*I(p.Add(a, v(u(c))+216)) = ba
	bD = *J(p.Add(a, v(u(c))+184))
	*J(p.Add(a, v(u(c))+168)) = bD
	*J(p.Add(a, v(u(c))+200)) = bD
	dF = *J(p.Add(a, v(u(c))+216))
	*J(p.Add(a, v(u(c))+152)) = dF
	c4 = Fn40662(m, c+168, c+152)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto K
	}
	bd = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+232)) = bd
	c6 = i(*B(p.Add(a, v(u(c))+212)))
	if c6 != 0 {
		goto L
	}
	be = 24
M:
	*I(p.Add(a, v(u(c))+236)) = bd + be
	dW = Fn40679(m, c+232, l1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	k = dW
	goto b
i:
	Fn32263(m, c+360, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l0))+8))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(c))+296)) = h
	*B(p.Add(a, v(u(c))+388)) = b(h)
	*I(p.Add(a, v(u(c))+384)) = h
	*I(p.Add(a, v(u(c))+380)) = aO
	*I(p.Add(a, v(u(c))+376)) = aO
	aP = c + 240
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(c+368)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = dB
	dC = *J(p.Add(a, v(u(c))+360))
	*J(p.Add(a, v(u(c))+232)) = dC
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 8))) = ar
	*J(p.Add(a, v(u(c))+448)) = ar
	*I(p.Add(a, v(u(c))+192)) = h
	*J(p.Add(a, v(u(c))+184)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 4))) = h
	base.MemoryCopy(m, c+64, c+304, i(56))
	base.MemoryCopy(m, c+8, c+392, i(56))
	cN = Fn40678(m, c+64, c+8, c+476, c+488, c+184)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+192)) = cN
	cP = *I(p.Add(a, v(u(c))+476))
	*I(p.Add(a, v(u(c))+184)) = cP
	cQ = *I(p.Add(a, v(u(c))+488))
	*I(p.Add(a, v(u(c))+188)) = cQ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 8))) = 0
	aa = 0
	ab = aa
	ac = aa
	ad = h
	aQ = 1
	ae = aa
N:
	cR = Fn32243(m, c+232, c+376)
	a = m.M
	if cR^1 == 0 {
		a3 = ab
		a4 = ac
		a5 = ad
		a6 = ae
		goto k
	}
	*I(p.Add(a, v(u(c))+484)) = 1
	aR = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+476)) = aR
	cS = i(*B(p.Add(a, v(u(c))+244)))
	if cS != 0 {
		goto O
	}
	aS = 24
P:
	*I(p.Add(a, v(u(c))+480)) = aR + aS
	Fn40505(m, c+184, c+476, c+488)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto e
	}
	aT = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+476)) = aT
	cU = i(*B(p.Add(a, v(u(c))+244)))
	if cU != 0 {
		goto Q
	}
	aU = 24
R:
	*I(p.Add(a, v(u(c))+480)) = aT + aU
	bF = Fn40506(m, c+488, c+476)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto e
	}
	dU = *D(p.Add(a, v(u(c))+464))
	if (aQ|base.F64_lt(bF, dU))&1 == 0 {
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		goto S
	}
	*D(p.Add(a, v(u(c))+464)) = bF
	af = *I(p.Add(a, v(u(c))+232))
	ag = *I(p.Add(a, v(u(c))+236))
	if af == ag {
		goto T
	}
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))) = b(cW)
	cX = *I(p.Add(a, u(aP)))
	*I(p.Add(a, v(u(c))+296)) = cX
T:
	aV = *I(p.Add(a, v(u(c))+492))
	aW = *I(p.Add(a, v(u(c))+488))
	cY = m.G0
	aX = 16
	ah = cY - aX
	m.G0 = ah
	cZ = Fn29441(m, c+464, c+448, ah+15)
	a = m.M
	m.G0 = ah + aX
	if cZ != 0 {
		a3 = af
		a4 = aW
		a5 = ag
		a6 = aV
		goto k
	}
	aY = af
	aZ = aW
	a0 = ag
	a1 = aV
S:
	Fn32230(m, c+232)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto e
	}
	ab = aY
	ac = aZ
	ad = a0
	aQ = 0
	ae = a1
	goto N
D:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if aL == cG {
		X = 1
		goto j
	}
	cH = Fn40499(m, c+240, c+400)
	a = m.M
	X = cH
	goto j
E:
	aM = c + 356
	goto F
G:
	Z = cK
	goto H
I:
	aN = 0
	goto J
k:
	N = c + 184
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if a7 == 0 {
		goto U
	}
	Fn40531(m, a7, N)
	a = m.M
	*I(p.Add(a, v(u(N))+8)) = 0
U:
	*J(p.Add(a, u(N))) = 0
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 1))) = b(a8)
	*I(p.Add(a, v(u(c))+244)) = a5
	*I(p.Add(a, v(u(c))+240)) = a3
	*I(p.Add(a, v(u(c))+236)) = a6
	*I(p.Add(a, v(u(c))+232)) = a4
	ai = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+248)) = ai
	if a8&1 != 0 {
		goto V
	}
	a9 = 24
W:
	*I(p.Add(a, v(u(c))+380)) = ai + a9
	*I(p.Add(a, v(u(c))+376)) = ai
	dV = Fn40506(m, c+232, c+376)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	k = dV
	goto b
e:
	c1 = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = c + 184
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if a2 == 0 {
		goto X
	}
	Fn40531(m, a2, L)
	a = m.M
	*I(p.Add(a, v(u(L))+8)) = 0
X:
	*J(p.Add(a, u(L))) = 0
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
O:
	aS = 0
	goto P
Q:
	aU = 0
	goto R
V:
	a9 = 0
	goto W
K:
	Fn40452(m, c+232, l1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bf = c + 384
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = e
	bg = c + 368
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+379)) = e
	*J(p.Add(a, v(u(c))+363)) = e
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+333)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+349)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+328)) = e
	g = 0
	*B(p.Add(a, v(u(c))+324)) = b(g)
	*I(p.Add(a, v(u(c))+320)) = g
	*J(p.Add(a, v(u(c))+344)) = e
	*J(p.Add(a, v(u(c))+304)) = e
	*J(p.Add(a, v(u(c))+309)) = e
	*B(p.Add(a, v(u(c))+412)) = b(g)
	*I(p.Add(a, v(u(c))+408)) = g
	*B(p.Add(a, v(u(c))+404)) = b(g)
	*I(p.Add(a, v(u(c))+400)) = g
	*I(p.Add(a, v(u(c))+396)) = bh
	*I(p.Add(a, v(u(c))+392)) = bh
	dG = *J(p.Add(a, u(bf)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+421)), 0, 8))) = dG
	dH = *J(p.Add(a, v(u(c))+376))
	*J(p.Add(a, v(u(c))+413)) = dH
	dI = *J(p.Add(a, u(bg)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+437)), 0, 8))) = dI
	dJ = *J(p.Add(a, v(u(c))+360))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 429, 8))) = dJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 8))) = e
	*J(p.Add(a, v(u(c))+296)) = e
	*I(p.Add(a, v(u(c))+484)) = g
	*J(p.Add(a, v(u(c))+476)) = e
	*I(p.Add(a, v(u(c))+448)) = g
	*I(p.Add(a, v(u(c))+464)) = g
	dK = *J(p.Add(a, u(bc)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = dK
	dL = *J(p.Add(a, v(u(c))+200))
	*J(p.Add(a, v(u(c))+136)) = dL
	dM = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = dM
	dN = *J(p.Add(a, v(u(c))+216))
	*J(p.Add(a, v(u(c))+120)) = dN
	c9 = Fn40663(m, c+136, c+120, c+448, c+464, c+476)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+484)) = c9
	db = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+476)) = db
	dc = *I(p.Add(a, v(u(c))+464))
	*I(p.Add(a, v(u(c))+480)) = dc
	*J(p.Add(a, v(u(c))+464)) = 0
	bi = 0
	bj = 1
	ak = bi
	al = bi
Y:
	dd = Fn40496(m, c+232, c+392)
	a = m.M
	if dd^1 == 0 {
		bw = ak
		bx = al
		goto l
	}
	de = *I(p.Add(a, v(u(c))+280))
	O = *I(p.Add(a, v(u(c))+240))
	am = *I(p.Add(a, v(u(c))+248))
	df = base.B2i32(O == am)
	if O == am {
		goto Z
	}
	P = O
aa:
	*I(p.Add(a, v(u(c))+448)) = P
	if O == am {
		goto ab
	}
	bk = c + 244
ac:
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	bl = 1
	*I(p.Add(a, v(u(c))+456)) = bl
	if dg&bl != 0 {
		goto ad
	}
	bm = 24
ae:
	bn = P + bm
	*I(p.Add(a, v(u(c))+452)) = bn
	Fn40505(m, c+476, c+448, c+464)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+452)) = bn
	*I(p.Add(a, v(u(c))+448)) = P
	bG = Fn40506(m, c+464, c+448)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto f
	}
	dX = *D(p.Add(a, v(u(c))+296))
	if (bj|base.F64_lt(bG, dX))&1 == 0 {
		bt = ak
		bu = al
		goto af
	}
	*D(p.Add(a, v(u(c))+296)) = bG
	bo = *I(p.Add(a, v(u(c))+464))
	bp = *I(p.Add(a, v(u(c))+468))
	bq = c + 304
	an = c + 232
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = dj
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4))) = br
	dk = *I(p.Add(a, u(an)))
	if br == dk {
		goto ag
	}
	dl = Fn40497(m, c+312, c+240)
	a = m.M
ag:
	dm = m.G0
	bs = 16
	ao = dm - bs
	m.G0 = ao
	dn = Fn29441(m, c+296, c+488, ao+15)
	a = m.M
	m.G0 = ao + bs
	if dn != 0 {
		bw = bp
		bx = bo
		goto l
	}
	bt = bp
	bu = bo
af:
	Fn40494(m, c+232)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto f
	}
	bj = 0
	ak = bt
	al = bu
	goto Y
L:
	be = 0
	goto M
l:
	R = c + 476
	by = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if by == 0 {
		goto ah
	}
	Fn40531(m, by, R)
	a = m.M
	*I(p.Add(a, v(u(R))+8)) = 0
ah:
	*J(p.Add(a, u(R))) = 0
	*I(p.Add(a, v(u(c))+236)) = bw
	*I(p.Add(a, v(u(c))+232)) = bx
	base.MemoryCopy(m, c+240, c+304, i(56))
	S = *I(p.Add(a, v(u(c))+248))
	ap = *I(p.Add(a, v(u(c))+256))
	dq = base.B2i32(S == ap)
	if S == ap {
		goto ai
	}
	bz = c + 252
aj:
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))))
	ds = *I(p.Add(a, v(u(c))+288))
	if S == ap {
		goto ak
	}
	aq = S
al:
	*I(p.Add(a, v(u(c))+392)) = aq
	if dr&1 != 0 {
		goto am
	}
	bA = 24
an:
	*I(p.Add(a, v(u(c))+396)) = aq + bA
	dY = Fn40506(m, c+232, c+392)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	k = dY
	goto b
f:
	dp = i(m.ExcTag)
	dO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = c + 476
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if bv == 0 {
		goto ao
	}
	Fn40531(m, bv, Q)
	a = m.M
	*I(p.Add(a, v(u(Q))+8)) = 0
ao:
	*J(p.Add(a, u(Q))) = 0
	{
		m.ExcTag = u(dp)
		m.ExcVals[0] = v(dO)
		m.ExcPending = 1
	}
	goto a
Z:
	P = de
	goto aa
ab:
	bk = c + 284
	goto ac
ad:
	bm = 0
	goto ae
ai:
	bz = c + 292
	goto aj
ak:
	aq = ds
	goto al
am:
	bA = 0
	goto an
}
func Fn42403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var gm, b, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB i
	var gC, gD, gE, gF, aV, df, gG, gH, aW, dg, gI, gJ, aX, dh, gK, gL i
	var aY, di, gM, gN, aZ, dj, gO, gP, a0, dk, gQ, dl, eB, eC, bP, a1 i
	var bQ, gR, eD, dm, eE, eF, eG, eH, dn, bR, eI, eJ, eK, do, bS, eL i
	var eM, dp, eN, eO, bT, gS, eP, dq, eQ, eR, eS, eT, dr, bU, eU, eV i
	var eW, ds, bV, eX, eY, dt, eZ, e0, bW, ao, a2, gT, gU, gV, gW, gX i
	var gY, gZ, g0, g1, a3, du, g2, g3, a4, dv, g4, g5, a5, dw, g6, g7 i
	var a6, dx, g8, t, e1, g9, a7, ha, a8, dy, hb, hc, a9, dz, hd, he i
	var ba, dA, hf, bX, w, hg, hh, bb, dB, hi, dC, e2, e3, bY, bc, bZ i
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy i
	var hz, hA, hB, hC, hD, e4, hE, hF, bd, dD, hG, hH, be, dE, hI, hJ i
	var bf, dF, hK, hL, bg, dG, hM, hN, bh, dH, hO, hP, bi, dI, hQ, dJ i
	var e5, e6, b0, bj, b1, hR, dK, e7, hS, aI, hT, e8, hU, hV, bk, dL i
	var hW, hX, bl, dM, hY, dN, e9, fa, b2, bm, b3, fb, P, hZ, h0, h1 i
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii i
	var bn, dO, ij, ik, bo, dP, il, im, bp, dQ, in, b4, dR, fc, fd, b5 i
	var bq, b6, io, br, dS, ip, iq, bs, dT, ir, is, bt, dU, it, iu, bu i
	var dV, iv, iw, bv, dW, ix, iy, bw, dX, iz, fe, dY, iA, iB, dZ, ff i
	var fg, b7, iC, iD, iE, iF, iG, aJ, iH, iI, iJ, iK, iL, iM, iN, iO i
	var ap, iP, iQ, fh, iR, iS, c, iT, d0, iU, iV, iW, aq, iX, iY, iZ i
	var fi i
	var x, i0, y, i1, i2, d1, i3, b8, b9, i4, i5, i6, i7, W, i8, ca d
	var cb, i9, ja, jb, jc, ad, z, jd, cc, cd, je, jf, jg, jh, ae, ji d
	var ce, cf, jj, jk, jl, jm, af, jn, cg, ch, jo, jp, jq, jr, ag, js d
	var ci, cj, jt, ju, jv, jw, ar, X, bx, jx, jy, jz, by, jA, d2, A d
	var fj, aK, aL, fk, fl, bz, ck, cl, bA, jB, aM, aN, fm, fn, bB, cm d
	var bC, Q, R, fo, l, fp, aO, fq, fr, bD, fs, d3, ft, fu, f, jC d
	var d4, n, aP, jD, jE, jF, jG, cn, d5, jH, co, cp, jI, jJ, jK, jL d
	var Y, jM, cq, cr, jN, jO, jP, jQ, ah, jR, jS, jT, jU, g, B, jV d
	var cs, ct, jW, jX, jY, jZ, ai, j0, C, j1, cu, cv, j2, j3, j4, j5 d
	var aj, j6, cw, cx, j7, j8, j9, ka, ak, Z, fv, T, fw, E, fx, fy d
	var fz, o, d6, cy, fA, fB, as, kb, cz, cA, kc, kd, ke, kf, at, aa d
	var bE, kg, kh, ki, bF, kj, d7, F, kk, kl, km, kn, ko, kp, kq, kr d
	var G, ks, kt, ku, cB, cC, kv, kw, kx, ky, al, H, kz, cD, cE, kA d
	var kB, kC, kD, au, K, kE, cF, cG, kF, kG, kH, kI, av, kJ, cH, cI d
	var kK, kL, kM, kN, aw, ab, kO, cJ, cK, kP, kQ, kR, kS, ax, kT, cL d
	var cM, kU, kV, kW, kX, ay, bG, kY, kZ, k0, bH, k1, d8, L, k2, d9 d
	var fC, cN, k3, h, k4, k5, k6, cO, cP, k7, k8, k9, la, am, lb, cQ d
	var cR, lc, ld, le, lf, an, bI, lg, lh, li, bJ, lj, ea, q, lk, ll d
	var lm, r, ln, cS, cT, lo, lp, lq, lr, az, ls, cU, cV, lt, lu, lv d
	var lw, aA, lx, cW, cX, ly, lz, lA, lB, aB, ac, fD, U, fE, N, fF d
	var fG, fH, s, eb, cY, fI, fJ, bK, fK, V, bL, lC, lD, lE, bM, lF d
	var ec, e, lG, cZ, c0, lH, lI, lJ, lK, aC, lL, c1, c2, lM, lN, lO d
	var lP, aD, aQ, lQ, c3, c4, lR, lS, lT, lU, aE, aR, lV, c5, c6, lW d
	var lX, lY, lZ, aF, O, l6, c7, c8, l7, l8, l9, ma, aG, aS, fL, fM d
	var fN, mb, c9, da, mc, md, me, mf, aH, fO, mg, mh, fP, fQ, fR, fS d
	var mi, fT, mj, mk, ml, mm d
	var fU, ed, bN, ee, aT, fV, fW, fX, fY, ef, fZ, f0, f1, eg, eh, ei j
	var f2, f3, ej, ek, db, el, f4, em, f5, bO, en, aU, f6, f7, f8, f9 j
	var eo, ga, gb, gc, ep, eq, er, gd, ge, es, et, dc, eu, gf, ev, gg j
	var ew, dd, gh, ex, gi, gj, ey, gk, ez, mn, de, gl, eA, mo, mp, mq j
	var mr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gR, gS, hl, hn, hp, hr, ht, hv, hx, hz, hB, ia, id, iF, iG, iH
	_, _, _, _, _ = iJ, iN, iR, iS, iY
	gm = m.G0
	b = gm - 256
	m.G0 = b
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	i0 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	base.MemoryCopy(m, b, l0+296, i(56))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	i1 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	gn = base.AtomicLoad32_8u(m, i(0), i(18373792))
	if gn&1 != 0 {
		goto T
	}
	gp = Fn8947(m, 18373792)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto b
	}
	if gp == 0 {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373784, 8))) = 4614256656552045848
	Fn8949(m, 18373792)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
T:
	gs = base.AtomicLoad32_8u(m, i(0), i(18373808))
	if gs&1 != 0 {
		goto U
	}
	gt = Fn8947(m, 18373808)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	if gt == 0 {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373800, 8))) = 4618760256179416344
	Fn8949(m, 18373808)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
U:
	gw = 0
	i2 = *D(p.Add(a, base.MemoryEA(m, 0, 18373784, 8)))
	gx = base.AtomicLoad32_8u(m, gw, i(18373824))
	if gx&1 != 0 {
		goto V
	}
	gy = Fn8947(m, 18373824)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto b
	}
	if gy == 0 {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373816, 8))) = 4614256656552045848
	Fn8949(m, 18373824)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
V:
	d1 = base.F64_add(i1, i2)
	gB = base.AtomicLoad32_8u(m, i(0), i(18373840))
	if gB&1 != 0 {
		goto W
	}
	gC = Fn8947(m, 18373840)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	if gC == 0 {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373832, 8))) = 4618760256179416344
	Fn8949(m, 18373840)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto b
	}
W:
	gF = m.G0
	aV = gF - 16
	m.G0 = aV
	df = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(df) {
		goto au
	}
	if u(df) < 1044816030 {
		W = d(1)
		goto i
	}
	i3 = Fn11982(m, x, d(0))
	a = m.M
	W = i3
i:
	m.G0 = aV + 16
	gH = m.G0
	aW = gH - 16
	m.G0 = aW
	dg = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(dg) {
		goto av
	}
	if u(dg) < 1045430272 {
		ad = y
		goto j
	}
	i8 = Fn11985(m, y, d(0), 0)
	a = m.M
	ad = i8
j:
	m.G0 = aW + 16
	z = base.F64_sub(i0, d1)
	gJ = m.G0
	aX = gJ - 16
	m.G0 = aX
	dh = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(dh) {
		goto aw
	}
	if u(dh) < 1044816030 {
		ae = d(1)
		goto k
	}
	jd = Fn11982(m, z, d(0))
	a = m.M
	ae = jd
k:
	m.G0 = aX + 16
	gL = m.G0
	aY = gL - 16
	m.G0 = aY
	di = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(di) {
		goto ax
	}
	if u(di) < 1045430272 {
		af = x
		goto l
	}
	ji = Fn11985(m, x, d(0), 0)
	a = m.M
	af = ji
l:
	m.G0 = aY + 16
	gN = m.G0
	aZ = gN - 16
	m.G0 = aZ
	dj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(dj) {
		goto ay
	}
	if u(dj) < 1044816030 {
		ag = d(1)
		goto m
	}
	jn = Fn11982(m, y, d(0))
	a = m.M
	ag = jn
m:
	m.G0 = aZ + 16
	gP = m.G0
	a0 = gP - 16
	m.G0 = a0
	dk = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(dk) {
		goto az
	}
	if u(dk) < 1045430272 {
		ar = z
		goto n
	}
	js = Fn11985(m, z, d(0), 0)
	a = m.M
	ar = js
n:
	m.G0 = a0 + 16
	X = base.F64_mul(W, ar)
	bx = base.F64_add(base.F64_mul(ae, base.F64_mul(W, ad)), base.F64_mul(af, ag))
	if base.F64_eq(bx, bx)&base.F64_eq(X, X) != 0 {
		goto aA
	}
	A = base.F64_add(X, bx)
c:
	gR = 0
	fj = *D(p.Add(a, base.MemoryEA(m, 0, 18373816, 8)))
	aK = base.F64_add(d1, A)
	aL = *D(p.Add(a, base.MemoryEA(m, 0, 18373832, 8)))
	bN = base.I64_reinterpret_f64(aL)
	ee = bN << 1
	if ee == 0 {
		goto X
	}
	if base.F64_ne(aL, aL) != 0 {
		goto X
	}
	aT = base.I64_reinterpret_f64(aK)
	eD = 2047
	dm = base.I32_wrap_i64(j(v(aT)>>52)) & eD
	if dm != eD {
		goto aB
	}
X:
	fk = base.F64_mul(aK, aL)
	bz = base.F64_div(fk, fk)
M:
	ck = bz
aC:
	if base.F64_gt(ck, fj) != 0 {
		goto aD
	}
	cl = ck
aE:
	if base.F64_lt(cl, base.F64_neg(fj)) == 0 {
		goto aF
	}
	cl = base.F64_add(aL, cl)
	goto aE
b:
	return
au:
	if !(u(df) < 2146435072) {
		W = base.F64_sub(x, x)
		goto i
	}
	gG = Fn11984(m, x, aV)
	a = m.M
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 8)))
	b9 = *D(p.Add(a, u(aV)))
	switch gG & 3 {
	default:
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	}
	i4 = Fn11982(m, b9, b8)
	a = m.M
	W = i4
	goto i
aI:
	i7 = Fn11985(m, b9, b8, 1)
	a = m.M
	W = i7
	goto i
aH:
	i6 = Fn11982(m, b9, b8)
	a = m.M
	W = base.F64_neg(i6)
	goto i
aG:
	i5 = Fn11985(m, b9, b8, 1)
	a = m.M
	W = base.F64_neg(i5)
	goto i
av:
	if !(u(dg) < 2146435072) {
		ad = base.F64_sub(y, y)
		goto j
	}
	gI = Fn11984(m, y, aW)
	a = m.M
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 8)))
	cb = *D(p.Add(a, u(aW)))
	switch gI & 3 {
	default:
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	}
	i9 = Fn11985(m, cb, ca, 1)
	a = m.M
	ad = i9
	goto j
aL:
	jc = Fn11982(m, cb, ca)
	a = m.M
	ad = base.F64_neg(jc)
	goto j
aK:
	jb = Fn11985(m, cb, ca, 1)
	a = m.M
	ad = base.F64_neg(jb)
	goto j
aJ:
	ja = Fn11982(m, cb, ca)
	a = m.M
	ad = ja
	goto j
aw:
	if !(u(dh) < 2146435072) {
		ae = base.F64_sub(z, z)
		goto k
	}
	gK = Fn11984(m, z, aX)
	a = m.M
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	cd = *D(p.Add(a, u(aX)))
	switch gK & 3 {
	default:
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	}
	je = Fn11982(m, cd, cc)
	a = m.M
	ae = je
	goto k
aO:
	jh = Fn11985(m, cd, cc, 1)
	a = m.M
	ae = jh
	goto k
aN:
	jg = Fn11982(m, cd, cc)
	a = m.M
	ae = base.F64_neg(jg)
	goto k
aM:
	jf = Fn11985(m, cd, cc, 1)
	a = m.M
	ae = base.F64_neg(jf)
	goto k
ax:
	if !(u(di) < 2146435072) {
		af = base.F64_sub(x, x)
		goto l
	}
	gM = Fn11984(m, x, aY)
	a = m.M
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	cf = *D(p.Add(a, u(aY)))
	switch gM & 3 {
	default:
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	}
	jj = Fn11985(m, cf, ce, 1)
	a = m.M
	af = jj
	goto l
aR:
	jm = Fn11982(m, cf, ce)
	a = m.M
	af = base.F64_neg(jm)
	goto l
aQ:
	jl = Fn11985(m, cf, ce, 1)
	a = m.M
	af = base.F64_neg(jl)
	goto l
aP:
	jk = Fn11982(m, cf, ce)
	a = m.M
	af = jk
	goto l
ay:
	if !(u(dj) < 2146435072) {
		ag = base.F64_sub(y, y)
		goto m
	}
	gO = Fn11984(m, y, aZ)
	a = m.M
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	ch = *D(p.Add(a, u(aZ)))
	switch gO & 3 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	jo = Fn11982(m, ch, cg)
	a = m.M
	ag = jo
	goto m
aU:
	jr = Fn11985(m, ch, cg, 1)
	a = m.M
	ag = jr
	goto m
aT:
	jq = Fn11982(m, ch, cg)
	a = m.M
	ag = base.F64_neg(jq)
	goto m
aS:
	jp = Fn11985(m, ch, cg, 1)
	a = m.M
	ag = base.F64_neg(jp)
	goto m
az:
	if !(u(dk) < 2146435072) {
		ar = base.F64_sub(z, z)
		goto n
	}
	gQ = Fn11984(m, z, a0)
	a = m.M
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 8)))
	cj = *D(p.Add(a, u(a0)))
	switch gQ & 3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	jt = Fn11985(m, cj, ci, 1)
	a = m.M
	ar = jt
	goto n
aX:
	jw = Fn11982(m, cj, ci)
	a = m.M
	ar = base.F64_neg(jw)
	goto n
aW:
	jv = Fn11985(m, cj, ci, 1)
	a = m.M
	ar = base.F64_neg(jv)
	goto n
aV:
	ju = Fn11982(m, cj, ci)
	a = m.M
	ar = ju
	goto n
aA:
	fU = base.I64_reinterpret_f64(bx)
	dl = base.I32_wrap_i64(j(v(fU) >> 32))
	eB = base.I32_wrap_i64(fU)
	if dl+-1072693248|eB == 0 {
		jx = Fn11980(m, X)
		a = m.M
		A = jx
		goto c
	}
	eC = i(u(dl)>>30) & 2
	ed = base.I64_reinterpret_f64(X)
	bP = eC | base.I32_wrap_i64(j(v(ed)>>63))
	a1 = base.I32_wrap_i64(j(v(ed)>>32)) & 2147483647
	if a1|base.I32_wrap_i64(ed) != 0 {
		goto aY
	}
	switch bP {
	default:
		d2 = X
	case 2:
		goto aZ
	case 3:
		goto a0
	}
Y:
	A = d2
	goto c
aY:
	bQ = dl & 2147483647
	if bQ|eB != 0 {
		goto a1
	}
	A = base.F64_copysign(d(1.5707963267948966), X)
	goto c
a0:
	A = d(-3.141592653589793)
	goto c
aZ:
	A = d(3.141592653589793)
	goto c
a1:
	if bQ != 2146435072 {
		goto a2
	}
	if a1 == 2146435072 {
		jy = *D(p.Add(a, base.MemoryEA(m, v(u(bP<<3)), 9826144, 8)))
		A = jy
		goto c
	}
	jA = *D(p.Add(a, base.MemoryEA(m, v(u(bP<<3)), 9826176, 8)))
	d2 = jA
	goto Y
a2:
	if a1 == 2146435072 {
		goto a3
	}
	if u(a1) <= u(bQ+67108864) {
		goto a4
	}
a3:
	A = base.F64_copysign(d(1.5707963267948966), X)
	goto c
a4:
	if eC == 0 {
		goto a5
	}
	if u(a1+67108864) < u(bQ) {
		by = d(0)
		goto a6
	}
a5:
	jz = Fn11980(m, base.F64_abs(base.F64_div(X, bx)))
	a = m.M
	by = jz
a6:
	switch bP {
	default:
		d2 = by
		goto Y
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
	}
	A = base.F64_add(base.F64_add(by, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
a8:
	A = base.F64_sub(d(3.141592653589793), base.F64_add(by, d(-1.2246467991473532e-16)))
	goto c
a7:
	A = base.F64_neg(by)
	goto c
aB:
	fV = aT << 1
	if v(ee) < v(fV) {
		goto a9
	}
	if fV == ee {
		goto ba
	}
	fl = aK
bb:
	bz = fl
	goto M
a9:
	eE = base.I32_wrap_i64(j(v(bN)>>52)) & 2047
	if dm != 0 {
		goto bc
	}
	eF = 0
	fW = aT << 12
	if fW < 0 {
		dn = eF
		goto bd
	}
	fX = fW
	eG = eF
be:
	eH = eG + -1
	fY = fX << 1
	if -1 < fY {
		fX = fY
		eG = eH
		goto be
	}
	dn = eH
bd:
	ef = aT << (uint(base.I64_extend_i32_u(1-dn)) % 64)
	bR = dn
bf:
	if eE != 0 {
		goto bg
	}
	eI = 0
	fZ = bN << 12
	if fZ < 0 {
		do = eI
		goto bh
	}
	f0 = fZ
	eJ = eI
bi:
	eK = eJ + -1
	f1 = f0 << 1
	if -1 < f1 {
		f0 = f1
		eJ = eK
		goto bi
	}
	do = eK
bh:
	eg = bN << (uint(base.I64_extend_i32_u(1-do)) % 64)
	bS = do
bj:
	if bR <= bS {
		ej = ef
		dp = bR
		goto Z
	}
	eh = ef
	eL = bR
bk:
	ei = eh - eg
	if ei < 0 {
		f2 = eh
		goto aa
	}
	if ei != 0 {
		f2 = ei
		goto aa
	}
	bz = base.F64_mul(aK, d(0))
	goto M
ba:
	fl = base.F64_mul(aK, d(0))
	goto bb
bc:
	ef = aT&4503599627370495 | 4503599627370496
	bR = dm
	goto bf
bg:
	eg = bN&4503599627370495 | 4503599627370496
	bS = eE
	goto bj
Z:
	ek = ej - eg
	if ek < 0 {
		db = ej
		goto ab
	}
	if ek != 0 {
		db = ek
		goto ab
	}
	bz = base.F64_mul(aK, d(0))
	goto M
bl:
	ej = f3
	dp = bS
	goto Z
aa:
	f3 = f2 << 1
	eM = eL + -1
	if bS < eM {
		eh = f3
		eL = eM
		goto bk
	}
	goto bl
ab:
	if v(db) <= 4503599627370495 {
		goto bm
	}
	bT = dp
	em = db
bn:
	if bT < 1 {
		goto bo
	}
	f5 = em + -4503599627370496 | base.I64_extend_i32_u(bT)<<52
bp:
	bz = base.F64_reinterpret_i64(f5 | aT&j(-9223372036854775807-1))
	goto M
bm:
	el = db
	eN = dp
bq:
	eO = eN + -1
	f4 = el << 1
	if v(el) < 2251799813685248 {
		el = f4
		eN = eO
		goto bq
	}
	bT = eO
	em = f4
	goto bn
bo:
	f5 = j(v(em) >> (uint(base.I64_extend_i32_u(1-bT)) % 64))
	goto bp
ac:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iX = i(m.ExcTag)
	mr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	iY = Fn15197(m, aq)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto b
	}
	{
		m.ExcTag = u(iX)
		m.ExcVals[0] = v(mr)
		m.ExcPending = 1
	}
	goto b
a:
	iT = i(m.ExcTag)
	mq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d0 = b + 76
	iU = i(*S(p.Add(a, base.MemoryEA(m, v(u(d0)), 11, 1))))
	if -1 < iU {
		goto br
	}
	iV = *I(p.Add(a, u(d0)))
	iW = *I(p.Add(a, v(u(d0))+8))
	Fn9018(m, iV, iW&2147483647)
	a = m.M
br:
	{
		m.ExcTag = u(iT)
		m.ExcVals[0] = v(mq)
		m.ExcPending = 1
	}
	aq = c
	goto h
bs:
	*J(p.Add(a, v(u(b))+64)) = 304942678581
	*I(p.Add(a, v(u(b))+60)) = 560141
	*I(p.Add(a, v(u(b))+56)) = 247452
	Fn41820(m, b+240, b+56)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto bt
	}
	goto ac
bu:
	lm = Fn42409(m)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		c = aI
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = t
	r = base.F64_mul(d4, d(36))
	ii = m.G0
	bn = ii - 16
	m.G0 = bn
	dO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(dO) {
		goto bv
	}
	if u(dO) < 1044816030 {
		az = d(1)
		goto o
	}
	ln = Fn11982(m, r, d(0))
	a = m.M
	az = ln
o:
	m.G0 = bn + 16
	ik = m.G0
	bo = ik - 16
	m.G0 = bo
	dP = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(dP) {
		goto bw
	}
	if u(dP) < 1045430272 {
		aA = r
		goto p
	}
	ls = Fn11985(m, r, d(0), 0)
	a = m.M
	aA = ls
p:
	m.G0 = bo + 16
	im = m.G0
	bp = im - 16
	m.G0 = bp
	dQ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(dQ) {
		goto bx
	}
	if u(dQ) < 1044816030 {
		aB = d(1)
		goto q
	}
	lx = Fn11982(m, n, d(0))
	a = m.M
	aB = lx
q:
	m.G0 = bp + 16
	ac = base.F64_sub(base.F64_mul(base.F64_mul(aA, am), aB), base.F64_mul(an, az))
	de = base.I64_reinterpret_f64(ac)
	b4 = base.I32_wrap_i64(j(v(de)>>32)) & 2147483647
	if u(b4) < 1072693248 {
		goto by
	}
	if b4+-1072693248|base.I32_wrap_i64(de) != 0 {
		goto bz
	}
	if -1 < de {
		goto bA
	}
	fD = d(3.141592653589793)
bB:
	bK = fD
N:
	fK = base.F64_add(base.F64_add(base.F64_add(r, h), bK), d(-3.141592653589793))
	V = base.F64_add(fK, fK)
	bL = base.F64_sub(base.F64_mul(base.F64_mul(g, d(0.8287977192909751)), g), base.F64_mul(V, d5))
	if base.F64_eq(bL, bL)&base.F64_eq(V, V) != 0 {
		goto bC
	}
	e = base.F64_add(V, bL)
d:
	io = m.G0
	br = io - 16
	m.G0 = br
	dS = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(dS) {
		goto bD
	}
	if u(dS) < 1045430272 {
		aC = e
		goto r
	}
	lG = Fn11985(m, e, d(0), 0)
	a = m.M
	aC = lG
r:
	m.G0 = br + 16
	iq = m.G0
	bs = iq - 16
	m.G0 = bs
	dT = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(dT) {
		goto bE
	}
	if u(dT) < 1044816030 {
		aD = d(1)
		goto s
	}
	lL = Fn11982(m, e, d(0))
	a = m.M
	aD = lL
s:
	m.G0 = bs + 16
	aQ = base.F64_mul(q, d(0.5))
	is = m.G0
	bt = is - 16
	m.G0 = bt
	dU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aQ))>>32)) & 2147483647
	if 1072243195 < u(dU) {
		goto bF
	}
	if u(dU) < 1045430272 {
		aE = aQ
		goto t
	}
	lQ = Fn11985(m, aQ, d(0), 0)
	a = m.M
	aE = lQ
t:
	m.G0 = bt + 16
	aR = base.F64_mul(as, d(0.5))
	iu = m.G0
	bu = iu - 16
	m.G0 = bu
	dV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aR))>>32)) & 2147483647
	if 1072243195 < u(dV) {
		goto bG
	}
	if u(dV) < 1045430272 {
		aF = aR
		goto u
	}
	lV = Fn11985(m, aR, d(0), 0)
	a = m.M
	aF = lV
u:
	m.G0 = bu + 16
	O = base.F64_add(e, base.F64_mul(lm, base.F64_convert_i32_s(aI)))
	iw = m.G0
	bv = iw - 16
	m.G0 = bv
	dW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(O))>>32)) & 2147483647
	if 1072243195 < u(dW) {
		goto bH
	}
	if u(dW) < 1044816030 {
		aG = d(1)
		goto v
	}
	l6 = Fn11982(m, O, d(0))
	a = m.M
	aG = l6
v:
	m.G0 = bv + 16
	aS = *D(p.Add(a, v(u(b))+24))
	fL = d(1.8207665630618057)
	fM = base.F64_mul(aF, base.F64_mul(base.F64_div(base.F64_div(base.F64_mul(g, d(0.9103832815309029)), base.F64_add(aD, base.F64_mul(aC, d5))), base.F64_mul(aE, fL)), fL))
	fN = base.F64_mul(aS, base.F64_mul(aG, fM))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = fN
	iy = m.G0
	bw = iy - 16
	m.G0 = bw
	dX = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(O))>>32)) & 2147483647
	if 1072243195 < u(dX) {
		goto bI
	}
	if u(dX) < 1045430272 {
		aH = O
		goto w
	}
	mb = Fn11985(m, O, d(0), 0)
	a = m.M
	aH = mb
w:
	m.G0 = bw + 16
	fO = base.F64_mul(aS, base.F64_mul(fM, aH))
	*D(p.Add(a, v(u(b))+56)) = fO
	fe = *I(p.Add(a, v(u(b))+52))
	if fe != 2 {
		goto bJ
	}
	dY = t + -1
	iA = base.I32_div_s(dY, i(5))
	if iA&-2147483647 != 1 {
		goto bK
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 4640537203540230144
	Fn42410(m, b+56, b+88)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		c = dY
		goto a
	}
bK:
	dZ = base.I32_rem_s(dY, i(20))
	ff = base.I32_div_s(base.I32_extend8_s(dZ), i(5))
	fg = ff & 255
	if u(fg) < 4 {
		goto bL
	}
	b7 = Fn41819(m, b+88, 0)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = 287762809202
	*I(p.Add(a, v(u(b))+244)) = 559951
	*I(p.Add(a, v(u(b))+240)) = 247452
	Fn41820(m, b7, b+240)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto bM
	}
	goto ac
aD:
	ck = base.F64_sub(ck, aL)
	goto aC
aF:
	gS = 0
	bA = *D(p.Add(a, k[13]))
	jB = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	aM = base.F64_add(bA, base.F64_sub(cl, base.F64_add(base.F64_sub(d1, bA), base.F64_sub(bA, jB))))
	aN = *D(p.Add(a, k[14]))
	bO = base.I64_reinterpret_f64(aN)
	en = bO << 1
	if en == 0 {
		goto ad
	}
	if base.F64_ne(aN, aN) != 0 {
		goto ad
	}
	aU = base.I64_reinterpret_f64(aM)
	eP = 2047
	dq = base.I32_wrap_i64(j(v(aU)>>52)) & eP
	if dq != eP {
		goto bN
	}
ad:
	fm = base.F64_mul(aM, aN)
	bB = base.F64_div(fm, fm)
O:
	cm = bB
bO:
	if base.F64_gt(cm, bA) != 0 {
		goto bP
	}
	bC = cm
bQ:
	if base.F64_lt(bC, base.F64_neg(bA)) == 0 {
		goto bR
	}
	bC = base.F64_add(aN, bC)
	goto bQ
bN:
	f6 = aU << 1
	if v(en) < v(f6) {
		goto bS
	}
	if f6 == en {
		goto bT
	}
	fn = aM
bU:
	bB = fn
	goto O
bS:
	eQ = base.I32_wrap_i64(j(v(bO)>>52)) & 2047
	if dq != 0 {
		goto bV
	}
	eR = 0
	f7 = aU << 12
	if f7 < 0 {
		dr = eR
		goto bW
	}
	f8 = f7
	eS = eR
bX:
	eT = eS + -1
	f9 = f8 << 1
	if -1 < f9 {
		f8 = f9
		eS = eT
		goto bX
	}
	dr = eT
bW:
	eo = aU << (uint(base.I64_extend_i32_u(1-dr)) % 64)
	bU = dr
bY:
	if eQ != 0 {
		goto bZ
	}
	eU = 0
	ga = bO << 12
	if ga < 0 {
		ds = eU
		goto b0
	}
	gb = ga
	eV = eU
b1:
	eW = eV + -1
	gc = gb << 1
	if -1 < gc {
		gb = gc
		eV = eW
		goto b1
	}
	ds = eW
b0:
	ep = bO << (uint(base.I64_extend_i32_u(1-ds)) % 64)
	bV = ds
b2:
	if bU <= bV {
		es = eo
		dt = bU
		goto ae
	}
	eq = eo
	eX = bU
b3:
	er = eq - ep
	if er < 0 {
		gd = eq
		goto af
	}
	if er != 0 {
		gd = er
		goto af
	}
	bB = base.F64_mul(aM, d(0))
	goto O
bT:
	fn = base.F64_mul(aM, d(0))
	goto bU
bV:
	eo = aU&4503599627370495 | 4503599627370496
	bU = dq
	goto bY
bZ:
	ep = bO&4503599627370495 | 4503599627370496
	bV = eQ
	goto b2
ae:
	et = es - ep
	if et < 0 {
		dc = es
		goto ag
	}
	if et != 0 {
		dc = et
		goto ag
	}
	bB = base.F64_mul(aM, d(0))
	goto O
b4:
	es = ge
	dt = bV
	goto ae
af:
	ge = gd << 1
	eY = eX + -1
	if bV < eY {
		eq = ge
		eX = eY
		goto b3
	}
	goto b4
ag:
	if v(dc) <= 4503599627370495 {
		goto b5
	}
	bW = dt
	ev = dc
b6:
	if bW < 1 {
		goto b7
	}
	gg = ev + -4503599627370496 | base.I64_extend_i32_u(bW)<<52
b8:
	bB = base.F64_reinterpret_i64(gg | aU&j(-9223372036854775807-1))
	goto O
b5:
	eu = dc
	eZ = dt
b9:
	e0 = eZ + -1
	gf = eu << 1
	if v(eu) < 2251799813685248 {
		eu = gf
		eZ = e0
		goto b9
	}
	bW = e0
	ev = gf
	goto b6
b7:
	gg = j(v(ev) >> (uint(base.I64_extend_i32_u(1-bW)) % 64))
	goto b8
bP:
	cm = base.F64_sub(cm, aN)
	goto bO
bR:
	ao = base.AtomicLoad32_8u(m, i(0), i(18373856))
	Q = base.F64_sub(base.F64_mul(ad, af), base.F64_mul(base.F64_mul(W, ag), ae))
	ew = base.I64_reinterpret_f64(Q)
	a2 = base.I32_wrap_i64(j(v(ew)>>32)) & 2147483647
	if u(a2) < 1072693248 {
		goto ca
	}
	if a2+-1072693248|base.I32_wrap_i64(ew) != 0 {
		goto cb
	}
	f = base.F64_add(base.F64_mul(Q, d(1.5707963267948966)), d(7.52316384526264e-37))
Q:
	if ao&1 != 0 {
		goto ah
	}
	gT = Fn8947(m, 18373856)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		c = ao
		goto a
	}
	if gT == 0 {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373848, 8))) = 4618760256179416344
	Fn8949(m, 18373856)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		c = ao
		goto a
	}
ah:
	gW = base.AtomicLoad32_8u(m, i(0), i(18373872))
	if gW&1 != 0 {
		goto ai
	}
	gX = Fn8947(m, 18373872)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		c = ao
		goto a
	}
	if gX == 0 {
		goto ai
	}
	jC = Fn41901(m)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		c = ao
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373864, 8))) = jC
	Fn8949(m, 18373872)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		c = ao
		goto a
	}
ai:
	d4 = *D(p.Add(a, base.MemoryEA(m, 0, 18373864, 8)))
	n = base.F64_mul(d4, d(37.37736814))
	aP = base.F64_mul(d4, d(30))
	g1 = m.G0
	a3 = g1 - 16
	m.G0 = a3
	du = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aP))>>32)) & 2147483647
	if 1072243195 < u(du) {
		goto cc
	}
	if u(du) < 1044381696 {
		cn = aP
		goto R
	}
	jD = Fn11988(m, aP, d(0), 0)
	a = m.M
	cn = jD
R:
	m.G0 = a3 + 16
	d5 = base.F64_div(d(1), cn)
	g3 = m.G0
	a4 = g3 - 16
	m.G0 = a4
	dv = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(dv) {
		goto cd
	}
	if u(dv) < 1044816030 {
		Y = d(1)
		goto x
	}
	jH = Fn11982(m, f, d(0))
	a = m.M
	Y = jH
x:
	m.G0 = a4 + 16
	g5 = m.G0
	a5 = g5 - 16
	m.G0 = a5
	dw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(dw) {
		goto ce
	}
	if u(dw) < 1045430272 {
		ah = f
		goto y
	}
	jM = Fn11985(m, f, d(0), 0)
	a = m.M
	ah = jM
y:
	m.G0 = a5 + 16
	g7 = m.G0
	a6 = g7 - 16
	m.G0 = a6
	dx = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(dx) {
		goto cf
	}
	if u(dx) < 1044381696 {
		g = n
		goto S
	}
	jR = Fn11988(m, n, d(0), 0)
	a = m.M
	g = jR
S:
	m.G0 = a6 + 16
	t = 1
	e1 = ao
cg:
	if t == 21 {
		goto ch
	}
	Fn42404(m)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		c = e1
		goto a
	}
	a7 = t << 4
	B = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 18373896, 8)))
	ha = m.G0
	a8 = ha - 16
	m.G0 = a8
	dy = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(dy) {
		goto ci
	}
	if u(dy) < 1044816030 {
		ai = d(1)
		goto z
	}
	jV = Fn11982(m, B, d(0))
	a = m.M
	ai = jV
z:
	m.G0 = a8 + 16
	j0 = *D(p.Add(a, v(u(a7))+v(k[15])))
	C = base.F64_sub(bC, j0)
	hc = m.G0
	a9 = hc - 16
	m.G0 = a9
	dz = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(dz) {
		goto cj
	}
	if u(dz) < 1044816030 {
		aj = d(1)
		goto A
	}
	j1 = Fn11982(m, C, d(0))
	a = m.M
	aj = j1
A:
	m.G0 = a9 + 16
	he = m.G0
	ba = he - 16
	m.G0 = ba
	dA = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(dA) {
		goto ck
	}
	if u(dA) < 1045430272 {
		ak = B
		goto B
	}
	j6 = Fn11985(m, B, d(0), 0)
	a = m.M
	ak = j6
B:
	m.G0 = ba + 16
	Z = base.F64_add(base.F64_mul(ak, ah), base.F64_mul(aj, base.F64_mul(Y, ai)))
	dd = base.I64_reinterpret_f64(Z)
	bX = base.I32_wrap_i64(j(v(dd)>>32)) & 2147483647
	if u(bX) < 1072693248 {
		goto cl
	}
	if bX+-1072693248|base.I32_wrap_i64(dd) != 0 {
		goto cm
	}
	if -1 < dd {
		goto cn
	}
	fv = d(3.141592653589793)
co:
	as = fv
P:
	if base.F64_gt(as, base.F64_add(n, d(5e-06))) != 0 {
		fb = a7
		goto aj
	}
	fi = a7 + i(k[15])
	w = a7 + 18373888
	hg = base.AtomicLoad32_8u(m, i(0), i(18374432))
	hh = m.G0
	bb = hh - 16
	m.G0 = bb
	dB = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(dB) {
		goto cp
	}
	if u(dB) < 1045430272 {
		at = C
		goto C
	}
	kb = Fn11985(m, C, d(0), 0)
	a = m.M
	at = kb
C:
	m.G0 = bb + 16
	aa = base.F64_mul(Y, at)
	bE = base.F64_sub(base.F64_mul(ai, ah), base.F64_mul(base.F64_mul(Y, ak), aj))
	if base.F64_eq(bE, bE)&base.F64_eq(aa, aa) != 0 {
		goto cq
	}
	F = base.F64_add(aa, bE)
e:
	if hg&1 != 0 {
		goto ak
	}
	hj = Fn8947(m, 18374432)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		c = w
		goto a
	}
	if hj == 0 {
		goto ak
	}
	hl = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374264, 8))) = 4602023952714390407
	*J(p.Add(a, k[16])) = 4614256656552045848
	*J(p.Add(a, k[17])) = 4609753056924675352
	*J(p.Add(a, k[18])) = 0
	kk = Fn42405(m)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		c = w
		goto a
	}
	hn = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374280, 8))) = 4602023952714390407
	*D(p.Add(a, k[19])) = base.F64_neg(kk)
	kl = Fn42406(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		c = w
		goto a
	}
	hp = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374296, 8))) = 4602023952714390407
	*D(p.Add(a, k[20])) = base.F64_neg(kl)
	km = Fn42406(m)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		c = w
		goto a
	}
	hr = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374312, 8))) = 4602023952714390407
	*D(p.Add(a, k[21])) = km
	kn = Fn42405(m)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		c = w
		goto a
	}
	ht = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374328, 8))) = 4602023952714390407
	*D(p.Add(a, k[22])) = kn
	ko = Fn42407(m)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		c = w
		goto a
	}
	hv = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374344, 8))) = -4621348084140385401
	*D(p.Add(a, k[23])) = base.F64_neg(ko)
	kp = Fn42408(m)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		c = w
		goto a
	}
	hx = 0
	gi = -4621348084140385401
	*J(p.Add(a, base.MemoryEA(m, 0, 18374376, 8))) = gi
	*J(p.Add(a, k[24])) = 0
	*J(p.Add(a, k[25])) = gi
	*D(p.Add(a, k[26])) = base.F64_neg(kp)
	kq = Fn42408(m)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		c = w
		goto a
	}
	hz = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374392, 8))) = -4621348084140385401
	*D(p.Add(a, k[27])) = kq
	kr = Fn42407(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		c = w
		goto a
	}
	hB = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18374424, 8))) = -4613618979930100456
	*J(p.Add(a, k[28])) = 0
	*J(p.Add(a, k[29])) = -4621348084140385401
	*D(p.Add(a, k[30])) = kr
	Fn8949(m, 18374432)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		c = w
		goto a
	}
ak:
	hD = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 10929408, 4)))
	e4 = hD << 4
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e4+i(k[17]))), 0, 8)))
	ks = *D(p.Add(a, base.MemoryEA(m, v(u(e4+i(k[18]))), 0, 8)))
	Fn42404(m)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		c = w
		goto a
	}
	kt = *D(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 8)))
	hF = m.G0
	bd = hF - 16
	m.G0 = bd
	dD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if 1072243195 < u(dD) {
		goto cr
	}
	if u(dD) < 1044816030 {
		al = d(1)
		goto D
	}
	ku = Fn11982(m, G, d(0))
	a = m.M
	al = ku
D:
	m.G0 = bd + 16
	H = base.F64_sub(ks, kt)
	hH = m.G0
	be = hH - 16
	m.G0 = be
	dE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if 1072243195 < u(dE) {
		goto cs
	}
	if u(dE) < 1045430272 {
		au = H
		goto E
	}
	kz = Fn11985(m, H, d(0), 0)
	a = m.M
	au = kz
E:
	m.G0 = be + 16
	K = *D(p.Add(a, base.MemoryEA(m, v(u(fi)), 8, 8)))
	hJ = m.G0
	bf = hJ - 16
	m.G0 = bf
	dF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(K))>>32)) & 2147483647
	if 1072243195 < u(dF) {
		goto ct
	}
	if u(dF) < 1045430272 {
		av = K
		goto F
	}
	kE = Fn11985(m, K, d(0), 0)
	a = m.M
	av = kE
F:
	m.G0 = bf + 16
	hL = m.G0
	bg = hL - 16
	m.G0 = bg
	dG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if 1072243195 < u(dG) {
		goto cu
	}
	if u(dG) < 1044816030 {
		aw = d(1)
		goto G
	}
	kJ = Fn11982(m, H, d(0))
	a = m.M
	aw = kJ
G:
	m.G0 = bg + 16
	ab = base.F64_mul(al, au)
	hN = m.G0
	bh = hN - 16
	m.G0 = bh
	dH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if 1072243195 < u(dH) {
		goto cv
	}
	if u(dH) < 1045430272 {
		ax = G
		goto H
	}
	kO = Fn11985(m, G, d(0), 0)
	a = m.M
	ax = kO
H:
	m.G0 = bh + 16
	hP = m.G0
	bi = hP - 16
	m.G0 = bi
	dI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(K))>>32)) & 2147483647
	if 1072243195 < u(dI) {
		goto cw
	}
	if u(dI) < 1044816030 {
		ay = d(1)
		goto I
	}
	kT = Fn11982(m, K, d(0))
	a = m.M
	ay = kT
I:
	m.G0 = bi + 16
	bG = base.F64_sub(base.F64_mul(ax, ay), base.F64_mul(aw, base.F64_mul(al, av)))
	if base.F64_eq(bG, bG)&base.F64_eq(ab, ab) != 0 {
		goto cx
	}
	L = base.F64_add(ab, bG)
f:
	hR = 0
	k2 = *D(p.Add(a, k[31]))
	d9 = base.F64_sub(F, L)
	if base.F64_lt(d9, d(0)) != 0 {
		goto cy
	}
	fC = d9
cz:
	dK = hR
	cN = fC
cA:
	if base.F64_lt(cN, d(0)) == 0 {
		goto cB
	}
	e7 = dK + -1
	k3 = Fn42409(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		c = e7
		goto a
	}
	dK = e7
	cN = base.F64_add(cN, k3)
	goto cA
ca:
	if 1071644671 < u(a2) {
		goto cC
	}
	if u(a2+-1048576) < 1044381696 {
		fu = Q
		goto al
	}
	R = base.F64_mul(Q, Q)
	f = base.F64_add(base.F64_mul(Q, base.F64_div(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), Q)
	goto Q
cb:
	f = base.F64_div(d(0), base.F64_sub(Q, Q))
	goto Q
al:
	f = fu
	goto Q
cC:
	fo = d(1)
	l = base.F64_mul(base.F64_sub(fo, base.F64_abs(Q)), d(0.5))
	fp = base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), fo))
	aO = base.F64_sqrt(l)
	if u(a2) < 1072640819 {
		goto cD
	}
	fq = base.F64_add(base.F64_mul(aO, fp), aO)
	d3 = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(fq, fq), d(-6.123233995736766e-17)))
cE:
	if ew < 0 {
		goto cF
	}
	ft = d3
cG:
	fu = ft
	goto al
cD:
	fr = d(0.7853981633974483)
	bD = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aO) & -4294967296)
	fs = base.F64_div(base.F64_sub(l, base.F64_mul(bD, bD)), base.F64_add(aO, bD))
	d3 = base.F64_add(base.F64_sub(base.F64_sub(fr, base.F64_add(bD, bD)), base.F64_sub(base.F64_mul(base.F64_add(aO, aO), fp), base.F64_sub(d(6.123233995736766e-17), base.F64_add(fs, fs)))), fr)
	goto cE
cF:
	ft = base.F64_neg(d3)
	goto cG
cc:
	if !(u(du) < 2146435072) {
		cn = base.F64_sub(aP, aP)
		goto R
	}
	g2 = Fn11984(m, aP, a3)
	a = m.M
	jE = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	jF = *D(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	jG = Fn11988(m, jE, jF, g2&1)
	a = m.M
	cn = jG
	goto R
cd:
	if !(u(dv) < 2146435072) {
		Y = base.F64_sub(f, f)
		goto x
	}
	g4 = Fn11984(m, f, a4)
	a = m.M
	co = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 8)))
	cp = *D(p.Add(a, u(a4)))
	switch g4 & 3 {
	default:
	case 1:
		goto cH
	case 2:
		goto cI
	case 3:
		goto cJ
	}
	jI = Fn11982(m, cp, co)
	a = m.M
	Y = jI
	goto x
cJ:
	jL = Fn11985(m, cp, co, 1)
	a = m.M
	Y = jL
	goto x
cI:
	jK = Fn11982(m, cp, co)
	a = m.M
	Y = base.F64_neg(jK)
	goto x
cH:
	jJ = Fn11985(m, cp, co, 1)
	a = m.M
	Y = base.F64_neg(jJ)
	goto x
ce:
	if !(u(dw) < 2146435072) {
		ah = base.F64_sub(f, f)
		goto y
	}
	g6 = Fn11984(m, f, a5)
	a = m.M
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 8)))
	cr = *D(p.Add(a, u(a5)))
	switch g6 & 3 {
	default:
	case 1:
		goto cK
	case 2:
		goto cL
	case 3:
		goto cM
	}
	jN = Fn11985(m, cr, cq, 1)
	a = m.M
	ah = jN
	goto y
cM:
	jQ = Fn11982(m, cr, cq)
	a = m.M
	ah = base.F64_neg(jQ)
	goto y
cL:
	jP = Fn11985(m, cr, cq, 1)
	a = m.M
	ah = base.F64_neg(jP)
	goto y
cK:
	jO = Fn11982(m, cr, cq)
	a = m.M
	ah = jO
	goto y
cf:
	if !(u(dx) < 2146435072) {
		g = base.F64_sub(n, n)
		goto S
	}
	g8 = Fn11984(m, n, a6)
	a = m.M
	jS = *D(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
	jT = *D(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 8)))
	jU = Fn11988(m, jS, jT, g8&1)
	a = m.M
	g = jU
	goto S
ch:
	P = Fn15194(m, b+88)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto b
	}
	h0 = Fn29411(m, P+8, 1541151)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto cN
	}
	lk = Fn41949(m)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto am
	}
	h3 = Fn8130(m, h0, base.F64_mul(bC, lk))
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto am
	}
	h5 = Fn29411(m, h3, 1555618)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto cO
	}
	ll = Fn41949(m)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto an
	}
	h8 = Fn8130(m, h5, base.F64_mul(f, ll))
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto an
	}
	ia = Fn29411(m, h8, 1283532)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto cP
	}
	Fn29412(m, b+76, P+12)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto cQ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4))) = 0
	*I(p.Add(a, v(u(b))+240)) = 10891920
	id = Fn7939(m, b+248, b+76)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto cR
	}
	goto bs
ci:
	if !(u(dy) < 2146435072) {
		ai = base.F64_sub(B, B)
		goto z
	}
	hb = Fn11984(m, B, a8)
	a = m.M
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 8)))
	ct = *D(p.Add(a, u(a8)))
	switch hb & 3 {
	default:
	case 1:
		goto cS
	case 2:
		goto cT
	case 3:
		goto cU
	}
	jW = Fn11982(m, ct, cs)
	a = m.M
	ai = jW
	goto z
cU:
	jZ = Fn11985(m, ct, cs, 1)
	a = m.M
	ai = jZ
	goto z
cT:
	jY = Fn11982(m, ct, cs)
	a = m.M
	ai = base.F64_neg(jY)
	goto z
cS:
	jX = Fn11985(m, ct, cs, 1)
	a = m.M
	ai = base.F64_neg(jX)
	goto z
cj:
	if !(u(dz) < 2146435072) {
		aj = base.F64_sub(C, C)
		goto A
	}
	hd = Fn11984(m, C, a9)
	a = m.M
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 8)))
	cv = *D(p.Add(a, u(a9)))
	switch hd & 3 {
	default:
	case 1:
		goto cV
	case 2:
		goto cW
	case 3:
		goto cX
	}
	j2 = Fn11982(m, cv, cu)
	a = m.M
	aj = j2
	goto A
cX:
	j5 = Fn11985(m, cv, cu, 1)
	a = m.M
	aj = j5
	goto A
cW:
	j4 = Fn11982(m, cv, cu)
	a = m.M
	aj = base.F64_neg(j4)
	goto A
cV:
	j3 = Fn11985(m, cv, cu, 1)
	a = m.M
	aj = base.F64_neg(j3)
	goto A
aj:
	t = t + 1
	e1 = fb
	goto cg
ck:
	if !(u(dA) < 2146435072) {
		ak = base.F64_sub(B, B)
		goto B
	}
	hf = Fn11984(m, B, ba)
	a = m.M
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	cx = *D(p.Add(a, u(ba)))
	switch hf & 3 {
	default:
	case 1:
		goto cY
	case 2:
		goto cZ
	case 3:
		goto c0
	}
	j7 = Fn11985(m, cx, cw, 1)
	a = m.M
	ak = j7
	goto B
c0:
	ka = Fn11982(m, cx, cw)
	a = m.M
	ak = base.F64_neg(ka)
	goto B
cZ:
	j9 = Fn11985(m, cx, cw, 1)
	a = m.M
	ak = base.F64_neg(j9)
	goto B
cY:
	j8 = Fn11982(m, cx, cw)
	a = m.M
	ak = j8
	goto B
cl:
	if 1071644671 < u(bX) {
		goto c1
	}
	if u(bX) < 1012924417 {
		fB = d(1.5707963267948966)
		goto ao
	}
	T = base.F64_mul(Z, Z)
	as = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(Z, base.F64_div(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), Z), d(1.5707963267948966))
	goto P
cm:
	as = base.F64_div(d(0), base.F64_sub(Z, Z))
	goto P
cn:
	fv = d(0)
	goto co
ao:
	as = fB
	goto P
c1:
	if !(-1 < dd) {
		fw = d(1)
		E = base.F64_mul(base.F64_add(Z, fw), d(0.5))
		fx = base.F64_sqrt(E)
		fy = base.F64_sub(d(1.5707963267948966), base.F64_add(fx, base.F64_add(base.F64_mul(fx, base.F64_div(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), fw))), d(-6.123233995736766e-17))))
		as = base.F64_add(fy, fy)
		goto P
	}
	fz = d(1)
	o = base.F64_mul(base.F64_sub(fz, Z), d(0.5))
	d6 = base.F64_sqrt(o)
	cy = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d6) & -4294967296)
	fA = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), fz)), d6), base.F64_div(base.F64_sub(o, base.F64_mul(cy, cy)), base.F64_add(d6, cy))), cy)
	fB = base.F64_add(fA, fA)
	goto ao
cp:
	if !(u(dB) < 2146435072) {
		at = base.F64_sub(C, C)
		goto C
	}
	hi = Fn11984(m, C, bb)
	a = m.M
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	cA = *D(p.Add(a, u(bb)))
	switch hi & 3 {
	default:
	case 1:
		goto c2
	case 2:
		goto c3
	case 3:
		goto c4
	}
	kc = Fn11985(m, cA, cz, 1)
	a = m.M
	at = kc
	goto C
c4:
	kf = Fn11982(m, cA, cz)
	a = m.M
	at = base.F64_neg(kf)
	goto C
c3:
	ke = Fn11985(m, cA, cz, 1)
	a = m.M
	at = base.F64_neg(ke)
	goto C
c2:
	kd = Fn11982(m, cA, cz)
	a = m.M
	at = kd
	goto C
cq:
	gh = base.I64_reinterpret_f64(bE)
	dC = base.I32_wrap_i64(j(v(gh) >> 32))
	e2 = base.I32_wrap_i64(gh)
	if dC+-1072693248|e2 == 0 {
		kg = Fn11980(m, aa)
		a = m.M
		F = kg
		goto e
	}
	e3 = i(u(dC)>>30) & 2
	ex = base.I64_reinterpret_f64(aa)
	bY = e3 | base.I32_wrap_i64(j(v(ex)>>63))
	bc = base.I32_wrap_i64(j(v(ex)>>32)) & 2147483647
	if bc|base.I32_wrap_i64(ex) != 0 {
		goto c5
	}
	switch bY {
	default:
		d7 = aa
	case 2:
		goto c6
	case 3:
		goto c7
	}
ap:
	F = d7
	goto e
c5:
	bZ = dC & 2147483647
	if bZ|e2 != 0 {
		goto c8
	}
	F = base.F64_copysign(d(1.5707963267948966), aa)
	goto e
c7:
	F = d(-3.141592653589793)
	goto e
c6:
	F = d(3.141592653589793)
	goto e
c8:
	if bZ != 2146435072 {
		goto c9
	}
	if bc == 2146435072 {
		kh = *D(p.Add(a, base.MemoryEA(m, v(u(bY<<3)), 9826144, 8)))
		F = kh
		goto e
	}
	kj = *D(p.Add(a, base.MemoryEA(m, v(u(bY<<3)), 9826176, 8)))
	d7 = kj
	goto ap
c9:
	if bc == 2146435072 {
		goto da
	}
	if u(bc) <= u(bZ+67108864) {
		goto db
	}
da:
	F = base.F64_copysign(d(1.5707963267948966), aa)
	goto e
db:
	if e3 == 0 {
		goto dc
	}
	if u(bc+67108864) < u(bZ) {
		bF = d(0)
		goto dd
	}
dc:
	ki = Fn11980(m, base.F64_abs(base.F64_div(aa, bE)))
	a = m.M
	bF = ki
dd:
	switch bY {
	default:
		d7 = bF
		goto ap
	case 1:
		goto de
	case 2:
		goto df
	case 3:
	}
	F = base.F64_add(base.F64_add(bF, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto e
df:
	F = base.F64_sub(d(3.141592653589793), base.F64_add(bF, d(-1.2246467991473532e-16)))
	goto e
de:
	F = base.F64_neg(bF)
	goto e
cr:
	if !(u(dD) < 2146435072) {
		al = base.F64_sub(G, G)
		goto D
	}
	hG = Fn11984(m, G, bd)
	a = m.M
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 8)))
	cC = *D(p.Add(a, u(bd)))
	switch hG & 3 {
	default:
	case 1:
		goto dg
	case 2:
		goto dh
	case 3:
		goto di
	}
	kv = Fn11982(m, cC, cB)
	a = m.M
	al = kv
	goto D
di:
	ky = Fn11985(m, cC, cB, 1)
	a = m.M
	al = ky
	goto D
dh:
	kx = Fn11982(m, cC, cB)
	a = m.M
	al = base.F64_neg(kx)
	goto D
dg:
	kw = Fn11985(m, cC, cB, 1)
	a = m.M
	al = base.F64_neg(kw)
	goto D
cs:
	if !(u(dE) < 2146435072) {
		au = base.F64_sub(H, H)
		goto E
	}
	hI = Fn11984(m, H, be)
	a = m.M
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 8)))
	cE = *D(p.Add(a, u(be)))
	switch hI & 3 {
	default:
	case 1:
		goto dj
	case 2:
		goto dk
	case 3:
		goto dl
	}
	kA = Fn11985(m, cE, cD, 1)
	a = m.M
	au = kA
	goto E
dl:
	kD = Fn11982(m, cE, cD)
	a = m.M
	au = base.F64_neg(kD)
	goto E
dk:
	kC = Fn11985(m, cE, cD, 1)
	a = m.M
	au = base.F64_neg(kC)
	goto E
dj:
	kB = Fn11982(m, cE, cD)
	a = m.M
	au = kB
	goto E
ct:
	if !(u(dF) < 2146435072) {
		av = base.F64_sub(K, K)
		goto F
	}
	hK = Fn11984(m, K, bf)
	a = m.M
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 8)))
	cG = *D(p.Add(a, u(bf)))
	switch hK & 3 {
	default:
	case 1:
		goto dm
	case 2:
		goto dn
	case 3:
		goto do
	}
	kF = Fn11985(m, cG, cF, 1)
	a = m.M
	av = kF
	goto F
do:
	kI = Fn11982(m, cG, cF)
	a = m.M
	av = base.F64_neg(kI)
	goto F
dn:
	kH = Fn11985(m, cG, cF, 1)
	a = m.M
	av = base.F64_neg(kH)
	goto F
dm:
	kG = Fn11982(m, cG, cF)
	a = m.M
	av = kG
	goto F
cu:
	if !(u(dG) < 2146435072) {
		aw = base.F64_sub(H, H)
		goto G
	}
	hM = Fn11984(m, H, bg)
	a = m.M
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 8)))
	cI = *D(p.Add(a, u(bg)))
	switch hM & 3 {
	default:
	case 1:
		goto dp
	case 2:
		goto dq
	case 3:
		goto dr
	}
	kK = Fn11982(m, cI, cH)
	a = m.M
	aw = kK
	goto G
dr:
	kN = Fn11985(m, cI, cH, 1)
	a = m.M
	aw = kN
	goto G
dq:
	kM = Fn11982(m, cI, cH)
	a = m.M
	aw = base.F64_neg(kM)
	goto G
dp:
	kL = Fn11985(m, cI, cH, 1)
	a = m.M
	aw = base.F64_neg(kL)
	goto G
cv:
	if !(u(dH) < 2146435072) {
		ax = base.F64_sub(G, G)
		goto H
	}
	hO = Fn11984(m, G, bh)
	a = m.M
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 8)))
	cK = *D(p.Add(a, u(bh)))
	switch hO & 3 {
	default:
	case 1:
		goto ds
	case 2:
		goto dt
	case 3:
		goto du
	}
	kP = Fn11985(m, cK, cJ, 1)
	a = m.M
	ax = kP
	goto H
du:
	kS = Fn11982(m, cK, cJ)
	a = m.M
	ax = base.F64_neg(kS)
	goto H
dt:
	kR = Fn11985(m, cK, cJ, 1)
	a = m.M
	ax = base.F64_neg(kR)
	goto H
ds:
	kQ = Fn11982(m, cK, cJ)
	a = m.M
	ax = kQ
	goto H
cw:
	if !(u(dI) < 2146435072) {
		ay = base.F64_sub(K, K)
		goto I
	}
	hQ = Fn11984(m, K, bi)
	a = m.M
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 8)))
	cM = *D(p.Add(a, u(bi)))
	switch hQ & 3 {
	default:
	case 1:
		goto dv
	case 2:
		goto dw
	case 3:
		goto dx
	}
	kU = Fn11982(m, cM, cL)
	a = m.M
	ay = kU
	goto I
dx:
	kX = Fn11985(m, cM, cL, 1)
	a = m.M
	ay = kX
	goto I
dw:
	kW = Fn11982(m, cM, cL)
	a = m.M
	ay = base.F64_neg(kW)
	goto I
dv:
	kV = Fn11985(m, cM, cL, 1)
	a = m.M
	ay = base.F64_neg(kV)
	goto I
cx:
	gj = base.I64_reinterpret_f64(bG)
	dJ = base.I32_wrap_i64(j(v(gj) >> 32))
	e5 = base.I32_wrap_i64(gj)
	if dJ+-1072693248|e5 == 0 {
		kY = Fn11980(m, ab)
		a = m.M
		L = kY
		goto f
	}
	e6 = i(u(dJ)>>30) & 2
	ey = base.I64_reinterpret_f64(ab)
	b0 = e6 | base.I32_wrap_i64(j(v(ey)>>63))
	bj = base.I32_wrap_i64(j(v(ey)>>32)) & 2147483647
	if bj|base.I32_wrap_i64(ey) != 0 {
		goto dy
	}
	switch b0 {
	default:
		d8 = ab
	case 2:
		goto dz
	case 3:
		goto dA
	}
aq:
	L = d8
	goto f
dy:
	b1 = dJ & 2147483647
	if b1|e5 != 0 {
		goto dB
	}
	L = base.F64_copysign(d(1.5707963267948966), ab)
	goto f
dA:
	L = d(-3.141592653589793)
	goto f
dz:
	L = d(3.141592653589793)
	goto f
dB:
	if b1 != 2146435072 {
		goto dC
	}
	if bj == 2146435072 {
		kZ = *D(p.Add(a, base.MemoryEA(m, v(u(b0<<3)), 9826144, 8)))
		L = kZ
		goto f
	}
	k1 = *D(p.Add(a, base.MemoryEA(m, v(u(b0<<3)), 9826176, 8)))
	d8 = k1
	goto aq
dC:
	if bj == 2146435072 {
		goto dD
	}
	if u(bj) <= u(b1+67108864) {
		goto dE
	}
dD:
	L = base.F64_copysign(d(1.5707963267948966), ab)
	goto f
dE:
	if e6 == 0 {
		goto dF
	}
	if u(bj+67108864) < u(b1) {
		bH = d(0)
		goto dG
	}
dF:
	k0 = Fn11980(m, base.F64_abs(base.F64_div(ab, bG)))
	a = m.M
	bH = k0
dG:
	switch b0 {
	default:
		d8 = bH
		goto aq
	case 1:
		goto dH
	case 2:
		goto dI
	case 3:
	}
	L = base.F64_add(base.F64_add(bH, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto f
dI:
	L = base.F64_sub(d(3.141592653589793), base.F64_add(bH, d(-1.2246467991473532e-16)))
	goto f
dH:
	L = base.F64_neg(bH)
	goto f
cy:
	fC = base.F64_add(k2, d9)
	goto cz
cB:
	aI = dK
	h = cN
dJ:
	k4 = Fn42409(m)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		c = aI
		goto a
	}
	if base.F64_gt(h, base.F64_add(k4, d(2.220446049250313e-16))) == 0 {
		goto dK
	}
	e8 = aI + 1
	k5 = Fn42409(m)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		c = e8
		goto a
	}
	aI = e8
	h = base.F64_sub(h, k5)
	goto dJ
dK:
	hV = m.G0
	bk = hV - 16
	m.G0 = bk
	dL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(dL) {
		goto dL
	}
	if u(dL) < 1045430272 {
		am = h
		goto J
	}
	k6 = Fn11985(m, h, d(0), 0)
	a = m.M
	am = k6
J:
	m.G0 = bk + 16
	hX = m.G0
	bl = hX - 16
	m.G0 = bl
	dM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(dM) {
		goto dM
	}
	if u(dM) < 1044816030 {
		an = d(1)
		goto K
	}
	lb = Fn11982(m, h, d(0))
	a = m.M
	an = lb
K:
	m.G0 = bl + 16
	bI = base.F64_add(base.F64_mul(am, d5), an)
	if base.F64_eq(bI, bI)&base.F64_eq(g, g) != 0 {
		goto dN
	}
	q = base.F64_add(g, bI)
g:
	if base.F64_gt(as, base.F64_add(q, d(5e-06))) == 0 {
		goto bu
	}
	fb = aI
	goto aj
dL:
	if !(u(dL) < 2146435072) {
		am = base.F64_sub(h, h)
		goto J
	}
	hW = Fn11984(m, h, bk)
	a = m.M
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 8)))
	cP = *D(p.Add(a, u(bk)))
	switch hW & 3 {
	default:
	case 1:
		goto dO
	case 2:
		goto dP
	case 3:
		goto dQ
	}
	k7 = Fn11985(m, cP, cO, 1)
	a = m.M
	am = k7
	goto J
dQ:
	la = Fn11982(m, cP, cO)
	a = m.M
	am = base.F64_neg(la)
	goto J
dP:
	k9 = Fn11985(m, cP, cO, 1)
	a = m.M
	am = base.F64_neg(k9)
	goto J
dO:
	k8 = Fn11982(m, cP, cO)
	a = m.M
	am = k8
	goto J
dM:
	if !(u(dM) < 2146435072) {
		an = base.F64_sub(h, h)
		goto K
	}
	hY = Fn11984(m, h, bl)
	a = m.M
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 8)))
	cR = *D(p.Add(a, u(bl)))
	switch hY & 3 {
	default:
	case 1:
		goto dR
	case 2:
		goto dS
	case 3:
		goto dT
	}
	lc = Fn11982(m, cR, cQ)
	a = m.M
	an = lc
	goto K
dT:
	lf = Fn11985(m, cR, cQ, 1)
	a = m.M
	an = lf
	goto K
dS:
	le = Fn11982(m, cR, cQ)
	a = m.M
	an = base.F64_neg(le)
	goto K
dR:
	ld = Fn11985(m, cR, cQ, 1)
	a = m.M
	an = base.F64_neg(ld)
	goto K
dN:
	gk = base.I64_reinterpret_f64(bI)
	dN = base.I32_wrap_i64(j(v(gk) >> 32))
	e9 = base.I32_wrap_i64(gk)
	if dN+-1072693248|e9 == 0 {
		lg = Fn11980(m, g)
		a = m.M
		q = lg
		goto g
	}
	fa = i(u(dN)>>30) & 2
	ez = base.I64_reinterpret_f64(g)
	b2 = fa | base.I32_wrap_i64(j(v(ez)>>63))
	bm = base.I32_wrap_i64(j(v(ez)>>32)) & 2147483647
	if bm|base.I32_wrap_i64(ez) != 0 {
		goto dU
	}
	switch b2 {
	default:
		ea = g
	case 2:
		goto dV
	case 3:
		goto dW
	}
ar:
	q = ea
	goto g
dU:
	b3 = dN & 2147483647
	if b3|e9 != 0 {
		goto dX
	}
	q = base.F64_copysign(d(1.5707963267948966), g)
	goto g
dW:
	q = d(-3.141592653589793)
	goto g
dV:
	q = d(3.141592653589793)
	goto g
dX:
	if b3 != 2146435072 {
		goto dY
	}
	if bm == 2146435072 {
		lh = *D(p.Add(a, base.MemoryEA(m, v(u(b2<<3)), 9826144, 8)))
		q = lh
		goto g
	}
	lj = *D(p.Add(a, base.MemoryEA(m, v(u(b2<<3)), 9826176, 8)))
	ea = lj
	goto ar
dY:
	if bm == 2146435072 {
		goto dZ
	}
	if u(bm) <= u(b3+67108864) {
		goto d0
	}
dZ:
	q = base.F64_copysign(d(1.5707963267948966), g)
	goto g
d0:
	if fa == 0 {
		goto d1
	}
	if u(bm+67108864) < u(b3) {
		bJ = d(0)
		goto d2
	}
d1:
	li = Fn11980(m, base.F64_abs(base.F64_div(g, bI)))
	a = m.M
	bJ = li
d2:
	switch b2 {
	default:
		ea = bJ
		goto ar
	case 1:
		goto d3
	case 2:
		goto d4
	case 3:
	}
	q = base.F64_add(base.F64_add(bJ, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto g
d4:
	q = base.F64_sub(d(3.141592653589793), base.F64_add(bJ, d(-1.2246467991473532e-16)))
	goto g
d3:
	q = base.F64_neg(bJ)
	goto g
cN:
	aq = P
	goto h
am:
	aq = P
	goto h
cO:
	aq = P
	goto h
an:
	aq = P
	goto h
cP:
	aq = P
	goto h
cQ:
	aq = P
	goto h
cR:
	ig = i(m.ExcTag)
	mn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ig)
		m.ExcVals[0] = v(mn)
		m.ExcPending = 1
	}
	c = P
	goto a
bv:
	if !(u(dO) < 2146435072) {
		az = base.F64_sub(r, r)
		goto o
	}
	ij = Fn11984(m, r, bn)
	a = m.M
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 8)))
	cT = *D(p.Add(a, u(bn)))
	switch ij & 3 {
	default:
	case 1:
		goto d5
	case 2:
		goto d6
	case 3:
		goto d7
	}
	lo = Fn11982(m, cT, cS)
	a = m.M
	az = lo
	goto o
d7:
	lr = Fn11985(m, cT, cS, 1)
	a = m.M
	az = lr
	goto o
d6:
	lq = Fn11982(m, cT, cS)
	a = m.M
	az = base.F64_neg(lq)
	goto o
d5:
	lp = Fn11985(m, cT, cS, 1)
	a = m.M
	az = base.F64_neg(lp)
	goto o
bw:
	if !(u(dP) < 2146435072) {
		aA = base.F64_sub(r, r)
		goto p
	}
	il = Fn11984(m, r, bo)
	a = m.M
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 8)))
	cV = *D(p.Add(a, u(bo)))
	switch il & 3 {
	default:
	case 1:
		goto d8
	case 2:
		goto d9
	case 3:
		goto ea
	}
	lt = Fn11985(m, cV, cU, 1)
	a = m.M
	aA = lt
	goto p
ea:
	lw = Fn11982(m, cV, cU)
	a = m.M
	aA = base.F64_neg(lw)
	goto p
d9:
	lv = Fn11985(m, cV, cU, 1)
	a = m.M
	aA = base.F64_neg(lv)
	goto p
d8:
	lu = Fn11982(m, cV, cU)
	a = m.M
	aA = lu
	goto p
bx:
	if !(u(dQ) < 2146435072) {
		aB = base.F64_sub(n, n)
		goto q
	}
	in = Fn11984(m, n, bp)
	a = m.M
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 8)))
	cX = *D(p.Add(a, u(bp)))
	switch in & 3 {
	default:
	case 1:
		goto eb
	case 2:
		goto ec
	case 3:
		goto ed
	}
	ly = Fn11982(m, cX, cW)
	a = m.M
	aB = ly
	goto q
ed:
	lB = Fn11985(m, cX, cW, 1)
	a = m.M
	aB = lB
	goto q
ec:
	lA = Fn11982(m, cX, cW)
	a = m.M
	aB = base.F64_neg(lA)
	goto q
eb:
	lz = Fn11985(m, cX, cW, 1)
	a = m.M
	aB = base.F64_neg(lz)
	goto q
by:
	if 1071644671 < u(b4) {
		goto ee
	}
	if u(b4) < 1012924417 {
		fJ = d(1.5707963267948966)
		goto as
	}
	U = base.F64_mul(ac, ac)
	bK = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(ac, base.F64_div(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), ac), d(1.5707963267948966))
	goto N
bz:
	bK = base.F64_div(d(0), base.F64_sub(ac, ac))
	goto N
bA:
	fD = d(0)
	goto bB
as:
	bK = fJ
	goto N
ee:
	if !(-1 < de) {
		fE = d(1)
		N = base.F64_mul(base.F64_add(ac, fE), d(0.5))
		fF = base.F64_sqrt(N)
		fG = base.F64_sub(d(1.5707963267948966), base.F64_add(fF, base.F64_add(base.F64_mul(fF, base.F64_div(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), fE))), d(-6.123233995736766e-17))))
		bK = base.F64_add(fG, fG)
		goto N
	}
	fH = d(1)
	s = base.F64_mul(base.F64_sub(fH, ac), d(0.5))
	eb = base.F64_sqrt(s)
	cY = base.F64_reinterpret_i64(base.I64_reinterpret_f64(eb) & -4294967296)
	fI = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), fH)), eb), base.F64_div(base.F64_sub(s, base.F64_mul(cY, cY)), base.F64_add(eb, cY))), cY)
	fJ = base.F64_add(fI, fI)
	goto as
bC:
	gl = base.I64_reinterpret_f64(bL)
	dR = base.I32_wrap_i64(j(v(gl) >> 32))
	fc = base.I32_wrap_i64(gl)
	if dR+-1072693248|fc == 0 {
		lC = Fn11980(m, V)
		a = m.M
		e = lC
		goto d
	}
	fd = i(u(dR)>>30) & 2
	eA = base.I64_reinterpret_f64(V)
	b5 = fd | base.I32_wrap_i64(j(v(eA)>>63))
	bq = base.I32_wrap_i64(j(v(eA)>>32)) & 2147483647
	if bq|base.I32_wrap_i64(eA) != 0 {
		goto ef
	}
	switch b5 {
	default:
		ec = V
	case 2:
		goto eg
	case 3:
		goto eh
	}
at:
	e = ec
	goto d
ef:
	b6 = dR & 2147483647
	if b6|fc != 0 {
		goto ei
	}
	e = base.F64_copysign(d(1.5707963267948966), V)
	goto d
eh:
	e = d(-3.141592653589793)
	goto d
eg:
	e = d(3.141592653589793)
	goto d
ei:
	if b6 != 2146435072 {
		goto ej
	}
	if bq == 2146435072 {
		lD = *D(p.Add(a, base.MemoryEA(m, v(u(b5<<3)), 9826144, 8)))
		e = lD
		goto d
	}
	lF = *D(p.Add(a, base.MemoryEA(m, v(u(b5<<3)), 9826176, 8)))
	ec = lF
	goto at
ej:
	if bq == 2146435072 {
		goto ek
	}
	if u(bq) <= u(b6+67108864) {
		goto el
	}
ek:
	e = base.F64_copysign(d(1.5707963267948966), V)
	goto d
el:
	if fd == 0 {
		goto em
	}
	if u(bq+67108864) < u(b6) {
		bM = d(0)
		goto en
	}
em:
	lE = Fn11980(m, base.F64_abs(base.F64_div(V, bL)))
	a = m.M
	bM = lE
en:
	switch b5 {
	default:
		ec = bM
		goto at
	case 1:
		goto eo
	case 2:
		goto ep
	case 3:
	}
	e = base.F64_add(base.F64_add(bM, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto d
ep:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(bM, d(-1.2246467991473532e-16)))
	goto d
eo:
	e = base.F64_neg(bM)
	goto d
bD:
	if !(u(dS) < 2146435072) {
		aC = base.F64_sub(e, e)
		goto r
	}
	ip = Fn11984(m, e, br)
	a = m.M
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 8)))
	c0 = *D(p.Add(a, u(br)))
	switch ip & 3 {
	default:
	case 1:
		goto eq
	case 2:
		goto er
	case 3:
		goto es
	}
	lH = Fn11985(m, c0, cZ, 1)
	a = m.M
	aC = lH
	goto r
es:
	lK = Fn11982(m, c0, cZ)
	a = m.M
	aC = base.F64_neg(lK)
	goto r
er:
	lJ = Fn11985(m, c0, cZ, 1)
	a = m.M
	aC = base.F64_neg(lJ)
	goto r
eq:
	lI = Fn11982(m, c0, cZ)
	a = m.M
	aC = lI
	goto r
bE:
	if !(u(dT) < 2146435072) {
		aD = base.F64_sub(e, e)
		goto s
	}
	ir = Fn11984(m, e, bs)
	a = m.M
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(bs)), 8, 8)))
	c2 = *D(p.Add(a, u(bs)))
	switch ir & 3 {
	default:
	case 1:
		goto et
	case 2:
		goto eu
	case 3:
		goto ev
	}
	lM = Fn11982(m, c2, c1)
	a = m.M
	aD = lM
	goto s
ev:
	lP = Fn11985(m, c2, c1, 1)
	a = m.M
	aD = lP
	goto s
eu:
	lO = Fn11982(m, c2, c1)
	a = m.M
	aD = base.F64_neg(lO)
	goto s
et:
	lN = Fn11985(m, c2, c1, 1)
	a = m.M
	aD = base.F64_neg(lN)
	goto s
bF:
	if !(u(dU) < 2146435072) {
		aE = base.F64_sub(aQ, aQ)
		goto t
	}
	it = Fn11984(m, aQ, bt)
	a = m.M
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 8)))
	c4 = *D(p.Add(a, u(bt)))
	switch it & 3 {
	default:
	case 1:
		goto ew
	case 2:
		goto ex
	case 3:
		goto ey
	}
	lR = Fn11985(m, c4, c3, 1)
	a = m.M
	aE = lR
	goto t
ey:
	lU = Fn11982(m, c4, c3)
	a = m.M
	aE = base.F64_neg(lU)
	goto t
ex:
	lT = Fn11985(m, c4, c3, 1)
	a = m.M
	aE = base.F64_neg(lT)
	goto t
ew:
	lS = Fn11982(m, c4, c3)
	a = m.M
	aE = lS
	goto t
bG:
	if !(u(dV) < 2146435072) {
		aF = base.F64_sub(aR, aR)
		goto u
	}
	iv = Fn11984(m, aR, bu)
	a = m.M
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 8)))
	c6 = *D(p.Add(a, u(bu)))
	switch iv & 3 {
	default:
	case 1:
		goto ez
	case 2:
		goto eA
	case 3:
		goto eB
	}
	lW = Fn11985(m, c6, c5, 1)
	a = m.M
	aF = lW
	goto u
eB:
	lZ = Fn11982(m, c6, c5)
	a = m.M
	aF = base.F64_neg(lZ)
	goto u
eA:
	lY = Fn11985(m, c6, c5, 1)
	a = m.M
	aF = base.F64_neg(lY)
	goto u
ez:
	lX = Fn11982(m, c6, c5)
	a = m.M
	aF = lX
	goto u
bH:
	if !(u(dW) < 2146435072) {
		aG = base.F64_sub(O, O)
		goto v
	}
	ix = Fn11984(m, O, bv)
	a = m.M
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 8)))
	c8 = *D(p.Add(a, u(bv)))
	switch ix & 3 {
	default:
	case 1:
		goto eC
	case 2:
		goto eD
	case 3:
		goto eE
	}
	l7 = Fn11982(m, c8, c7)
	a = m.M
	aG = l7
	goto v
eE:
	ma = Fn11985(m, c8, c7, 1)
	a = m.M
	aG = ma
	goto v
eD:
	l9 = Fn11982(m, c8, c7)
	a = m.M
	aG = base.F64_neg(l9)
	goto v
eC:
	l8 = Fn11985(m, c8, c7, 1)
	a = m.M
	aG = base.F64_neg(l8)
	goto v
bI:
	if !(u(dX) < 2146435072) {
		aH = base.F64_sub(O, O)
		goto w
	}
	iz = Fn11984(m, O, bw)
	a = m.M
	c9 = *D(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 8)))
	da = *D(p.Add(a, u(bw)))
	switch iz & 3 {
	default:
	case 1:
		goto eF
	case 2:
		goto eG
	case 3:
		goto eH
	}
	mc = Fn11985(m, da, c9, 1)
	a = m.M
	aH = mc
	goto w
eH:
	mf = Fn11982(m, da, c9)
	a = m.M
	aH = base.F64_neg(mf)
	goto w
eG:
	me = Fn11985(m, da, c9, 1)
	a = m.M
	aH = base.F64_neg(me)
	goto w
eF:
	md = Fn11982(m, da, c9)
	a = m.M
	aH = md
	goto w
L:
	ml = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	mm = *D(p.Add(a, u(ap)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = mm
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ml
	m.G0 = b + 256
	return
bJ:
	fT = d(0.8301572857837595)
	*D(p.Add(a, v(u(b))+64)) = base.F64_add(base.F64_mul(base.F64_div(fN, aS), fT), d(0.28867513459481287))
	*D(p.Add(a, v(u(b))+56)) = base.F64_add(base.F64_mul(base.F64_div(fO, aS), fT), d(0.5))
	aJ = b + 56
	switch fe {
	case 0:
		goto eI
	case 1:
		goto eJ
	default:
		ap = aJ
		goto L
	case 3, 5:
		goto eK
	case 6:
		goto eL
	}
bL:
	mg = *D(p.Add(a, base.MemoryEA(m, v(u(fg<<3)), 10981608, 8)))
	mh = *D(p.Add(a, v(u(b))+64))
	*D(p.Add(a, v(u(b))+64)) = base.F64_add(base.F64_mul(aS, mg), mh)
	fP = d(0.6615845383)
	fQ = base.F64_mul(base.F64_convert_i32_s(base.I32_extend8_s(dZ-ff*5+-2)), fP)
	fR = base.F64_add(fQ, fQ)
	if 9 < dZ {
		goto eM
	}
	fS = fR
eN:
	mi = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, v(u(b))+56)) = base.F64_add(base.F64_mul(base.F64_mul(fS, d(0.9103832815309029)), aS), mi)
	ap = b + 56
	goto L
bM:
	iE = i(m.ExcTag)
	mo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4))) = 10891920
	iF = Fn8971(m, b7+8)
	a = m.M
	iG = Fn8959(m, b7)
	a = m.M
	{
		m.ExcTag = u(iE)
		m.ExcVals[0] = v(mo)
		m.ExcPending = 1
	}
	goto b
eM:
	fS = base.F64_add(fR, fP)
	goto eN
eK:
	iN = Fn42412(m, t, b+56)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		c = aJ
		goto a
	}
	ap = aJ
	goto L
eL:
	iL = Fn42411(m, b, t, b+56, b+88)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		c = aJ
		goto a
	}
	mj = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = mj
	mk = *D(p.Add(a, v(u(b))+88))
	*D(p.Add(a, v(u(b))+240)) = base.F64_convert_i32_s(iL + base.I32_trunc_sat_f64_s(mk)<<4)
	ap = b + 240
	goto L
eJ:
	iJ = Fn42411(m, b, t, b+56, b+240)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		c = aJ
		goto a
	}
	ap = b + 240
	goto L
eI:
	iH = Fn42411(m, b, t, b+56, b+240)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		c = aJ
		goto a
	}
	ap = b + 240
	goto L
bt:
	iQ = i(m.ExcTag)
	mp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fh = b + 240
	*I(p.Add(a, base.MemoryEA(m, v(u(fh)), 0, 4))) = 10891920
	iR = Fn8971(m, b+248)
	a = m.M
	iS = Fn8959(m, fh)
	a = m.M
	{
		m.ExcTag = u(iQ)
		m.ExcVals[0] = v(mp)
		m.ExcPending = 1
	}
	c = P
	goto a
}
func Fn46398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a4, c, a5, a6, o, a7, a8, a9, ba, bb, bc, bd, t, be, G, bf i
	var av, bg, bh, bi, bj, q, bk, bl, bm, bn, bo, bp, bq, w, br, H i
	var bs, aw, bt, bu, bv, bw, r, bx, by, bz, bA, bB, bC, bD, x, bE i
	var K, bF, ax, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ay, e, bQ i
	var bR, L, az, bS, N, aA, bT, O, aB, y, aC, P, aD, Q, bU, R i
	var T, bV, U, V, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aE i
	var f, b7, b8, W, aF, b9, X, aG, ca, Y, aH, z, aI, Z, aJ, aa i
	var cb, ab, ac, cc, ad, ae, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, aK, g, co, cp, af, aL, cq, ag, aM, cr, ah, aN, A, aO, ai i
	var aP, aj, cs, ak, al, ct, am, an, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, aQ, cD, cE, cF, cG, cH, cI, s, cJ, cK, cL, cM, cN, cO, cP i
	var C, cQ, ao, cR, aR, cS, cT, cU, cV, cW, cX, cY, ap, cZ, c0, c1 i
	var c2, c3, c4, c5, c6, c7, aq, c8, c9, aS, da, l, db, dc, dd, de i
	var df, dg, dh, n, di, dj, dk, dl, dm, dn, ar, do, dp, h, aT, aU i
	var aV, dq, dr, D, ds, as, dt, at, du, dv, dw, dx, dy, dz, dA, dB i
	var dC, dD, E, dE, aW, dF, aX, aY, dG, dH, aZ, a0, dI, dJ, dK, dL i
	var dM, dN, dO, dP, dQ, dR, dS, dT, au, dU, dV, F, dW, dX, dY, dZ i
	var d0, d, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee i
	var ef, eg, eh, ei, ej, ek i
	var el, em, en, eo, a1, ep, a2, eq, er, a3, es, et, eu, ev, ew, ex j
	var ey, ez, eA, eB j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, br, bE, bW, bZ, b1, cd, cg, ci, cu, cx, cz, cQ, ds, dB, dE
	a4 = m.G0
	c = a4 - 160
	m.G0 = c
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 200, 4)))
	o = m.T0[a6].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto g
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if a8 < 0 {
		goto n
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = a9
	el = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = el
o:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	be = base.B2i32(t < 0)
	if t < 0 {
		goto p
	}
	G = t
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = G
	bf = *I(p.Add(a, v(u(c))+128))
	if t < 0 {
		goto r
	}
	av = c + 128
s:
	bg = Fn52155(m, l2, av, G)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+252)) = bg
	bi = *I(p.Add(a, u(l1)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 204, 4)))
	q = m.T0[bj].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if bl < 0 {
		goto t
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = bm
	em = *J(p.Add(a, u(q)))
	*J(p.Add(a, v(u(c))+112)) = em
u:
	bq = *I(p.Add(a, v(u(c))+116))
	w = i(*S(p.Add(a, v(u(c))+123)))
	br = base.B2i32(w < 0)
	if w < 0 {
		goto v
	}
	H = w
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = H
	bs = *I(p.Add(a, v(u(c))+112))
	if w < 0 {
		goto x
	}
	aw = c + 112
y:
	bt = Fn52155(m, l2, aw, H)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+260)) = bt
	bv = *I(p.Add(a, u(l1)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 160, 4)))
	r = m.T0[bw].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if by < 0 {
		goto z
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = bz
	en = *J(p.Add(a, u(r)))
	*J(p.Add(a, v(u(c))+96)) = en
A:
	bD = *I(p.Add(a, v(u(c))+100))
	x = i(*S(p.Add(a, v(u(c))+107)))
	bE = base.B2i32(x < 0)
	if x < 0 {
		goto B
	}
	K = x
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4))) = K
	bF = *I(p.Add(a, v(u(c))+96))
	if x < 0 {
		goto D
	}
	ax = c + 96
E:
	bG = Fn52155(m, l2, ax, K)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+600)) = bG
	bI = *I(p.Add(a, u(l1)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 176, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+400)) = base.I64_extend_i32_u(bK)
	bM = *I(p.Add(a, u(l1)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 168, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ay = bO + -1
	if u(ay) < 3 {
		goto F
	}
	e = Fn9626(m, c+144)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = 0
	az = Fn64572(m, bR, 65536, L, L)
	a = m.M
	if az == L {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 1
G:
	bS = *I(p.Add(a, u(e)))
	N = 0
	aA = Fn64572(m, bS, 2, N, N)
	a = m.M
	if aA == N {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 10004
H:
	bT = *I(p.Add(a, u(e)))
	O = 0
	aB = Fn64572(m, bT, 128, O, O)
	a = m.M
	if aB == O {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 101
I:
	y = 30
J:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[32]))), 0, 1))))
	if aC == 47 {
		goto h
	}
	if aC == 92 {
		goto h
	}
	P = -1
	aD = y + P
	if aD != P {
		y = aD
		goto J
	}
	Q = P
K:
	bU = *I(p.Add(a, u(e)))
	R = 0
	T = Fn64572(m, bU, 64, R, R)
	a = m.M
	if T == R {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 29 - Q
	*I(p.Add(a, u(T))) = Q + 503874
L:
	bV = *I(p.Add(a, u(e)))
	U = 0
	V = Fn64572(m, bV, 256, U, U)
	a = m.M
	if V == U {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 26
	*I(p.Add(a, u(V))) = 389680
M:
	*I(p.Add(a, v(u(c))+32)) = 1205744
	bW = Fn9627(m, e, 10004, c+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto N
	}
	b1 = Fn9629(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a1 = 0
O:
	*J(p.Add(a, v(u(l0))+424)) = a1
	b3 = *I(p.Add(a, u(l1)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 184, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aE = b5 + -1
	if u(aE) < 3 {
		goto P
	}
	f = Fn9626(m, c+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	W = 0
	aF = Fn64572(m, b8, 65536, W, W)
	a = m.M
	if aF == W {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 1
Q:
	b9 = *I(p.Add(a, u(f)))
	X = 0
	aG = Fn64572(m, b9, 2, X, X)
	a = m.M
	if aG == X {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 10004
R:
	ca = *I(p.Add(a, u(f)))
	Y = 0
	aH = Fn64572(m, ca, 128, Y, Y)
	a = m.M
	if aH == Y {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 143
S:
	z = 30
T:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[32]))), 0, 1))))
	if aI == 47 {
		goto i
	}
	if aI == 92 {
		goto i
	}
	Z = -1
	aJ = z + Z
	if aJ != Z {
		z = aJ
		goto T
	}
	aa = Z
U:
	cb = *I(p.Add(a, u(f)))
	ab = 0
	ac = Fn64572(m, cb, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 29 - aa
	*I(p.Add(a, u(ac))) = aa + 503874
V:
	cc = *I(p.Add(a, u(f)))
	ad = 0
	ae = Fn64572(m, cc, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 30
	*I(p.Add(a, u(ae))) = 389540
W:
	*I(p.Add(a, v(u(c))+16)) = 1231708
	cd = Fn9627(m, f, 10004, c+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto X
	}
	ci = Fn9629(m, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a2 = 0
Y:
	*J(p.Add(a, v(u(l0))+408)) = a2
	ck = *I(p.Add(a, u(l1)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 192, 4)))
	cm = m.T0[cl].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aK = cm + -1
	if u(aK) < 3 {
		goto Z
	}
	g = Fn9626(m, c+144)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	af = 0
	aL = Fn64572(m, cp, 65536, af, af)
	a = m.M
	if aL == af {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 1
aa:
	cq = *I(p.Add(a, u(g)))
	ag = 0
	aM = Fn64572(m, cq, 2, ag, ag)
	a = m.M
	if aM == ag {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 10004
ab:
	cr = *I(p.Add(a, u(g)))
	ah = 0
	aN = Fn64572(m, cr, 128, ah, ah)
	a = m.M
	if aN == ah {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 185
ac:
	A = 30
ad:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[32]))), 0, 1))))
	if aO == 47 {
		goto j
	}
	if aO == 92 {
		goto j
	}
	ai = -1
	aP = A + ai
	if aP != ai {
		A = aP
		goto ad
	}
	aj = ai
ae:
	cs = *I(p.Add(a, u(g)))
	ak = 0
	al = Fn64572(m, cs, 64, ak, ak)
	a = m.M
	if al == ak {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = 29 - aj
	*I(p.Add(a, u(al))) = aj + 503874
af:
	ct = *I(p.Add(a, u(g)))
	am = 0
	an = Fn64572(m, ct, 256, am, am)
	a = m.M
	if an == am {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = 29
	*I(p.Add(a, u(an))) = 388667
ag:
	*I(p.Add(a, u(c))) = 1273685
	cu = Fn9627(m, g, 10004, c)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto ah
	}
	cz = Fn9629(m, g)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a3 = 2
ai:
	*J(p.Add(a, v(u(l0))+416)) = a3
	cB = *I(p.Add(a, u(l1)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+-148)), 0, 4)))
	aQ = l1 + cC
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 92, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 1))) = b(base.B2i32(cF == 3))
	cH = *I(p.Add(a, u(l1)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 152, 4)))
	s = m.T0[cI].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if cK < 0 {
		goto aj
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = cL
	es = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = es
ak:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	cQ = base.B2i32(C < 0)
	if C < 0 {
		goto al
	}
	ao = C
am:
	*I(p.Add(a, v(u(l0))+232)) = ao
	cR = *I(p.Add(a, v(u(c))+144))
	if C < 0 {
		goto an
	}
	aR = c + 144
ao:
	cS = Fn52155(m, l2, aR, ao)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+228)) = cS
	cU = *I(p.Add(a, u(l1)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 136, 4)))
	et = m.T0[cV].(func(*base.Module, i) j)(m, l1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	cX = Fn52007(m, base.I32_wrap_i64(et), 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 16, 4)))
	cZ = Fn9478(m, ap)
	a = m.M
	*I(p.Add(a, v(u(l0))+588)) = cZ
	c0 = Fn9478(m, ap)
	a = m.M
	c1 = Fn52155(m, l2, ap, c0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+584)) = c1
	c3 = *I(p.Add(a, u(l1)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 144, 4)))
	eu = m.T0[c4].(func(*base.Module, i) j)(m, l1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	c6 = Fn52007(m, base.I32_wrap_i64(eu), 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 20, 4)))
	c8 = Fn9478(m, aq)
	a = m.M
	*I(p.Add(a, v(u(l0))+596)) = c8
	c9 = Fn9478(m, aq)
	a = m.M
	aS = Fn52155(m, l2, aq, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+592)) = aS
	l = 1
	db = *I(p.Add(a, v(u(l0))+252))
	if db == 0 {
		d = l
		goto c
	}
	dc = *I(p.Add(a, v(u(l0))+260))
	if dc == 0 {
		d = l
		goto c
	}
	dd = *I(p.Add(a, v(u(l0))+600))
	if dd == 0 {
		d = l
		goto c
	}
	de = *I(p.Add(a, v(u(l0))+228))
	if de == 0 {
		d = l
		goto c
	}
	if aS == 0 {
		d = l
		goto c
	}
	df = *I(p.Add(a, v(u(l0))+584))
	if df == 0 {
		d = l
		goto c
	}
	dg = *I(p.Add(a, u(l1)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 212, 4)))
	n = m.T0[dh].(func(*base.Module, i) i)(m, l1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 28, 4)))
	dl = m.T0[dk].(func(*base.Module, i) i)(m, n)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	if dl != 0 {
		d = 0
		goto c
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ar = *I(p.Add(a, v(u(l2))+4))
	if u(dn-ar) < 16 {
		goto ap
	}
	*I(p.Add(a, v(u(l2))+4)) = ar + 16
	h = ar
aq:
	if h == 0 {
		d = 1
		goto c
	}
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aT
	*J(p.Add(a, v(u(h))+4)) = 0
	*I(p.Add(a, u(h))) = l2
	aU = aT
ar:
	aV = aU + 1
	Fn7985(m, c+84, aV)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	dr = *I(p.Add(a, v(u(c))+84))
	D = i(*S(p.Add(a, v(u(c))+95)))
	ds = base.B2i32(D < 0)
	if D < 0 {
		goto as
	}
	as = c + 84
at:
	dt = *I(p.Add(a, v(u(c))+88))
	if D < 0 {
		goto au
	}
	at = D
av:
	Fn46396(m, c+72, as, as+at, at)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto k
	}
	dv = *I(p.Add(a, u(n)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 40, 4)))
	dx = m.T0[dw].(func(*base.Module, i, i) i)(m, n, c+72)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto l
	}
	if dx == 0 {
		F = 3
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+56)) = 0
	dz = *I(p.Add(a, u(n)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 52, 4)))
	dB = m.T0[dA].(func(*base.Module, i, i, i) i)(m, n, c+72, c+56)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto f
	}
	dD = *I(p.Add(a, v(u(c))+56))
	E = i(*S(p.Add(a, v(u(c))+67)))
	dE = base.B2i32(E < 0)
	if E < 0 {
		goto aw
	}
	aW = c + 56
ax:
	dF = *I(p.Add(a, v(u(c))+60))
	if E < 0 {
		goto ay
	}
	aX = E
az:
	aY = Fn52155(m, l2, aW, aX)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto f
	}
	if aY == 0 {
		goto aA
	}
	*I(p.Add(a, v(u(c))+48)) = aY
	dH = *I(p.Add(a, v(u(c))+60))
	aZ = i(*S(p.Add(a, v(u(c))+67)))
	if aZ < 0 {
		goto aB
	}
	a0 = aZ
aC:
	*I(p.Add(a, v(u(c))+52)) = a0
	dI = Fn24266(m, h, c+48)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto f
	}
	au = dI
aD:
	dU = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < dU {
		F = au
		goto m
	}
	dV = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, dV)
	a = m.M
	F = au
m:
	dW = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < dW {
		goto aE
	}
	dX = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, dX)
	a = m.M
aE:
	dY = i(*S(p.Add(a, v(u(c))+95)))
	if -1 < dY {
		goto aF
	}
	dZ = *I(p.Add(a, v(u(c))+84))
	d0 = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, dZ, d0&2147483647)
	a = m.M
aF:
	if F == 0 {
		aU = aV
		goto ar
	}
	if F != 3 {
		goto aG
	}
	*I(p.Add(a, v(u(l0))+152)) = h
	d = 0
c:
	d1 = i(*S(p.Add(a, v(u(c))+155)))
	if -1 < d1 {
		goto aH
	}
	d2 = *I(p.Add(a, v(u(c))+144))
	Fn9058(m, d2)
	a = m.M
aH:
	d3 = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < d3 {
		goto aI
	}
	d4 = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, d4)
	a = m.M
aI:
	d5 = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < d5 {
		goto aJ
	}
	d6 = *I(p.Add(a, v(u(c))+112))
	Fn9058(m, d6)
	a = m.M
aJ:
	d7 = i(*S(p.Add(a, v(u(c))+139)))
	if -1 < d7 {
		goto aK
	}
	d8 = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, d8)
	a = m.M
aK:
	m.G0 = c + 160
	return d
n:
	ba = *I(p.Add(a, u(o)))
	bb = *I(p.Add(a, v(u(o))+4))
	Fn16351(m, c+128, ba, bb)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		goto o
	}
g:
	return 0
p:
	G = bd
	goto q
d:
	ei = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < ej {
		goto aL
	}
	ek = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, ek)
	a = m.M
aL:
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto g
r:
	av = bf
	goto s
t:
	bn = *I(p.Add(a, u(q)))
	bo = *I(p.Add(a, v(u(q))+4))
	Fn16351(m, c+112, bn, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	goto u
v:
	H = bq
	goto w
e:
	ef = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < eg {
		goto aM
	}
	eh = *I(p.Add(a, v(u(c))+112))
	Fn9058(m, eh)
	a = m.M
aM:
	{
		m.ExcTag = u(ef)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto d
x:
	aw = bs
	goto y
z:
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	Fn16351(m, c+96, bA, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto e
	}
	goto A
B:
	K = bD
	goto C
a:
	ec = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ed = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < ed {
		goto aN
	}
	ee = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, ee)
	a = m.M
aN:
	{
		m.ExcTag = u(ec)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto e
D:
	ax = bF
	goto E
F:
	a1 = base.I64_extend_i32_u(ay)
	goto O
h:
	Q = y
	goto K
N:
	bY = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = Fn9629(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(eo)
		m.ExcPending = 1
	}
	goto a
P:
	a2 = base.I64_extend_i32_u(aE)
	goto Y
i:
	aa = z
	goto U
X:
	cf = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = Fn9629(m, f)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
	goto a
Z:
	er = *J(p.Add(a, base.MemoryEA(m, v(u(aK<<3)), 11021464, 8)))
	a3 = er
	goto ai
j:
	aj = A
	goto ae
ah:
	cw = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = Fn9629(m, g)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(eq)
		m.ExcPending = 1
	}
	goto a
aj:
	cM = *I(p.Add(a, u(s)))
	cN = *I(p.Add(a, v(u(s))+4))
	Fn16351(m, c+144, cM, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ak
al:
	ao = cP
	goto am
b:
	d9 = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < ea {
		goto aO
	}
	eb = *I(p.Add(a, v(u(c))+144))
	Fn9058(m, eb)
	a = m.M
aO:
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto a
an:
	aR = cR
	goto ao
ap:
	do = Fn52150(m, l2, 16)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	h = do
	goto aq
aA:
	au = 1
	goto aD
k:
	dQ = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < dR {
		goto aP
	}
	dS = *I(p.Add(a, v(u(c))+84))
	dT = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, dS, dT&2147483647)
	a = m.M
aP:
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto b
as:
	as = dr
	goto at
au:
	at = dt
	goto av
l:
	dN = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < dO {
		goto aQ
	}
	dP = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, dP)
	a = m.M
aQ:
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto k
f:
	dK = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < dL {
		goto aR
	}
	dM = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, dM)
	a = m.M
aR:
	{
		m.ExcTag = u(dK)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto l
aw:
	aW = dD
	goto ax
ay:
	aX = dF
	goto az
aB:
	a0 = dH
	goto aC
aG:
	d = 1
	goto c
}
func Fn54133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var gb, c, gc, bt, gd, C, ge, cg, ch, ci, bu, gf, dm, dn, do, dp i
	var dq, cj, dr, aj, ds, dt, gg, du, dv, gh, ck, gi, gj, gk, gl, dw i
	var gm, gn, gp, gq, gr, gs, dx, d, gt, gu, bv, gv, bw, gw, bx, dy i
	var aD, dz, dA, dB, by, dC, dD, dE, gx, bz, gy, gz, gA, gB, gC, f i
	var gD, e, gE, bA, bB, bC, W, gF, aE, ak, bD, al, D, bE, dF, gG i
	var aF, dG, dH, aG, gH, aH, dI, dJ, aI, gI, aJ, dK, dL, dM, aK, gJ i
	var dN, N, l, n, gK, bF, cl, gL, dO, dP, dQ, cm, cn, bG, am, an i
	var bH, dR, gM, dS, ao, co, cp, dT, dU, dV, dW, dX, dY, dZ, d0, E i
	var ap, bI, d1, gN, aL, d2, d3, aM, gO, aN, d4, d5, aO, gP, aP, d6 i
	var d7, d8, aQ, gQ, d9, O, o, q, gR, bJ, cq, gS, ea, eb, ec, cr i
	var cs, bK, aq, ar, bL, ed, gT, ee, as, ct, cu, ef, eg, eh, ei, ej i
	var ek, el, em, gU, gV, gW, bM, gX, gY, gZ, g0, g1, g2, cv, g3, g4 i
	var g5, g6, bN, bO, X, bP, g7, Y, Z, g8, aR, g9, aa, cw, ha, cx i
	var ab, en, F, aS, bQ, eo, hb, aT, ep, aU, hc, aV, eq, er, aW, hd i
	var aX, es, et, eu, aY, he, ev, P, r, s, hf, bR, cy, hg, ew, ex i
	var ey, cz, cA, bS, at, au, bT, ez, hh, eA, aZ, cB, cC, cD, eB, eC i
	var eD, eE, eF, cE, eG, eH, cF, cG, a0, eI, eJ, a1, hi, ac, cH, cI i
	var ad, eK, G, a2, bU, eL, hj, a3, eM, a4, hk, a5, eN, eO, a6, hl i
	var a7, eP, eQ, eR, a8, hm, eS, Q, t, w, hn, bV, cJ, ho, eT, eU i
	var eV, cK, cL, bW, av, aw, bX, eW, hp, eX, a9, cM, cN, cO, eY, eZ i
	var e0, e1, e2, cP, e3, e4, cQ, e5, e6, e7, hq, hr, hs, cR, e8, ht i
	var hu, e9, bY, hv, bZ, hw, ae, hx, b0, hy, b1, hz, b2, cS, hA, cT i
	var af, fa, K, ba, b3, fb, hB, bb, fc, bc, hC, bd, fd, fe, be, hD i
	var bf, ff, fg, fh, bg, hE, fi, R, x, y, hF, b4, cU, hG, fj, fk i
	var fl, cV, cW, b5, ax, ay, b6, fm, hH, fn, bh, cX, cY, cZ, fo, fp i
	var fq, fr, fs, c0, ft, fu, c1, fv, az, hI, b7, hJ, c2, hK, c3, fw i
	var fx, fy, c4, T, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW i
	var ag, bi, fz, fA, hX, ah, hY, b8, hZ, b9, h0, ca, c5, c6, ai, fB i
	var L, bj, cb, fC, h1, bk, fD, bl, h2, bm, fE, fF, bn, h3, bo, fG i
	var fH, fI, bp, h4, fJ, U, z, A, h5, cc, c7, h6, fK, fL, fM, c8 i
	var c9, cd, aA, aB, ce, fN, h7, fO, bq, da, db, dc, fP, fQ, fR, fS i
	var fT, dd, fU, fV, de, fW, fX, fY, h8, h9, ia, df, fZ, f0, ib, ic i
	var aC, id, cf, ie, dg, ig, dh, f1, f2, f3, V, ih, ii, ij, ik, il i
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB i
	var g, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ i
	var iR, iS, iT, iU, f4, f5, iV, br, f6, iW, f7, iX, f8, iY, f9, iZ i
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf i
	var jg, jh, ji, jj, jk, jl, jm, jn, ga, di, dj, dk, dl i
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, bs, jC j
	var jD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gd, gv, gF, g7, g9, hi, hw, hy, hJ, hN, hX, hZ, ie, ij
	gb = m.G0
	c = gb - 112
	m.G0 = c
	base.MemoryFill(m, c+48, i(0), i(60))
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	gd = base.B2i32(bt < 0)
	if bt < 0 {
		goto aa
	}
	C = bt
ab:
	if C == 0 {
		goto r
	}
	ge = *I(p.Add(a, u(l1)))
	if bt < 0 {
		goto ac
	}
	cg = l1
ad:
	ch = 0
	ci = cg + -1
ae:
	if C == ch {
		goto r
	}
	bu = ch + 1
	gf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci+C)), 0, 1))))
	if gf != 47 {
		ch = bu
		ci = ci + -1
		goto ae
	}
	if bu == 1 {
		goto r
	}
	dm = C - bu
	dn = 1
	do = dm + dn
	if u(dn) < u(do) {
		goto af
	}
r:
	dp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(dp)
	*B(p.Add(a, u(l0))) = b(dp)
s:
	jc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < jc {
		goto ag
	}
	jd = *I(p.Add(a, v(u(c))+84))
	je = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, jd, je&2147483647)
	a = m.M
ag:
	jf = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < jf {
		goto ah
	}
	jg = *I(p.Add(a, v(u(c))+72))
	jh = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, jg, jh&2147483647)
	a = m.M
ah:
	ji = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < ji {
		goto ai
	}
	jj = *I(p.Add(a, v(u(c))+60))
	jk = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, jj, jk&2147483647)
	a = m.M
ai:
	jl = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < jl {
		goto aj
	}
	jm = *I(p.Add(a, v(u(c))+48))
	jn = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, jm, jn&2147483647)
	a = m.M
aj:
	m.G0 = c + 112
	return
af:
	dq = bu ^ -1
	if u(dq+C) < u(C) {
		goto ak
	}
	cj = C
al:
	dr = dq + (C - cj)
	aj = cj
am:
	if aj == 0 {
		goto an
	}
	ds = aj + -1
	dt = dr + 1
	gg = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg+-1+aj)), 0, 1))))
	if gg != 47 {
		dr = dt
		aj = ds
		goto am
	}
	if 1 < u(aj) {
		goto ao
	}
an:
	du = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(du)
	*B(p.Add(a, u(l0))) = b(du)
	goto s
aa:
	C = gc
	goto ab
ac:
	cg = ge
	goto ad
ak:
	cj = dm
	goto al
ao:
	dv = Fn7955(m, c+36, l1, 0, ds, c+24)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto h
	}
	ck = c + 96
	gi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < gi {
		goto ap
	}
	gj = *I(p.Add(a, v(u(c))+96))
	gk = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, gj, gk&2147483647)
	a = m.M
ap:
	jo = *J(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8))) = jo
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(dv+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = gl
	dw = Fn7955(m, c+36, l1, aj, dt, c+24)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto h
	}
	gn = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < gn {
		goto aq
	}
	gp = *I(p.Add(a, v(u(c))+48))
	gq = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, gp, gq&2147483647)
	a = m.M
aq:
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(dw+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = gr
	jp = *J(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 8)))
	*J(p.Add(a, v(u(c))+48)) = jp
	Fn54134(m, c+48, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto h
	}
	dx = -1
	d = Fn7955(m, c+36, l1, do, dx, c+24)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto h
	}
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	gv = base.B2i32(bv < 0)
	if bv < 0 {
		goto ar
	}
	bw = bv
as:
	if bw == 0 {
		dD = dx
		goto at
	}
	gw = *I(p.Add(a, u(d)))
	if bv < 0 {
		goto au
	}
	bx = d
av:
	dy = bx + bw
	aD = bx
	dz = bw
aw:
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if dA == 35 {
		by = aD
		goto A
	}
	if dA == 46 {
		by = aD
		goto A
	}
	dB = dz + -1
	if dB != 0 {
		aD = aD + 1
		dz = dB
		goto aw
	}
	by = dy
A:
	if by == dy {
		goto ax
	}
	dC = by - bx
ay:
	dD = dC
at:
	dE = Fn7955(m, c+24, d, 0, dD, c+12)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto o
	}
	bz = c + 60
	gy = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < gy {
		goto az
	}
	gz = *I(p.Add(a, v(u(c))+60))
	gA = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, gz, gA&2147483647)
	a = m.M
az:
	jq = *J(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = jq
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(dE+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = gB
	Fn54134(m, bz, 0)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto o
	}
	f = Fn9646(m, c+24, 11153801)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto o
	}
	e = Fn9646(m, c+12, 11153805)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto B
	}
	bA = 0
	bB = *I(p.Add(a, u(d)))
	bC = *I(p.Add(a, v(u(d))+4))
	W = i(*S(p.Add(a, v(u(d))+11)))
	gF = base.B2i32(W < bA)
	if W < bA {
		goto aA
	}
	aE = W
aB:
	if aE < 3 {
		goto p
	}
	if W < bA {
		goto aC
	}
	ak = d
aD:
	bD = ak + aE
	al = aE
	D = ak
aE:
	bE = al + -2
	dF = 0
	if D&3 == dF {
		goto C
	}
	if bE == 0 {
		goto C
	}
	gG = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if gG != 35 {
		goto aF
	}
	am = D
	an = bE
i:
	bH = am
	dR = an
aG:
	gM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	if gM != 35 {
		goto aH
	}
	ao = bH
aI:
	if ao == 0 {
		goto t
	}
	co = ao
	cp = 11153801
	dT = 3
aJ:
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 1))))
	if dU != dV {
		goto aK
	}
	dW = 1
	dX = dT + -1
	if dX != 0 {
		co = co + dW
		cp = cp + dW
		dT = dX
		goto aJ
	}
	dY = 0
aL:
	if dY == 0 {
		goto aM
	}
	dZ = ao + 1
	d0 = bD - dZ
	if 3 <= d0 {
		al = d0
		D = dZ
		goto aE
	}
t:
	E = ak
	ap = aE
aN:
	bI = ap + -2
	d1 = 0
	if E&3 == d1 {
		goto D
	}
	if bI == 0 {
		goto D
	}
	gN = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if gN != 35 {
		goto aO
	}
	aq = E
	ar = bI
j:
	bL = aq
	ed = ar
aP:
	gT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	if gT != 35 {
		goto aQ
	}
	as = bL
aR:
	if as == 0 {
		goto p
	}
	ct = as
	cu = 11153810
	ef = 3
aS:
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 1))))
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 1))))
	if eg != eh {
		goto aT
	}
	ei = 1
	ej = ef + -1
	if ej != 0 {
		ct = ct + ei
		cu = cu + ei
		ef = ej
		goto aS
	}
	ek = 0
aU:
	if ek == 0 {
		goto aV
	}
	el = as + 1
	em = bD - el
	if em < 3 {
		goto p
	}
	E = el
	ap = em
	goto aN
E:
	jz = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = jz
	jA = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = jA
	jB = *J(p.Add(a, u(bz)))
	bs = 0
	*J(p.Add(a, u(bz))) = bs
	*J(p.Add(a, v(u(l0))+12)) = jB
	ga = 56
	f5 = c + ga
	iV = *I(p.Add(a, base.MemoryEA(m, v(u(f5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = iV
	br = 0
	*I(p.Add(a, u(f5))) = br
	f6 = c + 68
	iW = *I(p.Add(a, base.MemoryEA(m, v(u(f6)), 0, 4)))
	*I(p.Add(a, u(f6))) = br
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = iW
	f7 = c + 80
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(f7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = iX
	*I(p.Add(a, u(f7))) = br
	*J(p.Add(a, v(u(c))+48)) = bs
	*J(p.Add(a, v(u(c))+72)) = bs
	f8 = c + 92
	iY = *I(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = iY
	jC = *J(p.Add(a, v(u(c))+84))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = jC
	*I(p.Add(a, u(f8))) = br
	*J(p.Add(a, v(u(c))+84)) = bs
	f9 = c + 104
	iZ = *I(p.Add(a, base.MemoryEA(m, v(u(f9)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ga)), 0, 4))) = iZ
	jD = *J(p.Add(a, u(ck)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = jD
	*I(p.Add(a, u(f9))) = br
	*J(p.Add(a, u(ck))) = bs
	i0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(i0)
	if -1 < base.I32_extend8_s(f4) {
		goto aW
	}
	i1 = *I(p.Add(a, u(e)))
	i2 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, i1, i2&2147483647)
	a = m.M
aW:
	i3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < i3 {
		goto aX
	}
	i4 = *I(p.Add(a, u(f)))
	i5 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, i4, i5&2147483647)
	a = m.M
aX:
	i6 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < i6 {
		goto aY
	}
	i7 = *I(p.Add(a, u(d)))
	i8 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, i7, i8&2147483647)
	a = m.M
aY:
	i9 = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < i9 {
		goto s
	}
	ja = *I(p.Add(a, v(u(c))+96))
	jb = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, ja, jb&2147483647)
	a = m.M
	goto s
aZ:
	iR = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < iR {
		goto a0
	}
	iS = *I(p.Add(a, u(V)))
	iT = *I(p.Add(a, v(u(V))+8))
	Fn9018(m, iS, iT&2147483647)
	a = m.M
a0:
	iU = i(*B(p.Add(a, v(u(e))+11)))
	f4 = iU
	goto E
h:
	iB = i(m.ExcTag)
	jy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 48
	iC = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 59, 1))))
	if -1 < iC {
		goto a1
	}
	iD = *I(p.Add(a, v(u(g))+48))
	iE = *I(p.Add(a, v(u(g))+56))
	Fn9018(m, iD, iE&2147483647)
	a = m.M
a1:
	iF = i(*S(p.Add(a, v(u(g))+47)))
	if -1 < iF {
		goto a2
	}
	iG = *I(p.Add(a, v(u(g))+36))
	iH = *I(p.Add(a, v(u(g))+44))
	Fn9018(m, iG, iH&2147483647)
	a = m.M
a2:
	iI = i(*S(p.Add(a, v(u(g))+35)))
	if -1 < iI {
		goto a3
	}
	iJ = *I(p.Add(a, v(u(g))+24))
	iK = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, iJ, iK&2147483647)
	a = m.M
a3:
	iL = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < iL {
		goto a4
	}
	iM = *I(p.Add(a, v(u(g))+12))
	iN = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, iM, iN&2147483647)
	a = m.M
a4:
	iO = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < iO {
		goto a5
	}
	iP = *I(p.Add(a, u(g)))
	iQ = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, iP, iQ&2147483647)
	a = m.M
a5:
	{
		m.ExcTag = u(iB)
		m.ExcVals[0] = v(jy)
		m.ExcPending = 1
	}
	return
ar:
	bw = gu
	goto as
au:
	bx = gw
	goto av
ax:
	dC = -1
	goto ay
o:
	ix = i(m.ExcTag)
	jx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iy = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < iy {
		goto a6
	}
	iz = *I(p.Add(a, u(d)))
	iA = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, iz, iA&2147483647)
	a = m.M
a6:
	{
		m.ExcTag = u(ix)
		m.ExcVals[0] = v(jx)
		m.ExcPending = 1
	}
	goto h
B:
	it = i(m.ExcTag)
	jw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iu = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < iu {
		goto a7
	}
	iv = *I(p.Add(a, u(f)))
	iw = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, iv, iw&2147483647)
	a = m.M
a7:
	{
		m.ExcTag = u(it)
		m.ExcVals[0] = v(jw)
		m.ExcPending = 1
	}
	goto o
q:
	g7 = base.B2i32(base.I32_extend8_s(X) < 0)
	if base.I32_extend8_s(X) < 0 {
		goto a8
	}
	Y = X
a9:
	if base.I32_extend8_s(X) < 0 {
		goto ba
	}
	Z = d
bb:
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	g9 = base.B2i32(aR < 0)
	if aR < 0 {
		goto bc
	}
	aa = aR
bd:
	if aa == 0 {
		cG = bA
		goto be
	}
	cw = Z + Y
	if Y < aa {
		goto F
	}
	ha = *I(p.Add(a, u(e)))
	if aR < 0 {
		goto bf
	}
	cx = e
bg:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	en = Y
	F = Z
bh:
	aS = en - aa
	bQ = aS + 1
	eo = 0
	if F&3 == eo {
		goto G
	}
	if bQ == 0 {
		goto G
	}
	hb = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if hb != ab&255 {
		goto bi
	}
	at = F
	au = bQ
k:
	bT = at
	ez = au
bj:
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 1))))
	if hh != ab&255 {
		goto bk
	}
	aZ = bT
bl:
	if aZ == 0 {
		goto F
	}
	cB = 0
	if aa == cB {
		cE = cB
		goto H
	}
	cC = aZ
	cD = cx
	eB = aa
bm:
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 1))))
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 1))))
	if eC != eD {
		goto bn
	}
	eE = 1
	eF = eB + -1
	if eF != 0 {
		cC = cC + eE
		cD = cD + eE
		eB = eF
		goto bm
	}
	cE = cB
H:
	if cE == 0 {
		cF = aZ
		goto bo
	}
	eG = aZ + 1
	eH = cw - eG
	if aa <= eH {
		en = eH
		F = eG
		goto bh
	}
F:
	cF = cw
bo:
	cG = base.B2i32(cF == cw) | base.B2i32(cF-Z == -1)
be:
	if bP == 0 {
		ag = aR
		goto bp
	}
	a0 = 0
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	hi = base.B2i32(a1 < a0)
	if a1 < a0 {
		goto bq
	}
	ac = a1
br:
	if ac == 0 {
		e6 = a0
		goto bs
	}
	cH = Z + Y
	if Y < ac {
		goto I
	}
	if a1 < a0 {
		goto bt
	}
	cI = f
bu:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	eK = Y
	G = Z
bv:
	a2 = eK - ac
	bU = a2 + 1
	eL = 0
	if G&3 == eL {
		goto J
	}
	if bU == 0 {
		goto J
	}
	hj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if hj != ad&255 {
		goto bw
	}
	av = G
	aw = bU
l:
	bX = av
	eW = aw
bx:
	hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 1))))
	if hp != ad&255 {
		goto by
	}
	a9 = bX
bz:
	if a9 == 0 {
		goto I
	}
	cM = 0
	if ac == cM {
		cP = cM
		goto K
	}
	cN = a9
	cO = cI
	eY = ac
bA:
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))))
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 1))))
	if eZ != e0 {
		goto bB
	}
	e1 = 1
	e2 = eY + -1
	if e2 != 0 {
		cN = cN + e1
		cO = cO + e1
		eY = e2
		goto bA
	}
	cP = cM
K:
	if cP == 0 {
		cQ = a9
		goto bC
	}
	e3 = a9 + 1
	e4 = cH - e3
	if ac <= e4 {
		eK = e4
		G = e3
		goto bv
	}
I:
	cQ = cH
bC:
	if cQ == cH {
		goto bD
	}
	e5 = cQ - Z
bE:
	e6 = e5
bs:
	if a1 < a0 {
		goto bF
	}
	e7 = 8
	hq = *I(p.Add(a, base.MemoryEA(m, v(u(f+e7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e7)), 0, 4))) = hq
	jr = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(c))) = jr
bG:
	hs = *I(p.Add(a, v(u(c))+4))
	cR = i(*S(p.Add(a, v(u(c))+11)))
	if cR < 0 {
		goto bH
	}
	e8 = cR
bI:
	if -1 < cR {
		goto bJ
	}
	ht = *I(p.Add(a, u(c)))
	hu = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ht, hu&2147483647)
	a = m.M
bJ:
	e9 = e8 + e6
	if cG != 0 {
		goto bK
	}
	bY = 0
	hv = *I(p.Add(a, v(u(e))+4))
	bZ = i(*S(p.Add(a, v(u(e))+11)))
	hw = base.B2i32(bZ < bY)
	if bZ < bY {
		goto bL
	}
	ae = bZ
bM:
	if ae == 0 {
		c4 = bY
		goto L
	}
	hx = *I(p.Add(a, u(d)))
	b0 = i(*S(p.Add(a, v(u(d))+11)))
	hy = base.B2i32(b0 < 0)
	if b0 < 0 {
		goto bN
	}
	b1 = d
bO:
	hz = *I(p.Add(a, v(u(d))+4))
	if b0 < 0 {
		goto bP
	}
	b2 = b0
bQ:
	cS = b1 + b2
	if b2 < ae {
		goto M
	}
	hA = *I(p.Add(a, u(e)))
	if bZ < bY {
		goto bR
	}
	cT = e
bS:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 1))))
	fa = b2
	K = b1
bT:
	ba = fa - ae
	b3 = ba + 1
	fb = 0
	if K&3 == fb {
		goto N
	}
	if b3 == 0 {
		goto N
	}
	hB = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if hB != af&255 {
		goto bU
	}
	ax = K
	ay = b3
m:
	b6 = ax
	fm = ay
bV:
	hH = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	if hH != af&255 {
		goto bW
	}
	bh = b6
bX:
	if bh == 0 {
		goto M
	}
	cX = 0
	if ae == cX {
		c0 = cX
		goto O
	}
	cY = bh
	cZ = cT
	fo = ae
bY:
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 1))))
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 1))))
	if fp != fq {
		goto bZ
	}
	fr = 1
	fs = fo + -1
	if fs != 0 {
		cY = cY + fr
		cZ = cZ + fr
		fo = fs
		goto bY
	}
	c0 = cX
O:
	if c0 == 0 {
		c1 = bh
		goto b0
	}
	ft = bh + 1
	fu = cS - ft
	if ae <= fu {
		fa = fu
		K = ft
		goto bT
	}
M:
	c1 = cS
b0:
	if c1 == cS {
		goto b1
	}
	fv = c1 - b1
b2:
	c4 = fv
L:
	T = Fn7955(m, c, d, e9, c4-e9, c+111)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto g
	}
	Fn54134(m, T, 0)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto P
	}
	hN = Fn9696(m, c+72, T)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto P
	}
	hT = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < hT {
		goto b3
	}
	hU = *I(p.Add(a, u(T)))
	hV = *I(p.Add(a, v(u(T))+8))
	Fn9018(m, hU, hV&2147483647)
	a = m.M
b3:
	hW = i(*B(p.Add(a, v(u(e))+11)))
	ag = hW
bp:
	if cG != 0 {
		f4 = ag
		goto E
	}
	bi = 0
	fz = *I(p.Add(a, u(e)))
	fA = *I(p.Add(a, v(u(e))+4))
	hX = base.B2i32(base.I32_extend8_s(ag) < bi)
	if base.I32_extend8_s(ag) < bi {
		goto b4
	}
	ah = ag & 255
b5:
	if ah == 0 {
		fX = bi
		goto b6
	}
	hY = *I(p.Add(a, u(d)))
	b8 = i(*S(p.Add(a, v(u(d))+11)))
	hZ = base.B2i32(b8 < 0)
	if b8 < 0 {
		goto b7
	}
	b9 = d
b8:
	h0 = *I(p.Add(a, v(u(d))+4))
	if b8 < 0 {
		goto b9
	}
	ca = b8
ca:
	c5 = b9 + ca
	if ca < ah {
		goto Q
	}
	if base.I32_extend8_s(ag) < bi {
		goto cb
	}
	c6 = e
cc:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 1))))
	fB = ca
	L = b9
cd:
	bj = fB - ah
	cb = bj + 1
	fC = 0
	if L&3 == fC {
		goto R
	}
	if cb == 0 {
		goto R
	}
	h1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if h1 != ai&255 {
		goto ce
	}
	aA = L
	aB = cb
n:
	ce = aA
	fN = aB
cf:
	h7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 1))))
	if h7 != ai&255 {
		goto cg
	}
	bq = ce
ch:
	if bq == 0 {
		goto Q
	}
	da = 0
	if ah == da {
		dd = da
		goto S
	}
	db = bq
	dc = c6
	fP = ah
ci:
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 1))))
	fR = i(*B(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 1))))
	if fQ != fR {
		goto cj
	}
	fS = 1
	fT = fP + -1
	if fT != 0 {
		db = db + fS
		dc = dc + fS
		fP = fT
		goto ci
	}
	dd = da
S:
	if dd == 0 {
		de = bq
		goto ck
	}
	fU = bq + 1
	fV = c5 - fU
	if ah <= fV {
		fB = fV
		L = fU
		goto cd
	}
Q:
	de = c5
ck:
	if de == c5 {
		goto cl
	}
	fW = de - b9
cm:
	fX = fW
b6:
	if base.I32_extend8_s(ag) < bi {
		goto cn
	}
	fY = 8
	h8 = *I(p.Add(a, base.MemoryEA(m, v(u(e+fY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+fY)), 0, 4))) = h8
	jt = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(c))) = jt
co:
	ia = *I(p.Add(a, v(u(c))+4))
	df = i(*S(p.Add(a, v(u(c))+11)))
	if df < 0 {
		goto cp
	}
	fZ = df
cq:
	f0 = fZ + fX
	if -1 < df {
		goto cr
	}
	ib = *I(p.Add(a, u(c)))
	ic = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ib, ic&2147483647)
	a = m.M
cr:
	aC = 0
	id = *I(p.Add(a, v(u(d))+4))
	cf = i(*S(p.Add(a, v(u(d))+11)))
	ie = base.B2i32(cf < aC)
	if cf < aC {
		goto cs
	}
	dg = cf
ct:
	if u(dg) <= u(aC) {
		f3 = -1
		goto cu
	}
	ig = *I(p.Add(a, u(d)))
	if cf < aC {
		goto cv
	}
	dh = d
cw:
	f1 = Fn9462(m, dh+aC, 46, dg-aC)
	a = m.M
	if f1 != 0 {
		goto cx
	}
	f2 = -1
cy:
	f3 = f2
cu:
	V = Fn7955(m, c, d, f0, f3-f0, c+111)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto g
	}
	Fn54134(m, V, 0)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto T
	}
	ij = Fn9696(m, c+84, V)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto T
	}
	goto aZ
p:
	bN = bB
	bO = bC
	X = W
	bP = 0
	goto q
aA:
	aE = bC
	goto aB
aC:
	ak = bB
	goto aD
aM:
	if ao == bD {
		goto t
	}
	if ao-ak != -1 {
		bN = bB
		bO = bC
		X = W
		bP = 1
		goto q
	}
	goto t
u:
	ao = 0
	goto aI
a:
	if N == 0 {
		goto u
	}
	gK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if gK == 35 {
		cn = l
		bG = n
		goto U
	}
	if u(n) < 4 {
		cn = l
		bG = n
		goto U
	}
	bF = l
	cl = n
cz:
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	dO = gL ^ 589505315
	dP = -2139062144
	if (16843008-dO|dO)&dP != dP {
		am = bF
		an = cl
		goto i
	}
	dQ = bF + 4
	cm = cl + -4
	if 3 < u(cm) {
		bF = dQ
		cl = cm
		goto cz
	}
	cn = dQ
	bG = cm
U:
	if bG == 0 {
		goto u
	}
	am = cn
	an = bG
	goto i
C:
	N = base.B2i32(bE != dF)
	l = D
	n = bE
	goto a
aF:
	aF = al + -3
	dG = 0
	dH = base.B2i32(aF != dG)
	aG = D + 1
	if aG&3 == dG {
		N = dH
		l = aG
		n = aF
		goto a
	}
	if aF == 0 {
		N = dH
		l = aG
		n = aF
		goto a
	}
	gH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if gH == 35 {
		am = aG
		an = aF
		goto i
	}
	aH = al + -4
	dI = 0
	dJ = base.B2i32(aH != dI)
	aI = D + 2
	if aI&3 == dI {
		N = dJ
		l = aI
		n = aH
		goto a
	}
	if aH == 0 {
		N = dJ
		l = aI
		n = aH
		goto a
	}
	gI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if gI == 35 {
		am = aI
		an = aH
		goto i
	}
	aJ = al + -5
	dK = 0
	dL = base.B2i32(aJ != dK)
	dM = 3
	aK = D + dM
	if aK&dM == dK {
		N = dL
		l = aK
		n = aJ
		goto a
	}
	if aJ == 0 {
		N = dL
		l = aK
		n = aJ
		goto a
	}
	gJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if gJ == 35 {
		am = aK
		an = aJ
		goto i
	}
	dN = al + -6
	N = base.B2i32(dN != 0)
	l = D + 4
	n = dN
	goto a
aH:
	dS = dR + -1
	if dS != 0 {
		bH = bH + 1
		dR = dS
		goto aG
	}
	goto u
aK:
	dY = dU - dV
	goto aL
aV:
	if as == bD {
		goto p
	}
	if as-ak == -1 {
		bN = bB
		bO = bC
		X = W
		bP = 0
		goto q
	}
	gU = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < gU {
		goto cA
	}
	*I(p.Add(a, v(u(f))+4)) = 3
	gV = *I(p.Add(a, u(f)))
	bM = gV
cB:
	gX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 3, 1))) = b(gX)
	gY = i(*B(p.Add(a, base.MemoryEA(m, 0, 11153812, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bM+2)), 0, 1))) = b(gY)
	gZ = i(*H(p.Add(a, k[33])))
	*H(p.Add(a, u(bM))) = h(gZ)
	g0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < g0 {
		goto cC
	}
	*I(p.Add(a, v(u(e))+4)) = 4
	g1 = *I(p.Add(a, u(e)))
	cv = g1
cD:
	g3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 1))) = b(g3)
	*I(p.Add(a, u(cv))) = 592466723
	g4 = i(*B(p.Add(a, v(u(d))+11)))
	g5 = *I(p.Add(a, v(u(d))+4))
	g6 = *I(p.Add(a, u(d)))
	bN = g6
	bO = g5
	X = g4
	bP = 1
	goto q
v:
	as = 0
	goto aR
b:
	if O == 0 {
		goto v
	}
	gR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if gR == 35 {
		cs = o
		bK = q
		goto V
	}
	if u(q) < 4 {
		cs = o
		bK = q
		goto V
	}
	bJ = o
	cq = q
cE:
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	ea = gS ^ 589505315
	eb = -2139062144
	if (16843008-ea|ea)&eb != eb {
		aq = bJ
		ar = cq
		goto j
	}
	ec = bJ + 4
	cr = cq + -4
	if 3 < u(cr) {
		bJ = ec
		cq = cr
		goto cE
	}
	cs = ec
	bK = cr
V:
	if bK == 0 {
		goto v
	}
	aq = cs
	ar = bK
	goto j
D:
	O = base.B2i32(bI != d1)
	o = E
	q = bI
	goto b
aO:
	aL = ap + -3
	d2 = 0
	d3 = base.B2i32(aL != d2)
	aM = E + 1
	if aM&3 == d2 {
		O = d3
		o = aM
		q = aL
		goto b
	}
	if aL == 0 {
		O = d3
		o = aM
		q = aL
		goto b
	}
	gO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if gO == 35 {
		aq = aM
		ar = aL
		goto j
	}
	aN = ap + -4
	d4 = 0
	d5 = base.B2i32(aN != d4)
	aO = E + 2
	if aO&3 == d4 {
		O = d5
		o = aO
		q = aN
		goto b
	}
	if aN == 0 {
		O = d5
		o = aO
		q = aN
		goto b
	}
	gP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if gP == 35 {
		aq = aO
		ar = aN
		goto j
	}
	aP = ap + -5
	d6 = 0
	d7 = base.B2i32(aP != d6)
	d8 = 3
	aQ = E + d8
	if aQ&d8 == d6 {
		O = d7
		o = aQ
		q = aP
		goto b
	}
	if aP == 0 {
		O = d7
		o = aQ
		q = aP
		goto b
	}
	gQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if gQ == 35 {
		aq = aQ
		ar = aP
		goto j
	}
	d9 = ap + -6
	O = base.B2i32(d9 != 0)
	o = E + 4
	q = d9
	goto b
aQ:
	ee = ed + -1
	if ee != 0 {
		bL = bL + 1
		ed = ee
		goto aP
	}
	goto v
aT:
	ek = eg - eh
	goto aU
cA:
	gW = 3
	*B(p.Add(a, v(u(f))+11)) = b(gW)
	bM = f
	goto cB
cC:
	g2 = 4
	*B(p.Add(a, v(u(e))+11)) = b(g2)
	cv = e
	goto cD
a8:
	Y = bO
	goto a9
ba:
	Z = bN
	goto bb
bc:
	aa = g8
	goto bd
bf:
	cx = ha
	goto bg
w:
	aZ = 0
	goto bl
c:
	if P == 0 {
		goto w
	}
	hf = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if hf == ab&255 {
		cA = r
		bS = s
		goto W
	}
	if u(s) < 4 {
		cA = r
		bS = s
		goto W
	}
	bR = r
	cy = s
cF:
	hg = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	ew = hg ^ ab&255*16843009
	ex = -2139062144
	if (16843008-ew|ew)&ex != ex {
		at = bR
		au = cy
		goto k
	}
	ey = bR + 4
	cz = cy + -4
	if 3 < u(cz) {
		bR = ey
		cy = cz
		goto cF
	}
	cA = ey
	bS = cz
W:
	if bS == 0 {
		goto w
	}
	at = cA
	au = bS
	goto k
G:
	P = base.B2i32(bQ != eo)
	r = F
	s = bQ
	goto c
bi:
	di = 0
	aT = aS + di
	ep = base.B2i32(aT != di)
	aU = F + 1
	if aU&3 == di {
		P = ep
		r = aU
		s = aT
		goto c
	}
	if aT == 0 {
		P = ep
		r = aU
		s = aT
		goto c
	}
	hc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if hc == ab&255 {
		at = aU
		au = aT
		goto k
	}
	aV = aS + -1
	eq = 0
	er = base.B2i32(aV != eq)
	aW = F + 2
	if aW&3 == eq {
		P = er
		r = aW
		s = aV
		goto c
	}
	if aV == 0 {
		P = er
		r = aW
		s = aV
		goto c
	}
	hd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if hd == ab&255 {
		at = aW
		au = aV
		goto k
	}
	aX = aS + -2
	es = 0
	et = base.B2i32(aX != es)
	eu = 3
	aY = F + eu
	if aY&eu == es {
		P = et
		r = aY
		s = aX
		goto c
	}
	if aX == 0 {
		P = et
		r = aY
		s = aX
		goto c
	}
	he = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	if he == ab&255 {
		at = aY
		au = aX
		goto k
	}
	ev = aS + -3
	P = base.B2i32(ev != 0)
	r = F + 4
	s = ev
	goto c
bk:
	eA = ez + -1
	if eA != 0 {
		bT = bT + 1
		ez = eA
		goto bj
	}
	goto w
bn:
	cE = eC - eD
	goto H
g:
	ip = i(m.ExcTag)
	jv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iq = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < iq {
		goto cG
	}
	ir = *I(p.Add(a, u(e)))
	is = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ir, is&2147483647)
	a = m.M
cG:
	{
		m.ExcTag = u(ip)
		m.ExcVals[0] = v(jv)
		m.ExcPending = 1
	}
	goto B
bq:
	ac = eJ
	goto br
bt:
	cI = eI
	goto bu
x:
	a9 = 0
	goto bz
d:
	if Q == 0 {
		goto x
	}
	hn = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if hn == ad&255 {
		cL = t
		bW = w
		goto X
	}
	if u(w) < 4 {
		cL = t
		bW = w
		goto X
	}
	bV = t
	cJ = w
cH:
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	eT = ho ^ ad&255*16843009
	eU = -2139062144
	if (16843008-eT|eT)&eU != eU {
		av = bV
		aw = cJ
		goto l
	}
	eV = bV + 4
	cK = cJ + -4
	if 3 < u(cK) {
		bV = eV
		cJ = cK
		goto cH
	}
	cL = eV
	bW = cK
X:
	if bW == 0 {
		goto x
	}
	av = cL
	aw = bW
	goto l
J:
	Q = base.B2i32(bU != eL)
	t = G
	w = bU
	goto d
bw:
	dj = 0
	a3 = a2 + dj
	eM = base.B2i32(a3 != dj)
	a4 = G + 1
	if a4&3 == dj {
		Q = eM
		t = a4
		w = a3
		goto d
	}
	if a3 == 0 {
		Q = eM
		t = a4
		w = a3
		goto d
	}
	hk = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	if hk == ad&255 {
		av = a4
		aw = a3
		goto l
	}
	a5 = a2 + -1
	eN = 0
	eO = base.B2i32(a5 != eN)
	a6 = G + 2
	if a6&3 == eN {
		Q = eO
		t = a6
		w = a5
		goto d
	}
	if a5 == 0 {
		Q = eO
		t = a6
		w = a5
		goto d
	}
	hl = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	if hl == ad&255 {
		av = a6
		aw = a5
		goto l
	}
	a7 = a2 + -2
	eP = 0
	eQ = base.B2i32(a7 != eP)
	eR = 3
	a8 = G + eR
	if a8&eR == eP {
		Q = eQ
		t = a8
		w = a7
		goto d
	}
	if a7 == 0 {
		Q = eQ
		t = a8
		w = a7
		goto d
	}
	hm = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))))
	if hm == ad&255 {
		av = a8
		aw = a7
		goto l
	}
	eS = a2 + -3
	Q = base.B2i32(eS != 0)
	t = G + 4
	w = eS
	goto d
by:
	eX = eW + -1
	if eX != 0 {
		bX = bX + 1
		eW = eX
		goto bx
	}
	goto x
bB:
	cP = eZ - e0
	goto K
bD:
	e5 = -1
	goto bE
bF:
	Fn7948(m, c, eI, eJ)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto g
	}
	goto bG
bH:
	e8 = hs
	goto bI
bK:
	az = 0
	hI = *I(p.Add(a, v(u(d))+4))
	b7 = i(*S(p.Add(a, v(u(d))+11)))
	hJ = base.B2i32(b7 < az)
	if b7 < az {
		goto cI
	}
	c2 = b7
cJ:
	if u(c2) <= u(az) {
		fy = -1
		goto cK
	}
	hK = *I(p.Add(a, u(d)))
	if b7 < az {
		goto cL
	}
	c3 = d
cM:
	fw = Fn9462(m, c3+az, 46, c2-az)
	a = m.M
	if fw != 0 {
		goto cN
	}
	fx = -1
cO:
	fy = fx
cK:
	c4 = fy
	goto L
bL:
	ae = hv
	goto bM
bN:
	b1 = hx
	goto bO
bP:
	b2 = hz
	goto bQ
bR:
	cT = hA
	goto bS
y:
	bh = 0
	goto bX
e:
	if R == 0 {
		goto y
	}
	hF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if hF == af&255 {
		cW = x
		b5 = y
		goto Y
	}
	if u(y) < 4 {
		cW = x
		b5 = y
		goto Y
	}
	b4 = x
	cU = y
cP:
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	fj = hG ^ af&255*16843009
	fk = -2139062144
	if (16843008-fj|fj)&fk != fk {
		ax = b4
		ay = cU
		goto m
	}
	fl = b4 + 4
	cV = cU + -4
	if 3 < u(cV) {
		b4 = fl
		cU = cV
		goto cP
	}
	cW = fl
	b5 = cV
Y:
	if b5 == 0 {
		goto y
	}
	ax = cW
	ay = b5
	goto m
N:
	R = base.B2i32(b3 != fb)
	x = K
	y = b3
	goto e
bU:
	dk = 0
	bb = ba + dk
	fc = base.B2i32(bb != dk)
	bc = K + 1
	if bc&3 == dk {
		R = fc
		x = bc
		y = bb
		goto e
	}
	if bb == 0 {
		R = fc
		x = bc
		y = bb
		goto e
	}
	hC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	if hC == af&255 {
		ax = bc
		ay = bb
		goto m
	}
	bd = ba + -1
	fd = 0
	fe = base.B2i32(bd != fd)
	be = K + 2
	if be&3 == fd {
		R = fe
		x = be
		y = bd
		goto e
	}
	if bd == 0 {
		R = fe
		x = be
		y = bd
		goto e
	}
	hD = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	if hD == af&255 {
		ax = be
		ay = bd
		goto m
	}
	bf = ba + -2
	ff = 0
	fg = base.B2i32(bf != ff)
	fh = 3
	bg = K + fh
	if bg&fh == ff {
		R = fg
		x = bg
		y = bf
		goto e
	}
	if bf == 0 {
		R = fg
		x = bg
		y = bf
		goto e
	}
	hE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if hE == af&255 {
		ax = bg
		ay = bf
		goto m
	}
	fi = ba + -3
	R = base.B2i32(fi != 0)
	x = K + 4
	y = fi
	goto e
bW:
	fn = fm + -1
	if fn != 0 {
		b6 = b6 + 1
		fm = fn
		goto bV
	}
	goto y
bZ:
	c0 = fp - fq
	goto O
b1:
	fv = -1
	goto b2
cI:
	c2 = hI
	goto cJ
cL:
	c3 = hK
	goto cM
cN:
	fx = fw - c3
	goto cO
P:
	hP = i(m.ExcTag)
	js = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < hQ {
		goto cQ
	}
	hR = *I(p.Add(a, u(T)))
	hS = *I(p.Add(a, v(u(T))+8))
	Fn9018(m, hR, hS&2147483647)
	a = m.M
cQ:
	{
		m.ExcTag = u(hP)
		m.ExcVals[0] = v(js)
		m.ExcPending = 1
	}
	goto g
b4:
	ah = fA
	goto b5
b7:
	b9 = hY
	goto b8
b9:
	ca = h0
	goto ca
cb:
	c6 = fz
	goto cc
z:
	bq = 0
	goto ch
f:
	if U == 0 {
		goto z
	}
	h5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if h5 == ai&255 {
		c9 = z
		cd = A
		goto Z
	}
	if u(A) < 4 {
		c9 = z
		cd = A
		goto Z
	}
	cc = z
	c7 = A
cR:
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	fK = h6 ^ ai&255*16843009
	fL = -2139062144
	if (16843008-fK|fK)&fL != fL {
		aA = cc
		aB = c7
		goto n
	}
	fM = cc + 4
	c8 = c7 + -4
	if 3 < u(c8) {
		cc = fM
		c7 = c8
		goto cR
	}
	c9 = fM
	cd = c8
Z:
	if cd == 0 {
		goto z
	}
	aA = c9
	aB = cd
	goto n
R:
	U = base.B2i32(cb != fC)
	z = L
	A = cb
	goto f
ce:
	dl = 0
	bk = bj + dl
	fD = base.B2i32(bk != dl)
	bl = L + 1
	if bl&3 == dl {
		U = fD
		z = bl
		A = bk
		goto f
	}
	if bk == 0 {
		U = fD
		z = bl
		A = bk
		goto f
	}
	h2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if h2 == ai&255 {
		aA = bl
		aB = bk
		goto n
	}
	bm = bj + -1
	fE = 0
	fF = base.B2i32(bm != fE)
	bn = L + 2
	if bn&3 == fE {
		U = fF
		z = bn
		A = bm
		goto f
	}
	if bm == 0 {
		U = fF
		z = bn
		A = bm
		goto f
	}
	h3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	if h3 == ai&255 {
		aA = bn
		aB = bm
		goto n
	}
	bo = bj + -2
	fG = 0
	fH = base.B2i32(bo != fG)
	fI = 3
	bp = L + fI
	if bp&fI == fG {
		U = fH
		z = bp
		A = bo
		goto f
	}
	if bo == 0 {
		U = fH
		z = bp
		A = bo
		goto f
	}
	h4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if h4 == ai&255 {
		aA = bp
		aB = bo
		goto n
	}
	fJ = bj + -3
	U = base.B2i32(fJ != 0)
	z = L + 4
	A = fJ
	goto f
cg:
	fO = fN + -1
	if fO != 0 {
		ce = ce + 1
		fN = fO
		goto cf
	}
	goto z
cj:
	dd = fQ - fR
	goto S
cl:
	fW = -1
	goto cm
cn:
	Fn7948(m, c, fz, fA)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto g
	}
	goto co
cp:
	fZ = ia
	goto cq
cs:
	dg = id
	goto ct
cv:
	dh = ig
	goto cw
cx:
	f2 = f1 - dh
	goto cy
T:
	il = i(m.ExcTag)
	ju = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	im = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < im {
		goto cS
	}
	in = *I(p.Add(a, u(V)))
	io = *I(p.Add(a, v(u(V))+8))
	Fn9018(m, in, io&2147483647)
	a = m.M
cS:
	{
		m.ExcTag = u(il)
		m.ExcVals[0] = v(ju)
		m.ExcPending = 1
	}
	goto g
}
func Fn54220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aj, b, ak, l, al, am, an, ao, ap, aq, ar, as, at, au, n i
	var o, av, aw, ax, G, ay, az, aA, aB, H, q, aC, aD, aE, aF, aG i
	var aH, aI, aJ, B, K, aK, aL, L, aM, aN, aO, c, aP, aQ, aR, aS i
	var aT, N, r, aU, O, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, P i
	var a5, a6, Q, a7, a8, a9, R, ba, bb, bc, bd, be, bf, C, bg, T i
	var f, bh, bi, bj, s, bk, V, bl, bm, bn, bo, bp, bq, g, br, bs i
	var bt, t, bu, W, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, X, bT, bU, h i
	var bV, bW, bX, w, bY, Y, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, d, cl, cm, cn i
	var x, co, Z, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR i
	var cS, cT, cU, cV, cW, cX, cY, cZ, y, c0, c1, c2, c3, c4, c5, c6 i
	var c7, c8, c9, aa, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl i
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB i
	var e, dC, dD, dE, z, dF, ab, dG, dH, dI, dJ, dK, dL, dM, dN, dO i
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 i
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, A, eh, ei, ej i
	var ek, el, em, en, eo, ep, eq, ac, er, es, et, eu, ev, ew, ad, ex i
	var ae, ey, ez, af, eA, eB, ag, eC, eD, eE, eF, eG, eH, eI, eJ, eK i
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, D, eX, eY, eZ i
	var E, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 i
	var ah, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, ai j
	var fo, fp, fq j
	_, _, _, _, _, _ = c1, ei, eM, eO, e0, e2
	F = 0
	ah = 0
	aj = m.G0
	b = aj - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = F
	*J(p.Add(a, v(u(b))+80)) = ah
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = Fn9646(m, b+24, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	Fn54115(m, l, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ar {
		goto i
	}
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
i:
	au = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	*I(p.Add(a, v(u(b))+76)) = 0
	*I(p.Add(a, v(u(b))+72)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1028, 4)))
	*I(p.Add(a, v(u(b))+24)) = o
	base.MemoryFill(m, b+28, i(0), i(40))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, v(u(b))+68)) = av
	*I(p.Add(a, v(u(o))+184)) = b + 24
	*I(p.Add(a, v(u(b))+20)) = 0
	aw = *I(p.Add(a, v(u(b))+96))
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if ax < 0 {
		goto j
	}
	G = b + 96
k:
	ay = Fn46334(m, n, G, 2, b+76)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto f
	}
	aA = *I(p.Add(a, v(u(b))+96))
	aB = i(*S(p.Add(a, v(u(b))+107)))
	if aB < 0 {
		goto l
	}
	H = b + 96
m:
	q = Fn11138(m, b+8, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = Fn46840(m, o, q, b+20)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto n
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aI {
		goto o
	}
	aJ = *I(p.Add(a, u(q)))
	Fn9058(m, aJ)
	a = m.M
o:
	if aD != 0 {
		goto f
	}
	B = *I(p.Add(a, v(u(b))+20))
	if B != 0 {
		goto p
	}
	K = 0
	aK = *I(p.Add(a, v(u(b))+96))
	aL = i(*S(p.Add(a, v(u(b))+107)))
	if aL < K {
		goto q
	}
	L = b + 96
r:
	*I(p.Add(a, u(b))) = L
	Fn52178(m, 1049, 0, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	E = K
g:
	e0 = Fn46843(m, b+24)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto d
	}
	e2 = Fn46335(m, b+72)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto d
	}
	e4 = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < e4 {
		goto s
	}
	e5 = *I(p.Add(a, v(u(b))+80))
	e6 = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, e5, e6&2147483647)
	a = m.M
s:
	e7 = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < e7 {
		goto t
	}
	e8 = *I(p.Add(a, v(u(b))+96))
	e9 = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, e8, e9&2147483647)
	a = m.M
t:
	m.G0 = b + 112
	return E
f:
	E = 0
	goto g
e:
	eX = *I(p.Add(a, u(c)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 8, 4)))
	m.T0[eY].(func(*base.Module, i))(m, c)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto d
	}
	E = D
	goto g
u:
	D = eF ^ 1
	goto e
c:
	eQ = i(m.ExcTag)
	fq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < eR {
		goto v
	}
	eS = *I(p.Add(a, v(u(b))+80))
	eT = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, eS, eT&2147483647)
	a = m.M
v:
	eU = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < eU {
		goto w
	}
	eV = *I(p.Add(a, v(u(b))+96))
	eW = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, eV, eW&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(eQ)
		m.ExcVals[0] = v(fq)
		m.ExcPending = 1
	}
d:
	return 0
h:
	an = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ao {
		goto x
	}
	ap = *I(p.Add(a, u(l)))
	aq = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto c
b:
	eL = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eM = Fn46843(m, b+24)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto c
	}
	eO = Fn46335(m, b+72)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto c
	}
	{
		m.ExcTag = u(eL)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto c
j:
	G = aw
	goto k
l:
	H = aA
	goto m
n:
	aF = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aG {
		goto y
	}
	aH = *I(p.Add(a, u(q)))
	Fn9058(m, aH)
	a = m.M
y:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto b
p:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 132, 4)))
	c = m.T0[aO].(func(*base.Module, i, i) i)(m, B, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+-48)), 0, 4)))
	aS = *I(p.Add(a, v(u(b))+80))
	aT = i(*S(p.Add(a, v(u(b))+91)))
	if aT < 0 {
		goto z
	}
	N = b + 80
A:
	r = Fn11138(m, b+8, N)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = c + aR
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4)))
	m.T0[aW].(func(*base.Module, i, i))(m, O, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto B
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a1 {
		goto C
	}
	a2 = *I(p.Add(a, u(r)))
	Fn9058(m, a2)
	a = m.M
C:
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+-148)), 0, 4)))
	P = *I(p.Add(a, v(u(b))+20))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+-48)), 0, 4)))
	Q = P + a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	fd = m.T0[a8].(func(*base.Module, i) j)(m, Q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	R = c + a4
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 52, 4)))
	m.T0[bb].(func(*base.Module, i, j))(m, R, fd)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn54216(m, c, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+-148)), 0, 4)))
	C = c + bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 104, 4)))
	if l2 != 0 {
		goto D
	}
	f = m.T0[T].(func(*base.Module, i) i)(m, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+-48)), 0, 4)))
	s = Fn11138(m, b+8, 457196)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	V = f + bj
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 24, 4)))
	m.T0[bm].(func(*base.Module, i, i))(m, V, s)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto E
	}
	de = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < de {
		goto F
	}
	df = *I(p.Add(a, u(s)))
	Fn9058(m, df)
	a = m.M
F:
	dg = *I(p.Add(a, u(f)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 64, 4)))
	m.T0[dh].(func(*base.Module, i, i))(m, f, 9)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *I(p.Add(a, u(f)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 108, 4)))
	m.T0[dk].(func(*base.Module, i, i))(m, f, 20)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *I(p.Add(a, u(f)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 132, 4)))
	m.T0[dn].(func(*base.Module, i, i))(m, f, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *I(p.Add(a, u(f)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 72, 4)))
	m.T0[dq].(func(*base.Module, i, i))(m, f, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *I(p.Add(a, u(f)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 88, 4)))
	m.T0[dt].(func(*base.Module, i, i))(m, f, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fl = j(*U(p.Add(a, base.MemoryEA(m, 0, 15060140, 4))))
	dv = *I(p.Add(a, u(f)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 48, 4)))
	m.T0[dw].(func(*base.Module, i, j))(m, f, fl)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	Fn54218(m, f, dy)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *I(p.Add(a, u(c)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 296, 4)))
	e = m.T0[dB].(func(*base.Module, i) i)(m, c)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD+-48)), 0, 4)))
	z = Fn11138(m, b+8, 957101)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ab = e + dE
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 24, 4)))
	m.T0[dH].(func(*base.Module, i, i))(m, ab, z)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto G
	}
	dM = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < dM {
		goto H
	}
	dN = *I(p.Add(a, u(z)))
	Fn9058(m, dN)
	a = m.M
H:
	dO = *I(p.Add(a, u(e)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 128, 4)))
	m.T0[dP].(func(*base.Module, i, i))(m, e, 2)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *I(p.Add(a, u(e)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 136, 4)))
	m.T0[dS].(func(*base.Module, i, i))(m, e, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *I(p.Add(a, u(e)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 144, 4)))
	m.T0[dV].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *I(p.Add(a, u(e)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 120, 4)))
	m.T0[dY].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *I(p.Add(a, u(e)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 172, 4)))
	m.T0[d1].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *I(p.Add(a, u(e)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 48, 4)))
	m.T0[d4].(func(*base.Module, i, i))(m, e, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *I(p.Add(a, u(c)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 160, 4)))
	d8 = m.T0[d7].(func(*base.Module, i) i)(m, c)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *I(p.Add(a, u(e)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 112, 4)))
	m.T0[eb].(func(*base.Module, i, i))(m, e, d8)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *I(p.Add(a, u(e)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 72, 4)))
	ef = m.T0[ee].(func(*base.Module, i) i)(m, e)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	A = Fn11138(m, b+8, 140802)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn27152(m, ef, A, 32)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto I
	}
	en = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < en {
		goto J
	}
	eo = *I(p.Add(a, u(A)))
	Fn9058(m, eo)
	a = m.M
J:
	ep = *I(p.Add(a, u(e)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 164, 4)))
	ac = m.T0[eq].(func(*base.Module, i, i) i)(m, e, f)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 36, 4)))
	m.T0[et].(func(*base.Module, i, i))(m, ac, 8)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
K:
	ev = Fn54219(m, l0, l1, b+8)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ad = 0
	if ev == ad {
		D = ad
		goto e
	}
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l1))+40)) = ai
	Fn54159(m, ai, c, l1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ae = 0
	ey = *I(p.Add(a, v(u(b))+96))
	ez = i(*S(p.Add(a, v(u(b))+107)))
	if ez < ae {
		goto L
	}
	af = b + 96
M:
	eA = *I(p.Add(a, v(u(b))+80))
	eB = i(*S(p.Add(a, v(u(b))+91)))
	if eB < 0 {
		goto N
	}
	ag = b + 80
O:
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1500, 4)))
	eD = Fn46534(m, n, 4, af, ag, 0, eC, 1, b+4)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		D = ae
		goto e
	}
	eF = Fn46962(m, o, c)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto u
q:
	L = aK
	goto r
a:
	eH = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eI)), 8, 4)))
	m.T0[eJ].(func(*base.Module, i))(m, c)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto d
	}
	{
		m.ExcTag = u(eH)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	goto b
z:
	N = aS
	goto A
B:
	aY = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aZ {
		goto P
	}
	a0 = *I(p.Add(a, u(r)))
	Fn9058(m, a0)
	a = m.M
P:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto a
D:
	g = m.T0[T].(func(*base.Module, i) i)(m, C)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+-48)), 0, 4)))
	t = Fn11138(m, b+8, 30181)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	W = g + bt
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 24, 4)))
	m.T0[bw].(func(*base.Module, i, i))(m, W, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto Q
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bB {
		goto R
	}
	bC = *I(p.Add(a, u(t)))
	Fn9058(m, bC)
	a = m.M
R:
	bD = *I(p.Add(a, u(g)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 64, 4)))
	m.T0[bE].(func(*base.Module, i, i))(m, g, 16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, u(g)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 108, 4)))
	m.T0[bH].(func(*base.Module, i, i))(m, g, 50)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, u(g)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 72, 4)))
	m.T0[bK].(func(*base.Module, i, i))(m, g, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	fg = j(*U(p.Add(a, base.MemoryEA(m, 0, 15078284, 4))))
	bM = *I(p.Add(a, u(g)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 48, 4)))
	m.T0[bN].(func(*base.Module, i, j))(m, g, fg)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	Fn54218(m, g, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, u(c)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+-148)), 0, 4)))
	X = c + bS
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 104, 4)))
	h = m.T0[bU].(func(*base.Module, i) i)(m, X)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW+-48)), 0, 4)))
	w = Fn11138(m, b+8, 372189)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Y = h + bX
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 24, 4)))
	m.T0[b0].(func(*base.Module, i, i))(m, Y, w)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto S
	}
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < b5 {
		goto T
	}
	b6 = *I(p.Add(a, u(w)))
	Fn9058(m, b6)
	a = m.M
T:
	b7 = *I(p.Add(a, u(h)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 64, 4)))
	m.T0[b8].(func(*base.Module, i, i))(m, h, 16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *I(p.Add(a, u(h)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 108, 4)))
	m.T0[cb].(func(*base.Module, i, i))(m, h, 200)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, u(h)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 72, 4)))
	m.T0[ce].(func(*base.Module, i, i))(m, h, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fi = j(*U(p.Add(a, k[34])))
	cg = *I(p.Add(a, u(h)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 48, 4)))
	m.T0[ch].(func(*base.Module, i, j))(m, h, fi)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, u(c)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 296, 4)))
	d = m.T0[ck].(func(*base.Module, i) i)(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm+-48)), 0, 4)))
	x = Fn11138(m, b+8, 957101)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Z = d + cn
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 24, 4)))
	m.T0[cq].(func(*base.Module, i, i))(m, Z, x)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto U
	}
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cv {
		goto V
	}
	cw = *I(p.Add(a, u(x)))
	Fn9058(m, cw)
	a = m.M
V:
	cx = *I(p.Add(a, u(d)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 128, 4)))
	m.T0[cy].(func(*base.Module, i, i))(m, d, 2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, u(d)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 136, 4)))
	m.T0[cB].(func(*base.Module, i, i))(m, d, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, u(d)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 144, 4)))
	m.T0[cE].(func(*base.Module, i, i))(m, d, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, u(d)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 120, 4)))
	m.T0[cH].(func(*base.Module, i, i))(m, d, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, u(d)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 172, 4)))
	m.T0[cK].(func(*base.Module, i, i))(m, d, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, u(d)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 48, 4)))
	m.T0[cN].(func(*base.Module, i, i))(m, d, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, u(c)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 160, 4)))
	cR = m.T0[cQ].(func(*base.Module, i) i)(m, c)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, u(d)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 112, 4)))
	m.T0[cU].(func(*base.Module, i, i))(m, d, cR)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *I(p.Add(a, u(d)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 72, 4)))
	cY = m.T0[cX].(func(*base.Module, i) i)(m, d)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	y = Fn11138(m, b+8, 140802)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = Fn27152(m, cY, y, 32)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto W
	}
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < c6 {
		goto X
	}
	c7 = *I(p.Add(a, u(y)))
	Fn9058(m, c7)
	a = m.M
X:
	c8 = *I(p.Add(a, u(d)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 164, 4)))
	aa = m.T0[c9].(func(*base.Module, i, i) i)(m, d, g)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 36, 4)))
	m.T0[dc].(func(*base.Module, i, i))(m, aa, 50)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto K
E:
	bo = i(m.ExcTag)
	fe = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bp {
		goto Y
	}
	bq = *I(p.Add(a, u(s)))
	Fn9058(m, bq)
	a = m.M
Y:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(fe)
		m.ExcPending = 1
	}
	goto a
Q:
	by = i(m.ExcTag)
	ff = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bz {
		goto Z
	}
	bA = *I(p.Add(a, u(t)))
	Fn9058(m, bA)
	a = m.M
Z:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(ff)
		m.ExcPending = 1
	}
	goto a
S:
	b2 = i(m.ExcTag)
	fh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < b3 {
		goto aa
	}
	b4 = *I(p.Add(a, u(w)))
	Fn9058(m, b4)
	a = m.M
aa:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(fh)
		m.ExcPending = 1
	}
	goto a
U:
	cs = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < ct {
		goto ab
	}
	cu = *I(p.Add(a, u(x)))
	Fn9058(m, cu)
	a = m.M
ab:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto a
W:
	c3 = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < c4 {
		goto ac
	}
	c5 = *I(p.Add(a, u(y)))
	Fn9058(m, c5)
	a = m.M
ac:
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
G:
	dJ = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dK = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < dK {
		goto ad
	}
	dL = *I(p.Add(a, u(z)))
	Fn9058(m, dL)
	a = m.M
ad:
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto a
I:
	ek = i(m.ExcTag)
	fn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	el = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < el {
		goto ae
	}
	em = *I(p.Add(a, u(A)))
	Fn9058(m, em)
	a = m.M
ae:
	{
		m.ExcTag = u(ek)
		m.ExcVals[0] = v(fn)
		m.ExcPending = 1
	}
	goto a
L:
	af = ey
	goto M
N:
	ag = eA
	goto O
	goto d
}
func Fn54606(m *base.Module, l0 int32) int32 {
	a := m.M
	var bm, bn, c, aq, ar, bo, bp, bq, br, as, bs, bt, bu, bv, at, bw i
	var bx, by, g, bz, au, bA, bB, bC, R, bD, h, bE, bF, d, av, aw i
	var ax, l, T, V, W, bG, ay, az, aA, X, w, Y, Z, bH, aa, bI i
	var bJ, aB, aC, bK, bL, bM, aD, bN, bO, aE, aF, bP, bQ, bR, aG, ab i
	var bS, bT, x, bU, bV, aH, bW, n, bX, y, bY, bZ, b0, aI, b1, b2 i
	var b3, b4, ac, ad, z, o, aJ, e, b5, aK, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ae, ch, ci, cj, ck, cl, cm, cn, co, A, aL i
	var q, C, aM, af, cp, aN, aO, aP, ag, aQ, cq, cr, aR, ah, cs, aS i
	var ct, cu, cv, ai, aT, aj, ak, aU, al, am, aV, cw, cx, cy, r, cz i
	var cA, cB, cC, aW, D, E, cD, cE, cF, aX, F, cG, s, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, aY, aZ, a0, a1, a2, cR, cS, cT, cU i
	var cV, a3, cW, cX, cY, cZ, c0, f, c1, G, c2, an, c3, a4, c4, c5 i
	var c6, H, c7, a5, a6, c8, c9, da, db, dc, dd, de, K, df, L, dg i
	var a7, dh, a8, a9, ba, bb, di, dj, dk, dl, dm, dn, do, bc, dp, dq i
	var dr, ds, N, dt, bd, du, be, dv, dw, dx, dy, dz, dA, bf, dB, dC i
	var O, dD, bg, dE, bh, dF, dG, dH, dI, dJ, dK, P, dL, dM, ao i
	var dN, bi, bj, dO, Q, dP, dQ, ap, dR, dS, bk, bl, dT, dU, dV, dW j
	var t j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bL, bQ, bS, cj, cw, cA, cM, cX, cZ, c2, dg, dq, dt, dv, dx
	_, _, _, _, _, _ = dz, dD, dF, dH, dJ, dP
	bm = 0
	bn = m.G0
	c = bn - 480
	m.G0 = c
	aq = 10
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 14853848, 4)))
	if 5 < u(ar) {
		ao = aq
		goto j
	}
	if i(1)<<(uint(ar)%32)&46 == 0 {
		ao = aq
		goto j
	}
	Fn53432(m, c+104, 14853828, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 0
	*J(p.Add(a, v(u(c))+92)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = c + 92
	*I(p.Add(a, v(u(c))+120)) = c + 104
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4))) = 11155804
	*I(p.Add(a, v(u(c))+336)) = 23208
	*I(p.Add(a, v(u(c))+328)) = c + 120
	Fn57608(m, c+104, 0, c+328)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto q
	}
	bv = *I(p.Add(a, v(u(c))+340))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	if at == 0 {
		goto r
	}
	bw = *I(p.Add(a, v(u(c))+328))
	m.T0[at].(func(*base.Module, i))(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto s
	}
r:
	g = Fn9646(m, c+80, 747391)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	au = *I(p.Add(a, k[35]))
	bA = Fn9478(m, au)
	a = m.M
	bB = Fn7953(m, g, au, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	R = Fn54608(m, c+40, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	*J(p.Add(a, v(u(c))+28)) = 0
	h = c + 332
	bE = *I(p.Add(a, v(u(c))+96))
	bF = *I(p.Add(a, v(u(c))+92))
	d = bF
t:
	if d != bE {
		goto u
	}
	av = *I(p.Add(a, v(u(c))+28))
	aw = *I(p.Add(a, v(u(c))+32))
	ax = 1
	Fn7894(m, av, aw, 62-base.I32_clz((aw-av)>>2)<<(uint(ax)%32), ax)
	a = m.M
	l = 0
v:
	T = *I(p.Add(a, v(u(c))+32))
	V = *I(p.Add(a, v(u(c))+28))
	if u(l) < u((T-V)>>2) {
		goto w
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if V == T {
		aA = W
		goto x
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(T+-4)), 0, 4)))
	ay = bG + 1
	if ay < W {
		goto y
	}
	az = ay
z:
	aA = az
x:
	X = c + 12
	w = 0
	Y = bm
A:
	if u(aA) <= u(w) {
		aX = 10
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	bi = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bi
	*J(p.Add(a, v(u(c))+8)) = bi
	Z = Fn54594(m, w, c+8, 100, 6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if Z == 10 {
		goto C
	}
	if Z == 1504 {
		D = 9
		E = Y
		goto k
	}
	D = 1
	E = Z
k:
	cD = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < cD {
		goto D
	}
	cE = *I(p.Add(a, v(u(c))+12))
	cF = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
D:
	if D == 9 {
		goto l
	}
	if D == 0 {
		goto l
	}
	aX = E
B:
	F = *I(p.Add(a, v(u(c))+28))
	if F == 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+32)) = F
	cG = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, F, cG-F)
	a = m.M
E:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	if s == 0 {
		goto m
	}
	cH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(i(-1))))
	if cH != 0 {
		goto m
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 8, 4)))
	m.T0[cJ].(func(*base.Module, i))(m, s)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	Fn7929(m, s)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
m:
	cM = Fn8423(m, R)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cO {
		goto F
	}
	cP = *I(p.Add(a, u(g)))
	cQ = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+328)) = c + 92
	aY = c + 328
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if a0 == 0 {
		goto G
	}
	Fn14958(m, aZ, a0)
	a = m.M
	a1 = *I(p.Add(a, u(aY)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	Fn9018(m, a2, cR-a2)
	a = m.M
G:
	cS = i(*S(p.Add(a, v(u(c))+115)))
	if -1 < cS {
		goto H
	}
	cT = *I(p.Add(a, v(u(c))+104))
	cU = *I(p.Add(a, v(u(c))+112))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
H:
	ao = aX
j:
	m.G0 = c + 480
	return ao
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bq = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	if as == 0 {
		goto I
	}
	bs = *I(p.Add(a, v(u(c))+328))
	m.T0[as].(func(*base.Module, i))(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto J
	}
I:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
	goto a
J:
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
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+133)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = t
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))) = b(f)
	*I(p.Add(a, v(u(c))+172)) = f
	*B(p.Add(a, v(u(c))+168)) = b(f)
	*J(p.Add(a, v(u(c))+120)) = t
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	c2 = base.B2i32(G < f)
	if G < f {
		goto K
	}
	an = d
L:
	c3 = *I(p.Add(a, v(u(d))+4))
	if G < f {
		goto M
	}
	a4 = G
N:
	c4 = Fn54610(m, an, an+a4, c+120, R)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto n
	}
	c6 = *I(p.Add(a, v(u(c))+124))
	H = *I(p.Add(a, v(u(c))+120))
	if c6-H != 36 {
		goto n
	}
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 1))))
	if c7 != 1 {
		goto O
	}
	a5 = *I(p.Add(a, v(u(H))+12))
	a6 = *I(p.Add(a, v(u(H))+16))
	Fn41861(m, c+328, a5, a6, a6-a5)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
P:
	c9 = Fn7975(m, c+328, 0, 10)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = i(*S(p.Add(a, v(u(c))+339)))
	if -1 < db {
		goto Q
	}
	dc = *I(p.Add(a, v(u(c))+328))
	dd = *I(p.Add(a, v(u(c))+336))
	Fn9018(m, dc, dd&2147483647)
	a = m.M
Q:
	de = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if c9 != de {
		goto R
	}
	K = *I(p.Add(a, v(u(c))+120))
	df = *I(p.Add(a, v(u(c))+124))
	L = base.I32_div_s(df-K, i(12))
	dg = base.B2i32(2 < u(L))
	if 2 < u(L) {
		goto S
	}
	a7 = c + 140
T:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	if dh != 1 {
		goto U
	}
	if 2 < u(L) {
		goto V
	}
	a8 = c + 132
W:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if 2 < u(L) {
		goto X
	}
	ba = c + 136
Y:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	Fn41861(m, c+328, a9, bb, bb-a9)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
Z:
	dj = Fn7975(m, c+328, 0, 10)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = i(*S(p.Add(a, v(u(c))+339)))
	if -1 < dl {
		goto aa
	}
	dm = *I(p.Add(a, v(u(c))+328))
	dn = *I(p.Add(a, v(u(c))+336))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
aa:
	*I(p.Add(a, v(u(c))+272)) = dj
	Fn54611(m, c+28, c+272)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
o:
	P = *I(p.Add(a, v(u(c))+120))
	if P == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(c))+124)) = P
	dL = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, P, dL-P)
	a = m.M
ab:
	d = d + 12
	goto t
w:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(V+l<<2)), 0, 4)))
	if cV == l {
		goto ac
	}
	a3 = Fn52838(m, c+328, 2, 13554)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = 11150336
	cX = Fn9639(m, c+332, 1159811, 37)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn59015(m, a3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
ac:
	l = l + 1
	goto v
y:
	az = W
	goto z
l:
	w = w + 1
	Y = E
	goto A
C:
	aa = *I(p.Add(a, v(u(c))+24))
	bj = 0
	dO = Fn9101(m, aa, bj, 1)
	a = m.M
	Q = Fn9101(m, aa, bj, 2)
	a = m.M
	dP = Fn9101(m, aa, dO, 0)
	a = m.M
	if Q != 0 {
		goto ad
	}
	bI = *I(p.Add(a, v(u(c))+12))
	bJ = i(*S(p.Add(a, v(u(c))+23)))
	if bJ < 0 {
		goto ae
	}
	aB = X
af:
	*I(p.Add(a, v(u(c))+120)) = aB
	aC = Fn52841(m, c+328, 3, 13531, c+120)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = 11150376
	bL = Fn59015(m, aC)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	r = 10
p:
	cz = *I(p.Add(a, v(u(c))+24))
	cA = Fn57604(m, cz)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = base.B2i32(r != 10)
	if r != 10 {
		goto ag
	}
	aW = Y
ah:
	D = cC
	E = aW
	goto k
f:
	if n == 0 {
		r = y
		goto p
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	Fn9058(m, n-cy)
	a = m.M
	r = y
	goto p
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = 11150416
	cw = Fn59015(m, aI)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto f
aj:
	if ab == 0 {
		goto f
	}
	b3 = 0
	b4 = *I(p.Add(a, k[36]))
	ac = b3
	ad = n
	z = b4
ak:
	o = z & 131071
	aJ = *I(p.Add(a, k[37]))
	if 5 < u(aJ) {
		al = o
		am = z
		goto g
	}
	if i(1)<<(uint(aJ)%32)&46 == 0 {
		al = o
		am = z
		goto g
	}
	e = Fn9055(m, 24)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if e != 0 {
		goto al
	}
	aK = Fn9036(m, 4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 9706628
	Fn9040(m, aK, 9706744, 3542)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dQ = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514668, 4))))
	ap = dQ & 131071
	aD = base.I32_wrap_i64(ap)
	dR = base.I64_rem_u_s(Q, ap)
	if dR == 0 {
		aG = aD
		bl = ap
		goto am
	}
	bN = *I(p.Add(a, v(u(c))+12))
	bO = i(*S(p.Add(a, v(u(c))+23)))
	if bO < 0 {
		goto an
	}
	aE = X
ao:
	*I(p.Add(a, v(u(c))+272)) = aE
	*J(p.Add(a, v(u(c))+120)) = Q
	*I(p.Add(a, v(u(c))+312)) = aD
	aF = Fn54595(m, c+328, 2, 13561, c+272, c+120, c+312)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 11150336
	bQ = Fn59015(m, aF)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	dS = j(*U(p.Add(a, k[36])))
	bk = dS & 131071
	aG = base.I32_wrap_i64(bk)
	bl = bk
am:
	dT = base.I64_div_u_s(Q, bl)
	ab = base.I32_wrap_i64(dT)
	bS = Fn54552(m, c+312, ab, aG)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	x = 0
	*I(p.Add(a, v(u(c))+308)) = x
	*J(p.Add(a, v(u(c))+300)) = 0
	*I(p.Add(a, v(u(c))+284)) = x
	*B(p.Add(a, v(u(c))+280)) = b(x)
	*J(p.Add(a, v(u(c))+272)) = 2203318223360
	bU = *I(p.Add(a, v(u(c))+12))
	bV = i(*S(p.Add(a, v(u(c))+23)))
	if bV < x {
		goto ap
	}
	aH = X
aq:
	bW = *I(p.Add(a, v(u(c))+24))
	n = *I(p.Add(a, v(u(c))+316))
	bX = *I(p.Add(a, v(u(c))+324))
	y = Fn57617(m, c+272, aH, bW, n, 0, bX, 0, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	if y == 10 {
		goto aj
	}
	bZ = Fn59013(m, y)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+116)) = bZ
	aI = Fn52841(m, c+120, 1, 13545, c+116)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	goto ai
ae:
	aB = bI
	goto af
an:
	aE = bN
	goto ao
ap:
	aH = bU
	goto aq
g:
	aV = ac + 1
	if u(aV) < u(ab) {
		ac = aV
		ad = ad + al
		z = am
		goto ak
	}
	goto f
h:
	*I(p.Add(a, v(u(l0))+4)) = ak
	aU = *I(p.Add(a, k[36]))
	al = aU & 131071
	am = aU
	goto g
ar:
	ai = ah + C
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = e
	aT = ai - aM<<2
	if C == 0 {
		goto as
	}
	base.MemoryCopy(m, aT, q, C)
as:
	*I(p.Add(a, v(u(l0))+8)) = ah + aR
	aj = ai + 4
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(l0))) = aT
	if q == 0 {
		ak = aj
		goto h
	}
	Fn9058(m, q)
	a = m.M
	ak = aj
	goto h
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ac
	b8 = Fn54552(m, e+4, 1, o)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))) = b(ca)
	cb = *I(p.Add(a, k[36]))
	if u(o) <= u(cb&131071) {
		goto at
	}
	Fn58989(m, 1467835, 507107, 211)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto i
	}
	goto e
d:
	return 0
au:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(aL) <= u(A) {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = e
	ak = A + 4
	goto h
i:
	cg = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if ae == 0 {
		goto aw
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-4)), 0, 4)))
	Fn9058(m, ae-ch)
	a = m.M
aw:
	*I(p.Add(a, v(u(e))+8)) = 0
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	ci = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	if ci == 0 {
		goto ax
	}
	m.ExcPending = 1
	goto b
at:
	cd = Fn54585(m, b8, ad, o)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto i
	}
	if cd != 0 {
		goto au
	}
	Fn58989(m, 116002, 507107, 214)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto i
	}
	goto e
ax:
	m.G0 = c
	cj = Fn9042(m, i(dV))
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	Fn9058(m, e)
	a = m.M
	Fn9045(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cm = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	cn = m.ExcPending
	if cn == 0 {
		{
			m.ExcTag = u(cm)
			m.ExcVals[0] = v(dW)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	q = *I(p.Add(a, u(l0)))
	C = A - q
	aM = C >> 2
	af = aM + 1
	if u(af) < 1073741824 {
		goto az
	}
	Fn54609(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto e
az:
	aN = aL - q
	aO = aN >> 1
	if u(af) < u(aO) {
		goto aA
	}
	aP = af
aB:
	if u(aN) < 2147483644 {
		goto aC
	}
	ag = 1073741823
aD:
	if u(ag) < 1073741824 {
		goto aE
	}
	aQ = Fn9036(m, 4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = 9706648
	Fn9040(m, aQ, 9706704, 3542)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	goto e
aE:
	aR = ag << 2
	ah = Fn9055(m, aR)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if ah != 0 {
		goto ar
	}
	aS = Fn9036(m, 4)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = 9706628
	Fn9040(m, aS, 9706744, 3542)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	goto e
aA:
	aP = aO
	goto aB
aC:
	ag = aP
	goto aD
ag:
	aW = r
	goto ah
K:
	an = c1
	goto L
M:
	a4 = c3
	goto N
n:
	bf = Fn52838(m, c+328, 2, 13553)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4))) = 11150336
	dC = *I(p.Add(a, u(d)))
	O = i(*S(p.Add(a, v(u(d))+11)))
	dD = base.B2i32(O < 0)
	if O < 0 {
		goto aF
	}
	bg = d
aG:
	dE = *I(p.Add(a, v(u(d))+4))
	if O < 0 {
		goto aH
	}
	bh = O
aI:
	dF = Fn9639(m, h, bg, bh)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = Fn9639(m, h, 1502923, 45)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = Fn59015(m, bf)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto o
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+328)) = 0
	goto P
R:
	bc = Fn52838(m, c+328, 3, 13552)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4))) = 11150376
	dq = Fn9639(m, h, 1520061, 9)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *I(p.Add(a, u(d)))
	N = i(*S(p.Add(a, v(u(d))+11)))
	dt = base.B2i32(N < 0)
	if N < 0 {
		goto aJ
	}
	bd = d
aK:
	du = *I(p.Add(a, v(u(d))+4))
	if N < 0 {
		goto aL
	}
	be = N
aM:
	dv = Fn9639(m, h, bd, be)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn9639(m, h, 336078, 26)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = Fn59015(m, bc)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto o
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+328)) = 0
	goto Z
S:
	a7 = K + 32
	goto T
V:
	a8 = K + 24
	goto W
X:
	ba = K + 28
	goto Y
aJ:
	bd = ds
	goto aK
aL:
	be = du
	goto aM
aF:
	bg = dC
	goto aG
aH:
	bh = dE
	goto aI
}
func Fn55749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, c, L, bC, bD, d, aq, bE, ar, N, bF, bG, n, bH, bI, bJ i
	var bK, bL, bM, bN, bO, as, e, at, bP, au, bQ, av, bR, bS, aw, bT i
	var bU, bV, bW, bX, t, ax, ay, az, aA, O, aB, bY, aC, aD, bZ, aE i
	var aF, b0, b1, aG, aH, b2, b3, b4, b5, b6, f, o, b7, q, P, b8 i
	var aI, b9, ca, aJ, aK, aL, cb, aM, w, cc, aN, aO, cd, aP, aQ, ce i
	var cf, aR, cg, ch, ci, cj, ck, aS, aT, aU, g, x, cl, y, Q, h i
	var aV, z, cm, cn, l, A, aW, aX, C, co, aY, cp, aZ, cq, R, T i
	var cr, a0, cs, ct, W, a1, a2, X, cu, Y, cv, cw, cx, cy, cz, a3 i
	var cA, r, Z, cB, cC, a4, aa, a5, a6, cD, a7, cE, cF, a8, cG, a9 i
	var cH, cI, cJ, ba, bb, cK, ab, cL, cM, bc, cN, ac, cO, cP, ad, cQ i
	var D, bd, cR, cS, cT, cU, cV, be, E, ae, af, cW, cX, cY, bf, cZ i
	var bg, ag, bh, bi, c0, F, ah, bj, bk, ai, bl, bm, c1, bn, c2, c3 i
	var bo, c4, c5, c6, aj, ak, G, s, c7, c8, c9, da, db, dc, dd, de i
	var df, dg, dh, di, dj, bp, dk, dl, bq, br, dm, H, K, dn, do, al i
	var dp, dq, dr, am, bs, bt, ds, an, ao, dt, bu, bv i
	var bw, du, ap, dv, dw, bx, dx, dy, dz, dA, dB, dC, dD, by, dE, dF j
	var bz, dG, bA, dH, dI, dJ, dK, dL, dM, dN j
	_, _ = bU, dn
	bB = m.G0
	c = bB - 192
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if bC != 0 {
		goto z
	}
	Fn58989(m, 205832, 515771, 465)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = bu + 192
	return bv
h:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	Fn9058(m, n-dt)
	a = m.M
	bu = an
	bv = ao
	goto p
q:
	bs = *I(p.Add(a, v(u(c))+140))
	if bs == -1 {
		an = c
		ao = am
		goto h
	}
	bt = Fn9118(m, bs)
	a = m.M
	if bt != 0 {
		goto A
	}
B:
	an = c
	ao = am
	goto h
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d = *I(p.Add(a, u(L)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	ar = 1
	N = Fn55158(m, aq, bE<<(uint(ar)%32)|ar)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18516956, 4)))
	n = Fn55187(m, bG, 512, N)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if n == 0 {
		bu = c
		bv = 13
		goto p
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn54049(m, c+140, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	if bK == -1 {
		an = c
		ao = 121
		goto h
	}
	bL = 0
	bM = i(*B(p.Add(a, k[38])))
	if bM&128 == bL {
		goto r
	}
	bN = 0
	bw = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, bN, i(18456952), 8))), base.Ui64(j(1))))
	du = *J(p.Add(a, k[39]))
	if bw < du {
		goto r
	}
	*J(p.Add(a, k[39])) = bw + 1
r:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if u(bO) < 2 {
		goto s
	}
	as = l0 + 8
	e = c + 4
D:
	*I(p.Add(a, v(u(c))+88)) = n
	*J(p.Add(a, v(u(c))+80)) = base.I64_extend_i32_u(N)
	*I(p.Add(a, v(u(c))+72)) = n
	*I(p.Add(a, v(u(c))+64)) = aq
	*I(p.Add(a, v(u(c))+68)) = c + 140
	base.MemoryFill(m, c+96, i(0), i(40))
	at = *I(p.Add(a, v(u(l0))+4))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	au = *I(p.Add(a, v(u(at))+4))
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = ap
	*I(p.Add(a, v(u(c))+16)) = l1
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, v(u(c))+40)) = bQ
	*I(p.Add(a, v(u(c))+36)) = au
	av = 0
	*I(p.Add(a, v(u(c))+20)) = av
	*I(p.Add(a, v(u(c))+12)) = 10
	*I(p.Add(a, v(u(c))+4)) = 11160628
	*I(p.Add(a, v(u(c))+32)) = av
	*J(p.Add(a, v(u(c))+24)) = ap
	*I(p.Add(a, v(u(c))+8)) = au
	*I(p.Add(a, v(u(c))+60)) = bP
	*I(p.Add(a, u(c))) = d
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if dv != 0 {
		goto E
	}
	Fn58989(m, 1083757, 515771, 49)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto i
	}
	goto c
s:
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if dM == dN {
		am = 10
		goto q
	}
	Fn58989(m, 101568, 515771, 525)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	goto c
F:
	Fn55747(m, c+144, l0, l2)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	t = *I(p.Add(a, v(u(c))+144))
	ax = bX - t
	if ax == 8 {
		goto G
	}
	ay = ax>>3 + -1
	az = 1
	if u(az) < u(ay) {
		goto H
	}
	aA = az
I:
	O = t
	aB = aA
J:
	bY = *I(p.Add(a, u(c)))
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = dx
	aC = O + 8
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = dy
	aD = Fn55311(m, e, bY, N, c+160)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if aD != 10 {
		G = aD
		s = t
		goto j
	}
	aE = aB + -1
	if aE != 0 {
		O = aC
		aB = aE
		goto J
	}
G:
	aF = Fn55317(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if aF != 10 {
		aj = aF
		ak = t
		goto t
	}
	dz = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = dz
	Fn55748(m, as, c+160)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto k
	}
K:
	aG = 0
	*I(p.Add(a, v(u(c))+160)) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = aG
L:
	aH = Fn55322(m, e, c+180, c+160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if aH != 10 {
		r = aH
		goto d
	}
	b3 = *I(p.Add(a, v(u(c))+28))
	b4 = *I(p.Add(a, v(u(c))+24))
	if b3 == b4 {
		goto M
	}
	b5 = *I(p.Add(a, v(u(c))+160))
	b6 = *I(p.Add(a, v(u(c))+180))
	g = b5
	x = b6
l:
	dA = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+120)) = dA + 1
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = cl & 1073741823
	Q = y + 1
	if 126 < u(y) {
		goto N
	}
	h = 1
	aV = Q
O:
	*B(p.Add(a, v(u(c))+158)) = b(aV)
	z = *I(p.Add(a, v(u(c))+88))
	cm = *I(p.Add(a, v(u(g))+4))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(g+8+cm<<2)), 0, 4)))
	l = cn&268435455 + y
	A = *I(p.Add(a, v(u(c))+72))
	aW = *I(p.Add(a, v(u(c))+80))
	if u(z+l+h) < u(A+aW) {
		X = z
		goto u
	}
	aX = z - A
	C = aX & -4096
	if C == 0 {
		W = z
		a1 = A
		a2 = aW
		goto v
	}
	co = *I(p.Add(a, v(u(c))+68))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if aY != -1 {
		goto P
	}
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto m
	}
	goto c
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if dw != 0 {
		goto Q
	}
	Fn58989(m, 1083201, 515771, 50)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto i
	}
	goto c
Q:
	aw = *I(p.Add(a, u(d)))
	if aw != -1 {
		goto R
	}
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto i
	}
	goto c
R:
	bx = 0
	bU = Fn9116(m, aw, bx, bx, 5)
	a = m.M
	goto F
e:
	dn = Fn55308(m, e)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(c))+104))
	if al == 0 {
		goto S
	}
	*I(p.Add(a, v(u(c))+108)) = al
	Fn9058(m, al)
	a = m.M
S:
	if H == 0 {
		am = K
		goto q
	}
	dp = *I(p.Add(a, v(u(l2))+20))
	if 2 <= u(dp) {
		goto D
	}
	goto s
j:
	*I(p.Add(a, v(u(c))+148)) = s
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	Fn9018(m, s, c7-s)
	a = m.M
	dK = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = dK
	if G != 10 {
		H = 0
		K = G
		goto e
	}
	c8 = *I(p.Add(a, u(l2)))
	c9 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, u(l2))) = c9
	*I(p.Add(a, v(u(l0))+8)) = c8
	da = *I(p.Add(a, v(u(l2))+4))
	db = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l2))+4)) = db
	*I(p.Add(a, v(u(l0))+12)) = da
	dc = *I(p.Add(a, v(u(l2))+8))
	dd = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l2))+8)) = dd
	*I(p.Add(a, v(u(l0))+16)) = dc
	de = *I(p.Add(a, v(u(l2))+12))
	df = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l2))+12)) = df
	dg = *I(p.Add(a, v(u(c))+140))
	dh = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+140)) = dh
	*I(p.Add(a, u(d))) = dg
	*I(p.Add(a, v(u(l0))+20)) = de
	di = *I(p.Add(a, v(u(l2))+16))
	dj = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l2))+16)) = dj
	*I(p.Add(a, v(u(l0))+24)) = di
	bp = *I(p.Add(a, v(u(l2))+20))
	dk = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l2))+20)) = dk
	*I(p.Add(a, v(u(l0))+28)) = bp
	if bp == 0 {
		goto T
	}
	Fn58989(m, 1464317, 515771, 518)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	goto c
H:
	aA = ay
	goto I
t:
	if ak != 0 {
		G = aj
		s = ak
		goto j
	}
	dJ = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = dJ
	H = 0
	K = aj
	goto e
U:
	aj = ac
	ak = cO
	goto t
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn58989(m, 1077257, 515771, 212)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
W:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	bk = -1
	*I(p.Add(a, v(u(l0))+28)) = bj + bk
	ai = *I(p.Add(a, v(u(l0))+16))
	bl = *I(p.Add(a, v(u(l0))+12))
	if ai == bl {
		goto X
	}
	bm = (ai-bl)<<7 + bk
Y:
	c1 = *I(p.Add(a, v(u(l0))+24))
	if 4294966271 < u(bm-(bj+c1)+-1023) {
		goto Z
	}
	bn = -4
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(ai+bn)), 0, 4)))
	Fn9058(m, c2)
	a = m.M
	c3 = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = c3 + bn
Z:
	if F == 1502 {
		goto aa
	}
	bo = F
ab:
	G = bo
	s = D
	goto j
d:
	if r != 1502 {
		ac = r
		goto n
	}
	dD = *J(p.Add(a, v(u(c))+80))
	Z = *I(p.Add(a, v(u(c))+88))
	cB = *I(p.Add(a, v(u(c))+72))
	if v(base.I64_extend_i32_u(Z-cB)) < v(dD) {
		goto ac
	}
	Fn58989(m, 445800, 515771, 344)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto w
	}
	goto c
ad:
	r = a3
	goto d
M:
	f = *I(p.Add(a, v(u(c))+160))
	o = *I(p.Add(a, v(u(c))+180))
	b7 = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	if q == 0 {
		g = f
		x = o
		goto l
	}
	P = *I(p.Add(a, v(u(c))+104))
	b8 = *I(p.Add(a, v(u(c))+108))
	if P != b8 {
		goto ae
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 44, 4)))
	if ca&67108864 != 0 {
		goto af
	}
	aJ = 10
ag:
	aK = i(u(b9)>>(uint(aJ)%32)) & 1023
	aL = aK + 3
	Fn55369(m, c+104, aL)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto o
	}
	aM = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4))) = aK
	*I(p.Add(a, u(aM))) = aL
f:
	ck = *I(p.Add(a, v(u(c))+108))
	aS = *I(p.Add(a, v(u(c))+104))
	aT = ck - aS + -8
	if aT == 0 {
		g = f
		x = o
		goto l
	}
	aU = 8
	base.MemoryCopy(m, aS+aU, f+aU, aT)
	g = f
	x = o
	goto l
ah:
	Fn54045(m, q, o, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	w = *I(p.Add(a, v(u(c))+116))
	if w == 0 {
		goto f
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if cc == 0 {
		goto f
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aO = aN & 255
	if -1 < aN {
		aP = aO
		aQ = 1
		goto ai
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
	aP = aO<<8&32512 | cd
	aQ = 2
ai:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aR = Fn57926(m, o, w+aQ+aP+-1, f, P, ce, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto o
	}
	if 0 < aR {
		goto f
	}
	if aR == 0 {
		goto ah
	}
	Fn58989(m, 1085378, 515771, 266)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto o
	}
	goto c
af:
	aJ = 20
	goto ag
N:
	*B(p.Add(a, v(u(c))+159)) = b(Q)
	h = 2
	aV = i(u(Q)>>8) | -128
	goto O
aj:
	if l == 0 {
		goto ak
	}
	base.MemoryCopy(m, Y, x-y, l)
ak:
	cz = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = cz + l
	a3 = Fn55323(m, e)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if a3 == 10 {
		goto L
	}
	goto ad
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*I(p.Add(a, v(u(c))+116)) = X
	if h == 0 {
		goto al
	}
	base.MemoryCopy(m, X, c+158, h)
al:
	cu = *I(p.Add(a, v(u(c))+88))
	Y = cu + h
	*I(p.Add(a, v(u(c))+88)) = Y
	cv = *I(p.Add(a, v(u(c))+72))
	cw = *I(p.Add(a, v(u(c))+80))
	if u(Y+l) <= u(cv+cw) {
		goto aj
	}
	Fn58989(m, 445827, 515771, 334)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto m
	}
	goto c
v:
	if u(W+l+h) < u(a1+a2) {
		X = W
		goto u
	}
	r = 34
	goto d
P:
	dB = *J(p.Add(a, v(u(c))+96))
	aZ = Fn54048(m, aY, A, C, dB)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto m
	}
	if aZ != 10 {
		r = aZ
		goto d
	}
	R = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+88)) = R
	T = aX & 4095
	if T == 0 {
		goto am
	}
	base.MemoryCopy(m, R, R+C, T)
am:
	cr = *I(p.Add(a, v(u(c))+88))
	a0 = cr + T
	*I(p.Add(a, v(u(c))+88)) = a0
	dC = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+96)) = dC + base.I64_extend_i32_u(C)
	cs = *I(p.Add(a, v(u(c))+80))
	ct = *I(p.Add(a, v(u(c))+72))
	W = a0
	a1 = ct
	a2 = cs
	goto v
x:
	Fn55747(m, c+160, l0, l2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+144))
	if ad == 0 {
		goto an
	}
	cQ = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, ad, cQ-ad)
	a = m.M
an:
	D = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(c))+144)) = D
	bd = *I(p.Add(a, v(u(c))+164))
	*I(p.Add(a, v(u(c))+148)) = bd
	cR = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+152)) = cR
	Fn55304(m, c+180, e)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	cU = *I(p.Add(a, v(u(c))+180))
	if cT-cU == 8 {
		goto ao
	}
	Fn58989(m, 943897, 515771, 211)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
n:
	cO = *I(p.Add(a, v(u(c))+144))
	goto U
ap:
	a8 = *I(p.Add(a, v(u(c))+72))
	cG = *I(p.Add(a, v(u(c))+88))
	by = (base.I64_extend_i32_s(cG-a8) + 4095) & -4096
	dE = *J(p.Add(a, v(u(c))+96))
	a9 = Fn54048(m, a7, a8, base.I32_wrap_i64(by), dE)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+88)) = cI
	dF = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+96)) = by + dF
	if a9 != 10 {
		goto g
	}
	bz = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, v(u(c))+128)) = bz + 1
	if bz&63 != 0 {
		goto g
	}
	cJ = *I(p.Add(a, v(u(c))+64))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 8, 4)))
	if ba == 0 {
		goto g
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 264, 4)))
	if bb == 0 {
		goto g
	}
	cK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bb, i(6288), 4)))))
	if cK != 0 {
		ab = 12
		goto aq
	}
g:
	ab = a9
aq:
	dG = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+160)) = dG
	Fn55748(m, as, c+160)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto k
	}
	if ab != 10 {
		ac = ab
		goto n
	}
	cM = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 4, 4)))
	if bc == 0 {
		goto x
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	if cN == 0 {
		goto x
	}
	ac = 19
	goto n
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*I(p.Add(a, v(u(c))+88)) = Z + 1
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(a4)
	*I(p.Add(a, v(u(c))+116)) = a4
	aa = *I(p.Add(a, v(u(c))+104))
	a5 = *I(p.Add(a, v(u(c))+108))
	if aa == a5 {
		goto y
	}
	a6 = a5 - aa + -8
	if a6 == 0 {
		goto y
	}
	base.MemoryFill(m, aa+8, i(0), a6)
y:
	cD = *I(p.Add(a, v(u(c))+68))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	if a7 != -1 {
		goto ap
	}
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto w
	}
	goto c
ao:
	if bd-D != 24 {
		goto V
	}
	be = 0
	E = D
	ae = be
	af = be
ar:
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	cW = *I(p.Add(a, u(c)))
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(cW)), 8, 8)))
	if bA == dH {
		bg = 1502
		ag = af
		goto as
	}
	cX = *I(p.Add(a, v(u(c))+180))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX+ae)), 0, 4)))
	*J(p.Add(a, v(u(c))+160)) = bA
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 8)))
	*J(p.Add(a, v(u(c))+168)) = dI
	bf = Fn55373(m, cY, c+160)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bg = bf
	ag = base.B2i32(bf == 10) | af
as:
	bh = 8
	bi = ae + 4
	if bi != bh {
		E = E + bh
		ae = bi
		af = ag
		goto ar
	}
	if ag&1 == 0 {
		F = bg
		goto at
	}
	Fn55315(m, e)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	F = 10
at:
	ah = *I(p.Add(a, v(u(c))+180))
	if ah == 0 {
		goto au
	}
	*I(p.Add(a, v(u(c))+184)) = ah
	Fn9058(m, ah)
	a = m.M
au:
	if F == 10 {
		goto K
	}
	goto W
X:
	bm = 0
	goto Y
aa:
	bo = 10
	goto ab
T:
	bq = 10
	br = 1
	dm = *I(p.Add(a, v(u(l2))+20))
	if dm == 0 {
		H = br
		K = bq
		goto e
	}
	dL = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(d))+8)) = dL
	H = br
	K = bq
	goto e
C:
	return 0
A:
	ds = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ds+28)), 0, 4))) = bt
	goto B
}
func Fn56079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ej, c, b5, b6, ek, el, b7, em, en, b8, ay, b9, eo, ep, eq, er i
	var es, ca, et, az, cb, eu, Q, cc, aA, cd, aB, aC, ce, aD, aE, cf i
	var aF, cg, aG, ch, ci, cj, ck, cl, ev, ew, cm, aH, aI, cn, aJ, co i
	var aK, cp, cq, R, ex, aL, aM, ey, ez, aN, eA, eB, cr, eC, cs, aO i
	var eD, eE, ct, cu, cv, eF, z, eG, d, A, eH, aP, eI, aQ, aR, eJ i
	var cw, T, cx, eK, eL, aS, eM, cy, aT, aU, cz, aV, cA, aW, cB, cC i
	var cD, W, aX, cE, aY, aZ, cF, a0, cG, a1, cH, cI, eN, eO, a2, a3 i
	var cJ, a4, cK, a5, cL, cM, a6, a7, cN, a8, cO, a9, cP, cQ, o, eP i
	var eQ, eR, eS, eT, cR, ba, eU, bb, cS, eV, X, cT, bc, cU, bd, be i
	var cV, bf, bg, cW, bh, cX, bi, cY, cZ, c0, c1, c2, eW, eX, c3, bj i
	var bk, c4, bl, c5, bm, c6, c7, Y, eY, c8, eZ, bn, C, c9, Z, da i
	var db, q, g, e0, e1, r, e2, e3, e4, e5, e6, aa, e7, bo, bp, e8 i
	var dc, dd, e9, de, fa, fb, fc, fd, fe, ff, df, fg, fh, fi, fj, fk i
	var fl, fm, fn, l, h, fo, bq, dg, dh, fp, D, fq, e, E, fr, br i
	var fs, bs, bt, ft, di, ab, dj, fu, fv, bu, fw, dk, bv, bw, dl, bx i
	var dm, by, dn, do, dp, ac, bz, dq, bA, bB, dr, bC, ds, bD, dt, du i
	var fx, fy, bE, bF, dv, bG, dw, bH, dx, dy, bI, bJ, dz, bK, dA, bL i
	var dB, dC, s, fz, dD, fA, fB, fC, fD, fE, fF, fG, fH, fI, dE, fJ i
	var dF, fK, fL, dG, bM, dH, fM, dI, fN, dJ, G, bN, bO, fO, fP, fQ i
	var fR, fS, dK, bP, dL, dM, bQ, fT, t, fU, fV, fW, ad, fX, fY, ae i
	var dN, bR, dO, fZ, dP, dQ, af, dR, f0, f1, f2, f3, f4, ag, bS, ah i
	var f5, w, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj i
	var gk, gl, gm, gn, gp, gq, gr, gs, dS, gt, gu, gv, gw, dT, dU, ai i
	var H, gx, aj, gy, ak, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ i
	var gK, gL, K, dV, L, al, dW, gM, gN, dX, gO, bT, gP, gQ, gR, n i
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 i
	var g8, g9, ha, hb, hc, hd, he, hf, bU, hg, hh, dY, hi, hj, hk, hl i
	var hm, hn, bV, ho, hp, am, hq, an, bW, bX, dZ, ao, ap, d0, aq, hr i
	var ar, bY, bZ, b0, hs, d1, ht, as, hu, d2, hv, hw, hx, hy, hz, hA i
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, N, hK, hL, at, hM, hN, hO i
	var hP, hQ, hR, hS, hT, d3, hU, hV, hW, hX, hY, hZ, au, d4, h0, h1 i
	var h2, h3, h4, h5, x, h6, h7, d5 i
	var h8, h9, ia, av, d6, O, d7, P, d8, ib, b1, b2, d9, ea, eb, ec j
	var ed, ee, aw, ef, eg, ic, b3, y, ax, eh, b4, ei, id, ie, ig, ih j
	var ii j
	var ij f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fo, fS, f6, f8, ga, gc, ge, gj, gl, gp, gr, gz, gB, gD, gF, gI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gQ, gT, gV, gX, g0, g2, g4, g6, g8, hb, hg, hl, hr, hv, hz, hC
	_, _, _ = hI, hT, h4
	ej = m.G0
	c = ej - 160
	m.G0 = c
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b5 == 0 {
		goto E
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 44, 4)))
	if b6 != 0 {
		b7 = b6
		goto F
	}
E:
	ek = m.G1
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek+384)), 0, 4)))
	b7 = el
F:
	Fn52817(m, l0, b7)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 216, 4))) = 867859
	ay = l1 & 4
	if ay == 0 {
		goto l
	}
	b9 = 0
	*I(p.Add(a, v(u(l0))+132)) = b9
	if l2 == b9 {
		goto G
	}
	eo = Fn22199(m, l0+552)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		d5 = 1
		goto H
	}
	eq = *I(p.Add(a, v(u(l0))+504))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 12, 4)))
	ca = er
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(ca)), 216, 4))) = 166565
J:
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	az = et + 132
	cb = 0
	eu = m.G0
	Q = eu - 16
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	if u(aA) <= u(cc) {
		cl = cb
		goto o
	}
	cd = 0
	aB = cc
	aC = -1
K:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if ce == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4))) = ce
	aD = 0
	aE = Q + 8
M:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if cf == 0 {
		goto N
	}
	aF = 0
	cg = aC - aD
O:
	aG = 1
	ch = cg + aG
	if i(u(cf)>>(uint(aF)%32))&aG == 0 {
		aF = aF + aG
		cg = ch
		goto O
	}
	R = ch
p:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(ex) <= u(R) {
		goto q
	}
	if l2 != 0 {
		goto P
	}
	aL = 3
Q:
	aM = R
R:
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 32, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ez+aM<<2)), 0, 4)))
	if l2 != 0 {
		goto S
	}
	eA = 0
	eB = i(*B(p.Add(a, base.MemoryEA(m, 0, 14853684, 1))))
	if eB&1 == eA {
		goto r
	}
S:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 224, 4)))
	if cr&2 != 0 {
		aO = aL
		goto s
	}
	if cr&4 != 0 {
		aO = 1
		goto s
	}
	eC = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870612, 1))))
	if eC != 0 {
		goto T
	}
	cs = 1
U:
	aO = cs
s:
	eD = Fn55778(m, aN, aO, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 10 {
		goto r
	}
	x = 168
e:
	h6 = *I(p.Add(a, v(u(l0))+504))
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(h6)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h7)), 216, 4))) = 9359917
	d5 = x
H:
	m.G0 = c + 160
	return d5
a:
	return 0
l:
	cR = l1 & 16
	if cR != 0 {
		goto V
	}
	b3 = 0
	bM = 0
W:
	if l1&8 == 0 {
		goto t
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if dH != 0 {
		goto X
	}
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	dM = fM
	ei = b3
	bQ = bM
Y:
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 32, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(fT+bQ<<2)), 0, 4)))
	fU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(108), 4)))))
	fV = *I(p.Add(a, v(u(l0))+8))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 372, 4)))
	fX = *I(p.Add(a, v(u(l0))+504))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 16, 4)))
	ae = fU + fY<<30>>31
	if u(ae) <= u(ad) {
		ag = ae
		bS = ad
		goto u
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if dN == 0 {
		af = ae
		goto Z
	}
	bR = dN
	dO = ae
aa:
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 44, 4)))
	dP = fZ<<7>>31 + dO
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 348, 4)))
	if dQ != 0 {
		bR = dQ
		dO = dP
		goto aa
	}
	af = dP
Z:
	if u(af) <= u(ad) {
		ag = af
		bS = ad
		goto u
	}
	dR = 0
	f0 = Fn56190(m, t, dR, dR)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *I(p.Add(a, v(u(l0))+8))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 0, 4)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 372, 4)))
	ag = af - base.B2i32(f0 == 1)
	bS = f4
u:
	if bS == ag {
		goto ab
	}
	ah = Fn52838(m, c+8, 1, 12420)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 11150416
	w = ah + 4
	f6 = Fn9639(m, w, 1525203, 6)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto c
	}
	f8 = Fn54262(m, w, t+20)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto c
	}
	ga = Fn9639(m, w, 1512727, 10)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto c
	}
	gc = Fn8123(m, w, ag)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto c
	}
	ge = Fn9639(m, w, 1513636, 70)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto c
	}
	gg = *I(p.Add(a, v(u(l0))+8))
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(gg)), 0, 4)))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(gh)), 372, 4)))
	gj = Fn8119(m, w, gi)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto c
	}
	gl = Fn9639(m, w, 868068, 21)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto c
	}
	gr = Fn59015(m, ah)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
ab:
	dS = l1 & 2
	if dS != 0 {
		goto ac
	}
	Fn53886(m, t, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
ac:
	gu = *I(p.Add(a, v(u(l0))+8))
	gv = *I(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 4)))
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(gv)), 372, 4)))
	if gw == 0 {
		goto v
	}
	dT = t + 20
	dU = c + 12
	ai = 0
ad:
	H = Fn56000(m, l0, bQ, ai)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if H != 0 {
		goto ae
	}
	aj = Fn52838(m, c+8, 1, 12421)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 11150416
	ak = aj + 4
	gz = Fn9639(m, ak, 1525203, 6)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto h
	}
	gB = Fn54262(m, ak, dT)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto h
	}
	gD = Fn9639(m, ak, 1317990, 38)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto h
	}
	gF = Fn9639(m, ak, 1259976, 112)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto h
	}
	hl = Fn59015(m, aj)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
v:
	if dS != 0 {
		goto t
	}
	Fn53889(m, t, 1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
t:
	bV = 0
	ho = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(ho) {
		x = bV
		goto e
	}
	if l1&32 == 0 {
		goto af
	}
	hp = *I(p.Add(a, v(u(l0))+504))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(hp)), 12, 4)))
	if am == 0 {
		goto ag
	}
	hq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 500, 4)))
	if hq != 91118598 {
		goto ah
	}
	an = *I(p.Add(a, v(u(am))+300))
	if an == 0 {
		goto ai
	}
	bW = -1
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 36, 4)))
	if dZ == 0 {
		N = bW
		goto i
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 44, 4)))
	ap = *I(p.Add(a, v(u(l0))+576))
	d0 = ao * ap
	aq = *I(p.Add(a, v(u(bX))+40))
	hr = base.B2i32(u(ap) < u(aq))
	if u(ap) < u(aq) {
		goto aj
	}
	ar = 0
ak:
	if u(ap) < u(aq) {
		goto al
	}
	bY = ao * aq
am:
	if u(bY) <= u(ar) {
		goto an
	}
	bZ = dZ + ar<<2
	b0 = ar
ao:
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	if hs == an {
		goto ap
	}
	d1 = b0 + 1
	if bY != d1 {
		bZ = bZ + 4
		b0 = d1
		goto ao
	}
an:
	ht = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 47, 1))))
	if ht&1 != 0 {
		N = bW
		goto i
	}
	as = Fn52838(m, c+8, 1, 12410)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 11150416
	d2 = as + 4
	hv = Fn9639(m, d2, 1510878, 18)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto m
	}
	hx = Fn54261(m, d2, an+12)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto m
	}
	hz = Fn9639(m, hx, 1286918, 35)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto m
	}
	hI = Fn59015(m, as)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	N = bW
i:
	*I(p.Add(a, v(u(l0))+268)) = N
af:
	if l1&64 == 0 {
		x = bV
		goto e
	}
	hK = *I(p.Add(a, v(u(l0))+8))
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(hK)), 172, 4)))
	if hL != 0 {
		goto aq
	}
	*J(p.Add(a, v(u(l0))+88)) = 0
	x = bV
	goto e
G:
	es = i(*B(p.Add(a, base.MemoryEA(m, 0, 14853684, 1))))
	if es != 1 {
		goto J
	}
	ca = b8
	goto I
q:
	if l2 != 0 {
		goto ar
	}
	eQ = 0
	eR = i(*B(p.Add(a, base.MemoryEA(m, 0, 14853684, 1))))
	if eR&1 == eQ {
		goto l
	}
ar:
	eS = *I(p.Add(a, v(u(l0))+504))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eT)), 216, 4))) = 867859
	goto l
w:
	R = -1
	goto p
o:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	ew = *I(p.Add(a, v(u(az))+8))
	cm = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = ev & (ew ^ cm)
	aH = cb
	aI = cl + cm
as:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+12+aH)), 0, 1))))
	if cn == 0 {
		goto at
	}
	aJ = 0
	co = aI
au:
	aK = 1
	cp = co + aK
	if i(u(cn)>>(uint(aJ)%32))&aK == 0 {
		aJ = aJ + aK
		co = cp
		goto au
	}
	R = cp
	goto p
av:
	cl = cj << 5
	goto o
L:
	cj = cd + 1
	ck = aB + 4
	if u(ck) < u(aA) {
		cd = cj
		aB = ck
		aC = aC + 32
		goto K
	}
	goto av
N:
	ci = aD + -8
	if ci != -32 {
		aD = ci
		aE = aE + 1
		goto M
	}
	goto w
at:
	cq = aH + 1
	if cq != 4 {
		aH = cq
		aI = aI + 8
		goto as
	}
	goto w
P:
	aL = 0
	goto Q
r:
	h8 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aN, i(376), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h8
	h9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	ia = base.I64_div_s(h9, j(1000000))
	ct = *I(p.Add(a, v(u(l0))+132))
	cu = base.I32_wrap_i64(ia)
	if u(cu) < u(ct) {
		goto aw
	}
	cv = cu
ax:
	*I(p.Add(a, v(u(l0))+132)) = cv
	eF = *I(p.Add(a, v(u(l0))+564))
	z = eF + 132
	eG = m.G0
	d = eG - 16
	A = aM + 1
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if u(eH) <= u(A) {
		o = -1
		goto f
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	eI = *I(p.Add(a, u(z)))
	aQ = i(u(A) >> 5)
	aR = eI + aQ<<2
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = eJ
	cw = 3
	T = i(u(A)>>(uint(cw)%32)) & cw
	if T == 0 {
		goto x
	}
	if T == 0 {
		goto x
	}
	base.MemoryFill(m, d+8, i(0), T)
x:
	cx = d + 8 | T
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	eL = eK & (i(255) << (uint(A&7) % 32))
	*B(p.Add(a, u(cx))) = b(eL)
	aS = *I(p.Add(a, v(u(d))+8))
	if aR != aP {
		goto ay
	}
	eM = *I(p.Add(a, v(u(z))+8))
	cy = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aS & (eM ^ cy)
	aT = 0
	aU = A&-32 + cy
az:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aT)), 0, 1))))
	if cz == 0 {
		goto aA
	}
	aV = 0
	cA = aU
aB:
	aW = 1
	cB = cA + aW
	if i(u(cz)>>(uint(aV)%32))&aW == 0 {
		aV = aV + aW
		cA = cB
		goto aB
	}
	o = cB
f:
	eP = *I(p.Add(a, v(u(l0))+572))
	if u(o) < u(eP) {
		aM = o
		goto R
	}
	goto q
T:
	cs = aL
	goto U
aw:
	cv = ct
	goto ax
j:
	o = -1
	goto f
ay:
	if aS != 0 {
		goto aC
	}
	cD = aR
	W = aQ<<5 | 31
aD:
	aX = cD + 4
	if u(aP) <= u(aX) {
		goto aE
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if cE == 0 {
		cD = aX
		W = W + 32
		goto aD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = cE
	aY = 0
	aZ = W
aF:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aY)), 0, 1))))
	if cF == 0 {
		goto aG
	}
	a0 = 0
	cG = aZ
aH:
	a1 = 1
	cH = cG + a1
	if i(u(cF)>>(uint(a0)%32))&a1 == 0 {
		a0 = a0 + a1
		cG = cH
		goto aH
	}
	o = cH
	goto f
aA:
	cC = aT + 1
	if cC != 4 {
		aT = cC
		aU = aU + 8
		goto az
	}
	goto j
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aS
	a6 = 0
	a7 = aQ<<5 + -1
aI:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+a6)), 0, 1))))
	if cN == 0 {
		goto aJ
	}
	a8 = 0
	cO = a7
aK:
	a9 = 1
	cP = cO + a9
	if i(u(cN)>>(uint(a8)%32))&a9 == 0 {
		a8 = a8 + a9
		cO = cP
		goto aK
	}
	o = cP
	goto f
aE:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	eO = *I(p.Add(a, v(u(z))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = eN & (eO ^ -1)
	a2 = 0
	a3 = d + 12
aL:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if cJ == 0 {
		goto aM
	}
	a4 = 0
	cK = W - a2
aN:
	a5 = 1
	cL = cK + a5
	if i(u(cJ)>>(uint(a4)%32))&a5 == 0 {
		a4 = a4 + a5
		cK = cL
		goto aN
	}
	o = cL
	goto f
aG:
	cI = aY + 1
	if cI != 4 {
		aY = cI
		aZ = aZ + 8
		goto aF
	}
	goto j
aM:
	cM = a2 + -8
	if cM != -32 {
		a2 = cM
		a3 = a3 + 1
		goto aL
	}
	goto j
aJ:
	cQ = a6 + 1
	if cQ != 4 {
		a6 = cQ
		a7 = a7 + 8
		goto aI
	}
	goto j
V:
	ba = l1 & 128
	if ba == 0 {
		goto aO
	}
	*J(p.Add(a, v(u(l0))+80)) = 0
aO:
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	bb = eU + 132
	cS = 0
	eV = m.G0
	X = eV - 16
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	if u(bc) <= u(cT) {
		c2 = cS
		goto y
	}
	cU = 0
	bd = cT
	be = -1
aP:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if cV == 0 {
		goto aQ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = cV
	bf = 0
	bg = X + 8
aR:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if cW == 0 {
		goto aS
	}
	bh = 0
	cX = be - bf
aT:
	bi = 1
	cY = cX + bi
	if i(u(cW)>>(uint(bh)%32))&bi == 0 {
		bh = bh + bi
		cX = cY
		goto aT
	}
	Y = cY
z:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(Y) < u(eY) {
		goto aU
	}
	c8 = 0
	av = 0
	ea = av
	dD = c8
	eb = base.I64_extend_i32_u(base.B2i32(ay == c8))
	ec = av
	ed = av
	ee = av
aV:
	fA = *I(p.Add(a, v(u(l0))+508))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 1024, 4)))
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(fB)), 4, 4)))
	if fC != 8 {
		aw = eb
		goto aW
	}
	fD = *I(p.Add(a, v(u(l0))+504))
	*J(p.Add(a, base.MemoryEA(m, v(u(fD)), 200, 8))) = 0
	aw = 1
aW:
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 32, 4)))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(fF)), 0, 4)))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 48, 4)))
	*J(p.Add(a, v(u(l0))+104)) = 0
	*J(p.Add(a, v(u(l0))+96)) = aw
	fI = 0
	dE = i(u(fH)>>1) & 15
	fJ = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if dE != 0 {
		goto aX
	}
	dF = fJ & 131071
aY:
	ef = base.I64_extend_i32_u(dF)
	*J(p.Add(a, v(u(l0))+64)) = ed * ef
	eg = ec * ef
	*J(p.Add(a, v(u(l0))+48)) = eg
	if l1&2 != 0 {
		goto n
	}
	if ba == 0 {
		goto n
	}
	fK = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(fK) {
		goto n
	}
	*J(p.Add(a, v(u(l0))+80)) = ee
n:
	*I(p.Add(a, v(u(l0))+128)) = 0
	fL = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(l0))+140)) = fL + 2
	if aw == 0 {
		dG = fI
		goto aZ
	}
	ic = base.I64_div_u_s(eg, aw)
	dG = base.I32_wrap_i64(ic)
aZ:
	*I(p.Add(a, v(u(l0))+112)) = dG
	b3 = ea
	bM = dD
	goto W
aU:
	eZ = m.G1
	bn = l1 & 2
	d6 = 0
	C = 0
	c9 = C
	Z = Y
	da = C
	O = d6
	db = C
	d7 = d6
	q = C
	g = C
a0:
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e1+Z<<2)), 0, 4)))
	if bn != 0 {
		goto a1
	}
	Fn53886(m, r, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
a1:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 240, 8)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 252, 4)))
	e4 = *I(p.Add(a, v(u(r))+248))
	if bn != 0 {
		goto a2
	}
	Fn53889(m, r, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
a2:
	if ba == 0 {
		l = q
		h = g
		goto d
	}
	if bn != 0 {
		l = q
		h = g
		goto d
	}
	e6 = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(e6) {
		l = q
		h = g
		goto d
	}
	if g == -1 {
		l = q
		h = g
		goto d
	}
	aa = *I(p.Add(a, v(u(r))+36))
	if aa == 0 {
		bo = 1
		goto a3
	}
	e7 = *I(p.Add(a, k[40]))
	bo = base.B2i32(u(aa+51200015) < 399999) | base.B2i32(aa == e7)
a3:
	if bo&q == 0 {
		goto a4
	}
	l = 1
	h = g
d:
	fo = base.B2i32(v(O) < v(P))
	if v(O) < v(P) {
		goto a5
	}
	b1 = O
a6:
	if v(O) < v(P) {
		goto a7
	}
	bq = db
a8:
	dg = e3 + da
	dh = e4 + c9
	b2 = P + d7
	fp = *I(p.Add(a, v(u(l0))+564))
	D = fp + 132
	fq = m.G0
	e = fq - 16
	E = Z + 1
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if u(fr) <= u(E) {
		s = -1
		goto g
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	fs = *I(p.Add(a, u(D)))
	bs = i(u(E) >> 5)
	bt = fs + bs<<2
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = ft
	di = 3
	ab = i(u(E)>>(uint(di)%32)) & di
	if ab == 0 {
		goto A
	}
	if ab == 0 {
		goto A
	}
	base.MemoryFill(m, e+8, i(0), ab)
A:
	dj = e + 8 | ab
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 1))))
	fv = fu & (i(255) << (uint(E&7) % 32))
	*B(p.Add(a, u(dj))) = b(fv)
	bu = *I(p.Add(a, v(u(e))+8))
	if bt != br {
		goto a9
	}
	fw = *I(p.Add(a, v(u(D))+8))
	dk = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bu & (fw ^ dk)
	bv = 0
	bw = E&-32 + dk
ba:
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+bv)), 0, 1))))
	if dl == 0 {
		goto bb
	}
	bx = 0
	dm = bw
bc:
	by = 1
	dn = dm + by
	if i(u(dl)>>(uint(bx)%32))&by == 0 {
		bx = bx + by
		dm = dn
		goto bc
	}
	s = dn
g:
	fz = *I(p.Add(a, v(u(l0))+572))
	if u(s) < u(fz) {
		c9 = dh
		Z = s
		da = dg
		O = b1
		db = bq
		d7 = b2
		q = l
		g = h
		goto a0
	}
	if b2 == 0 {
		goto bd
	}
	d9 = b2
be:
	ea = b1
	dD = bq
	eb = d9
	ec = base.I64_extend_i32_u(dh)
	ed = base.I64_extend_i32_u(dg)
	ee = base.I64_extend_i32_u(h << 10)
	goto aV
B:
	Y = -1
	goto z
y:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	eX = *I(p.Add(a, v(u(bb))+8))
	c3 = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = eW & (eX ^ c3)
	bj = cS
	bk = c2 + c3
bf:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+12+bj)), 0, 1))))
	if c4 == 0 {
		goto bg
	}
	bl = 0
	c5 = bk
bh:
	bm = 1
	c6 = c5 + bm
	if i(u(c4)>>(uint(bl)%32))&bm == 0 {
		bl = bl + bm
		c5 = c6
		goto bh
	}
	Y = c6
	goto z
bi:
	c2 = c0 << 5
	goto y
aQ:
	c0 = cU + 1
	c1 = bd + 4
	if u(c1) < u(bc) {
		cU = c0
		bd = c1
		be = be + 32
		goto aP
	}
	goto bi
aS:
	cZ = bf + -8
	if cZ != -32 {
		bf = cZ
		bg = bg + 1
		goto aR
	}
	goto B
bg:
	c7 = bj + 1
	if c7 != 4 {
		bj = c7
		bk = bk + 8
		goto bf
	}
	goto B
a4:
	bp = bo | q
	d8 = Fn53318(m, aa)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if d8 != -1 {
		goto bj
	}
	dc = *I(p.Add(a, v(u(l0))+8))
	if dc == 0 {
		goto bk
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 44, 4)))
	if dd != 0 {
		de = dd
		goto bl
	}
bk:
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ+384)), 0, 4)))
	de = e9
bl:
	fa = *I(p.Add(a, v(u(l0))+504))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(fa)), 12, 4)))
	fc = *I(p.Add(a, v(u(r))+20))
	Fn59009(m, c+8, fb, fc)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ff = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if ff < 0 {
		goto bm
	}
	df = c + 8
bn:
	*I(p.Add(a, u(c))) = df
	Fn25222(m, de, 1, 1013, 1201189, c)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto bo
	}
	fl = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < fl {
		l = bp
		h = g
		goto d
	}
	fm = *I(p.Add(a, v(u(c))+8))
	fn = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, fm, fn&2147483647)
	a = m.M
	l = bp
	h = g
	goto d
bj:
	l = bp
	h = g + base.I32_wrap_i64(d8)
	goto d
bm:
	df = fe
	goto bn
bo:
	fh = i(m.ExcTag)
	ib = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < fi {
		goto bp
	}
	fj = *I(p.Add(a, v(u(c))+8))
	fk = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, fj, fk&2147483647)
	a = m.M
bp:
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(ib)
		m.ExcPending = 1
	}
	goto a
a5:
	b1 = P
	goto a6
a7:
	bq = Z
	goto a8
k:
	s = -1
	goto g
a9:
	if bu != 0 {
		goto bq
	}
	dp = bt
	ac = bs<<5 | 31
br:
	bz = dp + 4
	if u(br) <= u(bz) {
		goto bs
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if dq == 0 {
		dp = bz
		ac = ac + 32
		goto br
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = dq
	bA = 0
	bB = ac
bt:
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+bA)), 0, 1))))
	if dr == 0 {
		goto bu
	}
	bC = 0
	ds = bB
bv:
	bD = 1
	dt = ds + bD
	if i(u(dr)>>(uint(bC)%32))&bD == 0 {
		bC = bC + bD
		ds = dt
		goto bv
	}
	s = dt
	goto g
bb:
	do = bv + 1
	if do != 4 {
		bv = do
		bw = bw + 8
		goto ba
	}
	goto k
bq:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bu
	bI = 0
	bJ = bs<<5 + -1
bw:
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12+bI)), 0, 1))))
	if dz == 0 {
		goto bx
	}
	bK = 0
	dA = bJ
by:
	bL = 1
	dB = dA + bL
	if i(u(dz)>>(uint(bK)%32))&bL == 0 {
		bK = bK + bL
		dA = dB
		goto by
	}
	s = dB
	goto g
bs:
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	fy = *I(p.Add(a, v(u(D))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = fx & (fy ^ -1)
	bE = 0
	bF = e + 12
bz:
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if dv == 0 {
		goto bA
	}
	bG = 0
	dw = ac - bE
bB:
	bH = 1
	dx = dw + bH
	if i(u(dv)>>(uint(bG)%32))&bH == 0 {
		bG = bG + bH
		dw = dx
		goto bB
	}
	s = dx
	goto g
bu:
	du = bA + 1
	if du != 4 {
		bA = du
		bB = bB + 8
		goto bt
	}
	goto k
bA:
	dy = bE + -8
	if dy != -32 {
		bE = dy
		bF = bF + 1
		goto bz
	}
	goto k
bx:
	dC = bI + 1
	if dC != 4 {
		bI = dC
		bJ = bJ + 8
		goto bw
	}
	goto k
bd:
	d9 = base.I64_extend_i32_u(base.B2i32(ay == 0))
	goto be
aX:
	dF = i(512) << (uint(dE) % 32) & 130048
	goto aY
X:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	fN = *I(p.Add(a, v(u(l0))+564))
	dJ = 0
	G = dJ
	bN = dJ
	y = b3
	bO = bM
bC:
	if cR == 0 {
		goto bD
	}
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(fN)), 132, 4)))
	fP = i(*B(p.Add(a, base.MemoryEA(m, v(u(fO+i(u(G)>>3))), 0, 1))))
	if i(u(fP)>>(uint(G&7)%32))&1 != 0 {
		b4 = y
		bP = bO
		goto bE
	}
bD:
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 32, 4)))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(fQ+bN)), 0, 4)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(fR)), 240, 8)))
	fS = base.B2i32(v(y) < v(ax))
	if v(y) < v(ax) {
		goto bF
	}
	eh = y
bG:
	if v(y) < v(ax) {
		goto bH
	}
	dK = bO
bI:
	b4 = eh
	bP = dK
bE:
	dL = G + 1
	if dH != dL {
		G = dL
		bN = bN + 4
		y = b4
		bO = bP
		goto bC
	}
	dM = dI
	ei = b4
	bQ = bP
	goto Y
bF:
	eh = ax
	goto bG
bH:
	dK = G
	goto bI
c:
	gn = i(m.ExcTag)
	id = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gp = Fn59015(m, ah)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	{
		m.ExcTag = u(gn)
		m.ExcVals[0] = v(id)
		m.ExcPending = 1
	}
	goto a
ae:
	gK = *I(p.Add(a, v(u(l0))+8))
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(gK)), 160, 4)))
	K = gL + ai*112
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if dV == 0 {
		goto C
	}
	L = 1
	al = 0
	dW = dV
bJ:
	gM = i(*B(p.Add(a, v(u(K))+4)))
	if gM&128 == 0 {
		goto bK
	}
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(gN+al)), 0, 4))) = 1065353216
	bU = dW
bL:
	if u(L) < u(bU) {
		L = L + 1
		al = al + 4
		dW = bU
		goto bJ
	}
C:
	dY = ai + 1
	hi = *I(p.Add(a, v(u(l0))+8))
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(hi)), 0, 4)))
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(hj)), 372, 4)))
	if u(dY) < u(hk) {
		ai = dY
		goto ad
	}
	goto v
h:
	gH = i(m.ExcTag)
	ie = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gI = Fn59015(m, aj)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(gH)
		m.ExcVals[0] = v(ie)
		m.ExcPending = 1
	}
	goto a
bM:
	hg = Fn59015(m, bT)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto C
bK:
	dX = L + -1
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	if u(dX) < u(i(u(gO)>>13)&1023) {
		goto bN
	}
	bT = Fn52838(m, c+8, 1, 12422)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4))) = 11150416
	gQ = Fn9639(m, dU, 1511082, 6)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto b
	}
	n = Fn54261(m, dU, H+12)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto b
	}
	gT = Fn9639(m, n, 1520585, 4)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
	gV = Fn54262(m, n, dT)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto b
	}
	gX = Fn9639(m, n, 1514016, 5)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto b
	}
	gZ = *I(p.Add(a, v(u(H))+36))
	g0 = Fn8119(m, n, i(u(gZ)>>13)&1023)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto b
	}
	g2 = Fn9639(m, n, 1514456, 66)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	g4 = Fn8123(m, n, L)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto b
	}
	g6 = Fn9639(m, n, 1150664, 9)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto b
	}
	g8 = Fn9639(m, n, 1259976, 112)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto b
	}
	goto bM
bN:
	ij = Fn53004(m, H, dX, ei)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(he+al)), 0, 4))) = ij
	hf = *I(p.Add(a, v(u(K))+16))
	bU = hf
	goto bL
b:
	ha = i(m.ExcTag)
	ig = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hb = Fn59015(m, bT)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ha)
		m.ExcVals[0] = v(ig)
		m.ExcPending = 1
	}
	goto a
ah:
	Fn58989(m, 842062, 504723, 3811)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn58989(m, 34051, 504723, 3810)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	hF = *I(p.Add(a, v(u(am))+304))
	N = hF
	goto i
ap:
	hE = base.I32_rem_u_s(b0, ao)
	N = hE
	goto i
aj:
	ar = d0
	goto ak
al:
	bY = d0 + ao
	goto am
m:
	hB = i(m.ExcTag)
	ih = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hC = Fn59015(m, as)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	{
		m.ExcTag = u(hB)
		m.ExcVals[0] = v(ih)
		m.ExcPending = 1
	}
	goto a
aq:
	at = l0 + 552
	hM = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 1))))
	if hM != 0 {
		goto D
	}
	hN = *I(p.Add(a, v(u(at))+8))
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(hN)), 0, 4)))
	hP = *I(p.Add(a, base.MemoryEA(m, v(u(hO)), 332, 4)))
	if hP != 0 {
		goto D
	}
	hQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 33, 1))) = b(hQ)
	hR = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 128, 4)))
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(hR)), 8, 4)))
	hT = Fn9546(m, hS)
	a = m.M
D:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	hU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d3)), 4, 1))))
	if hU != 0 {
		au = 0
		d4 = d3
		goto bO
	}
	hV = *I(p.Add(a, u(l0)))
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(hV)), 672, 4)))
	hX = m.T0[hW].(func(*base.Module, i, i) i)(m, l0, i(u(l1&2)>>1))
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = *I(p.Add(a, v(u(l0))+688))
	au = hX
	d4 = hZ
bO:
	ii = *J(p.Add(a, base.MemoryEA(m, v(u(d4)), 16, 8)))
	*J(p.Add(a, v(u(l0))+88)) = ii
	h0 = i(*B(p.Add(a, v(u(l0))+585)))
	if h0 != 1 {
		x = au
		goto e
	}
	h1 = i(*B(p.Add(a, v(u(l0))+584)))
	if h1&1 != 0 {
		x = au
		goto e
	}
	h2 = *I(p.Add(a, v(u(l0))+680))
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(h2)), 8, 4)))
	h4 = Fn9550(m, h3)
	a = m.M
	h5 = 0
	*B(p.Add(a, v(u(l0))+585)) = b(h5)
	x = au
	goto e
}
func Fn58890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bD, d, bE, bF, S, T, k, b, D, E, l, bG, bH, bI, F, at i
	var au, U, bJ, bK, bL, bM, s, G, t, av, bN, aw, ax, ay, az, aA i
	var aB, bO, bP, V, bQ, bR, bS, bT, bU, bV, bW, W, aC, aD, aE, bX i
	var bY, X, bZ, b0, b1, b2, aF, w, aG, b3, b4, b5, aH, H, aI, b6 i
	var b7, dS, b8, b9, ca, aJ, cb, cc, cd, ce, aK, aL, aM, aN, aO, cf i
	var aP, cg, ch, aQ, ci, K, aR, cj, ck, dT, cl, cm, cn, aS, co, cp i
	var cq, L, cr, aT, aU, cs, ct, cu, cv, cw, aV, aW, cx, cy, cz, dU i
	var cA, cB, cC, aX, cD, n, Y, dV, cE, cF, cG, cH, cI, cJ, aY, aZ i
	var cK, a0, a1, a2, cL, a3, cM, cN, cO, c, N, a4, a5, cP, cQ, cR i
	var a6, g, a7, a8, cS, cT, cU, a9, ba, bb, cV, cW, cX, x, Z, q i
	var bc, bd, cY, cZ, c0, e, f, y, c1, aa, ab, ac, c2, c3, dW, be i
	var z, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, ad, dX i
	var O, ae, dh, dY, dZ, A, d0, di, bf, d1, r, dj, bg, d2, af, d3 i
	var d4, bh, dk, bi, dl, dm, P, dn, do, ag, dp, bj, bk, d5, bl, dq i
	var bm, dr, Q, ah, bn, d6, ds, bo, d7, B, d8, bp, dt, bq, du, br i
	var ai, dv, dw, aj, dx, h, d9, dy, dz, ea, R, dA, bs, dB, dC i
	var eb, ec, dD, bt, dE, ed, ee, ef, ak, bu, bv, dF, eg, eh, dG, ei j
	var ej, al, am, ek, dH, an, ao, el, ap, aq, em, dI, en, ar, bw, dJ j
	var eo, ep, eq, dK, bx, dL, er, es, et, dM, by, dN, eu, ev, ew, as j
	var bz, bA, bB, dO, ex, ey, ez, dP, bC, dQ, eA, eB, eC, eD, eE, eF j
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, o, eT, eU j
	var eV, eW, eX, eY, C, eZ, e0, e1, e2, e3, e4, e5, dR, e6, e7 j
	_, _, _ = dS, dT, dU
	bD = l0
	d = l1
	bE = l2
	bF = l3
t:
	S = d + -12
	T = d + -8
	k = d + -4
	b = bD
	D = bE
	E = bF
j:
	l = (d - b) >> 2
	switch l {
	case 0, 1:
		goto a
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	default:
	}
	if 23 < l {
		goto y
	}
	av = b + 4
	bN = base.B2i32(b == d) | base.B2i32(av == d)
	if E&1 == 0 {
		goto z
	}
	if bN != 0 {
		goto a
	}
	ax = av
	az = b
	aB = 0
	aw = ax
	ay = az
	aA = aB
A:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(bO)), 48, 8)))
	bP = *I(p.Add(a, u(ay)))
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(bP)), 48, 8)))
	if v(eg) <= v(dF) {
		goto B
	}
	V = aA
	bQ = bP
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+V+4)), 0, 4))) = bQ
	if V != 0 {
		goto D
	}
	bU = b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4))) = bO
B:
	bV = 4
	bW = aw + bV
	if bW != d {
		ax = bW
		az = aw
		aB = aA + bV
		aw = ax
		ay = az
		aA = aB
		goto A
	}
a:
	return
c:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(dA)), 48, 8)))
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 8)))
	if v(e5) <= v(e4) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = dA
	*I(p.Add(a, u(bM))) = R
	bs = *I(p.Add(a, v(u(b))+8))
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 8)))
	dB = *I(p.Add(a, v(u(b))+4))
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(dB)), 48, 8)))
	if v(e6) <= v(dR) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = dB
	*I(p.Add(a, v(u(b))+4)) = bs
	dC = *I(p.Add(a, u(b)))
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(dC)), 48, 8)))
	if v(e7) <= v(dR) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = dC
	*I(p.Add(a, u(b))) = bs
	return
F:
	R = s
	goto c
n:
	goto F
b:
	O = D + -1
	ae = *I(p.Add(a, u(b)))
	dh = E & 1
	if dh == 0 {
		goto G
	}
	eR = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 8)))
	C = eR
H:
	bl = 0
I:
	dq = 4
	bm = bl + dq
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(b+bl+dq)), 0, 4)))
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(dr)), 48, 8)))
	if v(eZ) < v(C) {
		bl = bm
		goto I
	}
	Q = b + bm
	if bm != 4 {
		goto J
	}
	ah = d
K:
	if u(ah) <= u(Q) {
		B = ah
		goto o
	}
	bn = ah + -4
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(d6)), 48, 8)))
	if v(C) <= v(e0) {
		ah = bn
		goto K
	}
	B = bn
o:
	if u(Q) < u(B) {
		goto L
	}
	h = Q + -4
M:
	if b == h {
		goto N
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(b))) = d9
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ae
	if u(Q) < u(B) {
		goto k
	}
	dy = Fn58936(m, b, h)
	a = m.M
	dz = h + 4
	ea = Fn58936(m, dz, d)
	a = m.M
	if ea == 0 {
		goto O
	}
	if dy == 0 {
		bD = b
		d = h
		bE = O
		bF = E
		goto t
	}
	goto a
d:
	dX = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = ad
	*I(p.Add(a, u(c))) = dX
	goto b
p:
	ad = Z
	goto d
x:
	e = b + 4
	f = b + 8
	y = b + 12
	c1 = d + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 8)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 8)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 8)))
	if v(bC) < v(dQ) {
		goto P
	}
	if v(dP) < v(bC) {
		goto Q
	}
	z = aa
e:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(c4)), 48, 8)))
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	if v(eE) <= v(eD) {
		goto l
	}
	*I(p.Add(a, u(f))) = c4
	*I(p.Add(a, u(y))) = z
	c5 = *I(p.Add(a, u(f)))
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(c5)), 48, 8)))
	c6 = *I(p.Add(a, u(e)))
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(c6)), 48, 8)))
	if v(eG) <= v(eF) {
		goto l
	}
	*I(p.Add(a, u(e))) = c5
	*I(p.Add(a, u(f))) = c6
	c7 = *I(p.Add(a, u(e)))
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(c7)), 48, 8)))
	c8 = *I(p.Add(a, u(b)))
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(c8)), 48, 8)))
	if v(eI) <= v(eH) {
		goto l
	}
	*I(p.Add(a, u(b))) = c7
	*I(p.Add(a, u(e))) = c8
l:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(c9)), 48, 8)))
	da = *I(p.Add(a, u(y)))
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 48, 8)))
	if v(eK) <= v(eJ) {
		goto f
	}
	*I(p.Add(a, u(y))) = c9
	*I(p.Add(a, u(c1))) = da
	db = *I(p.Add(a, u(y)))
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(db)), 48, 8)))
	dc = *I(p.Add(a, u(f)))
	eM = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 48, 8)))
	if v(eM) <= v(eL) {
		goto f
	}
	*I(p.Add(a, u(f))) = db
	*I(p.Add(a, u(y))) = dc
	dd = *I(p.Add(a, u(f)))
	eN = *J(p.Add(a, base.MemoryEA(m, v(u(dd)), 48, 8)))
	de = *I(p.Add(a, u(e)))
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(de)), 48, 8)))
	if v(eO) <= v(eN) {
		goto f
	}
	*I(p.Add(a, u(e))) = dd
	*I(p.Add(a, u(f))) = de
	df = *I(p.Add(a, u(e)))
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(df)), 48, 8)))
	dg = *I(p.Add(a, u(b)))
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(dg)), 48, 8)))
	if v(eQ) <= v(eP) {
		goto f
	}
	*I(p.Add(a, u(b))) = df
	*I(p.Add(a, u(e))) = dg
f:
	goto a
w:
	bM = d + -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8)))
	G = *I(p.Add(a, v(u(b))+4))
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	t = *I(p.Add(a, u(b)))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	if v(bu) < v(bv) {
		goto R
	}
	if v(bu) <= v(ak) {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = G
	*I(p.Add(a, v(u(b))+4)) = s
	if v(bv) <= v(ak) {
		R = G
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = s
	R = G
	goto c
v:
	F = d + -4
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 8)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 8)))
	U = *I(p.Add(a, u(b)))
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 48, 8)))
	if v(bt) < v(dE) {
		goto S
	}
	if v(bt) <= v(dD) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = at
	*I(p.Add(a, u(F))) = au
	bJ = *I(p.Add(a, v(u(b))+4))
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 48, 8)))
	bK = *I(p.Add(a, u(b)))
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 48, 8)))
	if v(ee) <= v(ed) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = bK
	*I(p.Add(a, u(b))) = bJ
	return
u:
	bG = d + -4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(bH)), 48, 8)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 48, 8)))
	if v(ec) <= v(eb) {
		goto a
	}
	*I(p.Add(a, u(b))) = bH
	*I(p.Add(a, u(bG))) = bI
	return
S:
	if !(v(bt) <= v(dD)) {
		*I(p.Add(a, u(b))) = at
		*I(p.Add(a, u(F))) = U
		return
	}
	*I(p.Add(a, v(u(b))+4)) = U
	*I(p.Add(a, u(b))) = au
	bL = *I(p.Add(a, u(F)))
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(bL)), 48, 8)))
	if v(dE) <= v(ef) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = bL
	*I(p.Add(a, u(F))) = U
	return
R:
	if v(bu) <= v(ak) {
		goto T
	}
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, u(b))) = s
U:
	R = t
	goto c
T:
	*I(p.Add(a, v(u(b))+4)) = t
	*I(p.Add(a, u(b))) = G
	if v(bv) <= v(ak) {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+4)) = s
	goto U
y:
	if D != 0 {
		goto V
	}
	if b == d {
		goto a
	}
	aF = i(u(l+-2) >> 1)
	w = aF
W:
	if aF < w {
		goto q
	}
	aG = 2
	b3 = b + w<<(uint(aG)%32)
	b4 = 1
	b5 = w << (uint(b4) % 32)
	aH = b5 | b4
	H = b + aH<<(uint(aG)%32)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	b6 = b5 + aG
	if l <= b6 {
		aJ = aI
		cb = H
		cc = aH
		goto X
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 8)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 48, 8)))
	dS = base.B2i32(v(al) < v(am))
	if v(al) < v(am) {
		goto Y
	}
	b8 = H
Z:
	if v(al) < v(am) {
		goto aa
	}
	b9 = aH
ab:
	if v(al) < v(am) {
		goto ac
	}
	ca = aI
ad:
	aJ = ca
	cb = b8
	cc = b9
X:
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 8)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(cd)), 48, 8)))
	if v(ek) < v(dH) {
		goto q
	}
	aK = aJ
	aM = cb
	aO = cc
	aP = b3
	ce = aK
	aL = aM
	aN = aO
	cf = aP
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4))) = ce
	if aF < aN {
		goto af
	}
	cg = 1
	ch = aN << (uint(cg) % 32)
	aQ = ch | cg
	ci = 2
	K = b + aQ<<(uint(ci)%32)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cj = ch + ci
	if l <= cj {
		aS = aR
		co = K
		cp = aQ
		goto ag
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 8)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(ck)), 48, 8)))
	dT = base.B2i32(v(an) < v(ao))
	if v(an) < v(ao) {
		goto ah
	}
	cl = K
ai:
	if v(an) < v(ao) {
		goto aj
	}
	cm = aQ
ak:
	if v(an) < v(ao) {
		goto al
	}
	cn = aR
am:
	aS = cn
	co = cl
	cp = cm
ag:
	el = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 48, 8)))
	if v(dH) <= v(el) {
		aK = aS
		aM = co
		aO = cp
		aP = aL
		ce = aK
		aL = aM
		aN = aO
		cf = aP
		goto ae
	}
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = cd
q:
	if w != 0 {
		w = w + -1
		goto W
	}
	cq = d
	L = l
an:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aT = 0
	aU = b
ao:
	cs = 1
	ct = aT << (uint(cs) % 32)
	cu = ct | cs
	cv = 2
	cw = aU + aT<<(uint(cv)%32)
	aV = cw + 4
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	cx = ct + cv
	if cx < L {
		goto ap
	}
	aX = cu
	cD = aW
	n = aV
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = cD
	if aX <= i(u(L+-2)>>1) {
		aT = aX
		aU = n
		goto ao
	}
	Y = cq + -4
	if n != Y {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = cr
m:
	if 2 < L {
		cq = Y
		L = L + -1
		goto an
	}
	goto a
z:
	if bN != 0 {
		goto a
	}
	aC = av
	aE = b
	W = aC
	aD = aE
as:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 48, 8)))
	bY = *I(p.Add(a, u(aD)))
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(bY)), 48, 8)))
	if v(ei) <= v(dG) {
		goto at
	}
	X = W
	bZ = bY
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = bZ
	b0 = X + -4
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(X+-8)), 0, 4)))
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(b1)), 48, 8)))
	if v(dG) < v(ej) {
		X = b0
		bZ = b1
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4))) = bX
at:
	b2 = W + 4
	if b2 != d {
		aC = b2
		aE = W
		W = aC
		aD = aE
		goto as
	}
	goto a
av:
	bU = bS + 4
	goto E
D:
	bR = V + -4
	bS = bR + b
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 48, 8)))
	if v(dF) < v(eh) {
		V = bR
		bQ = bT
		goto C
	}
	goto av
V:
	c = b + l<<1&-4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 8)))
	if u(l) < 129 {
		goto aw
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 8)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 48, 8)))
	if v(bw) < v(dJ) {
		goto ax
	}
	if v(bw) <= v(ar) {
		goto g
	}
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, u(k))) = a4
	cP = *I(p.Add(a, u(c)))
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(cP)), 48, 8)))
	cQ = *I(p.Add(a, u(b)))
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 48, 8)))
	if v(ep) <= v(eo) {
		goto g
	}
	*I(p.Add(a, u(b))) = cP
	*I(p.Add(a, u(c))) = cQ
g:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 48, 8)))
	g = c + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 48, 8)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 48, 8)))
	if v(bx) < v(dL) {
		goto ay
	}
	if v(bx) <= v(dK) {
		goto h
	}
	*I(p.Add(a, u(g))) = a6
	*I(p.Add(a, u(T))) = a7
	cS = *I(p.Add(a, u(g)))
	er = *J(p.Add(a, base.MemoryEA(m, v(u(cS)), 48, 8)))
	cT = *I(p.Add(a, v(u(b))+4))
	es = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 48, 8)))
	if v(es) <= v(er) {
		goto h
	}
	*I(p.Add(a, v(u(b))+4)) = cS
	*I(p.Add(a, u(g))) = cT
h:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 48, 8)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	by = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 48, 8)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 48, 8)))
	if v(by) < v(dN) {
		goto az
	}
	if v(by) <= v(dM) {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = a9
	*I(p.Add(a, u(S))) = ba
	cV = *I(p.Add(a, v(u(c))+4))
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(cV)), 48, 8)))
	cW = *I(p.Add(a, v(u(b))+8))
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(cW)), 48, 8)))
	if v(ev) <= v(eu) {
		goto i
	}
	*I(p.Add(a, v(u(b))+8)) = cV
	*I(p.Add(a, v(u(c))+4)) = cW
i:
	x = *I(p.Add(a, v(u(c))+4))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	Z = *I(p.Add(a, u(c)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 8)))
	q = *I(p.Add(a, u(g)))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	if v(bz) < v(bA) {
		goto aA
	}
	if v(bz) <= v(as) {
		goto p
	}
	*I(p.Add(a, v(u(c))+4)) = Z
	*I(p.Add(a, u(c))) = x
	if v(bA) <= v(as) {
		goto r
	}
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, u(g))) = x
	ad = q
	goto d
Y:
	b8 = H + 4
	goto Z
aa:
	b9 = b6
	goto ab
ac:
	ca = b7
	goto ad
ah:
	cl = K + 4
	goto ai
aj:
	cm = cj
	goto ak
al:
	cn = ck
	goto am
ap:
	cy = cw + 8
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 48, 8)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(cz)), 48, 8)))
	dU = base.B2i32(v(ap) < v(aq))
	if v(ap) < v(aq) {
		goto aB
	}
	cA = aV
aC:
	if v(ap) < v(aq) {
		goto aD
	}
	cB = aW
aE:
	if v(ap) < v(aq) {
		goto aF
	}
	cC = cu
aG:
	aX = cC
	cD = cB
	n = cA
	goto aq
aB:
	cA = cy
	goto aC
aD:
	cB = cz
	goto aE
aF:
	cC = cx
	goto aG
ar:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = dV
	*I(p.Add(a, u(Y))) = cr
	cE = 2
	cF = (n - b + 4) >> (uint(cE) % 32)
	if cF < cE {
		goto m
	}
	cG = i(u(cF+-2) >> 1)
	cH = b + cG<<2
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	em = *J(p.Add(a, base.MemoryEA(m, v(u(cI)), 48, 8)))
	cJ = *I(p.Add(a, u(n)))
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 48, 8)))
	if v(dI) <= v(em) {
		goto m
	}
	aZ = cG
	a0 = cI
	a2 = cH
	a3 = n
	aY = aZ
	cK = a0
	a1 = a2
	cL = a3
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4))) = cK
	if aY == 0 {
		goto aI
	}
	cM = i(u(aY+-1) >> 1)
	cN = b + cM<<2
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	en = *J(p.Add(a, base.MemoryEA(m, v(u(cO)), 48, 8)))
	if v(en) < v(dI) {
		aZ = cM
		a0 = cO
		a2 = cN
		a3 = a1
		aY = aZ
		cK = a0
		a1 = a2
		cL = a3
		goto aH
	}
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = cJ
	goto m
aw:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 48, 8)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 48, 8)))
	if v(bB) < v(dO) {
		goto aJ
	}
	if v(bB) <= v(ar) {
		goto b
	}
	*I(p.Add(a, u(b))) = N
	*I(p.Add(a, u(k))) = bc
	cY = *I(p.Add(a, u(b)))
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(cY)), 48, 8)))
	cZ = *I(p.Add(a, u(c)))
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 48, 8)))
	if v(ey) <= v(ex) {
		goto b
	}
	*I(p.Add(a, u(c))) = cY
	*I(p.Add(a, u(b))) = cZ
	goto b
ax:
	if v(bw) <= v(ar) {
		goto aK
	}
	*I(p.Add(a, u(b))) = N
aL:
	*I(p.Add(a, u(k))) = a5
	goto g
aK:
	*I(p.Add(a, u(b))) = a4
	*I(p.Add(a, u(c))) = a5
	cR = *I(p.Add(a, u(k)))
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(cR)), 48, 8)))
	if v(dJ) <= v(eq) {
		goto g
	}
	*I(p.Add(a, u(c))) = cR
	goto aL
ay:
	if v(bx) <= v(dK) {
		goto aM
	}
	*I(p.Add(a, v(u(b))+4)) = a6
aN:
	*I(p.Add(a, u(T))) = a8
	goto h
aM:
	*I(p.Add(a, v(u(b))+4)) = a7
	*I(p.Add(a, u(g))) = a8
	cU = *I(p.Add(a, u(T)))
	et = *J(p.Add(a, base.MemoryEA(m, v(u(cU)), 48, 8)))
	if v(dL) <= v(et) {
		goto h
	}
	*I(p.Add(a, u(g))) = cU
	goto aN
az:
	if v(by) <= v(dM) {
		goto aO
	}
	*I(p.Add(a, v(u(b))+8)) = a9
aP:
	*I(p.Add(a, u(S))) = bb
	goto i
aO:
	*I(p.Add(a, v(u(b))+8)) = ba
	*I(p.Add(a, v(u(c))+4)) = bb
	cX = *I(p.Add(a, u(S)))
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(cX)), 48, 8)))
	if v(dN) <= v(ew) {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = cX
	goto aP
r:
	ad = x
	goto d
aA:
	if !(v(bz) <= v(as)) {
		*I(p.Add(a, v(u(c))+4)) = q
		*I(p.Add(a, u(g))) = x
		goto p
	}
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, u(g))) = Z
	if v(bA) <= v(as) {
		ad = q
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = q
	*I(p.Add(a, u(c))) = x
	goto r
aJ:
	if v(bB) <= v(ar) {
		goto aQ
	}
	*I(p.Add(a, u(c))) = N
aR:
	*I(p.Add(a, u(k))) = bd
	goto b
aQ:
	*I(p.Add(a, u(c))) = bc
	*I(p.Add(a, u(b))) = bd
	c0 = *I(p.Add(a, u(k)))
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(c0)), 48, 8)))
	if v(dO) <= v(ez) {
		goto b
	}
	*I(p.Add(a, u(b))) = c0
	goto aR
P:
	if v(bC) <= v(dP) {
		goto aS
	}
	*I(p.Add(a, u(b))) = aa
aT:
	*I(p.Add(a, u(f))) = ac
	z = ac
	goto e
Q:
	*I(p.Add(a, u(e))) = aa
	*I(p.Add(a, u(f))) = ab
	c2 = *I(p.Add(a, u(e)))
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(c2)), 48, 8)))
	c3 = *I(p.Add(a, u(b)))
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 48, 8)))
	if v(eB) <= v(eA) {
		z = ab
		goto e
	}
	*I(p.Add(a, u(b))) = c2
	*I(p.Add(a, u(e))) = c3
	dW = *I(p.Add(a, u(f)))
	z = dW
	goto e
aS:
	*I(p.Add(a, u(b))) = ab
	*I(p.Add(a, u(e))) = ac
	be = *I(p.Add(a, u(f)))
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 48, 8)))
	if v(dQ) <= v(eC) {
		z = be
		goto e
	}
	*I(p.Add(a, u(e))) = be
	goto aT
G:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(dY)), 48, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 8)))
	if v(eS) < v(o) {
		C = o
		goto H
	}
	dZ = *I(p.Add(a, u(k)))
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(dZ)), 48, 8)))
	if v(o) < v(eT) {
		goto aU
	}
	A = b + 4
aV:
	if u(d) <= u(A) {
		r = A
		goto s
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(d0)), 48, 8)))
	if v(eU) <= v(o) {
		A = A + 4
		goto aV
	}
	r = A
s:
	if u(d) <= u(r) {
		af = d
		goto aW
	}
	dj = d
aX:
	bg = dj + -4
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(d2)), 48, 8)))
	if v(o) < v(eW) {
		dj = bg
		goto aX
	}
	af = bg
aW:
	if u(af) <= u(r) {
		bj = r
		goto aY
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bh = r
	dk = d4
	bi = af
	dl = d3
aZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4))) = dl
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4))) = dk
	dm = bh
a0:
	P = dm + 4
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(dn)), 48, 8)))
	if v(eX) <= v(o) {
		dm = P
		goto a0
	}
	do = bi
a1:
	ag = do + -4
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	eY = *J(p.Add(a, base.MemoryEA(m, v(u(dp)), 48, 8)))
	if v(o) < v(eY) {
		do = ag
		goto a1
	}
	if u(P) < u(ag) {
		bh = P
		dk = dn
		bi = ag
		dl = dp
		goto aZ
	}
	bj = P
aY:
	bk = bj + -4
	if b == bk {
		goto a2
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	*I(p.Add(a, u(b))) = d5
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4))) = ae
	b = bj
	D = O
	E = 0
	goto j
aU:
	di = b
a3:
	bf = di + 4
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(d1)), 48, 8)))
	if v(eV) <= v(o) {
		di = bf
		goto a3
	}
	r = bf
	goto s
J:
	ds = d
a4:
	bo = ds + -4
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	e1 = *J(p.Add(a, base.MemoryEA(m, v(u(d7)), 48, 8)))
	if v(C) <= v(e1) {
		ds = bo
		goto a4
	}
	B = bo
	goto o
L:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bp = Q
	dt = d8
	bq = B
	du = dr
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = dt
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = du
	br = bp
a6:
	ai = br + 4
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(dv)), 48, 8)))
	if v(e2) < v(C) {
		br = ai
		goto a6
	}
	dw = bq
a7:
	aj = dw + -4
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	e3 = *J(p.Add(a, base.MemoryEA(m, v(u(dx)), 48, 8)))
	if v(C) <= v(e3) {
		dw = aj
		goto a7
	}
	if u(ai) < u(aj) {
		bp = ai
		dt = dx
		bq = aj
		du = dv
		goto a5
	}
	h = br + 0
	goto M
k:
	Fn58890(m, b, h, O, dh)
	a = m.M
	b = h + 4
	D = O
	E = 0
	goto j
O:
	if dy != 0 {
		b = dz
		D = O
		goto j
	}
	goto k
	goto k
}
func Fn63115(m *base.Module, l0 int32, l1 int32) int32 {
	var n u
	a := m.M
	var bD, f, aH, e, bE, y, ah, bF, z, bG, aI, bH, bI, aJ, c, bJ i
	var bK, A, bL, ai, aK, bM, bN, aL, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, aj, aM, bY, bZ, aN, b0, b1, ak, b2, b3, b4, b5, b6, b7 i
	var C, b8, b9, al, aO, ca, aP, aQ, D, E, aR, cb, F, am, G, cc i
	var K, an, L, cd, N, ao, O, ce, P, ap, cf, Q, cg, aS, ch, ci i
	var cj, aT, g, aq, ck, aU, aV, cl, cm, aW, aX, R, S, aY, aZ, ar i
	var T, as, V, W, at, cn, X, co, a0, cp, cq, cr, a1, r, cs, ct i
	var cu, Y, cv, au, Z, cw, cx, aa, av, cy, ab, cz, a2, cA, cB, cC i
	var a3, s, cD, cE, cF, cG, ac, cH, aw, cI, ax, a4, ad, a5, cJ, ay i
	var a6, az, cK, cL, aA, a7, a8, cM, aB, ae, cN, cO, l, a9, t, ba i
	var cP, cQ, bb, af, cR, cS, bc, cT, bd, be, cU, o, q, cV, cW, bf i
	var aC, cX, ag, bg, cY, bh, aD, cZ, c0, c1, bi, c2, bj, bk, bl, c3 i
	var c4, bm, c5, bn, bo, c6, c7, c8, c9, da, db, d i
	var dc, dd, de, df, dg, dh, w, bp, bq, br, aE, bs, bt, di, bu, dj j
	var dk, bv, dl, bw, bx, by, bz, dm, dn, do, dp, x, bA, aF, bB, dq j
	var dr, bC, ds, dt, du, aG, dv j
	_, _, _, _, _ = bG, cg, ck, co, cz
	bD = m.G0
	f = bD - 192
	m.G0 = f
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = 134
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	switch bE + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
		d = e
	}
a:
	m.G0 = f + 192
	return d
g:
	dj = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(l0))+24)) = dj
	dk = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+32)) = dk
	bv = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l0))+40)) = bv
	dl = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+48)) = dl
	cV = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+56)) = cV
	bw = 0
	if bv != bw {
		goto E
	}
	cW = *I(p.Add(a, v(u(l1))+80))
	if cW != 7 {
		x = bw
		goto m
	}
	bf = 0
	aC = f + 48
	cX = m.G0
	ag = cX - 16
	m.G0 = ag
	bg = Fn9115(m, bf, 1, ag+8)
	a = m.M
	if bg == bf {
		goto F
	}
	cY = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cY+28)), 0, 4))) = bg
G:
	m.G0 = ag + 16
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	do = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4))))
	x = dn*1000000000 + do
m:
	bh = l0 + 72
	bA = 0
	aF = *J(p.Add(a, v(u(l1))+56))
	if aF != bA {
		goto H
	}
	bB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = bB
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = bB
	aG = bA
n:
	*J(p.Add(a, v(u(l0))+88)) = aG
	aD = q + 24
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	if cZ != 0 {
		goto I
	}
	*I(p.Add(a, v(u(l0))+60)) = aD
o:
	bo = 128
J:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(aD+bo)), 0, 4)))
	*I(p.Add(a, v(u(l0))+64)) = c6
	c7 = *I(p.Add(a, v(u(l1))+72))
	c8 = *I(p.Add(a, v(u(l1))+76))
	Fn63355(m, c7, c8, l0+896, 64, l0+960)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4))) = da
	dv = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 8))) = dv
	db = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 4))) = db
	d = 0
	goto a
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = bu
	be = 18700608
	cU = *I(p.Add(a, v(u(l1))+48))
	if cU != be {
		d = e
		goto a
	}
	o = aH
	q = be
	goto g
d:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4)))
	if 64 < u(af) {
		d = e
		goto a
	}
	if af == 0 {
		goto q
	}
	if af == 0 {
		goto q
	}
	cR = i(*H(p.Add(a, v(u(c))+26)))
	cS = i(*H(p.Add(a, v(u(c))+28)))
	bc = cR + cS + 3
	cT = i(*H(p.Add(a, v(u(c))+24)))
	if u(bc) < u(cT) {
		goto K
	}
	bd = 0
L:
	base.MemoryCopy(m, l0+816, bd, af)
q:
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	bu = di
	goto p
r:
	if 512 < u(t) {
		d = e
		goto a
	}
	if t == 0 {
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if u(ba+-5) < 4 {
		goto s
	}
	if ba == 15 {
		goto s
	}
	cP = i(*H(p.Add(a, v(u(c))+26)))
	bb = A + cP + 2
M:
	if t == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+300, bb, t)
	goto d
c:
	a9 = i(*H(p.Add(a, v(u(c))+28)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 812, 4))) = a9
	t = a9
	goto r
e:
	if l == 0 {
		d = e
		goto a
	}
	o = aH
	q = l
	goto g
B:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	av = 0
N:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	cy = 0
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+av, i(0), 4)))))
	if ab == cy {
		goto h
	}
	cz = 68
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(68), 4)))))
	cA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(68), 4)))))
	cB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(72), 4)))))
	if u(aa) < u(a2) {
		goto h
	}
	if u(cA+cB*224) <= u(aa) {
		goto h
	}
	cC = base.I32_rem_u_s(aa-a2, i(224))
	if cC == 0 {
		s = aa
		goto O
	}
h:
	a3 = av + 4
	if a3 != 1024 {
		av = a3
		goto N
	}
	s = 0
O:
	if s == 0 {
		d = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = 0
	*I(p.Add(a, v(u(l0))+100)) = 6
	*I(p.Add(a, v(u(l0))+96)) = 785740
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = dh
	cD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4)))))
	cE = *I(p.Add(a, v(u(l1))+104))
	if cD&-4 != cE {
		goto P
	}
	cF = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 1))) = b(cF)
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 4)))
	ac = Fn61772(m, f, 47, f+188, s+32, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	w = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4))))
	aw = f + 48 | 1
	cI = m.G0
	ax = cI - 16
	m.G0 = ax
	if !(-1 < w) {
	}
	a4 = Fn65655(m, ax+15, w)
	a = m.M
	ad = aw + a4
	if a4&1 != 0 {
		goto Q
	}
	ay = ad
	br = w
R:
	if u(ay) <= u(aw) {
		goto S
	}
	a6 = ay
	aE = br
T:
	az = a6 + -2
	bs = 100
	bt = base.I64_div_u_s(aE, bs)
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aE-bt*bs)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))) = h(cK)
	if u(aw) < u(az) {
		a6 = az
		aE = bt
		goto T
	}
S:
	cL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(cL)
	m.G0 = ax + 16
	aA = ad - (f + 48)
	a7 = ac + aA
	*I(p.Add(a, v(u(l0))+812)) = a7
	if u(a7+-513) < 4294966784 {
		d = e
		goto a
	}
	a8 = l0 + 300
	if ac == 0 {
		goto U
	}
	base.MemoryCopy(m, a8, f, ac)
U:
	if aA == 0 {
		goto t
	}
	base.MemoryCopy(m, a8+ac, f+48, aA)
t:
	cM = 0
	*I(p.Add(a, v(u(l0))+880)) = cM
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	ae = *I(p.Add(a, v(u(l1))+48))
	if u(ae) < u(aB) {
		d = e
		goto a
	}
	cN = *I(p.Add(a, k[41]))
	if u(aB+cN*320) <= u(ae) {
		d = e
		goto a
	}
	cO = base.I32_rem_u_s(ae-aB, i(320))
	if cO != 0 {
		d = e
		goto a
	}
	l = ae
	goto e
A:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	at = 0
V:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	cn = 0
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+at, i(0), 4)))))
	if X == cn {
		goto i
	}
	co = 68
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(68), 4)))))
	cp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(68), 4)))))
	cq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(72), 4)))))
	if u(W) < u(a0) {
		goto i
	}
	if u(cp+cq*704) <= u(W) {
		goto i
	}
	cr = base.I32_rem_u_s(W-a0, i(704))
	if cr == 0 {
		r = W
		goto W
	}
i:
	a1 = at + 4
	if a1 != 16384 {
		at = a1
		goto V
	}
	r = 0
W:
	if r == 0 {
		d = e
		goto a
	}
	cs = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = cs
	*I(p.Add(a, v(u(l0))+100)) = 4
	*I(p.Add(a, v(u(l0))+96)) = 935941
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = dg
	ct = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
	cu = *I(p.Add(a, v(u(l1))+104))
	if ct&-4 != cu {
		goto X
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 536, 4)))
	*I(p.Add(a, v(u(l0))+812)) = Y
	if u(Y+-513) < 4294966784 {
		d = e
		goto a
	}
	if Y == 0 {
		goto u
	}
	base.MemoryCopy(m, l0+300, r+24, Y)
u:
	cv = 0
	*I(p.Add(a, v(u(l0))+880)) = cv
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	Z = *I(p.Add(a, v(u(l1))+48))
	if u(Z) < u(au) {
		d = e
		goto a
	}
	cw = *I(p.Add(a, k[42]))
	if u(au+cw*320) <= u(Z) {
		d = e
		goto a
	}
	cx = base.I32_rem_u_s(Z-au, i(320))
	if cx == 0 {
		l = Z
		goto e
	}
	d = e
	goto a
z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	ap = 0
Y:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	cf = 0
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+ap, i(0), 4)))))
	if Q == cf {
		goto j
	}
	cg = 68
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(68), 4)))))
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(68), 4)))))
	ci = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(72), 4)))))
	if u(P) < u(aS) {
		goto j
	}
	if u(ch+ci*704) <= u(P) {
		goto j
	}
	cj = base.I32_rem_u_s(P-aS, i(704))
	if cj == 0 {
		g = P
		goto Z
	}
j:
	aT = ap + 4
	if aT != 16384 {
		ap = aT
		goto Y
	}
	g = 0
Z:
	if g == 0 {
		d = e
		goto a
	}
	aq = i(*B(p.Add(a, v(u(l1))+84)))
	ck = base.B2i32(aq == 4)
	if aq == 4 {
		goto aa
	}
	aU = 15
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = aU
	if aq == 4 {
		goto ac
	}
	aV = 941060
ad:
	*I(p.Add(a, v(u(l0))+96)) = aV
	cl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if cl&-4 != cm {
		goto ae
	}
	aW = l0 + 104
	aX = g + 12
	if aW == aX {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 204, 4)))
	if 191 < u(R+-1) {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = R
	if R == 0 {
		goto k
	}
	base.MemoryCopy(m, aW, aX, R)
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 400, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 812, 4))) = S
	if u(S+-513) < 4294966784 {
		d = e
		goto a
	}
	if S == 0 {
		goto ag
	}
	base.MemoryCopy(m, l0+300, g+208, S)
ag:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 404, 4)))
	if 64 < u(aY) {
		goto v
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if u(aY) <= u(aZ) {
		goto v
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+aZ<<2, i(420), 4)))))
	if ar == 0 {
		goto ah
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = T
	if u(T+-65) < 4294967232 {
		d = e
		goto a
	}
	if T == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+816, ar+4, T)
f:
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = df
	V = *I(p.Add(a, v(u(l1))+48))
	if V == 18700032 {
		l = V
		goto e
	}
	if V == 18700224 {
		l = V
		goto e
	}
	d = e
	goto a
y:
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = N
	*I(p.Add(a, v(u(l0))+812)) = N
	*I(p.Add(a, v(u(l0))+296)) = N
	*I(p.Add(a, v(u(l0))+100)) = N
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = de
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	O = *I(p.Add(a, v(u(l1))+48))
	if u(O) < u(ao) {
		d = e
		goto a
	}
	ce = *I(p.Add(a, k[43]))
	if u(ao+ce<<8) <= u(O) {
		d = e
		goto a
	}
	if (O-ao)&255 == 0 {
		l = O
		goto e
	}
	d = e
	goto a
x:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = K
	*I(p.Add(a, v(u(l0))+812)) = K
	*I(p.Add(a, v(u(l0))+296)) = K
	*I(p.Add(a, v(u(l0))+100)) = K
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = dd
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	L = *I(p.Add(a, v(u(l1))+48))
	if u(L) < u(an) {
		d = e
		goto a
	}
	cd = *I(p.Add(a, k[44]))
	if u(an+cd<<8) <= u(L) {
		d = e
		goto a
	}
	if (L-an)&255 == 0 {
		l = L
		goto e
	}
	d = e
	goto a
w:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = F
	*I(p.Add(a, v(u(l0))+812)) = F
	*I(p.Add(a, v(u(l0))+296)) = F
	*I(p.Add(a, v(u(l0))+100)) = F
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = dc
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	G = *I(p.Add(a, v(u(l1))+48))
	if u(G) < u(am) {
		d = e
		goto a
	}
	cc = *I(p.Add(a, k[45]))
	if u(am+cc<<8) <= u(G) {
		d = e
		goto a
	}
	if (G-am)&255 == 0 {
		l = G
		goto e
	}
	d = e
	goto a
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8))) = 0
	E = 0
	*I(p.Add(a, v(u(l0))+880)) = E
	*I(p.Add(a, v(u(l0))+812)) = E
	*I(p.Add(a, v(u(l0))+296)) = E
	*I(p.Add(a, v(u(l0))+100)) = E
	aR = 18700416
	cb = *I(p.Add(a, v(u(l1))+48))
	if cb != aR {
		d = e
		goto a
	}
	o = 18718720
	q = aR
	goto g
D:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	ah = 0
ai:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	bF = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18570712+ah, i(0), 4)))))
	if z == bF {
		goto l
	}
	bG = 68
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(72), 4)))))
	if u(y) < u(aI) {
		goto l
	}
	if u(bH+bI<<9) <= u(y) {
		goto l
	}
	if (y-aI)&511 == 0 {
		c = y
		goto aj
	}
l:
	aJ = ah + 4
	if aJ != 4096 {
		ah = aJ
		goto ai
	}
	c = 0
aj:
	if c == 0 {
		d = e
		goto a
	}
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if bJ&-4 != bK {
		goto ak
	}
	A = c + 30
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))))
	switch bL {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8:
		goto at
	case 9:
		goto au
	case 10:
		goto av
	case 11:
		goto aw
	case 12:
		goto ax
	case 13:
		goto ay
	case 14:
		goto az
	case 15:
		goto aA
	case 16:
		goto aB
	case 17:
		goto aC
	default:
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = C
	*I(p.Add(a, v(u(l0))+812)) = C
	*I(p.Add(a, v(u(l0))+296)) = C
	*I(p.Add(a, v(u(l0))+100)) = C
	goto d
ak:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = D
	*I(p.Add(a, v(u(l0))+812)) = D
	*I(p.Add(a, v(u(l0))+296)) = D
	*I(p.Add(a, v(u(l0))+100)) = D
	bu = 0
	goto p
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 17
	*I(p.Add(a, v(u(l0))+96)) = 809598
	b8 = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	al = i(*H(p.Add(a, v(u(c))+28)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 812, 4))) = al
	aO = i(*H(p.Add(a, v(u(c))+24)))
	ca = i(*H(p.Add(a, v(u(c))+26)))
	aP = al + ca
	if u(aP+3) < u(aO) {
		goto aD
	}
	aQ = 0
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = aQ
	t = al
	goto r
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 16
	*I(p.Add(a, v(u(l0))+96)) = 774952
	b6 = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	goto c
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 11
	*I(p.Add(a, v(u(l0))+96)) = 757040
	b4 = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	goto c
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 15
	*I(p.Add(a, v(u(l0))+96)) = 796657
	b2 = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
am:
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = ak
	*I(p.Add(a, v(u(l0))+812)) = ak
	*I(p.Add(a, v(u(l0))+296)) = ak
	*I(p.Add(a, v(u(l0))+100)) = 11
	*I(p.Add(a, v(u(l0))+96)) = 885061
	goto d
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 9
	*I(p.Add(a, v(u(l0))+96)) = 943660
	b0 = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
ax:
	aN = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = aN
	*I(p.Add(a, v(u(l0))+100)) = 4
	*I(p.Add(a, v(u(l0))+96)) = 969204
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = aN
	goto c
aw:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 15
	*I(p.Add(a, v(u(l0))+96)) = 950972
	bY = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
av:
	aM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = aM
	*I(p.Add(a, v(u(l0))+100)) = 15
	*I(p.Add(a, v(u(l0))+96)) = 885793
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = aM
	goto c
au:
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = aj
	*I(p.Add(a, v(u(l0))+812)) = aj
	*I(p.Add(a, v(u(l0))+296)) = aj
	*I(p.Add(a, v(u(l0))+100)) = 6
	*I(p.Add(a, v(u(l0))+96)) = 781868
	goto d
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 5
	*I(p.Add(a, v(u(l0))+96)) = 775940
	bW = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 7
	*I(p.Add(a, v(u(l0))+96)) = 830222
	bU = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 9
	*I(p.Add(a, v(u(l0))+96)) = 921903
	bS = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
aq:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 8
	*I(p.Add(a, v(u(l0))+96)) = 849189
	bQ = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 5
	*I(p.Add(a, v(u(l0))+96)) = 941513
	bO = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto c
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 6
	*I(p.Add(a, v(u(l0))+96)) = 1011977
	bM = i(*H(p.Add(a, v(u(c))+26)))
	Fn61976(m, l0+104, c+31, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = aL
	*I(p.Add(a, v(u(l0))+812)) = aL
	goto d
an:
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = aK
	*I(p.Add(a, v(u(l0))+100)) = 10
	*I(p.Add(a, v(u(l0))+96)) = 952999
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = aK
	goto c
al:
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = ai
	*I(p.Add(a, v(u(l0))+812)) = ai
	*I(p.Add(a, v(u(l0))+296)) = ai
	*I(p.Add(a, v(u(l0))+100)) = 6
	*I(p.Add(a, v(u(l0))+96)) = 883437
	goto d
b:
	return 0
aD:
	aQ = aO - aP + -4
	goto aE
aa:
	aU = 5
	goto ab
ac:
	aV = 941513
	goto ad
ae:
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = as
	*I(p.Add(a, v(u(l0))+812)) = as
	*I(p.Add(a, v(u(l0))+296)) = as
	goto f
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = 0
	goto k
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto f
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4))) = 0
	goto f
X:
	*I(p.Add(a, v(u(l0))+812)) = 0
	goto u
P:
	*I(p.Add(a, v(u(l0))+812)) = 0
	goto t
Q:
	a5 = ad + -1
	bp = 10
	bq = base.I64_div_u_s(w, bp)
	cJ = base.I32_wrap_i64(w-bq*bp) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))) = b(cJ)
	ay = a5
	br = bq
	goto R
s:
	cQ = i(*H(p.Add(a, v(u(c))+24)))
	bb = A + cQ
	goto M
K:
	bd = bc + A
	goto L
E:
	dp = *J(p.Add(a, v(u(l1))+64))
	x = dp
	goto m
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4))) = 0
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	by = 1000000000
	bz = base.I64_div_u_s(bx, by)
	*J(p.Add(a, u(aC))) = bz
	dm = bx - bz*by
	*U(p.Add(a, v(u(aC))+8)) = u(dm)
	goto G
H:
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = (aF - dq) * dr
	if x == 0 {
		bC = 0
		*J(p.Add(a, v(u(l0))+80)) = bC
		aG = bC
		goto n
	}
	ds = *J(p.Add(a, u(o)))
	dt = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, v(u(l0))+80)) = (x - ds) * dt
	du = *J(p.Add(a, v(u(o))+8))
	aG = du * (x - aF)
	goto n
I:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 164, 4)))
	c1 = m.G1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c1+384)), 0, 4)))
	if bi != 0 {
		goto aF
	}
	bj = 0
aG:
	bk = *I(p.Add(a, v(u(q))+156))
	if u(bj+-1) < u(c0) {
		goto aH
	}
	bl = aD
aI:
	*I(p.Add(a, v(u(l0))+60)) = bl
	if bk == 0 {
		goto o
	}
	c3 = *I(p.Add(a, v(u(q))+164))
	c4 = m.G1
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c4+384)), 0, 4)))
	if bm != 0 {
		goto aJ
	}
	bn = 0
aK:
	if u(bn+-1) < u(c3) {
		bo = 136
		goto J
	}
	goto o
aF:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 1968, 4)))
	bj = c2
	goto aG
aH:
	bl = bk
	goto aI
aJ:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 1968, 4)))
	bn = c5
	goto aK
}
