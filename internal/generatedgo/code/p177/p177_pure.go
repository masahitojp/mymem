package p177

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p176"
	"sync/atomic"
	p "unsafe"
)

func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, j, bz, bA, bB, ar, bC, bD, bE, as, bF, O, c, bG, b, bH i
	var bI, bJ, bK, bL, at, au, av, x, y, z, A, P, Q, bM, bN, bO i
	var bP, bQ, bR, aw, ax, R, bS, n, S, T, ay, az, o, bT, bU, bV i
	var bW, aA, aB, aC, e, bX, bY, bZ, b0, b1, b2, b3, b4, aD, aE, b5 i
	var b6, aF, f, q, b7, aG, b8, aH, b9, ca, aI, cb, aJ, cc, cd, aK i
	var ce, aL, aM, U, C, cf, V, cg, ch, W, ci, cj, ck, aN, cl, X i
	var r, cm, aO, aP, aQ, D, k, Y, Z, aR, cn, aa, co, cp, cq, aS i
	var aT, cr, cs, ct, E, ab, s, cu, aU, aV, aW, F, l, ac, ad, aX i
	var cv, ae, cw, cx, cy, aY, aZ, cz, cA, cB, G, a0, a1, a2, a3, af i
	var a4, a5, H, cC, cD, a6, a7, cE, ag, J, cF, cG, cH, a8, g, t i
	var cI, a9, cJ, ba, cK, cL, bb, cM, bc, cN, cO, bd, cP, be, bf, ah i
	var K, cQ, ai, cR, cS, aj, cT, cU, cV, bg, cW, cX, cY, L, cZ, c0 i
	var c1, c2, c3, bh, h, w, c4, bi, c5, bj, c6, c7, bk, c8, bl, c9 i
	var da, bm, db, bn, bo, ak, N, dc, al, dd, de, am, df, dg, dh, bp i
	var di, bq, dj, dk, br, dl, dm, dn, do, d, bs, dp, bt, dq, an, bu i
	var bv, bw, ao, ap, dr, ds, bx, aq i
	_, _ = cn, cv
	by = m.G0
	j = by - 16
	m.G0 = j
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if base.B2i32(bz == 0) == 0 {
		goto i
	}
	bA = Fn1369(m, l0, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = ar
	aq = base.B2i32(bA != ar)
e:
	m.G0 = j + 16
	return aq
i:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if base.B2i32(bC == 0) == 0 {
		goto j
	}
	bD = Fn1369(m, l0, l2)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		as = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = as
		aq = base.B2i32(bD != as)
		goto e
	}
a:
	return 0
j:
	Fn1421(m, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	O = 0
	c = Fn1423(m, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b = Fn1423(m, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if b == 0 {
		d = O
		goto b
	}
	bI = Fn1473(m, b, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		d = O
		goto b
	}
	bK = Fn1473(m, l0, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		d = O
		goto b
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	au = 0
	if au < at {
		goto k
	}
	av = au
l:
	x = 0
	y = 1
	z = x
	A = x
	P = x
	Q = x
m:
	if av == z {
		goto f
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if bM <= z {
		goto f
	}
	bN = *I(p.Add(a, u(b)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+A)), 0, 4)))
	bP = *I(p.Add(a, u(l0)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = y + -1
	bR = *I(p.Add(a, v(u(j))+8))
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = aw - y
	ax = bO | bQ
	if ax != 0 {
		goto n
	}
	R = y
o:
	bS = *I(p.Add(a, v(u(j))+12))
	y = R
	z = z + 1
	A = A + 4
	P = bS&ax | bR&P
	Q = R + Q
	goto m
b:
	if l3 == 0 {
		goto g
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if bs == 0 {
		goto p
	}
	*I(p.Add(a, v(u(l3))+36)) = bs + -1
q:
	aq = d
	goto e
k:
	av = at
	goto l
f:
	n = Q << 5
	S = 32
	T = P ^ -1
	ay = 1
r:
	if S == 0 {
		goto s
	}
	az = T & ay
	n = n + az
	S = S + -1
	T = i(u(T) >> 1)
	ay = az
	goto r
n:
	R = aw
	goto o
s:
	o = 0
	bT = Fn1477(m, l0, l0, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		d = o
		goto b
	}
	bV = Fn1477(m, b, b, n)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		d = o
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aB < aA {
		goto t
	}
	aC = aB
u:
	e = aC + 1
	bX = Fn1370(m, l0, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		d = o
		goto b
	}
	bZ = Fn1370(m, b, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		d = o
		goto b
	}
	b1 = Fn1370(m, c, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		d = o
		goto b
	}
	b3 = *I(p.Add(a, u(l0)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	aD = -1
	aE = 0
	b5 = m.G0
	b6 = *I(p.Add(a, v(u(b))+4))
	aF = *I(p.Add(a, v(u(l0))+4))
	f = b5 - 16
	if (b4^aD)&1 != 0 {
		goto v
	}
	q = aE
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = q
	b7 = *I(p.Add(a, v(u(f))+12))
	aG = b7 & (b6 ^ aF)
	*I(p.Add(a, v(u(l0))+4)) = aF ^ aG
	b8 = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = b8 ^ aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(f))+12)) = q
	ca = *I(p.Add(a, v(u(f))+12))
	aI = ca & (b9 ^ aH)
	*I(p.Add(a, v(u(l0))+12)) = aH ^ aI
	cb = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = cb ^ aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(f))+12)) = q
	cd = *I(p.Add(a, v(u(f))+12))
	aK = (cc ^ aJ) & cd & 4
	*I(p.Add(a, v(u(l0))+16)) = aJ ^ aK
	ce = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = ce ^ aK
	aL = 0
	if aL < e {
		goto x
	}
	aM = aL
y:
	U = aM
	C = aE
z:
	if U == 0 {
		goto A
	}
	cf = *I(p.Add(a, u(b)))
	V = cf + C
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ch = *I(p.Add(a, u(l0)))
	W = ch + C
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, v(u(f))+12)) = q
	cj = *I(p.Add(a, v(u(f))+12))
	ck = *I(p.Add(a, u(W)))
	aN = cj & (cg ^ ci)
	*I(p.Add(a, u(W))) = ck ^ aN
	cl = *I(p.Add(a, u(V)))
	*I(p.Add(a, u(V))) = cl ^ aN
	U = U + -1
	C = C + 4
	goto z
t:
	aC = aA
	goto u
A:
	X = *I(p.Add(a, v(u(l0))+4))
	r = X + -1
	cm = i(*B(p.Add(a, v(u(l0))+16)))
	if cm&4 == 0 {
		goto B
	}
	aO = *I(p.Add(a, v(u(l0))+8))
	aP = 0
	if aP < aO {
		goto C
	}
	aQ = aP
D:
	D = 0
	k = D
	Y = D
	Z = D
	aR = D
E:
	if aQ == k {
		goto F
	}
	cn = base.B2i32(r == k)
	if r == k {
		goto G
	}
	aa = aR
H:
	co = *I(p.Add(a, u(l0)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+Y)), 0, 4)))
	cq = Fn1357(m, cp)
	a = m.M
	if r == k {
		goto I
	}
	aS = 0
J:
	k = k + 1
	Y = Y + 4
	Z = (aa^-1)&32 + Z + aS
	aR = aa
	goto E
v:
	q = aD
	goto w
x:
	aM = e
	goto y
c:
	ab = *I(p.Add(a, v(u(b))+4))
	s = ab + -1
	cu = i(*B(p.Add(a, v(u(b))+16)))
	if cu&4 == 0 {
		goto K
	}
	aU = *I(p.Add(a, v(u(b))+8))
	aV = 0
	if aV < aU {
		goto L
	}
	aW = aV
M:
	F = 0
	l = F
	ac = F
	ad = F
	aX = F
N:
	if aW == l {
		goto O
	}
	cv = base.B2i32(s == l)
	if s == l {
		goto P
	}
	ae = aX
Q:
	cw = *I(p.Add(a, u(b)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+ac)), 0, 4)))
	cy = Fn1357(m, cx)
	a = m.M
	if s == l {
		goto R
	}
	aY = 0
S:
	l = l + 1
	ac = ac + 4
	ad = (ae^-1)&32 + ad + aY
	aX = ae
	goto N
B:
	if X != 0 {
		goto T
	}
	E = 0
	goto c
C:
	aQ = aO
	goto D
F:
	if X != 0 {
		goto U
	}
	aT = 0
V:
	E = aT
	goto c
G:
	aa = -1
	goto H
I:
	aS = cq
	goto J
U:
	aT = Z
	goto V
T:
	cr = *I(p.Add(a, u(l0)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr+r<<2)), 0, 4)))
	ct = Fn1357(m, cs)
	a = m.M
	E = ct + r<<5
	goto c
d:
	if G < E {
		goto W
	}
	a0 = G
X:
	a1 = a0 * 3
	a2 = -4
	if a2 < a1 {
		goto Y
	}
	a3 = a2
Z:
	af = 1
	a4 = a3 + 5
aa:
	a5 = a4 + -1
	if a5 == 0 {
		goto ab
	}
	H = 0
	cC = *I(p.Add(a, u(b)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	a6 = H - af
	a7 = 31
	cE = *I(p.Add(a, v(u(b))+4))
	ag = -1
	J = cD & i(u(a6)>>(uint(a7)%32)) & (i(u(cE+ag)>>(uint(a7)%32)) ^ ag)
	cF = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = J ^ cF
	cG = m.G0
	cH = *I(p.Add(a, v(u(b))+4))
	a8 = *I(p.Add(a, v(u(l0))+4))
	g = cG - 16
	if J != 0 {
		goto ac
	}
	t = H
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	cI = *I(p.Add(a, v(u(g))+12))
	a9 = cI & (cH ^ a8)
	*I(p.Add(a, v(u(l0))+4)) = a8 ^ a9
	cJ = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = cJ ^ a9
	ba = *I(p.Add(a, v(u(l0))+12))
	cK = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(g))+12)) = t
	cL = *I(p.Add(a, v(u(g))+12))
	bb = cL & (cK ^ ba)
	*I(p.Add(a, v(u(l0))+12)) = ba ^ bb
	cM = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = cM ^ bb
	bc = *I(p.Add(a, v(u(l0))+16))
	cN = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(g))+12)) = t
	cO = *I(p.Add(a, v(u(g))+12))
	bd = (cN ^ bc) & cO & 4
	*I(p.Add(a, v(u(l0))+16)) = bc ^ bd
	cP = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = cP ^ bd
	be = 0
	if be < e {
		goto ae
	}
	bf = be
af:
	ah = bf
	K = H
ag:
	if ah == 0 {
		goto ah
	}
	cQ = *I(p.Add(a, u(b)))
	ai = cQ + K
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cS = *I(p.Add(a, u(l0)))
	aj = cS + K
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, v(u(g))+12)) = t
	cU = *I(p.Add(a, v(u(g))+12))
	cV = *I(p.Add(a, u(aj)))
	bg = cU & (cR ^ cT)
	*I(p.Add(a, u(aj))) = cV ^ bg
	cW = *I(p.Add(a, u(ai)))
	*I(p.Add(a, u(ai))) = cW ^ bg
	ah = ah + -1
	K = K + 4
	goto ag
K:
	if ab != 0 {
		goto ai
	}
	G = 0
	goto d
L:
	aW = aU
	goto M
O:
	if ab != 0 {
		goto aj
	}
	aZ = 0
ak:
	G = aZ
	goto d
P:
	ae = -1
	goto Q
R:
	aY = cy
	goto S
aj:
	aZ = ad
	goto ak
ai:
	cz = *I(p.Add(a, u(b)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+s<<2)), 0, 4)))
	cB = Fn1357(m, cA)
	a = m.M
	G = cB + s<<5
	goto d
W:
	a0 = E
	goto X
Y:
	a3 = a1
	goto Z
ab:
	br = 0
	*I(p.Add(a, v(u(l0))+12)) = br
	dl = Fn1475(m, l0, l0, n)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		d = br
		goto b
	}
	dn = Fn1474(m, l0, l0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	d = base.B2i32(dn != 0)
	goto b
ah:
	cX = Fn1436(m, c, b, l0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		d = H
		goto b
	}
	L = 0
	cZ = *I(p.Add(a, u(b)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	c1 = *I(p.Add(a, v(u(b))+4))
	c2 = m.G0
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bh = *I(p.Add(a, v(u(b))+4))
	h = c2 - 16
	if c0&i(u(L-c1)>>31) != 0 {
		goto al
	}
	w = L
am:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = w
	c4 = *I(p.Add(a, v(u(h))+12))
	bi = c4 & (c3 ^ bh)
	*I(p.Add(a, v(u(b))+4)) = bh ^ bi
	c5 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = c5 ^ bi
	bj = *I(p.Add(a, v(u(b))+12))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = w
	c7 = *I(p.Add(a, v(u(h))+12))
	bk = c7 & (c6 ^ bj)
	*I(p.Add(a, v(u(b))+12)) = bj ^ bk
	c8 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = c8 ^ bk
	bl = *I(p.Add(a, v(u(b))+16))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(h))+12)) = w
	da = *I(p.Add(a, v(u(h))+12))
	bm = (c9 ^ bl) & da & 4
	*I(p.Add(a, v(u(b))+16)) = bl ^ bm
	db = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = db ^ bm
	bn = 0
	if bn < e {
		goto an
	}
	bo = bn
ao:
	ak = bo
	N = L
ap:
	if ak == 0 {
		goto aq
	}
	dc = *I(p.Add(a, u(c)))
	al = dc + N
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	de = *I(p.Add(a, u(b)))
	am = de + N
	df = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, v(u(h))+12)) = w
	dg = *I(p.Add(a, v(u(h))+12))
	dh = *I(p.Add(a, u(am)))
	bp = dg & (dd ^ df)
	*I(p.Add(a, u(am))) = dh ^ bp
	di = *I(p.Add(a, u(al)))
	*I(p.Add(a, u(al))) = di ^ bp
	ak = ak + -1
	N = N + 4
	goto ap
ac:
	t = ag
	goto ad
ae:
	bf = e
	goto af
aq:
	if J != 0 {
		goto ar
	}
	bq = af
as:
	dj = Fn1474(m, b, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		af = bq | (0-J)&a6 + 1
		a4 = a5
		goto aa
	}
	d = L
	goto b
al:
	w = -1
	goto am
an:
	bo = e
	goto ao
ar:
	bq = 0
	goto as
g:
	goto q
p:
	dp = *I(p.Add(a, v(u(l3))+24))
	bt = dp + -1
	*I(p.Add(a, v(u(l3))+24)) = bt
	dq = *I(p.Add(a, v(u(l3))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(dq+bt<<2)), 0, 4)))
	bu = *I(p.Add(a, v(u(l3))+32))
	if u(bu) <= u(an) {
		goto h
	}
	bv = *I(p.Add(a, v(u(l3))+12))
	bw = an - bu
	*I(p.Add(a, v(u(l3))+12)) = bv + bw
	ao = bw
	ap = (bv + -1) & 15
at:
	if ao == 0 {
		goto h
	}
	if ap != 0 {
		goto au
	}
	dr = *I(p.Add(a, v(u(l3))+4))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = ds
	bx = 15
av:
	ao = ao + 1
	ap = bx
	goto at
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = an
	goto g
au:
	bx = ap + -1
	goto av
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var N, b, O, z, P, Q, j, R, k, S, c, T, U, V, l, W i
	var A, B, C, d, X, Y, Z, n, aa, D, ab, ac, ad, ae, o, af i
	var E, ag, ah, ai, F, q, aj, ak, al, am, G, an, ao, ap, aq, ar i
	var as, r, at, au, av, aw, H, ax, ay, az, aA, aB, s, aC, J, aD i
	var aE, K, aF, aG, aH, t, aI, L, aJ, aK, aL, aM, aN, aO, aP, w i
	var aQ, aR, x, aS, y, e, f, g, h, aT, aU, aV i
	_, _, _ = ao, ay, aD
	N = m.G0
	b = N - 80
	m.G0 = b
	if l0 != 0 {
		goto g
	}
	z = 0
h:
	if z != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 532169, 196, 38105)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 131, j, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = j
	B = 0
j:
	C = 0
	e = C
	f = A
	g = B
	h = C
b:
	Fn3737(m, b+16, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn3114(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2603(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = b + 80
	return f
c:
	e = c
	f = y
	g = d
	h = 0
	goto b
k:
	Fn3552(m, 1411393, 532169, 200)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = Fn2814(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if -1 < d {
		goto m
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 532169, 213, 38105)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 130, n, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = c
	f = n
	g = k
	h = 0
	goto b
i:
	k = Fn2814(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 65 <= u(k) {
		goto k
	}
	c = Fn1098(m, 9493576, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 532169, 207, 38105)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 114, l, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = l
	B = k
	goto j
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = O
	goto h
a:
	return 0
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if D == 0 {
		goto d
	}
	ab = Fn1024(m, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == d {
		goto d
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 532169, 221, 38105)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 123, o, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = o
	goto c
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if E != 0 {
		goto n
	}
	F = 163
o:
	q = 0
	aj = Fn3090(m, 1, F, q, b+12, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 532169, 231, 38105)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 6, 125, G, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = q
	goto c
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ah = Fn4149(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = ah
	goto o
p:
	ao = Fn2576(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ar = Fn4140(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	r = Fn2612(m, l7, ar, l8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if r != 0 {
		J = r
		goto e
	}
	au = *I(p.Add(a, v(u(b))+12))
	av = Fn4140(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = Fn3098(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if H != 0 {
		J = H
		goto e
	}
	ay = Fn2580(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 532169, 241, 38105)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 6, 125, s, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = s
	goto c
e:
	aD = Fn2578(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aF == 4 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 532169, 247, 38105)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 126, t, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = t
f:
	e = c
	f = x
	g = d
	h = r
	goto b
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aK = *I(p.Add(a, u(L)))
	aL = *I(p.Add(a, v(u(c))+4))
	aM = Fn1024(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn3119(m, l1, l2, aJ, aK, aM, J, d, b+16, l7, l8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		x = 0
		goto f
	}
	w = 0
	aQ = Fn2723(m, l0, w, w, b+16, w, l6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = aQ
	goto f
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, c, f, h, F, af, j, G, H, g, I, ag, k, t, J, l i
	var n, d, e, o, K, ah, w, L, ai, x, N, O, aj, y, P, ak i
	var z, Q, al, R, am, an, T, ao, A, U, ap, C, V, W, aq, q i
	var X, ar, r, Y, Z, aa, ab, ac, D, ad, E, as, at, au, s i
	if l0 == 0 {
		goto g
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if ae&2 != 0 {
		c = 9581840
		goto h
	}
g:
	c = 9581968
h:
	f = l2
	h = l3
i:
	if h < 1 {
		j = l3 >> 31 & l3
		goto b
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if F < 0 {
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 1))))
	if af != 224 {
		goto c
	}
	f = f + 1
	h = h + -1
	goto i
b:
	G = 3
	if j < G {
		goto j
	}
	H = G
k:
	g = j
l:
	if g < 4 {
		k = H
		goto d
	}
	I = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+g+-1)), 0, 1))))
	if I < 0 {
		goto e
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+I)), 0, 1))))
	if ag&236 != 224 {
		goto e
	}
	g = g + -1
	goto l
m:
	j = h
	goto b
c:
	goto m
j:
	H = j
	goto k
d:
	t = -1
	if k&3 != 0 {
		s = t
		goto a
	}
	if k != 0 {
		goto n
	}
	return 0
o:
	k = g
	goto d
e:
	goto o
a:
	return s
n:
	J = 0
	l = J
	n = J
p:
	d = l1 + n
	e = f + l
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k+-4 <= l {
		goto q
	}
	K = 255
	if o < 0 {
		w = K
		goto r
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))))
	w = ah
r:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if L < 0 {
		x = K
		goto s
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 1))))
	x = ai
s:
	N = 255
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if O < 0 {
		y = N
		goto t
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 1))))
	y = aj
t:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	if P < 0 {
		z = N
		goto u
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 1))))
	z = ak
u:
	if base.I32_extend8_s(x|w|y|z) < 0 {
		s = t
		goto a
	}
	Q = y << 6
	al = z | Q
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(al)
	R = x << 12
	am = i(u(Q&16320|R) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(am)
	an = i(u(R&983040|w<<18) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(an)
	l = l + 4
	n = n + 3
	goto p
q:
	T = 255
	if o < 0 {
		A = T
		goto v
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))))
	A = ao
v:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if U < 0 {
		C = T
		goto w
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 1))))
	C = ap
w:
	V = 255
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if W < 0 {
		q = V
		goto x
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 1))))
	q = aq
x:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	if X < 0 {
		r = V
		goto y
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 1))))
	r = ar
y:
	if base.I32_extend8_s(C|A|q|r) < 0 {
		s = t
		goto a
	}
	Y = 255
	Z = C&Y<<12 | A&Y<<18
	aa = q << 6 & 16320
	if l4 != -1 {
		D = l4
		goto z
	}
	ab = 255
	ac = 61
	D = base.B2i32(r&ab == ac) + base.B2i32(q&ab == ac)
z:
	ad = aa | Z
	E = i(u(Z) >> 16)
	switch D {
	default:
	case 1:
		goto A
	case 2:
		goto B
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	at = r | aa
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(at)
	au = i(u(ad) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(au)
f:
	s = n - D + 3
	goto a
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	as = i(u(ad) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(as)
	goto f
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	goto f
}
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, J, x, K, L, N, q, O, P, y, z, Q, R, S, T, U i
	var f, A, C, V, b, c, W, g, X, D, r, Y, Z, aa, d, ab i
	var E, ac, ad, ae, af, ag, h, ah, ai, aj, ak, al, am, s, an, F i
	var G, ao, t, ap, aq, e, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, j, k, l, aE, aF, w, aG, n, o, aH, aI, aJ, aK i
	var aL, aM i
	_, _ = at, ay
	if l2 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
l:
	if l3 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
m:
	if l0 != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 523273, 49, 382585)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 35, 105, x, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(L != 0) == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if N != 0 {
		goto q
	}
p:
	q = 0
	O = Fn4858(m, l0, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = q
		goto b
	}
	y = 9359917
	z = 0
	Q = Fn4858(m, l0, y, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		f = y
		goto b
	}
	j = 67
	k = z
	l = 113
e:
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 523273, j, 382585)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 35, l, w, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = w
	o = k
f:
	if l2 == 0 {
		goto r
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn3229(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = 0
r:
	if l3 == 0 {
		goto s
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn5659(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = 0
s:
	Fn5659(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn4942(m, o)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		return 0
	}
a:
	return 0
b:
	A = 0
	if l3|l4 == A {
		b = A
		goto h
	}
	C = Fn4780(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		b = C
		goto h
	}
	j = 81
	k = 0
	l = 524303
	goto e
o:
	if l1 == 0 {
		goto t
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if U != 0 {
		f = l1
		goto b
	}
t:
	f = 0
	goto b
q:
	S = Fn4858(m, l0, l1, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		f = l1
		goto b
	}
	j = 71
	k = 0
	l = 113
	goto e
h:
	c = Fn4862(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	g = 0
u:
	if c != 0 {
		goto v
	}
	D = -1
w:
	if D <= g {
		goto x
	}
	r = 0
	if c == r {
		d = r
		goto g
	}
	if g < 0 {
		d = r
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Y <= g {
		d = 0
		goto g
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+g<<2)), 0, 4)))
	d = aa
g:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	E = Fn4149(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E == 26 {
		goto y
	}
	if E != 21 {
		goto z
	}
	ad = Fn4859(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
A:
	if h == 0 {
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aj = Fn4871(m, h, f, l2, b, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn4796(m, h, 1387)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
z:
	g = g + 1
	goto u
x:
	Fn4796(m, c, 1386)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	t = 0
	if b == t {
		e = t
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ap == 0 {
		e = t
		goto k
	}
	aq = Fn4787(m, b, 0)
	a = m.M
	e = aq
k:
	if e == 0 {
		goto B
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ar == 0 {
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if as != 0 {
		goto c
	}
	at = Fn2576(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(l2)))
	aw = Fn5350(m, e, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn2578(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	*I(p.Add(a, u(l3))) = e
	goto d
i:
	s = Fn2557(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if s&-8388608 == 50331648 {
		n = 0
		o = b
		goto f
	}
	F = 0
	if s < F {
		goto C
	}
	G = 8388607
D:
	if G&s == 156 {
		n = F
		o = b
		goto f
	}
	j = 90
	k = b
	l = 114
	goto e
E:
	Fn4796(m, c, 1386)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto i
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = X
	goto w
j:
	goto E
y:
	af = Fn4860(m, d, f, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = af
	goto A
C:
	G = 2147483647
	goto D
B:
	Fn4778(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 1
c:
	if l4 == 0 {
		goto F
	}
	aA = Fn5345(m, l4, e, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		n = e
		o = b
		goto f
	}
	goto d
F:
	Fn5659(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11646(m *base.Module, l0 int32) int64 {
	a := m.M
	var ag, c, A, ah, s, C, ai, aj, D, ak, al, E, am, an, F, e i
	var ao, ap, aq, ar, as, h, at, au, G, H, J, k, t, w, l, av i
	var aw, ax, f, ay, az, K, aA, q, x, n, y, L, aB, aC, N, O i
	var aD, aE, P, Q, r, aF, R, g, S, o, T, V, W, X, aG, aH i
	var Y, Z, z, aa, ab, ac, aI, ad, ae, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, af, bc, bd, be, bf, bg, bh, bi, bj, d j
	ag = m.G0
	c = ag - 48
	m.G0 = c
	A = 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if ai != A {
		goto i
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 232, 4)))
	D = m.T0[aj].(func(*base.Module, i, i, i) i)(m, s, c+8, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D == 0 {
		e = A
		goto d
	}
j:
	d = 0
a:
	m.G0 = c + 48
	return d
d:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	switch ao {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 19:
		goto D
	default:
		d = 0
		goto a
	}
i:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 236, 4)))
	E = m.T0[al].(func(*base.Module, i, i) i)(m, s, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	if E != 0 {
		goto j
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if an != 0 {
		goto E
	}
	F = 1
F:
	e = F
	goto d
c:
	return 0
E:
	F = -1
	goto F
D:
	bi = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))))
	bj = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	d = (bi*1000000 + bj) * base.I64_extend_i32_s(e)
	goto a
C:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	bh = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	d = (base.I64_extend_i32_u(a4*100+a5)*1000000 + bh) * base.I64_extend_i32_s(e)
	goto a
B:
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))))
	bg = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	d = ((be*10000+base.I64_extend_i32_u(a3*100)+bf)*1000000 + bg) * base.I64_extend_i32_s(e)
	goto a
A:
	ba = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))))
	bb = j(*U(p.Add(a, v(u(c))+16)))
	af = 1000000
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	bc = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))))
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	d = ((ba*10000+bb*af+base.I64_extend_i32_u(a2*100)+bc)*af + bd) * base.I64_extend_i32_s(e)
	goto a
s:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	d = base.I64_extend_i32_s(a1 * e)
	goto a
r:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	d = base.I64_extend_i32_s(a0 * e)
	goto a
z:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	d = base.I64_extend_i32_s((aY*100 + aZ) * e)
	goto a
q:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	d = base.I64_extend_i32_s(aX * e)
	goto a
y:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aV = *I(p.Add(a, v(u(c))+20))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	d = base.I64_extend_i32_s((aU*100 + aV*10000 + aW) * e)
	goto a
x:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	d = base.I64_extend_i32_s((aS*100 + aT) * e)
	goto a
p:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = base.I64_extend_i32_s(aR * e)
	goto a
w:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aP = *I(p.Add(a, v(u(c))+20))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	d = (a9*1000000 + base.I64_extend_i32_u(aO*100+aP*10000+aQ)) * base.I64_extend_i32_s(e)
	goto a
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aM = *I(p.Add(a, v(u(c))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	d = base.I64_extend_i32_s((aL*100 + aM*10000 + aN) * e)
	goto a
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = base.I64_extend_i32_s((aJ*100 + aK) * e)
	goto a
o:
	a8 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))))
	d = a8
	goto a
n:
	h = c + 8
	at = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 1608, 4)))
	H = 7
	J = 2
	k = 4
	t = G&H ^ G<<(uint(J)%32)&k ^ k
	w = c + k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ax = Fn65681(m, l, av, aw)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l
	f = l + -1
	ay = base.I32_div_s(f, k)
	az = base.I32_div_s(f, i(100))
	K = 3
	aA = base.I32_div_s(az*K+K, i(-4))
	q = 1
	x = l*365 + ay + aA + q
	n = base.I32_rem_s(x-t&q+6, H)
	y = t & k
	L = t & J
	aB = *I(p.Add(a, v(u(h))+4))
	if aB != q {
		goto e
	}
	aC = *I(p.Add(a, v(u(h))+8))
	if u(7-n) < u(aC) {
		goto e
	}
	if L != 0 {
		goto G
	}
	N = 0
	if y != 0 {
		goto H
	}
	O = base.B2i32(u(n) < 4)
I:
	if O != 1 {
		ad = N
		goto f
	}
G:
	*I(p.Add(a, u(w))) = f
	if f&3 == 0 {
		goto J
	}
	r = 365
g:
	aF = base.I32_rem_u_s(n-r+371, i(7))
	R = 1
	g = f
	S = x - r
	o = aF
K:
	T = o - S
	if y != 0 {
		goto L
	}
	V = base.B2i32(u(o) < 4)
M:
	if V != 0 {
		goto N
	}
	W = T + -7
O:
	X = W + ax
	if R == 0 {
		goto b
	}
	if u(X) < 364 {
		goto b
	}
	if g&3 == 0 {
		goto P
	}
	z = 365
h:
	aa = base.I32_rem_u_s((z+o)&65535, i(7))
	if y != 0 {
		goto Q
	}
	ab = base.B2i32(u(aa) < 4)
R:
	if ab != 1 {
		goto b
	}
	ac = 1
	*I(p.Add(a, u(w))) = g + ac
	ae = ac
S:
	d = base.I64_extend_i32_u(ae)
	goto a
m:
	a7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))))
	d = a7
	goto a
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	as = base.I32_div_u_s(ar+2, i(3))
	d = base.I64_extend_i32_u(as)
	goto a
t:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = base.I64_extend_i32_u(ap*100 + aq)
	goto a
k:
	a6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	d = a6
	goto a
f:
	ae = ad
	goto S
e:
	R = i(u(L) >> (uint(q) % 32))
	g = l
	S = x
	o = n
	goto K
H:
	O = base.B2i32(n == N)
	goto I
J:
	aD = base.I32_rem_u_s(f, i(100))
	if aD != 0 {
		r = 366
		goto g
	}
	aE = base.I32_rem_u_s(f, i(400))
	if aE != 0 {
		goto T
	}
	P = 366
U:
	if f != 0 {
		goto V
	}
	Q = 365
W:
	r = Q
	goto g
T:
	P = 365
	goto U
V:
	Q = P
	goto W
L:
	V = base.B2i32(o == 0)
	goto M
N:
	W = T
	goto O
b:
	aI = base.I32_div_u_s(X, i(7))
	ad = aI + 1
	goto f
P:
	aG = base.I32_rem_u_s(g, i(100))
	if aG != 0 {
		z = 366
		goto h
	}
	aH = base.I32_rem_u_s(g, i(400))
	if aH != 0 {
		goto X
	}
	Y = 366
Y:
	if g != 0 {
		goto Z
	}
	Z = 365
aa:
	z = Z
	goto h
X:
	Y = 365
	goto Y
Z:
	Z = Y
	goto aa
Q:
	ab = base.B2i32(aa == 0)
	goto R
}
func Fn12415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, F, c, h, G, H, e, K, k, l, L, N, f, O, n, o i
	var P, Q, g, R, q, r, S, T, s, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, t, ae, af, ag, ah, w, ai, aj, ak, x, al, am, an i
	var y, ao, ap, aq, z, ar, as, at, A, au, av, C, aw, ax, D, ay i
	var az, E, aA i
	var aB, aC, aD, aE j
	_, _, _ = V, X, Z
	d = 0
	F = m.G0
	c = F - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(d)
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	e = m.T0[H].(func(*base.Module, i, i) i)(m, h, c+60)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	k = 0
	*B(p.Add(a, v(u(c))+56)) = b(k)
	*I(p.Add(a, v(u(c))+52)) = k
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	f = m.T0[N].(func(*base.Module, i, i) i)(m, l, c+40)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	n = 0
	*B(p.Add(a, v(u(c))+36)) = b(n)
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+28)) = 15060140
	*J(p.Add(a, v(u(c))+20)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 144, 4)))
	g = m.T0[Q].(func(*base.Module, i, i) i)(m, o, c+20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	q = 0
	*B(p.Add(a, v(u(c))+16)) = b(q)
	*I(p.Add(a, v(u(c))+12)) = q
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*J(p.Add(a, u(c))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 144, 4)))
	s = m.T0[T].(func(*base.Module, i, i) i)(m, r, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	V = Fn11009(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn11009(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn11009(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	if s != 0 {
		goto f
	}
	t = 0
g:
	ae = Fn51990(m, ab+1328, l0, e, f, g, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto h
	}
b:
	as = 1
	*B(p.Add(a, u(l2))) = b(as)
h:
	at = i(*B(p.Add(a, v(u(c))+16)))
	if at != 1 {
		goto i
	}
	A = 0
	*I(p.Add(a, v(u(c))+12)) = A
	*B(p.Add(a, v(u(c))+16)) = b(A)
	au = *I(p.Add(a, u(c)))
	Fn9058(m, au)
	a = m.M
i:
	av = i(*B(p.Add(a, v(u(c))+36)))
	if av != 1 {
		goto j
	}
	C = 0
	*I(p.Add(a, v(u(c))+32)) = C
	*B(p.Add(a, v(u(c))+36)) = b(C)
	aw = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aw)
	a = m.M
j:
	ax = i(*B(p.Add(a, v(u(c))+56)))
	if ax != 1 {
		goto k
	}
	D = 0
	*I(p.Add(a, v(u(c))+52)) = D
	*B(p.Add(a, v(u(c))+56)) = b(D)
	ay = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, ay)
	a = m.M
k:
	az = i(*B(p.Add(a, v(u(c))+76)))
	if az != 1 {
		goto l
	}
	E = 0
	*I(p.Add(a, v(u(c))+72)) = E
	*B(p.Add(a, v(u(c))+76)) = b(E)
	aA = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aA)
	a = m.M
l:
	m.G0 = c + 80
	return
c:
	ap = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aq != 1 {
		goto m
	}
	z = 0
	*I(p.Add(a, v(u(c))+72)) = z
	*B(p.Add(a, v(u(c))+76)) = b(z)
	ar = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, ar)
	a = m.M
m:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return
d:
	am = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if an != 1 {
		goto n
	}
	y = 0
	*I(p.Add(a, v(u(c))+52)) = y
	*B(p.Add(a, v(u(c))+56)) = b(y)
	ao = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, ao)
	a = m.M
	*J(p.Add(a, v(u(c))+40)) = 0
n:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto c
e:
	aj = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if ak != 1 {
		goto o
	}
	x = 0
	*I(p.Add(a, v(u(c))+32)) = x
	*B(p.Add(a, v(u(c))+36)) = b(x)
	al = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, al)
	a = m.M
	*J(p.Add(a, v(u(c))+20)) = 0
o:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto d
a:
	ag = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ah != 1 {
		goto p
	}
	w = 0
	*I(p.Add(a, v(u(c))+12)) = w
	*B(p.Add(a, v(u(c))+16)) = b(w)
	ai = *I(p.Add(a, u(c)))
	Fn9058(m, ai)
	a = m.M
	*J(p.Add(a, u(c))) = 0
p:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto e
f:
	ac = Fn11009(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = ac
	goto g
}
func Fn13214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, c, e, N, O, P, Q, s, l, R, S, T, U, V, t, W i
	var X, n, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai, aj, ak i
	var al, am, x, y, an, ao, g, ap, h, aq, ar, k, as, z, A, o i
	var at, C, au, E, av, F, aw, G, ax, ay, q, r, az, H, aA, K i
	var aB, f i
	var aC, aD, aE j
	var aF d
	_ = ac
	L = m.G0
	c = L - 112
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 244, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto d
	}
	s = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = s
	*I(p.Add(a, v(u(l0))+240)) = 6
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	f = 0
a:
	m.G0 = c + 112
	return f
d:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(l)
	R = *I(p.Add(a, u(e)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 84, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	switch T {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	case 4:
		goto h
	}
	A = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = A
	*I(p.Add(a, v(u(l0))+240)) = 6
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	f = l
	goto a
b:
	return 0
i:
	E = *I(p.Add(a, v(u(l0))+28))
	av = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, v(u(l0))+32))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))))
	if aw != 1 {
		q = F
		goto j
	}
	G = 0
	*I(p.Add(a, v(u(l0))+128)) = G
	*B(p.Add(a, v(u(l0))+132)) = b(G)
	ax = *I(p.Add(a, v(u(l0))+116))
	Fn9058(m, ax)
	a = m.M
	ay = *I(p.Add(a, v(u(l0))+32))
	q = ay
j:
	*I(p.Add(a, v(u(l0))+128)) = E
	*I(p.Add(a, v(u(l0))+116)) = av
	r = 0
	*B(p.Add(a, v(u(l0))+132)) = b(r)
	*I(p.Add(a, v(u(l0))+120)) = E
	*I(p.Add(a, v(u(l0))+124)) = F
	*I(p.Add(a, v(u(l0))+48)) = 4
	*I(p.Add(a, v(u(l0))+44)) = q
	az = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if az&4096 != 0 {
		goto k
	}
	H = 3
l:
	*I(p.Add(a, v(u(l0))+52)) = H
	aA = i(*B(p.Add(a, v(u(c))+28)))
	if aA != 1 {
		f = r
		goto a
	}
	K = 0
	*I(p.Add(a, v(u(c))+24)) = K
	*B(p.Add(a, v(u(c))+28)) = b(K)
	aB = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aB)
	a = m.M
	f = r
	goto a
m:
	f = 1
	goto a
n:
	o = 1
	at = i(*B(p.Add(a, v(u(c))+28)))
	if at != o {
		f = o
		goto a
	}
	C = 0
	*I(p.Add(a, v(u(c))+24)) = C
	*B(p.Add(a, v(u(c))+28)) = b(C)
	au = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, au)
	a = m.M
	f = o
	goto a
h:
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = y
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(y)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	an = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 152, 4)))
	g = m.T0[ao].(func(*base.Module, i, i) i)(m, e, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if g == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 246
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 7
	h = l0 + 136
	if h == g {
		goto o
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aE
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = aq
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(ar)
	k = 20
p:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4))) = as
	z = k + 4
	if z != 56 {
		k = z
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = l0 + 156
o:
	f = 0
	goto a
g:
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	aD = m.T0[al].(func(*base.Module, i) j)(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 2
	x = 0
	*B(p.Add(a, v(u(l0))+244)) = b(x)
	*I(p.Add(a, v(u(l0))+240)) = 8
	*J(p.Add(a, v(u(l0))+192)) = aD
	f = x
	goto a
f:
	ah = *I(p.Add(a, u(e)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 128, 4)))
	aF = m.T0[ai].(func(*base.Module, i) d)(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 3
	*I(p.Add(a, v(u(l0))+240)) = 5
	*D(p.Add(a, v(u(l0))+192)) = aF
	f = l
	goto a
e:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(V)
	t = 80
	*I(p.Add(a, v(u(c))+24)) = t
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = t
	*I(p.Add(a, v(u(c))+12)) = c + 32
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	n = m.T0[X].(func(*base.Module, i, i) i)(m, e, c+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if n == 0 {
		goto n
	}
	Z = Fn11009(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ac = Fn13195(m, l0, Z, ab)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto i
	}
c:
	ae = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if af != 1 {
		goto q
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	ag = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ag)
	a = m.M
q:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
k:
	H = 1
	goto l
}
func Fn15681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, d, g, aq, c, N, ar, h, as, O, P, q, r, at, z, w i
	var Q, au, A, C, av, D, R, aw, T, ax, U, ay, V, W, s, e i
	var az, E, X, Y, Z, t, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aa, ab, aK, ac, ad, ae, aL, aM, n, af, aN, aO, aP, aQ, k, aR i
	var l, x, ag, ah, G, o, aS, ai, y, aj, aT, H, K, aU, L, ak i
	var aV, al, am i
	var aW, aX, aY j
	var an, ao f
	ap = m.G0
	d = ap - 16
	m.G0 = d
	g = Fn12247(m, l1, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto k
	}
	s = 0
b:
	e = Fn9012(m, 24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	E = 0
	*I(p.Add(a, u(e))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(E)
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+4)) = e
	X = 8
	Y = e + X
	Z = d + X
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if aA < E {
		goto l
	}
	aW = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aW
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = aB
m:
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = aa
	an = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ab = 1
	*B(p.Add(a, v(u(d))+12)) = b(ab)
	aK = *I(p.Add(a, v(u(l1))+12))
	ao = base.F32_convert_i32_u(aK + ab)
	if c == aa {
		goto n
	}
	if base.F32_lt(base.F32_mul(an, base.F32_convert_i32_u(c)), ao) == 0 {
		l = c
		x = s
		goto c
	}
n:
	ac = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ad = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ao, an)))
	if u(ad) < u(ac) {
		goto o
	}
	ae = ad
p:
	Fn15691(m, l1, ae)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto q
	}
	k = *I(p.Add(a, v(u(l1))+4))
	if k&(k+-1) != 0 {
		goto r
	}
	l = k
	x = (k + -1) & g
c:
	ag = *I(p.Add(a, u(l1)))
	ah = ag + x<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if G != 0 {
		goto s
	}
	o = *I(p.Add(a, v(u(d))+4))
	aS = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = aS
	*I(p.Add(a, v(u(l1))+8)) = o
	*I(p.Add(a, u(ah))) = l1 + 8
	ai = *I(p.Add(a, u(o)))
	if ai == 0 {
		L = o
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = l + -1
	if l&aj != 0 {
		goto t
	}
	H = y & aj
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+H<<2)), 0, 4))) = o
	L = o
d:
	ak = 1
	aV = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aV + ak
	al = ak
	am = L
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(al)
	*I(p.Add(a, u(l0))) = am
	m.G0 = d + 16
	return
a:
	return
k:
	N = base.I32_popcnt(c)
	if 1 < u(N) {
		goto v
	}
	h = (c + -1) & g
f:
	as = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(as+h<<2)), 0, 4)))
	if O == 0 {
		s = h
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if P == 0 {
		s = h
		goto b
	}
	q = P
w:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == g {
		goto x
	}
	if 1 < u(N) {
		goto y
	}
	z = r & (c + -1)
g:
	if z != h {
		s = h
		goto b
	}
z:
	W = *I(p.Add(a, u(q)))
	if W != 0 {
		q = W
		goto w
	}
	s = h
	goto b
v:
	if u(g) < u(c) {
		h = g
		goto f
	}
	ar = base.I32_rem_u_s(g, c)
	h = ar
	goto f
x:
	w = q + 8
	Q = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if A < Q {
		goto A
	}
	C = A
B:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if D < 0 {
		goto C
	}
	R = D
D:
	if C != R {
		V = Q
		goto E
	}
	aw = *I(p.Add(a, u(w)))
	if A < 0 {
		goto F
	}
	T = w
G:
	ax = *I(p.Add(a, u(l2)))
	if D < 0 {
		goto H
	}
	U = l2
I:
	ay = Fn9463(m, T, U, C)
	a = m.M
	V = base.B2i32(ay == 0)
E:
	if V == 0 {
		goto z
	}
	al = 0
	am = q
	goto u
y:
	if u(r) < u(c) {
		z = r
		goto g
	}
	at = base.I32_rem_u_s(r, c)
	z = at
	goto g
A:
	C = au
	goto B
C:
	R = av
	goto D
F:
	T = aw
	goto G
H:
	U = ax
	goto I
l:
	aC = *I(p.Add(a, u(t)))
	aD = *I(p.Add(a, v(u(t))+4))
	Fn7948(m, Y, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto m
	}
	aF = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 1))))
	if aG != 1 {
		goto J
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < aH {
		goto h
	}
	aI = *I(p.Add(a, v(u(e))+8))
	aJ = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
h:
	Fn9018(m, e, 24)
	a = m.M
K:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
J:
	if e == 0 {
		goto K
	}
	goto h
q:
	aM = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	af = 0
	*I(p.Add(a, v(u(d))+4)) = af
	if n == af {
		goto i
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 1))))
	if aN != 1 {
		goto L
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	if -1 < aO {
		goto j
	}
	aP = *I(p.Add(a, v(u(n))+8))
	aQ = *I(p.Add(a, v(u(n))+16))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
j:
	Fn9018(m, n, 24)
	a = m.M
i:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
o:
	ae = ac
	goto p
L:
	if n == 0 {
		goto i
	}
	goto j
r:
	if !(u(k) <= u(g)) {
		l = k
		x = g
		goto c
	}
	aR = base.I32_rem_u_s(g, k)
	l = k
	x = aR
	goto c
s:
	K = *I(p.Add(a, v(u(d))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aU
	*I(p.Add(a, u(G))) = K
	L = K
	goto d
t:
	if u(y) < u(l) {
		H = y
		goto e
	}
	aT = base.I32_rem_u_s(y, l)
	H = aT
	goto e
}
func Fn15682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, d, g, ao, c, L, ap, h, aq, N, O, q, r, ar, y, t i
	var P, as, z, A, at, C, Q, au, R, av, T, aw, U, V, s, e i
	var ax, D, W, X, Y, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var Z, aJ, aa, ab, ac, aK, aL, n, ad, aM, aN, aO, aP, k, aQ, l i
	var w, ae, af, E, o, aR, ag, x, ah, aS, G, H, aT, K, ai, aU i
	var aj, ak i
	var aV, aW, aX j
	var al, am f
	an = m.G0
	d = an - 16
	m.G0 = d
	g = Fn12247(m, l1, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto k
	}
	s = 0
b:
	e = Fn9012(m, 24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	D = 0
	*I(p.Add(a, u(e))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(D)
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+4)) = e
	W = 8
	X = e + W
	Y = d + W
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if ay < D {
		goto l
	}
	aV = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = aV
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = az
m:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = aI
	al = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Z = 1
	*B(p.Add(a, v(u(d))+12)) = b(Z)
	aJ = *I(p.Add(a, v(u(l1))+12))
	am = base.F32_convert_i32_u(aJ + Z)
	if c == 0 {
		goto n
	}
	if base.F32_lt(base.F32_mul(al, base.F32_convert_i32_u(c)), am) == 0 {
		l = c
		w = s
		goto c
	}
n:
	aa = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ab = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(am, al)))
	if u(ab) < u(aa) {
		goto o
	}
	ac = ab
p:
	Fn15691(m, l1, ac)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto q
	}
	k = *I(p.Add(a, v(u(l1))+4))
	if k&(k+-1) != 0 {
		goto r
	}
	l = k
	w = (k + -1) & g
c:
	ae = *I(p.Add(a, u(l1)))
	af = ae + w<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if E != 0 {
		goto s
	}
	o = *I(p.Add(a, v(u(d))+4))
	aR = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = aR
	*I(p.Add(a, v(u(l1))+8)) = o
	*I(p.Add(a, u(af))) = l1 + 8
	ag = *I(p.Add(a, u(o)))
	if ag == 0 {
		K = o
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = l + -1
	if l&ah != 0 {
		goto t
	}
	G = x & ah
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+G<<2)), 0, 4))) = o
	K = o
d:
	ai = 1
	aU = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aU + ai
	aj = ai
	ak = K
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aj)
	*I(p.Add(a, u(l0))) = ak
	m.G0 = d + 16
	return
a:
	return
k:
	L = base.I32_popcnt(c)
	if 1 < u(L) {
		goto v
	}
	h = (c + -1) & g
f:
	aq = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aq+h<<2)), 0, 4)))
	if N == 0 {
		s = h
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		s = h
		goto b
	}
	q = O
w:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == g {
		goto x
	}
	if 1 < u(L) {
		goto y
	}
	y = r & (c + -1)
g:
	if y != h {
		s = h
		goto b
	}
z:
	V = *I(p.Add(a, u(q)))
	if V != 0 {
		q = V
		goto w
	}
	s = h
	goto b
v:
	if u(g) < u(c) {
		h = g
		goto f
	}
	ap = base.I32_rem_u_s(g, c)
	h = ap
	goto f
x:
	t = q + 8
	P = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if z < P {
		goto A
	}
	A = z
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if C < 0 {
		goto C
	}
	Q = C
D:
	if A != Q {
		U = P
		goto E
	}
	au = *I(p.Add(a, u(t)))
	if z < 0 {
		goto F
	}
	R = t
G:
	av = *I(p.Add(a, u(l2)))
	if C < 0 {
		goto H
	}
	T = l2
I:
	aw = Fn9463(m, R, T, A)
	a = m.M
	U = base.B2i32(aw == 0)
E:
	if U == 0 {
		goto z
	}
	aj = 0
	ak = q
	goto u
y:
	if u(r) < u(c) {
		y = r
		goto g
	}
	ar = base.I32_rem_u_s(r, c)
	y = ar
	goto g
A:
	A = as
	goto B
C:
	Q = at
	goto D
F:
	R = au
	goto G
H:
	T = av
	goto I
l:
	aA = *I(p.Add(a, u(l3)))
	aB = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, X, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		goto m
	}
	aD = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if aE != 1 {
		goto J
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < aF {
		goto h
	}
	aG = *I(p.Add(a, v(u(e))+8))
	aH = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
h:
	Fn9018(m, e, 24)
	a = m.M
K:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
J:
	if e == 0 {
		goto K
	}
	goto h
q:
	aL = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ad = 0
	*I(p.Add(a, v(u(d))+4)) = ad
	if n == ad {
		goto i
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if aM != 1 {
		goto L
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	if -1 < aN {
		goto j
	}
	aO = *I(p.Add(a, v(u(n))+8))
	aP = *I(p.Add(a, v(u(n))+16))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
j:
	Fn9018(m, n, 24)
	a = m.M
i:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
o:
	ac = aa
	goto p
L:
	if n == 0 {
		goto i
	}
	goto j
r:
	if !(u(k) <= u(g)) {
		l = k
		w = g
		goto c
	}
	aQ = base.I32_rem_u_s(g, k)
	l = k
	w = aQ
	goto c
s:
	H = *I(p.Add(a, v(u(d))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aT
	*I(p.Add(a, u(E))) = H
	K = H
	goto d
t:
	if u(x) < u(l) {
		G = x
		goto e
	}
	aS = base.I32_rem_u_s(x, l)
	G = aS
	goto e
}
func Fn15692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, d, g, ao, c, L, ap, h, aq, N, O, q, r, ar, y, t i
	var P, as, z, A, at, C, Q, au, R, av, T, aw, U, V, s, e i
	var ax, D, W, X, Y, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var Z, aJ, aa, ab, ac, aK, aL, n, ad, aM, aN, aO, aP, k, aQ, l i
	var w, ae, af, E, o, aR, ag, x, ah, aS, G, H, aT, K, ai, aU i
	var aj, ak i
	var aV, aW, aX j
	var al, am f
	an = m.G0
	d = an - 16
	m.G0 = d
	g = Fn12247(m, l1, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto k
	}
	s = 0
b:
	e = Fn9012(m, 24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	D = 0
	*I(p.Add(a, u(e))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(D)
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+4)) = e
	W = 8
	X = e + W
	Y = d + W
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if ay < D {
		goto l
	}
	aV = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = aV
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = az
m:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = aI
	al = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Z = 1
	*B(p.Add(a, v(u(d))+12)) = b(Z)
	aJ = *I(p.Add(a, v(u(l1))+12))
	am = base.F32_convert_i32_u(aJ + Z)
	if c == 0 {
		goto n
	}
	if base.F32_lt(base.F32_mul(al, base.F32_convert_i32_u(c)), am) == 0 {
		l = c
		w = s
		goto c
	}
n:
	aa = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ab = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(am, al)))
	if u(ab) < u(aa) {
		goto o
	}
	ac = ab
p:
	Fn15691(m, l1, ac)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto q
	}
	k = *I(p.Add(a, v(u(l1))+4))
	if k&(k+-1) != 0 {
		goto r
	}
	l = k
	w = (k + -1) & g
c:
	ae = *I(p.Add(a, u(l1)))
	af = ae + w<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if E != 0 {
		goto s
	}
	o = *I(p.Add(a, v(u(d))+4))
	aR = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = aR
	*I(p.Add(a, v(u(l1))+8)) = o
	*I(p.Add(a, u(af))) = l1 + 8
	ag = *I(p.Add(a, u(o)))
	if ag == 0 {
		K = o
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = l + -1
	if l&ah != 0 {
		goto t
	}
	G = x & ah
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+G<<2)), 0, 4))) = o
	K = o
d:
	ai = 1
	aU = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aU + ai
	aj = ai
	ak = K
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aj)
	*I(p.Add(a, u(l0))) = ak
	m.G0 = d + 16
	return
a:
	return
k:
	L = base.I32_popcnt(c)
	if 1 < u(L) {
		goto v
	}
	h = (c + -1) & g
f:
	aq = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aq+h<<2)), 0, 4)))
	if N == 0 {
		s = h
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		s = h
		goto b
	}
	q = O
w:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == g {
		goto x
	}
	if 1 < u(L) {
		goto y
	}
	y = r & (c + -1)
g:
	if y != h {
		s = h
		goto b
	}
z:
	V = *I(p.Add(a, u(q)))
	if V != 0 {
		q = V
		goto w
	}
	s = h
	goto b
v:
	if u(g) < u(c) {
		h = g
		goto f
	}
	ap = base.I32_rem_u_s(g, c)
	h = ap
	goto f
x:
	t = q + 8
	P = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if z < P {
		goto A
	}
	A = z
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if C < 0 {
		goto C
	}
	Q = C
D:
	if A != Q {
		U = P
		goto E
	}
	au = *I(p.Add(a, u(t)))
	if z < 0 {
		goto F
	}
	R = t
G:
	av = *I(p.Add(a, u(l2)))
	if C < 0 {
		goto H
	}
	T = l2
I:
	aw = Fn9463(m, R, T, A)
	a = m.M
	U = base.B2i32(aw == 0)
E:
	if U == 0 {
		goto z
	}
	aj = 0
	ak = q
	goto u
y:
	if u(r) < u(c) {
		y = r
		goto g
	}
	ar = base.I32_rem_u_s(r, c)
	y = ar
	goto g
A:
	A = as
	goto B
C:
	Q = at
	goto D
F:
	R = au
	goto G
H:
	T = av
	goto I
l:
	aA = *I(p.Add(a, u(l3)))
	aB = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, X, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		goto m
	}
	aD = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if aE != 1 {
		goto J
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < aF {
		goto h
	}
	aG = *I(p.Add(a, v(u(e))+8))
	aH = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
h:
	Fn9018(m, e, 24)
	a = m.M
K:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
J:
	if e == 0 {
		goto K
	}
	goto h
q:
	aL = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ad = 0
	*I(p.Add(a, v(u(d))+4)) = ad
	if n == ad {
		goto i
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if aM != 1 {
		goto L
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	if -1 < aN {
		goto j
	}
	aO = *I(p.Add(a, v(u(n))+8))
	aP = *I(p.Add(a, v(u(n))+16))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
j:
	Fn9018(m, n, 24)
	a = m.M
i:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
o:
	ac = aa
	goto p
L:
	if n == 0 {
		goto i
	}
	goto j
r:
	if !(u(k) <= u(g)) {
		l = k
		w = g
		goto c
	}
	aQ = base.I32_rem_u_s(g, k)
	l = k
	w = aQ
	goto c
s:
	H = *I(p.Add(a, v(u(d))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aT
	*I(p.Add(a, u(E))) = H
	K = H
	goto d
t:
	if u(x) < u(l) {
		G = x
		goto e
	}
	aS = base.I32_rem_u_s(x, l)
	G = aS
	goto e
}
func Fn16145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, aa, c, y, ab, ac, ad, ae, af, ag, ah, ai, z, A, aj, C i
	var ak, o, g, D, al, E, am, q, h, F, an, G, ao, H, r, j i
	var J, ap, s, f, K, aq, L, e, N, ar, t, O, as, k, w, P i
	var Q, l, R, at, au, S, av, T, aw, U, V, W, X, n, ax, ay i
	var az, Y, Z, d i
	x = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = y
	*I(p.Add(a, v(u(c))+24)) = l0
	*B(p.Add(a, v(u(c))+20)) = b(y)
	*I(p.Add(a, v(u(c))+16)) = 9969820
	if l2 == x {
		z = x
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7300, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8500, 4)))
	ad = Fn15090(m, l0, ab, ac, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		d = -1
		goto b
	}
	af = 0
	*B(p.Add(a, v(u(c))+12)) = b(af)
	*I(p.Add(a, v(u(c))+4)) = l0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9700, 4)))
	*I(p.Add(a, v(u(c))+8)) = ag
	ah = Fn15233(m, l3, l3+8, c+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = ah
m:
	A = Fn16237(m, l0, l1, 0, l2, l3, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if A < 0 {
		goto c
	}
	C = Fn16147(m, 0, l2, l3, l4, l5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if A != 0 {
		goto n
	}
	if C < 1 {
		goto o
	}
n:
	o = 1
	if l2 != 0 {
		g = o
		goto d
	}
	if l4 != 0 {
		g = o
		goto d
	}
	d = o
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	d = -1
	goto b
d:
	D = Fn16237(m, l0, l1, 1, l2, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D < 0 {
		goto c
	}
	E = Fn16147(m, 1, l2, l3, l4, l5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	if base.B2i32(D == 0)&base.B2i32(E < 1) != 0 {
		goto j
	}
	q = 1
	if l2 != 0 {
		h = q
		goto e
	}
	if l4 != 0 {
		h = q
		goto e
	}
	d = q
	goto b
o:
	if C < 0 {
		goto c
	}
	g = z
	goto d
e:
	F = Fn16237(m, l0, l1, 4, l2, l3, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if F < 0 {
		goto c
	}
	G = Fn16147(m, 3, l2, l3, l4, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	H = base.B2i32(F == 0)
	if h != 0 {
		goto k
	}
	if H&base.B2i32(G < 1) != 0 {
		goto k
	}
	r = 1
	if l2 != 0 {
		j = r
		goto f
	}
	if l4 != 0 {
		j = r
		goto f
	}
	d = r
	goto b
j:
	if E < 0 {
		goto c
	}
	h = g
	goto e
f:
	J = Fn16147(m, 4, l2, l3, l4, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
	if H&base.B2i32(J < 1) != 0 {
		goto l
	}
	s = 1
	if l2 != 0 {
		f = s
		goto g
	}
	if l4 != 0 {
		f = s
		goto g
	}
	d = s
	goto b
k:
	if G < 0 {
		goto c
	}
	j = h
	goto f
g:
	K = Fn16237(m, l0, l1, 2, l2, l3, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if K < 0 {
		goto c
	}
	if f == 0 {
		goto p
	}
	e = f
h:
	N = Fn16237(m, l0, l1, 3, l2, l3, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if N < 0 {
		d = -1
		goto b
	}
	t = -1
	O = Fn16147(m, 2, l2, l3, l4, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if -1 < O {
		goto q
	}
	k = t
r:
	if e != 0 {
		goto s
	}
	w = 1
t:
	if e != 0 {
		goto u
	}
	P = w
v:
	if O < 1 {
		goto w
	}
	Q = P
x:
	if N != 0 {
		goto y
	}
	l = Q
z:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6100, 4)))
	if R != 0 {
		goto A
	}
	n = l
i:
	ax = Fn16148(m, l0, l1, l2, l3, l4, c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, v(u(c))+4)))
	if az != 0 {
		goto B
	}
	Y = n
C:
	if ax != 0 {
		goto D
	}
	Z = Y
E:
	d = Z
	goto b
l:
	if J < 0 {
		goto c
	}
	f = j
	goto g
p:
	if K == 0 {
		e = f
		goto h
	}
	L = 1
	if l2 != 0 {
		e = L
		goto h
	}
	if l4 == 0 {
		d = 1
		goto b
	}
	e = L
	goto h
q:
	k = e
	goto r
s:
	w = k
	goto t
u:
	P = k
	goto v
w:
	Q = k
	goto x
y:
	l = w
	goto z
A:
	at = Fn28112(m, c+16, l0, R, 9975128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		d = t
		goto b
	}
	S = Fn16237(m, l0, l1, 5, l2, l3, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if S < 0 {
		d = t
		goto b
	}
	T = Fn16147(m, 5, l2, l3, l4, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = 1
	if S != 0 {
		n = U
		goto i
	}
	V = 0
	if base.B2i32(V < T)&base.B2i32(l == V) != 0 {
		n = U
		goto i
	}
	W = -1
	if W < T {
		goto F
	}
	X = W
G:
	n = X
	goto i
F:
	X = l
	goto G
B:
	Y = 1
	goto C
D:
	Z = -1
	goto E
}
func Fn16236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, b, c, l, E, X, Y, Z, aa, ab, ac, ad, ae, af, F, ag i
	var ah, ai, G, aj, ak, al, H, am, d, an, ao, n, K, ap, o, L i
	var e, N, q, aq, ar, as, O, f, at, r, s, au, av, t, P, g i
	var Q, w, R, x, aw, y, z, ax, A, C, ay, az, S, aA, aB, aC i
	var T, aD, aE, aF, U, aG, aH, aI, aJ, aK, aL, aM, h, V, D i
	var aN, aO, aP j
	_, _, _ = aG, aJ, aL
	W = m.G0
	b = W - 48
	m.G0 = b
	if l0 != 0 {
		goto h
	}
	D = 0
d:
	m.G0 = b + 48
	return D & 1
h:
	c = l0
	l = 0
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if E == 0 {
		h = l
		goto b
	}
	X = *I(p.Add(a, v(u(c))+12))
	Y = *I(p.Add(a, v(u(c))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 224, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, X, Y, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		h = l
		goto b
	}
	if l1 == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(c))+100))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	if F != 0 {
		goto k
	}
	H = 842672
l:
	aN = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = aN
	*I(p.Add(a, u(b))) = H
	Fn52178(m, 1726, 0, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 1
	goto d
m:
	D = h
	goto d
b:
	V = *I(p.Add(a, u(c)))
	if V != 0 {
		c = V
		l = h
		goto i
	}
	goto m
a:
	return 0
j:
	d = Fn9626(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	K = Fn64572(m, ao, 65536, n, n)
	a = m.M
	if K == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 2
n:
	ap = *I(p.Add(a, u(d)))
	o = 0
	L = Fn64572(m, ap, 2, o, o)
	a = m.M
	if L == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 10929
o:
	e = 0
p:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 1))))
	if N == 47 {
		goto e
	}
	if N == 92 {
		goto e
	}
	e = e + -1
	goto p
k:
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	ai = *I(p.Add(a, k[1]))
	if ai < ag {
		goto q
	}
	G = 17821000
r:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G+aj<<2)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	H = al
	goto l
q:
	G = ah
	goto r
e:
	q = 0
	if e != -11 {
		f = q
		goto c
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 1))))
	if aq != 112 {
		f = q
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 1))))
	if ar != 108 {
		f = q
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 1))))
	if as == 95 {
		goto s
	}
	O = 0
t:
	f = O
c:
	if f == 0 {
		goto f
	}
	at = *I(p.Add(a, u(d)))
	r = 0
	s = Fn64572(m, at, 512, r, r)
	a = m.M
	if s == r {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	au = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = au
f:
	av = *I(p.Add(a, u(d)))
	t = 0
	P = Fn64572(m, av, 128, t, t)
	a = m.M
	if P == t {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 2618
u:
	g = 39
v:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 1))))
	if Q == 47 {
		goto g
	}
	if Q == 92 {
		goto g
	}
	w = -1
	R = g + w
	if R != w {
		g = R
		goto v
	}
	x = w
w:
	aw = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, aw, 64, y, y)
	a = m.M
	if z == y {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 38 - x
	*I(p.Add(a, u(z))) = x + 515100
x:
	ax = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, ax, 256, A, A)
	a = m.M
	if C == A {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 31
	*I(p.Add(a, u(C))) = 414459
y:
	ay = *I(p.Add(a, v(u(c))+100))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	if S != 0 {
		goto z
	}
	U = 842672
A:
	aO = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = aO
	*I(p.Add(a, v(u(b))+16)) = U
	aG = Fn9627(m, d, 10929, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto B
	}
	aL = Fn9629(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = 1
	goto b
s:
	O = 305676
	goto t
B:
	aI = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = Fn9629(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	x = g
	goto w
z:
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	aC = *I(p.Add(a, k[1]))
	if aC < aA {
		goto C
	}
	T = 17821000
D:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(T+aD<<2)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	U = aF
	goto A
C:
	T = aB
	goto D
}
func Fn17004(m *base.Module, l0 int32) {
	a := m.M
	var C, c, D, E, n, k, d, F, G, H, o, K, L, N, q, r i
	var O, P, Q, R, g, S, s, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, t, ae, e, af, ag, ah, ai, w, aj, ak, al, am, f, x i
	var y, z, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var h, l, aB, aC, aD, aE, aF, aG, A, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP j
	_, _ = U, al
	C = m.G0
	c = C - 32
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if D == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	E = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1028, 4)))
	d = Fn9012(m, 48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	base.MemoryFill(m, d+4, i(0), i(40))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	*I(p.Add(a, v(u(k))+184)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = G
	*I(p.Add(a, v(u(c))+24)) = d
	H = i(*B(p.Add(a, v(u(l0))+216)))
	if H != 1 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+212))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = n
	K = Fn43026(m, c+4, o, c+28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+28))
	if K|base.B2i32(N == 0) == 1 {
		goto h
	}
e:
	q = 0
	r = *I(p.Add(a, v(u(l0))+220))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		e = q
		goto c
	}
	g = Fn30440(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		e = q
		goto c
	}
	s = 0
	*B(p.Add(a, v(u(c))+20)) = b(s)
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*J(p.Add(a, v(u(c))+4)) = 0
	T = *I(p.Add(a, v(u(c))+28))
	U = Fn36558(m, T, g, c+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+112))
	X = *I(p.Add(a, v(u(c))+4))
	Y = *I(p.Add(a, v(u(c))+8))
	Z = *I(p.Add(a, v(u(c))+12))
	aa = Fn10995(m, W, X, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	if aa != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+112))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if l == 0 {
		goto i
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	aD = aB & (aC ^ -1)
	*B(p.Add(a, u(l))) = b(aD)
d:
	aG = i(*B(p.Add(a, v(u(c))+20)))
	if aG != 1 {
		goto j
	}
	A = 0
	*I(p.Add(a, v(u(c))+16)) = A
	*B(p.Add(a, v(u(c))+20)) = b(A)
	aH = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aH)
	a = m.M
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
k:
	aL = Fn46843(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9018(m, aL, 48)
	a = m.M
l:
	m.G0 = c + 32
	return
m:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn17000(m, c+24, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
a:
	return
h:
	av = i(*B(p.Add(a, v(u(l0))+216)))
	if av != 0 {
		goto n
	}
	Fn10997(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto m
g:
	w = *I(p.Add(a, v(u(l0))+112))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 136, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+112))
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if y == x {
		goto o
	}
	z = y + x
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	ap = an | ao
	*B(p.Add(a, u(z))) = b(ap)
p:
	goto l
c:
	af = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
q:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
f:
	ac = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if ad != 1 {
		goto r
	}
	t = 0
	*I(p.Add(a, v(u(c))+16)) = t
	*B(p.Add(a, v(u(c))+20)) = b(t)
	ae = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, ae)
	a = m.M
r:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	e = g
	goto c
o:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aq != 1 {
		goto s
	}
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ar)
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = au
s:
	goto p
n:
	ax = *I(p.Add(a, v(u(l0))+212))
	*I(p.Add(a, u(c))) = ax
	Fn52178(m, 3548, 0, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto k
i:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aE != 1 {
		goto d
	}
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(aF)
	goto d
}
func Fn17766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, c, L, e, j, w, d, N, k, O, x, P, Q, l, R, S i
	var y, T, n, U, z, V, A, W, C, o, X, D, Y, g, Z, q i
	var aa, ab, ac, ad, ae, f, af, ag, E, F, r, h, G, ah, H, s i
	var t, ai, J, aj, ak, al, b i
	K = m.G0
	c = K - 16
	m.G0 = c
	if l1 == l2 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = L & 1008
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch j + -42 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if j == 63 {
		goto n
	}
	if j != 123 {
		goto j
	}
	w = l1 + 1
	d = Fn17776(m, l0, w, l2, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != w {
		goto o
	}
d:
	Fn17779(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return b
j:
	b = l1
	goto b
o:
	if d == l2 {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C == 44 {
		goto p
	}
	if C != 125 {
		goto d
	}
	o = d + 1
	if e != 512 {
		goto e
	}
	if o == l2 {
		goto e
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if X != 63 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, D, D, l3, l4, l5, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = d + 2
	goto b
n:
	n = l1 + 1
	if e != 512 {
		goto f
	}
	if n == l2 {
		goto f
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if U != 63 {
		goto f
	}
	z = 0
	Fn17777(m, l0, z, 1, l3, l4, l5, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = l1 + 2
	goto b
m:
	l = l1 + 1
	if e != 512 {
		goto g
	}
	if l == l2 {
		goto g
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if R != 63 {
		goto g
	}
	Fn17777(m, l0, 1, -1, l3, l4, l5, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = l1 + 2
	goto b
l:
	k = l1 + 1
	if e != 512 {
		goto h
	}
	if k == l2 {
		goto h
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if O != 63 {
		goto h
	}
	x = 0
	Fn17777(m, l0, x, -1, l3, l4, l5, x)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		b = l1 + 2
		goto b
	}
a:
	return 0
h:
	Fn17777(m, l0, 0, -1, l3, l4, l5, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = k
	goto b
g:
	y = 1
	Fn17777(m, l0, y, -1, l3, l4, l5, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = l
	goto b
f:
	A = 1
	Fn17777(m, l0, 0, A, l3, l4, l5, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = n
	goto b
c:
	Fn17778(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, J, J, l3, l4, l5, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = o
	goto b
p:
	g = d + 1
	if g == l2 {
		goto d
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Z != 125 {
		goto q
	}
	q = d + 2
	if e != 512 {
		goto i
	}
	if q == l2 {
		goto i
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aa != 63 {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, ab, -1, l3, l4, l5, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = d + 3
	goto b
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = -1
	f = Fn17776(m, l0, g, l2, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == g {
		goto c
	}
	if f == l2 {
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ag != 125 {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if E < F {
		goto d
	}
	r = 1
	h = f + r
	if e != 512 {
		s = h
		t = r
		goto k
	}
	if h == l2 {
		s = h
		t = r
		goto k
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	ah = base.B2i32(G != 63)
	if G != 63 {
		goto r
	}
	H = f + 2
s:
	s = H
	t = ah
k:
	Fn17777(m, l0, F, E, l3, l4, l5, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = s
	goto b
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, ad, -1, l3, l4, l5, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = q
	goto b
r:
	H = h
	goto s
}
func Fn17947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, am, an, D, ao, ap, E, c, d, l, aq i
	var ar, F, as, f, at, G, n, au, av, o, q, aw, ax, ay, e, az i
	var aA, aB, K, L, aC, aD, aE, N, O, aF, aG, aH, r, P, Q, s i
	var R, S, T, aI, U, V, aJ, g, aK, W, t, aL, aM, w, aN, x i
	var X, Y, Z, aO, aP, aQ, aa, ab, aR, aS, ac, y, ad, ae i
	var af, z, aT, A, aU, aV, aW, ag, aX, C j
	_, _, _, _ = al, ao, aD, aF
	ah = m.G0
	b = ah - 128
	m.G0 = b
	ai = base.AtomicLoad32_8u(m, i(0), i(17825808))
	if ai&1 != 0 {
		goto e
	}
	aj = Fn8947(m, 17825808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	al = 0
	af = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825800, 8))) = af
	*J(p.Add(a, k[6])) = af
	*J(p.Add(a, k[7])) = 2
	am = 1029
	*H(p.Add(a, k[8])) = h(am)
	*I(p.Add(a, k[9])) = 10040629
	Fn8949(m, 17825808)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = D
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = D
	*I(p.Add(a, v(u(b))+116)) = l5
	ao = Fn17602(m, b+88, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = l2
	d = E
	l = E
i:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d == l+aq*24 {
		goto j
	}
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	switch ar&7 + -3 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
c:
	if l4 == 0 {
		goto m
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = base.I32_div_s(d-aR, i(24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aS
m:
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = C
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = ac
	*I(p.Add(a, v(u(l0))+28)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = C
n:
	y = b + 88
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if ad == 0 {
		goto o
	}
	Fn9058(m, ad)
	a = m.M
	*I(p.Add(a, v(u(y))+8)) = 0
o:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	if ae == 0 {
		goto p
	}
	Fn9018(m, ae, 1)
	a = m.M
p:
	m.G0 = b + 128
	return
a:
	return
f:
	c = aa
	d = d + 24
	l = ab
	goto i
q:
	Z = *I(p.Add(a, v(u(b))+12))
	aO = *I(p.Add(a, v(u(c))+16))
	aP = *I(p.Add(a, u(c)))
	if Z == aO+aP*48 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(l1))+12))
	aa = Z + 24
	ab = aQ
	goto f
b:
	aN = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = b + 88
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if X == 0 {
		goto r
	}
	Fn9058(m, X)
	a = m.M
	*I(p.Add(a, v(u(x))+8)) = 0
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if Y == 0 {
		goto s
	}
	Fn9018(m, Y, 1)
	a = m.M
s:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ag
	*J(p.Add(a, v(u(b))+48)) = aW
	aI = 1029
	*H(p.Add(a, v(u(b))+70)) = h(aI)
	if T != 0 {
		goto t
	}
	U = 10036784
u:
	*I(p.Add(a, v(u(b))+64)) = U
	V = *I(p.Add(a, v(u(c))+16))
	aJ = *I(p.Add(a, u(c)))
	if aJ == 0 {
		w = V
		goto g
	}
	g = V
v:
	aK = Fn17640(m, b+48, g)
	a = m.M
	if aK != 0 {
		w = g
		goto g
	}
	W = 48
	t = g + W
	aL = *I(p.Add(a, v(u(c))+16))
	aM = *I(p.Add(a, u(c)))
	if t != aL+aM*W {
		g = t
		goto v
	}
	w = t
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = w
	goto q
w:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if N == 0 {
		goto x
	}
	Fn9058(m, N)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
x:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if O == 0 {
		goto y
	}
	Fn9018(m, O, 1)
	a = m.M
y:
	aF = Fn17602(m, b+88, b+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto z
	}
	s = b + 48
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if R == 0 {
		goto A
	}
	Fn9058(m, R)
	a = m.M
	*I(p.Add(a, v(u(s))+8)) = 0
A:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	if S == 0 {
		goto B
	}
	Fn9018(m, S, 1)
	a = m.M
B:
	goto d
j:
	base.MemoryFill(m, l0, i(0), i(36))
	aD = Fn17602(m, l0, b+88)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto n
l:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if A == -1 {
		goto c
	}
	aU = *J(p.Add(a, u(c)))
	if v(aU) <= v(A) {
		goto c
	}
	aC = *I(p.Add(a, v(u(c))+16))
	aa = aC + base.I32_wrap_i64(A)*24
	ab = l
	goto f
k:
	F = *I(p.Add(a, v(u(c))+16))
	as = *I(p.Add(a, u(c)))
	if as == 0 {
		o = F
		goto h
	}
	f = F
C:
	at = Fn17640(m, 17825784, f)
	a = m.M
	if at != 0 {
		o = f
		goto h
	}
	G = 48
	n = f + G
	au = *I(p.Add(a, v(u(c))+16))
	av = *I(p.Add(a, u(c)))
	if n != au+av*G {
		f = n
		goto C
	}
	o = n
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = o
	q = *I(p.Add(a, v(u(b))+84))
	aw = *I(p.Add(a, v(u(c))+16))
	ax = *I(p.Add(a, u(c)))
	if q == aw+ax*48 {
		goto d
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 47, 1))))
	if ay&4 == 0 {
		goto d
	}
	e = Fn17655(m, b+12, q+24, l5)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Fn17656(m, b+48, e, b+88, l5)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto w
	}
	aB = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if K == 0 {
		goto D
	}
	Fn9058(m, K)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
D:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if L == 0 {
		goto E
	}
	Fn9018(m, L, 1)
	a = m.M
E:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto b
z:
	aH = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = b + 48
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if P == 0 {
		goto F
	}
	Fn9058(m, P)
	a = m.M
	*I(p.Add(a, v(u(r))+8)) = 0
F:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if Q == 0 {
		goto G
	}
	Fn9018(m, Q, 1)
	a = m.M
G:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto b
t:
	U = T
	goto u
}
func Fn19180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, D, h, e, l, E, F, n, o, G, H, q, K, L, N i
	var O, P, Q, R, T, r, s, V, W, X, Y, f, Z, aa, ab, ac i
	var ad, ae, af, t, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var g, as, at, w, d, au, av, aw, ax, ay, x, az, aA, aB, aC, aD i
	var aE, aF, aG, y, aH, aI, aJ, aK, aL, aM, aN, aO, z, aP, aQ, aR i
	var aS, A i
	var aT, aU, aV, aW, aX j
	_, _, _, _ = R, ai, al, ao
	C = m.G0
	c = C - 48
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	A = l0 + i(k[10])
	e = l0 + 6936
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if E == 0 {
		goto h
	}
	Fn20658(m, c+32, e, 1, 0, 128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = o
	*J(p.Add(a, v(u(c))+16)) = 0
	if n == o {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if G == 0 {
		goto d
	}
	Fn20658(m, c+16, e, 1, 262463, 128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto i
	}
	P = i(*B(p.Add(a, v(u(c))+16)))
	if P&1 == 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(l1))+12))
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u(Q)), 372, 4))))
	R = Fn20667(m, c+16, 1499119, aT)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
i:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = r
	*J(p.Add(a, u(c))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if s == r {
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if V == 0 {
		goto j
	}
	Fn20658(m, c, e, 0, 123816, 128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	X = Fn27409(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	if X != 0 {
		d = 1
		goto b
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 26, 1))) = b(f)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 644, 4))) = f
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	if ac != 0 {
		d = f
		goto b
	}
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	t = m.T0[af].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	g = 1
	if t == g {
		d = g
		goto b
	}
	as = *I(p.Add(a, v(u(l0))+v(k[11])))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 72, 4)))
	if at == 3 {
		d = g
		goto b
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(t == w))
	d = w
b:
	au = i(*B(p.Add(a, u(c))))
	if au&1 == 0 {
		goto k
	}
	av = *I(p.Add(a, v(u(c))+4))
	aw = *I(p.Add(a, v(u(c))+8))
	ax = i(*B(p.Add(a, v(u(c))+2)))
	ay = i(*B(p.Add(a, v(u(c))+1)))
	if ay != 0 {
		goto l
	}
	x = 2
m:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 10214465, 1))))
	Fn20663(m, av, aw, ax, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto n
	}
k:
	aC = i(*B(p.Add(a, v(u(c))+16)))
	if aC&1 == 0 {
		goto o
	}
	aD = *I(p.Add(a, v(u(c))+20))
	aE = *I(p.Add(a, v(u(c))+24))
	aF = i(*B(p.Add(a, v(u(c))+18)))
	aG = i(*B(p.Add(a, v(u(c))+17)))
	if aG != 0 {
		goto p
	}
	y = 2
q:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 10214465, 1))))
	Fn20663(m, aD, aE, aF, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto r
	}
o:
	aK = i(*B(p.Add(a, v(u(c))+32)))
	if aK&1 == 0 {
		goto s
	}
	aL = *I(p.Add(a, v(u(c))+36))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aN = i(*B(p.Add(a, v(u(c))+34)))
	aO = i(*B(p.Add(a, v(u(c))+33)))
	if aO != 0 {
		goto t
	}
	z = 2
u:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 10214465, 1))))
	Fn20663(m, aL, aM, aN, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto v
	}
s:
	aS = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 76, 4))) = h
	m.G0 = c + 48
	return d
c:
	aq = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 76, 4))) = h
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
g:
	return 0
e:
	an = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn10058(m, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	goto d
a:
	ak = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn10058(m, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto e
f:
	ah = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn10058(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	x = 3
	goto m
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = 3
	goto q
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = 3
	goto u
}
func Fn20683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, c, Y, Z, aa, A, ab, n, C, D, ac, o, E, g, F i
	var q, k, ad, ae, af, G, l, r, ag, K, ah, ai, aj, ak, s, d i
	var al, am, L, N, O, t, an, ao, ap, aq, ar, as, at, P, au, w i
	var Q, R, av, aw, ax, ay, S, T, f, az, x, U, e, aA, aB, aC i
	var aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, z, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var V, a0, a1 j
	_, _, _ = am, az, aE
	W = l2
	X = m.G0
	c = X - 80
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 280, 4)))
	A = Y + aa
	*I(p.Add(a, v(u(l0))+336)) = A
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1688, 1))))
	if ab != 1 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+336)) = A + 1
e:
	n = c + 12
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = V
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = C
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(C)
	*J(p.Add(a, v(u(c))+4)) = V
	*I(p.Add(a, u(c))) = l1
	D = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 364, 4)))
	if ac != 0 {
		goto f
	}
	o = 0
	S = o
	T = o
	f = o
g:
	az = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	x = n
i:
	if f < 0 {
		goto j
	}
	U = f
k:
	e = x
l:
	if e != x+U<<3 {
		goto m
	}
	aA = i(*B(p.Add(a, v(u(c))+76)))
	if aA == 0 {
		goto n
	}
	aB = *I(p.Add(a, v(u(l0))+336))
	aC = *I(p.Add(a, u(l1)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 356, 4)))
	*I(p.Add(a, v(u(l0))+336)) = aB + aD
n:
	*B(p.Add(a, v(u(c))+77)) = b(W)
	aE = Fn14412(m, l0, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(c))+8))
	if -1 < aG {
		goto o
	}
	aH = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aH)
	a = m.M
o:
	m.G0 = c + 80
	return
f:
	E = 0
	g = E
	F = D
	q = E
	k = l1
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 348, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+i(u(g)>>3))), 0, 1))))
	if i(u(ae)>>(uint(g&7)%32))&1 == 0 {
		w = F
		Q = k
		goto q
	}
	af = *I(p.Add(a, v(u(k))+48))
	G = *I(p.Add(a, v(u(c))+16))
	l = *I(p.Add(a, v(u(c))+8))
	if l < 0 {
		goto r
	}
	r = l
s:
	ag = *I(p.Add(a, v(u(c))+20))
	if -1 < l {
		goto t
	}
	K = ag
u:
	if r != K {
		s = G
		d = l
		goto v
	}
	ah = Fn14414(m, c+4, r<<1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto w
	}
	aj = *I(p.Add(a, v(u(c))+16))
	ak = *I(p.Add(a, v(u(c))+8))
	s = aj
	d = ak
v:
	al = *I(p.Add(a, v(u(c))+12))
	am = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	L = n
y:
	if d < 0 {
		goto z
	}
	N = d
A:
	O = L + N<<3
	if d < 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+8)) = d + 1
C:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(af+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = t
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 172, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = ap
w:
	P = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	w = au
	Q = P
q:
	R = g + 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 364, 4)))
	if u(R) < u(av) {
		g = R
		F = w
		q = q + 4
		k = Q
		goto p
	}
	aw = *I(p.Add(a, v(u(c))+16))
	ax = *I(p.Add(a, v(u(c))+12))
	ay = *I(p.Add(a, v(u(c))+8))
	S = ax
	T = aw
	f = ay
	goto g
b:
	ar = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < as {
		goto D
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9058(m, at)
	a = m.M
D:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
E:
	return
r:
	r = G
	goto s
t:
	K = 8
	goto u
x:
	L = al
	goto y
z:
	N = s
	goto A
B:
	*I(p.Add(a, v(u(c))+16)) = s + 1
	goto C
h:
	x = S
	goto i
j:
	U = T
	goto k
c:
	if aS != 16 {
		goto d
	}
	aX = *I(p.Add(a, u(e)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 152, 4)))
	if aY == 0 {
		goto d
	}
	aZ = 1
	*B(p.Add(a, v(u(c))+76)) = b(aZ)
d:
	e = e + 8
	goto l
a:
	aU = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < aV {
		goto F
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9058(m, aW)
	a = m.M
F:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto E
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 1))))
	if aI&16 != 0 {
		goto G
	}
	aJ = *I(p.Add(a, u(y)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 376, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto H
	}
G:
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 1))) = b(aN)
H:
	z = *I(p.Add(a, u(e)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 1))))
	if aO&1 != 0 {
		goto I
	}
	aP = 1
	*B(p.Add(a, v(u(c))+76)) = b(aP)
I:
	aQ = *I(p.Add(a, u(z)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 168, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, Q, e, R, S, T, U, V, t, k, l, W, X, n, Y, h i
	var o, Z, q, w, r, aa, j, f, x, ab, ac, ad, ae, af, ag, y i
	var ah, z, A, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, C, D, aI i
	var aJ, aK, aL, aM, s, E, F, G, aN, aO, aP, aQ, K, L, N, g i
	var aR, aS, aT, O, aU, P, c i
	d = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	switch l2 + -22 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	switch l2 + -2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		c = d
	}
a:
	m.G0 = e + 16
	return c
b:
	O = 0
	Fn52178(m, 1835, O, O)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(P)
	c = P
	goto a
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	g = Fn9478(m, N)
	a = m.M
	if 192 < u(g) {
		goto b
	}
	aR = *I(p.Add(a, v(u(l0))+56))
	if u(aR) <= u(g) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = g
	*I(p.Add(a, u(l1))) = N
	aS = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = aS + g + 1
	aT = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = aT - g
	c = d
	goto a
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = C
	D = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(e))+8)) = D
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 80, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, l0, 134217728)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK == 0 {
		goto p
	}
	aM = *I(p.Add(a, v(u(l0))+12))
	s = 0
	E = 8
	F = 12
	G = 1
	aN = Fn22364(m, aM, s, l1+E, s, l1+F, s, e+F, e+E, G, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if aN != 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(e))+8))
	aQ = *I(p.Add(a, v(u(e))+12))
	K = aQ
	L = aP
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = L
	*I(p.Add(a, u(l1))) = K
	c = d
	goto a
j:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(aF) < 4 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aH
	c = d
	goto a
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(aC) < 4 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aE
	c = d
	goto a
f:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aA
	aB = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = aB
	c = d
	goto a
h:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(at) < 6 {
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = av
	aw = *I(p.Add(a, v(u(l0))+60))
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = ax
	ay = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = ay + 6
	az = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = az + -6
	c = d
	goto a
l:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(ao) < 8 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aq
	ar = *I(p.Add(a, v(u(l0))+60))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = as
	c = d
	goto a
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(t) < 9 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = k + 9
	*I(p.Add(a, v(u(e))+8)) = t + -9
	X = *I(p.Add(a, v(u(l0))+12))
	n = X + 3304
	Y = m.G0
	h = Y - 16
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if o == 0 {
		goto r
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 556, 4)))
	if l == Z {
		f = o
		goto d
	}
r:
	q = 0
	w = Fn24148(m, n, h+12)
	a = m.M
	if w == q {
		j = q
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if r == 0 {
		j = q
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 596, 4)))
	if aa != 0 {
		f = 0
		goto d
	}
	j = r
e:
	*I(p.Add(a, v(u(n))+72)) = j
	f = j
d:
	m.G0 = h + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = 0
	if f == 0 {
		c = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if x != 0 {
		y = x
		goto s
	}
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, l0, 134217728)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == 0 {
		c = d
		goto a
	}
	af = i(*B(p.Add(a, v(u(l1))+4)))
	if af&8 == 0 {
		c = d
		goto a
	}
	ag = *I(p.Add(a, v(u(f))+36))
	y = ag
s:
	ah = *I(p.Add(a, v(u(l0))+12))
	z = 8
	A = 12
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, l0, 134217728)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = Fn22364(m, ah, y, l1+z, l1+16, l1+A, f, e+A, e+z, ak, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am == 0 {
		c = 0
		goto a
	}
	goto b
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if u(T) < 2 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = V
	c = d
	goto a
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = R
	S = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = S
	c = d
	goto a
c:
	return 0
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = 0
	K = C
	L = D
	goto q
}
func Fn22472(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, ai, G, l, J, c, s, K, b, aj, ak, al, am, an, ao i
	var ap, L, aq, ar, N, O, as, P, at, au, av, n, Q, R, aw, t i
	var ax, S, T, U, V, W, o, q, X, ay, az, aA, h, aB, aC, y i
	var Y, aD, z, aE, Z, aF, aG, w, aH, aI, aJ, aK, aL, aM, aN, aO i
	var x, aa, e, aP, ab, aQ, aR, aS, A, aT, aU, aV, ac, ad, k, f i
	var g, ae, af, ag, aW, C, r, D, aX, ah, aY, aZ, d i
	E = m.G0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if ai != 0 {
		goto i
	}
	d = 120
a:
	m.G0 = E
	return d
i:
	G = *I(p.Add(a, v(u(F))+4))
	l = E
	J = G
	c = 0
	s = G
	K = 120
j:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if s == J {
		goto e
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if aj&2 != 0 {
		goto e
	}
	ak = *I(p.Add(a, v(u(l0))+40))
	al = *I(p.Add(a, v(u(b))+4))
	am = *I(p.Add(a, v(u(l0))+44))
	an = Fn16217(m, ak, al, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if K != 0 {
		goto e
	}
	ap = i(*B(p.Add(a, v(u(l0))+48)))
	if ap != 0 {
		goto k
	}
	L = -1
l:
	if an == L {
		ad = c
		goto f
	}
e:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if aq&1 == 0 {
		goto m
	}
	ar = i(*B(p.Add(a, v(u(l0))+48)))
	if ar != 0 {
		goto n
	}
	N = 6
o:
	O = -1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	o = i(j(O<<(uint(as)%32)) ^ j(O))
	q = N
d:
	X = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 56, 4)))
	aA = *I(p.Add(a, v(u(l0))+20))
	h = Fn14719(m, ay, az, aA, o, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if h == 0 {
		goto p
	}
	if h == 137 {
		goto q
	}
	if h != 120 {
		C = c
		r = h
		goto g
	}
q:
	aC = i(*B(p.Add(a, v(u(b))+12)))
	if aC&96 != 0 {
		k = l
		f = c
		g = h
		goto b
	}
	C = c
	r = h
g:
	if C&1 != 0 {
		goto r
	}
	d = r
	goto a
s:
	C = f
	r = g
	goto g
b:
	ae = s + 4
	af = *I(p.Add(a, v(u(l0))+140))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if ae != ag+aW<<2 {
		l = k
		J = ag
		c = f
		s = ae
		K = g
		goto j
	}
	goto s
f:
	k = l
	f = ad
	g = 0
	goto b
c:
	return 0
k:
	L = 1
	goto l
m:
	P = i(*H(p.Add(a, v(u(b))+8)))
	if P == 0 {
		goto t
	}
	at = *I(p.Add(a, v(u(l0))+20))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	av = *I(p.Add(a, u(b)))
	base.MemoryCopy(m, at+au, av, P)
t:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))))
	Q = 1
	R = n & Q
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	t = i(j(i(2)<<(uint(aw)%32)) + j(i(-1)))
	ax = i(*B(p.Add(a, v(u(l0))+48)))
	if ax != Q {
		goto u
	}
	if R == 0 {
		goto v
	}
	o = t
	q = 0
	goto d
n:
	N = 0
	goto o
u:
	if R == 0 {
		goto w
	}
	o = t
	q = 6
	goto d
v:
	if n&4 != 0 {
		goto x
	}
	S = 1
y:
	if n&96 != 0 {
		goto z
	}
	T = S
A:
	o = t
	q = T
	goto d
x:
	S = 3
	goto y
z:
	T = 0
	goto A
w:
	U = 4
	if n&U != 0 {
		goto B
	}
	V = 7
C:
	if n&32 != 0 {
		goto D
	}
	W = V
E:
	o = t
	q = W
	goto d
B:
	V = U
	goto C
D:
	W = 0
	goto E
p:
	y = 0
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))))
	if Y&32 != 0 {
		d = y
		goto a
	}
	if Y&64 == 0 {
		goto h
	}
	aD = i(*B(p.Add(a, v(u(l0))+48)))
	if aD&1 == 0 {
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 368, 4)))
	if Z == 0 {
		goto F
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	aG = *I(p.Add(a, v(u(z))+56))
	base.MemoryCopy(m, aF, aG, Z)
F:
	ad = 1
	goto f
h:
	w = 120
	aH = *I(p.Add(a, v(u(l0))+16))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 52, 4)))
	aJ = *I(p.Add(a, v(u(l0))+20))
	aK = *I(p.Add(a, v(u(l0))+148))
	aL = Fn16217(m, aI, aJ, aK, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if aL != 0 {
		k = l
		f = c
		g = w
		goto b
	}
	aN = i(*B(p.Add(a, v(u(b))+12)))
	if aN&2 != 0 {
		d = y
		goto a
	}
	aO = *I(p.Add(a, v(u(l0))+44))
	x = *I(p.Add(a, v(u(l0))+148))
	aa = aO + x
	e = l - (aa+15)&-16
	m.G0 = e
	if x == 0 {
		goto G
	}
	aP = *I(p.Add(a, v(u(l0))+20))
	base.MemoryCopy(m, e, aP, x)
G:
	ab = i(*H(p.Add(a, v(u(b))+10)))
	if ab == 0 {
		goto H
	}
	aQ = *I(p.Add(a, v(u(b))+4))
	base.MemoryCopy(m, e+x, aQ, ab)
H:
	aR = *I(p.Add(a, v(u(l0))+16))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 52, 4)))
	A = Fn16217(m, aS, e, aa, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if A != 0 {
		goto I
	}
	aU = i(*H(p.Add(a, v(u(b))+12)))
	if aU&8 != 0 {
		k = e
		f = c
		g = w
		goto b
	}
I:
	aV = i(*B(p.Add(a, v(u(l0))+48)))
	if aV != 1 {
		goto J
	}
	ac = 0
	if ac < A {
		k = e
		f = c
		g = w
		goto b
	}
	d = ac
	goto a
J:
	if -1 < A {
		d = y
		goto a
	}
	k = e
	f = c
	g = w
	goto b
r:
	if r == 0 {
		d = r
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 368, 4)))
	if ah == 0 {
		goto K
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 60, 4)))
	base.MemoryCopy(m, aY, aZ, ah)
K:
	d = 0
	goto a
}
func Fn22954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, n, A, C, D, E, F, G, H, c, K, L, N, O, P i
	var Q, R, o, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, e i
	var af, q, ag, ah, ai, aj, ak, al, r, s, t, am, an, ao, ap, aq i
	var ar, f, as, g, at, au, av, aw, w, h, ax, ay, az, aA, l, aB i
	var aC, aD, aE, aF, aG, aH, aI, d i
	var aJ, aK, x, y j
	_, _, _, _ = ah, an, ap, aq
	z = m.G0
	b = z - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if n == 0 {
		goto g
	}
	A = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		d = 1
		goto b
	}
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if D&-2 == 2 {
		goto h
	}
	E = *I(p.Add(a, v(u(l0))+28))
	if E&1023 != 1 {
		goto i
	}
h:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14776260, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, 14776260)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+112))
	if c == 0 {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
j:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 120, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	if Q == 0 {
		goto k
	}
	l = 1
f:
	if c == 0 {
		goto l
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	m.T0[aC].(func(*base.Module, i))(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
l:
	aF = *I(p.Add(a, k[12]))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	m.T0[aG].(func(*base.Module, i))(m, 14776260)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto n
	}
	d = l
b:
	m.G0 = b + 32
	return d
a:
	return 0
i:
	e = l1 + 3184
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if af&15 != 0 {
		goto o
	}
	q = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if ag == q {
		goto p
	}
o:
	ah = Fn9547(m, e, 0)
	a = m.M
p:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 116, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto q
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if r == 0 {
		goto r
	}
	s = 1
	t = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, l1, s)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9550(m, e)
	a = m.M
	ao = *I(p.Add(a, v(u(l2))+8))
	if ao == 1 {
		goto s
	}
	f = t
t:
	if f != 0 {
		d = f
		goto b
	}
	as = *I(p.Add(a, v(u(l0))+28))
	if as&8192 == 0 {
		goto d
	}
	d = f
	goto b
c:
	aa = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14776260, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	m.T0[ac].(func(*base.Module, i))(m, 14776260)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto u
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
e:
	V = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto v
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	m.T0[X].(func(*base.Module, i))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto c
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o == 0 {
		l = 0
		goto f
	}
	S = m.T0[o].(func(*base.Module, i, i, i) i)(m, l0, l1, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	l = S
	goto f
w:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9012, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	if at != 1 {
		goto x
	}
	x = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = x
	au = *I(p.Add(a, u(g)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 24, 4)))
	*J(p.Add(a, v(u(b))+8)) = x
	m.T0[av].(func(*base.Module, i, i, i))(m, g, l1, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
x:
	w = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9020, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if ax != 1 {
		d = w
		goto b
	}
	y = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	ay = *I(p.Add(a, u(h)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 24, 4)))
	*J(p.Add(a, u(b))) = y
	m.T0[az].(func(*base.Module, i, i, i))(m, h, l1, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = w
	goto b
s:
	if t != 0 {
		d = s
		goto b
	}
	goto d
r:
	aq = Fn9550(m, e)
	a = m.M
	ar = *I(p.Add(a, v(u(l2))+8))
	if ar == 1 {
		goto d
	}
	f = 0
	goto t
q:
	ap = Fn9550(m, e)
	a = m.M
	d = 1
	goto b
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23810(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, V, b, C, W, X, Y, Z, D, E, F, aa, ab, ac, ad, ae i
	var g, af, ag, ah, ai, aj, ak, al, c, am, an, h, G, ao, l, H i
	var d, K, n, ap, aq, ar, L, e, as, o, q, at, au, r, N, f i
	var O, s, P, t, av, w, x, aw, y, z, ax, ay, az, aA, aB, aC i
	var aD, Q, R, aE, aF, T, aG, aH, aI, aJ, U i
	var aK, aL j
	_, _, _, _, _ = X, ax, aA, aC, aG
	A = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	C = 1
	W = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, A, i(17902480), 1)), 255, base.Ui32(C)))
	if W&C == A {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	X = Fn7950(m, b, 1249054, 70)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(b))+4))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if D < 0 {
		goto g
	}
	E = D
h:
	F = Fn52206(m, E+1, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = F
	aE = *I(p.Add(a, u(b)))
	aF = i(*S(p.Add(a, v(u(b))+11)))
	if aF < 0 {
		goto i
	}
	T = b
j:
	aG = Fn9465(m, F, T)
	a = m.M
	aH = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aH {
		goto k
	}
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
k:
	U = 8
l:
	m.G0 = b + 16
	return U
f:
	g = Fn26321(m, 0, 14776684, 9)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn26325(m, 0, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Q = aj
n:
	R = 0
	base.AtomicStore32_8(m, R, i(17902480), R)
	U = Q
	goto l
c:
	ab = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ac {
		goto o
	}
	ad = *I(p.Add(a, u(b)))
	ae = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
a:
	return 0
g:
	E = Z
	goto h
m:
	c = Fn9626(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	G = Fn64572(m, an, 65536, h, h)
	a = m.M
	if G == h {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 1
p:
	ao = *I(p.Add(a, u(c)))
	l = 0
	H = Fn64572(m, ao, 2, l, l)
	a = m.M
	if H == l {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 10381
q:
	d = 45
r:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if K == 47 {
		goto s
	}
	if K != 92 {
		d = d + -1
		goto r
	}
s:
	n = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&138543104 == 0 {
		e = n
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if ap != 112 {
		e = n
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 1))))
	if aq != 108 {
		e = n
		goto b
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 1))))
	if ar == 95 {
		goto t
	}
	L = 0
u:
	e = L
b:
	if e == 0 {
		goto d
	}
	as = *I(p.Add(a, u(c)))
	o = 0
	q = Fn64572(m, as, 512, o, o)
	a = m.M
	if q == o {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = e
	at = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = at
d:
	au = *I(p.Add(a, u(c)))
	r = 0
	N = Fn64572(m, au, 128, r, r)
	a = m.M
	if N == r {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 237
v:
	f = 41
w:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 1))))
	if O == 47 {
		goto e
	}
	if O == 92 {
		goto e
	}
	s = -1
	P = f + s
	if P != s {
		f = P
		goto w
	}
	t = s
x:
	av = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, av, 64, w, w)
	a = m.M
	if x == w {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 40 - t
	*I(p.Add(a, u(x))) = t + 510950
y:
	aw = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aw, 256, y, y)
	a = m.M
	if z == y {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 22
	*I(p.Add(a, u(z))) = 248453
z:
	ax = Fn9627(m, c, 10381, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto A
	}
	aC = Fn9629(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = 1
	goto n
t:
	L = 305676
	goto u
A:
	az = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn9629(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
e:
	t = f
	goto x
i:
	T = aE
	goto j
}
func Fn23868(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, c, Z, z, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, A, ao, ap, C, aq, D, ar, E, as, F, at, au, av i
	var s, G, aw, ax, ay, t, K, az, aA, aB, aC, aD, aE, aF, aG, L i
	var d, aH, o, aI, aJ, f, g, N, q, aK, aL, w, r, O, x, aM i
	var P, aN, Q, R, aO, aP, T, l, aQ, y, aR, U, aS, n i
	var aT, aU, V, W, X j
	_ = aO
	Y = m.G0
	c = Y - 32
	m.G0 = c
	aT = *J(p.Add(a, base.MemoryEA(m, 0, 10281536, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = aT
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4260, 4)))
	e = Fn9646(m, c+12, 9359917)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 825, 1))))
	if ab&128 != 0 {
		goto f
	}
	Fn15659(m, c+10, z, 858861, 20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	ak = i(*B(p.Add(a, v(u(c))+10)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < al {
		goto h
	}
	am = *I(p.Add(a, u(e)))
	an = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
h:
	A = 1
	if ak&A != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 858852
	Fn52178(m, 1227, 0, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = A
b:
	m.G0 = c + 32
	return n
a:
	return 0
c:
	ap = *I(p.Add(a, v(u(l0))+4))
	C = Fn14657(m, ap, c+24, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 288, 4)))
	if ar != 0 {
		goto j
	}
	E = 0
	Fn52178(m, 3179, E, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	n = 1
	goto b
f:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ah {
		goto c
	}
	ai = *I(p.Add(a, u(e)))
	aj = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
	goto c
g:
	ad = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, u(e)))
	ag = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
i:
	U = 0
	Fn52178(m, 3182, U, U)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
j:
	F = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1500, 4)))
	au = Fn23148(m, F, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
	s = 1
	G = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1500, 4)))
	ax = Fn23878(m, G, s, s, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		n = s
		goto b
	}
	t = 1
	K = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1500, 4)))
	aA = Fn23878(m, K, 0, t, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		n = t
		goto b
	}
	aC = *I(p.Add(a, v(u(D))+288))
	aD = m.T0[aC].(func(*base.Module) i)(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		n = t
		goto b
	}
	aF = Fn23867(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto l
	}
	L = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8964, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if aH != 3 {
		f = d
		goto m
	}
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = V
	o = 0
	*B(p.Add(a, v(u(d))+76)) = b(o)
	*H(p.Add(a, v(u(d))+68)) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = o
	*I(p.Add(a, v(u(d))+600)) = o
	*I(p.Add(a, v(u(d))+588)) = o
	*I(p.Add(a, v(u(d))+72)) = o
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8964, 4)))
	f = aJ
m:
	g = 0
	*B(p.Add(a, v(u(L))+v(k[17]))) = b(g)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 1))) = b(g)
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = g
	*H(p.Add(a, v(u(f))+68)) = h(g)
	*I(p.Add(a, v(u(f))+600)) = g
	*I(p.Add(a, v(u(f))+588)) = g
	*I(p.Add(a, v(u(f))+72)) = g
	N = *I(p.Add(a, v(u(l0))+4))
	q = 3181
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1756, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 52, 4)))
	w = g
	r = -40
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[18]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[19]))), 0, 4)))
	if q < x {
		goto e
	}
	if O+x <= q {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	P = 2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+(q-x)<<(uint(P)%32)+w<<(uint(P)%32))), 0, 4)))
	R = aN
o:
	aO = Fn24115(m, N, q, g, 1, R, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
l:
	T = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 6056, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8964, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if 2 <= u(aQ+-3) {
		goto p
	}
	n = 0
	goto b
q:
	R = 433701
	goto o
e:
	Q = r + 4
	if Q != 0 {
		w = O + w
		r = Q
		goto n
	}
	goto q
p:
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 608, 8))) = X
	y = 0
	*I(p.Add(a, v(u(l))+588)) = y
	*B(p.Add(a, v(u(l))+76)) = b(y)
	*I(p.Add(a, v(u(l))+72)) = 1
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 628, 4)))
	*I(p.Add(a, v(u(l))+624)) = aR
	*J(p.Add(a, base.MemoryEA(m, v(u(l+616)), 0, 8))) = X
	n = y
	goto b
}
func Fn23912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aX, d, H, aY, K, am, aZ, an, a0, a1, a2, a3, ao, a4, L i
	var g, e, a5, ap, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, t, bg i
	var N, bh, O, bi, bj, f, l, c, bk, aq, P, Q, ar, R, S, as i
	var at, T, U, au, n, h, w, av, V, aw, ax, ay, az, W, x, aA i
	var q, X, y, Y, aB, aC, Z, aD, z, aa, bl, aE, bm, bn, r, aF i
	var A, bo, ab, ac, aG, aH, aI, bp, ad, C, aJ, aK, aL, ae, af, aM i
	var aN, aO, aP, aQ, aR, D, aS, ag, bq, br, bs, ah, aT, bt, aU, bu i
	var o, ai, E, bv, bw, bx, s, by, F, aj, bz, bA, bB, bC, ak, aV i
	var bD, aW, bE, al i
	var bF j
	_, _, _, _, _, _, _ = aZ, a1, bn, br, bt, bB, bD
	G = 0
	aX = m.G0
	d = aX - 1216
	m.G0 = d
	H = Fn12388(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1212, 4))) = G
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if aY == G {
		goto m
	}
	K = 18362016
	am = 0
n:
	aZ = Fn9546(m, K)
	a = m.M
	an = am + 1
	a0 = *I(p.Add(a, k[20]))
	if u(an) < u(a0) {
		K = K + 56
		am = an
		goto n
	}
m:
	a1 = Fn9546(m, 17903192)
	a = m.M
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 12, 4)))
	if ao == a2 {
		goto e
	}
	a4 = m.G1
	L = ao
	g = d + 1212
o:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 480, 1))))
	if a5 != 0 {
		D = g
		goto c
	}
	if l1 == 0 {
		goto p
	}
	ap = *I(p.Add(a, k[21]))
	a6 = *I(p.Add(a, v(u(e))+196))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 112, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 32, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i) i)(m, ap, l1, a6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	if a9 != 0 {
		D = g
		goto c
	}
p:
	if l2 == 0 {
		goto q
	}
	bb = *I(p.Add(a, v(u(e))+204))
	bc = *I(p.Add(a, v(u(e))+208))
	bd = Fn9478(m, l2)
	a = m.M
	be = Fn52146(m, bb, bc, l2, bd, 0, 92, 95, 37)
	a = m.M
	if be != 0 {
		D = g
		goto c
	}
q:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(a4+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	N = *I(p.Add(a, v(u(t))+4))
	bh = *I(p.Add(a, v(u(e))+192))
	O = (bh + 27) & -8
	if u(bg-N) < u(O) {
		goto r
	}
	*I(p.Add(a, v(u(t))+4)) = N + O
	f = N
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = f
	if f == 0 {
		goto e
	}
	l = f + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l
	c = *I(p.Add(a, v(u(e))+196))
	if (c^l)&3 == 0 {
		goto t
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = l
	X = c
	y = bk
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(y)
	if y&255 != 0 {
		goto u
	}
	aa = q
g:
	bl = *I(p.Add(a, u(g)))
	aE = aa + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4))) = aE
	bm = *I(p.Add(a, v(u(e))+204))
	bn = Fn9465(m, aE, bm)
	a = m.M
	r = *I(p.Add(a, u(g)))
	aF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = aF
	A = *I(p.Add(a, k[20]))
	if A == aF {
		goto h
	}
	bo = *I(p.Add(a, v(u(e))+108))
	ab = bo
	ac = 0
v:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aG == 0 {
		goto w
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if aH != 0 {
		goto x
	}
w:
	aI = ac + 1
	if A != aI {
		ab = ab + 4
		ac = aI
		goto v
	}
h:
	aR = 0
	*I(p.Add(a, u(r))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = aR
	D = r
c:
	aS = *I(p.Add(a, u(L)))
	if aS != 0 {
		L = aS
		g = D
		goto o
	}
	ag = *I(p.Add(a, v(u(d))+1212))
	bq = 0
	br = Fn9550(m, 17903192)
	a = m.M
	bs = *I(p.Add(a, k[20]))
	if bs == bq {
		goto y
	}
	ah = 18362016
	aT = 0
z:
	bt = Fn9550(m, ah)
	a = m.M
	aU = aT + 1
	bu = *I(p.Add(a, k[20]))
	if u(aU) < u(bu) {
		ah = ah + 56
		aT = aU
		goto z
	}
y:
	if ag != 0 {
		goto A
	}
	al = 0
i:
	m.G0 = d + 1216
	return al
e:
	bA = 0
	bB = Fn9550(m, 17903192)
	a = m.M
	bC = *I(p.Add(a, k[20]))
	if bC == bA {
		goto B
	}
	ak = 18362016
	aV = 0
C:
	bD = Fn9550(m, ak)
	a = m.M
	aW = aV + 1
	bE = *I(p.Add(a, k[20]))
	if u(aW) < u(bE) {
		ak = ak + 56
		aV = aW
		goto C
	}
B:
	al = G
	goto i
d:
	return 0
r:
	bi = Fn52150(m, t, O)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	f = bi
	goto s
b:
	aa = z
	goto g
t:
	if c&3 == 0 {
		n = l
		h = c
		goto a
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aq)
	if aq != 0 {
		goto D
	}
	aa = l
	goto g
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	av = -2139062144
	if (16843008-w|w)&av != av {
		q = n
		X = h
		y = w
		goto f
	}
	V = n
	aw = h
	ax = w
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = ax
	ay = 4
	az = V + ay
	W = aw + ay
	x = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aA = -2139062144
	if (16843008-x|x)&aA == aA {
		V = az
		aw = W
		ax = x
		goto E
	}
	q = az
	X = W
	y = x
	goto f
D:
	P = f + 21
	Q = c + 1
	if Q&3 == 0 {
		n = P
		h = Q
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(ar)
	if ar == 0 {
		z = P
		goto b
	}
	R = f + 22
	S = c + 2
	if S&3 == 0 {
		n = R
		h = S
		goto a
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(as)
	if as == 0 {
		z = R
		goto b
	}
	at = 3
	T = f + 23
	U = c + at
	if U&at == 0 {
		n = T
		h = U
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(au)
	if au == 0 {
		z = T
		goto b
	}
	n = f + 24
	h = c + 4
	goto a
u:
	Y = X + 1
	aB = q
F:
	aC = 1
	Z = aB + aC
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aD)
	if aD != 0 {
		Y = Y + aC
		aB = Z
		goto F
	}
	z = Z
	goto b
x:
	bp = *I(p.Add(a, v(u(e))+108))
	ad = 0
	C = ac
	aJ = aH
G:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	if aK != 0 {
		aP = C
		aQ = aK
		goto H
	}
	aL = C + 1
	if u(A) <= u(aL) {
		goto j
	}
	ae = bp + 4 + C<<2
	af = aL
I:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aM == 0 {
		goto k
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN == 0 {
		goto k
	}
	aP = af
	aQ = aN
H:
	ad = ad + 1
	C = aP
	aJ = aQ
	goto G
j:
	*I(p.Add(a, v(u(r))+12)) = ad + 1
	goto h
k:
	aO = af + 1
	if A != aO {
		ae = ae + 4
		af = aO
		goto I
	}
	goto j
A:
	o = ag
	ai = ag
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 452, 4))) = 0
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8)))
	*J(p.Add(a, v(u(H))+12)) = bF
	E = 1
	bv = Fn15133(m, l0, E, H, E, E, E)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	if bv != 0 {
		goto K
	}
	bx = *I(p.Add(a, u(o)))
	F = bx
	aj = o
l:
	if F != 0 {
		o = F
		ai = aj
		goto J
	}
	bz = *I(p.Add(a, v(u(d))+1212))
	al = bz
	goto i
K:
	s = *I(p.Add(a, u(o)))
	by = *I(p.Add(a, v(u(d))+1212))
	if o == by {
		*I(p.Add(a, v(u(d))+1212)) = s
		F = s
		aj = s
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = s
	F = s
	aj = ai
	goto l
}
func Fn25103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, ab, ac, r, ad, ae, af, s, ag, ah, ai, aj, ak, al, t i
	var w, am, an, ao, l, ap, d, aq, x, ar, as, at, y, z, au, av i
	var aw, ax, A, ay, az, C, D, aA, aB, E, aC, g, F, G, aD, aE i
	var K, aF, aG, aH, L, aI, aJ, aK, n, N, aL, O, aM, aN, aO, h i
	var P, o, q, aP, Q, aQ, aR, aS, aT, R, e, S, T, k, aU, aV i
	var U, V, aW, W, aX, aY, aZ, a0, a1, X, Y, f i
	var Z j
	_ = a0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if ab != 0 {
		f = 0
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 364, 4)))
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	s = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = i(u(r+31)>>3) & 536870908
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+24)) = c + 44
	ag = Fn52154(m, af, c+s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag == 0 {
		goto g
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	ak = Fn52159(m, ai, aj, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == 0 {
		goto h
	}
g:
	f = 1
b:
	m.G0 = c + 48
	return f
h:
	t = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(l0))+20)) = t
	w = 0
	am = i(*B(p.Add(a, v(u(l0))+16)))
	if am != 1 {
		f = w
		goto b
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 364, 4)))
	if ao == 0 {
		h = t
		goto i
	}
	l = 0
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ap+l<<2)), 0, 4)))
	aq = *I(p.Add(a, v(u(l0))+4))
	switch aq {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	O = l + 1
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 364, 4)))
	if u(O) < u(aN) {
		l = O
		goto j
	}
	aO = *I(p.Add(a, v(u(l0))+20))
	h = aO
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if u(o) <= u(P) {
		goto m
	}
	q = P
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aP != 0 {
		goto o
	}
	Q = q + 4
	if u(Q) < u(o) {
		q = Q
		goto n
	}
m:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aR = *I(p.Add(a, v(u(h))+8))
	if aQ&(aR^-1) == 0 {
		f = w
		goto b
	}
o:
	aS = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, v(u(l0))+8))
	R = 1
	e = aT
p:
	if e == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if S == T {
		goto d
	}
	k = S
q:
	aU = *I(p.Add(a, u(e)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	U = 2
	V = 6
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU+aV<<(uint(U)%32)+i(u(k)>>(uint(V)%32))&67108860)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aW+k&255<<(uint(U)%32))), 0, 4)))
	aX = *I(p.Add(a, v(u(l0))+20))
	Z = 4294967640
	*J(p.Add(a, v(u(c))+36)) = Z
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = Z
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, W, c+8, V, aX)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	X = k + 1
	if T != X {
		k = X
		goto q
	}
d:
	Y = 0
	if R&1 != 0 {
		R = Y
		e = aS
		goto p
	}
	f = Y
	goto b
c:
	return 0
e:
	if A&8 == 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l0))+20))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	C = i(*H(p.Add(a, v(u(d))+104)))
	D = az + i(u(C)>>3)
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aB = i(j(aA) | j(i(1)<<(uint(C&7)%32)))
	*B(p.Add(a, u(D))) = b(aB)
	E = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 364, 4)))
	if aC == 0 {
		goto a
	}
	g = 0
	F = E
r:
	G = i(1) << (uint(g&7) % 32)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	K = i(u(g) >> 3)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+K)), 0, 1))))
	if G&aF == 0 {
		n = F
		goto s
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	L = aH + K
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	aJ = i(j(aI) | j(G))
	*B(p.Add(a, u(L))) = b(aJ)
	aK = *I(p.Add(a, u(l1)))
	n = aK
s:
	N = g + 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 364, 4)))
	if u(N) < u(aL) {
		g = N
		F = n
		goto r
	}
	goto a
f:
	as = *I(p.Add(a, v(u(l0))+20))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	y = i(*H(p.Add(a, v(u(d))+104)))
	z = at + i(u(y)>>3)
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	av = i(j(au) | j(i(1)<<(uint(y&7)%32)))
	*B(p.Add(a, u(z))) = b(av)
	aw = *I(p.Add(a, v(u(l0))+4))
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, v(u(d))+107)))
	A = ax
	goto e
l:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 107, 1))))
	if ar&4 == 0 {
		goto a
	}
	goto f
k:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 107, 1))))
	if x&2 != 0 {
		goto f
	}
	A = x
	goto e
}
func Fn26582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, f, E, F, k, aL, aM, G, aN, g, c, H, aO, aP, d i
	var e, t, aQ, aR, aS, l, K, L, aT, N, O, aU, aV, aW, P, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, w, bl, Q, R, S, T, bm, bn, V i
	var W, bo, bp, n, o, X, Y, bq, Z, aa, br, bs, ab, ac, ad, ae i
	var q, bt, af, ag, ah, ai, bu, bv, aj, ak, bw, bx, r, s, al, am i
	var by, an, ao, bz, bA, ap, aq, ar, as, bB, at, au, x, bC, h, bD i
	var av i
	var aw, ax, ay, bE, bF, y, z, A, az, aA, aB, aC, bG, aD, aE, aF j
	var bH, bI, B, C, D, aG, aH, aI, aJ, bJ j
	_, _, _, _ = aZ, a5, bb, bh
	aK = m.G0
	b = aK - 96
	m.G0 = b
	if l2 != 0 {
		goto e
	}
	f = l0 + 304
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if E == F {
		goto g
	}
	k = E
h:
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	G = 2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aL+aM<<(uint(G)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aN+k&255<<(uint(G)%32))), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 520, 4)))
	if c == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if H != aO {
		goto j
	}
	h = c
b:
	Fn26582(m, l0, l1, h)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
i:
	av = k + 1
	if av != F {
		k = av
		goto h
	}
g:
	m.G0 = b + 96
	return
e:
	f = l2
	goto f
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	d = aP
	e = H
	t = c
k:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 136, 4)))
	if d == aQ {
		h = t
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+128))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	l = 2
	K = 6
	L = 67108860
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(l)%32)+i(u(d)>>(uint(K)%32))&L)), 0, 4)))
	N = 255
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aT+d&N<<(uint(l)%32))), 0, 4)))
	aU = *I(p.Add(a, v(u(c))+96))
	aV = *I(p.Add(a, v(u(c))+116))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU+aV<<(uint(l)%32)+i(u(e)>>(uint(K)%32))&L)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aW+e&N<<(uint(l)%32))), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 668, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if P != a2 {
		goto l
	}
	a3 = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 668, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l1))+116))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	if O == a8 {
		goto m
	}
l:
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 668, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(l1))+116))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if P != be {
		goto c
	}
	bf = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 668, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l1))+116))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if O != bk {
		goto c
	}
m:
	aw = 32
	ax = base.I64_extend_i32_u(e)<<(uint(aw)%64) + 4294967296
	if e == base.I32_wrap_i64(j(v(ax)>>(uint(aw)%64))) {
		goto n
	}
	w = *I(p.Add(a, v(u(g))+520))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = bl
	Q = w + 96
	*I(p.Add(a, v(u(b))+80)) = Q
	*I(p.Add(a, v(u(b))+76)) = e
	*I(p.Add(a, v(u(b))+72)) = Q
	ay = ax | base.I64_extend_i32_u(c+96)
	*J(p.Add(a, v(u(b))+48)) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = ay
	bE = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, v(u(b))+40)) = bE
	bF = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+32)) = bF
	R = b + 56
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	z = 32
	S = base.I32_wrap_i64(j(v(y) >> (uint(z) % 64)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	az = j(v(A) >> (uint(z) % 64))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	aB = j(v(aA) >> (uint(z) % 64))
	if az == aB {
		ae = S
		goto o
	}
	T = base.I32_wrap_i64(y)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = 2
	W = base.I32_wrap_i64(A)
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	n = base.I32_wrap_i64(az)
	o = S
p:
	X = 6
	Y = 67108860
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bm+bn<<(uint(V)%32)+i(u(o)>>(uint(X)%32))&Y)), 0, 4)))
	Z = 255
	aa = 2
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bo+bp<<(uint(V)%32)+i(u(n)>>(uint(X)%32))&Y)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+n&Z<<(uint(aa)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bq+o&Z<<(uint(aa)%32))), 0, 4))) = bs
	ab = 1
	ac = o + ab
	ad = n + ab
	if base.I32_wrap_i64(aB) != ad {
		n = ad
		o = ac
		goto p
	}
	ae = ac
o:
	aC = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = aA&-4294967296 | A&aC
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = base.I64_extend_i32_u(ae)<<32 | y&aC
	bG = j(*U(p.Add(a, v(u(b))+68)))
	*U(p.Add(a, v(u(w))+104)) = u(bG)
n:
	q = *I(p.Add(a, v(u(g))+520))
	aD = 32
	aE = base.I64_extend_i32_u(d)<<(uint(aD)%64) + 4294967296
	if d == base.I32_wrap_i64(j(v(aE)>>(uint(aD)%64))) {
		h = q
		goto b
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = bt
	af = q + 128
	*I(p.Add(a, v(u(b))+80)) = af
	*I(p.Add(a, v(u(b))+76)) = d
	*I(p.Add(a, v(u(b))+72)) = af
	aF = aE | base.I64_extend_i32_u(c+128)
	*J(p.Add(a, v(u(b))+24)) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = aF
	bH = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, v(u(b))+16)) = bH
	bI = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = bI
	ag = b + 56
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	C = 32
	ah = base.I32_wrap_i64(j(v(B) >> (uint(C) % 64)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	aG = j(v(D) >> (uint(C) % 64))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	aI = j(v(aH) >> (uint(C) % 64))
	if aG == aI {
		as = ah
		goto q
	}
	ai = base.I32_wrap_i64(B)
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	aj = 2
	ak = base.I32_wrap_i64(D)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	r = base.I32_wrap_i64(aG)
	s = ah
r:
	al = 6
	am = 67108860
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bu+bv<<(uint(aj)%32)+i(u(s)>>(uint(al)%32))&am)), 0, 4)))
	an = 255
	ao = 2
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(bw+bx<<(uint(aj)%32)+i(u(r)>>(uint(al)%32))&am)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+r&an<<(uint(ao)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(by+s&an<<(uint(ao)%32))), 0, 4))) = bA
	ap = 1
	aq = s + ap
	ar = r + ap
	if base.I32_wrap_i64(aI) != ar {
		r = ar
		s = aq
		goto r
	}
	as = aq
q:
	aJ = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = aH&-4294967296 | D&aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = base.I64_extend_i32_u(as)<<32 | B&aJ
	bJ = j(*U(p.Add(a, v(u(b))+68)))
	*U(p.Add(a, v(u(q))+136)) = u(bJ)
	bB = *I(p.Add(a, v(u(g))+520))
	h = bB
	goto b
d:
	h = x
	goto b
a:
	return
c:
	at = 1
	au = e + at
	x = *I(p.Add(a, v(u(g))+520))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	if au != bC {
		d = d + at
		e = au
		t = x
		goto k
	}
	goto d
	goto d
}
func Fn27316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, c, N, O, s, P, Q, t, w, R, x, T, U, V, y i
	var W, X, Y, z, A, Z, aa, ab, f, ac, ad, ae, af, g, ag, ah i
	var ai, aj, ak, d, h, l, n, C, al, D, o, am, E, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, F, aB, aC, aD, aE i
	var aF, aG, aH, aI, G, aJ, aK, aL, e i
	var aM, q, H, r, K, aN, aO j
	_, _, _ = aj, ar, au
	L = m.G0
	b = L - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4))) = l0
	c = *I(p.Add(a, u(l1)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 205, 1))))
	if N != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4))) = 0
i:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2032, 8)))
	*J(p.Add(a, v(u(l0))+2032)) = aM + 1
	O = *I(p.Add(a, v(u(l1))+4))
	if O != 0 {
		goto j
	}
	s = 0
	P = Fn27311(m, l0, l1, 0, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	if t != 0 {
		goto k
	}
	w = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17706020, 4)))
	if R == w {
		goto g
	}
	y = w
l:
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17818896, 4)))
	if y != W {
		goto b
	}
	X = Fn27321(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 304, 4)))
	if A == 0 {
		goto m
	}
	Z = *I(p.Add(a, v(u(l1))+56))
	aa = *I(p.Add(a, v(u(z))+128))
	base.MemoryCopy(m, Z, aa, A)
m:
	ab = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 356, 4)))
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	base.MemoryFill(m, ac, i(255), f)
b:
	ad = Fn27322(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	af = *I(p.Add(a, v(u(c))+204))
	g = *I(p.Add(a, v(u(l1))+4))
	Fn14698(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 456, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, g, af, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	e = 1
d:
	m.G0 = b + 32
	return e
a:
	return 0
g:
	U = Fn27321(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	goto b
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17706020, 4)))
	if x != T {
		y = x
		goto l
	}
	goto g
n:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4)))
	h = *I(p.Add(a, v(u(c))+372))
	if u(h) <= u(d) {
		goto e
	}
	if 63 < u(d) {
		goto e
	}
	q = -1
	if u(h) < 64 {
		goto o
	}
	H = q
p:
	l = d + 1
	r = base.I64_extend_i32_u(d)
q:
	if j(v(H)>>(uint(r)%64))&1 == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+408)) = l
	K = r + 1
	if K != 64 {
		l = l + 1
		r = K
		goto q
	}
e:
	n = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if C == n {
		e = n
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if al == 0 {
		e = n
		goto d
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	o = l0 + 6936
	Fn20658(m, b+16, o, 1, D, 128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[10]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	if E == 0 {
		goto h
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if an == 0 {
		goto h
	}
	Fn20658(m, b, o, 1, 414165, 128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
h:
	Fn27323(m, o, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
	aw = i(*B(p.Add(a, u(b))))
	if aw&1 == 0 {
		goto s
	}
	ax = *I(p.Add(a, v(u(b))+4))
	ay = *I(p.Add(a, v(u(b))+8))
	az = i(*B(p.Add(a, v(u(b))+2)))
	aA = i(*B(p.Add(a, v(u(b))+1)))
	if aA != 0 {
		goto t
	}
	F = 2
u:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 10214465, 1))))
	Fn20663(m, ax, ay, az, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto v
	}
s:
	aE = i(*B(p.Add(a, v(u(b))+16)))
	if aE&1 == 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(b))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aH = i(*B(p.Add(a, v(u(b))+18)))
	aI = i(*B(p.Add(a, v(u(b))+17)))
	if aI != 0 {
		goto x
	}
	G = 2
y:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 10214465, 1))))
	Fn20663(m, aF, aG, aH, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto z
	}
w:
	e = 0
	goto d
o:
	H = q<<(uint(base.I64_extend_i32_u(h))%64) ^ q
	goto p
f:
	at = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn10058(m, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
r:
	aq = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn10058(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto f
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = 3
	goto u
z:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	G = 3
	goto y
}
func Fn27492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, d, E, aa, ab, ac, ad, F, l, o, G, K, L, q, ae, af i
	var ag, r, s, f, t, ah, y, ai, aj, ak, al, am, an, N, n, e i
	var ao, ap, aq, ar, O, as, at, au, av, aw, ax, P, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, c, aK, aL, aM, z, A, w, Q i
	var C, aN, R, aO, S, T, aP, g, U, V, aQ, W, aR, aS, aT, aU i
	var aV, aW, x, aX, D i
	var aY, X, aZ, Y, a0, a1, a2, a3 j
	Z = m.G0
	d = Z - 64
	m.G0 = d
	E = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 544, 4)))
	if aa != E {
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 941413
	*I(p.Add(a, v(u(d))+4)) = ac
	*I(p.Add(a, u(d))) = ab
	Fn52178(m, 1347, 0, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	D = E
d:
	m.G0 = d + 64
	return D
k:
	F = *I(p.Add(a, v(u(l2))+192))
	l = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if G == 3 {
		r = l
		s = l
		f = l
		t = l
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, v(u(o))+8))
	if K != L {
		goto l
	}
	q = 0
	r = q
	s = q
	f = q
	t = q
e:
	ah = *I(p.Add(a, v(u(l2))+172))
	if ah != 0 {
		x = l
		goto f
	}
	y = *I(p.Add(a, v(u(l2))+96))
	if y == 0 {
		goto g
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if ai == 0 {
		goto g
	}
	aj = *I(p.Add(a, u(y)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = am
	*I(p.Add(a, v(u(d))+48)) = al
	Fn52178(m, 1176, 0, d+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	x = 1
f:
	if f == 0 {
		D = x
		goto d
	}
	a3 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = a3
	aX = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = aX
	*I(p.Add(a, v(u(l0))+8)) = t
	*I(p.Add(a, v(u(l0))+20)) = r
	*I(p.Add(a, v(u(l0))+12)) = s
	D = x
	goto d
c:
	return 0
l:
	*I(p.Add(a, v(u(l0))+12)) = L
	ae = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, v(u(l0))+8)) = af
	ag = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = G
	r = ag
	s = K
	f = o
	t = ae
	goto e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 580, 4))) = aT
	x = 0
	goto f
a:
	aV = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if f == 0 {
		goto n
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = a2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = aW
	*I(p.Add(a, v(u(l0))+8)) = t
	*I(p.Add(a, v(u(l0))+20)) = r
	*I(p.Add(a, v(u(l0))+12)) = s
n:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
g:
	if F != 0 {
		goto o
	}
	N = l2
p:
	n = l2
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 196, 4)))
	if e == 0 {
		goto q
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 484, 4)))
	ap = *I(p.Add(a, v(u(l2))+484))
	if ao != ap {
		n = e
		goto b
	}
	aq = *I(p.Add(a, v(u(e))+480))
	ar = *I(p.Add(a, v(u(l2))+480))
	if aq != ar {
		n = e
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	as = *I(p.Add(a, v(u(e))+16))
	at = *I(p.Add(a, v(u(l2))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i) i)(m, O, as, at)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		n = e
		goto b
	}
	P = *I(p.Add(a, k[21]))
	ay = *I(p.Add(a, v(u(e))+12))
	az = *I(p.Add(a, v(u(l2))+12))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, P, ay, az)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		n = e
		goto b
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = aY
	Fn52178(m, 1462, 0, d+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
o:
	N = F
	goto p
q:
	aF = *I(p.Add(a, v(u(l2))+244))
	if aF != 0 {
		goto r
	}
	*I(p.Add(a, v(u(l2))+244)) = l2 + 548
r:
	X = 0
	*J(p.Add(a, v(u(l2))+252)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+260)), 0, 8))) = X
	*J(p.Add(a, v(u(l2))+416)) = 1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	aH = *I(p.Add(a, v(u(l0))+12))
	aI = Fn46398(m, l2, aG, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto h
	}
	c = l2 + 252
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aK != 0 {
		goto s
	}
	aL = *I(p.Add(a, v(u(l0))+1756))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 52, 4)))
	z = 1447
	A = 0
	w = -40
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[18]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[19]))), 0, 4)))
	if z < C {
		goto i
	}
	if Q+C <= z {
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	R = 2
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+(z-C)<<(uint(R)%32)+A<<(uint(R)%32))), 0, 4)))
	T = aO
u:
	aZ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aZ
	Fn25222(m, l0, 1, 1447, T, d+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = 0
	U = *I(p.Add(a, v(u(l0))+v(k[22])))
	V = U + 100
	*I(p.Add(a, u(c))) = V
	aQ = Fn9478(m, V)
	a = m.M
	W = U + 564
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = W
	*I(p.Add(a, v(u(c))+4)) = aQ
	aR = Fn9478(m, W)
	a = m.M
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = Y
	a0 = *J(p.Add(a, base.MemoryEA(m, 0, 10807896, 8)))
	*J(p.Add(a, v(u(c))+72)) = a0
	*I(p.Add(a, v(u(c))+12)) = aR
	*J(p.Add(a, v(u(c))+16)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+275)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = g
	*I(p.Add(a, v(u(c))+68)) = 1
	*I(p.Add(a, v(u(c))+32)) = g
	aS = 256
	*H(p.Add(a, v(u(c))+29)) = h(aS)
	*I(p.Add(a, v(u(c))+60)) = g
	*I(p.Add(a, v(u(c))+52)) = g
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*B(p.Add(a, v(u(c))+56)) = b(g)
s:
	aT = Fn28084(m, l0, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto m
j:
	T = 433701
	goto u
i:
	S = w + 4
	if S != 0 {
		A = Q + A
		w = S
		goto t
	}
	goto j
	goto j
}
func Fn27493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, l, av, aw, ax, o, H, ay, az, aA, aB, K, aC, L, N i
	var O, P, d, Q, aD, aE, R, S, aF, T, q, U, V, aG, y, W i
	var X, Y, Z, e, aa, z, n, r, f, aH, aI, ab, ac, aJ, aK, aL i
	var g, ad, aM, aN, aO, A, ae, aP, af, aQ, C, D, aR, aS, ag, aT i
	var ah, aU, aV, ai, aW, aX, aY, aZ, E, aj, h, a0, a1, ak, a2, a3 i
	var a4, s, al, a5, a6, t, a7, a8, a9, ba, w, bb, bc, am, an, bd i
	var x, be, bf, bg, bh, F, bi, bj, bk, bl, bm, bn, bo, G, ao, bp i
	var bq, k, ap, br, bs, bt, bu, bv, bw, aq, ar, c i
	var bx, by, as, at j
	au = m.G0
	b = au - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	aw = Fn25546(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		o = 0
		goto l
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 408, 8)))
	o = base.B2i32(bx != 1)
l:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 28, 4)))
	K = m.T0[aB].(func(*base.Module, i, i, i) i)(m, H, ay, az)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if K != 0 {
		goto f
	}
	if o == 0 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 132, 4)))
	if N == 0 {
		goto g
	}
	O = 0
	P = O
	d = N
	Q = O
m:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if aD == 0 {
		goto h
	}
	by = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 400, 8)))
	if base.B2i32(by == 0) == 0 {
		goto h
	}
	R = 0
n:
	S = 1
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 1))))
	if aF != 0 {
		y = S
		goto i
	}
	T = d
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 524, 4)))
	U = 0
	V = base.B2i32(q != U)
	if q == U {
		y = V
		goto i
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 472, 1))))
	if aG != 1 {
		T = q
		goto o
	}
	y = V
i:
	W = R | P&S
	X = Q | y
	Y = *I(p.Add(a, u(d)))
	if Y == 0 {
		goto p
	}
	P = W
	d = Y
	Q = X
	goto m
b:
	return 0
a:
	m.G0 = b + 32
	return c
g:
	c = 0
	goto a
j:
	al = 1
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 524, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 16, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, t)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 1 {
		F = t
		goto q
	}
	w = t
r:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	am = 2
	an = *I(p.Add(a, v(u(w))+36))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb+bc<<(uint(am)%32)+i(u(an)>>6)&67108860)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bd+an&255<<(uint(am)%32))), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, x)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg == 1 {
		w = x
		goto r
	}
	F = x
q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, F)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if u(bk+-2) < 3 {
		c = al
		goto a
	}
	bm = *I(p.Add(a, v(u(l))+68))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 132, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if bo != 0 {
		c = al
		goto a
	}
	G = *I(p.Add(a, v(u(l))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	if ao == 0 {
		goto c
	}
	k = ao
s:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	if ap == 0 {
		goto t
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 332, 4)))
	if bs != 0 {
		goto d
	}
t:
	bt = *I(p.Add(a, v(u(k))+12))
	bu = Fn9471(m, bt, bp)
	a = m.M
	if bu != 0 {
		goto d
	}
	bv = *I(p.Add(a, v(u(k))+16))
	bw = Fn9471(m, bv, bq)
	a = m.M
	if bw != 0 {
		goto d
	}
	ar = k
u:
	c = base.B2i32(ar == 0)
	goto a
p:
	e = 0
	if W == e {
		c = e
		goto a
	}
	aa = 1
	if (X^aa)&aa == 0 {
		c = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = L + 32
	z = b + 12
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	as = 32
	at = base.I64_extend_i32_u(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = base.I64_extend_i32_u(r)<<(uint(as)%64) | at
	f = *I(p.Add(a, v(u(n))+4))
	*J(p.Add(a, u(z))) = base.I64_extend_i32_u(f)<<(uint(as)%64) | at
	if f == r {
		goto k
	}
	aH = *I(p.Add(a, u(n)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	ab = 2
	ac = aH + aI<<(uint(ab)%32)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac+i(u(f)>>6)&67108860)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+f&255<<(uint(ab)%32))), 0, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 109, 1))))
	if aL != 1 {
		A = f
		goto e
	}
	g = f + 1
v:
	if r == g {
		goto w
	}
	ad = 1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac+i(u(g)>>6)&67108860)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+g&255<<2)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 109, 1))))
	if aO != ad {
		goto x
	}
	g = g + ad
	goto v
f:
	Z = 1
	if (K^Z)&o != Z {
		goto g
	}
	goto j
h:
	aE = *I(p.Add(a, v(u(d))+156))
	R = base.B2i32(aE == 0)
	goto n
y:
	ae = *I(p.Add(a, v(u(b))+16))
	aP = *I(p.Add(a, v(u(b))+28))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if ae == af {
		c = e
		goto a
	}
	aQ = *I(p.Add(a, v(u(b))+12))
	C = aQ
	D = ae
z:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	ag = 2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(ag)%32)+i(u(D)>>6)&67108860)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aT+D&255<<(uint(ag)%32))), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 556, 4)))
	ai = m.T0[aV].(func(*base.Module, i) i)(m, ah)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if ai == 0 {
		goto A
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 152, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 156, 4)))
	if aY == 0 {
		goto B
	}
A:
	aZ = *I(p.Add(a, v(u(b))+16))
	E = *I(p.Add(a, v(u(b))+12))
	aj = *I(p.Add(a, v(u(b))+24))
	h = aZ + 1
C:
	if aj == h {
		s = aj
		goto D
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	ak = 2
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+a1<<(uint(ak)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+h&255<<(uint(ak)%32))), 0, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 109, 1))))
	if a4 != 0 {
		h = h + 1
		goto C
	}
	s = h + 0
D:
	*I(p.Add(a, v(u(b))+16)) = s
	if s != af {
		C = E
		D = s
		goto z
	}
	c = e
	goto a
k:
	goto y
e:
	*I(p.Add(a, v(u(z))+4)) = A
	goto k
x:
	A = g + 0
	goto e
w:
	A = r
	goto e
B:
	if o == 0 {
		c = e
		goto a
	}
	goto j
c:
	ar = 0
	goto u
d:
	aq = *I(p.Add(a, v(u(k))+4))
	if aq != 0 {
		k = aq
		goto s
	}
	goto c
	goto c
}
func Fn28100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, al, f, F, am, an, ao, ap, aq, G, ar, H, g, as, J, at i
	var h, s, K, c, j, au, av, aw, ax, ay, L, az, aA, aB, aC, t i
	var N, O, w, P, d, k, Q, R, l, S, aD, aE, aF, aG, e, T i
	var U, n, V, aH, aI, aJ, aK, o, aL, aM, aN, aO, W, x, X, Y i
	var y, aP, Z, q, aa, aQ, aR, aS, ab, z, aT, aU, aV, aW, ac, A i
	var ad, r, ae, aX, aY, aZ, a0, af, ag, C, a1, a2, a3, b, ah, ai i
	var aj, a4, D, ak i
	_, _, _ = aB, aN, aV
	E = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1676, 4)))
	if al == E {
		G = E
		goto h
	}
	f = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 468, 4)))
	if F == 0 {
		goto i
	}
	Fn28420(m, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+468)) = 0
i:
	an = *I(p.Add(a, u(f)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 464, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = ap
h:
	ar = *I(p.Add(a, v(u(l0))+232))
	Fn9058(m, ar)
	a = m.M
	H = 0
	*I(p.Add(a, v(u(l0))+232)) = H
	g = *I(p.Add(a, v(u(l0))+160))
	if g == H {
		goto d
	}
	as = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 372, 4)))
	if J == 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	h = at
	s = g
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if K == 0 {
		N = h
		goto k
	}
	c = h
l:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto b
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 1))))
	if au&16 == 0 {
		goto b
	}
	av = *I(p.Add(a, u(j)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 168, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 255 {
		goto b
	}
	L = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
b:
	t = c + 24
	if u(t) < u(h+K*24) {
		c = t
		goto l
	}
	N = t
k:
	O = s + 112
	if u(O) < u(g+J*112) {
		h = N
		s = O
		goto j
	}
d:
	w = *I(p.Add(a, v(u(l0))+48))
	if w == 0 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if P == 0 {
		goto n
	}
	d = w
	k = P
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	if Q == 0 {
		e = k
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if R == 0 {
		e = k
		goto e
	}
	l = R
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	aD = *I(p.Add(a, u(l)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	m.T0[aE].(func(*base.Module, i))(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if S != 0 {
		l = S
		goto p
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = aG
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4)))
	if T == 0 {
		o = e
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	if U == 0 {
		o = e
		goto f
	}
	n = U
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	aH = *I(p.Add(a, u(n)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	m.T0[aI].(func(*base.Module, i))(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if V != 0 {
		n = V
		goto q
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = aK
f:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if W != 0 {
		d = d + 4
		k = W
		goto o
	}
n:
	*I(p.Add(a, v(u(l0))+48)) = 0
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	if x == 0 {
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if X == 0 {
		goto g
	}
	Y = *I(p.Add(a, v(u(x))+4))
	y = Y
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4)))
	if Z == 0 {
		goto s
	}
	q = Z
t:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	aQ = *I(p.Add(a, u(q)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	m.T0[aR].(func(*base.Module, i))(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aa != 0 {
		q = aa
		goto t
	}
s:
	ab = y + 28
	if ab != Y+X*28 {
		y = ab
		goto r
	}
g:
	z = *I(p.Add(a, v(u(l0))+4))
	if z == 0 {
		goto u
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, z)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
u:
	ac = 0
	*I(p.Add(a, v(u(l0))+4)) = ac
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	if A == ac {
		goto v
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 128, 4)))
	if ad == 0 {
		af = A
		goto w
	}
	r = ad
x:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	aX = *I(p.Add(a, u(r)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	m.T0[aY].(func(*base.Module, i))(m, r)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ae != 0 {
		r = ae
		goto x
	}
	a0 = *I(p.Add(a, v(u(l0))+1800))
	af = a0
w:
	ag = 0
	*I(p.Add(a, v(u(l0))+1800)) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 128, 4))) = ag
v:
	if l1 == 0 {
		goto c
	}
	C = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 332, 4)))
	if a1 != 0 {
		goto y
	}
	Fn23910(m, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	b = l0 + 1724
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ah == 0 {
		goto z
	}
	ai = 0
	*I(p.Add(a, u(b))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = ai
	aj = 18399584
	*I(p.Add(a, v(u(b))+8)) = aj
	*I(p.Add(a, v(u(b))+4)) = aj
	a4 = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = a4
	D = ah
A:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if ak != 0 {
		D = ak
		goto A
	}
z:
	return G
a:
	return 0
y:
	Fn28089(m, C)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn28929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, ay, c, az, aA, T, x, aB, L, aC, aD, aE, U, aF, aG, V i
	var aH, f, W, g, aI, y, aJ, X, aK, Y, e, z, aL, k, Z, aM i
	var aN, aO, A, aP, aa, aQ, N, C, D, O, ab, ac, ad, ae, af, E i
	var P, l, Q, aR, aS, n, F, ag, G, K, ah, ai, aT, aj, o, q i
	var aU, ak, al, am, R, an, ao, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, ap, aq, ar, a5, a6, a7, a8, a9, as, ba, r, at, au, s, t i
	var av, aw, bb, d, bc, bd i
	var ax, be, bf, bg, bh j
	_, _, _, _, _, _ = aB, aJ, aL, aP, a8, bc
	w = 0
	ay = m.G0
	c = ay - 560
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(w)
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = ax
	az = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+40)) = az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	T = l2 + 8
	x = *I(p.Add(a, v(u(l2))+4))
	aB = base.B2i32(x < w)
	if x < w {
		goto j
	}
	L = T
k:
	*I(p.Add(a, v(u(c))+36)) = L
	aC = 0
	*B(p.Add(a, v(u(c))+18)) = b(aC)
	aD = 256
	*H(p.Add(a, v(u(c))+16)) = h(aD)
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if x < w {
		goto l
	}
	U = x
m:
	*I(p.Add(a, v(u(c))+8)) = L + U<<2 + -4
	*I(p.Add(a, v(u(c))+12)) = c + 40
	aF = Fn28910(m, l0, c+36, c+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF != 0 {
		goto e
	}
	V = 0
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = *I(p.Add(a, v(u(c))+44))
	if f < V {
		goto n
	}
	W = f
o:
	if W == 0 {
		d = V
		goto a
	}
	g = 0
	aI = *I(p.Add(a, v(u(l2))+8))
	y = *I(p.Add(a, v(u(l2))+4))
	aJ = base.B2i32(y < g)
	if y < g {
		goto p
	}
	X = T
q:
	aK = *I(p.Add(a, v(u(l2))+12))
	if y < g {
		goto r
	}
	Y = y
s:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(X+Y<<2+-4)), 0, 4)))
	z = *I(p.Add(a, v(u(c))+48))
	aL = base.B2i32(f < 0)
	if f < 0 {
		goto t
	}
	k = c + 48
u:
	if f < 0 {
		goto v
	}
	Z = c + 68
w:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	switch aM {
	case 0:
		goto x
	case 1:
		goto y
	default:
		d = g
	}
a:
	bc = Fn17270(m, c+40)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	m.G0 = c + 560
	return d
j:
	L = aA
	goto k
l:
	U = aE
	goto m
e:
	d = 1
	goto a
z:
	if a5 != 0 {
		d = 1
		goto a
	}
	as = *I(p.Add(a, v(u(l3))+4))
	if as != 0 {
		goto A
	}
	ba = 6
	*B(p.Add(a, v(u(c))+28)) = b(ba)
	*I(p.Add(a, v(u(c))+8)) = 0
B:
	bf = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = bf
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+14)), 0, 8))) = bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = bh
	bb = 1
	*B(p.Add(a, u(l4))) = b(bb)
	d = 0
	goto a
c:
	a7 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn17270(m, c+40)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
f:
	return 0
n:
	W = aH
	goto o
p:
	X = aI
	goto q
r:
	Y = aK
	goto s
t:
	k = z
	goto u
g:
	an = 0
	if f < an {
		goto C
	}
	ao = c + 56
D:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if u(aV) <= u(R) {
		d = an
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if aW != 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+8)) = 10839184
	aX = m.G1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = aY
	aZ = Fn28802(m, l0, c+8, l3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ != 0 {
		goto e
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+a2)), 0, 4)))
	a4 = *I(p.Add(a, u(l3)))
	aq = a3
	ar = a4
F:
	a5 = Fn28808(m, k, l1, R, aq, ar)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	goto z
y:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aT != 1 {
		d = g
		goto a
	}
	if f < 0 {
		goto G
	}
	aj = c + 56
H:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if aU != 1 {
		goto I
	}
	if u(q) < u(o) {
		goto J
	}
	ak = 0
K:
	am = ak
L:
	if u(o) <= u(q) {
		d = 0
		goto a
	}
	R = am
	goto g
x:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aN != 0 {
		d = g
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 31, 1))))
	aP = base.B2i32(A < 0)
	if A < 0 {
		goto M
	}
	aa = e + 20
N:
	aQ = *I(p.Add(a, v(u(e))+24))
	if A < 0 {
		goto O
	}
	N = A
P:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if C != 0 {
		goto Q
	}
	ai = 0
R:
	R = ai
	goto g
v:
	Z = z + 20
	goto w
M:
	aa = aO
	goto N
O:
	N = aQ
	goto P
Q:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 21, 1))))
	if D != 0 {
		goto S
	}
	O = 2
T:
	ab = O << 1
	if D != 0 {
		goto U
	}
	ac = 7
V:
	if D != 0 {
		goto W
	}
	ad = 4
X:
	ae = *I(p.Add(a, u(k)))
	af = *I(p.Add(a, v(u(k))+12))
	E = 0
	P = C
Y:
	l = i(u(P+E) >> 1)
	Q = ae + ab + l*ad
	if D == 0 {
		goto Z
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	n = aR
aa:
	if u(n) < u(ab+ac*C) {
		goto d
	}
	if u(af) < u(n) {
		goto d
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+O)), 0, 2))))
	if u(af-n) < u(F) {
		goto d
	}
	if u(F) < u(N) {
		goto h
	}
	if u(F) <= u(N) {
		goto ab
	}
	G = E
	K = l
i:
	if u(G) < u(K) {
		E = G
		P = K
		goto Y
	}
d:
	ah = C
ac:
	ai = ah
	goto R
S:
	O = 4
	goto T
U:
	ac = 11
	goto V
W:
	ad = 6
	goto X
Z:
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	n = aS
	goto aa
h:
	G = l + 1
	K = P
	goto i
ab:
	ag = Fn9463(m, aa, ae+n, F)
	a = m.M
	if 1 <= ag {
		goto h
	}
	if -1 < ag {
		ah = l
		goto ac
	}
	G = E
	K = l
	goto i
G:
	aj = z + 8
	goto H
I:
	if u(o) < u(q) {
		goto ad
	}
	al = q
ae:
	am = al
	goto L
J:
	ak = o + (q ^ -1)
	goto K
ad:
	al = o
	goto ae
C:
	ao = z + 8
	goto D
E:
	ap = *I(p.Add(a, u(l3)))
	aq = ap
	ar = ap
	goto F
A:
	r = c + 8
	at = *I(p.Add(a, u(l3)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	s = at + 1
	t = as + -1
	switch au {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	default:
	}
	Fn28795(m, r, au, s, t)
	a = m.M
b:
	goto B
ai:
	aw = 1
	Fn28798(m, r, aw, s, t, aw)
	a = m.M
	goto b
ah:
	Fn28798(m, r, 1, s, t, 0)
	a = m.M
	goto b
ag:
	Fn28798(m, r, 0, s, t, 1)
	a = m.M
	goto b
af:
	av = 0
	Fn28798(m, r, av, s, t, av)
	a = m.M
	goto b
}
func Fn30076(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aX, b, c, aY, aZ, z, U, a0, as, V, W, A, a1, G, a2, a3 i
	var a4, a5, a6, a7, X, at, Y, Z, au, H, av, aw, a8, ax, t, a9 i
	var ba, C, aa, bb, ay, ab, ac, az, ad, bc, K, bd, be, bf, bg, bh i
	var bi, ae, af, aA, aB, bj, w, bk, bl, E, ag, bm, aC, ah, ai, aD i
	var aj, bn, L, bo, bp, bq, br, bs, bt, ak, aE, o, F, aF, bu, aG i
	var bv, k, bw, bx, al i
	var by, N, O, bz, bA, bB, bC, q, bD, bE, bF, bG, am, an, e, f d
	var aH, aI, aJ, aK, bH, bI, bJ, aL, bK, x, bL, P, Q, bM, bN, bO d
	var bP, r, bQ, bR, bS, bT, aM, bU, bV, bW, bX, bY, bZ, b0, b1, b2 d
	var aN, b3, y, b4, R, S, b5, b6, b7, b8, s, b9, ca, cb, cc, aO d
	var cd, ce, aP, aQ, cf, cg, l, n, g, ao, h, aR, aS, ch, ci, aT d
	var aU, ap, aq, cj, ck, aV, T, cl, cm, ar d
	var aW j
	aX = m.G0
	b = aX - 224
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8))) = l3
	c = b + 160
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = l0
	Fn30087(m, b+168, l0)
	a = m.M
	aY = *I(p.Add(a, v(u(c))+4))
	Fn30087(m, b+192, aY)
	a = m.M
	base.MemoryFill(m, b+112, i(0), i(48))
	aZ = m.G0
	z = aZ - 16
	m.G0 = z
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto r
	}
	if u(U) < 1045430272 {
		q = l2
		goto a
	}
	by = Fn11985(m, l2, d(0), 0)
	a = m.M
	q = by
a:
	m.G0 = z + 16
	*D(p.Add(a, v(u(b))+32)) = q
	as = b + 32
	V = b + 216
	W = b + 112
	A = 0
	a1 = m.G0
	G = a1 - 16
	m.G0 = G
	a2 = *I(p.Add(a, u(c)))
	a3 = Fn30088(m, as, V, a2, b+168, l5, W, b+128, A)
	a = m.M
	if a3 == A {
		X = A
		goto h
	}
	a4 = *I(p.Add(a, v(u(c))+4))
	a5 = Fn30088(m, as, V, a4, b+192, l5, b+120, b+136, A)
	a = m.M
	if a5 == 0 {
		X = A
		goto h
	}
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = base.F64_sub(base.F64_add(bD, bE), bF)
	a6 = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, v(u(c))+4))
	Fn30089(m, V, G+8, a6, a7, b+144, b+152)
	a = m.M
	X = 1
h:
	m.G0 = G + 16
	if X == 0 {
		al = 0
		goto i
	}
	at = b + 40
	bG = Fn29860(m, b+112, b+120)
	a = m.M
	Y = 0
	am = l2
	Z = 18
	an = base.F64_abs(bG)
s:
	if Z == 0 {
		goto e
	}
	e = *D(p.Add(a, v(u(b))+144))
	*D(p.Add(a, v(u(b))+104)) = e
	f = *D(p.Add(a, v(u(b))+152))
	*D(p.Add(a, v(u(b))+96)) = f
	if -1 < Y {
		goto t
	}
	if base.F64_lt(e, f) != 0 {
		goto u
	}
	aH = e
v:
	*D(p.Add(a, v(u(b))+96)) = aH
	if base.F64_lt(f, e) != 0 {
		goto w
	}
	aI = e
x:
	*D(p.Add(a, v(u(b))+104)) = aI
	H = -1
j:
	bH = *D(p.Add(a, v(u(b))+216))
	*D(p.Add(a, v(u(b))+88)) = bH
	*D(p.Add(a, v(u(b))+80)) = am
	av = b + 80
	aw = b + 104
	a8 = m.G0
	ax = 16
	t = a8 - ax
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = 0
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	aL = Fn11980(m, bJ)
	a = m.M
	*D(p.Add(a, u(av))) = aL
	bK = *D(p.Add(a, u(aw)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = bK
	*D(p.Add(a, u(t))) = base.F64_sub(aL, bI)
	a9 = Fn29370(m, t, t+8)
	a = m.M
	m.G0 = t + ax
	if a9 != 0 {
		goto e
	}
	base.MemoryFill(m, b+32, i(0), i(48))
	x = *D(p.Add(a, v(u(b))+80))
	ba = m.G0
	C = ba - 16
	m.G0 = C
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto y
	}
	if u(aa) < 1045430272 {
		r = x
		goto b
	}
	bL = Fn11985(m, x, d(0), 0)
	a = m.M
	r = bL
b:
	m.G0 = C + 16
	*D(p.Add(a, v(u(b))+24)) = r
	ay = b + 24
	ab = b + 88
	ac = b + 32
	az = 1
	ad = 0
	bc = m.G0
	K = bc - 16
	m.G0 = K
	bd = *I(p.Add(a, u(c)))
	be = Fn30088(m, ay, ab, bd, b+168, l5, ac, b+48, az)
	a = m.M
	if be == ad {
		ae = ad
		goto k
	}
	bf = *I(p.Add(a, v(u(c))+4))
	bg = Fn30088(m, ay, ab, bf, b+192, l5, b+40, b+56, az)
	a = m.M
	if bg == 0 {
		ae = ad
		goto k
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = base.F64_sub(base.F64_add(bQ, bR), bS)
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, v(u(c))+4))
	Fn30089(m, ab, K+8, bh, bi, b+64, b+72)
	a = m.M
	ae = 1
k:
	m.G0 = K + 16
	if ae == 0 {
		goto z
	}
	bT = Fn29860(m, b+32, at)
	a = m.M
	aM = base.F64_abs(bT)
	if base.F64_gt(an, aM) != 0 {
		goto A
	}
	bU = *D(p.Add(a, v(u(b))+104))
	bV = *D(p.Add(a, v(u(b))+96))
	if base.F64_ne(bU, bV) != 0 {
		goto l
	}
e:
	cf = *D(p.Add(a, v(u(b))+216))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	l = base.F64_div(cf, cg)
	aW = base.I64_reinterpret_f64(l)
	o = base.I32_wrap_i64(j(v(aW)>>32)) & 2147483647
	if u(o) < 1141899264 {
		goto B
	}
	if base.F64_ne(l, l) != 0 {
		ap = l
		goto f
	}
	aq = base.F64_copysign(d(1.5707963267948966), l)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8))) = aq
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 117, 1))))
	if bu != 0 {
		goto C
	}
	aG = b + 112
D:
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = cj
	bv = m.G0
	k = bv - 16
	m.G0 = k
	ck = *D(p.Add(a, u(l6)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_abs(ck)
	*J(p.Add(a, u(k))) = 4614256656552045848
	bw = Fn29370(m, k+8, k)
	a = m.M
	if bw != 0 {
		ar = d(3.141592653589793)
		goto g
	}
	aV = d(3.141592653589793)
	T = *D(p.Add(a, u(l6)))
	if base.F64_gt(T, aV) == 0 {
		goto E
	}
	cl = Fn11973(m, base.F64_add(T, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(l6))) = base.F64_add(cl, d(-3.141592653589793))
	*J(p.Add(a, v(u(k))+8)) = -4609115380302729960
	bx = Fn29370(m, l6, k+8)
	a = m.M
	if bx != 0 {
		ar = aV
		goto g
	}
n:
	m.G0 = k + 16
	al = 1
i:
	m.G0 = b + 224
	return al
r:
	if !(u(U) < 2146435072) {
		q = base.F64_sub(l2, l2)
		goto a
	}
	a0 = Fn11984(m, l2, z)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	O = *D(p.Add(a, u(z)))
	switch a0 & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	bz = Fn11985(m, O, N, 1)
	a = m.M
	q = bz
	goto a
H:
	bC = Fn11982(m, O, N)
	a = m.M
	q = base.F64_neg(bC)
	goto a
G:
	bB = Fn11985(m, O, N, 1)
	a = m.M
	q = base.F64_neg(bB)
	goto a
F:
	bA = Fn11982(m, O, N)
	a = m.M
	q = bA
	goto a
t:
	if Y == 0 {
		goto I
	}
	if base.F64_lt(f, e) != 0 {
		goto J
	}
	aJ = e
K:
	*D(p.Add(a, v(u(b))+96)) = aJ
	if base.F64_lt(e, f) != 0 {
		goto L
	}
	aK = e
M:
	*D(p.Add(a, v(u(b))+104)) = aK
	H = 1
	goto j
u:
	aH = f
	goto v
w:
	aI = f
	goto x
I:
	if base.F64_lt(e, f) != 0 {
		goto N
	}
	au = 1
O:
	H = au
	goto j
J:
	aJ = f
	goto K
L:
	aK = f
	goto M
N:
	au = -1
	goto O
y:
	if !(u(aa) < 2146435072) {
		r = base.F64_sub(x, x)
		goto b
	}
	bb = Fn11984(m, x, C)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	Q = *D(p.Add(a, u(C)))
	switch bb & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	bM = Fn11985(m, Q, P, 1)
	a = m.M
	r = bM
	goto b
R:
	bP = Fn11982(m, Q, P)
	a = m.M
	r = base.F64_neg(bP)
	goto b
Q:
	bO = Fn11985(m, Q, P, 1)
	a = m.M
	r = base.F64_neg(bO)
	goto b
P:
	bN = Fn11982(m, Q, P)
	a = m.M
	r = bN
	goto b
o:
	Y = aE
	am = aP
	Z = Z + -1
	an = aQ
	goto s
S:
	aE = H
	aP = bX
	aQ = aM
	goto o
p:
	al = 0
	goto i
l:
	b0 = *D(p.Add(a, v(u(b))+216))
	*D(p.Add(a, v(u(b))+24)) = b0
	*D(p.Add(a, v(u(b))+16)) = am
	af = 16
	aA = b + af
	aB = b + 96
	bj = m.G0
	w = bj - af
	m.G0 = w
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = 0
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	aN = Fn11980(m, b2)
	a = m.M
	*D(p.Add(a, u(aA))) = aN
	b3 = *D(p.Add(a, u(aB)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = b3
	*D(p.Add(a, u(w))) = base.F64_sub(aN, b1)
	bk = Fn29370(m, w, w+8)
	a = m.M
	m.G0 = w + af
	if bk != 0 {
		goto e
	}
	y = *D(p.Add(a, v(u(b))+16))
	bl = m.G0
	E = bl - 16
	m.G0 = E
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto T
	}
	if u(ag) < 1045430272 {
		s = y
		goto c
	}
	b4 = Fn11985(m, y, d(0), 0)
	a = m.M
	s = b4
c:
	m.G0 = E + 16
	*D(p.Add(a, v(u(b))+8)) = s
	aC = b + 8
	ah = b + 24
	ai = b + 32
	aD = 1
	aj = 0
	bn = m.G0
	L = bn - 16
	m.G0 = L
	bo = *I(p.Add(a, u(c)))
	bp = Fn30088(m, aC, ah, bo, b+168, l5, ai, b+48, aD)
	a = m.M
	if bp == aj {
		ak = aj
		goto q
	}
	bq = *I(p.Add(a, v(u(c))+4))
	br = Fn30088(m, aC, ah, bq, b+192, l5, b+40, b+56, aD)
	a = m.M
	if br == 0 {
		ak = aj
		goto q
	}
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = base.F64_sub(base.F64_add(b9, ca), cb)
	bs = *I(p.Add(a, u(c)))
	bt = *I(p.Add(a, v(u(c))+4))
	Fn30089(m, ah, L+8, bs, bt, b+64, b+72)
	a = m.M
	ak = 1
q:
	m.G0 = L + 16
	if ak == 0 {
		goto p
	}
	cc = Fn29860(m, b+32, at)
	a = m.M
	aO = base.F64_abs(cc)
	if base.F64_gt(an, aO) == 0 {
		goto e
	}
	cd = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(b))+216)) = cd
	ce = *D(p.Add(a, v(u(b))+16))
	base.MemoryCopy(m, b+112, b+32, i(48))
	aE = 0 - H
	aP = ce
	aQ = aO
	goto o
z:
	bY = *D(p.Add(a, v(u(b))+104))
	bZ = *D(p.Add(a, v(u(b))+96))
	if base.F64_eq(bY, bZ) != 0 {
		goto p
	}
	goto l
A:
	bW = *D(p.Add(a, v(u(b))+88))
	*D(p.Add(a, v(u(b))+216)) = bW
	bX = *D(p.Add(a, v(u(b))+80))
	base.MemoryCopy(m, b+112, b+32, i(48))
	goto S
T:
	if !(u(ag) < 2146435072) {
		s = base.F64_sub(y, y)
		goto c
	}
	bm = Fn11984(m, y, E)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	S = *D(p.Add(a, u(E)))
	switch bm & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	b5 = Fn11985(m, S, R, 1)
	a = m.M
	s = b5
	goto c
W:
	b8 = Fn11982(m, S, R)
	a = m.M
	s = base.F64_neg(b8)
	goto c
V:
	b7 = Fn11985(m, S, R, 1)
	a = m.M
	s = base.F64_neg(b7)
	goto c
U:
	b6 = Fn11982(m, S, R)
	a = m.M
	s = b6
	goto c
f:
	aq = ap
	goto m
B:
	if 1071382527 < u(o) {
		goto X
	}
	if 1044381696 <= u(o) {
		g = l
		F = -1
		goto d
	}
	ap = l
	goto f
d:
	ao = base.F64_mul(g, g)
	h = base.F64_mul(ao, ao)
	aR = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aS = base.F64_mul(ao, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(o) {
		goto Y
	}
	aq = base.F64_sub(g, base.F64_mul(g, base.F64_add(aR, aS)))
	goto m
X:
	n = base.F64_abs(l)
	if 1072889855 < u(o) {
		goto Z
	}
	if 1072037887 < u(o) {
		goto aa
	}
	g = base.F64_div(base.F64_add(base.F64_add(n, n), d(-1)), base.F64_add(n, d(2)))
	F = 0
	goto d
Z:
	if 1073971199 < u(o) {
		goto ab
	}
	g = base.F64_div(base.F64_add(n, d(-1.5)), base.F64_add(base.F64_mul(n, d(1.5)), d(1)))
	F = 2
	goto d
aa:
	g = base.F64_div(base.F64_add(n, d(-1)), base.F64_add(n, d(1)))
	F = 1
	goto d
ab:
	g = base.F64_div(d(-1), n)
	F = 3
	goto d
Y:
	aF = F << 3
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 9826080, 8)))
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 9826112, 8)))
	aT = base.F64_sub(ch, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(aR, aS)), ci), g))
	if aW < 0 {
		goto ac
	}
	aU = aT
ad:
	ap = aU
	goto f
ac:
	aU = base.F64_neg(aT)
	goto ad
C:
	aG = b + 120
	goto D
g:
	*D(p.Add(a, u(l6))) = ar
	goto n
E:
	if base.F64_lt(T, d(-3.141592653589793)) == 0 {
		goto n
	}
	cm = Fn11973(m, base.F64_add(T, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	ar = base.F64_add(cm, d(3.141592653589793))
	goto g
}
func Fn30096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bu, b, ay, bv, az, bw, bx, a1, aA, by, bz, F, aB, bA, bB, G i
	var aC, bC, bD, H, aD, bE, bF, I, aE, bG, bH, K, aF, bI, bJ, L i
	var aG, bK, W, bL, N, aH, bM, aI, bN, aJ, bO, bP, a2, aK, bQ, bR i
	var a3, aL, bS, aM, a4, a5, X, O, Y, bT, P, aN, bU, bV, a6, aO i
	var bW, aP, a7, a8, Z, Q, aa, bX, R, aQ, bY, a9, ba i
	var ab, ac, bb, bc, aR, bd, aS j
	var be, bZ, b0, b1, k, b2, ad, ae, b3, b4, b5, b6, s, b7, af, ag d
	var b8, b9, ca, cb, l, n, cc, ah, ai, cd, ce, cf, cg, y, o, ch d
	var aj, ak, ci, cj, ck, cl, x, cm, al, am, cn, co, cp, cq, t, cr d
	var an, ao, cs, ct, cu, cv, c, aT, f, bf, w, bg, q, bh, bi, bj d
	var g, aU, ap, bk, bl, r, cw, aq, ar, cx, cy, cz, cA, z, bm, aV d
	var cB, S, cC, cD, cE, T, cF, aW, e, C, cG, as, at, cH, cI, cJ d
	var cK, A, aX, aY, aZ, cL, U, cM, cN, cO, V, cP, a0, h, E, cQ d
	var au, av, cR, cS, cT, cU, B, bn, cV, bo, aw, bp, cW, bq, br, bs d
	var bt, ax d
	bu = m.G0
	b = bu - 64
	m.G0 = b
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
	ay = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ay)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ab
	bv = m.G0
	az = bv - ay
	m.G0 = az
	bw = Fn29441(m, l1, l3, az+15)
	a = m.M
	m.G0 = az + ay
	if bw == 0 {
		goto u
	}
	bx = m.G0
	a1 = 16
	aA = bx - a1
	m.G0 = aA
	by = Fn29441(m, l2, l4, aA+15)
	a = m.M
	m.G0 = aA + a1
	if by != 0 {
		goto l
	}
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	*J(p.Add(a, v(u(b))+48)) = 4607182418800017408
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bz = m.G0
	F = bz - 16
	m.G0 = F
	aB = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aB) {
		goto v
	}
	if u(aB) < 1045430272 {
		s = k
		goto c
	}
	b2 = Fn11985(m, k, d(0), 0)
	a = m.M
	s = b2
c:
	m.G0 = F + 16
	*D(p.Add(a, v(u(b))+40)) = s
	bB = m.G0
	G = bB - 16
	m.G0 = G
	aC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aC) {
		goto w
	}
	if u(aC) < 1044816030 {
		l = d(1)
		goto d
	}
	b7 = Fn11982(m, k, d(0))
	a = m.M
	l = b7
d:
	m.G0 = G + 16
	*D(p.Add(a, v(u(b))+32)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bD = m.G0
	H = bD - 16
	m.G0 = H
	aD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(aD) {
		goto x
	}
	if u(aD) < 1044816030 {
		y = d(1)
		goto e
	}
	cc = Fn11982(m, n, d(0))
	a = m.M
	y = cc
e:
	m.G0 = H + 16
	*D(p.Add(a, v(u(b))+24)) = y
	o = base.F64_sub(b0, b1)
	bF = m.G0
	I = bF - 16
	m.G0 = I
	aE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aE) {
		goto y
	}
	if u(aE) < 1044816030 {
		x = d(1)
		goto f
	}
	ch = Fn11982(m, o, d(0))
	a = m.M
	x = ch
f:
	m.G0 = I + 16
	bH = m.G0
	K = bH - 16
	m.G0 = K
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto z
	}
	if u(aF) < 1045430272 {
		t = n
		goto g
	}
	cm = Fn11985(m, n, d(0), 0)
	a = m.M
	t = cm
g:
	m.G0 = K + 16
	bJ = m.G0
	L = bJ - 16
	m.G0 = L
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto A
	}
	if u(aG) < 1045430272 {
		c = o
		goto h
	}
	cr = Fn11985(m, o, d(0), 0)
	a = m.M
	c = cr
h:
	m.G0 = L + 16
	aT = base.F64_add(base.F64_mul(s, t), base.F64_mul(x, base.F64_mul(l, y)))
	if base.F64_lt(aT, d(-1)) != 0 {
		f = d(-1)
		goto p
	}
	if base.F64_gt(aT, d(1)) == 0 {
		f = aT
		goto p
	}
	f = d(1)
p:
	ac = base.I64_reinterpret_f64(f)
	W = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(W) < 1072693248 {
		goto B
	}
	if W+-1072693248|base.I32_wrap_i64(ac) != 0 {
		goto C
	}
	if -1 < ac {
		goto D
	}
	bf = d(3.141592653589793)
E:
	r = bf
m:
	bL = m.G0
	N = bL - 16
	m.G0 = N
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto F
	}
	if u(aH) < 1045430272 {
		z = r
		goto i
	}
	cw = Fn11985(m, r, d(0), 0)
	a = m.M
	z = cw
i:
	m.G0 = N + 16
	*D(p.Add(a, v(u(b))+16)) = z
	aI = 16
	bN = m.G0
	aJ = bN - aI
	m.G0 = aJ
	bO = Fn29441(m, b+aI, b+56, aJ+15)
	a = m.M
	m.G0 = aJ + aI
	if bO == 0 {
		goto G
	}
	if base.F64_ge(f, d(0)) == 0 {
		goto H
	}
	bb = 0
	*J(p.Add(a, v(u(l0))+8)) = bb
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bb
l:
	m.G0 = b + 64
	return
v:
	if !(u(aB) < 2146435072) {
		s = base.F64_sub(k, k)
		goto c
	}
	bA = Fn11984(m, k, F)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ae = *D(p.Add(a, u(F)))
	switch bA & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	b3 = Fn11985(m, ae, ad, 1)
	a = m.M
	s = b3
	goto c
K:
	b6 = Fn11982(m, ae, ad)
	a = m.M
	s = base.F64_neg(b6)
	goto c
J:
	b5 = Fn11985(m, ae, ad, 1)
	a = m.M
	s = base.F64_neg(b5)
	goto c
I:
	b4 = Fn11982(m, ae, ad)
	a = m.M
	s = b4
	goto c
w:
	if !(u(aC) < 2146435072) {
		l = base.F64_sub(k, k)
		goto d
	}
	bC = Fn11984(m, k, G)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ag = *D(p.Add(a, u(G)))
	switch bC & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	b8 = Fn11982(m, ag, af)
	a = m.M
	l = b8
	goto d
N:
	cb = Fn11985(m, ag, af, 1)
	a = m.M
	l = cb
	goto d
M:
	ca = Fn11982(m, ag, af)
	a = m.M
	l = base.F64_neg(ca)
	goto d
L:
	b9 = Fn11985(m, ag, af, 1)
	a = m.M
	l = base.F64_neg(b9)
	goto d
x:
	if !(u(aD) < 2146435072) {
		y = base.F64_sub(n, n)
		goto e
	}
	bE = Fn11984(m, n, H)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ai = *D(p.Add(a, u(H)))
	switch bE & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	cd = Fn11982(m, ai, ah)
	a = m.M
	y = cd
	goto e
Q:
	cg = Fn11985(m, ai, ah, 1)
	a = m.M
	y = cg
	goto e
P:
	cf = Fn11982(m, ai, ah)
	a = m.M
	y = base.F64_neg(cf)
	goto e
O:
	ce = Fn11985(m, ai, ah, 1)
	a = m.M
	y = base.F64_neg(ce)
	goto e
y:
	if !(u(aE) < 2146435072) {
		x = base.F64_sub(o, o)
		goto f
	}
	bG = Fn11984(m, o, I)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	ak = *D(p.Add(a, u(I)))
	switch bG & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	ci = Fn11982(m, ak, aj)
	a = m.M
	x = ci
	goto f
T:
	cl = Fn11985(m, ak, aj, 1)
	a = m.M
	x = cl
	goto f
S:
	ck = Fn11982(m, ak, aj)
	a = m.M
	x = base.F64_neg(ck)
	goto f
R:
	cj = Fn11985(m, ak, aj, 1)
	a = m.M
	x = base.F64_neg(cj)
	goto f
z:
	if !(u(aF) < 2146435072) {
		t = base.F64_sub(n, n)
		goto g
	}
	bI = Fn11984(m, n, K)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	am = *D(p.Add(a, u(K)))
	switch bI & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	cn = Fn11985(m, am, al, 1)
	a = m.M
	t = cn
	goto g
W:
	cq = Fn11982(m, am, al)
	a = m.M
	t = base.F64_neg(cq)
	goto g
V:
	cp = Fn11985(m, am, al, 1)
	a = m.M
	t = base.F64_neg(cp)
	goto g
U:
	co = Fn11982(m, am, al)
	a = m.M
	t = co
	goto g
A:
	if !(u(aG) < 2146435072) {
		c = base.F64_sub(o, o)
		goto h
	}
	bK = Fn11984(m, o, L)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ao = *D(p.Add(a, u(L)))
	switch bK & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	cs = Fn11985(m, ao, an, 1)
	a = m.M
	c = cs
	goto h
Z:
	cv = Fn11982(m, ao, an)
	a = m.M
	c = base.F64_neg(cv)
	goto h
Y:
	cu = Fn11985(m, ao, an, 1)
	a = m.M
	c = base.F64_neg(cu)
	goto h
X:
	ct = Fn11982(m, ao, an)
	a = m.M
	c = ct
	goto h
B:
	if 1071644671 < u(W) {
		goto aa
	}
	if u(W) < 1012924417 {
		bl = d(1.5707963267948966)
		goto q
	}
	w = base.F64_mul(f, f)
	r = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(f, base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), f), d(1.5707963267948966))
	goto m
C:
	r = base.F64_div(d(0), base.F64_sub(f, f))
	goto m
D:
	bf = d(0)
	goto E
q:
	r = bl
	goto m
aa:
	if !(-1 < ac) {
		bg = d(1)
		q = base.F64_mul(base.F64_add(f, bg), d(0.5))
		bh = base.F64_sqrt(q)
		bi = base.F64_sub(d(1.5707963267948966), base.F64_add(bh, base.F64_add(base.F64_mul(bh, base.F64_div(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bg))), d(-6.123233995736766e-17))))
		r = base.F64_add(bi, bi)
		goto m
	}
	bj = d(1)
	g = base.F64_mul(base.F64_sub(bj, f), d(0.5))
	aU = base.F64_sqrt(g)
	ap = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aU) & -4294967296)
	bk = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bj)), aU), base.F64_div(base.F64_sub(g, base.F64_mul(ap, ap)), base.F64_add(aU, ap))), ap)
	bl = base.F64_add(bk, bk)
	goto q
F:
	if !(u(aH) < 2146435072) {
		z = base.F64_sub(r, r)
		goto i
	}
	bM = Fn11984(m, r, N)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ar = *D(p.Add(a, u(N)))
	switch bM & 3 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	}
	cx = Fn11985(m, ar, aq, 1)
	a = m.M
	z = cx
	goto i
ad:
	cA = Fn11982(m, ar, aq)
	a = m.M
	z = base.F64_neg(cA)
	goto i
ac:
	cz = Fn11985(m, ar, aq, 1)
	a = m.M
	z = base.F64_neg(cz)
	goto i
ab:
	cy = Fn11982(m, ar, aq)
	a = m.M
	z = cy
	goto i
G:
	bm = base.F64_div(base.F64_sub(be, bZ), be)
	*J(p.Add(a, v(u(b))+8)) = 0
	bR = m.G0
	a3 = 16
	aL = bR - a3
	m.G0 = aL
	bS = Fn29441(m, b+24, b+56, aL+15)
	a = m.M
	m.G0 = aL + a3
	if bS == 0 {
		goto ae
	}
	aV = d(0)
	if base.F64_lt(t, aV) != 0 {
		goto af
	}
	aX = d(0)
	aY = aV
r:
	bV = m.G0
	a6 = 16
	aO = bV - a6
	m.G0 = aO
	bW = Fn29441(m, b+32, b+56, aO+15)
	a = m.M
	m.G0 = aO + a6
	if bW != 0 {
		bn = d(0)
		goto ag
	}
	aZ = *D(p.Add(a, v(u(b))+24))
	cL = *D(p.Add(a, v(u(b))+32))
	U = base.F64_sub(base.F64_mul(aZ, base.F64_div(s, cL)), base.F64_mul(t, x))
	if base.F64_eq(U, U)&base.F64_eq(c, c) != 0 {
		goto ah
	}
	h = base.F64_add(c, U)
a:
	E = base.F64_add(h, h)
	bX = m.G0
	R = bX - 16
	m.G0 = R
	aQ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(aQ) {
		goto ai
	}
	if u(aQ) < 1045430272 {
		B = E
		goto j
	}
	cQ = Fn11985(m, E, d(0), 0)
	a = m.M
	B = cQ
j:
	m.G0 = R + 16
	bn = base.F64_mul(base.F64_mul(base.F64_mul(bm, d(0.5)), base.F64_mul(aZ, aZ)), B)
ag:
	cV = *D(p.Add(a, v(u(b))+16))
	bo = base.F64_sub(base.F64_mul(bn, base.F64_div(r, cV)), aY)
	*D(p.Add(a, u(b))) = bo
	*D(p.Add(a, v(u(l0))+8)) = base.F64_sub(aX, bo)
	a9 = 8
	ba = l0 + a9
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	bp = *D(p.Add(a, u(b)))
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(b+a9)), 0, 8)))
	if base.F64_ge(cW, d(0)) == 0 {
		goto aj
	}
	if base.F64_ge(bp, d(0)) == 0 {
		goto ak
	}
	bq = d(0)
	if base.F64_lt(aw, bq) != 0 {
		ax = bq
		goto n
	}
o:
	goto l
H:
	bP = m.G0
	a2 = 16
	aK = bP - a2
	m.G0 = aK
	bQ = Fn29441(m, b+40, b+48, aK+15)
	a = m.M
	m.G0 = aK + a2
	if bQ == 0 {
		*J(p.Add(a, v(u(l0))+16)) = 4614256656552045848
		*J(p.Add(a, v(u(l0))+8)) = 0
		goto l
	}
	*J(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 4614256656552045848
	goto l
ae:
	cB = *D(p.Add(a, v(u(b))+24))
	S = base.F64_sub(base.F64_mul(l, base.F64_div(t, cB)), base.F64_mul(s, x))
	if base.F64_eq(S, S)&base.F64_eq(c, c) != 0 {
		goto al
	}
	e = base.F64_add(c, S)
b:
	*D(p.Add(a, v(u(b))+8)) = e
	C = base.F64_add(e, e)
	bT = m.G0
	P = bT - 16
	m.G0 = P
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto am
	}
	if u(aN) < 1045430272 {
		A = C
		goto k
	}
	cG = Fn11985(m, C, d(0), 0)
	a = m.M
	A = cG
k:
	m.G0 = P + 16
	aX = e
	aY = base.F64_mul(base.F64_mul(base.F64_mul(bm, d(0.5)), base.F64_mul(l, l)), A)
	goto r
af:
	*J(p.Add(a, v(u(b))+8)) = 4614256656552045848
	aX = d(3.141592653589793)
	aY = aV
	goto r
al:
	bc = base.I64_reinterpret_f64(S)
	aM = base.I32_wrap_i64(j(v(bc) >> 32))
	a4 = base.I32_wrap_i64(bc)
	if aM+-1072693248|a4 == 0 {
		cC = Fn11980(m, c)
		a = m.M
		e = cC
		goto b
	}
	a5 = i(u(aM)>>30) & 2
	aR = base.I64_reinterpret_f64(c)
	X = a5 | base.I32_wrap_i64(j(v(aR)>>63))
	O = base.I32_wrap_i64(j(v(aR)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aR) != 0 {
		goto an
	}
	switch X {
	default:
		aW = c
	case 2:
		goto ao
	case 3:
		goto ap
	}
s:
	e = aW
	goto b
an:
	Y = aM & 2147483647
	if Y|a4 != 0 {
		goto aq
	}
	e = base.F64_copysign(d(1.5707963267948966), c)
	goto b
ap:
	e = d(-3.141592653589793)
	goto b
ao:
	e = d(3.141592653589793)
	goto b
aq:
	if Y != 2146435072 {
		goto ar
	}
	if O == 2146435072 {
		cD = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826144, 8)))
		e = cD
		goto b
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826176, 8)))
	aW = cF
	goto s
ar:
	if O == 2146435072 {
		goto as
	}
	if u(O) <= u(Y+67108864) {
		goto at
	}
as:
	e = base.F64_copysign(d(1.5707963267948966), c)
	goto b
at:
	if a5 == 0 {
		goto au
	}
	if u(O+67108864) < u(Y) {
		T = d(0)
		goto av
	}
au:
	cE = Fn11980(m, base.F64_abs(base.F64_div(c, S)))
	a = m.M
	T = cE
av:
	switch X {
	default:
		aW = T
		goto s
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
	}
	e = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
ax:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto b
aw:
	e = base.F64_neg(T)
	goto b
am:
	if !(u(aN) < 2146435072) {
		A = base.F64_sub(C, C)
		goto k
	}
	bU = Fn11984(m, C, P)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	at = *D(p.Add(a, u(P)))
	switch bU & 3 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	cH = Fn11985(m, at, as, 1)
	a = m.M
	A = cH
	goto k
aA:
	cK = Fn11982(m, at, as)
	a = m.M
	A = base.F64_neg(cK)
	goto k
az:
	cJ = Fn11985(m, at, as, 1)
	a = m.M
	A = base.F64_neg(cJ)
	goto k
ay:
	cI = Fn11982(m, at, as)
	a = m.M
	A = cI
	goto k
ah:
	bd = base.I64_reinterpret_f64(U)
	aP = base.I32_wrap_i64(j(v(bd) >> 32))
	a7 = base.I32_wrap_i64(bd)
	if aP+-1072693248|a7 == 0 {
		cM = Fn11980(m, c)
		a = m.M
		h = cM
		goto a
	}
	a8 = i(u(aP)>>30) & 2
	aS = base.I64_reinterpret_f64(c)
	Z = a8 | base.I32_wrap_i64(j(v(aS)>>63))
	Q = base.I32_wrap_i64(j(v(aS)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(aS) != 0 {
		goto aB
	}
	switch Z {
	default:
		a0 = c
	case 2:
		goto aC
	case 3:
		goto aD
	}
t:
	h = a0
	goto a
aB:
	aa = aP & 2147483647
	if aa|a7 != 0 {
		goto aE
	}
	h = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aD:
	h = d(-3.141592653589793)
	goto a
aC:
	h = d(3.141592653589793)
	goto a
aE:
	if aa != 2146435072 {
		goto aF
	}
	if Q == 2146435072 {
		cN = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826144, 8)))
		h = cN
		goto a
	}
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826176, 8)))
	a0 = cP
	goto t
aF:
	if Q == 2146435072 {
		goto aG
	}
	if u(Q) <= u(aa+67108864) {
		goto aH
	}
aG:
	h = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aH:
	if a8 == 0 {
		goto aI
	}
	if u(Q+67108864) < u(aa) {
		V = d(0)
		goto aJ
	}
aI:
	cO = Fn11980(m, base.F64_abs(base.F64_div(c, U)))
	a = m.M
	V = cO
aJ:
	switch Z {
	default:
		a0 = V
		goto t
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
	}
	h = base.F64_add(base.F64_add(V, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aL:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(V, d(-1.2246467991473532e-16)))
	goto a
aK:
	h = base.F64_neg(V)
	goto a
ai:
	if !(u(aQ) < 2146435072) {
		B = base.F64_sub(E, E)
		goto j
	}
	bY = Fn11984(m, E, R)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	av = *D(p.Add(a, u(R)))
	switch bY & 3 {
	default:
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	}
	cR = Fn11985(m, av, au, 1)
	a = m.M
	B = cR
	goto j
aO:
	cU = Fn11982(m, av, au)
	a = m.M
	B = base.F64_neg(cU)
	goto j
aN:
	cT = Fn11985(m, av, au, 1)
	a = m.M
	B = base.F64_neg(cT)
	goto j
aM:
	cS = Fn11982(m, av, au)
	a = m.M
	B = cS
	goto j
n:
	*D(p.Add(a, u(ba))) = ax
	goto o
aj:
	if base.F64_le(bp, d(0)) == 0 {
		goto aP
	}
	bs = d(0)
	if base.F64_gt(aw, bs) != 0 {
		ax = bs
		goto n
	}
	goto o
ak:
	br = d(3.141592653589793)
	if base.F64_gt(aw, br) != 0 {
		ax = br
		goto n
	}
	goto o
aP:
	bt = d(-3.141592653589793)
	if base.F64_lt(aw, bt) == 0 {
		goto o
	}
	ax = bt
	goto n
}
func Fn40061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, b, g, B, k, e, l, r, f, C, s, E, n, F, G, H i
	var K, t, h, w, x, y, o, z, L, N, O, q, P, Q, R i
	var c, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad d
	_, _ = N, P
	A = m.G0
	b = A - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = c
	*J(p.Add(a, v(u(b))+88)) = c
	g = 10841320
	*I(p.Add(a, v(u(b))+80)) = g
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+56)) = g
	*J(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = g
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	*I(p.Add(a, v(u(b))+120)) = g
	*I(p.Add(a, v(u(b))+116)) = 0
	*J(p.Add(a, v(u(b))+108)) = 0
	Fn37562(m, b+108, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 2
	e = l1
	l = 1
c:
	r = e
d:
	f = r + 24
	if f != l2 {
		goto e
	}
	q = k
f:
	P = Fn29799(m, b+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	Fn40034(m, l0, l2+-48, l2+-24, b+32, b+8, l1+24, b+80, b+56, 1, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	m.G0 = b + 144
	return q
a:
	L = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn29799(m, b+108)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
b:
	return 0
h:
	n = l & 1
	if n != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+108))
	G = *I(p.Add(a, v(u(b))+112))
	Fn40034(m, l0, b+120, e, b+32, b+8, f, F, G+-24, 1, l3, l4, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, e, f, b+108, n, base.F64_eq(ad, d(0)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = S
	t = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = T
	h = *I(p.Add(a, v(u(b))+108))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = V
	w = *I(p.Add(a, v(u(b))+112))
	x = w + -16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = W
	y = w + -8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	o = 0
	if n == o {
		k = o
		e = f
		l = o
		goto c
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = Z
	aa = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = aa
	ab = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ab
	z = 0
	k = z
	e = f
	l = z
	goto c
e:
	Fn29814(m, b+108)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = Fn40028(m, e, f, l3, b+108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch s + -1 {
	case 0:
		q = s
		goto f
	case 1:
		r = f
		goto d
	default:
	}
	goto h
}
func Fn40077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, f, F, l, n, g, o, q, h, G, e, w, H, r, K i
	var L, N, O, x, k, y, z, A, s, B, P, Q, R, t, S, T i
	var U, C i
	var c, V, W, X, Y, Z, aa, ab, ac, ad, ae, af j
	var ag d
	_, _ = Q, S
	E = m.G0
	b = E - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = c
	*J(p.Add(a, v(u(b))+88)) = c
	f = 10841320
	*I(p.Add(a, v(u(b))+80)) = f
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+56)) = f
	*J(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = f
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+116)) = 0
	*J(p.Add(a, v(u(b))+108)) = 0
	Fn37562(m, b+108, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 2
	n = l1 + -24
	g = l1
	o = 1
c:
	q = g + -24
	h = n
d:
	if h != l2 {
		goto e
	}
	t = l
f:
	S = Fn29799(m, b+108)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if t != 0 {
		goto g
	}
	Fn40047(m, l0, l2+24, l2, b+32, b+8, l1+-48, b+80, b+56, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
g:
	m.G0 = b + 144
	return t
a:
	P = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn29799(m, b+108)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return 0
h:
	r = o & 1
	if r != 0 {
		goto i
	}
	K = *I(p.Add(a, v(u(b))+108))
	L = *I(p.Add(a, v(u(b))+112))
	Fn40047(m, l0, b+120, q, b+32, b+8, e, K, L+-24, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, q, e, b+108, r, base.F64_eq(ag, d(0)))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = -16
	V = *J(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = V
	C = -8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = W
	k = *I(p.Add(a, v(u(b))+108))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = Y
	y = *I(p.Add(a, v(u(b))+112))
	z = y + x
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = Z
	A = y + C
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = aa
	s = 0
	if r == s {
		l = s
		n = e
		g = h
		o = s
		goto c
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = ac
	ad = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ad
	ae = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ae
	B = 0
	l = B
	n = e
	g = h
	o = B
	goto c
e:
	Fn29814(m, b+108)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = h + -24
	w = Fn40028(m, q, e, l3, b+108)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		t = w
		goto f
	case 1:
		h = e
		goto d
	default:
	}
	goto h
}
func Fn40078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, b, g, B, k, e, l, r, f, C, s, E, n, F, G, H i
	var K, t, h, w, x, y, o, z, L, N, O, q, P, Q, R i
	var c, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad d
	_, _ = N, P
	A = m.G0
	b = A - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = c
	*J(p.Add(a, v(u(b))+88)) = c
	g = 10841320
	*I(p.Add(a, v(u(b))+80)) = g
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+56)) = g
	*J(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = g
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	*I(p.Add(a, v(u(b))+120)) = g
	*I(p.Add(a, v(u(b))+116)) = 0
	*J(p.Add(a, v(u(b))+108)) = 0
	Fn37562(m, b+108, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 2
	e = l1
	l = 1
c:
	r = e
d:
	f = r + 24
	if f != l2 {
		goto e
	}
	q = k
f:
	P = Fn29799(m, b+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	Fn40050(m, l0, l2+-48, l2+-24, b+32, b+8, l1+24, b+80, b+56, 1, l3, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	m.G0 = b + 144
	return q
a:
	L = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn29799(m, b+108)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
b:
	return 0
h:
	n = l & 1
	if n != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+108))
	G = *I(p.Add(a, v(u(b))+112))
	Fn40050(m, l0, b+120, e, b+32, b+8, f, F, G+-24, 1, l3, l4, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, e, f, b+108, n, base.F64_eq(ad, d(0)))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = S
	t = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = T
	h = *I(p.Add(a, v(u(b))+108))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = V
	w = *I(p.Add(a, v(u(b))+112))
	x = w + -16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = W
	y = w + -8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	o = 0
	if n == o {
		k = o
		e = f
		l = o
		goto c
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = Z
	aa = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = aa
	ab = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ab
	z = 0
	k = z
	e = f
	l = z
	goto c
e:
	Fn29814(m, b+108)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = Fn40028(m, e, f, l3, b+108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch s + -1 {
	case 0:
		q = s
		goto f
	case 1:
		r = f
		goto d
	default:
	}
	goto h
}
func Fn40081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, f, F, l, n, g, o, q, h, G, e, w, H, r, K i
	var L, N, O, x, k, y, z, A, s, B, P, Q, R, t, S, T i
	var U, C i
	var c, V, W, X, Y, Z, aa, ab, ac, ad, ae, af j
	var ag d
	_, _ = Q, S
	E = m.G0
	b = E - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = c
	*J(p.Add(a, v(u(b))+88)) = c
	f = 10841320
	*I(p.Add(a, v(u(b))+80)) = f
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+56)) = f
	*J(p.Add(a, v(u(b))+48)) = c
	*J(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+32)) = f
	*J(p.Add(a, v(u(b))+24)) = c
	*J(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+116)) = 0
	*J(p.Add(a, v(u(b))+108)) = 0
	Fn37562(m, b+108, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 2
	n = l1 + -24
	g = l1
	o = 1
c:
	q = g + -24
	h = n
d:
	if h != l2 {
		goto e
	}
	t = l
f:
	S = Fn29799(m, b+108)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if t != 0 {
		goto g
	}
	Fn40054(m, l0, l2+24, l2, b+32, b+8, l1+-48, b+80, b+56, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
g:
	m.G0 = b + 144
	return t
a:
	P = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn29799(m, b+108)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return 0
h:
	r = o & 1
	if r != 0 {
		goto i
	}
	K = *I(p.Add(a, v(u(b))+108))
	L = *I(p.Add(a, v(u(b))+112))
	Fn40054(m, l0, b+120, q, b+32, b+8, e, K, L+-24, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, q, e, b+108, r, base.F64_eq(ag, d(0)))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = -16
	V = *J(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = V
	C = -8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = W
	k = *I(p.Add(a, v(u(b))+108))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = Y
	y = *I(p.Add(a, v(u(b))+112))
	z = y + x
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = Z
	A = y + C
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = aa
	s = 0
	if r == s {
		l = s
		n = e
		g = h
		o = s
		goto c
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = ac
	ad = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = ad
	ae = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ae
	B = 0
	l = B
	n = e
	g = h
	o = B
	goto c
e:
	Fn29814(m, b+108)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = h + -24
	w = Fn40028(m, q, e, l3, b+108)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		t = w
		goto f
	case 1:
		h = e
		goto d
	default:
	}
	goto h
}
func Fn41959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aP, c, F, aQ, aR, aS, aT, aU, aV, w, aj, aW, aB, aX, x, ak i
	var aY, al, am, aZ, y, an, a0, G, a1, a2, a3, a4, a5, a6, z, ao i
	var a7, a8, A, ap, a9, ba, C, aq, bb, bc, E, ar, bd i
	var g, e, be, H, K, bf, bg, bh, bi, f, bj, aC, bk, L, N, bl d
	var bm, bn, bo, k, h, aD, aE, aF, aG, O, P, as, at, Q, bp, bq d
	var R, br, S, T, bs, bt, bu, bv, l, U, au, av, V, bw, bx, aw d
	var by, W, X, bz, bA, bB, bC, n, aH, aI, Y, Z, aJ, aK, bD, ax d
	var bE, s, bF, aa, ab, bG, bH, bI, bJ, o, ac, ay, az, ad, bK, bL d
	var aL, bM, ae, af, bN, bO, bP, bQ, q, aM, ag, aN, aA, aO, t, bR d
	var ah, ai, bS, bT, bU, bV, r d
	var bW, bX j
	_, _, _, _ = aT, aU, a4, a5
	aP = m.G0
	c = aP - 64
	m.G0 = c
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if base.F64_lt(base.F64_abs(base.F64_add(g, e)), d(1e-10)) == 0 {
		goto k
	}
	F = Fn41819(m, c, -21)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 377957122231
	*I(p.Add(a, v(u(c))+44)) = 562490
	*I(p.Add(a, v(u(c))+40)) = 247782
	Fn41820(m, F, c+40)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto l
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G0
	w = aV - 16
	m.G0 = w
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		goto n
	}
	if u(aj) < 1045430272 {
		f = g
		goto a
	}
	be = Fn11985(m, g, d(0), 0)
	a = m.M
	f = be
a:
	m.G0 = w + 16
	*D(p.Add(a, v(u(l1))+8)) = f
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	aB = base.F64_gt(bj, d(0))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 1))) = b(aB)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = f
	aC = base.F64_abs(base.F64_sub(g, e))
	aX = m.G0
	x = aX - 16
	m.G0 = x
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		goto o
	}
	if u(ak) < 1044816030 {
		k = d(1)
		goto b
	}
	bk = Fn11982(m, g, d(0))
	a = m.M
	k = bk
b:
	m.G0 = x + 16
	if aB == 0 {
		goto p
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	aD = base.F64_mul(h, h)
	aE = base.F64_mul(h, aD)
	*D(p.Add(a, v(u(c))+24)) = base.F64_mul(base.F64_add(base.F64_mul(h, d(-0.005696614583333333)), d(0.3645833333333333)), aE)
	*D(p.Add(a, v(u(c))+32)) = base.F64_mul(base.F64_mul(h, aE), d(0.3076171875))
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(aD, base.F64_sub(d(0.46875), base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.007120768229166667)), d(0.013020833333333334)))))
	aF = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(h, base.F64_sub(d(0.75), aF))
	*D(p.Add(a, u(c))) = base.F64_sub(d(1), base.F64_mul(h, base.F64_add(aF, d(0.25))))
	base.MemoryCopy(m, l1+64, c, i(40))
	aG = *D(p.Add(a, v(u(l0))+24))
	O = base.F64_div(k, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(base.F64_mul(aG, f), f))))
	al = l0 + 16
	am = l0 + 32
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	if base.F64_ge(as, d(1e-07)) == 0 {
		goto q
	}
	at = d(1)
	Q = base.F64_mul(as, P)
	bp = Fn9283(m, base.F64_div(base.F64_sub(at, Q), base.F64_add(Q, at)))
	a = m.M
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	R = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), as), bp), base.F64_div(P, base.F64_sub(at, base.F64_mul(Q, Q)))), bq)
r:
	if base.F64_ge(aC, d(1e-10)) == 0 {
		Y = f
		goto i
	}
	aZ = m.G0
	y = aZ - 16
	m.G0 = y
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto s
	}
	if u(an) < 1045430272 {
		l = e
		goto c
	}
	br = Fn11985(m, e, d(0), 0)
	a = m.M
	l = br
c:
	m.G0 = y + 16
	*D(p.Add(a, v(u(c))+56)) = l
	U = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	au = *D(p.Add(a, u(al)))
	if base.F64_ge(au, d(1e-07)) == 0 {
		goto t
	}
	av = d(1)
	V = base.F64_mul(au, U)
	bw = Fn9283(m, base.F64_div(base.F64_sub(av, V), base.F64_add(V, av)))
	a = m.M
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	aw = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), au), bw), base.F64_div(U, base.F64_sub(av, base.F64_mul(V, V)))), bx)
u:
	if base.F64_ne(aw, R) != 0 {
		goto v
	}
	G = Fn41819(m, c, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto h
	}
	*J(p.Add(a, v(u(c))+48)) = 326417514697
	*I(p.Add(a, v(u(c))+44)) = 562490
	*I(p.Add(a, v(u(c))+40)) = 247782
	Fn41820(m, G, c+40)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto w
	}
	goto m
h:
	return
l:
	aS = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 10891920
	aT = Fn8971(m, F+8)
	a = m.M
	aU = Fn8959(m, F)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto h
n:
	if !(u(aj) < 2146435072) {
		f = base.F64_sub(g, g)
		goto a
	}
	aW = Fn11984(m, g, w)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	K = *D(p.Add(a, u(w)))
	switch aW & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	bf = Fn11985(m, K, H, 1)
	a = m.M
	f = bf
	goto a
z:
	bi = Fn11982(m, K, H)
	a = m.M
	f = base.F64_neg(bi)
	goto a
y:
	bh = Fn11985(m, K, H, 1)
	a = m.M
	f = base.F64_neg(bh)
	goto a
x:
	bg = Fn11982(m, K, H)
	a = m.M
	f = bg
	goto a
o:
	if !(u(ak) < 2146435072) {
		k = base.F64_sub(g, g)
		goto b
	}
	aY = Fn11984(m, g, x)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	N = *D(p.Add(a, u(x)))
	switch aY & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	bl = Fn11982(m, N, L)
	a = m.M
	k = bl
	goto b
C:
	bo = Fn11985(m, N, L, 1)
	a = m.M
	k = bo
	goto b
B:
	bn = Fn11982(m, N, L)
	a = m.M
	k = base.F64_neg(bn)
	goto b
A:
	bm = Fn11985(m, N, L, 1)
	a = m.M
	k = base.F64_neg(bm)
	goto b
j:
	m.G0 = c + 64
	return
p:
	if base.F64_ge(aC, d(1e-10)) == 0 {
		ag = f
		goto D
	}
	ba = m.G0
	C = ba - 16
	m.G0 = C
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto E
	}
	if u(aq) < 1045430272 {
		q = e
		goto d
	}
	bM = Fn11985(m, e, d(0), 0)
	a = m.M
	q = bM
d:
	m.G0 = C + 16
	aM = base.F64_mul(base.F64_add(f, q), d(0.5))
	*D(p.Add(a, v(u(l1))+8)) = aM
	ag = aM
D:
	aN = base.F64_div(d(1), ag)
	*D(p.Add(a, v(u(l1))+24)) = aN
	aA = base.F64_add(ag, ag)
	*D(p.Add(a, v(u(l1))+32)) = aA
	aO = base.F64_add(base.F64_mul(k, k), base.F64_mul(f, aA))
	*D(p.Add(a, v(u(l1))+16)) = aO
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	bc = m.G0
	E = bc - 16
	m.G0 = E
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto F
	}
	if u(ar) < 1045430272 {
		r = t
		goto e
	}
	bR = Fn11985(m, t, d(0), 0)
	a = m.M
	r = bR
e:
	m.G0 = E + 16
	*D(p.Add(a, v(u(l1))+40)) = base.F64_mul(aN, base.F64_sqrt(base.F64_sub(aO, base.F64_mul(aA, r))))
	goto j
q:
	R = base.F64_add(P, P)
	goto r
i:
	Z = d(1)
	aJ = base.F64_div(Z, Y)
	*D(p.Add(a, v(u(l1))+24)) = aJ
	aK = base.F64_add(base.F64_mul(O, O), base.F64_mul(R, Y))
	*D(p.Add(a, v(u(l1))+16)) = aK
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	ax = *D(p.Add(a, v(u(l0))+16))
	bE = Fn9283(m, base.F64_div(base.F64_sub(Z, ax), base.F64_add(ax, Z)))
	a = m.M
	*D(p.Add(a, u(l1))) = base.F64_add(base.F64_div(base.F64_mul(base.F64_mul(bD, d(-0.5)), bE), ax), Z)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	a8 = m.G0
	A = a8 - 16
	m.G0 = A
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto G
	}
	if u(ap) < 1045430272 {
		o = s
		goto f
	}
	bF = Fn11985(m, s, d(0), 0)
	a = m.M
	o = bF
f:
	m.G0 = A + 16
	*D(p.Add(a, u(c))) = o
	ac = *D(p.Add(a, u(c)))
	ay = *D(p.Add(a, u(al)))
	if base.F64_ge(ay, d(1e-07)) == 0 {
		goto H
	}
	az = d(1)
	ad = base.F64_mul(ay, ac)
	bK = Fn9283(m, base.F64_div(base.F64_sub(az, ad), base.F64_add(ad, az)))
	a = m.M
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	aL = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), ay), bK), base.F64_div(ac, base.F64_sub(az, base.F64_mul(ad, ad)))), bL)
I:
	*D(p.Add(a, v(u(l1))+40)) = base.F64_mul(aJ, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_neg(Y), aL), aK)))
	goto j
s:
	if !(u(an) < 2146435072) {
		l = base.F64_sub(e, e)
		goto c
	}
	a0 = Fn11984(m, e, y)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	T = *D(p.Add(a, u(y)))
	switch a0 & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bs = Fn11985(m, T, S, 1)
	a = m.M
	l = bs
	goto c
L:
	bv = Fn11982(m, T, S)
	a = m.M
	l = base.F64_neg(bv)
	goto c
K:
	bu = Fn11985(m, T, S, 1)
	a = m.M
	l = base.F64_neg(bu)
	goto c
J:
	bt = Fn11982(m, T, S)
	a = m.M
	l = bt
	goto c
v:
	a6 = m.G0
	z = a6 - 16
	m.G0 = z
	ao = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ao) {
		goto M
	}
	if u(ao) < 1044816030 {
		n = d(1)
		goto g
	}
	by = Fn11982(m, e, d(0))
	a = m.M
	n = by
g:
	m.G0 = z + 16
	aH = base.F64_div(n, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(base.F64_mul(aG, l), l))))
	aI = base.F64_div(base.F64_sub(base.F64_mul(O, O), base.F64_mul(aH, aH)), base.F64_sub(aw, R))
	*D(p.Add(a, v(u(l1))+8)) = aI
	Y = aI
	goto i
t:
	aw = base.F64_add(U, U)
	goto u
w:
	a3 = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 10891920
	a4 = Fn8971(m, G+8)
	a = m.M
	a5 = Fn8959(m, G)
	a = m.M
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto h
M:
	if !(u(ao) < 2146435072) {
		n = base.F64_sub(e, e)
		goto g
	}
	a7 = Fn11984(m, e, z)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	X = *D(p.Add(a, u(z)))
	switch a7 & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bz = Fn11982(m, X, W)
	a = m.M
	n = bz
	goto g
P:
	bC = Fn11985(m, X, W, 1)
	a = m.M
	n = bC
	goto g
O:
	bB = Fn11982(m, X, W)
	a = m.M
	n = base.F64_neg(bB)
	goto g
N:
	bA = Fn11985(m, X, W, 1)
	a = m.M
	n = base.F64_neg(bA)
	goto g
G:
	if !(u(ap) < 2146435072) {
		o = base.F64_sub(s, s)
		goto f
	}
	a9 = Fn11984(m, s, A)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	ab = *D(p.Add(a, u(A)))
	switch a9 & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	bG = Fn11985(m, ab, aa, 1)
	a = m.M
	o = bG
	goto f
S:
	bJ = Fn11982(m, ab, aa)
	a = m.M
	o = base.F64_neg(bJ)
	goto f
R:
	bI = Fn11985(m, ab, aa, 1)
	a = m.M
	o = base.F64_neg(bI)
	goto f
Q:
	bH = Fn11982(m, ab, aa)
	a = m.M
	o = bH
	goto f
H:
	aL = base.F64_add(ac, ac)
	goto I
E:
	if !(u(aq) < 2146435072) {
		q = base.F64_sub(e, e)
		goto d
	}
	bb = Fn11984(m, e, C)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	af = *D(p.Add(a, u(C)))
	switch bb & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	bN = Fn11985(m, af, ae, 1)
	a = m.M
	q = bN
	goto d
V:
	bQ = Fn11982(m, af, ae)
	a = m.M
	q = base.F64_neg(bQ)
	goto d
U:
	bP = Fn11985(m, af, ae, 1)
	a = m.M
	q = base.F64_neg(bP)
	goto d
T:
	bO = Fn11982(m, af, ae)
	a = m.M
	q = bO
	goto d
F:
	if !(u(ar) < 2146435072) {
		r = base.F64_sub(t, t)
		goto e
	}
	bd = Fn11984(m, t, E)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	ai = *D(p.Add(a, u(E)))
	switch bd & 3 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	bS = Fn11985(m, ai, ah, 1)
	a = m.M
	r = bS
	goto e
Y:
	bV = Fn11982(m, ai, ah)
	a = m.M
	r = base.F64_neg(bV)
	goto e
X:
	bU = Fn11985(m, ai, ah, 1)
	a = m.M
	r = base.F64_neg(bU)
	goto e
W:
	bT = Fn11982(m, ai, ah)
	a = m.M
	r = bT
	goto e
}
func Fn42195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, f, an, aE, c, aF, t, aG, aH, aI, aJ, aK, aL, ao, aM, aN i
	var aO, w, aP, aQ, aR, aS, aT, aU, aV, aW, aX, L, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, z, g, a6, A, ac, a7, ap, a8, C, ad, a9, ba i
	var E, ae, bb, bc, F, af, bd, be, G, ag, bf, bg, H, ah, bh, bi i
	var K, ai, bj i
	var bk, bl, h, e, l, aq, ar, as, bm, N, O, bn, bo, bp, bq, k d
	var aj, at, br, P, Q, bs, bt, bu, bv, q, au, bw, bx, ak, by, bz d
	var bA, bB, av, bC, R, T, bD, bE, bF, bG, n, bH, U, V, bI, bJ d
	var bK, bL, s, bM, bN, al, bO, bP, bQ, bR, aw, ax, ay, o, bS, W d
	var X, bT, bU, bV, bW, r, bX, Y, Z, bY, bZ, b0, b1, x, b2, b3 d
	var am, b4, b5, b6, b7, b8, aa, ab, b9, ca, cb, cc, y, az, aA, aB d
	var cd, aC d
	var ce, cf, cg, ch, ci j
	_, _, _ = a1, a2, a4
	aD = m.G0
	f = aD - 64
	m.G0 = f
	an = Fn9012(m, 384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto j
	}
	c = Fn41958(m, an, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10913420
	t = Fn9646(m, f+8, 1071258)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bk = Fn41900(m, l1, t)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto k
	}
	ao = c + 296
	*D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = bk
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aM {
		goto l
	}
	aN = *I(p.Add(a, u(t)))
	aO = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
l:
	w = Fn9646(m, f+8, 1062904)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bl = Fn41900(m, l1, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = bl
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aV {
		goto n
	}
	aW = *I(p.Add(a, u(w)))
	aX = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
n:
	h = *D(p.Add(a, v(u(c))+296))
	e = *D(p.Add(a, v(u(c))+304))
	if base.F64_lt(base.F64_abs(base.F64_add(h, e)), d(1e-10)) == 0 {
		goto o
	}
	L = Fn41819(m, f+8, -21)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = 377957122185
	*I(p.Add(a, v(u(f))+52)) = 562082
	*I(p.Add(a, v(u(f))+48)) = 246940
	Fn41820(m, L, f+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = f + 8
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	aq = base.F64_mul(l, l)
	ar = base.F64_mul(l, aq)
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(l, d(-0.005696614583333333)), d(0.3645833333333333)), ar)
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8))) = base.F64_mul(base.F64_mul(l, ar), d(0.3076171875))
	*D(p.Add(a, v(u(z))+16)) = base.F64_mul(aq, base.F64_sub(d(0.46875), base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.007120768229166667)), d(0.013020833333333334)))))
	as = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(z))+8)) = base.F64_mul(l, base.F64_sub(d(0.75), as))
	*D(p.Add(a, u(z))) = base.F64_sub(d(1), base.F64_mul(l, base.F64_add(as, d(0.25))))
	g = c + 336
	base.MemoryCopy(m, g, f+8, i(40))
	a6 = m.G0
	A = a6 - 16
	m.G0 = A
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto q
	}
	if u(ac) < 1045430272 {
		k = h
		goto b
	}
	bm = Fn11985(m, h, d(0), 0)
	a = m.M
	k = bm
b:
	m.G0 = A + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = k
	aj = *D(p.Add(a, v(u(c))+32))
	ap = base.F64_gt(aj, d(0))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 1))) = b(ap)
	at = base.F64_abs(base.F64_sub(h, e))
	a8 = m.G0
	C = a8 - 16
	m.G0 = C
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto r
	}
	if u(ad) < 1044816030 {
		q = d(1)
		goto c
	}
	br = Fn11982(m, h, d(0))
	a = m.M
	q = br
c:
	m.G0 = C + 16
	if ap == 0 {
		goto s
	}
	au = base.F64_div(q, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(base.F64_mul(aj, k), k))))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	bx = *D(p.Add(a, u(ao)))
	ak = base.F64_mul(k, k)
	by = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	bz = *D(p.Add(a, v(u(g))+24))
	bA = *D(p.Add(a, v(u(g))+16))
	bB = *D(p.Add(a, v(u(g))+8))
	av = base.F64_sub(base.F64_mul(bw, bx), base.F64_mul(base.F64_mul(k, q), base.F64_add(base.F64_mul(ak, base.F64_add(base.F64_mul(ak, base.F64_add(base.F64_mul(ak, by), bz)), bA)), bB)))
	if base.F64_ge(at, d(1e-10)) == 0 {
		ax = k
		goto t
	}
	ba = m.G0
	E = ba - 16
	m.G0 = E
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto u
	}
	if u(ae) < 1045430272 {
		n = e
		goto d
	}
	bC = Fn11985(m, e, d(0), 0)
	a = m.M
	n = bC
d:
	m.G0 = E + 16
	bc = m.G0
	F = bc - 16
	m.G0 = F
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto v
	}
	if u(af) < 1044816030 {
		s = d(1)
		goto e
	}
	bH = Fn11982(m, e, d(0))
	a = m.M
	s = bH
e:
	m.G0 = F + 16
	bM = *D(p.Add(a, u(g)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8)))
	al = base.F64_mul(n, n)
	bO = *D(p.Add(a, v(u(g))+32))
	bP = *D(p.Add(a, v(u(g))+24))
	bQ = *D(p.Add(a, v(u(g))+16))
	bR = *D(p.Add(a, v(u(g))+8))
	aw = base.F64_div(base.F64_sub(au, base.F64_div(s, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(n, base.F64_mul(aj, n)))))), base.F64_sub(base.F64_sub(base.F64_mul(bM, bN), base.F64_mul(base.F64_mul(n, s), base.F64_add(base.F64_mul(al, base.F64_add(base.F64_mul(al, base.F64_add(base.F64_mul(al, bO), bP)), bQ)), bR))), av))
	*D(p.Add(a, v(u(c))+312)) = aw
	ax = aw
t:
	ay = base.F64_add(av, base.F64_div(au, ax))
	*D(p.Add(a, v(u(c))+328)) = ay
	o = *D(p.Add(a, v(u(c))+80))
	be = m.G0
	G = be - 16
	m.G0 = G
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto w
	}
	if u(ag) < 1045430272 {
		r = o
		goto f
	}
	bS = Fn11985(m, o, d(0), 0)
	a = m.M
	r = bS
f:
	m.G0 = G + 16
	bg = m.G0
	H = bg - 16
	m.G0 = H
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		goto x
	}
	if u(ah) < 1044816030 {
		x = d(1)
		goto g
	}
	bX = Fn11982(m, o, d(0))
	a = m.M
	x = bX
g:
	m.G0 = H + 16
	b2 = *D(p.Add(a, u(g)))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	am = base.F64_mul(r, r)
	b4 = *D(p.Add(a, v(u(g))+32))
	b5 = *D(p.Add(a, v(u(g))+24))
	b6 = *D(p.Add(a, v(u(g))+16))
	b7 = *D(p.Add(a, v(u(g))+8))
	aC = base.F64_sub(ay, base.F64_sub(base.F64_mul(b2, b3), base.F64_mul(base.F64_mul(r, x), base.F64_add(base.F64_mul(am, base.F64_add(base.F64_mul(am, base.F64_add(base.F64_mul(am, b4), b5)), b6)), b7))))
y:
	*I(p.Add(a, u(c))) = 10912956
	*D(p.Add(a, v(u(c))+320)) = aC
	m.G0 = f + 64
	return c
i:
	a5 = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, an, 384)
	a = m.M
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
j:
	return 0
a:
	a3 = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	a4 = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto i
k:
	aI = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aJ {
		goto z
	}
	aK = *I(p.Add(a, u(t)))
	aL = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
m:
	aR = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aS {
		goto A
	}
	aT = *I(p.Add(a, u(w)))
	aU = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
p:
	a0 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 10891920
	a1 = Fn8971(m, L+8)
	a = m.M
	a2 = Fn8959(m, L)
	a = m.M
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
q:
	if !(u(ac) < 2146435072) {
		k = base.F64_sub(h, h)
		goto b
	}
	a7 = Fn11984(m, h, A)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	O = *D(p.Add(a, u(A)))
	switch a7 & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	bn = Fn11985(m, O, N, 1)
	a = m.M
	k = bn
	goto b
D:
	bq = Fn11982(m, O, N)
	a = m.M
	k = base.F64_neg(bq)
	goto b
C:
	bp = Fn11985(m, O, N, 1)
	a = m.M
	k = base.F64_neg(bp)
	goto b
B:
	bo = Fn11982(m, O, N)
	a = m.M
	k = bo
	goto b
r:
	if !(u(ad) < 2146435072) {
		q = base.F64_sub(h, h)
		goto c
	}
	a9 = Fn11984(m, h, C)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	Q = *D(p.Add(a, u(C)))
	switch a9 & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	bs = Fn11982(m, Q, P)
	a = m.M
	q = bs
	goto c
G:
	bv = Fn11985(m, Q, P, 1)
	a = m.M
	q = bv
	goto c
F:
	bu = Fn11982(m, Q, P)
	a = m.M
	q = base.F64_neg(bu)
	goto c
E:
	bt = Fn11985(m, Q, P, 1)
	a = m.M
	q = base.F64_neg(bt)
	goto c
s:
	if base.F64_ge(at, d(1e-10)) == 0 {
		aA = k
		goto H
	}
	bi = m.G0
	K = bi - 16
	m.G0 = K
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto I
	}
	if u(ai) < 1044816030 {
		y = d(1)
		goto h
	}
	b8 = Fn11982(m, e, d(0))
	a = m.M
	y = b8
h:
	m.G0 = K + 16
	az = base.F64_div(base.F64_sub(q, y), base.F64_sub(e, h))
	*D(p.Add(a, v(u(c))+312)) = az
	aA = az
H:
	aB = base.F64_add(h, base.F64_div(q, aA))
	*D(p.Add(a, v(u(c))+328)) = aB
	cd = *D(p.Add(a, v(u(c))+80))
	aC = base.F64_sub(aB, cd)
	goto y
u:
	if !(u(ae) < 2146435072) {
		n = base.F64_sub(e, e)
		goto d
	}
	bb = Fn11984(m, e, E)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	T = *D(p.Add(a, u(E)))
	switch bb & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bD = Fn11985(m, T, R, 1)
	a = m.M
	n = bD
	goto d
L:
	bG = Fn11982(m, T, R)
	a = m.M
	n = base.F64_neg(bG)
	goto d
K:
	bF = Fn11985(m, T, R, 1)
	a = m.M
	n = base.F64_neg(bF)
	goto d
J:
	bE = Fn11982(m, T, R)
	a = m.M
	n = bE
	goto d
v:
	if !(u(af) < 2146435072) {
		s = base.F64_sub(e, e)
		goto e
	}
	bd = Fn11984(m, e, F)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	V = *D(p.Add(a, u(F)))
	switch bd & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bI = Fn11982(m, V, U)
	a = m.M
	s = bI
	goto e
O:
	bL = Fn11985(m, V, U, 1)
	a = m.M
	s = bL
	goto e
N:
	bK = Fn11982(m, V, U)
	a = m.M
	s = base.F64_neg(bK)
	goto e
M:
	bJ = Fn11985(m, V, U, 1)
	a = m.M
	s = base.F64_neg(bJ)
	goto e
w:
	if !(u(ag) < 2146435072) {
		r = base.F64_sub(o, o)
		goto f
	}
	bf = Fn11984(m, o, G)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	X = *D(p.Add(a, u(G)))
	switch bf & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	bT = Fn11985(m, X, W, 1)
	a = m.M
	r = bT
	goto f
R:
	bW = Fn11982(m, X, W)
	a = m.M
	r = base.F64_neg(bW)
	goto f
Q:
	bV = Fn11985(m, X, W, 1)
	a = m.M
	r = base.F64_neg(bV)
	goto f
P:
	bU = Fn11982(m, X, W)
	a = m.M
	r = bU
	goto f
x:
	if !(u(ah) < 2146435072) {
		x = base.F64_sub(o, o)
		goto g
	}
	bh = Fn11984(m, o, H)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	Z = *D(p.Add(a, u(H)))
	switch bh & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	bY = Fn11982(m, Z, Y)
	a = m.M
	x = bY
	goto g
U:
	b1 = Fn11985(m, Z, Y, 1)
	a = m.M
	x = b1
	goto g
T:
	b0 = Fn11982(m, Z, Y)
	a = m.M
	x = base.F64_neg(b0)
	goto g
S:
	bZ = Fn11985(m, Z, Y, 1)
	a = m.M
	x = base.F64_neg(bZ)
	goto g
I:
	if !(u(ai) < 2146435072) {
		y = base.F64_sub(e, e)
		goto h
	}
	bj = Fn11984(m, e, K)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ab = *D(p.Add(a, u(K)))
	switch bj & 3 {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	}
	b9 = Fn11982(m, ab, aa)
	a = m.M
	y = b9
	goto h
X:
	cc = Fn11985(m, ab, aa, 1)
	a = m.M
	y = cc
	goto h
W:
	cb = Fn11982(m, ab, aa)
	a = m.M
	y = base.F64_neg(cb)
	goto h
V:
	ca = Fn11985(m, ab, aa, 1)
	a = m.M
	y = base.F64_neg(ca)
	goto h
}
func Fn42245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, c, e, N, O, P, Q, R, T, U, V, W, g, X, Y, Z i
	var aa, ab, h, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, am, an i
	var ao, ap, y, aq, l, z, ar, n, as, at, k, au, av, aw, ax, ay i
	var az, o, aA, aB, aC, aD, q, aE, aF, aG, r, s, aH, aI, aJ, t i
	var w, aK, aL, aM i
	var A, aN, aO, aP, C, E, x, F, aQ, aR, G, H, K d
	var aS, aT, aU, aV, aW, aX, aY j
	_, _, _, _, _, _ = aa, ab, af, ag, ax, ay
	L = m.G0
	c = L - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	e = Fn9646(m, c+36, 341085)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = Fn41896(m, l0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = A
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < U {
		goto f
	}
	V = *I(p.Add(a, u(e)))
	W = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
f:
	if base.F64_le(A, d(0)) == 0 {
		goto g
	}
	g = Fn41819(m, c+36, -30)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 382252089616
	*I(p.Add(a, v(u(c))+24)) = 561838
	*I(p.Add(a, v(u(c))+20)) = 243026
	Fn41820(m, g, c+20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto h
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = c + 52
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aH {
		goto i
	}
	aI = *I(p.Add(a, u(s)))
	aJ = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))) = b(r)
	aO = *D(p.Add(a, u(l2)))
	aP = *D(p.Add(a, u(l1)))
	C = base.F64_div(aO, aP)
	*D(p.Add(a, v(u(l2))+40)) = C
	E = d(1)
	x = base.F64_add(C, E)
	*D(p.Add(a, v(u(l2))+32)) = x
	*D(p.Add(a, v(u(l2))+48)) = base.F64_add(base.F64_mul(x, x), d(-1))
	F = *D(p.Add(a, v(u(l1))+32))
	aQ = *D(p.Add(a, v(u(l1))+40))
	aR = *D(p.Add(a, v(u(l1))+24))
	t = base.F64_ne(aR, d(0))
	if t != 0 {
		goto j
	}
	G = E
k:
	*D(p.Add(a, v(u(l2))+24)) = G
	if t != 0 {
		goto l
	}
	H = d(1)
m:
	*D(p.Add(a, v(u(l2))+16)) = H
	if t != 0 {
		goto n
	}
	K = d(1)
o:
	*D(p.Add(a, v(u(l2))+8)) = K
	w = c + 8
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < aK {
		goto p
	}
	aL = *I(p.Add(a, u(w)))
	aM = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
p:
	m.G0 = c + 64
	return
q:
	r = 0
	goto b
a:
	aD = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = c + 8
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aE {
		goto r
	}
	aF = *I(p.Add(a, u(q)))
	aG = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return
e:
	P = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto s
	}
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
g:
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	if base.F64_eq(aN, d(0)) != 0 {
		goto t
	}
	h = Fn41819(m, c+36, -46)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 408021893395
	*I(p.Add(a, v(u(c))+24)) = 561838
	*I(p.Add(a, v(u(c))+20)) = 243026
	Fn41820(m, h, c+20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto u
	}
	goto c
h:
	Z = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	aa = Fn8971(m, g+8)
	a = m.M
	ab = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
t:
	f = Fn9646(m, c+36, 250856)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn41878(m, c+52, l0, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto v
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < an {
		goto w
	}
	ao = *I(p.Add(a, u(f)))
	ap = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
w:
	y = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if l < y {
		goto x
	}
	z = l
y:
	if z == 0 {
		r = y
		goto b
	}
	ar = *I(p.Add(a, v(u(c))+52))
	if l < 0 {
		goto z
	}
	n = c + 52
A:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if as != 0 {
		goto B
	}
	at = i(*B(p.Add(a, u(n))))
	switch at + -120 {
	case 0:
		r = 1
		goto b
	case 1:
		goto q
	default:
	}
B:
	k = Fn41819(m, c+36, -49)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	*J(p.Add(a, v(u(c))+28)) = 408021893363
	*I(p.Add(a, v(u(c))+24)) = 1475213
	*I(p.Add(a, v(u(c))+20)) = 243026
	Fn41820(m, k, c+20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto C
	}
	goto c
u:
	ae = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10891920
	af = Fn8971(m, h+8)
	a = m.M
	ag = Fn8959(m, h)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
v:
	aj = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ak {
		goto D
	}
	al = *I(p.Add(a, u(f)))
	am = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
x:
	z = aq
	goto y
z:
	n = ar
	goto A
d:
	az = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 52
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aA {
		goto E
	}
	aB = *I(p.Add(a, u(o)))
	aC = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
C:
	aw = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	ax = Fn8971(m, k+8)
	a = m.M
	ay = Fn8959(m, k)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto d
j:
	G = aQ
	goto k
l:
	H = F
	goto m
n:
	K = base.F64_sqrt(F)
	goto o
}
func Fn44223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, x, y, z, Z, aa, A, C, ab, ac, g, ad, ae, c, af, ag i
	var ah, ai, aj, D, ak, E, al, F, h, am, an, ao, k, ap, G, aq i
	var l, ar, n, K, as, L, at, au, N, av, O, aw, o, q, ax, d i
	var P, ay, az, aA, aB, aC, aD, e, Q, R, S, aE, aF, r, aG, aH i
	var aI, aJ, b, s, aK, T, aL, aM, aN, U, V, aO, aP, aQ, aR, aS i
	var aT, t, aU, aV, aW, aX, aY, aZ, f, w, W i
	var X j
	_ = ah
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	x = *I(p.Add(a, v(u(l0))+136))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 304, 4)))
	if z == 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	aa = *I(p.Add(a, v(u(y))+128))
	base.MemoryCopy(m, Z, aa, z)
i:
	A = 0
	C = Fn44204(m, l0, l1, l0+140, A, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 0 {
		b = C
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	g = *I(p.Add(a, v(u(l0))+136))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 444, 4)))
	if ac != ae {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if X&274877906944 == 0 {
		goto j
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 260, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, c, 33)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	U = *I(p.Add(a, v(u(l0))+136))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 44, 4)))
	if V != 0 {
		goto k
	}
	aO = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(U))+44)) = aO
k:
	aP = *I(p.Add(a, u(l0)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 104, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 44, 4))) = V
	t = aR
l:
	aU = Fn44220(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 108, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, l0, l1, Y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 344, 4))) = f + 260
	*I(p.Add(a, v(u(f))+340)) = f + 244
	if t != 0 {
		goto m
	}
	w = aU
n:
	if w != 0 {
		goto o
	}
	W = aY
p:
	return W
e:
	aK = *I(p.Add(a, v(u(l0))+136))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	m.T0[aM].(func(*base.Module, i, i, i))(m, T, s, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	t = s
	goto l
f:
	s = 120
	goto e
c:
	if b == 0 {
		goto b
	}
	if b == 134 {
		goto b
	}
	s = b
	goto e
a:
	return 0
d:
	G = Fn44222(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if G != 0 {
		b = G
		goto c
	}
	l = Fn44221(m, l0, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if l == 134 {
		goto f
	}
	if l != 0 {
		b = l
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if K&1 != 0 {
		goto q
	}
	as = *I(p.Add(a, v(u(l0))+292))
	L = *I(p.Add(a, v(u(l0))+136))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 444, 4)))
	if as != au {
		R = L
		goto r
	}
q:
	if K&64 == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if N == 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	O = *I(p.Add(a, v(u(l0))+136))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	o = av + 16
	q = 1
s:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aw+-4+ax<<2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if P == 0 {
		goto t
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	e = base.B2i32(ay&az != 0)
g:
	if u(N) <= u(q) {
		goto u
	}
	Q = 1
	if e&Q == 0 {
		o = o + 24
		q = q + Q
		goto s
	}
u:
	if e&1 == 0 {
		goto b
	}
	R = O
r:
	S = l0 + 156
	aE = Fn44224(m, R, S)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
h:
	r = Fn44221(m, l0, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if r != 0 {
		goto v
	}
	aH = *I(p.Add(a, v(u(l0))+136))
	aI = Fn44224(m, aH, S)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	goto h
j:
	if X&65536 == 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if aj == 0 {
		F = g
		h = c
		goto w
	}
	D = Fn14703(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D != 0 {
		b = D
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+136))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = E
	h = al
w:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 240, 4)))
	k = m.T0[ao].(func(*base.Module, i, i) i)(m, h, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if k != 134 {
		b = k
		goto c
	}
	goto f
t:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aA == 1 {
		aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
		e = aB
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 1690, 1))))
	e = aD
	goto g
x:
	b = r
	goto c
v:
	if r == 134 {
		goto h
	}
	goto x
m:
	w = t
	goto n
o:
	W = w
	goto p
}
func Fn45364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, c, Q, e, R, T, U, V, W, s, t, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, w, aO, aP, x, y, z, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, A, k, f, C, D, n, E, a0, o i
	var F, a1, a2, a3, a4, a5, a6, G, l, g, K, L, q, N, a7, r i
	var O, a8 i
	var a9, ba, bb, bc, bd j
	_, _, _, _ = aT, aX, a2, a5
	P = m.G0
	c = P - 3264
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3248, 4))) = 0
	*J(p.Add(a, v(u(c))+3240)) = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	e = Fn45978(m, c+3156, l1+8, l1+20, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	T = *I(p.Add(a, v(u(l1))+4))
	U = Fn45984(m, e, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	W = 1
	*B(p.Add(a, u(l0))) = b(W)
	s = *I(p.Add(a, v(u(c))+3240))
	t = *I(p.Add(a, v(u(c))+3244))
	X = base.I32_div_s(t-s, i(56))
	Fn45358(m, l0+4, s, t, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
g:
	a5 = Fn45979(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+68)) = c + 3240
	G = c + 68
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g == 0 {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if g == K {
		r = g
		O = l
		goto i
	}
	L = K
j:
	q = L + -56
	Fn45325(m, q)
	a = m.M
	if q != g {
		L = q
		goto j
	}
	N = *I(p.Add(a, u(G)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	r = a7
	O = N
i:
	*I(p.Add(a, v(u(l))+4)) = g
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Fn9018(m, r, a8-r)
	a = m.M
h:
	m.G0 = c + 3264
	return
k:
	a2 = Fn45976(m, c+68)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto l
	}
	goto g
c:
	aZ = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = c + 3240
	A = c + 68
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		goto m
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f == C {
		o = f
		F = k
		goto n
	}
	D = C
o:
	n = D + -56
	Fn45325(m, n)
	a = m.M
	if n != f {
		D = n
		goto o
	}
	E = *I(p.Add(a, u(A)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	o = a0
	F = E
n:
	*I(p.Add(a, v(u(k))+4)) = f
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9018(m, o, a1-o)
	a = m.M
m:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
d:
	return
b:
	aW = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn45979(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto c
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+aa*1200)), 100, 4)))
	*I(p.Add(a, v(u(c))+3152)) = 1
	ac = 0
	*H(p.Add(a, v(u(c))+76)) = h(ac)
	*J(p.Add(a, v(u(c))+68)) = 4294967296
	ad = Fn45974(m, c+68, ab, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto p
	}
q:
	base.MemoryFill(m, c+12, i(0), i(56))
	af = *I(p.Add(a, v(u(e))+12))
	ag = *I(p.Add(a, v(u(e))+72))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag*1200)), 100, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3252, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3256, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3260, 4))) = c + 3252
	a9 = *J(p.Add(a, v(u(c))+3256))
	*J(p.Add(a, u(c))) = a9
	Fn45359(m, c+12, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	Fn45360(m, c+3240, c+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	ay = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < ay {
		goto r
	}
	az = *I(p.Add(a, v(u(c))+56))
	aA = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, az, aA&2147483647)
	a = m.M
r:
	aB = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < aB {
		goto s
	}
	aC = *I(p.Add(a, v(u(c))+40))
	aD = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
s:
	aE = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aE {
		goto t
	}
	aF = *I(p.Add(a, v(u(c))+24))
	aG = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
t:
	aH = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aH {
		goto u
	}
	aI = *I(p.Add(a, v(u(c))+12))
	aJ = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
u:
	aK = Fn45977(m, c+68)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto q
	}
p:
	aM = Fn45976(m, c+68)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		x = 1
		goto v
	}
	w = 0
	aO = Fn45980(m, e, w, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	x = aO
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*B(p.Add(a, u(l0))) = b(x)
	y = *I(p.Add(a, v(u(c))+3240))
	z = *I(p.Add(a, v(u(c))+3244))
	aQ = base.I32_div_s(z-y, i(56))
	Fn45358(m, l0+4, y, z, aQ)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto k
	}
a:
	aS = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = Fn45976(m, c+68)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto w
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto b
e:
	al = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 12
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < am {
		goto x
	}
	an = *I(p.Add(a, v(u(d))+44))
	ao = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, an, ao&2147483647)
	a = m.M
x:
	ap = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < ap {
		goto y
	}
	aq = *I(p.Add(a, v(u(d))+28))
	ar = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
y:
	as = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < as {
		goto z
	}
	at = *I(p.Add(a, v(u(d))+12))
	au = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, at, au&2147483647)
	a = m.M
z:
	av = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < av {
		goto A
	}
	aw = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, b, g, X, Y, o, Z, y, z, c, q, h, d, r, aa, ab i
	var A, ac, ad, s, ae, af, ag, t, ah, ai, B, aj, ak, C, al, am i
	var D, E, F, an, ao, w, ap, aq, G, ar, as, e, at, au, av, aw i
	var ax, ay, az, aA, H, aB, aC, aD, aE, k, aF, aG, l, aH, K, aI i
	var L, aJ, aK, aL, aM, aN, aO, aP, N, aQ, aR, f, aS, x, O, aT i
	var aU, aV, aW, aX, P, aY, aZ, Q, a0, a1, a2, R, a3, a4, a5, a6 i
	var a7, a8, a9, ba, n, T, bb, U, V i
	var bc, bd, be j
	_, _, _ = aH, aJ, bb
	W = m.G0
	b = W - 32
	m.G0 = b
	g = Fn9478(m, l0)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 408, 4)))
	o = m.T0[Y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	z = *I(p.Add(a, u(o)))
	c = z
	q = z
e:
	if q == y {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = h + 32
	if h != 0 {
		goto f
	}
	r = 0
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-48)), 0, 4)))
	A = r + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	s = m.T0[ad].(func(*base.Module, i) i)(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if ag < 0 {
		goto h
	}
	t = s
i:
	ah = *I(p.Add(a, v(u(h))+32))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	B = r + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	C = m.T0[ak].(func(*base.Module, i) i)(m, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if D < 0 {
		goto j
	}
	E = D
k:
	F = 0
	if u(E) <= u(g+5) {
		w = F
		goto d
	}
	an = Fn9463(m, t, l0, g)
	a = m.M
	if an != 0 {
		w = F
		goto d
	}
	ao = Fn9463(m, t+g, 11021400, 5)
	a = m.M
	w = base.B2i32(ao == 0)
d:
	if w == 0 {
		goto l
	}
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+-48)), 0, 4)))
	G = l1 + aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 4)))
	e = m.T0[as].(func(*base.Module, i) i)(m, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if au < 0 {
		goto m
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = av
	bc = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = bc
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+-48)), 0, 4)))
	H = d + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	k = Fn16361(m, b+4, aD, g, -1, b+31)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	aH = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	K = k
p:
	aI = *I(p.Add(a, v(u(b))+8))
	if l < 0 {
		goto q
	}
	L = l
r:
	aJ = Fn12956(m, b+16, K, L)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto s
	}
	aO = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aO {
		goto t
	}
	aP = *I(p.Add(a, u(k)))
	Fn9058(m, aP)
	a = m.M
t:
	N = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if aR < N {
		goto u
	}
	f = b + 16
v:
	if f == 0 {
		x = N
		goto w
	}
	aS = Fn9478(m, f)
	a = m.M
	x = aS
w:
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i, i, i) i)(m, O, f, f+x, 64, b+4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = *I(p.Add(a, v(u(b))+4))
	P = base.B2i32(x != aV) | base.B2i32(aX != 0)
	if P != 1 {
		goto x
	}
	aY = *I(p.Add(a, v(u(b))+16))
	aZ = i(*S(p.Add(a, v(u(b))+27)))
	if aZ < 0 {
		goto y
	}
	Q = b + 16
z:
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 1059, 0, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
A:
	a9 = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < a9 {
		goto B
	}
	ba = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, ba)
	a = m.M
B:
	if P != 0 {
		goto c
	}
l:
	n = *I(p.Add(a, v(u(o))+4))
	T = c + 4
	bb = base.B2i32(c == n)
	if c == n {
		goto C
	}
	U = T
D:
	if c == n {
		goto E
	}
	V = T
F:
	c = V
	q = U
	goto e
a:
	return 0
c:
	m.G0 = b + 32
	return base.B2i32(q != y)
f:
	r = d
	goto g
h:
	t = af
	goto i
j:
	E = am
	goto k
m:
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+4))
	Fn16351(m, b+16, aw, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
b:
	a6 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < a7 {
		goto G
	}
	a8 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, a8)
	a = m.M
G:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
s:
	aL = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aM {
		goto H
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
H:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
o:
	K = aG
	goto p
q:
	L = aI
	goto r
u:
	f = aQ
	goto v
x:
	a1 = *I(p.Add(a, u(d)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-48)), 0, 4)))
	R = d + a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 4)))
	m.T0[a4].(func(*base.Module, i, i))(m, R, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto A
y:
	Q = aY
	goto z
C:
	U = n
	goto D
E:
	V = c
	goto F
}
func Fn46388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, h, k, K, L i
	var N, O, P, Q, d, R, T, U, n, V, o, W, X, Y, Z, q i
	var aa, ab, ac, ad, ae, af, c, ag, ah, ai, aj, ak, al, am, an, r i
	var ao, ap, s, aq, f, ar, as, at, au, av, aw, ax, ay, az, aA, l i
	var aB, aC, t, aD, aE, w, aF, g, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, e i
	var aV, aW, aX, aY, aZ, a0, a1 j
	_, _, _, _, _, _ = D, W, ae, ak, aJ, aT
	x = m.G0
	b = x - 64
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 148, 4)))
	aV = m.T0[z].(func(*base.Module, i) j)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if aV != 1 {
		goto f
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14840756, 4)))
	D = Fn23156(m, l2, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = B
c:
	m.G0 = b + 64
	return e
f:
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 148, 4)))
	aW = m.T0[G].(func(*base.Module, i) j)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if aW == -1 {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	k = 0
	base.MemoryFill(m, b+16, i(0), i(40))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(h))+184)) = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = K
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 148, 4)))
	aX = m.T0[N].(func(*base.Module, i) j)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		c = k
		goto b
	}
	P = Fn46966(m, h, aX, b+60)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		c = k
		goto b
	}
	if P != 0 {
		o = k
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if d != 0 {
		goto i
	}
	R = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 148, 4)))
	aY = m.T0[T].(func(*base.Module, i) j)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		c = k
		goto b
	}
	n = 0
	*J(p.Add(a, u(b))) = aY
	Fn52178(m, 3508, n, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		c = n
		goto b
	}
	o = n
h:
	W = Fn46843(m, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		c = o
		goto b
	}
	e = 1
	goto c
a:
	return 0
j:
	aQ = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	m.T0[aR].(func(*base.Module, i))(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn46843(m, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = 0
	goto c
g:
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-148)), 0, 4)))
	r = l1 + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 60, 4)))
	s = m.T0[ap].(func(*base.Module, i) i)(m, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	f = Fn11138(m, b+12, 439765)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 40, 4)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, s, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto k
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto l
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
l:
	l = 0
	if au == l {
		e = l
		goto c
	}
	aB = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-148)), 0, 4)))
	t = l1 + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 60, 4)))
	w = m.T0[aE].(func(*base.Module, i) i)(m, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	g = Fn11138(m, b+12, 439765)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 52, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i) i)(m, w, g, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto m
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aO {
		e = l
		goto c
	}
	aP = *I(p.Add(a, u(g)))
	Fn9058(m, aP)
	a = m.M
	e = l
	goto c
b:
	ag = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	ak = Fn46843(m, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	q = d + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		c = d
		goto b
	}
	ae = Fn12400(m, l2, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		c = d
		goto b
	}
	goto j
k:
	aw = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto o
	}
	ay = *I(p.Add(a, u(f)))
	Fn9058(m, ay)
	a = m.M
o:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
m:
	aL = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aM {
		goto p
	}
	aN = *I(p.Add(a, u(g)))
	Fn9058(m, aN)
	a = m.M
p:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
}
func Fn46802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, c, S, T, U, x, V, W, X, y, Y, k, z, f i
	var A, Z, B, e, C, aa, l, ab, D, ac, ad, ae, af, E, F, g i
	var G, H, ag, ah, ai, d, aj, ak, al, am, an, J, ao, ap, aq, ar i
	var as, at, au, av, aw, h, K, ax, ay, az, aA, aB, aC, aD, aE, n i
	var L, aF, aG, aH, aI, aJ, o, N, aK, aL, aM, aN, aO, aP, aQ, q i
	var O, aR, aS, aT, r, aU, s, t, P, aV, aW, w, aX, aY, aZ, a0 i
	var a1, a2, a3 i
	var a4, a5, a6, a7 j
	_, _, _, _, _ = at, av, aI, aX, a2
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn46828(m, b+64, R, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn51272(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn51702(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	x = Fn48549(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	y = m.T0[X].(func(*base.Module, i) i)(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	k = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if z == 0 {
		goto h
	}
	f = z
	A = k
l:
	Z = Fn25398(m, f+16, y)
	a = m.M
	B = base.I32_extend8_s(Z)
	if B < 0 {
		goto m
	}
	e = f
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(B)>>29)&4)), 0, 4)))
	if C != 0 {
		f = C
		A = e
		goto l
	}
	if e == k {
		goto h
	}
	aa = Fn25398(m, y, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aa) {
		l = e
		goto o
	}
h:
	l = k
o:
	if l != c+16 {
		goto p
	}
	D = 0
q:
	ac = Fn47146(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac != 0 {
		w = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	ae = Fn48002(m, D, l1, b+60)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+60))
	if ae != 0 {
		s = E
		t = 1
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(b))+56)) = F
	g = F
r:
	G = 0
	H = base.B2i32(g != G)
	if g == G {
		r = H
		goto f
	}
	*I(p.Add(a, v(u(b))+52)) = 0
	ag = Fn48549(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+132))
	d = Fn46828(m, b+4, ai, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn51272(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	Fn51702(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = Fn47146(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	if am != 0 {
		goto j
	}
	J = ag + 312
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i, i) i)(m, J, d, g, b+52)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq != 0 {
		goto j
	}
	av = Fn46829(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+52))
	if h == 0 {
		goto k
	}
	K = Fn8999(m, h, 10282852, 10282752, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = K
	if K != 0 {
		goto s
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
t:
	o = *I(p.Add(a, v(u(b))+4))
	N = 0
	*I(p.Add(a, v(u(b))+4)) = N
	if o == N {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	m.T0[aL].(func(*base.Module, i))(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
k:
	aN = *I(p.Add(a, v(u(b))+60))
	aO = Fn47997(m, aN, b+56)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		r = H
		goto f
	}
	aQ = *I(p.Add(a, v(u(b))+56))
	g = aQ
	goto r
c:
	a1 = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn46829(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
b:
	return 0
m:
	e = A
	goto n
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	D = ab
	goto q
a:
	aZ = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+60, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
e:
	aX = Fn46829(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.G0 = b + 112
	return w
i:
	P = 0
	*I(p.Add(a, v(u(b))+60)) = P
	if s == P {
		w = t
		goto e
	}
	aV = Fn47998(m, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9018(m, aV, 12)
	a = m.M
	w = t
	goto e
f:
	aU = *I(p.Add(a, v(u(b))+60))
	s = aU
	t = r
	goto i
g:
	r = 1
	goto f
u:
	q = *I(p.Add(a, v(u(b))+4))
	O = 0
	*I(p.Add(a, v(u(b))+4)) = O
	if q == O {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	m.T0[aS].(func(*base.Module, i))(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto g
v:
	if aC != 0 {
		goto u
	}
	goto t
j:
	aI = Fn46829(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
d:
	as = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
s:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, l2, b+4)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto v
	}
	aE = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = 0
	*I(p.Add(a, v(u(b))+4)) = L
	if n == L {
		goto w
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	m.T0[aG].(func(*base.Module, i))(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn46806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, c, S, T, U, x, V, W, X, y, Y, k, z, f i
	var A, Z, B, e, C, aa, l, ab, D, ac, ad, ae, af, E, F, g i
	var G, H, ag, ah, ai, d, aj, ak, al, am, an, J, ao, ap, aq, ar i
	var as, at, au, av, aw, h, K, ax, ay, az, aA, aB, aC, aD, aE, n i
	var L, aF, aG, aH, aI, aJ, o, N, aK, aL, aM, aN, aO, aP, aQ, q i
	var O, aR, aS, aT, r, aU, s, t, P, aV, aW, w, aX, aY, aZ, a0 i
	var a1, a2, a3 i
	var a4, a5, a6, a7 j
	_, _, _, _, _ = at, av, aI, aX, a2
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn46828(m, b+64, R, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn51272(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn51702(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	x = Fn48549(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	y = m.T0[X].(func(*base.Module, i) i)(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	k = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if z == 0 {
		goto h
	}
	f = z
	A = k
l:
	Z = Fn25398(m, f+16, y)
	a = m.M
	B = base.I32_extend8_s(Z)
	if B < 0 {
		goto m
	}
	e = f
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(B)>>29)&4)), 0, 4)))
	if C != 0 {
		f = C
		A = e
		goto l
	}
	if e == k {
		goto h
	}
	aa = Fn25398(m, y, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aa) {
		l = e
		goto o
	}
h:
	l = k
o:
	if l != c+16 {
		goto p
	}
	D = 0
q:
	ac = Fn47146(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac != 0 {
		w = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	ae = Fn48002(m, D, l1, b+60)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+60))
	if ae != 0 {
		s = E
		t = 1
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(b))+56)) = F
	g = F
r:
	G = 0
	H = base.B2i32(g != G)
	if g == G {
		r = H
		goto f
	}
	*I(p.Add(a, v(u(b))+52)) = 0
	ag = Fn48549(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+132))
	d = Fn46828(m, b+4, ai, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn51272(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	Fn51702(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = Fn47146(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	if am != 0 {
		goto j
	}
	J = ag + 312
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i, i) i)(m, J, d, g, b+52)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq != 0 {
		goto j
	}
	av = Fn46829(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+52))
	if h == 0 {
		goto k
	}
	K = Fn8999(m, h, 10282852, 10282788, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = K
	if K != 0 {
		goto s
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
t:
	o = *I(p.Add(a, v(u(b))+4))
	N = 0
	*I(p.Add(a, v(u(b))+4)) = N
	if o == N {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	m.T0[aL].(func(*base.Module, i))(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
k:
	aN = *I(p.Add(a, v(u(b))+60))
	aO = Fn47997(m, aN, b+56)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		r = H
		goto f
	}
	aQ = *I(p.Add(a, v(u(b))+56))
	g = aQ
	goto r
c:
	a1 = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn46829(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
b:
	return 0
m:
	e = A
	goto n
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	D = ab
	goto q
a:
	aZ = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+60, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
e:
	aX = Fn46829(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.G0 = b + 112
	return w
i:
	P = 0
	*I(p.Add(a, v(u(b))+60)) = P
	if s == P {
		w = t
		goto e
	}
	aV = Fn47998(m, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9018(m, aV, 12)
	a = m.M
	w = t
	goto e
f:
	aU = *I(p.Add(a, v(u(b))+60))
	s = aU
	t = r
	goto i
g:
	r = 1
	goto f
u:
	q = *I(p.Add(a, v(u(b))+4))
	O = 0
	*I(p.Add(a, v(u(b))+4)) = O
	if q == O {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	m.T0[aS].(func(*base.Module, i))(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto g
v:
	if aC != 0 {
		goto u
	}
	goto t
j:
	aI = Fn46829(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
d:
	as = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
s:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, l2, b+4)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto v
	}
	aE = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = 0
	*I(p.Add(a, v(u(b))+4)) = L
	if n == L {
		goto w
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	m.T0[aG].(func(*base.Module, i))(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn47126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, c, S, T, U, x, V, W, X, y, Y, k, z, f i
	var A, Z, B, e, C, aa, l, ab, D, ac, ad, ae, af, E, F, g i
	var G, H, ag, ah, ai, d, aj, ak, al, am, an, J, ao, ap, aq, ar i
	var as, at, au, av, aw, h, K, ax, ay, az, aA, aB, aC, aD, aE, n i
	var L, aF, aG, aH, aI, aJ, o, N, aK, aL, aM, aN, aO, aP, aQ, q i
	var O, aR, aS, aT, r, aU, s, t, P, aV, aW, w, aX, aY, aZ, a0 i
	var a1, a2, a3 i
	var a4, a5, a6, a7 j
	_, _, _, _, _ = at, av, aI, aX, a2
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn46828(m, b+64, R, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn51272(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn51702(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	x = Fn48549(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	y = m.T0[X].(func(*base.Module, i) i)(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	k = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if z == 0 {
		goto h
	}
	f = z
	A = k
l:
	Z = Fn25398(m, f+16, y)
	a = m.M
	B = base.I32_extend8_s(Z)
	if B < 0 {
		goto m
	}
	e = f
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(B)>>29)&4)), 0, 4)))
	if C != 0 {
		f = C
		A = e
		goto l
	}
	if e == k {
		goto h
	}
	aa = Fn25398(m, y, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aa) {
		l = e
		goto o
	}
h:
	l = k
o:
	if l != c+16 {
		goto p
	}
	D = 0
q:
	ac = Fn47146(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac != 0 {
		w = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	ae = Fn48002(m, D, l1, b+60)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+60))
	if ae != 0 {
		s = E
		t = 1
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(b))+56)) = F
	g = F
r:
	G = 0
	H = base.B2i32(g != G)
	if g == G {
		r = H
		goto f
	}
	*I(p.Add(a, v(u(b))+52)) = 0
	ag = Fn48549(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+132))
	d = Fn46828(m, b+4, ai, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn51272(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	Fn51702(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = Fn47146(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	if am != 0 {
		goto j
	}
	J = ag + 312
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i, i) i)(m, J, d, g, b+52)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq != 0 {
		goto j
	}
	av = Fn46829(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+52))
	if h == 0 {
		goto k
	}
	K = Fn8999(m, h, 10282852, 10282704, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = K
	if K != 0 {
		goto s
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
t:
	o = *I(p.Add(a, v(u(b))+4))
	N = 0
	*I(p.Add(a, v(u(b))+4)) = N
	if o == N {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	m.T0[aL].(func(*base.Module, i))(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
k:
	aN = *I(p.Add(a, v(u(b))+60))
	aO = Fn47997(m, aN, b+56)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		r = H
		goto f
	}
	aQ = *I(p.Add(a, v(u(b))+56))
	g = aQ
	goto r
c:
	a1 = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = Fn46829(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
b:
	return 0
m:
	e = A
	goto n
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	D = ab
	goto q
a:
	aZ = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+60, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
e:
	aX = Fn46829(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.G0 = b + 112
	return w
i:
	P = 0
	*I(p.Add(a, v(u(b))+60)) = P
	if s == P {
		w = t
		goto e
	}
	aV = Fn47998(m, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9018(m, aV, 12)
	a = m.M
	w = t
	goto e
f:
	aU = *I(p.Add(a, v(u(b))+60))
	s = aU
	t = r
	goto i
g:
	r = 1
	goto f
u:
	q = *I(p.Add(a, v(u(b))+4))
	O = 0
	*I(p.Add(a, v(u(b))+4)) = O
	if q == O {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	m.T0[aS].(func(*base.Module, i))(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto g
v:
	if aC != 0 {
		goto u
	}
	goto t
j:
	aI = Fn46829(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
d:
	as = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
s:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, l2, b+4)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto v
	}
	aE = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	L = 0
	*I(p.Add(a, v(u(b))+4)) = L
	if n == L {
		goto w
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	m.T0[aG].(func(*base.Module, i))(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn47848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, V, b, W, X, y, Y, z, Z, aa, ab, ac, o, A, ad, C i
	var D, ae, af, ag, ah, ai, aj, ak, al, E, am, an, c, ao, F, ap i
	var aq, ar, as, at, au, av, aw, G, ax, q, ay, az, H, aA, aB, J i
	var aC, r, K, g, L, aD, N, e, O, aE, P, aF, aG, aH, h, f i
	var aI, aJ, aK, aL, l, Q, aM, aN, aO, s, aP, aQ, aR, R, aS, aT i
	var T, aU, aV, aW, t, aX, aY, aZ, d, w, a0, a1, n i
	var a2, a3, a4 j
	_, _, _, _, _, _ = W, aa, aj, al, aV, a0
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	W = Fn47844(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA32(m, u(b), 24, 28))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	Y = i(*B(p.Add(a, base.MemoryEA32(m, 18388452, 0, 1))))
	if Y&15 != 0 {
		goto l
	}
	z = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Z == z {
		goto m
	}
l:
	aa = Fn9547(m, y, 0)
	a = m.M
m:
	ac = 0
	o = *I(p.Add(a, base.MemoryEA32(m, 0, 18388440, 18388444)))
	if o == ac {
		goto e
	}
	A = Fn46876(m, o+64, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	if A == o+68 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA32(m, u(A), 56, 60)))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA32(m, u(ae), 144, 148)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = ag
e:
	al = Fn9550(m, 18388452)
	a = m.M
	E = 0
	am = *I(p.Add(a, u(l4)))
	if am != 0 {
		n = E
		goto f
	}
	an = *I(p.Add(a, k[23]))
	if an < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = Fn48507(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA32(m, u(aq), 0, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn47144(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn47146(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		w = 1
		goto h
	}
	G = Fn48507(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	q = G + 312
	ay = *I(p.Add(a, base.MemoryEA32(m, u(G), 312, 316)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(ay+-60), 0, 4)))
	H = q + az
	aA = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA32(m, u(aA), 0, 4)))
	J = m.T0[aB].(func(*base.Module, i) i)(m, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	r = c + 16
	K = *I(p.Add(a, base.MemoryEA32(m, u(c+12), 4, 8)))
	if K == 0 {
		goto i
	}
	g = K
	L = r
o:
	aD = Fn25398(m, g+16, J)
	a = m.M
	N = base.I32_extend8_s(aD)
	if N < 0 {
		goto p
	}
	e = g
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(N)>>29)&4)), 0, 4)))
	if O != 0 {
		g = O
		L = e
		goto o
	}
	if e == r {
		goto i
	}
	aE = Fn25398(m, J, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aE) {
		P = e
		goto r
	}
i:
	P = r
r:
	aF = *I(p.Add(a, base.MemoryEA32(m, u(P), 28, 32)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = 0
	aG = Fn47999(m, aF, l1, b+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aG != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(aI), 56, 60)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	Q = Fn8999(m, l, 10282852, 11023136, -1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = Q
	if Q != 0 {
		d = f
		goto d
	}
	aN = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA32(m, u(aN), 20, 24)))
	s = m.T0[aO].(func(*base.Module, i) i)(m, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if aR < 0 {
		goto s
	}
	R = s
t:
	*I(p.Add(a, u(b))) = R
	Fn52178(m, 3506, 0, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aX = *I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA32(m, u(aX), 8, 12)))
	m.T0[aY].(func(*base.Module, i))(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	d = 1
d:
	if h == 0 {
		w = d
		goto h
	}
	Fn9018(m, h, 4)
	a = m.M
	w = d
h:
	a0 = Fn46829(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	ab = *I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928)))
	if ab < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn12971(m, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
b:
	aU = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn46829(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
p:
	e = L
	goto q
c:
	aT = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16)))
	if T == 0 {
		goto u
	}
	Fn9018(m, T, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
s:
	R = aQ
	goto t
}
func Fn47884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, V, b, W, X, y, Y, z, Z, aa, ab, ac, o, A, ad, C i
	var D, ae, af, ag, ah, ai, aj, ak, al, E, am, an, c, ao, F, ap i
	var aq, ar, as, at, au, av, aw, G, ax, q, ay, az, H, aA, aB, J i
	var aC, r, K, g, L, aD, N, e, O, aE, P, aF, aG, aH, h, f i
	var aI, aJ, aK, aL, l, Q, aM, aN, aO, s, aP, aQ, aR, R, aS, aT i
	var T, aU, aV, aW, t, aX, aY, aZ, d, w, a0, a1, n i
	var a2, a3, a4 j
	_, _, _, _, _, _ = W, aa, aj, al, aV, a0
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	W = Fn47844(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	Y = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if Y&15 != 0 {
		goto l
	}
	z = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Z == z {
		goto m
	}
l:
	aa = Fn9547(m, y, 0)
	a = m.M
m:
	ac = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18388428, 4)))
	if o == ac {
		goto e
	}
	A = Fn47014(m, o+64, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	if A == o+68 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 56, 4)))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 276, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = ag
e:
	al = Fn9550(m, 18388452)
	a = m.M
	E = 0
	am = *I(p.Add(a, u(l4)))
	if am != 0 {
		n = E
		goto f
	}
	an = *I(p.Add(a, k[23]))
	if an < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = Fn48421(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn47144(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn47146(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		w = 1
		goto h
	}
	G = Fn48421(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	q = G + 312
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 312, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-60)), 0, 4)))
	H = q + az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	J = m.T0[aB].(func(*base.Module, i) i)(m, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	r = c + 16
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if K == 0 {
		goto i
	}
	g = K
	L = r
o:
	aD = Fn25398(m, g+16, J)
	a = m.M
	N = base.I32_extend8_s(aD)
	if N < 0 {
		goto p
	}
	e = g
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(N)>>29)&4)), 0, 4)))
	if O != 0 {
		g = O
		L = e
		goto o
	}
	if e == r {
		goto i
	}
	aE = Fn25398(m, J, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aE) {
		P = e
		goto r
	}
i:
	P = r
r:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aG = Fn47999(m, aF, l1, b+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aG != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 56, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	Q = Fn8999(m, l, 10282852, 11026676, -1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = Q
	if Q != 0 {
		d = f
		goto d
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	s = m.T0[aO].(func(*base.Module, i) i)(m, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if aR < 0 {
		goto s
	}
	R = s
t:
	*I(p.Add(a, u(b))) = R
	Fn52178(m, 3506, 0, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	m.T0[aY].(func(*base.Module, i))(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	d = 1
d:
	if h == 0 {
		w = d
		goto h
	}
	Fn9018(m, h, 4)
	a = m.M
	w = d
h:
	a0 = Fn46829(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ab < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn12971(m, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
b:
	aU = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn46829(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
p:
	e = L
	goto q
c:
	aT = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if T == 0 {
		goto u
	}
	Fn9018(m, T, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
s:
	R = aQ
	goto t
}
func Fn47890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, V, b, W, X, y, Y, z, Z, aa, ab, ac, o, A, ad, C i
	var D, ae, af, ag, ah, ai, aj, ak, al, E, am, an, c, ao, F, ap i
	var aq, ar, as, at, au, av, aw, G, ax, q, ay, az, H, aA, aB, J i
	var aC, r, K, g, L, aD, N, e, O, aE, P, aF, aG, aH, h, f i
	var aI, aJ, aK, aL, l, Q, aM, aN, aO, s, aP, aQ, aR, R, aS, aT i
	var T, aU, aV, aW, t, aX, aY, aZ, d, w, a0, a1, n i
	var a2, a3, a4 j
	_, _, _, _, _, _ = W, aa, aj, al, aV, a0
	x = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	W = Fn47844(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	Y = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if Y&15 != 0 {
		goto l
	}
	z = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Z == z {
		goto m
	}
l:
	aa = Fn9547(m, y, 0)
	a = m.M
m:
	ac = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18388432, 4)))
	if o == ac {
		goto e
	}
	A = Fn47057(m, o+64, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	if A == o+68 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 80, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = ag
e:
	al = Fn9550(m, 18388452)
	a = m.M
	E = 0
	am = *I(p.Add(a, u(l4)))
	if am != 0 {
		n = E
		goto f
	}
	an = *I(p.Add(a, k[23]))
	if an < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = Fn48490(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn47144(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn47146(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		w = 1
		goto h
	}
	G = Fn48490(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	q = G + 312
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 312, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-60)), 0, 4)))
	H = q + az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	J = m.T0[aB].(func(*base.Module, i) i)(m, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	r = c + 16
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if K == 0 {
		goto i
	}
	g = K
	L = r
o:
	aD = Fn25398(m, g+16, J)
	a = m.M
	N = base.I32_extend8_s(aD)
	if N < 0 {
		goto p
	}
	e = g
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(N)>>29)&4)), 0, 4)))
	if O != 0 {
		g = O
		L = e
		goto o
	}
	if e == r {
		goto i
	}
	aE = Fn25398(m, J, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aE) {
		P = e
		goto r
	}
i:
	P = r
r:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aG = Fn47999(m, aF, l1, b+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aG != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 56, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	Q = Fn8999(m, l, 10282852, 11026712, -1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = Q
	if Q != 0 {
		d = f
		goto d
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	s = m.T0[aO].(func(*base.Module, i) i)(m, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if aR < 0 {
		goto s
	}
	R = s
t:
	*I(p.Add(a, u(b))) = R
	Fn52178(m, 3506, 0, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	m.T0[aY].(func(*base.Module, i))(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	d = 1
d:
	if h == 0 {
		w = d
		goto h
	}
	Fn9018(m, h, 4)
	a = m.M
	w = d
h:
	a0 = Fn46829(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ab < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn12971(m, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
b:
	aU = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn46829(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
p:
	e = L
	goto q
c:
	aT = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if T == 0 {
		goto u
	}
	Fn9018(m, T, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
s:
	R = aQ
	goto t
}
func Fn50715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, G, H, K, L, N, e, c, O, f, d, P i
	var Q j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8811
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8833
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 1036
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8818
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8819
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 176
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 184
	*I(p.Add(b, v(u(a))+12)) = 8617
	Fn50693(m, a+20, a+12)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 192
	*I(p.Add(b, v(u(a))+12)) = 8618
	Fn50693(m, a+20, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 200
	*I(p.Add(b, v(u(a))+12)) = 1026
	Fn50693(m, a+20, a+12)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 208
	*I(p.Add(b, v(u(a))+12)) = 1027
	Fn50693(m, a+20, a+12)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 216
	*I(p.Add(b, v(u(a))+12)) = 1028
	Fn50693(m, a+20, a+12)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 224
	*I(p.Add(b, v(u(a))+12)) = 1029
	Fn50693(m, a+20, a+12)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 232
	*I(p.Add(b, v(u(a))+12)) = 1030
	Fn50693(m, a+20, a+12)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 240
	*I(p.Add(b, v(u(a))+12)) = 1031
	Fn50693(m, a+20, a+12)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 248
	*I(p.Add(b, v(u(a))+12)) = 1032
	Fn50693(m, a+20, a+12)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 256
	*I(p.Add(b, v(u(a))+12)) = 1033
	Fn50693(m, a+20, a+12)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 264
	*I(p.Add(b, v(u(a))+12)) = 1034
	Fn50693(m, a+20, a+12)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 272
	*I(p.Add(b, v(u(a))+12)) = 1035
	Fn50693(m, a+20, a+12)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn50690(m, l0, l1, l2)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn50694(m, l1, l2, a+20)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	P = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, P-d)
	b = m.M
b:
	m.G0 = a + 32
	return G | K
a:
	N = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	O = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, O-c)
	b = m.M
c:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
}
func Fn50717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, G, H, K, L, N, e, c, O, f, d, P i
	var Q j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8811
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8833
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 1036
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8818
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8819
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 176
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 184
	*I(p.Add(b, v(u(a))+12)) = 8617
	Fn50693(m, a+20, a+12)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 192
	*I(p.Add(b, v(u(a))+12)) = 8618
	Fn50693(m, a+20, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 200
	*I(p.Add(b, v(u(a))+12)) = 1026
	Fn50693(m, a+20, a+12)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 208
	*I(p.Add(b, v(u(a))+12)) = 1027
	Fn50693(m, a+20, a+12)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 216
	*I(p.Add(b, v(u(a))+12)) = 1028
	Fn50693(m, a+20, a+12)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 224
	*I(p.Add(b, v(u(a))+12)) = 1029
	Fn50693(m, a+20, a+12)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 232
	*I(p.Add(b, v(u(a))+12)) = 1030
	Fn50693(m, a+20, a+12)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 240
	*I(p.Add(b, v(u(a))+12)) = 1031
	Fn50693(m, a+20, a+12)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 248
	*I(p.Add(b, v(u(a))+12)) = 1032
	Fn50693(m, a+20, a+12)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 256
	*I(p.Add(b, v(u(a))+12)) = 1033
	Fn50693(m, a+20, a+12)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 264
	*I(p.Add(b, v(u(a))+12)) = 1034
	Fn50693(m, a+20, a+12)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 272
	*I(p.Add(b, v(u(a))+12)) = 1035
	Fn50693(m, a+20, a+12)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn50690(m, l0, l1, l2)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn50694(m, l1, l2, a+20)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	P = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, P-d)
	b = m.M
b:
	m.G0 = a + 32
	return G | K
a:
	N = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	O = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, O-c)
	b = m.M
c:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
}
func Fn51205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aw, c, e, d, ax, W, k, ay, X, l, Y, az, aA, Z, aB, f i
	var aC, aa, ab, aD, n, aE, g, h, o, q, aF, ac, aG, r, aH, aI i
	var ad, aJ, s, aK, aL, aM, t, w, ae, aN, af, x, aO, aP, aQ, y i
	var ag, ah, aR, aS, aT, z, A, ai, aU, aj, C, aV, aW, aX, D, ak i
	var al, aY, aZ, a0, E, F, am, a1, an, G, a2, a3, a4, H, ao, a5 i
	var a6, a7, K, L, ap, a8, aq, N, a9, ba, bb, O, ar, bc, bd, be i
	var bf, bg, as, P, Q, at, bh, au, R, bi, bj, bk, T, av, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, U i
	var V, bz j
	_, _, _, _, _, _ = aC, bp, bs, bt, bu, bv
	aw = m.G0
	c = aw - 96
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	W = c + 12
	*I(p.Add(a, v(u(c))+16)) = W
l:
	k = 11089750
	ay = Fn51155(m, l4, W, l2, k, k, k)
	a = m.M
	if ay != 0 {
		goto l
	}
	X = 12
	l = d + X
	Y = c + X
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aA < 0 {
		goto m
	}
	Z = l
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aC = base.B2i32(f < 0)
	if f < 0 {
		goto o
	}
	aa = d
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aD = *I(p.Add(a, v(u(d))+4))
	if f < 0 {
		goto q
	}
	n = f
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = n
	h = ab
	o = Z
	q = aa
s:
	if g == 0 {
		goto t
	}
	if h == aE {
		goto c
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aF == ac {
		goto u
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aG != ac {
		goto c
	}
u:
	r = 1
	g = g + -1
	h = h + r
	o = o + r
	q = q + r
	goto s
d:
	m.G0 = c + 96
	return U
a:
	U = 0
	goto d
v:
	if base.B2i32(g == 0) == 0 {
		goto a
	}
	aH = Fn51206(m, c+16, d+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	if aJ == 0 {
		goto a
	}
w:
	s = 11089750
	aK = Fn51155(m, l4, c+12, l2, s, s, s)
	a = m.M
	if aK != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	aL = Fn51157(m, ad+16, c+12, l2, c+32, c+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL == 0 {
		goto a
	}
	t = c + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn51151(m, w, ae, aN)
	a = m.M
	af = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if x == aO {
		y = af
		goto f
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aP != aQ {
		y = af
		goto f
	}
	*I(p.Add(a, u(w))) = x + 1
	y = 0
f:
	if y != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	if ah == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = e + 16
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ah&-2)), 4, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i, i, i) i)(m, ag+20, c+12, l2, c+32, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS == 0 {
		goto a
	}
	z = c + 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn51151(m, A, ai, aU)
	a = m.M
	aj = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if C == aV {
		D = aj
		goto g
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aW != aX {
		D = aj
		goto g
	}
	*I(p.Add(a, u(A))) = C + 1
	D = 0
g:
	if D != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	if al == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = e + 192
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(al&-2)), 4, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i, i) i)(m, ak+20, c+12, l2, c+32, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		goto a
	}
	E = c + 16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	Fn51151(m, F, am, a1)
	a = m.M
	an = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if G == a2 {
		H = an
		goto h
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if a3 != a4 {
		H = an
		goto h
	}
	*I(p.Add(a, u(F))) = G + 1
	H = 0
h:
	if H != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	if a5 == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = e + 248
	a6 = Fn51208(m, ao+16, c+12, l2, c+32, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		goto a
	}
	K = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	Fn51151(m, L, ap, a8)
	a = m.M
	aq = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if N == a9 {
		O = aq
		goto i
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ba != bb {
		O = aq
		goto i
	}
	*I(p.Add(a, u(L))) = N + 1
	O = 0
i:
	if O != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	if bc == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = e + 304
	bd = Fn51209(m, ar+16, c+12, l2, c+32, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == 0 {
		goto a
	}
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = V
	bf = 0
	*B(p.Add(a, v(u(c))+32)) = b(bf)
	bg = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = bg
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l4
	*I(p.Add(a, v(u(c))+72)) = l3
	*I(p.Add(a, v(u(c))+68)) = l2
	*I(p.Add(a, v(u(c))+64)) = c + 60
	as = 64
	P = c + as
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	Fn51151(m, Q, at, bh)
	a = m.M
	au = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if R == bi {
		T = au
		goto j
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+as)), 0, 1))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bj != bk {
		T = au
		goto j
	}
	*I(p.Add(a, u(Q))) = R + 1
	T = 0
j:
	if T != 0 {
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	if bl == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 32
	bm = Fn51175(m, av+16, c+60, l2, c+84, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto k
	}
	if bm == 0 {
		goto e
	}
	bo = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+12)) = bo
	bp = Fn51176(m, e+340, c+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto k
	}
e:
	bu = Fn7946(m, c+48)
	a = m.M
	bv = Fn7946(m, c+36)
	a = m.M
	bw = Fn51206(m, c+16, d+76)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw != 0 {
		U = 0
		goto d
	}
	by = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = by
	U = 1
	goto d
m:
	Z = az
	goto n
o:
	aa = aB
	goto p
q:
	n = aD
	goto r
c:
	goto v
t:
	*I(p.Add(a, u(Y))) = ab + n
	goto c
b:
	return 0
k:
	br = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = Fn7946(m, c+48)
	a = m.M
	bt = Fn7946(m, c+36)
	a = m.M
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto b
}
func Fn51602(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, F, G, b, H, g, K, L, N, O, P, q, r, Q, s i
	var R, T, U, e, V, W, h, X, t, w, Y, x, Z, aa, ab, f i
	var ac, ad, k, ae, l, af, ag, ah, ai, aj, n, ak, al, am, an, ao i
	var y, z, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, A, aJ, aK, aL, aM, aN, aO, aP, aQ, B i
	var C, D, E i
	var aR, aS, aT, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2 j
	_, _, _, _ = R, Z, ar, aI
	c = m.G0
	d = Fn52206(m, 160, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 11106512
	b = Fn48790(m, d, 11105944, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, v(u(d))+32)) = 11105812
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11105600
	g = b + 36
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if K < 0 {
		goto j
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aR
	C = 44
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 4))) = L
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 11021644
	q = 52
	r = Fn48791(m, b+q, l0+q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 64
	R = Fn48792(m, b+s, l0+s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto l
	}
	h = b + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 11021644
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(b))+76)) = X
	t = 84
	w = Fn48791(m, b+t, l0+t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	x = 96
	Z = Fn48792(m, b+x, l0+x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	k = b + 80
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = ae
	l = b + 112
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	if af < 0 {
		goto n
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aU
	D = 120
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 4))) = ag
o:
	n = b + 124
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 135, 1))))
	if ak < 0 {
		goto p
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aV
	E = 132
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 4))) = al
q:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = o
	y = 136
	z = b + y
	Fn46250(m, z, l0+y, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto r
	}
i:
	if d != 0 {
		goto s
	}
	B = 0
t:
	return B
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
d:
	aQ = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto e
f:
	aH = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = 11105944
	A = *I(p.Add(a, base.MemoryEA(m, 11105944, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A+-24)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 11105944, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 4))) = aK
	aL = *I(p.Add(a, u(b)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-20)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, 11105944, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aM)), 0, 4))) = aN
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aO {
		goto u
	}
	aP = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aP)
	a = m.M
u:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto d
j:
	N = *I(p.Add(a, v(u(l0))+36))
	O = *I(p.Add(a, v(u(l0))+40))
	Fn16351(m, g, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	goto k
a:
	aE = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < aF {
		goto v
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aG)
	a = m.M
v:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto f
l:
	U = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if e == 0 {
		goto w
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46564(m, r, V)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46564(m, r, W)
	a = m.M
	Fn46582(m, e+16)
	a = m.M
	Fn9018(m, e, 40)
	a = m.M
w:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
b:
	aB = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11021644
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Fn46572(m, b+64, aC)
	a = m.M
	aD = *I(p.Add(a, v(u(h))+8))
	Fn46564(m, b+52, aD)
	a = m.M
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
m:
	ab = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if f == 0 {
		goto x
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46564(m, w, ac)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46564(m, w, ad)
	a = m.M
	Fn46582(m, f+16)
	a = m.M
	Fn9018(m, f, 40)
	a = m.M
x:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto b
g:
	ay = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11021644
	az = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	Fn46572(m, b+96, az)
	a = m.M
	aA = *I(p.Add(a, v(u(k))+8))
	Fn46564(m, b+84, aA)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
n:
	ah = *I(p.Add(a, v(u(l0))+112))
	ai = *I(p.Add(a, v(u(l0))+116))
	Fn16351(m, l, ah, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	goto o
c:
	av = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 123, 1))))
	if -1 < aw {
		goto y
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, ax)
	a = m.M
y:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto g
p:
	am = *I(p.Add(a, v(u(l0))+124))
	an = *I(p.Add(a, v(u(l0))+128))
	Fn16351(m, n, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto q
r:
	aq = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn51537(m, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 135, 1))))
	if -1 < at {
		goto z
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, au)
	a = m.M
z:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto c
s:
	B = d + 32
	goto t
}
func Fn52149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, j, k, c, s, l, d, t, w, g, n, e, x, h, o i
	var y, z, q, f i
	r = m.G0
	b = r - 16
	m.G0 = b
	j = (l2 + 7) & -8
	if u(j) < u(l1) {
		goto d
	}
	k = j
e:
	c = *I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24)))
	if c == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA32(m, u(l0), 24, 28)))
	l = c - s
	if u(c) < u(l) {
		goto f
	}
	d = l
g:
	if u(l1) <= u(d) {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 28, 29))))
	if t != 1 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA32(m, u(b), 0, 8))) = base.I64_extend_i32_u(c)
	Fn52178(m, 34, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	g = k
i:
	n = g + 8
	e = Fn52206(m, n, 1040)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	h = 0
	o = *I(p.Add(a, base.MemoryEA32(m, u(l0), 32, 36)))
	if o == h {
		f = h
		goto b
	}
	m.T0[o].(func(*base.Module))(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = h
b:
	m.G0 = b + 16
	return f
d:
	k = l1
	goto e
f:
	d = 0
	goto g
h:
	if u(d) < u(l2) {
		f = 0
		goto b
	}
	g = d
	goto i
a:
	return 0
j:
	*I(p.Add(a, base.MemoryEA32(m, u(e), 4, 8))) = e + n
	z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 24, 28)))
	*I(p.Add(a, v(u(l0))+24)) = z + g
	q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = i(u(q)>>1) + q
	f = e
	goto b
}
func Fn52870(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, ah, e, ai, aj, ak, f, g, al, h, C, c, d, D, E, l i
	var n i
	var am, an, ao, ap, aq, ar, as, at, au, F, o, G, av, H, K, L j
	var q, aw, N, O, P, Q, r, ax, R, S, ay, az, aA, aB, aC, aD j
	var aE, aF, aG, T, V, s, aH, W, X, t, aI, w, aJ, aK, x, aL j
	var Y, Z, aa, y, aM, ab, ac, ad, ae, z, aN, af, ag, A j
	_, _ = ah, al
	b = Fn9478(m, l0)
	a = m.M
	if u(b) < 15 {
		goto b
	}
	ah = 0
	am = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	ap = *J(p.Add(a, k[24]))
	aq = *J(p.Add(a, k[25]))
	ar = *J(p.Add(a, k[26]))
	as = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	at = *J(p.Add(a, k[27]))
	au = *J(p.Add(a, k[28]))
	F = 0
	o = F
	e = 14870720
	G = F
c:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(am^an^ao^ap^aq^ar^as^at^au)>>(uint(o)%64)))&255<<6)), 0, 8)))
	H = av ^ G
	K = o + 8
	if K != 64 {
		o = K
		e = e + 8
		G = H
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, l0+8, b+-8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	L = 0
	q = 0
	f = 14870720
e:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(H)>>(uint(q)%64)))&255<<6)), 0, 8)))
	N = aw ^ L
	O = q + 8
	if O != 64 {
		L = N
		q = O
		f = f + 8
		goto e
	}
	P = 0
	Q = P
	g = 14870720
	r = P
f:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(g+base.I32_wrap_i64(j(v(N^base.I64_extend_i32_u(aj))>>(uint(r)%64)))&255<<6)), 0, 8)))
	R = ax ^ Q
	S = r + 8
	if S != 64 {
		Q = R
		g = g + 8
		r = S
		goto f
	}
	A = R
a:
	return A
b:
	if 8 <= u(b) {
		goto g
	}
	t = -6002749292947317447
	c = 0
h:
	if b&7 == 0 {
		A = t
		goto a
	}
	if b&4 != 0 {
		goto i
	}
	d = c
	w = 0
j:
	if b&2 == 0 {
		E = d
		x = w
		goto k
	}
	D = l0 + d
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	E = d + 2
	x = aJ<<8 | aK<<16 | w
k:
	if b&1 == 0 {
		Y = x
		goto l
	}
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 1))))
	Y = x | aL
l:
	Z = 0
	aa = Z
	l = 14870720
	y = Z
m:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(t)>>(uint(y)%64)))&255<<6)), 0, 8)))
	ab = aM ^ aa
	ac = y + 8
	if ac != 64 {
		aa = ab
		l = l + 8
		y = ac
		goto m
	}
	ad = 0
	ae = ad
	n = 14870720
	z = ad
n:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(ab^Y)>>(uint(z)%64)))&255<<6)), 0, 8)))
	af = aN ^ ae
	ag = z + 8
	if ag != 64 {
		ae = af
		n = n + 8
		z = ag
		goto n
	}
	A = af
	goto a
d:
	return 0
g:
	al = 0
	ay = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aA = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aB = *J(p.Add(a, k[24]))
	aC = *J(p.Add(a, k[25]))
	aD = *J(p.Add(a, k[26]))
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aF = *J(p.Add(a, k[27]))
	aG = *J(p.Add(a, k[28]))
	T = 0
	V = T
	h = 14870720
	s = T
o:
	C = 8
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(j(v(ay^az^aA^aB^aC^aD^aE^aF^aG)>>(uint(s)%64)))&255<<6)), 0, 8)))
	W = aH ^ V
	X = s + 8
	if X != 64 {
		V = W
		h = h + C
		s = X
		goto o
	}
	t = W
	c = C
	goto h
i:
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))))
	d = c | 4
	w = aI << 24
	goto j
}
func Fn52898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ax, c, A, R, ay, S, n, T, C, V, W, az, aA, D, E, s i
	var f, aB, aC, aD, F, g, t, aE, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, G, aF, ai, aG, aH, aj, h, ak, w, x, o, d, K i
	var l, al, aI, am, q, y, an, ao, aJ, ap, aq, z, L, ar, aK, as i
	var aL, r, at, aM, N, au, aN, aO, aP, aQ, aR, O, aS, aT, P, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, av, a5, a6, e, a7, a8 i
	var a9, ba, aw, bb i
	var bc, Q, bd j
	_ = aS
	ax = m.G0
	c = ax - 32
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if A != 10 {
		goto k
	}
	R = 0
	Fn52178(m, 3142, R, R)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
d:
	m.G0 = c + 32
	return base.B2i32(A != 10)
k:
	if A != 6 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = -1
	S = 0
	*B(p.Add(a, v(u(l3))+4)) = b(S)
	*I(p.Add(a, u(l3))) = S
	goto d
b:
	return 0
l:
	n = *I(p.Add(a, v(u(l0))+8))
	if n == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = -3
		T = 0
		*B(p.Add(a, v(u(l3))+4)) = b(T)
		*I(p.Add(a, u(l3))) = T
		goto d
	}
	if l1 != 0 {
		f = l1
		goto m
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	bc = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(V)+24) <= v(bc) {
		D = V
		E = C
		goto n
	}
	W = Fn59052(m, l5, 24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	D = aA
	E = W
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4))) = D + 24
	s = E + D
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = Q
	f = s
m:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(n) <= u(aB) {
		goto o
	}
	Fn54522(m, f, n, 0, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
o:
	*I(p.Add(a, v(u(f))+12)) = n
	aD = *I(p.Add(a, v(u(f))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 228, 4)))
	g = *I(p.Add(a, v(u(l2))+96))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 1))))
	switch F + -245 {
	case 0, 4, 5, 6, 7, 10:
		aj = 0
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 8, 9:
		goto t
	default:
	}
	switch F + -15 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
t:
	aH = Fn11093(m, F, g)
	a = m.M
	aj = aH
p:
	h = aj
c:
	ak = 0
	w = ak
	x = ak
	o = aD
	d = h
w:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))))
	l = c + 8
	al = *I(p.Add(a, v(u(l0))+8))
	if u(x) < u(al) {
		goto x
	}
	aI = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))) = b(aI)
	*I(p.Add(a, u(l))) = 0
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if N != 6 {
		goto y
	}
	*I(p.Add(a, v(u(l3))+8)) = -1
	au = 0
	*B(p.Add(a, v(u(l3))+4)) = b(au)
	*I(p.Add(a, u(l3))) = au
	e = d
a:
	a7 = *I(p.Add(a, u(f)))
	a8 = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+w)), 0, 4))) = a8
	a9 = *I(p.Add(a, v(u(f))+4))
	ba = *I(p.Add(a, v(u(l3))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+w)), 0, 4))) = ba
	aw = x + 1
	if n != aw {
		w = w + 4
		x = aw
		o = o + 8
		d = e
		goto w
	}
	*I(p.Add(a, v(u(l3))+8)) = -4
	bb = 0
	*B(p.Add(a, v(u(l3))+4)) = b(bb)
	*I(p.Add(a, u(l3))) = f
	goto d
q:
	aa = 0
	ab = g - base.B2i32(t != aa) - base.B2i32(g != aa)&(aE^1)
	ac = 65
	if u(ab) < u(ac) {
		goto z
	}
	ad = ac
A:
	ae = ad - t
	af = 9
	ag = base.I32_div_s(ae, af)
	ah = -9
	G = 2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u((ag*ah+ae)<<(uint(G)%32)+i(k[29]))), 0, 4)))
	ai = base.I32_div_s(t, af)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u((ai*ah+t)<<(uint(G)%32)+i(k[29]))), 0, 4)))
	h = aF + (ag+ai)<<(uint(G)%32) + aG
	goto c
v:
	h = i(u(g)>>3) + base.B2i32(g&7 != 0)
	goto c
s:
	X = 8
	Y = base.I32_div_s(i(7), X)
	if 4 < u(Y) {
		goto B
	}
	Z = Y
C:
	h = Z
	goto c
r:
	h = 1
	goto c
u:
	h = g
	goto c
B:
	Z = X
	goto C
z:
	ad = ab
	goto A
x:
	am = *I(p.Add(a, u(l0)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if q != 0 {
		goto D
	}
	y = 3
E:
	if q != 0 {
		goto F
	}
	an = 4
G:
	if q != 0 {
		goto H
	}
	ao = 4
I:
	aJ = i(*B(p.Add(a, v(u(l0))+20)))
	if aJ != 0 {
		goto J
	}
	ap = ao * al
K:
	aq = y*x + an + ap
	z = am + aq
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	switch L + -4 {
	case 0, 1, 2:
		goto f
	case 3, 4:
		goto L
	default:
	}
	ar = z + 1
	if q == 0 {
		as = ar
		goto g
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	r = aK
M:
	at = *I(p.Add(a, v(u(l0))+12))
	if u(at) < u(r) {
		goto N
	}
	if u(aq+y) <= u(r) {
		goto O
	}
N:
	aM = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))) = b(aM)
	*I(p.Add(a, u(l))) = 0
	goto e
g:
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	r = aL
	goto M
f:
	Fn28795(m, l, L, z+1, y+-1)
	a = m.M
	goto e
L:
	if q != 0 {
		goto f
	}
	as = z + 1
	goto g
D:
	y = 5
	goto E
F:
	an = 8
	goto G
H:
	ao = 6
	goto I
J:
	ap = 0
	goto K
O:
	Fn28796(m, l, L, am+r, at-r)
	a = m.M
	goto e
y:
	switch K + -1 {
	case 0, 1:
		goto h
	case 2, 3, 4:
		goto P
	case 5:
		goto Q
	default:
	}
	if K == 12 {
		goto h
	}
P:
	if 1 < u(K+-3) {
		e = d
		goto a
	}
	if N != 9 {
		e = d
		goto a
	}
	P = *I(p.Add(a, v(u(c))+24))
	switch P + -7 {
	case 0, 3, 4, 5:
		goto R
	case 1, 2, 6, 7:
		e = d
		goto a
	case 8:
		goto S
	default:
	}
	if P != 246 {
		e = d
		goto a
	}
	aU = 0
	*B(p.Add(a, v(u(l3))+4)) = b(aU)
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 17, 2))))
	*I(p.Add(a, v(u(l3))+8)) = aV
	aW = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(l3))) = aW + 2
	e = d
	goto a
h:
	av = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(l3))+8)) = av
	a5 = 0
	*B(p.Add(a, v(u(l3))+4)) = b(a5)
	a6 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(l3))) = a6
	e = av
	goto a
Q:
	if N != 9 {
		goto T
	}
	aN = *I(p.Add(a, v(u(c))+24))
	switch aN + -7 {
	case 0, 4, 5:
		O = 0
		goto i
	default:
	case 3:
		goto U
	}
	aR = *I(p.Add(a, v(u(c))+8))
	O = aR
i:
	aS = Fn58084(m, l3, o, 1, O, d, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = d
	goto a
j:
	O = c
	goto i
T:
	bd = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bd
	goto j
U:
	aO = *I(p.Add(a, v(u(c))+8))
	aP = i(*B(p.Add(a, v(u(l2))+232)))
	Fn28882(m, aO, 10, c, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto j
S:
	a2 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(l3))+8)) = a2
	a3 = 0
	*B(p.Add(a, v(u(l3))+4)) = b(a3)
	a4 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(l3))) = a4
	e = d
	goto a
R:
	aX = *I(p.Add(a, v(u(c))+8))
	aY = i(*B(p.Add(a, v(u(l2))+232)))
	Fn28882(m, aX, P, o, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = 0
	*B(p.Add(a, v(u(l3))+4)) = b(a0)
	*I(p.Add(a, u(l3))) = o
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 17, 2))))
	*I(p.Add(a, v(u(l3))+8)) = a1
	e = d
	goto a
}
func Fn53612(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, ah, e, ai, aj, ak, f, g, al, h, C, c, d, D, E, l i
	var n i
	var am, an, ao, ap, aq, ar, as, at, au, F, o, G, av, H, K, L j
	var q, aw, N, O, P, Q, r, ax, R, S, ay, az, aA, aB, aC, aD j
	var aE, aF, aG, T, V, s, aH, W, X, t, aI, w, aJ, aK, x, aL j
	var Y, Z, aa, y, aM, ab, ac, ad, ae, z, aN, af, ag, A j
	_, _ = ah, al
	b = Fn9478(m, l0)
	a = m.M
	if u(b) < 15 {
		goto b
	}
	ah = 0
	am = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	ap = *J(p.Add(a, k[24]))
	aq = *J(p.Add(a, k[25]))
	ar = *J(p.Add(a, k[26]))
	as = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	at = *J(p.Add(a, k[27]))
	au = *J(p.Add(a, k[28]))
	F = 0
	o = F
	e = 14870720
	G = F
c:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(am^an^ao^ap^aq^ar^as^at^au)>>(uint(o)%64)))&255<<6)), 0, 8)))
	H = av ^ G
	K = o + 8
	if K != 64 {
		o = K
		e = e + 8
		G = H
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, l0+8, b+-8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	L = 0
	q = 0
	f = 14870720
e:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(H)>>(uint(q)%64)))&255<<6)), 0, 8)))
	N = aw ^ L
	O = q + 8
	if O != 64 {
		L = N
		q = O
		f = f + 8
		goto e
	}
	P = 0
	Q = P
	g = 14870720
	r = P
f:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(g+base.I32_wrap_i64(j(v(N^base.I64_extend_i32_u(aj))>>(uint(r)%64)))&255<<6)), 0, 8)))
	R = ax ^ Q
	S = r + 8
	if S != 64 {
		Q = R
		g = g + 8
		r = S
		goto f
	}
	A = R
a:
	return base.I32_wrap_i64(A)
b:
	if 8 <= u(b) {
		goto g
	}
	t = -6002749292947317447
	c = 0
h:
	if b&7 == 0 {
		A = t
		goto a
	}
	if b&4 != 0 {
		goto i
	}
	d = c
	w = 0
j:
	if b&2 == 0 {
		E = d
		x = w
		goto k
	}
	D = l0 + d
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	E = d + 2
	x = aJ<<8 | aK<<16 | w
k:
	if b&1 == 0 {
		Y = x
		goto l
	}
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 1))))
	Y = x | aL
l:
	Z = 0
	aa = Z
	l = 14870720
	y = Z
m:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(t)>>(uint(y)%64)))&255<<6)), 0, 8)))
	ab = aM ^ aa
	ac = y + 8
	if ac != 64 {
		aa = ab
		l = l + 8
		y = ac
		goto m
	}
	ad = 0
	ae = ad
	n = 14870720
	z = ad
n:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(ab^Y)>>(uint(z)%64)))&255<<6)), 0, 8)))
	af = aN ^ ae
	ag = z + 8
	if ag != 64 {
		ae = af
		n = n + 8
		z = ag
		goto n
	}
	A = af
	goto a
d:
	return 0
g:
	al = 0
	ay = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aA = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aB = *J(p.Add(a, k[24]))
	aC = *J(p.Add(a, k[25]))
	aD = *J(p.Add(a, k[26]))
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aF = *J(p.Add(a, k[27]))
	aG = *J(p.Add(a, k[28]))
	T = 0
	V = T
	h = 14870720
	s = T
o:
	C = 8
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(j(v(ay^az^aA^aB^aC^aD^aE^aF^aG)>>(uint(s)%64)))&255<<6)), 0, 8)))
	W = aH ^ V
	X = s + 8
	if X != 64 {
		V = W
		h = h + C
		s = X
		goto o
	}
	t = W
	c = C
	goto h
i:
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))))
	d = c | 4
	w = aI << 24
	goto j
}
func Fn53912(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, ah, e, ai, aj, ak, f, g, al, h, C, c, d, D, E, l i
	var n i
	var am, an, ao, ap, aq, ar, as, at, au, F, o, G, av, H, K, L j
	var q, aw, N, O, P, Q, r, ax, R, S, ay, az, aA, aB, aC, aD j
	var aE, aF, aG, T, V, s, aH, W, X, t, aI, w, aJ, aK, x, aL j
	var Y, Z, aa, y, aM, ab, ac, ad, ae, z, aN, af, ag, A j
	_, _ = ah, al
	b = Fn9478(m, l0)
	a = m.M
	if u(b) < 15 {
		goto b
	}
	ah = 0
	am = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	ap = *J(p.Add(a, k[24]))
	aq = *J(p.Add(a, k[25]))
	ar = *J(p.Add(a, k[26]))
	as = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	at = *J(p.Add(a, k[27]))
	au = *J(p.Add(a, k[28]))
	F = 0
	o = F
	e = 14870720
	G = F
c:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(am^an^ao^ap^aq^ar^as^at^au)>>(uint(o)%64)))&255<<6)), 0, 8)))
	H = av ^ G
	K = o + 8
	if K != 64 {
		o = K
		e = e + 8
		G = H
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, l0+8, b+-8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	L = 0
	q = 0
	f = 14870720
e:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(H)>>(uint(q)%64)))&255<<6)), 0, 8)))
	N = aw ^ L
	O = q + 8
	if O != 64 {
		L = N
		q = O
		f = f + 8
		goto e
	}
	P = 0
	Q = P
	g = 14870720
	r = P
f:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(g+base.I32_wrap_i64(j(v(N^base.I64_extend_i32_u(aj))>>(uint(r)%64)))&255<<6)), 0, 8)))
	R = ax ^ Q
	S = r + 8
	if S != 64 {
		Q = R
		g = g + 8
		r = S
		goto f
	}
	A = R
a:
	return A
b:
	if 8 <= u(b) {
		goto g
	}
	t = -6002749292947317447
	c = 0
h:
	if b&7 == 0 {
		A = t
		goto a
	}
	if b&4 != 0 {
		goto i
	}
	d = c
	w = 0
j:
	if b&2 == 0 {
		E = d
		x = w
		goto k
	}
	D = l0 + d
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	E = d + 2
	x = aJ<<8 | aK<<16 | w
k:
	if b&1 == 0 {
		Y = x
		goto l
	}
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 1))))
	Y = x | aL
l:
	Z = 0
	aa = Z
	l = 14870720
	y = Z
m:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(t)>>(uint(y)%64)))&255<<6)), 0, 8)))
	ab = aM ^ aa
	ac = y + 8
	if ac != 64 {
		aa = ab
		l = l + 8
		y = ac
		goto m
	}
	ad = 0
	ae = ad
	n = 14870720
	z = ad
n:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(ab^Y)>>(uint(z)%64)))&255<<6)), 0, 8)))
	af = aN ^ ae
	ag = z + 8
	if ag != 64 {
		ae = af
		n = n + 8
		z = ag
		goto n
	}
	A = af
	goto a
d:
	return 0
g:
	al = 0
	ay = *J(p.Add(a, base.MemoryEA(m, 0, 14874368, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aA = *J(p.Add(a, base.MemoryEA(m, 0, 14884872, 8)))
	aB = *J(p.Add(a, k[24]))
	aC = *J(p.Add(a, k[25]))
	aD = *J(p.Add(a, k[26]))
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 14886312, 8)))
	aF = *J(p.Add(a, k[27]))
	aG = *J(p.Add(a, k[28]))
	T = 0
	V = T
	h = 14870720
	s = T
o:
	C = 8
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(j(v(ay^az^aA^aB^aC^aD^aE^aF^aG)>>(uint(s)%64)))&255<<6)), 0, 8)))
	W = aH ^ V
	X = s + 8
	if X != 64 {
		V = W
		h = h + C
		s = X
		goto o
	}
	t = W
	c = C
	goto h
i:
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))))
	d = c | 4
	w = aI << 24
	goto j
}
func Fn54488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, E, F, G, H, K, L, N, t, O, P, Q, R, w, x i
	var y, T, U, d, V, f, g, h, k, l, z, W, X, Y, Z, aa i
	var ab, ac, A, C, ad, ae, e, af, n, o, q, r, s, D, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as j
	S = m.G0
	c = S - 32
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))))
	F = 16
	G = i(*B(p.Add(a, v(u(l2))+12)))
	H = 24
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 14, 1))))
	L = 8
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 15, 1))))
	t = E<<(uint(F)%32) | G<<(uint(H)%32) | K<<(uint(L)%32) | N
	O = i(*B(p.Add(a, v(u(l2))+9)))
	P = i(*B(p.Add(a, v(u(l2))+8)))
	Q = i(*B(p.Add(a, v(u(l2))+10)))
	R = i(*B(p.Add(a, v(u(l2))+11)))
	w = O<<(uint(F)%32) | P<<(uint(H)%32) | Q<<(uint(L)%32) | R
	if w == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = w
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 2708
	*I(p.Add(a, v(u(c))+24)) = 507366
	ar = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ar
	x = 0
	y = Fn53750(m, c+16, l1, 2, x, x, c+8, l3, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 42, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 1))))
	if base.I32_extend8_s(U^V) <= -1 {
		goto d
	}
	f = *I(p.Add(a, v(u(d))+12))
	g = 24
	h = 65280
	k = 8
	l = *I(p.Add(a, v(u(l2))+4))
	if f<<(uint(g)%32)|f&h<<(uint(k)%32)|(i(u(f)>>(uint(k)%32))&h|i(u(f)>>(uint(g)%32))) != l<<(uint(g)%32)|l&h<<(uint(k)%32)|(i(u(l)>>(uint(k)%32))&h|i(u(l)>>(uint(g)%32))) {
		goto e
	}
	z = d + 12
	W = *I(p.Add(a, v(u(y))+64))
	if W == 0 {
		goto f
	}
	*B(p.Add(a, v(u(d))+15)) = b(N)
	*B(p.Add(a, v(u(d))+14)) = b(K)
	*B(p.Add(a, v(u(d))+13)) = b(E)
	*B(p.Add(a, v(u(d))+12)) = b(G)
	X = *I(p.Add(a, v(u(y))+64))
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aa = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(X+(Z+-1)&z)), 0, 4))) = aa
	if l3 == Y {
		goto c
	}
	Fn57774(m, z, 4, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	if t == -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 2723
	*I(p.Add(a, v(u(c))+24)) = 507366
	as = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = as
	A = 0
	C = Fn53750(m, c+16, l1, 2, A, A, c, l3, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 42, 1))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if base.I32_extend8_s(ae^af) <= -1 {
		goto g
	}
	n = *I(p.Add(a, v(u(e))+8))
	o = 24
	q = 65280
	r = 8
	s = *I(p.Add(a, v(u(l2))+4))
	if n<<(uint(o)%32)|n&q<<(uint(r)%32)|(i(u(n)>>(uint(r)%32))&q|i(u(n)>>(uint(o)%32))) != s<<(uint(o)%32)|s&q<<(uint(r)%32)|(i(u(s)>>(uint(r)%32))&q|i(u(s)>>(uint(o)%32))) {
		goto h
	}
	D = e + 8
	ag = *I(p.Add(a, v(u(C))+64))
	if ag == 0 {
		goto i
	}
	*B(p.Add(a, v(u(e))+11)) = b(R)
	*B(p.Add(a, v(u(e))+10)) = b(Q)
	*B(p.Add(a, v(u(e))+9)) = b(O)
	*B(p.Add(a, v(u(e))+8)) = b(P)
	ah = *I(p.Add(a, v(u(C))+64))
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ak = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+(aj+-1)&D)), 0, 4))) = ak
	if l3 == ai {
		goto b
	}
	Fn57774(m, D, 4, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
h:
	Fn58989(m, 1435803, 507366, 2728)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1435266, 507366, 2727)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1435743, 507366, 2713)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1435220, 507366, 2712)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	Fn57541(m, z, t, 4, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
i:
	Fn57541(m, D, w, 4, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, c, L, e, j, w, d, N, k, O, x, P, Q, l, R, S i
	var y, T, n, U, z, V, A, W, C, o, X, D, Y, g, Z, q i
	var aa, ab, ac, ad, ae, f, af, ag, E, F, r, h, G, ah, H, s i
	var t, ai, J, aj, ak, al, b i
	K = m.G0
	c = K - 16
	m.G0 = c
	if l1 == l2 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = L & 1008
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch j + -42 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if j == 63 {
		goto n
	}
	if j != 123 {
		goto j
	}
	w = l1 + 1
	d = Fn54643(m, w, l2, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != w {
		goto o
	}
d:
	Fn17779(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return b
j:
	b = l1
	goto b
o:
	if d == l2 {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C == 44 {
		goto p
	}
	if C != 125 {
		goto d
	}
	o = d + 1
	if e != 512 {
		goto e
	}
	if o == l2 {
		goto e
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if X != 63 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, D, D, l3, l4, l5, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = d + 2
	goto b
n:
	n = l1 + 1
	if e != 512 {
		goto f
	}
	if n == l2 {
		goto f
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if U != 63 {
		goto f
	}
	z = 0
	Fn17777(m, l0, z, 1, l3, l4, l5, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = l1 + 2
	goto b
m:
	l = l1 + 1
	if e != 512 {
		goto g
	}
	if l == l2 {
		goto g
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if R != 63 {
		goto g
	}
	Fn17777(m, l0, 1, -1, l3, l4, l5, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = l1 + 2
	goto b
l:
	k = l1 + 1
	if e != 512 {
		goto h
	}
	if k == l2 {
		goto h
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if O != 63 {
		goto h
	}
	x = 0
	Fn17777(m, l0, x, -1, l3, l4, l5, x)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		b = l1 + 2
		goto b
	}
a:
	return 0
h:
	Fn17777(m, l0, 0, -1, l3, l4, l5, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = k
	goto b
g:
	y = 1
	Fn17777(m, l0, y, -1, l3, l4, l5, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = l
	goto b
f:
	A = 1
	Fn17777(m, l0, 0, A, l3, l4, l5, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = n
	goto b
c:
	Fn17778(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, J, J, l3, l4, l5, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = o
	goto b
p:
	g = d + 1
	if g == l2 {
		goto d
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Z != 125 {
		goto q
	}
	q = d + 2
	if e != 512 {
		goto i
	}
	if q == l2 {
		goto i
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aa != 63 {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, ab, -1, l3, l4, l5, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = d + 3
	goto b
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = -1
	f = Fn54643(m, g, l2, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == g {
		goto c
	}
	if f == l2 {
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ag != 125 {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if E < F {
		goto d
	}
	r = 1
	h = f + r
	if e != 512 {
		s = h
		t = r
		goto k
	}
	if h == l2 {
		s = h
		t = r
		goto k
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	ah = base.B2i32(G != 63)
	if G != 63 {
		goto r
	}
	H = f + 2
s:
	s = H
	t = ah
k:
	Fn17777(m, l0, F, E, l3, l4, l5, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = s
	goto b
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn17777(m, l0, ad, -1, l3, l4, l5, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = q
	goto b
r:
	H = h
	goto s
}
func Fn54663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, y, P, z, Q, R, q, g, h, e, c, S, T, U, V i
	var W, X, Y, Z, aa, d, r, ab, ac, ad, ae, af, ag, ah, A, ai i
	var s, k, t, B, C, aj, D, f, ak, al, am, l, an, ao, ap, aq i
	var ar, E, F, as, G, H, at, n, au, av, w, aw, ax, ay, az, aA i
	var aB, o, aC, x, aD, aE, K, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, L, aT, aU, aV, N, aW i
	var aX, aY j
	_, _, _, _, _, _, _, _, _ = ax, aA, aD, aH, aJ, aM, aO, aQ, aU
	O = m.G0
	b = O - 816
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 159976
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if y == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 76, 4)))
	l = P
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn57828(m, l, 498966, an, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn57823(m, l, 442081, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l1)))
	if E != 0 {
		G = E
		goto g
	}
	F = Fn54700(m, l2, l, 1023597)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = F
	G = F
g:
	H = Fn54701(m, l0, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if H == 10 {
		goto h
	}
	n = H
i:
	Fn58913(m, l0, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn58777(m, l0, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n != 35 {
		goto j
	}
	w = Fn52838(m, b+8, 2, 12311)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150336
	ax = Fn9639(m, b+12, 1504645, 46)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto k
	}
	aQ = Fn59015(m, w)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = 10
	aS = *I(p.Add(a, u(l1)))
	L = Fn54701(m, l0, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if L != 10 {
		n = L
		goto i
	}
h:
	aU = Fn54703(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	N = 10
l:
	m.G0 = b + 816
	return N
m:
	Fn58989(m, 936589, 504776, 506)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = Fn57816(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if R != 0 {
		goto m
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = *I(p.Add(a, u(l3)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	e = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	S = Fn9471(m, c, 327198)
	a = m.M
	if S == 0 {
		d = e
		goto b
	}
	T = Fn9471(m, c, 327167)
	a = m.M
	if T == 0 {
		d = e
		goto b
	}
	U = Fn9471(m, c, 327182)
	a = m.M
	if U == 0 {
		d = e
		goto b
	}
	V = Fn9471(m, c, 327216)
	a = m.M
	if V == 0 {
		d = e
		goto b
	}
	W = Fn9471(m, c, 327255)
	a = m.M
	if W == 0 {
		d = e
		goto b
	}
	X = Fn9471(m, c, 327272)
	a = m.M
	if X == 0 {
		d = e
		goto b
	}
	Y = Fn9471(m, c, 327289)
	a = m.M
	if Y == 0 {
		d = e
		goto b
	}
	Z = Fn9471(m, c, 327235)
	a = m.M
	if Z == 0 {
		d = e
		goto b
	}
	aa = Fn9471(m, c, 325131)
	a = m.M
	d = base.B2i32(aa == 0)
b:
	if d == 0 {
		goto n
	}
	r = 0
	if g == r {
		f = r
		goto c
	}
	if q == 0 {
		f = r
		goto c
	}
	ab = Fn65626(m, h, g, g+q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = 1
	*J(p.Add(a, v(u(b))+8)) = 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	m.T0[ae].(func(*base.Module, i, i, i, i, i))(m, h, g, ab, b+160, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(b))+160))
	ah = base.I32_rem_u_s(ag, i(6))
	f = ah
c:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f<<3)), 11156628, 4)))
	*I(p.Add(a, v(u(l2))+24)) = ak
	Fn54699(m, l2, b+160, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn57829(m, z, 1, 404565, b+160)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		l = z
		goto f
	}
a:
	return 0
n:
	A = Fn52887(m, h, g, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = 9
	k = 0
	t = 11156632
o:
	if s == A {
		f = k
		goto c
	}
	if u(s) <= u(A) {
		goto p
	}
	B = k + -1
	if u(k) < u(B) {
		goto q
	}
	C = B
r:
	f = C
	goto c
s:
	f = 5
	goto c
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	D = k + 1
	if D != 6 {
		s = aj
		k = D
		t = t + 8
		goto o
	}
	goto s
q:
	C = 0
	goto r
j:
	o = Fn52838(m, b+8, 1, 12312)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	x = o + 4
	aD = Fn9639(m, x, 1476967, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	K = Fn59013(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	aG = Fn9478(m, K)
	a = m.M
	aH = Fn9639(m, x, K, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aJ = Fn9639(m, x, 1108529, 26)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	aO = Fn59015(m, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = n
	goto l
k:
	az = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn59015(m, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
d:
	aL = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = Fn59015(m, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
}
func Fn54747(m *base.Module, l0 int32) {
	a := m.M
	var K, L, c, N, s, t, n, O, d, P, Q, R, S, T, W, w i
	var X, f, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, x, o, y i
	var g, h, aj, ak, al, z, q, am, r, an, ao, e, ap, aq, ar, as i
	var at, au, A, av, l, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var C, D i
	var aH, E, F, aI, aJ, aK, aL, G, H, aM, aN j
	_, _, _, _, _, _ = X, ad, av, aB, aJ, aN
	K = 0
	L = m.G0
	c = L - 704
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4))) = l0
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(c))+672)) = aH
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(c))+664)) = N
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14854016, 4)))
	if s == K {
		goto e
	}
	t = s
	n = 14854020
f:
	*I(p.Add(a, v(u(c))+688)) = t
	Fn54699(m, c+664, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = Fn54741(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if Q&16 == 0 {
		goto h
	}
	Fn53909(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	Fn52872(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if W&16 == T {
		goto c
	}
	w = 0
	X = 18427480
	E = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(18427480), 8)))))
	F = E + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(18427480), 8))), v(F))
	aI = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if E < aI {
		goto c
	}
	*J(p.Add(a, k[30])) = F
c:
	aJ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8))), base.Ui64(j(1))))
	f = *I(p.Add(a, u(d)))
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(Y))
	Z = base.AtomicLoad32_8u(m, f, i(28))
	if Z != 1 {
		goto i
	}
	aa = 0
	base.AtomicStore32_8(m, f, i(28), aa)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = ae + 1
i:
	af = i(*B(p.Add(a, v(u(d))+62)))
	if af&16 == 0 {
		goto j
	}
	Fn53913(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 413, 1))) = b(ah)
j:
	Fn53890(m, d, 1, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		t = x
		n = n + 4
		goto f
	}
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if o == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	if y == 0 {
		goto b
	}
	g = 0
	h = y
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if u(aj) <= u(g) {
		goto b
	}
	*I(p.Add(a, v(u(c))+668)) = 0
	ak = *I(p.Add(a, v(u(h))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ak+al*g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	*I(p.Add(a, v(u(c))+692)) = q
	aK = *J(p.Add(a, u(z)))
	*J(p.Add(a, v(u(c))+680)) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(c))+672)) = aL
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	*I(p.Add(a, v(u(c))+664)) = am
	r = 4
l:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[32]))), 0, 4)))
	*I(p.Add(a, v(u(c))+688)) = an
	Fn54699(m, c+664, c, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = Fn54741(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 62, 1))))
	if aq&16 == 0 {
		goto n
	}
	Fn53909(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
n:
	Fn52872(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if au&16 == at {
		goto d
	}
	A = 0
	av = 18427480
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8)))))
	H = G + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8))), v(H))
	aM = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if G < aM {
		goto d
	}
	*J(p.Add(a, k[30])) = H
d:
	aN = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(336), 8))), base.Ui64(j(1))))
	l = *I(p.Add(a, u(e)))
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(aw))
	ax = base.AtomicLoad32_8u(m, l, i(28))
	if ax != 1 {
		goto o
	}
	ay = 0
	base.AtomicStore32_8(m, l, i(28), ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = aC + 1
o:
	aD = i(*B(p.Add(a, v(u(e))+62)))
	if aD&16 == 0 {
		goto p
	}
	Fn53913(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 413, 1))) = b(aF)
p:
	Fn53890(m, e, 1, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	C = r + 8
	if C != 52 {
		r = C
		goto l
	}
	D = *I(p.Add(a, v(u(o))+52))
	if D != 0 {
		g = g + 1
		h = D
		goto k
	}
b:
	m.G0 = c + 704
	return
a:
	return
}
func Fn55415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, d, t, w, x, S, T, k, V, y, W, X, z, A, C i
	var D, E, q, F, Y, Z, aa, h, ab, j, ac, ad, G, ae, af, ag i
	var ah, ai, r, H, J, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var K, au, av, aw, ax, n, ay, f, az, o, s, L, g, aA, N, aB i
	var e, aC, O, aD, aE, aF, P, aG, aH, aI, Q, aJ, l i
	_ = ah
	R = m.G0
	c = R - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	w = 10
	x = *I(p.Add(a, u(d)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(124), 4)))))
	if S == w {
		goto i
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(124), 4)))))
	l = T
b:
	m.G0 = c + 32
	return l
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	switch V {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		l = w
		goto b
	case 3:
		goto l
	default:
	}
	l = 11
	goto b
c:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ay+k<<2)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	o = f + az
	s = 0
	L = *I(p.Add(a, v(u(f))+20))
	if L == s {
		e = s
		goto e
	}
	g = L
m:
	if u(o) < u(g) {
		goto f
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if u(g+aA) < u(o) {
		goto f
	}
	e = g
e:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if o == e+aC {
		goto d
	}
	O = o - e
	*I(p.Add(a, v(u(e))+40)) = O
	if f == e {
		goto d
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if O != aD {
		goto d
	}
	Fn59057(m, f, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	Fn59059(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	Q = aI + k<<2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(P))) = aG + aJ
	*I(p.Add(a, u(Q))) = 0
	l = n
	goto b
g:
	n = 10
	goto c
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+k<<2)), 0, 4)))
	if aq != 0 {
		goto n
	}
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 1))) = b(ar)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	K = at + k*20
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	av = Fn55428(m, au, l1, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = av
	goto b
j:
	Fn58989(m, 0, 511192, 325)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = *I(p.Add(a, v(u(d))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if W == X {
		goto g
	}
	z = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	A = 0
	*I(p.Add(a, v(u(c))+24)) = A
	*B(p.Add(a, v(u(c))+23)) = b(A)
	*I(p.Add(a, v(u(c))+16)) = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == E {
		goto g
	}
	q = D
	F = 0
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Z = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = 11161528
	aa = *I(p.Add(a, u(z)))
	*I(p.Add(a, v(u(c))+8)) = 23410
	h = Fn9012(m, 20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = c + 28
	*I(p.Add(a, v(u(h))+12)) = c + 16
	*I(p.Add(a, v(u(h))+4)) = c + 24
	*I(p.Add(a, u(h))) = c + 23
	*I(p.Add(a, u(c))) = h
	j = Fn55334(m, Y, Z, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if G == 0 {
		goto p
	}
	ae = *I(p.Add(a, u(c)))
	m.T0[G].(func(*base.Module, i))(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto q
	}
p:
	ah = base.B2i32(j == 1502)
	if j == 1502 {
		goto r
	}
	if j != 10 {
		r = j
		goto s
	}
r:
	ai = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+24)) = ai + 1
	r = F
s:
	if j == 1502 {
		goto t
	}
	if j != 10 {
		n = r
		goto c
	}
t:
	H = q + 4
	if H != E {
		q = H
		F = r
		goto o
	}
	J = 10
	aj = i(*B(p.Add(a, v(u(c))+23)))
	if aj != 1 {
		n = J
		goto c
	}
	ak = *I(p.Add(a, v(u(c))+28))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	Fn58205(m, al)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		n = J
		goto c
	}
a:
	return 0
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1086228, 511192, 309)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = s
	goto e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if N != 0 {
		g = N
		goto m
	}
	goto h
	goto h
}
func Fn55640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, c, z, A, C, D, E, F, G, H, K, L, N, g, O i
	var h, P, Q, l, R, n, S, T, V, W, X, Y, Z, aa, ab, ac i
	var ad, o, ae, q, af, r, ag, d, ah, ai, aj, ak, al, am, an, ao i
	var s, ap, t, aq, w, ar, as, at, x, au, av, e i
	var aw, ax, ay j
	_, _, _, _, _, _ = z, F, P, ab, ae, au
	f = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(i(1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch A + -2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
c:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if 1 < u(an+-5) {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 1624
	*I(p.Add(a, v(u(c))+24)) = 504916
	ay = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ay
	Fn52839(m, l0+20, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if s == 6 {
		goto l
	}
	ap = 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(ap))
l:
	*B(p.Add(a, u(l2))) = b(base.B2i32(s != 6))
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(t))
	aq = base.AtomicLoad32_8u(m, l0, i(48))
	if aq != 1 {
		e = t
		goto b
	}
	w = 0
	base.AtomicStore32_8(m, l0, i(48), w)
	ar = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto m
	}
	x = w
n:
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = av + 1
	e = x
b:
	m.G0 = c + 32
	return e
d:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4)))))
	if E == 0 {
		goto o
	}
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 1631
	*I(p.Add(a, v(u(c))+24)) = 504916
	aw = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = aw
	Fn52839(m, l0+20, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+68))
	switch H + -2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
e:
	o = 1
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(o)))
	q = 0
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if u(o) < u(af+-5) {
		d = q
		goto f
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if r == 6 {
		goto r
	}
	ag = 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(ag))
r:
	*B(p.Add(a, u(l2))) = b(base.B2i32(r != 6))
	d = q
f:
	ah = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(ah))
	ai = base.AtomicLoad32_8u(m, l0, i(48))
	if ai != 1 {
		e = d
		goto b
	}
	aj = 0
	base.AtomicStore32_8(m, l0, i(48), aj)
	ak = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto s
	}
	x = d
	goto n
j:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if 2 <= u(D+-1) {
		goto c
	}
	goto d
k:
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if C == 1 {
		goto d
	}
	goto c
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*I(p.Add(a, v(u(l1))+12)) = n + -1
	d = g
	goto f
o:
	Fn58989(m, 1083382, 338043, 134)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = N + 1
	g = Fn55617(m, l0, 6, l1, 0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	if g != 0 {
		goto i
	}
	h = 1
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(h)))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if u(h) < u(Q+-5) {
		goto i
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if l == 6 {
		goto v
	}
	R = 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(R))
v:
	*B(p.Add(a, u(l2))) = b(base.B2i32(l != 6))
i:
	n = *I(p.Add(a, v(u(l1))+12))
	if n != 0 {
		goto u
	}
	Fn58989(m, 1083658, 338043, 122)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	goto t
p:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if 2 <= u(L+-1) {
		goto e
	}
	goto g
q:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if K == 1 {
		goto g
	}
	goto e
h:
	T = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(V))
	W = base.AtomicLoad32_8u(m, l0, i(48))
	if W != 1 {
		goto w
	}
	X = 0
	base.AtomicStore32_8(m, l0, i(48), X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto x
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = ac + 1
w:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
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
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, L, c, N, s, O, g, P, t, Q, R, S, w, T, V, W i
	var X, x, Y, Z, aa, ab, d, y, e, ac, z, ad, ae, af, ag, ah i
	var ai, n, A, aj, q, r, ak, al, am, an, ao, ap, aq, ar, as, o i
	var at, C, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var D, aI, aJ, E, aK, aL, aM, aN, aO, aP, aQ, l i
	var aR, F, aS, aT, aU, G, K, aV, aW j
	_, _, _, _, _, _ = ak, ar, au, ax, aA, aP
	f = l3
	L = m.G0
	c = L - 224
	m.G0 = c
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = l2
	*I(p.Add(a, v(u(c))+160)) = l1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 37, 1))))
	if N != 1 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6924, 4)))
	*I(p.Add(a, v(u(c))+216)) = s
	if u(s+-5) <= 4294967293 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	*I(p.Add(a, v(u(c))+20)) = 11165452
	*I(p.Add(a, v(u(c))+16)) = 23486
	g = Fn9012(m, 16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 220
	*I(p.Add(a, v(u(g))+8)) = c + 160
	*I(p.Add(a, u(g))) = c + 216
	*I(p.Add(a, v(u(c))+8)) = g
	t = Fn55622(m, O, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	X = *I(p.Add(a, v(u(c))+20))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if x == 0 {
		goto h
	}
	Y = *I(p.Add(a, v(u(c))+8))
	m.T0[x].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
h:
	if t != 0 {
		l = t
		goto b
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 8))) = 12884901934
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	*I(p.Add(a, v(u(c))+160)) = ab
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 37, 1))))
	e = c + 160
	F = 0
	ac = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 2))) = h(ac)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	*I(p.Add(a, v(u(e))+12)) = z
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	*I(p.Add(a, v(u(e))+20)) = ad
	if f&y == 0 {
		G = F
		K = F
		goto j
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 376, 8)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 400, 8)))
	aU = *J(p.Add(a, v(u(d))+128))
	G = aS<<20 + aT
	K = aU
j:
	*J(p.Add(a, v(u(e))+40)) = K
	*J(p.Add(a, v(u(e))+32)) = G
	switch z + -2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		n = 0
	}
d:
	*I(p.Add(a, v(u(e))+24)) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 1))) = b(f)
	A = l0 + 180
	if f != 0 {
		goto e
	}
	if y&1 == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+12)) = 420
	*I(p.Add(a, v(u(c))+8)) = 340269
	aV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aV
	Fn52839(m, A, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+v(k[33])))
	r = *I(p.Add(a, v(u(c))+172))
	ak = base.B2i32(q != r)
	if q != r {
		goto n
	}
	al = *I(p.Add(a, v(u(l0))+v(k[34])))
	*I(p.Add(a, v(u(l0))+v(k[34]))) = al + 1
n:
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(180), 4))), u(am))
	an = base.AtomicLoad32_8u(m, l0, i(208))
	if an != 1 {
		goto o
	}
	ao = 0
	base.AtomicStore32_8(m, l0, i(208), ao)
	ap = *I(p.Add(a, v(u(l0))+184))
	Fn57688(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = as + 1
o:
	if q != r {
		goto e
	}
	o = Fn52838(m, c+8, 3, 13459)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	C = o + 4
	au = Fn9639(m, C, 1521472, 45)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	aw = *I(p.Add(a, v(u(c))+172))
	ax = Fn8119(m, C, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto f
	}
	aP = Fn59015(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = 0
b:
	m.G0 = c + 224
	return l
a:
	return 0
g:
	R = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if w == 0 {
		goto p
	}
	T = *I(p.Add(a, v(u(c))+8))
	m.T0[w].(func(*base.Module, i))(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4)))
	ai = *I(p.Add(a, v(u(d))+312))
	n = (ah - ai) >> 2
	goto d
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 280, 4)))
	n = ag
	goto d
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	af = *I(p.Add(a, v(u(d))+96))
	n = (ae - af) >> 2
	goto d
e:
	aC = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+176)) = aC
	aD = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(c))+8)) = aD
	Fn55524(m, c+160, l1+16, c+8, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = aF
	aG = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l2))+16)) = aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	*I(p.Add(a, v(u(l2))+40)) = aH
	D = 0
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	E = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, l2, D, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if E != 0 {
		l = E
		goto b
	}
	if f == 0 {
		goto r
	}
	aL = Fn55706(m, l0, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	l = aL
	goto b
f:
	az = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn59015(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
r:
	aN = Fn55573(m, A, l0, l1, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	l = aN
	goto b
}
func Fn56389(m *base.Module, l0 int32) {
	a := m.M
	var g, ag, c, A, C, ah, ai, t, aj, D, E, ak, al, am, F, G i
	var an, ao, ap, K, L, aq, ar, as, d, w, q, N, O, at, au, av i
	var P, Q, aw, ax, ay, e, x, r, R, S, az, aA, aB, T, V, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, s, aN, W, X, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, Y, Z, aX, aa, f, aY, aZ, a0, a1 i
	var a2, a3, a4, ab, y, ac, ad, a5, a6, ae, af, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh i
	var l, n, o, bi, z, bj, bk, bl, bm, bn, bo, bp, bq j
	_, _, _, _, _, _, _, _, _, _, _, _ = ah, ak, an, aq, at, aw, az, aC, a2, a4, be, bg
	g = 0
	ag = m.G0
	c = ag - 2288
	m.G0 = c
	A = c + 1160
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1168)), 0, 4))) = g
	C = c + 1172
	*I(p.Add(a, u(A))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1692, 4))) = g
	*J(p.Add(a, v(u(c))+1684)) = l
	*I(p.Add(a, v(u(c))+1156)) = C
	ah = 1164
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1164), 4)))))
	t = 1
	aj = ai + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1164), 4))), u(aj))
	D = c + 1704
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1712)), 0, 4))) = g
	E = c + 1716
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1696, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2236, 4))) = g
	*J(p.Add(a, v(u(c))+2228)) = l
	*I(p.Add(a, v(u(c))+1700)) = E
	ak = 1708
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1708), 4)))))
	am = al + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1708), 4))), u(am))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2244, 4))) = g
	*B(p.Add(a, v(u(c))+2242)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2256, 4))) = g
	F = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	G = c + 36
	*I(p.Add(a, u(F))) = G
	*J(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+556)) = g
	*J(p.Add(a, v(u(c))+548)) = l
	*I(p.Add(a, v(u(c))+20)) = G
	an = 28
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	ap = ao + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(ap))
	K = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	L = c + 580
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, v(u(c))+560)) = l
	*I(p.Add(a, v(u(c))+1100)) = g
	*J(p.Add(a, v(u(c))+1092)) = l
	*I(p.Add(a, v(u(c))+564)) = L
	aq = 572
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	as = ar + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(as))
	*I(p.Add(a, v(u(c))+1108)) = g
	*B(p.Add(a, v(u(c))+1106)) = b(g)
	*I(p.Add(a, v(u(c))+1120)) = g
	d = c + 16
	w = 1
	q = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = n
	N = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(w)
	*I(p.Add(a, v(u(d))+1084)) = q
	*J(p.Add(a, v(u(d))+1076)) = n
	O = c + 580
	*I(p.Add(a, v(u(d))+548)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = q
	*I(p.Add(a, u(N))) = O
	at = 556
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	av = au + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(av))
	*J(p.Add(a, u(d))) = n
	P = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = n
	*I(p.Add(a, v(u(d))+540)) = q
	*J(p.Add(a, v(u(d))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = q
	Q = c + 36
	*I(p.Add(a, v(u(d))+4)) = Q
	*I(p.Add(a, u(P))) = Q
	aw = 12
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ay = ax + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ay))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = n
	*H(p.Add(a, v(u(d))+1088)) = h(q)
	*B(p.Add(a, v(u(d))+1090)) = b(q)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	e = c + 1152
	x = 1
	r = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = o
	R = c + 1704
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(e))+1084)) = r
	*J(p.Add(a, v(u(e))+1076)) = o
	S = c + 1716
	*I(p.Add(a, v(u(e))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1712)), 0, 4))) = r
	*I(p.Add(a, u(R))) = S
	az = 556
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	aB = aA + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(aB))
	*J(p.Add(a, u(e))) = o
	T = c + 1160
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = o
	*I(p.Add(a, v(u(e))+540)) = r
	*J(p.Add(a, v(u(e))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1168)), 0, 4))) = r
	V = c + 1172
	*I(p.Add(a, v(u(e))+4)) = V
	*I(p.Add(a, u(T))) = V
	aC = 12
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	aE = aD + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(aE))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = o
	*H(p.Add(a, v(u(e))+1088)) = h(r)
	*B(p.Add(a, v(u(e))+1090)) = b(r)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	aH = Fn53299(m, c+12, aG, 1, 0, c+1152, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	Fn57561(m, c+1152)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	be = Fn53157(m, c+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = Fn53157(m, c+1152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	m.G0 = c + 2288
	return
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = *I(p.Add(a, v(u(l0))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = Fn54450(m, aL, 0, 111, aM, c+1152, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	X = *I(p.Add(a, v(u(c))+12))
	if X == 0 {
		goto e
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 24, 4)))
	Fn53483(m, aP, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	aR = *I(p.Add(a, v(u(s))+4))
	*I(p.Add(a, v(u(l0))+36)) = aR
	Fn57561(m, c+1152)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(s))+184))
	aU = *I(p.Add(a, v(u(l0))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 48, 4)))
	Y = aW & 1
	if Y != 0 {
		goto f
	}
	Z = 19
g:
	Fn57536(m, aT, Z, c+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aa = 0
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 232, 8)))
	*J(p.Add(a, v(u(s))+232)) = bi + 1
	f = *I(p.Add(a, v(u(s))+184))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+46)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 38, 8))) = z
	aY = 4570949
	*H(p.Add(a, v(u(f))+24)) = h(aY)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+54)), 0, 8))) = z
	*H(p.Add(a, base.MemoryEA(m, v(u(f+62)), 0, 2))) = h(aa)
	aZ = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 51, 1))) = b(aZ)
	a0 = 2
	*B(p.Add(a, v(u(f))+39)) = b(a0)
	if Y == aa {
		goto h
	}
	a1 = 128
	*B(p.Add(a, v(u(f))+42)) = b(a1)
	a2 = 0
	bj = *J(p.Add(a, base.MemoryEA(m, 0, 11179680, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 94, 8))) = bj
	bk = *J(p.Add(a, base.MemoryEA(m, 0, 11179688, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+102)), 0, 8))) = bk
	bl = *J(p.Add(a, base.MemoryEA(m, 0, 11179696, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+110)), 0, 8))) = bl
	a3 = i(*H(p.Add(a, base.MemoryEA(m, 0, 11179704, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f+118)), 0, 2))) = h(a3)
	ab = 99
	y = 120
	ac = 112
	ad = -128
i:
	*B(p.Add(a, v(u(f))+41)) = b(y)
	a5 = 2
	*B(p.Add(a, v(u(f))+43)) = b(a5)
	a6 = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	af = ae + ad
	if af == a6 {
		goto j
	}
	base.MemoryFill(m, f+y, i(0), af)
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(f+ae+-11)), 0, 1))) = b(ac)
	a7 = *I(p.Add(a, k[35]))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+a7+-9)), 0, 1))) = b(ab)
	a8 = *I(p.Add(a, v(u(l0))+40))
	Fn57541(m, W+64, a8, 2, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	Fn57542(m, W+66, bq, c+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
f:
	Z = 37
	goto g
h:
	a4 = 0
	bm = *J(p.Add(a, base.MemoryEA(m, 0, 11179735, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+117)), 0, 8))) = bm
	bn = *J(p.Add(a, k[36]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+110)), 0, 8))) = bn
	bo = *J(p.Add(a, k[37]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+102)), 0, 8))) = bo
	bp = *J(p.Add(a, k[38]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 94, 8))) = bp
	ab = 101
	y = 125
	ac = 116
	ad = -133
	goto i
b:
	return
}
func Fn56528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, W, b, c, X, Y, Z, aa, o, q, r, e, ab, B, ac, g i
	var s, C, t, w, ad, D, ae, E, x, h, af, ag, F, G, ah, H i
	var ai, aj, ak, al, am, an, ao, f, y, z, ap, K, aq, ar, as, at i
	var au, L, av, aw, ax, ay, az, N, aA, aB, aC, aD, aE, O, aF, aG i
	var aH, aI, aJ, P, aK, aL, aM, aN, aO, Q, aP, aQ, aR, aS, aT, aU i
	var R, aV, S, aW, l i
	var n, aX, aY, aZ, T, a0, a1, a2, a3, a4, V, a5 j
	_, _, _, _, _, _, _, _ = ae, an, as, ax, aC, aH, aM, aR
	A = 0
	W = m.G0
	b = W - 224
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	X = Fn15245(m, l0, 256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		l = A
		goto b
	}
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if aa == Z {
		l = A
		goto b
	}
	o = 9048
	q = 0
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1533
	*I(p.Add(a, v(u(b))+8)) = 507062
	aX = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aX
	r = *I(p.Add(a, k[39]))
	e = r + base.I32_wrap_i64(n)*9120
	Fn52839(m, e+96, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = 0
	ac = *I(p.Add(a, k[40]))
	g = B
	s = r + o
	C = ac + -10
	t = b + 192
	w = B
d:
	if u(C) <= u(w) {
		D = 0
		goto e
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	D = ad
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = D
	ae = base.AtomicFence(m)
	E = 16
	x = b + E + g
	h = r + q + g
	af = 0
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h+280, i(0), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ag
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(h+296)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+E)), 0, 8))) = aY
	F = h + 288
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = aZ
	if l2 == af {
		goto f
	}
	T = 0
	*J(p.Add(a, u(F))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(h+296)), 0, 8))) = T
f:
	G = w + 1
	ah = *I(p.Add(a, k[40]))
	H = ah + -10
	if u(G) <= u(H) {
		g = g + 24
		s = s + 12
		C = H
		t = t + 4
		w = G
		goto d
	}
	ai = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(96), 4))), u(ai))
	aj = base.AtomicLoad32_8u(m, e, i(124))
	if aj != 1 {
		goto g
	}
	ak = 0
	base.AtomicStore32_8(m, e, i(124), ak)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	Fn57688(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = ao + 1
g:
	f = b + 16
	y = 0
	z = b + 192
h:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 28, 4)))
	as = m.T0[ar].(func(*base.Module, i, d) i)(m, K, base.F64_convert_i32_u(i(1024)<<(uint(y)%32)))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(c))+48))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	ax = m.T0[aw].(func(*base.Module, i, j, i) i)(m, L, n, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+48))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	a0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aC = m.T0[aB].(func(*base.Module, i, j, i) i)(m, N, a0, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(c))+48))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 32, 4)))
	aH = m.T0[aG].(func(*base.Module, i, j, i) i)(m, O, a1, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(c))+48))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	aM = m.T0[aL].(func(*base.Module, i, j, i) i)(m, P, a2, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+48))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	a4 = base.I64_div_s(a3, j(1000000000))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, j, i) i)(m, Q, a4, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn26892(m, l0, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto i
	}
	R = y + 1
	aV = *I(p.Add(a, k[40]))
	if u(aV+-10) < u(R) {
		goto j
	}
	f = f + 24
	y = R
	z = z + 4
	goto h
b:
	m.G0 = b + 224
	return l
a:
	return 0
k:
	l = aW
	goto b
j:
	S = 9120
	aW = 0
	V = n + 1
	a5 = j(*U(p.Add(a, k[41])))
	if v(V) < v(a5) {
		o = o + S
		q = q + S
		n = V
		goto c
	}
	goto k
i:
	l = 1
	goto b
}
func Fn56840(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, aa, c, z, A, ab, ac, C, ad, D, E, ae, af, ag, d, q i
	var g, F, G, ah, ai, aj, K, L, ak, al, am, N, an, r, ao, ap i
	var aq, l, ar, O, as, s, at, au, n, P, Q, R, S, t, av, aw i
	var ax, T, ay, az, aA, W, w, aB, x, X, aC, aD, aE, aF, o, Y i
	var Z, y, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var k, e, aP, aQ, aR, aS, aT, aU, aV, aW j
	_, _, _, _, _, _, _, _, _, _, _, _ = ab, ae, ah, ak, ay, aL, aN, aP, aQ, aR, aS, aT
	f = 0
	aa = m.G0
	c = aa - 1168
	m.G0 = c
	z = c + 16
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	A = c + 28
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = k
	*I(p.Add(a, v(u(c))+12)) = A
	ab = 20
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	C = 1
	ad = ac + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(ad))
	D = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	E = c + 572
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = k
	*I(p.Add(a, v(u(c))+556)) = E
	ae = 564
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	ag = af + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(ag))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	d = c + 8
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	F = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	G = c + 572
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(F))) = G
	ah = 556
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aj = ai + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aj))
	*J(p.Add(a, u(d))) = e
	K = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	L = c + 28
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	ak = 12
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	am = al + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(am))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	N = *I(p.Add(a, v(u(c))+1108))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 1100, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(N<<2+r)), 14862256, 1))))
	if ao != 1 {
		goto e
	}
	*I(p.Add(a, v(u(c))+1108)) = r
e:
	if r != 2 {
		goto c
	}
	if N != 2 {
		goto c
	}
	ap = i(*B(p.Add(a, v(u(c))+1098)))
	if ap != 1 {
		goto f
	}
	aq = *I(p.Add(a, v(u(c))+1100))
	l = aq<<6&8128 + 18416584
	ar = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ar + -1 {
	case 0, 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	aP = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	O = 0
	*I(p.Add(a, v(u(c))+1100)) = O
	*B(p.Add(a, v(u(c))+1098)) = b(O)
f:
	*I(p.Add(a, v(u(c))+1108)) = 2
c:
	Fn56841(m, l0, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = 0
k:
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 184, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 68, 4)))
	P = 24
	Q = 65280
	R = 8
	S = n<<(uint(P)%32) | n&Q<<(uint(R)%32) | (i(u(n)>>(uint(R)%32))&Q | i(u(n)>>(uint(P)%32)))
	if S == -1 {
		goto l
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = S
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	*I(p.Add(a, v(u(c))+1152)) = av
	aw = *I(p.Add(a, v(u(t))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	T = i(u(ax)>>1) & 15
	if T != 0 {
		goto m
	}
	aU = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1144)) = aU
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1087
	*I(p.Add(a, v(u(c))+1160)) = 339401
	aV = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = aV
	x = 0
	X = Fn53750(m, c+1152, c+1144, 2, x, x, c, c+8, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 184, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 184, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	Y = 24
	Z = 65280
	y = 8
	Fn57541(m, aE+68, o<<(uint(Y)%32)|o&Z<<(uint(y)%32)|(i(u(o)>>(uint(y)%32))&Z|i(u(o)>>(uint(Y)%32))), 4, c+y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn54452(m, t, X, -1, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn56842(m, l0, c+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = s + 1
	goto k
o:
	aN = Fn53157(m, c+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	m.G0 = c + 1168
	return s
a:
	aK = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn53157(m, c+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
d:
	return 0
j:
	aT = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aS = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	aR = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
g:
	aQ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
l:
	Fn57561(m, c+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto o
m:
	*I(p.Add(a, v(u(c))+1144)) = i(512) << (uint(T) % 32) & 130048
	ay = 0
	az = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	W = (az | aA<<16) & 131071
	if W != 0 {
		goto p
	}
	w = 147456
q:
	*H(p.Add(a, v(u(c))+1148)) = h(w)
	aB = i(u(w) >> 16)
	*B(p.Add(a, v(u(c))+1150)) = b(aB)
	goto n
p:
	w = W | 131072
	goto q
}
func Fn56843(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, aa, c, z, A, ab, ac, C, ad, D, E, ae, af, ag, d, q i
	var g, F, G, ah, ai, aj, K, L, ak, al, am, N, an, r, ao, ap i
	var aq, l, ar, O, as, s, at, au, n, P, Q, R, S, t, av, aw i
	var ax, T, ay, az, aA, W, w, aB, x, X, aC, aD, aE, aF, o, Y i
	var Z, y, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var k, e, aP, aQ, aR, aS, aT, aU, aV, aW j
	_, _, _, _, _, _, _, _, _, _, _, _ = ab, ae, ah, ak, ay, aL, aN, aP, aQ, aR, aS, aT
	f = 0
	aa = m.G0
	c = aa - 1168
	m.G0 = c
	z = c + 16
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	A = c + 28
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = k
	*I(p.Add(a, v(u(c))+12)) = A
	ab = 20
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	C = 1
	ad = ac + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(ad))
	D = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	E = c + 572
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = k
	*I(p.Add(a, v(u(c))+556)) = E
	ae = 564
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	ag = af + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(ag))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	d = c + 8
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	F = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	G = c + 572
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(F))) = G
	ah = 556
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aj = ai + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aj))
	*J(p.Add(a, u(d))) = e
	K = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	L = c + 28
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	ak = 12
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	am = al + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(am))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	N = *I(p.Add(a, v(u(c))+1108))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 1100, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(N<<2+r)), 14862256, 1))))
	if ao != 1 {
		goto e
	}
	*I(p.Add(a, v(u(c))+1108)) = r
e:
	if r != 2 {
		goto c
	}
	if N != 2 {
		goto c
	}
	ap = i(*B(p.Add(a, v(u(c))+1098)))
	if ap != 1 {
		goto f
	}
	aq = *I(p.Add(a, v(u(c))+1100))
	l = aq<<6&8128 + 18416584
	ar = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ar + -1 {
	case 0, 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	aP = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	O = 0
	*I(p.Add(a, v(u(c))+1100)) = O
	*B(p.Add(a, v(u(c))+1098)) = b(O)
f:
	*I(p.Add(a, v(u(c))+1108)) = 2
c:
	Fn56841(m, l0, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = 0
k:
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 184, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 64, 4)))
	P = 24
	Q = 65280
	R = 8
	S = n<<(uint(P)%32) | n&Q<<(uint(R)%32) | (i(u(n)>>(uint(R)%32))&Q | i(u(n)>>(uint(P)%32)))
	if S == -1 {
		goto l
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = S
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	*I(p.Add(a, v(u(c))+1152)) = av
	aw = *I(p.Add(a, v(u(t))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	T = i(u(ax)>>1) & 15
	if T != 0 {
		goto m
	}
	aU = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1144)) = aU
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 858
	*I(p.Add(a, v(u(c))+1160)) = 339401
	aV = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = aV
	x = 0
	X = Fn53750(m, c+1152, c+1144, 2, x, x, c, c+8, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 184, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 184, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	Y = 24
	Z = 65280
	y = 8
	Fn57541(m, aE+64, o<<(uint(Y)%32)|o&Z<<(uint(y)%32)|(i(u(o)>>(uint(y)%32))&Z|i(u(o)>>(uint(Y)%32))), 4, c+y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn54452(m, t, X, -1, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn56842(m, l0, c+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = s + 1
	goto k
o:
	aN = Fn53157(m, c+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	m.G0 = c + 1168
	return s
a:
	aK = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn53157(m, c+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
d:
	return 0
j:
	aT = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aS = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	aR = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
g:
	aQ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
l:
	Fn57561(m, c+8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto o
m:
	*I(p.Add(a, v(u(c))+1144)) = i(512) << (uint(T) % 32) & 130048
	ay = 0
	az = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	W = (az | aA<<16) & 131071
	if W != 0 {
		goto p
	}
	w = 147456
q:
	*H(p.Add(a, v(u(c))+1148)) = h(w)
	aB = i(u(w) >> 16)
	*B(p.Add(a, v(u(c))+1150)) = b(aB)
	goto n
p:
	w = W | 131072
	goto q
}
func Fn57091(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var e, L, N, l, O, P, t, w, n, x, Q, R, T, o, W, q j
	var X, Y, Z, y, z, aa, ab j
	var ac, b, A, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, C, an i
	var ao, ap, g, c, aq, r, D, h, E, ar, F, f, G, as, s, H i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, K, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	_, _, _, _, _ = ad, an, ao, aI, aW
	e = l2
	ac = m.G0
	b = ac - 16
	m.G0 = b
	if v(l1) < 8192 {
		goto d
	}
	if u(base.I32_wrap_i64(l1)&508+-508) <= 4294966799 {
		goto d
	}
	if v(e) < 8192 {
		goto e
	}
	if u(base.I32_wrap_i64(e)&508+-508) <= 4294966799 {
		goto e
	}
	if v(e) <= v(l1) {
		goto k
	}
	A = l0 + 192
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	N = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))))
	if v(l1) < v(L+N) {
		goto b
	}
	l = 0
l:
	ad = Fn57092(m, A, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	P = j(*U(p.Add(a, v(u(l0))+192)))
	if v(l1) < v(O+P) {
		o = l
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 20000
	t = 1
	w = l + t
	ah = m.G0
	d = ah - 16
	m.G0 = d
	n = *J(p.Add(a, u(b)))
	if n < t {
		goto f
	}
	x = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = x
	Q = x*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(Q)
	ai = m.G1
n:
	aj = Fn9094(m, d, d)
	a = m.M
	if aj != -1 {
		goto f
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+28)), 0, 4)))
	if ak == 27 {
		goto n
	}
f:
	m.G0 = d + 16
	R = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	T = j(*U(p.Add(a, v(u(l0))+192)))
	if v(R+T) <= v(l1) {
		l = w
		goto l
	}
	o = w
m:
	if o == 0 {
		goto b
	}
	al = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427049, 1))))
	if am&1 == al {
		goto b
	}
	C = 0
	an = 18449368
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, C, i(18449368), 8)))))
	q = W + o
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, C, i(18449368), 8))), v(q))
	X = *J(p.Add(a, base.MemoryEA(m, 0, 18449376, 8)))
	if q <= X {
		goto b
	}
	*J(p.Add(a, k[42])) = q
b:
	ao = base.AtomicFence(m)
	ap = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if g == ap {
		goto g
	}
	c = Fn9646(m, b, 387033)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = g + 100
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g+96)), 4, 4)))
	if D == 0 {
		goto h
	}
	h = D
	E = r
o:
	ar = Fn15126(m, h+16, c)
	a = m.M
	F = base.I32_extend8_s(ar)
	if F < 0 {
		goto p
	}
	f = h
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(F)>>29)&4)), 0, 4)))
	if G != 0 {
		h = G
		E = f
		goto o
	}
	if f == r {
		goto h
	}
	as = Fn15126(m, c, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(as) {
		s = f
		goto r
	}
h:
	s = r
r:
	if s == g+100 {
		goto s
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	m.T0[au].(func(*base.Module, i))(m, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto t
	}
s:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aD {
		goto g
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l1
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	y = *J(p.Add(a, u(b)))
	if Z != y {
		goto u
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8))), v(e))
i:
	z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	if v(z) <= v(aa+-1) {
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1344, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if aL != 0 {
		goto c
	}
	aM = m.G1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+376)), 0, 4)))
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(1348), 4))), base.Ui32(i(0)), base.Ui32(aN)))
	if aO != 0 {
		goto c
	}
	ab = *J(p.Add(a, v(u(l0))+328))
	if v(z) <= v(ab+-1) {
		goto j
	}
	K = *I(p.Add(a, v(u(l0))+1344))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aP != 0 {
		goto j
	}
	*J(p.Add(a, v(u(l0))+328)) = 0
	Fn57688(m, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	aR = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1348), 4))), u(aR))
	aS = base.AtomicLoad32_8u(m, l0, i(1376))
	if aS != 1 {
		goto c
	}
	aT = 0
	base.AtomicStore32_8(m, l0, i(1376), aT)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	Fn57688(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = aX + 1
c:
	m.G0 = b + 16
	return
k:
	Fn58989(m, 259603, 513793, 1066)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1427027, 513793, 1065)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1426933, 513793, 1064)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	aw = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ax {
		goto v
	}
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
p:
	f = E
	goto q
u:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aH = *I(p.Add(a, v(u(l0))+192))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aG+(aH+-1)&base.I32_wrap_i64(y)<<3, i(0), 8))), v(e))
	aI = Fn57093(m, A, b, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn58173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var R, c, S, T, x, g, y, V, W, n, X, z, A, Y, Z, aa i
	var C, ab, ac, r, d, s, k, D, E, ad, ae, af, F, G, ag, ah i
	var ai, aj, ak, al, o, K, am, an, L, ao, ap, aq, ar, N, as, at i
	var t, au, q, av, O, aw, ax, ay, az, aA, aB, aC, l, aD, aE i
	var w, e, f, P, Q, aF j
	_, _, _, _, _, _, _ = V, Y, ad, ag, am, aB, aD
	R = m.G0
	c = R - 1344
	m.G0 = c
	base.MemoryFill(m, c+1184, i(0), i(63))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1256)), 0, 8))) = w
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1276)), 0, 1))) = b(S)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 8))) = w
	T = 1
	*B(p.Add(a, v(u(c))+1264)) = b(T)
	base.MemoryFill(m, c+1280, i(0), i(60))
	x = c + 56
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = g
	y = c + 68
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, v(u(c))+48)) = e
	*I(p.Add(a, v(u(c))+588)) = g
	*J(p.Add(a, v(u(c))+580)) = e
	*I(p.Add(a, v(u(c))+52)) = y
	V = 60
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	n = 1
	X = W + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(X))
	z = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = g
	A = c + 612
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, v(u(c))+592)) = e
	*I(p.Add(a, v(u(c))+1132)) = g
	*J(p.Add(a, v(u(c))+1124)) = e
	*I(p.Add(a, v(u(c))+596)) = A
	Y = 604
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	aa = Z + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(aa))
	*I(p.Add(a, v(u(c))+1140)) = g
	*B(p.Add(a, v(u(c))+1138)) = b(g)
	*I(p.Add(a, v(u(c))+1152)) = g
	*I(p.Add(a, v(u(c))+44)) = 10
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+12)) = e
	C = l5 ^ n
	*B(p.Add(a, v(u(c))+8)) = b(C)
	*I(p.Add(a, v(u(c))+4)) = l0
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = l9
	*I(p.Add(a, v(u(c))+32)) = l3
	*I(p.Add(a, v(u(c))+28)) = l2
	*I(p.Add(a, u(c))) = 11196936
	ab = Fn58059(m, c, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = ab
d:
	if r == 0 {
		goto e
	}
	d = c + 48
	s = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	D = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	E = c + 612
	*I(p.Add(a, v(u(d))+548)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = k
	*I(p.Add(a, u(D))) = E
	ad = 556
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	af = ae + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(af))
	*J(p.Add(a, u(d))) = f
	F = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = k
	G = c + 68
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, u(F))) = G
	ag = 12
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ai = ah + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ai))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aj = Fn58305(m, l0, r, 33, c+1184, c+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto f
	}
	Fn57561(m, c+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = 39
b:
	aD = Fn53157(m, c+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	m.G0 = c + 1344
	return l
g:
	l = q
	goto b
a:
	aA = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn53157(m, c+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
c:
	return 0
e:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = Q
	*J(p.Add(a, v(u(c))+12)) = Q
	*B(p.Add(a, v(u(c))+8)) = b(C)
	*I(p.Add(a, v(u(c))+4)) = l0
	ar = 1
	*B(p.Add(a, v(u(c))+40)) = b(ar)
	*I(p.Add(a, v(u(c))+36)) = l9
	N = 0
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = l4
	*I(p.Add(a, u(c))) = 11196936
	as = Fn58059(m, c, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
h:
	if t != 0 {
		goto i
	}
	au = *I(p.Add(a, v(u(c))+44))
	l = au
	goto b
f:
	o = 0
	K = c + 1184
	P = 0
	am = Fn54390(m, c+44, o, K, 16, o, P, P, o, c+48, K, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+44))
	if L != 10 {
		l = L
		goto b
	}
	Fn57561(m, c+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn58060(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
	goto d
i:
	q = Fn58050(m, 23, 33, l0, l8, l9, t, l6, l7, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = q
	if q == 10 {
		goto j
	}
	O = 19
	if q != O {
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 44, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 304, 4))) = l1
	l = O
	goto b
j:
	ay = Fn58060(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = ay
	goto h
}
func Fn58297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, d, e, E, r, s, F, G, t, ai, aj, w, x, c, l, ak i
	var al, am, an, K, L, ao, ap, N, O, P, y, n, o, aq, Q, ar i
	var R, as, S, at, T, f, au, z, av, A, q, V, W, X, aw, ax i
	var Y, ay, az, C, Z, aA, aB, aa, g, k, ab, ac, aC, aD, ad, aE i
	var ae, aF, af, D, aG, aH, aI, ag i
	var aJ, aK j
	ah = m.G0
	d = ah - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	E = e * 20
	r = E + 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	G = (E + 35) & -8
	aJ = j(*U(p.Add(a, v(u(s))+28)))
	if v(base.I64_extend_i32_u(F)+base.I64_extend_i32_u(G)) <= v(aJ) {
		w = s
		x = F
		goto c
	}
	t = Fn59052(m, l3, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if t != 0 {
		goto d
	}
	c = 0
e:
	if r == 0 {
		goto f
	}
	base.MemoryFill(m, c, i(0), r)
f:
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(l)
	*H(p.Add(a, v(u(c))+2)) = h(e)
	*H(p.Add(a, u(c))) = h(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(e)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ak&64 == l {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	L = i(u(al) >> 13)
h:
	ao = L & 1023
	*H(p.Add(a, v(u(c))+4)) = h(ao)
	Fn53946(m, c, l1, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if e == 0 {
		goto i
	}
	N = l2 + 12
	O = 8
	P = 0
	y = O
	n = P
	o = P
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	Q = aq & 67108864
	if Q == 0 {
		f = o
		goto k
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	R = ar + n
	as = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 2))))
	if at&4095 != 0 {
		goto l
	}
	T = S & 32767
m:
	f = T
k:
	au = *I(p.Add(a, v(u(c))+8))
	z = au + y
	if f != 0 {
		goto n
	}
	A = 0
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N+f<<2)), 0, 4)))
	if 0 <= q {
		goto p
	}
	aa = -1
q:
	g = aa
	k = l0 + A
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(z+-8)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	ab = z + -4
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(ac)
	aC = i(*B(p.Add(a, v(u(l1))+47)))
	if aC&4 == ac {
		D = o
		goto r
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	ad = aD + n
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad+8)), 0, 2))))
	if aF&4095 != 0 {
		goto s
	}
	af = ae & 32767
t:
	D = af
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 156
	*I(p.Add(a, v(u(d))+8)) = 340804
	aK = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = aK
	Fn57954(m, l1, l2, D, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(N+D<<2)), 0, 4)))
	if aH&1073741824 == 0 {
		goto u
	}
	aI = 1
	*B(p.Add(a, u(ab))) = b(aI)
u:
	ag = o + 1
	if e != ag {
		y = y + 20
		n = n + 12
		o = ag
		goto j
	}
i:
	m.G0 = d + 16
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = x + G
	c = w + x
	goto e
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	w = t
	x = aj
	goto c
b:
	return 0
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if an&4 != 0 {
		goto v
	}
	K = 10
w:
	L = i(u(am) >> (uint(K) % 32))
	goto h
v:
	K = 20
	goto w
l:
	T = i(u(S) >> 16)
	goto m
n:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2+O+f<<2)), 0, 4)))
	A = av & 268435455
	goto o
p:
	if q&536870912 != 0 {
		goto x
	}
	V = 0
	if q&268435456 != 0 {
		g = V
		k = V
		goto a
	}
	W = 0
	X = q&268435455 - A
	switch X + 5 {
	case 0:
		g = W
		k = W
		goto a
	default:
		aa = X
		goto q
	case 3:
	}
x:
	if Q == 0 {
		Y = f
		goto y
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw+f<<1)), 0, 2))))
	Y = ax
y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+Y*12)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if C == 0 {
		Z = 0
		g = Z
		k = Z
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	g = aB
	k = aA
	goto a
s:
	af = i(u(ae) >> 16)
	goto t
}
func Fn61960(m *base.Module) {
	a := m.M
	var C, s, t, c, w, D, x, y, d, z, E, h, A, F i
	var f, n, g, o, e, l, q, r j
	_ = F
	C = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18699112, 4)))
	if s == C {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
		c = t
		for {
			f = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = f
			n = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = f
			w = c + 320
			if u(w) < u(t+s*320) {
				c = w
				continue
			}
			break
			break
		}
	}
	D = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18699128, 4)))
	if x == D {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
		d = y
		for {
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+176)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+200)), 0, 8))) = g
			o = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+224)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+232)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+256)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+264)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+280)), 0, 8))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(d+272)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(d+288)), 0, 8))) = g
			z = d + 320
			if u(z) < u(y+x*320) {
				d = z
				continue
			}
			break
			break
		}
	}
	E = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699208, 8))) = e
	*J(p.Add(a, k[43])) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699224, 8))) = e
	l = -1
	*J(p.Add(a, k[44])) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699272, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699280, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699296, 8))) = e
	*J(p.Add(a, k[45])) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699304, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699312, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699328, 8))) = e
	*J(p.Add(a, k[46])) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699336, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699344, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699352, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, 0, 18699360, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699368, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, 0, 18699376, 8))) = e
	*B(p.Add(a, k[47])) = b(E)
	*J(p.Add(a, base.MemoryEA(m, 0, 18699392, 8))) = e
	*J(p.Add(a, k[48])) = l
	h = -32
	for {
		q = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[49]))), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[50]))), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[51]))), 0, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[52]))), 0, 8))) = -1
		A = h + 32
		if u(A) < 288 {
			h = A
			continue
		}
		break
		break
	}
	F = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699784, 8))) = r
	*J(p.Add(a, k[53])) = r
	*J(p.Add(a, base.MemoryEA(m, 0, 18699800, 8))) = r
	*J(p.Add(a, k[54])) = -1
	return
}
func Fn62129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, e, H, c, w, J, K, r, L, x, f, N, O, P, y, z i
	var Q, R, S, T, V, W, X, A, C, Y, Z, aa, ab, g, d, s i
	var h, j, l, n, o, q, D, ac, E, ad, ae, af, ag, F, G i
	t = l1
	e = 0
	H = m.G0
	c = H - 800
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 796, 4))) = e
	*B(p.Add(a, v(u(c))+408)) = b(e)
	*I(p.Add(a, v(u(c))+600)) = e
	*B(p.Add(a, v(u(c))+604)) = b(e)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	if w != 0 {
		f = w
		goto f
	}
	J = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if K == J {
		goto k
	}
	r = Fn52043(m, 18711148)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+480)) = r
	if r != 0 {
		f = r
		goto f
	}
k:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(x)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(x)
g:
	m.G0 = c + 800
	return
f:
	*I(p.Add(a, v(u(c))+400)) = 1
	N = 37
	*B(p.Add(a, v(u(c))+208)) = b(N)
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if P == O {
		goto l
	}
	y = c + 208
	z = 1
	Q = *I(p.Add(a, base.MemoryEA(m, 108, 15996320, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 56, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i, i) i)(m, 15996320, y, z, y, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+400)) = S
l:
	V = 37
	*B(p.Add(a, v(u(c))+12)) = b(V)
	*I(p.Add(a, v(u(c))+204)) = 1
	if t != 4 {
		goto h
	}
	W = 0
	X = *I(p.Add(a, k[55]))
	if X == W {
		goto h
	}
	A = c + 12
	C = 1
	Y = *I(p.Add(a, base.MemoryEA(m, 108, 15996320, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i, i) i)(m, 15996320, A, C, A, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+204)) = aa
h:
	g = c + 604
	d = c + 408
	s = 1
m:
	*B(p.Add(a, v(u(c))+404)) = b(t)
	switch s + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	}
	if d == l2 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 4)))
	if 191 < u(h+-1) {
		goto p
	}
	*I(p.Add(a, v(u(c))+600)) = h
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l2, h)
c:
	if g == l3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	if 191 < u(j+-1) {
		goto d
	}
	*I(p.Add(a, v(u(c))+796)) = j
	if j == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l3, j)
a:
	D = Fn52062(m, 18711128, f, c+404, 396)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if u(D) < 2 {
		goto q
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 400, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ad)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 401, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(ae)
	af = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), u(af))
	goto g
b:
	return
i:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(G)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(G)
	goto g
d:
	*I(p.Add(a, v(u(c))+796)) = 0
	goto a
o:
	o = *I(p.Add(a, v(u(c))+400))
	if 191 < u(o+-1) {
		goto r
	}
	*I(p.Add(a, v(u(c))+600)) = o
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, d, c+208, o)
j:
	q = *I(p.Add(a, v(u(c))+204))
	if 191 < u(q+-1) {
		goto d
	}
	*I(p.Add(a, v(u(c))+796)) = q
	if q == 0 {
		goto a
	}
	base.MemoryCopy(m, g, c+12, q)
	goto a
n:
	if d == l2 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 4)))
	if 191 < u(l+-1) {
		goto s
	}
	*I(p.Add(a, v(u(c))+600)) = l
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l2, l)
e:
	n = *I(p.Add(a, v(u(c))+204))
	if 191 < u(n+-1) {
		goto d
	}
	*I(p.Add(a, v(u(c))+796)) = n
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, g, c+12, n)
	goto a
p:
	*I(p.Add(a, v(u(c))+600)) = 0
	goto c
s:
	*I(p.Add(a, v(u(c))+600)) = 0
	goto e
r:
	*I(p.Add(a, v(u(c))+600)) = 0
	goto j
q:
	ag = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), u(ag))
	F = s + 1
	if F != 4 {
		s = F
		goto m
	}
	goto i
	goto i
}
func Fn62994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, t, ab, ac, ad, F, ae, G, H, K, af, ag, L, ah, N i
	var O, ai, P, Q, aj, w, R, ak, al, am, x i
	var c, S, e, y, d, z, A, g, B, h, f, T, U, V, W, an j
	var C, D, E, k, l, ao, n, X, Y, o, Z, ap, q, r, aq, s j
	_ = al
	aa = m.G0
	b = aa - 96
	m.G0 = b
	t = l1 + 24
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if ab != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = t
a:
	O = 128
f:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t+O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = ai
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	P = b + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = c
	Q = b + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*I(p.Add(a, u(b))) = 11545188
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = c
	S = -1
	*J(p.Add(a, v(u(b))+24)) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = c
	*J(p.Add(a, v(u(b))+56)) = S
	aj = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+4)) = aj
	w = 1
	R = 0
	Fn62230(m, w, R, w, w, R, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	e = 0
	y = *J(p.Add(a, u(Q)))
	d = *J(p.Add(a, u(P)))
	al = base.B2i32(d == e)
	if d == e {
		goto h
	}
	z = y
i:
	A = *J(p.Add(a, v(u(b))+56))
	if d == e {
		goto j
	}
	g = A
k:
	B = *J(p.Add(a, v(u(b))+64))
	if d == e {
		goto l
	}
	h = B
m:
	f = *J(p.Add(a, v(u(b))+8))
	am = base.B2i32(f == 0)
	if am == 0 {
		goto n
	}
	C = z
	D = g
	E = h
	k = d
o:
	x = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	if k == 0 {
		goto b
	}
	if v(E) < v(D) {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = l * E
	*J(p.Add(a, v(u(l0))+48)) = l * D
	*J(p.Add(a, v(u(l0))+40)) = l * C
	ao = base.I64_div_u_s(C, k)
	*J(p.Add(a, v(u(l0))+56)) = l * ao
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = f
	if f == 0 {
		goto c
	}
	X = *J(p.Add(a, v(u(b))+24))
	Y = *J(p.Add(a, v(u(b))+32))
	if v(Y) < v(X) {
		goto c
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = o * Y
	*J(p.Add(a, v(u(l0))+88)) = o * X
	Z = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+80)) = o * Z
	ap = base.I64_div_u_s(Z, f)
	*J(p.Add(a, v(u(l0))+96)) = o * ap
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = d
	if d == e {
		goto d
	}
	if v(B) < v(A) {
		goto d
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = r * B
	*J(p.Add(a, v(u(l0))+128)) = r * A
	*J(p.Add(a, v(u(l0))+120)) = r * y
	aq = base.I64_div_u_s(y, d)
	*J(p.Add(a, v(u(l0))+136)) = r * aq
r:
	m.G0 = b + 96
	return
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	ad = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if F != 0 {
		goto s
	}
	G = 0
t:
	H = *I(p.Add(a, v(u(l1))+156))
	if u(G+-1) < u(ac) {
		goto u
	}
	K = t
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = K
	if H == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l1))+164))
	ag = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	if L != 0 {
		goto w
	}
	N = 0
x:
	if u(N+-1) < u(af) {
		O = 136
		goto f
	}
	goto a
s:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1968, 4)))
	G = ae
	goto t
u:
	K = H
	goto v
w:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1968, 4)))
	N = ah
	goto x
g:
	return
h:
	z = e
	goto i
j:
	g = -1
	goto k
l:
	h = 0
	goto m
n:
	T = *J(p.Add(a, v(u(b))+32))
	if v(T) < v(h) {
		goto y
	}
	U = T
z:
	V = *J(p.Add(a, v(u(b))+24))
	if v(g) < v(V) {
		goto A
	}
	W = V
B:
	an = *J(p.Add(a, v(u(b))+16))
	C = an + z
	D = W
	E = U
	k = f + d
	goto o
y:
	U = h
	goto z
A:
	W = g
	goto B
b:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = n
	goto p
c:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = q
	goto q
d:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = s
	goto r
}
func Fn63181(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, D, e, f, s, E, F, g, G, t, H, K, L, N, w, x i
	var y, O, P, Q, R, S, h, T, V, k, W, X, l, Y, Z, n i
	var aa, ab, z, o, ac, ad, ae, af, A, b, c, B, ag, ah, ai, aj i
	var ak, al, am, an, C, ao, q, ap, r, aq, ar i
	var as, at j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	*I(p.Add(a, v(u(l0))+432)) = d
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	*J(p.Add(a, v(u(l0))+436)) = as
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(D) <= u(d) {
		goto e
	}
	e = d
h:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>5)&134217724, i(18541104), 4)))))
	if f == 0 {
		goto e
	}
	s = e & 127
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(E) <= u(s) {
		goto e
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	g = F + s*896
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	if G&3 != 2 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+436))
	if 8 < u(w) {
		goto f
	}
	x = w
i:
	y = *I(p.Add(a, v(u(l0))+456))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, y, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		goto a
	}
j:
	S = *I(p.Add(a, v(u(l0))+436))
	switch S + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
a:
	C = 1
	*I(p.Add(a, v(u(l0))+440)) = C
	ao = *I(p.Add(a, v(u(l0))+436))
	q = ao + C
	*I(p.Add(a, v(u(l0))+436)) = q
	if u(q) < 9 {
		x = q
		goto i
	}
f:
	*J(p.Add(a, v(u(l0))+436)) = 4294967297
	ap = *I(p.Add(a, v(u(l0))+432))
	r = ap + 1
	*I(p.Add(a, v(u(l0))+432)) = r
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(r) < u(aq) {
		e = r
		goto h
	}
e:
	*J(p.Add(a, v(u(l0))+436)) = 4294967297
	ar = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+432)) = ar + 1
	return 137
c:
	return 0
d:
	B = *I(p.Add(a, v(u(l0))+456))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, B, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto g
	}
	ak = Fn63178(m, l0, g, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		goto g
	}
	at = *J(p.Add(a, v(u(l0))+432))
	*J(p.Add(a, v(u(l0))+444)) = at
	am = *I(p.Add(a, v(u(l0))+440))
	*I(p.Add(a, v(u(l0))+452)) = am + 1
	return 0
b:
	if b == 0 {
		goto a
	}
	c = b
	goto d
s:
	if z == 2 {
		goto t
	}
	A = 0
u:
	b = A
	goto b
r:
	af = *I(p.Add(a, v(u(l0))+440))
	if af != 1 {
		goto a
	}
	c = 18700608
	goto d
q:
	ae = *I(p.Add(a, v(u(l0))+440))
	if ae != 1 {
		goto a
	}
	c = 18700416
	goto d
p:
	o = *I(p.Add(a, v(u(l0))+440))
	if o == 0 {
		goto a
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(ac) < u(o) {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = ad + o*320 + -320
	goto b
o:
	z = *I(p.Add(a, v(u(l0))+440))
	if z != 1 {
		goto s
	}
	c = 18700032
	goto d
n:
	n = *I(p.Add(a, v(u(l0))+440))
	if n == 0 {
		goto a
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(aa) < u(n) {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = ab + n*320 + -320
	goto b
m:
	l = *I(p.Add(a, v(u(l0))+440))
	if l == 0 {
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(Y) < u(l) {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = Z + l<<8 + -256
	goto b
l:
	k = *I(p.Add(a, v(u(l0))+440))
	if k == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(W) < u(k) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = X + k<<8 + -256
	goto b
k:
	h = *I(p.Add(a, v(u(l0))+440))
	if h == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(T) < u(h) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = V + h<<8 + -256
	goto b
t:
	A = 18700224
	goto u
g:
	an = *I(p.Add(a, v(u(l0))+440))
	*I(p.Add(a, v(u(l0))+440)) = an + 1
	goto j
}
func Fn63197(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, D, e, f, s, E, F, g, G, t, H, K, L, N, w, x i
	var y, O, P, Q, R, S, h, T, V, k, W, X, l, Y, Z, n i
	var aa, ab, z, o, ac, ad, ae, af, A, b, c, B, ag, ah, ai, aj i
	var ak, al, am, an, C, ao, q, ap, r, aq, ar i
	var as, at j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	*I(p.Add(a, v(u(l0))+336)) = d
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	*J(p.Add(a, v(u(l0))+340)) = as
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(D) <= u(d) {
		goto e
	}
	e = d
h:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>5)&134217724, i(18542488), 4)))))
	if f == 0 {
		goto e
	}
	s = e & 127
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(E) <= u(s) {
		goto e
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	g = F + s*768
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	if G&3 != 2 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+340))
	if 8 < u(w) {
		goto f
	}
	x = w
i:
	y = *I(p.Add(a, v(u(l0))+360))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, y, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		goto a
	}
j:
	S = *I(p.Add(a, v(u(l0))+340))
	switch S + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
a:
	C = 1
	*I(p.Add(a, v(u(l0))+344)) = C
	ao = *I(p.Add(a, v(u(l0))+340))
	q = ao + C
	*I(p.Add(a, v(u(l0))+340)) = q
	if u(q) < 9 {
		x = q
		goto i
	}
f:
	*J(p.Add(a, v(u(l0))+340)) = 4294967297
	ap = *I(p.Add(a, v(u(l0))+336))
	r = ap + 1
	*I(p.Add(a, v(u(l0))+336)) = r
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(r) < u(aq) {
		e = r
		goto h
	}
e:
	*J(p.Add(a, v(u(l0))+340)) = 4294967297
	ar = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+336)) = ar + 1
	return 137
c:
	return 0
d:
	B = *I(p.Add(a, v(u(l0))+360))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, B, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto g
	}
	ak = Fn63194(m, l0, g, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		goto g
	}
	at = *J(p.Add(a, v(u(l0))+336))
	*J(p.Add(a, v(u(l0))+348)) = at
	am = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, v(u(l0))+356)) = am + 1
	return 0
b:
	if b == 0 {
		goto a
	}
	c = b
	goto d
s:
	if z == 2 {
		goto t
	}
	A = 0
u:
	b = A
	goto b
r:
	af = *I(p.Add(a, v(u(l0))+344))
	if af != 1 {
		goto a
	}
	c = 18700608
	goto d
q:
	ae = *I(p.Add(a, v(u(l0))+344))
	if ae != 1 {
		goto a
	}
	c = 18700416
	goto d
p:
	o = *I(p.Add(a, v(u(l0))+344))
	if o == 0 {
		goto a
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(ac) < u(o) {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = ad + o*320 + -320
	goto b
o:
	z = *I(p.Add(a, v(u(l0))+344))
	if z != 1 {
		goto s
	}
	c = 18700032
	goto d
n:
	n = *I(p.Add(a, v(u(l0))+344))
	if n == 0 {
		goto a
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(aa) < u(n) {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = ab + n*320 + -320
	goto b
m:
	l = *I(p.Add(a, v(u(l0))+344))
	if l == 0 {
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(Y) < u(l) {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = Z + l<<8 + -256
	goto b
l:
	k = *I(p.Add(a, v(u(l0))+344))
	if k == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(W) < u(k) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = X + k<<8 + -256
	goto b
k:
	h = *I(p.Add(a, v(u(l0))+344))
	if h == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(T) < u(h) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = V + h<<8 + -256
	goto b
t:
	A = 18700224
	goto u
g:
	an = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, v(u(l0))+344)) = an + 1
	goto j
}
func Fn63229(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, D, e, f, s, E, F, g, G, t, H, K, L, N, w, x i
	var y, O, P, Q, R, S, h, T, V, k, W, X, l, Y, Z, n i
	var aa, ab, z, o, ac, ad, ae, af, A, b, c, B, ag, ah, ai, aj i
	var ak, al, am, an, C, ao, q, ap, r, aq, ar i
	var as, at j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+176)) = d
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	*J(p.Add(a, v(u(l0))+180)) = as
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(D) <= u(d) {
		goto e
	}
	e = d
h:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>5)&134217724, i(18541796), 4)))))
	if f == 0 {
		goto e
	}
	s = e & 127
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(E) <= u(s) {
		goto e
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	g = F + s*576
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	if G&3 != 2 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+180))
	if 8 < u(w) {
		goto f
	}
	x = w
i:
	y = *I(p.Add(a, v(u(l0))+200))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, y, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		goto a
	}
j:
	S = *I(p.Add(a, v(u(l0))+180))
	switch S + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
a:
	C = 1
	*I(p.Add(a, v(u(l0))+184)) = C
	ao = *I(p.Add(a, v(u(l0))+180))
	q = ao + C
	*I(p.Add(a, v(u(l0))+180)) = q
	if u(q) < 9 {
		x = q
		goto i
	}
f:
	*J(p.Add(a, v(u(l0))+180)) = 4294967297
	ap = *I(p.Add(a, v(u(l0))+176))
	r = ap + 1
	*I(p.Add(a, v(u(l0))+176)) = r
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(r) < u(aq) {
		e = r
		goto h
	}
e:
	*J(p.Add(a, v(u(l0))+180)) = 4294967297
	ar = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+176)) = ar + 1
	return 137
c:
	return 0
d:
	B = *I(p.Add(a, v(u(l0))+200))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, B, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto g
	}
	ak = Fn63226(m, l0, g, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		goto g
	}
	at = *J(p.Add(a, v(u(l0))+176))
	*J(p.Add(a, v(u(l0))+188)) = at
	am = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+196)) = am + 1
	return 0
b:
	if b == 0 {
		goto a
	}
	c = b
	goto d
s:
	if z == 2 {
		goto t
	}
	A = 0
u:
	b = A
	goto b
r:
	af = *I(p.Add(a, v(u(l0))+184))
	if af != 1 {
		goto a
	}
	c = 18700608
	goto d
q:
	ae = *I(p.Add(a, v(u(l0))+184))
	if ae != 1 {
		goto a
	}
	c = 18700416
	goto d
p:
	o = *I(p.Add(a, v(u(l0))+184))
	if o == 0 {
		goto a
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(ac) < u(o) {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = ad + o*320 + -320
	goto b
o:
	z = *I(p.Add(a, v(u(l0))+184))
	if z != 1 {
		goto s
	}
	c = 18700032
	goto d
n:
	n = *I(p.Add(a, v(u(l0))+184))
	if n == 0 {
		goto a
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(aa) < u(n) {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = ab + n*320 + -320
	goto b
m:
	l = *I(p.Add(a, v(u(l0))+184))
	if l == 0 {
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(Y) < u(l) {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = Z + l<<8 + -256
	goto b
l:
	k = *I(p.Add(a, v(u(l0))+184))
	if k == 0 {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(W) < u(k) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = X + k<<8 + -256
	goto b
k:
	h = *I(p.Add(a, v(u(l0))+184))
	if h == 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(T) < u(h) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = V + h<<8 + -256
	goto b
t:
	A = 18700224
	goto u
g:
	an = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = an + 1
	goto j
}
func Fn63920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, J, y, K, d, L, j, N, O, l, P, Q, n, R, S, o i
	var T, V, q, z, r, W, X, s, Y, Z, A, aa, t, ab, ac, C i
	var ad, D, ae, w, af, ag, E, ah, F, ai, G, e, f, g, h, x i
	var aj, c i
	H = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if H != 1 {
		c = 137
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	if y == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, K, l1, y)
d:
	d = 134
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch L + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	default:
		c = d
	}
a:
	return c
c:
	*B(p.Add(a, v(u(l0))+24)) = b(h)
	*I(p.Add(a, v(u(l0))+20)) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*B(p.Add(a, v(u(l0))+26)) = b(base.B2i32(x == 13))
	aj = (base.B2i32(16 < u(x)) | i(base.Ui32(i(24575))>>(uint(x&131071)%32))) & 1
	*B(p.Add(a, v(u(l0))+25)) = b(aj)
	c = 0
	goto a
b:
	if e == 0 {
		c = d
		goto a
	}
	g = e
	h = f
	goto c
s:
	if z == 2 {
		goto t
	}
	G = 0
u:
	e = G
	f = q
	goto b
r:
	F = 1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if ai != F {
		c = d
		goto a
	}
	g = 18700800
	h = F
	goto c
l:
	E = 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if ah != E {
		c = d
		goto a
	}
	g = 18700608
	h = E
	goto c
q:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if w == 0 {
		c = d
		goto a
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(af) < u(w) {
		c = d
		goto a
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	e = ag + w*192 + -192
	f = 1
	goto b
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if D == 0 {
		c = d
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2+i(k[56]))), 0, 4)))
	e = ae
	f = 0
	goto b
k:
	C = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if ad != C {
		c = d
		goto a
	}
	g = 18700416
	h = C
	goto c
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if t == 0 {
		c = d
		goto a
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(ab) < u(t) {
		c = d
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	e = ac + t*320 + -320
	f = 1
	goto b
o:
	A = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aa != A {
		c = d
		goto a
	}
	g = 18700992
	h = A
	goto c
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if s == 0 {
		c = d
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(Y) < u(s) {
		c = d
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	e = Z + s*192 + -192
	f = 1
	goto b
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if r == 0 {
		c = d
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(W) < u(r) {
		c = d
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	e = X + r<<8 + -256
	f = 1
	goto b
i:
	q = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if z != q {
		goto s
	}
	g = 18700032
	h = q
	goto c
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if o == 0 {
		c = d
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(T) < u(o) {
		c = d
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	e = V + o*320 + -320
	f = 1
	goto b
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if n == 0 {
		c = d
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(R) < u(n) {
		c = d
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	e = S + n<<8 + -256
	f = 1
	goto b
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l == 0 {
		c = d
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(P) < u(l) {
		c = d
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	e = Q + l<<8 + -256
	f = 1
	goto b
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if j == 0 {
		c = d
		goto a
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(N) < u(j) {
		c = d
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	e = O + j<<8 + -256
	f = 1
	goto b
t:
	G = 18700224
	goto u
}
func Fn63967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aa, c, N, E, O, K, f, g, e, h, k, d, ab, ac, L i
	var ad, s, ae, af, ag, ah, ai, aj, ak, al, am, t, an, w, ao, l i
	var n, o, q, r, F, G, ap, aq, ar, y, P, as, Q, R, at, au i
	var av, aw, ax, S, ay, az, T, aA, x, aB, V, aC, aD, W, aE i
	var aF, aG, aH, aI, aJ, aK, X, z, aL, aM, aN, aO, aP, aQ, Y, A j
	var aR, aS, aT, aU, aV, aW, Z, C, aX j
	D = 0
	aa = m.G0
	c = aa - 432
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 1))) = b(D)
	*I(p.Add(a, v(u(c))+424)) = D
	N = 16044356
	*I(p.Add(a, v(u(c))+420)) = N
	E = 1
	*I(p.Add(a, v(u(c))+416)) = E
	O = 1499037
	*I(p.Add(a, v(u(c))+412)) = O
	*B(p.Add(a, v(u(c))+408)) = b(D)
	*I(p.Add(a, v(u(c))+404)) = D
	*I(p.Add(a, v(u(c))+400)) = N
	*I(p.Add(a, v(u(c))+396)) = E
	*I(p.Add(a, v(u(c))+392)) = O
	K = l3
	f = c + 392
	g = c + 412
	e = 4
	h = E
	k = E
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if d == 0 {
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+i(u(L)>>3))), 0, 1))))
	if i(u(ad)>>(uint(L&7)%32))&1 == 0 {
		l = f
		n = g
		o = e
		q = h
		r = k
		goto a
	}
	switch L {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		l = f
		n = g
		o = e
		q = h
		r = k
	}
a:
	K = K + 4
	f = l
	g = n
	e = o
	h = q
	k = r
	goto h
b:
	aB = i(*B(p.Add(a, v(u(c))+408)))
	if aB != 1 {
		goto o
	}
	V = 0
	*I(p.Add(a, v(u(c))+404)) = V
	*B(p.Add(a, v(u(c))+408)) = b(V)
	aC = *I(p.Add(a, v(u(c))+392))
	Fn9058(m, aC)
	a = m.M
o:
	aD = i(*B(p.Add(a, v(u(c))+428)))
	if aD != 1 {
		goto p
	}
	W = 0
	*I(p.Add(a, v(u(c))+424)) = W
	*B(p.Add(a, v(u(c))+428)) = b(W)
	aE = *I(p.Add(a, v(u(c))+412))
	Fn9058(m, aE)
	a = m.M
p:
	m.G0 = c + 432
	return x
c:
	aw = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 1))))
	if ax != 1 {
		goto q
	}
	S = 0
	*I(p.Add(a, v(u(c))+404)) = S
	*B(p.Add(a, v(u(c))+408)) = b(S)
	ay = *I(p.Add(a, v(u(c))+392))
	Fn9058(m, ay)
	a = m.M
q:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 1))))
	if az != 1 {
		goto r
	}
	T = 0
	*I(p.Add(a, v(u(c))+424)) = T
	*B(p.Add(a, v(u(c))+428)) = b(T)
	aA = *I(p.Add(a, v(u(c))+412))
	Fn9058(m, aA)
	a = m.M
r:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	return 0
i:
	F = 151
	if e&255 == 6 {
		x = F
		goto b
	}
	if u((e+-20)&255) < 237 {
		x = F
		goto b
	}
	if u(h+-3) < 4294967294 {
		x = F
		goto b
	}
	if u(k+-3) < 4294967294 {
		x = F
		goto b
	}
	G = 0
	*B(p.Add(a, v(u(c))+196)) = b(G)
	*I(p.Add(a, v(u(c))+388)) = G
	*B(p.Add(a, u(c))) = b(G)
	*I(p.Add(a, v(u(c))+192)) = G
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn61976(m, c+196, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	P = *I(p.Add(a, u(f)))
	if e&255 != 4 {
		goto s
	}
	Fn61978(m, c, P, y)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
g:
	Q = 1
	R = Fn62122(m, base.I32_extend8_s(e), c+196, c, base.B2i32(h == Q), base.B2i32(k == Q))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if R != 0 {
		x = R
		goto b
	}
	au = Fn63968(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	x = au
	goto b
n:
	w = *I(p.Add(a, v(u(d))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	switch ao + -1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
		Z = 0
	case 7:
		goto x
	}
y:
	C = Z
d:
	l = f
	n = g
	o = e
	q = h
	r = base.I32_wrap_i64(C)
	goto a
m:
	t = *I(p.Add(a, v(u(d))+4))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	switch an + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		Y = 0
	case 7:
		goto D
	}
E:
	A = Y
e:
	l = f
	n = g
	o = e
	q = base.I32_wrap_i64(A)
	r = k
	goto a
l:
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 76, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, d, 0, c+392)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	l = al
	n = g
	o = e
	q = h
	r = k
	goto a
k:
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 76, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, d, 0, c+412)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	l = f
	n = ah
	o = e
	q = h
	r = k
	goto a
j:
	s = *I(p.Add(a, v(u(d))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	switch ae + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		X = 0
	case 7:
		goto J
	}
K:
	z = X
f:
	l = f
	n = g
	o = base.I32_wrap_i64(z)
	q = h
	r = k
	goto a
J:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	X = aK
	goto K
I:
	aJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
	z = aJ
	goto f
H:
	aH = j(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	aI = j(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	z = aH | aI<<16
	goto f
G:
	aG = j(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	z = aG
	goto f
F:
	aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	z = aF
	goto f
D:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	Y = aQ
	goto E
C:
	aP = j(*U(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
	A = aP
	goto e
B:
	aN = j(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	A = aN | aO<<16
	goto e
A:
	aM = j(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	A = aM
	goto e
z:
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	A = aL
	goto e
x:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	Z = aW
	goto y
w:
	aV = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))))
	C = aV
	goto d
v:
	aT = j(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	aU = j(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	C = aT | aU<<16
	goto d
u:
	aS = j(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	C = aS
	goto d
t:
	aR = j(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	C = aR
	goto d
s:
	if 191 < u(y+-1) {
		goto L
	}
	*I(p.Add(a, v(u(c))+192)) = y
	if y == 0 {
		goto g
	}
	base.MemoryCopy(m, c, P, y)
	goto g
L:
	*I(p.Add(a, v(u(c))+192)) = 0
	goto g
}
func Fn65660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, l, F, G, c, J, K, L, j, N, e, O, P, Q, R i
	var S, T, U, V, W, X, Y, k, Z, aa, n, ab, ac, o, ad, q i
	var ae, af, ag, ah, ai, aj, d, ak, r, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, s, ax, ay, az, aA, t, aB, w, aC, aD, aE i
	var aF, aG, aH, aI, aJ, f, x, aK, y, z, A, C, aL, g i
	D = *I(p.Add(a, base.MemoryEA32(m, u(l1), 68, 72)))
	if D == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA32(m, u(l1), 72, 76)))
	if E != 0 {
		g = 0
		goto d
	}
g:
	l = 1
	F = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA32(m, u(F), 16, 20)))
	c = m.T0[G].(func(*base.Module, i, i) i)(m, l0, 512)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		g = l
		goto d
	}
	*I(p.Add(a, v(u(l1))+68)) = c
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA32(m, u(K), 16, 20)))
	j = m.T0[L].(func(*base.Module, i, i) i)(m, l0, 256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l1), 72, 76))) = j
	if j == 0 {
		g = l
		goto d
	}
	e = 0
h:
	O = *I(p.Add(a, base.MemoryEA32(m, u(l1), 108, 112)))
	P = *I(p.Add(a, base.MemoryEA32(m, u(O), 8, 12)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l1, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 1 < u(Q) {
		goto i
	}
	S = *I(p.Add(a, v(u(l1))+92))
	if S != 2 {
		goto e
	}
	T = *I(p.Add(a, v(u(l1))+108))
	U = *I(p.Add(a, base.MemoryEA32(m, u(T), 8, 12)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l1, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
i:
	X = 9
	*B(p.Add(a, base.MemoryEA32(m, u(c+e+256), 0, 1))) = b(X)
b:
	o = e + 1
	if o != 256 {
		e = o
		goto h
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA32(m, u(c), 320, 321))) = b(ad)
	q = 0
	*B(p.Add(a, v(u(c))+298)) = b(q)
	ae = 520
	*H(p.Add(a, base.MemoryEA32(m, u(c), 351, 353))) = h(ae)
	af = 8
	*B(p.Add(a, v(u(c))+292)) = b(af)
	ag = 6
	*B(p.Add(a, v(u(c))+290)) = b(ag)
	ah = 3077
	*H(p.Add(a, v(u(c))+302)) = h(ah)
	ai = 11
	*B(p.Add(a, v(u(c))+295)) = b(ai)
	aj = 10
	*B(p.Add(a, v(u(c))+266)) = b(aj)
	d = q
j:
	ak = *I(p.Add(a, v(u(l1))+36))
	r = i(*B(p.Add(a, base.MemoryEA32(m, u(ak+d+1), 0, 1))))
	if r&3 == 0 {
		goto k
	}
	al = 2
	*B(p.Add(a, base.MemoryEA32(m, u(c+d), 0, 1))) = b(al)
c:
	t = d + 1
	if t != 256 {
		d = t
		goto j
	}
	aB = 2
	*B(p.Add(a, v(u(c))+36)) = b(aB)
	w = 8
	*B(p.Add(a, v(u(c))+62)) = b(w)
	*B(p.Add(a, v(u(c))+33)) = b(w)
	aC = 16
	*B(p.Add(a, v(u(c))+124)) = b(aC)
	aD = 2576
	*H(p.Add(a, v(u(c))+38)) = h(aD)
	*I(p.Add(a, v(u(c))+58)) = 134812693
	aE = 4623
	*H(p.Add(a, v(u(c))+46)) = h(aE)
	aF = 17
	*B(p.Add(a, u(c))) = b(aF)
	aG = 6402
	*H(p.Add(a, v(u(c))+95)) = h(aG)
	aH = 22
	*B(p.Add(a, v(u(c))+64)) = b(aH)
	aI = 19
	*B(p.Add(a, v(u(c))+42)) = b(aI)
	aJ = 2848
	*H(p.Add(a, v(u(c))+34)) = h(aJ)
	f = 0
l:
	x = i(*B(p.Add(a, base.MemoryEA32(m, u(c+f), 0, 1))))
	aK = base.B2i32(x == 2) | base.B2i32(x == 13)
	*B(p.Add(a, base.MemoryEA32(m, u(j+f), 0, 1))) = b(aK)
	y = f + 1
	if y != 256 {
		f = y
		goto l
	}
	z = 28
	*B(p.Add(a, v(u(c))+120)) = b(z)
	*B(p.Add(a, v(u(c))+88)) = b(z)
	A = 29
	*B(p.Add(a, v(u(c))+98)) = b(A)
	*B(p.Add(a, v(u(c))+66)) = b(A)
	C = 30
	*B(p.Add(a, v(u(c))+110)) = b(C)
	*B(p.Add(a, v(u(c))+78)) = b(C)
	aL = 31
	*B(p.Add(a, v(u(c))+36)) = b(aL)
	g = 0
d:
	return g
a:
	return 0
e:
	Y = *I(p.Add(a, v(u(l1))+36))
	k = i(*B(p.Add(a, base.MemoryEA32(m, u(Y+e+1), 0, 1))))
	if k&3 != 0 {
		Z = 8
		*B(p.Add(a, base.MemoryEA32(m, u(c+e+256), 0, 1))) = b(Z)
		goto b
	}
	if k&4 != 0 {
		aa = 4
		*B(p.Add(a, base.MemoryEA32(m, u(c+e+256), 0, 1))) = b(aa)
		goto b
	}
	n = c + e
	if k&8 != 0 {
		ab = 13
		*B(p.Add(a, base.MemoryEA32(m, u(n+256), 0, 1))) = b(ab)
		goto b
	}
	ac = 3
	*B(p.Add(a, base.MemoryEA32(m, u(n+256), 0, 1))) = b(ac)
	goto b
k:
	if r&4 != 0 {
		am = 13
		*B(p.Add(a, base.MemoryEA32(m, u(c+d), 0, 1))) = b(am)
		goto c
	}
	an = *I(p.Add(a, v(u(l1))+108))
	ao = *I(p.Add(a, base.MemoryEA32(m, u(an), 8, 12)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 1 < u(ap) {
		goto m
	}
	ar = *I(p.Add(a, v(u(l1))+92))
	if ar != 2 {
		goto f
	}
	as = *I(p.Add(a, v(u(l1))+108))
	at = *I(p.Add(a, base.MemoryEA32(m, u(as), 8, 12)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto f
	}
m:
	aw = 2
	*B(p.Add(a, base.MemoryEA32(m, u(c+d), 0, 1))) = b(aw)
	goto c
f:
	s = c + d
	ax = *I(p.Add(a, v(u(l1))+36))
	ay = i(*B(p.Add(a, base.MemoryEA32(m, u(ax+d+1), 0, 1))))
	if ay&8 != 0 {
		az = 24
		*B(p.Add(a, base.MemoryEA32(m, u(s), 0, 1))) = b(az)
		goto c
	}
	aA = 1
	*B(p.Add(a, base.MemoryEA32(m, u(s), 0, 1))) = b(aA)
	goto c
}
func Fn65798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aJ, k, Z, n, aa, ab, aK, ac, o, ad, ae, q, af, b, r, ag i
	var ah, ai, s, t, w, x, aj, y, d, z, ak, al, A, L, B, C i
	var am, aL, an, ao, ap, e, aq, ar, N, as, D, at, O, au, P, Q i
	var aM, R, c, S, av, aw, ax, ay, az, aA, aB, E, aC, T, U, F i
	var l, aD, f, aE, aF, aG, aH, V, W, aN, G, X, K, Y, aI, g i
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	if 7 < u(l4) {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = 0
	if l4 == 0 {
		goto d
	}
	base.MemoryCopy(m, k+8, l3, l4)
d:
	Z = 8
	n = Fn65798(m, l0, l1, l2, k+Z, Z, l4)
	a = m.M
	if u(l4) < u(n) {
		goto e
	}
	aa = n
f:
	if u(n) < 4294967177 {
		goto g
	}
	ab = n
h:
	g = ab
a:
	m.G0 = k + 16
	return g
c:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = 1
	o = aK + ac
	ad = o << (uint(ac) % 32)
	if ad == 0 {
		goto i
	}
	base.MemoryFill(m, l0, i(0), ad)
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = ae & 15
	if u(q) <= 10 {
		goto j
	}
	g = -44
	goto a
e:
	aa = -20
	goto f
g:
	ab = aa
	goto h
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q + 5
	af = l3 + l4
	b = af + -4
	r = af + -7
	ag = 4
	ah = i(32) << (uint(q) % 32)
	ai = 1
	s = 0
	t = l3
	w = i(u(ae) >> (uint(ag) % 32))
	x = ag
	aj = ai
	y = q + 6
	d = ah
	z = i(j(ah) | j(ai))
k:
	if aj&1 != 0 {
		R = s
		c = t
		S = w
		av = x
		goto l
	}
	ak = base.I32_ctz(w ^ -1 | -2147483648)
	if u(ak) < 24 {
		ap = s
		e = t
		aq = w
		ar = x
		N = ak
		goto m
	}
	al = s
	A = t
	L = x
n:
	if u(r) < u(A) {
		goto o
	}
	B = A + 3
	C = L
p:
	am = al + 36
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	an = i(u(aL) >> (uint(C) % 32))
	ao = base.I32_ctz(an ^ -1 | -2147483648)
	if 23 < u(ao) {
		al = am
		A = B
		L = C
		goto n
	}
	ap = am
	e = B
	aq = an
	ar = C
	N = ao
m:
	as = N & 30
	D = ar + as + 2
	at = 3
	O = i(u(N)>>1)*at + ap + i(u(aq)>>(uint(as)%32))&at
	if u(o) <= u(O) {
		G = O
		X = e
		K = D
		Y = z
		goto b
	}
	au = i(u(D) >> 3)
	if u(e) <= u(r) {
		goto q
	}
	if u(b) < u(e+au) {
		goto r
	}
q:
	P = e + au
	Q = D & 7
s:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = O
	c = P
	S = i(u(aM) >> (uint(Q) % 32))
	av = Q
l:
	aw = -1
	ax = S & (d + aw)
	ay = d<<1 + aw
	az = ay - z
	if u(az) <= u(ax) {
		goto t
	}
	E = ax
	aC = y + -1
u:
	T = 1
	U = E + -1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+R<<(uint(T)%32))), 0, 2))) = h(U)
	F = R + T
	l = aC + av
	if 0 < E {
		goto v
	}
	aD = U
w:
	f = aD + z
	if d <= f {
		aF = y
		aG = d
		goto x
	}
	if f < 2 {
		G = F
		X = c
		K = l
		Y = f
		goto b
	}
	aE = base.I32_clz(f)
	aF = 32 - aE
	aG = i(1) << (uint(aE^31) % 32)
x:
	if u(o) <= u(F) {
		G = F
		X = c
		K = l
		Y = f
		goto b
	}
	aH = i(u(l) >> 3)
	if u(c) <= u(r) {
		goto y
	}
	if u(b) < u(c+aH) {
		goto z
	}
y:
	V = c + aH
	W = l & 7
A:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	s = F
	t = V
	w = i(u(aN) >> (uint(W) % 32))
	x = W
	aj = base.B2i32(U != 0)
	y = aF
	d = aG
	z = f
	goto k
b:
	aI = -20
	if Y != 1 {
		g = aI
		goto a
	}
	if u(G) <= u(o) {
		goto B
	}
	g = -48
	goto a
o:
	B = b
	C = ((A-r)<<3 + L) & 31
	goto p
r:
	P = b
	Q = ((e-b)<<3 + D) & 31
	goto s
t:
	aA = S & ay
	if aA < d {
		goto C
	}
	aB = az
D:
	E = aA - aB
	aC = y
	goto u
C:
	aB = 0
	goto D
v:
	aD = T - E
	goto w
z:
	V = b
	W = (l + (c-b)<<3) & 31
	goto A
B:
	if 32 < K {
		g = aI
		goto a
	}
	*I(p.Add(a, u(l1))) = G + -1
	g = X + (K+7)>>3 - l3
	goto a
}
func Fn66408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, c, n, U, V, W, r, X, Y, ax, G, Z, ay, az, aA, aB i
	var aa, aC, C, d, g, ab, aD, s, ac, ad, t, aE, w, ae, af, x i
	var aF, y, ag, ah, ai, z, aG, aj, k, e, f, aH, D, K, aI, ak i
	var al, am, L, N, E, o, q, F, an, aJ, ao, A, aK, aL, O, P i
	var ap, aq, Q, ar, aM, as, aN, aO, aP, aQ, at, aR, aS, aT, R, l i
	var aU, aV, aW, aX, aY i
	var aZ, au, T, av, a0, a1, a2, a3, a4 j
	_, _ = aU, aX
	aw = m.G0
	c = aw - 1120
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = c + 56
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = aZ
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = base.I32_wrap_i64(T)
	av = j(v(T) >> 32)
	if av != 4294967295 {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 8))) = au
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	V = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(c))+1096)) = c + 40
	if V == U {
		goto g
	}
	W = *I(p.Add(a, v(u(n))+4))
	r = V
	X = 0
	Y = W
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	G = Y + X
	Z = W + ax - G
	ay = i(*B(p.Add(a, u(r))))
	if ay != 1 {
		goto o
	}
	az = Fn66409(m, c+1096, r+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		goto h
	}
	l = 0
c:
	aU = Fn66407(m, c+40)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		m.G0 = c + 1120
		return l & 1
	}
b:
	aW = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn66407(m, c+40)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto p
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
p:
	return 0
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 8))) = au
	*I(p.Add(a, v(u(c))+1080)) = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = 0
	if v(T) < 4294967296 {
		goto i
	}
	C = n + base.I32_wrap_i64(av)
	d = n
q:
	g = C - d
	ab = 0
	if d&3 == ab {
		goto j
	}
	if g == 0 {
		goto j
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aD != 37 {
		goto r
	}
	o = d
	q = g
d:
	F = o
	an = q
s:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aJ != 37 {
		goto t
	}
	A = F
u:
	if A != 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+1100)) = g
	*I(p.Add(a, v(u(c))+1096)) = d
	a1 = *J(p.Add(a, v(u(c))+1096))
	*J(p.Add(a, v(u(c))+16)) = a1
	Fn66401(m, c+40, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
i:
	l = 1
	goto c
g:
	aC = i(*B(p.Add(a, u(n))))
	l = aC ^ 1
	goto c
h:
	aa = r + 24
	if aa != U {
		r = aa
		X = Z
		Y = G
		goto n
	}
	goto g
o:
	*J(p.Add(a, v(u(c))+1080)) = base.I64_extend_i32_u(Z)<<32 | base.I64_extend_i32_u(G)
	a0 = *J(p.Add(a, v(u(c))+1080))
	*J(p.Add(a, v(u(c))+8)) = a0
	Fn66401(m, c+40, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto h
v:
	*I(p.Add(a, v(u(c))+1096)) = d
	*I(p.Add(a, v(u(c))+1100)) = A - d
	a2 = *J(p.Add(a, v(u(c))+1096))
	*J(p.Add(a, v(u(c))+32)) = a2
	Fn66401(m, c+40, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	O = 0
	P = A + 1
	if u(C) <= u(P) {
		l = O
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 14735424, 1))))
	if aq < 0 {
		goto w
	}
	Q = 0
	ar = *I(p.Add(a, v(u(c))+1116))
	if ar < Q {
		l = Q
		goto c
	}
	*B(p.Add(a, v(u(c))+1110)) = b(aq)
	aM = 2304
	*H(p.Add(a, v(u(c))+1108)) = h(aM)
	*J(p.Add(a, v(u(c))+1100)) = -1
	as = ar + 1
	*I(p.Add(a, v(u(c))+1116)) = as
	*I(p.Add(a, v(u(c))+1096)) = as
	aN = Fn66409(m, c+1080, c+1096)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto e
	}
	l = Q
	goto c
f:
	A = 0
	goto u
a:
	if k == 0 {
		goto f
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aH == 37 {
		N = e
		E = f
		goto k
	}
	if u(f) < 4 {
		N = e
		E = f
		goto k
	}
	D = e
	K = f
x:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ak = aI ^ 623191333
	al = -2139062144
	if (16843008-ak|ak)&al != al {
		o = D
		q = K
		goto d
	}
	am = D + 4
	L = K + -4
	if 3 < u(L) {
		D = am
		K = L
		goto x
	}
	N = am
	E = L
k:
	if E == 0 {
		goto f
	}
	o = N
	q = E
	goto d
j:
	k = base.B2i32(g != ab)
	e = d
	f = g
	goto a
r:
	s = g + -1
	ac = 0
	ad = base.B2i32(s != ac)
	t = d + 1
	if t&3 == ac {
		k = ad
		e = t
		f = s
		goto a
	}
	if s == 0 {
		k = ad
		e = t
		f = s
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aE == 37 {
		o = t
		q = s
		goto d
	}
	w = g + -2
	ae = 0
	af = base.B2i32(w != ae)
	x = d + 2
	if x&3 == ae {
		k = af
		e = x
		f = w
		goto a
	}
	if w == 0 {
		k = af
		e = x
		f = w
		goto a
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aF == 37 {
		o = x
		q = w
		goto d
	}
	y = g + -3
	ag = 0
	ah = base.B2i32(y != ag)
	ai = 3
	z = d + ai
	if z&ai == ag {
		k = ah
		e = z
		f = y
		goto a
	}
	if y == 0 {
		k = ah
		e = z
		f = y
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aG == 37 {
		o = z
		q = y
		goto d
	}
	aj = g + -4
	k = base.B2i32(aj != 0)
	e = d + 4
	f = aj
	goto a
t:
	ao = an + -1
	if ao != 0 {
		F = F + 1
		an = ao
		goto s
	}
	goto f
l:
	if R != C {
		d = R
		goto q
	}
	goto i
e:
	R = A + 2
	goto l
w:
	if ap == 37 {
		goto y
	}
	aP = 19
	*B(p.Add(a, v(u(c))+1110)) = b(aP)
	aQ = 2304
	*H(p.Add(a, v(u(c))+1108)) = h(aQ)
	*J(p.Add(a, v(u(c))+1100)) = -1
	at = Fn66435(m, P, C, c+1096, c+1116)
	a = m.M
	if at == 0 {
		l = O
		goto c
	}
	aR = Fn66409(m, c+1080, c+1096)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		R = at
		goto l
	}
	l = O
	goto c
y:
	*I(p.Add(a, v(u(c))+1100)) = 1
	*I(p.Add(a, v(u(c))+1096)) = 1499037
	a3 = *J(p.Add(a, v(u(c))+1096))
	*J(p.Add(a, v(u(c))+24)) = a3
	Fn66401(m, c+40, c+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto e
	goto e
}
