package p104

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p103"
	"sync/atomic"
	p "unsafe"
)

func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, bI, f, Y, ap, aI, aJ, aq, C, ar, N, aK, aL, aM, aN, Z i
	var aa, aO, aP, bJ, aQ, aR, aS, as, D, at, O, aT, aU, aV, aW, ab i
	var ac, aX, aY, bK, aZ, a0, au, E, av, P, a1, a2, a3, a4, ad, ae i
	var a5, a6, bL, a7, a8, aw, F, ax, Q, a9, ba, bb, bc, af, ag, bd i
	var be, bM, ah, R, bN, bO, bf, bg, ai, bP, bQ, bR, bS, ay, bT, l i
	var bh, az, bi, bj, bU, S, bV, bk, bW, d, bl, bm, bn, aj, e, bX i
	var q, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aA, r, aB, G, bo i
	var bp, b, n, aC, s, j, g, h, b8, b9, ca, c, H, T, U, V i
	var bq, x, cb, ak, br, aD, al, t, w, bs, bt, bu, bv, W, bw, bx i
	var aE, K, aF, X, by, bz, bA, bB, am, an, bC, bD, cc, cd, ce, cf i
	var bE, aG, cg, ch, ci, cj, ck, cl, cm, y, cn, o, co, bF, bG, ao i
	var cp, cq, cr, cs, aH, ct, cu, cv, L, cw, cx, cy, cz, cA, cB, cC i
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, bH, cM, cN, cO, z i
	_ = cB
	A = 0
	bI = m.G0
	f = bI - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = A
	*I(p.Add(a, v(u(f))+8)) = A
	if l3 == A {
		z = A
		goto c
	}
	if l2 == 0 {
		z = A
		goto c
	}
	if l4 == 0 {
		z = A
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ap = 1053265
	aI = 753884
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if aJ != 0 {
		goto u
	}
	aO = aI
	aP = 0
v:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if aP-bJ != 0 {
		goto w
	}
	ah = ap
	R = 65536
h:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	*I(p.Add(a, v(u(l5))+16)) = bN&-196609 | R
	bg = ah
	ai = R
x:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 116, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 40, 1))))
	if bQ&16 == 0 {
		goto y
	}
	if ai == 65536 {
		goto z
	}
	if ai == 131072 {
		goto A
	}
	if ai != 196608 {
		l = l4
		goto e
	}
	l = bg
e:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4)))
	az = *I(p.Add(a, v(u(l0))+868))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4)))
	bj = *I(p.Add(a, v(u(l0))+876))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 104, 4)))
	S = m.T0[bU].(func(*base.Module) i)(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if S < 1 {
		d = 0
		goto B
	}
	bk = Fn3730(m, S*20, 527806, 1453)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bk == 0 {
		goto d
	}
	d = bk
B:
	bl = 0
	if bl < S {
		goto C
	}
	bm = bl
D:
	bn = 0
	aj = bn
	e = bn
E:
	if bm == aj {
		goto F
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	q = m.T0[bX].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if q == 0 {
		r = e
		goto b
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bZ == 0 {
		r = e
		goto b
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if b0&bj != 0 {
		r = e
		goto b
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if b1&bi != 0 {
		r = e
		goto b
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if b2&az != 0 {
		r = e
		goto b
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if b3&bh != 0 {
		r = e
		goto b
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 116, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 40, 1))))
	if b5&8 != 0 {
		goto G
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if b6 != 0 {
		goto p
	}
	r = e
b:
	aj = aj + 1
	e = r
	goto E
c:
	m.G0 = f + 16
	return z
H:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	bf = bO & 196608
	if bf == 0 {
		l = l4
		goto e
	}
	bg = 1053265
	ai = bf
	goto x
w:
	aQ = 196608
	aR = 1063849
	aS = i(*B(p.Add(a, u(l4))))
	if aS != 0 {
		goto I
	}
	aX = aR
	aY = 0
J:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if aY-bK != 0 {
		goto K
	}
	ah = 1053295
	R = aQ
	goto h
u:
	aq = l4 + 1
	C = aI
	ar = 12
	N = aJ
L:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if N&255 != aK {
		Z = C
		aa = N
		goto i
	}
	if aK == 0 {
		Z = C
		aa = N
		goto i
	}
	if ar == 0 {
		Z = C
		aa = N
		goto i
	}
	aL = 1
	aM = C + aL
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if aN != 0 {
		aq = aq + aL
		C = aM
		ar = ar + -1
		N = aN
		goto L
	}
	Z = aM
	aa = 0
i:
	aO = Z
	aP = aa & 255
	goto v
K:
	aZ = 1035494
	a0 = i(*B(p.Add(a, u(l4))))
	if a0 != 0 {
		goto M
	}
	a5 = aZ
	a6 = 0
N:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if a6-bL == 0 {
		ah = ap
		R = aQ
		goto h
	}
	a7 = 1064173
	a8 = i(*B(p.Add(a, u(l4))))
	if a8 != 0 {
		goto O
	}
	bd = a7
	be = 0
P:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	if be-bM != 0 {
		goto H
	}
	ah = ap
	R = 131072
	goto h
I:
	as = l4 + 1
	D = aR
	at = 10
	O = aS
Q:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if O&255 != aT {
		ab = D
		ac = O
		goto j
	}
	if aT == 0 {
		ab = D
		ac = O
		goto j
	}
	if at == 0 {
		ab = D
		ac = O
		goto j
	}
	aU = 1
	aV = D + aU
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if aW != 0 {
		as = as + aU
		D = aV
		at = at + -1
		O = aW
		goto Q
	}
	ab = aV
	ac = 0
j:
	aX = ab
	aY = ac & 255
	goto J
M:
	au = l4 + 1
	E = aZ
	av = 8
	P = a0
R:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if P&255 != a1 {
		ad = E
		ae = P
		goto k
	}
	if a1 == 0 {
		ad = E
		ae = P
		goto k
	}
	if av == 0 {
		ad = E
		ae = P
		goto k
	}
	a2 = 1
	a3 = E + a2
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if a4 != 0 {
		au = au + a2
		E = a3
		av = av + -1
		P = a4
		goto R
	}
	ad = a3
	ae = 0
k:
	a5 = ad
	a6 = ae & 255
	goto N
O:
	aw = l4 + 1
	F = a7
	ax = 8
	Q = a8
S:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if Q&255 != a9 {
		af = F
		ag = Q
		goto l
	}
	if a9 == 0 {
		af = F
		ag = Q
		goto l
	}
	if ax == 0 {
		af = F
		ag = Q
		goto l
	}
	ba = 1
	bb = F + ba
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if bc != 0 {
		aw = aw + ba
		F = bb
		ax = ax + -1
		Q = bc
		goto S
	}
	af = bb
	ag = 0
l:
	bd = af
	be = ag & 255
	goto P
z:
	l = 1044075
	goto e
y:
	Fn2571(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn2573(m, 527806, 1240, 62996)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ay = 0
	Fn2574(m, 20, 158, ay, ay)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	z = ay
	goto c
A:
	l = 1053295
	goto e
a:
	return 0
d:
	z = 0
	goto c
C:
	bm = S
	goto D
F:
	if e < 1 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 0
	if e == 1 {
		goto r
	}
	*I(p.Add(a, v(u(d))+12)) = d + 20
	aB = e + -2
	G = d
T:
	if aB == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G+32)), 0, 4))) = G + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(G+36)), 0, 4))) = G
	aB = aB + -1
	G = G + 20
	goto T
p:
	aA = d + e*20
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 8))) = 0
	*I(p.Add(a, u(aA))) = q
	*I(p.Add(a, v(u(aA))+4)) = 0
	r = e + 1
	goto b
G:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if b7 == 0 {
		r = e
		goto b
	}
	goto p
q:
	b = 0
	n = 4
	aC = 8
	s = 1
	j = -1
	g = f + 12
	h = f + aC
	Fn240(m, b, n, aC, b, b, b, b, s, j, g, h)
	a = m.M
	Fn240(m, b, n, b, b, b, b, b, s, j, g, h)
	a = m.M
	Fn240(m, b, n, b, b, b, b, b, 3, j, g, h)
	a = m.M
	Fn240(m, b, b, b, 12288, b, b, b, s, j, g, h)
	a = m.M
	Fn240(m, b, b, b, 524288, b, b, b, s, j, g, h)
	a = m.M
	Fn240(m, b, b, b, 245952, b, b, b, s, j, g, h)
	a = m.M
	Fn240(m, b, b, b, b, b, b, b, s, j, g, h)
	a = m.M
	Fn240(m, b, b, b, b, s, b, b, n, j, g, h)
	a = m.M
	Fn240(m, b, b, n, b, b, b, b, n, j, g, h)
	a = m.M
	Fn240(m, b, s, b, b, b, b, b, n, j, g, h)
	a = m.M
	Fn240(m, b, aC, b, b, b, b, b, n, j, g, h)
	a = m.M
	Fn240(m, b, b, b, n, b, b, b, n, j, g, h)
	a = m.M
	b8 = Fn241(m, g, h)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto V
	}
	Fn3734(m, d, 527806, 1521)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = b
	goto c
r:
	*I(p.Add(a, v(u(f))+12)) = d
	bp = d + e*20
	*I(p.Add(a, base.MemoryEA(m, v(u(bp+-8)), 0, 4))) = 0
	*I(p.Add(a, v(u(f))+8)) = bp + -20
	goto q
U:
	bo = 20
	*I(p.Add(a, base.MemoryEA(m, v(u(d+(e+-1)*bo)), 16, 4))) = d + e*bo + -40
	goto r
V:
	c = 0
	H = 6
	T = -1
	U = f + 12
	V = f + 8
	Fn240(m, c, c, c, c, c, 771, c, H, T, U, V)
	a = m.M
	bq = 64
	Fn240(m, c, c, c, c, bq, c, c, H, T, U, V)
	a = m.M
	Fn240(m, c, H, c, c, c, c, c, H, T, U, V)
	a = m.M
	Fn240(m, c, H, c, c, bq, c, c, H, T, U, V)
	a = m.M
	Fn240(m, c, c, c, c, c, c, c, 3, T, U, V)
	a = m.M
	x = Fn3730(m, S<<2+320, 527806, 1564)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if x == 0 {
		goto W
	}
	ak = x
	br = f + 12
X:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	if aD != 0 {
		goto Y
	}
	al = -1
	t = ak
	w = 0
Z:
	if w == 5056 {
		goto aa
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[0]))), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[1]))), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[2]))), 0, 4)))
	if bu == 0 {
		goto ab
	}
	if bu&(bj^al) == 0 {
		W = t
		goto f
	}
ab:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[3]))), 0, 4)))
	if bv == 0 {
		goto ac
	}
	if bv&(bi^al) == 0 {
		W = t
		goto f
	}
ac:
	if bt == 0 {
		goto ad
	}
	if bt&(az^al) == 0 {
		W = t
		goto f
	}
ad:
	if bs == 0 {
		goto ae
	}
	if bs&(bh^al) == 0 {
		W = t
		goto f
	}
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = w + 9362128
	W = t + 4
f:
	t = W
	w = w + 64
	goto Z
W:
	Fn3734(m, d, 527806, 1566)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto d
Y:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = cN
	ak = ak + 4
	br = aD + 12
	goto X
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 0
	bw = 780750
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bx != 0 {
		goto af
	}
	bC = bw
	bD = 0
ag:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))))
	if bD-cc != 0 {
		aG = l
		goto ah
	}
	cd = Fn242(m, 869177, f+12, f+8, x, l5)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto ai
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if cf == 58 {
		goto aj
	}
	bE = l + 7
ak:
	aG = bE
ah:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if cg == 0 {
		goto al
	}
	ch = Fn242(m, aG, f+12, f+8, x, l5)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn3734(m, x, 527806, 1590)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ch == 0 {
		goto s
	}
am:
	y = Fn4780(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if y == 0 {
		goto an
	}
	o = 0
ao:
	if l1 != 0 {
		goto ap
	}
	bF = -1
aq:
	if o < bF {
		goto ar
	}
	bG = f + 12
as:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if ao == 0 {
		goto at
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if cp == 0 {
		goto au
	}
	cq = *I(p.Add(a, u(ao)))
	cr = Fn4792(m, y, cq)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto av
	}
au:
	bG = ao + 12
	goto as
al:
	Fn3734(m, x, 527806, 1590)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto am
s:
	Fn3734(m, d, 527806, 1593)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
ai:
	Fn3734(m, x, 527806, 1590)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto s
af:
	aE = l + 1
	K = bw
	aF = 6
	X = bx
aw:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if X&255 != by {
		am = K
		an = X
		goto m
	}
	if by == 0 {
		am = K
		an = X
		goto m
	}
	if aF == 0 {
		am = K
		an = X
		goto m
	}
	bz = 1
	bA = K + bz
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if bB != 0 {
		aE = aE + bz
		K = bA
		aF = aF + -1
		X = bB
		goto aw
	}
	am = bA
	an = 0
m:
	bC = am
	bD = an & 255
	goto ag
aj:
	bE = l + 8
	goto ak
an:
	Fn3734(m, d, 527806, 1602)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto d
t:
	o = bH + 1
	goto ao
ax:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn4778(m, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = y
	z = y
	goto c
g:
	Fn4778(m, y)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
at:
	Fn3734(m, d, 527806, 1649)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn237(m, l3, y)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto ax
	}
	goto g
av:
	Fn3734(m, d, 527806, 1640)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto g
ar:
	aH = 0
	if l1 == aH {
		L = aH
		goto n
	}
	if o < 0 {
		L = aH
		goto n
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ct <= o {
		L = 0
		goto n
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu+o<<2)), 0, 4)))
	L = cv
n:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if cw&az != 0 {
		goto ay
	}
	cx = *I(p.Add(a, v(u(l0))+872))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 1))))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy<<3)), 9361952, 4)))
	if cx&cz == 0 {
		goto az
	}
ay:
	if l1 == 0 {
		goto o
	}
	if o < 0 {
		goto o
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cA <= o {
		goto o
	}
	cB = Fn4787(m, l1, o)
	a = m.M
o:
	bH = o + -1
	goto t
ap:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bF = co
	goto aq
az:
	cC = Fn4792(m, y, L)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		bH = o
		goto t
	}
	Fn3734(m, d, 527806, 1623)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5206(m *base.Module, l0 int32) int32 {
	a := m.M
	var ap, b, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, h, aG, aH, aI, o, aJ, aK, aL, L, aM, aN, aO, aP, aQ i
	var aR, N, aS, q, aT, aU, aV, aW, aX, aY, aZ, O, a0, a1, P, a2 i
	var a3, Q, a4, j, a5, R, S, T, a6, a7, a8, a9, ba, bb, V, bc i
	var bd, be, r, e, bf, bg, s, bh, W, t, w, bi, bj, bk, k, l i
	var bl, d, bm, bn, bo, bp, bq, X, n, br, bs, bt, bu, Y, bv, bw i
	var bx, by, Z, bz, bA, bB, aa, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, ab, bS, bT, bU, ac, bV, bW, bX, x i
	var bY, bZ, y, z, b0, ad, A, C, D, b1, b2, b3, c, b4, ae, b5 i
	var af, E, ag, b6, ah, F, b7, G, b8, b9, ca, cb, ai, cc, cd, aj i
	var ce, cf, cg, ak, ch, ci, cj, H, ck, cl, cm, cn, f, co, al, am i
	var cp, cq, cr, an, cs, ct, J, cu, cv, cw, cx, cy, cz, cA, ao, cB i
	var cC, cD, cE, cF, cG, cH, K, cI, g i
	_, _, _, _, _ = aw, ay, cy, cB, cF
	ap = m.G0
	b = ap - 16
	m.G0 = b
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(208), 4)))))
	if aq == 0 {
		goto y
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = i(u(ar^-1)>>7) & 1
c:
	m.G0 = b + 16
	return g
y:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	at = Fn9564(m, as)
	a = m.M
	if at != 0 {
		g = 0
		goto c
	}
	au = i(*B(p.Add(a, v(u(l0))+133)))
	if au&1 != 0 {
		av = *I(p.Add(a, v(u(l0))+204))
		aw = Fn9562(m, av)
		a = m.M
		ax = *I(p.Add(a, v(u(l0))+132))
		g = i(u(ax^-1)>>7) & 1
		goto c
	}
	ay = Fn2576(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn5568(m, l0, 9490808, l0+180, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto z
	}
	aC = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aC | 1048576
z:
	aD = Fn5415(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto A
	}
	aF = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aF | 64
A:
	*I(p.Add(a, v(u(l0))+124)) = -1
	h = Fn5375(m, l0, 87, b+8, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if h == 0 {
		goto B
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aH == 0 {
		goto C
	}
	aI = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aI | 16
C:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if o == 0 {
		goto i
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if aJ != 258 {
		goto D
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 524563, 467, 130047)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 34, 168, L, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aN | 128
i:
	Fn4965(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = 1
E:
	aS = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aS | N
F:
	q = Fn5375(m, l0, 663, b+8, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if q == 0 {
		goto G
	}
	aU = i(*B(p.Add(a, v(u(l0))+132)))
	if aU&16 != 0 {
		goto j
	}
	aV = Fn5372(m, l0, 85, -1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if -1 < aV {
		goto j
	}
	aX = Fn5372(m, l0, 86, -1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX < 0 {
		goto H
	}
j:
	aZ = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = aZ | 128
H:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if O != 0 {
		goto I
	}
	P = -1
J:
	*I(p.Add(a, v(u(l0))+128)) = P
	Fn5191(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = 1024
K:
	a4 = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = a4 | Q
L:
	j = Fn5375(m, l0, 83, b+8, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if j == 0 {
		goto M
	}
	*I(p.Add(a, v(u(l0))+136)) = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if R < 1 {
		goto k
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	*I(p.Add(a, v(u(l0))+136)) = T
	if R == 1 {
		goto k
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	*I(p.Add(a, v(u(l0))+136)) = a6<<8 | T
k:
	a7 = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = a7 | 2
	Fn1157(m, j)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+136))
	if a9 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 524563, 508, 130047)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 34, 169, V, V)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
N:
	be = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = be | 128
l:
	r = 0
	*I(p.Add(a, v(u(l0))+140)) = r
	e = Fn5375(m, l0, 126, b+8, r)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if e == 0 {
		goto O
	}
	bg = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bg | 4
	s = r
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = s
	if e != 0 {
		goto Q
	}
	W = -1
R:
	if W <= s {
		goto S
	}
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	if e == w {
		k = w
		goto d
	}
	if t < 0 {
		k = w
		goto d
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bi <= t {
		k = 0
		goto d
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+t<<2)), 0, 4)))
	k = bk
d:
	l = Fn4149(m, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch l + -129 {
	case 0:
		d = 1
		goto b
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5, 6, 7, 9:
		goto m
	case 8, 10:
		goto X
	default:
	}
	if l == 180 {
		goto Y
	}
	if l == 297 {
		goto Z
	}
	if l != 910 {
		goto m
	}
	d = 256
b:
	bm = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, v(u(l0))+140)) = bm | d
m:
	bn = *I(p.Add(a, v(u(b))+8))
	s = bn + 1
	goto P
a:
	return 0
B:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if aR == -1 {
		goto F
	}
	N = 128
	goto E
D:
	aO = Fn1024(m, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+124)) = aO
	goto i
G:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if a3 == -1 {
		goto L
	}
	Q = 128
	goto K
I:
	a0 = Fn1024(m, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	P = a0
	goto J
M:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if bd == -1 {
		goto l
	}
	goto N
e:
	X = 0
	n = Fn5375(m, l0, 71, b+8, X)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if n == 0 {
		goto aa
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bs < 1 {
		Y = X
		goto ab
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	Y = bu
ab:
	*I(p.Add(a, v(u(l0))+144)) = Y
	bv = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bv | 8
	Fn1157(m, n)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
n:
	Z = Fn5375(m, l0, 82, b+8, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+148)) = Z
	if Z != 0 {
		goto o
	}
	bA = *I(p.Add(a, v(u(b))+8))
	if bA == -1 {
		goto o
	}
	bB = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bB | 128
o:
	aa = Fn5375(m, l0, 90, b+8, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+152)) = aa
	if aa != 0 {
		goto p
	}
	bD = *I(p.Add(a, v(u(b))+8))
	if bD == -1 {
		goto p
	}
	bE = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bE | 128
p:
	bF = *I(p.Add(a, v(u(l0))+40))
	bG = *I(p.Add(a, v(u(l0))+28))
	bH = Fn5335(m, bF, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto f
	}
	bJ = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bJ | 32
	bK = *I(p.Add(a, v(u(l0))+152))
	bL = Fn5209(m, l0, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto f
	}
	bN = Fn5349(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn5210(m, bN, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto f
	}
	bR = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bR | 8192
f:
	ab = Fn5375(m, l0, 85, b+8, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+164)) = ab
	if ab != 0 {
		goto q
	}
	bT = *I(p.Add(a, v(u(b))+8))
	if bT == -1 {
		goto q
	}
	bU = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bU | 128
q:
	ac = Fn5375(m, l0, 666, b+8, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = ac
	if ac != 0 {
		goto r
	}
	bW = *I(p.Add(a, v(u(b))+8))
	if bW == -1 {
		goto r
	}
	bX = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bX | 128
r:
	x = Fn5375(m, l0, 103, b+12, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = x
	if x != 0 {
		goto ac
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if bZ != -1 {
		goto s
	}
ac:
	y = 0
	z = x
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = y
	if z != 0 {
		goto ae
	}
	ad = -1
af:
	if ad <= y {
		goto t
	}
	A = *I(p.Add(a, v(u(l0))+160))
	C = *I(p.Add(a, v(u(b))+12))
	D = 0
	if A == D {
		c = D
		goto g
	}
	if C < 0 {
		c = D
		goto g
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if b1 <= C {
		c = 0
		goto g
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+C<<2)), 0, 4)))
	c = b3
g:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b4 != 0 {
		goto ag
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ae != 0 {
		goto ah
	}
	af = -1
ai:
	if af < 1 {
		goto aj
	}
ag:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if E == 0 {
		goto ak
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if 0 < ag {
		goto al
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	G = b6
u:
	*I(p.Add(a, v(u(c))+12)) = G & 32895
am:
	b8 = *I(p.Add(a, v(u(b))+12))
	b9 = *I(p.Add(a, v(u(l0))+160))
	y = b8 + 1
	z = b9
	goto ad
O:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if bp == -1 {
		goto e
	}
	bq = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = bq | 128
	goto e
S:
	Fn4796(m, e, 1468)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto e
Q:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = bh
	goto R
Z:
	d = 128
	goto b
W:
	d = 64
	goto b
Y:
	d = 32
	goto b
X:
	d = 16
	goto b
U:
	d = 8
	goto b
V:
	d = 4
	goto b
T:
	d = 2
	goto b
aa:
	bx = *I(p.Add(a, v(u(b))+8))
	if bx == -1 {
		goto n
	}
	by = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = by | 128
	goto n
t:
	aj = Fn5375(m, l0, 290, b+8, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+172)) = aj
	if aj != 0 {
		goto v
	}
	cf = *I(p.Add(a, v(u(b))+8))
	if cf == -1 {
		goto v
	}
	cg = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = cg | 128
v:
	ak = Fn5375(m, l0, 291, b+8, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+176)) = ak
	if ak != 0 {
		goto w
	}
	ci = *I(p.Add(a, v(u(b))+8))
	if ci == -1 {
		goto w
	}
	cj = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = cj | 128
w:
	H = 0
an:
	*I(p.Add(a, v(u(b))+8)) = H
	ck = *I(p.Add(a, v(u(l0))+56))
	cl = Fn5430(m, ck)
	a = m.M
	if cl <= H {
		goto x
	}
	cm = *I(p.Add(a, v(u(b))+8))
	cn = *I(p.Add(a, v(u(l0))+56))
	f = Fn5434(m, cn, cm)
	a = m.M
	if f != 0 {
		goto ao
	}
	al = 0
ap:
	am = Fn4149(m, al)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if am != 857 {
		goto aq
	}
	cq = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = cq | 4096
aq:
	if f != 0 {
		goto ar
	}
	an = 0
as:
	if an == 0 {
		goto h
	}
	cs = Fn5211(m, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto at
	}
	J = am + -82
	if 8 < u(J) {
		goto h
	}
	if i(base.Ui32(i(297))>>(uint(J&65535)%32))&1 == 0 {
		goto h
	}
	cu = *I(p.Add(a, v(u(l0))+132))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 9598636, 4)))
	*I(p.Add(a, v(u(l0))+132)) = cu | cv
h:
	cw = *I(p.Add(a, v(u(b))+8))
	H = cw + 1
	goto an
s:
	cd = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = cd | 128
	goto t
aj:
	Fn2571(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn2573(m, 524563, 360, 251232)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ai = 0
	Fn2574(m, 11, 143, ai, ai)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto s
ae:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ad = b0
	goto af
ah:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = b5
	goto ai
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 32895
	goto am
al:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = F
	if ag == 1 {
		G = F
		goto u
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 1, 1))))
	G = b7<<8 | F
	goto u
x:
	cy = Fn5428(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = cA | 256
	ao = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(208), 4))), u(ao))
	cB = Fn2578(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, v(u(l0))+132))
	cE = *I(p.Add(a, v(u(l0))+204))
	cF = Fn9562(m, cE)
	a = m.M
	if cD&128 == 0 {
		g = ao
		goto c
	}
	Fn2571(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn2573(m, 524563, 660, 130047)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 34, 158, K, K)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	g = K
	goto c
at:
	cx = *I(p.Add(a, v(u(l0))+132))
	*I(p.Add(a, v(u(l0))+132)) = cx | 512
	goto x
ao:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	al = co
	goto ap
ar:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	an = base.B2i32(0 < cr)
	goto as
}
func Fn13240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a2, g, a3, G, H, ab, a4, h, ac, K, c, L, e, r, N i
	var ad, ae, a5, f, a6, a7, a8, a9, ba, bb, O, bc, bd, be, bf, w i
	var af, bg, bh, bi, x, y, z, P, ag, ah, A, bj, bk, bl, C, bm i
	var bn, bo, bp, ai, aj, bq, br, Q, bs, bt, bu, bv, bw, R, bx, ak i
	var by, bz, bA, al, bB, bC, am, bD, bE, an, ao, ap, aq, bF, bG, bH i
	var bI, bJ, bK, bL, ar, bM, as, bN, bO, at, bP, au, bQ, bR, bS, bT i
	var D, bU, av, aw, bV, bW, bX, T, bY, bZ, b0, b1, b2, b3, F, b4 i
	var b5, ax, ay, az, aA, aB, b6, b7, b8, b9, ca, cb, cc, aC, cd, aD i
	var n, k, s, o, aE, ce, cf, cg, ch, ci, cj, aF, ck, cl, cm, cn i
	var aG, co, cp, U, cq, aH, cr, cs, ct, cu, cv, cw, aI, cx, cy, aJ i
	var cz, cA, cB, cC, cD, cE, t, cF, aK, cG, cH, cI, aL, q, cJ, cK i
	var cL, cM, cN, cO, cP, aM, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ i
	var c0, c1, aN, c2, c3, aO, c4, c5, aP, aQ, c6, V, aR, E, d, W i
	var c7, aS, c8, c9, da, aT, db, dc, dd, de, l i
	var df, aU, dg, aV, X, dh, di, aW, dj, aX, dk, aY, Y, dl, dm, aZ j
	var a0, Z, dn, do, a1, dp, dq j
	_, _ = bS, co
	aa = 0
	a2 = m.G0
	g = a2 - 48
	m.G0 = g
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = aa
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H != 0 {
		goto q
	}
	ab = 0
	n = G
	k = aa
	s = ab
	o = ab
c:
	aE = *I(p.Add(a, u(l2)))
	if aE == 0 {
		goto d
	}
	if k != 0 {
		goto h
	}
	if aE != 1 {
		goto h
	}
	if H == 0 {
		goto r
	}
	ce = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 184, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	*I(p.Add(a, v(u(g))+4)) = ci
	*I(p.Add(a, u(g))) = cg
	Fn52178(m, 1054, 0, g)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
d:
	l = -1
b:
	m.G0 = g + 48
	return l
q:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	h = H
	ac = 0
	K = a4
s:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if K == 0 {
		goto t
	}
	L = K
u:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 524, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	N = *I(p.Add(a, v(u(e))+8))
	if N == c {
		goto v
	}
	if r == 0 {
		goto w
	}
	df = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 136, 8)))
	aU = 4611686018427387904
	*J(p.Add(a, v(u(r))+136)) = df | aU
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 8)))
	*J(p.Add(a, v(u(r))+144)) = dg | aU
i:
	if N != 0 {
		L = N
		goto u
	}
t:
	P = ac
	ag = 0
x:
	ah = *I(p.Add(a, u(h)))
	if ah != 0 {
		h = ah
		ac = P
		K = ag
		goto s
	}
	aD = P
y:
	n = h
	k = 0
	s = aD
	o = c
	goto c
j:
	if A == 0 {
		aD = f
		goto y
	}
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	if A == bj {
		goto z
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 220, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 48, 8)))
	C = *I(p.Add(a, v(u(e))+112))
	if C == 0 {
		goto A
	}
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 136, 8)))
	*J(p.Add(a, v(u(C))+136)) = dl | Y
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 8)))
	*J(p.Add(a, v(u(C))+144)) = dm | Y
k:
	Fn13124(m, l0, A)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(h))+20))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 494, 1))))
	if bo != 0 {
		goto f
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if bp == 0 {
		goto f
	}
	if f == 15 {
		goto B
	}
	if f != 3 {
		goto f
	}
B:
	ai = -1
	aj = Fn9798(m, 180)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if aj == 0 {
		l = ai
		goto b
	}
	br = *I(p.Add(a, v(u(l0))+128))
	Q = Fn13242(m, aj, br, l0, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = Q
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 460, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 172, 4))) = bu
	bv = Fn13243(m, Q, l1, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		l = ai
		goto b
	}
f:
	R = 0
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 460, 4)))
	if ak == R {
		n = h
		k = R
		s = f
		o = c
		goto c
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 188, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 468, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4)))
	if bz < bA {
		n = h
		k = R
		s = f
		o = c
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 116, 4)))
	am = m.T0[bC].(func(*base.Module, i) i)(m, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l1))+1024))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 460, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 196, 1))))
	ap = i(*S(p.Add(a, v(u(c))+468)))
	if ap < ao {
		goto C
	}
	aq = ap
D:
	*B(p.Add(a, v(u(an))+196)) = b(aq)
	bF = *I(p.Add(a, u(l2)))
	Fn13124(m, l0, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 1
	*B(p.Add(a, v(u(l0))+103)) = b(bH)
	bI = *I(p.Add(a, v(u(h))+20))
	bJ = *I(p.Add(a, v(u(l0))+128))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 20, 4)))
	if am == 13 {
		goto E
	}
	if am != 1 {
		ar = 0
		goto F
	}
E:
	bL = *I(p.Add(a, u(l3)))
	ar = bL
F:
	Fn13244(m, l1, bI, bK, l0, ar)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
l:
	l = 0
	goto b
v:
	if r == 0 {
		goto G
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	if ad != 11 {
		f = ad
		goto H
	}
G:
	ae = 11
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if a5 == 0 {
		z = ae
		goto e
	}
	f = ae
H:
	if u(a3) < 2 {
		goto I
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 168, 4)))
	if c != a7 {
		z = f
		goto e
	}
	a8 = *I(p.Add(a, u(l2)))
	A = a8
	goto j
w:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if aV == 0 {
		goto i
	}
	*J(p.Add(a, v(u(e))+128)) = aV | 4611686018427387904
	goto i
e:
	P = z
	ag = L
	goto x
I:
	a9 = *I(p.Add(a, v(u(h))+12))
	ba = *I(p.Add(a, v(u(h))+16))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	O = Fn23984(m, l1, l0, a9, ba, l3, 4, bb, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = O
	if O != 1 {
		A = O
		goto j
	}
	if u(f+-15) < 4 {
		goto J
	}
	if f != 3 {
		goto g
	}
J:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))))
	if bd != 1 {
		goto g
	}
	be = Fn13241(m, l1, l0, c, g+44)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(g))+44))
	if w == 0 {
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 188, 4)))
	X = m.T0[bh].(func(*base.Module, i) j)(m, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(e))+112))
	if x == 0 {
		goto K
	}
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 136, 8)))
	*J(p.Add(a, v(u(x))+136)) = dh | X
	di = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 8)))
	*J(p.Add(a, v(u(x))+144)) = di | X
	n = h
	k = w
	s = f
	o = c
	goto c
a:
	return 0
g:
	y = *I(p.Add(a, v(u(e))+112))
	if y == 0 {
		goto L
	}
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 8)))
	aX = 4611686018427387904
	*J(p.Add(a, v(u(y))+136)) = dj | aX
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 8)))
	*J(p.Add(a, v(u(y))+144)) = dk | aX
	z = f
	goto e
K:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if aW == 0 {
		n = h
		k = w
		s = f
		o = c
		goto c
	}
	*J(p.Add(a, v(u(e))+128)) = aW | X
	n = h
	k = w
	s = f
	o = c
	goto c
L:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if aY == 0 {
		z = f
		goto e
	}
	*J(p.Add(a, v(u(e))+128)) = aY | 4611686018427387904
	z = f
	goto e
z:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 116, 4)))
	at = m.T0[bO].(func(*base.Module, i) i)(m, as)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*J(p.Add(a, v(u(g))+32)) = 0
	*I(p.Add(a, v(u(g))+24)) = c
	au = *I(p.Add(a, u(l3)))
	a0 = 4294967676
	*J(p.Add(a, v(u(g))+16)) = a0
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 300, 4)))
	*J(p.Add(a, v(u(g))+8)) = a0
	bS = m.T0[bR].(func(*base.Module, i, i, i, i) i)(m, au, g+8, 6, g+24)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Z = *J(p.Add(a, v(u(g))+32))
	D = *I(p.Add(a, v(u(e))+112))
	if D == 0 {
		goto M
	}
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 8)))
	*J(p.Add(a, v(u(D))+136)) = dn | Z
	do = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 8)))
	*J(p.Add(a, v(u(D))+144)) = do | Z
m:
	if 1 < u(f+-15) {
		goto n
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if bU == 0 {
		goto n
	}
	av = -1
	aw = Fn9798(m, 180)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aw == 0 {
		l = av
		goto b
	}
	bW = *I(p.Add(a, v(u(l0))+128))
	bX = *I(p.Add(a, u(l3)))
	T = Fn13242(m, aw, bW, bX, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = T
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 460, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 172, 4))) = b0
	b1 = Fn13243(m, T, l1, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		l = av
		goto b
	}
n:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 460, 4)))
	if F == 0 {
		goto o
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 188, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 468, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4)))
	if b5 < ax {
		goto o
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 196, 1))))
	az = base.I32_extend8_s(ax)
	if az < ay {
		goto N
	}
	aA = az
O:
	*B(p.Add(a, v(u(F))+196)) = b(aA)
o:
	aB = *I(p.Add(a, u(l3)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 188, 4)))
	dp = m.T0[b7].(func(*base.Module, i) j)(m, aB)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if dp == 0 {
		goto l
	}
	b9 = *I(p.Add(a, v(u(h))+20))
	ca = *I(p.Add(a, v(u(l0))+128))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 20, 4)))
	if at == 13 {
		goto P
	}
	if at != 1 {
		aC = 0
		goto Q
	}
P:
	cc = *I(p.Add(a, u(l3)))
	aC = cc
Q:
	Fn13244(m, l1, b9, cb, l0, aC)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto l
A:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if aZ == 0 {
		goto k
	}
	*J(p.Add(a, v(u(e))+128)) = aZ | Y
	goto k
C:
	aq = ao
	goto D
M:
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
	if a1 == 0 {
		goto m
	}
	*J(p.Add(a, v(u(e))+128)) = a1 | Z
	goto m
N:
	aA = ay
	goto O
h:
	if k == 0 {
		goto R
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = 0
	if s == 15 {
		goto S
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	if cq != 0 {
		goto T
	}
S:
	aH = Fn9798(m, 164)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aH == 0 {
		goto p
	}
	cs = *I(p.Add(a, v(u(l0))+128))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	cw = i(*B(p.Add(a, v(u(l0))+124)))
	aI = Fn13049(m, aH, cs, k, ct, cu, cv, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*I(p.Add(a, u(k))) = U
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aL = cy
	q = aI
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 44, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i, i) i)(m, q, l1, l3)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto d
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 544, 4)))
	cO = m.T0[cN].(func(*base.Module, i, i) i)(m, q, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		l = -1
		goto b
	}
	aM = 0
	cQ = *I(p.Add(a, u(q)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 188, 4)))
	dq = m.T0[cR].(func(*base.Module, i) j)(m, q)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if dq == 0 {
		l = aM
		goto b
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	cU = *I(p.Add(a, v(u(l0))+128))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 20, 4)))
	Fn13244(m, l1, cT, cV, l0, q)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	l = aM
	goto b
r:
	aF = *I(p.Add(a, v(u(l0))+128))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 4)))
	cl = *I(p.Add(a, v(u(aF))+12))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))))
	if cm != 0 {
		aG = 0
		goto V
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	aG = cn
V:
	co = Fn23984(m, l1, l0, cl, ck, l3, 0, aG, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto d
p:
	*I(p.Add(a, u(k))) = U
	goto d
R:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	cY = *I(p.Add(a, v(u(l0))+128))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 20, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn13244(m, l1, cX, cZ, l0, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aN = 1
	c2 = *I(p.Add(a, v(u(n))+20))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 494, 1))))
	if c3 != aN {
		l = aN
		goto b
	}
	aO = Fn9798(m, 164)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if aO == 0 {
		goto d
	}
	c5 = *I(p.Add(a, v(u(l0))+128))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if c6 != 0 {
		goto W
	}
	V = 0
X:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 20, 4)))
	E = *I(p.Add(a, v(u(l0))+140))
	d = Fn12990(m, aO)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = 0
	*I(p.Add(a, v(u(d))+140)) = E
	*I(p.Add(a, v(u(d))+136)) = aR
	*I(p.Add(a, v(u(d))+132)) = V
	*I(p.Add(a, v(u(d))+128)) = c5
	W = 0
	*B(p.Add(a, v(u(d))+124)) = b(W)
	*I(p.Add(a, v(u(d))+120)) = E
	*I(p.Add(a, v(u(d))+116)) = aR
	*I(p.Add(a, v(u(d))+112)) = V
	*I(p.Add(a, u(d))) = 9927408
	if E == W {
		aS = W
		goto Y
	}
	c7 = Fn9478(m, E)
	a = m.M
	aS = c7
Y:
	*I(p.Add(a, v(u(d))+60)) = aS
	*I(p.Add(a, v(u(d))+56)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 8))) = 0
	c8 = 0
	*B(p.Add(a, v(u(d))+152)) = b(c8)
	*I(p.Add(a, u(d))) = 9924648
	*I(p.Add(a, u(l3))) = d
	c9 = Fn13245(m, d, l1, l3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		l = -1
		goto b
	}
	aT = *I(p.Add(a, u(l3)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 544, 4)))
	dd = m.T0[dc].(func(*base.Module, i, i) i)(m, aT, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	l = 0 - dd
	goto b
T:
	aJ = Fn9798(m, 180)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if aJ == 0 {
		goto p
	}
	cA = *I(p.Add(a, v(u(l0))+128))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	cE = i(*B(p.Add(a, v(u(l0))+124)))
	t = Fn13049(m, aJ, cA, k, cB, cC, cD, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 168, 4))) = 0
	*I(p.Add(a, v(u(t))+164)) = o
	aK = 9929868
	*I(p.Add(a, u(t))) = aK
	cG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 176, 1))) = b(cG)
	*I(p.Add(a, u(k))) = U
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 460, 4)))
	*I(p.Add(a, v(u(t))+172)) = cI
	aL = aK
	q = t
	goto U
W:
	V = aQ
	goto X
}
func Fn13825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, c, X, Y, g, Z, aa, ab, f, ac, ad, ae, r, af, ag, ah i
	var z, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, s i
	var aM, aN, aO, aP, aQ, aR, A, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var l, a1, k, a2, a3, a4, a5, C, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, D, bg, bh, E, bi, F, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, G, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, K, b3, b4, b5, b6, b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq i
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG i
	var cH, cI, cJ, cK, cL, cM, cN, cO, L, N, cP, cQ, cR, cS, q, t i
	var cT, cU, cV, cW, w, x, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5 i
	var P, c6, c7, Q, c8, c9, da, db, dc, R, dd, de, df, dg, dh, di i
	var dj, dk, dl, S, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx i
	var dy, dz, dA, dB, dC, dD, e i
	var dE, n, T, y, dF, o, V, dG, dH, dI j
	var dJ, dK d
	_, _, _, _, _, _ = aT, a8, bd, bP, ck, cR
	W = m.G0
	c = W - 800
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 168, 4)))
	g = m.T0[Y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 168, 4)))
	f = m.T0[ab].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 172, 4)))
	r = m.T0[ae].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 172, 4)))
	z = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g != 245 {
		goto j
	}
	if f != 245 {
		goto j
	}
	aj = Fn11015(m, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
b:
	m.G0 = c + 800
	return e
a:
	return 0
j:
	al = *I(p.Add(a, u(l1)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 376, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto k
	}
	if r != 15 {
		goto e
	}
	if z != 15 {
		goto e
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 308, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 308, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if ar != av {
		goto e
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 380, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 380, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if az != aD {
		goto e
	}
	Fn13823(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = 0
	goto b
k:
	dC = Fn10968(m, l0, l1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	e = dC
	goto b
e:
	if f == 252 {
		goto k
	}
	if r != 247 {
		goto g
	}
	if z != 247 {
		goto g
	}
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	dE = m.T0[aH].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if dE != 0 {
		goto g
	}
	n = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch aJ + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	case 7:
		goto t
	}
d:
	e = 0
	goto b
g:
	if 14 < u(g) {
		goto u
	}
	if i(1)<<(uint(g)%32)&23680 != 0 {
		goto v
	}
	if g == 13 {
		goto c
	}
u:
	if g != 245 {
		goto c
	}
	if u(f) <= 13 {
		goto w
	}
x:
	if f != 246 {
		goto y
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = K
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(K)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	b3 = *I(p.Add(a, u(l1)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 72, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, u(l0)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 40, 4)))
	b9 = m.T0[b8].(func(*base.Module, i, i) i)(m, l0, b5)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = b9
	goto b
t:
	aN = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = n
	goto d
s:
	aM = *I(p.Add(a, v(u(l0))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = u(n)
	goto d
r:
	s = *I(p.Add(a, v(u(l0))+4))
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(T)
	*B(p.Add(a, v(u(s))+1)) = b(T)
	*B(p.Add(a, u(s))) = b(n)
	goto d
q:
	aL = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))) = h(n)
	goto d
p:
	aK = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(n)
	goto d
c:
	cC = *I(p.Add(a, u(l1)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 84, 4)))
	cE = m.T0[cD].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto z
	}
	cG = *I(p.Add(a, u(l0)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 84, 4)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		goto f
	}
	if f == 0 {
		goto f
	}
	if u(r+-249) < 4294967294 {
		goto f
	}
A:
	c9 = *I(p.Add(a, u(l1)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 84, 4)))
	db = m.T0[da].(func(*base.Module, i) i)(m, l1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	if db != 1 {
		goto B
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	dK = m.T0[dd].(func(*base.Module, i) d)(m, l1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *I(p.Add(a, u(l0)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 28, 4)))
	dh = m.T0[dg].(func(*base.Module, i, d) i)(m, l0, dK)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	e = dh
	goto b
w:
	if i(1)<<(uint(f)%32)&8974 == 0 {
		goto x
	}
	bV = *I(p.Add(a, u(l1)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 52, 4)))
	dG = m.T0[bW].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	bZ = *I(p.Add(a, u(l0)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 32, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, j, i) i)(m, l0, dG, i(u(bY&32)>>5))
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = b1
	goto b
v:
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 84, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 2 {
		goto C
	}
	A = *I(p.Add(a, u(l1)))
	if g != 11 {
		goto D
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 304, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = m.G1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 1436, 1))))
	if aX&1 == 0 {
		goto E
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aZ = *I(p.Add(a, v(u(c))+44))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	o = base.I64_extend_i32_u(aY*100 + aZ*10000 + a0)
h:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if bo != 0 {
		goto F
	}
	V = o
G:
	bp = *I(p.Add(a, u(l0)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 4)))
	br = m.T0[bq].(func(*base.Module, i, j, i) i)(m, l0, V, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = br
	goto b
C:
	if u(g+-10) < 5 {
		goto H
	}
	if g != 7 {
		goto c
	}
H:
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 84, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 1 {
		goto l
	}
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 84, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 4 {
		goto l
	}
	bB = *I(p.Add(a, u(l0)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 84, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 2 {
		goto I
	}
l:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = G
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(G)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	bF = *I(p.Add(a, u(l1)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 72, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 40, 4)))
	bL = m.T0[bK].(func(*base.Module, i, i) i)(m, l0, bH)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	e = bL
	goto b
D:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 300, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i) i)(m, l1, c+32, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bf+384)), 0, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1436, 1))))
	if bg&1 != 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 32
	dF = Fn13826(m, D, c+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = dF
	goto h
E:
	l = c + 32
	a1 = m.G0
	k = a1 - 48
	m.G0 = k
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if 499999 < u(a2) {
		goto K
	}
	a3 = *I(p.Add(a, v(u(l))+16))
	a4 = *I(p.Add(a, v(u(l))+12))
	a5 = *I(p.Add(a, v(u(l))+20))
	y = base.I64_extend_i32_u(a3*100 + a4*10000 + a5)
m:
	m.G0 = k + 48
	o = y
	goto h
K:
	C = *I(p.Add(a, v(u(l))+20))
	if !(58 < u(C)) {
		a6 = *I(p.Add(a, v(u(l))+12))
		a7 = *I(p.Add(a, v(u(l))+16))
		y = base.I64_extend_i32_u(a6*10000+C+a7*100) + 1
		goto m
	}
	base.MemoryCopy(m, k+4, l, i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4))) = 0
	a8 = Fn65693(m, k+4, 500000000, k+44)
	a = m.M
	a9 = *I(p.Add(a, v(u(k))+20))
	ba = *I(p.Add(a, v(u(k))+16))
	bb = *I(p.Add(a, v(u(k))+24))
	y = base.I64_extend_i32_u(a9*100 + ba*10000 + bb)
	goto m
J:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	E = 100
	bi = *I(p.Add(a, v(u(c))+32))
	F = 10000
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bl = *I(p.Add(a, v(u(c))+44))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	o = base.I64_extend_i32_u(bh*E+bi*F+bj)*1000000 + base.I64_extend_i32_u(bk*E+bl*F+bm)
	goto h
F:
	V = 0 - o
	goto G
I:
	if u(g+-10) < 5 {
		goto L
	}
	if g != 7 {
		goto c
	}
L:
	if 14 < u(f) {
		goto c
	}
	if i(1)<<(uint(f)%32)&23680 == 0 {
		goto c
	}
	bN = *I(p.Add(a, u(l1)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 304, 4)))
	bP = m.T0[bO].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, u(l0)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 44, 4)))
	bT = m.T0[bS].(func(*base.Module, i, i, i) i)(m, l0, c+32, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e = bT
	goto b
y:
	if f&-2 != 4 {
		goto M
	}
	cb = *I(p.Add(a, u(l1)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 48, 4)))
	dJ = m.T0[cc].(func(*base.Module, i) d)(m, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 28, 4)))
	cg = m.T0[cf].(func(*base.Module, i, d) i)(m, l0, dJ)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = cg
	goto b
M:
	if u(f+-10) < 5 {
		goto N
	}
	if f != 7 {
		goto c
	}
N:
	if 14 < u(f) {
		goto O
	}
	if i(1)<<(uint(f)%32)&21632 != 0 {
		goto P
	}
	if f == 11 {
		goto Q
	}
O:
	ci = *I(p.Add(a, u(l0)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 44, 4)))
	ck = m.T0[cj].(func(*base.Module, i, i, i) i)(m, l0, c+32, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
n:
	e = 7
	goto b
P:
	cu = *I(p.Add(a, u(l1)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 300, 4)))
	cw = m.T0[cv].(func(*base.Module, i, i, i) i)(m, l1, c+32, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *I(p.Add(a, u(l0)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 44, 4)))
	cA = m.T0[cz].(func(*base.Module, i, i, i) i)(m, l0, c+32, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cw == 0 {
		e = cA
		goto b
	}
	goto n
Q:
	cm = *I(p.Add(a, u(l1)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 304, 4)))
	co = m.T0[cn].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, u(l0)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 44, 4)))
	cs = m.T0[cr].(func(*base.Module, i, i, i) i)(m, l0, c+32, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if co != 0 {
		goto n
	}
	e = cs
	goto b
f:
	cK = *I(p.Add(a, u(l1)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 308, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(cO)
	L = 766
	*I(p.Add(a, v(u(c))+24)) = L
	*I(p.Add(a, v(u(c))+20)) = cM
	*I(p.Add(a, v(u(c))+16)) = L
	*I(p.Add(a, v(u(c))+12)) = c + 32
	N = c + 12
	cP = *I(p.Add(a, u(l1)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 76, 4)))
	cR = m.T0[cQ].(func(*base.Module, i, i, i) i)(m, l1, N, N)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto i
	}
	q = *I(p.Add(a, v(u(c))+16))
	t = *I(p.Add(a, v(u(c))+12))
	if t == 0 {
		w = q
		x = 0
		goto o
	}
	cT = *I(p.Add(a, v(u(c))+24))
	if u(q) < u(cT) {
		goto R
	}
	w = q
	x = t
o:
	cX = *I(p.Add(a, u(l1)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 308, 4)))
	cZ = m.T0[cY].(func(*base.Module, i) i)(m, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto i
	}
	c1 = *I(p.Add(a, u(l0)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 24, 4)))
	O = m.T0[c2].(func(*base.Module, i, i, i, i) i)(m, l0, x, w, cZ)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto i
	}
	c7 = i(*B(p.Add(a, v(u(c))+28)))
	if c7 != 1 {
		e = O
		goto b
	}
	Q = 0
	*I(p.Add(a, v(u(c))+24)) = Q
	*B(p.Add(a, v(u(c))+28)) = b(Q)
	c8 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, c8)
	a = m.M
	e = O
	goto b
z:
	if f != 0 {
		goto A
	}
	goto f
i:
	c4 = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if c5 != 1 {
		goto S
	}
	P = 0
	*I(p.Add(a, v(u(c))+24)) = P
	*B(p.Add(a, v(u(c))+28)) = b(P)
	c6 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, c6)
	a = m.M
S:
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto a
R:
	cU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+q)), 0, 1))) = b(cU)
	cV = *I(p.Add(a, v(u(c))+16))
	cW = *I(p.Add(a, v(u(c))+12))
	w = cV
	x = cW
	goto o
B:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 84, 4)))
	dk = m.T0[dj].(func(*base.Module, i) i)(m, l1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 4 {
		goto T
	}
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = S
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(S)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	dm = *I(p.Add(a, u(l1)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 72, 4)))
	do = m.T0[dn].(func(*base.Module, i, i) i)(m, l1, c+32)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *I(p.Add(a, u(l0)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 40, 4)))
	ds = m.T0[dr].(func(*base.Module, i, i) i)(m, l0, do)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	e = ds
	goto b
T:
	du = *I(p.Add(a, u(l1)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 52, 4)))
	dI = m.T0[dv].(func(*base.Module, i) j)(m, l1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	dy = *I(p.Add(a, u(l0)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 32, 4)))
	dA = m.T0[dz].(func(*base.Module, i, j, i) i)(m, l0, dI, i(u(dx&32)>>5))
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e = dA
	goto b
}
func Fn15801(m *base.Module) {
	a := m.M
	var bq, br, d, C, bs, D, bt, bu, bv, aa, bw, ar, as, at, l, bx i
	var au, av, ab, aw, by, bz, bA, bB, ax, bC, ay, bD, bE, bF, E, bG i
	var ac, az, bH, aA, ad, r, aB, G, aC, aD, bI, aE, aF, aG, bJ, aH i
	var bK, ae, x, aI, y, bL, af, aJ, aK, H, aL, aM, aN, aO, aP, bM i
	var bN, bO, bP, o, bQ, bR, bS, ag, aQ, z, bT, aR, aS, aT, K, ah i
	var t, ai, aj, bU, aU, aV, bV, g, c, bW, bX, L, bY, bZ, b0, b1 i
	var b2, b3, aW, b4, b5, b6, b7, b8, N, b9, aX, ca, aY, cb, cc, cd i
	var ce, cf, cg, ch, ci, cj, O, ck, aZ, cl, a0, cm, cn, w, n, co i
	var cp, P, cq, a1, a2, s, A, cr, ak, cs, ct, Q, cu, a3, cv, a4 i
	var cw, R, cx, a5, cy, a6, cz, cA, cB, a7, cC, a8, a9, ba, cD, cE i
	var cF, cG, cH, cI, cJ, cK, cL, cM, T, q, cN, cO, al, bb, bc, am i
	var cP, bd, V, cQ, an, cR, cS, be, ao, W, cT, X, cU, bf, cV, bg i
	var h, cW, bh, cX, cY, bi, e, cZ, bj, Y, bk, c0, c1, c2, Z, c3 i
	var ap, c4, bl, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aq, dg i
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du i
	var bm, dv, dw, dx, dy, dz, bn, dA, dB j
	var bo, bp f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu, bD, bL, bT, bU, bY, b1, b9, ck, co, cu, cx, cN, cU, c3, c5
	_, _ = dh, dj
	bq = 0
	br = m.G0
	d = br - 432
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17822312, 4)))
	if C == bq {
		goto x
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if bs < 0 {
		goto y
	}
	*I(p.Add(a, v(u(C))+4)) = 0
i:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17822316, 4)))
	if aa != 0 {
		goto z
	}
	at = 1
A:
	l = Fn9012(m, 44)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = 1065353216
	au = 0
	*I(p.Add(a, v(u(l))+20)) = au
	*I(p.Add(a, v(u(l))+12)) = au
	*J(p.Add(a, u(l))) = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17901628, 4)))
	*I(p.Add(a, v(u(l))+16)) = av
	*I(p.Add(a, v(u(l))+8)) = av
	ab = *I(p.Add(a, k[4]))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 112, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 4)))
	bz = *I(p.Add(a, v(u(aw))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = bz
	*I(p.Add(a, v(u(l))+36)) = ab
	*I(p.Add(a, v(u(l))+28)) = by
	*I(p.Add(a, v(u(l))+24)) = ab
	Fn15802(m, l, 10)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto B
	}
	bD = 0
	*I(p.Add(a, k[5])) = l
	bE = i(*B(p.Add(a, k[6])))
	if (at|bE)&1 != 0 {
		goto j
	}
	bF = 0
	E = *I(p.Add(a, k[7]))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ac = *I(p.Add(a, v(u(E))+4))
	if ac < bF {
		goto C
	}
	az = ac
D:
	if az == 0 {
		goto j
	}
	bH = *I(p.Add(a, v(u(E))+8))
	if ac < 0 {
		goto E
	}
	aA = E + 8
F:
	ad = d + 228
	r = aA
G:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aB != 0 {
		goto H
	}
	G = 9359917
I:
	aC = 37
	aD = Fn9470(m, G, aC)
	a = m.M
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if bI == aC {
		goto J
	}
	aE = 0
K:
	if aE != 0 {
		goto k
	}
	aF = 95
	aG = Fn9470(m, G, aF)
	a = m.M
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if bJ == aF {
		goto L
	}
	aH = 0
M:
	if aH != 0 {
		goto k
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if 4294967293 < u(bK+-1) {
		goto N
	}
k:
	ae = 0
	x = *I(p.Add(a, k[8]))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	y = *I(p.Add(a, v(u(x))+4))
	bL = base.B2i32(y < ae)
	if y < ae {
		goto O
	}
	af = x + 8
P:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if y < ae {
		goto Q
	}
	aK = y
R:
	if aK == 0 {
		K = x
		ah = af
		t = y
		ai = aI
		aj = aJ
		goto l
	}
	H = af
S:
	aL = *I(p.Add(a, k[4]))
	aM = *I(p.Add(a, u(r)))
	if aM != 0 {
		goto T
	}
	aN = 9359917
U:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aO != 0 {
		goto V
	}
	aP = 9359917
W:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 112, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 32, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i) i)(m, aL, aN, aP)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	o = *I(p.Add(a, k[8]))
	if bO != 0 {
		goto X
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	bR = *I(p.Add(a, v(u(o))+8))
	bS = *I(p.Add(a, v(u(o))+4))
	K = o
	ah = H
	t = bS
	ai = bR
	aj = bQ
l:
	bU = base.B2i32(t < 0)
	if t < 0 {
		goto Y
	}
	aU = K + 8
Z:
	if t < 0 {
		goto aa
	}
	aV = t
ab:
	if ah != aU+aV*20 {
		goto d
	}
	Fn15804(m, K, r)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
d:
	be = r + 232
	ao = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17822316, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	X = *I(p.Add(a, v(u(W))+4))
	cU = base.B2i32(X < ao)
	if X < ao {
		goto ac
	}
	bf = W + 8
ad:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	if X < ao {
		goto ae
	}
	bg = X
af:
	if be != bf+bg*232 {
		r = be
		goto G
	}
j:
	h = *I(p.Add(a, k[8]))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if -1 < cW {
		goto e
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if bh == cX {
		goto e
	}
	cY = *I(p.Add(a, u(h)))
	bi = *I(p.Add(a, v(u(h))+8))
	e = Fn15806(m, d+16, cY, bi, bi+bh*20)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(h))+12))
	Y = *I(p.Add(a, v(u(h))+4))
	if Y < 0 {
		goto ag
	}
	bk = Y
ah:
	if 10 < u(bk) {
		goto ai
	}
	if -1 < Y {
		goto aj
	}
	c0 = *I(p.Add(a, v(u(h))+8))
	Fn9058(m, c0)
	a = m.M
aj:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Z = *I(p.Add(a, v(u(e))+4))
	c3 = base.B2i32(Z < 0)
	if Z < 0 {
		goto ak
	}
	ap = e + 8
al:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if Z < 0 {
		goto am
	}
	bl = Z
an:
	c5 = Fn15806(m, h, c1, ap, ap+bl*20)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto f
	}
g:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if -1 < dt {
		goto e
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9058(m, du)
	a = m.M
e:
	m.G0 = d + 432
	return
x:
	D = Fn9012(m, 208)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bm = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 8))) = bm
	bu = 0
	*I(p.Add(a, k[8])) = D
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 17901628, 4)))
	*I(p.Add(a, u(D))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 8))) = bm
	goto i
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = 0
	goto i
a:
	return
z:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ar = *I(p.Add(a, v(u(aa))+4))
	if ar < 0 {
		goto ao
	}
	as = ar
ap:
	at = base.B2i32(as == 0)
	goto A
ao:
	as = bw
	goto ap
B:
	bB = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ax = 0
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn15800(m, l, bC)
	a = m.M
	ay = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ax
	if ay == ax {
		goto aq
	}
	Fn9058(m, ay)
	a = m.M
aq:
	Fn9018(m, l, 44)
	a = m.M
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto a
C:
	az = bG
	goto D
E:
	aA = bH
	goto F
N:
	g = *I(p.Add(a, k[5]))
	c = Fn52206(m, 24, 1040)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto ar
	}
	if c == 0 {
		goto as
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 1))) = b(bX)
	*I(p.Add(a, v(u(d))+224)) = c
	*I(p.Add(a, v(u(d))+228)) = g + 16
	L = c + 8
	bY = Fn9646(m, L, G)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = r
au:
	b6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 1))) = b(b6)
	*J(p.Add(a, v(u(d))+16)) = 1
	*J(p.Add(a, v(u(d))+8)) = 4
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	b9 = base.B2i32(N < 0)
	if N < 0 {
		goto av
	}
	aX = L
aw:
	ca = *I(p.Add(a, v(u(c))+12))
	if N < 0 {
		goto ax
	}
	aY = N
ay:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	m.T0[cb].(func(*base.Module, i, i, i, i, i))(m, b7, aX, aY, d+16, d+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	dy = *J(p.Add(a, v(u(d))+16))
	*U(p.Add(a, v(u(c))+4)) = u(dy)
	*J(p.Add(a, v(u(d))+16)) = 1
	*J(p.Add(a, v(u(d))+8)) = 4
	ci = *I(p.Add(a, v(u(g))+24))
	cj = *I(p.Add(a, v(u(c))+8))
	O = i(*S(p.Add(a, v(u(c))+19)))
	ck = base.B2i32(O < 0)
	if O < 0 {
		goto az
	}
	aZ = L
aA:
	cl = *I(p.Add(a, v(u(c))+12))
	if O < 0 {
		goto aB
	}
	a0 = O
aC:
	cm = *I(p.Add(a, v(u(g))+28))
	m.T0[cm].(func(*base.Module, i, i, i, i, i))(m, ci, aZ, a0, d+16, d+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto h
	}
	w = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+4)) = w
	n = *I(p.Add(a, v(u(g))+4))
	if n == 0 {
		goto c
	}
	co = base.B2i32(1 < u(base.I32_popcnt(n)))
	if 1 < u(base.I32_popcnt(n)) {
		goto aD
	}
	P = (n + -1) & w
m:
	cq = *I(p.Add(a, u(g)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cq+P<<2)), 0, 4)))
	if a1 == 0 {
		goto c
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		goto c
	}
	s = a2
aE:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if A == w {
		goto aF
	}
	if 1 < u(base.I32_popcnt(n)) {
		goto aG
	}
	ak = A & (n + -1)
n:
	if ak == P {
		goto o
	}
c:
	bo = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	cC = *I(p.Add(a, v(u(g))+20))
	bp = base.F32_convert_i32_u(cC + 1)
	if n == 0 {
		goto aH
	}
	if base.F32_lt(base.F32_mul(bo, base.F32_convert_i32_u(n)), bp) == 0 {
		goto aI
	}
aH:
	a8 = n<<1 | (base.B2i32(u(n) < 3) | base.B2i32(n&(n+-1) != 0))
	a9 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bp, bo)))
	if u(a9) < u(a8) {
		goto aJ
	}
	ba = a9
aK:
	Fn15802(m, g, ba)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto h
	}
aI:
	T = *I(p.Add(a, v(u(c))+4))
	q = *I(p.Add(a, v(u(g))+4))
	cN = base.B2i32(1 < u(base.I32_popcnt(q)))
	if 1 < u(base.I32_popcnt(q)) {
		goto aL
	}
	al = (q + -1) & T
p:
	bb = *I(p.Add(a, u(g)))
	bc = bb + al<<2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if am != 0 {
		goto aM
	}
	cP = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(c))) = cP
	*I(p.Add(a, v(u(g))+12)) = c
	*I(p.Add(a, u(bc))) = g + 12
	bd = *I(p.Add(a, u(c)))
	if bd == 0 {
		goto q
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if 1 < u(base.I32_popcnt(q)) {
		goto aN
	}
	an = V & (q + -1)
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(bb+an<<2)), 0, 4))) = c
q:
	cS = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = cS + 1
	goto d
H:
	G = aB
	goto I
J:
	aE = aD
	goto K
L:
	aH = aG
	goto M
O:
	af = aI
	goto P
Q:
	aK = aJ
	goto R
aO:
	K = o
	ah = ag
	t = z
	ai = aQ
	aj = aS
	goto l
T:
	aN = aM
	goto U
V:
	aP = aO
	goto W
X:
	ag = H + 20
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	z = *I(p.Add(a, v(u(o))+4))
	bT = base.B2i32(z < 0)
	if z < 0 {
		goto aP
	}
	aR = o + 8
aQ:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if z < 0 {
		goto aR
	}
	aT = z
aS:
	if ag != aR+aT*20 {
		H = ag
		goto S
	}
	goto aO
aP:
	aR = aQ
	goto aQ
aR:
	aT = aS
	goto aS
Y:
	aU = ai
	goto Z
aa:
	aV = aj
	goto ab
b:
	cd = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4))) = 0
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 1))))
	if ce != 1 {
		goto s
	}
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cf {
		goto s
	}
	cg = *I(p.Add(a, v(u(c))+8))
	ch = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
s:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto a
as:
	aW = Fn9036(m, 4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = 9706628
	Fn9040(m, aW, 9706744, 3542)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	goto a
at:
	b0 = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	if b0 != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = d
	b1 = Fn9042(m, i(dw))
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	goto au
t:
	goto a
av:
	aX = b8
	goto aw
ax:
	aY = ca
	goto ay
aT:
	*I(p.Add(a, v(u(d))+224)) = 0
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 1))))
	if cJ != 1 {
		goto u
	}
	cK = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cK {
		goto u
	}
	cL = *I(p.Add(a, v(u(c))+8))
	cM = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cL, cM&2147483647)
	a = m.M
u:
	Fn9058(m, c)
	a = m.M
	goto d
h:
	cE = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4))) = 0
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 1))))
	if cF != 1 {
		goto v
	}
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cG {
		goto v
	}
	cH = *I(p.Add(a, v(u(c))+8))
	cI = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
v:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto a
az:
	aZ = cj
	goto aA
aB:
	a0 = cl
	goto aC
aD:
	if u(w) < u(n) {
		P = w
		goto m
	}
	cp = base.I32_rem_u_s(w, n)
	P = cp
	goto m
o:
	a7 = *I(p.Add(a, u(s)))
	if a7 != 0 {
		s = a7
		goto aE
	}
	goto c
aF:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 19, 1))))
	cu = base.B2i32(Q < 0)
	if Q < 0 {
		goto aU
	}
	a3 = s + 8
aV:
	cv = *I(p.Add(a, v(u(s))+12))
	if Q < 0 {
		goto aW
	}
	a4 = Q
aX:
	cw = *I(p.Add(a, v(u(c))+8))
	R = i(*S(p.Add(a, v(u(c))+19)))
	cx = base.B2i32(R < 0)
	if R < 0 {
		goto aY
	}
	a5 = L
aZ:
	cy = *I(p.Add(a, v(u(c))+12))
	if R < 0 {
		goto a0
	}
	a6 = R
a1:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	cA = m.T0[cz].(func(*base.Module, i, i, i, i, i) i)(m, cs, a3, a4, a5, a6)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto h
	}
	if cA == 0 {
		goto aT
	}
	goto o
aG:
	if u(A) < u(n) {
		ak = A
		goto n
	}
	cr = base.I32_rem_u_s(A, n)
	ak = cr
	goto n
aU:
	a3 = ct
	goto aV
aW:
	a4 = cv
	goto aX
aY:
	a5 = cw
	goto aZ
a0:
	a6 = cy
	goto a1
aJ:
	ba = a8
	goto aK
aL:
	if u(T) < u(q) {
		al = T
		goto p
	}
	cO = base.I32_rem_u_s(T, q)
	al = cO
	goto p
aM:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(c))) = cR
	*I(p.Add(a, u(am))) = c
	goto q
aN:
	if u(V) < u(q) {
		an = V
		goto r
	}
	cQ = base.I32_rem_u_s(V, q)
	an = cQ
	goto r
ac:
	bf = cT
	goto ad
ae:
	bg = cV
	goto af
a2:
	dr = *I(p.Add(a, v(u(d))+228))
	if -1 < dr {
		goto g
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	Fn9058(m, ds)
	a = m.M
	goto g
f:
	do = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if -1 < dp {
		goto a3
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9058(m, dq)
	a = m.M
a3:
	{
		m.ExcTag = u(do)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto a
ai:
	if -1 < Y {
		goto w
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if -1 < c7 {
		goto w
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = c8
	c9 = *I(p.Add(a, v(u(h))+8))
	da = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(h))+8)) = da
	db = *I(p.Add(a, u(h)))
	dc = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(h))) = dc
	dd = *I(p.Add(a, v(u(h))+16))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = de
	*I(p.Add(a, v(u(e))+12)) = bj
	*I(p.Add(a, v(u(e))+8)) = c9
	*I(p.Add(a, u(e))) = db
	*I(p.Add(a, v(u(e))+16)) = dd
	goto g
ag:
	bk = bj
	goto ah
ak:
	ap = c2
	goto al
am:
	bl = c4
	goto an
w:
	bn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+236)), 0, 8))) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 228, 8))) = bn
	df = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(d))+224)) = df
	aq = Fn15807(m, d+224, h)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto f
	}
	dh = Fn15807(m, h, e)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a4
	}
	dj = Fn15807(m, e, aq)
	a = m.M
	dk = m.ExcPending
	if dk == 0 {
		goto a2
	}
a4:
	dl = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 228, 4)))
	if -1 < dm {
		goto a5
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	Fn9058(m, dn)
	a = m.M
a5:
	{
		m.ExcTag = u(dl)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto f
}
func Fn16181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, bq, c, br, bs, bt, bu, bv, aB, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, w, aC, bF, bG, bH, bI, bJ, bK, aD, bL, bM, bN, bO, bP i
	var bQ, bR, bS, bT, P, bU, bV, bW, bX, bY, bZ, l, b0, b1, b2, b3 i
	var X, Y, Q, e, b4, b5, Z, b6, b7, b8, b9, ca, d, aE, cb, cc i
	var aF, aa, aG, x, aH, aI, y, aJ, ab, cd, ac, ad, n, ce, cf, ae i
	var cg, af, aK, ch, ci, cj, ck, cl, aL, cm, cn, co, cp, cq, cr, cs i
	var ct, g, cu, cv, cw, cx, cy, cz, cA, cB, cC, aM, cD, cE, cF, q i
	var aN, cG, ag, cH, aO, ah, aP, z, aQ, aR, A, aS, ai, cI, aj, ak i
	var R, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var aT, aU, cY, aV, aW, cZ, aX, aY, c0, aZ, c1, c2, a0, al, a1, C i
	var a2, a3, D, a4, am, c3, an, r, c4, c5, c6, c7, E, a5, a6, ao i
	var a7, F, a8, a9, G, ba, ap, c8, aq, bb, S, c9, da, db, dc, bc i
	var ar, bd, H, be, bf, K, bg, as, dd, at, T, de, df, dg, dh, bh i
	var di, dj, bi, au, bj, L, bk, bl, N, bm, av, dk, aw, h, dl, dm i
	var dn, do, dp, dq, dr, ds, ax, dt, du, dv, s, t, dw, dx, V, dy i
	var dz, ay, dA, dB, dC, W, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM i
	var dN, bn, dO, dP, dQ, dR, dS, az, dT, dU, dV, f, dW, dX, aA, dY i
	var dZ, d0, o i
	var d1, d2, bo, bp, d3 j
	_, _, _, _, _, _ = cs, cN, cV, dr, dy, dD
	O = 0
	bq = m.G0
	c = bq - 48
	m.G0 = c
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 204, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(br+bu<<2)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 168, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, aB)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 245 {
		o = O
		goto d
	}
	bA = *I(p.Add(a, v(u(l0))+48))
	bB = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 204, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bA+bD<<2)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if aC == 0 {
		goto y
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bF&bG == 0 {
		goto i
	}
	o = O
d:
	m.G0 = c + 48
	return o
b:
	return 0
i:
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(aD)
	*B(p.Add(a, v(u(c))+4)) = b(aD)
	*I(p.Add(a, u(c))) = 0
	bL = *I(p.Add(a, v(u(l0))+48))
	bM = *I(p.Add(a, u(l1)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 204, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bL+bO<<2)), 0, 4)))
	bR = Fn11016(m, bQ, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		f = 1
		goto e
	}
	bT = i(*B(p.Add(a, v(u(c))+24)))
	if bT != 1 {
		goto z
	}
	P = *I(p.Add(a, u(c)))
	if P != 0 {
		goto A
	}
	X = 1
	Y = P
	Q = 0
l:
	e = Fn52206(m, 24, 16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto B
	}
	if e == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10836904
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = Z
	*I(p.Add(a, v(u(e))+12)) = Z
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(e))+16)) = b6
	*I(p.Add(a, v(u(e))+8)) = e + 12
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	if X != 0 {
		goto D
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	m.T0[b8].(func(*base.Module, i))(m, Q)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto E
	}
D:
	Fn16182(m, c+40, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		g = e
		goto c
	}
	if e == 0 {
		goto f
	}
	d = e
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 3
	aE = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aE
	Fn16183(m, c+40, aE, c+36)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		g = d
		goto c
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aF = cc + 20
	aa = d + 12
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 4)))
	if aG == 0 {
		goto m
	}
	x = aG
	aH = aa
G:
	aI = Fn28863(m, x, x+16, aF)
	a = m.M
	if aI != 0 {
		goto H
	}
	y = x
I:
	if aI != 0 {
		goto J
	}
	aJ = 0
K:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x+aJ)), 0, 4)))
	if ab != 0 {
		x = ab
		aH = y
		goto G
	}
	if y == aa {
		goto m
	}
	cd = Fn28863(m, ab, aF, y+16)
	a = m.M
	if cd == 0 {
		ac = y
		goto L
	}
m:
	ac = aa
L:
	if ac == d+12 {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	if ad == 0 {
		goto n
	}
	n = Fn52206(m, 24, 16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto M
	}
	if n == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10836904
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = ae
	*I(p.Add(a, v(u(n))+12)) = ae
	cg = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(n))+16)) = cg
	*I(p.Add(a, v(u(n))+8)) = n + 12
N:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	*I(p.Add(a, v(u(l2))+80)) = n
	aK = 0
	*I(p.Add(a, v(u(c))+40)) = aK
	if af == aK {
		goto O
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	m.T0[ci].(func(*base.Module, i))(m, af)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto P
	}
O:
	Fn16182(m, c+40, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		g = d
		goto c
	}
	cl = *I(p.Add(a, v(u(l2))+80))
	*I(p.Add(a, v(u(c))+32)) = 3
	aL = c + 32
	*I(p.Add(a, v(u(c))+36)) = aL
	Fn16183(m, c+40, aL, c+36)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		g = d
		goto c
	}
	cn = *I(p.Add(a, v(u(c))+40))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 24, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, ad)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		g = d
		goto c
	}
	cs = Fn28845(m, cl, cn+20, cq)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		g = d
		goto c
	}
n:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	m.T0[cz].(func(*base.Module, i))(m, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	cB = i(*B(p.Add(a, v(u(c))+24)))
	if cB != 1 {
		goto Q
	}
	cC = *I(p.Add(a, u(c)))
	q = cC
R:
	*I(p.Add(a, v(u(c))+32)) = 0
	aN = c + 32
	*I(p.Add(a, v(u(c))+36)) = aN
	Fn16183(m, c+40, aN, c+36)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ag = q + 8
	cH = *I(p.Add(a, v(u(c))+40))
	aO = cH + 20
	ah = q + 12
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if aP == 0 {
		goto o
	}
	z = aP
	aQ = ah
S:
	aR = Fn28863(m, z, z+16, aO)
	a = m.M
	if aR != 0 {
		goto T
	}
	A = z
U:
	if aR != 0 {
		goto V
	}
	aS = 0
W:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z+aS)), 0, 4)))
	if ai != 0 {
		z = ai
		aQ = A
		goto S
	}
	if A == ah {
		goto o
	}
	cI = Fn28863(m, ai, aO, A+16)
	a = m.M
	if cI == 0 {
		aj = A
		goto X
	}
o:
	aj = ah
X:
	ak = q + 12
	if aj == ak {
		goto p
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	if R == 0 {
		goto p
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 8, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, R)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 5 {
		goto f
	}
	cN = Fn9696(m, l2+44, R+8)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
p:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if cP != 1 {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*I(p.Add(a, v(u(c))+40)) = 9968728
	cQ = Fn15683(m, c+40, q)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto h
	}
	if cQ != 0 {
		goto Z
	}
	Fn16174(m, l2, c+40, 233257023, 13370)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto h
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	Fn16174(m, l2, c+40, cT, 13371)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto h
	}
	cV = Fn15676(m, l2+56, c+40)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto h
	}
	aX = c + 40
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if aY == 0 {
		goto aa
	}
	c0 = Fn15674(m, aY)
	a = m.M
	Fn9018(m, c0, 20)
	a = m.M
aa:
	*I(p.Add(a, v(u(aX))+4)) = 0
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = 2
	aZ = c + 32
	*I(p.Add(a, v(u(c))+36)) = aZ
	Fn16183(m, c+40, aZ, c+36)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *I(p.Add(a, v(u(c))+40))
	a0 = c2 + 20
	al = q + 12
	a1 = *I(p.Add(a, v(u(ag))+4))
	if a1 == 0 {
		goto q
	}
	C = a1
	a2 = al
ab:
	a3 = Fn28863(m, C, C+16, a0)
	a = m.M
	if a3 != 0 {
		goto ac
	}
	D = C
ad:
	if a3 != 0 {
		goto ae
	}
	a4 = 0
af:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C+a4)), 0, 4)))
	if am != 0 {
		C = am
		a2 = D
		goto ab
	}
	if D == al {
		goto q
	}
	c3 = Fn28863(m, am, a0, D+16)
	a = m.M
	if c3 == 0 {
		an = D
		goto ag
	}
q:
	an = al
ag:
	if an == ak {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 28, 4)))
	if r == 0 {
		goto g
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 8, 4)))
	c6 = m.T0[c5].(func(*base.Module, i) i)(m, r)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	E = 1
	if c6 != 6 {
		f = E
		goto e
	}
	a5 = r + 8
	a6 = 17823620
	ao = r + 12
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if a7 == 0 {
		goto r
	}
	F = a7
	a8 = ao
ah:
	a9 = Fn28863(m, F, F+16, a6)
	a = m.M
	if a9 != 0 {
		goto ai
	}
	G = F
aj:
	if a9 != 0 {
		goto ak
	}
	ba = 0
al:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F+ba)), 0, 4)))
	if ap != 0 {
		F = ap
		a8 = G
		goto ah
	}
	if G == ao {
		goto r
	}
	c8 = Fn28863(m, ap, a6, G+16)
	a = m.M
	if c8 == 0 {
		aq = G
		goto am
	}
r:
	aq = ao
am:
	bb = r + 12
	if aq == bb {
		goto s
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 28, 4)))
	if S == 0 {
		goto s
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 8, 4)))
	db = m.T0[da].(func(*base.Module, i) i)(m, S)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 2 {
		f = E
		goto e
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	if 2147483648 < v(bo+1) {
		f = E
		goto e
	}
	*U(p.Add(a, v(u(l2))+68)) = u(bo)
s:
	bc = 17823608
	ar = r + 12
	bd = *I(p.Add(a, v(u(a5))+4))
	if bd == 0 {
		goto t
	}
	H = bd
	be = ar
an:
	bf = Fn28863(m, H, H+16, bc)
	a = m.M
	if bf != 0 {
		goto ao
	}
	K = H
ap:
	if bf != 0 {
		goto aq
	}
	bg = 0
ar:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H+bg)), 0, 4)))
	if as != 0 {
		H = as
		be = K
		goto an
	}
	if K == ar {
		goto t
	}
	dd = Fn28863(m, as, bc, K+16)
	a = m.M
	if dd == 0 {
		at = K
		goto as
	}
t:
	at = ar
as:
	if at == bb {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4)))
	if T == 0 {
		goto g
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 8, 4)))
	dg = m.T0[df].(func(*base.Module, i) i)(m, T)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 2 {
		goto at
	}
	*I(p.Add(a, v(u(l2))+68)) = 0
	f = E
e:
	dW = i(*B(p.Add(a, v(u(c))+24)))
	if dW != 1 {
		o = f
		goto d
	}
	dX = i(*B(p.Add(a, v(u(c))+4)))
	if dX&1 != 0 {
		o = f
		goto d
	}
	aA = *I(p.Add(a, u(c)))
	if aA == 0 {
		o = f
		goto d
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 4, 4)))
	m.T0[dZ].(func(*base.Module, i))(m, aA)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	o = f
	goto d
y:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if bH != 1 {
		goto au
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))))
	if bI == 0 {
		goto i
	}
	o = O
	goto d
au:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 1690, 1))))
	if bK != 0 {
		o = O
		goto d
	}
	goto i
f:
	f = 1
	goto e
j:
	f = 0
	goto e
a:
	dQ = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if dR != 1 {
		goto k
	}
	dS = i(*B(p.Add(a, v(u(c))+4)))
	if dS&1 != 0 {
		goto k
	}
	az = *I(p.Add(a, u(c)))
	if az == 0 {
		goto k
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 4, 4)))
	m.T0[dU].(func(*base.Module, i))(m, az)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
k:
	{
		m.ExcTag = u(dQ)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	goto b
c:
	cu = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 4)))
	m.T0[cw].(func(*base.Module, i))(m, g)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto a
u:
	if l != 0 {
		goto av
	}
	X = 1
	Y = l
	Q = 0
	goto l
z:
	bY = Fn28850(m, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	l = bY
	goto u
A:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 24, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, P)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	l = bW
	goto u
av:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, l)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		g = l
		goto c
	}
	if b2 == 6 {
		d = l
		goto F
	}
	X = 0
	Y = l
	Q = l
	goto l
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		g = Y
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto b
H:
	y = aH
	goto I
J:
	aJ = 4
	goto K
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		g = d
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto b
Q:
	aM = Fn28850(m, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 1
	*B(p.Add(a, v(u(c))+24)) = b(cE)
	*I(p.Add(a, u(c))) = aM
	cF = 0
	*B(p.Add(a, v(u(c))+4)) = b(cF)
	q = aM
	goto R
T:
	A = aQ
	goto U
V:
	aS = 4
	goto W
Z:
	aV = c + 40
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if aW == 0 {
		goto aw
	}
	cZ = Fn15674(m, aW)
	a = m.M
	Fn9018(m, cZ, 20)
	a = m.M
aw:
	*I(p.Add(a, v(u(aV))+4)) = 0
	goto f
h:
	cX = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = c + 40
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	if aU == 0 {
		goto ax
	}
	cY = Fn15674(m, aU)
	a = m.M
	Fn9018(m, cY, 20)
	a = m.M
ax:
	*I(p.Add(a, v(u(aT))+4)) = 0
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto a
ac:
	D = a2
	goto ad
ae:
	a4 = 4
	goto af
v:
	dw = *I(p.Add(a, v(u(h))+12))
	dx = *I(p.Add(a, v(u(h))+8))
	if dw == dx {
		goto ay
	}
	V = 0
az:
	dy = 0
	dz = *I(p.Add(a, base.MemoryEA(m, 0, 17822392, 4)))
	ay = *I(p.Add(a, k[9]))
	if u(dz-ay) < 24 {
		goto aA
	}
	*I(p.Add(a, k[9])) = ay + 24
	W = ay
aB:
	if W == 0 {
		goto aC
	}
	dD = Fn16093(m, W, 17822384)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
aC:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 28, 4)))
	m.T0[dG].(func(*base.Module, i, i))(m, t, W)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, v(u(h))+8))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI+V<<2)), 0, 4)))
	dK = *I(p.Add(a, u(t)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 36, 4)))
	dM = m.T0[dL].(func(*base.Module, i, i, i) i)(m, t, V, dJ)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto f
	}
	bn = V + 1
	dO = *I(p.Add(a, v(u(h))+12))
	dP = *I(p.Add(a, v(u(h))+8))
	if u(bn) < u((dO-dP)>>2) {
		V = bn
		goto az
	}
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4))) = t
	goto j
w:
	t = 0
	goto v
aD:
	*I(p.Add(a, v(u(l2))+68)) = 0
	f = E
	goto e
g:
	*I(p.Add(a, v(u(c))+32)) = 5
	bh = c + 32
	*I(p.Add(a, v(u(c))+36)) = bh
	Fn16183(m, c+40, bh, c+36)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *I(p.Add(a, v(u(c))+40))
	bi = dj + 20
	au = q + 12
	bj = *I(p.Add(a, v(u(ag))+4))
	if bj == 0 {
		goto x
	}
	L = bj
	bk = au
aE:
	bl = Fn28863(m, L, L+16, bi)
	a = m.M
	if bl != 0 {
		goto aF
	}
	N = L
aG:
	if bl != 0 {
		goto aH
	}
	bm = 0
aI:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(L+bm)), 0, 4)))
	if av != 0 {
		L = av
		bk = N
		goto aE
	}
	if N == au {
		goto x
	}
	dk = Fn28863(m, av, bi, N+16)
	a = m.M
	if dk == 0 {
		aw = N
		goto aJ
	}
x:
	aw = au
aJ:
	if aw == ak {
		goto j
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 28, 4)))
	if h == 0 {
		goto j
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 8, 4)))
	dn = m.T0[dm].(func(*base.Module, i) i)(m, h)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 7 {
		goto f
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	dq = *I(p.Add(a, v(u(h))+8))
	if dp == dq {
		goto w
	}
	dr = 0
	ds = *I(p.Add(a, base.MemoryEA(m, 0, 17822392, 4)))
	ax = *I(p.Add(a, k[9]))
	if u(ds-ax) < 24 {
		goto aK
	}
	*I(p.Add(a, k[9])) = ax + 24
	s = ax
aL:
	if s == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = 17822384
	*I(p.Add(a, v(u(s))+12)) = 0
	*J(p.Add(a, v(u(s))+4)) = 0
	*I(p.Add(a, u(s))) = 9970792
	t = s
	goto v
ai:
	G = a8
	goto aj
ak:
	ba = 4
	goto al
ao:
	K = be
	goto ap
aq:
	bg = 4
	goto ar
at:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	if 4294967295 < v(bp) {
		goto aD
	}
	*U(p.Add(a, v(u(l2))+72)) = u(bp)
	goto g
aF:
	N = bk
	goto aG
aH:
	bm = 4
	goto aI
aK:
	dt = Fn52150(m, 17822384, 24)
	a = m.M
	du = m.ExcPending
	if du == 0 {
		s = dt
		goto aL
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dA = Fn52150(m, 17822384, 24)
	a = m.M
	dB = m.ExcPending
	if dB == 0 {
		W = dA
		goto aB
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, c, D, aV, aW, aX, d, aY, an, E, aZ, a0, a1, a2, t, g i
	var a3, ao, a4, a5, a6, w, ap, a7, aq, a8, a9, ba, ar, bb, o, bc i
	var bd, be, bf, bg, bh, as, bi, bj, bk, at, bl, bm, bn, q, bo, bp i
	var bq, au, br, e, bs, bt, F, av, bu, G, aw, l, ax, K, bv, bw i
	var bx, ay, r, by, L, N, bz, bA, O, az, x, aA, P, aB, Q, bB i
	var R, T, bC, U, V, bD, bE, bF, bG, bH, aC, bI, bJ, bK, bL, bM i
	var y, bN, z, bO, bP, W, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aD i
	var bZ, b0, b1, b2, b3, b4, b5, b6, f, b7, b8, X, aE, b9, Y, aF i
	var n, aG, Z, ca, cb, cc, aH, s, cd, aa, ab, ce, cf, ac, aI, A i
	var aJ, ad, aK, ae, cg, af, ag, ch, ah, ai, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, aj, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, aL i
	var cC, cD, cE, cF, cG, cH, cI, cJ, aM, aN, cK, aO, ak, aP, cL, cM i
	var cN, cO, cP, C, aQ, aR, cQ, aS, al, aT, cR, cS, cT, cU, am i
	var cV, cW, cX, cY, cZ, c0 j
	_, _, _, _, _, _, _, _, _, _, _ = bD, bG, bK, b1, ci, cl, cn, cE, cH, cO, cT
	aU = m.G0
	c = aU - 160
	m.G0 = c
	D = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = D
	*I(p.Add(a, v(u(c))+152)) = l0
	*B(p.Add(a, v(u(c))+148)) = b(D)
	*I(p.Add(a, v(u(c))+144)) = 9969820
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	aW = Fn28112(m, c+144, l0, aV, 9975152)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		am = D
		goto h
	}
	d = *I(p.Add(a, v(u(l1))+100))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = aY + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = an
	*I(p.Add(a, v(u(d))+340)) = an
	E = *I(p.Add(a, v(u(d))+4))
	if E == 0 {
		goto i
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if aZ&1 == 0 {
		goto i
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 152, 4)))
	m.T0[a1].(func(*base.Module, i))(m, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
i:
	t = 0
	g = Fn25310(m, l0, d, t, t, t, t, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if g != 0 {
		goto t
	}
	ao = *I(p.Add(a, u(d)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 196, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 204, 4)))
	*I(p.Add(a, v(u(c))+4)) = a5
	*I(p.Add(a, u(c))) = a4
	Fn52178(m, 1877, 0, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto j
	}
	am = 1
h:
	m.G0 = c + 160
	return am & 1
b:
	return 0
c:
	aQ = *I(p.Add(a, v(u(c))+104))
	if aQ == 0 {
		goto u
	}
	aR = 0
	*I(p.Add(a, v(u(c))+104)) = aR
	cQ = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+116)) = cQ
	*I(p.Add(a, v(u(c))+128)) = aR
	aS = 18399584
	*I(p.Add(a, v(u(c))+112)) = aS
	*I(p.Add(a, v(u(c))+108)) = aS
	al = aQ
v:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	Fn9058(m, al)
	a = m.M
	if aT != 0 {
		al = aT
		goto v
	}
u:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, g)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	am = C
	goto h
j:
	cL = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto w
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	cO = m.T0[cN].(func(*base.Module, i) i)(m, g)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto b
t:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 1))) = b(w)
	*J(p.Add(a, v(u(c))+124)) = 0
	*J(p.Add(a, v(u(c))+116)) = 1099511628032
	ap = 18399584
	*I(p.Add(a, v(u(c))+112)) = ap
	*I(p.Add(a, v(u(c))+108)) = ap
	*I(p.Add(a, v(u(c))+104)) = w
	*I(p.Add(a, v(u(c))+140)) = w
	*I(p.Add(a, v(u(c))+136)) = 4192
	a7 = 37
	*H(p.Add(a, v(u(c))+102)) = h(a7)
	*B(p.Add(a, v(u(c))+101)) = b(w)
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, v(u(c))+96)) = aq
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i) i)(m, 218737, c+92)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	ar = 1
	if a9 != 0 {
		C = ar
		goto c
	}
	bb = *I(p.Add(a, v(u(c))+92))
	if bb == 0 {
		C = ar
		goto c
	}
x:
	o = 0
e:
	if o&1 != 0 {
		goto k
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto k
	}
	bg = *I(p.Add(a, v(u(d))+48))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	as = Fn28107(m, c+104, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(d))+48))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	at = Fn28107(m, c+104, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(d))+48))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 8, 4)))
	q = Fn28107(m, c+104, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(d))+48))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 12, 4)))
	au = Fn28107(m, c+104, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if q != 0 {
		goto y
	}
	e = Fn9626(m, c+76)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = 0
	av = Fn64572(m, bt, 65536, F, F)
	a = m.M
	if av == F {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 2
z:
	bu = *I(p.Add(a, u(e)))
	G = 0
	aw = Fn64572(m, bu, 2, G, G)
	a = m.M
	if aw == G {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 13664
A:
	l = 0
B:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[10]))), 0, 1))))
	if ax == 47 {
		goto l
	}
	if ax == 92 {
		goto l
	}
	l = l + -1
	goto B
d:
	cJ = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if aM == 0 {
		goto C
	}
	aN = 0
	*I(p.Add(a, v(u(c))+104)) = aN
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	*I(p.Add(a, v(u(c))+116)) = cK
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = aN
	aO = 18399584
	*I(p.Add(a, v(u(c))+112)) = aO
	*I(p.Add(a, v(u(c))+108)) = aO
	ak = aM
D:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	Fn9058(m, ak)
	a = m.M
	if aP != 0 {
		ak = aP
		goto D
	}
C:
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto j
E:
	cH = Fn9629(m, e)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto d
	}
	goto x
m:
	o = 1
	goto e
F:
	if cz == 0 {
		o = aj
		goto e
	}
	goto m
a:
	cB = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if aL == 0 {
		goto G
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 8, 4)))
	cE = m.T0[cD].(func(*base.Module, i) i)(m, aL)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto H
	}
G:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto d
I:
	b4 = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < b4 {
		goto J
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	b6 = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
J:
	if bR == 0 {
		goto n
	}
	f = Fn9626(m, c+76)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = 0
	aE = Fn64572(m, b8, 65536, X, X)
	a = m.M
	if aE == X {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 2
K:
	b9 = *I(p.Add(a, u(f)))
	Y = 0
	aF = Fn64572(m, b9, 2, Y, Y)
	a = m.M
	if aF == Y {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 15032
L:
	n = 0
M:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[10]))), 0, 1))))
	if aG == 47 {
		goto o
	}
	if aG == 92 {
		goto o
	}
	n = n + -1
	goto M
k:
	bX = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	Fn15835(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(c))+92))
	if aD == 0 {
		C = o
		goto c
	}
	bZ = *I(p.Add(a, v(u(c))+96))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 8, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, aD)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto N
	}
	C = o
	goto c
y:
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 108, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 44, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i) i)(m, aC, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = q
	bM = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = bM
	if at != 0 {
		goto O
	}
	y = c + 101
P:
	*I(p.Add(a, v(u(c))+60)) = y
	bN = Fn9478(m, y)
	a = m.M
	*I(p.Add(a, v(u(c))+64)) = bN
	if as != 0 {
		goto Q
	}
	z = c + 102
R:
	*I(p.Add(a, v(u(c))+52)) = z
	bO = Fn9478(m, z)
	a = m.M
	*I(p.Add(a, v(u(c))+56)) = bO
	bP = 1
	*B(p.Add(a, v(u(c))+48)) = b(bP)
	W = Fn9646(m, c+76, q)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn15171(m, 17823804, W)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto S
	}
	goto I
l:
	K = 0
	if l != -18 {
		r = K
		goto f
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[11]))), 0, 1))))
	if bv != 112 {
		r = K
		goto f
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[12]))), 0, 1))))
	if bw != 108 {
		r = K
		goto f
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[13]))), 0, 1))))
	if bx == 95 {
		goto T
	}
	ay = 0
U:
	r = ay
f:
	if r == 0 {
		goto p
	}
	by = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, by, 512, L, L)
	a = m.M
	if N == L {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = r
	bz = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = bz
p:
	bA = *I(p.Add(a, u(e)))
	O = 0
	az = Fn64572(m, bA, 128, O, O)
	a = m.M
	if az == O {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 155
V:
	x = 48
W:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[14]))), 0, 1))))
	if aA == 47 {
		goto q
	}
	if aA == 92 {
		goto q
	}
	P = -1
	aB = x + P
	if aB != P {
		x = aB
		goto W
	}
	Q = P
X:
	bB = *I(p.Add(a, u(e)))
	R = 0
	T = Fn64572(m, bB, 64, R, R)
	a = m.M
	if T == R {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 47 - Q
	*I(p.Add(a, u(T))) = Q + 515205
Y:
	bC = *I(p.Add(a, u(e)))
	U = 0
	V = Fn64572(m, bC, 256, U, U)
	a = m.M
	if V == U {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 33
	*I(p.Add(a, u(V))) = 157640
Z:
	bD = Fn9627(m, e, 13664, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto aa
	}
	goto E
T:
	ay = 305676
	goto U
aa:
	bF = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = Fn9629(m, e)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
q:
	Q = x
	goto X
O:
	y = at
	goto P
Q:
	z = as
	goto R
S:
	bT = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < bU {
		goto ab
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bW = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
N:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	cq = Fn15174(m, c+68, c+60, c+52, base.B2i32(cp == 89), c+40)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aj = 0
	if cq == aj {
		o = aj
		goto e
	}
	cs = *I(p.Add(a, v(u(c))+68))
	ct = *I(p.Add(a, v(u(c))+72))
	cu = *I(p.Add(a, v(u(c))+92))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	cw = m.T0[cv].(func(*base.Module, i, i) i)(m, cs, ct)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto m
	}
	cy = i(*B(p.Add(a, u(au))))
	cz = Fn15174(m, c+68, c+60, c+52, base.B2i32(cy == 89), c+40)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto F
o:
	Z = 0
	if n != -18 {
		s = Z
		goto g
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[11]))), 0, 1))))
	if ca != 112 {
		s = Z
		goto g
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[12]))), 0, 1))))
	if cb != 108 {
		s = Z
		goto g
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[13]))), 0, 1))))
	if cc == 95 {
		goto ac
	}
	aH = 0
ad:
	s = aH
g:
	if s == 0 {
		goto r
	}
	cd = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, cd, 512, aa, aa)
	a = m.M
	if ab == aa {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = s
	ce = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = ce
r:
	cf = *I(p.Add(a, u(f)))
	ac = 0
	aI = Fn64572(m, cf, 128, ac, ac)
	a = m.M
	if aI == ac {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 166
ae:
	A = 48
af:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[14]))), 0, 1))))
	if aJ == 47 {
		goto s
	}
	if aJ == 92 {
		goto s
	}
	ad = -1
	aK = A + ad
	if aK != ad {
		A = aK
		goto af
	}
	ae = ad
ag:
	cg = *I(p.Add(a, u(f)))
	af = 0
	ag = Fn64572(m, cg, 64, af, af)
	a = m.M
	if ag == af {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 47 - ae
	*I(p.Add(a, u(ag))) = ae + 515205
ah:
	ch = *I(p.Add(a, u(f)))
	ah = 0
	ai = Fn64572(m, ch, 256, ah, ah)
	a = m.M
	if ai == ah {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 33
	*I(p.Add(a, u(ai))) = 157640
ai:
	*I(p.Add(a, v(u(c))+24)) = z
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+16)) = q
	ci = Fn9627(m, f, 15032, c+16)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto aj
	}
	cn = Fn9629(m, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto n
ac:
	aH = 305676
	goto ad
aj:
	ck = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn9629(m, f)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
s:
	ae = A
	goto ag
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, aA, c, aB, aC, A, o, C, q, aD, X, Y, Z, k, aE, aF i
	var aG, aH, aI, D, E, l, aJ, aa, r, g, aK, aL, s, t, w, aM i
	var ab, aN, ac, aO, aP, aQ, aR, aS, ad, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, ae, a7, af, a8, a9, x, F, ag, ba i
	var bb, bc, bd, be, bf, bg, G, bh, bi, ah, K, bj, bk, ai, bl, bm i
	var bn, bo, d, bp, bq, aj, L, br, bs, bt, bu, N, bv, bw, ak, O i
	var bx, by, al, bz, bA, bB, bC, n, bD, am, bE, bF, P, bG, bH, bI i
	var y, bJ, bK, bL, an, ao, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, ap, bY, aq, bZ, ar, b0, as, b1, b2, b3, at, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, au, ce, av, cf, cg, ch, f, aw, ci i
	var ax, cj, ck, cl, ay, cm, cn, co i
	var e, z, cp, cq, cr, cs, ct, cu, cv, az, Q, R, cw, T, V, cx j
	var cy, cz, cA, cB, cC, cD, cE j
	_, _, _, _, _, _, _ = aZ, bc, be, bs, bN, b1, cj
	W = 0
	aA = m.G0
	c = aA - 352
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = 9780912
	*I(p.Add(a, v(u(c))+344)) = 5069
	*I(p.Add(a, v(u(c))+336)) = 5070
	*B(p.Add(a, v(u(c))+332)) = b(W)
	*I(p.Add(a, v(u(c))+328)) = W
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+188)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+204)), 0, 8))) = 4398046511104
	*J(p.Add(a, base.MemoryEA(m, v(u(c+220)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = l0 + 8
	*I(p.Add(a, v(u(c))+168)) = 10040884
	*I(p.Add(a, v(u(c))+164)) = 10040856
	*I(p.Add(a, v(u(c))+160)) = 10040640
	*J(p.Add(a, v(u(c))+180)) = e
	*J(p.Add(a, v(u(c))+212)) = e
	*J(p.Add(a, v(u(c))+240)) = e
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(c))+176)) = aB
	aC = 3
	*H(p.Add(a, v(u(c))+262)) = h(aC)
	*I(p.Add(a, v(u(c))+236)) = c + 328
	base.MemoryFill(m, c+264, i(0), i(48))
	z = 0
	*J(p.Add(a, v(u(c))+316)) = z
	A = 1
	*B(p.Add(a, v(u(c))+312)) = b(A)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = 1099511627776
	*J(p.Add(a, v(u(c))+120)) = z
	*I(p.Add(a, v(u(c))+152)) = 2
	*J(p.Add(a, v(u(c))+144)) = z
	*I(p.Add(a, v(u(c))+116)) = l2
	o = l1 + l2
	*I(p.Add(a, v(u(c))+112)) = o
	*I(p.Add(a, v(u(c))+108)) = l1
	*I(p.Add(a, v(u(c))+104)) = l1
	if l2 == 0 {
		k = l1
		goto f
	}
	C = 0
o:
	q = l1 + C
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	X = aD + -9
	if 23 < u(X) {
		k = q
		goto f
	}
	if i(1)<<(uint(X)%32)&8388627 == 0 {
		k = q
		goto f
	}
	Y = 1
	*I(p.Add(a, v(u(c))+104)) = q + Y
	Z = C + Y
	if l2 != Z {
		C = Z
		goto o
	}
	s = l1
	t = 1
	w = o
g:
	*I(p.Add(a, v(u(c))+144)) = t
	*I(p.Add(a, v(u(c))+148)) = w - s
h:
	aM = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+132)) = aM
	ab = 1
	aN = i(*B(p.Add(a, v(u(c))+332)))
	if aN != 0 {
		f = ab
		goto b
	}
	ac = i(*B(p.Add(a, v(u(c))+312)))
	cq = j(*U(p.Add(a, v(u(c))+144)))
	if cq == 0 {
		goto m
	}
	if ac&1 == 0 {
		goto m
	}
	aO = i(*B(p.Add(a, v(u(c))+316)))
	if aO&1 == 0 {
		goto p
	}
	cr = *J(p.Add(a, v(u(c))+240))
	if cr != 0 {
		goto q
	}
p:
	Fn28999(m, c+48, c+120)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto i
	}
	aQ = *I(p.Add(a, v(u(c))+48))
	aR = i(*S(p.Add(a, v(u(c))+59)))
	aS = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 9359917
	*I(p.Add(a, v(u(c))+12)) = aS
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = 2
	if aR < 0 {
		goto r
	}
	ad = c + 48
s:
	*I(p.Add(a, v(u(c))+8)) = ad
	Fn52178(m, 3141, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto t
	}
	cf = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < cf {
		goto u
	}
	cg = *I(p.Add(a, v(u(c))+48))
	ch = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
u:
	f = 1
b:
	aw = c + 120
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	Fn9058(m, ci)
	a = m.M
	ax = *I(p.Add(a, v(u(aw))+4))
	if ax == 0 {
		goto v
	}
	Fn9018(m, ax, 1)
	a = m.M
v:
	cj = Fn17597(m, c+160)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	if ay == 0 {
		goto w
	}
	cm = *I(p.Add(a, v(u(c))+336))
	m.T0[ay].(func(*base.Module, i))(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto x
	}
w:
	m.G0 = c + 352
	return f
y:
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 35, 1))))
	if -1 < b7 {
		goto z
	}
	b8 = *I(p.Add(a, v(u(l5))+24))
	b9 = *I(p.Add(a, v(u(l5))+32))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
z:
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+24)), 0, 8))) = cE
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+32)), 0, 4))) = ca
	cb = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cb {
		goto A
	}
	cc = *I(p.Add(a, u(d)))
	cd = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
A:
	au = c + 80
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	Fn9058(m, ce)
	a = m.M
	av = *I(p.Add(a, v(u(au))+4))
	if av == 0 {
		goto B
	}
	Fn9018(m, av, 1)
	a = m.M
B:
	f = 0
	goto b
a:
	bZ = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = c + 120
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	Fn9058(m, b0)
	a = m.M
	as = *I(p.Add(a, v(u(ar))+4))
	if as == 0 {
		goto C
	}
	Fn9018(m, as, 1)
	a = m.M
C:
	b1 = Fn17597(m, c+160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	if at == 0 {
		goto D
	}
	b4 = *I(p.Add(a, v(u(c))+336))
	m.T0[at].(func(*base.Module, i))(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto E
	}
D:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
e:
	return 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(x)
	F = 0
	if l5 == F {
		f = F
		goto b
	}
	if x != 0 {
		f = F
		goto b
	}
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = 1099511627776
	*J(p.Add(a, v(u(c))+80)) = az
	ag = *I(p.Add(a, v(u(c))+200))
	ba = *I(p.Add(a, v(u(c))+196))
	if ag != ba {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = Q
	*J(p.Add(a, v(u(c))+48)) = Q
G:
	be = Fn17593(m, c+48, c+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto H
	}
	K = c + 48
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if bj == 0 {
		goto I
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	Fn9058(m, bk)
	a = m.M
I:
	ai = *I(p.Add(a, v(u(K))+4))
	if ai == 0 {
		goto J
	}
	Fn9018(m, ai, 1)
	a = m.M
J:
	bl = Fn17594(m, c+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+92))
	bo = *I(p.Add(a, v(u(c))+88))
	d = Fn9782(m, c+36, bl, bn-bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	bq = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+92)) = bq
	aj = *I(p.Add(a, v(u(c))+224))
	L = *I(p.Add(a, v(u(c))+220))
	if aj != L {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = T
	*J(p.Add(a, v(u(c))+48)) = T
L:
	bs = Fn17593(m, c+48, c+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto M
	}
	O = c + 48
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if bx == 0 {
		goto N
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Fn9058(m, by)
	a = m.M
N:
	al = *I(p.Add(a, v(u(O))+4))
	if al == 0 {
		goto O
	}
	Fn9018(m, al, 1)
	a = m.M
O:
	bz = Fn17594(m, c+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	bB = *I(p.Add(a, v(u(c))+92))
	bC = *I(p.Add(a, v(u(c))+88))
	n = Fn9782(m, c+48, bz, bB-bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(c))+200))
	bE = *I(p.Add(a, v(u(c))+196))
	if am == bE {
		goto P
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(am+-84)), 0, 4)))
	y = bF
k:
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if -1 < bJ {
		goto Q
	}
	bK = *I(p.Add(a, u(l5)))
	bL = *I(p.Add(a, v(u(l5))+8))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
Q:
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(l5))) = cz
	an = 0
	*B(p.Add(a, u(d))) = b(an)
	ao = 8
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(d+ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+ao)), 0, 4))) = bM
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))) = b(an)
	bN = Fn7951(m, l5+12, y)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto R
	}
	goto y
n:
	*I(p.Add(a, v(u(c))+32)) = 542652
	Fn52178(m, 1235, 0, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = ab
	goto b
q:
	af = 0
	a8 = i(*B(p.Add(a, v(u(l0))+4)))
	if a8 == af {
		x = af
		goto j
	}
	goto n
m:
	a6 = i(*B(p.Add(a, v(u(l0))+4)))
	if a6 != 0 {
		goto n
	}
	ae = 0
	if ac&1 == ae {
		x = ae
		goto j
	}
	a7 = i(*B(p.Add(a, v(u(c))+316)))
	cv = *J(p.Add(a, v(u(c))+240))
	x = base.B2i32(a7&1 == 0) | base.B2i32(cv == 0)
	goto j
i:
	aY = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	if aY == 0 {
		goto S
	}
	m.ExcPending = 1
	goto a
f:
	if k == o {
		s = l1
		t = A
		w = o
		goto g
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aE == 0 {
		s = l1
		t = A
		w = k
		goto g
	}
	Fn17591(m, c+120, c+104, c+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto T
	}
	aI = *I(p.Add(a, v(u(c))+144))
	if aI != 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(c))+104))
	E = *I(p.Add(a, v(u(c))+112))
	if D == E {
		g = D
		goto l
	}
	l = D
U:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aa = aJ + -9
	if 23 < u(aa) {
		g = l
		goto l
	}
	if i(1)<<(uint(aa)%32)&8388627 == 0 {
		g = l
		goto l
	}
	r = l + 1
	*I(p.Add(a, v(u(c))+104)) = r
	if r != E {
		l = r
		goto U
	}
	g = r
l:
	if g == E {
		goto h
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aK == 0 {
		goto h
	}
	aL = *I(p.Add(a, v(u(c))+108))
	s = aL
	t = 2
	w = g
	goto g
T:
	aG = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = aH
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto i
r:
	ad = aQ
	goto s
t:
	aU = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aV {
		goto V
	}
	aW = *I(p.Add(a, v(u(c))+48))
	aX = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto i
S:
	m.G0 = c
	aZ = Fn9042(m, i(ct))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn25232(m, l3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto W
	}
	Fn9043(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = 1
	goto b
W:
	a2 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		{
			m.ExcTag = u(a2)
			m.ExcVals[0] = v(cu)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = c + 80
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	Fn9058(m, bY)
	a = m.M
	aq = *I(p.Add(a, v(u(ap))+4))
	if aq == 0 {
		goto X
	}
	Fn9018(m, aq, 1)
	a = m.M
X:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
F:
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = R
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-96)), 0, 4)))
	bc = Fn17592(m, c+48, bb+76)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	goto G
H:
	bg = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = c + 48
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if bh == 0 {
		goto Y
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	Fn9058(m, bi)
	a = m.M
Y:
	ah = *I(p.Add(a, v(u(G))+4))
	if ah == 0 {
		goto Z
	}
	Fn9018(m, ah, 1)
	a = m.M
Z:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto d
c:
	bT = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bU {
		goto aa
	}
	bV = *I(p.Add(a, u(d)))
	bW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto d
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = V
	*J(p.Add(a, v(u(c))+48)) = V
	Fn17595(m, c+48, L, aj-L)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	goto L
M:
	bu = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = c + 48
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if bv == 0 {
		goto ab
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	Fn9058(m, bw)
	a = m.M
ab:
	ak = *I(p.Add(a, v(u(N))+4))
	if ak == 0 {
		goto ac
	}
	Fn9018(m, ak, 1)
	a = m.M
ac:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto c
P:
	P = 0
	bG = i(*B(p.Add(a, v(u(c))+316)))
	if bG&1 == P {
		y = P
		goto k
	}
	cy = *J(p.Add(a, v(u(c))+240))
	if cy == 0 {
		y = P
		goto k
	}
	Fn17596(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 17826008, 4)))
	y = bI
	goto k
R:
	bP = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bQ {
		goto ad
	}
	bR = *I(p.Add(a, u(n)))
	bS = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto c
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bj, c, z, k, bk, bl, bm, at, bn, e, w, r, bo, bp, O, P i
	var bq, br, au, av, aw, x, bs, bt, ax, bu, bv, bw, bx, by, bz, ay i
	var bA, Q, az, t, aA, aB, y, bB, bC, aC, bD, bE, bF, bG, bH, bI i
	var aD, bJ, R, bK, aE, aF, bL, bM, bN, bO, bP, bQ, aG, bR, aH, bS i
	var bT, bU, bV, bW, bX, aI, bY, A, bZ, aJ, l, g, f, n, aK, aL i
	var aM, S, aN, aO, aP, b0, T, C, aQ, V, D, W, E, b1, aR, X i
	var Y, F, Z, aa, G, b2, aS, aT, ab, h, o, aU, ac, aV, ad, ae i
	var aW, b3, aX, s, H, K, af, aY, b4, ag, aZ, ah, b5, a0, ai, b6 i
	var a1, L, a2, a3, aj, a4, b7, b8, b9, ca, ak, a5, a6, al, cb, cc i
	var cd, a7, ce, cf, cg, ch, ci, cj, ck, cl, cm, am, cn, a8, co, an i
	var cp, a9, cq, ao, cr, ba, cs, ap, aq, ar, ct, bb, cu, d i
	var cv, cw, cx, cy, cz, bc, bd, be, bf, as, bg, bh, bi, q, N j
	bj = m.G0
	c = bj - 560
	m.G0 = c
	if l1 == 0 {
		d = 1
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	if l3 == 0 {
		goto g
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 1108, 4)))
	if bl == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4))) = 149253
	*I(p.Add(a, v(u(c))+336)) = 1446386
	Fn52178(m, 1221, 0, c+336)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	d = 1
b:
	m.G0 = c + 560
	return d
C:
	ar = 1
	ct = i(*B(p.Add(a, v(u(c))+364)))
	if ct != ar {
		d = ar
		goto b
	}
	bb = 0
	*I(p.Add(a, v(u(c))+360)) = bb
	*B(p.Add(a, v(u(c))+364)) = b(bb)
	cu = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, cu)
	a = m.M
	d = ar
	goto b
h:
	*I(p.Add(a, u(l5))) = aq
	*J(p.Add(a, u(l4))) = base.I64_extend_i32_u(ap)
	d = e
	goto b
D:
	ao = 1
	cr = i(*B(p.Add(a, v(u(c))+364)))
	if cr != ao {
		d = ao
		goto b
	}
	ba = 0
	*I(p.Add(a, v(u(c))+360)) = ba
	*B(p.Add(a, v(u(c))+364)) = b(ba)
	cs = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, cs)
	a = m.M
	d = ao
	goto b
E:
	an = 1
	cp = i(*B(p.Add(a, v(u(c))+364)))
	if cp != an {
		d = an
		goto b
	}
	a9 = 0
	*I(p.Add(a, v(u(c))+360)) = a9
	*B(p.Add(a, v(u(c))+364)) = b(a9)
	cq = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, cq)
	a = m.M
	d = an
	goto b
F:
	am = 1
	cn = i(*B(p.Add(a, v(u(c))+364)))
	if cn != am {
		d = am
		goto b
	}
	a8 = 0
	*I(p.Add(a, v(u(c))+360)) = a8
	*B(p.Add(a, v(u(c))+364)) = b(a8)
	co = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, co)
	a = m.M
	d = am
	goto b
g:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = *I(p.Add(a, v(u(l2))+8))
	bo = i(*B(p.Add(a, u(l2))))
	switch bo {
	case 0, 1, 2:
		d = e
		goto b
	case 3, 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	default:
		goto c
	}
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if at == 0 {
		goto g
	}
	if at == 15060140 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4))) = 36724
	Fn52178(m, 1235, 0, c+320)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto c
	}
a:
	return 0
j:
	if l3 == 0 {
		goto k
	}
	if N == -1 {
		goto U
	}
	if N < 513 {
		goto k
	}
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 168860
	Fn52178(m, 1235, 0, c+112)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto c
T:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = 850245
	Fn52178(m, 1235, 0, c+304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
S:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 856309
	Fn52178(m, 1235, 0, c+288)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
R:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4))) = 1017899
	Fn52178(m, 1235, 0, c+272)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
Q:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4))) = 774470
	Fn52178(m, 1235, 0, c+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
P:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 856348
	Fn52178(m, 1235, 0, c+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
O:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 899316
	Fn52178(m, 1235, 0, c+224)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
N:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = 774615
	Fn52178(m, 1235, 0, c+208)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
K:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 845373
	Fn52178(m, 1235, 0, c+192)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
L:
	if l3 == 0 {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 788546
	Fn52178(m, 1235, 0, c+160)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto c
M:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 936039
	Fn52178(m, 1235, 0, c+144)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
I:
	if r != 0 {
		goto W
	}
	N = -1
	goto j
J:
	if r == 0 {
		goto X
	}
	av = m.G4
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = aw
	x = Fn9460(m, r, aw, 10)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, u(av)))
	if bt == 0 {
		goto Y
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))) = b(ax)
	*I(p.Add(a, v(u(c))+360)) = ax
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+356)) = bu
	*I(p.Add(a, v(u(c))+348)) = k
	*I(p.Add(a, v(u(c))+352)) = z - k
	bv = Fn11009(m, c+348)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+104)) = 65
	*I(p.Add(a, v(u(c))+100)) = bv
	*I(p.Add(a, v(u(c))+96)) = 2147483647
	Fn52178(m, 1426, 0, c+96)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto l
	}
	goto C
G:
	O = 0
	if w == O {
		au = O
		goto m
	}
	P = Fn9460(m, w, 0, 10)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if u(P) < 7 {
		au = P
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 6
	*I(p.Add(a, v(u(c))+20)) = 770385
	*I(p.Add(a, v(u(c))+16)) = P
	Fn52178(m, 1426, 0, c+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
H:
	if l3 == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 833218
	Fn52178(m, 1235, 0, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
m:
	*I(p.Add(a, u(l5))) = au
	d = O
	goto b
Z:
	if u(y) < 31 {
		ap = t
		aq = y
		goto h
	}
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))) = b(aH)
	*I(p.Add(a, v(u(c))+360)) = aH
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+356)) = bS
	*I(p.Add(a, v(u(c))+348)) = k
	*I(p.Add(a, v(u(c))+352)) = z - k
	bT = Fn11009(m, c+348)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+72)) = 30
	*I(p.Add(a, v(u(c))+68)) = bT
	*I(p.Add(a, v(u(c))+64)) = y
	Fn52178(m, 1425, 0, c+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto n
	}
	goto F
o:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))) = b(aF)
	*I(p.Add(a, v(u(c))+360)) = aF
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+356)) = bL
	*I(p.Add(a, v(u(c))+348)) = k
	*I(p.Add(a, v(u(c))+352)) = z - k
	bM = Fn11009(m, c+348)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+56)) = 65
	*I(p.Add(a, v(u(c))+52)) = bM
	*I(p.Add(a, v(u(c))+48)) = aE
	Fn52178(m, 1426, 0, c+48)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto p
	}
	goto E
aa:
	if u(y) <= u(t) {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 9359917
	Fn52178(m, 1427, 0, c+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
i:
	ap = 10
	aq = R
	goto h
q:
	aA = m.G4
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = aB
	y = Fn9460(m, w, aB, 10)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, u(aA)))
	if bC == 0 {
		goto ac
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))) = b(aC)
	*I(p.Add(a, v(u(c))+360)) = aC
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+356)) = bD
	*I(p.Add(a, v(u(c))+348)) = k
	*I(p.Add(a, v(u(c))+352)) = z - k
	bE = Fn11009(m, c+348)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+88)) = 30
	*I(p.Add(a, v(u(c))+84)) = bE
	*I(p.Add(a, v(u(c))+80)) = 2147483647
	Fn52178(m, 1425, 0, c+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto r
	}
	goto D
X:
	az = 0
	if w == az {
		R = az
		goto i
	}
	t = 0
	goto q
Y:
	if w != 0 {
		t = x
		goto q
	}
	Q = 0
	if x == Q {
		R = Q
		goto i
	}
	if 66 <= u(x) {
		aE = x
		goto o
	}
	ap = x
	aq = Q
	goto h
l:
	by = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))))
	if bz != 1 {
		goto ad
	}
	ay = 0
	*I(p.Add(a, v(u(c))+360)) = ay
	*B(p.Add(a, v(u(c))+364)) = b(ay)
	bA = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bA)
	a = m.M
ad:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
ac:
	if t|y != 0 {
		goto aa
	}
	R = 0
	goto i
r:
	bH = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))))
	if bI != 1 {
		goto ae
	}
	aD = 0
	*I(p.Add(a, v(u(c))+360)) = aD
	*B(p.Add(a, v(u(c))+364)) = b(aD)
	bJ = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bJ)
	a = m.M
ae:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
ab:
	if u(t) <= 65 {
		goto Z
	}
	aE = t
	goto o
p:
	bP = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))))
	if bQ != 1 {
		goto af
	}
	aG = 0
	*I(p.Add(a, v(u(c))+360)) = aG
	*B(p.Add(a, v(u(c))+364)) = b(aG)
	bR = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bR)
	a = m.M
af:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
n:
	bW = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))))
	if bX != 1 {
		goto ag
	}
	aI = 0
	*I(p.Add(a, v(u(c))+360)) = aI
	*B(p.Add(a, v(u(c))+364)) = b(aI)
	bY = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bY)
	a = m.M
ag:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
W:
	A = c + 348
	bZ = m.G0
	aJ = bZ - 16
	l = r
ah:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if g == 9 {
		goto s
	}
	if g == 32 {
		goto s
	}
	if g == 0 {
		goto ai
	}
	f = l + 65535
	n = aJ + 12
	if g != 45 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = -1
	aK = l + 1
	if aK == f {
		L = n
		goto f
	}
	S = aK
	aN = 8
	aO = 368547758
	aP = 92233720
ak:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	T = b0
	C = S
	aQ = aN
	V = aO
	D = aP
al:
	if T&255 != 48 {
		goto am
	}
	W = C
an:
	E = W + 1
	if E != f {
		goto ao
	}
	aj = 0
	a4 = f
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = a4
	if g == 45 {
		goto aq
	}
	bi = base.I64_extend_i32_u(aj)
ar:
	q = bi
d:
	if 4294967295 < q {
		goto as
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if b7 == 0 {
		N = q
		goto j
	}
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = -1
	*I(p.Add(a, v(u(c))+128)) = 238349
	Fn52178(m, 1439, 0, c+128)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
t:
	aj = a2
	a4 = a3
	goto ap
e:
	*I(p.Add(a, u(A))) = 34
	if g == 45 {
		goto at
	}
	bh = -1
au:
	q = bh
	goto d
u:
	q = bg
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 33
	bg = 0
	goto u
ai:
	L = aJ + 12
	goto f
s:
	l = l + 1
	goto ah
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
	aL = i(*B(p.Add(a, u(l))))
	if aL != 43 {
		T = aL
		C = l
		aQ = 15
		V = 737095516
		D = 184467440
		goto al
	}
	aM = l + 1
	if aM == f {
		L = n
		goto f
	}
	S = aM
	aN = 15
	aO = 737095516
	aP = 184467440
	goto ak
v:
	if u(f) < u(Y) {
		goto av
	}
	Z = Y
aw:
	if F == Z {
		h = X
		o = F
		goto ax
	}
	aa = X
	G = F
ay:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aS = (b2 + -48) & 255
	if 9 < u(aS) {
		a2 = aa
		a3 = G
		goto t
	}
	aT = aa*10 + aS
	ab = G + 1
	if ab != Z {
		aa = aT
		G = ab
		goto ay
	}
	h = aT
	o = ab
ax:
	if o == f {
		a2 = h
		a3 = o
		goto t
	}
	aU = o + 9
	if u(f) < u(aU) {
		goto az
	}
	ac = aU
aA:
	aV = 0
	ad = aV
	ae = aV
aB:
	aW = o + ad
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	aX = (b3 + -48) & 255
	if 9 < u(aX) {
		af = aW
		aY = ae
		goto aC
	}
	s = ae*10 + aX
	H = ad + 1
	K = o + H
	if K != ac {
		ad = H
		ae = s
		goto aB
	}
	if ac != f {
		goto aD
	}
	if H == 9 {
		goto w
	}
	af = K
	aY = s
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = af
	cz = j(*U(p.Add(a, base.MemoryEA(m, v(u((af-o)<<2)), 14720672, 4))))
	bc = cz*base.I64_extend_i32_u(h) + base.I64_extend_i32_u(aY)
	if g == 45 {
		goto aE
	}
	bd = bc
aF:
	q = bd
	goto d
am:
	aR = T + -48
	if 9 < u(aR&255) {
		L = n
		goto f
	}
	X = aR & 255
	Y = C + 9
	F = C + 1
	goto v
aG:
	X = 0
	Y = W + 10
	F = E
	goto v
ao:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if b1 == 48 {
		W = E
		goto an
	}
	goto aG
av:
	Z = f
	goto aw
az:
	ac = f
	goto aA
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = ah
	as = base.I64_extend_i32_u(s)*10 + base.I64_extend_i32_u(h)*10000000000 + base.I64_extend_i32_u(ag)&255
	if g != 45 {
		bg = as
		goto u
	}
	if 9223372036854775808 < v(as) {
		goto e
	}
	q = 0 - as
	goto d
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = K
	be = base.I64_extend_i32_u(h)*1000000000 + base.I64_extend_i32_u(s)
	if g == 45 {
		goto aH
	}
	bf = be
aI:
	q = bf
	goto d
aD:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ag = b4 + -48
	if 9 < u(ag&255) {
		goto w
	}
	aZ = o + H
	ah = aZ + 1
	if ah == f {
		goto x
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	a0 = b5 + -48
	if 9 < u(a0&255) {
		goto x
	}
	ai = aZ + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = ai
	if ai == f {
		goto aJ
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if u((b6+-48)&255) < 10 {
		goto e
	}
	if u(h) <= u(D) {
		goto y
	}
	goto e
aE:
	bd = 0 - bc
	goto aF
y:
	a1 = a0 + ag*10
	if h != D {
		goto z
	}
	if u(V) < u(s) {
		goto e
	}
	if s != V {
		goto z
	}
	if u(aQ) < u(a1&255) {
		goto e
	}
z:
	q = base.I64_extend_i32_u(s)*100 + base.I64_extend_i32_u(h)*100000000000 + base.I64_extend_i32_u(a1)&255
	goto d
aJ:
	if u(D) < u(h) {
		goto e
	}
	goto y
aH:
	bf = 0 - be
	goto aI
at:
	bh = j(-9223372036854775807 - 1)
	goto au
aq:
	bi = base.I64_extend_i32_s(0 - aj)
	goto ar
V:
	ak = 0
	if r == ak {
		a7 = ak
		goto A
	}
	a5 = m.G4
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = a6
	al = Fn9460(m, r, a6, 10)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, u(a5)))
	if cc != 0 {
		goto aK
	}
	if u(al) < 54 {
		a7 = al
		goto A
	}
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 53
	*I(p.Add(a, v(u(c))+180)) = 770385
	*I(p.Add(a, v(u(c))+176)) = al
	Fn52178(m, 1426, 0, c+176)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto c
A:
	*J(p.Add(a, u(l4))) = base.I64_extend_i32_u(a7)
	d = ak
	goto b
k:
	*J(p.Add(a, u(l4))) = N
	d = e
	goto b
}
func Fn25731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bd, c, W, be, bf, bg, bh, bi, bj, bk, bl, X, bm, D, Y i
	var Z, n, aa, E, bn, bo, bp, bq, br, ab, ac, ad, bs, ae, af, F i
	var ag, ah, bt, bu, G, ai, aj, o, bv, w, bw, bx, by, bz, bA, ak i
	var bB, bC, bD, al, am, an, ao, ap, aq, bE, bF, ar, K, bG, as, bH i
	var at, x, au, L, av, aw, bI, bJ, ax, N, ay, az, bK, bL, bM, bN i
	var aA, bO, bP, bQ, bR, y, bS, e, aB, O, bT, aC, bU, bV, aD, bW i
	var bX, bY, bZ, aE, b0, b1, b2, b3, aF, aG, b4, P, aH, b5, q, b6 i
	var b7, b8, b9, aI, aJ, aK, aL, aM, aN, aO, ca, aP, cb, r, Q, d i
	var cc, cd, ce, aQ, aR, R, cf, aS, S, aT, s, aU, cg, z, ch, ci i
	var cj, ck, cl, aV, cm, cn, co, aW, aX, aY, aZ, a0, a1, cp, A, T i
	var a2, a3, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, a4, cB, cC i
	var C, cD, cE, cF, cG, t, a5, f, cH, a6, g, k, l i
	var cI, a7, cJ, a8, a9, cK, ba, bb, bc j
	V = 0
	bd = m.G0
	c = bd - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = V
	*I(p.Add(a, v(u(c))+60)) = l3
	W = c + 64
	*I(p.Add(a, v(u(c))+68)) = W
	be = Fn16390(m, l0, 20000, V)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		l = 1
		goto d
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 116, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 12 {
		goto j
	}
	*I(p.Add(a, v(u(c))+44)) = 14814388
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+48)) = c + 44
	bk = *I(p.Add(a, u(l1)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 672, 4)))
	X = m.T0[bl].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	if X != 14 {
		at = l3
		x = D
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if Y == 0 {
		goto l
	}
	Z = l1 + 164
	n = Z
	aa = Y
	E = D
m:
	bn = Fn25751(m, l0, aa, c+56, c+44, c+28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	bp = i(*B(p.Add(a, v(u(c))+28)))
	if bp != 0 {
		goto n
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	af = E
	F = bq
o:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if ag != 0 {
		n = af
		aa = ag
		E = F
		goto m
	}
l:
	ah = *I(p.Add(a, v(u(c))+72))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if bt != 0 {
		goto f
	}
	if ah != 0 {
		goto f
	}
	bu = *I(p.Add(a, v(u(c))+52))
	if bu == 0 {
		goto p
	}
f:
	G = *I(p.Add(a, v(u(c))+64))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if ai == 0 {
		ar = G
		K = ah
		goto q
	}
	aj = G
	o = ai
r:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 164, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 84, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, w)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	ak = Fn9959(m, l0, by, w, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 180, 4))) = ak
	if ak == 0 {
		goto b
	}
	Fn10144(m, o)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 76, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 420, 4)))
	an = *I(p.Add(a, v(u(o))+172))
	if u(an) < u(am) {
		goto s
	}
	ao = an
t:
	*I(p.Add(a, v(u(al))+420)) = ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if aq != 0 {
		aj = ap
		o = aq
		goto r
	}
	bE = *I(p.Add(a, v(u(c))+64))
	bF = *I(p.Add(a, v(u(c))+72))
	ar = bE
	K = bF
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4))) = K
	cI = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(l1))+180)) = cI
	*I(p.Add(a, v(u(l1))+188)) = ar
	bG = *I(p.Add(a, v(u(c))+68))
	if K != 0 {
		goto u
	}
	as = l1 + 188
v:
	*I(p.Add(a, v(u(l1))+192)) = as
	bH = *I(p.Add(a, v(u(l1))+164))
	at = l1 + 180
	x = bH
k:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if au == 0 {
		goto w
	}
	L = au
	av = x
	aw = x + 4
x:
	bI = Fn25731(m, l0, L, c+28, at)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(c))+28))
	if ax == L {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = ax
y:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if ay != 0 {
		L = ay
		av = N
		aw = N + 4
		goto x
	}
w:
	if X != 14 {
		t = l1
		goto e
	}
	az = *I(p.Add(a, v(u(c))+44))
	if az == 14814388 {
		goto z
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4))) = az
	bL = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(l1))+168)) = bL
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	bN = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(l1))+172)) = bM + bN
z:
	aA = *I(p.Add(a, v(u(c))+64))
	if aA == 14814388 {
		t = l1
		goto e
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4))) = aA
	bP = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(l1))+168)) = bP
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	bR = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(l1))+172)) = bQ + bR
	t = l1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	l = 0
d:
	m.G0 = c + 80
	return l
a:
	return 0
b:
	l = 1
	goto d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	l = k
	goto d
A:
	a5 = 0
	f = Fn10072(m, aG)
	a = m.M
	cH = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(cH)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(a5)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	bc = 0
	*J(p.Add(a, v(u(f))+144)) = bc
	a6 = 1
	*I(p.Add(a, v(u(f))+80)) = a6
	*H(p.Add(a, v(u(f))+103)) = h(a6)
	*I(p.Add(a, u(f))) = 9755912
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = bc
	g = f
	k = a5
	goto c
j:
	bW = *I(p.Add(a, u(l1)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 116, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 2 {
		t = l1
		goto e
	}
	*I(p.Add(a, v(u(c))+44)) = 14814388
	*I(p.Add(a, v(u(c))+52)) = 0
	aE = c + 44
	*I(p.Add(a, v(u(c))+48)) = aE
	b0 = Fn25751(m, l0, l1, c+56, aE, c+43)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto b
	}
	b2 = i(*B(p.Add(a, v(u(c))+43)))
	if b2 != 1 {
		goto B
	}
	b3 = *I(p.Add(a, v(u(c))+52))
	aF = *I(p.Add(a, v(u(c))+72))
	switch b3 + aF {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	aP = Fn9798(m, 200)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
	r = 0
	Q = c + 44
	d = Fn10072(m, aP)
	a = m.M
	cc = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(cc)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(r)
	*B(p.Add(a, v(u(d))+104)) = b(r)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	*I(p.Add(a, u(d))) = 9762024
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = cd
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(r)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(d))+172)) = aQ
	if aQ != 0 {
		goto E
	}
	aR = d + 164
F:
	*I(p.Add(a, v(u(d))+168)) = aR
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = R
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+184)) = R
	cf = 1
	*B(p.Add(a, v(u(d))+103)) = b(cf)
	aS = d + 188
	*I(p.Add(a, v(u(d))+192)) = aS
	S = *I(p.Add(a, v(u(c))+64))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if aT == R {
		A = S
		goto G
	}
	s = aT
	aU = S
H:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 164, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 84, 4)))
	cj = m.T0[ci].(func(*base.Module, i) i)(m, z)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	aV = Fn9959(m, l0, cj, z, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 180, 4))) = aV
	if aV == 0 {
		goto b
	}
	Fn10144(m, s)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 76, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 420, 4)))
	aY = *I(p.Add(a, v(u(s))+172))
	if u(aY) < u(aX) {
		goto I
	}
	aZ = aY
J:
	*I(p.Add(a, v(u(aW))+420)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if a1 != 0 {
		s = a1
		aU = a0
		goto H
	}
	cp = *I(p.Add(a, v(u(c))+64))
	A = cp
G:
	cK = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(d))+180)) = cK
	T = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(d))+196)) = T
	*I(p.Add(a, v(u(d))+188)) = A
	a2 = *I(p.Add(a, v(u(c))+68))
	if T != 0 {
		goto K
	}
	a3 = aS
L:
	*I(p.Add(a, v(u(d))+192)) = a3
	if A == 14814388 {
		g = d
		k = r
		goto c
	}
	cq = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4))) = A
	*I(p.Add(a, v(u(d))+168)) = a2
	cr = *I(p.Add(a, v(u(d))+172))
	*I(p.Add(a, v(u(d))+172)) = cr + T
	g = d
	k = r
	goto c
p:
	y = Fn9798(m, 168)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if y == 0 {
		goto M
	}
	a7 = 0
	e = Fn12990(m, y)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = a7
	aB = 1
	*I(p.Add(a, v(u(e))+136)) = aB
	*B(p.Add(a, v(u(e))+132)) = b(aB)
	O = 0
	*I(p.Add(a, v(u(e))+128)) = O
	*I(p.Add(a, v(u(e))+112)) = O
	bT = 8
	*B(p.Add(a, v(u(e))+98)) = b(bT)
	*I(p.Add(a, u(e))) = 9918340
	*B(p.Add(a, v(u(e))+104)) = b(O)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+116)) = e + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = a7
	cJ = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	a8 = cJ * 21
	if base.I32_wrap_i64(j(v(a8)>>32)) != 0 {
		goto N
	}
	aC = base.I32_wrap_i64(a8)
O:
	*I(p.Add(a, v(u(e))+80)) = aC
	bU = 8
	*B(p.Add(a, v(u(e))+98)) = b(bU)
	bV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(bV)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	a9 = 0
	*J(p.Add(a, v(u(e))+144)) = a9
	aD = 1
	*I(p.Add(a, v(u(e))+80)) = aD
	*H(p.Add(a, v(u(e))+103)) = h(aD)
	*I(p.Add(a, u(e))) = 9755912
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = a9
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	l = base.B2i32(y == 0)
	goto d
n:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	ab = br + -1
	*I(p.Add(a, v(u(l1))+172)) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ab == 0 {
		ae = Z
		goto P
	}
	bs = *I(p.Add(a, v(u(l1))+168))
	if bs != ac {
		goto Q
	}
	ae = n
P:
	*I(p.Add(a, v(u(l1))+168)) = ae
Q:
	*I(p.Add(a, u(n))) = ad
	af = n
	F = ad
	goto o
s:
	ao = am
	goto t
u:
	as = bG
	goto v
N:
	aC = -1
	goto O
B:
	cs = *I(p.Add(a, u(l1)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 116, 4)))
	cu = m.T0[ct].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 2 {
		goto g
	}
	cw = *I(p.Add(a, u(l1)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 672, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 18 {
		goto g
	}
	Fn10049(m, l1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
g:
	a4 = 1
	*I(p.Add(a, v(u(c))+36)) = a4
	ba = 4294967752
	*J(p.Add(a, v(u(c))+28)) = ba
	bb = 4294967764
	*J(p.Add(a, v(u(c))+20)) = bb
	cB = *I(p.Add(a, u(l1)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 308, 4)))
	*J(p.Add(a, u(c))) = bb
	*J(p.Add(a, v(u(c))+8)) = ba
	C = m.T0[cC].(func(*base.Module, i, i, i, i, i) i)(m, l1, c+8, c+36, c, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if C == 0 {
		l = a4
		goto d
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 224, 4)))
	m.T0[cF].(func(*base.Module, i))(m, C)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	t = C
	goto e
R:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	g = ca
	k = aM
	goto c
h:
	g = 0
	k = aO
	goto c
D:
	P = *I(p.Add(a, v(u(c))+64))
	if P == 14814388 {
		goto i
	}
	aH = aF + -1
	*I(p.Add(a, v(u(c))+72)) = aH
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = b5
	if aH != 0 {
		goto S
	}
	*I(p.Add(a, v(u(c))+68)) = W
S:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if q == 0 {
		goto i
	}
	b6 = Fn10142(m, q, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto b
	}
	Fn10144(m, q)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 76, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 420, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 172, 4)))
	if u(aK) < u(aJ) {
		goto T
	}
	aL = aK
U:
	*I(p.Add(a, v(u(aI))+420)) = aL
	g = q
	k = 0
	goto c
C:
	aG = Fn9798(m, 168)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aG != 0 {
		goto A
	}
	aO = 1
	goto h
i:
	aM = 0
	aN = *I(p.Add(a, v(u(c))+44))
	if aN != 14814388 {
		goto R
	}
	aO = aM
	goto h
T:
	aL = aJ
	goto U
E:
	aR = ce
	goto F
I:
	aZ = aX
	goto J
K:
	a3 = a2
	goto L
}
func Fn25942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, c, bV, aH, k, d, bW, aI, bX, aJ, aK, bY, bZ, aL, b0, b1 i
	var b2, b3, b4, aM, O, aN, b5, b6, b7, b8, b9, ca, cb, cc, aO, l i
	var e, cd, aP, ce, aQ, aR, cf, cg, aS, ch, ci, cj, ck, cl, cm, aT i
	var n, f, cn, aU, co, aV, aW, cp, cq, aX, cr, cs, ct, cu, cv, cw i
	var aY, o, g, cx, aZ, cy, a0, a1, cz, cA, a2, cB, cC, cD, cE, cF i
	var cG, a3, q, h, cH, a4, cI, a5, a6, cJ, cK, a7, cL, cM, cN, cO i
	var cP, cQ, s, a8, cR, cS, a9, cT, cU, cV, cW, ba, bb, bc, w, P i
	var t, x, G, X, am, cX, cY, cZ, c0, c1, c2, bd, Q, be, c3, c4 i
	var bf, c5, H, c6, c7, bg, c8, c9, an, bh, da, bi, ao, db, dc, bj i
	var dd, de, df, dg, Y, C, Z, dh, ap, bk, F, aa, aq, bl, R, bm i
	var di, dj, dk, dl, dm, dn, do, dp, dq, S, ab, ar, T, bn, dr, ds i
	var dt, du, dv, dw, dx, bo, dy, dz, K, dA, r, bp, as, at, au, av i
	var aw, bq, ax, ay, az, U, ac, L, br, bs, bt, N, ad, bu, y, bv i
	var bw, V, D, dB, dC, dD, dE, dF, aA, aB, aC, ae, z, A, bx, aD i
	var aE, dG, by, dH, dI, bz, dJ, dK, dL, aF, aG, dM, bA, dN, dO, bB i
	var dP, dQ, dR, bC, bD, W, bE, bF, dS, dT, bG, E i
	var af, dU, bH, dV, dW, dX, ag, dY, bI, dZ, d0, ah, d1, bJ, d2, d3 j
	var ai, d4, bK, d5, d6, aj, d7, bL, d8, d9, ea, eb, ak, ec, ed, ee j
	var ef, bM, eg, eh, bN, ei, ej, al, ek, bO, el, bP, em, bQ, en, eo j
	var bR, bS, bT j
	_, _, _, _ = b8, c0, dl, du
	bU = m.G0
	c = bU - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l0
	switch l2 + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if cQ < l2 {
		goto i
	}
	s = *I(p.Add(a, u(l3)))
	base.MemoryCopy(m, s, l0, i(48))
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8))) = ea
	a8 = l0 + 56
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 8))) = eb
	ak = 0
	*J(p.Add(a, u(a8))) = ak
	*J(p.Add(a, v(u(l0))+48)) = ak
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4))) = cR
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4))) = cS
	a9 = l0 + 72
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4))) = cU
	cV = *I(p.Add(a, v(u(s))+48))
	*J(p.Add(a, v(u(l0))+64)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = ak
	*I(p.Add(a, v(u(l0))+48)) = cV
	cW = *I(p.Add(a, v(u(s))+64))
	*I(p.Add(a, v(u(l0))+64)) = cW
	ba = 80
	bb = s + ba
	bc = l0 + ba
	if bc == l1 {
		goto j
	}
	w = l0
	P = 1
	t = l0
	x = bb
k:
	G = w + 80
	X = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	am = X + 99
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 99, 1))))
	if cX != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, v(u(c))+88)) = 13417
	cY = *I(p.Add(a, u(X)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 300, 4)))
	ec = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+32)) = ec
	c0 = m.T0[cZ].(func(*base.Module, i, i, i, i) i)(m, X, c+32, 2, c+84)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto m
	}
	c5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(c5)
l:
	H = w + 128
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 1, 1))))
	if c6&1 != 0 {
		goto n
	}
	base.MemoryCopy(m, t, G, i(48))
	if G == t {
		goto o
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	if c7 == 0 {
		goto p
	}
	*I(p.Add(a, v(u(t))+56)) = 0
p:
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, v(u(t))+48)) = ee
	bg = w + 136
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 8))) = ef
	bM = 0
	*J(p.Add(a, u(bg))) = bM
	*J(p.Add(a, u(H))) = bM
	c8 = *I(p.Add(a, v(u(t))+48))
	*I(p.Add(a, u(H))) = c8
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if c9 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(t))+72)) = 0
q:
	an = w + 144
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, v(u(t))+64)) = eg
	bh = w + 152
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 8))) = eh
	bN = 0
	*J(p.Add(a, u(bh))) = bN
	*J(p.Add(a, u(an))) = bN
	da = *I(p.Add(a, v(u(t))+64))
	*I(p.Add(a, u(an))) = da
o:
	Y = P
	C = t + 80
	Z = x
r:
	if w+160 != l1 {
		w = G
		P = Y
		t = C
		x = Z
		goto k
	}
	base.MemoryCopy(m, C, w+160, i(48))
	if C != l1 {
		goto s
	}
	aA = C
	aB = Y
	aC = Z
t:
	if u(aC) <= u(s) {
		goto u
	}
	ae = 0
v:
	z = s + ae
	A = aA + ae
	bx = A + 80
	base.MemoryCopy(m, bx, z, i(48))
	if z == bx {
		goto w
	}
	aD = z + 48
	aE = A + 136
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dG == 0 {
		goto x
	}
	*I(p.Add(a, u(aE))) = 0
x:
	by = A + 128
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = dH
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(z+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+132)), 0, 4))) = dI
	bz = z + 56
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	*I(p.Add(a, u(aE))) = dJ
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(z+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+140)), 0, 4))) = dK
	bS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = bS
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = bS
	dL = *I(p.Add(a, u(by)))
	*I(p.Add(a, u(aD))) = dL
	aF = z + 64
	aG = A + 152
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if dM == 0 {
		goto y
	}
	*I(p.Add(a, u(aG))) = 0
y:
	bA = A + 144
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = dN
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(z+68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+148)), 0, 4))) = dO
	bB = z + 72
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	*I(p.Add(a, u(aG))) = dP
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(z+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+156)), 0, 4))) = dQ
	bT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8))) = bT
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = bT
	dR = *I(p.Add(a, u(bA)))
	*I(p.Add(a, u(aF))) = dR
w:
	bC = ae + 80
	if u(s+bC) < u(aC) {
		ae = bC
		goto v
	}
u:
	bD = aA + 80
	if aB == 0 {
		E = bD
		goto a
	}
	W = s + 56
	bE = aB
z:
	bF = W + 16
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	if dS == 0 {
		goto A
	}
	*I(p.Add(a, u(bF))) = 0
A:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if dT == 0 {
		goto B
	}
	*I(p.Add(a, u(W))) = 0
B:
	bG = bE + -1
	if bG != 0 {
		W = W + 80
		bE = bG
		goto z
	}
	E = bD
a:
	m.G0 = c + 96
	return E
h:
	aM = l0 + 80
	*I(p.Add(a, v(u(c))+68)) = aM
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	aN = O + 99
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 99, 1))))
	if b5 != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, v(u(c))+88)) = 13417
	b6 = *I(p.Add(a, u(O)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 300, 4)))
	dX = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+40)) = dX
	b8 = m.T0[b7].(func(*base.Module, i, i, i, i) i)(m, O, c+40, 2, c+84)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = 1
	*B(p.Add(a, v(u(O))+99)) = b(ca)
C:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 1, 1))))
	if cb&1 != 0 {
		goto D
	}
	cc = m.G0
	aO = cc - 48
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	base.MemoryCopy(m, aO, e, i(48))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	aP = *I(p.Add(a, v(u(e))+48))
	ag = 0
	*J(p.Add(a, v(u(e))+48)) = ag
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	aQ = *I(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(e))+64)) = ag
	aR = e + 56
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	cg = *I(p.Add(a, v(u(e))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = ag
	aS = e + 72
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = ag
	*I(p.Add(a, v(u(e))+48)) = aP
	*I(p.Add(a, v(u(e))+64)) = aQ
	base.MemoryCopy(m, e, l, i(48))
	if e == l {
		goto E
	}
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
	cj = *I(p.Add(a, v(u(l))+48))
	*I(p.Add(a, v(u(e))+48)) = cj
	ck = *I(p.Add(a, v(u(l))+52))
	*I(p.Add(a, v(u(e))+52)) = ck
	*J(p.Add(a, v(u(e))+56)) = dY
	bI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 8))) = bI
	*J(p.Add(a, base.MemoryEA(m, v(u(l+48)), 0, 8))) = bI
	cl = *I(p.Add(a, v(u(e))+72))
	if cl == 0 {
		goto F
	}
	*I(p.Add(a, v(u(e))+72)) = 0
F:
	dZ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8)))
	*J(p.Add(a, v(u(e))+64)) = dZ
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 8)))
	*J(p.Add(a, v(u(e))+72)) = d0
E:
	base.MemoryCopy(m, l, aO, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = ci
	*I(p.Add(a, v(u(l))+72)) = ch
	*I(p.Add(a, v(u(l))+68)) = ce
	*I(p.Add(a, v(u(l))+64)) = aQ
	*I(p.Add(a, v(u(l))+60)) = cg
	*I(p.Add(a, v(u(l))+56)) = cf
	*I(p.Add(a, v(u(l))+52)) = cd
	*I(p.Add(a, v(u(l))+48)) = aP
	cm = m.G0
	aT = cm - 48
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	base.MemoryCopy(m, aT, f, i(48))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	aU = *I(p.Add(a, v(u(f))+48))
	ah = 0
	*J(p.Add(a, v(u(f))+48)) = ah
	co = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	aV = *I(p.Add(a, v(u(f))+64))
	*J(p.Add(a, v(u(f))+64)) = ah
	aW = f + 56
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cq = *I(p.Add(a, v(u(f))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = ah
	aX = f + 72
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = ah
	*I(p.Add(a, v(u(f))+48)) = aU
	*I(p.Add(a, v(u(f))+64)) = aV
	base.MemoryCopy(m, f, n, i(48))
	if f == n {
		goto G
	}
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	ct = *I(p.Add(a, v(u(n))+48))
	*I(p.Add(a, v(u(f))+48)) = ct
	cu = *I(p.Add(a, v(u(n))+52))
	*I(p.Add(a, v(u(f))+52)) = cu
	*J(p.Add(a, v(u(f))+56)) = d1
	bJ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+56)), 0, 8))) = bJ
	*J(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 8))) = bJ
	cv = *I(p.Add(a, v(u(f))+72))
	if cv == 0 {
		goto H
	}
	*I(p.Add(a, v(u(f))+72)) = 0
H:
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*J(p.Add(a, v(u(f))+64)) = d2
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 8)))
	*J(p.Add(a, v(u(f))+72)) = d3
G:
	base.MemoryCopy(m, n, aT, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4))) = cs
	*I(p.Add(a, v(u(n))+72)) = cr
	*I(p.Add(a, v(u(n))+68)) = co
	*I(p.Add(a, v(u(n))+64)) = aV
	*I(p.Add(a, v(u(n))+60)) = cq
	*I(p.Add(a, v(u(n))+56)) = cp
	*I(p.Add(a, v(u(n))+52)) = cn
	*I(p.Add(a, v(u(n))+48)) = aU
	E = l1
	goto a
g:
	bV = m.G0
	aH = bV - 48
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	base.MemoryCopy(m, aH, d, i(48))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	aI = *I(p.Add(a, v(u(d))+48))
	af = 0
	*J(p.Add(a, v(u(d))+48)) = af
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	aJ = *I(p.Add(a, v(u(d))+64))
	*J(p.Add(a, v(u(d))+64)) = af
	aK = d + 56
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bZ = *I(p.Add(a, v(u(d))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = af
	aL = d + 72
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = af
	*I(p.Add(a, v(u(d))+48)) = aI
	*I(p.Add(a, v(u(d))+64)) = aJ
	base.MemoryCopy(m, d, k, i(48))
	if d == k {
		goto I
	}
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	b2 = *I(p.Add(a, v(u(k))+48))
	*I(p.Add(a, v(u(d))+48)) = b2
	b3 = *I(p.Add(a, v(u(k))+52))
	*I(p.Add(a, v(u(d))+52)) = b3
	*J(p.Add(a, v(u(d))+56)) = dU
	bH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k+56)), 0, 8))) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 8))) = bH
	b4 = *I(p.Add(a, v(u(d))+72))
	if b4 == 0 {
		goto J
	}
	*I(p.Add(a, v(u(d))+72)) = 0
J:
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8)))
	*J(p.Add(a, v(u(d))+64)) = dV
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 8)))
	*J(p.Add(a, v(u(d))+72)) = dW
I:
	base.MemoryCopy(m, k, aH, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4))) = b1
	*I(p.Add(a, v(u(k))+72)) = b0
	*I(p.Add(a, v(u(k))+68)) = bX
	*I(p.Add(a, v(u(k))+64)) = aJ
	*I(p.Add(a, v(u(k))+60)) = bZ
	*I(p.Add(a, v(u(k))+56)) = bY
	*I(p.Add(a, v(u(k))+52)) = bW
	*I(p.Add(a, v(u(k))+48)) = aI
	E = l1
	goto a
b:
	return 0
D:
	cw = m.G0
	aY = cw - 48
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	base.MemoryCopy(m, aY, g, i(48))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	aZ = *I(p.Add(a, v(u(g))+48))
	ai = 0
	*J(p.Add(a, v(u(g))+48)) = ai
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	a0 = *I(p.Add(a, v(u(g))+64))
	*J(p.Add(a, v(u(g))+64)) = ai
	a1 = g + 56
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cA = *I(p.Add(a, v(u(g))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = ai
	a2 = g + 72
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = ai
	*I(p.Add(a, v(u(g))+48)) = aZ
	*I(p.Add(a, v(u(g))+64)) = a0
	base.MemoryCopy(m, g, o, i(48))
	if g == o {
		goto K
	}
	d4 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8)))
	cD = *I(p.Add(a, v(u(o))+48))
	*I(p.Add(a, v(u(g))+48)) = cD
	cE = *I(p.Add(a, v(u(o))+52))
	*I(p.Add(a, v(u(g))+52)) = cE
	*J(p.Add(a, v(u(g))+56)) = d4
	bK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o+56)), 0, 8))) = bK
	*J(p.Add(a, base.MemoryEA(m, v(u(o+48)), 0, 8))) = bK
	cF = *I(p.Add(a, v(u(g))+72))
	if cF == 0 {
		goto L
	}
	*I(p.Add(a, v(u(g))+72)) = 0
L:
	d5 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 8)))
	*J(p.Add(a, v(u(g))+64)) = d5
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 8)))
	*J(p.Add(a, v(u(g))+72)) = d6
K:
	base.MemoryCopy(m, o, aY, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4))) = cC
	*I(p.Add(a, v(u(o))+72)) = cB
	*I(p.Add(a, v(u(o))+68)) = cy
	*I(p.Add(a, v(u(o))+64)) = a0
	*I(p.Add(a, v(u(o))+60)) = cA
	*I(p.Add(a, v(u(o))+56)) = cz
	*I(p.Add(a, v(u(o))+52)) = cx
	*I(p.Add(a, v(u(o))+48)) = aZ
	cG = m.G0
	a3 = cG - 48
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	base.MemoryCopy(m, a3, h, i(48))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	a4 = *I(p.Add(a, v(u(h))+48))
	aj = 0
	*J(p.Add(a, v(u(h))+48)) = aj
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	a5 = *I(p.Add(a, v(u(h))+64))
	*J(p.Add(a, v(u(h))+64)) = aj
	a6 = h + 56
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	cK = *I(p.Add(a, v(u(h))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8))) = aj
	a7 = h + 72
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = aj
	*I(p.Add(a, v(u(h))+48)) = a4
	*I(p.Add(a, v(u(h))+64)) = a5
	base.MemoryCopy(m, h, q, i(48))
	if h == q {
		goto M
	}
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 8)))
	cN = *I(p.Add(a, v(u(q))+48))
	*I(p.Add(a, v(u(h))+48)) = cN
	cO = *I(p.Add(a, v(u(q))+52))
	*I(p.Add(a, v(u(h))+52)) = cO
	*J(p.Add(a, v(u(h))+56)) = d7
	bL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q+56)), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(q+48)), 0, 8))) = bL
	cP = *I(p.Add(a, v(u(h))+72))
	if cP == 0 {
		goto N
	}
	*I(p.Add(a, v(u(h))+72)) = 0
N:
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, v(u(h))+64)) = d8
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 8)))
	*J(p.Add(a, v(u(h))+72)) = d9
M:
	base.MemoryCopy(m, q, a3, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4))) = cM
	*I(p.Add(a, v(u(q))+72)) = cL
	*I(p.Add(a, v(u(q))+68)) = cI
	*I(p.Add(a, v(u(q))+64)) = a5
	*I(p.Add(a, v(u(q))+60)) = cK
	*I(p.Add(a, v(u(q))+56)) = cJ
	*I(p.Add(a, v(u(q))+52)) = cH
	*I(p.Add(a, v(u(q))+48)) = a4
	E = aM
	goto a
c:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4))) = dB
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4))) = dC
	em = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 8))) = em
	bQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V+8)), 0, 8))) = bQ
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bQ
	dD = *I(p.Add(a, v(u(y))+48))
	*I(p.Add(a, u(V))) = dD
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if dE == 0 {
		goto O
	}
	*I(p.Add(a, v(u(y))+72)) = 0
O:
	en = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 8)))
	*J(p.Add(a, v(u(y))+64)) = en
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 8))) = eo
	bR = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D+152)), 0, 8))) = bR
	*J(p.Add(a, base.MemoryEA(m, v(u(D+144)), 0, 8))) = bR
	dF = *I(p.Add(a, v(u(y))+64))
	*I(p.Add(a, v(u(D))+144)) = dF
	aA = y
	aB = bv
	aC = bw
	goto t
j:
	base.MemoryCopy(m, l0, bc, i(48))
	y = l0
	bv = 1
	bw = bb
	V = l0 + 128
	D = l0
	goto c
i:
	ap = base.I32_div_s(l2, i(2))
	bk = ap * 80
	F = l0 + bk
	aa = bk + -80
	aq = ap
P:
	bl = l0 + aa
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	bm = R + 99
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 99, 1))))
	if di != 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, v(u(c))+88)) = 13417
	dj = *I(p.Add(a, u(R)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 300, 4)))
	ek = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+24)) = ek
	dl = m.T0[dk].(func(*base.Module, i, i, i, i) i)(m, R, c+24, 2, c+84)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	dn = 1
	*B(p.Add(a, v(u(R))+99)) = b(dn)
Q:
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 1, 1))))
	if do&1 == 0 {
		goto R
	}
	if aa == 0 {
		S = l0
		goto d
	}
	aa = aa + -80
	aq = aq + -1
	goto P
m:
	c2 = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if P == 0 {
		goto S
	}
	bd = P
	Q = s + 56
T:
	be = Q + 16
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if c3 == 0 {
		goto U
	}
	*I(p.Add(a, u(be))) = 0
U:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if c4 == 0 {
		goto V
	}
	*I(p.Add(a, u(Q))) = 0
V:
	bf = bd + -1
	if bf != 0 {
		bd = bf
		Q = Q + 80
		goto T
	}
S:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto b
n:
	base.MemoryCopy(m, x, G, i(48))
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8))) = ei
	bi = w + 136
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 8))) = ej
	al = 0
	*J(p.Add(a, u(bi))) = al
	*J(p.Add(a, u(H))) = al
	ao = w + 144
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4))) = db
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(w+148)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 68, 4))) = dc
	bj = w + 152
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4))) = dd
	de = *I(p.Add(a, base.MemoryEA(m, v(u(w+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 76, 4))) = de
	df = *I(p.Add(a, v(u(x))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = al
	*I(p.Add(a, u(H))) = df
	dg = *I(p.Add(a, v(u(x))+64))
	*I(p.Add(a, u(ao))) = dg
	Y = P + 1
	C = t
	Z = x + 80
	goto r
s:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	if dh == 0 {
		goto W
	}
	*I(p.Add(a, v(u(C))+56)) = 0
W:
	y = C
	bv = Y
	bw = Z
	V = w + 208
	D = G
	goto c
d:
	ab = F
	ar = l2 - ap
X:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bn = T + 99
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 99, 1))))
	if dr != 0 {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = bn
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, v(u(c))+88)) = 13417
	ds = *I(p.Add(a, u(T)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 300, 4)))
	el = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+8)) = el
	du = m.T0[dt].(func(*base.Module, i, i, i, i) i)(m, T, c+8, 2, c+84)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	dw = 1
	*B(p.Add(a, v(u(T))+99)) = b(dw)
Y:
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 1, 1))))
	if dx&1 != 0 {
		goto Z
	}
	bo = ab + 80
	if bo == l1 {
		K = l1 + 80
		goto e
	}
	ab = bo
	ar = ar + -1
	goto X
R:
	bO = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(c))+56)) = bO
	*J(p.Add(a, v(u(c))+16)) = bO
	dp = Fn25942(m, l0, bl, aq, c+16)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	S = dp
	goto d
e:
	if S != F {
		goto aa
	}
	E = K
	goto a
Z:
	bP = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(c))+48)) = bP
	*J(p.Add(a, u(c))) = bP
	dy = Fn25942(m, ab, l1, ar, c)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	K = dy
	goto e
aa:
	if F == K {
		E = S
		goto a
	}
	dA = m.G0
	r = dA - 16
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = S
	*I(p.Add(a, v(u(r))+8)) = F
	Fn25963(m, r+12, r+8)
	a = m.M
	bp = 80
	as = F + bp
	*I(p.Add(a, v(u(r))+8)) = as
	at = S + bp
	*I(p.Add(a, v(u(r))+12)) = at
	if as != K {
		goto ab
	}
	U = F
	ac = at
ac:
	if ac == U {
		goto f
	}
	*I(p.Add(a, v(u(r))+8)) = U
	L = U
	br = U
	bs = ac
ad:
	bt = br
	N = bs + 80
ae:
	Fn25963(m, r+12, r+8)
	a = m.M
	*I(p.Add(a, v(u(r))+12)) = N
	ad = bt + 80
	*I(p.Add(a, v(u(r))+8)) = ad
	if ad != K {
		goto af
	}
	if N == L {
		goto f
	}
	*I(p.Add(a, v(u(r))+8)) = L
	bt = L
	N = N + 80
	goto ae
ag:
	E = ac
	goto a
ab:
	au = at
	av = F
	aw = as
ah:
	Fn25963(m, r+12, r+8)
	a = m.M
	bq = 80
	ax = aw + bq
	*I(p.Add(a, v(u(r))+8)) = ax
	ay = au + bq
	*I(p.Add(a, v(u(r))+12)) = ay
	if au == av {
		goto ai
	}
	az = av
aj:
	if ax != K {
		au = ay
		av = az
		aw = ax
		goto ah
	}
	U = az
	ac = ay
	goto ac
ai:
	az = aw
	goto aj
f:
	m.G0 = r + 16
	goto ag
af:
	if N == L {
		goto ak
	}
	bu = L
al:
	L = bu
	br = ad
	bs = N
	goto ad
ak:
	bu = ad
	goto al
}
func Fn26961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, e, D, aN, G, af, aO, aP, K, aQ, aR, aS, E, aT, aU, aV i
	var ag, ah, l, aW, g, aX, aY, ai, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, f, bh, bi, aj, S, bj i
	var bk, T, bl, ak, bm, al, bn, am, an, bo, ao, F, bp, bq, br, ap i
	var bs, n, aq, U, bt, c, bu, bv, ar, V, bw, bx, W, by, as, bz i
	var bA, bB, at, bC, bD, au, bE, bF, C, bG, bH, w, bI, av, aw, bJ i
	var ax, bK, bL, bM, o, bN, ay, X, N, bO, z, bP, bQ, x, bR, az i
	var aA, aB, s, bS, O, L, bT, bU, bV, bW, aC, bX, y, q, bY, bZ i
	var t, b0, b1, b2, b3, b4, b5, b6, r, b7, aD, Y, aE, b8, A, b9 i
	var ca, cb, aF, P, cc, cd, ce, cf, cg, ch, ci, cj, aG, ck, cl, d i
	var cm, cn, Z, co, cp, Q, aH, cq, cr, aI, cs, aa, ct, cu, R, aJ j
	var cv, cw, cx, cy, ab, cz, cA, ac, cB, cC, cD, cE, cF, cG, cH, cI j
	var aK, aL, cJ, cK, ad, cL, cM, ae, cN, cO, cP, cQ, cR j
	_, _, _, _ = bz, b4, ci, ck
	aM = m.G0
	e = aM - 96
	m.G0 = e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	G = *I(p.Add(a, v(u(D))+4))
	af = aN - G
	if l2 == 0 {
		goto e
	}
	if u(af) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(D))+4)) = G + 8
	K = G
g:
	if K == 0 {
		goto c
	}
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 1))) = b(aQ)
	*I(p.Add(a, u(K))) = 875704369
	ag = 4
	ah = K
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4))) = ag
	*I(p.Add(a, v(u(e))+88)) = ah
	l = 1
	aW = *I(p.Add(a, v(u(l1))+12))
	g = Fn13828(m, 52, aW, 9685386)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		d = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9941168
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 8))) = cn
	*I(p.Add(a, u(g))) = 10228244
	*I(p.Add(a, u(g))) = 10228216
	aY = m.G1
	ai = aY + 380
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 8))) = Z
	a1 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 2))) = h(a1)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = a0
	a2 = Fn26962(m, l0, l1, g, 10817744, 10817752)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		d = l
		goto b
	}
	a4 = Fn26962(m, l0, l1, g, 10817760, 10817768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		d = l
		goto b
	}
	a6 = Fn26962(m, l0, l1, g, 10817776, 10817784)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		d = l
		goto b
	}
	a8 = Fn26962(m, l0, l1, g, 10817792, 10817800)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		d = l
		goto b
	}
	ba = Fn26962(m, l0, l1, g, 10817808, 10817816)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		d = l
		goto b
	}
	bc = Fn26962(m, l0, l1, g, 10817824, 10817832)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		d = l
		goto b
	}
	be = Fn26962(m, l0, l1, g, 10817840, 10817848)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		d = l
		goto b
	}
	bg = *I(p.Add(a, v(u(l1))+12))
	f = Fn9693(m, 128, bg, 9685386)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if f == 0 {
		d = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9941168
	co = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = co
	bi = 12
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+bi)), 0, 8))) = cp
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4))) = 4
	aj = 15060140
	*I(p.Add(a, v(u(f))+44)) = aj
	S = 0
	*B(p.Add(a, v(u(f))+40)) = b(S)
	*I(p.Add(a, v(u(f))+36)) = S
	*I(p.Add(a, v(u(f))+32)) = aj
	*I(p.Add(a, v(u(f))+28)) = S
	Q = 0
	*J(p.Add(a, v(u(f))+20)) = Q
	*I(p.Add(a, u(f))) = 9948048
	bj = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(bj)
	bk = 256
	*H(p.Add(a, v(u(f))+96)) = h(bk)
	*J(p.Add(a, v(u(f))+88)) = 4294967295
	*J(p.Add(a, v(u(f))+80)) = Q
	T = 1
	*B(p.Add(a, v(u(f))+76)) = b(T)
	*J(p.Add(a, v(u(f))+68)) = Q
	*B(p.Add(a, v(u(f))+64)) = b(T)
	*J(p.Add(a, v(u(f))+56)) = Q
	bl = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bl&4096 != 0 {
		goto i
	}
	ak = 3
j:
	*I(p.Add(a, v(u(f))+52)) = ak
	aH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 99, 8))) = aH
	cq = *J(p.Add(a, base.MemoryEA(m, 0, 10817856, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = cq
	*I(p.Add(a, u(f))) = 10245848
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = cr
	bm = *I(p.Add(a, v(u(l1))+12))
	al = Fn9693(m, 128, bm, 9685386)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if al == 0 {
		d = l
		goto b
	}
	am = e + 88
	an = 0
	bo = m.G0
	ao = 16
	F = bo - ao
	m.G0 = F
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = an
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, v(u(F))+4)) = aI
	cs = Fn65659(m, base.I32_wrap_i64(aI), an, F+12)
	a = m.M
	bp = *I(p.Add(a, v(u(am))+4))
	bq = Fn19720(m, al, l0, F+4, cs, bp)
	a = m.M
	m.G0 = F + ao
	br = *I(p.Add(a, v(u(l1))+12))
	ap = Fn9693(m, 184, br, 9685386)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if ap == 0 {
		d = l
		goto b
	}
	n = Fn12992(m, ap, l0)
	a = m.M
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 8))) = aa
	aq = 1
	*I(p.Add(a, v(u(n))+136)) = aq
	*B(p.Add(a, v(u(n))+132)) = b(aq)
	*I(p.Add(a, v(u(n))+128)) = 2
	U = 0
	*I(p.Add(a, v(u(n))+112)) = U
	*I(p.Add(a, v(u(n))+124)) = bq
	*I(p.Add(a, v(u(n))+120)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 176, 1))) = b(U)
	*I(p.Add(a, v(u(n))+172)) = U
	*I(p.Add(a, v(u(n))+168)) = 15060140
	*J(p.Add(a, v(u(n))+160)) = aa
	*I(p.Add(a, u(n))) = 10058576
	*I(p.Add(a, v(u(n))+116)) = n + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 8))) = aa
	bt = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 132, bt, 9685386)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if c == 0 {
		d = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	ct = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ct
	bv = 12
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bv)), 0, 8))) = cu
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	ar = 15060140
	*I(p.Add(a, v(u(c))+44)) = ar
	V = 0
	*B(p.Add(a, v(u(c))+40)) = b(V)
	*I(p.Add(a, v(u(c))+36)) = V
	*I(p.Add(a, v(u(c))+32)) = ar
	*I(p.Add(a, v(u(c))+28)) = V
	R = 0
	*J(p.Add(a, v(u(c))+20)) = R
	*I(p.Add(a, u(c))) = 9948048
	bw = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bw)
	bx = 256
	*H(p.Add(a, v(u(c))+96)) = h(bx)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = R
	W = 1
	*B(p.Add(a, v(u(c))+76)) = b(W)
	*J(p.Add(a, v(u(c))+68)) = R
	*B(p.Add(a, v(u(c))+64)) = b(W)
	*J(p.Add(a, v(u(c))+56)) = R
	by = *I(p.Add(a, k[16]))
	if by&4096 != 0 {
		goto k
	}
	as = 3
l:
	*I(p.Add(a, v(u(c))+52)) = as
	aJ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = n
	*I(p.Add(a, u(c))) = 10261836
	cv = *J(p.Add(a, u(l0)))
	cw = *J(p.Add(a, base.MemoryEA(m, 0, 10817864, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = cw
	*J(p.Add(a, v(u(c))+116)) = cv
	*I(p.Add(a, v(u(e))+8)) = c
	bz = Fn12335(m, g+20, e+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, v(u(l1))+12))
	at = Fn52155(m, bB, 542566, 18)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if at == 0 {
		d = l
		goto b
	}
	bD = *I(p.Add(a, v(u(l1))+12))
	au = Fn52155(m, bD, 62605, 11)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if au == 0 {
		d = l
		goto b
	}
	bF = *I(p.Add(a, v(u(l1))+12))
	C = Fn9898(m, 24, bF, 9685386)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if C == 0 {
		d = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = 11
	*I(p.Add(a, v(u(C))+8)) = au
	*I(p.Add(a, v(u(C))+4)) = 18
	*I(p.Add(a, u(C))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = 0
	bH = *I(p.Add(a, v(u(l1))+12))
	w = Fn13828(m, 44, bH, 9685386)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if w == 0 {
		d = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9941168
	cx = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 8))) = cx
	av = 8
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(l0+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 8))) = cy
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4))) = aw
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 8))) = ab
	*I(p.Add(a, v(u(w))+24)) = C
	*I(p.Add(a, u(w))) = 10228300
	*J(p.Add(a, base.MemoryEA(m, v(u(w+36)), 0, 8))) = ab
	*I(p.Add(a, v(u(e))+84)) = aw
	*J(p.Add(a, v(u(e))+76)) = ab
	bJ = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(e))+72)) = bJ
	*I(p.Add(a, v(u(e))+8)) = w
	ax = 1
	bK = Fn24365(m, e+72, e+av)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		d = ax
		goto b
	}
	bM = *I(p.Add(a, v(u(l1))+12))
	o = Fn13828(m, 80, bM, 9685386)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if o == 0 {
		d = ax
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9941168
	ay = l0 + 8
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 8))) = cz
	cA = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8))) = cA
	*I(p.Add(a, u(o))) = 10229060
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 60, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(o+68)), 0, 8))) = ac
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o+76)), 0, 4))) = X
	cB = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, v(u(o))+44)) = cB
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+52)), 0, 8))) = cC
	N = 1
	*B(p.Add(a, v(u(o))+40)) = b(N)
	*I(p.Add(a, v(u(o))+36)) = X
	*I(p.Add(a, v(u(o))+32)) = g
	*J(p.Add(a, v(u(o))+24)) = ac
	*I(p.Add(a, v(u(o))+20)) = X
	bO = *I(p.Add(a, v(u(l1))+12))
	z = Fn13828(m, 36, bO, 9685386)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if z == 0 {
		d = N
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9941168
	cD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 8))) = cD
	cE = *J(p.Add(a, u(ay)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+12)), 0, 8))) = cE
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4))) = 0
	*J(p.Add(a, v(u(z))+24)) = 0
	*I(p.Add(a, v(u(z))+20)) = o
	*I(p.Add(a, u(z))) = 10229116
	bQ = *I(p.Add(a, v(u(l1))+12))
	x = Fn13828(m, 32, bQ, 9685386)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if x == 0 {
		d = N
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9941168
	cF = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 8))) = cF
	az = l0 + 8
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 8))) = cG
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 1))) = b(aA)
	*I(p.Add(a, v(u(x))+24)) = aA
	*I(p.Add(a, v(u(x))+20)) = z
	*I(p.Add(a, u(x))) = 10229172
	aB = *I(p.Add(a, v(u(l1))+12))
	s = Fn13828(m, 52, aB, 9685386)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if s == 0 {
		d = N
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9941168
	cH = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 8))) = cH
	cI = *J(p.Add(a, u(az)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 8))) = cI
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4))) = O
	aK = 0
	*J(p.Add(a, v(u(s))+40)) = aK
	*I(p.Add(a, v(u(s))+36)) = aB
	*I(p.Add(a, v(u(s))+32)) = 62605
	*I(p.Add(a, v(u(s))+28)) = x
	*B(p.Add(a, v(u(s))+24)) = b(O)
	*I(p.Add(a, u(s))) = 10214544
	L = 1
	*B(p.Add(a, v(u(x))+28)) = b(L)
	*I(p.Add(a, v(u(e))+68)) = O
	*J(p.Add(a, v(u(e))+60)) = aK
	bT = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(e))+56)) = bT
	*I(p.Add(a, v(u(e))+8)) = s
	bU = Fn24365(m, e+56, e+8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		d = L
		goto b
	}
	bW = *I(p.Add(a, v(u(l1))+12))
	aC = Fn9693(m, 212, bW, 9685386)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aC == 0 {
		d = L
		goto b
	}
	y = 0
	q = Fn13127(m, aC, l0, y, y, 1410103)
	a = m.M
	aL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 152, 8))) = aL
	*I(p.Add(a, u(q))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 208, 2))) = h(y)
	*I(p.Add(a, v(u(q))+204)) = y
	*B(p.Add(a, v(u(q))+200)) = b(y)
	*I(p.Add(a, v(u(q))+196)) = y
	bY = 65535
	*H(p.Add(a, v(u(q))+192)) = h(bY)
	*I(p.Add(a, v(u(q))+188)) = y
	*B(p.Add(a, v(u(q))+184)) = b(y)
	*I(p.Add(a, v(u(q))+180)) = y
	*J(p.Add(a, v(u(q))+172)) = -1
	*I(p.Add(a, v(u(q))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(q+160)), 0, 8))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(q+168)), 0, 4))) = y
	*I(p.Add(a, u(q))) = 9928172
	bZ = *I(p.Add(a, v(u(l1))+12))
	t = Fn13828(m, 52, bZ, 9685386)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if t == 0 {
		d = L
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9941168
	cJ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 8))) = cJ
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = cK
	*I(p.Add(a, u(t))) = 10228244
	*I(p.Add(a, u(t))) = 10228216
	b1 = *I(p.Add(a, u(ai)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(t+36)), 0, 8))) = ad
	b3 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(t+44)), 0, 2))) = h(b3)
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4))) = b2
	*I(p.Add(a, v(u(e))+8)) = q
	b4 = Fn12335(m, t+20, e+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, v(u(l1))+12))
	r = Fn13828(m, 80, b6, 9685386)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if r == 0 {
		d = L
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9941168
	aD = l0 + 8
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 8))) = cL
	cM = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 8))) = cM
	*I(p.Add(a, u(r))) = 10229060
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(r+68)), 0, 8))) = ae
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r+76)), 0, 4))) = Y
	cN = *J(p.Add(a, v(u(e))+56))
	*J(p.Add(a, v(u(r))+44)) = cN
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+52)), 0, 8))) = cO
	aE = 1
	*B(p.Add(a, v(u(r))+40)) = b(aE)
	*I(p.Add(a, v(u(r))+36)) = Y
	*I(p.Add(a, v(u(r))+32)) = t
	*J(p.Add(a, v(u(r))+24)) = ae
	*I(p.Add(a, v(u(r))+20)) = Y
	b8 = *I(p.Add(a, v(u(l1))+12))
	A = Fn13828(m, 36, b8, 9685386)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if A == 0 {
		d = aE
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 9941168
	cP = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 8))) = cP
	cQ = *J(p.Add(a, u(aD)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+12)), 0, 8))) = cQ
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4))) = 0
	*J(p.Add(a, v(u(A))+24)) = 0
	*I(p.Add(a, v(u(A))+20)) = r
	*I(p.Add(a, u(A))) = 10229116
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 76, 4)))
	aF = 0
	P = Fn20689(m, e+8, l1, cb, aF, aF)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn10178(m, A, P)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	if cd != 0 {
		aG = 1
		goto m
	}
	cf = Fn20694(m, P)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto d
	}
	aG = cf
m:
	ck = Fn20728(m, P)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = aG
b:
	m.G0 = e + 96
	return d
c:
	d = 1
	goto b
e:
	if u(af) < 8 {
		goto n
	}
	*I(p.Add(a, v(u(D))+4)) = G + 8
	E = G
o:
	if E == 0 {
		goto c
	}
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))) = b(aT)
	aU = i(*B(p.Add(a, base.MemoryEA(m, 0, 1081165, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E+2)), 0, 1))) = b(aU)
	aV = i(*H(p.Add(a, k[15])))
	*H(p.Add(a, u(E))) = h(aV)
	ag = 3
	ah = E
	goto h
f:
	aO = Fn52150(m, D, 8)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		K = aO
		goto g
	}
a:
	return 0
n:
	aR = Fn52150(m, D, 8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = aR
	goto o
i:
	ak = T
	goto j
k:
	as = W
	goto l
d:
	ch = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ci = Fn20728(m, P)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn27077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32) int32 {
	a := m.M
	var aC, c, n, aD, f, aE, aF, aG, aH, aI, aJ, s, aK, w, aL, aM i
	var aN, aO, R, x, aP, aQ, aR, aS, aT, aU, y, aV, o, aW, q, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, g, T i
	var z, k, t, U, V, W, bc, bd, be, bf, A, C, bg, bh, X, bi i
	var bj, D, bk, bl, bm, bn, bo, bp, bq, br, bs, Y, Z, bt, aa, E i
	var ab, bu, bv, ac, ad, bw, ae, F, af, ag, ah, ai, aj, bx, ak, G i
	var al, K, by, bz, am, bA, bB, bC, L, bD, bE, bF, bG, bH, bI, bJ i
	var bK, bL, bM, bN, an, ao, bO, bP, e, bQ, bR, bS, bT, bU, bV, ap i
	var aq, bW, ar, N, as, at, au, av, aw, bX, ax, O, ay, l, bY, bZ i
	var P, az, b0, b1, b2, Q i
	var b3, b4, b5, d, aA, aB, r, b6, b7 j
	_, _, _, _, _, _, _, _ = ba, bi, bq, bu, bJ, bO, bR, bY
	aC = m.G0
	c = aC - 2496
	m.G0 = c
	n = Fn11138(m, c+600, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	f = Fn46357(m, l0, l2, n, l5, l6, l8, l7, l9, l11, l10, l12, l13)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	aI = i(*S(p.Add(a, base.MemoryEA32(m, u(n), 11, 12))))
	if -1 < aI {
		goto l
	}
	aJ = *I(p.Add(a, u(n)))
	Fn9058(m, aJ)
	a = m.M
l:
	if f != 0 {
		goto m
	}
	Q = 1
f:
	m.G0 = c + 2496
	return Q
k:
	aF = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA32(m, u(n), 11, 12))))
	if -1 < aG {
		goto n
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
n:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
b:
	return 0
m:
	s = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1028, 1032)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2448, 2452))) = s
	base.MemoryFill(m, c+2452, i(0), i(40))
	aK = *I(p.Add(a, base.MemoryEA32(m, u(s), 184, 188)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2492, 2496))) = aK
	*I(p.Add(a, v(u(s))+184)) = c + 2448
	*I(p.Add(a, v(u(c))+2444)) = 0
	if l15 == 0 {
		goto o
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(l18), 0, 4)))
	*I(p.Add(a, u(l18))) = f
	if w == 0 {
		R = f
		goto p
	}
	aL = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA32(m, u(aL), 8, 12)))
	m.T0[aM].(func(*base.Module, i))(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *I(p.Add(a, u(l18)))
	R = aO
p:
	*I(p.Add(a, v(u(c))+2444)) = R
	g = 0
q:
	if l14 == 0 {
		goto r
	}
	if l16 == 0 {
		goto e
	}
	T = 0
	*B(p.Add(a, v(u(c))+700)) = b(T)
	*I(p.Add(a, v(u(c))+696)) = T
	*J(p.Add(a, v(u(c))+688)) = 0
	base.MemoryFill(m, c+600, i(0), i(84))
	base.MemoryFill(m, c+704, i(0), i(84))
	z = 0
	*I(p.Add(a, v(u(c))+2324)) = z
	*H(p.Add(a, v(u(c))+804)) = h(z)
	*I(p.Add(a, v(u(c))+800)) = z
	*J(p.Add(a, v(u(c))+792)) = -1
	base.MemoryFill(m, c+808, i(0), i(1514))
	k = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c+2352), 0, 1))) = b(k)
	d = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+2372), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA32(m, u(c+2380), 0, 1))) = b(k)
	*J(p.Add(a, base.MemoryEA32(m, u(c+2392), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA32(m, u(c+2397), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA32(m, u(c+2416), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA32(m, u(c+2424), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA32(m, u(c+2432), 0, 1))) = b(k)
	*J(p.Add(a, v(u(c))+2344)) = d
	aA = 2199023256064
	*J(p.Add(a, v(u(c))+2336)) = aA
	t = 18399584
	*I(p.Add(a, v(u(c))+2332)) = t
	*I(p.Add(a, v(u(c))+2328)) = t
	*I(p.Add(a, v(u(c))+2360)) = k
	*J(p.Add(a, v(u(c))+2364)) = d
	U = 4192
	*I(p.Add(a, v(u(c))+2356)) = U
	*J(p.Add(a, v(u(c))+2384)) = d
	*J(p.Add(a, v(u(c))+2408)) = d
	*B(p.Add(a, base.MemoryEA32(m, u(c+44), 0, 1))) = b(k)
	*J(p.Add(a, base.MemoryEA32(m, u(c+64), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA32(m, u(c+72), 0, 8))) = d
	*J(p.Add(a, v(u(c))+36)) = d
	*J(p.Add(a, v(u(c))+28)) = aA
	*I(p.Add(a, v(u(c))+24)) = t
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+16)) = k
	*J(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+52)) = k
	*J(p.Add(a, v(u(c))+56)) = d
	*I(p.Add(a, v(u(c))+48)) = U
	base.MemoryFill(m, c+104, i(0), i(69))
	base.MemoryFill(m, c+176, i(0), i(68))
	aB = *J(p.Add(a, base.MemoryEA32(m, 0, 10818840, 10818848)))
	*J(p.Add(a, v(u(c))+252)) = aB
	*J(p.Add(a, v(u(c))+244)) = aB
	base.MemoryFill(m, c+264, i(0), i(137))
	base.MemoryFill(m, c+404, i(0), i(65))
	V = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c+488), 0, 1))) = b(V)
	r = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+480), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA32(m, u(c+504), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA32(m, u(c+512), 0, 8))) = r
	*B(p.Add(a, base.MemoryEA32(m, u(c+520), 0, 1))) = b(V)
	*J(p.Add(a, v(u(c))+472)) = r
	*J(p.Add(a, v(u(c))+496)) = r
	base.MemoryFill(m, c+524, i(0), i(69))
	W = 0
	Fn28087(m, l0, c+8, l3, W, l4, l1, W)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = *I(p.Add(a, v(u(c))+2444))
	be = Fn16350(m, l0, c+8, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	if be != 0 {
		D = 1
		goto g
	}
	A = 1
	C = 0
	bg = Fn28098(m, l0, c+8, 9359917, C, A, C, c+600, A, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	if bg != 0 {
		D = A
		goto g
	}
	X = 0
	bi = Fn28100(m, c+600, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	D = X
g:
	Fn28089(m, c+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	bl = *I(p.Add(a, base.MemoryEA32(m, u(l5), 144, 148)))
	bm = i(*B(p.Add(a, base.MemoryEA32(m, u(bl), 193, 194))))
	if bm&16 != 0 {
		goto t
	}
	bn = *I(p.Add(a, v(u(c))+2444))
	bo = Fn46360(m, l0, l3, l4, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	bq = Fn27026(m, l0, bo)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
t:
	ap = *I(p.Add(a, v(u(c))+16))
	if ap == 0 {
		goto u
	}
	aq = 0
	*I(p.Add(a, v(u(c))+16)) = aq
	bW = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+28)) = bW
	*I(p.Add(a, v(u(c))+40)) = aq
	ar = 18399584
	*I(p.Add(a, v(u(c))+24)) = ar
	*I(p.Add(a, v(u(c))+20)) = ar
	N = ap
v:
	as = *I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4)))
	Fn9058(m, N)
	a = m.M
	if as != 0 {
		N = as
		goto v
	}
u:
	at = *I(p.Add(a, v(u(c))+2384))
	au = 0
	*I(p.Add(a, v(u(c))+2384)) = au
	if at == au {
		goto w
	}
	Fn9058(m, at)
	a = m.M
w:
	av = *I(p.Add(a, v(u(c))+2324))
	if av == 0 {
		goto x
	}
	aw = 0
	*I(p.Add(a, v(u(c))+2324)) = aw
	bX = *I(p.Add(a, v(u(c))+2340))
	*I(p.Add(a, v(u(c))+2336)) = bX
	*I(p.Add(a, v(u(c))+2348)) = aw
	ax = 18399584
	*I(p.Add(a, v(u(c))+2332)) = ax
	*I(p.Add(a, v(u(c))+2328)) = ax
	O = av
y:
	ay = *I(p.Add(a, base.MemoryEA32(m, u(O), 0, 4)))
	Fn9058(m, O)
	a = m.M
	if ay != 0 {
		O = ay
		goto y
	}
x:
	l = 1
d:
	bY = Fn46843(m, c+2448)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if g == 0 {
		Q = l
		goto f
	}
	P = g
	az = l
z:
	b0 = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA32(m, u(b0), 8, 12)))
	m.T0[b1].(func(*base.Module, i))(m, P)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	Q = az
	goto f
e:
	l = 0
	goto d
a:
	bQ = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = Fn46843(m, c+2448)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if e == 0 {
		goto A
	}
	bT = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA32(m, u(bT), 8, 12)))
	m.T0[bU].(func(*base.Module, i))(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
A:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto b
o:
	x = Fn46962(m, s, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		e = f
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(l5), 144, 148)))
	aR = i(*B(p.Add(a, base.MemoryEA32(m, u(aQ), 193, 194))))
	if aR&16 != 0 {
		y = x
		goto h
	}
	aS = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 9072, 9073))))
	if aS != 0 {
		y = x
		goto h
	}
	aT = Fn27026(m, l0, x)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		e = f
		goto a
	}
	y = aT
h:
	if y != 0 {
		goto B
	}
	aV = *I(p.Add(a, v(u(l0))+1028))
	o = Fn11138(m, c+600, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		e = f
		goto a
	}
	q = Fn11138(m, c+8, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto i
	}
	aY = Fn46958(m, aV, o, q, c+2444)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto C
	}
	a6 = i(*S(p.Add(a, base.MemoryEA32(m, u(q), 11, 12))))
	if -1 < a6 {
		goto D
	}
	a7 = *I(p.Add(a, u(q)))
	Fn9058(m, a7)
	a = m.M
D:
	a8 = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < a8 {
		goto E
	}
	a9 = *I(p.Add(a, u(o)))
	Fn9058(m, a9)
	a = m.M
E:
	if aY == 0 {
		g = f
		goto q
	}
B:
	ba = Fn46843(m, c+2448)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		e = f
		goto a
	}
	P = f
	az = 1
	goto z
i:
	a3 = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < a4 {
		goto F
	}
	a5 = *I(p.Add(a, u(o)))
	Fn9058(m, a5)
	a = m.M
F:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	e = f
	goto a
C:
	a0 = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA32(m, u(q), 11, 12))))
	if -1 < a1 {
		goto G
	}
	a2 = *I(p.Add(a, u(q)))
	Fn9058(m, a2)
	a = m.M
G:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto i
r:
	K = *I(p.Add(a, base.MemoryEA32(m, u(l5), 144, 148)))
	by = i(*B(p.Add(a, base.MemoryEA32(m, u(K), 193, 194))))
	if by&16 == 0 {
		goto j
	}
	bz = *I(p.Add(a, base.MemoryEA32(m, u(K), 308, 312)))
	if bz == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l19), 0, 4))) = K
j:
	am = 0
	bA = *I(p.Add(a, v(u(c))+2444))
	bB = Fn14755(m, l0, l1, l3, l4, l5, am, am, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		e = g
		goto a
	}
	if bB == 0 {
		goto H
	}
	L = 1
	bD = *I(p.Add(a, v(u(l5))+144))
	bE = i(*B(p.Add(a, base.MemoryEA32(m, u(bD), 193, 194))))
	if bE&16 != 0 {
		l = L
		goto d
	}
	bF = *I(p.Add(a, v(u(c))+2444))
	bG = Fn46360(m, l0, l3, l4, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		e = g
		goto a
	}
	bI = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 9072, 9073))))
	if bI != 0 {
		l = L
		goto d
	}
	bJ = Fn27026(m, l0, bG)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		e = g
		goto a
	}
	l = L
	goto d
s:
	ac = *I(p.Add(a, v(u(c))+16))
	if ac == 0 {
		goto I
	}
	ad = 0
	*I(p.Add(a, v(u(c))+16)) = ad
	bw = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+28)) = bw
	*I(p.Add(a, v(u(c))+40)) = ad
	ae = 18399584
	*I(p.Add(a, v(u(c))+24)) = ae
	*I(p.Add(a, v(u(c))+20)) = ae
	F = ac
J:
	af = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	Fn9058(m, F)
	a = m.M
	if af != 0 {
		F = af
		goto J
	}
I:
	ag = *I(p.Add(a, v(u(c))+2384))
	ah = 0
	*I(p.Add(a, v(u(c))+2384)) = ah
	if ag == ah {
		goto K
	}
	Fn9058(m, ag)
	a = m.M
K:
	ai = *I(p.Add(a, v(u(c))+2324))
	if ai == 0 {
		goto e
	}
	aj = 0
	*I(p.Add(a, v(u(c))+2324)) = aj
	bx = *I(p.Add(a, v(u(c))+2340))
	*I(p.Add(a, v(u(c))+2336)) = bx
	*I(p.Add(a, v(u(c))+2348)) = aj
	ak = 18399584
	*I(p.Add(a, v(u(c))+2332)) = ak
	*I(p.Add(a, v(u(c))+2328)) = ak
	G = ai
L:
	al = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	Fn9058(m, G)
	a = m.M
	if al != 0 {
		G = al
		goto L
	}
	goto e
c:
	bs = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA32(m, u(c), 16, 20)))
	if Y == 0 {
		goto M
	}
	Z = 0
	*I(p.Add(a, v(u(c))+16)) = Z
	bt = *I(p.Add(a, base.MemoryEA32(m, u(c), 32, 36)))
	*I(p.Add(a, v(u(c))+28)) = bt
	*I(p.Add(a, base.MemoryEA32(m, u(c), 40, 44))) = Z
	aa = 18399584
	*I(p.Add(a, v(u(c))+24)) = aa
	*I(p.Add(a, v(u(c))+20)) = aa
	E = Y
N:
	ab = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	Fn9058(m, E)
	a = m.M
	if ab != 0 {
		E = ab
		goto N
	}
M:
	bu = Fn14699(m, c+600)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		e = g
		goto a
	}
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	e = g
	goto a
H:
	if l17 == 0 {
		goto O
	}
	bL = *I(p.Add(a, v(u(l5))+144))
	bM = *I(p.Add(a, base.MemoryEA32(m, u(bL), 192, 196)))
	bN = i(u(bM)>>12) & 1
	*B(p.Add(a, base.MemoryEA32(m, u(l17), 0, 1))) = b(bN)
O:
	*I(p.Add(a, v(u(c))+608)) = l4
	*I(p.Add(a, v(u(c))+604)) = l3
	*I(p.Add(a, v(u(c))+600)) = l5
	an = 0
	*I(p.Add(a, v(u(c))+12)) = an
	*I(p.Add(a, v(u(c))+8)) = 15228
	ao = 8
	bO = Fn26360(m, l0, c+ao, 1, ao, c+600)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		e = g
		goto a
	}
	l = an
	goto d
}
func Fn27327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var F, aU, c, G, ac, aV, aW, K, ad, ae, aX, aY, d, af, L, z i
	var l, ag, e, ah, aZ, a0, a1, a2, r, ai, A, N, O, C, q, aj i
	var n, ak, al, a3, a4, a5, a6, a7, a8, a9, P, ba, bb, s, bc, bd i
	var be, bf, bg, bh, am, bi, bj, bk, bl, bm, Q, bn, bo, bp, bq, br i
	var an, bs, bt, bu, bv, R, ao, bw, ap, bx, by, bz, aq, bA, bB, ar i
	var o, bC, S, bD, as, D, at, au, E, bE, av, bF, bG, bH, bI, bJ i
	var bK, aw, T, bL, bM, bN, U, V, t, f, ax, bO, ay, w, az, aA i
	var bP, bQ, bR, bS, aB, bT, bU, aC, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var b3, W, aD, aE, b4, b5, aF, b6, X, b7, b8, b9, aG, aH, ca, aI i
	var Y, aJ, cb, cc, aK, Z, aL, aa, cd, ce, cf, cg, aM, aN, x, aO i
	var aP, ch, aQ, ab, aR i
	var aS, g, aT, y, ci j
	_, _, _ = a1, bX, cf
	F = 0
	aU = m.G0
	c = aU - 112
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 1))) = b(F)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 0
	*J(p.Add(a, v(u(c))+64)) = 4398046512128
	ac = 18399584
	*I(p.Add(a, v(u(c))+60)) = ac
	*I(p.Add(a, v(u(c))+56)) = ac
	*I(p.Add(a, v(u(c))+52)) = F
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17901596, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = aV
	*I(p.Add(a, v(u(c))+84)) = 4192
	if l2 == F {
		K = c + 52
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = aW
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	ad = G<<2 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = ad
	ae = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = i(u(G+31)>>(uint(ae)%32)) & 536870908 * ae
	*I(p.Add(a, v(u(c))+12)) = 592
	*I(p.Add(a, v(u(c))+4)) = 1840
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = c + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = c + 104
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = c + 108
	*I(p.Add(a, v(u(c))+8)) = c + 92
	*I(p.Add(a, u(c))) = c + 96
	aX = Fn52154(m, K, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto f
	}
	x = 0
b:
	aO = *I(p.Add(a, v(u(c))+52))
	if aO == 0 {
		goto g
	}
	aP = 0
	*I(p.Add(a, v(u(c))+52)) = aP
	ch = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+64)) = ch
	*I(p.Add(a, v(u(c))+76)) = aP
	aQ = 18399584
	*I(p.Add(a, v(u(c))+60)) = aQ
	*I(p.Add(a, v(u(c))+56)) = aQ
	ab = aO
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	Fn9058(m, ab)
	a = m.M
	if aR != 0 {
		ab = aR
		goto h
	}
g:
	m.G0 = c + 112
	return x
c:
	cc = *I(p.Add(a, v(u(c))+96))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 48, 4)))
	*I(p.Add(a, v(u(c))+108)) = aK
	Z = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aL == Z {
		x = Z
		goto b
	}
	aa = aL
i:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 16, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, aa)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto j
	}
	aM = *I(p.Add(a, v(u(c))+108))
	*I(p.Add(a, v(u(c))+108)) = aM + 4
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if aN != 0 {
		aa = aN
		goto i
	}
	x = Z
	goto b
k:
	if b7 != 0 {
		goto c
	}
	cb = *I(p.Add(a, v(u(c))+96))
	x = cb
	goto b
a:
	b9 = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if aG == 0 {
		goto l
	}
	aH = 0
	*I(p.Add(a, v(u(c))+52)) = aH
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	*I(p.Add(a, v(u(c))+64)) = ca
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = aH
	aI = 18399584
	*I(p.Add(a, v(u(c))+60)) = aI
	*I(p.Add(a, v(u(c))+56)) = aI
	Y = aG
m:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	if aJ != 0 {
		Y = aJ
		goto m
	}
l:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
j:
	return 0
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))) = b(af)
	*I(p.Add(a, v(u(d))+96)) = af
	*J(p.Add(a, v(u(d))+88)) = 0
	base.MemoryFill(m, d, i(0), i(84))
	base.MemoryFill(m, d+104, i(0), i(84))
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1724, 4))) = L
	*H(p.Add(a, v(u(d))+204)) = h(L)
	*I(p.Add(a, v(u(d))+200)) = L
	*J(p.Add(a, v(u(d))+192)) = -1
	base.MemoryFill(m, d+208, i(0), i(1514))
	aS = 2199023256064
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1736, 8))) = aS
	z = 18399584
	*I(p.Add(a, v(u(d))+1732)) = z
	*I(p.Add(a, v(u(d))+1728)) = z
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1752)), 0, 1))) = b(l)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1744, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1760, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 8))) = g
	ag = 4192
	*I(p.Add(a, v(u(d))+1756)) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1772)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1780)), 0, 1))) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1784, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1792)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1797)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1808, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1816)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1824)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1832)), 0, 1))) = b(l)
	e = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = l
	*I(p.Add(a, v(u(e))+8)) = l
	*I(p.Add(a, v(u(e))+12)) = z
	*I(p.Add(a, v(u(e))+16)) = z
	*J(p.Add(a, v(u(e))+28)) = g
	*J(p.Add(a, v(u(e))+20)) = aS
	*J(p.Add(a, u(e))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 1))) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = g
	base.MemoryFill(m, e+96, i(0), i(69))
	base.MemoryFill(m, e+168, i(0), i(68))
	aT = *J(p.Add(a, k[17]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 8))) = aT
	*J(p.Add(a, v(u(e))+236)) = aT
	base.MemoryFill(m, e+256, i(0), i(137))
	base.MemoryFill(m, e+396, i(0), i(65))
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+480)), 0, 1))) = b(ah)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+472)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 464, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e+496)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e+504)), 0, 8))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(e+512)), 0, 1))) = b(ah)
	base.MemoryFill(m, e+516, i(0), i(69))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	a0 = *I(p.Add(a, v(u(c))+104))
	a1 = Fn28123(m, d, l0, e, K, 0, l4, aZ, a0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = 0
	ai = l1
	A = r
	N = r
	O = r
	C = r
	q = r
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if n == 0 {
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	al = *I(p.Add(a, v(u(c))+92))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 1))))
	if a3 != 1 {
		goto p
	}
	a4 = Fn16374(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn11099(m, n, al, ak, a4, 0, 9359917, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	s = a6
q:
	bc = *I(p.Add(a, v(u(c))+108))
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4))) = s
	if s == 0 {
		goto c
	}
	bd = *I(p.Add(a, v(u(c))+96))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 336, 4)))
	m.T0[bf].(func(*base.Module, i, i))(m, s, bd)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+108))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 108, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, am)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(c))+108))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 100, 4)))
	bo = *I(p.Add(a, u(Q)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 384, 4)))
	m.T0[bp].(func(*base.Module, i, i))(m, Q, N&65535)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(c))+108))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 168, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, an)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+108))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if bu != 16 {
		ap = C
		goto r
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 96, 4)))
	ap = bw&7 + C
r:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 100, 1))))
	if bx&16 == 0 {
		ar = q
		goto s
	}
	by = *I(p.Add(a, v(u(c))+92))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 124, 4)))
	aq = 2
	bA = *I(p.Add(a, v(u(c))+96))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bz+q<<(uint(aq)%32))), 0, 4))) = (R - bB) >> (uint(aq) % 32)
	ar = q + 1
s:
	*I(p.Add(a, v(u(c))+108)) = R + 4
	ai = aj
	A = (bn^-1)&1 + A
	N = N + 1
	O = bk + O
	C = ap
	q = ar
	goto n
o:
	o = *I(p.Add(a, v(u(c))+92))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 124, 4)))
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bC+q<<2)), 0, 4))) = S
	bD = *I(p.Add(a, v(u(c))+108))
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 396, 4))) = A
	as = A + C + 7
	D = i(u(as) >> 3)
	*I(p.Add(a, v(u(o))+356)) = D
	*I(p.Add(a, v(u(o))+364)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 400, 4))) = q
	at = D + O
	*I(p.Add(a, v(u(o))+304)) = at
	if l2 == S {
		goto t
	}
	au = at&-8 + 8
	*I(p.Add(a, v(u(o))+368)) = au
	E = Fn13858(m, l0+4, au)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(c))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 56, 4))) = E
	if E == 0 {
		goto c
	}
	if u(as) < 8 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 236, 4))) = E
	if D == 0 {
		goto d
	}
	base.MemoryFill(m, E, i(255), D)
d:
	bI = *I(p.Add(a, v(u(c))+96))
	bJ = *I(p.Add(a, v(u(c))+100))
	Fn27314(m, bI, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(c))+96))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 56, 4)))
	bL = *I(p.Add(a, v(u(c))+92))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 356, 4)))
	bN = *I(p.Add(a, v(u(aw))+48))
	U = T + bM
	V = bN
	t = 0
u:
	*I(p.Add(a, v(u(c))+108)) = V
	f = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if f == 0 {
		goto v
	}
	ax = 0
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 1))))
	if bO&1 == ax {
		goto w
	}
	w = t
	az = ax
	aA = 0
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))) = b(aA)
	*I(p.Add(a, v(u(f))+12)) = az
	*I(p.Add(a, v(u(f))+4)) = U
	bP = *I(p.Add(a, u(f)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 168, 4)))
	bR = m.T0[bQ].(func(*base.Module, i) i)(m, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 16 {
		goto y
	}
	aC = w
z:
	bV = *I(p.Add(a, u(f)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 136, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, u(f)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 108, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, v(u(c))+108))
	U = U + b1
	V = b3 + 4
	t = aC
	goto u
p:
	a8 = Fn16374(m, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 0
	ba = Fn11099(m, n, al, ak, a8, P, P, P)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = ba
	goto q
t:
	bF = *I(p.Add(a, v(u(c))+96))
	bG = Fn27312(m, l0, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto c
	}
	goto d
v:
	W = *I(p.Add(a, v(u(c))+96))
	if l2 != 0 {
		x = W
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 304, 4)))
	if aE == 0 {
		goto A
	}
	b4 = *I(p.Add(a, v(u(aD))+128))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	base.MemoryCopy(m, b4, b5, aE)
A:
	aF = *I(p.Add(a, v(u(c))+96))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b6)), 320, 4))) = X
	b7 = Fn27311(m, l0, aF, l3, X, X)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto k
w:
	ay = 1
	w = t + ay
	az = T + i(u(t)>>3)
	aA = ay << (uint(t&7) % 32)
	goto x
y:
	aB = 7
	bT = w & aB
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 148, 1))) = b(bT)
	*I(p.Add(a, v(u(f))+144)) = T + i(u(w)>>3)
	bU = *I(p.Add(a, v(u(f))+96))
	aC = bU&aB + w
	goto z
}
func Fn27349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, c, ao, ap, d, aq, ar, as, at, C, D, au, av, aw, t, E i
	var ax, ay, az, aA, aB, aC, w, aD, aE, aF, aG, aH, e, aI, aJ, aK i
	var k, aL, aM, aN, aO, aP, aQ, aR, aS, r, aT, aU, aV, x, aW, y i
	var aX, F, aY, z, aZ, a0, a1, G, a2, a3, a4, a5, a6, K, L, N i
	var a7, O, P, Q, R, T, a8, a9, ba, bb, bc, bd, l, be, bf, n i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, A, bt, bu i
	var U, bv, bw, bx, by, bz, V, bA, bB, W, bC, bD, X, bE, o, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, bP, bQ, Z, bR, bS, bT i
	var bU, q, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aa i
	var b8, b9, ca, cb, cc, ab, cd, ce, cf, cg, ch, ac, ci, cj, ck, cl i
	var ad, ae, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz i
	var cA, cB, cC, cD, cE, af, cF, cG, ag, cH, ah, cI, cJ, ai, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 i
	var c2, c3, f, c4, aj, c5, c6, s i
	var ak, c7, c8, c9, da, db, al, g, dc, dd, am j
	_, _, _, _, _, _, _, _, _, _ = bY, cp, cM, cP, cR, cT, cV, cX, cZ, c1
	an = m.G0
	c = an - 1280
	m.G0 = c
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 132, 4)))
	aq = Fn15143(m, l1, 32, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		s = 1
		goto g
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if as != 0 {
		goto e
	}
	at = *I(p.Add(a, v(u(d))+156))
	if at != 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(d))+100))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 332, 4)))
	if au == 0 {
		goto e
	}
	Fn27347(m, l0, l1, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
k:
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if c3 != 0 {
		s = 1
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if u(c4+-3) < 2 {
		s = 0
		goto g
	}
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = am
	aj = 0
	*B(p.Add(a, v(u(f))+76)) = b(aj)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = am
	*I(p.Add(a, v(u(f))+588)) = aj
	*I(p.Add(a, v(u(f))+72)) = 1
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 4)))
	*I(p.Add(a, v(u(f))+624)) = c5
	c6 = i(*B(p.Add(a, v(u(l0))+20)))
	s = c6
g:
	m.G0 = c + 1280
	return s & 1
b:
	return 0
e:
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(aw)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = l1
	t = 0
	*B(p.Add(a, v(u(c))+1271)) = b(t)
	*B(p.Add(a, v(u(c))+1270)) = b(t)
	*I(p.Add(a, v(u(c))+1264)) = t
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ax = *I(p.Add(a, v(u(d))+12))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, E, 542566, ax)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto l
	}
	aC = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 5172, 2))) = h(aC)
l:
	*I(p.Add(a, v(u(c))+1260)) = 0
	*I(p.Add(a, v(u(c))+1256)) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+1208)) = w
	base.MemoryFill(m, c+1212, i(0), i(40))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	*I(p.Add(a, v(u(c))+1252)) = aD
	*I(p.Add(a, v(u(w))+184)) = c + 1208
	*I(p.Add(a, v(u(c))+1188)) = l0
	aE = 0
	*B(p.Add(a, v(u(c))+1184)) = b(aE)
	*I(p.Add(a, v(u(c))+1204)) = c + 1264
	*I(p.Add(a, v(u(c))+1200)) = c + 1270
	*I(p.Add(a, v(u(c))+1196)) = c + 1271
	*I(p.Add(a, v(u(c))+1192)) = c + 1272
	aF = *I(p.Add(a, v(u(d))+12))
	aG = Fn46334(m, l1, aF, 2, c+1260)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG != 0 {
		goto f
	}
	e = *I(p.Add(a, v(u(c))+1272))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if aI == 0 {
		goto m
	}
	aJ = *I(p.Add(a, v(u(d))+12))
	aK = *I(p.Add(a, v(u(d))+16))
	k = Fn23898(m, e, aJ, aK, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if k == 0 {
		goto f
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1500, 4)))
	aN = Fn23878(m, e, 0, 1, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if aN != 0 {
		goto f
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = aP
	aQ = Fn23899(m, e, k, 21)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		goto f
	}
	aS = *I(p.Add(a, v(u(k))+1808))
	*I(p.Add(a, v(u(l0))+16)) = aS
	r = *I(p.Add(a, u(k)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 320, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 192, 1))))
	if aV&4 == 0 {
		goto h
	}
	x = *I(p.Add(a, v(u(r))+192))
	if x == 0 {
		goto n
	}
	aW = *I(p.Add(a, v(u(r))+188))
	base.MemoryCopy(m, c+16, aW, x)
n:
	y = c + 16
	aX = *I(p.Add(a, v(u(r))+200))
	F = 0
	Fn23900(m, e, y, x, y, y+aX+1, F, F)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
h:
	a5 = *I(p.Add(a, v(u(c))+1272))
	*I(p.Add(a, v(u(c))+764)) = a5
	a6 = 0
	*B(p.Add(a, v(u(c))+760)) = b(a6)
	base.MemoryFill(m, c+772, i(0), i(389))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 654, 1))))
	if u(K+-5) < 4 {
		goto o
	}
	if K != 15 {
		goto p
	}
o:
	L = i(*H(p.Add(a, v(u(d))+648)))
	N = i(*H(p.Add(a, v(u(d))+652)))
	P = L
	Q = N
	R = L + N + 1
q:
	T = R & 65535
	if T == 0 {
		goto r
	}
	base.MemoryCopy(m, c+774, d+654, T)
r:
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1176)), 0, 8))) = ak
	*H(p.Add(a, v(u(c))+768)) = h(P)
	*J(p.Add(a, v(u(c))+1168)) = ak
	*I(p.Add(a, v(u(c))+1164)) = 2
	*H(p.Add(a, v(u(c))+772)) = h(Q)
	a8 = i(*H(p.Add(a, v(u(d))+650)))
	*H(p.Add(a, v(u(c))+770)) = h(a8)
	a9 = Fn23861(m, c+760)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+756)) = 0
	bb = *I(p.Add(a, v(u(c))+1272))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 1028, 4)))
	bd = *I(p.Add(a, v(u(d))+12))
	l = Fn11138(m, c+16, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(d))+16))
	n = Fn11138(m, c+544, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto i
	}
	bh = Fn46958(m, bc, l, n, c+756)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto s
	}
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bp {
		goto t
	}
	bq = *I(p.Add(a, u(n)))
	Fn9058(m, bq)
	a = m.M
t:
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < br {
		goto u
	}
	bs = *I(p.Add(a, u(l)))
	Fn9058(m, bs)
	a = m.M
u:
	if bh != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(c))+756))
	if A == 0 {
		goto v
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-148)), 0, 4)))
	U = A + bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 96, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, U)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 3 {
		goto w
	}
v:
	c9 = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, u(c))) = c9
	Fn52178(m, 1146, 0, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	cV = Fn23862(m, c+760)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
f:
	cX = Fn27346(m, c+1184)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	cZ = Fn46843(m, c+1208)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = Fn46335(m, c+1256)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	goto k
c:
	cO = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = Fn27346(m, c+1184)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	cR = Fn46843(m, c+1208)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = Fn46335(m, c+1256)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto b
m:
	z = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1500, 4)))
	a0 = Fn23949(m, e, d, z, aZ, z, z)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	if a0 != 0 {
		goto f
	}
	G = 0
	a2 = *I(p.Add(a, v(u(d))+12))
	a3 = *I(p.Add(a, v(u(d))+16))
	Fn23896(m, e, G, a2, a3, G)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	goto h
p:
	a7 = i(*H(p.Add(a, v(u(d))+652)))
	O = i(*H(p.Add(a, v(u(d))+648)))
	P = O
	Q = a7
	R = O
	goto q
a:
	cL = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = Fn23862(m, c+760)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto c
i:
	bm = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bn {
		goto x
	}
	bo = *I(p.Add(a, u(l)))
	Fn9058(m, bo)
	a = m.M
x:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
s:
	bj = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bk {
		goto y
	}
	bl = *I(p.Add(a, u(n)))
	Fn9058(m, bl)
	a = m.M
y:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto i
w:
	V = *I(p.Add(a, v(u(c))+756))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+-148)), 0, 4)))
	W = V + bB
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 64, 4)))
	X = m.T0[bD].(func(*base.Module, i) i)(m, W)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	o = Fn11138(m, c+16, 394761)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 40, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i) i)(m, X, o)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto z
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bN {
		goto A
	}
	bO = *I(p.Add(a, u(o)))
	Fn9058(m, bO)
	a = m.M
A:
	if bI == 0 {
		goto j
	}
	Y = *I(p.Add(a, v(u(c))+756))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+-148)), 0, 4)))
	Z = Y + bQ
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 64, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	q = Fn11138(m, c+16, 394761)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, v(u(c))+1272))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 12, 4)))
	bY = Fn46410(m, bT, q, c+544, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto B
	}
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < b3 {
		goto C
	}
	b4 = *I(p.Add(a, u(q)))
	Fn9058(m, b4)
	a = m.M
C:
	b5 = *I(p.Add(a, v(u(c))+1272))
	b6 = Fn14658(m, b5, c+544)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto j
	}
	aa = 0
	Fn52178(m, 3890, aa, aa)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
z:
	bK = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bL {
		goto D
	}
	bM = *I(p.Add(a, u(o)))
	Fn9058(m, bM)
	a = m.M
D:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
j:
	b9 = *I(p.Add(a, v(u(c))+1272))
	ca = *I(p.Add(a, v(u(c))+756))
	cb = Fn46337(m, b9, ca, c+1264)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto d
	}
	ab = *I(p.Add(a, v(u(c))+1272))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1443, 1))))
	if cd&4 != 0 {
		goto E
	}
	ce = *I(p.Add(a, v(u(c))+756))
	cf = Fn27344(m, ab, d, ce)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto d
	}
E:
	ch = *I(p.Add(a, v(u(c))+1264))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 192, 4)))
	if ac&4 == 0 {
		goto F
	}
	ci = i(u(ac)>>12) & 1
	*B(p.Add(a, v(u(c))+1270)) = b(ci)
	cj = *I(p.Add(a, v(u(c))+1272))
	ck = Fn29163(m, cj, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto d
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 1))) = b(ad)
	*I(p.Add(a, v(u(c))+616)) = ad
	al = 0
	*J(p.Add(a, v(u(c))+608)) = al
	*J(p.Add(a, v(u(c))+544)) = al
	base.MemoryFill(m, c+556, i(0), i(49))
	base.MemoryFill(m, c+624, i(0), i(60))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+696)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 8))) = g
	ae = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+712)), 0, 2))) = h(ae)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+724)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+736)) = g
	*I(p.Add(a, v(u(c))+684)) = c + 680
	*J(p.Add(a, v(u(c))+688)) = g
	*J(p.Add(a, v(u(c))+716)) = g
	cm = 1
	*B(p.Add(a, v(u(c))+744)) = b(cm)
	cn = *I(p.Add(a, v(u(d))+12))
	co = *I(p.Add(a, v(u(d))+16))
	cp = Fn26991(m, c+16, 512, cn, co, 9359917, ae, c+1279)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, v(u(c))+1272))
	cs = *I(p.Add(a, v(u(d))+12))
	ct = *I(p.Add(a, v(u(d))+16))
	cu = *I(p.Add(a, v(u(c))+756))
	cv = Fn14755(m, cr, c+16, cs, ct, c+544, 1, 0, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto d
	}
	cx = 0
	*B(p.Add(a, v(u(l0))+20)) = b(cx)
	cy = 1
	*B(p.Add(a, v(u(c))+1271)) = b(cy)
	goto d
B:
	b0 = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < b1 {
		goto G
	}
	b2 = *I(p.Add(a, u(q)))
	Fn9058(m, b2)
	a = m.M
G:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
F:
	cz = *I(p.Add(a, v(u(c))+1272))
	cA = *I(p.Add(a, v(u(c))+756))
	cB = Fn27345(m, cz, d, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	switch cB {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto d
	}
	cE = 0
	*B(p.Add(a, v(u(l0))+20)) = b(cE)
H:
	af = *I(p.Add(a, v(u(d))+100))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cF)), 16, 1))))
	ag = 1
	*B(p.Add(a, v(u(c))+1271)) = b(ag)
	cH = (cG ^ -1) & ag
	*B(p.Add(a, v(u(c))+1270)) = b(cH)
	ah = af
J:
	cI = *I(p.Add(a, v(u(c))+1272))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = 0
	Fn23917(m, cI, cJ, ai, ai)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
I:
	cD = *I(p.Add(a, v(u(d))+100))
	ah = cD
	goto J
}
func Fn27399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, c, D, k, l, e, E, F, n, G, d, H, K, L, N, o i
	var O, P, Q, R, S, T, V, W, X, Y, q, Z, aa, r, ab, ac i
	var f, ad, s, ae, af, ag, ah, ai, aj, t, ak, w, x, al, am, an i
	var ao, ap i
	var aq, y, g, h, ar, z, as, A j
	_ = am
	C = m.G0
	c = C - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, u(l0))) = D
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if k == l {
		goto b
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	e = k
	y = aq
	g = -1
c:
	E = *I(p.Add(a, v(u(l1))+32))
	F = *I(p.Add(a, v(u(l1))+52))
	n = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(n)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G+e&255<<(uint(n)%32))), 0, 4)))
	if g < y {
		o = 0
		goto d
	}
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = base.B2i32(L == 4)
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 300, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 616, 4)))
	V = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		r = T
		goto e
	}
	q = 0
	Z = Fn27401(m, l2, q, d, q, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = Z
e:
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	f = m.T0[ac].(func(*base.Module, i) i)(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 300, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 224, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	Fn25249(m, ae, af+ag<<2, s+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 25, 1))) = b(ai)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 372, 4)))
	*I(p.Add(a, v(u(c))+16)) = aj
	t = *I(p.Add(a, v(u(f))+300))
	*I(p.Add(a, v(u(c))+20)) = t
	h = g + 1
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = u(h)
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*U(p.Add(a, v(u(c))+36)) = u(ar)
	*I(p.Add(a, v(u(c))+28)) = t + 272
	ak = *I(p.Add(a, v(u(f))+232))
	*B(p.Add(a, v(u(c))+32)) = b(base.B2i32(ak != 0))
	w = *I(p.Add(a, v(u(l1))+40))
	x = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = w - x
	z = *J(p.Add(a, v(u(l1))+64))
	al = o & (base.B2i32(0 < z) & base.B2i32(u(base.I32_wrap_i64(z)) < u(w+(x^-1))))
	*B(p.Add(a, v(u(c))+24)) = b(al)
	am = Fn25312(m, l0, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l+-1 == e {
		goto b
	}
	A = *J(p.Add(a, v(u(l1))+64))
	if l4&(base.B2i32(-1 < g)&base.B2i32(h == A)) == 0 {
		e = e + 1
		y = A
		g = h
		goto c
	}
b:
	m.G0 = c + 48
	return
a:
	ao = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ap == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
f:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	return
}
func Fn27401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var av, c, aw, ax, ay, az, aA, aB, aC, U, V, aD, aE, aF, W, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, X, aS, w, aT, aU i
	var aV, aW, aX, aY, aZ, a0, x, a1, a2, a3, y, a4, a5, k, z, a6 i
	var o, a7, a8, Y, a9, ba, bb, A, Z, C, bc, bd, aa, ab, be, l i
	var bf, bg, bh, bi, n, bj, bk, bl, bm, bn, ac, bo, bp, f, bq, br i
	var bs, ad, bt, q, bu, E, bv, bw, bx, e, by, F, bz, bA, ae, G i
	var bB, bC, bD, af, bE, bF, bG, bH, bI, bJ, ag, bK, ah, bL, K, bM i
	var bN, r, bO, ai, bP, bQ, bR, bS, L, bT, bU, aj, bV, bW, bX, bY i
	var bZ, b0, b1, b2, ak, al, b3, b4, am, b5, b6, N, b7, b8, s, b9 i
	var an, ca, cb, cc, cd, O, ce, cf, ao, cg, ch, ci, cj, ck, cl, cm i
	var ap, cn, co, cp, g i
	var P, cq, cr, Q, cs, aq, t, ar, R, S, T, as, ct, at, au j
	var cu, cv, cw, cx d
	_, _ = bX, ci
	av = m.G0
	c = av - 64
	m.G0 = c
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	switch ay {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 3, 4:
		goto h
	default:
		g = 0
	}
b:
	m.G0 = c + 64
	return g
f:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 128, 4)))
	Fn27399(m, c+28, l1, l0, ap, 0, l4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn27405(m, l0, l1, c+28, ap, -1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g = co
	goto b
g:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	ak = 2
	al = *I(p.Add(a, v(u(l2))+36))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+b2<<(uint(ak)%32)+i(u(al)>>6)&67108860)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+al&255<<(uint(ak)%32))), 0, 4)))
	am = Fn27401(m, l0, l2, b4, 0, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if l1 == 0 {
		g = am
		goto b
	}
	b6 = *I(p.Add(a, v(u(l2))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 128, 4)))
	b7 = *I(p.Add(a, u(l2)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 40, 4)))
	s = m.T0[b8].(func(*base.Module, i) i)(m, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 300, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 224, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	Fn25249(m, ca, cb+cc<<2, an+272)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = O
	au = 0
	*J(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+28)) = am
	ce = 256
	*H(p.Add(a, v(u(c))+40)) = h(ce)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 372, 4)))
	*I(p.Add(a, v(u(c))+32)) = cf
	ao = *I(p.Add(a, v(u(s))+300))
	*I(p.Add(a, v(u(c))+36)) = ao
	*I(p.Add(a, v(u(c))+44)) = ao + 272
	cg = *I(p.Add(a, v(u(s))+232))
	*B(p.Add(a, v(u(c))+48)) = b(base.B2i32(cg != O))
	*I(p.Add(a, v(u(c))+24)) = O
	*J(p.Add(a, v(u(c))+16)) = au
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = ch
	ci = Fn25312(m, c+12, c+28)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn27405(m, l0, l1, c+12, N, -1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = ck
	goto b
h:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 1))))
	if aA != 1 {
		k = 0
		goto d
	}
	aB = *I(p.Add(a, v(u(l2))+32))
	aC = *I(p.Add(a, v(u(l2))+52))
	U = 2
	V = *I(p.Add(a, v(u(l2))+36))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aC<<(uint(U)%32)+i(u(V)>>6)&67108860)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+V&255<<(uint(U)%32))), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 128, 4)))
	Fn27399(m, c+28, l2, l0, W, base.B2i32(l3 != 0), l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = -1
	aH = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 4 {
		t = P
		goto c
	}
	aL = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if l4 != 0 {
		t = P
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 140, 4)))
	if aP != 0 {
		t = P
		goto c
	}
	aQ = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 40, 4)))
	X = m.T0[aR].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 352, 4)))
	if w == 0 {
		goto i
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 132, 4)))
	cq = m.T0[aU].(func(*base.Module, i) j)(m, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = cq
e:
	aX = *I(p.Add(a, u(l2)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 356, 4)))
	if x != 0 {
		goto j
	}
	aq = 0
k:
	t = aq + Q
c:
	y = Fn27405(m, l0, l2, c+28, W, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if l3 == 0 {
		k = y
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = y
	Fn27402(m, l3, c+12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = y
d:
	if l3 == 0 {
		goto l
	}
	ar = *J(p.Add(a, v(u(l2))+64))
	if ar == 0 {
		goto m
	}
	z = base.I32_wrap_i64(ar) + 1
n:
	a6 = *I(p.Add(a, v(u(l2))+40))
	o = *I(p.Add(a, v(u(l2))+36))
	if u(a6-o) <= u(z) {
		g = k
		goto b
	}
	a7 = *I(p.Add(a, v(u(l2))+32))
	a8 = *I(p.Add(a, v(u(l2))+52))
	Y = 2
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+a8<<(uint(Y)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+o&255<<(uint(Y)%32))), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 128, 4)))
	Z = o
	C = z
o:
	bc = *I(p.Add(a, v(u(l2))+32))
	bd = *I(p.Add(a, v(u(l2))+52))
	aa = 2
	ab = C + Z
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bc+bd<<(uint(aa)%32)+i(u(ab)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(be+ab&255<<(uint(aa)%32))), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 300, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 616, 4)))
	bk = *I(p.Add(a, u(l)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = bj
		goto p
	}
	ac = 0
	bo = Fn27401(m, l0, ac, l, ac, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = bo
p:
	bq = *I(p.Add(a, v(u(n))+224))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	ad = n + 272
	Fn25249(m, bq, br+bs<<2, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	E = *I(p.Add(a, v(u(q))+4))
	if u(bu-E) < 136 {
		goto q
	}
	*I(p.Add(a, v(u(q))+4)) = E + 136
	e = E
r:
	if e != 0 {
		goto s
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	G = by & -3
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4))) = -1
	*I(p.Add(a, v(u(e))+108)) = A
	*I(p.Add(a, v(u(e))+104)) = ad
	*I(p.Add(a, v(u(e))+100)) = n
	*I(p.Add(a, v(u(e))+96)) = f
	bB = 34
	*B(p.Add(a, u(e))) = b(bB)
	bC = 0
	*B(p.Add(a, v(u(e))+112)) = b(bC)
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	af = 2
	bE = bD&af | G
	*B(p.Add(a, v(u(e))+2)) = b(bE)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*D(p.Add(a, v(u(e))+56)) = cu
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*D(p.Add(a, v(u(e))+64)) = cv
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	*D(p.Add(a, v(u(e))+72)) = cw
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*D(p.Add(a, v(u(e))+80)) = cx
	ct = *J(p.Add(a, v(u(f))+40))
	*J(p.Add(a, v(u(e))+40)) = ct
	bF = i(*B(p.Add(a, v(u(f))+1)))
	*B(p.Add(a, v(u(e))+1)) = b(bF)
	bG = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(e))+4)) = bG
	bH = i(*B(p.Add(a, v(u(f))+2)))
	bI = bH&af | G
	*B(p.Add(a, v(u(e))+2)) = b(bI)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = n
	*I(p.Add(a, v(u(c))+28)) = e
	Fn27402(m, l3, c+28)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ag = C + 1
	bK = *I(p.Add(a, v(u(l2))+40))
	ah = *I(p.Add(a, v(u(l2))+36))
	if u(ag) < u(bK-ah) {
		Z = ah
		C = ag
		goto o
	}
	g = k
	goto b
a:
	return 0
i:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 498, 1))))
	if aW != 1 {
		Q = -1
		goto e
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1448, 8)))
	Q = cr
	goto e
j:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 132, 4)))
	cs = m.T0[a2].(func(*base.Module, i) j)(m, x)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aq = cs
	goto k
l:
	if l1 == 0 {
		g = k
		goto b
	}
	bL = *I(p.Add(a, v(u(l2))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 128, 4)))
	bM = *I(p.Add(a, u(l2)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	r = m.T0[bN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 300, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 224, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	Fn25249(m, bP, bQ+bR<<2, ai+272)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = L
	at = 0
	*J(p.Add(a, v(u(c))+52)) = at
	*I(p.Add(a, v(u(c))+28)) = k
	bT = 256
	*H(p.Add(a, v(u(c))+40)) = h(bT)
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 372, 4)))
	*I(p.Add(a, v(u(c))+32)) = bU
	aj = *I(p.Add(a, v(u(r))+300))
	*I(p.Add(a, v(u(c))+36)) = aj
	*I(p.Add(a, v(u(c))+44)) = aj + 272
	bV = *I(p.Add(a, v(u(r))+232))
	*B(p.Add(a, v(u(c))+48)) = b(base.B2i32(bV != L))
	*I(p.Add(a, v(u(c))+24)) = L
	*J(p.Add(a, v(u(c))+16)) = at
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = bW
	bX = Fn25312(m, c+12, c+28)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn27405(m, l0, l1, c+12, K, -1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = bZ
	goto b
m:
	z = 0
	goto n
q:
	bv = Fn52150(m, q, 136)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		e = bv
		goto r
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(F)
	R = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = R
	*I(p.Add(a, v(u(e))+112)) = F
	S = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = S
	T = 0
	*J(p.Add(a, v(u(e))+80)) = T
	*J(p.Add(a, v(u(e))+72)) = S
	*J(p.Add(a, v(u(e))+64)) = S
	as = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = as
	*I(p.Add(a, v(u(e))+48)) = F
	*J(p.Add(a, v(u(e))+40)) = T
	*J(p.Add(a, v(u(e))+32)) = R
	*J(p.Add(a, v(u(e))+24)) = R
	*J(p.Add(a, v(u(e))+16)) = as
	*J(p.Add(a, v(u(e))+4)) = T
	bz = 255
	*B(p.Add(a, v(u(e))+3)) = b(bz)
	bA = i(*B(p.Add(a, v(u(e))+2)))
	ae = bA & -4
	*B(p.Add(a, v(u(e))+2)) = b(ae)
	G = ae
	goto t
}
func Fn27497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, c, av, U, aw, r, ax, ay, az, s, aA, aB, W, e, aC, aD i
	var t, aE, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, X, f i
	var l, aQ, aR, x, aS, aT, y, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var Y, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, Z, bd, be, g, bf i
	var z, bg, bh, bi, bj, bk, bl, bm, bn, bo, A, bp, bq, br, bs, bt i
	var n, bu, bv, bw, C, bx, by, bz, aa, D, bA, bB, bC, E, bD, bE i
	var bF, ab, F, bG, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, G, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC i
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS i
	var cT, H, cU, cV, cW, cX, cY, cZ, c0, c1, K, c2, c3, c4, c5, c6 i
	var c7, c8, c9, L, N, o, ac, O, da, ad, db, ae, af, dc, ag, ah i
	var dd, de, df, dg, ai, aj, dh, di, dj, dk, dl, dm, dn, do, P, Q i
	var q, ak, R, dp, al, dq, am, an, dr, ds, dt, du, dv, dw, dx, dy i
	var dz, dA, ao, dB, dC, dD, dE, ap, dF, dG, dH, h, dI, aq, dJ, dK i
	var dL, dM, ar, dN, dO, T i
	var dP, dQ, dR, dS, dT, as, dU, dV, at, dW, dX, dY, dZ, d0, d1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7, a9, bl, bn, b7, cf, ch, cj, cx, cJ, df, dj, dv, dx, dG, dK
	_ = dT
	au = m.G0
	c = au - 208
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if av == 0 {
		goto r
	}
	U = 0
	Fn52178(m, 1192, U, U)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	T = 1
k:
	m.G0 = c + 208
	return T
r:
	r = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	ay = Fn23949(m, l0, l1, r, ax, r, r)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	if ay != 0 {
		T = 1
		goto k
	}
	s = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = s
	base.MemoryFill(m, c+164, i(0), i(40))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = aA
	*I(p.Add(a, v(u(s))+184)) = c + 160
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	W = 0
	*B(p.Add(a, v(u(c))+156)) = b(W)
	*I(p.Add(a, v(u(c))+152)) = W
	*I(p.Add(a, v(u(c))+148)) = 15060140
	*J(p.Add(a, v(u(c))+140)) = 0
	e = l1
s:
	if e == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+88)) = 0
	aC = *I(p.Add(a, v(u(l0))+1028))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = Fn11138(m, c+100, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = Fn11138(m, c+64, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto l
	}
	aH = Fn46839(m, aC, t, w, c+88)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto u
	}
	cY = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < cY {
		goto v
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, cZ)
	a = m.M
v:
	c0 = i(*S(p.Add(a, v(u(c))+111)))
	if -1 < c0 {
		goto w
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, c1)
	a = m.M
w:
	if aH != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(c))+88))
	if K == 0 {
		goto x
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 92, 4)))
	c4 = m.T0[c3].(func(*base.Module, i) i)(m, K)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != 1 {
		goto g
	}
	c6 = *I(p.Add(a, v(u(l0))+1024))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6)), 1023, 1))))
	if c7 != 1 {
		goto y
	}
	c8 = *I(p.Add(a, v(u(l0))+1756))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 52, 4)))
	L = 1347
	N = 0
	o = -40
z:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[18]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[19]))), 0, 4)))
	if L < O {
		goto m
	}
	if ac+O <= L {
		goto m
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4)))
	ad = 2
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da+(L-O)<<(uint(ad)%32)+N<<(uint(ad)%32))), 0, 4)))
	af = db
A:
	dY = *J(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(c))+40)) = 765051
	*J(p.Add(a, v(u(c))+32)) = dY
	Fn25222(m, l0, 0, 1347, af, c+32)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
g:
	dO = *I(p.Add(a, u(e)))
	e = dO
	goto s
e:
	return 0
n:
	dM = i(*B(p.Add(a, v(u(c))+116)))
	if dM != 1 {
		goto g
	}
	ar = 0
	*I(p.Add(a, v(u(c))+112)) = ar
	*B(p.Add(a, v(u(c))+116)) = b(ar)
	dN = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, dN)
	a = m.M
	goto g
f:
	dI = i(*B(p.Add(a, v(u(c))+156)))
	if dI != 1 {
		goto B
	}
	aq = 0
	*I(p.Add(a, v(u(c))+152)) = aq
	*B(p.Add(a, v(u(c))+156)) = b(aq)
	dJ = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, dJ)
	a = m.M
B:
	dK = Fn46843(m, c+160)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto e
	}
	T = h
	goto k
b:
	h = 1
	goto f
a:
	dD = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))))
	if dE != 1 {
		goto C
	}
	ap = 0
	*I(p.Add(a, v(u(c))+152)) = ap
	*B(p.Add(a, v(u(c))+156)) = b(ap)
	dF = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, dF)
	a = m.M
C:
	dG = Fn46843(m, c+160)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto e
	}
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto e
t:
	aP = *I(p.Add(a, v(u(c))+144))
	if aP != 0 {
		goto D
	}
	X = c + 68
	f = l1
	l = 0
E:
	if f == 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+136)) = 0
	aQ = *I(p.Add(a, v(u(l0))+1028))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	x = Fn11138(m, c+100, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	y = Fn11138(m, c+64, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto o
	}
	aV = Fn46839(m, aQ, x, y, c+136)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto G
	}
	bh = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bh {
		goto H
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, bi)
	a = m.M
H:
	bj = i(*S(p.Add(a, v(u(c))+111)))
	if -1 < bj {
		goto I
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, bk)
	a = m.M
I:
	if aV == 0 {
		goto J
	}
	bl = Fn28317(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn28314(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
l:
	aM = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < aN {
		goto K
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, aO)
	a = m.M
K:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
u:
	aJ = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aK {
		goto L
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, aL)
	a = m.M
L:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto l
D:
	cV = Fn9694(m, c+140)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = cV
	Fn52178(m, 1051, 0, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
F:
	Y = l & 1
	if Y == 0 {
		goto M
	}
	dT = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(17902208), 8))), base.Ui64(j(1))))
M:
	a3 = *I(p.Add(a, v(u(l0))+1032))
	a4 = *I(p.Add(a, v(u(l0))+1036))
	a5 = Fn26993(m, l0, 0, a3, a4, Y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto N
	}
	a7 = Fn28317(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn28314(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
o:
	a0 = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < a1 {
		goto O
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, a2)
	a = m.M
O:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
G:
	aX = i(m.ExcTag)
	dR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aY {
		goto P
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, aZ)
	a = m.M
P:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(dR)
		m.ExcPending = 1
	}
	goto o
N:
	bb = Fn28316(m, l0, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Z = 1
	if bb != 0 {
		h = Z
		goto f
	}
	bd = Fn28312(m, l0, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		h = Z
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if !(2 <= u(bf+-3)) {
		h = 0
		goto f
	}
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 608, 8))) = as
	z = 0
	*I(p.Add(a, v(u(g))+588)) = z
	*B(p.Add(a, v(u(g))+76)) = b(z)
	*I(p.Add(a, v(u(g))+72)) = 1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 628, 4)))
	*I(p.Add(a, v(u(g))+624)) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(g+616)), 0, 8))) = as
	h = z
	goto f
J:
	A = *I(p.Add(a, v(u(c))+136))
	if A == 0 {
		H = l
		goto h
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 92, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, A)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 1 {
		H = l
		goto h
	}
	bt = *I(p.Add(a, v(u(c))+136))
	n = Fn8999(m, bt, 10282704, 10282788, -1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 200, 4)))
	C = m.T0[bw].(func(*base.Module, i) i)(m, n)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if bz < 0 {
		goto Q
	}
	aa = C
R:
	D = Fn9646(m, c+64, aa)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, u(n)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 204, 4)))
	E = m.T0[bC].(func(*base.Module, i) i)(m, n)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto i
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if bF < 0 {
		goto S
	}
	ab = E
T:
	F = Fn9646(m, c+88, ab)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto i
	}
	d = Fn15510(m, c+100, D, F)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto U
	}
	bQ = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < bQ {
		goto V
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bS = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
V:
	bT = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bT {
		goto W
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bV = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
W:
	G = 1
	bW = Fn15662(m, aB, d, 17821784, G, G, G)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto j
	}
	if bW == 0 {
		goto X
	}
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bY {
		goto Y
	}
	bZ = *I(p.Add(a, v(u(d))+24))
	b0 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
Y:
	b1 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < b1 {
		goto Z
	}
	b2 = *I(p.Add(a, v(u(d))+12))
	b3 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
Z:
	b4 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < b4 {
		goto aa
	}
	b5 = *I(p.Add(a, u(d)))
	b6 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
aa:
	goto b
h:
	cU = *I(p.Add(a, u(f)))
	f = cU
	l = H
	goto E
Q:
	aa = by
	goto R
i:
	bM = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bN {
		goto ab
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bP = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(dV)
		m.ExcPending = 1
	}
	goto a
S:
	ab = bE
	goto T
U:
	bI = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < bJ {
		goto ac
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bL = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto i
ad:
	cJ = Fn18578(m, c+64)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < cL {
		goto ae
	}
	cM = *I(p.Add(a, v(u(d))+24))
	cN = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, cM, cN&2147483647)
	a = m.M
ae:
	cO = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < cO {
		goto af
	}
	cP = *I(p.Add(a, v(u(d))+12))
	cQ = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
af:
	cR = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cR {
		goto ag
	}
	cS = *I(p.Add(a, u(d)))
	cT = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
ag:
	H = 1
	goto h
j:
	cz = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < cA {
		goto ah
	}
	cB = *I(p.Add(a, v(u(d))+24))
	cC = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
ah:
	cD = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < cD {
		goto ai
	}
	cE = *I(p.Add(a, v(u(d))+12))
	cF = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
ai:
	cG = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cG {
		goto aj
	}
	cH = *I(p.Add(a, u(d)))
	cI = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto a
X:
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = 0
	*I(p.Add(a, v(u(c))+64)) = l0
	*I(p.Add(a, v(u(c))+88)) = f
	b7 = Fn18600(m, X, c+88)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	b9 = *I(p.Add(a, v(u(l0))+1028))
	ca = *I(p.Add(a, v(u(c))+136))
	cb = Fn46856(m, b9, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	if cb != 0 {
		goto ak
	}
	cd = Fn18582(m, l0, f, 0, c+64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	if cd == 0 {
		goto al
	}
ak:
	cf = Fn28317(m, l0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	ch = Fn28314(m, l0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	cj = Fn18578(m, c+64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto c
	}
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < cl {
		goto am
	}
	cm = *I(p.Add(a, v(u(d))+24))
	cn = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
am:
	co = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < co {
		goto an
	}
	cp = *I(p.Add(a, v(u(d))+12))
	cq = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
an:
	cr = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cr {
		goto ao
	}
	cs = *I(p.Add(a, u(d)))
	ct = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
ao:
	goto b
c:
	cw = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = Fn18578(m, c+64)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto j
	}
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(dW)
		m.ExcPending = 1
	}
	goto j
al:
	cu = *I(p.Add(a, v(u(f))+12))
	Fn43759(m, l0, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	goto ad
y:
	d0 = *J(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(c))+56)) = 765051
	*J(p.Add(a, v(u(c))+48)) = d0
	Fn52178(m, 1347, 0, c+48)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
x:
	ag = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(c))+100)) = ag
	ah = 0
	dd = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	de = Fn9478(m, ag)
	a = m.M
	*B(p.Add(a, v(u(c))+116)) = b(ah)
	*I(p.Add(a, v(u(c))+112)) = ah
	*I(p.Add(a, v(u(c))+108)) = dd
	*I(p.Add(a, v(u(c))+104)) = de
	df = Fn9813(m, c+100, 46)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(c))+64)) = ai
	aj = 0
	dh = *I(p.Add(a, k[4]))
	di = Fn9478(m, ai)
	a = m.M
	*B(p.Add(a, v(u(c))+80)) = b(aj)
	*I(p.Add(a, v(u(c))+76)) = aj
	*I(p.Add(a, v(u(c))+72)) = dh
	*I(p.Add(a, v(u(c))+68)) = di
	dj = Fn28763(m, c+100, c+64)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto d
	}
	dl = *I(p.Add(a, v(u(l0))+1024))
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(dl)), 1023, 1))))
	if dm != 1 {
		goto ap
	}
	dn = *I(p.Add(a, v(u(l0))+1756))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 52, 4)))
	P = 1051
	Q = 0
	q = -40
aq:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[18]))), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[19]))), 0, 4)))
	if P < R {
		goto p
	}
	if ak+R <= P {
		goto p
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 4, 4)))
	al = 2
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp+(P-R)<<(uint(al)%32)+Q<<(uint(al)%32))), 0, 4)))
	an = dq
ar:
	dr = Fn9694(m, c+100)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+16)) = dr
	Fn25222(m, l0, 0, 1051, an, c+16)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto d
	}
	goto n
as:
	af = 433701
	goto A
m:
	ae = o + 4
	if ae != 0 {
		N = ac + N
		o = ae
		goto z
	}
	goto as
d:
	dz = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))))
	if dA != 1 {
		goto at
	}
	ao = 0
	*I(p.Add(a, v(u(c))+112)) = ao
	*B(p.Add(a, v(u(c))+116)) = b(ao)
	dB = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, dB)
	a = m.M
at:
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto a
ap:
	du = *I(p.Add(a, v(u(c))+144))
	if du == 0 {
		goto au
	}
	dv = Fn9813(m, c+140, 44)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto d
	}
au:
	dx = Fn28763(m, c+140, c+100)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto d
	}
	goto n
q:
	an = 433701
	goto ar
p:
	am = q + 4
	if am != 0 {
		Q = ak + Q
		q = am
		goto aq
	}
	goto q
	goto q
}
func Fn40731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b7, c, b8, aY, A, b9, e, ca, cb, cc, V, cd, aZ, x, aw, ce i
	var a0, ax, cf, cg, a1, ay, ch, a2, a3, a4, az, a5, a6, a7, W, a8 i
	var a9, ba, bb, bc, ci, bd, aA, cj, X, ck, cl, y, be, cm, cn, co i
	var cp, bf, cq, bg, aB, cr, bh, cs, C, aC, ct, cu, E, aD, cv, bi i
	var cw, bj, Y, cx, F, aE, cy, cz, G, aF, cA, Z, cB, bk, aa, H i
	var cC, f, cD, aG, aH, bl, bm, cE, I, aI, cF, bn i
	var cG, bo, K, L, ab, z, N, ac, bp, bq, cH, cI, br, cJ, cK, cL d
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bs d
	var bt, aJ, c1, c2, c3, aK, c4, aL, ad, ae, bu, c5, c6, bv, c7, c8 d
	var c9, bw, aM, aN, bx, by, da, db, O, dc, af, ag, dd, de, df, dg d
	var o, dh, di, dj, dk, dl, dm, dn, do, dp, P, dq, ah, ai, dr, ds d
	var dt, du, q, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, r d
	var dH, dI, bz, dJ, dK, bA, dL, Q, dM, aj, ak, dN, dO, dP, dQ, s d
	var R, dR, al, am, dS, dT, dU, dV, t, k, bB, n, bC, l, bD, bE d
	var bF, h, aO, an, bG, bH, S, aP, dW, dX, dY, bI, bJ, aQ, bK, aR d
	var aS, aT, bL, ao, bM, bN, dZ, aU, d0, d1, d2, d3, ap, aV, d4, bO d
	var bP, bQ, bR, bS, d5, d6, bT, bU, aq, d7, d8, g, aW, bV, d9, ea d
	var ar, as, eb, ec, ed, ee, w, at, T, U, ef, bW, bX, aX, bY d
	var bZ, b0, b1, eg, eh, ei, b2, b3, b4, b5, au, b6, av j
	b7 = m.G0
	c = b7 - 400
	m.G0 = c
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 8)))
	bo = *D(p.Add(a, u(l7)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_ne(ab, z) != 0 {
		goto q
	}
	if base.F64_eq(K, L) != 0 {
		goto r
	}
q:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_ne(ac, z) != 0 {
		goto k
	}
	if base.F64_ne(N, L) != 0 {
		goto k
	}
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = L
	*D(p.Add(a, v(u(l0))+8)) = z
	*J(p.Add(a, u(l0))) = 0
a:
	m.G0 = c + 400
	return
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = 0
	*D(p.Add(a, v(u(c))+296)) = ab
	*D(p.Add(a, v(u(c))+288)) = K
	*D(p.Add(a, v(u(c))+280)) = ac
	*D(p.Add(a, v(u(c))+272)) = N
	*D(p.Add(a, v(u(c))+264)) = z
	*D(p.Add(a, v(u(c))+256)) = L
	if base.F64_gt(ab, ac) != 0 {
		goto s
	}
	bp = N
	bq = K
t:
	b8 = m.G0
	aY = 16
	A = b8 - aY
	m.G0 = A
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_sub(cH, cI)
	Fn29844(m, A+8)
	a = m.M
	br = *D(p.Add(a, v(u(A))+8))
	m.G0 = A + aY
	b9 = m.G0
	e = b9 - 48
	m.G0 = e
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bp
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = bq
	*D(p.Add(a, v(u(e))+24)) = br
	*J(p.Add(a, v(u(e))+16)) = 4609753056924675352
	*J(p.Add(a, v(u(e))+8)) = 0
	ca = Fn29370(m, e+24, e+8)
	a = m.M
	if ca == 0 {
		goto u
	}
	V = 1
l:
	m.G0 = e + 48
	cd = m.G0
	aZ = 16
	x = cd - aZ
	m.G0 = x
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = base.F64_abs(br)
	*J(p.Add(a, u(x))) = 4614256656552045848
	aw = Fn29370(m, x+8, x)
	a = m.M
	m.G0 = x + aZ
	ce = m.G0
	a0 = 16
	ax = ce - a0
	m.G0 = ax
	cf = Fn29441(m, c+288, c+304, ax+15)
	a = m.M
	m.G0 = ax + a0
	if cf == 0 {
		goto m
	}
	cg = m.G0
	a1 = 16
	ay = cg - a1
	m.G0 = ay
	ch = Fn29441(m, c+272, c+304, ay+15)
	a = m.M
	m.G0 = ay + a1
	if aw|(ch^1) != 0 {
		goto m
	}
	cK = *D(p.Add(a, v(u(c))+296))
	if base.F64_le(z, cK) == 0 {
		goto v
	}
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	cP = Fn40146(m, cL, cM, cN, cO, l7)
	a = m.M
	bZ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bZ
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = bZ
	*D(p.Add(a, u(l0))) = cP
	goto a
s:
	*D(p.Add(a, v(u(c))+280)) = ab
	*D(p.Add(a, v(u(c))+296)) = ac
	*D(p.Add(a, v(u(c))+288)) = N
	*D(p.Add(a, v(u(c))+272)) = K
	bp = K
	bq = N
	goto t
u:
	cb = Fn29370(m, e+32, e+16)
	a = m.M
	if cb == 0 {
		V = 0
		goto l
	}
	cJ = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, u(e))) = base.F64_neg(cJ)
	cc = Fn29370(m, e+40, e)
	a = m.M
	V = cc
	goto l
m:
	if V|aw != 1 {
		goto n
	}
	bs = *D(p.Add(a, v(u(c))+288))
	bt = *D(p.Add(a, v(u(c))+272))
	if base.F64_gt(base.F64_abs(bs), base.F64_abs(bt)) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(c))+272)) = bs
	*D(p.Add(a, v(u(c))+288)) = bt
n:
	if aw == 0 {
		goto w
	}
	if base.F64_ge(L, d(0)) != 0 {
		goto x
	}
	aJ = d(-1.5707963267948966)
y:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = aJ
	a3 = c + 360
	a4 = c + 296
	az = c + 312
	a5 = c + 264
	a6 = c + 256
	Fn40731(m, a3, a4, c+288, a4, az, a5, a6, l7)
	a = m.M
	*D(p.Add(a, v(u(c))+216)) = aJ
	a7 = c + 280
	Fn40731(m, az, a7, c+272, a7, c+216, a5, a6, l7)
	a = m.M
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8)))
	c2 = *D(p.Add(a, v(u(c))+312))
	if base.F64_lt(c1, c2) != 0 {
		goto z
	}
	W = az
A:
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = eg
	a8 = 8
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(W+a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+a8)), 0, 8))) = eh
	a9 = 16
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(W+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+a9)), 0, 8))) = ei
	goto a
v:
	cQ = *D(p.Add(a, v(u(c))+280))
	if base.F64_ge(z, cQ) != 0 {
		cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
		cS = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
		cT = *D(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8)))
		cU = *D(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8)))
		cV = Fn40146(m, cR, cS, cT, cU, l7)
		a = m.M
		b0 = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b0
		*D(p.Add(a, u(l0))) = cV
		goto a
	}
	a2 = c + 264
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	cY = *D(p.Add(a, u(a2)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	c0 = Fn40146(m, cW, cX, cY, cZ, l7)
	a = m.M
	b1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b1
	*D(p.Add(a, u(l0))) = c0
	goto a
w:
	ba = c + 216
	bb = c + 296
	bc = c + 288
	Fn33769(m, ba, bb, bc, c+280, c+272, l7)
	a = m.M
	Fn30048(m, c+176, bb, bc, c+264, c+256, l7)
	a = m.M
	ci = m.G0
	bd = 16
	aA = ci - bd
	m.G0 = aA
	cj = Fn29441(m, ba, c+304, aA+15)
	a = m.M
	m.G0 = aA + bd
	if cj == 0 {
		goto B
	}
	X = c + 360
	c3 = *D(p.Add(a, v(u(c))+296))
	aK = *D(p.Add(a, v(u(c))+288))
	c4 = *D(p.Add(a, v(u(c))+264))
	aL = *D(p.Add(a, v(u(c))+256))
	ck = 0
	cl = m.G0
	y = cl - 16
	m.G0 = y
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 1))) = b(ck)
	*J(p.Add(a, u(X))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = c4
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = c3
	be = base.F64_gt(aK, aL)
	if be != 0 {
		goto C
	}
	ad = aK
D:
	if be != 0 {
		goto E
	}
	ae = aL
F:
	bu = Fn29860(m, y+8, y)
	a = m.M
	cm = Fn40138(m, ad, ae, bu)
	a = m.M
	if cm == 0 {
		goto G
	}
	c5 = Fn40148(m, ad, ae, l7)
	a = m.M
	bv = c5
H:
	co = 1
	*B(p.Add(a, v(u(X))+8)) = b(co)
	*D(p.Add(a, u(X))) = bv
I:
	m.G0 = y + 16
	b2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b2
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))))
	if cp != 0 {
		goto J
	}
	bf = c + 176
K:
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	*D(p.Add(a, u(l0))) = c7
	goto a
x:
	aJ = d(1.5707963267948966)
	goto y
z:
	W = a3
	goto A
B:
	c8 = *D(p.Add(a, v(u(c))+184))
	c9 = *D(p.Add(a, v(u(c))+224))
	*D(p.Add(a, v(u(c))+168)) = base.F64_sub(c8, c9)
	cq = m.G0
	bg = 16
	aB = cq - bg
	m.G0 = aB
	cr = Fn29441(m, c+168, c+304, aB+15)
	a = m.M
	m.G0 = aB + bg
	if V&cr != 1 {
		goto h
	}
	bw = *D(p.Add(a, v(u(c))+256))
	aM = *D(p.Add(a, v(u(c))+272))
	aN = *D(p.Add(a, v(u(c))+288))
	bh = base.F64_lt(aM, aN)
	if bh != 0 {
		goto L
	}
	bx = aN
M:
	if base.F64_ge(bw, bx) == 0 {
		goto h
	}
	if bh != 0 {
		goto N
	}
	by = aM
O:
	if base.F64_le(bw, by) == 0 {
		goto h
	}
	b3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b3
	da = *D(p.Add(a, v(u(c))+304))
	*D(p.Add(a, u(l0))) = da
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b3
	goto a
G:
	cn = Fn40139(m, bu)
	a = m.M
	if cn == 0 {
		goto I
	}
	c6 = Fn40149(m, ad, ae, l7)
	a = m.M
	bv = c6
	goto H
C:
	ad = aL
	goto D
E:
	ae = aK
	goto F
J:
	bf = c + 360
	goto K
h:
	db = *D(p.Add(a, v(u(c))+176))
	O = *D(p.Add(a, v(u(c))+168))
	cs = m.G0
	C = cs - 16
	m.G0 = C
	aC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(O))>>32)) & 2147483647
	if 1072243195 < u(aC) {
		goto P
	}
	if u(aC) < 1044816030 {
		o = d(1)
		goto b
	}
	dc = Fn11982(m, O, d(0))
	a = m.M
	o = dc
b:
	m.G0 = C + 16
	dh = *D(p.Add(a, v(u(c))+216))
	if base.F64_lt(base.F64_div(base.F64_mul(db, o), dh), d(0)) == 0 {
		goto Q
	}
	di = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	dk = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	dl = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	dm = Fn40146(m, di, dj, dk, dl, l7)
	a = m.M
	b4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b4
	*D(p.Add(a, u(l0))) = dm
	goto a
L:
	bx = aM
	goto M
N:
	by = aN
	goto O
Q:
	Fn30048(m, c+128, c+280, c+272, c+264, c+256, l7)
	a = m.M
	dn = *D(p.Add(a, v(u(c))+128))
	do = *D(p.Add(a, v(u(c))+136))
	dp = *D(p.Add(a, v(u(c))+232))
	P = base.F64_add(base.F64_sub(do, dp), d(3.141592653589793))
	cu = m.G0
	E = cu - 16
	m.G0 = E
	aD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(P))>>32)) & 2147483647
	if 1072243195 < u(aD) {
		goto R
	}
	if u(aD) < 1044816030 {
		q = d(1)
		goto c
	}
	dq = Fn11982(m, P, d(0))
	a = m.M
	q = dq
c:
	m.G0 = E + 16
	dv = *D(p.Add(a, v(u(c))+216))
	if base.F64_lt(base.F64_div(base.F64_mul(dn, q), dv), d(0)) == 0 {
		goto S
	}
	dw = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
	dx = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8)))
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8)))
	dA = Fn40146(m, dw, dx, dy, dz, l7)
	a = m.M
	b5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b5
	*D(p.Add(a, u(l0))) = dA
	goto a
P:
	if !(u(aC) < 2146435072) {
		o = base.F64_sub(O, O)
		goto b
	}
	ct = Fn11984(m, O, C)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	ag = *D(p.Add(a, u(C)))
	switch ct & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	dd = Fn11982(m, ag, af)
	a = m.M
	o = dd
	goto b
V:
	dg = Fn11985(m, ag, af, 1)
	a = m.M
	o = dg
	goto b
U:
	df = Fn11982(m, ag, af)
	a = m.M
	o = base.F64_neg(df)
	goto b
T:
	de = Fn11985(m, ag, af, 1)
	a = m.M
	o = base.F64_neg(de)
	goto b
S:
	dB = *D(p.Add(a, v(u(c))+296))
	*D(p.Add(a, v(u(c))+112)) = dB
	dC = *D(p.Add(a, v(u(c))+288))
	*D(p.Add(a, v(u(c))+120)) = dC
	dD = *D(p.Add(a, v(u(c))+280))
	*D(p.Add(a, v(u(c))+96)) = dD
	dE = *D(p.Add(a, v(u(c))+272))
	*D(p.Add(a, v(u(c))+104)) = dE
	dF = *D(p.Add(a, v(u(c))+264))
	*D(p.Add(a, v(u(c))+80)) = dF
	dG = *D(p.Add(a, v(u(c))+256))
	*D(p.Add(a, v(u(c))+88)) = dG
	r = base.F64_div(base.F64_add(base.F64_add(bo, bo), cG), d(3))
	*D(p.Add(a, v(u(c))+72)) = r
	bi = c + 72
	cw = m.G0
	bj = 16
	Y = cw - bj
	m.G0 = Y
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = dH
	dI = Fn40150(m, Y+8, c+80, c+112, c+96)
	a = m.M
	bz = Fn11979(m, base.F64_sqrt(dI))
	a = m.M
	dJ = *D(p.Add(a, u(bi)))
	m.G0 = Y + bj
	*D(p.Add(a, v(u(c))+64)) = r
	dK = Fn40151(m, c+112, c+80)
	a = m.M
	bA = Fn11979(m, base.F64_sqrt(dK))
	a = m.M
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	Q = base.F64_div(base.F64_mul(dL, base.F64_add(bA, bA)), r)
	cx = m.G0
	F = cx - 16
	m.G0 = F
	aE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(Q))>>32)) & 2147483647
	if 1072243195 < u(aE) {
		goto W
	}
	if u(aE) < 1044816030 {
		s = d(1)
		goto d
	}
	dM = Fn11982(m, Q, d(0))
	a = m.M
	s = dM
d:
	m.G0 = F + 16
	R = base.F64_div(base.F64_mul(dJ, base.F64_add(bz, bz)), r)
	cz = m.G0
	G = cz - 16
	m.G0 = G
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(R))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto X
	}
	if u(aF) < 1044816030 {
		t = d(1)
		goto e
	}
	dR = Fn11982(m, R, d(0))
	a = m.M
	t = dR
e:
	m.G0 = G + 16
	k = base.F64_div(s, t)
	if base.F64_ge(k, d(1)) != 0 {
		aP = d(0)
		goto o
	}
	if base.F64_le(k, d(-1)) == 0 {
		goto Y
	}
	aP = base.F64_mul(r, d(3.141592653589793))
o:
	*D(p.Add(a, v(u(c))+56)) = aP
	cB = m.G0
	bk = 16
	aa = cB - bk
	m.G0 = aa
	Fn40152(m, aa, c+296, c+288, c+280, c+272)
	a = m.M
	dW = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	m.G0 = aa + bk
	*D(p.Add(a, v(u(c))+48)) = dW
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8))) = r
	H = c + 8
	b6 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8))) = b6
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = b6
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 8)))
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	aQ = Fn11986(m, bJ)
	a = m.M
	bK = Fn11986(m, bI)
	a = m.M
	aR = Fn11987(m, bI)
	a = m.M
	aS = Fn11981(m, aR, base.F64_mul(aQ, bK))
	a = m.M
	aT = Fn11987(m, bJ)
	a = m.M
	bL = Fn11981(m, base.F64_mul(bK, aT), base.F64_sqrt(base.F64_add(base.F64_mul(aQ, aQ), base.F64_mul(aR, base.F64_mul(aR, base.F64_mul(aT, aT))))))
	a = m.M
	ao = Fn11987(m, bL)
	a = m.M
	bM = base.F64_add(aS, base.F64_div(dY, dX))
	bN = Fn11987(m, bM)
	a = m.M
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	aU = Fn11986(m, bM)
	a = m.M
	d0 = Fn11981(m, base.F64_mul(bN, ao), aU)
	a = m.M
	d1 = Fn11987(m, aS)
	a = m.M
	d2 = Fn11986(m, aS)
	a = m.M
	d3 = Fn11981(m, base.F64_mul(ao, d1), d2)
	a = m.M
	ap = base.F64_sub(base.F64_add(dZ, d0), d3)
	*D(p.Add(a, u(H))) = ap
	aV = Fn11986(m, bL)
	a = m.M
	d4 = Fn11981(m, base.F64_mul(bN, aV), base.F64_sqrt(base.F64_add(base.F64_mul(aU, base.F64_mul(aU, base.F64_mul(aV, aV))), base.F64_mul(ao, ao))))
	a = m.M
	*D(p.Add(a, v(u(H))+8)) = d4
	if base.F64_gt(ap, d(3.141592653589793)) == 0 {
		goto Z
	}
	bO = d(-6.283185307179586)
aa:
	*D(p.Add(a, u(H))) = base.F64_add(ap, bO)
ab:
	bP = *D(p.Add(a, v(u(c))+296))
	bQ = *D(p.Add(a, v(u(c))+288))
	bR = *D(p.Add(a, v(u(c))+8))
	bS = *D(p.Add(a, v(u(c))+16))
	cC = m.G0
	f = cC - 96
	m.G0 = f
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8))) = bQ
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8))) = bP
	*D(p.Add(a, v(u(f))+72)) = bR
	*D(p.Add(a, v(u(f))+64)) = bS
	Fn40141(m, f+48, bP, bQ, bR, bS, l7)
	a = m.M
	cD = i(*B(p.Add(a, v(u(f))+56)))
	if cD != 1 {
		goto ac
	}
	d5 = *D(p.Add(a, v(u(f))+48))
	bT = d5
ad:
	m.G0 = f + 96
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(c+376)), 0, 8))) = av
	aG = c + 368
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = av
	*J(p.Add(a, v(u(c))+360)) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 8))) = 4607182418800017408
	*D(p.Add(a, v(u(c))+352)) = bT
	aH = 0
	bU = d(0)
	aq = d(-1)
ae:
	Fn40089(m, c+312, c+296, c+288, c+352, c+224, l7)
	a = m.M
	base.MemoryCopy(m, c+360, c+312, i(40))
	bl = c + 312
	bm = c + 360
	Fn30096(m, bl, bm, aG, c+280, c+272, l7)
	a = m.M
	d7 = *D(p.Add(a, v(u(c))+320))
	Fn40153(m, bl, bm, aG, c+264, c+256, l7)
	a = m.M
	d8 = *D(p.Add(a, v(u(c))+320))
	g = base.F64_sub(d8, d7)
	aW = *D(p.Add(a, v(u(c))+312))
	bV = *D(p.Add(a, v(u(c))+336))
	if base.F64_eq(bV, d(0)) != 0 {
		aX = bU
		goto af
	}
	d9 = *D(p.Add(a, v(u(c))+344))
	cE = m.G0
	I = cE - 16
	m.G0 = I
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto ag
	}
	if u(aI) < 1045430272 {
		w = g
		goto f
	}
	ea = Fn11985(m, g, d(0), 0)
	a = m.M
	w = ea
f:
	m.G0 = I + 16
	at = base.F64_mul(w, base.F64_div(d9, bV))
	if base.F64_lt(g, d(-3.9269908169872414)) == 0 {
		goto ah
	}
	T = base.F64_add(g, d(4.71238898038469))
	U = at
i:
	ef = *D(p.Add(a, v(u(c))+352))
	bW = d(0)
	if base.F64_ne(U, bW) != 0 {
		goto ai
	}
	bX = bW
aj:
	*D(p.Add(a, v(u(c))+352)) = base.F64_sub(ef, bX)
	aX = T
af:
	bn = base.F64_eq(aq, d(-1)) | base.F64_gt(aq, aW)
	if bn != 1 {
		goto j
	}
	if base.F64_eq(g, d(1.5707963267948966)) != 0 {
		goto j
	}
	if base.F64_eq(aX, d(0)) != 0 {
		goto j
	}
	if u(aH) < 100 {
		aH = aH + 1
		bU = aX
		aq = aW
		goto ae
	}
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	if bn != 0 {
		goto ak
	}
	bY = aq
al:
	*D(p.Add(a, u(l0))) = bY
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = 0
	goto a
R:
	if !(u(aD) < 2146435072) {
		q = base.F64_sub(P, P)
		goto c
	}
	cv = Fn11984(m, P, E)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	ai = *D(p.Add(a, u(E)))
	switch cv & 3 {
	default:
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	}
	dr = Fn11982(m, ai, ah)
	a = m.M
	q = dr
	goto c
ao:
	du = Fn11985(m, ai, ah, 1)
	a = m.M
	q = du
	goto c
an:
	dt = Fn11982(m, ai, ah)
	a = m.M
	q = base.F64_neg(dt)
	goto c
am:
	ds = Fn11985(m, ai, ah, 1)
	a = m.M
	q = base.F64_neg(ds)
	goto c
W:
	if !(u(aE) < 2146435072) {
		s = base.F64_sub(Q, Q)
		goto d
	}
	cy = Fn11984(m, Q, F)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ak = *D(p.Add(a, u(F)))
	switch cy & 3 {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	}
	dN = Fn11982(m, ak, aj)
	a = m.M
	s = dN
	goto d
ar:
	dQ = Fn11985(m, ak, aj, 1)
	a = m.M
	s = dQ
	goto d
aq:
	dP = Fn11982(m, ak, aj)
	a = m.M
	s = base.F64_neg(dP)
	goto d
ap:
	dO = Fn11985(m, ak, aj, 1)
	a = m.M
	s = base.F64_neg(dO)
	goto d
X:
	if !(u(aF) < 2146435072) {
		t = base.F64_sub(R, R)
		goto e
	}
	cA = Fn11984(m, R, G)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	am = *D(p.Add(a, u(G)))
	switch cA & 3 {
	default:
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	}
	dS = Fn11982(m, am, al)
	a = m.M
	t = dS
	goto e
au:
	dV = Fn11985(m, am, al, 1)
	a = m.M
	t = dV
	goto e
at:
	dU = Fn11982(m, am, al)
	a = m.M
	t = base.F64_neg(dU)
	goto e
as:
	dT = Fn11985(m, am, al, 1)
	a = m.M
	t = base.F64_neg(dT)
	goto e
Y:
	au = base.I64_reinterpret_f64(k)
	Z = base.I32_wrap_i64(j(v(au)>>32)) & 2147483647
	if u(Z) < 1072693248 {
		goto av
	}
	if Z+-1072693248|base.I32_wrap_i64(au) != 0 {
		goto aw
	}
	if -1 < au {
		goto ax
	}
	bB = d(3.141592653589793)
ay:
	S = bB
g:
	aP = base.F64_mul(r, S)
	goto o
av:
	if 1071644671 < u(Z) {
		goto az
	}
	if u(Z) < 1012924417 {
		bH = d(1.5707963267948966)
		goto p
	}
	n = base.F64_mul(k, k)
	S = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(k, base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), k), d(1.5707963267948966))
	goto g
aw:
	S = base.F64_div(d(0), base.F64_sub(k, k))
	goto g
ax:
	bB = d(0)
	goto ay
p:
	S = bH
	goto g
az:
	if !(-1 < au) {
		bC = d(1)
		l = base.F64_mul(base.F64_add(k, bC), d(0.5))
		bD = base.F64_sqrt(l)
		bE = base.F64_sub(d(1.5707963267948966), base.F64_add(bD, base.F64_add(base.F64_mul(bD, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bC))), d(-6.123233995736766e-17))))
		S = base.F64_add(bE, bE)
		goto g
	}
	bF = d(1)
	h = base.F64_mul(base.F64_sub(bF, k), d(0.5))
	aO = base.F64_sqrt(h)
	an = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aO) & -4294967296)
	bG = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bF)), aO), base.F64_div(base.F64_sub(h, base.F64_mul(an, an)), base.F64_add(aO, an))), an)
	bH = base.F64_add(bG, bG)
	goto p
Z:
	if base.F64_le(ap, d(-3.141592653589793)) == 0 {
		goto ab
	}
	bO = d(6.283185307179586)
	goto aa
ac:
	Fn30067(m, f+8, f+88, f+80, f+72, f+64, l7)
	a = m.M
	d6 = *D(p.Add(a, v(u(f))+8))
	bT = d6
	goto ad
ag:
	if !(u(aI) < 2146435072) {
		w = base.F64_sub(g, g)
		goto f
	}
	cF = Fn11984(m, g, I)
	a = m.M
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	as = *D(p.Add(a, u(I)))
	switch cF & 3 {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	}
	eb = Fn11985(m, as, ar, 1)
	a = m.M
	w = eb
	goto f
aC:
	ee = Fn11982(m, as, ar)
	a = m.M
	w = base.F64_neg(ee)
	goto f
aB:
	ed = Fn11985(m, as, ar, 1)
	a = m.M
	w = base.F64_neg(ed)
	goto f
aA:
	ec = Fn11982(m, as, ar)
	a = m.M
	w = ec
	goto f
ah:
	if base.F64_gt(g, d(3.9269908169872414)) != 0 {
		T = base.F64_sub(d(4.71238898038469), g)
		U = base.F64_neg(at)
		goto i
	}
	if base.F64_lt(g, d(0)) == 0 {
		goto aD
	}
	if base.F64_gt(g, d(-2.356194490192345)) != 0 {
		T = base.F64_sub(d(-1.5707963267948966), g)
		U = base.F64_neg(at)
		goto i
	}
aD:
	T = base.F64_add(g, d(-1.5707963267948966))
	U = at
	goto i
ai:
	bX = base.F64_div(T, U)
	goto aj
ak:
	bY = aW
	goto al
}
func Fn43550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, aH, c, aI, Y, aJ, Z, aK, aL, aM, z, aa, aN, aO, g, aP i
	var t, aQ, aR, aS, aT, ab, aU, H, aV, ac, aW, aX, aY, aZ, a0, a1 i
	var a2, ad, ae, o, af, q, ag, ah, a3, ai, a4, aj, ak, al, w, a5 i
	var l, a6, a7, am, a8, an, ao, a9, ap, A, ba, aq, bb, bc, bd, be i
	var bf, n, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, x, br, f i
	var bs, C, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, ar i
	var bG, bH, as, K, bI, bJ, bK, bL, bM, at, bN, bO, au, L, bP, bQ i
	var bR, bS, bT, y, bU, bV, bW, bX, bY, d, bZ, b0, b1, e, b2, av i
	var N, aw, b3, b4, b5, b6, b7, b8, b9, h, ca, r, cb, O, ax, ay i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, az, cm, cn, aA, P, co i
	var D, cp, cq, cr, cs, ct, cu, cv, cw, aB, cx, cy, cz, cA, cB, aC i
	var cC, cD, cE, cF, cG, cH, aD, cI, cJ, Q, cK, cL, cM, E, cN, R i
	var cO, cP, aE, cQ, cR, aF, T, V, cS, cT, aG i
	var F, cU, cV, cW, G, cX, cY, cZ, W, c0, s, c1, c2, c3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aV, aZ, a1, bw, bE, bJ, bL, bP, bR, b3, b6, ck, cG, cO, cT
	X = 0
	aH = m.G0
	c = aH - 656
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = X
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(18379848), 4)))))
	if aI == 1 {
		aG = 2
		goto k
	}
	Y = 18377356
	aJ = i(*B(p.Add(a, base.MemoryEA(m, 18377356, 0, 1))))
	if aJ&15 != 0 {
		goto q
	}
	Z = 0
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Y, i(4), 4))), base.Ui32(Z), base.Ui32(i(10))))
	if aK == Z {
		goto r
	}
q:
	aL = Fn9547(m, Y, 0)
	a = m.M
r:
	Fn43713(m, c+176, 18376512, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = c + 180
	aa = 3
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if aN == 0 {
		V = aa
		goto f
	}
	aO = *I(p.Add(a, v(u(c))+176))
	if aO != -1 {
		V = aa
		goto f
	}
	g = Fn44939(m, c+112, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = F
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 1))) = b(t)
	*I(p.Add(a, v(u(c))+48)) = g
	*I(p.Add(a, v(u(c))+44)) = t
	*I(p.Add(a, v(u(c))+16)) = t
	*J(p.Add(a, v(u(c))+56)) = F
	*J(p.Add(a, v(u(c))+104)) = F
	*J(p.Add(a, v(u(c))+92)) = F
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+52)) = aQ
	aR = Fn44906(m, c+16, l1, t, t)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		R = 3
		goto g
	}
	aT = 0
	ab = *I(p.Add(a, k[20]))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 104, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 4))) = H
	aV = Fn9563(m, H+4, aT)
	a = m.M
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = 2
	aW = Fn44930(m, ab+72, c+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto s
	}
	a1 = Fn20357(m, c+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aW == 0 {
		R = ac
		goto g
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	ad = *I(p.Add(a, v(u(c))+184))
	ae = c + 4
	*I(p.Add(a, v(u(c))+8)) = ae
	*I(p.Add(a, v(u(c))+4)) = ae
	if ad == z {
		goto l
	}
	o = ad
	af = z
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if o == q {
		goto l
	}
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = cW
	ag = 16
	ah = o + ag
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = q + ag
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ah))) = a4
	*J(p.Add(a, v(u(q))+8)) = cV
	*I(p.Add(a, u(ai))) = a3
	aj = *I(p.Add(a, v(u(o))+4))
	if aj != q {
		o = aj
		af = q
		goto t
	}
l:
	ak = c + 184
u:
	al = 3
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if w == z {
		E = al
		goto e
	}
	a5 = i(*B(p.Add(a, k[21])))
	l = Fn43551(m, c+352, a5, -1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	am = w + 8
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 19, 1))))
	if a8 < 0 {
		goto v
	}
	an = am
w:
	ao = Fn43552(m, l, an, 0, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if ao != 0 {
		goto m
	}
	ap = 0
	A = Fn43553(m, c+4, ap, ap, am)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aq
	*I(p.Add(a, u(A))) = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = A
	*I(p.Add(a, v(u(c))+8)) = A
	bb = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = bb + 1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 24, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	n = be
x:
	if n == 0 {
		goto h
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi == 35 {
		goto y
	}
	bk = *I(p.Add(a, u(n)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 40, 4)))
	m.T0[bl].(func(*base.Module, i))(m, n)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	bn = *I(p.Add(a, u(l)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 24, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	n = bp
	goto x
k:
	m.G0 = c + 656
	return aG
f:
	Fn43557(m, z)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	cT = Fn9550(m, 18377356)
	a = m.M
	aG = V
	goto k
g:
	cO = Fn44910(m, c+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	aE = 0
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	Fn44942(m, g+48, cQ)
	a = m.M
	cR = *I(p.Add(a, v(u(g))+32))
	Fn44947(m, g+20, cR)
	a = m.M
	aF = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = aE
	if aF == aE {
		goto z
	}
	Fn9058(m, aF)
	a = m.M
z:
	T = *I(p.Add(a, v(u(g))+4))
	if T == 0 {
		goto A
	}
	*I(p.Add(a, v(u(g))+8)) = T
	Fn9058(m, T)
	a = m.M
A:
	V = R
	goto f
e:
	Fn43557(m, c+4)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	R = E
	goto g
n:
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 363, 1))))
	if -1 < cK {
		E = Q
		goto e
	}
	cL = *I(p.Add(a, v(u(c))+352))
	cM = *I(p.Add(a, v(u(c))+360))
	Fn9018(m, cL, cM&2147483647)
	a = m.M
	E = Q
	goto e
B:
	*I(p.Add(a, u(l0))) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = d
	Q = 0
	goto n
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aY = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = Fn20357(m, c+352)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto a
C:
	bR = Fn43554(m, l)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(c))+12))
	if ao|base.B2i32(bT == 0) != 0 {
		E = al
		goto e
	}
	y = *I(p.Add(a, v(u(c))+8))
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 19, 1))))
	if bU < 0 {
		goto D
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 4))) = bV
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8)))
	*J(p.Add(a, v(u(c))+352)) = cZ
E:
	d = Fn9012(m, 928)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	b0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = b0
	b1 = i(*B(p.Add(a, k[21])))
	e = Fn9012(m, 288)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = W
	av = 0
	*I(p.Add(a, v(u(e))+4)) = av
	*I(p.Add(a, u(e))) = 10996144
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4))) = av
	*J(p.Add(a, v(u(e))+72)) = 4294967295
	*I(p.Add(a, v(u(e))+40)) = 11000552
	*I(p.Add(a, v(u(e))+8)) = 11000240
	N = e + 4
	*I(p.Add(a, v(u(e))+12)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = W
	*I(p.Add(a, v(u(e))+84)) = e + 40
	*I(p.Add(a, v(u(e))+80)) = N
	aw = e + 8
	*I(p.Add(a, v(u(e))+68)) = aw
	*I(p.Add(a, v(u(e))+64)) = N
	b3 = Fn52582(m, e+96, 4, 17818768)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 280, 8))) = 0
	*I(p.Add(a, v(u(e))+276)) = 9359917
	*B(p.Add(a, v(u(e))+272)) = b(b1)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	b8 = Fn52582(m, d+16, 4, 17818768)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	h = Fn44939(m, d+192, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = h
	r = 0
	*I(p.Add(a, v(u(d))+284)) = r
	*I(p.Add(a, v(u(d))+256)) = r
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 8))) = s
	*J(p.Add(a, v(u(d))+332)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 924, 4))) = r
	*J(p.Add(a, v(u(d))+916)) = s
	*B(p.Add(a, v(u(d))+368)) = b(r)
	*J(p.Add(a, v(u(d))+360)) = s
	*I(p.Add(a, v(u(d))+352)) = r
	cb = *I(p.Add(a, k[22]))
	*I(p.Add(a, v(u(d))+292)) = cb
	*J(p.Add(a, base.MemoryEA(m, v(u(d+304)), 0, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(d+340)), 0, 1))) = b(r)
	O = d + 376
	base.MemoryFill(m, O, i(0), i(537))
	ax = *I(p.Add(a, v(u(d))+12))
	if ax == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 88, 4))) = d
	ay = d + 256
	cc = Fn44920(m, ay, c+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto o
	}
	if cc != 0 {
		goto G
	}
	ce = 1
	*B(p.Add(a, v(u(d))+368)) = b(ce)
G:
	cf = m.G1
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf+384)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 6208, 4)))
	*I(p.Add(a, v(u(d))+924)) = ch
	Fn43689(m, 18376512, O)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto o
	}
	cu = i(*B(p.Add(a, v(u(d))+368)))
	if cu != 1 {
		goto j
	}
	cv = *I(p.Add(a, v(u(c))+352))
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 363, 1))))
	if cw < 0 {
		goto H
	}
	aB = c + 352
I:
	cx = Fn43631(m, 18376512, O, aB, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto j
	}
	cz = *I(p.Add(a, v(u(d))+12))
	cA = *I(p.Add(a, v(u(c))+352))
	cB = i(*S(p.Add(a, v(u(c))+363)))
	if cB < 0 {
		goto J
	}
	aC = c + 352
K:
	cC = Fn43555(m, cz, aC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto L
	}
j:
	cE = Fn43556(m, d)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn9018(m, cE, 928)
	a = m.M
	Q = 3
	goto n
m:
	goto C
h:
	bP = Fn43554(m, l)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ak = w + 4
	goto u
M:
	bL = Fn44910(m, c+192)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	at = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	Fn44942(m, f+48, bN)
	a = m.M
	bO = *I(p.Add(a, v(u(f))+32))
	Fn44947(m, f+20, bO)
	a = m.M
	au = *I(p.Add(a, v(u(f))+20))
	*I(p.Add(a, v(u(f))+20)) = at
	if au == at {
		goto N
	}
	Fn9058(m, au)
	a = m.M
N:
	L = *I(p.Add(a, v(u(f))+4))
	if L == 0 {
		goto O
	}
	*I(p.Add(a, v(u(f))+8)) = L
	Fn9058(m, L)
	a = m.M
O:
	if bB != 0 {
		goto m
	}
	goto h
b:
	bI = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn43554(m, l)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto a
v:
	an = a7
	goto w
y:
	x = Fn8999(m, n, 11011604, 11011644, 104)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	f = Fn44939(m, c+288, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = G
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+276)), 0, 1))) = b(C)
	*I(p.Add(a, v(u(c))+224)) = f
	*I(p.Add(a, v(u(c))+220)) = C
	*I(p.Add(a, v(u(c))+192)) = C
	*J(p.Add(a, v(u(c))+280)) = G
	bt = *I(p.Add(a, k[22]))
	*I(p.Add(a, v(u(c))+228)) = bt
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = C
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	bv = *I(p.Add(a, v(u(x))+92))
	bw = Fn44935(m, c+192, bu, bv, c+652)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto p
	}
	by = *I(p.Add(a, u(x)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	m.T0[bz].(func(*base.Module, i))(m, x)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	bB = Fn44930(m, c+192, c+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto p
	}
	goto M
c:
	return 0
p:
	bD = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = Fn44910(m, c+192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	ar = 0
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	Fn44942(m, f+48, bG)
	a = m.M
	bH = *I(p.Add(a, v(u(f))+32))
	Fn44947(m, f+20, bH)
	a = m.M
	as = *I(p.Add(a, v(u(f))+20))
	*I(p.Add(a, v(u(f))+20)) = ar
	if as == ar {
		goto P
	}
	Fn9058(m, as)
	a = m.M
P:
	K = *I(p.Add(a, v(u(f))+4))
	if K == 0 {
		goto Q
	}
	*I(p.Add(a, v(u(f))+8)) = K
	Fn9058(m, K)
	a = m.M
Q:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto b
D:
	bW = *I(p.Add(a, v(u(y))+8))
	bX = *I(p.Add(a, v(u(y))+12))
	Fn7948(m, c+352, bW, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto E
L:
	cG = Fn9696(m, d, c+352)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aD = Fn9012(m, 4)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto B
d:
	cq = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < cr {
		goto R
	}
	cs = *I(p.Add(a, u(d)))
	ct = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
F:
	b5 = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = Fn43955(m, aw)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	Fn9018(m, e, 288)
	a = m.M
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto d
i:
	co = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4))) = 11147356
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	if D == 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4))) = D
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	Fn9018(m, D, cp-D)
	a = m.M
S:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto d
o:
	cj = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ck = Fn44910(m, ay)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto i
	}
	az = 0
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	Fn44942(m, h+48, cm)
	a = m.M
	cn = *I(p.Add(a, v(u(h))+32))
	Fn44947(m, h+20, cn)
	a = m.M
	aA = *I(p.Add(a, v(u(h))+20))
	*I(p.Add(a, v(u(h))+20)) = az
	if aA == az {
		goto T
	}
	Fn9058(m, aA)
	a = m.M
T:
	P = *I(p.Add(a, v(u(h))+4))
	if P == 0 {
		goto U
	}
	*I(p.Add(a, v(u(h))+8)) = P
	Fn9058(m, P)
	a = m.M
U:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto i
H:
	aB = cv
	goto I
J:
	aC = cA
	goto K
}
func Fn48193(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, c, L, d, R, T, U, V, W, X, Y, Z, aa, f, ab, g i
	var ac, P, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h, ao, k i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l, aB, n, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, o, aO, q, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, r, a1, s, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, t, be, w, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, bq, x, br, y, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, bC, bD, z, bE, A, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, C, bR, D, bS, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, E, b4, b5, b6, b7, b8, b9, ca, F, cb, cc i
	var cd, ce, cf, cg, ch, G, ci, N, cj, ck, cl, cm, cn, co, H, cp i
	var cq, cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, cB, cC, e, cD i
	var cE, cF, cG, cH, cI, cJ, cK i
	var O, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ j
	var c0, c1, c2, c3, c4, c5, c6, c7, c8 j
	_, _ = U, Z
	Q = m.G0
	c = Q - 32
	m.G0 = c
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = O
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	L = l0 + 44
	base.MemoryFill(m, L, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11038300
	d = l0 + 4
	R = Fn46607(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12400(m, l0+8, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(W)
	X = Fn48030(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn12400(m, l0+68, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Fn11138(m, c+20, 811811)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = Fn11138(m, c+8, 1425751)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	P = 0
	Fn48023(m, d, P, f, g, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, u(g)))
	Fn9058(m, al)
	a = m.M
l:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < am {
		goto m
	}
	an = *I(p.Add(a, u(f)))
	Fn9058(m, an)
	a = m.M
m:
	h = Fn11138(m, c+20, 768150)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = Fn11138(m, c+8, 1425720)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	Fn48023(m, d, 1, h, k, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto n
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ax {
		goto o
	}
	ay = *I(p.Add(a, u(k)))
	Fn9058(m, ay)
	a = m.M
o:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto p
	}
	aA = *I(p.Add(a, u(h)))
	Fn9058(m, aA)
	a = m.M
p:
	l = Fn11138(m, c+20, 946764)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = Fn11138(m, c+8, 228598)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	Fn48023(m, d, 2, l, n, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto q
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aK {
		goto r
	}
	aL = *I(p.Add(a, u(n)))
	Fn9058(m, aL)
	a = m.M
r:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aM {
		goto s
	}
	aN = *I(p.Add(a, u(l)))
	Fn9058(m, aN)
	a = m.M
s:
	o = Fn11138(m, c+20, 768235)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = Fn11138(m, c+8, 61782)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	Fn48023(m, d, 3, o, q, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto t
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aX {
		goto u
	}
	aY = *I(p.Add(a, u(q)))
	Fn9058(m, aY)
	a = m.M
u:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aZ {
		goto v
	}
	a0 = *I(p.Add(a, u(o)))
	Fn9058(m, a0)
	a = m.M
v:
	r = Fn11138(m, c+20, 895551)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = Fn11138(m, c+8, 1492359)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	Fn48023(m, d, 4, r, s, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto w
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < ba {
		goto x
	}
	bb = *I(p.Add(a, u(s)))
	Fn9058(m, bb)
	a = m.M
x:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bc {
		goto y
	}
	bd = *I(p.Add(a, u(r)))
	Fn9058(m, bd)
	a = m.M
y:
	t = Fn11138(m, c+20, 1011877)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = Fn11138(m, c+8, 535533)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto g
	}
	Fn48023(m, d, 5, t, w, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto z
	}
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bn {
		goto A
	}
	bo = *I(p.Add(a, u(w)))
	Fn9058(m, bo)
	a = m.M
A:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bp {
		goto B
	}
	bq = *I(p.Add(a, u(t)))
	Fn9058(m, bq)
	a = m.M
B:
	x = Fn11138(m, c+20, 930565)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	y = Fn11138(m, c+8, 404733)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto h
	}
	Fn48023(m, d, 6, x, y, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto C
	}
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bA {
		goto D
	}
	bB = *I(p.Add(a, u(y)))
	Fn9058(m, bB)
	a = m.M
D:
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bC {
		goto E
	}
	bD = *I(p.Add(a, u(x)))
	Fn9058(m, bD)
	a = m.M
E:
	z = Fn11138(m, c+20, 924160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	A = Fn11138(m, c+8, 43253)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto i
	}
	Fn48023(m, d, 7, z, A, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto F
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bN {
		goto G
	}
	bO = *I(p.Add(a, u(A)))
	Fn9058(m, bO)
	a = m.M
G:
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bP {
		goto H
	}
	bQ = *I(p.Add(a, u(z)))
	Fn9058(m, bQ)
	a = m.M
H:
	C = Fn11138(m, c+20, 940695)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	D = Fn11138(m, c+8, 1473825)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto j
	}
	Fn48023(m, d, 8, C, D, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto I
	}
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b0 {
		goto J
	}
	b1 = *I(p.Add(a, u(D)))
	Fn9058(m, b1)
	a = m.M
J:
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < b2 {
		goto K
	}
	b3 = *I(p.Add(a, u(C)))
	Fn9058(m, b3)
	a = m.M
K:
	E = Fn11138(m, c+20, 241490)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn25388(m, L, E)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto L
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b9 {
		goto M
	}
	ca = *I(p.Add(a, u(E)))
	Fn9058(m, ca)
	a = m.M
M:
	F = Fn11138(m, c+20, 61124)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn25388(m, L, F)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto N
	}
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cg {
		goto O
	}
	ch = *I(p.Add(a, u(F)))
	Fn9058(m, ch)
	a = m.M
O:
	G = Fn11138(m, c+20, 1082429)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	N = l0 + 56
	Fn25388(m, N, G)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto P
	}
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cn {
		goto Q
	}
	co = *I(p.Add(a, u(G)))
	Fn9058(m, co)
	a = m.M
Q:
	H = Fn11138(m, c+20, 1494526)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn25388(m, N, H)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto R
	}
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cu {
		goto S
	}
	cv = *I(p.Add(a, u(H)))
	Fn9058(m, cv)
	a = m.M
S:
	K = Fn11138(m, c+20, 912074)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn25388(m, N, K)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto T
	}
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cJ {
		goto U
	}
	cK = *I(p.Add(a, u(K)))
	Fn9058(m, cK)
	a = m.M
U:
	m.G0 = c + 32
	return l0
a:
	cB = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11038348
	cC = m.G0
	e = cC - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11028624
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 75, 1))))
	if -1 < cD {
		goto V
	}
	cE = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, cE)
	a = m.M
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 44
	Fn23093(m, e+12)
	a = m.M
	cF = *I(p.Add(a, v(u(d))+32))
	Fn46651(m, l0+32, cF)
	a = m.M
	cG = *I(p.Add(a, v(u(d))+20))
	Fn46652(m, l0+20, cG)
	a = m.M
	*I(p.Add(a, u(d))) = 11028864
	cH = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < cH {
		goto W
	}
	cI = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, cI)
	a = m.M
W:
	m.G0 = e + 16
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	return 0
b:
	ah = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ai {
		goto X
	}
	aj = *I(p.Add(a, u(f)))
	Fn9058(m, aj)
	a = m.M
X:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
k:
	ae = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < af {
		goto Y
	}
	ag = *I(p.Add(a, u(g)))
	Fn9058(m, ag)
	a = m.M
Y:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto b
c:
	au = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto Z
	}
	aw = *I(p.Add(a, u(h)))
	Fn9058(m, aw)
	a = m.M
Z:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
n:
	ar = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < as {
		goto aa
	}
	at = *I(p.Add(a, u(k)))
	Fn9058(m, at)
	a = m.M
aa:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto c
d:
	aH = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto ab
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
ab:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
q:
	aE = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aF {
		goto ac
	}
	aG = *I(p.Add(a, u(n)))
	Fn9058(m, aG)
	a = m.M
ac:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto d
e:
	aU = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aV {
		goto ad
	}
	aW = *I(p.Add(a, u(o)))
	Fn9058(m, aW)
	a = m.M
ad:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
t:
	aR = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aS {
		goto ae
	}
	aT = *I(p.Add(a, u(q)))
	Fn9058(m, aT)
	a = m.M
ae:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto e
f:
	a7 = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a8 {
		goto af
	}
	a9 = *I(p.Add(a, u(r)))
	Fn9058(m, a9)
	a = m.M
af:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto a
w:
	a4 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a5 {
		goto ag
	}
	a6 = *I(p.Add(a, u(s)))
	Fn9058(m, a6)
	a = m.M
ag:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto f
g:
	bk = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bl {
		goto ah
	}
	bm = *I(p.Add(a, u(t)))
	Fn9058(m, bm)
	a = m.M
ah:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
z:
	bh = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bi {
		goto ai
	}
	bj = *I(p.Add(a, u(w)))
	Fn9058(m, bj)
	a = m.M
ai:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto g
h:
	bx = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < by {
		goto aj
	}
	bz = *I(p.Add(a, u(x)))
	Fn9058(m, bz)
	a = m.M
aj:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto a
C:
	bu = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bv {
		goto ak
	}
	bw = *I(p.Add(a, u(y)))
	Fn9058(m, bw)
	a = m.M
ak:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto h
i:
	bK = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bL {
		goto al
	}
	bM = *I(p.Add(a, u(z)))
	Fn9058(m, bM)
	a = m.M
al:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
F:
	bH = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bI {
		goto am
	}
	bJ = *I(p.Add(a, u(A)))
	Fn9058(m, bJ)
	a = m.M
am:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto i
j:
	bX = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bY {
		goto an
	}
	bZ = *I(p.Add(a, u(C)))
	Fn9058(m, bZ)
	a = m.M
an:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto a
I:
	bU = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bV {
		goto ao
	}
	bW = *I(p.Add(a, u(D)))
	Fn9058(m, bW)
	a = m.M
ao:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto j
L:
	b6 = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b7 {
		goto ap
	}
	b8 = *I(p.Add(a, u(E)))
	Fn9058(m, b8)
	a = m.M
ap:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
N:
	cd = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < ce {
		goto aq
	}
	cf = *I(p.Add(a, u(F)))
	Fn9058(m, cf)
	a = m.M
aq:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
P:
	ck = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cl {
		goto ar
	}
	cm = *I(p.Add(a, u(G)))
	Fn9058(m, cm)
	a = m.M
ar:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
R:
	cr = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cs {
		goto as
	}
	ct = *I(p.Add(a, u(H)))
	Fn9058(m, ct)
	a = m.M
as:
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
T:
	cy = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cz {
		goto at
	}
	cA = *I(p.Add(a, u(K)))
	Fn9058(m, cA)
	a = m.M
at:
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
}
func Fn48286(m *base.Module) {
	a := m.M
	var T, U, c, f, V, L, W, X, Y, d, Z, h, e, aa, ab, l i
	var ac, ad, N, n, ae, af, O, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, o, aw, ax, P, q, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, r, aQ i
	var aR, Q, s, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, t, ba, w, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, x, bn, y, bo, bp, bq, br, bs, bt, bu, bv, bw i
	var bx, by, bz, z, bA, A, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, C, bN, bO, bP, bQ, bR, bS, bT, D, bU, bV, bW, bX, bY i
	var bZ, b0, E, b1, b2, b3, b4, b5, b6, b7, F, b8, b9, ca, cb, cc i
	var cd, ce, G, cf, R, cg, ch, ci, cj, ck, cl, H, cm, cn, co, cp i
	var cq, cr, cs, g, ct, cu, cv, cw, cx, cy, cz, cA i
	var cB, cC, cD, K, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP j
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ j
	_, _ = X, aa
	T = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	f = Fn11139(m, 18389276, 32, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389276, 4))) = f
	L = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389280, 8))) = -9223371899415822308
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))) = b(L)
	cB = *J(p.Add(a, k[23]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = cB
	cC = *J(p.Add(a, k[24]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = cC
	W = *I(p.Add(a, k[25]))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = W
	cD = *J(p.Add(a, k[26]))
	*J(p.Add(a, u(f))) = cD
	X = Fn9255(m, 19475, L, 1024)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = Fn9012(m, 84)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = K
	*I(p.Add(a, v(u(d))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(d))+20)) = d + 24
	*I(p.Add(a, v(u(d))+32)) = d + 36
	h = d + 44
	base.MemoryFill(m, h, i(0), i(38))
	*I(p.Add(a, u(d))) = 11040440
	e = d + 4
	aa = Fn12400(m, d+8, 18389276)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = Fn11138(m, c+36, 895344)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, k[27]))
	if ad != 0 {
		goto l
	}
	N = 9359917
m:
	n = Fn11138(m, c+12, N)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	Fn48047(m, c+24, 405052, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	O = 0
	Fn48023(m, e, O, l, c+24, O)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aq {
		goto o
	}
	ar = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ar)
	a = m.M
o:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < as {
		goto p
	}
	at = *I(p.Add(a, u(n)))
	Fn9058(m, at)
	a = m.M
p:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < au {
		goto q
	}
	av = *I(p.Add(a, u(l)))
	Fn9058(m, av)
	a = m.M
q:
	o = Fn11138(m, c+36, 1011216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, k[27]))
	if ax != 0 {
		goto r
	}
	P = 9359917
s:
	q = Fn11138(m, c+12, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	Fn48047(m, c+24, 405256, q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	Fn48023(m, e, 1, o, c+24, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto t
	}
	aK = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aK {
		goto u
	}
	aL = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aL)
	a = m.M
u:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aM {
		goto v
	}
	aN = *I(p.Add(a, u(q)))
	Fn9058(m, aN)
	a = m.M
v:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aO {
		goto w
	}
	aP = *I(p.Add(a, u(o)))
	Fn9058(m, aP)
	a = m.M
w:
	r = Fn11138(m, c+36, 930565)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, k[27]))
	if aR != 0 {
		goto x
	}
	Q = 9359917
y:
	s = Fn11138(m, c+12, Q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto g
	}
	Fn48047(m, c+24, 405247, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto h
	}
	Fn48023(m, e, 3, r, c+24, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto z
	}
	a4 = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < a4 {
		goto A
	}
	a5 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, a5)
	a = m.M
A:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto B
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
B:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a8 {
		goto C
	}
	a9 = *I(p.Add(a, u(r)))
	Fn9058(m, a9)
	a = m.M
C:
	t = Fn11138(m, c+36, 928345)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = Fn11138(m, c+24, 404997)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto i
	}
	Fn48023(m, e, 2, t, w, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto D
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bj {
		goto E
	}
	bk = *I(p.Add(a, u(w)))
	Fn9058(m, bk)
	a = m.M
E:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bl {
		goto F
	}
	bm = *I(p.Add(a, u(t)))
	Fn9058(m, bm)
	a = m.M
F:
	x = Fn11138(m, c+36, 914071)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = Fn11138(m, c+24, 373034)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto j
	}
	Fn48023(m, e, 4, x, y, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto G
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bw {
		goto H
	}
	bx = *I(p.Add(a, u(y)))
	Fn9058(m, bx)
	a = m.M
H:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < by {
		goto I
	}
	bz = *I(p.Add(a, u(x)))
	Fn9058(m, bz)
	a = m.M
I:
	z = Fn11138(m, c+36, 914038)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	A = Fn11138(m, c+24, 372941)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto k
	}
	Fn48023(m, e, 5, z, A, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto J
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bJ {
		goto K
	}
	bK = *I(p.Add(a, u(A)))
	Fn9058(m, bK)
	a = m.M
K:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bL {
		goto L
	}
	bM = *I(p.Add(a, u(z)))
	Fn9058(m, bM)
	a = m.M
L:
	C = Fn11138(m, c+36, 38738)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn25388(m, h, C)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto M
	}
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bS {
		goto N
	}
	bT = *I(p.Add(a, u(C)))
	Fn9058(m, bT)
	a = m.M
N:
	D = Fn11138(m, c+36, 458512)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn25388(m, h, D)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto O
	}
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bZ {
		goto P
	}
	b0 = *I(p.Add(a, u(D)))
	Fn9058(m, b0)
	a = m.M
P:
	E = Fn11138(m, c+36, 458956)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn25388(m, h, E)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto Q
	}
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b6 {
		goto R
	}
	b7 = *I(p.Add(a, u(E)))
	Fn9058(m, b7)
	a = m.M
R:
	F = Fn11138(m, c+36, 455897)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn25388(m, h, F)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto S
	}
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cd {
		goto T
	}
	ce = *I(p.Add(a, u(F)))
	Fn9058(m, ce)
	a = m.M
T:
	G = Fn11138(m, c+36, 1433145)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	R = d + 56
	Fn25388(m, R, G)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto U
	}
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ck {
		goto V
	}
	cl = *I(p.Add(a, u(G)))
	Fn9058(m, cl)
	a = m.M
V:
	H = Fn11138(m, c+36, 1417925)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn25388(m, R, H)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto W
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cz {
		goto X
	}
	cA = *I(p.Add(a, u(H)))
	Fn9058(m, cA)
	a = m.M
X:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389288, 4))) = d
	m.G0 = c + 48
	return
b:
	return
a:
	cr = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11040488
	cs = m.G0
	g = cs - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11028624
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 75, 1))))
	if -1 < ct {
		goto Y
	}
	cu = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, cu)
	a = m.M
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = d + 56
	Fn23093(m, g+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d + 44
	Fn23093(m, g+12)
	a = m.M
	cv = *I(p.Add(a, v(u(e))+32))
	Fn46651(m, d+32, cv)
	a = m.M
	cw = *I(p.Add(a, v(u(e))+20))
	Fn46652(m, d+20, cw)
	a = m.M
	*I(p.Add(a, u(e))) = 11028864
	cx = i(*S(p.Add(a, v(u(e))+15)))
	if -1 < cx {
		goto Z
	}
	cy = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, cy)
	a = m.M
Z:
	m.G0 = g + 16
	Fn9018(m, d, 84)
	a = m.M
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto b
c:
	an = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ao {
		goto aa
	}
	ap = *I(p.Add(a, u(l)))
	Fn9058(m, ap)
	a = m.M
aa:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
l:
	N = 323968
	goto m
d:
	ak = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < al {
		goto ab
	}
	am = *I(p.Add(a, u(n)))
	Fn9058(m, am)
	a = m.M
ab:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto c
n:
	ah = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ai {
		goto ac
	}
	aj = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aj)
	a = m.M
ac:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto d
e:
	aH = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto ad
	}
	aJ = *I(p.Add(a, u(o)))
	Fn9058(m, aJ)
	a = m.M
ad:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
r:
	P = 323968
	goto s
f:
	aE = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aF {
		goto ae
	}
	aG = *I(p.Add(a, u(q)))
	Fn9058(m, aG)
	a = m.M
ae:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto e
t:
	aB = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aC {
		goto af
	}
	aD = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aD)
	a = m.M
af:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto f
g:
	a1 = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a2 {
		goto ag
	}
	a3 = *I(p.Add(a, u(r)))
	Fn9058(m, a3)
	a = m.M
ag:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
x:
	Q = 323968
	goto y
h:
	aY = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aZ {
		goto ah
	}
	a0 = *I(p.Add(a, u(s)))
	Fn9058(m, a0)
	a = m.M
ah:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto g
z:
	aV = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aW {
		goto ai
	}
	aX = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aX)
	a = m.M
ai:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto h
i:
	bg = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bh {
		goto aj
	}
	bi = *I(p.Add(a, u(t)))
	Fn9058(m, bi)
	a = m.M
aj:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
D:
	bd = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < be {
		goto ak
	}
	bf = *I(p.Add(a, u(w)))
	Fn9058(m, bf)
	a = m.M
ak:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto i
j:
	bt = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bu {
		goto al
	}
	bv = *I(p.Add(a, u(x)))
	Fn9058(m, bv)
	a = m.M
al:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
G:
	bq = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < br {
		goto am
	}
	bs = *I(p.Add(a, u(y)))
	Fn9058(m, bs)
	a = m.M
am:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto j
k:
	bG = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto an
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
an:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
J:
	bD = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bE {
		goto ao
	}
	bF = *I(p.Add(a, u(A)))
	Fn9058(m, bF)
	a = m.M
ao:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto k
M:
	bP = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bQ {
		goto ap
	}
	bR = *I(p.Add(a, u(C)))
	Fn9058(m, bR)
	a = m.M
ap:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
O:
	bW = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bX {
		goto aq
	}
	bY = *I(p.Add(a, u(D)))
	Fn9058(m, bY)
	a = m.M
aq:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto a
Q:
	b3 = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b4 {
		goto ar
	}
	b5 = *I(p.Add(a, u(E)))
	Fn9058(m, b5)
	a = m.M
ar:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
S:
	ca = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cb {
		goto as
	}
	cc = *I(p.Add(a, u(F)))
	Fn9058(m, cc)
	a = m.M
as:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
U:
	ch = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ci {
		goto at
	}
	cj = *I(p.Add(a, u(G)))
	Fn9058(m, cj)
	a = m.M
at:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
W:
	co = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cp {
		goto au
	}
	cq = *I(p.Add(a, u(H)))
	Fn9058(m, cq)
	a = m.M
au:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto a
}
func Fn51408(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, d, g, aJ, aK, c, aL, h, aM, aN, aO, aP, aQ, x, aR, aS i
	var aT, aU, aV, aW, Z, aa, aX, ab, aY, aZ, a0, l, a1, a2, y, a3 i
	var z, a4, a5, a6, a7, a8, A, a9, ba, bb, bc, bd, be, bf, bg, C i
	var bh, bi, bj, bk, bl, D, bm, bn, bo, bp, bq, E, br, bs, bt, bu i
	var bv, F, bw, bx, by, bz, bA, bB, G, ac, ad, ae, H, af, bC, bD i
	var bE, bF, n, bG, bH, bI, e, f, bJ, bK, ag, bL, bM, bN, bO, K i
	var bP, bQ, bR, bS, bT, ah, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var b4, b5, o, ai, aj, ak, L, b6, al, am, an, ao, k, b7, ap, b8 i
	var b9, aq, N, ar, as, O, ca, cb, at, P, Q, cc, au, cd, ce, cf i
	var cg, ch, q, ci, cj, ck, r, cl, cm, cn, co, cp, cq, cr, cs, ct i
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ i
	var s, R, t, T, cK, cL, cM, U, av, V, aw, cN, cO, cP, w, W i
	var ax, cQ, cR, cS, X, Y, cT, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH i
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 j
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do j
	_, _, _, _, _, _, _ = aY, ce, cg, cj, cm, co, cR
	aI = m.G0
	d = aI - 32
	m.G0 = d
	g = Fn52206(m, 464, 16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto o
	}
	if g == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA32(m, u(g), 456, 460))) = 11104636
	c = Fn48789(m, g, 11103000, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		X = d
		Y = g
		goto c
	}
	*I(p.Add(a, v(u(g))+456)) = 11102568
	*I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4))) = 11101668
	cU = *J(p.Add(a, base.MemoryEA32(m, u(l0), 128, 136)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 128, 136))) = cU
	h = c + 136
	aM = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 147, 148))))
	if aM < 0 {
		goto q
	}
	cV = *J(p.Add(a, base.MemoryEA32(m, u(l0+136), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(h), 0, 8))) = cV
	ay = 144
	aN = *I(p.Add(a, base.MemoryEA32(m, u(l0+ay), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+ay), 0, 4))) = aN
r:
	x = c + 148
	aR = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 159, 160))))
	if aR < 0 {
		goto s
	}
	cW = *J(p.Add(a, base.MemoryEA32(m, u(l0+148), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(x), 0, 8))) = cW
	az = 156
	aS = *I(p.Add(a, base.MemoryEA32(m, u(l0+az), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+az), 0, 4))) = aS
t:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 164, 168))) = 11021644
	aW = *I(p.Add(a, base.MemoryEA32(m, u(l0), 160, 164)))
	*I(p.Add(a, v(u(c))+160)) = aW
	Z = 168
	aa = Fn48791(m, c+Z, l0+Z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		s = d
		R = g
		t = c
		T = h
		goto d
	}
	ab = 180
	aY = Fn48792(m, c+ab, l0+ab)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto u
	}
	y = c + 164
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 192, 196)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 192, 196))) = a3
	z = c + 196
	a4 = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 207, 208))))
	if a4 < 0 {
		goto v
	}
	cY = *J(p.Add(a, base.MemoryEA32(m, u(l0+196), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(z), 0, 8))) = cY
	aA = 204
	a5 = *I(p.Add(a, base.MemoryEA32(m, u(l0+aA), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+aA), 0, 4))) = a5
w:
	A = c + 208
	a9 = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 219, 220))))
	if a9 < 0 {
		goto x
	}
	cZ = *J(p.Add(a, base.MemoryEA32(m, u(l0+208), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(A), 0, 8))) = cZ
	aB = 216
	ba = *I(p.Add(a, base.MemoryEA32(m, u(l0+aB), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+aB), 0, 4))) = ba
y:
	be = *I(p.Add(a, base.MemoryEA32(m, u(l0), 220, 224)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 220, 224))) = be
	bf = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 224, 225))))
	*B(p.Add(a, base.MemoryEA32(m, u(c), 224, 225))) = b(bf)
	bg = *I(p.Add(a, base.MemoryEA32(m, u(l0), 228, 232)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 228, 232))) = bg
	C = c + 232
	bh = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 243, 244))))
	if bh < 0 {
		goto z
	}
	c0 = *J(p.Add(a, base.MemoryEA32(m, u(l0+232), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(C), 0, 8))) = c0
	aC = 240
	bi = *I(p.Add(a, base.MemoryEA32(m, u(l0+aC), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+aC), 0, 4))) = bi
A:
	D = c + 244
	bm = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 255, 256))))
	if bm < 0 {
		goto B
	}
	c1 = *J(p.Add(a, base.MemoryEA32(m, u(l0+244), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(D), 0, 8))) = c1
	aD = 252
	bn = *I(p.Add(a, base.MemoryEA32(m, u(l0+aD), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+aD), 0, 4))) = bn
C:
	c2 = *J(p.Add(a, base.MemoryEA32(m, u(l0), 256, 264)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 256, 264))) = c2
	E = c + 264
	br = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 275, 276))))
	if br < 0 {
		goto D
	}
	c3 = *J(p.Add(a, base.MemoryEA32(m, u(l0+264), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(E), 0, 8))) = c3
	aE = 272
	bs = *I(p.Add(a, base.MemoryEA32(m, u(l0+aE), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+aE), 0, 4))) = bs
E:
	F = c + 276
	bw = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 287, 288))))
	if bw < 0 {
		goto F
	}
	c4 = *J(p.Add(a, base.MemoryEA32(m, u(l0+276), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(F), 0, 8))) = c4
	aF = 284
	bx = *I(p.Add(a, base.MemoryEA32(m, u(l0+aF), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c+aF), 0, 4))) = bx
G:
	bB = *I(p.Add(a, base.MemoryEA32(m, u(l0), 288, 292)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 288, 292))) = bB
	G = c + 292
	base.MemoryFill(m, G, i(0), i(144))
	c5 = *J(p.Add(a, base.MemoryEA32(m, u(l0), 440, 448)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 440, 448))) = c5
	c6 = *J(p.Add(a, base.MemoryEA32(m, u(l0), 448, 456)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 448, 456))) = c6
	ac = c + 412
	ad = c + 388
	ae = c + 352
	H = c + 340
	af = c + 316
	Fn46222(m, G, l0+292, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn46215(m, af, l0+316, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+344))
	bF = *I(p.Add(a, v(u(l0))+340))
	n = bF
H:
	if n != bE {
		goto I
	}
	Fn46237(m, ae, l0+352, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn46262(m, ad, l0+388, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn46266(m, ac, l0+412, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
p:
	m.G0 = d + 32
	return g
o:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	cT = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = X
	Fn9058(m, Y)
	a = m.M
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto e
f:
	cQ = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	cR = Fn51264(m, ax, 11103000)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		X = w
		Y = W
		goto c
	}
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	X = w
	Y = W
	goto c
q:
	aO = *I(p.Add(a, v(u(l0))+136))
	aP = *I(p.Add(a, v(u(l0))+140))
	Fn16351(m, h, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		w = d
		W = g
		ax = c
		goto f
	}
	goto r
g:
	cN = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = U
	cO = i(*S(p.Add(a, base.MemoryEA32(m, u(V), 147, 148))))
	if -1 < cO {
		goto J
	}
	cP = *I(p.Add(a, base.MemoryEA32(m, u(aw), 0, 4)))
	Fn9058(m, cP)
	a = m.M
J:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	w = U
	W = av
	ax = V
	goto f
s:
	aT = *I(p.Add(a, v(u(l0))+148))
	aU = *I(p.Add(a, v(u(l0))+152))
	Fn16351(m, x, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		U = d
		av = g
		V = c
		aw = h
		goto g
	}
	goto t
d:
	cK = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	cL = i(*S(p.Add(a, base.MemoryEA32(m, u(t), 159, 160))))
	if -1 < cL {
		goto K
	}
	cM = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	Fn9058(m, cM)
	a = m.M
K:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	U = s
	av = R
	V = t
	aw = T
	goto g
u:
	a0 = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA32(m, u(c), 172, 176)))
	if l == 0 {
		goto L
	}
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	Fn46564(m, aa, a1)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(l), 4, 8)))
	Fn46564(m, aa, a2)
	a = m.M
	Fn46582(m, l+16)
	a = m.M
	Fn9018(m, l, 40)
	a = m.M
L:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	s = d
	R = g
	t = c
	T = h
	goto d
h:
	cH = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4))) = 11021644
	cI = *I(p.Add(a, base.MemoryEA32(m, u(y), 20, 24)))
	Fn46572(m, c+180, cI)
	a = m.M
	cJ = *I(p.Add(a, v(u(y))+8))
	Fn46564(m, c+168, cJ)
	a = m.M
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	s = d
	R = g
	t = c
	T = h
	goto d
v:
	a6 = *I(p.Add(a, v(u(l0))+196))
	a7 = *I(p.Add(a, v(u(l0))+200))
	Fn16351(m, z, a6, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto h
	}
	goto w
i:
	cE = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cF = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 207, 208))))
	if -1 < cF {
		goto M
	}
	cG = *I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4)))
	Fn9058(m, cG)
	a = m.M
M:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto h
x:
	bb = *I(p.Add(a, v(u(l0))+208))
	bc = *I(p.Add(a, v(u(l0))+212))
	Fn16351(m, A, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto i
	}
	goto y
j:
	cB = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cC = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 219, 220))))
	if -1 < cC {
		goto N
	}
	cD = *I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4)))
	Fn9058(m, cD)
	a = m.M
N:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto i
z:
	bj = *I(p.Add(a, v(u(l0))+232))
	bk = *I(p.Add(a, v(u(l0))+236))
	Fn16351(m, C, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto j
	}
	goto A
k:
	cy = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cz = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 243, 244))))
	if -1 < cz {
		goto O
	}
	cA = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	Fn9058(m, cA)
	a = m.M
O:
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto j
B:
	bo = *I(p.Add(a, v(u(l0))+244))
	bp = *I(p.Add(a, v(u(l0))+248))
	Fn16351(m, D, bo, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto k
	}
	goto C
l:
	cv = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cw = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 255, 256))))
	if -1 < cw {
		goto P
	}
	cx = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	Fn9058(m, cx)
	a = m.M
P:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto k
D:
	bt = *I(p.Add(a, v(u(l0))+264))
	bu = *I(p.Add(a, v(u(l0))+268))
	Fn16351(m, E, bt, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto l
	}
	goto E
b:
	cs = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ct = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 275, 276))))
	if -1 < ct {
		goto Q
	}
	cu = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	Fn9058(m, cu)
	a = m.M
Q:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto l
F:
	by = *I(p.Add(a, v(u(l0))+276))
	bz = *I(p.Add(a, v(u(l0))+280))
	Fn16351(m, F, by, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto G
a:
	cd = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ce = Fn51260(m, ac)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = Fn51261(m, ad)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA32(m, u(c), 376, 380)))
	if q == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 380, 384))) = q
	ci = *I(p.Add(a, base.MemoryEA32(m, u(c), 384, 388)))
	Fn9018(m, q, ci-q)
	a = m.M
R:
	cj = Fn50109(m, ae)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	if r == 0 {
		goto S
	}
	*I(p.Add(a, v(u(c))+344)) = r
	cl = *I(p.Add(a, v(u(c))+348))
	Fn9018(m, r, cl-r)
	a = m.M
S:
	cm = Fn51262(m, af)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = Fn51263(m, G)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = i(*S(p.Add(a, v(u(c))+287)))
	if -1 < cq {
		goto T
	}
	cr = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	Fn9058(m, cr)
	a = m.M
T:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto b
I:
	e = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	f = Fn9013(m, 44, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	bK = i(*S(p.Add(a, base.MemoryEA32(m, u(e), 11, 12))))
	if bK < 0 {
		goto V
	}
	c7 = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA32(m, u(f), 0, 8))) = c7
	ag = 8
	bL = *I(p.Add(a, base.MemoryEA32(m, u(e+ag), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(f+ag), 0, 4))) = bL
W:
	K = f + 12
	bP = i(*S(p.Add(a, base.MemoryEA32(m, u(e), 23, 24))))
	if bP < 0 {
		goto X
	}
	c8 = *J(p.Add(a, base.MemoryEA32(m, u(e+12), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(K), 0, 8))) = c8
	aG = 20
	bQ = *I(p.Add(a, base.MemoryEA32(m, u(e+aG), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(f+aG), 0, 4))) = bQ
Y:
	ah = f + 24
	bU = i(*S(p.Add(a, base.MemoryEA32(m, u(e), 35, 36))))
	if bU < 0 {
		goto Z
	}
	c9 = *J(p.Add(a, base.MemoryEA32(m, u(e+24), 0, 8)))
	*J(p.Add(a, base.MemoryEA32(m, u(ah), 0, 8))) = c9
	aH = 32
	bV = *I(p.Add(a, base.MemoryEA32(m, u(e+aH), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(f+aH), 0, 4))) = bV
aa:
	dd = *J(p.Add(a, base.MemoryEA32(m, u(e), 36, 44)))
	*J(p.Add(a, base.MemoryEA32(m, u(f), 36, 44))) = dd
U:
	o = *I(p.Add(a, v(u(c))+344))
	ai = *I(p.Add(a, v(u(c))+348))
	if u(ai) <= u(o) {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4))) = f
	au = o + 4
ac:
	*I(p.Add(a, v(u(c))+344)) = au
	n = n + 4
	goto H
m:
	b5 = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, f)
	a = m.M
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto a
V:
	bM = *I(p.Add(a, u(e)))
	bN = *I(p.Add(a, v(u(e))+4))
	Fn16351(m, f, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto m
	}
	goto W
n:
	b2 = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	b3 = i(*S(p.Add(a, base.MemoryEA32(m, u(f), 11, 12))))
	if -1 < b3 {
		goto ad
	}
	b4 = *I(p.Add(a, u(f)))
	Fn9058(m, b4)
	a = m.M
ad:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto m
X:
	bR = *I(p.Add(a, v(u(e))+12))
	bS = *I(p.Add(a, v(u(e))+16))
	Fn16351(m, K, bR, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto n
	}
	goto Y
Z:
	bW = *I(p.Add(a, v(u(e))+24))
	bX = *I(p.Add(a, v(u(e))+28))
	Fn16351(m, ah, bW, bX)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		goto aa
	}
	bZ = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	b0 = i(*S(p.Add(a, base.MemoryEA32(m, u(f), 23, 24))))
	if -1 < b0 {
		goto ae
	}
	b1 = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	Fn9058(m, b1)
	a = m.M
ae:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto n
ab:
	aj = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	ak = (o - aj) >> 2
	L = ak + 1
	if u(L) < 1073741824 {
		goto af
	}
	Fn51296(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	al = ai - aj
	am = al >> 1
	if u(L) < u(am) {
		goto ag
	}
	an = L
ah:
	if u(al) < 2147483644 {
		goto ai
	}
	ao = 1073741823
aj:
	k = Fn51294(m, d+12, ao, ak, H)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA32(m, u(d), 20, 24)))
	*I(p.Add(a, base.MemoryEA32(m, u(ap), 0, 4))) = f
	b8 = *I(p.Add(a, v(u(d))+16))
	b9 = *I(p.Add(a, v(u(c))+344))
	aq = *I(p.Add(a, v(u(c))+340))
	N = b9 - aq
	ar = b8 - N
	if N == 0 {
		goto ak
	}
	base.MemoryCopy(m, ar, aq, N)
ak:
	as = ap + 4
	*I(p.Add(a, v(u(c))+344)) = as
	O = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+340)) = ar
	ca = *I(p.Add(a, v(u(c))+348))
	cb = *I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28)))
	*I(p.Add(a, v(u(c))+348)) = cb
	*I(p.Add(a, base.MemoryEA32(m, u(k), 0, 4))) = O
	*I(p.Add(a, v(u(d))+16)) = O
	*I(p.Add(a, v(u(d))+20)) = O
	*I(p.Add(a, v(u(d))+24)) = ca
	at = *I(p.Add(a, base.MemoryEA32(m, u(k), 4, 8)))
	P = *I(p.Add(a, base.MemoryEA32(m, u(k), 8, 12)))
	if at == P {
		goto al
	}
	*I(p.Add(a, v(u(k))+8)) = P + (at-P+3)&-4
al:
	Q = *I(p.Add(a, u(k)))
	if Q == 0 {
		goto am
	}
	cc = *I(p.Add(a, base.MemoryEA32(m, u(k), 12, 16)))
	Fn9018(m, Q, cc-Q)
	a = m.M
am:
	au = as
	goto ac
ag:
	an = am
	goto ah
ai:
	ao = an
	goto aj
}
func Fn52021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, ak, e, aJ, aK, cy, cz, cA, n, q, al, U, aL, cB, cC, cD i
	var am, E, F, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cE, cF, cG, w, x, r i
	var cH, V, cI, cJ, a9, cK, eQ, s, cL, ba, cM, y, H, cN, cO, eR i
	var cP, cQ, cR, cS, bb, bc, eS, bd, be, bf, eT, bg, bh, bi, eU, bj i
	var bk, bl, eV, bm, bn, bo, eW, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var eX, by, bz, bA, bB, bC, bD, bE, bF, bG, eY, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, eZ, cT, cU, cV, cW, cX, cY, cZ, c0, c1, e0, c i
	var l, z, A, C, D, g, d, W, an, bQ, bR, bS, c2, ao, bT, c3 i
	var c4, ap, e1, c5, c6, c7, c8, c9, aq, e2, e3, bU, e4, da, db, O i
	var bV, t, h, e5, dc, e6, dd, K, f, de, X, e7, j, df, bW, o i
	var dg, dh, bX, di, bY, dj, bZ, e8, e9, dk, dl, dm, dn, do, fa, L i
	var dp, G, dq, b0, dr, b1, fb, ds, dt, du, fc, dv, Y, dw, fd, b2 i
	var b3, fe, N, dx, b4, dy, dz, dA, dB, dC, dD, dE, b5, Q, ar, ff i
	var dF, dG, dH, fg, b6, dI, dJ, dK, dL, Z, fh, b7, as, b8, dM, b9 i
	var ca, fi, cb, dN, dO, dP, dQ, dR, dS, dT, aa, R, dU, dV, fj, fk i
	var dW, dX, at, dY, fl, dZ, P, d0, d1, ab, d2, d3, cc, au, d4, fm i
	var av, ac, aw, d5, d6, d7, d8, ad, fn, fo, fp, fq, d9, fr, fs, ft i
	var cd, ce, ea, fu, cf, eb, fv, ax, cg, fw, ec, ed, ee, ef, fx, S i
	var ch, ay, eg, eh, ei, ej, ek, ae, fy, el, fz, fA, fB, fC, fD, fE i
	var ci, fF, cj, fG, az, em, fH, ck, cl, fI, en, eo, ep, fJ, af, eq i
	var er, ag, ah, cm, ai, cn, aA, fK, co, es, aB, et, eu, ev, ew, ex i
	var ey, aC, fL, cp, aj, ez, eA, eB, eC, aD, aE, cq, aF, eD, eE, eF i
	var eG, eH, eI, eJ, aG, fM, cr, cs, aH, ct, cu, eK, cv, eL, cw, cx i
	var fN, fO, T, fP, eM, fQ, eN, eO, eP i
	_, _, _ = e7, ff, fg
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = base.I32_div_s(aI+8, i(9))
	if l1 == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aJ = *I(p.Add(a, v(u(l0))+4))
	aK = base.I32_div_s(aJ+8, i(9))
	cy = 2
	cz = aK << (uint(cy) % 32)
	cA = ak << (uint(cy) % 32)
	if cz+cA < 1 {
		an = l0
		bQ = e
		goto l
	}
	n = ak * 9
	q = n + l1
	al = e + cA + cz
	U = 0
B:
	aL = e + U
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if cB != 0 {
		goto C
	}
	cC = U + 4
	if u(e+cC) < u(al) {
		U = cC
		goto B
	}
	an = l0
	bQ = e
l:
	bR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4))) = bR
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 1))) = b(bR)
	*J(p.Add(a, u(an))) = 1
	return bR
D:
	bS = 0
	c2 = W - g
	if bS < c2 {
		goto E
	}
	ao = bS
F:
	bT = base.I32_div_u_s(ao+8, i(9))
	c3 = g - d
	c4 = 0
	if c4 < c3 {
		goto G
	}
	ap = c4
H:
	e1 = base.I32_div_u_s(ap+8, i(9))
	c5 = bT + e1
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if c6 < c5 {
		goto I
	}
	P = W
	d0 = ao
	d1 = bS
J:
	ab = base.I32_rem_s(l, i(9))
	if ab != 0 {
		goto K
	}
	if g < d {
		goto L
	}
	d2 = d
M:
	ag = P
	ah = d2
	cm = g
	ai = d
N:
	if u(ah) < 9 {
		eK = ag
		cv = cm
		eL = ai
		goto O
	}
	if ah < 1 {
		goto P
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aA = 9
	fK = base.I32_div_s(ai+aA, aA)
	co = 2
	es = cn + fK<<(uint(co)%32)
	aB = base.I32_div_u_s(ah, aA)
	et = (aB ^ -1) << (uint(co) % 32)
	eu = es + et
	ev = base.I32_div_s(ag+8, aA)
	ew = cn + ev<<(uint(co)%32)
	ex = ew + et
	if u(ex) < u(eu) {
		aj = eu
		goto Q
	}
	ey = 0 - aB<<2
	aC = es + -4
R:
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+ey)), 0, 4))) = fL
	cp = aC + 4
	if u(cp+ey) <= u(ex) {
		aC = cp
		goto R
	}
	aj = cp - aB<<2
Q:
	if u(ew+-4) < u(aj) {
		goto m
	}
	ez = ev<<2 + cn + -3
	eA = aj + 4
	if u(eA) < u(ez) {
		goto S
	}
	eB = eA
T:
	eC = (eB+(aj^-1))&-4 + 4
	if eC == 0 {
		goto m
	}
	base.MemoryFill(m, aj, i(0), eC)
m:
	ct = 0 - aB
n:
	cu = ct * 9
	eK = cu + ag
	cv = cu + cm
	eL = cu + ai
O:
	cw = 9
	cx = base.I32_div_s(eK+8, cw)
	fN = base.I32_div_s(eL+cw, cw)
	if cv != 0 {
		goto U
	}
	T = 0
V:
	if T < cx {
		goto W
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	eN = fP + cx<<2
	eO = T - cx + 1
X:
	eP = eO << 2
	if eP == 0 {
		goto g
	}
	base.MemoryFill(m, eN, i(0), eP)
g:
	*I(p.Add(a, v(u(c))+4)) = d0
	*I(p.Add(a, u(c))) = ap
	return d1
C:
	if aI == 0 {
		goto Y
	}
	if U == 0 {
		goto Z
	}
Y:
	aM = U >> 2 * 9
	aN = cB
aa:
	if aN <= 99999999 {
		goto ab
	}
	w = aM
	x = 0
a:
	r = x + w
	cH = al + -4
	if u(cH) <= u(aL) {
		goto ac
	}
	V = -4
ad:
	cI = al + V
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	if cJ != 0 {
		goto ae
	}
	a9 = V + -4
	cK = al + a9
	if u(aL) < u(cK) {
		V = a9
		goto ad
	}
	cN = a9
	cO = cK
af:
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	cP = eR
	cQ = cN
ag:
	cR = 2
	cS = 9
	bb = cP
	bc = (cQ+(aK+ak)<<(uint(cR)%32))>>(uint(cR)%32)*cS + cS
ah:
	eS = base.I32_rem_u_s(bb, i(10))
	if eS != 0 {
		c = l0
		l = l1
		z = e
		A = 0
		C = bc
		D = n
		g = q
		d = r
		goto b
	}
	bd = bb
	be = 1
	bf = bc
ai:
	eT = base.I32_rem_u_s(bd, i(100))
	if eT != 0 {
		c = l0
		l = l1
		z = e
		A = be
		C = bf
		D = n
		g = q
		d = r
		goto b
	}
	bg = bd
	bh = be + 1
	bi = bf
aj:
	eU = base.I32_rem_u_s(bg, i(1000))
	if eU != 0 {
		c = l0
		l = l1
		z = e
		A = bh
		C = bi
		D = n
		g = q
		d = r
		goto b
	}
	bj = bg
	bk = bh + 1
	bl = bi
ak:
	eV = base.I32_rem_u_s(bj, i(10000))
	if eV != 0 {
		c = l0
		l = l1
		z = e
		A = bk
		C = bl
		D = n
		g = q
		d = r
		goto b
	}
	bm = bj
	bn = bk + 1
	bo = bl
al:
	eW = base.I32_rem_u_s(bm, i(100000))
	if eW != 0 {
		c = l0
		l = l1
		z = e
		A = bn
		C = bo
		D = n
		g = q
		d = r
		goto b
	}
	bp = l0
	bq = l1
	br = bm
	bs = e
	bt = bn + 1
	bu = bo
	bv = n
	bw = q
	bx = r
am:
	eX = base.I32_rem_u_s(br, i(1000000))
	if eX != 0 {
		c = bp
		l = bq
		z = bs
		A = bt
		C = bu
		D = bv
		g = bw
		d = bx
		goto b
	}
	by = bp
	bz = bq
	bA = br
	bB = bs
	bC = bt + 1
	bD = bu
	bE = bv
	bF = bw
	bG = bx
an:
	eY = base.I32_rem_u_s(bA, i(10000000))
	if eY != 0 {
		c = by
		l = bz
		z = bB
		A = bC
		C = bD
		D = bE
		g = bF
		d = bG
		goto b
	}
	bH = by
	bI = bz
	bJ = bA
	bK = bB
	bL = bC + 1
	bM = bD
	bN = bE
	bO = bF
	bP = bG
ao:
	eZ = base.I32_rem_u_s(bJ, i(100000000))
	if eZ != 0 {
		c = bH
		l = bI
		z = bK
		A = bL
		C = bM
		D = bN
		g = bO
		d = bP
		goto b
	}
	cT = bH
	cU = bI
	cV = bJ
	cW = bK
	cX = bM
	cY = bN
	cZ = bO
	c0 = bL + 1
	c1 = bP
ap:
	e0 = base.I32_rem_u_s(cV, i(1000000000))
	c = cT
	l = cU
	z = cW
	A = c0 + base.B2i32(e0 == 0)
	C = cX
	D = cY
	g = cZ
	d = c1
b:
	W = C - A
	if d != W {
		goto D
	}
	an = c
	bQ = z
	goto l
o:
	w = cF
	x = cG + base.B2i32(cE < 1)
	goto a
p:
	if a7 <= 9 {
		goto aq
	}
	w = a8
	x = a6
	goto a
q:
	if a4 <= 99 {
		goto ar
	}
	w = a5
	x = a3
	goto a
r:
	if a1 <= 999 {
		goto as
	}
	w = a2
	x = a0
	goto a
s:
	if aY <= 9999 {
		goto at
	}
	w = aZ
	x = aX
	goto a
t:
	if aV <= 99999 {
		goto au
	}
	w = aW
	x = aU
	goto a
u:
	if aS <= 999999 {
		goto av
	}
	w = aT
	x = aR
	goto a
v:
	if aP <= 9999999 {
		goto aw
	}
	w = aQ
	x = aO
	goto a
Z:
	cD = 8
	am = base.I32_rem_s(aI+-1, i(9))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = 0
	switch am {
	case 0:
		cE = E
		cF = cD
		cG = am
		goto o
	case 1:
		a6 = F
		a7 = E
		a8 = 7
		goto p
	case 2:
		a3 = F
		a4 = E
		a5 = 6
		goto q
	case 3:
		a0 = F
		a1 = E
		a2 = 5
		goto r
	case 4:
		aX = F
		aY = E
		aZ = am
		goto s
	case 5:
		aU = F
		aV = E
		aW = 3
		goto t
	case 6:
		aR = F
		aS = E
		aT = 2
		goto u
	case 7:
		aO = F
		aP = E
		aQ = 1
		goto v
	case 8:
		aM = F
		aN = E
		goto aa
	default:
		w = cD - am
		x = F
		goto a
	}
ab:
	aO = 1
	aP = aN
	aQ = aM
	goto v
aw:
	aR = aO + 1
	aS = aP
	aT = aQ
	goto u
av:
	aU = aR + 1
	aV = aS
	aW = aT
	goto t
au:
	aX = aU + 1
	aY = aV
	aZ = aW
	goto s
at:
	a0 = aX + 1
	a1 = aY
	a2 = aZ
	goto r
as:
	a3 = a0 + 1
	a4 = a1
	a5 = a2
	goto q
ar:
	a6 = a3 + 1
	a7 = a4
	a8 = a5
	goto p
aq:
	cE = a7
	cF = a8
	cG = a6 + 1
	goto o
w:
	if aJ != 0 {
		goto ax
	}
	cP = s
	cQ = -4
	goto ag
ae:
	if V != -4 {
		cN = V
		cO = cI
		goto af
	}
	s = cJ
	goto w
ac:
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	s = eQ
	goto w
ax:
	cL = 9
	ba = base.I32_rem_s(aJ+-1, cL)
	cM = 2
	y = ba + ((aK+ak)<<(uint(cM)%32)+-4)>>(uint(cM)%32)*cL + 1
	H = 0
	switch ba {
	case 0:
		cT = l0
		cU = l1
		cV = s
		cW = e
		cX = y
		cY = n
		cZ = q
		c0 = ba
		c1 = r
		goto ap
	case 1:
		bH = l0
		bI = l1
		bJ = s
		bK = e
		bL = H
		bM = y
		bN = n
		bO = q
		bP = r
		goto ao
	case 2:
		by = l0
		bz = l1
		bA = s
		bB = e
		bC = H
		bD = y
		bE = n
		bF = q
		bG = r
		goto an
	case 3:
		bp = l0
		bq = l1
		br = s
		bs = e
		bt = H
		bu = y
		bv = n
		bw = q
		bx = r
		goto am
	case 4:
		bm = s
		bn = H
		bo = y
		goto al
	case 5:
		bj = s
		bk = H
		bl = y
		goto ak
	case 6:
		bg = s
		bh = H
		bi = y
		goto aj
	case 7:
		bd = s
		be = H
		bf = y
		goto ai
	case 8:
		bb = s
		bc = y
		goto ah
	default:
		c = l0
		l = l1
		z = e
		A = H
		C = y
		D = n
		g = q
		d = r
		goto b
	}
I:
	c7 = c5 - c6
	if c7 <= bT {
		goto ay
	}
	return 2
E:
	ao = c2
	goto F
G:
	ap = c3
	goto H
ay:
	c8 = (bT - c7) * 9
	c9 = ao - c8
	aq = W - (D + c9)
	if aq < 1 {
		goto az
	}
	e2 = base.I32_div_u_s(aq+8, i(9))
	bU = e2
aA:
	e4 = *I(p.Add(a, v(u(c))+4))
	da = 8
	db = 9
	O = base.I32_div_s(e4+da, db)
	bV = *I(p.Add(a, u(c)))
	t = base.I32_div_s(bV+da, db)
	h = *I(p.Add(a, v(u(c))+8))
	switch i(2) {
	case 0:
		goto aB
	case 1, 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	default:
		K = 0
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	de = h - t
	X = t + bU
	e7 = base.B2i32(h < X)
	if h < X {
		goto aF
	}
	j = aq
aG:
	if -1 < j+bV {
		goto aH
	}
	df = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = df
	*B(p.Add(a, v(u(c))+12)) = b(df)
	*J(p.Add(a, u(c))) = 1
h:
	dY = W - c9
	if d < dY {
		P = dY
		d0 = c8
		d1 = 1
		goto J
	}
	fl = *I(p.Add(a, v(u(c))+16))
	dZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 4))) = dZ
	*B(p.Add(a, v(u(c))+12)) = b(dZ)
	*J(p.Add(a, u(c))) = 1
	return 1
az:
	e3 = base.I32_div_s(aq+1, i(9))
	bU = e3
	goto aA
aB:
	K = 10
	goto d
aE:
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if e6 != 0 {
		goto aI
	}
	dd = 10
aJ:
	K = dd
	goto d
aD:
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if e5 != 0 {
		goto aK
	}
	dc = 0
aL:
	K = dc
	goto d
aC:
	K = 5
	goto d
aK:
	dc = 10
	goto aL
aI:
	dd = 0
	goto aJ
aH:
	bW = *I(p.Add(a, v(u(c))+16))
	if h < X {
		goto aM
	}
	o = bU
aN:
	if c == c {
		dl = bW
		goto aO
	}
	if o < O {
		goto aP
	}
	dg = o
aQ:
	dh = 2
	bX = dg<<(uint(dh)%32) + t<<(uint(dh)%32)
	if bX < 1 {
		goto aR
	}
	di = bX + bW
	bY = bX + f + -4
aS:
	dj = -4
	bZ = di + dj
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4))) = e8
	if u(bW) < u(bZ) {
		di = bZ
		bY = bY + dj
		goto aS
	}
aR:
	e9 = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(e9)
	if h < t {
		goto aT
	}
	dk = t
aU:
	*I(p.Add(a, u(c))) = dk * 9
	dl = f
aO:
	if o <= O {
		goto aV
	}
	if h < X {
		goto aW
	}
	dm = X
aX:
	dn = (dm - (t + O)) << 2
	if dn == 0 {
		at = j
		goto i
	}
	do = 2
	base.MemoryFill(m, f+t<<(uint(do)%32)+O<<(uint(do)%32), i(0), dn)
	at = j
i:
	*I(p.Add(a, v(u(c))+4)) = at
	goto h
aF:
	j = de * 9
	goto aG
aM:
	o = de
	goto aN
aP:
	dg = O
	goto aQ
aT:
	dk = h
	goto aU
aV:
	fa = *I(p.Add(a, v(u(c))+4))
	if fa <= j {
		at = j
		goto i
	}
	L = o + t
	dp = L<<2 + -4
	G = f + dp
	dq = o * 9
	if j != dq {
		goto aY
	}
	b0 = dl + dp
	if K == 5 {
		goto aZ
	}
	if K != 0 {
		goto e
	}
	dr = O - o
	if dr < 1 {
		goto e
	}
	b1 = b0 + dr<<2
a0:
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	if fb != 0 {
		goto j
	}
	ds = b1 + -4
	if u(ds) <= u(b0) {
		goto e
	}
	b1 = ds
	goto a0
aW:
	dm = h
	goto aX
f:
	if O <= o {
		goto k
	}
	if u(bV+16) < 17 {
		goto a1
	}
	dx = L
a2:
	if j != 0 {
		goto a3
	}
	b4 = dx
a4:
	if h <= b4 {
		goto k
	}
	dy = 2
	dz = b4 << (uint(dy) % 32)
	dA = f + dz
	dB = dA + 4
	dC = h<<(uint(dy)%32) + f
	if u(dC) < u(dB) {
		goto a5
	}
	dD = dC
a6:
	dE = (f^-1-dz+dD)&-4 + 4
	if dE == 0 {
		goto k
	}
	base.MemoryFill(m, dA, i(0), dE)
k:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if 999999999 < b5 {
		goto a7
	}
	if b5 != 0 {
		aa = N
		R = j
		goto c
	}
	b9 = N
a8:
	if b9 == f {
		goto a9
	}
	ca = b9 + -4
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if fi != 0 {
		aa = ca
		R = j
		goto c
	}
	b9 = ca
	goto a8
ba:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(G))) = fe + 1
	N = G
	goto f
j:
	if 1 <= L {
		goto ba
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 1000000000
	N = G + 4
	goto f
aY:
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u((dq+(j^-1))<<2+i(k[28]))), 0, 4)))
	Y = base.I32_div_s(fc, dv)
	dw = 10
	fd = base.I32_div_s(Y, dw)
	b2 = Y - fd*dw
	if K < b2 {
		goto bb
	}
	if K != 5 {
		b3 = Y
		goto x
	}
	if b2 != 5 {
		b3 = Y
		goto x
	}
bb:
	b3 = Y + 10
x:
	*I(p.Add(a, u(G))) = (b3 - b2) * dv
	N = G
	goto f
e:
	if o != 0-t {
		N = G
		goto f
	}
	du = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = du
	*B(p.Add(a, v(u(c))+12)) = b(du)
	*J(p.Add(a, u(c))) = 1
	goto h
aZ:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	if 599999999 < dt {
		goto j
	}
	if 99999999 < u(dt+-500000000) {
		goto e
	}
	goto j
a1:
	dx = 1
	goto a2
a3:
	b4 = L
	goto a4
a5:
	dD = dB
	goto a6
c:
	dU = *I(p.Add(a, u(c)))
	dV = base.I32_rem_s(dU, i(9))
	if dV == 0 {
		goto y
	}
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(dV<<2+i(k[28]))), 0, 4)))
	if fj < fk {
		goto y
	}
	*I(p.Add(a, u(c))) = dU + 1
y:
	dW = 0
	if dW < R {
		goto bc
	}
	dX = dW
bd:
	at = dX
	goto i
a7:
	*I(p.Add(a, u(N))) = b5 + -1000000000
	Q = N + -4
be:
	if u(Q) < u(f) {
		goto bf
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ff = base.B2i32(999999998 < ar)
	if 999999998 < ar {
		goto bg
	}
	dF = 1
bh:
	*I(p.Add(a, u(Q))) = dF + ar
	if 999999998 < ar {
		Q = Q + -4
		goto be
	}
	aa = Q + 0
	R = j
	goto c
bf:
	dG = t << 2
	dH = o + -1
	fg = base.B2i32(L < h)
	if L < h {
		goto bi
	}
	b6 = dH
bj:
	dI = 0
	if dI < b6 {
		goto bk
	}
	dJ = dI
bl:
	dK = dJ << 2
	dL = f + dG + dK
	if 1 <= dK+dG {
		goto bm
	}
	as = dL
bn:
	if L < h {
		goto bo
	}
	b8 = dH * 9
bp:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 1
	dM = *I(p.Add(a, u(c)))
	if dM < h*9 {
		goto bq
	}
	aa = as
	R = b8
	goto c
bg:
	dF = -999999999
	goto bh
bi:
	b6 = o
	goto bj
bk:
	dJ = b6
	goto bl
bm:
	Z = dL
br:
	if u(f+h<<2) <= u(Z) {
		goto bs
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = fh
bs:
	b7 = Z + -4
	if u(f) < u(b7) {
		Z = b7
		goto br
	}
	as = b7
	goto bn
bo:
	b8 = j
	goto bp
bq:
	*I(p.Add(a, u(c))) = dM + 1
	aa = as
	R = b8
	goto c
a9:
	cb = 0
	*B(p.Add(a, v(u(c))+12)) = b(cb)
	*I(p.Add(a, u(c))) = 1
	if cb < j {
		goto bt
	}
	dN = cb
bu:
	*I(p.Add(a, v(u(c))+4)) = dN
	if o < 0 {
		goto z
	}
	dO = 2
	dP = L << (uint(dO) % 32)
	dQ = t << (uint(dO) % 32)
	dR = dP - dQ
	if u(f-dQ+dP) < u(dR) {
		goto bv
	}
	dS = dR
bw:
	dT = dS + 4
	if dT == 0 {
		goto z
	}
	base.MemoryFill(m, f, i(0), dT)
z:
	goto h
bt:
	dN = j
	goto bu
bv:
	dS = 0
	goto bw
bc:
	dX = R
	goto bd
K:
	if l < 1 {
		goto bx
	}
	d3 = 9 - ab
	if ab <= d {
		av = d3
		ac = ab
		goto A
	}
	S = d3
	ch = ab
by:
	ay = 9
	eg = base.I32_div_s(d+ay, ay)
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ei = 8
	ej = base.I32_div_s(P+ei, ay)
	ek = eh + ej<<2
	ae = ek + -4
	fy = base.I32_rem_s(P+-1, ay)
	if u(S) <= u(ei-fy) {
		goto bz
	}
	el = 2
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(ch<<(uint(el)%32))), 11140224, 4)))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(S<<(uint(el)%32))), 11140224, 4)))
	fC = base.I32_rem_s(fA, fB)
	*I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4))) = fz * fC
bz:
	if eg < ej {
		goto bA
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 11140224, 4)))
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	en = fD
	eo = ae
	ep = fE
bB:
	fJ = base.I32_div_s(ep, en)
	*I(p.Add(a, base.MemoryEA(m, v(u(eo)), 0, 4))) = fJ
	af = S
bC:
	eq = af + g
	er = eq - ap
	if l != 0-af {
		goto bD
	}
	if er < 9 {
		goto g
	}
bD:
	ag = af + P
	ah = er
	cm = eq
	ai = af + d
	goto N
L:
	d2 = g
	goto M
A:
	aw = 9
	d5 = base.I32_div_s(P+8, aw)
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	d7 = base.I32_div_s(d+aw, aw)
	d8 = d6 + d7<<2
	ad = d8 + -4
	fn = base.I32_rem_s(d, aw)
	if ac <= fn {
		goto bE
	}
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(av<<2)), 11140224, 4)))
	fq = base.I32_div_s(fo, fp)
	*I(p.Add(a, base.MemoryEA(m, v(u(d8+-8)), 0, 4))) = fq
bE:
	if d7 < d5 {
		goto bF
	}
	d9 = 2
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(av<<(uint(d9)%32))), 11140224, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(ac<<(uint(d9)%32)+i(k[28]))), 0, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ec = fs
	ed = ad
	ee = fr
	ef = ft
bG:
	fx = base.I32_rem_s(ef, ee)
	*I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4))) = fx * ec
	af = 0 - ac
	goto bC
bx:
	cc = 9
	au = base.I32_rem_u_s(0-l, cc)
	d4 = cc - au
	fm = *I(p.Add(a, v(u(c))+8))
	if au <= fm*cc-P {
		S = au
		ch = d4
		goto by
	}
	av = au
	ac = d4
	goto A
bF:
	cd = 2
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(av<<(uint(cd)%32))), 11140224, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(ac<<(uint(cd)%32)+i(k[28]))), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cf = ad
	eb = fu
bH:
	fv = base.I32_rem_s(eb, ce)
	ax = cf + 4
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	fw = base.I32_div_s(cg, ce)
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4))) = fw + fv*ea
	if u(ax) < u(d6+d5<<(uint(cd)%32)+-4) {
		cf = ax
		eb = cg
		goto bH
	}
	ec = ea
	ed = ax
	ee = ce
	ef = cg
	goto bG
bA:
	ci = 2
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(ch<<(uint(ci)%32))), 11140224, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(S<<(uint(ci)%32))), 11140224, 4)))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	az = ae
	em = fG
bI:
	fH = base.I32_div_s(em, cj)
	ck = az + -4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	fI = base.I32_rem_s(cl, cj)
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = fH + fI*fF
	if u(eh+eg<<(uint(ci)%32)) < u(az) {
		az = ck
		em = cl
		goto bI
	}
	en = cj
	eo = ck
	ep = cl
	goto bB
P:
	aD = 9
	aE = base.I32_div_u_s(1-ah, aD)
	cq = 2
	aF = aE << (uint(cq) % 32)
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	eE = base.I32_div_s(ai+aD, aD)
	eF = eD + eE<<(uint(cq)%32)
	eG = -4
	eH = eF + eG
	eI = base.I32_div_s(ag+8, aD)
	eJ = eD + eI<<(uint(cq)%32) + eG
	if eE <= eI {
		goto bJ
	}
	cs = eJ + aF
bK:
	if u(cs) < u(eH) {
		ct = aE
		goto n
	}
	aH = cs
bL:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = 0
	if u(eF) <= u(aH) {
		aH = aH + -4
		goto bL
	}
	ct = aE
	goto n
S:
	eB = ez
	goto T
bJ:
	aG = eJ
bM:
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+aF)), 0, 4))) = fM
	cr = aG + -4
	if u(eH+aF) <= u(cr+aF) {
		aG = cr
		goto bM
	}
	cs = cr + aE<<2
	goto bK
U:
	fO = base.I32_div_s(cv+8, i(9))
	T = fO + -1
	goto V
W:
	eM = fN + -1
	if eM <= T {
		goto g
	}
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	eN = fQ + T<<2
	eO = eM - T
	goto X
}
func Fn54086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, c, bQ, bR, l, bS, y, bT, bU, bV, bW, bX, bY, am, an, K i
	var L, ao, ap, f, bZ, aq, N, b0, b1, b2, b3, b4, ar, z, e, b5 i
	var as, b6, at, b7, au, b8, av, b9, aw, ca, cb, g, cc, ax, ay, az i
	var aA, aB, cd, aC, O, aD, aE, aF, ce, aG, cf, A, aH, aI, aJ, cg i
	var aK, aL, ch, P, aM, ci, aN, cj, aO, ck, cl, aP, q, aQ, cm, cn i
	var aR, co, aS, aT, cp, cq, cr, d, Q, s, aU, aV, cs, ct, cu, aW i
	var aX, cv, cw, cx, C, cy, aY, aZ, a0, a1, cz, a2, R, a3, cA, cB i
	var cC, cD, cE, cF, cG, cH, cI, S, a4, cJ, cK, cL, cM, n, r, cN i
	var T, cO, cP, cQ, V, W, cR, X, a5, D, E, a6, a7, Y, Z, cS i
	var a8, cT, cU, a9, F, cV, cW, ba, cX, cY, cZ, c0, c1, bb, bc, c2 i
	var aa, bd, c3, c4, be, bf i
	var bg, t, o, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, bh, ab j
	var bi, dg, bj, bk, bl, ac, dh, bm, bn, bo, bp, ad, di, bq, br, dj j
	var dk, dl, dm, dn, do, dp, dq, dr, bs, bt, ae, ds, bu, bv, af, dt j
	var ag, du, dv, ah, dw, bw, bx, by, ai, dx, bz, bA, bB, bC, aj, dy j
	var bD, bE, w, ak, bF, x, bG, bH, G, bI, bJ, bK, bL, bM, al, dz j
	var bN, bO j
	_, _, _, _, _, _, _, _, _, _ = bX, b3, cm, cp, cs, cv, cF, cH, cN, cR
	bP = m.G0
	c = bP - 1232
	m.G0 = c
	if l1 != 0 {
		l = l2
		goto f
	}
	bQ = Fn53409(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	l = bQ
f:
	if l != -1 {
		goto g
	}
	be = 0
h:
	m.G0 = c + 1232
	return be
a:
	return 0
g:
	bS = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(bS))
	bT = base.AtomicLoad32_8u(m, y, i(28))
	if bT != 1 {
		goto i
	}
	bU = 0
	base.AtomicStore32_8(m, y, i(28), bU)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn57688(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = 0
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = bY + 1
i:
	if l&32 != 0 {
		goto j
	}
	am = 1
k:
	an = i(u(l)>>1) & 15
	if an != 0 {
		goto l
	}
	K = am
m:
	switch K + -1 {
	default:
		L = K
	case 1:
		goto n
	case 2:
		goto o
	}
b:
	if l&3072 != 0 {
		goto p
	}
	ao = 0
q:
	ap = 0
	f = Fn59055(m, ap, 100, ap)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	aq = f + 16
	bg = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bg
	N = f + 24
	b0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = b0
	*I(p.Add(a, u(aq))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4)))))
	b2 = b1 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), u(b2))
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l0
	b3 = Fn9423(m, c+1200, 18, 50724, c+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ar = -1
	z = 0
	e = Fn59044(m, c+1200, l0, 5, z, z, L|ao, z, z)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	as = 255
	Fn59046(m, e, f, 392301, 6, 768, 4, 1, -1, as, as)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	at = 255
	Fn59046(m, e, f, 459957, 6, 768, 8, 1, -1, at, at)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	au = 255
	Fn59046(m, e, f, 295086, 6, 768, 4, 1, -1, au, au)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	av = 255
	Fn59046(m, e, f, 295088, 6, 768, 4, 1, -1, av, av)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aw = 255
	Fn59046(m, e, f, 538467, 5, 256, 0, 1, -1, aw, aw)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8))) = 21474836485
	*J(p.Add(a, v(u(e))+128)) = 21474836480
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4))) = 4
	*J(p.Add(a, v(u(e))+8)) = base.I64_extend_i32_u(l0) | -4294967296
	Fn53914(m, e, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = Fn59045(m, c+1200, 887027, l0, 259, 2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	ay = 1
	az = 1023
	aA = (ax + ay) & az
	aB = -1024
	*I(p.Add(a, v(u(g))+40)) = aA | ax&aB
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	aC = 12
	O = cd + aA*aC
	aD = -8
	*I(p.Add(a, base.MemoryEA(m, v(u(O+aD)), 0, 4))) = 392301
	aE = -4
	aF = O + aE
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	bf = -2
	aG = O + bf
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	A = 16
	aH = 12578816
	aI = (ce | cf<<(uint(A)%32)) & aH
	*H(p.Add(a, u(aF))) = h(aI)
	aJ = 4194304
	cg = i(u(aI|aJ) >> (uint(A) % 32))
	*B(p.Add(a, u(aG))) = b(cg)
	aK = *I(p.Add(a, v(u(g))+40))
	aL = (aK + ay) & az
	*I(p.Add(a, v(u(g))+40)) = aL | aK&aB
	ch = *I(p.Add(a, v(u(g))+60))
	P = ch + aL*aC
	aM = P + aE
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	aN = P + bf
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	aO = (ci | cj<<(uint(A)%32)) & aH
	*H(p.Add(a, u(aM))) = h(aO)
	ck = i(u(aO|aJ) >> (uint(A) % 32))
	*B(p.Add(a, u(aN))) = b(ck)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+aD)), 0, 4))) = 459957
	*I(p.Add(a, v(u(g))+20)) = e
	cl = *I(p.Add(a, v(u(g))+36))
	*I(p.Add(a, v(u(g))+36)) = cl | 4096
	if l1 != 0 {
		S = ar
		goto c
	}
	if l3 != 0 {
		S = ar
		goto c
	}
	aP = c + 72
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = t
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = q
	aQ = c + 84
	*I(p.Add(a, u(aP))) = aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = q
	*J(p.Add(a, v(u(c))+596)) = t
	*I(p.Add(a, v(u(c))+68)) = aQ
	cm = 76
	cn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	aR = 1
	co = cn + aR
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(co))
	aS = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = q
	aT = c + 628
	*I(p.Add(a, u(aS))) = aT
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = q
	*J(p.Add(a, v(u(c))+1140)) = t
	*I(p.Add(a, v(u(c))+612)) = aT
	cp = 620
	cq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	cr = cq + aR
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(cr))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = q
	*B(p.Add(a, v(u(c))+1154)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4))) = q
	d = c + 64
	Q = 1
	s = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = o
	aU = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(Q)
	*I(p.Add(a, v(u(d))+1084)) = s
	*J(p.Add(a, v(u(d))+1076)) = o
	aV = c + 628
	*I(p.Add(a, v(u(d))+548)) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = s
	*I(p.Add(a, u(aU))) = aV
	cs = 556
	ct = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	cu = ct + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(cu))
	*J(p.Add(a, u(d))) = o
	aW = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = o
	*I(p.Add(a, v(u(d))+540)) = s
	*J(p.Add(a, v(u(d))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = s
	aX = c + 84
	*I(p.Add(a, v(u(d))+4)) = aX
	*I(p.Add(a, u(aW))) = aX
	cv = 12
	cw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	cx = cw + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(cx))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = o
	*H(p.Add(a, v(u(d))+1088)) = h(s)
	*B(p.Add(a, v(u(d))+1090)) = b(s)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	C = c + 56
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+62)), 0, 1))))
	aY = i(u(l)>>6) & 15
	if aY != 0 {
		goto s
	}
	aZ = 16384
t:
	a0 = aZ & 130560
	a1 = cy<<16&-131072 | a0
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a2 = i(u(l)>>1) & 15
	if a2 != 0 {
		goto u
	}
	R = a1 & 16645632
	a3 = a0
v:
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 2))) = h(R)
	cA = i(u(R) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+62)), 0, 1))) = b(cA)
	*I(p.Add(a, u(C))) = a3 | cz&-131072
	cB = Fn53329(m, l0, C, c+64)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto d
	}
	Fn57561(m, c+64)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto d
	}
	cH = Fn53157(m, c+64)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	S = cB
c:
	*J(p.Add(a, u(g))) = -1
	a4 = 0
	cJ = Fn53937(m, e, g, a4, S, a4)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 10 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 756
	*I(p.Add(a, v(u(c))+48)) = 518973
	c6 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = c6
	cL = *I(p.Add(a, k[30]))
	Fn52839(m, cL, c+24)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(e))+20))
	r = Fn9478(m, n)
	a = m.M
	if u(r) < 15 {
		goto x
	}
	cN = 0
	c7 = *J(p.Add(a, k[31]))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	c9 = *J(p.Add(a, k[32]))
	da = *J(p.Add(a, k[33]))
	db = *J(p.Add(a, k[34]))
	dc = *J(p.Add(a, k[35]))
	dd = *J(p.Add(a, k[36]))
	de = *J(p.Add(a, k[37]))
	df = *J(p.Add(a, k[38]))
	bh = 0
	T = 14870720
	ab = bh
	bi = bh
y:
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(j(v(c7^c8^c9^da^db^dc^dd^de^df)>>(uint(ab)%64)))&255<<6)), 0, 8)))
	bj = dg ^ bi
	bk = ab + 8
	if bk != 64 {
		T = T + 8
		ab = bk
		bi = bj
		goto y
	}
	cO = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	cP = m.T0[cO].(func(*base.Module, i, i) i)(m, n+8, r+-8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	V = 14870720
	bl = 0
	ac = 0
z:
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(V+base.I32_wrap_i64(j(v(bj)>>(uint(ac)%64)))&255<<6)), 0, 8)))
	bm = dh ^ bl
	bn = ac + 8
	if bn != 64 {
		V = V + 8
		bl = bm
		ac = bn
		goto z
	}
	bo = 0
	W = 14870720
	bp = bo
	ad = bo
A:
	di = *J(p.Add(a, base.MemoryEA(m, v(u(W+base.I32_wrap_i64(j(v(bm^base.I64_extend_i32_u(cP))>>(uint(ad)%64)))&255<<6)), 0, 8)))
	bq = di ^ bp
	br = ad + 8
	if br != 64 {
		W = W + 8
		bp = bq
		ad = br
		goto A
	}
	w = bq
e:
	cS = *I(p.Add(a, k[30]))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 40, 4)))
	Fn52871(m, c+64, a8+16, c+56)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	bF = 0
	x = 32
	bG = j(v(w) >> (uint(x) % 64))
	bH = j(v(ak) >> (uint(x) % 64))
	G = 4294967295
	bI = w & G
	bJ = ak & G
	bK = bI * bJ
	bL = j(v(bK)>>(uint(x)%64)) + bI*bH
	bM = bL&G + bG*bJ
	*J(p.Add(a, v(u(c))+8)) = bF*ak + bF*w + bG*bH + j(v(bL)>>(uint(x)%64)) + j(v(bM)>>(uint(x)%64))
	*J(p.Add(a, u(c))) = bM<<(uint(x)%64) | bK&G
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 40, 4)))
	al = *J(p.Add(a, v(u(c))+64))
	dz = *J(p.Add(a, v(u(c))+8))
	bN = w - al*dz
	if v(bN) < v(al) {
		goto B
	}
	bO = al
C:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(cU+base.I32_wrap_i64(bN-bO)<<2)), 0, 4)))
	if a9 == 0 {
		goto D
	}
	F = a9
E:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	cW = Fn9471(m, cV, n)
	a = m.M
	if cW == 0 {
		goto F
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	if ba != 0 {
		F = ba
		goto E
	}
D:
	Fn53916(m, e, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bb = e
G:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bc == 0 {
		goto H
	}
	aa = bc
I:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn59057(m, f, aa)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if bd != 0 {
		aa = bd
		goto I
	}
H:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 100, 4)))
	be = c4
	goto h
o:
	L = 33
	goto b
n:
	L = an<<1 | 33
	goto b
j:
	am = 3
	goto k
l:
	K = 2
	goto m
p:
	ao = i(u(l)>>4) & 192
	goto q
d:
	cE = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = Fn53157(m, c+64)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
s:
	aZ = i(512) << (uint(aY) % 32)
	goto t
u:
	R = a1 | 131072
	a3 = i(512) << (uint(a2) % 32) & 130048
	goto v
F:
	cZ = *I(p.Add(a, v(u(e))+100))
	Fn53922(m, e, cZ, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn59042(m, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bb = F
	goto G
w:
	Fn58989(m, 795281, 518973, 754)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 8 <= u(r) {
		goto J
	}
	D = 0
	af = -6002749292947317447
K:
	if r&7 == 0 {
		w = af
		goto e
	}
	if r&4 != 0 {
		goto L
	}
	E = D
	ag = 0
M:
	if r&2 == 0 {
		a7 = E
		ah = ag
		goto N
	}
	a6 = n + E
	du = j(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	dv = j(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 1, 1))))
	a7 = E + 2
	ah = du<<8 | dv<<16 | ag
N:
	if r&1 == 0 {
		bw = ah
		goto O
	}
	dw = j(*B(p.Add(a, base.MemoryEA(m, v(u(n+a7)), 0, 1))))
	bw = ah | dw
O:
	bx = 0
	Y = 14870720
	by = bx
	ai = bx
P:
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(Y+base.I32_wrap_i64(j(v(af)>>(uint(ai)%64)))&255<<6)), 0, 8)))
	bz = dx ^ by
	bA = ai + 8
	if bA != 64 {
		Y = Y + 8
		by = bz
		ai = bA
		goto P
	}
	bB = 0
	Z = 14870720
	bC = bB
	aj = bB
Q:
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(Z+base.I32_wrap_i64(j(v(bz^bw)>>(uint(aj)%64)))&255<<6)), 0, 8)))
	bD = dy ^ bC
	bE = aj + 8
	if bE != 64 {
		Z = Z + 8
		bC = bD
		aj = bE
		goto Q
	}
	w = bD
	goto e
J:
	cR = 0
	dj = *J(p.Add(a, k[31]))
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	dl = *J(p.Add(a, k[32]))
	dm = *J(p.Add(a, k[33]))
	dn = *J(p.Add(a, k[34]))
	do = *J(p.Add(a, k[35]))
	dp = *J(p.Add(a, k[36]))
	dq = *J(p.Add(a, k[37]))
	dr = *J(p.Add(a, k[38]))
	bs = 0
	X = 14870720
	bt = bs
	ae = bs
R:
	a5 = 8
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(X+base.I32_wrap_i64(j(v(dj^dk^dl^dm^dn^do^dp^dq^dr)>>(uint(ae)%64)))&255<<6)), 0, 8)))
	bu = ds ^ bt
	bv = ae + 8
	if bv != 64 {
		X = X + a5
		bt = bu
		ae = bv
		goto R
	}
	D = a5
	af = bu
	goto K
L:
	dt = j(*U(p.Add(a, base.MemoryEA(m, v(u(n+D)), 0, 4))))
	E = D | 4
	ag = dt << 24
	goto M
B:
	bO = 0
	goto C
}
func Fn54181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bx, c, by, bz, F, bA, bB, an, ao, l, o, G, e, ap, bC, bD i
	var aq, bE, bF, K, bG, bH, bI, ar, bJ, bK, bL, as, bM, bN, L, bO i
	var bP, bQ, at, bR, bS, bT, q, bU, bV, bW, bX, bY, bZ, b0, b1, r i
	var b2, b3, b4, b5, b6, b7, b8, b9, au, ca, cb, av, aw, cc, cd, ax i
	var ay, ce, cf, cg, d, ch, az, ci, cj, ck, cl, cm, cn, aA, co, cp i
	var cq, cr, aB, cs, ct, cu, cv, cw, aC, cx, cy, cz, cA, N, aD, aE i
	var cB, O, x, cC, cD, cE, aF, cF, cG, P, cH, cI, cJ, aG, cK, cL i
	var cM, aH, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 i
	var c1, c2, c3, c4, c5, Q, c6, c7, c8, c9, da, aI, db, dc, dd, aJ i
	var de, df, aK, R, aL, aM, aN, T, dg, dh, V, W, aO, di, aP, aQ i
	var aR, X, aS, Y, dj, dk, Z, aa, aT, dl, dm, ab, dn, do, aU, n i
	var aV, ac, dp, dq, aW, aX, aY, ad, s, f, ae, af, aZ, dr, a0, a1 i
	var a2, ag, a3, a4, a5, a6, a7, a8, a9, ds, ba, bb, dt, bc, bd, be i
	var ah, bf, bg, bh, bi, bj, bk, du, dv, dw, dx, t, g, ai, dy, dz i
	var y, dA, dB, dC, dD, dE, dF, bl, aj, dG, dH, w, dI, dJ, dK, dL i
	var dM, dN, dO, dP, ak, dQ, dR, dS, dT, dU, bm, dV, dW, bn, dX, dY i
	var dZ, d0, bo, d1, d2, al, d3, d4, d5, am, d6, d7, d8, d9, ea, eb i
	var ec, ed, ee, ef, eg, z, bp, eh, bq, br, ei, ej, ek, el, em, en i
	var A, C, D, eo, ep, eq, er, bs, E, bt, es, bu, bv, bw i
	var et, eu, ev, ew, ex, ey, ez, eA, eB j
	_, _, _, _, _, _, _ = cc, cq, cu, cK, dE, eh, es
	bx = m.G0
	c = bx - 1776
	m.G0 = c
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 316, 4)))
	F = m.T0[bz].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(a, u(F)))
	ao = an
	l = an
	o = 10
n:
	if ao != bB {
		goto o
	}
	bw = o
p:
	m.G0 = c + 1776
	return bw
c:
	return 0
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = G + 32
	if G != 0 {
		goto q
	}
	ap = 0
r:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+-48)), 0, 4)))
	aq = ap + bD
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	K = m.T0[bF].(func(*base.Module, i) i)(m, aq)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if bI < 0 {
		goto s
	}
	ar = K
t:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if bJ != 35 {
		goto u
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK+-48)), 0, 4)))
	as = e + bL
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 20, 4)))
	L = m.T0[bN].(func(*base.Module, i) i)(m, as)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if bQ < 0 {
		goto v
	}
	at = L
w:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))))
	if bR == 102 {
		bs = o
		goto x
	}
u:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 84, 4)))
	q = m.T0[bT].(func(*base.Module, i) i)(m, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if bV < 0 {
		goto y
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 4))) = bW
	et = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 8))) = et
z:
	b0 = *I(p.Add(a, u(e)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 92, 4)))
	r = m.T0[b1].(func(*base.Module, i) i)(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto g
	}
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if b3 < 0 {
		goto A
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1096)), 0, 4))) = b4
	eu = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1088, 8))) = eu
B:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4)))
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1115, 1))))
	if b9 < 0 {
		goto C
	}
	au = c + 1104
D:
	ca = *I(p.Add(a, v(u(c))+1088))
	cb = i(*S(p.Add(a, v(u(c))+1099)))
	if cb < 0 {
		goto E
	}
	av = c + 1088
F:
	aw = 0
	cc = Fn26991(m, c+1120, 655, au, av, aw, aw, c+1087)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ax = 68
	ay = 0
	ce = i(*B(p.Add(a, v(u(c))+1087)))
	if ce != 0 {
		A = o
		C = ax
		D = ay
		goto h
	}
	cf = Fn52861(m, c+48, c+1120)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		A = o
		C = ax
		D = ay
		goto h
	}
	d = Fn54267(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cj = Fn9478(m, az)
	a = m.M
	ck = Fn59051(m, ci, az, cj+1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ck
	Fn54268(m, d, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	switch cn + -1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
i:
	cw = *I(p.Add(a, u(d)))
	aC = c + 48
	cx = Fn9478(m, aC)
	a = m.M
	cy = Fn59051(m, cw, aC, cx+1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = cy
	Fn54269(m, d, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+20))
	aD = 47
	aE = Fn9470(m, N, aD)
	a = m.M
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if cB == aD {
		goto I
	}
	O = 0
J:
	if O != 0 {
		goto K
	}
	x = 0
L:
	if x == 0 {
		goto M
	}
	base.MemoryCopy(m, c+1120, N, x)
M:
	cC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1120+x)), 0, 1))) = b(cC)
	cD = *I(p.Add(a, u(e)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD+-48)), 0, 4)))
	aF = e + cE
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 20, 4)))
	P = m.T0[cG].(func(*base.Module, i) i)(m, aF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if cJ < 0 {
		goto N
	}
	aG = P
O:
	*I(p.Add(a, v(u(c))+20)) = aG
	*I(p.Add(a, v(u(c))+16)) = c + 1120
	cK = Fn9423(m, c+48, 1024, 175013, c+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, u(d)))
	aH = c + 48
	cN = Fn9478(m, aH)
	a = m.M
	cO = Fn59051(m, cM, aH, cN+1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = cO
	cQ = *I(p.Add(a, u(e)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 60, 4)))
	cS = m.T0[cR].(func(*base.Module, i) i)(m, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	switch cS + -1 {
	case 0, 4:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	default:
	}
e:
	c2 = *I(p.Add(a, u(e)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 68, 4)))
	c4 = m.T0[c3].(func(*base.Module, i) i)(m, e)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Q = c4 + -1
	if 4 < u(Q) {
		goto j
	}
	if i(base.Ui32(i(29))>>(uint(Q&255)%32))&1 == 0 {
		goto j
	}
	c6 = i(*H(p.Add(a, v(u(d))+8)))
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q<<1)), 11154160, 2))))
	c8 = c6 | c7
	*H(p.Add(a, v(u(d))+8)) = h(c8)
j:
	c9 = *I(p.Add(a, u(e)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 104, 4)))
	aI = m.T0[da].(func(*base.Module, i) i)(m, e)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	dd = *I(p.Add(a, u(aI)))
	aJ = dc - dd
	de = i(*H(p.Add(a, v(u(d))+8)))
	df = i(u(aJ)>>2)&1023 | de&64512
	*H(p.Add(a, v(u(d))+8)) = h(df)
	aK = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	aM = aJ & 4092
	aN = (aM + 7) & 8184
	ev = j(*U(p.Add(a, v(u(R))+28)))
	if v(base.I64_extend_i32_u(aL)+base.I64_extend_i32_u(aN)) <= v(ev) {
		V = R
		W = aL
		goto k
	}
	T = Fn59052(m, aK, aM)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if T != 0 {
		goto T
	}
	aO = 0
U:
	*I(p.Add(a, v(u(d))+24)) = aO
	di = i(*H(p.Add(a, v(u(d))+8)))
	aP = di << 2 & 4092
	aQ = (aP + 7) & 8184
	aR = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	ew = j(*U(p.Add(a, v(u(X))+28)))
	if v(base.I64_extend_i32_u(aQ)+base.I64_extend_i32_u(aS)) <= v(ew) {
		Z = X
		aa = aS
		goto l
	}
	Y = Fn59052(m, aR, aP)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if Y != 0 {
		goto V
	}
	aT = 0
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = aT
	dl = *I(p.Add(a, u(e)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 104, 4)))
	ab = m.T0[dm].(func(*base.Module, i) i)(m, e)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	aU = *I(p.Add(a, u(ab)))
	n = aU
	aV = aU
	ac = 0
X:
	if aV != do {
		goto Y
	}
	if l4 != 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+28)) = 4414
	*I(p.Add(a, v(u(c))+24)) = 517148
	dp = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	ex = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ex
	Fn52839(m, dp, c+8)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
Z:
	aW = *I(p.Add(a, v(u(l0))+20))
	aX = 305588
	aY = i(*S(p.Add(a, base.MemoryEA(m, 305588, 0, 1))))
	ad = aY & 255
	if ad != 0 {
		goto aa
	}
	g = aW
b:
	ai = Fn53952(m, d, l2, 0, 1, l3, base.B2i32(g != 0))
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if l4 != 0 {
		goto m
	}
	dz = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(dz))
	dA = base.AtomicLoad32_8u(m, y, i(28))
	if dA != 1 {
		goto m
	}
	dB = 0
	base.AtomicStore32_8(m, y, i(28), dB)
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn57688(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 0
	dF = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = dF + 1
m:
	if ai == 10 {
		goto ab
	}
	A = ai
	C = ai
	D = 0
h:
	eo = i(*S(p.Add(a, v(u(c))+1099)))
	if -1 < eo {
		goto ac
	}
	ep = *I(p.Add(a, v(u(c))+1088))
	Fn9058(m, ep)
	a = m.M
ac:
	eq = i(*S(p.Add(a, v(u(c))+1115)))
	if -1 < eq {
		goto ad
	}
	er = *I(p.Add(a, v(u(c))+1104))
	Fn9058(m, er)
	a = m.M
ad:
	if D == 0 {
		bw = C
		goto p
	}
	bs = A
x:
	E = *I(p.Add(a, v(u(F))+4))
	bt = l + 4
	es = base.B2i32(l == E)
	if l == E {
		goto ae
	}
	bu = bt
af:
	if l == E {
		goto ag
	}
	bv = bt
ah:
	ao = bu
	l = bv
	o = bs
	goto n
q:
	ap = e
	goto r
s:
	ar = bH
	goto t
v:
	at = bP
	goto w
y:
	bX = *I(p.Add(a, u(q)))
	bY = *I(p.Add(a, v(u(q))+4))
	Fn16351(m, c+1104, bX, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	goto z
g:
	el = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	em = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1115, 1))))
	if -1 < em {
		goto ai
	}
	en = *I(p.Add(a, v(u(c))+1104))
	Fn9058(m, en)
	a = m.M
ai:
	{
		m.ExcTag = u(el)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	goto c
A:
	b5 = *I(p.Add(a, u(r)))
	b6 = *I(p.Add(a, v(u(r))+4))
	Fn16351(m, c+1088, b5, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto g
	}
	goto B
a:
	ei = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1099, 1))))
	if -1 < ej {
		goto aj
	}
	ek = *I(p.Add(a, v(u(c))+1088))
	Fn9058(m, ek)
	a = m.M
aj:
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto g
C:
	au = b8
	goto D
E:
	av = ca
	goto F
G:
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 108, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 48, 4)))
	cu = m.T0[ct].(func(*base.Module, i, i) i)(m, aB, c+48)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto i
H:
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 108, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 48, 4)))
	cq = m.T0[cp].(func(*base.Module, i, i) i)(m, aA, c+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto i
I:
	O = aE
	goto J
K:
	x = O - N
	goto L
N:
	aG = cI
	goto O
S:
	c0 = i(*H(p.Add(a, v(u(d))+8)))
	c1 = c0&1023 | 8192
	*H(p.Add(a, v(u(d))+8)) = h(c1)
	goto e
R:
	cY = i(*H(p.Add(a, v(u(d))+8)))
	cZ = cY&1023 | 4096
	*H(p.Add(a, v(u(d))+8)) = h(cZ)
	goto e
Q:
	cW = i(*H(p.Add(a, v(u(d))+8)))
	cX = cW & 1023
	*H(p.Add(a, v(u(d))+8)) = h(cX)
	goto e
P:
	cU = i(*H(p.Add(a, v(u(d))+8)))
	cV = cU&1023 | 32768
	*H(p.Add(a, v(u(d))+8)) = h(cV)
	goto e
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4))) = W + aN
	aO = V + W
	goto U
T:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	V = T
	W = dh
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4))) = aa + aQ
	aT = Z + aa
	goto W
V:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	Z = Y
	aa = dk
	goto l
ak:
	ee = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(ee+bm)), 0, 4))) = d7
	ef = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ef {
		goto al
	}
	eg = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, eg)
	a = m.M
al:
	z = *I(p.Add(a, v(u(ab))+4))
	bp = n + 4
	eh = base.B2i32(n == z)
	if n == z {
		goto am
	}
	bq = bp
an:
	if n == z {
		goto ao
	}
	br = bp
ap:
	n = br
	aV = bq
	ac = ac + 1
	goto X
ab:
	Fn54275(m, l0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	Fn54272(m, l0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	A = 10
	C = 68
	D = 1
	goto h
Y:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = bl + 4
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 36, 4)))
	w = m.T0[dH].(func(*base.Module, i) i)(m, aj)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if dJ < 0 {
		goto aq
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = dK
	ey = *J(p.Add(a, u(w)))
	*J(p.Add(a, v(u(c))+32)) = ey
ar:
	dO = *I(p.Add(a, v(u(c))+32))
	dP = i(*S(p.Add(a, v(u(c))+43)))
	if dP < 0 {
		goto as
	}
	ak = c + 32
at:
	dQ = *I(p.Add(a, u(d)))
	dR = Fn9478(m, ak)
	a = m.M
	dS = Fn59051(m, dQ, ak, dR+1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto f
	}
	dU = *I(p.Add(a, v(u(d))+40))
	bm = ac << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(dU+bm)), 0, 4))) = dS
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 20, 4)))
	bn = m.T0[dW].(func(*base.Module, i) i)(m, aj)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto f
	}
	dY = *I(p.Add(a, u(d)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ+-48)), 0, 4)))
	bo = bn + d0
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 20, 4)))
	al = m.T0[d2].(func(*base.Module, i) i)(m, bo)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto f
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	d5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 11, 1))))
	if d5 < 0 {
		goto au
	}
	am = al
av:
	d6 = Fn9478(m, am)
	a = m.M
	d7 = Fn59051(m, dY, am, d6+1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto f
	}
	goto ak
aa:
	s = 0
	f = Fn9469(m, aW, aY)
	a = m.M
	if f == s {
		t = s
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, 305588, 1, 1))))
	if ae != 0 {
		goto aw
	}
	g = f
	goto b
d:
	g = t
	goto b
aw:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if af == 0 {
		t = s
		goto d
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, 305588, 2, 1))))
	if aZ != 0 {
		goto ax
	}
	dr = i(*B(p.Add(a, u(f))))
	a0 = 8
	a1 = dr<<(uint(a0)%32) | af
	a2 = ad<<(uint(a0)%32) | ae
	if a1 != a2 {
		goto ay
	}
	g = f
	goto b
ax:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if a9 == 0 {
		t = s
		goto d
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, 305588, 3, 1))))
	if ds != 0 {
		goto az
	}
	ba = 8
	bb = 16
	dt = i(*B(p.Add(a, u(f))))
	bc = 24
	bd = a9<<(uint(ba)%32) | af<<(uint(bb)%32) | dt<<(uint(bc)%32)
	be = ae<<(uint(bb)%32) | ad<<(uint(bc)%32) | aZ<<(uint(ba)%32)
	if bd != be {
		goto aA
	}
	g = f
	goto b
ay:
	ag = f
	a3 = a1
aB:
	a4 = ag + 1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+2)), 0, 1))))
	a6 = a5 & 255
	if a6 == 0 {
		goto aC
	}
	a7 = a3<<8&65280 | a6
	if a7 != a2 {
		ag = a4
		a3 = a7
		goto aB
	}
aC:
	if a5&255 != 0 {
		goto aD
	}
	a8 = 0
aE:
	g = a8
	goto b
aD:
	a8 = a4
	goto aE
az:
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	if du == 0 {
		t = s
		goto d
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, 305588, 4, 1))))
	if dv != 0 {
		goto aF
	}
	dw = Fn9490(m, f, aX)
	a = m.M
	g = dw
	goto b
aA:
	ah = f
	bf = bd
aG:
	bg = ah + 1
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+3)), 0, 1))))
	bi = bh & 255
	if bi == 0 {
		goto aH
	}
	bj = (bf | bi) << 8
	if bj != be {
		ah = bg
		bf = bj
		goto aG
	}
aH:
	if bh&255 != 0 {
		goto aI
	}
	bk = 0
aJ:
	g = bk
	goto b
aI:
	bk = bg
	goto aJ
aF:
	dx = Fn9491(m, f, aX)
	a = m.M
	t = dx
	goto d
aq:
	dL = *I(p.Add(a, u(w)))
	dM = *I(p.Add(a, v(u(w))+4))
	Fn16351(m, c+32, dL, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ar
as:
	ak = dO
	goto at
f:
	d9 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ea {
		goto aK
	}
	eb = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, eb)
	a = m.M
aK:
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto a
au:
	am = d4
	goto av
am:
	bq = z
	goto an
ao:
	br = n
	goto ap
ae:
	bu = E
	goto af
ag:
	bv = l
	goto ah
}
func Fn54751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var y, at, c, d, au, z, n, av, aw, ax, A, g, o, ay, az, f i
	var aA, C, aB, aC, D, E, aD, q, aE, aF, aG, aH, aI, aJ, aK, F i
	var aL, aM, G, aN, K, aO, L, aP, N, aQ, O, aR, r, P, aS, aT i
	var aU, e, aV, Q, R, S, T, V, aW, W, s, X, Y, Z, aX, aa i
	var aY, l, ab, ac, ad, aZ, ae, af, a0, t, ag, a1, ah, a2, ai, a3 i
	var a4, aj, ak, a5, al, w, a6, a7, a8, am, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, an, bi, ao, ap, bj, x, aq, bk, bl, bm, ar i
	var as, bn, bo j
	_, _, _, _, _, _, _, _ = aF, aH, aJ, a7, ba, bd, bf, bl
	y = 0
	at = m.G0
	c = at - 880
	m.G0 = c
	d = Fn59055(m, y, 1024, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	z = d + 16
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = as
	n = d + 24
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = av
	*I(p.Add(a, u(z))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	ax = aw + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ax))
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l3
	*I(p.Add(a, v(u(c))+8)) = l2
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = bn
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = A
	g = c + 724
	o = 4
g:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[39]))), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = ay
	Fn54699(m, c+8, c+48, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = Fn54746(m, c+48, A, 5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 6, 2))))
	D = aC & 32767
	E = Fn52007(m, D, 16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	q = Fn52838(m, c+720, 1, 12286)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4))) = 295
	*I(p.Add(a, v(u(c))+872)) = 505868
	aF = Fn9639(m, g, 1516771, 33)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = Fn8119(m, g, D)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	bl = Fn59017(m, q)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ap == 0 {
		goto i
	}
	x = ap
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn59057(m, d, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aq != 0 {
		x = aq
		goto j
	}
i:
	m.G0 = c + 880
	return ao
k:
	bi = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 1))) = b(bi)
	ao = 10
	goto c
d:
	ao = 1000
	goto c
h:
	if E == 15078284 {
		goto l
	}
	F = 12
m:
	aL = *I(p.Add(a, u(C)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	G = 255
	Fn59046(m, f, d, 442081, F, aM, 336, 1, -1, G, G)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = 255
	Fn59046(m, f, d, 457116, 6, 768, 8, 1, -1, K, K)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = 255
	Fn59046(m, f, d, 457177, 6, 768, 8, 1, -1, L, L)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = 255
	Fn59046(m, f, d, 72611, 6, 768, 4, 1, -1, N, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = 255
	Fn59046(m, f, d, 62712, 5, 4129536, 0, 1, -1, O, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = 0
	P = Fn58110(m, c+716, r, r, l0, r)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if P != 10 {
		al = P
		goto n
	}
	aT = *I(p.Add(a, v(u(c))+716))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 36, 4)))
	e = Fn59045(m, c+48, 957081, aU, 3, 2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	R = 1
	S = 1023
	T = (Q + R) & S
	V = -1024
	*I(p.Add(a, v(u(e))+40)) = T | Q&V
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	W = 12
	s = aW + T*W
	X = -8
	*I(p.Add(a, base.MemoryEA(m, v(u(s+X)), 0, 4))) = 442081
	Y = -4
	Z = s + Y
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	ar = -2
	aa = s + ar
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	l = 16
	ab = 12578816
	ac = (aX | aY<<(uint(l)%32)) & ab
	*H(p.Add(a, u(Z))) = h(ac)
	ad = 4194304
	aZ = i(u(ac|ad) >> (uint(l) % 32))
	*B(p.Add(a, u(aa))) = b(aZ)
	ae = *I(p.Add(a, v(u(e))+40))
	af = (ae + R) & S
	*I(p.Add(a, v(u(e))+40)) = af | ae&V
	a0 = *I(p.Add(a, v(u(e))+60))
	t = a0 + af*W
	ag = t + Y
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	ah = t + ar
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	ai = (a1 | a2<<(uint(l)%32)) & ab
	*H(p.Add(a, u(ag))) = h(ai)
	a3 = i(u(ai|ad) >> (uint(l) % 32))
	*B(p.Add(a, u(ah))) = b(a3)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+X)), 0, 4))) = 457116
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	aj = 0
	ak = Fn58112(m, e, l0, aj, aj)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+232)) = a4
	if ak == 10 {
		goto o
	}
	al = ak
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = al
	*I(p.Add(a, v(u(c))+716)) = 0
	w = Fn52838(m, c+720, 2, 12291)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150336
	a7 = Fn9639(m, g, 1523140, 33)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto e
	}
	am = c + 48
	a9 = Fn9478(m, am)
	a = m.M
	ba = Fn9639(m, g, am, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto e
	}
	bf = Fn59015(m, w)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
o:
	bh = *I(p.Add(a, v(u(c))+716))
	if bh == 0 {
		goto d
	}
	an = o + 8
	if an == 52 {
		goto k
	}
	o = an
	goto g
b:
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59017(m, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = 1
	goto m
e:
	bc = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = Fn59015(m, w)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
	goto d
}
func Fn56341(m *base.Module, l0 int32) int32 {
	a := m.M
	var aR, b, aS, aT, aU, E, aV, aW, F, aX, aY, aZ, a0, a1, o, a2 i
	var a3, G, a4, a5, a6, a7, a8, a9, ba, K, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, L, bo, bp, N, bq, br, bs, O, bt i
	var bu, q, bv, P, Q, c, bw, R, r, T, bx, by, U, bz, bA, s i
	var bB, bC, bD, V, bE, bF, bG, bH, W, f, bI, X, Y, Z, bJ, bK i
	var aa, bL, bM, bN, ab, bO, bP, t, bQ, ac, ad, d, bR, ae, w, af i
	var bS, bT, ag, bU, bV, x, bW, bX, bY, ah, bZ, b0, b1, b2, ai, g i
	var b3, aj, ak, al, b4, b5, b6, b7, b8, b9, am, ca, cb, an, cc, cd i
	var ce, cf, cg, ch, ci, cj, ao, ck, cl, ap, cm, cn, co, cp, cq, y i
	var cr, cs, aq, ct, cu, cv, cw, cx, cy, cz, ar, cA, cB, cC, cD, cE i
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU i
	var as, cV, cW, cX, z, cY, cZ, at, c0, c1, c2, c3, c4, c5, c6, c7 i
	var c8, c9, da, db, dc, dd, au, de, df, dg, dh, av, di, dj, dk, dl i
	var dm, dn, aw, do, dp, dq, dr, ax, ds, dt, du, dv, dw, dx, dy, dz i
	var dA, A, dB, dC, ay, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN i
	var dO, dP, dQ, az, dR, dS, dT, dU, aA, dV, dW, dX, dY, dZ, d0, aB i
	var d1, d2, d3, d4, aC, d5, d6, d7, d8, d9, ea, eb, aD, ec, ed, ee i
	var ef, eg, eh, aE, ei, aF, ej, ek, B, el, aG, aH, e, aI, em, en i
	var eo, ep, C, eq, er, es, et, eu, ev, ew, ex, ey, aJ, h, ez, aK i
	var aL, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, l, eK, aM, eL, eM i
	var aN, eN, eO, eP, eQ, eR, D, eS, eT, aO, eU, eV, eW, eX, eY, eZ i
	var e0, aP, e1, e2, aQ, e3, e4, e5, e6, e7, e8, e9, n i
	var fa, fb, fc, fd, fe, ff, fg, fh, fi j
	_, _, _, _, _ = bI, b3, ch, es, ez
	aR = m.G0
	b = aR - 64
	m.G0 = b
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aS)), 88, 2))))
	switch aT + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	l = 0
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if eK == l {
		n = l
		goto c
	}
	aM = *I(p.Add(a, v(u(l0))+52))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 40, 4)))
	aN = m.T0[eM].(func(*base.Module, i) i)(m, aM)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(eO)), 232, 4)))
	eQ = m.T0[eP].(func(*base.Module, i) i)(m, aN)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		goto m
	}
	D = *I(p.Add(a, v(u(l0))+52))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 36, 4)))
	aO = m.T0[eT].(func(*base.Module, i) i)(m, D)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 344, 4)))
	eX = m.T0[eW].(func(*base.Module, i) i)(m, aO)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 4)))
	if D != e0 {
		n = l
		goto c
	}
m:
	aP = *I(p.Add(a, v(u(l0))+52))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 40, 4)))
	aQ = m.T0[e2].(func(*base.Module, i) i)(m, aP)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e4)), 196, 4)))
	e6 = m.T0[e5].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *I(p.Add(a, v(u(l0))+56))
	fi = *J(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 8)))
	Fn54136(m, e6, fi)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	n = l
c:
	m.G0 = b + 64
	return n
e:
	n = 1
	goto c
i:
	Fn56342(m, l0, 0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto b
k:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn58918(m, cN, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	cQ = *I(p.Add(a, v(u(l0))+48))
	Fn54140(m, cP, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *I(p.Add(a, v(u(l0))+24))
	cT = *I(p.Add(a, v(u(l0))+40))
	cU = *I(p.Add(a, v(u(l0))+44))
	as = l0 + 12
	Fn56332(m, cS, cT, cU, l0, as)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *I(p.Add(a, v(u(l0))+12))
	cX = *I(p.Add(a, v(u(l0))+16))
	if cW == cX {
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+52))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 36, 4)))
	at = m.T0[cZ].(func(*base.Module, i) i)(m, z)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 344, 4)))
	c3 = m.T0[c2].(func(*base.Module, i) i)(m, at)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if z != c6 {
		goto f
	}
	c7 = *I(p.Add(a, v(u(l0))+24))
	c8 = *I(p.Add(a, v(u(l0))+40))
	c9 = *I(p.Add(a, v(u(l0))+44))
	da = *I(p.Add(a, v(u(l0))+36))
	db = Fn56336(m, c7, c8, c9, da)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto n
	}
	dd = *I(p.Add(a, v(u(l0))+24))
	au = *I(p.Add(a, v(u(l0))+52))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 40, 4)))
	dg = m.T0[df].(func(*base.Module, i) i)(m, au)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+48))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 36, 4)))
	dk = m.T0[dj].(func(*base.Module, i) i)(m, av)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *I(p.Add(a, v(u(l0))+36))
	Fn54143(m, dd, dg, dk, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+48))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 36, 4)))
	dq = m.T0[dp].(func(*base.Module, i) i)(m, aw)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+52))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 40, 4)))
	du = m.T0[dt].(func(*base.Module, i) i)(m, ax)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *I(p.Add(a, v(u(l0))+36))
	dx = Fn54152(m, dq, du, dw, as)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto e
	}
f:
	dz = *I(p.Add(a, u(l0)))
	dA = *I(p.Add(a, v(u(l0))+4))
	if dz == dA {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+52))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 36, 4)))
	ay = m.T0[dC].(func(*base.Module, i) i)(m, A)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 344, 4)))
	dG = m.T0[dF].(func(*base.Module, i) i)(m, ay)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4)))
	if A != dJ {
		goto g
	}
	dK = *I(p.Add(a, v(u(l0))+24))
	dL = *I(p.Add(a, v(u(l0))+40))
	dM = *I(p.Add(a, v(u(l0))+44))
	dN = *I(p.Add(a, v(u(l0))+36))
	dO = Fn56336(m, dK, dL, dM, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto o
	}
	dQ = *I(p.Add(a, v(u(l0))+24))
	az = *I(p.Add(a, v(u(l0))+52))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 40, 4)))
	dT = m.T0[dS].(func(*base.Module, i) i)(m, az)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+48))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 36, 4)))
	dX = m.T0[dW].(func(*base.Module, i) i)(m, aA)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *I(p.Add(a, v(u(l0))+36))
	Fn54143(m, dQ, dT, dX, dZ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+48))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 36, 4)))
	d3 = m.T0[d2].(func(*base.Module, i) i)(m, aB)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l0))+52))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 40, 4)))
	d7 = m.T0[d6].(func(*base.Module, i) i)(m, aC)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, v(u(l0))+36))
	ea = Fn54153(m, d3, d7, d9, l0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		goto e
	}
	aD = *I(p.Add(a, v(u(l0))+52))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 40, 4)))
	ee = m.T0[ed].(func(*base.Module, i) i)(m, aD)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *I(p.Add(a, v(u(l0))+36))
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(eg)), 8, 8)))
	Fn54167(m, ee, fe)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
g:
	aE = *I(p.Add(a, v(u(l0))+36))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 128, 4)))
	*I(p.Add(a, v(u(aE))+128)) = ei + 1
	aF = *I(p.Add(a, v(u(l0))+52))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 148, 4)))
	B = m.T0[ek].(func(*base.Module, i) i)(m, aF)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if aG == aH {
		goto p
	}
	e = aG
q:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 48, 4)))
	eo = m.T0[en].(func(*base.Module, i) i)(m, aI+4)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto h
	}
	C = Fn11138(m, b+36, 454064)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto h
	}
	er = *I(p.Add(a, v(u(l0))+32))
	ff = *J(p.Add(a, base.MemoryEA(m, v(u(er)), 48, 8)))
	es = Fn27204(m, eo, C, ff)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto r
	}
	ex = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < ex {
		goto s
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, ey)
	a = m.M
s:
	aJ = e + 4
	h = *I(p.Add(a, v(u(B))+4))
	ez = base.B2i32(e == h)
	if e == h {
		goto t
	}
	aK = aJ
u:
	if e == h {
		goto v
	}
	aL = aJ
w:
	if aL != aH {
		e = aK
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 267
	*I(p.Add(a, v(u(b))+28)) = 504303
	eA = *I(p.Add(a, v(u(l0))+32))
	fh = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+16)) = fh
	Fn58108(m, eA, b+16)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *I(p.Add(a, v(u(l0))+28))
	eD = *I(p.Add(a, v(u(l0))+36))
	Fn56164(m, eC, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *I(p.Add(a, v(u(l0))+32))
	Fn58109(m, eF)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 36, 4)))
	N = m.T0[bp].(func(*base.Module, i) i)(m, L)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+-148)), 0, 4)))
	O = N + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 112, 4)))
	q = m.T0[bu].(func(*base.Module, i) i)(m, O)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if P == Q {
		goto d
	}
	c = P
x:
	bw = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r != 0 {
		goto y
	}
	T = bw
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+-48)), 0, 4)))
	U = T + by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 20, 4)))
	s = m.T0[bA].(func(*base.Module, i) i)(m, U)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if bD < 0 {
		goto A
	}
	V = s
B:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 32, 4)))
	bG = m.T0[bF].(func(*base.Module, i, i, i) i)(m, R, V, 967292)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto C
	}
	W = c + 4
	f = *I(p.Add(a, v(u(q))+4))
	bI = base.B2i32(c == f)
	if c == f {
		goto D
	}
	X = W
E:
	if c == f {
		goto F
	}
	Y = W
G:
	if Y != Q {
		c = X
		goto x
	}
d:
	Fn56342(m, l0, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 40, 4)))
	ap = m.T0[cl].(func(*base.Module, i) i)(m, ao)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 232, 4)))
	cp = m.T0[co].(func(*base.Module, i) i)(m, ap)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto H
	}
	y = *I(p.Add(a, v(u(l0))+52))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 36, 4)))
	aq = m.T0[cs].(func(*base.Module, i) i)(m, y)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 344, 4)))
	cw = m.T0[cv].(func(*base.Module, i) i)(m, aq)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	if y != cz {
		goto I
	}
H:
	ar = *I(p.Add(a, v(u(l0))+52))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 40, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, ar)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *I(p.Add(a, v(u(l0))+36))
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(cE)), 8, 8)))
	Fn54167(m, cC, fc)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 234
	*I(p.Add(a, v(u(b))+48)) = 504303
	cG = *I(p.Add(a, v(u(l0))+32))
	fd = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+8)) = fd
	Fn58108(m, cG, b+8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, v(u(l0))+28))
	cJ = *I(p.Add(a, v(u(l0))+36))
	Fn56164(m, cI, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, v(u(l0))+32))
	Fn58109(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
l:
	Fn56342(m, l0, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	F = m.T0[aW].(func(*base.Module, i) i)(m, E)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 232, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, F)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto J
	}
	o = *I(p.Add(a, v(u(l0))+52))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	G = m.T0[a3].(func(*base.Module, i) i)(m, o)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 344, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, G)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if o != ba {
		goto K
	}
J:
	K = *I(p.Add(a, v(u(l0))+52))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, K)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l0))+36))
	fa = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 8)))
	Fn54167(m, bd, fa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 214
	*I(p.Add(a, v(u(b))+56)) = 504303
	bh = *I(p.Add(a, v(u(l0))+32))
	fb = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, u(b))) = fb
	Fn58108(m, bh, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l0))+28))
	bk = *I(p.Add(a, v(u(l0))+36))
	Fn56164(m, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l0))+32))
	Fn58109(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto b
	}
a:
	return 0
C:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 40, 4)))
	aa = m.T0[bK].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+-148)), 0, 4)))
	ab = aa + bN
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 112, 4)))
	t = m.T0[bP].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ac == ad {
		goto L
	}
	d = ac
M:
	bR = 0
	ae = *I(p.Add(a, k[4]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w != 0 {
		goto N
	}
	af = bR
O:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+-48)), 0, 4)))
	ag = af + bT
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 20, 4)))
	x = m.T0[bV].(func(*base.Module, i) i)(m, ag)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if bY < 0 {
		goto P
	}
	ah = x
Q:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 112, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 32, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, i, i) i)(m, ae, ah, 967292)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto d
	}
	ai = d + 4
	g = *I(p.Add(a, v(u(t))+4))
	b3 = base.B2i32(d == g)
	if d == g {
		goto R
	}
	aj = ai
S:
	if d == g {
		goto T
	}
	ak = ai
U:
	if ak != ad {
		d = aj
		goto M
	}
L:
	al = *I(p.Add(a, v(u(l0))+52))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 40, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, al)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn56339(m, b6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+52))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 40, 4)))
	an = m.T0[cb].(func(*base.Module, i) i)(m, am)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 296, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, an)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn56340(m, cf, b8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
y:
	T = r + 32
	goto z
A:
	V = bC
	goto B
D:
	X = c
	goto E
F:
	Y = f
	goto G
N:
	af = w + 32
	goto O
P:
	ah = bX
	goto Q
R:
	aj = d
	goto S
T:
	ak = g
	goto U
n:
	Fn58989(m, 1433752, 504303, 165)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1433752, 504303, 127)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eu = i(m.ExcTag)
	fg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ev = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < ev {
		goto V
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, ew)
	a = m.M
V:
	{
		m.ExcTag = u(eu)
		m.ExcVals[0] = v(fg)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
t:
	aK = e
	goto u
v:
	aL = h
	goto w
}
func Fn57307(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var bg, c, bh, bi, ac, ad, H, bj, bk, bl, n, bm, ae, af, ag, bn i
	var bo, K, o, ah, L, ai, aj, ak, bp, al, N, am, an, bq, br, ao i
	var ap, bs, bt, bu, bv, bw, bx, by, aq, bz, bA, ar, q, bB, bC, bD i
	var bE, r, bF, as, at, au, bG, bH, O, s, av, P, aw, ax, ay, bI i
	var az, Q, aA, bJ, bK, aB, aC, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var aD, bU, bV, bW, bX, aE, bY, bZ, b0, b1, b2, b3, b4, b5, t, b6 i
	var b7, R, b8, w, b9, aF, aG, aH, ca, cb, T, x, aI, U, aJ, aK i
	var aL, cc, aM, V, cd, ce, W, aN, cf, cg, ch, ci, cj, ck, cl, y i
	var cm, aO, aP, aQ, cn, co, X, z, aR, Y, aS, aT, aU, cp, aV, Z i
	var cq, cr, aW, aX, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, d i
	var aY, aa, cD, aZ, a0, cE, cF, cG, cH, cI, cJ, A, C, cK, cL, cM i
	var cN, cO, cP, cQ, cR, cS, e, a1, a2, cT, a3, a4, cU, cV, cW, cX i
	var cY, cZ, D, c0, c1, c2, c3, c4, c5, c6, c7, c8, f, a5, a6, c9 i
	var a7, a8, da, db, dc, dd, de, df, g, dg, dh, di, dj, dk, dl, E i
	var F, dm, dn, do, dp, dq, h, a9, ba, dr, bb, bc, ds, dt, du, dv i
	var dw, dx, l, dy, dz, dA, dB, dC, dD, bd, be, dE, dF, G i
	var dG, ab, dH, bf, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bM, b0, cg, ct, cD, cE, cL, cT, cU, c1, c9, da, dh, dm, dr
	_, _, _ = ds, dz, dE
	bg = m.G0
	c = bg - 13008
	m.G0 = c
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if bi < 0 {
		goto s
	}
	ac = l0
t:
	ad = 0
	H = Fn57622(m, ac, c+736, ad, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if H == 10 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4))) = 11200428
	bk = *I(p.Add(a, u(l0)))
	bl = i(*S(p.Add(a, v(u(l0))+11)))
	n = Fn15420(m, c+588)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4))) = 1
	*I(p.Add(a, v(u(c))+728)) = l2
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if af == ae {
		goto g
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if bn == 0 {
		goto g
	}
	bo = Fn11504(m, ag, l2)
	a = m.M
	N = bo
h:
	if H == 1504 {
		goto v
	}
	am = 411118
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = am
	if bl < 0 {
		goto x
	}
	an = l0
y:
	*I(p.Add(a, v(u(c))+96)) = an
	*J(p.Add(a, v(u(c))+104)) = j(v(l1) >> 20)
	bq = Fn9423(m, c+4816, 8192, N, c+96)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		l = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4800, 8))) = 0
	if u(bq+-1) <= 8190 {
		goto z
	}
	ao = 0
	h = ao
	a9 = ao
	ba = 0
A:
	dr = base.B2i32(base.I32_extend8_s(h) < 0)
	if base.I32_extend8_s(h) < 0 {
		goto B
	}
	bb = c + 4800
C:
	if base.I32_extend8_s(h) < 0 {
		goto D
	}
	bc = h & 255
E:
	ds = Fn9639(m, n, bb, bc)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto F
	}
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < dB {
		goto G
	}
	dC = *I(p.Add(a, v(u(c))+v(k[41])))
	dD = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, dC, dD&2147483647)
	a = m.M
G:
	*I(p.Add(a, v(u(c))+584)) = 11150416
	bd = 1504
	if H == bd {
		goto H
	}
	be = 11
I:
	dE = Fn59015(m, c+584)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	G = be
e:
	m.G0 = c + 13008
	return G
b:
	dy = i(m.ExcTag)
	dR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dz = Fn15421(m, l)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	{
		m.ExcTag = u(dy)
		m.ExcVals[0] = v(dR)
		m.ExcPending = 1
	}
a:
	return 0
J:
	do = *I(p.Add(a, v(u(c))+v(k[42])))
	dp = *I(p.Add(a, v(u(c))+v(k[41])))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	h = dq
	a9 = dp
	ba = do
	goto A
u:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4744, 8)))
	if l1 == ab {
		G = 10
		goto e
	}
	aq = 0
	bz = *I(p.Add(a, u(l0)))
	bA = i(*S(p.Add(a, v(u(l0))+11)))
	if bA < 0 {
		goto K
	}
	ar = l0
L:
	q = Fn57598(m, ar, 179, 102, 0, c+583)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = i(*B(p.Add(a, v(u(c))+583)))
	if bC != 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+428)) = 11200428
	bD = *I(p.Add(a, u(l0)))
	bE = i(*S(p.Add(a, v(u(l0))+11)))
	r = Fn15420(m, c+432)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+576)) = 1
	*I(p.Add(a, v(u(c))+572)) = l2
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if at == as {
		goto i
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 52, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if bG == 0 {
		goto i
	}
	bH = Fn11504(m, au, l2)
	a = m.M
	Q = bH
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = 411094
	if bE < 0 {
		goto N
	}
	aA = l0
O:
	*I(p.Add(a, v(u(c))+64)) = aA
	*J(p.Add(a, v(u(c))+72)) = j(v(l1) >> 20)
	bJ = Fn9423(m, c+4816, 8192, Q, c+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		g = r
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4800, 8))) = 0
	if u(bJ+-1) <= 8190 {
		goto P
	}
	aB = 0
	f = aB
	a5 = aB
	a6 = aq
Q:
	c9 = base.B2i32(base.I32_extend8_s(f) < 0)
	if base.I32_extend8_s(f) < 0 {
		goto R
	}
	a7 = c + 4800
S:
	if base.I32_extend8_s(f) < 0 {
		goto T
	}
	a8 = f & 255
U:
	da = Fn9639(m, r, a7, a8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto V
	}
	dj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < dj {
		goto W
	}
	dk = *I(p.Add(a, v(u(c))+v(k[41])))
	dl = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, dk, dl&2147483647)
	a = m.M
W:
	E = c + 428
	F = 11
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150416
	dm = Fn59015(m, E)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		l = F
		goto b
	}
	G = F
	goto e
s:
	ac = bh
	goto t
g:
	K = ae
	o = -40
X:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[18]))), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[19]))), 0, 4)))
	if l2 < L {
		goto Y
	}
	if l2 < ah+L {
		goto Z
	}
Y:
	ai = o + 4
	if ai != 0 {
		K = ah + K
		o = ai
		goto X
	}
	N = 0
	goto h
Z:
	aj = 0
	ak = K + l2 - L
	if ak < aj {
		al = aj
		goto aa
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ak*24+i(k[43]))), 0, 4)))
	al = bp
aa:
	N = al
	goto h
v:
	am = 411210
	goto w
x:
	an = bk
	goto y
z:
	ap = c + 4816
	bs = Fn9478(m, ap)
	a = m.M
	bt = Fn7953(m, c+4800, ap, bs)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		goto J
	}
	bv = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < bw {
		goto ab
	}
	bx = *I(p.Add(a, v(u(c))+v(k[41])))
	by = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, bx, by&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	l = n
	goto b
K:
	ar = bz
	goto L
c:
	dg = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dh = Fn15421(m, g)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		l = g
		goto b
	}
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
ac:
	c6 = *I(p.Add(a, v(u(c))+v(k[42])))
	c7 = *I(p.Add(a, v(u(c))+v(k[41])))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	f = c8
	a5 = c7
	a6 = c6
	goto Q
M:
	if v(l1) <= v(ab) {
		goto ad
	}
	bS = *I(p.Add(a, u(l0)))
	bT = i(*S(p.Add(a, v(u(l0))+11)))
	if bT < 0 {
		goto ae
	}
	aD = l0
af:
	bU = Fn57612(m, aD, q, 0, l1, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+583)) = b(bU)
l:
	b3 = Fn57604(m, q)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto ag
	}
	if b3 == 0 {
		goto ah
	}
	b5 = i(*B(p.Add(a, v(u(c))+583)))
	if b5 != 0 {
		G = 10
		goto e
	}
	t = 0
	b6 = *I(p.Add(a, u(l0)))
	b7 = i(*S(p.Add(a, v(u(l0))+11)))
	if b7 < t {
		goto ai
	}
	R = l0
aj:
	bf = j(v(l1) >> 20)
	b8 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18424816, 1))))
	if b8 != 1 {
		goto ak
	}
	*I(p.Add(a, v(u(c))+276)) = 11200428
	w = Fn15420(m, c+280)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+424)) = 1
	*I(p.Add(a, v(u(c))+420)) = l2
	aF = 0
	aG = *I(p.Add(a, k[44]))
	if aG == aF {
		goto m
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if ca == 0 {
		goto m
	}
	cb = Fn11504(m, aH, l2)
	a = m.M
	V = cb
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 315078
	*I(p.Add(a, u(c))) = R
	*J(p.Add(a, v(u(c))+8)) = bf
	cd = Fn9423(m, c+4816, 8192, V, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		A = w
		C = aq
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4800, 8))) = 0
	if u(cd+-1) <= 8190 {
		goto al
	}
	W = 0
	e = W
	a1 = W
	a2 = W
am:
	cT = base.B2i32(base.I32_extend8_s(e) < 0)
	if base.I32_extend8_s(e) < 0 {
		goto an
	}
	a3 = c + 4800
ao:
	if base.I32_extend8_s(e) < 0 {
		goto ap
	}
	a4 = e & 255
aq:
	cU = Fn9639(m, w, a3, a4)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto ar
	}
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < c3 {
		goto as
	}
	c4 = *I(p.Add(a, v(u(c))+v(k[41])))
	c5 = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
as:
	E = c + 276
	F = 15
	goto k
i:
	O = as
	s = -40
at:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[18]))), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[19]))), 0, 4)))
	if l2 < P {
		goto au
	}
	if l2 < av+P {
		goto av
	}
au:
	aw = s + 4
	if aw != 0 {
		O = av + O
		s = aw
		goto at
	}
	Q = 0
	goto j
av:
	ax = 0
	ay = O + l2 - P
	if ay < ax {
		az = ax
		goto aw
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ay*24+i(k[43]))), 0, 4)))
	az = bI
aw:
	Q = az
	goto j
N:
	aA = bD
	goto O
P:
	aC = c + 4816
	bL = Fn9478(m, aC)
	a = m.M
	bM = Fn7953(m, c+4800, aC, bL)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		goto ac
	}
	bO = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < bP {
		goto ax
	}
	bQ = *I(p.Add(a, v(u(c))+v(k[41])))
	bR = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	g = r
	goto c
ad:
	if v(ab) <= v(l1) {
		goto ay
	}
	bW = *I(p.Add(a, u(l0)))
	bX = i(*S(p.Add(a, v(u(l0))+11)))
	if bX < 0 {
		goto az
	}
	aE = l0
aA:
	bY = Fn57615(m, aE, q, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto o
	}
	*B(p.Add(a, v(u(c))+583)) = b(bY)
	b0 = Fn57595(m, q)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto o
	}
	goto l
ae:
	aD = bS
	goto af
ay:
	b2 = 1
	*B(p.Add(a, v(u(c))+583)) = b(b2)
	goto l
o:
	goto a
az:
	aE = bW
	goto aA
f:
	c0 = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c1 = Fn15421(m, D)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		g = D
		goto c
	}
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
	goto a
aB:
	cQ = *I(p.Add(a, v(u(c))+v(k[42])))
	cR = *I(p.Add(a, v(u(c))+v(k[41])))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	e = cS
	a1 = cQ
	a2 = cR
	goto am
aC:
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < cN {
		goto aD
	}
	cO = *I(p.Add(a, v(u(c))+v(k[41])))
	cP = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, cO, cP&2147483647)
	a = m.M
aD:
	E = c + 124
	F = 11
	goto k
d:
	cK = i(m.ExcTag)
	dL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = Fn15421(m, C)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		D = A
		goto f
	}
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dL)
		m.ExcPending = 1
	}
	goto a
p:
	cD = base.B2i32(base.I32_extend8_s(d) < 0)
	if base.I32_extend8_s(d) < 0 {
		goto aE
	}
	aZ = c + 4800
aF:
	if base.I32_extend8_s(d) < 0 {
		goto aG
	}
	a0 = d & 255
aH:
	cE = Fn9639(m, y, aZ, a0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto aI
	}
	goto aC
aJ:
	cA = *I(p.Add(a, v(u(c))+v(k[42])))
	cB = *I(p.Add(a, v(u(c))+v(k[41])))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	d = cC
	aY = cB
	aa = cA
	goto p
ah:
	Fn58989(m, 93229, 510431, 1075)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	goto a
ai:
	R = b6
	goto aj
ak:
	*I(p.Add(a, v(u(c))+124)) = 11200428
	y = Fn15420(m, c+128)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+272)) = 1
	*I(p.Add(a, v(u(c))+268)) = l2
	aO = 0
	aP = *I(p.Add(a, k[44]))
	if aP == aO {
		goto q
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 52, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	if cn == 0 {
		goto q
	}
	co = Fn11504(m, aQ, l2)
	a = m.M
	Z = co
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 411184
	*I(p.Add(a, v(u(c))+32)) = R
	*J(p.Add(a, v(u(c))+40)) = bf
	cq = Fn9423(m, c+4816, 8192, Z, c+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		A = t
		C = y
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4800, 8))) = 0
	if u(cq+-1) <= 8190 {
		goto aK
	}
	aW = 0
	d = aW
	aY = aW
	aa = t
	goto p
m:
	T = aF
	x = -40
aL:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[18]))), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[19]))), 0, 4)))
	if l2 < U {
		goto aM
	}
	if l2 < aI+U {
		goto aN
	}
aM:
	aJ = x + 4
	if aJ != 0 {
		T = aI + T
		x = aJ
		goto aL
	}
	V = 0
	goto n
aN:
	aK = 0
	aL = T + l2 - U
	if aL < aK {
		aM = aK
		goto aO
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aL*24+i(k[43]))), 0, 4)))
	aM = cc
aO:
	V = aM
	goto n
al:
	aN = c + 4816
	cf = Fn9478(m, aN)
	a = m.M
	cg = Fn7953(m, c+4800, aN, cf)
	a = m.M
	ch = m.ExcPending
	if ch == 0 {
		goto aB
	}
	ci = i(m.ExcTag)
	dI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < cj {
		goto aP
	}
	ck = *I(p.Add(a, v(u(c))+v(k[41])))
	cl = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
aP:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(dI)
		m.ExcPending = 1
	}
	D = w
	goto f
q:
	X = aO
	z = -40
aQ:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[18]))), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[19]))), 0, 4)))
	if l2 < Y {
		goto aR
	}
	if l2 < aR+Y {
		goto aS
	}
aR:
	aS = z + 4
	if aS != 0 {
		X = aR + X
		z = aS
		goto aQ
	}
	Z = 0
	goto r
aS:
	aT = 0
	aU = X + l2 - Y
	if aU < aT {
		aV = aT
		goto aT
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aU*24+i(k[43]))), 0, 4)))
	aV = cp
aT:
	Z = aV
	goto r
aK:
	aX = c + 4816
	cs = Fn9478(m, aX)
	a = m.M
	ct = Fn7953(m, c+4800, aX, cs)
	a = m.M
	cu = m.ExcPending
	if cu == 0 {
		goto aJ
	}
	cv = i(m.ExcTag)
	dJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < cw {
		goto aU
	}
	cx = *I(p.Add(a, v(u(c))+v(k[41])))
	cy = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
aU:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dJ)
		m.ExcPending = 1
	}
	A = t
	C = y
	goto d
aI:
	cG = i(m.ExcTag)
	dK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < cH {
		goto aV
	}
	cI = *I(p.Add(a, v(u(c))+v(k[41])))
	cJ = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, cI, cJ&2147483647)
	a = m.M
aV:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dK)
		m.ExcPending = 1
	}
	A = aa
	C = y
	goto d
aE:
	aZ = aY
	goto aF
aG:
	a0 = aa
	goto aH
ar:
	cW = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < cX {
		goto aW
	}
	cY = *I(p.Add(a, v(u(c))+v(k[41])))
	cZ = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, cY, cZ&2147483647)
	a = m.M
aW:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	D = w
	goto f
an:
	a3 = a2
	goto ao
ap:
	a4 = a1
	goto aq
V:
	dc = i(m.ExcTag)
	dO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < dd {
		goto aX
	}
	de = *I(p.Add(a, v(u(c))+v(k[41])))
	df = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, de, df&2147483647)
	a = m.M
aX:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(dO)
		m.ExcPending = 1
	}
	g = r
	goto c
R:
	a7 = a5
	goto S
T:
	a8 = a6
	goto U
F:
	du = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4811, 1))))
	if -1 < dv {
		goto aY
	}
	dw = *I(p.Add(a, v(u(c))+v(k[41])))
	dx = *I(p.Add(a, v(u(c))+v(k[40])))
	Fn9018(m, dw, dx&2147483647)
	a = m.M
aY:
	{
		m.ExcTag = u(du)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	l = n
	goto b
B:
	bb = a9
	goto C
D:
	bc = ba
	goto E
H:
	be = bd
	goto I
}
func Fn58112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, aa, ab, z, ac, n, o, ad, ae, af, f, ag, ah, ai, aj i
	var ak, A, al, b, am, C, an, D, ao, q, r, E, ap, g, s, F i
	var G, K, L, aq, N, ar, as, O, P, at, au, av, aw, ax, ay, az i
	var t, w, aA, x, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, y i
	var aM, aN, Q, R, aO, aP, aQ, aR, aS, aT, aU, h, S, aV, e, aW i
	var T, aX, aY, aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, d, W, bh i
	var X, Y, bi, bj, bk, bl, bm j
	_, _, _, _, _, _, _, _ = al, aC, aE, aG, aJ, a7, bf, bj
	Z = m.G0
	c = Z - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4))) = 36556
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = Fn9478(m, z)
	a = m.M
	n = ac + 1
	o = Fn9055(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	base.MemoryCopy(m, o, z, n)
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 == 0 {
		goto k
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 49, 1))))
	if af&128 != 0 {
		goto l
	}
k:
	f = 0
	ag = *I(p.Add(a, v(u(l0))+16))
	ah = Fn54127(m, ab, f, ag, f, f, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = ah
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	C = am & 1023
	if C == 0 {
		goto g
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if an&32 != 0 {
		goto n
	}
	D = 767
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	q = ao + 8
	r = l2
	E = C
p:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	g = ap & 4095
	if l2 == 0 {
		K = g
		goto q
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(g) < u(s) {
		goto r
	}
	F = g
s:
	if s != 0 {
		goto t
	}
	G = g
u:
	K = G
q:
	if u(D) < u(K) {
		goto v
	}
	L = E + -1
	if L == 0 {
		goto g
	}
	q = q + 12
	r = r + 4
	E = L
	goto p
a:
	return 0
l:
	aj = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if ak&16 == aj {
		goto h
	}
	A = 0
	al = 18427480
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8)))))
	Y = X + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8))), v(Y))
	bi = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if X < bi {
		goto h
	}
	*J(p.Add(a, k[45])) = Y
h:
	bj = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l3, i(336), 8))), base.Ui64(j(1))))
	b = l3
	goto m
b:
	W = 0
	Fn53890(m, b, W, W)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4))) = 0
	*I(p.Add(a, v(u(l1))+216)) = 9359917
	Fn9058(m, o)
	a = m.M
	m.G0 = c + 176
	return d
g:
	N = ae & 65472
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4))) = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Fn54082(m, b, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar&256 != 0 {
		goto w
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if P == O {
		t = O
		goto i
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 14845492, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, 0, 14845500, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, P, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if ay != 1 {
		t = at
		goto i
	}
	az = i(*B(p.Add(a, v(u(l1))+238)))
	t = az ^ 1
i:
	w = Fn53937(m, b, l0, 0, -1, t&1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if w == 10 {
		goto x
	}
	if w != 34 {
		d = w
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 11200428
	x = Fn15420(m, c+28)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 11150416
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 4294979121
	aC = Fn9639(m, x, 1524629, 24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = Fn54262(m, x, b+20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = Fn9639(m, x, 1304899, 75)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	bf = Fn59015(m, c+24)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = 34
	goto b
n:
	D = 3072
	goto o
v:
	Fn54284(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = 54
	goto b
r:
	F = s
	goto s
t:
	G = F
	goto u
d:
	d = T
	goto b
y:
	Fn58989(m, 205156, 511683, 2997)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = Fn53981(m, b, o, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(b))+20))
	bm = *J(p.Add(a, v(u(b))+8))
	bc = Fn54751(m, l1, a9, bb, bm)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = bc
	goto b
w:
	aN = i(*B(p.Add(a, v(u(b))+49)))
	if aN&128 != 0 {
		h = 0
		goto f
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if R == Q {
		h = Q
		goto f
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 14845492, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 14845500, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, R, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if aT != 1 {
		h = aO
		goto f
	}
	aU = i(*B(p.Add(a, v(u(l1))+238)))
	h = aU ^ 1
f:
	S = Fn53937(m, b, l0, 0, -1, h&1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if S != 10 {
		d = S
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	aW = i(*B(p.Add(a, v(u(b))+49)))
	if aW&128 == 0 {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 440, 8))) = 4294967295
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = b
	T = Fn54083(m, e, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if T == 10 {
		goto B
	}
	aY = i(*B(p.Add(a, v(u(b))+49)))
	if aY&128 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 3003
	*I(p.Add(a, v(u(c))+16)) = 511683
	bl = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = bl
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, aZ, c+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn53922(m, b, e, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	l = *I(p.Add(a, k[30]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(a2))
	a3 = base.AtomicLoad32_8u(m, l, i(28))
	if a3 != 1 {
		goto d
	}
	a4 = 0
	base.AtomicStore32_8(m, l, i(28), a4)
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = a8 + 1
	goto d
x:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	y = Fn54083(m, aL, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if y != 10 {
		d = y
		goto b
	}
	if N == 2048 {
		goto e
	}
	d = y
	goto b
c:
	aI = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59015(m, c+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
z:
	if e == 0 {
		goto y
	}
	goto A
B:
	if N != 2048 {
		d = 10
		goto b
	}
	goto e
	goto e
}
func Fn58975(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, bP, c, aE, aF, bQ, bR, aG, bS, aH, aI, bT, bU, bV, f, an i
	var E, aJ, aK, bW, bX, bY, aL, aM, bZ, b0, b1, Z, ao, b2, b3, b4 i
	var aN, Q, aa, R, b5, ab, aO, aP, aQ, ac, b6, b7, ap, b8, b9, o i
	var ca, cb, aq, q, ad, cc, cd, aR, ar, ae, F, G, K, af, ag, d i
	var ce, aS, T, cf, as, aT, ah, aU, aV, aW, ai, aX, aY, aZ, aj, cg i
	var ch, ci, cj, ck, cl, at, cm, cn, W, ak, a0, a1, a2, au, co, av i
	var cp, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, cq, be, bf, cr i
	var bg, e, l, cs, ct, cu, cv, cw, cx, al, bh, bi, bj, cy, cz, cA i
	var cB, cC, cD, r, bk, s, C, n, t, L, cE, cF, cG, cH, cI, cJ i
	var am, bl, bm, bn, cK, cL, cM, cN, cO, cP, w, bo, aw, cQ, cR, cS i
	var cT, cU, cV, bp, cW, bq, ax, cX, cY, cZ, c0, c1, c2, br, c3, c4 i
	var c5, c6, bs, ay, c7, c8, c9, bt, da, db, dc, bu, az, dd, de, df i
	var dg, dh, di, g, aA, N, bv, bw, dj, dk, dl, bx, by, dm, dn, do i
	var aB, dp, dq, aC, dr, aD, ds, dt, bz, du, X, Y, dv, dw, dx i
	var O, x, dy, dz, dA, y, bA, bB, bC, bD, bE, bF, bG, dB, P, dC j
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bH j
	var D, bI, bJ, bK, dS, bL, bM, dT, z, dU, dV, bN, bO, dW, dX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bQ, bT, bW, bZ, cR, cW, cY, c3, c5, c8, de, dj, dm, du, dw
	A = 0
	O = 0
	bP = m.G0
	c = bP - 1328
	m.G0 = c
	aE = c + 40
	*J(p.Add(a, base.MemoryEA32(m, u(aE), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA32(m, u(c+48), 0, 4))) = A
	aF = c + 52
	*I(p.Add(a, u(aE))) = aF
	*J(p.Add(a, base.MemoryEA32(m, u(c), 32, 40))) = O
	*I(p.Add(a, base.MemoryEA32(m, u(c), 572, 576))) = A
	*J(p.Add(a, v(u(c))+564)) = O
	*I(p.Add(a, v(u(c))+36)) = aF
	bQ = 44
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4)))))
	aG = 1
	bS = bR + aG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(bS))
	aH = c + 584
	*J(p.Add(a, base.MemoryEA32(m, u(aH), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA32(m, u(c+592), 0, 4))) = A
	aI = c + 596
	*I(p.Add(a, u(aH))) = aI
	*J(p.Add(a, base.MemoryEA32(m, u(c), 576, 584))) = O
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1116, 1120))) = A
	*J(p.Add(a, v(u(c))+1108)) = O
	*I(p.Add(a, v(u(c))+580)) = aI
	bT = 588
	bU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4)))))
	bV = bU + aG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4))), u(bV))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1124, 1128))) = A
	*B(p.Add(a, v(u(c))+1122)) = b(A)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1136, 1140))) = A
	f = c + 32
	an = 1
	E = 0
	x = 0
	*J(p.Add(a, base.MemoryEA32(m, u(f), 544, 552))) = x
	aJ = c + 584
	*J(p.Add(a, base.MemoryEA32(m, u(aJ), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA32(m, u(f), 1120, 1128))) = x
	*B(p.Add(a, base.MemoryEA32(m, u(f), 1128, 1129))) = b(an)
	*I(p.Add(a, v(u(f))+1084)) = E
	*J(p.Add(a, v(u(f))+1076)) = x
	aK = c + 596
	*I(p.Add(a, v(u(f))+548)) = aK
	*I(p.Add(a, base.MemoryEA32(m, u(c+592), 0, 4))) = E
	*I(p.Add(a, u(aJ))) = aK
	bW = 556
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	bY = bX + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(bY))
	*J(p.Add(a, u(f))) = x
	aL = c + 40
	*J(p.Add(a, base.MemoryEA32(m, u(aL), 0, 8))) = x
	*I(p.Add(a, v(u(f))+540)) = E
	*J(p.Add(a, v(u(f))+532)) = x
	*I(p.Add(a, base.MemoryEA32(m, u(c+48), 0, 4))) = E
	aM = c + 52
	*I(p.Add(a, v(u(f))+4)) = aM
	*I(p.Add(a, u(aL))) = aM
	bZ = 12
	b0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	b1 = b0 + an
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(b1))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = x
	*H(p.Add(a, v(u(f))+1088)) = h(E)
	*B(p.Add(a, v(u(f))+1090)) = b(E)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	dy = *J(p.Add(a, base.MemoryEA32(m, u(l0), 36, 44)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1320, 1328))) = dy
	*I(p.Add(a, v(u(c))+1184)) = 75
	*I(p.Add(a, v(u(c))+1180)) = 501370
	dz = *J(p.Add(a, v(u(c))+1180))
	*J(p.Add(a, v(u(c))+24)) = dz
	Z = l0 + 44
	ao = 0
	b2 = Fn53750(m, c+1320, Z, 2, ao, ao, c+24, c+32, ao)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, base.MemoryEA32(m, u(b2), 184, 188)))
	aN = 0
	Q = aN
	aa = b4 + 38
	R = aN
j:
	b5 = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	if u(i(u(b5)>>4)) <= u(Q) {
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa+Q<<2), 34, 38)))
	aO = 24
	aP = 65280
	aQ = 8
	ac = ab<<(uint(aO)%32) | ab&aP<<(uint(aQ)%32) | (i(u(ab)>>(uint(aQ)%32))&aP | i(u(ab)>>(uint(aO)%32)))
	if ac == -1 {
		X = aa
		Y = R
		goto f
	}
	b6 = *I(p.Add(a, base.MemoryEA32(m, 0, 18514680, 18514684)))
	if 4 < u(b6) {
		X = aa
		Y = R
		goto f
	}
	*I(p.Add(a, v(u(c))+1176)) = ac
	b7 = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+1172)) = b7
	*I(p.Add(a, v(u(c))+1324)) = 127
	*I(p.Add(a, v(u(c))+1320)) = 501171
	dA = *J(p.Add(a, v(u(c))+1320))
	*J(p.Add(a, v(u(c))+16)) = dA
	ap = 0
	b8 = Fn53750(m, c+1172, Z, 2, ap, ap, c+16, c+32, ap)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1180)) = -1
	o = *I(p.Add(a, base.MemoryEA32(m, u(b8), 184, 188)))
	ca = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 58, 59))))
	cb = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 59, 60))))
	aq = ca<<8 | cb
	q = o + aq
	ad = i(*B(p.Add(a, base.MemoryEA32(m, u(q), 20, 21))))
	y = *J(p.Add(a, u(q)))
	cc = i(*B(p.Add(a, v(u(o))+39)))
	cd = i(*B(p.Add(a, v(u(o))+38)))
	aR = i(*H(p.Add(a, v(u(o))+56)))
	base.MemoryFill(m, c+1184, i(0), i(136))
	bA = 56
	bB = 65280
	bC = 40
	bD = 16711680
	bE = 24
	bF = 4278190080
	bG = 8
	ar = cd<<8 | cc
	if ad&1 == 0 {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA32(m, u(q), 46, 50)))
	F = 24
	G = 65280
	K = 8
	*I(p.Add(a, v(u(c))+1180)) = ae<<(uint(F)%32) | ae&G<<(uint(K)%32) | (i(u(ae)>>(uint(K)%32))&G | i(u(ae)>>(uint(F)%32)))
	af = *I(p.Add(a, base.MemoryEA32(m, u(q), 50, 54)))
	*I(p.Add(a, v(u(c))+1184)) = af<<(uint(F)%32) | af&G<<(uint(K)%32) | (i(u(af)>>(uint(K)%32))&G | i(u(af)>>(uint(F)%32)))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(q), 54, 58)))
	*I(p.Add(a, v(u(c))+1188)) = ag<<(uint(F)%32) | ag&G<<(uint(K)%32) | (i(u(ag)>>(uint(K)%32))&G | i(u(ag)>>(uint(F)%32)))
	base.MemoryCopy(m, c+1192, q+58, i(128))
l:
	d = Fn58962(m, l0, Q, ar, y<<(uint(bA)%64)|y&bB<<(uint(bC)%64)|(y&bD<<(uint(bE)%64)|y&bF<<(uint(bG)%64))|(j(v(y)>>(uint(bG)%64))&bF|j(v(y)>>(uint(bE)%64))&bD|(j(v(y)>>(uint(bC)%64))&bB|j(v(y)>>(uint(bA)%64)))), c+1180, ac, aq)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aS = 8
	T = (aR<<(uint(aS)%32) | i(u(aR)>>(uint(aS)%32))) & 65535
	cf = i(*B(p.Add(a, base.MemoryEA32(m, u(q), 21, 22))))
	as = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 168, 172))) = as
	*I(p.Add(a, v(u(d))+164)) = ad
	*B(p.Add(a, base.MemoryEA32(m, u(d), 172, 173))) = b(base.B2i32(cf != as))
	if ad&4 == as {
		goto m
	}
	aT = 2
n:
	*I(p.Add(a, v(u(d))+168)) = aT
o:
	*I(p.Add(a, v(u(d))+8)) = T
	ah = *I(p.Add(a, base.MemoryEA32(m, u(o), 70, 74)))
	aU = 24
	aV = 65280
	aW = 8
	*I(p.Add(a, base.MemoryEA32(m, u(d), 204, 208))) = ah<<(uint(aU)%32) | ah&aV<<(uint(aW)%32) | (i(u(ah)>>(uint(aW)%32))&aV | i(u(ah)>>(uint(aU)%32)))
	if T == 3 {
		goto p
	}
	ai = *I(p.Add(a, base.MemoryEA32(m, u(o), 80, 84)))
	aX = 24
	aY = 65280
	aZ = 8
	aj = ai<<(uint(aX)%32) | ai&aY<<(uint(aZ)%32) | (i(u(ai)>>(uint(aZ)%32))&aY | i(u(ai)>>(uint(aX)%32)))
	if aj == -1 {
		goto g
	}
	cg = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 84, 85))))
	ch = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 85, 86))))
	if 37 < u(cg<<8|ch) {
		goto g
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dv = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dw = Fn53157(m, c+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto r
	}
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
r:
	return 0
f:
	Q = Q + 1
	aa = X
	R = Y
	goto j
b:
	dh = *I(p.Add(a, v(u(d))+204))
	Fn57561(m, c+32)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g = c + 32
	aA = 1
	N = 0
	z = 0
	*J(p.Add(a, base.MemoryEA32(m, u(g), 544, 552))) = z
	bv = c + 584
	*J(p.Add(a, base.MemoryEA32(m, u(bv), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA32(m, u(g), 1120, 1128))) = z
	*B(p.Add(a, base.MemoryEA32(m, u(g), 1128, 1129))) = b(aA)
	*I(p.Add(a, v(u(g))+1084)) = N
	*J(p.Add(a, v(u(g))+1076)) = z
	bw = c + 596
	*I(p.Add(a, v(u(g))+548)) = bw
	*I(p.Add(a, base.MemoryEA32(m, u(c+592), 0, 4))) = N
	*I(p.Add(a, u(bv))) = bw
	dj = 556
	dk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	dl = dk + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(dl))
	*J(p.Add(a, u(g))) = z
	bx = c + 40
	*J(p.Add(a, base.MemoryEA32(m, u(bx), 0, 8))) = z
	*I(p.Add(a, v(u(g))+540)) = N
	*J(p.Add(a, v(u(g))+532)) = z
	*I(p.Add(a, base.MemoryEA32(m, u(c+48), 0, 4))) = N
	by = c + 52
	*I(p.Add(a, v(u(g))+4)) = by
	*I(p.Add(a, u(bx))) = by
	dm = 12
	dn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	do = dn + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(do))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = z
	*H(p.Add(a, v(u(g))+1088)) = h(N)
	*B(p.Add(a, v(u(g))+1090)) = b(N)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	dU = *J(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, v(u(c))+1320)) = dU
	*I(p.Add(a, v(u(c))+1184)) = 52
	*I(p.Add(a, v(u(c))+1180)) = 501370
	dV = *J(p.Add(a, v(u(c))+1180))
	*J(p.Add(a, u(c))) = dV
	aB = 0
	dp = Fn53750(m, c+1320, Z, 2, aB, aB, c, c+32, aB)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aC = dh + R
	dr = *I(p.Add(a, base.MemoryEA32(m, u(dp), 184, 188)))
	aD = dr + 38
	ds = 0
	dt = i(*B(p.Add(a, k[46])))
	if dt&1 == ds {
		X = aD
		Y = aC
		goto f
	}
	bz = 0
	du = 18443224
	bN = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bz, i(18443224), 8)))))
	bO = bN + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bz, i(18443224), 8))), v(bO))
	dW = *J(p.Add(a, k[47]))
	if bN < dW {
		X = aD
		Y = aC
		goto f
	}
	*J(p.Add(a, k[47])) = bO
	X = aD
	Y = aC
	goto f
h:
	bu = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 240, 244))) = bu
	az = *I(p.Add(a, base.MemoryEA32(m, u(l0), 88, 92)))
	*I(p.Add(a, v(u(d))+236)) = az
	if az == bu {
		goto s
	}
	*I(p.Add(a, base.MemoryEA32(m, u(az), 240, 244))) = d
s:
	*I(p.Add(a, v(u(l0))+88)) = d
	dd = *I(p.Add(a, v(u(l0))+84))
	if dd != 0 {
		goto t
	}
	*I(p.Add(a, v(u(l0))+84)) = d
t:
	de = 92
	df = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(92), 4)))))
	dg = df + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(92), 4))), u(dg))
	goto b
i:
	bs = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 240, 244))) = bs
	ay = *I(p.Add(a, base.MemoryEA32(m, u(l0), 64, 68)))
	*I(p.Add(a, v(u(d))+236)) = ay
	if ay == bs {
		goto u
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ay), 240, 244))) = d
u:
	*I(p.Add(a, v(u(l0))+64)) = d
	c7 = *I(p.Add(a, v(u(l0))+60))
	if c7 != 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+60)) = d
v:
	c8 = 68
	c9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	bt = 1
	da = c9 + bt
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), u(da))
	if T == bt {
		goto w
	}
	db = *I(p.Add(a, v(u(d))+8))
	if 2 < u(db+-5) {
		goto b
	}
w:
	Fn58964(m, q)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
p:
	if ar == 1 {
		goto h
	}
	goto i
k:
	Fn57561(m, c+32)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn53157(m, c+32)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.G0 = c + 1328
	return R
m:
	if ad&2 == 0 {
		goto o
	}
	aT = 1
	goto n
g:
	cj = *I(p.Add(a, k[48]))
	if 37 < u((cj+-1)&(o+80)) {
		goto x
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto q
x:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 212, 216))) = aj
	*I(p.Add(a, v(u(d))+200)) = aj
	*I(p.Add(a, v(u(c))+1176)) = aj
	cl = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+1172)) = cl
	*I(p.Add(a, v(u(c))+1324)) = 127
	*I(p.Add(a, v(u(c))+1320)) = 501171
	dB = *J(p.Add(a, v(u(c))+1320))
	*J(p.Add(a, v(u(c))+8)) = dB
	at = 0
	cm = Fn53750(m, c+1172, Z, 2, at, at, c+8, c+32, at)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA32(m, u(cm), 184, 188)))
	ak = *I(p.Add(a, base.MemoryEA32(m, u(W), 4, 8)))
	a0 = 24
	a1 = 65280
	a2 = 8
	if ac != ak<<(uint(a0)%32)|ak&a1<<(uint(a2)%32)|(i(u(ak)>>(uint(a2)%32))&a1|i(u(ak)>>(uint(a0)%32))) {
		a6 = 56
		goto y
	}
	au = W + aq
	co = i(*B(p.Add(a, base.MemoryEA32(m, u(au), 18, 19))))
	av = 8
	cp = i(*B(p.Add(a, base.MemoryEA32(m, u(au), 19, 20))))
	a3 = co<<(uint(av)%32) | cp
	a4 = i(*H(p.Add(a, base.MemoryEA32(m, u(au), 30, 32))))
	a5 = a4<<(uint(av)%32) | i(u(a4)>>(uint(av)%32))
	if a5&65535 != 0 {
		a9 = a5
		ba = a3
		goto z
	}
	a6 = a3
y:
	a7 = i(*H(p.Add(a, base.MemoryEA32(m, u(W), 42, 44))))
	a8 = 8
	a9 = a7<<(uint(a8)%32) | i(u(a7)>>(uint(a8)%32))
	ba = a6
z:
	bb = a9 & 65535
	if ba != bb {
		goto A
	}
	*I(p.Add(a, v(u(d))+208)) = 1
B:
	if ar != 1 {
		goto C
	}
	if T != 2 {
		goto h
	}
	bo = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 240, 244))) = bo
	aw = *I(p.Add(a, base.MemoryEA32(m, u(l0), 100, 104)))
	*I(p.Add(a, v(u(d))+236)) = aw
	if aw == bo {
		goto D
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aw), 240, 244))) = d
D:
	*I(p.Add(a, v(u(l0))+100)) = d
	cQ = *I(p.Add(a, v(u(l0))+96))
	if cQ != 0 {
		goto E
	}
	*I(p.Add(a, v(u(l0))+96)) = d
E:
	cR = 104
	cS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(104), 4)))))
	cT = cS + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(104), 4))), u(cT))
	cU = 0
	cV = i(*B(p.Add(a, k[46])))
	if cV&2 == cU {
		goto b
	}
	bp = 0
	cW = 18443320
	bJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bp, i(18443320), 8)))))
	bK = bJ + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bp, i(18443320), 8))), v(bK))
	dS = *J(p.Add(a, k[49]))
	if bJ < dS {
		goto b
	}
	*J(p.Add(a, k[49])) = bK
	goto b
A:
	bc = W + bb
	bd = i(*B(p.Add(a, base.MemoryEA32(m, u(bc+-1), 0, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA32(m, u(bc+-2), 0, 1))))
	*I(p.Add(a, v(u(d))+208)) = 0
	be = cq << 8
	*I(p.Add(a, base.MemoryEA32(m, u(d), 216, 220))) = bd | be
	bf = bd + (W + be)
	cr = i(*B(p.Add(a, base.MemoryEA32(m, u(bf), 2, 3))))
	if cr&64 != 0 {
		goto F
	}
	bg = 3
G:
	e = bf + bg
	l = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 0, 1))))
	if l == 255 {
		goto H
	}
	if -1 < base.I32_extend8_s(l) {
		r = l
		goto c
	}
	if 191 < u(l) {
		goto I
	}
	cs = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
	r = l<<8&16128 | cs
c:
	bI = base.I64_extend_i32_u(r)
J:
	*J(p.Add(a, base.MemoryEA32(m, u(d), 224, 232))) = bI
	goto B
H:
	bk = 1
	s = i(*S(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
	P = base.I64_extend_i32_u(s) & 255
	if 0 <= s {
		C = bk
		D = P
		goto e
	}
	if 4294967231 < u(s) {
		goto K
	}
	dC = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
	C = 2
	D = P<<8&16128 | dC
e:
	n = e + bk + C
	t = i(*S(p.Add(a, base.MemoryEA32(m, u(n), 0, 1))))
	L = t & 255
	if -1 < t {
		w = L
		goto d
	}
	if 4294967231 < u(t) {
		goto L
	}
	cE = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))))
	w = L<<8&16128 | cE
d:
	bI = D<<32 | base.I64_extend_i32_u(w)
	goto J
F:
	bg = 4
	goto G
I:
	if !(223 < u(l)) {
		ct = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
		cu = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
		r = ct<<8 | l<<16&2031616 | cu
		goto c
	}
	if !(239 < u(l)) {
		cv = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
		cw = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
		cx = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
		r = cv<<16 | l<<24&251658240 | cw<<8 | cx
		goto c
	}
	if !(247 < u(l)) {
		al = *I(p.Add(a, base.MemoryEA32(m, u(e), 1, 5)))
		bh = 24
		bi = 65280
		bj = 8
		r = al<<(uint(bh)%32) | al&bi<<(uint(bj)%32) | (i(u(al)>>(uint(bj)%32))&bi | i(u(al)>>(uint(bh)%32)))
		goto c
	}
	if !(251 < u(l)) {
		cy = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
		r = l<<8 | cy | -1024
		goto c
	}
	if l != 254 {
		cz = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
		cA = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
		r = l<<16 | cz<<8 | cA | -131072
		goto c
	}
	cB = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
	cC = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
	cD = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
	r = cB<<16 | cC<<8 | cD | -16777216
	goto c
K:
	if !(4294967263 < u(s)) {
		dD = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
		dE = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
		C = 3
		D = dD<<8 | P<<16&2031616 | dE
		goto e
	}
	if 4294967279 < u(s) {
		goto M
	}
	dF = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
	dG = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
	dH = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 4, 5))))
	bH = dF<<16 | P<<24&251658240 | dG<<8 | dH
N:
	C = 4
	D = bH
	goto e
M:
	if !(4294967287 < u(s)) {
		dI = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
		dJ = j(*B(p.Add(a, v(u(e))+2)))
		dK = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 4, 5))))
		dL = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 5, 6))))
		C = 5
		D = dI<<16 | dJ<<24 | dK<<8 | dL
		goto e
	}
	if !(4294967291 < u(s)) {
		dM = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
		C = 2
		D = P<<8 | dM | 4294966272
		goto e
	}
	if !(4294967293 < u(s)) {
		dN = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
		dO = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
		C = 3
		D = P<<16 | dN<<8 | dO | 4294836224
		goto e
	}
	dP = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
	dQ = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
	dR = j(*B(p.Add(a, base.MemoryEA32(m, u(e), 4, 5))))
	bH = dP<<16 | dQ<<8 | dR | 4278190080
	goto N
L:
	if !(4294967263 < u(t)) {
		cF = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))))
		cG = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 2, 3))))
		w = cF<<8 | L<<16&2031616 | cG
		goto d
	}
	if !(4294967279 < u(t)) {
		cH = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))))
		cI = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 2, 3))))
		cJ = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 3, 4))))
		w = cH<<16 | L<<24&251658240 | cI<<8 | cJ
		goto d
	}
	if !(4294967287 < u(t)) {
		am = *I(p.Add(a, base.MemoryEA32(m, u(n), 1, 5)))
		bl = 24
		bm = 65280
		bn = 8
		w = am<<(uint(bl)%32) | am&bm<<(uint(bn)%32) | (i(u(am)>>(uint(bn)%32))&bm | i(u(am)>>(uint(bl)%32)))
		goto d
	}
	if !(4294967291 < u(t)) {
		cK = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))))
		w = L<<8 | cK | -1024
		goto d
	}
	if !(4294967293 < u(t)) {
		cL = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))))
		cM = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 2, 3))))
		w = L<<16 | cL<<8 | cM | -131072
		goto d
	}
	cN = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))))
	cO = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 2, 3))))
	cP = i(*B(p.Add(a, base.MemoryEA32(m, u(n), 3, 4))))
	w = cN<<16 | cO<<8 | cP | -16777216
	goto d
C:
	if T != 2 {
		goto i
	}
	bq = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 240, 244))) = bq
	ax = *I(p.Add(a, base.MemoryEA32(m, u(l0), 76, 80)))
	*I(p.Add(a, v(u(d))+236)) = ax
	if ax == bq {
		goto O
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ax), 240, 244))) = d
O:
	*I(p.Add(a, v(u(l0))+76)) = d
	cX = *I(p.Add(a, v(u(l0))+72))
	if cX != 0 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+72)) = d
P:
	cY = 80
	cZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	c0 = cZ + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), u(c0))
	c1 = 0
	c2 = i(*B(p.Add(a, k[46])))
	if c2&2 == c1 {
		goto b
	}
	br = 0
	c3 = 18443320
	bL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, br, i(18443320), 8)))))
	bM = bL + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, br, i(18443320), 8))), v(bM))
	dT = *J(p.Add(a, k[49]))
	if bL < dT {
		goto b
	}
	*J(p.Add(a, k[49])) = bM
	goto b
}
