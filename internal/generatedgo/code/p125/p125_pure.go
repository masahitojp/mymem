package p125

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p124"
	"sync/atomic"
	p "unsafe"
)

func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, a6, b, a7, a8, L, ac, ad, ae, af, N, a9, ba, r, ag, O i
	var bb, bc, P, bd, s, be, ah, f, c, g, ai, k, aj, t, ak, al i
	var am, an, Q, bf, bg, w, ao, R, ap, aq, l, x, ar, bh, bi, bj i
	var as, n, bk, bl, bm, at, bn, bo, bp, au, bq, av, br, bs, aw, bt i
	var bu, ax, S, bv, bw, bx, ay, by, bz, bA, az, bB, bC, bD, aA, bE i
	var bF, bG, bH, aB, bI, T, bJ, d, h, e, bK, bL, aC, bM, o, bN i
	var bO, aD, bP, bQ, bR, aE, bS, aF, bT, bU, bV, bW, bX, bY, aG, aH i
	var y, z, V, aI, aJ, bZ, b0, b1, b2, aK, b3, aL, aM, aN, aO, W i
	var b4, b5, A, aP, X, b6, b7, aQ, C, Y, aR, D, aS, E, b8, b9 i
	var aT, ca, aU, aV, cb, cc, aW, cd, ce, cf, aX, cg, ch, ci, cj, ck i
	var cl, cm, cn, aY, co, cp, cq, F, G, cr, cs, Z, ct, q i
	var cu, cv, cw, cx, aZ, cy, a0, cz, cA, a1, H, a2, a3, a4, aa, a5 j
	var ab j
	K = 0
	a6 = m.G0
	b = a6 - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = K
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 1))))
	if a7&3 == K {
		goto g
	}
	a8 = *I(p.Add(a, v(u(l0))+32))
	L = *I(p.Add(a, v(u(l0))+4))
	ac = b + 24
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(ae) < 2 {
		O = ad
		goto h
	}
	af = ae + -2
	N = *I(p.Add(a, u(l1)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	r = a9<<8 | ba
	if u(af) < u(r) {
		O = ad
		goto h
	}
	*I(p.Add(a, v(u(l1))+4)) = af - r
	ag = N + 2
	*I(p.Add(a, u(l1))) = ag + r
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = r
	*I(p.Add(a, u(ac))) = ag
	O = 1
h:
	if O != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 523925, 1342, 314680)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 50, 110, P, P)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = P
d:
	m.G0 = b + 32
	return q
g:
	q = 1
	goto d
o:
	s = 0
	*I(p.Add(a, v(u(l0))+2104)) = s
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ah = be
	f = s
	c = s
	g = s
	ai = K
p:
	if ah == 0 {
		V = f
		aI = c
		aJ = ai
		goto i
	}
	k = 50
	aj = 1354
	t = b + 24
	ak = b + 16
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(am) < 2 {
		R = al
		goto j
	}
	an = am + -2
	Q = *I(p.Add(a, u(t)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1, 1))))
	w = bf<<8 | bg
	if u(an) < u(w) {
		R = al
		goto j
	}
	*I(p.Add(a, v(u(t))+4)) = an - w
	ao = Q + 2
	*I(p.Add(a, u(t))) = ao + w
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = w
	*I(p.Add(a, u(ak))) = ao
	R = 1
j:
	if R == 0 {
		F = aj
		G = k
		goto f
	}
	ap = *I(p.Add(a, v(u(b))+28))
	if u(ap) < 4 {
		F = aj
		G = k
		goto f
	}
	aq = ap + -4
	*I(p.Add(a, v(u(b))+28)) = aq
	l = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+24)) = l + 4
	x = *I(p.Add(a, v(u(b))+20))
	if x != 0 {
		goto q
	}
	F = 1360
	G = k
f:
	Fn2571(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn2573(m, 523925, F, 314680)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Z = 0
	Fn863(m, l0, G, 110, Z, Z)
	a = m.M
	ct = m.ExcPending
	if ct == 0 {
		q = Z
		goto d
	}
a:
	return 0
b:
	cp = *I(p.Add(a, v(u(b))+12))
	Fn456(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	q = 0
	goto d
i:
	bZ = *I(p.Add(a, v(u(b))+12))
	if bZ == 0 {
		goto g
	}
	b0 = *I(p.Add(a, u(l1)))
	b1 = *I(p.Add(a, v(u(l0))+168))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	aK = Fn2821(m, V)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aK < 1 {
		goto b
	}
	aL = b + 16
	aM = 0
	aN = *I(p.Add(a, v(u(l1))+4))
	if u(aN) < 2 {
		X = aM
		goto k
	}
	aO = aN + -2
	W = *I(p.Add(a, u(l1)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	A = b4<<8 | b5
	if u(aO) < u(A) {
		X = aM
		goto k
	}
	*I(p.Add(a, v(u(l1))+4)) = aO - A
	aP = W + 2
	*I(p.Add(a, u(l1))) = aP + A
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = A
	*I(p.Add(a, u(aL))) = aP
	X = 1
k:
	if X == 0 {
		goto r
	}
	b6 = *I(p.Add(a, v(u(b))+16))
	b7 = *I(p.Add(a, v(u(b))+20))
	aQ = L
	C = b7
	Y = 0
	aR = aJ
	D = b6
s:
	if u(g) < u(Y) {
		goto t
	}
	if C == 0 {
		goto u
	}
	aS = C + -1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if u(E) <= u(aS) {
		goto v
	}
u:
	Fn2571(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn2573(m, 523925, 1548, 314680)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aT = 0
	Fn863(m, l0, 50, 110, aT, aT)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
q:
	cu = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	cv = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	cw = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	cx = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	ar = *I(p.Add(a, v(u(l0))+1956))
	if ar == 0 {
		goto w
	}
	bh = *I(p.Add(a, v(u(b))+16))
	bi = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, a8, bh, x, b+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		F = 1366
		G = 80
		goto f
	}
w:
	as = *I(p.Add(a, v(u(b))+12))
	if as == 0 {
		goto x
	}
	n = Fn457(m, as, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2573(m, 523925, 1425, 314680)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	at = 0
	Fn863(m, l0, 80, 786691, at, at)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
e:
	ah = aq
	f = y
	c = z
	g = g + 1
	ai = k
	goto p
l:
	*I(p.Add(a, v(u(b))+12)) = 0
	y = aG
	z = aH
	goto e
c:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 708, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 52, 4)))
	aC = bL & 255
	if 13 < u(aC) {
		o = 0
		goto z
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(L+aC<<2)), 716, 4)))
	o = bM
z:
	if o != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn2573(m, 523925, 1512, 314680)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aD = 0
	Fn863(m, l0, 80, 786691, aD, aD)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
x:
	aZ = *J(p.Add(a, v(u(l0))+1984))
	if aZ&16384 != 0 {
		goto B
	}
	if aZ&16777216 != 0 {
		goto m
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if br == 0 {
		goto m
	}
B:
	*I(p.Add(a, v(u(l0))+2104)) = 1
	if x != 32 {
		y = f
		z = c
		goto e
	}
	bs = *I(p.Add(a, v(u(b))+16))
	aw = Fn461(m, l0, bs, 32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aw == 0 {
		y = f
		z = c
		goto e
	}
	*I(p.Add(a, v(u(b))+12)) = aw
C:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if bC != 0 {
		goto D
	}
	bD = *I(p.Add(a, v(u(b))+12))
	T = bD
n:
	cy = j(*U(p.Add(a, base.MemoryEA(m, v(u(T)), 744, 4))))
	a0 = Fn4041(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	if g != 0 {
		h = d
		e = c
		goto c
	}
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 680, 8)))
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 688, 8)))
	a1 = a0 - cA
	if v(a0) < v(a1) {
		goto E
	}
	H = a1
F:
	if v(cz) < v(H) {
		h = d
		e = c
		goto c
	}
	a2 = 1000000
	a3 = (cv<<16 | cu<<24 | cw<<8 | cx) * a2
	a4 = a3 - cy*a2
	if v(a3) < v(a4) {
		goto G
	}
	aa = a4
H:
	a5 = H + 1000000000
	if v(a5) < v(H) {
		goto I
	}
	ab = a5
J:
	if v(ab) < v(aa) {
		h = d
		e = c
		goto c
	}
	if v(aa+10000000000) < v(ab) {
		h = d
		e = c
		goto c
	}
	*I(p.Add(a, v(u(l0))+2208)) = 1
	h = d
	e = c
	goto c
y:
	bo = *I(p.Add(a, v(u(b))+12))
	Fn456(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = n
	au = *I(p.Add(a, v(u(l0))+1844))
	if au == 0 {
		goto K
	}
	base.MemoryCopy(m, n+624, l0+1848, au)
K:
	bq = *I(p.Add(a, v(u(l0))+1844))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 620, 4))) = bq
	if g != 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = 1
L:
	av = 1
	*I(p.Add(a, v(u(l0))+2104)) = av
	h = n
	e = av
	goto c
m:
	bu = *I(p.Add(a, v(u(b))+16))
	ax = 0
	S = Fn537(m, l0, bu, x, ax, ax, b+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if S != 3 {
		goto M
	}
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 523925, 1460, 314680)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ay = 0
	Fn863(m, l0, 50, 110, ay, ay)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
M:
	if 1 < u(S) {
		goto N
	}
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 523925, 1466, 314680)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	az = 0
	Fn863(m, l0, 80, 786691, az, az)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
N:
	switch S + -2 {
	case 0, 2:
		y = f
		z = c
		goto e
	default:
		goto C
	}
D:
	aA = *I(p.Add(a, v(u(b))+12))
	bE = i(*B(p.Add(a, v(u(l0))+1987)))
	if bE&1 != 0 {
		T = aA
		goto n
	}
	bF = *I(p.Add(a, v(u(l0))+2264))
	bG = Fn467(m, bF, aA)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(b))+12))
	if bG != 0 {
		T = aB
		goto n
	}
	Fn456(m, aB)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aG = f
	aH = c
	goto l
E:
	H = 0
	goto F
G:
	aa = 0
	goto H
I:
	ab = -1
	goto J
A:
	bQ = *I(p.Add(a, v(u(l0))+604))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 52, 4)))
	aE = bR & 255
	if 13 < u(aE) {
		aF = 0
		goto O
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(L+aE<<2)), 716, 4)))
	aF = bS
O:
	bT = Fn2817(m, aF)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn2816(m, o, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		V = o
		aI = e
		aJ = k
		goto i
	}
	bX = *I(p.Add(a, v(u(b))+12))
	Fn456(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = 0
	*I(p.Add(a, v(u(l0))+2104)) = 1
	aG = o
	aH = e
	goto l
r:
	Fn2571(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn2573(m, 523925, 1542, 314680)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aY = 0
	Fn863(m, l0, 50, 110, aY, aY)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
t:
	*I(p.Add(a, v(u(b))+16)) = D
	*I(p.Add(a, v(u(b))+20)) = C
	if aQ == aK {
		goto P
	}
	Fn2571(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn2573(m, 523925, 1554, 314680)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aW = 0
	Fn863(m, l0, 50, 110, aW, aW)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
v:
	aU = 1
	aV = D + aU
	aQ = E
	C = aS - E
	Y = Y + aU
	aR = aV
	D = aV + E
	goto s
P:
	ce = *I(p.Add(a, v(u(l0))+168))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 4, 4)))
	aX = 0
	cg = *I(p.Add(a, v(u(b))+12))
	ch = Fn720(m, l0, V, cf, b0-b2, aR, aX, cg, aX, aI)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2228, 4))) = g
	cj = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+1880)) = cl
	q = 1
	goto d
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aj, b, ak, al, H, c, am, h, an, ao, ap, aq, d, K, L i
	var ar, N, as, q, g, at, O, P, Q, k, e, r, s, R, au, t i
	var av, aw, ax, S, T, ay, az, aA, w, aB, U, aC, aD, aE, V, l i
	var x, aF, aG, aH, aI, y, W, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var X, aS, aT, aU, aV, aW, Y, n, aX, aY, aZ, Z, a0, a1, o, z i
	var aa, A, C, a2, f, ab, a3, ac, a4, D, ad, ae, af, E, F, a5 i
	var a6, ag, ah i
	var ai j
	_ = au
	G = 0
	aj = m.G0
	b = aj - 32
	m.G0 = b
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak == G {
		ah = G
		goto e
	}
	Fn1421(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = 0
	c = Fn1423(m, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		f = H
		goto b
	}
	h = l0 + 24
	an = Fn1369(m, h, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = H
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if ap&4 != 0 {
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
		*I(p.Add(a, v(u(h))+16)) = aq | 4
	}
	d = l0 + 4
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = K
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = 2
	L = 4
	*I(p.Add(a, v(u(b))+12)) = b + L
	ar = *I(p.Add(a, v(u(l1))+16))
	if ar&L != 0 {
		N = b + 12
		as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
		*I(p.Add(a, v(u(N))+16)) = as | 4
	}
	q = *I(p.Add(a, v(u(l1))+4))
	g = q + -1
	at = i(*B(p.Add(a, v(u(l1))+16)))
	if at&4 == 0 {
		goto j
	}
	O = *I(p.Add(a, v(u(l1))+8))
	P = 0
	if P < O {
		goto k
	}
	Q = P
l:
	k = 0
	e = k
	r = k
	s = k
	R = k
m:
	if Q == e {
		goto n
	}
	au = base.B2i32(g == e)
	if g == e {
		goto o
	}
	t = R
p:
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+r)), 0, 4)))
	ax = Fn1357(m, aw)
	a = m.M
	if g == e {
		goto q
	}
	S = 0
r:
	e = e + 1
	r = r + 4
	s = (t^-1)&32 + s + S
	R = t
	goto m
e:
	m.G0 = b + 32
	return ah
a:
	return 0
b:
	if l2 == 0 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if ab == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l2))+36)) = ab + -1
t:
	ah = f
	goto e
d:
	aB = base.I32_div_s(w+31, i(32))
	*I(p.Add(a, u(l0))) = aB << 5
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = U
	aC = Fn1391(m, d, 32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
	aE = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = V
	l = 0
	*I(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, v(u(b))+16)) = base.B2i32(V != l)
	x = b + 12
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aF != 1 {
		y = l
		goto g
	}
	aG = *I(p.Add(a, u(x)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if aH != 1 {
		y = l
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	y = base.B2i32(aI == 0)
g:
	if y == 0 {
		goto u
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = W
v:
	aL = Fn1475(m, c, c, 32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if aN == 0 {
		goto w
	}
	aO = Fn1486(m, c, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto h
	}
c:
	f = 0
	goto b
j:
	if q != 0 {
		goto x
	}
	w = 0
	goto d
k:
	Q = O
	goto l
n:
	if q != 0 {
		goto y
	}
	T = 0
z:
	w = T
	goto d
o:
	t = -1
	goto p
q:
	S = ax
	goto r
y:
	T = s
	goto z
x:
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+g<<2)), 0, 4)))
	aA = Fn1357(m, az)
	a = m.M
	w = aA + g<<5
	goto d
u:
	aJ = Fn1452(m, c, d, b+12, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto c
	}
	goto v
h:
	X = 0
	aS = Fn1434(m, c, X, c, b+12, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(c))+4))
	if aU < 1 {
		Y = X
		goto A
	}
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	Y = aW
A:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = n
	*I(p.Add(a, v(u(l0))+64)) = Y
	*I(p.Add(a, v(u(d))+4)) = n
	*I(p.Add(a, v(u(d))+12)) = n
	aX = *I(p.Add(a, u(l0)))
	aY = Fn1391(m, d, aX<<1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		f = n
		goto b
	}
	Z = 0
	a0 = Fn1434(m, Z, d, d, h, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		f = Z
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+28))
	if z < o {
		goto B
	}
	aa = z
C:
	A = aa - o
	C = o << 2
D:
	if A == 0 {
		goto E
	}
	a2 = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+C)), 0, 4))) = 0
	A = A + -1
	C = C + 4
	goto D
w:
	aQ = Fn1373(m, c, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto c
	}
	goto h
B:
	aa = o
	goto C
E:
	*I(p.Add(a, v(u(l0))+8)) = z
	f = 1
	goto b
f:
	goto t
s:
	a3 = *I(p.Add(a, v(u(l2))+24))
	ac = a3 + -1
	*I(p.Add(a, v(u(l2))+24)) = ac
	a4 = *I(p.Add(a, v(u(l2))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(a4+ac<<2)), 0, 4)))
	ad = *I(p.Add(a, v(u(l2))+32))
	if u(ad) <= u(D) {
		goto i
	}
	ae = *I(p.Add(a, v(u(l2))+12))
	af = D - ad
	*I(p.Add(a, v(u(l2))+12)) = ae + af
	E = af
	F = (ae + -1) & 15
F:
	if E == 0 {
		goto i
	}
	if F != 0 {
		goto G
	}
	a5 = *I(p.Add(a, v(u(l2))+4))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 320, 4)))
	*I(p.Add(a, v(u(l2))+4)) = a6
	ag = 15
H:
	E = E + 1
	F = ag
	goto F
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
	*I(p.Add(a, v(u(l2))+32)) = D
	goto f
G:
	ag = F + -1
	goto H
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, G, H, K, L, N, O, P, Q, R, S, T, f, U, V i
	var W, X, Y, g, Z, aa, ab, ac, ad, ae, h, af, ag, j, ah, ai i
	var aj, k, ak, al, am, an, ao, l, ap, aq, ar, n, as, at, au, av i
	var o, q, aw, ax, ay, az, e, aA, aB, r, aC, aD, aE, aF, aG, s i
	var aH, aI, aJ, aK, t, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var w, aW, aX, aY, aZ, a0, x, a1, y, a2, a3, a4, a5, a6, a7, a8 i
	var z, a9, ba, bb, bc, A, bd, be, bf, bg, bh, bi, C, bj, bk, bl i
	var D, bm, bn, bo, bp, bq, br, E, bs, bt, bu, bv, bw, F, bx, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = 1
	switch l1 + -4097 {
	case 0:
		goto n
	case 1, 6:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4, 7:
		goto r
	case 5:
		goto s
	case 8, 10:
		goto t
	case 9:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	default:
	}
	switch l1 + -1 {
	case 0:
		goto y
	case 1:
		goto g
	case 2, 3:
		goto z
	case 4, 6:
		c = d
		goto c
	default:
	case 12:
		goto A
	}
b:
	c = -2
c:
	return c
h:
	return 0
d:
	*I(p.Add(a, v(u(b))+32)) = l2
	return 1
g:
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 527191, 641, 304986)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 4, 148, F, F)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
z:
	bt = *I(p.Add(a, v(u(l0))+64))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if bu != 912 {
		c = d
		goto c
	}
	goto g
x:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if bp == 1 {
		goto B
	}
	Fn2571(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2573(m, 527191, 618, 304986)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 4, 141, E, E)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
v:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if bg == 4 {
		goto C
	}
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 527191, 606, 304986)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 4, 141, C, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
u:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if ba == 4 {
		goto D
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 527191, 591, 304986)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 4, 141, A, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
r:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	switch aY + -4 {
	case 0, 2:
		goto E
	default:
	}
	Fn2571(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn2573(m, 527191, 570, 304986)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 4, 156, x, x)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
A:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aX
	return 1
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l3
	return 1
y:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aO = Fn4695(m, l3, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aQ == -1 {
		goto i
	}
	aR = *I(p.Add(a, v(u(b))+24))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if aS == aT {
		c = d
		goto c
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 527191, 556, 304986)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 4, 145, w, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return 0
t:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if aI == 4 {
		goto F
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 527191, 541, 304986)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 141, t, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
w:
	if 4294967291 < u(l2+-6) {
		goto G
	}
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 527191, 532, 304986)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 4, 165, s, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	if l3 == 0 {
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if 1 <= at {
		goto H
	}
	o = 0
I:
	if o == 0 {
		goto j
	}
	q = 0
	aw = *I(p.Add(a, v(u(l3))+4))
	if aw != 1 {
		e = q
		goto k
	}
	ax = *I(p.Add(a, u(l3)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if ay != 1 {
		e = q
		goto k
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	e = base.B2i32(az == 0)
k:
	if e == 0 {
		goto J
	}
j:
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 527191, 523, 304986)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 101, r, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
p:
	if 511 < l2 {
		goto K
	}
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 527191, 515, 304986)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 4, 120, n, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if W == 6 {
		goto L
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 527191, 483, 304986)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 4, 146, g, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = V
	return 1
n:
	if 5 < u(l2+-1) {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	H = Fn4695(m, G, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	if l2 != 6 {
		goto M
	}
	L = i(*B(p.Add(a, u(l0))))
	if L&48 == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(b))+24))
	if N == 0 {
		goto l
	}
f:
	*I(p.Add(a, v(u(b))+20)) = l2
	return 1
e:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 527191, 473, 304986)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 4, 144, f, f)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return 0
l:
	*I(p.Add(a, v(u(b))+24)) = 9490808
	goto f
M:
	O = *I(p.Add(a, v(u(l0))+64))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if P == 912 {
		goto e
	}
	if l2 != 4 {
		goto f
	}
	Q = i(*B(p.Add(a, v(u(l0))+1)))
	if Q&6 == 0 {
		goto e
	}
	R = *I(p.Add(a, v(u(b))+24))
	if R != 0 {
		goto f
	}
	goto l
L:
	if l1 == 4103 {
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aa
		return 1
	}
	if l2 < -3 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if ab == -1 {
		goto d
	}
	if l2 != -2 {
		goto m
	}
	ac = *I(p.Add(a, u(l0)))
	if ac != 32 {
		goto m
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 527191, 494, 304986)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 4, 146, h, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	ag = *I(p.Add(a, v(u(b))+24))
	j = Fn2821(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < j {
		goto N
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 527191, 499, 304986)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 143, k, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
N:
	if l2 != -1 {
		goto O
	}
	al = *I(p.Add(a, v(u(b))+36))
	if !(j < al) {
		goto d
	}
P:
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 527191, 505, 304986)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 4, 164, l, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return 0
O:
	if l2 < 0 {
		goto d
	}
	am = *I(p.Add(a, v(u(b))+36))
	if am <= l2 {
		goto d
	}
	goto P
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	return 1
J:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn1363(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = l3
	return 1
H:
	au = *I(p.Add(a, u(l3)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	o = av & 1
	goto I
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	return 1
F:
	if l1 != 4107 {
		goto i
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aM
	return 1
E:
	if l1 != 4104 {
		goto Q
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if y == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = y
	return 1
Q:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if a3 == -1 {
		goto S
	}
	a4 = *I(p.Add(a, v(u(b))+28))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if a5 == a6 {
		c = d
		goto c
	}
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 527191, 582, 304986)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 4, 152, z, z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return 0
R:
	a2 = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = a2
	return 1
S:
	*I(p.Add(a, v(u(b))+28)) = l3
	return 1
D:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn3734(m, be, 527191, 594)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l2 < 1 {
		goto T
	}
	if l3 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l2
		*I(p.Add(a, v(u(b))+44)) = l3
		return 1
	}
T:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = 0
	return 1
C:
	if l3 != 0 {
		goto U
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 527191, 610, 304986)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 6, 786690, D, D)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	return 0
U:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	return bo
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l2
	return 1
}
func Fn7646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, an, b, K, ao, ap, aq, L, N, ar, as, at, au, h, av, aw i
	var ax, O, j, P, ay, az, Q, aA, R, aB, s, aC, aD, t, aE, aF i
	var T, aG, l, aH, aI, aJ, U, aK, V, aL, aM, aN, aO, e, aP, aQ i
	var aR, aS, f, w, n, W, X, aT, Y, Z, aa, ab, x, ac, ad, ae i
	var af, aU, ag, y, z, A, aV, aW, B, aX, aY, aZ, C, a0, g, o i
	var D, a1, a2, a3, ah, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, ai, bk, aj, bl, bm, bn, bo, ak, bp, bq, br i
	var E, bs, F, bt, q, bu, al, r, am, bv, bw, bx, by, G, bz, bA i
	var bB, J, bC, bD, bE, c i
	d = 0
	an = m.G0
	b = an - 704
	m.G0 = b
	base.MemoryFill(m, b+640, i(0), i(50))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 636, 4))) = 0
	base.MemoryFill(m, b+368, i(0), i(256))
	*I(p.Add(a, v(u(b))+364)) = 0
	base.MemoryFill(m, b+304, i(0), i(50))
	*I(p.Add(a, v(u(b))+300)) = 0
	base.MemoryFill(m, b+32, i(0), i(256))
	K = 0
	*I(p.Add(a, v(u(b))+28)) = K
	if l0 == K {
		c = d
		goto b
	}
	if l1 == 0 {
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ao == 0 {
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 700, 4))) = ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(b))+696)) = aq
	L = Fn3819(m, l1, 66308)
	a = m.M
	if L == 0 {
		goto j
	}
	N = Fn3819(m, l1, 155499)
	a = m.M
	*I(p.Add(a, v(u(b))+636)) = b + 640
	ar = Fn3856(m, L, b+636, 50)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		c = d
		goto b
	}
	if N == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+364)) = b + 368
	at = Fn3856(m, N, b+364, 256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = d
		goto b
	}
j:
	h = Fn3819(m, l1, 428643)
	a = m.M
	if h == 0 {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	switch av + -1 {
	case 0:
		goto q
	default:
		c = d
	case 3:
		goto r
	}
b:
	m.G0 = b + 704
	return c
d:
	c = 1
	goto b
a:
	return 0
c:
	ai = Fn3819(m, l1, 66041)
	a = m.M
	if ai != 0 {
		goto s
	}
	bk = *I(p.Add(a, v(u(b))+700))
	F = bk
t:
	bt = *I(p.Add(a, v(u(b))+696))
	*I(p.Add(a, v(u(l0))+148)) = bt
	*I(p.Add(a, v(u(l0))+84)) = F
	q = *I(p.Add(a, v(u(b))+636))
	bu = *I(p.Add(a, v(u(l0))+20))
	if bu != 0 {
		r = q
		goto g
	}
	if q != 0 {
		r = q
		goto g
	}
	if F != 6 {
		r = q
		goto g
	}
	al = 1072115
	*I(p.Add(a, v(u(b))+636)) = al
	r = al
g:
	am = *I(p.Add(a, v(u(b))+300))
	if am == 0 {
		G = r
		goto u
	}
	bv = *I(p.Add(a, v(u(b))+28))
	bw = Fn7672(m, l0, am, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		c = d
		goto b
	}
	by = *I(p.Add(a, v(u(b))+636))
	G = by
u:
	if G == 0 {
		goto v
	}
	bz = *I(p.Add(a, v(u(b))+364))
	bA = Fn7673(m, l0, G, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto d
	}
	c = d
	goto b
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if D == -1 {
		goto c
	}
	switch o + 4 {
	case 0, 2:
		goto w
	default:
	case 3:
		goto x
	}
	if o < 0 {
		goto c
	}
	if D <= o {
		goto c
	}
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 528226, 1752, 132831)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, u(b))) = bh
	bi = *I(p.Add(a, v(u(b))+696))
	*I(p.Add(a, v(u(b))+4)) = bi
	Fn2574(m, 57, 172, 494833, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = 0
	goto b
e:
	*I(p.Add(a, v(u(b))+696)) = g
	o = g
	goto k
y:
	Fn2571(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2573(m, 528226, 1678, 132831)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 57, 165, C, C)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = C
	goto b
f:
	l = Fn3819(m, l1, 294250)
	a = m.M
	if l == 0 {
		goto c
	}
	aH = *I(p.Add(a, v(u(b))+700))
	if aH == 6 {
		goto z
	}
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 528226, 1690, 132831)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 57, 136, 59111, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = U
	goto b
l:
	switch R + -1 {
	case 0:
		s = 794472
		goto h
	default:
		goto y
	case 2:
		goto A
	case 3:
		t = 346598
		goto i
	case 4:
		goto B
	case 5:
		goto C
	}
m:
	aA = *I(p.Add(a, v(u(b))+700))
	R = aA
	goto l
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if O == 0 {
		c = d
		goto b
	}
	j = -40
D:
	P = j + 8
	if P == 0 {
		goto m
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[0]))), 0, 4)))
	az = Fn9471(m, O, ay)
	a = m.M
	if az != 0 {
		j = P
		goto D
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[1]))), 0, 4)))
	*I(p.Add(a, v(u(b))+700)) = Q
	R = Q
	goto l
q:
	aw = Fn3822(m, h, b+700)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = d
		goto b
	}
	goto m
i:
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 528226, 1680, 132831)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 57, 165, t, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = T
	goto b
h:
	aC = *I(p.Add(a, v(u(l0))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 92, 4)))
	if aD&61440 == 0 {
		goto f
	}
	t = s
	goto i
B:
	s = 794433
	goto h
A:
	s = 794397
	goto h
C:
	aB = i(*H(p.Add(a, v(u(l0))+12)))
	if aB&49200 != 0 {
		goto f
	}
	t = 128796
	goto i
z:
	V = -1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	switch aL + V {
	case 0:
		goto E
	default:
		c = d
		goto b
	case 3:
		goto F
	}
n:
	if -5 < A {
		o = A
		goto k
	}
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 528226, 1723, 132831)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 57, 112, B, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = B
	goto b
F:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aP = Fn9471(m, e, 66308)
	a = m.M
	if aP == 0 {
		g = V
		goto e
	}
	aQ = Fn9471(m, e, 39218)
	a = m.M
	if aQ != 0 {
		goto G
	}
	g = -3
	goto e
E:
	aM = Fn3822(m, l, b+696)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = d
		goto b
	}
	aO = *I(p.Add(a, v(u(b))+696))
	A = aO
	goto n
G:
	aR = Fn9471(m, e, 253162)
	a = m.M
	if aR == 0 {
		g = -2
		goto e
	}
	aS = Fn9471(m, e, 39044)
	a = m.M
	if aS == 0 {
		g = -4
		goto e
	}
	f = e
o:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = f + 1
	W = w & 255
	if W == 32 {
		f = n
		goto o
	}
	if 4294967290 < u(w+-14) {
		f = n
		goto o
	}
	switch W + -43 {
	case 0:
		X = 1
		goto p
	default:
	case 2:
		goto H
	}
	Y = w
	Z = f + 0
	aa = 1
I:
	ab = Y + -48
	if 9 < u(ab) {
		y = 0
		goto J
	}
	x = Z + 1
	ac = ab
	ad = 0
K:
	ae = 10
	af = ad*ae - ac
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ag = aU + -48
	if u(ag) < u(ae) {
		x = x + 1
		ac = ag
		ad = af
		goto K
	}
	y = af
J:
	if aa != 0 {
		goto L
	}
	z = y
M:
	*I(p.Add(a, v(u(b))+696)) = z
	A = z
	goto n
p:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	Y = aT
	Z = n
	aa = X
	goto I
H:
	X = 0
	goto p
L:
	z = 0 - y
	goto M
x:
	a5 = *I(p.Add(a, v(u(l0))+20))
	a6 = Fn2821(m, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if D <= a6 {
		goto c
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 528226, 1741, 132831)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+152))
	bb = *I(p.Add(a, v(u(l0))+20))
	bc = Fn2821(m, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = bc
	*I(p.Add(a, v(u(b))+16)) = ba
	Fn2574(m, 57, 172, 1442213, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = d
	goto b
w:
	a1 = i(*H(p.Add(a, v(u(l0))+12)))
	if a1&32800 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 528226, 1734, 132831)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = 0
	Fn2574(m, 57, 112, 330626, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = ah
	goto b
s:
	aj = Fn3819(m, l1, 155429)
	a = m.M
	*I(p.Add(a, v(u(b))+300)) = b + 304
	bl = Fn3856(m, ai, b+300, 50)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		c = d
		goto b
	}
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, v(u(b))+28)) = b + 32
	bn = Fn3856(m, aj, b+28, 256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		c = d
		goto b
	}
N:
	ak = 6
	bp = *I(p.Add(a, v(u(b))+700))
	if bp == ak {
		F = ak
		goto t
	}
	Fn2571(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2573(m, 528226, 1780, 132831)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 57, 167, E, E)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c = E
	goto b
v:
	J = 0
	bC = *I(p.Add(a, v(u(l0))+28))
	bD = Fn7674(m, l0, J, J, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		c = J
		goto b
	}
	goto d
	goto d
}
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aT, c, aU, ai, n, t, aV, aW, aX, aY, aZ, a0, O, e, f, o i
	var aj, a1, a2, a3, a4, a5, a6, P, a7, ak, Q, d, R, al, a8, a9 i
	var ba, bb, bc, bd, T, be, U, D, bf, bg, V, q, bh, bi, W, bj i
	var bk, am, bl, bm, an, w, bn, E, bo, X, bp, bq, br, bs, ao, bt i
	var bu, bv, Y, g, ap, bw, bx, by, bz, bA, bB, x, r, y, bC, aq i
	var ar, Z, bD, bE, as, bF, at, au, aa, bG, F, av, aw, z, A, ax i
	var bH, ay, bI, az, aA, bJ, bK, h, aB, ab, aC, bL, bM, bN, bO, bP i
	var l, ac, bQ, aD, aE, ad, bR, bS, bT, bU, ae, bV, G, aF, C, H i
	var K, bW, bX, aG, aH, bY, s, bZ, b0, L, b1, aI, af, N, aJ, b2 i
	var aK, aL, aM, aN, b3, aO, b4, b5, b6, b7, b8, b9, ag, ca, aP, ah i
	var aQ, aR, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aS i
	var co, cp, cq, cr, cs, ct, cu i
	var cv j
	_, _, _, _, _, _ = aX, bh, bn, bp, bO, b0
	aT = m.G0
	c = aT - 320
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ai = aU & 74
	switch ai {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if ai == 64 {
		n = 8
		goto d
	}
s:
	n = 10
d:
	t = Fn8236(m, l0, l3, c+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	Fn8237(m, c+196, l3, c+316)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	aX = Fn7960(m, c+184, 10, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+184))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if a0 < 0 {
		goto u
	}
	O = c + 184
v:
	*I(p.Add(a, v(u(c))+180)) = O
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	e = l1
	f = l2
	o = O
f:
	if e != 0 {
		goto w
	}
	Q = 1
	d = 0
x:
	if f != 0 {
		goto y
	}
	R = 0
	if Q == R {
		D = R
		goto g
	}
	l = R
	ac = o
h:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aD < 0 {
		goto z
	}
	aE = aD
A:
	if aE == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(c))+12))
	if 159 < ad-(c+16) {
		goto i
	}
	bR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bR
	*I(p.Add(a, v(u(c))+12)) = ad + 4
i:
	bS = *I(p.Add(a, v(u(c))+180))
	bT = Fn8203(m, ac, bS, l4, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bT
	ae = *I(p.Add(a, v(u(c))+12))
	if ae-(c+16) < 5 {
		goto c
	}
	bV = *I(p.Add(a, v(u(c))+200))
	G = i(*S(p.Add(a, v(u(c))+207)))
	if G < 0 {
		goto B
	}
	aF = G
C:
	if aF == 0 {
		goto c
	}
	C = ae + -4
	if c+16 == ae {
		s = G
		goto j
	}
	if u(C) <= u(c+16) {
		s = G
		goto j
	}
	H = C
	K = c + 16
D:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(K))) = bX
	*I(p.Add(a, u(H))) = bW
	aG = K + 4
	aH = H + -4
	if u(aG) < u(aH) {
		H = aH
		K = aG
		goto D
	}
	bY = i(*B(p.Add(a, v(u(c))+207)))
	s = bY
j:
	bZ = *I(p.Add(a, v(u(c))+196))
	b0 = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto E
	}
	L = c + 196
F:
	if u(C) <= u(c+16) {
		aM = L
		goto G
	}
	b1 = *I(p.Add(a, v(u(c))+200))
	if base.I32_extend8_s(s) < 0 {
		goto H
	}
	aI = s & 255
I:
	af = c + 16
	N = L
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if 125 < u((aJ+-1)&255) {
		goto K
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b2 != aJ {
		goto L
	}
K:
	aK = N + base.B2i32(1 < L+aI-N)
	aL = af + 4
	if u(aL) < u(C) {
		af = aL
		N = aK
		goto J
	}
	aM = aK
G:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if 125 < u((aN+-1)&255) {
		goto c
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(b3+-1) < u(aN) {
		goto c
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto M
	}
	ah = 1
	aQ = 0
N:
	if l != 0 {
		goto O
	}
	if ah != 0 {
		goto k
	}
l:
	cp = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < cp {
		goto P
	}
	cq = *I(p.Add(a, v(u(c))+184))
	cr = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
P:
	cs = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < cs {
		goto Q
	}
	ct = *I(p.Add(a, v(u(c))+196))
	cu = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
Q:
	m.G0 = c + 320
	return aQ
r:
	n = 0
	goto d
t:
	n = 16
	goto d
e:
	return 0
k:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = co | 2
	goto l
m:
	if ah^base.B2i32(aS == -1) != 0 {
		goto l
	}
	goto k
R:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = cn
	goto m
a:
	cg = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < ch {
		goto S
	}
	ci = *I(p.Add(a, v(u(c))+184))
	cj = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
S:
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < ck {
		goto T
	}
	cl = *I(p.Add(a, v(u(c))+196))
	cm = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto e
u:
	O = aZ
	goto v
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aj != a1 {
		goto U
	}
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = a4
V:
	a7 = base.B2i32(P == -1)
	if P == -1 {
		goto W
	}
	ak = e
X:
	Q = a7
	d = ak
	goto x
U:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	P = a6
	goto V
W:
	ak = 0
	goto X
g:
	bf = *I(p.Add(a, v(u(c))+180))
	bg = *I(p.Add(a, v(u(c))+188))
	V = i(*S(p.Add(a, v(u(c))+195)))
	if V < 0 {
		goto Y
	}
	q = V
Z:
	if bf != o+q {
		g = o
		goto aa
	}
	if q < 1 {
		goto ab
	}
	bh = Fn7960(m, c+184, q, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
ac:
	bm = *I(p.Add(a, v(u(c))+192))
	an = bm&2147483647 + -1
	w = i(*S(p.Add(a, v(u(c))+195)))
	bn = base.B2i32(w < 0)
	if w < 0 {
		goto ad
	}
	E = 10
ae:
	bo = *I(p.Add(a, v(u(c))+188))
	if w < 0 {
		goto af
	}
	X = w
ag:
	if u(E) <= u(X) {
		goto ah
	}
	bp = Fn7960(m, c+184, E-X, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
ai:
	bu = *I(p.Add(a, v(u(c))+184))
	bv = i(*S(p.Add(a, v(u(c))+195)))
	if bv < 0 {
		goto aj
	}
	Y = c + 184
ak:
	*I(p.Add(a, v(u(c))+180)) = Y + q
	g = Y
aa:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ap != bw {
		goto al
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 36, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = bz
am:
	r = c + 180
	y = c + 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	aq = c + 196
	ar = c + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Z != g {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 96, 4)))
	if x != bD {
		goto an
	}
	as = 43
ao:
	*I(p.Add(a, u(r))) = Z + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(as)
ap:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aB
	ab = aB
o:
	if ab != 0 {
		l = D
		ac = g
		goto h
	}
	aC = *I(p.Add(a, v(u(d))+12))
	bL = *I(p.Add(a, v(u(d))+16))
	if aC != bL {
		goto aq
	}
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = d
	f = D
	o = g
	goto f
y:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if al != a8 {
		goto ar
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	T = bb
as:
	be = base.B2i32(T == -1)
	if T == -1 {
		goto at
	}
	U = f
au:
	if Q == be {
		l = U
		ac = o
		goto h
	}
	D = U
	goto g
ar:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	T = bd
	goto as
at:
	U = 0
	goto au
Y:
	q = bg
	goto Z
ab:
	W = q << 1
	if -1 < V {
		goto av
	}
	*I(p.Add(a, v(u(c))+188)) = W
	bj = *I(p.Add(a, v(u(c))+184))
	am = bj
aw:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+W)), 0, 1))) = b(bl)
	goto ac
av:
	bk = W & 126
	*B(p.Add(a, v(u(c))+195)) = b(bk)
	am = c + 184
	goto aw
ah:
	if -1 < w {
		goto ax
	}
	*I(p.Add(a, v(u(c))+188)) = an
	br = *I(p.Add(a, v(u(c))+184))
	ao = br
ay:
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+E)), 0, 1))) = b(bt)
	goto ai
ad:
	E = an
	goto ae
af:
	X = bo
	goto ag
ax:
	bs = 10
	*B(p.Add(a, v(u(c))+195)) = b(bs)
	ao = c + 184
	goto ay
aj:
	Y = bu
	goto ak
al:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	x = bB
	goto am
n:
	if x != bC {
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 11, 1))))
	if at < 0 {
		goto az
	}
	au = at
aA:
	if au == 0 {
		goto p
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if 159 < aa-(c+16) {
		h = 0
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bG
	*I(p.Add(a, u(ar))) = aa + 4
	goto ap
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if x != bE {
		goto n
	}
	as = 45
	goto ao
b:
	ab = h
	goto o
p:
	F = -1
	av = Fn9494(m, t, x, 26)
	a = m.M
	if av != 0 {
		goto aB
	}
	aw = t + 104
aC:
	z = (aw - t) >> 2
	if 23 < z {
		h = F
		goto b
	}
	switch n + -8 {
	case 0, 2:
		goto aD
	default:
	case 8:
		goto aE
	}
q:
	az = *I(p.Add(a, u(r)))
	aA = 1
	*I(p.Add(a, u(r))) = az + aA
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bK + aA
	h = 0
	goto b
az:
	au = bF
	goto aA
aB:
	aw = av
	goto aC
aD:
	if n <= z {
		h = F
		goto b
	}
	goto q
aE:
	if z < 22 {
		goto q
	}
	A = *I(p.Add(a, u(r)))
	if A == g {
		h = F
		goto b
	}
	if 2 < A-g {
		h = F
		goto b
	}
	ax = -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+ax)), 0, 1))))
	if bH != 48 {
		h = ax
		goto b
	}
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ay
	*I(p.Add(a, u(r))) = A + 1
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bI)
	ab = ay
	goto o
aq:
	*I(p.Add(a, v(u(d))+12)) = aC + 4
	e = d
	f = D
	o = g
	goto f
z:
	aE = bQ
	goto A
B:
	aF = bV
	goto C
E:
	L = bZ
	goto F
H:
	aI = b1
	goto I
M:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aO != b4 {
		goto aF
	}
	b5 = *I(p.Add(a, u(d)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 36, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ag = b7
aG:
	ca = base.B2i32(ag == -1)
	if ag == -1 {
		goto aH
	}
	aP = d
aI:
	ah = ca
	aQ = aP
	goto N
aF:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ag = b9
	goto aG
aH:
	aP = 0
	goto aI
O:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if aR != cb {
		goto R
	}
	cc = *I(p.Add(a, u(l)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 36, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, l)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = ce
	goto m
}
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aT, c, aU, ai, n, t, aV, aW, aX, aY, aZ, a0, O, e, f, o i
	var aj, a1, a2, a3, a4, a5, a6, P, a7, ak, Q, d, R, al, a8, a9 i
	var ba, bb, bc, bd, T, be, U, D, bf, bg, V, q, bh, bi, W, bj i
	var bk, am, bl, bm, an, w, bn, E, bo, X, bp, bq, br, bs, ao, bt i
	var bu, bv, Y, g, ap, bw, bx, by, bz, bA, bB, x, r, y, bC, aq i
	var ar, Z, bD, bE, as, bF, at, au, aa, bG, F, av, aw, z, A, ax i
	var bH, ay, bI, az, aA, bJ, bK, h, aB, ab, aC, bL, bM, bN, bO, bP i
	var l, ac, bQ, aD, aE, ad, bR, bS, bT, ae, bU, G, aF, C, H, K i
	var bV, bW, aG, aH, bX, s, bY, bZ, L, b0, aI, af, N, aJ, b1, aK i
	var aL, aM, aN, b2, aO, b3, b4, b5, b6, b7, b8, ag, b9, aP, ah, aQ i
	var aR, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, aS, cn i
	var co, cp, cq, cr, cs, ct i
	var cu, cv j
	_, _, _, _, _, _ = aX, bh, bn, bp, bO, bZ
	aT = m.G0
	c = aT - 320
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ai = aU & 74
	switch ai {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if ai == 64 {
		n = 8
		goto d
	}
s:
	n = 10
d:
	t = Fn8236(m, l0, l3, c+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	Fn8237(m, c+196, l3, c+316)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	aX = Fn7960(m, c+184, 10, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+184))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if a0 < 0 {
		goto u
	}
	O = c + 184
v:
	*I(p.Add(a, v(u(c))+180)) = O
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	e = l1
	f = l2
	o = O
f:
	if e != 0 {
		goto w
	}
	Q = 1
	d = 0
x:
	if f != 0 {
		goto y
	}
	R = 0
	if Q == R {
		D = R
		goto g
	}
	l = R
	ac = o
h:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aD < 0 {
		goto z
	}
	aE = aD
A:
	if aE == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(c))+12))
	if 159 < ad-(c+16) {
		goto i
	}
	bR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bR
	*I(p.Add(a, v(u(c))+12)) = ad + 4
i:
	bS = *I(p.Add(a, v(u(c))+180))
	cu = Fn8206(m, ac, bS, l4, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = cu
	ae = *I(p.Add(a, v(u(c))+12))
	if ae-(c+16) < 5 {
		goto c
	}
	bU = *I(p.Add(a, v(u(c))+200))
	G = i(*S(p.Add(a, v(u(c))+207)))
	if G < 0 {
		goto B
	}
	aF = G
C:
	if aF == 0 {
		goto c
	}
	C = ae + -4
	if c+16 == ae {
		s = G
		goto j
	}
	if u(C) <= u(c+16) {
		s = G
		goto j
	}
	H = C
	K = c + 16
D:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(K))) = bW
	*I(p.Add(a, u(H))) = bV
	aG = K + 4
	aH = H + -4
	if u(aG) < u(aH) {
		H = aH
		K = aG
		goto D
	}
	bX = i(*B(p.Add(a, v(u(c))+207)))
	s = bX
j:
	bY = *I(p.Add(a, v(u(c))+196))
	bZ = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto E
	}
	L = c + 196
F:
	if u(C) <= u(c+16) {
		aM = L
		goto G
	}
	b0 = *I(p.Add(a, v(u(c))+200))
	if base.I32_extend8_s(s) < 0 {
		goto H
	}
	aI = s & 255
I:
	af = c + 16
	N = L
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if 125 < u((aJ+-1)&255) {
		goto K
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b1 != aJ {
		goto L
	}
K:
	aK = N + base.B2i32(1 < L+aI-N)
	aL = af + 4
	if u(aL) < u(C) {
		af = aL
		N = aK
		goto J
	}
	aM = aK
G:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if 125 < u((aN+-1)&255) {
		goto c
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(b2+-1) < u(aN) {
		goto c
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto M
	}
	ah = 1
	aQ = 0
N:
	if l != 0 {
		goto O
	}
	if ah != 0 {
		goto k
	}
l:
	co = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < co {
		goto P
	}
	cp = *I(p.Add(a, v(u(c))+184))
	cq = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
P:
	cr = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < cr {
		goto Q
	}
	cs = *I(p.Add(a, v(u(c))+196))
	ct = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
Q:
	m.G0 = c + 320
	return aQ
r:
	n = 0
	goto d
t:
	n = 16
	goto d
e:
	return 0
k:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cn | 2
	goto l
m:
	if ah^base.B2i32(aS == -1) != 0 {
		goto l
	}
	goto k
R:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = cm
	goto m
a:
	cf = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < cg {
		goto S
	}
	ch = *I(p.Add(a, v(u(c))+184))
	ci = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
S:
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < cj {
		goto T
	}
	ck = *I(p.Add(a, v(u(c))+196))
	cl = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto e
u:
	O = aZ
	goto v
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aj != a1 {
		goto U
	}
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = a4
V:
	a7 = base.B2i32(P == -1)
	if P == -1 {
		goto W
	}
	ak = e
X:
	Q = a7
	d = ak
	goto x
U:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	P = a6
	goto V
W:
	ak = 0
	goto X
g:
	bf = *I(p.Add(a, v(u(c))+180))
	bg = *I(p.Add(a, v(u(c))+188))
	V = i(*S(p.Add(a, v(u(c))+195)))
	if V < 0 {
		goto Y
	}
	q = V
Z:
	if bf != o+q {
		g = o
		goto aa
	}
	if q < 1 {
		goto ab
	}
	bh = Fn7960(m, c+184, q, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
ac:
	bm = *I(p.Add(a, v(u(c))+192))
	an = bm&2147483647 + -1
	w = i(*S(p.Add(a, v(u(c))+195)))
	bn = base.B2i32(w < 0)
	if w < 0 {
		goto ad
	}
	E = 10
ae:
	bo = *I(p.Add(a, v(u(c))+188))
	if w < 0 {
		goto af
	}
	X = w
ag:
	if u(E) <= u(X) {
		goto ah
	}
	bp = Fn7960(m, c+184, E-X, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
ai:
	bu = *I(p.Add(a, v(u(c))+184))
	bv = i(*S(p.Add(a, v(u(c))+195)))
	if bv < 0 {
		goto aj
	}
	Y = c + 184
ak:
	*I(p.Add(a, v(u(c))+180)) = Y + q
	g = Y
aa:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ap != bw {
		goto al
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 36, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = bz
am:
	r = c + 180
	y = c + 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	aq = c + 196
	ar = c + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Z != g {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 96, 4)))
	if x != bD {
		goto an
	}
	as = 43
ao:
	*I(p.Add(a, u(r))) = Z + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(as)
ap:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aB
	ab = aB
o:
	if ab != 0 {
		l = D
		ac = g
		goto h
	}
	aC = *I(p.Add(a, v(u(d))+12))
	bL = *I(p.Add(a, v(u(d))+16))
	if aC != bL {
		goto aq
	}
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = d
	f = D
	o = g
	goto f
y:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if al != a8 {
		goto ar
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	T = bb
as:
	be = base.B2i32(T == -1)
	if T == -1 {
		goto at
	}
	U = f
au:
	if Q == be {
		l = U
		ac = o
		goto h
	}
	D = U
	goto g
ar:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	T = bd
	goto as
at:
	U = 0
	goto au
Y:
	q = bg
	goto Z
ab:
	W = q << 1
	if -1 < V {
		goto av
	}
	*I(p.Add(a, v(u(c))+188)) = W
	bj = *I(p.Add(a, v(u(c))+184))
	am = bj
aw:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+W)), 0, 1))) = b(bl)
	goto ac
av:
	bk = W & 126
	*B(p.Add(a, v(u(c))+195)) = b(bk)
	am = c + 184
	goto aw
ah:
	if -1 < w {
		goto ax
	}
	*I(p.Add(a, v(u(c))+188)) = an
	br = *I(p.Add(a, v(u(c))+184))
	ao = br
ay:
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+E)), 0, 1))) = b(bt)
	goto ai
ad:
	E = an
	goto ae
af:
	X = bo
	goto ag
ax:
	bs = 10
	*B(p.Add(a, v(u(c))+195)) = b(bs)
	ao = c + 184
	goto ay
aj:
	Y = bu
	goto ak
al:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	x = bB
	goto am
n:
	if x != bC {
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 11, 1))))
	if at < 0 {
		goto az
	}
	au = at
aA:
	if au == 0 {
		goto p
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if 159 < aa-(c+16) {
		h = 0
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bG
	*I(p.Add(a, u(ar))) = aa + 4
	goto ap
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if x != bE {
		goto n
	}
	as = 45
	goto ao
b:
	ab = h
	goto o
p:
	F = -1
	av = Fn9494(m, t, x, 26)
	a = m.M
	if av != 0 {
		goto aB
	}
	aw = t + 104
aC:
	z = (aw - t) >> 2
	if 23 < z {
		h = F
		goto b
	}
	switch n + -8 {
	case 0, 2:
		goto aD
	default:
	case 8:
		goto aE
	}
q:
	az = *I(p.Add(a, u(r)))
	aA = 1
	*I(p.Add(a, u(r))) = az + aA
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bK + aA
	h = 0
	goto b
az:
	au = bF
	goto aA
aB:
	aw = av
	goto aC
aD:
	if n <= z {
		h = F
		goto b
	}
	goto q
aE:
	if z < 22 {
		goto q
	}
	A = *I(p.Add(a, u(r)))
	if A == g {
		h = F
		goto b
	}
	if 2 < A-g {
		h = F
		goto b
	}
	ax = -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+ax)), 0, 1))))
	if bH != 48 {
		h = ax
		goto b
	}
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ay
	*I(p.Add(a, u(r))) = A + 1
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bI)
	ab = ay
	goto o
aq:
	*I(p.Add(a, v(u(d))+12)) = aC + 4
	e = d
	f = D
	o = g
	goto f
z:
	aE = bQ
	goto A
B:
	aF = bU
	goto C
E:
	L = bY
	goto F
H:
	aI = b0
	goto I
M:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aO != b3 {
		goto aF
	}
	b4 = *I(p.Add(a, u(d)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 36, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ag = b6
aG:
	b9 = base.B2i32(ag == -1)
	if ag == -1 {
		goto aH
	}
	aP = d
aI:
	ah = b9
	aQ = aP
	goto N
aF:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ag = b8
	goto aG
aH:
	aP = 0
	goto aI
O:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if aR != ca {
		goto R
	}
	cb = *I(p.Add(a, u(l)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 36, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, l)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aS = cd
	goto m
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aV, c, aW, ak, o, w, aX, aY, aZ, a0, a1, a2, Q, e, f, q i
	var al, a3, a4, a5, a6, a7, a8, R, a9, am, T, d, U, an, ba, bb i
	var bc, bd, be, bf, V, bg, W, E, bh, bi, X, r, bj, bk, Y, bl i
	var bm, ao, bn, bo, ap, x, bp, F, bq, Z, br, bs, bt, bu, aq, bv i
	var bw, bx, aa, g, ar, by, bz, bA, bB, bC, bD, y, s, z, bE, as i
	var at, ab, bF, bG, au, bH, av, aw, ac, bI, G, ax, ay, A, C, az i
	var bJ, aA, bK, aB, aC, bL, bM, l, aD, ad, aE, bN, bO, bP, bQ, bR i
	var n, ae, bS, aF, aG, af, bT, bU, bV, bW, ag, bX, K, aH, D, L i
	var N, bY, bZ, aI, aJ, b0, t, b1, b2, O, b3, aK, ah, P, aL, b4 i
	var aM, aN, aO, aP, b5, aQ, b6, b7, b8, b9, ca, cb, ai, cc, aR, aj i
	var aS, aT, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, aU i
	var cq, cr, cs, ct, cu, cv, cw i
	var cx j
	_, _, _, _, _, _ = aZ, bj, bp, br, bQ, b2
	aV = m.G0
	c = aV - 320
	m.G0 = c
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ak = aW & 74
	switch ak {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if ak == 64 {
		o = 8
		goto d
	}
s:
	o = 10
d:
	w = Fn8236(m, l0, l3, c+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	Fn8237(m, c+196, l3, c+316)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	aZ = Fn7960(m, c+184, 10, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+184))
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if a2 < 0 {
		goto u
	}
	Q = c + 184
v:
	*I(p.Add(a, v(u(c))+180)) = Q
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	e = l1
	f = l2
	q = Q
f:
	if e != 0 {
		goto w
	}
	T = 1
	d = 0
x:
	if f != 0 {
		goto y
	}
	U = 0
	if T == U {
		E = U
		goto g
	}
	n = U
	ae = q
h:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aF < 0 {
		goto z
	}
	aG = aF
A:
	if aG == 0 {
		goto i
	}
	af = *I(p.Add(a, v(u(c))+12))
	if 159 < af-(c+16) {
		goto i
	}
	bT = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = bT
	*I(p.Add(a, v(u(c))+12)) = af + 4
i:
	bU = *I(p.Add(a, v(u(c))+180))
	bV = Fn8209(m, ae, bU, l4, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 2))) = h(bV)
	ag = *I(p.Add(a, v(u(c))+12))
	if ag-(c+16) < 5 {
		goto c
	}
	bX = *I(p.Add(a, v(u(c))+200))
	K = i(*S(p.Add(a, v(u(c))+207)))
	if K < 0 {
		goto B
	}
	aH = K
C:
	if aH == 0 {
		goto c
	}
	D = ag + -4
	if c+16 == ag {
		t = K
		goto j
	}
	if u(D) <= u(c+16) {
		t = K
		goto j
	}
	L = D
	N = c + 16
D:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(N))) = bZ
	*I(p.Add(a, u(L))) = bY
	aI = N + 4
	aJ = L + -4
	if u(aI) < u(aJ) {
		L = aJ
		N = aI
		goto D
	}
	b0 = i(*B(p.Add(a, v(u(c))+207)))
	t = b0
j:
	b1 = *I(p.Add(a, v(u(c))+196))
	b2 = base.B2i32(base.I32_extend8_s(t) < 0)
	if base.I32_extend8_s(t) < 0 {
		goto E
	}
	O = c + 196
F:
	if u(D) <= u(c+16) {
		aO = O
		goto G
	}
	b3 = *I(p.Add(a, v(u(c))+200))
	if base.I32_extend8_s(t) < 0 {
		goto H
	}
	aK = t & 255
I:
	ah = c + 16
	P = O
J:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if 125 < u((aL+-1)&255) {
		goto K
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if b4 != aL {
		goto L
	}
K:
	aM = P + base.B2i32(1 < O+aK-P)
	aN = ah + 4
	if u(aN) < u(D) {
		ah = aN
		P = aM
		goto J
	}
	aO = aM
G:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if 125 < u((aP+-1)&255) {
		goto c
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if u(b5+-1) < u(aP) {
		goto c
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto M
	}
	aj = 1
	aS = 0
N:
	if n != 0 {
		goto O
	}
	if aj != 0 {
		goto k
	}
l:
	cr = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < cr {
		goto P
	}
	cs = *I(p.Add(a, v(u(c))+184))
	ct = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
P:
	cu = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < cu {
		goto Q
	}
	cv = *I(p.Add(a, v(u(c))+196))
	cw = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
Q:
	m.G0 = c + 320
	return aS
r:
	o = 0
	goto d
t:
	o = 16
	goto d
e:
	return 0
k:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cq | 2
	goto l
m:
	if aj^base.B2i32(aU == -1) != 0 {
		goto l
	}
	goto k
R:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = cp
	goto m
a:
	ci = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < cj {
		goto S
	}
	ck = *I(p.Add(a, v(u(c))+184))
	cl = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
S:
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < cm {
		goto T
	}
	cn = *I(p.Add(a, v(u(c))+196))
	co = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cn, co&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto e
u:
	Q = a1
	goto v
w:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if al != a3 {
		goto U
	}
	a4 = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 36, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	R = a6
V:
	a9 = base.B2i32(R == -1)
	if R == -1 {
		goto W
	}
	am = e
X:
	T = a9
	d = am
	goto x
U:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	R = a8
	goto V
W:
	am = 0
	goto X
g:
	bh = *I(p.Add(a, v(u(c))+180))
	bi = *I(p.Add(a, v(u(c))+188))
	X = i(*S(p.Add(a, v(u(c))+195)))
	if X < 0 {
		goto Y
	}
	r = X
Z:
	if bh != q+r {
		g = q
		goto aa
	}
	if r < 1 {
		goto ab
	}
	bj = Fn7960(m, c+184, r, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
ac:
	bo = *I(p.Add(a, v(u(c))+192))
	ap = bo&2147483647 + -1
	x = i(*S(p.Add(a, v(u(c))+195)))
	bp = base.B2i32(x < 0)
	if x < 0 {
		goto ad
	}
	F = 10
ae:
	bq = *I(p.Add(a, v(u(c))+188))
	if x < 0 {
		goto af
	}
	Z = x
ag:
	if u(F) <= u(Z) {
		goto ah
	}
	br = Fn7960(m, c+184, F-Z, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
ai:
	bw = *I(p.Add(a, v(u(c))+184))
	bx = i(*S(p.Add(a, v(u(c))+195)))
	if bx < 0 {
		goto aj
	}
	aa = c + 184
ak:
	*I(p.Add(a, v(u(c))+180)) = aa + r
	g = aa
aa:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ar != by {
		goto al
	}
	bz = *I(p.Add(a, u(d)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 36, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	y = bB
am:
	s = c + 180
	z = c + 8
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	as = c + 196
	at = c + 12
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ab != g {
		goto n
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 96, 4)))
	if y != bF {
		goto an
	}
	au = 43
ao:
	*I(p.Add(a, u(s))) = ab + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(au)
ap:
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aD
	ad = aD
o:
	if ad != 0 {
		n = E
		ae = g
		goto h
	}
	aE = *I(p.Add(a, v(u(d))+12))
	bN = *I(p.Add(a, v(u(d))+16))
	if aE != bN {
		goto aq
	}
	bO = *I(p.Add(a, u(d)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 40, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	e = d
	f = E
	q = g
	goto f
y:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if an != ba {
		goto ar
	}
	bb = *I(p.Add(a, u(f)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 36, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	V = bd
as:
	bg = base.B2i32(V == -1)
	if V == -1 {
		goto at
	}
	W = f
au:
	if T == bg {
		n = W
		ae = q
		goto h
	}
	E = W
	goto g
ar:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	V = bf
	goto as
at:
	W = 0
	goto au
Y:
	r = bi
	goto Z
ab:
	Y = r << 1
	if -1 < X {
		goto av
	}
	*I(p.Add(a, v(u(c))+188)) = Y
	bl = *I(p.Add(a, v(u(c))+184))
	ao = bl
aw:
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+Y)), 0, 1))) = b(bn)
	goto ac
av:
	bm = Y & 126
	*B(p.Add(a, v(u(c))+195)) = b(bm)
	ao = c + 184
	goto aw
ah:
	if -1 < x {
		goto ax
	}
	*I(p.Add(a, v(u(c))+188)) = ap
	bt = *I(p.Add(a, v(u(c))+184))
	aq = bt
ay:
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+F)), 0, 1))) = b(bv)
	goto ai
ad:
	F = ap
	goto ae
af:
	Z = bq
	goto ag
ax:
	bu = 10
	*B(p.Add(a, v(u(c))+195)) = b(bu)
	aq = c + 184
	goto ay
aj:
	aa = bw
	goto ak
al:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	y = bD
	goto am
n:
	if y != bE {
		goto p
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 11, 1))))
	if av < 0 {
		goto az
	}
	aw = av
aA:
	if aw == 0 {
		goto p
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if 159 < ac-(c+16) {
		l = 0
		goto b
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = bI
	*I(p.Add(a, u(at))) = ac + 4
	goto ap
an:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	if y != bG {
		goto n
	}
	au = 45
	goto ao
b:
	ad = l
	goto o
p:
	G = -1
	ax = Fn9494(m, w, y, 26)
	a = m.M
	if ax != 0 {
		goto aB
	}
	ay = w + 104
aC:
	A = (ay - w) >> 2
	if 23 < A {
		l = G
		goto b
	}
	switch o + -8 {
	case 0, 2:
		goto aD
	default:
	case 8:
		goto aE
	}
q:
	aB = *I(p.Add(a, u(s)))
	aC = 1
	*I(p.Add(a, u(s))) = aB + aC
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(bL)
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = bM + aC
	l = 0
	goto b
az:
	aw = bH
	goto aA
aB:
	ay = ax
	goto aC
aD:
	if o <= A {
		l = G
		goto b
	}
	goto q
aE:
	if A < 22 {
		goto q
	}
	C = *I(p.Add(a, u(s)))
	if C == g {
		l = G
		goto b
	}
	if 2 < C-g {
		l = G
		goto b
	}
	az = -1
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+az)), 0, 1))))
	if bJ != 48 {
		l = az
		goto b
	}
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aA
	*I(p.Add(a, u(s))) = C + 1
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(bK)
	ad = aA
	goto o
aq:
	*I(p.Add(a, v(u(d))+12)) = aE + 4
	e = d
	f = E
	q = g
	goto f
z:
	aG = bS
	goto A
B:
	aH = bX
	goto C
E:
	O = b1
	goto F
H:
	aK = b3
	goto I
M:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aQ != b6 {
		goto aF
	}
	b7 = *I(p.Add(a, u(d)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 36, 4)))
	b9 = m.T0[b8].(func(*base.Module, i) i)(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ai = b9
aG:
	cc = base.B2i32(ai == -1)
	if ai == -1 {
		goto aH
	}
	aR = d
aI:
	aj = cc
	aS = aR
	goto N
aF:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	ai = cb
	goto aG
aH:
	aR = 0
	goto aI
O:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if aT != cd {
		goto R
	}
	ce = *I(p.Add(a, u(n)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 36, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, n)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aU = cg
	goto m
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aT, c, aU, ai, n, t, aV, aW, aX, aY, aZ, a0, O, e, f, o i
	var aj, a1, a2, a3, a4, a5, a6, P, a7, ak, Q, d, R, al, a8, a9 i
	var ba, bb, bc, bd, T, be, U, D, bf, bg, V, q, bh, bi, W, bj i
	var bk, am, bl, bm, an, w, bn, E, bo, X, bp, bq, br, bs, ao, bt i
	var bu, bv, Y, g, ap, bw, bx, by, bz, bA, bB, x, r, y, bC, aq i
	var ar, Z, bD, bE, as, bF, at, au, aa, bG, F, av, aw, z, A, ax i
	var bH, ay, bI, az, aA, bJ, bK, h, aB, ab, aC, bL, bM, bN, bO, bP i
	var l, ac, bQ, aD, aE, ad, bR, bS, bT, bU, ae, bV, G, aF, C, H i
	var K, bW, bX, aG, aH, bY, s, bZ, b0, L, b1, aI, af, N, aJ, b2 i
	var aK, aL, aM, aN, b3, aO, b4, b5, b6, b7, b8, b9, ag, ca, aP, ah i
	var aQ, aR, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aS i
	var co, cp, cq, cr, cs, ct, cu i
	var cv j
	_, _, _, _, _, _ = aX, bh, bn, bp, bO, b0
	aT = m.G0
	c = aT - 320
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ai = aU & 74
	switch ai {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if ai == 64 {
		n = 8
		goto d
	}
s:
	n = 10
d:
	t = Fn8236(m, l0, l3, c+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	Fn8237(m, c+196, l3, c+316)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	aX = Fn7960(m, c+184, 10, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+184))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if a0 < 0 {
		goto u
	}
	O = c + 184
v:
	*I(p.Add(a, v(u(c))+180)) = O
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	e = l1
	f = l2
	o = O
f:
	if e != 0 {
		goto w
	}
	Q = 1
	d = 0
x:
	if f != 0 {
		goto y
	}
	R = 0
	if Q == R {
		D = R
		goto g
	}
	l = R
	ac = o
h:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aD < 0 {
		goto z
	}
	aE = aD
A:
	if aE == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(c))+12))
	if 159 < ad-(c+16) {
		goto i
	}
	bR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bR
	*I(p.Add(a, v(u(c))+12)) = ad + 4
i:
	bS = *I(p.Add(a, v(u(c))+180))
	bT = Fn8212(m, ac, bS, l4, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bT
	ae = *I(p.Add(a, v(u(c))+12))
	if ae-(c+16) < 5 {
		goto c
	}
	bV = *I(p.Add(a, v(u(c))+200))
	G = i(*S(p.Add(a, v(u(c))+207)))
	if G < 0 {
		goto B
	}
	aF = G
C:
	if aF == 0 {
		goto c
	}
	C = ae + -4
	if c+16 == ae {
		s = G
		goto j
	}
	if u(C) <= u(c+16) {
		s = G
		goto j
	}
	H = C
	K = c + 16
D:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(K))) = bX
	*I(p.Add(a, u(H))) = bW
	aG = K + 4
	aH = H + -4
	if u(aG) < u(aH) {
		H = aH
		K = aG
		goto D
	}
	bY = i(*B(p.Add(a, v(u(c))+207)))
	s = bY
j:
	bZ = *I(p.Add(a, v(u(c))+196))
	b0 = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto E
	}
	L = c + 196
F:
	if u(C) <= u(c+16) {
		aM = L
		goto G
	}
	b1 = *I(p.Add(a, v(u(c))+200))
	if base.I32_extend8_s(s) < 0 {
		goto H
	}
	aI = s & 255
I:
	af = c + 16
	N = L
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if 125 < u((aJ+-1)&255) {
		goto K
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b2 != aJ {
		goto L
	}
K:
	aK = N + base.B2i32(1 < L+aI-N)
	aL = af + 4
	if u(aL) < u(C) {
		af = aL
		N = aK
		goto J
	}
	aM = aK
G:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if 125 < u((aN+-1)&255) {
		goto c
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(b3+-1) < u(aN) {
		goto c
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto M
	}
	ah = 1
	aQ = 0
N:
	if l != 0 {
		goto O
	}
	if ah != 0 {
		goto k
	}
l:
	cp = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < cp {
		goto P
	}
	cq = *I(p.Add(a, v(u(c))+184))
	cr = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
P:
	cs = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < cs {
		goto Q
	}
	ct = *I(p.Add(a, v(u(c))+196))
	cu = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
Q:
	m.G0 = c + 320
	return aQ
r:
	n = 0
	goto d
t:
	n = 16
	goto d
e:
	return 0
k:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = co | 2
	goto l
m:
	if ah^base.B2i32(aS == -1) != 0 {
		goto l
	}
	goto k
R:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = cn
	goto m
a:
	cg = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < ch {
		goto S
	}
	ci = *I(p.Add(a, v(u(c))+184))
	cj = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
S:
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < ck {
		goto T
	}
	cl = *I(p.Add(a, v(u(c))+196))
	cm = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto e
u:
	O = aZ
	goto v
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aj != a1 {
		goto U
	}
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = a4
V:
	a7 = base.B2i32(P == -1)
	if P == -1 {
		goto W
	}
	ak = e
X:
	Q = a7
	d = ak
	goto x
U:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	P = a6
	goto V
W:
	ak = 0
	goto X
g:
	bf = *I(p.Add(a, v(u(c))+180))
	bg = *I(p.Add(a, v(u(c))+188))
	V = i(*S(p.Add(a, v(u(c))+195)))
	if V < 0 {
		goto Y
	}
	q = V
Z:
	if bf != o+q {
		g = o
		goto aa
	}
	if q < 1 {
		goto ab
	}
	bh = Fn7960(m, c+184, q, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
ac:
	bm = *I(p.Add(a, v(u(c))+192))
	an = bm&2147483647 + -1
	w = i(*S(p.Add(a, v(u(c))+195)))
	bn = base.B2i32(w < 0)
	if w < 0 {
		goto ad
	}
	E = 10
ae:
	bo = *I(p.Add(a, v(u(c))+188))
	if w < 0 {
		goto af
	}
	X = w
ag:
	if u(E) <= u(X) {
		goto ah
	}
	bp = Fn7960(m, c+184, E-X, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
ai:
	bu = *I(p.Add(a, v(u(c))+184))
	bv = i(*S(p.Add(a, v(u(c))+195)))
	if bv < 0 {
		goto aj
	}
	Y = c + 184
ak:
	*I(p.Add(a, v(u(c))+180)) = Y + q
	g = Y
aa:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ap != bw {
		goto al
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 36, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = bz
am:
	r = c + 180
	y = c + 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	aq = c + 196
	ar = c + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Z != g {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 96, 4)))
	if x != bD {
		goto an
	}
	as = 43
ao:
	*I(p.Add(a, u(r))) = Z + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(as)
ap:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aB
	ab = aB
o:
	if ab != 0 {
		l = D
		ac = g
		goto h
	}
	aC = *I(p.Add(a, v(u(d))+12))
	bL = *I(p.Add(a, v(u(d))+16))
	if aC != bL {
		goto aq
	}
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = d
	f = D
	o = g
	goto f
y:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if al != a8 {
		goto ar
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	T = bb
as:
	be = base.B2i32(T == -1)
	if T == -1 {
		goto at
	}
	U = f
au:
	if Q == be {
		l = U
		ac = o
		goto h
	}
	D = U
	goto g
ar:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	T = bd
	goto as
at:
	U = 0
	goto au
Y:
	q = bg
	goto Z
ab:
	W = q << 1
	if -1 < V {
		goto av
	}
	*I(p.Add(a, v(u(c))+188)) = W
	bj = *I(p.Add(a, v(u(c))+184))
	am = bj
aw:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+W)), 0, 1))) = b(bl)
	goto ac
av:
	bk = W & 126
	*B(p.Add(a, v(u(c))+195)) = b(bk)
	am = c + 184
	goto aw
ah:
	if -1 < w {
		goto ax
	}
	*I(p.Add(a, v(u(c))+188)) = an
	br = *I(p.Add(a, v(u(c))+184))
	ao = br
ay:
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+E)), 0, 1))) = b(bt)
	goto ai
ad:
	E = an
	goto ae
af:
	X = bo
	goto ag
ax:
	bs = 10
	*B(p.Add(a, v(u(c))+195)) = b(bs)
	ao = c + 184
	goto ay
aj:
	Y = bu
	goto ak
al:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	x = bB
	goto am
n:
	if x != bC {
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 11, 1))))
	if at < 0 {
		goto az
	}
	au = at
aA:
	if au == 0 {
		goto p
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if 159 < aa-(c+16) {
		h = 0
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bG
	*I(p.Add(a, u(ar))) = aa + 4
	goto ap
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if x != bE {
		goto n
	}
	as = 45
	goto ao
b:
	ab = h
	goto o
p:
	F = -1
	av = Fn9494(m, t, x, 26)
	a = m.M
	if av != 0 {
		goto aB
	}
	aw = t + 104
aC:
	z = (aw - t) >> 2
	if 23 < z {
		h = F
		goto b
	}
	switch n + -8 {
	case 0, 2:
		goto aD
	default:
	case 8:
		goto aE
	}
q:
	az = *I(p.Add(a, u(r)))
	aA = 1
	*I(p.Add(a, u(r))) = az + aA
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bK + aA
	h = 0
	goto b
az:
	au = bF
	goto aA
aB:
	aw = av
	goto aC
aD:
	if n <= z {
		h = F
		goto b
	}
	goto q
aE:
	if z < 22 {
		goto q
	}
	A = *I(p.Add(a, u(r)))
	if A == g {
		h = F
		goto b
	}
	if 2 < A-g {
		h = F
		goto b
	}
	ax = -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+ax)), 0, 1))))
	if bH != 48 {
		h = ax
		goto b
	}
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ay
	*I(p.Add(a, u(r))) = A + 1
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bI)
	ab = ay
	goto o
aq:
	*I(p.Add(a, v(u(d))+12)) = aC + 4
	e = d
	f = D
	o = g
	goto f
z:
	aE = bQ
	goto A
B:
	aF = bV
	goto C
E:
	L = bZ
	goto F
H:
	aI = b1
	goto I
M:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aO != b4 {
		goto aF
	}
	b5 = *I(p.Add(a, u(d)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 36, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ag = b7
aG:
	ca = base.B2i32(ag == -1)
	if ag == -1 {
		goto aH
	}
	aP = d
aI:
	ah = ca
	aQ = aP
	goto N
aF:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ag = b9
	goto aG
aH:
	aP = 0
	goto aI
O:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if aR != cb {
		goto R
	}
	cc = *I(p.Add(a, u(l)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 36, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, l)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = ce
	goto m
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aT, c, aU, ai, n, t, aV, aW, aX, aY, aZ, a0, O, e, f, o i
	var aj, a1, a2, a3, a4, a5, a6, P, a7, ak, Q, d, R, al, a8, a9 i
	var ba, bb, bc, bd, T, be, U, D, bf, bg, V, q, bh, bi, W, bj i
	var bk, am, bl, bm, an, w, bn, E, bo, X, bp, bq, br, bs, ao, bt i
	var bu, bv, Y, g, ap, bw, bx, by, bz, bA, bB, x, r, y, bC, aq i
	var ar, Z, bD, bE, as, bF, at, au, aa, bG, F, av, aw, z, A, ax i
	var bH, ay, bI, az, aA, bJ, bK, h, aB, ab, aC, bL, bM, bN, bO, bP i
	var l, ac, bQ, aD, aE, ad, bR, bS, bT, bU, ae, bV, G, aF, C, H i
	var K, bW, bX, aG, aH, bY, s, bZ, b0, L, b1, aI, af, N, aJ, b2 i
	var aK, aL, aM, aN, b3, aO, b4, b5, b6, b7, b8, b9, ag, ca, aP, ah i
	var aQ, aR, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aS i
	var co, cp, cq, cr, cs, ct, cu i
	var cv j
	_, _, _, _, _, _ = aX, bh, bn, bp, bO, b0
	aT = m.G0
	c = aT - 320
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ai = aU & 74
	switch ai {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if ai == 64 {
		n = 8
		goto d
	}
s:
	n = 10
d:
	t = Fn8236(m, l0, l3, c+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	Fn8237(m, c+196, l3, c+316)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	aX = Fn7960(m, c+184, 10, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+184))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if a0 < 0 {
		goto u
	}
	O = c + 184
v:
	*I(p.Add(a, v(u(c))+180)) = O
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	e = l1
	f = l2
	o = O
f:
	if e != 0 {
		goto w
	}
	Q = 1
	d = 0
x:
	if f != 0 {
		goto y
	}
	R = 0
	if Q == R {
		D = R
		goto g
	}
	l = R
	ac = o
h:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aD < 0 {
		goto z
	}
	aE = aD
A:
	if aE == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(c))+12))
	if 159 < ad-(c+16) {
		goto i
	}
	bR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bR
	*I(p.Add(a, v(u(c))+12)) = ad + 4
i:
	bS = *I(p.Add(a, v(u(c))+180))
	bT = Fn8215(m, ac, bS, l4, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bT
	ae = *I(p.Add(a, v(u(c))+12))
	if ae-(c+16) < 5 {
		goto c
	}
	bV = *I(p.Add(a, v(u(c))+200))
	G = i(*S(p.Add(a, v(u(c))+207)))
	if G < 0 {
		goto B
	}
	aF = G
C:
	if aF == 0 {
		goto c
	}
	C = ae + -4
	if c+16 == ae {
		s = G
		goto j
	}
	if u(C) <= u(c+16) {
		s = G
		goto j
	}
	H = C
	K = c + 16
D:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(K))) = bX
	*I(p.Add(a, u(H))) = bW
	aG = K + 4
	aH = H + -4
	if u(aG) < u(aH) {
		H = aH
		K = aG
		goto D
	}
	bY = i(*B(p.Add(a, v(u(c))+207)))
	s = bY
j:
	bZ = *I(p.Add(a, v(u(c))+196))
	b0 = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto E
	}
	L = c + 196
F:
	if u(C) <= u(c+16) {
		aM = L
		goto G
	}
	b1 = *I(p.Add(a, v(u(c))+200))
	if base.I32_extend8_s(s) < 0 {
		goto H
	}
	aI = s & 255
I:
	af = c + 16
	N = L
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if 125 < u((aJ+-1)&255) {
		goto K
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b2 != aJ {
		goto L
	}
K:
	aK = N + base.B2i32(1 < L+aI-N)
	aL = af + 4
	if u(aL) < u(C) {
		af = aL
		N = aK
		goto J
	}
	aM = aK
G:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if 125 < u((aN+-1)&255) {
		goto c
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(b3+-1) < u(aN) {
		goto c
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto M
	}
	ah = 1
	aQ = 0
N:
	if l != 0 {
		goto O
	}
	if ah != 0 {
		goto k
	}
l:
	cp = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < cp {
		goto P
	}
	cq = *I(p.Add(a, v(u(c))+184))
	cr = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
P:
	cs = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < cs {
		goto Q
	}
	ct = *I(p.Add(a, v(u(c))+196))
	cu = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
Q:
	m.G0 = c + 320
	return aQ
r:
	n = 0
	goto d
t:
	n = 16
	goto d
e:
	return 0
k:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = co | 2
	goto l
m:
	if ah^base.B2i32(aS == -1) != 0 {
		goto l
	}
	goto k
R:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = cn
	goto m
a:
	cg = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < ch {
		goto S
	}
	ci = *I(p.Add(a, v(u(c))+184))
	cj = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
S:
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < ck {
		goto T
	}
	cl = *I(p.Add(a, v(u(c))+196))
	cm = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto e
u:
	O = aZ
	goto v
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aj != a1 {
		goto U
	}
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = a4
V:
	a7 = base.B2i32(P == -1)
	if P == -1 {
		goto W
	}
	ak = e
X:
	Q = a7
	d = ak
	goto x
U:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	P = a6
	goto V
W:
	ak = 0
	goto X
g:
	bf = *I(p.Add(a, v(u(c))+180))
	bg = *I(p.Add(a, v(u(c))+188))
	V = i(*S(p.Add(a, v(u(c))+195)))
	if V < 0 {
		goto Y
	}
	q = V
Z:
	if bf != o+q {
		g = o
		goto aa
	}
	if q < 1 {
		goto ab
	}
	bh = Fn7960(m, c+184, q, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
ac:
	bm = *I(p.Add(a, v(u(c))+192))
	an = bm&2147483647 + -1
	w = i(*S(p.Add(a, v(u(c))+195)))
	bn = base.B2i32(w < 0)
	if w < 0 {
		goto ad
	}
	E = 10
ae:
	bo = *I(p.Add(a, v(u(c))+188))
	if w < 0 {
		goto af
	}
	X = w
ag:
	if u(E) <= u(X) {
		goto ah
	}
	bp = Fn7960(m, c+184, E-X, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
ai:
	bu = *I(p.Add(a, v(u(c))+184))
	bv = i(*S(p.Add(a, v(u(c))+195)))
	if bv < 0 {
		goto aj
	}
	Y = c + 184
ak:
	*I(p.Add(a, v(u(c))+180)) = Y + q
	g = Y
aa:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ap != bw {
		goto al
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 36, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = bz
am:
	r = c + 180
	y = c + 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	aq = c + 196
	ar = c + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Z != g {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 96, 4)))
	if x != bD {
		goto an
	}
	as = 43
ao:
	*I(p.Add(a, u(r))) = Z + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(as)
ap:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aB
	ab = aB
o:
	if ab != 0 {
		l = D
		ac = g
		goto h
	}
	aC = *I(p.Add(a, v(u(d))+12))
	bL = *I(p.Add(a, v(u(d))+16))
	if aC != bL {
		goto aq
	}
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = d
	f = D
	o = g
	goto f
y:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if al != a8 {
		goto ar
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	T = bb
as:
	be = base.B2i32(T == -1)
	if T == -1 {
		goto at
	}
	U = f
au:
	if Q == be {
		l = U
		ac = o
		goto h
	}
	D = U
	goto g
ar:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	T = bd
	goto as
at:
	U = 0
	goto au
Y:
	q = bg
	goto Z
ab:
	W = q << 1
	if -1 < V {
		goto av
	}
	*I(p.Add(a, v(u(c))+188)) = W
	bj = *I(p.Add(a, v(u(c))+184))
	am = bj
aw:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+W)), 0, 1))) = b(bl)
	goto ac
av:
	bk = W & 126
	*B(p.Add(a, v(u(c))+195)) = b(bk)
	am = c + 184
	goto aw
ah:
	if -1 < w {
		goto ax
	}
	*I(p.Add(a, v(u(c))+188)) = an
	br = *I(p.Add(a, v(u(c))+184))
	ao = br
ay:
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+E)), 0, 1))) = b(bt)
	goto ai
ad:
	E = an
	goto ae
af:
	X = bo
	goto ag
ax:
	bs = 10
	*B(p.Add(a, v(u(c))+195)) = b(bs)
	ao = c + 184
	goto ay
aj:
	Y = bu
	goto ak
al:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	x = bB
	goto am
n:
	if x != bC {
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 11, 1))))
	if at < 0 {
		goto az
	}
	au = at
aA:
	if au == 0 {
		goto p
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if 159 < aa-(c+16) {
		h = 0
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bG
	*I(p.Add(a, u(ar))) = aa + 4
	goto ap
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if x != bE {
		goto n
	}
	as = 45
	goto ao
b:
	ab = h
	goto o
p:
	F = -1
	av = Fn9494(m, t, x, 26)
	a = m.M
	if av != 0 {
		goto aB
	}
	aw = t + 104
aC:
	z = (aw - t) >> 2
	if 23 < z {
		h = F
		goto b
	}
	switch n + -8 {
	case 0, 2:
		goto aD
	default:
	case 8:
		goto aE
	}
q:
	az = *I(p.Add(a, u(r)))
	aA = 1
	*I(p.Add(a, u(r))) = az + aA
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bK + aA
	h = 0
	goto b
az:
	au = bF
	goto aA
aB:
	aw = av
	goto aC
aD:
	if n <= z {
		h = F
		goto b
	}
	goto q
aE:
	if z < 22 {
		goto q
	}
	A = *I(p.Add(a, u(r)))
	if A == g {
		h = F
		goto b
	}
	if 2 < A-g {
		h = F
		goto b
	}
	ax = -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+ax)), 0, 1))))
	if bH != 48 {
		h = ax
		goto b
	}
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ay
	*I(p.Add(a, u(r))) = A + 1
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bI)
	ab = ay
	goto o
aq:
	*I(p.Add(a, v(u(d))+12)) = aC + 4
	e = d
	f = D
	o = g
	goto f
z:
	aE = bQ
	goto A
B:
	aF = bV
	goto C
E:
	L = bZ
	goto F
H:
	aI = b1
	goto I
M:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aO != b4 {
		goto aF
	}
	b5 = *I(p.Add(a, u(d)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 36, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ag = b7
aG:
	ca = base.B2i32(ag == -1)
	if ag == -1 {
		goto aH
	}
	aP = d
aI:
	ah = ca
	aQ = aP
	goto N
aF:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ag = b9
	goto aG
aH:
	aP = 0
	goto aI
O:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if aR != cb {
		goto R
	}
	cc = *I(p.Add(a, u(l)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 36, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, l)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = ce
	goto m
}
func Fn8248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aT, c, aU, ai, n, t, aV, aW, aX, aY, aZ, a0, O, e, f, o i
	var aj, a1, a2, a3, a4, a5, a6, P, a7, ak, Q, d, R, al, a8, a9 i
	var ba, bb, bc, bd, T, be, U, D, bf, bg, V, q, bh, bi, W, bj i
	var bk, am, bl, bm, an, w, bn, E, bo, X, bp, bq, br, bs, ao, bt i
	var bu, bv, Y, g, ap, bw, bx, by, bz, bA, bB, x, r, y, bC, aq i
	var ar, Z, bD, bE, as, bF, at, au, aa, bG, F, av, aw, z, A, ax i
	var bH, ay, bI, az, aA, bJ, bK, h, aB, ab, aC, bL, bM, bN, bO, bP i
	var l, ac, bQ, aD, aE, ad, bR, bS, bT, ae, bU, G, aF, C, H, K i
	var bV, bW, aG, aH, bX, s, bY, bZ, L, b0, aI, af, N, aJ, b1, aK i
	var aL, aM, aN, b2, aO, b3, b4, b5, b6, b7, b8, ag, b9, aP, ah, aQ i
	var aR, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, aS, cn i
	var co, cp, cq, cr, cs, ct i
	var cu, cv j
	_, _, _, _, _, _ = aX, bh, bn, bp, bO, bZ
	aT = m.G0
	c = aT - 320
	m.G0 = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ai = aU & 74
	switch ai {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if ai == 64 {
		n = 8
		goto d
	}
s:
	n = 10
d:
	t = Fn8236(m, l0, l3, c+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	Fn8237(m, c+196, l3, c+316)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	aX = Fn7960(m, c+184, 10, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+184))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if a0 < 0 {
		goto u
	}
	O = c + 184
v:
	*I(p.Add(a, v(u(c))+180)) = O
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	e = l1
	f = l2
	o = O
f:
	if e != 0 {
		goto w
	}
	Q = 1
	d = 0
x:
	if f != 0 {
		goto y
	}
	R = 0
	if Q == R {
		D = R
		goto g
	}
	l = R
	ac = o
h:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if aD < 0 {
		goto z
	}
	aE = aD
A:
	if aE == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(c))+12))
	if 159 < ad-(c+16) {
		goto i
	}
	bR = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bR
	*I(p.Add(a, v(u(c))+12)) = ad + 4
i:
	bS = *I(p.Add(a, v(u(c))+180))
	cu = Fn8218(m, ac, bS, l4, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = cu
	ae = *I(p.Add(a, v(u(c))+12))
	if ae-(c+16) < 5 {
		goto c
	}
	bU = *I(p.Add(a, v(u(c))+200))
	G = i(*S(p.Add(a, v(u(c))+207)))
	if G < 0 {
		goto B
	}
	aF = G
C:
	if aF == 0 {
		goto c
	}
	C = ae + -4
	if c+16 == ae {
		s = G
		goto j
	}
	if u(C) <= u(c+16) {
		s = G
		goto j
	}
	H = C
	K = c + 16
D:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(K))) = bW
	*I(p.Add(a, u(H))) = bV
	aG = K + 4
	aH = H + -4
	if u(aG) < u(aH) {
		H = aH
		K = aG
		goto D
	}
	bX = i(*B(p.Add(a, v(u(c))+207)))
	s = bX
j:
	bY = *I(p.Add(a, v(u(c))+196))
	bZ = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto E
	}
	L = c + 196
F:
	if u(C) <= u(c+16) {
		aM = L
		goto G
	}
	b0 = *I(p.Add(a, v(u(c))+200))
	if base.I32_extend8_s(s) < 0 {
		goto H
	}
	aI = s & 255
I:
	af = c + 16
	N = L
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if 125 < u((aJ+-1)&255) {
		goto K
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b1 != aJ {
		goto L
	}
K:
	aK = N + base.B2i32(1 < L+aI-N)
	aL = af + 4
	if u(aL) < u(C) {
		af = aL
		N = aK
		goto J
	}
	aM = aK
G:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if 125 < u((aN+-1)&255) {
		goto c
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(b2+-1) < u(aN) {
		goto c
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto M
	}
	ah = 1
	aQ = 0
N:
	if l != 0 {
		goto O
	}
	if ah != 0 {
		goto k
	}
l:
	co = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < co {
		goto P
	}
	cp = *I(p.Add(a, v(u(c))+184))
	cq = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
P:
	cr = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < cr {
		goto Q
	}
	cs = *I(p.Add(a, v(u(c))+196))
	ct = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
Q:
	m.G0 = c + 320
	return aQ
r:
	n = 0
	goto d
t:
	n = 16
	goto d
e:
	return 0
k:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cn | 2
	goto l
m:
	if ah^base.B2i32(aS == -1) != 0 {
		goto l
	}
	goto k
R:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = cm
	goto m
a:
	cf = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < cg {
		goto S
	}
	ch = *I(p.Add(a, v(u(c))+184))
	ci = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
S:
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 207, 1))))
	if -1 < cj {
		goto T
	}
	ck = *I(p.Add(a, v(u(c))+196))
	cl = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto e
u:
	O = aZ
	goto v
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aj != a1 {
		goto U
	}
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 36, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = a4
V:
	a7 = base.B2i32(P == -1)
	if P == -1 {
		goto W
	}
	ak = e
X:
	Q = a7
	d = ak
	goto x
U:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	P = a6
	goto V
W:
	ak = 0
	goto X
g:
	bf = *I(p.Add(a, v(u(c))+180))
	bg = *I(p.Add(a, v(u(c))+188))
	V = i(*S(p.Add(a, v(u(c))+195)))
	if V < 0 {
		goto Y
	}
	q = V
Z:
	if bf != o+q {
		g = o
		goto aa
	}
	if q < 1 {
		goto ab
	}
	bh = Fn7960(m, c+184, q, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
ac:
	bm = *I(p.Add(a, v(u(c))+192))
	an = bm&2147483647 + -1
	w = i(*S(p.Add(a, v(u(c))+195)))
	bn = base.B2i32(w < 0)
	if w < 0 {
		goto ad
	}
	E = 10
ae:
	bo = *I(p.Add(a, v(u(c))+188))
	if w < 0 {
		goto af
	}
	X = w
ag:
	if u(E) <= u(X) {
		goto ah
	}
	bp = Fn7960(m, c+184, E-X, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
ai:
	bu = *I(p.Add(a, v(u(c))+184))
	bv = i(*S(p.Add(a, v(u(c))+195)))
	if bv < 0 {
		goto aj
	}
	Y = c + 184
ak:
	*I(p.Add(a, v(u(c))+180)) = Y + q
	g = Y
aa:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ap != bw {
		goto al
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 36, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = bz
am:
	r = c + 180
	y = c + 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4)))
	aq = c + 196
	ar = c + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Z != g {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 96, 4)))
	if x != bD {
		goto an
	}
	as = 43
ao:
	*I(p.Add(a, u(r))) = Z + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(as)
ap:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aB
	ab = aB
o:
	if ab != 0 {
		l = D
		ac = g
		goto h
	}
	aC = *I(p.Add(a, v(u(d))+12))
	bL = *I(p.Add(a, v(u(d))+16))
	if aC != bL {
		goto aq
	}
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = d
	f = D
	o = g
	goto f
y:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if al != a8 {
		goto ar
	}
	a9 = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 36, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	T = bb
as:
	be = base.B2i32(T == -1)
	if T == -1 {
		goto at
	}
	U = f
au:
	if Q == be {
		l = U
		ac = o
		goto h
	}
	D = U
	goto g
ar:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	T = bd
	goto as
at:
	U = 0
	goto au
Y:
	q = bg
	goto Z
ab:
	W = q << 1
	if -1 < V {
		goto av
	}
	*I(p.Add(a, v(u(c))+188)) = W
	bj = *I(p.Add(a, v(u(c))+184))
	am = bj
aw:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+W)), 0, 1))) = b(bl)
	goto ac
av:
	bk = W & 126
	*B(p.Add(a, v(u(c))+195)) = b(bk)
	am = c + 184
	goto aw
ah:
	if -1 < w {
		goto ax
	}
	*I(p.Add(a, v(u(c))+188)) = an
	br = *I(p.Add(a, v(u(c))+184))
	ao = br
ay:
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+E)), 0, 1))) = b(bt)
	goto ai
ad:
	E = an
	goto ae
af:
	X = bo
	goto ag
ax:
	bs = 10
	*B(p.Add(a, v(u(c))+195)) = b(bs)
	ao = c + 184
	goto ay
aj:
	Y = bu
	goto ak
al:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	x = bB
	goto am
n:
	if x != bC {
		goto p
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 11, 1))))
	if at < 0 {
		goto az
	}
	au = at
aA:
	if au == 0 {
		goto p
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if 159 < aa-(c+16) {
		h = 0
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bG
	*I(p.Add(a, u(ar))) = aa + 4
	goto ap
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	if x != bE {
		goto n
	}
	as = 45
	goto ao
b:
	ab = h
	goto o
p:
	F = -1
	av = Fn9494(m, t, x, 26)
	a = m.M
	if av != 0 {
		goto aB
	}
	aw = t + 104
aC:
	z = (aw - t) >> 2
	if 23 < z {
		h = F
		goto b
	}
	switch n + -8 {
	case 0, 2:
		goto aD
	default:
	case 8:
		goto aE
	}
q:
	az = *I(p.Add(a, u(r)))
	aA = 1
	*I(p.Add(a, u(r))) = az + aA
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bK + aA
	h = 0
	goto b
az:
	au = bF
	goto aA
aB:
	aw = av
	goto aC
aD:
	if n <= z {
		h = F
		goto b
	}
	goto q
aE:
	if z < 22 {
		goto q
	}
	A = *I(p.Add(a, u(r)))
	if A == g {
		h = F
		goto b
	}
	if 2 < A-g {
		h = F
		goto b
	}
	ax = -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+ax)), 0, 1))))
	if bH != 48 {
		h = ax
		goto b
	}
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ay
	*I(p.Add(a, u(r))) = A + 1
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bI)
	ab = ay
	goto o
aq:
	*I(p.Add(a, v(u(d))+12)) = aC + 4
	e = d
	f = D
	o = g
	goto f
z:
	aE = bQ
	goto A
B:
	aF = bU
	goto C
E:
	L = bY
	goto F
H:
	aI = b0
	goto I
M:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aO != b3 {
		goto aF
	}
	b4 = *I(p.Add(a, u(d)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 36, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ag = b6
aG:
	b9 = base.B2i32(ag == -1)
	if ag == -1 {
		goto aH
	}
	aP = d
aI:
	ah = b9
	aQ = aP
	goto N
aF:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ag = b8
	goto aG
aH:
	aP = 0
	goto aI
O:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if aR != ca {
		goto R
	}
	cb = *I(p.Add(a, u(l)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 36, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, l)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aS = cd
	goto m
}
func Fn8257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ax, c, Z, ay, aa, az, aA, aB, ab, aC, ac, C, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, D, h, l, o, q, ad i
	var aR, aS, aT, aU, aV, aW, E, aX, ae, d, F, G, af, aY, aZ, a0 i
	var a1, a2, a3, H, a4, K, n, a5, L, r, a6, a7, N, a8, a9, ag i
	var ba, bb, ah, w, bc, y, bd, O, be, bf, bg, bh, ai, bi, bj, bk i
	var P, e, f, aj, bl, bm, bn, bo, bp, bq, z, br, bs, A, ak, bt i
	var al, Q, am, R, bu, bv, T, an, ao, bw, bx, by, bz, bA, g, s i
	var t, x, bB, V, W, bC, bD, bE, bF, ap, bG, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, aq, bT, bU, ar, as, bV, bW, bX, bY i
	var bZ, b0, X, b1, at, au, Y, av, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, aw, cc, cd, ce, cf i
	var cg, ch, ci j
	_, _, _, _, _, _, _, _, _, _ = ay, aG, aJ, aL, aN, a6, bc, be, bz, bC
	ax = m.G0
	c = ax - 144
	m.G0 = c
	Z = 28
	ay = Fn8422(m, c+Z, l3+Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 17640408
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if az == -1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+32)) = c + 140
	*I(p.Add(a, v(u(c))+16)) = c + 32
	Fn7918(m, 17640408, c+16, 3642)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
m:
	aB = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	ab = aB + -1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = *I(p.Add(a, v(u(aa))+8))
	if u((aC-ac)>>2) <= u(ab) {
		goto n
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ab<<2)), 0, 4)))
	if C != 0 {
		goto o
	}
n:
	Fn8163(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aL = Fn8423(m, c+28)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	aN = Fn7960(m, c+16, 10, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(c))+16))
	aQ = i(*S(p.Add(a, v(u(c))+27)))
	if aQ < 0 {
		goto q
	}
	D = c + 16
r:
	h = l1
	l = l2
	o = D
	q = D
e:
	if h != 0 {
		goto s
	}
	d = 0
	F = 1
t:
	if l != 0 {
		goto u
	}
	G = 0
	if F == G {
		n = G
		goto f
	}
	g = G
	s = o
	t = q
b:
	x = s - t
	bB = *I(p.Add(a, v(u(c))+20))
	V = i(*S(p.Add(a, v(u(c))+27)))
	if V < 0 {
		goto v
	}
	W = V
w:
	if u(x) <= u(W) {
		goto x
	}
	bC = Fn7960(m, c+16, x-W, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
y:
	bH = i(*S(p.Add(a, v(u(c))+27)))
	bI = *I(p.Add(a, v(u(c))+16))
	bJ = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if bJ&1 != 0 {
		goto g
	}
	bK = Fn8947(m, 17640228)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto g
	}
	bM = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = bM
	Fn8949(m, 17640228)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
g:
	bR = 0
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	*I(p.Add(a, u(c))) = l5
	if bH < bR {
		goto A
	}
	aq = c + 16
B:
	bT = Fn8231(m, aq, bS, 253055, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ar = 1
	if bT == ar {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
C:
	if d != 0 {
		goto D
	}
	au = 0
	Y = ar
E:
	if g != 0 {
		goto F
	}
	if Y != 0 {
		goto h
	}
i:
	cd = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < cd {
		goto G
	}
	ce = *I(p.Add(a, v(u(c))+16))
	cf = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
G:
	m.G0 = c + 144
	return au
c:
	aI = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn8423(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
d:
	return 0
o:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 48, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, C, 9688016, 9688042, c+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	goto p
h:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cc | 2
	goto i
j:
	if Y^base.B2i32(aw == -1) != 0 {
		goto i
	}
	goto h
H:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = cb
	goto j
a:
	b7 = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < b8 {
		goto I
	}
	b9 = *I(p.Add(a, v(u(c))+16))
	ca = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto d
q:
	D = aP
	goto r
s:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if ad != aR {
		goto J
	}
	aS = *I(p.Add(a, u(h)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 36, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = aU
K:
	aX = base.B2i32(E == -1)
	if E == -1 {
		goto L
	}
	ae = h
M:
	d = ae
	F = aX
	goto t
J:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	E = aW
	goto K
L:
	ae = 0
	goto M
f:
	a5 = *I(p.Add(a, v(u(c))+20))
	L = i(*S(p.Add(a, v(u(c))+27)))
	if L < 0 {
		goto N
	}
	r = L
O:
	if o != q+r {
		e = o
		f = q
		goto P
	}
	if r < 1 {
		goto Q
	}
	a6 = Fn7960(m, c+16, r, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
R:
	bb = *I(p.Add(a, v(u(c))+24))
	ah = bb&2147483647 + -1
	w = i(*S(p.Add(a, v(u(c))+27)))
	bc = base.B2i32(w < 0)
	if w < 0 {
		goto S
	}
	y = 10
T:
	bd = *I(p.Add(a, v(u(c))+20))
	if w < 0 {
		goto U
	}
	O = w
V:
	if u(y) <= u(O) {
		goto W
	}
	be = Fn7960(m, c+16, y-O, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
X:
	bj = *I(p.Add(a, v(u(c))+16))
	bk = i(*S(p.Add(a, v(u(c))+27)))
	if bk < 0 {
		goto Y
	}
	P = c + 16
Z:
	e = P + r
	f = P
P:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aj != bl {
		goto aa
	}
	bm = *I(p.Add(a, u(d)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 36, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = bo
ab:
	if e != f {
		goto k
	}
	br = *I(p.Add(a, v(u(c))+128))
	if z != br {
		goto ac
	}
	T = 43
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(T)
	an = e + 1
	ao = *I(p.Add(a, v(u(d))+12))
	bw = *I(p.Add(a, v(u(d))+16))
	if ao != bw {
		goto ad
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 40, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = d
	l = n
	o = an
	q = f
	goto e
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if af != aY {
		goto ae
	}
	aZ = *I(p.Add(a, u(l)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 36, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	H = a1
af:
	a4 = base.B2i32(H == -1)
	if H == -1 {
		goto ag
	}
	K = l
ah:
	if F == a4 {
		g = K
		s = o
		t = q
		goto b
	}
	n = K
	goto f
ae:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	H = a3
	goto af
ag:
	K = 0
	goto ah
N:
	r = a5
	goto O
Q:
	N = r << 1
	if -1 < L {
		goto ai
	}
	*I(p.Add(a, v(u(c))+20)) = N
	a8 = *I(p.Add(a, v(u(c))+16))
	ag = a8
aj:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+N)), 0, 1))) = b(ba)
	goto R
ai:
	a9 = N & 126
	*B(p.Add(a, v(u(c))+27)) = b(a9)
	ag = c + 16
	goto aj
W:
	if -1 < w {
		goto ak
	}
	*I(p.Add(a, v(u(c))+20)) = ah
	bg = *I(p.Add(a, v(u(c))+16))
	ai = bg
al:
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+y)), 0, 1))) = b(bi)
	goto X
S:
	y = ah
	goto T
U:
	O = bd
	goto V
ak:
	bh = 10
	*B(p.Add(a, v(u(c))+27)) = b(bh)
	ai = c + 16
	goto al
Y:
	P = bj
	goto Z
aa:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	z = bq
	goto ab
k:
	A = c + 32
	ak = 26
am:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bt != z {
		goto an
	}
	Q = A
ao:
	if Q != 0 {
		goto ap
	}
	am = c + 136
aq:
	R = (am - (c + 32)) >> 2
	if 23 < R {
		g = n
		s = e
		t = f
		goto b
	}
	if R < 22 {
		goto ar
	}
	if e == f {
		g = n
		s = e
		t = f
		goto b
	}
	if 2 < e-f {
		g = n
		s = e
		t = f
		goto b
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if bu != 48 {
		g = n
		s = e
		t = f
		goto b
	}
ar:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(k[2]))), 0, 1))))
	T = bv
	goto l
ac:
	bs = *I(p.Add(a, v(u(c))+132))
	if z != bs {
		goto k
	}
	T = 45
	goto l
as:
	Q = 0
	goto ao
an:
	al = ak + -1
	if al != 0 {
		A = A + 4
		ak = al
		goto am
	}
	goto as
ap:
	am = Q
	goto aq
ad:
	*I(p.Add(a, v(u(d))+12)) = ao + 4
	h = d
	l = n
	o = an
	q = f
	goto e
x:
	if -1 < V {
		goto at
	}
	*I(p.Add(a, v(u(c))+20)) = x
	bE = *I(p.Add(a, v(u(c))+16))
	ap = bE
au:
	bG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap+x)), 0, 1))) = b(bG)
	goto y
v:
	W = bB
	goto w
at:
	bF = x & 127
	*B(p.Add(a, v(u(c))+27)) = b(bF)
	ap = c + 16
	goto au
z:
	bO = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
A:
	aq = bI
	goto B
D:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if as != bV {
		goto av
	}
	bW = *I(p.Add(a, u(d)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 36, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	X = bY
aw:
	b1 = base.B2i32(X == -1)
	if X == -1 {
		goto ax
	}
	at = d
ay:
	au = at
	Y = b1
	goto E
av:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	X = b0
	goto aw
ax:
	at = 0
	goto ay
F:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if av != b2 {
		goto H
	}
	b3 = *I(p.Add(a, u(g)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 36, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aw = b5
	goto j
}
func Fn12037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, c, am, f, g, an, ao, ap, aq, ar, o, x, h, e, as, at i
	var au, av, aw, y, ax, ay, az, aA, aB, aC, aD, aE, l, aF, aG, aH i
	var aI, aJ, aK, aL, aM, U, z, A, V, W, q, C, X, aN, aO, aP i
	var r, D, E, aQ, Y, Z, aR, F, aS, aT, aU, aa, aV, aW, aX, ab i
	var aY, aZ, a0, a1, a2, G, a3, a4, a5, a6, a7, H, a8, a9, ba, K i
	var L, bb, bc, N, bd, be, bf, bg, bh, O, bi, bj, bk, s, ac, bl i
	var ad, bm, bn, bo, bp, bq, br, bs, ae, bt, bu, bv, bw, bx, t, by i
	var af, bz, bA, bB, bC, bD, n, bE, ag, bF, P, bG, ah, w, bH, Q i
	var bI, bJ, bK, d, bL, bM, bN, bO, ai, bP, bQ, R, bR, aj, bS, bT i
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, T, b3, b4, b5, b6 i
	var ak, b7, b8, b9, ca, cb j
	_, _ = aD, aY
	al = m.G0
	c = al - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	am = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	g = Fn52206(m, 24, 16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto n
	}
	if g == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10836944
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 8))) = ak
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = ap
o:
	*I(p.Add(a, v(u(c))+104)) = g
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	o = l3
	x = 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if h != ar {
		goto p
	}
	n = x
l:
	if n == 0 {
		goto c
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	ag = Fn9798(m, 212)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	P = Fn13131(m, ag, n)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, v(u(c))+104)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Q = *I(p.Add(a, v(u(w))+4))
	if u(bH-Q) < 32 {
		goto q
	}
	*I(p.Add(a, v(u(w))+4)) = Q + 32
	d = Q
r:
	if d == 0 {
		goto c
	}
	bL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(bL)
	bM = 0
	*B(p.Add(a, v(u(d))+4)) = b(bM)
	*I(p.Add(a, u(d))) = ah
	if ah != 0 {
		goto s
	}
	bN = 1
	*B(p.Add(a, v(u(d))+4)) = b(bN)
s:
	bO = *I(p.Add(a, v(u(f))+12))
	ai = Fn9693(m, 128, bO, 9685386)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ai == 0 {
		goto t
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = Fn13304(m, ai, d, bQ+56)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 103, 1))) = b(aj)
	Fn28159(m, bE, n, aj)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5884, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 16, 4)))
	if bU != 3 {
		goto u
	}
	*I(p.Add(a, u(l0))) = P
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = R
c:
	Fn12039(m, c+104, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	m.G0 = c + 112
	return
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
t:
	b1 = i(*B(p.Add(a, v(u(d))+24)))
	if b1 != 1 {
		goto c
	}
	b2 = i(*B(p.Add(a, v(u(d))+4)))
	if b2&1 != 0 {
		goto c
	}
	T = *I(p.Add(a, u(d)))
	if T == 0 {
		goto c
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	m.T0[b4].(func(*base.Module, i))(m, T)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	goto c
a:
	bZ = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn12039(m, c+104, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto b
p:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 136, 8)))
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	if b7&b8 == 0 {
		o = h
		goto e
	}
	at = *I(p.Add(a, u(e)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 376, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		o = h
		goto e
	}
	y = Fn16395(m, c+72, e, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+108)) = 0
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *I(p.Add(a, u(e)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 84, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	aD = Fn12034(m, ay, e, aB, c+108)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(c))+108))
	if l != 0 {
		goto v
	}
	t = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9975824
	by = i(*B(p.Add(a, v(u(c))+96)))
	if by != 1 {
		goto w
	}
	af = *I(p.Add(a, v(u(c))+92))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 6944, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	*I(p.Add(a, v(u(af))+v(k[3]))) = bA
w:
	bB = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < bB {
		o = h
		x = t
		goto e
	}
	bC = *I(p.Add(a, v(u(c))+80))
	bD = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
	o = h
	x = t
	goto e
d:
	br = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9975824
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if bs != 1 {
		goto x
	}
	ae = *I(p.Add(a, v(u(c))+92))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 6944, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	*I(p.Add(a, v(u(ae))+v(k[3]))) = bu
x:
	bv = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < bv {
		goto y
	}
	bw = *I(p.Add(a, v(u(c))+80))
	bx = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
v:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 376, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	if aH == 0 {
		t = l
		goto m
	}
	aJ = Fn28892(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if aJ != 7 {
		U = 1
		goto z
	}
	aL = Fn28893(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	U = aL
z:
	z = *I(p.Add(a, v(u(c))+104))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if A == V {
		goto A
	}
	W = V
B:
	q = W + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	X = 0
	*I(p.Add(a, u(q))) = X
	if C == X {
		goto C
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	m.T0[aO].(func(*base.Module, i))(m, C)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
C:
	if q != A {
		W = q
		goto B
	}
A:
	*I(p.Add(a, v(u(z))+12)) = A
	r = 0
	D = l
	E = 1
D:
	if u(U) <= u(r) {
		s = D
		ac = E
		goto E
	}
	Fn28896(m, c+40, l2, r)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	Y = 1
	*B(p.Add(a, v(u(c))+32)) = b(Y)
	*B(p.Add(a, v(u(c))+12)) = b(Y)
	*I(p.Add(a, v(u(c))+8)) = 0
	Z = Fn17405(m, l, c+40, 1, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto g
	}
	if Z == 0 {
		goto F
	}
	F = 0
	*I(p.Add(a, v(u(c))+108)) = F
	K = F
	L = F
G:
	bb = i(*B(p.Add(a, v(u(c))+32)))
	if bb != 1 {
		goto h
	}
	bc = i(*B(p.Add(a, v(u(c))+12)))
	if bc&1 != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(c))+8))
	if N == 0 {
		goto h
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	m.T0[be].(func(*base.Module, i))(m, N)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
h:
	bg = i(*B(p.Add(a, v(u(c))+64)))
	if bg != 1 {
		goto i
	}
	bh = i(*B(p.Add(a, v(u(c))+44)))
	if bh&1 != 0 {
		goto i
	}
	O = *I(p.Add(a, v(u(c))+40))
	if O == 0 {
		goto i
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, O)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
i:
	if Z == 0 {
		r = r + 1
		D = K
		E = L
		goto D
	}
	s = K
	ac = L
E:
	if ac&1 != 0 {
		goto H
	}
	t = s
	goto m
g:
	a0 = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if a1 != 1 {
		goto j
	}
	a2 = i(*B(p.Add(a, v(u(c))+12)))
	if a2&1 != 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(c))+8))
	if G == 0 {
		goto j
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	m.T0[a4].(func(*base.Module, i))(m, G)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
j:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if a6 != 1 {
		goto k
	}
	a7 = i(*B(p.Add(a, v(u(c))+44)))
	if a7&1 != 0 {
		goto k
	}
	H = *I(p.Add(a, v(u(c))+40))
	if H == 0 {
		goto k
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	m.T0[a9].(func(*base.Module, i))(m, H)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
k:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto d
F:
	aS = *I(p.Add(a, v(u(c))+104))
	aT = i(*B(p.Add(a, v(u(c))+32)))
	if aT != 1 {
		goto I
	}
	aU = *I(p.Add(a, v(u(c))+8))
	ab = aU
J:
	aY = Fn12038(m, aS, ab)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	K = D
	L = E
	goto G
I:
	aa = Fn28850(m, c+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	aW = 1
	*B(p.Add(a, v(u(c))+32)) = b(aW)
	*I(p.Add(a, v(u(c))+8)) = aa
	aX = 0
	*B(p.Add(a, v(u(c))+12)) = b(aX)
	ab = aa
	goto J
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9975824
	bl = i(*B(p.Add(a, v(u(c))+96)))
	if bl != 1 {
		goto K
	}
	ad = *I(p.Add(a, v(u(c))+92))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 6944, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	*I(p.Add(a, v(u(ad))+v(k[3]))) = bn
K:
	bo = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < bo {
		n = s
		goto l
	}
	bp = *I(p.Add(a, v(u(c))+80))
	bq = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
	n = s
	goto l
q:
	bI = Fn52150(m, w, 32)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		d = bI
		goto r
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn24138(m, f, l0, P)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = P
	bW = *I(p.Add(a, v(u(f))+v(k[4])))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 16, 4)))
	if bX == 3 {
		goto f
	}
	Fn24138(m, f, l1, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, c, R, an, k, ao, ap, aq, ar, as, at, au, f, av, aw, ax i
	var S, ay, az, aA, x, aB, aC, aD, y, aE, T, aF, U, aG, aH, z i
	var aI, e, aJ, r, aK, A, aL, V, W, aM, aN, X, aO, C, aP, aQ i
	var s, aR, Y, aS, D, Z, aT, aU, aV, aW, l, aX, aa, aY, ab, n i
	var aZ, a0, a1, a2, ac, a3, a4, a5, a6, a7, t, w, a8, ad, ae, af i
	var a9, E, ba, bb, bc, bd, be, bf, F, bg, bh, bi, bj, bk, G, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, H, bv, bw, bx, ag, ah, by i
	var o, bz, bA, K, bB, bC, bD, g, bE, ai, aj, bF, q, bG, bH, L i
	var bI, bJ, bK, bL, bM, bN, N, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, h, O, b1, b2, P, b3, b4, b5, ak, b6, b7, Q i
	var b8, b9, ca, d i
	var al, cb, cc, cd, ce, cf j
	_, _, _, _, _ = aK, aR, aX, br, bS
	am = m.G0
	c = am - 144
	m.G0 = c
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(R)
	*B(p.Add(a, v(u(c))+116)) = b(R)
	*I(p.Add(a, v(u(c))+112)) = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = Fn17311(m, an, 0, l0+940, 68224, c+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if k == 0 {
		goto p
	}
	ap = i(*B(p.Add(a, v(u(l0))+105)))
	ak = ap
q:
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	b6 = i(*B(p.Add(a, v(u(c))+136)))
	if b6 != 1 {
		d = k
		goto a
	}
	b7 = i(*B(p.Add(a, v(u(c))+116)))
	if b7&1 != 0 {
		d = k
		goto a
	}
	Q = *I(p.Add(a, v(u(c))+112))
	if Q == 0 {
		d = k
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	m.T0[b9].(func(*base.Module, i))(m, Q)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	d = k
a:
	m.G0 = c + 144
	return d
f:
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	b1 = i(*B(p.Add(a, v(u(c))+136)))
	if b1 != 1 {
		d = h
		goto a
	}
	b2 = i(*B(p.Add(a, v(u(c))+116)))
	if b2&1 != 0 {
		d = h
		goto a
	}
	P = *I(p.Add(a, v(u(c))+112))
	if P == 0 {
		d = h
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	m.T0[b4].(func(*base.Module, i))(m, P)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	d = h
	goto a
g:
	b0 = i(*B(p.Add(a, v(u(l0))+105)))
	h = 1
	O = b0
	goto f
c:
	bL = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if bM != 1 {
		goto h
	}
	bN = i(*B(p.Add(a, v(u(c))+116)))
	if bN&1 != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(c))+112))
	if N == 0 {
		goto h
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	m.T0[bP].(func(*base.Module, i))(m, N)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
h:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	bR = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	if bR == 0 {
		goto r
	}
	m.ExcPending = 1
b:
	return 0
p:
	aq = *I(p.Add(a, v(u(l0))+116))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 106, 1))))
	if as != 0 {
		ak = 1
		goto q
	}
	at = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	f = 1
s:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(av) <= u(f) {
		goto t
	}
	aw = i(*B(p.Add(a, v(u(c))+136)))
	if aw != 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(c))+112))
	x = ax
v:
	if x == 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l0))+116))
	aC = Fn17279(m, l0+220, au, aB, f, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC != 0 {
		goto g
	}
	y = 1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	T = aE + f<<3
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aF == y {
		goto w
	}
	h = 0
	O = y
	goto f
x:
	q = 1
	bG = i(*B(p.Add(a, v(u(c))+136)))
	if bG != q {
		d = q
		goto a
	}
	bH = i(*B(p.Add(a, v(u(c))+116)))
	if bH&1 != 0 {
		d = q
		goto a
	}
	L = *I(p.Add(a, v(u(c))+112))
	if L == 0 {
		d = q
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, L)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	d = q
	goto a
l:
	if -1 < ai {
		goto y
	}
	bF = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, bF)
	a = m.M
y:
	switch aj {
	case 0, 4:
		goto z
	default:
	}
	goto x
d:
	bE = *I(p.Add(a, v(u(c))+44))
	ai = bE
	aj = g
	goto l
m:
	bz = i(*B(p.Add(a, v(u(c))+32)))
	if bz != 1 {
		g = o
		goto d
	}
	bA = i(*B(p.Add(a, v(u(c))+12)))
	if bA&1 != 0 {
		g = o
		goto d
	}
	K = *I(p.Add(a, v(u(c))+8))
	if K == 0 {
		g = o
		goto d
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	m.T0[bC].(func(*base.Module, i))(m, K)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	g = o
	goto d
n:
	by = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(by)
	o = 1
	goto m
A:
	ah = 0
	if bg == ah {
		o = ah
		goto m
	}
	goto n
t:
	br = Fn28887(m, l1, c+112)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = i(*B(p.Add(a, v(u(c))+136)))
	if bt != 1 {
		goto i
	}
	bu = i(*B(p.Add(a, v(u(c))+116)))
	if bu&1 != 0 {
		goto i
	}
	H = *I(p.Add(a, v(u(c))+112))
	if H == 0 {
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	m.T0[bw].(func(*base.Module, i))(m, H)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
i:
	ag = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ag)
	d = ag
	goto a
u:
	S = Fn28850(m, c+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = 1
	*B(p.Add(a, v(u(c))+136)) = b(az)
	*I(p.Add(a, v(u(c))+112)) = S
	aA = 0
	*B(p.Add(a, v(u(c))+116)) = b(aA)
	x = S
	goto v
w:
	U = 0
	aG = *I(p.Add(a, v(u(l0))+248))
	aH = *I(p.Add(a, v(u(l0))+244))
	if aH < U {
		goto B
	}
	z = l0 + 248
C:
	if z == 0 {
		h = U
		O = y
		goto f
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	e = z + aI*84
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = *I(p.Add(a, v(u(e))+4))
	aK = base.B2i32(r < 0)
	if r < 0 {
		goto D
	}
	A = r
E:
	if A == 0 {
		goto F
	}
	aL = *I(p.Add(a, v(u(e))+8))
	V = e + 8
	if r < 0 {
		goto G
	}
	W = V
H:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(W+A<<2+-4)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN == 1 {
		goto I
	}
F:
	X = 0
	Fn52178(m, 3165, X, X)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	goto g
B:
	z = aG
	goto C
I:
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = al
	C = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+40)) = aP
	aQ = *I(p.Add(a, v(u(e))+8))
	s = *I(p.Add(a, v(u(e))+4))
	aR = base.B2i32(s < C)
	if s < C {
		goto J
	}
	Y = V
K:
	aS = *I(p.Add(a, v(u(e))+12))
	if s < C {
		goto L
	}
	D = s
M:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+D<<2+-4)), 0, 4)))
	aT = Fn28904(m, x, e, D+-1, c+40, 0, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	if aT == 0 {
		goto N
	}
	aV = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aV)
	g = 1
	goto d
D:
	A = aJ
	goto E
G:
	W = aL
	goto H
J:
	Y = aQ
	goto K
L:
	D = aS
	goto M
j:
	bo = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if -1 < bp {
		goto O
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn9058(m, bq)
	a = m.M
O:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto c
N:
	aW = *I(p.Add(a, v(u(c))+52))
	l = *I(p.Add(a, v(u(c))+44))
	aX = base.B2i32(l < 0)
	if l < 0 {
		goto P
	}
	aa = l
Q:
	if aa == 0 {
		ai = l
		aj = 4
		goto l
	}
	aY = *I(p.Add(a, v(u(c))+48))
	if l < 0 {
		goto R
	}
	ab = c + 48
S:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto j
	}
	if a1 != 7 {
		g = 4
		goto d
	}
	ac = 1
	*B(p.Add(a, v(u(c))+32)) = b(ac)
	*B(p.Add(a, v(u(c))+12)) = b(ac)
	*I(p.Add(a, v(u(c))+8)) = 0
	a3 = *I(p.Add(a, v(u(l0))+116))
	a4 = Fn17339(m, a3, f+1, 68224, l0+160, l0+180, c+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto e
	}
	if a4 != 0 {
		goto n
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	a7 = *I(p.Add(a, v(u(n))+8))
	t = (a6 - a7) >> 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 1))))
	if a8 != 1 {
		goto T
	}
	if u(w) < u(t) {
		goto U
	}
	ad = 0
V:
	af = ad
W:
	a9 = i(*B(p.Add(a, v(u(c))+32)))
	if a9 != 1 {
		goto X
	}
	E = *I(p.Add(a, v(u(c))+8))
	if E != 0 {
		goto Y
	}
	F = 0
o:
	bg = Fn28843(m, n, af, F)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	goto A
P:
	aa = aW
	goto Q
R:
	ab = aY
	goto S
e:
	bi = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if bj != 1 {
		goto k
	}
	bk = i(*B(p.Add(a, v(u(c))+12)))
	if bk&1 != 0 {
		goto k
	}
	G = *I(p.Add(a, v(u(c))+8))
	if G == 0 {
		goto k
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	m.T0[bm].(func(*base.Module, i))(m, G)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
k:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto j
T:
	if u(t) < u(w) {
		goto Z
	}
	ae = w
aa:
	af = ae
	goto W
U:
	ad = t + (w ^ -1)
	goto V
Z:
	ae = t
	goto aa
X:
	be = Fn28850(m, c+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	F = be
	goto o
Y:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 24, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	F = bc
	goto o
z:
	f = f + 2
	goto s
r:
	m.G0 = c
	bS = Fn9042(m, i(ce))
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	Fn25232(m, 68224)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto ab
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bY)
	Fn9043(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	d = 1
	goto a
ab:
	bV = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bW = m.ExcPending
	if bW == 0 {
		{
			m.ExcTag = u(bV)
			m.ExcVals[0] = v(cf)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aZ, at, a0, c, au, a1, a2, a3, y, a4, z, a5, A, a6, C, a7 i
	var t, a8, a9, ba, bb, bc, ag, D, ah, d, av, h, f, ai, bd, r i
	var E, aj, be, bf, bg, bh, bi, bj, l, F, bk, G, bl, aw, ax, bm i
	var ay, az, aA, bn, bo, aB, aC, bp, bq, ak, al, am, aD, k, H, br i
	var K, bs, n, L, bt, N, bu, aE, aF, bv, bw, aG, aH, bx, by, O i
	var bz, bA, o, P, bB, Q, bC, bD, bE, q, R, bF, S, bG, bH, aI i
	var bI, bJ, bK, aJ, bL, bM, bN, bO, bP, T, bQ, U, bR, V, bS, W i
	var bT, e, g, bU, aK, X, bV, aL, an, bW, Y, aM, Z, bX, aN, aO i
	var aa, bY, ao, ab, bZ, aP, ac, w, aQ, aR, ap, aS, b0, aq, aT, b1 i
	var b2, s, ad, b3, ae, b4, aU, af, x, aV, aW, ar, aX, b5, as, aY i
	var b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch j
	aZ = l5
	at = 0
	a0 = m.G0
	c = a0 - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = at
	*J(p.Add(a, v(u(c))+116)) = 0
	base.MemoryFill(m, c+64, i(0), i(49))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if au == 0 {
		ao = at
		goto c
	}
	a1 = 0
	*B(p.Add(a, v(u(c))+60)) = b(a1)
	*I(p.Add(a, v(u(c))+56)) = l2
	*I(p.Add(a, v(u(c))+52)) = l2
	base.MemoryFill(m, c, i(0), i(49))
	Fn17794(m, c+116, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(c))+28))
	if A == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+32)) = A
	a6 = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, A, a6-A)
	a = m.M
i:
	C = *I(p.Add(a, v(u(c))+16))
	if C == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+20)) = C
	a7 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, C, a7-C)
	a = m.M
j:
	t = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-40)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-44)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-52)), 0, 4))) = 0
	a8 = *I(p.Add(a, v(u(l0))+16))
	Fn17796(m, t+-36, a8, c+52)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(c))+120))
	bb = *I(p.Add(a, v(u(l0))+20))
	Fn17797(m, ba+-24, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ag = l2 - l1
	D = *I(p.Add(a, v(u(c))+120))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 1))) = b(aZ)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+-8)), 0, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4))) = au
	ah = 0
	d = D
	av = ah
	h = ah
	f = ah
k:
	ai = av + 1
	if ai&4095 != 0 {
		goto e
	}
	if i(u(ai)>>12) < ag {
		goto e
	}
	Fn17798(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b2 = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = c + 64
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if ad == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4))) = ad
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	Fn9018(m, ad, b3-ad)
	a = m.M
m:
	ae = *I(p.Add(a, v(u(s))+16))
	if ae == 0 {
		goto n
	}
	*I(p.Add(a, v(u(s))+20)) = ae
	b4 = *I(p.Add(a, v(u(s))+24))
	Fn9018(m, ae, b4-ae)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = c + 116
	aU = c + 64
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if x == 0 {
		goto o
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if x == aV {
		as = x
		aY = af
		goto p
	}
	aW = aV
q:
	ar = aW + -52
	Fn17799(m, ar)
	a = m.M
	if ar != x {
		aW = ar
		goto q
	}
	aX = *I(p.Add(a, u(aU)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	as = b5
	aY = aX
p:
	*I(p.Add(a, v(u(af))+4)) = x
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	Fn9018(m, as, b6-as)
	a = m.M
o:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	return 0
c:
	ab = *I(p.Add(a, v(u(c))+80))
	if ab == 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+84)) = ab
	bZ = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, ab, bZ-ab)
	a = m.M
r:
	*I(p.Add(a, v(u(c))+64)) = c + 116
	aP = c + 64
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if w == 0 {
		goto s
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if w == aQ {
		aq = w
		aT = ac
		goto t
	}
	aR = aQ
u:
	ap = aR + -52
	Fn17799(m, ap)
	a = m.M
	if ap != w {
		aR = ap
		goto u
	}
	aS = *I(p.Add(a, u(aP)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aq = b0
	aT = aS
t:
	*I(p.Add(a, v(u(ac))+4)) = w
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	Fn9018(m, aq, b1-aq)
	a = m.M
s:
	m.G0 = c + 128
	return ao & 1
h:
	a3 = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if y == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = y
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn9018(m, y, a4-y)
	a = m.M
v:
	z = *I(p.Add(a, v(u(c))+16))
	if z == 0 {
		goto w
	}
	*I(p.Add(a, v(u(c))+20)) = z
	a5 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, z, a5-z)
	a = m.M
w:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
x:
	if e&1 == 0 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 1))) = b(bV)
	*I(p.Add(a, v(u(X))+4)) = l1 + g
	*I(p.Add(a, u(X))) = l1
	aL = *I(p.Add(a, v(u(c))+84))
	an = *I(p.Add(a, v(u(c))+80))
	if aL == an {
		goto f
	}
	bW = base.I32_div_s(aL-an, i(12))
	Y = an
	aM = bW
	Z = X + 20
y:
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z+-8)), 0, 8))) = cg
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+8)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(bX)
	aN = 12
	aO = aM + -1
	if aO != 0 {
		Y = Y + aN
		aM = aO
		Z = Z + aN
		goto y
	}
f:
	aa = *I(p.Add(a, v(u(c))+92))
	if aa == 0 {
		ao = e
		goto c
	}
	*I(p.Add(a, v(u(c))+96)) = aa
	bY = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, aa, bY-aa)
	a = m.M
	ao = e
	goto c
e:
	r = d + -52
	E = d + -12
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aj == 0 {
		goto z
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	m.T0[bf].(func(*base.Module, i, i))(m, aj, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
z:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	switch bh + 1000 {
	case 0:
		goto A
	default:
	case 5, 6, 9:
		e = h
		g = f
		goto b
	case 7:
		goto B
	case 8:
		goto C
	}
	Fn17802(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto l
b:
	bU = *I(p.Add(a, v(u(c))+116))
	aK = *I(p.Add(a, v(u(c))+120))
	if bU != aK {
		d = aK
		av = ai
		h = e
		f = g
		goto k
	}
	goto x
D:
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ce
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))) = b(bH)
	aI = *I(p.Add(a, u(E)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 12, 4)))
	m.T0[bJ].(func(*base.Module, i, i, i))(m, aI, 1, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(c))+40))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	m.T0[bM].(func(*base.Module, i, i, i))(m, aJ, 0, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	Fn17794(m, c+116, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto d
	}
	V = *I(p.Add(a, v(u(c))+28))
	if V == 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+32)) = V
	bS = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, V, bS-V)
	a = m.M
E:
	W = *I(p.Add(a, v(u(c))+16))
	if W == 0 {
		e = h
		g = f
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = W
	bT = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, W, bT-W)
	a = m.M
	e = h
	g = f
	goto b
F:
	bE = *I(p.Add(a, v(u(c))+120))
	q = bE + -52
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if R == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4))) = R
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	Fn9018(m, R, bF-R)
	a = m.M
G:
	S = *I(p.Add(a, v(u(q))+16))
	if S == 0 {
		goto H
	}
	*I(p.Add(a, v(u(q))+20)) = S
	bG = *I(p.Add(a, v(u(q))+24))
	Fn9018(m, S, bG-S)
	a = m.M
H:
	*I(p.Add(a, v(u(c))+120)) = q
	e = h
	g = f
	goto b
B:
	bA = *I(p.Add(a, v(u(c))+120))
	o = bA + -52
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	if P == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4))) = P
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	Fn9018(m, P, bB-P)
	a = m.M
I:
	Q = *I(p.Add(a, v(u(o))+16))
	if Q == 0 {
		goto J
	}
	*I(p.Add(a, v(u(o))+20)) = Q
	bC = *I(p.Add(a, v(u(o))+24))
	Fn9018(m, Q, bC-Q)
	a = m.M
J:
	*I(p.Add(a, v(u(c))+120)) = o
	e = h
	g = f
	goto b
C:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(d+-44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(c))) = cc
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d+-36)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d+-32)), 0, 4)))
	bv = base.I32_div_s(aF-aE, i(12))
	Fn17800(m, c+16, aE, aF, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+36)) = 0
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
	Fn17801(m, c+28, aG, aH, (aH-aG)>>3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto K
	}
	goto D
A:
	if l4&32 == 0 {
		goto g
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d+-44)), 0, 4)))
	if bi != l1 {
		goto g
	}
	bj = *I(p.Add(a, v(u(c))+120))
	l = bj + -52
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if F == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = F
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	Fn9018(m, F, bk-F)
	a = m.M
L:
	G = *I(p.Add(a, v(u(l))+16))
	if G == 0 {
		goto M
	}
	*I(p.Add(a, v(u(l))+20)) = G
	bl = *I(p.Add(a, v(u(l))+24))
	Fn9018(m, G, bl-G)
	a = m.M
M:
	*I(p.Add(a, v(u(c))+120)) = l
	e = h
	g = f
	goto b
g:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+-44)), 0, 4)))
	if l4&4096 == 0 {
		ax = aw
		goto N
	}
	if aw != l2 {
		goto F
	}
	ax = l2
N:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d+-48)), 0, 4)))
	ay = ax - bm
	if h&base.B2i32(ay <= f) != 0 {
		ak = f
		goto O
	}
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+-44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = b8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(c))+64)) = b9
	if c+64 == r {
		goto P
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d+-36)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d+-32)), 0, 4)))
	bn = base.I32_div_s(aA-az, i(12))
	Fn18104(m, c+80, az, aA, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
	Fn18105(m, c+92, aB, aC, (aC-aB)>>3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
P:
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ca
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 1))) = b(bq)
	ak = ay
O:
	al = *I(p.Add(a, v(u(c))+120))
	if ak != ag {
		goto Q
	}
	am = *I(p.Add(a, v(u(c))+116))
	if am == al {
		goto R
	}
	aD = al
S:
	k = aD + -52
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	if H == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = H
	br = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	Fn9018(m, H, br-H)
	a = m.M
T:
	K = *I(p.Add(a, v(u(k))+16))
	if K == 0 {
		goto U
	}
	*I(p.Add(a, v(u(k))+20)) = K
	bs = *I(p.Add(a, v(u(k))+24))
	Fn9018(m, K, bs-K)
	a = m.M
U:
	if k != am {
		aD = k
		goto S
	}
R:
	*I(p.Add(a, v(u(c))+120)) = am
	e = 1
	g = ag
	goto b
Q:
	n = al + -52
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if L == 0 {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4))) = L
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	Fn9018(m, L, bt-L)
	a = m.M
V:
	N = *I(p.Add(a, v(u(n))+16))
	if N == 0 {
		goto W
	}
	*I(p.Add(a, v(u(n))+20)) = N
	bu = *I(p.Add(a, v(u(n))+24))
	Fn9018(m, N, bu-N)
	a = m.M
W:
	*I(p.Add(a, v(u(c))+120)) = n
	e = 1
	g = ak
	goto b
K:
	by = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if O == 0 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = O
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn9018(m, O, bz-O)
	a = m.M
X:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
d:
	bP = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if T == 0 {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = T
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn9018(m, T, bQ-T)
	a = m.M
Y:
	U = *I(p.Add(a, v(u(c))+16))
	if U == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+20)) = U
	bR = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, U, bR-U)
	a = m.M
Z:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
}
func Fn18888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, c, aR, b1, b2, F, b3, aq, aS, G, aT, aU, H, aV, ar, b4 i
	var as, b5, e, b6, b7, b8, h, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var ci, cj, aW, ck, cl, cm, cn, co, aX, aY, aZ, at, a0, au, k, cp i
	var cq, cr, cs, ct, cu, a1, cv, f, cw, cx, cy, cz, cA, cB, av, a2 i
	var cC, cD, cE, cF, aw, cG, cH, cI, cJ, cK, cL, cM, cN, a3, cO, ax i
	var a4, a5, X, ay, cP, Y, Z, cQ, cR, cS, a6, a7, a8, K, L, a9 i
	var ba, az, cT, t, cU, aa, l, aA, aB, cV, w, cW, ab, aC, n, aD i
	var x, bb, cX, aE, y, bc, cY, ac, aF, cZ, bd, be, N, bf, O, bg i
	var ad, ae, af, P, c0, bh, bi, c1, aG, bj, c2, bk, bl, c3, c4, ag i
	var bm, bn, c5, bo, bp, bq, c6, c7, c8, aH, c9, o, da, br, ah, bs i
	var db, bt, bu, dc, bv, bw, bx, aI, dd, g, by, Q, bz, bA, de, ai i
	var aj, df, dg, dh, bB, bC, bD, R, T, bE, bF, aJ, di, z, dj, ak i
	var q, aK, aL, dk, A, dl, al, aM, r, aN, C, bG, dm, aO, E, bH i
	var dn, am, aP, do, bI, bJ, U, bK, V, bL, an, ao, ap, W, dp, bM i
	var bN, dq, aQ, bO, dr, bP, bQ, bR, bS, ds, bT, bU, dt, bV, du, dv i
	var dw, dx, dy, s i
	var dz, dA, dB, dC, dD, dE, dF j
	var bW, dG, dH, dI, dJ, bX, dK, dL, bY, bZ d
	b0 = m.G0
	c = b0 - 176
	m.G0 = c
	aR = 1
	b1 = Fn18721(m, l0, l1, l2)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		s = aR
		goto c
	}
	F = Fn9646(m, c+56, 113420)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aq = l1 + 12
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if aS == 0 {
		goto h
	}
	G = aS
	aT = aq
u:
	aU = Fn28863(m, G, G+16, F)
	a = m.M
	if aU != 0 {
		goto v
	}
	H = G
w:
	if aU != 0 {
		goto x
	}
	aV = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G+aV)), 0, 4)))
	if ar != 0 {
		G = ar
		aT = H
		goto u
	}
	if H == aq {
		goto h
	}
	b4 = Fn28863(m, ar, F, H+16)
	a = m.M
	if b4 == 0 {
		as = H
		goto z
	}
h:
	as = aq
z:
	if as != l1+12 {
		goto A
	}
	e = 0
B:
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < b6 {
		goto C
	}
	b7 = *I(p.Add(a, u(F)))
	b8 = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
C:
	if e != 0 {
		goto D
	}
	h = Fn9646(m, c+56, 113420)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn18711(m, l2, h)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto E
	}
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < dw {
		goto b
	}
	dx = *I(p.Add(a, u(h)))
	dy = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, dx, dy&2147483647)
	a = m.M
b:
	s = 1
c:
	m.G0 = c + 176
	return s
a:
	return 0
v:
	H = aT
	goto w
x:
	aV = 4
	goto y
A:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 28, 4)))
	e = b5
	goto B
D:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 8, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, e)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 7 {
		goto F
	}
	Fn18714(m, l2, e, 16)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
E:
	cb = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < cc {
		goto G
	}
	cd = *I(p.Add(a, u(h)))
	ce = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto a
F:
	aW = l0 + 72
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cl = *I(p.Add(a, v(u(e))+8))
	cm = Fn18877(m, aW, (ck-cl)>>2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		s = aR
		goto c
	}
	co = *I(p.Add(a, v(u(e))+12))
	aX = *I(p.Add(a, v(u(e))+8))
	if co == aX {
		goto i
	}
	aY = c + 76
	aZ = c + 20
	at = c + 140
	a0 = aX
	au = 0
H:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(a0+au<<2)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, k)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 7 {
		goto I
	}
	Fn18714(m, l2, k, 16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
d:
	bT = *I(p.Add(a, v(u(l0))+80))
	if bT != 0 {
		goto J
	}
	bU = 0
	bX = *D(p.Add(a, v(u(l0))+16))
	if base.F64_eq(bX, d(1)) != 0 {
		s = bU
		goto c
	}
	if base.F64_eq(bX, d(0)) != 0 {
		s = bU
		goto c
	}
	Fn18709(m, l2, 33)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
j:
	if bS == aI+bx {
		goto d
	}
	Fn18714(m, l2, e, 29)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
K:
	g = aI
	by = bx + -64
L:
	Q = g + 64
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+76)), 0, 1))))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 1))))
	if bz != bA {
		goto M
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ai = 8
	aj = 9
	df = base.I32_div_s(de+ai, aj)
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	dh = base.I32_div_s(dg+ai, aj)
	bB = *I(p.Add(a, u(g)))
	bC = base.I32_div_s(bB+ai, aj)
	bD = 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	bE = *I(p.Add(a, u(Q)))
	bF = base.I32_div_s(bE+ai, aj)
	aJ = T + bF<<(uint(bD)%32)
	di = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if di != 0 {
		q = T
		aK = bF
		goto N
	}
	if bE < 1 {
		ak = T
		goto k
	}
	z = T + 4
O:
	if u(aJ) <= u(z) {
		ak = z
		goto k
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if dj == 0 {
		z = z + 4
		goto O
	}
	ak = z
k:
	q = ak
	aK = (aJ - ak) >> 2
N:
	aL = R + bC<<(uint(bD)%32)
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if dk != 0 {
		aM = bC
		r = R
		goto P
	}
	if bB < 1 {
		al = R
		goto l
	}
	A = R + 4
Q:
	if u(aL) <= u(A) {
		al = A
		goto l
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if dl == 0 {
		A = A + 4
		goto Q
	}
	al = A
l:
	aM = (aL - al) >> 2
	r = al
P:
	if aM <= aK {
		goto R
	}
	aQ = 1
m:
	bO = aQ
S:
	dr = i(*B(p.Add(a, v(u(Q))+12)))
	if dr == bO {
		goto T
	}
	bP = -1
U:
	bQ = bP
V:
	if 0 <= bQ {
		goto n
	}
W:
	bS = g + 64
	goto j
X:
	Fn18714(m, l2, f, 32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
i:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	bx = bw << 6
	aI = *I(p.Add(a, v(u(l0))+76))
	switch bw {
	case 0:
		bS = aI
		goto j
	case 1:
		goto d
	default:
		goto K
	}
Y:
	goto i
I:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	a1 = *I(p.Add(a, v(u(k))+8))
	if cu-a1 == 8 {
		goto Z
	}
	Fn18714(m, l2, k, 17)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
Z:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, f)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 4 {
		goto aa
	}
	Fn18714(m, l2, f, 16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto b
aa:
	cB = *I(p.Add(a, v(u(k))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = a2
	*I(p.Add(a, v(u(c))+136)) = at
	*I(p.Add(a, v(u(c))+128)) = 9
	*B(p.Add(a, v(u(c))+132)) = b(a2)
	*J(p.Add(a, v(u(c))+120)) = 1
	cC = Fn18727(m, l0, av, c+120, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto b
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(bW, d(0)) != 0 {
		goto ab
	}
	if base.F64_gt(bW, d(1)) == 0 {
		goto ac
	}
ab:
	Fn18714(m, l2, f, 25)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
ac:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cF == 0 {
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if aw == 0 {
		goto e
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 40, 4)))
	cI = m.T0[cH].(func(*base.Module, i, i) i)(m, aw, c+120)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto ad
	}
	cK = *I(p.Add(a, u(l2)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 8964, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 72, 4)))
	if cM != 3 {
		goto e
	}
ad:
	Fn18714(m, l2, av, 28)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
e:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a3 != 0 {
		goto ae
	}
	ag = 0
af:
	bm = c + 128
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = dA
	dB = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, u(c))) = dB
	base.MemoryCopy(m, aZ, at, i(36))
	dI = *D(p.Add(a, v(u(f))+8))
	bn = c + 64
	dC = *J(p.Add(a, u(bm)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = dC
	*I(p.Add(a, v(u(c))+16)) = aZ
	dD = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+56)) = dD
	base.MemoryCopy(m, aY, at, i(36))
	*D(p.Add(a, v(u(c))+112)) = dI
	*I(p.Add(a, v(u(c))+72)) = aY
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if ag != c5 {
		aH = ag
		goto ag
	}
	bo = ag << 1
	bp = 20
	if u(bp) < u(bo) {
		goto ah
	}
	bq = bp
ai:
	c6 = Fn18877(m, aW, bq)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto aj
	}
	c8 = *I(p.Add(a, v(u(l0))+80))
	aH = c8
ag:
	*I(p.Add(a, v(u(l0))+80)) = aH + 1
	c9 = *I(p.Add(a, v(u(l0))+76))
	o = c9 + aH<<6
	dE = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = dE
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4))) = da
	dF = *J(p.Add(a, u(bn)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = dF
	br = 20
	ah = br
ak:
	bs = 56
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c+bs+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+ah)), 0, 4))) = db
	bt = ah + 4
	if bt != bs {
		ah = bt
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = o + br
	dJ = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = dJ
aj:
	bu = au + 1
	dc = *I(p.Add(a, v(u(e))+12))
	bv = *I(p.Add(a, v(u(e))+8))
	if u(bu) < u((dc-bv)>>2) {
		a0 = bv
		au = bu
		goto H
	}
	goto Y
ae:
	cO = *I(p.Add(a, v(u(l0))+76))
	ax = cO + a3<<6
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+-52)), 0, 1))))
	a5 = i(*B(p.Add(a, v(u(c))+132)))
	if a4 != a5 {
		goto al
	}
	X = ax + -64
	ay = c + 120
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	Y = 8
	Z = 9
	cQ = base.I32_div_s(cP+Y, Z)
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	cS = base.I32_div_s(cR+Y, Z)
	a6 = *I(p.Add(a, u(ay)))
	a7 = base.I32_div_s(a6+Y, Z)
	a8 = 2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	a9 = *I(p.Add(a, u(X)))
	ba = base.I32_div_s(a9+Y, Z)
	az = L + ba<<(uint(a8)%32)
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if cT != 0 {
		l = L
		aA = ba
		goto am
	}
	if a9 < 1 {
		aa = L
		goto o
	}
	t = L + 4
an:
	if u(az) <= u(t) {
		aa = t
		goto o
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cU == 0 {
		t = t + 4
		goto an
	}
	aa = t
o:
	l = aa
	aA = (az - aa) >> 2
am:
	aB = K + a7<<(uint(a8)%32)
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if cV != 0 {
		aC = a7
		n = K
		goto ao
	}
	if a6 < 1 {
		ab = K
		goto p
	}
	w = K + 4
ap:
	if u(aB) <= u(w) {
		ab = w
		goto p
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cW == 0 {
		w = w + 4
		goto ap
	}
	ab = w
p:
	aC = (aB - ab) >> 2
	n = ab
ao:
	if aC <= aA {
		goto aq
	}
	aG = 1
q:
	bj = aG
ar:
	c2 = i(*B(p.Add(a, v(u(X))+12)))
	if c2 == bj {
		goto as
	}
	bk = -1
at:
	bl = bk
au:
	if 0 <= bl {
		goto r
	}
av:
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(ax+-8)), 0, 8)))
	dH = *D(p.Add(a, v(u(f))+8))
	if base.F64_gt(dG, dH) != 0 {
		goto X
	}
	c4 = *I(p.Add(a, v(u(l0))+80))
	ag = c4
	goto af
r:
	Fn18714(m, l2, av, 29)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
al:
	if u(a5) < u(a4) {
		goto av
	}
	goto r
aq:
	if aC != aA {
		goto s
	}
	aD = cS<<2 + -4
aw:
	x = az + aD
	bb = base.B2i32(u(x) < u(l))
	if u(x) < u(l) {
		goto ax
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if cX == 0 {
		aD = aD + -4
		goto aw
	}
ax:
	aE = cQ<<2 + -4
ay:
	y = aB + aE
	bc = base.B2i32(u(y) < u(n))
	if u(y) < u(n) {
		goto az
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if cY == 0 {
		aE = aE + -4
		goto ay
	}
az:
	if u(l) <= u(x) {
		goto aA
	}
	ad = l
	ae = n
	af = bb
	P = bc
f:
	if af != 0 {
		goto aB
	}
	if P != 0 {
		goto s
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bh = ad
	bi = c0
aC:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	aG = base.B2i32(c1 < bi)
	goto q
s:
	bj = 0
	goto ar
aB:
	if P != 0 {
		goto aD
	}
	aG = 1
	goto q
aA:
	if u(y) < u(n) {
		ad = l
		ae = n
		af = bb
		P = bc
		goto f
	}
	ac = l
	aF = n
aE:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if cZ != bd {
		bh = ac
		bi = bd
		goto aC
	}
	be = 4
	N = aF + be
	bf = base.B2i32(u(y) < u(N))
	O = ac + be
	bg = base.B2i32(u(x) < u(O))
	if u(x) < u(O) {
		ad = O
		ae = N
		af = bg
		P = bf
		goto f
	}
	if u(N) <= u(y) {
		ac = O
		aF = N
		goto aE
	}
	ad = O
	ae = N
	af = bg
	P = bf
	goto f
aD:
	bl = 0
	goto au
as:
	bk = 1
	goto at
ah:
	bq = bo
	goto ai
n:
	bR = by + -64
	if bR != 0 {
		g = Q
		by = bR
		goto L
	}
	goto d
M:
	if u(bA) < u(bz) {
		goto W
	}
	goto n
R:
	if aM != aK {
		goto t
	}
	aN = dh<<2 + -4
aF:
	C = aJ + aN
	bG = base.B2i32(u(C) < u(q))
	if u(C) < u(q) {
		goto aG
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if dm == 0 {
		aN = aN + -4
		goto aF
	}
aG:
	aO = df<<2 + -4
aH:
	E = aL + aO
	bH = base.B2i32(u(E) < u(r))
	if u(E) < u(r) {
		goto aI
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if dn == 0 {
		aO = aO + -4
		goto aH
	}
aI:
	if u(q) <= u(C) {
		goto aJ
	}
	an = q
	ao = r
	ap = bG
	W = bH
g:
	if ap != 0 {
		goto aK
	}
	if W != 0 {
		goto t
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bM = an
	bN = dp
aL:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	aQ = base.B2i32(dq < bN)
	goto m
t:
	bO = 0
	goto S
aK:
	if W != 0 {
		goto aM
	}
	aQ = 1
	goto m
aJ:
	if u(E) < u(r) {
		an = q
		ao = r
		ap = bG
		W = bH
		goto g
	}
	am = q
	aP = r
aN:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if do != bI {
		bM = am
		bN = bI
		goto aL
	}
	bJ = 4
	U = aP + bJ
	bK = base.B2i32(u(E) < u(U))
	V = am + bJ
	bL = base.B2i32(u(C) < u(V))
	if u(C) < u(V) {
		an = V
		ao = U
		ap = bL
		W = bK
		goto g
	}
	if u(U) <= u(E) {
		am = V
		aP = U
		goto aN
	}
	an = V
	ao = U
	ap = bL
	W = bK
	goto g
aM:
	bQ = 0
	goto V
T:
	bP = 1
	goto U
J:
	bV = 1
	du = *I(p.Add(a, v(u(l0))+76))
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(du+bT<<6+-8)), 0, 8)))
	dL = *D(p.Add(a, v(u(l0))+16))
	bY = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(dK, dL))), d(-1))
	bZ = d(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != bV {
		s = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	s = bV
	goto c
}
func Fn19381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, bB, x, bC, bD, bE, ax, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var ay, bO, r, S, az, bP, aA, bQ, bR, aB, bS, s, T, aC, bT, aD i
	var bU, bV, aE, bW, t, G, aF, bX, bY, aG, bZ, b0, A, V, b1, b2 i
	var b3, aH, b4, b5, C, W, b6, b7, b8, aI, b9, D, ca, cb, cc, aJ i
	var aK, cd, aL, ce, cf, aM, w, E, X, cg, aN, aO, ch, aP, aQ, aR i
	var aS, ci, aT, cj, aU, ck, q, Y, F, cl, aV, cm, aW, cn, co, aX i
	var cp, y, Z, cq, aY, cr, aZ, cs, aa, z, ct, cu, cv, d, cw, cx i
	var a0, ab, cy, cz, ac, cA, a1, ad, cB, e, cC, cD, a2, ae, cE, cF i
	var af, cG, a3, ag, cH, f, cI, cJ, a4, ah, cK, cL, ai, cM, a5, aj i
	var cN, g, cO, cP, a6, ak, cQ, cR, al, cS, a7, am, cT, k, cU, cV i
	var a8, an, cW, cX, ao, cY, a9, ap, cZ, l, c0, c1, ba, aq, c2, c3 i
	var ar, c4, bb, as, c5, n, c6, c7, bc, at, c8, c9, au, da, bd, av i
	var c i
	var be, db, bf, bg, dc, bh, bi, bj, bk, bl, dd, bm, de, aw, df, dg j
	var dh, K, bn, bo, di, dj, L, bp, bq, dk, dl, N, br, bs, dm, dn j
	var O, bt, bu, do, dp, P, bv, bw, dq, dr, Q, bx, by, ds, dt, R j
	var bz, bA j
	o = 0
	bB = m.G0
	x = bB - 32
	m.G0 = x
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = 0
	*I(p.Add(a, v(u(x))+12)) = o
	bC = Fn19382(m, l0, l2, l3, l4, x+16, x+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC != 0 {
		c = o
		goto a
	}
	if l4 == 0 {
		goto c
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ax = Fn9693(m, 168, bE, 9685386)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if ax == 0 {
		c = o
		goto a
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	bH = *I(p.Add(a, v(u(x))+16))
	bI = *I(p.Add(a, v(u(x))+12))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bK = Fn17389(m, ax, l1, l2, bG, bH, bI, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	c = bK
a:
	m.G0 = x + 32
	return c
b:
	return 0
c:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	switch bM {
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
	default:
		c = o
		goto a
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = Fn9693(m, 160, c5, 9685386)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	if n == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9941168
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = ds
	c7 = 12
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+c7)), 0, 8))) = dt
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4))) = 4
	bc = 15060140
	*I(p.Add(a, v(u(n))+44)) = bc
	at = 0
	*B(p.Add(a, v(u(n))+40)) = b(at)
	*I(p.Add(a, v(u(n))+36)) = at
	*I(p.Add(a, v(u(n))+32)) = bc
	*I(p.Add(a, v(u(n))+28)) = at
	R = 0
	*J(p.Add(a, v(u(n))+20)) = R
	*I(p.Add(a, u(n))) = 9948048
	c8 = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 98, 1))) = b(c8)
	c9 = 256
	*H(p.Add(a, v(u(n))+96)) = h(c9)
	*J(p.Add(a, v(u(n))+88)) = 4294967295
	*J(p.Add(a, v(u(n))+80)) = R
	au = 1
	*B(p.Add(a, v(u(n))+76)) = b(au)
	*J(p.Add(a, v(u(n))+68)) = R
	*B(p.Add(a, v(u(n))+64)) = b(au)
	*J(p.Add(a, v(u(n))+56)) = R
	da = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if da&4096 != 0 {
		goto u
	}
	bd = 3
v:
	*I(p.Add(a, v(u(n))+52)) = bd
	bz = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+104)), 0, 8))) = bz
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 99, 8))) = bz
	bA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 8))) = bA
	av = 1
	*I(p.Add(a, v(u(n))+136)) = av
	*B(p.Add(a, v(u(n))+132)) = b(av)
	*I(p.Add(a, v(u(n))+128)) = av
	*I(p.Add(a, v(u(n))+112)) = 0
	*I(p.Add(a, v(u(n))+120)) = l2
	*I(p.Add(a, u(n))) = 10887004
	*I(p.Add(a, v(u(n))+116)) = n + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 8))) = bA
	c = n
	goto a
t:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn9693(m, 160, cZ, 9685386)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	if l == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9941168
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = dq
	c1 = 12
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+c1)), 0, 8))) = dr
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4))) = 4
	ba = 15060140
	*I(p.Add(a, v(u(l))+44)) = ba
	aq = 0
	*B(p.Add(a, v(u(l))+40)) = b(aq)
	*I(p.Add(a, v(u(l))+36)) = aq
	*I(p.Add(a, v(u(l))+32)) = ba
	*I(p.Add(a, v(u(l))+28)) = aq
	Q = 0
	*J(p.Add(a, v(u(l))+20)) = Q
	*I(p.Add(a, u(l))) = 9948048
	c2 = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))) = b(c2)
	c3 = 256
	*H(p.Add(a, v(u(l))+96)) = h(c3)
	*J(p.Add(a, v(u(l))+88)) = 4294967295
	*J(p.Add(a, v(u(l))+80)) = Q
	ar = 1
	*B(p.Add(a, v(u(l))+76)) = b(ar)
	*J(p.Add(a, v(u(l))+68)) = Q
	*B(p.Add(a, v(u(l))+64)) = b(ar)
	*J(p.Add(a, v(u(l))+56)) = Q
	c4 = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if c4&4096 != 0 {
		goto w
	}
	bb = 3
x:
	*I(p.Add(a, v(u(l))+52)) = bb
	bx = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+104)), 0, 8))) = bx
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 99, 8))) = bx
	by = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 8))) = by
	as = 1
	*I(p.Add(a, v(u(l))+136)) = as
	*B(p.Add(a, v(u(l))+132)) = b(as)
	*I(p.Add(a, v(u(l))+128)) = as
	*I(p.Add(a, v(u(l))+112)) = 0
	*I(p.Add(a, v(u(l))+120)) = l2
	*I(p.Add(a, u(l))) = 10886216
	*I(p.Add(a, v(u(l))+116)) = l + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 8))) = by
	c = l
	goto a
s:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn9693(m, 160, cT, 9685386)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	if k == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 9941168
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = do
	cV = 12
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+cV)), 0, 8))) = dp
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4))) = 4
	a8 = 15060140
	*I(p.Add(a, v(u(k))+44)) = a8
	an = 0
	*B(p.Add(a, v(u(k))+40)) = b(an)
	*I(p.Add(a, v(u(k))+36)) = an
	*I(p.Add(a, v(u(k))+32)) = a8
	*I(p.Add(a, v(u(k))+28)) = an
	P = 0
	*J(p.Add(a, v(u(k))+20)) = P
	*I(p.Add(a, u(k))) = 9948048
	cW = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))) = b(cW)
	cX = 256
	*H(p.Add(a, v(u(k))+96)) = h(cX)
	*J(p.Add(a, v(u(k))+88)) = 4294967295
	*J(p.Add(a, v(u(k))+80)) = P
	ao = 1
	*B(p.Add(a, v(u(k))+76)) = b(ao)
	*J(p.Add(a, v(u(k))+68)) = P
	*B(p.Add(a, v(u(k))+64)) = b(ao)
	*J(p.Add(a, v(u(k))+56)) = P
	cY = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cY&4096 != 0 {
		goto y
	}
	a9 = 3
z:
	*I(p.Add(a, v(u(k))+52)) = a9
	bv = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k+104)), 0, 8))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 99, 8))) = bv
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 8))) = bw
	ap = 1
	*I(p.Add(a, v(u(k))+136)) = ap
	*B(p.Add(a, v(u(k))+132)) = b(ap)
	*I(p.Add(a, v(u(k))+128)) = ap
	*I(p.Add(a, v(u(k))+112)) = 0
	*I(p.Add(a, v(u(k))+120)) = l2
	*I(p.Add(a, u(k))) = 10885428
	*I(p.Add(a, v(u(k))+116)) = k + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(k+152)), 0, 8))) = bw
	c = k
	goto a
r:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = Fn9693(m, 160, cN, 9685386)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if g == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9941168
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = dm
	cP = 12
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+cP)), 0, 8))) = dn
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = 4
	a6 = 15060140
	*I(p.Add(a, v(u(g))+44)) = a6
	ak = 0
	*B(p.Add(a, v(u(g))+40)) = b(ak)
	*I(p.Add(a, v(u(g))+36)) = ak
	*I(p.Add(a, v(u(g))+32)) = a6
	*I(p.Add(a, v(u(g))+28)) = ak
	O = 0
	*J(p.Add(a, v(u(g))+20)) = O
	*I(p.Add(a, u(g))) = 9948048
	cQ = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))) = b(cQ)
	cR = 256
	*H(p.Add(a, v(u(g))+96)) = h(cR)
	*J(p.Add(a, v(u(g))+88)) = 4294967295
	*J(p.Add(a, v(u(g))+80)) = O
	al = 1
	*B(p.Add(a, v(u(g))+76)) = b(al)
	*J(p.Add(a, v(u(g))+68)) = O
	*B(p.Add(a, v(u(g))+64)) = b(al)
	*J(p.Add(a, v(u(g))+56)) = O
	cS = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cS&4096 != 0 {
		goto A
	}
	a7 = 3
B:
	*I(p.Add(a, v(u(g))+52)) = a7
	bt = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 8))) = bt
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 99, 8))) = bt
	bu = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 8))) = bu
	am = 1
	*I(p.Add(a, v(u(g))+136)) = am
	*B(p.Add(a, v(u(g))+132)) = b(am)
	*I(p.Add(a, v(u(g))+128)) = am
	*I(p.Add(a, v(u(g))+112)) = 0
	*I(p.Add(a, v(u(g))+120)) = l2
	*I(p.Add(a, u(g))) = 10884644
	*I(p.Add(a, v(u(g))+116)) = g + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 8))) = bu
	c = g
	goto a
q:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = Fn9693(m, 160, cH, 9685386)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if f == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9941168
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = dk
	cJ = 12
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+cJ)), 0, 8))) = dl
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4))) = 4
	a4 = 15060140
	*I(p.Add(a, v(u(f))+44)) = a4
	ah = 0
	*B(p.Add(a, v(u(f))+40)) = b(ah)
	*I(p.Add(a, v(u(f))+36)) = ah
	*I(p.Add(a, v(u(f))+32)) = a4
	*I(p.Add(a, v(u(f))+28)) = ah
	N = 0
	*J(p.Add(a, v(u(f))+20)) = N
	*I(p.Add(a, u(f))) = 9948048
	cK = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(cK)
	cL = 256
	*H(p.Add(a, v(u(f))+96)) = h(cL)
	*J(p.Add(a, v(u(f))+88)) = 4294967295
	*J(p.Add(a, v(u(f))+80)) = N
	ai = 1
	*B(p.Add(a, v(u(f))+76)) = b(ai)
	*J(p.Add(a, v(u(f))+68)) = N
	*B(p.Add(a, v(u(f))+64)) = b(ai)
	*J(p.Add(a, v(u(f))+56)) = N
	cM = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cM&4096 != 0 {
		goto C
	}
	a5 = 3
D:
	*I(p.Add(a, v(u(f))+52)) = a5
	br = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 8))) = br
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 99, 8))) = br
	bs = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8))) = bs
	aj = 1
	*I(p.Add(a, v(u(f))+136)) = aj
	*B(p.Add(a, v(u(f))+132)) = b(aj)
	*I(p.Add(a, v(u(f))+128)) = aj
	*I(p.Add(a, v(u(f))+112)) = 0
	*I(p.Add(a, v(u(f))+120)) = l2
	*I(p.Add(a, u(f))) = 10883864
	*I(p.Add(a, v(u(f))+116)) = f + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = bs
	c = f
	goto a
p:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = Fn9693(m, 160, cB, 9685386)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if e == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9941168
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = di
	cD = 12
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+cD)), 0, 8))) = dj
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	a2 = 15060140
	*I(p.Add(a, v(u(e))+44)) = a2
	ae = 0
	*B(p.Add(a, v(u(e))+40)) = b(ae)
	*I(p.Add(a, v(u(e))+36)) = ae
	*I(p.Add(a, v(u(e))+32)) = a2
	*I(p.Add(a, v(u(e))+28)) = ae
	L = 0
	*J(p.Add(a, v(u(e))+20)) = L
	*I(p.Add(a, u(e))) = 9948048
	cE = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(cE)
	cF = 256
	*H(p.Add(a, v(u(e))+96)) = h(cF)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = L
	af = 1
	*B(p.Add(a, v(u(e))+76)) = b(af)
	*J(p.Add(a, v(u(e))+68)) = L
	*B(p.Add(a, v(u(e))+64)) = b(af)
	*J(p.Add(a, v(u(e))+56)) = L
	cG = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cG&4096 != 0 {
		goto E
	}
	a3 = 3
F:
	*I(p.Add(a, v(u(e))+52)) = a3
	bp = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = bp
	bq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = bq
	ag = 1
	*I(p.Add(a, v(u(e))+136)) = ag
	*B(p.Add(a, v(u(e))+132)) = b(ag)
	*I(p.Add(a, v(u(e))+128)) = ag
	*I(p.Add(a, v(u(e))+112)) = 0
	*I(p.Add(a, v(u(e))+120)) = l2
	*I(p.Add(a, u(e))) = 10883080
	*I(p.Add(a, v(u(e))+116)) = e + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = bq
	c = e
	goto a
o:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn9693(m, 160, cv, 9685386)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if d == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = dg
	cx = 12
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+cx)), 0, 8))) = dh
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	a0 = 15060140
	*I(p.Add(a, v(u(d))+44)) = a0
	ab = 0
	*B(p.Add(a, v(u(d))+40)) = b(ab)
	*I(p.Add(a, v(u(d))+36)) = ab
	*I(p.Add(a, v(u(d))+32)) = a0
	*I(p.Add(a, v(u(d))+28)) = ab
	K = 0
	*J(p.Add(a, v(u(d))+20)) = K
	*I(p.Add(a, u(d))) = 9948048
	cy = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(cy)
	cz = 256
	*H(p.Add(a, v(u(d))+96)) = h(cz)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = K
	ac = 1
	*B(p.Add(a, v(u(d))+76)) = b(ac)
	*J(p.Add(a, v(u(d))+68)) = K
	*B(p.Add(a, v(u(d))+64)) = b(ac)
	*J(p.Add(a, v(u(d))+56)) = K
	cA = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cA&4096 != 0 {
		goto G
	}
	a1 = 3
H:
	*I(p.Add(a, v(u(d))+52)) = a1
	bn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = bn
	bo = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = bo
	ad = 1
	*I(p.Add(a, v(u(d))+136)) = ad
	*B(p.Add(a, v(u(d))+132)) = b(ad)
	*I(p.Add(a, v(u(d))+128)) = ad
	*I(p.Add(a, v(u(d))+112)) = 0
	*I(p.Add(a, v(u(d))+120)) = l2
	*I(p.Add(a, u(d))) = 10882300
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = bo
	c = d
	goto a
n:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aZ = Fn9693(m, 160, cr, 9685386)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if aZ == 0 {
		c = o
		goto a
	}
	aa = 1
	z = Fn12992(m, aZ, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 8))) = 0
	*I(p.Add(a, v(u(z))+136)) = aa
	*B(p.Add(a, v(u(z))+132)) = b(aa)
	*I(p.Add(a, v(u(z))+128)) = aa
	*I(p.Add(a, v(u(z))+112)) = 0
	*I(p.Add(a, v(u(z))+120)) = l2
	ct = 31
	*B(p.Add(a, v(u(z))+104)) = b(ct)
	cu = 5
	*B(p.Add(a, v(u(z))+98)) = b(cu)
	*I(p.Add(a, u(z))) = 9913568
	*I(p.Add(a, v(u(z))+80)) = 23
	*J(p.Add(a, v(u(z))+48)) = 4294967301
	*I(p.Add(a, v(u(z))+44)) = 15078284
	*I(p.Add(a, v(u(z))+116)) = z + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(z+152)), 0, 8))) = 0
	c = z
	goto a
m:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aX = Fn9693(m, 160, co, 9685386)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if aX == 0 {
		c = o
		goto a
	}
	df = *J(p.Add(a, v(u(x))+16))
	y = Fn12992(m, aX, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 8))) = 0
	Z = 1
	*I(p.Add(a, v(u(y))+136)) = Z
	*B(p.Add(a, v(u(y))+132)) = b(Z)
	*I(p.Add(a, v(u(y))+128)) = Z
	*I(p.Add(a, v(u(y))+112)) = 0
	*I(p.Add(a, v(u(y))+120)) = l2
	cq = 31
	*B(p.Add(a, v(u(y))+104)) = b(cq)
	if 24 < df {
		goto I
	}
	aY = 4
J:
	*B(p.Add(a, v(u(y))+98)) = b(aY)
	*I(p.Add(a, u(y))) = 9913568
	*I(p.Add(a, v(u(y))+80)) = 23
	*J(p.Add(a, v(u(y))+48)) = 4294967301
	*I(p.Add(a, v(u(y))+44)) = 15078284
	*I(p.Add(a, v(u(y))+116)) = y + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(y+152)), 0, 8))) = 0
	c = y
	goto a
l:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aV = Fn9693(m, 944, cl, 9685386)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if aV == 0 {
		c = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4))) = l2
	aW = Fn19389(m, aV, l0, l1, x+28)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = 10016464
	c = aW
	goto a
j:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if aS != 0 {
		aT = aS
		goto K
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1752, 4)))
	aT = ci
K:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aU = Fn9693(m, 216, cj, 9685386)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if aU == 0 {
		c = o
		goto a
	}
	de = *J(p.Add(a, v(u(x))+16))
	q = Fn12992(m, aU, l1)
	a = m.M
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 8))) = aw
	Y = 1
	*I(p.Add(a, v(u(q))+136)) = Y
	*B(p.Add(a, v(u(q))+132)) = b(Y)
	*I(p.Add(a, v(u(q))+128)) = Y
	F = 0
	*I(p.Add(a, v(u(q))+112)) = F
	*I(p.Add(a, v(u(q))+120)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 200, 8))) = -1
	*B(p.Add(a, v(u(q))+192)) = b(F)
	*B(p.Add(a, v(u(q))+188)) = b(F)
	*I(p.Add(a, v(u(q))+184)) = F
	*I(p.Add(a, v(u(q))+180)) = 15060140
	*I(p.Add(a, v(u(q))+176)) = F
	*J(p.Add(a, v(u(q))+168)) = aw
	*I(p.Add(a, v(u(q))+164)) = aT
	*B(p.Add(a, v(u(q))+160)) = b(F)
	*I(p.Add(a, u(q))) = 10105944
	*I(p.Add(a, v(u(q))+116)) = q + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(q+152)), 0, 8))) = aw
	*J(p.Add(a, v(u(q))+200)) = de
	*I(p.Add(a, u(q))) = 10077188
	c = q
	goto a
k:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aL = Fn9693(m, 160, cd, 9685386)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	if aL == 0 {
		c = o
		goto a
	}
	cf = *I(p.Add(a, v(u(x))+16))
	aM = *I(p.Add(a, v(u(x))+12))
	bl = 0
	w = Fn12992(m, aL, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 8))) = bl
	E = 1
	*I(p.Add(a, v(u(w))+136)) = E
	*B(p.Add(a, v(u(w))+132)) = b(E)
	*I(p.Add(a, v(u(w))+128)) = E
	X = 0
	*I(p.Add(a, v(u(w))+112)) = X
	*I(p.Add(a, v(u(w))+120)) = l2
	cg = 246
	*B(p.Add(a, v(u(w))+98)) = b(cg)
	*I(p.Add(a, u(w))) = 9915048
	*B(p.Add(a, v(u(w))+104)) = b(aM)
	*J(p.Add(a, v(u(w))+48)) = 4294967301
	*I(p.Add(a, v(u(w))+44)) = 15078284
	*I(p.Add(a, v(u(w))+116)) = w + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(w+152)), 0, 8))) = bl
	aN = 255
	aO = cf & aN
	ch = i(*B(p.Add(a, v(u(w))+107)))
	aP = aO + base.B2i32(aM&aN != X) + base.B2i32(aO != X)&(ch^E)
	if u(E) < u(aP) {
		goto L
	}
	aQ = E
M:
	dd = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	bm = base.I64_extend_i32_u(aQ) * dd
	if base.I32_wrap_i64(j(v(bm)>>32)) != 0 {
		goto N
	}
	aR = base.I32_wrap_i64(bm)
O:
	*I(p.Add(a, v(u(w))+80)) = aR
	c = w
	goto a
i:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aI = Fn9693(m, 160, b8, 9685386)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if aI == 0 {
		c = o
		goto a
	}
	D = Fn19383(m, aI, l1, l2)
	a = m.M
	ca = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 98, 1))) = b(ca)
	*I(p.Add(a, u(D))) = 9793008
	cb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 104, 1))) = b(cb)
	*J(p.Add(a, v(u(D))+48)) = 4294967301
	*I(p.Add(a, v(u(D))+44)) = 15078284
	cc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 107, 1))) = b(cc)
	aJ = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	if 1073741823 < u(aJ) {
		goto P
	}
	aK = aJ << 2
Q:
	*I(p.Add(a, v(u(D))+80)) = aK
	c = D
	goto a
h:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aH = Fn9693(m, 168, b3, 9685386)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if aH == 0 {
		c = o
		goto a
	}
	b5 = i(*B(p.Add(a, v(u(x))+12)))
	C = Fn12992(m, aH, l1)
	a = m.M
	bk = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 8))) = bk
	W = 1
	*I(p.Add(a, v(u(C))+136)) = W
	*B(p.Add(a, v(u(C))+132)) = b(W)
	*I(p.Add(a, v(u(C))+128)) = W
	*I(p.Add(a, v(u(C))+112)) = 0
	*I(p.Add(a, v(u(C))+120)) = l2
	b6 = 12
	*B(p.Add(a, v(u(C))+98)) = b(b6)
	*I(p.Add(a, u(C))) = 9820644
	b7 = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 160, 2))) = h(b7)
	*B(p.Add(a, v(u(C))+104)) = b(b5)
	*I(p.Add(a, v(u(C))+116)) = C + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(C+152)), 0, 8))) = bk
	c = C
	goto a
g:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aG = Fn9693(m, 168, bY, 9685386)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if aG == 0 {
		c = o
		goto a
	}
	b0 = i(*B(p.Add(a, v(u(x))+12)))
	A = Fn12992(m, aG, l1)
	a = m.M
	bj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 8))) = bj
	V = 1
	*I(p.Add(a, v(u(A))+136)) = V
	*B(p.Add(a, v(u(A))+132)) = b(V)
	*I(p.Add(a, v(u(A))+128)) = V
	*I(p.Add(a, v(u(A))+112)) = 0
	*I(p.Add(a, v(u(A))+120)) = l2
	b1 = 11
	*B(p.Add(a, v(u(A))+98)) = b(b1)
	*I(p.Add(a, u(A))) = 9822124
	b2 = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 2))) = h(b2)
	*B(p.Add(a, v(u(A))+104)) = b(b0)
	*I(p.Add(a, v(u(A))+116)) = A + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(A+152)), 0, 8))) = bj
	c = A
	goto a
f:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aE = Fn9693(m, 168, bV, 9685386)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if aE == 0 {
		c = o
		goto a
	}
	t = Fn12992(m, aE, l1)
	a = m.M
	bi = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 8))) = bi
	G = 1
	*I(p.Add(a, v(u(t))+136)) = G
	*B(p.Add(a, v(u(t))+132)) = b(G)
	*I(p.Add(a, v(u(t))+128)) = G
	*I(p.Add(a, v(u(t))+112)) = 0
	*I(p.Add(a, v(u(t))+120)) = l2
	aF = 10
	*B(p.Add(a, v(u(t))+98)) = b(aF)
	*J(p.Add(a, v(u(t))+48)) = 4294967301
	*I(p.Add(a, v(u(t))+44)) = 15078284
	*I(p.Add(a, v(u(t))+80)) = aF
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 1))) = b(G)
	*I(p.Add(a, u(t))) = 9821384
	bX = 256
	*H(p.Add(a, v(u(t))+104)) = h(bX)
	*I(p.Add(a, v(u(t))+116)) = t + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(t+152)), 0, 8))) = bi
	c = t
	goto a
e:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = Fn9693(m, 160, bR, 9685386)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if aB == 0 {
		c = o
		goto a
	}
	bg = 0
	s = Fn12992(m, aB, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 8))) = bg
	T = 1
	*I(p.Add(a, v(u(s))+136)) = T
	*B(p.Add(a, v(u(s))+132)) = b(T)
	*I(p.Add(a, v(u(s))+128)) = T
	aC = 0
	*I(p.Add(a, v(u(s))+112)) = aC
	*I(p.Add(a, v(u(s))+120)) = l2
	bT = 8
	*B(p.Add(a, v(u(s))+98)) = b(bT)
	*I(p.Add(a, u(s))) = 9918340
	*B(p.Add(a, v(u(s))+104)) = b(aC)
	*J(p.Add(a, v(u(s))+48)) = 4294967301
	*I(p.Add(a, v(u(s))+44)) = 15078284
	*I(p.Add(a, v(u(s))+116)) = s + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(s+152)), 0, 8))) = bg
	dc = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	bh = dc * 21
	if base.I32_wrap_i64(j(v(bh)>>32)) != 0 {
		goto R
	}
	aD = base.I32_wrap_i64(bh)
S:
	*I(p.Add(a, v(u(s))+80)) = aD
	bU = 1
	*B(p.Add(a, v(u(s))+107)) = b(bU)
	*I(p.Add(a, u(s))) = 9835088
	c = s
	goto a
d:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ay = Fn9693(m, 160, bN, 9685386)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if ay == 0 {
		c = o
		goto a
	}
	be = 0
	r = Fn12992(m, ay, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 8))) = be
	S = 1
	*I(p.Add(a, v(u(r))+136)) = S
	*B(p.Add(a, v(u(r))+132)) = b(S)
	*I(p.Add(a, v(u(r))+128)) = S
	az = 0
	*I(p.Add(a, v(u(r))+112)) = az
	*I(p.Add(a, v(u(r))+120)) = l2
	bP = 8
	*B(p.Add(a, v(u(r))+98)) = b(bP)
	*I(p.Add(a, u(r))) = 9918340
	*B(p.Add(a, v(u(r))+104)) = b(az)
	*J(p.Add(a, v(u(r))+48)) = 4294967301
	*I(p.Add(a, v(u(r))+44)) = 15078284
	*I(p.Add(a, v(u(r))+116)) = r + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(r+152)), 0, 8))) = be
	db = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	bf = db * 21
	if base.I32_wrap_i64(j(v(bf)>>32)) != 0 {
		goto T
	}
	aA = base.I32_wrap_i64(bf)
U:
	*I(p.Add(a, v(u(r))+80)) = aA
	bQ = 0
	*B(p.Add(a, v(u(r))+107)) = b(bQ)
	*I(p.Add(a, u(r))) = 9834312
	c = r
	goto a
T:
	aA = -1
	goto U
R:
	aD = -1
	goto S
P:
	aK = -1
	goto Q
L:
	aQ = aP
	goto M
N:
	aR = -1
	goto O
I:
	aY = 5
	goto J
G:
	a1 = ac
	goto H
E:
	a3 = af
	goto F
C:
	a5 = ai
	goto D
A:
	a7 = al
	goto B
y:
	a9 = ao
	goto z
w:
	bb = ar
	goto x
u:
	bd = au
	goto v
}
func Fn20795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, f, e, aO, Y, c, aP, aQ, aR, n, Z, aa, aS, aT, ab, d i
	var aU, ac, o, z, A, aV, ad, ae, af, aW, aX, l, ag, aY, aZ, a0 i
	var C, ah, a1, s, a2, a3, a4, D, ai, a5, t, a6, a7, a8, aj, ak i
	var a9, ba, bb, bc, bd, h, al, be, bf, bg, bh, bi, bj, am, bk, bl i
	var q, bm, bn, bo, E, F, G, bp, bq, br, an, bs, bt, ao, bu, bv i
	var w, bw, H, bx, by, K, L, x, ap, N, bz, aq, bA, ar, as, bB i
	var bC, bD, at, bE, bF, bG, au, bH, bI, bJ, bK, bL, bM, bN, bO, bP i
	var av, bQ, bR, aw, bS, bT, bU, y, bV, O, bW, bX, bY, g, r, P i
	var ax, bZ, b0, Q, R, ay, b1, S, b2, az, aA, aB, aC, aD, b3, aE i
	var b4, T, U, aF, b5, b6, V, W, aG, b7, X, b8, aH, aI, aJ, aK i
	var aL, b9, aM, ca i
	var cb, cc j
	_, _ = bL, bO
	aN = m.G0
	f = aN - 128
	m.G0 = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	Y = 0
	c = Fn20689(m, f+80, l1, aO, Y, Y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	n = 0
	Z = 1
	aa = Fn26118(m, aQ, l1, aR, n, Z, 11, Z, n, n, n, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	if aa == 0 {
		T = 0
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 572, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4))) = l0 + 248
	aT = *I(p.Add(a, v(u(c))+12))
	ab = 0
	d = Fn20689(m, f+20, l1, aT, ab, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	ac = *I(p.Add(a, v(u(l1))+1024))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 524, 4)))
	z = i(*B(p.Add(a, v(u(l0))+216)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4))) = z
	A = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = ac + 528
	*I(p.Add(a, v(u(d))+48)) = o
	aV = i(*B(p.Add(a, v(u(l0))+217)))
	if aV != 1 {
		ae = z
		goto n
	}
	ad = z | 2
	*I(p.Add(a, v(u(o))+156)) = ad
	ae = ad
n:
	*J(p.Add(a, v(u(e))+100)) = 0
	*I(p.Add(a, v(u(o))+4)) = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if af == 0 {
		goto o
	}
	*I(p.Add(a, v(u(o))+156)) = ae | 4
	aW = *I(p.Add(a, v(u(e))+8))
	aX = *I(p.Add(a, v(u(c))+12))
	l = 0
	ag = Fn26118(m, aX, l1, af, l, l, 2, 3, l, l, l, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 544, 4))) = 1
	aZ = *I(p.Add(a, v(u(c))+12))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	E = aZ
	F = a0
i:
	*I(p.Add(a, v(u(e))+76)) = E
	G = *I(p.Add(a, v(u(d))+48))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 113, 1))))
	if bp&16 == 0 {
		goto j
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	if bq != 0 {
		goto j
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 1))))
	if br&1 == 0 {
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1728, 4)))
	if an != 0 {
		w = an
		goto e
	}
	bs = Fn26320(m, l1, 17710120)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	w = bs
e:
	bw = *I(p.Add(a, v(u(d))+48))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 144, 4))) = H
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 52, 4)))
	K = 1266
	L = 0
	x = -40
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[5]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[6]))), 0, 4)))
	if K < N {
		goto k
	}
	if ap+N <= K {
		goto k
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	aq = 2
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+(K-N)<<(uint(aq)%32)+L<<(uint(aq)%32))), 0, 4)))
	as = bA
r:
	if H != 0 {
		goto s
	}
	au = 842672
t:
	bH = *I(p.Add(a, v(u(l0))+220))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = bI
	*I(p.Add(a, u(f))) = au
	Fn25222(m, l1, 1, 1266, as, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
j:
	av = *I(p.Add(a, v(u(e))+8))
	bQ = *I(p.Add(a, v(u(e))+524))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 536, 4))) = 2 - bR&1
	aw = *I(p.Add(a, v(u(e))+68))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 4)))
	bT = *I(p.Add(a, v(u(aw))+36))
	if bS != bT {
		goto u
	}
	*J(p.Add(a, v(u(av))+436)) = 2
u:
	bU = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 1048, 4))) = A
	y = *I(p.Add(a, v(u(l1))+12))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	O = *I(p.Add(a, v(u(y))+4))
	if u(bV-O) < 24 {
		goto v
	}
	*I(p.Add(a, v(u(y))+4)) = O + 24
	g = O
w:
	if g == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = A
	*I(p.Add(a, v(u(g))+12)) = 0
	*J(p.Add(a, v(u(g))+4)) = 281474976710656
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = F
	*I(p.Add(a, u(g))) = 10738744
	r = g
f:
	P = *I(p.Add(a, v(u(d))+20))
	ax = *I(p.Add(a, v(u(d))+24))
	if P == ax {
		goto x
	}
	bZ = *I(p.Add(a, v(u(d))+16))
	b0 = *I(p.Add(a, v(u(d))+36))
	Q = P * 40
	R = P
y:
	ay = base.I32_div_u_s(R, i(25))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+b0<<2+ay<<2)), 0, 4)))
	S = b1 + (Q - ay*1000)
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(S+16)), 0, 4)))
	az = 1
	aA = i(u(b2) >> (uint(az) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(S+12)), 0, 4))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 4))) = aA
	aB = R + az
	if ax != aB {
		Q = Q + 40
		R = aB
		goto y
	}
x:
	aC = *I(p.Add(a, u(d)))
	aD = 0
	*I(p.Add(a, u(d))) = aD
	b3 = *I(p.Add(a, v(u(d))+28))
	aE = i(u(b3) >> 1)
	*I(p.Add(a, v(u(d))+24)) = aE
	*I(p.Add(a, v(u(d))+20)) = aE
	if aC == aD {
		T = r
		goto h
	}
	Fn20692(m, d, aC)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	T = r
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if U == aF {
		goto z
	}
	b5 = *I(p.Add(a, v(u(c))+16))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	V = U * 40
	W = U
A:
	aG = base.I32_div_u_s(W, i(25))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b5+b6<<2+aG<<2)), 0, 4)))
	X = b7 + (V - aG*1000)
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(X+16)), 0, 4)))
	aH = 1
	aI = i(u(b8) >> (uint(aH) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(X+12)), 0, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(X+8)), 0, 4))) = aI
	aJ = W + aH
	if aF != aJ {
		V = V + 40
		W = aJ
		goto A
	}
z:
	aK = *I(p.Add(a, u(c)))
	aL = 0
	*I(p.Add(a, u(c))) = aL
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aM = i(u(b9) >> 1)
	*I(p.Add(a, v(u(c))+24)) = aM
	*I(p.Add(a, v(u(c))+20)) = aM
	if aK == aL {
		goto B
	}
	Fn20692(m, c, aK)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
B:
	m.G0 = f + 128
	return T
c:
	r = 0
	goto f
d:
	bN = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bO = Fn20728(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
b:
	return 0
a:
	bK = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bL = Fn20728(m, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto d
	}
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto d
o:
	C = *I(p.Add(a, v(u(l0))+224))
	if C == 0 {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	s = ah
C:
	if s == ah+a1<<2 {
		goto l
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a3 = Fn20765(m, a2, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto c
	}
	s = s + 4
	goto C
l:
	D = *I(p.Add(a, v(u(l0))+228))
	if D == 0 {
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	t = ai
D:
	if t == ai+a5<<2 {
		goto m
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a7 = Fn20765(m, a6, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto c
	}
	t = t + 4
	goto D
m:
	aj = *I(p.Add(a, v(u(l0))+232))
	if aj == 0 {
		goto E
	}
	ak = *I(p.Add(a, v(u(e))+12))
	a9 = Fn10178(m, aj, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(e))+12)) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 0
	bb = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(e))+324)) = bb + 56
E:
	bc = *I(p.Add(a, v(u(l0))+236))
	switch bc {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
g:
	h = *I(p.Add(a, v(u(c))+12))
	al = *I(p.Add(a, v(u(l0))+240))
	if al != 0 {
		goto I
	}
	E = h
	F = 0
	goto i
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 972, 4))) = 0
	goto g
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 972, 4))) = 1
	goto g
G:
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1042, 1))) = b(bd)
	goto g
I:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 4)))
	*I(p.Add(a, v(u(h))+136)) = h + 132
	bf = *I(p.Add(a, v(u(h))+132))
	bg = *I(p.Add(a, v(u(h))+128))
	*J(p.Add(a, v(u(h))+128)) = 0
	bh = *I(p.Add(a, v(u(e))+8))
	bi = Fn10178(m, al, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = 0
	if bi != 0 {
		r = am
		goto f
	}
	bk = Fn20694(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		r = am
		goto f
	}
	q = *I(p.Add(a, v(u(c))+12))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = bm
	*I(p.Add(a, v(u(q))+132)) = bf
	bn = *I(p.Add(a, v(u(q))+128))
	*I(p.Add(a, v(u(q))+128)) = bn + bg
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	E = q
	F = bo
	goto i
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1724, 4)))
	if ao != 0 {
		w = ao
		goto e
	}
	bu = Fn26320(m, l1, 17710116)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	w = bu
	goto e
J:
	as = 433701
	goto r
k:
	ar = x + 4
	if ar != 0 {
		L = ap + L
		x = ar
		goto q
	}
	goto J
s:
	bB = 0
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	bD = *I(p.Add(a, k[7]))
	if bD < bB {
		goto K
	}
	at = 17821000
L:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(at+bE<<2)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	au = bG
	goto t
K:
	at = bC
	goto L
v:
	bW = Fn52150(m, y, 24)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		g = bW
		goto w
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, aK, c, E, n, T, aL, aM, t, V, w, aN, F, W, X, aO i
	var aP, f, aQ, aR, aS, l, Y, Z, aT, x, q, aa, ab, ac, aU, aV i
	var aW, aX, y, aY, aZ, a0, a1, a2, ad, a3, ae, a4, a5, a6, a7, af i
	var G, a8, a9, r, ba, bb, g, ag, bc, bd, be, ah, bf, ai, bg, bh i
	var bi, bj, z, bk, bl, K, bm, aj, ak, L, al, am, bn, N, bo, A i
	var C, O, an, ao, ap, aq, ar, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, as, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, bQ, bR, at, bS, bT, bU, bV, d, au, D, s, bW, P i
	var av, bX, aw, bY, bZ, ax, b0, ay, az, aA, Q, b1, aB, b2, b3, b4 i
	var b5, aC, aD, b6, b7, b8, b9, ca, o, aE, aF, aG, aH, cb, aI, R i
	var aJ i
	var e, cc j
	_, _, _, _, _, _, _, _, _ = a5, a9, bh, bj, bu, bZ, b3, b5, b9
	S = 0
	aK = m.G0
	c = aK - 3104
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 1))) = b(S)
	*I(p.Add(a, v(u(c))+1360)) = S
	*J(p.Add(a, v(u(c))+1352)) = 0
	base.MemoryFill(m, c+1264, i(0), i(84))
	base.MemoryFill(m, c+1368, i(0), i(84))
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2988, 4))) = E
	*H(p.Add(a, v(u(c))+1468)) = h(E)
	*I(p.Add(a, v(u(c))+1464)) = E
	*J(p.Add(a, v(u(c))+1456)) = -1
	base.MemoryFill(m, c+1472, i(0), i(1514))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3016)), 0, 1))) = b(n)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3036)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3044)), 0, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3056)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3061)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3080)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3088)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3096)), 0, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3008, 8))) = e
	*J(p.Add(a, v(u(c))+3000)) = 2199023256064
	T = 18399584
	*I(p.Add(a, v(u(c))+2996)) = T
	*I(p.Add(a, v(u(c))+2992)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3024, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3028, 8))) = e
	*I(p.Add(a, v(u(c))+3020)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3048, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3072, 8))) = e
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = l0
	*I(p.Add(a, v(u(c))+56)) = n
	*J(p.Add(a, v(u(c))+48)) = 8942153446272
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4)))
	*I(p.Add(a, v(u(c))+44)) = aL
	aM = *I(p.Add(a, v(u(l0))+860))
	*I(p.Add(a, v(u(c))+40)) = aM
	t = 860
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 4)))
	if V != 0 {
		goto k
	}
	if t != 876 {
		t = t + 8
		goto j
	}
k:
	w = 0
	*B(p.Add(a, v(u(c))+61)) = b(w)
	*B(p.Add(a, v(u(c))+60)) = b(base.B2i32(V != w))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if aN&1 == w {
		o = w
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if F != 0 {
		g = F
		goto l
	}
	W = l0 + 776
	X = 0
	Fn15023(m, W, X, X)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15023(m, W, 1, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = l1 + 648
	aQ = 4
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = *I(p.Add(a, v(u(l1))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(aQ)
	l = 0
m:
	Y = f + l
	if l == 192 {
		goto n
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+7)), 0, 1))) = b(Z)
	if Z != 0 {
		l = l + 1
		goto m
	}
o:
	*H(p.Add(a, v(u(f))+2)) = h(l)
	x = 0
	q = l + 8
p:
	aa = f + q
	if x == 192 {
		goto q
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(ab)
	ac = 1
	if ab != 0 {
		x = x + ac
		q = q + ac
		goto p
	}
r:
	aV = q + -5
	*H(p.Add(a, u(f))) = h(aV)
	aW = i(*H(p.Add(a, v(u(f))+2)))
	aX = q - aW + -8
	*H(p.Add(a, v(u(f))+4)) = h(aX)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1048, 4))) = 164
	*I(p.Add(a, v(u(l1))+1044)) = 511083
	y = 0
	*I(p.Add(a, v(u(l1))+644)) = y
	*J(p.Add(a, v(u(l1))+628)) = 4294967306
	aY = *I(p.Add(a, v(u(l1))+4))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	a0 = Fn23949(m, l0, l1, aY, aZ, y, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		o = y
		goto c
	}
	a2 = i(*H(p.Add(a, u(f))))
	ad = 17903192
	a3 = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if a3&15 != 0 {
		goto s
	}
	ae = 0
	a4 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ad, i(4), 4))), base.Ui32(ae), base.Ui32(i(10))))
	if a4 == ae {
		goto t
	}
s:
	a5 = Fn9547(m, ad, 0)
	a = m.M
t:
	a6 = *I(p.Add(a, v(u(l1))+12))
	a7 = *I(p.Add(a, v(u(l1))+16))
	af = 0
	G = Fn23903(m, l0, a6, a7, l1+655, a2+-1, af, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn9550(m, 17903192)
	a = m.M
	if G == 0 {
		goto e
	}
	r = 0
	ba = Fn28098(m, l0, G, 9359917, r, r, r, c+1264, r, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto u
	}
	g = c + 1264
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 332, 4)))
	if bc == 0 {
		goto v
	}
	bd = Fn23760(m, l0, l1, 410361)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = bd
b:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6428, 4)))
	if au == 0 {
		goto f
	}
	D = au
w:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 100, 4)))
	if bW != 0 {
		goto g
	}
	P = *I(p.Add(a, v(u(D))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = s
	if s != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6432, 4))) = P
f:
	if g != c+1264 {
		goto y
	}
	av = 17903192
	bX = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if bX&15 != 0 {
		goto z
	}
	aw = 0
	bY = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, av, i(4), 4))), base.Ui32(aw), base.Ui32(i(10))))
	if bY == aw {
		goto A
	}
z:
	bZ = Fn9547(m, av, 0)
	a = m.M
A:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if ax == 0 {
		goto d
	}
	b0 = *I(p.Add(a, u(g)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	aA = ay + az<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 44, 4)))
	aB = b1 + -1
	*I(p.Add(a, v(u(Q))+44)) = aB
	if aB != 0 {
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 64, 4)))
	if az == b2 {
		goto d
	}
	Fn16379(m, Q)
	a = m.M
	*I(p.Add(a, u(aA))) = 0
d:
	b3 = Fn28100(m, g, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn9550(m, 17903192)
	a = m.M
y:
	if F != 0 {
		o = d
		goto c
	}
	if d == 0 {
		o = d
		goto c
	}
	aC = l0 + 776
	aD = 0
	Fn15023(m, aC, aD, aD)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15023(m, aC, 1, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	o = d
c:
	aE = *I(p.Add(a, v(u(c))+3048))
	aF = 0
	*I(p.Add(a, v(u(c))+3048)) = aF
	if aE == aF {
		goto B
	}
	Fn9058(m, aE)
	a = m.M
B:
	aG = *I(p.Add(a, v(u(c))+2988))
	if aG == 0 {
		goto C
	}
	aH = 0
	*I(p.Add(a, v(u(c))+2988)) = aH
	cb = *I(p.Add(a, v(u(c))+3004))
	*I(p.Add(a, v(u(c))+3000)) = cb
	*I(p.Add(a, v(u(c))+3012)) = aH
	aI = 18399584
	*I(p.Add(a, v(u(c))+2996)) = aI
	*I(p.Add(a, v(u(c))+2992)) = aI
	R = aG
D:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, R)
	a = m.M
	if aJ != 0 {
		R = aJ
		goto D
	}
C:
	m.G0 = c + 3104
	return o
e:
	o = 0
	goto c
a:
	b8 = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = Fn14699(m, c+1264)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto E
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
E:
	return 0
v:
	z = 0
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 32, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 252, 4)))
	if K == z {
		d = z
		goto b
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bm == 0 {
		d = z
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if aj == 0 {
		d = z
		goto b
	}
	ak = *I(p.Add(a, v(u(ag))+220))
	L = 0
	*I(p.Add(a, v(u(c))+20)) = L
	*I(p.Add(a, v(u(c))+16)) = aj
	al = c + 752
	am = 16
	bn = m.G0
	N = bn - am
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = c + am
	if ak == L {
		ar = al
		goto h
	}
	bo = *I(p.Add(a, v(u(N))+12))
	A = al
	C = ak
	O = bo
i:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(an)
	if an == 0 {
		goto F
	}
	ao = 1
	A = A + ao
	C = C + ao
	goto i
u:
	ah = 17903192
	bf = i(*B(p.Add(a, k[8])))
	if bf&15 != 0 {
		goto G
	}
	ai = 0
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if bg == ai {
		goto H
	}
G:
	bh = Fn9547(m, ah, 0)
	a = m.M
H:
	Fn23910(m, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn9550(m, 17903192)
	a = m.M
	goto e
n:
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+7)), 0, 1))) = b(aT)
	goto o
q:
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aU)
	goto r
I:
	bq = Fn52202(m, c+752, c+64, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		d = L
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 17708508, 4)))
	*I(p.Add(a, v(u(c))+4)) = bt
	*I(p.Add(a, v(u(c))+8)) = bs
	*I(p.Add(a, u(c))) = c + 752
	bu = Fn9423(m, c+208, 544, 40137, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(l1))+100))
	if bw == 0 {
		goto J
	}
	bx = Fn23899(m, l0, g, 21)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		d = 0
		goto b
	}
	bz = *I(p.Add(a, v(u(l1))+100))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	as = 0
	Fn23917(m, l0, bA, as, as)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+100)) = 0
J:
	bC = Fn52219(m, c+752, c+208, 16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto K
	}
	bE = Fn23760(m, l0, l1, 411578)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = bE
	goto b
h:
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bp)
	goto I
L:
	ar = A
	goto h
F:
	ap = O + 4
	*I(p.Add(a, v(u(N))+12)) = ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aq != 0 {
		C = aq
		O = ap
		goto i
	}
	goto L
K:
	bG = *I(p.Add(a, v(u(l1))+12))
	bH = *I(p.Add(a, v(u(l1))+16))
	bI = Fn46364(m, l0, bG, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto M
	}
	bK = Fn23760(m, l0, l1, 410406)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	d = bK
	goto b
M:
	bM = Fn52219(m, c+208, c+752, 16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto N
	}
	bO = Fn23760(m, l0, l1, 411688)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d = bO
	goto b
N:
	bQ = Fn23836(m, l0+6388, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 0
	if bQ != 0 {
		d = at
		goto b
	}
	bS = Fn23938(m, l0, l1, c+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		d = at
		goto b
	}
	bU = Fn23760(m, l0, l1, 417740)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = bU
	goto b
g:
	if s != 0 {
		D = s
		goto w
	}
	goto f
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = P
	goto g
}
func Fn25228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, av, F, aw, G, r, H, K, L, aW, aX, ax, ay, az, t i
	var w, aY, aZ, a0, N, a1, a2, c, a3, a4, O, aA, a5, P, aB, f i
	var aC, x, a6, a7, a8, aD, l, a9, Q, R, ba, bb, S, aE, y, aF i
	var T, aG, U, bc, V, W, bd, X, Y, be, bf, bg, bh, bi, bj, d i
	var bk, bl, Z, aH, bm, aa, aI, g, aJ, z, bn, bo, bp, aK, n, bq i
	var ab, ac, br, bs, ad, aL, A, aM, ae, aN, af, bt, ag, ah, bu, ai i
	var aj, bv, bw, bx, by, bz, o, C, bA, bB, bC, bD, bE, s, bF, e i
	var bG, bH, ak, aO, bI, al, aP, h, aQ, D, bJ, bK, bL, aR, q, bM i
	var am, an, bN, bO, ao, aS, E, aT, ap, aU, aq, bP, ar, as, bQ, at i
	var au, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var b3, b4, b5 j
	_, _, _, _, _, _, _, _, _, _ = a1, be, bh, bv, by, bS, bV, bX, bZ, b1
	aV = m.G0
	b = aV - 64
	m.G0 = b
	if l1 != 16043876 {
		goto o
	}
	av = 1031983
	F = 0
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aw == F {
		t = av
		w = F
		goto d
	}
	G = l2 + 1
	r = av
	H = aw
p:
	K = H & 255
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L != 0 {
		goto q
	}
	t = r
	w = K
d:
	aY = Fn9245(m, w)
	a = m.M
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	a0 = Fn9245(m, aZ)
	a = m.M
	if aY-a0 != 0 {
		goto r
	}
	if l3 != 0 {
		goto s
	}
	N = 0
	a1 = Fn24115(m, l0, 3719, N, 1, N, N)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	m.G0 = b + 64
	return
t:
	b1 = Fn9629(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
u:
	bZ = Fn9629(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = 1
	bA = Fn9471(m, o, 1062372)
	a = m.M
	if bA == 0 {
		s = C
		goto c
	}
	bB = Fn9471(m, o, 296396)
	a = m.M
	if bB == 0 {
		s = C
		goto c
	}
	bC = Fn9471(m, o, 438301)
	a = m.M
	if bC == 0 {
		s = C
		goto c
	}
	bD = Fn9471(m, o, 1032005)
	a = m.M
	if bD == 0 {
		s = C
		goto c
	}
	bE = Fn9471(m, o, 1031668)
	a = m.M
	s = base.B2i32(bE == 0)
c:
	if s == 0 {
		goto b
	}
	if l3 != 0 {
		goto v
	}
	Fn25223(m, l0, o, 1050896)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
r:
	if l3 != 0 {
		goto w
	}
	Fn25223(m, l0, 1057771, 1050896)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
x:
	t = ay
	w = F
	goto d
q:
	if H&255 == L {
		goto y
	}
	aW = Fn9245(m, K)
	a = m.M
	aX = Fn9245(m, L)
	a = m.M
	if aW != aX {
		t = r
		w = K
		goto d
	}
y:
	ax = 1
	ay = r + ax
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if az != 0 {
		G = G + ax
		r = ay
		H = az
		goto p
	}
	goto x
s:
	c = Fn9626(m, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = 0
	aA = Fn64572(m, a4, 65536, O, O)
	a = m.M
	if aA == O {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 2
z:
	a5 = *I(p.Add(a, u(c)))
	P = 0
	aB = Fn64572(m, a5, 2, P, P)
	a = m.M
	if aB == P {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 13242
A:
	f = 33
B:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[9]))), 0, 1))))
	if aC == 47 {
		goto h
	}
	if aC == 92 {
		goto h
	}
	f = f + -1
	goto B
a:
	return
h:
	x = 0
	if i(1)<<(uint(f+-3)%32)&46137344 == x {
		l = x
		goto e
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[10]))), 0, 1))))
	if a6 != 112 {
		l = x
		goto e
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 1))))
	if a7 != 108 {
		l = x
		goto e
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 1))))
	if a8 == 95 {
		goto C
	}
	aD = 0
D:
	l = aD
e:
	if l == 0 {
		goto i
	}
	a9 = *I(p.Add(a, u(c)))
	Q = 0
	R = Fn64572(m, a9, 512, Q, Q)
	a = m.M
	if R == Q {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = l
	ba = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = ba
i:
	bb = *I(p.Add(a, u(c)))
	S = 0
	aE = Fn64572(m, bb, 128, S, S)
	a = m.M
	if aE == S {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 1004
E:
	y = 29
F:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[12]))), 0, 1))))
	if aF == 47 {
		goto j
	}
	if aF == 92 {
		goto j
	}
	T = -1
	aG = y + T
	if aG != T {
		y = aG
		goto F
	}
	U = T
G:
	bc = *I(p.Add(a, u(c)))
	V = 0
	W = Fn64572(m, bc, 64, V, V)
	a = m.M
	if W == V {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 28 - U
	*I(p.Add(a, u(W))) = U + 507632
H:
	bd = *I(p.Add(a, u(c)))
	X = 0
	Y = Fn64572(m, bd, 256, X, X)
	a = m.M
	if Y == X {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 26
	*I(p.Add(a, u(Y))) = 90321
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l3
	be = Fn9627(m, c, 13242, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto J
	}
	goto t
C:
	aD = 305676
	goto D
J:
	bg = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = Fn9629(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
j:
	U = y
	goto G
w:
	d = Fn9626(m, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = 0
	aH = Fn64572(m, bl, 65536, Z, Z)
	a = m.M
	if aH == Z {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 2
K:
	bm = *I(p.Add(a, u(d)))
	aa = 0
	aI = Fn64572(m, bm, 2, aa, aa)
	a = m.M
	if aI == aa {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 13243
L:
	g = 33
M:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[9]))), 0, 1))))
	if aJ == 47 {
		goto N
	}
	if aJ != 92 {
		g = g + -1
		goto M
	}
N:
	z = 0
	if i(1)<<(uint(g+-3)%32)&46137344 == z {
		n = z
		goto f
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[10]))), 0, 1))))
	if bn != 112 {
		n = z
		goto f
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[11]))), 0, 1))))
	if bo != 108 {
		n = z
		goto f
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[12]))), 0, 1))))
	if bp == 95 {
		goto O
	}
	aK = 0
P:
	n = aK
f:
	if n == 0 {
		goto k
	}
	bq = *I(p.Add(a, u(d)))
	ab = 0
	ac = Fn64572(m, bq, 512, ab, ab)
	a = m.M
	if ac == ab {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = n
	br = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = br
k:
	bs = *I(p.Add(a, u(d)))
	ad = 0
	aL = Fn64572(m, bs, 128, ad, ad)
	a = m.M
	if aL == ad {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 1010
Q:
	A = 29
R:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[12]))), 0, 1))))
	if aM == 47 {
		goto l
	}
	if aM == 92 {
		goto l
	}
	ae = -1
	aN = A + ae
	if aN != ae {
		A = aN
		goto R
	}
	af = ae
S:
	bt = *I(p.Add(a, u(d)))
	ag = 0
	ah = Fn64572(m, bt, 64, ag, ag)
	a = m.M
	if ah == ag {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = 28 - af
	*I(p.Add(a, u(ah))) = af + 507632
T:
	bu = *I(p.Add(a, u(d)))
	ai = 0
	aj = Fn64572(m, bu, 256, ai, ai)
	a = m.M
	if aj == ai {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 26
	*I(p.Add(a, u(aj))) = 90321
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l3
	bv = Fn9627(m, d, 13243, b+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto V
	}
	goto u
O:
	aK = 305676
	goto P
V:
	bx = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = Fn9629(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
l:
	af = A
	goto S
v:
	e = Fn9626(m, b+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = 0
	aO = Fn64572(m, bH, 65536, ak, ak)
	a = m.M
	if aO == ak {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 2
W:
	bI = *I(p.Add(a, u(e)))
	al = 0
	aP = Fn64572(m, bI, 2, al, al)
	a = m.M
	if aP == al {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 13827
X:
	h = 33
Y:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[9]))), 0, 1))))
	if aQ == 47 {
		goto Z
	}
	if aQ != 92 {
		h = h + -1
		goto Y
	}
Z:
	D = 0
	if i(1)<<(uint(h+-3)%32)&46137344 == D {
		q = D
		goto g
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[10]))), 0, 1))))
	if bJ != 112 {
		q = D
		goto g
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[11]))), 0, 1))))
	if bK != 108 {
		q = D
		goto g
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[12]))), 0, 1))))
	if bL == 95 {
		goto aa
	}
	aR = 0
ab:
	q = aR
g:
	if q == 0 {
		goto m
	}
	bM = *I(p.Add(a, u(e)))
	am = 0
	an = Fn64572(m, bM, 512, am, am)
	a = m.M
	if an == am {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = q
	bN = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = bN
m:
	bO = *I(p.Add(a, u(e)))
	ao = 0
	aS = Fn64572(m, bO, 128, ao, ao)
	a = m.M
	if aS == ao {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 1017
ac:
	E = 29
ad:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(k[12]))), 0, 1))))
	if aT == 47 {
		goto n
	}
	if aT == 92 {
		goto n
	}
	ap = -1
	aU = E + ap
	if aU != ap {
		E = aU
		goto ad
	}
	aq = ap
ae:
	bP = *I(p.Add(a, u(e)))
	ar = 0
	as = Fn64572(m, bP, 64, ar, ar)
	a = m.M
	if as == ar {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = 28 - aq
	*I(p.Add(a, u(as))) = aq + 507632
af:
	bQ = *I(p.Add(a, u(e)))
	at = 0
	au = Fn64572(m, bQ, 256, at, at)
	a = m.M
	if au == at {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 26
	*I(p.Add(a, u(au))) = 90321
ag:
	bR = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 1050896
	*I(p.Add(a, v(u(b))+36)) = bR
	*I(p.Add(a, v(u(b))+32)) = l3
	bS = Fn9627(m, e, 13827, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto ah
	}
	bX = Fn9629(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
aa:
	aR = 305676
	goto ab
ah:
	bU = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = Fn9629(m, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
n:
	aq = E
	goto ae
}
func Fn25233(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, w, c, g, x, y, e, h, z, A, C, E, F, k i
	var G, H, J, K, L, f, N, l, O, P, n, o, q, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, r, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH j
	var bI, bJ, bK, bL, bM, bN d
	_, _, _, _, _, _, _, _, _, _, _, _ = x, V, ab, ah, an, at, az, aF, aL, aR, aX, a3
	s = m.G0
	b = s - 240
	m.G0 = b
	Fn9045(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	if w == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return
d:
	c = i(bs)
	m.G0 = b
	g = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 10754944
	*I(p.Add(a, u(g))) = 0
	x = Fn9026(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if e != 15 {
		goto e
	}
	h = Fn9042(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = bK
	*D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = bJ
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*D(p.Add(a, u(b))) = bI
	Fn52178(m, 3616, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
b:
	m.G0 = b + 240
	return
e:
	if e != 14 {
		goto g
	}
	k = Fn9042(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = bN
	*D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = bM
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l0
	*D(p.Add(a, v(u(b))+32)) = bL
	Fn52178(m, 3617, 0, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	Fn9043(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
f:
	C = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		{
			m.ExcTag = u(C)
			m.ExcVals[0] = v(bt)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e != 13 {
		goto i
	}
	f = Fn9042(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l0
	if P < 0 {
		goto j
	}
	n = f + 8
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = n
	if l == 1 {
		goto l
	}
	o = 3704
m:
	if l == 2 {
		goto n
	}
	q = o
o:
	Fn52178(m, q, 0, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto p
	}
	Fn9043(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
h:
	J = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		{
			m.ExcTag = u(J)
			m.ExcVals[0] = v(bu)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if e != 12 {
		goto q
	}
	V = Fn9042(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = l0
	Fn52178(m, 1210, 0, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto r
	}
	Fn9043(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
j:
	n = O
	goto k
p:
	R = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto s
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
l:
	o = 3618
	goto m
n:
	q = 3705
	goto o
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if e != 11 {
		goto t
	}
	ab = Fn9042(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = l0
	Fn52178(m, 3035, 0, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto u
	}
	Fn9043(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
r:
	Y = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		{
			m.ExcTag = u(Y)
			m.ExcVals[0] = v(bw)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if e != 10 {
		goto v
	}
	ah = Fn9042(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = l0
	Fn52178(m, 3037, 0, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto w
	}
	Fn9043(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
u:
	ae = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		{
			m.ExcTag = u(ae)
			m.ExcVals[0] = v(bx)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if e != 9 {
		goto x
	}
	an = Fn9042(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = l0
	Fn52178(m, 3727, 0, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto y
	}
	Fn9043(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
w:
	ak = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		{
			m.ExcTag = u(ak)
			m.ExcVals[0] = v(by)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if e != 8 {
		goto z
	}
	at = Fn9042(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = l0
	Fn52178(m, 3039, 0, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto A
	}
	Fn9043(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
y:
	aq = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		{
			m.ExcTag = u(aq)
			m.ExcVals[0] = v(bz)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if e != 7 {
		goto B
	}
	az = Fn9042(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = l0
	Fn52178(m, 3040, 0, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto C
	}
	Fn9043(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
A:
	aw = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		{
			m.ExcTag = u(aw)
			m.ExcVals[0] = v(bA)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if e != 6 {
		goto D
	}
	aF = Fn9042(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4))) = l0
	Fn52178(m, 3041, 0, b+176)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto E
	}
	Fn9043(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
C:
	aC = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		{
			m.ExcTag = u(aC)
			m.ExcVals[0] = v(bB)
			m.ExcPending = 1
		}
		goto a
	}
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
D:
	if e != 5 {
		goto F
	}
	aL = Fn9042(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4))) = l0
	Fn52178(m, 3038, 0, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto G
	}
	Fn9043(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
E:
	aI = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		{
			m.ExcTag = u(aI)
			m.ExcVals[0] = v(bC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if e != 4 {
		goto H
	}
	aR = Fn9042(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	r = 0
	Fn52178(m, 3122, r, r)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto I
	}
	Fn9043(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
G:
	aO = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		{
			m.ExcTag = u(aO)
			m.ExcVals[0] = v(bD)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if e != 3 {
		goto J
	}
	aX = Fn9042(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = l0
	Fn52178(m, 3043, 0, b+208)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto K
	}
	Fn9043(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
I:
	aU = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		{
			m.ExcTag = u(aU)
			m.ExcVals[0] = v(bE)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a3 = Fn9042(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e != 2 {
		goto L
	}
	Fn25232(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto M
	}
	Fn9043(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
K:
	a0 = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		{
			m.ExcTag = u(a0)
			m.ExcVals[0] = v(bF)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4))) = l0
	Fn52178(m, 3036, 0, b+224)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto N
	}
	Fn9043(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
M:
	a6 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		{
			m.ExcTag = u(a6)
			m.ExcVals[0] = v(bG)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ba = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		{
			m.ExcTag = u(ba)
			m.ExcVals[0] = v(bH)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var de, q, f, df, s, dg, ah, dh, be, di, ai, dj, bf, dk, w, dl i
	var x, bg, bh, bi, aj, bj, bk, dm, bl, dn, c, do, ak, dp, bm, dq i
	var al, dr, bn, ds, y, dt, z, bo, bp, bq, am, br, h, du, an, dv i
	var bs, dw, ao, dx, bt, dy, A, dz, C, bu, bv, bw, ap, bx, by, aq i
	var dA, bz, dB, dC, ar, dD, bA, dE, as, dF, bB, dG, D, dH, E, bC i
	var bD, bE, at, bF, dI, bG, dJ, bH, dK, bI, dL, au, dM, bJ, dN, dO i
	var av, dP, bK, dQ, aw, dR, bL, dS, F, dT, G, bM, bN, bO, ax, bP i
	var dU, bQ, dV, k, l, n, t, dW, ay, dX, bR, dY, az, dZ, bS, d0 i
	var H, d1, K, bT, bU, bV, aA, bW, aB, d2, bX, d3, d4, aC, d5, bY i
	var d6, aD, d7, bZ, d8, L, d9, N, b0, b1, b2, aE, b3, ea, b4, eb i
	var ec, aF, ed, b5, ee, aG, ef, b6, eg, O, eh, P, b7, b8, b9, aH i
	var ca, cb, ei, aI, ej, ek, aJ, el, cc, em, aK, en, cd, eo, Q, ep i
	var R, ce, cf, cg, aL, ch, eq, ci, er, d, es, aM, et, cj, eu, aN i
	var ev, ck, ew, T, ex, U, cl, cm, cn, aO, co, g, ey, aP, ez, cp i
	var eA, aQ, eB, cq, eC, V, eD, W, cr, cs, ct, aR, cu, cv, cw, eE i
	var aS, eF, eG, aT, eH, cx, eI, aU, eJ, cy, eK, X, eL, Y, cz, cA i
	var cB, aV, cC, eM, cD, eN, cE, eO, cF, eP, aW, eQ, cG, eR, eS, aX i
	var eT, cH, eU, aY, eV, cI, eW, Z, eX, aa, cJ, cK, cL, aZ, cM, cN i
	var eY, eZ, cO, cP, ab, a8, o, a9, ba, bb, bc, bd, e0, a0, e1, cQ i
	var e2, a1, e3, cR, e4, ac, e5, ad, cS, cT, cU, a2, cV, cW, cX, cY i
	var e6, a3, r, cZ, c0, e7, e8, c1, e9, c2, a4, fa, a5, fb, c3, fc i
	var a6, fd, c4, fe, ae, ff, af, c5, c6, c7, a7, c8, ag, fg, fh, c9 i
	var fi, da, db, dc, dd, e i
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy j
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO j
	var fP j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dh, dj, dp, dr, dv, dx, dD, dF, dP, dR, dX, dZ, d5, d7, ed, ef
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = el, en, et, ev, ez, eB, eH, eJ, eT, eV, e1, e3, fb, fd
	de = m.G0
	q = de - 256
	m.G0 = q
	f = 1
	df = base.I32_div_s(l1-l0, i(12))
	switch df {
	case 0, 1:
		e = f
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
	d = l0 + 12
	es = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	et = base.B2i32(aM < 0)
	if aM < 0 {
		goto v
	}
	cj = d
w:
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	ev = base.B2i32(aN < 0)
	if aN < 0 {
		goto x
	}
	ck = l0
y:
	ew = *I(p.Add(a, v(u(l0))+4))
	if aN < 0 {
		goto z
	}
	T = aN
A:
	ex = *I(p.Add(a, v(u(d))+4))
	if aM < 0 {
		goto B
	}
	U = aM
C:
	if u(T) < u(U) {
		goto D
	}
	cl = U
E:
	cm = Fn9463(m, cj, ck, cl)
	a = m.M
	if cm != 0 {
		aO = cm
		goto c
	}
	if U == T {
		aO = 0
		goto c
	}
	if u(U) < u(T) {
		goto F
	}
	cn = 1
G:
	aO = cn
c:
	co = 0
	g = l0 + 24
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	ez = base.B2i32(aP < 0)
	if aP < 0 {
		goto H
	}
	cp = g
I:
	eA = *I(p.Add(a, u(d)))
	aQ = i(*S(p.Add(a, v(u(d))+11)))
	eB = base.B2i32(aQ < 0)
	if aQ < 0 {
		goto J
	}
	cq = d
K:
	eC = *I(p.Add(a, v(u(d))+4))
	if aQ < 0 {
		goto L
	}
	V = aQ
M:
	eD = *I(p.Add(a, v(u(g))+4))
	if aP < 0 {
		goto N
	}
	W = aP
O:
	if u(V) < u(W) {
		goto P
	}
	cr = W
Q:
	cs = Fn9463(m, cp, cq, cr)
	a = m.M
	if cs != 0 {
		aR = cs
		goto d
	}
	if W == V {
		aR = 0
		goto d
	}
	if u(W) < u(V) {
		goto R
	}
	ct = 1
S:
	aR = ct
d:
	cu = 0
	cv = base.I32_extend8_s(base.B2i32(cu < aR) - base.B2i32(aR < cu))
	if base.I32_extend8_s(base.B2i32(co < aO)-base.B2i32(aO < co)) < 0 {
		goto T
	}
	if -1 < cv {
		goto b
	}
	fD = *J(p.Add(a, u(g)))
	fE = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(g))) = fE
	*J(p.Add(a, u(d))) = fD
	cw = l0 + 32
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	aS = l0 + 20
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	*I(p.Add(a, u(cw))) = eF
	*I(p.Add(a, u(aS))) = eE
	eG = *I(p.Add(a, u(d)))
	aT = i(*S(p.Add(a, v(u(d))+11)))
	eH = base.B2i32(aT < 0)
	if aT < 0 {
		goto U
	}
	cx = d
V:
	eI = *I(p.Add(a, u(l0)))
	aU = i(*S(p.Add(a, v(u(l0))+11)))
	eJ = base.B2i32(aU < 0)
	if aU < 0 {
		goto W
	}
	cy = l0
X:
	eK = *I(p.Add(a, v(u(l0))+4))
	if aU < 0 {
		goto Y
	}
	X = aU
Z:
	eL = *I(p.Add(a, v(u(d))+4))
	if aT < 0 {
		goto aa
	}
	Y = aT
ab:
	if u(X) < u(Y) {
		goto ac
	}
	cz = Y
ad:
	cA = Fn9463(m, cx, cy, cz)
	a = m.M
	if cA != 0 {
		aV = cA
		goto e
	}
	if Y == X {
		aV = 0
		goto e
	}
	if u(Y) < u(X) {
		goto ae
	}
	cB = 1
af:
	aV = cB
e:
	cC = 0
	if -1 < base.I32_extend8_s(base.B2i32(cC < aV)-base.B2i32(aV < cC)) {
		goto b
	}
	fF = *J(p.Add(a, u(d)))
	fG = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(d))) = fG
	*J(p.Add(a, u(l0))) = fF
	eM = *I(p.Add(a, u(aS)))
	cD = l0 + 8
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	*I(p.Add(a, u(aS))) = eN
	*I(p.Add(a, u(cD))) = eM
b:
	cO = l0 + 36
	if cO == l1 {
		e = f
		goto a
	}
	cP = 0
	a8 = g
	a9 = cO
	bb = cP
	bd = cP
	ab = a8
	o = a9
	ba = bb
	bc = bd
ag:
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	e1 = base.B2i32(a0 < 0)
	if a0 < 0 {
		goto ah
	}
	cQ = o
ai:
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	e3 = base.B2i32(a1 < 0)
	if a1 < 0 {
		goto aj
	}
	cR = ab
ak:
	e4 = *I(p.Add(a, v(u(ab))+4))
	if a1 < 0 {
		goto al
	}
	ac = a1
am:
	e5 = *I(p.Add(a, v(u(o))+4))
	if a0 < 0 {
		goto an
	}
	ad = a0
ao:
	if u(ac) < u(ad) {
		goto ap
	}
	cS = ad
aq:
	cT = Fn9463(m, cQ, cR, cS)
	a = m.M
	if cT != 0 {
		a2 = cT
		goto f
	}
	if ad == ac {
		a2 = 0
		goto f
	}
	if u(ad) < u(ac) {
		goto ar
	}
	cU = 1
as:
	a2 = cU
f:
	cV = 0
	if -1 < base.I32_extend8_s(base.B2i32(cV < a2)-base.B2i32(a2 < cV)) {
		db = bc
		goto at
	}
	fN = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(o))) = 0
	cW = 8
	cX = q + cW
	cY = o + cW
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4))) = e6
	*I(p.Add(a, u(cY))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = fN
	a3 = ba
au:
	r = l0 + a3
	cZ = r + 36
	c0 = r + 24
	e7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+47)), 0, 1))))
	if -1 < e7 {
		goto av
	}
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4)))
	Fn9058(m, e8)
	a = m.M
av:
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 8))) = fO
	c1 = 0
	*B(p.Add(a, u(c0))) = b(c1)
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+44)), 0, 4))) = e9
	*B(p.Add(a, base.MemoryEA(m, v(u(r+35)), 0, 1))) = b(c1)
	if a3 != -24 {
		goto aw
	}
	ag = l0
ax:
	fg = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 11, 1))))
	if -1 < fg {
		goto ay
	}
	fh = *I(p.Add(a, u(ag)))
	Fn9058(m, fh)
	a = m.M
ay:
	fP = *J(p.Add(a, u(q)))
	*J(p.Add(a, u(ag))) = fP
	c9 = 8
	fi = *I(p.Add(a, u(cX)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+c9)), 0, 4))) = fi
	da = bc + 1
	if da == c9 {
		goto az
	}
	db = da
at:
	dc = 12
	dd = o + dc
	if dd != l1 {
		a8 = o
		a9 = dd
		bb = ba + dc
		bd = db
		ab = a8
		o = a9
		ba = bb
		bc = bd
		goto ag
	}
	e = 1
a:
	m.G0 = q + 256
	return e
u:
	k = l0 + 12
	l = l0 + 24
	n = l0 + 36
	Fn25399(m, l0, k, l, n)
	a = m.M
	t = l1 + -12
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	dX = base.B2i32(ay < 0)
	if ay < 0 {
		goto aA
	}
	bR = t
aB:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	dZ = base.B2i32(az < 0)
	if az < 0 {
		goto aC
	}
	bS = n
aD:
	d0 = *I(p.Add(a, v(u(n))+4))
	if az < 0 {
		goto aE
	}
	H = az
aF:
	d1 = *I(p.Add(a, v(u(t))+4))
	if ay < 0 {
		goto aG
	}
	K = ay
aH:
	if u(H) < u(K) {
		goto aI
	}
	bT = K
aJ:
	bU = Fn9463(m, bR, bS, bT)
	a = m.M
	if bU != 0 {
		aA = bU
		goto g
	}
	if K == H {
		aA = 0
		goto g
	}
	if u(K) < u(H) {
		goto aK
	}
	bV = 1
aL:
	aA = bV
g:
	bW = 0
	if -1 < base.I32_extend8_s(base.B2i32(bW < aA)-base.B2i32(aA < bW)) {
		e = f
		goto a
	}
	fv = *J(p.Add(a, u(n)))
	fw = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(n))) = fw
	aB = l0 + 44
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bX = l1 + -4
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	*I(p.Add(a, u(aB))) = d3
	*J(p.Add(a, u(t))) = fv
	*I(p.Add(a, u(bX))) = d2
	d4 = *I(p.Add(a, u(n)))
	aC = i(*S(p.Add(a, v(u(n))+11)))
	d5 = base.B2i32(aC < 0)
	if aC < 0 {
		goto aM
	}
	bY = n
aN:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	d7 = base.B2i32(aD < 0)
	if aD < 0 {
		goto aO
	}
	bZ = l
aP:
	d8 = *I(p.Add(a, v(u(l))+4))
	if aD < 0 {
		goto aQ
	}
	L = aD
aR:
	d9 = *I(p.Add(a, v(u(n))+4))
	if aC < 0 {
		goto aS
	}
	N = aC
aT:
	if u(L) < u(N) {
		goto aU
	}
	b0 = N
aV:
	b1 = Fn9463(m, bY, bZ, b0)
	a = m.M
	if b1 != 0 {
		aE = b1
		goto h
	}
	if N == L {
		aE = 0
		goto h
	}
	if u(N) < u(L) {
		goto aW
	}
	b2 = 1
aX:
	aE = b2
h:
	b3 = 0
	if -1 < base.I32_extend8_s(base.B2i32(b3 < aE)-base.B2i32(aE < b3)) {
		e = f
		goto a
	}
	fx = *J(p.Add(a, u(n)))
	fy = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(n))) = fy
	*J(p.Add(a, u(l))) = fx
	ea = *I(p.Add(a, u(aB)))
	b4 = l0 + 32
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	*I(p.Add(a, u(aB))) = eb
	*I(p.Add(a, u(b4))) = ea
	ec = *I(p.Add(a, u(l)))
	aF = i(*S(p.Add(a, v(u(l))+11)))
	ed = base.B2i32(aF < 0)
	if aF < 0 {
		goto aY
	}
	b5 = l
aZ:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	ef = base.B2i32(aG < 0)
	if aG < 0 {
		goto a0
	}
	b6 = k
a1:
	eg = *I(p.Add(a, v(u(k))+4))
	if aG < 0 {
		goto a2
	}
	O = aG
a3:
	eh = *I(p.Add(a, v(u(l))+4))
	if aF < 0 {
		goto a4
	}
	P = aF
a5:
	if u(O) < u(P) {
		goto a6
	}
	b7 = P
a7:
	b8 = Fn9463(m, b5, b6, b7)
	a = m.M
	if b8 != 0 {
		aH = b8
		goto i
	}
	if P == O {
		aH = 0
		goto i
	}
	if u(P) < u(O) {
		goto a8
	}
	b9 = 1
a9:
	aH = b9
i:
	ca = 0
	if -1 < base.I32_extend8_s(base.B2i32(ca < aH)-base.B2i32(aH < ca)) {
		e = f
		goto a
	}
	fz = *J(p.Add(a, u(l)))
	fA = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(l))) = fA
	*J(p.Add(a, u(k))) = fz
	cb = l0 + 32
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	aI = l0 + 20
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, u(cb))) = ej
	*I(p.Add(a, u(aI))) = ei
	ek = *I(p.Add(a, u(k)))
	aJ = i(*S(p.Add(a, v(u(k))+11)))
	el = base.B2i32(aJ < 0)
	if aJ < 0 {
		goto ba
	}
	cc = k
bb:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	en = base.B2i32(aK < 0)
	if aK < 0 {
		goto bc
	}
	cd = l0
bd:
	eo = *I(p.Add(a, v(u(l0))+4))
	if aK < 0 {
		goto be
	}
	Q = aK
bf:
	ep = *I(p.Add(a, v(u(k))+4))
	if aJ < 0 {
		goto bg
	}
	R = aJ
bh:
	if u(Q) < u(R) {
		goto bi
	}
	ce = R
bj:
	cf = Fn9463(m, cc, cd, ce)
	a = m.M
	if cf != 0 {
		aL = cf
		goto j
	}
	if R == Q {
		aL = 0
		goto j
	}
	if u(R) < u(Q) {
		goto bk
	}
	cg = 1
bl:
	aL = cg
j:
	ch = 0
	if -1 < base.I32_extend8_s(base.B2i32(ch < aL)-base.B2i32(aL < ch)) {
		e = f
		goto a
	}
	fB = *J(p.Add(a, u(k)))
	fC = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = fC
	*J(p.Add(a, u(l0))) = fB
	eq = *I(p.Add(a, u(aI)))
	ci = l0 + 8
	er = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	*I(p.Add(a, u(aI))) = er
	*I(p.Add(a, u(ci))) = eq
	e = f
	goto a
t:
	Fn25399(m, l0, l0+12, l0+24, l1+-12)
	a = m.M
	e = f
	goto a
s:
	c = l0 + 12
	do = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	dp = base.B2i32(ak < 0)
	if ak < 0 {
		goto bm
	}
	bm = c
bn:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	dr = base.B2i32(al < 0)
	if al < 0 {
		goto bo
	}
	bn = l0
bp:
	ds = *I(p.Add(a, v(u(l0))+4))
	if al < 0 {
		goto bq
	}
	y = al
br:
	dt = *I(p.Add(a, v(u(c))+4))
	if ak < 0 {
		goto bs
	}
	z = ak
bt:
	if u(y) < u(z) {
		goto bu
	}
	bo = z
bv:
	bp = Fn9463(m, bm, bn, bo)
	a = m.M
	if bp != 0 {
		am = bp
		goto k
	}
	if z == y {
		am = 0
		goto k
	}
	if u(z) < u(y) {
		goto bw
	}
	bq = 1
bx:
	am = bq
k:
	br = 0
	h = l1 + -12
	du = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	dv = base.B2i32(an < 0)
	if an < 0 {
		goto by
	}
	bs = h
bz:
	dw = *I(p.Add(a, u(c)))
	ao = i(*S(p.Add(a, v(u(c))+11)))
	dx = base.B2i32(ao < 0)
	if ao < 0 {
		goto bA
	}
	bt = c
bB:
	dy = *I(p.Add(a, v(u(c))+4))
	if ao < 0 {
		goto bC
	}
	A = ao
bD:
	dz = *I(p.Add(a, v(u(h))+4))
	if an < 0 {
		goto bE
	}
	C = an
bF:
	if u(A) < u(C) {
		goto bG
	}
	bu = C
bH:
	bv = Fn9463(m, bs, bt, bu)
	a = m.M
	if bv != 0 {
		ap = bv
		goto l
	}
	if C == A {
		ap = 0
		goto l
	}
	if u(C) < u(A) {
		goto bI
	}
	bw = 1
bJ:
	ap = bw
l:
	bx = 0
	by = base.I32_extend8_s(base.B2i32(bx < ap) - base.B2i32(ap < bx))
	if base.I32_extend8_s(base.B2i32(br < am)-base.B2i32(am < br)) < 0 {
		goto bK
	}
	if -1 < by {
		e = f
		goto a
	}
	fl = *J(p.Add(a, u(c)))
	fm = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = fm
	aq = l0 + 20
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bz = l1 + -4
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	*I(p.Add(a, u(aq))) = dB
	*J(p.Add(a, u(h))) = fl
	*I(p.Add(a, u(bz))) = dA
	dC = *I(p.Add(a, u(c)))
	ar = i(*S(p.Add(a, v(u(c))+11)))
	dD = base.B2i32(ar < 0)
	if ar < 0 {
		goto bL
	}
	bA = c
bM:
	dE = *I(p.Add(a, u(l0)))
	as = i(*S(p.Add(a, v(u(l0))+11)))
	dF = base.B2i32(as < 0)
	if as < 0 {
		goto bN
	}
	bB = l0
bO:
	dG = *I(p.Add(a, v(u(l0))+4))
	if as < 0 {
		goto bP
	}
	D = as
bQ:
	dH = *I(p.Add(a, v(u(c))+4))
	if ar < 0 {
		goto bR
	}
	E = ar
bS:
	if u(D) < u(E) {
		goto bT
	}
	bC = E
bU:
	bD = Fn9463(m, bA, bB, bC)
	a = m.M
	if bD != 0 {
		at = bD
		goto m
	}
	if E == D {
		at = 0
		goto m
	}
	if u(E) < u(D) {
		goto bV
	}
	bE = 1
bW:
	at = bE
m:
	bF = 0
	if -1 < base.I32_extend8_s(base.B2i32(bF < at)-base.B2i32(at < bF)) {
		e = f
		goto a
	}
	fn = *J(p.Add(a, u(c)))
	fo = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(c))) = fo
	*J(p.Add(a, u(l0))) = fn
	dI = *I(p.Add(a, u(aq)))
	bG = l0 + 8
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	*I(p.Add(a, u(aq))) = dJ
	*I(p.Add(a, u(bG))) = dI
	e = f
	goto a
r:
	s = l1 + -12
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	dh = base.B2i32(ah < 0)
	if ah < 0 {
		goto bX
	}
	be = s
bY:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	dj = base.B2i32(ai < 0)
	if ai < 0 {
		goto bZ
	}
	bf = l0
b0:
	dk = *I(p.Add(a, v(u(l0))+4))
	if ai < 0 {
		goto b1
	}
	w = ai
b2:
	dl = *I(p.Add(a, v(u(s))+4))
	if ah < 0 {
		goto b3
	}
	x = ah
b4:
	if u(w) < u(x) {
		goto b5
	}
	bg = x
b6:
	bh = Fn9463(m, be, bf, bg)
	a = m.M
	if bh != 0 {
		aj = bh
		goto n
	}
	if x == w {
		aj = 0
		goto n
	}
	if u(x) < u(w) {
		goto b7
	}
	bi = 1
b8:
	aj = bi
n:
	bj = 0
	if -1 < base.I32_extend8_s(base.B2i32(bj < aj)-base.B2i32(aj < bj)) {
		e = f
		goto a
	}
	fj = *J(p.Add(a, u(l0)))
	fk = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(l0))) = fk
	bk = l0 + 8
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bl = l1 + -4
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	*I(p.Add(a, u(bk))) = dn
	*J(p.Add(a, u(s))) = fj
	*I(p.Add(a, u(bl))) = dm
	e = f
	goto a
bX:
	be = dg
	goto bY
bZ:
	bf = di
	goto b0
b1:
	w = dk
	goto b2
b3:
	x = dl
	goto b4
b5:
	bg = w
	goto b6
b7:
	bi = -1
	goto b8
bm:
	bm = do
	goto bn
bo:
	bn = dq
	goto bp
bq:
	y = ds
	goto br
bs:
	z = dt
	goto bt
bu:
	bo = y
	goto bv
bw:
	bq = -1
	goto bx
by:
	bs = du
	goto bz
bA:
	bt = dw
	goto bB
bC:
	A = dy
	goto bD
bE:
	C = dz
	goto bF
bG:
	bu = A
	goto bH
bI:
	bw = -1
	goto bJ
bK:
	if -1 < by {
		goto b9
	}
	fp = *J(p.Add(a, u(l0)))
	fq = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(l0))) = fq
	bH = l0 + 8
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bI = l1 + -4
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	*I(p.Add(a, u(bH))) = dL
	*J(p.Add(a, u(h))) = fp
	*I(p.Add(a, u(bI))) = dK
	e = f
	goto a
bL:
	bA = dC
	goto bM
bN:
	bB = dE
	goto bO
bP:
	D = dG
	goto bQ
bR:
	E = dH
	goto bS
bT:
	bC = D
	goto bU
bV:
	bE = -1
	goto bW
b9:
	fr = *J(p.Add(a, u(c)))
	fs = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(c))) = fs
	*J(p.Add(a, u(l0))) = fr
	au = l0 + 20
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bJ = l0 + 8
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	*I(p.Add(a, u(au))) = dN
	*I(p.Add(a, u(bJ))) = dM
	dO = *I(p.Add(a, u(h)))
	av = i(*S(p.Add(a, v(u(h))+11)))
	dP = base.B2i32(av < 0)
	if av < 0 {
		goto ca
	}
	bK = h
cb:
	dQ = *I(p.Add(a, u(c)))
	aw = i(*S(p.Add(a, v(u(c))+11)))
	dR = base.B2i32(aw < 0)
	if aw < 0 {
		goto cc
	}
	bL = c
cd:
	dS = *I(p.Add(a, v(u(c))+4))
	if aw < 0 {
		goto ce
	}
	F = aw
cf:
	dT = *I(p.Add(a, v(u(h))+4))
	if av < 0 {
		goto cg
	}
	G = av
ch:
	if u(F) < u(G) {
		goto ci
	}
	bM = G
cj:
	bN = Fn9463(m, bK, bL, bM)
	a = m.M
	if bN != 0 {
		ax = bN
		goto o
	}
	if G == F {
		ax = 0
		goto o
	}
	if u(G) < u(F) {
		goto ck
	}
	bO = 1
cl:
	ax = bO
o:
	bP = 0
	if -1 < base.I32_extend8_s(base.B2i32(bP < ax)-base.B2i32(ax < bP)) {
		e = f
		goto a
	}
	ft = *J(p.Add(a, u(c)))
	fu = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = fu
	dU = *I(p.Add(a, u(au)))
	bQ = l1 + -4
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	*I(p.Add(a, u(au))) = dV
	*J(p.Add(a, u(h))) = ft
	*I(p.Add(a, u(bQ))) = dU
	e = f
	goto a
ca:
	bK = dO
	goto cb
cc:
	bL = dQ
	goto cd
ce:
	F = dS
	goto cf
cg:
	G = dT
	goto ch
ci:
	bM = F
	goto cj
ck:
	bO = -1
	goto cl
aA:
	bR = dW
	goto aB
aC:
	bS = dY
	goto aD
aE:
	H = d0
	goto aF
aG:
	K = d1
	goto aH
aI:
	bT = H
	goto aJ
aK:
	bV = -1
	goto aL
aM:
	bY = d4
	goto aN
aO:
	bZ = d6
	goto aP
aQ:
	L = d8
	goto aR
aS:
	N = d9
	goto aT
aU:
	b0 = L
	goto aV
aW:
	b2 = -1
	goto aX
aY:
	b5 = ec
	goto aZ
a0:
	b6 = ee
	goto a1
a2:
	O = eg
	goto a3
a4:
	P = eh
	goto a5
a6:
	b7 = O
	goto a7
a8:
	b9 = -1
	goto a9
ba:
	cc = ek
	goto bb
bc:
	cd = em
	goto bd
be:
	Q = eo
	goto bf
bg:
	R = ep
	goto bh
bi:
	ce = Q
	goto bj
bk:
	cg = -1
	goto bl
v:
	cj = es
	goto w
x:
	ck = eu
	goto y
z:
	T = ew
	goto A
B:
	U = ex
	goto C
D:
	cl = T
	goto E
F:
	cn = -1
	goto G
H:
	cp = ey
	goto I
J:
	cq = eA
	goto K
L:
	V = eC
	goto M
N:
	W = eD
	goto O
P:
	cr = V
	goto Q
R:
	ct = -1
	goto S
T:
	if -1 < cv {
		goto cm
	}
	fH = *J(p.Add(a, u(g)))
	fI = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(g))) = fI
	*J(p.Add(a, u(l0))) = fH
	cE = l0 + 32
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4)))
	cF = l0 + 8
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	*I(p.Add(a, u(cE))) = eP
	*I(p.Add(a, u(cF))) = eO
	goto b
U:
	cx = eG
	goto V
W:
	cy = eI
	goto X
Y:
	X = eK
	goto Z
aa:
	Y = eL
	goto ab
ac:
	cz = X
	goto ad
ae:
	cB = -1
	goto af
cm:
	fJ = *J(p.Add(a, u(d)))
	fK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(d))) = fK
	*J(p.Add(a, u(l0))) = fJ
	aW = l0 + 20
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cG = l0 + 8
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	*I(p.Add(a, u(aW))) = eR
	*I(p.Add(a, u(cG))) = eQ
	eS = *I(p.Add(a, u(g)))
	aX = i(*S(p.Add(a, v(u(g))+11)))
	eT = base.B2i32(aX < 0)
	if aX < 0 {
		goto cn
	}
	cH = g
co:
	eU = *I(p.Add(a, u(d)))
	aY = i(*S(p.Add(a, v(u(d))+11)))
	eV = base.B2i32(aY < 0)
	if aY < 0 {
		goto cp
	}
	cI = d
cq:
	eW = *I(p.Add(a, v(u(d))+4))
	if aY < 0 {
		goto cr
	}
	Z = aY
cs:
	eX = *I(p.Add(a, v(u(g))+4))
	if aX < 0 {
		goto ct
	}
	aa = aX
cu:
	if u(Z) < u(aa) {
		goto cv
	}
	cJ = aa
cw:
	cK = Fn9463(m, cH, cI, cJ)
	a = m.M
	if cK != 0 {
		aZ = cK
		goto p
	}
	if aa == Z {
		aZ = 0
		goto p
	}
	if u(aa) < u(Z) {
		goto cx
	}
	cL = 1
cy:
	aZ = cL
p:
	cM = 0
	if -1 < base.I32_extend8_s(base.B2i32(cM < aZ)-base.B2i32(aZ < cM)) {
		goto b
	}
	fL = *J(p.Add(a, u(g)))
	fM = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(g))) = fM
	*J(p.Add(a, u(d))) = fL
	cN = l0 + 32
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	eZ = *I(p.Add(a, u(aW)))
	*I(p.Add(a, u(cN))) = eZ
	*I(p.Add(a, u(aW))) = eY
	goto b
cn:
	cH = eS
	goto co
cp:
	cI = eU
	goto cq
cr:
	Z = eW
	goto cs
ct:
	aa = eX
	goto cu
cv:
	cJ = Z
	goto cw
cx:
	cL = -1
	goto cy
az:
	e = base.B2i32(o+12 == l1)
	goto a
ah:
	cQ = e0
	goto ai
aj:
	cR = e2
	goto ak
al:
	ac = e4
	goto am
an:
	ad = e5
	goto ao
ap:
	cS = ac
	goto aq
ar:
	cU = -1
	goto as
cz:
	ag = l0 + c2 + 36
	goto ax
aw:
	c2 = a3 + -12
	a4 = r + 12
	fa = *I(p.Add(a, u(q)))
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	fb = base.B2i32(a5 < 0)
	if a5 < 0 {
		goto cA
	}
	c3 = q
cB:
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a4)), 11, 1))))
	fd = base.B2i32(a6 < 0)
	if a6 < 0 {
		goto cC
	}
	c4 = a4
cD:
	fe = *I(p.Add(a, v(u(a4))+4))
	if a6 < 0 {
		goto cE
	}
	ae = a6
cF:
	ff = *I(p.Add(a, v(u(q))+4))
	if a5 < 0 {
		goto cG
	}
	af = a5
cH:
	if u(ae) < u(af) {
		goto cI
	}
	c5 = af
cJ:
	c6 = Fn9463(m, c3, c4, c5)
	a = m.M
	if c6 != 0 {
		a7 = c6
		goto q
	}
	if af == ae {
		a7 = 0
		goto q
	}
	if u(af) < u(ae) {
		goto cK
	}
	c7 = 1
cL:
	a7 = c7
q:
	c8 = 0
	if base.I32_extend8_s(base.B2i32(c8 < a7)-base.B2i32(a7 < c8)) < 0 {
		a3 = c2
		goto au
	}
	goto cz
cA:
	c3 = fa
	goto cB
cC:
	c4 = fc
	goto cD
cE:
	ae = fe
	goto cF
cG:
	af = ff
	goto cH
cI:
	c5 = ae
	goto cJ
cK:
	c7 = -1
	goto cL
}
func Fn25418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, c, V, k, aX, aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, a7 i
	var a8, X, a9, ba, bb, bc, bd, Y, be, bf, Z, bg, bh, bi, bj, e i
	var bk, l, bl, bm, C, bn, bo, g, bp, aa, ab, s, bq, br, ac, bs i
	var ad, bt, bu, bv, ae, af, f, bw, bx, by, bz, ag, ah, bA, bB, bC i
	var n, bD, D, ai, E, F, aj, bE, ak, al, am, bF, bG, bH, an, o i
	var bI, bJ, ao, bK, G, t, K, bL, ap, bM, bN, aq, bO, bP, bQ, bR i
	var bS, bT, bU, bV, ar, q, bW, bX, bY, bZ, b0, as, w, at, au, b1 i
	var b2, av, x, b3, b4, b5, aw, ax, ay, L, b6, N, az, b7, b8, aA i
	var b9, ca, cb, d, O, aB, aC, y, aD, P, aE, cc, aF, aG, Q, aH i
	var aI, aJ, h, r, cd, ce, cf, cg, ch, ci, R, cj, ck, S, cl, cm i
	var cn, co, cp, aK, T, aL, aM, aN, cq, aO, aP, aQ, aR, cr, aS, cs i
	var ct, z i
	var A, cu, aT, aU, cv, aV, U, cw, cx, cy j
	_ = bh
	aW = m.G0
	c = aW - 128
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aY = *I(p.Add(a, v(u(l2))+4))
	if aX != aY {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 312, 4))) = l1
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = A
	*I(p.Add(a, v(u(c))+100)) = 10830916
	*J(p.Add(a, v(u(c))+88)) = A
	*I(p.Add(a, v(u(c))+84)) = 10830796
	*I(p.Add(a, v(u(c))+80)) = 0
	*I(p.Add(a, v(u(c))+76)) = 10830876
	*I(p.Add(a, v(u(c))+60)) = 10830836
	Fn28153(m, c+60, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn15190(m, l0, 2, c+60)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto b
	}
	Fn28153(m, c+60, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
q:
	a3 = *I(p.Add(a, v(u(c))+64))
	a4 = *I(p.Add(a, v(u(c))+72))
	if a3 != a4 {
		goto r
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 16, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		q = V
		goto c
	}
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 28, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, X)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	if bd != 1 {
		goto s
	}
	Y = *I(p.Add(a, v(u(c))+124))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 24, 4)))
	Z = m.T0[bf].(func(*base.Module, i, i) i)(m, Y, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+56)) = Z
	if Z == 0 {
		goto b
	}
	bh = Fn12335(m, l2, c+56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
s:
	Fn28154(m, c+60)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto q
d:
	m.G0 = c + 128
	return z
i:
	z = 0
	goto d
j:
	*I(p.Add(a, v(u(l0))+1016)) = Q
	goto i
t:
	*I(p.Add(a, v(u(l0))+1012)) = az
	goto j
b:
	z = 1
	goto d
c:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 176, 4)))
	if bW == 0 {
		goto u
	}
	Fn28165(m, q, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
u:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 312, 4)))
	bZ = Fn27498(m, l0, l1, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if as == 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 68, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	if at == au {
		L = 0
		goto v
	}
	b1 = *I(p.Add(a, v(u(w))+32))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	av = 0
	x = at
w:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+b2<<2+i(u(x)>>6)&67108860)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+x&255<<2)), 0, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 109, 1))))
	aw = 1
	ax = av + (b5 ^ aw)
	ay = x + aw
	if au != ay {
		av = ax
		x = ay
		goto w
	}
	L = ax
v:
	b6 = *I(p.Add(a, v(u(k))+312))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 100, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = 0
	az = *I(p.Add(a, v(u(l0))+1012))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 364, 4)))
	aA = Fn13858(m, l0+4, i(u(b8+31)>>3)&536870908)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aA == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+60)) = aA
	ca = *I(p.Add(a, u(N)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 364, 4)))
	*I(p.Add(a, v(u(c))+64)) = cb
	d = c + 60
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aB = 7
	aC = O + aB
	y = i(-2) << (uint(aC&aB) % 32)
	aD = *I(p.Add(a, u(d)))
	if O != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aD
y:
	*I(p.Add(a, v(u(d))+8)) = 0
	*B(p.Add(a, v(u(d))+11)) = b(y)
f:
	aE = *I(p.Add(a, v(u(c))+60))
	cc = *I(p.Add(a, v(u(c))+64))
	aF = i(u(cc+31)>>3) & 536870908
	if aF == 0 {
		goto z
	}
	base.MemoryFill(m, aE, i(0), aF)
z:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 1))) = b(aG)
	Q = *I(p.Add(a, v(u(l0))+1016))
	*J(p.Add(a, v(u(l0))+1012)) = 0
	if L == aG {
		goto t
	}
	aH = L << 3
	aI = *I(p.Add(a, v(u(l1))+176))
	aJ = aH
	h = aI
A:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r == 0 {
		goto B
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 103, 1))))
	if cd != 0 {
		R = r
		goto C
	}
	ce = *I(p.Add(a, u(r)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 44, 4)))
	cg = m.T0[cf].(func(*base.Module, i, i, i) i)(m, r, l0, h)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto k
	}
	if cg != 0 {
		goto g
	}
	ci = *I(p.Add(a, u(h)))
	R = ci
C:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 556, 4)))
	S = m.T0[ck].(func(*base.Module, i) i)(m, R)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto k
	}
	if S == 0 {
		goto g
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 156, 4)))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(cn)), 107, 1))))
	if co&1 == 0 {
		goto D
	}
	cp = 1
	*B(p.Add(a, v(u(l1))+540)) = b(cp)
D:
	*I(p.Add(a, u(h))) = S
B:
	aK = aJ + -8
	if aK != 0 {
		aJ = aK
		h = h + 8
		goto A
	}
	*I(p.Add(a, v(u(l0))+1012)) = az
	T = aI
	aL = aH
E:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aM == 0 {
		goto l
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 156, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4)))
	if cq != N {
		goto l
	}
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN)), 104, 2))))
	aP = aE + i(u(aO)>>3)
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	aR = i(1) << (uint(aO&7) % 32)
	cr = i(j(aQ) | j(aR))
	*B(p.Add(a, u(aP))) = b(cr)
	if aQ&aR != 0 {
		goto g
	}
l:
	aS = aL + -8
	if aS != 0 {
		T = T + 8
		aL = aS
		goto E
	}
	goto j
p:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 8)))
	bk = *I(p.Add(a, u(l1)))
	l = 0
	*I(p.Add(a, u(l1))) = l
	*I(p.Add(a, v(u(e))+268)) = l1
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 1))))
	*B(p.Add(a, v(u(e))+288)) = b(l)
	*I(p.Add(a, v(u(e))+264)) = l1
	aT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aT
	bm = *I(p.Add(a, v(u(l1))+92))
	*J(p.Add(a, v(u(c))+40)) = aT
	C = 1
	bn = Fn23991(m, l0, 2, l, l, C, l, l2, c+40)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+92)) = bm
	*I(p.Add(a, u(l1))) = bk
	*B(p.Add(a, v(u(e))+288)) = b(bl)
	*J(p.Add(a, v(u(e))+264)) = cu
	if bn != 0 {
		z = C
		goto d
	}
	g = k + 312
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 4)))
	if bp != 2 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = *I(p.Add(a, v(u(l2))+8))
	if aa == ab {
		U = 0
		goto G
	}
	s = aa
	aU = 0
H:
	bq = *I(p.Add(a, u(l2)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	ac = 2
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bq+br<<(uint(ac)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bs+s&255<<(uint(ac)%32))), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 188, 4)))
	cv = m.T0[bu].(func(*base.Module, i) j)(m, ad)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aV = cv | aU
	ae = s + 1
	if ab != ae {
		s = ae
		aU = aV
		goto H
	}
	U = aV
G:
	af = *I(p.Add(a, v(u(l1))+184))
	if af == 0 {
		goto m
	}
	f = af
I:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	if bw == 0 {
		goto n
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 432, 4)))
	if bx != 2 {
		goto n
	}
	by = Fn28139(m, f, g, U)
	a = m.M
	if by == 0 {
		goto h
	}
J:
	ah = 1
K:
	if ah == 0 {
		goto L
	}
	cx = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+16)) = cx
	Fn52178(m, 1393, 0, c+16)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		z = C
		goto d
	}
a:
	return 0
o:
	bD = *I(p.Add(a, v(u(l1))+172))
	if bD != 0 {
		q = n
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 344, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if u(E) <= u(ai) {
		am = 0
		goto M
	}
	F = ai
	aj = 0
N:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ak = base.I32_popcnt(bE) + aj
	al = F + 4
	if u(al) < u(E) {
		F = al
		aj = ak
		goto N
	}
	am = ak
M:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bG = *I(p.Add(a, v(u(D))+8))
	bH = *I(p.Add(a, v(u(l2))+8))
	an = *I(p.Add(a, v(u(l2))+4))
	if u(bH-an) <= u(base.I32_popcnt(bF&(bG^-1))+am) {
		q = n
		goto c
	}
	o = an
O:
	bI = *I(p.Add(a, u(l2)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	ao = 2
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bI+bJ<<(uint(ao)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bK+o&255<<(uint(ao)%32))), 0, 4)))
	t = 1
P:
	K = o + t
	bL = *I(p.Add(a, v(u(l2))+8))
	if K == bL {
		goto Q
	}
	ap = 1
	bM = *I(p.Add(a, u(l2)))
	bN = *I(p.Add(a, v(u(l2))+20))
	aq = 2
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bM+bN<<(uint(aq)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO+K&255<<(uint(aq)%32))), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 80, 4)))
	bS = m.T0[bR].(func(*base.Module, i, i, i) i)(m, G, bP, ap)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		t = t + ap
		goto P
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	*I(p.Add(a, v(u(c))+32)) = bU
	Fn52178(m, 1110, 0, c+32)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	n = V
	goto o
L:
	bB = *I(p.Add(a, u(g)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 100, 4)))
	n = bC
	goto o
m:
	ah = 0
	goto K
h:
	ag = *I(p.Add(a, u(f)))
	if ag != 0 {
		f = ag
		goto I
	}
	goto m
n:
	cw = *J(p.Add(a, v(u(f))+48))
	if cw&U == 0 {
		goto h
	}
	bz = *I(p.Add(a, u(g)))
	if bz != 0 {
		goto J
	}
	*I(p.Add(a, u(g))) = f
	goto h
R:
	q = n
	goto c
Q:
	ar = 1
	if t != ar {
		o = o + ar
		goto O
	}
	goto R
e:
	cs = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(c))+4)) = 771508
	*I(p.Add(a, u(c))) = cs
	Fn52178(m, 1471, 0, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
x:
	P = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aD + i(u(O+31)>>(uint(P)%32))&536870908 + -4
	switch i(u(aC)>>(uint(P)%32)) & P {
	default:
		goto y
	case 1:
		goto S
	case 2:
		goto T
	case 3:
	}
	*I(p.Add(a, v(u(d))+8)) = -16777216
	*B(p.Add(a, v(u(d))+10)) = b(y)
	goto f
T:
	*I(p.Add(a, v(u(d))+8)) = -256
	*B(p.Add(a, v(u(d))+9)) = b(y)
	goto f
S:
	*I(p.Add(a, v(u(d))+8)) = -1
	*B(p.Add(a, v(u(d))+8)) = b(y)
	goto f
g:
	*I(p.Add(a, v(u(l0))+1016)) = Q
	goto e
k:
	cm = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = Q
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
}
func Fn25808(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, aQ, d, C, h, aR, g, X, aS, k, aT, Y, Z, w, x, aU i
	var P, aa, y, e, aV, ab, aW, aX, aY, aZ, a0, a1, a2, a3, ac, ad i
	var ae, a4, a5, a6, a7, a8, a9, ba, l, bb, q, D, af, ag, Q, bc i
	var ah, E, ai, bd, R, be, bf, bg, bh, n, bi, aj, bj, bk, bl, bm i
	var bn, bo, ak, bp, bq, br, bs, bt, bu, al, am, bv, an, o, r, s i
	var bw, ao, bx, by, bz, ap, bA, bB, bC, aq, G, bD, c, ar, as, at i
	var au, H, K, av, bE, S, bF, aw, bG, bH, bI, bJ, bK, bL, T, bM i
	var bN, ax, bO, bP, bQ, bR, bS, ay, bT, bU, L, bV, V, bW, bX, bY i
	var t, bZ, z, A, az i
	var aA, b0, b1, b2, aB, b3, b4, b5, b6, b7, aC, W, aD, aE, b8, b9 j
	var aF, aG, aH, aI, aJ, N, ca, aK, cb, cc, aL, cd, ce, cf, cg, aM j
	var ch, ci, cj, aN j
	var aO, aP f
	_, _, _, _, _ = aW, aZ, bm, bP, bR
	O = 0
	aA = 0
	aQ = m.G0
	d = aQ - 496
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = aA
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 1))) = b(O)
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(d))+104)) = b0
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(d))+112)) = b1
	C = l0 + 8
	h = Fn25781(m, C, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g != 0 {
		goto n
	}
	y = O
d:
	e = Fn25780(m, l0+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aB
	*J(p.Add(a, v(u(e))+8)) = l1
	*I(p.Add(a, v(u(e))+4)) = h
	ab = 0
	*I(p.Add(a, u(e))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4))) = ab
	aW = Fn25778(m, e+16, d+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto o
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = b4
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 1))) = b(a2)
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = b5
p:
	aO = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	a3 = *I(p.Add(a, v(u(l0))+28))
	aP = base.F32_convert_i32_u(a3 + 1)
	if g == 0 {
		goto q
	}
	if base.F32_lt(base.F32_mul(aO, base.F32_convert_i32_u(g)), aP) == 0 {
		q = g
		D = y
		goto g
	}
q:
	ac = g<<1 | (base.B2i32(u(g) < 3) | base.B2i32(g&(g+-1) != 0))
	ad = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aP, aO)))
	if u(ad) < u(ac) {
		goto r
	}
	ae = ad
s:
	Fn25802(m, C, ae)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto t
	}
	l = *I(p.Add(a, v(u(l0))+12))
	if l&(l+-1) != 0 {
		goto u
	}
	q = l
	D = (l + -1) & h
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ag = af + D<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if Q != 0 {
		goto v
	}
	bc = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bc
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(ag))) = l0 + 20
	ah = *I(p.Add(a, u(e)))
	if ah == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = q + -1
	if q&ai != 0 {
		goto w
	}
	R = E & ai
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(af+R<<2)), 0, 4))) = e
h:
	bf = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bf + 1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if -1 < bg {
		n = e
		goto j
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	Fn9058(m, bh)
	a = m.M
	n = e
j:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 1))))
	if bi != 0 {
		goto c
	}
	aj = n + 16
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if bj != 21 {
		goto x
	}
	bk = *I(p.Add(a, v(u(n))+20))
	if bk < 0 {
		goto y
	}
	*I(p.Add(a, v(u(n))+20)) = 0
z:
	bl = 1
	*B(p.Add(a, v(u(n))+56)) = b(bl)
x:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 488, 8))) = aC
	*J(p.Add(a, v(u(d))+64)) = aC
	bm = Fn25784(m, l0, l4, aj, d+64, l5)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	W = -1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aD = j(*U(p.Add(a, base.MemoryEA(m, v(u(bo)), 292, 4))))
	if aD == 64 {
		goto A
	}
	aE = W<<(uint(aD)%64) ^ W
B:
	if l1 == aE {
		goto c
	}
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	if b8&6 == 4 {
		goto c
	}
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 8)))
	if b9 != 0 {
		goto c
	}
	ak = 0
	bp = *I(p.Add(a, u(l0)))
	bq = *I(p.Add(a, v(u(l0))+4))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 300, 4)))
	bs = i(*B(p.Add(a, v(u(l0))+104)))
	bt = Fn25820(m, bp, br, l4, bs, ak)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l0))+52))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if am == 0 {
		goto c
	}
	bv = *I(p.Add(a, v(u(al))+4))
	an = am * 24
	o = bt
	r = bv
	s = ak
C:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	if aF&l1 != aF {
		z = o
		A = s
		goto e
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 1))))
	if bw != 0 {
		z = o
		A = s
		goto e
	}
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(d))+480)) = aG
	ao = *I(p.Add(a, v(u(l0))+48))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 36, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(bx+by*40)), 32, 4)))
	*J(p.Add(a, v(u(d))+56)) = aG
	ap = Fn26021(m, ao, bz, d+56)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aH = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(d))+472)) = aH
	bC = *I(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(d))+48)) = aH
	aq = 48
	G = 0
	bD = m.G0
	c = bD - 112
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 88, 4)))
	as = 6
	at = ar + ap<<(uint(as)%32)
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 8)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(d+aq)), 0, 8)))
	au = -1
	H = base.I32_wrap_i64(aJ) ^ au
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = base.I32_wrap_i64(aI) & H
	N = 32
	K = base.I32_wrap_i64(j(v(aJ)>>(uint(N)%64))) ^ au
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = base.I32_wrap_i64(j(v(aI)>>(uint(N)%64))) & K
	av = ar + bB<<(uint(as)%32)
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 8)))
	*I(p.Add(a, v(u(c))+72)) = base.I32_wrap_i64(aK) & H
	*I(p.Add(a, v(u(c))+76)) = base.I32_wrap_i64(j(v(aK)>>(uint(N)%64))) & K
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 48, 8)))
	cc = *J(p.Add(a, v(u(c))+80))
	aL = ca & cc
	*I(p.Add(a, v(u(c))+68)) = base.I32_wrap_i64(j(v(aL)>>(uint(N)%64))) & K
	*I(p.Add(a, v(u(c))+64)) = base.I32_wrap_i64(aL) & H
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = G
	*I(p.Add(a, v(u(c))+100)) = G
	*I(p.Add(a, v(u(c))+96)) = c + 72
	*I(p.Add(a, v(u(c))+92)) = G
	*I(p.Add(a, v(u(c))+104)) = c + 64
	cd = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+48)) = cd
	ce = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+40)) = ce
	*I(p.Add(a, v(u(c))+88)) = c + 80
	cf = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+32)) = cf
	bE = Fn25761(m, c+aq, c+40, c+32)
	a = m.M
	if bE == G {
		aw = 1
		goto D
	}
	cg = *J(p.Add(a, v(u(c))+72))
	aM = cg & cb
	*I(p.Add(a, v(u(c))+56)) = base.I32_wrap_i64(aM) & H
	*I(p.Add(a, v(u(c))+60)) = base.I32_wrap_i64(j(v(aM)>>32)) & K
	S = 0
	*I(p.Add(a, v(u(c))+108)) = S
	*I(p.Add(a, v(u(c))+100)) = S
	*I(p.Add(a, v(u(c))+96)) = c + 64
	*I(p.Add(a, v(u(c))+92)) = S
	*I(p.Add(a, v(u(c))+104)) = c + 56
	ch = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+24)) = ch
	ci = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+16)) = ci
	*I(p.Add(a, v(u(c))+88)) = c + 72
	cj = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+8)) = cj
	bF = Fn25761(m, c+24, c+16, c+8)
	a = m.M
	aw = bF ^ 1
D:
	m.G0 = c + 112
	if aw == 0 {
		z = o
		A = s
		goto e
	}
	bG = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 4)))
	bI = *I(p.Add(a, v(u(l0))+40))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 332, 4)))
	Fn25842(m, d+336, bG, o, bH, ap, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 6936, 4)))
	if T == 0 {
		goto f
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bM == 0 {
		goto f
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 244, 4)))
	if bN == 0 {
		goto f
	}
	ax = *I(p.Add(a, u(r)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bO != 0 {
		goto E
	}
	*I(p.Add(a, v(u(d))+16)) = ax
	bP = Fn9423(m, d+80, 256, 1441904, d+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
f:
	aN = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(d))+72)) = aN
	*J(p.Add(a, v(u(d))+8)) = aN
	ay = Fn25784(m, l0, d+336, aj, d+8, d+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if (base.B2i32(ay == 0)|s)&1 != 0 {
		z = o
		A = s
		goto e
	}
	bU = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 12, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	V = *I(p.Add(a, v(u(L))+4))
	if u(bV-V) < 136 {
		goto F
	}
	*I(p.Add(a, v(u(L))+4)) = V + 136
	t = V
G:
	if t == 0 {
		goto H
	}
	base.MemoryCopy(m, t, o, i(136))
H:
	Fn25815(m, l0, t)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 96, 4))) = t
	z = t
	A = 1
e:
	az = an + -24
	if az != 0 {
		an = az
		o = z
		r = r + 24
		s = A
		goto C
	}
c:
	m.G0 = d + 496
	return
a:
	return
n:
	X = base.I32_popcnt(g)
	if 1 < u(X) {
		goto I
	}
	k = (g + -1) & h
k:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aT+k<<2)), 0, 4)))
	if Y == 0 {
		y = k
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == 0 {
		y = k
		goto d
	}
	w = Z
J:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == h {
		goto K
	}
	if 1 < u(X) {
		goto L
	}
	P = x & (g + -1)
l:
	if P == k {
		goto m
	}
	y = k
	goto d
I:
	if u(h) < u(g) {
		k = h
		goto k
	}
	aS = base.I32_rem_u_s(h, g)
	k = aS
	goto k
M:
	y = k
	goto d
m:
	aa = *I(p.Add(a, u(w)))
	if aa != 0 {
		w = aa
		goto J
	}
	goto M
K:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if b2 == l1 {
		n = w
		goto j
	}
	goto m
L:
	if u(x) < u(g) {
		P = x
		goto l
	}
	aU = base.I32_rem_u_s(x, g)
	P = aU
	goto l
b:
	a8 = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if -1 < a9 {
		goto N
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	Fn9058(m, ba)
	a = m.M
N:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
o:
	aY = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aY != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = d
	aZ = Fn9042(m, i(b3))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto p
t:
	a5 = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if -1 < a6 {
		goto O
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn9058(m, a7)
	a = m.M
O:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto b
r:
	ae = ac
	goto s
u:
	if !(u(l) <= u(h)) {
		q = l
		D = h
		goto g
	}
	bb = base.I32_rem_u_s(h, l)
	q = l
	D = bb
	goto g
v:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = be
	*I(p.Add(a, u(Q))) = e
	goto h
w:
	if u(E) < u(q) {
		R = E
		goto i
	}
	bd = base.I32_rem_u_s(E, q)
	R = bd
	goto i
y:
	*I(p.Add(a, v(u(n))+28)) = 0
	goto z
A:
	aE = W
	goto B
E:
	*I(p.Add(a, v(u(d))+36)) = ax
	*I(p.Add(a, v(u(d))+32)) = l5
	bR = Fn9423(m, d+80, 256, 1441900, d+32)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto f
F:
	bW = Fn52150(m, L, 136)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		t = bW
		goto G
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29126(m *base.Module, l0 int32) int32 {
	a := m.M
	var aL, c, aM, am, aN, an, aO, aP, aQ, aR, aS, aT, aU, w, aV, ao i
	var aW, aX, d, aY, aZ, x, ap, a0, y, aq, g, ar, z, a1, a2, a3 i
	var as, n, a4, A, C, a5, a6, D, at, r, au, E, av, F, a7, G i
	var H, a8, K, L, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, e, bm, bn, N, aw, bo, O, ax, h, ay, P, bp, bq, br, az i
	var o, bs, Q, R, bt, bu, S, aA, s, aB, T, aC, V, bv, W, X i
	var bw, Y, Z, bx, by, bz, bA, bB, bC, bD, bE, bF, f, bG, bH, aa i
	var aD, bI, ab, aE, l, aF, ac, bJ, bK, bL, aG, q, bM, ad, ae, bN i
	var bO, af, aH, t, aI, ag, aJ, ah, bP, ai, aj, bQ, ak, al, bR, bS i
	var bT, bU, bV, bW, bX, aK, bY i
	var bZ, b0, b1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aX, bb, be, bg, bl, bx, bA, bC, bR, bU, bW, bY
	aL = m.G0
	c = aL - 32
	m.G0 = c
	aM = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aM+384)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aN&15 != 0 {
		goto p
	}
	an = 0
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(an), base.Ui32(i(10))))
	if aO == an {
		goto q
	}
p:
	aP = Fn9547(m, l0, 0)
	a = m.M
q:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(aQ)
	*I(p.Add(a, v(u(l0))+92)) = 763
	*I(p.Add(a, v(u(l0))+100)) = 248717
	aR = *I(p.Add(a, v(u(l0))+28))
	switch aR {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
r:
	Fn29127(m, l0, am, 769)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+28))
	if aT != 0 {
		goto r
	}
e:
	aK = 0
	*B(p.Add(a, v(u(l0))+108)) = b(aK)
	*I(p.Add(a, v(u(l0))+96)) = 806
	*I(p.Add(a, v(u(l0))+104)) = 248717
	bY = Fn9550(m, l0)
	a = m.M
	m.G0 = c + 32
	return aK
f:
	*I(p.Add(a, v(u(l0))+28)) = 2
	aU = *I(p.Add(a, v(u(l0))+32))
	w = aU + 3128
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aV&15 != 0 {
		goto s
	}
	ao = 0
	aW = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(ao), base.Ui32(i(10))))
	if aW == ao {
		goto t
	}
s:
	aX = Fn9547(m, w, 0)
	a = m.M
t:
	d = Fn9626(m, c+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = 0
	ap = Fn64572(m, aZ, 65536, x, x)
	a = m.M
	if ap == x {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 3
u:
	a0 = *I(p.Add(a, u(d)))
	y = 0
	aq = Fn64572(m, a0, 2, y, y)
	a = m.M
	if aq == y {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 10054
v:
	g = 0
w:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[13]))), 0, 1))))
	if ar == 47 {
		goto g
	}
	if ar == 92 {
		goto g
	}
	g = g + -1
	goto w
a:
	return 0
x:
	f = Fn9626(m, c+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aa = 0
	aD = Fn64572(m, bH, 65536, aa, aa)
	a = m.M
	if aD == aa {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 3
y:
	bI = *I(p.Add(a, u(f)))
	ab = 0
	aE = Fn64572(m, bI, 2, ab, ab)
	a = m.M
	if aE == ab {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 10048
z:
	l = 0
A:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[13]))), 0, 1))))
	if aF == 47 {
		goto h
	}
	if aF == 92 {
		goto h
	}
	l = l + -1
	goto A
g:
	z = 0
	if g != -5 {
		n = z
		goto b
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[14]))), 0, 1))))
	if a1 != 112 {
		n = z
		goto b
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 1))))
	if a2 != 108 {
		n = z
		goto b
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[16]))), 0, 1))))
	if a3 == 95 {
		goto B
	}
	as = 0
C:
	n = as
b:
	if n == 0 {
		goto i
	}
	a4 = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, a4, 512, A, A)
	a = m.M
	if C == A {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = n
	a5 = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = a5
i:
	a6 = *I(p.Add(a, u(d)))
	D = 0
	at = Fn64572(m, a6, 128, D, D)
	a = m.M
	if at == D {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 795
D:
	r = 35
E:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[17]))), 0, 1))))
	if au == 47 {
		goto j
	}
	if au == 92 {
		goto j
	}
	E = -1
	av = r + E
	if av != E {
		r = av
		goto E
	}
	F = E
F:
	a7 = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, a7, 64, G, G)
	a = m.M
	if H == G {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 34 - F
	*I(p.Add(a, u(H))) = F + 508540
G:
	a8 = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, a8, 256, K, K)
	a = m.M
	if L == K {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 4
	*I(p.Add(a, u(L))) = 248717
H:
	a9 = *I(p.Add(a, v(u(l0))+32))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ba
	bb = Fn9627(m, d, 10054, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto I
	}
	bg = Fn9629(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l0))+32))
	Fn24131(m, bi, 1053)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(l0))+32))
	bl = Fn9550(m, bk+3128)
	a = m.M
	e = Fn9626(m, c+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = 0
	aw = Fn64572(m, bn, 65536, N, N)
	a = m.M
	if aw == N {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 3
J:
	bo = *I(p.Add(a, u(e)))
	O = 0
	ax = Fn64572(m, bo, 2, O, O)
	a = m.M
	if ax == O {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 10050
K:
	h = 0
L:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[13]))), 0, 1))))
	if ay == 47 {
		goto k
	}
	if ay == 92 {
		goto k
	}
	h = h + -1
	goto L
B:
	as = 305676
	goto C
I:
	bd = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = Fn9629(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
j:
	F = r
	goto F
k:
	P = 0
	if h != -5 {
		o = P
		goto c
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[14]))), 0, 1))))
	if bp != 112 {
		o = P
		goto c
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[15]))), 0, 1))))
	if bq != 108 {
		o = P
		goto c
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[16]))), 0, 1))))
	if br == 95 {
		goto M
	}
	az = 0
N:
	o = az
c:
	if o == 0 {
		goto l
	}
	bs = *I(p.Add(a, u(e)))
	Q = 0
	R = Fn64572(m, bs, 512, Q, Q)
	a = m.M
	if R == Q {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = o
	bt = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = bt
l:
	bu = *I(p.Add(a, u(e)))
	S = 0
	aA = Fn64572(m, bu, 128, S, S)
	a = m.M
	if aA == S {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 800
O:
	s = 35
P:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[17]))), 0, 1))))
	if aB == 47 {
		goto m
	}
	if aB == 92 {
		goto m
	}
	T = -1
	aC = s + T
	if aC != T {
		s = aC
		goto P
	}
	V = T
Q:
	bv = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, bv, 64, W, W)
	a = m.M
	if X == W {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 34 - V
	*I(p.Add(a, u(X))) = V + 508540
R:
	bw = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, bw, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 4
	*I(p.Add(a, u(Z))) = 248717
S:
	bx = Fn9627(m, e, 10050, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto T
	}
	bC = Fn9629(m, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn29127(m, l0, am, 801)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+28))
	if bF == 2 {
		goto f
	}
	goto x
M:
	az = 305676
	goto N
T:
	bz = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn9629(m, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
m:
	V = s
	goto Q
h:
	ac = 0
	if l != -5 {
		q = ac
		goto d
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[14]))), 0, 1))))
	if bJ != 112 {
		q = ac
		goto d
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[15]))), 0, 1))))
	if bK != 108 {
		q = ac
		goto d
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[16]))), 0, 1))))
	if bL == 95 {
		goto U
	}
	aG = 0
V:
	q = aG
d:
	if q == 0 {
		goto n
	}
	bM = *I(p.Add(a, u(f)))
	ad = 0
	ae = Fn64572(m, bM, 512, ad, ad)
	a = m.M
	if ae == ad {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = q
	bN = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = bN
n:
	bO = *I(p.Add(a, u(f)))
	af = 0
	aH = Fn64572(m, bO, 128, af, af)
	a = m.M
	if aH == af {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 804
W:
	t = 35
X:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[17]))), 0, 1))))
	if aI == 47 {
		goto o
	}
	if aI == 92 {
		goto o
	}
	ag = -1
	aJ = t + ag
	if aJ != ag {
		t = aJ
		goto X
	}
	ah = ag
Y:
	bP = *I(p.Add(a, u(f)))
	ai = 0
	aj = Fn64572(m, bP, 64, ai, ai)
	a = m.M
	if aj == ai {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 34 - ah
	*I(p.Add(a, u(aj))) = ah + 508540
Z:
	bQ = *I(p.Add(a, u(f)))
	ak = 0
	al = Fn64572(m, bQ, 256, ak, ak)
	a = m.M
	if al == ak {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = 4
	*I(p.Add(a, u(al))) = 248717
aa:
	bR = Fn9627(m, f, 10048, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto ab
	}
	bW = Fn9629(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto e
U:
	aG = 305676
	goto V
ab:
	bT = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = Fn9629(m, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
o:
	ah = t
	goto Y
}
func Fn36809(m *base.Module, l0 int32) float64 {
	a := m.M
	var C, aj, c, ak, E, al, am, F, an, ao, ap, aq, ar, as, G, at i
	var H, au, av, K, aw, ax, ay, az, aA, aB, L, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, o, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, q, a9 i
	var ba, N, bb, bc, bd, r, be, bf, O, bg, bh, bi, P, Q, bj, bk i
	var bl, bm, bn, bo, s, bp, bq, br, R, bs, bt, bu, bv, bw, S, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, t, T, bS, bT, bU, bV, w, U, bW, bX, bY, bZ i
	var b0, b1, g, b2, V, b3, b4, h, b5, W, b6, b7, b8, b9, x, X i
	var ca, cb, cc, y, Y, cd, ce, cf, cg, ch, k, ci, Z, cj, l, ck i
	var aa, cl i
	var ab, cm, ac, cn, ad, co, cp, cq, cr j
	var n, ae, z, af, ag, cs, e, A, ah, ai d
	_, _ = bZ, cg
	C = 0
	aj = m.G0
	c = aj - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(C)
	*I(p.Add(a, v(u(c))+104)) = C
	*I(p.Add(a, v(u(c))+100)) = 15060140
	*J(p.Add(a, v(u(c))+92)) = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 4)))
	F = m.T0[am].(func(*base.Module, i, i) i)(m, E, c+92)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto g
	}
	ao = m.G1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+384)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8964, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 72, 4)))
	if ar != 3 {
		goto l
	}
	as = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(as)
	ai = d(0)
m:
	l = c + 92
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ck != 1 {
		goto n
	}
	aa = 0
	*I(p.Add(a, v(u(l))+12)) = aa
	*B(p.Add(a, v(u(l))+16)) = b(aa)
	cl = *I(p.Add(a, u(l)))
	Fn9058(m, cl)
	a = m.M
	*J(p.Add(a, u(l))) = 0
n:
	m.G0 = c + 112
	return ai
h:
	k = c + 72
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ci != 1 {
		goto o
	}
	Z = 0
	*I(p.Add(a, v(u(k))+12)) = Z
	*B(p.Add(a, v(u(k))+16)) = b(Z)
	cj = *I(p.Add(a, u(k)))
	Fn9058(m, cj)
	a = m.M
	*J(p.Add(a, u(k))) = 0
o:
	ai = ah
	goto m
e:
	y = *I(p.Add(a, v(u(c))+60))
	Y = 0
	*I(p.Add(a, v(u(c))+60)) = Y
	if y == Y {
		goto p
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	m.T0[ce].(func(*base.Module, i))(m, y)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
p:
	cg = Fn35208(m, c+68)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ah = A
	goto h
c:
	x = *I(p.Add(a, v(u(c))+52))
	X = 0
	*I(p.Add(a, v(u(c))+52)) = X
	if x == X {
		A = e
		goto e
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	m.T0[cb].(func(*base.Module, i))(m, x)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	A = e
	goto e
q:
	b7 = Fn40999(m, bM, bL, bK, bP, ag, c+40, l0+106)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if b7 == 0 {
		goto r
	}
	b9 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(b9)
	e = d(0)
	goto c
g:
	b4 = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 92
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if b5 != 1 {
		goto s
	}
	W = 0
	*I(p.Add(a, v(u(h))+12)) = W
	*B(p.Add(a, v(u(h))+16)) = b(W)
	b6 = *I(p.Add(a, u(h)))
	Fn9058(m, b6)
	a = m.M
	*J(p.Add(a, u(h))) = 0
s:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
b:
	return d(0)
l:
	G = 0
	*B(p.Add(a, v(u(c))+88)) = b(G)
	*I(p.Add(a, v(u(c))+84)) = G
	*I(p.Add(a, v(u(c))+80)) = 15060140
	*J(p.Add(a, v(u(c))+72)) = 0
	at = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 144, 4)))
	K = m.T0[av].(func(*base.Module, i, i) i)(m, H, c+72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	ax = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8964, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 72, 4)))
	if aA != 3 {
		goto t
	}
	aB = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aB)
i:
	ah = d(0)
	goto h
d:
	b1 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 72
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if b2 != 1 {
		goto u
	}
	V = 0
	*I(p.Add(a, v(u(g))+12)) = V
	*B(p.Add(a, v(u(g))+16)) = b(V)
	b3 = *I(p.Add(a, u(g)))
	Fn9058(m, b3)
	a = m.M
	*J(p.Add(a, u(g))) = 0
u:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto g
v:
	f = Fn9012(m, 48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
	base.MemoryFill(m, f+4, i(0), i(40))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = aQ
	*I(p.Add(a, v(u(o))+184)) = f
	*I(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+60)) = 0
	aR = m.G1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+384)), 0, 4)))
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 664, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto f
	}
	aX = Fn36553(m, aS, aV, F, c+64, c+60, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	if aX == 0 {
		goto w
	}
	aZ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aZ)
	A = d(0)
	goto e
t:
	L = *I(p.Add(a, v(u(l0))+116))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 106, 1))))
	if aD != 0 {
		goto x
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 106, 1))))
	if aF != 1 {
		goto y
	}
x:
	aG = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aG)
	goto i
y:
	if F == 0 {
		goto z
	}
	if K != 0 {
		goto v
	}
z:
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 664, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+32)) = aJ
	Fn52178(m, 1815, 0, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	aM = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	goto i
f:
	bV = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	U = 0
	*I(p.Add(a, v(u(c))+60)) = U
	if w == U {
		goto A
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	m.T0[bX].(func(*base.Module, i))(m, w)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
A:
	bZ = Fn35208(m, c+68)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto d
w:
	*I(p.Add(a, v(u(c))+52)) = 0
	a0 = m.G1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+384)), 0, 4)))
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 664, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn36553(m, a1, a4, K, c+56, c+52, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto B
	}
	a8 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a8)
	e = d(0)
	goto c
a:
	bR = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	T = 0
	*I(p.Add(a, v(u(c))+52)) = T
	if t == T {
		goto C
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	m.T0[bT].(func(*base.Module, i))(m, t)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
C:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto f
B:
	ab = 0
	q = *I(p.Add(a, v(u(c))+64))
	if q == 0 {
		ac = ab
		goto D
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+-48)), 0, 4)))
	N = q + ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	cm = m.T0[bc].(func(*base.Module, i) j)(m, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = cm
D:
	r = *I(p.Add(a, v(u(c))+56))
	if r == 0 {
		ad = ab
		goto E
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+-48)), 0, 4)))
	O = r + bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 12, 4)))
	cn = m.T0[bh].(func(*base.Module, i) j)(m, O)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = cn
E:
	P = base.I32_wrap_i64(ac)
	Q = base.I32_wrap_i64(ad)
	if P == Q {
		goto F
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 664, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = Q
	*I(p.Add(a, v(u(c))+20)) = P
	*I(p.Add(a, v(u(c))+16)) = bl
	Fn52178(m, 3033, 0, c+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bo)
	e = d(0)
	goto c
F:
	s = *I(p.Add(a, v(u(c))+64))
	if s != 0 {
		goto G
	}
	z = d(6.370986e+06)
j:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(bv) < 3 {
		ag = z
		goto k
	}
	bw = *I(p.Add(a, v(u(l0))+116))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 128, 4)))
	af = m.T0[by].(func(*base.Module, i) d)(m, S)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(l0))+116))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 106, 1))))
	if bC != 1 {
		goto H
	}
	bD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bD)
	e = d(0)
	goto c
G:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 116, 4)))
	n = m.T0[bq].(func(*base.Module, i) d)(m, s)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+64))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 120, 4)))
	ae = m.T0[bt].(func(*base.Module, i) d)(m, R)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if base.F64_eq(n, ae) != 0 {
		z = n
		goto j
	}
	z = base.F64_div(base.F64_add(base.F64_add(n, n), ae), d(3))
	goto j
k:
	bK = *I(p.Add(a, v(u(c))+52))
	bL = *I(p.Add(a, v(u(c))+60))
	bM = *I(p.Add(a, v(u(c))+64))
	bN = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 664, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto q
H:
	if base.F64_le(af, d(0)) == 0 {
		ag = af
		goto k
	}
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 664, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = bG
	Fn52178(m, 3706, 0, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bJ)
	e = d(0)
	goto c
r:
	cs = *D(p.Add(a, v(u(c))+40))
	e = cs
	goto c
}
func Fn37070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c, g, af, k, l, t, a6, a7, a8, ag, a9, ah, ai, ba, L i
	var bb, n, w, bc, bd, aj, N, O, be, ak, al, bf, P, Q, R, am i
	var an, bg, bh, S, ao, o, T, ap, aq, ar, bi, bj, x, bk, bl, U i
	var as, at, bm, bn, bo, au, V, bp, av, bq, C, br, aw, bs, bt, bu i
	var bv, E, bw, bx, by, bz, bA, bB, bC, ax, q, W, ay, az, aA, bD i
	var bE, y, bF, bG, X, aB, aC, bH, bI, bJ, aD, Y, bK, aE, bL, aF i
	var bM, aG, bN, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW, bX, bY, bZ i
	var z, A, b0, b1, b2, f, b3, aH, b4, b5, b6, b7, b8, Z, aI, b9 i
	var F, ca, aJ, aK, cb, cc, aL, aM, aN, cd, ce, aO, aP, aa, G, ab i
	var e, cf, cg, ac, ch, ci, aQ, aR, cj, ck, K, aS, aT, ad, cl, cm i
	var cn, co, aU, cp, cq, aV, cr, cs, aW, ct, aX, cu, ae, cv, aY, cw i
	var aZ, cx, s i
	var cy, cz, cA, cB, cC, cD, cE, cF d
	var a0, cG, cH, cI, a1, a2, a3, cJ, a4 j
	_, _, _ = b3, b7, ca
	a5 = m.G0
	c = a5 - 336
	m.G0 = c
	g = 1
	af = 24
	k = l1 + af
	l = l2 + af
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(cy, cz) != 0 {
		t = g
		goto b
	}
	cA = *D(p.Add(a, v(u(k))+8))
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8)))
	if base.F64_gt(cA, cB) != 0 {
		t = g
		goto b
	}
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	cD = *D(p.Add(a, v(u(l))+16))
	if base.F64_lt(cC, cD) != 0 {
		t = g
		goto b
	}
	cE = *D(p.Add(a, v(u(k))+16))
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	if base.F64_gt(cE, cF) != 0 {
		t = g
		goto b
	}
	t = 0
b:
	if t != 0 {
		s = g
		goto a
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if a6&1 != 0 {
		s = g
		goto a
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if a7&1 != 0 {
		s = g
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	a9 = *I(p.Add(a, v(u(l1))+12))
	ah = ag + a9*44
	ai = *I(p.Add(a, v(u(l1))+16))
	if -1 < ai {
		goto m
	}
	L = ah + 4
n:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, v(u(l0))+4))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	aj = *I(p.Add(a, v(u(l0))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = O
	*I(p.Add(a, v(u(c))+328)) = N
	be = *I(p.Add(a, v(u(l2))+12))
	ak = ag + be*44
	al = *I(p.Add(a, v(u(l2))+16))
	if -1 < al {
		goto o
	}
	P = ak + 4
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, v(u(c))+324)) = R
	*I(p.Add(a, v(u(c))+320)) = Q
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+316)) = bg
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+312)) = bh
	S = 0
	*I(p.Add(a, v(u(c))+308)) = S
	*I(p.Add(a, v(u(c))+304)) = S
	*I(p.Add(a, v(u(c))+300)) = S
	ao = c + 328
	o = c + 308
	T = c + 304
	ap = c + 300
	aq = c + 316
	ar = c + 312
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bj = *I(p.Add(a, v(u(l1))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bi + bj*x
	bk = *I(p.Add(a, u(ao)))
	bl = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bk + bl*x + x
	U = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = U + x
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = U
	as = U
q:
	at = *I(p.Add(a, u(o)))
	bm = *I(p.Add(a, u(ap)))
	if at == bm {
		au = as
		goto r
	}
	bn = Fn30875(m, an, at, l1+x, l, w)
	a = m.M
	if bn != 0 {
		goto s
	}
	bo = *I(p.Add(a, u(T)))
	au = bo
r:
	*I(p.Add(a, u(o))) = au
	C = 1
	*B(p.Add(a, v(u(c))+296)) = b(C)
	*I(p.Add(a, v(u(c))+292)) = O
	*I(p.Add(a, v(u(c))+288)) = N
	br = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = br
	Fn29670(m, c+284, C)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = aw
	*I(p.Add(a, v(u(c))+304)) = aw + 24
	Fn29670(m, c+284, 1)
	a = m.M
t:
	bs = *I(p.Add(a, v(u(c))+304))
	bt = *I(p.Add(a, v(u(c))+300))
	if bs == bt {
		s = C
		goto a
	}
	bu = *I(p.Add(a, v(u(c))+308))
	bv = Fn30875(m, 0-an, bu, k, l, w)
	a = m.M
	if bv != 0 {
		s = C
		goto a
	}
	E = 0
	*B(p.Add(a, v(u(c))+280)) = b(E)
	bw = 1
	*B(p.Add(a, v(u(c))+276)) = b(bw)
	*I(p.Add(a, v(u(c))+272)) = O
	*I(p.Add(a, v(u(c))+268)) = N
	bx = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = bx
	by = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = by
	bz = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bz
	bA = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bA
	*I(p.Add(a, v(u(c))+248)) = l1
	bB = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+244)) = bB
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+240)) = bC
	*I(p.Add(a, v(u(c))+236)) = E
	*I(p.Add(a, v(u(c))+232)) = E
	*I(p.Add(a, v(u(c))+228)) = E
	ax = c + 320
	q = c + 236
	W = c + 232
	ay = c + 228
	az = c + 244
	aA = c + 240
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bE = *I(p.Add(a, v(u(l2))+72))
	y = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bD + bE*y
	bF = *I(p.Add(a, u(ax)))
	bG = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = bF + bG*y + y
	X = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = X + y
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = X
	aB = X
u:
	aC = *I(p.Add(a, u(q)))
	bH = *I(p.Add(a, u(ay)))
	if aC == bH {
		aD = aB
		goto v
	}
	bI = Fn30875(m, am, aC, l2+y, k, w)
	a = m.M
	if bI != 0 {
		goto w
	}
	bJ = *I(p.Add(a, u(W)))
	aD = bJ
v:
	*I(p.Add(a, u(q))) = aD
	aF = 1
	*B(p.Add(a, v(u(c))+224)) = b(aF)
	*I(p.Add(a, v(u(c))+220)) = R
	*I(p.Add(a, v(u(c))+216)) = Q
	bM = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bM
	Fn29670(m, c+212, aF)
	a = m.M
	aG = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aG
	*I(p.Add(a, v(u(c))+232)) = aG + 24
	Fn29670(m, c+212, 1)
	a = m.M
x:
	bN = *I(p.Add(a, v(u(c))+232))
	bO = *I(p.Add(a, v(u(c))+228))
	if bN == bO {
		goto h
	}
	bP = *I(p.Add(a, v(u(c))+236))
	bQ = Fn30875(m, 0-am, bP, l, k, w)
	a = m.M
	if bQ != 0 {
		goto h
	}
	bR = *I(p.Add(a, v(u(l1))+12))
	bS = *I(p.Add(a, v(u(l2))+12))
	if bR == bS {
		goto y
	}
	bT = *I(p.Add(a, v(u(c))+244))
	z = bT
c:
	A = 0
	*B(p.Add(a, v(u(c))+208)) = b(A)
	*B(p.Add(a, v(u(c))+204)) = b(A)
	*I(p.Add(a, v(u(c))+200)) = R
	*I(p.Add(a, v(u(c))+196)) = Q
	b0 = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = b0
	b1 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+188)) = b1
	b2 = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = b2
	*I(p.Add(a, v(u(c))+180)) = z
	*I(p.Add(a, v(u(c))+176)) = l2
	f = c + 24
	a0 = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = a0
	*J(p.Add(a, v(u(f))+8)) = a0
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 2))) = h(A)
	*I(p.Add(a, v(u(f))+32)) = -1
	*B(p.Add(a, v(u(f))+28)) = b(A)
	*I(p.Add(a, v(u(f))+24)) = A
	*I(p.Add(a, u(f))) = 10841320
	b3 = Fn31732(m, c+64)
	a = m.M
	aH = -1
	*I(p.Add(a, v(u(c))+84)) = aH
	*I(p.Add(a, v(u(c))+68)) = aj
	*I(p.Add(a, v(u(c))+140)) = aH
	*I(p.Add(a, v(u(c))+124)) = aj
	b4 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = b4
	cG = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = cG
	b5 = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+136)) = b5
	cH = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = cH
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	b7 = Fn31729(m, c+248, c+176, f, bc, w, n)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto z
	}
	Z = 16
	aI = c + Z
	b9 = m.G0
	F = b9 - Z
	m.G0 = F
	Fn31705(m, F+8, n)
	a = m.M
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = cI
	ca = Fn31744(m, aI, b6)
	a = m.M
	m.G0 = F + Z
	aJ = c + 8
	aK = *I(p.Add(a, v(u(n))+4))
	cb = *I(p.Add(a, v(u(n))+16))
	cc = *I(p.Add(a, v(u(n))+20))
	aL = cb + cc
	aM = base.I32_div_u_s(aL, i(26))
	aN = aK + aM<<2
	cd = *I(p.Add(a, v(u(n))+8))
	if cd != aK {
		goto A
	}
	aO = 0
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4))) = aO
	*I(p.Add(a, u(aJ))) = aN
	a1 = *J(p.Add(a, v(u(c))+16))
	a2 = 32
	a3 = j(v(a1) >> (uint(a2) % 64))
	cJ = *J(p.Add(a, v(u(c))+8))
	a4 = j(v(cJ) >> (uint(a2) % 64))
	aP = base.I32_wrap_i64(a4)
	aa = base.I32_wrap_i64(a3)
	G = base.I32_wrap_i64(a1)
C:
	ab = 0
D:
	e = aa + ab
	if e == aP {
		goto g
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 4)))
	if cf != cg {
		goto E
	}
	ac = 0
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if ch == ci {
		K = ac
		goto d
	}
	aQ = *I(p.Add(a, v(u(e))+40))
	aR = *I(p.Add(a, v(u(e))+24))
	if aR != 4 {
		goto i
	}
	if aQ != 1 {
		goto i
	}
	cj = *I(p.Add(a, v(u(e))+96))
	aS = base.B2i32(cj == 1)
F:
	if aS != 0 {
		goto e
	}
g:
	aX = base.B2i32(e != aP) & base.B2i32(a3 != a4)
	*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))) = b(aX)
	if aX != 0 {
		goto G
	}
	cu = *I(p.Add(a, v(u(c))+244))
	ae = cu
j:
	cv = *I(p.Add(a, v(u(c))+236))
	aY = 24
	*I(p.Add(a, v(u(c))+236)) = cv + aY
	cw = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = cw + aY
	aZ = 1
	*I(p.Add(a, v(u(c))+244)) = ae + aZ
	Fn29670(m, c+212, aZ)
	a = m.M
	cx = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = cx + 1
	goto x
a:
	m.G0 = c + 336
	return s
m:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	L = ba + ai*24
	goto n
o:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 28, 4)))
	P = bf + al*24
	goto p
s:
	V = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = V + 24
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bp + av
	*I(p.Add(a, u(T))) = V
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bq + av
	as = V
	goto q
G:
	s = 0
	goto a
w:
	Y = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = Y + 24
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aE = 1
	*I(p.Add(a, u(az))) = bK + aE
	*I(p.Add(a, u(W))) = Y
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, u(aA))) = bL + aE
	aB = Y
	goto u
h:
	cq = *I(p.Add(a, v(u(c))+308))
	aV = 24
	*I(p.Add(a, v(u(c))+308)) = cq + aV
	cr = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = cr + aV
	cs = *I(p.Add(a, v(u(c))+316))
	aW = 1
	*I(p.Add(a, v(u(c))+316)) = cs + aW
	Fn29670(m, c+284, aW)
	a = m.M
	ct = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = ct + 1
	goto t
y:
	r = *I(p.Add(a, v(u(c))+244))
	bU = *I(p.Add(a, v(u(l1))+16))
	bV = *I(p.Add(a, v(u(l2))+16))
	if bU != bV {
		z = r
		goto c
	}
	if bd&1 == 0 {
		z = r
		goto c
	}
	bW = *I(p.Add(a, v(u(c))+240))
	bX = *I(p.Add(a, v(u(c))+312))
	if bW == bX+1 {
		ae = r
		goto j
	}
	bY = *I(p.Add(a, v(u(c))+316))
	if bY != 0 {
		z = r
		goto c
	}
	bZ = *I(p.Add(a, v(u(l1))+84))
	if bZ+-2 <= r {
		ae = r
		goto j
	}
	z = r
	goto c
z:
	return 0
A:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = ce + (aL-aM*26)*152
	goto B
H:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aa = cp
	G = G + 4
	goto C
e:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aU = ab + 152
	if 3952-aa+co != aU {
		ab = aU
		goto D
	}
	goto H
E:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if ad != 4 {
		goto k
	}
	if aT != 2 {
		goto k
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 4)))
	if cl != 2 {
		goto f
	}
	goto e
d:
	aS = K
	goto F
i:
	if aR != 3 {
		K = ac
		goto d
	}
	if aQ != 1 {
		K = ac
		goto d
	}
	ck = *I(p.Add(a, v(u(e))+96))
	K = base.B2i32(ck == 1)
	goto d
f:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 1))))
	if cn != 1 {
		goto g
	}
	goto e
k:
	if ad != 3 {
		goto l
	}
	if aT != 2 {
		goto l
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 4)))
	if cm != 2 {
		goto f
	}
	goto e
l:
	if 1 < u(ad+-3) {
		goto g
	}
	goto f
	goto f
}
func Fn42203(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var U, E, r, V, W, a, e, k, l, n, s, X, Y, Z, ak, aa d
	var ab, ac, al, F, ad, ae, G, H, af, K, ag, L, am, ah, an, N d
	var c, ao, t, w, ap, aq, ar, as, f, ai, O, x, P, at, au, y d
	var z, av, aw, ax, ay, h d
	var az, g, A, aA, aB, aC, aD, aE, aj, B, Q, aF, o, R, aG, C i
	var S, aH, q, T, aI i
	var aJ j
	_, _ = aD, aE
	U = d(0)
	az = m.G0
	g = az - 32
	m.G0 = g
	E = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_le(E, U) == 0 {
		goto d
	}
	A = Fn41819(m, g+16, -34)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8))) = 408021893364
	*I(p.Add(b, v(u(g))+4)) = 562326
	*I(p.Add(b, u(g))) = 246263
	Fn41820(m, A, g)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = d(1)
	V = base.F64_div(E, base.F64_add(base.F64_sqrt(base.F64_sub(r, E)), r))
	W = d(2)
	a = base.F64_div(V, base.F64_sub(W, V))
	e = base.F64_mul(a, a)
	k = base.F64_mul(a, e)
	l = base.F64_mul(a, k)
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 88, 8))) = base.F64_mul(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-1.7518165784832451)), d(-2.4))), d(1.9634920634920634)), l)
	*D(p.Add(b, v(u(l1))+40)) = base.F64_mul(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-28.188500881834216)), d(-9.485714285714286))), d(6.792063492063492)), l)
	n = base.F64_mul(a, l)
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 96, 8))) = base.F64_mul(base.F64_add(base.F64_mul(a, d(3.5144460477793813)), d(-2.3301587301587303)), n)
	*D(p.Add(b, v(u(l1))+48)) = base.F64_mul(base.F64_add(base.F64_mul(a, d(-23.22238255571589)), d(13.250793650793652)), n)
	s = base.F64_mul(a, n)
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 104, 8))) = base.F64_mul(s, d(2.8496841430174764))
	*D(p.Add(b, v(u(l1))+56)) = base.F64_mul(s, d(27.011268237934903))
	*D(p.Add(b, v(u(l1))+80)) = base.F64_mul(k, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-4.474779541446208)), d(1.6))), d(1.619047619047619))), d(-1.7333333333333334)))
	*D(p.Add(b, v(u(l1))+32)) = base.F64_mul(k, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(26.03668430335097)), d(-12.019047619047619))), d(-3.8857142857142857))), d(3.7333333333333334)))
	*D(p.Add(b, v(u(l1))+72)) = base.F64_mul(e, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-1.6105820105820106)), d(2.86984126984127))), d(-1.4444444444444444))), d(-1.0666666666666667))), d(1.6666666666666667)))
	*D(p.Add(b, v(u(l1))+24)) = base.F64_mul(e, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(2.458201058201058)), d(8.584126984126984))), d(-5.044444444444444))), d(-1.6))), d(2.3333333333333335)))
	X = d(0.6666666666666666)
	Y = d(-2)
	*D(p.Add(b, v(u(l1))+64)) = base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.9824338624338624)), d(0.7111111111111111))), d(-1.8222222222222222))), d(1.3333333333333333))), X)), Y))
	Z = d(-0.6666666666666666)
	*D(p.Add(b, v(u(l1))+16)) = base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-4.228148148148148)), d(0.5777777777777777))), d(2.577777777777778))), Y)), Z)), W))
	ak = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 160, 8))) = base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.20875661375661375)), d(-0.4409722222222222))), d(0.22777777777777777))), d(0.3125))), Z)), d(0.5)))
	*D(p.Add(b, v(u(l1))+112)) = base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-0.15905919312169312)), d(0.158203125))), d(0.002777777777777778))), d(-0.3854166666666667))), X)), d(-0.5)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 168, 8))) = base.F64_mul(e, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-1.0248393063822752)), d(0.44603174603174606))), d(0.38680555555555557))), d(-0.6))), d(0.2708333333333333)))
	*D(p.Add(b, v(u(l1))+120)) = base.F64_mul(e, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.2890188388723545)), d(-0.4380952380952381))), d(0.3034722222222222))), d(-0.06666666666666667))), d(-0.020833333333333332)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 176, 8))) = base.F64_mul(k, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.9237378747795415)), d(0.5603050595238095))), d(-0.7357142857142858))), d(0.25416666666666665)))
	*D(p.Add(b, v(u(l1))+128)) = base.F64_mul(k, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-0.06138668430335097)), d(0.046651785714285715))), d(0.04404761904761905))), d(-0.035416666666666666)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 184, 8))) = base.F64_mul(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.9096203979276896)), d(-1.0654761904761905))), d(0.30729786706349205)), l)
	*D(p.Add(b, v(u(l1))+136)) = base.F64_mul(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.11439745921516754)), d(0.021825396825396824))), d(-0.02726314484126984)), l)
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 192, 8))) = base.F64_mul(base.F64_add(base.F64_mul(a, d(-1.713007555715889)), d(0.4306671626984127)), n)
	*D(p.Add(b, v(u(l1))+144)) = base.F64_mul(base.F64_add(base.F64_mul(a, d(0.027268468414301746)), d(-0.02841641865079365)), n)
	aa = base.F64_mul(s, d(0.6650675310896665))
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 200, 8))) = aa
	*D(p.Add(b, v(u(l1))+152)) = base.F64_mul(s, d(-0.03233083094085698))
	ab = base.F64_mul(base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.00390625)), d(0.015625))), d(0.25))), r), base.F64_div(ak, base.F64_add(a, r)))
	*D(p.Add(b, u(l1))) = ab
	aj = l1 + 64
	ac = d(0)
	al = *D(p.Add(b, base.MemoryEA(m, v(u(aj)), 40, 8)))
	F = *D(p.Add(b, base.MemoryEA(m, v(u(l0+72)), 0, 8)))
	ad = base.F64_add(F, F)
	ae = Fn11986(m, ad)
	b = m.M
	Q = 32
	H = al
	K = ac
	L = ac
	B = Q
	G = H
	af = K
	ag = L
f:
	if B == -8 {
		goto g
	}
	am = *D(p.Add(b, base.MemoryEA(m, v(u(aj+B)), 0, 8)))
	ah = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(ae, ae), G), ag), am)
	Q = B + -8
	H = ah
	K = ah
	L = G
	B = Q
	G = H
	af = K
	ag = L
	goto f
c:
	return
e:
	aC = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 4))) = 10891920
	aD = Fn8971(m, A+8)
	b = m.M
	aE = Fn8959(m, A)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto c
h:
	c = base.F64_add(N, N)
	aF = m.G0
	o = aF - 16
	m.G0 = o
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto i
	}
	if u(R) < 1044816030 {
		f = d(1)
		goto a
	}
	ao = Fn11982(m, c, d(0))
	b = m.M
	f = ao
a:
	m.G0 = o + 16
	S = 0
	O = U
	P = aa
	C = S
	ai = O
	x = P
j:
	if C == -40 {
		goto k
	}
	at = *D(p.Add(b, base.MemoryEA(m, v(u(l1+192+C)), 0, 8)))
	S = C + -8
	O = x
	P = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(f, f), x), ai), at)
	C = S
	ai = O
	x = P
	goto j
g:
	an = Fn11987(m, ad)
	b = m.M
	N = base.F64_add(base.F64_mul(af, an), F)
	goto h
i:
	if !(u(R) < 2146435072) {
		f = base.F64_sub(c, c)
		goto a
	}
	aG = Fn11984(m, c, o)
	b = m.M
	t = *D(p.Add(b, base.MemoryEA(m, v(u(o)), 8, 8)))
	w = *D(p.Add(b, u(o)))
	switch aG & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ap = Fn11982(m, w, t)
	b = m.M
	f = ap
	goto a
n:
	as = Fn11985(m, w, t, 1)
	b = m.M
	f = as
	goto a
m:
	ar = Fn11982(m, w, t)
	b = m.M
	f = base.F64_neg(ar)
	goto a
l:
	aq = Fn11985(m, w, t, 1)
	b = m.M
	f = base.F64_neg(aq)
	goto a
k:
	aH = m.G0
	q = aH - 16
	m.G0 = q
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto o
	}
	if u(T) < 1045430272 {
		h = c
		goto b
	}
	au = Fn11985(m, c, d(0), 0)
	b = m.M
	h = au
b:
	m.G0 = q + 16
	*D(p.Add(b, v(u(l1))+8)) = base.F64_mul(base.F64_add(N, base.F64_mul(h, x)), base.F64_neg(ab))
	m.G0 = g + 32
	return
o:
	if !(u(T) < 2146435072) {
		h = base.F64_sub(c, c)
		goto b
	}
	aI = Fn11984(m, c, q)
	b = m.M
	y = *D(p.Add(b, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(b, u(q)))
	switch aI & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	av = Fn11985(m, z, y, 1)
	b = m.M
	h = av
	goto b
r:
	ay = Fn11982(m, z, y)
	b = m.M
	h = base.F64_neg(ay)
	goto b
q:
	ax = Fn11985(m, z, y, 1)
	b = m.M
	h = base.F64_neg(ax)
	goto b
p:
	aw = Fn11982(m, z, y)
	b = m.M
	h = aw
	goto b
}
func Fn43716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aR, b, o, aS, aT, aU, q, ah, ai, aV, aj, d, e, c, aW, aX i
	var aY, A, aZ, ak, a0, a1, C, a2, D, al, am, an, ao, r, a3, s i
	var ap, aq, a4, a5, a6, a7, a8, ar, E, F, a9, ba, bb, bc, l, bd i
	var be, G, as, bf, H, at, K, au, bg, L, av, t, aw, N, ax, O i
	var bh, P, Q, bi, R, S, bj, bk, bl, bm, bn, bo, bp, ay, bq, br i
	var T, U, w, az, V, bs, aA, bt, aB, aC, bu, aD, bv, bw, aE, bx i
	var aF, x, y, aG, f, g, h, by, bz, bA, n, bB, bC, W, aH, bD i
	var X, aI, Y, aJ, bE, Z, aK, z, aL, aa, aM, ab, bF, ac, ad, bG i
	var ae, af, aN, bH, aO, bI, aP, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, aQ, ag, bU, bV i
	var bW, bX, bY, bZ, b0 j
	_, _, _, _, _, _, _, _ = bj, bm, bo, bJ, bM, bP, bR, bU
	aR = m.G0
	b = aR - 352
	m.G0 = b
	o = Fn43551(m, b+64, l5, -1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = Fn43552(m, o, l0, 0, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto p
	}
	q = 0
	ah = base.B2i32(l1 == q)
	ai = base.B2i32(l3 == q)
	aV = m.G1
	aj = q
	d = q
	e = 2
q:
	if aj&1 != 0 {
		goto f
	}
	c = Fn43578(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4)))
	A = m.T0[aY].(func(*base.Module, i) i)(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	switch A + -33 {
	case 0, 9:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	ak = 0
	if A == 4 {
		f = ak
		g = d
		h = e
		goto b
	}
	if A == 15 {
		f = ak
		g = d
		h = e
		goto b
	}
g:
	aG = 1
	f = base.B2i32(u(aG) < u(e)) | l6&base.B2i32(e == aG)
	g = d
	h = e
b:
	by = *I(p.Add(a, u(c)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 40, 4)))
	m.T0[bz].(func(*base.Module, i))(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	aj = f
	d = g
	e = h
	goto q
e:
	bU = Fn43554(m, o)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	m.G0 = b + 352
	return ag
u:
	bR = Fn9629(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	bT = *I(p.Add(a, u(aN)))
	if bT == 14 {
		goto v
	}
	aQ = 4
w:
	ag = aQ
	goto e
a:
	bO = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bP = Fn43554(m, o)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
c:
	return 0
p:
	n = Fn9626(m, b+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = 0
	aH = Fn64572(m, bC, 65536, W, W)
	a = m.M
	if aH == W {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 1
x:
	bD = *I(p.Add(a, u(n)))
	X = 0
	aI = Fn64572(m, bD, 2, X, X)
	a = m.M
	if aI == X {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 10958
y:
	Y = 513253
z:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aJ == 47 {
		goto h
	}
	if aJ == 92 {
		goto h
	}
	Y = Y + -1
	goto z
d:
	f = ah&(ai&(base.B2i32(l2 != q)&(l6^1))) | x
	g = d
	h = y
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	aE = Fn44935(m, l2, bv, bw, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aE != 0 {
		goto A
	}
	aF = 1
B:
	x = base.B2i32(aE != 0)
	y = aF
	goto d
j:
	f = 1
	g = d
	h = aD
	goto b
k:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 52, 4)))
	T = 1866
	U = 0
	w = -40
C:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[5]))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[6]))), 0, 4)))
	if T < V {
		goto l
	}
	if az+V <= T {
		goto l
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	aA = 2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+(T-V)<<(uint(aA)%32)+U<<(uint(aA)%32))), 0, 4)))
	aC = bt
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 1305876
	*I(p.Add(a, v(u(b))+32)) = l0
	Fn52179(m, 1866, aC, 0, b+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = 3
	goto j
E:
	ay = 17708184
	goto k
f:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bc < 2 {
		ag = e
		goto e
	}
	l = Fn9626(m, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = 0
	as = Fn64572(m, be, 65536, G, G)
	a = m.M
	if as == G {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 2
F:
	bf = *I(p.Add(a, u(l)))
	H = 0
	at = Fn64572(m, bf, 2, H, H)
	a = m.M
	if at == H {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 10820
G:
	K = 513253
H:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if au == 47 {
		goto m
	}
	if au == 92 {
		goto m
	}
	K = K + -1
	goto H
s:
	if l6 == 0 {
		goto g
	}
	aD = 0
	goto j
r:
	if u(e) < 2 {
		goto I
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	if an != 0 {
		goto J
	}
	goto E
t:
	if l1 == 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	C = Fn44935(m, l1, a0, a1, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if C != 0 {
		goto L
	}
	D = 1
M:
	al = 0
	am = base.B2i32(C != al)
	if l2 == al {
		x = am
		y = D
		goto d
	}
	if C != 0 {
		x = am
		y = D
		goto d
	}
	goto i
K:
	if l2 != 0 {
		goto i
	}
	x = 0
	y = 1
	goto d
L:
	D = 3
	goto M
I:
	ao = 1
	if l6 == 0 {
		goto N
	}
	f = ao
	g = d
	h = 0
	goto b
J:
	ay = an + 1756
	goto k
N:
	r = Fn44950(m, l4, c+200)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if !(0 <= r) {
		f = ao
		g = d
		h = 3
		goto b
	}
	s = c + -224
	if l1 != 0 {
		goto O
	}
	ap = 0
	E = ap
	F = ap
P:
	if (ai|d)&1 != 0 {
		f = E
		g = d
		h = F
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	bX = m.T0[ba].(func(*base.Module, i) j)(m, s)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = bX
	*I(p.Add(a, u(l3))) = r
	f = ah | E
	g = 1
	h = F
	goto b
O:
	aq = Fn44908(m, l1, r)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 4)))
	bW = m.T0[a6].(func(*base.Module, i) j)(m, s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn43718(m, l1, r, bW)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aq != 0 {
		goto Q
	}
	ar = 0
R:
	E = base.B2i32(aq != 0)
	F = ar
	goto P
Q:
	ar = 3
	goto R
m:
	bg = *I(p.Add(a, u(l)))
	L = 0
	av = Fn64572(m, bg, 128, L, L)
	a = m.M
	if av == L {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 4588
S:
	t = 26
T:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[18]))), 0, 1))))
	if aw == 47 {
		goto n
	}
	if aw == 92 {
		goto n
	}
	N = -1
	ax = t + N
	if ax != N {
		t = ax
		goto T
	}
	O = N
U:
	bh = *I(p.Add(a, u(l)))
	P = 0
	Q = Fn64572(m, bh, 64, P, P)
	a = m.M
	if Q == P {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 25 - O
	*I(p.Add(a, u(Q))) = O + 513228
V:
	bi = *I(p.Add(a, u(l)))
	R = 0
	S = Fn64572(m, bi, 256, R, R)
	a = m.M
	if S == R {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 22
	*I(p.Add(a, u(S))) = 341795
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	bj = Fn9627(m, l, 10820, b+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto X
	}
	bo = Fn9629(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ag = e
	goto e
n:
	O = t
	goto U
X:
	bl = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = Fn9629(m, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
Y:
	aC = 433701
	goto D
l:
	aB = w + 4
	if aB != 0 {
		U = az + U
		w = aB
		goto C
	}
	goto Y
A:
	aF = 3
	goto B
h:
	bE = *I(p.Add(a, u(n)))
	Z = 0
	aK = Fn64572(m, bE, 128, Z, Z)
	a = m.M
	if aK == Z {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 4425
Z:
	z = 26
aa:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[18]))), 0, 1))))
	if aL == 47 {
		goto o
	}
	if aL == 92 {
		goto o
	}
	aa = -1
	aM = z + aa
	if aM != aa {
		z = aM
		goto aa
	}
	ab = aa
ab:
	bF = *I(p.Add(a, u(n)))
	ac = 0
	ad = Fn64572(m, bF, 64, ac, ac)
	a = m.M
	if ad == ac {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 25 - ab
	*I(p.Add(a, u(ad))) = ab + 513228
ac:
	bG = *I(p.Add(a, u(n)))
	ae = 0
	af = Fn64572(m, bG, 256, ae, ae)
	a = m.M
	if af == ae {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = 22
	*I(p.Add(a, u(af))) = 341795
ad:
	aN = o + 4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = bH + -1
	if 16 < u(aO) {
		aP = 0
		goto ae
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aO<<2)), 11000264, 4)))
	aP = bI
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aP
	bJ = Fn9627(m, n, 10958, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto af
	}
	goto u
o:
	ab = z
	goto ab
af:
	bL = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = Fn9629(m, n)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
v:
	aQ = 3
	goto w
}
func Fn45250(m *base.Module, l0 int32) {
	a := m.M
	var V, at, c, au, av, q, aw, ax, ay, az, aA, aB, aC, d, aD, aE i
	var r, W, aF, s, X, f, Y, t, aG, aH, aI, Z, h, aJ, w, x i
	var aK, aL, y, aa, n, ab, z, ac, A, aM, C, D, aN, E, F, aO i
	var aP, aQ, aR, ad, aS, aT, aU, aV, aW, aX, aY, aZ, e, a0, a1, G i
	var ae, a2, H, af, g, ag, K, a3, a4, a5, ah, l, a6, L, N, a7 i
	var a8, O, ai, o, aj, P, ak, Q, a9, R, S, ba, T, U, bb, bc i
	var al, bd, be, bf, bg, bh, bi, bj, bk, bl, am, bm, bn, bo, an, bp i
	var bq, br, ao, bs, bt, bu, ap, bv, aq, bw, bx, ar, by, bz, as, bA i
	var bB, bC, bD, bE, bF, bG j
	_, _, _, _, _, _, _, _, _, _ = au, aS, aV, aY, bd, bg, bi, bk, bp, bw
	V = 0
	at = m.G0
	c = at - 144
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(V)
	*I(p.Add(a, v(u(c))+136)) = V
	*I(p.Add(a, v(u(c))+132)) = 15060140
	*J(p.Add(a, v(u(c))+124)) = 0
	au = Fn45239(m, l0, c+124)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(c))+128))
	if q != 0 {
		goto p
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	if aw == 0 {
		goto b
	}
p:
	bB = *J(p.Add(a, v(u(c))+132))
	*J(p.Add(a, v(u(c))+112)) = bB
	*I(p.Add(a, v(u(c))+108)) = q
	ax = *I(p.Add(a, v(u(c))+124))
	*I(p.Add(a, v(u(c))+104)) = ax
	*I(p.Add(a, v(u(c))+100)) = 11015340
	ay = 0
	*B(p.Add(a, v(u(c))+120)) = b(ay)
	az = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+96, az, c+100)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto h
	}
	aB = *I(p.Add(a, v(u(c))+96))
	if aB == 0 {
		goto c
	}
	aC = *I(p.Add(a, k[19]))
	if u(aC) < 3 {
		goto d
	}
	if q == 0 {
		goto q
	}
	d = Fn9626(m, c+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	W = Fn64572(m, aE, 65536, r, r)
	a = m.M
	if W == r {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 3
r:
	aF = *I(p.Add(a, u(d)))
	s = 0
	X = Fn64572(m, aF, 2, s, s)
	a = m.M
	if X == s {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 15145
s:
	f = 30
t:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if Y == 47 {
		goto i
	}
	if Y == 92 {
		goto i
	}
	f = f + -1
	goto t
b:
	bz = i(*B(p.Add(a, v(u(c))+140)))
	if bz != 1 {
		goto u
	}
	as = 0
	*I(p.Add(a, v(u(c))+136)) = as
	*B(p.Add(a, v(u(c))+140)) = b(as)
	bA = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, bA)
	a = m.M
u:
	m.G0 = c + 144
	return
c:
	*I(p.Add(a, v(u(c))+100)) = 11015340
	bx = i(*B(p.Add(a, v(u(c))+120)))
	if bx != 1 {
		goto b
	}
	ar = 0
	*I(p.Add(a, v(u(c))+116)) = ar
	*B(p.Add(a, v(u(c))+120)) = b(ar)
	by = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, by)
	a = m.M
	goto b
v:
	aq = *I(p.Add(a, v(u(c))+96))
	if aq == 0 {
		goto c
	}
	bw = Fn9550(m, aq+3128)
	a = m.M
	goto c
g:
	bt = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))))
	if bu != 1 {
		goto w
	}
	ap = 0
	*I(p.Add(a, v(u(c))+136)) = ap
	*B(p.Add(a, v(u(c))+140)) = b(ap)
	bv = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, bv)
	a = m.M
w:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	return
h:
	bq = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11015340
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if br != 1 {
		goto x
	}
	ao = 0
	*I(p.Add(a, v(u(c))+116)) = ao
	*B(p.Add(a, v(u(c))+120)) = b(ao)
	bs = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, bs)
	a = m.M
	*J(p.Add(a, v(u(c))+104)) = 0
x:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto g
a:
	bo = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if an == 0 {
		goto y
	}
	bp = Fn9550(m, an+3128)
	a = m.M
y:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto h
d:
	am = *I(p.Add(a, v(u(c))+96))
	bm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9064, 1))) = b(bm)
	Fn24131(m, am, 1317)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto v
z:
	bk = Fn9629(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
q:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, v(u(c))+16)) = aX
	aY = Fn9423(m, c+64, 32, 53951, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = Fn9626(m, c+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = 0
	ae = Fn64572(m, a1, 65536, G, G)
	a = m.M
	if ae == G {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 3
A:
	a2 = *I(p.Add(a, u(e)))
	H = 0
	af = Fn64572(m, a2, 2, H, H)
	a = m.M
	if af == H {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 15145
B:
	g = 30
C:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[20]))), 0, 1))))
	if ag == 47 {
		goto j
	}
	if ag == 92 {
		goto j
	}
	g = g + -1
	goto C
i:
	t = 0
	if f == 23 {
		goto D
	}
	if f != 16 {
		h = t
		goto e
	}
D:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if aG != 112 {
		h = t
		goto e
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if aH != 108 {
		h = t
		goto e
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[23]))), 0, 1))))
	if aI == 95 {
		goto E
	}
	Z = 0
F:
	h = Z
e:
	if h == 0 {
		goto k
	}
	aJ = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, aJ, 512, w, w)
	a = m.M
	if x == w {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = h
	aK = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aK
k:
	aL = *I(p.Add(a, u(d)))
	y = 0
	aa = Fn64572(m, aL, 128, y, y)
	a = m.M
	if aa == y {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 1215
G:
	n = 30
H:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[20]))), 0, 1))))
	if ab == 47 {
		goto l
	}
	if ab == 92 {
		goto l
	}
	z = -1
	ac = n + z
	if ac != z {
		n = ac
		goto H
	}
	A = z
I:
	aM = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aM, 64, C, C)
	a = m.M
	if D == C {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 29 - A
	*I(p.Add(a, u(D))) = A + 516291
J:
	aN = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, aN, 256, E, E)
	a = m.M
	if F == E {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 24
	*I(p.Add(a, u(F))) = 165377
K:
	aO = Fn9694(m, c+124)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto m
	}
	aQ = *I(p.Add(a, v(u(c))+96))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 6208, 4)))
	*I(p.Add(a, v(u(c))+44)) = aR
	ad = 968652
	*I(p.Add(a, v(u(c))+40)) = ad
	*I(p.Add(a, v(u(c))+36)) = aO
	*I(p.Add(a, v(u(c))+32)) = ad
	aS = Fn9627(m, d, 15145, c+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto m
	}
	goto z
E:
	Z = 305676
	goto F
m:
	aU = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn9629(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
l:
	A = n
	goto I
j:
	K = 0
	if g == 23 {
		goto L
	}
	if g != 16 {
		l = K
		goto f
	}
L:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[21]))), 0, 1))))
	if a3 != 112 {
		l = K
		goto f
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[22]))), 0, 1))))
	if a4 != 108 {
		l = K
		goto f
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[23]))), 0, 1))))
	if a5 == 95 {
		goto M
	}
	ah = 0
N:
	l = ah
f:
	if l == 0 {
		goto n
	}
	a6 = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, a6, 512, L, L)
	a = m.M
	if N == L {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = l
	a7 = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = a7
n:
	a8 = *I(p.Add(a, u(e)))
	O = 0
	ai = Fn64572(m, a8, 128, O, O)
	a = m.M
	if ai == O {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1220
O:
	o = 30
P:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[20]))), 0, 1))))
	if aj == 47 {
		goto o
	}
	if aj == 92 {
		goto o
	}
	P = -1
	ak = o + P
	if ak != P {
		o = ak
		goto P
	}
	Q = P
Q:
	a9 = *I(p.Add(a, u(e)))
	R = 0
	S = Fn64572(m, a9, 64, R, R)
	a = m.M
	if S == R {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 29 - Q
	*I(p.Add(a, u(S))) = Q + 516291
R:
	ba = *I(p.Add(a, u(e)))
	T = 0
	U = Fn64572(m, ba, 256, T, T)
	a = m.M
	if U == T {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 24
	*I(p.Add(a, u(U))) = 165377
S:
	bb = *I(p.Add(a, v(u(c))+96))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 6208, 4)))
	*I(p.Add(a, v(u(c))+12)) = bc
	al = 454597
	*I(p.Add(a, v(u(c))+8)) = al
	*I(p.Add(a, u(c))) = al
	*I(p.Add(a, v(u(c))+4)) = c + 64
	bd = Fn9627(m, e, 15145, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto T
	}
	bi = Fn9629(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
M:
	ah = 305676
	goto N
T:
	bf = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn9629(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
o:
	Q = o
	goto Q
}
func Fn48054(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, A, c, E, F, G, e, H, f, K, C, L, N, O, P i
	var Q, R, T, U, V, W, X, g, Y, h, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, k, al, l, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, n, ay, o, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, q, aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, s, aY, t, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, w, bb, x, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, y, bo, bp, bq, br, bs, bt, bu, z, bv, bw, bx, by, bz, bA i
	var bB, d, bC, bD, bE, bF, bG, bH, bI, bJ i
	var B, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	var bZ, b0 j
	_ = F
	D = m.G0
	b = D - 32
	m.G0 = b
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = B
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	A = l0 + 44
	base.MemoryFill(m, A, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11029352
	c = l0 + 4
	Fn48055(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn12400(m, l0+8, 18388572)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 929233)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 405223)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	C = 0
	Fn48023(m, c, C, e, f, C)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, u(f)))
	Fn9058(m, V)
	a = m.M
j:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto k
	}
	X = *I(p.Add(a, u(e)))
	Fn9058(m, X)
	a = m.M
k:
	g = Fn11138(m, b+20, 928405)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 405079)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto l
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ah {
		goto m
	}
	ai = *I(p.Add(a, u(h)))
	Fn9058(m, ai)
	a = m.M
m:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto n
	}
	ak = *I(p.Add(a, u(g)))
	Fn9058(m, ak)
	a = m.M
n:
	k = Fn11138(m, b+20, 970926)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 458395)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto o
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < au {
		goto p
	}
	av = *I(p.Add(a, u(l)))
	Fn9058(m, av)
	a = m.M
p:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aw {
		goto q
	}
	ax = *I(p.Add(a, u(k)))
	Fn9058(m, ax)
	a = m.M
q:
	n = Fn11138(m, b+20, 780104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 1474784)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	Fn48023(m, c, 3, n, o, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto r
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aH {
		goto s
	}
	aI = *I(p.Add(a, u(o)))
	Fn9058(m, aI)
	a = m.M
s:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aJ {
		goto t
	}
	aK = *I(p.Add(a, u(n)))
	Fn9058(m, aK)
	a = m.M
t:
	q = Fn11138(m, b+20, 985051)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = Fn11138(m, b+8, 1474755)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	Fn48023(m, c, 4, q, r, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto u
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aU {
		goto v
	}
	aV = *I(p.Add(a, u(r)))
	Fn9058(m, aV)
	a = m.M
v:
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aW {
		goto w
	}
	aX = *I(p.Add(a, u(q)))
	Fn9058(m, aX)
	a = m.M
w:
	s = Fn11138(m, b+20, 861878)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	t = Fn11138(m, b+8, 329861)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	Fn48023(m, c, 5, s, t, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto x
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a7 {
		goto y
	}
	a8 = *I(p.Add(a, u(t)))
	Fn9058(m, a8)
	a = m.M
y:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a9 {
		goto z
	}
	ba = *I(p.Add(a, u(s)))
	Fn9058(m, ba)
	a = m.M
z:
	w = Fn11138(m, b+20, 914157)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	x = Fn11138(m, b+8, 373119)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto h
	}
	Fn48023(m, c, 6, w, x, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto A
	}
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bk {
		goto B
	}
	bl = *I(p.Add(a, u(x)))
	Fn9058(m, bl)
	a = m.M
B:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bm {
		goto C
	}
	bn = *I(p.Add(a, u(w)))
	Fn9058(m, bn)
	a = m.M
C:
	y = Fn11138(m, b+20, 307567)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn25388(m, A, y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto D
	}
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bt {
		goto E
	}
	bu = *I(p.Add(a, u(y)))
	Fn9058(m, bu)
	a = m.M
E:
	z = Fn11138(m, b+20, 1527558)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn25388(m, A, z)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto F
	}
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bI {
		goto G
	}
	bJ = *I(p.Add(a, u(z)))
	Fn9058(m, bJ)
	a = m.M
G:
	m.G0 = b + 32
	return l0
a:
	bA = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11029400
	bB = m.G0
	d = bB - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bC {
		goto H
	}
	bD = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bD)
	a = m.M
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	bE = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, bE)
	a = m.M
	bF = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bF)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	bG = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bG {
		goto I
	}
	bH = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bH)
	a = m.M
I:
	m.G0 = d + 16
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	return 0
b:
	Q = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto J
	}
	T = *I(p.Add(a, u(e)))
	Fn9058(m, T)
	a = m.M
J:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
i:
	N = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto K
	}
	P = *I(p.Add(a, u(f)))
	Fn9058(m, P)
	a = m.M
K:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto b
c:
	ae = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < af {
		goto L
	}
	ag = *I(p.Add(a, u(g)))
	Fn9058(m, ag)
	a = m.M
L:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
l:
	ab = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ac {
		goto M
	}
	ad = *I(p.Add(a, u(h)))
	Fn9058(m, ad)
	a = m.M
M:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto c
d:
	ar = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < as {
		goto N
	}
	at = *I(p.Add(a, u(k)))
	Fn9058(m, at)
	a = m.M
N:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
o:
	ao = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ap {
		goto O
	}
	aq = *I(p.Add(a, u(l)))
	Fn9058(m, aq)
	a = m.M
O:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto d
e:
	aE = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aF {
		goto P
	}
	aG = *I(p.Add(a, u(n)))
	Fn9058(m, aG)
	a = m.M
P:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
r:
	aB = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aC {
		goto Q
	}
	aD = *I(p.Add(a, u(o)))
	Fn9058(m, aD)
	a = m.M
Q:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto e
f:
	aR = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aS {
		goto R
	}
	aT = *I(p.Add(a, u(q)))
	Fn9058(m, aT)
	a = m.M
R:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
u:
	aO = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aP {
		goto S
	}
	aQ = *I(p.Add(a, u(r)))
	Fn9058(m, aQ)
	a = m.M
S:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto f
g:
	a4 = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a5 {
		goto T
	}
	a6 = *I(p.Add(a, u(s)))
	Fn9058(m, a6)
	a = m.M
T:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
x:
	a1 = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a2 {
		goto U
	}
	a3 = *I(p.Add(a, u(t)))
	Fn9058(m, a3)
	a = m.M
U:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto g
h:
	bh = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bi {
		goto V
	}
	bj = *I(p.Add(a, u(w)))
	Fn9058(m, bj)
	a = m.M
V:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
A:
	be = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bf {
		goto W
	}
	bg = *I(p.Add(a, u(x)))
	Fn9058(m, bg)
	a = m.M
W:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto h
D:
	bq = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < br {
		goto X
	}
	bs = *I(p.Add(a, u(y)))
	Fn9058(m, bs)
	a = m.M
X:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
F:
	bx = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < by {
		goto Y
	}
	bz = *I(p.Add(a, u(z)))
	Fn9058(m, bz)
	a = m.M
Y:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
}
func Fn53740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, b, aa, E, F, e, n, ab, o, G, ac, c, r, t, ad i
	var ae, af, H, ag, K, ah, ai, aj, ak, f, al, am, an, ao, w, ap i
	var aq, ar, as, x, L, at, y, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, g, aF, N, q, aG, O, aH, aI, aJ, h, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, P, Q, a1 i
	var R, a2, a3, S, a4, a5, a6, a7, a8, T, a9, d, ba, z, bb, bc i
	var bd, be, bf, bg, bh, bi, A, bj, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, l, bD, bE, bF, bG i
	var bH, bI, bJ, s, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, C, W, bW, bX, bY, bZ, b0, b1 j
	var b2, b3, b4, b5, b6, D, X, b7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y, ar, aw, aA, aD, aS, aZ, a2, a5, a8, bd, bh, bq, bA, bR, bS
	_, _, _ = bT, bU, bV
	Y = 0
	Z = m.G0
	b = Z - 96
	m.G0 = b
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	bO = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = 6
	bP = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	bQ = base.I64_rem_u_s(bO*1048577+base.I64_extend_i32_u(i(u(E)>>(uint(F)%32)))^1653893711, bP)
	e = aa + base.I32_wrap_i64(bQ)*9120
	n = e + E<<(uint(F)%32)&4032 + 504
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4544, 4)))
	switch ab + -1 {
	case 0, 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
	bR = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	o = 0
d:
	G = Fn53741(m, e, l0, b+76, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G == 0 {
		R = o
		goto g
	}
	c = G
	r = o
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if t == 0 {
		goto t
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if ad != ae {
		goto u
	}
	af = base.AtomicLoad32_8u(m, t, i(32))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	ag = *I(p.Add(a, v(u(c))+80))
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(24), 4)))))
	if H != K {
		goto v
	}
	if af != 0 {
		goto w
	}
v:
	if H == K {
		goto x
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	ai = Fn53742(m, e, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		o = r
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 100000
	ak = m.G0
	f = ak - 16
	m.G0 = f
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	if C < 1 {
		goto h
	}
	W = base.I64_div_u_s(C, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = W
	bW = W*3294967296 + C
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(bW)
	al = m.G1
y:
	am = Fn9094(m, f, f)
	a = m.M
	if am != -1 {
		goto h
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al+28)), 0, 4)))
	if an == 27 {
		goto y
	}
h:
	m.G0 = f + 16
	o = r
	goto d
r:
	bV = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
q:
	bU = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
p:
	bT = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
o:
	bS = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
z:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 96
	return s
A:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	Fn57688(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 0
	bJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bJ + 1
	s = bI
	goto c
i:
	ba = base.AtomicLoad32_8u(m, c, i(20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	bb = m.G1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+376)), 0, 4)))
	bd = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, z, i(20), 4))), base.Ui32(bc)))
	be = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(i(1))))
	if be|268435456 != -1 {
		goto B
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	Fn57688(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bi + 1
B:
	A = i(*B(p.Add(a, v(u(c))+21)))
	if u(A+-1) < 2 {
		goto j
	}
	if A == 5 {
		goto j
	}
	if A == 0 {
		goto z
	}
	Fn58989(m, 1434845, 501420, 575)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a7 = 16
	a8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 3389
	*I(p.Add(a, v(u(b))+68)) = 513838
	b3 = *J(p.Add(a, v(u(b))+68))
	*J(p.Add(a, v(u(b))+16)) = b3
	T = e + 192
	Fn53641(m, T, b+a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = T
	goto i
k:
	Fn58989(m, 0, 513838, 3409)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 3402
	*I(p.Add(a, v(u(b))+60)) = 513838
	b2 = *J(p.Add(a, v(u(b))+60))
	*J(p.Add(a, v(u(b))+24)) = b2
	S = c + 240
	Fn53641(m, S, b+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), base.Ui32(i(1))))
	d = S
	goto i
g:
	a2 = Fn54535(m, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		o = R
		goto d
	}
a:
	return 0
E:
	R = P
	goto g
x:
	ao = *I(p.Add(a, v(u(c))+64))
	if ao != 0 {
		goto F
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	ap = m.G1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+376)), 0, 4)))
	ar = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, w, i(20), 4))), base.Ui32(aq)))
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(i(1))))
	if as|268435456 == -1 {
		goto A
	}
	s = 0
	goto c
F:
	x = i(*B(p.Add(a, v(u(c))+21)))
	if x == 5 {
		goto G
	}
	if 7 < u(x) {
		goto k
	}
	L = i(1) << (uint(x) % 32)
	if L&6 != 0 {
		goto C
	}
	if L&217 == 0 {
		goto k
	}
	Fn58989(m, 0, 513838, 3383)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if r&1 != 0 {
		goto D
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+376)), 0, 4)))
	aw = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, y, i(20), 4))), base.Ui32(av)))
	ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(i(1))))
	if ax|268435456 != -1 {
		goto H
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	Fn57688(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = aB + 1
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 3296
	*I(p.Add(a, v(u(b))+88)) = 513838
	aC = *I(p.Add(a, v(u(l0))+4))
	bX = j(*U(p.Add(a, u(l0))))
	bY = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+40)) = bY
	aD = 0
	aE = *I(p.Add(a, k[25]))
	bZ = j(*U(p.Add(a, k[26])))
	b0 = base.I64_rem_u_s(bX*1048577+base.I64_extend_i32_u(i(u(aC)>>6))^1653893711, bZ)
	g = aE + base.I32_wrap_i64(b0)*9120
	Fn52839(m, g+32, b+40)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = 0
	q = Fn53741(m, g, l0, N, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 21, 1))))
	if u(O+-1) < 2 {
		goto I
	}
	if O != 0 {
		goto J
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = 1
	Q = Fn53741(m, e, l0, b+76, 4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Q != 0 {
		c = Q
		r = P
		goto s
	}
	goto E
e:
	aU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), u(aU))
	aV = base.AtomicLoad32_8u(m, g, i(60))
	if aV != 1 {
		goto f
	}
	aW = 0
	base.AtomicStore32_8(m, g, i(60), aW)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = a0 + 1
	goto f
l:
	*I(p.Add(a, v(u(b))+84)) = 3303
	*I(p.Add(a, v(u(b))+80)) = 513838
	b1 = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, v(u(b))+32)) = b1
	Fn53641(m, h, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn53646(m, q, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto f
	}
	aN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(aN))
	aO = base.AtomicLoad32_8u(m, h, i(16))
	if aO != 1 {
		goto e
	}
	aP = 0
	base.AtomicStore32_8(m, h, i(16), aP)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = aT + 1
	goto e
J:
	h = q + 240
	goto l
I:
	aI = *I(p.Add(a, k[25]))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 23, 1))))
	h = aI + aJ*9120 + 192
	goto l
j:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	if b4 != 0 {
		goto K
	}
	b5 = Fn7923(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+96)) = b5
K:
	bl = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bl))
	bm = base.AtomicLoad32_8u(m, d, i(16))
	if bm != 1 {
		goto L
	}
	bn = 0
	base.AtomicStore32_8(m, d, i(16), bn)
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = br + 1
L:
	Fn53743(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if ba != 1 {
		s = c
		goto c
	}
m:
	*I(p.Add(a, v(u(b))+56)) = 3438
	*I(p.Add(a, v(u(b))+52)) = 513838
	b6 = *J(p.Add(a, v(u(b))+52))
	*J(p.Add(a, v(u(b))+8)) = b6
	Fn53641(m, d, b+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = base.AtomicLoad32_8u(m, c, i(20))
	bv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bv))
	bw = base.AtomicLoad32_8u(m, d, i(16))
	if bw != 1 {
		goto M
	}
	bx = 0
	base.AtomicStore32_8(m, d, i(16), bx)
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 0
	bB = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bB + 1
M:
	if bu != 1 {
		s = c
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 100000
	bC = m.G0
	l = bC - 16
	m.G0 = l
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	if D < 1 {
		goto n
	}
	X = base.I64_div_u_s(D, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = X
	b7 = X*3294967296 + D
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = u(b7)
	bD = m.G1
N:
	bE = Fn9094(m, l, l)
	a = m.M
	if bE != -1 {
		goto n
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bD+28)), 0, 4)))
	if bF == 27 {
		goto N
	}
n:
	m.G0 = l + 16
	goto m
	goto m
}
func Fn57729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, bC, c, au, o, bD, av, d, bE, Z, aa, ab, bF, q, aw, t i
	var bG, ax, r, ay, az, aA, aB, w, bH, l, bI, ac, f, aC, aD, aE i
	var bJ, aF, bK, aG, aH, aI, aJ, bL, x, y, bM, n, aK, ad, z, aL i
	var aM, aN, A, aO, aP, aQ, bN, bO, bP, bQ, bR, C, aR, aS, aT, D i
	var aU, aV, aW, bS, bT, bU, bV, bW, bX, aX, aY, e, bY, aZ, ae, bZ i
	var b0, b1, af, a0, a1, a2, ag, b2, b3, ah, ai, aj, b4, ak, b5, b6 i
	var b7, a3, b8, b9, ca, cb, cc, a4, cd, a5, ce, cf, a6, cg, ch, ci i
	var cj, al, E, s, am, ck, cl, an, a7, a8, a9, ba, bb, ao, bc, cm i
	var bd, be, bf, bg, F, ap, cn, co, bh, cp, bi, bj, cq, G, bk, bl i
	var bm, bn, aq, cr, bo, bp, bq, br, K, ar, cs, ct, bs, cu, bt, bu i
	var bv, cv, cw, as, cx, cy, bw, cz, cA, cB, L, cC, cD, cE, bx, cF i
	var cG, cH, cI, N, by, cJ, at, bz, cK, cL, O, cM i
	var cN, bA, cO, g, P, Q, R, T, V, W, X, h, bB j
	_, _ = bO, bT
	Y = 0
	bC = m.G0
	c = bC - 480
	m.G0 = c
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = Y
	*I(p.Add(a, v(u(c))+472)) = Y
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 42, 1))))
	if bD < Y {
		goto n
	}
	av = 116
o:
	d = Fn57730(m, o+av)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = 100
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aa = Z + -1
	switch aa&l2 + -99 {
	case 0, 2:
		O = d
		goto d
	default:
	}
	if au != 0 {
		goto p
	}
	q = 1
f:
	aw = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if bG < aw {
		goto q
	}
	ax = 101
r:
	r = t + ax
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+-2)), 0, 2))))
	az = 8
	aA = ay<<(uint(az)%32) | i(u(ay)>>(uint(az)%32))
	aB = aA & 65535
	w = r & (0 - Z)
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 42, 1))))
	if bH <= -1 {
		goto s
	}
	l = aB
g:
	if u(Z) <= u(l) {
		goto t
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
	if bI&16 != 0 {
		goto u
	}
	if l != 0 {
		goto v
	}
	ac = 0
w:
	if ac == l2 {
		ak = 0
		goto h
	}
	f = ac
	aC = c + 64
	aD = d
x:
	*I(p.Add(a, v(u(c))+60)) = 726
	*I(p.Add(a, v(u(c))+56)) = 515924
	cN = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = cN
	aE = Fn59087(m, f, l3, aC, -1, c+24, c+476)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aF = Fn57704(m, aD, l3, f, aE, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aF == 0 {
		goto y
	}
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	aH = 8
	aI = aG<<(uint(aH)%32) | i(u(aG)>>(uint(aH)%32))
	aJ = aI & 65535
	bL = 0
	x = *I(p.Add(a, k[27]))
	y = (bL - x) & f
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 42, 1))))
	if -1 < bM {
		n = aJ
		goto i
	}
	if aI&65535 != 0 {
		goto z
	}
	n = 0
i:
	if u(x) <= u(n) {
		goto A
	}
	aK = 0
	if n != 0 {
		goto B
	}
	ad = aK
C:
	if ad != l2 {
		f = ad
		aC = aE
		aD = aF
		goto x
	}
	ak = aK
h:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if b5&576 == 64 {
		goto b
	}
	b6 = 0
	b7 = *I(p.Add(a, k[27]))
	a3 = (b6 - b7) & l2
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 64, 2))))
	if b8 != 0 {
		goto b
	}
	b9 = *I(p.Add(a, v(u(l3))+20))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 49, 1))))
	if ca&1 != 0 {
		goto b
	}
	cb = *I(p.Add(a, v(u(l0))+184))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(cb)), 56, 8)))
	P = 56
	Q = 65280
	R = 40
	T = 16711680
	V = 24
	W = 4278190080
	X = 8
	h = *J(p.Add(a, v(u(a3))+56))
	bB = h<<(uint(P)%64) | h&Q<<(uint(R)%64) | (h&T<<(uint(V)%64) | h&W<<(uint(X)%64)) | (j(v(h)>>(uint(X)%64))&W | j(v(h)>>(uint(V)%64))&T | (j(v(h)>>(uint(R)%64))&Q | j(v(h)>>(uint(P)%64))))
	if v(bB) <= v(g<<(uint(P)%64)|g&Q<<(uint(R)%64)|(g&T<<(uint(V)%64)|g&W<<(uint(X)%64))|(j(v(g)>>(uint(X)%64))&W|j(v(g)>>(uint(V)%64))&T|(j(v(g)>>(uint(R)%64))&Q|j(v(g)>>(uint(P)%64))))) {
		goto b
	}
	Fn57718(m, l0, 0, bB, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
b:
	if au == 0 {
		L = d
		goto e
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1100, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4<<2+q)), 14862256, 1))))
	if cd != 1 {
		goto D
	}
	*I(p.Add(a, v(u(l4))+1100)) = q
D:
	a5 = l0 + 64
	if q != 2 {
		goto j
	}
	if a4 != 2 {
		goto j
	}
	ce = i(*B(p.Add(a, v(u(l4))+1090)))
	if ce != 1 {
		goto k
	}
	cf = *I(p.Add(a, v(u(l4))+1092))
	Fn57557(m, 18416520, cf)
	a = m.M
	a6 = 0
	*I(p.Add(a, v(u(l4))+1092)) = a6
	*B(p.Add(a, v(u(l4))+1090)) = b(a6)
	cg = *I(p.Add(a, v(u(l4))+1100))
	if cg != 2 {
		goto k
	}
	*I(p.Add(a, v(u(l4))+1100)) = 0
k:
	*I(p.Add(a, v(u(l4))+1100)) = 2
j:
	ch = *I(p.Add(a, k[28]))
	ci = Fn57753(m, a5, o, l3, ch, l4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		L = d
		goto e
	}
	al = 0
	E = *I(p.Add(a, k[27]))
	s = al - E
	am = s & d
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 42, 1))))
	if ck < al {
		goto E
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-6)), 0, 1))))
	if cl&15 != 0 {
		bd = d
		be = al
		goto F
	}
	an = d
	a7 = 0
G:
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(an+-2)), 0, 2))))
	a9 = 8
	ba = (a8<<(uint(a9)%32) | i(u(a8)>>(uint(a9)%32))) & 65535
	bb = an&s + ba
	if ba != 0 {
		goto H
	}
	ao = 0
I:
	bc = a7 + -1
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb+-6)), 0, 1))))
	if cm&15 == 0 {
		an = ao
		a7 = bc
		goto G
	}
	bd = ao
	be = bc
F:
	bf = E + am + -10
	bg = be
	F = bf
	ap = bf
J:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+1)), 0, 1))))
	bh = ap&s + cn<<8 + co
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh+-6)), 0, 1))))
	bi = bg + cp&15
	bj = -2
	if bd != bh {
		bg = bi
		F = F + bj
		ap = ap + bj
		goto J
	}
	bv = bi
K:
	cv = Fn57775(m, l0, l3, l4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto L
	}
	as = 0
	cx = Fn57758(m, a5, o, as)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto M
	}
	bw = *I(p.Add(a, v(u(c))+476))
	if bw == 0 {
		O = as
		goto d
	}
	Fn57725(m, bw)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	O = as
d:
	m.G0 = c + 480
	return O
n:
	av = 112
	goto o
a:
	return 0
M:
	Fn58989(m, 0, 515924, 771)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1100, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 14862257, 1))))
	if bF != 1 {
		q = ab
		goto f
	}
	*I(p.Add(a, v(u(l4))+1100)) = 1
	q = ab
	goto f
q:
	ax = 99
	goto r
s:
	if aA&65535 == 0 {
		l = aw
		goto g
	}
	l = aa & (r + aB)
	goto g
u:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 54, 1))))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 55, 1))))
	aX = bW<<8 | bX
	aY = 0
	e = Fn59055(m, aY, 256, aY)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if e == 0 {
		goto N
	}
	aZ = e + 16
	bA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = bA
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bA
	ae = e + 24
	bZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bZ
	*I(p.Add(a, u(aZ))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	b0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4)))))
	b1 = b0 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), u(b1))
N:
	*I(p.Add(a, v(u(c))+476)) = e
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	a1 = aX * 12
	a2 = (a1 + 7) & 2097144
	cO = j(*U(p.Add(a, v(u(af))+28)))
	if v(base.I64_extend_i32_u(a0)+base.I64_extend_i32_u(a2)) <= v(cO) {
		ah = af
		ai = a0
		goto l
	}
	ag = Fn59052(m, e, a1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ag != 0 {
		goto O
	}
	aj = 0
P:
	Fn54433(m, l0, l1, l2, l3, e, aj, aX, c+472, l4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ak = aj
	goto h
A:
	C = *I(p.Add(a, v(u(y))+34))
	aR = 24
	aS = 65280
	aT = 8
	D = *I(p.Add(a, v(u(y))+4))
	aU = 24
	aV = 65280
	aW = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = D<<(uint(aU)%32) | D&aV<<(uint(aW)%32) | (i(u(D)>>(uint(aW)%32))&aV | i(u(D)>>(uint(aU)%32)))
	*I(p.Add(a, v(u(c))+12)) = C<<(uint(aR)%32) | C&aS<<(uint(aT)%32) | (i(u(C)>>(uint(aT)%32))&aS | i(u(C)>>(uint(aR)%32)))
	*I(p.Add(a, u(c))) = n
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = (x + -1) & f
	bS = *I(p.Add(a, k[29]))
	bT = Fn9386(m, bS, 1557723, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 1062385, 515924, 728)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = *I(p.Add(a, v(u(w))+34))
	aL = 24
	aM = 65280
	aN = 8
	A = *I(p.Add(a, v(u(w))+4))
	aO = 24
	aP = 65280
	aQ = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = A<<(uint(aO)%32) | A&aP<<(uint(aQ)%32) | (i(u(A)>>(uint(aQ)%32))&aP | i(u(A)>>(uint(aO)%32)))
	*I(p.Add(a, v(u(c))+44)) = z<<(uint(aL)%32) | z&aM<<(uint(aN)%32) | (i(u(z)>>(uint(aN)%32))&aM | i(u(z)>>(uint(aL)%32)))
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = aa & r
	bN = *I(p.Add(a, k[29]))
	bO = Fn9386(m, bN, 1557723, c+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = w + l
	goto w
z:
	n = (x + -1) & (f + aJ)
	goto i
B:
	ad = y + n
	goto C
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4))) = ai + a2
	aj = ah + ai
	goto P
O:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	ah = ag
	ai = b3
	goto l
e:
	cC = i(*B(p.Add(a, v(u(l3))+33)))
	if cC&16 == 0 {
		goto Q
	}
	cD = *I(p.Add(a, v(u(c))+472))
	Fn56968(m, l0, l1, ak, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
c:
	N = *I(p.Add(a, v(u(c))+476))
	if N == 0 {
		goto m
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	Fn59059(m, N)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if by == 0 {
		goto m
	}
	at = by
R:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn59057(m, N, at)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if bz != 0 {
		at = bz
		goto R
	}
m:
	Fn53847(m, l0, l1, l3)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	O = L
	goto d
E:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-5)), 0, 1))))
	if cq&15 != 0 {
		bo = d
		bp = 0
		goto S
	}
	G = d
	bk = 0
T:
	bl = bk + -1
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+-2)), 0, 2))))
	bn = 8
	aq = G&s + (E+-1)&(G+(bm<<(uint(bn)%32)|i(u(bm)>>(uint(bn)%32)))&65535)
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+-5)), 0, 1))))
	if cr&15 == 0 {
		G = aq
		bk = bl
		goto T
	}
	bo = aq
	bp = bl
S:
	bq = E + am + -10
	br = bp
	K = bq
	ar = bq
U:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+1)), 0, 1))))
	bs = ar&s + cs<<8 + ct
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs+-5)), 0, 1))))
	bt = br + cu&15
	bu = -2
	if bo != bs {
		br = bt
		K = K + bu
		ar = ar + bu
		goto U
	}
	bv = bt
	goto K
H:
	ao = bb
	goto I
L:
	cA = Fn57731(m, o, bv+-1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	L = cA
	goto e
Q:
	bx = *I(p.Add(a, v(u(l3))+20))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 49, 1))))
	if cF&128 != 0 {
		goto c
	}
	cG = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 84, 4)))
	if bx == cH {
		goto c
	}
	Fn56967(m, l0, l1, l2, L)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn58086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, ay, az, y, t, a6, a7, z, a8, A, w, aA, a9, aB, ba, C i
	var aC, r, bb, bc, bd, be, D, aD, E, q, aE, aF, aG, aH, aI, F i
	var G, aJ, aK, d, bf, aL, K, bg, bh, bi, L, aM, aN, bj, bk, N i
	var O, c, aO, P, aP, aQ, Q, bl, bm, R, S, T, bn, bo, V, W i
	var aR, X, bp, bq, Y, Z, aa, aS, ab, aT, ac, br, bs, ad, ae, af i
	var l, bt, f, aU, n, bu, aV, o, ag, aW, ah, ai, bv, bw, aj, ak i
	var g, bx, al, x, am, aX, an, by, bz, ao, ap, k, aq, aY, ar, as i
	var aZ, a0, at, bA, bB, au, av, e, aw, a1, bC, s, bD, bE i
	var a2, bF, bG, bH, bI, a3, a4, bJ, bK, bL, ax j
	_ = bx
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ay = 10
	az = 1023
	y = i(u(a5)>>(uint(ay)%32)) & az
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if u(y<<1) < u(i(u(a6)>>(uint(ay)%32))&az) {
		goto h
	}
	a7 = *I(p.Add(a, v(u(l0))+60))
	z = y + a7&1023
	a8 = *I(p.Add(a, v(u(t))+36))
	A = 0
	w = t
i:
	aA = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	aB = i(u(a9)>>13) & 1023
	if aB == aA {
		E = aA
		goto j
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	C = 0
	aC = aB
	r = ba
k:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 1))))
	if bc != 6 {
		D = C
		goto l
	}
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 2))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+10)), 0, 1))))
	D = C + i(u(bd|be<<16)>>12)&1023
l:
	aD = aC + -1
	if aD != 0 {
		C = D
		aC = aD
		r = r + 12
		goto k
	}
	E = D
j:
	if u(E) < u(A) {
		goto m
	}
	q = E
n:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 348, 4)))
	if aE != 0 {
		A = q
		w = aE
		goto i
	}
	if 257 <= u(q) {
		goto o
	}
	aF = 1788
	if u(l1) < 256 {
		goto p
	}
	aG = aF
q:
	aH = i(u(a8) >> 13)
	aI = aH & 1023
	F = aI * 20
	G = q << 1
	aJ = y*96 + aG + z*100 + F + G
	if aJ != 0 {
		goto r
	}
	aK = 64
s:
	d = Fn59055(m, 0, aK, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	aL = d + 16
	a2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = a2
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = a2
	K = d + 24
	bg = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = bg
	*I(p.Add(a, u(aL))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4)))))
	bi = bh + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(bi))
t:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	bF = j(*U(p.Add(a, v(u(L))+28)))
	if v(base.I64_extend_i32_u(aM)+312) <= v(bF) {
		N = aM
		O = L
		goto u
	}
	aN = Fn59052(m, d, 312)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	N = bk
	O = aN
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4))) = N + 312
	c = O + N
	base.MemoryFill(m, c+8, i(0), i(304))
	aO = 78540783
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4))) = aO
	*I(p.Add(a, u(c))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4))) = q
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+4)) = l0
	if q == 0 {
		V = d
		goto v
	}
	P = *I(p.Add(a, v(u(d))+20))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	aQ = (G + 7) & 2040
	bG = j(*U(p.Add(a, v(u(P))+28)))
	if v(base.I64_extend_i32_u(aP)+base.I64_extend_i32_u(aQ)) <= v(bG) {
		R = aP
		S = P
		goto b
	}
	Q = Fn59052(m, d, G)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if Q != 0 {
		goto w
	}
	T = 0
x:
	*I(p.Add(a, v(u(c))+268)) = T
	bn = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+272)) = T + bn
	bo = *I(p.Add(a, v(u(c))+24))
	V = bo
v:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	bH = j(*U(p.Add(a, v(u(W))+28)))
	if v(base.I64_extend_i32_u(aR)+160) <= v(bH) {
		Y = aR
		Z = W
		goto c
	}
	X = Fn59052(m, V, 160)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if X != 0 {
		goto y
	}
	aa = 0
z:
	base.MemoryFill(m, aa, i(0), i(160))
	*I(p.Add(a, v(u(c))+72)) = aa
	aS = *I(p.Add(a, v(u(c))+24))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	bI = j(*U(p.Add(a, v(u(ab))+28)))
	if v(base.I64_extend_i32_u(aT)+160) <= v(bI) {
		ad = aT
		ae = ab
		goto d
	}
	ac = Fn59052(m, aS, 160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ac != 0 {
		goto A
	}
	af = 0
B:
	base.MemoryFill(m, af, i(0), i(160))
	*I(p.Add(a, v(u(c))+76)) = af
	l = *I(p.Add(a, v(u(c))+72))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 140, 4)))
	Fn9058(m, bt)
	a = m.M
	f = 0
	*I(p.Add(a, v(u(l))+140)) = f
	a3 = 0
	*J(p.Add(a, v(u(l))+96)) = a3
	*I(p.Add(a, v(u(l))+8)) = f
	*I(p.Add(a, u(l))) = f
	*B(p.Add(a, v(u(l))+92)) = b(f)
	*I(p.Add(a, v(u(l))+128)) = f
	aU = 8
	*I(p.Add(a, v(u(l))+88)) = aU
	n = *I(p.Add(a, v(u(c))+76))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 140, 4)))
	Fn9058(m, bu)
	a = m.M
	*J(p.Add(a, v(u(n))+96)) = a3
	*I(p.Add(a, v(u(n))+8)) = f
	*I(p.Add(a, u(n))) = f
	*I(p.Add(a, v(u(n))+140)) = f
	*B(p.Add(a, v(u(n))+92)) = b(f)
	*I(p.Add(a, v(u(n))+128)) = f
	*I(p.Add(a, v(u(n))+88)) = aU
	*J(p.Add(a, v(u(c))+116)) = 5
	aV = z * 40
	o = aV + 28
	ag = *I(p.Add(a, v(u(d))+20))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	ah = (aV + 35) & 262136
	a4 = base.I64_extend_i32_u(ah)
	bJ = j(*U(p.Add(a, v(u(ag))+28)))
	if v(base.I64_extend_i32_u(aW)+a4) <= v(bJ) {
		aj = aW
		ak = ag
		goto e
	}
	ai = Fn59052(m, d, o)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ai != 0 {
		goto C
	}
	g = 0
D:
	bx = base.B2i32(o == 0)
	if o == 0 {
		goto E
	}
	base.MemoryFill(m, g, i(0), o)
E:
	al = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 2))) = h(al)
	x = z << 1
	*H(p.Add(a, v(u(g))+2)) = h(x)
	*H(p.Add(a, u(g))) = h(al)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = al
	*I(p.Add(a, v(u(g))+8)) = g + 28
	*H(p.Add(a, v(u(g))+4)) = h(x)
	*I(p.Add(a, v(u(c))+84)) = g
	am = *I(p.Add(a, v(u(d))+20))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4)))
	bK = j(*U(p.Add(a, v(u(am))+28)))
	if v(base.I64_extend_i32_u(aX)+a4) <= v(bK) {
		ao = aX
		ap = am
		goto f
	}
	an = Fn59052(m, d, o)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if an != 0 {
		goto F
	}
	k = 0
G:
	if o == 0 {
		goto H
	}
	base.MemoryFill(m, k, i(0), o)
H:
	aq = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 2))) = h(aq)
	*H(p.Add(a, v(u(k))+2)) = h(x)
	*H(p.Add(a, u(k))) = h(aq)
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = aq
	aY = 28
	*I(p.Add(a, v(u(k))+8)) = k + aY
	*H(p.Add(a, v(u(k))+4)) = h(x)
	*I(p.Add(a, v(u(c))+88)) = k
	ar = F + aY
	as = *I(p.Add(a, v(u(d))+20))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 40, 4)))
	a0 = (F + 35) & 65528
	bL = j(*U(p.Add(a, v(u(as))+28)))
	if v(base.I64_extend_i32_u(aZ)+base.I64_extend_i32_u(a0)) <= v(bL) {
		au = aZ
		av = as
		goto g
	}
	at = Fn59052(m, d, ar)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if at != 0 {
		goto I
	}
	e = 0
J:
	if ar == 0 {
		goto K
	}
	base.MemoryFill(m, e, i(0), ar)
K:
	aw = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))) = h(aw)
	a1 = aH & 1023
	*H(p.Add(a, v(u(e))+2)) = h(a1)
	*H(p.Add(a, u(e))) = h(aw)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aw
	*I(p.Add(a, v(u(e))+8)) = e + 28
	*H(p.Add(a, v(u(e))+4)) = h(a1)
	Fn53946(m, e, t, aI)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+224)) = 10
	*I(p.Add(a, v(u(c))+112)) = e
	ax = 0
	*J(p.Add(a, v(u(c))+216)) = ax
	*J(p.Add(a, v(u(c))+208)) = 1
	*J(p.Add(a, v(u(c))+200)) = ax
	s = 0
	*I(p.Add(a, v(u(c))+264)) = s
	*B(p.Add(a, v(u(c))+260)) = b(s)
	*I(p.Add(a, v(u(c))+132)) = l1
	*J(p.Add(a, v(u(c))+104)) = ax
	*B(p.Add(a, v(u(c))+198)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = s
	*I(p.Add(a, v(u(c))+184)) = s
	return c
o:
	Fn58989(m, 830596, 511683, 851)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 164847, 511683, 807)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = A
	goto n
p:
	aG = l1 + aF
	goto q
r:
	aK = aJ
	goto s
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4))) = R + aQ
	T = S + R
	goto x
w:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	R = bm
	S = Q
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4))) = Y + 160
	aa = Z + Y
	goto z
y:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	Y = bq
	Z = X
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4))) = ad + 160
	af = ae + ad
	goto B
A:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	ad = bs
	ae = ac
	goto d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4))) = aj + ah
	g = ak + aj
	goto D
C:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	aj = bw
	ak = ai
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4))) = ao + ah
	k = ap + ao
	goto G
F:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	ao = bz
	ap = an
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4))) = au + a0
	e = av + au
	goto J
I:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	au = bB
	av = at
	goto g
}
func Fn58116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, ak, al, am, an, w, d, ao, ap, x, aq, ar, as, at, au i
	var av, aw, ax, ay, L, az, aA, aB, aC, aD, aE, aF, N, aG, aH, aI i
	var aJ, aK, aL, aM, aN, y, z, g, O, aO, aP, P, A, Q, C, D i
	var aQ, l, n, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, E, a5, R, a6, a7, a8, a9, ba, o, bb, bc, bd, be, bf i
	var bg, bh, bi, S, bj, bk, bl, bm, bn, bo, bp, bq, F, br, bs, bt i
	var q, bu, bv, bw, T, V, r, bx, W, by, bz, bA, bB, f, X, G i
	var Y, bC, bD, s, bE, Z, H, bF, bG, aa, bH, bI, bJ, t, bK, ab i
	var ac, ad, ae, bL, bM, K, af, ag, ah, h, ai, bN i
	var bO, bP, bQ, bR, bS, bT j
	_, _, _, _, _, _, _ = aV, aZ, a3, a8, bf, bp, bA
	aj = m.G0
	c = aj - 736
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = 0
	*J(p.Add(a, v(u(c))+708)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4))) = 439070
	Fn58913(m, l1, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = 3313
	*I(p.Add(a, v(u(c))+48)) = 511683
	bO = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+40)) = bO
	Fn58108(m, l1, c+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	w = 0
	d = Fn54127(m, an, w, l0, 1, w, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	Fn56450(m, d, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if x == 0 {
		goto c
	}
	if u(x+51200015) < 399999 {
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if x == aq {
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	if ar&128 == 0 {
		goto l
	}
c:
	Fn58989(m, 1434237, 511683, 3322)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, v(u(l1))+216)) = 9359917
	if h == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+712)) = h
	bN = *I(p.Add(a, v(u(c))+716))
	Fn9018(m, h, bN-h)
	a = m.M
n:
	m.G0 = c + 736
	return ai
o:
	ab = *I(p.Add(a, v(u(c))+712))
	ac = *I(p.Add(a, v(u(c))+708))
	if ab == ac {
		ag = ac
		goto p
	}
	ad = ab
q:
	ae = -4
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae)), 0, 4)))
	Fn9058(m, bL)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+712))
	K = bM + ae
	*I(p.Add(a, v(u(c))+712)) = K
	af = *I(p.Add(a, v(u(c))+708))
	if K != af {
		ad = K
		goto q
	}
	ag = af
p:
	if bH != 0 {
		goto r
	}
	ah = 11
s:
	h = ag
	ai = ah
	goto f
a:
	bJ = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4)))
	if t == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 4))) = t
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4)))
	Fn9018(m, t, bK-t)
	a = m.M
t:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	return 0
g:
	Fn58109(m, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, v(u(c))+712))
	aa = *I(p.Add(a, v(u(c))+708))
	if bG == aa {
		h = aa
		ai = H
		goto f
	}
	bH = Fn54737(m, c+708, Z)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto o
b:
	X = 0
	G = *I(p.Add(a, v(u(d))+36))
	if G == X {
		s = X
		goto d
	}
	Y = 0
	if u(G+51200015) < 399999 {
		s = Y
		goto d
	}
	bC = *I(p.Add(a, k[30]))
	if G == bC {
		s = Y
		goto d
	}
	bD = i(*B(p.Add(a, v(u(d))+48)))
	s = base.B2i32(bD&128 == 0)
d:
	Fn53890(m, d, 1, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Z = s
	H = f
	goto g
h:
	f = 11
	goto b
k:
	Z = 1
	H = 31
	goto g
l:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(164), 4)))))
	if at == 0 {
		goto u
	}
	Fn58989(m, 1085645, 511683, 3323)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
u:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if av&1 == 0 {
		goto v
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	Fn52877(m, aw, 2, 3007, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = 11
	goto b
v:
	ay = *I(p.Add(a, v(u(d))+36))
	if ay != 0 {
		goto w
	}
	L = *I(p.Add(a, v(u(d))+20))
	az = Fn9478(m, L)
	a = m.M
	aA = Fn52823(m, c+48, 655, L, az, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	*I(p.Add(a, u(c))) = c + 48
	Fn52877(m, aD, 2, 1809, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
w:
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(164), 4)))))
	if aF == 0 {
		goto x
	}
	N = *I(p.Add(a, v(u(d))+20))
	aG = Fn9478(m, N)
	a = m.M
	aH = Fn52823(m, c+48, 655, N, aG, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))) = b(aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	*I(p.Add(a, v(u(c))+32)) = c + 48
	Fn52877(m, aK, 2, 1807, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
x:
	aM = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aM != 0 {
		goto e
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 1))))
	if aN != 1 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	z = d + 192
	if y == z {
		n = y
		goto i
	}
	g = y
y:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 36, 4)))
	if aO != aP {
		n = g
		goto i
	}
	P = *I(p.Add(a, v(u(g))+4))
	if P == 0 {
		goto z
	}
	A = P
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if Q != 0 {
		A = Q
		goto A
	}
	l = A
B:
	if l != z {
		g = l
		goto y
	}
	n = l
i:
	if n == z {
		goto e
	}
	*I(p.Add(a, v(u(c))+52)) = 3358
	*I(p.Add(a, v(u(c))+48)) = 511683
	e = *I(p.Add(a, k[31]))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	bP = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = bP
	Fn52839(m, 18406856, c+24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn9420(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn59098(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9391(m, 1525009, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(d))+20))
	Fn59010(m, e, l1, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9391(m, 1510270, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	Fn59010(m, e, l1, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn9415(m, 10, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(18406856), 4))), u(E))
	a5 = base.AtomicLoad32_8u(m, E, i(18406884))
	if a5 != 1 {
		goto C
	}
	R = 0
	base.AtomicStore32_8(m, R, i(18406884), R)
	a6 = *I(p.Add(a, k[32]))
	Fn57688(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = a9 + 1
C:
	f = 40
	goto b
e:
	ba = 0
	o = *I(p.Add(a, k[33]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(ba))
	bb = base.AtomicLoad32_8u(m, o, i(28))
	if bb != 1 {
		goto D
	}
	bc = 0
	base.AtomicStore32_8(m, o, i(28), bc)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bg + 1
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4))) = 0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	bi = *I(p.Add(a, v(u(d))+36))
	S = Fn54010(m, bh, bi, c+732)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if S != 10 {
		f = S
		goto b
	}
	*I(p.Add(a, v(u(c))+52)) = 3453
	*I(p.Add(a, v(u(c))+48)) = 511683
	bk = *I(p.Add(a, k[33]))
	bQ = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = bQ
	Fn52839(m, bk, c+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(d))+36))
	Fn56632(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = i(*B(p.Add(a, v(u(d))+49)))
	if bo&6 == 0 {
		goto E
	}
	bp = Fn54729(m, l1, d, c+708)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
E:
	F = 0
	Fn54887(m, c+720, F, F, d, F)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn56997(m, d, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(d))+36))
	q = Fn53456(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if q == 10 {
		goto j
	}
	if q == 100 {
		goto j
	}
	if q != 44 {
		goto F
	}
j:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	*I(p.Add(a, v(u(d))+48)) = bv | 1056768
	bR = *J(p.Add(a, v(u(c))+720))
	Fn53931(m, d, bR)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bS = j(*U(p.Add(a, v(u(d))+36)))
	T = 0
	V = 1
	r = Fn54112(m, bS|-4294967296, T, T, V, V)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	W = 10
	if r == 0 {
		f = W
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	*I(p.Add(a, v(u(r))+48)) = by | 1048576
	Fn53890(m, r, 1, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = W
	goto b
z:
	C = g
G:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aQ {
		C = D
		goto G
	}
	l = D
	goto B
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 4))) = 10
	bA = Fn58776(m, l1, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+296)) = 10
	f = q
	goto b
r:
	ah = H
	goto s
}
func Fn58561(m *base.Module) {
	a := m.M
	var Q, b, R, S, T, V, W, X, d, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, e, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, f i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, g, a4, a5, a6, a7, a8, a9, ba, t, bb, w i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, h, bv, bw, bx, by, bz, bA, bB, x, bC, bD, bE, bF i
	var y, n, o, bG, bH, bI, bJ, bK, z, A, bL, bM, bN, bO, bP, l i
	var bQ, bR, bS, bT, bU, bV, bW, C, D, E, F, G, q, bX, bY, H i
	var bZ, K, b0, b1, b2, L, b3, b4, N, b5, b6, b7, b8, c, b9, ca i
	var cb, cc, cd, ce, cf, cg i
	var ch, r, s, O, ci, P, cj j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ad, al, an, au, aF, aH, aO, aR, a0, a2, a9, bd, bf, bg, bi, br
	_, _, _, _, _, _, _, _, _ = bt, bA, bC, bE, bM, bO, bV, b6, ce
	Q = m.G0
	b = Q - 176
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 2 < u(R) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 599
	*I(p.Add(a, v(u(b))+16)) = 338297
	ch = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ch
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, S+440, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 0
	W = *I(p.Add(a, k[34]))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(544), 4)))))
	d = *I(p.Add(a, k[34]))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 49856, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(440), 4))), u(V))
	Z = base.AtomicLoad32_8u(m, d, i(468))
	if Z != 1 {
		goto j
	}
	aa = 0
	base.AtomicStore32_8(m, d, i(468), aa)
	ab = *I(p.Add(a, v(u(d))+444))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *I(p.Add(a, k[24]))
	*I(p.Add(a, k[24])) = ae + 1
j:
	if X == Y {
		goto c
	}
	af = 0
	ag = *I(p.Add(a, k[35]))
	Fn54945(m, b+16, ag, af, 24204)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *I(p.Add(a, k[36]))
	ak = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, k[36])) = ak
	*I(p.Add(a, v(u(b))+16)) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = aj
	al = Fn8033(m, b+168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn54681(m, 18514552, b+20)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+24))
	if e == 0 {
		goto d
	}
	ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if ap != 0 {
		goto d
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	m.T0[ar].(func(*base.Module, i))(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = Fn8033(m, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn59063(m, 18514548)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, k[37]))
	Fn57679(m, ax, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18515000, 4)))
	Fn54945(m, b+16, aA, az, 24205)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	aD = *I(p.Add(a, k[38]))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, k[38])) = aE
	*I(p.Add(a, v(u(b))+16)) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = aD
	aF = Fn8033(m, b+168)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn54681(m, 18514480, b+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+24))
	if f == 0 {
		goto e
	}
	aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(-1))))
	if aJ != 0 {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	m.T0[aL].(func(*base.Module, i))(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn7929(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	aO = Fn8033(m, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn59063(m, 18514476)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	aS = *I(p.Add(a, k[39]))
	aT = *I(p.Add(a, k[40]))
	if aS == aT {
		goto k
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18515064, 4)))
	Fn54945(m, b+16, aV, aU, 24206)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	aY = *I(p.Add(a, k[41]))
	aZ = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, k[41])) = aZ
	*I(p.Add(a, v(u(b))+16)) = aX
	*I(p.Add(a, v(u(b))+168)) = aY
	a0 = Fn8033(m, b+168)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn54681(m, 18514540, b+20)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+24))
	if g == 0 {
		goto f
	}
	a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if a4 != 0 {
		goto f
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 4)))
	m.T0[a6].(func(*base.Module, i))(m, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn7929(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	a9 = Fn8033(m, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = 18405616
	bb = i(*B(p.Add(a, base.MemoryEA(m, 18405616, 0, 1))))
	if bb&15 != 0 {
		goto l
	}
	w = 0
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if bc == w {
		goto m
	}
l:
	bd = Fn9547(m, t, 0)
	a = m.M
m:
	Fn59063(m, 18514536)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn9520(m, 18405644, 18405616, 0)
	a = m.M
	bg = Fn9550(m, 18405616)
	a = m.M
k:
	bh = *I(p.Add(a, k[42]))
	bi = Fn55736(m, bh+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = i(*B(p.Add(a, k[43])))
	if bk&2 != 0 {
		goto n
	}
	bl = 0
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18515040, 4)))
	Fn54945(m, b+16, bm, bl, 24207)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	bp = *I(p.Add(a, k[44]))
	bq = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, k[44])) = bq
	*I(p.Add(a, v(u(b))+16)) = bo
	*I(p.Add(a, v(u(b))+168)) = bp
	br = Fn8033(m, b+168)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn54681(m, 18514576, b+20)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+24))
	if h == 0 {
		goto g
	}
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if bv != 0 {
		goto g
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 4)))
	m.T0[bx].(func(*base.Module, i))(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn7929(m, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = Fn8033(m, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	x = *I(p.Add(a, k[45]))
	bC = Fn8034(m, x, 18514572)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn54946(m, x+4, 18514576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = *I(p.Add(a, k[46]))
	if u(y) < 2 {
		E = y
		goto o
	}
	n = 1
	o = 16
p:
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18515044, 4)))
	Fn54945(m, b+16, bG, n, 24208)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, v(u(b))+16))
	bJ = 0
	*I(p.Add(a, v(u(b))+16)) = bJ
	bK = *I(p.Add(a, k[45]))
	z = bK + o
	A = z + -4
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, v(u(b))+168)) = bL
	*I(p.Add(a, u(A))) = bI
	bM = Fn8033(m, b+168)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn54681(m, z, b+20)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+24))
	if l == 0 {
		goto h
	}
	bQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(i(-1))))
	if bQ != 0 {
		goto h
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	m.T0[bS].(func(*base.Module, i))(m, l)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn7929(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
h:
	bV = Fn8033(m, b+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	C = n + 1
	D = *I(p.Add(a, k[46]))
	if u(C) < u(D) {
		n = C
		o = o + 12
		goto p
	}
	E = D
o:
	if E == 0 {
		goto q
	}
	F = 0
	G = F
	q = F
r:
	bX = *I(p.Add(a, k[45]))
	Fn59063(m, bX+q)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	H = G + 1
	bZ = *I(p.Add(a, k[46]))
	if u(H) < u(bZ) {
		G = H
		q = q + 12
		goto r
	}
q:
	K = Fn58715(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if K == 4 {
		goto s
	}
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if K != 0 {
		goto b
	}
	if 2 < b1 {
		goto b
	}
	b2 = *I(p.Add(a, k[47]))
	if 1 < u(b2) {
		goto b
	}
	r = 1
t:
	L = Fn58715(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	switch L {
	case 0:
		goto u
	default:
		P = r
	case 3, 4:
		goto v
	}
w:
	cc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if L != 0 {
		goto b
	}
	if 2 < cc {
		goto b
	}
	cd = *I(p.Add(a, k[47]))
	if u(cd) < 2 {
		r = P
		goto t
	}
b:
	ce = 0
	cj = *J(p.Add(a, k[43]))
	*J(p.Add(a, k[43])) = cj | 2
n:
	Fn53979(m)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
s:
	Fn58989(m, 996447, 504676, 1221)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	N = Fn52838(m, b+16, 3, 12922)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 11150376
	b6 = Fn59015(m, N)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8))) = r * 1000000
	b8 = m.G0
	c = b8 - 16
	m.G0 = c
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8)))
	if s < 1 {
		goto i
	}
	O = base.I64_div_u_s(s, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
	ci = O*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(ci)
	b9 = m.G1
x:
	ca = Fn9094(m, c, c)
	a = m.M
	if ca != -1 {
		goto i
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(b9+28)), 0, 4)))
	if cb == 27 {
		goto x
	}
i:
	m.G0 = c + 16
	P = 50
	goto w
v:
	Fn58989(m, 0, 504676, 1250)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58584(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, c, af, ag, ah, w, ai, n, aj, x, ak, F, al, am, an, ao i
	var e, ap, aq, ar, as, G, f, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, H, K, aD, aE, aF, aG, aH, L, aI, aJ, o, aK, N, aL, aM i
	var O, aN, aO, y, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, P, a6, a7, z, A, a8, a9, ba, bb, bc, bd i
	var d, be, Q, C, R, bf, bg, bh, bi, bj, bk, bl, bm, T, bn, bo i
	var bp, g, bq, h, br, q, bs, D, bt, bu, E, bv, r, bw, U, bx i
	var V, by, bz, bA, bB, bC, bD, bE, W, bF, bG, X, bH, bI, bJ, bK i
	var Y, bL, bM, Z, bN, bO, bP, bQ, bR, bS, aa, l, bT, bU, bV, bW i
	var ab, bX, bY, bZ, b0, b1, b2, b3, ac, b4, b5, b6, b7, b8, b9, ca i
	var ad, cb, cc, s i
	var cd, ce, cf, t, cg, ch, ci, cj j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, aj, aD, aL, aQ, aT, a6, bh, bt, bw, by, bA, bD, bJ, bN
	ae = m.G0
	c = ae - 192
	m.G0 = c
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515128, 4)))
	ag = Fn7951(m, 18515108, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = 0
	ai = *I(p.Add(a, k[48]))
	n = i(*S(p.Add(a, k[49])))
	aj = base.B2i32(n < w)
	if n < w {
		goto i
	}
	x = n
j:
	if x == 0 {
		goto f
	}
	ak = *I(p.Add(a, k[51]))
	if n < w {
		goto k
	}
	F = 18515108
l:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+x+-1)), 0, 1))))
	if al == 47 {
		goto f
	}
	Fn7959(m, 18515108, 47)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	an = 0
	ao = *I(p.Add(a, k[50]))
	e = Fn53517(m, c+8, ao, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	ar = *I(p.Add(a, k[52]))
	as = i(*S(p.Add(a, k[53])))
	if as < aq {
		goto m
	}
	G = 18405948
n:
	f = Fn9646(m, c+40, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = Fn53520(m, e, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto o
	}
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aA {
		goto p
	}
	aB = *I(p.Add(a, u(f)))
	aC = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
p:
	H = 10
	K = 1
	if au == 0 {
		z = H
		A = K
		goto g
	}
	aD = Fn7953(m, 18515108, 11198946, 12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = 0
	aG = *I(p.Add(a, k[51]))
	aH = i(*S(p.Add(a, k[49])))
	if aH < aF {
		goto q
	}
	L = 18515108
r:
	aI = Fn57588(m, L, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto s
	}
	o = Fn52838(m, c+40, 1, 13626)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150416
	N = o + 4
	aL = Fn9639(m, N, 1536809, 25)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto h
	}
	O = 0
	aN = *I(p.Add(a, k[51]))
	aO = i(*S(p.Add(a, k[49])))
	if aO < O {
		goto t
	}
	y = 18515108
u:
	aP = Fn9478(m, y)
	a = m.M
	aQ = Fn9639(m, N, y, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
	a6 = Fn59015(m, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	z = 65
	A = O
g:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < a8 {
		goto v
	}
	a9 = *I(p.Add(a, v(u(e))+12))
	ba = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
v:
	bb = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bb {
		goto w
	}
	bc = *I(p.Add(a, u(e)))
	bd = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
w:
	if A == 0 {
		s = z
		goto c
	}
	d = Fn9055(m, 48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d == 0 {
		goto x
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = t
	Q = 10
	*I(p.Add(a, v(u(d))+4)) = Q
	C = 0
	*B(p.Add(a, u(d))) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = C
	R = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d+29)), 0, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 1))) = b(C)
	Fn53123(m, R, 76, 509764, 183)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto y
	}
	*I(p.Add(a, k[54])) = d
	bp = i(*B(p.Add(a, u(d))))
	if bp != 0 {
		s = Q
		goto c
	}
	g = Fn9055(m, 12)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if g == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+12)) = g
	*I(p.Add(a, v(u(g))+4)) = g
	*I(p.Add(a, u(g))) = g
	h = Fn9055(m, 12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if h == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = h
	*I(p.Add(a, v(u(h))+4)) = h
	*I(p.Add(a, u(h))) = h
	if l0 != 0 {
		goto d
	}
	q = Fn52838(m, c+40, 3, 13627)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	D = q + 4
	bt = Fn9639(m, D, 1494103, 30)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto e
	}
	E = 0
	bv = *I(p.Add(a, k[51]))
	r = i(*S(p.Add(a, k[49])))
	bw = base.B2i32(r < E)
	if r < E {
		goto B
	}
	U = 18515108
C:
	bx = *I(p.Add(a, k[48]))
	if r < E {
		goto D
	}
	V = r
E:
	by = Fn9639(m, D, U, V)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto e
	}
	bA = Fn9639(m, D, 1498852, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	bJ = Fn59015(m, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))) = b(Y)
	bL = *I(p.Add(a, k[51]))
	bM = i(*S(p.Add(a, k[49])))
	if bM < Y {
		goto F
	}
	Z = 18515108
G:
	bN = Fn57587(m, Z, c+35, c+36)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = i(*B(p.Add(a, v(u(c))+35)))
	if bP == 0 {
		goto d
	}
	bQ = 0
	bR = *I(p.Add(a, k[51]))
	bS = i(*S(p.Add(a, k[49])))
	if bS < bQ {
		goto H
	}
	aa = 18515108
I:
	l = Fn9646(m, c+8, aa)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 11198960
	*I(p.Add(a, v(u(c))+48)) = 24224
	*I(p.Add(a, v(u(c))+40)) = c + 34
	Fn57608(m, l, 0, c+40)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto J
	}
	b3 = *I(p.Add(a, v(u(c))+52))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	if ac == 0 {
		goto K
	}
	b4 = *I(p.Add(a, v(u(c))+40))
	m.T0[ac].(func(*base.Module, i))(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto L
	}
K:
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < b7 {
		goto d
	}
	b8 = *I(p.Add(a, u(l)))
	b9 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
d:
	ca = *I(p.Add(a, v(u(d))+4))
	ad = Fn58581(m, d, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ad != 10 {
		s = ad
		goto c
	}
	cc = 1
	*B(p.Add(a, u(d))) = b(cc)
	s = 10
c:
	m.G0 = c + 192
	return s
a:
	return 0
i:
	x = ai
	goto j
k:
	F = ak
	goto l
M:
	a3 = 0
	a4 = *I(p.Add(a, k[51]))
	a5 = i(*S(p.Add(a, k[49])))
	if a5 < a3 {
		goto N
	}
	P = 18515108
O:
	*I(p.Add(a, k[50])) = P
	z = H
	A = K
	goto g
b:
	aW = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < aX {
		goto P
	}
	aY = *I(p.Add(a, v(u(e))+12))
	aZ = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
P:
	a0 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < a0 {
		goto Q
	}
	a1 = *I(p.Add(a, u(e)))
	a2 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
m:
	G = ar
	goto n
o:
	aw = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto R
	}
	ay = *I(p.Add(a, u(f)))
	az = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto b
q:
	L = aG
	goto r
s:
	Fn7959(m, 18515108, 47)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto M
h:
	aS = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = Fn59015(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto b
t:
	y = aN
	goto u
N:
	P = a4
	goto O
x:
	T = Fn9036(m, 4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9706628
	Fn9040(m, T, 9706744, 3542)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bg = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	if bg != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	bh = Fn9042(m, i(cg))
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	Fn9045(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bk = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		{
			m.ExcTag = u(bk)
			m.ExcVals[0] = v(ch)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	X = Fn9036(m, 4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 9706628
	Fn9040(m, X, 9706744, 3542)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	W = Fn9036(m, 4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 9706628
	Fn9040(m, W, 9706744, 3542)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = Fn59015(m, q)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
B:
	U = bv
	goto C
D:
	V = bx
	goto E
F:
	Z = bL
	goto G
H:
	aa = bR
	goto I
J:
	bV = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	if ab == 0 {
		goto T
	}
	bX = *I(p.Add(a, v(u(c))+40))
	m.T0[ab].(func(*base.Module, i))(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto U
	}
T:
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if 0 <= b0 {
		goto V
	}
	b1 = *I(p.Add(a, u(l)))
	b2 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
U:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var a1, d, an, l, U, o, E, g, V, ao, a2, ap, n, W, f, X i
	var Y, Z, e, aq, ar, a3, a4, as, a5, a6, a7, at, F, au, a8, aa i
	var av, a9, x, ab, ba, aw, ax, ac, ay, ad, bb, az, aA, aB, bc, h i
	var ae, bd, aC, q, r, G, s, be, bf, aD, bg, aE, bh, aF, y, aG i
	var bi, af, K, L, aH, N, bj, bk, bl, bm, bn, aI, bo, aJ, bp, aK i
	var O, bq, br, bs, bt, aL, bu, aM, bv, aN, z, bw, ag, P, Q, A i
	var aO, R, S, aP, aQ, bx, T, aR, ah, ai, aS, by, bz, aj, aT, bA i
	var bB, ak, aU, bC, bD, aV, bE, aW, bF, aX, C, D, bG, t, al, aY i
	var bH, bI, am, aZ, k, w, a0, c i
	var bJ, bK j
	a1 = m.G0
	d = a1 - 48
	m.G0 = d
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if an != 0 {
		goto k
	}
	c = l0
a:
	m.G0 = d + 48
	return c
k:
	l = l0 + l1
	U = l7 + 12
	o = l7 + 8
	E = l0
	g = l5
	V = an
l:
	ao = V & 255
	if base.I32_extend8_s(V) <= -1 {
		goto m
	}
	n = E + 1
	W = ao
n:
	f = 0
	if u(l) <= u(n) {
		c = f
		goto a
	}
	X = i(u(W) >> 1)
	if u(l3) < u(X) {
		c = f
		goto a
	}
	Y = X<<3 + 8
	Z = Y | g&7
	if u(g) < u(Z) {
		c = f
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2+-4+X<<2)), 0, 4)))
	aq = W & 1
	if Z != g {
		goto o
	}
	if aq != 0 {
		c = f
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-3)), 0, 1))) = b(g)
	ar = 8
	a3 = i(u(Y) >> (uint(ar) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 1))) = b(a3)
	x = g + ar
p:
	ab = g & 1
	Fn59090(m, n, l6, ab, l7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	ax = aw & 1073741823
	if ax == 5 {
		h = n
		ae = aw
		goto q
	}
	ac = n
	ay = ax + -5
	ad = e + -6
r:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(bb)
	az = -1
	aA = ac + 1
	aB = ay + az
	if aB != 0 {
		ac = aA
		ay = aB
		ad = ad + az
		goto r
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	h = aA
	ae = bc
q:
	if ae&1073741824 == 0 {
		goto s
	}
	if ab != 0 {
		c = f
		goto a
	}
	bd = *I(p.Add(a, v(u(l7))+4))
	if bd != 0 {
		goto t
	}
	T = h
	aR = ae
	ah = e
u:
	ai = e + aR&268435455 - ah
	aS = T + ai
	if u(l) <= u(aS) {
		c = f
		goto a
	}
	if ai == 0 {
		goto v
	}
	base.MemoryCopy(m, ah, T, ai)
v:
	if T != 0 {
		k = aS
		w = x
		goto b
	}
	c = f
	goto a
w:
	c = k
	goto a
b:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if a0 != 0 {
		E = k
		g = w
		V = a0
		goto l
	}
	goto w
x:
	c = 0
	goto a
m:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	ap = ao<<8&32512 | a2
	if ap == 0 {
		goto x
	}
	n = E + 2
	W = ap
	goto n
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-3)), 0, 1))) = b(Z)
	a4 = i(u(Y) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 1))) = b(a4)
	if aq == 0 {
		x = g
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 498
	*I(p.Add(a, v(u(d))+28)) = 506145
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 0
	bJ = *J(p.Add(a, v(u(d))+28))
	*J(p.Add(a, v(u(d))+16)) = bJ
	as = Fn59087(m, e, l6, l7, -1, d+16, d+40)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(as+a6<<2)), 8, 4)))
	at = a7 & 268435455
	if at == 0 {
		goto y
	}
	base.MemoryFill(m, e, i(0), at)
y:
	F = *I(p.Add(a, v(u(d))+40))
	if F == 0 {
		k = n
		w = g
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	Fn59059(m, F)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if au == 0 {
		k = n
		w = g
		goto b
	}
	aa = au
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn59057(m, F, aa)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if av != 0 {
		aa = av
		goto z
	}
	k = n
	w = g
	goto b
c:
	return 0
s:
	if ab == 0 {
		goto A
	}
	by = *I(p.Add(a, v(u(l7))+4))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(o+by<<2)), 0, 4)))
	aj = bz&268435455 + -4
	aT = h + aj
	if u(l) <= u(aT) {
		c = f
		goto a
	}
	if aj == 0 {
		goto B
	}
	base.MemoryCopy(m, e, h, aj)
B:
	k = aT
	w = x
	goto b
t:
	aC = 0
	q = h
	r = aC
	G = aC
	s = e
C:
	if l4 != r {
		goto D
	}
	if l6 == 0 {
		y = l4
		goto f
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 47, 1))))
	if be&4 == 0 {
		y = l4
		goto f
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 60, 4)))
	aD = bf + l4*12
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 2))))
	if bh&4095 != 0 {
		goto E
	}
	aF = aE & 32767
F:
	y = aF
f:
	aG = 0
	if y == aG {
		af = aG
		goto G
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l7+y<<2)), 8, 4)))
	af = bi & 268435455
G:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l7+y<<2+12)), 0, 4)))
	if 0 <= K {
		goto H
	}
	L = -1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4))) = L
	aH = e + af
	N = aH - s
	if l-q <= N {
		c = f
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if u(bj) < 13 {
		c = f
		goto a
	}
	bk = Fn59083(m, l6, l7, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	if bk != 0 {
		c = f
		goto a
	}
	if N == 0 {
		goto I
	}
	base.MemoryCopy(m, s, q, N)
I:
	R = q + N
	S = aH + 13
g:
	aP = r + 1
	aQ = *I(p.Add(a, v(u(l7))+4))
	if u(aP) < u(aQ) {
		q = R
		r = aP
		G = G + 12
		s = S
		goto C
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(o+aQ<<2)), 0, 4)))
	T = R
	aR = bx
	ah = S
	goto u
D:
	if l6 == 0 {
		O = r
		goto h
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 47, 1))))
	if bm&4 == 0 {
		O = r
		goto h
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 60, 4)))
	aI = bn + G
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 16, 4)))
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI+8)), 0, 2))))
	if bp&4095 != 0 {
		goto J
	}
	aK = aJ & 32767
K:
	O = aK
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 156
	*I(p.Add(a, v(u(d))+40)) = 340804
	bK = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, v(u(d))+8)) = bK
	Fn57954(m, l6, l7, O, d+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(U+O<<2)), 0, 4)))
	if br&1073741824 == 0 {
		R = q
		S = s
		goto g
	}
	if l6 == 0 {
		z = r
		goto i
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 47, 1))))
	if bs&4 == 0 {
		z = r
		goto i
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 60, 4)))
	aL = bt + G
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 16, 4)))
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL+8)), 0, 2))))
	if bv&4095 != 0 {
		goto L
	}
	aN = aM & 32767
M:
	z = aN
i:
	if z != 0 {
		goto N
	}
	ag = 0
O:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(U+z<<2)), 0, 4)))
	if 0 <= P {
		goto P
	}
	Q = -1
e:
	A = e + ag - s + Q + -20
	*I(p.Add(a, v(u(d))+36)) = A
	aO = q + A
	if u(l) <= u(aO) {
		c = f
		goto a
	}
	if A == 0 {
		goto Q
	}
	base.MemoryCopy(m, s, q, A)
Q:
	R = aO
	S = s + A + 20
	goto g
E:
	aF = i(u(aE) >> 16)
	goto F
H:
	if K&536870912 != 0 {
		L = -2
		goto d
	}
	if K&268435456 != 0 {
		L = -5
		goto d
	}
	L = K&268435455 - af
	goto d
J:
	aK = i(u(aJ) >> 16)
	goto K
L:
	aN = i(u(aM) >> 16)
	goto M
N:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(o+z<<2)), 0, 4)))
	ag = bw & 268435455
	goto O
P:
	if P&536870912 != 0 {
		Q = -2
		goto e
	}
	if P&268435456 != 0 {
		Q = -5
		goto e
	}
	Q = P&268435455 - ag
	goto e
A:
	if l4 != -1 {
		goto R
	}
	bA = *I(p.Add(a, v(u(l7))+4))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o+bA<<2)), 0, 4)))
	ak = bB & 268435455
	aU = h + ak
	if u(l) <= u(aU) {
		c = f
		goto a
	}
	if ak == 0 {
		goto S
	}
	base.MemoryCopy(m, e, h, ak)
S:
	k = aU
	w = x
	goto b
R:
	if l6 == 0 {
		C = l4
		goto j
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 47, 1))))
	if bC&4 == 0 {
		C = l4
		goto j
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 60, 4)))
	aV = bD + l4*12
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 16, 4)))
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 2))))
	if bF&4095 != 0 {
		goto T
	}
	aX = aW & 32767
U:
	C = aX
j:
	D = 0
	if C == D {
		t = D
		goto V
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(o+C<<2)), 0, 4)))
	t = bG & 268435455
V:
	al = h + t
	if u(l) <= u(al) {
		c = D
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+C<<2)), 0, 4)))
	if base.B2i32(aY&-1342177280 == 0)&base.B2i32(u(aY&268435455-t) < 13) != 0 {
		c = D
		goto a
	}
	if t == 0 {
		goto W
	}
	base.MemoryCopy(m, e, h, t)
W:
	bH = *I(p.Add(a, v(u(l7))+4))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(o+bH<<2)), 0, 4)))
	am = bI&268435455 - t + -13
	aZ = al + am
	if u(l) <= u(aZ) {
		c = D
		goto a
	}
	if am == 0 {
		goto X
	}
	base.MemoryCopy(m, e+t+13, al, am)
X:
	k = aZ
	w = x
	goto b
T:
	aX = i(u(aW) >> 16)
	goto U
}
func Fn59398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, bt, c, bu, A, ar, Y, bv, N, r, Z, aa, as, e, at, bw i
	var bx, by, O, bz, au, f, ab, bA, P, bB, bC, bD, av, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aw, bS, bT, ax, ay i
	var bU, bV, bW, bX, bY, bZ, b0, s, b1, az, aA, b2, aB, aC, g, b3 i
	var b4, b5, aD, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, t, aE i
	var aF, ch, ac, aG, h, aH, aI, ci, d, cj, ck, ad, cl, aJ, aK, aL i
	var cm, C, cn, Q, R, ae, k, af, aM, aN, aO, aP, co, D, cp, cq i
	var aQ, aR, ag, ah, S, E, ai, cr, aS, aT, cs, aj, aU, aV, aW, aX i
	var aY, w, x, l, n, y, ct, cu, z, aZ, cv, a0, ak, al, F, am i
	var a1, a2, a3, a4, a5, a6, a7, a8, cw, a9, T, U, G, H, V, J i
	var ba, bb, cx, bc, o, an, bd, cy, be, cz, bf, cA, bg, cB, ao, K i
	var cC, cD, ap, bh, cE, bi, cF, bj, bk, aq, cG, bl, bm, cH, bn, cI i
	var bo, bp, W, bq, cJ, cK, cL, cM, br, cN, cO, q, cP, cQ, bs, X i
	var cR, cS, cT j
	_, _, _, _, _, _, _, _, _ = bE, bK, bQ, b7, ca, cr, cL, cN, cP
	L = 0
	bt = m.G0
	c = bt - 80
	m.G0 = c
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if L < bu {
		X = L
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l2 == 0 {
		goto p
	}
	if A == 0 {
		X = L
		goto f
	}
p:
	if l3 == 0 {
		Y = 1
		goto q
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if ar == 0 {
		X = L
		goto f
	}
	Y = ar
q:
	bv = *I(p.Add(a, u(l0)))
	if l1 != 0 {
		goto r
	}
	N = 445426
s:
	r = l0 + 16
	Z = 0
	aa = l2 & base.B2i32(A != Z)
	as = l1
	e = Z
	at = Z
t:
	if Y <= e {
		bs = as
		goto u
	}
	if l3 == 0 {
		O = at
		goto v
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if bw <= e {
		goto g
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+e<<2)), 0, 4)))
	O = by
v:
	if O == 0 {
		goto g
	}
	bz = Fn9478(m, O)
	a = m.M
	if u(bz) < 4 {
		goto w
	}
	au = O
x:
	f = au
y:
	ab = c + 16
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 1))) = b(bA)
	*I(p.Add(a, v(u(ab))+4)) = 40
	*I(p.Add(a, u(ab))) = c + 25
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = P
	bB = *I(p.Add(a, v(u(c))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(P)
	bC = *I(p.Add(a, u(l5)))
	if P < bC {
		q = P
		goto c
	}
	if N != 0 {
		goto z
	}
	av = 0
A:
	bE = Fn59301(m, c+16, N, av, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aa == 0 {
		goto h
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if bG == 0 {
		goto h
	}
	bH = Fn59302(m, c+16, 95, l5)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn9478(m, A)
	a = m.M
	bK = Fn59301(m, bH, A, bJ, l5)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
h:
	if f == 0 {
		goto i
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if bM == 0 {
		goto i
	}
	bN = Fn59302(m, c+16, 95, l5)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn9478(m, f)
	a = m.M
	bQ = Fn59301(m, bN, f, bP, l5)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
i:
	aw = 0
	bS = *I(p.Add(a, u(l5)))
	if aw < bS {
		q = aw
		goto c
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	ay = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = ay
	*I(p.Add(a, v(u(c))+72)) = ay
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	bV = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+12)) = bV
	bW = m.T0[bU].(func(*base.Module, i) i)(m, c+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+8)) = bY
	bZ = Fn60056(m, ax, c+8, bW)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	if s == 0 {
		br = s
		goto j
	}
	b1 = *I(p.Add(a, u(l5)))
	if 0 < b1 {
		goto k
	}
	az = 95
	aA = Fn9470(m, s, az)
	a = m.M
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if b2 == az {
		goto B
	}
	aB = 0
C:
	if aB != 0 {
		goto D
	}
	aC = 0
	aV = s
	aW = aC
	aX = aC
E:
	aY = 0
	w = aV
	x = aY
	l = aW
	n = aX
	y = aY
d:
	ct = Fn9471(m, w, 445426)
	a = m.M
	cu = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		ak = z
		goto F
	}
	if z != 0 {
		goto G
	}
	aZ = l
H:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if cv&255 != 0 {
		goto I
	}
	a0 = z
J:
	ak = a0
F:
	if ct != 0 {
		goto K
	}
	al = cu
L:
	F = *I(p.Add(a, v(u(l0))+8))
	if n != 0 {
		goto M
	}
	am = F
	a1 = x
	a2 = al
	a3 = z
	a4 = ak
	a5 = y
N:
	if aa != 0 {
		goto O
	}
	a6 = am
P:
	T = am
	U = a1
	G = a2
	H = a6
	V = a3
	J = a4
	ba = a5
Q:
	if U != 0 {
		goto R
	}
	o = 0
S:
	an = *I(p.Add(a, u(l0)))
	if G|an == 0 {
		goto T
	}
	bd = 0
	if base.B2i32(G == bd)^base.B2i32(an == bd) != 0 {
		goto b
	}
	cy = Fn9471(m, an, G)
	a = m.M
	if cy != 0 {
		goto b
	}
T:
	if J|V == 0 {
		goto U
	}
	be = 0
	if base.B2i32(J == be)^base.B2i32(V == be) != 0 {
		goto b
	}
	cz = Fn9471(m, V, J)
	a = m.M
	if cz != 0 {
		goto b
	}
U:
	if T|H == 0 {
		goto V
	}
	bf = 0
	if base.B2i32(T == bf)^base.B2i32(H == bf) != 0 {
		goto b
	}
	cA = Fn9471(m, T, H)
	a = m.M
	if cA != 0 {
		goto b
	}
V:
	if f|o == 0 {
		ao = 1
		goto W
	}
	bg = 0
	if base.B2i32(f == bg)^base.B2i32(o == bg) != 0 {
		goto b
	}
	cB = Fn9471(m, f, o)
	a = m.M
	ao = base.B2i32(cB == 0)
W:
	if ba != 0 {
		goto b
	}
	if ao != 0 {
		br = ao
		goto j
	}
b:
	*I(p.Add(a, v(u(l0))+8)) = H
	*I(p.Add(a, u(l0))) = G
	*I(p.Add(a, v(u(l0))+4)) = J
	K = 1
	if f == 0 {
		q = K
		goto c
	}
	if o == 0 {
		goto l
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if cC == 0 {
		goto l
	}
	Fn60633(m, r, o, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	q = K
c:
	cP = Fn59114(m, c+16)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto e
	}
	bs = q
u:
	X = base.B2i32(e < Y) & bs
f:
	m.G0 = c + 80
	return X
r:
	N = bv
	goto s
g:
	f = 0
	goto y
w:
	au = 0
	goto x
z:
	bD = Fn9478(m, N)
	a = m.M
	av = bD
	goto A
j:
	cN = Fn59114(m, c+16)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto e
	}
	as = br
	e = e + 1
	at = f
	goto t
a:
	cK = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = Fn59114(m, c+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto e
	}
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
e:
	return 0
M:
	if F != 0 {
		goto X
	}
	a7 = n
Y:
	if aa != 0 {
		goto Z
	}
	a8 = F
aa:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cw&255 != 0 {
		goto ab
	}
	a9 = a8
ac:
	T = F
	U = x
	G = al
	H = a9
	V = z
	J = ak
	ba = y
	goto Q
k:
	cs = *I(p.Add(a, v(u(l0))+8))
	aj = 0
	aU = *I(p.Add(a, v(u(l0))+4))
	am = cs
	a1 = aj
	a2 = aj
	a3 = aU
	a4 = aU
	a5 = aj
	goto N
D:
	g = Fn60392(m, 56)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if g == 0 {
		goto ad
	}
	b4 = Fn9478(m, s)
	a = m.M
	b5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(b5)
	*I(p.Add(a, v(u(g))+4)) = 40
	*I(p.Add(a, u(g))) = g + 9
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4))) = aD
	b6 = *I(p.Add(a, u(g)))
	*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))) = b(aD)
	b7 = Fn59301(m, g, s, b4, l5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto ae
	}
m:
	Fn60631(m, l4, g, l5)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, u(l5)))
	if 1 <= cg {
		goto k
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aE = 95
	aF = Fn9470(m, t, aE)
	a = m.M
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if ch == aE {
		goto af
	}
	ac = 0
ag:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(aG)
	h = ac + 1
	aH = 95
	aI = Fn9470(m, h, aH)
	a = m.M
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if ci == aH {
		goto ah
	}
	d = aG
ai:
	if d != 0 {
		goto aj
	}
	cj = Fn9478(m, h)
	a = m.M
	ad = cj
ak:
	if ad == 4 {
		goto al
	}
	Q = 0
	R = h
	ae = ad
	k = d
am:
	if ae&-2 == 2 {
		goto an
	}
	ag = Q
	ah = 0
	S = R
	E = ae
	ai = k
n:
	cr = base.B2i32(3 < u(E))
	if 3 < u(E) {
		goto ao
	}
	aS = S
ap:
	if 3 < u(E) {
		goto aq
	}
	aT = 0
ar:
	w = t
	x = aT
	l = ag
	n = ah
	y = aS
	goto d
B:
	aB = aA
	goto C
ad:
	ce = *I(p.Add(a, u(l5)))
	if 0 < ce {
		goto m
	}
	*I(p.Add(a, u(l5))) = 7
	goto m
as:
	cc = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, g)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
ae:
	b9 = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = Fn59114(m, g)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto e
	}
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto as
af:
	ac = aF
	goto ag
aj:
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ck)
	ad = d - h
	goto ak
ah:
	d = aI
	goto ai
an:
	if k != 0 {
		goto at
	}
	aN = 0
	w = t
	x = aN
	l = Q
	n = R
	y = aN
	goto d
au:
	af = 0
	aM = Fn9478(m, d)
	a = m.M
	if aM&-2 != 2 {
		ag = h
		ah = af
		S = d
		E = aM
		ai = af
		goto n
	}
	w = t
	x = 0
	l = h
	n = d
	y = af
	goto d
al:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if !(230 <= u((cl&223+-91)&255)) {
		aJ = 0
		w = t
		x = h
		l = aJ
		n = aJ
		y = d
		goto d
	}
	if d == 0 {
		aV = t
		aW = h
		aX = 0
		goto E
	}
	aK = 95
	aL = Fn9470(m, d, aK)
	a = m.M
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if cm == aK {
		goto av
	}
	C = 0
aw:
	if C == 0 {
		goto au
	}
	cn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(cn)
	Q = h
	R = d
	ae = C - d
	k = C
	goto am
av:
	C = aL
	goto aw
at:
	aO = 95
	aP = Fn9470(m, k, aO)
	a = m.M
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if co == aO {
		goto ax
	}
	D = 0
ay:
	if D != 0 {
		goto az
	}
	cp = Fn9478(m, k)
	a = m.M
	aQ = cp
	aR = 0
aA:
	ag = Q
	ah = R
	S = k
	E = aQ
	ai = aR
	goto n
az:
	cq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(cq)
	aQ = D - k
	aR = D
	goto aA
ax:
	D = aP
	goto ay
ao:
	aS = ai
	goto ap
aq:
	aT = S
	goto ar
G:
	aZ = z
	goto H
I:
	a0 = aZ
	goto J
K:
	al = w
	goto L
O:
	a6 = 0
	goto P
X:
	a7 = F
	goto Y
Z:
	a8 = 0
	goto aa
ab:
	a9 = a7
	goto ac
R:
	if f != 0 {
		goto aB
	}
	bb = U
aC:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if cx&255 != 0 {
		goto aD
	}
	bc = 0
aE:
	o = bc
	goto S
aB:
	bb = f
	goto aC
aD:
	bc = bb
	goto aE
l:
	ap = 0
	if e < ap {
		W = ap
		goto o
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if bh <= e {
		W = ap
		goto o
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	bi = e << 2
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+bi)), 0, 4)))
	bj = bh + -1
	if u(bj) <= u(e) {
		bp = bj
		goto aF
	}
	bk = e
	aq = bi
aG:
	cG = *I(p.Add(a, v(u(r))+12))
	bl = cG + aq
	bm = 4
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(bl+bm)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4))) = cH
	bn = bk + 1
	cI = *I(p.Add(a, v(u(r))+4))
	bo = cI + -1
	if bn < bo {
		bk = bn
		aq = aq + bm
		goto aG
	}
	bp = bo
aF:
	*I(p.Add(a, v(u(r))+4)) = bp
	W = cF
o:
	if W == 0 {
		q = K
		goto c
	}
	bq = *I(p.Add(a, v(u(l0))+32))
	if bq == 0 {
		q = K
		goto c
	}
	m.T0[bq].(func(*base.Module, i))(m, W)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	q = K
	goto c
}
func Fn62075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var F u
	a := m.M
	var aV, aW, c, ag, ah, aX, G, aY, aZ, a0, q, t, H, a1, J, ai i
	var aj, ak, a2, al, a3, a4, a5, a6, a7, a8, a9, am, l, K, an, L i
	var N, O, ao, ba, f, bb, P, bc, Q, ap, aq, R, T, ar, bd, V i
	var w, as, be, at, bf, W, au, bg, X, r, av, aw, bh, ax, bi, bj i
	var ay, d, bk, o, x, bl, bm, az, bn, bo, bp, bq, br, aA, bs, bt i
	var aB, bu, s, aC, bv, bw, bx, by, bz, bA, bB, bC, aD, bD, bE, bF i
	var aE, bG, g, bH, Y, bI, Z, aF, aG, aa, ab, aH, bJ, ac, y, aI i
	var bK, aJ, bL, ad, aK, bM, aL, e, bN, z, h, bO, aM, A, bP, bQ i
	var C, bR, bS, bT, bU, bV, bW, n, ae, D, bX, bY, bZ, b0, b1, b2 i
	var b3, aN, b4, b5, b6, aO, b7, aP, E, b8, b9, aQ, ca, af, cb, cc i
	var cd, aR, ce, cf, cg, ch, aS, ci, aT, aU, cj, ck, cl, cm, j i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZ, bj, bl, bm, bn, bo, bq, bu, bB, bF, bG, bP, bQ, bR, bS, bU
	_, _, _, _, _, _ = bX, bY, bZ, b0, b2, b6
	aV = l1
	aW = m.G0
	c = aW - 416
	m.G0 = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	if ag != 0 {
		q = ag
		goto e
	}
	ah = 0
	aX = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701592, 1))))
	if aX == ah {
		goto r
	}
	G = Fn52043(m, 18701488)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+500)) = G
	if G != 0 {
		q = G
		goto e
	}
r:
	aZ = 0
	a0 = *I(p.Add(a, k[55]))
	*I(p.Add(a, k[55])) = a0 + 1
	j = ah
b:
	m.G0 = c + 416
	return j
e:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4))) = t
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+212)) = t
	*B(p.Add(a, v(u(c))+216)) = b(t)
	*B(p.Add(a, v(u(c))+16)) = b(aV)
	H = c + 20
	Fn61976(m, H, l4, l5)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	J = c + 216
	if 191 < u(l3+-1) {
		goto s
	}
	*I(p.Add(a, v(u(c))+408)) = l3
	if l3 == 0 {
		goto f
	}
	base.MemoryCopy(m, J, l2, l3)
f:
	ai = 0
	*I(p.Add(a, v(u(c))+12)) = ai
	aj = ai
t:
	ak = Fn52062(m, 18701468, q, c+16, 396)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if u(ak) < 2 {
		goto u
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = al
	a3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4))), u(a3))
	j = al
	goto b
a:
	return 0
s:
	*I(p.Add(a, v(u(c))+408)) = 0
	goto f
v:
	cl = 0
	cm = *I(p.Add(a, base.MemoryEA(m, 0, 18642120, 4)))
	*I(p.Add(a, k[55])) = cm + 1
	j = cl
	goto b
g:
	cj = 0
	ck = *I(p.Add(a, base.MemoryEA(m, 0, 18642120, 4)))
	*I(p.Add(a, k[55])) = ck + 1
	j = cj
	goto b
u:
	a4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4))), u(a4))
	a5 = i(*S(p.Add(a, v(u(c))+16)))
	Fn62130(m, l0, a5, H, J, c+415, c+414)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = base.AtomicLoad32_8u(m, i(0), i(18642125))
	if a7 == 1 {
		a8 = 0
		a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18642120, 4)))
		*I(p.Add(a, k[55])) = a9 + 1
		j = a8
		goto b
	}
	am = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, am, i(18642196), 4)))))
	if l == am {
		goto h
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642132), 4)))))
	an = K + l
	if u(K) < u(an) {
		N = K
		O = an
		goto w
	}
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(18642132), 4))), u(L))
	N = L
	O = l
w:
	if u(O) <= u(N) {
		goto h
	}
	ao = N
x:
	ba = base.I32_rem_u_s(ao, l)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ba<<2, i(18642268), 4)))))
	if f == 0 {
		goto y
	}
	bb = base.AtomicLoad32_8u(m, f, i(0))
	if bb != 0 {
		goto i
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	ap = Q + P
	if u(Q) < u(ap) {
		R = Q
		T = ap
		goto z
	}
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), u(aq))
	R = aq
	T = P
z:
	if u(T) <= u(R) {
		goto j
	}
	ar = R
A:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	bd = base.I32_rem_u_s(ar, P)
	V = bc + bd*704
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if w&3 != 0 {
		goto k
	}
	as = w | 1
	be = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(w), base.Ui32(as)))
	if be != w {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = as
	W = V
B:
	if W != 0 {
		aL = f
		e = W
		goto l
	}
y:
	au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642132), 4))), base.Ui32(i(1))))
	if u(au) < u(O) {
		ao = au
		goto x
	}
h:
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642260), 4)))))
	if u(bg) <= u(l) {
		goto m
	}
	X = l
	r = l<<2 + 18642268
C:
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
	if av != 0 {
		g = av
		goto D
	}
	aw = 18646368
	bh = i(*B(p.Add(a, base.MemoryEA(m, 18646368, 0, 1))))
	if bh&15 != 0 {
		goto E
	}
	ax = 0
	bi = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if bi == ax {
		goto F
	}
E:
	bj = Fn9547(m, aw, 0)
	a = m.M
F:
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
	if ay != 0 {
		aE = ay
		goto G
	}
	d = Fn9012(m, 80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.MemoryFill(m, d, i(0), i(80))
	o = 0
	x = 1
	base.AtomicStore32_8(m, o, i(18666816), x)
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666820), 4))), base.Ui32(x)))
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666840), 4))), base.Ui32(x)))
	az = 80
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666828), 4))), base.Ui32(az)))
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(18666848), 4))), base.Ui32(az)))
	bp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(18666836), 4))), base.Ui32(x)))
	if bp != 0 {
		goto H
	}
	bq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
H:
	br = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(br) {
		goto I
	}
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aA, i(18666844), 4))), u(aA))
I:
	bs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642260), 4)))))
	if u(X+1) < u(bs) {
		aB = 1024
		goto J
	}
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642264), 4)))))
	aB = bt
J:
	bu = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4))), u(aB))
	s = 0
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(18646364), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(s))
	bv = 1
	base.AtomicStore32_8(m, d, s, bv)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(s))
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if bw == s {
		goto K
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	bz = Fn61769(m, bx, by, 704, 32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(bz))
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if bC == 0 {
		goto L
	}
	aD = 0
	base.AtomicStore32_8(m, d, aD, aD)
K:
	bD = 18642120
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(76), 4))), u(bD))
	bE = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(d))
	bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bE, i(18642196), 4))), base.Ui32(i(1))))
	aE = d
G:
	bG = Fn9550(m, 18646368)
	a = m.M
	g = aE
D:
	bH = base.AtomicLoad32_8u(m, g, i(0))
	if bH != 0 {
		goto n
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	aF = Z + Y
	if u(Z) < u(aF) {
		aa = Z
		ab = aF
		goto M
	}
	aG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), u(aG))
	aa = aG
	ab = Y
M:
	if u(ab) <= u(aa) {
		goto o
	}
	aH = aa
N:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	bJ = base.I32_rem_u_s(aH, Y)
	ac = bI + bJ*704
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4)))))
	if y&3 != 0 {
		goto p
	}
	aI = y | 1
	bK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(y), base.Ui32(aI)))
	if bK != y {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aI
	ad = ac
O:
	if ad != 0 {
		aL = g
		e = ad
		goto l
	}
	aK = X + 1
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642260), 4)))))
	if u(bM) <= u(aK) {
		goto m
	}
	X = aK
	r = r + 4
	goto C
c:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 415, 1))))
	*B(p.Add(a, v(u(e))+4)) = b(b8)
	b9 = i(*B(p.Add(a, v(u(c))+414)))
	*B(p.Add(a, v(u(e))+5)) = b(b9)
	aQ = Fn52057(m, 18701468, q, c+12)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+12))
	if aQ != 0 {
		goto P
	}
	cb = *I(p.Add(a, v(u(c))+8))
	cc = cb&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4))), u(cc))
	cd = *I(p.Add(a, v(u(c))+12))
	j = cd
	goto b
d:
	E = *I(p.Add(a, v(u(c))+408))
	if 191 < u(E+-1) {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 404, 4))) = E
	if E == 0 {
		goto c
	}
	base.MemoryCopy(m, e+212, J, E)
	goto c
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 4))) = 0
	goto d
m:
	aO = 0
	b7 = *I(p.Add(a, base.MemoryEA(m, 0, 18642120, 4)))
	aP = 1
	*I(p.Add(a, k[55])) = b7 + aP
	base.AtomicStore32_8(m, aO, i(18642125), aP)
	j = aO
	goto b
L:
	h = *I(p.Add(a, u(aC)))
	bO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if aM == 0 {
		goto q
	}
	Fn9058(m, aM)
	a = m.M
	A = 1
	base.AtomicStore32_8(m, h, i(192), A)
	bP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(A)))
	bQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(A)))
	C = 704 * bO
	bR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(C)))
	bS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(C)))
	bT = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(A)))
	if bT != 0 {
		goto S
	}
	bU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
S:
	bV = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(C)))
	if u(C) <= u(bV) {
		goto q
	}
	bW = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(bW))
q:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(n))
	ae = 80
	Fn9018(m, d, ae)
	a = m.M
	D = 1
	base.AtomicStore32_8(m, n, i(18666816), D)
	bX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666824), 4))), base.Ui32(D)))
	bY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666836), 4))), base.Ui32(D)))
	bZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666832), 4))), base.Ui32(ae)))
	b0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18666844), 4))), base.Ui32(ae)))
	b1 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(18666840), 4))), base.Ui32(D)))
	if b1 != 0 {
		goto T
	}
	b2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
T:
	b3 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(b3) {
		goto U
	}
	aN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aN, i(18666848), 4))), u(aN))
U:
	b4 = 0
	b5 = *I(p.Add(a, base.MemoryEA(m, 0, 18642120, 4)))
	*I(p.Add(a, k[55])) = b5 + 1
	b6 = Fn9550(m, 18646368)
	a = m.M
	j = b4
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = aL
	bN = i(*B(p.Add(a, v(u(c))+16)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bN)
	*I(p.Add(a, v(u(c))+12)) = e
	if e+12 == c+16 {
		goto c
	}
	z = *I(p.Add(a, v(u(c))+212))
	if 191 < u(z+-1) {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 4))) = z
	if z == 0 {
		goto d
	}
	base.MemoryCopy(m, e+16, H, z)
	goto d
i:
	W = 0
	goto B
j:
	bf = 1
	base.AtomicStore32_8(m, f, i(0), bf)
	goto i
k:
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	if u(at) < u(T) {
		ar = at
		goto A
	}
	goto j
n:
	ad = 0
	goto O
o:
	bL = 1
	base.AtomicStore32_8(m, g, i(0), bL)
	goto n
p:
	aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	if u(aJ) < u(ab) {
		aH = aJ
		goto N
	}
	goto o
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 404, 4))) = 0
	goto c
P:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	ce = *I(p.Add(a, v(u(c))+8))
	cf = ce & -4
	cg = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4))), u(cf))
	ch = base.AtomicLoad32_8u(m, aR, cg)
	if ch != 1 {
		goto V
	}
	aS = 0
	base.AtomicStore32_8(m, aR, aS, aS)
V:
	ci = base.AtomicLoad32_8u(m, i(0), i(18642125))
	if ci != 1 {
		goto W
	}
	aT = 0
	base.AtomicStore32_8(m, aT, i(18642125), aT)
W:
	if aQ < 1 {
		goto v
	}
	aU = aj + 1
	if aU != 4 {
		aj = aU
		goto t
	}
	goto g
	goto g
}
func Fn65910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, P, e, c, b7, aC, ad, aD, b8, ae, aE, aF, aG, aH, af, Q i
	var R, b9, S, x, T, aI, aJ, aK, aL, ag, aM, aN, aO, ah, aP, aQ i
	var ca, cb, ai, aj, k, aR, aS, aT, aU, aV, aW, ak, cc, V, aX, aY i
	var W, al, am, cd, ce, y, aZ, a0, a1, an, a2, a3, a4, ao, a5, a6 i
	var a7, cf, z, a8, a9, X, cg, ba, Y, A, ap, ch, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, aq, C, bk, bl, bm, ar, Z, D, bn, bo, as i
	var bp, bq, br, bs, d, bt, f, at, E, au, ci, cj, bu, bv, aa, bw i
	var av, bx, by, bz, aw, ck, cl, F, bA, ab, bB, bC, bD, l, bE, bF i
	var bG, bH, bI, G, n, cm, cn, bJ, ax, o, co, cp, bK, g, ac, bL i
	var bM, bN, bO, bP, q, bQ, bR, bS, bT, bU, K, r, cq, cr, bV, ay i
	var s, cs, ct, bW, az, bX, L, t, cu, cv, bY, aA, w, cw, cx, bZ i
	var h, N, b0, aB, b1 i
	var b2, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, b3, b4, O j
	var b5 j
	b6 = m.G0
	P = b6 - 256
	m.G0 = P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aC = i(1) << (uint(b7) % 32)
	ad = *I(p.Add(a, v(u(l0))+16))
	if u(aC) < u(c-ad) {
		goto l
	}
	aD = ad
m:
	b8 = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 4
	if u(aF) < u(aG) {
		goto n
	}
	aH = aG
o:
	b2 = *J(p.Add(a, v(u(l0))+80))
	af = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	R = *I(p.Add(a, v(u(l0))+92))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b9 != 0 {
		goto p
	}
	S = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	W = x
	al = Q
	am = R
d:
	if u(c) <= u(W) {
		goto r
	}
	cd = *I(p.Add(a, v(u(l0))+4))
	ce = *I(p.Add(a, v(u(l0))+36))
	y = W
s:
	aZ = S + y&7<<2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(cd+8+y)), 0, 8)))
	cF = *J(p.Add(a, v(u(l0))+80))
	cG = j(v(cE*-3523014627271114752^cF) >> (uint(base.I64_extend_i32_u(56-ce)) % 64))
	*U(p.Add(a, u(aZ))) = u(cG)
	a1 = i(u(a0)>>4) & 268435440
	an = al + a1
	a2 = 15
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if a3&a2 == 1 {
		goto t
	}
	a4 = 0
u:
	ao = a4 + (a3+-1)&15
	*B(p.Add(a, u(an))) = b(ao)
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(a0)
	a5 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+a1<<(uint(a5)%32)+ao<<(uint(a5)%32))), 0, 4))) = y
	a6 = y + 1
	if u(a6) < u(c) {
		y = a6
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	a7 = S + c&7<<2
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 8)))
	cI = j(v(cH*-3523014627271114752^b2) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(a7))) = u(cI)
	z = cf
v:
	if b8 != 0 {
		goto w
	}
	a8 = aD
x:
	a9 = aE + ae
	X = e + ae
	cg = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cg + z
	ba = i(u(z)>>4) & 268435440
	Y = Q + ba
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	ap = 20
	b3 = 0
y:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(Y+ap+-8)), 0, 4)))
	bb = ch ^ z&255*16843009
	bc = -2139062144
	b4 = b3<<4 | base.I64_extend_i32_u(i(u((bb|bc+-16843009|bb)&bc*2113665)>>28))
	bd = ap + -4
	if 7 < u(bd) {
		ap = bd
		b3 = b4
		goto y
	}
	be = R + ba<<2
	bf = base.I32_wrap_i64(b4)
	bg = 65535
	if bf&bg == bg {
		D = 0
		goto a
	}
	bh = bf ^ -1
	bi = 15
	bj = 0
	aq = i(1) << (uint(aH) % 32)
	O = base.I64_extend_i32_u(i(j(i(u(bh&65535)>>(uint(A&bi)%32)))|j(bh<<(uint((bj-A)&bi)%32)))) & 65535
	C = bj
z:
	if O == 0 {
		goto A
	}
	bk = base.I32_ctz(base.I32_wrap_i64(O))
B:
	bl = (bk + A) & 15
	if bl == 0 {
		ar = aq
		Z = C
		goto C
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(be+bl<<2)), 0, 4)))
	if u(bm) < u(a8) {
		D = C
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P+C<<2)), 0, 4))) = bm
	ar = aq + -1
	Z = C + 1
C:
	b5 = (O + -1) & O
	if b5 == 0 {
		D = Z
		goto a
	}
	if ar != 0 {
		aq = ar
		O = b5
		C = Z
		goto z
	}
	D = Z
a:
	bn = 15
	if A&bn == 1 {
		goto D
	}
	bo = 0
E:
	as = bo + (A+-1)&15
	*B(p.Add(a, u(Y))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+as)), 0, 1))) = b(z)
	bp = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bp + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(be+as<<2)), 0, 4))) = bp
	if D != 0 {
		goto F
	}
	aB = 3
e:
	m.G0 = P + 256
	return aB
l:
	aD = c - aC
	goto m
n:
	aH = aF
	goto o
p:
	*I(p.Add(a, v(u(l0))+28)) = c
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(j(v(cJ*-3523014627271114752^b2) >> (uint(base.I64_extend_i32_u(56-af)) % 64)))
	goto v
q:
	if 4294967199 < u(x) {
		ai = Q
		aj = R
		goto G
	}
	T = 0
H:
	aI = x + T
	aJ = S + aI&7<<2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(e+8+x+T)), 0, 8)))
	cz = *J(p.Add(a, v(u(l0))+80))
	cA = j(v(cy*-3523014627271114752^cz) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(aJ))) = u(cA)
	aL = i(u(aK)>>4) & 268435440
	ag = Q + aL
	aM = 15
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aN&aM == 1 {
		goto I
	}
	aO = 0
J:
	ah = aO + (aN+-1)&15
	*B(p.Add(a, u(ag))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(aK)
	aP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(R+aL<<(uint(aP)%32)+ah<<(uint(aP)%32))), 0, 4))) = aI
	aQ = T + 1
	if aQ != 96 {
		T = aQ
		goto H
	}
	ca = *I(p.Add(a, v(u(l0))+40))
	cb = *I(p.Add(a, v(u(l0))+92))
	ai = ca
	aj = cb
G:
	k = c + -32
	aR = 1
	aS = l1 + aR
	aT = e + k
	aU = aS - aT + aR
	aV = 8
	if u(aU) < u(aV) {
		goto K
	}
	aW = aV
L:
	if u(aS) < u(aT) {
		goto M
	}
	ak = aW
N:
	if u(k+ak) <= u(k) {
		W = k
		al = ai
		am = aj
		goto d
	}
	cc = *I(p.Add(a, v(u(l0))+36))
	cB = *J(p.Add(a, v(u(l0))+80))
	V = k
	aX = ak
O:
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8)))
	cD = j(v(cC*-3523014627271114752^cB) >> (uint(base.I64_extend_i32_u(56-cc)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(S+V&7<<2)), 0, 4))) = u(cD)
	aY = aX + -1
	if aY != 0 {
		V = V + 1
		aX = aY
		goto O
	}
	W = k
	al = ai
	am = aj
	goto d
I:
	aO = aM
	goto J
K:
	aW = aU
	goto L
M:
	ak = 0
	goto N
t:
	a4 = a2
	goto u
w:
	a8 = ad
	goto x
A:
	bk = 0
	goto B
D:
	bo = bn
	goto E
F:
	bq = -3
	br = 4
	bs = 3
	d = l1 + br
	bt = l2 + bq
	f = bs
	at = 0
P:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(P+at<<2)), 0, 4)))
	if u(E) < u(ae) {
		goto Q
	}
	au = e + E
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(au+f+-3)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bq+f)), 0, 4)))
	if ci != cj {
		N = f
		goto b
	}
	if u(l1) < u(bt) {
		goto R
	}
	L = au
	t = l1
S:
	if u(l2+-1) <= u(t) {
		aA = L
		w = t
		goto f
	}
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cu != cv {
		aA = L
		w = t
		goto f
	}
	bY = 2
	aA = L + bY
	w = t + bY
f:
	if u(l2) <= u(w) {
		bZ = w
		goto T
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bZ = w + base.B2i32(cw == cx)
T:
	h = bZ - l1
c:
	if u(h) <= u(f) {
		N = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bs - E
	if l1+h == l2 {
		aB = h
		goto e
	}
	N = h
b:
	b0 = at + 1
	if b0 != D {
		f = N
		at = b0
		goto P
	}
	aB = N
	goto e
U:
	h = i(u(base.I32_ctz(bv^bu)) >> 3)
	goto c
Q:
	aw = aE + E
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ck != cl {
		N = f
		goto b
	}
	F = aw + 4
	bA = d + (a9 - F)
	if u(bA) < u(l2) {
		goto V
	}
	ab = l2
W:
	bB = ab + -3
	if u(bB) <= u(d) {
		G = F
		n = d
		goto g
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bC != bD {
		goto X
	}
	b1 = 8
	l = 0
Y:
	bE = l1 + b1 + l
	if u(bB) <= u(bE) {
		goto Z
	}
	bF = l + 4
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aw+b1+l)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	if bG == bH {
		l = bF
		goto Y
	}
	g = i(u(base.I32_ctz(bH^bG))>>3) + bF
h:
	if F+g != a9 {
		bX = g
		goto aa
	}
	ac = d + g
	bL = l2 + -3
	if u(ac) < u(bL) {
		goto ab
	}
	K = X
	r = ac
ac:
	if u(l2+-1) <= u(r) {
		ay = K
		s = r
		goto i
	}
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if cq != cr {
		ay = K
		s = r
		goto i
	}
	bV = 2
	ay = K + bV
	s = r + bV
i:
	if u(l2) <= u(s) {
		bW = s
		goto ad
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bW = s + base.B2i32(cs == ct)
ad:
	az = bW - ac
j:
	bX = az + g
aa:
	h = bX + 4
	goto c
R:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bu != bv {
		goto U
	}
	aa = 0
ae:
	bw = e + br + E + aa
	av = d + aa
	if u(bt) <= u(av) {
		L = bw
		t = av
		goto S
	}
	bx = aa + 4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if by == bz {
		aa = bx
		goto ae
	}
	h = i(u(base.I32_ctz(bz^by))>>3) + bx
	goto c
X:
	g = i(u(base.I32_ctz(bD^bC)) >> 3)
	goto h
g:
	if u(ab+-1) <= u(n) {
		ax = G
		o = n
		goto k
	}
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cm != cn {
		ax = G
		o = n
		goto k
	}
	bJ = 2
	ax = G + bJ
	o = n + bJ
k:
	if u(ab) <= u(o) {
		bK = o
		goto af
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bK = o + base.B2i32(co == cp)
af:
	g = bK - d
	goto h
V:
	ab = bA
	goto W
Z:
	bI = 4
	G = F + l + bI
	n = d + l + bI
	goto g
ag:
	az = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto j
ab:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bM != bN {
		goto ag
	}
	bO = 4
	bP = d + g
	q = 0
ah:
	bQ = bP + bO + q
	if u(bL) <= u(bQ) {
		goto ai
	}
	bR = q + 4
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(X+bO+q)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	if bS == bT {
		q = bR
		goto ah
	}
	az = i(u(base.I32_ctz(bT^bS))>>3) + bR
	goto j
ai:
	bU = 4
	K = X + q + bU
	r = bP + q + bU
	goto ac
}
func Fn65913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, P, e, c, b7, aC, ad, aD, b8, ae, aE, aF, aG, aH, af, Q i
	var R, b9, S, x, T, aI, aJ, aK, aL, ag, aM, aN, aO, ah, aP, aQ i
	var ca, cb, ai, aj, k, aR, aS, aT, aU, aV, aW, ak, cc, V, aX, aY i
	var W, al, am, cd, ce, y, aZ, a0, a1, an, a2, a3, a4, ao, a5, a6 i
	var a7, cf, z, a8, a9, X, cg, ba, Y, A, ap, ch, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, aq, C, bk, bl, bm, ar, Z, D, bn, bo, as i
	var bp, bq, br, bs, d, bt, f, at, E, au, ci, cj, bu, bv, aa, bw i
	var av, bx, by, bz, aw, ck, cl, F, bA, ab, bB, bC, bD, l, bE, bF i
	var bG, bH, bI, G, n, cm, cn, bJ, ax, o, co, cp, bK, g, ac, bL i
	var bM, bN, bO, bP, q, bQ, bR, bS, bT, bU, K, r, cq, cr, bV, ay i
	var s, cs, ct, bW, az, bX, L, t, cu, cv, bY, aA, w, cw, cx, bZ i
	var h, N, b0, aB, b1 i
	var b2, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, b3, b4, O j
	var b5 j
	b6 = m.G0
	P = b6 - 256
	m.G0 = P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aC = i(1) << (uint(b7) % 32)
	ad = *I(p.Add(a, v(u(l0))+16))
	if u(aC) < u(c-ad) {
		goto l
	}
	aD = ad
m:
	b8 = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aG = 4
	if u(aF) < u(aG) {
		goto n
	}
	aH = aG
o:
	b2 = *J(p.Add(a, v(u(l0))+80))
	af = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, v(u(l0))+40))
	R = *I(p.Add(a, v(u(l0))+92))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b9 != 0 {
		goto p
	}
	S = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	W = x
	al = Q
	am = R
d:
	if u(c) <= u(W) {
		goto r
	}
	cd = *I(p.Add(a, v(u(l0))+4))
	ce = *I(p.Add(a, v(u(l0))+36))
	y = W
s:
	aZ = S + y&7<<2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(cd+8+y)), 0, 8)))
	cF = *J(p.Add(a, v(u(l0))+80))
	cG = j(v(cE*-3523014627193847808^cF) >> (uint(base.I64_extend_i32_u(56-ce)) % 64))
	*U(p.Add(a, u(aZ))) = u(cG)
	a1 = i(u(a0)>>4) & 268435440
	an = al + a1
	a2 = 15
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if a3&a2 == 1 {
		goto t
	}
	a4 = 0
u:
	ao = a4 + (a3+-1)&15
	*B(p.Add(a, u(an))) = b(ao)
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(a0)
	a5 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+a1<<(uint(a5)%32)+ao<<(uint(a5)%32))), 0, 4))) = y
	a6 = y + 1
	if u(a6) < u(c) {
		y = a6
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	a7 = S + c&7<<2
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 8)))
	cI = j(v(cH*-3523014627193847808^b2) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(a7))) = u(cI)
	z = cf
v:
	if b8 != 0 {
		goto w
	}
	a8 = aD
x:
	a9 = aE + ae
	X = e + ae
	cg = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cg + z
	ba = i(u(z)>>4) & 268435440
	Y = Q + ba
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	ap = 20
	b3 = 0
y:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(Y+ap+-8)), 0, 4)))
	bb = ch ^ z&255*16843009
	bc = -2139062144
	b4 = b3<<4 | base.I64_extend_i32_u(i(u((bb|bc+-16843009|bb)&bc*2113665)>>28))
	bd = ap + -4
	if 7 < u(bd) {
		ap = bd
		b3 = b4
		goto y
	}
	be = R + ba<<2
	bf = base.I32_wrap_i64(b4)
	bg = 65535
	if bf&bg == bg {
		D = 0
		goto a
	}
	bh = bf ^ -1
	bi = 15
	bj = 0
	aq = i(1) << (uint(aH) % 32)
	O = base.I64_extend_i32_u(i(j(i(u(bh&65535)>>(uint(A&bi)%32)))|j(bh<<(uint((bj-A)&bi)%32)))) & 65535
	C = bj
z:
	if O == 0 {
		goto A
	}
	bk = base.I32_ctz(base.I32_wrap_i64(O))
B:
	bl = (bk + A) & 15
	if bl == 0 {
		ar = aq
		Z = C
		goto C
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(be+bl<<2)), 0, 4)))
	if u(bm) < u(a8) {
		D = C
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P+C<<2)), 0, 4))) = bm
	ar = aq + -1
	Z = C + 1
C:
	b5 = (O + -1) & O
	if b5 == 0 {
		D = Z
		goto a
	}
	if ar != 0 {
		aq = ar
		O = b5
		C = Z
		goto z
	}
	D = Z
a:
	bn = 15
	if A&bn == 1 {
		goto D
	}
	bo = 0
E:
	as = bo + (A+-1)&15
	*B(p.Add(a, u(Y))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+as)), 0, 1))) = b(z)
	bp = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bp + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(be+as<<2)), 0, 4))) = bp
	if D != 0 {
		goto F
	}
	aB = 3
e:
	m.G0 = P + 256
	return aB
l:
	aD = c - aC
	goto m
n:
	aH = aF
	goto o
p:
	*I(p.Add(a, v(u(l0))+28)) = c
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(j(v(cJ*-3523014627193847808^b2) >> (uint(base.I64_extend_i32_u(56-af)) % 64)))
	goto v
q:
	if 4294967199 < u(x) {
		ai = Q
		aj = R
		goto G
	}
	T = 0
H:
	aI = x + T
	aJ = S + aI&7<<2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(e+8+x+T)), 0, 8)))
	cz = *J(p.Add(a, v(u(l0))+80))
	cA = j(v(cy*-3523014627193847808^cz) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(aJ))) = u(cA)
	aL = i(u(aK)>>4) & 268435440
	ag = Q + aL
	aM = 15
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aN&aM == 1 {
		goto I
	}
	aO = 0
J:
	ah = aO + (aN+-1)&15
	*B(p.Add(a, u(ag))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(aK)
	aP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(R+aL<<(uint(aP)%32)+ah<<(uint(aP)%32))), 0, 4))) = aI
	aQ = T + 1
	if aQ != 96 {
		T = aQ
		goto H
	}
	ca = *I(p.Add(a, v(u(l0))+40))
	cb = *I(p.Add(a, v(u(l0))+92))
	ai = ca
	aj = cb
G:
	k = c + -32
	aR = 1
	aS = l1 + aR
	aT = e + k
	aU = aS - aT + aR
	aV = 8
	if u(aU) < u(aV) {
		goto K
	}
	aW = aV
L:
	if u(aS) < u(aT) {
		goto M
	}
	ak = aW
N:
	if u(k+ak) <= u(k) {
		W = k
		al = ai
		am = aj
		goto d
	}
	cc = *I(p.Add(a, v(u(l0))+36))
	cB = *J(p.Add(a, v(u(l0))+80))
	V = k
	aX = ak
O:
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8)))
	cD = j(v(cC*-3523014627193847808^cB) >> (uint(base.I64_extend_i32_u(56-cc)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(S+V&7<<2)), 0, 4))) = u(cD)
	aY = aX + -1
	if aY != 0 {
		V = V + 1
		aX = aY
		goto O
	}
	W = k
	al = ai
	am = aj
	goto d
I:
	aO = aM
	goto J
K:
	aW = aU
	goto L
M:
	ak = 0
	goto N
t:
	a4 = a2
	goto u
w:
	a8 = ad
	goto x
A:
	bk = 0
	goto B
D:
	bo = bn
	goto E
F:
	bq = -3
	br = 4
	bs = 3
	d = l1 + br
	bt = l2 + bq
	f = bs
	at = 0
P:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(P+at<<2)), 0, 4)))
	if u(E) < u(ae) {
		goto Q
	}
	au = e + E
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(au+f+-3)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bq+f)), 0, 4)))
	if ci != cj {
		N = f
		goto b
	}
	if u(l1) < u(bt) {
		goto R
	}
	L = au
	t = l1
S:
	if u(l2+-1) <= u(t) {
		aA = L
		w = t
		goto f
	}
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cu != cv {
		aA = L
		w = t
		goto f
	}
	bY = 2
	aA = L + bY
	w = t + bY
f:
	if u(l2) <= u(w) {
		bZ = w
		goto T
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bZ = w + base.B2i32(cw == cx)
T:
	h = bZ - l1
c:
	if u(h) <= u(f) {
		N = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bs - E
	if l1+h == l2 {
		aB = h
		goto e
	}
	N = h
b:
	b0 = at + 1
	if b0 != D {
		f = N
		at = b0
		goto P
	}
	aB = N
	goto e
U:
	h = i(u(base.I32_ctz(bv^bu)) >> 3)
	goto c
Q:
	aw = aE + E
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ck != cl {
		N = f
		goto b
	}
	F = aw + 4
	bA = d + (a9 - F)
	if u(bA) < u(l2) {
		goto V
	}
	ab = l2
W:
	bB = ab + -3
	if u(bB) <= u(d) {
		G = F
		n = d
		goto g
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bC != bD {
		goto X
	}
	b1 = 8
	l = 0
Y:
	bE = l1 + b1 + l
	if u(bB) <= u(bE) {
		goto Z
	}
	bF = l + 4
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aw+b1+l)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	if bG == bH {
		l = bF
		goto Y
	}
	g = i(u(base.I32_ctz(bH^bG))>>3) + bF
h:
	if F+g != a9 {
		bX = g
		goto aa
	}
	ac = d + g
	bL = l2 + -3
	if u(ac) < u(bL) {
		goto ab
	}
	K = X
	r = ac
ac:
	if u(l2+-1) <= u(r) {
		ay = K
		s = r
		goto i
	}
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if cq != cr {
		ay = K
		s = r
		goto i
	}
	bV = 2
	ay = K + bV
	s = r + bV
i:
	if u(l2) <= u(s) {
		bW = s
		goto ad
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bW = s + base.B2i32(cs == ct)
ad:
	az = bW - ac
j:
	bX = az + g
aa:
	h = bX + 4
	goto c
R:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bu != bv {
		goto U
	}
	aa = 0
ae:
	bw = e + br + E + aa
	av = d + aa
	if u(bt) <= u(av) {
		L = bw
		t = av
		goto S
	}
	bx = aa + 4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if by == bz {
		aa = bx
		goto ae
	}
	h = i(u(base.I32_ctz(bz^by))>>3) + bx
	goto c
X:
	g = i(u(base.I32_ctz(bD^bC)) >> 3)
	goto h
g:
	if u(ab+-1) <= u(n) {
		ax = G
		o = n
		goto k
	}
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cm != cn {
		ax = G
		o = n
		goto k
	}
	bJ = 2
	ax = G + bJ
	o = n + bJ
k:
	if u(ab) <= u(o) {
		bK = o
		goto af
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bK = o + base.B2i32(co == cp)
af:
	g = bK - d
	goto h
V:
	ab = bA
	goto W
Z:
	bI = 4
	G = F + l + bI
	n = d + l + bI
	goto g
ag:
	az = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto j
ab:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bM != bN {
		goto ag
	}
	bO = 4
	bP = d + g
	q = 0
ah:
	bQ = bP + bO + q
	if u(bL) <= u(bQ) {
		goto ai
	}
	bR = q + 4
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(X+bO+q)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	if bS == bT {
		q = bR
		goto ah
	}
	az = i(u(base.I32_ctz(bT^bS))>>3) + bR
	goto j
ai:
	bU = 4
	K = X + q + bU
	r = bP + q + bU
	goto ac
}
