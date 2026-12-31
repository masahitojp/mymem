package p107

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p106"
	"sync/atomic"
	p "unsafe"
)

func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aN, aO, c, aP, G, aQ, aR, ad, aS, H, aT, aU, ae, aV, aW, x i
	var aX, aY, aZ, a0, af, a1, a2, a3, ag, K, L, d, y, a4, ah, a5 i
	var ai, aj, ak, a6, a7, a8, a9, ba, N, bb, bc, bd, be, O, bf, bg i
	var al, bh, bi, bj, bk, P, bl, bm, bn, bo, Q, bp, am, bq, br, an i
	var ao, bs, bt, ap, bu, E, aq, bv, ar, n, z, o, A, q, C, bw i
	var bx, R, as, at, r, by, bz, bA, bB, bC, bD, au, T, av, U, V i
	var bE, bF, W, bG, X, aw, ax, Y, Z, s, ay, f, az, aA, bH, aB i
	var aa, bI, aC, D, bJ, bK, h, e, l, bL, bM, aD, bN, bO, bP, aE i
	var bQ, bR, bS, bT, aF, bU, bV, bW, aG, bX, bY, bZ, aH, b0, b1, b2 i
	var aI, b3, b4, b5, aJ, b6, ab, ac, b7, b8, b9, aK, ca, F, cb, cc i
	var cd, ce, cf, cg, aL, ch, ci, cj, ck, cl, cm, cn, co, cp, g, k i
	var cq, t, cr, cs, ct, w i
	var aM j
	_ = a5
	aN = 0
	aO = m.G0
	c = aO - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 25, 1))) = b(aN)
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aM
	*J(p.Add(a, u(c))) = aM
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aP == 5 {
		goto y
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = G
	if G != -4 {
		K = l4
		L = G
		goto g
	}
	if l4 < 0 {
		H = l4
		goto m
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 530909, 753, 368055)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 13, 127, ad, ad)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	w = 0
d:
	m.G0 = c + 48
	return w
e:
	cr = i(*B(p.Add(a, v(u(c))+25)))
	if cr == 0 {
		w = t
		goto d
	}
	cs = *I(p.Add(a, v(u(c))+4))
	Fn3734(m, cs, 530909, 852)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	w = t
	goto d
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = s
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if az == 0 {
		goto z
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	if aA != 0 {
		goto A
	}
z:
	bH = *I(p.Add(a, v(u(l3))+4))
	if bH == -4 {
		goto B
	}
	h = 0
	e = 0
	l = l0
C:
	switch d + -1 {
	case 0:
		goto D
	case 1, 9:
		goto E
	case 2:
		goto F
	case 3, 6, 7, 8:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	default:
	}
	switch d + -28 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
G:
	if d != 24 {
		goto o
	}
	if 14 < f {
		goto o
	}
	Fn2571(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn2573(m, 530909, 962, 328298)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aI = 0
	Fn2574(m, 13, 232, aI, aI)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = h
	k = e
b:
	Fn1174(m, k)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if g == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
p:
	t = 0
	goto e
i:
	s = Y
	ay = 1
	f = Z
	goto n
j:
	E = *I(p.Add(a, u(l1)))
	aq = i(*B(p.Add(a, v(u(c))+26)))
	if aq == 0 {
		goto L
	}
	bv = *I(p.Add(a, v(u(c))+28))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))) = b(aq)
	ar = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+36)) = ar
	z = bv
	A = 1
	C = ar
	n = z
	o = A
	q = C
q:
	if n < 1 {
		goto M
	}
	if n == 1 {
		goto k
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bw != 0 {
		goto k
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if bx != 0 {
		goto k
	}
	R = q + 2
	*I(p.Add(a, v(u(c))+36)) = R
	as = o + -1
	if as == 0 {
		X = R
		goto r
	}
	z = n + -2
	A = as
	C = R
	n = z
	o = A
	q = C
	goto q
s:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = a4
	ah = 0
	a5 = base.B2i32(y == -1)
	if y == -1 {
		goto N
	}
	ai = y
O:
	if y == -1 {
		goto P
	}
	aj = l5
Q:
	ak = Fn1119(m, c+28, ah, ah, c+26, c+27, c+20, l2, ai, aj, l6, l7)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	switch ak + 1 {
	case 0:
		w = ak
		goto d
	case 1:
		goto R
	default:
	}
	if u(d+-16) < 2 {
		goto S
	}
	if d != -3 {
		goto T
	}
	if l7 == 0 {
		goto j
	}
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(a7)
	goto j
g:
	d = L
	y = K
	goto s
m:
	if l6 == 0 {
		goto U
	}
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 530909, 757, 368055)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ae = 0
	Fn2574(m, 13, 126, ae, ae)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto h
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l4
	if l4 != -4 {
		d = l4
		y = -1
		goto s
	}
	H = -1
	goto m
a:
	return 0
U:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = aW
	x = 0
	aX = Fn1119(m, x, c+32, c+44, x, x, c+20, l2, -1, x, x, l7)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto V
	}
	Fn2571(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn2573(m, 530909, 764, 368055)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = 0
	Fn2574(m, 13, 524554, af, af)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto h
V:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if a2 == 0 {
		a3 = *I(p.Add(a, v(u(c))+32))
		K = H
		L = a3
		goto g
	}
	ag = -3
	*I(p.Add(a, v(u(c))+32)) = ag
	K = H
	L = ag
	goto g
R:
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 530909, 779, 368055)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ap = 0
	Fn2574(m, 13, 524554, ap, ap)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
N:
	ai = d
	goto O
P:
	aj = 0
	goto Q
T:
	bc = i(*B(p.Add(a, v(u(c))+27)))
	if bc == 0 {
		goto W
	}
	if 10 < u(d) {
		goto t
	}
	if i(1)<<(uint(d)%32)&1126 == 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 530909, 814, 368055)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 13, 195, O, O)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = O
	goto d
S:
	a8 = i(*B(p.Add(a, v(u(c))+27)))
	if a8 != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn2573(m, 530909, 796, 368055)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 13, 156, N, N)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = N
	goto d
W:
	an = *I(p.Add(a, v(u(c))+20))
	ao = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+20)) = an + ao
	Y = an
	Z = ao
	goto i
t:
	bg = 1
	*B(p.Add(a, v(u(c))+25)) = b(bg)
	al = 0
	bh = *I(p.Add(a, v(u(c))+28))
	bi = i(*S(p.Add(a, v(u(c))+26)))
	bj = Fn1121(m, c, c+20, bh, bi, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		t = al
		goto e
	}
	P = *I(p.Add(a, u(c)))
	bl = Fn1493(m, c, P+1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto X
	}
	Fn2571(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2573(m, 530909, 832, 368055)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 13, 524295, Q, Q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	t = Q
	goto e
X:
	am = 0
	bq = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(bq+P)), 0, 1))) = b(am)
	br = *I(p.Add(a, v(u(c))+4))
	s = br
	ay = am
	f = P
	goto n
L:
	aw = *I(p.Add(a, v(u(c))+20))
	ax = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+20)) = aw + ax
	Y = E
	Z = ax + (aw - E)
	goto i
r:
	*I(p.Add(a, v(u(c))+20)) = X
	Y = E
	Z = X - E
	goto i
l:
	Fn2571(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2573(m, 530909, U, 446893)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 13, V, W, W)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	t = W
	goto e
M:
	if o == 0 {
		X = q
		goto r
	}
	U = 1060
	V = 137
	goto l
k:
	at = 524554
	r = 0
	by = Fn1119(m, c+44, r, r, c+43, r, c+36, n, -1, r, r, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		U = 1045
		V = at
		goto l
	}
	bA = i(*B(p.Add(a, v(u(c))+43)))
	if bA == 0 {
		goto Y
	}
	if o != -1 {
		goto Z
	}
	U = 1050
	V = at
	goto l
u:
	z = n + q - T
	A = av
	C = T
	n = z
	o = A
	q = C
	goto q
Y:
	bC = *I(p.Add(a, v(u(c))+36))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	au = bC + bD
	*I(p.Add(a, v(u(c))+36)) = au
	T = au
	av = o
	goto u
Z:
	bB = *I(p.Add(a, v(u(c))+36))
	T = bB
	av = o + 1
	goto u
c:
	cp = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, u(l1))) = cp
	t = 1
	goto e
A:
	cn = m.T0[aA].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, s, f, d, c+25, l3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto p
	}
	goto c
B:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aB != 0 {
		D = aB
		goto v
	}
	aa = Fn1173(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aa != 0 {
		goto aa
	}
	aC = 0
	g = aC
	k = aC
	goto b
v:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if d == bJ {
		goto ab
	}
	Fn1095(m, D, d, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
ab:
	h = l0
	e = D
	l = D + 4
	goto C
aa:
	*I(p.Add(a, u(l0))) = aa
	D = aa
	goto v
I:
	cl = Fn1108(m, l, c+44, f)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		g = h
		k = e
		goto b
	}
	goto c
F:
	cj = Fn1101(m, l, c+44, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto c
	}
	g = h
	k = e
	goto b
w:
	if d != 5 {
		goto c
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	goto c
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 1
	goto w
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ab != 0 {
		goto ad
	}
	ac = Fn1072(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ac != 0 {
		goto ae
	}
	Fn2571(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn2573(m, 530909, 973, 328298)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aK = 0
	Fn2574(m, 13, 524301, aK, aK)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	g = h
	k = e
	goto b
J:
	if f&3 == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn2573(m, 530909, 958, 328298)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aH = 0
	Fn2574(m, 13, 215, aH, aH)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = h
	k = e
	goto b
K:
	if f&1 == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 530909, 954, 328298)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aG = 0
	Fn2574(m, 13, 214, aG, aG)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	g = h
	k = e
	goto b
E:
	bS = Fn1015(m, l, c+44, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		g = h
		k = e
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	*I(p.Add(a, v(u(aF))+4)) = bU&256 | d
	goto w
D:
	if f == 1 {
		goto af
	}
	Fn2571(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn2573(m, 530909, 908, 328298)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aE = 0
	Fn2574(m, 13, 106, aE, aE)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	g = h
	k = e
	goto b
H:
	if f == 0 {
		goto ac
	}
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 530909, 900, 328298)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aD = 0
	Fn2574(m, 13, 144, aD, aD)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	g = h
	k = e
	goto b
af:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bR
	goto c
o:
	if d != 23 {
		goto f
	}
	if 12 < f {
		goto f
	}
	Fn2571(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn2573(m, 530909, 966, 328298)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aJ = 0
	Fn2574(m, 13, 233, aJ, aJ)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = h
	k = e
	goto b
x:
	if ay != 0 {
		goto ag
	}
	Fn1074(m, F, s, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 0
	*B(p.Add(a, v(u(c))+25)) = b(cc)
	goto c
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = d
	F = ab
	goto x
ae:
	*I(p.Add(a, u(l))) = ac
	F = ac
	goto x
ag:
	cd = Fn1068(m, F, s, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn2573(m, 530909, 987, 328298)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aL = 0
	Fn2574(m, 13, 524301, aL, aL)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn1071(m, F)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, u(l))) = 0
	g = h
	k = e
	goto b
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ai, b, aj, t, ak, al, am, w, an, x, c, ao, ap, aq, ar, as i
	var at, au, av, n, aw, ax, ay, y, az, aA, aB, aC, o, aD, aE, aF i
	var z, A, aG, aH, aI, aJ, f, aK, aL, aM, g, aN, q, aO, C, aP i
	var aQ, D, aR, E, aS, aT, aU, aV, aW, aX, aY, aZ, F, a0, G, H i
	var a1, K, L, a2, N, a3, a4, O, P, Q, a5, R, a6, a7, a8, d i
	var a9, ba, T, V, W, bb, X, Y, bc, Z, bd, r, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, aa, bo, ab, bp, bq, br, bs, ac, bt, ad i
	var bu, bv, bw, bx, by, bz, bA, h, bB, bC, bD, l, bE, s, bF, ae i
	var bG, bH, e, bI, bJ, af, ag, bK, bL, bM, bN, bO, bP, ah i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	var b6, b7, b8, b9 j
	_, _, _, _, _, _, _, _, _, _ = aj, aq, as, aN, aS, aW, be, bj, bp, bE
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l1
	aj = Fn8422(m, b+48, l3+28)
	a = m.M
	t = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 17640408
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if ak == -1 {
		goto m
	}
	*I(p.Add(a, u(b))) = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = b
	Fn7918(m, 17640408, b+60, 3642)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
m:
	am = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	w = am + -1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = *I(p.Add(a, v(u(t))+8))
	if u((an-x)>>2) <= u(w) {
		goto n
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+w<<2)), 0, 4)))
	if c != 0 {
		goto o
	}
n:
	Fn8163(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	as = Fn8423(m, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	switch l6 + -37 {
	case 0:
		goto p
	default:
	case 28, 60:
		goto q
	case 29, 61, 67:
		goto r
	case 31:
		goto s
	case 33:
		goto t
	case 35:
		goto u
	case 36:
		goto v
	case 40:
		goto w
	case 45:
		goto x
	case 46:
		goto y
	case 47:
		goto z
	case 51:
		goto A
	case 52:
		goto B
	case 62:
		goto C
	case 63, 64:
		goto D
	case 69:
		goto E
	case 72:
		goto F
	case 73, 79:
		goto G
	case 75:
		goto H
	case 77:
		goto I
	case 82:
		goto J
	case 83:
		goto K
	case 84:
		goto L
	}
	bO = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = bO | 4
a:
	bP = *I(p.Add(a, v(u(b))+52))
	ah = bP
M:
	m.G0 = b + 64
	return ah
c:
	ap = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn8423(m, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
b:
	return 0
p:
	Fn8314(m, l0, b+52, l2, l4, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto a
B:
	bK = Fn8311(m, b+52, l2, l4, c, 4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = i(*B(p.Add(a, u(l4))))
	if bM&4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = bK + -1900
	goto a
L:
	e = Fn8311(m, b+52, l2, l4, c, 4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	bJ = i(*B(p.Add(a, u(l4))))
	if bJ&4 != 0 {
		goto a
	}
	if u(e) < 100 {
		goto N
	}
	af = e
O:
	if e < 69 {
		goto P
	}
	ag = af
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = ag + -1900
	goto a
A:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 24, 4)))
	h = m.T0[bA].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = *I(p.Add(a, v(u(b))+52))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	bE = base.B2i32(l < 0)
	if l < 0 {
		goto R
	}
	s = h
S:
	bF = *I(p.Add(a, v(u(h))+4))
	if l < 0 {
		goto T
	}
	ae = l
U:
	bG = Fn8304(m, l0, bC, l2, l3, l4, l5, s, s+ae<<2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = bG
	goto a
K:
	bu = *I(p.Add(a, v(u(b))+52))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 20, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, bu, l2, l3, l4, l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	ah = bx
	goto M
J:
	ac = Fn8311(m, b+52, l2, l4, c, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l4)))
	if 6 < ac {
		goto d
	}
	if ad&4 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = ac
	goto a
z:
	bp = 0
	b6 = *J(p.Add(a, base.MemoryEA(m, 0, 9688248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = b6
	b7 = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = b7
	b8 = *J(p.Add(a, k[1]))
	*J(p.Add(a, v(u(b))+8)) = b8
	b9 = *J(p.Add(a, k[2]))
	*J(p.Add(a, u(b))) = b9
	bq = *I(p.Add(a, v(u(b))+52))
	br = Fn8304(m, l0, bq, l2, l3, l4, l5, b, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = br
	goto a
y:
	aa = Fn8311(m, b+52, l2, l4, c, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	ab = *I(p.Add(a, u(l4)))
	if 60 < aa {
		goto e
	}
	if ab&4 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aa
	goto a
x:
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 9688208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = bk
	b4 = *J(p.Add(a, k[3]))
	*J(p.Add(a, v(u(b))+8)) = b4
	b5 = *J(p.Add(a, k[4]))
	*J(p.Add(a, u(b))) = b5
	bl = *I(p.Add(a, v(u(b))+52))
	bm = Fn8304(m, l0, bl, l2, l3, l4, l5, b, b+20)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = bm
	goto a
I:
	be = 0
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 9688184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = bf
	bZ = *J(p.Add(a, k[5]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = bZ
	b0 = *J(p.Add(a, k[6]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = b0
	b1 = *J(p.Add(a, k[7]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = b1
	b2 = *J(p.Add(a, k[8]))
	*J(p.Add(a, v(u(b))+8)) = b2
	b3 = *J(p.Add(a, k[9]))
	*J(p.Add(a, u(b))) = b3
	bg = *I(p.Add(a, v(u(b))+52))
	bh = Fn8304(m, l0, bg, l2, l3, l4, l5, b, b+44)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = bh
	goto a
H:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	d = m.T0[a8].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if T < 0 {
		goto V
	}
	V = T
W:
	W = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if X < W {
		goto X
	}
	Y = X
Y:
	if V != W-Y {
		goto Z
	}
	bc = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = bc | 4
	goto a
G:
	Fn8313(m, l0, b+52, l2, l4, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
w:
	Q = Fn8311(m, b+52, l2, l4, c, 2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	R = *I(p.Add(a, u(l4)))
	if 59 < Q {
		goto f
	}
	if R&4 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = Q
	goto a
F:
	a3 = Fn8311(m, b+52, l2, l4, c, 2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	O = *I(p.Add(a, u(l4)))
	P = a3 + -1
	if 11 < u(P) {
		goto g
	}
	if O&4 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = P
	goto a
E:
	L = Fn8311(m, b+52, l2, l4, c, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	N = *I(p.Add(a, u(l4)))
	if 365 < L {
		goto h
	}
	if N&4 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4))) = L
	goto a
v:
	H = Fn8311(m, b+52, l2, l4, c, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	K = *I(p.Add(a, u(l4)))
	if 11 < u(H+-1) {
		goto i
	}
	if K&4 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = H
	goto a
u:
	F = Fn8311(m, b+52, l2, l4, c, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	G = *I(p.Add(a, u(l4)))
	if 23 < F {
		goto j
	}
	if G&4 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = F
	goto a
t:
	aW = 0
	bV = *J(p.Add(a, base.MemoryEA(m, 0, 9688136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = bV
	bW = *J(p.Add(a, k[10]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = bW
	bX = *J(p.Add(a, k[11]))
	*J(p.Add(a, v(u(b))+8)) = bX
	bY = *J(p.Add(a, k[12]))
	*J(p.Add(a, u(b))) = bY
	aX = *I(p.Add(a, v(u(b))+52))
	aY = Fn8304(m, l0, aX, l2, l3, l4, l5, b, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = aY
	goto a
s:
	aS = 0
	bR = *J(p.Add(a, base.MemoryEA(m, 0, 9688104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = bR
	bS = *J(p.Add(a, k[13]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = bS
	bT = *J(p.Add(a, k[14]))
	*J(p.Add(a, v(u(b))+8)) = bT
	bU = *J(p.Add(a, k[15]))
	*J(p.Add(a, u(b))) = bU
	aT = *I(p.Add(a, v(u(b))+52))
	aU = Fn8304(m, l0, aT, l2, l3, l4, l5, b, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = aU
	goto a
D:
	D = Fn8311(m, b+52, l2, l4, c, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	E = *I(p.Add(a, u(l4)))
	if 30 < u(D+-1) {
		goto k
	}
	if E&4 != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4))) = D
	goto a
C:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	f = m.T0[aJ].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(b))+52))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aN = base.B2i32(g < 0)
	if g < 0 {
		goto aa
	}
	q = f
ab:
	aO = *I(p.Add(a, v(u(f))+4))
	if g < 0 {
		goto ac
	}
	C = g
ad:
	aP = Fn8304(m, l0, aL, l2, l3, l4, l5, q, q+C<<2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = aP
	goto a
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	o = m.T0[aC].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn8233(m, b+52, l2, o, o+288, c, l4, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	z = aE - o
	if 287 < z {
		goto a
	}
	A = 12
	aG = base.I32_div_s(z, A)
	aH = base.I32_rem_s(aG, A)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = aH
	goto a
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	n = m.T0[av].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn8233(m, b+52, l2, n, n+168, c, l4, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	y = ax - n
	if 167 < y {
		goto a
	}
	az = base.I32_div_s(y, i(12))
	aA = base.I32_rem_s(az, i(7))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = aA
	goto a
aa:
	q = aM
	goto ab
ac:
	C = aO
	goto ad
k:
	*I(p.Add(a, u(l4))) = E | 4
	goto a
j:
	*I(p.Add(a, u(l4))) = G | 4
	goto a
i:
	*I(p.Add(a, u(l4))) = K | 4
	goto a
h:
	*I(p.Add(a, u(l4))) = N | 4
	goto a
g:
	*I(p.Add(a, u(l4))) = O | 4
	goto a
f:
	*I(p.Add(a, u(l4))) = R | 4
	goto a
Z:
	Z = Fn8233(m, b+52, l2, d, d+24, c, l4, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if Z != d {
		goto l
	}
	if r != 12 {
		goto l
	}
	*I(p.Add(a, v(u(l5))+8)) = 0
	goto a
V:
	V = ba
	goto W
X:
	Y = bb
	goto Y
l:
	if Z-d != 12 {
		goto a
	}
	if 11 < r {
		goto a
	}
	*I(p.Add(a, v(u(l5))+8)) = r + 12
	goto a
e:
	*I(p.Add(a, u(l4))) = ab | 4
	goto a
d:
	*I(p.Add(a, u(l4))) = ad | 4
	goto a
R:
	s = bD
	goto S
T:
	ae = bF
	goto U
N:
	af = e + 1900
	goto O
P:
	ag = e + 2000
	goto Q
}
func Fn9440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dE, b, aF, dF, dG, dH, dI, aG, ap, aH, dJ, dK, dL, dM, bq, Q i
	var aI, dN, dO, dP, dQ, br, aJ, dR, dS, dT, dU, aK, aL, dV, dW, dX i
	var dY, aM, bs, bt, bu, bv, aN, aO, aP, w, k, L, aq, A, bw, bx i
	var by, D, bz, dZ, R, bA, bB, bC, S, T, aQ, aR, aS, aT, aU, d0 i
	var d1, d2, d3, aV, d4, d5, d6, bD, d7, U, bE, bF, bG, bH, N, d8 i
	var d9, ea, eb, ec, bI, ed, V, bJ, ee, bK, ef, W, bL, bM, bN, bO i
	var aW, bP, bQ, bR, ar, X, eg, bS, bT, aX, bU, bV, bW, as, bX, eh i
	var Y, bY, bZ, b0, b1, l, b2, b3, b4, b5, Z, ei, aa, b6, b7, ej i
	var ab, b8, b9, ca, cb, cc, cd, ce, cf, cg, ac, aY, aZ, ek, ad, ch i
	var ci, el, cj, ae, ck, cl, cm, cn, af, em, co, n, en, c, cp, cq i
	var cr, cs, ag, eo, ct, ep, ah, cu, cv, cw i
	var cx, cy, a0, at, au, x, q, r, y, e, cz, cA, eq, cB, er, cC j
	var cD, es, et, cE, cF, eu, ev, ew, ex, ey, ez, eA, eB, ai, aj, ak j
	var al, a1, a2, a3, a4, a5, a6, eC, a7, E, a8, a9, eD, eE, av, aw j
	var ax, eF, eG, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, eH, cQ, cR j
	var eI, ba, bb, F, bc, bd, eJ, eK, ay, az, aA, eL, eM, cS, aB, cT j
	var cU, eN, cV, eO, cW, cX, eP, eQ, cY, cZ, eR, eS, eT, eU, s, h j
	var c0, G, H, be, c1, eV, c2, eW, c3, c4, c5, c6, C, t, bf, c7 j
	var c8, c9, eX, da, eY, db, dc, dd, eZ, e0, bg, K, bh, bi, e1, e2 j
	var aC, aD, aE, de, df, e3, dg, e4, dh, di, e5, dj, e6, e7, bj, bk j
	var bl, bm, f, bn, dk, dl, e8, e9, dm, dn, fa, fb, fc, fd, do, dp j
	var fe, ff, fg, fh, fi, fj, fk, fl, z, o, g, bo, dq, dr, ds, fm j
	var fn, dt, du, fo, fp, am, an, fq, fr, fs, ft, dv, dw, fu, dx, fv j
	var dy, dz, fw, fx, dA, dB, fy, fz, fA, fB, O, P j
	var bp, dC, dD, ao d
	dE = m.G0
	b = dE - 416
	m.G0 = b
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if aF == dF {
		goto A
	}
	*I(p.Add(a, v(u(l1))+4)) = aF + 1
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	aG = dG
B:
	ap = 0
	switch aG + -46 {
	case 0:
		br = ap
		goto m
	default:
		aN = aG
		aO = ap
		aP = ap
		a0 = 0
	case 2:
		goto C
	}
n:
	at = 0
	w = aN
	k = ap
	L = aO
	aq = aP
	au = a0
	x = 4611404543450677248
	q = at
	r = at
	y = at
	A = 0
	e = at
o:
	bw = w + -48
	if u(bw) < 10 {
		by = w
		goto p
	}
	bx = w | 32
	if w == 46 {
		goto D
	}
	if 5 < u(bx+-97) {
		goto q
	}
D:
	if w != 46 {
		by = bx
		goto p
	}
	if L != 0 {
		goto q
	}
	aQ = k
	aR = 1
	aS = aq
	a1 = e
	a2 = x
	a3 = q
	a4 = r
	a5 = y
	aT = A
	a6 = e
E:
	aU = *I(p.Add(a, v(u(l1))+4))
	d0 = *I(p.Add(a, v(u(l1))+100))
	if aU == d0 {
		goto F
	}
	*I(p.Add(a, v(u(l1))+4)) = aU + 1
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	w = d1
	k = aQ
	L = aR
	aq = aS
	au = a1
	x = a2
	q = a3
	r = a4
	y = a5
	A = aT
	e = a6
	goto o
A:
	dH = Fn9435(m, l1)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		aG = dH
		goto B
	}
a:
	return
r:
	aN = bt
	aO = bu
	aP = bv
	a0 = 0
	goto n
m:
	aJ = *I(p.Add(a, v(u(l1))+4))
	dR = *I(p.Add(a, v(u(l1))+100))
	if aJ == dR {
		goto G
	}
	*I(p.Add(a, v(u(l1))+4)) = aJ + 1
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	aK = dS
H:
	if aK == 48 {
		goto I
	}
	bt = aK
	bu = 1
	bv = br
	goto r
C:
	aH = *I(p.Add(a, v(u(l1))+4))
	dJ = *I(p.Add(a, v(u(l1))+100))
	if aH == dJ {
		goto J
	}
	*I(p.Add(a, v(u(l1))+4)) = aH + 1
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	bq = dK
K:
	Q = bq
s:
	if Q == 48 {
		goto L
	}
	if Q != 46 {
		goto M
	}
	br = 1
	goto m
J:
	dL = Fn9435(m, l1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bq = dL
	goto K
M:
	bt = Q
	bu = 0
	bv = 1
	goto r
L:
	aI = *I(p.Add(a, v(u(l1))+4))
	dN = *I(p.Add(a, v(u(l1))+100))
	if aI != dN {
		*I(p.Add(a, v(u(l1))+4)) = aI + 1
		dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
		Q = dO
		goto s
	}
	dP = Fn9435(m, l1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Q = dP
	goto s
G:
	dT = Fn9435(m, l1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aK = dT
	goto H
I:
	cx = 0
N:
	aL = *I(p.Add(a, v(u(l1))+4))
	dV = *I(p.Add(a, v(u(l1))+100))
	if aL == dV {
		goto O
	}
	*I(p.Add(a, v(u(l1))+4)) = aL + 1
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	aM = dW
P:
	cy = cx + -1
	if aM == 48 {
		cx = cy
		goto N
	}
	bs = 1
	aN = aM
	aO = bs
	aP = bs
	a0 = cy
	goto n
O:
	dX = Fn9435(m, l1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	aM = dX
	goto P
q:
	if aq != 0 {
		goto Q
	}
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	if eC < 0 {
		goto R
	}
	aV = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aV + -1
	if l5 == 0 {
		goto t
	}
	*I(p.Add(a, v(u(l1))+4)) = aV + -2
	if L == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = aV + -3
i:
	bD = b + 96
	d7 = m.G0
	U = d7 - 16
	m.G0 = U
	a7 = base.I64_reinterpret_f64(base.F64_copysign(d(0), base.F64_convert_i32_s(l4)))
	E = a7 & 4503599627370495
	a8 = j(v(a7)>>52) & 2047
	if a8 == 0 {
		goto S
	}
	if a8 == 2047 {
		goto T
	}
	av = E << 60
	aw = a8 + 15360
	ax = j(v(E) >> 4)
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(bD)), 8, 8))) = aw<<48 | a7&j(-9223372036854775807-1) | ax
	m.G0 = U + 16
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	eG = *J(p.Add(a, v(u(b))+96))
	O = eG
	P = eF
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = P
	m.G0 = b + 416
	return
p:
	if 57 < w {
		goto U
	}
	D = bw
V:
	if 7 < e {
		goto W
	}
	S = D + k<<4
	ai = x
	aj = q
	ak = r
	al = y
	T = A
c:
	aQ = S
	aR = L
	aS = 1
	a1 = au
	a2 = ai
	a3 = aj
	a4 = ak
	a5 = al
	aT = T
	a6 = e + 1
	goto E
U:
	D = by + -87
	goto V
W:
	if 28 < v(e) {
		goto X
	}
	bz = b + 48
	dZ = m.G0
	R = dZ - 16
	m.G0 = R
	if D != 0 {
		goto Y
	}
	cz = 0
	cC = cz
	cD = cz
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = cC
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 8))) = cD
	m.G0 = R + 16
	Fn9602(m, b+32, y, x, 0, 4610278643543834624)
	a = m.M
	es = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	et = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	cE = *J(p.Add(a, v(u(b))+32))
	cF = *J(p.Add(a, v(u(b))+40))
	Fn9602(m, b+16, es, et, cE, cF)
	a = m.M
	eu = *J(p.Add(a, v(u(b))+16))
	ev = *J(p.Add(a, v(u(b))+24))
	Fn9591(m, b, eu, ev, q, r)
	a = m.M
	ew = *J(p.Add(a, v(u(b))+8))
	ex = *J(p.Add(a, u(b)))
	S = k
	ai = cF
	aj = ex
	ak = ew
	al = cE
	T = A
	goto c
X:
	if D == 0 {
		S = k
		ai = x
		aj = q
		ak = r
		al = y
		T = A
		goto c
	}
	if A != 0 {
		S = k
		ai = x
		aj = q
		ak = r
		al = y
		T = A
		goto c
	}
	Fn9602(m, b+80, y, x, 0, 4611123068473966592)
	a = m.M
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	Fn9591(m, b+64, ey, ez, q, r)
	a = m.M
	eA = *J(p.Add(a, v(u(b))+72))
	eB = *J(p.Add(a, v(u(b))+64))
	S = k
	ai = x
	aj = eB
	ak = eA
	al = y
	T = 1
	goto c
Y:
	bA = D >> 31
	bB = D ^ bA - bA
	cA = 0
	bC = base.I32_clz(bB)
	Fn9606(m, R, base.I64_extend_i32_u(bB), cA, bC+81)
	a = m.M
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	if D < 0 {
		goto aa
	}
	cB = cA
ab:
	er = *J(p.Add(a, u(R)))
	cC = er
	cD = eq ^ 281474976710656 + base.I64_extend_i32_u(16414-bC)<<48 | cB
	goto Z
aa:
	cB = j(-9223372036854775807 - 1)
	goto ab
F:
	d2 = Fn9435(m, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	w = d2
	k = aQ
	L = aR
	aq = aS
	au = a1
	x = a2
	q = a3
	r = a4
	y = a5
	A = aT
	e = a6
	goto o
Q:
	if 7 < e {
		N = k
		goto u
	}
	cG = 0
	cH = (cG - e) & 7
	if base.B2i32(cH == cG) == 0 {
		goto ac
	}
	bH = k
	cM = e
ad:
	if v(e+-1) < 7 {
		N = bH
		goto u
	}
	cN = cM + -8
ae:
	cO = cN + 8
	if cO != 0 {
		cN = cO
		goto ae
	}
	N = 0
u:
	if w&-33 != 80 {
		goto af
	}
	cP = Fn9441(m, l1, l5)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if cP != j(-9223372036854775807-1) {
		ba = cP
		goto v
	}
	if l5 == 0 {
		goto ag
	}
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	if -1 < eH {
		goto w
	}
ah:
	ba = 0
v:
	if N != 0 {
		goto ai
	}
	bI = b + 112
	ed = m.G0
	V = ed - 16
	m.G0 = V
	bb = base.I64_reinterpret_f64(base.F64_copysign(d(0), base.F64_convert_i32_s(l4)))
	F = bb & 4503599627370495
	bc = j(v(bb)>>52) & 2047
	if bc == 0 {
		goto aj
	}
	if bc == 2047 {
		goto ak
	}
	ay = F << 60
	az = bc + 15360
	aA = j(v(F) >> 4)
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 8))) = az<<48 | bb&j(-9223372036854775807-1) | aA
	m.G0 = V + 16
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	eM = *J(p.Add(a, v(u(b))+112))
	O = eM
	P = eL
	goto b
t:
	*J(p.Add(a, v(u(l1))+104)) = 0
	d4 = *I(p.Add(a, v(u(l1))+40))
	d5 = *I(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = base.I64_extend_i32_s(d4 - d5)
	d6 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+100)) = d6
	goto i
R:
	if l5 != 0 {
		goto i
	}
	goto t
S:
	if base.B2i32(E == 0) == 0 {
		goto al
	}
	a9 = 0
	av = a9
	aw = a9
	ax = a9
	goto j
T:
	av = E << 60
	aw = 32767
	ax = j(v(E) >> 4)
	goto j
al:
	bE = base.I32_wrap_i64(base.I64_clz(E))
	Fn9606(m, U, E, 0, bE+49)
	a = m.M
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	eE = *J(p.Add(a, u(U)))
	av = eE
	aw = base.I64_extend_i32_u(15372 - bE)
	ax = eD ^ 281474976710656
	goto j
ac:
	bF = k
	cI = e
	cJ = cH
am:
	cK = cI + 1
	bG = bF << 4
	cL = cJ + -1
	if cL != 0 {
		bF = bG
		cI = cK
		cJ = cL
		goto am
	}
	bH = bG
	cM = cK
	goto ad
w:
	ec = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ec + -1
	goto ah
af:
	cR = 0
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	if eI < cR {
		ba = cR
		goto v
	}
	goto w
ag:
	cQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = cQ
	d9 = *I(p.Add(a, v(u(l1))+40))
	ea = *I(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = base.I64_extend_i32_s(d9 - ea)
	eb = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+100)) = eb
	O = cQ
	P = 0
	goto b
ai:
	if L != 0 {
		goto an
	}
	cS = e
ao:
	aB = cS<<2 + ba + -32
	if aB <= base.I64_extend_i32_u(0-l3) {
		goto ap
	}
	ee = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ee+28)), 0, 4))) = 68
	bK = b + 160
	ef = m.G0
	W = ef - 16
	m.G0 = W
	if l4 != 0 {
		goto aq
	}
	cT = 0
	cW = cT
	cX = cT
ar:
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = cW
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 8))) = cX
	m.G0 = W + 16
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	cY = -1
	cZ = 9223090561878065151
	Fn9602(m, b+144, eP, eQ, cY, cZ)
	a = m.M
	eR = *J(p.Add(a, v(u(b))+144))
	eS = *J(p.Add(a, v(u(b))+152))
	Fn9602(m, b+128, eR, eS, cY, cZ)
	a = m.M
	eT = *J(p.Add(a, v(u(b))+136))
	eU = *J(p.Add(a, v(u(b))+128))
	O = eU
	P = eT
	goto b
aj:
	if base.B2i32(F == 0) == 0 {
		goto as
	}
	bd = 0
	ay = bd
	az = bd
	aA = bd
	goto k
ak:
	ay = F << 60
	az = 32767
	aA = j(v(F) >> 4)
	goto k
as:
	bJ = base.I32_wrap_i64(base.I64_clz(F))
	Fn9606(m, V, F, 0, bJ+49)
	a = m.M
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	eK = *J(p.Add(a, u(V)))
	ay = eK
	az = base.I64_extend_i32_u(15372 - bJ)
	aA = eJ ^ 281474976710656
	goto k
ap:
	if aB < base.I64_extend_i32_s(l3+-226) {
		goto at
	}
	if N < 0 {
		aX = N
		C = q
		t = r
		bf = aB
		goto au
	}
	bO = N
	s = q
	h = r
	c0 = aB
av:
	G = 0
	Fn9591(m, b+400, s, h, G, -4611967493404098560)
	a = m.M
	H = 4611123068473966592
	aW = -1
	be = h & 9223372036854775807
	c1 = 9223090561878065152
	if be == c1 {
		goto aw
	}
	bP = base.B2i32(v(c1) < v(be))
ax:
	if bP != 0 {
		ar = aW
		goto d
	}
	if base.B2i32(G|s|(4611123068473966592|be) == 0) == 0 {
		goto ay
	}
	X = 0
x:
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 8)))
	eg = base.B2i32(-1 < X)
	if -1 < X {
		goto az
	}
	c2 = s
aA:
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 408, 8)))
	if -1 < X {
		goto aB
	}
	c3 = h
aC:
	Fn9591(m, b+384, s, h, c2, c3)
	a = m.M
	bS = bO << 1
	bT = bS | eg
	c4 = c0 + -1
	c5 = *J(p.Add(a, v(u(b))+392))
	c6 = *J(p.Add(a, v(u(b))+384))
	if -1 < bS {
		bO = bT
		s = c6
		h = c5
		c0 = c4
		goto av
	}
	aX = bT
	C = c6
	t = c5
	bf = c4
au:
	c7 = bf + base.I64_extend_i32_u(32-l3)
	bU = base.I32_wrap_i64(c7)
	bV = 0
	if bV < bU {
		goto aD
	}
	bW = bV
aE:
	if c7 < base.I64_extend_i32_u(l2) {
		goto aF
	}
	as = l2
aG:
	if u(as) < 113 {
		goto aH
	}
	bX = b + 368
	eh = m.G0
	Y = eh - 16
	m.G0 = Y
	if l4 != 0 {
		goto aI
	}
	c8 = 0
	db = c8
	dc = c8
aJ:
	*J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8))) = db
	*J(p.Add(a, base.MemoryEA(m, v(u(bX)), 8, 8))) = dc
	m.G0 = Y + 16
	dd = 0
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 8)))
	e0 = *J(p.Add(a, v(u(b))+368))
	bj = dd
	bk = eZ
	bl = e0
	bm = dd
aK:
	cb = b + 320
	cc = 1
	f = 0
	bn = t & 9223372036854775807
	dk = 9223090561878065152
	if bn == dk {
		goto aL
	}
	cd = base.B2i32(v(dk) < v(bn))
aM:
	if cd != 0 {
		cg = cc
		goto y
	}
	if base.B2i32(f|C|(0|bn) == 0) == 0 {
		goto aN
	}
	ac = 0
e:
	aY = base.B2i32(aX&cc == 0) & (base.B2i32(u(as) < 32) & base.B2i32(ac != 0))
	aZ = aX | aY
	ek = m.G0
	ad = ek - 16
	m.G0 = ad
	if aZ != 0 {
		goto aO
	}
	dl = 0
	dm = dl
	dn = dl
aP:
	*J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8))) = dm
	*J(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 8))) = dn
	m.G0 = ad + 16
	fa = *J(p.Add(a, v(u(b))+320))
	fb = *J(p.Add(a, v(u(b))+328))
	Fn9602(m, b+304, bl, bk, fa, fb)
	a = m.M
	fc = *J(p.Add(a, v(u(b))+304))
	fd = *J(p.Add(a, v(u(b))+312))
	Fn9591(m, b+272, fc, fd, bj, bm)
	a = m.M
	if aY != 0 {
		goto aQ
	}
	do = C
aR:
	if aY != 0 {
		goto aS
	}
	dp = t
aT:
	Fn9602(m, b+288, bl, bk, do, dp)
	a = m.M
	fe = *J(p.Add(a, v(u(b))+288))
	ff = *J(p.Add(a, v(u(b))+296))
	fg = *J(p.Add(a, v(u(b))+272))
	fh = *J(p.Add(a, v(u(b))+280))
	Fn9591(m, b+256, fe, ff, fg, fh)
	a = m.M
	ci = b + 240
	fi = *J(p.Add(a, v(u(b))+256))
	fj = *J(p.Add(a, v(u(b))+264))
	el = m.G0
	cj = 16
	ae = el - cj
	m.G0 = ae
	Fn9591(m, ae, fi, fj, bj, bm^j(-9223372036854775807-1))
	a = m.M
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	fl = *J(p.Add(a, u(ae)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8))) = fl
	*J(p.Add(a, base.MemoryEA(m, v(u(ci)), 8, 8))) = fk
	m.G0 = ae + cj
	z = *J(p.Add(a, v(u(b))+240))
	o = *J(p.Add(a, v(u(b))+248))
	g = 0
	bo = o & 9223372036854775807
	dq = 9223090561878065152
	if bo == dq {
		goto aU
	}
	ck = base.B2i32(v(dq) < v(bo))
aV:
	if ck != 0 {
		cn = 1
		goto z
	}
	if base.B2i32(g|z|(0|bo) == 0) == 0 {
		goto aW
	}
	af = 0
f:
	if af != 0 {
		goto aX
	}
	em = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(em+28)), 0, 4))) = 68
aX:
	co = b + 224
	n = base.I32_wrap_i64(bf)
	en = m.G0
	c = en - 80
	m.G0 = c
	if n < 16384 {
		goto aY
	}
	Fn9602(m, c+32, z, o, 0, 9222809086901354496)
	a = m.M
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	ds = *J(p.Add(a, v(u(c))+32))
	if 32767 <= u(n) {
		goto aZ
	}
	am = ds
	an = dr
	ag = n + -16383
g:
	Fn9602(m, c, am, an, 0, base.I64_extend_i32_u(ag+16383)<<48)
	a = m.M
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 8))) = fq
	fr = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(co))) = fr
	m.G0 = c + 80
	fs = *J(p.Add(a, v(u(b))+232))
	ft = *J(p.Add(a, v(u(b))+224))
	O = ft
	P = fs
	goto b
an:
	cS = au
	goto ao
aq:
	bL = l4 >> 31
	bM = l4 ^ bL - bL
	cU = 0
	bN = base.I32_clz(bM)
	Fn9606(m, W, base.I64_extend_i32_u(bM), cU, bN+81)
	a = m.M
	eN = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	if l4 < 0 {
		goto a0
	}
	cV = cU
a1:
	eO = *J(p.Add(a, u(W)))
	cW = eO
	cX = eN ^ 281474976710656 + base.I64_extend_i32_u(16414-bN)<<48 | cV
	goto ar
a0:
	cV = j(-9223372036854775807 - 1)
	goto a1
at:
	eo = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(eo+28)), 0, 4))) = 68
	ct = b + 208
	ep = m.G0
	ah = ep - 16
	m.G0 = ah
	if l4 != 0 {
		goto a2
	}
	dv = 0
	dy = dv
	dz = dv
a3:
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 8))) = dy
	*J(p.Add(a, base.MemoryEA(m, v(u(ct)), 8, 8))) = dz
	m.G0 = ah + 16
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	dA = 0
	dB = 281474976710656
	Fn9602(m, b+192, fw, fx, dA, dB)
	a = m.M
	fy = *J(p.Add(a, v(u(b))+192))
	fz = *J(p.Add(a, v(u(b))+200))
	Fn9602(m, b+176, fy, fz, dA, dB)
	a = m.M
	fA = *J(p.Add(a, v(u(b))+184))
	fB = *J(p.Add(a, v(u(b))+176))
	O = fB
	P = fA
	goto b
d:
	X = ar
	goto x
aw:
	bP = base.B2i32(s != G)
	goto ax
ay:
	if H&h < 0 {
		goto a4
	}
	if h == H {
		goto a5
	}
	bQ = base.B2i32(h < H)
a6:
	if bQ != 0 {
		ar = aW
		goto d
	}
	X = base.B2i32(s^G|(h^H) != 0)
	goto x
a4:
	if h == H {
		goto a7
	}
	bR = base.B2i32(H < h)
a8:
	if bR != 0 {
		ar = aW
		goto d
	}
	ar = base.B2i32(s^G|(h^H) != 0)
	goto d
a5:
	bQ = base.B2i32(v(s) < v(G))
	goto a6
a7:
	bR = base.B2i32(v(G) < v(s))
	goto a8
az:
	c2 = eV
	goto aA
aB:
	c3 = eW
	goto aC
aH:
	b1 = b + 352
	bp = d(1)
	l = 144 - as
	if l < 1024 {
		goto a9
	}
	dC = base.F64_mul(bp, d(8.98846567431158e+307))
	if 2047 <= u(l) {
		goto ba
	}
	ao = dC
	Z = l + -1023
h:
	ei = m.G0
	aa = ei - 16
	m.G0 = aa
	bg = base.I64_reinterpret_f64(base.F64_mul(ao, base.F64_reinterpret_i64(base.I64_extend_i32_u(Z+1023)<<52)))
	K = bg & 4503599627370495
	bh = j(v(bg)>>52) & 2047
	if bh == 0 {
		goto bb
	}
	if bh == 2047 {
		goto bc
	}
	aC = K << 60
	aD = bh + 15360
	aE = j(v(K) >> 4)
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 8))) = aD<<48 | bg&j(-9223372036854775807-1) | aE
	m.G0 = aa + 16
	b7 = b + 336
	ej = m.G0
	ab = ej - 16
	m.G0 = ab
	if l4 != 0 {
		goto bd
	}
	de = 0
	dh = de
	di = de
be:
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8))) = dh
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 8))) = di
	m.G0 = ab + 16
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 8)))
	dj = *J(p.Add(a, v(u(b))+344))
	e6 = *J(p.Add(a, v(u(b))+336))
	e7 = *J(p.Add(a, v(u(b))+352))
	bj = e7
	bk = dj
	bl = e6
	bm = e5&9223372036854775807 | dj&j(-9223372036854775807-1)
	goto aK
aD:
	bW = bU
	goto aE
aF:
	as = bW
	goto aG
aI:
	bY = l4 >> 31
	bZ = l4 ^ bY - bY
	c9 = 0
	b0 = base.I32_clz(bZ)
	Fn9606(m, Y, base.I64_extend_i32_u(bZ), c9, b0+81)
	a = m.M
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	if l4 < 0 {
		goto bf
	}
	da = c9
bg:
	eY = *J(p.Add(a, u(Y)))
	db = eY
	dc = eX ^ 281474976710656 + base.I64_extend_i32_u(16414-b0)<<48 | da
	goto aJ
bf:
	da = j(-9223372036854775807 - 1)
	goto bg
a9:
	if -1023 < l {
		ao = bp
		Z = l
		goto h
	}
	dD = base.F64_mul(bp, d(2.004168360008973e-292))
	if u(l) <= 4294965304 {
		goto bh
	}
	ao = dD
	Z = l + 969
	goto h
ba:
	b2 = 3069
	if u(l) < u(b2) {
		goto bi
	}
	b3 = b2
bj:
	ao = base.F64_mul(dC, d(8.98846567431158e+307))
	Z = b3 + -2046
	goto h
bi:
	b3 = l
	goto bj
bh:
	b4 = -2960
	if u(b4) < u(l) {
		goto bk
	}
	b5 = b4
bl:
	ao = base.F64_mul(dD, d(2.004168360008973e-292))
	Z = b5 + 1938
	goto h
bk:
	b5 = l
	goto bl
bb:
	if base.B2i32(K == 0) == 0 {
		goto bm
	}
	bi = 0
	aC = bi
	aD = bi
	aE = bi
	goto l
bc:
	aC = K << 60
	aD = 32767
	aE = j(v(K) >> 4)
	goto l
bm:
	b6 = base.I32_wrap_i64(base.I64_clz(K))
	Fn9606(m, aa, K, 0, b6+49)
	a = m.M
	e1 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	e2 = *J(p.Add(a, u(aa)))
	aC = e2
	aD = base.I64_extend_i32_u(15372 - b6)
	aE = e1 ^ 281474976710656
	goto l
bd:
	b8 = l4 >> 31
	b9 = l4 ^ b8 - b8
	df = 0
	ca = base.I32_clz(b9)
	Fn9606(m, ab, base.I64_extend_i32_u(b9), df, ca+81)
	a = m.M
	e3 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	if l4 < 0 {
		goto bn
	}
	dg = df
bo:
	e4 = *J(p.Add(a, u(ab)))
	dh = e4
	di = e3 ^ 281474976710656 + base.I64_extend_i32_u(16414-ca)<<48 | dg
	goto be
bn:
	dg = j(-9223372036854775807 - 1)
	goto bo
y:
	ac = cg
	goto e
aL:
	cd = base.B2i32(C != f)
	goto aM
aN:
	if f&t < 0 {
		goto bp
	}
	if t == f {
		goto bq
	}
	ce = base.B2i32(t < f)
br:
	if ce == 0 {
		goto bs
	}
	ac = -1
	goto e
bp:
	if t == f {
		goto bt
	}
	cf = base.B2i32(f < t)
bu:
	if cf == 0 {
		goto bv
	}
	ac = -1
	goto e
bs:
	ac = base.B2i32(C^f|(t^f) != 0)
	goto e
bq:
	ce = base.B2i32(v(C) < v(f))
	goto br
bv:
	cg = base.B2i32(C^f|(t^f) != 0)
	goto y
bt:
	cf = base.B2i32(v(f) < v(C))
	goto bu
aO:
	ch = base.I32_clz(aZ)
	Fn9606(m, ad, base.I64_extend_i32_u(aZ), 0, 112-(ch^31))
	a = m.M
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	e9 = *J(p.Add(a, u(ad)))
	dm = e9
	dn = e8 ^ 281474976710656 + base.I64_extend_i32_u(16414-ch)<<48
	goto aP
aQ:
	do = 0
	goto aR
aS:
	dp = 0
	goto aT
z:
	af = cn
	goto f
aU:
	ck = base.B2i32(z != g)
	goto aV
aW:
	if g&o < 0 {
		goto bw
	}
	if o == g {
		goto bx
	}
	cl = base.B2i32(o < g)
by:
	if cl == 0 {
		goto bz
	}
	af = -1
	goto f
bw:
	if o == g {
		goto bA
	}
	cm = base.B2i32(g < o)
bB:
	if cm == 0 {
		goto bC
	}
	af = -1
	goto f
bz:
	af = base.B2i32(z^g|(o^g) != 0)
	goto f
bx:
	cl = base.B2i32(v(z) < v(g))
	goto by
bC:
	cn = base.B2i32(z^g|(o^g) != 0)
	goto z
bA:
	cm = base.B2i32(v(g) < v(z))
	goto bB
aY:
	if -16383 < n {
		am = z
		an = o
		ag = n
		goto g
	}
	Fn9602(m, c+64, z, o, 0, 32088147345014784)
	a = m.M
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	du = *J(p.Add(a, v(u(c))+64))
	if u(n) <= 4294934644 {
		goto bD
	}
	am = du
	an = dt
	ag = n + 16269
	goto g
aZ:
	Fn9602(m, c+16, ds, dr, 0, 9222809086901354496)
	a = m.M
	cp = 49149
	if u(n) < u(cp) {
		goto bE
	}
	cq = cp
bF:
	fm = *J(p.Add(a, v(u(c))+24))
	fn = *J(p.Add(a, v(u(c))+16))
	am = fn
	an = fm
	ag = cq + -32766
	goto g
bE:
	cq = n
	goto bF
bD:
	Fn9602(m, c+48, du, dt, 0, 32088147345014784)
	a = m.M
	cr = -48920
	if u(cr) < u(n) {
		goto bG
	}
	cs = cr
bH:
	fo = *J(p.Add(a, v(u(c))+56))
	fp = *J(p.Add(a, v(u(c))+48))
	am = fp
	an = fo
	ag = cs + 32538
	goto g
bG:
	cs = n
	goto bH
a2:
	cu = l4 >> 31
	cv = l4 ^ cu - cu
	dw = 0
	cw = base.I32_clz(cv)
	Fn9606(m, ah, base.I64_extend_i32_u(cv), dw, cw+81)
	a = m.M
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	if l4 < 0 {
		goto bI
	}
	dx = dw
bJ:
	fv = *J(p.Add(a, u(ah)))
	dy = fv
	dz = fu ^ 281474976710656 + base.I64_extend_i32_u(16414-cw)<<48 | dx
	goto a3
bI:
	dx = j(-9223372036854775807 - 1)
	goto bJ
}
func Fn13914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, c, g, aL, aM, h, k, aN, aO, l, n, aP, aQ, o, q, aR i
	var aS, r, s, aT, aU, t, w, aV, aW, x, y, aX, aY, z, A, aZ i
	var a0, C, D, a1, a2, E, F, a3, a4, G, H, a5, a6, K, L, a7 i
	var a8, a9, ba, N, O, bb, bc, P, Q, bd, be, R, S, bf, bg, T i
	var U, bh, bi, V, W, bj, bk, X, Y, bl, bm, bn, Z, aa, bo, bp i
	var ab, bq, br, bs, ac, bt, bu, ad, ae, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, af, ag i
	var bQ, d, ah, bR, ai, aj, ak, bS, e, al, bT, am, an, ao, bU, f i
	var ap, bV, aq, bW, bX, bY i
	var bZ, ar, b0, b1, as, b2, b3, at, b4, b5, au, b6, b7, av, b8, b9 j
	var aw, ca, cb, ax, cc, cd, ay, ce, cf, az, cg, ch, aA, ci, cj, aB j
	var ck, cl, aC, cm, cn, aD, co, cp, aE, cq, cr, aF, cs, ct, aG, cu j
	var cv, aH, cw, cx, aI, cy, cz, aJ, cA j
	aK = m.G0
	c = aK - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch g {
	case 0:
		goto e
	case 1, 13, 14, 15, 19, 20, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 43, 44, 45:
		ac = g
		goto b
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
	case 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 21:
		goto t
	case 23:
		goto u
	default:
	case 34:
		goto v
	case 38:
		goto w
	case 42:
		goto x
	}
a:
	m.G0 = c + 16
	return
c:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13914(m, bY, l1)
	a = m.M
	goto a
y:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bX, l1)
	a = m.M
	goto a
z:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bW, l1)
	a = m.M
	goto a
A:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	if ao == 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(an))+4))
	f = bU
	ap = ao << 2
B:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13914(m, bV, l1)
	a = m.M
	aq = ap + -4
	if aq != 0 {
		f = f + 4
		ap = aq
		goto B
	}
	goto a
C:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if ak == 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(aj))+4))
	e = bS
	al = ak << 2
D:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn13914(m, bT, l1)
	a = m.M
	am = al + -4
	if am != 0 {
		e = e + 4
		al = am
		goto D
	}
	goto a
E:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if ag == 0 {
		goto a
	}
	bQ = *I(p.Add(a, v(u(af))+4))
	d = bQ
	ah = ag << 2
F:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn13914(m, bR, l1)
	a = m.M
	ai = ah + -4
	if ai != 0 {
		d = d + 4
		ah = ai
		goto F
	}
	goto a
G:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bP, l1)
	a = m.M
	goto a
H:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bO, l1)
	a = m.M
	goto a
I:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bN, l1)
	a = m.M
	goto a
J:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bM, l1)
	a = m.M
	goto a
K:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bL, l1)
	a = m.M
	goto a
L:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bK, l1)
	a = m.M
	goto a
M:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bJ, l1)
	a = m.M
	goto a
N:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bH, l1)
	a = m.M
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn13914(m, bI, l1)
	a = m.M
	goto a
O:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bG, l1)
	a = m.M
	goto a
P:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bF, l1)
	a = m.M
	goto a
Q:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bE, l1)
	a = m.M
	goto a
R:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bC, l1)
	a = m.M
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13914(m, bD, l1)
	a = m.M
	goto a
S:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bA, l1)
	a = m.M
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13914(m, bB, l1)
	a = m.M
	goto a
T:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, by, l1)
	a = m.M
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13914(m, bz, l1)
	a = m.M
	goto a
U:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bw, l1)
	a = m.M
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13914(m, bx, l1)
	a = m.M
	goto a
d:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13914(m, bv, l1)
	a = m.M
	goto a
w:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 220, 4)))
	if ad != 0 {
		goto V
	}
	aJ = j(-9223372036854775807 - 1)
W:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(ae))) = cA | aJ
	goto d
b:
	switch ac&255 + -13 {
	case 0:
		goto E
	case 1:
		goto C
	case 2:
		goto A
	default:
		goto a
	case 12:
		goto U
	case 13:
		goto T
	case 14:
		goto S
	case 15:
		goto R
	case 16:
		goto Q
	case 17:
		goto P
	case 18:
		goto O
	case 19:
		goto N
	case 20:
		goto M
	case 22:
		goto L
	case 23:
		goto K
	case 25:
		goto d
	case 26:
		goto J
	case 27:
		goto I
	case 28:
		goto H
	case 29:
		goto c
	case 30:
		goto G
	case 31:
		goto z
	case 32:
		goto y
	}
t:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if bp != 1 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if ab == 0 {
		goto a
	}
	bq = *I(p.Add(a, u(l1)))
	br = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(br)
	*I(p.Add(a, v(u(c))+4)) = bq
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn13966(m, ab, c+4)
	a = m.M
	bs = i(*B(p.Add(a, u(l0))))
	ac = bs
	goto b
x:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 96, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 220, 4)))
	if Z != 0 {
		goto X
	}
	aI = j(-9223372036854775807 - 1)
Y:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(aa))) = cy | aI
	goto c
u:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 220, 4)))
	if X != 0 {
		goto Z
	}
	aH = j(-9223372036854775807 - 1)
aa:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, u(Y))) = cw | aH
	goto a
v:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 220, 4)))
	if V != 0 {
		goto ab
	}
	aG = j(-9223372036854775807 - 1)
ac:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(W))) = cu | aG
	goto a
s:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 220, 4)))
	if T != 0 {
		goto ad
	}
	aF = j(-9223372036854775807 - 1)
ae:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, u(U))) = cs | aF
	goto a
r:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 220, 4)))
	if R != 0 {
		goto af
	}
	aE = j(-9223372036854775807 - 1)
ag:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(S))) = cq | aE
	goto a
q:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 220, 4)))
	if P != 0 {
		goto ah
	}
	aD = j(-9223372036854775807 - 1)
ai:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	co = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, u(Q))) = co | aD
	goto a
p:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 24, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 220, 4)))
	if N != 0 {
		goto aj
	}
	aC = j(-9223372036854775807 - 1)
ak:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(O))) = cm | aC
	goto a
o:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 220, 4)))
	if K != 0 {
		goto al
	}
	aB = j(-9223372036854775807 - 1)
am:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(L))) = ck | aB
	goto a
n:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 220, 4)))
	if G != 0 {
		goto an
	}
	aA = j(-9223372036854775807 - 1)
ao:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(H))) = ci | aA
	goto a
m:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 220, 4)))
	if E != 0 {
		goto ap
	}
	az = j(-9223372036854775807 - 1)
aq:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(F))) = cg | az
	goto a
l:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 220, 4)))
	if C != 0 {
		goto ar
	}
	ay = j(-9223372036854775807 - 1)
as:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, u(D))) = ce | ay
	goto a
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 220, 4)))
	if z != 0 {
		goto at
	}
	ax = j(-9223372036854775807 - 1)
au:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(A))) = cc | ax
	goto a
j:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 220, 4)))
	if x != 0 {
		goto av
	}
	aw = j(-9223372036854775807 - 1)
aw:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(y))) = ca | aw
	goto a
i:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 220, 4)))
	if t != 0 {
		goto ax
	}
	av = j(-9223372036854775807 - 1)
ay:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(w))) = b8 | av
	goto a
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 220, 4)))
	if r != 0 {
		goto az
	}
	au = j(-9223372036854775807 - 1)
aA:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = b6 | au
	goto a
g:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 220, 4)))
	if o != 0 {
		goto aB
	}
	at = j(-9223372036854775807 - 1)
aC:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(q))) = b4 | at
	goto a
f:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 220, 4)))
	if l != 0 {
		goto aD
	}
	as = j(-9223372036854775807 - 1)
aE:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = b2 | as
	goto a
e:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 220, 4)))
	if h != 0 {
		goto aF
	}
	ar = j(-9223372036854775807 - 1)
aG:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = b0 | ar
	goto a
aF:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8)))
	ar = bZ
	goto aG
aD:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	as = b1
	goto aE
aB:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	at = b3
	goto aC
az:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 8)))
	au = b5
	goto aA
ax:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	av = b7
	goto ay
av:
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	aw = b9
	goto aw
at:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	ax = cb
	goto au
ar:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 8)))
	ay = cd
	goto as
ap:
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 8)))
	az = cf
	goto aq
an:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	aA = ch
	goto ao
al:
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 8)))
	aB = cj
	goto am
aj:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 8)))
	aC = cl
	goto ak
ah:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 8)))
	aD = cn
	goto ai
af:
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 8)))
	aE = cp
	goto ag
ad:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 8)))
	aF = cr
	goto ae
ab:
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 8)))
	aG = ct
	goto ac
Z:
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 8)))
	aH = cv
	goto aa
X:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 8)))
	aI = cx
	goto Y
V:
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 8)))
	aJ = cz
	goto W
}
func Fn13966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, c, g, aL, aM, h, k, aN, aO, l, n, aP, aQ, o, q, aR i
	var aS, r, s, aT, aU, t, w, aV, aW, x, y, aX, aY, z, A, aZ i
	var a0, C, D, a1, a2, E, F, a3, a4, G, H, a5, a6, K, L, a7 i
	var a8, a9, ba, N, O, bb, bc, P, Q, bd, be, R, S, bf, bg, T i
	var U, bh, bi, V, W, bj, bk, X, Y, bl, bm, bn, Z, aa, bo, bp i
	var ab, bq, br, bs, ac, bt, bu, ad, ae, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, af, ag i
	var bQ, d, ah, bR, ai, aj, ak, bS, e, al, bT, am, an, ao, bU, f i
	var ap, bV, aq, bW, bX, bY i
	var bZ, ar, b0, b1, as, b2, b3, at, b4, b5, au, b6, b7, av, b8, b9 j
	var aw, ca, cb, ax, cc, cd, ay, ce, cf, az, cg, ch, aA, ci, cj, aB j
	var ck, cl, aC, cm, cn, aD, co, cp, aE, cq, cr, aF, cs, ct, aG, cu j
	var cv, aH, cw, cx, aI, cy, cz, aJ, cA j
	aK = m.G0
	c = aK - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch g {
	case 0:
		goto e
	case 1, 13, 14, 15, 19, 20, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 43, 44, 45:
		ac = g
		goto b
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
	case 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 21:
		goto t
	case 23:
		goto u
	default:
	case 34:
		goto v
	case 38:
		goto w
	case 42:
		goto x
	}
a:
	m.G0 = c + 16
	return
c:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13966(m, bY, l1)
	a = m.M
	goto a
y:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bX, l1)
	a = m.M
	goto a
z:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bW, l1)
	a = m.M
	goto a
A:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	if ao == 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(an))+4))
	f = bU
	ap = ao << 2
B:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13966(m, bV, l1)
	a = m.M
	aq = ap + -4
	if aq != 0 {
		f = f + 4
		ap = aq
		goto B
	}
	goto a
C:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if ak == 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(aj))+4))
	e = bS
	al = ak << 2
D:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn13966(m, bT, l1)
	a = m.M
	am = al + -4
	if am != 0 {
		e = e + 4
		al = am
		goto D
	}
	goto a
E:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if ag == 0 {
		goto a
	}
	bQ = *I(p.Add(a, v(u(af))+4))
	d = bQ
	ah = ag << 2
F:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn13966(m, bR, l1)
	a = m.M
	ai = ah + -4
	if ai != 0 {
		d = d + 4
		ah = ai
		goto F
	}
	goto a
G:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bP, l1)
	a = m.M
	goto a
H:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bO, l1)
	a = m.M
	goto a
I:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bN, l1)
	a = m.M
	goto a
J:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bM, l1)
	a = m.M
	goto a
K:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bL, l1)
	a = m.M
	goto a
L:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bK, l1)
	a = m.M
	goto a
M:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bJ, l1)
	a = m.M
	goto a
N:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bH, l1)
	a = m.M
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn13966(m, bI, l1)
	a = m.M
	goto a
O:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bG, l1)
	a = m.M
	goto a
P:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bF, l1)
	a = m.M
	goto a
Q:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bE, l1)
	a = m.M
	goto a
R:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bC, l1)
	a = m.M
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13966(m, bD, l1)
	a = m.M
	goto a
S:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bA, l1)
	a = m.M
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13966(m, bB, l1)
	a = m.M
	goto a
T:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, by, l1)
	a = m.M
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13966(m, bz, l1)
	a = m.M
	goto a
U:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bw, l1)
	a = m.M
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn13966(m, bx, l1)
	a = m.M
	goto a
d:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13966(m, bv, l1)
	a = m.M
	goto a
w:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 220, 4)))
	if ad != 0 {
		goto V
	}
	aJ = j(-9223372036854775807 - 1)
W:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(ae))) = cA | aJ
	goto d
b:
	switch ac&255 + -13 {
	case 0:
		goto E
	case 1:
		goto C
	case 2:
		goto A
	default:
		goto a
	case 12:
		goto U
	case 13:
		goto T
	case 14:
		goto S
	case 15:
		goto R
	case 16:
		goto Q
	case 17:
		goto P
	case 18:
		goto O
	case 19:
		goto N
	case 20:
		goto M
	case 22:
		goto L
	case 23:
		goto K
	case 25:
		goto d
	case 26:
		goto J
	case 27:
		goto I
	case 28:
		goto H
	case 29:
		goto c
	case 30:
		goto G
	case 31:
		goto z
	case 32:
		goto y
	}
t:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if bp != 1 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if ab == 0 {
		goto a
	}
	bq = *I(p.Add(a, u(l1)))
	br = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(br)
	*I(p.Add(a, v(u(c))+4)) = bq
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn13966(m, ab, c+4)
	a = m.M
	bs = i(*B(p.Add(a, u(l0))))
	ac = bs
	goto b
x:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 96, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 220, 4)))
	if Z != 0 {
		goto X
	}
	aI = j(-9223372036854775807 - 1)
Y:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(aa))) = cy | aI
	goto c
u:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 220, 4)))
	if X != 0 {
		goto Z
	}
	aH = j(-9223372036854775807 - 1)
aa:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, u(Y))) = cw | aH
	goto a
v:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 220, 4)))
	if V != 0 {
		goto ab
	}
	aG = j(-9223372036854775807 - 1)
ac:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(W))) = cu | aG
	goto a
s:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 220, 4)))
	if T != 0 {
		goto ad
	}
	aF = j(-9223372036854775807 - 1)
ae:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, u(U))) = cs | aF
	goto a
r:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 220, 4)))
	if R != 0 {
		goto af
	}
	aE = j(-9223372036854775807 - 1)
ag:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(S))) = cq | aE
	goto a
q:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 220, 4)))
	if P != 0 {
		goto ah
	}
	aD = j(-9223372036854775807 - 1)
ai:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	co = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, u(Q))) = co | aD
	goto a
p:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 24, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 220, 4)))
	if N != 0 {
		goto aj
	}
	aC = j(-9223372036854775807 - 1)
ak:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(O))) = cm | aC
	goto a
o:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 220, 4)))
	if K != 0 {
		goto al
	}
	aB = j(-9223372036854775807 - 1)
am:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(L))) = ck | aB
	goto a
n:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 220, 4)))
	if G != 0 {
		goto an
	}
	aA = j(-9223372036854775807 - 1)
ao:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(H))) = ci | aA
	goto a
m:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 220, 4)))
	if E != 0 {
		goto ap
	}
	az = j(-9223372036854775807 - 1)
aq:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(F))) = cg | az
	goto a
l:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 220, 4)))
	if C != 0 {
		goto ar
	}
	ay = j(-9223372036854775807 - 1)
as:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, u(D))) = ce | ay
	goto a
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 220, 4)))
	if z != 0 {
		goto at
	}
	ax = j(-9223372036854775807 - 1)
au:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(A))) = cc | ax
	goto a
j:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 220, 4)))
	if x != 0 {
		goto av
	}
	aw = j(-9223372036854775807 - 1)
aw:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(y))) = ca | aw
	goto a
i:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 220, 4)))
	if t != 0 {
		goto ax
	}
	av = j(-9223372036854775807 - 1)
ay:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(w))) = b8 | av
	goto a
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 220, 4)))
	if r != 0 {
		goto az
	}
	au = j(-9223372036854775807 - 1)
aA:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = b6 | au
	goto a
g:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 220, 4)))
	if o != 0 {
		goto aB
	}
	at = j(-9223372036854775807 - 1)
aC:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(q))) = b4 | at
	goto a
f:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 220, 4)))
	if l != 0 {
		goto aD
	}
	as = j(-9223372036854775807 - 1)
aE:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = b2 | as
	goto a
e:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 220, 4)))
	if h != 0 {
		goto aF
	}
	ar = j(-9223372036854775807 - 1)
aG:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = b0 | ar
	goto a
aF:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8)))
	ar = bZ
	goto aG
aD:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	as = b1
	goto aE
aB:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	at = b3
	goto aC
az:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 8)))
	au = b5
	goto aA
ax:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	av = b7
	goto ay
av:
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	aw = b9
	goto aw
at:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	ax = cb
	goto au
ar:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 8)))
	ay = cd
	goto as
ap:
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 8)))
	az = cf
	goto aq
an:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8)))
	aA = ch
	goto ao
al:
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 8)))
	aB = cj
	goto am
aj:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 8)))
	aC = cl
	goto ak
ah:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 8)))
	aD = cn
	goto ai
af:
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 8)))
	aE = cp
	goto ag
ad:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 8)))
	aF = cr
	goto ae
ab:
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 8)))
	aG = ct
	goto ac
Z:
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 8)))
	aH = cv
	goto aa
X:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 8)))
	aI = cx
	goto Y
V:
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 8)))
	aJ = cz
	goto W
}
func Fn16100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bn, c, n, bo, bp, bq, br, bs, aI, G, o, bt, R, aJ, q, aK i
	var aL, r, aM, T, bu, U, H, bv, s, bw, bx, by, bz, bA, bB, bC i
	var bD, t, bE, V, aN, w, aO, aP, x, aQ, W, bF, X, bG, y, bH i
	var bI, bJ, bK, bL, bM, bN, bO, z, bP, Y, aR, A, aS, aT, C, aU i
	var Z, bQ, aa, bR, d, bS, bT, bU, bV, bW, bX, bY, aV, bZ, b0, K i
	var b1, aW, b2, ab, aX, b3, aY, D, b4, ac, aZ, E, a0, a1, F, a2 i
	var ad, b5, ae, b6, e, b7, b8, b9, ca, cb, cc, cd, a3, ce, cf, L i
	var cg, a4, ch, af, a5, ci, a6, cj, N, ck, f, cl, cm, ag, a7, cn i
	var ah, a8, co, ai, a9, O, ba, aj, bb, ak, cp, al, am, cq, an, ao i
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ap, cB, cC, cD, cE, g i
	var cF, cG, aq, bc, cH, ar, bd, cI, as, be, P, bf, at, bg, au, cJ i
	var av, aw, cK, ax, ay, cL, cM, cN, cO, cP, cQ, cR, cS, h, cT, cU i
	var az, bh, cV, aA, bi, cW, aB, bj, Q, bk, aC, bl, aD, cX, aE, aF i
	var cY, aG, aH, cZ, c0, c1, c2, c3, bm, c4, c5, c6, c7, c8, c9, da i
	var db, l i
	var dc, dd, de, df, dg j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = b1, cg, ct, cw, cD, cL, cO, cR, cZ, c2, c5, c7, da
	bn = m.G0
	c = bn - 352
	m.G0 = c
	n = 1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 6 {
		l = n
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 != 0 {
		goto j
	}
	aI = 2
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 40, 4))) = aI
	G = l2 + 8
	o = Fn9646(m, c+80, 9970928)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	R = l2 + 12
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if aJ == 0 {
		goto c
	}
	q = aJ
	aK = R
l:
	aL = Fn28863(m, q, q+16, o)
	a = m.M
	if aL != 0 {
		goto m
	}
	r = q
n:
	if aL != 0 {
		goto o
	}
	aM = 0
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q+aM)), 0, 4)))
	if T != 0 {
		q = T
		aK = r
		goto l
	}
	if r == R {
		goto c
	}
	bu = Fn28863(m, T, o, r+16)
	a = m.M
	if bu == 0 {
		U = r
		goto q
	}
c:
	U = R
q:
	H = l2 + 12
	if U != H {
		goto r
	}
	s = 0
s:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bw {
		goto t
	}
	bx = *I(p.Add(a, u(o)))
	by = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, s)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 2 {
		l = n
		goto b
	}
	bD = *I(p.Add(a, v(u(l0))+8))
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 52, 1))) = b(base.B2i32(dc != 0))
u:
	t = Fn9646(m, c+80, 9970950)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	V = l2 + 12
	aN = *I(p.Add(a, v(u(G))+4))
	if aN == 0 {
		goto d
	}
	w = aN
	aO = V
v:
	aP = Fn28863(m, w, w+16, t)
	a = m.M
	if aP != 0 {
		goto w
	}
	x = w
x:
	if aP != 0 {
		goto y
	}
	aQ = 0
z:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w+aQ)), 0, 4)))
	if W != 0 {
		w = W
		aO = x
		goto v
	}
	if x == V {
		goto d
	}
	bF = Fn28863(m, W, t, x+16)
	a = m.M
	if bF == 0 {
		X = x
		goto A
	}
d:
	X = V
A:
	if X != H {
		goto B
	}
	y = 0
C:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bH {
		goto D
	}
	bI = *I(p.Add(a, u(t)))
	bJ = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
D:
	if y == 0 {
		goto E
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, y)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 2 {
		l = n
		goto b
	}
	bO = *I(p.Add(a, v(u(l0))+8))
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 48, 1))) = b(base.B2i32(dd != 0))
E:
	z = Fn9646(m, c+80, 9970976)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Y = l2 + 12
	aR = *I(p.Add(a, v(u(G))+4))
	if aR == 0 {
		goto e
	}
	A = aR
	aS = Y
F:
	aT = Fn28863(m, A, A+16, z)
	a = m.M
	if aT != 0 {
		goto G
	}
	C = A
H:
	if aT != 0 {
		goto I
	}
	aU = 0
J:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A+aU)), 0, 4)))
	if Z != 0 {
		A = Z
		aS = C
		goto F
	}
	if C == Y {
		goto e
	}
	bQ = Fn28863(m, Z, z, C+16)
	a = m.M
	if bQ == 0 {
		aa = C
		goto K
	}
e:
	aa = Y
K:
	if aa != H {
		goto L
	}
	d = 0
M:
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bS {
		goto N
	}
	bT = *I(p.Add(a, u(z)))
	bU = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, d)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 5 {
		l = n
		goto b
	}
	aV = *I(p.Add(a, v(u(l0))+8))
	bZ = *I(p.Add(a, v(u(l0))+4))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	b1 = base.B2i32(K < 0)
	if K < 0 {
		goto P
	}
	aW = d + 8
Q:
	b2 = *I(p.Add(a, v(u(d))+12))
	if K < 0 {
		goto R
	}
	ab = K
S:
	aX = Fn52155(m, bZ, aW, ab)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4))) = aX
	if aX != 0 {
		goto T
	}
	aY = 0
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4))) = aY
O:
	D = Fn9646(m, c+80, 9970963)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ac = l2 + 12
	aZ = *I(p.Add(a, v(u(G))+4))
	if aZ == 0 {
		goto f
	}
	E = aZ
	a0 = ac
V:
	a1 = Fn28863(m, E, E+16, D)
	a = m.M
	if a1 != 0 {
		goto W
	}
	F = E
X:
	if a1 != 0 {
		goto Y
	}
	a2 = 0
Z:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E+a2)), 0, 4)))
	if ad != 0 {
		E = ad
		a0 = F
		goto V
	}
	if F == ac {
		goto f
	}
	b5 = Fn28863(m, ad, D, F+16)
	a = m.M
	if b5 == 0 {
		ae = F
		goto aa
	}
f:
	ae = ac
aa:
	if ae != H {
		goto ab
	}
	e = 0
ac:
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b7 {
		goto ad
	}
	b8 = *I(p.Add(a, u(D)))
	b9 = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
ad:
	if e == 0 {
		goto ae
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	cc = m.T0[cb].(func(*base.Module, i) i)(m, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 5 {
		l = n
		goto b
	}
	a3 = *I(p.Add(a, v(u(l0))+8))
	ce = *I(p.Add(a, v(u(l0))+4))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	cg = base.B2i32(L < 0)
	if L < 0 {
		goto af
	}
	a4 = e + 8
ag:
	ch = *I(p.Add(a, v(u(e))+12))
	if L < 0 {
		goto ah
	}
	af = L
ai:
	a5 = Fn52155(m, ce, a4, af)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = a5
	if a5 != 0 {
		goto aj
	}
	a6 = 0
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4))) = a6
ae:
	cj = *I(p.Add(a, v(u(l0))+8))
	N = Fn26321(m, 0, cj, 7)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if N != 0 {
		goto al
	}
	f = Fn9626(m, c+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ag = 0
	a7 = Fn64572(m, cm, 65536, ag, ag)
	a = m.M
	if a7 == ag {
		goto am
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = 2
am:
	cn = *I(p.Add(a, u(f)))
	ah = 0
	a8 = Fn64572(m, cn, 2, ah, ah)
	a = m.M
	if a8 == ah {
		goto an
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = 13826
an:
	co = *I(p.Add(a, u(f)))
	ai = 0
	a9 = Fn64572(m, co, 128, ai, ai)
	a = m.M
	if a9 == ai {
		goto ao
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 678
ao:
	O = 32
ap:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(k[16]))), 0, 1))))
	if ba == 47 {
		goto g
	}
	if ba == 92 {
		goto g
	}
	aj = -1
	bb = O + aj
	if bb != aj {
		O = bb
		goto ap
	}
	ak = aj
aq:
	cp = *I(p.Add(a, u(f)))
	al = 0
	am = Fn64572(m, cp, 64, al, al)
	a = m.M
	if am == al {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 31 - ak
	*I(p.Add(a, u(am))) = ak + 518851
ar:
	cq = *I(p.Add(a, u(f)))
	an = 0
	ao = Fn64572(m, cq, 256, an, an)
	a = m.M
	if ao == an {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 12
	*I(p.Add(a, u(ao))) = 40481
as:
	cr = *I(p.Add(a, v(u(l0))+8))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = cs
	ct = Fn9627(m, f, 13826, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto at
	}
	da = Fn9629(m, f)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	l = n
b:
	m.G0 = c + 352
	return l
a:
	return 0
j:
	aI = 3
	goto k
m:
	r = aK
	goto n
o:
	aM = 4
	goto p
r:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	s = bv
	goto s
w:
	x = aO
	goto x
y:
	aQ = 4
	goto z
B:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	y = bG
	goto C
G:
	C = aS
	goto H
I:
	aU = 4
	goto J
L:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	d = bR
	goto M
P:
	aW = b0
	goto Q
R:
	ab = b2
	goto S
T:
	aY = ab
	goto U
W:
	F = a0
	goto X
Y:
	a2 = 4
	goto Z
ab:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 4)))
	e = b6
	goto ac
af:
	a4 = cf
	goto ag
ah:
	af = ch
	goto ai
aj:
	a6 = af
	goto ak
al:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 24, 1))))
	if cA&2 == 0 {
		goto au
	}
	ap = *I(p.Add(a, v(u(l0))+8))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 1))))
	if cB != 1 {
		goto av
	}
	cC = *I(p.Add(a, v(u(ap))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = cC
	cD = Fn9424(m, c+80, 208621, c+32)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = Fn9626(m, c+336)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = 0
	bc = Fn64572(m, cG, 65536, aq, aq)
	a = m.M
	if bc == aq {
		goto aw
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = 2
aw:
	cH = *I(p.Add(a, u(g)))
	ar = 0
	bd = Fn64572(m, cH, 2, ar, ar)
	a = m.M
	if bd == ar {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 13825
ax:
	cI = *I(p.Add(a, u(g)))
	as = 0
	be = Fn64572(m, cI, 128, as, as)
	a = m.M
	if be == as {
		goto ay
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = 688
ay:
	P = 32
az:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+i(k[16]))), 0, 1))))
	if bf == 47 {
		goto h
	}
	if bf == 92 {
		goto h
	}
	at = -1
	bg = P + at
	if bg != at {
		P = bg
		goto az
	}
	au = at
aA:
	cJ = *I(p.Add(a, u(g)))
	av = 0
	aw = Fn64572(m, cJ, 64, av, av)
	a = m.M
	if aw == av {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = 31 - au
	*I(p.Add(a, u(aw))) = au + 518851
aB:
	cK = *I(p.Add(a, u(g)))
	ax = 0
	ay = Fn64572(m, cK, 256, ax, ax)
	a = m.M
	if ay == ax {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 12
	*I(p.Add(a, u(ay))) = 40481
aC:
	*I(p.Add(a, v(u(c))+16)) = c + 80
	cL = Fn9627(m, g, 13825, c+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto aD
	}
	c7 = Fn9629(m, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
aE:
	Fn26325(m, 0, N)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	l = 1
	goto b
g:
	ak = O
	goto aq
at:
	cv = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = Fn9629(m, f)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
aF:
	c5 = Fn9629(m, h)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aE
au:
	bm = 0
	Fn26325(m, bm, N)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	l = bm
	goto b
av:
	cQ = *I(p.Add(a, u(ap)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = cQ
	cR = Fn9424(m, c+80, 208561, c+64)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	h = Fn9626(m, c+336)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	az = 0
	bh = Fn64572(m, cU, 65536, az, az)
	a = m.M
	if bh == az {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = 2
aG:
	cV = *I(p.Add(a, u(h)))
	aA = 0
	bi = Fn64572(m, cV, 2, aA, aA)
	a = m.M
	if bi == aA {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = 13825
aH:
	cW = *I(p.Add(a, u(h)))
	aB = 0
	bj = Fn64572(m, cW, 128, aB, aB)
	a = m.M
	if bj == aB {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = 694
aI:
	Q = 32
aJ:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[16]))), 0, 1))))
	if bk == 47 {
		goto i
	}
	if bk == 92 {
		goto i
	}
	aC = -1
	bl = Q + aC
	if bl != aC {
		Q = bl
		goto aJ
	}
	aD = aC
aK:
	cX = *I(p.Add(a, u(h)))
	aE = 0
	aF = Fn64572(m, cX, 64, aE, aE)
	a = m.M
	if aF == aE {
		goto aL
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = 31 - aD
	*I(p.Add(a, u(aF))) = aD + 518851
aL:
	cY = *I(p.Add(a, u(h)))
	aG = 0
	aH = Fn64572(m, cY, 256, aG, aG)
	a = m.M
	if aH == aG {
		goto aM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4))) = 12
	*I(p.Add(a, u(aH))) = 40481
aM:
	*I(p.Add(a, v(u(c))+48)) = c + 80
	cZ = Fn9627(m, h, 13825, c+48)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto aN
	}
	goto aF
h:
	au = P
	goto aA
aD:
	cN = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cO = Fn9629(m, g)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
i:
	aD = Q
	goto aK
aN:
	c1 = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c2 = Fn9629(m, h)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
}
func Fn16564(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, c, a4, n, a5, L, a6, a7, a8, a9, N, ba, f, O, bb, ai i
	var bc, P, aj, bd, ak, be, al, am, an, t, bf, ao, bg, Q, bh, ap i
	var aq, w, bi, ar, d, bj, bk, bl, bm, bn, x, as, at, bo, bp, bq i
	var R, br, bs, bt, bu, bv, S, bw, bx, by, bz, bA, bB, y, au, bC i
	var bD, bE, bF, z, A, av, aw, ax, bG, T, ay, az, bH, bI, aA, bJ i
	var bK, bL, o, bM, aB, bN, bO, aC, U, bP, bQ, bR, bS, bT, V, bU i
	var aD, bV, bW, bX, bY, bZ, aE, g, aF, b0, b1, b2, b3, aG, aH, b4 i
	var q, b5, b6, aI, C, aJ, aK, W, aL, D, b7, b8, aM, r, b9, ca i
	var cb, e, X, aN, cc, s, cd, ce, cf, Y, cg, ch, ci, Z, cj, ck i
	var aO, aa, cl, ab, cm, cn, ac, co, cp, aP, cq, E, cr, cs, aQ, ct i
	var cu, cv, aR, cw, cx, cy, cz, ad, cA, cB, aS, aT, aU, cC, cD, cE i
	var cF, aV, aW, aX, aY, F, cG, aZ, cH, cI, a0, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, cR, l, cS, cT, a1, cU, cV, cW, cX, cY, cZ, ae i
	var af, c0, c1, c2, G, c3, K, ag, c4, ah, c5, a2, c6, c7, c8, c9 j
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl j
	_, _, _, _, _, _ = bt, bz, bE, cD, cO, cS
	a3 = m.G0
	c = a3 - 48
	m.G0 = c
	af = Fn7923(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1707, 1))))
	if a5 != 0 {
		Q = n
		goto n
	}
	L = *I(p.Add(a, v(u(n))+220))
	if L == 0 {
		f = n
		goto o
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	if a6 == 0 {
		f = n
		goto o
	}
	a7 = *I(p.Add(a, v(u(l0))+4))
	a8 = Fn25199(m, L, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+8))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1707, 1))))
	if ba != 0 {
		Q = N
		goto n
	}
	f = N
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if O == 0 {
		d = f
		goto d
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if bb&1 != 0 {
		d = f
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	if ai == 0 {
		d = f
		goto d
	}
	bc = *I(p.Add(a, v(u(O))+24))
	P = bc
	aj = ai << 2
w:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 100, 4)))
	if ak == 0 {
		goto x
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 1707, 1))))
	if be != 0 {
		goto y
	}
x:
	al = aj + -4
	if al != 0 {
		P = P + 4
		aj = al
		goto w
	}
	d = f
d:
	bj = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1689, 2))) = h(bj)
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if bk != 0 {
		goto z
	}
	bl = *I(p.Add(a, v(u(l0))+4))
	bm = Fn27316(m, bl, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 304, 4)))
	if at == 0 {
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	bp = *I(p.Add(a, v(u(as))+128))
	base.MemoryCopy(m, bo, bp, at)
A:
	bq = *I(p.Add(a, u(x)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 356, 4)))
	if R == 0 {
		goto e
	}
	if R == 0 {
		goto e
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 236, 4)))
	base.MemoryFill(m, br, i(255), R)
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if az == 0 {
		goto B
	}
	bH = Fn27408(m, az)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto g
	}
B:
	aA = *I(p.Add(a, v(u(l0))+32))
	if aA == 0 {
		goto C
	}
	bJ = Fn27407(m, aA)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto g
	}
C:
	bL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(bL)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	o = *I(p.Add(a, v(u(l0))+8))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	if bM == 0 {
		goto h
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 205, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if bN != 1 {
		goto D
	}
	if aB&1 != 0 {
		goto h
	}
	Fn27324(m, o)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	aC = 1
	U = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 205, 1))) = b(aC)
	bP = *I(p.Add(a, u(U)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bP)), 372, 4))) = 0
	bQ = *I(p.Add(a, v(u(l0))+4))
	bR = Fn27316(m, bQ, U)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR == 0 {
		goto h
	}
	l = aC
f:
	cS = Fn16568(m, c+16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ae = l
p:
	m.G0 = c + 48
	return ae
a:
	return 0
g:
	ae = 1
	goto p
k:
	a1 = *I(p.Add(a, v(u(l0))+28))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 8, 4)))
	cW = m.T0[cV].(func(*base.Module, i) i)(m, a1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dj = Fn7923(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))) = b(cZ)
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	*J(p.Add(a, v(u(l0))+160)) = dj - af + dk
	dl = *J(p.Add(a, v(u(l0))+136))
	*J(p.Add(a, v(u(l0))+136)) = dl + 1
	ae = cW
	goto p
n:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if bh != 0 {
		d = Q
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if ap == 0 {
		goto k
	}
	aq = *I(p.Add(a, v(u(l0))+68))
	w = aq
E:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 8)))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8)))
	if c1 != c2 {
		d = Q
		goto d
	}
	ar = w + 16
	if ar == aq+ap<<4 {
		goto k
	}
	w = ar
	goto E
y:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if am == 0 {
		goto F
	}
	an = *I(p.Add(a, v(u(l0))+68))
	t = an
G:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8))) = c0
	ao = t + 16
	if ao != an+am<<4 {
		t = ao
		goto G
	}
F:
	bg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1707, 1))) = b(bg)
	goto k
z:
	bs = *I(p.Add(a, v(u(d))+4))
	bt = Fn13846(m, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	Fn14698(m, S)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 572, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, S)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if bB != 1 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if y == 0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if au == 0 {
		goto H
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	Fn9018(m, au, bC<<3)
	a = m.M
H:
	bD = Fn16576(m, y)
	a = m.M
	bE = Fn16566(m, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+180))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		goto q
	}
	av = A + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ax = 0
	*I(p.Add(a, u(A))) = ax
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = bG - av
	if aw == ax {
		goto q
	}
	T = aw
I:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, T)
	a = m.M
	if ay != 0 {
		T = ay
		goto I
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = 0
	goto e
l:
	l = 1
	goto f
J:
	de = Fn7923(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))) = b(cR)
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	*J(p.Add(a, v(u(l0))+160)) = de - af + df
	dg = *J(p.Add(a, v(u(l0))+136))
	*J(p.Add(a, v(u(l0))+136)) = dg + 1
	dh = *J(p.Add(a, v(u(l0))+96))
	di = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(l0))+96)) = dh + di
	l = cL
	goto f
b:
	cN = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cO = Fn16568(m, c+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
c:
	aT = *I(p.Add(a, v(u(l0))+8))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 288, 4)))
	if cC != 1 {
		aV = aT
		goto K
	}
	cD = Fn14703(m, aU)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *I(p.Add(a, v(u(l0))+8))
	aV = cF
K:
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 1707, 1))) = b(aW)
	*B(p.Add(a, v(u(c))+16)) = b(aW)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if aX == 0 {
		goto L
	}
	aY = *I(p.Add(a, v(u(l0))+68))
	F = aY
M:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(cG)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 8))) = c9
	aZ = F + 16
	if aZ != aY+aX<<4 {
		F = aZ
		goto M
	}
L:
	da = Fn7923(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	cI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cI)
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, v(u(l0))+112)) = da - af + db
	dc = *J(p.Add(a, v(u(l0))+88))
	*J(p.Add(a, v(u(l0))+88)) = dc + 1
	a0 = *I(p.Add(a, v(u(l0))+28))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 8, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, a0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	goto J
N:
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = aS
	*B(p.Add(a, v(u(g))+177)) = b(aS)
	goto l
h:
	*J(p.Add(a, v(u(c))+8)) = 0
	aH = *I(p.Add(a, v(u(l0))+36))
	if aH == 0 {
		goto r
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 124, 4)))
	if b4 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 9976296
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 4294967296
	q = *I(p.Add(a, v(u(l0))+4))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 1432, 8)))
	b5 = base.B2i32(G&6291456 == 0)
	if b5 == 0 {
		goto O
	}
	C = 0
P:
	*J(p.Add(a, v(u(c))+24)) = 0
	aJ = *I(p.Add(a, v(u(l0))+20))
	aK = aJ * 56
	W = *I(p.Add(a, v(u(l0))+16))
	if aJ == 0 {
		goto Q
	}
	aL = aK
	D = W + 44
R:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 1))))
	if b7 != 1 {
		goto S
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 60, 4))) = c + 24
S:
	aM = aL + -56
	if aM != 0 {
		aL = aM
		D = D + 56
		goto R
	}
Q:
	r = W
T:
	if r == W+aK {
		goto U
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 1))))
	if b9 != 0 {
		goto V
	}
	ca = Fn16567(m, l0, r, c+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto s
	}
	if ca != 0 {
		goto t
	}
V:
	r = r + 56
	goto T
D:
	if aB&1 == 0 {
		aE = o
		goto W
	}
	Fn27324(m, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+8))
	bU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 205, 1))) = b(bU)
	aD = 1
	bV = *I(p.Add(a, u(V)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 372, 4))) = aD
	bW = *I(p.Add(a, v(u(l0))+4))
	bX = Fn27316(m, bW, V)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 0 {
		l = aD
		goto f
	}
	bZ = *I(p.Add(a, v(u(l0))+8))
	aE = bZ
W:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aF = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 468, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i) i)(m, g, aF, aF)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	if b2 != 0 {
		goto N
	}
	aG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = aG
	*B(p.Add(a, v(u(g))+177)) = b(aG)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = 1
	goto h
s:
	cz = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if G&6291456 == 0 {
		goto X
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 6244, 4))) = C
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 6944, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 4, 4)))
	*I(p.Add(a, v(u(ad))+v(k[17]))) = cB
X:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto b
r:
	aP = *I(p.Add(a, v(u(l0))+16))
	cq = *I(p.Add(a, v(u(l0))+20))
	E = aP
Y:
	if E == aP+cq*56 {
		goto c
	}
	cr = Fn16567(m, l0, E, c+8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	aQ = 1
	if cr != 0 {
		l = aQ
		goto f
	}
	ct = *I(p.Add(a, v(u(l0))+8))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 200, 4)))
	if cu != 0 {
		goto Z
	}
	a2 = *J(p.Add(a, v(u(c))+8))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if cv != 1 {
		goto u
	}
	if v(a2) < 2 {
		goto u
	}
	aR = 0
	Fn52178(m, 1242, aR, aR)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	l = aQ
	goto f
O:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6244, 4)))
	*I(p.Add(a, v(u(q))+v(k[18]))) = 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6944, 4)))
	if aI == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(c))+40)) = aI
aa:
	*I(p.Add(a, v(u(q))+v(k[17]))) = c + 36
	C = b6
	goto P
t:
	if G&6291456 == 0 {
		goto l
	}
	ac = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 6244, 4))) = C
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 6944, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4)))
	*I(p.Add(a, v(u(ac))+v(k[17]))) = cp
	goto l
U:
	e = *I(p.Add(a, v(u(l0))+4))
	c3 = *J(p.Add(a, v(u(c))+24))
	X = 0
	K = c3
v:
	aN = *I(p.Add(a, v(u(l0))+16))
	cc = *I(p.Add(a, v(u(l0))+20))
	s = aN
ab:
	if s == aN+cc*56 {
		goto ac
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 1))))
	if cd != 1 {
		goto ad
	}
	ce = Fn16567(m, l0, s, c+24)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto s
	}
	if ce != 0 {
		goto t
	}
ad:
	s = s + 56
	goto ab
i:
	if G&6291456 == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 6244, 4))) = C
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 6944, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 4, 4)))
	*I(p.Add(a, v(u(ab))+v(k[17]))) = cn
	goto c
ae:
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, v(u(l0))+96)) = c5 + ah
	goto i
ac:
	if X&1 != 0 {
		goto m
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6936, 4)))
	if Y != 0 {
		goto af
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6940, 4)))
	*I(p.Add(a, v(u(e))+v(k[19]))) = cg + 1
m:
	ag = *J(p.Add(a, v(u(c))+24))
	if v(K) < v(ag) {
		X = 1
		K = ag
		goto v
	}
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, v(u(l0))+96)) = c4 + ag
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6940, 4)))
	*I(p.Add(a, v(u(e))+v(k[19]))) = ck + -1
	aO = *I(p.Add(a, v(u(e))+v(k[20])))
	if aO == 0 {
		goto i
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if aa == 0 {
		goto i
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(aa))+4)) = cl + -1
	goto i
ag:
	ah = *J(p.Add(a, v(u(c))+24))
	if v(K) < v(ah) {
		X = 0
		K = ah
		goto v
	}
	goto ae
af:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 224, 1))))
	if ch&8 != 0 {
		goto ag
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6940, 4)))
	*I(p.Add(a, v(u(e))+v(k[19]))) = ci + 1
	Z = *I(p.Add(a, u(Y)))
	if Z == 0 {
		goto m
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(Z))+4)) = cj + 1
	goto m
j:
	E = E + 56
	goto Y
u:
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if v(c7) <= v(a2) {
		goto c
	}
	goto j
Z:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if cx != 1 {
		goto ah
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if cy != 0 {
		goto j
	}
	goto c
ah:
	c6 = *J(p.Add(a, v(u(c))+8))
	if c6 == 0 {
		goto c
	}
	goto j
	goto j
}
func Fn18322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, ap, c, O, g, aq, d, ar, as, at, au, av, aw, ax, ay, az i
	var aA, P, aB, aC, w, aD, aE, Q, aF, aG, x, aH, aI, aJ, aK, n i
	var aL, e, aM, aN, aO, aP, aQ, aR, f, aS, aT, y, R, aU, z, T i
	var h, U, A, aV, aW, aX, V, l, aY, C, D, aZ, a0, E, W, r i
	var X, F, Y, G, a1, H, K, a2, L, N, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, o, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var s, bo, Z, bp, aa, bq, br, bs, bt, bu, bv, bw, ab, bx, by, bz i
	var bA, ac, bB, ad, ae, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var af, b3, b4, b5, b6, ag, b7, ah, ai, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aj, cs, ct i
	var ak, cu, cv, cw, cx, cy, cz, cA, t, al, cB, cC, cD, cE, cF, cG i
	var cH, cI, cJ, cK, am, cL, cM, an, cN i
	var ao, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ j
	_, _, _, _, _, _, _, _, _, _, _ = a5, a8, bi, bo, bq, bD, b1, b9, co, cG, cI
	q = 0
	ap = m.G0
	c = ap - 240
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 1))) = b(q)
	*I(p.Add(a, v(u(c))+228)) = q
	O = 15060140
	*I(p.Add(a, v(u(c))+224)) = O
	ao = 0
	*J(p.Add(a, v(u(c))+216)) = ao
	*B(p.Add(a, v(u(c))+212)) = b(q)
	*I(p.Add(a, v(u(c))+208)) = q
	*I(p.Add(a, v(u(c))+204)) = O
	*J(p.Add(a, v(u(c))+196)) = ao
	g = Fn9646(m, c+40, 9359917)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	d = Fn12430(m, c+56, g, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aw {
		goto o
	}
	ax = *I(p.Add(a, u(g)))
	ay = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
o:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(az)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 144, 4)))
	w = m.T0[aC].(func(*base.Module, i, i) i)(m, P, c+216)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	x = m.T0[aG].(func(*base.Module, i, i) i)(m, Q, c+196)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if w == 0 {
		goto p
	}
	if x != 0 {
		goto q
	}
p:
	aI = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aI)
	t = 0
f:
	al = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = al
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(al+-12)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cB)), 0, 4))) = cC
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cD {
		goto r
	}
	cE = *I(p.Add(a, v(u(d))+36))
	cF = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
r:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	cG = Fn8423(m, d+8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	cI = Fn8075(m, d+56)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	cK = i(*B(p.Add(a, v(u(c))+212)))
	if cK != 1 {
		goto s
	}
	am = 0
	*I(p.Add(a, v(u(c))+208)) = am
	*B(p.Add(a, v(u(c))+212)) = b(am)
	cL = *I(p.Add(a, v(u(c))+196))
	Fn9058(m, cL)
	a = m.M
s:
	cM = i(*B(p.Add(a, v(u(c))+232)))
	if cM != 1 {
		goto t
	}
	an = 0
	*I(p.Add(a, v(u(c))+228)) = an
	*B(p.Add(a, v(u(c))+232)) = b(an)
	cN = *I(p.Add(a, v(u(c))+216))
	Fn9058(m, cN)
	a = m.M
t:
	m.G0 = c + 240
	return t
u:
	cv = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < cv {
		goto v
	}
	cw = *I(p.Add(a, v(u(c))+28))
	cx = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
v:
	cy = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < cy {
		t = l1
		goto f
	}
	cz = *I(p.Add(a, v(u(c))+40))
	cA = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cz, cA&2147483647)
	a = m.M
	t = l1
	goto f
e:
	cq = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 1))))
	if cr != 1 {
		goto w
	}
	aj = 0
	*I(p.Add(a, v(u(c))+208)) = aj
	*B(p.Add(a, v(u(c))+212)) = b(aj)
	cs = *I(p.Add(a, v(u(c))+196))
	Fn9058(m, cs)
	a = m.M
w:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 1))))
	if ct != 1 {
		goto x
	}
	ak = 0
	*I(p.Add(a, v(u(c))+228)) = ak
	*B(p.Add(a, v(u(c))+232)) = b(ak)
	cu = *I(p.Add(a, v(u(c))+216))
	Fn9058(m, cu)
	a = m.M
x:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
c:
	return 0
n:
	as = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < at {
		goto y
	}
	au = *I(p.Add(a, u(g)))
	av = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto e
b:
	cn = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = Fn15421(m, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto e
	}
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto e
q:
	aJ = Fn11009(m, w)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	n = Fn11138(m, c+40, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	e = Fn46546(m, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto z
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aQ {
		goto A
	}
	aR = *I(p.Add(a, u(n)))
	Fn9058(m, aR)
	a = m.M
A:
	if e != 0 {
		goto B
	}
	f = Fn9626(m, c+40)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = 0
	R = Fn64572(m, aT, 65536, y, y)
	a = m.M
	if R == y {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 2
C:
	aU = *I(p.Add(a, u(f)))
	z = 0
	T = Fn64572(m, aU, 2, z, z)
	a = m.M
	if T == z {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 13320
D:
	h = 0
E:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[21]))), 0, 1))))
	if U == 47 {
		goto h
	}
	if U == 92 {
		goto h
	}
	h = h + -1
	goto E
z:
	aN = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aO {
		goto F
	}
	aP = *I(p.Add(a, u(n)))
	Fn9058(m, aP)
	a = m.M
F:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto b
a:
	cj = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto G
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 64, 4)))
	m.T0[cl].(func(*base.Module, i))(m, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
G:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto b
H:
	b1 = Fn9629(m, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	af = d + 4
	Fn15195(m, c+40, af, c+28)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = i(*S(p.Add(a, v(u(c))+51)))
	b5 = *I(p.Add(a, v(u(c))+40))
	Fn15195(m, c+28, af, c+16)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto i
	}
	if b4 < 0 {
		goto I
	}
	ag = c + 40
J:
	b7 = *I(p.Add(a, v(u(c))+32))
	ah = i(*S(p.Add(a, v(u(c))+39)))
	if ah < 0 {
		goto K
	}
	ai = ah
L:
	b8 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b9 = Fn28756(m, l1, ag, ai, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto M
	}
	goto u
B:
	ba = Fn11009(m, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn11009(m, x)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn9478(m, bc)
	a = m.M
	o = Fn18321(m, c+40, ba, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 44, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, e, o)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	bk = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 48, 4)))
	m.T0[bl].(func(*base.Module, i, i))(m, c+28, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+28))
	s = i(*S(p.Add(a, v(u(c))+39)))
	bo = base.B2i32(s < 0)
	if s < 0 {
		goto N
	}
	Z = c + 28
O:
	bp = *I(p.Add(a, v(u(c))+32))
	if s < 0 {
		goto P
	}
	aa = s
Q:
	bq = Fn9639(m, d, Z, aa)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto R
	}
	bv = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bv {
		goto S
	}
	bw = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bw)
	a = m.M
S:
	ab = d + 4
	Fn15195(m, c+28, ab, c+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	by = i(*S(p.Add(a, v(u(c))+39)))
	bz = *I(p.Add(a, v(u(c))+28))
	Fn15195(m, c+16, ab, c+239)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto j
	}
	if by < 0 {
		goto T
	}
	ac = c + 28
U:
	bB = *I(p.Add(a, v(u(c))+20))
	ad = i(*S(p.Add(a, v(u(c))+27)))
	if ad < 0 {
		goto V
	}
	ae = ad
W:
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bD = Fn28756(m, l1, ac, ae, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto X
	}
	bQ = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bQ {
		goto Y
	}
	bR = *I(p.Add(a, v(u(c))+16))
	bS = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
Y:
	bT = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bT {
		goto Z
	}
	bU = *I(p.Add(a, v(u(c))+28))
	bV = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
Z:
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bW {
		goto aa
	}
	bX = *I(p.Add(a, u(o)))
	Fn9058(m, bX)
	a = m.M
aa:
	bY = *I(p.Add(a, u(e)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 64, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	t = l1
	goto f
h:
	A = 0
	if h != -9 {
		l = A
		goto g
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[22]))), 0, 1))))
	if aV != 112 {
		l = A
		goto g
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[23]))), 0, 1))))
	if aW != 108 {
		l = A
		goto g
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[24]))), 0, 1))))
	if aX == 95 {
		goto ab
	}
	V = 0
ac:
	l = V
g:
	if l == 0 {
		goto k
	}
	aY = *I(p.Add(a, u(f)))
	C = 0
	D = Fn64572(m, aY, 512, C, C)
	a = m.M
	if D == C {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = l
	aZ = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = aZ
k:
	a0 = *I(p.Add(a, u(f)))
	E = 0
	W = Fn64572(m, a0, 128, E, E)
	a = m.M
	if W == E {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 5255
ad:
	r = 32
ae:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[25]))), 0, 1))))
	if X == 47 {
		goto l
	}
	if X == 92 {
		goto l
	}
	F = -1
	Y = r + F
	if Y != F {
		r = Y
		goto ae
	}
	G = F
af:
	a1 = *I(p.Add(a, u(f)))
	H = 0
	K = Fn64572(m, a1, 64, H, H)
	a = m.M
	if K == H {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 31 - G
	*I(p.Add(a, u(K))) = G + 517836
ag:
	a2 = *I(p.Add(a, u(f)))
	L = 0
	N = Fn64572(m, a2, 256, L, L)
	a = m.M
	if N == L {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 7
	*I(p.Add(a, u(N))) = 203116
ah:
	a3 = Fn11009(m, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto m
	}
	*I(p.Add(a, u(c))) = a3
	a5 = Fn9627(m, f, 13320, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto m
	}
	goto H
ab:
	V = 305676
	goto ac
m:
	a7 = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn9629(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
l:
	G = r
	goto af
d:
	bN = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bO {
		goto ai
	}
	bP = *I(p.Add(a, u(o)))
	Fn9058(m, bP)
	a = m.M
ai:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto a
R:
	bs = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < bt {
		goto aj
	}
	bu = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bu)
	a = m.M
aj:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto d
N:
	Z = bn
	goto O
P:
	aa = bp
	goto Q
j:
	bJ = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < bK {
		goto ak
	}
	bL = *I(p.Add(a, v(u(c))+28))
	bM = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto d
X:
	bF = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bG {
		goto al
	}
	bH = *I(p.Add(a, v(u(c))+16))
	bI = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto j
T:
	ac = bz
	goto U
V:
	ae = bB
	goto W
i:
	cf = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < cg {
		goto am
	}
	ch = *I(p.Add(a, v(u(c))+40))
	ci = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
M:
	cb = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < cc {
		goto an
	}
	cd = *I(p.Add(a, v(u(c))+28))
	ce = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
an:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto i
I:
	ag = b5
	goto J
K:
	ai = b7
	goto L
	goto c
}
func Fn22968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var W u
	a := m.M
	var bc, c, bd, z, be, am, bf, bg, bh, bi, bj, an, bk, bl, bm, bn i
	var bo, bp, A, bq, ao, br, bs, bt, bu, bv, ap, bw, bx, by, bz, bA i
	var bB, aq, bC, bD, bE, ar, bF, f, as, C, bG, at, bH, bI, au, bJ i
	var bK, D, bL, bM, bN, av, bO, d, aw, E, bP, ax, bQ, bR, bS, X i
	var l, F, e, bT, bU, G, bV, H, ay, az, bW, Y, n, bX, Z, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, aA, aB, x, b8, aC, aa, aD i
	var ab, b9, ca, cb, aE, cc, cd, ce, cf, cg, ch, ac, ci, aF, cj, ck i
	var K, cl, aG, cm, cn, L, co, cp, aH, cq, cr, aI, cs, ct, ad, N i
	var O, g, cu, cv, P, cw, Q, aJ, aK, ae, aL, cx, aM, aN, o, cy i
	var t, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, aO, cJ, aP, af, aQ i
	var aR, cK, aS, cL, cM, cN, aT, aU, aV, h, k, cO, cP, ag, cQ, cR i
	var R, cS, T, cT, aW, ah, ai, cU, cV, cW, aX, cX, cY, cZ, w, aY i
	var y, c0, aZ, aj, a0, ak, c1, c2, c3, a1, c4, c5, c6, c7, c8, c9 i
	var da, db, a2, dc, dd, de, al, df, a3, dg, dh, q, r, di, a4, dj i
	var dk, V, dl, a5, dm, dn, do, a6, dp, dq, a7, dr, ds, s i
	var dt, a8, a9, du, ba, bb, dv, dw, dx, dy, dz, dA, dB, dC j
	_, _, _, _, _, _, _, _ = bW, ca, cx, cM, cS, cV, cZ, c2
	bc = m.G0
	c = bc - 64
	m.G0 = c
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch bd {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
	}
	Fn52199(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 64
	return s
j:
	dl = *I(p.Add(a, v(u(c))+48))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	if a5 == 0 {
		goto D
	}
	dm = *I(p.Add(a, v(u(c))+36))
	m.T0[a5].(func(*base.Module, i))(m, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto E
	}
D:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if a6 == 0 {
		goto F
	}
	m.T0[a6].(func(*base.Module, i))(m, O)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto G
	}
F:
	a7 = *I(p.Add(a, v(u(f))+4))
	if a7 == 0 {
		s = V
		goto b
	}
	m.T0[a7].(func(*base.Module, i))(m, N)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto H
	}
	s = V
	goto b
c:
	di = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if a4 == 0 {
		goto I
	}
	m.T0[a4].(func(*base.Module, i))(m, r)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto J
	}
I:
	{
		m.ExcTag = u(di)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
a:
	return 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 10273228
	*I(p.Add(a, v(u(c))+44)) = 13550
	g = Fn9012(m, 32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		al = f
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = bE
	*I(p.Add(a, v(u(g))+20)) = bF
	*I(p.Add(a, v(u(g))+16)) = O
	*I(p.Add(a, v(u(g))+12)) = l4
	*I(p.Add(a, v(u(g))+8)) = l3
	*I(p.Add(a, v(u(g))+4)) = l1
	*I(p.Add(a, u(g))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = f
	*I(p.Add(a, v(u(c))+36)) = g
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if cv != 0 {
		goto K
	}
	P = f
L:
	cw = m.G1
	Q = cw + 392
	if l1 != 0 {
		goto M
	}
	aL = l6 | l5
N:
	aM = 0
	aN = aL
O:
	o = Fn9646(m, c+52, l0+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto d
	}
	t = Fn22972(m, o)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto P
	}
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cE {
		goto Q
	}
	cF = *I(p.Add(a, u(o)))
	cG = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
Q:
	if t != 0 {
		goto R
	}
	w = 0
g:
	if aM == 0 {
		goto S
	}
	aY = 17820816
T:
	W++
	if W&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aZ = 0
	aj = y & 2147483647
	if aj == 1 {
		goto U
	}
	a0 = y + -1
V:
	if aj == 2147483647 {
		goto W
	}
	ak = a0
X:
	c1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aY, i(0), 4))), base.Ui32(y), base.Ui32(ak)))
	if y != c1 {
		goto T
	}
	if ak != 0 {
		goto l
	}
	if c0 != 0 {
		goto Y
	}
	if -1 < y {
		goto l
	}
Y:
	c2 = Fn9368(m, aY, aj)
	a = m.M
l:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = c3 + -1
Z:
	if w != 0 {
		goto aa
	}
	a1 = 1
	if l3 != 0 {
		V = a1
		goto j
	}
	c4 = Fn22967(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = c4
	Fn52178(m, 1193, 0, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto d
	}
	V = a1
	goto j
r:
	N = ad
	O = ad
	goto q
m:
	Fn22973(m, e)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto ab
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if aH == 0 {
		goto ac
	}
	m.T0[aH].(func(*base.Module, i))(m, F)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto ad
	}
ac:
	aI = *I(p.Add(a, v(u(d))+4))
	if aI == 0 {
		s = L
		goto b
	}
	m.T0[aI].(func(*base.Module, i))(m, l)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto ae
	}
	s = L
	goto b
n:
	cl = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aG == 0 {
		goto af
	}
	m.T0[aG].(func(*base.Module, i))(m, K)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto ag
	}
af:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto a
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10273456
	*I(p.Add(a, v(u(c))+28)) = 13549
	e = Fn9012(m, 32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		ac = d
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = bN
	*I(p.Add(a, v(u(e))+20)) = bO
	*I(p.Add(a, v(u(e))+16)) = F
	*I(p.Add(a, v(u(e))+12)) = l4
	*I(p.Add(a, v(u(e))+8)) = l3
	*I(p.Add(a, v(u(e))+4)) = l1
	*I(p.Add(a, u(e))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+20)) = e
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if bU != 0 {
		goto ah
	}
	G = d
ai:
	bV = m.G1
	H = bV + 392
	ay = 0
	if l1 == 0 {
		Y = ay
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(H))) = az + 1
	if az|(l6|l5) != 0 {
		Y = ay
		goto t
	}
	bW = Fn9559(m, 17820816, 0)
	a = m.M
	Y = 1
t:
	n = Fn9646(m, c+52, l0+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	Z = Fn22972(m, n)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto aj
	}
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < b3 {
		goto ak
	}
	b4 = *I(p.Add(a, u(n)))
	b5 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, b4, b5&2147483647)
	a = m.M
ak:
	if Z != 0 {
		goto al
	}
	aA = 1
am:
	if Y == 0 {
		goto an
	}
	aB = 17820816
ao:
	W++
	if W&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aC = 0
	aa = x & 2147483647
	if aa == 1 {
		goto ap
	}
	aD = x + -1
aq:
	if aa == 2147483647 {
		goto ar
	}
	ab = aD
as:
	b9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aB, i(0), 4))), base.Ui32(x), base.Ui32(ab)))
	if x != b9 {
		goto ao
	}
	if ab != 0 {
		goto p
	}
	if b8 != 0 {
		goto at
	}
	if -1 < x {
		goto p
	}
at:
	ca = Fn9368(m, aB, aa)
	a = m.M
p:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(H))) = cb + -1
au:
	if Z != 0 {
		L = aA
		goto m
	}
	aE = 1
	if l3 != 0 {
		L = aE
		goto m
	}
	cc = Fn22967(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = cc
	Fn52178(m, 1193, 0, c+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto e
	}
	L = aE
	goto m
u:
	l = X
	F = X
	goto s
av:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	av = *I(p.Add(a, u(l2)))
	bO = *I(p.Add(a, v(u(l2))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aw == 0 {
		X = av
		goto u
	}
	E = m.T0[aw].(func(*base.Module, i) i)(m, av)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ax = *I(p.Add(a, u(d)))
	if ax == 0 {
		X = E
		goto u
	}
	bQ = m.T0[ax].(func(*base.Module, i) i)(m, E)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		K = E
		goto n
	}
	l = E
	F = bQ
	goto s
f:
	s = 0
	goto b
h:
	bL = *I(p.Add(a, v(u(l2))+8))
	m.T0[bL].(func(*base.Module, i, i, i))(m, l2, l0, D)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto f
C:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if au == 0 {
		goto av
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 1))))
	if bK != 0 {
		goto f
	}
	D = au
	goto h
B:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if aq == 0 {
		goto aw
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 8, 1))))
	if bD == 0 {
		D = aq
		goto h
	}
	goto f
A:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	bq = i(*B(p.Add(a, v(u(l0))+12)))
	if bq != 0 {
		goto v
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	du = j(*U(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4))))
	if ao&66560 != 0 {
		bb = 1099511627776
		goto ax
	}
	br = *I(p.Add(a, v(u(A))+32))
	if br == 1 {
		goto ay
	}
	ba = 0
az:
	bb = ba
ax:
	*J(p.Add(a, v(u(l0))+4)) = bb | base.I64_extend_i32_u(i(u(ao)>>17)&1)<<32 | du
	bs = 1
	*B(p.Add(a, v(u(l0))+12)) = b(bs)
	bt = i(*B(p.Add(a, v(u(A))+30)))
	if bt&2 == 0 {
		goto v
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 1493, 1))) = b(bv)
v:
	ap = 1
	if l4 == ap {
		goto aA
	}
	bw = *I(p.Add(a, v(u(l0))+240))
	bx = Fn22970(m, bw, l1, base.B2i32(l3 == 1))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		s = ap
		goto b
	}
aA:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 1))))
	if bA != 0 {
		goto f
	}
	bB = *I(p.Add(a, v(u(l0))+240))
	D = bB
	goto h
z:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	be = i(*B(p.Add(a, v(u(l0))+12)))
	if be != 0 {
		goto w
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	dt = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4))))
	if am&66560 != 0 {
		a9 = 1099511627776
		goto aB
	}
	bf = *I(p.Add(a, v(u(z))+32))
	if bf == 1 {
		goto aC
	}
	a8 = 0
aD:
	a9 = a8
aB:
	*J(p.Add(a, v(u(l0))+4)) = a9 | base.I64_extend_i32_u(i(u(am)>>17)&1)<<32 | dt
	bg = 1
	*B(p.Add(a, v(u(l0))+12)) = b(bg)
	bh = i(*B(p.Add(a, v(u(z))+30)))
	if bh&2 == 0 {
		goto w
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 1493, 1))) = b(bj)
w:
	an = 1
	if l4 == an {
		goto aE
	}
	bk = *I(p.Add(a, v(u(l0))+16))
	bl = Fn22970(m, bk, l1, base.B2i32(l3 == 1))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		s = an
		goto b
	}
aE:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 1))))
	if bo != 0 {
		goto f
	}
	bp = *I(p.Add(a, v(u(l0))+16))
	D = bp
	goto h
aC:
	a8 = 1099511627776
	goto aD
ay:
	ba = 1099511627776
	goto az
aw:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ar = *I(p.Add(a, u(l2)))
	bF = *I(p.Add(a, v(u(l2))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if as == 0 {
		ad = ar
		goto r
	}
	C = m.T0[as].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = *I(p.Add(a, u(f)))
	if at == 0 {
		ad = C
		goto r
	}
	bH = m.T0[at].(func(*base.Module, i) i)(m, C)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		N = C
		O = bH
		goto q
	}
	q = f
	r = C
	goto c
o:
	ci = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if aF == 0 {
		goto aF
	}
	m.T0[aF].(func(*base.Module, i))(m, F)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto aG
	}
aF:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	K = l
	goto n
ah:
	G = 9916788
	goto ai
e:
	cf = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn22973(m, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto aH
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	ac = G
	goto o
aj:
	bZ = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < b0 {
		goto aI
	}
	b1 = *I(p.Add(a, u(n)))
	b2 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
aI:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto e
al:
	b6 = Fn22971(m, c+20, Z)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	aA = b6
	goto am
an:
	if l1 == 0 {
		goto au
	}
	goto p
ap:
	aD = aC
	goto aq
ar:
	ab = aC
	goto as
aH:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		ac = G
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		K = l
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		q = d
		r = K
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		q = d
		r = l
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		q = d
		r = l
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		q = d
		r = l
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	V = c8
	goto j
k:
	df = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if a3 == 0 {
		goto aK
	}
	m.T0[a3].(func(*base.Module, i))(m, O)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto aL
	}
aK:
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	q = f
	r = N
	goto c
K:
	P = 9916788
	goto L
d:
	da = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 4, 4)))
	if a2 == 0 {
		goto aM
	}
	dc = *I(p.Add(a, v(u(c))+36))
	m.T0[a2].(func(*base.Module, i))(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto aN
	}
aM:
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	al = P
	goto k
aO:
	cx = Fn9559(m, 17820816, 0)
	a = m.M
	aM = aJ
	aN = ae
	goto O
M:
	aJ = 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = aK + aJ
	ae = l6 | l5
	if aK|ae == 0 {
		goto aO
	}
	aL = ae
	goto N
P:
	cA = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cB {
		goto aP
	}
	cC = *I(p.Add(a, u(o)))
	cD = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
aP:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto d
R:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 12, 4)))
	aO = m.T0[cI].(func(*base.Module, i) i)(m, t)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 964, 4)))
	if aP == 0 {
		w = t
		goto g
	}
	af = 0
	if l1 == af {
		aT = af
		goto x
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	if aN != 0 {
		aT = aQ
		goto x
	}
	aR = 17906692
	cK = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if cK&15 != 0 {
		goto aQ
	}
	aS = 0
	cL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aR, i(4), 4))), base.Ui32(aS), base.Ui32(i(10))))
	if cL == aS {
		goto aR
	}
aQ:
	cM = Fn9547(m, aR, 0)
	a = m.M
aR:
	cN = *I(p.Add(a, v(u(aO))+964))
	aU = cN
	aV = 1
	h = aQ
aS:
	k = Fn26318(m, h, aU)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto d
	}
	if k != 0 {
		goto aT
	}
	ag = 0
aU:
	if k == 0 {
		goto i
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if cQ == 0 {
		goto i
	}
	if h == 0 {
		goto y
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 244, 4)))
	R = *I(p.Add(a, v(u(h))+240))
	cS = base.B2i32(R < 0)
	if R < 0 {
		goto aV
	}
	T = h + 244
aW:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 248, 4)))
	if R < 0 {
		goto aX
	}
	aW = R
aY:
	ah = aW << 2
aZ:
	if u(T+ah) < u(T) {
		goto y
	}
	ai = ah + -4
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ai+T)), 0, 4)))
	if k != cU {
		ah = ai
		goto aZ
	}
	cV = Fn26324(m, h+236, ai>>2)
	a = m.M
y:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	aX = cW + -1
	*I(p.Add(a, v(u(k))+20)) = aX
	cX = *I(p.Add(a, v(u(k))+16))
	if cX != 2 {
		goto i
	}
	if aX != 0 {
		goto i
	}
	cY = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(cY)
i:
	if aV == 0 {
		w = ag
		goto g
	}
	cZ = Fn9550(m, 17906692)
	a = m.M
	w = ag
	goto g
x:
	if l6 != 0 {
		w = t
		goto g
	}
	aU = aP
	aV = af
	h = aT
	goto aS
aT:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ag = cP << 28 >> 31 & t
	goto aU
aV:
	T = cR
	goto aW
aX:
	aW = cT
	goto aY
S:
	if l1 == 0 {
		goto Z
	}
	goto l
U:
	a0 = aZ
	goto V
W:
	ak = aZ
	goto X
aa:
	c7 = *I(p.Add(a, v(u(c))+44))
	c8 = m.T0[c7].(func(*base.Module, i, i) i)(m, c+36, w)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto d
	}
	goto aJ
aN:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		al = P
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		q = f
		r = N
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) {
	a := m.M
	var a5, c, d, o, ac, ad, a6, a7, q, a8, r, a9, ae, ba, bb, bc i
	var bd, be, af, f, bf, g, e, bg, bh, G, H, bi, bj, K, ag, bk i
	var bl, L, ah, bm, N, bn, ai, bo, bp, O, s, aj, t, bq, br, w i
	var bs, P, bt, ak, al, am, x, Q, bu, an, bv, bw, ao, R, bx, ap i
	var by, bz, bA, bB, y, bC, aq, bD, ar, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, as, T, h, l, at, au, bP, av, z, U, aw, bQ i
	var bR, bS, ax, ay, V, W, A, az, aA, aB, bT, aC, aD, aE, aF, aG i
	var bU, aH, bV, bW, bX, bY, aI, aJ, aK, aL, X, aM, bZ, b0, b1, b2 i
	var Y, b3, aN, C, b4, b5, D, b6, aO, b7, aP, b8, b9, Z, ca, cb i
	var cc, cd, ce, aa, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq i
	var cr, cs, ct, cu, cv, aQ, aR, cw, E, F, ab, n, cx, cy, cz, cA i
	var aS, aT, aU, aV, cB, cC, aW, aX, aY, aZ, cD, cE, cF, cG, cH, cI i
	var cJ, cK, a0, a1, a2, cL, cM, cN i
	var a3, cO, cP, cQ, cR, cS, cT, a4, cU, cV, cW, cX, cY, cZ, c0, c1 j
	var c2, c3, c4, c5, c6, c7 j
	_, _, _, _, _, _, _, _ = bo, bs, bv, bC, bG, b6, ci, cy
	a5 = m.G0
	c = a5 - 256
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 300, 4)))
	if l12 != 0 {
		f = 1
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if ac == ad {
		goto m
	}
	a6 = *I(p.Add(a, u(o)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = ac
n:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+a7<<2+i(u(q)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(a8+q&255<<2)), 0, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 1))))
	if a9 != 1 {
		goto o
	}
	ae = 1
	ba = i(*B(p.Add(a, v(u(r))+98)))
	switch ba + -252 {
	case 0, 3:
		f = ae
		goto f
	default:
	}
	bb = *I(p.Add(a, v(u(r))+80))
	bc = *I(p.Add(a, v(u(r))+44))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 88, 4)))
	be = base.I32_div_u_s(bb, bd)
	if 512 < u(be) {
		f = ae
		goto f
	}
o:
	af = q + 1
	if ad != af {
		q = af
		goto n
	}
m:
	f = 0
f:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	e = Fn19156(m, bf, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *I(p.Add(a, v(u(l1))+12))
	G = *I(p.Add(a, v(u(d))+520))
	H = Fn19156(m, bh, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *I(p.Add(a, v(u(l1))+12))
	K = *I(p.Add(a, v(u(d))+520))
	ag = Fn19156(m, bj, K)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, v(u(l1))+12))
	L = *I(p.Add(a, v(u(d))+520))
	ah = Fn19156(m, bl, L)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if N == 0 {
		goto g
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if bn == 0 {
		goto g
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 244, 4)))
	if ai == 0 {
		goto g
	}
	bo = Fn9639(m, ai+56, 9359890, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
g:
	O = d + 512
	a3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = a3
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = s
	aj = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aj)), 0, 8))) = a3
	t = -1
	bq = base.B2i32(l7 != t)
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 8, 4)))
	w = *I(p.Add(a, v(u(l13))+4))
	bs = base.B2i32(w < s)
	if w < s {
		goto p
	}
	P = l13 + aj
q:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 12, 4)))
	if w < s {
		goto r
	}
	ak = w
s:
	if l7 != t {
		goto t
	}
	al = -1
u:
	if l7 != t {
		goto v
	}
	am = l6
w:
	x = P
x:
	if x != P+ak<<2 {
		goto y
	}
	Q = *I(p.Add(a, v(u(l1))+v(k[20])))
	if Q == 0 {
		goto h
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if bu == 0 {
		goto h
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 244, 4)))
	if an == 0 {
		goto h
	}
	bv = Fn9639(m, an+56, 9359890, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	m.G0 = c + 256
	return
b:
	return
p:
	P = br
	goto q
r:
	ak = bt
	goto s
t:
	al = l6
	goto u
v:
	am = l7
	goto w
a:
	cL = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < cM {
		goto z
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9058(m, cN)
	a = m.M
z:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto b
y:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	R = *I(p.Add(a, v(u(l1))+v(k[20])))
	if R == 0 {
		goto c
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if bx == 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 244, 4)))
	if ap == 0 {
		goto c
	}
	by = Fn9639(m, ap+56, 1520324, 35)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn25814(m, c+244, ao, l8, 9359917)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 255, 1))))
	bC = base.B2i32(y < 0)
	if y < 0 {
		goto A
	}
	aq = c + 244
B:
	bD = *I(p.Add(a, v(u(c))+248))
	if y < 0 {
		goto C
	}
	ar = y
D:
	bE = Fn9639(m, by, aq, ar)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto i
	}
	bG = Fn9639(m, bE, 9359890, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto i
	}
	bM = i(*S(p.Add(a, v(u(c))+255)))
	if -1 < bM {
		goto c
	}
	bN = *I(p.Add(a, v(u(c))+244))
	bO = *I(p.Add(a, v(u(c))+252))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
c:
	as = *I(p.Add(a, v(u(d))+520))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = as
	T = 1
	h = ao
	l = 0
	at = as
E:
	if u(l) < u(at) {
		goto F
	}
	if l5&bq|base.B2i32(l7&l6 == t) != 0 {
		V = -1
		goto j
	}
	*I(p.Add(a, v(u(c))+228)) = g
	*I(p.Add(a, v(u(c))+224)) = e
	*I(p.Add(a, v(u(c))+220)) = K
	*I(p.Add(a, v(u(c))+216)) = ag
	*I(p.Add(a, v(u(c))+212)) = G
	*I(p.Add(a, v(u(c))+208)) = H
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(c))+232)) = cP
	cQ = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(c))+112)) = cQ
	cR = *J(p.Add(a, v(u(c))+224))
	*J(p.Add(a, v(u(c))+104)) = cR
	cS = *J(p.Add(a, v(u(c))+216))
	*J(p.Add(a, v(u(c))+96)) = cS
	cT = *J(p.Add(a, v(u(c))+208))
	*J(p.Add(a, v(u(c))+88)) = cT
	au = Fn25821(m, d, l3, c+112, l9, c+104, c+96, am, al, c+88)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(d))+520))
	if av == 0 {
		V = au
		goto j
	}
	z = e
	U = H
	aw = av
G:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	bS = bQ | bR
	*B(p.Add(a, u(z))) = b(bS)
	ax = 1
	ay = aw + -1
	if ay != 0 {
		z = z + ax
		U = U + ax
		aw = ay
		goto G
	}
	V = au
j:
	W = h
	A = V
H:
	az = *I(p.Add(a, v(u(c))+240))
	if az <= 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+196)) = g
	*I(p.Add(a, v(u(c))+192)) = e
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = ag
	*I(p.Add(a, v(u(c))+180)) = L
	*I(p.Add(a, v(u(c))+176)) = ah
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(c))+200)) = a4
	cU = *J(p.Add(a, v(u(c))+200))
	*J(p.Add(a, v(u(c))+80)) = cU
	cV = *J(p.Add(a, v(u(c))+192))
	*J(p.Add(a, v(u(c))+72)) = cV
	cW = *J(p.Add(a, v(u(c))+184))
	*J(p.Add(a, v(u(c))+64)) = cW
	cX = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+56)) = cX
	aA = -1
	aB = Fn25821(m, d, l3, c+80, l9, c+72, c+64, aA, aA, c+56)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aB == -1 {
		goto I
	}
	aD = ah
	aE = aB
	aF = L
	aG = A
J:
	*J(p.Add(a, v(u(c))+160)) = a4
	*I(p.Add(a, v(u(c))+156)) = g
	*I(p.Add(a, v(u(c))+152)) = e
	*J(p.Add(a, v(u(c))+168)) = base.I64_extend_i32_u(aF)<<32 | base.I64_extend_i32_u(aD)
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 4, 4)))
	aH = bU + aE*24
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	bW = *I(p.Add(a, u(aH)))
	cY = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+48)) = cY
	cZ = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(c))+40)) = cZ
	c0 = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(c))+32)) = c0
	bX = Fn25822(m, l1, d, W, bW, bV, l3, c+48, c+40, l11, f, -1, c+32, c+240)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	W = bX
	A = aG
	goto H
i:
	bI = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 255, 1))))
	if -1 < bJ {
		goto K
	}
	bK = *I(p.Add(a, v(u(c))+244))
	bL = *I(p.Add(a, v(u(c))+252))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
A:
	aq = bB
	goto B
C:
	ar = bD
	goto D
k:
	E = 1
	F = W
	ab = az
	n = 0
L:
	cx = *I(p.Add(a, v(u(d))+520))
	if u(cx) <= u(n) {
		goto M
	}
	if 0 < ab {
		goto N
	}
M:
	*J(p.Add(a, v(u(c))+120)) = 0
	c2 = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+24)) = c2
	cy = Fn25784(m, l2, F, l0, c+24, 9359917)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	x = x + 4
	goto x
F:
	aI = O
	aJ = T
O:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aL = aJ + -1
	if aL != 0 {
		aI = aK
		aJ = aL
		goto O
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 308, 4)))
	if aM == -1 {
		goto l
	}
	bZ = i(*B(p.Add(a, v(u(d))+384)))
	if bZ != 0 {
		goto l
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	b1 = Fn25818(m, l3, b0, aM)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto P
	}
l:
	Y = *I(p.Add(a, v(u(l1))+v(k[20])))
	if Y == 0 {
		goto d
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if b3 == 0 {
		goto d
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 244, 4)))
	if aN == 0 {
		goto d
	}
	C = Fn9646(m, c+244, 1511124)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 255, 1))))
	b6 = base.B2i32(D < 0)
	if D < 0 {
		goto Q
	}
	aO = C
R:
	b7 = *I(p.Add(a, v(u(c))+248))
	if D < 0 {
		goto S
	}
	aP = D
T:
	b8 = Fn9639(m, aN+56, aO, aP)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	Z = *I(p.Add(a, v(u(X))+20))
	if Z != 0 {
		goto U
	}
	aa = 1016807
V:
	cf = Fn9478(m, aa)
	a = m.M
	cg = Fn9639(m, b8, aa, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	ci = Fn9639(m, cg, 1570219, 31)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	cp = i(*S(p.Add(a, v(u(c))+255)))
	if -1 < cp {
		goto d
	}
	cq = *I(p.Add(a, u(C)))
	cr = *I(p.Add(a, v(u(c))+252))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
d:
	cs = Fn25823(m, l1, h, X, d, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 1))) = b(cu)
	cv = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = cv + -1
	aQ = cs
W:
	aR = 1
	cw = *I(p.Add(a, v(u(d))+520))
	T = T + aR
	h = aQ
	l = l + aR
	at = cw
	goto E
I:
	aC = -1
	if A == aC {
		goto k
	}
	aD = H
	aE = A
	aF = G
	aG = aC
	goto J
P:
	co = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 1))) = b(co)
	aQ = h
	goto W
e:
	ck = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 255, 1))))
	if -1 < cl {
		goto X
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cn = *I(p.Add(a, v(u(c))+252))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
Q:
	aO = b5
	goto R
S:
	aP = b7
	goto T
U:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 144, 4)))
	cc = m.T0[cb].(func(*base.Module, i, i) i)(m, Z, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto e
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	aa = ce
	goto V
N:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 1))))
	if cA != 0 {
		a0 = F
		a1 = ab
		goto Y
	}
	aS = O
	aT = E
Z:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aV = aT + -1
	if aV != 0 {
		aS = aU
		aT = aV
		goto Z
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 308, 4)))
	aW = O
	aX = E
aa:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aZ = aX + -1
	if aZ != 0 {
		aW = aY
		aX = aZ
		goto aa
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	cE = Fn13830(m, cD, l1, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn13827(m, l1, cE)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+144)) = 0
	*I(p.Add(a, v(u(c))+132)) = g
	*I(p.Add(a, v(u(c))+128)) = e
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(c))+136)) = c3
	c4 = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+16)) = c4
	c5 = *J(p.Add(a, v(u(c))+136))
	*J(p.Add(a, v(u(c))+8)) = c5
	c6 = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, u(c))) = c6
	cI = Fn25822(m, l1, d, F, cC, cG, l3, c+16, c+8, l11, f, n, c, c+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, v(u(c))+240))
	a0 = cI
	a1 = cK
Y:
	a2 = 1
	E = E + a2
	F = a0
	ab = a1
	n = n + a2
	goto L
}
func Fn26525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, e, g, bi, bj, x, bk, Q, ai, aj, ak, bl, bm, bn, al, bo i
	var bp, bq, br, am, an, bs, bt, c, bu, bv, bw, bx, by, ao, ap, bz i
	var aq, ar, bA, bB, as, bC, bD, at, bE, bF, au, bG, bH, bI, av, bJ i
	var R, y, aw, ax, ay, z, bK, bL, bM, A, C, f, D, S, bN, az i
	var l, aA, aB, aC, bO, aD, E, aE, aF, bP, T, bQ, aG, bR, aH, aI i
	var aJ, aK, aL, aM, aN, bS, aO, bT, d, bU, bV, V, bW, bX, bY, bZ i
	var W, b0, b1, b2, X, F, Y, G, aP, aQ, aR, n, aS, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, cn, Z, co, cp, aT, aa, cq, q, aU, aV, cr, K, ab, cs, aW i
	var ct, aX, ac, cu, cv, aY, cw, aZ, a0, cx, cy, cz, cA, cB, cC, cD i
	var a1, r, a2, cE, cF, cG, cH, L, cI, ad, a3, a4, a5, a6, ae, a7 i
	var a8, N, s, a9, O, ba, cJ, cK, bb, cL, cM, cN, cO, cP, cQ, cR i
	var cS, cT, bc, cU, cV, cW, af, t, cX, bd, cY, cZ, c0, c1, c2, c3 i
	var be, c4, c5, c6, c7, c8, c9, da, db, bf, dc, dd, de, df, dg, dh i
	var di, dj, dk, dl, dm, w, dn, do, dp, dq, dr, P i
	var ds, dt, du, o, ag, ah, dv, dw, bg, dx, dy, dz, dA, dB, dC, dD j
	var dE j
	_, _, _, _, _, _ = c6, da, di, dl, do, dq
	bh = m.G0
	e = bh - 80
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4)))
	if g == 0 {
		goto b
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 432, 4)))
	if bi == 2 {
		goto b
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	x = *I(p.Add(a, v(u(l0))+236))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	if bj != bk {
		goto w
	}
	Q = *I(p.Add(a, v(u(x))+4))
	switch Q {
	case 0, 1, 4, 5, 6, 7, 11, 12, 13, 14, 25, 26, 28, 29, 30, 40, 41:
		goto i
	case 2, 3, 8, 9, 10, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 31, 32, 33, 34, 35, 36, 37, 38, 39:
		goto x
	default:
	}
	ai = Q + -97
	if 29 < u(ai) {
		goto y
	}
	if i(1)<<(uint(ai)%32)&536870915 != 0 {
		goto i
	}
y:
	if u(Q+-74) < 2 {
		goto i
	}
x:
	aj = 0
z:
	if aj == 0 {
		goto b
	}
w:
	ak = *I(p.Add(a, v(u(x))+4))
	if ak == 24 {
		goto b
	}
	if ak == 102 {
		goto b
	}
	ds = *J(p.Add(a, v(u(l2))+408))
	if ds == 1 {
		goto b
	}
	bl = Fn25546(m, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if bl == 0 {
		goto b
	}
	dt = *J(p.Add(a, v(u(l2))+408))
	if dt != 0 {
		goto A
	}
	bn = *I(p.Add(a, v(u(l2))+172))
	if bn != 0 {
		goto B
	}
	al = 0
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 595, 1))))
	if bo&1 == al {
		an = al
		goto C
	}
B:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bq = Fn25547(m, g, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq != 0 {
		goto D
	}
	am = 0
E:
	an = am
C:
	bs = Fn20626(m, l1, l2, 9, an)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if bs == 0 {
		P = 0
		goto j
	}
A:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 1))))
	if bu&2 == 0 {
		goto F
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 1))))
	if bv != 0 {
		goto b
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 593, 1))))
	if bw != 0 {
		goto b
	}
F:
	bx = *I(p.Add(a, v(u(l0))+456))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4)))
	if u(bx+by+-63) < 4294967234 {
		P = 0
		goto j
	}
	*I(p.Add(a, v(u(l2))+432)) = 2
	ao = l1 + 6936
	ap = Fn19081(m, e+68, ao, 128)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 4))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if ar == 0 {
		goto e
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if bA == 0 {
		goto e
	}
	bB = *I(p.Add(a, v(u(l2))+172))
	if bB != 0 {
		goto G
	}
	as = 462066
H:
	Fn20658(m, e+56, ao, 1, as, 128)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto k
	}
	bD = i(*B(p.Add(a, v(u(e))+56)))
	if bD&1 == 0 {
		goto e
	}
	at = Fn20670(m, e+56, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto f
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if bF != 1 {
		goto e
	}
	du = j(*U(p.Add(a, v(u(c))+372)))
	au = Fn20667(m, at, 1499119, du)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto f
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if bH != 1 {
		goto e
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	av = 0
	Fn20661(m, bI, 483915, 369366, 4, av, av)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
e:
	R = 0
	y = *I(p.Add(a, v(u(l1))+v(k[26])))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if aw == 3 {
		A = aq
		C = R
		f = R
		D = R
		goto o
	}
	ax = *I(p.Add(a, v(u(l1))+12))
	ay = *I(p.Add(a, v(u(y))+8))
	if ax != ay {
		goto I
	}
	z = 0
	A = z
	C = z
	f = z
	D = z
o:
	S = *I(p.Add(a, v(u(c))+132))
	*I(p.Add(a, v(u(l2))+184)) = S
	bN = *I(p.Add(a, v(u(l2))+172))
	if bN == 0 {
		goto l
	}
	if S == 0 {
		goto m
	}
	az = 0
	l = S
	aA = az
	aB = 1
	aC = az
J:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 472, 1))))
	if bO != 0 {
		T = 1
		goto p
	}
	aD = l
K:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 524, 4)))
	aE = 0
	aF = base.B2i32(E != aE)
	if E == aE {
		T = aF
		goto p
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 472, 1))))
	if bP != 1 {
		aD = E
		goto K
	}
	T = aF
p:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 489, 1))))
	aG = aB & bQ
	bR = i(*B(p.Add(a, v(u(l))+488)))
	aH = aC | bR
	aI = aA | T
	aJ = *I(p.Add(a, u(l)))
	if aJ != 0 {
		l = aJ
		aA = aI
		aB = aG
		aC = aH
		goto J
	}
	aK = 1
	aL = aI ^ aK
	aM = aG & aL
	if aH&aL&aK == 0 {
		goto L
	}
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 488, 1))) = b(aN)
	if aM&aN != 0 {
		goto m
	}
l:
	aO = *I(p.Add(a, v(u(l2))+44))
	bT = *I(p.Add(a, v(u(l1))+12))
	d = Fn9898(m, 280, bT, 9685386)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto f
	}
	if d != 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 520, 4))) = 0
q:
	w = 1
g:
	if f == 0 {
		goto N
	}
	dE = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = dE
	dn = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = dn
	*I(p.Add(a, v(u(l1))+8)) = D
	*I(p.Add(a, v(u(l1))+20)) = A
	*I(p.Add(a, v(u(l1))+12)) = C
N:
	do = Fn10058(m, e+56)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto c
	}
	dq = Fn10058(m, ap)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	P = w
j:
	m.G0 = e + 80
	return P
b:
	P = 0
	goto j
i:
	aj = 1
	goto z
c:
	return 0
D:
	am = 262144
	goto E
r:
	*J(p.Add(a, v(u(g))+128)) = 0
	w = 0
	goto g
O:
	if dd != 0 {
		goto q
	}
	goto r
k:
	dk = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	dl = Fn10058(m, ap)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto c
	}
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto c
f:
	dh = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	di = Fn10058(m, e+56)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto k
	}
	{
		m.ExcTag = u(dh)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto k
G:
	as = 42193
	goto H
I:
	*I(p.Add(a, v(u(l1))+12)) = ay
	bK = *I(p.Add(a, v(u(l1))+8))
	bL = *I(p.Add(a, v(u(y))+4))
	*I(p.Add(a, v(u(l1))+8)) = bL
	bM = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aw
	A = bM
	C = ax
	f = y
	D = bK
	goto o
m:
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 489, 1))) = b(bS)
	goto l
L:
	if aM&1 == 0 {
		goto l
	}
	goto m
M:
	bV = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bV+380)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bX = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 2))) = h(bX)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = o
	*I(p.Add(a, v(u(d))+28)) = bW
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d+45)), 0, 8))) = o
	base.MemoryFill(m, d+56, i(0), i(40))
	bY = *I(p.Add(a, u(V)))
	bZ = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 2))) = h(bZ)
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4))) = bY
	W = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 2))) = h(W)
	*I(p.Add(a, v(u(d))+160)) = W
	b0 = *I(p.Add(a, u(V)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 2))) = h(W)
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+144)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 8))) = ah
	*J(p.Add(a, v(u(d))+128)) = ah
	*I(p.Add(a, v(u(d))+156)) = b0
	base.MemoryFill(m, d+168, i(0), i(108))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 520, 4))) = d
	b1 = Fn28127(m, l2, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	X = 1
	if b1 != 0 {
		w = X
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+344))
	if F == 0 {
		goto s
	}
	if F != l2 {
		goto P
	}
	aP = F
	aQ = l0 + 344
Q:
	aR = *I(p.Add(a, v(u(c))+344))
	n = aR
R:
	if n == 0 {
		goto S
	}
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 504, 8)))
	*J(p.Add(a, v(u(n))+504)) = dv << (uint(base.I64_extend_i32_u(aO)) % 64)
	aS = *I(p.Add(a, v(u(n))+212))
	if aS != 0 {
		n = aS
		goto R
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 212, 4)))
	*I(p.Add(a, v(u(n))+212)) = b3
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = aR
s:
	b4 = *I(p.Add(a, v(u(l0))+460))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4)))
	*I(p.Add(a, v(u(l0))+460)) = b4 + b5
	b6 = *I(p.Add(a, v(u(l0))+464))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 4)))
	*I(p.Add(a, v(u(l0))+464)) = b6 + b7
	b8 = *I(p.Add(a, v(u(l0))+436))
	b9 = *I(p.Add(a, v(u(c))+436))
	*I(p.Add(a, v(u(l0))+436)) = b8 + b9
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 1))))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 1))))
	cc = ca | cb
	*B(p.Add(a, v(u(l0))+592)) = b(cc)
	cd = *I(p.Add(a, v(u(c))+456))
	ce = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+456)) = cd + ce + -1
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 593, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 593, 1))))
	ch = cf | cg
	*B(p.Add(a, v(u(l0))+593)) = b(ch)
	ci = *I(p.Add(a, v(u(l0))+440))
	cj = *I(p.Add(a, v(u(c))+440))
	*I(p.Add(a, v(u(l0))+440)) = ci + cj
	ck = *I(p.Add(a, v(u(l0))+412))
	cl = *I(p.Add(a, v(u(c))+412))
	*I(p.Add(a, v(u(l0))+412)) = ck + cl
	cm = *I(p.Add(a, v(u(l0))+416))
	cn = *I(p.Add(a, v(u(c))+416))
	*I(p.Add(a, v(u(l0))+416)) = cm + cn
	Z = 0
	*I(p.Add(a, v(u(c))+456)) = Z
	*I(p.Add(a, v(u(c))+344)) = Z
	*J(p.Add(a, v(u(c))+128)) = 0
	*I(p.Add(a, v(u(c))+136)) = c + 132
	co = i(*B(p.Add(a, v(u(c))+555)))
	if co&32 == Z {
		goto T
	}
	dw = *J(p.Add(a, v(u(l0))+544))
	bg = 536870912
	*J(p.Add(a, v(u(l0))+544)) = dw | bg
	dx = *J(p.Add(a, v(u(l0))+552))
	*J(p.Add(a, v(u(l0))+552)) = dx | bg
T:
	cp = i(*B(p.Add(a, v(u(l2))+472)))
	if cp != 0 {
		goto U
	}
	aT = l2
V:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 524, 4)))
	if aa == 0 {
		goto t
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 472, 1))))
	if cq != 1 {
		aT = aa
		goto V
	}
U:
	q = *I(p.Add(a, v(u(l2))+520))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if aU == aV {
		goto t
	}
	cr = *I(p.Add(a, u(q)))
	K = aU
	ab = cr
W:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	aW = 2
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(ab+cs<<(uint(aW)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ct+K&255<<(uint(aW)%32))), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 100, 4)))
	if ac == 0 {
		goto u
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1688, 1))))
	if cu != 0 {
		goto u
	}
	cv = 1
	*B(p.Add(a, v(u(ac))+1688)) = b(cv)
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 520, 4)))
	if aY == 0 {
		aZ = ab
		goto X
	}
	Fn26500(m, aY, 1)
	a = m.M
	cw = *I(p.Add(a, u(q)))
	aZ = cw
X:
	a0 = K + 1
	if aV != a0 {
		K = a0
		ab = aZ
		goto W
	}
t:
	cx = *I(p.Add(a, v(u(l0))+404))
	cy = *I(p.Add(a, v(u(c))+404))
	*I(p.Add(a, v(u(l0))+404)) = cx + cy
	cz = Fn28133(m, l2, l1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		w = X
		goto g
	}
	cB = Fn28134(m, l2, l1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		w = X
		goto g
	}
	Fn25500(m, g)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+144)) = 1
	a1 = *I(p.Add(a, v(u(c))+296))
	r = a1
Y:
	if r == 0 {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4))) = l0
	a2 = *I(p.Add(a, v(u(r))+4))
	if a2 != 0 {
		r = a2
		goto Y
	}
	cE = *I(p.Add(a, v(u(l0))+296))
	*I(p.Add(a, v(u(l0))+296)) = a1
	*I(p.Add(a, v(u(r))+4)) = cE
	*I(p.Add(a, v(u(c))+296)) = 0
Z:
	cF = Fn26554(m, e+24, c+304)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn26555(m, l0, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+344))
	cI = *I(p.Add(a, v(u(l1))+1024))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 308, 4)))
	if ad == 0 {
		goto aa
	}
	a3 = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 192, 4)))
	if a4 != 0 {
		goto ab
	}
	a5 = L
ac:
	if ad != a5 {
		N = a3
		goto n
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if a6 == 0 {
		N = a3
		goto n
	}
	ae = a6
ad:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 184, 4)))
	if a7 != 0 {
		ae = a7
		goto ad
	}
	N = ae
n:
	s = L
	a9 = 0
ae:
	if N == s {
		goto af
	}
	O = a9
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8))) = j(1) << (uint(base.I64_extend_i32_u(O)) % 64)
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 212, 4)))
	if ba != 0 {
		s = ba
		a9 = O + 1
		goto ae
	}
ah:
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 128, 8)))
	Fn26556(m, l0, c, l2, aO, dy)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, v(u(c))+140))
	if cK == 0 {
		goto h
	}
	bb = *I(p.Add(a, v(u(x))+4))
	switch bb + -4 {
	case 0, 3:
		goto ai
	case 1, 2:
		goto d
	default:
	}
	if bb != 0 {
		goto d
	}
ai:
	cL = *I(p.Add(a, v(u(l0))+524))
	cM = Fn20730(m, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto d
	}
	cO = *I(p.Add(a, v(u(l0))+156))
	if cO != 0 {
		goto d
	}
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 1))))
	if cP&1 != 0 {
		goto d
	}
	cQ = i(*B(p.Add(a, v(u(l0))+552)))
	if cQ&1 != 0 {
		goto d
	}
	cR = *I(p.Add(a, v(u(l0))+140))
	if cR != 0 {
		goto d
	}
	cS = *I(p.Add(a, v(u(l0))+132))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	if cT != 0 {
		goto d
	}
	bc = *I(p.Add(a, v(u(c))+144))
	if bc == 0 {
		goto aj
	}
	cU = *I(p.Add(a, v(u(l0))+148))
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = bc
	cV = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, v(u(l0))+148)) = cV
	cW = *I(p.Add(a, v(u(c))+140))
	*I(p.Add(a, v(u(l0))+140)) = cW
aj:
	af = c + 144
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if t == 0 {
		goto h
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 48, 4)))
	m.T0[cZ].(func(*base.Module, i, i, i))(m, bd, l0, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = i(*B(p.Add(a, v(u(l1))+v(k[27]))))
	if c1 != 0 {
		af = t
		goto v
	}
	*I(p.Add(a, v(u(e))+16)) = 0
	c2 = *I(p.Add(a, v(u(l1))+1012))
	*I(p.Add(a, v(u(e))+20)) = c2
	c3 = *I(p.Add(a, v(u(t))+12))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	*J(p.Add(a, v(u(e))+8)) = 4294967668
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 300, 4)))
	dz = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = dz
	c6 = m.T0[c5].(func(*base.Module, i, i, i, i) i)(m, be, e, 2, e+16)
	a = m.M
	c7 = m.ExcPending
	if c7 == 0 {
		af = t
		goto v
	}
a:
	df = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if f == 0 {
		goto ak
	}
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = dB
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = dg
	*I(p.Add(a, v(u(l1))+8)) = D
	*I(p.Add(a, v(u(l1))+20)) = A
	*I(p.Add(a, v(u(l1))+12)) = C
ak:
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto f
P:
	Y = F
al:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 212, 4)))
	if G == 0 {
		goto s
	}
	if G != l2 {
		Y = G
		goto al
	}
	aP = G
	aQ = Y + 212
	goto Q
aa:
	a8 = 0
	if L == a8 {
		goto ah
	}
	N = a8
	goto n
ab:
	a5 = a4
	goto ac
af:
	O = 0
	goto ag
h:
	bf = *I(p.Add(a, v(u(c))+76))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 4)))
	if dc == 0 {
		goto r
	}
	dd = Fn26559(m, l0, bf)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto O
d:
	c8 = Fn26535(m, c, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto q
	}
	da = Fn14572(m, e+56, 414757, 349684)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn27491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aL, c, x, aM, aN, e, aO, aP, aQ, aR, aS, ab, N, ac, O i
	var ad, aT, aU, aV, aW, aX, aY, aZ, a0, ae, P, a1, af, ag, a2, ah i
	var Q, y, a3, a4, R, z, ai, T, a5, aj, a6, ak, al, a7, a8, a9 i
	var am, ba, bb, bc, bd, be, bf, bg, n, bh, bi, o, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, U, A, bw, bx, by, bz, bA i
	var bB, an, bC, bD, bE, bF, bG, ao, bH, bI, bJ, V, bK, bL, ap, bM i
	var bN, aq, bO, ar, as, at, bP, bQ, C, au, q, av, aw, D, ax, W i
	var X, f, l, Y, ay, bR, bS, bT, az, bU, bV, bW, g, E, F, G i
	var K, L, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aA, b7, aB, b8 i
	var b9, ca, cb, cc, aC, Z, cd, aD, aE, ce, cf, cg, ch, r, ci, cj i
	var s, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, t, cv, cw, cx i
	var cy, cz, cA, cB, cC, aF, aG, cD, cE, cF, cG, cH, cI, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, cT, aH, cU, cV, aI, cW, d, cX, aJ i
	var cY, cZ, aK, c0 i
	var aa, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df j
	var dg, dh j
	_, _ = a7, bY
	w = 0
	aL = m.G0
	c = aL - 8432
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4300, 1))) = b(w)
	x = 4096
	*I(p.Add(a, v(u(c))+v(k[28]))) = x
	*I(p.Add(a, v(u(c))+v(k[29]))) = x
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	*I(p.Add(a, v(u(c))+v(k[30]))) = aM
	*I(p.Add(a, v(u(c))+v(k[31]))) = c + 4304
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = x
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+164)) = aN
	*I(p.Add(a, v(u(c))+160)) = x
	*I(p.Add(a, v(u(c))+156)) = c + 176
	e = *I(p.Add(a, v(u(l0))+1024))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	aP = Fn25546(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		O = w
		goto f
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1020, 1))))
	if aR == 1 {
		O = w
		goto f
	}
	aS = *I(p.Add(a, v(u(e))+68))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 144, 4)))
	if ab == 0 {
		goto o
	}
	N = ab
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4))) = 0
	ac = *I(p.Add(a, u(N)))
	if ac != 0 {
		N = ac
		goto p
	}
o:
	O = 1
f:
	aa = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = aa & -1048591
	ad = 0
	*I(p.Add(a, v(u(c))+160)) = ad
	*I(p.Add(a, v(u(c))+v(k[29]))) = ad
	aT = *I(p.Add(a, v(u(e))+64))
	Fn25513(m, aT, l0, c+4284, 16448)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	aV = *I(p.Add(a, v(u(e))+64))
	Fn25513(m, aV, l0, c+156, 3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	*J(p.Add(a, v(u(l0))+1432)) = aa
	aY = *I(p.Add(a, v(u(l0))+1024))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 316, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 8))) = c2
	aZ = *I(p.Add(a, v(u(l0))+12))
	a0 = *I(p.Add(a, v(u(c))+v(k[31])))
	ae = *I(p.Add(a, v(u(c))+v(k[29])))
	P = Fn52155(m, aZ, a0, ae)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+228)) = P
	if P != 0 {
		goto q
	}
	af = 0
r:
	*I(p.Add(a, v(u(l1))+232)) = af
	if P != 0 {
		goto s
	}
	ag = 0
	Fn52178(m, 1041, ag, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = 1
c:
	cX = i(*B(p.Add(a, v(u(c))+172)))
	if cX != 1 {
		goto t
	}
	aJ = 0
	*I(p.Add(a, v(u(c))+168)) = aJ
	*B(p.Add(a, v(u(c))+172)) = b(aJ)
	cY = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, cY)
	a = m.M
t:
	cZ = i(*B(p.Add(a, v(u(c))+v(k[32]))))
	if cZ != 1 {
		goto u
	}
	aK = 0
	*I(p.Add(a, v(u(c))+v(k[28]))) = aK
	*B(p.Add(a, v(u(c))+v(k[32]))) = b(aK)
	c0 = *I(p.Add(a, v(u(c))+v(k[31])))
	Fn9058(m, c0)
	a = m.M
u:
	m.G0 = c + 8432
	return d
h:
	d = 1
	goto c
a:
	cS = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))))
	if cT != 1 {
		goto v
	}
	aH = 0
	*I(p.Add(a, v(u(c))+168)) = aH
	*B(p.Add(a, v(u(c))+172)) = b(aH)
	cU = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, cU)
	a = m.M
v:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4300, 1))))
	if cV != 1 {
		goto w
	}
	aI = 0
	*I(p.Add(a, v(u(c))+v(k[28]))) = aI
	*B(p.Add(a, v(u(c))+v(k[32]))) = b(aI)
	cW = *I(p.Add(a, v(u(c))+v(k[31])))
	Fn9058(m, cW)
	a = m.M
w:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	return 0
g:
	aX = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8))) = aa
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
q:
	af = ae
	goto r
s:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1020, 1))))
	if O|base.B2i32(ah != 2) != 0 {
		am = ah
		goto x
	}
	Q = 0
	y = 1354
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 52, 4)))
	R = Q
	z = -40
y:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[33]))), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[34]))), 0, 4)))
	if y < T {
		goto i
	}
	if ai+T <= y {
		goto i
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	aj = 2
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+(y-T)<<(uint(aj)%32)+R<<(uint(aj)%32))), 0, 4)))
	al = a6
z:
	a7 = Fn24115(m, l0, y, Q, 1, al, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 0
	*B(p.Add(a, v(u(e))+1020)) = b(a9)
	am = Q
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 408, 8))) = base.I64_extend_i32_u(am)
	ba = *I(p.Add(a, v(u(e))+328))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	*J(p.Add(a, v(u(l1))+252)) = c3
	bb = *I(p.Add(a, v(u(e))+328))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	*J(p.Add(a, v(u(l1))+260)) = c4
	c5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1153, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 416, 8))) = c5
	c6 = j(*B(p.Add(a, v(u(e))+1021)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 424, 8))) = c6
	bc = Fn27493(m, l0, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+400)) = base.I64_extend_i32_u(bc)
	be = *I(p.Add(a, v(u(l1))+244))
	if be != 0 {
		goto A
	}
	*I(p.Add(a, v(u(l1))+244)) = l1 + 548
A:
	*I(p.Add(a, v(u(c))+152)) = 0
	bf = *I(p.Add(a, v(u(l0))+1028))
	bg = *I(p.Add(a, v(u(l1))+12))
	n = Fn11138(m, c+8400, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l1))+16))
	o = Fn11138(m, c+136, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto j
	}
	bk = Fn46839(m, bf, n, o, c+152)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto B
	}
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bs {
		goto C
	}
	bt = *I(p.Add(a, u(o)))
	Fn9058(m, bt)
	a = m.M
C:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bu {
		goto D
	}
	bv = *I(p.Add(a, u(n)))
	Fn9058(m, bv)
	a = m.M
D:
	U = 1
	if bk != 0 {
		d = U
		goto c
	}
	A = *I(p.Add(a, v(u(c))+152))
	if A == 0 {
		goto E
	}
	if l2 != 0 {
		goto F
	}
	bw = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(c))+80)) = bw
	Fn52178(m, 1050, 0, c+80)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = U
	goto c
G:
	al = 433701
	goto z
i:
	ak = z + 4
	if ak != 0 {
		R = ai + R
		z = ak
		goto y
	}
	goto G
j:
	bp = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bq {
		goto H
	}
	br = *I(p.Add(a, u(n)))
	Fn9058(m, br)
	a = m.M
H:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
B:
	bm = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bn {
		goto I
	}
	bo = *I(p.Add(a, u(o)))
	Fn9058(m, bo)
	a = m.M
I:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto j
d:
	V = Fn28083(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 580, 4))) = V
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 584, 4))) = ap
	bM = Fn9478(m, ap)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 588, 4))) = bM
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 592, 4))) = aq
	bO = Fn9478(m, aq)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 596, 4))) = bO
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+136)) = 0
	ar = *I(p.Add(a, k[35]))
	as = *I(p.Add(a, v(u(c))+156))
	at = *I(p.Add(a, v(u(c))+160))
	bP = Fn28781(m, ar, as, at, c+120, c+132)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == 0 {
		goto J
	}
	C = c + 8400
	au = *I(p.Add(a, v(u(c))+120))
	q = as + au
	av = at - au
	aw = 3
	if u(av) < u(aw) {
		goto K
	}
	D = aw
L:
	ax = 3
	if q == 0 {
		goto k
	}
	if u(ax) < u(D) {
		goto M
	}
	W = D
N:
	if W == 0 {
		G = C
		K = q
		L = C
		goto e
	}
	X = c + 8431
	f = C
	l = q
	Y = C
O:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ay < 32 {
		goto l
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 84, 4)))
	if bR != 1 {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ay)
	g = f + 1
P:
	if 2 < X-g {
		goto Q
	}
	E = Y
R:
	F = l + 1
	if u(X) <= u(g) {
		G = g
		K = F
		L = E
		goto e
	}
	if u(F) < u(q+W) {
		f = g
		l = F
		Y = E
		goto O
	}
	G = g
	K = F
	L = E
e:
	if u(q+D) <= u(K) {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 3026478
k:
	bY = Fn7951(m, c+136, c+8400)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = *I(p.Add(a, v(u(l1))+12))
	b1 = *I(p.Add(a, v(u(l1))+20))
	b2 = 0
	b3 = *I(p.Add(a, k[35]))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 16, 4)))
	b5 = *I(p.Add(a, v(u(c))+136))
	b6 = i(*S(p.Add(a, v(u(c))+147)))
	if b6 < b2 {
		goto T
	}
	aA = c + 136
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aA
	*I(p.Add(a, v(u(c))+28)) = b4
	*I(p.Add(a, v(u(c))+24)) = b1
	*I(p.Add(a, v(u(c))+20)) = b0
	*I(p.Add(a, v(u(c))+16)) = 42193
	Fn52178(m, 4089, 0, c+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	aB = 1
	b8 = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < b8 {
		d = aB
		goto c
	}
	b9 = *I(p.Add(a, v(u(c))+136))
	ca = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
	d = aB
	goto c
E:
	ao = 1
	if l2 != ao {
		goto d
	}
	bH = *I(p.Add(a, v(u(l1))+12))
	bI = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(c))+4)) = bI
	*I(p.Add(a, u(c))) = bH
	Fn52178(m, 1146, 0, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d = ao
	goto c
F:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 92, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, A)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 2 {
		goto d
	}
	an = *I(p.Add(a, v(u(c))+152))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 92, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, an)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 3 {
		goto d
	}
	c9 = *J(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+104)) = 765051
	*J(p.Add(a, v(u(c))+96)) = c9
	Fn52178(m, 1347, 0, c+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = U
	goto c
b:
	cO = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < cP {
		goto V
	}
	cQ = *I(p.Add(a, v(u(c))+136))
	cR = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
J:
	cb = *I(p.Add(a, v(u(l0))+12))
	cc = *I(p.Add(a, v(u(c))+156))
	aC = *I(p.Add(a, v(u(c))+160))
	Z = Fn52155(m, cb, cc, aC)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 4))) = Z
	if Z != 0 {
		goto W
	}
	aD = 0
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 604, 4))) = aD
	if Z != 0 {
		goto Y
	}
	aE = 0
	Fn52178(m, 1041, aE, aE)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto h
K:
	D = av
	goto L
M:
	W = ax
	goto N
l:
	if X-f < 4 {
		G = f
		K = l
		L = Y
		goto e
	}
	bS = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(bS)
	bT = i(*B(p.Add(a, u(l))))
	az = 4
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(bT)>>(uint(az)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(bU)
	bV = i(*B(p.Add(a, u(l))))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV&15+i(k[36]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(bW)
	g = f + az
	goto P
Q:
	E = g
	goto R
S:
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(bX)
	goto k
T:
	aA = b5
	goto U
W:
	aD = aC
	goto X
Y:
	da = *J(p.Add(a, v(u(l1))+424))
	if da == 0 {
		goto m
	}
	db = *J(p.Add(a, v(u(l1))+400))
	if db != 0 {
		goto m
	}
	dc = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+64)) = dc
	Fn52178(m, 1368, 0, c+64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	goto h
m:
	if A == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+132)) = 0
	cg = *I(p.Add(a, v(u(l0))+1028))
	ch = *I(p.Add(a, v(u(l1))+12))
	r = Fn11138(m, c+8400, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	cj = *I(p.Add(a, v(u(l1))+16))
	s = Fn11138(m, c+120, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto n
	}
	cl = Fn46994(m, cg, r, s, c+132)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto aa
	}
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < cH {
		goto ab
	}
	cI = *I(p.Add(a, u(s)))
	Fn9058(m, cI)
	a = m.M
ab:
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < cJ {
		goto ac
	}
	cK = *I(p.Add(a, u(r)))
	Fn9058(m, cK)
	a = m.M
ac:
	if cl != 0 {
		d = 1
		goto c
	}
	cL = *I(p.Add(a, v(u(c))+132))
	cM = Fn46394(m, l0, cL, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	d = cM
	goto c
Z:
	*I(p.Add(a, v(u(c))+120)) = 0
	ct = *I(p.Add(a, v(u(l0))+1028))
	cu = *I(p.Add(a, v(u(l1))+12))
	t = Fn11138(m, c+8400, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	cw = Fn46840(m, ct, t, c+120)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto ad
	}
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < cB {
		goto ae
	}
	cC = *I(p.Add(a, u(t)))
	Fn9058(m, cC)
	a = m.M
ae:
	aF = 1
	if cw != 0 {
		d = aF
		goto c
	}
	aG = *I(p.Add(a, v(u(c))+120))
	if aG != 0 {
		goto af
	}
	cD = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+48)) = cD
	Fn52178(m, 1049, 0, c+48)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	d = aF
	goto c
n:
	cq = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < cr {
		goto ag
	}
	cs = *I(p.Add(a, u(r)))
	Fn9058(m, cs)
	a = m.M
ag:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto b
aa:
	cn = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < co {
		goto ah
	}
	cp = *I(p.Add(a, u(s)))
	Fn9058(m, cp)
	a = m.M
ah:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto n
ad:
	cy = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < cz {
		goto ai
	}
	cA = *I(p.Add(a, u(t)))
	Fn9058(m, cA)
	a = m.M
ai:
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto b
af:
	cF = Fn46397(m, l0, aG, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	d = cF
	goto c
}
func Fn37492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bo, c, bp, am, t, bq, br, A, an, ao, bs, bt, w, f, x, e i
	var ap, C, E, bu, aq, o, bv, ar, F, as, G, H, bw, at, q, bx i
	var au, av, by, bz, g, bA, bB, aw, K, V, L, bC, ax, W, bD, bE i
	var bF, ay, X, bG, az, aA, aB, bH, Y, bI, aC, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, aD, N, Z, O, bR, r, P, aE, aF, bS, aa, Q, bT i
	var aG, l, bU, aH, ab, y, ac, bV, bW, bX, aI, ad, bY, bZ, aJ, ae i
	var b0, aK, b1, h, aL, aM, b2, b3, aN, aO, b4, k, aP, aQ, b5, b6 i
	var aR, aS, aT, af, b7, ag, b8, aU, aV, aW, aX, ah, b9, aY, aZ, ca i
	var cb, ai, R, cc, n, a0, cd, aj, S, z, s, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, ak, bb, bc, bd, ce, be, bf, cf i
	var T, bg, cg, bh, bi, U, ch, ci, cj, ck, bj, cl, cm, cn, co, cp j
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB j
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR d
	var bk, cS, cT, cU, cV, cW, cX, bl, bm, cY, cZ, c0, c1, c2, c3, c4 d
	var c5, c6, c7, bn, c8, c9, da, db, al, dc d
	_, _, _ = bJ, bL, bN
	bo = m.G0
	c = bo - 192
	m.G0 = c
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if bp != 0 {
		goto e
	}
	T = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = T
	*J(p.Add(a, v(u(c))+16)) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = T
	*J(p.Add(a, v(u(c))+40)) = T
	am = 10841392
	*I(p.Add(a, v(u(c))+8)) = am
	*I(p.Add(a, v(u(c))+32)) = am
	t = *I(p.Add(a, u(l0)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if bq != br {
		goto n
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = A
	*J(p.Add(a, v(u(c))+104)) = 0
	an = c + 88
	ao = c + 64
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	w = bs
	f = A
	x = A
	e = A
o:
	if w != bt {
		goto p
	}
	if f == e {
		goto q
	}
	ap = f
	C = f
r:
	E = ap + 48
	if E == e {
		goto s
	}
	bu = m.G0
	aq = 16
	o = bu - aq
	m.G0 = o
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = cC
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*D(p.Add(a, u(o))) = cD
	bv = Fn29584(m, o+8, o)
	a = m.M
	m.G0 = o + aq
	if bv != 0 {
		goto t
	}
	ar = C
u:
	ap = E
	C = ar
	goto r
f:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 192
	return l0 + 8
g:
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, v(u(l0))+40)) = cz
	be = 24
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(c+be)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+be)), 0, 8))) = cA
	bf = 48
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(c+bf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+bf)), 0, 8))) = cB
	cf = 1
	*B(p.Add(a, v(u(l0))+56)) = b(cf)
	goto e
n:
	Fn33795(m, t+4, c+8, l1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto v
	}
	goto g
h:
	w = w + 24
	f = bb
	x = bc
	e = bd
	goto o
i:
	*I(p.Add(a, v(u(c))+108)) = ak
	bb = a9
	bc = ba
	bd = ak
	goto h
w:
	n = aZ + af
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = cq
	a0 = 10841392
	*I(p.Add(a, u(n))) = a0
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8))) = cr
	*I(p.Add(a, v(u(n))+24)) = a0
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+40)), 0, 8))) = ct
	cd = base.I32_div_s(af, i(-48))
	aj = n + cd*48
	S = 0
x:
	z = f + S
	if z == e {
		goto y
	}
	s = aj + S
	a1 = 16
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(z+a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+a1)), 0, 8))) = cu
	a2 = 8
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(z+a2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+a2)), 0, 8))) = cv
	a3 = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = a3
	a4 = s + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = 10842776
	a5 = 32
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(z+a5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+a5)), 0, 8))) = cw
	a6 = 40
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(z+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+a6)), 0, 8))) = cx
	*I(p.Add(a, u(a4))) = a3
	S = S + 48
	goto x
a:
	cb = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = c + 104
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if R == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = R
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	Fn9018(m, R, cc-R)
	a = m.M
z:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
v:
	return 0
p:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if r == P {
		bb = f
		bc = x
		bd = e
		goto h
	}
	U = 9221120237041090560
	*J(p.Add(a, v(u(c))+72)) = U
	*J(p.Add(a, v(u(c))+64)) = U
	*J(p.Add(a, v(u(c))+96)) = U
	*J(p.Add(a, v(u(c))+88)) = U
	aE = 10841392
	*I(p.Add(a, v(u(c))+56)) = aE
	*I(p.Add(a, v(u(c))+80)) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = P
	*I(p.Add(a, v(u(c))+116)) = r
	aF = l1 + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = ci
	cj = *J(p.Add(a, u(aF)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cj
	ck = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ck
	bS = 0
	*B(p.Add(a, v(u(c))+127)) = b(bS)
	aa = r + 24
	if aa != P {
		goto A
	}
	Q = c + 56
	bT = m.G0
	aG = 32
	l = bT - aG
	m.G0 = l
	bj = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = bj
	*J(p.Add(a, v(u(l))+16)) = bj
	*I(p.Add(a, v(u(l))+8)) = 10841392
	Fn32869(m, r, l+8)
	a = m.M
	bl = *D(p.Add(a, v(u(l))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8))) = bl
	bm = *D(p.Add(a, v(u(l))+16))
	*D(p.Add(a, v(u(Q))+32)) = bm
	*D(p.Add(a, v(u(Q))+16)) = bl
	*D(p.Add(a, v(u(Q))+8)) = bm
	m.G0 = l + aG
B:
	cY = *D(p.Add(a, v(u(c))+88))
	cZ = *D(p.Add(a, v(u(c))+64))
	if base.F64_ge(base.F64_sub(cY, cZ), d(6.283185307179586)) == 0 {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 4609753056924675352
	c0 = Fn29898(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+176)) = c0
	c1 = *D(p.Add(a, v(u(c))+72))
	*D(p.Add(a, v(u(c))+168)) = c1
	c2 = *D(p.Add(a, v(u(c))+96))
	*D(p.Add(a, v(u(c))+160)) = c2
	bX = m.G0
	aI = 16
	ad = bX - aI
	m.G0 = ad
	bY = Fn29441(m, c+168, c+176, ad+15)
	a = m.M
	m.G0 = ad + aI
	if bY == 0 {
		goto D
	}
	c3 = *D(p.Add(a, v(u(c))+176))
	*D(p.Add(a, v(u(c))+168)) = c3
D:
	bZ = m.G0
	aJ = 16
	ae = bZ - aJ
	m.G0 = ae
	b0 = Fn29441(m, c+160, c+184, ae+15)
	a = m.M
	m.G0 = ae + aJ
	if b0 != 0 {
		goto E
	}
	c4 = *D(p.Add(a, v(u(c))+160))
	c5 = *D(p.Add(a, v(u(c))+184))
	if base.F64_lt(c4, c5) == 0 {
		goto j
	}
	aK = c + 116
	b1 = m.G0
	h = b1 - 32
	m.G0 = h
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aM = *I(p.Add(a, u(aK)))
	b2 = base.I32_div_s(aL-aM, i(24))
	if u(b2) < 4 {
		aN = 0
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = 0
	*I(p.Add(a, v(u(h))+8)) = 10841392
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = c6
	*I(p.Add(a, v(u(h))+4)) = aL
	*I(p.Add(a, u(h))) = aM
	b3 = Fn34262(m, h+8, h, c+127)
	a = m.M
	aN = base.B2i32(0 < b3)
F:
	m.G0 = h + 32
	if aN == 0 {
		goto j
	}
E:
	c7 = *D(p.Add(a, v(u(c))+184))
	*D(p.Add(a, v(u(c))+160)) = c7
j:
	bn = *D(p.Add(a, v(u(c))+168))
	c8 = *D(p.Add(a, v(u(c))+176))
	if base.F64_gt(bn, c8) == 0 {
		al = bn
		goto k
	}
	aO = c + 116
	b4 = m.G0
	k = b4 - 32
	m.G0 = k
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aQ = *I(p.Add(a, u(aO)))
	b5 = base.I32_div_s(aP-aQ, i(24))
	if u(b5) < 4 {
		aR = 0
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = 0
	*I(p.Add(a, v(u(k))+8)) = 10841392
	c9 = *D(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = c9
	*I(p.Add(a, v(u(k))+4)) = aP
	*I(p.Add(a, u(k))) = aQ
	b6 = Fn34262(m, k+8, k, c+127)
	a = m.M
	aR = base.B2i32(0 < b6)
G:
	m.G0 = k + 32
	if aR != 0 {
		goto H
	}
	da = *D(p.Add(a, v(u(c))+168))
	al = da
k:
	*D(p.Add(a, v(u(c))+72)) = al
	dc = *D(p.Add(a, v(u(c))+160))
	*D(p.Add(a, v(u(c))+96)) = dc
C:
	if u(x) <= u(e) {
		goto I
	}
	aS = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = aS
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, v(u(e))+8)) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = cm
	aT = 10841392
	*I(p.Add(a, u(e))) = aT
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = cn
	co = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = co
	*I(p.Add(a, v(u(e))+24)) = aT
	a9 = f
	ba = x
	ak = e + 48
	goto i
l:
	Z = c + 104
	O = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if O == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = O
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	Fn9018(m, O, bR-O)
	a = m.M
J:
	goto g
q:
	bh = -4503599627370497
	*J(p.Add(a, v(u(c))+40)) = bh
	bi = 9218868437227405311
	*J(p.Add(a, v(u(c))+16)) = bi
	*J(p.Add(a, v(u(c))+48)) = bh
	*J(p.Add(a, v(u(c))+24)) = bi
	goto l
s:
	F = *I(p.Add(a, v(u(c))+104))
	if F == e {
		av = F
		goto m
	}
	as = F
	G = F
K:
	H = as + 48
	if H == e {
		av = G
		goto m
	}
	bw = m.G0
	at = 16
	q = bw - at
	m.G0 = q
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = cE
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 8)))
	*D(p.Add(a, u(q))) = cF
	bx = Fn29584(m, q+8, q)
	a = m.M
	m.G0 = q + at
	if bx != 0 {
		goto L
	}
	au = G
M:
	as = H
	G = au
	goto K
t:
	ar = E
	goto u
m:
	cG = Fn29895(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = 4614256656552045848
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = 0
	*J(p.Add(a, v(u(c))+144)) = 0
	bz = *I(p.Add(a, v(u(c))+104))
	g = bz
N:
	if g != e {
		goto O
	}
	bg = 0
	*J(p.Add(a, v(u(c))+56)) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bg
	Fn29896(m, c+144, c+56, c+184)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	cH = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+16)) = cH
	cI = *D(p.Add(a, v(u(c))+184))
	*D(p.Add(a, v(u(c))+40)) = cI
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*D(p.Add(a, v(u(c))+24)) = cJ
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 8)))
	*D(p.Add(a, v(u(c))+48)) = cK
	bB = m.G0
	aw = 16
	K = bB - aw
	m.G0 = K
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = c + 144
	Fn29909(m, K+12)
	a = m.M
	m.G0 = K + aw
	goto l
L:
	au = H
	goto M
c:
	g = g + 48
	goto N
b:
	bP = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = m.G0
	aD = 16
	N = bQ - aD
	m.G0 = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = c + 144
	Fn29909(m, N+12)
	a = m.M
	m.G0 = N + aD
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
O:
	V = 0
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_ne(cL, d(1.7976931348623157e+308)) != 0 {
		L = V
		goto d
	}
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_ne(cM, d(1.7976931348623157e+308)) != 0 {
		L = V
		goto d
	}
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	if base.F64_ne(cN, d(-1.7976931348623157e+308)) != 0 {
		L = V
		goto d
	}
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	L = base.F64_eq(cO, d(-1.7976931348623157e+308))
d:
	if L != 0 {
		goto c
	}
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = cP
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	*D(p.Add(a, v(u(c))+176)) = cQ
	*J(p.Add(a, v(u(c))+56)) = 4609753056924675352
	bC = m.G0
	ax = 16
	W = bC - ax
	m.G0 = W
	bD = Fn29441(m, c+184, c+56, W+15)
	a = m.M
	m.G0 = W + ax
	if bD != 0 {
		goto c
	}
	cR = Fn29898(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	*D(p.Add(a, v(u(c))+168)) = cR
	bF = m.G0
	ay = 16
	X = bF - ay
	m.G0 = X
	bG = Fn29441(m, c+176, c+168, X+15)
	a = m.M
	m.G0 = X + ay
	if bG != 0 {
		goto c
	}
	bk = *D(p.Add(a, v(u(g))+8))
	cS = *D(p.Add(a, v(u(g))+32))
	*D(p.Add(a, v(u(c))+168)) = cS
	az = c + 128
	aA = c + 168
	aB = 0
	bH = m.G0
	Y = bH - 16
	m.G0 = Y
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	if base.F64_lt(cT, cU) == aB {
		aC = aB
		goto P
	}
	bI = Fn29441(m, aA, az, Y+15)
	a = m.M
	aC = bI ^ 1
P:
	m.G0 = Y + 16
	if aC == 0 {
		goto Q
	}
	*D(p.Add(a, v(u(c))+56)) = bk
	cV = *D(p.Add(a, v(u(c))+128))
	*D(p.Add(a, v(u(c))+64)) = cV
	bJ = Fn29899(m, c+144, c+56)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	cW = *D(p.Add(a, v(u(c))+168))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(cW, d(-6.283185307179586))
	*D(p.Add(a, v(u(c))+56)) = cG
	bL = Fn29899(m, c+144, c+56)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto c
Q:
	*D(p.Add(a, v(u(c))+56)) = bk
	cX = *D(p.Add(a, v(u(c))+168))
	*D(p.Add(a, v(u(c))+64)) = cX
	bN = Fn29899(m, c+144, c+56)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	goto c
A:
	Fn32868(m, c+144, r, aa, c+56)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ab = aa
	ac = r + 48
	aH = ab
	y = ac
R:
	if y == P {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = y
	*I(p.Add(a, v(u(c))+184)) = aH
	Fn32871(m, c+56, c+184, c+128)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ab = y
	ac = y + 24
	aH = ab
	y = ac
	goto R
H:
	db = *D(p.Add(a, v(u(c))+176))
	al = db
	goto k
I:
	af = e - f
	b7 = base.I32_div_s(af, i(48))
	ag = b7 + 1
	if u(ag) < 89478486 {
		goto S
	}
	Fn37494(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto f
S:
	aU = x - f
	aV = base.I32_div_s(aU, i(48))
	aW = aV << 1
	if u(ag) < u(aW) {
		goto T
	}
	aX = ag
U:
	if u(aV) < 44739242 {
		goto V
	}
	ah = 89478485
W:
	if u(ah) < 89478486 {
		goto X
	}
	Fn9770(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto f
X:
	aY = ah * 48
	aZ = Fn9012(m, aY)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto w
T:
	aX = aW
	goto U
V:
	ah = aX
	goto W
y:
	*I(p.Add(a, v(u(c))+104)) = aj
	a7 = n + 48
	*I(p.Add(a, v(u(c))+108)) = a7
	a8 = aZ + aY
	*I(p.Add(a, v(u(c))+112)) = a8
	if f == 0 {
		goto Y
	}
	Fn9018(m, f, aU)
	a = m.M
Y:
	a9 = aj
	ba = a8
	ak = a7
	goto i
}
func Fn43224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bq, c, b, d, n, y, l, O, br, bs, ap, aq, ar, bt, bu, z i
	var P, A, bv, bw, as, B, C, at, au, bx, by, Q, D, R, E, bz i
	var bA, av, h, aw, bB, bC, ax, S, T, U, t, ay, V, W, F, az i
	var aA, aB, aC, X, aD, aE, aF, bD, aG, aH, f, Y, aI, G, H, aJ i
	var aK, aL, aM, bE, bF, aN, Z, aa, ab, ac, w, ad, aO, aP, aQ, aR i
	var bG, bH, bI, bJ, aS, ae, k, bK, aT, bL, aU, bM, bN, aV, aW, aX i
	var aY, bO, x, aZ, bP, bQ, a0, a1, a2, bR, bS, o, bT, bU, a3, af i
	var bV, bW, I, a4, ag, bX, bY, a5, g, q, a6, a7, a8, a9, ba, ah i
	var bZ, b0, bb, ai, b1, b2, aj, bc, bd, be, bf, ak, K, b3, b4, L i
	var al, b5, b6, bg, am, b7, b8, N, e, r, bh, bi, bj, bk, bl, an i
	var b9, ca, bm, ao, cb, cc, s, bn, cd, ce, cf, cg, bo, bp i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM j
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 j
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di j
	bq = m.G0
	c = bq - 32
	m.G0 = c
	b = l0
	d = l1
	n = l2
	y = l3
c:
	l = (d - b) >> 4
	switch l {
	case 0, 1:
		goto b
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	if 23 < l {
		goto m
	}
	if y&1 == 0 {
		goto n
	}
	if b == d {
		goto b
	}
	z = b
	P = 0
o:
	A = z + 16
	if A == d {
		goto b
	}
	bv = Fn30197(m, A, z)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto p
	}
	bo = 24
	as = c + bo
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(z+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = cn
	co = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = co
	B = P
q:
	C = b + B
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+24)), 0, 8))) = cq
	if B != 0 {
		goto r
	}
	Q = b
s:
	cr = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = cr
	cs = *J(p.Add(a, u(as)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 8))) = cs
p:
	z = A
	P = P + 16
	goto o
b:
	m.G0 = c + 32
	return
t:
	aS = -16
	ae = d + aS
	k = b + l<<3&aS
	if u(l) < 129 {
		goto u
	}
	Fn43228(m, b, k, ae)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aT = k + -16
	Fn43228(m, b+16, aT, d+-32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aU = k + 16
	Fn43228(m, b+32, aU, d+-48)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn43228(m, aT, k, aU)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aV = 8
	aW = c + 24
	aX = b + aV
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = cQ
	aY = k + aV
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	*J(p.Add(a, u(aX))) = cR
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(b))) = cS
	cT = *J(p.Add(a, u(aW)))
	*J(p.Add(a, u(aY))) = cT
	cU = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(k))) = cU
v:
	x = n + -1
	aZ = y & 1
	if aZ != 0 {
		goto f
	}
	bP = Fn30197(m, b+-16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto f
	}
	a0 = 8
	a1 = c + a0
	a2 = b + a0
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = cW
	bR = Fn30197(m, c, ae)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto w
	}
	o = b + 16
x:
	if u(d) <= u(o) {
		I = o
		goto g
	}
	bT = Fn30197(m, c, o)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		o = o + 16
		goto x
	}
	I = o
g:
	if u(d) <= u(I) {
		a5 = d
		goto y
	}
	a4 = d
z:
	ag = a4 + -16
	bX = Fn30197(m, c, ag)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		a4 = ag
		goto z
	}
	a5 = ag
y:
	g = I
	q = a5
A:
	if u(q) <= u(g) {
		goto B
	}
	a6 = 8
	a7 = c + 24
	a8 = g + a6
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = cX
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = cY
	a9 = q + a6
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8)))
	*J(p.Add(a, u(a8))) = cZ
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(g))) = c0
	c1 = *J(p.Add(a, u(a7)))
	*J(p.Add(a, u(a9))) = c1
	c2 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(q))) = c2
	ba = g
C:
	ah = ba + 16
	bZ = Fn30197(m, c, ah)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		ba = ah
		goto C
	}
	bb = q
D:
	ai = bb + -16
	b1 = Fn30197(m, c, ai)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		bb = ai
		goto D
	}
	g = ah
	q = ai
	goto A
j:
	Fn43228(m, b, b+16, d+-16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
l:
	Fn43226(m, b, b+16, b+32, b+48, d+-16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
k:
	Fn43225(m, b, b+16, b+32, d+-16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
i:
	O = d + -16
	br = Fn30197(m, O, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	ap = c + 24
	aq = b + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ci
	ar = d + -8
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(b))) = ck
	cl = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(ar))) = cl
	cm = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(O))) = cm
	goto b
a:
	return
m:
	if n != 0 {
		goto t
	}
	if b == d {
		goto b
	}
	ax = i(u(l+-2) >> 1)
	S = ax
	T = b + ax<<4
E:
	if -1 < S {
		goto F
	}
	U = d
	t = l
G:
	if t < 2 {
		goto b
	}
	ay = 8
	V = c + ay
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(b+ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = cz
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = cA
	W = 0
	F = b
H:
	az = 1
	aA = W << (uint(az) % 32)
	aB = aA | az
	aC = F + W<<4
	X = aC + 16
	aD = aA + 2
	if aD < t {
		goto I
	}
	f = X
	Y = aB
J:
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = cB
	aI = 8
	G = f + aI
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+aI)), 0, 8))) = cC
	if Y <= i(u(t+-2)>>1) {
		W = Y
		F = f
		goto H
	}
	H = U + -16
	if f != H {
		goto K
	}
	cD = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(f))) = cD
	cE = *J(p.Add(a, u(V)))
	*J(p.Add(a, u(G))) = cE
d:
	U = H
	t = t + -1
	goto G
n:
	if b == d {
		goto b
	}
	D = b
	R = b + -16
L:
	E = D + 16
	if E == d {
		goto b
	}
	bz = Fn30197(m, E, D)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto M
	}
	bp = 24
	av = c + bp
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(D+bp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = cu
	h = R
N:
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+40)), 0, 8))) = cv
	aw = 16
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(h+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 8))) = cw
	bB = Fn30197(m, c+aw, h)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		h = h + -16
		goto N
	}
	cx = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = cx
	cy = *J(p.Add(a, u(av)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = cy
M:
	D = E
	R = R + 16
	goto L
O:
	Q = au + 16
	goto s
r:
	at = B + -16
	au = at + b
	bx = Fn30197(m, c+16, au)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		B = at
		goto q
	}
	goto O
F:
	Fn43227(m, b, l, T)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	S = S + -1
	T = T + -16
	goto E
I:
	aE = aC + 32
	aF = Fn30197(m, X, aE)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aF != 0 {
		goto P
	}
	aG = X
Q:
	if aF != 0 {
		goto R
	}
	aH = aB
S:
	f = aG
	Y = aH
	goto J
P:
	aG = aE
	goto Q
R:
	aH = aD
	goto S
K:
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(f))) = cF
	aJ = U + -8
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(G))) = cG
	cH = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(H))) = cH
	cI = *J(p.Add(a, u(V)))
	*J(p.Add(a, u(aJ))) = cI
	aK = (f - b + 16) >> 4
	if aK < 2 {
		goto d
	}
	aL = i(u(aK+-2) >> 1)
	aM = b + aL<<4
	bE = Fn30197(m, aM, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto d
	}
	aN = c + 24
	cJ = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = cJ
	cK = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = cK
	aa = f
	ac = aL
	ad = aM
	Z = aa
	ab = ac
	w = ad
T:
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = cL
	aO = 8
	aP = w + aO
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z+aO)), 0, 8))) = cM
	if ab == 0 {
		goto U
	}
	aQ = i(u(ab+-1) >> 1)
	aR = b + aQ<<4
	bG = Fn30197(m, aR, c+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		aa = w
		ac = aQ
		ad = aR
		Z = aa
		ab = ac
		w = ad
		goto T
	}
U:
	cN = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(w))) = cN
	cO = *J(p.Add(a, u(aN)))
	*J(p.Add(a, u(aP))) = cO
	goto d
u:
	Fn43228(m, k, b, ae)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto v
f:
	bc = 8
	bd = c + bc
	be = b + bc
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = c8
	bf = 0
V:
	ak = bf + 16
	K = ak + b
	b3 = Fn30197(m, K, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		bf = ak
		goto V
	}
	if ak != 16 {
		goto W
	}
	L = d
X:
	if u(L) <= u(K) {
		N = L
		goto h
	}
	al = L + -16
	b5 = Fn30197(m, al, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		L = al
		goto X
	}
	N = al
h:
	e = K
	r = N
Y:
	if u(r) <= u(e) {
		goto Z
	}
	bh = 8
	bi = c + 24
	bj = e + bh
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = c9
	da = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = da
	bk = r + bh
	db = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	*J(p.Add(a, u(bj))) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(e))) = dc
	dd = *J(p.Add(a, u(bi)))
	*J(p.Add(a, u(bk))) = dd
	de = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(r))) = de
	bl = e
aa:
	an = bl + 16
	b9 = Fn30197(m, an, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		bl = an
		goto aa
	}
	bm = r
ab:
	ao = bm + -16
	cb = Fn30197(m, ao, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		bm = ao
		goto ab
	}
	e = an
	r = ao
	goto Y
w:
	a3 = b
ac:
	af = a3 + 16
	bV = Fn30197(m, c, af)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		a3 = af
		goto ac
	}
	I = af
	goto g
B:
	aj = g + -16
	if b == aj {
		goto ad
	}
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(b))) = c3
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
	*J(p.Add(a, u(a2))) = c4
ad:
	c5 = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = c5
	c6 = *J(p.Add(a, u(a1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8))) = c6
	b = g
	n = x
	y = 0
	goto c
W:
	bg = d
ae:
	am = bg + -16
	b7 = Fn30197(m, am, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		bg = am
		goto ae
	}
	N = am
	goto h
Z:
	s = e + -16
	if b == s {
		goto af
	}
	df = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(b))) = df
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	*J(p.Add(a, u(be))) = dg
af:
	dh = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = dh
	di = *J(p.Add(a, u(bd)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8))) = di
	if u(K) < u(N) {
		goto e
	}
	bn = Fn43229(m, b, s)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn43229(m, e, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto ag
	}
	if bn == 0 {
		d = s
		n = x
		goto c
	}
	goto b
e:
	Fn43224(m, b, s, x, aZ)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	b = e
	n = x
	y = 0
	goto c
ag:
	if bn != 0 {
		b = e
		n = x
		goto c
	}
	goto e
	goto e
}
func Fn43726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, c, bd, t, C, be, aB, bf, bg, aC, bh, bi, bj, bk, bl, bm i
	var D, bn, bo, aD, bp, o, bq, br, bs, aE, d, bt, q, bu, bv, bw i
	var aF, E, bx, by, f, bz, bA, F, aG, bB, G, aH, K, aI, bC, L i
	var aJ, w, aK, N, aL, O, bD, P, Q, bE, R, S, bF, bG, bH, bI i
	var bJ, g, bK, bL, T, aM, bM, V, aN, W, aO, bN, X, aP, x, aQ i
	var Y, aR, Z, bO, aa, ab, bP, ac, ad, bQ, bR, bS, bT, bU, aS, bV i
	var r, bW, bX, bY, aT, e, bZ, s, aU, b0, b1, l, b2, b3, ae, aV i
	var b4, af, aW, ag, aX, b5, ah, aY, y, aZ, ai, a0, aj, b6, ak, al i
	var b7, am, an, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var ao, a1, z, cl, cm, cn, co, cp, cq, cr, cs, n, ct, cu, ap, a2 i
	var cv, aq, a3, ar, a4, cw, as, a5, A, a6, at, a7, au, cx, av, aw i
	var cy, ax, ay, cz, cA, cB, cC, cD, cE, cF, cG, cH i
	var az, a8, cI, a9, cJ, cK, aA, ba, cL, bb, cM, cN, cO j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bg, bi, bF, bI, bQ, bT, b8, cb, cd, cf, ch, cj, cz, cC, cE, cF
	bc = m.G0
	c = bc - 80
	m.G0 = c
	bd = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bd+384)), 0, 4)))
	if l1 == 0 {
		goto b
	}
	C = l0 + 844
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if be&15 != 0 {
		goto q
	}
	aB = 0
	bf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(aB), base.Ui32(i(10))))
	if bf == aB {
		goto b
	}
q:
	bg = Fn9547(m, C, 0)
	a = m.M
b:
	aC = l0 + 1080
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	if bh == 0 {
		goto c
	}
	bi = Fn52094(m, aC)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1212, 4)))
	bl = Fn52215(m, bk, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl < 0 {
		goto r
	}
	D = l0 + 1264
	bn = Fn52175(m, D, 16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto c
	}
	aD = 6
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 1000000
	bp = m.G0
	o = bp - 16
	m.G0 = o
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	if az < 1 {
		goto d
	}
	a8 = base.I64_div_u_s(az, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = a8
	cI = a8*3294967296 + az
	*U(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = u(cI)
	bq = m.G1
t:
	br = Fn9094(m, o, o)
	a = m.M
	if br != -1 {
		goto d
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bq+28)), 0, 4)))
	if bs == 27 {
		goto t
	}
d:
	m.G0 = o + 16
	aE = aD + -1
	if u(aE) < 2 {
		goto u
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if bt != 3 {
		goto v
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = q
	*I(p.Add(a, v(u(d))+588)) = q
	*B(p.Add(a, v(u(d))+76)) = b(q)
	*H(p.Add(a, v(u(d))+68)) = h(q)
	a9 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = a9
	*I(p.Add(a, v(u(d))+72)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = a9
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = q
v:
	bu = 0
	*B(p.Add(a, v(u(t))+v(k[37]))) = b(bu)
	bv = Fn52175(m, D, 16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		aD = aE
		goto s
	}
c:
	aF = l0 + 1960
	E = l0 + 1264
	bx = Fn52219(m, aF, E, 16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto w
	}
	ao = 0
e:
	a1 = l0 + 1264
	z = Fn52214(m, a1, 335548416, 16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
	cm = Fn52238(m, z, 16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto f
	}
	cN = Fn52220(m, z, 0, 2, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *I(p.Add(a, base.MemoryEA(m, 0, 17709640, 4)))
	cr = Fn52077(m, aC, z, 4096, 1, cN, cp, 48, cq)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto x
	}
f:
	n = Fn9626(m, c+64)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ap = 0
	a2 = Fn64572(m, cu, 65536, ap, ap)
	a = m.M
	if a2 == ap {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = 1
y:
	cv = *I(p.Add(a, u(n)))
	aq = 0
	a3 = Fn64572(m, cv, 2, aq, aq)
	a = m.M
	if a3 == aq {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = 10828
z:
	ar = 513253
A:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a4 == 47 {
		goto g
	}
	if a4 == 92 {
		goto g
	}
	ar = ar + -1
	goto A
h:
	Fn43709(m, 1185963)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = Fn52175(m, l0+1960, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ao = -1
	goto e
B:
	ch = Fn9629(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto i
C:
	cf = Fn9629(m, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto i
w:
	aS = 6
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 1000000
	bV = m.G0
	r = bV - 16
	m.G0 = r
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	if aA < 1 {
		goto j
	}
	ba = base.I64_div_u_s(aA, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ba
	cL = ba*3294967296 + aA
	*U(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = u(cL)
	bW = m.G1
E:
	bX = Fn9094(m, r, r)
	a = m.M
	if bX != -1 {
		goto j
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bW+28)), 0, 4)))
	if bY == 27 {
		goto E
	}
j:
	m.G0 = r + 16
	aT = aS + -1
	if u(aT) < 2 {
		goto F
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if bZ != 3 {
		goto G
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = s
	*I(p.Add(a, v(u(e))+588)) = s
	*B(p.Add(a, v(u(e))+76)) = b(s)
	*H(p.Add(a, v(u(e))+68)) = h(s)
	bb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = bb
	*I(p.Add(a, v(u(e))+72)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = s
G:
	aU = 0
	*B(p.Add(a, v(u(t))+v(k[37]))) = b(aU)
	b0 = Fn52219(m, aF, E, 16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		ao = aU
		goto e
	}
	aS = aT
	goto D
u:
	g = Fn9626(m, c+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = 0
	aM = Fn64572(m, bL, 65536, T, T)
	a = m.M
	if aM == T {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 1
H:
	bM = *I(p.Add(a, u(g)))
	V = 0
	aN = Fn64572(m, bM, 2, V, V)
	a = m.M
	if aN == V {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 10826
I:
	W = 513253
J:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aO == 47 {
		goto k
	}
	if aO == 92 {
		goto k
	}
	W = W + -1
	goto J
r:
	f = Fn9626(m, c+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = 0
	aG = Fn64572(m, bA, 65536, F, F)
	a = m.M
	if aG == F {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 1
K:
	bB = *I(p.Add(a, u(f)))
	G = 0
	aH = Fn64572(m, bB, 2, G, G)
	a = m.M
	if aH == G {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 10825
L:
	K = 513253
M:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aI == 47 {
		goto l
	}
	if aI == 92 {
		goto l
	}
	K = K + -1
	goto M
a:
	return 0
l:
	bC = *I(p.Add(a, u(f)))
	L = 0
	aJ = Fn64572(m, bC, 128, L, L)
	a = m.M
	if aJ == L {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 5333
N:
	w = 26
O:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[38]))), 0, 1))))
	if aK == 47 {
		goto m
	}
	if aK == 92 {
		goto m
	}
	N = -1
	aL = w + N
	if aL != N {
		w = aL
		goto O
	}
	O = N
P:
	bD = *I(p.Add(a, u(f)))
	P = 0
	Q = Fn64572(m, bD, 64, P, P)
	a = m.M
	if Q == P {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 25 - O
	*I(p.Add(a, u(Q))) = O + 513228
Q:
	bE = *I(p.Add(a, u(f)))
	R = 0
	S = Fn64572(m, bE, 256, R, R)
	a = m.M
	if S == R {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 40
	*I(p.Add(a, u(S))) = 408258
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l0 + 1264
	bF = Fn9627(m, f, 10825, c+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto S
	}
	goto B
m:
	O = w
	goto P
S:
	bH = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = Fn9629(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
k:
	bN = *I(p.Add(a, u(g)))
	X = 0
	aP = Fn64572(m, bN, 128, X, X)
	a = m.M
	if aP == X {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 5376
T:
	x = 26
U:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[38]))), 0, 1))))
	if aQ == 47 {
		goto n
	}
	if aQ == 92 {
		goto n
	}
	Y = -1
	aR = x + Y
	if aR != Y {
		x = aR
		goto U
	}
	Z = Y
V:
	bO = *I(p.Add(a, u(g)))
	aa = 0
	ab = Fn64572(m, bO, 64, aa, aa)
	a = m.M
	if ab == aa {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 25 - Z
	*I(p.Add(a, u(ab))) = Z + 513228
W:
	bP = *I(p.Add(a, u(g)))
	ac = 0
	ad = Fn64572(m, bP, 256, ac, ac)
	a = m.M
	if ad == ac {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 40
	*I(p.Add(a, u(ad))) = 408258
X:
	*I(p.Add(a, v(u(c))+48)) = D
	bQ = Fn9627(m, g, 10826, c+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto Y
	}
	goto C
n:
	Z = x
	goto V
Y:
	bS = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = Fn9629(m, g)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
F:
	l = Fn9626(m, c+64)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ae = 0
	aV = Fn64572(m, b3, 65536, ae, ae)
	a = m.M
	if aV == ae {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 1
Z:
	b4 = *I(p.Add(a, u(l)))
	af = 0
	aW = Fn64572(m, b4, 2, af, af)
	a = m.M
	if aW == af {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 10827
aa:
	ag = 513253
ab:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aX == 47 {
		goto ac
	}
	if aX != 92 {
		ag = ag + -1
		goto ab
	}
ac:
	b5 = *I(p.Add(a, u(l)))
	ah = 0
	aY = Fn64572(m, b5, 128, ah, ah)
	a = m.M
	if aY == ah {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = 5418
ad:
	y = 26
ae:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[38]))), 0, 1))))
	if aZ == 47 {
		goto o
	}
	if aZ == 92 {
		goto o
	}
	ai = -1
	a0 = y + ai
	if a0 != ai {
		y = a0
		goto ae
	}
	aj = ai
af:
	b6 = *I(p.Add(a, u(l)))
	ak = 0
	al = Fn64572(m, b6, 64, ak, ak)
	a = m.M
	if al == ak {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = 25 - aj
	*I(p.Add(a, u(al))) = aj + 513228
ag:
	b7 = *I(p.Add(a, u(l)))
	am = 0
	an = Fn64572(m, b7, 256, am, am)
	a = m.M
	if an == am {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = 40
	*I(p.Add(a, u(an))) = 408258
ah:
	*I(p.Add(a, v(u(c))+16)) = E
	b8 = Fn9627(m, l, 10827, c+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto ai
	}
	cd = Fn9629(m, l)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto h
o:
	aj = y
	goto af
ai:
	ca = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = Fn9629(m, l)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
aj:
	cF = Fn9629(m, n)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto h
x:
	if l1 == 0 {
		goto ak
	}
	cE = Fn9550(m, l0+844)
	a = m.M
ak:
	m.G0 = c + 80
	return ao
g:
	cw = *I(p.Add(a, u(n)))
	as = 0
	a5 = Fn64572(m, cw, 128, as, as)
	a = m.M
	if a5 == as {
		goto al
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = 5432
al:
	A = 26
am:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[38]))), 0, 1))))
	if a6 == 47 {
		goto p
	}
	if a6 == 92 {
		goto p
	}
	at = -1
	a7 = A + at
	if a7 != at {
		A = a7
		goto am
	}
	au = at
an:
	cx = *I(p.Add(a, u(n)))
	av = 0
	aw = Fn64572(m, cx, 64, av, av)
	a = m.M
	if aw == av {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = 25 - au
	*I(p.Add(a, u(aw))) = au + 513228
ao:
	cy = *I(p.Add(a, u(n)))
	ax = 0
	ay = Fn64572(m, cy, 256, ax, ax)
	a = m.M
	if ay == ax {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 40
	*I(p.Add(a, u(ay))) = 408258
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a1
	cz = Fn9627(m, n, 10828, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto aq
	}
	goto aj
p:
	au = A
	goto an
aq:
	cB = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cC = Fn9629(m, n)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
}
func Fn45000(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, c, aH, A, aI, aJ, af, aK, aL, aM, aN, n, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var ag, g, a8, a9, d, ah, ai, ba, bb, aj, bc, bd, be, o, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, ak, al, bp, bq, br, bs, am, w i
	var an, t, x, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, q, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, e, bN, bO, C, ao, bP, D, ap i
	var h, aq, E, bQ, bR, bS, ar, r, bT, F, G, bU, bV, H, as, y i
	var at, K, au, av, aw, L, bW, N, O, bX, ax, P, bY, Q, bZ, b0 i
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ay, cb, f, cc, cd, R i
	var az, ce, T, aA, l, aB, U, cf, cg, ch, aC, s, ci, V, W, cj i
	var ck, X, aD, z, aE, Y, aF, Z, cl, aa, ab, cm, ac, ad, cn, co i
	var cp, cq, cr, cs, ct, ae i
	var cu, cv, cw, cx, cy, cz, cA, cB j
	_, _, _, _, _, _, _, _, _ = aX, bp, br, b1, b4, b6, cn, cq, cs
	aG = m.G0
	c = aG - 96
	m.G0 = c
	Fn45002(m, c+88, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = A
	aI = *I(p.Add(a, v(u(c))+88))
	if aI == 1 {
		goto b
	}
	if A == 0 {
		goto s
	}
	Fn45003(m, c+72, A)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	af = l0 + 8
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < aK {
		goto t
	}
	aL = *I(p.Add(a, v(u(l0))+8))
	aM = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
t:
	cu = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = cu
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = aN
	n = Fn9646(m, c+60, 807329)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn45004(m, c+72, af, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto u
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aU {
		goto v
	}
	aV = *I(p.Add(a, u(n)))
	aW = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
v:
	aX = Fn45005(m, l0+20, c+76)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto w
	}
	a3 = *I(p.Add(a, v(u(c))+72))
	a4 = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < a4 {
		goto x
	}
	a5 = *I(p.Add(a, v(u(c))+76))
	a6 = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
x:
	if a3 == 1 {
		goto b
	}
s:
	Fn45006(m, c+72, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(c))+72))
	if ag == 1 {
		goto b
	}
	g = *I(p.Add(a, v(u(c))+76))
	Fn45007(m, c+72, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+72))
	if a9 == 1 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+76))
	if d != 0 {
		goto y
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	if g != 0 {
		goto z
	}
	if ah != 0 {
		goto d
	}
	ai = 0
	ba = Fn45001(m, l0, ai, ai)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
c:
	ae = 1
l:
	m.G0 = c + 96
	return ae
a:
	return 0
b:
	b9 = m.G1
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9+384)), 0, 4)))
	if ca == 0 {
		goto A
	}
	ay = 0
	Fn52178(m, 3794, ay, ay)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
u:
	aQ = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aR {
		goto B
	}
	aS = *I(p.Add(a, u(n)))
	aT = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
w:
	aZ = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < a0 {
		goto C
	}
	a1 = *I(p.Add(a, v(u(c))+76))
	a2 = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
d:
	b8 = 1
	*B(p.Add(a, v(u(l0))+2)) = b(b8)
	ae = 0
	goto l
m:
	bJ = m.G1
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+384)), 0, 4)))
	if bK == 0 {
		goto D
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+40)) = g
	*I(p.Add(a, v(u(c))+36)) = bL
	*I(p.Add(a, v(u(c))+32)) = d
	Fn52178(m, 3806, 0, c+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
y:
	Fn45003(m, c+60, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = Fn9646(m, c+48, 807329)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto g
	}
	Fn45004(m, c+72, c+60, o)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto E
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bl {
		goto F
	}
	bm = *I(p.Add(a, u(o)))
	bn = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
F:
	bo = *I(p.Add(a, v(u(c))+72))
	switch bo {
	case 0:
		goto G
	case 1:
		q = 8
		goto e
	case 2:
		goto H
	default:
	}
I:
	q = 14
e:
	bD = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < bD {
		goto J
	}
	bE = *I(p.Add(a, v(u(c))+76))
	bF = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
J:
	bG = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < bG {
		goto K
	}
	bH = *I(p.Add(a, v(u(c))+60))
	bI = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
K:
	if q == 0 {
		goto d
	}
	if q == 8 {
		goto b
	}
	if q != 14 {
		goto c
	}
	goto m
z:
	if ah != g {
		goto m
	}
	aj = 1
	bc = Fn45001(m, l0, aj, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		ae = aj
		goto l
	}
	goto d
g:
	bz = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	if -1 < bA {
		goto L
	}
	bB = *I(p.Add(a, v(u(c))+60))
	bC = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
E:
	bh = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bi {
		goto M
	}
	bj = *I(p.Add(a, u(o)))
	bk = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto g
h:
	bv = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < bw {
		goto N
	}
	bx = *I(p.Add(a, v(u(c))+76))
	by = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, bx, by&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto g
f:
	bt = Fn45001(m, l0, x, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto h
	}
	q = bt
	goto e
G:
	bp = Fn9696(m, l0+8, c+60)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto h
	}
	br = Fn45005(m, l0+20, c+76)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto h
	}
	am = 0
	w = *I(p.Add(a, v(u(l0))+4))
	if u(d) <= u(w) {
		t = am
		goto i
	}
	if u(d) <= u(g) {
		t = am
		goto i
	}
	if w != 0 {
		goto O
	}
	t = 4
i:
	if d != w {
		goto n
	}
	switch ag {
	case 0:
		goto P
	default:
	case 2:
		x = 7
		goto f
	}
n:
	if t == 0 {
		goto I
	}
	x = t
	goto f
H:
	ak = 14
	al = *I(p.Add(a, v(u(l0))+4))
	if al != g {
		q = ak
		goto e
	}
	if u(d) <= u(al) {
		q = ak
		goto e
	}
	x = 2
	goto f
O:
	if w == g {
		goto Q
	}
	an = 0
R:
	t = an
	goto i
Q:
	an = 3
	goto R
P:
	if u(d) <= u(g) {
		goto n
	}
	x = 5
	goto f
D:
	e = Fn9626(m, c+72)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = 0
	ao = Fn64572(m, bO, 65536, C, C)
	a = m.M
	if ao == C {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 1
S:
	bP = *I(p.Add(a, u(e)))
	D = 0
	ap = Fn64572(m, bP, 2, D, D)
	a = m.M
	if ap == D {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 13362
T:
	h = 38
U:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[39]))), 0, 1))))
	if aq == 47 {
		goto V
	}
	if aq != 92 {
		h = h + -1
		goto U
	}
V:
	E = 0
	if h == 27 {
		goto W
	}
	if h != 16 {
		r = E
		goto j
	}
W:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[40]))), 0, 1))))
	if bQ != 112 {
		r = E
		goto j
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[41]))), 0, 1))))
	if bR != 108 {
		r = E
		goto j
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[42]))), 0, 1))))
	if bS == 95 {
		goto X
	}
	ar = 0
Y:
	r = ar
j:
	if r == 0 {
		goto o
	}
	bT = *I(p.Add(a, u(e)))
	F = 0
	G = Fn64572(m, bT, 512, F, F)
	a = m.M
	if G == F {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = r
	bU = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = bU
o:
	bV = *I(p.Add(a, u(e)))
	H = 0
	as = Fn64572(m, bV, 128, H, H)
	a = m.M
	if as == H {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 357
Z:
	y = 38
aa:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[39]))), 0, 1))))
	if at == 47 {
		goto p
	}
	if at == 92 {
		goto p
	}
	K = -1
	au = y + K
	if au != K {
		y = au
		goto aa
	}
	av = K
ab:
	aw = av + 510619
	L = 0
	bW = *I(p.Add(a, u(e)))
	N = Fn64572(m, bW, 64, L, L)
	a = m.M
	if N == L {
		goto ac
	}
	if aw != 0 {
		goto ad
	}
	O = 9359917
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	bX = Fn9478(m, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = bX
ac:
	ax = 27380
	P = 0
	bY = *I(p.Add(a, u(e)))
	Q = Fn64572(m, bY, 256, P, P)
	a = m.M
	if Q == P {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ax
	bZ = Fn9478(m, ax)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = bZ
af:
	b0 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+28)) = g
	*I(p.Add(a, v(u(c))+24)) = b0
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = 0
	b1 = Fn9627(m, e, 13362, c+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto ag
	}
	b6 = Fn9629(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
X:
	ar = 305676
	goto Y
ag:
	b3 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = Fn9629(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
p:
	av = y
	goto ab
ad:
	O = aw
	goto ae
A:
	f = Fn9626(m, c+72)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = 0
	az = Fn64572(m, cd, 65536, R, R)
	a = m.M
	if az == R {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 1
ah:
	ce = *I(p.Add(a, u(f)))
	T = 0
	aA = Fn64572(m, ce, 2, T, T)
	a = m.M
	if aA == T {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 13287
ai:
	l = 38
aj:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[39]))), 0, 1))))
	if aB == 47 {
		goto ak
	}
	if aB != 92 {
		l = l + -1
		goto aj
	}
ak:
	U = 0
	if l == 27 {
		goto al
	}
	if l != 16 {
		s = U
		goto k
	}
al:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[40]))), 0, 1))))
	if cf != 112 {
		s = U
		goto k
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[41]))), 0, 1))))
	if cg != 108 {
		s = U
		goto k
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[42]))), 0, 1))))
	if ch == 95 {
		goto am
	}
	aC = 0
an:
	s = aC
k:
	if s == 0 {
		goto q
	}
	ci = *I(p.Add(a, u(f)))
	V = 0
	W = Fn64572(m, ci, 512, V, V)
	a = m.M
	if W == V {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = s
	cj = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = cj
q:
	ck = *I(p.Add(a, u(f)))
	X = 0
	aD = Fn64572(m, ck, 128, X, X)
	a = m.M
	if aD == X {
		goto ao
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 345
ao:
	z = 38
ap:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[39]))), 0, 1))))
	if aE == 47 {
		goto r
	}
	if aE == 92 {
		goto r
	}
	Y = -1
	aF = z + Y
	if aF != Y {
		z = aF
		goto ap
	}
	Z = Y
aq:
	cl = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, cl, 64, aa, aa)
	a = m.M
	if ab == aa {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 37 - Z
	*I(p.Add(a, u(ab))) = Z + 510619
ar:
	cm = *I(p.Add(a, u(f)))
	ac = 0
	ad = Fn64572(m, cm, 256, ac, ac)
	a = m.M
	if ad == ac {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 18
	*I(p.Add(a, u(ad))) = 27380
as:
	*I(p.Add(a, u(c))) = 0
	cn = Fn9627(m, f, 13287, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto at
	}
	cs = Fn9629(m, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
am:
	aC = 305676
	goto an
at:
	cp = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = Fn9629(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
r:
	Z = z
	goto aq
}
func Fn45114(m *base.Module) int32 {
	a := m.M
	var a4, b, a5, a6, a7, a8, c, a9, ba, A, aB, bb, C, aC, g, aD i
	var D, bc, bd, be, aE, q, bf, E, F, bg, bh, G, aF, w, aG, K i
	var aH, L, bi, N, O, bj, P, Q, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, d, bt, bu, R, aI, bv, S, aJ, l, aK, T, bw, bx, by, aL i
	var r, bz, U, V, bA, bB, W, aM, x, aN, X, aO, Y, bC, Z, aa i
	var bD, ab, ac, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, e i
	var bQ, bR, ad, aP, bS, ae, aQ, n, aR, af, bT, bU, bV, aS, s, bW i
	var ag, ah, bX, bY, ai, aT, y, aU, aj, aV, ak, bZ, al, am, b0, an i
	var ao, b1, b2, b3, b4, b5, b6, b7, b8, b9, f, ca, cb, ap, aW, cc i
	var aq, aX, o, aY, ar, cd, ce, cf, aZ, t, cg, as, at, ch, ci, au i
	var a0, z, a1, av, a2, aw, cj, ax, ay, ck, az, aA, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, a3 i
	var cy, cz, cA, cB j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5, bk, bn, bp, br, bE, bH, bJ, bM, bO, b1, b4, b6, b8, cl, co
	_, _, _, _ = cq, cs, cu, cw
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	a5 = Fn45101(m, 18380760)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18380760, 4))) = 11014216
	*I(p.Add(a, k[43])) = 18380760
	*H(p.Add(a, base.MemoryEA(m, 0, 18380912, 2))) = h(a7)
	a8 = i(*B(p.Add(a, k[44])))
	if a8 != 0 {
		goto t
	}
	c = Fn9626(m, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = 0
	aB = Fn64572(m, ba, 65536, A, A)
	a = m.M
	if aB == A {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 1
u:
	bb = *I(p.Add(a, u(c)))
	C = 0
	aC = Fn64572(m, bb, 2, C, C)
	a = m.M
	if aC == C {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 10203
v:
	g = 31
w:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[45]))), 0, 1))))
	if aD == 47 {
		goto g
	}
	if aD == 92 {
		goto g
	}
	g = g + -1
	goto w
a:
	return 0
h:
	m.G0 = b + 16
	return a3
b:
	a3 = 1
	goto h
x:
	cw = Fn9629(m, c)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
t:
	bp = Fn45101(m, 18380916)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 0
	*I(p.Add(a, k[46])) = 18380916
	*I(p.Add(a, base.MemoryEA(m, 0, 18380916, 4))) = 11014264
	bs = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381044, 1))))
	if bs != 0 {
		goto y
	}
	d = Fn9626(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = 0
	aI = Fn64572(m, bu, 65536, R, R)
	a = m.M
	if aI == R {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 1
z:
	bv = *I(p.Add(a, u(d)))
	S = 0
	aJ = Fn64572(m, bv, 2, S, S)
	a = m.M
	if aJ == S {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 10204
A:
	l = 31
B:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[45]))), 0, 1))))
	if aK == 47 {
		goto i
	}
	if aK == 92 {
		goto i
	}
	l = l + -1
	goto B
g:
	D = 0
	if g == 26 {
		goto C
	}
	if g != 16 {
		q = D
		goto c
	}
C:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[47]))), 0, 1))))
	if bc != 112 {
		q = D
		goto c
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[48]))), 0, 1))))
	if bd != 108 {
		q = D
		goto c
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[49]))), 0, 1))))
	if be == 95 {
		goto D
	}
	aE = 0
E:
	q = aE
c:
	if q == 0 {
		goto j
	}
	bf = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, bf, 512, E, E)
	a = m.M
	if F == E {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = q
	bg = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = bg
j:
	bh = *I(p.Add(a, u(c)))
	G = 0
	aF = Fn64572(m, bh, 128, G, G)
	a = m.M
	if aF == G {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 367
F:
	w = 31
G:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[45]))), 0, 1))))
	if aG == 47 {
		goto k
	}
	if aG == 92 {
		goto k
	}
	K = -1
	aH = w + K
	if aH != K {
		w = aH
		goto G
	}
	L = K
H:
	bi = *I(p.Add(a, u(c)))
	N = 0
	O = Fn64572(m, bi, 64, N, N)
	a = m.M
	if O == N {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 30 - L
	*I(p.Add(a, u(O))) = L + 508703
I:
	bj = *I(p.Add(a, u(c)))
	P = 0
	Q = Fn64572(m, bj, 256, P, P)
	a = m.M
	if Q == P {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 14
	*I(p.Add(a, u(Q))) = 85552
J:
	bk = Fn9627(m, c, 10203, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto K
	}
	goto x
D:
	aE = 305676
	goto E
K:
	bm = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = Fn9629(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
k:
	L = w
	goto H
L:
	cu = Fn9629(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
y:
	bJ = Fn45101(m, 18381068)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18381548, 4))) = 18381068
	*I(p.Add(a, k[50])) = 11014320
	bM = Fn45101(m, 18381220)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	*I(p.Add(a, k[51])) = 18381220
	*I(p.Add(a, k[52])) = 11014372
	bP = i(*B(p.Add(a, k[53])))
	if bP != 0 {
		goto M
	}
	e = Fn9626(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = 0
	aP = Fn64572(m, bR, 65536, ad, ad)
	a = m.M
	if aP == ad {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 1
N:
	bS = *I(p.Add(a, u(e)))
	ae = 0
	aQ = Fn64572(m, bS, 2, ae, ae)
	a = m.M
	if aQ == ae {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 10205
O:
	n = 31
P:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[45]))), 0, 1))))
	if aR == 47 {
		goto l
	}
	if aR == 92 {
		goto l
	}
	n = n + -1
	goto P
i:
	T = 0
	if l == 26 {
		goto Q
	}
	if l != 16 {
		r = T
		goto d
	}
Q:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[47]))), 0, 1))))
	if bw != 112 {
		r = T
		goto d
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[48]))), 0, 1))))
	if bx != 108 {
		r = T
		goto d
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[49]))), 0, 1))))
	if by == 95 {
		goto R
	}
	aL = 0
S:
	r = aL
d:
	if r == 0 {
		goto m
	}
	bz = *I(p.Add(a, u(d)))
	U = 0
	V = Fn64572(m, bz, 512, U, U)
	a = m.M
	if V == U {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = r
	bA = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = bA
m:
	bB = *I(p.Add(a, u(d)))
	W = 0
	aM = Fn64572(m, bB, 128, W, W)
	a = m.M
	if aM == W {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 373
T:
	x = 31
U:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[45]))), 0, 1))))
	if aN == 47 {
		goto n
	}
	if aN == 92 {
		goto n
	}
	X = -1
	aO = x + X
	if aO != X {
		x = aO
		goto U
	}
	Y = X
V:
	bC = *I(p.Add(a, u(d)))
	Z = 0
	aa = Fn64572(m, bC, 64, Z, Z)
	a = m.M
	if aa == Z {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 30 - Y
	*I(p.Add(a, u(aa))) = Y + 508703
W:
	bD = *I(p.Add(a, u(d)))
	ab = 0
	ac = Fn64572(m, bD, 256, ab, ab)
	a = m.M
	if ac == ab {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 14
	*I(p.Add(a, u(ac))) = 85552
X:
	bE = Fn9627(m, d, 10204, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto Y
	}
	goto L
R:
	aL = 305676
	goto S
Y:
	bG = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = Fn9629(m, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
n:
	Y = x
	goto V
Z:
	cs = Fn9629(m, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
M:
	b6 = Fn45101(m, 18381372)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	*I(p.Add(a, k[54])) = 18381372
	*I(p.Add(a, k[55])) = 11014428
	b9 = i(*B(p.Add(a, k[56])))
	if b9 != 0 {
		a3 = bL
		goto h
	}
	f = Fn9626(m, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ap = 0
	aW = Fn64572(m, cb, 65536, ap, ap)
	a = m.M
	if aW == ap {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 1
aa:
	cc = *I(p.Add(a, u(f)))
	aq = 0
	aX = Fn64572(m, cc, 2, aq, aq)
	a = m.M
	if aX == aq {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = 10206
ab:
	o = 31
ac:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[45]))), 0, 1))))
	if aY == 47 {
		goto o
	}
	if aY == 92 {
		goto o
	}
	o = o + -1
	goto ac
l:
	af = 0
	if n == 26 {
		goto ad
	}
	if n != 16 {
		s = af
		goto e
	}
ad:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[47]))), 0, 1))))
	if bT != 112 {
		s = af
		goto e
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[48]))), 0, 1))))
	if bU != 108 {
		s = af
		goto e
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[49]))), 0, 1))))
	if bV == 95 {
		goto ae
	}
	aS = 0
af:
	s = aS
e:
	if s == 0 {
		goto p
	}
	bW = *I(p.Add(a, u(e)))
	ag = 0
	ah = Fn64572(m, bW, 512, ag, ag)
	a = m.M
	if ah == ag {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = s
	bX = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = bX
p:
	bY = *I(p.Add(a, u(e)))
	ai = 0
	aT = Fn64572(m, bY, 128, ai, ai)
	a = m.M
	if aT == ai {
		goto ag
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 380
ag:
	y = 31
ah:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[45]))), 0, 1))))
	if aU == 47 {
		goto q
	}
	if aU == 92 {
		goto q
	}
	aj = -1
	aV = y + aj
	if aV != aj {
		y = aV
		goto ah
	}
	ak = aj
ai:
	bZ = *I(p.Add(a, u(e)))
	al = 0
	am = Fn64572(m, bZ, 64, al, al)
	a = m.M
	if am == al {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 30 - ak
	*I(p.Add(a, u(am))) = ak + 508703
aj:
	b0 = *I(p.Add(a, u(e)))
	an = 0
	ao = Fn64572(m, b0, 256, an, an)
	a = m.M
	if ao == an {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 14
	*I(p.Add(a, u(ao))) = 85552
ak:
	b1 = Fn9627(m, e, 10205, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto al
	}
	goto Z
ae:
	aS = 305676
	goto af
al:
	b3 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b4 = Fn9629(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
q:
	ak = y
	goto ai
o:
	ar = 0
	if o == 26 {
		goto am
	}
	if o != 16 {
		t = ar
		goto f
	}
am:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[47]))), 0, 1))))
	if cd != 112 {
		t = ar
		goto f
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[48]))), 0, 1))))
	if ce != 108 {
		t = ar
		goto f
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[49]))), 0, 1))))
	if cf == 95 {
		goto an
	}
	aZ = 0
ao:
	t = aZ
f:
	if t == 0 {
		goto r
	}
	cg = *I(p.Add(a, u(f)))
	as = 0
	at = Fn64572(m, cg, 512, as, as)
	a = m.M
	if at == as {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = t
	ch = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = ch
r:
	ci = *I(p.Add(a, u(f)))
	au = 0
	a0 = Fn64572(m, ci, 128, au, au)
	a = m.M
	if a0 == au {
		goto ap
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = 386
ap:
	z = 31
aq:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[45]))), 0, 1))))
	if a1 == 47 {
		goto s
	}
	if a1 == 92 {
		goto s
	}
	av = -1
	a2 = z + av
	if a2 != av {
		z = a2
		goto aq
	}
	aw = av
ar:
	cj = *I(p.Add(a, u(f)))
	ax = 0
	ay = Fn64572(m, cj, 64, ax, ax)
	a = m.M
	if ay == ax {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 30 - aw
	*I(p.Add(a, u(ay))) = aw + 508703
as:
	ck = *I(p.Add(a, u(f)))
	az = 0
	aA = Fn64572(m, ck, 256, az, az)
	a = m.M
	if aA == az {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = 14
	*I(p.Add(a, u(aA))) = 85552
at:
	cl = Fn9627(m, f, 10206, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto au
	}
	cq = Fn9629(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
an:
	aZ = 305676
	goto ao
au:
	cn = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	co = Fn9629(m, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
s:
	aw = z
	goto ar
}
func Fn53643(m *base.Module, l0 int32) {
	a := m.M
	var R, d, S, T, V, W, X, c, Y, n, Z, o, q, aa, r, s i
	var t, w, x, y, z, ab, ac, ad, A, ae, C, D, e, af, ag, ah i
	var ai, aj, ak, E, al, am, an, ao, ap, F, G, K, L, f, N, aq i
	var O, ar, as, P, g, at, au, av, aw, ax, ay, Q, l, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL j
	_, _, _, _ = al, au, aA, aI
	R = m.G0
	d = R - 32
	m.G0 = d
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	switch S + -4 {
	case 0, 2:
		goto d
	default:
	}
	Fn58989(m, 0, 504031, 2001)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	c = W + X*9120
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	n = -16843010
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = n
	Z = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 34, 4))) = n
	o = *I(p.Add(a, v(u(l0))+64))
	if o == V {
		goto e
	}
	q = 0
	*I(p.Add(a, v(u(l0))+64)) = q
	aa = *I(p.Add(a, v(u(l0))+8))
	r = aa & 131071
	if u(r) < 1025 {
		z = q
		goto f
	}
	s = 0
	t = 1024
g:
	w = 1
	x = s + w
	y = t << (uint(w) % 32)
	if u(y) < u(r) {
		s = x
		t = y
		goto g
	}
	z = x
f:
	Fn55757(m, c, o, z, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	*B(p.Add(a, v(u(l0))+73)) = b(ac)
	ad = i(*H(p.Add(a, v(u(l0))+12)))
	A = l0 + 14
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	C = ae << 16
	D = (ad | C) & 131071
	if D != 0 {
		goto h
	}
	e = 16384
i:
	*H(p.Add(a, v(u(l0))+12)) = h(e)
	af = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = af&-131072 | e
	ag = i(u(e|C&16515072) >> 16)
	*B(p.Add(a, u(A))) = b(ag)
e:
	ah = *I(p.Add(a, v(u(l0))+80))
	if ah == 0 {
		goto c
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if ai == 9 {
		goto c
	}
	aj = *I(p.Add(a, v(u(l0))+80))
	Fn53503(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	E = 0
	*I(p.Add(a, v(u(l0))+88)) = E
	*I(p.Add(a, v(u(l0))+80)) = E
	*J(p.Add(a, u(l0))) = -1
	al = base.AtomicFence(m)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	if u(an) <= u(am) {
		goto b
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8964), 4)))))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8968, 4)))
	if u(ap) <= u(ao) {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+228))
	G = *I(p.Add(a, v(u(c))+224))
	if u(G) <= u(F) {
		goto b
	}
	K = *I(p.Add(a, v(u(c))+232))
	L = 12
	f = K + F*L
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	if u(l0) < u(N) {
		goto k
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(l0) < u(N+aq*264) {
		goto l
	}
k:
	O = f + 12
	if u(O) < u(K+G*L) {
		f = O
		goto j
	}
b:
	ar = 3
	*B(p.Add(a, v(u(l0))+21)) = b(ar)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 2048
	*I(p.Add(a, v(u(d))+16)) = 504031
	aK = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, u(d))) = aK
	Fn52839(m, c+64, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	P = 0
	*I(p.Add(a, v(u(l0))+28)) = P
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8944, 4)))
	*I(p.Add(a, v(u(l0))+32)) = g
	if g == P {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = l0
m:
	*I(p.Add(a, v(u(c))+v(k[57]))) = l0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8948, 4)))
	if at != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+v(k[58]))) = l0
n:
	au = 8952
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8952), 4)))))
	aw = av + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8952), 4))), u(aw))
o:
	aD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4))), u(aD))
	aE = base.AtomicLoad32_8u(m, c, i(92))
	if aE != 1 {
		goto p
	}
	aF = 0
	base.AtomicStore32_8(m, c, i(92), aF)
	aG = *I(p.Add(a, v(u(c))+68))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = aJ + 1
p:
	m.G0 = d + 32
	return
a:
	return
h:
	e = D
	goto i
l:
	ax = 3
	*B(p.Add(a, v(u(l0))+21)) = b(ax)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 2042
	*I(p.Add(a, v(u(d))+24)) = 504031
	aL = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(d))+8)) = aL
	Fn52839(m, c+64, d+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+32)) = Q
	l = *I(p.Add(a, v(u(c))+v(k[60])))
	*I(p.Add(a, v(u(l0))+28)) = l
	if l == Q {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = l0
q:
	*I(p.Add(a, v(u(c))+v(k[60]))) = l0
	az = *I(p.Add(a, v(u(c))+v(k[61])))
	if az != 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+v(k[61]))) = l0
r:
	aA = 8964
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8964), 4)))))
	aC = aB + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8964), 4))), u(aC))
	goto o
}
func Fn53646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, c, ax, ay, d, K, az, g, y, aA, L, aB, aC, z, aD, aE i
	var aF, N, O, aG, o, f, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, P, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, A, bd, be, bf, Q, bg, bh, bi, bj i
	var bk, bl, bm, e, bn, bo, bp, bq, R, br, bs, bt, bu, S, bv, bw i
	var C, bx, r, by, bz, bA, bB, T, V, bC, bD, W, X, D, Y, E i
	var bE, bF, Z, bG, bH, bI, bJ, bK, aa, bL, bM, bN, bO, ab, bP, bQ i
	var bR, bS, ac, bT, ad, bU, ae, af, s, bV, bW, bX, bY, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var ci, cj, ck, cl, cm, t, cn, co, ag, ah, ai, cp, aj, cq, cr, cs i
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, l i
	var ak, F, al, q, n, w, am, an, ao, ap, aq, ar, as, G, cC, at j
	var au, av, cD, cE, x, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aS, a4, a7, bb, bc, bk, bv, bE, b3, ca, ch, cu
	aw = m.G0
	c = aw - 128
	m.G0 = c
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	d = ax + ay*9120
	K = i(*B(p.Add(a, v(u(l0))+21)))
	if u(K+-1) < 2 {
		goto l
	}
	if K != 0 {
		goto m
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = *J(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 252, 4)))
	Fn52871(m, c+104, y+16, c+127)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = c + 48
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	al = 0
	q = 4294967295
	n = 32
	w = ak&q*1048577 + j(v(ak)>>(uint(n)%64)) ^ 1653893711
	am = j(v(w) >> (uint(n) % 64))
	an = j(v(F) >> (uint(n) % 64))
	ao = w & q
	ap = F & q
	aq = ao * ap
	ar = j(v(aq)>>(uint(n)%64)) + ao*an
	as = ar&q + am*ap
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = al*F + al*w + am*an + j(v(ar)>>(uint(n)%64)) + j(v(as)>>(uint(n)%64))
	*J(p.Add(a, u(L))) = as<<(uint(n)%64) | aq&q
	G = *J(p.Add(a, v(u(c))+104))
	cC = *J(p.Add(a, v(u(c))+56))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	z = 0
	aD = base.AtomicLoad32_8u(m, l0, i(20))
	if aD != 0 {
		l = z
		goto b
	}
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	if aE != 0 {
		l = z
		goto b
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if l1 != 0 {
		goto n
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aF != 0 {
		goto o
	}
n:
	if at == 0 {
		o = 0
		goto e
	}
	l = 0
b:
	m.G0 = c + 128
	return l
m:
	g = l0 + 240
	goto i
l:
	g = d + 192
	goto i
a:
	return 0
p:
	Fn58989(m, 1437902, 504031, 1853)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 535591, 504031, 1777)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = w - G*cC
	if v(au) < v(G) {
		goto s
	}
	av = G
t:
	f = aC + (aB+-1)&base.I32_wrap_i64(au-av)*72
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(aH))
	aI = base.AtomicLoad32_8u(m, g, i(16))
	if aI != 1 {
		goto u
	}
	aJ = 0
	base.AtomicStore32_8(m, g, i(16), aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = aN + 1
u:
	*I(p.Add(a, v(u(c))+108)) = 1791
	*I(p.Add(a, v(u(c))+104)) = 504031
	cD = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+40)) = cD
	Fn58611(m, f, 0, c+40)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+100)) = 1792
	*I(p.Add(a, v(u(c))+96)) = 504031
	cE = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+32)) = cE
	Fn53641(m, g, c+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	x = *J(p.Add(a, v(u(l0))+48))
	aQ = base.AtomicLoad32_8u(m, l0, i(20))
	if aQ != 0 {
		goto c
	}
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	if aR != 0 {
		goto c
	}
	if l1 != 0 {
		goto v
	}
	aS = base.B2i32(x == 0)
	if x == 0 {
		goto w
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aT == 0 {
		goto c
	}
w:
	if x == 0 {
		goto f
	}
	aU = i(*B(p.Add(a, v(u(l0))+21)))
	if aU == 5 {
		goto f
	}
	Fn53659(m, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	A = 0
	if o == A {
		l = A
		goto b
	}
	C = A
j:
	Fn53709(m, o)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	l = C
	goto b
o:
	N = i(*B(p.Add(a, v(u(l0))+21)))
	if at == 0 {
		goto x
	}
	if N&255 != 5 {
		l = z
		goto b
	}
y:
	O = Fn9060(m, 1, 112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if O == 0 {
		goto r
	}
	o = O
	goto e
x:
	if N&255 != 5 {
		o = 0
		goto e
	}
	goto y
s:
	av = 0
	goto t
g:
	cw = 6
	*B(p.Add(a, v(u(l0))+21)) = b(cw)
	Fn53643(m, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto z
	}
	l = 1
	goto b
A:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	*I(p.Add(a, v(u(c))+108)) = 1849
	*I(p.Add(a, v(u(c))+104)) = 504031
	cF = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+24)) = cF
	Fn58611(m, f, 0, c+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 1851
	*I(p.Add(a, v(u(c))+88)) = 504031
	cG = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+16)) = cG
	Fn53641(m, g, c+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn53661(m, d, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+24)) = 0
	cH = *J(p.Add(a, v(u(e))+48))
	if cH == 0 {
		goto B
	}
	T = 2
C:
	*B(p.Add(a, v(u(e))+21)) = b(T)
	cI = j(*U(p.Add(a, u(e))))
	cJ = j(*U(p.Add(a, v(u(e))+4)))
	V = *I(p.Add(a, v(u(d))+252))
	cK = Fn53662(m, cI*1048577+cJ^1653893711, V)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	W = bD + base.I32_wrap_i64(cK)<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if X != 0 {
		goto D
	}
	*I(p.Add(a, u(W))) = e
E:
	if r == 0 {
		goto F
	}
	*I(p.Add(a, v(u(e))+56)) = r
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4))) = E
	if E == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4))) = e
H:
	*I(p.Add(a, v(u(r))+60)) = e
	bE = 9016
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(9016), 4)))))
	Z = 1
	bG = bF + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(9016), 4))), u(bG))
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 4616, 8)))
	cM = j(*U(p.Add(a, v(u(e))+8)))
	*J(p.Add(a, v(u(d))+v(k[62]))) = cL + cM&131071
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	if bH != Z {
		goto k
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9024, 4)))
	*I(p.Add(a, v(u(d))+v(k[63]))) = bI + 1
	bJ = *I(p.Add(a, v(u(d))+v(k[64])))
	bK = *I(p.Add(a, v(u(e))+60))
	if bJ != bK {
		goto k
	}
	*I(p.Add(a, v(u(d))+v(k[64]))) = e
k:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(9016), 4)))))
	if u(aa) < 513 {
		goto I
	}
	Fn53653(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(c))+84)) = 1920
	*I(p.Add(a, v(u(c))+80)) = 504031
	cN = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+8)) = cN
	ab = d + 192
	Fn53641(m, ab, c+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn53659(m, f)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = i(*B(p.Add(a, v(u(e))+21)))
	if bR == 1 {
		goto J
	}
	Fn54928(m, l0, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
J:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))) = b(ac)
	*I(p.Add(a, v(u(l0))+64)) = ac
	bT = i(*H(p.Add(a, v(u(l0))+12)))
	ad = l0 + 14
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	ae = bU << 16
	af = (bT | ae) & 131071
	if af != 0 {
		goto K
	}
	s = 16384
L:
	*H(p.Add(a, v(u(l0))+12)) = h(s)
	bV = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = bV&-131072 | s
	bW = i(u(s|ae&16515072) >> 16)
	*B(p.Add(a, u(ad))) = b(bW)
	bX = 3
	base.AtomicStore32_8(m, e, i(20), bX)
	bY = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(192), 4))), u(bY))
	bZ = base.AtomicLoad32_8u(m, d, i(208))
	if bZ != 1 {
		goto M
	}
	b0 = 0
	base.AtomicStore32_8(m, d, i(208), b0)
	b1 = *I(p.Add(a, v(u(d))+196))
	Fn57688(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = 0
	b4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = b4 + 1
M:
	b5 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(b5))
	b6 = base.AtomicLoad32_8u(m, g, i(16))
	if b6 != 1 {
		goto N
	}
	b7 = 0
	base.AtomicStore32_8(m, g, i(16), b7)
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 0
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = cb + 1
N:
	cc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(cc))
	cd = base.AtomicLoad32_8u(m, d, i(60))
	if cd != 1 {
		goto O
	}
	ce = 0
	base.AtomicStore32_8(m, d, i(60), ce)
	cf = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 0
	ci = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = ci + 1
O:
	Fn53830(m, l0, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, v(u(e))+64))
	cl = *I(p.Add(a, v(u(e))+8))
	cm = *I(p.Add(a, k[65]))
	t = Fn59035(m, c, ck, cl&131071, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, v(u(e))+64))
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4))) = t<<(uint(ag)%32) | t&ah<<(uint(ai)%32) | (i(u(t)>>(uint(ai)%32))&ah | i(u(t)>>(uint(ag)%32)))
	*I(p.Add(a, v(u(c))+76)) = 1978
	*I(p.Add(a, v(u(c))+72)) = 504031
	cO = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, u(c))) = cO
	Fn53641(m, ab, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aj = 0
	base.AtomicStore32_8(m, e, i(20), aj)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(192), 4))), u(aj))
	cq = base.AtomicLoad32_8u(m, d, i(208))
	if cq != 1 {
		goto g
	}
	cr = 0
	base.AtomicStore32_8(m, d, i(208), cr)
	cs = *I(p.Add(a, v(u(d))+196))
	Fn57688(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = cv + 1
	goto g
f:
	if o != 0 {
		goto P
	}
	bd = Fn53642(m, l0, l1, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(bf))
	Q = 1
	bg = base.AtomicLoad32_8u(m, d, i(60))
	if bg != Q {
		goto Q
	}
	bh = 0
	base.AtomicStore32_8(m, d, i(60), bh)
	bi = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 0
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bl + 1
Q:
	if bd == 0 {
		l = Q
		goto b
	}
	Fn53830(m, l0, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
c:
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if aW != 0 {
		goto R
	}
	aX = 0
	base.AtomicStore32_8(m, f, i(5), aX)
R:
	aY = 0
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if aZ == aY {
		goto S
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if a0 != -268435456 {
		goto T
	}
S:
	P = 536870912
	a1 = 0
	a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(P)))
	if a2+P <= a1 {
		goto q
	}
	a3 = base.AtomicLoad32_8u(m, f, i(4))
	if a3 != 1 {
		goto d
	}
	a4 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, f, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	Fn57688(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = a8 + 1
	goto d
v:
	if x == 0 {
		goto f
	}
	goto c
T:
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if a9 == -536870912 {
		goto U
	}
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if ba != -805306368 {
		goto V
	}
U:
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(536870912))))
	goto d
V:
	bc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(1))))
	goto d
P:
	e = Fn53660(m, o, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn53642(m, l0, l1, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto A
	}
	bq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(bq))
	R = 1
	br = base.AtomicLoad32_8u(m, d, i(60))
	if br != R {
		C = R
		goto j
	}
	bs = 0
	base.AtomicStore32_8(m, d, i(60), bs)
	bt = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	S = 1
	bv = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bw + S
	C = S
	goto j
B:
	T = 1
	goto C
D:
	D = X
W:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if Y != 0 {
		D = Y
		goto W
	}
	*I(p.Add(a, v(u(D))+24)) = e
	goto E
F:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	Fn53652(m, e, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto h
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 9012, 4))) = e
	goto H
I:
	if aa != 512 {
		goto h
	}
	Fn53654(m, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
K:
	s = af
	goto L
z:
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
}
func Fn54157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, at, N, O, au, av, aw, ax, ay, az, aA, aB, f, aC, aD i
	var P, aE, aF, aG, aH, aI, aJ, aK, aL, Q, aM, g, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, h, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, R, bb, bc, bd, be, bf, k, bg, bh, T, bi i
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, r, s, bv, t i
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, l, bK i
	var bL, U, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, V, e, w, x i
	var y, bW, W, bX, bY, bZ, b0, b1, b2, X, Y, z, Z, A, b3, aa i
	var ab, C, n, b4, b5, ac, b6, b7, D, b8, ad, ae, c, b9, af, E i
	var ag, ah, ca, cb, ai, cc, cd, F, ce, cf, cg, aj, ch, ci, cj, ck i
	var ak, o, cl, al, am, q, cm, cn, d, co, cp, G, cq, cr, cs, ct i
	var cu, H, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, an i
	var cI, cJ, cK, ao, cL, cM, J, cN, cO, cP, cQ, cR, cS, cT, cU, ap i
	var K, cV, cW, cX, cY, cZ, c0, c1, c2, aq, L, c3, c4, c5, c6, c7 i
	var c8, c9, da, ar i
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl j
	_, _, _, _, _, _, _, _ = aF, a2, bj, bN, cl, cO, cW, c4
	as = m.G0
	b = as - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if at != 0 {
		goto o
	}
	N = *I(p.Add(a, v(u(l0))+52))
	O = 1023
	if u(i(u(N)>>10)&O) <= u(i(u(N)>>20)&O) {
		goto b
	}
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 232, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto p
	}
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 196, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	f = Fn11138(m, b+12, 307376)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	aD = *I(p.Add(a, v(u(l0))+48))
	if aD&32768 != 0 {
		goto q
	}
	P = -3
r:
	aE = *I(p.Add(a, v(u(l0))+52))
	aF = Fn46384(m, aA, f, (P+i(u(aE)>>20)&1023)&65535)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto s
	}
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bU {
		goto b
	}
	bV = *I(p.Add(a, u(f)))
	Fn9058(m, bV)
	a = m.M
b:
	V = 0
	e = l0
	w = V
	x = V
t:
	y = x & 65535
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	if bW&128 != 0 {
		goto u
	}
	W = -3
v:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if u(y) < u((W+i(u(bX)>>10)&1023)&65535) {
		goto w
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	if bY == 0 {
		goto x
	}
	*I(p.Add(a, v(u(b))+16)) = b + 28
	*I(p.Add(a, v(u(b))+12)) = b + 24
	Fn54158(m, b+12, 0, 964703)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn54158(m, b+12, 1, 964560)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn54158(m, b+12, 2, 810724)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
x:
	m.G0 = b + 32
	return
p:
	*I(p.Add(a, u(b))) = -1
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 196, 4)))
	Q = m.T0[aL].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	g = Fn11138(m, b+12, 307376)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, Q, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto y
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aV {
		goto z
	}
	aW = *I(p.Add(a, u(g)))
	Fn9058(m, aW)
	a = m.M
z:
	if aQ == 0 {
		goto g
	}
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 196, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto h
	}
	h = Fn11138(m, b+12, 307376)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto h
	}
	a2 = Fn46405(m, aZ, h, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto A
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a7 {
		goto g
	}
	a8 = *I(p.Add(a, u(h)))
	Fn9058(m, a8)
	a = m.M
g:
	a9 = *I(p.Add(a, u(b)))
	ba = i(*B(p.Add(a, v(u(l0))+49)))
	if ba&128 != 0 {
		goto B
	}
	R = 65533
C:
	bb = *I(p.Add(a, v(u(l0))+52))
	if u(a9) <= u((R+i(u(bb)>>20)&1023)&65535) {
		goto i
	}
	bc = *I(p.Add(a, u(l1)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 196, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto j
	}
	k = Fn11138(m, b+12, 307376)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto j
	}
	bh = *I(p.Add(a, v(u(l0))+48))
	if bh&32768 != 0 {
		goto D
	}
	T = -3
E:
	bi = *I(p.Add(a, v(u(l0))+52))
	bj = Fn46384(m, be, k, (T+i(u(bi)>>20)&1023)&65535)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto F
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bo {
		goto i
	}
	bp = *I(p.Add(a, u(k)))
	Fn9058(m, bp)
	a = m.M
i:
	bq = *I(p.Add(a, u(l1)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 348, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	r = bu
G:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bv = *I(p.Add(a, v(u(l0))+20))
	t = Fn9646(m, b+12, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn54130(m, t, s)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto H
	}
	bD = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < bD {
		goto I
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bF = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
I:
	if bx == 0 {
		r = r + 4
		goto G
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 104, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, s)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto k
	}
	l = Fn11138(m, b+12, 307376)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+48))
	if bL&32768 != 0 {
		goto J
	}
	U = -3
K:
	bM = *I(p.Add(a, v(u(l0))+52))
	bN = Fn46384(m, bI, l, (U+i(u(bM)>>20)&1023)&65535)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto L
	}
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bS {
		goto b
	}
	bT = *I(p.Add(a, u(l)))
	Fn9058(m, bT)
	a = m.M
	goto b
a:
	return
s:
	aH = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aI {
		goto M
	}
	aJ = *I(p.Add(a, u(f)))
	Fn9058(m, aJ)
	a = m.M
M:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
q:
	P = -2
	goto r
y:
	aS = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aT {
		goto N
	}
	aU = *I(p.Add(a, u(g)))
	Fn9058(m, aU)
	a = m.M
N:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
A:
	a4 = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a5 {
		goto O
	}
	a6 = *I(p.Add(a, u(h)))
	Fn9058(m, a6)
	a = m.M
O:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
B:
	R = 65534
	goto C
F:
	bl = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bm {
		goto P
	}
	bn = *I(p.Add(a, u(k)))
	Fn9058(m, bn)
	a = m.M
P:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
j:
	goto a
D:
	T = -2
	goto E
H:
	bz = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < bA {
		goto Q
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bC = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
L:
	bP = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bQ {
		goto R
	}
	bR = *I(p.Add(a, u(l)))
	Fn9058(m, bR)
	a = m.M
R:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
k:
	goto a
J:
	U = -2
	goto K
w:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	X = *I(p.Add(a, v(u(b))+24))
	Y = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	if z == Y {
		C = Y
		goto l
	}
	if y != 0 {
		goto S
	}
	C = z
l:
	n = b2 + y*24
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+-148)), 0, 4)))
	ac = X + b5
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 112, 4)))
	D = m.T0[b7].(func(*base.Module, i) i)(m, ac)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ad == ae {
		goto T
	}
	c = ad
U:
	b9 = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ag = E + 32
	if E != 0 {
		goto V
	}
	ah = b9
W:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca+-48)), 0, 4)))
	ai = ah + cb
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 20, 4)))
	F = m.T0[cd].(func(*base.Module, i) i)(m, ai)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if cg < 0 {
		goto X
	}
	aj = F
Y:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 112, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 32, 4)))
	cj = m.T0[ci].(func(*base.Module, i, i, i) i)(m, af, aj, C)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		q = ag
		goto Z
	}
	ak = c + 4
	o = *I(p.Add(a, v(u(D))+4))
	cl = base.B2i32(c == o)
	if c == o {
		goto aa
	}
	al = ak
ab:
	if c == o {
		goto ac
	}
	am = ak
ad:
	if am != ae {
		c = al
		goto U
	}
T:
	q = 0
Z:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 280, 4)))
	d = m.T0[cn].(func(*base.Module, i) i)(m, q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if cp == 0 {
		goto m
	}
	G = Fn11138(m, b+12, 307979)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 40, 4)))
	ct = m.T0[cs].(func(*base.Module, i, i) i)(m, d, G)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	if ct != 0 {
		an = 0
		goto ae
	}
	H = Fn11138(m, b, 84561)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	cw = *I(p.Add(a, u(d)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 40, 4)))
	cy = m.T0[cx].(func(*base.Module, i, i) i)(m, d, H)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto af
	}
	cG = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < cG {
		goto ag
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn9058(m, cH)
	a = m.M
ag:
	an = cy ^ 1
ae:
	cI = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < cI {
		goto ah
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, cJ)
	a = m.M
ah:
	if an == 0 {
		goto m
	}
	Fn54155(m, n, q)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
m:
	ao = *I(p.Add(a, v(u(b))+28))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 128, 4)))
	if cL == 0 {
		goto d
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	J = Fn11138(m, b+12, 124234)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn46345(m, d, J, cM)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto ai
	}
	cT = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < cT {
		goto aj
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn9058(m, cU)
	a = m.M
aj:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 1))))
	if 253 < u((ap+-1)&255) {
		goto n
	}
	K = Fn11138(m, b+12, 486622)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn46345(m, d, K, ap)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto ak
	}
	c1 = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < c1 {
		goto n
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9058(m, c2)
	a = m.M
n:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 21, 1))))
	if 253 < u((aq+-1)&255) {
		goto d
	}
	L = Fn11138(m, b+12, 473157)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn46345(m, d, L, aq)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto al
	}
	c9 = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < c9 {
		goto d
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, da)
	a = m.M
d:
	ar = 1
	e = ao
	w = w + ar
	x = x + ar
	goto t
u:
	W = -2
	goto v
S:
	Z = w
	A = z
am:
	b3 = Fn9478(m, A)
	a = m.M
	aa = A + b3 + 1
	ab = Z + -1
	if ab != 0 {
		Z = ab
		A = aa
		goto am
	}
	C = aa
	goto l
V:
	ah = ag
	goto W
X:
	aj = cf
	goto Y
aa:
	al = c
	goto ab
ac:
	am = o
	goto ad
c:
	cD = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < cE {
		goto an
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, cF)
	a = m.M
an:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto a
af:
	cA = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < cB {
		goto ao
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn9058(m, cC)
	a = m.M
ao:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto c
ai:
	cQ = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < cR {
		goto ap
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn9058(m, cS)
	a = m.M
ap:
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
ak:
	cY = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < cZ {
		goto aq
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9058(m, c0)
	a = m.M
aq:
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto a
al:
	c6 = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < c7 {
		goto ar
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, c8)
	a = m.M
ar:
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn55456(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, ao, b, ap, aq, ar, as, at, au, P, Q, av, h, aw, ax, ay i
	var az, aA, aB, aC, aD, l, aE, aF, aG, aH, aI, e, aJ, aK, n, aL i
	var aM, o, aN, aO, aP, aQ, aR, aS, f, aT, aU, q, aV, aW, r, aX i
	var R, aY, T, x, y, V, W, X, Y, Z, aa, aZ, a0, g, a1, a2 i
	var a3, ab, a4, a5, z, a6, a7, a8, A, a9, ba, bb, bc, bd, C, be i
	var ac, bf, bg, bh, bi, bj, bk, bl, bm, bn, D, bo, bp, c, E, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, F, bC, bD, bE, bF i
	var bG, G, bH, ad, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, H, bR, bS i
	var K, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, ae i
	var b7, b8, L, b9, ca, cb, af, cc, cd, d, ce, cf, ag, cg, ch, ah i
	var ci, cj, ck, cl, ai, aj, cm, cn, N, co, cp, cq, cr, cs, ct, cu i
	var cv, cw, s, cx, ak, cy, al, cz, cA, cB, cC, cD, cE, cF, cG, cH i
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, t, dc i
	var dd, de, am, w, df, dg, dh, O i
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aA, aC, aO, aR, aX, br, bu, bx, bU, bX, b0, cc, cp, cs, cu
	_, _, _, _, _, _, _, _, _, _, _ = cx, cz, cC, cL, cR, cZ, c4, c6, c8, dd, dg
	an = 0
	ao = m.G0
	b = ao - 256
	m.G0 = b
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	aq = base.AtomicLoad32_8u(m, ap, i(72))
	if aq != 0 {
		O = an
		goto i
	}
	ar = Fn55455(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = Fn23878(m, l0, 1, 2, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		goto o
	}
	P = 1205
	Q = 0
	Fn52178(m, P, Q, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	O = P
i:
	m.G0 = b + 256
	return O
o:
	h = Fn52838(m, b+104, 3, 11977)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	ax = Fn9639(m, h+4, 162246, 34)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto p
	}
	aC = Fn59015(m, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l
	base.MemoryFill(m, b+60, i(0), i(40))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = aE
	*I(p.Add(a, v(u(l))+184)) = b + 56
	*I(p.Add(a, v(u(b))+52)) = 0
	*J(p.Add(a, v(u(b))+44)) = 0
	aF = Fn46820(m, l, b+44, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto q
	}
	*I(p.Add(a, u(b))) = 162428
	Fn52178(m, 1815, 0, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 10281964
	Fn15035(m, l0+776, b+104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	am = 1815
r:
	w = *I(p.Add(a, v(u(b))+44))
	if w == 0 {
		goto s
	}
	*I(p.Add(a, v(u(b))+48)) = w
	df = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, w, df-w)
	a = m.M
s:
	dg = Fn46843(m, b+56)
	a = m.M
	dh = m.ExcPending
	if dh == 0 {
		O = am
		goto i
	}
b:
	return 0
p:
	az = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn59015(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto b
t:
	am = 0
	goto r
a:
	db = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if t == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = t
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	Fn9018(m, t, dc-t)
	a = m.M
u:
	dd = Fn46843(m, b+56)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto b
q:
	e = b + 108
	aJ = *I(p.Add(a, v(u(b))+48))
	aK = *I(p.Add(a, v(u(b))+44))
	n = aK
v:
	if n != aJ {
		goto w
	}
	aL = *I(p.Add(a, k[66]))
	aM = 1
	base.AtomicStore32_8(m, aL, i(72), aM)
	o = Fn52838(m, b+104, 3, 11977)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	aO = Fn9639(m, o+4, 162281, 35)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto x
	}
	c8 = Fn59015(m, o)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 10281964
	Fn15035(m, l0+776, b+104)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto t
w:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 84, 4)))
	q = m.T0[aU].(func(*base.Module, i) i)(m, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	aX = base.B2i32(r < 0)
	if r < 0 {
		goto y
	}
	R = r
z:
	if R != 6 {
		goto c
	}
	aY = *I(p.Add(a, u(q)))
	if r < 0 {
		goto A
	}
	T = q
B:
	x = T
	y = 11162694
	V = 6
C:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if W != X {
		goto D
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		x = x + Y
		y = y + Y
		V = Z
		goto C
	}
	aa = 0
E:
	if aa != 0 {
		goto c
	}
	aZ = *I(p.Add(a, u(f)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 72, 4)))
	g = m.T0[a0].(func(*base.Module, i) i)(m, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(f)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+-48)), 0, 4)))
	ab = f + a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	z = m.T0[a5].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	*I(p.Add(a, v(u(b))+40)) = -1
	A = Fn11138(m, b+104, 459957)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, g, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto g
	}
	if bc == 0 {
		D = 1
		goto j
	}
	C = Fn11138(m, b+24, 459957)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto g
	}
	ac = Fn46405(m, g, C, b+40)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto F
	}
	bm = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bm {
		D = ac
		goto j
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, bn)
	a = m.M
	D = ac
j:
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < bo {
		goto G
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bp)
	a = m.M
G:
	if a8 < 0 {
		goto H
	}
	c = z
I:
	if D == 0 {
		goto J
	}
	E = Fn52838(m, b+104, 1, 11974)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150416
	br = Fn9639(m, e, 1549954, 41)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto k
	}
	bt = Fn9478(m, c)
	a = m.M
	bu = Fn9639(m, e, c, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto k
	}
	c6 = Fn59015(m, E)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
c:
	n = n + 4
	goto v
x:
	aQ = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = Fn59015(m, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
y:
	R = aW
	goto z
A:
	T = aY
	goto B
D:
	aa = W - X
	goto E
g:
	bj = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < bk {
		goto K
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bl)
	a = m.M
K:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto a
F:
	bg = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bh {
		goto L
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, bi)
	a = m.M
L:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto g
H:
	c = a7
	goto I
J:
	bz = *I(p.Add(a, v(u(b))+40))
	bA = Fn53477(m, bz, c, 0, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	F = Fn11138(m, b+104, 140802)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, u(g)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 40, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i) i)(m, g, F)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto h
	}
	if bF == 0 {
		H = 1
		goto l
	}
	G = Fn11138(m, b+24, 140802)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto h
	}
	ad = Fn46405(m, g, G, b+20)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto M
	}
	bP = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bP {
		H = ad
		goto l
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, bQ)
	a = m.M
	H = ad
l:
	bR = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < bR {
		goto N
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, bS)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	K = Fn52838(m, b+104, 1, 11974)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 11150416
	bU = Fn9639(m, e, 1549909, 44)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto m
	}
	bW = Fn9478(m, c)
	a = m.M
	bX = Fn9639(m, e, c, bW)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto m
	}
	c4 = Fn59015(m, K)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
k:
	bw = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = Fn59015(m, E)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto a
h:
	bM = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < bN {
		goto P
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, bO)
	a = m.M
P:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto a
M:
	bJ = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bK {
		goto Q
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, bL)
	a = m.M
Q:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto h
O:
	b2 = *I(p.Add(a, u(f)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 108, 4)))
	b4 = m.T0[b3].(func(*base.Module, i) i)(m, f)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+24)) = 0
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 16, 4)))
	L = m.T0[b8].(func(*base.Module, i) i)(m, ae+4)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if cb < 0 {
		goto R
	}
	af = L
S:
	cc = Fn7951(m, b+24, af)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	d = *I(p.Add(a, k[67]))
	*I(p.Add(a, v(u(b))+108)) = 2766
	*I(p.Add(a, v(u(b))+104)) = 513028
	dq = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+8)) = dq
	Fn52839(m, d, b+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	cf = *I(p.Add(a, v(u(b))+40))
	ag = 0
	cg = Fn53477(m, cf, c, ag, ag)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	if cg != 0 {
		goto n
	}
	ah = 0
	ci = *I(p.Add(a, v(u(b))+40))
	cj = *I(p.Add(a, v(u(b))+20))
	ck = *I(p.Add(a, v(u(b))+24))
	cl = i(*S(p.Add(a, v(u(b))+35)))
	if cl < ah {
		goto T
	}
	ai = b + 24
U:
	aj = 0
	cm = Fn53472(m, ah, 4, ci, cj, c, ai, aj, aj)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto e
	}
	if cm == 10 {
		goto n
	}
	N = Fn52838(m, b+104, 1, 11974)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 11150416
	cp = Fn9639(m, e, 1546025, 27)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto f
	}
	cr = Fn9478(m, c)
	a = m.M
	cs = Fn9639(m, e, c, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	cu = Fn9639(m, e, 1545209, 7)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto f
	}
	cw = *I(p.Add(a, v(u(b))+24))
	s = i(*S(p.Add(a, v(u(b))+35)))
	cx = base.B2i32(s < 0)
	if s < 0 {
		goto V
	}
	ak = b + 24
W:
	cy = *I(p.Add(a, v(u(b))+28))
	if s < 0 {
		goto X
	}
	al = s
Y:
	cz = Fn9639(m, e, ak, al)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto f
	}
	cR = Fn59015(m, N)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
n:
	cT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(cT))
	cU = base.AtomicLoad32_8u(m, d, i(28))
	if cU != 1 {
		goto Z
	}
	cV = 0
	base.AtomicStore32_8(m, d, i(28), cV)
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto aa
	}
	cZ = 0
	c0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = c0 + 1
Z:
	c1 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < c1 {
		goto c
	}
	c2 = *I(p.Add(a, v(u(b))+24))
	c3 = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, c2, c3&2147483647)
	a = m.M
	goto c
m:
	bZ = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = Fn59015(m, K)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto a
d:
	cN = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cO {
		goto ab
	}
	cP = *I(p.Add(a, v(u(b))+24))
	cQ = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto a
R:
	af = ca
	goto S
e:
	cE = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(cF))
	cG = base.AtomicLoad32_8u(m, d, i(28))
	if cG != 1 {
		goto ac
	}
	cH = 0
	base.AtomicStore32_8(m, d, i(28), cH)
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto ad
	}
	cL = 0
	cM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = cM + 1
ac:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto d
T:
	ai = ck
	goto U
f:
	cB = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cC = Fn59015(m, N)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto e
V:
	ak = cw
	goto W
X:
	al = cy
	goto Y
ad:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, aL, aM, O, c, h, w, e, aN, aO, aP, P, x, Q, o i
	var q, R, S, T, aQ, aR, d, aS, aT, aU, V, y, z, aV, aW, aX i
	var aY, W, X, aZ, Y, r, Z, a0, a1, a2, a3, a4, a5, a6, a7, aa i
	var A, a8, a9, ab, ba, ac, bb, ad, f, bc, ae, bd, be, af, bf, bg i
	var ag, ah, bh, C, D, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, E, ai, F, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, aj i
	var ak, al, am i
	var bF, an, G, ao, bG, g, ap, bH, H, aq, l, ar, as, s, at, au j
	var av, aw, ax, K, bI, ay, az, L, aA, n, aB, aC, t, aD, aE, aF j
	var aG, aH, N, bJ, aI, aJ j
	_, _, _, _, _, _ = aM, aW, a5, bp, bv, bD
	aK = m.G0
	b = aK - 96
	m.G0 = b
	if l3 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 618
	*I(p.Add(a, v(u(b))+56)) = 503253
	bF = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+48)) = bF
	Fn52839(m, l0+96, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0+l2*24, i(280), 4))), base.Ui32(i(1))))
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	if l2 == O+-10 {
		r = l1
		Z = O
		goto f
	}
	c = l1
	h = l2
	w = l2 * 12
g:
	e = l0 + w
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+9048, i(0), 4)))))
	if 15 < u(aN) {
		goto h
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if u(aP) <= u(aO) {
		goto c
	}
h:
	P = e + 9040
	x = i(1024) << (uint(h) % 32)
	if x&c != 0 {
		goto i
	}
	Q = x
j:
	o = c + Q
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 34, 4)))
	R = 24
	S = 65280
	T = 8
	if q<<(uint(R)%32)|q&S<<(uint(T)%32)|(i(u(q)>>(uint(T)%32))&S|i(u(q)>>(uint(R)%32))) != -16 {
		goto k
	}
	aQ = *I(p.Add(a, u(o)))
	if h != aQ {
		goto c
	}
	Fn55756(m, P, o)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(o))+34)) = -1
l:
	W = h + 1
	X = i(-1024) << (uint(W) % 32) & c
	aZ = 0
	Y = *I(p.Add(a, k[68]))
	if base.B2i32(h == Y+-11) == aZ {
		c = X
		h = W
		w = w + 12
		goto g
	}
	r = X
	Z = Y
f:
	if l3 != 0 {
		aa = Z
		goto m
	}
	a0 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(a0))
	a1 = base.AtomicLoad32_8u(m, l0, i(124))
	if a1 != 1 {
		goto n
	}
	a2 = 0
	base.AtomicStore32_8(m, l0, i(124), a2)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn57688(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = a6 + 1
n:
	a7 = *I(p.Add(a, k[68]))
	aa = a7
m:
	an = 0
	A = 14870720
	G = an
	ao = an
o:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(A+base.I32_wrap_i64(j(v(base.I64_extend_i32_u(i(u(r)>>(uint(aa)%32))))>>(uint(G)%64)))&255<<6)), 0, 8)))
	g = bG ^ ao
	ap = G + 8
	if ap != 64 {
		A = A + 8
		G = ap
		ao = g
		goto o
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if (a8+-1)&r != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 340
	*I(p.Add(a, v(u(b))+64)) = 503253
	bH = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+40)) = bH
	Fn52839(m, l0+128, b+40)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	Fn52871(m, b+72, ab+16, b+95)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ac = b + 16
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	aq = 0
	l = 32
	ar = j(v(g) >> (uint(l) % 64))
	as = j(v(H) >> (uint(l) % 64))
	s = 4294967295
	at = g & s
	au = H & s
	av = at * au
	aw = j(v(av)>>(uint(l)%64)) + at*as
	ax = aw&s + ar*au
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = aq*H + aq*g + ar*as + j(v(aw)>>(uint(l)%64)) + j(v(ax)>>(uint(l)%64))
	*J(p.Add(a, u(ac))) = ax<<(uint(l)%64) | av&s
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+72))
	bI = *J(p.Add(a, v(u(b))+24))
	ay = g - K*bI
	if v(ay) < v(K) {
		goto q
	}
	az = K
r:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bb+base.I32_wrap_i64(ay-az)<<2)), 0, 4)))
	if ad == 0 {
		goto s
	}
	f = ad
t:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	if bc == r {
		goto u
	}
	ae = *I(p.Add(a, v(u(f))+24))
	if ae != 0 {
		f = ae
		goto t
	}
s:
	Fn58989(m, 426456, 503253, 346)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 96
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 4))) = -251658241
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = ai
	aj = e + i(k[69])
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = F
	if F == ai {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 152, 4))) = c
v:
	*I(p.Add(a, u(aj))) = c
	am = e + i(k[70])
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if bu != 0 {
		goto w
	}
	*I(p.Add(a, u(am))) = c
w:
	bv = 0
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	bx = bw + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), u(bx))
	if l3 != 0 {
		goto b
	}
	by = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(by))
	bz = base.AtomicLoad32_8u(m, l0, i(124))
	if bz != 1 {
		goto b
	}
	bA = 0
	base.AtomicStore32_8(m, l0, i(124), bA)
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn57688(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 0
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bE + 1
	goto b
c:
	E = e + 9048
	goto d
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[69]))), 0, 4)))
	if d == 0 {
		goto c
	}
	Fn55756(m, P, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 34, 4))) = -1
	aT = Fn55758(m, l0, o, d, h, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto l
	}
	*I(p.Add(a, u(d))) = h
	*I(p.Add(a, v(u(d))+34)) = -251658241
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4))) = V
	ak = e + i(k[69])
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = y
	if y == V {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 152, 4))) = d
x:
	z = e + 9048
	*I(p.Add(a, u(ak))) = d
	al = e + i(k[70])
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if aV != 0 {
		goto y
	}
	*I(p.Add(a, u(al))) = d
y:
	aW = 0
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	aY = aX + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(aY))
	E = z
	goto d
i:
	Q = 0 - x
	goto j
z:
	Fn58989(m, 751000, 503253, 347)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 1451373, 503253, 338)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	be = i(*B(p.Add(a, v(u(f))+21)))
	if be != 6 {
		goto z
	}
	af = *I(p.Add(a, v(u(l0))+256))
	Fn52871(m, b+72, af+16, b+95)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	L = *J(p.Add(a, v(u(b))+80))
	aA = 0
	n = 32
	aB = j(v(g) >> (uint(n) % 64))
	aC = j(v(L) >> (uint(n) % 64))
	t = 4294967295
	aD = g & t
	aE = L & t
	aF = aD * aE
	aG = j(v(aF)>>(uint(n)%64)) + aD*aC
	aH = aG&t + aB*aE
	*J(p.Add(a, v(u(b))+8)) = aA*L + aA*g + aB*aC + j(v(aG)>>(uint(n)%64)) + j(v(aH)>>(uint(n)%64))
	*J(p.Add(a, u(b))) = aH<<(uint(n)%64) | aF&t
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	N = *J(p.Add(a, v(u(b))+72))
	bJ = *J(p.Add(a, v(u(b))+8))
	aI = g - N*bJ
	if v(aI) < v(N) {
		goto A
	}
	aJ = N
B:
	ag = bg + base.I32_wrap_i64(aI-aJ)<<2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah != f {
		goto C
	}
	bh = *I(p.Add(a, v(u(f))+24))
	*I(p.Add(a, u(ag))) = bh
D:
	bk = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(128), 4))), u(bk))
	bl = base.AtomicLoad32_8u(m, l0, i(156))
	if bl != 1 {
		goto E
	}
	bm = 0
	base.AtomicStore32_8(m, l0, i(156), bm)
	bn = *I(p.Add(a, v(u(l0))+132))
	Fn57688(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bq + 1
E:
	Fn53643(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
q:
	az = 0
	goto r
C:
	C = ah
F:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if D == f {
		goto G
	}
	if D != 0 {
		C = D
		goto F
	}
	Fn58989(m, 1059465, 503253, 351)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = 0
	goto B
G:
	bj = *I(p.Add(a, v(u(f))+24))
	*I(p.Add(a, v(u(C))+24)) = bj
	goto D
}
func Fn56829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a4, c, an, a5, l, a6, a7, w, ao, a8, S, a9, T, ba, bb, bc i
	var f, V, ap, bd, n, aq, be, bf, ar, W, x, y, z, A, C, bg i
	var bh, as, bi, bj, bk, at, X, bl, Y, bm, bn, bo, bp, au, av, o i
	var bq, aw, br, bs, bt, g, bu, Z, bv, bw, D, bx, by, bz, bA, aa i
	var bB, bC, bD, q, bE, ab, bF, ax, E, ay, az, aA, bG, bH, bI, aB i
	var bJ, bK, bL, aC, ac, bM, bN, F, ad, bO, bP, bQ, r, G, aD, aE i
	var aF, aG, bR, ae, bS, aH, K, aI, aJ, af, bT, aK, ag, aL, d, bU i
	var aM, aN, aO, aP, L, N, e, O, bV, bW, P, aQ, aR, aS, s, ah i
	var bX, bY, aT, t, aU, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, aV, cj, ck, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ai i
	var cE, cF, cG, aW, aj, cH, cI, cJ, cK, ak, cL, cM, aX, cN, aY, cO i
	var cP, cQ, cR, cS i
	var cT, cU, al, cV, am, Q, cW, aZ, R, a0, a1, a2, cX, a3 j
	_, _ = bi, bJ
	a4 = m.G0
	c = a4 - 112
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = a5
j:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+41)), 0, 1))))
	if a6&32 != 0 {
		goto k
	}
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if a7 == l4 {
		goto l
	}
k:
	l = l + 96
	goto j
m:
	V = 0
	ap = *I(p.Add(a, v(u(l3))+24))
	if ap == V {
		W = V
		goto d
	}
	bd = *I(p.Add(a, v(u(l3))+28))
	n = bd
	aq = ap
n:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+41)), 0, 1))))
	if be&32 != 0 {
		goto e
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if bf != l4 {
		goto e
	}
	W = n
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	y = 24
	z = 65280
	A = 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 48, 4)))
	as = i(u(bh)>>1) & 15
	if as != 0 {
		goto o
	}
	cT = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = cT
p:
	*I(p.Add(a, v(u(c))+36)) = C<<(uint(y)%32) | C&z<<(uint(A)%32) | (i(u(C)>>(uint(A)%32))&z | i(u(C)>>(uint(y)%32)))
	*I(p.Add(a, v(u(c))+32)) = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	*I(p.Add(a, v(u(c))+28)) = l2
	*I(p.Add(a, v(u(c))+24)) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 433
	*I(p.Add(a, v(u(c))+76)) = 504208
	cU = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+8)) = cU
	Y = 0
	bm = Fn53750(m, c+32, c+40, 2, Y, Y, c+8, an, Y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = bm
	bo = Fn56844(m, c+20)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	av = au
	o = au
q:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if o != av+bq<<3 {
		goto r
	}
	ak = 10
f:
	Fn57541(m, l5+8, bo, 4, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if cM == 3 {
		goto s
	}
	aX = *I(p.Add(a, v(u(l0))+20))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 64, 4)))
	if cN != 0 {
		goto t
	}
	aY = 0
u:
	cO = *I(p.Add(a, v(u(l0))+12))
	cP = *I(p.Add(a, v(u(l0))+8))
	cQ = *I(p.Add(a, v(u(l0))+16))
	cR = *I(p.Add(a, u(l0)))
	Fn57764(m, aY, cO, cP, cQ, l4, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
s:
	m.G0 = c + 112
	return ak
l:
	w = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l+52)), 0, 4)))
	if ao == w {
		f = w
		goto c
	}
	a8 = *I(p.Add(a, v(u(l3))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 1828, 4)))
	if S == 0 {
		f = w
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 104, 2))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9+i(u(T)>>3))), 0, 1))))
	if i(u(ba)>>(uint(T&7)%32))&1 == 0 {
		f = w
		goto c
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 36, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+T<<2)), 0, 4)))
	f = bc
c:
	goto m
v:
	W = V
	goto d
e:
	ar = aq + -1
	if ar != 0 {
		n = n + 96
		aq = ar
		goto n
	}
	goto v
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = i(512) << (uint(as) % 32) & 130048
	bi = 0
	bj = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	at = (bj | bk<<16) & 131071
	if at != 0 {
		goto w
	}
	X = 147456
x:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 2))) = h(X)
	bl = i(u(X) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(bl)
	goto p
w:
	X = at | 131072
	goto x
b:
	return 0
y:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 156, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(br+bs)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Z = *I(p.Add(a, u(o)))
	bv = *I(p.Add(a, v(u(c))+20))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 184, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 40, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 4)))
	al = *J(p.Add(a, v(u(l1))+48))
	Fn56688(m, c+20, al)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *I(p.Add(a, v(u(c))+20))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 184, 4)))
	aa = bx + -1
	bB = *I(p.Add(a, v(u(c))+24))
	Fn57541(m, bA+50, aa, 4, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *I(p.Add(a, v(u(c))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 184, 4)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 96, 1))))
	ab = 8
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 97, 1))))
	ax = bE<<(uint(ab)%32) | bF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = ax
	E = *I(p.Add(a, v(u(q))+92))
	ay = 24
	az = 65280
	aA = E<<(uint(ay)%32) | E&az<<(uint(ab)%32) | (i(u(E)>>(uint(ab)%32))&az | i(u(E)>>(uint(ay)%32)))
	*I(p.Add(a, v(u(c))+96)) = aA
	if aA == -1 {
		goto C
	}
	if u(ax) <= 37 {
		goto y
	}
C:
	bG = *I(p.Add(a, k[71]))
	if u((bG+-1)&(q+92)) <= 37 {
		goto z
	}
	bH = *I(p.Add(a, v(u(l2))+20))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 48, 4)))
	aB = i(u(bI)>>1) & 15
	if aB != 0 {
		goto D
	}
	cV = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = cV
E:
	am = *J(p.Add(a, v(u(c))+96))
	if base.I32_wrap_i64(am) != -1 {
		goto F
	}
	ag = Z
	R = am
g:
	*J(p.Add(a, v(u(c))+96)) = R
	a0 = -4294967296
	*J(p.Add(a, v(u(c))+88)) = a0
	*I(p.Add(a, v(u(c))+84)) = l2
	*I(p.Add(a, v(u(c))+80)) = g
	aL = 0
	*I(p.Add(a, v(u(c))+76)) = aL
	*J(p.Add(a, v(u(c))+68)) = a0
	*I(p.Add(a, v(u(c))+64)) = l2
	*I(p.Add(a, v(u(c))+60)) = g
	*I(p.Add(a, v(u(c))+56)) = aL
	d = Fn9015(m, 131072, 9685386)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if d != 0 {
		goto G
	}
	ak = 13
	goto f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = i(512) << (uint(aB) % 32) & 130048
	bJ = 0
	bK = i(*H(p.Add(a, k[72])))
	bL = i(*B(p.Add(a, k[73])))
	aC = (bK | bL<<16) & 131071
	if aC != 0 {
		goto H
	}
	ac = 147456
I:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 2))) = h(ac)
	bM = i(u(ac) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 110, 1))) = b(bM)
	goto E
H:
	ac = aC | 131072
	goto I
F:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	F = Z
	Q = am
J:
	*I(p.Add(a, v(u(c))+56)) = bN
	*U(p.Add(a, v(u(c))+60)) = u(Q)
	*I(p.Add(a, v(u(c))+80)) = 57
	*I(p.Add(a, v(u(c))+76)) = 500576
	cW = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, u(c))) = cW
	ad = 0
	bO = Fn53750(m, c+56, c+104, 2, ad, ad, c, g, ad)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 184, 4)))
	r = bQ + base.I32_wrap_i64(j(v(Q)>>32))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 54, 4)))
	aD = 24
	aE = 65280
	aF = 8
	aG = G<<(uint(aD)%32) | G&aE<<(uint(aF)%32) | (i(u(G)>>(uint(aF)%32))&aE | i(u(G)>>(uint(aD)%32)))
	if u(F) < u(aG) {
		ag = F
		R = Q
		goto g
	}
	bR = i(*B(p.Add(a, v(u(r))+10)))
	ae = 8
	bS = i(*B(p.Add(a, v(u(r))+11)))
	aH = bR<<(uint(ae)%32) | bS
	K = *I(p.Add(a, v(u(r))+6))
	aI = 24
	aJ = 65280
	af = K<<(uint(aI)%32) | K&aJ<<(uint(ae)%32) | (i(u(K)>>(uint(ae)%32))&aJ | i(u(K)>>(uint(aI)%32)))
	if af == -1 {
		goto K
	}
	if u(aH) <= 37 {
		goto A
	}
K:
	bT = *I(p.Add(a, k[71]))
	if u((bT+-1)&(r+6)) <= 37 {
		goto B
	}
	aK = F - aG
	aZ = base.I64_extend_i32_u(aH)<<32 | base.I64_extend_i32_u(af)
	if af != -1 {
		F = aK
		Q = aZ
		goto J
	}
	ag = aK
	R = aZ
	goto g
G:
	aM = 24
	aN = 65280
	aO = 8
	aP = D<<(uint(aM)%32) | D&aN<<(uint(aO)%32) | (i(u(D)>>(uint(aO)%32))&aN | i(u(D)>>(uint(aM)%32)))
	L = q + 88
	*I(p.Add(a, v(u(c))+52)) = d
	N = ag
	e = bu
	O = bt + Z
	a1 = R
L:
	if e == 0 {
		goto h
	}
	a2 = 4294967295
	if a1&a2 == a2 {
		goto h
	}
	Fn56830(m, c+76, c+96)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, v(u(c))+76))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 54, 4)))
	aQ = 24
	aR = 65280
	aS = 8
	s = P<<(uint(aQ)%32) | P&aR<<(uint(aS)%32) | (i(u(P)>>(uint(aS)%32))&aR | i(u(P)>>(uint(aQ)%32)))
	ah = s - N
	if N != 0 {
		goto M
	}
	if u(ah) <= u(e) {
		goto N
	}
M:
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+104)) = s
	bX = Fn56856(m, l2, c+76, 0, c+104, c+52, g)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aT = d + N
	if u(e) < u(ah) {
		goto O
	}
	t = ah
P:
	if t == 0 {
		goto Q
	}
	base.MemoryCopy(m, aT, O, t)
Q:
	*I(p.Add(a, v(u(c))+52)) = aT + t
	aU = Fn56685(m, l2, c+20, l1, d, bX, c+56, g, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aU != 10 {
		aW = aU
		goto i
	}
	b0 = *I(p.Add(a, v(u(c))+76))
	b1 = *I(p.Add(a, v(u(c))+56))
	b2 = *I(p.Add(a, v(u(c))+80))
	Fn54501(m, L, b0, b1, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, v(u(c))+76))
	b5 = *I(p.Add(a, v(u(c))+80))
	Fn54504(m, L, b4, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn56686(m, c+76, al)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(c))+76))
	b9 = *I(p.Add(a, v(u(c))+80))
	Fn57541(m, b8+44, aa, 4, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, v(u(c))+56))
	Fn56813(m, c+76, c+56)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, v(u(c))+76))
	ce = *I(p.Add(a, v(u(c))+80))
	Fn54503(m, cb+12, cd, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, v(u(c))+56))
	ch = *I(p.Add(a, v(u(c))+60))
	Fn57541(m, cg+62, aP, 4, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ai = t
R:
	Fn56795(m, c+104, c+56)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, v(u(c))+96)) = a3
	aj = 0
	*I(p.Add(a, v(u(c))+56)) = aj
	*I(p.Add(a, v(u(c))+76)) = aj
	N = aj
	e = e - ai
	O = O + ai
	a1 = a3
	goto L
i:
	Fn9016(m, d)
	a = m.M
	ak = aW
	goto f
h:
	Fn9016(m, d)
	a = m.M
	cG = *I(p.Add(a, v(u(f))+4))
	av = cG
	o = o + 8
	goto q
a:
	cF = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, d)
	a = m.M
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto b
N:
	aV = Fn56685(m, l2, c+20, l1, O, s, c+56, g, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aV != 10 {
		aW = aV
		goto i
	}
	if u(s) <= u(e) {
		goto S
	}
	Fn58989(m, 294973, 514604, 289)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	t = e
	goto P
S:
	Fn56686(m, c+76, al)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, v(u(c))+76))
	cn = *I(p.Add(a, v(u(c))+80))
	Fn57541(m, cm+44, aa, 4, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *I(p.Add(a, v(u(c))+76))
	cq = *I(p.Add(a, v(u(c))+56))
	cr = *I(p.Add(a, v(u(c))+80))
	Fn54501(m, L, cp, cq, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, v(u(c))+76))
	cu = *I(p.Add(a, v(u(c))+80))
	Fn54504(m, L, ct, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(c))+56))
	Fn56813(m, c+76, c+56)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *I(p.Add(a, v(u(c))+76))
	cz = *I(p.Add(a, v(u(c))+80))
	Fn54503(m, cw+12, cy, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *I(p.Add(a, v(u(c))+56))
	cC = *I(p.Add(a, v(u(c))+60))
	Fn57541(m, cB+62, aP, 4, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ai = s
	goto R
t:
	aY = aX + 64
	goto u
}
func Fn56994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bW, b, X, bX, A, w, aP, bY, bZ, aQ, C, b0, b1, b2, b3, b4 i
	var aR, aS, Y, d, n, c, e, aT, b5, b6, b7, b8, b9, ca, x, cb i
	var cc, cd, Z, aU, ce, aV, cf, aa, cg, aW, aX, ab, ch, aY, aZ, a0 i
	var a1, D, ac, a2, ad, ae, ci, cj, af, ag, E, F, a3, a4, ah, ai i
	var a5, a6, a7, a8, a9, f, g, o, q, r, ck, cl, cm, cn, G, y i
	var aj, co, ba, bb, bc, K, L, l, ak, N, O, bd, be, al, bf, am i
	var cp, an, bg, bh, ao, bi, ap, cq, bj, bk, bl, P, cr, cs, aq, ar i
	var bm, as, at, bn, ct, bo, bp, au, av, aw, cu, bq, br, ax, ay, bs i
	var az, aA, cv, bt, bu, cw, Q, R, aB, cx, bv, aC, aD, S, cy, cz i
	var bw, cA, bx, aE, aF, by, aG, aH, cB, bz, bA, cC, cD, bB, bC, T i
	var s, aI, aJ, cE, bD, bE, cF, cG, cH, aK, bF, bG, cI, cJ, cK, bH i
	var cL, bI, aL, cM, cN, cO, cP, cQ, cR, bJ, bK, cS i
	var cT, V, bL, z, aM, aN, bM, t, bN, bO, W, bP, bQ, bR, bS, bT j
	var aO, cU, bU, bV, cV, cW, cX j
	bW = m.G0
	b = bW - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 2136
	*I(p.Add(a, v(u(b))+108)) = 512797
	cT = *J(p.Add(a, v(u(b))+108))
	*J(p.Add(a, v(u(b))+24)) = cT
	X = Fn54391(m, b+116, 640, b+24)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+88)) = l1
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, v(u(b))+80)) = V
	bL = j(v(V) >> 32)
	z = V&4294967295*1048577 + bL ^ 1653893711
	*J(p.Add(a, v(u(b))+96)) = z
	A = 0
	*I(p.Add(a, v(u(b))+72)) = A
	aM = 0
	*J(p.Add(a, v(u(b))+64)) = aM
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, v(u(b))+76)) = w
	*I(p.Add(a, v(u(b))+60)) = w
	*I(p.Add(a, v(u(b))+56)) = A
	*J(p.Add(a, v(u(b))+48)) = aM
	*I(p.Add(a, v(u(b))+44)) = w
	*I(p.Add(a, v(u(b))+40)) = A
	*J(p.Add(a, v(u(b))+32)) = aM
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if aP&8192 == A {
		goto n
	}
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	C = bY + 98392
d:
	b0 = *I(p.Add(a, u(l0)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn52871(m, b+120, b1+16, b+142)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	bM = 0
	t = 32
	bN = j(v(z) >> (uint(t) % 64))
	bO = j(v(aN) >> (uint(t) % 64))
	W = 4294967295
	bP = z & W
	bQ = aN & W
	bR = bP * bQ
	bS = j(v(bR)>>(uint(t)%64)) + bP*bO
	bT = bS&W + bN*bQ
	*J(p.Add(a, v(u(b))+8)) = bM*aN + bM*z + bN*bO + j(v(bS)>>(uint(t)%64)) + j(v(bT)>>(uint(t)%64))
	*J(p.Add(a, u(b))) = bT<<(uint(t)%64) | bR&W
	b3 = *I(p.Add(a, u(C)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 40, 4)))
	aO = *J(p.Add(a, v(u(b))+120))
	cU = *J(p.Add(a, v(u(b))+8))
	bU = z - aO*cU
	if v(bU) < v(aO) {
		goto o
	}
	bV = aO
p:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b4+base.I32_wrap_i64(bU-bV)<<2)), 0, 4)))
	if aR != 0 {
		goto q
	}
	aS = 0
	q = aS
	r = aS
r:
	ck = *I(p.Add(a, v(u(b))+48))
	cl = *I(p.Add(a, v(u(b))+52))
	if ck != cl {
		goto e
	}
	cm = *I(p.Add(a, v(u(b))+64))
	cn = *I(p.Add(a, v(u(b))+68))
	if cm != cn {
		goto e
	}
	if q == r {
		goto f
	}
e:
	G = (r - q) >> 3
	if G < 1 {
		bc = 0
		goto s
	}
	y = G
t:
	aj = Fn9013(m, y<<3, 9685386)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aj != 0 {
		goto u
	}
	ba = 1
	bb = i(u(y) >> (uint(ba) % 32))
	if u(ba) < u(y) {
		y = bb
		goto t
	}
	bc = bb
s:
	Fn57042(m, q, r, G, 0, bc)
	a = m.M
v:
	K = q
w:
	if K != r {
		goto x
	}
	L = *I(p.Add(a, v(u(b))+48))
	l = *I(p.Add(a, v(u(b))+52))
	ak = *I(p.Add(a, v(u(b))+68))
	N = *I(p.Add(a, v(u(b))+64))
	O = ak - N
	bd = O >> 2
	if 1 <= bd {
		goto y
	}
	Q = l
	R = L
g:
	aB = 2
	cx = *I(p.Add(a, v(u(b))+36))
	bv = *I(p.Add(a, v(u(b))+32))
	aC = cx - bv
	aD = aC >> (uint(aB) % 32)
	S = (Q-R)>>(uint(aB)%32) + aD
	cy = *I(p.Add(a, v(u(b))+40))
	if u(S) <= u((cy-bv)>>(uint(aB)%32)) {
		bB = Q
		bC = R
		goto h
	}
	if u(S) < 1073741824 {
		goto z
	}
	Fn57043(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
n:
	bZ = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if aP&16384 != bZ {
		C = aQ + 98408
		goto d
	}
	C = aQ + 98376
	goto d
a:
	cR = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if bJ == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = bJ
A:
	bK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = bK
	Fn54065(m, X, bK)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto c
q:
	Y = 0
	d = Y
	n = aR
	c = Y
	e = Y
B:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if b5 != base.I32_wrap_i64(V) {
		f = d
		g = c
		o = e
		goto b
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if b6 != base.I32_wrap_i64(bL) {
		f = d
		g = c
		o = e
		goto b
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if u(b7) <= u(l1) {
		f = d
		g = c
		o = e
		goto b
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(l1)>>3))), 56, 1))))
	if i(1)<<(uint(l1&7)%32)&b8 == 0 {
		f = d
		g = c
		o = e
		goto b
	}
	*I(p.Add(a, v(u(b))+120)) = n
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 49, 1))))
	if b9&1 != 0 {
		goto C
	}
	Fn57040(m, b+32, b+120)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = d
	g = c
	o = e
b:
	if aT != 0 {
		d = f
		n = aT
		c = g
		e = o
		goto B
	}
	q = f
	r = g
	goto r
o:
	bV = 0
	goto p
C:
	x = *I(p.Add(a, u(n)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 296, 4)))
	if cb == 17 {
		f = d
		g = c
		o = e
		goto b
	}
	cc = i(*B(p.Add(a, v(u(x))+124)))
	if cc != 0 {
		f = d
		g = c
		o = e
		goto b
	}
	cd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(112), 4)))))
	if b0 != cd {
		f = d
		g = c
		o = e
		goto b
	}
	Z = *I(p.Add(a, v(u(x))+264))
	if Z == 0 {
		goto j
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 6240, 4)))
	if aU != 0 {
		aV = aU
		goto D
	}
	ce = *I(p.Add(a, v(u(Z))+v(k[74])))
	aV = ce
D:
	if aV < 1 {
		goto j
	}
	Fn57040(m, b+48, b+120)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	f = d
	g = c
	o = e
	goto b
j:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(200), 4)))))
	if 1 < u(aa) {
		goto E
	}
	Fn57040(m, b+64, b+120)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	f = d
	g = c
	o = e
	goto b
E:
	if u(e) <= u(c) {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = aa
	a7 = d
	a8 = c
	a9 = e
G:
	f = a7
	g = a8 + 8
	o = a9
	goto b
F:
	aW = c - d
	aX = aW >> 3
	ab = aX + 1
	if u(ab) < 536870912 {
		goto H
	}
	Fn57041(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto i
H:
	aY = 0
	aZ = e - d
	a0 = aZ >> 2
	if u(ab) < u(a0) {
		goto I
	}
	a1 = ab
J:
	if u(aZ) < 2147483640 {
		goto K
	}
	D = 536870911
L:
	if D == 0 {
		E = aY
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	ad = D << 3
	cV = j(*U(p.Add(a, v(u(ac))+28)))
	if v(base.I64_extend_i32_u(a2)+base.I64_extend_i32_u(ad)) <= v(cV) {
		af = ac
		ag = a2
		goto M
	}
	ae = Fn59052(m, w, ad)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ae == 0 {
		E = aY
		goto k
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	af = ae
	ag = cj
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4))) = ag + ad
	E = af + ag
k:
	F = E + aW
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = n
	*I(p.Add(a, u(F))) = aa
	a3 = 3
	a4 = F - aX<<(uint(a3)%32)
	if d == c {
		goto N
	}
	ah = d
	ai = a4
O:
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = cW
	a5 = 8
	a6 = ah + a5
	if a6 != c {
		ah = a6
		ai = ai + a5
		goto O
	}
N:
	a7 = a4
	a8 = F
	a9 = E + D<<(uint(a3)%32)
	goto G
I:
	a1 = a0
	goto J
K:
	D = a1
	goto L
f:
	Fn54065(m, X, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.G0 = b + 144
	return
u:
	Fn57042(m, q, r, G, aj, y)
	a = m.M
	Fn9058(m, aj)
	a = m.M
	goto v
x:
	Fn57040(m, b+48, K+4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	K = K + 8
	goto w
y:
	be = *I(p.Add(a, v(u(b))+56))
	if be-l < O {
		goto P
	}
	if N != ak {
		goto Q
	}
	ao = l
R:
	*I(p.Add(a, v(u(b))+52)) = ao
	Q = ao
	R = L
	goto g
P:
	bi = l - L
	ap = bi>>2 + bd
	if u(ap) < 1073741824 {
		goto S
	}
	Fn57043(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto i
Q:
	al = N
	bf = l
	am = l
T:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = cp
	an = 4
	bg = bf + an
	bh = al + an
	if bh != ak {
		al = bh
		bf = bg
		am = am + an
		goto T
	}
	ao = bg
	goto R
S:
	bj = be - L
	bk = bj >> 1
	if u(ap) < u(bk) {
		goto U
	}
	bl = ap
V:
	if u(bj) < 2147483644 {
		goto W
	}
	P = 1073741823
X:
	if P != 0 {
		goto Y
	}
	aq = 0
Z:
	ar = aq + bi
	bm = ar + O
	as = N
	at = ar
	bn = O
aa:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = ct
	bo = 4
	bp = bn + -4
	if bp != 0 {
		as = as + bo
		at = at + bo
		bn = bp
		goto aa
	}
	au = *I(p.Add(a, v(u(b))+52))
	if l == au {
		goto ab
	}
	av = l
	aw = bm
ac:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = cu
	bq = 4
	br = av + bq
	if br != au {
		av = br
		aw = aw + bq
		goto ac
	}
ab:
	ax = *I(p.Add(a, v(u(b))+48))
	ay = ar + (ax - l)
	bs = bm + (au - l)
	if ax == l {
		goto ad
	}
	az = ax
	aA = ay
ae:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = cv
	bt = 4
	bu = az + bt
	if bu != l {
		az = bu
		aA = aA + bt
		goto ae
	}
ad:
	*I(p.Add(a, v(u(b))+56)) = aq + P<<2
	*I(p.Add(a, v(u(b))+52)) = bs
	*I(p.Add(a, v(u(b))+48)) = ay
	Q = bs
	R = ay
	goto g
Y:
	cr = Fn57044(m, b+60, P)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aq = cr
	goto Z
U:
	bl = bk
	goto V
W:
	P = bl
	goto X
h:
	T = bC
af:
	if T == bB {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, v(u(b))+120)) = s
	aI = aD
ag:
	aJ = *I(p.Add(a, v(u(b))+32))
	if aI != 0 {
		goto ah
	}
	cE = *I(p.Add(a, v(u(b))+36))
	if u(aC) < u(cE-aJ) {
		goto ai
	}
l:
	Fn57025(m, s)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn56965(m, s, b+80)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn57040(m, b+32, b+120)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aj:
	T = T + 4
	goto af
z:
	bw = Fn57044(m, b+44, S)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bx = bw + aC
	aE = *I(p.Add(a, v(u(b))+32))
	aF = *I(p.Add(a, v(u(b))+36))
	by = bx + (aE - aF)
	if aE == aF {
		goto ak
	}
	aG = aE
	aH = by
al:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = cB
	bz = 4
	bA = aG + bz
	if bA != aF {
		aG = bA
		aH = aH + bz
		goto al
	}
ak:
	*I(p.Add(a, v(u(b))+40)) = bw + S<<2
	*I(p.Add(a, v(u(b))+36)) = bx
	*I(p.Add(a, v(u(b))+32)) = by
	cC = *I(p.Add(a, v(u(b))+52))
	cD = *I(p.Add(a, v(u(b))+48))
	bB = cC
	bC = cD
	goto h
am:
	Fn57026(m, s, aL)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aj
m:
	if aL != 0 {
		goto am
	}
	goto l
ai:
	aK = aD
	bF = aJ
an:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+aK<<2)), 0, 4)))
	cI = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 142, 2))) = h(cI)
	cJ = Fn56941(m, s, bG, b+142)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		aL = bG
		goto m
	}
	bH = aK + 1
	cL = *I(p.Add(a, v(u(b))+36))
	bI = *I(p.Add(a, v(u(b))+32))
	if u((cL-bI)>>2) <= u(bH) {
		goto l
	}
	aK = bH
	bF = bI
	goto an
ah:
	bD = aI + -1
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+bD<<2)), 0, 4)))
	cF = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 142, 2))) = h(cF)
	cG = Fn56941(m, s, bE, b+142)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		aI = bD
		goto ag
	}
	aL = bE
	goto m
}
func Fn57473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, c, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, L, aZ, N i
	var a0, s, a1, a2, Y, Z, a3, g, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, O, be, aa, bf, ab, bg, bh, l, bi, bj, bk, bl, bm, bn i
	var bo, ac, r, ad, bp, bq, ae, br, af, ag, bs, bt, bu, d, P, t i
	var ah, ai, bv, bw, bx, aj, ak, by, bz, bA, bB, bC, bD, Q, bE, bF i
	var bG, bH, bI, bJ, al, bK, bL, bM, w, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, am, z, f, bX, R, an, S, ao, bY, G, T, ap, aq i
	var A, ar, as, at, C, bZ, b0, b1, b2, b3, b4, b5, b6, au, b7, b8 i
	var b9, ca, cb, V, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, ct, x, av, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, cE, cF, cG i
	var cH, n, aw, ax, ay, az, aA, aB, aC, y, o, q, cI, cJ, D, aD j
	var aE, aF, aG, aH, aI, aJ, aK, aL, E, W, F, cK, aM, K, cL, cM j
	var aN, X, cN, cO, cP, cQ, cR j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aX, ba, bn, bp, bs, bv, by, bV, ca, cn, cB, cD, cF
	aO = m.G0
	c = aO - 1200
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1188, 4))) = 2559
	*I(p.Add(a, v(u(c))+1184)) = 503985
	cH = *J(p.Add(a, v(u(c))+1184))
	*J(p.Add(a, v(u(c))+32)) = cH
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	Fn52839(m, aP, c+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	e = *I(p.Add(a, k[75]))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 73, 1))))
	if aR != 0 {
		goto n
	}
	aS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(aS))
	aT = base.AtomicLoad32_8u(m, e, i(28))
	if aT != 1 {
		goto d
	}
	aU = 0
	base.AtomicStore32_8(m, e, i(28), aU)
	aV = *I(p.Add(a, v(u(e))+4))
	Fn57688(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = aY + 1
d:
	m.G0 = c + 1200
	return
b:
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = 0
	a0 = m.G0
	s = a0 - 16
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = L
	a1 = *I(p.Add(a, k[75]))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 160, 4)))
	Y = Fn57478(m, a2, s+12)
	a = m.M
	if Y == N {
		g = N
		goto h
	}
	Z = Fn57479(m, Y+16, s+8)
	a = m.M
	if Z == 0 {
		g = N
		goto h
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	g = a3
h:
	m.G0 = s + 16
	if g == 0 {
		goto o
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if a4&-2 != 2 {
		goto p
	}
o:
	a5 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(a5))
	a6 = base.AtomicLoad32_8u(m, e, i(28))
	if a6 != 1 {
		goto d
	}
	a7 = 0
	base.AtomicStore32_8(m, e, i(28), a7)
	a8 = *I(p.Add(a, v(u(e))+4))
	Fn57688(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = 0
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bb + 1
	goto d
p:
	if u(L+51200015) < 399999 {
		l = e
		goto e
	}
	bc = *I(p.Add(a, k[76]))
	if L == bc {
		l = e
		goto e
	}
	bd = 0
	O = *I(p.Add(a, k[77]))
	if O == bd {
		l = e
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	if 1 < u(be+-1) {
		l = e
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if aa != 0 {
		ab = aa
		goto q
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	ab = bf
q:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	aw = 56
	ax = 65280
	ay = 40
	az = 16711680
	aA = 24
	aB = 4278190080
	aC = 8
	Fn55010(m, O, l1, 9223372036854775807, n<<(uint(aw)%64)|n&ax<<(uint(ay)%64)|(n&az<<(uint(aA)%64)|n&aB<<(uint(aC)%64))|(j(v(n)>>(uint(aC)%64))&aB|j(v(n)>>(uint(aA)%64))&az|(j(v(n)>>(uint(ay)%64))&ax|j(v(n)>>(uint(aw)%64)))), 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *I(p.Add(a, k[75]))
	l = bh
e:
	*I(p.Add(a, u(g))) = 2
	bi = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(bi))
	bj = base.AtomicLoad32_8u(m, l, i(28))
	if bj != 1 {
		goto r
	}
	bk = 0
	base.AtomicStore32_8(m, l, i(28), bk)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = 0
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bo + 1
r:
	ac = c + 56
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = y
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = r
	ad = c + 68
	*I(p.Add(a, u(ac))) = ad
	*J(p.Add(a, v(u(c))+48)) = y
	*I(p.Add(a, v(u(c))+588)) = r
	*J(p.Add(a, v(u(c))+580)) = y
	*I(p.Add(a, v(u(c))+52)) = ad
	bp = 60
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	ae = 1
	br = bq + ae
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(br))
	af = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = r
	ag = c + 612
	*I(p.Add(a, u(af))) = ag
	*J(p.Add(a, v(u(c))+592)) = y
	*I(p.Add(a, v(u(c))+1132)) = r
	*J(p.Add(a, v(u(c))+1124)) = y
	*I(p.Add(a, v(u(c))+596)) = ag
	bs = 604
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	bu = bt + ae
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(bu))
	*I(p.Add(a, v(u(c))+1140)) = r
	*B(p.Add(a, v(u(c))+1138)) = b(r)
	*I(p.Add(a, v(u(c))+1152)) = r
	d = c + 48
	P = 1
	t = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = o
	ah = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(P)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = o
	ai = c + 612
	*I(p.Add(a, v(u(d))+548)) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = t
	*I(p.Add(a, u(ah))) = ai
	bv = 556
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bx = bw + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bx))
	*J(p.Add(a, u(d))) = o
	aj = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = o
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = t
	ak = c + 68
	*I(p.Add(a, v(u(d))+4)) = ak
	*I(p.Add(a, u(aj))) = ak
	by = 12
	bz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bA = bz + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bA))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = o
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bB = *I(p.Add(a, v(u(c))+1148))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB<<2)), 14862257, 1))))
	if bC != 1 {
		goto s
	}
	*I(p.Add(a, v(u(c))+1148)) = 1
s:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	if l0 == 0 {
		goto t
	}
	bE = m.G1
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(128), 4))), u(bF))
	bG = 1
	base.AtomicStore32_8(m, l1, i(117), bG)
t:
	bH = Fn53757(m, 2, l1, 52, 503985, 2646, c+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto u
	}
	Fn58989(m, 116002, 503985, 2647)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
i:
	cF = Fn53157(m, c+48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	goto d
j:
	cD = 0
	cE = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = cE + 1
	goto i
a:
	cA = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = Fn53157(m, c+48)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto b
u:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	al = i(*B(p.Add(a, v(u(l1))+21)))
	if u(al+-1) < 2 {
		goto v
	}
	if al != 0 {
		goto w
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1196, 4))) = 715
	*I(p.Add(a, v(u(c))+1192)) = 501420
	cI = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+24)) = cI
	Fn53641(m, w, c+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = i(*B(p.Add(a, v(u(l1))+21)))
	switch bO {
	case 0:
		goto x
	case 1, 2, 5:
		goto y
	default:
		D = 0
	}
z:
	bQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(bQ))
	bR = base.AtomicLoad32_8u(m, w, i(16))
	if bR != 1 {
		goto A
	}
	bS = 0
	base.AtomicStore32_8(m, w, i(16), bS)
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Fn57688(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 0
	bW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = bW + 1
A:
	aD = 56
	aE = 65280
	aF = 40
	aG = 16711680
	aH = 24
	aI = 4278190080
	aJ = 8
	if D == 0 {
		goto B
	}
	aK = D
C:
	aL = 0
	am = g + 12
	E = aK
	W = aL
	F = aL
	z = 0
D:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if f != 0 {
		goto E
	}
	if z&1 == 0 {
		goto f
	}
	if v(E) < v(W) {
		goto F
	}
	Fn58989(m, 260988, 503985, 2779)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto c
w:
	w = l1 + 240
	goto k
v:
	bL = *I(p.Add(a, k[78]))
	bM = i(*B(p.Add(a, v(u(l1))+23)))
	w = bL + bM*9120 + 192
	goto k
y:
	cJ = *J(p.Add(a, v(u(l1))+40))
	D = cJ
	goto z
x:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
B:
	aK = q<<(uint(aD)%64) | q&aE<<(uint(aF)%64) | (q&aG<<(uint(aH)%64) | q&aI<<(uint(aJ)%64)) | (j(v(q)>>(uint(aJ)%64))&aI | j(v(q)>>(uint(aH)%64))&aG | (j(v(q)>>(uint(aF)%64))&aE | j(v(q)>>(uint(aD)%64))))
	goto C
f:
	cp = *I(p.Add(a, v(u(c))+1148))
	if cp == 1 {
		goto G
	}
	Fn58989(m, 925229, 503985, 2792)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
F:
	*I(p.Add(a, v(u(c))+1196)) = 137
	*I(p.Add(a, v(u(c))+1192)) = 500527
	cN = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+16)) = cN
	Fn53641(m, l1+240, c+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+40)) = W
	cO = *J(p.Add(a, v(u(l1))+48))
	if cO != 0 {
		goto H
	}
	cf = *I(p.Add(a, k[78]))
	cg = i(*B(p.Add(a, v(u(l1))+23)))
	Fn54922(m, cf+cg*9120, l1, F)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
H:
	ci = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(240), 4))), u(ci))
	cj = base.AtomicLoad32_8u(m, l1, i(256))
	if cj != 1 {
		goto f
	}
	ck = 0
	base.AtomicStore32_8(m, l1, i(256), ck)
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	Fn57688(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = 0
	co = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[59])) = co + 1
	goto f
E:
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	R = *I(p.Add(a, v(u(f))+4))
	an = *I(p.Add(a, k[71]))
	S = an&-8 + -60
	if u(R) <= u(S) {
		goto I
	}
	ao = Fn9055(m, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	G = R
	T = ao
	ap = f + 8
J:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if u(G) < u(S) {
		goto K
	}
	A = S
L:
	if A == 0 {
		goto M
	}
	base.MemoryCopy(m, T, aq+4, A)
M:
	ar = G - A
	if ar != 0 {
		G = ar
		T = T + A
		ap = aq
		goto J
	}
	C = ao
N:
	bZ = *I(p.Add(a, u(f)))
	if bZ != 29 {
		K = E
		goto l
	}
	aM = 0
	*J(p.Add(a, v(u(Q))+16)) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(Q+-8+an)), 0, 8))) = aM
	if bD == 0 {
		K = D
		goto l
	}
	b0 = *I(p.Add(a, v(u(l1))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(b0)), 16, 8))) = 0
	K = D
l:
	cL = *J(p.Add(a, v(u(f))+16))
	if v(cL) < v(K) {
		X = F
		V = z
		goto g
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	b2 = Fn58706(m, b1, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		X = F
		V = z
		goto g
	}
	if z&1 != 0 {
		aN = F
		goto m
	}
	b4 = i(*B(p.Add(a, k[79])))
	if b4 != 0 {
		goto O
	}
	Fn58989(m, 20977, 503985, 2733)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto c
I:
	as = *I(p.Add(a, v(u(f))+8))
	if as != 0 {
		goto P
	}
	at = 0
Q:
	C = at
	goto N
K:
	A = G
	goto L
P:
	at = as + 4
	goto Q
g:
	cc = *I(p.Add(a, v(u(f))+4))
	cd = *I(p.Add(a, k[71]))
	if u(cc) <= u(cd&-8+-60) {
		goto R
	}
	Fn9058(m, C)
	a = m.M
R:
	am = f + 36
	E = K
	W = cK
	F = X
	z = V
	goto D
m:
	if C != 0 {
		goto S
	}
	au = 0
T:
	b7 = *I(p.Add(a, u(f)))
	b8 = *I(p.Add(a, v(u(g))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ca = Fn57480(m, b7, C, au, b8, b9, l1, c+48, -1, 9223372036854775807)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	X = aN
	V = 1
	goto g
O:
	cM = *J(p.Add(a, v(u(f))+16))
	aN = cM
	goto m
S:
	b6 = *I(p.Add(a, v(u(f))+4))
	au = C + b6
	goto T
G:
	Fn57561(m, c+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 2796
	*I(p.Add(a, v(u(c))+40)) = 503985
	cs = *I(p.Add(a, k[75]))
	cP = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = cP
	Fn52839(m, cs, c+8)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cQ = *J(p.Add(a, k[80]))
	if v(E) <= v(cQ) {
		goto U
	}
	*J(p.Add(a, k[80])) = E
U:
	*I(p.Add(a, u(g))) = 3
	x = *I(p.Add(a, k[75]))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 164, 4)))
	if av != 0 {
		goto V
	}
	Fn58989(m, 1082842, 503985, 2804)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
V:
	*I(p.Add(a, v(u(x))+164)) = av + -1
	cv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(cv))
	cw = base.AtomicLoad32_8u(m, x, i(28))
	if cw != 1 {
		goto i
	}
	cx = 0
	base.AtomicStore32_8(m, x, i(28), cx)
	cy = *I(p.Add(a, v(u(x))+4))
	Fn57688(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn57696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bQ, b, bR, am, c, an, s, ao, ap, aq, ar, as, at, U, bS, au i
	var V, g, av, bT, aw, ax, W, bU, bV, bW, ay, az, aA, aB, aC, t i
	var y, bX, n, aD, z, bY, bZ, b0, b1, b2, b3, b4, b5, X, aE, b6 i
	var b7, b8, A, aF, aG, aH, C, aI, aJ, aK, b9, ca, cb, cc, e, o i
	var aL, aM, cd, ce, Y, D, Z, E, aa, aN, aO, aP, aQ, aR, aS, cf i
	var cg, F, ab, aT, aU, aV, aW, aX, aY, ac, ch, aZ, a0, a1, a2, ci i
	var cj, ck, cl, ad, a3, cm, a4, cn, co, cp, ae, G, af, K, a5, a6 i
	var a7, a8, cq, L, a9, ba, bb, bc, cr, bd, be, cs, bf, bg, ct, cu i
	var f, w, d, x, N, bh, bi, ag, O, h, ah, cv, q, bj, r, bk i
	var l, ai, bl, bm, bn, bo, bp, bq, aj, cw, br, bs, bt, bu, cx, cy i
	var cz, cA, ak, cB, bv, cC, cD, bw, bx, al, by, bz, cE, P, bA, bB i
	var bC, Q, bD, bE, bF, cF, cG, cH, cI, R, bG, bH, bI, T, bJ, bK i
	var bL, cJ, cK, cL, cM, cN, bM, bN, bO, bP, cO i
	var cP, cQ, cR, cS j
	_, _, _, _, _ = b7, ca, cv, cG, cK
	bQ = m.G0
	b = bQ - 976
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4))) = 0
	*I(p.Add(a, v(u(b))+128)) = 100
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	am = bR & 4096
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 2))))
	if l3 != 4 {
		goto d
	}
	if an&65535 != 0 {
		goto d
	}
	if am != 0 {
		goto e
	}
	s = 4
	ao = i(*H(p.Add(a, v(u(c))+52)))
	ap = 8
	if u((ao<<(uint(ap)%32)|i(u(ao)>>(uint(ap)%32)))&65535) < u(s) {
		e = s
		goto b
	}
	aq = i(*B(p.Add(a, v(u(c))+49)))
	ar = i(*B(p.Add(a, v(u(c))+48)))
	if aq|ar == 0 {
		e = s
		goto b
	}
	as = i(*H(p.Add(a, v(u(c))+50)))
	at = 8
	if (as<<(uint(at)%32)|i(u(as)>>(uint(at)%32)))&65535 != 2 {
		e = s
		goto b
	}
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 964, 4))) = U
	*I(p.Add(a, v(u(b))+556)) = 116
	*I(p.Add(a, v(u(b))+552)) = 507245
	*I(p.Add(a, v(u(b))+560)) = 100
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
	cP = *J(p.Add(a, v(u(b))+552))
	*J(p.Add(a, v(u(b))+120)) = cP
	au = ar<<8 | aq
	V = c + au
	if au != 0 {
		goto q
	}
	g = U
r:
	av = Fn59087(m, g, l1, b+560, bS, b+120, b+964)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if u(aw) < u(ax) {
		goto s
	}
	W = ax
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 968, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 972, 4))) = W
	bU = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	bV = Fn57923(m, l2, g, l1, av, bU, b+972)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV < 0 {
		X = U
		goto f
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(V+-2)), 0, 2))))
	az = 8
	aA = ay<<(uint(az)%32) | i(u(ay)>>(uint(az)%32))
	aB = aA & 65535
	aC = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = (aC - t) & g
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 42, 1))))
	if bX <= -1 {
		goto u
	}
	n = aB
g:
	if u(t) <= u(n) {
		goto v
	}
	aD = 0
	if n != 0 {
		goto w
	}
	z = aD
x:
	if (t+-1)&z&-5 == 112 {
		goto y
	}
	*I(p.Add(a, v(u(b))+548)) = 131
	*I(p.Add(a, v(u(b))+544)) = 507245
	bY = i(*H(p.Add(a, v(u(l2))+2)))
	cQ = *J(p.Add(a, v(u(b))+544))
	*J(p.Add(a, v(u(b))+88)) = cQ
	bZ = Fn59087(m, z, l1, av, bY, b+88, b+964)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = i(*H(p.Add(a, v(u(l2))+4)))
	b2 = Fn57923(m, l2, z, l1, bZ, b1, b+968)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if -1 < b2 {
		X = aD
		goto f
	}
	b4 = *I(p.Add(a, v(u(b))+968))
	*I(p.Add(a, u(l4))) = b4
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4))) = l0
	*I(p.Add(a, v(u(l6))+4)) = g
	b5 = *I(p.Add(a, v(u(b))+972))
	*I(p.Add(a, u(l5))) = b5
	X = 1
f:
	aE = *I(p.Add(a, v(u(b))+964))
	if aE == 0 {
		goto z
	}
	Fn57697(m, aE)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
z:
	if X != 0 {
		goto c
	}
	e = s
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 388, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cd = i(*B(p.Add(a, v(u(c))+38)))
	ce = i(*B(p.Add(a, v(u(c))+39)))
	Y = cd<<8 | ce + -1
	if 2 <= u(Y) {
		goto A
	}
	a5 = 0
	a6 = aL
	a7 = aM
	a8 = Y
B:
	cq = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	a9 = c + (L - a8<<1)
	ba = -10
	bb = a9 + ba
	bc = cq - L
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	bd = 8
	be = -9
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9+be)), 0, 1))))
	bf = c + (L - a5)
	bg = bf + ba
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf+be)), 0, 1))))
	f = L
	w = a6
	d = bg&bc + ct<<(uint(bd)%32) + cu
	x = a7
	N = bb&bc + cr<<(uint(bd)%32) + cs
C:
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	bi = 8
	ag = bh<<(uint(bi)%32) | i(u(bh)>>(uint(bi)%32))
	O = ag & 65535
	h = d & (0 - f)
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	cv = base.B2i32(-1 < ah)
	if -1 < ah {
		q = O
		goto h
	}
	if ag&65535 != 0 {
		goto D
	}
	q = 0
h:
	if u(f) <= u(q) {
		goto E
	}
	if q != 0 {
		goto F
	}
	bj = 0
G:
	if bj == N {
		goto H
	}
	if -1 < ah {
		r = O
		goto i
	}
	if ag&65535 != 0 {
		goto I
	}
	r = 0
i:
	if u(f) <= u(r) {
		goto J
	}
	if u(x) < u(w) {
		goto K
	}
	bk = w
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 552, 4))) = bk
	if r != 0 {
		goto M
	}
	l = 0
N:
	if o == 0 {
		goto j
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	if ai == 0 {
		ak = o
		goto k
	}
	bl = l + -6
	bm = ai + 7
	bn = i(u(bm) >> 3)
	bo = bn + -1
	if bo != 0 {
		goto O
	}
	bt = bl
	bu = 0
P:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	if cx<<(uint(bu-ai+8)%32)&255 == 0 {
		ak = o
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 564, 4))) = 483
	*I(p.Add(a, v(u(b))+560)) = 507245
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	cS = *J(p.Add(a, v(u(b))+560))
	*J(p.Add(a, v(u(b))+8)) = cS
	cz = Fn59087(m, l, l1, b+128, cy, b+8, b+540)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ak = cz
k:
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	bv = Fn57923(m, l2, l, l1, ak, cB, b+552)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if bv < 1 {
		goto Q
	}
	cD = *I(p.Add(a, v(u(b))+552))
	al = cD
l:
	bM = al
	bN = l
	bO = x
	bP = N
R:
	cO = *I(p.Add(a, k[71]))
	f = cO
	w = bM
	d = bN
	x = bO
	N = bP
	goto C
c:
	m.G0 = b + 976
	return
e:
	e = 4
	goto b
v:
	A = *I(p.Add(a, v(u(y))+34))
	aF = 24
	aG = 65280
	aH = 8
	C = *I(p.Add(a, v(u(y))+4))
	aI = 24
	aJ = 65280
	aK = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = C<<(uint(aI)%32) | C&aJ<<(uint(aK)%32) | (i(u(C)>>(uint(aK)%32))&aJ | i(u(C)>>(uint(aI)%32)))
	*I(p.Add(a, v(u(b))+108)) = A<<(uint(aF)%32) | A&aG<<(uint(aH)%32) | (i(u(A)>>(uint(aH)%32))&aG | i(u(A)>>(uint(aF)%32)))
	*I(p.Add(a, v(u(b))+104)) = V
	*I(p.Add(a, v(u(b))+100)) = (t + -1) & g
	*I(p.Add(a, v(u(b))+96)) = n
	b9 = *I(p.Add(a, k[81]))
	ca = Fn9386(m, b9, 1557723, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l3 < 5 {
		e = l3
		goto b
	}
	if am == 0 {
		e = l3
		goto b
	}
	if l3 != 12 {
		goto S
	}
	if an&65535 == 0 {
		goto e
	}
S:
	b7 = Fn54403(m, l0, l1, l2, l3, l6, l7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
q:
	g = V
	goto r
a:
	return
s:
	W = aw
	goto t
u:
	if aA&65535 == 0 {
		n = aC
		goto g
	}
	n = (t + -1) & (g + aB)
	goto g
w:
	z = y + n
	goto x
A:
	D = aL
	Z = 0
	E = aM
	aa = Y
T:
	if u(E) < u(D) {
		goto U
	}
	aN = D
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 552, 4))) = aN
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aQ = Z + aa
	aR = c + (aP - aQ&-2)
	aS = aR + -10
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+-9)), 0, 1))))
	F = aS&(aO-aP) + cf<<8 + cg
	if o == aO {
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	if ab == 0 {
		ad = o
		goto n
	}
	aT = F + -6
	aU = ab + 7
	aV = i(u(aU) >> 3)
	aW = aV + -1
	if aW != 0 {
		goto W
	}
	a1 = aT
	a2 = 0
X:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	if ci<<(uint(a2-ab+8)%32)&255 == 0 {
		ad = o
		goto n
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 564, 4))) = 483
	*I(p.Add(a, v(u(b))+560)) = 507245
	cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	cR = *J(p.Add(a, v(u(b))+560))
	*J(p.Add(a, v(u(b))+80)) = cR
	ck = Fn59087(m, F, l1, b+128, cj, b+80, b+540)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ad = ck
n:
	a3 = i(u(aQ) >> 1)
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	a4 = Fn57923(m, l2, F, l1, ad, cm, b+552)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if 1 <= a4 {
		goto o
	}
	if a4 != 0 {
		goto Y
	}
	switch e + -1 {
	case 0, 3:
		goto o
	default:
	}
Y:
	co = *I(p.Add(a, v(u(b))+552))
	ae = D
	G = Z
	af = co
	K = a3
Z:
	if 1 < u(K-G) {
		D = ae
		Z = G
		E = af
		aa = K
		goto T
	}
	a5 = G << 1
	a6 = ae
	a7 = af
	a8 = K
	goto B
U:
	aN = E
	goto V
W:
	aX = -8
	aY = aW
	ac = aT
aa:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if ch != 0 {
		goto m
	}
	aZ = -1
	a0 = aY + aZ
	if a0 != 0 {
		aY = a0
		ac = ac + aZ
		goto aa
	}
	a1 = F - aV + -5
	a2 = aU&aX + aX
	goto X
o:
	cp = *I(p.Add(a, v(u(b))+552))
	ae = cp
	G = a3
	af = E
	K = aa
	goto Z
D:
	q = (f + -1) & (d + O)
	goto h
p:
	cN = *I(p.Add(a, v(u(b))+552))
	bM = w
	bN = d
	bO = cN
	bP = l
	goto R
J:
	R = *I(p.Add(a, v(u(h))+34))
	bG = 24
	bH = 65280
	bI = 8
	T = *I(p.Add(a, v(u(h))+4))
	bJ = 24
	bK = 65280
	bL = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = T<<(uint(bJ)%32) | T&bK<<(uint(bL)%32) | (i(u(T)>>(uint(bL)%32))&bK | i(u(T)>>(uint(bJ)%32)))
	*I(p.Add(a, v(u(b))+28)) = R<<(uint(bG)%32) | R&bH<<(uint(bI)%32) | (i(u(R)>>(uint(bI)%32))&bH | i(u(R)>>(uint(bG)%32)))
	*I(p.Add(a, v(u(b))+16)) = r
	*I(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+20)) = (f + -1) & d
	cJ = *I(p.Add(a, k[81]))
	cK = Fn9386(m, cJ, 1557723, b+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	P = *I(p.Add(a, v(u(h))+34))
	bA = 24
	bB = 65280
	bC = 8
	Q = *I(p.Add(a, v(u(h))+4))
	bD = 24
	bE = 65280
	bF = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = Q<<(uint(bD)%32) | Q&bE<<(uint(bF)%32) | (i(u(Q)>>(uint(bF)%32))&bE | i(u(Q)>>(uint(bD)%32)))
	*I(p.Add(a, v(u(b))+60)) = P<<(uint(bA)%32) | P&bB<<(uint(bC)%32) | (i(u(P)>>(uint(bC)%32))&bB | i(u(P)>>(uint(bA)%32)))
	*I(p.Add(a, v(u(b))+48)) = q
	*I(p.Add(a, v(u(b))+56)) = d
	*I(p.Add(a, v(u(b))+52)) = (f + -1) & d
	cF = *I(p.Add(a, k[81]))
	cG = Fn9386(m, cF, 1557723, b+48)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*I(p.Add(a, u(l4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4))) = l0
	*I(p.Add(a, u(l5))) = w
	if e < 3 {
		goto ab
	}
	by = d
ac:
	*I(p.Add(a, v(u(l6))+4)) = by
	bz = *I(p.Add(a, v(u(b))+540))
	if bz == 0 {
		goto c
	}
	Fn57697(m, bz)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto c
F:
	bj = h + q
	goto G
I:
	r = (f + -1) & (d + O)
	goto i
K:
	bk = x
	goto L
M:
	l = h + r
	goto N
O:
	bp = -8
	bq = bo
	aj = bl
ad:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if cw != 0 {
		goto j
	}
	br = -1
	bs = bq + br
	if bs != 0 {
		bq = bs
		aj = aj + br
		goto ad
	}
	bt = l - bn + -5
	bu = bm&bp + bp
	goto P
Q:
	if bv != 0 {
		goto p
	}
	switch e + -1 {
	case 0, 3:
	default:
		goto p
	}
	bw = *I(p.Add(a, v(u(b))+552))
	if bw != 0 {
		al = bw
		goto l
	}
	bx = i(*H(p.Add(a, v(u(l2))+4)))
	*I(p.Add(a, v(u(b))+552)) = bx
	al = bx
	goto l
ab:
	by = N
	goto ac
}
func Fn59512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, bC, o, bD, bE, al, bF, bG, am, bH, bI, an, bJ, bK, ao, bL j
	var bM, ap, bN, bO, aq, bP, bQ, ar, bR, bS, as j
	var r, s, b, at, bT, au, c, bU, bV, E, bW, bX, bY, bZ, b0, av i
	var F, b1, b2, b3, G, b4, aw, ax, b5, ay, b6, d, az, b7, h, b8 i
	var b9, ca, cb, cc, t, cd, aA, ce, aB, aC, K, aD, aE, cf, L, aF i
	var aG, cg, aH, ch, aI, ci, w, cj, aJ, ck, N, cl, aK, cm, cn, O i
	var aL, co, cp, cq, cr, cs, P, ct, cu, cv, cw, cx, aM, Q, cy, cz i
	var cA, R, cB, aN, aO, cC, aP, cD, e, aQ, cE, k, cF, cG, cH, cI i
	var cJ, x, cK, aR, cL, aS, aT, S, aU, aV, cM, U, aW, aX, cN, aY i
	var cO, aZ, cP, y, cQ, a0, cR, V, cS, a1, cT, cU, W, a2, cV, cW i
	var cX, cY, cZ, X, c0, c1, c2, c3, c4, a3, Y, c5, c6, c7, Z, c8 i
	var a4, a5, c9, a6, da, f, a7, db, l, dc, dd, de, df, dg, z, dh i
	var a8, di, a9, ba, aa, bb, bc, dj, ab, bd, be, dk, bf, dl, bg, dm i
	var A, dn, bh, do, ac, dp, bi, dq, dr, ad, bj, ds, dt, du, dv, dw i
	var ae, dx, dy, dz, dA, dB, bk, af, dC, dD, dE, ag, dF, bl, bm, dG i
	var bn, dH, g, bo, dI, n, dJ, dK, dL, dM, dN, C, dO, bp, dP, bq i
	var br, ah, bs, bt, dQ, ai, bu, bv, dR, bw, dS, bx, dT, D, by, dU i
	var bz, dV, aj, dW, bA, dX, dY, ak, bB, dZ, d0, d1, d2 i
	q = base.I64_extend_i32_s(l1)
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	o = q - bC
	r = *I(p.Add(a, v(u(l0))+44))
	s = base.B2i32(-1 < o) & base.B2i32(o < base.I64_extend_i32_s(r))
	b = l0 + 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 24, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 23, 1))))
	c = *I(p.Add(a, v(u(at))+8))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if bU&4 == 0 {
		goto w
	}
	if au&255 != 2 {
		goto x
	}
	if s == 0 {
		goto g
	}
	bV = *I(p.Add(a, v(u(l0))+64))
	E = base.I32_wrap_i64(o)
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(bV+E<<1)), 0, 2))))
	if 56319 < u(bW) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+56)) = E
	av = r
	F = E
y:
	if av < F {
		goto z
	}
	bD = *J(p.Add(a, v(u(l0))+48))
	al = bD + base.I64_extend_i32_s(F)
A:
	if al == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+56))
	if G < 1 {
		goto h
	}
	b4 = *I(p.Add(a, v(u(l0))+64))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(b4+G<<1+-2)), 0, 2))))
	if 55295 < u(aw) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+56)) = G + -1
	ay = aw
B:
	b6 = *I(p.Add(a, v(u(c))+4))
	d = ay
	az = b6
C:
	b7 = *I(p.Add(a, v(u(l0))+128))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 24, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 65535 < u(d) {
		goto D
	}
	b9 = *I(p.Add(a, u(h)))
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(b9+i(u(d)>>5)&134217726)), 0, 2))))
	w = d&63 + ca
c:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8+w)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+23+az+cj)), 0, 1))))
	if aJ == 0 {
		goto i
	}
	ck = *I(p.Add(a, v(u(c))+4))
	N = *I(p.Add(a, v(u(l0))+56))
	if N < 1 {
		goto j
	}
	cl = *I(p.Add(a, v(u(l0))+64))
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(cl+N<<1+-2)), 0, 2))))
	if 55295 < u(aK) {
		goto j
	}
	*I(p.Add(a, v(u(l0))+56)) = N + -1
	O = aK
E:
	if O != -1 {
		d = O
		az = ck * aJ
		goto C
	}
i:
	aL = *I(p.Add(a, v(u(l0))+56))
	co = *I(p.Add(a, v(u(l0))+44))
	if co < aL {
		goto F
	}
	bF = *J(p.Add(a, v(u(l0))+48))
	am = bF + base.I64_extend_i32_u(aL)
G:
	return base.I32_wrap_i64(am)
b:
	return -1
w:
	if au&255 != 2 {
		goto H
	}
	if s == 0 {
		goto k
	}
	cZ = *I(p.Add(a, v(u(l0))+64))
	X = base.I32_wrap_i64(o)
	c0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cZ+X<<1)), 0, 2))))
	if 56319 < u(c0) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+56)) = X
	a3 = r
	Y = X
I:
	if a3 < Y {
		goto J
	}
	bL = *J(p.Add(a, v(u(l0))+48))
	ap = bL + base.I64_extend_i32_s(Y)
K:
	if ap == 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+56))
	if Z < 1 {
		goto l
	}
	c8 = *I(p.Add(a, v(u(l0))+64))
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c8+Z<<1+-2)), 0, 2))))
	if 55295 < u(a4) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+56)) = Z + -1
	a6 = a4
L:
	da = *I(p.Add(a, v(u(c))+4))
	f = a6
	a7 = da
M:
	db = *I(p.Add(a, v(u(l0))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 24, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if 65535 < u(f) {
		goto N
	}
	dd = *I(p.Add(a, u(l)))
	de = i(*H(p.Add(a, base.MemoryEA(m, v(u(dd+i(u(f)>>5)&134217726)), 0, 2))))
	A = f&63 + de
d:
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(dc+A)), 0, 1))))
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+26+a7+dn<<1)), 0, 2))))
	if bh == 0 {
		goto m
	}
	do = *I(p.Add(a, v(u(c))+4))
	ac = *I(p.Add(a, v(u(l0))+56))
	if ac < 1 {
		goto n
	}
	dp = *I(p.Add(a, v(u(l0))+64))
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(dp+ac<<1+-2)), 0, 2))))
	if 55295 < u(bi) {
		goto n
	}
	*I(p.Add(a, v(u(l0))+56)) = ac + -1
	ad = bi
O:
	if ad != -1 {
		f = ad
		a7 = do * bh
		goto M
	}
m:
	bj = *I(p.Add(a, v(u(l0))+56))
	ds = *I(p.Add(a, v(u(l0))+44))
	if ds < bj {
		goto P
	}
	bN = *J(p.Add(a, v(u(l0))+48))
	aq = bN + base.I64_extend_i32_u(bj)
Q:
	return base.I32_wrap_i64(aq)
x:
	if s == 0 {
		goto o
	}
	cs = *I(p.Add(a, v(u(l0))+64))
	P = base.I32_wrap_i64(o)
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(cs+P<<1)), 0, 2))))
	if 56319 < u(ct) {
		goto o
	}
	*I(p.Add(a, v(u(l0))+56)) = P
	aM = r
	Q = P
R:
	if aM < Q {
		goto S
	}
	bH = *J(p.Add(a, v(u(l0))+48))
	an = bH + base.I64_extend_i32_s(Q)
T:
	if an == 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+56))
	if R < 1 {
		goto p
	}
	cB = *I(p.Add(a, v(u(l0))+64))
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(cB+R<<1+-2)), 0, 2))))
	if 55295 < u(aN) {
		goto p
	}
	*I(p.Add(a, v(u(l0))+56)) = R + -1
	aP = aN
U:
	cD = *I(p.Add(a, v(u(c))+4))
	e = aP
	aQ = cD
V:
	cE = *I(p.Add(a, v(u(l0))+128))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 24, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if 65535 < u(e) {
		goto W
	}
	cG = *I(p.Add(a, u(k)))
	cH = i(*H(p.Add(a, base.MemoryEA(m, v(u(cG+i(u(e)>>5)&134217726)), 0, 2))))
	y = e&63 + cH
e:
	cQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cF+y<<1)), 0, 2))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+23+aQ+cQ)), 0, 1))))
	if a0 == 0 {
		goto q
	}
	cR = *I(p.Add(a, v(u(c))+4))
	V = *I(p.Add(a, v(u(l0))+56))
	if V < 1 {
		goto r
	}
	cS = *I(p.Add(a, v(u(l0))+64))
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cS+V<<1+-2)), 0, 2))))
	if 55295 < u(a1) {
		goto r
	}
	*I(p.Add(a, v(u(l0))+56)) = V + -1
	W = a1
X:
	if W != -1 {
		e = W
		aQ = cR * a0
		goto V
	}
q:
	a2 = *I(p.Add(a, v(u(l0))+56))
	cV = *I(p.Add(a, v(u(l0))+44))
	if cV < a2 {
		goto Y
	}
	bJ = *J(p.Add(a, v(u(l0))+48))
	ao = bJ + base.I64_extend_i32_u(a2)
Z:
	return base.I32_wrap_i64(ao)
g:
	Fn60583(m, b, q)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, v(u(l0))+128))
	if bY == 0 {
		goto b
	}
	bZ = *I(p.Add(a, v(u(l0))+44))
	b0 = *I(p.Add(a, v(u(l0))+56))
	av = bZ
	F = b0
	goto y
a:
	return 0
z:
	b1 = *I(p.Add(a, v(u(l0))+68))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 40, 4)))
	bE = m.T0[b2].(func(*base.Module, i) j)(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	al = bE
	goto A
h:
	ax = Fn60582(m, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if ax == -1 {
		goto i
	}
	ay = ax
	goto B
D:
	if 1114111 < u(d) {
		goto aa
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if d < cb {
		goto ab
	}
	cc = *I(p.Add(a, v(u(h))+12))
	w = cc + -2
	goto c
aa:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	w = ci + -1
	goto c
ab:
	t = *I(p.Add(a, u(h)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 1))))
	if cd != 0 {
		goto ac
	}
	aA = 2040
ad:
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+d>>14<<1+aA)), 0, 2))))
	aB = i(*T(p.Add(a, base.MemoryEA(m, v(u(t+i(u(d)>>8)&62+ce<<1)), 0, 2))))
	aC = aB & 65535
	K = i(u(d) >> 4)
	aD = K & 31
	if aB < 0 {
		goto ae
	}
	aE = 1
	cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+aD<<(uint(aE)%32)+aC<<(uint(aE)%32))), 0, 2))))
	aI = cf
af:
	w = aI + d&15
	goto c
ac:
	aA = 128
	goto ad
ae:
	L = 1
	aF = 2
	aG = t + aC&32767<<(uint(L)%32) + K&24<<(uint(L)%32) + i(u(aD)>>(uint(aF)%32))&6
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	aH = K & 7 << (uint(L) % 32)
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG+aH)), 2, 2))))
	aI = cg<<(uint(aH+aF)%32)&196608 | ch
	goto af
j:
	cm = Fn60582(m, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	O = cm
	goto E
F:
	cp = *I(p.Add(a, v(u(l0))+68))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 40, 4)))
	bG = m.T0[cq].(func(*base.Module, i) j)(m, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	am = bG
	goto G
o:
	Fn60583(m, b, q)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, v(u(l0))+128))
	if cv == 0 {
		goto b
	}
	cw = *I(p.Add(a, v(u(l0))+44))
	cx = *I(p.Add(a, v(u(l0))+56))
	aM = cw
	Q = cx
	goto R
S:
	cy = *I(p.Add(a, v(u(l0))+68))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 40, 4)))
	bI = m.T0[cz].(func(*base.Module, i) j)(m, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	an = bI
	goto T
p:
	aO = Fn60582(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if aO == -1 {
		goto q
	}
	aP = aO
	goto U
W:
	if 1114111 < u(e) {
		goto ag
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if e < cI {
		goto ah
	}
	cJ = *I(p.Add(a, v(u(k))+12))
	y = cJ + -2
	goto e
ag:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	y = cP + -1
	goto e
ah:
	x = *I(p.Add(a, u(k)))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 1))))
	if cK != 0 {
		goto ai
	}
	aR = 2040
aj:
	cL = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+e>>14<<1+aR)), 0, 2))))
	aS = i(*T(p.Add(a, base.MemoryEA(m, v(u(x+i(u(e)>>8)&62+cL<<1)), 0, 2))))
	aT = aS & 65535
	S = i(u(e) >> 4)
	aU = S & 31
	if aS < 0 {
		goto ak
	}
	aV = 1
	cM = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+aU<<(uint(aV)%32)+aT<<(uint(aV)%32))), 0, 2))))
	aZ = cM
al:
	y = aZ + e&15
	goto e
ai:
	aR = 128
	goto aj
ak:
	U = 1
	aW = 2
	aX = x + aT&32767<<(uint(U)%32) + S&24<<(uint(U)%32) + i(u(aU)>>(uint(aW)%32))&6
	cN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))))
	aY = S & 7 << (uint(U) % 32)
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX+aY)), 2, 2))))
	aZ = cN<<(uint(aY+aW)%32)&196608 | cO
	goto al
r:
	cT = Fn60582(m, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	W = cT
	goto X
Y:
	cW = *I(p.Add(a, v(u(l0))+68))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 40, 4)))
	bK = m.T0[cX].(func(*base.Module, i) j)(m, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ao = bK
	goto Z
H:
	if s == 0 {
		goto s
	}
	dw = *I(p.Add(a, v(u(l0))+64))
	ae = base.I32_wrap_i64(o)
	dx = i(*H(p.Add(a, base.MemoryEA(m, v(u(dw+ae<<1)), 0, 2))))
	if 56319 < u(dx) {
		goto s
	}
	*I(p.Add(a, v(u(l0))+56)) = ae
	bk = r
	af = ae
am:
	if bk < af {
		goto an
	}
	bP = *J(p.Add(a, v(u(l0))+48))
	ar = bP + base.I64_extend_i32_s(af)
ao:
	if ar == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l0))+56))
	if ag < 1 {
		goto t
	}
	dF = *I(p.Add(a, v(u(l0))+64))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(dF+ag<<1+-2)), 0, 2))))
	if 55295 < u(bl) {
		goto t
	}
	*I(p.Add(a, v(u(l0))+56)) = ag + -1
	bn = bl
ap:
	dH = *I(p.Add(a, v(u(c))+4))
	g = bn
	bo = dH
aq:
	dI = *I(p.Add(a, v(u(l0))+128))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 24, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 65535 < u(g) {
		goto ar
	}
	dK = *I(p.Add(a, u(n)))
	dL = i(*H(p.Add(a, base.MemoryEA(m, v(u(dK+i(u(g)>>5)&134217726)), 0, 2))))
	D = g&63 + dL
f:
	by = 1
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(dJ+D<<(uint(by)%32))), 0, 2))))
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+26+bo+dU<<(uint(by)%32))), 0, 2))))
	if bz == 0 {
		goto u
	}
	dV = *I(p.Add(a, v(u(c))+4))
	aj = *I(p.Add(a, v(u(l0))+56))
	if aj < 1 {
		goto v
	}
	dW = *I(p.Add(a, v(u(l0))+64))
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(dW+aj<<1+-2)), 0, 2))))
	if 55295 < u(bA) {
		goto v
	}
	*I(p.Add(a, v(u(l0))+56)) = aj + -1
	ak = bA
as:
	if ak != -1 {
		g = ak
		bo = dV * bz
		goto aq
	}
u:
	bB = *I(p.Add(a, v(u(l0))+56))
	dZ = *I(p.Add(a, v(u(l0))+44))
	if dZ < bB {
		goto at
	}
	bR = *J(p.Add(a, v(u(l0))+48))
	as = bR + base.I64_extend_i32_u(bB)
au:
	return base.I32_wrap_i64(as)
k:
	Fn60583(m, b, q)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *I(p.Add(a, v(u(l0))+128))
	if c2 == 0 {
		goto b
	}
	c3 = *I(p.Add(a, v(u(l0))+44))
	c4 = *I(p.Add(a, v(u(l0))+56))
	a3 = c3
	Y = c4
	goto I
J:
	c5 = *I(p.Add(a, v(u(l0))+68))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 40, 4)))
	bM = m.T0[c6].(func(*base.Module, i) j)(m, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ap = bM
	goto K
l:
	a5 = Fn60582(m, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if a5 == -1 {
		goto m
	}
	a6 = a5
	goto L
N:
	if 1114111 < u(f) {
		goto av
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if f < df {
		goto aw
	}
	dg = *I(p.Add(a, v(u(l))+12))
	A = dg + -2
	goto d
av:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	A = dm + -1
	goto d
aw:
	z = *I(p.Add(a, u(l)))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 1))))
	if dh != 0 {
		goto ax
	}
	a8 = 2040
ay:
	di = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+f>>14<<1+a8)), 0, 2))))
	a9 = i(*T(p.Add(a, base.MemoryEA(m, v(u(z+i(u(f)>>8)&62+di<<1)), 0, 2))))
	ba = a9 & 65535
	aa = i(u(f) >> 4)
	bb = aa & 31
	if a9 < 0 {
		goto az
	}
	bc = 1
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+bb<<(uint(bc)%32)+ba<<(uint(bc)%32))), 0, 2))))
	bg = dj
aA:
	A = bg + f&15
	goto d
ax:
	a8 = 128
	goto ay
az:
	ab = 1
	bd = 2
	be = z + ba&32767<<(uint(ab)%32) + aa&24<<(uint(ab)%32) + i(u(bb)>>(uint(bd)%32))&6
	dk = i(*H(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 2))))
	bf = aa & 7 << (uint(ab) % 32)
	dl = i(*H(p.Add(a, base.MemoryEA(m, v(u(be+bf)), 2, 2))))
	bg = dk<<(uint(bf+bd)%32)&196608 | dl
	goto aA
n:
	dq = Fn60582(m, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ad = dq
	goto O
P:
	dt = *I(p.Add(a, v(u(l0))+68))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 40, 4)))
	bO = m.T0[du].(func(*base.Module, i) j)(m, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aq = bO
	goto Q
s:
	Fn60583(m, b, q)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *I(p.Add(a, v(u(l0))+128))
	if dz == 0 {
		goto b
	}
	dA = *I(p.Add(a, v(u(l0))+44))
	dB = *I(p.Add(a, v(u(l0))+56))
	bk = dA
	af = dB
	goto am
an:
	dC = *I(p.Add(a, v(u(l0))+68))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 40, 4)))
	bQ = m.T0[dD].(func(*base.Module, i) j)(m, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ar = bQ
	goto ao
t:
	bm = Fn60582(m, b)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if bm == -1 {
		goto u
	}
	bn = bm
	goto ap
ar:
	if 1114111 < u(g) {
		goto aB
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if g < dM {
		goto aC
	}
	dN = *I(p.Add(a, v(u(n))+12))
	D = dN + -2
	goto f
aB:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	D = dT + -1
	goto f
aC:
	C = *I(p.Add(a, u(n)))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 1))))
	if dO != 0 {
		goto aD
	}
	bp = 2040
aE:
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+g>>14<<1+bp)), 0, 2))))
	bq = i(*T(p.Add(a, base.MemoryEA(m, v(u(C+i(u(g)>>8)&62+dP<<1)), 0, 2))))
	br = bq & 65535
	ah = i(u(g) >> 4)
	bs = ah & 31
	if bq < 0 {
		goto aF
	}
	bt = 1
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+bs<<(uint(bt)%32)+br<<(uint(bt)%32))), 0, 2))))
	bx = dQ
aG:
	D = bx + g&15
	goto f
aD:
	bp = 128
	goto aE
aF:
	ai = 1
	bu = 2
	bv = C + br&32767<<(uint(ai)%32) + ah&24<<(uint(ai)%32) + i(u(bs)>>(uint(bu)%32))&6
	dR = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 2))))
	bw = ah & 7 << (uint(ai) % 32)
	dS = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv+bw)), 2, 2))))
	bx = dR<<(uint(bw+bu)%32)&196608 | dS
	goto aG
v:
	dX = Fn60582(m, b)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ak = dX
	goto as
at:
	d0 = *I(p.Add(a, v(u(l0))+68))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 40, 4)))
	bS = m.T0[d1].(func(*base.Module, i) j)(m, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	as = bS
	goto au
}
func Fn59800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a0, b, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, f, bc i
	var bd, am, r, be, bf, bg, bh, bi, bj, an, bk, bl, c, ao, ap, aq i
	var bm, bn, bo, bp, bq, ar, as, br, bs, bt, bu, bv, bw, bx, O, E i
	var by, bz, at, bA, bB, q, bC, bD, n, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, P, bN, Q, bO, bP, bQ, R, bR, au, bS, bT, bU, bV, S i
	var bW, e, s, bX, bY, V, bZ, b0, b1, W, b2, b3, b4, b5, av, aw i
	var b6, b7, b8, b9, ax, ay, ca, cb, X, cc, Y, cd, ce, cf, cg, ch i
	var ci, cj, ck, o, cl, cm, t, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var az, cw, cx, w, k, cy, cz, cA, aA, cB, cC, x, cD, cE, cF, cG i
	var cH, cI, cJ, cK, cL, aB, cM, cN, Z, aC, cO, aD, cP, aE, aF, aa i
	var cQ, aG, aH, cR, aI, cS, aJ, aK, F, aL, cT, l, g, y, ab, cU i
	var aM, G, cV, aN, ac, cW, aO, J, ad, aP, aQ, aR, aS, aT, aU, aV i
	var cX, aW, aX, cY, cZ, c0, c1, c2, ae, c3, c4, c5, c6, c7, c8, c9 i
	var da, db, dc, dd, d, de, df, dg, dh, di, dj, dk, dl, dm, af, ag i
	var ah, K, L, N, ai, aj, ak, al, aY, aZ, dn, do, dp, z, A, dq i
	var dr, ds, dt, du, dv, dw, dx, C i
	var dy, dz, dA, dB, dC, dD, dE, dF j
	_, _, _, _, _, _, _, _, _, _ = be, bo, bG, cp, cF, cY, c0, c6, di, dq
	D = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if D < a1 {
		C = D
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == 0 {
		goto u
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 68, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	C = a8
d:
	m.G0 = b + 112
	return C
u:
	Fn60173(m, 18525888)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bb != 0 {
		goto k
	}
	f = Fn60392(m, 56)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		d = D
		goto a
	}
	if f == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	bd = *I(p.Add(a, u(l3)))
	if bd < 1 {
		goto w
	}
	*I(p.Add(a, v(u(l0))+80)) = f
	X = D
l:
	Fn60393(m, f)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		d = X
		goto a
	}
x:
	Y = 0
	cd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(18525912), 4)))))
	Fn8040(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		d = Y
		goto a
	}
	C = Y
	goto d
b:
	return 0
c:
	dq = Fn60353(m, b+36)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	if A == 0 {
		C = z
		goto d
	}
	du = *I(p.Add(a, u(l0)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 68, 4)))
	dw = m.T0[dv].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	C = dw
	goto d
m:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	m.T0[do].(func(*base.Module, i))(m, al)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	z = aY
	A = aZ
	goto c
n:
	ak = 0
	if ai == ak {
		z = aj
		A = ak
		goto c
	}
	al = ai
	aY = aj
	aZ = ak
	goto m
e:
	ai = L
	aj = N
	goto n
f:
	L = K
	N = 0
	goto e
g:
	al = af
	aY = ag
	aZ = ah
	goto m
h:
	dk = i(m.ExcTag)
	dF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(dF)
		m.ExcPending = 1
	}
	goto b
a:
	de = i(m.ExcTag)
	dE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto y
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	m.T0[dg].(func(*base.Module, i))(m, d)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
y:
	di = Fn60353(m, b+36)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto h
	}
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(dE)
		m.ExcPending = 1
	}
	goto h
i:
	if l2 == 0 {
		goto o
	}
	y = g + 4
	ab = 0
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aM = i(*T(p.Add(a, v(u(g))+8)))
	if aM < ab {
		goto z
	}
	G = aM >> 5
A:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	aN = i(*H(p.Add(a, v(u(y))+4)))
	if aN&2 != 0 {
		goto B
	}
	ac = cV
C:
	cW = *I(p.Add(a, v(u(y))+8))
	aO = base.I32_extend16_s(aN)
	if aO < 0 {
		goto D
	}
	J = aO >> 5
E:
	if ab < J {
		goto F
	}
	ad = J
G:
	aP = J - ad
	if G < aP {
		goto H
	}
	aQ = aP
I:
	if G < 0 {
		goto J
	}
	aR = aQ
K:
	aS = Fn60549(m, ac+ad<<1, 47, aR)
	a = m.M
	if aS != 0 {
		goto L
	}
	aT = -1
M:
	if aT != 0 {
		goto N
	}
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if aU&1 != 0 {
		goto O
	}
	aV = aU & 30
P:
	*H(p.Add(a, v(u(l2))+4)) = h(aV)
	cX = *I(p.Add(a, v(u(g))+12))
	aW = i(*T(p.Add(a, v(u(g))+8)))
	if aW < 0 {
		goto Q
	}
	aX = aW >> 5
R:
	cY = Fn60383(m, l2, y, 1, aX+-1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		d = l
		goto a
	}
S:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if c2&1 == 0 {
		goto o
	}
	*I(p.Add(a, u(l3))) = 7
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	if ae == 0 {
		goto T
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 4, 4)))
	m.T0[c4].(func(*base.Module, i))(m, ae)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
T:
	c6 = Fn60353(m, y)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		d = l
		goto a
	}
	Fn60393(m, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		d = l
		goto a
	}
	K = l
	goto f
p:
	cl = *I(p.Add(a, v(u(l0))+80))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	t = Fn60392(m, 64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		d = c
		goto a
	}
	if t == 0 {
		goto U
	}
	co = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 2))) = h(co)
	*I(p.Add(a, u(t))) = 11515044
	cp = Fn60348(m, t, o+4, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto V
	}
U:
	*I(p.Add(a, v(u(b))+104)) = t
	*I(p.Add(a, v(u(b))+100)) = o
	ct = *I(p.Add(a, v(u(b))+104))
	*I(p.Add(a, v(u(b))+24)) = ct
	cu = *I(p.Add(a, v(u(b))+100))
	*I(p.Add(a, v(u(b))+20)) = cu
	Fn60059(m, b+108, cm, b+24, b+20, 3, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		d = c
		goto a
	}
	az = 0
	cw = *I(p.Add(a, u(l3)))
	if az < cw {
		L = c
		N = az
		goto e
	}
	if c != 0 {
		goto W
	}
	l = 0
	g = o
	goto i
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4))) = q
	o = n
	goto p
q:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	m.T0[cj].(func(*base.Module, i))(m, q)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	K = c
	goto f
Y:
	if q == 0 {
		K = c
		goto f
	}
	goto q
Z:
	*I(p.Add(a, u(l3))) = 7
	goto q
r:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	m.T0[cg].(func(*base.Module, i))(m, V)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto aa
	}
	K = e
	goto f
ab:
	*I(p.Add(a, v(u(l0))+80)) = f
	ay = *I(p.Add(a, u(f)))
	if ay == 0 {
		X = r
		goto l
	}
	Fn60054(m, ay)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto ac
	}
	X = r
	goto l
k:
	bj = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 2))) = h(bj)
	an = 11515044
	*I(p.Add(a, v(u(b))+36)) = an
	bk = *I(p.Add(a, v(u(l0))+76))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	c = 0
	ao = 1
ad:
	ap = i(*H(p.Add(a, v(u(b))+40)))
	if ap&1 != 0 {
		goto ae
	}
	aq = ap & 30
af:
	*H(p.Add(a, v(u(b))+40)) = h(aq)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 24, 4)))
	bo = m.T0[bn].(func(*base.Module, i, i) i)(m, l1, b+36)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		d = c
		goto a
	}
	bq = *I(p.Add(a, v(u(l0))+80))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	as = b + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = as
	*I(p.Add(a, v(u(b))+104)) = as
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	bs = *I(p.Add(a, v(u(b))+104))
	*I(p.Add(a, v(u(b))+32)) = bs
	bt = m.T0[br].(func(*base.Module, i) i)(m, b+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		d = c
		goto a
	}
	bv = *I(p.Add(a, v(u(b))+108))
	*I(p.Add(a, v(u(b))+28)) = bv
	bw = Fn60056(m, ar, b+28, bt)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		d = c
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	if O != 0 {
		goto ag
	}
	E = 0
ah:
	if bl <= E {
		goto ai
	}
	by = *I(p.Add(a, v(u(l0))+76))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bz+E<<2)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 12, 4)))
	q = m.T0[bB].(func(*base.Module, i, i, i, i) i)(m, at, l1, l0, l3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		d = c
		goto a
	}
	bD = *I(p.Add(a, u(l3)))
	if 0 < bD {
		goto Y
	}
	if q == 0 {
		E = E + 1
		goto ah
	}
	n = Fn60392(m, 72)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		d = c
		goto a
	}
	if n == 0 {
		goto Z
	}
	bF = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 2))) = h(bF)
	*I(p.Add(a, u(n))) = 1
	*I(p.Add(a, v(u(n))+4)) = 11515044
	bG = Fn60348(m, n+4, b+36, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto aj
	}
	goto X
ak:
	bi = *I(p.Add(a, u(l3)))
	if 0 < bi {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 24359
	*I(p.Add(a, u(f))) = r
	*I(p.Add(a, v(u(l0))+80)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = 24674
	goto k
v:
	*I(p.Add(a, u(l3))) = 7
	*I(p.Add(a, v(u(l0))+80)) = 0
	goto x
w:
	am = 4
	r = f + am
	be = Fn60052(m, r, 24356, 24357, 0, am, l3)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		goto ak
	}
	bg = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		d = r
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto h
ae:
	aq = 2
	goto af
ai:
	if c != 0 {
		e = c
		goto s
	}
	P = Fn60392(m, 24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		d = c
		goto a
	}
	if P == 0 {
		goto al
	}
	Q = Fn60621(m, P, 24359, 0, 5, l3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto am
	}
	bS = *I(p.Add(a, u(l3)))
	if bS <= 0 {
		e = Q
		goto s
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	m.T0[bU].(func(*base.Module, i))(m, Q)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	S = 0
	bW = *I(p.Add(a, u(l3)))
	if 1 <= bW {
		z = S
		A = S
		goto c
	}
	e = S
s:
	s = Fn60392(m, 64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		d = e
		goto a
	}
	if s == 0 {
		goto an
	}
	bY = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 2))) = h(bY)
	*I(p.Add(a, u(s))) = an
	V = Fn60348(m, s, b+36, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto ao
	}
	b3 = *I(p.Add(a, u(l3)))
	if 1 <= b3 {
		goto r
	}
	b4 = i(*B(p.Add(a, v(u(s))+4)))
	if b4&1 == 0 {
		goto ap
	}
	*I(p.Add(a, u(l3))) = 7
	goto r
ag:
	if ao&1 != 0 {
		l = c
		g = O
		goto i
	}
	o = O
	goto p
aj:
	bI = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, n)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		d = c
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	m.T0[bL].(func(*base.Module, i))(m, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	d = c
	goto a
al:
	R = 0
	bR = *I(p.Add(a, u(l3)))
	if R < bR {
		z = R
		A = R
		goto c
	}
	*I(p.Add(a, u(l3))) = 7
	au = 0
	z = au
	A = au
	goto c
am:
	bP = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, P)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		d = c
		goto a
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	d = 0
	goto a
an:
	W = 0
	b2 = *I(p.Add(a, u(l3)))
	if W < b2 {
		L = e
		N = W
		goto e
	}
	*I(p.Add(a, u(l3))) = 7
	L = e
	N = W
	goto e
ao:
	b0 = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, s)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		d = e
		goto a
	}
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	d = e
	goto a
ap:
	Fn60631(m, e, V, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		d = e
		goto a
	}
	av = *I(p.Add(a, u(l3)))
	aw = base.B2i32(av < 1)
	if !(av < 1) {
		af = e
		ag = 0
		ah = aw
		goto g
	}
	b6 = *I(p.Add(a, u(l1)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 28, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		d = e
		goto a
	}
	ax = 0
	if b8 != 0 {
		c = e
		ao = ax
		goto ad
	}
	af = e
	ag = ax
	ah = aw
	goto g
ac:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		d = r
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto b
V:
	cr = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, t)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		d = c
		goto a
	}
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	d = c
	goto a
W:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	w = cx
j:
	if w < 1 {
		l = c
		g = o
		goto i
	}
	k = w + -1
	cy = *I(p.Add(a, v(u(c))+4))
	if cy < w {
		aA = 0
		goto aq
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+k<<2)), 0, 4)))
	aA = cA
aq:
	cB = *I(p.Add(a, v(u(l0))+80))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	x = Fn60392(m, 64)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		d = c
		goto a
	}
	if x == 0 {
		goto ar
	}
	cE = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 2))) = h(cE)
	*I(p.Add(a, u(x))) = 11515044
	cF = Fn60348(m, x, aA, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto as
	}
ar:
	*I(p.Add(a, v(u(b))+104)) = x
	*I(p.Add(a, v(u(b))+100)) = o
	cJ = *I(p.Add(a, v(u(b))+104))
	*I(p.Add(a, v(u(b))+16)) = cJ
	cK = *I(p.Add(a, v(u(b))+100))
	*I(p.Add(a, v(u(b))+12)) = cK
	Fn60059(m, b+108, cC, b+16, b+12, 3, l3)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		d = c
		goto a
	}
	aB = 0
	cM = *I(p.Add(a, u(l3)))
	if cM <= aB {
		goto at
	}
	af = c
	ag = aB
	ah = 0
	goto g
as:
	cH = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, x)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		d = c
		goto a
	}
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	d = c
	goto a
at:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = cN + 1
	Z = 0
	if k < Z {
		F = Z
		goto t
	}
	aC = *I(p.Add(a, v(u(c))+4))
	if aC <= k {
		F = Z
		goto t
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aD = k << 2
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+aD)), 0, 4)))
	aE = aC + -1
	if u(aE) <= u(k) {
		aK = aE
		goto au
	}
	aF = k
	aa = aD
av:
	cQ = *I(p.Add(a, v(u(c))+12))
	aG = cQ + aa
	aH = 4
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aG+aH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = cR
	aI = aF + 1
	cS = *I(p.Add(a, v(u(c))+4))
	aJ = cS + -1
	if aI < aJ {
		aF = aI
		aa = aa + aH
		goto av
	}
	aK = aJ
au:
	*I(p.Add(a, v(u(c))+4)) = aK
	F = cP
t:
	if F == 0 {
		w = k
		goto j
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if aL == 0 {
		w = k
		goto j
	}
	m.T0[aL].(func(*base.Module, i))(m, F)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		d = c
		goto a
	}
	w = k
	goto j
o:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	da = *I(p.Add(a, u(l0)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 56, 4)))
	dc = m.T0[db].(func(*base.Module, i, i) i)(m, l0, c9)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		d = l
		goto a
	}
	ai = l
	aj = dc
	goto n
z:
	G = cU
	goto A
B:
	ac = g + 10
	goto C
D:
	J = cW
	goto E
F:
	ad = ab
	goto G
H:
	aQ = G
	goto I
J:
	aR = 0
	goto K
L:
	aT = (aS - ac) >> 1
	goto M
N:
	c0 = Fn60348(m, l2, y, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		d = l
		goto a
	}
	goto S
O:
	aV = 2
	goto P
Q:
	aX = cX
	goto R
	goto b
}
func Fn59953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, Z, c, aa, ab, ac, E, ad, ae, af, ag, o, ah, F, G, ai i
	var H, J, q, aj, ak, al, am, K, an, ao, ap, d, aq, L, ar, r i
	var as, at, au, av, aw, l, g, ax, ay, az, aA, N, aB, aC, aD, aE i
	var O, aF, s, aG, P, aH, Q, aI, aJ, n, aK, R, S, t, aL, aM i
	var aN, aO, T, aP, w, U, V, aQ, aR, aS, aT, aU, x, aV, y, aW i
	var e, aX, W, aY, X, z, h, aZ, a0, a1, a2, a3, a4, f, a5, A i
	var a6, a7, a8, a9, Y, ba, C, bb, bc, k i
	var bd j
	D = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if D < aa {
		k = D
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	E = m.T0[ac].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = base.B2i32(l3 != E)
	if ae == 0 {
		goto f
	}
	l = 0
	g = l1
g:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, l0, g, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = l2 + -1
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i) i)(m, l0, N, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	if az != aD {
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	s = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, l0, g, N, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = Fn59953(m, l0, g, l2, s, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = s - l3
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 52, 4)))
	n = m.T0[aJ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Q <= n {
		U = P
		V = Q
		goto i
	}
	R = 0
	S = P
	t = s
j:
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i, i) i)(m, l0, g, R-n+t, n, S)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = Fn59955(m, l0, aN, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	w = t - n
	if n < R-l3+w {
		S = T
		t = w
		goto j
	}
	U = T
	V = w - l3
i:
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 56, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i, i, i) i)(m, l0, g, l3, V, U)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = aS
k:
	if l3 != E {
		goto c
	}
	if h == 0 {
		goto c
	}
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = l
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	a4 = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, v(u(h))+4)) = a4*37 + l
c:
	C = h
d:
	bb = Fn59955(m, l0, C, l4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = bb
b:
	m.G0 = c + 48
	return k
f:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	o = m.T0[ag].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = l1 + 1
	if F != l2 {
		l = o
		g = F
		goto g
	}
	G = 0
	ai = *I(p.Add(a, u(l4)))
	if G < ai {
		k = G
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 11476236
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = o
	H = o + 41383797
	*I(p.Add(a, v(u(c))+24)) = H
	*I(p.Add(a, v(u(c))+28)) = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = c + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = q
	*I(p.Add(a, v(u(c))+40)) = q
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = q
	ak = m.T0[aj].(func(*base.Module, i) i)(m, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+12)) = am
	K = Fn60056(m, J, c+12, ak)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if ao < 0 {
		goto m
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	k = ap
	goto b
a:
	return 0
m:
	d = Fn60392(m, 16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		*I(p.Add(a, u(l4))) = 7
		k = 0
		goto b
	}
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = L
	*I(p.Add(a, v(u(d))+4)) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = o
	*I(p.Add(a, u(d))) = 11476236
	ar = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+8)) = d
	r = 1
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+36)) = r
	Fn60059(m, c+44, ar, c+8, c+4, r, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l4)))
	if !(1 <= at) {
		k = d
		goto b
	}
	au = *I(p.Add(a, u(d)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	m.T0[av].(func(*base.Module, i))(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = L
	goto b
e:
	C = 0
	goto d
h:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	x = m.T0[aU].(func(*base.Module, i, i, i, i) i)(m, l0, g, l2, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = Fn59956(m, l0, g, l2, l3, x, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = Fn60392(m, 28)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	W = 0
	if y == W {
		X = W
		goto n
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	X = aY
n:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = z
	*B(p.Add(a, v(u(e))+12)) = b(z)
	*I(p.Add(a, v(u(e))+8)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = y
	*I(p.Add(a, v(u(e))+20)) = x
	*I(p.Add(a, u(e))) = 11476776
	*I(p.Add(a, v(u(e))+4)) = x*37 + X + 597268342
	h = e
	goto k
l:
	f = Fn60392(m, 24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	A = Fn59955(m, l0, h, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto o
	}
	if A != 0 {
		goto p
	}
	Y = -1232566318
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = A
	*I(p.Add(a, u(f))) = 11476380
	*I(p.Add(a, v(u(f))+8)) = 0
	*I(p.Add(a, v(u(f))+16)) = l
	ba = 1
	*B(p.Add(a, v(u(f))+12)) = b(ba)
	*I(p.Add(a, v(u(f))+4)) = Y + l
	C = f
	goto d
o:
	a7 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
p:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Y = a9*37 + -1232566318
	goto q
}
func Fn59956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, aC, f, aD, L, aE, aF, aG, aH, r, s, N, t, w, x, aI i
	var aJ, l, aK, aL, aM, aN, aO, aP, aQ, O, y, aR, aS, aT, aU, P i
	var g, Q, aV, b, aW, R, S, T, U, V, W, n, e, X, aX, aY i
	var j, aZ, a0, a1, c, a2, a3, a4, a5, a6, a7, a8, Y, a9, Z, aa i
	var ab, ba, bb, ac, z, bc, A, ad, ae, af, bd, be, bf, ag, ah, ai i
	var bg, bh, o, bi, bj, bk, bl, bm, bn, bo, aj, bp, ak, al, am, bq i
	var br, an, B, bs, C, ao, ap, aq, bt, bu, bv, ar, as, at, bw, au i
	var av, D, E, q, d, bx, F, G, by, aw, bz, ax, ay, az, aA, bA i
	var aB, k i
	K = 0
	aC = m.G0
	f = aC - 96
	m.G0 = f
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if K < aD {
		k = K
		goto b
	}
	L = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 44, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < l4 {
		goto f
	}
	P = l4
	g = 0
	Q = l1
g:
	aV = *I(p.Add(a, u(l5)))
	if 0 < aV {
		k = L
		goto b
	}
	b = Fn60392(m, 72)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
	*I(p.Add(a, u(b))) = 11476536
	*J(p.Add(a, v(u(b))+4)) = 4473924
	R = P + -1
	S = 1
	if S < R {
		goto i
	}
	T = S
j:
	U = b + 40
	V = b + 16
	W = b + 60
	n = l3 + 1
	e = Q
	X = T
k:
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 4)))
	j = m.T0[aY].(func(*base.Module, i, i, i) i)(m, l0, e, l3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 36, 4)))
	c = m.T0[a1].(func(*base.Module, i, i, i, i) i)(m, l0, e+1, l3, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e != c+-1 {
		goto c
	}
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 12, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if n != a5 {
		goto c
	}
	a7 = *I(p.Add(a, u(l0)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 20, 4)))
	Y = m.T0[a8].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+36))
	aa = Z << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(U+aa)), 0, 4))) = Y
	ab = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(W+Z<<(uint(ab)%32))), 0, 2))) = h(j)
	*I(p.Add(a, base.MemoryEA(m, v(u(V+aa)), 0, 4))) = 0
	ba = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+36)) = ba + ab
	bb = *I(p.Add(a, v(u(b))+4))
	ac = 37
	*I(p.Add(a, v(u(b))+4)) = Y + (bb*ac+j)*ac
l:
	ai = X + -1
	if ai != 0 {
		e = c
		X = ai
		goto k
	}
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	o = m.T0[bh].(func(*base.Module, i, i, i) i)(m, l0, c, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if c != l2+-1 {
		goto d
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if n != bl {
		goto d
	}
	bn = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 20, 4)))
	aj = m.T0[bo].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+36))
	al = ak << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(U+al)), 0, 4))) = aj
	am = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(W+ak<<(uint(am)%32))), 0, 2))) = h(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(V+al)), 0, 4))) = 0
	bq = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+36)) = bq + am
	br = *I(p.Add(a, v(u(b))+4))
	an = 37
	*I(p.Add(a, v(u(b))+4)) = aj + (br*an+o)*an
e:
	at = Fn59955(m, l0, b, l5)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if g < 1 {
		k = at
		goto b
	}
	au = 1
	av = g + au
	D = g<<(uint(au)%32) + (f + 64) + -2
	E = g<<2 + f + -4
	q = at
m:
	d = Fn60392(m, 28)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if G == F {
		aw = F
		goto o
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aw = by
o:
	if q == 0 {
		ax = F
		goto p
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ax = bz
p:
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = q
	*I(p.Add(a, v(u(d))+20)) = G
	*H(p.Add(a, v(u(d))+16)) = h(ay)
	*I(p.Add(a, u(d))) = 11476684
	az = 37
	*I(p.Add(a, v(u(d))+4)) = (ay*az+aw)*az + ax + -195751071
n:
	aA = Fn59955(m, l0, d, l5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aB = av + -1
	if 1 < u(aB) {
		av = aB
		D = D + -2
		E = E + -4
		q = aA
		goto m
	}
	k = aA
b:
	m.G0 = f + 96
	return k
f:
	r = l1
	s = l4
	N = 0
	t = f
	w = f + 64
q:
	x = base.I32_div_s(s, i(2))
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	l = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, l0, r, l3, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i) i)(m, l0, l, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(aN)
	aP = Fn59956(m, l0, r, l, l3, x, l5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = aP
	O = N + 1
	y = s - x
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 44, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < y {
		r = l
		s = y
		N = O
		t = t + 4
		w = w + 2
		goto q
	}
	P = y
	g = O
	Q = l
	goto g
a:
	return 0
h:
	*I(p.Add(a, u(l5))) = 7
	k = L
	goto b
i:
	T = R
	goto j
c:
	z = Fn59953(m, l0, e, c, n, l5)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	A = 0
	ad = *I(p.Add(a, v(u(b))+36))
	ae = b + ad<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+40)), 0, 4))) = A
	af = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(b+ad<<(uint(af)%32)+60)), 0, 2))) = h(j)
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+16)), 0, 4))) = z
	bd = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+36)) = bd + af
	be = *I(p.Add(a, v(u(b))+4))
	if z == A {
		ag = A
		goto r
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ag = bf
r:
	ah = 37
	*I(p.Add(a, v(u(b))+4)) = ag + (be*ah+j)*ah
	goto l
d:
	B = Fn59953(m, l0, c, l2, n, l5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = 0
	ao = *I(p.Add(a, v(u(b))+36))
	ap = b + ao<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+40)), 0, 4))) = C
	aq = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(b+ao<<(uint(aq)%32)+60)), 0, 2))) = h(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+16)), 0, 4))) = B
	bt = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+36)) = bt + aq
	bu = *I(p.Add(a, v(u(b))+4))
	if B == C {
		ar = C
		goto s
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	ar = bv
s:
	as = 37
	*I(p.Add(a, v(u(b))+4)) = ar + (bu*as+o)*as
	goto e
	goto e
}
func Fn61225(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var aW, c, w, ac, aX, aY, K, ad, ae, af, L, ag, N, ah, ai, O i
	var r, P, aj, aZ, a0, a1, ak, n, o, al, d, a2, a3, am, Q, an i
	var a4, a5, a6, x, a7, ao, a8, y, z, A, ap, aq, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, ar, bi, bj, as, bk, bl, bm, bn, bo, q, R i
	var bp, bq, br, bs, bt, at, bu, bv, bw, bx, by, au, bz, bA, av, C i
	var S, bB, aw, bC, ax, bD, bE, bF, ay, bG, T, s, g, bH, bI, bJ i
	var bK, bL, bM, bN, az, D, aA, U, bO, bP, bQ, bR, aB, bS, bT, aC i
	var bU, bV, bW, bX, aD, bY, bZ, b0, b1, E, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, aE, cc, cd, ce, cf, cg, ch, aF, ci, cj, aG, V i
	var aH, aI, ck, cl, cm, cn, co, cp, aJ, k, W, cq, cr, cs, ct, cu i
	var aK, cv, cw, aL, cx, aM, aN, cy, cz, h, e, f, cA, F, aO, aP i
	var cB, cC i
	var X, t, aQ, Y, Z, cD, aa, G, l, aR, aS, cE, aT, aU, aV, ab j
	_, _, _, _, _ = a5, bO, bS, b0, ce
	aW = m.G0
	c = aW - 448
	m.G0 = c
	base.MemoryFill(m, c+232, i(0), i(56))
	base.MemoryFill(m, c+312, i(0), i(52))
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8))) = X
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 1))) = b(w)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+404)), 0, 1))) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4))) = w
	*B(p.Add(a, v(u(c))+372)) = b(w)
	*J(p.Add(a, v(u(c))+364)) = 4294967295
	*J(p.Add(a, v(u(c))+376)) = X
	*J(p.Add(a, v(u(c))+396)) = X
	base.MemoryFill(m, c+48, i(0), i(56))
	base.MemoryFill(m, c+128, i(0), i(52))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = t
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 1))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+220)), 0, 1))) = b(ac)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+432)), 0, 8))) = t
	*J(p.Add(a, v(u(c))+192)) = t
	*J(p.Add(a, v(u(c))+212)) = t
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 6, 2))))
	K = aY & 8
	if K != 0 {
		goto m
	}
	ad = 25321
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1048, 4))) = ad
	if K != 0 {
		goto o
	}
	ae = 25323
p:
	*I(p.Add(a, v(u(l0))+1044)) = ae
	if K != 0 {
		goto q
	}
	af = 25325
r:
	*I(p.Add(a, v(u(l0))+1040)) = af
	L = 0
	*I(p.Add(a, v(u(c))+224)) = L
	*B(p.Add(a, v(u(c))+188)) = b(L)
	*J(p.Add(a, v(u(c))+180)) = 4294967295
	*I(p.Add(a, v(u(c))+256)) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	ag = *I(p.Add(a, v(u(l0))+960))
	N = *I(p.Add(a, v(u(l0))+924))
	aQ = 4088
	if v(aQ) < v(l2) {
		goto s
	}
	Y = aQ
t:
	ah = N + 4
	Z = base.I64_extend_i32_u(ah)
	cD = base.I64_div_u_s(Y+-32, Z)
	if 4294967295 < v(cD) {
		goto u
	}
	aa = Y
v:
	if v(aa) < 4088 {
		aM = ag
		goto e
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 8)))
	ai = 1
	l = aa
	O = ai
w:
	if 4294967294 < v(G) {
		goto f
	}
	if v(l) < v((G+1)*Z) {
		goto f
	}
	n = O
	o = base.I32_wrap_i64(G) + ai
x:
	al = o * ah
	d = Fn52206(m, al+336, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 8))) = 32
	*I(p.Add(a, v(u(c))+420)) = 0
	a3 = base.I32_div_s(n, i(2))
	if u(n+1) < 3 {
		goto z
	}
	am = a3
A:
	*I(p.Add(a, v(u(c))+428)) = am
	if n != 0 {
		goto B
	}
	Q = 255
C:
	*I(p.Add(a, v(u(c))+424)) = Q
	an = Fn52206(m, Q<<5, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+416)) = an
	if an != 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+424)) = 0
D:
	if l1 != 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+32)) = o
	a5 = Fn9414(m, 1558720, c+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
E:
	x = d + o<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	a7 = *I(p.Add(a, v(u(l0))+1032))
	ao = m.T0[a7].(func(*base.Module, i, i) i)(m, l0, x)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ao != 0 {
		T = ao
		s = 0
		goto g
	}
	y = d
	z = 0
h:
	A = *I(p.Add(a, v(u(l0))+928))
	ap = *I(p.Add(a, v(u(l0))+924))
	if u(A) <= u(ap) {
		goto F
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = A
	a9 = *I(p.Add(a, v(u(c))+72))
	if a9 != 0 {
		goto G
	}
	ba = *I(p.Add(a, v(u(l0))+1024))
	bb = Fn52143(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(l0))+960))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 52, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 708, 4)))
	bg = Fn52065(m, c+48, bb, 770387, 65536, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		h = d
		goto c
	}
G:
	ar = *I(p.Add(a, v(u(c))+88))
	bi = *I(p.Add(a, v(u(c))+92))
	if u(bi) < u(ar+4) {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = A
	bj = *I(p.Add(a, v(u(c))+88))
	as = bj + 4
	*I(p.Add(a, v(u(c))+88)) = as
	q = A
	R = as
I:
	bp = *I(p.Add(a, v(u(c))+92))
	if u(bp) < u(R+q) {
		goto J
	}
	if q == 0 {
		goto K
	}
	base.MemoryCopy(m, R, aq, q)
K:
	bq = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = bq + q
L:
	bE = *I(p.Add(a, u(y)))
	bF = *I(p.Add(a, v(u(l0))+1032))
	ay = m.T0[bF].(func(*base.Module, i, i) i)(m, l0, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if ay == 0 {
		goto h
	}
	T = ay
	s = z
g:
	g = -1
	if 0 < T {
		e = d
		f = g
		goto b
	}
	bH = *I(p.Add(a, v(u(c))+420))
	if bH == 0 {
		U = s
		goto M
	}
	bI = *I(p.Add(a, v(u(l0))+1040))
	bJ = Fn61027(m, c+416)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = m.T0[bI].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, s, bJ, c+232)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		e = d
		f = g
		goto b
	}
	bN = *I(p.Add(a, v(u(c))+420))
	az = -1
	D = bN + az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = D
	aA = D*(o+az) + s
	if D != 0 {
		goto N
	}
	U = aA
M:
	if l1 != 0 {
		goto O
	}
	*I(p.Add(a, u(c))) = U
	bO = Fn9414(m, 1558676, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
O:
	bQ = Fn61232(m, l0, d, U)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto i
	}
	e = d
	f = g
b:
	cA = *I(p.Add(a, v(u(c))+416))
	F = cA
	aO = e
	aP = f
P:
	Fn9058(m, aO)
	a = m.M
	if F == c+440 {
		goto j
	}
	if F == 0 {
		goto j
	}
	Fn9058(m, F)
	a = m.M
j:
	Fn52066(m, c+232)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn52066(m, c+48)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.G0 = c + 448
	return aP
m:
	ad = 25320
	goto n
o:
	ae = 25322
	goto p
q:
	af = 25324
	goto r
c:
	e = h
	f = -1
	goto b
e:
	aN = 0
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 52, 4)))
	Fn60820(m, cy, 309168, aN)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	h = aN
	goto c
s:
	Y = l2
	goto t
u:
	aa = base.I64_extend_i32_u(28 - N)
	goto v
Q:
	cx = *I(p.Add(a, v(u(l0))+960))
	aM = cx
	goto e
f:
	r = O
R:
	aR = base.I64_extend_i32_u(r << 5)
	if v(l) < v(aR) {
		goto k
	}
	aS = base.I64_div_u_s(l-aR, Z)
	P = base.I32_wrap_i64(aS)
	if u(P) < 2 {
		goto k
	}
	if u(r) <= u(P) {
		goto S
	}
k:
	aj = 0
	aZ = *I(p.Add(a, v(u(l0))+960))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 52, 4)))
	Fn60820(m, a0, 309107, aj)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = aj
	goto c
T:
	n = r
	o = P
	goto x
S:
	cE = base.I64_div_u_s(G, (aS+-1)&4294967295)
	ak = base.I32_wrap_i64(cE) + 1
	if ak != r {
		r = ak
		goto R
	}
	goto T
a:
	return 0
y:
	aT = 4088
	aU = j(v(l)>>2) * 3
	if l != aT {
		goto U
	}
	aV = aU
V:
	if v(l) < 5452 {
		goto W
	}
	ab = aU
X:
	if 4087 < v(ab) {
		l = ab
		O = n
		goto w
	}
	goto Q
z:
	am = 255
	goto A
B:
	Q = n
	goto C
F:
	at = z + 1
	if at != o {
		av = ap
		C = at
		goto Y
	}
	bu = *I(p.Add(a, v(u(l0))+1040))
	bv = Fn61027(m, c+416)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = m.T0[bu].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, z, bv, c+232)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		h = d
		goto c
	}
	*I(p.Add(a, u(d))) = x
	au = *I(p.Add(a, v(u(l0))+924))
	if au == 0 {
		goto Z
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	base.MemoryCopy(m, x, bz, au)
Z:
	bA = *I(p.Add(a, v(u(l0))+924))
	av = bA
	C = 1
Y:
	S = d + C<<2
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(S+-4)), 0, 4)))
	aw = bB + av
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aw
	bC = *I(p.Add(a, v(u(l0))+1032))
	ax = m.T0[bC].(func(*base.Module, i, i) i)(m, l0, aw)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ax == 0 {
		y = S
		z = C
		goto h
	}
	T = ax
	s = C
	goto g
H:
	bk = *I(p.Add(a, v(u(c))+140))
	bl = m.T0[bk].(func(*base.Module, i, i, i) i)(m, c+48, c+444, 4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		h = d
		goto c
	}
	bn = *I(p.Add(a, v(u(c))+88))
	bo = *I(p.Add(a, v(u(c))+444))
	q = bo
	R = bn
	goto I
J:
	br = *I(p.Add(a, v(u(c))+140))
	bs = m.T0[br].(func(*base.Module, i, i, i) i)(m, c+48, aq, q)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto L
	}
	h = d
	goto c
l:
	F = aL
	aO = d
	aP = -1
	goto P
i:
	b5 = Fn61235(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		e = d
		f = g
		goto b
	}
	b7 = Fn61002(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		e = d
		f = g
		goto b
	}
	b9 = *I(p.Add(a, v(u(c))+72))
	if b9 == 0 {
		goto d
	}
	ca = *I(p.Add(a, v(u(l0))+920))
	cb = *I(p.Add(a, v(u(l0))+960))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 48, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 544, 4)))
	if l1 != 0 {
		goto aa
	}
	ce = Fn9419(m, 125398)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
aa:
	cg = Fn52085(m, c+48, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		e = d
		f = g
		goto b
	}
	aF = 0
	ci = Fn52084(m, c+48, 1, 0, aF, aF)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		e = d
		f = g
		goto b
	}
ab:
	aG = *I(p.Add(a, v(u(c))+64))
	V = aG + 4
	aH = *I(p.Add(a, v(u(c))+68))
	if u(aH) < u(V) {
		goto ac
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	*I(p.Add(a, v(u(c))+44)) = aI
	aJ = aH
	k = aI
	W = V
ad:
	if u(aJ) < u(W+k) {
		goto ae
	}
	if k == 0 {
		goto af
	}
	base.MemoryCopy(m, d, W, k)
af:
	cq = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+64)) = cq + k
	aK = k
ag:
	cv = Fn61190(m, aE, ca, d, aK-cd)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto ab
	}
	e = d
	f = g
	goto b
N:
	aB = base.I32_div_u_s(al, N)
	if D < 31 {
		goto ah
	}
	if l1 != 0 {
		goto ai
	}
	*I(p.Add(a, v(u(c))+16)) = aA
	bS = Fn9414(m, 1558698, c+16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
ai:
	aC = *I(p.Add(a, v(u(c))+416))
	bU = Fn61233(m, l0, aB, d, aC, c+444, c+232)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		aL = aC
		goto l
	}
ah:
	bW = Fn52085(m, c+232, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		h = d
		goto c
	}
	aD = 0
	bY = Fn52084(m, c+232, 1, 0, aD, aD)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		h = d
		goto c
	}
	if l1 != 0 {
		goto aj
	}
	b0 = Fn9419(m, 101300)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
aj:
	E = *I(p.Add(a, v(u(c))+416))
	b2 = *I(p.Add(a, v(u(c))+444))
	b3 = Fn61234(m, l0, aB, c+232, 0, d, E, E, E+b2<<5)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		aL = E
		goto l
	}
	goto i
d:
	e = d
	f = 0
	goto b
ac:
	ck = *I(p.Add(a, v(u(c))+136))
	cl = m.T0[ck].(func(*base.Module, i, i, i) i)(m, c+48, c+44, 4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto d
	}
	cn = *I(p.Add(a, v(u(c))+68))
	co = *I(p.Add(a, v(u(c))+64))
	cp = *I(p.Add(a, v(u(c))+44))
	aJ = cn
	k = cp
	W = co
	goto ad
ae:
	cr = *I(p.Add(a, v(u(c))+136))
	cs = m.T0[cr].(func(*base.Module, i, i, i) i)(m, c+48, d, k)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto d
	}
	cu = *I(p.Add(a, v(u(c))+44))
	aK = cu
	goto ag
U:
	aV = aT
	goto V
W:
	ab = aV
	goto X
}
func Fn65048(m *base.Module, l0 int32) int32 {
	a := m.M
	var a5, b, c, a6, z, g, a7, A, a8, a9, B, ba, bb, C, bc, bd i
	var D, be, bf, E, bg, bh, h, bi, l, bj, bk, bl, bm, bn, s, t i
	var F, bo, bp, bq, G, w, x, H, br, bs, bt, K, bu, bv, d, bw i
	var e, bx, o, by, L, N, bz, bA, bB, O, f, bC, n, bD, P, Q i
	var bE, bF, R, T, U, q, bG, bH, V, W, X, Y, Z, bI, aa, ab i
	var ac, ad, ae, bJ, bK, bL, bM, af, bN, bO, bP, bQ, ag, ah, ai, aj i
	var ak, bR, al, am, an, ao, ap, bS, bT, bU, bV, bW, bX, bY, bZ, b0 i
	var b1, aq, ar, b2, r, as, b3, b4, at, b5, au, av, aw, ax, ay, b6 i
	var az, aA, aB, aC, aD, b7, b8, aE, b9, ca, cb, aF, aG, aH, aI, aJ i
	var cc, aK, aL, aM, aN, aO, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, aP, cp, aQ, cq, cr, cs, ct, cu, cv, aR, aS, aT, aU, aV i
	var cw, cx, cy, cz, aW, cA, cB, cC, cD, aX, cE, cF, cG, cH, aY, cI i
	var cJ, cK, cL, aZ, cM, cN, cO, cP, cQ, cR, cS, cT, cU, a0, a1, a2 i
	var a3, a4, cV i
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, y, c7, c8, c9, da j
	_, _, _, _, _, _, _, _, _, _, _ = a8, ba, bc, be, bg, bu, cl, cn, cq, cr, ct
	a5 = m.G0
	b = a5 - 240
	m.G0 = b
	c = Fn27255(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	z = 0
	base.AtomicStore32_8(m, c, i(9081), z)
	base.AtomicStore32_8(m, c, i(9082), z)
	g = Fn9646(m, b+132, 858861)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		h = b + 132
		goto b
	}
	A = g + 12
	a8 = Fn9646(m, A, 859543)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		h = A
		goto b
	}
	B = g + 24
	ba = Fn9646(m, B, 859149)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		h = B
		goto b
	}
	C = g + 36
	bc = Fn9646(m, C, 858910)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		h = C
		goto b
	}
	D = g + 48
	be = Fn9646(m, D, 859397)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		h = D
		goto b
	}
	E = g + 60
	bg = Fn9646(m, E, 858949)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		h = E
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4))) = 0
	*J(p.Add(a, v(u(b))+224)) = 0
	Fn16335(m, b+224, g, g+72, 6)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto k
	}
	w = 72
l:
	x = b + 132 + w
	H = -1
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+H)), 0, 1))))
	if H < br {
		goto m
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
m:
	K = w + -12
	if K != 0 {
		w = K
		goto l
	}
	bu = Fn25475(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	d = Fn9646(m, b+120, 281678)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	e = Fn9646(m, b+108, 61030)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto f
	}
	o = Fn9012(m, 8)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = c
	*I(p.Add(a, u(o))) = 9959732
	*I(p.Add(a, v(u(b))+64)) = 0
	*J(p.Add(a, v(u(b))+56)) = 0
	L = *I(p.Add(a, v(u(b))+224))
	N = *I(p.Add(a, v(u(b))+228))
	bz = base.I32_div_s(N-L, i(12))
	Fn22263(m, b+56, L, N, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+72)) = c
	*I(p.Add(a, v(u(b))+68)) = 9959752
	bB = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+56)) = 0
	*I(p.Add(a, v(u(b))+76)) = bB
	cY = *J(p.Add(a, v(u(b))+60))
	*J(p.Add(a, v(u(b))+60)) = 0
	*J(p.Add(a, v(u(b))+80)) = cY
	O = b + 76
	f = Fn22264(m, b+88, b+68)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
	n = Fn9012(m, 12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 33280
	*I(p.Add(a, v(u(n))+4)) = c
	*I(p.Add(a, u(n))) = 9959772
	*I(p.Add(a, v(u(b))+40)) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	P = *I(p.Add(a, v(u(b))+224))
	Q = *I(p.Add(a, v(u(b))+228))
	bE = base.I32_div_s(Q-P, i(12))
	Fn22263(m, b+32, P, Q, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+44)) = R
	T = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+48)) = T
	U = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+52)) = U
	*J(p.Add(a, v(u(b))+32)) = 0
	q = Fn9012(m, 12)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = U
	*I(p.Add(a, v(u(q))+4)) = T
	*I(p.Add(a, u(q))) = R
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	y = 0
	*J(p.Add(a, u(d))) = y
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = y
	aq = 8
	ar = d + aq
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	r = 0
	*I(p.Add(a, u(ar))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = b2
	as = e + aq
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+156)), 0, 4))) = b3
	*I(p.Add(a, u(as))) = r
	*I(p.Add(a, v(u(b))+52)) = r
	*J(p.Add(a, v(u(b))+44)) = y
	*I(p.Add(a, v(u(b))+132)) = c
	*J(p.Add(a, v(u(b))+136)) = c6
	*J(p.Add(a, v(u(b))+148)) = c7
	*I(p.Add(a, v(u(b))+172)) = 10267880
	*I(p.Add(a, v(u(b))+168)) = 13279
	*I(p.Add(a, v(u(b))+160)) = o
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(b))+176)) = c8
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(b))+184)) = b4
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(b))+188)) = at
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if b5 == r {
		goto o
	}
	*I(p.Add(a, v(u(f))+8)) = 13280
	*I(p.Add(a, v(u(f))+12)) = 9916788
o:
	*I(p.Add(a, v(u(b))+220)) = 10267928
	*I(p.Add(a, v(u(b))+216)) = 13281
	*I(p.Add(a, v(u(b))+208)) = q
	*I(p.Add(a, v(u(b))+204)) = 10267912
	*I(p.Add(a, v(u(b))+200)) = 13282
	*I(p.Add(a, v(u(b))+192)) = n
	*I(p.Add(a, v(u(b))+12)) = b + 44
	au = b + 12
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if aw == 0 {
		goto p
	}
	Fn14958(m, av, aw)
	a = m.M
	ax = *I(p.Add(a, u(au)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	Fn9018(m, ay, b6-ay)
	a = m.M
p:
	*I(p.Add(a, v(u(b))+12)) = b + 32
	az = b + 12
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if aB == 0 {
		goto q
	}
	Fn14958(m, aA, aB)
	a = m.M
	aC = *I(p.Add(a, u(az)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	Fn9018(m, aD, b7-aD)
	a = m.M
q:
	b8 = *I(p.Add(a, v(u(f))+12))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	if aE == 0 {
		goto r
	}
	b9 = *I(p.Add(a, u(f)))
	m.T0[aE].(func(*base.Module, i))(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto s
	}
r:
	*I(p.Add(a, v(u(b))+68)) = 9959752
	*I(p.Add(a, v(u(b))+12)) = O
	aF = b + 12
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if aH == 0 {
		goto t
	}
	Fn14958(m, aG, aH)
	a = m.M
	aI = *I(p.Add(a, u(aF)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	Fn9018(m, aJ, cc-aJ)
	a = m.M
t:
	*I(p.Add(a, v(u(b))+12)) = b + 56
	aK = b + 12
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if aM == 0 {
		goto u
	}
	Fn14958(m, aL, aM)
	a = m.M
	aN = *I(p.Add(a, u(aK)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	Fn9018(m, aO, cd-aO)
	a = m.M
u:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ce {
		goto v
	}
	cf = *I(p.Add(a, u(e)))
	cg = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
v:
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ch {
		goto w
	}
	ci = *I(p.Add(a, u(d)))
	cj = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
w:
	Fn15291(m, b+12, b+132)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	cl = Fn22269(m, l0, b+12)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto e
	}
	cn = Fn22270(m, b+12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4260, 4)))
	if aP == cp {
		goto x
	}
	aQ = c + 3240
	cq = Fn9546(m, aQ)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[82]))) = aP
	cr = Fn9550(m, aQ)
	a = m.M
x:
	cx = m.G1
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = cy
	cz = *I(p.Add(a, v(u(b))+220))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 4, 4)))
	if aW == 0 {
		goto y
	}
	cA = *I(p.Add(a, v(u(b))+208))
	m.T0[aW].(func(*base.Module, i))(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto z
	}
y:
	cD = *I(p.Add(a, v(u(b))+204))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	if aX == 0 {
		goto A
	}
	cE = *I(p.Add(a, v(u(b))+192))
	m.T0[aX].(func(*base.Module, i))(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto B
	}
A:
	cH = *I(p.Add(a, v(u(b))+188))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 4, 4)))
	if aY == 0 {
		goto C
	}
	cI = *I(p.Add(a, v(u(b))+176))
	m.T0[aY].(func(*base.Module, i))(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto D
	}
C:
	cL = *I(p.Add(a, v(u(b))+172))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 4, 4)))
	if aZ == 0 {
		goto E
	}
	cM = *I(p.Add(a, v(u(b))+160))
	m.T0[aZ].(func(*base.Module, i))(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto F
	}
E:
	cP = i(*S(p.Add(a, v(u(b))+159)))
	if -1 < cP {
		goto G
	}
	cQ = *I(p.Add(a, v(u(b))+148))
	cR = *I(p.Add(a, v(u(b))+156))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
G:
	cS = i(*S(p.Add(a, v(u(b))+147)))
	if -1 < cS {
		goto H
	}
	cT = *I(p.Add(a, v(u(b))+136))
	cU = *I(p.Add(a, v(u(b))+144))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
H:
	*I(p.Add(a, v(u(b))+132)) = b + 224
	a0 = b + 132
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		goto I
	}
	Fn14958(m, a1, a2)
	a = m.M
	a3 = *I(p.Add(a, u(a0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	Fn9018(m, a4, cV-a4)
	a = m.M
I:
	m.G0 = b + 240
	return c
a:
	return 0
b:
	bi = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if b+132 == h {
		goto J
	}
	l = h + -12
K:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if -1 < bj {
		goto L
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
L:
	if l != b+132 {
		l = l + -12
		goto K
	}
J:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
k:
	bn = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = 72
M:
	t = b + 132 + s
	F = -1
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+F)), 0, 1))))
	if F < bo {
		goto N
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
N:
	G = s + -12
	if G != 0 {
		s = G
		goto M
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
c:
	cv = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = b + 224
	aR = b + 236
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aT == 0 {
		goto O
	}
	Fn14958(m, aS, aT)
	a = m.M
	aU = *I(p.Add(a, u(aR)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	Fn9018(m, aV, cw-aV)
	a = m.M
O:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
f:
	bY = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bZ {
		goto P
	}
	b0 = *I(p.Add(a, u(d)))
	b1 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto c
g:
	bU = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bV {
		goto Q
	}
	bW = *I(p.Add(a, u(e)))
	bX = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto f
h:
	bT = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, o, 8)
	a = m.M
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto g
d:
	bQ = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 9959752
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = O
	ag = b + 132
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ai == 0 {
		goto R
	}
	Fn14958(m, ah, ai)
	a = m.M
	aj = *I(p.Add(a, u(ag)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	Fn9018(m, ak, bR-ak)
	a = m.M
R:
	*I(p.Add(a, v(u(b))+132)) = b + 56
	al = b + 132
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if an == 0 {
		goto S
	}
	Fn14958(m, am, an)
	a = m.M
	ao = *I(p.Add(a, u(al)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	Fn9018(m, ap, bS-ap)
	a = m.M
S:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto h
i:
	bL = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 4, 4)))
	if af == 0 {
		goto T
	}
	bN = *I(p.Add(a, u(f)))
	m.T0[af].(func(*base.Module, i))(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto U
	}
T:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto d
j:
	bK = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, n, 12)
	a = m.M
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto i
n:
	bH = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = b + 44
	V = b + 132
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if X == 0 {
		goto V
	}
	Fn14958(m, W, X)
	a = m.M
	Y = *I(p.Add(a, u(V)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	Fn9018(m, Z, bI-Z)
	a = m.M
V:
	*I(p.Add(a, v(u(b))+132)) = b + 32
	aa = b + 132
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac == 0 {
		goto W
	}
	Fn14958(m, ab, ac)
	a = m.M
	ad = *I(p.Add(a, u(aa)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	Fn9018(m, ae, bJ-ae)
	a = m.M
W:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto j
U:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ct = Fn22271(m, b+132)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto c
z:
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
B:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn66464(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var r, b, g, s, t, h, k, d, e, l, w, x, y, c, z, A i
	var B, C, n, o, D, E, f, q, F, G, H, K, L, N, O i
	var P j
	_, _ = H, N
	r = m.G0
	b = r - 48
	m.G0 = b
	g = Fn66465(m, b+20, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	h = 1
	*I(p.Add(a, v(u(l0))+72)) = t + h
	k = l0 + 24
	d = h
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if e != 0 {
		goto g
	}
	if d&1 != 0 {
		goto b
	}
	l = 0
	w = base.AtomicLoad32_8u(m, l, i(23992980))
	if w != 1 {
		c = l
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 23992972, 4)))
	y = Fn9536(m, x)
	a = m.M
	c = y
h:
	z = base.AtomicLoad32_8u(m, c, i(316))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(308), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(312), 4)))))
	if z != 0 {
		goto b
	}
	if A-B < 61 {
		goto b
	}
	C = 1
	base.AtomicStore32_8(m, c, i(316), C)
b:
	if l1 != -1 {
		goto i
	}
	n = Fn9520(m, k, l0, 0)
	a = m.M
	o = 0
	if n == o {
		d = o
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	Fn66502(m, 3, 508209, 123, 497358, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	L = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+72)) = L + -1
	N = Fn66466(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = b + 48
	return base.B2i32(e != 0)
g:
	*I(p.Add(a, v(u(l0))+76)) = e + -1
	goto e
c:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn66466(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
f:
	if f == 73 {
		goto e
	}
	*I(p.Add(a, v(u(b))+16)) = f
	Fn66502(m, 3, 508209, 132, 497512, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto j
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l1
	Fn66474(m, b+24, b+40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = Fn9520(m, k, l0, b+24)
	a = m.M
	q = 0
	if f == q {
		d = q
		goto d
	}
	goto f
	goto f
}
