package p136

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p135"
	"sync/atomic"
	p "unsafe"
)

func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bb, D, f, ax, ay, bc, bd, be, E, F, bf, Y, bg, bh, bi, bj i
	var bk, az, bl, bm, aA, aB, aC, aD, bn, bo, bp, bq, br, aE, bs, aF i
	var j, s, b, G, k, t, J, aG, aH, aI, bt, K, L, d, c, Z i
	var bu, bv, aa, N, aJ, bw, bx, ab, aK, by, bz, aL, aM, aN, aO, bA i
	var bB, ac, ad, aP, bC, bD, bE, w, ae, bF, bG, aQ, O, bH, bI, g i
	var aR, bJ, bK, aS, bL, bM, aT, bN, bO, P, aU, aV, l, bP, aW, af i
	var bQ, bR, bS, Q, bT, bU, ag, aX, n, x, bV, bW, R, bX, aY, aZ i
	var o, y, bY, a0, a1, ah, bZ, b0, b1, S, a2, b2, T, ai, aj, b3 i
	var U, b4, b5, b6, b7, b8, b9, ak, ca, cb, al, am, cc, V, W, z i
	var cd, a3, ce, cf, q, cg, a4, an, ch, ci, cj, X, ck, cl, A, C i
	var ao, ap, a5, a6, a7, h, e, r, a8, aq, cm, cn, ar, as, co, cp i
	var at, cq, au, a9, av, ba, cr, aw i
	bb = m.G0
	D = bb - 16
	m.G0 = D
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	switch l4 + 2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	E = be + l4*20
	F = l4
G:
	bf = *I(p.Add(a, v(u(l0))+732))
	Y = bf + F<<2
	bg = *I(p.Add(a, v(u(l0))+60))
	if bg == 0 {
		goto H
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2254, 1))))
	if bh == 2 {
		goto l
	}
m:
	aA = 0
I:
	if aA == 0 {
		goto J
	}
	av = 4096
	ba = Y
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4))) = av
	aw = av
n:
	m.G0 = D + 16
	return aw
b:
	aw = 0
	goto n
L:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = cr & 258
	goto b
c:
	a8 = 258
	aq = 0
	if l0 == aq {
		ar = aq
		goto o
	}
	cm = *I(p.Add(a, u(l0)))
	if cm != 0 {
		ar = aq
		goto o
	}
	cn = *I(p.Add(a, v(u(l0))+36))
	ar = cn
o:
	if ar&-256 != 768 {
		au = a8
		goto p
	}
	as = 0
	if l0 == as {
		at = as
		goto q
	}
	co = *I(p.Add(a, u(l0)))
	if co != 0 {
		at = as
		goto q
	}
	cp = *I(p.Add(a, v(u(l0))+36))
	at = cp
q:
	if at < 771 {
		au = a8
		goto p
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	au = cq & 258
p:
	a9 = au | h
	if r != 0 {
		aw = a9
		goto n
	}
	if h&1 == 0 {
		goto L
	}
	av = a9
	ba = e
	goto K
r:
	a7 = 0
	h = a7
	e = Y
	r = a7
	goto c
s:
	aG = ax & 196608
	if aG != 0 {
		goto M
	}
	d = 0
	c = t
t:
	Z = 0
	if l0 == Z {
		aa = Z
		goto u
	}
	bu = *I(p.Add(a, u(l0)))
	if bu != 0 {
		aa = Z
		goto u
	}
	bv = *I(p.Add(a, v(u(l0))+36))
	aa = bv
u:
	if aa&-256 == 768 {
		goto N
	}
	ag = base.B2i32(J != 0)
v:
	if c != 0 {
		goto O
	}
	aX = d
P:
	n = aX
	x = ag
f:
	bV = Fn557(m, l0, j, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto Q
	}
	R = n | 64
R:
	bX = *I(p.Add(a, v(u(l0))+60))
	if bX != 0 {
		goto S
	}
	aY = R | 128
	if x != 0 {
		U = aY
		goto w
	}
	ao = aY
x:
	ap = ao | 1536
T:
	a5 = base.B2i32(c == 0) | base.B2i32(ap&c == c)
	if a5 != 0 {
		goto U
	}
	a6 = 1
V:
	h = ap | a5
	e = k
	r = a6
	goto c
F:
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	bo = *I(p.Add(a, v(u(l0))+4))
	bp = Fn221(m, l2, D+12, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto b
	}
	br = *I(p.Add(a, v(u(f))+16))
	if br&196609 != 0 {
		goto W
	}
	aE = 80
X:
	bs = *I(p.Add(a, v(u(l0))+732))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	j = l1
	s = l2
	b = l3
	G = aF
	k = bs + aF<<2
	t = aE
	J = 1
	goto s
E:
	ay = *I(p.Add(a, u(f)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	bd = base.I32_div_s(ay-bc, i(20))
	E = ay
	F = bd
	goto G
J:
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aC == aB {
		goto r
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if aD == 0 {
		goto r
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	j = aC
	s = aD
	b = bn
	G = F
	k = Y
	t = aB
	J = ax & 196609
	goto s
l:
	bj = *I(p.Add(a, v(u(l0))+1768))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	az = bk + F*20
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if bl == 0 {
		goto m
	}
	bm = *I(p.Add(a, u(az)))
	aA = base.B2i32(bm == 0)
	goto I
H:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 1))))
	if bi != 2 {
		goto m
	}
	goto l
a:
	return 0
W:
	aE = 1776
	goto X
M:
	aH = 0
	aI = Fn5352(m, aH, j, b, aG)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aI != 0 {
		goto Y
	}
	K = 2048
Z:
	if t != 0 {
		goto aa
	}
	L = 0
ab:
	if aI == 0 {
		d = K
		c = L
		goto t
	}
	if t == 0 {
		h = K
		e = k
		r = L
		goto c
	}
	d = K
	c = L
	goto t
Y:
	K = aH
	goto Z
aa:
	L = t | 2048
	goto ab
e:
	h = C
	e = k
	r = 0
	goto c
N:
	N = 0
	aJ = base.B2i32(J != N)
	if l0 == N {
		ab = N
		goto y
	}
	bw = *I(p.Add(a, u(l0)))
	if bw != 0 {
		ab = N
		goto y
	}
	bx = *I(p.Add(a, v(u(l0))+36))
	ab = bx
y:
	if ab < 771 {
		ag = aJ
		goto v
	}
	if J == 0 {
		ag = aJ
		goto v
	}
	aK = 0
	by = *I(p.Add(a, v(u(l0))+716))
	if by != 0 {
		g = aK
		goto d
	}
	bz = *I(p.Add(a, v(u(l0))+712))
	if bz != 0 {
		g = aK
		goto d
	}
	aL = -1
	if 6 < u(G) {
		g = aL
		goto d
	}
	if i(base.Ui32(i(125))>>(uint(G&255)%32))&1 == 0 {
		g = aL
		goto d
	}
	aM = G << 2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 9372624, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if aO == 0 {
		g = aN
		goto d
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 9372652, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	ac = bB
	ad = aO
ac:
	if ac == 0 {
		goto ad
	}
	aP = *I(p.Add(a, v(u(l0))+4))
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 828, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 836, 4)))
	w = bE
	ae = bD
ae:
	if ae != 0 {
		goto af
	}
	O = 0
ag:
	if O == 0 {
		goto z
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if bH != 64 {
		goto z
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if bI == bA {
		g = aN
		goto d
	}
z:
	ac = ac + -1
	ad = ad + 2
	goto ac
ad:
	if c == 0 {
		C = d
		goto e
	}
	n = d
	x = 1
	goto f
d:
	aR = *I(p.Add(a, v(u(l0))+12))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 116, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 40, 1))))
	if bK&8 != 0 {
		goto g
	}
	aS = *I(p.Add(a, u(aR)))
	if aS < 772 {
		goto g
	}
	if aS == 65536 {
		goto g
	}
	bL = Fn555(m, l0, j, s)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto ah
	}
	aT = d
ai:
	P = aT
A:
	aU = P | 32
	aV = 1
	l = 0
aj:
	if b != 0 {
		goto ak
	}
	aW = -1
al:
	if aW <= l {
		n = aU
		x = aV
		goto f
	}
	af = 0
	if b == af {
		Q = af
		goto h
	}
	if l < 0 {
		Q = af
		goto h
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bQ <= l {
		Q = 0
		goto h
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+l<<2)), 0, 4)))
	Q = bS
h:
	bT = Fn556(m, l0, Q, g)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		l = l + 1
		goto aj
	}
	if c == 0 {
		C = aU
		goto e
	}
	n = P & 4063
	x = aV
	goto f
af:
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))))
	if bF != bC {
		goto am
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(w+36)), 0, 4)))
	if bG != 0 {
		goto an
	}
	aQ = 0
ao:
	O = aQ
	goto ag
am:
	w = w + 60
	ae = ae + -1
	goto ae
an:
	aQ = w
	goto ao
g:
	bN = Fn556(m, l0, j, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto ap
	}
	if c == 0 {
		C = d
		goto e
	}
	P = d
	goto A
ah:
	aT = d | 16
	goto ai
ap:
	P = d | 16
	goto A
ak:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aW = bP
	goto al
O:
	aX = d | 48
	goto P
Q:
	if c == 0 {
		C = n
		goto e
	}
	R = n
	goto R
w:
	b4 = Fn3258(m, s, 1010958)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		ak = 1
		goto B
	}
	b6 = Fn3258(m, s, 1010989)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto aq
	}
	ak = 2
B:
	ca = *I(p.Add(a, v(u(l0))+648))
	cb = *I(p.Add(a, v(u(l0))+644))
	al = ca
	am = cb
ar:
	if al == 0 {
		V = U
		goto as
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if ak != cc {
		goto at
	}
	V = U | 1024
as:
	if V&1024|c != 0 {
		W = V
		goto C
	}
	h = V
	e = k
	r = c
	goto c
S:
	if x == 0 {
		ao = R
		goto x
	}
	if c != 0 {
		goto au
	}
	aZ = 2
av:
	o = 0
	y = R | 128
aw:
	if b != 0 {
		goto ax
	}
	a0 = -1
ay:
	if a0 <= o {
		aj = y
		goto az
	}
	if c != 0 {
		goto aA
	}
	a1 = y
aB:
	ah = 0
	if b == ah {
		S = ah
		goto i
	}
	if o < 0 {
		S = ah
		goto i
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bZ <= o {
		S = 0
		goto i
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+o<<2)), 0, 4)))
	S = b1
i:
	a2 = Fn557(m, l0, S, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if a2 != 0 {
		goto aC
	}
	T = a1
aD:
	if a2 != 0 {
		goto aE
	}
	ai = aZ
aF:
	switch ai {
	case 0:
		goto aG
	case 1:
		goto b
	case 2:
		h = T
		e = k
		r = c
		goto c
	default:
	}
	if ai != 11 {
		goto b
	}
	aj = T
az:
	b3 = *I(p.Add(a, v(u(l0))+60))
	if b3 != 0 {
		ao = aj
		goto x
	}
	U = aj
	goto w
au:
	aZ = 11
	goto av
ax:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a0 = bY
	goto ay
aA:
	a1 = y & -129
	goto aB
aC:
	T = y
	goto aD
aG:
	o = o + 1
	y = T
	goto aw
aE:
	ai = 0
	goto aF
C:
	z = *I(p.Add(a, v(u(l0))+652))
	if z == 0 {
		goto j
	}
	if z != 0 {
		goto aH
	}
	a3 = -1
aI:
	if a3 == 0 {
		goto j
	}
	ce = Fn558(m, z, j)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto j
	}
	q = 0
aJ:
	if b != 0 {
		goto aK
	}
	a4 = -1
aL:
	if a4 <= q {
		A = W
		goto D
	}
	an = 0
	if b == an {
		X = an
		goto k
	}
	if q < 0 {
		X = an
		goto k
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ch <= q {
		X = 0
		goto k
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci+q<<2)), 0, 4)))
	X = cj
k:
	ck = Fn558(m, z, X)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		q = q + 1
		goto aJ
	}
	A = W | 512
D:
	if c|A&512 != 0 {
		ap = A
		goto T
	}
	C = A
	goto e
aM:
	W = U | 1024
	goto C
aq:
	b8 = Fn3258(m, s, 1004420)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto aM
	}
	ak = 64
	goto B
at:
	al = al + -1
	am = am + 1
	goto ar
j:
	A = W | 512
	goto D
aH:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a3 = cd
	goto aI
aK:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a4 = cg
	goto aL
U:
	a6 = c
	goto V
}
func Fn895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aT, b, U, k, aU, f, aV, V, aW, W, aX, X, aY, aZ, Y i
	var Z, a0, a1, aa, l, a2, g, a3, ab, a4, ac, a5, ad, a6, a7, ae i
	var af, w, ag, ah, ai, n, aj, ak, x, al, am, y, a8, an, a9, ao i
	var z, ba, bb, ap, A, C, bc, o, bd, be, bf, aq, bg, bh, q, D i
	var bi, r, E, bj, ar, as, at, F, bk, au, bl, av, bm, bn, aw, bo i
	var bp, bq, br, bs, c, ax, bt, G, bu, bv, bw, bx, H, by, bz, bA i
	var bB, K, bC, bD, bE, bF, bG, ay, bH, bI, L, bJ, s, bK, az, aA i
	var bL, bM, aB, aC, aD, N, bN, bO, O, aE, P, bP, bQ, bR, aF, bS i
	var bT, bU, bV, aG, bW, bX, bY, bZ, t, b0, b1, aH, b2, b3, b4, b5 i
	var b6, aI, b7, b8, aJ, b9, Q, aK, ca, cb, aL, R, cc, cd, aM, ce i
	var S, T, cf, cg, ch, aN, ci, aO, cj, ck, cl, cm, cn, co, cp, cq i
	var cr, cs, ct, aP, cu, d, cv, cw, cx, e i
	var cy, aQ, cz, aR, aS j
	_ = bp
	h = 0
	aT = m.G0
	b = aT - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = h
	*I(p.Add(a, v(u(b))+16)) = h
	*J(p.Add(a, v(u(b))+8)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = b + 24
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(aU) < 4 {
		Y = h
		goto n
	}
	f = *I(p.Add(a, u(l1)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	V = aV << 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = V
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	W = aW<<16 | V
	*I(p.Add(a, u(k))) = W
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	X = aX<<8 | W
	*I(p.Add(a, u(k))) = X
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	*I(p.Add(a, u(k))) = X | aY
	*I(p.Add(a, u(l1))) = f + 4
	aZ = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aZ + -4
	Y = 1
n:
	if Y == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 40, 1))))
	if a1&8 != 0 {
		goto g
	}
	aa = *I(p.Add(a, u(Z)))
	if aa < 772 {
		goto g
	}
	if aa == 65536 {
		goto g
	}
	l = b + 20
	a2 = *I(p.Add(a, v(u(l1))+4))
	if u(a2) < 4 {
		ae = 0
		goto o
	}
	g = *I(p.Add(a, u(l1)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ab = a3 << 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	ac = a4<<16 | ab
	*I(p.Add(a, u(l))) = ac
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	ad = a5<<8 | ac
	*I(p.Add(a, u(l))) = ad
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	*I(p.Add(a, u(l))) = ad | a6
	*I(p.Add(a, u(l1))) = g + 4
	a7 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = a7 + -4
	ae = 1
o:
	if ae == 0 {
		goto b
	}
	af = b + 8
	w = 0
	ag = *I(p.Add(a, v(u(l1))+4))
	if ag == w {
		x = w
		goto j
	}
	ah = ag + -1
	ai = *I(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if u(ah) < u(n) {
		x = w
		goto j
	}
	*I(p.Add(a, v(u(l1))+4)) = ah - n
	aj = 1
	ak = ai + aj
	*I(p.Add(a, u(l1))) = ak + n
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = n
	*I(p.Add(a, u(af))) = ak
	x = aj
j:
	if x == 0 {
		goto b
	}
g:
	al = b + 28
	am = *I(p.Add(a, v(u(l1))+4))
	if u(am) < 2 {
		ao = 0
		goto p
	}
	y = *I(p.Add(a, u(l1)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	an = a8 << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = an
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = am + -2
	*I(p.Add(a, u(l1))) = y + 2
	*I(p.Add(a, u(al))) = an | a9
	ao = 1
p:
	if ao == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+12))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	ap = bb & 8
	if ap != 0 {
		goto h
	}
	A = *I(p.Add(a, u(z)))
	if A < 772 {
		goto h
	}
	if A == 65536 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if C == 0 {
		goto b
	}
	bc = *I(p.Add(a, v(u(l1))+4))
	if u(bc) < u(C) {
		goto b
	}
	q = C
	D = A
q:
	if D < 772 {
		r = q
		goto i
	}
	if D == 65536 {
		r = q
		goto i
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	ar = q
	as = bi
r:
	at = 0
	F = Fn457(m, as, at)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if F == 0 {
		goto s
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 1))))
	if bl&1 == 0 {
		goto k
	}
	av = *I(p.Add(a, v(u(l0))+12))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 40, 1))))
	if bn&8 != 0 {
		goto l
	}
	aw = *I(p.Add(a, u(av)))
	if aw < 772 {
		goto l
	}
	if aw != 65536 {
		goto k
	}
l:
	bo = *I(p.Add(a, v(u(l0))+1880))
	bp = Fn467(m, au, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
k:
	br = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1880)) = F
	c = ar
	ax = F
t:
	cy = Fn4041(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 688, 8))) = cy
	G = *I(p.Add(a, v(u(l0))+1880))
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 688, 8)))
	cz = *J(p.Add(a, v(u(G))+680))
	aR = aQ + cz
	if v(aR) < v(aQ) {
		goto u
	}
	aS = aR
v:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 696, 8))) = aS
	bu = *I(p.Add(a, v(u(l0))+1880))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 732, 4)))
	Fn3734(m, bv, 522379, 2799)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(l0))+1880))
	*J(p.Add(a, base.MemoryEA(m, v(u(bx)), 732, 8))) = 0
	H = Fn3730(m, c, 522379, 2803)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(bz)), 732, 4))) = H
	if H != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn2573(m, 522379, 2805, 93978)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	K = 0
	Fn863(m, l0, 80, 524303, K, K)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = K
c:
	Fn2603(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(b))+16))
	Fn3734(m, cw, 522379, 2913)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = 0
d:
	m.G0 = b + 32
	return e
e:
	d = 0
	goto c
s:
	Fn2571(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn2573(m, 522379, 2778, 93978)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aP = 0
	Fn863(m, l0, 80, 524308, aP, aP)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d = at
	goto c
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 584, 4)))
	if bj == 0 {
		c = r
		ax = E
		goto t
	}
	ar = r
	as = E
	goto r
x:
	if o != 0 {
		goto y
	}
	e = 3
	goto d
b:
	Fn2571(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn2573(m, 522379, 2750, 93978)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aq = 0
	Fn863(m, l0, 50, 159, aq, aq)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = h
	goto c
h:
	o = *I(p.Add(a, v(u(l1))+4))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if o == bd {
		goto x
	}
	goto b
a:
	return 0
y:
	if ap != 0 {
		r = o
		goto i
	}
	bh = *I(p.Add(a, u(z)))
	q = o
	D = bh
	goto q
u:
	aS = -1
	goto v
w:
	bD = *I(p.Add(a, v(u(l1))+4))
	if u(bD) < u(c) {
		ay = 0
		goto z
	}
	if c == 0 {
		goto A
	}
	bE = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, H, bE, c)
A:
	bF = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bF + c
	bG = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bG - c
	ay = 1
z:
	if ay != 0 {
		goto B
	}
	Fn2571(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn2573(m, 522379, 2809, 93978)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	L = 0
	Fn863(m, l0, 50, 159, L, L)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d = L
	goto c
B:
	s = *I(p.Add(a, v(u(l0))+1880))
	bK = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 744, 4))) = bK
	az = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(s))+740)) = az
	*I(p.Add(a, v(u(s))+736)) = c
	aA = *I(p.Add(a, v(u(l0))+12))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 116, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 40, 1))))
	if bM&8 != 0 {
		goto f
	}
	aB = *I(p.Add(a, u(aA)))
	if aB < 772 {
		goto f
	}
	if aB == 65536 {
		goto f
	}
	if u(az) < 604801 {
		goto C
	}
	*I(p.Add(a, v(u(s))+740)) = 604800
C:
	aC = 0
	aD = *I(p.Add(a, v(u(l1))+4))
	if u(aD) < 2 {
		P = aC
		goto m
	}
	N = *I(p.Add(a, u(l1)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = bN<<8 | bO
	if aD+-2 != O {
		P = aC
		goto m
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	aE = N + 2
	*I(p.Add(a, u(l1))) = aE + O
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, u(b))) = aE
	P = 1
m:
	if P == 0 {
		goto D
	}
	bP = *I(p.Add(a, v(u(l1))+4))
	if bP == 0 {
		goto E
	}
D:
	Fn2571(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2573(m, 522379, 2830, 93978)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aF = 0
	Fn863(m, l0, 50, 159, aF, aF)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
f:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 560, 4)))
	t = Fn2612(m, bY, 1045207, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
	Fn862(m, l0, 80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto e
E:
	bT = Fn715(m, l0, b, 8192, b+16, 0, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto e
	}
	bV = *I(p.Add(a, v(u(b))+16))
	aG = 0
	bW = Fn717(m, l0, 8192, bV, aG, aG, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto e
	}
	goto f
F:
	aH = *I(p.Add(a, v(u(l0))+1880))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 732, 4)))
	b3 = Fn2624(m, b2, c, aH+588, b, t, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto G
	}
	Fn2571(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn2573(m, 522379, 2869, 93978)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aI = 0
	Fn863(m, l0, 80, 524294, aI, aI)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = t
	goto c
G:
	Fn2603(m, t)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 656, 4))) = 0
	b9 = *I(p.Add(a, u(b)))
	*I(p.Add(a, v(u(aJ))+584)) = b9
	Q = 3
	aK = *I(p.Add(a, v(u(l0))+12))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 116, 4)))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 40, 1))))
	if cb&8 != 0 {
		e = Q
		goto d
	}
	aL = *I(p.Add(a, u(aK)))
	if aL < 772 {
		e = Q
		goto d
	}
	if aL == 65536 {
		e = Q
		goto d
	}
	R = 0
	cc = *I(p.Add(a, v(u(l0))+4))
	cd = Fn167(m, l0)
	a = m.M
	aM = cd & 255
	if 13 < u(aM) {
		S = R
		goto H
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cc+aM<<2)), 716, 4)))
	S = ce
H:
	T = Fn2821(m, S)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if 0 < T {
		goto I
	}
	Fn2571(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn2573(m, 522379, 2888, 93978)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aN = 0
	Fn863(m, l0, 80, 786691, aN, aN)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = R
	goto c
I:
	aO = 1
	cj = *I(p.Add(a, v(u(b))+8))
	ck = *I(p.Add(a, v(u(b))+12))
	cl = *I(p.Add(a, v(u(l0))+1880))
	cm = Fn571(m, l0, S, l0+1192, 9374612, 10, cj, ck, cl+72, T, aO)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		d = R
		goto c
	}
	co = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4))) = T
	cp = *I(p.Add(a, v(u(b))+16))
	Fn3734(m, cp, 522379, 2905)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn336(m, l0, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = aO
	goto d
}
func Fn4046(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, aP, aQ, aR, b, an, U, C, h, aH, ao, ap, aq, ar, as, at i
	var au, e, D, V, E, f, F, W, G, H, av, aw, ax, J, K, L i
	var N, ay, az, aA, O, P, Q, R, aB, aC, aD, S, j, k, c, l i
	var X, n, g, o, Y, q, r, s, t, w, x, y, z, A, B, T i
	var aE, aF, aI, d, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, aS, aJ, aG, aT, aK, aL, aU, aM, aV, aN i
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	b = l1
	an = l2
	U = aO
	C = aP
	h = aQ
	aH = aR
	for {
		if an == 0 {
			break
		}
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		as = *I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4)))
		at = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
		au = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
		e = 3
		D = base.I32_rotl(ar+((C^U)&h^U+aH), e)
		V = 7
		E = base.I32_rotl(ap+U+(D&(h^C)^C), V)
		f = 11
		F = base.I32_rotl(aq+C+(E&(D^h)^h), f)
		W = 19
		G = base.I32_rotl(ao+h+(F&(E^D)^D), W)
		H = base.I32_rotl(au+D+(G&(F^E)^E), e)
		av = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		ax = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
		J = base.I32_rotl(ax+E+(H&(G^F)^F), V)
		K = base.I32_rotl(aw+F+(J&(H^G)^G), f)
		L = base.I32_rotl(av+G+(K&(J^H)^H), W)
		N = base.I32_rotl(at+H+(L&(K^J)^J), e)
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4)))
		az = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
		O = base.I32_rotl(aA+J+(N&(L^K)^K), V)
		P = base.I32_rotl(az+K+(O&(N^L)^L), f)
		Q = base.I32_rotl(ay+L+(P&(O^N)^N), W)
		R = base.I32_rotl(as+N+(Q&(P^O)^O), e)
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4)))
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
		aD = *I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4)))
		S = base.I32_rotl(aD+O+(R&(Q^P)^P), V)
		j = base.I32_rotl(aC+P+(S&(R^Q)^Q), f)
		k = base.I32_rotl(aB+Q+(j&(S^R)^R), W)
		c = 1518500249
		l = base.I32_rotl(ar+R+(k&(j|S)|j&S)+c, e)
		X = 5
		n = base.I32_rotl(au+S+(l&(k|j)|k&j)+c, X)
		g = 9
		o = base.I32_rotl(at+j+(n&(l|k)|l&k)+c, g)
		Y = 13
		q = base.I32_rotl(as+k+(o&(n|l)|n&l)+c, Y)
		r = base.I32_rotl(ap+l+(q&(o|n)|o&n)+c, e)
		s = base.I32_rotl(ax+n+(r&(q|o)|q&o)+c, X)
		t = base.I32_rotl(aA+o+(s&(r|q)|r&q)+c, g)
		w = base.I32_rotl(aD+q+(t&(s|r)|s&r)+c, Y)
		x = base.I32_rotl(aq+r+(w&(t|s)|t&s)+c, e)
		y = base.I32_rotl(aw+s+(x&(w|t)|w&t)+c, X)
		z = base.I32_rotl(az+t+(y&(x|w)|x&w)+c, g)
		A = base.I32_rotl(aC+w+(z&(y|x)|y&x)+c, Y)
		B = base.I32_rotl(ao+x+(A&(z|y)|z&y)+c, e)
		T = base.I32_rotl(av+y+(B&(A|z)|A&z)+c, X)
		aE = base.I32_rotl(ay+z+(T&(B|A)|B&A)+c, g)
		aF = base.I32_rotl(aB+A+(aE&(T|B)|T&B)+c, Y)
		aI = aF ^ aE
		d = 1859775393
		Z = base.I32_rotl(ar+B+(aI^T)+d, e)
		aa = base.I32_rotl(at+T+(aI^Z)+d, g)
		ab = base.I32_rotl(au+aE+(Z^aF^aa)+d, f)
		ac = 15
		ad = base.I32_rotl(as+aF+(aa^Z^ab)+d, ac)
		ae = base.I32_rotl(aq+Z+(ab^aa^ad)+d, e)
		af = base.I32_rotl(az+aa+(ad^ab^ae)+d, g)
		ag = base.I32_rotl(aw+ab+(ae^ad^af)+d, f)
		ah = base.I32_rotl(aC+ad+(af^ae^ag)+d, ac)
		ai = base.I32_rotl(ap+ae+(ag^af^ah)+d, e)
		aj = base.I32_rotl(aA+af+(ah^ag^ai)+d, g)
		ak = base.I32_rotl(ax+ag+(ai^ah^aj)+d, f)
		al = base.I32_rotl(aD+ah+(aj^ai^ak)+d, ac)
		am = base.I32_rotl(ao+ai+(ak^aj^al)+d, e)
		aS = *I(p.Add(a, u(l0)))
		aJ = am + aS
		*I(p.Add(a, u(l0))) = aJ
		aG = base.I32_rotl(ay+aj+(al^ak^am)+d, g)
		aT = *I(p.Add(a, v(u(l0))+12))
		aK = aG + aT
		*I(p.Add(a, v(u(l0))+12)) = aK
		aL = base.I32_rotl(av+ak+(am^al^aG)+d, f)
		aU = *I(p.Add(a, v(u(l0))+8))
		aM = aL + aU
		*I(p.Add(a, v(u(l0))+8)) = aM
		aV = *I(p.Add(a, v(u(l0))+4))
		aN = base.I32_rotl(aB+al+(aG^am^aL)+d, ac) + aV
		*I(p.Add(a, v(u(l0))+4)) = aN
		b = b + 64
		an = an + -1
		U = aK
		C = aM
		h = aN
		aH = aJ
		continue
		break
	}
	return
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, al, c, K, am, r, an, L, ao, N, ap, aq, d, O, h, P i
	var ar, as, Q, at, au, av, aw, s, R, ax, S, k, ay, az, aA, T i
	var aB, aC, aD, aE, aF, U, aG, aH, V, t, aI, aJ, aK, W, aL, X i
	var aM, aN, aO, aP, aQ, Y, aR, aS, aT, aU, aV, aW, Z, aX, aY, aZ i
	var a0, a1, a2, a3, aa, ab, a4, a5, ac, a6, a7, a8, a9, ad, ba, bb i
	var bc, bd, be, l, bf, bg, w, bh, ae, bi, bj, bk, bl, bm, af, bn i
	var n, bo, ag, x, bp, y, bq, br, bs, ah, bt, bu, bv, bw, ai, z i
	var A, C, aj, bx, by, f, bz, D, bA, bB, bC, bD, bE, bF, bG, bH i
	var bI, e, bJ, bK, bL, bM, E, bN, bO, bP, F, bQ, bR, g, bS, bT i
	var bU, bV, bW, ak, bX, bY, bZ, b0, b1, b2, o, b3, b4, b5, b6, b7 i
	var G i
	var H j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = av, aB, aJ, aM, aO, a1, a6, bc, bX, bZ, b1, b4, b6
	q = 0
	al = m.G0
	c = al - 1072
	m.G0 = c
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = H
	K = Fn1277(m, l0, 133, q, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if K <= -1 {
		goto n
	}
	d = l0
	O = K
	h = 0
o:
	if l2 != 0 {
		goto p
	}
	P = 1223
q:
	ar = Fn3887(m, c+8, P, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		o = q
		goto g
	}
	Q = c + 8
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 1))))
	au = at | 1
	*B(p.Add(a, v(u(Q))+12)) = b(au)
	av = Fn2576(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = s
	R = Fn1277(m, d, 133, s, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if R < 0 {
		goto h
	}
	S = 0
	k = Fn2407(m, c+32, 865851, S, S, l6, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	az = Fn2394(m, k, 1226, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	T = R
r:
	aB = Fn2576(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn2337(m, k, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto s
	}
	aF = *I(p.Add(a, v(u(c))+32))
	if aF != 0 {
		goto t
	}
s:
	U = 0
	aG = Fn1277(m, d, 2, U, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto i
	}
	V = 0
	t = Fn1277(m, d, 133, V, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if t < 0 {
		goto i
	}
	if T < t {
		goto u
	}
i:
	aJ = Fn2580(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	Fn2384(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(c))+32))
	if aa != 0 {
		ak = aa
		goto j
	}
h:
	ab = 0
	a4 = Fn1277(m, d, 128, O, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		goto k
	}
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1068, 4))) = ac
	*I(p.Add(a, v(u(c))+1060)) = ac
	a6 = Fn2576(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l6&1 == 0 {
		goto v
	}
	a8 = Fn4204(m, c+1060, c+1056, c+1068, 757067, d, 1226, c+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto l
	}
w:
	bZ = Fn2578(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
k:
	b1 = Fn2580(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	o = ab
g:
	Fn3884(m, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if h == 0 {
		G = o
		goto m
	}
	b4 = Fn1284(m, h)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn1260(m, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	G = o
m:
	m.G0 = c + 1072
	return G
n:
	r = Fn1259(m, 9475100)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r != 0 {
		goto x
	}
	G = 0
	goto m
a:
	return 0
x:
	L = Fn1283(m, r, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = 0
	ap = Fn1277(m, L, 133, N, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = L
	O = ap
	h = r
	goto o
p:
	P = l2
	goto q
j:
	bX = Fn2578(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = ak
	goto g
y:
	a1 = Fn2580(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
t:
	aO = Fn2578(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+32))
	if l6&1 != 0 {
		goto z
	}
	Y = l6
A:
	aR = Fn2967(m, aQ, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto B
	}
	aT = *I(p.Add(a, v(u(c))+32))
	Fn3229(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 0
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 520522, 85, 235248)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 9, 126, Z, Z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
u:
	W = Fn2556(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if W < 0 {
		goto C
	}
	X = 8388607
D:
	if X&W != 524556 {
		goto y
	}
	aM = Fn2578(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = t
	goto r
C:
	X = 2147483647
	goto D
B:
	if l1 == 0 {
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3229(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, u(l1))) = a0
	goto b
z:
	Y = 133
	goto A
l:
	bc = Fn2580(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(c))+1060))
	*I(p.Add(a, v(u(c))+1064)) = be
	l = *I(p.Add(a, v(u(c))+1068))
	bf = Fn9471(m, l, 757271)
	a = m.M
	if bf != 0 {
		goto E
	}
	bg = *I(p.Add(a, v(u(c))+1056))
	w = Fn1085(m, 0, c+1064, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	ae = Fn2904(m, w, l4, l5)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if l1 == 0 {
		goto F
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3229(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = ae
F:
	Fn1088(m, w)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = ae
c:
	if e != 0 {
		g = e
		goto e
	}
d:
	bJ = Fn2557(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		g = 0
		goto e
	}
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 520522, 207, 31825)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 9, 524301, E, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	g = E
e:
	bS = *I(p.Add(a, v(u(c))+1068))
	Fn3741(m, bS, 520522, 209)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(c))+1060))
	bV = *I(p.Add(a, v(u(c))+1056))
	Fn3742(m, bU, bV, 520522, 210)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	ak = g
	goto j
v:
	if l6&2 != 0 {
		goto G
	}
	ad = 796287
H:
	ba = Fn4197(m, c+1060, c+1056, c+1068, ad, d, 1226, c+8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto w
	}
	goto l
G:
	ad = 757425
	goto H
I:
	Fn2571(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn2573(m, 520522, 159, 31825)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 9, 104, F, F)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn4216(m, n)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	g = F
	goto e
E:
	bm = Fn9471(m, l, 757124)
	a = m.M
	if bm != 0 {
		goto J
	}
	af = 0
	bn = *I(p.Add(a, v(u(c))+1056))
	n = Fn4214(m, af, c+1064, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if n == 0 {
		e = af
		goto c
	}
	ag = 0
	x = Fn3892(m, c+32, 1024, ag, c+8)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if x < 0 {
		goto I
	}
	y = Fn4249(m, n, c+32, x)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn4216(m, n)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn3737(m, c+32, x)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if y == 0 {
		e = ag
		goto c
	}
	ah = Fn2904(m, y, l4, l5)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if l1 == 0 {
		goto K
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3229(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = ah
K:
	Fn1088(m, y)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = ah
	goto c
J:
	ai = 757271
	z = 0
	A = Fn9478(m, l)
	a = m.M
	C = Fn9478(m, ai)
	a = m.M
	if A <= C+1 {
		f = z
		goto f
	}
	aj = l + A - C
	bx = Fn9471(m, aj, ai)
	a = m.M
	if bx != 0 {
		f = z
		goto f
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+-1)), 0, 1))))
	if by != 32 {
		f = z
		goto f
	}
	f = A + (C ^ -1)
f:
	if f < 1 {
		goto L
	}
	bz = *I(p.Add(a, v(u(c))+1068))
	D = Fn1059(m, 0, bz, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 96, 4)))
	if bB == 0 {
		goto d
	}
	bC = *I(p.Add(a, u(D)))
	bD = *I(p.Add(a, v(u(c))+1056))
	bE = Fn1079(m, bC, l1, c+1064, bD, l4, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = bE
	goto c
L:
	if l6&3 != 2 {
		goto d
	}
	bG = *I(p.Add(a, v(u(c))+1056))
	bH = Fn5631(m, l1, c+1064, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = bH
	goto c
}
func Fn6800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, aq, b, ar, as, J, at, d, au, av, w, aw, K, L, ax, ay i
	var az, x, aA, N, O, aB, P, Q, aC, R, q, r, e, aD, aE, aF i
	var y, aG, aH, S, aI, T, aJ, aK, aL, aM, U, aN, aO, V, W, aP i
	var aQ, aR, aS, X, z, aT, aU, aV, aW, Y, aX, aY, c, aZ, a0, a1 i
	var a2, Z, j, A, a3, aa, ab, a4, a5, a6, a7, ac, a8, ad, a9, B i
	var ba, bb, bc, bd, be, bf, bg, ae, k, bh, af, ag, s, bi, bj, bk i
	var bl, ah, bm, bn, bo, bp, bq, br, t, ai, aj, C, D, bs, bt, bu i
	var bv, bw, bx, n, by, bz, bA, bB, bC, bD, f, ak, bE, al, bF, E i
	var am, an, ao, F, G, bG, bH, ap, bI, l, g, h, bJ, bK, bL, bM i
	var H i
	o = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = o
	*I(p.Add(a, v(u(b))+84)) = o
	if l0 == o {
		goto l
	}
	if l1 != 0 {
		goto m
	}
l:
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 521937, 323, 55846)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 57, 786690, J, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = o
h:
	m.G0 = b + 96
	return H
m:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 521937, 328, 55846)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 158, w, w)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		H = w
		goto h
	}
a:
	return 0
n:
	if l2&1 != 0 {
		goto o
	}
	if l2&2 == 0 {
		goto p
	}
	K = 0
	q = K
	r = 30503
	e = K
e:
	if l2&3 != 0 {
		goto q
	}
	T = 0
r:
	if q != 0 {
		goto s
	}
	aJ = Fn2043(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+68)) = aJ
	*I(p.Add(a, v(u(b))+64)) = r
	aL = Fn1302(m, l0, 9330836, b+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 1 {
		l = e
		goto d
	}
s:
	U = *I(p.Add(a, v(u(b))+88))
	if U == 0 {
		goto t
	}
	aN = Fn2865(m, l0, 1026744, U, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		l = e
		goto d
	}
t:
	V = *I(p.Add(a, v(u(b))+84))
	if V == 0 {
		goto u
	}
	W = 0
	aP = Fn2865(m, l0, 1028250, V, T)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if l2&4 == 0 {
		g = W
		h = e
		goto c
	}
	if aP != 0 {
		goto i
	}
	g = W
	h = e
c:
	bJ = *I(p.Add(a, v(u(b))+88))
	Fn3736(m, bJ, h, 521937, 378)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, v(u(b))+84))
	Fn3734(m, bL, 521937, 379)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = g
	goto h
d:
	g = 0
	h = l
	goto c
v:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aC = base.B2i32(Q == 1172)
	if Q == 1172 {
		goto w
	}
	R = 119886
x:
	q = aC
	r = R
	e = P
	goto e
o:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if ax != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 521937, 344, 55846)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 221, x, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = x
	goto d
p:
	if l2&4 != 0 {
		goto v
	}
	L = 0
	q = 1
	r = L
	e = L
	goto e
y:
	N = 0
	O = Fn2024(m, l1, b+88)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if O != 0 {
		q = N
		r = 30488
		e = O
		goto e
	}
	g = N
	h = 0
	goto c
w:
	R = P
	goto x
q:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if aD != 0 {
		goto z
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 521937, 355, 55846)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 220, y, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = y
	h = e
	goto c
z:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	S = Fn2018(m, l1, aH, b+84, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if S == 0 {
		l = e
		goto d
	}
	T = S
	goto r
i:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if aS&1 == 0 {
		goto A
	}
	X = 0
	z = *I(p.Add(a, v(u(d))+16))
	if z == 0 {
		g = X
		h = e
		goto c
	}
	aT = Fn4140(m, z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+52)) = aT
	*I(p.Add(a, v(u(b))+48)) = 969490
	aV = Fn1302(m, l0, 1562058, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV < 1 {
		g = X
		h = e
		goto c
	}
	Y = Fn2707(m, z)
	a = m.M
	if Y != 0 {
		goto B
	}
	g = 1
	h = e
	goto c
u:
	if l2&4 == 0 {
		l = e
		goto d
	}
	goto i
A:
	c = Fn1416(m, aR)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		l = e
		goto d
	}
	Fn1421(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, u(d)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	Z = *I(p.Add(a, v(u(d))+8))
	if Z != 0 {
		goto C
	}
	f = 0
b:
	if c == 0 {
		goto j
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if ak == 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+36)) = ak + -1
E:
	Fn1420(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	g = f
	h = e
	goto c
B:
	*I(p.Add(a, v(u(b))+36)) = Y
	*I(p.Add(a, v(u(b))+32)) = 910894
	aX = Fn1302(m, l0, 1562058, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = base.B2i32(0 < aX)
	h = e
	goto c
C:
	j = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if A == 0 {
		aa = j
		goto F
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	aa = a3
F:
	ab = *I(p.Add(a, v(u(d))+12))
	a4 = Fn4140(m, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = a4
	a6 = Fn1302(m, l0, 1562282, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 1 {
		f = j
		goto b
	}
	ac = Fn1423(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = Fn1423(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = Fn1423(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if B == 0 {
		f = j
		goto b
	}
	bb = Fn2057(m, d, ac, ad, B, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		f = j
		goto b
	}
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if be == 407 {
		goto G
	}
	ah = 1027771
H:
	bm = Fn2864(m, l0, ah, ac)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = j
		goto b
	}
	bo = Fn2864(m, l0, 1555501, ad)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = j
		goto b
	}
	bq = Fn2864(m, l0, 1555495, B)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		f = j
		goto b
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = t
	ai = *I(p.Add(a, v(u(d))+28))
	aj = *I(p.Add(a, v(u(d))+4))
	if aj == 0 {
		f = t
		goto b
	}
	switch ai + -2 {
	case 0:
		C = 1028647
		goto f
	default:
		f = t
		goto b
	case 2:
		goto I
	case 4:
		goto J
	}
G:
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	if bg != 407 {
		s = 0
		goto g
	}
	ae = 0
	k = ae
K:
	if k == 24 {
		s = ae
		goto g
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d+44+k)), 0, 4)))
	if bh == 0 {
		goto L
	}
	k = k + 4
	goto K
M:
	if s == 0 {
		f = j
		goto b
	}
	bi = Fn4140(m, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = bi
	bk = Fn1302(m, l0, 1562266, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 1 {
		f = j
		goto b
	}
	ah = 1027641
	goto H
g:
	goto M
L:
	if k == 8 {
		goto N
	}
	af = 0
O:
	if k == 16 {
		goto P
	}
	ag = af
Q:
	s = ag
	goto g
N:
	af = 682
	goto O
P:
	ag = 683
	goto Q
f:
	D = Fn2093(m, d, aj, ai, b+92, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if D == 0 {
		f = t
		goto b
	}
	bt = *I(p.Add(a, v(u(b))+92))
	bu = Fn2865(m, l0, C, bt, D)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(b))+92))
	Fn3736(m, bw, D, 521937, 245)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = 0
	if bu == n {
		f = n
		goto b
	}
	by = Fn2864(m, l0, 1539890, Z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		f = n
		goto b
	}
	if ab == 0 {
		goto R
	}
	bA = Fn2864(m, l0, 1539159, ab)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		f = n
		goto b
	}
R:
	if A == 0 {
		goto S
	}
	bC = Fn2865(m, l0, 1028177, A, aa)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		f = n
		goto b
	}
S:
	f = 1
	goto b
J:
	C = 1028601
	goto f
I:
	C = 1028621
	goto f
j:
	goto E
D:
	bE = *I(p.Add(a, v(u(c))+24))
	al = bE + -1
	*I(p.Add(a, v(u(c))+24)) = al
	bF = *I(p.Add(a, v(u(c))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bF+al<<2)), 0, 4)))
	am = *I(p.Add(a, v(u(c))+32))
	if u(am) <= u(E) {
		goto k
	}
	an = *I(p.Add(a, v(u(c))+12))
	ao = E - am
	*I(p.Add(a, v(u(c))+12)) = an + ao
	F = ao
	G = (an + -1) & 15
T:
	if F == 0 {
		goto k
	}
	if G != 0 {
		goto U
	}
	bG = *I(p.Add(a, v(u(c))+4))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = bH
	ap = 15
V:
	F = F + 1
	G = ap
	goto T
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = E
	goto j
U:
	ap = G + -1
	goto V
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aP, b, l, aQ, aR, ak, aS, N, c, aT, d, aU, e, aV, aW i
	var aX, O, aY, P, al, C, Q, R, am, an, ao, aZ, a0, a1, a2, a3 i
	var a4, ap, q, S, r, a5, aq, ar, as, D, o, T, U, at, a6, V i
	var a7, a8, a9, au, av, ba, bb, bc, E, bd, be, bf, bg, W, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, s, bq, br, bs, X, bt, bu, aw, bv i
	var bw, bx, Y, by, bz, t, bA, bB, bC, Z, bD, bE, ax, bF, bG, bH i
	var aa, bI, bJ, w, bK, bL, bM, ab, bN, bO, n, bP, ay, bQ, bR, x i
	var ac, bS, bT, bU, F, bV, bW, bX, bY, y, ad, bZ, b0, b1, G, b2 i
	var b3, az, b4, b5, H, ae, b6, b7, b8, J, b9, ca, cb, aA, cc, aB i
	var aC, cd, ce, cf, aD, aE, cg, ch, z, ci, af, cj, ag, ck, ah, cl i
	var ai, cm, aj, cn, co, K, aF, cp, cq, aG, aH, cr, cs, aI, L, aJ i
	var ct, cu, aK, aL, aM, cv, cw, aN, cx, cy, aO, cz, cA, f, g, h i
	var j, cB, cC, cD i
	_, _ = a2, a6
	A = 0
	aP = m.G0
	b = aP - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = A
	*I(p.Add(a, v(u(b))+152)) = A
	*I(p.Add(a, v(u(b))+148)) = A
	l = l1 + 52
	if l0 == 0 {
		goto r
	}
	if l1 != 0 {
		goto s
	}
r:
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 521937, 473, 55857)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ak = 0
	Fn2574(m, 57, 786690, ak, ak)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 0
	f = A
	g = N
	h = N
	j = N
b:
	Fn4778(m, j)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn4778(m, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn4778(m, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.G0 = b + 160
	return h
s:
	c = Fn4780(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = Fn4780(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = Fn4780(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if d == 0 {
		goto i
	}
	if e != 0 {
		goto t
	}
i:
	Fn2571(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn2573(m, 521937, 482, 55857)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 57, 524303, O, O)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		f = e
		g = d
		h = O
		j = c
		goto b
	}
a:
	return 0
t:
	P = l2 & 1
	if P == 0 {
		goto u
	}
	C = 30488
	Q = 1027052
	R = 1026961
j:
	am = b + 152
	an = b + 148
	ao = b + 156
	if am == 0 {
		goto v
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = aZ
v:
	if an == 0 {
		goto w
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = a0
w:
	if ao == 0 {
		goto x
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = a1
x:
	a2 = Fn4635(m, l1, c, d, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if c != 0 {
		goto y
	}
	ap = -1
z:
	q = *I(p.Add(a, v(u(b))+152))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = S + -1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if a5&4 == 0 {
		goto A
	}
	aq = *I(p.Add(a, v(u(q))+8))
	ar = 0
	if ar < aq {
		goto B
	}
	as = ar
C:
	D = 0
	o = D
	T = D
	U = D
	at = D
D:
	if as == o {
		goto E
	}
	a6 = base.B2i32(r == o)
	if r == o {
		goto F
	}
	V = at
G:
	a7 = *I(p.Add(a, u(q)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+T)), 0, 4)))
	a9 = Fn1357(m, a8)
	a = m.M
	if r == o {
		goto H
	}
	au = 0
I:
	o = o + 1
	T = T + 4
	U = (V^-1)&32 + U + au
	at = V
	goto D
u:
	if l2&2 == 0 {
		al = 0
		C = 30152
		Q = al
		R = al
		goto j
	}
	C = 30503
	Q = 1027061
	R = 1026967
	goto j
y:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ap = a4
	goto z
e:
	if P == 0 {
		goto J
	}
	*I(p.Add(a, v(u(b))+136)) = ap
	*I(p.Add(a, v(u(b))+132)) = E
	*I(p.Add(a, v(u(b))+128)) = C
	bd = Fn1302(m, l0, 9330935, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if 1 <= bd {
		goto k
	}
c:
	f = e
	g = d
	h = 0
	j = c
	goto b
A:
	if S != 0 {
		goto K
	}
	E = 0
	goto e
B:
	as = aq
	goto C
E:
	if S != 0 {
		goto L
	}
	av = 0
M:
	E = av
	goto e
F:
	V = -1
	goto G
H:
	au = a9
	goto I
L:
	av = U
	goto M
K:
	ba = *I(p.Add(a, u(q)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+r<<2)), 0, 4)))
	bc = Fn1357(m, bb)
	a = m.M
	E = bc + r<<5
	goto e
k:
	W = 0
	bh = *I(p.Add(a, v(u(b))+152))
	bi = Fn2864(m, l0, Q, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		f = e
		g = d
		h = W
		j = c
		goto b
	}
	bk = *I(p.Add(a, v(u(b))+148))
	bl = Fn2864(m, l0, R, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		f = e
		g = d
		h = W
		j = c
		goto b
	}
	if P == 0 {
		goto l
	}
	bn = *I(p.Add(a, v(u(b))+156))
	bo = Fn2864(m, l0, 1026944, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = e
		g = d
		h = W
		j = c
		goto b
	}
	s = 0
	if c == s {
		X = s
		goto m
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bq <= s {
		X = 0
		goto m
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+0)), 0, 4)))
	X = bs
m:
	bt = Fn2864(m, l0, 1028578, X)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		f = e
		g = d
		h = s
		j = c
		goto b
	}
	aw = 0
	if c == aw {
		Y = aw
		goto n
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bv <= 1 {
		Y = 0
		goto n
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+4)), 0, 4)))
	Y = bx
n:
	by = Fn2864(m, l0, 1028559, Y)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		f = e
		g = d
		h = s
		j = c
		goto b
	}
	t = 0
	if d == t {
		Z = t
		goto o
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bA <= t {
		Z = 0
		goto o
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+0)), 0, 4)))
	Z = bC
o:
	bD = Fn2864(m, l0, 1028567, Z)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		f = e
		g = d
		h = t
		j = c
		goto b
	}
	ax = 0
	if d == ax {
		aa = ax
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bF <= 1 {
		aa = 0
		goto p
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+4)), 0, 4)))
	aa = bH
p:
	bI = Fn2864(m, l0, 1028548, aa)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		f = e
		g = d
		h = t
		j = c
		goto b
	}
	w = 0
	if e == w {
		ab = w
		goto q
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bK <= w {
		ab = 0
		goto q
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+0)), 0, 4)))
	ab = bM
q:
	bN = Fn2864(m, l0, 1026977, ab)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		f = e
		g = d
		h = w
		j = c
		goto b
	}
	n = 2
N:
	if c != 0 {
		goto O
	}
	ay = -1
P:
	if ay <= n {
		goto l
	}
	*I(p.Add(a, v(u(b))+96)) = n + 1
	bQ = Fn1302(m, l0, 1028241, b+96)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ < 1 {
		f = e
		g = d
		h = w
		j = c
		goto b
	}
	x = 0
	ac = n + x
	if c == x {
		F = x
		goto f
	}
	if ac < 0 {
		F = x
		goto f
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bS <= ac {
		F = 0
		goto f
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT+ac<<2)), 0, 4)))
	F = bU
f:
	bV = Fn2864(m, l0, x, F)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+80)) = n + 1
	bX = Fn1302(m, l0, 1028214, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX < 1 {
		goto c
	}
	y = 0
	ad = n + y
	if d == y {
		G = y
		goto g
	}
	if ad < 0 {
		G = y
		goto g
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bZ <= ad {
		G = 0
		goto g
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+ad<<2)), 0, 4)))
	G = b1
g:
	b2 = Fn2864(m, l0, y, G)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto c
	}
	az = n + 1
	*I(p.Add(a, v(u(b))+64)) = az
	b4 = Fn1302(m, l0, 1028226, b+64)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 < 1 {
		goto c
	}
	H = 0
	ae = n + -1
	if e == H {
		J = H
		goto h
	}
	if ae < 0 {
		J = H
		goto h
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b6 <= ae {
		J = 0
		goto h
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7+ae<<2)), 0, 4)))
	J = b8
h:
	b9 = Fn2864(m, l0, H, J)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto c
	}
	n = az
	goto N
J:
	*I(p.Add(a, v(u(b))+116)) = E
	*I(p.Add(a, v(u(b))+112)) = C
	bf = Fn1302(m, l0, 9330836, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf < 1 {
		goto c
	}
	goto k
l:
	if l2&128 == 0 {
		goto d
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	aA = cb & 61440
	if aA == 4096 {
		goto Q
	}
	if aA != 0 {
		goto d
	}
	if l != 0 {
		goto R
	}
	aB = 1
S:
	if aB != 0 {
		goto d
	}
	aC = 0
	cd = Fn1302(m, l0, 9331319, aC)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if 1 <= cd {
		goto d
	}
	f = e
	g = d
	h = aC
	j = c
	goto b
O:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ay = bP
	goto P
d:
	f = e
	g = d
	h = 1
	j = c
	goto b
Q:
	if l != 0 {
		goto T
	}
	aD = 1
U:
	if aD == 0 {
		goto V
	}
	aE = 0
	cg = Fn1302(m, l0, 1559847, aE)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if 1 <= cg {
		goto d
	}
	f = e
	g = d
	h = aE
	j = c
	goto b
R:
	cc = Fn9463(m, l, 17638484, 20)
	a = m.M
	aB = base.B2i32(cc == 0)
	goto S
V:
	z = 0
	if l != 0 {
		goto W
	}
	af = 64
X:
	if l != 0 {
		goto Y
	}
	ag = 911
Z:
	if l != 0 {
		goto aa
	}
	ah = 64
ab:
	if l != 0 {
		goto ac
	}
	ai = 20
ad:
	if l != 0 {
		goto ae
	}
	aj = 1
af:
	cn = Fn1302(m, l0, 9324717, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn < 1 {
		f = e
		g = d
		h = z
		j = c
		goto b
	}
	K = -64
ag:
	aF = K + 8
	if aF != 0 {
		goto ah
	}
	aG = 0
ai:
	*I(p.Add(a, v(u(b))+48)) = aG
	if af == 64 {
		goto aj
	}
	aH = 9359917
ak:
	*I(p.Add(a, v(u(b))+52)) = aH
	cr = Fn1302(m, l0, 1561270, b+48)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr < 1 {
		f = e
		g = d
		h = z
		j = c
		goto b
	}
	if ag == 911 {
		goto al
	}
	aI = 0
am:
	L = -64
an:
	aJ = L + 8
	if aJ != 0 {
		goto ao
	}
	aK = 0
ap:
	*I(p.Add(a, v(u(b))+36)) = aK
	*I(p.Add(a, v(u(b))+32)) = aI
	if ah == 64 {
		goto aq
	}
	aL = 9359917
ar:
	if ag == 911 {
		goto as
	}
	aM = 9359917
at:
	*I(p.Add(a, v(u(b))+40)) = aM
	cv = Fn1302(m, l0, 1561238, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv < 1 {
		f = e
		g = d
		h = z
		j = c
		goto b
	}
	*I(p.Add(a, v(u(b))+16)) = ai
	if ai == 20 {
		goto au
	}
	aN = 9359917
av:
	*I(p.Add(a, v(u(b))+20)) = aN
	cx = Fn1302(m, l0, 1561294, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx < 1 {
		f = e
		g = d
		h = z
		j = c
		goto b
	}
	*I(p.Add(a, u(b))) = aj
	if aj == 1 {
		goto aw
	}
	aO = 9359917
ax:
	*I(p.Add(a, v(u(b))+4)) = aO
	cz = Fn1302(m, l0, 1561187, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz < 1 {
		f = e
		g = d
		h = z
		j = c
		goto b
	}
	goto d
T:
	cf = Fn9463(m, l, 17638484, 20)
	a = m.M
	aD = base.B2i32(cf == 0)
	goto U
W:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	af = ci
	goto X
Y:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ag = cj
	goto Z
aa:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ah = ck
	goto ab
ac:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	ai = cl
	goto ad
ae:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aj = cm
	goto af
ay:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(k[0]))), 0, 4)))
	aG = cq
	goto ai
ah:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(k[1]))), 0, 4)))
	if af != cp {
		K = aF
		goto ag
	}
	goto ay
aj:
	aH = 1415666
	goto ak
al:
	aI = 1071631
	goto am
az:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[0]))), 0, 4)))
	aK = cu
	goto ap
ao:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[1]))), 0, 4)))
	if ah != ct {
		L = aJ
		goto an
	}
	goto az
aq:
	aL = 1415666
	goto ar
as:
	aM = aL
	goto at
au:
	aN = 1415666
	goto av
aw:
	aO = 1415666
	goto ax
}
func Fn12296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, d, l, ax, aa, ay, az, q, x, aA, aB, aC, aD, aE, aF, aG i
	var C, aH, aI, aJ, ab, aK, e, ac, aL, O, aM, ad, aN, aO, ae, aP i
	var af, D, aQ, P, aR, aS, aT, y, Q, aU, c, R, r, aV, aW, aX i
	var E, aY, S, aZ, a0, a1, s, a2, a3, a4, a5, a6, a7, ag, a8, a9 i
	var T, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, g, F, bk, V, bl i
	var W, bm, bn, f, X, ah, bo, bp, bq, t, Y, br, ai, G, bs, aj i
	var ak, o, bt, w, bu, al, am, K, bv, L, bw, z, bx, A, an, N i
	var by, ao, bz, ap, bA, bB, aq, ar, as, at, au, n i
	var bC, bD, Z, bE, bF, av, bG, bH, bI, bJ, bK j
	_, _, _, _, _, _, _, _, _, _ = az, aB, aI, a9, bb, bd, bg, bi, bt, bx
	aw = m.G0
	d = aw - 1536
	m.G0 = d
	l = l0 + 3128
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ax&15 != 0 {
		goto i
	}
	aa = 0
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(aa), base.Ui32(i(10))))
	if ay == aa {
		goto j
	}
i:
	az = Fn9547(m, l, 0)
	a = m.M
j:
	q = 0
	x = Fn12268(m, l0, l2, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9550(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if aC == 1 {
		n = q
		goto b
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1680, 1))))
	if aD != 1 {
		n = q
		goto b
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 17905328, 1))))
	if aE&1 != 0 {
		goto k
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if aF == 0 {
		n = q
		goto b
	}
k:
	if x != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1524, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1532, 4))) = 0
	*I(p.Add(a, v(u(d))+1528)) = d + 1524
	aG = *I(p.Add(a, v(u(l0))+1024))
	C = Fn25539(m, d+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1024)) = C
	aI = Fn25475(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	ab = Fn9798(m, 120)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if ab == 0 {
		goto f
	}
	e = Fn12990(m, ab)
	a = m.M
	ac = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(ac)
	*I(p.Add(a, u(e))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*I(p.Add(a, v(u(e))+48)) = ac
	*I(p.Add(a, v(u(e))+44)) = 15060140
	aL = 257
	*H(p.Add(a, v(u(e))+105)) = h(aL)
	*I(p.Add(a, v(u(e))+80)) = 0
	O = 1
	*B(p.Add(a, v(u(e))+103)) = b(O)
	*B(p.Add(a, v(u(e))+64)) = b(O)
	*J(p.Add(a, v(u(e))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	aM = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aM&4096 != 0 {
		goto m
	}
	ad = 3
n:
	*I(p.Add(a, v(u(e))+52)) = ad
	aN = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+384)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 1752, 4)))
	*I(p.Add(a, v(u(e))+44)) = ae
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	if aP&4096 != 0 {
		goto o
	}
	af = 3
p:
	*I(p.Add(a, v(u(e))+52)) = af
	D = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	P = *I(p.Add(a, v(u(D))+4))
	if u(aQ-P) < 8 {
		goto q
	}
	*I(p.Add(a, v(u(D))+4)) = P + 8
	y = P
r:
	if y == 0 {
		goto s
	}
	Q = Fn9798(m, 264)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if Q != 0 {
		bC = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, v(u(d))+16)) = bC
		bD = *J(p.Add(a, v(u(d))+16))
		*J(p.Add(a, v(u(d))+8)) = bD
		c = Fn12990(m, Q)
		a = m.M
		Z = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Z
		*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = Z
		R = 1
		*I(p.Add(a, v(u(c))+136)) = R
		*B(p.Add(a, v(u(c))+132)) = b(R)
		*I(p.Add(a, v(u(c))+128)) = R
		r = 0
		*I(p.Add(a, v(u(c))+112)) = r
		*I(p.Add(a, v(u(c))+120)) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = r
		*I(p.Add(a, v(u(c))+196)) = 9
		*B(p.Add(a, v(u(c))+184)) = b(r)
		*I(p.Add(a, v(u(c))+180)) = r
		*I(p.Add(a, v(u(c))+176)) = 15060140
		*I(p.Add(a, v(u(c))+172)) = r
		*J(p.Add(a, v(u(c))+164)) = Z
		*I(p.Add(a, u(c))) = 9916812
		*I(p.Add(a, v(u(c))+116)) = c + 120
		*I(p.Add(a, v(u(c))+204)) = c + 208
		aV = i(*B(p.Add(a, v(u(e))+111)))
		*B(p.Add(a, v(u(c))+111)) = b(aV)
		*J(p.Add(a, v(u(c))+188)) = 1
		*B(p.Add(a, v(u(c))+200)) = b(r)
		bE = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = bE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = Q
	*I(p.Add(a, u(y))) = 10274252
s:
	aW = m.G1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+380)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	S = *I(p.Add(a, v(u(E))+4))
	if u(aY-S) < 8 {
		goto t
	}
	*I(p.Add(a, v(u(E))+4)) = S + 8
	s = S
u:
	if s != 0 {
		goto v
	}
	a2 = *I(p.Add(a, v(u(d))+1528))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = 0
w:
	a5 = Fn22987(m, l0, d+1524, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1024)) = aG
	if a5 != 0 {
		goto f
	}
	a7 = i(*B(p.Add(a, u(l))))
	if a7&15 != 0 {
		goto x
	}
	ag = 0
	a8 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(ag), base.Ui32(i(10))))
	if a8 == ag {
		goto y
	}
x:
	a9 = Fn9547(m, l, 0)
	a = m.M
y:
	T = Fn12268(m, l0, l2, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	bb = Fn9550(m, l)
	a = m.M
	*I(p.Add(a, u(l3))) = T
	bi = Fn25468(m, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	g = T
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6268, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	V = *I(p.Add(a, v(u(F))+4))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	W = (bl + 31) & -8
	if u(bk-V) < u(W) {
		goto z
	}
	*I(p.Add(a, v(u(F))+4)) = V + W
	f = V
A:
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
	X = f + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = X
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ah
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))) = b(bo)
	bp = *I(p.Add(a, v(u(g))+32))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*I(p.Add(a, v(u(f))+16)) = bq
	t = *I(p.Add(a, u(g)))
	if t != 0 {
		goto B
	}
	*J(p.Add(a, v(u(f))+4)) = 0
e:
	bK = *J(p.Add(a, v(u(l0))+v(k[2])))
	*J(p.Add(a, v(u(g))+16)) = bK
	ak = *I(p.Add(a, v(u(l0))+v(k[3])))
	o = *I(p.Add(a, v(u(l0))+v(k[4])))
	bt = base.B2i32(o < 0)
	if o < 0 {
		goto C
	}
	w = o
D:
	bu = *I(p.Add(a, v(u(l0))+v(k[5])))
	if -1 < o {
		goto E
	}
	al = bu
F:
	if w != al {
		goto h
	}
	am = 1
	if w < am {
		goto h
	}
	K = Fn52206(m, w<<3, 16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if K == 0 {
		n = am
		goto b
	}
	L = 0
	bw = *I(p.Add(a, v(u(l0))+v(k[3])))
	z = *I(p.Add(a, v(u(l0))+v(k[4])))
	bx = base.B2i32(z < L)
	if z < L {
		goto G
	}
	A = z
H:
	if A == 0 {
		goto I
	}
	an = A
	N = L
J:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[6]))), 0, 4)))
	if z < L {
		goto K
	}
	ao = l0 + 6256
L:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ao+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+N)), 0, 4))) = bz
	ap = an + -1
	if ap != 0 {
		an = ap
		N = N + 4
		goto J
	}
I:
	if -1 < z {
		goto M
	}
	bA = *I(p.Add(a, v(u(l0))+v(k[6])))
	Fn9058(m, bA)
	a = m.M
M:
	*I(p.Add(a, v(u(l0))+v(k[5]))) = w << 1
	*I(p.Add(a, v(u(l0))+v(k[6]))) = K
	*I(p.Add(a, v(u(l0))+v(k[4]))) = -1
	as = K + A<<2
	at = A
N:
	*I(p.Add(a, v(u(l0))+v(k[3]))) = at + 1
	au = as
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = f
	n = 0
b:
	m.G0 = d + 1536
	return n
a:
	return 0
d:
	n = 1
	goto b
f:
	bg = Fn25468(m, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
l:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	if av == bG {
		n = q
		goto b
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6368, 1))))
	if bf != 1 {
		g = x
		goto g
	}
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6376, 8)))
	if bH <= av {
		n = q
		goto b
	}
	g = x
	goto g
c:
	bc = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bd = Fn25468(m, C)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
m:
	ad = O
	goto n
o:
	af = 1
	goto p
q:
	aR = Fn52150(m, D, 8)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		y = aR
		goto r
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = Fn52150(m, E, 8)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		s = aZ
		goto u
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = y
	a3 = *I(p.Add(a, v(u(d))+1528))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = s
	*I(p.Add(a, v(u(d))+1528)) = s
	a4 = *I(p.Add(a, v(u(d))+1532))
	*I(p.Add(a, v(u(d))+1532)) = a4 + 1
	goto w
z:
	bm = Fn52150(m, F, W)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = bm
	goto A
B:
	Y = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(f))+8)) = Y
	if ah != 4 {
		goto P
	}
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = bI
	br = *I(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4))) = br
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 8))) = bJ
	ai = f + 44
	G = 0
Q:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(t+20+G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+G)), 0, 4))) = bs
	aj = G + 4
	if aj != 36 {
		G = aj
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = ai
	goto e
P:
	if Y == 0 {
		goto e
	}
	base.MemoryCopy(m, X, t, Y)
	goto e
h:
	bB = *I(p.Add(a, v(u(l0))+v(k[6])))
	if o < 0 {
		goto R
	}
	aq = l0 + 6256
S:
	ar = aq + w<<2
	if o < 0 {
		as = ar
		at = ak
		goto N
	}
	*I(p.Add(a, v(u(l0))+v(k[4]))) = o + 1
	au = ar
	goto O
C:
	w = ak
	goto D
E:
	al = 2
	goto F
G:
	A = bw
	goto H
K:
	ao = by
	goto L
R:
	aq = bB
	goto S
}
func Fn12405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var d, ad, c, e, r, ae, af, l, ag, s, ah, ai, n, aj, t, ak i
	var al, o, am, w, an, ao, ap, x, aq, ar, y, as, z, at, au, av i
	var A, aw, ax, ay, C, az, aA, D, aB, E, aC, aD, aE, aF, F, G i
	var aG, aH, aI, aJ, g, h, aK, aL, aM, aN, aO, aP, aQ, aR, H, aS i
	var aT, aU, aV, aW, aX, aY, K, L, aZ, a0, a1, a2, q, a3, a4, N i
	var a5, a6, O, a7, a8, P, a9, ba, bb, Q, bc, bd, R, be, bf, S i
	var bg, bh, T, bi, bj, U, bk, bl, V, bm, bn, W, bo, bp, X, bq i
	var br, Y, bs, bt, Z, bu, bv, aa, bw, bx, ab, by i
	var f, bz, bA, bB, bC, bD, bE, ac j
	_, _, _, _ = aL, aN, aP, aR
	d = 0
	f = 0
	ad = m.G0
	c = ad - 144
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(d)
	*I(p.Add(a, v(u(c))+136)) = d
	e = 15060140
	*I(p.Add(a, v(u(c))+132)) = e
	*J(p.Add(a, v(u(c))+124)) = f
	*B(p.Add(a, v(u(c))+120)) = b(d)
	*I(p.Add(a, v(u(c))+116)) = d
	*I(p.Add(a, v(u(c))+112)) = e
	*J(p.Add(a, v(u(c))+104)) = f
	*B(p.Add(a, v(u(c))+100)) = b(d)
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+92)) = e
	*J(p.Add(a, v(u(c))+84)) = f
	*B(p.Add(a, v(u(c))+80)) = b(d)
	*I(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(c))+72)) = e
	*J(p.Add(a, v(u(c))+64)) = f
	*B(p.Add(a, v(u(c))+60)) = b(d)
	*I(p.Add(a, v(u(c))+56)) = d
	*I(p.Add(a, v(u(c))+52)) = e
	*J(p.Add(a, v(u(c))+44)) = f
	*B(p.Add(a, v(u(c))+40)) = b(d)
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = e
	*J(p.Add(a, v(u(c))+24)) = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 144, 4)))
	l = m.T0[af].(func(*base.Module, i, i) i)(m, r, c+124)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 144, 4)))
	n = m.T0[ai].(func(*base.Module, i, i) i)(m, s, c+104)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 144, 4)))
	o = m.T0[al].(func(*base.Module, i, i) i)(m, t, c+84)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 132, 4)))
	bz = m.T0[ao].(func(*base.Module, i) j)(m, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 144, 4)))
	y = m.T0[ar].(func(*base.Module, i, i) i)(m, x, c+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 132, 4)))
	bA = m.T0[au].(func(*base.Module, i) j)(m, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = bA
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 132, 4)))
	bB = m.T0[ax].(func(*base.Module, i) j)(m, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = bB
	if l2 != 6 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 144, 4)))
	D = m.T0[aA].(func(*base.Module, i, i) i)(m, C, c+44)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if l1 != 10 {
		g = 0
		h = D
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, E, c+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = aE
	h = D
b:
	if l == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	if o == 0 {
		goto c
	}
	if bz == 0 {
		goto e
	}
c:
	aK = 1
	*B(p.Add(a, u(l3))) = b(aK)
f:
	ac = 0
g:
	bn = i(*B(p.Add(a, v(u(c))+40)))
	if bn != 1 {
		goto h
	}
	W = 0
	*I(p.Add(a, v(u(c))+36)) = W
	*B(p.Add(a, v(u(c))+40)) = b(W)
	bo = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bo)
	a = m.M
h:
	bp = i(*B(p.Add(a, v(u(c))+60)))
	if bp != 1 {
		goto i
	}
	X = 0
	*I(p.Add(a, v(u(c))+56)) = X
	*B(p.Add(a, v(u(c))+60)) = b(X)
	bq = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bq)
	a = m.M
i:
	br = i(*B(p.Add(a, v(u(c))+80)))
	if br != 1 {
		goto j
	}
	Y = 0
	*I(p.Add(a, v(u(c))+76)) = Y
	*B(p.Add(a, v(u(c))+80)) = b(Y)
	bs = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bs)
	a = m.M
j:
	bt = i(*B(p.Add(a, v(u(c))+100)))
	if bt != 1 {
		goto k
	}
	Z = 0
	*I(p.Add(a, v(u(c))+96)) = Z
	*B(p.Add(a, v(u(c))+100)) = b(Z)
	bu = *I(p.Add(a, v(u(c))+84))
	Fn9058(m, bu)
	a = m.M
k:
	bv = i(*B(p.Add(a, v(u(c))+120)))
	if bv != 1 {
		goto l
	}
	aa = 0
	*I(p.Add(a, v(u(c))+116)) = aa
	*B(p.Add(a, v(u(c))+120)) = b(aa)
	bw = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bw)
	a = m.M
l:
	bx = i(*B(p.Add(a, v(u(c))+140)))
	if bx != 1 {
		goto m
	}
	ab = 0
	*I(p.Add(a, v(u(c))+136)) = ab
	*B(p.Add(a, v(u(c))+140)) = b(ab)
	by = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, by)
	a = m.M
m:
	m.G0 = c + 144
	return ac
a:
	ba = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if bb != 1 {
		goto n
	}
	Q = 0
	*I(p.Add(a, v(u(c))+36)) = Q
	*B(p.Add(a, v(u(c))+40)) = b(Q)
	bc = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bc)
	a = m.M
n:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if bd != 1 {
		goto o
	}
	R = 0
	*I(p.Add(a, v(u(c))+56)) = R
	*B(p.Add(a, v(u(c))+60)) = b(R)
	be = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, be)
	a = m.M
o:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if bf != 1 {
		goto p
	}
	S = 0
	*I(p.Add(a, v(u(c))+76)) = S
	*B(p.Add(a, v(u(c))+80)) = b(S)
	bg = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bg)
	a = m.M
p:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if bh != 1 {
		goto q
	}
	T = 0
	*I(p.Add(a, v(u(c))+96)) = T
	*B(p.Add(a, v(u(c))+100)) = b(T)
	bi = *I(p.Add(a, v(u(c))+84))
	Fn9058(m, bi)
	a = m.M
q:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if bj != 1 {
		goto r
	}
	U = 0
	*I(p.Add(a, v(u(c))+116)) = U
	*B(p.Add(a, v(u(c))+120)) = b(U)
	bk = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bk)
	a = m.M
r:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))))
	if bl != 1 {
		goto s
	}
	V = 0
	*I(p.Add(a, v(u(c))+136)) = V
	*B(p.Add(a, v(u(c))+140)) = b(V)
	bm = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, bm)
	a = m.M
s:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	return 0
d:
	F = 0
	if l1 != 9 {
		g = 0
		h = F
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 144, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i) i)(m, G, c+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
	h = F
	goto b
t:
	aY = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aY+384)), 0, 4)))
	L = *I(p.Add(a, v(u(l0))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 132, 4)))
	bC = m.T0[a0].(func(*base.Module, i) j)(m, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1024, 4)))
	q = 0
	if g == q {
		N = q
		goto u
	}
	a3 = Fn11009(m, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	N = a3
u:
	if y == 0 {
		O = q
		goto v
	}
	a5 = Fn11009(m, y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	O = a5
v:
	if h != 0 {
		goto w
	}
	P = 0
x:
	bD = Fn11677(m, a2+1184, K, l, n, o, N, bC, O, P, c+16, c+8, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ac = bD
	goto g
e:
	aL = Fn11009(m, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn11009(m, n)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn11009(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aS = *I(p.Add(a, k[7]))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 32, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i) i)(m, H, aS, aT)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto t
	}
	goto f
w:
	a7 = Fn11009(m, h)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	P = a7
	goto x
}
func Fn17003(m *base.Module, l0 int32) {
	a := m.M
	var ae, c, e, af, C, D, ag, ah, q, ai, E, aj, ak, al, am, F i
	var an, G, H, ao, ap, r, aq, ar, as, at, K, au, av, L, aw, s i
	var ax, ay, N, az, O, g, aA, aB, t, aC, P, aD, aE, aF, w, Q i
	var aG, aH, aI, aJ, aK, aL, R, aM, l, aN, x, aO, aP, aQ, S, T i
	var V, W, X, aR, aS, y, Y, d, h, f, aT, Z, aU, aV, aW, aa i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, z, ba, bb i
	var bc, bd, be, bf, bg, k, bh, ab, ac, bi, bj, A, bk, bl, bm, n i
	var bn, bo, bp, bq, ad, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, o, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV j
	_ = bG
	ae = m.G0
	c = ae - 64
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	af = m.G1
	C = af + 384
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 664, 4)))
	q = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(E)
	*I(p.Add(a, v(u(c))+56)) = E
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 84, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al == 0 {
		goto j
	}
	F = 0
	*I(p.Add(a, v(u(c))+16)) = q
	Fn52178(m, 3037, F, c+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	G = 0
	d = G
	h = G
	f = F
d:
	aT = i(*B(p.Add(a, v(u(c))+60)))
	if aT != 1 {
		goto k
	}
	Z = 0
	*I(p.Add(a, v(u(c))+56)) = Z
	*B(p.Add(a, v(u(c))+60)) = b(Z)
	aU = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aU)
	a = m.M
k:
	switch h + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	if d == 0 {
		goto o
	}
e:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	m.T0[bC].(func(*base.Module, i))(m, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
o:
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 780, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto g
	}
	Fn17004(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	m.G0 = c + 64
	return
a:
	return
f:
	Y = 0
	d = Y
	h = y
	f = Y
	goto d
p:
	l = *I(p.Add(a, v(u(c))+32))
	if aD != 0 {
		goto q
	}
	aN = *I(p.Add(a, v(u(c))+36))
	V = l
	W = 2
	X = aN
r:
	aR = Fn46843(m, g)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn9018(m, aR, 48)
	a = m.M
	d = V
	h = W
	f = X
	goto d
c:
	aK = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if aL != 1 {
		goto s
	}
	R = 0
	*I(p.Add(a, v(u(c))+56)) = R
	*B(p.Add(a, v(u(c))+60)) = b(R)
	aM = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aM)
	a = m.M
s:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if H == 0 {
		goto t
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ao&ap != 0 {
		y = 1
		goto f
	}
h:
	K = c + 44
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 76, 4)))
	L = m.T0[av].(func(*base.Module, i, i, i) i)(m, e, K, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	s = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8964, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 72, 4)))
	if ay == 3 {
		d = s
		h = s
		f = s
		goto d
	}
	if L != 0 {
		goto u
	}
	N = 0
	*I(p.Add(a, u(c))) = q
	Fn52178(m, 3037, N, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	O = 0
	d = O
	h = O
	f = N
	goto d
t:
	r = 1
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aq != r {
		goto v
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if ar == 0 {
		goto h
	}
	y = r
	goto f
v:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1690, 1))))
	if at != 0 {
		y = r
		goto f
	}
	goto h
u:
	g = Fn9012(m, 48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = *I(p.Add(a, u(C)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	base.MemoryFill(m, g+4, i(0), i(40))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = aC
	*I(p.Add(a, v(u(t))+184)) = g
	*I(p.Add(a, v(u(c))+40)) = g
	P = 0
	*I(p.Add(a, v(u(c))+36)) = P
	*I(p.Add(a, v(u(c))+32)) = P
	aD = Fn36553(m, D, q, L, c+36, c+32, 0)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto p
	}
	aF = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Q = 0
	*I(p.Add(a, v(u(c))+32)) = Q
	if w == Q {
		goto w
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	m.T0[aH].(func(*base.Module, i))(m, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	Fn17000(m, c+40, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto c
q:
	x = 0
	*I(p.Add(a, v(u(c))+32)) = x
	if l == x {
		S = x
		goto x
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	m.T0[aP].(func(*base.Module, i))(m, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = 0
x:
	T = 0
	V = T
	W = T
	X = S
	goto r
i:
	bN = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if o == 0 {
		goto y
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	m.T0[bP].(func(*base.Module, i))(m, o)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
y:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
b:
	bJ = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto z
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	m.T0[bL].(func(*base.Module, i))(m, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
z:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	o = 0
	goto i
l:
	by = *I(p.Add(a, u(l0)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 776, 4)))
	m.T0[bz].(func(*base.Module, i))(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto A
	}
	goto n
m:
	if f == 0 {
		goto B
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+-48)), 0, 4)))
	aa = f + aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	bT = m.T0[aY].(func(*base.Module, i) j)(m, aa)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if a0 != 0 {
		goto C
	}
	a1 = 1
	*B(p.Add(a, v(u(l0))+216)) = b(a1)
C:
	*U(p.Add(a, v(u(l0))+212)) = u(bT)
B:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	switch a4 + -4 {
	case 0, 1, 2:
	case 3:
		goto D
	default:
		goto e
	}
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	k = Fn9012(m, 20)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = ab
	*J(p.Add(a, v(u(k))+4)) = 0
	if bf != 0 {
		goto E
	}
	ac = 10842616
F:
	*I(p.Add(a, u(k))) = ac
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = bj
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	*I(p.Add(a, v(u(l0))+220)) = k
	if A == bi {
		goto G
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	m.T0[bl].(func(*base.Module, i))(m, A)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
G:
	n = ab
H:
	bn = *I(p.Add(a, u(d)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 44, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if u(bp) <= u(n) {
		goto e
	}
	ad = *I(p.Add(a, v(u(l0))+220))
	br = *I(p.Add(a, u(d)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 64, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i) i)(m, d, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 28, 4)))
	m.T0[bw].(func(*base.Module, i, i))(m, ad, bt)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	n = n + 1
	goto H
D:
	a6 = *I(p.Add(a, u(d)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	*I(p.Add(a, v(u(l0))+220)) = a8
	if z == 0 {
		goto e
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	m.T0[bb].(func(*base.Module, i))(m, z)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
E:
	ac = 10842696
	goto F
A:
	o = d
	goto i
g:
	goto a
	goto a
}
func Fn17411(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, Q, c, w, h, R, S, T, U, V, x, W, X, y, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, l, ai, aj, ak, al, am, an, ao i
	var e, ap, z, aq, ar, as, at, au, av, aw, k, ax, ay, az, aA, aB i
	var f, A, aC, C, aD, aE, aF, aG, aH, aI, n, aJ, aK, aL, aM, aN i
	var o, aO, aP, aQ, aR, aS, D, aT, aU, aV, E, aW, aX, F, aY, aZ i
	var a0, G, a1, a2, a3, a4, a5, q, a6, a7, a8, a9, ba, r, bb, bc i
	var bd, be, H, bf, bg, K, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, g, bv, bw, s, bx, by, bz, bA, bB, t, bC, bD i
	var bE, bF, L, bG, bH, N, bI i
	var O, bJ, bK, bL, bM, P j
	_ = bj
	d = 0
	O = 0
	Q = m.G0
	c = Q - 144
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(d)
	*I(p.Add(a, v(u(c))+136)) = d
	w = 15060140
	*I(p.Add(a, v(u(c))+132)) = w
	*J(p.Add(a, v(u(c))+124)) = O
	*B(p.Add(a, v(u(c))+120)) = b(d)
	*I(p.Add(a, v(u(c))+116)) = d
	*I(p.Add(a, v(u(c))+112)) = w
	*J(p.Add(a, v(u(c))+104)) = O
	h = 1
	*B(p.Add(a, v(u(c))+96)) = b(h)
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+72)) = d
	*B(p.Add(a, v(u(c))+64)) = b(h)
	*B(p.Add(a, v(u(c))+44)) = b(h)
	*I(p.Add(a, v(u(c))+40)) = d
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 664, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	W = Fn17338(m, R, x, U, c+124, c+104, c+72, x, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto m
	}
	y = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 106, 1))))
	if Z != 1 {
		goto n
	}
m:
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
k:
	g = 0
c:
	bv = i(*B(p.Add(a, v(u(c))+64)))
	if bv != 1 {
		goto e
	}
	bw = i(*B(p.Add(a, v(u(c))+44)))
	if bw&1 != 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(c))+40))
	if s == 0 {
		goto e
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	m.T0[by].(func(*base.Module, i))(m, s)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
e:
	bA = i(*B(p.Add(a, v(u(c))+96)))
	if bA != 1 {
		goto f
	}
	bB = i(*B(p.Add(a, v(u(c))+76)))
	if bB&1 != 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(c))+72))
	if t == 0 {
		goto f
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	m.T0[bD].(func(*base.Module, i))(m, t)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
f:
	bF = i(*B(p.Add(a, v(u(c))+120)))
	if bF != 1 {
		goto o
	}
	L = 0
	*I(p.Add(a, v(u(c))+116)) = L
	*B(p.Add(a, v(u(c))+120)) = b(L)
	bG = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bG)
	a = m.M
o:
	bH = i(*B(p.Add(a, v(u(c))+140)))
	if bH != 1 {
		goto p
	}
	N = 0
	*I(p.Add(a, v(u(c))+136)) = N
	*B(p.Add(a, v(u(c))+140)) = b(N)
	bI = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, bI)
	a = m.M
p:
	P = base.I64_extend_i32_u(g)
q:
	m.G0 = c + 144
	return P
a:
	a3 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if a4 != 1 {
		goto g
	}
	a5 = i(*B(p.Add(a, v(u(c))+44)))
	if a5&1 != 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(c))+40))
	if q == 0 {
		goto g
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	m.T0[a7].(func(*base.Module, i))(m, q)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
g:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if a9 != 1 {
		goto h
	}
	ba = i(*B(p.Add(a, v(u(c))+76)))
	if ba&1 != 0 {
		goto h
	}
	r = *I(p.Add(a, v(u(c))+72))
	if r == 0 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	m.T0[bc].(func(*base.Module, i))(m, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
h:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if be != 1 {
		goto r
	}
	H = 0
	*I(p.Add(a, v(u(c))+116)) = H
	*B(p.Add(a, v(u(c))+120)) = b(H)
	bf = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bf)
	a = m.M
r:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))))
	if bg != 1 {
		goto s
	}
	K = 0
	*I(p.Add(a, v(u(c))+136)) = K
	*B(p.Add(a, v(u(c))+140)) = b(K)
	bh = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, bh)
	a = m.M
	*J(p.Add(a, v(u(c))+124)) = 0
s:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	bi = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	if bi == 0 {
		goto t
	}
	m.ExcPending = 1
b:
	return 0
d:
	ax = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ax)
	ay = Fn28892(m, c+40)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 7 {
		goto u
	}
	aA = Fn28912(m, c+72, c+40, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = base.B2i32(aA == 0)
	goto c
n:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 664, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn17311(m, y, 1, c+124, ad, c+40)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto v
	}
	ah = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if ai != 1 {
		goto w
	}
v:
	aj = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
	goto k
w:
	ak = *I(p.Add(a, u(l)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 116, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 17 {
		k = 0
		goto d
	}
	ao = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if ap != 245 {
		k = 0
		goto d
	}
	z = 1
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 1))))
	if aq != 0 {
		k = z
		goto d
	}
	Fn13423(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(e)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 160, 4)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, e, c+40)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		k = z
		goto d
	}
	aw = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aw)
	goto k
u:
	if k != 0 {
		goto x
	}
	f = 0
y:
	A = Fn28893(m, c+40)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = base.B2i32(u(f) < u(A))
	if u(A) <= u(f) {
		g = C
		goto c
	}
	Fn28896(m, c+8, c+40, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn28912(m, c+72, c+8, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto z
	}
	aM = i(*B(p.Add(a, v(u(c))+32)))
	if aM != 1 {
		goto i
	}
	aN = i(*B(p.Add(a, v(u(c))+12)))
	if aN&1 != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(c))+8))
	if o == 0 {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	m.T0[aP].(func(*base.Module, i))(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
i:
	if aE == 0 {
		g = C
		goto c
	}
	f = f + 1
	goto y
x:
	aR = i(*B(p.Add(a, v(u(c))+64)))
	if aR != 1 {
		goto A
	}
	aS = *I(p.Add(a, v(u(c))+40))
	E = aS
B:
	aW = i(*B(p.Add(a, v(u(c))+96)))
	if aW != 1 {
		goto C
	}
	aX = *I(p.Add(a, v(u(c))+72))
	G = aX
D:
	a1 = Fn28877(m, E, G)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = a1
	goto c
z:
	aG = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if aH != 1 {
		goto j
	}
	aI = i(*B(p.Add(a, v(u(c))+12)))
	if aI&1 != 0 {
		goto j
	}
	n = *I(p.Add(a, v(u(c))+8))
	if n == 0 {
		goto j
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	m.T0[aK].(func(*base.Module, i))(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
j:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
A:
	D = Fn28850(m, c+40)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 1
	*B(p.Add(a, v(u(c))+64)) = b(aU)
	*I(p.Add(a, v(u(c))+40)) = D
	aV = 0
	*B(p.Add(a, v(u(c))+44)) = b(aV)
	E = D
	goto B
C:
	F = Fn28850(m, c+72)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 1
	*B(p.Add(a, v(u(c))+96)) = b(aZ)
	*I(p.Add(a, v(u(c))+72)) = F
	a0 = 0
	*B(p.Add(a, v(u(c))+76)) = b(a0)
	G = F
	goto D
t:
	m.G0 = c
	bj = Fn9042(m, i(bL))
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 664, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto l
	}
	Fn25232(m, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto l
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bt)
	Fn9043(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	P = 0
	goto q
l:
	bq = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		{
			m.ExcTag = u(bq)
			m.ExcVals[0] = v(bM)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, d, ab, aQ, y, o, ac, aR, aS, ad, G, K, L, N, aT, aU i
	var aV, aW, aX, aY, aZ, a0, c, a1, a2, a3, w, a4, O, ae, af, ag i
	var D, ah, g, ai, aj, e, l, a5, ak, q, a6, a7, a8, r, al, am i
	var a9, E, z, an, ao, ap, ba, bb, bc, bd, aq, A, ar, as, be, bf i
	var at, au, P, bg, Q, R, bh, bi, S, av, aw, ax, bj, T, ay, bk i
	var bl, bm, s, az, U, V, F, aA, aB, aC, aD, aE, x, aF, C, aG i
	var W, aH, aI, aJ, X, aK, aL, aM, aN, bn, Y, aO, Z i
	var bo, t, f, bp, n, aa j
	aP = m.G0
	d = aP - 64
	m.G0 = d
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if ab != 0 {
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	P = aQ
f:
	if P == 0 {
		goto b
	}
	bg = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, v(u(l0))+4))
	R = (P<<2 + 11) & -8
	if u(bg-Q) < u(R) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+4)) = Q + R
	S = Q
h:
	*I(p.Add(a, v(u(l0))+48)) = S
	if S != 0 {
		goto b
	}
	av = *I(p.Add(a, u(l0)))
	if av == 0 {
		goto i
	}
	aw = 0
	*I(p.Add(a, u(l0))) = aw
	*I(p.Add(a, v(u(l0))+24)) = aw
	ax = 18399584
	*I(p.Add(a, v(u(l0))+8)) = ax
	*I(p.Add(a, v(u(l0))+4)) = ax
	bj = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+12)) = bj
	T = av
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, T)
	a = m.M
	if ay != 0 {
		T = ay
		goto j
	}
i:
	*J(p.Add(a, v(u(l0))+48)) = 0
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+40)) = 0
	Z = 1
c:
	m.G0 = d + 64
	return Z
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aL == 0 {
		goto l
	}
	aM = 0
	*I(p.Add(a, u(l0))) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = aM
	aN = 18399584
	*I(p.Add(a, v(u(l0))+8)) = aN
	*I(p.Add(a, v(u(l0))+4)) = aN
	bn = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+12)) = bn
	Y = aL
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	if aO != 0 {
		Y = aO
		goto m
	}
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 0
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+40)) = 0
	Z = 1
	goto c
e:
	bo = *J(p.Add(a, base.MemoryEA(m, 0, 10281184, 8)))
	y = ab
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 220, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 480, 4)))
	aR = *I(p.Add(a, v(u(o))+20))
	aS = Fn9478(m, aR)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 484, 4)))
	G = 1
	K = ad + G
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = 0
	L = aS + G
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 1200
	N = ac + G
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = d + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = d + 52
	*I(p.Add(a, u(d))) = d + 48
	*I(p.Add(a, v(u(d))+8)) = d + 60
	aT = Fn52154(m, l0, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto k
	}
	if N == 0 {
		goto o
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	aW = *I(p.Add(a, v(u(o))+12))
	base.MemoryCopy(m, aV, aW, N)
o:
	if K == 0 {
		goto p
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	aY = *I(p.Add(a, v(u(o))+16))
	base.MemoryCopy(m, aX, aY, K)
p:
	if L == 0 {
		goto q
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	a0 = *I(p.Add(a, v(u(o))+20))
	base.MemoryCopy(m, aZ, a0, L)
q:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	*I(p.Add(a, v(u(c))+16)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	*I(p.Add(a, v(u(c))+12)) = a3
	t = 0
	*J(p.Add(a, v(u(c))+4)) = t
	w = 0
	*I(p.Add(a, u(c))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = t
	*B(p.Add(a, v(u(c))+76)) = b(w)
	*I(p.Add(a, v(u(c))+72)) = w
	*J(p.Add(a, v(u(c))+64)) = t
	*B(p.Add(a, v(u(c))+60)) = b(w)
	*I(p.Add(a, v(u(c))+56)) = w
	*J(p.Add(a, v(u(c))+48)) = 1
	a4 = *I(p.Add(a, v(u(o))+100))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 1716, 4)))
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(w)
	*J(p.Add(a, v(u(c))+80)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = y
	base.MemoryFill(m, c+104, i(0), i(61))
	base.MemoryFill(m, c+168, i(0), i(84))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 8))) = f
	*J(p.Add(a, v(u(c))+324)) = bo
	ae = c + 340
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = f
	af = c + 348
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = f
	ag = c + 356
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8))) = f
	D = 1
	*I(p.Add(a, v(u(c))+364)) = D
	ah = c + 376
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = g
	ai = c + 380
	*I(p.Add(a, v(u(c))+384)) = ai
	aj = 14814388
	*I(p.Add(a, v(u(c))+380)) = aj
	e = c + 252
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 2))) = h(g)
	*J(p.Add(a, u(e))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4))) = g
	*B(p.Add(a, v(u(e))+40)) = b(D)
	*B(p.Add(a, v(u(e))+30)) = b(D)
	*I(p.Add(a, v(u(e))+60)) = g
	*I(p.Add(a, v(u(e))+52)) = g
	*I(p.Add(a, v(u(e))+44)) = g
	*J(p.Add(a, v(u(e))+32)) = f
	*B(p.Add(a, v(u(e))+64)) = b(g)
	*B(p.Add(a, v(u(e))+56)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+260)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+268)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+275)), 0, 4))) = g
	bp = *J(p.Add(a, k[8]))
	*J(p.Add(a, v(u(e))+72)) = bp
	*J(p.Add(a, u(ae))) = f
	*J(p.Add(a, u(af))) = f
	*J(p.Add(a, u(ag))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 8))) = f
	*I(p.Add(a, v(u(e))+112)) = D
	*I(p.Add(a, u(ah))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4))) = g
	*I(p.Add(a, v(u(e))+128)) = aj
	*I(p.Add(a, v(u(e))+132)) = ai
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 1))) = b(g)
	base.MemoryFill(m, c+400, i(0), i(36))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+448)), 0, 8))) = n
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4))) = l
	*B(p.Add(a, v(u(c))+464)) = b(l)
	*I(p.Add(a, v(u(c))+460)) = l
	*I(p.Add(a, v(u(c))+436)) = O
	*J(p.Add(a, v(u(c))+440)) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c+456)), 0, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = l
	*I(p.Add(a, v(u(c))+484)) = ad
	*I(p.Add(a, v(u(c))+480)) = ac
	*I(p.Add(a, v(u(c))+476)) = l
	*H(p.Add(a, v(u(c))+472)) = h(l)
	*J(p.Add(a, v(u(c))+488)) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c+496)), 0, 1))) = b(l)
	*J(p.Add(a, v(u(c))+504)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+525)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+452)) = -2147483648
	*I(p.Add(a, base.MemoryEA(m, v(u(c+539)), 0, 4))) = l
	*I(p.Add(a, v(u(c))+536)) = l
	*J(p.Add(a, v(u(c))+544)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 1))) = b(l)
	base.MemoryFill(m, c+572, i(0), i(38))
	a5 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 2))) = h(a5)
	*I(p.Add(a, v(u(c))+616)) = c + 612
	*I(p.Add(a, v(u(c))+612)) = 14814388
	base.MemoryFill(m, c+628, i(0), i(413))
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 8))) = aa
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1072, 4))) = ak
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1052)), 0, 1))) = b(ak)
	*J(p.Add(a, v(u(c))+1056)) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1063)), 0, 8))) = aa
	base.MemoryFill(m, c+1080, i(0), i(116))
	q = c + 648
	a6 = 4
	a7 = *I(p.Add(a, v(u(c))+12))
	a8 = *I(p.Add(a, v(u(c))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))) = b(a6)
	r = 0
r:
	al = q + r
	if r == 192 {
		goto s
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(al+7)), 0, 1))) = b(am)
	if am != 0 {
		r = r + 1
		goto r
	}
t:
	*H(p.Add(a, v(u(q))+2)) = h(r)
	E = 0
	z = r + 8
u:
	an = q + z
	if E == 192 {
		goto v
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(ao)
	ap = 1
	if ao != 0 {
		E = E + ap
		z = z + ap
		goto u
	}
w:
	bb = z + -5
	*H(p.Add(a, u(q))) = h(bb)
	bc = i(*H(p.Add(a, v(u(q))+2)))
	bd = z - bc + -8
	*H(p.Add(a, v(u(q))+4)) = h(bd)
	*I(p.Add(a, v(u(c))+644)) = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	A = *I(p.Add(a, v(u(d))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = A
	*I(p.Add(a, v(u(c))+632)) = 1
	if O == 10 {
		goto x
	}
	ar = 4
y:
	if 5 < O {
		goto z
	}
	as = 3
A:
	*I(p.Add(a, v(u(c))+628)) = as
	*I(p.Add(a, v(u(c))+1048)) = 2897
	*I(p.Add(a, v(u(c))+1044)) = 340430
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = aq
	be = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 644, 4))) = be
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 224, 4))) = A
	*I(p.Add(a, v(u(l0))+44)) = A + 4
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	at = bf + 1
	*I(p.Add(a, v(u(l0))+52)) = at
	au = *I(p.Add(a, v(u(y))+8))
	if au != 0 {
		y = au
		goto n
	}
	P = at
	goto f
a:
	return 0
s:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al+7)), 0, 1))) = b(a9)
	goto t
v:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(ba)
	goto w
x:
	ar = 5
	goto y
z:
	as = ar
	goto A
b:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1880, 4)))
	if bk == 0 {
		goto B
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	Fn22891(m, bl, l1, 512)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
B:
	s = l1 + 860
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = az
	U = *I(p.Add(a, v(u(s))+16))
	V = *I(p.Add(a, v(u(s))+8))
	*I(p.Add(a, v(u(s))+16)) = V
	*I(p.Add(a, v(u(s))+8)) = U
	F = l1 + 876
	if V == az {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = F
C:
	if U == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = l1 + 868
D:
	aA = 0
	aB = 1
E:
	aC = s + aA<<3
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4))) = aD
	aE = *I(p.Add(a, u(aC)))
	if aE == aD {
		goto F
	}
	x = aE
G:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	C = *I(p.Add(a, v(u(x))+4))
	if C == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = aF
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = C
	aG = x + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = W
	if W == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = aG
I:
	*I(p.Add(a, v(u(x))+8)) = F
	*I(p.Add(a, u(F))) = x
	if C != 0 {
		x = C
		goto G
	}
F:
	aH = 1
	if aB&aH != 0 {
		aA = aH
		aB = 0
		goto E
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if aI == 0 {
		goto d
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	if aJ == 0 {
		goto d
	}
	X = aJ
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = 2
	aK = *I(p.Add(a, u(X)))
	if aK != 0 {
		X = aK
		goto J
	}
d:
	*I(p.Add(a, v(u(l1))+64)) = 1
	Z = 0
	goto c
g:
	bh = Fn52150(m, l0, R)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	S = bh
	goto h
}
func Fn24132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, f, q, r, d, s, t, w, e, x, y, c, z, A, C i
	var g, h, D, E, F, G, j, H, J, K, L, N, O, P, Q, l i
	var R, S, T, V, W, n, X, Y, Z, aa, ab i
	_, _, _, _, _ = r, t, A, Z, ab
	b = l0 + 3128
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	f = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if q == f {
		goto d
	}
c:
	r = Fn9547(m, b, 0)
	a = m.M
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5868, 4)))
	if d == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[9]))) = 0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6296, 4)))
	if e == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if x != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = 1053
b:
	ab = Fn9550(m, b)
	a = m.M
	return
a:
	return
f:
	y = 1053
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4))), u(y))
	c = *I(p.Add(a, v(u(l0))+v(k[10])))
	if c == 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(l0))+v(k[11]))) = g
	*I(p.Add(a, v(u(l0))+v(k[10]))) = g
g:
	h = *I(p.Add(a, v(u(l0))+v(k[12])))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 1 {
		goto h
	}
	j = *I(p.Add(a, v(u(l0))+v(k[12])))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
h:
	N = Fn24124(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 5216, 4)))
	if Q == c {
		goto b
	}
	l = Fn24124(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 84, 4)))
	V = m.T0[T].(func(*base.Module, i) i)(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+v(k[12])))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 104, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, n, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, bH, c, bI, D, bJ, aJ, ae, af, aK, ag, ah, aL, aM, ai, aj i
	var aN, z, r, P, aO, ak, aP, aQ, aR, aS, al, Q, aT, E, am, R i
	var an, aU, aV, ao, aW, T, s, G, bK, aX, ap, aq, aY, ar, as, aZ i
	var a0, at, au, a1, A, t, V, a2, av, a3, a4, a5, a6, aw, W, a7 i
	var H, ax, X, ay, a8, a9, az, ba, Y, aA, bb, bL, bc, bM, bN, bO i
	var bd, aB, aC, w, bP, be, bQ, bR, bS, bT, bU, bV, bW, bX, d, bY i
	var aD, bf, bg, bZ, g, e, b0, b1, b2, Z, b3, bh, b4, bi, b5, b6 i
	var n, h, bj, b7, o, b8, bk, bl, x, K, b9, aE, ca, cb, aa, cc i
	var bm, cd, bn, ce, ab, cf, bo, cg, bp, ch, ci, cj, bq, L, l, ck i
	var br, cl, cm, aF, bs, cn, co, N, bt, bu, bv, cp, cq, bw, bx, cr i
	var cs, ct, C, cu, cv, cw, cx, cy, q, cz, y, ac, by, bz, aG, cA i
	var bA, ad, bB, cB, aH, cC, cD, cE, cF, cG, O, cH, bC, cI, bD i
	var cJ, bE, cK, cL, cM, cN, cO, cP j
	var bF, bG f
	_, _, _, _, _ = bN, b3, cc, cf, cI
	aI = 0
	bH = m.G0
	c = bH - 400
	m.G0 = c
	bI = Fn9478(m, l1)
	a = m.M
	D = c + 16
	if (l1^D)&3 == aI {
		goto t
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	E = D
	am = l1
	R = bJ
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(R)
	if R&255 != 0 {
		goto u
	}
	s = E
k:
	G = s + 1
	if (l2^G)&3 == 0 {
		goto v
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	H = G
	ax = l2
	X = bK
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(X)
	if X&255 != 0 {
		goto w
	}
	aA = H
m:
	bb = 17704344
	bL = i(*B(p.Add(a, base.MemoryEA(m, 17704344, 0, 1))))
	if bL&15 != 0 {
		goto x
	}
	bc = 0
	bM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bb, i(4), 4))), base.Ui32(bc), base.Ui32(i(10))))
	if bM == bc {
		goto y
	}
x:
	bN = Fn9547(m, bb, 0)
	a = m.M
y:
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4)))
	bd = c + 16
	aB = aA - bd
	aC = aB + 1
	w = Fn9782(m, c+4, bd, aC)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	be = Fn25062(m, bO, w)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto z
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bV {
		goto A
	}
	bW = *I(p.Add(a, u(w)))
	bX = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
A:
	if be != 0 {
		goto B
	}
	d = Fn52206(m, aB+58, 16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
	bC = 1
D:
	cI = Fn9550(m, 17704344)
	a = m.M
	m.G0 = c + 400
	return bC
e:
	s = T
	goto k
t:
	if l1&3 == 0 {
		z = D
		r = l1
		goto b
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aJ)
	if aJ != 0 {
		goto E
	}
	s = D
	goto k
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aO = -2139062144
	if (16843008-P|P)&aO != aO {
		E = z
		am = r
		R = P
		goto j
	}
	ak = z
	aP = r
	aQ = P
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = aQ
	aR = 4
	aS = ak + aR
	al = aP + aR
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aT = -2139062144
	if (16843008-Q|Q)&aT == aT {
		ak = aS
		aP = al
		aQ = Q
		goto F
	}
	E = aS
	am = al
	R = Q
	goto j
E:
	ae = c + 17
	af = l1 + 1
	if af&3 == 0 {
		z = ae
		r = af
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(aK)
	if aK == 0 {
		T = ae
		goto e
	}
	ag = c + 18
	ah = l1 + 2
	if ah&3 == 0 {
		z = ag
		r = ah
		goto b
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(aL)
	if aL == 0 {
		T = ag
		goto e
	}
	aM = 3
	ai = c + 19
	aj = l1 + aM
	if aj&aM == 0 {
		z = ai
		r = aj
		goto b
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(aN)
	if aN == 0 {
		T = ai
		goto e
	}
	z = c + 20
	r = l1 + 4
	goto b
u:
	an = am + 1
	aU = E
G:
	aV = 1
	ao = aU + aV
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(aW)
	if aW != 0 {
		an = an + aV
		aU = ao
		goto G
	}
	T = ao
	goto e
f:
	aA = Y
	goto m
v:
	if l2&3 == 0 {
		A = G
		t = l2
		goto c
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aX)
	if aX != 0 {
		goto H
	}
	aA = G
	goto m
c:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a2 = -2139062144
	if (16843008-V|V)&a2 != a2 {
		H = A
		ax = t
		X = V
		goto l
	}
	av = A
	a3 = t
	a4 = V
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = a4
	a5 = 4
	a6 = av + a5
	aw = a3 + a5
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	a7 = -2139062144
	if (16843008-W|W)&a7 == a7 {
		av = a6
		a3 = aw
		a4 = W
		goto I
	}
	H = a6
	ax = aw
	X = W
	goto l
H:
	ap = s + 2
	aq = l2 + 1
	if aq&3 == 0 {
		A = ap
		t = aq
		goto c
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(aY)
	if aY == 0 {
		Y = ap
		goto f
	}
	bD = 3
	ar = s + bD
	as = l2 + 2
	if as&bD == 0 {
		A = ar
		t = as
		goto c
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(aZ)
	if aZ == 0 {
		Y = ar
		goto f
	}
	a0 = 3
	at = s + 4
	au = l2 + a0
	if au&a0 == 0 {
		A = at
		t = au
		goto c
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(a1)
	if a1 == 0 {
		Y = at
		goto f
	}
	A = s + 5
	t = l2 + 4
	goto c
w:
	ay = ax + 1
	a8 = H
J:
	a9 = 1
	az = a8 + a9
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(ba)
	if ba != 0 {
		ay = ay + a9
		a8 = az
		goto J
	}
	Y = az
	goto f
z:
	bR = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bS {
		goto K
	}
	bT = *I(p.Add(a, u(w)))
	bU = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6088, 4))) = O
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	*I(p.Add(a, v(u(O))+20)) = cH + 1
	bC = 0
	goto D
n:
	cE = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cE {
		O = d
		goto i
	}
	cF = *I(p.Add(a, u(e)))
	cG = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
	O = d
	goto i
g:
	by = *I(p.Add(a, u(g)))
	bz = by + ac<<2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if aG != 0 {
		goto L
	}
	cA = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(l))) = cA
	*I(p.Add(a, v(u(g))+12)) = l
	*I(p.Add(a, u(bz))) = g + 12
	bA = *I(p.Add(a, u(l)))
	if bA == 0 {
		goto o
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	bB = y + -1
	if y&bB != 0 {
		goto M
	}
	aH = ad & bB
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(by+aH<<2)), 0, 4))) = l
o:
	cD = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = cD + 1
	goto n
N:
	q = *I(p.Add(a, v(u(g))+4))
	if q&(q+-1) != 0 {
		goto O
	}
	y = q
	ac = (q + -1) & n
	goto g
P:
	Fn9058(m, d)
	a = m.M
	goto n
B:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	O = cy
	goto i
C:
	aD = d + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aD
	bf = aB + 2
	if bf == 0 {
		goto Q
	}
	base.MemoryCopy(m, aD, c+16, bf)
Q:
	bE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = bE
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = bE
	*I(p.Add(a, v(u(d))+16)) = aC
	*I(p.Add(a, v(u(d))+4)) = aD + bI + 1
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 8))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 8))) = cL
	bg = 16
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3+bg)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 4))) = bZ
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4560, 8)))
	*J(p.Add(a, v(u(d))+8)) = cM
	g = *I(p.Add(a, k[13]))
	e = Fn9782(m, c+4, c+bg, aC)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 8))) = 1
	*J(p.Add(a, v(u(c))+384)) = 4
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	b3 = base.B2i32(Z < 0)
	if Z < 0 {
		goto R
	}
	bh = e
S:
	b4 = *I(p.Add(a, v(u(e))+4))
	if Z < 0 {
		goto T
	}
	bi = Z
U:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	m.T0[b5].(func(*base.Module, i, i, i, i, i))(m, b1, bh, bi, c+392, c+384)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		C = d
		goto d
	}
	n = *I(p.Add(a, v(u(c))+392))
	h = *I(p.Add(a, v(u(g))+4))
	if h != 0 {
		goto V
	}
	L = aI
h:
	l = Fn52206(m, 24, 1040)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		C = d
		goto d
	}
	if l != 0 {
		goto W
	}
	br = Fn9036(m, 4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4))) = 9706628
	Fn9040(m, br, 9706744, 3542)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		C = d
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if C == 0 {
		goto X
	}
	Fn9058(m, C)
	a = m.M
X:
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < cv {
		goto Y
	}
	cw = *I(p.Add(a, u(e)))
	cx = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
R:
	bh = b2
	goto S
T:
	bi = b4
	goto U
V:
	bj = base.I32_popcnt(h)
	if 1 < u(bj) {
		goto Z
	}
	o = (h + -1) & n
q:
	b8 = *I(p.Add(a, u(g)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b8+o<<2)), 0, 4)))
	if bk == 0 {
		L = o
		goto h
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if bl == 0 {
		L = o
		goto h
	}
	x = bl
aa:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if K == n {
		goto ab
	}
	if 1 < u(bj) {
		goto ac
	}
	aE = K & (h + -1)
r:
	if aE == o {
		goto s
	}
	L = o
	goto h
Z:
	if u(n) < u(h) {
		o = n
		goto q
	}
	b7 = base.I32_rem_u_s(n, h)
	o = b7
	goto q
ad:
	L = o
	goto h
s:
	bq = *I(p.Add(a, u(x)))
	if bq != 0 {
		x = bq
		goto aa
	}
	goto ad
ab:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 19, 1))))
	cc = base.B2i32(aa < 0)
	if aa < 0 {
		goto ae
	}
	bm = x + 8
af:
	cd = *I(p.Add(a, v(u(x))+12))
	if aa < 0 {
		goto ag
	}
	bn = aa
ah:
	ce = *I(p.Add(a, u(e)))
	ab = i(*S(p.Add(a, v(u(e))+11)))
	cf = base.B2i32(ab < 0)
	if ab < 0 {
		goto ai
	}
	bo = e
aj:
	cg = *I(p.Add(a, v(u(e))+4))
	if ab < 0 {
		goto ak
	}
	bp = ab
al:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	ci = m.T0[ch].(func(*base.Module, i, i, i, i, i) i)(m, ca, bm, bn, bo, bp)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		C = d
		goto d
	}
	if ci == 0 {
		goto P
	}
	goto s
ac:
	if u(K) < u(h) {
		aE = K
		goto r
	}
	b9 = base.I32_rem_u_s(K, h)
	aE = b9
	goto r
ae:
	bm = cb
	goto af
ag:
	bn = cd
	goto ah
ai:
	bo = ce
	goto aj
ak:
	bp = cg
	goto al
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = n
	aF = 0
	*I(p.Add(a, u(l))) = aF
	cN = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = cN
	bs = e + 8
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4))) = cn
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = d
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, u(bs))) = aF
	bF = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	co = *I(p.Add(a, v(u(g))+20))
	bG = base.F32_convert_i32_u(co + 1)
	if h == aF {
		goto am
	}
	if base.F32_lt(base.F32_mul(bF, base.F32_convert_i32_u(h)), bG) == 0 {
		y = h
		ac = L
		goto g
	}
am:
	N = l + 8
	bt = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	bu = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bG, bF)))
	if u(bu) < u(bt) {
		goto an
	}
	bv = bu
ao:
	Fn25063(m, g, bv)
	a = m.M
	cp = m.ExcPending
	if cp == 0 {
		goto N
	}
	cq = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = 0
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	*I(p.Add(a, v(u(N))+12)) = bw
	if bx == bw {
		goto ap
	}
	Fn9058(m, bx)
	a = m.M
ap:
	cr = i(*S(p.Add(a, v(u(N))+11)))
	if -1 < cr {
		goto aq
	}
	cs = *I(p.Add(a, u(N)))
	ct = *I(p.Add(a, v(u(N))+8))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
aq:
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	C = 0
	goto d
an:
	bv = bt
	goto ao
O:
	if !(u(q) <= u(n)) {
		y = q
		ac = n
		goto g
	}
	cz = base.I32_rem_u_s(n, q)
	y = q
	ac = cz
	goto g
L:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, u(l))) = cC
	*I(p.Add(a, u(aG))) = l
	goto o
M:
	if u(ad) < u(y) {
		aH = ad
		goto p
	}
	cB = base.I32_rem_u_s(ad, y)
	aH = cB
	goto p
}
func Fn26045(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) float64 {
	a := m.M
	var bs, b, al, am, bt, P, Q, R, S, an, ao, bu, bv, T, B, ap i
	var aq, bw, y, ar, as, at, au, av, V, k, bx, W, aw, l, ax, by i
	var bz, bA, n, bB, t, ay, az, aA, aB, aC, C, aD, aE, aF, aG, X i
	var Y, Z, aH, aa, aI, aJ, aK, aL, aM, bC, bD, aN, aO, ab, bE, ac i
	var aP, aQ, aR, bF, w, aS, aT, aU, f, aV i
	var E, ad, aW, bG, aX, aY, aZ, ae, a0, a1, z, af, a2, g, c, ag j
	var a3, A, bH, bI, a4, F, a5, a6, G, a7, ah, H, a8, bJ, ai, bK j
	var bL, a9, ba, bb, bc, aj, o, K, bM, bd, q, be, bf, e, h, bg j
	var bh, L, bi j
	var bN, bO, bP, bQ, N, O, bj, bR, bk, bl, bS, bT, bm, bn, bU, x d
	var r, bV, bW, s, bo, bp, bq, bX, br, bY, ak d
	bs = m.G0
	b = bs - 1744
	m.G0 = b
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 292, 4)))
	if al == 0 {
		goto f
	}
	am = al << 2
	if am == 0 {
		goto f
	}
	base.MemoryFill(m, b+992, i(255), am)
f:
	if base.B2i32(l1 == 0) == 0 {
		goto k
	}
	a1 = 0
	ap = 0
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 332, 4)))
	if aq == 0 {
		goto m
	}
	bw = *I(p.Add(a, v(u(l2))+320))
	y = bw + 24
	ar = aq
n:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 8)))
	if z != 0 {
		goto o
	}
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 8)))
	*D(p.Add(a, v(u(b))+496)) = base.F64_mul(bN, bO)
d:
	at = ar + -1
	if at != 0 {
		y = y + 80
		ar = at
		goto n
	}
m:
	if ap != 0 {
		goto g
	}
	af = a1
	a2 = 0
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if au == 0 {
		bg = af
		goto q
	}
	av = *I(p.Add(a, u(l3)))
	V = av
	g = af
	c = a2
	k = 0
r:
	bx = *I(p.Add(a, v(u(l2))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aw = bx + W<<5
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+992+base.I32_wrap_i64(base.I64_ctz(ag))<<2)), 0, 4)))
	if l < 0 {
		e = g
		h = c
		f = k
		goto a
	}
	ax = l << 3
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(b+1248+ax)), 0, 8)))
	if a3&ag != ag {
		e = g
		h = c
		f = k
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	if a3&A != 0 {
		e = g
		h = c
		f = k
		goto a
	}
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(b+ax)), 0, 8)))
	if bH&A == 0 {
		goto s
	}
	by = *I(p.Add(a, v(u(l2))+304))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by+W*56)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	if bA&-5 != 0 {
		e = g
		h = c
		f = k
		goto a
	}
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+992+base.I32_wrap_i64(base.I64_ctz(A))<<2)), 0, 4)))
	if n < 0 {
		e = g
		h = c
		f = k
		goto a
	}
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(b+1248+n<<3)), 0, 8)))
	if bI&A != A {
		e = g
		h = c
		f = k
		goto a
	}
	bB = *I(p.Add(a, v(u(l2))+304))
	t = bB + W*56
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	az = ay + 144
	aA = b + 992
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	if aB == 0 {
		goto t
	}
	aC = *I(p.Add(a, v(u(az))+4))
	C = aC
u:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if a4 == 0 {
		goto e
	}
	F = a4
v:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aA+base.I32_wrap_i64(base.I64_ctz(F))<<2)), 0, 4)))
	if aD == l {
		goto h
	}
	if aD == n {
		goto h
	}
	a5 = (F + -1) & F
	if base.B2i32(a5 == 0) == 0 {
		F = a5
		goto v
	}
e:
	aF = C + 16
	if aF != aC+aB<<4 {
		C = aF
		goto u
	}
t:
	aG = 0
w:
	if aG != 0 {
		e = g
		h = c
		f = k
		goto a
	}
	if u(n) < u(l) {
		goto x
	}
	X = l
y:
	if u(l) < u(n) {
		goto z
	}
	Y = l
A:
	Z = Y << 3
	aH = b + 1248 + Z
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	if ah == 0 {
		goto B
	}
	H = ah
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+992+base.I32_wrap_i64(base.I64_ctz(H))<<2)), 0, 4))) = X
	a8 = (H + -1) & H
	if base.B2i32(a8 == 0) == 0 {
		H = a8
		goto C
	}
B:
	aa = X << 3
	aI = b + 1248 + aa
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	ai = bJ | ah
	*J(p.Add(a, u(aI))) = ai
	aJ = b + aa
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(b+Z)), 0, 8)))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(aJ))) = (bK | bL) & (ai ^ -1)
	aK = b + 496
	N = *D(p.Add(a, base.MemoryEA(m, v(u(aK+Z)), 0, 8)))
	aL = aK + aa
	O = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	switch aM {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
	}
	if aM != 101 {
		x = d(0)
		goto c
	}
D:
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	x = base.F64_mul(base.F64_mul(O, N), bU)
c:
	aN = *I(p.Add(a, u(t)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 140, 4)))
	ab = *I(p.Add(a, v(u(aN))+136))
	if aO <= ab {
		aj = c
		goto H
	}
	bE = *I(p.Add(a, v(u(l2))+320))
	ac = bE + ab*80 + 36
	aP = aO - ab
	a9 = c
I:
	ba = j(*U(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))))
	if ba == 4294967295 {
		goto J
	}
	bb = j(1) << (uint(ba) % 64)
K:
	bc = bb | a9
	aQ = aP + -1
	if aQ != 0 {
		ac = ac + 80
		aP = aQ
		a9 = bc
		goto I
	}
	aj = bc
H:
	aR = *I(p.Add(a, v(u(l2))+332))
	if aR == 0 {
		be = aj
		bo = x
		goto L
	}
	bF = *I(p.Add(a, v(u(l2))+320))
	w = bF + 24
	aS = aR
	o = aj
	r = x
M:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 8)))
	if K&l1 != K {
		q = o
		s = r
		goto b
	}
	if K&ai == 0 {
		q = o
		s = r
		goto b
	}
	bM = *J(p.Add(a, u(aH)))
	if bM&K == 0 {
		q = o
		s = r
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 4)))
	if aT != -1 {
		goto N
	}
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	q = o
	s = base.F64_mul(r, bV)
b:
	aU = aS + -1
	if aU != 0 {
		w = w + 80
		aS = aU
		o = q
		r = s
		goto M
	}
	be = q
	bo = s
L:
	*D(p.Add(a, u(aL))) = bo
	bf = g & base.I64_rotl(j(-2), base.I64_extend_i32_u(Y))
	if bf == 1 {
		goto g
	}
	e = bf
	h = be
	f = 1
a:
	aV = V + 4
	if aV != av+au<<2 {
		V = aV
		g = e
		c = h
		k = f
		goto r
	}
	if f&1 != 0 {
		af = e
		a2 = h
		goto p
	}
	bg = e
q:
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 8)))
	bh = bg & -2
	if bh == 0 {
		ak = bp
		goto i
	}
	L = bh
	bq = bp
O:
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(b+496+base.I32_wrap_i64(base.I64_ctz(L))<<3)), 0, 8)))
	br = base.F64_mul(bq, base.F64_mul(bX, d(0.1)))
	bi = (L + -1) & L
	if bi != 0 {
		L = bi
		bq = br
		goto O
	}
	ak = br
i:
	m.G0 = b + 1744
	return ak
k:
	bt = *I(p.Add(a, v(u(l2))+288))
	P = 0
	Q = b + 1248
	R = b
	S = b + 496
	E = l1
P:
	ad = 1
	aW = base.I64_ctz(E)
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = ad << (uint(aW) % 64)
	an = base.I32_wrap_i64(aW)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+992+an<<2)), 0, 4))) = P
	ao = bt + an*48
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = bG
	bu = *I(p.Add(a, u(ao)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 96, 8)))
	if v(ad) < v(aX) {
		goto Q
	}
	aY = ad
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = base.F64_convert_i64_u(aY)
	T = 8
	B = P + 1
	aZ = (E + -1) & E
	if base.B2i32(aZ == 0) == 0 {
		P = B
		Q = Q + T
		R = R + T
		S = S + T
		E = aZ
		goto P
	}
	ae = -1
	if B == 64 {
		goto S
	}
	a0 = ae<<(uint(base.I64_extend_i32_u(B))%64) ^ ae
T:
	a1 = a0
	ap = base.B2i32(B == 1)
	goto l
Q:
	aY = aX
	goto R
S:
	a0 = ae
	goto T
o:
	if z&l1 != z {
		goto d
	}
	if 1 < v(base.I64_popcnt(z)) {
		goto d
	}
	as = b + 496 + base.I32_wrap_i64(base.I64_ctz(z))<<3
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*D(p.Add(a, u(as))) = base.F64_mul(bP, bQ)
	goto d
g:
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 8)))
	ak = bY
	goto i
h:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if a6 == 0 {
		goto e
	}
	G = a6
U:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aA+base.I32_wrap_i64(base.I64_ctz(G))<<2)), 0, 4)))
	if aE == l {
		goto V
	}
	if aE != n {
		aG = 1
		goto w
	}
V:
	a7 = (G + -1) & G
	if a7 != 0 {
		G = a7
		goto U
	}
	goto e
x:
	X = n
	goto y
z:
	Y = n
	goto A
F:
	bT = Fn18673(m, l0, N, t)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto j
	}
	bm = base.F64_sub(d(1), bT)
	if base.F64_lt(bm, d(0.1)) != 0 {
		goto W
	}
	bn = bm
X:
	x = base.F64_mul(O, bn)
	goto c
G:
	bS = Fn18673(m, l0, N, t)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto j
	}
	x = base.F64_mul(O, bS)
	goto c
E:
	bj = d(1)
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	bk = base.F64_mul(N, bR)
	if base.F64_lt(bk, bj) != 0 {
		goto Y
	}
	bl = bk
Z:
	x = base.F64_mul(O, bl)
	goto c
Y:
	bl = bj
	goto Z
j:
	return d(0)
W:
	bn = d(0.1)
	goto X
J:
	bb = 0
	goto K
N:
	bd = j(1) << (uint(base.I64_extend_i32_u(aT)) % 64)
	if bd&o != 0 {
		q = o
		s = r
		goto b
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	q = bd | o
	s = base.F64_mul(r, bW)
	goto b
}
func Fn26914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, e, f i
	var c, ac, g, ad, ae, af, ag, ah, ai, h, aj, ak, j, al, am, an i
	var ao, ap, aq, k, ar, as, at, au, av, aw, l, ax, ay, n, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, o, q, r, s, d, a1 i
	var t, a2, a3, a4, a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y, A, C, E, G, J, L, O, Q, S, U, W, Y, aa, aB, aD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX, aZ, a8, ba, bc, be
	x = m.G0
	b = x - 112
	m.G0 = b
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7, 17:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10, 14:
		goto n
	case 11, 19:
		goto o
	case 12, 18:
		goto p
	case 13:
		goto q
	case 15:
		goto c
	case 16:
		goto r
	default:
	}
	switch l0 + -244 {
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
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto c
	case 10:
		goto B
	case 11:
		goto C
	default:
	}
	bc = Fn28761(m, l3, 1017453, 14)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	if l1 == 0 {
		goto D
	}
	be = Fn28764(m, l3, 32997, 6)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
D:
	m.G0 = b + 112
	return
t:
	ba = Fn28761(m, l3, 262054, 4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
C:
	a8 = Fn28761(m, l3, 13983, 8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
B:
	o = 768
	q = i(u(l2)>>4)&o | l2&255 ^ o
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	s = *I(p.Add(a, u(l3)))
	d = *I(p.Add(a, v(u(l3))+8))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 60, 4)))
	if l4 == 0 {
		goto E
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	a3 = base.I32_div_u_s(q, a2)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = a3
	a4 = m.T0[t].(func(*base.Module, i, i, i, i, i) i)(m, d, s, r, 1441990, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	w = a4
F:
	*I(p.Add(a, v(u(l3))+4)) = w
	goto b
A:
	switch l2 + -1 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 3:
		goto I
	}
	if l4 == 0 {
		goto J
	}
	if l4 != 15060140 {
		goto K
	}
J:
	aX = Fn28761(m, l3, 533130, 4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
z:
	if l4 == 0 {
		goto L
	}
	if l4 != 15060140 {
		goto M
	}
L:
	aN = Fn28761(m, l3, 532878, 8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	if l4 == 0 {
		goto N
	}
	if l4 != 15060140 {
		goto O
	}
N:
	aJ = Fn28761(m, l3, 532867, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
x:
	if l4 == 0 {
		goto P
	}
	if l4 != 15060140 {
		goto Q
	}
P:
	aF = Fn28761(m, l3, 532706, 8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
w:
	aD = Fn28761(m, l3, 93010, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
v:
	aB = Fn28761(m, l3, 298558, 4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aw = *I(p.Add(a, u(l3)))
	l = *I(p.Add(a, v(u(l3))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 60, 4)))
	n = 255
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l2 & n
	*I(p.Add(a, v(u(b))+64)) = i(u(l2)>>8) & n
	az = m.T0[ay].(func(*base.Module, i, i, i, i, i) i)(m, l, aw, av, 1441871, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l3))+4)) = az
	goto b
d:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aq = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l2
	at = m.T0[as].(func(*base.Module, i, i, i, i, i) i)(m, k, aq, ap, 1452726, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l3))+4)) = at
	goto b
r:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	ak = *I(p.Add(a, u(l3)))
	j = *I(p.Add(a, v(u(l3))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = i(u(l2)>>5)&134217720 + l2&255
	an = m.T0[am].(func(*base.Module, i, i, i, i, i) i)(m, j, ak, aj, 1441913, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l3))+4)) = an
	goto b
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	f = *I(p.Add(a, u(l3)))
	c = *I(p.Add(a, v(u(l3))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 60, 4)))
	if l4 == 0 {
		goto R
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	ae = base.I32_div_u_s(l2, ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = ae
	af = m.T0[g].(func(*base.Module, i, i, i, i, i) i)(m, c, f, e, 1414225, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = af
S:
	*I(p.Add(a, v(u(l3))+4)) = h
	goto b
q:
	aa = Fn28761(m, l3, 238402, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
p:
	Y = Fn28761(m, l3, 396564, 8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	W = Fn28761(m, l3, 397532, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	U = Fn28761(m, l3, 378184, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
m:
	S = Fn28761(m, l3, 76779, 9)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	Q = Fn28761(m, l3, 76959, 6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	O = Fn28761(m, l3, 249994, 9)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	L = Fn28761(m, l3, 308417, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	J = Fn28761(m, l3, 412659, 6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	G = Fn28761(m, l3, 99090, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	E = Fn28761(m, l3, 77674, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	C = Fn28761(m, l3, 76789, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	A = Fn28761(m, l3, 75805, 7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
s:
	y = Fn28761(m, l3, 297143, 7)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	ah = m.T0[g].(func(*base.Module, i, i, i, i, i) i)(m, c, f, e, 1455688, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = ah
	goto S
Q:
	aH = Fn28761(m, l3, 54085, 8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
O:
	aL = Fn28761(m, l3, 54837, 10)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
M:
	aP = Fn28761(m, l3, 55158, 8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
I:
	aV = Fn28761(m, l3, 532878, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
H:
	aT = Fn28761(m, l3, 532867, 10)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
G:
	aR = Fn28761(m, l3, 532706, 8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
K:
	aZ = Fn28761(m, l3, 56431, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = q
	a6 = m.T0[t].(func(*base.Module, i, i, i, i, i) i)(m, d, s, r, 1455707, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = a6
	goto F
}
func Fn29006(m *base.Module, l0 int32) int32 {
	var am u
	a := m.M
	var an, ao, r, l, ap, aq, N, ar, O, d, P, as, at, e, au, Q i
	var av, aw, ax, ay, az, aA, aB, G, aC, aD, aE, aF, aG, aH, w, aI i
	var aJ, aK, aL, c, aM, aN, R, aO, aP, aQ, s, aR, aS, aT, aU, t i
	var aV, aW, aX, aY, x, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, y, S, bc, bd, f, n, be, bf, bg, bh, bi, bj, T, bk i
	var bl, V, W, bm, bn, bo, bp, bq, X, br, Y, bs, bt, bu, Z, bv i
	var bw, bx, by, z, A, bz, bA, bB, C, D, o, g, bC, bD, aa, bE i
	var bF, bG, bH, bI, ab, K, bJ, bK, bL, E, bM, L, ac, bN, F, ad i
	var ae, q, bO, af, bP, ag, bQ, bR, bS, bT, bU, bV, bW, bX, bY, ah i
	var bZ, b0, b1, b2, b3, b4, ai, b5, b6, b7, b8, b9, ca, cb, cc, aj i
	var cd, ce, cf, cg, ch, ci i
	var ak, cj, ck, cl, al j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aD, aM, aW, aZ, a4, a9, bd, bh, bi, bk, bl, bt, bu, bz, bH, bK
	_, _, _, _, _, _, _, _, _, _, _ = bM, bN, bO, bW, bX, bZ, b0, ca, cb, cd, ce
	an = 0
	ao = m.G0
	r = ao - 16
	m.G0 = r
	l = *I(p.Add(a, base.MemoryEA32(m, 0, 17823752, 17823756)))
	ap = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18400900, 18400901))))
	if ap == an {
		goto h
	}
	aq = 0
	N = *I(p.Add(a, k[14]))
	ar = m.G1
	O = ar + 544
	d = l0
	P = aq
i:
	as = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA32(m, u(as), 12, 16)))
	e = m.T0[at].(func(*base.Module, i) i)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(r), 12, 16))) = e
	if e != 0 {
		goto j
	}
	Q = 0
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(av), 16, 20)))
	m.T0[aw].(func(*base.Module, i, i, i, i))(m, d, 1041, Q, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(ay), 8, 12)))
	m.T0[az].(func(*base.Module, i))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	aM = 0
	aN = *I(p.Add(a, k[15]))
	R = 1
	*I(p.Add(a, k[15])) = aN + R
	aO = *I(p.Add(a, base.MemoryEA32(m, u(l), 12, 16)))
	*I(p.Add(a, v(u(l))+12)) = aO + R
l:
	bW = 0
	bX = Fn9546(m, 17823660)
	a = m.M
	bY = *I(p.Add(a, k[16]))
	ah = bY + -1
	*I(p.Add(a, k[16])) = ah
	if ah != 0 {
		goto m
	}
	bZ = Fn9517(m, 17823688)
	a = m.M
m:
	b0 = Fn9550(m, 17823660)
	a = m.M
c:
	b1 = *I(p.Add(a, k[17]))
	b2 = *I(p.Add(a, base.MemoryEA32(m, u(b1), 92, 96)))
	m.T0[b2].(func(*base.Module))(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn52239(m, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = 0
	b5 = *I(p.Add(a, k[15]))
	*I(p.Add(a, k[15])) = b5 + 1
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA32(m, u(b6), 16, 20)))
	m.T0[b7].(func(*base.Module, i, i, i, i))(m, l0, 1041, ai, ai)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA32(m, u(l), 12, 16)))
	*I(p.Add(a, v(u(l))+12)) = b9 + 1
	ca = 0
	cb = Fn9546(m, 17823660)
	a = m.M
	cc = *I(p.Add(a, k[16]))
	aj = cc + -1
	*I(p.Add(a, k[16])) = aj
	if aj != 0 {
		goto n
	}
	cd = Fn9517(m, 17823688)
	a = m.M
n:
	ce = Fn9550(m, 17823660)
	a = m.M
	cf = *I(p.Add(a, u(l0)))
	cg = *I(p.Add(a, base.MemoryEA32(m, u(cf), 8, 12)))
	m.T0[cg].(func(*base.Module, i))(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn52239(m, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ag = 0
	bQ = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA32(m, u(bQ), 16, 20)))
	m.T0[bR].(func(*base.Module, i, i, i, i))(m, q, 1053, ag, ag)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, u(q)))
	bU = *I(p.Add(a, base.MemoryEA32(m, u(bT), 8, 12)))
	m.T0[bU].(func(*base.Module, i))(m, q)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		goto l
	}
a:
	return 0
p:
	if P&1 == 0 {
		goto d
	}
	aP = 0
	aQ = *I(p.Add(a, k[18]))
	cl = j(*U(p.Add(a, base.MemoryEA32(m, u(c), 6208, 6212))))
	s = Fn61427(m, aQ, aP, c, cl)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s == 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA32(m, u(s), 528, 536))) = 0
q:
	aS = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(aS+544), 0, 4))) = s
	if s == 0 {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA32(m, 0, 18527928, 18527932)))
	aU = Fn9565(m)
	a = m.M
	if aT == aU {
		goto d
	}
	Fn52240(m, s+2164)
	a = m.M
d:
	t = *I(p.Add(a, base.MemoryEA32(m, u(O), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(6932), 4))), u(t))
	if t == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA32(m, u(t), 3756, 3760))) = c
	*I(p.Add(a, v(u(t))+3752)) = c
	aV = *I(p.Add(a, base.MemoryEA32(m, u(c), 6208, 6212)))
	*I(p.Add(a, v(u(t))+520)) = aV
r:
	aW = Fn24124(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn20544(m, N, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA32(m, u(c), 6208, 6212)))
	aZ = m.Wasi_snapshot_preview1.Mysql_command_gate(m, x, i(2), i(0))
	a = m.M
	a0 = Fn25077(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto s
	}
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(l), 12, 16)))
	*I(p.Add(a, v(u(l))+12)) = a2 + 1
t:
	Fn24132(m, c, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+v(k[19])))
	S = *I(p.Add(a, base.MemoryEA32(m, u(y), 848, 852)))
	if S == 0 {
		goto u
	}
	bc = 0
	bd = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(y))+848)) = bc
	Fn15633(m, y)
	a = m.M
u:
	Fn15673(m, y+860)
	a = m.M
	f = *I(p.Add(a, base.MemoryEA32(m, u(c), 8964, 8968)))
	n = 0
	*I(p.Add(a, base.MemoryEA32(m, u(f), 600, 604))) = n
	*I(p.Add(a, v(u(f))+588)) = n
	*B(p.Add(a, v(u(f))+76)) = b(n)
	al = 0
	*J(p.Add(a, base.MemoryEA32(m, u(f), 608, 616))) = al
	*I(p.Add(a, v(u(f))+72)) = n
	*H(p.Add(a, v(u(f))+68)) = h(n)
	*J(p.Add(a, base.MemoryEA32(m, u(f+616), 0, 8))) = al
	*I(p.Add(a, base.MemoryEA32(m, u(f+624), 0, 4))) = n
	Fn24123(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn20548(m, N, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = m.Wasi_snapshot_preview1.Mysql_command_gate(m, x, i(5), bg)
	a = m.M
	bi = Fn9546(m, 17823660)
	a = m.M
	bj = *I(p.Add(a, k[16]))
	T = bj + -1
	*I(p.Add(a, k[16])) = T
	if T != 0 {
		goto v
	}
	bk = Fn9517(m, 17823688)
	a = m.M
v:
	bl = Fn9550(m, 17823660)
	a = m.M
	V = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(6932), 4))), u(V))
	W = *I(p.Add(a, u(O)))
	if W == V {
		goto w
	}
	*J(p.Add(a, base.MemoryEA32(m, u(W), 3752, 3760))) = 0
w:
	bm = *I(p.Add(a, u(c)))
	bn = *I(p.Add(a, base.MemoryEA32(m, u(bm), 4, 8)))
	m.T0[bn].(func(*base.Module, i))(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn61459(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if bq != 0 {
		goto c
	}
	X = 18366908
	br = i(*B(p.Add(a, base.MemoryEA32(m, 18366908, 0, 1))))
	if br&15 != 0 {
		goto x
	}
	Y = 0
	bs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, X, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if bs == Y {
		goto y
	}
x:
	bt = Fn9547(m, X, 0)
	a = m.M
y:
	bu = 0
	Z = *I(p.Add(a, k[20]))
	bv = *I(p.Add(a, k[21]))
	if u(bv) <= u(Z) {
		goto e
	}
	bw = i(*B(p.Add(a, k[22])))
	if bw&1 != 0 {
		goto e
	}
	bx = 0
	*I(p.Add(a, k[20])) = Z + 1
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bx, i(17704340), 4)))))
	z = i(*B(p.Add(a, k[22])))
	A = *I(p.Add(a, k[23]))
	if by != 0 {
		o = z
		g = A
		goto b
	}
	if A != 0 {
		o = z
		g = A
		goto b
	}
	if z&1 != 0 {
		o = z
		g = A
		goto b
	}
z:
	bz = Fn9520(m, 18366936, 18366908, 0)
	a = m.M
	bA = 0
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bA, i(17704340), 4)))))
	C = i(*B(p.Add(a, k[22])))
	D = *I(p.Add(a, k[23]))
	if bB != 0 {
		o = C
		g = D
		goto b
	}
	if D != 0 {
		o = C
		g = D
		goto b
	}
	if C&1 == 0 {
		goto z
	}
	o = C
	g = D
b:
	bC = 0
	bD = *I(p.Add(a, k[20]))
	aa = bD + -1
	*I(p.Add(a, k[20])) = aa
	if o&1 == bC {
		E = g
		goto f
	}
	bE = *I(p.Add(a, k[21]))
	if u(bE) < u(aa) {
		E = g
		goto f
	}
	bF = 18366988
	bG = *I(p.Add(a, base.MemoryEA32(m, 18366988, 0, 4)))
	if bG != 0 {
		goto A
	}
	bH = Fn9521(m, bF, 1)
	a = m.M
B:
	bL = *I(p.Add(a, k[23]))
	E = bL
f:
	if E == 0 {
		goto e
	}
	bM = 0
	*I(p.Add(a, k[23])) = E + -1
	L = *I(p.Add(a, k[24]))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(L), 8, 12)))
	if ac != 0 {
		goto C
	}
e:
	bN = Fn9550(m, 18366908)
	a = m.M
	goto c
j:
	aB = *I(p.Add(a, k[14]))
	G = Fn20551(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(e), 3124, 3128))) = e + 4444
	*I(p.Add(a, v(u(e))+3120)) = G
	*I(p.Add(a, v(u(e))+1712)) = G
	*I(p.Add(a, base.MemoryEA32(m, u(e), 6208, 6212))) = G
	ak = *J(p.Add(a, base.MemoryEA32(m, u(d), 8, 16)))
	if ak == 0 {
		goto g
	}
	cj = *J(p.Add(a, v(u(e))+v(k[25])))
	ck = j(*U(p.Add(a, k[26])))
	if v(cj-ak) < v(ck*1000000) {
		goto g
	}
	aD = 0
	aE = *I(p.Add(a, k[27]))
	*I(p.Add(a, k[27])) = aE + 1
g:
	aF = *I(p.Add(a, u(d)))
	aG = *I(p.Add(a, base.MemoryEA32(m, u(aF), 8, 12)))
	m.T0[aG].(func(*base.Module, i))(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+3380)) = r + 12
	w = *I(p.Add(a, v(u(r))+12))
	aI = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(aI+384), 0, 4))) = w
	aJ = 1
	*B(p.Add(a, base.MemoryEA32(m, u(w), 4404, 4405))) = b(aJ)
	aK = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(aK+380), 0, 4))) = w + 12
	aL = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(w), 6204, 6208))) = aL
	c = *I(p.Add(a, v(u(r))+12))
	if c != 0 {
		goto p
	}
	goto k
s:
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(c), 6216, 6220)))
	a4 = m.Wasi_snapshot_preview1.Mysql_command_gate(m, x, i(3), a3&1)
	a = m.M
D:
	a5 = Fn25079(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto E
	}
	a7 = Fn26112(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto D
	}
E:
	a9 = m.Wasi_snapshot_preview1.Mysql_command_gate(m, x, i(4), i(0))
	a = m.M
	Fn25076(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto t
C:
	*I(p.Add(a, v(u(L))+8)) = ac + -1
	F = *I(p.Add(a, v(u(L))+4))
	ad = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA32(m, u(F), 4, 8)))
	*I(p.Add(a, base.MemoryEA32(m, u(ad), 4, 8))) = ae
	*I(p.Add(a, base.MemoryEA32(m, u(ae), 0, 4))) = ad
	q = *I(p.Add(a, base.MemoryEA32(m, u(F), 8, 12)))
	Fn9018(m, F, 12)
	a = m.M
	bO = Fn9550(m, 18366908)
	a = m.M
	if q == 0 {
		goto c
	}
	af = 0
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(17704340), 4)))))
	if bP == af {
		d = q
		P = 1
		goto i
	}
	goto o
A:
	bI = *I(p.Add(a, base.MemoryEA32(m, 18366988, 12, 16)))
	if bI == 0 {
		goto F
	}
	ab = 18366996
G:
	am++
	if am&16383 == 0 {
		base.SpinRelax()
	}
	K = *I(p.Add(a, base.MemoryEA32(m, 18366996, 0, 4)))
	bJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), base.Ui32(K), base.Ui32(K+1)))
	if K != bJ {
		goto G
	}
	bK = Fn9368(m, ab, 1)
	a = m.M
F:
	goto B
}
func Fn35715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aG, c, O, aH, aI, aJ, aK, P, aL, aM, aN, aO, Q, R, aP, y i
	var z, A, aQ, aR, S, T, aS, C, D, E, U, V, aT, aU, g, W i
	var d, F, X, Y, Z, o, G, aV, aW, aX, aY, aa, ab, ac, aZ, a0 i
	var ad, a1, ae, a2, a3, q, a4, af, K, a5, a6, a7, a8, f, a9, ba i
	var bb, bc, r, bd, be, bf, ag, e, L, ah, ai, aj, bg, bh, N, bi i
	var bj, ak, al, bk, bl, am, bm, an, bn, bo, ao, bp, ap, bq, br, bs i
	var bt, bu, bv, bw, bx, s, aq, by, t, bz, bA, bB, bC, k, bD, bE i
	var bF, ar, bG, l, bH, as, bI, bJ, bK, bL, bM, at, au, bN, av, w i
	var bO, aw, bP, bQ, ax, ay, az, bR, bS, aA, aB, bT, bU, x, bV, aC i
	var bW, aD, bX, bY, aE, bZ, b0, aF, b1, n i
	var b2, b3, b4, b5, b6 j
	_, _, _ = bH, bL, bO
	aG = m.G0
	c = aG - 336
	m.G0 = c
	O = 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aH != O {
		goto h
	}
	aI = *I(p.Add(a, v(u(l2))+64))
	aJ = *I(p.Add(a, v(u(l2))+68))
	if u(aI+1) < u(aJ) {
		n = O
		goto b
	}
h:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aK != 1 {
		goto i
	}
	P = 1
	aL = *I(p.Add(a, v(u(l5))+64))
	aM = *I(p.Add(a, v(u(l5))+68))
	if u(aL+P) < u(aM) {
		n = P
		goto b
	}
i:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aO = *I(p.Add(a, v(u(l2))+12))
	Q = aN + aO*44
	R = *I(p.Add(a, v(u(l2))+16))
	if -1 < R {
		goto j
	}
	y = Q + 4
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+328)) = A
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aR = *I(p.Add(a, v(u(l5))+12))
	S = aQ + aR*44
	T = *I(p.Add(a, v(u(l5))+16))
	if -1 < T {
		goto l
	}
	C = S + 4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = E
	U = *I(p.Add(a, u(l5)))
	V = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+316)) = aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aU
	g = 0
	*I(p.Add(a, v(u(c))+308)) = g
	*I(p.Add(a, v(u(c))+304)) = g
	*I(p.Add(a, v(u(c))+300)) = g
	W = c + 328
	d = c + 308
	F = c + 304
	X = c + 300
	Y = c + 316
	Z = c + 312
	o = 24
	G = l5 + o
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aW = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aV + (g-aW)*o
	aX = *I(p.Add(a, u(W)))
	aY = *I(p.Add(a, v(u(l2))+60))
	aa = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = aX + (g-aY)*o + aa
	ab = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ab + aa
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ab
n:
	ac = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, u(X)))
	if ac == aZ {
		goto d
	}
	a0 = Fn29510(m, V, ac+-24, l2+o, G, l9)
	a = m.M
	if a0 == 0 {
		goto d
	}
	ad = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ad + -24
	*I(p.Add(a, u(F))) = ad
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Y))) = a1 + ae
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = a2 + ae
	goto n
b:
	m.G0 = c + 336
	return n
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	y = aP + R*24
	goto k
l:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	C = aS + T*24
	goto m
o:
	q = 1
	*B(p.Add(a, v(u(c))+296)) = b(q)
	*I(p.Add(a, v(u(c))+292)) = z
	*I(p.Add(a, v(u(c))+288)) = A
	a4 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = a4
	Fn30981(m, c+284, q)
	a = m.M
	af = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = af
	*I(p.Add(a, v(u(c))+304)) = af + -24
	K = l2 + 24
	Fn30981(m, c+284, 1)
	a = m.M
p:
	a5 = *I(p.Add(a, v(u(c))+304))
	a6 = *I(p.Add(a, v(u(c))+300))
	if a5 == a6 {
		n = q
		goto b
	}
	a7 = *I(p.Add(a, v(u(c))+308))
	a8 = Fn29510(m, 0-V, a7+-24, K, G, l9)
	a = m.M
	if a8 != 0 {
		n = q
		goto b
	}
	f = 0
	*B(p.Add(a, v(u(c))+280)) = b(f)
	a9 = 1
	*B(p.Add(a, v(u(c))+276)) = b(a9)
	*I(p.Add(a, v(u(c))+272)) = z
	*I(p.Add(a, v(u(c))+268)) = A
	ba = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = ba
	bb = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bb
	*I(p.Add(a, v(u(c))+248)) = l2
	bc = *I(p.Add(a, v(u(c))+304))
	r = -24
	*I(p.Add(a, v(u(c))+260)) = bc + r
	bd = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bd + r
	be = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+244)) = be
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bf
	*I(p.Add(a, v(u(c))+236)) = f
	*I(p.Add(a, v(u(c))+232)) = f
	*I(p.Add(a, v(u(c))+228)) = f
	ag = c + 320
	e = c + 236
	L = c + 232
	ah = c + 228
	ai = c + 244
	aj = c + 240
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bh = *I(p.Add(a, v(u(l5))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bg + (f-bh)*N
	bi = *I(p.Add(a, u(ag)))
	bj = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bi + (f-bj)*N + r
	ak = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ak + r
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ak
q:
	al = *I(p.Add(a, u(e)))
	bk = *I(p.Add(a, u(ah)))
	if al == bk {
		goto e
	}
	bl = Fn29510(m, U, al+-24, l5+N, K, l9)
	a = m.M
	if bl == 0 {
		goto e
	}
	am = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = am + -24
	*I(p.Add(a, u(L))) = am
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	an = 1
	*I(p.Add(a, u(ai))) = bm + an
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bn + an
	goto q
d:
	a3 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(d))) = a3
	goto o
r:
	n = 0
	goto b
s:
	ao = 1
	*B(p.Add(a, v(u(c))+224)) = b(ao)
	*I(p.Add(a, v(u(c))+220)) = D
	*I(p.Add(a, v(u(c))+216)) = E
	bp = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bp
	Fn30981(m, c+212, ao)
	a = m.M
	ap = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ap
	*I(p.Add(a, v(u(c))+232)) = ap + -24
	Fn30981(m, c+212, 1)
	a = m.M
t:
	bq = *I(p.Add(a, v(u(c))+232))
	br = *I(p.Add(a, v(u(c))+228))
	if bq == br {
		goto f
	}
	bs = *I(p.Add(a, v(u(c))+236))
	bt = Fn29510(m, 0-U, bs+-24, G, K, l9)
	a = m.M
	if bt != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l2))+12))
	bv = *I(p.Add(a, v(u(l5))+12))
	if bu != bv {
		goto a
	}
	bw = *I(p.Add(a, v(u(l2))+16))
	bx = *I(p.Add(a, v(u(l5))+16))
	if bw != bx {
		goto a
	}
	if l6 == 0 {
		goto u
	}
	s = *I(p.Add(a, v(u(c))+244))
	aq = *I(p.Add(a, v(u(c))+316))
	if l7 == 0 {
		goto v
	}
	if aq < s {
		t = s
		goto g
	}
v:
	if aq < s {
		goto a
	}
	x = s
c:
	bV = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = bV + aC
	bW = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bW + aC
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = x + aD
	Fn30981(m, c+212, aD)
	a = m.M
	bX = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bX + 1
	goto t
e:
	bo = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(e))) = bo
	goto s
f:
	bY = *I(p.Add(a, v(u(c))+308))
	aE = -24
	*I(p.Add(a, v(u(c))+308)) = bY + aE
	bZ = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bZ + aE
	b0 = *I(p.Add(a, v(u(c))+316))
	aF = 1
	*I(p.Add(a, v(u(c))+316)) = b0 + aF
	Fn30981(m, c+284, aF)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = b1 + 1
	goto p
a:
	k = 0
	*B(p.Add(a, v(u(c))+208)) = b(k)
	*B(p.Add(a, v(u(c))+204)) = b(k)
	*I(p.Add(a, v(u(c))+200)) = D
	*I(p.Add(a, v(u(c))+196)) = E
	bD = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bD
	bE = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bE
	bF = *I(p.Add(a, v(u(c))+232))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = bF + ar
	bG = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bG + ar
	*I(p.Add(a, v(u(c))+176)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bH = Fn35543(m, c+64)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+84)) = as
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+140)) = as
	*I(p.Add(a, v(u(c))+124)) = l3
	bI = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = bI
	b2 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = b2
	bJ = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+136)) = bJ
	b3 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+128)) = b3
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bL = Fn35539(m, c+248, c+176, l, l8, l9, l10)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto w
	}
	at = 8
	au = c + at
	bN = m.G0
	av = 16
	w = bN - av
	m.G0 = w
	Fn35556(m, w+at, l10)
	a = m.M
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = b4
	bO = Fn35557(m, au, bK)
	a = m.M
	m.G0 = w + av
	aw = *I(p.Add(a, v(u(l10))+4))
	bP = *I(p.Add(a, v(u(l10))+16))
	bQ = *I(p.Add(a, v(u(l10))+20))
	ax = bP + bQ
	ay = base.I32_div_u_s(ax, i(28))
	az = aw + ay<<2
	bR = *I(p.Add(a, v(u(l10))+8))
	if bR != aw {
		goto x
	}
	aA = 0
y:
	*I(p.Add(a, v(u(c))+4)) = aA
	*I(p.Add(a, u(c))) = az
	b5 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b5
	b6 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b6
	aB = Fn35555(m, c+16)
	a = m.M
	if aB == 0 {
		goto z
	}
	bT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bT)
z:
	if aB != 0 {
		goto r
	}
	bU = *I(p.Add(a, v(u(c))+244))
	x = bU
	goto c
g:
	bz = *I(p.Add(a, v(u(c))+240))
	bA = *I(p.Add(a, v(u(c))+312))
	if bz == bA+1 {
		x = t
		goto c
	}
	bB = *I(p.Add(a, v(u(c))+316))
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(l2))+68))
	if bC+-2 <= t {
		x = t
		goto c
	}
	goto a
u:
	if l7 == 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(c))+244))
	t = by
	goto g
w:
	return 0
x:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = bS + (ax-ay*28)*144
	goto y
}
func Fn36039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aF, c, K, aG, aH, aI, aJ, L, aK, aL, aM, aN, N, r, s, aO i
	var aP, O, P, aQ, t, w, x, Q, R, aR, aS, y, S, d, z, T i
	var U, V, f, A, aT, aU, aV, aW, C, W, X, aX, aY, aZ, Y, D i
	var a0, Z, a1, o, a2, aa, ab, E, a3, a4, a5, a6, ac, g, a7, a8 i
	var a9, ba, bb, bc, bd, ad, e, F, ae, af, ag, be, bf, G, bg, bh i
	var ah, ai, aj, bi, bj, ak, bk, al, bl, bm, am, bn, an, bo, bp, bq i
	var br, bs, bt, bu, bv, ao, ap, bw, bx, k, by, bz, bA, aq, bB, l i
	var bC, ar, bD, bE, bF, bG, bH, as, at, bI, au, q, bJ, av, bK, bL i
	var aw, ax, ay, bM, bN, az, aA, bO, bP, aB, bQ, bR, aC, bS, bT, aD i
	var bU, bV, aE, bW, n i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	_, _, _ = bC, bG, bJ
	aF = m.G0
	c = aF - 416
	m.G0 = c
	K = 1
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aG != K {
		goto g
	}
	aH = *I(p.Add(a, v(u(l2))+64))
	aI = *I(p.Add(a, v(u(l2))+68))
	if u(aH+1) < u(aI) {
		n = K
		goto b
	}
g:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aJ != 1 {
		goto h
	}
	L = 1
	aK = *I(p.Add(a, v(u(l5))+64))
	aL = *I(p.Add(a, v(u(l5))+68))
	if u(aK+L) < u(aL) {
		n = L
		goto b
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aN = *I(p.Add(a, v(u(l2))+12))
	N = aM + aN*20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = s
	*I(p.Add(a, v(u(c))+408)) = r
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aP = *I(p.Add(a, v(u(l5))+12))
	O = aO + aP*44
	P = *I(p.Add(a, v(u(l5))+16))
	if -1 < P {
		goto i
	}
	t = O + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = x
	Q = *I(p.Add(a, u(l5)))
	R = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+396)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = aS
	y = 0
	*I(p.Add(a, v(u(c))+388)) = y
	*I(p.Add(a, v(u(c))+384)) = y
	*I(p.Add(a, v(u(c))+380)) = y
	S = c + 408
	d = c + 388
	z = c + 384
	T = c + 380
	U = c + 396
	V = c + 392
	f = 24
	A = l5 + f
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aU = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aT + aU*f
	aV = *I(p.Add(a, u(S)))
	aW = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aV + aW*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	W = C
k:
	X = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, u(T)))
	if X == aX {
		Y = W
		goto l
	}
	aY = Fn29994(m, R, X, l2+f, A, l9)
	a = m.M
	if aY != 0 {
		goto m
	}
	aZ = *I(p.Add(a, u(z)))
	Y = aZ
l:
	*I(p.Add(a, u(d))) = Y
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = s
	*I(p.Add(a, v(u(c))+368)) = r
	a2 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = a2
	Fn30113(m, c+364, o)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = aa
	ab = 24
	*I(p.Add(a, v(u(c))+384)) = aa + ab
	E = l2 + ab
	Fn30113(m, c+364, 1)
	a = m.M
n:
	a3 = *I(p.Add(a, v(u(c))+384))
	a4 = *I(p.Add(a, v(u(c))+380))
	if a3 == a4 {
		n = o
		goto b
	}
	a5 = *I(p.Add(a, v(u(c))+388))
	a6 = Fn29994(m, 0-R, a5, E, A, l9)
	a = m.M
	if a6 != 0 {
		n = o
		goto b
	}
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = bX
	ac = l8 + 8
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = bY
	g = 0
	*B(p.Add(a, v(u(c))+328)) = b(g)
	a7 = 1
	*B(p.Add(a, v(u(c))+324)) = b(a7)
	*I(p.Add(a, v(u(c))+320)) = s
	*I(p.Add(a, v(u(c))+316)) = r
	a8 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = a8
	a9 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = a9
	ba = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = ba
	bb = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bb
	*I(p.Add(a, v(u(c))+296)) = l2
	bc = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+292)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = bd
	*I(p.Add(a, v(u(c))+284)) = g
	*I(p.Add(a, v(u(c))+280)) = g
	*I(p.Add(a, v(u(c))+276)) = g
	ad = c + 400
	e = c + 284
	F = c + 280
	ae = c + 276
	af = c + 292
	ag = c + 288
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bf = *I(p.Add(a, v(u(l5))+56))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = be + (g-bf)*G
	bg = *I(p.Add(a, u(ad)))
	bh = *I(p.Add(a, v(u(l5))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bg + (g-bh)*G + ah
	ai = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ai
o:
	aj = *I(p.Add(a, u(e)))
	bi = *I(p.Add(a, u(ae)))
	if aj == bi {
		goto c
	}
	bj = Fn29994(m, Q, aj+-24, l5+G, E, l9)
	a = m.M
	if bj == 0 {
		goto c
	}
	ak = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ak + -24
	*I(p.Add(a, u(F))) = ak
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bk + al
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bl + al
	goto o
b:
	m.G0 = c + 416
	return n
i:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	t = aQ + P*24
	goto j
m:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Z = 1
	*I(p.Add(a, u(U))) = a0 + Z
	*I(p.Add(a, u(z))) = D
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = a1 + Z
	W = D
	goto k
p:
	n = 0
	goto b
q:
	am = 1
	*B(p.Add(a, v(u(c))+272)) = b(am)
	*I(p.Add(a, v(u(c))+268)) = w
	*I(p.Add(a, v(u(c))+264)) = x
	bn = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bn
	Fn30283(m, c+260, am)
	a = m.M
	an = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = an
	*I(p.Add(a, v(u(c))+280)) = an + -24
	Fn30283(m, c+260, 1)
	a = m.M
r:
	bo = *I(p.Add(a, v(u(c))+280))
	bp = *I(p.Add(a, v(u(c))+276))
	if bo == bp {
		goto d
	}
	bq = *I(p.Add(a, v(u(c))+284))
	br = Fn29994(m, 0-Q, bq+-24, A, E, l9)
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
		goto s
	}
	ao = *I(p.Add(a, v(u(c))+292))
	ap = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto t
	}
	if ap < ao {
		goto e
	}
t:
	if ap < ao {
		goto a
	}
f:
	bP = *I(p.Add(a, v(u(c))+284))
	aB = -24
	*I(p.Add(a, v(u(c))+284)) = bP + aB
	bQ = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bQ + aB
	bR = *I(p.Add(a, v(u(c))+292))
	aC = 1
	*I(p.Add(a, v(u(c))+292)) = bR + aC
	Fn30283(m, c+260, aC)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bS + 1
	goto r
c:
	bm = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(e))) = bm
	goto q
d:
	bT = *I(p.Add(a, v(u(c))+388))
	aD = 24
	*I(p.Add(a, v(u(c))+388)) = bT + aD
	bU = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bU + aD
	bV = *I(p.Add(a, v(u(c))+396))
	aE = 1
	*I(p.Add(a, v(u(c))+396)) = bV + aE
	Fn30113(m, c+364, aE)
	a = m.M
	bW = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bW + 1
	goto n
a:
	bZ = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bZ
	b0 = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = b0
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	by = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = by
	bz = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bz
	bA = *I(p.Add(a, v(u(c))+280))
	aq = -24
	*I(p.Add(a, v(u(c))+204)) = bA + aq
	bB = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bB + aq
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bC = Fn29995(m, c+64)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+84)) = ar
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ar
	*I(p.Add(a, v(u(c))+132)) = l3
	bD = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bD
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = b1
	bE = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bE
	b2 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = b2
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bG = Fn35797(m, c+296, c+192, l, l8, l9, l10)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto u
	}
	as = 8
	at = c + as
	bI = m.G0
	au = 16
	q = bI - au
	m.G0 = q
	Fn35752(m, q+as, l10)
	a = m.M
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = b3
	bJ = Fn35753(m, at, bF)
	a = m.M
	m.G0 = q + au
	av = *I(p.Add(a, v(u(l10))+4))
	bK = *I(p.Add(a, v(u(l10))+16))
	bL = *I(p.Add(a, v(u(l10))+20))
	aw = bK + bL
	ax = base.I32_div_u_s(aw, i(25))
	ay = av + ax<<2
	bM = *I(p.Add(a, v(u(l10))+8))
	if bM != av {
		goto v
	}
	az = 0
w:
	*I(p.Add(a, v(u(c))+4)) = az
	*I(p.Add(a, u(c))) = ay
	b4 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b4
	b5 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b5
	aA = Fn35751(m, c+16)
	a = m.M
	if aA == 0 {
		goto x
	}
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bO)
x:
	if aA != 0 {
		goto p
	}
	goto f
e:
	bw = *I(p.Add(a, v(u(c))+288))
	bx = *I(p.Add(a, v(u(c))+392))
	if bw == bx+1 {
		goto f
	}
	goto a
s:
	if l7 == 0 {
		goto a
	}
	goto e
u:
	return 0
v:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	az = bN + (aw-ax*25)*160
	goto w
}
func Fn37791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, T, e, f, aN, g, U, x, V, aO, q, r, y, aP, aQ i
	var aR, aS, aT, aU, aV, aW, W, aX, aY, aZ, a0, X, Y, C, E, a1 i
	var a2, Z, F, G, aa, ab, a3, a4, K, ac, k, L, ad, ae, af, a5 i
	var a6, s, a7, a8, N, ag, ah, a9, ba, bb, ai, O, bc, aj, bd, z i
	var be, ak, bf, bg, bh, bi, A, bj, bk, bl, bm, bn, al, bo, bp, am i
	var l, P, an, ao, ap, bq, br, t, bs, bt, Q, aq, ar, bu, bv, bw i
	var as, R, bx, at, by, au, bz, av, bA, bB, bC, bD, w, bE, bF, bG i
	var bH, bI, aw, bJ, bK, bL, bM, bN, bO, bP, ax, bQ, n, ay, az, bR i
	var bS, bT, bU, bV, aA, bW, bX, aB, bY, bZ, aC, b0, b1, aD, b2, o i
	var aE, aF, aG, S, aH, b3, aI, aJ, aK, aL, b4, b5, b6, b7 d
	var b8, b9, ca, cb, cc, cd j
	_, _ = bI, bN
	aM = m.G0
	c = aM - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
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
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(S, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b3 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b3, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, S)), d(3.141592653589793)) != 0 {
		goto h
	}
	aL = aK
i:
	if base.F64_lt(aL, aI) != 0 {
		x = 1
		goto d
	}
c:
	U = 1
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b4, b5) != 0 {
		x = U
		goto d
	}
	b6 = *D(p.Add(a, v(u(e))+8))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b6, b7) != 0 {
		x = U
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	V = 1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != V {
		goto j
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = V
		goto a
	}
j:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto k
	}
	W = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+W) < u(aY) {
		o = W
		goto a
	}
k:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l1))+12))
	X = 20
	Y = aZ + a0*X
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	a2 = *I(p.Add(a, v(u(l2))+12))
	Z = a1 + a2*X
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = F
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a4
	K = 0
	*I(p.Add(a, v(u(c))+356)) = K
	*I(p.Add(a, v(u(c))+352)) = K
	*I(p.Add(a, v(u(c))+348)) = K
	ac = c + 376
	k = c + 356
	L = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a5 + a6*s
	a7 = *I(p.Add(a, u(ac)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a7 + a8*s + s
	N = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = N + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ag = N
l:
	ah = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, u(ad)))
	if ah == a9 {
		ai = ag
		goto m
	}
	ba = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if ba != 0 {
		goto n
	}
	bb = *I(p.Add(a, u(L)))
	ai = bb
m:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	be = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = be
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
o:
	bf = *I(p.Add(a, v(u(c))+352))
	bg = *I(p.Add(a, v(u(c))+348))
	if bf == bg {
		o = z
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+356))
	bi = Fn29994(m, 0-ab, bh, e, f, r)
	a = m.M
	if bi != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bj = 1
	*B(p.Add(a, v(u(c))+292)) = b(bj)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bk = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bk
	bl = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bl
	bm = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bm
	bn = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bn
	*I(p.Add(a, v(u(c))+264)) = l1
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b8
	al = y + 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b9
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bp
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	P = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bq + br*t
	bs = *I(p.Add(a, u(am)))
	bt = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bs + bt*t + t
	Q = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = Q + t
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	aq = Q
p:
	ar = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, u(an)))
	if ar == bu {
		as = aq
		goto q
	}
	bv = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bv != 0 {
		goto r
	}
	bw = *I(p.Add(a, u(P)))
	as = bw
q:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = F
	bz = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bz
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
s:
	bA = *I(p.Add(a, v(u(c))+248))
	bB = *I(p.Add(a, v(u(c))+244))
	if bA == bB {
		goto f
	}
	bC = *I(p.Add(a, v(u(c))+252))
	bD = Fn29994(m, 0-aa, bC, f, e, r)
	a = m.M
	if bD != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bE = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bE
	bF = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bF
	bG = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bG
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bH
	*I(p.Add(a, v(u(c))+160)) = l2
	ca = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = ca
	cb = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cb
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bI = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aS
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aQ
	bJ = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bJ
	cc = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cc
	bK = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bK
	cd = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cd
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bM = *I(p.Add(a, u(q)))
	bN = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto t
	}
	bP = *I(p.Add(a, u(q)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	bQ = *I(p.Add(a, v(u(q))+4))
	n = bP + (bL - bM)
u:
	if n == bQ {
		goto v
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ay == 2 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if az == 2 {
		goto b
	}
	switch ay + -1 {
	case 0, 2:
		goto g
	default:
	}
	switch az + -1 {
	case 0, 2:
		goto g
	default:
	}
e:
	n = n + 160
	goto u
a:
	m.G0 = c + 384
	return o
h:
	aL = S
	goto i
n:
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = bc + aj
	*I(p.Add(a, u(L))) = O
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bd + aj
	ag = O
	goto l
w:
	o = 0
	goto a
r:
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + 24
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bx + at
	*I(p.Add(a, u(P))) = R
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = by + at
	aq = R
	goto p
f:
	bZ = *I(p.Add(a, v(u(c))+356))
	aC = 24
	*I(p.Add(a, v(u(c))+356)) = bZ + aC
	b0 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+364))
	aD = 1
	*I(p.Add(a, v(u(c))+364)) = b1 + aD
	Fn30113(m, c+332, aD)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b2 + 1
	goto o
t:
	return 0
v:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))))
	if bU != 0 {
		goto w
	}
	bV = *I(p.Add(a, v(u(c))+252))
	aA = 24
	*I(p.Add(a, v(u(c))+252)) = bV + aA
	bW = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bW + aA
	bX = *I(p.Add(a, v(u(c))+260))
	aB = 1
	*I(p.Add(a, v(u(c))+260)) = bX + aB
	Fn30113(m, c+228, aB)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bY + 1
	goto s
b:
	bT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 9, 1))) = b(bT)
	goto e
g:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bR != 0 {
		goto e
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bS != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn39148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, q, R, e, f, r, S, l, s, t, aD, T, aE, aF, aG i
	var aH, aI, aJ, aK, U, aL, aM, aN, aO, V, A, C, W, aP, E, F i
	var G, X, Y, aQ, aR, K, Z, g, L, aa, ab, ac, aS, aT, w, aU i
	var aV, N, ad, ae, aW, aX, aY, af, O, aZ, ag, a0, z, a1, ah, a2 i
	var a3, a4, a5, n, a6, a7, a8, a9, ba, bb, bc, ai, k, P, aj, ak i
	var al, bd, be, Q, bf, bg, am, an, ao, bh, bi, ap, bj, aq, bk, bl i
	var ar, bm, as, bn, bo, bp, bq, x, br, bs, bt, at, bu, bv, au, bw i
	var bx, by, bz, bA, bB, bC, bD, y, bE, av, bF, bG, bH, bI, aw, bJ i
	var bK, bL, bM, ax, bN, bO, bP, bQ, bR, ay, bS, bT, az, bU, bV, aA i
	var bW, bX, aB, bY, o i
	var bZ, b0, b1, b2, b3, b4, b5, b6 d
	var b7, b8 j
	_, _ = bv, bA
	aC = m.G0
	c = aC - 320
	m.G0 = c
	q = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bZ, b0) != 0 {
		r = q
		goto c
	}
	b1 = *D(p.Add(a, u(e)))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b1, b2) != 0 {
		r = q
		goto c
	}
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b4 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b3, b4) != 0 {
		r = q
		goto c
	}
	b5 = *D(p.Add(a, v(u(e))+8))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b5, b6) != 0 {
		r = q
		goto c
	}
	r = 0
c:
	if r != 0 {
		o = q
		goto a
	}
	S = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aD = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aH != S {
		goto f
	}
	aI = *I(p.Add(a, v(u(l1))+64))
	aJ = *I(p.Add(a, v(u(l1))+68))
	if u(aI+1) < u(aJ) {
		o = S
		goto a
	}
f:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aK != 1 {
		goto g
	}
	U = 1
	aL = *I(p.Add(a, v(u(l2))+64))
	aM = *I(p.Add(a, v(u(l2))+68))
	if u(aL+U) < u(aM) {
		o = U
		goto a
	}
g:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+12))
	V = aN + aO*20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = C
	*I(p.Add(a, v(u(c))+312)) = A
	W = *I(p.Add(a, v(u(l2))+16))
	if -1 < W {
		goto h
	}
	E = T + 4
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(c))+308)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+304)) = G
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aR
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aT = *I(p.Add(a, v(u(l1))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aS + aT*w
	aU = *I(p.Add(a, u(Z)))
	aV = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aU + aV*w + w
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + w
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
j:
	ae = *I(p.Add(a, u(g)))
	aW = *I(p.Add(a, u(aa)))
	if ae == aW {
		af = ad
		goto k
	}
	aX = Fn29510(m, Y, ae, l1+w, f, t)
	a = m.M
	if aX != 0 {
		goto l
	}
	aY = *I(p.Add(a, u(L)))
	af = aY
k:
	*I(p.Add(a, u(g))) = af
	z = 1
	*B(p.Add(a, v(u(c))+280)) = b(z)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	a1 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a1
	Fn29670(m, c+268, z)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	a2 = *I(p.Add(a, v(u(c))+288))
	a3 = *I(p.Add(a, v(u(c))+284))
	if a2 == a3 {
		o = z
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+292))
	a5 = Fn29510(m, 0-Y, a4, e, f, t)
	a = m.M
	if a5 != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+264)) = b(n)
	a6 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a6)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a7 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a7
	a8 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a8
	a9 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a9
	ba = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = ba
	*I(p.Add(a, v(u(c))+232)) = l1
	bb = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = bc
	*I(p.Add(a, v(u(c))+220)) = n
	*I(p.Add(a, v(u(c))+216)) = n
	*I(p.Add(a, v(u(c))+212)) = n
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	be = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bd + (n-be)*Q
	bf = *I(p.Add(a, u(ai)))
	bg = *I(p.Add(a, v(u(l2))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bf + (n-bg)*Q + am
	an = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
n:
	ao = *I(p.Add(a, u(k)))
	bh = *I(p.Add(a, u(aj)))
	if ao == bh {
		goto d
	}
	bi = Fn29510(m, X, ao+-24, l2+Q, e, t)
	a = m.M
	if bi == 0 {
		goto d
	}
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + -24
	*I(p.Add(a, u(P))) = ap
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bj + aq
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bk + aq
	goto n
a:
	m.G0 = c + 320
	return o
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	E = aP + W*24
	goto i
l:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aZ + ag
	*I(p.Add(a, u(L))) = O
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = a0 + ag
	ad = O
	goto j
o:
	o = 0
	goto a
p:
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = G
	bm = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bm
	Fn30981(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bn = *I(p.Add(a, v(u(c))+216))
	bo = *I(p.Add(a, v(u(c))+212))
	if bn == bo {
		goto e
	}
	bp = *I(p.Add(a, v(u(c))+220))
	bq = Fn29510(m, 0-X, bp+-24, f, e, t)
	a = m.M
	if bq != 0 {
		goto e
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = G
	br = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	bt = *I(p.Add(a, v(u(c))+216))
	at = -24
	*I(p.Add(a, v(u(c))+172)) = bt + at
	bu = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bu + at
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bv = Fn29511(m, c+32)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+36)) = aG
	*I(p.Add(a, v(u(c))+116)) = au
	*I(p.Add(a, v(u(c))+100)) = aE
	bw = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bw
	b7 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b7
	bx = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bx
	b8 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bz = *I(p.Add(a, u(s)))
	bA = Fn38801(m, c+232, c+160, c, aD, t, s)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto r
	}
	bC = *I(p.Add(a, u(s)))
	bD = *I(p.Add(a, v(u(s))+4))
	y = bC + (by - bz)
s:
	if y == bD {
		goto t
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bE + -1 {
	case 0, 2:
		goto u
	case 1:
		goto v
	case 3:
		goto w
	default:
	}
b:
	y = y + 160
	goto s
d:
	bl = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bl
	goto p
e:
	bV = *I(p.Add(a, v(u(c))+292))
	aA = 24
	*I(p.Add(a, v(u(c))+292)) = bV + aA
	bW = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bW + aA
	bX = *I(p.Add(a, v(u(c))+300))
	aB = 1
	*I(p.Add(a, v(u(c))+300)) = bX + aB
	Fn29670(m, c+268, aB)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bY + 1
	goto m
r:
	return 0
t:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 9, 1))))
	if bQ != 0 {
		goto o
	}
	bR = *I(p.Add(a, v(u(c))+220))
	ay = -24
	*I(p.Add(a, v(u(c))+220)) = bR + ay
	bS = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bS + ay
	bT = *I(p.Add(a, v(u(c))+228))
	az = 1
	*I(p.Add(a, v(u(c))+228)) = bT + az
	Fn30981(m, c+196, az)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bU + 1
	goto q
u:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	if bM != 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 3, 1))))
	if 245 < u((bN+-58)&255) {
		goto b
	}
	bO = 48
	*B(p.Add(a, v(u(ax))+3)) = b(bO)
	goto b
w:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 3, 1))))
	if 246 < u((bJ+-58)&255) {
		goto x
	}
	bK = 49
	*B(p.Add(a, v(u(aw))+3)) = b(bK)
x:
	bL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(bL)
	goto b
v:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	bG = *I(p.Add(a, v(u(av))+28))
	if bF != bG {
		goto b
	}
	bH = *I(p.Add(a, u(l)))
	bI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 9, 1))) = b(bI)
	goto b
}
func Fn39306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, T, e, f, aO, g, U, w, V, x, q, r, y, W, aP i
	var X, aQ, aR, aS, aT, aU, Y, aV, aW, C, E, Z, aX, F, G, K i
	var aa, ab, aY, aZ, L, ac, k, N, ad, ae, af, a0, a1, s, a2, a3 i
	var O, ag, ah, a4, a5, a6, ai, P, a7, aj, a8, z, a9, ak, ba, bb i
	var bc, bd, n, be, bf, bg, bh, bi, al, bj, bk, am, l, Q, an, ao i
	var ap, bl, bm, R, bn, bo, aq, ar, as, bp, bq, at, br, au, bs, bt i
	var av, bu, aw, bv, bw, bx, by, t, bz, bA, bB, ax, bC, bD, ay, bE i
	var bF, bG, bH, bI, bJ, bK, bL, A, bM, az, bN, bO, aA, bP, bQ, bR i
	var bS, bT, bU, aB, bV, bW, aC, bX, bY, aD, bZ, b0, aE, b1, o i
	var aF, aG, aH, S, aI, b2, aJ, aK, aL, aM, b3, b4, b5, b6 d
	var b7, b8, b9, ca, cb, cc j
	_, _ = bD, bI
	aN = m.G0
	c = aN - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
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
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(S, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b2 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b2, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aM = aL
h:
	if base.F64_lt(aM, aJ) != 0 {
		w = 1
		goto d
	}
c:
	U = 1
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b3, b4) != 0 {
		w = U
		goto d
	}
	b5 = *D(p.Add(a, v(u(e))+8))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b5, b6) != 0 {
		w = U
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		o = 1
		goto a
	}
	V = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != V {
		goto i
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		o = V
		goto a
	}
i:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto j
	}
	Y = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+Y) < u(aW) {
		o = Y
		goto a
	}
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto k
	}
	F = W + 4
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = K
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = aZ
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
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a0 + a1*s
	a2 = *I(p.Add(a, u(ac)))
	a3 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a2 + a3*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a4 = *I(p.Add(a, u(ad)))
	if ah == a4 {
		ai = ag
		goto n
	}
	a5 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a5 != 0 {
		goto o
	}
	a6 = *I(p.Add(a, u(N)))
	ai = a6
n:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	a9 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = a9
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	ba = *I(p.Add(a, v(u(c))+352))
	bb = *I(p.Add(a, v(u(c))+348))
	if ba == bb {
		o = z
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+356))
	bd = Fn29994(m, 0-ab, bc, e, f, r)
	a = m.M
	if bd != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+296)) = b(n)
	be = 1
	*B(p.Add(a, v(u(c))+292)) = b(be)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bf = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bf
	bg = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bg
	bh = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bh
	bi = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bi
	*I(p.Add(a, v(u(c))+264)) = l1
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b7
	al = y + 8
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b8
	bj = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bk
	*I(p.Add(a, v(u(c))+252)) = n
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = n
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bm = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bl + (n-bm)*R
	bn = *I(p.Add(a, u(am)))
	bo = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bn + (n-bo)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bp = *I(p.Add(a, u(an)))
	if as == bp {
		goto e
	}
	bq = Fn29994(m, aa, as+-24, l2+R, e, r)
	a = m.M
	if bq == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = br + au
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bs + au
	goto q
a:
	m.G0 = c + 384
	return o
g:
	aM = S
	goto h
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = aX + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a7 + aj
	*I(p.Add(a, u(N))) = P
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a8 + aj
	ag = P
	goto m
r:
	o = 0
	goto a
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	bu = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bu
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bv = *I(p.Add(a, v(u(c))+248))
	bw = *I(p.Add(a, v(u(c))+244))
	if bv == bw {
		goto f
	}
	bx = *I(p.Add(a, v(u(c))+252))
	by = Fn29994(m, 0-aa, bx+-24, f, e, r)
	a = m.M
	if by != 0 {
		goto f
	}
	t = 0
	*B(p.Add(a, v(u(c))+192)) = b(t)
	*B(p.Add(a, v(u(c))+188)) = b(t)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bz = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bz
	bA = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bA
	bB = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bB + ax
	bC = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bC + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	b9 = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = b9
	ca = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ca
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bD = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aQ
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aP
	bE = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bE
	cb = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cb
	bF = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bF
	cc = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cc
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bH = *I(p.Add(a, u(q)))
	bI = Fn39051(m, c+264, c+160, c, y, r, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto u
	}
	bK = *I(p.Add(a, u(q)))
	bL = *I(p.Add(a, v(u(q))+4))
	A = bK + (bG - bH)
v:
	if A == bL {
		goto w
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(A+32)), 0, 4)))
	switch bM + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	A = A + 160
	goto v
e:
	bt = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bt
	goto s
f:
	bY = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bZ + aD
	b0 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b0 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b1 + 1
	goto p
u:
	return 0
w:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 9, 1))))
	if bT != 0 {
		goto r
	}
	bU = *I(p.Add(a, v(u(c))+252))
	aB = -24
	*I(p.Add(a, v(u(c))+252)) = bU + aB
	bV = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bV + aB
	bW = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bW + aC
	Fn30283(m, c+228, aC)
	a = m.M
	bX = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bX + 1
	goto t
y:
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bR)
	goto b
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bO = *I(p.Add(a, v(u(az))+28))
	if bN != bO {
		goto b
	}
	aA = *I(p.Add(a, u(x)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bP+-58)&255) {
		goto b
	}
	bQ = 49
	*B(p.Add(a, u(aA))) = b(bQ)
	goto b
}
func Fn39334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, o, R, e, f, q, S, y, r, s, aD, T, aE, U, aF i
	var aG, aH, aI, aJ, V, aK, aL, W, aM, C, E, F, X, aN, G, K i
	var L, Y, Z, aO, aP, t, aa, g, N, ab, ac, ad, aQ, aR, O, aS i
	var aT, ae, af, ag, aU, aV, ah, aW, ai, aX, aY, z, aZ, aj, a0, a1 i
	var a2, a3, l, a4, a5, a6, a7, A, a8, a9, ba, ak, k, P, al, am i
	var an, bb, bc, Q, bd, be, ao, ap, bf, bg, aq, bh, ar, bi, bj, as i
	var bk, at, bl, bm, bn, bo, w, bp, bq, br, au, bs, bt, av, bu, bv i
	var bw, bx, by, bz, bA, bB, x, bC, aw, bD, bE, bF, bG, bH, ax, bI i
	var bJ, bK, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, bS, aB, bT, n i
	var bU, bV, bW, bX, bY, bZ, b0, b1 d
	var b2, b3 j
	_, _ = bt, by
	aC = m.G0
	c = aC - 304
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bU, bV) != 0 {
		q = o
		goto b
	}
	bW = *D(p.Add(a, u(e)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bW, bX) != 0 {
		q = o
		goto b
	}
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bZ = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bY, bZ) != 0 {
		q = o
		goto b
	}
	b0 = *D(p.Add(a, v(u(e))+8))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b0, b1) != 0 {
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
	T = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != S {
		goto h
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = S
		goto a
	}
h:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto i
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
i:
	W = *I(p.Add(a, v(u(l1))+16))
	if -1 < W {
		goto j
	}
	C = U + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto l
	}
	G = T + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + (t-aR)*O
	aS = *I(p.Add(a, u(aa)))
	aT = *I(p.Add(a, v(u(l1))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aS + (t-aT)*O + ae
	af = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = af
n:
	ag = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(ab)))
	if ag == aU {
		goto d
	}
	aV = Fn29510(m, Z, ag+-24, l1+O, f, s)
	a = m.M
	if aV == 0 {
		goto d
	}
	ah = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ah + -24
	*I(p.Add(a, u(N))) = ah
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = aW + ai
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = aX + ai
	goto n
a:
	m.G0 = c + 304
	return n
j:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	C = aM + W*24
	goto k
l:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	G = aN + X*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	aZ = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = aZ
	Fn30981(m, c+252, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = aj
	*I(p.Add(a, v(u(c))+272)) = aj + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a0 = *I(p.Add(a, v(u(c))+272))
	a1 = *I(p.Add(a, v(u(c))+268))
	if a0 == a1 {
		n = z
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+276))
	a3 = Fn29510(m, 0-Z, a2+-24, e, f, s)
	a = m.M
	if a3 != 0 {
		n = z
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+248)) = b(l)
	a4 = 1
	*B(p.Add(a, v(u(c))+244)) = b(a4)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	a5 = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = a5
	a6 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = a6
	*I(p.Add(a, v(u(c))+216)) = l1
	a7 = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = a7 + A
	a8 = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = a8 + A
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = ba
	*I(p.Add(a, v(u(c))+204)) = l
	*I(p.Add(a, v(u(c))+200)) = l
	*I(p.Add(a, v(u(c))+196)) = l
	ak = c + 288
	k = c + 204
	P = c + 200
	al = c + 196
	am = c + 212
	an = c + 208
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + (l-bc)*Q
	bd = *I(p.Add(a, u(ak)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bd + (l-be)*Q + A
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
q:
	ap = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(al)))
	if ap == bf {
		goto e
	}
	bg = Fn29510(m, Y, ap+-24, l2+Q, e, s)
	a = m.M
	if bg == 0 {
		goto e
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bh + ar
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bi + ar
	goto q
d:
	aY = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = aY
	goto o
r:
	n = 0
	goto a
s:
	as = 1
	*B(p.Add(a, v(u(c))+192)) = b(as)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bk = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bk
	Fn30981(m, c+180, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = at
	*I(p.Add(a, v(u(c))+200)) = at + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bl = *I(p.Add(a, v(u(c))+200))
	bm = *I(p.Add(a, v(u(c))+196))
	if bl == bm {
		goto f
	}
	bn = *I(p.Add(a, v(u(c))+204))
	bo = Fn29510(m, 0-Y, bn+-24, f, e, s)
	a = m.M
	if bo != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bp = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bp
	bq = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bq
	br = *I(p.Add(a, v(u(c))+200))
	au = -24
	*I(p.Add(a, v(u(c))+156)) = br + au
	bs = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bs + au
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bt = Fn35543(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+108)) = av
	*I(p.Add(a, v(u(c))+92)) = aE
	bu = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bu
	b2 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b2
	bv = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bv
	b3 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = b3
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn37211(m, c+216, c+144, c, aD, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto u
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	x = bA + (bw - bx)
v:
	if x == bB {
		goto w
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bC + -3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
c:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bH != 4 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if 247 < u((bI+-58)&255) {
		goto g
	}
	bJ = 50
	*B(p.Add(a, u(ax))) = b(bJ)
g:
	x = x + 144
	goto v
e:
	bj = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bj
	goto s
f:
	bQ = *I(p.Add(a, v(u(c))+276))
	aA = -24
	*I(p.Add(a, v(u(c))+276)) = bQ + aA
	bR = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bR + aA
	bS = *I(p.Add(a, v(u(c))+284))
	aB = 1
	*I(p.Add(a, v(u(c))+284)) = bS + aB
	Fn30981(m, c+252, aB)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bT + 1
	goto p
u:
	return 0
w:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 9, 1))))
	if bL != 0 {
		goto r
	}
	bM = *I(p.Add(a, v(u(c))+204))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bM + ay
	bN = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = bN + ay
	bO = *I(p.Add(a, v(u(c))+212))
	az = 1
	*I(p.Add(a, v(u(c))+212)) = bO + az
	Fn30981(m, c+180, az)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bP + 1
	goto t
x:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 9, 1))) = b(bG)
	goto c
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 247 < u((bD+-58)&255) {
		goto c
	}
	bE = 50
	*B(p.Add(a, u(aw))) = b(bE)
	goto c
}
func Fn40404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, c, T, e, f, aW, g, U, x, V, aX, W, q, y, aY, aZ i
	var a0, a1, a2, a3, a4, a5, X, a6, a7, a8, a9, Y, Z, ba, E, F i
	var G, bb, bc, aa, ab, bd, K, L, N, ac, ad, be, bf, r, ae, k i
	var O, af, ag, ah, bg, bh, P, bi, bj, ai, aj, ak, bk, bl, al, bm i
	var am, bn, bo, z, bp, an, bq, br, bs, bt, n, bu, bv, bw, bx, A i
	var by, ao, bz, bA, ap, l, Q, aq, ar, as, bB, bC, R, bD, bE, at i
	var au, bF, bG, av, bH, aw, bI, bJ, ax, bK, ay, bL, bM, bN, bO, s i
	var bP, bQ, bR, az, bS, t, bT, aA, bU, bV, bW, aB, w, bX, bY, aC i
	var C, bZ, aD, b0, b1, aE, aF, aG, b2, b3, aH, aI, b4, b5, aJ, b6 i
	var b7, aK, b8, b9, aL, ca, cb, aM, cc, o i
	var aN, aO, aP, S, aQ, cd, aR, aS, aT, aU, ce, cf, cg, ch d
	var ci, cj, ck, cl, cm, cn, co, cp, cq j
	_, _ = bT, bZ
	aV = m.G0
	c = aV - 400
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aW = m.G0
	g = aW - 16
	m.G0 = g
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aN
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aP
	if base.F64_lt(base.F64_sub(aO, aN), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aQ = base.F64_sub(S, aP)
	if base.F64_lt(aQ, d(6.283185307179586)) == 0 {
		goto b
	}
	cd = Fn29993(m, g+8, g)
	a = m.M
	aR = *D(p.Add(a, v(u(g))+8))
	aS = base.F64_add(cd, aR)
	if base.F64_gt(aS, aO) == 0 {
		goto b
	}
	aT = base.F64_add(aQ, base.F64_add(aS, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aT, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aU = aT
h:
	if base.F64_lt(aU, aR) != 0 {
		x = 1
		goto c
	}
b:
	U = 1
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ce, cf) != 0 {
		x = U
		goto c
	}
	cg = *D(p.Add(a, v(u(e))+8))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cg, ch) != 0 {
		x = U
		goto c
	}
	x = 0
c:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	V = 1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	W = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aY = *I(p.Add(a, v(u(l0))+12))
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = *I(p.Add(a, v(u(l0))+4))
	a1 = *I(p.Add(a, u(l0)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if a2 != V {
		goto i
	}
	a3 = *I(p.Add(a, v(u(l1))+64))
	a4 = *I(p.Add(a, v(u(l1))+68))
	if u(a3+1) < u(a4) {
		o = V
		goto a
	}
i:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a5 != 1 {
		goto j
	}
	X = 1
	a6 = *I(p.Add(a, v(u(l2))+64))
	a7 = *I(p.Add(a, v(u(l2))+68))
	if u(a6+X) < u(a7) {
		o = X
		goto a
	}
j:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a9 = *I(p.Add(a, v(u(l1))+12))
	Y = a8 + a9*44
	Z = *I(p.Add(a, v(u(l1))+16))
	if -1 < Z {
		goto k
	}
	E = Y + 4
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+392)) = G
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	bc = *I(p.Add(a, v(u(l2))+12))
	aa = bb + bc*44
	ab = *I(p.Add(a, v(u(l2))+16))
	if -1 < ab {
		goto m
	}
	K = aa + 4
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = N
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, u(l1)))
	be = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = be
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = bf
	r = 0
	*I(p.Add(a, v(u(c))+372)) = r
	*I(p.Add(a, v(u(c))+368)) = r
	*I(p.Add(a, v(u(c))+364)) = r
	ae = c + 392
	k = c + 372
	O = c + 368
	af = c + 364
	ag = c + 380
	ah = c + 376
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bh = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bg + (r-bh)*P
	bi = *I(p.Add(a, u(ae)))
	bj = *I(p.Add(a, v(u(l1))+60))
	ai = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = bi + (r-bj)*P + ai
	aj = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aj + ai
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aj
o:
	ak = *I(p.Add(a, u(k)))
	bk = *I(p.Add(a, u(af)))
	if ak == bk {
		goto d
	}
	bl = Fn29994(m, ad, ak+-24, l1+P, f, q)
	a = m.M
	if bl == 0 {
		goto d
	}
	al = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = al + -24
	*I(p.Add(a, u(O))) = al
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	am = 1
	*I(p.Add(a, u(ag))) = bm + am
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = bn + am
	goto o
a:
	m.G0 = c + 400
	return o
g:
	aU = S
	goto h
k:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	E = ba + Z*24
	goto l
m:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	K = bd + ab*24
	goto n
p:
	z = 1
	*B(p.Add(a, v(u(c))+360)) = b(z)
	*I(p.Add(a, v(u(c))+356)) = F
	*I(p.Add(a, v(u(c))+352)) = G
	bp = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bp
	Fn30283(m, c+348, z)
	a = m.M
	an = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = an
	*I(p.Add(a, v(u(c))+368)) = an + -24
	Fn30283(m, c+348, 1)
	a = m.M
q:
	bq = *I(p.Add(a, v(u(c))+368))
	br = *I(p.Add(a, v(u(c))+364))
	if bq == br {
		o = z
		goto a
	}
	bs = *I(p.Add(a, v(u(c))+372))
	bt = Fn29994(m, 0-ad, bs+-24, e, f, q)
	a = m.M
	if bt != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+312)) = b(n)
	bu = 1
	*B(p.Add(a, v(u(c))+308)) = b(bu)
	*I(p.Add(a, v(u(c))+304)) = F
	*I(p.Add(a, v(u(c))+300)) = G
	bv = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bv
	bw = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bw
	*I(p.Add(a, v(u(c))+280)) = l1
	bx = *I(p.Add(a, v(u(c))+368))
	A = -24
	*I(p.Add(a, v(u(c))+292)) = bx + A
	by = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = by + A
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ci
	ao = y + 8
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cj
	bz = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bz
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bA
	*I(p.Add(a, v(u(c))+268)) = n
	*I(p.Add(a, v(u(c))+264)) = n
	*I(p.Add(a, v(u(c))+260)) = n
	ap = c + 384
	l = c + 268
	Q = c + 264
	aq = c + 260
	ar = c + 276
	as = c + 272
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bC = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bB + (n-bC)*R
	bD = *I(p.Add(a, u(ap)))
	bE = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = bD + (n-bE)*R + A
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + A
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = at
r:
	au = *I(p.Add(a, u(l)))
	bF = *I(p.Add(a, u(aq)))
	if au == bF {
		goto e
	}
	bG = Fn29994(m, ac, au+-24, l2+R, e, q)
	a = m.M
	if bG == 0 {
		goto e
	}
	av = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = av + -24
	*I(p.Add(a, u(Q))) = av
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	aw = 1
	*I(p.Add(a, u(ar))) = bH + aw
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(as))) = bI + aw
	goto r
d:
	bo = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bo
	goto p
s:
	o = 0
	goto a
t:
	ax = 1
	*B(p.Add(a, v(u(c))+256)) = b(ax)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = N
	bK = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bK
	Fn30283(m, c+244, ax)
	a = m.M
	ay = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = ay
	*I(p.Add(a, v(u(c))+264)) = ay + -24
	Fn30283(m, c+244, 1)
	a = m.M
u:
	bL = *I(p.Add(a, v(u(c))+264))
	bM = *I(p.Add(a, v(u(c))+260))
	if bL == bM {
		goto f
	}
	bN = *I(p.Add(a, v(u(c))+268))
	bO = Fn29994(m, 0-ac, bN+-24, f, e, q)
	a = m.M
	if bO != 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, v(u(c))+208)) = b(s)
	*B(p.Add(a, v(u(c))+204)) = b(s)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = N
	bP = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bP
	bQ = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bQ
	bR = *I(p.Add(a, v(u(c))+264))
	az = -24
	*I(p.Add(a, v(u(c))+188)) = bR + az
	bS = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bS + az
	*I(p.Add(a, v(u(c))+176)) = l2
	ck = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ck
	cl = *J(p.Add(a, u(ao)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cl
	t = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 2))) = h(s)
	*I(p.Add(a, v(u(t))+24)) = -1
	*B(p.Add(a, v(u(t))+20)) = b(s)
	*I(p.Add(a, v(u(t))+16)) = s
	bT = Fn30236(m, c+64)
	a = m.M
	aA = -1
	*I(p.Add(a, v(u(c))+84)) = aA
	*I(p.Add(a, v(u(c))+68)) = a1
	*I(p.Add(a, v(u(c))+140)) = aA
	*I(p.Add(a, v(u(c))+124)) = aZ
	bU = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = bU
	cm = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = cm
	bV = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+136)) = bV
	cn = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = cn
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aB = c + 8
	w = Fn40948(m, c+280, c+176, t, y, q, W)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto v
	}
	bY = m.G0
	aC = 16
	C = bY - aC
	m.G0 = C
	Fn35917(m, C+8, w)
	a = m.M
	co = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = co
	bZ = Fn35918(m, aB, bW)
	a = m.M
	m.G0 = C + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aE = b0 + b1
	aF = base.I32_div_u_s(aE, i(28))
	aG = aD + aF<<2
	b2 = *I(p.Add(a, v(u(w))+8))
	if b2 != aD {
		goto w
	}
	aH = 0
x:
	*I(p.Add(a, v(u(c))+4)) = aH
	*I(p.Add(a, u(c))) = aG
	cp = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = cp
	cq = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = cq
	aI = Fn35916(m, c+16)
	a = m.M
	if aI == 0 {
		goto y
	}
	b4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))) = b(b4)
y:
	if aI != 0 {
		goto s
	}
	b5 = *I(p.Add(a, v(u(c))+268))
	aJ = -24
	*I(p.Add(a, v(u(c))+268)) = b5 + aJ
	b6 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b6 + aJ
	b7 = *I(p.Add(a, v(u(c))+276))
	aK = 1
	*I(p.Add(a, v(u(c))+276)) = b7 + aK
	Fn30283(m, c+244, aK)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b8 + 1
	goto u
e:
	bJ = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bJ
	goto t
f:
	b9 = *I(p.Add(a, v(u(c))+372))
	aL = -24
	*I(p.Add(a, v(u(c))+372)) = b9 + aL
	ca = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = ca + aL
	cb = *I(p.Add(a, v(u(c))+380))
	aM = 1
	*I(p.Add(a, v(u(c))+380)) = cb + aM
	Fn30283(m, c+348, aM)
	a = m.M
	cc = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = cc + 1
	goto q
v:
	return 0
w:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = b3 + (aE-aF*28)*144
	goto x
}
func Fn40860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, b3, c, S, s, b4, aY, b5, b6, aZ, b7, b8, b9, a0, a1, a2 i
	var ca, a3, a4, a5, a6, cb, K, T, a7, a8, e, q, g, f, cc, cd i
	var ce, cf, cg, a9, ba, bb, ch, ci, bc, bd, be, cj, bf, bg, ck, bh i
	var bi, bj, bk, L, bl, cl, bm, bn, ao, t, U, cm, cn, co, cp, cq i
	var bo, bp, bq, cr, br, cs, bs, V, ct, k, cu, bt, bu, ap, bv, cv i
	var cw, cx, cy, cz, aq, ar, as, cA, w, cB, cC, cD, cE, W, bw, X i
	var at, au, av, cF, x, cG, cH, cI, cJ, Y, bx, Z, aw, cK, l, cL i
	var by, bz, ax, bA, cM, cN, cO, cP, cQ, ay, az, cR, y, cS, cT, cU i
	var cV, aa, ab, bB, ac, aA, aB, cW, z, cX, cY, cZ, c0, N, aC, ad i
	var bC, aD, O, c1, c2, A, c3, bD, c4, c5, bE, bF, c6, c7, c8, ae i
	var aE, c9, da, db, dc, dd, de, df, dg, aF, bG, dh, bH, bI, af, di i
	var n, dj, bJ, bK, aG, bL, dk, dl, dm, dn, do, aH, aI, aJ, dp, C i
	var dq, dr, ds, dt, ag, bM, ah, aK, aL, aM, du, E, dv, dw, dx, dy i
	var ai, bN, aj, aN, dz, o, dA, bO, bP, aO, bQ, dB, dC, dD, dE, dF i
	var aP, aQ, dG, F, dH, dI, dJ, dK, ak, al, bR, am, aR, aS, dL, G i
	var dM, dN, dO, dP, P, aT, aU, an, Q, dQ, dR, r, aV, dS, dT, dU i
	var dV, bS, dW, bT, dX, dY, bU, aW, bV, bW, bX, H, dZ, bY, bZ, b0 i
	var d0, h, b1, b2 i
	var aX, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef j
	var eg, eh, ei, ej, ek j
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA d
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ d
	R = 0
	b3 = m.G0
	c = b3 - 224
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if S == R {
		h = R
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 1))))
	if b4 != 1 {
		goto E
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b5 = *I(p.Add(a, v(u(s))+56))
	if aY == b5 {
		goto F
	}
E:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 81, 1))))
	if b6 != 1 {
		h = R
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b7 = *I(p.Add(a, v(u(s))+60))
	if aZ+1 < b7 {
		h = R
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a3 = aZ
	a4 = l0 + 8
	a5 = b8
	a6 = b9
G:
	cb = *I(p.Add(a, v(u(s))+60))
	K = base.B2i32(cb <= a3+1)
	T = a4
	a7 = a5
	a8 = a6
H:
	e = c + 200
	q = l3 + 56
	aX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aX
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	f = *I(p.Add(a, v(u(q))+188))
	cc = *I(p.Add(a, v(u(q))+164))
	cd = *I(p.Add(a, v(u(q))+168))
	if cc|cd != 0 {
		goto I
	}
	ce = *I(p.Add(a, u(q)))
	if ce != 2 {
		goto J
	}
	*I(p.Add(a, u(e))) = 2
	cf = i(*B(p.Add(a, v(u(q))+153)))
	if cf != 0 {
		goto K
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	cg = Fn29628(m, f, K)
	a = m.M
	a9 = 1
	if g == a9 {
		goto L
	}
	ba = a9
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = ba
	*I(p.Add(a, v(u(e))+12)) = cg
	bb = l3 + 64
	ch = Fn30018(m, a8, bb)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(ch)
	ci = Fn30018(m, a7, bb)
	a = m.M
	bc = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != bc))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != bc))
	*B(p.Add(a, v(u(e))+10)) = b(ci)
d:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	t = 0
	U = *I(p.Add(a, u(l0)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 80, 1))))
	if cm != 1 {
		goto e
	}
	cn = *I(p.Add(a, v(u(l0))+4))
	co = *I(p.Add(a, v(u(U))+56))
	if cn != co {
		goto e
	}
	cp = i(*B(p.Add(a, v(u(e))+8)))
	if cp&1 == 0 {
		goto e
	}
	cq = i(*B(p.Add(a, v(u(e))+10)))
	if cq&1 != 0 {
		ae = U
		aE = 0
		goto n
	}
	base.MemoryCopy(m, c+40, l2, i(160))
	bo = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = bo
	bp = 1
	*I(p.Add(a, v(u(c))+128)) = bp
	if ao&bp == bo {
		goto N
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	bq = 4
	*I(p.Add(a, v(u(c))+72)) = bq
	cr = i(*B(p.Add(a, v(u(e))+11)))
	if cr != 0 {
		goto O
	}
	br = bq
P:
	*I(p.Add(a, v(u(c))+56)) = br
Q:
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d3
	bF = 104
	d4 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bF)), 0, 8))) = d4
	b1 = 112
	d5 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b1)), 0, 8))) = d5
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = d6
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(l3+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = d7
	c6 = 0
	*B(p.Add(a, v(u(c))+132)) = b(c6)
	d8 = *J(p.Add(a, v(u(l3))+64))
	*J(p.Add(a, v(u(c))+40)) = d8
	d9 = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+96)) = d9
	ea = *J(p.Add(a, v(u(l3))+120))
	*J(p.Add(a, v(u(c))+160)) = ea
	Fn35744(m, l4, c+40)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto o
	}
	c8 = *I(p.Add(a, u(l0)))
	ae = c8
	aE = 1
n:
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 81, 1))))
	if c9 != 1 {
		h = t
		goto a
	}
	da = *I(p.Add(a, v(u(l0))+4))
	db = *I(p.Add(a, v(u(ae))+60))
	if da+1 < db {
		h = t
		goto a
	}
	if S == 1 {
		goto R
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if dc != 1 {
		h = t
		goto a
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if dd&1 == 0 {
		goto p
	}
	h = t
a:
	m.G0 = c + 224
	return h
F:
	a0 = l0 + 8
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 81, 1))))
	if ca != 1 {
		K = 0
		T = a0
		a7 = a1
		a8 = a2
		goto H
	}
	a3 = aY
	a4 = a0
	a5 = a1
	a6 = a2
	goto G
I:
	L = 1
	*I(p.Add(a, v(u(e))+4)) = L
	bl = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == bl))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == bl))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == L))
	cl = base.B2i32(f == L)
	*B(p.Add(a, v(u(e))+9)) = b(cl)
	if f == L {
		goto S
	}
	bm = L
T:
	if K != 0 {
		goto U
	}
	bn = 1
V:
	*I(p.Add(a, u(e))) = bn
	goto d
J:
	ck = Fn29628(m, f, K)
	a = m.M
	bh = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == bh))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == bh))
	*I(p.Add(a, u(e))) = ck
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == bi))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == bi))
	bj = 1
	if g == bj {
		goto W
	}
	bk = bj
X:
	*I(p.Add(a, v(u(e))+4)) = bk
	goto d
K:
	bd = 1
	if g == bd {
		goto Y
	}
	be = bd
Z:
	*I(p.Add(a, v(u(e))+4)) = be
	cj = Fn29628(m, f, K)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = cj
	bf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != bf))
	bg = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != bg))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != bg))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != bf))
	goto d
L:
	ba = 3
	goto M
Y:
	be = 3
	goto Z
W:
	bk = 3
	goto X
S:
	bm = 3
	goto T
U:
	bn = bm
	goto V
e:
	ae = U
	aE = 0
	goto n
N:
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = d1
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = d2
	cs = i(*B(p.Add(a, v(u(e))+11)))
	if cs != 1 {
		goto aa
	}
	bs = c + 24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ct = m.G0
	k = ct - 32
	m.G0 = k
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cu != 0 {
		goto q
	}
	bt = *I(p.Add(a, v(u(l1))+12))
	el = *D(p.Add(a, base.MemoryEA(m, v(u(bt)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = el
	em = *D(p.Add(a, v(u(bt))+8))
	*D(p.Add(a, v(u(k))+16)) = em
	bu = l1 + 16
	ap = 0
ab:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	en = *D(p.Add(a, base.MemoryEA(m, v(u(bv+-8)), 0, 8)))
	*D(p.Add(a, v(u(k))+8)) = en
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(bv+-16)), 0, 8)))
	*D(p.Add(a, u(k))) = eo
	cv = Fn30112(m, k+16, k)
	a = m.M
	if cv == 0 {
		goto r
	}
	cw = *I(p.Add(a, u(l1)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 68, 4)))
	if u(cx) <= u(ap) {
		goto r
	}
	Fn30232(m, bu)
	a = m.M
	ap = ap + 1
	goto ab
O:
	br = 3
	goto P
s:
	O = c + 16
	if aC != 0 {
		goto t
	}
	if ad != aD {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 17179869188
b:
	c1 = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+72)) = c1
	c2 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+136)) = c2
	*I(p.Add(a, v(u(c))+12)) = bC
	A = c + 40
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4))) = c3
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	c4 = base.B2i32(bD != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 92, 1))) = b(c4)
	if bD != 3 {
		goto ac
	}
	*I(p.Add(a, v(u(A))+32)) = 4
ac:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 96, 4)))
	switch c5 + -2 {
	case 0:
		goto ad
	case 1:
		bE = 4
		goto u
	default:
	}
ae:
	goto Q
aa:
	ab = 0
	bB = c + 24
	ac = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cW = m.G0
	z = cW - 16
	m.G0 = z
	cX = Fn29296(m, aB, ac)
	a = m.M
	if cX != 0 {
		N = ab
		goto f
	}
	cY = Fn29296(m, aB, aA)
	a = m.M
	if cY != 0 {
		N = ab
		goto f
	}
	cZ = Fn29296(m, ac, aA)
	a = m.M
	if cZ != 0 {
		N = ab
		goto f
	}
	ez = Fn40739(m, ac, aB, bB)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = ez
	eA = Fn40739(m, ac, aA, bB)
	a = m.M
	*D(p.Add(a, u(z))) = eA
	c0 = Fn30049(m, z+8, z)
	a = m.M
	N = c0
f:
	m.G0 = z + 16
	aC = N
	ad = N
	bC = 4
	aD = ab
	goto s
af:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	as = 0
	cA = m.G0
	w = cA - 16
	m.G0 = w
	cB = Fn29296(m, ar, V)
	a = m.M
	if cB != 0 {
		W = as
		goto g
	}
	cC = Fn29296(m, ar, aq)
	a = m.M
	if cC != 0 {
		W = as
		goto g
	}
	cD = Fn29296(m, V, aq)
	a = m.M
	if cD != 0 {
		W = as
		goto g
	}
	ep = Fn40739(m, V, ar, bs)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = ep
	eq = Fn40739(m, V, aq, bs)
	a = m.M
	*D(p.Add(a, u(w))) = eq
	cE = Fn30049(m, w+8, w)
	a = m.M
	W = cE
g:
	m.G0 = w + 16
	bw = c + 24
	X = *I(p.Add(a, v(u(l1))+8))
	at = *I(p.Add(a, v(u(l1))+12))
	au = *I(p.Add(a, v(u(l0))+12))
	av = 0
	cF = m.G0
	x = cF - 16
	m.G0 = x
	cG = Fn29296(m, au, X)
	a = m.M
	if cG != 0 {
		Y = av
		goto h
	}
	cH = Fn29296(m, au, at)
	a = m.M
	if cH != 0 {
		Y = av
		goto h
	}
	cI = Fn29296(m, X, at)
	a = m.M
	if cI != 0 {
		Y = av
		goto h
	}
	er = Fn40739(m, X, au, bw)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = er
	es = Fn40739(m, X, at, bw)
	a = m.M
	*D(p.Add(a, u(x))) = es
	cJ = Fn30049(m, x+8, x)
	a = m.M
	Y = cJ
h:
	m.G0 = x + 16
	bx = c + 24
	Z = *I(p.Add(a, v(u(l1))+8))
	aw = *I(p.Add(a, v(u(l1))+12))
	cK = m.G0
	l = cK - 32
	m.G0 = l
	cL = i(*B(p.Add(a, v(u(l1))+32)))
	if cL != 0 {
		goto v
	}
	by = *I(p.Add(a, v(u(l1))+12))
	et = *D(p.Add(a, base.MemoryEA(m, v(u(by)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = et
	eu = *D(p.Add(a, v(u(by))+8))
	*D(p.Add(a, v(u(l))+16)) = eu
	bz = l1 + 16
	ax = 0
ag:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	ev = *D(p.Add(a, base.MemoryEA(m, v(u(bA+-8)), 0, 8)))
	*D(p.Add(a, v(u(l))+8)) = ev
	ew = *D(p.Add(a, base.MemoryEA(m, v(u(bA+-16)), 0, 8)))
	*D(p.Add(a, u(l))) = ew
	cM = Fn30112(m, l+16, l)
	a = m.M
	if cM == 0 {
		goto w
	}
	cN = *I(p.Add(a, u(l1)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 68, 4)))
	if u(cO) <= u(ax) {
		goto w
	}
	Fn30232(m, bz)
	a = m.M
	ax = ax + 1
	goto ag
q:
	cz = *I(p.Add(a, v(u(l1))+16))
	m.G0 = k + 32
	aq = cz + -24
	goto af
r:
	cy = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cy)
	goto q
ah:
	az = 0
	cR = m.G0
	y = cR - 16
	m.G0 = y
	cS = Fn29296(m, ay, Z)
	a = m.M
	if cS != 0 {
		aa = az
		goto i
	}
	cT = Fn29296(m, ay, aw)
	a = m.M
	if cT != 0 {
		aa = az
		goto i
	}
	cU = Fn29296(m, Z, aw)
	a = m.M
	if cU != 0 {
		aa = az
		goto i
	}
	ex = Fn40739(m, Z, ay, bx)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = ex
	ey = Fn40739(m, Z, aw, bx)
	a = m.M
	*D(p.Add(a, u(y))) = ey
	cV = Fn30049(m, y+8, y)
	a = m.M
	aa = cV
i:
	m.G0 = y + 16
	aC = W
	ad = Y
	bC = 3
	aD = aa
	goto s
v:
	cQ = *I(p.Add(a, v(u(l1))+16))
	m.G0 = l + 32
	ay = cQ + -24
	goto ah
w:
	cP = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cP)
	goto v
t:
	if aD*ad == -1 {
		goto ai
	}
	if aC == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 8589934593
	goto b
ai:
	if ad == -1 {
		goto ak
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 8589934593
	goto b
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 4294967298
	goto b
ak:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 4294967298
	goto b
u:
	*I(p.Add(a, v(u(A))+96)) = bE
	goto ae
ad:
	bE = 1
	goto u
o:
	return 0
p:
	base.MemoryCopy(m, c+40, l2, i(160))
	dg = *I(p.Add(a, u(q)))
	if u(dg) < 2 {
		goto al
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(aF)
	if ao&aF != 0 {
		goto am
	}
	bG = aF
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bG
	dh = i(*B(p.Add(a, v(u(e))+11)))
	bU = dh
ao:
	aW = base.B2i32(S != 1)
	bV = 4
	bW = l3 + aW<<(uint(bV)%32)
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(bW+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ed
	bX = 104
	H = l3 + aW*56
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(H+bX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bX)), 0, 8))) = ee
	b2 = 112
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(H+b2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b2)), 0, 8))) = ef
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(H+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = eg
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(H+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = eh
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 0
	*I(p.Add(a, v(u(c))+128)) = 2
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	bY = 3
	*I(p.Add(a, v(u(c))+72)) = bY
	if S != 1 {
		goto ap
	}
	bZ = bU
aq:
	if bZ&1 != 0 {
		goto ar
	}
	b0 = bV
as:
	*I(p.Add(a, v(u(c))+56)) = b0
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(bW)), 64, 8)))
	*J(p.Add(a, v(u(c))+40)) = ei
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 8)))
	*J(p.Add(a, v(u(c))+96)) = ej
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 120, 8)))
	*J(p.Add(a, v(u(c))+160)) = ek
	Fn35744(m, l4, c+40)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto o
	}
	h = aE | (aW&ao ^ 1)
	goto a
R:
	de = i(*B(p.Add(a, v(u(e))+9)))
	if de != 1 {
		h = t
		goto a
	}
	df = i(*B(p.Add(a, v(u(e))+10)))
	if df&1 != 0 {
		h = t
		goto a
	}
	goto p
al:
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eb
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ec
	bH = i(*B(p.Add(a, v(u(e))+11)))
	if bH != 1 {
		goto at
	}
	bI = c + 24
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	di = m.G0
	n = di - 32
	m.G0 = n
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if dj != 0 {
		goto x
	}
	bJ = *I(p.Add(a, v(u(l1))+12))
	eB = *D(p.Add(a, base.MemoryEA(m, v(u(bJ)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = eB
	eC = *D(p.Add(a, v(u(bJ))+8))
	*D(p.Add(a, v(u(n))+16)) = eC
	bK = l1 + 16
	aG = 0
au:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	eD = *D(p.Add(a, base.MemoryEA(m, v(u(bL+-8)), 0, 8)))
	*D(p.Add(a, v(u(n))+8)) = eD
	eE = *D(p.Add(a, base.MemoryEA(m, v(u(bL+-16)), 0, 8)))
	*D(p.Add(a, u(n))) = eE
	dk = Fn30112(m, n+16, n)
	a = m.M
	if dk == 0 {
		goto y
	}
	dl = *I(p.Add(a, u(l1)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 68, 4)))
	if u(dm) <= u(aG) {
		goto y
	}
	Fn30232(m, bK)
	a = m.M
	aG = aG + 1
	goto au
am:
	bG = 4
	goto an
z:
	Q = c + 16
	if aT != 0 {
		goto A
	}
	if an != aU {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 17179869188
c:
	dQ = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = dQ
	dR = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = dR
	*I(p.Add(a, v(u(c))+12)) = 0
	r = c + 40
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if u(aV+-1) < 2 {
		goto av
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if 1 < u(dS+-1) {
		goto aw
	}
av:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(r))+16)) = dT
aw:
	dU = base.B2i32(aV != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 1))) = b(dU)
	if aV != 3 {
		goto ax
	}
	*I(p.Add(a, v(u(r))+32)) = 4
ax:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	switch dV + -2 {
	case 0:
		goto ay
	case 1:
		bS = 4
		goto B
	default:
	}
az:
	dW = *I(p.Add(a, v(u(c))+72))
	bT = 4
	dX = *I(p.Add(a, v(u(c))+136))
	dY = base.B2i32(dW == bT) & base.B2i32(dX == bT)
	*B(p.Add(a, v(u(c))+132)) = b(dY)
	bU = bH
	goto ao
at:
	al = 0
	bR = c + 24
	am = *I(p.Add(a, v(u(l1))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dL = m.G0
	G = dL - 16
	m.G0 = G
	dM = Fn29296(m, aS, am)
	a = m.M
	if dM != 0 {
		P = al
		goto j
	}
	dN = Fn29296(m, aS, aR)
	a = m.M
	if dN != 0 {
		P = al
		goto j
	}
	dO = Fn29296(m, am, aR)
	a = m.M
	if dO != 0 {
		P = al
		goto j
	}
	eP = Fn40739(m, am, aS, bR)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = eP
	eQ = Fn40739(m, am, aR, bR)
	a = m.M
	*D(p.Add(a, u(G))) = eQ
	dP = Fn30049(m, G+8, G)
	a = m.M
	P = dP
j:
	m.G0 = G + 16
	aT = P
	aU = al
	an = P
	goto z
aA:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aJ = 0
	dp = m.G0
	C = dp - 16
	m.G0 = C
	dq = Fn29296(m, aI, af)
	a = m.M
	if dq != 0 {
		ag = aJ
		goto k
	}
	dr = Fn29296(m, aI, aH)
	a = m.M
	if dr != 0 {
		ag = aJ
		goto k
	}
	ds = Fn29296(m, af, aH)
	a = m.M
	if ds != 0 {
		ag = aJ
		goto k
	}
	eF = Fn40739(m, af, aI, bI)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = eF
	eG = Fn40739(m, af, aH, bI)
	a = m.M
	*D(p.Add(a, u(C))) = eG
	dt = Fn30049(m, C+8, C)
	a = m.M
	ag = dt
k:
	m.G0 = C + 16
	bM = c + 24
	ah = *I(p.Add(a, v(u(l1))+8))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, u(T)))
	aM = 0
	du = m.G0
	E = du - 16
	m.G0 = E
	dv = Fn29296(m, aL, ah)
	a = m.M
	if dv != 0 {
		ai = aM
		goto l
	}
	dw = Fn29296(m, aL, aK)
	a = m.M
	if dw != 0 {
		ai = aM
		goto l
	}
	dx = Fn29296(m, ah, aK)
	a = m.M
	if dx != 0 {
		ai = aM
		goto l
	}
	eH = Fn40739(m, ah, aL, bM)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = eH
	eI = Fn40739(m, ah, aK, bM)
	a = m.M
	*D(p.Add(a, u(E))) = eI
	dy = Fn30049(m, E+8, E)
	a = m.M
	ai = dy
l:
	m.G0 = E + 16
	bN = c + 24
	aj = *I(p.Add(a, v(u(l1))+8))
	aN = *I(p.Add(a, v(u(l1))+12))
	dz = m.G0
	o = dz - 32
	m.G0 = o
	dA = i(*B(p.Add(a, v(u(l1))+32)))
	if dA != 0 {
		goto C
	}
	bO = *I(p.Add(a, v(u(l1))+12))
	eJ = *D(p.Add(a, base.MemoryEA(m, v(u(bO)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = eJ
	eK = *D(p.Add(a, v(u(bO))+8))
	*D(p.Add(a, v(u(o))+16)) = eK
	bP = l1 + 16
	aO = 0
aB:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	eL = *D(p.Add(a, base.MemoryEA(m, v(u(bQ+-8)), 0, 8)))
	*D(p.Add(a, v(u(o))+8)) = eL
	eM = *D(p.Add(a, base.MemoryEA(m, v(u(bQ+-16)), 0, 8)))
	*D(p.Add(a, u(o))) = eM
	dB = Fn30112(m, o+16, o)
	a = m.M
	if dB == 0 {
		goto D
	}
	dC = *I(p.Add(a, u(l1)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 68, 4)))
	if u(dD) <= u(aO) {
		goto D
	}
	Fn30232(m, bP)
	a = m.M
	aO = aO + 1
	goto aB
x:
	do = *I(p.Add(a, v(u(l1))+16))
	m.G0 = n + 32
	aH = do + -24
	goto aA
y:
	dn = 1
	*B(p.Add(a, v(u(l1))+32)) = b(dn)
	goto x
aC:
	aQ = 0
	dG = m.G0
	F = dG - 16
	m.G0 = F
	dH = Fn29296(m, aP, aj)
	a = m.M
	if dH != 0 {
		ak = aQ
		goto m
	}
	dI = Fn29296(m, aP, aN)
	a = m.M
	if dI != 0 {
		ak = aQ
		goto m
	}
	dJ = Fn29296(m, aj, aN)
	a = m.M
	if dJ != 0 {
		ak = aQ
		goto m
	}
	eN = Fn40739(m, aj, aP, bN)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = eN
	eO = Fn40739(m, aj, aN, bN)
	a = m.M
	*D(p.Add(a, u(F))) = eO
	dK = Fn30049(m, F+8, F)
	a = m.M
	ak = dK
m:
	m.G0 = F + 16
	aT = ag
	aU = ak
	an = ai
	goto z
C:
	dF = *I(p.Add(a, v(u(l1))+16))
	m.G0 = o + 32
	aP = dF + -24
	goto aC
D:
	dE = 1
	*B(p.Add(a, v(u(l1))+32)) = b(dE)
	goto C
A:
	if aU*an == -1 {
		goto aD
	}
	if aT == -1 {
		goto aE
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 8589934593
	goto c
aD:
	if an == -1 {
		goto aF
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 8589934593
	goto c
aE:
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4294967298
	goto c
aF:
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 4294967298
	goto c
B:
	*I(p.Add(a, v(u(r))+96)) = bS
	goto az
ay:
	bS = 1
	goto B
ap:
	bZ = dZ
	goto aq
ar:
	b0 = bY
	goto as
}
func Fn42360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, f, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, H, aD, aE, aF, aG, aH, aI, aJ, aK, K i
	var L, l, g, h, N, O, s, t, P, Q, aL, R, n, w, j, aM i
	var e, c, b, x, S, T, U, y, z, aN, V, W, o, X, Y, Z d
	var q, aa, ab, ac, ad, r, ae, af, ag, aO, A, B, C, E, aP, aQ d
	var aR, aS, ah, aT, F, G d
	_ = aM
	ai = m.G0
	f = ai - 32
	m.G0 = f
	aj = base.AtomicLoad32_8u(m, i(0), i(18373328))
	if aj&1 != 0 {
		goto e
	}
	ak = Fn8947(m, 18373328)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373320, 8))) = 4609753056924675352
	Fn8949(m, 18373328)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = base.AtomicLoad32_8u(m, i(0), i(18373344))
	if an&1 != 0 {
		goto f
	}
	ao = Fn8947(m, 18373344)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373336, 8))) = 4605249457297304856
	Fn8949(m, 18373344)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ar = base.AtomicLoad32_8u(m, i(0), i(18373360))
	if ar&1 != 0 {
		goto g
	}
	as = Fn8947(m, 18373360)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373352, 8))) = 4614256656552045848
	Fn8949(m, 18373360)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = base.AtomicLoad32_8u(m, i(0), i(18373376))
	if av&1 != 0 {
		goto h
	}
	aw = Fn8947(m, 18373376)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373368, 8))) = 4609753056924675352
	Fn8949(m, 18373376)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	az = base.AtomicLoad32_8u(m, i(0), i(18373392))
	if az&1 != 0 {
		goto i
	}
	aA = Fn8947(m, 18373392)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373384, 8))) = 4605249457297304856
	Fn8949(m, 18373392)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	c = *D(p.Add(a, base.MemoryEA(m, 0, 18373384, 8)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if l4 != 0 {
		goto p
	}
	H = base.F64_gt(b, c)
	if H == 0 {
		goto q
	}
	x = *D(p.Add(a, k[28]))
	U = x
	y = base.F64_neg(x)
	z = x
r:
	if base.F64_lt(e, y) == 0 {
		goto s
	}
	r = base.F64_mul(c, d(-3))
	l = 0
j:
	ae = *D(p.Add(a, u(l0)))
	if H == 0 {
		goto t
	}
	s = l - l2
	A = ae
	B = r
	C = z
	t = l2
k:
	P = 0
	Q = s + 3
	if 6 < u(Q) {
		R = P
		goto u
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Q<<2)), 10981576, 4)))
	R = aL
u:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = base.F64_sub(b, C)
	*D(p.Add(a, v(u(f))+16)) = base.F64_sub(A, B)
	n = P
	w = R<<5 + 10926288
v:
	if n == 2 {
		goto w
	}
	j = 0
	E = d(0)
x:
	if j == 16 {
		goto y
	}
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(w+j)), 0, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(f+16+j)), 0, 8)))
	j = j + 8
	E = base.F64_add(base.F64_mul(aP, aQ), E)
	goto x
a:
	return
d:
	*D(p.Add(a, u(l0))) = F
	*D(p.Add(a, u(l1))) = G
	m.G0 = f + 32
	return
l:
	aO = *D(p.Add(a, u(l0)))
	s = N
	A = aO
	B = af
	C = ag
	t = O
	goto k
b:
	N = h - l3
	af = base.F64_add(base.F64_mul(c, d(-3)), base.F64_mul(base.F64_mul(aN, V), d(0.5)))
	ag = base.F64_neg(W)
	O = h
	goto l
c:
	N = l2 - g
	af = base.F64_add(base.F64_mul(c, d(-3)), Z)
	ag = Y
	O = g
	goto l
m:
	K = base.F64_ge(e, d(0)) & base.F64_lt(e, U)
	if K != 0 {
		goto z
	}
	ad = base.F64_mul(c, d(3))
A:
	if K != 0 {
		goto B
	}
	L = 3
C:
	r = ad
	l = L
	goto j
p:
	if base.F64_gt(b, c) != 0 {
		goto D
	}
	if base.F64_lt(b, base.F64_neg(c)) == 0 {
		F = e
		G = b
		goto d
	}
	aD = 0
	aN = *D(p.Add(a, k[29]))
	V = base.F64_convert_i32_s(l3)
	W = *D(p.Add(a, k[28]))
	o = base.F64_sub(e, base.F64_mul(V, W))
	X = base.F64_add(c, o)
	if base.F64_le(b, base.F64_add(X, d(1e-15))) == aD {
		goto n
	}
	if base.F64_gt(b, base.F64_add(base.F64_sub(base.F64_mul(c, d(-5)), o), d(1e-15))) == 0 {
		goto n
	}
	aE = base.I32_rem_s(l3+1, i(4))
	h = aE
	goto b
q:
	if base.F64_lt(b, base.F64_neg(c)) == 0 {
		F = e
		G = b
		goto d
	}
	S = *D(p.Add(a, k[28]))
	T = base.F64_neg(S)
	U = S
	y = T
	z = T
	goto r
s:
	if base.F64_lt(e, d(0)) == 0 {
		goto m
	}
	if base.F64_ge(e, y) == 0 {
		goto m
	}
	r = base.F64_neg(c)
	l = 1
	goto j
n:
	ac = base.F64_add(X, d(-1e-15))
	if base.F64_lt(b, ac) == 0 {
		goto o
	}
	if base.F64_le(b, base.F64_add(base.F64_sub(base.F64_mul(c, d(-5)), o), d(1e-15))) == 0 {
		goto o
	}
	aJ = base.I32_rem_s(l3+2, i(4))
	h = aJ
	goto b
D:
	aF = 0
	Y = *D(p.Add(a, k[28]))
	Z = base.F64_mul(Y, base.F64_convert_i32_s(l2))
	q = base.F64_sub(e, Z)
	aa = base.F64_sub(base.F64_neg(q), c)
	if base.F64_ge(b, base.F64_add(aa, d(-1e-15))) == aF {
		goto E
	}
	if base.F64_lt(b, base.F64_add(base.F64_add(base.F64_mul(c, d(5)), q), d(-1e-15))) != 0 {
		aG = base.I32_rem_s(l2+1, i(4))
		g = aG
		goto c
	}
E:
	ab = base.F64_add(aa, d(1e-15))
	if base.F64_gt(b, ab) == 0 {
		goto F
	}
	if base.F64_ge(b, base.F64_add(base.F64_add(base.F64_mul(c, d(5)), q), d(-1e-15))) != 0 {
		aH = base.I32_rem_s(l2+2, i(4))
		g = aH
		goto c
	}
F:
	if base.F64_le(b, ab) == 0 {
		g = l2
		goto c
	}
	if base.F64_gt(b, base.F64_add(base.F64_add(base.F64_mul(c, d(5)), q), d(1e-15))) == 0 {
		g = l2
		goto c
	}
	aI = base.I32_rem_s(l2+3, i(4))
	g = aI
	goto c
o:
	if base.F64_ge(b, ac) == 0 {
		h = l3
		goto b
	}
	if base.F64_lt(b, base.F64_add(base.F64_sub(base.F64_mul(c, d(-5)), o), d(-1e-15))) == 0 {
		h = l3
		goto b
	}
	aK = base.I32_rem_s(l3+3, i(4))
	h = aK
	goto b
z:
	ad = c
	goto A
B:
	L = 2
	goto C
t:
	s = l3 - l
	A = ae
	B = r
	C = z
	t = l3
	goto k
w:
	aR = *D(p.Add(a, u(f)))
	aM = 0
	aS = *D(p.Add(a, k[30]))
	ah = *D(p.Add(a, k[31]))
	aT = *D(p.Add(a, v(u(f))+8))
	F = base.F64_add(aR, base.F64_add(base.F64_mul(aS, d(-3)), base.F64_mul(ah, base.F64_convert_i32_s(t))))
	G = base.F64_add(ah, aT)
	goto d
y:
	*D(p.Add(a, base.MemoryEA(m, v(u(f+n<<3)), 0, 8))) = E
	n = n + 1
	w = w + 16
	goto v
}
func Fn43178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, T, e, f, aO, g, U, w, V, x, q, r, y, W, aP i
	var X, aQ, aR, aS, aT, aU, Y, aV, aW, C, E, Z, aX, F, G, K i
	var aa, ab, aY, aZ, L, ac, k, N, ad, ae, af, a0, a1, s, a2, a3 i
	var O, ag, ah, a4, a5, a6, ai, P, a7, aj, a8, z, a9, ak, ba, bb i
	var bc, bd, n, be, bf, bg, bh, bi, al, bj, bk, am, l, Q, an, ao i
	var ap, bl, bm, R, bn, bo, aq, ar, as, bp, bq, at, br, au, bs, bt i
	var av, bu, aw, bv, bw, bx, by, t, bz, bA, bB, ax, bC, bD, ay, bE i
	var bF, bG, bH, bI, bJ, bK, bL, A, bM, az, bN, bO, aA, bP, bQ, bR i
	var bS, bT, bU, aB, bV, bW, aC, bX, bY, aD, bZ, b0, aE, b1, o i
	var aF, aG, aH, S, aI, b2, aJ, aK, aL, aM, b3, b4, b5, b6 d
	var b7, b8, b9, ca, cb, cc j
	_, _ = bD, bI
	aN = m.G0
	c = aN - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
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
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(S, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b2 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b2, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aM = aL
h:
	if base.F64_lt(aM, aJ) != 0 {
		w = 1
		goto d
	}
c:
	U = 1
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b3, b4) != 0 {
		w = U
		goto d
	}
	b5 = *D(p.Add(a, v(u(e))+8))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b5, b6) != 0 {
		w = U
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		o = 1
		goto a
	}
	V = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != V {
		goto i
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		o = V
		goto a
	}
i:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto j
	}
	Y = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+Y) < u(aW) {
		o = Y
		goto a
	}
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto k
	}
	F = W + 4
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = K
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = aZ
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
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a0 + a1*s
	a2 = *I(p.Add(a, u(ac)))
	a3 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a2 + a3*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a4 = *I(p.Add(a, u(ad)))
	if ah == a4 {
		ai = ag
		goto n
	}
	a5 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a5 != 0 {
		goto o
	}
	a6 = *I(p.Add(a, u(N)))
	ai = a6
n:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	a9 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = a9
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	ba = *I(p.Add(a, v(u(c))+352))
	bb = *I(p.Add(a, v(u(c))+348))
	if ba == bb {
		o = z
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+356))
	bd = Fn29994(m, 0-ab, bc, e, f, r)
	a = m.M
	if bd != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+296)) = b(n)
	be = 1
	*B(p.Add(a, v(u(c))+292)) = b(be)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bf = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bf
	bg = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bg
	bh = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bh
	bi = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bi
	*I(p.Add(a, v(u(c))+264)) = l1
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b7
	al = y + 8
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b8
	bj = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bk
	*I(p.Add(a, v(u(c))+252)) = n
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = n
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bm = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bl + (n-bm)*R
	bn = *I(p.Add(a, u(am)))
	bo = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bn + (n-bo)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bp = *I(p.Add(a, u(an)))
	if as == bp {
		goto e
	}
	bq = Fn29994(m, aa, as+-24, l2+R, e, r)
	a = m.M
	if bq == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = br + au
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bs + au
	goto q
a:
	m.G0 = c + 384
	return o
g:
	aM = S
	goto h
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = aX + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a7 + aj
	*I(p.Add(a, u(N))) = P
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a8 + aj
	ag = P
	goto m
r:
	o = 0
	goto a
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	bu = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bu
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bv = *I(p.Add(a, v(u(c))+248))
	bw = *I(p.Add(a, v(u(c))+244))
	if bv == bw {
		goto f
	}
	bx = *I(p.Add(a, v(u(c))+252))
	by = Fn29994(m, 0-aa, bx+-24, f, e, r)
	a = m.M
	if by != 0 {
		goto f
	}
	t = 0
	*B(p.Add(a, v(u(c))+192)) = b(t)
	*B(p.Add(a, v(u(c))+188)) = b(t)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bz = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bz
	bA = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bA
	bB = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bB + ax
	bC = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bC + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	b9 = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = b9
	ca = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ca
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bD = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aQ
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aP
	bE = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bE
	cb = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cb
	bF = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bF
	cc = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cc
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bH = *I(p.Add(a, u(q)))
	bI = Fn39051(m, c+264, c+160, c, y, r, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto u
	}
	bK = *I(p.Add(a, u(q)))
	bL = *I(p.Add(a, v(u(q))+4))
	A = bK + (bG - bH)
v:
	if A == bL {
		goto w
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(A+32)), 0, 4)))
	switch bM + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	A = A + 160
	goto v
e:
	bt = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bt
	goto s
f:
	bY = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bZ + aD
	b0 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b0 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b1 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b1 + 1
	goto p
u:
	return 0
w:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 9, 1))))
	if bT != 0 {
		goto r
	}
	bU = *I(p.Add(a, v(u(c))+252))
	aB = -24
	*I(p.Add(a, v(u(c))+252)) = bU + aB
	bV = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bV + aB
	bW = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bW + aC
	Fn30283(m, c+228, aC)
	a = m.M
	bX = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bX + 1
	goto t
y:
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bR)
	goto b
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bO = *I(p.Add(a, v(u(az))+28))
	if bN != bO {
		goto b
	}
	aA = *I(p.Add(a, u(x)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bP+-58)&255) {
		goto b
	}
	bQ = 49
	*B(p.Add(a, u(aA))) = b(bQ)
	goto b
}
func Fn45040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var a1, c, e, a2, a3, n, ae, af, a4, T, U, a5, ag, ah, V, a6 i
	var ai, aj, x, a7, y, z, a8, a9, F, W, ak, ba, bb, al, am, bc i
	var an, bd, be, ao, bf, ap, X, aq, Y, bg, ar, as, at, bh, bi, bj i
	var au, bk, bl, bm, bn, bo, bp, av, G, K, aw, Z, bq, br, ax, bs i
	var bt, ay, f, az, bu, bv, bw, L, N, O, aa, bx, by, bz, bA, o i
	var bB, bC, bD, bE, aA, ab, bF, aB, bG, bH, bI, P, Q, A, aC, aD i
	var aE, bJ, aF, q, aG, bK, bL, bM, C, l, R, bN, bO, bP, bQ, bR i
	var bS, aH, aI, r, k, aJ, ac, bT, bU, aK, bV, bW, bX, aL, bY, bZ i
	var b0, b1, b2, S, s, b3, b4, b5, b6, d, b7, aM, b8, aN, b9, ca i
	var cb, cc, cd, ce, aO, aP, aQ, cf, aR, cg, ch, ci, aS, cj, ck, cl i
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, D, t, cx, cy, cz i
	var cA, aT, aU, aV, cB, cC, ad, E, aW, aX, aY, cD, aZ, w, a0, cE i
	var cF, cG, cH, cI, cJ i
	var g, cK, cL, cM, cN j
	_, _, _ = b1, cI, cM
	a1 = m.G0
	c = a1 - 128
	m.G0 = c
	e = Fn43999(m, c+48, l0, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto g
	}
	Fn44004(m, e, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = l0 + 292
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if u(af) < u(ae) {
		goto q
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = a4
	U = ae
r:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = a5
	ag = 4
	ah = U + ag
	if u(ah) <= u(af) {
		T = T + ag
		U = ah
		goto r
	}
q:
	V = e + 28
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	ai = 31
	aj = 5
	x = i(u(a6+ai) >> (uint(aj) % 32))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	y = i(u(a7+ai) >> (uint(aj) % 32))
	if u(x) < u(y) {
		goto s
	}
	z = y
t:
	if z == 0 {
		goto u
	}
	a8 = *I(p.Add(a, u(n)))
	a9 = *I(p.Add(a, u(V)))
	F = a8
	W = a9
	ak = z
v:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(F))) = ba & bb
	al = 4
	am = ak + -1
	if am != 0 {
		F = F + al
		W = W + al
		ak = am
		goto v
	}
u:
	if u(y) < u(x) {
		goto w
	}
	bc = *I(p.Add(a, u(n)))
	an = bc + x<<2 + -4
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, u(an))) = bd & (be ^ -1)
w:
	if u(y) <= u(x) {
		goto h
	}
	ao = (y - z) << 2
	if ao == 0 {
		goto h
	}
	bf = *I(p.Add(a, u(n)))
	base.MemoryFill(m, bf+z<<2, i(0), ao)
h:
	ap = *I(p.Add(a, v(u(l0))+292))
	X = *I(p.Add(a, v(u(l0))+304))
	if u(X) <= u(ap) {
		at = 7
		goto x
	}
	aq = 0
	Y = ap
y:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ar = base.I32_popcnt(bg) + aq
	as = Y + 4
	if u(as) < u(X) {
		aq = ar
		Y = as
		goto y
	}
	at = ar + 7
x:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bi = *I(p.Add(a, v(u(l0))+300))
	bj = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l2
	au = 0
	if l4 == 2 {
		goto z
	}
	C = au
	l = l2
	R = 0
c:
	*I(p.Add(a, v(u(c))+44)) = l + i(u(at+base.I32_popcnt(bh&(bi^-1)))>>3)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 4)))
	m.T0[bO].(func(*base.Module, i, i))(m, c+24, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, u(e)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 20, 4)))
	m.T0[bR].(func(*base.Module, i, i))(m, c+4, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aH = l3 - bj
	aI = 0
	r = aI
	k = aI
A:
	aJ = *I(p.Add(a, v(u(c))+28))
	ac = *I(p.Add(a, v(u(c))+32))
	bT = *I(p.Add(a, v(u(c))+12))
	if ac == bT {
		goto B
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	S = bU
C:
	s = 0
	if S == s {
		d = s
		goto i
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 364, 4)))
	if ac == b4 {
		d = 0
		goto i
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5+ac<<2)), 0, 4)))
	d = b6
i:
	b7 = *I(p.Add(a, u(n)))
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7+i(u(aM)>>3))), 0, 1))))
	if i(u(b8)>>(uint(aM&7)%32))&1 == 0 {
		D = k
		t = s
		goto b
	}
	aN = *I(p.Add(a, v(u(d))+12))
	if aN == 0 {
		goto D
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+aH)), 0, 1))))
	if b9&ca != 0 {
		goto d
	}
j:
	if k&7 != 0 {
		goto E
	}
	ci = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(k)>>3))), 0, 1))) = b(ci)
E:
	aS = k + 1
	if l4 != 2 {
		goto k
	}
	cj = *I(p.Add(a, u(d)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 292, 4)))
	cl = m.T0[ck].(func(*base.Module, i, i, j) i)(m, d, c+44, l5)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto k
	}
	D = aS
	t = 1
b:
	if R == 0 {
		ad = r
		goto l
	}
	cx = *I(p.Add(a, u(d)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 168, 4)))
	cz = m.T0[cy].(func(*base.Module, i) i)(m, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 245 {
		ad = r
		goto l
	}
	aT = i(u(r) >> 3)
	aU = r & 7
	if aU != 0 {
		goto F
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(C+aT)), 0, 1))) = b(t)
m:
	ad = r + 1
l:
	E = c + 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if aX == 0 {
		goto n
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 364, 4)))
	if aY == aZ {
		goto n
	}
	w = aY + 1
G:
	*I(p.Add(a, v(u(E))+8)) = w
	if aZ == w {
		goto H
	}
	a0 = 1
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 44, 4)))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>3)+cE)), 0, 1))))
	if i(u(cF)>>(uint(w&7)%32))&a0 != 0 {
		w = w + a0
		goto G
	}
H:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	*I(p.Add(a, v(u(E))+12)) = cG + 1
n:
	r = ad
	k = D
	goto A
a:
	cH = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cI = Fn43819(m, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto g
	}
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
g:
	return 0
s:
	z = x
	goto t
z:
	if l5&1 == 0 {
		C = au
		l = l2
		R = 0
		goto c
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	m.T0[bl].(func(*base.Module, i, i))(m, c+24, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, u(e)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 20, 4)))
	m.T0[bo].(func(*base.Module, i, i))(m, c+4, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	av = 0
	G = av
	K = av
I:
	aw = *I(p.Add(a, v(u(c))+28))
	Z = *I(p.Add(a, v(u(c))+32))
	bq = *I(p.Add(a, v(u(c))+12))
	if Z == bq {
		goto J
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	O = br
K:
	aa = 0
	if O == aa {
		o = aa
		goto o
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 364, 4)))
	if Z == by {
		o = aa
		goto o
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+Z<<2)), 0, 4)))
	o = bA
o:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 168, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, o)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 245 {
		P = G
		Q = K
		goto e
	}
	aA = 1
	ab = K + aA
	if G&aA == 0 {
		goto L
	}
	P = 1
	Q = ab
e:
	A = c + 24
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	if aD == 0 {
		goto p
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 364, 4)))
	if aE == aF {
		goto p
	}
	q = aE + 1
M:
	*I(p.Add(a, v(u(A))+8)) = q
	if aF == q {
		goto N
	}
	aG = 1
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 44, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>3)+bK)), 0, 1))))
	if i(u(bL)>>(uint(q&7)%32))&aG != 0 {
		q = q + aG
		goto M
	}
N:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	*I(p.Add(a, v(u(A))+12)) = bM + 1
p:
	G = P
	K = Q
	goto I
J:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	bs = *I(p.Add(a, v(u(c))+8))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	if ax != bt {
		O = ax
		goto K
	}
	ay = 1
	f = *I(p.Add(a, v(u(c))+44))
	az = G & ay
	if az != 0 {
		goto O
	}
	g = 0
P:
	if 250 < v(g) {
		goto Q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	L = 1
f:
	N = f + L
	if az != 0 {
		goto R
	}
	C = N
	l = N
	R = 0
	goto c
O:
	g = l5
	goto P
Q:
	if !(65535 < v(g)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(g)
		bu = 252
		*B(p.Add(a, u(f))) = b(bu)
		L = 3
		goto f
	}
	if !(16777215 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(g)
		bv = 253
		*B(p.Add(a, u(f))) = b(bv)
		cK = j(v(g) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(cK)
		cL = j(v(g) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(cL)
		L = 4
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = g
	bw = 254
	*B(p.Add(a, u(f))) = b(bw)
	L = 9
	goto f
R:
	C = N
	l = N + i(u(K+7)>>3)
	R = ay
	goto c
L:
	bF = *I(p.Add(a, u(n)))
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 2))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF+i(u(aB)>>3))), 0, 1))))
	if i(u(bG)>>(uint(aB&7)%32))&1 == 0 {
		P = 0
		Q = ab
		goto e
	}
	cM = Fn11023(m, o, l5, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, u(c)))
	P = base.B2i32(bI != 0)
	Q = ab
	goto e
B:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	bV = *I(p.Add(a, v(u(c))+8))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 4)))
	if aK != bW {
		S = aK
		goto C
	}
	bX = *I(p.Add(a, v(u(l0))+296))
	aL = i(u(bX+31)>>3) & 536870908
	if aL == 0 {
		goto S
	}
	bY = *I(p.Add(a, v(u(l0))+292))
	base.MemoryFill(m, bY, i(0), aL)
S:
	bZ = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, u(e))) = 11000608
	*I(p.Add(a, v(u(c))+24)) = e + 68
	Fn43817(m, c+24)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn43818(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.G0 = c + 128
	return bZ - l2
d:
	aO = k + 1
	aP = i(u(k) >> 3)
	aQ = k & 7
	if aQ != 0 {
		goto T
	}
	cf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l+aP)), 0, 1))) = b(cf)
	D = aO
	t = s
	goto b
D:
	cb = i(*B(p.Add(a, v(u(d))+16)))
	if cb != 1 {
		goto U
	}
	cc = i(*B(p.Add(a, v(u(d))+17)))
	if cc == 0 {
		goto j
	}
	goto d
U:
	cd = *I(p.Add(a, v(u(d))+24))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 1690, 1))))
	if ce != 1 {
		goto j
	}
	goto d
T:
	aR = l + aP
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	ch = i(j(cg) | j(i(1)<<(uint(aQ)%32)))
	*B(p.Add(a, u(aR))) = b(ch)
	D = aO
	t = s
	goto b
k:
	cn = *I(p.Add(a, v(u(d))+4))
	co = *I(p.Add(a, v(u(c))+44))
	cp = *I(p.Add(a, u(d)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 132, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, u(d)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 288, 4)))
	cv = m.T0[cu].(func(*base.Module, i, i, i, i) i)(m, d, co, cn+aH, cr)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = cv
	D = aS
	t = s
	goto b
F:
	if t == 0 {
		goto m
	}
	aV = C + aT
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	cC = i(j(cB) | j(i(1)<<(uint(aU)%32)))
	*B(p.Add(a, u(aV))) = b(cC)
	goto m
}
func Fn45790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d u
	a := m.M
	var aS, c, aT, aU, aa, aV, aW, f, aX, ab, aY, aZ, a0, G, a1, ac i
	var a2, a3, y, a4, a5, a6, a7, ad, a8, a9, ba, bb, ae, bc, z, n i
	var bd, af, K, ag, L, be, bf, bg, bh, bi, bj, bk, ah, bl, bm, bn i
	var bo, ai, bp, A, o, bq, aj, N, ak, O, br, bs, bt, al, bu, bv i
	var am, bw, bx, by, bz, bA, an, bB, bC, bD, bE, bF, bG, bH, q, bI i
	var ao, bJ, bK, bL, r, bM, ap, bN, bO, P, bP, bQ, bR, aq, bS, l i
	var bT, ar, as, bU, bV, bW, bX, at, bY, bZ, b0, b1, au, b2, b3, b4 i
	var b5, b6, b7, av, b8, b9, aw, ax, ca, cb, cc, cd, ay, ce, C, s i
	var cf, az, Q, aA, R, cg, ch, ci, cj, ck, aB, cl, cm, cn, co, cp i
	var g, cq, cr, cs, ct, cu, cv, aC, aD, D, t, cw, aE, T, aF, V i
	var cx, cy, cz, cA, cB, cC, cD, aG, cE, E, w, cF, aH, W, aI, X i
	var cG, cH, aJ, aK, cI, aL, aM, cJ, cK, x, cL, cM, Y, F, aN, Z i
	var cN, aO, cO, aP, aQ, aR, cP, cQ, e i
	var cR, cS, cT j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aZ, a3, a4, ba, bb, bf, bn, bo, bs, bK, bO, b4, b6, b8, b9
	_, _, _, _, _, _, _, _ = cc, cd, ch, cj, ck, cm, cy, cH
	aS = m.G0
	c = aS - 64
	m.G0 = c
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1516, 1))))
	aU = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5172, 2))) = h(aU)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 544032
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9708, 4)))
	aV = Fn9563(m, aa+4, 0)
	a = m.M
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aW)
	f = l1 + 1168
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aX&15 != 0 {
		goto o
	}
	ab = 0
	aY = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(ab), base.Ui32(i(10))))
	if aY == ab {
		goto p
	}
o:
	aZ = Fn9547(m, f, 0)
	a = m.M
p:
	a0 = *I(p.Add(a, v(u(l1))+v(k[32])))
	G = a0 + 1168
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if a1&15 != 0 {
		goto q
	}
	ac = 0
	a2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(4), 4))), base.Ui32(ac), base.Ui32(i(10))))
	if a2 == ac {
		goto r
	}
q:
	a3 = Fn9547(m, G, 0)
	a = m.M
r:
	y = l1 + 1516
	a4 = 1500
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1500), 4)))))
	a6 = *I(p.Add(a, v(u(l1))+v(k[32])))
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a6, i(1500), 4)))))
	if a5|a7 == 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+16)) = y
	ad = 3081
	Fn52178(m, ad, 0, c+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l1))+v(k[32])))
	ba = Fn9550(m, a9+1168)
	a = m.M
	bb = Fn9550(m, f)
	a = m.M
	ae = *I(p.Add(a, v(u(l1))+v(k[33])))
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(bc)
	z = ae + 4
t:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	af = 0
	K = n & 2147483647
	if K == 1 {
		goto u
	}
	ag = n + -1
v:
	if K == 2147483647 {
		goto w
	}
	L = ag
x:
	be = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(n), base.Ui32(L)))
	if n != be {
		goto t
	}
	if L != 0 {
		goto e
	}
	if bd != 0 {
		goto y
	}
	if -1 < n {
		goto e
	}
y:
	bf = Fn9368(m, z, K)
	a = m.M
e:
	e = ad
b:
	m.G0 = c + 64
	return e
s:
	cR = *J(p.Add(a, base.MemoryEA(m, 0, 9958136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = cR
	Fn14770(m, l0, c+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l1))+v(k[32])))
	bi = Fn45645(m, bh, l0, c+32, l2&base.B2i32(aT&255 != 0))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto z
	}
	bk = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, u(c))) = bk
	ah = 1371
	Fn52178(m, ah, 0, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l1))+v(k[32])))
	bn = Fn9550(m, bm+1168)
	a = m.M
	bo = Fn9550(m, f)
	a = m.M
	ai = *I(p.Add(a, v(u(l1))+v(k[33])))
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(bp)
	A = ai + 4
A:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aj = 0
	N = o & 2147483647
	if N == 1 {
		goto B
	}
	ak = o + -1
C:
	if N == 2147483647 {
		goto D
	}
	O = ak
E:
	br = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(o), base.Ui32(O)))
	if o != br {
		goto A
	}
	if O != 0 {
		goto f
	}
	if bq != 0 {
		goto F
	}
	if -1 < o {
		goto f
	}
F:
	bs = Fn9368(m, A, N)
	a = m.M
f:
	e = ah
	goto b
a:
	return 0
u:
	ag = af
	goto v
w:
	L = af
	goto x
z:
	Fn45808(m, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l1))+1508))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 28, 4)))
	am = m.T0[bv].(func(*base.Module, i) i)(m, al)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if l2 == 0 {
		goto G
	}
	if am != 0 {
		goto c
	}
	bx = *I(p.Add(a, v(u(l1))+v(k[32])))
	by = Fn45410(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto c
	}
	bA = *I(p.Add(a, v(u(l1))+v(k[32])))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 1508, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 28, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, an)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto c
	}
H:
	ci = *I(p.Add(a, v(u(l1))+v(k[32])))
	cj = Fn9550(m, ci+1168)
	a = m.M
	ck = Fn9550(m, f)
	a = m.M
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18380756, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if cl == 14814388 {
		goto I
	}
	cm = Fn45154(m, aB, l0, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
I:
	if l2 == 0 {
		goto J
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	cp = *I(p.Add(a, k[34]))
	g = Fn9646(m, c+48, y)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn45294(m, cp+64, g, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto K
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cz {
		goto L
	}
	cA = *I(p.Add(a, u(g)))
	cB = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
L:
	cC = Fn45596(m, 18381844, y)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto M
	}
	aG = *I(p.Add(a, v(u(l1))+v(k[33])))
	cE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(cE)
	E = aG + 4
N:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aH = 0
	W = w & 2147483647
	if W == 1 {
		goto O
	}
	aI = w + -1
P:
	if W == 2147483647 {
		goto Q
	}
	X = aI
R:
	cG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(w), base.Ui32(X)))
	if w != cG {
		goto N
	}
	if X != 0 {
		goto g
	}
	if cF != 0 {
		goto S
	}
	if -1 < w {
		goto g
	}
S:
	cH = Fn9368(m, E, W)
	a = m.M
g:
	aJ = 1105
	aK = 0
	Fn52178(m, aJ, aK, aK)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = aJ
	goto b
B:
	ak = aj
	goto C
D:
	O = aj
	goto E
c:
	aw = 1105
	ax = 0
	Fn52178(m, aw, ax, ax)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, v(u(l1))+v(k[32])))
	cc = Fn9550(m, cb+1168)
	a = m.M
	cd = Fn9550(m, f)
	a = m.M
	ay = *I(p.Add(a, v(u(l1))+v(k[33])))
	ce = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(ce)
	C = ay + 4
T:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	az = 0
	Q = s & 2147483647
	if Q == 1 {
		goto U
	}
	aA = s + -1
V:
	if Q == 2147483647 {
		goto W
	}
	R = aA
X:
	cg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), base.Ui32(s), base.Ui32(R)))
	if s != cg {
		goto T
	}
	if R != 0 {
		goto h
	}
	if cf != 0 {
		goto Y
	}
	if -1 < s {
		goto h
	}
Y:
	ch = Fn9368(m, C, Q)
	a = m.M
h:
	e = aw
	goto b
G:
	if am != 0 {
		goto c
	}
	bF = *I(p.Add(a, v(u(l1))+v(k[32])))
	bG = Fn45410(m, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 1455
	*I(p.Add(a, v(u(c))+52)) = 519066
	q = l1 + 1140
	*I(p.Add(a, v(u(c))+48)) = q
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bI&15 != 0 {
		goto Z
	}
	ao = 0
	bJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(ao), base.Ui32(i(10))))
	if bJ == ao {
		goto aa
	}
Z:
	bK = Fn9547(m, q, 0)
	a = m.M
aa:
	*I(p.Add(a, v(u(c))+44)) = 1456
	*I(p.Add(a, v(u(c))+40)) = 519066
	bL = *I(p.Add(a, v(u(l1))+v(k[32])))
	r = bL + 1140
	*I(p.Add(a, v(u(c))+36)) = r
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if bM&15 != 0 {
		goto ab
	}
	ap = 0
	bN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(ap), base.Ui32(i(10))))
	if bN == ap {
		goto ac
	}
ab:
	bO = Fn9547(m, r, 0)
	a = m.M
ac:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 10248, 8))) = 0
	P = 0
	*B(p.Add(a, v(u(l1))+v(k[35]))) = b(P)
	*J(p.Add(a, v(u(l1))+v(k[36]))) = 4
	*B(p.Add(a, v(u(l1))+v(k[37]))) = b(P)
	*B(p.Add(a, v(u(l1))+v(k[38]))) = b(P)
	bP = i(*B(p.Add(a, v(u(l1))+v(k[39]))))
	if bP != 1 {
		goto i
	}
	bQ = Fn45563(m, l1, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	if bQ == 0 {
		goto i
	}
	aq = 0
	Fn52178(m, 1201, aq, aq)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
ad:
	av = 1
ae:
	b8 = Fn9550(m, r)
	a = m.M
	b9 = Fn9550(m, q)
	a = m.M
	if av == 0 {
		goto H
	}
	goto c
j:
	av = 0
	goto ae
d:
	b3 = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = Fn12971(m, c+36)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn12971(m, c+48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
i:
	l = *I(p.Add(a, v(u(l1))+v(k[32])))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6908, 4)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 6915, 1))))
	if ar < 0 {
		goto af
	}
	as = ar
ag:
	if as != 0 {
		goto k
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6929, 1))))
	if bU != 0 {
		goto k
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6932, 4)))
	if bV == 1 {
		goto ah
	}
k:
	bW = Fn45654(m, l)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	if bW == 0 {
		goto j
	}
ai:
	au = 0
	Fn52178(m, 1201, au, au)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	goto ad
ah:
	at = *I(p.Add(a, v(u(l))+1508))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 28, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i) i)(m, at)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	if b0 == 0 {
		goto j
	}
	goto ai
af:
	as = bT
	goto ag
U:
	aA = az
	goto V
W:
	R = az
	goto X
J:
	aC = 0
	aD = *I(p.Add(a, v(u(l1))+v(k[33])))
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))) = b(aC)
	D = aD + 4
aj:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aE = 0
	T = t & 2147483647
	if T == 1 {
		goto ak
	}
	aF = t + -1
al:
	if T == 2147483647 {
		goto am
	}
	V = aF
an:
	cx = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), base.Ui32(t), base.Ui32(V)))
	if t != cx {
		goto aj
	}
	if V != 0 {
		goto l
	}
	if cw != 0 {
		goto ao
	}
	if -1 < t {
		goto l
	}
ao:
	cy = Fn9368(m, D, T)
	a = m.M
l:
	e = aC
	goto b
K:
	cs = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ct {
		goto ap
	}
	cu = *I(p.Add(a, u(g)))
	cv = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
ak:
	aF = aE
	goto al
am:
	V = aE
	goto an
M:
	aL = 0
	if co&255 != 0 {
		e = aL
		goto b
	}
	aM = 1
	cJ = Fn45416(m, aM, aM, 9359917, 18381844)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		e = aL
		goto b
	}
	x = 1201
	cL = *I(p.Add(a, v(u(l0))+1756))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 52, 4)))
	Y = 0
	F = -40
aq:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(k[40]))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(k[41]))), 0, 4)))
	if x < Z {
		goto m
	}
	if aN+Z <= x {
		goto m
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 4, 4)))
	aO = 2
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN+(x-Z)<<(uint(aO)%32)+Y<<(uint(aO)%32))), 0, 4)))
	aQ = cO
ar:
	aR = 0
	cP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aR, i(14844664), 4)))))
	m.T0[cP].(func(*base.Module, i, i, i))(m, x, aQ, aR)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = x
	goto b
O:
	aI = aH
	goto P
Q:
	X = aH
	goto R
n:
	aQ = 433701
	goto ar
m:
	aP = F + 4
	if aP != 0 {
		Y = aN + Y
		F = aP
		goto aq
	}
	goto n
	goto n
}
func Fn45853(m *base.Module, l0 int32) int32 {
	var bo u
	a := m.M
	var bp, bq, c, C, br, bs, aB, bt, aC, aD, D, V, d, aE, W, E i
	var aF, F, X, bu, r, aG, aH, bv, bw, G, aI, Y, bx, s, aJ, aK i
	var by, Z, e, H, K, aa, bz, aL, L, aM, ab, bA, t, aN, aO, bB i
	var N, ac, ad, aP, O, aQ, bC, aR, w, aS, bD, aT, aU, bE, bF, bG i
	var bH, bI, aV, ae, aW, af, x, f, y, aX, bJ, aY, bK, aZ, a0, P i
	var z, bL, o, bM, bN, bO, bP, bQ, a1, a2, bR, bS, a3, bT, bU, bV i
	var bW, bX, ag, bY, a4, a5, ah, ai, a6, aj, a7, ak, al, bZ, am, a8 i
	var a9, h, b0, b1, b2, b3, b4, b5, ba, l, b6, b7, b8, b9, ca, bb i
	var cb, cc, cd, bc, g, ce, cf, an, bd, cg, ao, be, n, bf, ap, ch i
	var ci, cj, bg, q, ck, aq, ar, cl, cm, as, bh, Q, bi, at, bj, au i
	var cn, av, aw, co, ax, ay, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy i
	var R, cz, bk, T, A, cA, bl, az, bm, aA, cB, cC i
	var cD, cE, cF, bn, cG, cH, cI j
	_, _, _, _, _, _, _, _ = bs, bu, bx, bA, cq, ct, cx, cC
	bp = 0
	bq = m.G0
	c = bq - 80
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	bs = Fn9559(m, br+4, bp)
	a = m.M
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 640, 4)))
	if aB == 0 {
		goto q
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 650, 1))))
	if bt != 0 {
		goto r
	}
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 4294967296
	aC = c + 56
	aD = 0
	D = aD
	V = aD
s:
	if D == 8 {
		R = V
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+64+D)), 0, 4)))
	*I(p.Add(a, v(u(c))+52)) = aC
	*J(p.Add(a, v(u(c))+56)) = 0
	aE = V
t:
	W = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if W == 0 {
		goto c
	}
	E = 18381848
	aF = E
	F = W
u:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	bu = base.B2i32(X < d)
	if X < d {
		goto v
	}
	r = F
w:
	if X < d {
		goto x
	}
	aG = 0
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(F+aG)), 0, 4)))
	if aH != 0 {
		aF = r
		F = aH
		goto u
	}
	if r != E {
		goto z
	}
A:
	G = W
	aI = E
B:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	bx = base.B2i32(Y < d)
	if Y < d {
		goto C
	}
	s = G
D:
	if Y < d {
		goto E
	}
	aJ = 0
F:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G+aJ)), 0, 4)))
	if aK != 0 {
		G = aK
		aI = s
		goto B
	}
	if s == E {
		goto c
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if d < by {
		goto c
	}
	Z = s + 24
h:
	e = Z
	H = aE
	K = 0
i:
	aa = 18382896
	bz = 0
	aL = *I(p.Add(a, k[42]))
	if aL == bz {
		N = aa
		goto d
	}
	L = aL
	aM = 18381848
G:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	bA = base.B2i32(ab < d)
	if ab < d {
		goto H
	}
	t = L
I:
	if ab < d {
		goto J
	}
	aN = 0
K:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L+aN)), 0, 4)))
	if aO != 0 {
		L = aO
		aM = t
		goto G
	}
	if t == 18381848 {
		N = aa
		goto d
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if d < bB {
		N = aa
		goto d
	}
	N = t + 24
d:
	if e == N {
		am = H
		a8 = K
		goto j
	}
	ac = e + 16
	ad = c + 56
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 4, 4)))
	if aP == 0 {
		goto k
	}
	O = aP
	aQ = ad
L:
	bC = Fn15126(m, O+16, ac)
	a = m.M
	aR = base.I32_extend8_s(bC)
	if aR < 0 {
		goto M
	}
	w = O
N:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(aR)>>29)&4)), 0, 4)))
	if aS != 0 {
		O = aS
		aQ = w
		goto L
	}
	if w == ad {
		goto k
	}
	bD = Fn15126(m, ac, w+16)
	a = m.M
	if -1 < base.I32_extend8_s(bD) {
		aT = w
		goto O
	}
k:
	aT = ad
O:
	if aT != aC {
		ah = H
		ai = K
		goto P
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	bE = i(*S(p.Add(a, v(u(e))+27)))
	if bE < 0 {
		goto Q
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = bF
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = cD
R:
	*I(p.Add(a, v(u(c))+44)) = aU
	aV = c + 32
	ae = c + 56
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 4, 4)))
	if aW != 0 {
		goto S
	}
	P = ae
	z = ae
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = P
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bL != 0 {
		goto T
	}
	o = Fn9012(m, 32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto U
	}
	cF = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = cF
	bn = 0
	*J(p.Add(a, u(o))) = bn
	a1 = c + 40
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = cG
	a2 = 0
	*I(p.Add(a, u(a1))) = a2
	*J(p.Add(a, v(u(c))+32)) = bn
	*I(p.Add(a, u(z))) = o
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(o))+8)) = bR
	bS = *I(p.Add(a, v(u(c))+52))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	if a3 == a2 {
		goto V
	}
	*I(p.Add(a, v(u(c))+52)) = a3
V:
	bT = *I(p.Add(a, v(u(c))+56))
	Fn13373(m, bT, o)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+60)) = bU + 1
T:
	bV = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bV {
		goto W
	}
	bW = *I(p.Add(a, v(u(c))+32))
	bX = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
W:
	ag = Fn45852(m, aU, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto f
	}
	a4 = base.B2i32(ag == 1)
	a5 = base.B2i32(ag == -1)
	if ag != 0 {
		am = a4
		a8 = a5
		goto j
	}
	ah = a4
	ai = a5
P:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if a6 == 0 {
		goto X
	}
	aj = a6
Y:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if a7 != 0 {
		aj = a7
		goto Y
	}
	e = aj
	H = ah
	K = ai
	goto i
b:
	cz = 0
	bk = *I(p.Add(a, k[43]))
	*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))) = b(cz)
	T = bk + 4
Z:
	bo++
	if bo&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	bl = 0
	az = A & 2147483647
	if az == 1 {
		goto aa
	}
	bm = A + -1
ab:
	if az == 2147483647 {
		goto ac
	}
	aA = bm
ad:
	cB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(A), base.Ui32(aA)))
	if A != cB {
		goto Z
	}
	if aA != 0 {
		goto l
	}
	if cA != 0 {
		goto ae
	}
	if -1 < A {
		goto l
	}
ae:
	cC = Fn9368(m, T, az)
	a = m.M
l:
	m.G0 = c + 80
	return R & 1
r:
	bb = Fn45594(m, 18381844, aB)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if bb == 0 {
		goto af
	}
	cc = Fn45852(m, bb, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	R = base.B2i32(cc == 1)
	goto b
f:
	b5 = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = c + 52
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if l == 0 {
		goto ag
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn45590(m, ba, b6)
	a = m.M
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn45590(m, ba, b7)
	a = m.M
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 27, 1))))
	if -1 < b8 {
		goto ah
	}
	b9 = *I(p.Add(a, v(u(l))+16))
	ca = *I(p.Add(a, v(u(l))+24))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
ah:
	Fn9018(m, l, 32)
	a = m.M
ag:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
a:
	return 0
ai:
	a9 = c + 52
	h = *I(p.Add(a, v(u(c))+56))
	if h == 0 {
		goto aj
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn45590(m, a9, b0)
	a = m.M
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn45590(m, a9, b1)
	a = m.M
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if -1 < b2 {
		goto ak
	}
	b3 = *I(p.Add(a, v(u(h))+16))
	b4 = *I(p.Add(a, v(u(h))+24))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
ak:
	Fn9018(m, h, 32)
	a = m.M
aj:
	D = D + 4
	V = am
	goto s
c:
	Z = 18382896
	goto h
v:
	r = aF
	goto w
x:
	aG = 4
	goto y
z:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if d < bv {
		goto A
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	Z = bw
	goto h
C:
	s = aI
	goto D
E:
	aJ = 4
	goto F
al:
	if a8&1 != 0 {
		aE = am
		goto t
	}
	goto ai
H:
	t = aM
	goto I
J:
	aN = 4
	goto K
j:
	goto al
M:
	w = aQ
	goto N
Q:
	bG = *I(p.Add(a, v(u(e))+16))
	bH = *I(p.Add(a, v(u(e))+20))
	Fn7948(m, c+32, bG, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto f
	}
	goto R
U:
	bN = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bO {
		goto am
	}
	bP = *I(p.Add(a, v(u(c))+32))
	bQ = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto f
S:
	x = ae
	y = aW
	af = x
	f = y
m:
	aX = f + 16
	bJ = Fn15126(m, aV, aX)
	a = m.M
	if -1 < base.I32_extend8_s(bJ) {
		goto an
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aY != 0 {
		x = f
		y = aY
		af = x
		f = y
		goto m
	}
	P = f
	z = f
	goto e
ao:
	P = f
	z = aZ
	goto e
an:
	bK = Fn15126(m, aX, aV)
	a = m.M
	if -1 < base.I32_extend8_s(bK) {
		P = f
		z = af
		goto e
	}
	aZ = f + 4
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if a0 != 0 {
		x = aZ
		y = a0
		af = x
		f = y
		goto m
	}
	goto ao
X:
	ak = e
ap:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if base.B2i32(ak == bZ) == 0 {
		ak = al
		goto ap
	}
	e = al
	H = ah
	K = ai
	goto i
af:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if bc == 64 {
		goto aq
	}
	if bc != 2 {
		goto ar
	}
aq:
	g = Fn9626(m, c+32)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	an = 0
	bd = Fn64572(m, cf, 65536, an, an)
	a = m.M
	if bd == an {
		goto as
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 2
as:
	cg = *I(p.Add(a, u(g)))
	ao = 0
	be = Fn64572(m, cg, 2, ao, ao)
	a = m.M
	if be == ao {
		goto at
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = 10899
at:
	n = 35
au:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[44]))), 0, 1))))
	if bf == 47 {
		goto n
	}
	if bf == 92 {
		goto n
	}
	n = n + -1
	goto au
av:
	cx = Fn9629(m, g)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	R = 0
	goto b
ar:
	cv = *I(p.Add(a, v(u(C))+640))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = cv
	Fn52178(m, 3074, 0, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	R = 1
	goto b
n:
	ap = 0
	if (n+-3)&-5 != 17 {
		q = ap
		goto g
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[45]))), 0, 1))))
	if ch != 112 {
		q = ap
		goto g
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[46]))), 0, 1))))
	if ci != 108 {
		q = ap
		goto g
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[47]))), 0, 1))))
	if cj == 95 {
		goto aw
	}
	bg = 0
ax:
	q = bg
g:
	if q == 0 {
		goto o
	}
	ck = *I(p.Add(a, u(g)))
	aq = 0
	ar = Fn64572(m, ck, 512, aq, aq)
	a = m.M
	if ar == aq {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = q
	cl = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = cl
o:
	cm = *I(p.Add(a, u(g)))
	as = 0
	bh = Fn64572(m, cm, 128, as, as)
	a = m.M
	if bh == as {
		goto ay
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = 8873
ay:
	Q = 31
az:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[47]))), 0, 1))))
	if bi == 47 {
		goto p
	}
	if bi == 92 {
		goto p
	}
	at = -1
	bj = Q + at
	if bj != at {
		Q = bj
		goto az
	}
	au = at
aA:
	cn = *I(p.Add(a, u(g)))
	av = 0
	aw = Fn64572(m, cn, 64, av, av)
	a = m.M
	if aw == av {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = 30 - au
	*I(p.Add(a, u(aw))) = au + 519067
aB:
	co = *I(p.Add(a, u(g)))
	ax = 0
	ay = Fn64572(m, co, 256, ax, ax)
	a = m.M
	if ay == ax {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 20
	*I(p.Add(a, u(ay))) = 447713
aC:
	cp = *I(p.Add(a, v(u(C))+640))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = cp
	cq = Fn9627(m, g, 10899, c+16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto aD
	}
	goto av
aw:
	bg = 305676
	goto ax
aD:
	cs = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = Fn9629(m, g)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
p:
	au = Q
	goto aA
aa:
	bm = bl
	goto ab
ac:
	aA = bl
	goto ad
}
func Fn52333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bc, bd, c, be, aq, D, bf, ar, R, S, bg, bh, E, n, F, as i
	var d, o, T, e, q, bi, bj, bk, r, bl, bm, bn, s, bo, bp, bq i
	var t, at, br, bs, w, bt, bu, bv, bw, x, bx, by, bz, au, av, bA i
	var U, V, bB, y, bC, bD, bE, W, X, aw, G, bF, bG, bH, bI, bJ i
	var Y, ax, ay, bK, bL, bM, Z, az, aA, bN, bO, bP, bQ, aB, aC, H i
	var bR, aa, g, bS, ab, bT, bU, h, aD, bV, aE, aF, z, aG, aH, bW i
	var aI, J, bX, ac, K, ad, bY, bZ, A, b0, b1, b2, aJ, aK, ae, b3 i
	var b4, L, b5, af, j, b6, ag, b7, b8, l, N, b9, aL, ah, ai, ca i
	var aM, aN, aj, cb, aO, aP, O, cc, ak, aQ, P, al, cd, ce, C, cf i
	var aR, cg, ch, aS, aT, aU, aV, aW, am, Q, aX, aY, aZ, ci, cj, an i
	var a0, a1, a2, a3, ck, a4, ao, ap, cl, cm, cn, co, a5, a6, a7, a8 i
	var cp, a9, ba, cq, cr, bb, cs, f i
	_, _ = bh, bL
	bc = 0
	bd = m.G0
	c = bd - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(bc)
	if l6 != 0 {
		goto t
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = be - aq
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = 2
	R = c + 12
	S = c + 8
	bg = 18401548
	bh = 18401560
	E = c + 7
	n = 0
	*I(p.Add(a, base.MemoryEA(m, 18401560, 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, 18401548, 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = n
	if D < ar {
		G = D
		goto f
	}
	F = bf + aq<<(uint(ar)%32)
	as = n
	d = D
	o = 0
i:
	T = F + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	q = 0
u:
	if q == 13 {
		goto v
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 1))))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[48]))), 0, 1))))
	if bi == bj {
		q = q + 1
		goto u
	}
w:
	bk = *I(p.Add(a, u(R)))
	if bk != 0 {
		goto j
	}
	r = 0
x:
	if r == 16 {
		goto y
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[49]))), 0, 1))))
	if bl == bm {
		r = r + 1
		goto x
	}
j:
	bn = *I(p.Add(a, u(S)))
	if bn != 0 {
		goto k
	}
	s = 0
z:
	if s == 22 {
		goto A
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[50]))), 0, 1))))
	if bo == bp {
		s = s + 1
		goto z
	}
k:
	bq = *I(p.Add(a, k[51]))
	if bq != 0 {
		goto l
	}
	t = 0
B:
	at = 24
	if t != at {
		goto C
	}
	W = bg
	X = at
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = e + X
	aw = o + 1
D:
	if 2 < d {
		F = T
		d = d + -1
		o = aw
		goto i
	}
	G = 1
f:
	bF = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = D - G + bF
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18401548, 4)))
	if bG != 0 {
		goto E
	}
	bH = Fn9252(m, 759876)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, k[51])) = bH
E:
	bJ = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18401564, 1))))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ax == bJ {
		Z = Y
		goto n
	}
	if Y&1 != 0 {
		Z = Y
		goto n
	}
	ay = Fn52335(m, ax, 18401568)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if ay != 0 {
		f = ay
		goto b
	}
	bL = 0
	*I(p.Add(a, k[52])) = 18401568
	bM = i(*B(p.Add(a, k[53])))
	Z = bM
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if az == 0 {
		goto o
	}
	if Z&1 != 0 {
		goto o
	}
	aA = Fn52335(m, az, 18402080)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aA != 0 {
		f = aA
		goto b
	}
	*I(p.Add(a, k[54])) = 18402080
o:
	bO = 1
	*B(p.Add(a, k[53])) = b(bO)
	Fn52336(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	aB = *I(p.Add(a, k[51]))
	if aB == bQ {
		goto g
	}
	aC = Fn9478(m, aB)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aa = *I(p.Add(a, v(u(H))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = (bS<<3 + 11) & -8
	if u(bR-aa) < u(ab) {
		goto F
	}
	*I(p.Add(a, v(u(H))+4)) = aa + ab
	h = aa
G:
	if h == 0 {
		goto d
	}
	aD = 0
	bV = *I(p.Add(a, u(g)))
	if bV == aD {
		ae = aD
		goto H
	}
	aE = aC + 1
	aF = 0
	z = aF
	aG = aF
I:
	aH = h + z
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bW+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = aI
	J = *I(p.Add(a, u(l4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	ac = *I(p.Add(a, v(u(J))+4))
	K = Fn9478(m, aI)
	a = m.M
	ad = (K+aC)&-8 + 8
	if u(bX-ac) < u(ad) {
		goto J
	}
	*I(p.Add(a, v(u(J))+4)) = ac + ad
	A = ac
K:
	if A == 0 {
		goto d
	}
	b0 = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+(z+b0<<2))), 0, 4))) = A
	if K == 0 {
		goto L
	}
	b1 = *I(p.Add(a, u(aH)))
	base.MemoryCopy(m, A, b1, K)
L:
	if aE == 0 {
		goto M
	}
	b2 = *I(p.Add(a, k[51]))
	base.MemoryCopy(m, A+K, b2, aE)
M:
	aJ = aG + 1
	aK = *I(p.Add(a, u(g)))
	if u(aJ) < u(aK) {
		z = z + 4
		aG = aJ
		goto I
	}
	ae = aK << 1
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = h
	*I(p.Add(a, u(g))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(h+ae<<2)), 0, 4))) = 0
g:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aU == 0 {
		goto h
	}
	aV = aU
	aW = 0
	am = l0
N:
	if aV&255 == 47 {
		goto O
	}
	Q = aW
P:
	aX = am + 1
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if aY != 0 {
		aV = aY
		aW = Q
		am = aX
		goto N
	}
	if Q == 0 {
		goto h
	}
	if Q-l0 == -1 {
		goto h
	}
	aZ = 0
	ci = Fn52337(m, l4, aZ, l0, l6)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci < 0 {
		goto c
	}
	f = aZ
b:
	m.G0 = c + 16
	return f
d:
	f = 2
	goto b
t:
	b3 = 0
	b4 = *I(p.Add(a, base.MemoryEA(m, 0, 18401560, 4)))
	if b4 == b3 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	af = *I(p.Add(a, v(u(L))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	ag = (b6<<2 + 19) & -8
	if u(b5-af) < u(ag) {
		goto Q
	}
	*I(p.Add(a, v(u(L))+4)) = af + ag
	l = af
R:
	if l == 0 {
		goto d
	}
	N = *I(p.Add(a, u(j)))
	if N == 0 {
		goto S
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	aL = N
	ah = l
	ai = b9
T:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = ca
	aM = 4
	aN = aL + -1
	if aN != 0 {
		aL = aN
		ah = ah + aM
		ai = ai + aM
		goto T
	}
S:
	aj = l + N<<2
	cb = 0
	aO = *I(p.Add(a, k[55]))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = aO
	aP = *I(p.Add(a, k[51]))
	if aP == cb {
		aS = N
		goto U
	}
	O = *I(p.Add(a, u(l4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ak = *I(p.Add(a, v(u(O))+4))
	aQ = Fn9478(m, aP)
	a = m.M
	P = Fn9478(m, aO)
	a = m.M
	al = (aQ+P)&-8 + 8
	if u(cc-ak) < u(al) {
		goto V
	}
	*I(p.Add(a, v(u(O))+4)) = ak + al
	C = ak
W:
	if C == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+4)), 0, 4))) = C
	if P == 0 {
		goto X
	}
	cf = *I(p.Add(a, u(aj)))
	base.MemoryCopy(m, C, cf, P)
X:
	aR = aQ + 1
	if aR == 0 {
		goto Y
	}
	cg = *I(p.Add(a, k[51]))
	base.MemoryCopy(m, C+P, cg, aR)
Y:
	ch = *I(p.Add(a, u(j)))
	aS = ch + 1
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = l
	aT = aS + 1
	*I(p.Add(a, u(j))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aT<<2)), 0, 4))) = 0
	goto g
v:
	if o != 0 {
		goto w
	}
	aw = 1
	goto D
y:
	if l7 != 0 {
		goto j
	}
	W = R
	X = 16
	goto m
A:
	if l7 != 0 {
		goto k
	}
	W = S
	X = 22
	goto m
l:
	w = 0
Z:
	if w == 16 {
		goto aa
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[56]))), 0, 1))))
	if bt == bu {
		w = w + 1
		goto Z
	}
ab:
	bw = *I(p.Add(a, k[55]))
	if bw != 0 {
		goto p
	}
	x = 0
ac:
	if x == 13 {
		goto ad
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[57]))), 0, 1))))
	if bx == by {
		x = x + 1
		goto ac
	}
p:
	if d < 2 {
		goto e
	}
	if l7 != 0 {
		goto e
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bA&1 == 0 {
		goto e
	}
	U = T
	V = d
ae:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	y = 0
af:
	if y == 13 {
		goto ag
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB+y)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[48]))), 0, 1))))
	if bC == bD {
		y = y + 1
		goto af
	}
	if 2 < V {
		U = U + 4
		V = V + -1
		goto ae
	}
e:
	G = d
	goto f
C:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[58]))), 0, 1))))
	if br == bs {
		t = t + 1
		goto B
	}
	goto l
q:
	av = d + -1
	if 2 < d {
		F = T
		as = au
		d = av
		o = o + 1
		goto i
	}
	G = av
	goto f
aa:
	if as&1 != 0 {
		goto ab
	}
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(bv)
	au = 0
	goto q
ad:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bz != 0 {
		goto p
	}
	*I(p.Add(a, k[55])) = e + 13
	au = 1
	goto q
ag:
	bE = 0
	*B(p.Add(a, u(E))) = b(bE)
	goto e
a:
	return 0
F:
	bT = Fn52150(m, H, ab)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	h = bT
	goto G
J:
	bY = Fn52150(m, J, ad)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	A = bY
	goto K
Q:
	b7 = Fn52150(m, L, ag)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	l = b7
	goto R
V:
	cd = Fn52150(m, O, al)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	C = cd
	goto W
c:
	bb = 1
	Fn52183(m, bb, 48, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = bb
	goto b
h:
	an = 0
	a0 = *I(p.Add(a, k[54]))
	if a0 == an {
		goto ah
	}
	a1 = 9359917
	a2 = 0
	a3 = Fn52338(m, l4, a1, a1, a0, a2, l6, a2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if a3 < 0 {
		goto c
	}
	if a3 == 0 {
		goto r
	}
	ba = 18401544
ai:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	*I(p.Add(a, u(c))) = cq
	Fn52183(m, 1, 47, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto c
O:
	Q = am
	goto P
r:
	f = 0
	goto b
ah:
	if l7 != 0 {
		f = an
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if a4 == 0 {
		f = an
		goto b
	}
	ao = l5 + 4
	ap = a4
aj:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if cl == 0 {
		goto ak
	}
	cm = Fn52337(m, l4, ap, l0, l6)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm < 0 {
		goto c
	}
s:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if a9 != 0 {
		ao = ao + 4
		ap = a9
		goto aj
	}
	goto r
ak:
	co = 0
	a5 = *I(p.Add(a, k[52]))
	if a5 == co {
		goto s
	}
	a6 = 9359917
	a7 = 0
	a8 = Fn52338(m, l4, a6, a6, a5, a7, l6, a7)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a8 < 0 {
		goto c
	}
	if a8 == 0 {
		goto s
	}
	ba = 18401552
	goto ai
}
func Fn52348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ao, bf, c, bg, ap, bh, C, D, bi, bj, bk, bl, bm, aq, d, R i
	var S, T, U, E, n, F, ar, e, o, V, f, q, bn, bo, bp, r i
	var bq, br, bs, s, bt, bu, bv, t, as, bw, bx, w, by, bz, bA, bB i
	var x, bC, bD, bE, at, bF, W, X, bG, y, bH, bI, bJ, Y, Z, au i
	var av, bK, aa, aw, ax, bL, ay, bM, bN, bO, az, bP, bQ, bR, aA, bS i
	var bT, bU, aB, aC, bV, aD, aE, aF, bW, ab, aG, bX, ac, bY, bZ, aH i
	var aI, ad, b0, b1, g, aJ, b2, b3, G, b4, ae, aK, b5, aL, b6, aM i
	var b7, aN, H, aO, K, b8, b9, aP, aQ, ca, cb, af, aR, aS, cc, aT i
	var z, cd, aU, ce, ag, aV, aW, aX, aY, cf, cg, ch, ah, aZ, h, L i
	var ci, a0, ai, cj, a1, ck, cl, cm, cn, a2, aj, a3, a4, co, N, a5 i
	var a6, ak, l, al, A, a7, a8, a9, ba, O, P, bb, bc, cp, bd, cq i
	var cr, cs, am, be, ct, cu, cv, cw, cx, cy, an, cz, cA i
	var Q, cB j
	_, _, _, _, _ = b4, ci, cm, cq, ct
	ao = 0
	bf = m.G0
	c = bf - 1040
	m.G0 = c
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+644)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 8))) = Q
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18401536, 4)))
	*I(p.Add(a, v(u(c))+632)) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = Q
	*J(p.Add(a, v(u(c))+616)) = Q
	*I(p.Add(a, v(u(c))+612)) = ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*B(p.Add(a, v(u(c))+63)) = b(ao)
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18401540, 1))))
	D = Fn52349(m, l4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	bj = *I(p.Add(a, u(l2)))
	if bj < 2 {
		d = 0
		goto g
	}
	bk = *I(p.Add(a, u(l3)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	bm = Fn9471(m, bl, 111561)
	a = m.M
	if bm != 0 {
		d = 0
		goto g
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18401556, 1))) = b(aq)
	d = aq
g:
	R = c + 608
	S = c + 604
	T = c + 600
	U = c + 596
	E = c + 63
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = n
	if ap < 2 {
		goto d
	}
	F = bh
	ar = n
	e = ap
	o = 0
h:
	V = F + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	q = 0
s:
	if q == 13 {
		goto t
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[48]))), 0, 1))))
	if bn == bo {
		q = q + 1
		goto s
	}
u:
	bp = *I(p.Add(a, u(R)))
	if bp != 0 {
		goto i
	}
	r = 0
v:
	if r == 16 {
		goto w
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 1))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[49]))), 0, 1))))
	if bq == br {
		r = r + 1
		goto v
	}
i:
	bs = *I(p.Add(a, u(S)))
	if bs != 0 {
		goto j
	}
	s = 0
x:
	if s == 22 {
		goto y
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[50]))), 0, 1))))
	if bt == bu {
		s = s + 1
		goto x
	}
j:
	bv = *I(p.Add(a, u(T)))
	if bv != 0 {
		goto k
	}
	t = 0
z:
	as = 24
	if t != as {
		goto A
	}
	Y = T
	Z = as
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = f + Z
	au = o + 1
B:
	if 2 < e {
		F = V
		e = e + -1
		o = au
		goto h
	}
d:
	*I(p.Add(a, v(u(c))+620)) = 111583
	av = 0
	*I(p.Add(a, v(u(c))+616)) = av
	*I(p.Add(a, v(u(c))+624)) = l1
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bK == av {
		goto C
	}
	aa = l1 + 4
	aw = 0
D:
	ax = aw + 1
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if bL != 0 {
		aa = aa + 4
		aw = ax
		goto D
	}
	*I(p.Add(a, v(u(c))+616)) = ax
C:
	*I(p.Add(a, v(u(c))+584)) = l4
	*I(p.Add(a, v(u(c))+592)) = c + 616
	*I(p.Add(a, v(u(c))+588)) = c + 632
	ay = Fn52333(m, l0, l2, l3, c+612, c+584, D, 0, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ay != 0 {
		an = ay
		goto m
	}
	bN = i(*B(p.Add(a, k[59])))
	if bN != 1 {
		goto b
	}
	bO = i(*B(p.Add(a, v(u(c))+63)))
	if bO&1 != 0 {
		goto b
	}
	az = Fn9252(m, 933899)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if az == 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+48)) = az
	bQ = Fn9423(m, c+64, 512, 202486, c+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aB = bQ
F:
	if aB == 0 {
		goto b
	}
	aC = Fn52333(m, c+64, l2, l3, c+612, c+584, D, 1, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if aD == 0 {
		goto G
	}
	aE = 0
	*I(p.Add(a, u(l4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4))) = aE
	aF = 18399584
	*I(p.Add(a, v(u(l4))+8)) = aF
	*I(p.Add(a, v(u(l4))+4)) = aF
	bW = *I(p.Add(a, v(u(l4))+16))
	*I(p.Add(a, v(u(l4))+12)) = bW
	ab = aD
H:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	Fn9058(m, ab)
	a = m.M
	if aG != 0 {
		ab = aG
		goto H
	}
G:
	an = aC
m:
	cz = *I(p.Add(a, v(u(c))+636))
	if -1 < cz {
		goto I
	}
	cA = *I(p.Add(a, v(u(c))+640))
	Fn9058(m, cA)
	a = m.M
I:
	m.G0 = c + 1040
	return an
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cw = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 4)))
	if -1 < cx {
		goto J
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	Fn9058(m, cy)
	a = m.M
J:
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	return 0
o:
	cc = 0
	aT = *I(p.Add(a, v(u(c))+644))
	z = *I(p.Add(a, v(u(c))+636))
	cd = i(*B(p.Add(a, k[60])))
	if cd != 1 {
		ag = aT
		goto K
	}
	if z < 0 {
		goto L
	}
	aU = z
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+aU<<2+4)), 0, 4))) = 1409341
	ce = *I(p.Add(a, v(u(c))+644))
	ag = ce
K:
	if af == 0 {
		ah = cc
		aZ = ag
		h = z
		goto N
	}
	aV = af<<2 + -4
	if aV == 0 {
		goto O
	}
	if z < 0 {
		goto P
	}
	aW = z
Q:
	aX = 2
	aY = 4
	base.MemoryCopy(m, g+aW<<(uint(aX)%32)+C<<(uint(aX)%32)+aY, aR+aY, aV)
O:
	cf = *I(p.Add(a, u(l2)))
	cg = *I(p.Add(a, v(u(c))+644))
	ch = *I(p.Add(a, v(u(c))+636))
	ah = cf
	aZ = cg
	h = ch
N:
	L = 0
	ci = base.B2i32(h < L)
	if h < L {
		goto R
	}
	a0 = h
S:
	ai = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(g+a0<<(uint(ai)%32)+ah<<(uint(ai)%32)+C<<(uint(ai)%32))), 0, 4))) = 0
	*I(p.Add(a, u(l3))) = g
	cj = *I(p.Add(a, v(u(c))+644))
	if h < L {
		goto T
	}
	a1 = h
U:
	*I(p.Add(a, u(l2))) = ah + C + a1
	if l5 == 0 {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = D
V:
	if d|aS != 0 {
		an = L
		goto m
	}
	ck = *I(p.Add(a, u(l3)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = cl
	cm = Fn9414(m, 9324594, c+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(l2)))
	if a2 < 2 {
		goto W
	}
	aj = 4
	a3 = 1
	a4 = a2
X:
	co = *I(p.Add(a, u(l3)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(co+aj)), 0, 4)))
	if N == 1409341 {
		am = a4
		goto Y
	}
	a5 = 441771
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if a6 != 0 {
		goto Z
	}
	bb = a5
	bc = 0
aa:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if bc-cp != 0 {
		goto ab
	}
	bd = 1410058
ac:
	*I(p.Add(a, u(c))) = bd
	cq = Fn9414(m, 1514087, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, u(l2)))
	am = cs
Y:
	be = a3 + 1
	if be < am {
		aj = aj + 4
		a3 = be
		a4 = am
		goto X
	}
W:
	ct = Fn9417(m, 10)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn9259(m, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto n
p:
	af = H
	aR = K
	aS = 1
	goto o
f:
	Fn52183(m, 1, 48, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn9259(m, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto n
t:
	if o != 0 {
		goto u
	}
	au = 1
	goto B
w:
	if d != 0 {
		goto i
	}
	Y = R
	Z = 16
	goto l
y:
	if d != 0 {
		goto j
	}
	Y = S
	Z = 22
	goto l
k:
	w = 0
ad:
	if w == 16 {
		goto ae
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[56]))), 0, 1))))
	if by == bz {
		w = w + 1
		goto ad
	}
af:
	bB = *I(p.Add(a, u(U)))
	if bB != 0 {
		goto q
	}
	x = 0
ag:
	if x == 13 {
		goto ah
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[57]))), 0, 1))))
	if bC == bD {
		x = x + 1
		goto ag
	}
q:
	if e < 2 {
		goto c
	}
	if d != 0 {
		goto c
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bF&1 == 0 {
		goto c
	}
	W = V
	X = e
ai:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	y = 0
aj:
	if y == 13 {
		goto ak
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+y)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[48]))), 0, 1))))
	if bH == bI {
		y = y + 1
		goto aj
	}
	if 2 < X {
		W = W + 4
		X = X + -1
		goto ai
	}
c:
	goto d
A:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 1))))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[58]))), 0, 1))))
	if bw == bx {
		t = t + 1
		goto z
	}
	goto k
r:
	if 2 < e {
		F = V
		ar = at
		e = e + -1
		o = o + 1
		goto h
	}
	goto d
ae:
	if ar&1 != 0 {
		goto af
	}
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(bA)
	at = 0
	goto r
ah:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bE != 0 {
		goto q
	}
	*I(p.Add(a, u(U))) = f + 13
	at = 1
	goto r
ak:
	bJ = 0
	*B(p.Add(a, u(E))) = b(bJ)
	goto c
b:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	ac = *I(p.Add(a, v(u(l4))+4))
	bY = *I(p.Add(a, u(l2)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4)))
	aH = *I(p.Add(a, v(u(c))+636))
	if aH < 0 {
		goto al
	}
	aI = aH
am:
	ad = ((C+bY+aI)<<2 + 11) & -8
	if u(bX-ac) < u(ad) {
		goto an
	}
	*I(p.Add(a, v(u(l4))+4)) = ac + ad
	g = ac
ao:
	if g == 0 {
		goto f
	}
	aJ = *I(p.Add(a, u(l3)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = b2
	b3 = *I(p.Add(a, v(u(c))+644))
	G = *I(p.Add(a, v(u(c))+636))
	b4 = base.B2i32(G < 0)
	if G < 0 {
		goto ap
	}
	ae = G
aq:
	if ae == 0 {
		aM = aJ
		goto ar
	}
	aK = ae << 2
	if aK == 0 {
		goto as
	}
	b5 = *I(p.Add(a, v(u(c))+640))
	if G < 0 {
		goto at
	}
	aL = c + 640
au:
	base.MemoryCopy(m, g+4, aL, aK)
as:
	b6 = *I(p.Add(a, u(l3)))
	aM = b6
ar:
	b7 = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, v(u(c))+612))
	H = b7 - aN
	*I(p.Add(a, u(l2))) = H
	aO = 2
	K = aM + aN<<(uint(aO)%32)
	*I(p.Add(a, u(l3))) = K
	if H < aO {
		goto p
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	b9 = Fn9471(m, b8, 111544)
	a = m.M
	if b9 != 0 {
		goto p
	}
	aP = K + 4
	*I(p.Add(a, u(l3))) = aP
	aQ = H + -1
	*I(p.Add(a, u(l2))) = aQ
	af = aQ
	aR = aP
	aS = 0
	goto o
E:
	aA = Fn9252(m, 927172)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aA == 0 {
		goto av
	}
	*I(p.Add(a, v(u(c))+32)) = aA
	bT = Fn9423(m, c+64, 512, 357402, c+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = bT
	goto F
av:
	base.MemoryFill(m, c+64, i(0), i(512))
	goto b
an:
	b0 = Fn52150(m, l4, ad)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = b0
	goto ao
al:
	aI = bZ
	goto am
ap:
	ae = b3
	goto aq
at:
	aL = b5
	goto au
L:
	aU = aT
	goto M
P:
	aW = ag
	goto Q
R:
	a0 = aZ
	goto S
T:
	a1 = cj
	goto U
Z:
	ak = N + 1
	l = a5
	al = 9
	A = a6
aw:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A&255 != a7 {
		O = l
		P = A
		goto e
	}
	if a7 == 0 {
		O = l
		P = A
		goto e
	}
	if al == 0 {
		O = l
		P = A
		goto e
	}
	a8 = 1
	a9 = l + a8
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if ba != 0 {
		ak = ak + a8
		l = a9
		al = al + -1
		A = ba
		goto aw
	}
	O = a9
	P = 0
e:
	bb = O
	bc = P & 255
	goto aa
ab:
	bd = N
	goto ac
}
func Fn53314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, C, aM, P, n, Q, R, S, aN, D i
	var aO, aP, aQ, o, aR, aS, c, aT, E, aU, T, q, U, V, F, aV i
	var r, W, X, G, H, aW, aX, aY, Y, aZ, g, s, a0, h, t, Z i
	var aa, ab, ac, ad, w, a1, a2, K, L, a3, ae, af, f, a4, a5, ag i
	var a6, a7, l, ah, ai, aj, ak, N, a8, x, al, am, a9, ba, bb, bc i
	var bd, be, y, an, ao, ap, bf, bg, bh, bi, O, z, aq, ar, bj, A i
	var bk, bl, bm, d, as, at, au, av, aw, ax, ay, e, az, aA, aB, aC j
	var aD, aE, aF j
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	aI = i(*B(p.Add(a, v(u(l0))+12)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if aH|aI|aJ|aK == 0 {
		goto e
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	C = 8
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	P = aL<<(uint(C)%32) | aM
	n = *I(p.Add(a, v(u(l0))+16))
	Q = 24
	R = 65280
	S = n<<(uint(Q)%32) | n&R<<(uint(C)%32) | (i(u(n)>>(uint(C)%32))&R | i(u(n)>>(uint(Q)%32)))
	if S == -1 {
		goto f
	}
	if u(P) <= 37 {
		goto g
	}
f:
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((aN+-1)&(l0+16)) <= 37 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = S
	*I(p.Add(a, v(u(b))+32)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	bk = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+24)) = bk
	D = 0
	aO = Fn53750(m, b+32, l2, 4, D, D, b+24, l3, D)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 184, 4)))
	A = aQ + P + -8
c:
	m.G0 = b + 48
	return A
d:
	Fn54504(m, c+78, g, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+58))
	an = 24
	ao = 65280
	ap = 8
	Fn57541(m, c+58, y<<(uint(an)%32)|y&ao<<(uint(ap)%32)|(i(u(y)>>(uint(ap)%32))&ao|i(u(y)>>(uint(an)%32)))+-2, 4, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = *J(p.Add(a, u(l0)))
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	Fn57542(m, s, e<<(uint(az)%64)|e&aA<<(uint(aB)%64)|(e&aC<<(uint(aD)%64)|e&aE<<(uint(aF)%64))|(j(v(e)>>(uint(aF)%64))&aE|j(v(e)>>(uint(aD)%64))&aC|(j(v(e)>>(uint(aB)%64))&aA|j(v(e)>>(uint(az)%64)))), l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn57541(m, g+12, 5, 4, l3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn54500(m, l0+28, g, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	O = 8
	z = *I(p.Add(a, v(u(l0))+8))
	aq = 24
	ar = 65280
	Fn57541(m, l0+O, z<<(uint(aq)%32)|z&ar<<(uint(O)%32)|(i(u(z)>>(uint(O)%32))&ar|i(u(z)>>(uint(aq)%32)))+2, 4, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = s
	goto c
i:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = o
	*I(p.Add(a, v(u(b))+32)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 204
	*I(p.Add(a, v(u(b))+40)) = 509650
	bl = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = bl
	aR = Fn53750(m, b+32, l2, 4, o, o, b+16, l3, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 184, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	E = 8
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 93, 1))))
	T = aT<<(uint(E)%32) | aU
	q = *I(p.Add(a, v(u(c))+88))
	U = 24
	V = 65280
	F = q<<(uint(U)%32) | q&V<<(uint(E)%32) | (i(u(q)>>(uint(E)%32))&V | i(u(q)>>(uint(U)%32)))
	if F == -1 {
		goto k
	}
	if u(T) <= 37 {
		goto j
	}
k:
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((aV+-1)&(c+88)) <= 37 {
		goto i
	}
	if F == -1 {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+38))
	*I(p.Add(a, v(u(b))+36)) = F
	W = 24
	X = 65280
	G = 8
	*I(p.Add(a, v(u(b))+32)) = r<<(uint(W)%32) | r&X<<(uint(G)%32) | (i(u(r)>>(uint(G)%32))&X | i(u(r)>>(uint(W)%32)))
	*I(p.Add(a, v(u(b))+44)) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	bm = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = bm
	H = 0
	aW = Fn53750(m, b+32, l2, 4, H, H, b+G, l3, H)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Y = -1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 184, 4)))
	g = aZ + T
	s = g + -8
	a0 = 0
	h = *I(p.Add(a, k[61]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s&(a0-h))), 4, 4)))
	Z = 24
	aa = 65280
	ab = 8
	if u(h) < 32769 {
		goto l
	}
	ac = 4194304
m:
	if u(h) < 16385 {
		goto n
	}
	ad = ac
o:
	w = base.I32_div_u_s(ad, h)
	a1 = base.I32_div_u_s((h+Y)&s+-150, i(u(w<<1+7)>>3)+24)
	if (aY&131071+Y)&(t<<(uint(Z)%32)|t&aa<<(uint(ab)%32)|(i(u(t)>>(uint(ab)%32))&aa|i(u(t)>>(uint(Z)%32)))+a1*w) != 0 {
		goto b
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if a2&5 != 0 {
		goto b
	}
	if u(w) < 3 {
		goto d
	}
	K = 2
	L = 4
p:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+16+i(u(K)>>2))), 0, 1))))
	if i(u(a3)>>(uint(L&6)%32))&1 == 0 {
		goto b
	}
	ae = K + 1
	if u(w) <= u(ae) {
		goto d
	}
	K = ae
	L = L + 2
	goto p
a:
	return 0
b:
	af = 0
	f = Fn53312(m, l1, l2, af, l3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if f == 0 {
		A = af
		goto c
	}
	d = *J(p.Add(a, u(l0)))
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	Fn57542(m, f, d<<(uint(as)%64)|d&at<<(uint(au)%64)|(d&av<<(uint(aw)%64)|d&ax<<(uint(ay)%64))|(j(v(d)>>(uint(ay)%64))&ax|j(v(d)>>(uint(aw)%64))&av|(j(v(d)>>(uint(au)%64))&at|j(v(d)>>(uint(as)%64)))), l3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = 4
	Fn57541(m, f+20, ag, ag, l3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn54500(m, l0+12, f+8, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = *I(p.Add(a, k[61]))
	if u(l) < 32769 {
		goto q
	}
	ah = 4194304
r:
	if u(l) < 16385 {
		goto s
	}
	ai = ah
t:
	aj = base.I32_div_u_s(ai, l)
	ak = 1
	N = 24
	a8 = base.I32_div_u_s((l+-1)&f+-150, i(u(aj<<(uint(ak)%32)+7)>>3)+N)
	x = *I(p.Add(a, base.MemoryEA(m, v(u((0-l)&f)), 4, 4)))
	al = 65280
	am = 8
	Fn53313(m, l0, l1, l2, (a8+ak)*aj+(x<<(uint(N)%32)|x&al<<(uint(am)%32)|(i(u(x)>>(uint(am)%32))&al|i(u(x)>>(uint(N)%32)))), l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	A = f
	goto c
l:
	ac = 2097152
	goto m
n:
	ad = 1048576
	goto o
q:
	ah = 2097152
	goto r
s:
	ai = 1048576
	goto t
}
func Fn55934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aL, c, t, d, e, aM, T, aN, aO, w, aP, aQ, aR, V, W, aS i
	var X, aT, n, aU, Y, Z, aV, x, aa, ab, ac, ad, y, aW, z, o i
	var ae, af, A, ag, ah, C, aX, aY, D, E, q, aZ, a0, a1, F, ai i
	var aj, ak, r, a2, a3, al, am, G, an, ao, ap, aq, f, l, a4, a5 i
	var a6, a7, ar, a8, K, a9, as, ba, at, bb, au, g, bc, L, s, av i
	var aw, bd, be, ax, bf, bg, N, ay, bh, bi, az, aA, O, bj, aB, bk i
	var aC, bl, aD, P, bm, bn, bo, bp, bq, br, aE, bs, bt, bu, aF, Q i
	var bv, aG, bw, R, bx, by, bz, aH, aI, aJ, S, bA, aK, k, bB i
	var bC, bD, bE, bF j
	_ = bs
	aL = m.G0
	c = aL - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 289
	*I(p.Add(a, v(u(c))+20)) = 512983
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 100
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	d = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(c))+28)) = 0
	bC = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = bC
	e = Fn59087(m, l0, d, c+32, -1, c+8, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l1 != 0 {
		goto j
	}
	T = -6
k:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 1))))
	aO = aN & 240
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(aO)
	w = e + 8
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w+aP<<2)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l3 == 0 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	V = 1502
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 2))))
	X = Fn57923(m, W, l0, d, e, aS, c+28)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l4 != 4 {
		goto l
	}
	if X < 0 {
		k = V
		goto b
	}
l:
	if l4 != 3 {
		goto c
	}
	if X < 1 {
		k = V
		goto b
	}
c:
	n = aR&1073741823 + aQ&268435455
	if l5 == 0 {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if aU == 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if u(16384-Z) < u(n+8) {
		goto m
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l5+Y<<2)), 0, 4)))
	z = Z
	o = aV
e:
	ae = o + z
	*I(p.Add(a, u(l7))) = (ae+n+15)&-8 - o
	q = ae
f:
	aZ = *I(p.Add(a, v(u(e))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w+aZ<<2)), 0, 4)))
	a1 = *I(p.Add(a, v(u(e))+8))
	F = a1 & 1073741823
	ai = a0&268435455 + F
	if ai == 0 {
		goto n
	}
	base.MemoryCopy(m, q, l0-F, ai)
n:
	aj = *I(p.Add(a, v(u(e))+4))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 2))))
	if u(aj) < u(ak) {
		goto o
	}
	r = ak
p:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if a2&4 == 0 {
		G = r
		goto q
	}
	a3 = *I(p.Add(a, v(u(d))+40))
	al = i(u(a3)>>10) & 1023
	if u(al) < u(r) {
		goto r
	}
	am = r
s:
	G = am
q:
	an = 10
	if G == 0 {
		k = an
		goto b
	}
	ao = q + F
	ap = e + 12
	aq = 0
	f = aq
	l = aq
t:
	a4 = *I(p.Add(a, v(u(l2))+4))
	if a4 != 0 {
		ar = f
		goto u
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+l)), 0, 4)))
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 12, 2))))
	ar = a7 & 1023
u:
	a8 = *I(p.Add(a, v(u(d))+44))
	K = a8 & 67108864
	if K == 0 {
		g = f
		goto v
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	as = a9 + l
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 4)))
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(as+8)), 0, 2))))
	if bb&4095 != 0 {
		goto w
	}
	au = at & 32767
x:
	g = au
v:
	if g != 0 {
		goto y
	}
	L = 0
z:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ap+g<<2)), 0, 4)))
	if -1 < s {
		goto A
	}
	*I(p.Add(a, v(u(c))+16)) = -1
B:
	O = ao + L
g:
	if K == 0 {
		P = f
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	aB = bj + l
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB+8)), 0, 2))))
	if bl&4095 != 0 {
		goto D
	}
	aD = aC & 32767
E:
	P = aD
C:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = 156
	*I(p.Add(a, v(u(c))+440)) = 340804
	bE = *J(p.Add(a, v(u(c))+440))
	*J(p.Add(a, u(c))) = bE
	Fn57954(m, d, e, P, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ap+P<<2)), 0, 4)))
	if bo&1073741824 != 0 {
		goto F
	}
	bp = *I(p.Add(a, v(u(c))+16))
	aI = O
	aJ = bp
G:
	S = bm + ar*20
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = aJ
	bA = 0
	*B(p.Add(a, v(u(S))+4)) = b(bA)
	*I(p.Add(a, u(S))) = aI
	aK = f + 1
	if G != aK {
		f = aK
		l = l + 12
		goto t
	}
	k = an
b:
	m.G0 = c + 448
	return k
a:
	return 0
j:
	T = -5
	goto k
H:
	Fn58989(m, 869532, 512983, 386)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	ah = (n + 7) & 2147483640
	bD = j(*U(p.Add(a, v(u(A))+28)))
	if v(base.I64_extend_i32_u(ag)+base.I64_extend_i32_u(ah)) <= v(bD) {
		D = A
		E = ag
		goto h
	}
	C = Fn59052(m, af, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if C != 0 {
		goto I
	}
	q = 0
	goto f
m:
	x = Y + 1
	*I(p.Add(a, u(l6))) = x
	aa = 1502
	if 1023 < u(x) {
		k = aa
		goto b
	}
	ab = 0
	ac = l5 + x<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad != 0 {
		z = ab
		o = ad
		goto e
	}
	y = Fn9055(m, 16384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, u(ac))) = y
	if y == 0 {
		k = aa
		goto b
	}
	z = ab
	o = y
	goto e
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4))) = E + ah
	q = D + E
	goto f
I:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	D = C
	E = aY
	goto h
o:
	r = aj
	goto p
r:
	am = al
	goto s
w:
	au = i(u(at) >> 16)
	goto x
y:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4)))
	L = bc & 268435455
	goto z
A:
	if s&536870912 != 0 {
		goto J
	}
	if s&268435456 != 0 {
		goto i
	}
	av = s&268435455 - L
	*I(p.Add(a, v(u(c))+16)) = av
	switch av + 5 {
	case 0:
		goto i
	default:
		goto B
	case 3:
	}
J:
	if K == 0 {
		ax = g
		goto K
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd+g<<1)), 0, 2))))
	ax = be
K:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+ax*12)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if N != 0 {
		goto L
	}
	ay = 0
	az = ay
	aA = ay
M:
	*I(p.Add(a, v(u(c))+16)) = az
	O = aA
	goto g
i:
	aw = 0
	*I(p.Add(a, v(u(c))+16)) = aw
	O = aw
	goto g
L:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	az = bi
	aA = bh
	goto M
D:
	aD = i(u(aC) >> 16)
	goto E
F:
	bq = *I(p.Add(a, v(u(d))+20))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 48, 4)))
	aE = i(u(br)>>1) & 15
	if aE != 0 {
		goto N
	}
	bF = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+440)) = bF
O:
	R = 0
	bx = *I(p.Add(a, u(l2)))
	by = Fn56658(m, R, d, ao, e, c+440, f, c+16, R, bx, R)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(c))+16))
	if aH == -1 {
		goto H
	}
	aI = by
	aJ = aH
	goto G
N:
	*I(p.Add(a, v(u(c))+440)) = i(512) << (uint(aE) % 32) & 130048
	bs = 0
	bt = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aF = (bt | bu<<16) & 131071
	if aF != 0 {
		goto P
	}
	Q = 147456
Q:
	*H(p.Add(a, v(u(c))+444)) = h(Q)
	bv = i(*B(p.Add(a, v(u(c))+446)))
	aG = 16
	bw = i(u(bv<<(uint(aG)%32)&16515072|Q) >> (uint(aG) % 32))
	*B(p.Add(a, v(u(c))+446)) = b(bw)
	goto O
P:
	Q = aF | 131072
	goto Q
}
func Fn56064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, bt, c, bu, A, bv, q, aw, C, ax, D, E, ay, F, G, az i
	var H, aA, K, aB, aC, aD, aE, aF, bw, bx, aG, L, N, aH, O, aI i
	var P, aJ, aK, r, by, Q, bz, bA, bB, bC, aL, bD, bE, l, bF, d i
	var n, bG, R, bH, T, U, bI, aM, s, aN, bJ, bK, V, bL, aO, W i
	var X, aP, Y, aQ, Z, aR, aS, aT, t, aa, aU, ab, ac, aV, ad, aW i
	var ae, aX, aY, bM, bN, af, ag, aZ, ah, a0, ai, a1, a2, aj, ak, a3 i
	var al, a4, am, a5, a6, e, bO, an, bP, bQ, bR, bS, bT, bU, w, bV i
	var bW, bX, bY, bZ, b0, b1, b2, a7, b3, b4, b5, b6, b7, b8, b9, ca i
	var cb, cc, a8, cd, ce, cf, x, o, cg, ch, ci, cj, ck, a9, cl, cm i
	var ao, cn, ba, bb, f, bc, co, cp, cq, cr, ap, cs, ct, cu, cv, cw i
	var cx, cy, cz, bd, y, cA, be, bf, cB, cC, cD, g, cE, cF, aq, cG i
	var cH, cI, cJ, bg, bh, cK, bi, cL, cM, cN, cO, cP, bj, cQ, cR, cS i
	var cT, k, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 i
	var c8, c9, da, ar, db, dc, bk, h, bl, dd, de, df, bm, as, bn, bo i
	var dg, dh, di, bp, dj, at, dk, dl, dm, dn, do, dp, dq, dr, ds, au i
	var dt, du, dv, dw, dx, dy, dz, dA, z, bq, dB, br, bs, dC, dD, dE i
	var dF i
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP j
	_, _, _, _, _, _, _ = b2, b8, ct, cA, dm, du, dB
	av = 0
	bt = m.G0
	c = bt - 48
	m.G0 = c
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	A = bu + 132
	bv = m.G0
	q = bv - 16
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if u(C) <= u(aw) {
		aF = av
		goto f
	}
	ax = 0
	D = aw
	E = -1
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if ay == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = ay
	F = 0
	G = q + 8
p:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if az == 0 {
		goto q
	}
	H = 0
	aA = E - F
r:
	K = 1
	aB = aA + K
	if i(u(az)>>(uint(H)%32))&K == 0 {
		H = H + K
		aA = aB
		goto r
	}
	r = aB
g:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(by) <= u(r) {
		goto s
	}
	Q = r
t:
	bz = *I(p.Add(a, v(u(l0))+504))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 32, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+Q<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4))) = bC
	aL = Fn52994(m, l0, l1, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aL != 0 {
		an = aL
		goto u
	}
	bE = *I(p.Add(a, v(u(l0))+564))
	l = bE + 132
	bF = m.G0
	d = bF - 16
	n = Q + 1
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if u(bG) <= u(n) {
		e = -1
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	bH = *I(p.Add(a, u(l)))
	T = i(u(n) >> 5)
	U = bH + T<<2
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = bI
	aM = 3
	s = i(u(n)>>(uint(aM)%32)) & aM
	if s == 0 {
		goto h
	}
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, d+8, i(0), s)
h:
	aN = d + 8 | s
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	bK = bJ & (i(255) << (uint(n&7) % 32))
	*B(p.Add(a, u(aN))) = b(bK)
	V = *I(p.Add(a, v(u(d))+8))
	if U != R {
		goto v
	}
	bL = *I(p.Add(a, v(u(l))+8))
	aO = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = V & (bL ^ aO)
	W = 0
	X = n&-32 + aO
w:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+W)), 0, 1))))
	if aP == 0 {
		goto x
	}
	Y = 0
	aQ = X
y:
	Z = 1
	aR = aQ + Z
	if i(u(aP)>>(uint(Y)%32))&Z == 0 {
		Y = Y + Z
		aQ = aR
		goto y
	}
	e = aR
c:
	bO = *I(p.Add(a, v(u(l0))+572))
	if u(e) < u(bO) {
		Q = e
		goto t
	}
s:
	an = 0
u:
	bP = *I(p.Add(a, v(u(l0))+504))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 32, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4))) = bS
	bT = *I(p.Add(a, v(u(l0))+8))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 172, 4)))
	if bU == 0 {
		goto e
	}
	w = l0 + 552
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 1))))
	if bV != 0 {
		goto i
	}
	bW = *I(p.Add(a, v(u(w))+8))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 332, 4)))
	if bY != 0 {
		goto i
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 33, 1))) = b(bZ)
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 128, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	b2 = Fn9546(m, b1)
	a = m.M
i:
	a7 = *I(p.Add(a, v(u(l0))+688))
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 16, 8))) = 0
	b3 = 0
	*B(p.Add(a, v(u(a7))+4)) = b(b3)
	b4 = i(*B(p.Add(a, v(u(l0))+585)))
	if b4 != 1 {
		goto e
	}
	b5 = i(*B(p.Add(a, v(u(l0))+584)))
	if b5&1 != 0 {
		goto e
	}
	b6 = *I(p.Add(a, v(u(l0))+680))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 8, 4)))
	b8 = Fn9550(m, b7)
	a = m.M
	b9 = 0
	*B(p.Add(a, v(u(l0))+585)) = b(b9)
e:
	if an != 0 {
		goto j
	}
	ca = m.G1
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 348, 4)))
	a8 = m.T0[cc].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	cf = *I(p.Add(a, u(a8)))
	x = cf
	o = 0
z:
	if x != ce {
		goto A
	}
	cg = *I(p.Add(a, v(u(l0))+688))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 32, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	cj = *I(p.Add(a, u(l2)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj+-148)), 0, 4)))
	a9 = l2 + ck
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 116, 4)))
	ao = m.T0[cm].(func(*base.Module, i) i)(m, a9)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if ba == bb {
		goto j
	}
	f = ba
B:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 32, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 280, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, bc+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto k
	}
	ap = Fn11138(m, c+36, 456402)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto k
	}
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(ci)), 8, 8)))
	ct = Fn27204(m, cq, ap, dG)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto C
	}
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < cy {
		goto D
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	Fn9058(m, cz)
	a = m.M
D:
	bd = f + 4
	y = *I(p.Add(a, v(u(ao))+4))
	cA = base.B2i32(f == y)
	if f == y {
		goto E
	}
	be = bd
F:
	if f == y {
		goto G
	}
	bf = bd
H:
	if bf != bb {
		f = be
		goto B
	}
j:
	m.G0 = c + 48
	return an
l:
	r = -1
	goto g
f:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bx = *I(p.Add(a, v(u(A))+8))
	aG = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = bw & (bx ^ aG)
	L = av
	N = aF + aG
I:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+12+L)), 0, 1))))
	if aH == 0 {
		goto J
	}
	O = 0
	aI = N
K:
	P = 1
	aJ = aI + P
	if i(u(aH)>>(uint(O)%32))&P == 0 {
		O = O + P
		aI = aJ
		goto K
	}
	r = aJ
	goto g
L:
	aF = aD << 5
	goto f
o:
	aD = ax + 1
	aE = D + 4
	if u(aE) < u(C) {
		ax = aD
		D = aE
		E = E + 32
		goto n
	}
	goto L
q:
	aC = F + -8
	if aC != -32 {
		F = aC
		G = G + 1
		goto p
	}
	goto l
J:
	aK = L + 1
	if aK != 4 {
		L = aK
		N = N + 8
		goto I
	}
	goto l
a:
	return 0
d:
	e = -1
	goto c
v:
	if V != 0 {
		goto M
	}
	aT = U
	t = T<<5 | 31
N:
	aa = aT + 4
	if u(R) <= u(aa) {
		goto O
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aU == 0 {
		aT = aa
		t = t + 32
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aU
	ab = 0
	ac = t
P:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+ab)), 0, 1))))
	if aV == 0 {
		goto Q
	}
	ad = 0
	aW = ac
R:
	ae = 1
	aX = aW + ae
	if i(u(aV)>>(uint(ad)%32))&ae == 0 {
		ad = ad + ae
		aW = aX
		goto R
	}
	e = aX
	goto c
x:
	aS = W + 1
	if aS != 4 {
		W = aS
		X = X + 8
		goto w
	}
	goto d
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = V
	aj = 0
	ak = T<<5 + -1
S:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aj)), 0, 1))))
	if a3 == 0 {
		goto T
	}
	al = 0
	a4 = ak
U:
	am = 1
	a5 = a4 + am
	if i(u(a3)>>(uint(al)%32))&am == 0 {
		al = al + am
		a4 = a5
		goto U
	}
	e = a5
	goto c
O:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bN = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = bM & (bN ^ -1)
	af = 0
	ag = d + 12
V:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aZ == 0 {
		goto W
	}
	ah = 0
	a0 = t - af
X:
	ai = 1
	a1 = a0 + ai
	if i(u(aZ)>>(uint(ah)%32))&ai == 0 {
		ah = ah + ai
		a0 = a1
		goto X
	}
	e = a1
	goto c
Q:
	aY = ab + 1
	if aY != 4 {
		ab = aY
		ac = ac + 8
		goto P
	}
	goto d
W:
	a2 = af + -8
	if a2 != -32 {
		af = a2
		ag = ag + 1
		goto V
	}
	goto d
T:
	a6 = aj + 1
	if a6 != 4 {
		aj = a6
		ak = ak + 8
		goto S
	}
	goto d
A:
	cB = *I(p.Add(a, v(u(l0))+564))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 132, 4)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC+i(u(o)>>3))), 0, 1))))
	if i(u(cD)>>(uint(o&7)%32))&1 == 0 {
		goto m
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cE = *I(p.Add(a, v(u(l0))+688))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 32, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(cF+o<<2)), 0, 4)))
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 120, 4)))
	m.T0[cH].(func(*base.Module, i, j))(m, g, dI)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn54225(m, g, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(l0))+8))
	if bg == 0 {
		goto Y
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 44, 4)))
	if bh != 0 {
		bi = bh
		goto Z
	}
Y:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(ca+384)), 0, 4)))
	bi = cK
Z:
	cL = *I(p.Add(a, u(g)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 148, 4)))
	cN = m.T0[cM].(func(*base.Module, i) i)(m, g)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 60, 4)))
	dJ = m.T0[cR].(func(*base.Module, i) j)(m, bj+4)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	k = Fn9646(m, c+36, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn54122(m, k)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	cW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if cW < 0 {
		goto aa
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = cX
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = dK
ab:
	Fn54123(m, bi, dJ, c+24, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto ac
	}
	c6 = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < c6 {
		goto ad
	}
	c7 = *I(p.Add(a, v(u(c))+24))
	c8 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, c7, c8&2147483647)
	a = m.M
ad:
	c9 = *I(p.Add(a, u(g)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 148, 4)))
	ar = m.T0[da].(func(*base.Module, i) i)(m, g)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	bk = *I(p.Add(a, u(ar)))
	h = bk
	bl = bk
ae:
	if bl != dc {
		goto af
	}
	dd = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < dd {
		goto m
	}
	de = *I(p.Add(a, u(k)))
	df = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, de, df&2147483647)
	a = m.M
m:
	x = x + 4
	o = o + 1
	goto z
C:
	cv = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < cw {
		goto ag
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	Fn9058(m, cx)
	a = m.M
ag:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto a
k:
	goto a
E:
	be = f
	goto F
G:
	bf = y
	goto H
b:
	dC = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < dD {
		goto ah
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dF = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, dE, dF&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
aa:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cZ = *I(p.Add(a, v(u(c))+40))
	Fn7948(m, c+24, cY, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto ab
ac:
	c2 = i(m.ExcTag)
	dL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < c3 {
		goto ai
	}
	c4 = *I(p.Add(a, v(u(c))+24))
	c5 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dL)
		m.ExcPending = 1
	}
	goto b
af:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	as = bm + 4
	if bm != 0 {
		goto aj
	}
	bn = 0
ak:
	bo = Fn54163(m, aq, bn)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 48, 4)))
	bp = m.T0[di].(func(*base.Module, i) i)(m, as)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	at = Fn11138(m, c+12, 71126)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 28, 4)))
	dm = Fn46345(m, bp, at, dl)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto al
	}
	dr = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < dr {
		goto am
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	Fn9058(m, ds)
	a = m.M
am:
	au = Fn11138(m, c+12, 454064)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 440, 8)))
	du = Fn27204(m, bp, au, dN)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto an
	}
	dz = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < dz {
		goto ao
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	Fn9058(m, dA)
	a = m.M
ao:
	z = *I(p.Add(a, v(u(ar))+4))
	bq = h + 4
	dB = base.B2i32(h == z)
	if h == z {
		goto ap
	}
	br = bq
aq:
	if h == z {
		goto ar
	}
	bs = bq
as:
	h = bs
	bl = br
	goto ae
aj:
	bn = as
	goto ak
al:
	do = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < dp {
		goto at
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	Fn9058(m, dq)
	a = m.M
at:
	{
		m.ExcTag = u(do)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto b
an:
	dw = i(m.ExcTag)
	dO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < dx {
		goto au
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	Fn9058(m, dy)
	a = m.M
au:
	{
		m.ExcTag = u(dw)
		m.ExcVals[0] = v(dO)
		m.ExcPending = 1
	}
	goto b
ap:
	br = z
	goto aq
ar:
	bs = h
	goto as
}
func Fn56632(m *base.Module, l0 int32) {
	a := m.M
	var ao, c, ap, aq, E, l, F, ar, as, G, at, K, L, au, av, aw i
	var N, e, ax, O, w, ay, az, aA, P, aB, d, x, n, Q, R, aC i
	var aD, aE, S, T, aF, aG, aH, aI, aJ, aK, V, aL, aM, W, X, f i
	var aN, aO, aP, aQ, Y, aR, aS, aT, aU, s, Z, aa, ab, aV, aW, aX i
	var aY, aZ, a0, a1, a2, t, a3, a4, a5, y, a6, a7, ac, z, ad, a8 i
	var ae, af, a9, ba, ag, bb, bc, bd, ah, ai, be, o, bf, bg, aj, ak i
	var bh, q, A, bi, bj, bk, bl, bm, bn, al, bo, C, am, bp, bq, br i
	var bs, bt, bu i
	var D, r, an, g, bv, bw j
	_, _, _, _, _, _, _, _, _, _, _, _ = ar, au, aC, aF, aN, aV, a3, bj, bl, bn, bq, bt
	ao = m.G0
	c = ao - 1344
	m.G0 = c
	base.MemoryFill(m, c+1176, i(0), i(63))
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1248)), 0, 8))) = D
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1268)), 0, 1))) = b(ap)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1240, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 8))) = D
	aq = 1
	*B(p.Add(a, v(u(c))+1256)) = b(aq)
	base.MemoryFill(m, c+1272, i(0), i(60))
	E = c + 48
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = r
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = l
	F = c + 60
	*I(p.Add(a, u(E))) = F
	*J(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+580)) = l
	*J(p.Add(a, v(u(c))+572)) = r
	*I(p.Add(a, v(u(c))+44)) = F
	ar = 52
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4)))))
	G = 1
	at = as + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4))), u(at))
	K = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = l
	L = c + 604
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, v(u(c))+584)) = r
	*I(p.Add(a, v(u(c))+1124)) = l
	*J(p.Add(a, v(u(c))+1116)) = r
	*I(p.Add(a, v(u(c))+588)) = L
	au = 596
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4)))))
	aw = av + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4))), u(aw))
	*I(p.Add(a, v(u(c))+1132)) = l
	*B(p.Add(a, v(u(c))+1130)) = b(l)
	*I(p.Add(a, v(u(c))+1144)) = l
	N = 0
	e = Fn59055(m, N, 512, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	O = e + 16
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = an
	w = e + 24
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = ay
	*I(p.Add(a, u(O))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	aA = az + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(aA))
f:
	P = Fn56606(m, l0, 0, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
d:
	d = c + 40
	x = 1
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	Q = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = g
	R = c + 604
	*I(p.Add(a, v(u(d))+548)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = n
	*I(p.Add(a, u(Q))) = R
	aC = 556
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aE = aD + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aE))
	*J(p.Add(a, u(d))) = g
	S = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = n
	T = c + 60
	*I(p.Add(a, v(u(d))+4)) = T
	*I(p.Add(a, u(S))) = T
	aF = 12
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aH = aG + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aH))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aI = 1
	*B(p.Add(a, v(u(c))+1128)) = b(aI)
	*I(p.Add(a, v(u(c))+20)) = 4303
	*I(p.Add(a, v(u(c))+16)) = 513745
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4)))
	bv = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = bv
	V = 2
	Fn54339(m, c+1176, aK, P, V, V, c+40, c+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, k[61]))
	W = *I(p.Add(a, v(u(c))+1184))
	X = (aM + -1) & W
	switch X + -99 {
	case 0, 2:
		goto b
	default:
	}
	if X&-5 == 112 {
		goto b
	}
	f = W
g:
	aN = Fn57956(m, 0, f, 1, c+1340)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1340, 4)))
	if aP == 1 {
		goto h
	}
	Fn58989(m, 1076434, 513745, 1065)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bs = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = Fn53157(m, c+40)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto i
	}
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
i:
	return
j:
	Fn57561(m, c+40)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1316, 4)))
	Fn9058(m, bg)
	a = m.M
	aj = 0
	*I(p.Add(a, v(u(c))+1316)) = aj
	ak = *I(p.Add(a, v(u(c))+1252))
	if ak == aj {
		goto k
	}
	Fn54401(m, ak, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1252)) = 0
k:
	q = 0
	*I(p.Add(a, v(u(c))+1272)) = q
	*I(p.Add(a, v(u(c))+1192)) = q
	*I(p.Add(a, v(u(c))+1184)) = q
	*B(p.Add(a, v(u(c))+1268)) = b(q)
	*I(p.Add(a, v(u(c))+1312)) = q
	*I(p.Add(a, v(u(c))+1304)) = q
	*I(p.Add(a, v(u(c))+1264)) = 8
	A = *I(p.Add(a, k[62]))
	bi = *I(p.Add(a, v(u(c))+24))
	bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, A, i(44), 4))), base.Ui32(bi)))
	bk = *I(p.Add(a, v(u(c))+28))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, A, i(48), 4))), base.Ui32(bk)))
	bm = *I(p.Add(a, v(u(c))+32))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, A, i(52), 4))), base.Ui32(bm)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if al == 0 {
		goto l
	}
	C = al
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn59057(m, e, C)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if am != 0 {
		C = am
		goto m
	}
l:
	bq = Fn53157(m, c+40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.G0 = c + 1344
	return
b:
	goto j
e:
	Fn57561(m, c+40)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+1316))
	Fn9058(m, bd)
	a = m.M
	ah = 0
	*I(p.Add(a, v(u(c))+1316)) = ah
	ai = *I(p.Add(a, v(u(c))+1252))
	if ai == ah {
		goto n
	}
	Fn54401(m, ai, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1252)) = 0
n:
	o = 0
	*I(p.Add(a, v(u(c))+1272)) = o
	*I(p.Add(a, v(u(c))+1192)) = o
	*I(p.Add(a, v(u(c))+1184)) = o
	*B(p.Add(a, v(u(c))+1268)) = b(o)
	*I(p.Add(a, v(u(c))+1312)) = o
	*I(p.Add(a, v(u(c))+1304)) = o
	*I(p.Add(a, v(u(c))+1264)) = 8
	goto d
h:
	Y = 0
	aR = Fn57956(m, Y, f, Y, c+1340)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+1340))
	if aT == 4 {
		goto o
	}
	Fn58989(m, 1056917, 513745, 1069)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
o:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+aR)), 0, 4)))
	Z = 24
	aa = 65280
	ab = 8
	if s<<(uint(Z)%32)|s&aa<<(uint(ab)%32)|(i(u(s)>>(uint(ab)%32))&aa|i(u(s)>>(uint(Z)%32))) != l0 {
		goto b
	}
	aV = Fn57956(m, 0, f, 1, c+1340)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+1340))
	if aX == 1 {
		goto p
	}
	Fn58989(m, 1076434, 513745, 1034)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
p:
	aZ = Fn57956(m, 0, f, 2, c+1340)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+1340))
	if a1 == 4 {
		goto q
	}
	Fn58989(m, 1056917, 513745, 1038)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
q:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+aZ)), 0, 4)))
	a3 = Fn57956(m, 0, f, 1, c+1340)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+1340))
	if 1 < u(a5) {
		ac = 0
		goto r
	}
	y = 0
	Fn56601(m, f, c+1336, y, y, y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(c))+1336))
	ac = a7
r:
	z = 24
	ad = c + z + ac<<2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a8 + 1
	ae = 65280
	af = 8
	a9 = Fn56628(m, l0, t<<(uint(z)%32)|t&ae<<(uint(af)%32)|(i(u(t)>>(uint(af)%32))&ae|i(u(t)>>(uint(z)%32))), c+1176, P, c+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto d
	}
	ag = *I(p.Add(a, v(u(c))+1184))
	bb = *I(p.Add(a, k[61]))
	if ag&(bb+-1)&-5 != 112 {
		f = ag
		goto g
	}
	goto e
	goto e
}
func Fn57727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, bs, c, g, R, ap, o, aq, ar, as, at, bt, s, au, t, bu i
	var n, av, T, bv, bw, V, q, bx, by, bz, aw, bA, bB, ax, ay, d i
	var bC, az, W, bD, bE, bF, X, aA, aB, aC, Y, bG, bH, Z, aa, ab i
	var bI, bJ, aD, f, ac, bK, aE, bL, bM, bN, bO, bP, e, aF, bQ, aG i
	var bR, bS, aH, bT, bU, bV, bW, ad, w, r, ae, bX, bY, af, aI, aJ i
	var aK, aL, aM, ag, aN, bZ, aO, aP, aQ, aR, x, ah, b0, b1, aS, b2 i
	var aT, aU, b3, y, aV, aW, aX, aY, ai, b4, aZ, a0, a1, a2, z, aj i
	var b5, b6, a3, b7, a4, a5, a6, a7, b8, b9, A, ca, cb, a8, cc, ak i
	var a9, cd, ce, ba, C, bb, bc, bd, be, bf, al, bg, am, cf, cg, ch i
	var bh, ci, cj, ck, cl, bi, cm, an, bj, cn, co, D, E, bk, bl, bm i
	var F, bn, bo, bp, cp, cq, cr, cs, ct, cu i
	var bq, cv, h, G, K, L, N, O, P, Q, l, br j
	_ = cq
	ao = 0
	bs = m.G0
	c = bs - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if R < ao {
		goto m
	}
	ap = 101
n:
	o = g + ap
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+-2)), 0, 2))))
	ar = 8
	as = aq<<(uint(ar)%32) | i(u(aq)>>(uint(ar)%32))
	at = as & 65535
	bt = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	au = bt - s
	t = o & au
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if bu <= -1 {
		goto o
	}
	n = at
f:
	if u(s) <= u(n) {
		goto p
	}
	av = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	if av != 0 {
		goto q
	}
	V = R
	q = 1
g:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 43, 1))))
	if V<<8&32512|bx != 2 {
		goto r
	}
	Fn57711(m, g, l2, l3, l4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
s:
	aD = 0
	f = aD
	ac = aD
t:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if bK&576 == 64 {
		goto b
	}
	aE = au & l2
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 2))))
	if bL != 0 {
		goto b
	}
	bM = *I(p.Add(a, v(u(l3))+20))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 49, 1))))
	if bN&1 != 0 {
		goto b
	}
	bO = *I(p.Add(a, v(u(l0))+184))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(bO)), 56, 8)))
	G = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	l = *J(p.Add(a, v(u(aE))+56))
	br = l<<(uint(G)%64) | l&K<<(uint(L)%64) | (l&N<<(uint(O)%64) | l&P<<(uint(Q)%64)) | (j(v(l)>>(uint(Q)%64))&P | j(v(l)>>(uint(O)%64))&N | (j(v(l)>>(uint(L)%64))&K | j(v(l)>>(uint(G)%64))))
	if v(br) <= v(h<<(uint(G)%64)|h&K<<(uint(L)%64)|(h&N<<(uint(O)%64)|h&P<<(uint(Q)%64))|(j(v(h)>>(uint(Q)%64))&P|j(v(h)>>(uint(O)%64))&N|(j(v(h)>>(uint(L)%64))&K|j(v(h)>>(uint(G)%64))))) {
		goto b
	}
	Fn57718(m, l0, 0, br, l4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	if n != 0 {
		goto u
	}
	e = 0
v:
	if av == 0 {
		am = e
		goto d
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1100, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF<<2+q)), 14862256, 1))))
	if bQ != 1 {
		goto w
	}
	*I(p.Add(a, v(u(l4))+1100)) = q
w:
	aG = l0 + 64
	if q != 2 {
		goto h
	}
	if aF != 2 {
		goto h
	}
	bR = i(*B(p.Add(a, v(u(l4))+1090)))
	if bR != 1 {
		goto i
	}
	bS = *I(p.Add(a, v(u(l4))+1092))
	Fn57557(m, 18416520, bS)
	a = m.M
	aH = 0
	*I(p.Add(a, v(u(l4))+1092)) = aH
	*B(p.Add(a, v(u(l4))+1090)) = b(aH)
	bT = *I(p.Add(a, v(u(l4))+1100))
	if bT != 2 {
		goto i
	}
	*I(p.Add(a, v(u(l4))+1100)) = 0
i:
	*I(p.Add(a, v(u(l4))+1100)) = 2
h:
	bU = *I(p.Add(a, k[63]))
	bV = Fn57753(m, aG, g, l3, bU, l4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		am = e
		goto d
	}
	ad = 0
	w = *I(p.Add(a, k[61]))
	r = ad - w
	ae = r & e
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 42, 1))))
	if bX < ad {
		goto x
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-6)), 0, 1))))
	if bY&15 != 0 {
		aO = e
		aP = ad
		goto y
	}
	af = e
	aI = 0
z:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+-2)), 0, 2))))
	aK = 8
	aL = (aJ<<(uint(aK)%32) | i(u(aJ)>>(uint(aK)%32))) & 65535
	aM = af&r + aL
	if aL != 0 {
		goto A
	}
	ag = 0
B:
	aN = aI + -1
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+-6)), 0, 1))))
	if bZ&15 == 0 {
		af = ag
		aI = aN
		goto z
	}
	aO = ag
	aP = aN
y:
	aQ = w + ae + -10
	aR = aP
	x = aQ
	ah = aQ
C:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+1)), 0, 1))))
	aS = ah&r + b0<<8 + b1
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+-6)), 0, 1))))
	aT = aR + b2&15
	aU = -2
	if aO != aS {
		aR = aT
		x = x + aU
		ah = ah + aU
		goto C
	}
	a6 = aT
D:
	a7 = a6 + -1
	if a7 == 0 {
		goto E
	}
	b8 = Fn57775(m, l0, l3, l4)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto F
	}
	A = 0
	ca = Fn57758(m, aG, g, A)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto G
	}
	if f == 0 {
		D = A
		goto e
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if a8 == 0 {
		D = A
		goto e
	}
	ak = a8
H:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	Fn59057(m, f, ak)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if a9 != 0 {
		ak = a9
		goto H
	}
	D = A
e:
	m.G0 = c + 32
	return D
m:
	ap = 99
	goto n
o:
	if as&65535 == 0 {
		n = ao
		goto f
	}
	n = (s + -1) & (o + at)
	goto f
G:
	Fn58989(m, 0, 515924, 620)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn58989(m, 1082864, 515924, 616)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	E = *I(p.Add(a, v(u(t))+34))
	bk = 24
	bl = 65280
	bm = 8
	F = *I(p.Add(a, v(u(t))+4))
	bn = 24
	bo = 65280
	bp = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = F<<(uint(bn)%32) | F&bo<<(uint(bp)%32) | (i(u(F)>>(uint(bp)%32))&bo | i(u(F)>>(uint(bn)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = E<<(uint(bk)%32) | E&bl<<(uint(bm)%32) | (i(u(E)>>(uint(bm)%32))&bl | i(u(E)>>(uint(bk)%32)))
	*I(p.Add(a, u(c))) = n
	*I(p.Add(a, v(u(c))+8)) = o
	*I(p.Add(a, v(u(c))+4)) = (s + -1) & o
	cp = *I(p.Add(a, k[64]))
	cq = Fn9386(m, cp, 1557723, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1100, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 14862257, 1))))
	if bv != 1 {
		V = R
		q = T
		goto g
	}
	*I(p.Add(a, v(u(l4))+1100)) = 1
	bw = i(*B(p.Add(a, v(u(g))+42)))
	V = bw
	q = T
	goto g
r:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
	if bz&16 == 0 {
		goto I
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 54, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 55, 1))))
	ax = bA<<8 | bB
	ay = 0
	d = Fn59055(m, ay, 256, ay)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if d == 0 {
		goto J
	}
	az = d + 16
	bq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = bq
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bq
	W = d + 24
	bD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = bD
	*I(p.Add(a, u(az))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4)))))
	bF = bE + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(bF))
J:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	aB = ax * 12
	aC = (aB + 7) & 2097144
	cv = j(*U(p.Add(a, v(u(X))+28)))
	if v(base.I64_extend_i32_u(aA)+base.I64_extend_i32_u(aC)) <= v(cv) {
		Z = X
		aa = aA
		goto j
	}
	Y = Fn59052(m, d, aB)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if Y != 0 {
		goto K
	}
	ab = 0
L:
	Fn54432(m, l0, l1, l2, l3, d, ab, ax, c+28, l4)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		f = d
		ac = ab
		goto t
	}
a:
	return 0
I:
	Fn57724(m, l0, l4, l2, l3, l4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto s
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4))) = aa + aC
	ab = Z + aa
	goto L
K:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	Z = Y
	aa = bH
	goto j
u:
	e = t + n
	goto v
d:
	if ac == 0 {
		goto k
	}
	cf = *I(p.Add(a, v(u(l3))+32))
	if cf&4096 == 0 {
		goto k
	}
	cg = *I(p.Add(a, v(u(c))+28))
	Fn56968(m, l0, l1, ac, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	if f == 0 {
		goto l
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if bi == 0 {
		goto l
	}
	an = bi
M:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	Fn59057(m, f, an)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if bj != 0 {
		an = bj
		goto M
	}
l:
	Fn53847(m, l0, l1, l3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	D = am
	goto e
x:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-5)), 0, 1))))
	if b3&15 != 0 {
		aZ = e
		a0 = 0
		goto N
	}
	y = e
	aV = 0
O:
	aW = aV + -1
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	aY = 8
	ai = y&r + (w+-1)&(y+(aX<<(uint(aY)%32)|i(u(aX)>>(uint(aY)%32)))&65535)
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+-5)), 0, 1))))
	if b4&15 == 0 {
		y = ai
		aV = aW
		goto O
	}
	aZ = ai
	a0 = aW
N:
	a1 = w + ae + -10
	a2 = a0
	z = a1
	aj = a1
P:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+1)), 0, 1))))
	a3 = aj&r + b5<<8 + b6
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3+-5)), 0, 1))))
	a4 = a2 + b7&15
	a5 = -2
	if aZ != a3 {
		a2 = a4
		z = z + a5
		aj = aj + a5
		goto P
	}
	a6 = a4
	goto D
A:
	ag = aM
	goto B
F:
	ce = 0
	ba = *I(p.Add(a, k[61]))
	C = g + 99
	bb = a7
Q:
	bc = 0
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+-2)), 0, 2))))
	be = 8
	bf = (bd<<(uint(be)%32) | i(u(bd)>>(uint(be)%32))) & 65535
	if bf == bc {
		al = bc
		goto R
	}
	al = C&(ce-ba) + (ba+-1)&(C+bf)
R:
	bg = bb + -1
	if bg != 0 {
		C = al
		bb = bg
		goto Q
	}
	am = al
	goto d
k:
	bh = *I(p.Add(a, v(u(l3))+20))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 49, 1))))
	if ci&128 != 0 {
		goto c
	}
	cj = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 84, 4)))
	if bh == ck {
		goto c
	}
	Fn56966(m, l0, l1, l2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn58110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, b, S, E, T, W, X, w, f, Y, F, x, Z, aa, ab, h i
	var ac, ad, ae, af, ag, ah, ai, n, aj, ak, al, am, an, ao, G, ap i
	var aq, ar, y, H, as, z, K, at, g, A, C, au, av, aw, c, ax i
	var d, ay, az, o, aA, D, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, l, aR, aS, aT, aU, aV, aW, L, aX, q i
	var aY, aZ, a0, a1, a2, a3, a4, a5, r, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, s, bj, bk, bl, bm, bn, bo, bp, t, bq i
	var br, bs, bt, bu, bv, bw, bx, e, N, by i
	var O, bz, bA, bB, P, Q, bC, bD, bE j
	_, _, _, _, _, _, _, _, _, _, _, _ = an, aB, aE, aG, aJ, aL, aX, a3, ba, bn, bu, bD
	R = m.G0
	b = R - 192
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 216, 4))) = 416748
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = Fn54077(m, S, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if E == 10 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 232, 4))) = 0
	*I(p.Add(a, v(u(l3))+216)) = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 296, 4))) = 10
	W = *I(p.Add(a, u(l0)))
	Fn59042(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	N = E
l:
	m.G0 = b + 192
	return N
g:
	Fn58989(m, 0, 511683, 2816)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if l4 != 0 {
		h = l4
		goto h
	}
	w = 0
	f = Fn59055(m, w, 512, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == 0 {
		h = w
		goto h
	}
	F = f + 16
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = O
	x = f + 24
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = Z
	*I(p.Add(a, u(F))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	ab = aa + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(ab))
	h = f
h:
	ac = *I(p.Add(a, u(l0)))
	Fn53914(m, ac, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = 2778
	*I(p.Add(a, v(u(b))+184)) = 511683
	bz = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, v(u(b))+16)) = bz
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, ae, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	Fn53916(m, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	n = *I(p.Add(a, k[65]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ai))
	aj = base.AtomicLoad32_8u(m, n, i(28))
	if aj != 1 {
		goto m
	}
	ak = 0
	base.AtomicStore32_8(m, n, i(28), ak)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[66])) = ao + 1
m:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18411668, 4)))
	if G != 0 {
		goto n
	}
	y = 10
o:
	if l4 != 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Fn59059(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	z = H
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn59057(m, h, z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if K != 0 {
		z = K
		goto p
	}
i:
	g = 10
	if y != g {
		d = y
		goto c
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	if C == 0 {
		e = g
		goto b
	}
	if u(C+51200015) < 399999 {
		e = g
		goto b
	}
	au = *I(p.Add(a, k[67]))
	if C == au {
		e = g
		goto b
	}
	if l1 == 0 {
		e = g
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	if av&128 != 0 {
		e = g
		goto b
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aw == 0 {
		e = g
		goto b
	}
	c = Fn54012(m, A, l1, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 102 < c {
		goto q
	}
	if c == 10 {
		d = c
		goto c
	}
	if c == 48 {
		d = c
		goto c
	}
	goto g
a:
	return 0
n:
	ap = *I(p.Add(a, u(l0)))
	aq = Fn57185(m, G, l3, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = aq
	goto o
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 232, 4))) = 0
	*I(p.Add(a, v(u(l3))+216)) = 9359917
	N = e
	goto l
c:
	switch d + -10 {
	case 0:
		e = d
		goto b
	case 1, 9:
		goto e
	case 2, 3, 5, 6, 7, 8:
		goto r
	case 4:
		goto s
	default:
	}
	if u(d+-47) < 2 {
		goto e
	}
	if d == 103 {
		goto d
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 296, 4))) = 10
	ay = *I(p.Add(a, u(l0)))
	Fn59042(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
d:
	e = d
	goto b
q:
	switch c + -103 {
	case 0:
		d = c
		goto c
	case 1:
		e = g
		goto b
	default:
	}
	if c != 1504 {
		goto g
	}
	d = c
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 296, 4))) = 10
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	*I(p.Add(a, v(u(b))+36)) = 182
	*I(p.Add(a, v(u(b))+32)) = 501622
	bB = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = bB
	aP = *I(p.Add(a, k[65]))
	Fn52839(m, aP, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = Fn58111(m, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l == 0 {
		goto t
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 62, 1))))
	if aS&16 == 0 {
		goto u
	}
	Fn53909(m, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
u:
	Fn52872(m, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if aW&16 == aV {
		goto j
	}
	L = 0
	aX = 18427480
	P = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, L, i(18427480), 8)))))
	Q = P + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, L, i(18427480), 8))), v(Q))
	bC = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if P < bC {
		goto j
	}
	*J(p.Add(a, k[68])) = Q
j:
	bD = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l, i(336), 8))), base.Ui64(j(1))))
	q = *I(p.Add(a, u(l)))
	aY = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(aY))
	aZ = base.AtomicLoad32_8u(m, q, i(28))
	if aZ != 1 {
		goto v
	}
	a0 = 0
	base.AtomicStore32_8(m, q, i(28), a0)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn57688(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[66])) = a4 + 1
v:
	a5 = 0
	r = *I(p.Add(a, k[65]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(a5))
	a6 = base.AtomicLoad32_8u(m, r, i(28))
	if a6 != 1 {
		goto w
	}
	a7 = 0
	base.AtomicStore32_8(m, r, i(28), a7)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn57688(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 0
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[66])) = bb + 1
w:
	*I(p.Add(a, v(u(b))+28)) = 2848
	*I(p.Add(a, v(u(b))+24)) = 511683
	bE = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = bE
	bc = *I(p.Add(a, k[65]))
	Fn52839(m, bc, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, u(l0)))
	Fn53890(m, be, 1, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, u(l0)))
	Fn53918(m, bg, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 0
	s = *I(p.Add(a, k[65]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(bi))
	bj = base.AtomicLoad32_8u(m, s, i(28))
	if bj != 1 {
		goto d
	}
	bk = 0
	base.AtomicStore32_8(m, s, i(28), bk)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn57688(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = 0
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[66])) = bo + 1
	goto d
s:
	o = Fn52838(m, b+32, 2, 12811)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150336
	D = o + 4
	aB = Fn9639(m, D, 1524476, 20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	aD = *I(p.Add(a, u(l0)))
	aE = Fn54262(m, D, aD+20)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	aG = Fn9639(m, D, 308560, 31)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	aL = Fn59015(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
f:
	aI = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = Fn59015(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
t:
	bp = 0
	t = *I(p.Add(a, k[65]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(bp))
	bq = base.AtomicLoad32_8u(m, t, i(28))
	if bq != 1 {
		goto x
	}
	br = 0
	base.AtomicStore32_8(m, t, i(28), br)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn57688(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[66])) = bv + 1
x:
	bw = *I(p.Add(a, u(l0)))
	Fn59042(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	goto d
}
func Fn58716(m *base.Module) {
	a := m.M
	var F, b, G, H, K, L, N, O, P, Q, R, f, S, T, W, X i
	var q, r, h, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, c, am, an, ao, ap, s, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, t, aB, aC, w, aD, x, aE, l, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, d, aP, aQ, aR, aS, y, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, ba, n, bb, e i
	var bc, bd, be, bf, z, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, A, bt, bu, bv i
	var bw, bx, by, bz, bA, o, C, bB, bC, D, E, bD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ac, ai, as, av, az, aA, aG, aJ, aM, aV, aY, a2, a3, bi, bl
	_, _, _ = bp, bq, bt
	F = m.G0
	b = F - 176
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4)))
	bw = Fn57690(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, k[69]))
	if N == L {
		goto h
	}
	O = 0
	P = *I(p.Add(a, k[70]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 2498
	*I(p.Add(a, v(u(b))+24)) = 515630
	bx = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = bx
	Fn58611(m, P+8, O, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	f = *I(p.Add(a, k[70]))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	if S == R {
		goto i
	}
	T = *I(p.Add(a, v(u(f))+92))
	if T == 3 {
		goto j
	}
	W = *I(p.Add(a, v(u(f))+92))
	if W == 4 {
		goto k
	}
	X = *I(p.Add(a, v(u(f))+84))
	q = 1
	*I(p.Add(a, v(u(f))+84)) = X + q
	r = *I(p.Add(a, v(u(f))+92))
	if r != q {
		c = f
		goto l
	}
	h = Fn52838(m, b+24, 3, 13006)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	Z = Fn9639(m, h+4, 423035, 14)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	ai = Fn59015(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58523(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, k[70]))
	c = al
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 2
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if am != 0 {
		goto n
	}
	an = 0
	base.AtomicStore32_8(m, c, i(13), an)
n:
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if ao == 0 {
		goto o
	}
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if ap != -268435456 {
		goto p
	}
o:
	s = 536870912
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(s)))
	if aq+s <= 0 {
		goto q
	}
	ar = base.AtomicLoad32_8u(m, c, i(12))
	if ar != 1 {
		goto c
	}
	as = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(12), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	at = *I(p.Add(a, v(u(c))+32))
	Fn57688(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, k[66]))
	*I(p.Add(a, k[66])) = aw + 1
c:
	t = *I(p.Add(a, k[70]))
	if r == 2 {
		goto r
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	Fn57679(m, aB, bw)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	br = 0
	bs = i(*B(p.Add(a, k[71])))
	if bs&2 == br {
		goto e
	}
	A = 0
	bt = 18444088
	D = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(18444088), 8)))))
	E = D + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(18444088), 8))), v(E))
	bD = *J(p.Add(a, k[72]))
	if D < bD {
		goto e
	}
	*J(p.Add(a, k[72])) = E
e:
	m.G0 = b + 176
	return
a:
	return
h:
	Fn58989(m, 1083177, 515630, 2496)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 781336, 515630, 2500)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 780956, 515630, 2501)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 996436, 515630, 2502)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = Fn59015(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
s:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4)))))
	if bc != 0 {
		goto u
	}
	bd = 0
	base.AtomicStore32_8(m, e, i(13), bd)
u:
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4)))))
	if be == 0 {
		goto v
	}
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4)))))
	if bf != -268435456 {
		goto w
	}
v:
	z = 536870912
	bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(z)))
	if bg+z <= 0 {
		goto s
	}
	bh = base.AtomicLoad32_8u(m, e, i(12))
	if bh != 1 {
		goto b
	}
	bi = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(12), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	Fn57688(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *I(p.Add(a, k[66]))
	*I(p.Add(a, k[66])) = bm + 1
	goto b
x:
	aM = Fn59015(m, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, k[70]))
	d = aO
y:
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	if aP != 0 {
		goto z
	}
	aQ = 0
	base.AtomicStore32_8(m, d, i(13), aQ)
z:
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	if aR == 0 {
		goto A
	}
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	if aS != -268435456 {
		goto B
	}
A:
	y = 536870912
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(y)))
	if aT+y <= 0 {
		goto t
	}
	aU = base.AtomicLoad32_8u(m, d, i(12))
	if aU != 1 {
		goto d
	}
	aV = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	Fn57688(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = *I(p.Add(a, k[66]))
	*I(p.Add(a, k[66])) = aZ + 1
d:
	*J(p.Add(a, v(u(b))+24)) = 10000000
	a4 = m.G0
	g = a4 - 16
	m.G0 = g
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if o < 1 {
		goto g
	}
	C = base.I64_div_u_s(o, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = C
	bB = C*3294967296 + o
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = u(bB)
	a5 = m.G1
C:
	a6 = Fn9094(m, g, g)
	a = m.M
	if a6 != -1 {
		goto g
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+28)), 0, 4)))
	if a7 == 27 {
		goto C
	}
g:
	m.G0 = g + 16
	a8 = 0
	a9 = *I(p.Add(a, k[70]))
	*I(p.Add(a, v(u(b))+28)) = 2541
	*I(p.Add(a, v(u(b))+24)) = 515630
	bC = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = bC
	Fn58611(m, a9+8, a8, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = *I(p.Add(a, k[70]))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 1))))
	if bb != 0 {
		d = n
		goto y
	}
	e = n
	goto f
q:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if ax == -536870912 {
		goto D
	}
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if ay != -805306368 {
		goto E
	}
D:
	az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(i(536870912))))
	goto c
E:
	aA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(i(1))))
	goto c
r:
	*I(p.Add(a, v(u(b))+28)) = 2528
	*I(p.Add(a, v(u(b))+24)) = 515630
	bz = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = bz
	w = 8
	Fn58611(m, t+w, 0, b+w)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = *I(p.Add(a, k[70]))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 1))))
	if aE != 1 {
		e = x
		goto f
	}
	l = Fn52838(m, b+24, 3, 13007)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	aG = Fn9639(m, b+28, 248696, 25)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		goto x
	}
	aI = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = Fn59015(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
B:
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	if a0 == -536870912 {
		goto F
	}
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	if a1 != -805306368 {
		goto G
	}
F:
	a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(536870912))))
	goto d
G:
	a3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(i(1))))
	goto d
w:
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4)))))
	if bn == -536870912 {
		goto H
	}
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4)))))
	if bo != -805306368 {
		goto I
	}
H:
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(536870912))))
	goto b
I:
	bq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(i(1))))
	goto b
}
func Fn60671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, P, Q, aH, aI, aJ, aK, aL, aM, A, aj, ak, al, aN, R, am i
	var an, S, ao, T, U, aO, ap, aP, aQ, aq, aR, ar, aS, as, aT, aU i
	var C, n, D, aV, aW, aX, aY, t, aZ, a0, at, a1, V, a2, a3, o i
	var a4, a5, a6, W, a7, a8, a9, ba, bb, au, bc, X, bd, be, E, bf i
	var bg, Y, bh, bi, bj, av, bk, bl, bm, aw, bn, bo, bp, F, bq, br i
	var bs, bt, Z, bu, bv, bw, bx, by, e, bz, ax, bA, w, bB, bC, bD i
	var bE, bF, bG, ay, c, bH, aa, ab, bI, bJ, bK, G, bL, bM, bN, g i
	var bO, bP, bQ, bR, bS, f, K i
	var q, az, aA, ac, L, d, aB, aC, ad, aD, r, l, aE, N, s, ae j
	var af, ag, x, ah, aF, O, y, ai, z j
	_, _, _, _ = a2, a4, bd, bf
	aG = m.G0
	P = 137
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	if v(az) <= v(q) {
		f = P
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4640, 4)))
	aA = 1
	ac = az
	L = 0
q:
	d = q + L
	aH = Fn60722(m, Q, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 10 {
		ad = aA
		goto l
	}
	aJ = Fn60722(m, Q, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 13 {
		goto r
	}
	if q+aA == ac {
		ad = 1
		goto l
	}
	aB = 1
	aL = Fn60722(m, Q, d+aB)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 10 {
		goto s
	}
	aC = aB
t:
	ad = aC
l:
	if d == 0 {
		f = P
		goto b
	}
	K = l0 + i(k[73])
	A = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if A == 0 {
		goto m
	}
	aj = A + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	al = 0
	*I(p.Add(a, u(A))) = al
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4))) = aN - aj
	if ak == al {
		goto m
	}
	R = ak
u:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, R)
	a = m.M
	if am != 0 {
		R = am
		goto u
	}
m:
	an = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 344, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if u(T) <= u(ao) {
		goto n
	}
	U = ao
v:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if aO != 0 {
		goto w
	}
	ap = U + 4
	if u(T) <= u(ap) {
		goto n
	}
	U = ap
	goto v
b:
	return f
o:
	aR = *I(p.Add(a, u(an)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 356, 4)))
	if ar == 0 {
		goto x
	}
	base.MemoryFill(m, l1, i(0), ar)
x:
	aS = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 48, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if aT == 0 {
		goto p
	}
	aU = m.G1
	C = l0 + 4652
	r = q
	n = as
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4656, 4))) = 0
	D = 145
	if v(d) <= v(r) {
		f = D
		goto b
	}
	aV = *I(p.Add(a, v(u(l0))+v(k[74])))
	aW = Fn60722(m, aV, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 34 {
		goto z
	}
	l = r
A:
	aE = l ^ -1 + d
	aY = *I(p.Add(a, v(u(l0))+v(k[74])))
	t = Fn60722(m, aY, l)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if t == 92 {
		goto B
	}
	if t&255 != 44 {
		goto C
	}
	z = l + 1
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aq == 0 {
		goto D
	}
	bh = *I(p.Add(a, v(u(l0))+8))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 340, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 104, 2))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+i(u(av)>>3))), 0, 1))))
	if i(u(bk)>>(uint(av&7)%32))&1 == 0 {
		goto e
	}
D:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 172, 4)))
	aw = m.T0[bm].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l0))+v(k[75])))
	bp = *I(p.Add(a, v(u(l0))+v(k[76])))
	F = *I(p.Add(a, u(n)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 308, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, F)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aU+384)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 6244, 4)))
	*I(p.Add(a, v(u(Z))+v(k[77]))) = base.B2i32(aw != 247)
	bv = *I(p.Add(a, u(F)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 24, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i, i) i)(m, F, bp, bo, bs)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, v(u(Z))+v(k[77]))) = bu
	if aw == 247 {
		goto E
	}
	if bx != 0 {
		f = D
		goto b
	}
E:
	e = *I(p.Add(a, u(n)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 1))))
	if bz&16 == 0 {
		goto e
	}
	ax = 0
	bA = *I(p.Add(a, v(u(e))+4))
	w = bA + ax
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	switch bB + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		ay = ax
	}
J:
	c = ay
h:
	if c == 0 {
		goto e
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12896, 4)))
	aa = *I(p.Add(a, v(u(l0))+v(k[78])))
	ab = (c + 7) & -8
	if u(bH-aa) < u(ab) {
		goto K
	}
	*I(p.Add(a, v(u(l0))+v(k[78]))) = aa + ab
	G = aa
L:
	if G != 0 {
		goto M
	}
	return 128
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aQ = *I(p.Add(a, v(u(S))+8))
	aq = base.B2i32(aP&(aQ^-1) == 0)
	goto o
r:
	aD = ac + -1
	if q != aD {
		ac = aD
		L = L + 1
		goto q
	}
	f = P
	goto b
a:
	return 0
s:
	aC = 2
	goto t
w:
	aq = 0
	goto o
p:
	*J(p.Add(a, v(u(l0))+520)) = ad + q + L
	f = 0
	goto b
z:
	af = r + 1
	if v(d) <= v(af) {
		z = af
		goto d
	}
	ag = af
	x = r
N:
	ah = d - x + -2
	a6 = *I(p.Add(a, v(u(l0))+v(k[74])))
	W = Fn60722(m, a6, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if W == 92 {
		goto O
	}
	if W&255 != 34 {
		goto i
	}
	if base.B2i32(ah == 0) == 0 {
		goto P
	}
	aF = d + -2
Q:
	z = aF + 3
	goto d
c:
	a4 = Fn9813(m, C, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ae = s + 1
	if v(ae) < v(d) {
		l = ae
		goto A
	}
	z = ae
	goto d
j:
	s = N
	o = at
	goto c
R:
	s = N
	o = 10
	goto c
C:
	if aE != 0 {
		s = l
		o = t
		goto c
	}
	if t != 34 {
		s = l
		o = t
		goto c
	}
	f = D
	goto b
B:
	if base.B2i32(aE == 0) != 0 {
		s = d + -1
		o = 92
		goto c
	}
	a0 = *I(p.Add(a, v(u(l0))+v(k[74])))
	N = l + 1
	at = Fn60722(m, a0, N)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	V = at & 255
	switch V + -110 {
	case 0:
		goto R
	case 1, 2, 3:
		goto S
	case 4:
		s = N
		o = 13
		goto c
	default:
	}
	if V == 34 {
		goto j
	}
	if V == 92 {
		goto j
	}
S:
	a2 = Fn9813(m, C, 92)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
T:
	z = ai
	goto d
f:
	bf = Fn9813(m, C, E)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = y + 1
	if v(ai) < v(d) {
		ag = ai
		x = y
		goto N
	}
	goto T
k:
	E = au
	y = O
	goto f
U:
	E = 10
	y = O
	goto f
i:
	if base.B2i32(ah == 0) == 0 {
		E = W
		y = ag
		goto f
	}
	f = D
	goto b
O:
	if ah == 0 {
		goto i
	}
	bb = *I(p.Add(a, v(u(l0))+v(k[74])))
	O = x + 2
	au = Fn60722(m, bb, O)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	X = au & 255
	switch X + -110 {
	case 0:
		goto U
	case 1, 2, 3:
		goto V
	case 4:
		E = 13
		y = O
		goto f
	default:
	}
	if X == 34 {
		goto k
	}
	if X == 92 {
		goto k
	}
V:
	bd = Fn9813(m, C, 92)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto k
P:
	a8 = *I(p.Add(a, v(u(l0))+v(k[74])))
	a9 = Fn60722(m, a8, x+2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 44 {
		goto i
	}
	aF = x
	goto Q
e:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if bS != 0 {
		r = z
		n = n + 4
		goto y
	}
	goto p
I:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ay = bG
	goto J
H:
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	c = bE | bF<<16
	goto h
G:
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	c = bD
	goto h
F:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	c = bC
	goto h
K:
	bI = Fn52150(m, l0+12888, ab)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		G = bI
		goto L
	}
	m.ExcPending = 0
	m.G0 = aG
	Fn8954(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if c == 0 {
		goto W
	}
	bL = *I(p.Add(a, v(u(e))+4))
	bM = *I(p.Add(a, v(u(e))+156))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+bM)), 0, 4)))
	base.MemoryCopy(m, G, bN, c)
W:
	g = *I(p.Add(a, v(u(e))+4))
	bO = *I(p.Add(a, v(u(e))+156))
	switch bO + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
	}
g:
	bR = *I(p.Add(a, v(u(e))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+bR)), 0, 4))) = G
	goto e
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	goto g
Z:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(c)
	bP = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(bP)
	bQ = i(u(c) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(bQ)
	goto g
Y:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(c)
	goto g
X:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(c)
	goto g
}
func Fn61635(m *base.Module, l0 int32, l1 int32) int32 {
	var aH u
	a := m.M
	var D, d, aI, aJ, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, E, ab i
	var ac, ad, aT, F, ae, aU, r, af, G, ag, ah, aV, H, ai, aW, s i
	var aj, K, ak, aX, L, al, aY, t, am, N, an, aZ, O, ao, a0, c i
	var ap, w, aq, a1, a2, a3, P, x, ar, a4, q, as, at, a5, a6, Q i
	var a7, au, R, av, a8, y, aw, a9, z, ax, S, ay, ba, az, T, bb i
	var f, e, aA, aB, V, n, bc, g, A, bd, be, W, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, aC, aD, aE, X, o i
	var Y, Z, aa, aF, h, aG, C j
	_ = aR
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aN = *I(p.Add(a, k[79]))
	aO = *I(p.Add(a, k[80]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(D))
	l = 1
	base.AtomicStore32_8(m, l1, D, l)
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = Y
	if d == D {
		goto d
	}
	aP = Fn61769(m, 18648192, d, 896, 32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(aP))
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if aS == 0 {
		o = l
		goto b
	}
	E = aI * d
	if E == 0 {
		goto e
	}
	ab = l1 + 80
	ac = 32
	ad = Fn61769(m, 18648448, E, ac, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ad
	if ad == 0 {
		o = l
		goto b
	}
	F = 24
	ae = E
f:
	aU = *I(p.Add(a, u(ab)))
	r = aU + F
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-24)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8))) = Z
	af = ae + -1
	if af != 0 {
		F = F + 32
		ae = af
		goto f
	}
e:
	G = aJ * d
	if G == 0 {
		goto g
	}
	ag = 32
	ah = Fn61769(m, 18648704, G, ag, ag)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+84)) = ah
	if ah == 0 {
		o = l
		goto b
	}
	H = 24
	ai = G
h:
	aW = *I(p.Add(a, v(u(l1))+84))
	s = aW + H
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-16)), 0, 8))) = aa
	aj = ai + -1
	if aj != 0 {
		H = H + 32
		ai = aj
		goto h
	}
g:
	K = aK * d
	if K == 0 {
		goto i
	}
	ak = Fn61769(m, 18648960, K, 216, 32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = ak
	if ak == 0 {
		o = l
		goto b
	}
	L = 24
	al = K
j:
	aY = *I(p.Add(a, v(u(l1))+88))
	t = aY + L
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-24)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8))) = aF
	base.MemoryFill(m, t, i(0), i(192))
	am = al + -1
	if am != 0 {
		L = L + 216
		al = am
		goto j
	}
i:
	N = aL * d
	if N == 0 {
		goto d
	}
	an = Fn61769(m, 18649216, N, 88, 32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4))) = an
	if an == 0 {
		o = l
		goto b
	}
	O = 56
	ao = N
k:
	a0 = *I(p.Add(a, v(u(l1))+92))
	c = a0 + O
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 8))) = h
	aG = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-40)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8))) = h
	ap = ao + -1
	if ap != 0 {
		O = O + 88
		ao = ap
		goto k
	}
d:
	if aN != 0 {
		goto l
	}
	w = 0
m:
	if w == 0 {
		goto n
	}
	aq = Fn61769(m, 18649472, w, 8, 32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = aq
	if aq == 0 {
		o = l
		goto b
	}
	a2 = 0
	a3 = *I(p.Add(a, k[79]))
	P = a2
	x = a3
o:
	ar = 0
	if x == ar {
		z = ar
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+96))
	q = a4 + P<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = x
	as = 32
	at = Fn61769(m, 18649472, x, as, as)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = at
	a6 = 0
	Q = *I(p.Add(a, k[79]))
	if at == a6 {
		z = Q
		goto c
	}
	a7 = *I(p.Add(a, u(q)))
	if a7 == 0 {
		z = Q
		goto c
	}
	au = 0
	R = au
	av = au
p:
	a8 = *I(p.Add(a, v(u(q))+4))
	y = a8 + R
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = C
	aw = av + 1
	a9 = *I(p.Add(a, u(q)))
	if u(aw) < u(a9) {
		R = R + 32
		av = aw
		goto p
	}
	z = Q
c:
	ax = P + 1
	if ax != w {
		P = ax
		x = z
		goto o
	}
n:
	S = aM * d
	if S == 0 {
		goto q
	}
	ay = Fn61769(m, 18649728, S, 36, 32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = ay
	if ay == 0 {
		o = l
		goto b
	}
	az = S
	T = 0
r:
	bb = *I(p.Add(a, v(u(l1))+100))
	f = bb + T
	e = 0
	base.AtomicStore32_8(m, f, e, e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+12, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+16, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+20, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+24, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+28, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+32, i(0), 4))), u(e))
	aA = az + -1
	if aA != 0 {
		az = aA
		T = T + 36
		goto r
	}
q:
	if d == 0 {
		goto s
	}
	aB = 0
	V = aB
	n = aB
t:
	aH++
	if aH&2047 == 0 {
		base.SpinRelax()
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	g = bc + V
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 4))) = A
	bd = *I(p.Add(a, v(u(l1))+80))
	be = *I(p.Add(a, k[81]))
	W = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = bd + be*n<<(uint(W)%32)
	bf = *I(p.Add(a, v(u(l1))+84))
	bg = *I(p.Add(a, k[82]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = bf + bg*n<<(uint(W)%32)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	bi = *I(p.Add(a, k[83]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = bh + bi*n*216
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	bk = *I(p.Add(a, k[84]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4))) = bj + bk*n*88
	bl = *I(p.Add(a, k[80]))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 1))) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(A)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	bn = *I(p.Add(a, k[85]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+844)), 0, 4))) = bm + bn*n*36
	aC = *I(p.Add(a, v(u(l1))+96))
	if aC != 0 {
		goto u
	}
	aD = A
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = aD
	aE = n + 1
	if d != aE {
		V = V + 896
		n = aE
		goto t
	}
s:
	X = 0
	base.AtomicStore32_8(m, l1, X, X)
	o = X
b:
	return o
a:
	return 0
l:
	w = aO * d
	goto m
u:
	aD = aC + bl*n<<3
	goto v
}
func Fn61637(m *base.Module, l0 int32, l1 int32) int32 {
	var aH u
	a := m.M
	var D, d, aI, aJ, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, E, ab i
	var ac, ad, aT, F, ae, aU, r, af, G, ag, ah, aV, H, ai, aW, s i
	var aj, K, ak, aX, L, al, aY, t, am, N, an, aZ, O, ao, a0, c i
	var ap, w, aq, a1, a2, a3, P, x, ar, a4, q, as, at, a5, a6, Q i
	var a7, au, R, av, a8, y, aw, a9, z, ax, S, ay, ba, az, T, bb i
	var f, e, aA, aB, V, n, bc, g, A, bd, be, W, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, aC, aD, aE, X, o i
	var Y, Z, aa, aF, h, aG, C j
	_ = aR
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aN = *I(p.Add(a, k[79]))
	aO = *I(p.Add(a, k[80]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(D))
	l = 1
	base.AtomicStore32_8(m, l1, D, l)
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = Y
	if d == D {
		goto d
	}
	aP = Fn61769(m, 18651008, d, 768, 32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(aP))
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if aS == 0 {
		o = l
		goto b
	}
	E = aI * d
	if E == 0 {
		goto e
	}
	ab = l1 + 80
	ac = 32
	ad = Fn61769(m, 18651264, E, ac, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ad
	if ad == 0 {
		o = l
		goto b
	}
	F = 24
	ae = E
f:
	aU = *I(p.Add(a, u(ab)))
	r = aU + F
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-24)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8))) = Z
	af = ae + -1
	if af != 0 {
		F = F + 32
		ae = af
		goto f
	}
e:
	G = aJ * d
	if G == 0 {
		goto g
	}
	ag = 32
	ah = Fn61769(m, 18651520, G, ag, ag)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+84)) = ah
	if ah == 0 {
		o = l
		goto b
	}
	H = 24
	ai = G
h:
	aW = *I(p.Add(a, v(u(l1))+84))
	s = aW + H
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-16)), 0, 8))) = aa
	aj = ai + -1
	if aj != 0 {
		H = H + 32
		ai = aj
		goto h
	}
g:
	K = aK * d
	if K == 0 {
		goto i
	}
	ak = Fn61769(m, 18651776, K, 216, 32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = ak
	if ak == 0 {
		o = l
		goto b
	}
	L = 24
	al = K
j:
	aY = *I(p.Add(a, v(u(l1))+88))
	t = aY + L
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-24)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8))) = aF
	base.MemoryFill(m, t, i(0), i(192))
	am = al + -1
	if am != 0 {
		L = L + 216
		al = am
		goto j
	}
i:
	N = aL * d
	if N == 0 {
		goto d
	}
	an = Fn61769(m, 18652032, N, 88, 32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4))) = an
	if an == 0 {
		o = l
		goto b
	}
	O = 56
	ao = N
k:
	a0 = *I(p.Add(a, v(u(l1))+92))
	c = a0 + O
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 8))) = h
	aG = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-40)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8))) = h
	ap = ao + -1
	if ap != 0 {
		O = O + 88
		ao = ap
		goto k
	}
d:
	if aN != 0 {
		goto l
	}
	w = 0
m:
	if w == 0 {
		goto n
	}
	aq = Fn61769(m, 18652288, w, 8, 32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = aq
	if aq == 0 {
		o = l
		goto b
	}
	a2 = 0
	a3 = *I(p.Add(a, k[79]))
	P = a2
	x = a3
o:
	ar = 0
	if x == ar {
		z = ar
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+96))
	q = a4 + P<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = x
	as = 32
	at = Fn61769(m, 18652288, x, as, as)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = at
	a6 = 0
	Q = *I(p.Add(a, k[79]))
	if at == a6 {
		z = Q
		goto c
	}
	a7 = *I(p.Add(a, u(q)))
	if a7 == 0 {
		z = Q
		goto c
	}
	au = 0
	R = au
	av = au
p:
	a8 = *I(p.Add(a, v(u(q))+4))
	y = a8 + R
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = C
	aw = av + 1
	a9 = *I(p.Add(a, u(q)))
	if u(aw) < u(a9) {
		R = R + 32
		av = aw
		goto p
	}
	z = Q
c:
	ax = P + 1
	if ax != w {
		P = ax
		x = z
		goto o
	}
n:
	S = aM * d
	if S == 0 {
		goto q
	}
	ay = Fn61769(m, 18652544, S, 36, 32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = ay
	if ay == 0 {
		o = l
		goto b
	}
	az = S
	T = 0
r:
	bb = *I(p.Add(a, v(u(l1))+100))
	f = bb + T
	e = 0
	base.AtomicStore32_8(m, f, e, e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+12, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+16, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+20, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+24, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+28, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+32, i(0), 4))), u(e))
	aA = az + -1
	if aA != 0 {
		az = aA
		T = T + 36
		goto r
	}
q:
	if d == 0 {
		goto s
	}
	aB = 0
	V = aB
	n = aB
t:
	aH++
	if aH&2047 == 0 {
		base.SpinRelax()
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	g = bc + V
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 4))) = A
	bd = *I(p.Add(a, v(u(l1))+80))
	be = *I(p.Add(a, k[81]))
	W = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = bd + be*n<<(uint(W)%32)
	bf = *I(p.Add(a, v(u(l1))+84))
	bg = *I(p.Add(a, k[82]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = bf + bg*n<<(uint(W)%32)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	bi = *I(p.Add(a, k[83]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = bh + bi*n*216
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	bk = *I(p.Add(a, k[84]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4))) = bj + bk*n*88
	bl = *I(p.Add(a, k[80]))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 1))) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(A)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	bn = *I(p.Add(a, k[85]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+732)), 0, 4))) = bm + bn*n*36
	aC = *I(p.Add(a, v(u(l1))+96))
	if aC != 0 {
		goto u
	}
	aD = A
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = aD
	aE = n + 1
	if d != aE {
		V = V + 768
		n = aE
		goto t
	}
s:
	X = 0
	base.AtomicStore32_8(m, l1, X, X)
	o = X
b:
	return o
a:
	return 0
l:
	w = aO * d
	goto m
u:
	aD = aC + bl*n<<3
	goto v
}
func Fn61641(m *base.Module, l0 int32, l1 int32) int32 {
	var aH u
	a := m.M
	var D, d, aI, aJ, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, E, ab i
	var ac, ad, aT, F, ae, aU, r, af, G, ag, ah, aV, H, ai, aW, s i
	var aj, K, ak, aX, L, al, aY, t, am, N, an, aZ, O, ao, a0, c i
	var ap, w, aq, a1, a2, a3, P, x, ar, a4, q, as, at, a5, a6, Q i
	var a7, au, R, av, a8, y, aw, a9, z, ax, S, ay, ba, az, T, bb i
	var f, e, aA, aB, V, n, bc, g, A, bd, be, W, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, aC, aD, aE, X, o i
	var Y, Z, aa, aF, h, aG, C j
	_ = aR
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aN = *I(p.Add(a, k[79]))
	aO = *I(p.Add(a, k[80]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(D))
	l = 1
	base.AtomicStore32_8(m, l1, D, l)
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = Y
	if d == D {
		goto d
	}
	aP = Fn61769(m, 18657152, d, 576, 32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(aP))
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if aS == 0 {
		o = l
		goto b
	}
	E = aI * d
	if E == 0 {
		goto e
	}
	ab = l1 + 80
	ac = 32
	ad = Fn61769(m, 18657408, E, ac, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ad
	if ad == 0 {
		o = l
		goto b
	}
	F = 24
	ae = E
f:
	aU = *I(p.Add(a, u(ab)))
	r = aU + F
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-24)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8))) = Z
	af = ae + -1
	if af != 0 {
		F = F + 32
		ae = af
		goto f
	}
e:
	G = aJ * d
	if G == 0 {
		goto g
	}
	ag = 32
	ah = Fn61769(m, 18657664, G, ag, ag)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+84)) = ah
	if ah == 0 {
		o = l
		goto b
	}
	H = 24
	ai = G
h:
	aW = *I(p.Add(a, v(u(l1))+84))
	s = aW + H
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-16)), 0, 8))) = aa
	aj = ai + -1
	if aj != 0 {
		H = H + 32
		ai = aj
		goto h
	}
g:
	K = aK * d
	if K == 0 {
		goto i
	}
	ak = Fn61769(m, 18657920, K, 216, 32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = ak
	if ak == 0 {
		o = l
		goto b
	}
	L = 24
	al = K
j:
	aY = *I(p.Add(a, v(u(l1))+88))
	t = aY + L
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-24)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8))) = aF
	base.MemoryFill(m, t, i(0), i(192))
	am = al + -1
	if am != 0 {
		L = L + 216
		al = am
		goto j
	}
i:
	N = aL * d
	if N == 0 {
		goto d
	}
	an = Fn61769(m, 18658176, N, 88, 32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4))) = an
	if an == 0 {
		o = l
		goto b
	}
	O = 56
	ao = N
k:
	a0 = *I(p.Add(a, v(u(l1))+92))
	c = a0 + O
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 8))) = h
	aG = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-40)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8))) = h
	ap = ao + -1
	if ap != 0 {
		O = O + 88
		ao = ap
		goto k
	}
d:
	if aN != 0 {
		goto l
	}
	w = 0
m:
	if w == 0 {
		goto n
	}
	aq = Fn61769(m, 18658432, w, 8, 32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = aq
	if aq == 0 {
		o = l
		goto b
	}
	a2 = 0
	a3 = *I(p.Add(a, k[79]))
	P = a2
	x = a3
o:
	ar = 0
	if x == ar {
		z = ar
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+96))
	q = a4 + P<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = x
	as = 32
	at = Fn61769(m, 18658432, x, as, as)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = at
	a6 = 0
	Q = *I(p.Add(a, k[79]))
	if at == a6 {
		z = Q
		goto c
	}
	a7 = *I(p.Add(a, u(q)))
	if a7 == 0 {
		z = Q
		goto c
	}
	au = 0
	R = au
	av = au
p:
	a8 = *I(p.Add(a, v(u(q))+4))
	y = a8 + R
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = C
	aw = av + 1
	a9 = *I(p.Add(a, u(q)))
	if u(aw) < u(a9) {
		R = R + 32
		av = aw
		goto p
	}
	z = Q
c:
	ax = P + 1
	if ax != w {
		P = ax
		x = z
		goto o
	}
n:
	S = aM * d
	if S == 0 {
		goto q
	}
	ay = Fn61769(m, 18658688, S, 36, 32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = ay
	if ay == 0 {
		o = l
		goto b
	}
	az = S
	T = 0
r:
	bb = *I(p.Add(a, v(u(l1))+100))
	f = bb + T
	e = 0
	base.AtomicStore32_8(m, f, e, e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+12, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+16, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+20, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+24, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+28, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+32, i(0), 4))), u(e))
	aA = az + -1
	if aA != 0 {
		az = aA
		T = T + 36
		goto r
	}
q:
	if d == 0 {
		goto s
	}
	aB = 0
	V = aB
	n = aB
t:
	aH++
	if aH&2047 == 0 {
		base.SpinRelax()
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	g = bc + V
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 4))) = A
	bd = *I(p.Add(a, v(u(l1))+80))
	be = *I(p.Add(a, k[81]))
	W = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = bd + be*n<<(uint(W)%32)
	bf = *I(p.Add(a, v(u(l1))+84))
	bg = *I(p.Add(a, k[82]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = bf + bg*n<<(uint(W)%32)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	bi = *I(p.Add(a, k[83]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = bh + bi*n*216
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	bk = *I(p.Add(a, k[84]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4))) = bj + bk*n*88
	bl = *I(p.Add(a, k[80]))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 1))) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(A)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	bn = *I(p.Add(a, k[85]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+572)), 0, 4))) = bm + bn*n*36
	aC = *I(p.Add(a, v(u(l1))+96))
	if aC != 0 {
		goto u
	}
	aD = A
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = aD
	aE = n + 1
	if d != aE {
		V = V + 576
		n = aE
		goto t
	}
s:
	X = 0
	base.AtomicStore32_8(m, l1, X, X)
	o = X
b:
	return o
a:
	return 0
l:
	w = aO * d
	goto m
u:
	aD = aC + bl*n<<3
	goto v
}
func Fn64237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, d, l, n, o, e, q, f, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, bY, k i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce j
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	var cv, cw, cx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, A, F, N, R, V, Z, ad, ah, al, ap, at, ax, aB, aF, aJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aN, aR, aV, aZ, a3, a7, bb, bf, bj, bn, br, bv, bz, bD, bH, bL
	_, _, _ = bP, bT, bX
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	f = l
f:
	switch f & 65535 {
	case 0, 1, 2, 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	default:
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	f = e
	goto f
P:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8)))
	bV = *I(p.Add(a, u(c)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 32, 4)))
	bX = m.T0[bW].(func(*base.Module, i, j, i) i)(m, c, cx, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto a
O:
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 8)))
	bR = *I(p.Add(a, u(c)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 32, 4)))
	bT = m.T0[bS].(func(*base.Module, i, j, i) i)(m, c, cw, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto a
N:
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 8)))
	bN = *I(p.Add(a, u(c)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 32, 4)))
	bP = m.T0[bO].(func(*base.Module, i, j, i) i)(m, c, cv, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto a
M:
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 864, 8)))
	bJ = *I(p.Add(a, u(c)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 32, 4)))
	bL = m.T0[bK].(func(*base.Module, i, j, i) i)(m, c, cu, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto a
L:
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 856, 8)))
	bF = *I(p.Add(a, u(c)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 32, 4)))
	bH = m.T0[bG].(func(*base.Module, i, j, i) i)(m, c, ct, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	goto a
K:
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 8)))
	bB = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 32, 4)))
	bD = m.T0[bC].(func(*base.Module, i, j, i) i)(m, c, cs, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
J:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 8)))
	bx = *I(p.Add(a, u(c)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 32, 4)))
	bz = m.T0[by].(func(*base.Module, i, j, i) i)(m, c, cr, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto a
I:
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 832, 8)))
	bt = *I(p.Add(a, u(c)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 32, 4)))
	bv = m.T0[bu].(func(*base.Module, i, j, i) i)(m, c, cq, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto a
H:
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 824, 8)))
	bp = *I(p.Add(a, u(c)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 4)))
	br = m.T0[bq].(func(*base.Module, i, j, i) i)(m, c, cp, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
G:
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 8)))
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 32, 4)))
	bn = m.T0[bm].(func(*base.Module, i, j, i) i)(m, c, co, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
F:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 808, 8)))
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 32, 4)))
	bj = m.T0[bi].(func(*base.Module, i, j, i) i)(m, c, cn, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
E:
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 800, 8)))
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 32, 4)))
	bf = m.T0[be].(func(*base.Module, i, j, i) i)(m, c, cm, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto a
D:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 792, 8)))
	a9 = *I(p.Add(a, u(c)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 32, 4)))
	bb = m.T0[ba].(func(*base.Module, i, j, i) i)(m, c, cl, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto a
C:
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 8)))
	a5 = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, j, i) i)(m, c, ck, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
B:
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 8)))
	a1 = *I(p.Add(a, u(c)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 32, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, j, i) i)(m, c, cj, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto a
A:
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 768, 8)))
	aX = *I(p.Add(a, u(c)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, j, i) i)(m, c, ci, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto a
z:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 760, 8)))
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, j, i) i)(m, c, ch, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
y:
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 752, 8)))
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, j, i) i)(m, c, cg, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
x:
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 8)))
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	aN = m.T0[aM].(func(*base.Module, i, j, i) i)(m, c, cf, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
w:
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 736, 8)))
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 32, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, j, i) i)(m, c, ce, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
v:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 8)))
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = m.T0[aE].(func(*base.Module, i, j, i) i)(m, c, cd, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
u:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 720, 8)))
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, c, cc, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
t:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 8)))
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	ax = m.T0[aw].(func(*base.Module, i, j, i) i)(m, c, cb, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
s:
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 8)))
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	at = m.T0[as].(func(*base.Module, i, j, i) i)(m, c, ca, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
r:
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 8)))
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, c, b9, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
q:
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 8)))
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, j, i) i)(m, c, b8, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
p:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 680, 8)))
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, j, i) i)(m, c, b7, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
o:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 8)))
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, j, i) i)(m, c, b6, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
n:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8)))
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, j, i) i)(m, c, b5, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
m:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 8)))
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, j, i) i)(m, c, b4, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
l:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 8)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, c, b3, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
k:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 8)))
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, c, b2, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
j:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, b1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 8)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, c, b0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 8)))
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, j, i) i)(m, c, bZ, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	Fn63368(m, l0+24, f&65535, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn64253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, d, l, n, o, e, q, f, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, bY, k i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce j
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	var cv, cw, cx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, A, F, N, R, V, Z, ad, ah, al, ap, at, ax, aB, aF, aJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aN, aR, aV, aZ, a3, a7, bb, bf, bj, bn, br, bv, bz, bD, bH, bL
	_, _, _ = bP, bT, bX
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	f = l
f:
	switch f & 65535 {
	case 0, 1, 2:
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
	case 14:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 21:
		goto z
	case 22:
		goto A
	case 23:
		goto B
	case 24:
		goto C
	case 25:
		goto D
	case 26:
		goto E
	case 27:
		goto F
	case 28:
		goto G
	case 29:
		goto H
	case 30:
		goto I
	case 31:
		goto J
	case 32:
		goto K
	case 33:
		goto L
	case 34:
		goto M
	case 35:
		goto N
	case 36:
		goto O
	case 37:
		goto P
	default:
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	f = e
	goto f
P:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 8)))
	bV = *I(p.Add(a, u(c)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 32, 4)))
	bX = m.T0[bW].(func(*base.Module, i, j, i) i)(m, c, cx, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto a
O:
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 8)))
	bR = *I(p.Add(a, u(c)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 32, 4)))
	bT = m.T0[bS].(func(*base.Module, i, j, i) i)(m, c, cw, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto a
N:
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 680, 8)))
	bN = *I(p.Add(a, u(c)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 32, 4)))
	bP = m.T0[bO].(func(*base.Module, i, j, i) i)(m, c, cv, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto a
M:
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 8)))
	bJ = *I(p.Add(a, u(c)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 32, 4)))
	bL = m.T0[bK].(func(*base.Module, i, j, i) i)(m, c, cu, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto a
L:
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8)))
	bF = *I(p.Add(a, u(c)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 32, 4)))
	bH = m.T0[bG].(func(*base.Module, i, j, i) i)(m, c, ct, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	goto a
K:
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 8)))
	bB = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 32, 4)))
	bD = m.T0[bC].(func(*base.Module, i, j, i) i)(m, c, cs, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
J:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 8)))
	bx = *I(p.Add(a, u(c)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 32, 4)))
	bz = m.T0[by].(func(*base.Module, i, j, i) i)(m, c, cr, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto a
I:
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 8)))
	bt = *I(p.Add(a, u(c)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 32, 4)))
	bv = m.T0[bu].(func(*base.Module, i, j, i) i)(m, c, cq, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto a
H:
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 8)))
	bp = *I(p.Add(a, u(c)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 4)))
	br = m.T0[bq].(func(*base.Module, i, j, i) i)(m, c, cp, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
G:
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 8)))
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 32, 4)))
	bn = m.T0[bm].(func(*base.Module, i, j, i) i)(m, c, co, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
F:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 8)))
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 32, 4)))
	bj = m.T0[bi].(func(*base.Module, i, j, i) i)(m, c, cn, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
E:
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8)))
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 32, 4)))
	bf = m.T0[be].(func(*base.Module, i, j, i) i)(m, c, cm, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto a
D:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 8)))
	a9 = *I(p.Add(a, u(c)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 32, 4)))
	bb = m.T0[ba].(func(*base.Module, i, j, i) i)(m, c, cl, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto a
C:
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 8)))
	a5 = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, j, i) i)(m, c, ck, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
B:
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 584, 8)))
	a1 = *I(p.Add(a, u(c)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 32, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, j, i) i)(m, c, cj, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto a
A:
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 8)))
	aX = *I(p.Add(a, u(c)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, j, i) i)(m, c, ci, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto a
z:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 8)))
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, j, i) i)(m, c, ch, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
y:
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 8)))
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, j, i) i)(m, c, cg, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
x:
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	aN = m.T0[aM].(func(*base.Module, i, j, i) i)(m, c, cf, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
w:
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8)))
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 32, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, j, i) i)(m, c, ce, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
v:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8)))
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = m.T0[aE].(func(*base.Module, i, j, i) i)(m, c, cd, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
u:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, c, cc, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
t:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 8)))
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	ax = m.T0[aw].(func(*base.Module, i, j, i) i)(m, c, cb, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
s:
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8)))
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	at = m.T0[as].(func(*base.Module, i, j, i) i)(m, c, ca, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
r:
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, c, b9, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
q:
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 8)))
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, j, i) i)(m, c, b8, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
p:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 8)))
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, j, i) i)(m, c, b7, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
o:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8)))
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, j, i) i)(m, c, b6, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
n:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8)))
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, j, i) i)(m, c, b5, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
m:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 8)))
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, j, i) i)(m, c, b4, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
l:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 8)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, c, b3, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
k:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8)))
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, c, b2, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
j:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, b1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, c, b0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
h:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, j, i) i)(m, c, bZ, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	Fn63364(m, l0+24, f&65535, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn65225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, af, ag, ah, ai, aj, y, ak, al, am, an, ao, ap, l, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, z, aD, e, A i
	var aE, C, D, aF, aG, E, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, F, aV, f, G, aW, H, n, o, K, L, N, O i
	var P, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, T, be, bf, bg, bh, c, U, d, bi, g, bj, h i
	var bk, V, bl, W, bm, X, q, r, s, Y, Z, aa, ab, ac, t, bn i
	var bo, bp, ad, bq, br, bs, bt, bu, bv, bw, bx, by, bz, w, bA, bB i
	var bC, k, bD, bE, bF, x i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU j
	_, _, _, _ = aL, a4, bi, bk
	ae = m.G0
	b = ae - 96
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if af < 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = ag
	bG = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bG
i:
	y = Fn65228(m, l0, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto j
	}
	if y != 0 {
		goto k
	}
	l = 0
l:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < aq {
		goto m
	}
	ar = *I(p.Add(a, v(u(b))+48))
	as = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ar, as&2147483647)
	a = m.M
m:
	if l != 0 {
		x = l
		goto c
	}
	at = i(*S(p.Add(a, v(u(l1))+11)))
	if at < 0 {
		goto n
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = au
	bI = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+16)) = bI
o:
	ay = i(*S(p.Add(a, v(u(b))+27)))
	if ay < 0 {
		goto p
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = az
	bJ = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = bJ
q:
	z = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if e < z {
		goto r
	}
	A = e
s:
	if u(A) < 8 {
		D = z
		goto t
	}
	aE = *I(p.Add(a, v(u(b))+80))
	if e < 0 {
		goto u
	}
	C = b + 80
v:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	D = base.B2i32(bK == 6859934878652593269)
t:
	if -1 < e {
		goto w
	}
	aF = *I(p.Add(a, v(u(b))+80))
	aG = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
w:
	E = i(*S(p.Add(a, v(u(b))+27)))
	if D == 0 {
		goto x
	}
	if E < 0 {
		goto y
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = aH
	bL = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+32)) = bL
z:
	aL = Fn16251(m, b+32, 4, 3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto A
	}
d:
	bf = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < bf {
		goto B
	}
	bg = *I(p.Add(a, v(u(b))+16))
	bh = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
B:
	c = 0
	U = *I(p.Add(a, v(u(b))+36))
	d = i(*S(p.Add(a, v(u(b))+43)))
	bi = base.B2i32(d < c)
	if d < c {
		goto C
	}
	g = d
D:
	bj = *I(p.Add(a, v(u(l1))+4))
	h = i(*S(p.Add(a, v(u(l1))+11)))
	bk = base.B2i32(h < 0)
	if h < 0 {
		goto E
	}
	V = h
F:
	if g != V {
		goto G
	}
	bl = *I(p.Add(a, v(u(b))+32))
	if d < c {
		goto H
	}
	W = b + 32
I:
	bm = *I(p.Add(a, u(l1)))
	if h < 0 {
		goto J
	}
	X = l1
K:
	q = 0
	if g == q {
		t = q
		goto e
	}
	r = W
	s = X
	Y = g
L:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if Z != aa {
		goto M
	}
	ab = 1
	ac = Y + -1
	if ac != 0 {
		r = r + ab
		s = s + ab
		Y = ac
		goto L
	}
	t = q
e:
	if t == 0 {
		k = c
		goto f
	}
G:
	if d < c {
		goto N
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = bn
	bS = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(b))) = bS
O:
	ad = Fn65228(m, l0, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto P
	}
	if ad != 0 {
		goto Q
	}
	w = 0
R:
	bA = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < bA {
		k = w
		goto f
	}
	bB = *I(p.Add(a, u(b)))
	bC = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
	k = w
f:
	bD = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < bD {
		x = k
		goto c
	}
	bE = *I(p.Add(a, v(u(b))+32))
	bF = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
	x = k
c:
	m.G0 = b + 96
	return x
h:
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b+48, ah, ai)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto i
	}
b:
	return 0
j:
	al = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < am {
		goto S
	}
	an = *I(p.Add(a, v(u(b))+48))
	ao = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, an, ao&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto b
k:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	l = ap
	goto l
n:
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b+16, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto o
T:
	T = b + 24
	be = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = be
	*I(p.Add(a, u(T))) = 0
	bR = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+32)) = bR
	*J(p.Add(a, v(u(b))+16)) = 0
	goto d
a:
	ba = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < bb {
		goto U
	}
	bc = *I(p.Add(a, v(u(b))+16))
	bd = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto b
p:
	aA = *I(p.Add(a, v(u(b))+16))
	aB = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, b+80, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto q
r:
	A = aD
	goto s
u:
	C = aE
	goto v
x:
	if E < 0 {
		goto V
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = aR
	bN = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+64)) = bN
W:
	F = 0
	aV = *I(p.Add(a, v(u(b))+68))
	f = i(*S(p.Add(a, v(u(b))+75)))
	if f < F {
		goto X
	}
	G = f
Y:
	if u(G) < 5 {
		R = F
		goto Z
	}
	aW = *I(p.Add(a, v(u(b))+64))
	if f < 0 {
		goto aa
	}
	H = b + 64
ab:
	n = H
	o = 545307
	K = 5
ac:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if L != N {
		goto ad
	}
	O = 1
	P = K + -1
	if P != 0 {
		n = n + O
		o = o + O
		K = P
		goto ac
	}
	Q = 0
ae:
	R = base.B2i32(Q == 0)
Z:
	if -1 < f {
		goto af
	}
	aX = *I(p.Add(a, v(u(b))+64))
	aY = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
af:
	if R == 0 {
		goto T
	}
	aZ = i(*S(p.Add(a, v(u(b))+27)))
	if aZ < 0 {
		goto ag
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = a0
	bO = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+32)) = bO
ah:
	a4 = Fn7949(m, b+32, 4, 1057775, 3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto ai
	}
	goto d
y:
	aI = *I(p.Add(a, v(u(b))+16))
	aJ = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, b+32, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto z
A:
	aN = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aO {
		goto aj
	}
	aP = *I(p.Add(a, v(u(b))+32))
	aQ = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
V:
	aS = *I(p.Add(a, v(u(b))+16))
	aT = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, b+64, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto W
X:
	G = aV
	goto Y
aa:
	H = aW
	goto ab
ad:
	Q = L - N
	goto ae
ag:
	a1 = *I(p.Add(a, v(u(b))+16))
	a2 = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, b+32, a1, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto ah
ai:
	a6 = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < a7 {
		goto ak
	}
	a8 = *I(p.Add(a, v(u(b))+32))
	a9 = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
C:
	g = U
	goto D
E:
	V = bj
	goto F
H:
	W = bl
	goto I
J:
	X = bm
	goto K
M:
	t = Z - aa
	goto e
g:
	bv = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < bw {
		goto al
	}
	bx = *I(p.Add(a, v(u(b))+32))
	by = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, bx, by&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto b
N:
	bo = *I(p.Add(a, v(u(b))+32))
	Fn7948(m, b, bo, U)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto g
	}
	goto O
P:
	br = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < bs {
		goto am
	}
	bt = *I(p.Add(a, u(b)))
	bu = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto g
Q:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	w = bz
	goto R
}
func Fn65446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, ad, ae, aJ, aK, aL, x, af, aM, y, n, o, ag, ah, d i
	var z, q, A, ai, D, aj, E, ak, al, C, am, an, c, r, aN, e i
	var aO, ao, aP, ap, aq, s, aQ, ar, F, G, aR, K, L, N, as, at i
	var O, aS, k, P, aT, Q, R, aU, T, U, V, au, av, W, aV, f i
	var X, aW, aw, aX, ax, aY, ay, aZ, a0, az, Y, a1, aA, aB, a2, a3 i
	var aC, a4, a5, aD, a6, a7, a8, aE, aF, a9, g, l, ba i
	var Z, bb, bc, t, aa, w, ab, aG, aH, ac, bd j
	_, _ = aS, aV
	aI = m.G0
	b = aI - 96
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	if ae != 28511 {
		goto i
	}
	aJ = *I(p.Add(a, v(u(ad))+24))
	aK = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1 + aK
	*I(p.Add(a, v(u(b))+36)) = l1
	x = 0
	*I(p.Add(a, v(u(b))+32)) = x
	af = 14050636
	*I(p.Add(a, v(u(b))+28)) = af
	*I(p.Add(a, v(u(b))+24)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = x
	*I(p.Add(a, v(u(b))+80)) = l1
	*I(p.Add(a, v(u(b))+76)) = x
	*I(p.Add(a, v(u(b))+72)) = l0
	aM = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(b))+44)) = aM
	y = b + 48
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = af
	aa = bb
	ab = bc
	n = o
	t = aa
	w = ab
f:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if ag == 0 {
		goto j
	}
	ah = n + 2
	*I(p.Add(a, v(u(b))+28)) = ah
	g = ag
	l = ah
c:
	aG = 63
	aH = 8
	ac = (w&aG+t)*base.I64_extend_i32_u(i(u(g)>>8)) + w<<(uint(aH)%64) ^ w
	o = l
	aa = t + 6
	ab = (t+ac&aG+3)*base.I64_extend_i32_u(g&255) + ac<<(uint(aH)%64) ^ ac
	n = o
	t = aa
	w = ab
	goto f
g:
	m.G0 = b + 96
	return
a:
	*J(p.Add(a, u(l3))) = w
	*J(p.Add(a, u(l4))) = t
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	*I(p.Add(a, v(u(b))+16)) = ae
	bd = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = bd
	Fn65441(m, l0, b+8, l1, l2, l3, l4)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		goto g
	}
e:
	return
j:
	d = *I(p.Add(a, v(u(b))+36))
	z = *I(p.Add(a, v(u(b))+40))
	if u(z) <= u(d) {
		goto a
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	A = q & 255
	if -1 < q {
		c = A
		r = 1
		goto d
	}
	if 4294967263 < u(q) {
		goto k
	}
	if u(q) < 4294967234 {
		goto a
	}
	if u(z) < u(d+2) {
		goto a
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if ai&192 != 128 {
		goto a
	}
	c = ai&63 | A<<6&1984
	r = 2
d:
	*I(p.Add(a, v(u(b))+36)) = d + r
	aN = *I(p.Add(a, v(u(b))+84))
	*I(p.Add(a, v(u(b))+84)) = aN + 1
	e = *I(p.Add(a, v(u(b))+44))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if u(c) <= u(aO) {
		goto l
	}
	*I(p.Add(a, v(u(b))+32)) = 0
	ao = 14050636
	*I(p.Add(a, v(u(b))+28)) = ao
	g = 65533
	l = ao
	goto c
k:
	if 4294967279 < u(q) {
		goto m
	}
	if u(z) < u(d+3) {
		goto a
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	if D&49344 != 32896 {
		goto a
	}
	aj = A << 12 & 61440
	E = aj | D<<6&4032
	if u(E) < 2048 {
		goto a
	}
	ak = E | i(u(D)>>8)&63
	al = 3
	if u(E) < 55296 {
		c = ak
		r = al
		goto d
	}
	if 57344 <= u(aj) {
		c = ak
		r = al
		goto d
	}
	goto a
m:
	if u(z) < u(d+4) {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if C&-1061109512 != -2139062032 {
		goto a
	}
	am = 4
	an = C<<(uint(am)%32)&258048 | A<<18&1835008
	if u(an+-1114112) < 4293918720 {
		goto a
	}
	c = i(u(C)>>10)&4032 | i(u(C)>>24)&63 | an
	r = am
	goto d
l:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if aP != 1 {
		Y = e
		goto h
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap+c&4095)), 0, 1))))
	if n == 14050636 {
		goto b
	}
	if -1 < aq {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+68))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap+s&4095)), 0, 1))))
	if aQ&64 == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(e))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if F == G {
		goto b
	}
	aR = base.I32_div_s(G-F, i(84))
	K = F
	L = aR
n:
	N = i(u(L) >> 1)
	as = 84
	at = K + N*as
	O = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	aS = base.B2i32(u(O) < u(c))
	if u(O) < u(c) {
		goto o
	}
	k = K
p:
	if u(O) < u(c) {
		goto q
	}
	P = N
r:
	if P != 0 {
		K = k
		L = P
		goto n
	}
	if k == G {
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aT != c {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if Q == R {
		goto b
	}
	aU = base.I32_div_s(R-Q, i(84))
	T = aU
	U = Q
s:
	V = i(u(T) >> 1)
	au = 84
	av = U + V*au
	W = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aV = base.B2i32(u(W) < u(s))
	if u(W) < u(s) {
		goto t
	}
	f = U
u:
	if u(W) < u(s) {
		goto v
	}
	X = V
w:
	if X != 0 {
		T = X
		U = f
		goto s
	}
	if f == R {
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aW != s {
		goto b
	}
	aw = *I(p.Add(a, v(u(b))+24))
	aX = *I(p.Add(a, u(e)))
	if aX != 2 {
		goto x
	}
	*I(p.Add(a, v(u(b))+76)) = 7
	ax = f + aw<<1 + 34
y:
	*I(p.Add(a, v(u(b))+68)) = 0
	*I(p.Add(a, v(u(b))+32)) = 3
	*I(p.Add(a, v(u(b))+28)) = ax
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+aw<<1)), 28, 2))))
	aE = aY
z:
	aF = aE & 65535
	if aF == 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(b))+28))
	g = aF
	l = a9
	goto c
A:
	a6 = *I(p.Add(a, v(u(b))+84))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	*I(p.Add(a, v(u(b))+84)) = a6 + a7
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	aE = a8
	goto z
h:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	aA = i(u(c) >> 8)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(a1+aA<<2)), 0, 4)))
	if aB != 0 {
		goto B
	}
	a2 = 0
	*H(p.Add(a, v(u(b))+50)) = h(a2)
	*I(p.Add(a, v(u(b))+32)) = 3
	*I(p.Add(a, v(u(b))+28)) = y
	a3 = c | 32768
	*H(p.Add(a, v(u(b))+48)) = h(a3)
	if u(c+-13312) < 6582 {
		g = 64384
		l = y
		goto c
	}
	aC = i(u(c) >> 15)
	if 20901 < u(c+-19968) {
		goto C
	}
	g = aC | 64320
	l = y
	goto c
b:
	if aq&1 == 0 {
		az = e
		goto D
	}
	ay = Fn65415(m, b+24, c, b+92)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	if ay != 0 {
		goto A
	}
	a0 = *I(p.Add(a, v(u(b))+44))
	az = a0
D:
	*I(p.Add(a, v(u(b))+68)) = c
	Y = az
	goto h
o:
	k = at + as
	goto p
q:
	P = L + (N ^ -1)
	goto r
t:
	f = av + au
	goto u
v:
	X = T + (V ^ -1)
	goto w
x:
	ax = f + 30
	goto y
B:
	a4 = *I(p.Add(a, v(u(Y))+12))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4+aA)), 0, 1))))
	*I(p.Add(a, v(u(b))+32)) = 768
	aD = aB + a5*(c&255)<<1
	*I(p.Add(a, v(u(b))+28)) = aD
	o = aD
	n = o
	goto f
C:
	g = aC | 64448
	l = y
	goto c
}
func Fn65978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bn, bo, h, t, ae, af, C, ay, az, D, aA, aB, aC, aD, e, aE i
	var aF, o, l, bp, aG, aH, w, ag, bq, br, bs, bt, aI, bu, bv, aJ i
	var bw, aK, aL, aM, bx, by, aN, aO, bz, bA, aP, bB, bC, E, F, ah i
	var x, bD, ai, aQ, aR, G, K, bE, bF, aS, q, aT, bG, aj, aU, aV i
	var L, N, ak, c, bH, al, aW, aX, y, am, f, aY, r, aZ, an, bI i
	var ao, g, bJ, z, bK, O, a0, bL, P, s, ap, Q, aq, R, S, ar i
	var bM, a1, bN, bO, a2, T, U, a3, a4, as, at, au, av, a5, d, a6 i
	var a7, b i
	var A, bP, aw, a8, bQ, bR, bS, V, bT, W, X, bU, bV, bW, bX, bY j
	var bZ, b0, b1, b2, b3, a9, ba, bb, bc, b4, Y, Z, aa, bd, b5, be j
	var b6, bf, b7, bg, bh, ax, bi, bj, bk, bl, ab, ac, n, ad, b8, bm j
	var b9 j
	if l7 == 0 {
		h = l5
		t = l6
		goto n
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	bo = *I(p.Add(a, v(u(l7))+4))
	h = bo
	t = bn
n:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30060, 4)))
	if ae != 0 {
		goto o
	}
	af = 5
p:
	if u(af) <= u(l4) {
		goto q
	}
	au = l4
	av = l1
f:
	if au != 0 {
		goto g
	}
	a5 = av - l1
r:
	return a5
g:
	return -72
a:
	if d == -10 {
		goto s
	}
	a6 = d
t:
	if aF&1 != 0 {
		goto u
	}
	a7 = d
v:
	return a7
b:
	d = -72
	goto a
h:
	d = -70
	goto a
q:
	C = 0
	ay = h + t
	az = l0 + 16
	b = l0 + i(k[86])
	D = l2
	aA = l3
	aB = l4
	aC = ae
	aD = af
	e = l1
	aE = base.B2i32(ae == C)
	aF = C
w:
	o = aA
	l = aB
x:
	if (aE^-1|base.B2i32(u(l) < 4))&1 != 0 {
		goto i
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bp&-16 != 407710288 {
		goto i
	}
	if u(l) < 8 {
		goto g
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if u(aG) <= 4294967287 {
		goto y
	}
	return -14
o:
	af = 1
	goto p
z:
	au = T
	av = a4
	goto f
i:
	if l7 == 0 {
		goto A
	}
	if l7 == 0 {
		goto B
	}
	bq = *I(p.Add(a, v(u(l0))+v(k[87])))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30116, 4))) = base.B2i32(bq != br+bs)
B:
	A = 0
	*J(p.Add(a, v(u(l0))+v(k[88]))) = A
	*J(p.Add(a, v(u(l0))+v(k[89]))) = A
	*I(p.Add(a, v(u(l0))+v(k[90]))) = 201326604
	bt = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30112, 4))) = bt
	*J(p.Add(a, v(u(l0))+v(k[91]))) = A
	aI = 1
	*I(p.Add(a, v(u(l0))+v(k[92]))) = aI
	*J(p.Add(a, v(u(l0))+v(k[93]))) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[94]))), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[95]))), 0, 8))) = A
	bP = *J(p.Add(a, base.MemoryEA(m, 0, 14731172, 8)))
	*J(p.Add(a, v(u(l0))+v(k[96]))) = bP
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 14731180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[97]))), 0, 4))) = bu
	*I(p.Add(a, u(l0))) = l0 + 16
	*I(p.Add(a, v(u(l0))+4)) = l0 + 6176
	*I(p.Add(a, v(u(l0))+8)) = l0 + 4120
	*I(p.Add(a, v(u(l0))+12)) = l0 + 10280
	bv = *I(p.Add(a, v(u(l0))+v(k[98])))
	if bv != 0 {
		goto C
	}
	aJ = 5
D:
	*I(p.Add(a, v(u(l0))+v(k[99]))) = aJ
	if l7 == 0 {
		goto E
	}
	Fn65987(m, l0, l7)
	a = m.M
E:
	bw = *I(p.Add(a, v(u(l0))+v(k[88])))
	x = bw
j:
	if D == 0 {
		goto k
	}
	if e == x {
		goto k
	}
	*I(p.Add(a, v(u(l0))+v(k[87]))) = x
	*I(p.Add(a, v(u(l0))+v(k[88]))) = e
	bD = *I(p.Add(a, v(u(l0))+v(k[100])))
	*I(p.Add(a, v(u(l0))+v(k[100]))) = e
	*I(p.Add(a, v(u(l0))+v(k[94]))) = e + (bD - x)
k:
	ai = *I(p.Add(a, v(u(l0))+v(k[98])))
	if ai != 0 {
		goto F
	}
	aQ = 9
G:
	if u(l) < u(aQ) {
		goto b
	}
	if ai != 0 {
		goto H
	}
	aR = 5
I:
	if ai != 0 {
		goto J
	}
	G = 5
K:
	if u(aR) < u(G) {
		q = -72
		goto L
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+G+-1)), 0, 1))))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(K&3<<2)), 14731184, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(K)>>4)&12)), 14731200, 4)))
	aS = K & 32
	q = bE + G + bF + base.B2i32(aS == 0) + base.B2i32(u(K) < 64)&i(u(aS)>>5)
L:
	if u(q) <= 4294967176 {
		goto M
	}
	d = q
	goto a
y:
	aH = aG + 8
	if u(l) < u(aH) {
		goto N
	}
	w = aH
O:
	if 4294967176 < u(w) {
		a5 = w
		goto r
	}
	ag = l - w
	if u(aD) <= u(ag) {
		o = o + w
		l = ag
		goto x
	}
	au = ag
	av = e
	goto f
N:
	w = -72
	goto O
A:
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[88]))), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[89]))), 0, 8))) = aw
	*I(p.Add(a, v(u(l0))+v(k[90]))) = 201326604
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30112, 4))) = aK
	*J(p.Add(a, v(u(l0))+v(k[91]))) = aw
	aL = 1
	*I(p.Add(a, v(u(l0))+v(k[92]))) = aL
	*J(p.Add(a, v(u(l0))+v(k[93]))) = 3
	*I(p.Add(a, u(l0))) = az
	*I(p.Add(a, v(u(l0))+4)) = l0 + 6176
	*I(p.Add(a, v(u(l0))+8)) = l0 + 4120
	*I(p.Add(a, v(u(l0))+12)) = l0 + 10280
	if aC != 0 {
		goto P
	}
	aM = 5
Q:
	*I(p.Add(a, v(u(l0))+v(k[99]))) = aM
	a8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[94]))), 0, 8))) = a8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[95]))), 0, 8))) = a8
	bx = 0
	bQ = *J(p.Add(a, base.MemoryEA(m, 0, 14731172, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[96]))), 0, 8))) = bQ
	by = *I(p.Add(a, base.MemoryEA(m, 0, 14731180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[97]))), 0, 4))) = by
	if base.B2i32(t != C)&base.B2i32(h != C) == bx {
		x = aK
		goto j
	}
	aN = 0
	if u(t) < 8 {
		E = h
		F = aN
		ah = aN
		goto e
	}
	aO = 0
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bz != -332356553 {
		E = h
		F = aO
		ah = aO
		goto e
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[101]))) = bA
	aP = Fn65980(m, az, h, t)
	a = m.M
	if u(aP) <= 4294967176 {
		goto R
	}
	return -30
C:
	aJ = aI
	goto D
P:
	aM = aL
	goto Q
e:
	*I(p.Add(a, v(u(l0))+v(k[87]))) = F
	*I(p.Add(a, v(u(l0))+v(k[100]))) = E
	*I(p.Add(a, v(u(l0))+v(k[88]))) = ay
	*I(p.Add(a, v(u(l0))+v(k[94]))) = E + (ah - F)
	x = ay
	goto j
R:
	*J(p.Add(a, v(u(l0))+v(k[91]))) = 4294967297
	bB = *I(p.Add(a, v(u(l0))+v(k[100])))
	bC = *I(p.Add(a, v(u(l0))+v(k[88])))
	E = h + aP
	F = bC
	ah = bB
	goto e
F:
	aQ = 5
	goto G
M:
	if u(l) < u(q+3) {
		goto b
	}
	aT = Fn65981(m, l0, o, q)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto S
	}
	if 4294967176 < u(aT) {
		d = aT
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30136, 4)))
	if aj == 0 {
		goto T
	}
	aU = *I(p.Add(a, v(u(l0))+v(k[102])))
	if u(aU) < u(aj) {
		goto U
	}
	aV = aj
V:
	*I(p.Add(a, v(u(l0))+v(k[102]))) = aV
T:
	L = e + D
	N = o + q
	ak = l - q
	c = e
W:
	if u(ak) < 3 {
		goto b
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 1))))
	al = i(*H(p.Add(a, u(N))))
	aW = bH<<16 | al
	aX = 3
	y = i(u(aW) >> (uint(aX) % 32))
	am = i(u(al)>>1) & aX
	switch am + -1 {
	case 0:
		f = am
		goto X
	default:
	case 2:
		d = -20
		goto a
	}
	f = y
X:
	aY = ak + -3
	if u(aY) < u(f) {
		goto b
	}
	r = N + 3
	if u(r) < u(L) {
		goto Y
	}
	aZ = L
Z:
	if u(c) <= u(r) {
		goto aa
	}
	an = L
ab:
	switch am {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	}
	if u(L-c) < u(f) {
		goto h
	}
	if c != 0 {
		goto ae
	}
	if f != 0 {
		goto l
	}
af:
	g = 0
c:
	bJ = *I(p.Add(a, v(u(l0))+v(k[103])))
	if bJ == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(b))) = bR + base.I64_extend_i32_u(g)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if 31 < u(z+g) {
		goto ag
	}
	if g == 0 {
		goto ah
	}
	base.MemoryCopy(m, l0+29968+z+40, c, g)
ah:
	bK = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = bK + g
d:
	R = aY - f
	S = r + f
	ar = c + g
	if al&1 == 0 {
		N = S
		ak = R
		c = ar
		goto W
	}
	bh = *J(p.Add(a, v(u(l0))+v(k[104])))
	if bh == -1 {
		goto ai
	}
	if bh != base.I64_extend_i32_s(ar-e) {
		d = -20
		goto a
	}
ai:
	bM = *I(p.Add(a, v(u(l0))+v(k[105])))
	if bM == 0 {
		a2 = S
		T = R
		goto aj
	}
	a1 = -22
	if u(R) < 4 {
		d = a1
		goto a
	}
	bN = *I(p.Add(a, v(u(l0))+v(k[106])))
	if bN != 0 {
		goto ak
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if v(ax) < 32 {
		goto al
	}
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	bj = *J(p.Add(a, v(u(b))+8))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	ab = -4417276706812531889
	ac = 31
	n = -7046029288634856825
	ad = -8796714831421723037
	bm = ((((base.I64_rotl(bi, j(7))+base.I64_rotl(bj, j(1))+base.I64_rotl(bk, j(12))+base.I64_rotl(bl, j(18))^base.I64_rotl(bj*ab, ac)*n)*n+ad^base.I64_rotl(bi*ab, ac)*n)*n+ad^base.I64_rotl(bk*ab, ac)*n)*n+ad^base.I64_rotl(bl*ab, ac)*n)*n + ad
am:
	b9 = Fn65813(m, bm+ax, l0+30008, base.I32_wrap_i64(ax))
	a = m.M
	if bO != base.I32_wrap_i64(b9) {
		d = a1
		goto a
	}
ak:
	a2 = S + 4
	T = R + -4
aj:
	U = ar - e
	if 4294967176 < u(U) {
		d = U
		goto a
	}
	a3 = 1
	a4 = e + U
	as = *I(p.Add(a, v(u(l0))+v(k[98])))
	if as != 0 {
		goto an
	}
	at = 5
ao:
	if u(at) <= u(T) {
		D = D - U
		aA = a2
		aB = T
		aC = as
		aD = at
		e = a4
		aE = base.B2i32(as == 0)
		aF = a3
		goto w
	}
	goto z
H:
	aR = 1
	goto I
J:
	G = 1
	goto K
S:
	return 0
U:
	aV = aU
	goto V
Y:
	aZ = r
	goto Z
aa:
	an = aZ
	goto ab
m:
	g = y
	goto c
ad:
	ao = Fn65991(m, l0, c, an-c, r, f, 0)
	a = m.M
	if 4294967176 < u(ao) {
		d = ao
		goto a
	}
	g = ao
	goto c
ap:
	if y == 0 {
		goto m
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	base.MemoryFill(m, c, bI, y)
	goto m
l:
	d = -74
	goto a
ac:
	if u(an-c) < u(y) {
		goto h
	}
	if c != 0 {
		goto ap
	}
	if u(aW) < 8 {
		goto af
	}
	goto l
ae:
	if f == 0 {
		g = f
		goto c
	}
	base.MemoryCopy(m, c, r, f)
	g = f
	goto c
ag:
	O = c + g
	if z == 0 {
		P = c
		goto aq
	}
	a0 = 32 - z
	if a0 == 0 {
		goto ar
	}
	base.MemoryCopy(m, l0+30008+z, c, a0)
ar:
	bL = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = 0
	bS = *J(p.Add(a, v(u(b))+40))
	V = -4417276706812531889
	bT = *J(p.Add(a, v(u(b))+8))
	W = 31
	X = -7046029288634856825
	*J(p.Add(a, v(u(b))+8)) = base.I64_rotl(bS*V+bT, W) * X
	bU = *J(p.Add(a, v(u(b))+48))
	bV = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = base.I64_rotl(bU*V+bV, W) * X
	bW = *J(p.Add(a, v(u(b))+56))
	bX = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+24)) = base.I64_rotl(bW*V+bX, W) * X
	bY = *J(p.Add(a, v(u(b))+64))
	bZ = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+32)) = base.I64_rotl(bY*V+bZ, W) * X
	P = c - bL + 32
aq:
	if u(O) < u(P+32) {
		Q = P
		goto as
	}
	b0 = *J(p.Add(a, v(u(b))+32))
	b1 = *J(p.Add(a, v(u(b))+24))
	b2 = *J(p.Add(a, v(u(b))+16))
	b3 = *J(p.Add(a, v(u(b))+8))
	s = P
	a9 = b0
	ba = b1
	bb = b2
	bc = b3
at:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	Y = -4417276706812531889
	Z = 31
	aa = -7046029288634856825
	bd = base.I64_rotl(b4*Y+bc, Z) * aa
	*J(p.Add(a, v(u(b))+8)) = bd
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8)))
	be = base.I64_rotl(b5*Y+bb, Z) * aa
	*J(p.Add(a, v(u(b))+16)) = be
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8)))
	bf = base.I64_rotl(b6*Y+ba, Z) * aa
	*J(p.Add(a, v(u(b))+24)) = bf
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 8)))
	bg = base.I64_rotl(b7*Y+a9, Z) * aa
	*J(p.Add(a, v(u(b))+32)) = bg
	ap = s + 32
	if u(ap) <= u(O+-32) {
		s = ap
		a9 = bg
		ba = bf
		bb = be
		bc = bd
		goto at
	}
	Q = ap
as:
	if u(O) <= u(Q) {
		goto d
	}
	aq = O - Q
	if aq == 0 {
		goto au
	}
	base.MemoryCopy(m, l0+30008, Q, aq)
au:
	*I(p.Add(a, v(u(b))+72)) = aq
	goto d
al:
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	bm = b8 + 2870177450012600261
	goto am
an:
	at = a3
	goto ao
s:
	a6 = -72
	goto t
u:
	a7 = a6
	goto v
}
