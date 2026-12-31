package p189

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p188"
	"sync/atomic"
	p "unsafe"
)

func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, P, s, bp, au, av, aw, A, f, Q, R, ax, bq, S, br, bs i
	var bt, ay, az, bu, bv, bw, T, bx, by, U, bz, g, V, t, bA, aA i
	var aB, aC, C, h, W, X, aD, bB, Y, bC, bD, bE, aE, aF, bF, bG i
	var bH, Z, bI, bJ, aa, bK, w, ab, x, bL, aG, aH, aI, D, j, ac i
	var ad, aJ, bM, ae, bN, bO, bP, aK, aL, bQ, bR, bS, af, bT, bU, aM i
	var bV, l, bW, d, bX, bY, e, bZ, c, b0, aN, b1, b2, aO, b3, aP i
	var b4, b5, b6, aQ, b7, aR, b8, b9, aS, aT, ca, cb, cc, cd, ce, cf i
	var cg, aU, ch, ci, cj, ck, cl, cm, cn, aV, ag, E, co, F, aW, aX i
	var G, aY, aZ, cp, a0, cq, a1, H, ah, a2, ai, J, cr, K, a3, a4 i
	var L, a5, a6, cs, a7, ct, a8, N, aj, cu, cv, a9, cw, y, ak, z i
	var cx, ba, bb, bc, O, n, al, am, bd, cy, an, cz, cA, cB, be, bf i
	var cC, cD, cE, ao, bg, cF, bh, bi, ap, aq, b, o, q, cG, bj, cH i
	var bk, cI, ar, bl, bm, bn, as, at, cJ, cK, bo, cL i
	_, _, _, _, _ = bq, bB, bM, cn, cy
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = P + -1
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if bp&4 == 0 {
		goto s
	}
	au = *I(p.Add(a, v(u(r))+8))
	av = 0
	if av < au {
		goto t
	}
	aw = av
u:
	A = 0
	f = A
	Q = A
	R = A
	ax = A
v:
	if aw == f {
		goto w
	}
	bq = base.B2i32(s == f)
	if s == f {
		goto x
	}
	S = ax
y:
	br = *I(p.Add(a, u(r)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+Q)), 0, 4)))
	bt = Fn1357(m, bs)
	a = m.M
	if s == f {
		goto z
	}
	ay = 0
A:
	f = f + 1
	Q = Q + 4
	R = (S^-1)&32 + R + ay
	ax = S
	goto v
b:
	Fn1371(m, q)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if bj == 0 {
		goto B
	}
	*I(p.Add(a, v(u(b))+36)) = bj + -1
C:
	Fn1420(m, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	return o
e:
	b = ap
	o = aq
	q = 0
	goto b
l:
	ap = bi
	aq = -1
	goto e
D:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if g == 0 {
		goto m
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	t = V + -1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bA&4 == 0 {
		goto E
	}
	aA = *I(p.Add(a, v(u(g))+8))
	aB = 0
	if aB < aA {
		goto F
	}
	aC = aB
G:
	C = 0
	h = C
	W = C
	X = C
	aD = C
H:
	if aC == h {
		goto I
	}
	bB = base.B2i32(t == h)
	if t == h {
		goto J
	}
	Y = aD
K:
	bC = *I(p.Add(a, u(g)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+W)), 0, 4)))
	bE = Fn1357(m, bD)
	a = m.M
	if t == h {
		goto L
	}
	aE = 0
M:
	h = h + 1
	W = W + 4
	X = (Y^-1)&32 + X + aE
	aD = Y
	goto H
f:
	if T < 10001 {
		goto D
	}
	Fn2571(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn2573(m, 520658, 48, 27570)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 5, 103, U, U)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bi = U
	goto l
s:
	if P != 0 {
		goto N
	}
	T = 0
	goto f
t:
	aw = au
	goto u
w:
	if P != 0 {
		goto O
	}
	az = 0
P:
	T = az
	goto f
x:
	S = -1
	goto y
z:
	ay = bt
	goto A
O:
	az = R
	goto P
N:
	bu = *I(p.Add(a, u(r)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+s<<2)), 0, 4)))
	bw = Fn1357(m, bv)
	a = m.M
	T = bw + s<<5
	goto f
a:
	return 0
m:
	w = *I(p.Add(a, v(u(l2))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = ab + -1
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if bL&4 == 0 {
		goto Q
	}
	aG = *I(p.Add(a, v(u(w))+8))
	aH = 0
	if aH < aG {
		goto R
	}
	aI = aH
S:
	D = 0
	j = D
	ac = D
	ad = D
	aJ = D
T:
	if aI == j {
		goto U
	}
	bM = base.B2i32(x == j)
	if x == j {
		goto V
	}
	ae = aJ
W:
	bN = *I(p.Add(a, u(w)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+ac)), 0, 4)))
	bP = Fn1357(m, bO)
	a = m.M
	if x == j {
		goto X
	}
	aK = 0
Y:
	j = j + 1
	ac = ac + 4
	ad = (ae^-1)&32 + ad + aK
	aJ = ae
	goto T
g:
	if Z < 10001 {
		goto m
	}
	Fn2571(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn2573(m, 520658, 54, 27570)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 5, 130, aa, aa)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bi = aa
	goto l
E:
	if V != 0 {
		goto Z
	}
	Z = 0
	goto g
F:
	aC = aA
	goto G
I:
	if V != 0 {
		goto aa
	}
	aF = 0
ab:
	Z = aF
	goto g
J:
	Y = -1
	goto K
L:
	aE = bE
	goto M
aa:
	aF = X
	goto ab
Z:
	bF = *I(p.Add(a, u(g)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+t<<2)), 0, 4)))
	bH = Fn1357(m, bG)
	a = m.M
	Z = bH + t<<5
	goto g
ac:
	l = -1
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	d = Fn1416(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if d != 0 {
		goto ad
	}
	ap = 0
	aq = l
	goto e
h:
	if 511 < af {
		goto ac
	}
	Fn2571(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn2573(m, 520658, 59, 27570)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aM = 0
	Fn2574(m, 5, 126, aM, aM)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	return 0
Q:
	if ab != 0 {
		goto ae
	}
	af = 0
	goto h
R:
	aI = aG
	goto S
U:
	if ab != 0 {
		goto af
	}
	aL = 0
ag:
	af = aL
	goto h
V:
	ae = -1
	goto W
X:
	aK = bP
	goto Y
af:
	aL = ad
	goto ag
ae:
	bQ = *I(p.Add(a, u(w)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+x<<2)), 0, 4)))
	bS = Fn1357(m, bR)
	a = m.M
	af = bS + x<<5
	goto h
ad:
	Fn1421(m, d)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = Fn1423(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	c = Fn1423(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if c == 0 {
		ap = d
		aq = l
		goto e
	}
	aN = *I(p.Add(a, v(u(l2))+72))
	if aN != 0 {
		goto ah
	}
	Fn2571(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn2573(m, 520658, 73, 27570)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aO = 0
	Fn2574(m, 5, 100, aO, aO)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b = d
	o = l
	q = c
	goto b
ah:
	aP = 0
	b4 = i(*B(p.Add(a, v(u(l2))+76)))
	if b4&1 == aP {
		aS = aN
		aT = aP
		goto ai
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	b6 = *I(p.Add(a, v(u(l2))+8))
	aQ = Fn1466(m, l2+80, b5, b6, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(l2))+72))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 4)))
	*I(p.Add(a, v(u(aR))+16)) = b8 | 4
	if aQ == 0 {
		b = d
		o = l
		q = c
		goto b
	}
	b9 = *I(p.Add(a, v(u(l2))+72))
	aS = b9
	aT = aQ
ai:
	ca = *I(p.Add(a, v(u(l2))+8))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 12, 4)))
	cd = m.T0[cc].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l2, c, l1, aS, ca, d, aT)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto aj
	}
	Fn2571(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn2573(m, 520658, 88, 27570)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aU = 0
	Fn2574(m, 5, 524291, aU, aU)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	b = d
	o = l
	q = c
	goto b
aj:
	ci = *I(p.Add(a, v(u(l2))+8))
	cj = Fn1369(m, e, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto i
	}
	cl = Fn1486(m, e, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto i
	}
	cn = 9391864
	if c == 0 {
		goto ak
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ag != 0 {
		goto al
	}
	E = 1
am:
	co = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if ag != co {
		H = E
		goto c
	}
	F = *I(p.Add(a, v(u(c))+4))
	aW = *I(p.Add(a, k[0]))
	if aW < F {
		H = E
		goto c
	}
	if ag != 0 {
		goto an
	}
	aX = -1
ao:
	if F < aW {
		goto n
	}
	G = F<<2 + -4
	aY = F + 1
ap:
	aZ = aY + -1
	if 1 <= aZ {
		goto aq
	}
	ah = 0
o:
	if ah < 1 {
		goto i
	}
	if c == 0 {
		goto ar
	}
	if e != 0 {
		goto as
	}
ar:
	if c != 0 {
		goto at
	}
	a2 = base.B2i32(e != 0)
au:
	aj = a2
p:
	if aj != 0 {
		goto av
	}
i:
	Fn2571(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn2573(m, 520658, 97, 27570)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a9 = 0
	Fn2574(m, 5, 128, a9, a9)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	b = d
	o = l
	q = c
	goto b
av:
	y = *I(p.Add(a, v(u(l2))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = ak + -1
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	if cx&4 == 0 {
		goto aw
	}
	ba = *I(p.Add(a, v(u(y))+8))
	bb = 0
	if bb < ba {
		goto ax
	}
	bc = bb
ay:
	O = 0
	n = O
	al = O
	am = O
	bd = O
az:
	if bc == n {
		goto aA
	}
	cy = base.B2i32(z == n)
	if z == n {
		goto aB
	}
	an = bd
aC:
	cz = *I(p.Add(a, u(y)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+al)), 0, 4)))
	cB = Fn1357(m, cA)
	a = m.M
	if z == n {
		goto aD
	}
	be = 0
aE:
	n = n + 1
	al = al + 4
	am = (an^-1)&32 + am + be
	bd = an
	goto az
ak:
	if c != 0 {
		goto aF
	}
	aV = 1
aG:
	ah = aV
	goto o
aF:
	aV = -1
	goto aG
al:
	E = -1
	goto am
c:
	ah = H
	goto o
an:
	aX = 1
	goto ao
n:
	H = aX
	goto c
aq:
	cp = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cp+G)), 0, 4)))
	cq = *I(p.Add(a, k[1]))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cq+G)), 0, 4)))
	if u(a1) < u(a0) {
		H = E
		goto c
	}
	if u(a1) <= u(a0) {
		G = G + -4
		aY = aZ
		goto ap
	}
	goto n
as:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ai != 0 {
		goto aH
	}
	J = 1
aI:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ai != cr {
		N = J
		goto d
	}
	K = *I(p.Add(a, v(u(c))+4))
	a3 = *I(p.Add(a, v(u(e))+4))
	if a3 < K {
		N = J
		goto d
	}
	if ai != 0 {
		goto aJ
	}
	a4 = -1
aK:
	if K < a3 {
		goto q
	}
	L = K<<2 + -4
	a5 = K + 1
aL:
	a6 = a5 + -1
	if 1 <= a6 {
		goto aM
	}
	aj = 0
	goto p
at:
	a2 = -1
	goto au
aH:
	J = -1
	goto aI
d:
	aj = N
	goto p
aJ:
	a4 = 1
	goto aK
q:
	N = a4
	goto d
aM:
	cs = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(cs+L)), 0, 4)))
	ct = *I(p.Add(a, u(e)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ct+L)), 0, 4)))
	if u(a8) < u(a7) {
		N = J
		goto d
	}
	if u(a8) <= u(a7) {
		L = L + -4
		a5 = a6
		goto aL
	}
	goto q
j:
	bg = base.I32_div_s(ao+7, i(8))
	if 0 <= bg {
		goto aN
	}
	bh = -1
aO:
	b = d
	o = bh
	q = c
	goto b
aw:
	if ak != 0 {
		goto aP
	}
	ao = 0
	goto j
ax:
	bc = ba
	goto ay
aA:
	if ak != 0 {
		goto aQ
	}
	bf = 0
aR:
	ao = bf
	goto j
aB:
	an = -1
	goto aC
aD:
	be = cB
	goto aE
aQ:
	bf = am
	goto aR
aP:
	cC = *I(p.Add(a, u(y)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC+z<<2)), 0, 4)))
	cE = Fn1357(m, cD)
	a = m.M
	ao = cE + z<<5
	goto j
aN:
	cF = Fn1378(m, c, l0, bg, 0, 1)
	a = m.M
	bh = cF
	goto aO
k:
	goto C
B:
	cH = *I(p.Add(a, v(u(b))+24))
	bk = cH + -1
	*I(p.Add(a, v(u(b))+24)) = bk
	cI = *I(p.Add(a, v(u(b))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(cI+bk<<2)), 0, 4)))
	bl = *I(p.Add(a, v(u(b))+32))
	if u(bl) <= u(ar) {
		goto r
	}
	bm = *I(p.Add(a, v(u(b))+12))
	bn = ar - bl
	*I(p.Add(a, v(u(b))+12)) = bm + bn
	as = bn
	at = (bm + -1) & 15
aS:
	if as == 0 {
		goto r
	}
	if at != 0 {
		goto aT
	}
	cJ = *I(p.Add(a, v(u(b))+4))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = cK
	bo = 15
aU:
	as = as + 1
	at = bo
	goto aS
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = ar
	goto k
aT:
	bo = at + -1
	goto aU
}
func Fn1931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, c, C, ag, ba, bb, bc, bd, ah, ai, aj, be, bf, bg, bh, ak i
	var D, E, F, bi, al, b, am, r, G, an, s, t, ao, ap, H, J i
	var aq, d, e, f, w, K, x, l, ar, as, at, au, av, aw, ax, ay i
	var az, L, aA, N, aB, O, aC, P, aD, Q, aE, R, aF, aG, g, h i
	var k, y, S, z, n, aH, aI, aJ, aK, aL, aM, aN, aO, aP, T, aQ i
	var V, aR, W, aS, X, aT, Y, aU, Z, aV, aa, ab, ac, bj, aW, A i
	var bk, B, ad, bl, ae, aX, bm, o i
	var aY, bn, aZ, bo, a0, a1, bp, a2, bq, q, a3, br, a4, a5, bs, a6 j
	var a7, bt, a8, bu, af j
	a9 = m.G0
	c = a9 - 48
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if ba != 0 {
		goto e
	}
	bb = Fn1388(m, l1, 9417604)
	a = m.M
	if bb < 0 {
		goto f
	}
e:
	bc = Fn1440(m, l0, l1, 9417504, l3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	o = bc
a:
	m.G0 = c + 48
	return o
f:
	ah = Fn1388(m, 9417504, l1)
	a = m.M
	if ah != 0 {
		goto g
	}
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = ai
	o = 1
	goto a
b:
	return 0
g:
	aj = 1
	if ah < aj {
		goto h
	}
	if l0 == l1 {
		o = aj
		goto a
	}
	be = Fn1369(m, l0, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	o = base.B2i32(be != 0)
	goto a
h:
	if l0 == l1 {
		b = C
		goto c
	}
	bg = Fn1370(m, l0, 6)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto i
	}
	o = 0
	goto a
c:
	am = 6
	if am < ag {
		goto j
	}
	r = am
k:
	G = r + -6
	an = 0
	s = an
	t = an
l:
	if G != s {
		goto m
	}
	ao = 6
	if u(G) < u(ao) {
		goto n
	}
	ap = ao
o:
	H = ap + r + -12
	J = r<<2 + (c + 24) + -24
p:
	if s == H {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 0
	H = H + 1
	J = J + 4
	goto p
i:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = ak
	E = C
	F = 6
r:
	if F != 0 {
		bi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = bi
		al = 4
		D = D + al
		E = E + al
		F = F + -1
		goto r
	}
	b = ak
	goto c
j:
	r = ag
	goto k
m:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(C+24+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24+t)), 0, 4))) = bm
	s = s + 1
	t = t + 4
	goto l
n:
	ap = G
	goto o
q:
	aY = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))))
	bn = j(*U(p.Add(a, v(u(c))+24)))
	aZ = aY + bn
	bo = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	a0 = aZ + bo
	*U(p.Add(a, u(b))) = u(a0)
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))))
	bp = j(*U(p.Add(a, v(u(c))+28)))
	a2 = a1 + bp
	bq = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))))
	q = 32
	a3 = a2 + bq + j(v(a0)>>(uint(q)%64))
	*U(p.Add(a, v(u(b))+4)) = u(a3)
	br = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
	a4 = j(*U(p.Add(a, v(u(c))+32)))
	a5 = aZ + br + j(v(a3)>>(uint(q)%64)) + a4
	*U(p.Add(a, v(u(b))+8)) = u(a5)
	bs = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	a6 = j(*U(p.Add(a, v(u(c))+36)))
	a7 = a2 + bs + a6 + j(v(a5)>>(uint(q)%64))
	*U(p.Add(a, v(u(b))+12)) = u(a7)
	bt = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))))
	a8 = a4 + aY + bt + j(v(a7)>>(uint(q)%64))
	*U(p.Add(a, v(u(b))+16)) = u(a8)
	bu = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))))
	af = a6 + a1 + bu + j(v(a8)>>(uint(q)%64))
	*U(p.Add(a, v(u(b))+20)) = u(af)
	aq = 1
	if v(af) < 4294967296 {
		aF = aq
		goto d
	}
	d = b
	e = b
	f = base.I32_wrap_i64(j(v(af)>>32))*24 + 9417656
	w = 0
	K = 6
s:
	if 3 < u(K) {
		goto t
	}
	x = w
	l = 0
u:
	if 8 == l {
		goto v
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 4)))
	as = ar - x
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4))) = as - at
	x = base.B2i32(u(as) < u(at)) + base.B2i32(u(ar) < u(x))
	l = l + 4
	goto u
d:
	if aF&1 != 0 {
		goto w
	}
	aG = c
x:
	g = c
	h = b
	k = 9417680
	y = 0
	S = 6
y:
	if 3 < u(S) {
		goto z
	}
	z = y
	n = 0
A:
	if 8 == n {
		goto B
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 4)))
	aI = aH - z
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 4))) = aI - aJ
	z = base.B2i32(u(aI) < u(aJ)) + base.B2i32(u(aH) < u(z))
	n = n + 4
	goto A
v:
	aF = base.B2i32(x != 0)
	goto d
t:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	av = au - w
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = av - aw
	if u(au) < u(w) {
		goto C
	}
	ax = 0
D:
	ay = 4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e+ay)), 0, 4)))
	L = ax - base.B2i32(u(av) < u(aw)) + az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f+ay)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = L - aA
	N = 8
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 4)))
	O = aB - base.B2i32(u(L) < u(aA)) - base.B2i32(u(az) < u(L))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4))) = O - aC
	P = 12
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 4)))
	Q = aD - base.B2i32(u(O) < u(aC)) - base.B2i32(u(aB) < u(O))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 4))) = Q - aE
	R = 16
	d = d + R
	e = e + R
	f = f + R
	w = base.B2i32(u(aD) < u(Q)) + base.B2i32(u(Q) < u(aE))
	K = K + -4
	goto s
C:
	ax = -1
	goto D
w:
	aG = b
	goto x
B:
	if z != 0 {
		goto E
	}
	aV = c
F:
	aa = b
	ab = aV
	ac = 6
G:
	if ac == 0 {
		goto H
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bj
	aW = 4
	aa = aa + aW
	ab = ab + aW
	ac = ac + -1
	goto G
z:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aL = aK - y
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aL - aM
	if u(aK) < u(y) {
		goto I
	}
	aN = 0
J:
	aO = 4
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h+aO)), 0, 4)))
	T = aN - base.B2i32(u(aL) < u(aM)) + aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k+aO)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = T - aQ
	V = 8
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 4)))
	W = aR - base.B2i32(u(T) < u(aQ)) - base.B2i32(u(aP) < u(T))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = W - aS
	X = 12
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h+X)), 0, 4)))
	Y = aT - base.B2i32(u(W) < u(aS)) - base.B2i32(u(aR) < u(W))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(k+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+X)), 0, 4))) = Y - aU
	Z = 16
	g = g + Z
	h = h + Z
	k = k + Z
	y = base.B2i32(u(aT) < u(Y)) + base.B2i32(u(Y) < u(aU))
	S = S + -4
	goto y
I:
	aN = -1
	goto J
E:
	aV = aG
	goto F
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 6
	A = *I(p.Add(a, v(u(l0))+4))
	if A < 1 {
		aX = A
		goto K
	}
	bk = *I(p.Add(a, u(l0)))
	B = A
	ad = A<<2 + bk + -4
L:
	if 1 <= B {
		goto M
	}
	ae = 0
N:
	*I(p.Add(a, v(u(l0))+4)) = ae
	aX = ae
K:
	if aX != 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
O:
	o = aq
	goto a
M:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bl != 0 {
		ae = B
		goto N
	}
	B = B + -1
	ad = ad + -4
	goto L
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aa, c, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, G, am i
	var an, ao, ap, aq, ar, as, at, au, av, o, H, J, aw, K, ax, ay i
	var f, q, y, L, az, aA, aB, aC, z, N, g, O, aD, P, aE, aF i
	var h, r, A, Q, aG, aH, aI, R, aJ, l, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, s, C, n, S, a1 i
	var T, t, V, w, x, a2, a3, a4, a5, a6, e, a7, W i
	var D, a8, X, E, a9, Y, F, ba, bb, Z j
	aa = m.G0
	c = aa - 512
	m.G0 = c
	d = Fn2607(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.MemoryFill(m, c+320, i(0), i(57))
	if d == 0 {
		W = 0
		goto e
	}
	ac = Fn2246(m, l0, c, 114, l2, l9)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(ae)
	af = i(*B(p.Add(a, u(c))))
	ag = af & 252
	*B(p.Add(a, u(c))) = b(ag)
	ah = i(*B(p.Add(a, v(u(c))+55)))
	ai = ah | 128
	*B(p.Add(a, v(u(c))+55)) = b(ai)
	Fn2217(m, c+448, c, 57)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn2249(m, l0, d, l6, l7, l8, l9)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto d
	}
	G = 57
	am = Fn2615(m, d, c+G, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto d
	}
	ao = Fn2615(m, d, l4, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
d:
	Fn3737(m, c, 114)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	e = 0
b:
	Fn2608(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	W = e
e:
	m.G0 = c + 512
	return W
a:
	return 0
f:
	Fn3737(m, c, 114)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn2618(m, d, c, 114)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	Fn2217(m, c+384, c, 114)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn3737(m, c, 114)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = c + 256
	H = c + 384
	J = 0
	aw = m.G0
	K = aw - 16
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = J - ax&1
	ay = *I(p.Add(a, v(u(K))+12))
	f = J
	D = 0
g:
	if f != 56 {
		goto h
	}
	q = 0
i:
	if q == 52 {
		goto j
	}
	y = o + q
	L = 4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y+L)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = az<<31 | i(u(aA)>>1)
	q = q + L
	goto i
k:
	z = 2
l:
	if 3 < u(z) {
		goto m
	}
	N = 1
	g = c + 256
	O = 0
	aD = m.G0
	P = aD - 16
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = O - aE&N
	aF = *I(p.Add(a, v(u(P))+12))
	h = O
	E = 0
n:
	if h != 56 {
		goto o
	}
	r = 0
p:
	if r == 52 {
		goto q
	}
	A = g + r
	Q = 4
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(A+Q)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = aG<<31 | i(u(aH)>>1)
	r = r + Q
	goto p
h:
	a8 = j(*U(p.Add(a, base.MemoryEA(m, v(u(H+f)), 0, 4))))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 4)))
	X = D + a8 + base.I64_extend_i32_u(aC&ay)
	*U(p.Add(a, base.MemoryEA(m, v(u(o+f)), 0, 4))) = u(X)
	f = f + 4
	D = j(v(X) >> 32)
	goto g
j:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	*I(p.Add(a, v(u(o))+52)) = base.I32_wrap_i64(D)<<31 | i(u(aB)>>1)
	goto k
m:
	l = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 14758400, 4)))
	Fn2226(m, c, aK, c+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2231(m, c+320, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2233(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2216(m, c+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn2249(m, l0, d, l6, l7, l8, l9)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		e = l
		goto b
	}
	aR = Fn2615(m, d, c+320, 57)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		e = l
		goto b
	}
	aT = Fn2615(m, d, l3, 57)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		e = l
		goto b
	}
	aV = Fn2615(m, d, l4, l5)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		e = l
		goto b
	}
	aX = Fn2618(m, d, c, 114)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		e = l
		goto b
	}
	Fn2217(m, c+256, c, 114)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn3737(m, c, 114)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	s = c + 256
	Fn2210(m, s, s, c+448)
	a = m.M
	Fn2210(m, s, s, 9451760)
	a = m.M
	C = c + 256
	F = 0
	n = 0
r:
	if n == 56 {
		goto s
	}
	S = C + n
	ba = j(*U(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))))
	bb = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+384+n)), 0, 4))))
	Z = F + ba + bb
	*U(p.Add(a, u(S))) = u(Z)
	F = j(v(Z) >> 32)
	n = n + 4
	goto r
t:
	z = z << (uint(N) % 32)
	goto l
o:
	R = g + h
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 4)))
	Y = E + a9 + base.I64_extend_i32_u(aJ&aF)
	*U(p.Add(a, u(R))) = u(Y)
	h = h + 4
	E = j(v(Y) >> 32)
	goto n
q:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	*I(p.Add(a, v(u(g))+52)) = base.I32_wrap_i64(E)<<31 | i(u(aI)>>1)
	goto t
u:
	Fn3737(m, l1, 114)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.MemoryCopy(m, l1, c+320, i(57))
	T = 0
	t = T
	V = T
v:
	if t == 14 {
		goto w
	}
	w = V
	x = 0
x:
	if x == 32 {
		goto y
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+256+t<<2)), 0, 4)))
	a3 = i(u(a2) >> (uint(x) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+57+w)), 0, 1))) = b(a3)
	w = w + 1
	x = x + 8
	goto x
s:
	Fn2211(m, C, C, 9451824, base.I32_wrap_i64(F))
	a = m.M
	goto u
w:
	Fn2216(m, c+448)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2216(m, c+384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2216(m, c+256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = -1
	goto b
y:
	t = t + 1
	V = w
	goto v
}
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, F, G, H, J, y, K, L, x, c, e, d, o, f i
	var g, N, O, P, Q, R, S, T, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, h, j, k, l, n, t, w, z i
	var q, r, s, al, am, A, an, B, ao, C i
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn3731(m, 64, 524254, 352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	F = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(F))
	G = Fn3937(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto f
	}
	Fn3734(m, b, 524254, 360)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
e:
	q = 524294
	r = 378
	s = 0
c:
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	Fn2573(m, 524254, r, 300398)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	A = 0
	Fn2574(m, 6, q, A, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	B = s
g:
	Fn2584(m, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	C = 0
h:
	return C
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	y = Fn3507(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = y
	if y == 0 {
		B = b
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+8)) = L
	x = 0
	c = x
	e = x
	d = x
	o = D
	f = x
	g = x
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	switch N {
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
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	default:
		h = c
		j = e
		k = d
		l = f
		n = g
	}
a:
	c = h
	e = j
	d = k
	o = o + 8
	f = l
	g = n
	goto i
j:
	t = 193
	w = 475
	if e != 2 {
		q = t
		r = w
		s = b
		goto c
	}
	switch d {
	case 0, 2:
		goto v
	default:
		q = t
		r = w
		s = b
		goto c
	}
d:
	h = c
	j = e
	k = d
	l = f
	n = g + 1
	goto a
u:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if aj != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+60)) = ak
	goto d
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if ah != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+56)) = ai
	goto d
s:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if af != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = ag
	h = c
	j = e
	k = d
	l = f + 1
	n = g
	goto a
r:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if ad != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = ae
	h = c
	j = e
	k = d
	l = f + 1
	n = g
	goto a
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if ab != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = ac
	h = c
	j = e
	k = d
	l = f
	n = g
	goto a
p:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if Z != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = aa
	h = c
	j = e + 1
	k = d
	l = f
	n = g
	goto a
o:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if X != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = Y
	h = c + 1
	j = e
	k = d
	l = f
	n = g
	goto a
n:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if V != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+32)) = W
	h = c + 1
	j = e
	k = d
	l = f
	n = g
	goto a
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if S != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = T
	h = c
	j = e
	k = d + 1
	l = f
	n = g
	goto a
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if Q != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = R
	h = c
	j = e
	k = d + 1
	l = f
	n = g
	goto a
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if O != 0 {
		h = c
		j = e
		k = d
		l = f
		n = g
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = P
	h = c
	j = e + 1
	k = d
	l = f
	n = g
	goto a
v:
	switch c {
	case 0, 2:
	default:
		q = t
		r = w
		s = b
		goto c
	}
	z = 2
	if base.B2i32(d != z)&base.B2i32(c != z) != 0 {
		q = t
		r = w
		s = b
		goto c
	}
	if f&-3 != 0 {
		q = t
		r = w
		s = b
		goto c
	}
	if g&-3 == 0 {
		C = b
		goto h
	}
	q = t
	r = w
	s = b
	goto c
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var H, J, K, r, d, L, b, h, e, g, f, s, t, w, x, j i
	var y, z, A, o, k, C, D, E, F, l, n, q, G, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	if l1-l0 < 3 {
		d = l0
		goto b
	}
	if l7&4 == 0 {
		d = l0
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if H != 239 {
		d = l0
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if J != 187 {
		d = l0
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if K != 191 {
		d = l0
		goto b
	}
	r = l0 + 3
	*I(p.Add(a, u(l2))) = r
	d = r
b:
	if u(l1) <= u(d) {
		goto f
	}
	L = *I(p.Add(a, u(l5)))
	b = d
	h = L
g:
	e = 1
	if u(l4) <= u(h) {
		c = e
		goto a
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = g & 255
	if g < 0 {
		goto h
	}
	if u(l6) < u(f) {
		goto i
	}
	l = 1
	n = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = n
	q = b + l
	*I(p.Add(a, u(l2))) = q
	G = h + 4
	*I(p.Add(a, u(l5))) = G
	if u(q) < u(l1) {
		b = q
		h = G
		goto g
	}
f:
	c = 0
a:
	return c
h:
	if 4294967234 <= u(g) {
		goto j
	}
	return 2
i:
	return 2
j:
	if 4294967263 < u(g) {
		goto k
	}
	if l1-b < 2 {
		c = e
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if s&192 != 128 {
		c = 2
		goto a
	}
	t = 2
	w = s&63 | f<<6&1984
	if u(w) <= u(l6) {
		l = t
		n = w
		goto c
	}
	c = t
	goto a
k:
	if 4294967279 < u(g) {
		goto l
	}
	x = l1 - b
	if x < 2 {
		c = e
		goto a
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	switch f + -224 {
	case 0:
		goto m
	default:
	case 13:
		goto n
	}
	if j <= -65 {
		goto d
	}
	return 2
l:
	if u(g) <= 4294967284 {
		goto o
	}
	return 2
d:
	if x == 2 {
		c = e
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if y&192 == 128 {
		goto p
	}
	return 2
n:
	if j < -96 {
		goto d
	}
	return 2
m:
	if j&-32 == -96 {
		goto d
	}
	return 2
p:
	z = 63
	A = y&z | (j&z<<6 | f<<12&61440)
	if u(l6) < u(A) {
		c = 2
		goto a
	}
	l = 3
	n = A
	goto c
o:
	o = l1 - b
	if o < 2 {
		c = e
		goto a
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	switch f + -240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if !(k <= -65) {
		return 2
	}
e:
	if o == 2 {
		c = e
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if C&192 == 128 {
		goto s
	}
	return 2
r:
	if k < -112 {
		goto e
	}
	return 2
q:
	if u((k+112)&255) < 48 {
		goto e
	}
	return 2
s:
	if o == 3 {
		c = e
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if D&192 != 128 {
		return 2
	}
	E = 63
	F = D&E | (C<<6&4032 | (k&E<<12 | f<<18&1835008))
	if u(l6) < u(F) {
		c = 2
		goto a
	}
	l = 4
	n = F
	goto c
}
func Fn8948(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn9550(m, 17641964)
	b = m.M
	if d == 0 {
		m.G0 = a + 16
		return l0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = e
	Fn8984(m, 34987, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		b = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, G, k, K, l, n, e, o, q, L, N, r, s, t, O i
	var w, x, P, Q, R, y, z, A, S, f, C, T, V, W, X, Y i
	var g, Z, aa, ab, ac, D, ad, ae, E, d i
	var af j
	F = m.G0
	c = F - 176
	m.G0 = c
	switch l1 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	switch l1 + -257 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	ae = m.G1
	E = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+E)), 0, 4))) = E
a:
	d = -1
b:
	m.G0 = c + 176
	return d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2 + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = Z
	aa = i(*H(p.Add(a, u(g))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = aa
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = ab
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = ac
	D = Fn9151(m, c+80)
	a = m.M
	if D != 0 {
		goto h
	}
	d = 0
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = Fn9150(m, c+80)
	a = m.M
	if C == 0 {
		goto i
	}
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4))) = C
	goto a
e:
	t = Fn9120(m, l0, c+80)
	a = m.M
	if t == 0 {
		goto j
	}
	O = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(O+28)), 0, 4))) = t
	goto a
d:
	base.MemoryFill(m, c+80, i(0), i(96))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l0
	G = 1
	*B(p.Add(a, v(u(c))+88)) = b(G)
	k = Fn9142(m, c+80, c+16, 2, c+12)
	a = m.M
	if k != 0 {
		K = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(K+28)), 0, 4))) = k
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = l2 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, v(u(c))+12))
	if n == 0 {
		goto c
	}
	e = c + 32
	o = n
k:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 2))))
	if q == 0 {
		goto l
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = q
	goto a
c:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = s
	d = s
	goto b
m:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = u(af)
	d = 0
	goto b
l:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-6)), 0, 1))))
	if N == 1 {
		goto m
	}
	r = o + -1
	if r == 0 {
		goto c
	}
	e = e + 32
	o = r
	goto k
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	w = 4
	*I(p.Add(a, v(u(c))+16)) = l2 + w
	x = 0
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 2))))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if R != 0 {
		goto n
	}
	y = x
o:
	z = P&65531 | y
	*H(p.Add(a, v(u(c))+82)) = h(z)
	A = Fn9121(m, l0, z)
	a = m.M
	if A == 0 {
		d = x
		goto b
	}
	S = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(S+28)), 0, 4))) = A
	goto a
n:
	y = w
	goto o
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 2))) = h(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	*H(p.Add(a, u(f))) = h(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 2))) = h(Y)
	d = 0
	goto b
h:
	ad = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+28)), 0, 4))) = D
	goto a
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, c, q, R, r, s, t, w, V, x, y, z, A, C, W, E i
	var F, X, G, Y, K, L, N, Z, O, aa, e, P, ab, k i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, l j
	var b, n, o, ar, as, f, g, h, at, au, av, aw j
	var ax d
	Q = m.G0
	c = Q - 16
	m.G0 = c
	switch l1 + -9 {
	case 0:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = q + 4
		R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = R
	case 1:
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = r + 4
		ac = j(*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ac
	case 2:
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = s + 4
		ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ad
	case 3:
		V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		x = (V + 7) & -8
		*I(p.Add(a, u(l2))) = x + 8
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ag
	case 4:
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = t + 4
		ae = j(*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ae
	case 5:
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = w + 4
		af = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = af
	case 6:
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = y + 4
		ah = j(*T(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ah
	case 7:
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = z + 4
		ai = j(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ai
	case 8:
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = A + 4
		aj = j(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aj
	case 9:
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = C + 4
		ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ak
	case 10:
		W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		E = (W + 7) & -8
		*I(p.Add(a, u(l2))) = E + 8
		al = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = al
	case 11:
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = F + 4
		am = j(*U(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = am
	case 12:
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		G = (X + 7) & -8
		*I(p.Add(a, u(l2))) = G + 8
		an = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = an
	case 13:
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		K = (Y + 7) & -8
		*I(p.Add(a, u(l2))) = K + 8
		ao = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ao
	case 14:
		L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = L + 4
		ap = j(*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ap
	case 15:
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = N + 4
		aq = j(*U(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aq
	case 16:
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		O = (Z + 7) & -8
		*I(p.Add(a, u(l2))) = O + 8
		ax = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
		aa = m.G0
		e = aa - 16
		m.G0 = e
		l = base.I64_reinterpret_f64(ax)
		b = l & 4503599627370495
		n = j(v(l)>>52) & 2047
		if n == 0 {
			if base.B2i32(b == 0) == 0 {
				P = base.I32_wrap_i64(base.I64_clz(b))
				Fn9606(m, e, b, 0, P+49)
				a = m.M
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
				as = *J(p.Add(a, u(e)))
				f = as
				g = base.I64_extend_i32_u(15372 - P)
				h = ar ^ 281474976710656
			} else {
				o = 0
				f = o
				g = o
				h = o
			}
		} else {
			if n == 2047 {
				f = b << 60
				g = 32767
				h = j(v(b) >> 4)
			} else {
				f = b << 60
				g = n + 15360
				h = j(v(b) >> 4)
			}
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g<<48 | l&j(-9223372036854775807-1) | h
		m.G0 = e + 16
		at = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = at
		au = *J(p.Add(a, u(c)))
		*J(p.Add(a, u(l0))) = au
	case 17:
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		k = (ab + 15) & -16
		*I(p.Add(a, u(l2))) = k + 16
		av = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = av
		aw = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = aw
	default:
	}
	m.G0 = c + 16
	return
}
func Fn12321(m *base.Module, l0 int32) int64 {
	a := m.M
	var E, c, F, g, G, l, e, H, K, L, N, O, n, P, o, Q i
	var R, S, T, U, V, W, X, q, Y, f, Z, h, aa, ab, ac, ad i
	var r, ae, af, ag, ah, ai, aj, ak, s, al, am, an, ao, ap i
	var t, w, aq, x, y, z, A, ar, as, at, C, k j
	var au d
	_, _ = ai, ao
	E = m.G0
	c = E - 48
	m.G0 = c
	F = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(G)
	*I(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, v(u(c))+16)) = l0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if e != 0 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))) = b(base.B2i32(l == 2))
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 9912672
	*I(p.Add(a, v(u(c))+32)) = 6320
	f = Fn9012(m, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 9912928
	*I(p.Add(a, v(u(f))+8)) = 6321
	*I(p.Add(a, v(u(f))+4)) = g
	*I(p.Add(a, u(f))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 40
	*I(p.Add(a, v(u(c))+24)) = f
	h = 0
	aa = Fn22968(m, l0+220, g, c+24, h, h, h, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	ak = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if s == 0 {
		goto g
	}
	al = *I(p.Add(a, v(u(c))+24))
	m.T0[s].(func(*base.Module, i))(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
g:
	if aa != 0 {
		goto i
	}
	C = at
j:
	k = C
b:
	ao = Fn12320(m, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	m.G0 = c + 48
	return k
a:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn12320(m, c+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
c:
	return 0
e:
	t = *J(p.Add(a, v(u(l0))+208))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 6184, 8)))
	H = base.B2i32(t != w)
	K = base.B2i32(l == 2) & H
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))) = b(K)
	if t != w {
		goto d
	}
	if e&1 != 0 {
		L = i(*B(p.Add(a, v(u(l0))+204)))
		*B(p.Add(a, v(u(l0))+106)) = b(L)
		aq = *J(p.Add(a, v(u(l0))+168))
		k = aq
		goto b
	}
	if e&2 != 0 {
		N = i(*B(p.Add(a, v(u(l0))+204)))
		*B(p.Add(a, v(u(l0))+106)) = b(N)
		O = e | 1
		*B(p.Add(a, v(u(l0))+216)) = b(O)
		au = *D(p.Add(a, v(u(l0))+176))
		x = base.I64_trunc_sat_f64_s(au)
		*J(p.Add(a, v(u(l0))+168)) = x
		k = x
		goto b
	}
	if e&4 == 0 {
		goto d
	}
	n = i(*B(p.Add(a, v(u(l0))+204)))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+192))
	o = l0 + 184
	Q = Fn9694(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9694(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+188))
	V = i(*B(p.Add(a, v(u(l0))+107)))
	y = Fn13014(m, P, Q, S+U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+168)) = y
	X = i(*B(p.Add(a, v(u(l0))+216)))
	q = X
	A = y
l:
	Y = q | 1
	*B(p.Add(a, v(u(l0))+216)) = b(Y)
	k = A
	goto b
k:
	z = 0
	*J(p.Add(a, v(u(l0))+168)) = z
	q = e
	A = z
	goto l
f:
	ac = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if r == 0 {
		goto m
	}
	ae = *I(p.Add(a, v(u(c))+24))
	m.T0[r].(func(*base.Module, i))(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
n:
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
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = 0
	goto j
}
func Fn12325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, e, f, c, k, s, Q, R, S, T, V, W, X, t, Y, w i
	var Z, aa, x, l, ab, n, ac, o, y, g, ad, ae, af, ag, ah, ai i
	var h, aj, ak, z, al, q, am, A, C, an, ao, ap, aq, D, ar, as i
	var at, au, av, aw, ax, E, ay, az, aA, aB, F, aC, G, aD, aE, aF i
	var aG, aH, H, aI, K, aJ, aK, L, aL, r, N, aM i
	var aN d
	var aO, aP, aQ, O j
	_, _, _, _, _, _, _ = W, aa, ab, am, az, aD, aF
	P = m.G0
	e = P - 48
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if 23 < u(k) {
		goto c
	}
	s = i(1) << (uint(k) % 32)
	if s&14778398 != 0 {
		goto d
	}
	if s&1048672 != 0 {
		goto e
	}
	if k != 9 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aN = Fn12326(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	V = *I(p.Add(a, v(u(c))+44))
	W = Fn28754(m, R, aN, T, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = e + 48
	return
c:
	aH = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aH
	H = 0
	Fn52178(m, 1233, H, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))) = b(K)
	if K != 0 {
		N = H
		goto f
	}
	aJ = *I(p.Add(a, v(u(c))+44))
	aK = i(*B(p.Add(a, v(u(c))+40)))
	if aK != 1 {
		goto g
	}
	L = 0
	*I(p.Add(a, v(u(c))+36)) = L
	*B(p.Add(a, v(u(c))+40)) = b(L)
	aL = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aL)
	a = m.M
g:
	r = 0
	*B(p.Add(a, v(u(c))+40)) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+28)) = r
	*I(p.Add(a, v(u(c))+24)) = 9359917
	*I(p.Add(a, v(u(c))+32)) = aJ
	N = c + 24
f:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = N
	goto b
d:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	O = Fn12321(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+44))
	if aA != 1 {
		goto h
	}
	aD = Fn28753(m, F, O, 1, G)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
e:
	t = 17820852
	Y = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if Y&15 != 0 {
		goto i
	}
	w = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if Z == w {
		goto j
	}
i:
	aa = Fn9547(m, t, 0)
	a = m.M
j:
	x = c + 236
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	ab = base.B2i32(l == 1)
	if l == 1 {
		goto k
	}
	n = 0
l:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4)))
	if l == 1 {
		goto m
	}
	o = 0
n:
	y = *I(p.Add(a, v(u(c))+160))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ad = *I(p.Add(a, v(u(l2))+36))
	if ad != 5 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = o
	*I(p.Add(a, v(u(e))+40)) = n
	aO = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+24)) = aO
	ae = Fn22958(m, l2, g, g, y, e+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
p:
	if h == 0 {
		goto q
	}
	aj = *I(p.Add(a, v(u(l2))+36))
	if aj != 20 {
		goto r
	}
	ak = *I(p.Add(a, v(u(c))+160))
	z = *I(p.Add(a, v(u(f))+4))
	al = *I(p.Add(a, v(u(c))+456))
	q = *I(p.Add(a, v(u(c))+220))
	am = base.B2i32(q == 1)
	if q == 1 {
		goto s
	}
	A = 0
t:
	*I(p.Add(a, v(u(e))+44)) = A
	if q == 1 {
		goto u
	}
	C = 0
v:
	*I(p.Add(a, v(u(e))+40)) = C
	aQ = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+16)) = aQ
	an = Fn22958(m, l2, z, z, ak, e+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	D = ap
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	at = *I(p.Add(a, v(u(c))+44))
	au = Fn28756(m, as, h, D, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto x
	}
	aw = 1
	*B(p.Add(a, v(u(c))+106)) = b(aw)
	E = f + 8
y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 0
x:
	az = Fn9550(m, 17820852)
	a = m.M
	goto b
a:
	return
k:
	n = x
	goto l
m:
	o = ac
	goto n
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = o
	*I(p.Add(a, v(u(e))+40)) = n
	aP = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+32)) = aP
	ag = Fn22958(m, l2, g, g, y, e+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	h = ai
	goto p
q:
	ax = 1
	*B(p.Add(a, v(u(c))+106)) = b(ax)
	E = f + 8
	goto y
r:
	aq = Fn9478(m, h)
	a = m.M
	D = aq
	goto w
s:
	A = al
	goto t
u:
	C = x
	goto v
h:
	aF = Fn28753(m, F, O, 0, G)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aj, c, ak, al, h, am, d, an, F, q, G, H, K, ao, ap i
	var aq, ar, as, at, au, av, L, aw, r, N, ax, O, ay, s, az, P i
	var f, t, Q, R, g, b, w, l, aA, aB, T, x, U, V, W, n i
	var y, X, Y, z, A, Z, aa, aC, aD, ab, aE, ac, ad, aF, ae, aG i
	var aH, aI, aJ, aK, aL, af, ag, aM, aN, aO, aP, aQ, e, aR, aS, aT i
	var aU, ah, aV, aW, aX, aY, ai, aZ, a0, a1, a2, a3, C, a4, a5, a6 i
	var a7, a8, a9, ba, o i
	var D, bb, bc j
	_, _, _, _, _ = aI, aP, aS, aW, a0
	E = 0
	D = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = E
	*I(p.Add(a, u(l0))) = 9969512
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	h = Fn28107(m, 17822332, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	if h != 0 {
		goto k
	}
	*I(p.Add(a, v(u(d))+4)) = 0
b:
	aq = *I(p.Add(a, v(u(l1))+48))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = Fn28107(m, 17822332, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = as
	au = *I(p.Add(a, v(u(l1))+48))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	L = Fn28107(m, 17822332, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if L != 0 {
		goto l
	}
	r = 9359917
m:
	*I(p.Add(a, v(u(l0))+28)) = r
	N = *I(p.Add(a, v(u(l0))+4))
	ax = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
	*I(p.Add(a, v(u(c))+4)) = ax
	if N != 0 {
		goto n
	}
	O = 9359917
o:
	*I(p.Add(a, u(c))) = O
	ay = m.G0
	s = ay - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = c
	az = *I(p.Add(a, v(u(s))+12))
	P = 3
	f = 0
	t = az
p:
	Q = t + 4
	*I(p.Add(a, v(u(s))+12)) = Q
	R = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if g == R {
		U = R
		goto d
	}
	b = g
	w = 0
q:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch l + -92 {
	case 0:
		goto r
	case 1, 2:
		x = b
		goto c
	case 3:
		goto s
	default:
	}
	if l == 0 {
		U = w
		goto d
	}
	if l != 37 {
		x = b
		goto c
	}
s:
	if b != g {
		goto t
	}
	if l != 37 {
		goto e
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if aA != 0 {
		goto e
	}
	n = 1
	y = f << 8
f:
	X = 127
	if u(n) < u(X) {
		goto u
	}
	Y = X
v:
	z = Y
	A = y
g:
	Z = z + A
	aa = P + -1
	if aa != 0 {
		P = aa
		f = Z
		t = Q
		goto p
	}
	*I(p.Add(a, v(u(l0))+40)) = Z
	aC = *I(p.Add(a, v(u(l1))+48))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	ab = Fn28107(m, 17822332, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = ab
	if ab == 0 {
		goto w
	}
	ac = *I(p.Add(a, v(u(l0))+24))
	if ac != 0 {
		goto x
	}
w:
	*I(p.Add(a, v(u(l0))+36)) = 0
h:
	m.G0 = c + 16
	return l0
i:
	o = base.I32_wrap_i64(bb)
	*I(p.Add(a, v(u(l0))+36)) = o<<4&15360 | o&63 | o<<11&6291456 | o<<15&134217728
	goto h
a:
	a7 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < a8 {
		goto y
	}
	a9 = *I(p.Add(a, v(u(l0))+44))
	ba = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	return 0
k:
	an = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = an
	F = l0 + 12
	q = Fn15750(m, h, F)
	a = m.M
	if q == 0 {
		goto j
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if G == 47 {
		goto z
	}
	if G == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = 4294967295
		goto b
	}
j:
	goto b
z:
	H = q + 1
	K = l0 + 16
	ao = Fn15749(m, H, K)
	a = m.M
	if ao == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 2
		goto b
	}
	ap = Fn15748(m, H, K)
	a = m.M
	if ap == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 0
	goto j
l:
	r = L
	goto m
n:
	O = N
	goto o
t:
	V = f << 8
	W = b - g + 2
	if W == 0 {
		z = w
		A = V
		goto g
	}
	n = W
	y = V
	goto f
e:
	n = 2
	y = f << 8
	goto f
d:
	z = U
	A = f << 8
	goto g
c:
	b = x + 1
	w = 128
	goto q
r:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if aB != 0 {
		goto A
	}
	T = b
B:
	x = T
	goto c
A:
	T = b + 1
	goto B
u:
	Y = n
	goto v
x:
	ad = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if aF == ad {
		af = ad
		goto C
	}
	ae = *I(p.Add(a, k[3]))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 108, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 48, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i) i)(m, ae, ac)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	aL = *I(p.Add(a, k[4]))
	af = base.B2i32(aL != aK)
C:
	if l2 != 0 {
		goto D
	}
	if af == 0 {
		goto E
	}
D:
	ag = *I(p.Add(a, k[3]))
	aM = *I(p.Add(a, v(u(l0))+32))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i) i)(m, ag, aM)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
E:
	e = l0 + 44
	aR = *I(p.Add(a, v(u(l0))+28))
	aS = Fn7951(m, e, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn7959(m, e, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+24))
	aV = Fn9478(m, ah)
	a = m.M
	aW = Fn7953(m, e, ah, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn7959(m, e, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+32))
	aZ = Fn9478(m, ai)
	a = m.M
	a0 = Fn7953(m, e, ai, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn7959(m, e, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l1))+48))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 4)))
	if C == 0 {
		goto h
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 52, 4)))
	bb = m.T0[a5].(func(*base.Module, i) j)(m, C)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn15797(m *base.Module, l0 int32) {
	a := m.M
	var O, P, c, e, Q, R, h, C, S, T, y, j, b, z, A, U i
	var V, D, W, l, X, Y, n, o, E, Z, q, G, d, r, s, t i
	var aa, g, w, ab, ac, ad, ae, af, x, B, H, J, K, ag, L, ah i
	var ai, N, aj, ak i
	var al f
	_ = Q
	if l0 == 1 {
		c = 2
		goto c
	}
	if l0&(l0+-1) != 0 {
		goto h
	}
	c = l0
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17821840, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17821856, 4)))
	al = *F(p.Add(a, base.MemoryEA(m, 0, 17821860, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(R), al)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	C = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	y = C
l:
	if u(y) < u(c) {
		goto m
	}
	j = y
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	z = b << 2
	A = Fn52206(m, z, 1040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A == 0 {
		goto q
	}
	V = 0
	D = *I(p.Add(a, k[5]))
	*I(p.Add(a, k[5])) = A
	if D == V {
		l = A
		goto r
	}
	Fn9058(m, D)
	a = m.M
	W = *I(p.Add(a, k[5]))
	l = W
r:
	X = 0
	*I(p.Add(a, k[6])) = b
	if z == X {
		goto s
	}
	base.MemoryFill(m, l, i(0), z)
s:
	Y = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17821848, 4)))
	if n == Y {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto t
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l+q<<2)), 0, 4))) = 17821848
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto v
	}
	g = t & (b + -1)
f:
	if g != s {
		goto w
	}
	x = d
	B = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = B
		goto u
	}
b:
	return
h:
	O = Fn7927(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto c
	}
a:
	return
q:
	N = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	L = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *I(p.Add(a, k[5]))
	*I(p.Add(a, k[5])) = J
	if K == J {
		goto x
	}
	Fn9058(m, K)
	a = m.M
x:
	ag = 0
	*I(p.Add(a, k[6])) = ag
	goto b
d:
	S = Fn7927(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
	goto l
j:
	C = h
	goto k
m:
	j = c
	goto n
t:
	if u(o) < u(b) {
		q = o
		goto e
	}
	Z = base.I32_rem_u_s(o, b)
	q = Z
	goto e
v:
	if u(t) < u(b) {
		g = t
		goto f
	}
	aa = base.I32_rem_u_s(t, b)
	g = aa
	goto f
w:
	w = l + g<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if ab == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		B = g
		goto g
	}
	ac = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ac
	ad = *I(p.Add(a, u(w)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(d))) = ae
	af = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = d
	x = r
	B = s
	goto g
}
func Fn16103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, l, q, r, d, K, L, N, O, P, s, t, Q, w, R, S i
	var T, U, V, x, W, y, z, X, A, Y, C, h, Z, n, aa, ab i
	var c, ac, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, k, an, o i
	var ao, ap, aq, e, ar, as, at, D, au, E, F, av, G i
	var g, aw, ax j
	H = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = l2 + 128
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if d == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if K != L {
		q = r
		goto c
	}
	N = *I(p.Add(a, v(u(d))+4))
	if N != 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = *I(p.Add(a, u(l)))
	s = *I(p.Add(a, v(u(l))+4))
	t = Fn52155(m, O, P, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = t
	if t != 0 {
		goto f
	}
	w = 0
g:
	*I(p.Add(a, v(u(d))+4)) = w
e:
	R = *I(p.Add(a, v(u(d))+12))
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if U == 0 {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	z = Fn52155(m, x, W, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = z
	if z != 0 {
		goto i
	}
	A = 0
j:
	*I(p.Add(a, v(u(d))+12)) = A
	return
b:
	return
h:
	D = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn52155(m, x, au, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = F
	if F != 0 {
		goto k
	}
	G = 0
l:
	*I(p.Add(a, v(u(d))+12)) = G
	goto b
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if C == 136 {
		goto m
	}
	if C != 84 {
		goto b
	}
m:
	h = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	n = *I(p.Add(a, v(u(h))+4))
	if u(Z-n) < 56 {
		goto n
	}
	*I(p.Add(a, v(u(h))+4)) = n + 56
	c = n
o:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = g
	ac = 0
	aw = *J(p.Add(a, base.MemoryEA(m, 0, 9971112, 8)))
	*J(p.Add(a, u(c))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = ac
	*I(p.Add(a, v(u(c))+40)) = 1
	f = *I(p.Add(a, v(u(l0))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(c))) = ad
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 54, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))) = b(ae)
	*J(p.Add(a, v(u(c))+4)) = ax
	af = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(c))+12)) = af
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))) = b(ag)
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+48)) = b(aj)
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *I(p.Add(a, v(u(k))+4))
	if u(an-o) < 8 {
		goto p
	}
	*I(p.Add(a, v(u(k))+4)) = o + 8
	e = o
q:
	if e != 0 {
		goto r
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 0
	return
a:
	return
f:
	w = s
	goto g
i:
	A = y
	goto j
n:
	aa = Fn52150(m, h, 56)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto o
p:
	ao = Fn52150(m, k, 8)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		e = ao
		goto q
	}
	m.ExcPending = 0
	m.G0 = H
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 4)))
	*I(p.Add(a, v(u(l2))+132)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = e
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 4)))
	*I(p.Add(a, v(u(l2))+136)) = at + 1
	return
k:
	G = E
	goto l
}
func Fn16107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, g, Z, q, aa, e, ab, r, ac, ad, s, ae, af, ag, ah i
	var ai, t, aj, ak, f, w, al, am, an, x, y, h, ao, z, A, C i
	var D, c, ap, aq, ar, as, at, E, F, G, H, K, k, au, av, d i
	var aw, ax, ay, az, aA, aB, aC, L, aD, aE, N, l, aF, O, n, P i
	var aG, aH, Q, R, T, U, V, o, aI, W, X, aJ, aK, aL, aM, aN i
	var aO i
	var aP, aQ, aR, aS, aT, aU j
	_ = ar
	Y = m.G0
	b = Y - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 1))))
	if Z != 1 {
		goto b
	}
	q = *I(p.Add(a, v(u(g))+12))
	if q == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(g))+8))
	e = Fn9782(m, b+44, aa, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	s = Fn9782(m, b+4, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	t = 8
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = ak
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aQ
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = aR
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(w) <= u(f) {
		goto e
	}
	al = Fn16108(m, f, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	W = al + 24
	*I(p.Add(a, v(u(l1))+4)) = W
	X = W
g:
	*I(p.Add(a, v(u(l1))+4)) = X
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < aJ {
		goto h
	}
	aK = *I(p.Add(a, v(u(b))+28))
	aL = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
h:
	aM = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aM {
		goto b
	}
	aN = *I(p.Add(a, v(u(b))+16))
	aO = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
b:
	m.G0 = b + 64
	return
c:
	return
d:
	af = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto i
	}
	ah = *I(p.Add(a, u(e)))
	ai = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto c
j:
	aC = *I(p.Add(a, v(u(c))+8))
	L = 24
	*I(p.Add(a, v(u(c))+8)) = aC + L
	aD = *I(p.Add(a, v(u(c))+4))
	aE = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, u(l1)))
	l = aE - N
	aF = base.I32_div_s(l, i(-24))
	O = aD + aF*L
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, O, N, l)
k:
	n = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+4)) = n
	*I(p.Add(a, u(l1))) = O
	P = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = n
	*I(p.Add(a, v(u(l1))+4)) = P
	aG = *I(p.Add(a, v(u(l1))+8))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aH
	*I(p.Add(a, v(u(c))+12)) = aG
	*I(p.Add(a, u(c))) = n
	Q = *I(p.Add(a, v(u(c))+4))
	R = *I(p.Add(a, v(u(c))+8))
	if Q == R {
		goto l
	}
	T = R
m:
	U = T + -24
	*I(p.Add(a, v(u(c))+8)) = U
	Fn16124(m, U)
	a = m.M
	V = *I(p.Add(a, v(u(c))+8))
	if Q != V {
		T = V
		goto m
	}
l:
	o = *I(p.Add(a, u(c)))
	if o == 0 {
		goto n
	}
	aI = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, o, aI-o)
	a = m.M
n:
	X = P
	goto g
a:
	av = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 16
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < aw {
		goto o
	}
	ax = *I(p.Add(a, v(u(d))+12))
	ay = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
o:
	az = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < az {
		goto p
	}
	aA = *I(p.Add(a, u(d)))
	aB = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto c
e:
	x = *I(p.Add(a, u(l1)))
	y = base.I32_div_s(f-x, i(24))
	h = y + 1
	if u(h) < 178956971 {
		goto q
	}
	Fn16109(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
q:
	z = base.I32_div_s(w-x, i(24))
	A = z << 1
	if u(h) < u(A) {
		goto r
	}
	C = h
s:
	if u(z) < 89478485 {
		goto t
	}
	D = 178956970
u:
	c = Fn16110(m, b+44, D, y, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ar = Fn16108(m, aq, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto v
	}
	goto j
r:
	C = A
	goto s
t:
	D = C
	goto u
v:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if E == F {
		goto w
	}
	G = F
x:
	H = G + -24
	*I(p.Add(a, v(u(c))+8)) = H
	Fn16124(m, H)
	a = m.M
	K = *I(p.Add(a, v(u(c))+8))
	if E != K {
		G = K
		goto x
	}
w:
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto y
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, k, au-k)
	a = m.M
y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
}
func Fn16202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, k, aa, l, n, o, q, ab, ac, ad, ae, d, r, af, s i
	var t, w, x, ag, ah, ai, aj, c, y, ak, z, A, B, C, al, am i
	var an, ao, e, D, ap, E, F, G, H, aq, ar, as, at, f, J, au i
	var K, L, N, O, av, aw, ax, ay, g, P, az, Q, R, S, T, aA i
	var aB, aC, aD, h, U, aE, V, W, X, Y, aF, aG, aH, aI, j i
	Z = m.G0
	b = Z - 240
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if aa == 0 {
		if k == 0 {
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			d = base.B2i32(u(ae) < u(ad))
		} else {
			d = 0
		}
	} else {
		if k != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			if l == n {
				o = *I(p.Add(a, v(u(l1))+12))
				q = *I(p.Add(a, v(u(l0))+12))
				if o != q {
					d = base.B2i32(q < o)
				} else {
					ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
					ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
					d = base.B2i32(u(ac) < u(ab))
				}
			} else {
				d = base.B2i32(l < n)
			}
		} else {
			d = 1
		}
	}
	r = *I(p.Add(a, v(u(l1))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if af == 0 {
		if r == 0 {
			ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			c = base.B2i32(u(aj) < u(ai))
		} else {
			c = 0
		}
	} else {
		if r != 0 {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			if s == t {
				w = *I(p.Add(a, v(u(l2))+12))
				x = *I(p.Add(a, v(u(l1))+12))
				if w != x {
					c = base.B2i32(x < w)
				} else {
					ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
					ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
					c = base.B2i32(u(ah) < u(ag))
				}
			} else {
				c = base.B2i32(s < t)
			}
		} else {
			c = 1
		}
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, b+8, l0, i(232))
			base.MemoryCopy(m, l0, l1, i(232))
			base.MemoryCopy(m, l1, b+8, i(232))
			D = *I(p.Add(a, v(u(l1))+8))
			ap = *I(p.Add(a, v(u(l2))+8))
			if ap == 0 {
				if D == 0 {
					as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					f = base.B2i32(u(at) < u(as))
				} else {
					f = 0
				}
			} else {
				if D != 0 {
					E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					if E == F {
						G = *I(p.Add(a, v(u(l2))+12))
						H = *I(p.Add(a, v(u(l1))+12))
						if G != H {
							f = base.B2i32(H < G)
						} else {
							aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
							ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
							f = base.B2i32(u(ar) < u(aq))
						}
					} else {
						f = base.B2i32(E < F)
					}
				} else {
					f = 1
				}
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, l1, i(232))
				base.MemoryCopy(m, l1, l2, i(232))
				base.MemoryCopy(m, l2, b+8, i(232))
			}
		} else {
			base.MemoryCopy(m, b+8, l0, i(232))
			base.MemoryCopy(m, l0, l2, i(232))
			base.MemoryCopy(m, l2, b+8, i(232))
		}
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(232))
			base.MemoryCopy(m, l1, l2, i(232))
			base.MemoryCopy(m, l2, b+8, i(232))
			y = *I(p.Add(a, v(u(l0))+8))
			ak = *I(p.Add(a, v(u(l1))+8))
			if ak == 0 {
				if y == 0 {
					an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					e = base.B2i32(u(ao) < u(an))
				} else {
					e = 0
				}
			} else {
				if y != 0 {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if z == A {
						B = *I(p.Add(a, v(u(l1))+12))
						C = *I(p.Add(a, v(u(l0))+12))
						if B != C {
							e = base.B2i32(C < B)
						} else {
							al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
							am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
							e = base.B2i32(u(am) < u(al))
						}
					} else {
						e = base.B2i32(z < A)
					}
				} else {
					e = 1
				}
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(232))
				base.MemoryCopy(m, l0, l1, i(232))
				base.MemoryCopy(m, l1, b+8, i(232))
			}
		}
	}
	J = *I(p.Add(a, v(u(l2))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if au == 0 {
		if J == 0 {
			ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
			ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			g = base.B2i32(u(ay) < u(ax))
		} else {
			g = 0
		}
	} else {
		if J != 0 {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			if K == L {
				N = *I(p.Add(a, v(u(l3))+12))
				O = *I(p.Add(a, v(u(l2))+12))
				if N != O {
					g = base.B2i32(O < N)
				} else {
					av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
					aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
					g = base.B2i32(u(aw) < u(av))
				}
			} else {
				g = base.B2i32(K < L)
			}
		} else {
			g = 1
		}
	}
	if g == 0 {
	} else {
		base.MemoryCopy(m, b+8, l2, i(232))
		base.MemoryCopy(m, l2, l3, i(232))
		base.MemoryCopy(m, l3, b+8, i(232))
		P = *I(p.Add(a, v(u(l1))+8))
		az = *I(p.Add(a, v(u(l2))+8))
		if az == 0 {
			if P == 0 {
				aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				h = base.B2i32(u(aD) < u(aC))
			} else {
				h = 0
			}
		} else {
			if P != 0 {
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
				R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				if Q == R {
					S = *I(p.Add(a, v(u(l2))+12))
					T = *I(p.Add(a, v(u(l1))+12))
					if S != T {
						h = base.B2i32(T < S)
					} else {
						aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
						aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
						h = base.B2i32(u(aB) < u(aA))
					}
				} else {
					h = base.B2i32(Q < R)
				}
			} else {
				h = 1
			}
		}
		if h == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(232))
			base.MemoryCopy(m, l1, l2, i(232))
			base.MemoryCopy(m, l2, b+8, i(232))
			U = *I(p.Add(a, v(u(l0))+8))
			aE = *I(p.Add(a, v(u(l1))+8))
			if aE == 0 {
				if U == 0 {
					aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					j = base.B2i32(u(aI) < u(aH))
				} else {
					j = 0
				}
			} else {
				if U != 0 {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if V == W {
						X = *I(p.Add(a, v(u(l1))+12))
						Y = *I(p.Add(a, v(u(l0))+12))
						if X != Y {
							j = base.B2i32(Y < X)
						} else {
							aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
							aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
							j = base.B2i32(u(aG) < u(aF))
						}
					} else {
						j = base.B2i32(V < W)
					}
				} else {
					j = 1
				}
			}
			if j == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(232))
				base.MemoryCopy(m, l0, l1, i(232))
				base.MemoryCopy(m, l1, b+8, i(232))
			}
		}
	}
	m.G0 = b + 240
	return
}
func Fn17338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, c, d, w, x, y, z, A, C, D, E, F, G, H, J i
	var K, L, k, f, N, O, P, Q, g, R, S, T, U, V, W, X i
	var Y, Z, aa, ab, ac, l, h, ad, ae, af, ag, ah, n, ai, aj, ak i
	var al, q, am, r, an, ao, ap, aq, o, ar, as, at, e i
	var au, av, aw j
	_, _, _ = S, ab, an
	s = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(s)
	w = Fn17312(m, d, l5, c+47)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = 1
		goto b
	}
	y = i(*B(p.Add(a, v(u(c))+47)))
	if y != 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 264, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		g = l2
		goto d
	}
	if C == 0 {
		goto f
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4)))
	au = m.T0[F].(func(*base.Module, i) j)(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		g = l2
		goto d
	}
	H = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L == 3 {
		e = 1
		goto b
	}
	k = base.B2i32(au != 0)
	if l6 != 0 {
		goto g
	}
	f = Fn52206(m, 12, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	if f == 0 {
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(k)
	*I(p.Add(a, u(f))) = 9755492
	q = 0
	*I(p.Add(a, v(u(f))+4)) = q
	am = 1
	*B(p.Add(a, v(u(c))+32)) = b(am)
	*B(p.Add(a, v(u(c))+12)) = b(q)
	*I(p.Add(a, v(u(c))+8)) = f
j:
	an = Fn28887(m, l5, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = i(*B(p.Add(a, v(u(c))+32)))
	if ap != 1 {
		goto c
	}
	aq = i(*B(p.Add(a, v(u(c))+12)))
	if aq&1 != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(c))+8))
	if o == 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	e = 0
b:
	m.G0 = c + 48
	return e
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 64, 4))) = l6
	Z = *I(p.Add(a, u(l6)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	h = *I(p.Add(a, v(u(l6))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(k)
	*I(p.Add(a, u(h))) = 9755492
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*I(p.Add(a, v(u(c))+8)) = h
	ad = 1
	*B(p.Add(a, v(u(c))+32)) = b(ad)
	ae = Fn28887(m, l5, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(c))+32)))
	if ag != 1 {
		goto e
	}
	ah = i(*B(p.Add(a, v(u(c))+12)))
	if ah&1 != 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(c))+8))
	if n == 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	m.T0[aj].(func(*base.Module, i))(m, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 1))) = b(al)
	e = l
	goto b
d:
	R = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	if R == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
f:
	P = Fn17332(m, d, l2, l3, l4, l5, l6, l7)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		g = l2
		goto d
	}
	e = P
	goto b
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		g = k
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = c
	S = Fn9042(m, i(av))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn25232(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto l
	}
	Fn9043(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 1
	goto b
l:
	V = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		{
			m.ExcTag = u(V)
			m.ExcVals[0] = v(aw)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = 1
	*B(p.Add(a, v(u(c))+32)) = b(r)
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+12)) = b(r)
	goto j
}
func Fn18108(m *base.Module, l0 int32) {
	a := m.M
	var P, b, g, h, t, w, Q, x, y, R, S, z, k, A, T, U i
	var V, W, X, Y, Z, B, aa, ab, ac, ad, ae, C, D, l, E, e i
	var af, F, ag, ah, ai, f, G, H, aj, K, ak, al, am, L, c, N i
	var n, o, an, ao, ap, q, aq, ar, d, O, r, s, as i
	var at, au, av j
	P = m.G0
	b = P - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	t = g - h
	if g == h {
		goto e
	}
	w = t>>2*78 + -1
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	x = *I(p.Add(a, v(u(l0))+16))
	if u(w-(Q+x)) < 78 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+16)) = x + 78
	y = g + -4
	*I(p.Add(a, v(u(l0))+8)) = y
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = R
	Fn18117(m, l0, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	z = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, u(l0)))
	A = z - k
	if u(A) <= u(t) {
		goto h
	}
	if h == k {
		goto i
	}
	T = Fn9012(m, 4056)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = T
	Fn18116(m, l0, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	ac = *I(p.Add(a, v(u(l0))+16))
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	if ad-ae == 4 {
		goto k
	}
	C = ac + 78
l:
	*I(p.Add(a, v(u(l0))+16)) = C
	goto b
e:
	w = 0
	goto f
a:
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	D = 1
	if z == k {
		goto m
	}
	l = A >> (uint(D) % 32)
n:
	if 1073741824 <= u(l) {
		goto o
	}
	E = l << 2
	e = Fn9012(m, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+12)) = e
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+24)) = e + E
	F = Fn9012(m, 4056)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = F
	Fn18113(m, b+12, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		q = F
		goto d
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	f = ai
p:
	G = *I(p.Add(a, v(u(l0))+8))
	if f != G {
		goto q
	}
	H = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(l0))+8)) = H
	at = *J(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l0))) = aj
	K = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(l0))+4)) = K
	ak = *I(p.Add(a, v(u(l0))+12))
	al = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(l0))+12)) = al
	am = *I(p.Add(a, v(u(l0))+16))
	if H-K == 4 {
		goto r
	}
	L = am + 78
s:
	*I(p.Add(a, v(u(l0))+16)) = L
	*I(p.Add(a, v(u(b))+20)) = G
	*J(p.Add(a, v(u(b))+12)) = at
	*I(p.Add(a, v(u(b))+24)) = ak
	c = b + 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if N == n {
		goto t
	}
	*I(p.Add(a, v(u(c))+8)) = n + (N-n+3)&-4
t:
	o = *I(p.Add(a, u(c)))
	if o == 0 {
		goto u
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, o, an-o)
	a = m.M
u:
	goto b
i:
	W = Fn9012(m, 4056)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = W
	Fn18111(m, l0, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	B = Z + -4
	*I(p.Add(a, v(u(l0))+8)) = B
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = aa
	Fn18117(m, l0, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
k:
	C = 39
	goto l
c:
	ar = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if O == r {
		goto v
	}
	*I(p.Add(a, v(u(d))+8)) = r + (O-r+3)&-4
v:
	s = *I(p.Add(a, u(d)))
	if s == 0 {
		goto w
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9018(m, s, as-s)
	a = m.M
w:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
d:
	aq = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if q == 0 {
		goto x
	}
	Fn9018(m, q, 4056)
	a = m.M
x:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto c
o:
	Fn9770(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = D
	goto n
q:
	Fn18118(m, b+12, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		q = 0
		goto d
	}
	f = f + 4
	goto p
r:
	L = 39
	goto s
	goto a
}
func Fn18144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, S, z, T, U, o, V, W, A, X, C, Y, Z, D, aa i
	var ab, ac, ad, q, E, F, ae, af, ag, ah, G, ai, aj, r, s, f i
	var H, t, ak, J, al, K, L, N, am, g, e, h, O, an, ao, ap i
	var aq, ar, l, n, as, at, P, au, av, Q, w, x, y i
	var aw, d, ax j
	_, _ = an, ap
	R = m.G0
	c = R - 80
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	o = m.T0[U].(func(*base.Module, i, i) i)(m, z, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	if o != 0 {
		goto i
	}
	W = 1
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	y = 0
c:
	m.G0 = c + 80
	return y
a:
	return 0
i:
	A = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		y = 0
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Z = *I(p.Add(a, u(o)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 132, 4)))
	aw = m.T0[ab].(func(*base.Module, i) j)(m, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	if E != 0 {
		goto j
	}
	d = aw
k:
	if 255 < d {
		goto l
	}
	if d == 0 {
		goto d
	}
	if d != 224 {
		goto e
	}
	g = 9490940
	e = 56
	h = c + 44
b:
	O = 0
	an = Fn2624(m, Z, Y, c+16, O, g, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn28751(m, l1, e|1, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l1)))
	l = ar
	n = c + 16
m:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(as)>>4))), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(at)
	P = 1
	au = i(*B(p.Add(a, u(n))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au&15+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+P)), 0, 1))) = b(av)
	Q = n + P
	if Q != h {
		l = l + 2
		n = Q
		goto m
	}
	*I(p.Add(a, v(u(l1))+4)) = e
	w = 0
	x = l1
f:
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	y = x
	goto c
n:
	g = 9491468
	e = 96
	h = c + 64
	goto b
e:
	F = 0
	ae = *I(p.Add(a, u(q)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 188, 4)))
	ax = m.T0[af].(func(*base.Module, i) j)(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if base.B2i32(ax == 0) == 0 {
		goto o
	}
	w = 1
	x = F
	goto f
d:
	g = 9491072
	e = 64
	h = c + 48
	goto b
l:
	if d == 256 {
		goto d
	}
	if d == 384 {
		goto n
	}
	if d != 512 {
		goto e
	}
	g = 9491600
	e = 128
	h = c + 80
	goto b
j:
	d = -1
	goto k
o:
	ah = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1756, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 52, 4)))
	r = 1583
	s = 0
	f = -40
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[9]))), 0, 4)))
	if r < t {
		goto g
	}
	if H+t <= r {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	J = 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+(r-t)<<(uint(J)%32)+s<<(uint(J)%32))), 0, 4)))
	L = al
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1062868
	N = 1
	Fn25222(m, G, N, 1583, L, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = N
	x = F
	goto f
h:
	L = 433701
	goto q
g:
	K = f + 4
	if K != 0 {
		s = H + s
		f = K
		goto p
	}
	goto h
	goto h
}
func Fn20461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, c, e, f, x, y, z, g, o, A, q, C, r, D, E i
	var F, G, H, K, L, N, O, P, Q, R, T, U, h, s, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, t, ag, ah, ai, aj, k, ak i
	var al, am, an, ao, ap, d, aq, ar, as, l i
	var at, au, av, aw j
	_, _, _, _ = O, V, ac, ao
	n = 0
	w = m.G0
	c = w - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	e = l0
	f = n
h:
	if u(f) < u(l1) {
		goto i
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	if y == x {
		goto j
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	z = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = g
	if g != 0 {
		q = g
		goto k
	}
	o = Fn27255(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = o
	q = o
k:
	C = 0
	*B(p.Add(a, v(u(c))+20)) = b(C)
	*I(p.Add(a, v(u(c))+16)) = 2
	*I(p.Add(a, v(u(c))+12)) = q
	r = 1
	D = Fn15792(m, c+12, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	if D == 0 {
		k = r
		goto d
	}
	ag = Fn15171(m, 17823784, c+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		k = r
		goto d
	}
	ai = Fn20458(m, 17823804, c+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = ai ^ 1
d:
	ak = i(*B(p.Add(a, v(u(c))+20)))
	if ak != 1 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	al = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, al+776, c+44)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
m:
	ao = Fn20456(m, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = k
e:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aq {
		l = d
		goto f
	}
	ar = *I(p.Add(a, v(u(c))+32))
	as = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ar, as&2147483647)
	a = m.M
	l = d
f:
	m.G0 = c + 48
	return l
o:
	t = 1
	e = e + t
	f = f + t
	goto h
b:
	X = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < Y {
		goto p
	}
	Z = *I(p.Add(a, v(u(c))+32))
	aa = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	ab = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	if ab == 0 {
		goto q
	}
	m.ExcPending = 1
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(h+-97) < 26 {
		goto r
	}
	s = h
s:
	V = Fn7960(m, c+32, 1, base.I32_extend8_s(s))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto o
j:
	Q = Fn15171(m, 17823784, c+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto t
	}
	d = 1
	goto e
c:
	N = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn20456(m, c+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto b
l:
	F = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if G != 1 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	H = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, H+776, c+44)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto c
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	T = Fn20458(m, 17823804, c+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = T ^ 1
	goto e
r:
	s = h & 95
	goto s
q:
	m.G0 = c
	ac = Fn9042(m, i(aw))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto g
	}
	l = 1
	goto f
a:
	return 0
n:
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
}
func Fn20740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, k, r, s, d, t, w, l, x, y, n, z, A, C i
	var o, f, e, c, g j
	q = l1
	k = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 8))) = o
	r = 1
	*B(p.Add(a, v(u(l0))+10)) = b(r)
	*H(p.Add(a, v(u(l0))+8)) = h(k)
	*I(p.Add(a, v(u(l0))+4)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))) = b(q)
	*I(p.Add(a, u(l0))) = 10757352
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+18)), 0, 8))) = o
	s = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = f
	w = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 2))) = h(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = t
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = e
	l = 0
	*B(p.Add(a, v(u(l0))+92)) = b(l)
	x = *I(p.Add(a, u(d)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = e
	*J(p.Add(a, v(u(l0))+60)) = e
	*I(p.Add(a, v(u(l0))+88)) = x
	y = *I(p.Add(a, u(d)))
	n = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 2))) = h(n)
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = c
	z = *I(p.Add(a, u(d)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 2))) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, v(u(l0))+164)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = l2
	A = *I(p.Add(a, u(d)))
	C = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 2))) = h(C)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = g
	*J(p.Add(a, v(u(l0))+176)) = g
	*I(p.Add(a, v(u(l0))+204)) = A
	return l0
}
func Fn22473(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, s, A, C, h, D, t, E, F, Z, w, b, aa, ab, ac, ad i
	var ae, af, ag, G, ah, ai, J, K, aj, L, ak, al, am, k, N, O i
	var an, o, ao, P, Q, R, S, l, n, T, ap, aq, ar, e, as, at i
	var x, au, q, av, aw, ax, ay, az, aA, aB, aC, r, U, c, aD, V i
	var aE, aF, aG, y, aH, aI, aJ, W, f, g, X, Y, d i
	z = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if A == 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(s))+4))
	h = z
	D = s
	t = C + A<<2
	E = C
	F = 120
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	w = t + -4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t == E+Z<<2 {
		goto e
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if aa&1 != 0 {
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+40))
	ac = *I(p.Add(a, u(b)))
	ad = *I(p.Add(a, v(u(l0))+44))
	ae = Fn16217(m, ab, ac, ad, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if F != 0 {
		goto e
	}
	ag = i(*B(p.Add(a, v(u(l0))+48)))
	if ag != 0 {
		goto i
	}
	G = 1
j:
	if ae == G {
		f = h
		g = 0
		goto a
	}
e:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if ah&2 == 0 {
		goto k
	}
	ai = i(*B(p.Add(a, v(u(l0))+48)))
	if ai != 0 {
		goto l
	}
	J = 0
m:
	K = -1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	l = i(j(K<<(uint(aj)%32)) ^ j(K))
	n = J
d:
	T = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 56, 4)))
	ar = *I(p.Add(a, v(u(l0))+20))
	e = Fn14719(m, ap, aq, ar, l, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if e == 0 {
		goto n
	}
	if e == 137 {
		goto g
	}
	if e == 120 {
		goto g
	}
	d = e
b:
	m.G0 = z
	return d
f:
	d = 120
	goto b
a:
	X = *I(p.Add(a, v(u(l0))+140))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if w != Y {
		h = f
		D = X
		t = w
		E = Y
		F = g
		goto h
	}
	goto f
c:
	return 0
i:
	G = -1
	goto j
k:
	L = i(*H(p.Add(a, v(u(b))+10)))
	if L == 0 {
		goto o
	}
	ak = *I(p.Add(a, v(u(l0))+20))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	am = *I(p.Add(a, v(u(b))+4))
	base.MemoryCopy(m, ak+al, am, L)
o:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))))
	N = 2
	O = k & N
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	o = i(j(N<<(uint(an)%32)) + j(i(-1)))
	ao = i(*B(p.Add(a, v(u(l0))+48)))
	if ao != 1 {
		goto p
	}
	if O == 0 {
		goto q
	}
	l = o
	n = 6
	goto d
l:
	J = 6
	goto m
p:
	if O == 0 {
		goto r
	}
	l = o
	n = 0
	goto d
q:
	if k&8 != 0 {
		goto s
	}
	P = 7
t:
	if k&32 != 0 {
		goto u
	}
	Q = P
v:
	l = o
	n = Q
	goto d
s:
	P = 4
	goto t
u:
	Q = 0
	goto v
r:
	if k&8 != 0 {
		goto w
	}
	R = 1
x:
	if k&32 != 0 {
		goto y
	}
	S = R
z:
	l = o
	n = S
	goto d
w:
	R = 3
	goto x
y:
	S = 0
	goto z
n:
	x = 0
	au = i(*B(p.Add(a, v(u(b))+12)))
	if au&32 != 0 {
		d = x
		goto b
	}
	q = 120
	av = *I(p.Add(a, v(u(l0))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	ax = *I(p.Add(a, v(u(l0))+20))
	ay = *I(p.Add(a, v(u(l0))+148))
	az = Fn16217(m, aw, ax, ay, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az != 0 {
		f = h
		g = q
		goto a
	}
	aB = i(*B(p.Add(a, v(u(b))+12)))
	if aB&1 != 0 {
		d = x
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+44))
	r = *I(p.Add(a, v(u(l0))+148))
	U = aC + r
	c = h - (U+15)&-16
	m.G0 = c
	if r == 0 {
		goto A
	}
	aD = *I(p.Add(a, v(u(l0))+20))
	base.MemoryCopy(m, c, aD, r)
A:
	V = i(*H(p.Add(a, v(u(b))+8)))
	if V == 0 {
		goto B
	}
	aE = *I(p.Add(a, u(b)))
	base.MemoryCopy(m, c+r, aE, V)
B:
	aF = *I(p.Add(a, v(u(l0))+16))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	y = Fn16217(m, aG, c, U, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if y != 0 {
		goto C
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))))
	if aI&4 != 0 {
		f = c
		g = q
		goto a
	}
C:
	aJ = i(*B(p.Add(a, v(u(l0))+48)))
	if aJ != 1 {
		goto D
	}
	W = 0
	if y < W {
		f = c
		g = q
		goto a
	}
	d = W
	goto b
g:
	at = i(*B(p.Add(a, v(u(b))+12)))
	if at&32 != 0 {
		f = h
		g = e
		goto a
	}
	d = e
	goto b
D:
	if y < 1 {
		d = x
		goto b
	}
	f = c
	g = q
	goto a
}
func Fn23089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, C, c, D, E, F, G, H, f, K, L, g, N, O, P, h i
	var l, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, n i
	var o, q, ae, af, r, ag, ah, ai, aj, ak, al, s, am, an, t, ao i
	var w, ap, x, e, aq, y, ar, as, z, at i
	var A, au, av, aw, ax j
	_ = E
	d = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(c))+40)) = d
	A = 0
	*J(p.Add(a, v(u(c))+28)) = A
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+36)) = D
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = A
	E = Fn28750(m, c+8, 64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		t = d
		goto b
	}
	G = 0
	H = *I(p.Add(a, k[10]))
	*I(p.Add(a, v(u(c))+16)) = H
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != 1 {
		g = f
		goto e
	}
	Fn23217(m, l1, l0, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l1)))
	g = L
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 1))))
	if N != 1 {
		h = G
		l = 0
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 4)))
	P = *I(p.Add(a, v(u(l1))+252))
	h = P
	l = O
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 4)))
	R = *I(p.Add(a, v(u(l1))+268))
	S = *I(p.Add(a, v(u(l1))+264))
	T = *I(p.Add(a, v(u(l1))+260))
	U = Fn9694(m, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 276, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 4)))
	Z = *I(p.Add(a, v(u(l1))+216))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	aa = Fn23086(m, l0, c+28, g, h, l, T, S, R, Q, U, W, X, Y, Z, l2, l2+8, au, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		e = 1
		goto c
	}
	ac = *I(p.Add(a, v(u(l1))+252))
	Fn43759(m, l0, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	o = 1
	*I(p.Add(a, v(u(l0))+v(k[11]))) = o
	q = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = o
	ae = Fn9694(m, c+28)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	r = 1
	ag = *I(p.Add(a, v(u(c))+32))
	ah = Fn26993(m, l0, r, ae, ag, l4^r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+1640)) = q
	x = base.B2i32(ah != 0)
	if n != 2 {
		e = x
		goto c
	}
	*I(p.Add(a, v(u(l0))+v(k[11]))) = 2
	e = x
c:
	aq = i(*B(p.Add(a, v(u(c))+24)))
	if aq != 1 {
		goto g
	}
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	*B(p.Add(a, v(u(c))+24)) = b(y)
	ar = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ar)
	a = m.M
g:
	as = i(*B(p.Add(a, v(u(c))+44)))
	if as != 1 {
		goto h
	}
	z = 0
	*I(p.Add(a, v(u(c))+40)) = z
	*B(p.Add(a, v(u(c))+44)) = b(z)
	at = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, at)
	a = m.M
h:
	m.G0 = c + 48
	return e
b:
	ao = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if t&1 == 0 {
		goto i
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(w)
	ap = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ap)
	a = m.M
i:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	return 0
a:
	ak = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if al != 1 {
		goto j
	}
	s = 0
	*I(p.Add(a, v(u(c))+20)) = s
	*B(p.Add(a, v(u(c))+24)) = b(s)
	am = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, am)
	a = m.M
j:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	t = an
	goto b
d:
	aj = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = q
	if n != 2 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
k:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
}
func Fn25114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ak, c, al, am, an, ao, ap, L, e, N, O, t, aq, z, ar i
	var as, at, A, d, au, av, aw, ax, ay, az, aA, C, aB, aC, D, aD i
	var aE, P, Q, aF, aG, R, aH, aI, aJ, aK, aL, E, T, aM, aN, U i
	var l, aO, aP, V, f, aQ, aR, g, W, X, aS, w, n, Y, Z, aa i
	var aT, aU, aV, aW, aX, aY, ab, x, o, ac, q, aZ, a0, ad, a1, F i
	var ae, a2, af, ag, y, r, ah, s, a3, a4, ai, a5, G, aj, a6 i
	var a7 j
	_ = aJ
	K = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = K
	*I(p.Add(a, v(u(c))+20)) = K
	*J(p.Add(a, v(u(c))+12)) = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	am = Fn47104(m, al, l1, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+16))
	ap = *I(p.Add(a, v(u(c))+12))
	L = c + 24
	e = ap
	N = L
	O = L
d:
	if e == ao {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+12))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	z = *I(p.Add(a, v(u(t))+4))
	if u(aq-z) < 1200 {
		goto f
	}
	*I(p.Add(a, v(u(t))+4)) = z + 1200
	A = z
g:
	if A == 0 {
		goto b
	}
	d = Fn12388(m, A)
	a = m.M
	au = *I(p.Add(a, v(u(l0))+12))
	av = Fn9478(m, l2)
	a = m.M
	aw = Fn52155(m, au, l2, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aw
	ay = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 480, 4))) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if aA < 0 {
		goto h
	}
	C = e
i:
	aB = *I(p.Add(a, v(u(l0))+12))
	aC = Fn9478(m, C)
	a = m.M
	D = Fn52155(m, aB, C, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+16)) = D
	aE = *I(p.Add(a, v(u(e))+4))
	P = i(*S(p.Add(a, v(u(e))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4))) = 2
	if P < 0 {
		goto j
	}
	Q = P
k:
	*I(p.Add(a, v(u(d))+484)) = Q
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if aG == aF {
		E = D
		goto l
	}
	R = *I(p.Add(a, k[3]))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, R, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(d))+16))
	E = aL
l:
	*I(p.Add(a, v(u(d))+20)) = E
	T = 0
	aM = *I(p.Add(a, u(e)))
	aN = i(*S(p.Add(a, v(u(e))+11)))
	if aN < T {
		goto m
	}
	U = e
n:
	l = T
o:
	if l != 4 {
		goto p
	}
	V = 1
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 576, 1))) = b(V)
	f = d + 648
	aQ = 4
	aR = *I(p.Add(a, v(u(d))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(aQ)
	g = 0
r:
	W = f + g
	if g == 192 {
		goto s
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W+7)), 0, 1))) = b(X)
	if X != 0 {
		g = g + 1
		goto r
	}
t:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	w = 0
	n = g + 8
u:
	Y = f + n
	if w == 192 {
		goto v
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(Z)
	aa = 1
	if Z != 0 {
		w = w + aa
		n = n + aa
		goto u
	}
w:
	aU = n + -5
	*H(p.Add(a, u(f))) = h(aU)
	aV = i(*H(p.Add(a, v(u(f))+2)))
	aW = n - aV + -8
	*H(p.Add(a, v(u(f))+4)) = h(aW)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = 4294967306
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4))) = 1064
	*I(p.Add(a, v(u(d))+1044)) = 518383
	*I(p.Add(a, v(u(d))+644)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = d
	e = e + 12
	N = d + 4
	O = d
	goto d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	ag = c + 28
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if r == 0 {
		goto x
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if r == ah {
		G = r
		aj = y
		goto y
	}
	s = ah + -12
z:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+11)), 0, 1))))
	if -1 < a3 {
		goto A
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, a4)
	a = m.M
A:
	if s != r {
		s = s + -12
		goto z
	}
	ai = *I(p.Add(a, u(ag)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	G = a5
	aj = ai
y:
	*I(p.Add(a, v(u(y))+4)) = r
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	Fn9018(m, G, a6-G)
	a = m.M
x:
	m.G0 = c + 32
	return af
b:
	af = 1
	goto c
a:
	aY = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	ab = c + 28
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto B
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if o == ac {
		F = o
		ae = x
		goto C
	}
	q = ac + -12
D:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+11)), 0, 1))))
	if -1 < aZ {
		goto E
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, a0)
	a = m.M
E:
	if q != o {
		q = q + -12
		goto D
	}
	ad = *I(p.Add(a, u(ab)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	F = a1
	ae = ad
C:
	*I(p.Add(a, v(u(x))+4)) = o
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	Fn9018(m, F, a2-F)
	a = m.M
B:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	return 0
e:
	aX = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aX
	af = 0
	goto c
f:
	ar = Fn52150(m, t, 1200)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		A = ar
		goto g
	}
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
h:
	C = az
	goto i
j:
	Q = aE
	goto k
m:
	U = aM
	goto n
F:
	V = 0
	goto q
p:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+l)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[12]))), 0, 1))))
	if aO == aP {
		l = l + 1
		goto o
	}
	goto F
s:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W+7)), 0, 1))) = b(aS)
	goto t
v:
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aT)
	goto w
}
func Fn25295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, Q, R, S, b, T, V, g, A, W, l, C, d, D i
	var n, X, Y, Z, E, e, aa, o, q, ab, ac, r, F, f, G, s i
	var K, t, ad, w, x, ae, y, z, af, ag, ah, ai, aj, ak, al, am i
	var an, L, ao, ap, aq, N i
	var ar j
	_, _, _ = ah, ak, am
	O = m.G0
	c = O - 32
	m.G0 = c
	if 145 < l1 {
		goto h
	}
	if l1 == 120 {
		goto i
	}
	if l1 != 137 {
		goto c
	}
i:
	P = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1689, 2))) = h(P)
	N = -1
j:
	m.G0 = c + 32
	return N
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	m.T0[ap].(func(*base.Module, i, i, i))(m, L, l1, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	N = 1
	goto j
c:
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(6288), 4)))))
	if S != 0 {
		goto a
	}
	b = Fn9626(m, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	A = Fn64572(m, V, 65536, g, g)
	a = m.M
	if A == g {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 1
k:
	W = *I(p.Add(a, u(b)))
	l = 0
	C = Fn64572(m, W, 2, l, l)
	a = m.M
	if C == l {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 10211
l:
	d = 0
m:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if D == 47 {
		goto e
	}
	if D == 92 {
		goto e
	}
	d = d + -1
	goto m
h:
	switch l1 + -146 {
	case 0, 3:
		goto a
	case 1, 2:
		goto c
	default:
	}
	if l1 == 159 {
		goto a
	}
	if l1 == 203 {
		goto a
	}
	goto c
b:
	return 0
e:
	n = 0
	if d != -5 {
		e = n
		goto d
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if X != 112 {
		e = n
		goto d
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 1))))
	if Y != 108 {
		e = n
		goto d
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 1))))
	if Z == 95 {
		goto n
	}
	E = 0
o:
	e = E
d:
	if e == 0 {
		goto f
	}
	aa = *I(p.Add(a, u(b)))
	o = 0
	q = Fn64572(m, aa, 512, o, o)
	a = m.M
	if q == o {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = e
	ab = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ab
f:
	ac = *I(p.Add(a, u(b)))
	r = 0
	F = Fn64572(m, ac, 128, r, r)
	a = m.M
	if F == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 3565
p:
	f = 32
q:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[17]))), 0, 1))))
	if G == 47 {
		goto g
	}
	if G == 92 {
		goto g
	}
	s = -1
	K = f + s
	if K != s {
		f = K
		goto q
	}
	t = s
r:
	ad = *I(p.Add(a, u(b)))
	w = 0
	x = Fn64572(m, ad, 64, w, w)
	a = m.M
	if x == w {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 31 - t
	*I(p.Add(a, u(x))) = t + 507487
s:
	ae = *I(p.Add(a, u(b)))
	y = 0
	z = Fn64572(m, ae, 256, y, y)
	a = m.M
	if z == y {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 20
	*I(p.Add(a, u(z))) = 210724
t:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 212, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ag
	*I(p.Add(a, u(c))) = l1
	ah = Fn9627(m, b, 10211, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto u
	}
	am = Fn9629(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
n:
	E = 305676
	goto o
u:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn9629(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto b
g:
	t = f
	goto r
}
func Fn25819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var C, E, F, G, f, K, g, L, N, O, c, P, k, Q, R, x i
	var l, S, T, U, y, V, W, X, Y, Z, n, e, aa, ab, z, ac i
	var ad, ae, af i
	var o, q, r, A, ag, s, t, w j
	var ah, ai, aj, ak d
	C = m.G0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = Fn25667(m, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	n = l2
c:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = e
	s = -4436860832214679552
	*J(p.Add(a, v(u(l0))+88)) = s
	t = 0
	*J(p.Add(a, v(u(l0))+80)) = t
	*J(p.Add(a, v(u(l0))+72)) = s
	*J(p.Add(a, v(u(l0))+64)) = s
	*I(p.Add(a, v(u(l0))+48)) = e
	*J(p.Add(a, v(u(l0))+40)) = t
	w = 1
	*J(p.Add(a, v(u(l0))+32)) = w
	*J(p.Add(a, v(u(l0))+24)) = w
	*J(p.Add(a, v(u(l0))+16)) = -4616189618054758400
	*J(p.Add(a, v(u(l0))+4)) = t
	aa = 255
	*B(p.Add(a, v(u(l0))+3)) = b(aa)
	*I(p.Add(a, v(u(l0))+104)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = w
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 2))) = h(e)
	ab = i(*B(p.Add(a, v(u(l0))+2)))
	z = ab & -4
	*B(p.Add(a, v(u(l0))+2)) = b(z)
	*I(p.Add(a, v(u(l0))+100)) = l4
	*I(p.Add(a, v(u(l0))+96)) = n
	ac = 31
	*B(p.Add(a, u(l0))) = b(ac)
	*D(p.Add(a, v(u(l0))+56)) = l5
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	ae = ad&2 | z
	*B(p.Add(a, v(u(l0))+2)) = b(ae)
	Fn18668(m, l1, l0, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(K-g) < 136 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = g + 136
	c = g
e:
	if c != 0 {
		goto f
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	l = P & -3
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = -1
	*J(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+100)) = l3
	*I(p.Add(a, v(u(c))+96)) = l2
	S = 34
	*B(p.Add(a, u(c))) = b(S)
	T = 0
	*B(p.Add(a, v(u(c))+112)) = b(T)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	y = 2
	V = U&y | l
	*B(p.Add(a, v(u(c))+2)) = b(V)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	*D(p.Add(a, v(u(c))+64)) = ai
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = ak
	ag = *J(p.Add(a, v(u(l2))+40))
	*J(p.Add(a, v(u(c))+40)) = ag
	W = i(*B(p.Add(a, v(u(l2))+1)))
	*B(p.Add(a, v(u(c))+1)) = b(W)
	X = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(c))+4)) = X
	Y = i(*B(p.Add(a, v(u(l2))+2)))
	Z = Y&y | l
	*B(p.Add(a, v(u(c))+2)) = b(Z)
	n = c
	goto c
a:
	return
d:
	L = Fn52150(m, f, 136)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		c = L
		goto e
	}
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(k)
	o = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = o
	*I(p.Add(a, v(u(c))+112)) = k
	q = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = q
	r = 0
	*J(p.Add(a, v(u(c))+80)) = r
	*J(p.Add(a, v(u(c))+72)) = q
	*J(p.Add(a, v(u(c))+64)) = q
	A = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = A
	*I(p.Add(a, v(u(c))+48)) = k
	*J(p.Add(a, v(u(c))+40)) = r
	*J(p.Add(a, v(u(c))+32)) = o
	*J(p.Add(a, v(u(c))+24)) = o
	*J(p.Add(a, v(u(c))+16)) = A
	*J(p.Add(a, v(u(c))+4)) = r
	Q = 255
	*B(p.Add(a, v(u(c))+3)) = b(Q)
	R = i(*B(p.Add(a, v(u(c))+2)))
	x = R & -4
	*B(p.Add(a, v(u(c))+2)) = b(x)
	l = x
	goto g
}
func Fn26048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, aJ, f, V, b, t, k, W, aK, w, X, Y, x, aL, Z, aa i
	var ab, l, ac, aM, aN, n, aO, y, z, aP, aQ, A, ad, ae, B, C i
	var af, E, o, ag, F, G, H, aR, ah, ai, aS, aj, ak, al, am, an i
	var q, J, aT, K, r, ao, L, N, O, ap, e, P, Q, aq, ar, as i
	var c, aU, aV, aW, at, au, g, av, aw, R, S, ax, aX, aY, ay, s i
	var az, aZ, a0, aA, h, aB, T, aC, aD, a1, a2, aE, a3, a4, aF, aG i
	var U, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi d
	var aH j
	_, _ = a5, a8
	aI = m.G0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = aJ + l1<<5
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if b != -1 {
		goto g
	}
	if V == -1 {
		goto c
	}
	t = l0 + 124
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if u(W) <= u(k) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ak = aK
	al = f
	am = k
i:
	an = am + 4
	*I(p.Add(a, v(u(l0))+128)) = an
	q = (an-ak)>>2 + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4))) = q
	if q == 0 {
		goto e
	}
	J = *I(p.Add(a, u(t)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(J+q<<2)), 0, 4)))
	K = aT
	r = q
j:
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ao = r + -1
	L = i(u(ao) >> 1)
	N = J + L<<2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	if base.F64_lt(bb, bc) != 0 {
		goto e
	}
	*I(p.Add(a, u(N))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(J+r<<2)), 0, 4))) = O
	ap = *I(p.Add(a, u(N)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4))) = r
	if 1 < u(ao) {
		K = ap
		r = L
		goto j
	}
e:
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
b:
	aF = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	if aF == 0 {
		goto k
	}
	m.ExcPending = 1
a:
	return
l:
	aE = Fn9036(m, 4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = 9706628
	Fn9040(m, aE, 9706744, 3542)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto d
g:
	e = l0 + 124
	if V != -1 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Q = *I(p.Add(a, u(e)))
	aq = (P-Q)>>2 + -1
	if b != aq {
		goto n
	}
	*I(p.Add(a, v(u(e))+4)) = P + -4
o:
	*I(p.Add(a, v(u(f))+24)) = -1
	return
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = k - w
	Y = X >> 2
	x = Y + 1
	if u(x) < 1073741824 {
		goto p
	}
	Fn26049(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto d
p:
	Z = W - w
	aa = Z >> 1
	if u(x) < u(aa) {
		goto q
	}
	ab = x
r:
	if u(Z) < 2147483644 {
		goto s
	}
	l = 1073741823
t:
	if l != 0 {
		goto u
	}
	B = w
	C = k
	af = Y
	E = 0
v:
	o = E + X
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = f
	ag = 2
	F = o - af<<(uint(ag)%32)
	if B == C {
		aj = f
		goto w
	}
	G = B
	H = F
x:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aR
	ah = 4
	ai = G + ah
	if ai != C {
		G = ai
		H = H + ah
		goto x
	}
	aS = *I(p.Add(a, u(o)))
	aj = aS
w:
	*I(p.Add(a, v(u(l0))+132)) = E + l<<(uint(ag)%32)
	*I(p.Add(a, v(u(l0))+124)) = F
	ak = F
	al = aj
	am = o
	goto i
u:
	if u(l) < 1073741824 {
		goto y
	}
	ac = Fn9036(m, 4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 9706628
	Fn9040(m, ac, 9706744, 3542)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto d
q:
	ab = aa
	goto r
s:
	l = ab
	goto t
y:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	y = *I(p.Add(a, v(u(n))+4))
	z = (l<<2 + 7) & -8
	if u(aO-y) < u(z) {
		goto z
	}
	*I(p.Add(a, v(u(n))+4)) = y + z
	A = y
A:
	if A == 0 {
		goto l
	}
	ad = *I(p.Add(a, v(u(l0))+128))
	ae = *I(p.Add(a, v(u(l0))+124))
	B = ae
	C = ad
	af = (ad - ae) >> 2
	E = A
	goto v
z:
	aP = Fn52150(m, n, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	A = aP
	goto A
m:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		goto B
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c+b<<2)), 0, 4)))
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c+(b<<1+-2)&-4)), 0, 4)))
	be = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 8)))
	if base.F64_lt(bd, be) == 0 {
		goto C
	}
B:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	at = (aW - c) >> 2
	au = b
	g = b
D:
	av = 1
	aw = g << (uint(av) % 32)
	R = aw + 2
	S = aw | av
	if u(at) <= u(S) {
		s = au
		goto E
	}
	ax = 2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c+g<<(uint(ax)%32))), 0, 4)))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c+S<<(uint(ax)%32))), 0, 4)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	if base.F64_lt(bf, bg) != 0 {
		goto F
	}
	ay = g
G:
	s = ay
E:
	if u(at) <= u(R) {
		h = s
		goto H
	}
	az = 2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+s<<(uint(az)%32))), 0, 4)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+R<<(uint(az)%32))), 0, 4)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 8)))
	if base.F64_lt(bh, bi) != 0 {
		goto I
	}
	aA = s
J:
	h = aA
H:
	if h == g {
		goto f
	}
	aB = 2
	T = c + g<<(uint(aB)%32)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aD = c + h<<(uint(aB)%32)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, u(T))) = a1
	*I(p.Add(a, u(aD))) = aC
	a2 = *I(p.Add(a, u(T)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 24, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 24, 4))) = h
	au = h
	g = h
	goto D
n:
	*I(p.Add(a, v(u(e))+4)) = P + -4
	ar = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Q+aq<<(uint(ar)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 24, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+b<<(uint(ar)%32))), 0, 4))) = as
	Fn26052(m, e, b)
	a = m.M
	goto o
f:
	goto c
C:
	Fn26050(m, e, b)
	a = m.M
	goto f
F:
	ay = S
	goto G
I:
	aA = R
	goto J
k:
	aG = i(aH)
	m.G0 = aI
	U = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 10807628
	*I(p.Add(a, u(U))) = 0
	a5 = Fn9026(m, aG)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if a7 != 1 {
		goto K
	}
	a8 = Fn9042(m, aG)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
K:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
}
func Fn26125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, C, c, D, E, F, f, d, G, H, K, L, N, O, P, Q i
	var g, n, R, T, o, V, h, W, X, Y, Z, aa, ab, q, ac, ad i
	var r, ae, af, ag, ah, s, ai, aj, t, ak, k, l, w, al, am, e i
	var an, x, ao, y, ap i
	var aq, ar, z j
	_, _ = ak, al
	A = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l1
	*I(p.Add(a, v(u(c))+36)) = 10213128
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(A)
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20564(m, c+32, D, c+36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+32))
	if F != 0 {
		goto h
	}
	y = 1094
i:
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, y, 0, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
a:
	return
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	d = Fn9646(m, c+20, 9359917)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 825, 1))))
	if H&128 != 0 {
		goto e
	}
	Fn15659(m, c+18, f, 859347, 16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	Q = i(*B(p.Add(a, v(u(c))+18)))
	if Q != 0 {
		goto e
	}
	g = 0
	n = *I(p.Add(a, u(f)))
	if n == g {
		h = g
		goto f
	}
	R = *I(p.Add(a, v(u(c))+32))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4260, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if o == 0 {
		h = g
		goto f
	}
	V = Fn9471(m, n, o)
	a = m.M
	h = base.B2i32(V == 0)
f:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto k
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
k:
	if h != 0 {
		goto d
	}
l:
	k = 1095
	l = 0
g:
	w = *I(p.Add(a, v(u(c))+32))
	if w == 0 {
		goto m
	}
	al = Fn9550(m, w+3128)
	a = m.M
m:
	if l == 0 {
		y = k
		goto i
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if am != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(an+-3) < 2 {
		goto b
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = z
	x = 0
	*I(p.Add(a, v(u(e))+588)) = x
	*B(p.Add(a, v(u(e))+76)) = b(x)
	*I(p.Add(a, v(u(e))+72)) = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = z
	goto b
c:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if t == 0 {
		goto n
	}
	ak = Fn9550(m, t+3128)
	a = m.M
n:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
d:
	q = 0
	ac = *I(p.Add(a, v(u(c))+32))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(6288), 4)))))
	if ad != 1053 {
		goto o
	}
	k = q
	l = 1
	goto g
e:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto d
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
	goto d
j:
	L = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < N {
		goto p
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto c
o:
	r = 1
	ae = *I(p.Add(a, v(u(c))+32))
	af = base.AtomicLoad32_8u(m, ae, i(9081))
	if af != r {
		goto q
	}
	ag = base.AtomicLoad32_8u(m, l0, i(9081))
	if ag == 0 {
		goto l
	}
q:
	ah = *I(p.Add(a, v(u(c))+32))
	if l2 != 0 {
		goto r
	}
	s = 1053
s:
	Fn24131(m, ah, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	k = q
	l = r
	goto g
r:
	s = 1317
	goto s
}
func Fn26598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, e, Y, c, z, Z, g, aa, A, C, ab, l, n, ac, t, ad i
	var D, o, q, ae, w, af, ag, d, E, ah, G, H, K, ai, h, L i
	var aj, k, r, N, O, x, ak, P, s, Q, al, y, am, R, an, S i
	var T, U, ao, ap i
	var aq j
	var V, W f
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = Fn26612(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	w = *I(p.Add(a, v(u(q))+4))
	if u(ae-w) < 16 {
		goto i
	}
	*I(p.Add(a, v(u(q))+4)) = w + 16
	d = w
j:
	if d == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	E = 0
	*I(p.Add(a, u(d))) = E
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aq
	V = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ah = *I(p.Add(a, v(u(l1))+20))
	W = base.F32_convert_i32_u(ah + 1)
	if c == E {
		goto l
	}
	if base.F32_lt(base.F32_mul(V, base.F32_convert_i32_u(c)), W) == 0 {
		k = c
		r = o
		goto c
	}
l:
	G = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	H = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(W, V)))
	if u(H) < u(G) {
		goto m
	}
	K = H
n:
	Fn26603(m, l1, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	L = h + -1
	if h&L != 0 {
		goto o
	}
	k = h
	r = L & e
c:
	N = *I(p.Add(a, u(l1)))
	O = N + r<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x != 0 {
		goto p
	}
	ak = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = ak
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(O))) = l1 + 12
	P = *I(p.Add(a, u(d)))
	if P == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = k + -1
	if k&Q != 0 {
		goto q
	}
	y = s & Q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+y<<2)), 0, 4))) = d
d:
	R = 1
	an = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = an + R
	S = R
	T = d
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(S)
	*I(p.Add(a, u(l0))) = T
	return
a:
	return
k:
	U = Fn9036(m, 4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 9706628
	Fn9040(m, U, 9706744, 3542)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = base.I32_popcnt(c)
	if 1 < u(z) {
		goto s
	}
	g = (c + -1) & e
f:
	aa = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	if A == 0 {
		o = g
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		o = g
		goto b
	}
	ab = *I(p.Add(a, u(l2)))
	l = C
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto u
	}
	if 1 < u(z) {
		goto v
	}
	t = n & (c + -1)
g:
	if t != g {
		o = g
		goto b
	}
w:
	D = *I(p.Add(a, u(l)))
	if D != 0 {
		l = D
		goto t
	}
	o = g
	goto b
s:
	if u(e) < u(c) {
		g = e
		goto f
	}
	Z = base.I32_rem_u_s(e, c)
	g = Z
	goto f
u:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ad != ab {
		goto w
	}
	S = 0
	T = l
	goto r
v:
	if u(n) < u(c) {
		t = n
		goto g
	}
	ac = base.I32_rem_u_s(n, c)
	t = ac
	goto g
i:
	af = Fn52150(m, q, 16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
	goto j
m:
	K = G
	goto n
o:
	if !(u(h) <= u(e)) {
		k = h
		r = e
		goto c
	}
	aj = base.I32_rem_u_s(e, h)
	k = h
	r = aj
	goto c
p:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(d))) = am
	*I(p.Add(a, u(x))) = d
	goto d
q:
	if u(s) < u(k) {
		y = s
		goto e
	}
	al = base.I32_rem_u_s(s, k)
	y = al
	goto e
}
func Fn27008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, f, F, d, c, G, H, K, g, L, N, h, O, P i
	var Q, t, R, T, w, U, V, x, y, W, X, Y, z, l, Z, aa i
	var ab, A, n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, e, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, B, o i
	var C, q, r, aC i
	var D, aD, aE, aF j
	_ = ad
	E = m.G0
	b = E - 64
	m.G0 = b
	s = l0 + 4
	f = b + 44
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = F
b:
	if d == s {
		goto e
	}
	c = Fn27002(m, b+32, d+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = D
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = i(*S(p.Add(a, v(u(b))+43)))
	if K < 0 {
		goto f
	}
	g = c
g:
	L = *I(p.Add(a, v(u(b))+44))
	N = i(*S(p.Add(a, v(u(b))+55)))
	if N < 0 {
		goto h
	}
	h = f
i:
	if 4294967295 < v(D) {
		goto j
	}
	Fn25364(m, l1, g, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(c)))
	Q = i(*S(p.Add(a, v(u(b))+43)))
	if Q < 0 {
		goto k
	}
	t = c
l:
	R = *I(p.Add(a, v(u(b))+44))
	T = i(*S(p.Add(a, v(u(b))+55)))
	if T < 0 {
		goto m
	}
	w = f
n:
	Fn23919(m, l1, t, w, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
o:
	*I(p.Add(a, v(u(b))+24)) = 9960556
	x = 0
	*I(p.Add(a, v(u(b))+28)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if y == x {
		goto p
	}
	*I(p.Add(a, v(u(b))+28)) = y
p:
	W = i(*S(p.Add(a, v(u(b))+43)))
	*I(p.Add(a, v(u(l1))+v(k[18]))) = b + 24
	X = *I(p.Add(a, v(u(l1))+1028))
	Y = *I(p.Add(a, u(c)))
	if W < 0 {
		goto q
	}
	z = c
r:
	l = Fn11138(m, b+12, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+44))
	ab = i(*S(p.Add(a, v(u(b))+55)))
	if ab < 0 {
		goto s
	}
	A = f
t:
	n = Fn11138(m, b, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn47114(m, X, l, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto u
	}
	as = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < as {
		goto v
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, at)
	a = m.M
v:
	au = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < au {
		goto w
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, av)
	a = m.M
w:
	aw = *I(p.Add(a, v(u(l1))+v(k[18])))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[18]))) = ax
	ay = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < ay {
		goto x
	}
	az = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, az)
	a = m.M
x:
	aA = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aA {
		goto y
	}
	aB = *I(p.Add(a, u(c)))
	Fn9058(m, aB)
	a = m.M
y:
	B = *I(p.Add(a, v(u(d))+4))
	if B == 0 {
		goto z
	}
	o = B
A:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if C != 0 {
		o = C
		goto A
	}
	d = o
	goto b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto B
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25118(m, l0, aq)
	a = m.M
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn25118(m, l0, ar)
	a = m.M
	Fn25124(m, e+16)
	a = m.M
	Fn9018(m, e, 48)
	a = m.M
B:
	*I(p.Add(a, u(l0))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	m.G0 = b + 64
	return
c:
	return
f:
	g = H
	goto g
h:
	h = L
	goto i
a:
	al = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < am {
		goto C
	}
	an = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, an)
	a = m.M
C:
	ao = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ao {
		goto D
	}
	ap = *I(p.Add(a, u(c)))
	Fn9058(m, ap)
	a = m.M
D:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto c
j:
	Fn23896(m, l1, 4, g, h, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
k:
	t = P
	goto l
m:
	w = R
	goto n
q:
	z = Y
	goto r
d:
	ai = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < aj {
		goto E
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, ak)
	a = m.M
E:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
s:
	A = aa
	goto t
u:
	af = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ag {
		goto F
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, ah)
	a = m.M
F:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto d
z:
	q = d
G:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if base.B2i32(q == aC) == 0 {
		q = r
		goto G
	}
	d = r
	goto b
}
func Fn27021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, F, G, s, H, J, t, K, d, L, N, O, P, Q, R i
	var T, w, U, V, W, X, e, Y, Z, x, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, h, aj, ak, l, y, al, am, an, ao, ap, n, o, g i
	var z, q, aq, A, ar, C, D, as, at, r, au, av, aw, ax, ay, az i
	var aA, c, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var f i
	var aP, aQ, aR j
	_, _ = aJ, aN
	E = m.G0
	b = E - 64
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-148)), 0, 4)))
	s = l3 + G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 60, 4)))
	t = m.T0[J].(func(*base.Module, i) i)(m, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	d = Fn11138(m, b+44, 394761)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, t, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		h = 1
		goto f
	}
	R = *I(p.Add(a, u(l3)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-148)), 0, 4)))
	w = l3 + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 60, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = Fn11138(m, b+32, 394761)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = Fn46410(m, W, e, b+56, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ah {
		h = x
		goto f
	}
	ai = *I(p.Add(a, u(e)))
	Fn9058(m, ai)
	a = m.M
	h = x
f:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aj {
		goto i
	}
	ak = *I(p.Add(a, u(d)))
	Fn9058(m, ak)
	a = m.M
i:
	if h != 0 {
		goto d
	}
	l = 0
	y = Fn14657(m, l0, b+56, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	am = Fn26316(m, b+56, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto k
	}
j:
	if l4 == 0 {
		f = l
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 52, 4)))
	n = 1286
	o = 0
	g = -40
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[9]))), 0, 4)))
	if n < q {
		goto g
	}
	if z+q <= n {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	A = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+(n-q)<<(uint(A)%32)+o<<(uint(A)%32))), 0, 4)))
	D = ar
m:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, u(b))) = as
	Fn25222(m, l0, 1, 1286, D, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = l
c:
	m.G0 = b + 64
	return f
b:
	ae = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < af {
		goto n
	}
	ag = *I(p.Add(a, u(d)))
	Fn9058(m, ag)
	a = m.M
n:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
a:
	return 0
e:
	goto a
h:
	ab = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ac {
		goto o
	}
	ad = *I(p.Add(a, u(e)))
	Fn9058(m, ad)
	a = m.M
o:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
d:
	f = 0
	goto c
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if r != 0 {
		goto p
	}
	if l4 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 395116
	Fn52178(m, 3889, 0, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
q:
	f = 1
	goto c
r:
	D = 433701
	goto m
g:
	C = g + 4
	if C != 0 {
		o = z + o
		g = C
		goto l
	}
	goto r
s:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 556, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, c, l1, l2, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto t
	}
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = base.B2i32(0 < aE)
	goto c
p:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 193, 1))))
	if av&64 == 0 {
		goto d
	}
	aw = *I(p.Add(a, u(l3)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 232, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn14665(m, 0, base.B2i32(ay != 0), aA, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	goto q
t:
	aG = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
}
func Fn27575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, W, X, g, Y, Z, aa, ab, A, ac, ad, ae, af, d i
	var ag, C, D, l, E, F, ah, G, ai, aj, K, ak, al, am, an, ao i
	var ap, aq, n, L, N, ar, as, c, at, au, o, O, av, q, P, aw i
	var r, Q, e, R, s, S, t, ax, w, x, ay, y, z, az, aA, aB i
	var aC, aD, aE, aF, T, f i
	var aG j
	_, _, _, _, _, _ = Z, ad, al, az, aC, aE
	U = m.G0
	b = U - 544
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if V == 0 {
		goto c
	}
	W = Fn27576(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		f = 1
		goto b
	}
c:
	g = 0
	if l1 == g {
		f = g
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if Y == 0 {
		f = g
		goto b
	}
	Z = Fn52228(m, b+532, l1, 512)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 2))) = h(ab)
	A = b + 16
	ac = Fn9478(m, A)
	a = m.M
	ad = Fn52229(m, b+532, A, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 4)))
	d = Fn52201(m, l1, 1552)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if C == 0 {
		goto d
	}
	D = 0
	l = D
	E = D
	F = C
h:
	ah = *I(p.Add(a, u(d)))
	G = ah + l
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G+4)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	if aj&57344 == 16384 {
		n = F
		goto e
	}
	*I(p.Add(a, v(u(b))+536)) = af
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ak = Fn9478(m, K)
	a = m.M
	al = Fn52229(m, b+532, K, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(b))+532))
	ao = Fn27576(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto i
	}
	N = 1
j:
	Fn52200(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(b))+532))
	Fn9058(m, as)
	a = m.M
	T = N
k:
	f = base.B2i32(d == 0) | T
b:
	m.G0 = b + 544
	return f
a:
	return 0
g:
	c = Fn9626(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	O = Fn64572(m, au, 65536, o, o)
	a = m.M
	if O == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
l:
	av = *I(p.Add(a, u(c)))
	q = 0
	P = Fn64572(m, av, 2, q, q)
	a = m.M
	if P == q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10181
m:
	aw = *I(p.Add(a, u(c)))
	r = 0
	Q = Fn64572(m, aw, 128, r, r)
	a = m.M
	if Q == r {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 378
n:
	e = 37
o:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
	if R == 47 {
		goto f
	}
	if R == 92 {
		goto f
	}
	s = -1
	S = e + s
	if S != s {
		e = S
		goto o
	}
	t = s
p:
	ax = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, ax, 64, w, w)
	a = m.M
	if x == w {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 36 - t
	*I(p.Add(a, u(x))) = t + 512910
q:
	ay = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, ay, 256, y, y)
	a = m.M
	if z == y {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 25
	*I(p.Add(a, u(z))) = 105708
r:
	az = Fn9627(m, c, 10181, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto s
	}
	aE = Fn9629(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = 0
	goto k
d:
	N = 0
	goto j
e:
	L = E + 1
	if u(L) < u(n) {
		l = l + 8
		E = L
		F = n
		goto h
	}
	goto d
i:
	aq = *I(p.Add(a, v(u(d))+4))
	n = aq
	goto e
f:
	t = e
	goto p
s:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn9629(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
}
func Fn28069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, k, X, e, Y, c, z, Z, g, aa, A, C, ab, n, o, ac i
	var t, ad, D, q, d, ae, w, af, ag, E, ah, G, H, J, ai, aj i
	var ak, K, L, h, al, l, r, N, O, x, am, P, s, Q, an, y i
	var ao, R, ap, S, T i
	var U, V f
	var aq j
	W = m.G0
	k = W - 16
	m.G0 = k
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = Fn28072(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto i
	}
	q = 0
a:
	d = Fn28073(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	w = 0
	*I(p.Add(a, u(d))) = w
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = w
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1 + 16
	U = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(E)
	ah = *I(p.Add(a, v(u(l1))+20))
	V = base.F32_convert_i32_u(ah + E)
	if c == w {
		goto j
	}
	if base.F32_lt(base.F32_mul(U, base.F32_convert_i32_u(c)), V) == 0 {
		l = c
		r = q
		goto c
	}
j:
	G = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	H = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(V, U)))
	if u(H) < u(G) {
		goto k
	}
	J = H
l:
	Fn24086(m, l1, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	l = h
	r = (h + -1) & e
c:
	N = *I(p.Add(a, u(l1)))
	O = N + r<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x != 0 {
		goto o
	}
	am = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = am
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(O))) = l1 + 12
	P = *I(p.Add(a, u(d)))
	if P == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = l + -1
	if l&Q != 0 {
		goto p
	}
	y = s & Q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+y<<2)), 0, 4))) = d
d:
	R = 1
	ap = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ap + R
	S = R
	T = d
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(S)
	*I(p.Add(a, u(l0))) = T
	m.G0 = k + 16
	return
b:
	return
i:
	z = base.I32_popcnt(c)
	if 1 < u(z) {
		goto r
	}
	g = (c + -1) & e
f:
	aa = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	if A == 0 {
		q = g
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		q = g
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	n = C
s:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto t
	}
	if 1 < u(z) {
		goto u
	}
	t = o & (c + -1)
g:
	if t != g {
		q = g
		goto a
	}
v:
	D = *I(p.Add(a, u(n)))
	if D != 0 {
		n = D
		goto s
	}
	q = g
	goto a
r:
	if u(e) < u(c) {
		g = e
		goto f
	}
	Z = base.I32_rem_u_s(e, c)
	g = Z
	goto f
t:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ad != ab {
		goto v
	}
	S = 0
	T = n
	goto q
u:
	if u(o) < u(c) {
		t = o
		goto g
	}
	ac = base.I32_rem_u_s(o, c)
	t = ac
	goto g
m:
	aj = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+8)), 4, 1))))
	if ak != 1 {
		goto w
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = 0
	*I(p.Add(a, v(u(d))+12)) = L
	if K == L {
		goto h
	}
	Fn9058(m, K)
	a = m.M
h:
	Fn9058(m, d)
	a = m.M
x:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto b
k:
	J = G
	goto l
w:
	if d == 0 {
		goto x
	}
	goto h
n:
	if !(u(h) <= u(e)) {
		l = h
		r = e
		goto c
	}
	al = base.I32_rem_u_s(e, h)
	l = h
	r = al
	goto c
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(d))) = ao
	*I(p.Add(a, u(x))) = d
	goto d
p:
	if u(s) < u(l) {
		y = s
		goto e
	}
	an = base.I32_rem_u_s(s, l)
	y = an
	goto e
}
func Fn28374(m *base.Module, l0 int32) {
	a := m.M
	var O, P, c, e, Q, R, h, C, S, T, y, j, b, z, A, U i
	var V, D, W, l, X, Y, n, o, E, Z, q, G, d, r, s, t i
	var aa, g, w, ab, ac, ad, ae, af, x, B, H, J, K, ag, L, ah i
	var ai, N, aj, ak i
	var al f
	_ = Q
	if l0 == 1 {
		c = 2
		goto c
	}
	if l0&(l0+-1) != 0 {
		goto h
	}
	c = l0
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18365736, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18365752, 4)))
	al = *F(p.Add(a, base.MemoryEA(m, 0, 18365764, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(R), al)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	C = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	y = C
l:
	if u(y) < u(c) {
		goto m
	}
	j = y
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	z = b << 2
	A = Fn52206(m, z, 1040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A == 0 {
		goto q
	}
	V = 0
	D = *I(p.Add(a, k[20]))
	*I(p.Add(a, k[20])) = A
	if D == V {
		l = A
		goto r
	}
	Fn9058(m, D)
	a = m.M
	W = *I(p.Add(a, k[20]))
	l = W
r:
	X = 0
	*I(p.Add(a, k[21])) = b
	if z == X {
		goto s
	}
	base.MemoryFill(m, l, i(0), z)
s:
	Y = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18365744, 4)))
	if n == Y {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto t
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l+q<<2)), 0, 4))) = 18365744
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto v
	}
	g = t & (b + -1)
f:
	if g != s {
		goto w
	}
	x = d
	B = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = B
		goto u
	}
b:
	return
h:
	O = Fn7927(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto c
	}
a:
	return
q:
	N = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	L = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *I(p.Add(a, k[20]))
	*I(p.Add(a, k[20])) = J
	if K == J {
		goto x
	}
	Fn9058(m, K)
	a = m.M
x:
	ag = 0
	*I(p.Add(a, k[21])) = ag
	goto b
d:
	S = Fn7927(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
	goto l
j:
	C = h
	goto k
m:
	j = c
	goto n
t:
	if u(o) < u(b) {
		q = o
		goto e
	}
	Z = base.I32_rem_u_s(o, b)
	q = Z
	goto e
v:
	if u(t) < u(b) {
		g = t
		goto f
	}
	aa = base.I32_rem_u_s(t, b)
	g = aa
	goto f
w:
	w = l + g<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if ab == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		B = g
		goto g
	}
	ac = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ac
	ad = *I(p.Add(a, u(w)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(d))) = ae
	af = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = d
	x = r
	B = s
	goto g
}
func Fn28397(m *base.Module, l0 int32) {
	a := m.M
	var O, P, c, e, Q, R, h, C, S, T, y, j, b, z, A, U i
	var V, D, W, l, X, Y, n, o, E, Z, q, G, d, r, s, t i
	var aa, g, w, ab, ac, ad, ae, af, x, B, H, J, K, ag, L, ah i
	var ai, N, aj, ak i
	var al f
	_ = Q
	if l0 == 1 {
		c = 2
		goto c
	}
	if l0&(l0+-1) != 0 {
		goto h
	}
	c = l0
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18365780, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18365796, 4)))
	al = *F(p.Add(a, base.MemoryEA(m, 0, 18365800, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(R), al)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	C = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	y = C
l:
	if u(y) < u(c) {
		goto m
	}
	j = y
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	z = b << 2
	A = Fn52206(m, z, 1040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A == 0 {
		goto q
	}
	V = 0
	D = *I(p.Add(a, k[22]))
	*I(p.Add(a, k[22])) = A
	if D == V {
		l = A
		goto r
	}
	Fn9058(m, D)
	a = m.M
	W = *I(p.Add(a, k[22]))
	l = W
r:
	X = 0
	*I(p.Add(a, k[23])) = b
	if z == X {
		goto s
	}
	base.MemoryFill(m, l, i(0), z)
s:
	Y = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18365788, 4)))
	if n == Y {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto t
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l+q<<2)), 0, 4))) = 18365788
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto v
	}
	g = t & (b + -1)
f:
	if g != s {
		goto w
	}
	x = d
	B = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = B
		goto u
	}
b:
	return
h:
	O = Fn7927(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto c
	}
a:
	return
q:
	N = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	L = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *I(p.Add(a, k[22]))
	*I(p.Add(a, k[22])) = J
	if K == J {
		goto x
	}
	Fn9058(m, K)
	a = m.M
x:
	ag = 0
	*I(p.Add(a, k[23])) = ag
	goto b
d:
	S = Fn7927(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
	goto l
j:
	C = h
	goto k
m:
	j = c
	goto n
t:
	if u(o) < u(b) {
		q = o
		goto e
	}
	Z = base.I32_rem_u_s(o, b)
	q = Z
	goto e
v:
	if u(t) < u(b) {
		g = t
		goto f
	}
	aa = base.I32_rem_u_s(t, b)
	g = aa
	goto f
w:
	w = l + g<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if ab == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		B = g
		goto g
	}
	ac = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ac
	ad = *I(p.Add(a, u(w)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(d))) = ae
	af = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = d
	x = r
	B = s
	goto g
}
func Fn30074(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aN, b, aO, aP, z, aQ, q, G, aR, aS, ac, H, aT, aU, r, K i
	var aV, aW, ad, ae, aX, s, af, aY, L, aZ, N, a0, ag, O, a1, a2 i
	var ah, ai, a3, t, aj, a4, P, a5, Q, a6, ak, R, a7, a8, al, S i
	var a9, ba, am, T, bb, k, w, an, ao, ap, aq, bc, x, U, bd, ar i
	var V, as j
	var be, bf, bg, bh, bi, c, at, au, bj, A, C, bk, bl, bm, bn, l d
	var bo, E, F, bp, bq, br, bs, n, av, W, aw, ax, ay, bt, bu, az d
	var X, aA, bv, bw, bx, by, bz, bA, aB, aC, bB, bC, aD, Y, aE, bD d
	var bE, bF, bG, bH, bI, aF, bJ, bK, bL, bM, aG, aH, bN, aI, bO, g d
	var h, e, Z, f, aJ, aK, bP, bQ, aL, aM, aa, ab, bR, bS, bT, o d
	var bU, bV, bW, bX, y d
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l3
	V = 0
	*J(p.Add(a, v(u(b))+48)) = V
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+40)) = V
	*J(p.Add(a, v(u(b))+32)) = V
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 117, 1))))
	if aO != 1 {
		goto j
	}
	bf = *D(p.Add(a, u(l0)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_sub(bf, bg)), d(1.5707963267948966)) != 0 {
		goto a
	}
j:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 117, 1))))
	if aP != 1 {
		goto k
	}
	bh = *D(p.Add(a, u(l1)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_sub(bh, bi)), d(1.5707963267948966)) != 0 {
		goto a
	}
k:
	c = l2
	at = l3
	z = 0
	au = d(0)
l:
	if z == -10 {
		aI = at
		goto m
	}
	aQ = m.G0
	q = aQ - 16
	m.G0 = q
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto n
	}
	if u(G) < 1044816030 {
		l = d(1)
		goto b
	}
	bj = Fn11982(m, c, d(0))
	a = m.M
	l = bj
b:
	m.G0 = q + 16
	*D(p.Add(a, v(u(b))+24)) = l
	aS = m.G0
	ac = 16
	H = aS - ac
	m.G0 = H
	aT = Fn29441(m, b+24, b+48, H+15)
	a = m.M
	m.G0 = H + ac
	if aT != 0 {
		goto a
	}
	aU = m.G0
	r = aU - 16
	m.G0 = r
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto o
	}
	if u(K) < 1045430272 {
		n = c
		goto c
	}
	bo = Fn11985(m, c, d(0), 0)
	a = m.M
	n = bo
c:
	m.G0 = r + 16
	*D(p.Add(a, v(u(b))+16)) = n
	av = *D(p.Add(a, v(u(b))+24))
	W = base.F64_mul(av, av)
	aw = base.F64_add(base.F64_mul(base.F64_neg(be), W), d(1))
	ax = d(0)
	aW = i(*B(p.Add(a, v(u(l0))+117)))
	if aW != 0 {
		aB = ax
		goto p
	}
	ad = 16
	ae = b + 40
	aX = m.G0
	s = aX - ad
	m.G0 = s
	af = 1
	aY = i(*B(p.Add(a, v(u(l0))+117)))
	if aY != af {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 0
	N = af
g:
	m.G0 = s + 16
	if N == 0 {
		goto a
	}
	bx = *D(p.Add(a, v(u(l0))+96))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(W, bx)
	a0 = m.G0
	ag = 16
	O = a0 - ag
	m.G0 = O
	a1 = Fn29441(m, b+8, b+48, O+15)
	a = m.M
	m.G0 = O + ag
	if a1 != 0 {
		goto a
	}
	by = *D(p.Add(a, v(u(l0))+88))
	bz = *D(p.Add(a, v(u(b))+24))
	bA = *D(p.Add(a, v(u(b))+8))
	aB = base.F64_mul(base.F64_div(by, bz), base.F64_sqrt(base.F64_div(aw, bA)))
p:
	a2 = i(*B(p.Add(a, v(u(l1))+117)))
	if a2 != 0 {
		aF = ax
		goto r
	}
	ah = 16
	ai = b + 32
	a3 = m.G0
	t = a3 - ah
	m.G0 = t
	aj = 1
	a4 = i(*B(p.Add(a, v(u(l1))+117)))
	if a4 != aj {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 0
	Q = aj
h:
	m.G0 = t + 16
	if Q == 0 {
		goto a
	}
	bF = *D(p.Add(a, v(u(l1))+96))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(W, bF)
	a6 = m.G0
	ak = 16
	R = a6 - ak
	m.G0 = R
	a7 = Fn29441(m, b+8, b+48, R+15)
	a = m.M
	m.G0 = R + ak
	if a7 != 0 {
		goto a
	}
	bG = *D(p.Add(a, v(u(l1))+88))
	bH = *D(p.Add(a, v(u(b))+24))
	bI = *D(p.Add(a, v(u(b))+8))
	aF = base.F64_mul(base.F64_div(bG, bH), base.F64_sqrt(base.F64_div(aw, bI)))
r:
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(aB, aF)
	a8 = m.G0
	al = 16
	S = a8 - al
	m.G0 = S
	a9 = Fn29441(m, b+8, b+48, S+15)
	a = m.M
	m.G0 = S + al
	if a9 != 0 {
		goto a
	}
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bK = *D(p.Add(a, v(u(b))+40))
	bL = *D(p.Add(a, v(u(b))+32))
	bM = *D(p.Add(a, v(u(b))+8))
	aG = base.F64_div(base.F64_sub(base.F64_add(bJ, bK), bL), bM)
	*D(p.Add(a, u(b))) = aG
	aH = base.F64_abs(aG)
	if z == 0 {
		goto t
	}
	if base.F64_gt(aH, au) != 0 {
		goto a
	}
t:
	ba = m.G0
	am = 16
	T = ba - am
	m.G0 = T
	bb = Fn29441(m, b, b+48, T+15)
	a = m.M
	m.G0 = T + am
	if bb == 0 {
		goto u
	}
	bN = *D(p.Add(a, v(u(b))+56))
	aI = bN
m:
	bO = *D(p.Add(a, v(u(l0))+24))
	g = base.F64_div(aI, bO)
	as = base.I64_reinterpret_f64(g)
	k = base.I32_wrap_i64(j(v(as)>>32)) & 2147483647
	if u(k) < 1141899264 {
		goto v
	}
	if base.F64_ne(g, g) != 0 {
		aa = g
		goto e
	}
	ab = base.F64_copysign(d(1.5707963267948966), g)
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8))) = ab
	ao = i(*B(p.Add(a, v(u(l0))+117)))
	if ao != 0 {
		goto w
	}
	ap = l0
x:
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	if ao != 0 {
		goto y
	}
	aq = b + 40
z:
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = base.F64_add(bR, bS)
	ar = 1
A:
	m.G0 = b + 64
	return ar
a:
	ar = 0
	goto A
u:
	bT = *D(p.Add(a, u(b)))
	o = base.F64_sub(c, bT)
	bc = m.G0
	x = bc - 16
	m.G0 = x
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto B
	}
	if u(U) < 1044381696 {
		y = o
		goto f
	}
	bU = Fn11988(m, o, d(0), 0)
	a = m.M
	y = bU
f:
	m.G0 = x + 16
	*D(p.Add(a, v(u(b))+56)) = y
	c = o
	at = y
	z = z + -1
	au = aH
	goto l
n:
	if !(u(G) < 2146435072) {
		l = base.F64_sub(c, c)
		goto b
	}
	aR = Fn11984(m, c, q)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch aR & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	bk = Fn11982(m, C, A)
	a = m.M
	l = bk
	goto b
E:
	bn = Fn11985(m, C, A, 1)
	a = m.M
	l = bn
	goto b
D:
	bm = Fn11982(m, C, A)
	a = m.M
	l = base.F64_neg(bm)
	goto b
C:
	bl = Fn11985(m, C, A, 1)
	a = m.M
	l = base.F64_neg(bl)
	goto b
o:
	if !(u(K) < 2146435072) {
		n = base.F64_sub(c, c)
		goto c
	}
	aV = Fn11984(m, c, r)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	F = *D(p.Add(a, u(r)))
	switch aV & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	bp = Fn11985(m, F, E, 1)
	a = m.M
	n = bp
	goto c
H:
	bs = Fn11982(m, F, E)
	a = m.M
	n = base.F64_neg(bs)
	goto c
G:
	br = Fn11985(m, F, E, 1)
	a = m.M
	n = base.F64_neg(br)
	goto c
F:
	bq = Fn11982(m, F, E)
	a = m.M
	n = bq
	goto c
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = 0
	L = Fn30086(m, l0, b+ad, s+8)
	a = m.M
	if L == 0 {
		N = L
		goto g
	}
	aZ = *I(p.Add(a, v(u(l0))+112))
	ay = d(-1)
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	az = base.F64_div(bt, bu)
	if base.F64_lt(az, ay) != 0 {
		goto I
	}
	X = az
J:
	if base.F64_gt(X, d(1)) != 0 {
		goto K
	}
	aA = X
L:
	bv = Fn11979(m, aA)
	a = m.M
	bw = *D(p.Add(a, v(u(s))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(aZ), bv), bw)
	N = L
	goto g
I:
	X = ay
	goto J
K:
	aA = d(1)
	goto L
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = 0
	P = Fn30086(m, l1, b+ah, t+8)
	a = m.M
	if P == 0 {
		Q = P
		goto h
	}
	a5 = *I(p.Add(a, v(u(l1))+112))
	aC = d(-1)
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
	aD = base.F64_div(bB, bC)
	if base.F64_lt(aD, aC) != 0 {
		goto M
	}
	Y = aD
N:
	if base.F64_gt(Y, d(1)) != 0 {
		goto O
	}
	aE = Y
P:
	bD = Fn11979(m, aE)
	a = m.M
	bE = *D(p.Add(a, v(u(t))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(a5), bD), bE)
	Q = P
	goto h
M:
	Y = aC
	goto N
O:
	aE = d(1)
	goto P
e:
	ab = aa
	goto i
v:
	if 1071382527 < u(k) {
		goto Q
	}
	if 1044381696 <= u(k) {
		e = g
		w = -1
		goto d
	}
	aa = g
	goto e
d:
	Z = base.F64_mul(e, e)
	f = base.F64_mul(Z, Z)
	aJ = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aK = base.F64_mul(Z, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(k) {
		goto R
	}
	ab = base.F64_sub(e, base.F64_mul(e, base.F64_add(aJ, aK)))
	goto i
Q:
	h = base.F64_abs(g)
	if 1072889855 < u(k) {
		goto S
	}
	if 1072037887 < u(k) {
		goto T
	}
	e = base.F64_div(base.F64_add(base.F64_add(h, h), d(-1)), base.F64_add(h, d(2)))
	w = 0
	goto d
S:
	if 1073971199 < u(k) {
		goto U
	}
	e = base.F64_div(base.F64_add(h, d(-1.5)), base.F64_add(base.F64_mul(h, d(1.5)), d(1)))
	w = 2
	goto d
T:
	e = base.F64_div(base.F64_add(h, d(-1)), base.F64_add(h, d(1)))
	w = 1
	goto d
U:
	e = base.F64_div(d(-1), h)
	w = 3
	goto d
R:
	an = w << 3
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 9826080, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 9826112, 8)))
	aL = base.F64_sub(bP, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(aJ, aK)), bQ), e))
	if as < 0 {
		goto V
	}
	aM = aL
W:
	aa = aM
	goto e
V:
	aM = base.F64_neg(aL)
	goto W
w:
	ap = l1
	goto x
y:
	aq = b + 32
	goto z
B:
	if !(u(U) < 2146435072) {
		y = base.F64_sub(o, o)
		goto f
	}
	bd = Fn11984(m, o, x)
	a = m.M
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	bX = Fn11988(m, bV, bW, bd&1)
	a = m.M
	y = bX
	goto f
}
func Fn30886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a7
	f = l2 + 64
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 56
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn30960(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn30920(m, l5)
	a = m.M
	aC = Fn29558(m, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn30921(m, l5)
	a = m.M
	c = Fn29558(m, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn30921(m, l5)
	a = m.M
	aJ = Fn30920(m, l5)
	a = m.M
	aK = Fn29558(m, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn30920(m, l5)
	a = m.M
	aO = Fn29558(m, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn30921(m, l5)
	a = m.M
	e = Fn29558(m, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = T
	*I(p.Add(a, v(u(l2))+40)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 80
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn30920(m, l5)
	a = m.M
	aZ = Fn29558(m, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+28)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+40)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = y
	*I(p.Add(a, v(u(l2))+40)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+104)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+28)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn30921(m, l5)
	a = m.M
	a3 = Fn30920(m, l5)
	a = m.M
	an = Fn29558(m, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ao
	*I(p.Add(a, v(u(l2))+40)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = D
	*I(p.Add(a, v(u(l2))+40)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+40)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+40)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn32935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = a7
	f = l2 + 64
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 56
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn32994(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn32970(m, l5)
	a = m.M
	aC = Fn30039(m, l5, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn32971(m, l5)
	a = m.M
	c = Fn30039(m, l5, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn32971(m, l5)
	a = m.M
	aJ = Fn32970(m, l5)
	a = m.M
	aK = Fn30039(m, l5, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn32970(m, l5)
	a = m.M
	aO = Fn30039(m, l5, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn32971(m, l5)
	a = m.M
	e = Fn30039(m, l5, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = T
	*I(p.Add(a, v(u(l2))+40)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 80
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+16))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn32970(m, l5)
	a = m.M
	aZ = Fn30039(m, l5, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+28)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+40)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = y
	*I(p.Add(a, v(u(l2))+40)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+104)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+28)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn32971(m, l5)
	a = m.M
	a3 = Fn32970(m, l5)
	a = m.M
	an = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ao
	*I(p.Add(a, v(u(l2))+40)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = D
	*I(p.Add(a, v(u(l2))+40)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+40)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+40)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn35409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a7
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 40
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn29563(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn35440(m, l5)
	a = m.M
	aC = Fn29558(m, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn35441(m, l5)
	a = m.M
	c = Fn29558(m, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn35441(m, l5)
	a = m.M
	aJ = Fn35440(m, l5)
	a = m.M
	aK = Fn29558(m, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn35440(m, l5)
	a = m.M
	aO = Fn29558(m, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn35441(m, l5)
	a = m.M
	e = Fn29558(m, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = T
	*I(p.Add(a, v(u(l2))+32)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 64
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn35440(m, l5)
	a = m.M
	aZ = Fn29558(m, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+32)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn35441(m, l5)
	a = m.M
	a3 = Fn35440(m, l5)
	a = m.M
	an = Fn29558(m, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	*I(p.Add(a, v(u(l2))+32)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = D
	*I(p.Add(a, v(u(l2))+32)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+32)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+32)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn35803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a7
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 40
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn30044(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn35833(m, l5)
	a = m.M
	aC = Fn30039(m, l5, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn35834(m, l5)
	a = m.M
	c = Fn30039(m, l5, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn35834(m, l5)
	a = m.M
	aJ = Fn35833(m, l5)
	a = m.M
	aK = Fn30039(m, l5, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn35833(m, l5)
	a = m.M
	aO = Fn30039(m, l5, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn35834(m, l5)
	a = m.M
	e = Fn30039(m, l5, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = T
	*I(p.Add(a, v(u(l2))+32)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 64
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+16))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn35833(m, l5)
	a = m.M
	aZ = Fn30039(m, l5, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+32)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn35834(m, l5)
	a = m.M
	a3 = Fn35833(m, l5)
	a = m.M
	an = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	*I(p.Add(a, v(u(l2))+32)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = D
	*I(p.Add(a, v(u(l2))+32)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+32)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+32)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn38095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a7
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 40
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn29563(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn35440(m, l5)
	a = m.M
	aC = Fn29558(m, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn35441(m, l5)
	a = m.M
	c = Fn29558(m, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn35441(m, l5)
	a = m.M
	aJ = Fn35440(m, l5)
	a = m.M
	aK = Fn29558(m, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn35440(m, l5)
	a = m.M
	aO = Fn29558(m, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn35441(m, l5)
	a = m.M
	e = Fn29558(m, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = T
	*I(p.Add(a, v(u(l2))+32)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 64
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn35440(m, l5)
	a = m.M
	aZ = Fn29558(m, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+32)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn35441(m, l5)
	a = m.M
	a3 = Fn35440(m, l5)
	a = m.M
	an = Fn29558(m, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	*I(p.Add(a, v(u(l2))+32)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = D
	*I(p.Add(a, v(u(l2))+32)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+32)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+32)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn38248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, s, w, aF, R, S, aG, aH, T, k, l, B, aI, t, U, V i
	var aJ, aK, W, X, aL, aM, Y, Z, aN, aO, n, o, q, C, aP, h i
	var aa, ab, aQ, aR, ac, ad, aS, aT, ae, af, aU, aV, ag, ah, aW, aX i
	var b, d, aY, e, x, ai, aZ, a0, aj, a1, a2, ak, al, a3, a4, am i
	var a5, a6, an, ao, a7, a8, ap, j, H, D, J, K, L, E, N, A i
	var aq, a9, ar, ba, O, F, P, G, as, at, bb, au, y, av, Q, aw i
	var c, f, bc, g, z, ax, bd, be, ay, bf, bg, az, aA, bh, bi, aB i
	var bj, bk, aC, aD, bl, bm, r i
	aE = m.G0
	s = aE - 224
	m.G0 = s
	w = 1
	aF = base.I32_div_s(l1-l0, i(168))
	switch aF {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	b = l0 + 168
	d = l0 + 336
	aY = m.G0
	e = aY - 176
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < ai {
		goto g
	}
	if x != ai {
		goto p
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aZ < a0 {
		goto g
	}
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if aj < x {
		goto q
	}
	if aj != x {
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a2 <= a1 {
		goto b
	}
q:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	ak = *I(p.Add(a, v(u(b))+104))
	al = *I(p.Add(a, v(u(l0))+104))
	if ak < al {
		goto r
	}
	if ak != al {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a4 <= a3 {
		goto b
	}
r:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
b:
	m.G0 = e + 176
	ap = 0
	H = l0 + 504
	J = d
	L = ap
	N = ap
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if aq <= A {
		goto t
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = a9
u:
	base.MemoryCopy(m, s+56, j, i(104))
	base.MemoryCopy(m, s, j+112, i(56))
	F = K
	P = D
v:
	G = l0 + F
	as = G + 336
	base.MemoryCopy(m, G+504, as, i(164))
	if F != -336 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(52))
	av = E + 1
	if av != 8 {
		Q = av
		goto f
	}
	r = base.B2i32(j+168 == l1)
a:
	m.G0 = s + 224
	return r
m:
	c = l0 + 168
	f = l1 + -168
	bc = m.G0
	g = bc - 176
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < ax {
		goto i
	}
	if z != ax {
		goto x
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bd < be {
		goto i
	}
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay < z {
		goto y
	}
	if ay != z {
		goto c
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bg <= bf {
		goto c
	}
y:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	az = *I(p.Add(a, v(u(c))+104))
	aA = *I(p.Add(a, v(u(l0))+104))
	if az < aA {
		goto z
	}
	if az != aA {
		goto c
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bi <= bh {
		goto c
	}
z:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
c:
	m.G0 = g + 176
	r = w
	goto a
o:
	n = l0 + 168
	o = l0 + 336
	q = l0 + 504
	C = l1 + -168
	aP = m.G0
	h = aP - 176
	m.G0 = h
	Fn38244(m, l0, n, o, q)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if aa < ab {
		goto A
	}
	if aa != ab {
		goto d
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aR <= aQ {
		goto d
	}
A:
	base.MemoryCopy(m, h+8, q, i(168))
	base.MemoryCopy(m, q, C, i(164))
	base.MemoryCopy(m, C, h+8, i(164))
	ac = *I(p.Add(a, v(u(q))+104))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ac < ad {
		goto B
	}
	if ac != ad {
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aT <= aS {
		goto d
	}
B:
	base.MemoryCopy(m, h+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, h+8, i(164))
	ae = *I(p.Add(a, v(u(o))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ae < af {
		goto C
	}
	if ae != af {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aV <= aU {
		goto d
	}
C:
	base.MemoryCopy(m, h+8, n, i(168))
	base.MemoryCopy(m, n, o, i(164))
	base.MemoryCopy(m, o, h+8, i(164))
	ag = *I(p.Add(a, v(u(n))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag < ah {
		goto D
	}
	if ag != ah {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aX <= aW {
		goto d
	}
D:
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, n, i(164))
	base.MemoryCopy(m, n, h+8, i(164))
d:
	m.G0 = h + 176
	r = w
	goto a
n:
	k = l0 + 168
	l = l0 + 336
	B = l1 + -168
	aI = m.G0
	t = aI - 176
	m.G0 = t
	Fn38246(m, l0, k, l)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if U < V {
		goto E
	}
	if U != V {
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aK <= aJ {
		goto e
	}
E:
	base.MemoryCopy(m, t+8, l, i(168))
	base.MemoryCopy(m, l, B, i(164))
	base.MemoryCopy(m, B, t+8, i(164))
	W = *I(p.Add(a, v(u(l))+104))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if W < X {
		goto F
	}
	if W != X {
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aM <= aL {
		goto e
	}
F:
	base.MemoryCopy(m, t+8, k, i(168))
	base.MemoryCopy(m, k, l, i(164))
	base.MemoryCopy(m, l, t+8, i(164))
	Y = *I(p.Add(a, v(u(k))+104))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Y < Z {
		goto G
	}
	if Y != Z {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aO <= aN {
		goto e
	}
G:
	base.MemoryCopy(m, t+8, l0, i(168))
	base.MemoryCopy(m, l0, k, i(164))
	base.MemoryCopy(m, k, t+8, i(164))
e:
	m.G0 = t + 176
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH <= aG {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+56, l0, i(168))
	T = l1 + -168
	base.MemoryCopy(m, l0, T, i(164))
	base.MemoryCopy(m, T, s+56, i(164))
	r = w
	goto a
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto I
	}
	if am != x {
		goto j
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a6 <= a5 {
		goto j
	}
I:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
j:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
	an = *I(p.Add(a, v(u(d))+104))
	ao = *I(p.Add(a, v(u(b))+104))
	if an < ao {
		goto J
	}
	if an != ao {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a8 <= a7 {
		goto b
	}
J:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
f:
	aw = 168
	H = j + aw
	J = j
	L = K + aw
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != aq {
		Q = E
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if ba <= ar {
		Q = E
		goto f
	}
	O = ar
	goto u
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G+272)), 0, 4)))
	if A < at {
		goto K
	}
	if A != at {
		y = as
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(G+276)), 0, 4)))
	if !(O < bb) {
		y = P
		goto h
	}
K:
	au = -168
	F = F + au
	P = P + au
	goto v
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aB < z {
		goto L
	}
	if aB != z {
		goto k
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bk <= bj {
		goto k
	}
L:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
k:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
	aC = *I(p.Add(a, v(u(f))+104))
	aD = *I(p.Add(a, v(u(c))+104))
	if aC < aD {
		goto M
	}
	if aC != aD {
		goto c
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bm <= bl {
		goto c
	}
M:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
}
func Fn38403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a7
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 40
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn30044(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn35833(m, l5)
	a = m.M
	aC = Fn30039(m, l5, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn35834(m, l5)
	a = m.M
	c = Fn30039(m, l5, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn35834(m, l5)
	a = m.M
	aJ = Fn35833(m, l5)
	a = m.M
	aK = Fn30039(m, l5, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn35833(m, l5)
	a = m.M
	aO = Fn30039(m, l5, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn35834(m, l5)
	a = m.M
	e = Fn30039(m, l5, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = T
	*I(p.Add(a, v(u(l2))+32)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 64
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+16))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn35833(m, l5)
	a = m.M
	aZ = Fn30039(m, l5, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+32)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn35834(m, l5)
	a = m.M
	a3 = Fn35833(m, l5)
	a = m.M
	an = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	*I(p.Add(a, v(u(l2))+32)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = D
	*I(p.Add(a, v(u(l2))+32)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+32)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+32)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn38561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, s, w, aF, R, S, aG, aH, T, k, l, B, aI, t, U, V i
	var aJ, aK, W, X, aL, aM, Y, Z, aN, aO, n, o, q, C, aP, h i
	var aa, ab, aQ, aR, ac, ad, aS, aT, ae, af, aU, aV, ag, ah, aW, aX i
	var b, d, aY, e, x, ai, aZ, a0, aj, a1, a2, ak, al, a3, a4, am i
	var a5, a6, an, ao, a7, a8, ap, j, H, D, J, K, L, E, N, A i
	var aq, a9, ar, ba, O, F, P, G, as, at, bb, au, y, av, Q, aw i
	var c, f, bc, g, z, ax, bd, be, ay, bf, bg, az, aA, bh, bi, aB i
	var bj, bk, aC, aD, bl, bm, r i
	aE = m.G0
	s = aE - 224
	m.G0 = s
	w = 1
	aF = base.I32_div_s(l1-l0, i(168))
	switch aF {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	b = l0 + 168
	d = l0 + 336
	aY = m.G0
	e = aY - 176
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < ai {
		goto g
	}
	if x != ai {
		goto p
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aZ < a0 {
		goto g
	}
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if aj < x {
		goto q
	}
	if aj != x {
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a2 <= a1 {
		goto b
	}
q:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	ak = *I(p.Add(a, v(u(b))+104))
	al = *I(p.Add(a, v(u(l0))+104))
	if ak < al {
		goto r
	}
	if ak != al {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a4 <= a3 {
		goto b
	}
r:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
b:
	m.G0 = e + 176
	ap = 0
	H = l0 + 504
	J = d
	L = ap
	N = ap
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if aq <= A {
		goto t
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = a9
u:
	base.MemoryCopy(m, s+56, j, i(104))
	base.MemoryCopy(m, s, j+112, i(56))
	F = K
	P = D
v:
	G = l0 + F
	as = G + 336
	base.MemoryCopy(m, G+504, as, i(164))
	if F != -336 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(52))
	av = E + 1
	if av != 8 {
		Q = av
		goto f
	}
	r = base.B2i32(j+168 == l1)
a:
	m.G0 = s + 224
	return r
m:
	c = l0 + 168
	f = l1 + -168
	bc = m.G0
	g = bc - 176
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < ax {
		goto i
	}
	if z != ax {
		goto x
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bd < be {
		goto i
	}
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if ay < z {
		goto y
	}
	if ay != z {
		goto c
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bg <= bf {
		goto c
	}
y:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	az = *I(p.Add(a, v(u(c))+104))
	aA = *I(p.Add(a, v(u(l0))+104))
	if az < aA {
		goto z
	}
	if az != aA {
		goto c
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bi <= bh {
		goto c
	}
z:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
c:
	m.G0 = g + 176
	r = w
	goto a
o:
	n = l0 + 168
	o = l0 + 336
	q = l0 + 504
	C = l1 + -168
	aP = m.G0
	h = aP - 176
	m.G0 = h
	Fn38557(m, l0, n, o, q)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if aa < ab {
		goto A
	}
	if aa != ab {
		goto d
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aR <= aQ {
		goto d
	}
A:
	base.MemoryCopy(m, h+8, q, i(168))
	base.MemoryCopy(m, q, C, i(164))
	base.MemoryCopy(m, C, h+8, i(164))
	ac = *I(p.Add(a, v(u(q))+104))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ac < ad {
		goto B
	}
	if ac != ad {
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aT <= aS {
		goto d
	}
B:
	base.MemoryCopy(m, h+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, h+8, i(164))
	ae = *I(p.Add(a, v(u(o))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ae < af {
		goto C
	}
	if ae != af {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aV <= aU {
		goto d
	}
C:
	base.MemoryCopy(m, h+8, n, i(168))
	base.MemoryCopy(m, n, o, i(164))
	base.MemoryCopy(m, o, h+8, i(164))
	ag = *I(p.Add(a, v(u(n))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ag < ah {
		goto D
	}
	if ag != ah {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aX <= aW {
		goto d
	}
D:
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, n, i(164))
	base.MemoryCopy(m, n, h+8, i(164))
d:
	m.G0 = h + 176
	r = w
	goto a
n:
	k = l0 + 168
	l = l0 + 336
	B = l1 + -168
	aI = m.G0
	t = aI - 176
	m.G0 = t
	Fn38559(m, l0, k, l)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if U < V {
		goto E
	}
	if U != V {
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aK <= aJ {
		goto e
	}
E:
	base.MemoryCopy(m, t+8, l, i(168))
	base.MemoryCopy(m, l, B, i(164))
	base.MemoryCopy(m, B, t+8, i(164))
	W = *I(p.Add(a, v(u(l))+104))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if W < X {
		goto F
	}
	if W != X {
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aM <= aL {
		goto e
	}
F:
	base.MemoryCopy(m, t+8, k, i(168))
	base.MemoryCopy(m, k, l, i(164))
	base.MemoryCopy(m, l, t+8, i(164))
	Y = *I(p.Add(a, v(u(k))+104))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Y < Z {
		goto G
	}
	if Y != Z {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aO <= aN {
		goto e
	}
G:
	base.MemoryCopy(m, t+8, l0, i(168))
	base.MemoryCopy(m, l0, k, i(164))
	base.MemoryCopy(m, k, t+8, i(164))
e:
	m.G0 = t + 176
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-60)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH <= aG {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+56, l0, i(168))
	T = l1 + -168
	base.MemoryCopy(m, l0, T, i(164))
	base.MemoryCopy(m, T, s+56, i(164))
	r = w
	goto a
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto I
	}
	if am != x {
		goto j
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a6 <= a5 {
		goto j
	}
I:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
j:
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, e+8, i(164))
	an = *I(p.Add(a, v(u(d))+104))
	ao = *I(p.Add(a, v(u(b))+104))
	if an < ao {
		goto J
	}
	if an != ao {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a8 <= a7 {
		goto b
	}
J:
	base.MemoryCopy(m, e+8, b, i(168))
	base.MemoryCopy(m, b, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	goto b
f:
	aw = 168
	H = j + aw
	J = j
	L = K + aw
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != aq {
		Q = E
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if ba <= ar {
		Q = E
		goto f
	}
	O = ar
	goto u
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G+272)), 0, 4)))
	if A < at {
		goto K
	}
	if A != at {
		y = as
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(G+276)), 0, 4)))
	if !(O < bb) {
		y = P
		goto h
	}
K:
	au = -168
	F = F + au
	P = P + au
	goto v
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aB < z {
		goto L
	}
	if aB != z {
		goto k
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bk <= bj {
		goto k
	}
L:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
k:
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, g+8, i(164))
	aC = *I(p.Add(a, v(u(f))+104))
	aD = *I(p.Add(a, v(u(c))+104))
	if aC < aD {
		goto M
	}
	if aC != aD {
		goto c
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bm <= bl {
		goto c
	}
M:
	base.MemoryCopy(m, g+8, c, i(168))
	base.MemoryCopy(m, c, f, i(164))
	base.MemoryCopy(m, f, g+8, i(164))
	goto c
}
func Fn38690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a7
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 40
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn29563(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn35440(m, l5)
	a = m.M
	aC = Fn29558(m, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn35441(m, l5)
	a = m.M
	c = Fn29558(m, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn35441(m, l5)
	a = m.M
	aJ = Fn35440(m, l5)
	a = m.M
	aK = Fn29558(m, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn35440(m, l5)
	a = m.M
	aO = Fn29558(m, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn35441(m, l5)
	a = m.M
	e = Fn29558(m, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = T
	*I(p.Add(a, v(u(l2))+32)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 64
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn35440(m, l5)
	a = m.M
	aZ = Fn29558(m, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+32)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn35441(m, l5)
	a = m.M
	a3 = Fn35440(m, l5)
	a = m.M
	an = Fn29558(m, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	*I(p.Add(a, v(u(l2))+32)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = D
	*I(p.Add(a, v(u(l2))+32)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+32)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+32)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn38838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, s, w, aJ, R, S, aK, aL, T, U, k, l, B, aM, t, V i
	var W, aN, aO, X, Y, aP, aQ, Z, aa, aR, aS, ab, n, o, q, C i
	var aT, h, ac, ad, aU, aV, ae, af, aW, aX, ag, ah, aY, aZ, ai, aj i
	var a0, a1, ak, b, d, a2, e, x, al, a3, a4, am, a5, a6, an, ao i
	var a7, a8, ap, a9, ba, aq, ar, bb, bc, as, j, H, D, J, K, L i
	var E, N, A, at, bd, au, be, O, F, P, G, av, aw, bf, ax, y i
	var ay, Q, az, aA, c, f, bg, g, z, aB, bh, bi, aC, bj, bk, aD i
	var aE, bl, bm, aF, bn, bo, aG, aH, bp, bq, r i
	aI = m.G0
	s = aI - 208
	m.G0 = s
	w = 1
	aJ = base.I32_div_s(l1-l0, i(160))
	switch aJ {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	ak = 160
	b = l0 + ak
	d = l0 + 320
	a2 = m.G0
	e = a2 - ak
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < al {
		goto g
	}
	if x != al {
		goto p
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a3 < a4 {
		goto g
	}
p:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto q
	}
	if am != x {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a6 <= a5 {
		goto b
	}
q:
	base.MemoryCopy(m, e, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, e, i(160))
	an = *I(p.Add(a, v(u(b))+104))
	ao = *I(p.Add(a, v(u(l0))+104))
	if an < ao {
		goto r
	}
	if an != ao {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a8 <= a7 {
		goto b
	}
r:
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, b, i(160))
	base.MemoryCopy(m, b, e, i(160))
b:
	m.G0 = e + 160
	as = 0
	H = l0 + 480
	J = d
	L = as
	N = as
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if at <= A {
		goto t
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = bd
u:
	base.MemoryCopy(m, s+48, j, i(104))
	base.MemoryCopy(m, s, j+112, i(48))
	F = K
	P = D
v:
	G = l0 + F
	av = G + 320
	base.MemoryCopy(m, G+480, av, i(160))
	if F != -320 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+48, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(48))
	ay = E + 1
	if ay != 8 {
		Q = ay
		goto f
	}
	r = base.B2i32(j+160 == l1)
a:
	m.G0 = s + 208
	return r
m:
	aA = 160
	c = l0 + aA
	f = l1 + -160
	bg = m.G0
	g = bg - aA
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < aB {
		goto i
	}
	if z != aB {
		goto x
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bh < bi {
		goto i
	}
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aC < z {
		goto y
	}
	if aC != z {
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bk <= bj {
		goto c
	}
y:
	base.MemoryCopy(m, g, c, i(160))
	base.MemoryCopy(m, c, f, i(160))
	base.MemoryCopy(m, f, g, i(160))
	aD = *I(p.Add(a, v(u(c))+104))
	aE = *I(p.Add(a, v(u(l0))+104))
	if aD < aE {
		goto z
	}
	if aD != aE {
		goto c
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bm <= bl {
		goto c
	}
z:
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, g, i(160))
c:
	m.G0 = g + 160
	r = w
	goto a
o:
	ab = 160
	n = l0 + ab
	o = l0 + 320
	q = l0 + 480
	C = l1 + -160
	aT = m.G0
	h = aT - ab
	m.G0 = h
	Fn38834(m, l0, n, o, q)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if ac < ad {
		goto A
	}
	if ac != ad {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aV <= aU {
		goto d
	}
A:
	base.MemoryCopy(m, h, q, i(160))
	base.MemoryCopy(m, q, C, i(160))
	base.MemoryCopy(m, C, h, i(160))
	ae = *I(p.Add(a, v(u(q))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ae < af {
		goto B
	}
	if ae != af {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aX <= aW {
		goto d
	}
B:
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, q, i(160))
	base.MemoryCopy(m, q, h, i(160))
	ag = *I(p.Add(a, v(u(o))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ag < ah {
		goto C
	}
	if ag != ah {
		goto d
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aZ <= aY {
		goto d
	}
C:
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	ai = *I(p.Add(a, v(u(n))+104))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ai < aj {
		goto D
	}
	if ai != aj {
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a1 <= a0 {
		goto d
	}
D:
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
d:
	m.G0 = h + 160
	r = w
	goto a
n:
	U = 160
	k = l0 + U
	l = l0 + 320
	B = l1 + -160
	aM = m.G0
	t = aM - U
	m.G0 = t
	Fn38836(m, l0, k, l)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if V < W {
		goto E
	}
	if V != W {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aO <= aN {
		goto e
	}
E:
	base.MemoryCopy(m, t, l, i(160))
	base.MemoryCopy(m, l, B, i(160))
	base.MemoryCopy(m, B, t, i(160))
	X = *I(p.Add(a, v(u(l))+104))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if X < Y {
		goto F
	}
	if X != Y {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aQ <= aP {
		goto e
	}
F:
	base.MemoryCopy(m, t, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	base.MemoryCopy(m, l, t, i(160))
	Z = *I(p.Add(a, v(u(k))+104))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Z < aa {
		goto G
	}
	if Z != aa {
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aS <= aR {
		goto e
	}
G:
	base.MemoryCopy(m, t, l0, i(160))
	base.MemoryCopy(m, l0, k, i(160))
	base.MemoryCopy(m, k, t, i(160))
e:
	m.G0 = t + 160
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-56)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-52)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aL <= aK {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+48, l0, i(160))
	T = l1 + -160
	base.MemoryCopy(m, l0, T, i(160))
	base.MemoryCopy(m, T, s+48, i(160))
	r = w
	goto a
g:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if ap < x {
		goto I
	}
	if ap != x {
		goto j
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if ba <= a9 {
		goto j
	}
I:
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, d, i(160))
	base.MemoryCopy(m, d, e, i(160))
	goto b
j:
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, b, i(160))
	base.MemoryCopy(m, b, e, i(160))
	aq = *I(p.Add(a, v(u(d))+104))
	ar = *I(p.Add(a, v(u(b))+104))
	if aq < ar {
		goto J
	}
	if aq != ar {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if bc <= bb {
		goto b
	}
J:
	base.MemoryCopy(m, e, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, e, i(160))
	goto b
f:
	az = 160
	H = j + az
	J = j
	L = K + az
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != at {
		Q = E
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if be <= au {
		Q = E
		goto f
	}
	O = au
	goto u
w:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G+264)), 0, 4)))
	if A < aw {
		goto K
	}
	if A != aw {
		y = av
		goto h
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G+268)), 0, 4)))
	if !(O < bf) {
		y = P
		goto h
	}
K:
	ax = -160
	F = F + ax
	P = P + ax
	goto v
i:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aF < z {
		goto L
	}
	if aF != z {
		goto k
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bo <= bn {
		goto k
	}
L:
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, f, i(160))
	base.MemoryCopy(m, f, g, i(160))
	goto c
k:
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, g, i(160))
	aG = *I(p.Add(a, v(u(f))+104))
	aH = *I(p.Add(a, v(u(c))+104))
	if aG < aH {
		goto M
	}
	if aG != aH {
		goto c
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bq <= bp {
		goto c
	}
M:
	base.MemoryCopy(m, g, c, i(160))
	base.MemoryCopy(m, c, f, i(160))
	base.MemoryCopy(m, f, g, i(160))
	goto c
}
func Fn38933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aw, d, f, l, ax, E, F, G, H, K, x, L, N, n, ay, O i
	var az, aA, aB, aC, g, h, P, aD, aE, aF, c, Q, aG, aH, aI, aJ i
	var aK, R, aL, aM, aN, aO, r, s, S, aP, aQ, aR, e, k, T, U i
	var V, W, X, t, aS, Y, Z, aa, ab, o, aT, ac, ad, ae, y, aU i
	var af, ag, z, ah, ai, aj, aV, ak, aW, aX, aY, aZ, A, al, am, C i
	var D, a0, a1, a2, a3, an, ao, q, a4, ap, aq, w, a5, ar, as, at i
	var au i
	var a6, a7, av, a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _ = ay, aS, aT, a4, a5
	aw = m.G0
	d = aw - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 3
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = a7
	f = l2 + 56
	l = 0
h:
	if l == 8 {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+l)), 0, 4)))
	switch ax + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l != 0 {
		goto l
	}
	K = 40
m:
	x = l3 + K
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = be
	L = 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(x+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 8))) = bf
	N = 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(x+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 8))) = bg
b:
	f = f + 64
	l = l + 4
	goto h
n:
	n = Fn30044(m, l0)
	a = m.M
	ay = base.B2i32(n == 2)
	if n == 2 {
		g = 0
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aB = Fn35833(m, l5)
	a = m.M
	aC = Fn30039(m, l5, az, aA, aB)
	a = m.M
	g = aC
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aF = Fn35834(m, l5)
	a = m.M
	c = Fn30039(m, l5, aD, aE, aF)
	a = m.M
	if h*c == -1 {
		goto p
	}
	Q = 0
	if n == 2 {
		r = Q
		s = Q
		goto q
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn35834(m, l5)
	a = m.M
	aJ = Fn35833(m, l5)
	a = m.M
	aK = Fn30039(m, l5, aH, aI, aJ)
	a = m.M
	R = *I(p.Add(a, v(u(l5))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aN = Fn35833(m, l5)
	a = m.M
	aO = Fn30039(m, l5, aL, aM, aN)
	a = m.M
	r = aO
	s = aK
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	aR = Fn35834(m, l5)
	a = m.M
	e = Fn30039(m, l5, aP, aQ, aR)
	a = m.M
	k = base.B2i32(c == 0) & base.B2i32(e*h != 1)
	if r == h {
		goto c
	}
	if r == c {
		goto c
	}
	if c|h != 0 {
		goto d
	}
	if r == -1 {
		goto d
	}
c:
	if base.B2i32(s != 0)|k != 0 {
		goto r
	}
	T = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = T
	*I(p.Add(a, v(u(l2))+32)) = T
	return
i:
	m.G0 = d + 32
	goto n
j:
	G = 8
	at = 16
	H = d + at
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Fn29578(m, d+G)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+at)), 0, 8))) = bb
	bc = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 8))) = bc
	bd = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	goto b
k:
	E = 8
	au = 16
	F = d + au
	av = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = av
	Fn29578(m, d+E)
	a = m.M
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = a9
	ba = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ba
	goto b
l:
	K = 64
	goto m
a:
	return
p:
	if n == 2 {
		A = 0
		goto s
	}
	ak = *I(p.Add(a, v(u(l5))+16))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	aY = Fn35833(m, l5)
	a = m.M
	aZ = Fn30039(m, l5, aW, aX, aY)
	a = m.M
	A = aZ
s:
	if A != h {
		goto e
	}
	if g != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	al = 1
	if c == al {
		goto u
	}
	am = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = am
	return
d:
	af = 1
	if e == af {
		goto w
	}
	ag = af
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = ag
	z = 1
	if c == z {
		goto y
	}
	ah = 2
z:
	if h == 1 {
		goto A
	}
	ai = ah
B:
	if k != 0 {
		goto C
	}
	aj = ai
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aj
	if k != 0 {
		goto a
	}
	aV = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aV)
	return
r:
	if g != 0 {
		goto E
	}
	U = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = U
	V = 1
	if e == V {
		goto F
	}
	W = V
G:
	if k != 0 {
		goto H
	}
	X = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = X
	return
E:
	if g != s {
		goto f
	}
	if e*g == -1 {
		goto f
	}
	t = 1
	aS = base.B2i32(e == t)
	if e == t {
		goto J
	}
	Y = 2
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = Y
	if e == t {
		goto L
	}
	Z = 1
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
F:
	W = 2
	goto G
H:
	X = U
	goto I
f:
	ab = 0 - e
	if s != ab {
		goto P
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(o)
	aT = base.B2i32(e == o)
	if e == o {
		goto Q
	}
	ac = 2
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ac
	if e == o {
		goto S
	}
	ad = 1
T:
	*I(p.Add(a, v(u(l2))+32)) = ad
	return
J:
	Y = t
	goto K
L:
	Z = 2
	goto M
N:
	aa = 3
	goto O
P:
	if g != ab {
		goto a
	}
	ae = 1
	if e == ae {
		goto U
	}
	y = ae
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	if k == 0 {
		goto W
	}
	*I(p.Add(a, v(u(l2))+96)) = 3
	return
Q:
	ac = o
	goto R
S:
	ad = 2
	goto T
U:
	y = 2
	goto V
W:
	aU = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aU)
	return
w:
	ag = 2
	goto x
y:
	ah = z
	goto z
A:
	ai = z
	goto B
C:
	aj = 3
	goto D
e:
	if A != c {
		goto g
	}
	if n == 2 {
		goto X
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = Fn35834(m, l5)
	a = m.M
	a3 = Fn35833(m, l5)
	a = m.M
	an = Fn30039(m, l5, a1, a2, a3)
	a = m.M
	if an != 0 {
		goto Y
	}
X:
	ao = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ao
	*I(p.Add(a, v(u(l2))+32)) = ao
	return
t:
	if g != c {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(C)
	if c == C {
		goto Z
	}
	D = 2
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = D
	*I(p.Add(a, v(u(l2))+32)) = D
	return
u:
	am = al
	goto v
Z:
	D = C
	goto aa
g:
	w = 1
	a5 = base.B2i32(c == w)
	if c == w {
		goto ab
	}
	ar = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ar
	if c == w {
		goto ad
	}
	as = 1
ae:
	*I(p.Add(a, v(u(l2))+32)) = as
	goto a
Y:
	if an != c {
		goto g
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(q)
	a4 = base.B2i32(c == q)
	if c == q {
		goto af
	}
	ap = q
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = ap
	if c == q {
		goto ah
	}
	aq = 2
ai:
	*I(p.Add(a, v(u(l2))+32)) = aq
	return
af:
	ap = 2
	goto ag
ah:
	aq = 1
	goto ai
ab:
	ar = w
	goto ac
ad:
	as = 2
	goto ae
}
func Fn39088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, s, w, aJ, R, S, aK, aL, T, U, k, l, B, aM, t, V i
	var W, aN, aO, X, Y, aP, aQ, Z, aa, aR, aS, ab, n, o, q, C i
	var aT, h, ac, ad, aU, aV, ae, af, aW, aX, ag, ah, aY, aZ, ai, aj i
	var a0, a1, ak, b, d, a2, e, x, al, a3, a4, am, a5, a6, an, ao i
	var a7, a8, ap, a9, ba, aq, ar, bb, bc, as, j, H, D, J, K, L i
	var E, N, A, at, bd, au, be, O, F, P, G, av, aw, bf, ax, y i
	var ay, Q, az, aA, c, f, bg, g, z, aB, bh, bi, aC, bj, bk, aD i
	var aE, bl, bm, aF, bn, bo, aG, aH, bp, bq, r i
	aI = m.G0
	s = aI - 208
	m.G0 = s
	w = 1
	aJ = base.I32_div_s(l1-l0, i(160))
	switch aJ {
	case 0, 1:
		r = w
		goto a
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
	ak = 160
	b = l0 + ak
	d = l0 + 320
	a2 = m.G0
	e = a2 - ak
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if x < al {
		goto g
	}
	if x != al {
		goto p
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a3 < a4 {
		goto g
	}
p:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if am < x {
		goto q
	}
	if am != x {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if a6 <= a5 {
		goto b
	}
q:
	base.MemoryCopy(m, e, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, e, i(160))
	an = *I(p.Add(a, v(u(b))+104))
	ao = *I(p.Add(a, v(u(l0))+104))
	if an < ao {
		goto r
	}
	if an != ao {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a8 <= a7 {
		goto b
	}
r:
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, b, i(160))
	base.MemoryCopy(m, b, e, i(160))
b:
	m.G0 = e + 160
	as = 0
	H = l0 + 480
	J = d
	L = as
	N = as
	j = H
	D = J
	K = L
	E = N
s:
	if j == l1 {
		r = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 4)))
	if at <= A {
		goto t
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = bd
u:
	base.MemoryCopy(m, s+48, j, i(104))
	base.MemoryCopy(m, s, j+112, i(48))
	F = K
	P = D
v:
	G = l0 + F
	av = G + 320
	base.MemoryCopy(m, G+480, av, i(160))
	if F != -320 {
		goto w
	}
	y = l0
h:
	base.MemoryCopy(m, y, s+48, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4))) = O
	*I(p.Add(a, v(u(y))+104)) = A
	base.MemoryCopy(m, y+112, s, i(48))
	ay = E + 1
	if ay != 8 {
		Q = ay
		goto f
	}
	r = base.B2i32(j+160 == l1)
a:
	m.G0 = s + 208
	return r
m:
	aA = 160
	c = l0 + aA
	f = l1 + -160
	bg = m.G0
	g = bg - aA
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if z < aB {
		goto i
	}
	if z != aB {
		goto x
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bh < bi {
		goto i
	}
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aC < z {
		goto y
	}
	if aC != z {
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bk <= bj {
		goto c
	}
y:
	base.MemoryCopy(m, g, c, i(160))
	base.MemoryCopy(m, c, f, i(160))
	base.MemoryCopy(m, f, g, i(160))
	aD = *I(p.Add(a, v(u(c))+104))
	aE = *I(p.Add(a, v(u(l0))+104))
	if aD < aE {
		goto z
	}
	if aD != aE {
		goto c
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bm <= bl {
		goto c
	}
z:
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, g, i(160))
c:
	m.G0 = g + 160
	r = w
	goto a
o:
	ab = 160
	n = l0 + ab
	o = l0 + 320
	q = l0 + 480
	C = l1 + -160
	aT = m.G0
	h = aT - ab
	m.G0 = h
	Fn39084(m, l0, n, o, q)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if ac < ad {
		goto A
	}
	if ac != ad {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if aV <= aU {
		goto d
	}
A:
	base.MemoryCopy(m, h, q, i(160))
	base.MemoryCopy(m, q, C, i(160))
	base.MemoryCopy(m, C, h, i(160))
	ae = *I(p.Add(a, v(u(q))+104))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	if ae < af {
		goto B
	}
	if ae != af {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	if aX <= aW {
		goto d
	}
B:
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, q, i(160))
	base.MemoryCopy(m, q, h, i(160))
	ag = *I(p.Add(a, v(u(o))+104))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if ag < ah {
		goto C
	}
	if ag != ah {
		goto d
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if aZ <= aY {
		goto d
	}
C:
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	ai = *I(p.Add(a, v(u(n))+104))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ai < aj {
		goto D
	}
	if ai != aj {
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if a1 <= a0 {
		goto d
	}
D:
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
d:
	m.G0 = h + 160
	r = w
	goto a
n:
	U = 160
	k = l0 + U
	l = l0 + 320
	B = l1 + -160
	aM = m.G0
	t = aM - U
	m.G0 = t
	Fn39086(m, l0, k, l)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 104, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if V < W {
		goto E
	}
	if V != W {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aO <= aN {
		goto e
	}
E:
	base.MemoryCopy(m, t, l, i(160))
	base.MemoryCopy(m, l, B, i(160))
	base.MemoryCopy(m, B, t, i(160))
	X = *I(p.Add(a, v(u(l))+104))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if X < Y {
		goto F
	}
	if X != Y {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if aQ <= aP {
		goto e
	}
F:
	base.MemoryCopy(m, t, k, i(160))
	base.MemoryCopy(m, k, l, i(160))
	base.MemoryCopy(m, l, t, i(160))
	Z = *I(p.Add(a, v(u(k))+104))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if Z < aa {
		goto G
	}
	if Z != aa {
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aS <= aR {
		goto e
	}
G:
	base.MemoryCopy(m, t, l0, i(160))
	base.MemoryCopy(m, l0, k, i(160))
	base.MemoryCopy(m, k, t, i(160))
e:
	m.G0 = t + 160
	r = w
	goto a
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-56)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if R < S {
		goto H
	}
	if R != S {
		r = w
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-52)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aL <= aK {
		r = w
		goto a
	}
H:
	base.MemoryCopy(m, s+48, l0, i(160))
	T = l1 + -160
	base.MemoryCopy(m, l0, T, i(160))
	base.MemoryCopy(m, T, s+48, i(160))
	r = w
	goto a
g:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if ap < x {
		goto I
	}
	if ap != x {
		goto j
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if ba <= a9 {
		goto j
	}
I:
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, d, i(160))
	base.MemoryCopy(m, d, e, i(160))
	goto b
j:
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, b, i(160))
	base.MemoryCopy(m, b, e, i(160))
	aq = *I(p.Add(a, v(u(d))+104))
	ar = *I(p.Add(a, v(u(b))+104))
	if aq < ar {
		goto J
	}
	if aq != ar {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if bc <= bb {
		goto b
	}
J:
	base.MemoryCopy(m, e, b, i(160))
	base.MemoryCopy(m, b, d, i(160))
	base.MemoryCopy(m, d, e, i(160))
	goto b
f:
	az = 160
	H = j + az
	J = j
	L = K + az
	N = Q
	j = H
	D = J
	K = L
	E = N
	goto s
t:
	if A != at {
		Q = E
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if be <= au {
		Q = E
		goto f
	}
	O = au
	goto u
w:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G+264)), 0, 4)))
	if A < aw {
		goto K
	}
	if A != aw {
		y = av
		goto h
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(G+268)), 0, 4)))
	if !(O < bf) {
		y = P
		goto h
	}
K:
	ax = -160
	F = F + ax
	P = P + ax
	goto v
i:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aF < z {
		goto L
	}
	if aF != z {
		goto k
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bo <= bn {
		goto k
	}
L:
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, f, i(160))
	base.MemoryCopy(m, f, g, i(160))
	goto c
k:
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, g, i(160))
	aG = *I(p.Add(a, v(u(f))+104))
	aH = *I(p.Add(a, v(u(c))+104))
	if aG < aH {
		goto M
	}
	if aG != aH {
		goto c
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if bq <= bp {
		goto c
	}
M:
	base.MemoryCopy(m, g, c, i(160))
	base.MemoryCopy(m, c, f, i(160))
	base.MemoryCopy(m, f, g, i(160))
	goto c
}
func Fn39801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, E, F, G, H, J, K, L, N, O, P, e, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, f i
	var ah, ai, aj, ak, al, am i
	var an d
	var ao j
	g = m.G0
	b = Fn30655(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	switch l {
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
	case 7:
		goto m
	default:
	}
	f = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
a:
	aj = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	if b == 0 {
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	m.T0[al].(func(*base.Module, i))(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
o:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto p
	}
	C = *I(p.Add(a, v(u(l0))+8))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if base.F64_lt(an, d(0)) == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 3 {
		goto q
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 6 {
		goto d
	}
q:
	O = Fn30678(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
e:
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	m.T0[af].(func(*base.Module, i))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	return c
f:
	Fn39809(m, l1, b, l0+16, l0+28, l0+40, l0+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	Fn39808(m, l1, b, l0+16, l0+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
l:
	Fn39807(m, l1, b, l0+16, l0+32, l0+40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
k:
	Fn39806(m, l1, b, l0+16, l0+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	Fn39805(m, l1, b, l0+16, l0+28, l0+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	Fn39804(m, l1, b, l0+16, l0+32, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	Fn39803(m, l1, b, l0+16, l0+32, l0+40, l0+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn39802(m, l1, b, l0+16, l0+28, l0+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
p:
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 1 {
		goto r
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 64, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn39777(m, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto e
d:
	e = Fn9036(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10889880
	Fn9040(m, e, 10755256, 3542)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
r:
	ac = Fn39778(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto e
	goto c
}
func Fn39824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, E, F, G, H, J, K, L, N, O, P, e, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, f i
	var ah, ai, aj, ak, al, am i
	var an d
	var ao j
	g = m.G0
	b = Fn30655(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	switch l {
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
	case 7:
		goto m
	default:
	}
	f = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
a:
	aj = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	if b == 0 {
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	m.T0[al].(func(*base.Module, i))(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
o:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto p
	}
	C = *I(p.Add(a, v(u(l0))+8))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if base.F64_lt(an, d(0)) == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 3 {
		goto q
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 6 {
		goto d
	}
q:
	O = Fn30678(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
e:
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	m.T0[af].(func(*base.Module, i))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	return c
f:
	Fn39832(m, l1, b, l0+16, l0+28, l0+40, l0+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	Fn39831(m, l1, b, l0+16, l0+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
l:
	Fn39830(m, l1, b, l0+16, l0+32, l0+40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
k:
	Fn39829(m, l1, b, l0+16, l0+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	Fn39828(m, l1, b, l0+16, l0+28, l0+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	Fn39827(m, l1, b, l0+16, l0+32, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	Fn39826(m, l1, b, l0+16, l0+32, l0+40, l0+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn39825(m, l1, b, l0+16, l0+28, l0+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
p:
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 1 {
		goto r
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 64, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn39777(m, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto e
d:
	e = Fn9036(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10889880
	Fn9040(m, e, 10755256, 3542)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
r:
	ac = Fn39778(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto e
	goto c
}
func Fn40504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, ad, c, F, G, o, H, g, ae, af, ag, K, L, N, ah, O i
	var P, f, q, h, r, ai, e, aj, ak, Q, R, S, al, s, k, am i
	var T, an, l, t, w, x, y, z, U, ao, ap, aq, V, W, ar, as i
	var X, Y, at, Z, aa, ab i
	var A, au, av, aw, ax j
	var C, E, ay, az, aA, aB, aC, aD, ac d
	n = 0
	ad = m.G0
	c = ad - 112
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	G = base.I32_wrap_i64(A)
	o = F - G
	H = 24
	g = base.I32_div_u_s(o, H)
	if u(o) < u(H) {
		Z = n
		aa = n
		ab = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = 0
	*J(p.Add(a, v(u(c))+96)) = 0
	if u(o) < 2147483664 {
		goto d
	}
	Fn40532(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = Z
	*I(p.Add(a, u(l0))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ab
	m.G0 = c + 112
	return
c:
	as = *I(p.Add(a, v(u(c))+40))
	X = c + 96
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if Y == 0 {
		goto e
	}
	at = *I(p.Add(a, u(X)))
	Fn9018(m, at, Y*24)
	a = m.M
e:
	Z = w
	aa = g
	ab = as
	goto b
a:
	aq = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = c + 96
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if W == 0 {
		goto f
	}
	ar = *I(p.Add(a, u(V)))
	Fn9018(m, ar, W*24)
	a = m.M
f:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	return
d:
	af = Fn40533(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = g
	K = 0
	*I(p.Add(a, v(u(c))+56)) = K
	*I(p.Add(a, v(u(c))+104)) = g
	*I(p.Add(a, v(u(c))+96)) = af
	*I(p.Add(a, v(u(c))+60)) = c + 96
	L = c + 56
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == K {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Fn9018(m, N, ah*24)
	a = m.M
g:
	O = 0
	*B(p.Add(a, v(u(c))+89)) = b(O)
	if A&4294967296 == 0 {
		goto h
	}
	P = O
i:
	f = G
j:
	if f == F {
		goto k
	}
	*I(p.Add(a, v(u(c))+48)) = f
	q = f + P
	*I(p.Add(a, v(u(c))+52)) = q
	h = c + 56
	r = c + 48
	ai = m.G0
	e = ai - 80
	m.G0 = e
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 33, 1))))
	if aj != 0 {
		goto l
	}
	Fn40539(m, r, h)
	a = m.M
	ak = 1
	*B(p.Add(a, v(u(h))+33)) = b(ak)
m:
	m.G0 = e + 80
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(c))+24)) = A&-4294967296 | base.I64_extend_i32_u(f)
	ac = d(0.5)
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(base.F64_add(aD, aC), ac)
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(base.F64_add(aB, aA), ac)
	al = *I(p.Add(a, v(u(c))+96))
	s = *I(p.Add(a, v(u(c))+100))
	k = al + s*24
	am = *I(p.Add(a, v(u(c))+104))
	if s == am {
		goto n
	}
	au = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = au
	T = 16
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+T)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = aw
	*I(p.Add(a, v(u(c))+100)) = s + 1
o:
	f = f + 24
	goto j
h:
	P = 24
	goto i
k:
	t = 8
	x = 0
	z = 1
	l = t
	w = x
	y = z
p:
	if u(g) <= u(l) {
		goto q
	}
	t = l << 3
	x = w + 1
	z = l
	l = t
	w = x
	y = z
	goto p
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = E
	R = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = R
	*I(p.Add(a, v(u(e))+32)) = R
	*D(p.Add(a, u(e))) = C
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ay
	az = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = C
	*D(p.Add(a, v(u(e))+24)) = E
	*D(p.Add(a, v(u(e))+8)) = E
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = az
	Fn32292(m, e, e+56)
	a = m.M
	Fn29477(m, h, e)
	a = m.M
	goto m
n:
	Fn40536(m, c+108, c+96, k, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto o
q:
	*I(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+52)) = i(u(y) >> 2)
	U = *I(p.Add(a, v(u(c))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = U
	ao = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+4)) = U + ao*24
	Fn40537(m, c+8, c+108, c+4, c+56, g, c+48, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn42494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, az, aA, aB, aC, G, aD, aE, aF, aG, aH i
	var aI, w, aJ, x, S, aK, aL, y, T, aM, aN, z, U, aO, H, aP i
	var aQ, aR, aS, aT, A i
	var aU, c, aa, ab, h, ac, f, ad, r, ae, af, B, ag, V, ah, ai d
	var C, W, l, aV, aW, K, L, aX, aY, aZ, a0, n, E, a1, N, O d
	var a2, a3, a4, a5, o, s, a6, P, Q, a7, a8, a9, ba, q, e, aj d
	var ak, al, k, am, g, an, t, ao, ap, F, aq, X, ar, as, R, at d
	var bb, Y, bc, Z j
	_, _, _, _ = aG, aH, aS, aT
	au = m.G0
	b = au - 32
	m.G0 = b
	av = base.AtomicLoad32_8u(m, i(0), i(18375024))
	if av&1 != 0 {
		goto h
	}
	aw = Fn8947(m, 18375024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375016, 8))) = 4614256656552045848
	Fn8949(m, 18375024)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	az = base.AtomicLoad32_8u(m, i(0), i(18375040))
	if az&1 != 0 {
		goto i
	}
	aA = Fn8947(m, 18375040)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375032, 8))) = 4609753056924675352
	Fn8949(m, 18375040)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_mul(aU, d(0.533402096794177))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	aa = base.F64_abs(c)
	if base.F64_gt(aa, d(1)) == 0 {
		goto m
	}
	if base.F64_gt(aa, d(1.000001)) == 0 {
		goto n
	}
	G = Fn41819(m, b+16, -20)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729701
	*I(p.Add(a, v(u(b))+4)) = 578294
	*I(p.Add(a, u(b))) = 243727
	Fn41820(m, G, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto o
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*D(p.Add(a, u(l5))) = l
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto q
	}
	if u(S) < 1044816030 {
		n = d(1)
		goto b
	}
	aW = Fn11982(m, l, d(0))
	a = m.M
	n = aW
b:
	m.G0 = x + 16
	E = base.F64_mul(l, d(0.5))
	aL = m.G0
	y = aL - 16
	m.G0 = y
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto r
	}
	if u(T) < 1044816030 {
		o = d(1)
		goto c
	}
	a1 = Fn11982(m, E, d(0))
	a = m.M
	o = a1
c:
	m.G0 = y + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(aV, d(3.2004125807650623)), base.F64_add(base.F64_div(base.F64_add(n, n), o), d(1)))
	s = *D(p.Add(a, u(l5)))
	aN = m.G0
	z = aN - 16
	m.G0 = z
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto s
	}
	if u(U) < 1045430272 {
		q = s
		goto d
	}
	a6 = Fn11985(m, s, d(0), 0)
	a = m.M
	q = a6
d:
	m.G0 = z + 16
	e = base.F64_mul(base.F64_add(W, q), d(0.585786437626905))
	*D(p.Add(a, u(l5))) = e
	aj = base.F64_abs(e)
	if base.F64_gt(aj, d(1)) == 0 {
		goto t
	}
	if base.F64_gt(aj, d(1.000001)) == 0 {
		goto u
	}
	H = Fn41819(m, b+16, -20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729713
	*I(p.Add(a, v(u(b))+4)) = 578294
	*I(p.Add(a, u(b))) = 243727
	Fn41820(m, H, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto v
	}
	goto p
m:
	Y = base.I64_reinterpret_f64(c)
	w = base.I32_wrap_i64(j(v(Y)>>32)) & 2147483647
	if u(w) < 1072693248 {
		goto w
	}
	if w+-1072693248|base.I32_wrap_i64(Y) != 0 {
		goto x
	}
	C = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
f:
	W = c
	l = base.F64_add(C, C)
	goto e
n:
	aI = 0
	ab = *D(p.Add(a, base.MemoryEA(m, 0, 18375016, 8)))
	if base.F64_lt(c, d(0)) == aI {
		W = d(1)
		l = ab
		goto e
	}
	W = d(-1)
	l = base.F64_neg(ab)
	goto e
o:
	aF = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 10891920
	aG = Fn8971(m, G+8)
	a = m.M
	aH = Fn8959(m, G)
	a = m.M
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
w:
	if 1071644671 < u(w) {
		goto y
	}
	if u(w+-1048576) < 1044381696 {
		ai = c
		goto j
	}
	h = base.F64_mul(c, c)
	C = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto f
x:
	C = base.F64_div(d(0), base.F64_sub(c, c))
	goto f
j:
	C = ai
	goto f
y:
	ac = d(1)
	f = base.F64_mul(base.F64_sub(ac, base.F64_abs(c)), d(0.5))
	ad = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ac))
	r = base.F64_sqrt(f)
	if u(w) < 1072640819 {
		goto z
	}
	ae = base.F64_add(base.F64_mul(r, ad), r)
	V = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ae, ae), d(-6.123233995736766e-17)))
A:
	if Y < 0 {
		goto B
	}
	ah = V
C:
	ai = ah
	goto j
z:
	af = d(0.7853981633974483)
	B = base.F64_reinterpret_i64(base.I64_reinterpret_f64(r) & -4294967296)
	ag = base.F64_div(base.F64_sub(f, base.F64_mul(B, B)), base.F64_add(r, B))
	V = base.F64_add(base.F64_sub(base.F64_sub(af, base.F64_add(B, B)), base.F64_sub(base.F64_mul(base.F64_add(r, r), ad), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ag, ag)))), af)
	goto A
B:
	ah = base.F64_neg(V)
	goto C
q:
	if !(u(S) < 2146435072) {
		n = base.F64_sub(l, l)
		goto b
	}
	aK = Fn11984(m, l, x)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	L = *D(p.Add(a, u(x)))
	switch aK & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aX = Fn11982(m, L, K)
	a = m.M
	n = aX
	goto b
F:
	a0 = Fn11985(m, L, K, 1)
	a = m.M
	n = a0
	goto b
E:
	aZ = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(aZ)
	goto b
D:
	aY = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(aY)
	goto b
r:
	if !(u(T) < 2146435072) {
		o = base.F64_sub(E, E)
		goto c
	}
	aM = Fn11984(m, E, y)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	O = *D(p.Add(a, u(y)))
	switch aM & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	a2 = Fn11982(m, O, N)
	a = m.M
	o = a2
	goto c
I:
	a5 = Fn11985(m, O, N, 1)
	a = m.M
	o = a5
	goto c
H:
	a4 = Fn11982(m, O, N)
	a = m.M
	o = base.F64_neg(a4)
	goto c
G:
	a3 = Fn11985(m, O, N, 1)
	a = m.M
	o = base.F64_neg(a3)
	goto c
s:
	if !(u(U) < 2146435072) {
		q = base.F64_sub(s, s)
		goto d
	}
	aO = Fn11984(m, s, z)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	Q = *D(p.Add(a, u(z)))
	switch aO & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	a7 = Fn11985(m, Q, P, 1)
	a = m.M
	q = a7
	goto d
L:
	ba = Fn11982(m, Q, P)
	a = m.M
	q = base.F64_neg(ba)
	goto d
K:
	a9 = Fn11985(m, Q, P, 1)
	a = m.M
	q = base.F64_neg(a9)
	goto d
J:
	a8 = Fn11982(m, Q, P)
	a = m.M
	q = a8
	goto d
k:
	*D(p.Add(a, u(l5))) = at
	m.G0 = b + 32
	return
t:
	Z = base.I64_reinterpret_f64(e)
	A = base.I32_wrap_i64(j(v(Z)>>32)) & 2147483647
	if u(A) < 1072693248 {
		goto M
	}
	if A+-1072693248|base.I32_wrap_i64(Z) != 0 {
		goto N
	}
	R = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
g:
	at = R
	goto k
u:
	ak = *D(p.Add(a, base.MemoryEA(m, 0, 18375032, 8)))
	if base.F64_lt(e, d(0)) != 0 {
		goto O
	}
	al = ak
P:
	at = al
	goto k
v:
	aR = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 10891920
	aS = Fn8971(m, H+8)
	a = m.M
	aT = Fn8959(m, H)
	a = m.M
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
O:
	al = base.F64_neg(ak)
	goto P
M:
	if 1071644671 < u(A) {
		goto Q
	}
	if u(A+-1048576) < 1044381696 {
		as = e
		goto l
	}
	k = base.F64_mul(e, e)
	R = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto g
N:
	R = base.F64_div(d(0), base.F64_sub(e, e))
	goto g
l:
	R = as
	goto g
Q:
	am = d(1)
	g = base.F64_mul(base.F64_sub(am, base.F64_abs(e)), d(0.5))
	an = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), am))
	t = base.F64_sqrt(g)
	if u(A) < 1072640819 {
		goto R
	}
	ao = base.F64_add(base.F64_mul(t, an), t)
	X = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ao, ao), d(-6.123233995736766e-17)))
S:
	if Z < 0 {
		goto T
	}
	ar = X
U:
	as = ar
	goto l
R:
	ap = d(0.7853981633974483)
	F = base.F64_reinterpret_i64(base.I64_reinterpret_f64(t) & -4294967296)
	aq = base.F64_div(base.F64_sub(g, base.F64_mul(F, F)), base.F64_add(t, F))
	X = base.F64_add(base.F64_sub(base.F64_sub(ap, base.F64_add(F, F)), base.F64_sub(base.F64_mul(base.F64_add(t, t), an), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aq, aq)))), ap)
	goto S
T:
	ar = base.F64_neg(X)
	goto U
}
func Fn42828(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, ad, ae, S, af, n, K, ag, ah i
	var o, L, ai, aj, q, N, ak, al, r, O, am, t, an, ao, ap, aq i
	var ar, as, w, at, au, av, aw, ax, ay, s, P, az i
	var c, aA, x, y, aB, aC, aD, aE, f, aF, z, A, aG, aH, aI, aJ d
	var g, aK, B, C, aL, aM, aN, aO, h, aP, E, F, aQ, aR, aS, aT d
	var e, aU, aV, G, aW, T, aX, aY, Q, U, aZ, a0, a1, l, a2, a3 d
	var a4, a5, H, V, R, a6 d
	var a7, a8 j
	_, _, _, _ = aq, ar, aw, ax
	W = m.G0
	b = W - 32
	m.G0 = b
	X = base.AtomicLoad32_8u(m, i(0), i(18376000))
	if X&1 != 0 {
		goto h
	}
	Y = Fn8947(m, 18376000)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375992, 8))) = 4605249457297304856
	Fn8949(m, 18376000)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = base.AtomicLoad32_8u(m, i(0), i(18376016))
	if ab&1 != 0 {
		goto i
	}
	ac = Fn8947(m, 18376016)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376008, 8))) = 4609753056924675352
	Fn8949(m, 18376016)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	af = m.G0
	n = af - 16
	m.G0 = n
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto m
	}
	if u(K) < 1044816030 {
		f = d(1)
		goto b
	}
	aA = Fn11982(m, l2, d(0))
	a = m.M
	f = aA
b:
	m.G0 = n + 16
	ah = m.G0
	o = ah - 16
	m.G0 = o
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto n
	}
	if u(L) < 1045430272 {
		g = l2
		goto c
	}
	aF = Fn11985(m, l2, d(0), 0)
	a = m.M
	g = aF
c:
	m.G0 = o + 16
	aj = m.G0
	q = aj - 16
	m.G0 = q
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto o
	}
	if u(N) < 1045430272 {
		h = c
		goto d
	}
	aK = Fn11985(m, c, d(0), 0)
	a = m.M
	h = aK
d:
	m.G0 = q + 16
	al = m.G0
	r = al - 16
	m.G0 = r
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto p
	}
	if u(O) < 1044816030 {
		e = d(1)
		goto e
	}
	aP = Fn11982(m, c, d(0))
	a = m.M
	e = aP
e:
	m.G0 = r + 16
	switch S {
	case 0:
		Q = l2
		U = e
		goto j
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
t:
	m.G0 = b + 32
	return
a:
	return
m:
	if !(u(K) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto b
	}
	ag = Fn11984(m, l2, n)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	y = *D(p.Add(a, u(n)))
	switch ag & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aB = Fn11982(m, y, x)
	a = m.M
	f = aB
	goto b
w:
	aE = Fn11985(m, y, x, 1)
	a = m.M
	f = aE
	goto b
v:
	aD = Fn11982(m, y, x)
	a = m.M
	f = base.F64_neg(aD)
	goto b
u:
	aC = Fn11985(m, y, x, 1)
	a = m.M
	f = base.F64_neg(aC)
	goto b
n:
	if !(u(L) < 2146435072) {
		g = base.F64_sub(l2, l2)
		goto c
	}
	ai = Fn11984(m, l2, o)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	A = *D(p.Add(a, u(o)))
	switch ai & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aG = Fn11985(m, A, z, 1)
	a = m.M
	g = aG
	goto c
z:
	aJ = Fn11982(m, A, z)
	a = m.M
	g = base.F64_neg(aJ)
	goto c
y:
	aI = Fn11985(m, A, z, 1)
	a = m.M
	g = base.F64_neg(aI)
	goto c
x:
	aH = Fn11982(m, A, z)
	a = m.M
	g = aH
	goto c
o:
	if !(u(N) < 2146435072) {
		h = base.F64_sub(c, c)
		goto d
	}
	ak = Fn11984(m, c, q)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch ak & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aL = Fn11985(m, C, B, 1)
	a = m.M
	h = aL
	goto d
C:
	aO = Fn11982(m, C, B)
	a = m.M
	h = base.F64_neg(aO)
	goto d
B:
	aN = Fn11985(m, C, B, 1)
	a = m.M
	h = base.F64_neg(aN)
	goto d
A:
	aM = Fn11982(m, C, B)
	a = m.M
	h = aM
	goto d
p:
	if !(u(O) < 2146435072) {
		e = base.F64_sub(c, c)
		goto e
	}
	am = Fn11984(m, c, r)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	F = *D(p.Add(a, u(r)))
	switch am & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aQ = Fn11982(m, F, E)
	a = m.M
	e = aQ
	goto e
F:
	aT = Fn11985(m, F, E, 1)
	a = m.M
	e = aT
	goto e
E:
	aS = Fn11982(m, F, E)
	a = m.M
	e = base.F64_neg(aS)
	goto e
D:
	aR = Fn11985(m, F, E, 1)
	a = m.M
	e = base.F64_neg(aR)
	goto e
k:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_mul(R, a6)
	goto t
j:
	as = 0
	aZ = *D(p.Add(a, base.MemoryEA(m, 0, 18376008, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(Q, aZ)), d(1e-08)) == as {
		goto G
	}
	w = Fn41819(m, b+16, -20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729866
	*I(p.Add(a, v(u(b))+4)) = 574830
	*I(p.Add(a, u(b))) = 245766
	Fn41820(m, w, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto H
	}
	goto k
q:
	Q = base.F64_neg(l2)
	U = base.F64_neg(e)
	goto j
l:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = G
	if base.F64_le(G, d(1e-10)) == 0 {
		goto I
	}
	t = Fn41819(m, b+16, -20)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729854
	*I(p.Add(a, v(u(b))+4)) = 574830
	*I(p.Add(a, u(b))) = 245766
	Fn41820(m, t, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto J
	}
	goto k
r:
	aU = *D(p.Add(a, v(u(l0))+16))
	aV = *D(p.Add(a, v(u(l0))+8))
	G = base.F64_add(base.F64_mul(base.F64_mul(f, aU), e), base.F64_add(base.F64_mul(aV, g), d(1)))
	goto l
s:
	G = base.F64_add(base.F64_mul(f, e), d(1))
	goto l
I:
	aW = *D(p.Add(a, v(u(l0))+24))
	T = base.F64_div(aW, G)
	*D(p.Add(a, u(l4))) = T
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(h, base.F64_mul(f, T))
	if S != 3 {
		goto K
	}
	R = g
	goto f
J:
	ap = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 10891920
	aq = Fn8971(m, t+8)
	a = m.M
	ar = Fn8959(m, t)
	a = m.M
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
K:
	aX = *D(p.Add(a, v(u(l0))+16))
	aY = *D(p.Add(a, v(u(l0))+8))
	R = base.F64_sub(base.F64_mul(aX, g), base.F64_mul(base.F64_mul(f, aY), e))
	goto f
G:
	a0 = *D(p.Add(a, v(u(l0))+24))
	a1 = *D(p.Add(a, k[24]))
	l = base.F64_add(base.F64_mul(Q, d(0.5)), a1)
	ay = m.G0
	s = ay - 16
	m.G0 = s
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto L
	}
	if u(P) < 1044381696 {
		H = l
		goto g
	}
	a2 = Fn11988(m, l, d(0), 0)
	a = m.M
	H = a2
g:
	m.G0 = s + 16
	V = base.F64_mul(a0, H)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = V
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(h, V)
	R = U
	goto f
H:
	av = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	aw = Fn8971(m, w+8)
	a = m.M
	ax = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
L:
	if !(u(P) < 2146435072) {
		H = base.F64_sub(l, l)
		goto g
	}
	az = Fn11984(m, l, s)
	a = m.M
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	a5 = Fn11988(m, a3, a4, az&1)
	a = m.M
	H = a5
	goto g
}
func Fn43561(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var x, c, y, l, e, b, z, n, A, C, D, E, F, G, K, L i
	var N, O, P, Q, R, S, T, o, V, W, X, Y, Z, q, aa, ab i
	var ac, ad, ae, k, r, af, s, f, ag, t, w, ah, ai, aj, g, ak i
	var d i
	var h, al, am j
	x = m.G0
	c = x - 208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = l1
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if y == 1 {
		d = 3
		goto a
	}
	l = 4
	if l0 == 0 {
		d = l
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		d = l
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn43562(m, c+184, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = i(*H(p.Add(a, v(u(c))+184)))
	if n != 0 {
		d = n
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 360, 8))) = l2
	A = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(e))+352)) = A
	*I(p.Add(a, v(u(c))+180)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	h = m.T0[D].(func(*base.Module, i) j)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	al = m.T0[G].(func(*base.Module, i) j)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 8))) = al
	L = i(*B(p.Add(a, v(u(b))+272)))
	N = *I(p.Add(a, v(u(b))+184))
	O = Fn43563(m, b+40, c+204, c+180, b+88, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	switch S + -1 {
	case 0:
		d = 1
		goto a
	default:
	case 3:
		goto e
	}
	q = *I(p.Add(a, v(u(b))+24))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j) i)(m, q, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto f
	}
	ae = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = 3
	d = 5
a:
	m.G0 = c + 208
	return d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11147356
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	*I(p.Add(a, v(u(e))+188)) = aj
	g = *I(p.Add(a, v(u(f))+160))
	if g == 0 {
		d = k
		goto a
	}
	*I(p.Add(a, v(u(f))+164)) = g
	ak = *I(p.Add(a, v(u(f))+168))
	Fn9018(m, g, ak-g)
	a = m.M
	d = k
	goto a
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = j(*U(p.Add(a, v(u(c))+180)))
	*J(p.Add(a, u(l3))) = am
	k = 0
	r = *I(p.Add(a, v(u(c))+204))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if af != 15 {
		d = k
		goto a
	}
	s = e + 16
	f = Fn52585(m, c, r, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.MemoryCopy(m, e+24, f+8, i(84))
	base.MemoryCopy(m, e+112, f+96, i(62))
	if s == f {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4)))
	Fn43564(m, e+176, t, w, w-t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto c
e:
	o = *I(p.Add(a, v(u(b))+24))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = m.T0[W].(func(*base.Module, i, j) i)(m, o, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto h
	}
	Z = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 3
i:
	*I(p.Add(a, v(u(b))+4)) = 0
	d = 2
	goto a
h:
	*J(p.Add(a, v(u(b))+16)) = h
	goto i
f:
	*J(p.Add(a, v(u(b))+16)) = h
	d = 5
	goto a
g:
	return 0
}
func Fn43892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, t, g, e, h, k, w, x, y, z, l, n, A, C, D i
	var E, F, o, G, H, K, q, L, N, O, P, r, Q, R, T, U i
	var V, W, X, Y, s, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var f, ak, al, am, an, ao, ap, aq, ar j
	_, _ = U, ac
	d = 0
	c = m.G0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = f
	*I(p.Add(a, v(u(l0))+24)) = d
	*B(p.Add(a, v(u(l0))+4)) = b(d)
	*I(p.Add(a, u(l0))) = d
	*J(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = d
	*J(p.Add(a, v(u(l0))+72)) = f
	*I(p.Add(a, v(u(l0))+64)) = d
	*J(p.Add(a, v(u(l0))+56)) = 4398046512128
	*J(p.Add(a, v(u(l0))+48)) = 4611686018427387904
	*I(p.Add(a, v(u(l0))+44)) = 1073741824
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = f
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = ak
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = t
	*I(p.Add(a, v(u(l0))+40)) = 11015168
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = g
	e = l0 + 84
	h = l0 + 64
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k == 0 {
		goto e
	}
	w = *I(p.Add(a, u(l3)))
	x = m.T0[k].(func(*base.Module, i) i)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = x
e:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 8))) = al
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l3))+16))
	C = m.T0[n].(func(*base.Module, i) i)(m, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+100)) = C
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = 10998548
	*I(p.Add(a, v(u(l0))+124)) = 18155
	*I(p.Add(a, v(u(l0))+116)) = l2
	*I(p.Add(a, v(u(l0))+80)) = 1
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, v(u(l0))+72)) = an
	q = Fn9012(m, 112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	r = Fn52733(m, q, N, O, P, 0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4))) = 1073741824
	Fn43830(m, h, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
i:
	return l0
a:
	ae = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn43830(m, h, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < ag {
		goto j
	}
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
d:
	return 0
g:
	E = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if o == 0 {
		goto k
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	m.T0[o].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if s == 0 {
		goto m
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	m.T0[s].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
m:
	ac = Fn43692(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
c:
	T = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto o
	}
	m.ExcPending = 1
	goto b
h:
	R = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, q, 112)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
o:
	m.G0 = c
	U = Fn9042(m, i(ap))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto i
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, t, av, K, L, N, aw, O, P, c, g, d, Q, R, T i
	var ax, ay, U, e, az, aA, aB, aC, aD, h, aE, V, aF, aG, W, X i
	var Y, Z, aa, ab, aH, k, aI, ac, w, x, aJ, l, aK, n, aL, ad i
	var aM, ae, af, y, ag, ah, z, o, ai, aj, ak, al, am, aN, q, A i
	var aO, aP, C, an, D, ao, E, F, aQ, G, ap i
	var f, aR, aS, aT, aU, aV, aq, aW, aX, ar, r, s, H, as, at j
	_ = aK
	au = m.G0
	b = au - 32
	m.G0 = b
	t = Fn44934(m, l0, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = K + 52
	if L != N {
		goto e
	}
	H = 0
f:
	as = base.I64_extend_i32_u(t)
	if t != 0 {
		goto g
	}
	at = H
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = at | as<<56
	m.G0 = b + 32
	return
a:
	return
e:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	O = *I(p.Add(a, v(u(l0))+40))
	if O < 0 {
		goto i
	}
	P = O
j:
	c = b + 16
	g = L
	f = 0
	d = l1 + 8
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if P < Q {
		s = f
		C = d
		goto b
	}
	R = 8
	T = b + R
	ax = *I(p.Add(a, v(u(l0))+32))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	U = Q << 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ay+U+-4)), 0, 4)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aS
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if az < 0 {
		goto l
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aT
	ap = 24
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e+ap)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ap)), 0, 4))) = aA
m:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if l2 == 0 {
		goto n
	}
	aE = *I(p.Add(a, v(u(b))+20))
	if h < 0 {
		goto o
	}
	V = h
p:
	if V != 0 {
		r = f
		q = d
		A = h
		goto c
	}
n:
	aF = *I(p.Add(a, v(u(l0))+44))
	aG = *I(p.Add(a, v(u(l0))+40))
	if aG < 0 {
		goto q
	}
	W = l0 + 44
r:
	X = W + U + -4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if Y == 0 {
		r = f
		q = d
		A = h
		goto c
	}
	aU = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aU
	aV = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aV
	if t != 0 {
		goto s
	}
	ag = 16
t:
	ah = d + ag
	z = Y
	o = ah + 8
	ai = X
	aq = 0
u:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = aX
	aj = 16
	ak = o + aj
	ar = aq + 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	if am != 0 {
		z = am
		o = ak
		ai = al + aj
		aq = ar
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = ar
	aN = i(*B(p.Add(a, v(u(b))+27)))
	r = f + 1
	q = ak
	A = aN
c:
	if -1 < base.I32_extend8_s(A) {
		s = r
		C = q
		goto b
	}
	aO = *I(p.Add(a, v(u(b))+16))
	aP = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
	s = r
	C = q
b:
	an = *I(p.Add(a, v(u(g))+4))
	if an == 0 {
		goto v
	}
	D = an
w:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if ao != 0 {
		D = ao
		goto w
	}
	G = D
x:
	if G != N {
		g = G
		f = s
		d = C
		goto k
	}
	H = s
	goto f
i:
	P = aw
	goto j
l:
	aB = *I(p.Add(a, v(u(e))+16))
	aC = *I(p.Add(a, v(u(e))+20))
	Fn7948(m, c, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
o:
	V = aE
	goto p
q:
	W = aF
	goto r
s:
	Z = 16
	aa = d + Z
	ab = 0
	aH = m.G0
	k = aH - Z
	m.G0 = k
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ac < ab {
		goto y
	}
	w = ac
z:
	if 32 < u(w) {
		y = ab
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = w
	x = Fn44712(m, aa, k+12)
	a = m.M
	aJ = *I(p.Add(a, v(u(c))+4))
	l = i(*S(p.Add(a, v(u(c))+11)))
	aK = base.B2i32(l < 0)
	if l < 0 {
		goto A
	}
	n = l
B:
	if n == 0 {
		y = x
		goto d
	}
	if n == 0 {
		goto C
	}
	aL = *I(p.Add(a, u(c)))
	if l < 0 {
		goto D
	}
	ad = c
E:
	base.MemoryCopy(m, aa+x, ad, n)
C:
	aM = *I(p.Add(a, v(u(c))+4))
	ae = i(*S(p.Add(a, v(u(c))+11)))
	if ae < 0 {
		goto F
	}
	af = ae
G:
	y = af + x
d:
	m.G0 = k + 16
	ag = y + 16
	goto t
y:
	w = aI
	goto z
A:
	n = aJ
	goto B
D:
	ad = aL
	goto E
F:
	af = aM
	goto G
v:
	E = g
H:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if E != aQ {
		E = F
		goto H
	}
	G = F
	goto x
g:
	at = H<<8 | as
	goto h
}
func Fn45195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, e, V, c, x, W, g, X, y, z, l, n, Y, s, A, o i
	var d, Z, C, aa, ab, D, E, G, ac, ad, H, ae, af, h, ag, k i
	var q, K, L, t, ah, N, r, O, ai, w, aj, P, ak, Q, R i
	var al, am, an, ao, ap j
	var S, T f
	U = m.G0
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = Fn25781(m, l1, al)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
b:
	d = Fn52206(m, 24, 1040)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	C = 0
	*I(p.Add(a, u(d))) = C
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ao
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aa
	S = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ab = *I(p.Add(a, v(u(l1))+20))
	T = base.F32_convert_i32_u(ab + 1)
	if c == C {
		goto j
	}
	if base.F32_lt(base.F32_mul(S, base.F32_convert_i32_u(c)), T) == 0 {
		k = c
		q = o
		goto c
	}
j:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(T, S)))
	if u(E) < u(D) {
		goto k
	}
	G = E
l:
	Fn45198(m, l1, G)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto m
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto n
	}
	k = h
	q = (h + -1) & e
c:
	K = *I(p.Add(a, u(l1)))
	L = K + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if t != 0 {
		goto o
	}
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = ah
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(L))) = l1 + 12
	N = *I(p.Add(a, u(d)))
	if N == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = k + -1
	if k&O != 0 {
		goto p
	}
	w = r & O
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(K+w<<2)), 0, 4))) = d
d:
	P = 1
	ak = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ak + P
	Q = P
	R = d
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = R
	return
a:
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto r
	}
	g = (c + -1) & e
f:
	X = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(X+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto b
	}
	am = *J(p.Add(a, u(l2)))
	l = z
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto t
	}
	if 1 < u(x) {
		goto u
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto b
	}
v:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto s
	}
	o = g
	goto b
r:
	if u(e) < u(c) {
		g = e
		goto f
	}
	W = base.I32_rem_u_s(e, c)
	g = W
	goto f
t:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if an != am {
		goto v
	}
	Q = 0
	R = l
	goto q
u:
	if u(n) < u(c) {
		s = n
		goto g
	}
	Y = base.I32_rem_u_s(n, c)
	s = Y
	goto g
i:
	H = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 9706628
	Fn9040(m, H, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ad = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = U
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
k:
	G = D
	goto l
n:
	if !(u(h) <= u(e)) {
		k = h
		q = e
		goto c
	}
	ag = base.I32_rem_u_s(e, h)
	k = h
	q = ag
	goto c
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(d))) = aj
	*I(p.Add(a, u(t))) = d
	goto d
p:
	if u(r) < u(k) {
		w = r
		goto e
	}
	ai = base.I32_rem_u_s(r, k)
	w = ai
	goto e
}
func Fn45264(m *base.Module, l0 int32) {
	a := m.M
	var O, P, c, e, Q, R, h, C, S, T, y, j, b, z, A, U i
	var V, D, W, l, X, Y, n, o, E, Z, q, G, d, r, s, t i
	var aa, g, w, ab, ac, ad, ae, af, x, B, H, J, K, ag, L, ah i
	var ai, N, aj, ak i
	var al f
	_ = Q
	if l0 == 1 {
		c = 2
		goto c
	}
	if l0&(l0+-1) != 0 {
		goto h
	}
	c = l0
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18381580, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18381596, 4)))
	al = *F(p.Add(a, base.MemoryEA(m, 0, 18381600, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(R), al)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	C = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	y = C
l:
	if u(y) < u(c) {
		goto m
	}
	j = y
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	z = b << 2
	A = Fn52206(m, z, 1040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A == 0 {
		goto q
	}
	V = 0
	D = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = A
	if D == V {
		l = A
		goto r
	}
	Fn9058(m, D)
	a = m.M
	W = *I(p.Add(a, k[25]))
	l = W
r:
	X = 0
	*I(p.Add(a, k[26])) = b
	if z == X {
		goto s
	}
	base.MemoryFill(m, l, i(0), z)
s:
	Y = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18381588, 4)))
	if n == Y {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto t
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l+q<<2)), 0, 4))) = 18381588
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto v
	}
	g = t & (b + -1)
f:
	if g != s {
		goto w
	}
	x = d
	B = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = B
		goto u
	}
b:
	return
h:
	O = Fn7927(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto c
	}
a:
	return
q:
	N = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	L = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = J
	if K == J {
		goto x
	}
	Fn9058(m, K)
	a = m.M
x:
	ag = 0
	*I(p.Add(a, k[26])) = ag
	goto b
d:
	S = Fn7927(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
	goto l
j:
	C = h
	goto k
m:
	j = c
	goto n
t:
	if u(o) < u(b) {
		q = o
		goto e
	}
	Z = base.I32_rem_u_s(o, b)
	q = Z
	goto e
v:
	if u(t) < u(b) {
		g = t
		goto f
	}
	aa = base.I32_rem_u_s(t, b)
	g = aa
	goto f
w:
	w = l + g<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if ab == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		B = g
		goto g
	}
	ac = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ac
	ad = *I(p.Add(a, u(w)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(d))) = ae
	af = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = d
	x = r
	B = s
	goto g
}
func Fn45384(m *base.Module) int32 {
	var aW u
	a := m.M
	var aX, aY, aZ, L, a0, an, s, ao, ap, g, aq, a1, t, c, N, w i
	var ar, x, O, a2, h, as, at, a3, a4, y, au, P, a5, j, av, aw i
	var a6, Q, a7, e, f, R, z, ax, ay, l, az, a8, A, aA, n, a9 i
	var ba, S, bb, aB, bc, bd, be, aC, bf, aD, bg, C, aE, T, aF, V i
	var aG, aH, aI, W, aJ, X, Y, bh, Z, aa, bi, D, ab, ac, d, ad i
	var E, aK, F, ae, bj, o, aL, aM, bk, bl, G, aN, af, bm, q, aO i
	var aP, bn, H, J, ag, bo, bp, bq, aQ, ah, aR, ai, aj, br, ak, bs i
	var aS, K, r, bt, aT, al, aU, am, bu, bv, aV i
	_, _, _, _, _, _, _, _ = aZ, a2, a5, bd, bj, bm, bq, bv
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	aZ = Fn9559(m, aY+4, aX)
	a = m.M
	L = 18382896
	a0 = 0
	an = *I(p.Add(a, k[27]))
	if an == a0 {
		t = L
		goto a
	}
	s = an
	ao = 18381848
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if ap < 0 {
		goto n
	}
	g = s
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(ap)>>29)&4)), 0, 4)))
	if aq != 0 {
		s = aq
		ao = g
		goto m
	}
	if g == 18381848 {
		t = L
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if 0 < a1 {
		t = L
		goto a
	}
	t = g + 24
a:
	c = 0
	N = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if N == c {
		goto b
	}
	w = 18381848
	ar = w
	x = N
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	a2 = base.B2i32(O < c)
	if O < c {
		goto q
	}
	h = x
r:
	if O < c {
		goto s
	}
	as = 0
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x+as)), 0, 4)))
	if at != 0 {
		ar = h
		x = at
		goto p
	}
	if h != w {
		goto u
	}
v:
	y = N
	au = w
w:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	a5 = base.B2i32(P < c)
	if P < c {
		goto x
	}
	j = y
y:
	if P < c {
		goto z
	}
	av = 0
A:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y+av)), 0, 4)))
	if aw != 0 {
		y = aw
		au = j
		goto w
	}
	if j == w {
		goto b
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if c < a6 {
		goto b
	}
	Q = j + 24
e:
	a7 = *I(p.Add(a, k[27]))
	e = Q
	f = a7
f:
	R = 18382896
	if f == 0 {
		A = R
		goto c
	}
	z = f
	ax = 18381848
B:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if ay < 0 {
		goto C
	}
	l = z
D:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(ay)>>29)&4)), 0, 4)))
	if az != 0 {
		z = az
		ax = l
		goto B
	}
	if l == 18381848 {
		A = R
		goto c
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if 0 < a8 {
		A = R
		goto c
	}
	A = l + 24
c:
	if e != A {
		goto E
	}
	aA = 0
	D = t
	ab = aA
	ac = aA
g:
	d = 0
	ad = *I(p.Add(a, k[27]))
	if ad == d {
		goto d
	}
	E = 18381848
	aK = E
	F = ad
F:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	bj = base.B2i32(ae < d)
	if ae < d {
		goto G
	}
	o = F
H:
	if ae < d {
		goto I
	}
	aL = 0
J:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(F+aL)), 0, 4)))
	if aM != 0 {
		aK = o
		F = aM
		goto F
	}
	if o != E {
		goto K
	}
L:
	G = ad
	aN = E
M:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	bm = base.B2i32(af < d)
	if af < d {
		goto N
	}
	q = G
O:
	if af < d {
		goto P
	}
	aO = 0
Q:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(G+aO)), 0, 4)))
	if aP != 0 {
		G = aP
		aN = q
		goto M
	}
	if q == E {
		goto d
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if d < bn {
		goto d
	}
	H = q + 24
h:
	if H == D {
		goto R
	}
	J = H
S:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 28, 4)))
	if ag == 0 {
		goto i
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1710, 1))))
	if bo == 0 {
		goto i
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 7988, 4)))
	bq = Fn9550(m, bp+1168)
	a = m.M
i:
	aQ = *I(p.Add(a, v(u(J))+4))
	if aQ == 0 {
		goto T
	}
	ah = aQ
U:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if aR != 0 {
		ah = aR
		goto U
	}
	ak = ah
V:
	if ak != D {
		J = ak
		goto S
	}
R:
	bs = 0
	aS = *I(p.Add(a, k[28]))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(bs)
	K = aS + 4
W:
	aW++
	if aW&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aT = 0
	al = r & 2147483647
	if al == 1 {
		goto X
	}
	aU = r + -1
Y:
	if al == 2147483647 {
		goto Z
	}
	am = aU
aa:
	bu = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), base.Ui32(r), base.Ui32(am)))
	if r != bu {
		goto W
	}
	if am != 0 {
		goto j
	}
	if bt != 0 {
		goto ab
	}
	if -1 < r {
		goto j
	}
ab:
	bv = Fn9368(m, K, al)
	a = m.M
j:
	if ab != 0 {
		goto ac
	}
	aV = ac
ad:
	return aV
n:
	g = ao
	goto o
b:
	Q = 18382896
	goto e
q:
	h = ar
	goto r
s:
	as = 4
	goto t
u:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if c < a3 {
		goto v
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Q = a4
	goto e
x:
	j = au
	goto y
z:
	av = 4
	goto A
C:
	l = ax
	goto D
E:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if n == 0 {
		C = f
		goto k
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1710, 1))))
	if a9 == 0 {
		C = f
		goto k
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 7988, 4)))
	S = ba + 1168
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if bb&15 != 0 {
		goto ae
	}
	aB = 0
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, S, i(4), 4))), base.Ui32(aB), base.Ui32(i(10))))
	if bc == aB {
		goto af
	}
ae:
	bd = Fn9547(m, S, 0)
	a = m.M
af:
	be = *I(p.Add(a, v(u(n))+v(k[29])))
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, be, i(1500), 4)))))
	bf = *I(p.Add(a, v(u(n))+v(k[29])))
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bf, i(5252), 4)))))
	if aC != 0 {
		goto l
	}
	if 1 <= aD {
		goto l
	}
	bg = *I(p.Add(a, k[27]))
	C = bg
k:
	aE = *I(p.Add(a, v(u(e))+4))
	if aE == 0 {
		goto ag
	}
	T = aE
ah:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aF != 0 {
		T = aF
		goto ah
	}
	e = T
	f = C
	goto f
ag:
	Z = e
ai:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if base.B2i32(Z == bi) == 0 {
		Z = aa
		goto ai
	}
	e = aa
	f = C
	goto f
l:
	V = 0
	aG = base.B2i32(aC != V)
	aH = base.B2i32(V < aD)
	aI = *I(p.Add(a, v(u(e))+4))
	if aI == V {
		goto aj
	}
	W = aI
ak:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aJ != 0 {
		W = aJ
		goto ak
	}
	D = W
	ab = aH
	ac = aG
	goto g
aj:
	X = e
al:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if base.B2i32(X == bh) == 0 {
		X = Y
		goto al
	}
	D = Y
	ab = aH
	ac = aG
	goto g
d:
	H = 18382896
	goto h
G:
	o = aK
	goto H
I:
	aL = 4
	goto J
K:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if d < bk {
		goto L
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	H = bl
	goto h
N:
	q = aN
	goto O
P:
	aO = 4
	goto Q
T:
	ai = J
am:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ai != br {
		ai = aj
		goto am
	}
	ak = aj
	goto V
X:
	aU = aT
	goto Y
Z:
	am = aT
	goto aa
ac:
	aV = 2
	goto ad
}
func Fn46063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, z, A, B, l, g, c, C, D, n, o, E, F, G, H i
	var d, e, K, L, N, O, P, Q, R, S, T, h, k, q, r, U i
	var V, W, X, s, Y, Z, aa, ab, ac, ad, ae, af, ag, f, t, w i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var x, ar j
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	z = Fn48002(m, l3, l4, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 32, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = x
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = 11068244
	*I(p.Add(a, u(c))) = 11068124
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = (V-W)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46066(m, l0, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = Fn47997(m, ac, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto i
	}
h:
	Fn46064(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto j
	}
	ah = Fn47998(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9018(m, ah, 12)
	a = m.M
j:
	if l4 == 0 {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	m.T0[ak].(func(*base.Module, i))(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
k:
	m.G0 = b + 16
	return f
a:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l4 == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	m.T0[ap].(func(*base.Module, i))(m, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
l:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto m
	}
	E = Fn47998(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9018(m, E, 12)
	a = m.M
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	d = H
n:
	if d == G {
		goto o
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = d + 4
		goto n
	}
p:
	Fn46064(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	q = 0
	if h == k {
		goto q
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
r:
	Fn46065(m, k, h, b+12, r, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = q
	goto c
q:
	r = q
	goto r
i:
	ag = *I(p.Add(a, v(u(b))+4))
	g = ag
	goto d
	goto b
}
func Fn46785(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, c, e, ai, aj, ak, f, E, F, al, t, q, G, K, L, am i
	var an, ao, ap, N, z, g, aq, ar, as, l, O, P, at, w, r, Q i
	var R, T, au, av, aw, ax, V, A, ay, az, aA, W, aB, aC, aD, x i
	var aE, aF, aG, d, aH, n, aI, aJ, aK, X, aL, aM, C, aN, aO, aP i
	var Y, o, Z, aa, aQ, y, s, ab, ac, ad, aR, aS, aT, aU, ae, D i
	var aV, af, aW, aX, aY, aZ, a0, ag i
	var a1 j
	ah = m.G0
	c = ah - 864
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 848, 8))) = 0
	base.MemoryFill(m, c+432, i(0), i(413))
	e = c + 452
	ai = 3
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(ai)
	f = aj
d:
	E = e + f
	if f == 192 {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E+7)), 0, 1))) = b(F)
	if F != 0 {
		f = f + 1
		goto d
	}
f:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	t = 0
	q = f + 8
g:
	G = e + q
	if t == 192 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[30]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(K)
	L = 1
	if K != 0 {
		t = t + L
		q = q + L
		goto g
	}
i:
	an = q + -5
	*H(p.Add(a, u(e))) = h(an)
	ao = i(*H(p.Add(a, v(u(e))+2)))
	ap = q - ao + -8
	*H(p.Add(a, v(u(e))+4)) = h(ap)
	*I(p.Add(a, v(u(c))+852)) = 247
	*I(p.Add(a, v(u(c))+848)) = 508393
	N = 0
	*I(p.Add(a, v(u(c))+448)) = N
	*J(p.Add(a, v(u(c))+432)) = 4294967306
	*I(p.Add(a, v(u(c))+440)) = N
	z = c + 860
	*I(p.Add(a, v(u(c))+444)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 856, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 860, 4))) = c + 432
	*J(p.Add(a, v(u(c))+424)) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	g = c + 28
	aq = 2
	ar = 0
	as = *I(p.Add(a, k[31]))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(aq)
	l = ar
j:
	O = g + l
	if l == 192 {
		goto k
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[30]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(P)
	if P != 0 {
		l = l + 1
		goto j
	}
l:
	*H(p.Add(a, v(u(g))+2)) = h(l)
	w = 0
	r = l + 8
m:
	Q = g + r
	if w == 192 {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	T = 1
	if R != 0 {
		w = w + T
		r = r + T
		goto m
	}
o:
	av = r + -5
	*H(p.Add(a, u(g))) = h(av)
	aw = i(*H(p.Add(a, v(u(g))+2)))
	ax = r - aw + -8
	*H(p.Add(a, v(u(g))+4)) = h(ax)
	*I(p.Add(a, v(u(c))+428)) = 253
	*I(p.Add(a, v(u(c))+424)) = 508393
	V = 0
	*I(p.Add(a, v(u(c))+24)) = V
	*J(p.Add(a, v(u(c))+8)) = 4294967306
	A = *I(p.Add(a, v(u(c))+860))
	*I(p.Add(a, v(u(c))+16)) = A
	if A == V {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = c + 16
p:
	*I(p.Add(a, v(u(c))+20)) = z
	ay = *I(p.Add(a, v(u(c))+856))
	*I(p.Add(a, v(u(c))+856)) = ay + 1
	*I(p.Add(a, v(u(c))+860)) = c + 8
	az = Fn46585(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = Fn46585(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if W == aD {
		goto b
	}
	x = W
q:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	if aF == 0 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn16235(m, 424, aG, 9685386)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
	ag = 1
s:
	m.G0 = c + 864
	return ag
e:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+7)), 0, 1))) = b(al)
	goto f
h:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(am)
	goto i
k:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(at)
	goto l
n:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(au)
	goto o
b:
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aZ = Fn15020(m, l0+776, c+856, a1)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		ag = aZ
		goto s
	}
a:
	return 0
c:
	af = x + 4
	aW = Fn46585(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if af != aY {
		x = af
		goto q
	}
	goto b
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	n = d + 20
	aI = 4
	aJ = *I(p.Add(a, k[32]))
	aK = *I(p.Add(a, u(x)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 24, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	C = m.T0[aM].(func(*base.Module, i) i)(m, X)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if aP < 0 {
		goto t
	}
	Y = C
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))) = b(aI)
	o = 0
v:
	Z = n + o
	if o == 192 {
		goto w
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+7)), 0, 1))) = b(aa)
	if aa != 0 {
		o = o + 1
		goto v
	}
x:
	*H(p.Add(a, v(u(n))+2)) = h(o)
	y = 0
	s = o + 8
y:
	ab = n + s
	if y == 192 {
		goto z
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(ac)
	ad = 1
	if ac != 0 {
		y = y + ad
		s = s + ad
		goto y
	}
A:
	aS = s + -5
	*H(p.Add(a, u(n))) = h(aS)
	aT = i(*H(p.Add(a, v(u(n))+2)))
	aU = s - aT + -8
	*H(p.Add(a, v(u(n))+4)) = h(aU)
	*I(p.Add(a, v(u(d))+420)) = 266
	*I(p.Add(a, v(u(d))+416)) = 508393
	ae = 0
	*I(p.Add(a, v(u(d))+16)) = ae
	*J(p.Add(a, u(d))) = 4294967306
	D = *I(p.Add(a, v(u(c))+860))
	*I(p.Add(a, v(u(d))+8)) = D
	if D == ae {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = d + 8
B:
	*I(p.Add(a, v(u(d))+12)) = z
	*I(p.Add(a, v(u(c))+860)) = d
	aV = *I(p.Add(a, v(u(c))+856))
	*I(p.Add(a, v(u(c))+856)) = aV + 1
	goto c
t:
	Y = aO
	goto u
w:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+7)), 0, 1))) = b(aQ)
	goto x
z:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aR)
	goto A
}
func Fn47015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, k, l, w, x, y, n, z, A, o, B, C, f, D, E i
	var q, F, G, H, K, L, d, r, N, O, g, P, h, Q, R, e i
	var T, U, V, s, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var c, ai, aj, ak, al i
	var am, an, ao, ap j
	_, _, _, _, _ = K, ac, ae, ai, ak
	t = m.G0
	b = t - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+100)) = k
	*I(p.Add(a, v(u(b))+52)) = l0
	base.MemoryFill(m, b+56, i(0), i(40))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(b))+96)) = w
	*I(p.Add(a, v(u(l0))+184)) = b + 52
	*I(p.Add(a, v(u(b))+48)) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto g
	}
	n = l1
h:
	z = Fn46334(m, k, n, 2, b+104)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	o = 1
	if z != 0 {
		c = o
		goto a
	}
	B = Fn46840(m, l0, l1, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		c = o
		goto a
	}
	f = *I(p.Add(a, v(u(b))+48))
	if f != 0 {
		goto i
	}
	c = 0
a:
	ai = Fn46843(m, b+52)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn46335(m, b+100)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.G0 = b + 112
	return c
d:
	*I(p.Add(a, v(u(d))+1764)) = r
	*I(p.Add(a, v(u(b))+8)) = 11027476
	ag = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < ag {
		c = g
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, ah)
	a = m.M
	c = g
	goto a
c:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn46843(m, b+52)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn46335(m, b+100)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
b:
	return 0
g:
	n = x
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, v(u(b))+8)) = 11027476
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-48)), 0, 4)))
	q = f + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	am = m.T0[G].(func(*base.Module, i) j)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+24)) = am
	*J(p.Add(a, v(u(b))+12)) = 8589934593
	K = Fn12400(m, b+32, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+44)) = 16043876
	d = *I(p.Add(a, v(u(l0))+132))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	N = 0
	*I(p.Add(a, v(u(b))+4)) = N
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = O
	g = Fn47013(m, l0, b+8, b+4, b+3, b+2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if g != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(b))+4))
	if h != 0 {
		goto j
	}
	*I(p.Add(a, u(l3))) = 0
	goto d
e:
	Y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11027476
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < Z {
		goto k
	}
	aa = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, aa)
	a = m.M
k:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
f:
	X = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = r
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto e
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 276, 4)))
	e = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	*I(p.Add(a, u(l3))) = e
	if e != 0 {
		goto l
	}
	s = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = s
	Fn46851(m, l0, b+108)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	goto d
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	s = e + V
	goto m
}
func Fn48675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, G, H, x, K, L, N, O, e, q, P, Q, R, S, T, U i
	var V, W, k, y, X, Y, Z, aa, ab, ac, f, r, ad, ae, af, ag i
	var ah, ai, aj, ak, l, z, al, am, an, ao, ap, aq, g, s, ar, as i
	var at, au, av, aw, ax, ay, n, A, az, aA, aB, aC, aD, aE, h, t i
	var aF, aG, aH, aI, aJ, aK, aL, aM, o, d, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, c i
	var a5, a6, a7, a8, a9, ba, C, D, E, F, bb j
	w = 0
	G = Fn47988(m, l1, w, l0+36, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		c = 1
		goto b
	}
	x = 1
	K = Fn47988(m, l1, x, l0+48, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = x
		goto b
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if q == 0 {
		goto g
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	R = P & (Q ^ -1)
	*B(p.Add(a, u(q))) = b(R)
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	k = U
c:
	y = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, j, i) i)(m, k, a5, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = y
		goto b
	}
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if r == 0 {
		goto h
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	af = ad & (ae ^ -1)
	*B(p.Add(a, u(r))) = b(af)
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	l = ai
d:
	z = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, j, i) i)(m, l, a6, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = z
		goto b
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if s == 0 {
		goto i
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	at = ar & (as ^ -1)
	*B(p.Add(a, u(s))) = b(at)
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	n = aw
e:
	A = 1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, n, a7, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = A
		goto b
	}
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if t == 0 {
		goto j
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	aH = aF & (aG ^ -1)
	*B(p.Add(a, u(t))) = b(aH)
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	o = aK
f:
	d = 1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	aP = m.T0[aO].(func(*base.Module, i, j, i) i)(m, o, a8, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		c = d
		goto b
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	aR = Fn47985(m, l1, 6, a9, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		c = d
		goto b
	}
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	aT = Fn47985(m, l1, 7, ba, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		c = d
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	aV = Fn47985(m, l1, 8, C, base.B2i32(C == -1))
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		c = d
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	aX = Fn47985(m, l1, 9, D, base.B2i32(D == 0))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		c = d
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	aZ = Fn47985(m, l1, 10, E, base.B2i32(E == 0))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		c = d
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	a1 = Fn47985(m, l1, 11, F, base.B2i32(F == 0))
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		c = d
		goto b
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	a3 = Fn47985(m, l1, 12, bb, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = a3
b:
	return c
a:
	return 0
g:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if V != 1 {
		k = e
		goto c
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(W)
	k = e
	goto c
h:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aj != 1 {
		l = f
		goto d
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ak)
	l = f
	goto d
i:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ax != 1 {
		n = g
		goto e
	}
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(ay)
	n = g
	goto e
j:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aL != 1 {
		o = h
		goto f
	}
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(aM)
	o = h
	goto f
}
func Fn49789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, G, H, J, K, L, c, s, N, O, P, Q, R, S, T, V i
	var k, A, W, X, Y, Z, aa, ab, d, t, ac, ad, ae, af, ag, ah i
	var ai, aj, l, C, ak, al, am, an, D, ao, ap, E, aq, ar, as, at i
	var au, e, w, av, aw, ax, ay, az, aA, aB, aC, n, o, aD, aE, aF i
	var aG, aH, aI, aJ, aK, f, x, aL, aM, aN, aO, aP, aQ, aR, aS, q i
	var aT, aU, aV, aW, aX, aY, g, y, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var r, a7, a8, a9, ba, h i
	var bb, bc, bd, F, be, bf j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 60, 4)))
	bb = m.T0[H].(func(*base.Module, i) j)(m, z)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if s == 0 {
		goto h
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	P = N & (O ^ -1)
	*B(p.Add(a, u(s))) = b(P)
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	k = S
c:
	A = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, k, bb, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		h = A
		goto b
	}
	bc = j(*U(p.Add(a, v(u(l0))+8)))
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if t == 0 {
		goto i
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	ae = ac & (ad ^ -1)
	*B(p.Add(a, u(t))) = b(ae)
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 48, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	l = ah
d:
	C = 1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, j, i) i)(m, l, bc, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		h = C
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-48)), 0, 4)))
	E = D + ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	bd = m.T0[ar].(func(*base.Module, i) j)(m, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if w == 0 {
		goto j
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ax = av & (aw ^ -1)
	*B(p.Add(a, u(w))) = b(ax)
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	n = aA
e:
	o = 1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = m.T0[aE].(func(*base.Module, i, j, i) i)(m, n, bd, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		h = o
		goto b
	}
	F = j(*U(p.Add(a, v(u(l0))+12)))
	aH = Fn47985(m, l1, 3, F, base.B2i32(F == 4294967295))
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		h = o
		goto b
	}
	be = j(*B(p.Add(a, v(u(l0))+20)))
	aJ = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if x == 0 {
		goto k
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aN = aL & (aM ^ -1)
	*B(p.Add(a, u(x))) = b(aN)
	aO = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 48, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 20, 4)))
	q = aQ
f:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, j, i) i)(m, q, be, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		h = o
		goto b
	}
	bf = j(*I(p.Add(a, v(u(l0))+16)))
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if y == 0 {
		goto l
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	a1 = aZ & (a0 ^ -1)
	*B(p.Add(a, u(y))) = b(a1)
	a2 = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	r = a4
g:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 32, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, j, i) i)(m, r, bf, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = base.B2i32(a9 != 0)
b:
	return h
a:
	return 0
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if T != 1 {
		k = c
		goto c
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(V)
	k = c
	goto c
i:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ai != 1 {
		l = d
		goto d
	}
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(aj)
	l = d
	goto d
j:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aB != 1 {
		n = e
		goto e
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(aC)
	n = e
	goto e
k:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aR != 1 {
		q = f
		goto f
	}
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(aS)
	q = f
	goto f
l:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if a5 != 1 {
		r = g
		goto g
	}
	a6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(a6)
	r = g
	goto g
}
func Fn49794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, b, l, d, n, o, q, r, e, s, t, w, x, y, z i
	var A, C, D, f, E, F, g, G, H, K, L, N, O, P, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, h, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ j
	_, _, _, _, _ = ap, ar, av, aC, aE
	k = m.G0
	c = k - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = b + 8
	n = Fn9639(m, d, 1509473, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, n, 1547706, 15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	aG = m.T0[t].(func(*base.Module, i) j)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn8127(m, q, aG)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9639(m, x, 1536637, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn9639(m, z, 1547912, 19)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	g = f + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aH = m.T0[H].(func(*base.Module, i) j)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn8127(m, C, aH)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9639(m, L, 1536637, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9639(m, O, 1540746, 20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+8))
	U = Fn8119(m, Q, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9639(m, U, 1536772, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9639(m, W, 1542286, 10)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = Fn8119(m, Y, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9639(m, ab, 1536772, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9639(m, ad, 1539880, 9)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+16))
	ai = Fn8117(m, af, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9639(m, ai, 1536772, 2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9639(m, ak, 1541099, 10)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = i(*B(p.Add(a, v(u(l0))+20)))
	ap = Fn8113(m, am, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9639(m, d, 10484, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = 12
	Fn23159(m, c+h, b+h, c+175)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ax {
		goto c
	}
	ay = *I(p.Add(a, u(l1)))
	Fn9058(m, ay)
	a = m.M
c:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = aJ
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	aA = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < aA {
		goto d
	}
	aB = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, aB)
	a = m.M
d:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	aC = Fn8423(m, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn8075(m, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	au = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn23160(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn49862(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, C, D, E, F, G, H, J, g, K, h, j, c, k i
	var b, L, N, O, P, e, Q, R, l, S, T, U, V, W, X, Y i
	var n, Z, aa, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak, al, am i
	var q, an, ao, ap, aq, ar, as, at, au, av, aw, ax, r, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, t, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, w, f, a7, x, y, d i
	_ = a7
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 180, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 1 {
		goto d
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 180, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 2 {
		d = 0
		goto b
	}
d:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 232, 4)))
	g = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == j {
		goto e
	}
	c = h
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	b = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	e = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	l = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 68, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		d = e
		goto b
	}
	X = *I(p.Add(a, u(b)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	n = m.T0[Y].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 200, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = e
		goto b
	}
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	o = m.T0[af].(func(*base.Module, i) i)(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 60, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 30 {
		d = e
		goto b
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	q = m.T0[am].(func(*base.Module, i) i)(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 60, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 24 {
		goto g
	}
	as = *I(p.Add(a, u(b)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 255 {
		goto c
	}
g:
	aw = *I(p.Add(a, u(b)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	r = m.T0[ax].(func(*base.Module, i) i)(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 60, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 27 {
		goto h
	}
	aD = *I(p.Add(a, u(b)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 65535 {
		goto c
	}
h:
	aH = *I(p.Add(a, u(b)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	s = m.T0[aI].(func(*base.Module, i) i)(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 60, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 25 {
		goto i
	}
	aO = *I(p.Add(a, u(b)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 16777215 {
		goto c
	}
i:
	aS = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	t = m.T0[aT].(func(*base.Module, i) i)(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 60, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 26 {
		goto j
	}
	aZ = *I(p.Add(a, u(b)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 32, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto c
	}
j:
	a3 = *I(p.Add(a, u(b)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 72, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		d = e
		goto b
	}
c:
	w = c + 4
	f = *I(p.Add(a, v(u(g))+4))
	a7 = base.B2i32(c == f)
	if c == f {
		goto k
	}
	x = w
l:
	if c == f {
		goto m
	}
	y = w
n:
	if y != j {
		c = x
		goto f
	}
e:
	d = 1
b:
	return d
a:
	return 0
k:
	x = c
	goto l
m:
	y = f
	goto n
}
func Fn50714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, q, t, w, x, y, z, A, n, B, C, E, o i
	var F, G, H, e, J, K, L, N, O, P, Q, R, T, f, U, V i
	var W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba d
	_, _, _, _ = t, y, aV, aX
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	q = c + 8
	t = Fn29411(m, q, 322365)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn41845(m, q, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	o = b + 16
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(o)))
	H = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	a8 = m.T0[af].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a7, a8)
	Fn50683(m, c, g, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ba = m.T0[ar].(func(*base.Module, i) d)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(a9, ba)
	Fn50683(m, c, h, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto l
	}
	az = *I(p.Add(a, u(h)))
	aA = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto m
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aH {
		goto n
	}
	aI = *I(p.Add(a, u(k)))
	aJ = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1019562)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+152)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto o
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aQ {
		goto p
	}
	aR = *I(p.Add(a, u(l)))
	aS = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aX = Fn15197(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn15197(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
b:
	return
e:
	A = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < B {
		goto q
	}
	C = *I(p.Add(a, u(n)))
	E = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
g:
	L = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
d:
	au = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto u
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	aD = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aE {
		goto v
	}
	aF = *I(p.Add(a, u(k)))
	aG = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
o:
	aM = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(l)))
	aP = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn50727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, t, q, w, x, y, z, A, B, n, C, E, F, o i
	var G, H, J, e, K, r, L, N, O, P, Q, R, T, U, f, V i
	var W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, h, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7 j
	var a8, a9, ba, bb d
	_, _, _, _ = w, z, aW, aY
	s = m.G0
	b = s - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	q = c + 8
	w = Fn29411(m, q, 502834)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn41845(m, q, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	o = b + 16
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(o)))
	J = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = l1 + 128
	Fn50683(m, c, e, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	a9 = m.T0[ag].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a8, a9)
	Fn50683(m, c, g, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 4)))
	bb = m.T0[as].(func(*base.Module, i) d)(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(ba, bb)
	Fn50683(m, c, h, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto l
	}
	aA = *I(p.Add(a, u(h)))
	aB = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020507)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn50683(m, c, k, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aI {
		goto n
	}
	aJ = *I(p.Add(a, u(k)))
	aK = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1020548)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto p
	}
	aS = *I(p.Add(a, u(l)))
	aT = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aY = Fn15197(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aV = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn15197(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
b:
	return
e:
	B = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < C {
		goto q
	}
	E = *I(p.Add(a, u(n)))
	F = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto r
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
i:
	X = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto s
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
c:
	aj = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto t
	}
	al = *I(p.Add(a, u(g)))
	am = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
d:
	av = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aw {
		goto u
	}
	ax = *I(p.Add(a, u(h)))
	ay = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
m:
	aE = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aF {
		goto v
	}
	aG = *I(p.Add(a, u(k)))
	aH = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
o:
	aN = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aO {
		goto w
	}
	aP = *I(p.Add(a, u(l)))
	aQ = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
}
func Fn50730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, q, t, w, x, y, z, A, n, B, C, E, o i
	var F, G, H, e, J, K, L, N, O, P, Q, R, T, f, U, V i
	var W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba d
	_, _, _, _ = t, y, aV, aX
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	q = c + 8
	t = Fn29411(m, q, 502834)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn41845(m, q, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	o = b + 16
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(o)))
	H = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	a8 = m.T0[af].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a7, a8)
	Fn50683(m, c, g, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ba = m.T0[ar].(func(*base.Module, i) d)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(a9, ba)
	Fn50683(m, c, h, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto l
	}
	az = *I(p.Add(a, u(h)))
	aA = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020507)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto m
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aH {
		goto n
	}
	aI = *I(p.Add(a, u(k)))
	aJ = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1020486)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+152)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto o
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aQ {
		goto p
	}
	aR = *I(p.Add(a, u(l)))
	aS = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aX = Fn15197(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn15197(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
b:
	return
e:
	A = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < B {
		goto q
	}
	C = *I(p.Add(a, u(n)))
	E = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
g:
	L = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
d:
	au = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto u
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	aD = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aE {
		goto v
	}
	aF = *I(p.Add(a, u(k)))
	aG = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
o:
	aM = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(l)))
	aP = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn50733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, q, t, w, x, y, z, A, n, B, C, E, o i
	var F, G, H, e, J, K, L, N, O, P, Q, R, T, f, U, V i
	var W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba d
	_, _, _, _ = t, y, aV, aX
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	q = c + 8
	t = Fn29411(m, q, 502834)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn41845(m, q, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	o = b + 16
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(o)))
	H = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	a8 = m.T0[af].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a7, a8)
	Fn50683(m, c, g, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ba = m.T0[ar].(func(*base.Module, i) d)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(a9, ba)
	Fn50683(m, c, h, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto l
	}
	az = *I(p.Add(a, u(h)))
	aA = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020507)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto m
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aH {
		goto n
	}
	aI = *I(p.Add(a, u(k)))
	aJ = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1020486)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+152)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto o
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aQ {
		goto p
	}
	aR = *I(p.Add(a, u(l)))
	aS = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aX = Fn15197(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn15197(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
b:
	return
e:
	A = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < B {
		goto q
	}
	C = *I(p.Add(a, u(n)))
	E = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
g:
	L = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
d:
	au = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto u
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	aD = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aE {
		goto v
	}
	aF = *I(p.Add(a, u(k)))
	aG = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
o:
	aM = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(l)))
	aP = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn50763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, q, t, w, x, y, z, A, n, B, C, E, o i
	var F, G, H, e, J, K, L, N, O, P, Q, R, T, f, U, V i
	var W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba d
	_, _, _, _ = t, y, aV, aX
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	q = c + 8
	t = Fn29411(m, q, 443136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn41845(m, q, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	o = b + 16
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(o)))
	H = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	a8 = m.T0[af].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a7, a8)
	Fn50683(m, c, g, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ba = m.T0[ar].(func(*base.Module, i) d)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(a9, ba)
	Fn50683(m, c, h, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto l
	}
	az = *I(p.Add(a, u(h)))
	aA = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020548)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+152)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto m
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aH {
		goto n
	}
	aI = *I(p.Add(a, u(k)))
	aJ = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1018801)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto o
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aQ {
		goto p
	}
	aR = *I(p.Add(a, u(l)))
	aS = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aX = Fn15197(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn15197(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
b:
	return
e:
	A = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < B {
		goto q
	}
	C = *I(p.Add(a, u(n)))
	E = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
g:
	L = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
d:
	au = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto u
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	aD = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aE {
		goto v
	}
	aF = *I(p.Add(a, u(k)))
	aG = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
o:
	aM = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(l)))
	aP = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn50771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, t, q, w, x, y, z, A, B, n, C, E, F, o i
	var G, H, J, e, K, r, L, N, O, P, Q, R, T, U, f, V i
	var W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, h, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7 j
	var a8, a9, ba, bb d
	_, _, _, _ = w, z, aW, aY
	s = m.G0
	b = s - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	q = c + 8
	w = Fn29411(m, q, 502834)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn41845(m, q, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	o = b + 16
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(o)))
	J = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = l1 + 128
	Fn50683(m, c, e, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	a9 = m.T0[ag].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a8, a9)
	Fn50683(m, c, g, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < an {
		goto k
	}
	ao = *I(p.Add(a, u(g)))
	ap = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 24, 4)))
	bb = m.T0[as].(func(*base.Module, i) d)(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(ba, bb)
	Fn50683(m, c, h, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto l
	}
	aA = *I(p.Add(a, u(h)))
	aB = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020507)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn50683(m, c, k, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto m
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aI {
		goto n
	}
	aJ = *I(p.Add(a, u(k)))
	aK = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1020548)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto p
	}
	aS = *I(p.Add(a, u(l)))
	aT = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aY = Fn15197(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aV = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn15197(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
b:
	return
e:
	B = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < C {
		goto q
	}
	E = *I(p.Add(a, u(n)))
	F = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto r
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
i:
	X = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto s
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
c:
	aj = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto t
	}
	al = *I(p.Add(a, u(g)))
	am = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
d:
	av = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aw {
		goto u
	}
	ax = *I(p.Add(a, u(h)))
	ay = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
m:
	aE = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aF {
		goto v
	}
	aG = *I(p.Add(a, u(k)))
	aH = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
o:
	aN = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aO {
		goto w
	}
	aP = *I(p.Add(a, u(l)))
	aQ = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
}
func Fn50783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, q, t, w, x, y, z, A, n, B, C, E, o i
	var F, G, H, e, J, K, L, N, O, P, Q, R, T, f, U, V i
	var W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba d
	_, _, _, _ = t, y, aV, aX
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	q = c + 8
	t = Fn29411(m, q, 543742)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn41845(m, q, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	o = b + 16
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(o)))
	H = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020530)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020539)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn50683(m, c, f, l1+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	g = Fn9646(m, b+16, 1020523)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	a8 = m.T0[af].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(a7, a8)
	Fn50683(m, c, g, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
k:
	h = Fn9646(m, b+16, 1020516)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ba = m.T0[ar].(func(*base.Module, i) d)(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(a9, ba)
	Fn50683(m, c, h, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto l
	}
	az = *I(p.Add(a, u(h)))
	aA = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
l:
	k = Fn9646(m, b+16, 1020507)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn50683(m, c, k, l1+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto m
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aH {
		goto n
	}
	aI = *I(p.Add(a, u(k)))
	aJ = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
n:
	l = Fn9646(m, b+16, 1020486)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn50683(m, c, l, l1+152)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto o
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aQ {
		goto p
	}
	aR = *I(p.Add(a, u(l)))
	aS = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
p:
	Fn29412(m, l0, c+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aX = Fn15197(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn15197(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
b:
	return
e:
	A = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = b + 16
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < B {
		goto q
	}
	C = *I(p.Add(a, u(n)))
	E = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
g:
	L = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto r
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
i:
	W = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto t
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
d:
	au = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto u
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	aD = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aE {
		goto v
	}
	aF = *I(p.Add(a, u(k)))
	aG = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
o:
	aM = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(l)))
	aP = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
}
func Fn52081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var w u
	a := m.M
	var f, ak, S, g, T, x, y, k, z, al, am, V, W, l, A, C i
	var an, q, c, ao, ap, r, X, Y, aq, ar, as, at, au, av, aw, ax i
	var D, ay, az, aA, aB, aC, h, E, aD, aE, Z, aF, n, aG, F, aH i
	var aI, aJ, G, H, aK, aL, aM, aN, aO, K, aP, aa, s, ab, L, aQ i
	var ac, o, aR, N, aS, aT, aU, O, P, aV, aW, aX, aY, ad, ae, Q i
	var aZ, t, R, a0, af, d, a1, ag i
	var a2, e, a3, ah, ai, aj, a4, a5, a6, a7 j
	_, _, _, _, _, _, _, _, _, _, _, _ = ao, aq, as, ax, aB, aC, aI, aL, aM, aT, aW, aX
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	ak = *I(p.Add(a, v(u(l0))+20))
	S = *I(p.Add(a, v(u(l0))+16))
	g = ak - S
	if g == 0 {
		T = l1
		x = l2
		goto k
	}
	if g == 0 {
		goto l
	}
	base.MemoryCopy(m, l1, S, g)
l:
	T = l1 + g
	x = l2 - g
k:
	if x == 0 {
		goto d
	}
	y = T
	k = x
	z = g
m:
	a2 = *J(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+20))
	am = *I(p.Add(a, v(u(l0))+24))
	e = a2 + base.I64_extend_i32_s(al-am)
	V = 4095
	W = base.I32_wrap_i64(e) & V
	l = (k+W+V)&-4096 - W
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if u(A) < u(l) {
		goto n
	}
	C = (A-l)&-4096 + l
o:
	an = *I(p.Add(a, v(u(l0))+96))
	if an == 4 {
		q = C
		goto p
	}
	a3 = *J(p.Add(a, v(u(l0))+8))
	ah = a3 - e
	ai = base.I64_extend_i32_u(C)
	if v(ah) < v(ai) {
		goto q
	}
	aj = ai
r:
	q = base.I32_wrap_i64(aj)
p:
	if q == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+84))
	ao = Fn9546(m, c)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	r = ap + -1
	*I(p.Add(a, v(u(c))+156)) = r
	X = *I(p.Add(a, v(u(c))+144))
	if X == 0 {
		goto s
	}
	if l0 != X {
		goto t
	}
	Y = 1
	if r == 0 {
		h = Y
		goto a
	}
u:
	aq = Fn9522(m, c+80, c)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+156))
	if ar != 0 {
		goto u
	}
	h = Y
a:
	if h == 0 {
		goto v
	}
	E = 0
	aD = *I(p.Add(a, v(u(l0))+132))
	if aD < E {
		s = E
		ab = E
		goto e
	}
	aE = i(*B(p.Add(a, v(u(l0))+140)))
	if aE != 1 {
		goto f
	}
	Z = 0
	a6 = Fn52078(m, l0, e, Z, Z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto g
	}
	if a6 != -1 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+144)) = -1
	n = *I(p.Add(a, v(u(l0))+84))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	*I(p.Add(a, v(u(n))+156)) = aG
	F = n + 28
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if aH != 0 {
		goto w
	}
	aI = Fn9521(m, F, -1)
	a = m.M
x:
	aM = Fn9550(m, n)
	a = m.M
	return 1
b:
	*I(p.Add(a, v(u(l0))+144)) = z
	return 1
d:
	return 0
n:
	C = l - (l-A+4095)&-4096
	goto o
q:
	aj = ah
	goto r
h:
	a0 = 0
	*B(p.Add(a, v(u(l0))+140)) = b(a0)
	*I(p.Add(a, v(u(l0))+16)) = R
	af = 1
	if u(t+af) <= u(af) {
		goto b
	}
	if u(t) < u(k) {
		goto y
	}
	d = k
z:
	if d == 0 {
		goto A
	}
	base.MemoryCopy(m, y, R, d)
A:
	a1 = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = a1 + d
	ag = k - d
	if ag != 0 {
		y = y + d
		k = ag
		z = d + z
		goto m
	}
	goto d
v:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4)))
	*I(p.Add(a, v(u(l0))+144)) = ad
	ae = *I(p.Add(a, v(u(f))+152))
	*I(p.Add(a, v(u(l0))+20)) = ae
	a7 = *J(p.Add(a, v(u(f))+136))
	*J(p.Add(a, u(l0))) = a7
	Q = *I(p.Add(a, v(u(l0))+24))
	if ad != -1 {
		goto B
	}
	aZ = 0
	*B(p.Add(a, v(u(l0))+140)) = b(aZ)
	*I(p.Add(a, v(u(l0))+16)) = Q
	goto b
c:
	aC = Fn9550(m, c)
	a = m.M
	h = 0
	goto a
s:
	D = 1
	if r == 0 {
		h = D
		goto a
	}
C:
	ay = *I(p.Add(a, v(u(c))+152))
	if ay == 0 {
		goto D
	}
	a5 = *J(p.Add(a, v(u(c))+136))
	if v(e) <= v(a5) {
		goto c
	}
	az = *I(p.Add(a, v(u(c))+156))
	if az == 0 {
		h = D
		goto a
	}
E:
	aB = Fn9522(m, c+28, c)
	a = m.M
	goto C
t:
	if r != 0 {
		goto i
	}
	as = Fn9517(m, c+80)
	a = m.M
i:
	at = *I(p.Add(a, v(u(c))+152))
	if at == 0 {
		goto F
	}
	a4 = *J(p.Add(a, v(u(c))+136))
	if v(e) <= v(a4) {
		goto c
	}
	au = *I(p.Add(a, v(u(c))+144))
	if au == 0 {
		goto j
	}
G:
	ax = Fn9522(m, c+28, c)
	a = m.M
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	aw = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, v(u(c))+152)) = aw
	goto c
F:
	av = *I(p.Add(a, v(u(c))+144))
	if av != 0 {
		goto G
	}
	goto j
D:
	aA = *I(p.Add(a, v(u(c))+156))
	if aA == 0 {
		h = D
		goto a
	}
	goto E
e:
	*J(p.Add(a, u(l0))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 8))) = e
	if s == q {
		goto H
	}
	L = s
I:
	*I(p.Add(a, v(u(l0))+144)) = L
	aQ = *I(p.Add(a, v(u(l0))+24))
	ac = aQ + ab
	*I(p.Add(a, v(u(l0))+20)) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4))) = L
	*I(p.Add(a, v(u(f))+152)) = ac
	o = *I(p.Add(a, v(u(l0))+84))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 4)))
	*I(p.Add(a, v(u(o))+156)) = aR
	N = o + 28
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if aS != 0 {
		goto J
	}
	aT = Fn9521(m, N, -1)
	a = m.M
K:
	aX = Fn9550(m, o)
	a = m.M
	aY = *I(p.Add(a, v(u(l0))+24))
	t = s
	R = aY
	goto h
f:
	aN = *I(p.Add(a, v(u(l0))+24))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	K = Fn52088(m, l0, aN, q, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	if K == -1 {
		goto L
	}
	aa = K
M:
	s = K
	ab = aa
	goto e
g:
	return 0
w:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if aJ == 0 {
		goto N
	}
	G = n + 36
O:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(H), base.Ui32(H+1)))
	if H != aK {
		goto O
	}
	aL = Fn9368(m, G, 2147483647)
	a = m.M
N:
	goto x
L:
	aa = 0
	goto M
H:
	L = 0
	goto I
J:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	if aU == 0 {
		goto P
	}
	O = o + 36
Q:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), base.Ui32(P), base.Ui32(P+1)))
	if P != aV {
		goto Q
	}
	aW = Fn9368(m, O, 2147483647)
	a = m.M
P:
	goto K
B:
	t = ae - Q
	R = Q
	goto h
y:
	d = t
	goto z
}
func Fn52127(m *base.Module, l0 int32) {
	a := m.M
	var O, P, c, e, Q, R, h, C, S, T, y, j, b, z, A, U i
	var V, D, W, l, X, Y, n, o, E, Z, q, G, d, r, s, t i
	var aa, g, w, ab, ac, ad, ae, af, x, B, H, J, K, ag, L, ah i
	var ai, N, aj, ak i
	var al f
	_ = Q
	if l0 == 1 {
		c = 2
		goto c
	}
	if l0&(l0+-1) != 0 {
		goto h
	}
	c = l0
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18399552, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto b
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18399568, 4)))
	al = *F(p.Add(a, base.MemoryEA(m, 0, 18399572, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(R), al)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	C = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	y = C
l:
	if u(y) < u(c) {
		goto m
	}
	j = y
n:
	if u(e) <= u(j) {
		goto b
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	z = b << 2
	A = Fn52206(m, z, 1040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A == 0 {
		goto q
	}
	V = 0
	D = *I(p.Add(a, k[33]))
	*I(p.Add(a, k[33])) = A
	if D == V {
		l = A
		goto r
	}
	Fn9058(m, D)
	a = m.M
	W = *I(p.Add(a, k[33]))
	l = W
r:
	X = 0
	*I(p.Add(a, k[34])) = b
	if z == X {
		goto s
	}
	base.MemoryFill(m, l, i(0), z)
s:
	Y = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18399560, 4)))
	if n == Y {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = base.I32_popcnt(b)
	if 1 < u(E) {
		goto t
	}
	q = o & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l+q<<2)), 0, 4))) = 18399560
	G = *I(p.Add(a, u(n)))
	if G == 0 {
		goto b
	}
	d = G
	r = n
	s = q
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(E) {
		goto v
	}
	g = t & (b + -1)
f:
	if g != s {
		goto w
	}
	x = d
	B = s
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if H != 0 {
		d = H
		r = x
		s = B
		goto u
	}
b:
	return
h:
	O = Fn7927(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = O
		goto c
	}
a:
	return
q:
	N = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	L = Fn9036(m, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *I(p.Add(a, k[33]))
	*I(p.Add(a, k[33])) = J
	if K == J {
		goto x
	}
	Fn9058(m, K)
	a = m.M
x:
	ag = 0
	*I(p.Add(a, k[34])) = ag
	goto b
d:
	S = Fn7927(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
	goto l
j:
	C = h
	goto k
m:
	j = c
	goto n
t:
	if u(o) < u(b) {
		q = o
		goto e
	}
	Z = base.I32_rem_u_s(o, b)
	q = Z
	goto e
v:
	if u(t) < u(b) {
		g = t
		goto f
	}
	aa = base.I32_rem_u_s(t, b)
	g = aa
	goto f
w:
	w = l + g<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if ab == 0 {
		*I(p.Add(a, u(w))) = r
		x = d
		B = g
		goto g
	}
	ac = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ac
	ad = *I(p.Add(a, u(w)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(d))) = ae
	af = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = d
	x = r
	B = s
	goto g
}
func Fn54359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var Q, c, r, R, S, s, T, U, V, t, g, W, w, X, k, l i
	var x, y, Y, z, A, Z, C, aa, ab, D, d, n, ac, E, o, ad i
	var ae, F, af, G, e, K, L, N, ag, ah, f, O, ai, q, P, aj i
	var ak, al, am j
	_ = T
	Q = m.G0
	c = Q - 464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 452, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4))) = 4
	*I(p.Add(a, u(l4))) = l0
	*I(p.Add(a, v(u(c))+48)) = 100
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	R = *I(p.Add(a, v(u(l0))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	s = i(u(S)>>1) & 15
	if s != 0 {
		goto d
	}
	ak = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+40)) = ak
e:
	*I(p.Add(a, v(u(c))+32)) = r
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = w
	*I(p.Add(a, v(u(c))+456)) = w
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(c))+36)) = X
	switch l3 + -1 {
	case 0:
		goto f
	case 1:
		k = 3
		goto b
	default:
	}
	k = l3
b:
	l = -1
	x = k
	y = c + 48
g:
	*I(p.Add(a, v(u(c))+28)) = l6
	*I(p.Add(a, v(u(c))+24)) = l5
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	al = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = al
	z = 8
	A = Fn53750(m, c+32, c+40, z, 0, Y, c+z, l7, l8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l != -1 {
		d = l
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 64, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 65, 1))))
	D = aa<<8 | ab
	*I(p.Add(a, v(u(l4))+36)) = D + 1
	d = D
h:
	if d != 0 {
		goto i
	}
	n = l3
j:
	Fn57696(m, A, l0, l2, n, c+460, c+456, l4+4, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l1 == d {
		goto k
	}
	*I(p.Add(a, v(u(c))+20)) = 1825
	*I(p.Add(a, v(u(c))+16)) = 507200
	E = *I(p.Add(a, v(u(l4))+8))
	am = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = am
	o = Fn59087(m, E, l0, y, -1, c, c+452)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	F = ae + -1
	if F != 0 {
		goto l
	}
	G = 0
m:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E+G)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = r
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, v(u(c))+36)) = e<<(uint(K)%32) | e&L<<(uint(N)%32) | (i(u(e)>>(uint(N)%32))&L | i(u(e)>>(uint(K)%32)))
	l = d + -1
	x = n
	y = o
	goto g
d:
	*I(p.Add(a, v(u(c))+40)) = i(512) << (uint(s) % 32) & 130048
	T = 0
	U = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	t = (U | V<<16) & 131071
	if t != 0 {
		goto n
	}
	g = 147456
o:
	*H(p.Add(a, v(u(c))+44)) = h(g)
	W = i(u(g) >> 16)
	*B(p.Add(a, v(u(c))+46)) = b(W)
	goto e
n:
	g = t | 131072
	goto o
f:
	k = 4
	goto b
k:
	ag = *I(p.Add(a, v(u(c))+456))
	*I(p.Add(a, v(u(l4))+48)) = ag
	ah = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(l4))+40)) = ah
	f = *I(p.Add(a, v(u(c))+452))
	if f == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	q = O
p:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn59057(m, f, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if P != 0 {
		q = P
		goto p
	}
c:
	m.G0 = c + 464
	return
a:
	return
i:
	n = x
	goto j
l:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o+F<<2)), 8, 4)))
	G = af & 268435455
	goto m
}
func Fn55445(m *base.Module, l0 int32) {
	a := m.M
	var w, b, x, y, k, z, A, c, B, l, C, D, E, F, f, G i
	var H, J, K, L, N, O, P, Q, n, R, T, U, V, o, W, X i
	var Y, Z, aa, ab, ac, q, ad, ae, d, af, r, ag, ah, ai, aj, g i
	var ak, al, am, an, ao, ap, aq, ar, as, s, at, au, av, e, aw, t i
	var ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO j
	_, _, _, _, _, _, _, _, _, _, _, _ = C, H, L, ag, al, ao, aq, ax, aC, aF, aH, aJ
	w = m.G0
	b = w - 176
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if y < 0 {
		goto f
	}
	k = l0
g:
	z = Fn57587(m, k, 0, b+172)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	c = Fn52838(m, b+20, 1, 11976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	l = c + 4
	C = Fn9639(m, l, 1549282, 34)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	F = i(*S(p.Add(a, v(u(l0))+11)))
	if F < 0 {
		goto i
	}
	f = l0
j:
	G = Fn9478(m, f)
	a = m.M
	H = Fn9639(m, l, f, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	aJ = Fn59015(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if O != 6 {
		goto k
	}
	*I(p.Add(a, v(u(b))+16)) = 11162564
	*I(p.Add(a, v(u(b))+12)) = 23426
	P = *I(p.Add(a, u(l0)))
	Q = i(*S(p.Add(a, v(u(l0))+11)))
	if Q < 0 {
		goto l
	}
	n = l0
m:
	R = Fn57597(m, n, b+4, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto n
	}
	as = *I(p.Add(a, v(u(b))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if s == 0 {
		goto o
	}
	at = *I(p.Add(a, v(u(b))+4))
	m.T0[s].(func(*base.Module, i))(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto p
	}
o:
	if R != 0 {
		goto b
	}
	e = Fn52838(m, b+20, 1, 11976)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	t = e + 4
	ax = Fn9639(m, t, 1548893, 27)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = *I(p.Add(a, u(l0)))
	aA = i(*S(p.Add(a, v(u(l0))+11)))
	if aA < 0 {
		goto q
	}
	h = l0
r:
	aB = Fn9478(m, h)
	a = m.M
	aC = Fn9639(m, t, h, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	aH = Fn59015(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
f:
	k = x
	goto g
a:
	return
c:
	K = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn59015(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
i:
	f = E
	goto j
k:
	Z = Fn55447(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *I(p.Add(a, u(l0)))
	ac = i(*S(p.Add(a, v(u(l0))+11)))
	if ac < 0 {
		goto s
	}
	q = l0
t:
	ad = Fn9218(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	d = Fn52838(m, b+20, 1, 11976)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	r = d + 4
	ag = Fn9639(m, r, 1549349, 22)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	ai = *I(p.Add(a, u(l0)))
	aj = i(*S(p.Add(a, v(u(l0))+11)))
	if aj < 0 {
		goto u
	}
	g = l0
v:
	ak = Fn9478(m, g)
	a = m.M
	al = Fn9639(m, r, g, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	aq = Fn59015(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
n:
	U = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if o == 0 {
		goto w
	}
	W = *I(p.Add(a, v(u(b))+4))
	m.T0[o].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto x
	}
w:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
l:
	n = P
	goto m
x:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	q = ab
	goto t
e:
	an = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn59015(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
u:
	g = ai
	goto v
p:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = Fn59015(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
q:
	h = az
	goto r
}
func Fn56218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, e, ak, C, D, E, o, q, al, c, am, an, ao, ap, aq, ar i
	var F, as, G, at, K, au, g, r, av, aw, L, N, ax, ay, O, P i
	var az, s, t, aA, Q, h, d, aB, aC, R, aD, S, aE, T, w, aF i
	var aG, aH, U, aI, V, aJ, W, aK, X, f, aL, x, k, Y, Z, aa i
	var aM, aN, ab, aO, aP, y, ac, aQ, aR, ad, z, ae, l, n, A, aS i
	var aT, aU, aV, aW, aX, aY, aZ, af, ag, ah, a0, a1, a2, a3, a4, a5 i
	var a6, a7, ai i
	var a8 j
	_ = ao
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 364, 4)))
	if C == 0 {
		goto h
	}
	D = l3 + 12
	E = 0
	o = E
	q = E
i:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(al+o)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 136, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 64, 4)))
	F = ar + q*24
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if as&64 == 0 {
		goto j
	}
	G = -1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	K = at & 1023
	if K == 0 {
		h = G
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	g = au
	r = 0
k:
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 2))))
	if av&4095 != 0 {
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aw != F {
		goto e
	}
	d = r
f:
	if d == -1 {
		goto c
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if aB&4 == 0 {
		w = d
		goto l
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	R = aC + d*12
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 4)))
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 2))))
	if aE&4095 != 0 {
		goto m
	}
	T = S & 32767
n:
	w = T
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 156
	*I(p.Add(a, v(u(e))+8)) = 340804
	a8 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = a8
	Fn57954(m, l2, l3, w, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+w<<2)), 0, 4)))
	if aG&1073741824 != 0 {
		goto c
	}
	aH = *I(p.Add(a, v(u(l2))+44))
	U = aH & 67108864
	if U == 0 {
		f = d
		goto o
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	V = aI + d*12
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 2))))
	if aK&4095 != 0 {
		goto p
	}
	X = W & 32767
q:
	f = X
o:
	if f != 0 {
		goto r
	}
	x = 0
s:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(D+f<<2)), 0, 4)))
	if 0 <= k {
		goto t
	}
	ad = -1
u:
	z = ad
	ae = l1 + x
v:
	if z == -1 {
		goto c
	}
	l = z
	n = ae
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if A == 0 {
		goto w
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aU = aS & (aT ^ -1)
	*B(p.Add(a, u(A))) = b(aU)
g:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+d*12)), 0, 4)))
	Fn56219(m, aY, n, l, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
x:
	ai = q + 1
	if C != ai {
		o = o + 4
		q = ai
		goto i
	}
h:
	m.G0 = e + 16
	return
b:
	return
c:
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ag == af {
		goto y
	}
	ah = ag + af
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	a2 = a0 | a1
	*B(p.Add(a, u(ah))) = b(a2)
z:
	goto x
A:
	d = t
	goto f
a:
	d = h
	goto f
j:
	N = -1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if ay&4 != 0 {
		goto B
	}
	O = 10
C:
	P = i(u(ax)>>(uint(O)%32)) & 1023
	if P == 0 {
		h = N
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	s = az
	t = 0
D:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if F != aA {
		goto E
	}
	goto A
e:
	L = r + 1
	if K != L {
		g = g + 12
		r = L
		goto k
	}
	h = G
	goto a
B:
	O = 20
	goto C
F:
	h = N
	goto a
E:
	Q = t + 1
	if P != Q {
		s = s + 12
		t = Q
		goto D
	}
	goto F
m:
	T = i(u(S) >> 16)
	goto n
p:
	X = i(u(W) >> 16)
	goto q
r:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8+f<<2)), 0, 4)))
	x = aL & 268435455
	goto s
t:
	if k&536870912 != 0 {
		goto G
	}
	Y = 0
	if k&268435456 != 0 {
		l = Y
		n = Y
		goto d
	}
	Z = 0
	aa = k&268435455 - x
	switch aa + 5 {
	case 0:
		l = Z
		n = Z
		goto d
	default:
		ad = aa
		goto u
	case 3:
	}
G:
	if U == 0 {
		ab = f
		goto H
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM+f<<1)), 0, 2))))
	ab = aN
H:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+ab*12)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if y == 0 {
		ac = 0
		l = ac
		n = ac
		goto d
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = aR
	ae = aQ
	goto v
w:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if aV != 1 {
		goto g
	}
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(aW)
	goto g
y:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if a3 != 1 {
		goto I
	}
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(a4)
	a5 = m.G1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+384)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = a7
I:
	goto z
}
func Fn56268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, d, C, D, E, F, l, q, G, H, K, L, r, N, e, s i
	var t, O, P, f, Q, g, R, S, T, U, w, V, W, X, Y, c i
	var Z, aa, ab, ac, ad, x, ae, af, ag, n, ah, o, y, ai, aj, z i
	var ak, al i
	var h j
	_ = af
	A = m.G0
	d = A - 16
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		o = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if G == 0 {
		goto d
	}
	H = i(*B(p.Add(a, v(u(l))+16)))
	if H&96 == 0 {
		goto e
	}
d:
	Fn52891(m, l0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	Fn52817(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+32))
	N = *I(p.Add(a, v(u(l0))+504))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	if t != 0 {
		f = t
		goto g
	}
f:
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	f = P
g:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	Fn14679(m, f, 0, r, g+8)
	a = m.M
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if R != 0 {
		goto c
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1442, 1))))
	if S&24 == 0 {
		goto c
	}
	Fn14679(m, f, 1, r, g+8)
	a = m.M
c:
	T = 1
	*B(p.Add(a, v(u(e))+225)) = b(T)
	m.G0 = g + 16
	Fn58913(m, e, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = Fn9055(m, 44)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	X = Fn54956(m, w, W, e, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 496, 4))) = X
	c = Fn9055(m, 33000)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	h = 0
	*J(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, u(c))) = l4
	*J(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = h
	base.MemoryFill(m, c+68, i(0), i(16384))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16452, 4))) = 2048
	base.MemoryFill(m, c+16456, i(0), i(16392))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32848, 4))) = 2048
	base.MemoryFill(m, c+32852, i(0), i(129))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32992, 8))) = 0
	*J(p.Add(a, v(u(c))+v(k[35]))) = 10
	aa = *I(p.Add(a, v(u(l0))+504))
	ab = Fn56347(m, c, aa, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 10 {
		goto j
	}
	o = c
b:
	m.G0 = d + 16
	return o
i:
	z = Fn9036(m, 4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9706628
	Fn9040(m, z, 9706744, 3542)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = Fn9036(m, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9706628
	Fn9040(m, y, 9706744, 3542)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	ad = *I(p.Add(a, v(u(q))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 439709
	*I(p.Add(a, u(d))) = ad
	x = 0
	Fn52178(m, 4152, x, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn56269(m, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+16))
	if n == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+20)) = n
	Fn9058(m, n)
	a = m.M
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c + 4
	Fn56270(m, d+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	o = x
	goto b
}
func Fn56885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, S, T, V, W, f, r, X, Y, Z, g, aa, h, ab, ac i
	var s, t, ad, w, ae, x, l, y, z, A, C, D, d, e, af, ag i
	var E, n, F, G, ah, ai, aj, ak, al, am, an, ao, ap, H, K, L i
	var N, O, aq, P, Q, ar, as, at, o, q, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD j
	_, _ = ak, ar
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 62
	*I(p.Add(a, v(u(c))+24)) = 508227
	aA = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aA
	T = Fn56865(m, S+64, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+516)), 0, 4))) = T
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f != 0 {
		goto d
	}
	r = *I(p.Add(a, k[36]))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 98424, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = X
	h = r
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(4), 4)))))
	if u(ac) <= u(f) {
		o = 0
		q = h
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = 97
	*I(p.Add(a, v(u(c))+24)) = 508227
	s = f & 511
	t = h + s*96 + 72
	*I(p.Add(a, v(u(c))+20)) = t
	aB = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = aB
	Fn52839(m, t, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = *I(p.Add(a, v(u(l1))+4))
	l = 9
	y = (ae - x) >> (uint(l) % 32) & 67108856
	*I(p.Add(a, v(u(c))+28)) = y
	z = w & 511
	*I(p.Add(a, v(u(c))+24)) = x + y*z
	A = -1
	C = Fn56886(m, c+24, i(u(w)>>(uint(l)%32)))
	a = m.M
	D = C<<(uint(l)%32) | z
	if C == A {
		goto f
	}
	d = D
g:
	*I(p.Add(a, v(u(l0))+16)) = d
	e = *I(p.Add(a, u(l1)))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	if u(af) <= u(d) {
		N = e
		O = d
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ag+d<<2)), 0, 4)))
	if E == 0 {
		H = e
		K = D
		goto i
	}
	n = E
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	m.T0[ah].(func(*base.Module, i, i))(m, G, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto k
	}
	am = *I(p.Add(a, u(l2)))
	an = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(an)
	if F != 0 {
		n = F
		goto j
	}
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, v(u(l0))+16))
	H = ao
	K = ap
i:
	L = K + 512
	*I(p.Add(a, v(u(l0))+16)) = L
	N = H
	O = L
h:
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(4), 4)))))
	if u(O) < u(aq) {
		Q = 1
		goto l
	}
	P = s + 1
	*I(p.Add(a, v(u(l0))+16)) = P
	Q = base.B2i32(P != 512)
l:
	ar = Fn56864(m, c+20)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, k[36]))
	o = Q
	q = at
c:
	Fn56866(m, q+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto m
	}
	m.G0 = c + 32
	return o
b:
	return 0
a:
	aw = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, ax+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto n
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
d:
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, k[36]))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 98424, 4)))
	if Z != aa {
		o = Y
		q = g
		goto c
	}
	h = g
	goto e
f:
	d = A
	goto g
k:
	aj = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn56864(m, c+20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, s, S, T, c, t, V, W, w, X, Y, x, e, y, Z i
	var aa, ab, z, g, l, A, ac, ad, C, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD i
	var n, aE, o, q, D, f, d, E, h, F, G, H, K, L, N, O j
	var r, aF, P, Q, aG, aH j
	_, _, _ = as, ax, az
	R = m.G0
	b = R - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 689
	*I(p.Add(a, v(u(b))+108)) = 505535
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aE = *J(p.Add(a, v(u(b))+108))
	*J(p.Add(a, v(u(b))+40)) = aE
	s = Fn54415(m, b+116, b+40, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *J(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 98408, 4)))
	Fn52871(m, b+56, V+16, b+127)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	w = b + 16
	q = *J(p.Add(a, v(u(b))+64))
	D = 0
	f = 4294967295
	d = 32
	E = j(v(o) >> (uint(d) % 64))
	h = o&f*1048577 + E ^ 1653893711
	F = j(v(h) >> (uint(d) % 64))
	G = j(v(q) >> (uint(d) % 64))
	H = h & f
	K = q & f
	L = H * K
	N = j(v(L)>>(uint(d)%64)) + H*G
	O = N&f + F*K
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = D*q + D*h + F*G + j(v(N)>>(uint(d)%64)) + j(v(O)>>(uint(d)%64))
	*J(p.Add(a, u(w))) = O<<(uint(d)%64) | L&f
	X = *I(p.Add(a, v(u(t))+v(k[37])))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	r = *J(p.Add(a, v(u(b))+56))
	aF = *J(p.Add(a, v(u(b))+24))
	P = h - r*aF
	if v(P) < v(r) {
		goto e
	}
	Q = r
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y+base.I32_wrap_i64(P-Q)<<2)), 0, 4)))
	if x == 0 {
		goto g
	}
	e = x
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if Z != base.I32_wrap_i64(o) {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aa != base.I32_wrap_i64(E) {
		goto c
	}
	ab = *I(p.Add(a, u(e)))
	if ab == c {
		goto d
	}
c:
	if y != 0 {
		e = y
		goto h
	}
g:
	*J(p.Add(a, v(u(b))+96)) = n&4294967295*1048577 + j(v(n)>>32) ^ 1653893711
	z = 0
	*I(p.Add(a, v(u(b))+88)) = z
	*J(p.Add(a, v(u(b))+80)) = n
	*I(p.Add(a, v(u(b))+72)) = l1
	*I(p.Add(a, v(u(b))+64)) = 16386
	*J(p.Add(a, v(u(b))+56)) = 0
	g = b + 56
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if l&24576 == z {
		goto i
	}
	if l&8192 != 0 {
		goto j
	}
	A = 1
k:
	C = A
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = C
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if ae != 1 {
		goto m
	}
	*I(p.Add(a, v(u(g))+8)) = l & -1537
m:
	*I(p.Add(a, v(u(b))+52)) = 700
	*I(p.Add(a, v(u(b))+48)) = 505535
	aG = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+8)) = aG
	Fn52839(m, c, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(b))+72))
	ah = *I(p.Add(a, v(u(b))+64))
	ai = *I(p.Add(a, v(u(b))+68))
	aj = Fn56949(m, c, ag, ah, b+80, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	Fn56950(m, b+56, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(am))
	an = base.AtomicLoad32_8u(m, c, i(28))
	if an != 1 {
		goto d
	}
	ao = 0
	base.AtomicStore32_8(m, c, i(28), ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = ay + 1
d:
	az = Fn56864(m, s+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, k[36]))
	Fn56866(m, aB+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto n
	}
	m.G0 = b + 128
	return 10
a:
	return 0
b:
	ar = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn56864(m, s+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, au+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto o
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
e:
	Q = 0
	goto f
i:
	ac = i(*B(p.Add(a, 43)))
	ad = i(*B(p.Add(a, 42)))
	C = i(u(ac|ad<<8&32512+64)>>3) + 1
	goto l
j:
	A = 12
	goto k
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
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
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57328(m *base.Module, l0 int32) {
	a := m.M
	var Z, b, l, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, w, x, aq, ar, as, at, c, au, av, aw, y, ax, z i
	var A, ay, az, aA, aB, d, aC, aD, aE, C, aF, D, E, aG, aH, aI i
	var aJ, e, aK, aL, aM, F, aN, G, H, aO, aP, aQ, aR, f, aS, aT i
	var aU, K, aV, L, N, aW, aX, aY, aZ, g, a0, a1, a2, O, a3, P i
	var Q, a4, a5, a6, a7, h, a8, a9, ba, R, bb i
	var bc, n, S, bd, o, T, be, q, V, bf, r, W, bg, s, X, bh j
	var t, Y, bi j
	_, _, _ = ab, ae, ag
	Z = m.G0
	b = Z - 160
	m.G0 = b
	l = Fn52838(m, b+8, 3, 13084)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	ab = Fn9639(m, l+4, 1377838, 42)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto n
	}
	ag = Fn59015(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn57383(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn57320(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ak != 1 {
		goto o
	}
	Fn58989(m, 427958, 513418, 988)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	ad = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn59015(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
o:
	Fn57327(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn57263(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 1
	base.AtomicStore32_8(m, l0, i(2560), ao)
	ap = 0
	w = *I(p.Add(a, k[39]))
	if w == ap {
		goto b
	}
	x = w
p:
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if aq&-2 != 2 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 4)))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000
	at = m.G0
	c = at - 16
	m.G0 = c
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if n < 1 {
		goto c
	}
	S = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
	bd = S*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(bd)
	au = m.G1
q:
	av = Fn9094(m, c, c)
	a = m.M
	if av != -1 {
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+28)), 0, 4)))
	if aw == 27 {
		goto q
	}
c:
	m.G0 = c + 16
	y = *I(p.Add(a, k[39]))
	if y != 0 {
		x = y
		goto p
	}
b:
	ax = 0
	z = *I(p.Add(a, k[40]))
	if z == ax {
		goto d
	}
	A = z
r:
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	if ay&-2 != 2 {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1536, 4)))
	Fn57688(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000
	aB = m.G0
	d = aB - 16
	m.G0 = d
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if o < 1 {
		goto e
	}
	T = base.I64_div_u_s(o, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = T
	be = T*3294967296 + o
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(be)
	aC = m.G1
s:
	aD = Fn9094(m, d, d)
	a = m.M
	if aD != -1 {
		goto e
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+28)), 0, 4)))
	if aE == 27 {
		goto s
	}
e:
	m.G0 = d + 16
	C = *I(p.Add(a, k[40]))
	if C != 0 {
		A = C
		goto r
	}
d:
	aF = 0
	D = *I(p.Add(a, k[41]))
	if D == aF {
		goto f
	}
	E = D
t:
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	if aG&-2 != 2 {
		goto f
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	Fn57688(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000
	aJ = m.G0
	e = aJ - 16
	m.G0 = e
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if q < 1 {
		goto g
	}
	V = base.I64_div_u_s(q, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = V
	bf = V*3294967296 + q
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(bf)
	aK = m.G1
u:
	aL = Fn9094(m, e, e)
	a = m.M
	if aL != -1 {
		goto g
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aK+28)), 0, 4)))
	if aM == 27 {
		goto u
	}
g:
	m.G0 = e + 16
	F = *I(p.Add(a, k[41]))
	if F != 0 {
		E = F
		goto t
	}
f:
	aN = 0
	G = *I(p.Add(a, k[42]))
	if G == aN {
		goto h
	}
	H = G
v:
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4)))))
	if aO&-2 != 2 {
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 4)))
	Fn57688(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000
	aR = m.G0
	f = aR - 16
	m.G0 = f
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if r < 1 {
		goto i
	}
	W = base.I64_div_u_s(r, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = W
	bg = W*3294967296 + r
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(bg)
	aS = m.G1
w:
	aT = Fn9094(m, f, f)
	a = m.M
	if aT != -1 {
		goto i
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 4)))
	if aU == 27 {
		goto w
	}
i:
	m.G0 = f + 16
	K = *I(p.Add(a, k[42]))
	if K != 0 {
		H = K
		goto v
	}
h:
	aV = 0
	L = *I(p.Add(a, k[43]))
	if L == aV {
		goto j
	}
	N = L
x:
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4)))))
	if aW&-2 != 2 {
		goto j
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2816, 4)))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if s < 1 {
		goto k
	}
	X = base.I64_div_u_s(s, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = X
	bh = X*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = u(bh)
	a0 = m.G1
y:
	a1 = Fn9094(m, g, g)
	a = m.M
	if a1 != -1 {
		goto k
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+28)), 0, 4)))
	if a2 == 27 {
		goto y
	}
k:
	m.G0 = g + 16
	O = *I(p.Add(a, k[43]))
	if O != 0 {
		N = O
		goto x
	}
j:
	a3 = 0
	P = *I(p.Add(a, k[44]))
	if P == a3 {
		goto l
	}
	Q = P
z:
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4)))))
	if a4&-2 != 2 {
		goto l
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1792, 4)))
	Fn57688(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000
	a7 = m.G0
	h = a7 - 16
	m.G0 = h
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if t < 1 {
		goto m
	}
	Y = base.I64_div_u_s(t, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Y
	bi = Y*3294967296 + t
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = u(bi)
	a8 = m.G1
A:
	a9 = Fn9094(m, h, h)
	a = m.M
	if a9 != -1 {
		goto m
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8+28)), 0, 4)))
	if ba == 27 {
		goto A
	}
m:
	m.G0 = h + 16
	R = *I(p.Add(a, k[44]))
	if R != 0 {
		Q = R
		goto z
	}
l:
	Fn57321(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.G0 = b + 160
	return
}
func Fn58828(m *base.Module) {
	a := m.M
	var f, T, c, t, w, V, W, x, X, y, z, Y, Z, aa, d, s i
	var g, A, C, ab, ac, ad, D, E, ae, af, ag, ah, ai, F, aj, G i
	var ak, l, al, am, an, n, o, q, K, L, N, r, O, P, Q, R i
	var ao, ap, S, aq, ar, as, at, au, av, aw i
	var k, e, ax, ay, az j
	_, _, _, _, _, _ = V, Y, ab, ae, at, av
	f = 0
	T = m.G0
	c = T - 1168
	m.G0 = c
	t = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	w = c + 36
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = w
	V = 28
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	x = 1
	X = W + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(X))
	y = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	z = c + 580
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = z
	Y = 572
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	aa = Z + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(aa))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	d = c + 16
	s = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	A = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	C = c + 580
	*I(p.Add(a, v(u(d))+548)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(A))) = C
	ab = 556
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ad = ac + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ad))
	*J(p.Add(a, u(d))) = e
	D = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	E = c + 36
	*I(p.Add(a, v(u(d))+4)) = E
	*I(p.Add(a, u(D))) = E
	ae = 12
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ag = af + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ag))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ah = Fn53374(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1091
	*I(p.Add(a, v(u(c))+1160)) = 513647
	ax = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = ax
	F = ah + 128
	Fn58611(m, F, 0, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = Fn53755(m, c+16, 8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 128
	*J(p.Add(a, v(u(c))+1152)) = 21474836480
	*I(p.Add(a, v(u(c))+1164)) = 78
	*I(p.Add(a, v(u(c))+1160)) = 500776
	ay = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = ay
	l = 0
	al = Fn53750(m, c+1152, 18514668, 2, l, l, c, c+16, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 184, 4)))
	n = l
d:
	if 127 < u(n) {
		goto e
	}
	o = an + 56 + n<<3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	K = 24
	L = 65280
	N = 8
	if q<<(uint(K)%32)|q&L<<(uint(N)%32)|(i(u(q)>>(uint(N)%32))&L|i(u(q)>>(uint(K)%32))) == -1 {
		goto b
	}
	r = *I(p.Add(a, u(o)))
	O = 24
	P = 65280
	Q = 8
	R = r<<(uint(O)%32) | r&P<<(uint(Q)%32) | (i(u(r)>>(uint(Q)%32))&P | i(u(r)>>(uint(O)%32)))
	if u(R) < 4244167280 {
		goto f
	}
	Fn58989(m, 456837, 513647, 1112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = Fn53157(m, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	m.G0 = c + 1168
	return
a:
	as = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn53157(m, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
c:
	return
e:
	Fn57561(m, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
b:
	n = n + 1
	goto d
f:
	if R == 0 {
		goto b
	}
	Fn57541(m, o, -1, 4, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	S = 4
	Fn57541(m, o+S, -1, S, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn59012(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var T, c, U, V, l, f, w, x, W, y, z, X, o, Y, A, Z i
	var aa, C, ab, ac, ad, ae, af, ag, ah, E, q, ai, F, aj, ak, G i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, H, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var r, aN, n, aO, aP, K, L, g, s, aQ, aR, aS, aT, aU, aV, N d
	var aW, O, e, P, Q d
	var h, t, aX, R, aY, aZ j
	_, _, _, _, _, _, _ = U, W, ag, at, ax, aJ, aL
	T = m.G0
	c = T - 176
	m.G0 = c
	r = base.F64_convert_i64_u(l0)
	if l0 != 0 {
		goto g
	}
	U = Fn15194(m, c+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	Q = r
h:
	o = c + 32
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	A = Y + -12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+Z)), 8, 4))) = 2
	aa = *I(p.Add(a, u(A)))
	C = o + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(C))+4)) = ab&-261 | 4
	ac = Fn8130(m, o, Q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9639(m, ac, 1555618, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 143613, 5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	Fn15195(m, c+12, c+36, c+175)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < az {
		goto j
	}
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
j:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = aZ
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = aC
	H = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = H
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H+-12)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24+aD)), 0, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 9686584
	aF = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+32)) = aF
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))))
	if -1 < aG {
		goto k
	}
	aH = *I(p.Add(a, v(u(c))+68))
	aI = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
k:
	*I(p.Add(a, v(u(c))+36)) = 9686480
	aJ = Fn8423(m, c+40)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = Fn8075(m, c+88)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	m.G0 = c + 176
	return
a:
	aw = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn15197(m, c+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
c:
	return
d:
	q = z + 8
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	F = ai + -12
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+aj)), 8, 4))) = 2
	ak = *I(p.Add(a, u(F)))
	G = q + ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(G))+4)) = al&-261 | 4
	am = Fn8130(m, q, P)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9639(m, am, 1555618, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 924479, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aq)
	ar = Fn9639(m, ao, c+12, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9639(m, ar, 1006131, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto i
g:
	aN = Fn9283(m, r)
	a = m.M
	l = base.I32_trunc_sat_f64_s(base.F64_div(aN, d(6.931471805599453)))
	n = base.F64_mul(base.F64_convert_i32_s(l), d(10))
	h = base.I64_reinterpret_f64(n)
	f = base.I32_wrap_i64(j(v(h)>>52)) & 2047
	if u(f+-969) < 63 {
		x = f
		goto e
	}
	if 969 <= u(f) {
		goto l
	}
	e = d(1)
b:
	P = base.F64_div(r, e)
	z = Fn15194(m, c+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if 6 < l {
		E = 6
		goto d
	}
	if 0 < l {
		E = l
		goto d
	}
	Q = P
	goto h
e:
	W = 0
	K = *D(p.Add(a, base.MemoryEA(m, 0, 9729448, 8)))
	L = base.F64_add(n, K)
	g = base.F64_sub(n, base.F64_sub(L, K))
	s = base.F64_mul(g, g)
	aQ = *D(p.Add(a, base.MemoryEA(m, 0, 9729488, 8)))
	aR = *D(p.Add(a, k[45]))
	aS = *D(p.Add(a, k[46]))
	aT = *D(p.Add(a, k[47]))
	aU = *D(p.Add(a, k[48]))
	t = base.I64_reinterpret_f64(L)
	y = base.I32_wrap_i64(t) << 4 & 2032
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 9729496, 8)))
	N = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(g, aQ), aR)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(g, aS), aT)), base.F64_add(base.F64_mul(g, aU), aV)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(y+i(k[49]))), 0, 8)))
	R = t<<45 + aX
	if x != 0 {
		goto m
	}
	aW = Fn26498(m, N, R, t)
	a = m.M
	e = aW
	goto b
l:
	if u(f) < 1033 {
		goto f
	}
	if h != -4503599627370496 {
		goto n
	}
	e = d(0)
	goto b
f:
	if 9302747980287180800 < v(h<<1) {
		goto o
	}
	w = f
p:
	x = w
	goto e
n:
	if f == 2047 {
		e = base.F64_add(n, d(1))
		goto b
	}
	if !(h < 0) {
		aO = Fn9791(m, 0)
		a = m.M
		e = aO
		goto b
	}
	if v(h) < 13875814752300564480 {
		goto f
	}
	aP = Fn9792(m, 0)
	a = m.M
	e = aP
	goto b
o:
	w = 0
	goto p
m:
	O = base.F64_reinterpret_i64(R)
	e = base.F64_add(base.F64_mul(O, N), O)
	goto b
}
func Fn59026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, h, A, d, f, g, C, D, E, F, G, H, I, J, K i
	var L, N, O, P, Q, R, j, e, c, S, k, l, T, n, o, U i
	var q, r, V, s, t, W, w, x, X, Y, y, Z, aa i
	z = l1 & -8
	if z != 0 {
		goto g
	}
	e = l0
	c = 0
h:
	switch l1 & 7 {
	default:
		aa = c
	case 1:
		Y = e
		y = c
		goto a
	case 2:
		w = e
		x = c
		goto b
	case 3:
		s = e
		t = c
		goto c
	case 4:
		q = e
		r = c
		goto d
	case 5:
		n = e
		o = c
		goto e
	case 6:
		k = e
		l = c
		goto f
	case 7:
		goto i
	}
j:
	return aa
g:
	b = l0
	h = 0
k:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = 8
	f = -1804972288
	g = 1463735687
	C = (h^A)<<(uint(d)%32) ^ f + h ^ g + A
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	E = (C^D)<<(uint(d)%32) ^ f + C ^ g + D
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	G = (E^F)<<(uint(d)%32) ^ f + E ^ g + F
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	I = (G^H)<<(uint(d)%32) ^ f + G ^ g + H
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	K = (I^J)<<(uint(d)%32) ^ f + I ^ g + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	N = (K^L)<<(uint(d)%32) ^ f + K ^ g + L
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+6)), 0, 1))))
	P = (N^O)<<(uint(d)%32) ^ f + N ^ g + O
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+7)), 0, 1))))
	R = (P^Q)<<(uint(d)%32) ^ f + P ^ g + Q
	j = b + d
	if u(j) < u(l0+z) {
		b = j
		h = R
		goto k
	}
	e = j
	c = R
	goto h
a:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aa = (y^Z)<<8 ^ -1804972288 + y ^ 1463735687 + Z
	goto j
b:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Y = w + 1
	y = (x^X)<<8 ^ -1804972288 + x ^ 1463735687 + X
	goto a
c:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	w = s + 1
	x = (t^W)<<8 ^ -1804972288 + t ^ 1463735687 + W
	goto b
d:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	s = q + 1
	t = (r^V)<<8 ^ -1804972288 + r ^ 1463735687 + V
	goto c
e:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	q = n + 1
	r = (o^U)<<8 ^ -1804972288 + o ^ 1463735687 + U
	goto d
f:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	n = k + 1
	o = (l^T)<<8 ^ -1804972288 + l ^ 1463735687 + T
	goto e
i:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	k = e + 1
	l = (c^S)<<8 ^ -1804972288 + c ^ 1463735687 + S
	goto f
}
func Fn59155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, f, z, o, c, A, C, D, E, F, G, H, K, L, N, O i
	var P, q, Q, R, h, S, T, U, g, l, V, r, W, X, Y, Z i
	var aa, n, d, s, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, t, ap, aq, w, ar, as, e, at, au, av, b i
	var aw, x, ax, ay, az, aA, aB, aC j
	_, _, _ = O, ad, am
	y = m.G0
	f = y - 16
	m.G0 = f
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < z {
		b = l1
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if o < 1 {
		goto e
	}
	*I(p.Add(a, u(l2))) = o
	b = l1
a:
	m.G0 = f + 16
	return b
e:
	c = *I(p.Add(a, v(u(l0))+16))
	if l1 == 0 {
		goto f
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if aw != 0 {
		goto c
	}
	x = *J(p.Add(a, v(u(l0))+24))
	ax = *J(p.Add(a, v(u(c))+16))
	if x != ax {
		goto c
	}
	ay = j(*I(p.Add(a, v(u(c))+28)))
	if x != ay {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	az = m.T0[C].(func(*base.Module, i) j)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, u(l2)))
	if 0 < E {
		b = l1
		goto a
	}
	F = i(*B(p.Add(a, v(u(l1))+8)))
	if F&8 != 0 {
		goto g
	}
	*I(p.Add(a, u(l2))) = 30
	b = l1
	goto a
f:
	w = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	e = m.T0[as].(func(*base.Module, i, i, i, i) i)(m, w, c, w, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, u(l2)))
	if 0 < au {
		b = e
		goto a
	}
	if e != 0 {
		goto h
	}
	*I(p.Add(a, u(l2))) = 7
	b = 0
	goto a
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if Q != 0 {
		goto i
	}
	R = *I(p.Add(a, v(u(l0))+24))
	g = R
j:
	l = g << 1
	if l != 0 {
		goto k
	}
	d = 11206224
l:
	*I(p.Add(a, u(l2))) = 0
	s = *I(p.Add(a, v(u(l0))+16))
	aB = *J(p.Add(a, v(u(l0))+24))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	ad = m.T0[ac].(func(*base.Module, i, j, j, i, i, i) i)(m, s, 0, aB, d, g, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	aC = m.T0[ag].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, u(l2)))
	if 0 < ai {
		goto d
	}
	aj = i(*B(p.Add(a, v(u(l1))+8)))
	if aj&8 != 0 {
		goto m
	}
	*I(p.Add(a, u(l2))) = 30
d:
	if d == 11206224 {
		b = l1
		goto a
	}
	ao = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if t == ao {
		goto n
	}
	ap = *I(p.Add(a, k[50]))
	m.T0[t].(func(*base.Module, i, i))(m, ap, d)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		b = l1
		goto a
	}
b:
	return 0
g:
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	K = *I(p.Add(a, v(u(l0))+24))
	L = *I(p.Add(a, v(u(l1))+52))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, 0, az, H, K, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	b = l1
	goto a
i:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = h
	aA = *J(p.Add(a, v(u(l0))+24))
	S = *I(p.Add(a, v(u(q))+28))
	T = m.T0[S].(func(*base.Module, i, j, j, i, i, i) i)(m, c, 0, aA, h, h, f+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	g = T
	goto j
k:
	V = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if r == V {
		goto o
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	X = m.T0[r].(func(*base.Module, i, i) i)(m, W, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	n = X
p:
	if n == 0 {
		b = l1
		goto a
	}
	d = n
	goto l
o:
	Z = Fn9055(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	n = Z
	goto p
m:
	ak = *I(p.Add(a, v(u(l1))+52))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, 0, aC, d, g, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto d
n:
	Fn9058(m, d)
	a = m.M
	b = l1
	goto a
h:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = av & -9
	b = e
	goto a
}
func Fn59483(m *base.Module) int32 {
	a := m.M
	var z, A, ad, d, C, ae, l, af, D, ag, ah, ai, aj, ak, n, c i
	var al, E, F, am, o, an, G, K, ao, q, ap, L, aq, N, ar, as i
	var at, au, O, P, av, e, Q, R, aw, S, ax, r, ay, az, aA, aB i
	var T, V, aC, s, aD, t, aE, W, w, X, f, Y, Z, aa, ab, x i
	var aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, aQ, ac, aR, aS i
	var y i
	var aT j
	_, _, _, _, _ = al, as, ay, aI, aJ
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18525700, 4)))
	if z != 0 {
		d = z
		goto e
	}
	A = Fn59484(m, 5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, k[51])) = A
	d = A
e:
	C = *I(p.Add(a, k[52]))
	if C != 0 {
		y = C
		goto b
	}
	ae = Fn9478(m, d)
	a = m.M
	l = ae + 11
	if l != 0 {
		goto f
	}
	c = 11206224
g:
	al = Fn9465(m, c, d)
	a = m.M
	E = 46
	F = Fn9470(m, c, E)
	a = m.M
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if am == E {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(an)
j:
	G = 64
	K = Fn9470(m, c, G)
	a = m.M
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ao == G {
		goto k
	}
	q = 0
l:
	if q == 0 {
		goto m
	}
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ap)
m:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if L == 67 {
		goto n
	}
	N = 67 - L
o:
	if N == 0 {
		goto p
	}
	ar = Fn9471(m, 759770, c)
	a = m.M
	if ar != 0 {
		goto q
	}
p:
	as = 0
	at = *I(p.Add(a, k[53]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = at
	aT = *J(p.Add(a, k[54]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aT
q:
	au = Fn9478(m, d)
	a = m.M
	O = Fn9485(m, d, 64, au+1)
	a = m.M
	if O == 0 {
		goto c
	}
	P = O + 1
	av = Fn9471(m, P, 314649)
	a = m.M
	if av != 0 {
		goto r
	}
	e = 752850
s:
	Q = 95
	R = Fn9470(m, c, Q)
	a = m.M
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if aw == Q {
		goto t
	}
	S = 0
u:
	ax = Fn9478(m, c)
	a = m.M
	r = c + ax
	if S != 0 {
		goto v
	}
	ay = 0
	az = i(*B(p.Add(a, k[55])))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+2)), 0, 1))) = b(az)
	aA = i(*H(p.Add(a, k[56])))
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(aA)
w:
	T = 46
	V = Fn9470(m, e, T)
	a = m.M
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aC == T {
		goto x
	}
	s = 0
y:
	if s == 0 {
		goto z
	}
	aD = Fn9478(m, c)
	a = m.M
	t = s - e
	aE = Fn9478(m, c)
	a = m.M
	W = c + aE
	if t == 0 {
		x = W
		goto d
	}
	w = e
	X = t
	f = W
A:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if Y == 0 {
		x = f
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(Y)
	Z = 1
	aa = f + Z
	ab = X + -1
	if ab != 0 {
		w = w + Z
		X = ab
		f = aa
		goto A
	}
	x = aa
d:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aF)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aD+c+t)), 0, 1))) = b(aG)
c:
	g = *I(p.Add(a, k[52]))
	if g != 0 {
		goto B
	}
	aJ = 0
	aK = 1
	*B(p.Add(a, k[57])) = b(aK)
	*I(p.Add(a, k[52])) = c
	Fn60173(m, 18526348)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526144, 4))) = 24504
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aM, i(18526372), 4)))))
	Fn8040(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		aP = *I(p.Add(a, k[52]))
		return aP
	}
a:
	return 0
b:
	return y
f:
	af = 0
	D = *I(p.Add(a, k[58]))
	if D == af {
		goto C
	}
	ag = *I(p.Add(a, k[50]))
	ah = m.T0[D].(func(*base.Module, i, i) i)(m, ag, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = ah
D:
	if n != 0 {
		c = n
		goto g
	}
	return 0
C:
	aj = Fn9055(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = aj
	goto D
h:
	o = F
	goto i
k:
	q = K
	goto l
n:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	N = 0 - aq
	goto o
r:
	e = P
	goto s
t:
	S = R
	goto u
v:
	aB = 95
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(aB)
	goto w
z:
	aH = Fn9478(m, c)
	a = m.M
	aI = Fn9472(m, c+aH, e)
	a = m.M
	goto c
x:
	s = V
	goto y
B:
	if c == 11206224 {
		y = g
		goto b
	}
	aQ = 0
	ac = *I(p.Add(a, k[59]))
	if ac == aQ {
		goto E
	}
	aR = *I(p.Add(a, k[50]))
	m.T0[ac].(func(*base.Module, i, i))(m, aR, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return g
E:
	Fn9058(m, c)
	a = m.M
	y = g
	goto b
}
func Fn60037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, D, b, E, q, F, r, s, t, f, G, H, w, x, K, L i
	var N, y, e, O, z, P, A, Q, R, S, d, T, V, C, W, X i
	var Y, g, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, c i
	var l, az, n j
	_, _, _, _, _, _, _ = X, af, ah, aj, at, av, ax
	o = 0
	D = m.G0
	b = D - 240
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o < E {
		c = o
		goto b
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+224)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4))) = -1
	q = 0
	if l1 < q {
		goto h
	}
	if 9 < u(l1) {
		c = q
		goto b
	}
	Fn60173(m, 18526348)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = l1 << 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 18526176, 4)))
	if s != 0 {
		x = s
		goto e
	}
	if l1 == 0 {
		goto f
	}
	t = l1
	f = 18526176
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H == 11535696 {
		goto j
	}
	w = t + -1
	if w == 0 {
		goto f
	}
	t = w
	f = f + 4
	goto i
b:
	m.G0 = b + 240
	return c
d:
	at = Fn59114(m, d+136)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn59114(m, d+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn59114(m, d+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = h
	goto b
f:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = n
	*J(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, v(u(b))+32)) = -1
	*I(p.Add(a, v(u(b))+12)) = 11535696
	Fn60042(m, b+8, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn60030(m, b+8, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn60173(m, 18526348)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[60]))), 0, 4)))
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = aq
	goto b
h:
	N = Fn9478(m, l0)
	a = m.M
	y = Fn9485(m, l0, 47, N+1)
	a = m.M
	if y != 0 {
		goto k
	}
	e = l0
l:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if O != 0 {
		goto m
	}
	*I(p.Add(a, u(l2))) = 4
	c = 0
	goto b
a:
	return 0
e:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = x
	goto b
j:
	x = 0
	goto e
m:
	z = Fn60039(m, e, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto b
	}
	A = 0
	Q = *I(p.Add(a, u(l2)))
	if A < Q {
		c = A
		goto b
	}
	R = Fn59479(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = Fn60028(m, b+8, R, e, l0, 100332, 1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	V = *I(p.Add(a, v(u(b))+212))
	if V != 0 {
		goto g
	}
	C = Fn60029(m, d, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if C == 0 {
		goto g
	}
	X = Fn60153(m, b+208, C, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto n
k:
	e = y + 1
	goto l
c:
	ae = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn59114(m, d+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn59114(m, d+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn59114(m, d+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
g:
	g = 0
	Z = *I(p.Add(a, u(l2)))
	if g < Z {
		h = g
		goto d
	}
	aa = *I(p.Add(a, v(u(b))+212))
	if aa == 0 {
		*I(p.Add(a, u(l2))) = 4
		h = g
		goto d
	}
	Fn60042(m, b+208, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = Fn60032(m, e, b+208, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	h = ac
	goto d
}
func Fn60197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, c, ah, ai, y, aj, ak, al, z, k, am, A, C, an, D, d i
	var l, n, ao, E, ap, F, G, o, aq, J, K, ar, L, q, as, r i
	var s, at, au, N, O, av, aw, ax, ay, P, Q, R, az, aA, f, aB i
	var aC, aD, aE, aF, aG, g, aH, aI, S, U, V, aJ, aK, aL, aM, aN i
	var aO, W, t, aP, X, aQ, Y, Z, w, aR, aa, ab, aS, ac, x, aT i
	var ad, aU, aV, aW, aX, aY, aZ, a0, ae, af, a1, a2, e i
	var a3, a4 j
	_, _, _, _, _, _, _ = aD, aL, aN, aU, aW, aY, a1
	ag = m.G0
	c = ag - 80
	m.G0 = c
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ah {
		goto g
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ai)
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if y == 0 {
		goto i
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ak = Fn60367(m, y, aj)
	a = m.M
	d = ak
j:
	if u(d) < 65536 {
		goto k
	}
	l = 2
l:
	n = *I(p.Add(a, v(u(l0))+12))
	if n == 0 {
		goto m
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = ao + l
	*I(p.Add(a, v(u(l0))+16)) = E
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	F = i(*T(p.Add(a, v(u(n))+4)))
	if F < 0 {
		goto n
	}
	G = F >> 5
o:
	if E != G {
		goto e
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
p:
	if d != 36 {
		goto c
	}
	if l1&1 == 0 {
		goto c
	}
	as = *I(p.Add(a, v(u(l0))+12))
	if as != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	N = i(*T(p.Add(a, v(u(s))+4)))
	if N < 0 {
		goto q
	}
	O = N >> 5
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	m.T0[aw].(func(*base.Module, i, i, i, i, i))(m, c+16, r, s, at, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	P = i(*T(p.Add(a, v(u(c))+20)))
	if P < 0 {
		goto s
	}
	Q = P >> 5
t:
	if Q == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	R = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	f = m.T0[aA].(func(*base.Module, i, i) i)(m, R, c+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	if f != 0 {
		goto w
	}
	*I(p.Add(a, u(l3))) = 65554
	aY = Fn60353(m, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	e = -1
b:
	m.G0 = c + 80
	return e
i:
	al = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	A = i(*T(p.Add(a, v(u(k))+4)))
	if A < 0 {
		goto x
	}
	C = A >> 5
y:
	if C <= z {
		D = -1
		goto z
	}
	an = Fn60367(m, k, z)
	a = m.M
	D = an
z:
	d = D
	goto j
x:
	C = am
	goto y
k:
	l = 1
	goto l
e:
	goto p
m:
	o = *I(p.Add(a, v(u(l0))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	J = aq + l
	*I(p.Add(a, v(u(o))+4)) = J
	K = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	L = i(*T(p.Add(a, v(u(K))+4)))
	if L < 0 {
		goto A
	}
	q = L >> 5
B:
	if J <= q {
		goto e
	}
	*I(p.Add(a, v(u(o))+4)) = q
	goto e
n:
	G = ap
	goto o
A:
	q = ar
	goto B
C:
	W = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, v(u(l0))+12))
	if t == 0 {
		goto D
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = aP + W
	*I(p.Add(a, v(u(l0))+16)) = X
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Y = i(*T(p.Add(a, v(u(t))+4)))
	if Y < 0 {
		goto E
	}
	Z = Y >> 5
F:
	if X != Z {
		goto f
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
G:
	aT = 1
	*B(p.Add(a, u(l2))) = b(aT)
	ad = -1
	if ad < V {
		goto H
	}
	*I(p.Add(a, u(l3))) = 65540
	aU = Fn60353(m, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = ad
	goto b
I:
	if u(d+-8234) < 4294967268 {
		e = d
		goto b
	}
	if 24 <= u(d+-8208) {
		goto d
	}
	e = d
	goto b
u:
	aN = Fn60353(m, c+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = 36
	goto b
c:
	if l1&4 == 0 {
		goto J
	}
	if d < 0 {
		goto g
	}
	if 255 < u(d) {
		goto I
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11207952, 1))))
	if aF&4 != 0 {
		goto d
	}
J:
	if d != 92 {
		e = d
		goto b
	}
	if l1&2 == 0 {
		e = 92
		goto b
	}
	aG = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 2))) = h(aG)
	*I(p.Add(a, v(u(c))+16)) = 11515044
	*I(p.Add(a, v(u(c))+12)) = 0
	g = Fn60200(m, l0, c+16, 12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto h
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	S = i(*T(p.Add(a, v(u(c))+20)))
	if S < 0 {
		goto K
	}
	U = S >> 5
L:
	V = Fn60554(m, 24843, c+12, U, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	goto C
q:
	O = au
	goto r
a:
	return 0
s:
	Q = ay
	goto t
v:
	aC = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = Fn60353(m, c+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
h:
	aK = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn60353(m, c+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
K:
	U = aI
	goto L
f:
	goto G
D:
	w = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	aa = aR + W
	*I(p.Add(a, v(u(w))+4)) = aa
	ab = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	ac = i(*T(p.Add(a, v(u(ab))+4)))
	if ac < 0 {
		goto M
	}
	x = ac >> 5
N:
	if aa <= x {
		goto f
	}
	*I(p.Add(a, v(u(w))+4)) = x
	goto f
E:
	Z = aQ
	goto F
M:
	x = aS
	goto N
H:
	aW = Fn60353(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = V
	goto b
w:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ae = i(*T(p.Add(a, v(u(f))+4)))
	if ae < 0 {
		goto O
	}
	af = ae >> 5
P:
	if af != 0 {
		goto Q
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
Q:
	a1 = Fn60353(m, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
O:
	af = a0
	goto P
}
func Fn60550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, K, b, A, B, c, t, j, C, D, w, x, E, L, k, N i
	var l, O, F, n, o, P, q, y, G, d, r, Q, s, I, R, z i
	var J, e, S, T, f i
	if l2 == 0 {
		goto c
	}
	if l3 < -1 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	if l1 < -1 {
		goto a
	}
	if -1 < l3 {
		b = l3
		goto h
	}
	g = 0
i:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 2))))
	if K != 0 {
		g = g + 2
		goto i
	}
	b = (g + 0) >> 1
h:
	if b == 0 {
		goto c
	}
	A = b << 1
	B = l2 + A
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+-2)), 0, 2))))
	t = b + -1
	if t != 0 {
		goto f
	}
	if c&-2048&65535 == 55296 {
		goto f
	}
	if -1 < l1 {
		goto j
	}
	j = l0
	C = 0
k:
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	if D == c&65535 {
		goto l
	}
	w = C
m:
	if D != 0 {
		j = j + 2
		C = w
		goto k
	}
	f = w
b:
	return f
c:
	return l0
a:
	f = 0
	goto b
f:
	if -1 < l1 {
		q = l1
		goto n
	}
	o = 0
o:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 2))))
	if P != 0 {
		o = o + 2
		goto o
	}
	q = (o + 0) >> 1
n:
	if q < b {
		goto a
	}
	if t == q {
		goto a
	}
	y = 1
	G = l0 + q<<(uint(y)%32)
	d = G
p:
	r = d + -2
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if Q != c&65535 {
		goto d
	}
	if b == y {
		J = c
		e = r
		goto q
	}
	s = 0
r:
	I = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+s+-4)), 0, 2))))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+-4+s)), 0, 2))))
	if I != R {
		goto d
	}
	z = s + -2
	if 2-A != z {
		s = z
		goto r
	}
	J = I
	e = d + z + -2
q:
	if l0 == e {
		goto g
	}
	if J&64512 != 56320 {
		goto g
	}
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	if S&64512 == 55296 {
		goto d
	}
g:
	if c&64512 != 55296 {
		f = e
		goto b
	}
	if d == G {
		f = e
		goto b
	}
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if T&64512 != 56320 {
		f = e
		goto b
	}
d:
	if l0+t<<(uint(y)%32) != r {
		d = r
		goto p
	}
	goto a
j:
	x = c & 65535
	E = 0
	L = m.G0
	k = L - 16
	m.G0 = k
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))) = h(x)
	if l1 < 1 {
		n = E
		goto e
	}
	if x&63488 != 55296 {
		goto s
	}
	N = Fn60550(m, l0, l1, k+14, 1)
	a = m.M
	n = N
e:
	m.G0 = k + 16
	return n
l:
	w = j
	goto m
s:
	l = l1 << 1
t:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-2+l)), 0, 2))))
	if O == x {
		goto u
	}
	F = l + -2
	if F != 0 {
		l = F
		goto t
	}
	n = E
	goto e
u:
	n = l0 + l + -2
	goto e
}
func Fn60551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var d, f, j, a, k, b, l, g, c i
	d = l1
	f = 0
	j = m.G0
	a = j - 16
	m.G0 = a
	*H(p.Add(e, base.MemoryEA(m, v(u(a)), 14, 2))) = h(d)
	if l2 < 1 {
		c = f
		goto a
	}
	if d&63488 != 55296 {
		goto b
	}
	k = Fn60550(m, l0, l2, a+14, 1)
	e = m.M
	c = k
a:
	m.G0 = a + 16
	return c
b:
	b = l2 << 1
c:
	l = i(*H(p.Add(e, base.MemoryEA(m, v(u(l0+-2+b)), 0, 2))))
	if l == d {
		goto d
	}
	g = b + -2
	if g != 0 {
		b = g
		goto c
	}
	c = f
	goto a
d:
	c = l0 + b + -2
	goto a
}
func Fn60611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, x, N, y, q, O, z, r, P, A, C, f, g, D, n, s i
	var Q, t, R, E, h, l, F, G, H, w, S, J, T, K, c, j i
	var U, o, L, d, e i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 244 < l3 {
		c = a
		goto a
	}
	if a == l2 {
		c = a
		goto a
	}
	if l3 < 240 {
		goto f
	}
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 1))))
	N = i(*B(p.Add(b, base.MemoryEA(m, v(u(i(u(x)>>4))), 11534732, 1))))
	y = l3 & 7
	if i(u(N)>>(uint(y)%32))&1 == 0 {
		c = a
		goto a
	}
	q = a + 1
	if q != l2 {
		goto g
	}
	c = l2
a:
	if l4 < 0 {
		o = c
		goto c
	}
	j = c
d:
	U = *I(p.Add(b, base.MemoryEA(m, v(u((j-a)<<2+i(k[61]))), 0, 4)))
	d = U
	e = j
b:
	*I(p.Add(b, u(l1))) = e
	return d
c:
	if l4 == -3 {
		goto h
	}
	L = -1
i:
	d = L
	e = o
	goto b
f:
	if l3 < 224 {
		goto j
	}
	n = l3 & 15
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 1))))
	if l4 == -2 {
		goto k
	}
	Q = i(*B(p.Add(b, base.MemoryEA(m, v(u(n)), 1081431, 1))))
	if i(u(Q)>>(uint(i(u(s)>>5))%32))&1 == 0 {
		c = a
		goto a
	}
	t = a + 1
	if t == l2 {
		c = l2
		goto a
	}
	R = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+t)), 0, 1))))
	E = (R ^ -128) & 255
	if 63 < u(E) {
		c = t
		goto a
	}
	h = s<<6&4032 | n<<12 | E
	l = a + 2
	if l4 < 1 {
		d = h
		e = l
		goto b
	}
	if u(h) < 64976 {
		d = h
		e = l
		goto b
	}
	if u(h) < 65008 {
		j = l
		goto d
	}
	F = 65534
	if h&F == F {
		j = l
		goto d
	}
	d = h
	e = l
	goto b
g:
	O = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+q)), 0, 1))))
	z = O ^ 128
	if 63 < u(z) {
		c = q
		goto a
	}
	r = a + 2
	if r == l2 {
		c = l2
		goto a
	}
	P = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+r)), 0, 1))))
	A = (P ^ -128) & 255
	if 63 < u(A) {
		c = r
		goto a
	}
	C = x<<12&258048 | y<<18
	f = z<<6 | A | C
	g = a + 3
	if l4 < 1 {
		d = f
		e = g
		goto b
	}
	if u(f) < 64976 {
		d = f
		e = g
		goto b
	}
	if u(f) < 65008 {
		j = g
		goto d
	}
	D = 65534
	if f&D != D {
		d = f
		e = g
		goto b
	}
	if u(C) < 1114112 {
		j = g
		goto d
	}
	d = f
	e = g
	goto b
e:
	o = a
	goto c
j:
	if l3 < 194 {
		c = a
		goto a
	}
	T = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 1))))
	K = (T ^ -128) & 255
	if 63 < u(K) {
		c = a
		goto a
	}
	*I(p.Add(b, u(l1))) = a + 1
	return l3<<6 + K + -12288
k:
	G = s ^ -128
	H = G & 255
	if 63 < u(H) {
		goto e
	}
	if n != 0 {
		goto l
	}
	if u(G&255) < 32 {
		goto e
	}
l:
	w = a + 1
	if w == l2 {
		o = l2
		goto c
	}
	S = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0+w)), 0, 1))))
	J = (S ^ -128) & 255
	if 63 < u(J) {
		o = w
		goto c
	}
	*I(p.Add(b, u(l1))) = a + 2
	return H<<6 | n<<12 | J
h:
	L = 65533
	goto i
}
func Fn60993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var as, e, A, f, at, au, C, av, r, aw, q, D, s, E, ax, t i
	var F, w, ay, az, aA, G, K, aB, L, aC, n, N, O, P, aD, x i
	var c, aE, aF, aG, aH, aI, Q, aJ, R, aK, aL, T, aM, aN, V, aO i
	var y, W, d, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, X, Y, Z i
	var aZ, aa, ab, a0, a1, a2, a3, a4, ac i
	var ad, o, ae, af, ag, z, ah, ai, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs j
	var bt, bu, bv, bw, aj, l, bx, k, ak, al, am, an, ao, ap, aq, by j
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO j
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, g, bZ, ar, b0 j
	as = m.G0
	e = as - 1072
	m.G0 = e
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 2))))
	*J(p.Add(a, v(u(l0))+48)) = ad + base.I64_extend_i32_u(A)
	f = e - (A+15)&131056
	m.G0 = f
	at = Fn61133(m, l1, l2, l3, 3, f, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto i
	}
	C = e + 32
	av = m.G0
	r = av - 16
	m.G0 = r
	if -1 < l3 {
		o = l3
		q = C
		goto j
	}
	aw = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aw)
	o = 0 - l3
	q = e + 33
j:
	D = Fn65655(m, r+15, o)
	a = m.M
	s = q + D
	if D&1 != 0 {
		goto k
	}
	t = s
	ag = o
l:
	if u(t) <= u(q) {
		goto m
	}
	F = t
	z = ag
n:
	w = F + -2
	ah = 100
	ai = base.I64_div_u_s(z, ah)
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(z-ai*ah)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(ay)
	if u(q) < u(w) {
		F = w
		z = ai
		goto n
	}
m:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(az)
	m.G0 = r + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = e + 32
	Fn60820(m, l0, 187580, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	ac = 1
o:
	m.G0 = e + 1072
	return ac
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	K = base.I32_extend8_s(G)
	if -1 < K {
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 300, 4)))
	if L == 0 {
		goto e
	}
	n = L
	N = 0
p:
	O = f + n + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1068, 4))) = O
	P = 0 - n
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	x = O
q:
	if N != 0 {
		Q = x
		goto r
	}
	c = x - n
	switch n + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	default:
		aj = -1
	}
z:
	l = aj
c:
	aE = *I(p.Add(a, v(u(e))+1068))
	bx = *J(p.Add(a, v(u(l0))+48))
	Fn61157(m, l1, aE+P, bx)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn60993(m, l0, l1, l2, l, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto d
	}
	aI = *I(p.Add(a, v(u(e))+1068))
	Q = aI
r:
	if u(f+G<<8&32512+aD) <= u(Q) {
		goto f
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	R = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, l2, n, e+1068, e+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if R == 0 {
		goto f
	}
	aL = i(*B(p.Add(a, v(u(l2))+6)))
	if aL&128 == 0 {
		goto g
	}
	T = i(*B(p.Add(a, v(u(e))+32)))
	if T == 255 {
		goto A
	}
	V = T + 1
B:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+32+V)), 0, 1))))
	if -1 < aO {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 544, 4)))
	d = e + 32 + R - (0 + W)
	switch W + -2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	default:
		g = 0
	}
b:
	aP = i(*B(p.Add(a, v(u(y))+528)))
	if aP&5 != 0 {
		ar = g
		goto J
	}
	bZ = j(*U(p.Add(a, v(u(y))+272)))
	ar = g * bZ
J:
	aQ = *I(p.Add(a, v(u(e))+1068))
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 544, 4)))
	b0 = *J(p.Add(a, v(u(l0))+48))
	Fn61159(m, l1, aQ+P-aS, b0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, u(l1)))
	aV = Fn60993(m, l0, l1, aU+344, ar, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto d
	}
g:
	aX = *I(p.Add(a, v(u(e))+1068))
	x = aX
	goto q
a:
	return 0
k:
	E = s + -1
	ae = 10
	af = base.I64_div_u_s(o, ae)
	ax = base.I32_wrap_i64(o-af*ae) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ax)
	t = E
	ag = af
	goto l
h:
	Y = 0
	Z = i(*H(p.Add(a, v(u(l2))+10)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	aa = X<<8&32512 | aZ
	ab = Z - aa
	if ab == Y {
		goto K
	}
	base.MemoryFill(m, f+aa, i(0), ab)
K:
	a0 = Fn52217(m, l4, f, Z, ad, 36)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		ac = Y
		goto o
	}
	a2 = m.G1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+496)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = a3
	Fn60820(m, l0, 496188, e+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
e:
	aC = i(*B(p.Add(a, v(u(l2))+6)))
	if aC&128 == 0 {
		X = K
		goto h
	}
	n = 0
	N = 1
	goto p
L:
	aY = i(*B(p.Add(a, u(f))))
	X = aY
	goto h
s:
	bw = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	aj = bw << 10
	goto z
t:
	bu = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bv = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	l = bu<<18 | bv<<10
	goto c
u:
	br = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bs = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bt = j(*B(p.Add(a, u(c))))
	l = br<<18 | bs<<10 | bt<<26
	goto c
v:
	bn = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bo = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	bp = j(*B(p.Add(a, v(u(c))+1)))
	bq = j(*B(p.Add(a, u(c))))
	l = bn<<18 | bo<<10 | bp<<26 | bq<<34
	goto c
w:
	bi = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	bj = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	bk = j(*B(p.Add(a, v(u(c))+2)))
	bl = j(*B(p.Add(a, v(u(c))+1)))
	bm = j(*B(p.Add(a, u(c))))
	l = bi<<18 | bj<<10 | bk<<26 | bl<<34 | bm<<42
	goto c
x:
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	bd = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	be = j(*B(p.Add(a, v(u(c))+3)))
	bf = j(*B(p.Add(a, v(u(c))+2)))
	bg = j(*B(p.Add(a, v(u(c))+1)))
	bh = j(*B(p.Add(a, u(c))))
	l = bc<<18 | bd<<10 | be<<26 | bf<<34 | bg<<42 | bh<<50
	goto c
y:
	a5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	a6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	a7 = j(*B(p.Add(a, v(u(c))+4)))
	a8 = j(*B(p.Add(a, v(u(c))+3)))
	a9 = j(*B(p.Add(a, v(u(c))+2)))
	ba = j(*B(p.Add(a, v(u(c))+1)))
	bb = j(*B(p.Add(a, u(c))))
	l = a5<<18 | a6<<10 | a7<<26 | a8<<34 | a9<<42 | ba<<50 | bb<<58
	goto c
f:
	goto L
A:
	aM = i(*B(p.Add(a, v(u(e))+33)))
	aN = i(*B(p.Add(a, v(u(e))+34)))
	V = aM<<8 | aN + 3
	goto B
C:
	bX = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bY = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	g = bX<<8 | bY
	goto b
D:
	bU = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bV = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bW = j(*B(p.Add(a, u(d))))
	g = bU<<8 | bV | bW<<16
	goto b
E:
	bQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bR = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bS = j(*B(p.Add(a, v(u(d))+1)))
	bT = j(*B(p.Add(a, u(d))))
	g = bQ<<8 | bR | bS<<16 | bT<<24
	goto b
F:
	bL = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bM = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bN = j(*B(p.Add(a, v(u(d))+2)))
	bO = j(*B(p.Add(a, v(u(d))+1)))
	bP = j(*B(p.Add(a, u(d))))
	g = bL<<8 | bM | bN<<16 | bO<<24 | bP<<32
	goto b
G:
	bF = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bG = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bH = j(*B(p.Add(a, v(u(d))+3)))
	bI = j(*B(p.Add(a, v(u(d))+2)))
	bJ = j(*B(p.Add(a, v(u(d))+1)))
	bK = j(*B(p.Add(a, u(d))))
	g = bF<<8 | bG | bH<<16 | bI<<24 | bJ<<32 | bK<<40
	goto b
H:
	by = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bz = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	bA = j(*B(p.Add(a, v(u(d))+4)))
	bB = j(*B(p.Add(a, v(u(d))+3)))
	bC = j(*B(p.Add(a, v(u(d))+2)))
	bD = j(*B(p.Add(a, v(u(d))+1)))
	bE = j(*B(p.Add(a, u(d))))
	g = by<<8 | bz | bA<<16 | bB<<24 | bC<<32 | bD<<40 | bE<<48
	goto b
I:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	g = k<<(uint(ak)%64) | k&al<<(uint(am)%64) | (k&an<<(uint(ao)%64) | k&ap<<(uint(aq)%64)) | (j(v(k)>>(uint(aq)%64))&ap | j(v(k)>>(uint(ao)%64))&an | (j(v(k)>>(uint(am)%64))&al | j(v(k)>>(uint(ak)%64))))
	goto b
}
func Fn61060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, b, c, n, T, s, V, W, t, X, Y, Z, aa, ab, ac, ad i
	var ae, k, af, w, ag, ah, ai, x, aj, y, ak, z, g, al, A, am i
	var an, ao, d, C, ap, l, aq, D, ar, o i
	var as, at, q, au, E, F, av, aw, ax, f, ay, az, aA, aB, G, e j
	var aC, aD, aE, aF, H, h, K, L, N, O, P, aG, aH, aI, aJ, r j
	var aK, Q, R j
	_, _, _, _ = W, X, ab, ad
	S = m.G0
	b = S - 144
	m.G0 = b
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = as
	if l2 == 1 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if l2&2 != 0 {
		goto f
	}
	n = c + 704
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if T&15 != 0 {
		goto g
	}
	s = 0
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if V == s {
		goto h
	}
g:
	W = Fn9547(m, n, 0)
	a = m.M
h:
	t = 0
	X = Fn61077(m, l0, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 580, 4)))
	if aa != 0 {
		goto i
	}
	ab = Fn61078(m, l0, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
i:
	ad = Fn9550(m, n)
	a = m.M
f:
	if l2&16 == 0 {
		goto j
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = ae
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8))) = at
	k = *I(p.Add(a, v(u(l0))+4))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(l1))) = q
	au = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = au
	E = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(l1))+72)) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	*J(p.Add(a, v(u(l1))+40)) = F
	av = *J(p.Add(a, v(u(k))+32))
	*J(p.Add(a, v(u(l1))+56)) = av
	if q == 0 {
		goto k
	}
	aw = base.I64_div_u_s(F-E, q)
	w = base.I32_wrap_i64(aw)
l:
	*I(p.Add(a, v(u(l1))+84)) = w
j:
	if l2&32 == 0 {
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4))) = ag
	ax = *J(p.Add(a, v(u(l0))+272))
	*J(p.Add(a, v(u(l1))+32)) = ax
m:
	if l2&8 == 0 {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = ah
	f = *J(p.Add(a, v(u(c))+224))
	*J(p.Add(a, v(u(l1))+48)) = f
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4))) = ai
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4)))
	*I(p.Add(a, v(u(l1))+116)) = x
	ay = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8))) = ay
	aj = *I(p.Add(a, u(l0)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 232, 8)))
	*J(p.Add(a, v(u(l1))+64)) = az
	y = 0
	if base.B2i32(f == 0) == y {
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 14890240, 4)))
	g = ak
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4))) = g
	if x&5 != 0 {
		A = y
		goto p
	}
	al = *I(p.Add(a, v(u(c))+272))
	A = al
p:
	*I(p.Add(a, v(u(l1))+124)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4))) = A
	am = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4))) = am
	aA = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(l1))+96)) = aA
	aB = *J(p.Add(a, v(u(c))+452))
	*J(p.Add(a, v(u(l1))+104)) = aB
n:
	G = 0
	if l2&4 == 0 {
		r = G
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	ao = m.G0
	d = ao - 64
	m.G0 = d
	C = Fn9122(m, an, d)
	a = m.M
	if C == 0 {
		goto q
	}
	ap = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+28)), 0, 4))) = C
	o = -1
e:
	m.G0 = d + 64
	if o != 0 {
		r = G
		goto d
	}
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	r = aJ
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8))) = r
	if l2&64 == 0 {
		goto b
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	Q = aK + 1
	if Q == 0 {
		goto r
	}
	R = Q
s:
	*J(p.Add(a, v(u(l1))+88)) = R
b:
	m.G0 = b + 144
	return 0
c:
	return 0
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4)))
	w = af
	goto l
o:
	if !(v(f) <= 281474976710655) {
		g = 7
		goto a
	}
	if !(v(f) <= 1099511627775) {
		g = 6
		goto a
	}
	if !(v(f) <= 4294967295) {
		g = 5
		goto a
	}
	if !(v(f) <= 16777215) {
		g = 4
		goto a
	}
	if 65535 < v(f) {
		goto t
	}
	z = 2
u:
	g = z
	goto a
t:
	z = 3
	goto u
q:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, v(u(b))+16)) = aC
	aD = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(b))+8)) = aD
	aE = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(b))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(b))+48)) = aF
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = l
	*I(p.Add(a, v(u(b))+84)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = e
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	h = 1000000000
	K = base.I64_div_u_s(H, h)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = K
	L = *J(p.Add(a, v(u(d))+48))
	N = base.I64_div_u_s(L, h)
	*J(p.Add(a, v(u(b))+88)) = N
	O = *J(p.Add(a, v(u(d))+40))
	P = base.I64_div_u_s(O, h)
	*J(p.Add(a, v(u(b))+72)) = P
	aG = O - P*h
	*U(p.Add(a, v(u(b))+80)) = u(aG)
	aH = L - N*h
	*U(p.Add(a, v(u(b))+96)) = u(aH)
	aI = H - K*h
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = u(aI)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = e
	aq = i(*B(p.Add(a, v(u(d))+16)))
	D = (aq + -1) & 255
	if 8 < u(D) {
		o = l
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 9708236, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ar
	o = l
	goto e
r:
	R = -1
	goto s
}
func Fn61484(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var o, K, L, s, N, g, O, P, f, q, Q, R, S, T, V j
	var t, W, l, X, Y, c, r, w, d, Z, aa, x, y, h, z, ab i
	var e, n, ac, ad, A, C, ae, D, E, af, F, ag, ah, ai, aj, ak i
	var al, G, am, an, H, ao, ap i
	o = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = t + W*136
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 1))) = b(X)
	Y = *I(p.Add(a, v(u(l0))+4))
	switch Y {
	case 0:
		c = l + 48
	case 1:
		c = l + 80
	case 2:
		c = l + 112
	case 3:
		c = l + 144
	default:
		c = 0
	}
	r = *I(p.Add(a, u(l0)))
	w = r & 1
	if w == 0 {
		P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(c))) = P + o
		f = 0
	} else {
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(c))) = K + o
		L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		s = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(c))+8)) = L - s
		N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		g = 0 - s
		if v(N) <= v(g) {
		} else {
			*J(p.Add(a, v(u(c))+16)) = g
		}
		O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
		if v(g) <= v(O) {
			f = g
		} else {
			*J(p.Add(a, v(u(c))+24)) = g
			f = g
		}
	}
	if r&2 == 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+16))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		if Z != 0 {
		} else {
			aa = 0
			x = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if x == aa {
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				h = y
				for {
					q = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
					z = h + 32
					if u(z) < u(y+x<<5) {
						h = z
						continue
					}
					break
					break
				}
			}
			ab = 1
			*B(p.Add(a, v(u(d))+1)) = b(ab)
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = Q + o
		if w == 0 {
		} else {
			R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			*J(p.Add(a, v(u(e))+8)) = R + f
			S = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
			if v(S) <= v(f) {
			} else {
				*J(p.Add(a, v(u(e))+16)) = f
			}
			T = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
			if v(f) <= v(T) {
			} else {
				*J(p.Add(a, v(u(e))+24)) = f
			}
		}
		if r&4 == 0 {
		} else {
			n = *I(p.Add(a, v(u(l0))+36))
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = 0
			*U(p.Add(a, base.MemoryEA(m, v(u(n)), 124, 4))) = u(o)
			V = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 8)))
			*J(p.Add(a, v(u(n))+16)) = V
			ac = i(*B(p.Add(a, v(u(d))+438)))
			if ac != 1 {
			} else {
				ad = 0
				A = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if A == ad {
				} else {
					C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
					ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
					D = 136
					base.MemoryCopy(m, ae+C*D, n, D)
					E = C + 1
					if u(E) < u(A) {
						F = E
					} else {
						af = 1
						*B(p.Add(a, v(u(d))+1360)) = b(af)
						F = 0
					}
					*I(p.Add(a, v(u(d))+1364)) = F
				}
			}
			ag = i(*B(p.Add(a, v(u(d))+439)))
			if ag != 1 {
			} else {
				ah = 0
				ai = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if ai == ah {
				} else {
					aj = 0
					ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aj, i(18691008), 4))), base.Ui32(i(1))))
					al = *I(p.Add(a, k[62]))
					G = base.I32_rem_u_s(ak, al)
					if G != 0 {
					} else {
						am = 1
						*B(p.Add(a, k[63])) = b(am)
					}
					an = *I(p.Add(a, k[64]))
					H = 136
					base.MemoryCopy(m, an+G*H, n, H)
				}
			}
			ao = *I(p.Add(a, v(u(d))+448))
			*I(p.Add(a, v(u(d))+448)) = ao + -136
		}
	}
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))) = b(ap)
	return
}
func Fn61550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, w, T, A, V, W, C, k, X, h, Y, Z, aa, c, ab, ac i
	var D, E, ad, ae, x, af, ag, y, ah, ai, z, aj, ak, al, F, G i
	var f, am, H, an, ao, d, l, o, ap, aq, ar, as, n, K, L, g i
	var at, q, N, O, au, av, P, aw, ax, Q, ay, e, r, az, aA, aB i
	var aC, aD, aE, aF, aG, R, s i
	var t j
	_, _, _, _, _, _, _ = av, ax, az, aA, aB, aC, aE
	S = m.G0
	w = S - 16
	m.G0 = w
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if T != 0 {
		goto h
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	s = A
b:
	m.G0 = w + 16
	return s
h:
	if l0 == 0 {
		goto a
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(V) < u(l0) {
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	C = 192
	k = W + l0*C
	if k == C {
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-188)), 0, 1))))
	if X == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k+-172)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if Y != 1 {
		goto d
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-184)), 0, 1))))
	if Z&128 != 0 {
		goto d
	}
	aa = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aa+544)), 0, 4)))
	if c == 0 {
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if ab == 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+-180)), 0, 4)))
	D = ac<<19&-2147483648 | l0
	if -1 < D {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3756, 4)))
	if E == 0 {
		goto j
	}
	Fn24061(m, E+72, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3844, 4)))
	x = ae + l1
	*I(p.Add(a, v(u(c))+3844)) = x
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3848, 4)))
	if u(x) <= u(af) {
		goto l
	}
	*I(p.Add(a, v(u(c))+3848)) = x
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3860, 4)))
	y = ag + l1
	*I(p.Add(a, v(u(c))+3860)) = y
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3864, 4)))
	if u(y) <= u(ah) {
		goto c
	}
	*I(p.Add(a, v(u(c))+3864)) = y
c:
	ak = i(*B(p.Add(a, u(c))))
	if ak != 0 {
		goto m
	}
	al = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if F == al {
		goto n
	}
	G = *I(p.Add(a, v(u(c))+3840))
	f = G
o:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(am)
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 8))) = t
	H = f + 36
	if u(H) < u(G+F*36) {
		f = H
		goto o
	}
n:
	an = 1
	*B(p.Add(a, u(c))) = b(an)
m:
	ao = *I(p.Add(a, v(u(c))+3840))
	d = ao + h*36
	l = w + 8
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(o)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = ap + o
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(d))+24)) = aq + o
	ar = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(d))+12)) = ar + l1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, v(u(d))+32)) = as + l1
	n = *I(p.Add(a, v(u(d))+28))
	K = *I(p.Add(a, v(u(d))+20))
	if K == 0 {
		L = o
		goto e
	}
	*I(p.Add(a, v(u(d))+20)) = K + -1
	if u(n) < u(l1) {
		L = 0
		goto e
	}
	*I(p.Add(a, v(u(d))+28)) = n - l1
	g = 0
f:
	if g == 0 {
		goto p
	}
	at = m.G0
	q = at - 16
	m.G0 = q
	N = *I(p.Add(a, v(u(c))+3768))
	if N == 0 {
		goto q
	}
	Fn61624(m, N, g, h)
	a = m.M
g:
	m.G0 = q + 16
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	s = D
	goto b
a:
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = R
	s = R
	goto b
d:
	Q = 0
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18695460), 4)))))
	e = ay + h*36
	r = 1
	base.AtomicStore32_8(m, e, Q, r)
	az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(r)))
	aA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(r)))
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(l1)))
	aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(l1)))
	aD = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(r)))
	if aD != 0 {
		goto r
	}
	aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(i(1))))
r:
	aF = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(l1)))
	if u(l1) <= u(aF) {
		goto s
	}
	aG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), u(aG))
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	s = l0
	goto b
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3860, 4)))
	z = ai + l1
	*I(p.Add(a, v(u(c))+3860)) = z
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3864, 4)))
	if u(z) <= u(aj) {
		goto c
	}
	*I(p.Add(a, v(u(c))+3864)) = z
	goto c
k:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = L
	if !(u(n) < u(l1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 0
		*I(p.Add(a, v(u(d))+28)) = n - l1
		g = l
		goto f
	}
	*I(p.Add(a, v(u(d))+28)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = l1 - n
	g = l
	goto f
q:
	O = *I(p.Add(a, v(u(c))+3764))
	if O == 0 {
		goto t
	}
	au = Fn62156(m, O)
	a = m.M
	av = Fn61593(m, au+h*36, g, q+8)
	a = m.M
t:
	P = *I(p.Add(a, v(u(c))+3760))
	if P != 0 {
		Fn61785(m, P, g, h)
		a = m.M
		goto g
	}
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	ax = Fn61593(m, aw+h*36, g, q+8)
	a = m.M
	goto g
}
func Fn61551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, t, F, ae, af, K, n, L, N, f, ag, ah, ai, e, aj, ak i
	var O, P, g, al, Q, am, an, c, ao, ap, o, w, aq, ar, as, at i
	var q, R, S, h, au, x, T, V, av, aw, W, ax, ay, X, G, r i
	var y, az, aA, aB, aC, s, Y, Z, l, aD, z, aa, ab, aE, aF, ac i
	var aG, aH, aI, aJ, d, aK, aL, A, aM, aN, aO, aP, aQ, aR, aS, aT i
	var H, C, aU, aV, aW, aX, aY, aZ, a0, a1, D i
	var E j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aF, aH, aM, aN, aO, aP, aR, aU, aV, aW, aX, aZ
	ad = m.G0
	t = ad - 16
	m.G0 = t
	F = l0 & 2147483647
	if F == 0 {
		goto c
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(ae) < u(F) {
		goto c
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	K = 192
	n = af + F*K
	if n != K {
		goto l
	}
c:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = L
	D = L
a:
	m.G0 = t + 16
	return D
l:
	N = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n+-172)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if ag != 1 {
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-184)), 0, 1))))
	if ah&128 != 0 {
		goto b
	}
	ai = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ai+544)), 0, 4)))
	if e == 0 {
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aj != 0 {
		goto m
	}
	ak = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if O == ak {
		goto n
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 3840, 4)))
	g = P
o:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(al)
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 8))) = E
	Q = g + 36
	if u(Q) < u(P+O*36) {
		g = Q
		goto o
	}
n:
	am = 1
	*B(p.Add(a, u(e))) = b(am)
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 3840, 4)))
	c = an + f*36
	ao = i(*B(p.Add(a, k[65])))
	if ao != 1 {
		goto d
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-188)), 0, 1))))
	if ap != 1 {
		goto d
	}
	o = t + 8
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(w)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = aq + w
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = ar + w
	as = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = as + l2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = at + l2
	q = *I(p.Add(a, v(u(c))+28))
	R = *I(p.Add(a, v(u(c))+20))
	if R == 0 {
		S = w
		goto e
	}
	*I(p.Add(a, v(u(c))+20)) = R + -1
	if u(q) < u(l2) {
		S = 0
		goto e
	}
	*I(p.Add(a, v(u(c))+28)) = q - l2
	h = 0
f:
	if h == 0 {
		goto p
	}
	au = m.G0
	x = au - 16
	m.G0 = x
	T = *I(p.Add(a, v(u(e))+3768))
	if T == 0 {
		goto q
	}
	Fn61624(m, T, h, f)
	a = m.M
g:
	m.G0 = x + 16
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	G = l0
r:
	r = t + 8
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(y)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = az + y
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = aA + y
	aB = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = aB + l1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = aC + l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Y = *I(p.Add(a, v(u(c))+24))
	if Y == 0 {
		Z = y
		goto h
	}
	*I(p.Add(a, v(u(c))+24)) = Y + -1
	if u(s) < u(l1) {
		Z = 0
		goto h
	}
	*I(p.Add(a, v(u(c))+32)) = s - l1
	l = 0
i:
	if l == 0 {
		D = G
		goto a
	}
	aD = m.G0
	z = aD - 16
	m.G0 = z
	aa = *I(p.Add(a, v(u(e))+3768))
	if aa == 0 {
		goto s
	}
	Fn61625(m, aa, l, f)
	a = m.M
j:
	m.G0 = z + 16
	D = G
	goto a
b:
	aI = 0
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aI, i(18695460), 4)))))
	d = aJ + f*36
	aK = i(*B(p.Add(a, k[65])))
	if aK != 1 {
		H = N
		goto k
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-188)), 0, 1))))
	if aL != 1 {
		H = N
		goto k
	}
	A = 1
	base.AtomicStore32_8(m, d, i(0), A)
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(A)))
	aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4))), base.Ui32(A)))
	aO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), base.Ui32(l2)))
	aP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), base.Ui32(l2)))
	aQ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(A)))
	if aQ != 0 {
		goto t
	}
	aR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(i(1))))
t:
	aS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(28), 4))), base.Ui32(l2)))
	if u(l2) <= u(aS) {
		goto u
	}
	aT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(28), 4))), u(aT))
u:
	H = l0
k:
	C = 1
	base.AtomicStore32_8(m, d, i(0), C)
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(C)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(C)))
	aW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(l1)))
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(28), 4))), base.Ui32(l1)))
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4))), base.Ui32(C)))
	if aY != 0 {
		goto v
	}
	aZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4))), base.Ui32(i(1))))
v:
	a0 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), base.Ui32(l1)))
	if u(l1) <= u(a0) {
		goto w
	}
	a1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(a1))
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	D = H
	goto a
d:
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = X
	G = X
	goto r
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = S
	if !(u(q) < u(l2)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 0
		*I(p.Add(a, v(u(c))+28)) = q - l2
		h = o
		goto f
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = l2 - q
	h = o
	goto f
q:
	V = *I(p.Add(a, v(u(e))+3764))
	if V == 0 {
		goto x
	}
	av = Fn62156(m, V)
	a = m.M
	aw = Fn61593(m, av+f*36, h, x+8)
	a = m.M
x:
	W = *I(p.Add(a, v(u(e))+3760))
	if W != 0 {
		Fn61785(m, W, h, f)
		a = m.M
		goto g
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	ay = Fn61593(m, ax+f*36, h, x+8)
	a = m.M
	goto g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = Z
	if !(u(s) < u(l1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 0
		*I(p.Add(a, v(u(c))+32)) = s - l1
		l = r
		goto i
	}
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = l1 - s
	l = r
	goto i
s:
	ab = *I(p.Add(a, v(u(e))+3764))
	if ab == 0 {
		goto y
	}
	aE = Fn62156(m, ab)
	a = m.M
	aF = Fn61594(m, aE+f*36, l, z+8)
	a = m.M
y:
	ac = *I(p.Add(a, v(u(e))+3760))
	if ac != 0 {
		Fn61786(m, ac, l, f)
		a = m.M
		goto j
	}
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	aH = Fn61594(m, aG+f*36, l, z+8)
	a = m.M
	goto j
}
func Fn61884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var da, c, db, f, dc, dd, aL, an, aM, de, y, aN, df, dg, aO, z i
	var aP, ao, aQ, aR, aS, ap, aT, aU, A, C, g, aV, aW, aX, aY, aZ i
	var a0, dh, a1, a2, aq, di, D, a3, dj, dk, h, dl, dm, a4, ar, a5 i
	var dn, E, a6, do, dp, a7, dq, l, dr, ds, a8, a9, as, dt, F, ba i
	var du, dv, bb, d, at, au, bc, bd, be, av, bf, G, bg, H, n, bh i
	var bi, bj, bk, bl, bm, bn, aw, bo, K, bp, L, o, bq, br, bs, bt i
	var bu, bv, dw, bw, bx, ax, dx, N, by, dy, dz, q, dA, dB, bz, bA i
	var ay, dC, O, bB, dD, dE, bC, dF, e, az, aA, bD, bE, bF, aB, bG i
	var P, bH, Q, r, bI, bJ, bK, bL, bM, bN, bO, aC, bP, R, bQ, S i
	var s, bR, bS, bT, bU, bV, bW, dG, bX, bY, aD, dH, T, bZ, dI, dJ i
	var t, dK, dL, b0, aE, b1, dM, U, b2, dN, dO, b3, V, b4, aF, b5 i
	var b6, b7, aG, b8, b9, W, X, w, ca, cb, cc, cd, ce, cf, dP, cg i
	var ch, aH, dQ, Y, ci, dR, dS, Z, cj, aI, ck, cl, cm, aJ, cn, co i
	var aa, ab, x, cp, cq, cr, cs, ct, cu, dT, cv, cw, aK, dU, ac, cx i
	var dV i
	var ad, cy, dW, cz, cA, cB, dX, dY, dZ, cC, cD, d0, ae, af, ag, cE j
	var d1, cF, cG, cH, d2, d3, d4, cI, cJ, d5, cK, cL, d6, d7, d8, cM j
	var cN, d9, ah, ai, cO, ea, cP, cQ, cR, eb, ec, ed, cS, cT, ee, cU j
	var cV, ef, eg, eh, cW, cX, ei, aj, ak, cY, ej, cZ, c0, c1, ek, el j
	var em, c2, c3, en, al, c4, eo, c5, c6, c7, ep, eq, er, c8, c9, es j
	var am j
	_, _ = dF, dS
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if da != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto A
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if db != 0 {
		goto B
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if f == 0 {
		goto b
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if dc == 0 {
		goto b
	}
	dd = *I(p.Add(a, u(f)))
	if dd == 0 {
		goto b
	}
	aL = 0
	an = aL
	aM = aL
C:
	de = *I(p.Add(a, v(u(f))+4))
	y = de + an
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = ad
	aN = aM + 1
	df = *I(p.Add(a, u(f)))
	if u(aN) < u(df) {
		an = an + 32
		aM = aN
		goto C
	}
b:
	dg = 1
	*B(p.Add(a, v(u(l1))+5)) = b(dg)
B:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if z == 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cy = 0
	ao = aP
	aQ = z
D:
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	cz = dW + cy
	aR = aQ + -1
	if aR != 0 {
		cy = cz
		ao = ao + 32
		aQ = aR
		goto D
	}
	if cz == 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	if aS == 0 {
		goto l
	}
	ap = *I(p.Add(a, u(aO)))
	if ap == 0 {
		goto l
	}
	if u(z) < u(ap) {
		goto E
	}
	aT = ap
F:
	aU = aT
	A = 0
G:
	C = aP + A
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8)))
	if cA|cB == 0 {
		goto m
	}
	g = aS + A
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = dX + cA
	aV = g + 8
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aV))) = dY + cB
	aW = 16
	aX = g + aW
	dZ = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(C+aW)), 0, 8)))
	if v(dZ+-1) < v(cC) {
		goto H
	}
	*J(p.Add(a, u(aX))) = cC
H:
	aY = 24
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(C+aY)), 0, 8)))
	aZ = g + aY
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	if v(cD) <= v(d0) {
		goto m
	}
	*J(p.Add(a, u(aZ))) = cD
m:
	a0 = aU + -1
	if a0 != 0 {
		aU = a0
		A = A + 32
		goto G
	}
	dh = *I(p.Add(a, u(c)))
	if dh == 0 {
		goto c
	}
l:
	a1 = 0
	a2 = a1
	aq = a1
I:
	di = *I(p.Add(a, v(u(c))+4))
	D = di + aq
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(D+24)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(D+16)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 8))) = ae
	a3 = a2 + 1
	dj = *I(p.Add(a, u(c)))
	if u(a3) < u(dj) {
		a2 = a3
		aq = aq + 32
		goto I
	}
c:
	return
a:
	return
A:
	if l2 == 0 {
		goto n
	}
	if l3 == 0 {
		goto n
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	if dk != 0 {
		goto J
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if h == 0 {
		goto d
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if dl == 0 {
		goto d
	}
	dm = *I(p.Add(a, u(h)))
	if dm == 0 {
		goto d
	}
	a4 = 0
	ar = a4
	a5 = a4
K:
	dn = *I(p.Add(a, v(u(h))+4))
	E = dn + ar
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(E+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(E+16)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 8))) = af
	a6 = a5 + 1
	do = *I(p.Add(a, u(h)))
	if u(a6) < u(do) {
		ar = ar + 32
		a5 = a6
		goto K
	}
d:
	dp = 1
	*B(p.Add(a, v(u(l2))+5)) = b(dp)
J:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 5, 1))))
	if dq != 0 {
		goto L
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if l == 0 {
		goto e
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if dr == 0 {
		goto e
	}
	ds = *I(p.Add(a, u(l)))
	if ds == 0 {
		goto e
	}
	a8 = 0
	a9 = a8
	as = a8
M:
	dt = *I(p.Add(a, v(u(l))+4))
	F = dt + as
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(F+24)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(F+16)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 8))) = ag
	ba = a9 + 1
	du = *I(p.Add(a, u(l)))
	if u(ba) < u(du) {
		a9 = ba
		as = as + 32
		goto M
	}
e:
	dv = 1
	*B(p.Add(a, v(u(l3))+5)) = b(dv)
L:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto f
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cE = 0
	au = at
	bc = d
N:
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	cF = d1 + cE
	bd = bc + -1
	if bd != 0 {
		cE = cF
		au = au + 32
		bc = bd
		goto N
	}
	if cF == 0 {
		goto f
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	if be == 0 {
		goto o
	}
	av = *I(p.Add(a, u(a7)))
	if av == 0 {
		goto o
	}
	if u(d) < u(av) {
		goto O
	}
	bf = av
P:
	G = 0
	bg = bf
Q:
	H = at + G
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(H+8)), 0, 8)))
	if cG|cH == 0 {
		goto p
	}
	n = be + G
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = d2 + cG
	bh = n + 8
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	*J(p.Add(a, u(bh))) = d3 + cH
	bi = 16
	bj = n + bi
	d4 = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(H+bi)), 0, 8)))
	if v(d4+-1) < v(cI) {
		goto R
	}
	*J(p.Add(a, u(bj))) = cI
R:
	bk = 24
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(H+bk)), 0, 8)))
	bl = n + bk
	d5 = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	if v(cJ) <= v(d5) {
		goto p
	}
	*J(p.Add(a, u(bl))) = cJ
p:
	bm = bg + -1
	if bm != 0 {
		G = G + 32
		bg = bm
		goto Q
	}
o:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	if bn == 0 {
		goto q
	}
	aw = *I(p.Add(a, u(bb)))
	if aw == 0 {
		goto q
	}
	if u(d) < u(aw) {
		goto S
	}
	bo = aw
T:
	K = 0
	bp = bo
U:
	L = at + K
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 8)))
	if cK|cL == 0 {
		goto r
	}
	o = bn + K
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(o))) = d6 + cK
	bq = o + 8
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8)))
	*J(p.Add(a, u(bq))) = d7 + cL
	br = 16
	bs = o + br
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(L+br)), 0, 8)))
	if v(d8+-1) < v(cM) {
		goto V
	}
	*J(p.Add(a, u(bs))) = cM
V:
	bt = 24
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(L+bt)), 0, 8)))
	bu = o + bt
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	if v(cN) <= v(d9) {
		goto r
	}
	*J(p.Add(a, u(bu))) = cN
r:
	bv = bp + -1
	if bv != 0 {
		K = K + 32
		bp = bv
		goto U
	}
q:
	dw = *I(p.Add(a, u(c)))
	if dw == 0 {
		goto f
	}
	bw = 0
	bx = bw
	ax = bw
W:
	dx = *I(p.Add(a, v(u(c))+4))
	N = dx + ax
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(N+24)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(N+8)), 0, 8))) = ah
	by = bx + 1
	dy = *I(p.Add(a, u(c)))
	if u(by) < u(dy) {
		bx = by
		ax = ax + 32
		goto W
	}
f:
	return
E:
	aT = z
	goto F
n:
	if l2 == 0 {
		goto X
	}
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	if dz != 0 {
		goto Y
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if q == 0 {
		goto g
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if dA == 0 {
		goto g
	}
	dB = *I(p.Add(a, u(q)))
	if dB == 0 {
		goto g
	}
	bz = 0
	bA = bz
	ay = bz
Z:
	dC = *I(p.Add(a, v(u(q))+4))
	O = dC + ay
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(O+24)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(O+16)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(O+8)), 0, 8))) = ai
	bB = bA + 1
	dD = *I(p.Add(a, u(q)))
	if u(bB) < u(dD) {
		bA = bB
		ay = ay + 32
		goto Z
	}
g:
	dE = 1
	*B(p.Add(a, v(u(l2))+5)) = b(dE)
Y:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	dF = 18699968
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		goto h
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cO = 0
	aA = az
	bD = e
aa:
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	cP = ea + cO
	bE = bD + -1
	if bE != 0 {
		cO = cP
		aA = aA + 32
		bD = bE
		goto aa
	}
	if cP == 0 {
		goto h
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	if bF == 0 {
		goto s
	}
	aB = *I(p.Add(a, u(bC)))
	if aB == 0 {
		goto s
	}
	if u(e) < u(aB) {
		goto ab
	}
	bG = aB
ac:
	P = 0
	bH = bG
ad:
	Q = az + P
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 8)))
	if cQ|cR == 0 {
		goto t
	}
	r = bF + P
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(r))) = eb + cQ
	bI = r + 8
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8)))
	*J(p.Add(a, u(bI))) = ec + cR
	bJ = 16
	bK = r + bJ
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8)))
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bJ)), 0, 8)))
	if v(ed+-1) < v(cS) {
		goto ae
	}
	*J(p.Add(a, u(bK))) = cS
ae:
	bL = 24
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bL)), 0, 8)))
	bM = r + bL
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8)))
	if v(cT) <= v(ee) {
		goto t
	}
	*J(p.Add(a, u(bM))) = cT
t:
	bN = bH + -1
	if bN != 0 {
		P = P + 32
		bH = bN
		goto ad
	}
s:
	bO = *I(p.Add(a, base.MemoryEA(m, 18699968, 4, 4)))
	if bO == 0 {
		goto u
	}
	aC = *I(p.Add(a, k[66]))
	if aC == 0 {
		goto u
	}
	if u(e) < u(aC) {
		goto af
	}
	bP = aC
ag:
	R = 0
	bQ = bP
ah:
	S = az + R
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 8)))
	if cU|cV == 0 {
		goto v
	}
	s = bO + R
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = ef + cU
	bR = s + 8
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 8)))
	*J(p.Add(a, u(bR))) = eg + cV
	bS = 16
	bT = s + bS
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(S+bS)), 0, 8)))
	if v(eh+-1) < v(cW) {
		goto ai
	}
	*J(p.Add(a, u(bT))) = cW
ai:
	bU = 24
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(S+bU)), 0, 8)))
	bV = s + bU
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	if v(cX) <= v(ei) {
		goto v
	}
	*J(p.Add(a, u(bV))) = cX
v:
	bW = bQ + -1
	if bW != 0 {
		R = R + 32
		bQ = bW
		goto ah
	}
u:
	dG = *I(p.Add(a, u(c)))
	if dG == 0 {
		goto h
	}
	bX = 0
	bY = bX
	aD = bX
aj:
	dH = *I(p.Add(a, v(u(c))+4))
	T = dH + aD
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(T+24)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(T+16)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(T+8)), 0, 8))) = aj
	bZ = bY + 1
	dI = *I(p.Add(a, u(c)))
	if u(bZ) < u(dI) {
		bY = bZ
		aD = aD + 32
		goto aj
	}
h:
	return
O:
	bf = d
	goto P
S:
	bo = d
	goto T
X:
	if l3 == 0 {
		goto ak
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 5, 1))))
	if dJ != 0 {
		goto al
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if t == 0 {
		goto i
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if dK == 0 {
		goto i
	}
	dL = *I(p.Add(a, u(t)))
	if dL == 0 {
		goto i
	}
	b0 = 0
	aE = b0
	b1 = b0
am:
	dM = *I(p.Add(a, v(u(t))+4))
	U = dM + aE
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(U+24)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(U+16)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 8))) = ak
	b2 = b1 + 1
	dN = *I(p.Add(a, u(t)))
	if u(b2) < u(dN) {
		aE = aE + 32
		b1 = b2
		goto am
	}
i:
	dO = 1
	*B(p.Add(a, v(u(l3))+5)) = b(dO)
al:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if V == 0 {
		goto j
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cY = 0
	aF = b4
	b5 = V
an:
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	cZ = ej + cY
	b6 = b5 + -1
	if b6 != 0 {
		cY = cZ
		aF = aF + 32
		b5 = b6
		goto an
	}
	if cZ == 0 {
		goto j
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	if b7 == 0 {
		goto w
	}
	aG = *I(p.Add(a, u(b3)))
	if aG == 0 {
		goto w
	}
	if u(V) < u(aG) {
		goto ao
	}
	b8 = aG
ap:
	b9 = b8
	W = 0
aq:
	X = b4 + W
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(X+8)), 0, 8)))
	if c0|c1 == 0 {
		goto x
	}
	w = b7 + W
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(w))) = ek + c0
	ca = w + 8
	el = *J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8)))
	*J(p.Add(a, u(ca))) = el + c1
	cb = 16
	cc = w + cb
	em = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(X+cb)), 0, 8)))
	if v(em+-1) < v(c2) {
		goto ar
	}
	*J(p.Add(a, u(cc))) = c2
ar:
	cd = 24
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(X+cd)), 0, 8)))
	ce = w + cd
	en = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8)))
	if v(c3) <= v(en) {
		goto x
	}
	*J(p.Add(a, u(ce))) = c3
x:
	cf = b9 + -1
	if cf != 0 {
		b9 = cf
		W = W + 32
		goto aq
	}
	dP = *I(p.Add(a, u(c)))
	if dP == 0 {
		goto j
	}
w:
	cg = 0
	ch = cg
	aH = cg
as:
	dQ = *I(p.Add(a, v(u(c))+4))
	Y = dQ + aH
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(Y+24)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(Y+16)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(Y+8)), 0, 8))) = al
	ci = ch + 1
	dR = *I(p.Add(a, u(c)))
	if u(ci) < u(dR) {
		ch = ci
		aH = aH + 32
		goto as
	}
j:
	return
ab:
	bG = e
	goto ac
af:
	bP = e
	goto ag
ak:
	dS = 18699968
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Z == 0 {
		goto k
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	c4 = 0
	aI = cj
	ck = Z
at:
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	c5 = eo + c4
	cl = ck + -1
	if cl != 0 {
		c4 = c5
		aI = aI + 32
		ck = cl
		goto at
	}
	if c5 == 0 {
		goto k
	}
	cm = *I(p.Add(a, base.MemoryEA(m, 18699968, 4, 4)))
	if cm == 0 {
		goto y
	}
	aJ = *I(p.Add(a, k[66]))
	if aJ == 0 {
		goto y
	}
	if u(Z) < u(aJ) {
		goto au
	}
	cn = aJ
av:
	co = cn
	aa = 0
aw:
	ab = cj + aa
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(ab+8)), 0, 8)))
	if c6|c7 == 0 {
		goto z
	}
	x = cm + aa
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(x))) = ep + c6
	cp = x + 8
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	*J(p.Add(a, u(cp))) = eq + c7
	cq = 16
	cr = x + cq
	er = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(ab+cq)), 0, 8)))
	if v(er+-1) < v(c8) {
		goto ax
	}
	*J(p.Add(a, u(cr))) = c8
ax:
	cs = 24
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(ab+cs)), 0, 8)))
	ct = x + cs
	es = *J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8)))
	if v(c9) <= v(es) {
		goto z
	}
	*J(p.Add(a, u(ct))) = c9
z:
	cu = co + -1
	if cu != 0 {
		co = cu
		aa = aa + 32
		goto aw
	}
	dT = *I(p.Add(a, u(c)))
	if dT == 0 {
		goto k
	}
y:
	cv = 0
	cw = cv
	aK = cv
ay:
	dU = *I(p.Add(a, v(u(c))+4))
	ac = dU + aK
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+24)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+16)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+8)), 0, 8))) = am
	cx = cw + 1
	dV = *I(p.Add(a, u(c)))
	if u(cx) < u(dV) {
		cw = cx
		aK = aK + 32
		goto ay
	}
k:
	goto a
ao:
	b8 = V
	goto ap
au:
	cn = Z
	goto av
}
func Fn63661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, c, k, W, X, Y, l, Z, r, aa, ab, ac, ad, s, ae i
	var af, ag, ah, ai, t, w, aj, ak, al, am, x, an, ao, ap, aq, y i
	var ar, z, A, C, D, e, as, g, at, E, au, F, av, aw, ax, ay i
	var az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, G, aL, aM i
	var aN, aO, aP, K, L, N, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, n, a2, a3, O i
	var P, a4, a5, Q, a6, R, T, V, d, a7, a8 j
	_, _, _, _, _, _, _, _, _, _, _ = ac, ag, aj, al, ap, at, ax, aA, aD, aJ, aO
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if q == o {
		goto f
	}
	c = q
	k = l3 + 4
g:
	if l4 == 0 {
		goto h
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = W
i:
	switch r & 65535 {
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
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	default:
	}
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if O != 0 {
		c = O
		k = k + 4
		goto g
	}
f:
	return 0
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+i(u(l)>>3))), 0, 1))))
	if i(u(Z)>>(uint(l&7)%32))&1 == 0 {
		goto a
	}
	r = l
	goto i
r:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 1))))
	if aY != 0 {
		goto s
	}
	d = 1
t:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aZ + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	default:
	case 7:
		goto y
	}
d:
	goto a
c:
	K = 0
	L = *I(p.Add(a, v(u(c))+12))
	if L == K {
		goto z
	}
	N = L + K
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aS = aQ | aR
	*B(p.Add(a, u(N))) = b(aS)
A:
	goto a
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	if G == 0 {
		goto c
	}
	aL = *I(p.Add(a, v(u(l0))+624))
	aM = *I(p.Add(a, u(c)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i, i, i) i)(m, c, aL, G, 16044356)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
p:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4)))
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 24, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i, i) i)(m, c, aF, aG, 16044356)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
o:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8)))
	if a5 == 0 {
		goto c
	}
	az = m.G0
	f = az - 16
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	Q = 1000000000
	aA = Fn9115(m, 0, Q, f+8)
	a = m.M
	a6 = *J(p.Add(a, v(u(f))+8))
	R = base.I64_div_u_s(a6, Q)
	m.G0 = f + 16
	T = *J(p.Add(a, v(u(l0))+608))
	if T < R {
		goto B
	}
	V = 0
C:
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, j, i) i)(m, c, V, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
n:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if a4 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if y != 21 {
		goto e
	}
	ar = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ar+384)), 0, 4)))
	if z == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1968, 4)))
	if A < 2 {
		goto D
	}
	C = 17905004
E:
	if A != 0 {
		goto F
	}
	D = 17905004
G:
	e = D
H:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	at = base.B2i32(g < 0)
	if g < 0 {
		goto I
	}
	E = e
J:
	au = *I(p.Add(a, v(u(e))+4))
	if g < 0 {
		goto K
	}
	F = g
L:
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 24, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i, i) i)(m, c, E, F, 16044356)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4)))
	if x == 0 {
		goto c
	}
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, c, l0+408, x, 16044356)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
l:
	ai = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if w == 0 {
		goto M
	}
	aj = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, c, l0+140, w, 16044356)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if s == 0 {
		goto c
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, c, l0+40, s, 16044356)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
j:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if P == 0 {
		goto c
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j, i) i)(m, c, P, 1)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto a
	}
b:
	return 0
M:
	al = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, c, 9359917, 0, 16044356)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
e:
	e = y*12 + 17904752
	goto H
D:
	C = 17905172
	goto E
F:
	D = C
	goto G
I:
	E = as
	goto J
K:
	F = au
	goto L
B:
	V = R - T
	goto C
z:
	aT = i(*B(p.Add(a, v(u(c))+16)))
	if aT != 1 {
		goto N
	}
	aU = 1
	*B(p.Add(a, v(u(c))+17)) = b(aU)
	aV = m.G1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = aX
N:
	goto A
s:
	d = 2
	goto t
y:
	a3 = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = d
	goto d
x:
	a2 = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = u(d)
	goto d
w:
	n = *I(p.Add(a, v(u(c))+4))
	a7 = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))) = b(a7)
	a8 = j(v(d) >> 8)
	*B(p.Add(a, v(u(n))+1)) = b(a8)
	*B(p.Add(a, u(n))) = b(d)
	goto d
v:
	a1 = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 2))) = h(d)
	goto d
u:
	a0 = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(d)
	goto d
}
func Fn65769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var cQ, e, cR, a6, a7, ad, y, d, a8, a9, ba, ae, cS, bb, bc, bd i
	var be, cT, cU, D, E, cV, f, cW, cX, cY, z, af, bf, bg, ag, cZ i
	var c0, c1, c2, bh, n, bi, bj, ah, bk, F, bl, bm, bn, G, bo, c3 i
	var bp, c4, bq, ai, br, J, bs, bt, aj, c5, bu, c6, bv, ak, bw, K i
	var bx, by, bz, bA, al, bB, c7, bC, L, c8, A, c9, bD, c, bE, am i
	var da, bF, db, dc, bG, bH, an, bI, o, N, ao, bJ, ap, aq, q, bK i
	var bL, bM, bN, bO, r, ar, bP, O, as, dd, de, bQ, at, bR, bS, P i
	var Q, au, av, aw, df, dg, bT, dh, di, R, ax, ay, bU, az, bV, bW i
	var k, S, bX, C, T, U, aA, aB, l, V, bY, dj, bZ, b0, dk, b1 i
	var dl, b2, aC, b3, dm, dn, aD, do, b4, b5, b6, dp, aE, b7, aF, dq i
	var aG, dr, b8, b9, aH, ca, W, aI, ds, dt, cb, aJ, X, s, cc, cd i
	var ce, aK, cf, cg, aL, aM, ch, du, dv, ci, aN, cj, t, Y, w, ck i
	var aO, aP, dw, dx, cl, aQ, cm, cn, Z, aR, aS, aT, aa, dy, dz, dA i
	var dB, ab, aU, aV, co, aW, cp, cq, cr, cs, ct, cu, cv, aX, aY, dC i
	var cw, aZ, cx, a0, dD, cy, cz, a1, cA, a2, dE, cB, cC, a3, cD, a4 i
	var cE, cF, cG, cH, a5, cI, x, cJ, cK, g, cL, cM, cN, cO, cP, ac i
	cQ = m.G0
	e = cQ - 32
	m.G0 = e
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = cR - a6
	ad = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	d = (ad - y) >> 3
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a9 = *I(p.Add(a, v(u(l0))+16))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	if ad != y {
		goto i
	}
	bb = 1
j:
	bc = l8 + -212
	bd = l7 + 212
	be = 0
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	switch cT + -1 {
	case 0:
		D = be
		goto a
	case 1:
		goto k
	default:
	}
	if ae != 1 {
		D = be
		goto a
	}
	cU = *I(p.Add(a, v(u(l3))+24))
	D = base.B2i32(cU != 0)
a:
	E = Fn65818(m, l4, l5, a6, a7, bd, bc, l1, l2, ae, D, bb, l9)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto l
	}
	if 4294967176 < u(E) {
		g = E
		goto b
	}
	if l5-E < 4 {
		goto m
	}
	f = l4 + E
	if 127 < u(d) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	z = f + 1
e:
	af = l2 + 1032
	if ad != y {
		goto o
	}
	base.MemoryCopy(m, af, l1+1032, i(3552))
	cJ = z
p:
	cK = cJ - l4
	if cK == 0 {
		goto c
	}
	g = cK
b:
	if u(l5) < u(l6) {
		goto q
	}
	if g == -70 {
		goto c
	}
q:
	if 4294967176 < u(g) {
		ac = g
		goto d
	}
	cL = *I(p.Add(a, v(u(l3))+28))
	cM = 7
	if u(cM) < u(cL) {
		goto r
	}
	cN = cM
s:
	if u(g) < u(l6-i(u(l6)>>(uint(cN+-1)%32))+-2) {
		goto t
	}
	cO = 0
u:
	ac = cO
d:
	m.G0 = e + 32
	return ac
i:
	cS = base.I32_div_u_s(a7, d)
	bb = base.B2i32(19 < u(cS))
	goto j
k:
	D = 1
	goto a
c:
	ac = 0
	goto d
m:
	if u(l5) < u(l6) {
		goto v
	}
	cP = 0
w:
	ac = cP
	goto d
l:
	return 0
n:
	if !(32511 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		cW = i(u(d)>>8) | 128
		*B(p.Add(a, u(f))) = b(cW)
		z = f + 2
		goto e
	}
	cX = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(cX)
	cY = d + -32512
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(cY)
	z = f + 3
	goto e
o:
	bf = z + 1
	bg = l4 + l5
	Fn65758(m, e+8, l0, d, l1+1032, af, bf, bg, ae, l7, bd, bc)
	a = m.M
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if 4294967177 <= u(ag) {
		g = ag
		goto b
	}
	cZ = *I(p.Add(a, v(u(e))+12))
	c0 = *I(p.Add(a, v(u(e))+8))
	c1 = *I(p.Add(a, v(u(e))+16))
	c2 = cZ<<4 + c0<<6 + c1<<2
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(c2)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	n = bf + ag
	bi = bg - n
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if u(bi) < 5 {
		x = -70
		goto f
	}
	ah = l2 + 1808
	bk = 1
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+1804)), 0, 2))))
	if F != 0 {
		goto x
	}
	bl = bk
y:
	bm = ah + bl<<2
	bn = -1
	G = d + bn
	bo = a8 + G
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	bp = bm + c3<<3
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	ai = l2 + 1036
	br = 1
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))))
	if J != 0 {
		goto z
	}
	bs = br
A:
	bt = ai + bs<<2
	aj = ba + G
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	bu = bt + c5<<3
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	ak = l2 + 3260
	bw = 1
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+3256)), 0, 2))))
	if K != 0 {
		goto B
	}
	bx = bw
C:
	by = 2
	bz = ak + bx<<(uint(by)%32)
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9+G)), 0, 1))))
	al = 3
	bB = bz + bA<<(uint(al)%32)
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 14727200, 1))))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(L<<(uint(by)%32))), 14727312, 4)))
	A = y + G<<(uint(al)%32)
	c9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 2))))
	bD = c8 & c9
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bD
	c = n + bi + -4
	bE = n + i(u(L)>>(uint(al)%32))
	if u(c) < u(bE) {
		goto D
	}
	am = bE
E:
	da = i(*B(p.Add(a, u(bo))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(da)), 14727248, 1))))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bF<<2)), 14727312, 4)))
	dc = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 6, 2))))
	bG = L & 7
	bH = i(j(db&dc<<(uint(bG)%32)) | j(i(u(bD)>>(uint(L&248)%32))))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bH
	an = bG + bF
	bI = am + i(u(an)>>3)
	if u(c) < u(bI) {
		goto F
	}
	o = bI
G:
	N = i(u(bH) >> (uint(an&504) % 32))
	ao = 32768
	bJ = bC + ao
	ap = -65536
	aq = 16
	q = 1
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak+(bJ&ap-bC)>>(uint(i(u(bJ)>>(uint(aq)%32)))%32)<<(uint(q)%32)+c7<<(uint(q)%32))), 0, 2))))
	bL = bv + ao
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai+(bL&ap-bv)>>(uint(i(u(bL)>>(uint(aq)%32)))%32)<<(uint(q)%32)+c6<<(uint(q)%32))), 0, 2))))
	bN = bq + ao
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+(bN&ap-bq)>>(uint(i(u(bN)>>(uint(aq)%32)))%32)<<(uint(q)%32)+c4<<(uint(q)%32))), 0, 2))))
	r = an & 7
	if bj == 0 {
		goto H
	}
	ar = 24
	bP = 0
	O = i(*B(p.Add(a, u(aj))))
	if u(ar) <= u(O) {
		goto I
	}
	P = O
	Q = r
	au = o
	av = bP
	aw = N
g:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(P<<2)), 14727312, 4)))
	dg = *I(p.Add(a, u(A)))
	R = Q + P
	ax = au
	ay = i(j(df&i(u(dg)>>(uint(av)%32))<<(uint(Q)%32)) | j(aw))
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = ay
	bU = ax + i(u(R)>>3)
	if u(c) < u(bU) {
		goto K
	}
	az = bU
L:
	bV = R & 7
	bW = i(u(ay) >> (uint(R&504) % 32))
	if u(d) < 2 {
		cs = bK
		ct = bW
		cu = bM
		cv = bO
		aX = az
		aY = bV
		goto M
	}
	k = d<<3 + y + -16
	S = bK
	bX = bW
	C = d + -2
	T = bM
	U = bO
	aA = az
	aB = bV
N:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+C)), 0, 1))))
	V = 3
	bY = bt + l<<(uint(V)%32)
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+C)), 0, 1))))
	b0 = bm + bZ<<(uint(V)%32)
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9+C)), 0, 1))))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	b2 = 16
	aC = i(u(dl+T) >> (uint(b2) % 32))
	b3 = 2
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aC<<(uint(b3)%32))), 14727312, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	aD = i(u(dn+U) >> (uint(b2) % 32))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(aD<<(uint(b3)%32))), 14727312, 4)))
	b4 = aC + aB
	b5 = i(j(i(j(dm&T<<(uint(aB)%32))|j(bX))) | j(do&U<<(uint(b4)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = b5
	b6 = bz + b1<<(uint(V)%32)
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	aE = aD + b4
	b7 = aA + i(u(aE)>>(uint(V)%32))
	if u(c) < u(b7) {
		goto O
	}
	aF = b7
P:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	aG = i(u(dq+S) >> 16)
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(aG<<2)), 14727312, 4)))
	b8 = aE & 7
	b9 = i(j(dr&S<<(uint(b8)%32)) | j(i(u(b5)>>(uint(aE&262136)%32))))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = b9
	aH = aG + b8
	ca = aF + i(u(aH)>>3)
	if u(c) < u(ca) {
		goto Q
	}
	W = ca
R:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 14727200, 1))))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aI<<2)), 14727312, 4)))
	dt = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 2))))
	cb = aH & 7
	aJ = i(j(ds&dt<<(uint(cb)%32)) | j(i(u(b9)>>(uint(aH&131064)%32))))
	X = cb + aI
	s = 1
	cc = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+i(u(U)>>(uint(aD)%32))<<(uint(s)%32)+dk<<(uint(s)%32))), 0, 2))))
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai+i(u(T)>>(uint(aC)%32))<<(uint(s)%32)+dj<<(uint(s)%32))), 0, 2))))
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(S)>>(uint(aG)%32))<<(uint(s)%32)+dp<<(uint(s)%32))), 0, 2))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 14727248, 1))))
	if 25 <= u(aK+aI) {
		goto S
	}
	aL = W
	aM = X
	ch = aJ
T:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aK<<2)), 14727312, 4)))
	dv = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+6)), 0, 2))))
	ci = i(j(du&dv<<(uint(aM)%32)) | j(ch))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = ci
	aN = aM + aK
	cj = aL + i(u(aN)>>3)
	if u(c) < u(cj) {
		goto U
	}
	t = cj
V:
	Y = i(u(ci) >> (uint(aN&1016) % 32))
	w = aN & 7
	if bj == 0 {
		goto W
	}
	ck = 0
	if 24 <= u(l) {
		goto X
	}
	Z = l
	aR = Y
	aS = ck
	aT = t
	aa = w
h:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 14727312, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ab = aa + Z
	aU = i(j(dy&i(u(dz)>>(uint(aS)%32))<<(uint(aa)%32)) | j(aR))
	aV = aT
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = aU
	co = aV + i(u(ab)>>3)
	if u(c) < u(co) {
		goto Z
	}
	aW = co
aa:
	cp = ab & 7
	cq = i(u(aU) >> (uint(ab&504) % 32))
	cr = C + -1
	if u(cr) < u(d) {
		k = k + -8
		S = ce
		bX = cq
		C = cr
		T = cd
		U = cc
		aA = aW
		aB = cp
		goto N
	}
	cs = ce
	ct = cq
	cu = cd
	cv = cc
	aX = aW
	aY = cp
M:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 14727312, 4)))
	cw = i(j(dC&cv<<(uint(aY)%32)) | j(ct))
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = cw
	aZ = aY + F
	cx = aX + i(u(aZ)>>3)
	if u(c) < u(cx) {
		goto ab
	}
	a0 = cx
ac:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 14727312, 4)))
	cy = aZ & 7
	cz = i(j(i(u(cw)>>(uint(aZ&131064)%32))) | j(dD&cu<<(uint(cy)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = cz
	a1 = cy + J
	cA = a0 + i(u(a1)>>3)
	if u(c) < u(cA) {
		goto ad
	}
	a2 = cA
ae:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 14727312, 4)))
	cB = a1 & 7
	cC = i(j(i(u(cz)>>(uint(a1&131064)%32))) | j(dE&cs<<(uint(cB)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = cC
	a3 = cB + K
	cD = a2 + i(u(a3)>>3)
	if u(c) < u(cD) {
		goto af
	}
	a4 = cD
ag:
	cE = 1
	cF = a3 & 7
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = i(j(i(u(cC)>>(uint(a3&131064)%32))) | j(cE<<(uint(cF)%32)))
	cG = cF + cE
	cH = a4 + i(u(cG)>>3)
	if u(c) < u(cH) {
		goto ah
	}
	a5 = cH
ai:
	if u(c) <= u(a5) {
		goto aj
	}
	cI = a5 + base.B2i32(cG&7 != 0) - n
	if cI != 0 {
		x = cI
		goto f
	}
aj:
	x = -70
f:
	if 4294967176 < u(x) {
		g = x
		goto b
	}
	if bh == 0 {
		goto ak
	}
	if u(x+bh) < 4 {
		goto c
	}
ak:
	cJ = n + x
	goto p
x:
	bl = bk << (uint(F+-1) % 32)
	goto y
z:
	bs = br << (uint(J+bn) % 32)
	goto A
B:
	bx = bw << (uint(K+-1) % 32)
	goto C
D:
	am = c
	goto E
F:
	o = c
	goto G
H:
	bT = i(*B(p.Add(a, u(aj))))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(bT<<2)), 14727312, 4)))
	di = *I(p.Add(a, u(A)))
	R = r + bT
	ax = o
	ay = i(j(dh&di<<(uint(r)%32)) | j(N))
	goto J
I:
	if O == 24 {
		P = ar
		Q = r
		au = o
		av = bP
		aw = N
		goto g
	}
	as = O + -24
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(as<<2)), 14727312, 4)))
	de = *I(p.Add(a, u(A)))
	bQ = i(j(dd&de<<(uint(r)%32)) | j(N))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bQ
	at = as + r
	bR = o + i(u(at)>>3)
	if u(c) < u(bR) {
		goto al
	}
	bS = bR
am:
	P = ar
	Q = at & 7
	au = bS
	av = as
	aw = i(u(bQ) >> (uint(at&-8) % 32))
	goto g
al:
	bS = c
	goto am
K:
	az = c
	goto L
O:
	aF = c
	goto P
Q:
	W = c
	goto R
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = aJ
	cf = W + i(u(X)>>3)
	if u(c) < u(cf) {
		goto an
	}
	cg = cf
ao:
	aL = cg
	aM = X & 7
	ch = i(u(aJ) >> (uint(X&504) % 32))
	goto T
an:
	cg = c
	goto ao
U:
	t = c
	goto V
W:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 14727312, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ab = w + l
	aU = i(j(dA&dB<<(uint(w)%32)) | j(Y))
	aV = t
	goto Y
X:
	aO = 24
	if l == aO {
		Z = aO
		aR = Y
		aS = ck
		aT = t
		aa = w
		goto h
	}
	aP = l + -24
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aP<<2)), 14727312, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cl = i(j(dw&dx<<(uint(w)%32)) | j(Y))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = cl
	aQ = w + aP
	cm = t + i(u(aQ)>>3)
	if u(c) < u(cm) {
		goto ap
	}
	cn = cm
aq:
	Z = aO
	aR = i(u(cl) >> (uint(aQ&-8) % 32))
	aS = aP
	aT = cn
	aa = aQ & 7
	goto h
ap:
	cn = c
	goto aq
Z:
	aW = c
	goto aa
ab:
	a0 = c
	goto ac
ad:
	a2 = c
	goto ae
af:
	a4 = c
	goto ag
ah:
	a5 = c
	goto ai
r:
	cN = cL
	goto s
t:
	cO = g
	goto u
v:
	cP = -70
	goto w
}
func Fn66409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, o, N, O, P, d, q, r, Q, g, R, S, T, e i
	var s, t, w, h, k, f, x, y, U, z, V, W, X, Y, Z, A i
	var C, aa, ab, ac, ad, l, ae, af, ag, ah, ai, n i
	var D, E, aj, F, G, ak, H, al j
	K = m.G0
	c = K - 112
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = L + -1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(N) <= u(o) {
		n = 0
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+4))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if P == 0 {
		goto e
	}
	d = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
	if -2 < d {
		h = d
		k = 0
		goto d
	}
	q = d ^ -1
	D = *J(p.Add(a, v(u(l0))+4))
	if u(base.I32_wrap_i64(j(v(D)>>32))) < u(q) {
		goto a
	}
	r = base.I32_wrap_i64(D) + q*12
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r+-4)), 0, 4)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 8)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = g
	*J(p.Add(a, v(u(c))+80)) = 0
	R = 19
	*B(p.Add(a, v(u(c))+80)) = b(R)
	*J(p.Add(a, v(u(c))+72)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = E
	aj = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+56)) = aj
	S = m.T0[Q].(func(*base.Module, i, i, i) i)(m, c+72, c+56, c+100)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+100))
	if -1 < e {
		h = e
		k = g
		goto d
	}
	s = -2147483647
	if u(s) < u(e) {
		goto f
	}
	t = s
g:
	w = 0 - t
	*I(p.Add(a, v(u(c))+100)) = w
	h = w
	k = 1
d:
	f = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(c))+96)) = f
	if -2 < f {
		A = h
		C = f
		goto h
	}
	x = f ^ -1
	F = *J(p.Add(a, v(u(l0))+4))
	if u(base.I32_wrap_i64(j(v(F)>>32))) < u(x) {
		goto a
	}
	y = base.I32_wrap_i64(F) + x*12
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 8)))
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = z
	*J(p.Add(a, v(u(c))+80)) = 0
	V = 19
	*B(p.Add(a, v(u(c))+80)) = b(V)
	*J(p.Add(a, v(u(c))+48)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = G
	ak = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+32)) = ak
	W = m.T0[U].(func(*base.Module, i, i, i) i)(m, c+48, c+32, c+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+96))
	Z = *I(p.Add(a, v(u(c))+100))
	A = Z
	C = Y
h:
	*I(p.Add(a, v(u(c))+88)) = C
	*I(p.Add(a, v(u(c))+84)) = A
	aa = i(*B(p.Add(a, v(u(l1))+12)))
	ab = aa | k
	*B(p.Add(a, v(u(c))+81)) = b(ab)
i:
	ad = *I(p.Add(a, u(l0)))
	l = O + o*12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	H = *J(p.Add(a, u(l)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ag
	*B(p.Add(a, v(u(c))+80)) = b(af)
	*J(p.Add(a, v(u(c))+24)) = H
	al = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+8)) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = H
	ah = m.T0[ae].(func(*base.Module, i, i, i) i)(m, c+24, c+8, ad)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	n = ah
c:
	m.G0 = c + 112
	return n
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 8))) = -1
	ac = 0
	*B(p.Add(a, v(u(c))+81)) = b(ac)
	goto i
a:
	n = 0
	goto c
b:
	return 0
f:
	t = e
	goto g
}
