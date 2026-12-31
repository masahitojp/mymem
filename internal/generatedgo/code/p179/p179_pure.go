package p179

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p178"
	"sync/atomic"
	p "unsafe"
)

func Fn273(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, b, ao, ap, aq, c, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR i
	_, _, _ = f, h, C
	if l0 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto b
	}
	f = Fn274(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn612(m, l0+2312)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4)))
	Fn5522(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn275(m, l0+944)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+168))
	Fn1490(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	Fn4778(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	Fn4778(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	Fn4778(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+980))
	Fn4778(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if B == 0 {
		goto c
	}
	C = Fn469(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1884, 4)))
	Fn456(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1888, 4)))
	Fn3734(m, J, 531362, 1477)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+1768))
	Fn186(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	Fn3734(m, O, 531362, 1480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+2068))
	Fn3734(m, Q, 531362, 1483)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+2264))
	Fn259(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+2116))
	Fn3734(m, U, 531362, 1485)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+2124))
	Fn3734(m, W, 531362, 1486)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+2132))
	Fn3734(m, Y, 531362, 1487)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+2148))
	Fn3734(m, aa, 531362, 1488)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+2156))
	Fn3734(m, ac, 531362, 1489)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+2140))
	Fn3734(m, ae, 531362, 1490)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+2092))
	Fn4796(m, ag, 62)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+2096))
	Fn3734(m, ai, 531362, 1499)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+2180))
	Fn3734(m, ak, 531362, 1500)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+2212))
	Fn3734(m, am, 531362, 1501)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+2256))
	if b != 0 {
		goto d
	}
	c = 0
e:
	Fn3734(m, c, 531362, 1504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+2292))
	Fn3734(m, as, 531362, 1505)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+2304))
	Fn2608(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+1972))
	Fn4796(m, aw, 49)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l0))+1976))
	Fn4796(m, ay, 49)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3760, 4)))
	Fn3734(m, aA, 531362, 1511)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3768, 4)))
	Fn3734(m, aC, 531362, 1512)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+1964))
	Fn4942(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if d == 0 {
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[aG].(func(*base.Module, i))(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = *I(p.Add(a, v(u(l0))+3700))
	Fn1240(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+2268))
	Fn4778(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+44))
	Fn1288(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
	aO = *I(p.Add(a, v(u(l0))+40))
	Fn1288(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
	aQ = *I(p.Add(a, v(u(l0))+732))
	Fn3734(m, aQ, 531362, 1539)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 616, 4)))
	Fn3734(m, ao, 531362, 1503)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+2256))
	c = aq
	goto e
}
func Fn709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, bI, bJ, ap, bK, bL, bM, bN, aq, bO, bP, b, ar, as, W i
	var c, X, q, at, au, av, aw, C, D, ax, ay, bQ, az, aA, Y, d i
	var Z, r, aB, aC, aD, aE, E, F, aF, aG, bR, aH, aI, aa, e, ab i
	var s, aJ, aK, aL, aM, G, H, aN, aO, bS, aP, aQ, ac, f, ad, t i
	var aR, aS, aT, aU, J, K, aV, aW, bT, aX, aY, ae, g, af, w, aZ i
	var a0, a1, a2, L, N, a3, a4, bU, a5, a6, ag, h, ah, x, a7, a8 i
	var a9, ba, O, P, bb, bc, bV, bd, be, ai, j, aj, y, bf, bg, bh i
	var bi, Q, R, bj, bk, bW, bl, bm, ak, k, al, z, bn, bo, bp, bq i
	var S, T, br, bs, bX, bY, bZ, bt, b0, bu, bv, am, l, an, A, bw i
	var bx, by, bz, U, V, bA, bB, b1, b2, b3, bC, b4, b5, bD, b6, b7 i
	var b8, bE, b9, ca, cb, cc, bF, cd, ce, cf, bG, cg, ch, ci, cj, ao i
	var ck, bH i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != 2 {
		goto n
	}
	if n == 65536 {
		goto o
	}
	Fn2571(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn2573(m, 527372, 49, 235929)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ap = 0
	Fn654(m, l0, 80, 786691, ap, ap)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	return 0
c:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(ch) < 16385 {
		bH = 1
		goto p
	}
	Fn2571(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn2573(m, 527372, 121, 235929)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ao = 0
	Fn654(m, l0, 22, 146, ao, ao)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bH = ao
p:
	return bH
n:
	if n == 772 {
		goto c
	}
	if n != 65536 {
		goto q
	}
	if o&-256 == 768 {
		goto c
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2608, 4)))
	if bP == 0 {
		goto r
	}
	b = *I(p.Add(a, v(u(l0))+2444))
	ar = 1529797
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if as != 0 {
		goto s
	}
	ax = ar
	ay = 0
t:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if ay-bQ == 0 {
		goto b
	}
	az = 1529601
	aA = i(*B(p.Add(a, u(b))))
	if aA != 0 {
		goto u
	}
	aF = az
	aG = 0
v:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if aG-bR == 0 {
		goto b
	}
	aH = 1535578
	aI = i(*B(p.Add(a, u(b))))
	if aI != 0 {
		goto w
	}
	aN = aH
	aO = 0
x:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if aO-bS == 0 {
		goto b
	}
	aP = 890390
	aQ = i(*B(p.Add(a, u(b))))
	if aQ != 0 {
		goto y
	}
	aV = aP
	aW = 0
z:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if aW-bT == 0 {
		goto b
	}
	aX = 838833
	aY = i(*B(p.Add(a, u(b))))
	if aY != 0 {
		goto A
	}
	a3 = aX
	a4 = 0
B:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if a4-bU == 0 {
		goto b
	}
	a5 = 785588
	a6 = i(*B(p.Add(a, u(b))))
	if a6 != 0 {
		goto C
	}
	bb = a5
	bc = 0
D:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if bc-bV == 0 {
		goto b
	}
	bd = 951374
	be = i(*B(p.Add(a, u(b))))
	if be != 0 {
		goto E
	}
	bj = bd
	bk = 0
F:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if bk-bW == 0 {
		goto b
	}
	bl = 1529561
	bm = i(*B(p.Add(a, u(b))))
	if bm != 0 {
		goto G
	}
	br = bl
	bs = 0
H:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))))
	if bs-bX != 0 {
		goto I
	}
b:
	Fn2571(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn2573(m, 527372, 68, 235929)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bt = 0
	Fn654(m, l0, -1, 156, bt, bt)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	return 0
o:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 8 < u(bL) {
		goto c
	}
	Fn2571(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn2573(m, 527372, 53, 235929)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = 0
	Fn654(m, l0, 50, 160, aq, aq)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		return 0
	}
a:
	return 0
q:
	if o == n {
		goto c
	}
	if (n^o)&65280 != 0 {
		goto m
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ca != 21 {
		goto J
	}
	Fn2571(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn2573(m, 527372, 104, 235929)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bF = 0
	Fn654(m, l0, -1, 267, bF, bF)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	return 0
r:
	Fn2571(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn2573(m, 527372, 82, 235929)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bE = 0
	Fn654(m, l0, 70, 267, bE, bE)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	return 0
I:
	bu = 925814
	bv = i(*B(p.Add(a, u(b))))
	if bv != 0 {
		goto K
	}
	bA = bu
	bB = 0
L:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	Fn2571(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if bB-b1 != 0 {
		goto M
	}
	Fn2573(m, 527372, 72, 235929)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bC = 0
	Fn654(m, l0, -1, 155, bC, bC)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	return 0
s:
	W = b + 1
	c = ar
	X = 3
	q = as
N:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&255 != at {
		C = c
		D = q
		goto d
	}
	if at == 0 {
		C = c
		D = q
		goto d
	}
	if X == 0 {
		C = c
		D = q
		goto d
	}
	au = 1
	av = c + au
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aw != 0 {
		W = W + au
		c = av
		X = X + -1
		q = aw
		goto N
	}
	C = av
	D = 0
d:
	ax = C
	ay = D & 255
	goto t
u:
	Y = b + 1
	d = az
	Z = 4
	r = aA
O:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r&255 != aB {
		E = d
		F = r
		goto e
	}
	if aB == 0 {
		E = d
		F = r
		goto e
	}
	if Z == 0 {
		E = d
		F = r
		goto e
	}
	aC = 1
	aD = d + aC
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aE != 0 {
		Y = Y + aC
		d = aD
		Z = Z + -1
		r = aE
		goto O
	}
	E = aD
	F = 0
e:
	aF = E
	aG = F & 255
	goto v
w:
	aa = b + 1
	e = aH
	ab = 4
	s = aI
P:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if s&255 != aJ {
		G = e
		H = s
		goto f
	}
	if aJ == 0 {
		G = e
		H = s
		goto f
	}
	if ab == 0 {
		G = e
		H = s
		goto f
	}
	aK = 1
	aL = e + aK
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aM != 0 {
		aa = aa + aK
		e = aL
		ab = ab + -1
		s = aM
		goto P
	}
	G = aL
	H = 0
f:
	aN = G
	aO = H & 255
	goto x
y:
	ac = b + 1
	f = aP
	ad = 4
	t = aQ
Q:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t&255 != aR {
		J = f
		K = t
		goto g
	}
	if aR == 0 {
		J = f
		K = t
		goto g
	}
	if ad == 0 {
		J = f
		K = t
		goto g
	}
	aS = 1
	aT = f + aS
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if aU != 0 {
		ac = ac + aS
		f = aT
		ad = ad + -1
		t = aU
		goto Q
	}
	J = aT
	K = 0
g:
	aV = J
	aW = K & 255
	goto z
A:
	ae = b + 1
	g = aX
	af = 4
	w = aY
R:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w&255 != aZ {
		L = g
		N = w
		goto h
	}
	if aZ == 0 {
		L = g
		N = w
		goto h
	}
	if af == 0 {
		L = g
		N = w
		goto h
	}
	a0 = 1
	a1 = g + a0
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if a2 != 0 {
		ae = ae + a0
		g = a1
		af = af + -1
		w = a2
		goto R
	}
	L = a1
	N = 0
h:
	a3 = L
	a4 = N & 255
	goto B
C:
	ag = b + 1
	h = a5
	ah = 4
	x = a6
S:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if x&255 != a7 {
		O = h
		P = x
		goto i
	}
	if a7 == 0 {
		O = h
		P = x
		goto i
	}
	if ah == 0 {
		O = h
		P = x
		goto i
	}
	a8 = 1
	a9 = h + a8
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if ba != 0 {
		ag = ag + a8
		h = a9
		ah = ah + -1
		x = ba
		goto S
	}
	O = a9
	P = 0
i:
	bb = O
	bc = P & 255
	goto D
E:
	ai = b + 1
	j = bd
	aj = 4
	y = be
T:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if y&255 != bf {
		Q = j
		R = y
		goto j
	}
	if bf == 0 {
		Q = j
		R = y
		goto j
	}
	if aj == 0 {
		Q = j
		R = y
		goto j
	}
	bg = 1
	bh = j + bg
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bi != 0 {
		ai = ai + bg
		j = bh
		aj = aj + -1
		y = bi
		goto T
	}
	Q = bh
	R = 0
j:
	bj = Q
	bk = R & 255
	goto F
G:
	ak = b + 1
	k = bl
	al = 3
	z = bm
U:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z&255 != bn {
		S = k
		T = z
		goto k
	}
	if bn == 0 {
		S = k
		T = z
		goto k
	}
	if al == 0 {
		S = k
		T = z
		goto k
	}
	bo = 1
	bp = k + bo
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if bq != 0 {
		ak = ak + bo
		k = bp
		al = al + -1
		z = bq
		goto U
	}
	S = bp
	T = 0
k:
	br = S
	bs = T & 255
	goto H
K:
	am = b + 1
	l = bu
	an = 4
	A = bv
V:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A&255 != bw {
		U = l
		V = A
		goto l
	}
	if bw == 0 {
		U = l
		V = A
		goto l
	}
	if an == 0 {
		U = l
		V = A
		goto l
	}
	bx = 1
	by = l + bx
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if bz != 0 {
		am = am + bx
		l = by
		an = an + -1
		A = bz
		goto V
	}
	U = by
	V = 0
l:
	bA = U
	bB = V & 255
	goto L
M:
	Fn2573(m, 527372, 78, 235929)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bD = 0
	Fn654(m, l0, -1, 267, bD, bD)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	return 0
m:
	Fn2571(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn2573(m, 527372, 111, 235929)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bG = 0
	Fn654(m, l0, 70, 267, bG, bG)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return 0
J:
	*I(p.Add(a, v(u(l0))+12)) = o & 65535
	goto m
}
func Fn1687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aX, aY, aZ, af, a0, h, a1, f, a2, k, a3, j, a4, F, a5, b i
	var a6, l, a7, a8, a9, ba, bb, bc, bd, be, bf, G, bg, H, bh, ag i
	var n, J, bi, ah, bj, bk, K, bl, bm, c, bn, bo, bp, L, q, bq i
	var ai, aj, ak, r, o, N, O, al, br, P, bs, bt, bu, am, an, bv i
	var bw, bx, Q, ao, R, S, ap, s, g, by, bz, bA, bB, bC, bD, aq i
	var bE, bF, bG, bH, T, bI, bJ, ar, bK, bL, bM, bN, U, as, V, t i
	var bO, w, at, au, x, av, aw, bP, ax, bQ, ay, y, W, az, aA, bR i
	var aB, bS, bT, aC, X, z, bU, A, aD, aE, C, aF, aG, bV, aH, bW i
	var aI, D, Y, aJ, bX, bY, bZ, b0, Z, b1, b2, aK, b3, b4, b5, b6 i
	var aa, b7, b8, aL, b9, ca, cb, cc, aM, aN, cd, ce, cf, cg, ab, aO i
	var E, aP, ch, ci, aQ, d, e, cj, ck, cl, cm, cn, co, cp, aR, cq i
	var aS, cr, ac, aT, aU, aV, ad, ae, cs, ct, aW, cu i
	_ = br
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 <= aX {
		goto w
	}
	af = 0
x:
	if af == 0 {
		return 0
	}
	Fn1421(m, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = Fn1423(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = Fn1423(m, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = Fn1423(m, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = Fn1423(m, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	F = Fn1423(m, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = Fn1423(m, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = Fn1423(m, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	a8 = Fn1369(m, f, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto c
	}
	ba = Fn1486(m, f, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto c
	}
	bc = Fn1369(m, k, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto c
	}
	be = Fn1486(m, k, 3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto c
	}
	G = 0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if bg == G {
		d = G
		e = G
		goto b
	}
	H = 0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if bh != H {
		d = H
		e = H
		goto b
	}
	ag = 0
y:
	n = ag + 1
	J = 0
	if n < J {
		K = J
		goto i
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ah = i(u(n) >> 5)
	if bi <= ah {
		K = J
		goto i
	}
	bj = *I(p.Add(a, u(f)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+ah<<2)), 0, 4)))
	K = i(u(bk)>>(uint(n)%32)) & 1
i:
	if K == 0 {
		ag = n
		goto y
	}
	bl = Fn1477(m, F, f, n)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto c
	}
	c = Fn1461(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	bo = Fn1464(m, c, l0, l2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto z
	}
	d = 0
	e = c
b:
	Fn1371(m, h)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn1371(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn1371(m, k)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn1371(m, j)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn1371(m, F)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn1371(m, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn1371(m, l)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if l2 == 0 {
		goto j
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if aR == 0 {
		goto A
	}
	*I(p.Add(a, v(u(l2))+36)) = aR + -1
B:
	Fn1463(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return d
w:
	aY = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	af = aZ & 1
	goto x
a:
	return 0
c:
	aQ = 0
	d = aQ
	e = aQ
	goto b
z:
	if l1 != 0 {
		R = l1
		goto k
	}
	L = *I(p.Add(a, v(u(l0))+4))
	q = L + -1
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if bq&4 == 0 {
		goto C
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = 0
	if aj < ai {
		goto D
	}
	ak = aj
E:
	r = 0
	o = r
	N = r
	O = r
	al = r
F:
	if ak == o {
		goto G
	}
	br = base.B2i32(q == o)
	if q == o {
		goto H
	}
	P = al
I:
	bs = *I(p.Add(a, u(l0)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+N)), 0, 4)))
	bu = Fn1357(m, bt)
	a = m.M
	if q == o {
		goto J
	}
	am = 0
K:
	o = o + 1
	N = N + 4
	O = (P^-1)&32 + O + am
	al = P
	goto F
k:
	S = 0
	if S < R {
		goto L
	}
	ap = S
M:
	s = S
N:
	if s != ap {
		goto O
	}
	E = 3
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = E
	d = 1
	e = c
	goto b
g:
	if 2048 < Q {
		goto P
	}
	ao = 64
Q:
	R = ao
	goto k
C:
	if L != 0 {
		goto R
	}
	Q = 0
	goto g
D:
	ak = ai
	goto E
G:
	if L != 0 {
		goto S
	}
	an = 0
T:
	Q = an
	goto g
H:
	P = -1
	goto I
J:
	am = bu
	goto K
S:
	an = O
	goto T
R:
	bv = *I(p.Add(a, u(l0)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+q<<2)), 0, 4)))
	bx = Fn1357(m, bw)
	a = m.M
	Q = bx + q<<5
	goto g
P:
	ao = 128
	goto Q
L:
	ap = R
	goto M
h:
	aP = 1
	ch = Fn1683(m, l3, aP, s)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		s = s + aP
		goto N
	}
	d = g
	e = c
	goto b
O:
	g = 0
	by = Fn1679(m, l, k, g, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		d = g
		e = c
		goto b
	}
	bA = Fn1485(m, l, 2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		d = g
		e = c
		goto b
	}
	if l4 == 0 {
		goto U
	}
	bC = Fn1454(m, h, l, l0, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		d = g
		e = c
		goto b
	}
	aq = 0
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bE != 1 {
		T = aq
		goto l
	}
	bF = *I(p.Add(a, u(h)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	if bG != 1 {
		T = aq
		goto l
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	T = base.B2i32(bH == 0)
l:
	if T == 0 {
		E = 1
		goto f
	}
U:
	bI = Fn1667(m, b, l, F, l0, l2, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		d = g
		e = c
		goto b
	}
	ar = 0
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if bK != 1 {
		U = ar
		goto m
	}
	bL = *I(p.Add(a, u(b)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	if bM != 1 {
		U = ar
		goto m
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	U = base.B2i32(bN == 0)
m:
	if U != 0 {
		goto h
	}
	if b == 0 {
		goto V
	}
	if f != 0 {
		goto W
	}
V:
	if b != 0 {
		goto X
	}
	as = base.B2i32(f != 0)
Y:
	W = as
n:
	if W == 0 {
		goto h
	}
	az = n
Z:
	aA = Fn1369(m, j, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aB = az + -1
	if aB == 0 {
		goto aa
	}
	if aA == 0 {
		d = g
		e = c
		goto b
	}
	bS = Fn1447(m, b, j, j, l0, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		d = g
		e = c
		goto b
	}
	if b == 0 {
		goto ab
	}
	if f != 0 {
		goto ac
	}
ab:
	if b != 0 {
		goto ad
	}
	aC = base.B2i32(f != 0)
ae:
	Y = aC
o:
	if Y == 0 {
		goto h
	}
	aJ = 0
	bX = *I(p.Add(a, v(u(b))+4))
	if bX != 1 {
		Z = aJ
		goto p
	}
	bY = *I(p.Add(a, u(b)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	if bZ != 1 {
		Z = aJ
		goto p
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Z = base.B2i32(b0 == 0)
p:
	if Z == 0 {
		az = aB
		goto Z
	}
q:
	if l4 != 0 {
		goto af
	}
	E = 0
	goto f
W:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if V != 0 {
		goto ag
	}
	t = 1
ah:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if V != bO {
		y = t
		goto d
	}
	w = *I(p.Add(a, v(u(b))+4))
	at = *I(p.Add(a, v(u(f))+4))
	if at < w {
		y = t
		goto d
	}
	if V != 0 {
		goto ai
	}
	au = -1
aj:
	if w < at {
		goto r
	}
	x = w<<2 + -4
	av = w + 1
ak:
	aw = av + -1
	if 1 <= aw {
		goto al
	}
	W = 0
	goto n
X:
	as = -1
	goto Y
ag:
	t = -1
	goto ah
d:
	W = y
	goto n
ai:
	au = 1
	goto aj
r:
	y = au
	goto d
al:
	bP = *I(p.Add(a, u(b)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bP+x)), 0, 4)))
	bQ = *I(p.Add(a, u(f)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+x)), 0, 4)))
	if u(ay) < u(ax) {
		y = t
		goto d
	}
	if u(ay) <= u(ax) {
		x = x + -4
		av = aw
		goto ak
	}
	goto r
aa:
	if aA == 0 {
		d = g
		e = c
		goto b
	}
	b1 = Fn1447(m, b, j, j, l0, l2)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		d = g
		e = c
		goto b
	}
	aK = 0
	b3 = *I(p.Add(a, v(u(b))+4))
	if b3 != 1 {
		aa = aK
		goto s
	}
	b4 = *I(p.Add(a, u(b)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	if b5 != 1 {
		aa = aK
		goto s
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aa = base.B2i32(b6 == 0)
s:
	if aa != 0 {
		goto q
	}
	b7 = Fn1369(m, j, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		d = g
		e = c
		goto b
	}
	goto q
ac:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if X != 0 {
		goto am
	}
	z = 1
an:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if X != bU {
		D = z
		goto e
	}
	A = *I(p.Add(a, v(u(b))+4))
	aD = *I(p.Add(a, v(u(f))+4))
	if aD < A {
		D = z
		goto e
	}
	if X != 0 {
		goto ao
	}
	aE = -1
ap:
	if A < aD {
		goto t
	}
	C = A<<2 + -4
	aF = A + 1
aq:
	aG = aF + -1
	if 1 <= aG {
		goto ar
	}
	Y = 0
	goto o
ad:
	aC = -1
	goto ae
am:
	z = -1
	goto an
e:
	Y = D
	goto o
ao:
	aE = 1
	goto ap
t:
	D = aE
	goto e
ar:
	bV = *I(p.Add(a, u(b)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bV+C)), 0, 4)))
	bW = *I(p.Add(a, u(f)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bW+C)), 0, 4)))
	if u(aI) < u(aH) {
		D = z
		goto e
	}
	if u(aI) <= u(aH) {
		C = C + -4
		aF = aG
		goto aq
	}
	goto t
af:
	aL = 0
	b9 = Fn1486(m, j, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		d = aL
		e = c
		goto b
	}
	cb = Fn1454(m, h, j, l0, l2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		d = aL
		e = c
		goto b
	}
	aM = 1
	aN = 0
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if cd != aM {
		ab = aN
		goto u
	}
	ce = *I(p.Add(a, u(h)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if cf != 1 {
		ab = aN
		goto u
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ab = base.B2i32(cg == 0)
u:
	if ab != 0 {
		goto as
	}
	aO = aM
at:
	E = aO
	goto f
as:
	aO = 2
	goto at
j:
	goto B
A:
	cq = *I(p.Add(a, v(u(l2))+24))
	aS = cq + -1
	*I(p.Add(a, v(u(l2))+24)) = aS
	cr = *I(p.Add(a, v(u(l2))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(cr+aS<<2)), 0, 4)))
	aT = *I(p.Add(a, v(u(l2))+32))
	if u(aT) <= u(ac) {
		goto v
	}
	aU = *I(p.Add(a, v(u(l2))+12))
	aV = ac - aT
	*I(p.Add(a, v(u(l2))+12)) = aU + aV
	ad = aV
	ae = (aU + -1) & 15
au:
	if ad == 0 {
		goto v
	}
	if ae != 0 {
		goto av
	}
	cs = *I(p.Add(a, v(u(l2))+4))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 320, 4)))
	*I(p.Add(a, v(u(l2))+4)) = ct
	aW = 15
aw:
	ad = ad + 1
	ae = aW
	goto au
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
	*I(p.Add(a, v(u(l2))+32)) = ac
	goto j
av:
	aW = ae + -1
	goto aw
}
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, c, B, ai, a6, a7, a8, a9, aj, ak, al, ba, bb, bc, bd, am i
	var C, D, E, be, an, b, ao, r, F, ap, s, t, aq, ar, G, H i
	var as, J, d, e, f, w, K, x, n, at, au, av, aw, ax, ay, az i
	var aA, aB, L, aC, N, aD, O, aE, P, aF, Q, aG, R, g, h, k i
	var S, o, aH, T, V, W, X, aI, Y, Z, aJ, bf, bg, aK, aa, ab i
	var ac, bh, aL, y, bi, z, ad, bj, ae, aM, bk, q i
	var bl, bm, aN, aO, aP, l, bn, bo, aQ, aR, aS, bp, bq, aT, aU, aV j
	var br, aW, aX, bs, aY, bt, aZ, bu, af, ag, ah, bv, bw, a0, bx, by j
	var a1, bz, bA, A, a2, bB, bC, a3, bD, bE, a4 j
	a5 = m.G0
	c = a5 - 64
	m.G0 = c
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if a6 != 0 {
		goto e
	}
	a7 = Fn1388(m, l1, 9417752)
	a = m.M
	if a7 < 0 {
		goto f
	}
e:
	a8 = Fn1440(m, l0, l1, 9417524, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = a8
b:
	m.G0 = c + 64
	return q
f:
	aj = Fn1388(m, 9417524, l1)
	a = m.M
	if aj != 0 {
		goto g
	}
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = ak
h:
	q = 1
	goto b
a:
	return 0
g:
	al = 1
	if aj < al {
		goto i
	}
	if l0 == l1 {
		q = al
		goto b
	}
	ba = Fn1369(m, l0, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	q = base.B2i32(ba != 0)
	goto b
i:
	if l0 == l1 {
		b = B
		goto d
	}
	bc = Fn1370(m, l0, 7)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto j
	}
	q = 0
	goto b
d:
	ao = 7
	if ao < ai {
		goto k
	}
	r = ao
l:
	F = r + -7
	ap = 0
	s = ap
	t = ap
m:
	if F != s {
		goto n
	}
	aq = 7
	if u(F) < u(aq) {
		goto o
	}
	ar = aq
p:
	G = ar + r + -14
	H = r<<2 + (c + 36) + -28
q:
	if s == G {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
	G = G + 1
	H = H + 4
	goto q
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = am
	D = B
	E = 7
s:
	if E != 0 {
		be = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = be
		an = 4
		C = C + an
		D = D + an
		E = E + -1
		goto s
	}
	b = am
	goto d
k:
	r = ai
	goto l
n:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(B+28+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36+t)), 0, 4))) = bk
	s = s + 1
	t = t + 4
	goto m
o:
	ar = F
	goto p
r:
	bl = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	bm = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))))
	aN = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))))
	aO = bm + aN
	aP = bl - aO
	*U(p.Add(a, u(b))) = u(aP)
	l = 32
	bn = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))))
	bo = j(*U(p.Add(a, v(u(c))+40)))
	aQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))))
	aR = bo + aQ
	aS = aP>>(uint(l)%64) + bn - aR
	*U(p.Add(a, v(u(b))+4)) = u(aS)
	bp = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
	bq = j(*U(p.Add(a, v(u(c))+44)))
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))))
	aU = bq + aT
	aV = aS>>(uint(l)%64) + bp - aU
	*U(p.Add(a, v(u(b))+8)) = u(aV)
	br = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	aW = j(*U(p.Add(a, v(u(c))+48)))
	aX = aO + br + aV>>(uint(l)%64) - aW
	*U(p.Add(a, v(u(b))+12)) = u(aX)
	bs = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))))
	aY = aR - aN + bs + aX>>(uint(l)%64)
	*U(p.Add(a, v(u(b))+16)) = u(aY)
	bt = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))))
	aZ = aU - aQ + bt + aY>>(uint(l)%64)
	*U(p.Add(a, v(u(b))+20)) = u(aZ)
	bu = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	af = aW - aT + bu + aZ>>(uint(l)%64)
	*U(p.Add(a, v(u(b))+24)) = u(af)
	as = 1
	J = base.I32_wrap_i64(j(v(af) >> (uint(l) % 64)))
	if J < as {
		goto t
	}
	d = b
	e = b
	f = J*28 + 9417812
	w = 0
	K = 7
u:
	if 3 < u(K) {
		goto v
	}
	x = w
	n = 0
w:
	if 12 == n {
		goto x
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 4)))
	au = at - x
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = au - av
	x = base.B2i32(u(au) < u(av)) + base.B2i32(u(at) < u(x))
	n = n + 4
	goto w
c:
	if Y != 0 {
		goto y
	}
	aJ = c
z:
	bf = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, c, b, 9417840, 7)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto A
	}
	aK = c
B:
	aa = b
	ab = aK
	ac = 7
C:
	if ac == 0 {
		goto D
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bh
	aL = 4
	aa = aa + aL
	ab = ab + aL
	ac = ac + -1
	goto C
t:
	if -1 < af {
		Y = as
		Z = 574
		goto c
	}
	g = b
	h = b
	k = (J^-1)*28 + 9417840
	ag = 0
	S = 7
E:
	if 3 < u(S) {
		goto F
	}
	ah = ag
	o = 0
G:
	if 12 == o {
		goto H
	}
	bv = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 4))))
	bw = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+o)), 0, 4))))
	a0 = ah + bv + bw
	*U(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 4))) = u(a0)
	ah = j(v(a0) >> 32)
	o = o + 4
	goto G
x:
	Y = x
	Z = 574
	goto c
v:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = aw - w
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ax - ay
	if u(aw) < u(w) {
		goto I
	}
	az = 0
J:
	aA = 4
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e+aA)), 0, 4)))
	L = az - base.B2i32(u(ax) < u(ay)) + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = L - aC
	N = 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 4)))
	O = aD - base.B2i32(u(L) < u(aC)) - base.B2i32(u(aB) < u(L))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4))) = O - aE
	P = 12
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 4)))
	Q = aF - base.B2i32(u(O) < u(aE)) - base.B2i32(u(aD) < u(O))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 4))) = Q - aG
	R = 16
	d = d + R
	e = e + R
	f = f + R
	w = base.B2i32(u(aF) < u(Q)) + base.B2i32(u(Q) < u(aG))
	K = K + -4
	goto u
I:
	az = -1
	goto J
K:
	if aH != 0 {
		goto L
	}
	aI = 575
M:
	Y = aH
	Z = aI
	goto c
F:
	bx = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
	by = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	a1 = ag + bx + by
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = u(a1)
	T = 4
	bz = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+T)), 0, 4))))
	bA = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+T)), 0, 4))))
	A = 32
	a2 = bz + bA + j(v(a1)>>(uint(A)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 4))) = u(a2)
	V = 8
	bB = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+V)), 0, 4))))
	bC = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 4))))
	a3 = bB + bC + j(v(a2)>>(uint(A)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(g+V)), 0, 4))) = u(a3)
	W = 12
	bD = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+W)), 0, 4))))
	bE = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+W)), 0, 4))))
	a4 = bD + bE + j(v(a3)>>(uint(A)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 4))) = u(a4)
	X = 16
	g = g + X
	h = h + X
	k = k + X
	ag = j(v(a4) >> (uint(A) % 64))
	S = S + -4
	goto E
H:
	aH = base.I32_wrap_i64(ah)
	goto K
L:
	aI = 574
	goto M
y:
	aJ = b
	goto z
A:
	aK = aJ
	goto B
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 7
	y = *I(p.Add(a, v(u(l0))+4))
	if y < 1 {
		aM = y
		goto N
	}
	bi = *I(p.Add(a, u(l0)))
	z = y
	ad = y<<2 + bi + -4
O:
	if 1 <= z {
		goto P
	}
	ae = 0
Q:
	*I(p.Add(a, v(u(l0))+4)) = ae
	aM = ae
N:
	if aM != 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
R:
	goto h
P:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bj != 0 {
		ae = z
		goto Q
	}
	z = z + -1
	ad = ad + -4
	goto O
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, ai, F, aj, k, ak, al, G, am, d, o, H, an, ao, J, ap i
	var aq, ar, K, as, at, au, g, q, h, av, L, N, O, l, e, r i
	var s, P, aw, t, ax, ay, az, Q, R, aA, aB, aC, w, j, x, S i
	var aD, aE, T, aF, y, aG, z, aH, U, b, aI, n, aJ, f, aK, V i
	var aL, aM, W, aN, aO, aP, aQ, X, aR, aS, aT, aU, aV, Y, aW, aX i
	var aY, aZ, Z, a0, a1, a2, a3, aa, a4, a5, A, a6, a7, a8, c, ab i
	var a9, ac, ba, C, ad, ae, af, D, E, bb, bc, ag, bd i
	_ = aw
	if l3 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 523070, 285, 76504)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 16, 100, F, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return 0
l:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if u(k) < 4 {
		goto d
	}
	if k&252 == 4 {
		goto d
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 523070, 294, 76504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 16, 102, G, G)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		return 0
	}
a:
	return 0
d:
	d = k & 254
	o = k & 1
	if o == 0 {
		goto e
	}
	H = 0
	if base.B2i32(d == H)|base.B2i32(d == 4) == H {
		goto e
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 523070, 298, 76504)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 16, 102, J, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return 0
e:
	if d != 0 {
		goto m
	}
	if l3 == 1 {
		goto n
	}
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 523070, 304, 76504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 16, 102, K, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 0
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = q + -1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if av&4 == 0 {
		goto o
	}
	L = *I(p.Add(a, v(u(g))+8))
	N = 0
	if N < L {
		goto p
	}
	O = N
q:
	l = 0
	e = l
	r = l
	s = l
	P = l
r:
	if O == e {
		goto s
	}
	aw = base.B2i32(h == e)
	if h == e {
		goto t
	}
	t = P
u:
	ax = *I(p.Add(a, u(g)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+r)), 0, 4)))
	az = Fn1357(m, ay)
	a = m.M
	if h == e {
		goto v
	}
	Q = 0
w:
	e = e + 1
	r = r + 4
	s = (t^-1)&32 + s + Q
	P = t
	goto r
n:
	at = Fn2064(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return at
x:
	y = 0
	if l4 != 0 {
		U = y
		b = l4
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	z = Fn1416(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if z != 0 {
		U = z
		b = z
		goto f
	}
	return 0
c:
	j = base.I32_div_s(w+7, i(8))
	x = 1
	if d == 2 {
		goto y
	}
	S = j<<(uint(x)%32) | x
z:
	if l3 == S {
		goto x
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 523070, 315, 76504)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 16, 102, T, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 0
o:
	if q != 0 {
		goto A
	}
	w = 0
	goto c
p:
	O = L
	goto q
s:
	if q != 0 {
		goto B
	}
	R = 0
C:
	w = R
	goto c
t:
	t = -1
	goto u
v:
	Q = az
	goto w
B:
	R = s
	goto C
A:
	aA = *I(p.Add(a, u(g)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+h<<2)), 0, 4)))
	aC = Fn1357(m, aB)
	a = m.M
	w = aC + h<<5
	goto c
y:
	S = j + x
	goto z
f:
	Fn1421(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = Fn1423(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f == 0 {
		c = y
		goto b
	}
	V = l2 + 1
	aL = Fn1374(m, V, j, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		c = y
		goto b
	}
	W = 0
	aN = *I(p.Add(a, v(u(l0))+40))
	aO = Fn1388(m, n, aN)
	a = m.M
	if aO < W {
		goto D
	}
	Fn2571(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2573(m, 523070, 334, 76504)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 16, 102, X, X)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = W
b:
	if b == 0 {
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if ab == 0 {
		goto E
	}
	*I(p.Add(a, v(u(b))+36)) = ab + -1
F:
	Fn1420(m, U)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return c
D:
	if d != 2 {
		goto G
	}
	aS = Fn2089(m, l0, l1, n, o, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto h
	}
i:
	c = 0
	goto b
h:
	c = 1
	goto b
G:
	aU = Fn1374(m, V+j, j, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto i
	}
	Y = 0
	aW = *I(p.Add(a, v(u(l0))+40))
	aX = Fn1388(m, f, aW)
	a = m.M
	if aX < Y {
		goto H
	}
	Fn2571(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2573(m, 523070, 345, 76504)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 16, 102, Z, Z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = Y
	goto b
H:
	if d != 6 {
		goto j
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 <= a1 {
		goto I
	}
	aa = 0
J:
	if o == aa {
		goto j
	}
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 523070, 350, 76504)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 16, 102, A, A)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c = A
	goto b
j:
	a7 = Fn2066(m, l0, l1, n, f, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto i
	}
	goto h
I:
	a2 = *I(p.Add(a, u(f)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	aa = a3 & 1
	goto J
g:
	goto F
E:
	a9 = *I(p.Add(a, v(u(b))+24))
	ac = a9 + -1
	*I(p.Add(a, v(u(b))+24)) = ac
	ba = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ba+ac<<2)), 0, 4)))
	ad = *I(p.Add(a, v(u(b))+32))
	if u(ad) <= u(C) {
		goto k
	}
	ae = *I(p.Add(a, v(u(b))+12))
	af = C - ad
	*I(p.Add(a, v(u(b))+12)) = ae + af
	D = af
	E = (ae + -1) & 15
K:
	if D == 0 {
		goto k
	}
	if E != 0 {
		goto L
	}
	bb = *I(p.Add(a, v(u(b))+4))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bc
	ag = 15
M:
	D = D + 1
	E = ag
	goto K
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = C
	goto g
L:
	ag = E + -1
	goto M
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, az, w, e, f, g, x, y, Y, z, Z, A, aa, aA, ab, ac i
	var h, q, ad, a9, ba, aB, bb, bc, bd, ae, be, aC, bf, aD, aE, C i
	var D, E, F, G, aF, H, aG, aH, aI, aJ, l, af, j, ag, bg, bh i
	var bi, bj, bk, ah, ai, aj, ak, bl, aK, aL, J, K, L, N, O, aM i
	var aN, P, aO, aP, aQ, aR, n, al, d, am, bm, bn, bo, bp, bq, an i
	var ao, ap, o, aq, br, bs, bt, bu, bv, aS, bw, aT, bx, aU, aV, r i
	var ar, aW, as, at, au, av, k, aw, by, Q, R, c, bz, b, bA, S i
	var bB, bC, T, bD, bE, U, bF, bG, aX, V, bH, bI, bJ, bK, bL, bM i
	var bN, bO, aY, W, bP, bQ, bR, bS, bT, bU, bV, bW, aZ, X, bX, bY i
	var bZ, b0, b1, b2, b3, b4, s, b5, t, b6, ax, a0, b7, a1, b8, a2 i
	var a3, b9, a4, ca, a5, a6, cb, a7, cc, a8 i
	ay = 0
	az = -1
	if l0 == ay {
		r = az
		goto a
	}
	if l2 == 0 {
		r = az
		goto a
	}
	if l1 == 128 {
		goto b
	}
	if l1 == 256 {
		goto b
	}
	if l1 == 192 {
		goto b
	}
	ar = -2
d:
	if ar < 0 {
		a8 = ar
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4)))
	as = ay
	at = aW << 4
	au = aW << 2
	av = 0
f:
	if av < au {
		goto g
	}
	k = l2 + 28
	aw = 1
h:
	by = *I(p.Add(a, v(u(l2))+240))
	if aw < by {
		goto i
	}
	a8 = 0
e:
	return a8
a:
	ar = r
	goto d
b:
	if l1 != 128 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4))) = 10
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	x = w<<(uint(e)%32) | w&f<<(uint(g)%32) | (i(u(w)>>(uint(g)%32))&f | i(u(w)>>(uint(e)%32)))
	*I(p.Add(a, u(l2))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = y<<(uint(e)%32) | y&f<<(uint(g)%32) | (i(u(y)>>(uint(g)%32))&f | i(u(y)>>(uint(e)%32)))
	*I(p.Add(a, v(u(l2))+4)) = Y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Z = z<<(uint(e)%32) | z&f<<(uint(g)%32) | (i(u(z)>>(uint(g)%32))&f | i(u(z)>>(uint(e)%32)))
	*I(p.Add(a, v(u(l2))+8)) = Z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = A<<(uint(e)%32) | A&f<<(uint(g)%32) | (i(u(A)>>(uint(g)%32))&f | i(u(A)>>(uint(e)%32)))
	*I(p.Add(a, v(u(l2))+12)) = aa
	if l1 != 128 {
		goto k
	}
	aA = x
	ab = 9479440
	ac = -160
l:
	h = l2 + ac
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+172)), 0, 4)))
	ad = 1020
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>14)&ad)), 9475347, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>6)&ad)), 9476370, 1))))
	aB = 16
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&255<<2)), 9477393, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>22)&ad)), 9478416, 1))))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ae = a9<<24 ^ aA ^ ba<<(uint(aB)%32) ^ bb<<8 ^ bc ^ bd
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = ae
	be = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	aC = be ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 4))) = aC
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(h+168)), 0, 4)))
	aD = bf ^ aC
	*I(p.Add(a, base.MemoryEA(m, v(u(h+184)), 0, 4))) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = aD ^ q
	aE = ac + aB
	if aE != 0 {
		aA = ae
		ab = ab + 4
		ac = aE
		goto l
	}
m:
	r = 0
	goto a
j:
	if l1 == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4))) = 12
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4))) = 14
	goto c
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = 24
	E = 65280
	F = 8
	*I(p.Add(a, v(u(l2))+16)) = C<<(uint(D)%32) | C&E<<(uint(F)%32) | (i(u(C)>>(uint(F)%32))&E | i(u(C)>>(uint(D)%32)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aF = G<<(uint(D)%32) | G&E<<(uint(F)%32) | (i(u(G)>>(uint(F)%32))&E | i(u(G)>>(uint(D)%32)))
	*I(p.Add(a, v(u(l2))+20)) = aF
	if l1 != 192 {
		goto n
	}
	H = -168
	aG = x
	aH = aa
	aI = Y
	aJ = Z
	l = aF
	af = 9479440
o:
	j = l2 + H
	ag = 1020
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&ag)), 9475347, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&ag)), 9476370, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&ag)), 9478416, 1))))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = bg<<24 ^ aG ^ bh<<16 ^ bi<<8 ^ bj ^ bk
	*I(p.Add(a, base.MemoryEA(m, v(u(j+192)), 0, 4))) = ah
	ai = aI ^ ah
	*I(p.Add(a, base.MemoryEA(m, v(u(j+196)), 0, 4))) = ai
	aj = aJ ^ ai
	*I(p.Add(a, base.MemoryEA(m, v(u(j+200)), 0, 4))) = aj
	ak = aH ^ aj
	*I(p.Add(a, base.MemoryEA(m, v(u(j+204)), 0, 4))) = ak
	if H == 0 {
		goto m
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4)))
	aK = bl ^ ak
	*I(p.Add(a, base.MemoryEA(m, v(u(j+208)), 0, 4))) = aK
	aL = aK ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(j+212)), 0, 4))) = aL
	H = H + 24
	aG = ah
	aH = ak
	aI = ai
	aJ = aj
	l = aL
	af = af + 4
	goto o
n:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, v(u(l2))+24)) = J<<(uint(K)%32) | J&L<<(uint(N)%32) | (i(u(J)>>(uint(N)%32))&L | i(u(J)>>(uint(K)%32)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aM = O<<(uint(K)%32) | O&L<<(uint(N)%32) | (i(u(O)>>(uint(N)%32))&L | i(u(O)>>(uint(K)%32)))
	*I(p.Add(a, v(u(l2))+28)) = aM
	aN = 0
	if l1 != 256 {
		r = aN
		goto a
	}
	P = -192
	aO = x
	aP = aa
	aQ = Y
	aR = Z
	n = aM
	al = 9479440
p:
	d = l2 + P
	am = 1020
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&am)), 9475347, 1))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&am)), 9476370, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9477393, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&am)), 9478416, 1))))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	an = bm<<24 ^ aO ^ bn<<16 ^ bo<<8 ^ bp ^ bq
	*I(p.Add(a, base.MemoryEA(m, v(u(d+224)), 0, 4))) = an
	ao = aQ ^ an
	*I(p.Add(a, base.MemoryEA(m, v(u(d+228)), 0, 4))) = ao
	ap = aR ^ ao
	*I(p.Add(a, base.MemoryEA(m, v(u(d+232)), 0, 4))) = ap
	o = aP ^ ap
	*I(p.Add(a, base.MemoryEA(m, v(u(d+236)), 0, 4))) = o
	if P == 0 {
		r = aN
		goto a
	}
	aq = 1020
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&aq)), 9475347, 1))))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&aq)), 9476370, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&aq)), 9477393, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9478416, 1))))
	aS = br<<24 ^ bs ^ bt<<16 ^ bu<<8 ^ bv
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = aS
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d+212)), 0, 4)))
	aT = bw ^ aS
	*I(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 4))) = aT
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 4)))
	aU = bx ^ aT
	*I(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 4))) = aU
	aV = aU ^ n
	*I(p.Add(a, base.MemoryEA(m, v(u(d+252)), 0, 4))) = aV
	P = P + 32
	aO = an
	aP = o
	aQ = ao
	aR = ap
	n = aV
	al = al + 4
	goto p
g:
	s = l2 + as
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = l2 + at
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(s))) = b6
	*I(p.Add(a, u(t))) = b5
	ax = 4
	a0 = s + ax
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a1 = t + ax
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	*I(p.Add(a, u(a0))) = b8
	*I(p.Add(a, u(a1))) = b7
	a2 = 8
	a3 = s + a2
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a4 = t + a2
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	*I(p.Add(a, u(a3))) = ca
	*I(p.Add(a, u(a4))) = b9
	a5 = 12
	a6 = s + a5
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a7 = t + a5
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, u(a6))) = cc
	*I(p.Add(a, u(a7))) = cb
	as = as + 16
	at = at + -16
	au = au + -4
	av = av + ax
	goto f
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = 14
	c = 1020
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Q)>>(uint(R)%32))&c)), 9478416, 1))))
	b = 2
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz<<(uint(b)%32))), 9480512, 4)))
	S = 22
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Q)>>(uint(S)%32))&c)), 9478416, 1))))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB<<(uint(b)%32))), 9479488, 4)))
	T = 6
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Q)>>(uint(T)%32))&c)), 9478416, 1))))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD<<(uint(b)%32))), 9481536, 4)))
	U = 255
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q&U<<(uint(b)%32))), 9478416, 1))))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF<<(uint(b)%32))), 9482560, 4)))
	*I(p.Add(a, u(k))) = bA ^ bC ^ bE ^ bG
	aX = k + -12
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(V)>>(uint(R)%32))&c)), 9478416, 1))))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH<<(uint(b)%32))), 9480512, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(V)>>(uint(S)%32))&c)), 9478416, 1))))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ<<(uint(b)%32))), 9479488, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(V)>>(uint(T)%32))&c)), 9478416, 1))))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL<<(uint(b)%32))), 9481536, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(V&U<<(uint(b)%32))), 9478416, 1))))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<(uint(b)%32))), 9482560, 4)))
	*I(p.Add(a, u(aX))) = bI ^ bK ^ bM ^ bO
	aY = k + -8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(W)>>(uint(R)%32))&c)), 9478416, 1))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<(uint(b)%32))), 9480512, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(W)>>(uint(S)%32))&c)), 9478416, 1))))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR<<(uint(b)%32))), 9479488, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(W)>>(uint(T)%32))&c)), 9478416, 1))))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT<<(uint(b)%32))), 9481536, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(W&U<<(uint(b)%32))), 9478416, 1))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV<<(uint(b)%32))), 9482560, 4)))
	*I(p.Add(a, u(aY))) = bQ ^ bS ^ bU ^ bW
	aZ = k + -4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(X)>>(uint(R)%32))&c)), 9478416, 1))))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX<<(uint(b)%32))), 9480512, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(X)>>(uint(S)%32))&c)), 9478416, 1))))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ<<(uint(b)%32))), 9479488, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(X)>>(uint(T)%32))&c)), 9478416, 1))))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1<<(uint(b)%32))), 9481536, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X&U<<(uint(b)%32))), 9478416, 1))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3<<(uint(b)%32))), 9482560, 4)))
	*I(p.Add(a, u(aZ))) = bY ^ b0 ^ b2 ^ b4
	k = k + 16
	aw = aw + 1
	goto h
}
func Fn5241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, d, s, t, w, f, x, y, e, h, j, z, A, B, C i
	var D, E, k, F, G, H, J, l, K, L, N, O, n, P, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, o, at, au, g, av i
	var aw, ax, ay, az, aA, aB, aC, aD, q, aE, aF, aG, aH, c i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = B, D, H, N, R, T, V, X, Z, ac, ae, ah, aj, am, ao, ar
	_, _, _, _ = aw, az, aC, aG
	r = m.G0
	b = r - 96
	m.G0 = b
	d = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch s {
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
	default:
		c = d
	}
b:
	m.G0 = b + 96
	return c
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = aF
	*I(p.Add(a, v(u(b))+64)) = aE
	aG = Fn1302(m, l0, 172249, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = d
	goto b
l:
	az = Fn1302(m, l0, 1028487, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = Fn1106(m, l0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = d
	goto b
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	au = *I(p.Add(a, u(o)))
	g = Fn5318(m, at, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	c = 0
	goto b
h:
	ao = Fn1302(m, l0, 1027803, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ar = Fn4272(m, l0, aq, 0, 8520479)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = d
	goto b
j:
	aj = Fn1302(m, l0, 1028402, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	am = Fn5112(m, l0, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = d
	goto b
f:
	ae = Fn1302(m, l0, 1028359, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ah = Fn5112(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = d
	goto b
e:
	Z = Fn1302(m, l0, 1027634, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ac = Fn5112(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = d
	goto b
i:
	X = Fn1302(m, l0, 1017643, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = d
	goto b
g:
	V = Fn1302(m, l0, 1017670, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
	goto b
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	f = Fn4149(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 1210 {
		goto o
	}
	if h != 22 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = A
	*I(p.Add(a, u(b))) = z
	B = Fn1302(m, l0, 172226, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = d
		goto b
	}
a:
	return 0
p:
	switch f + -1208 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	if f == 649 {
		goto m
	}
s:
	T = Fn1302(m, l0, 1017619, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = d
	goto b
c:
	D = Fn1302(m, l0, 1017619, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto b
o:
	if h == 12 {
		goto p
	}
	goto c
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = Q
	*I(p.Add(a, v(u(b))+48)) = P
	R = Fn1302(m, l0, 172202, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = L
	*I(p.Add(a, v(u(b))+32)) = K
	N = Fn1302(m, l0, 172178, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = d
	goto b
q:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = G
	*I(p.Add(a, v(u(b))+16)) = F
	H = Fn1302(m, l0, 172147, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = d
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = g
	aw = Fn1302(m, l0, 174198, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn3734(m, g, 525485, 290)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn7330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, c, E, F, G, H, K, f, L, N, O, g, P, Q, R, S i
	var h, T, V, W, X, k, Y, r, Z, aa, ab, l, ac, n, s, o i
	var t, w, x, ad, ae, af, ag, ah, q, ai, y, z, aj, ak, al, e i
	var am, an, ao, ap, aq, A, ar, as, at, au, av, B, aw, d, ax, ay i
	var az, aA, aB, aC, aD, aE, b i
	var C, aF, aG j
	_ = ax
	D = m.G0
	c = D - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if E == 1 {
		goto f
	}
	Fn7328(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+136))
	switch G {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
f:
	if l2 == 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l0))+72))
	if u(Q) <= u(l3) {
		goto i
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 528414, 508, 481889)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 36, 124, h, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+136)) = 2
	b = h
b:
	m.G0 = c + 16
	return b
a:
	return 0
g:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 528414, 501, 481889)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 193, g, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = g
	goto b
h:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 528414, 497, 481889)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 192, f, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = f
	goto b
d:
	r = 0
	if l4 == r {
		n = r
		goto e
	}
	Z = *I(p.Add(a, v(u(l0))+92))
	if u(l5) <= u(Z) {
		n = l5
		goto e
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 528414, 522, 481889)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 184, l, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = l
	goto b
i:
	V = *I(p.Add(a, v(u(l0))+76))
	if u(l3) <= u(V) {
		goto d
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 528414, 513, 481889)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 36, 106, k, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+136)) = 2
	b = k
	goto b
e:
	*I(p.Add(a, v(u(l0))+136)) = 2
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4)))))
	o = 1
	t = s + o
	if u(o) < u(t) {
		goto j
	}
	w = o
k:
	if s != 0 {
		goto l
	}
	x = 0
m:
	*I(p.Add(a, v(u(l0))+124)) = x
	if l2 != 0 {
		goto n
	}
	y = l4
	z = n
o:
	aj = *I(p.Add(a, v(u(l0))+64))
	ak = *I(p.Add(a, v(u(l0))+72))
	al = *I(p.Add(a, v(u(l0))+76))
	e = Fn7335(m, l0, c+12, aj, ak, al, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+72))
	if u(e) < u(an) {
		goto p
	}
	ao = *I(p.Add(a, v(u(l0))+76))
	if u(e) <= u(ao) {
		goto q
	}
p:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 528414, 565, 481889)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 189, A, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	aC = *I(p.Add(a, v(u(c))+12))
	Fn7336(m, l0, aC, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+136))
	b = base.B2i32(aE == 1)
	goto b
j:
	w = t
	goto k
l:
	x = w
	goto m
n:
	ad = *I(p.Add(a, v(u(l0))+16))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i, i) i)(m, l0, l2, l3, l4, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		y = 0
		z = 0
		goto o
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 528414, 550, 481889)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 204, q, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = q
	goto b
q:
	as = *I(p.Add(a, v(u(c))+12))
	at = *I(p.Add(a, v(u(l0))+16))
	au = m.T0[at].(func(*base.Module, i, i, i, i, i) i)(m, l0, as, e, y, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	B = 1
	*I(p.Add(a, v(u(l0))+96)) = B
	*I(p.Add(a, v(u(l0))+136)) = B
	aw = m.G0
	d = aw - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	C = 1000000000
	ax = Fn9115(m, 0, C, d+8)
	a = m.M
	aF = *J(p.Add(a, v(u(d))+8))
	aG = base.I64_div_u_s(aF, C)
	m.G0 = d + 16
	*J(p.Add(a, v(u(l0))+104)) = aG
	ay = *I(p.Add(a, v(u(l0))+124))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(ay))
	az = *I(p.Add(a, v(u(l0))+24))
	if az == 0 {
		goto c
	}
	aA = Fn7329(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+128)) = aA
	goto c
}
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, N, c, O, P, h, Q, k, R, T, U, V, W, o, d, f i
	var D, q, X, l, Y, E, r, s, Z, aa, ab, F, ac, ad, t, ae i
	var af, ag, G, ah, w, e, g, H, x, ai, n, aj, K, y, z, ak i
	var al, am, L, an, ao, A, ap, aq, ar, as i
	var at, au, av, aw, ax, ay j
	C = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if P < C {
		goto e
	}
	h = l1
f:
	Q = m.G1
	k = Q + 28
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = 0
	T = Fn9461(m, h, c+12, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R
	if V != 68 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if o < 0 {
		goto h
	}
	d = o
i:
	f = d + 14
	if 2147483640 <= u(f) {
		goto b
	}
	if 10 < u(f) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(f)
	l = c + 16
k:
	if d == 0 {
		r = l
		goto c
	}
	Y = *I(p.Add(a, u(l0)))
	if o < 0 {
		goto l
	}
	E = l0
m:
	base.MemoryCopy(m, l, E, d)
	r = l
c:
	s = r + d
	Z = 0
	at = *J(p.Add(a, base.MemoryEA(m, 0, 424419, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = at
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 14, 1))) = b(Z)
	au = *J(p.Add(a, base.MemoryEA(m, 0, 424425, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+6)), 0, 8))) = au
	aa = *I(p.Add(a, v(u(c))+16))
	ab = i(*S(p.Add(a, v(u(c))+27)))
	if ab < 0 {
		goto n
	}
	F = c + 16
o:
	Fn12960(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto p
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = O
	goto f
a:
	return 0
b:
	Fn9654(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = *I(p.Add(a, v(u(c))+12))
	if G != h {
		goto r
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if w < 0 {
		goto s
	}
	e = w
t:
	g = e + 15
	if 2147483640 <= u(g) {
		goto b
	}
	if 10 < u(g) {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(g)
	n = c + 16
v:
	if e == 0 {
		y = n
		goto d
	}
	aj = *I(p.Add(a, u(l0)))
	if w < 0 {
		goto w
	}
	K = l0
x:
	base.MemoryCopy(m, n, K, e)
	y = n
d:
	z = y + e
	ak = 0
	aw = *J(p.Add(a, base.MemoryEA(m, 0, 282877, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = aw
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 15, 1))) = b(ak)
	ax = *J(p.Add(a, base.MemoryEA(m, 0, 282884, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+7)), 0, 8))) = ax
	al = *I(p.Add(a, v(u(c))+16))
	am = i(*S(p.Add(a, v(u(c))+27)))
	if am < 0 {
		goto y
	}
	L = c + 16
z:
	Fn50422(m, L)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto A
	}
	goto q
h:
	d = W
	goto i
j:
	D = f | 7
	q = Fn9012(m, D+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = D + -2147483647
	if d == 0 {
		r = q
		goto c
	}
	l = q
	goto k
l:
	E = Y
	goto m
p:
	ad = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = c + 16
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < ae {
		goto B
	}
	af = *I(p.Add(a, u(t)))
	ag = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
n:
	F = aa
	goto o
r:
	if l2 == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G - h
C:
	m.G0 = c + 32
	return T
s:
	e = ah
	goto t
u:
	H = g | 7
	x = Fn9012(m, H+1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = H + -2147483647
	if e == 0 {
		y = x
		goto d
	}
	n = x
	goto v
w:
	K = aj
	goto x
A:
	ao = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = c + 16
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < ap {
		goto D
	}
	aq = *I(p.Add(a, u(A)))
	ar = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
y:
	L = al
	goto z
}
func Fn8162(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, d, aa, ab, y, ac, z, A, C, D, ad, f, g, h, k, l i
	var E, ae, F, G, H, b, af, ag, ah, K, ai, aj, L, ak, al, n i
	var am, e, o, N, an, ao, ap, O, P, q, Q, R, aq, r, S, ar i
	var T, U, as, V, at, s, au, W, av, X, aw, ax, ay, az, aA, aB i
	var t, aC, Y, aD, w, aE, aF, c, aG, x, aH i
	var aI j
	Z = m.G0
	d = Z - 16
	m.G0 = d
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aa != 0 {
		goto d
	}
	x = -1
c:
	m.G0 = d + 16
	return x
e:
	Fn8163(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	y = ab & 8
	if y == 0 {
		goto f
	}
	ac = *I(p.Add(a, v(u(l0))+12))
	g = ac
g:
	if g != 0 {
		k = g
		goto h
	}
	h = d + 16
	*I(p.Add(a, v(u(l0))+16)) = h
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l0))+8)) = d + 15
	k = h
h:
	l = *I(p.Add(a, v(u(l0))+16))
	E = 0
	if y == E {
		b = E
		goto i
	}
	ae = *I(p.Add(a, v(u(l0))+8))
	F = base.I32_div_s(l-ae, i(2))
	G = 4
	if u(F) < u(G) {
		goto j
	}
	H = G
k:
	b = H
i:
	if k != l {
		goto l
	}
	if b == 0 {
		goto m
	}
	af = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, af, l-b, b)
m:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if ag != 1 {
		goto n
	}
	ah = *I(p.Add(a, v(u(l0))+8))
	K = b + ah
	ai = *I(p.Add(a, v(u(l0))+16))
	aj = *I(p.Add(a, v(u(l0))+64))
	L = Fn9393(m, K, 1, ai-K, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if L != 0 {
		goto o
	}
	c = -1
a:
	aG = *I(p.Add(a, v(u(l0))+8))
	if aG != d+15 {
		x = c
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	x = c
	goto c
f:
	*I(p.Add(a, v(u(l0))+28)) = 0
	*J(p.Add(a, v(u(l0))+20)) = 0
	*I(p.Add(a, v(u(l0))+92)) = 8
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if z != 0 {
		goto p
	}
	A = 56
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4)))
	*I(p.Add(a, v(u(l0))+8)) = C
	if z != 0 {
		goto r
	}
	D = 60
s:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 4)))
	f = C + ad
	*I(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+12)) = f
	g = f
	goto g
p:
	A = 32
	goto q
r:
	D = 52
	goto s
j:
	H = F
	goto k
l:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	c = aF
	goto a
n:
	e = *I(p.Add(a, v(u(l0))+40))
	o = *I(p.Add(a, v(u(l0))+36))
	if e != o {
		goto t
	}
	O = e
	P = e
u:
	aI = *J(p.Add(a, v(u(l0))+72))
	*J(p.Add(a, v(u(l0))+80)) = aI
	q = *I(p.Add(a, v(u(l0))+32))
	Q = P - O
	R = q + Q
	*I(p.Add(a, v(u(l0))+36)) = R
	aq = *I(p.Add(a, v(u(l0))+52))
	if q == l0+44 {
		goto v
	}
	r = aq
w:
	*I(p.Add(a, v(u(l0))+40)) = q + r
	S = r - Q
	ar = *I(p.Add(a, v(u(l0))+60))
	T = ar - b
	if u(S) < u(T) {
		goto x
	}
	U = T
y:
	as = *I(p.Add(a, v(u(l0))+64))
	V = Fn9393(m, R, 1, U, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if V != 0 {
		goto z
	}
	c = -1
	goto a
o:
	al = *I(p.Add(a, v(u(l0))+8))
	n = al + b
	*I(p.Add(a, v(u(l0))+12)) = n
	*I(p.Add(a, v(u(l0))+16)) = n + L
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	c = am
	goto a
b:
	return 0
t:
	N = e - o
	if N == 0 {
		goto A
	}
	an = *I(p.Add(a, v(u(l0))+32))
	base.MemoryCopy(m, an, o, N)
A:
	ao = *I(p.Add(a, v(u(l0))+36))
	ap = *I(p.Add(a, v(u(l0))+40))
	O = ao
	P = ap
	goto u
v:
	r = 8
	goto w
z:
	s = *I(p.Add(a, v(u(l0))+68))
	if s == 0 {
		goto e
	}
	au = *I(p.Add(a, v(u(l0))+36))
	W = au + V
	*I(p.Add(a, v(u(l0))+40)) = W
	av = *I(p.Add(a, v(u(l0))+32))
	X = *I(p.Add(a, v(u(l0))+8))
	aw = *I(p.Add(a, v(u(l0))+60))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, s, l0+72, av, W, l0+36, X+b, X+aw, d+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 3 {
		goto B
	}
	aB = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+16)) = aB
	t = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+12)) = t
	*I(p.Add(a, v(u(l0))+8)) = t
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	c = aC
	goto a
x:
	U = S
	goto y
B:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aD = *I(p.Add(a, v(u(l0))+8))
	w = aD + b
	if Y == w {
		c = -1
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = Y
	*I(p.Add(a, v(u(l0))+12)) = w
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	c = aE
	goto a
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, z, l, P, f, Q, d, e, A, h, C, n, D, E, F i
	var q, G, r, s, R, H, J, K, T, U, L, N, V, t, o, W i
	var k, X, w, Y, g, x, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, y, ak, al i
	var am j
	_, _ = P, X
	O = m.G0
	c = O - 16
	m.G0 = c
	if l2 == l1 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = i(*S(p.Add(a, v(u(l0))+11)))
	P = base.B2i32(l < 0)
	if l < 0 {
		goto f
	}
	f = 10
g:
	Q = *I(p.Add(a, v(u(l0))+4))
	if l < 0 {
		goto h
	}
	d = l
i:
	e = l2 - l1
	A = *I(p.Add(a, u(l0)))
	if l < 0 {
		goto j
	}
	h = l0
k:
	if u(l1) < u(h) {
		goto l
	}
	C = h + d
	if u(l1) < u(C+1) {
		goto m
	}
l:
	n = d + e
	if u(f-d) < u(e) {
		goto n
	}
	if z < 0 {
		goto o
	}
	D = l0
p:
	J = D
q:
	K = J + d
	if e == 0 {
		goto r
	}
	base.MemoryCopy(m, K, l1, e)
r:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+e)), 0, 1))) = b(T)
	U = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < U {
		goto s
	}
	*I(p.Add(a, v(u(l0))+4)) = n
a:
	m.G0 = c + 16
	return l0
f:
	f = z&2147483647 + -1
	goto g
h:
	d = Q
	goto i
c:
	if -1 < base.I32_extend8_s(y) {
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+4))
	al = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, ak, al&2147483647)
	a = m.M
	goto a
t:
	aj = i(*B(p.Add(a, v(u(c))+15)))
	y = aj
	goto c
d:
	Fn9654(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = n & 127
	*B(p.Add(a, v(u(l0))+11)) = b(ah)
	goto a
m:
	if 2147483640 <= u(e) {
		goto d
	}
	if 10 < u(e) {
		goto u
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	t = c + 4
v:
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, t, l1, e)
w:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+e)), 0, 1))) = b(o)
	W = *I(p.Add(a, v(u(c))+4))
	k = i(*S(p.Add(a, v(u(c))+15)))
	X = base.B2i32(k < o)
	if k < o {
		goto x
	}
	w = c + 4
y:
	Y = *I(p.Add(a, v(u(c))+8))
	if k < o {
		goto z
	}
	g = k
A:
	if u(f-d) < u(g) {
		goto B
	}
	if g == 0 {
		y = k
		goto c
	}
	if g == 0 {
		goto C
	}
	base.MemoryCopy(m, C, w, g)
C:
	x = g + d
	Z = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < Z {
		goto D
	}
	*I(p.Add(a, v(u(l0))+4)) = x
E:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 1))) = b(ab)
	y = k
	goto c
j:
	h = A
	goto k
n:
	E = 2147483639
	if u(E-f) < u(n-f) {
		goto d
	}
	if 1073741810 < u(f) {
		r = E
		goto F
	}
	F = f << 1
	if u(F) < u(n) {
		goto G
	}
	q = F
H:
	if u(q) < 11 {
		goto I
	}
	G = q | 7 + 1
J:
	r = G
F:
	s = Fn9012(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, s, h, d)
e:
	H = f + 1
	if H == 11 {
		goto K
	}
	Fn9018(m, h, H)
	a = m.M
K:
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, v(u(l0))+8)) = r | -2147483648
	J = s
	goto q
o:
	D = A
	goto p
G:
	q = n
	goto H
I:
	G = 11
	goto J
b:
	return 0
u:
	L = e | 7
	N = Fn9012(m, L+1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L + -2147483647
	*I(p.Add(a, v(u(c))+4)) = N
	*I(p.Add(a, v(u(c))+8)) = e
	t = N
	goto v
x:
	w = W
	goto y
B:
	Fn7944(m, l0, f, d-f+g, d, d, 0, g, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto L
	}
	goto t
z:
	g = Y
	goto A
D:
	aa = x & 127
	*B(p.Add(a, v(u(l0))+11)) = b(aa)
	goto E
L:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < ae {
		goto M
	}
	af = *I(p.Add(a, v(u(c))+4))
	ag = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, af, ag&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
}
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var O, P, Q, t, g, R, b, c, f, d, w, x, y, j, z, A i
	var C, n, o, q, r, D, E, F, G, T, J, K, L, U, k, l i
	var N, s, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	if l1-l0 < 3 {
		g = l0
		goto b
	}
	if l7&4 == 0 {
		g = l0
		goto b
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if O != 239 {
		g = l0
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if P != 187 {
		g = l0
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if Q != 191 {
		g = l0
		goto b
	}
	t = l0 + 3
	*I(p.Add(a, u(l2))) = t
	g = t
b:
	if u(l1) <= u(g) {
		goto e
	}
	R = *I(p.Add(a, u(l5)))
	b = g
	c = R
g:
	f = 1
	if u(l4) <= u(c) {
		e = f
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if u(d) <= u(l6) {
		goto h
	}
	return 2
a:
	return e
e:
	e = 0
	goto a
h:
	if base.I32_extend8_s(d) < 0 {
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(d)
	k = c
	l = 1
c:
	N = k + 2
	*I(p.Add(a, u(l5))) = N
	s = b + l
	*I(p.Add(a, u(l2))) = s
	if u(s) < u(l1) {
		b = s
		c = N
		goto g
	}
	goto e
i:
	if !(194 <= u(d)) {
		return 2
	}
	if 223 < u(d) {
		goto j
	}
	if l1-b < 2 {
		e = f
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if w&192 == 128 {
		goto k
	}
	return 2
j:
	if 239 < u(d) {
		goto l
	}
	y = l1 - b
	if y < 2 {
		e = f
		goto a
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	switch d + -224 {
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
k:
	x = w&63 | d<<6&1984
	if u(l6) < u(x) {
		e = 2
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(x)
	k = c
	l = 2
	goto c
l:
	if u(d) <= 244 {
		goto o
	}
	return 2
d:
	if y == 2 {
		e = f
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if z&192 == 128 {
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
	A = 63
	C = z&A | (j&A<<6 | d<<12)
	if u(l6) < u(C&65535) {
		e = 2
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(C)
	k = c
	l = 3
	goto c
o:
	n = l1 - b
	if n < 2 {
		e = f
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	q = base.I32_extend8_s(o)
	switch d + -240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if !(q <= -65) {
		return 2
	}
f:
	if n == 2 {
		e = f
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if r&192 == 128 {
		goto s
	}
	return 2
r:
	if q < -112 {
		goto f
	}
	return 2
q:
	if u((q+112)&255) < 48 {
		goto f
	}
	return 2
s:
	if n == 3 {
		e = f
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if D&192 != 128 {
		return 2
	}
	if l4-c < 3 {
		e = f
		goto a
	}
	E = D & 63
	F = r << 6
	G = d & 7
	if u(l6) < u(E|(F&4032|(o<<12&258048|G<<18))) {
		e = 2
		goto a
	}
	T = E | F&960 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(T)
	J = 4
	K = 2
	L = o << (uint(K) % 32)
	U = G<<8 | L&192 | L&60 | i(u(r)>>(uint(J)%32))&3 + 16320 | 55296
	*H(p.Add(a, u(c))) = h(U)
	k = c + K
	l = J
	goto c
}
func Fn9640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, c, R, B, d, S, T, h, C, U, k, l, V, n, D i
	var W, o, E, F, X, Y, Z, aa, ab, ac, ad, G, e, ae, af, q i
	var H, ag, r, K, ah, s, L, ai, aj, ak, al, am, g, f, an, ao i
	var t, N, ap, w, O, aq, x, P, ar, y, z, A, as, at, au, av i
	var aw, ax, ay i
	var az, aA j
	_, _, _, _, _, _, _, _ = X, aa, ac, ai, al, at, av, ax
	Q = m.G0
	b = Q - 48
	m.G0 = b
	if l0 != 0 {
		goto e
	}
	c = 1105
f:
	R = m.G1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	if B != 0 {
		goto g
	}
	if l2&64 != 0 {
		goto d
	}
	d = Fn9626(m, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 0
	C = Fn64572(m, T, 1, h, h)
	a = m.M
	if C == h {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
h:
	U = *I(p.Add(a, u(d)))
	k = 0
	l = Fn64572(m, U, 512, k, k)
	a = m.M
	if l == k {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 6
	*I(p.Add(a, u(l))) = 224781
i:
	V = *I(p.Add(a, u(d)))
	n = 0
	D = Fn64572(m, V, 65536, n, n)
	a = m.M
	if D == n {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
j:
	W = *I(p.Add(a, u(d)))
	o = 0
	E = Fn64572(m, W, 2, o, o)
	a = m.M
	if E == o {
		goto k
	}
	if u(c) < 10000 {
		goto l
	}
	F = c
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = base.I64_extend_i32_u(F)
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, u(b))) = c
	X = Fn9627(m, d, 13129, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto n
	}
	ax = Fn9629(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
e:
	c = l0
	goto f
d:
	G = 10934
	if l0 == 5 {
		g = G
		goto b
	}
	if l0 == 128 {
		g = G
		goto b
	}
	if u(c) < 210 {
		g = 13134
		goto b
	}
	if 9999 < u(c) {
		g = l0
		goto b
	}
	e = Fn9626(m, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = 0
	H = Fn64572(m, af, 1, q, q)
	a = m.M
	if H == q {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 1
o:
	ag = *I(p.Add(a, u(e)))
	r = 0
	K = Fn64572(m, ag, 65536, r, r)
	a = m.M
	if K == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 1
p:
	ah = *I(p.Add(a, u(e)))
	s = 0
	L = Fn64572(m, ah, 2, s, s)
	a = m.M
	if L == s {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 13140
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	*I(p.Add(a, v(u(b))+16)) = c
	ai = Fn9627(m, e, 13140, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto r
	}
	av = Fn9629(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
g:
	ac = Fn24115(m, B, c, 0, 2, l1, i(u(l2&1024)>>10))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l2&64 == 0 {
		goto c
	}
	goto d
a:
	return
l:
	F = 13129
	goto m
n:
	Z = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn9629(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
b:
	f = Fn9626(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = 0
	N = Fn64572(m, ao, 1, t, t)
	a = m.M
	if N == t {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 1
s:
	ap = *I(p.Add(a, u(f)))
	w = 0
	O = Fn64572(m, ap, 65536, w, w)
	a = m.M
	if O == w {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
t:
	aq = *I(p.Add(a, u(f)))
	x = 0
	P = Fn64572(m, aq, 2, x, x)
	a = m.M
	if P == x {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = base.I64_extend_i32_u(g)
u:
	ar = *I(p.Add(a, u(f)))
	y = 0
	z = Fn64572(m, ar, 524288, y, y)
	a = m.M
	if z == y {
		goto v
	}
	if l1 != 0 {
		goto w
	}
	A = 9359917
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = A
	as = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = as
v:
	at = Fn9629(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
r:
	ak = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn9629(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
w:
	A = l1
	goto x
}
func Fn10061(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, l, ac, ad i
	var ae, af, t, ag, ah, ai, n, aj, e, w, ak, al, am, x, an, ao i
	var y, ap, aq, ar, z, as, at, A, au, av, C, c, d, D, aw, E i
	var ax, ay, F, az, aA, aB, aC, aD, aE, f, aF, G, aG, aH, o, aI i
	var q, H, g, r, h, J, aJ, aK, aL, aM, aN, aO, aP, aQ, K, aR i
	var aS, aT, aU, L, aV, aW, aX, aY, aZ, a0, a1, a2, N, O, a3, a4 i
	var s i
	var a5, a6, P j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if k == 0 {
		goto f
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 169, 1))))
	if Q != 0 {
		l = k
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+116))
	S = *I(p.Add(a, v(u(l0))+128))
	T = Fn9977(m, k, R+4, S+-1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+168)) = b(T)
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+384)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8964, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 72, 4)))
	if Y != 3 {
		goto g
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	return 0
f:
	am = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 280, 4)))
	y = m.T0[ao].(func(*base.Module, i) i)(m, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 116, 4)))
	z = m.T0[ar].(func(*base.Module, i) i)(m, y)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = base.B2i32(z == 9)
	*B(p.Add(a, v(u(l0))+106)) = b(at)
	if z == 9 {
		goto d
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))) = b(A)
	au = *I(p.Add(a, v(u(l0))+128))
	if u(au) < 2 {
		s = A
		goto h
	}
	av = m.G1
	C = av + 384
	c = 4
	d = 0
	D = 1
i:
	aw = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aw+c)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 280, 4)))
	F = m.T0[ay].(func(*base.Module, i) i)(m, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 116, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 9 {
		goto j
	}
	aE = 1
	*B(p.Add(a, v(u(l0))+168)) = b(aE)
	N = d
k:
	O = D + 1
	a3 = *I(p.Add(a, v(u(l0))+128))
	if u(O) < u(a3) {
		c = c + 4
		d = N
		D = O
		goto i
	}
	a4 = i(*B(p.Add(a, v(u(l0))+168)))
	s = a4
h:
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	a6 = j(*B(p.Add(a, v(u(l0))+160)))
	if s&1 != 0 {
		goto l
	}
	P = a6
m:
	return P
c:
	ac = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	t = m.T0[af].(func(*base.Module, i, i) i)(m, l, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+116))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 106, 1))))
	if t != 0 {
		e = n
		goto e
	}
	if n&1 != 0 {
		e = n
		goto e
	}
	aj = i(*B(p.Add(a, v(u(l0))+168)))
	e = aj
e:
	w = 1
	ak = e & w
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	al = i(*B(p.Add(a, v(u(l0))+160)))
	return base.I64_extend_i32_u((e ^ -1) & base.B2i32(al&255 != t&w))
a:
	return 0
g:
	aa = 1
	*B(p.Add(a, v(u(l0))+169)) = b(aa)
	ab = *I(p.Add(a, v(u(l0))+164))
	l = ab
	goto c
d:
	return 0
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	aF = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aF+c)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 84, 4)))
	o = m.T0[aH].(func(*base.Module, i) i)(m, G)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if f != o {
		goto n
	}
	r = f
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+180+r<<2)), 0, 4)))
	J = i(1) << (uint(r) % 32)
	if J&d != 0 {
		K = d
		goto p
	}
	aJ = *I(p.Add(a, v(u(l0))+116))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	m.T0[aM].(func(*base.Module, i, i))(m, h, aK)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8964, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 72, 4)))
	if aQ == 3 {
		goto q
	}
	K = i(j(J) | j(d))
p:
	aR = *I(p.Add(a, v(u(l0))+116))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+c)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4)))
	L = m.T0[aU].(func(*base.Module, i, i) i)(m, h, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if L != 0 {
		goto r
	}
	a5 = j(*B(p.Add(a, v(u(l0))+160)))
	return a5 ^ 1
n:
	q = 3
	if f == q {
		g = q
		goto b
	}
	if o == 3 {
		g = q
		goto b
	}
	switch f + -2 {
	case 0, 2:
		goto s
	default:
		g = 1
	}
b:
	r = g
	goto o
s:
	if (o+-2)&-3 != 0 {
		goto t
	}
	H = 4
u:
	g = H
	goto b
t:
	H = 1
	goto u
q:
	a2 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a2)
	return 0
r:
	aW = i(*B(p.Add(a, v(u(l0))+168)))
	aX = aW | base.B2i32(L == -1)
	*B(p.Add(a, v(u(l0))+168)) = b(aX)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8964, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 72, 4)))
	if a0 != 3 {
		N = K
		goto k
	}
	a1 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a1)
	goto d
l:
	P = 0
	goto m
}
func Fn11069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, g, l, ab, w, d, c, n, f, ac, e, x, o, y, ad, z i
	var ae, af, A, C, D, E, q, ag, ah, F, ai, aj, ak, al, G, H i
	var am, an, J, K, ao, ap, h, L, aq, r, ar, as, at, au, N, O i
	var av, aw, P, ax, ay, Q, s, R, az, aA, aB, S, T, U, aC, aD i
	var aE, V, aF, W, X, aG, t, aH, aI, aJ, aK, Y, Z, aL, aM, aN i
	var aa i
	_, _ = am, ao
	k = 0
	if l2 == k {
		d = l1
		c = k
		goto c
	}
	g = l1
	l = l2
h:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ab == 0 {
		goto i
	}
	d = g
	c = l
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	f = n - c
	if -2 < f {
		goto j
	}
	ac = *I(p.Add(a, v(u(l0))+152))
	o = ac
d:
	y = *I(p.Add(a, v(u(l0))+144))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	z = -1
	ae = i(*B(p.Add(a, v(u(l0))+148)))
	af = i(j(ad) | j(i(j(z<<(uint(o)%32))^j(z))<<(uint(ae)%32)))
	*B(p.Add(a, u(y))) = b(af)
	A = *I(p.Add(a, v(u(l0))+152))
	C = i(*B(p.Add(a, v(u(l0))+148)))
	D = A + C
	if u(D) < 9 {
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+144))
	q = -1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	ah = q<<(uint(D+-8)%32)&ag | i(u(i(j(q<<(uint(A)%32))^j(q)))>>(uint(8-C)%32))
	*B(p.Add(a, v(u(E))+1)) = b(ah)
k:
	F = *I(p.Add(a, v(u(l0))+156))
	if F == 0 {
		goto l
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, ai, i(255), F)
l:
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+384)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 1434, 1))))
	if al&96 == 0 {
		goto m
	}
	G = 1
	H = 0
	am = Fn10626(m, l0, G, 1406, G, H, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto n
	}
	return 3
o:
	d = l1 + l2
	c = k
	goto c
i:
	w = l + -1
	if w != 0 {
		g = g + 1
		l = w
		goto h
	}
	goto o
e:
	return aa
a:
	aa = 0
	goto e
b:
	if c == 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, aN, d, c)
	goto a
f:
	X = *I(p.Add(a, v(u(l0))+144))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	t = -1
	aH = i(*B(p.Add(a, v(u(l0))+148)))
	aI = aG & i(j(i(j(t<<(uint(W)%32))^j(t))<<(uint(aH)%32))^j(t))
	*B(p.Add(a, u(X))) = b(aI)
	aJ = *I(p.Add(a, v(u(l0))+152))
	aK = i(*B(p.Add(a, v(u(l0))+148)))
	Y = aJ + aK
	if u(Y) < 9 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+144))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1, 1))))
	aM = aL & (i(-1) << (uint(Y+-8) % 32))
	*B(p.Add(a, v(u(Z))+1)) = b(aM)
	goto b
p:
	if h == 0 {
		goto b
	}
	W = h
	goto f
q:
	if n == c {
		W = e
		goto f
	}
	Q = *I(p.Add(a, v(u(l0))+144))
	s = -1
	R = i(*B(p.Add(a, v(u(l0))+148)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aA = i(j(i(j(i(j(s<<(uint(e)%32))^j(s))<<(uint(R)%32))^j(s))&az) | j(x<<(uint(R)%32)))
	*B(p.Add(a, u(Q))) = b(aA)
	aB = *I(p.Add(a, v(u(l0))+152))
	S = i(*B(p.Add(a, v(u(l0))+148)))
	T = aB + S
	if u(T) < 9 {
		goto r
	}
	U = *I(p.Add(a, v(u(l0))+144))
	aC = i(*B(p.Add(a, u(d))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 1, 1))))
	aE = i(u(aC)>>(uint(8-S)%32)) | i(-1)<<(uint(T+-8)%32)&aD
	*B(p.Add(a, v(u(U))+1)) = b(aE)
r:
	V = *I(p.Add(a, v(u(l0))+156))
	if V == 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, aF, d+1, V)
	goto a
s:
	h = *I(p.Add(a, v(u(l0))+152))
	if n == c {
		goto p
	}
	if h == 0 {
		goto g
	}
	L = *I(p.Add(a, v(u(l0))+144))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	r = -1
	ar = i(*B(p.Add(a, v(u(l0))+148)))
	as = aq & i(j(i(j(r<<(uint(h)%32))^j(r))<<(uint(ar)%32))^j(r))
	*B(p.Add(a, u(L))) = b(as)
	at = *I(p.Add(a, v(u(l0))+152))
	au = i(*B(p.Add(a, v(u(l0))+148)))
	N = at + au
	if u(N) < 9 {
		goto g
	}
	O = *I(p.Add(a, v(u(l0))+144))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1, 1))))
	aw = av & (i(-1) << (uint(N+-8) % 32))
	*B(p.Add(a, v(u(O))+1)) = b(aw)
g:
	P = 0
	if f == P {
		goto t
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, ax, i(0), f)
t:
	if c == 0 {
		aa = P
		goto e
	}
	ay = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, ay+f, d, c)
	return 0
j:
	if f != -1 {
		goto s
	}
	e = *I(p.Add(a, v(u(l0))+152))
	if e == 0 {
		o = e
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if i(u(x)>>(uint(e)%32)) == 0 {
		goto q
	}
	o = e
	goto d
m:
	J = 1
	K = 0
	ao = Fn10626(m, l0, J, 1264, J, K, K)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		return 3
	}
n:
	return 0
}
func Fn12204(m *base.Module, l0 int32) int64 {
	a := m.M
	var F, al, c, G, am, H, an, ao, ap, aq, ar, as, at, J, K, au i
	var av, g, aw, ax, ay, L, az, aA, aB, aC, aD, aE, N, aF, aG, aH i
	var aI, aJ, s, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, t, O, P i
	var aU, k, l, Q, w, R, x, aV, aW, aX, aY, S, T, U, aZ, V i
	var n, a0, W, a1, a2, y, a3, a4, X, z, a5, e, f, o, a6, a7 i
	var Y, a8, q, Z, r, A, d, C, a9, aa, ab, ac, ba, bb, bc, bd i
	var D, E, be, bf, ad, bg, ae, af, bh i
	var bi, bj, ag, ah, ai, aj, ak, h j
	_ = a9
	F = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if am == F {
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 132, 4)))
	bi = m.T0[ao].(func(*base.Module, i) j)(m, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+116))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 106, 1))))
	if as != 1 {
		goto f
	}
	at = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(at)
b:
	h = 0
c:
	m.G0 = c + 16
	return h
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 144, 4)))
	g = m.T0[av].(func(*base.Module, i, i) i)(m, K, l0+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	ax = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ax)
	goto b
a:
	return 0
f:
	J = *I(p.Add(a, v(u(l0))+200))
	h = (0 - j(v(bi)>>(uint(base.I64_extend_i32_u(J+-1))%64))&1) & base.I64_extend_i32_u(J)
	goto c
g:
	ay = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 116, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 1 {
		goto d
	}
	aD = *I(p.Add(a, v(u(l0))+116))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 156, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 172, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, N)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 248 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4)))
	aL = *I(p.Add(a, u(s)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 132, 4)))
	bj = m.T0[aM].(func(*base.Module, i) j)(m, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l0))+116))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 106, 1))))
	if aQ != 1 {
		goto h
	}
	aR = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aR)
	goto b
d:
	a0 = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 144, 4)))
	y = m.T0[a2].(func(*base.Module, i, i) i)(m, W, l0+180)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	a4 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a4)
	goto b
h:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 160, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if P != 0 {
		goto j
	}
k:
	n = 0
l:
	if n == 0 {
		goto b
	}
	h = (0 - j(v(bj)>>(uint(base.I64_extend_i32_u(n+-1))%64))&1) & base.I64_extend_i32_u(n)
	goto c
j:
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = P
	l = 1
m:
	if t == 0 {
		U = k
		goto n
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 44, 4)))
	w = k
	R = t
	x = aT
o:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+aV)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+aX)), 0, 1))))
	if aW != aY {
		goto p
	}
	S = 1
	T = R + -1
	if T != 0 {
		w = w + S
		R = T
		x = x + S
		goto o
	}
	U = k + t
n:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aZ == 0 {
		n = l
		goto l
	}
p:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(O+l<<2)), 0, 4)))
	if V != 0 {
		k = V
		l = l + 1
		goto m
	}
	goto k
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if u(X) < u(z) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	a5 = *I(p.Add(a, u(g)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	f = *I(p.Add(a, u(y)))
	o = f + X
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 32, 4)))
	Y = m.T0[a7].(func(*base.Module, i, i, i, i) i)(m, e, c+12, f, o)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 1 <= Y {
		goto q
	}
	ae = f
	ag = 1
	af = f
r:
	ah = 0
	bh = *I(p.Add(a, v(u(c))+12))
	if bh == 44 {
		goto s
	}
	ai = ah
t:
	if ae == af {
		goto u
	}
	aj = 0
v:
	if z != 0 {
		goto w
	}
	ak = aj
x:
	h = ak
	goto c
y:
	h = base.I64_extend_i32_s(aa)
	goto c
q:
	q = f
	Z = Y
	r = f
	A = 0
z:
	d = q + Z
	C = *I(p.Add(a, v(u(c))+12))
	a9 = base.B2i32(C == 44)
	if C == 44 {
		goto A
	}
	if d != o {
		D = r
		E = A
		goto B
	}
A:
	aa = A + 1
	if d == o {
		goto C
	}
	ab = q
D:
	if C == 44 {
		goto E
	}
	ac = ab
F:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i, i, i, i, i) i)(m, e, r, ac-r, a5, z, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto y
	}
	D = d
	E = aa
B:
	be = *I(p.Add(a, v(u(e))+108))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 32, 4)))
	ad = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, e, c+12, d, o)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 < ad {
		q = d
		Z = ad
		r = D
		A = E
		goto z
	}
	ae = d
	ag = base.I64_extend_i32_s(E + 1)
	af = D
	goto r
C:
	ab = d
	goto D
E:
	ac = q
	goto F
s:
	ai = ag
	goto t
u:
	aj = ai
	goto v
w:
	ak = ah
	goto x
}
func Fn12265(m *base.Module, l0 int32) int64 {
	var w u
	a := m.M
	var at, b, au, c, av, P, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, x, y, o, Q, z, aI, R, aJ, S, T, aK, q, aL, h i
	var aM, aN, aO, e, V, W, X, Y, Z, aa, aP, ab, aQ, aR, aS, aT i
	var aU, aV, aW, ac, ad, A, aX, r, ae, aY, af, f, aZ, a0, a1, a2 i
	var C, a3, a4, a5, a6, ag, a7, a8, l, D, a9, E, F, ba, ah, bb i
	var ai, aj, ak, al i
	var G d
	var H, bc, bd, be, K, s, am, bf, bg, an, ao, bh, g, bi, bj, bk j
	var bl, bm, bn, n, ap, aq, ar, bo, bp, L, bq, br, as, t, bs, bt j
	var N, O j
	_, _, _, _, _, _ = aM, aN, aR, aZ, a3, bb
	at = m.G0
	b = at - 128
	m.G0 = b
	au = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 128, 4)))
	G = m.T0[ax].(func(*base.Module, i) d)(m, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if base.F64_lt(G, d(0)) != 0 {
		goto k
	}
	az = *I(p.Add(a, v(u(l0))+116))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 106, 1))))
	if aB&1 == 0 {
		goto e
	}
k:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 1042, 1))))
	if aD != 0 {
		goto f
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1434, 1))))
	if aE&96 == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+16)) = 1200743
	Fn52178(m, 1210, 0, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	O = 0
g:
	m.G0 = b + 128
	return O
e:
	if base.F64_lt(G, d(1e-05)) != 0 {
		O = 0
		goto g
	}
	q = b + 80
	H = base.I64_trunc_sat_f64_u(base.F64_mul(G, d(1e+09)))
	aL = m.G0
	h = aL - 16
	m.G0 = h
	if H != -2 {
		goto l
	}
	aM = 0
	bc = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = bc
	bd = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bd
m:
	m.G0 = h + 16
	*I(p.Add(a, v(u(b))+68)) = 0
	aO = m.G0
	e = aO - 48
	V = e + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = g
	W = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = g
	X = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = g
	Y = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = g
	Z = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
	bi = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = bi
	bj = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bj
	bk = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = bk
	bl = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = bl
	bm = *J(p.Add(a, u(Y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = bm
	bn = *J(p.Add(a, u(Z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bn
	aa = 17820916
	aP = i(*B(p.Add(a, base.MemoryEA(m, 17820916, 0, 1))))
	if aP&15 != 0 {
		goto n
	}
	ab = 0
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aa, i(4), 4))), base.Ui32(ab), base.Ui32(i(10))))
	if aQ == ab {
		goto o
	}
n:
	aR = Fn9547(m, aa, 0)
	a = m.M
o:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	m.T0[aT].(func(*base.Module, i, i, i, i, i, i, i, i))(m, c, b+20, 17820916, 14770088, 0, 77422, 517868, 5928)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
p:
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(6288), 4)))))
	if aV == 0 {
		goto q
	}
	C = 0
h:
	a3 = Fn9550(m, 17820916)
	a = m.M
	a4 = *I(p.Add(a, u(c)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	m.T0[a5].(func(*base.Module, i, i, i, i, i))(m, c, 0, 77422, 517868, 5939)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ag = b + 20
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if a7 == 0 {
		goto c
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	if a8 == 0 {
		goto c
	}
	l = b + 32
r:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(D), base.Ui32(D|-2147483648)))
	if D != a9 {
		goto r
	}
	E = b + 28
s:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(F), base.Ui32(F+1)))
	if F != ba {
		goto s
	}
	ah = 2147483647
	bb = Fn9368(m, E, ah)
	a = m.M
	ai = *I(p.Add(a, u(l)))
	if ai&ah == 0 {
		goto c
	}
	aj = ai
t:
	ak = 0
	Fn9503(m, l, ak, aj, ak)
	a = m.M
	al = *I(p.Add(a, u(l)))
	if al&2147483647 != 0 {
		aj = al
		goto t
	}
c:
	O = base.I64_extend_i32_u(base.B2i32(C == 0))
	goto g
a:
	return 0
f:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1756, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	x = 1210
	y = 0
	o = -40
u:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[1]))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[2]))), 0, 4)))
	if x < z {
		goto i
	}
	if Q+z <= x {
		goto i
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	R = 2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+(x-z)<<(uint(R)%32)+y<<(uint(R)%32))), 0, 4)))
	T = aJ
v:
	*I(p.Add(a, u(b))) = 1200743
	Fn25222(m, c, 1, 1210, T, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto e
w:
	T = 433701
	goto v
i:
	S = o + 4
	if S != 0 {
		y = Q + y
		o = S
		goto u
	}
	goto w
l:
	aN = Fn9092(m, 0, h)
	a = m.M
	be = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	K = 10000000
	s = 100
	am = base.I64_div_u_s(H, s)
	bf = j(*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))))
	bg = base.I64_div_u_s(bf, s)
	an = be*K + am + bg
	ao = base.I64_div_u_s(an, K)
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = ao
	bh = (an-ao*K)*s + (H - am*s)
	*U(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = u(bh)
	goto m
x:
	C = f
	goto h
q:
	aW = *I(p.Add(a, v(u(b))+72))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	n = *J(p.Add(a, v(u(b))+80))
y:
	ad = 0
	A = b + 112
	aX = m.G0
	r = aX - 16
	m.G0 = r
	ae = Fn9115(m, ad, 1, r+8)
	a = m.M
	if ae == ad {
		goto z
	}
	aY = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aY+28)), 0, 4))) = ae
A:
	m.G0 = r + 16
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	L = 10000000
	bq = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))))
	br = base.I64_div_u_s(bq, j(100))
	as = bp*L + br + 50000000
	t = base.I64_div_u_s(as, L)
	*J(p.Add(a, v(u(b))+96)) = t
	af = base.I32_wrap_i64(as-t*L) * 100
	*I(p.Add(a, v(u(b))+104)) = af
	if n < t {
		goto B
	}
	if t != n {
		goto j
	}
	if af <= ac {
		goto j
	}
B:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = bs
	bt = *J(p.Add(a, u(q)))
	*J(p.Add(a, v(u(b))+96)) = bt
j:
	f = Fn9520(m, b+20, 17820916, b+96)
	a = m.M
	aZ = base.B2i32(f == 218)
	if f == 218 {
		goto C
	}
	if f != 73 {
		goto d
	}
C:
	N = *J(p.Add(a, v(u(b))+96))
	if n < N {
		goto b
	}
	if N != n {
		goto D
	}
	a0 = *I(p.Add(a, v(u(b))+104))
	if a0 != ac {
		goto b
	}
d:
	if f == 218 {
		C = f
		goto h
	}
	if f != 73 {
		goto p
	}
	goto x
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = 0
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	aq = 1000000000
	ar = base.I64_div_u_s(ap, aq)
	*J(p.Add(a, u(A))) = ar
	bo = ap - ar*aq
	*U(p.Add(a, v(u(A))+8)) = u(bo)
	goto A
b:
	a1 = Fn24175(m, aW, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto y
	}
	goto d
D:
	if n <= N {
		goto d
	}
	goto b
	goto b
}
func Fn12324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, K, f, L, o, e, N, O, q, r, s, P, t, Q, R i
	var S, T, U, V, w, W, x, X, Y, Z, aa, ab, ac, ad, ae, h i
	var af, k, ag, ah, ai, aj, y, ak, al, am, an, z, ao, ap, aq, ar i
	var A, as, at, C, au, l, av, aw, ax, n, E, ay, az, aA, g, aB i
	var aC i
	var F, G, aD, aE, aF, aG j
	var aH d
	_, _, _, _ = R, Z, aw, aB
	H = m.G0
	c = H - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	K = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	L = 4
	*B(p.Add(a, v(u(c))+24)) = b(L)
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+20)) = l0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if e != 0 {
		goto g
	}
	*B(p.Add(a, v(u(c))+25)) = b(base.B2i32(o == 2))
d:
	ae = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ae)
	*I(p.Add(a, v(u(c))+12)) = 9912996
	*I(p.Add(a, v(u(c))+8)) = 6322
	*I(p.Add(a, v(u(c))+28)) = l0 + 184
	h = Fn9012(m, 12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = f
	*I(p.Add(a, u(h))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = c + 28
	*I(p.Add(a, u(c))) = h
	k = 0
	ag = Fn22968(m, l0+220, f, c, k, k, k, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	an = *I(p.Add(a, v(u(c))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if z == 0 {
		goto i
	}
	ao = *I(p.Add(a, u(c)))
	m.T0[z].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto j
	}
i:
	if ag != 0 {
		goto k
	}
	ar = *I(p.Add(a, v(u(c))+28))
	E = ar
l:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 6184, 8)))
	*J(p.Add(a, v(u(l0))+208)) = aG
	ay = i(*B(p.Add(a, v(u(l0))+106)))
	*B(p.Add(a, v(u(l0))+204)) = b(ay)
	az = i(*B(p.Add(a, v(u(l0))+216)))
	aA = az | 4
	*B(p.Add(a, v(u(l0))+216)) = b(aA)
	g = E
b:
	aB = Fn12320(m, c+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	m.G0 = c + 32
	return g
f:
	*I(p.Add(a, v(u(c))+28)) = n
	E = n
	goto l
a:
	av = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn12320(m, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
e:
	return 0
g:
	F = *J(p.Add(a, v(u(l0))+208))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 6184, 8)))
	N = base.B2i32(F != G)
	O = base.B2i32(o == 2) & N
	*B(p.Add(a, v(u(c))+25)) = b(O)
	if F != G {
		goto d
	}
	if e&4 == 0 {
		goto m
	}
	q = i(*B(p.Add(a, v(u(l0))+204)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		goto n
	}
	r = l0 + 184
o:
	g = r
	goto b
m:
	if e&1 == 0 {
		goto p
	}
	s = i(*B(p.Add(a, v(u(l0))+204)))
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 1 {
		goto q
	}
	P = e | 4
	*B(p.Add(a, v(u(l0))+216)) = b(P)
c:
	g = 0
	goto b
n:
	r = 0
	goto o
p:
	if e&2 == 0 {
		goto d
	}
	w = i(*B(p.Add(a, v(u(l0))+204)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 1 {
		goto r
	}
	W = e | 4
	*B(p.Add(a, v(u(l0))+216)) = b(W)
	goto c
q:
	t = l0 + 184
	aD = *J(p.Add(a, v(u(l0))+168))
	Q = *I(p.Add(a, v(u(l0))+44))
	R = Fn28753(m, t, aD, 0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(l0))+216)))
	U = T | 4
	*B(p.Add(a, v(u(l0))+216)) = b(U)
	V = i(*B(p.Add(a, v(u(l0))+106)))
	if V&1 == 0 {
		g = t
		goto b
	}
	goto c
r:
	x = l0 + 184
	aH = *D(p.Add(a, v(u(l0))+176))
	X = i(*B(p.Add(a, v(u(l0))+104)))
	Y = *I(p.Add(a, v(u(l0))+44))
	Z = Fn28754(m, x, aH, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = i(*B(p.Add(a, v(u(l0))+216)))
	ac = ab | 4
	*B(p.Add(a, v(u(l0))+216)) = b(ac)
	ad = i(*B(p.Add(a, v(u(l0))+106)))
	if ad&1 == 0 {
		g = x
		goto b
	}
	goto c
h:
	ai = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if y == 0 {
		goto s
	}
	ak = *I(p.Add(a, u(c)))
	m.T0[y].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
t:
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
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A != 0 {
		n = 0
		goto f
	}
	as = *I(p.Add(a, v(u(l0))+44))
	at = i(*B(p.Add(a, v(u(l0))+40)))
	if at != 1 {
		goto u
	}
	C = 0
	*I(p.Add(a, v(u(l0))+36)) = C
	*B(p.Add(a, v(u(l0))+40)) = b(C)
	au = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, au)
	a = m.M
u:
	l = 0
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = as
	n = l0 + 24
	goto f
}
func Fn14573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, A, c, C, e, D, d, al, am, an, ao, E, ap, aq, ar, as i
	var at, F, au, av, aw, ax, G, ay, az, aA, aB, o, j, aC, H, J i
	var K, aD, g, l, q, aE, aF, L, n, N, O, P, r, aG, aH, Q i
	var R, aI, s, S, T, t, U, w, aJ, aK, V, aL, x, aM, W, X i
	var Y, Z, y, aa, ab, ac, h, ad, ae, af, ag, ah, f, aN, ai, z i
	var aj i
	if l2 == 0 {
		return 0
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 4)))
	A = (ak + 1) & -2
	c = l1
	C = l2
	e = 0
k:
	D = c + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 84, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = an
	E = c + 12
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = ap
	aq = *I(p.Add(a, u(d)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 116, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 172, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 247 {
		goto l
	}
	G = *I(p.Add(a, v(u(d))+156))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 172, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 248 {
		goto d
	}
l:
	*I(p.Add(a, u(D))) = 2
d:
	o = c + 17
	j = *I(p.Add(a, u(E)))
	aC = base.B2i32(j == 245)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(aC)
	H = i(*B(p.Add(a, v(u(d))+98)))
	if 19 < u(H) {
		goto e
	}
	if i(1)<<(uint(H)%32)&949376 == 0 {
		goto e
	}
	J = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+J)), 0, 4))) = 2
	s = J
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = s
m:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))) = b(S)
	if S == 0 {
		goto n
	}
	T = e + 1
	if T != 0 {
		goto o
	}
	t = -1
p:
	if j == 245 {
		h = t
		goto b
	}
	f = t
c:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	ai = f + aN
	if u(ai) < u(f) {
		goto q
	}
	z = ai
r:
	aj = C + -1
	if aj != 0 {
		c = c + 20
		C = aj
		e = z
		goto k
	}
	return z
a:
	return 0
b:
	ad = 4
	ae = c + ad
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = af + ad
	if u(ag) < u(af) {
		goto s
	}
	ah = ag
t:
	*I(p.Add(a, u(ae))) = ah
	f = h
	goto c
g:
	if u(A) < u(y) {
		goto u
	}
	aa = y
v:
	*I(p.Add(a, u(g))) = aa
	if Z&1 == 0 {
		f = e
		goto c
	}
	ab = e + 1
	if ab != 0 {
		goto w
	}
	ac = -1
x:
	f = ac
	goto c
h:
	X = e + 1
	if X != 0 {
		goto y
	}
	Y = -1
z:
	h = Y
	goto b
i:
	if W&1 == 0 {
		h = e
		goto b
	}
	goto h
j:
	aJ = *I(p.Add(a, v(u(q))+112))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	V = m.T0[aK].(func(*base.Module, i, i) i)(m, q, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = V
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))) = b(x)
	aM = i(*B(p.Add(a, u(o))))
	if aM == 0 {
		Z = x
		y = V
		goto g
	}
	W = x
	goto i
n:
	if j != 245 {
		f = e
		goto c
	}
	h = e
	goto b
A:
	U = -1
	*I(p.Add(a, u(g))) = U
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))) = b(w)
	if j == 245 {
		W = w
		goto i
	}
	Z = w
	y = U
	goto g
e:
	K = 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4)))
	switch aD {
	case 0:
		goto B
	case 1, 2:
		s = K
		goto f
	default:
		goto m
	case 4:
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	N = 9
	O = base.I32_div_u_s(n, N)
	P = -9
	r = 2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u((O*P+n)<<(uint(r)%32)+i(k[3]))), 0, 4)))
	aH = *I(p.Add(a, v(u(d))+80))
	Q = aH - n - base.B2i32(n != 0)
	R = base.I32_div_s(Q, N)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u((R*P+Q)<<(uint(r)%32)+i(k[3]))), 0, 4)))
	s = aG + aI + (R+O)<<(uint(r)%32)
	goto f
B:
	g = c + 4
	l = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l
	q = *I(p.Add(a, v(u(d))+44))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	if aE == 1 {
		goto C
	}
	if 10485760 <= u(l) {
		goto A
	}
	goto j
C:
	aF = 1
	*B(p.Add(a, u(o))) = b(aF)
	if u(l) < 10485760 {
		goto j
	}
	*I(p.Add(a, u(g))) = -1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+18)), 0, 1))) = b(L)
	if L == 0 {
		h = e
		goto b
	}
	goto h
o:
	t = T
	goto p
y:
	Y = X
	goto z
u:
	aa = A
	goto v
w:
	ac = ab
	goto x
s:
	ah = -1
	goto t
q:
	z = -1
	goto r
}
func Fn15298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, f, E, r, F, G, H, J, K, d, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, s, ab, ac, ad, ae, af i
	var c, ag, l, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, e, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, t, aU, aV, aW, n i
	var o, h, w, q, aX, x, aY, y, z, aZ, a0, A, a1, g i
	var a2, a3, a4 j
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	E = Fn9471(m, D, f+100)
	a = m.M
	if E != 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, r, F, f+564)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto e
	}
h:
	d = Fn9646(m, b+40, 9359917)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 825, 1))))
	if N&128 != 0 {
		goto i
	}
	Fn15659(m, b+78, f, 828309, 15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 78, 1))))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto k
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
k:
	s = 1
	if X&s != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+32)) = 828300
	Fn52178(m, 1227, 0, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = s
b:
	m.G0 = b + 80
	return g
e:
	aC = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, u(l1)))
	aE = Fn15791(m, l0, aC, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		g = 0
		goto b
	}
	e = Fn9646(m, b+40, 9359917)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 825, 1))))
	if aH&128 != 0 {
		goto l
	}
	Fn15659(m, b+78, f, 828429, 25)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto m
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 78, 1))))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aR {
		goto n
	}
	aS = *I(p.Add(a, u(e)))
	aT = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
n:
	t = 1
	if aQ&t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 828420
	Fn52178(m, 1227, 0, b+16)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		g = t
		goto b
	}
a:
	return 0
c:
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn15509(m, b+40, ac, ad, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 1
	ah = Fn15662(m, f, c, 17821784, l, l, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < at {
		goto p
	}
	au = *I(p.Add(a, v(u(c))+24))
	av = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, au, av&2147483647)
	a = m.M
p:
	aw = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aw {
		goto q
	}
	ax = *I(p.Add(a, v(u(c))+12))
	ay = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
q:
	az = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < az {
		goto r
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
r:
	if ah != 0 {
		g = 1
		goto b
	}
	goto e
i:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < U {
		goto c
	}
	V = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
	goto c
j:
	P = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto s
	}
	R = *I(p.Add(a, u(d)))
	T = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
o:
	aj = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ak {
		goto t
	}
	al = *I(p.Add(a, v(u(c))+24))
	am = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, al, am&2147483647)
	a = m.M
t:
	an = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < an {
		goto u
	}
	ao = *I(p.Add(a, v(u(c))+12))
	ap = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
u:
	aq = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aq {
		goto v
	}
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ar, as&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
d:
	aV = *I(p.Add(a, v(u(l0))+1756))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 52, 4)))
	n = 1449
	o = 0
	h = -40
w:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 4)))
	if n < q {
		goto f
	}
	if w+q <= n {
		goto f
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	x = 2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+(n-q)<<(uint(x)%32)+o<<(uint(x)%32))), 0, 4)))
	z = aY
x:
	aZ = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = a0
	*I(p.Add(a, u(b))) = aZ
	A = 0
	Fn25222(m, l0, A, 1449, z, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = A
	goto b
l:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aN {
		goto d
	}
	aO = *I(p.Add(a, u(e)))
	aP = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
	goto d
m:
	aJ = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aK {
		goto y
	}
	aL = *I(p.Add(a, u(e)))
	aM = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
g:
	z = 433701
	goto x
f:
	y = h + 4
	if y != 0 {
		o = w + o
		h = y
		goto w
	}
	goto g
	goto g
}
func Fn15812(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, c, P, Q, C, R, S, T, U, D, V, W, X, Y, Z, aa i
	var ab, l, E, ac, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, n, aq, ar, as, e, at, au, av, aw, ax, ay, d, az, aA i
	var o, F, aB, q, G, aC, r, H, g, K, s, L, t, aD, w, x i
	var aE, y, z, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN, A, aO, aP i
	var aQ, h i
	var aR, aS, aT, aU j
	_, _, _, _, _, _ = Z, an, at, aF, aI, aK
	O = m.G0
	c = O - 32
	m.G0 = c
	Fn15813(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*B(p.Add(a, base.MemoryEA32(m, 0, 17821868, 17821869))) = b(Q)
	C = Fn9012(m, 28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn15943(m, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA32(m, 0, 17822460, 17822464))) = S
	D = Fn9012(m, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn15814(m, D, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto f
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA32(m, 0, 17822464, 17822468))) = W
	aa = *I(p.Add(a, k[4]))
	ab = i(*B(p.Add(a, base.MemoryEA32(m, u(aa), 24, 25))))
	l = ab ^ 1
	if l0 != 0 {
		h = l
		goto b
	}
	if l&1 != 0 {
		h = l
		goto b
	}
	E = Fn9012(m, 9272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = Fn24075(m, E, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA32(m, u(f), 3380, 3384))) = c + 28
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = f
	af = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(af+384), 0, 4))) = f
	ag = 1
	*B(p.Add(a, base.MemoryEA32(m, u(f), 4404, 4405))) = b(ag)
	ah = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(ah+380), 0, 4))) = f + 12
	ai = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(f), 6204, 6208))) = ai
	aj = *I(p.Add(a, v(u(c))+28))
	ak = Fn15815(m, aj, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(c))+28))
	an = Fn15816(m, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(c))+28))
	n = 0
	aq = Fn15817(m, ap, n, n, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(c))+28))
	e = 0
	at = Fn29149(m, as, 1, 889151, e, e, e, e, e, e, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = base.AtomicLoad32_8u(m, i(0), i(17692616))
	if av != 0 {
		goto c
	}
	aw = *I(p.Add(a, v(u(c))+28))
	ax = Fn9755(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	d = Fn9626(m, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	o = 0
	F = Fn64572(m, aA, 65536, o, o)
	a = m.M
	if F == o {
		goto h
	}
	*J(p.Add(a, base.MemoryEA32(m, u(F), 0, 8))) = 2
h:
	aB = *I(p.Add(a, u(d)))
	q = 0
	G = Fn64572(m, aB, 2, q, q)
	a = m.M
	if G == q {
		goto i
	}
	*J(p.Add(a, base.MemoryEA32(m, u(G), 0, 8))) = 13368
i:
	aC = *I(p.Add(a, u(d)))
	r = 0
	H = Fn64572(m, aC, 128, r, r)
	a = m.M
	if H == r {
		goto j
	}
	*J(p.Add(a, base.MemoryEA32(m, u(H), 0, 8))) = 1816
j:
	g = 39
k:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 1))))
	if K == 47 {
		goto d
	}
	if K == 92 {
		goto d
	}
	s = -1
	L = g + s
	if L != s {
		g = L
		goto k
	}
	t = s
l:
	aD = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, aD, 64, w, w)
	a = m.M
	if x == w {
		goto m
	}
	*I(p.Add(a, base.MemoryEA32(m, u(x), 4, 8))) = 38 - t
	*I(p.Add(a, u(x))) = t + 515556
m:
	aE = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, aE, 256, y, y)
	a = m.M
	if z == y {
		goto n
	}
	*I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8))) = 8
	*I(p.Add(a, u(z))) = 85802
n:
	aF = Fn9627(m, d, 13368, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto o
	}
	aK = Fn9629(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	N = ak | aq
	aM = *I(p.Add(a, v(u(c))+28))
	Fn24123(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+28))
	if A == 0 {
		h = N
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA32(m, u(aO), 4, 8)))
	m.T0[aP].(func(*base.Module, i))(m, A)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = N
b:
	m.G0 = c + 32
	return h & 1
a:
	return 0
e:
	U = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, C, 28)
	a = m.M
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
f:
	Y = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, D, 48)
	a = m.M
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
g:
	ae = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, E, 9272)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
d:
	t = g
	goto l
o:
	aH = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn9629(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn17405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, c, g, H, K, t, L, N, f, h, O, P, k, w, Q, R i
	var S, T, x, U, V, W, X, Y, y, Z, aa, z, ab, ac, ad, l i
	var n, ae, o, af, ag, ah, q, ai, aj, e, ak, A, al, am, C, an i
	var ao, ap, r, aq, ar, as, D, at, E, au, av, aw, ax, s, ay, az i
	var aA, d i
	var F, aB, aC j
	_, _ = ai, au
	G = m.G0
	c = G - 96
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(g)
	*B(p.Add(a, v(u(c))+68)) = b(g)
	*I(p.Add(a, v(u(c))+64)) = 0
	H = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	t = 1
	L = Fn28892(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		l = g
		n = t
		goto d
	}
	if L != 0 {
		goto g
	}
	f = 0
	if l3 == f {
		d = f
		goto a
	}
	h = Fn52206(m, 8, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 9755556
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = D
	at = 1
	*B(p.Add(a, v(u(c))+56)) = b(at)
	*B(p.Add(a, v(u(c))+36)) = b(D)
	*I(p.Add(a, v(u(c))+32)) = h
j:
	au = Fn28887(m, l3, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = i(*B(p.Add(a, v(u(c))+56)))
	if aw != 1 {
		d = f
		goto a
	}
	ax = i(*B(p.Add(a, v(u(c))+36)))
	if ax&1 != 0 {
		d = f
		goto a
	}
	s = *I(p.Add(a, v(u(c))+32))
	if s == 0 {
		d = f
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	d = f
a:
	m.G0 = c + 96
	return d
c:
	ak = i(*B(p.Add(a, v(u(c))+28)))
	if ak != 1 {
		goto k
	}
	A = 0
	*I(p.Add(a, v(u(c))+24)) = A
	*B(p.Add(a, v(u(c))+28)) = b(A)
	al = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, al)
	a = m.M
k:
	am = i(*B(p.Add(a, v(u(c))+48)))
	if am != 1 {
		goto l
	}
	C = 0
	*I(p.Add(a, v(u(c))+44)) = C
	*B(p.Add(a, v(u(c))+48)) = b(C)
	an = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, an)
	a = m.M
l:
	ao = i(*B(p.Add(a, v(u(c))+88)))
	if ao != 1 {
		d = e
		goto a
	}
	ap = i(*B(p.Add(a, v(u(c))+68)))
	if ap&1 != 0 {
		d = e
		goto a
	}
	r = *I(p.Add(a, v(u(c))+64))
	if r == 0 {
		d = e
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	m.T0[ar].(func(*base.Module, i))(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = e
	goto a
m:
	if V != 0 {
		e = x
		goto c
	}
	q = 0
	if l3 == q {
		e = q
		goto c
	}
	ai = Fn28887(m, l3, c+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = q
	goto c
d:
	ae = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if n&1 == 0 {
		goto e
	}
	if l&1 != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if o == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	m.T0[ag].(func(*base.Module, i))(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
b:
	return 0
g:
	k = 0
	*B(p.Add(a, v(u(c))+48)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = k
	w = 15060140
	*I(p.Add(a, v(u(c))+40)) = w
	F = 0
	*J(p.Add(a, v(u(c))+32)) = F
	*B(p.Add(a, v(u(c))+28)) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = w
	*J(p.Add(a, v(u(c))+12)) = F
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 156, 4)))
	S = Fn17406(m, K, R, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		e = 1
		goto c
	}
	x = 1
	U = *I(p.Add(a, v(u(l0))+224))
	V = Fn17332(m, U, 1016781, c+32, c+12, c+64, 0, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	goto m
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		l = g
		n = t
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if Y != 1 {
		goto n
	}
	y = 0
	*I(p.Add(a, v(u(c))+24)) = y
	*B(p.Add(a, v(u(c))+28)) = b(y)
	Z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Z)
	a = m.M
n:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if aa != 1 {
		goto o
	}
	z = 0
	*I(p.Add(a, v(u(c))+44)) = z
	*B(p.Add(a, v(u(c))+48)) = b(z)
	ab = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, ab)
	a = m.M
o:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	ad = i(*B(p.Add(a, v(u(c))+68)))
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	l = ad
	n = ac
	goto d
i:
	E = 1
	*B(p.Add(a, v(u(c))+56)) = b(E)
	*I(p.Add(a, v(u(c))+32)) = 0
	*B(p.Add(a, v(u(c))+36)) = b(E)
	goto j
}
func Fn18807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, h, C, n, l, g, E, o, e, F, G i
	var c, H, K, L, N, O, P, Q, R, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, q, f, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, r, ax, s i
	var t, w, ay, az, aA j
	var aB, aC d
	x = m.G0
	b = x - 64
	m.G0 = b
	y = Fn18717(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		s = 1
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 10836944
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = t
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	h = b + 20
	C = *I(p.Add(a, v(u(l0))+76))
	n = b + 44
	l = B << 4
	g = C
h:
	if l == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+12)) = 10836944
	w = 0
	*J(p.Add(a, v(u(b))+16)) = w
	*J(p.Add(a, v(u(b))+24)) = w
	E = *I(p.Add(a, k[6]))
	*I(p.Add(a, v(u(b))+32)) = E
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	o = 16
	e = Fn52206(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	if e == 0 {
		goto k
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aB
	*I(p.Add(a, u(e))) = 10035608
	*I(p.Add(a, v(u(e))+4)) = 0
k:
	ab = Fn28843(m, b+12, 0, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto d
	}
	ad = *I(p.Add(a, v(u(b))+20))
	ae = *I(p.Add(a, v(u(b))+24))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	q = 16
	f = Fn52206(m, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aC
	*I(p.Add(a, u(f))) = 10035608
	*I(p.Add(a, v(u(f))+4)) = 0
m:
	ah = Fn28843(m, b+12, (ae-ad)>>2, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(b))+44))
	ak = *I(p.Add(a, v(u(b))+48))
	al = *I(p.Add(a, v(u(b))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = Fn28843(m, b+36, (ak-aj)>>2, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if ap == 0 {
		l = l + -16
		g = g + 16
		goto h
	}
e:
	r = 1
n:
	*I(p.Add(a, v(u(b))+12)) = n
	Fn12948(m, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = r
g:
	m.G0 = b + 64
	return s
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	at = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = n
	Fn12948(m, b+60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
i:
	c = Fn9646(m, b+12, 113420)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(b))+36))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	P = Fn28845(m, l1, c, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto o
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
o:
	if P != 0 {
		goto e
	}
	Z = Fn18722(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	r = Z
	goto n
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < T {
		goto p
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto b
c:
	ar = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = h
	Fn12948(m, b+60)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, g, T, U, w, V, W, X, Y, Z, aa, ab, ac, x, ad, ae i
	var h, af, l, ag, ah, ai, c, y, z, aj, ak, al, am, an, A, n i
	var C, ao, ap, aq, ar, D, as, d, at, j, au, o, av, aw, ax, e i
	var ay, az, aA, E, F, G, aB, aC, aD, aE, aF, f, H, J, aG, K i
	var q, r, L, N, aH, aI, aJ, aK, s, O, P, Q, aL, aM, R, aN i
	var aO, aP, S, aQ, aR, k i
	t = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 205, 1))))
	if T != 1 {
		f = g
		goto b
	}
	if g != 0 {
		f = g
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+172))
	if U != 7 {
		f = g
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+164))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 116, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 15 {
		goto f
	}
	Z = *I(p.Add(a, v(u(l0))+164))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 106, 1))))
	if aa != 0 {
		goto c
	}
f:
	ab = *I(p.Add(a, v(u(l0))+120))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 300, 4)))
	if x == 0 {
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if ad != 0 {
		goto h
	}
g:
	ae = 0
	*B(p.Add(a, v(u(l0))+205)) = b(ae)
c:
	aF = *I(p.Add(a, v(u(l0))+200))
	f = aF
b:
	if f == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if J != 0 {
		goto j
	}
	Q = 1
k:
	if Q == 0 {
		goto l
	}
	aL = i(*B(p.Add(a, v(u(l0))+204)))
	if aL&1 != 0 {
		k = 0
		goto d
	}
l:
	aM = 1
	*B(p.Add(a, v(u(l0))+204)) = b(aM)
i:
	R = *I(p.Add(a, v(u(l0))+120))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 26, 1))))
	if aN != 1 {
		goto e
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 56, 1))))
	aP = *I(p.Add(a, v(u(l0))+128))
	if aO|aP == 0 {
		goto e
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 1))) = b(S)
	*B(p.Add(a, v(u(l0))+106)) = b(S)
e:
	aQ = Fn19086(m, l0, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = aQ
d:
	return k
a:
	return 0
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = *I(p.Add(a, v(u(h))+4))
	if u(af-l) < 16 {
		goto m
	}
	*I(p.Add(a, v(u(h))+4)) = l + 16
	c = l
n:
	if c != 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+200)) = 0
	return 1
m:
	ag = Fn52150(m, h, 16)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = ag
		goto n
	}
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	*I(p.Add(a, v(u(l0))+200)) = c
	*I(p.Add(a, v(u(c))+4)) = c
	z = *I(p.Add(a, v(u(l0))+164))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 532, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	an = m.G1
	A = 1
	n = y
p:
	C = *I(p.Add(a, v(u(l0))+164))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 536, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, C, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = Fn13873(m, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D == 0 {
		k = A
		goto d
	}
	d = *I(p.Add(a, v(u(l0))+200))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(an+380)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	o = *I(p.Add(a, v(u(j))+4))
	if u(au-o) < 8 {
		goto q
	}
	*I(p.Add(a, v(u(j))+4)) = o + 8
	e = o
r:
	if e == 0 {
		k = A
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = D
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(e))) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if az != d {
		goto s
	}
	*I(p.Add(a, v(u(d))+4)) = e
s:
	*I(p.Add(a, u(d))) = e
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	E = 1
	*I(p.Add(a, v(u(d))+8)) = aA + E
	F = n + E
	G = *I(p.Add(a, v(u(l0))+164))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 532, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, G)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if u(F) < u(aD) {
		n = F
		goto p
	}
	goto c
q:
	av = Fn52150(m, j, 8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		e = av
		goto r
	}
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	K = -1
	q = aG + K
	r = J
	L = H
	N = K
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, r)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto u
	}
	s = N
v:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if P != 0 {
		q = q + -1
		r = P
		L = O
		N = s
		goto t
	}
	Q = i(u(s) >> 31)
	goto k
u:
	s = q
	goto v
}
func Fn20460(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var n, x, a, e, f, y, z, A, g, o, C, q, D, E, F, h i
	var r, G, H, s, K, L, N, O, t, P, Q, R, T, U, V, W i
	var X, Y, Z, aa, ab, ac, w, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, k, ap, aq, ar, as, at, au, d, av, aw, ax, l i
	var ay, az, aA, aB j
	_, _, _, _ = G, X, aj, at
	n = 0
	x = m.G0
	a = x - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a+32)), 0, 4))) = n
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	e = l0
	f = n
i:
	if u(f) < u(l1) {
		goto j
	}
	y = 0
	z = *I(p.Add(c, base.MemoryEA(m, 0, 17901396, 4)))
	if z == y {
		goto k
	}
	*I(p.Add(c, v(u(a))+20)) = 0
	A = m.G1
	g = *I(p.Add(c, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	*I(p.Add(c, v(u(a))+16)) = g
	if g != 0 {
		q = g
		goto l
	}
	o = Fn27255(m)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(c, v(u(a))+20)) = o
	q = o
l:
	D = 0
	*B(p.Add(c, v(u(a))+12)) = b(D)
	*I(p.Add(c, v(u(a))+8)) = 2
	*I(p.Add(c, v(u(a))+4)) = q
	E = Fn15792(m, a+4, 1)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto m
	}
n:
	k = 1
f:
	ap = i(*B(p.Add(c, v(u(a))+12)))
	if ap != 1 {
		goto o
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 4))) = 9969724
	aq = *I(p.Add(c, v(u(a))+4))
	Fn15035(m, aq+776, a+36)
	c = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto p
	}
o:
	at = Fn20456(m, a+16)
	c = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	d = k
e:
	av = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 35, 1))))
	if -1 < av {
		l = d
		goto g
	}
	aw = *I(p.Add(c, v(u(a))+24))
	ax = *I(p.Add(c, v(u(a))+32))
	Fn9018(m, aw, ax&2147483647)
	c = m.M
	l = d
g:
	m.G0 = a + 48
	return l
q:
	ao = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 1))))
	k = ao ^ 1
	goto f
r:
	an = i(*B(p.Add(c, v(u(a))+8)))
	d = an ^ 1
	goto e
a:
	ae = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	af = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 35, 1))))
	if -1 < af {
		goto s
	}
	ag = *I(p.Add(c, v(u(a))+24))
	ah = *I(p.Add(c, v(u(a))+32))
	Fn9018(m, ag, ah&2147483647)
	c = m.M
s:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	ai = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto t
	}
	m.ExcPending = 1
h:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = Fn15171(m, 17823784, a+24)
	c = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto u
	}
	d = 1
	goto e
c:
	W = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = Fn20456(m, a+16)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
b:
	Q = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	R = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))))
	if R != 1 {
		goto v
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 9969724
	T = *I(p.Add(c, v(u(a))+4))
	Fn15035(m, T+776, a+44)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto c
m:
	K = Fn15171(m, 17823784, a+24)
	c = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto n
	}
	N = Fn15171(m, 17823804, a+24)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 0
		goto f
	}
	t = a + 24
	Fn20455(m, a+36, 17823804, t, t)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto q
j:
	h = i(*S(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(h+-97) < 26 {
		goto x
	}
	r = h
y:
	G = Fn7960(m, a+24, 1, base.I32_extend8_s(r))
	c = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 1
	e = e + s
	f = f + s
	goto i
x:
	r = h & 95
	goto y
w:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ab = Fn15171(m, 17823804, a+24)
	c = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		d = 0
		goto e
	}
	w = a + 24
	Fn20455(m, a+4, 17823804, w, w)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
t:
	m.G0 = a
	aj = Fn9042(m, i(aB))
	c = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	Fn9043(m)
	c = m.M
	al = m.ExcPending
	if al != 0 {
		goto h
	}
	l = 1
	goto g
d:
	return 0
p:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, c, Q, e, R, T, V, W, o, X, g, Y, z, Z, aa i
	var q, A, r, h, d, k, C, ab, D, ac, E, F, n, l, ad, f i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, G, H, s, aq i
	var ar, as, at, au, av, aw, ax, ay, az, K, aA, t, aB, aC, L, aD i
	var aE, w, aF, x, aG, aH, aI, aJ, aK, aL, y i
	var aM, aN, aO, aP, N, aQ, aR, O j
	_, _, _, _, _ = aa, ag, aq, at, aF
	P = m.G0
	b = P - 32
	m.G0 = b
	c = Fn20475(m, b+16, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	e = Fn9012(m, 240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10212420
	T = Fn14984(m, e+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4))) = e
	o = Fn15026(m, T, l1, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if o != 0 {
		x = e
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 177
	*I(p.Add(a, v(u(b))+8)) = 509611
	g = l0 + 16
	*I(p.Add(a, v(u(b))+4)) = g
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Y&15 != 0 {
		goto j
	}
	z = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Z == z {
		goto k
	}
j:
	aa = Fn9547(m, g, 0)
	a = m.M
k:
	q = l0 + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A != 0 {
		goto l
	}
	n = q
	l = q
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = n
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ad != 0 {
		w = e
		goto m
	}
	f = Fn20477(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = e
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, v(u(f))+16)) = aR
	O = 0
	*J(p.Add(a, u(c))) = O
	K = c + 8
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = aA
	t = 0
	*I(p.Add(a, u(K))) = t
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*J(p.Add(a, u(f))) = O
	*I(p.Add(a, v(u(f))+8)) = aB
	*I(p.Add(a, u(l))) = f
	aC = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if L == t {
		goto o
	}
	*I(p.Add(a, u(l0))) = L
o:
	aD = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, aD, f)
	a = m.M
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aE + 1
	w = t
m:
	aF = Fn9550(m, g)
	a = m.M
	if w == 0 {
		goto p
	}
	x = w
i:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	m.T0[aH].(func(*base.Module, i))(m, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aJ {
		y = o
		goto f
	}
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
	y = o
f:
	m.G0 = b + 32
	return y
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto q
	}
	m.ExcPending = 1
a:
	return 0
b:
	am = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < an {
		goto r
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto e
h:
	W = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 240)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
c:
	ai = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
l:
	h = q
	k = A
	r = h
	d = k
g:
	C = d + 16
	ab = Fn20499(m, c, C)
	a = m.M
	if -1 < base.I32_extend8_s(ab) {
		goto s
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if D != 0 {
		h = d
		k = D
		r = h
		d = k
		goto g
	}
	n = d
	l = d
	goto d
t:
	n = d
	l = E
	goto d
s:
	ac = Fn20499(m, C, c)
	a = m.M
	if -1 < base.I32_extend8_s(ac) {
		n = d
		l = r
		goto d
	}
	E = d + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if F != 0 {
		h = E
		k = F
		r = h
		d = k
		goto g
	}
	goto t
n:
	af = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn12971(m, b+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto c
q:
	H = i(N)
	m.G0 = b
	s = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 10212376
	*I(p.Add(a, u(s))) = 0
	aq = Fn9026(m, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if as != 1 {
		goto u
	}
	at = Fn9042(m, H)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn52178(m, 1041, 1024, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto v
	}
	Fn9043(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 1
	goto f
u:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
v:
	aw = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		{
			m.ExcTag = u(aw)
			m.ExcVals[0] = v(aQ)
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
}
func Fn21477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, S, T, U, V, W, k, X, Y, Z, l, aa, ab, n, o, b i
	var q, r, s, ac, c, d, t, e, w, ad, ae, af, ag, ah, x, ai i
	var y, aj, ak, z, al, am, an, f, A, C, g, ao, ap, aq, ar, as i
	var at, D, au, av, aw, ax, ay, az, aA, aB, aC, E, aD, aE, aF, aG i
	var aH, aI, aJ, F, G, aK, h, H, J, aL, aM, aN, aO, K, aP, aQ i
	var aR, aS, L, N, aT, j, O, P, aU, aV, aW, aX, Q, aY, aZ, a0 i
	var a1, a2, a3, a4 i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, al, ao, aq, av, ax, az, aE, aG, aI, aM, aP, aR, aV, aZ
	_ = a3
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch R + -12 {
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
	default:
	}
i:
	return
e:
	aR = Fn28764(m, l1, 1475785, 10)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if N == 0 {
		goto j
	}
	aT = *I(p.Add(a, v(u(L))+4))
	j = aT
	O = N << 2
	P = 1
k:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if P&1 != 0 {
		goto l
	}
	aV = Fn9813(m, l1, 44)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	Fn21477(m, aU, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = O + -4
	if Q != 0 {
		j = j + 4
		O = Q
		P = 0
		goto k
	}
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if aY == 0 {
		goto m
	}
	aZ = Fn9813(m, l1, 44)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l0))+104))
	Fn21477(m, a1, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
m:
	a3 = Fn9813(m, l1, 41)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return
f:
	aI = Fn28764(m, l1, 1475908, 6)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto n
	}
	aK = *I(p.Add(a, v(u(F))+4))
	h = aK
	H = G << 2
	J = 1
o:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if J&1 != 0 {
		goto p
	}
	aM = Fn9813(m, l1, 44)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
p:
	Fn21477(m, aL, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = H + -4
	if K != 0 {
		h = h + 4
		H = K
		J = 0
		goto o
	}
n:
	aP = Fn9813(m, l1, 41)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return
g:
	az = Fn28764(m, l1, 1475920, 20)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 56, 4)))
	aD = Fn9478(m, E)
	a = m.M
	aE = Fn28764(m, l1, E, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9813(m, l1, 41)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return
h:
	aq = Fn28764(m, l1, 1475710, 19)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 56, 4)))
	au = Fn9478(m, D)
	a = m.M
	av = Fn28764(m, l1, D, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9813(m, l1, 41)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aa = Fn28764(m, l1, 1475903, 11)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = 0
	o = n
	b = 1
	q = n
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if s == 0 {
		C = b
		goto r
	}
	ac = *I(p.Add(a, v(u(r))+4))
	c = ac
	d = b
	t = s << 2
s:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 380, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		z = 0
		goto t
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch ah + -12 {
	case 0:
		x = 116
		goto b
	default:
		y = 64
	case 4, 5:
		goto u
	}
v:
	aj = *I(p.Add(a, u(l)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 444, 4)))
	z = base.B2i32(y == ak)
t:
	if z != q {
		f = d
		goto w
	}
	if d&1 != 0 {
		goto x
	}
	al = Fn9813(m, l1, 44)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
x:
	Fn21477(m, e, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 0
w:
	A = t + -4
	if A != 0 {
		c = c + 4
		d = f
		t = A
		goto s
	}
	C = f
r:
	g = 1
	if o&g == 0 {
		o = g
		b = C
		q = g
		goto q
	}
	ao = Fn9813(m, l1, 41)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 160, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V+W*112)), 56, 4)))
	X = Fn9478(m, k)
	a = m.M
	Y = Fn28764(m, l1, k, X)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return
	}
a:
	return
b:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 4)))
	y = ai
	goto v
u:
	x = 100
	goto b
}
func Fn22122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ae, d, n, w, x, e, f, af, ag, g, y, z, ah, A, h, ai i
	var aj, ak, C, al, am, an, ao, ap, aq, D, ar, as, at, au, E, av i
	var aw, ax, F, G, J, k, K, L, ay, az, N, aA, aB, aC, O, aD i
	var l, aE, aF, aG, P, aH, aI, aJ, Q, R, S, T, aK, aL, aM, aN i
	var aO, aP, aQ, U, aR, aS, V, aT, W, aU, aV, o, q, X, r, aW i
	var s, t, aX, aY, Y, Z, aZ, a0, aa, a1, a2, a3, ab, a4, a5, a6 i
	var a7, a8, a9, ba, ac, ad, bb, bc, c i
	var bd, be, bf, bg j
	ae = m.G0
	d = ae - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	x = *I(p.Add(a, v(u(l2))+4))
	if w == x {
		goto j
	}
	e = n
	f = x
k:
	af = *I(p.Add(a, u(l3)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	g = 2
	y = 6
	z = 67108860
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag<<(uint(g)%32)+i(u(e)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ah+e&A<<(uint(g)%32))), 0, 4)))
	ai = *I(p.Add(a, u(l2)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<(uint(g)%32)+i(u(f)>>(uint(y)%32))&z)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ak+f&A<<(uint(g)%32))), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 556, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 156, 4)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 104, 2))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(D)>>3))), 0, 1))))
	if i(u(ar)>>(uint(D&7)%32))&1 == 0 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 188, 4)))
	bd = m.T0[at].(func(*base.Module, i) j)(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if bd == 0 {
		goto e
	}
	E = 1
	if l7 == 0 {
		c = E
		goto b
	}
	av = *I(p.Add(a, u(h)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 188, 4)))
	be = m.T0[aw].(func(*base.Module, i) j)(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if be&-2305843009213693953 != 0 {
		c = E
		goto b
	}
e:
	F = 1
	G = f + F
	if w != G {
		e = e + F
		f = G
		goto k
	}
f:
	if l5 == 0 {
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 304, 4)))
	if T == 0 {
		goto g
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 56, 4)))
	aL = *I(p.Add(a, v(u(S))+128))
	base.MemoryCopy(m, aK, aL, T)
g:
	aM = *I(p.Add(a, v(u(l2))+8))
	aN = *I(p.Add(a, v(u(l2))+4))
	if aM != aN {
		goto l
	}
	aO = *I(p.Add(a, v(u(l3))+8))
	aP = *I(p.Add(a, v(u(l3))+4))
	if aO != aP {
		goto m
	}
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	U = 0
	aR = Fn23996(m, l1, aQ, l2, l3, l0+88, U, U)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto h
	}
c:
	c = 1
b:
	m.G0 = d + 16
	return c
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if n == J {
		goto f
	}
	k = n
n:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	*I(p.Add(a, v(u(K))+48)) = L + 4
	ay = *I(p.Add(a, v(u(l0))+88))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 104, 2))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(N)>>3))), 0, 1))))
	if i(u(aA)>>(uint(N&7)%32))&1 == 0 {
		goto i
	}
	aB = *I(p.Add(a, u(l3)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	O = 2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aC<<(uint(O)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aD+k&255<<(uint(O)%32))), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 188, 4)))
	bf = m.T0[aF].(func(*base.Module, i) j)(m, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if bf == 0 {
		goto i
	}
	P = 1
	if l7 == 0 {
		c = P
		goto b
	}
	aH = *I(p.Add(a, u(l)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 188, 4)))
	bg = m.T0[aI].(func(*base.Module, i) j)(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if bg&-2305843009213693953 != 0 {
		c = P
		goto b
	}
i:
	Q = k + 1
	if J != Q {
		k = Q
		goto n
	}
	goto f
a:
	return 0
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	q = l0 + 88
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if u(r) <= u(X) {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = X
	t = aW
o:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aX&aY == 0 {
		goto p
	}
	ab = 1
q:
	if ab == 0 {
		goto r
	}
	a4 = *I(p.Add(a, v(u(l0))+204))
	a5 = Fn25104(m, l4, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto c
	}
r:
	a7 = *I(p.Add(a, v(u(l0))+48))
	a8 = m.T0[a7].(func(*base.Module, i, i, i) i)(m, l0, d+12, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto c
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ad = ba + i(u(ac)>>3)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	bc = i(j(bb) | j(i(1)<<(uint(ac&7)%32)))
	*B(p.Add(a, u(ad))) = b(bc)
	c = 0
	goto b
m:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	W = 0
	aU = Fn24001(m, l1, V, aT, l3, l0+88, W, W)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto c
	}
	goto h
d:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a0 = *I(p.Add(a, v(u(o))+8))
	aa = -1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a3 = *I(p.Add(a, v(u(q))+8))
	ab = base.B2i32(aZ&(a0^aa)&a2&(a3^aa) != 0)
	goto q
p:
	Y = 4
	Z = s + Y
	if u(Z) < u(r) {
		s = Z
		t = t + Y
		goto o
	}
	goto d
	goto d
}
func Fn22610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, f, S, l, T, U, V, c, s, W, n, t, X, w, x i
	var Y, Z, aa, y, ab, o, z, q, g, A, B, C, D, E, F, ac i
	var ad, ae, G, K, L, af, ag, N, ah, ai, aj, ak, al, r i
	var am, h, O, an, ao, e, ap, P, aq, k, Q, ar, as, at, au, av j
	var aw j
	R = m.G0
	b = R - 48
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = *I(p.Add(a, v(u(f))+4))
	if u(S-l) < 80 {
		goto e
	}
	*I(p.Add(a, v(u(f))+4)) = l + 80
	c = l
f:
	if c != 0 {
		goto g
	}
	r = 0
b:
	m.G0 = b + 48
	return r
e:
	T = Fn52150(m, f, 80)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = T
		goto f
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 1
	s = c + 32
	base.MemoryFill(m, s, i(0), i(40))
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, v(u(c))+16)) = l2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(W+l1<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = n
	t = *I(p.Add(a, u(l0)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(t+n<<3)), 376, 8)))
	*J(p.Add(a, v(u(c))+8)) = am
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	w = X + n*112
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	O = h & 1
	if O == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 1
c:
	if x != 0 {
		goto i
	}
	an = *J(p.Add(a, v(u(b))+40))
	Q = an
j:
	*J(p.Add(a, v(u(c))+24)) = Q
	*J(p.Add(a, v(u(b))+40)) = 1
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(D+F<<3)), 376, 8)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 80, 4)))
	m.T0[ad].(func(*base.Module, i, i, i, d, d))(m, b+8, E, F, d(1), base.F64_convert_i64_u(ar))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = as
	G = 16
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = au
	av = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = av
	K = 0
	*I(p.Add(a, v(u(b))+20)) = K
	*J(p.Add(a, v(u(b))+12)) = 0
	L = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+8)) = L
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	N = l1 << 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+N)), 0, 4)))
	ai = *I(p.Add(a, v(u(l0))+32))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+N)), 0, 4)))
	ak = Fn22528(m, L, af, ah, aj, l2, G, c+72, b+4, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		r = K
		goto b
	}
	aw = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aw
	r = c
	goto b
h:
	Z = *I(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(h))), 0, 4)))
	y = aa << 6
	if y == 0 {
		goto c
	}
	Fn19048(m, b+40, Z, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
i:
	ao = *J(p.Add(a, v(u(b))+40))
	o = Y + 16
	e = ao
	z = x * 24
k:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	g = q + -1
	if base.I32_wrap_i64(O) != 0 {
		A = q
		P = h
		goto l
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(h)+8+i(u(g)>>3)&536870904)), 0, 8)))
	A = g & 63
	P = ap
l:
	if j(v(P)>>(uint(base.I64_extend_i32_u(A))%64))&1 == 0 {
		k = e
		goto d
	}
	if e&1 == 0 {
		goto m
	}
	k = e | j(1)<<(uint(base.I64_extend_i32_u(q))%64)
d:
	C = z + -24
	if C != 0 {
		o = o + 24
		e = k
		z = C
		goto k
	}
	Q = k
	goto j
m:
	B = base.I32_wrap_i64(e) + i(u(g)>>3)&536870904
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*J(p.Add(a, v(u(B))+8)) = aq | j(1)<<(uint(base.I64_extend_i32_u(g&63))%64)
	k = e
	goto d
}
func Fn23244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var o, d, O, P, g, w j
	var q, e, x, y, z, s, A, C, D, c, f, Q, E, l, R, S i
	var T, n, F, G, U, t, r, K, L, N, V, W, X, Y i
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = o
	*I(p.Add(a, v(u(l0))+20)) = l5
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+12)) = l1
	q = 0
	*I(p.Add(a, v(u(l0))+8)) = q
	*J(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = o
	*B(p.Add(a, v(u(l0))+76)) = b(q)
	*I(p.Add(a, v(u(l0))+72)) = q
	*J(p.Add(a, v(u(l0))+64)) = o
	*B(p.Add(a, v(u(l0))+60)) = b(q)
	*I(p.Add(a, v(u(l0))+56)) = q
	*J(p.Add(a, v(u(l0))+48)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 1))) = b(q)
	base.MemoryFill(m, l0+92, i(0), i(73))
	base.MemoryFill(m, l0+168, i(0), i(84))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 8))) = d
	e = 0
	O = *J(p.Add(a, base.MemoryEA(m, 0, 10275256, 8)))
	*J(p.Add(a, v(u(l0))+324)) = O
	x = l0 + 340
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = d
	y = l0 + 348
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	z = l0 + 356
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8))) = d
	s = 1
	*I(p.Add(a, v(u(l0))+364)) = s
	A = l0 + 376
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4))) = e
	C = l0 + 380
	*I(p.Add(a, v(u(l0))+384)) = C
	D = 14814388
	*I(p.Add(a, v(u(l0))+380)) = D
	c = l0 + 252
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(e)
	*J(p.Add(a, u(c))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = e
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*B(p.Add(a, v(u(c))+30)) = b(s)
	*I(p.Add(a, v(u(c))+60)) = e
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+32)) = d
	*B(p.Add(a, v(u(c))+64)) = b(e)
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+260)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+275)), 0, 4))) = e
	P = *J(p.Add(a, k[7]))
	*J(p.Add(a, v(u(c))+72)) = P
	*J(p.Add(a, u(x))) = d
	*J(p.Add(a, u(y))) = d
	*J(p.Add(a, u(z))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = d
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, u(A))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = e
	*I(p.Add(a, v(u(c))+128)) = D
	*I(p.Add(a, v(u(c))+132)) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(e)
	base.MemoryFill(m, l0+400, i(0), i(36))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = g
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = f
	*B(p.Add(a, v(u(l0))+464)) = b(f)
	*I(p.Add(a, v(u(l0))+460)) = f
	*I(p.Add(a, v(u(l0))+436)) = l6
	*J(p.Add(a, v(u(l0))+440)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4))) = f
	*I(p.Add(a, v(u(l0))+484)) = l4
	*I(p.Add(a, v(u(l0))+480)) = l2
	*I(p.Add(a, v(u(l0))+476)) = f
	*H(p.Add(a, v(u(l0))+472)) = h(f)
	*J(p.Add(a, v(u(l0))+488)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(l0))+504)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+512)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+520)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+525)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+452)) = -2147483648
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+539)), 0, 4))) = f
	*I(p.Add(a, v(u(l0))+536)) = f
	*J(p.Add(a, v(u(l0))+544)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+552)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 1))) = b(f)
	base.MemoryFill(m, l0+572, i(0), i(38))
	Q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 2))) = h(Q)
	*I(p.Add(a, v(u(l0))+616)) = l0 + 612
	*I(p.Add(a, v(u(l0))+612)) = 14814388
	base.MemoryFill(m, l0+628, i(0), i(413))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 8))) = w
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1052)), 0, 1))) = b(E)
	*J(p.Add(a, v(u(l0))+1056)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1063)), 0, 8))) = w
	base.MemoryFill(m, l0+1080, i(0), i(116))
	l = l0 + 648
	R = 4
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(R)
	n = 0
a:
	F = l + n
	if n == 192 {
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(G)
	if G != 0 {
		n = n + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	t = 0
	r = n + 8
d:
	K = l + r
	if t == 192 {
		goto e
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	N = 1
	if L != 0 {
		t = t + N
		r = r + N
		goto d
	}
f:
	W = r + -5
	*H(p.Add(a, u(l))) = h(W)
	X = i(*H(p.Add(a, v(u(l))+2)))
	Y = r - X + -8
	*H(p.Add(a, v(u(l))+4)) = h(Y)
	*I(p.Add(a, v(u(l0))+1048)) = 3014
	*I(p.Add(a, v(u(l0))+1044)) = 340430
	*I(p.Add(a, v(u(l0))+644)) = 0
	*I(p.Add(a, v(u(l0))+632)) = 1
	*I(p.Add(a, v(u(l0))+628)) = l7
	return l0
b:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(U)
	goto c
e:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(V)
	goto f
}
func Fn24827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, r, F, G, H, K, L, s, N, O, P, h, Q, R, e i
	var S, t, k, T, l, n, w, U, x, V, W, X, Y, Z, aa, ab i
	var ac, ad, d, ae, y, af, ag, ah, ai, f, aj, ak, al, am, an, z i
	var ao, ap, aq, ar, as, A, g, at, au, av, o, C, aw, ax, ay, az i
	var aA i
	var q, D, aB, aC, aD j
	_, _, _, _, _, _ = Z, ab, al, aq, au, ay
	E = m.G0
	c = E - 80
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = r
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, 235759, c+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+72)) = 0
h:
	*I(p.Add(a, u(c))) = 235759
	Fn52178(m, 3533, 0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	o = 1
d:
	C = *I(p.Add(a, v(u(c))+72))
	if C == 0 {
		goto i
	}
	aw = *I(p.Add(a, v(u(c))+76))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto j
	}
i:
	m.G0 = c + 80
	return o
e:
	g = *I(p.Add(a, u(e)))
	if g == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, g, at-g)
	a = m.M
k:
	au = Fn46843(m, c+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l1))+1440)) = q
	o = A
	goto d
c:
	an = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if z == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
b:
	return 0
n:
	s = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4)))
	O = Fn23878(m, l1, 0, s, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		o = s
		goto d
	}
	q = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = q&-524545 | 524288
	h = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, v(u(c))+24)) = h
	base.MemoryFill(m, c+28, i(0), i(40))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(c))+68)) = Q
	*I(p.Add(a, v(u(h))+184)) = c + 24
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = Fn24826(m, c+12, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+24))
	if k == 0 {
		goto o
	}
	T = *I(p.Add(a, v(u(l0))+20))
	l = t
	n = T
	w = k
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = U
	x = w + -1
	if x != 0 {
		l = l + 4
		n = n + 8
		w = x
		goto p
	}
o:
	V = *I(p.Add(a, v(u(c))+72))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, l1, t, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto q
	}
	Z = Fn28317(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn28314(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn23920(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = 1
	goto e
g:
	K = *I(p.Add(a, v(u(c))+72))
	if K != 0 {
		goto n
	}
	goto h
r:
	A = ag
	goto e
f:
	ak = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn46843(m, c+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8))) = q
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
a:
	ai = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, f, aj-f)
	a = m.M
s:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto f
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(ae+-3) < 2 {
		goto t
	}
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = D
	y = 0
	*I(p.Add(a, v(u(d))+588)) = y
	*B(p.Add(a, v(u(d))+76)) = b(y)
	*I(p.Add(a, v(u(d))+72)) = 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = D
t:
	ag = Fn26350(m, l1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25141(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, b, D, aa, ab, ac, ad, E, ae, af, ag, ah, ai, aj, F, f i
	var G, H, ak, al, am, an, K, ao, ap, aq, L, ar, as, at, au, av i
	var g, aw, ax, N, ay, h, az, w, aA, aB, aC, x, aD, aE, c, aF i
	var d, aG, O, P, k, l, aH, y, z, aI, aJ, n, Q, R, o, S i
	var T, aK, q, aL, A, V, aM, aN, aO, r, W, aP, aQ, X, s, aR i
	var aS, aT, e, aU, aV, aW, Y, t i
	var aX, C, aY, aZ, a0, a1, a2 j
	_, _, _, _, _ = am, at, aM, aP, aV
	Z = m.G0
	b = Z - 16
	m.G0 = b
	D = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = Fn25138(m, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		t = D
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		t = D
		goto d
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 344, 4)))
	if F == 0 {
		goto g
	}
	f = F
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = G
	aX = j(*U(p.Add(a, v(u(f))+44)))
	C = j(1) << (uint(aX) % 64)
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if C&aY == 0 {
		goto e
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if aZ&C == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 260, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, H, 38)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	K = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1024, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 1042, 1))))
	if ap != 1 {
		g = K
		goto j
	}
	aq = *I(p.Add(a, v(u(b))+12))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 260, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, L, 25)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+4))
	g = av
j:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8964, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 72, 4)))
	if ax == 3 {
		goto b
	}
	a0 = *J(p.Add(a, v(u(l0))+24))
	if a0&C != 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(b))+12))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	h = *I(p.Add(a, v(u(g))+12))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	w = *I(p.Add(a, v(u(h))+4))
	if u(az-w) < 1472 {
		goto k
	}
	*I(p.Add(a, v(u(h))+4)) = w + 1472
	x = w
l:
	if x == 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(N))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 280, 4)))
	a1 = j(*U(p.Add(a, v(u(g))+1600)))
	c = Fn28402(m, x, 13400, aD, aE, a1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if d != aG {
		s = d
		goto f
	}
	O = d << 1
	P = 20
	if u(P) < u(O) {
		goto m
	}
	k = P
n:
	if u(k) <= u(d) {
		s = d
		goto f
	}
	l = *I(p.Add(a, v(u(l0))+64))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	y = *I(p.Add(a, v(u(l))+4))
	z = k << 2
	if u(aH-y) < u(z) {
		goto o
	}
	*I(p.Add(a, v(u(l))+4)) = y + z
	n = y
p:
	if n == 0 {
		goto q
	}
	Q = *I(p.Add(a, v(u(l0))+72))
	if Q != 0 {
		goto r
	}
	X = 0
s:
	*I(p.Add(a, v(u(l0))+76)) = k
	*I(p.Add(a, v(u(l0))+68)) = n
	s = X
f:
	*I(p.Add(a, v(u(l0))+72)) = s + 1
	aR = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+s<<2)), 0, 4))) = c
	aS = Fn13967(m, l0+80, b+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		e = 0
		goto c
	}
	if aS != 0 {
		goto b
	}
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 212, 4)))
	if Y != 0 {
		f = Y
		goto h
	}
g:
	t = 0
d:
	m.G0 = b + 16
	return t
a:
	return 0
b:
	t = 1
	goto d
k:
	aA = Fn52150(m, h, 1472)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		x = aA
		goto l
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto t
	}
	aV = Fn28404(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
t:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
m:
	k = O
	goto n
o:
	aI = Fn52150(m, l, z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		e = c
		goto c
	}
	n = aI
	goto p
q:
	aP = Fn28404(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		e = c
		goto c
	}
	goto b
r:
	R = 0
	o = R
	S = Q
	T = R
u:
	aK = *I(p.Add(a, v(u(l0))+68))
	q = aK + o
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	A = 0
	*I(p.Add(a, u(q))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 4))) = aL
	V = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = A
	if V == A {
		r = S
		goto v
	}
	aM = Fn28404(m, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		e = c
		goto c
	}
	aO = *I(p.Add(a, v(u(l0))+72))
	r = aO
v:
	W = T + 1
	if u(r) <= u(W) {
		X = r
		goto s
	}
	o = o + 4
	S = r
	T = W
	goto u
}
func Fn25805(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var A, b, c, B, C, D, E, l, F, G, H, K, d, L, n, N i
	var o, O, P, Q, R, T, U, V, W, X, Y, Z, aa, e, ab, q i
	var ac, r, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f, ap i
	var h, aq, s, k, t, w, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, g, aD, x, aE, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var z, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY j
	_, _, _, _, _, _, _, _, _ = L, Q, ab, af, ap, av, aD, aF, aR
	A = m.G0
	b = A - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l1
	c = Fn25813(m, l0+8, b+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 6936, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 244, 4)))
	l = E + 56
	if c != 0 {
		goto e
	}
	F = Fn9639(m, l, 1553613, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn25830(m, b+12, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+12))
	d = i(*S(p.Add(a, v(u(b))+23)))
	L = base.B2i32(d < 0)
	if d < 0 {
		goto f
	}
	n = b + 12
g:
	N = *I(p.Add(a, v(u(b))+16))
	if d < 0 {
		goto h
	}
	o = d
i:
	O = Fn9639(m, F, n, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn9639(m, O, 9331181, 55)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	aT = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < aT {
		goto c
	}
	aU = *I(p.Add(a, v(u(b))+12))
	aV = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
c:
	m.G0 = b + 32
	return
a:
	return
e:
	X = Fn9639(m, l, 1514286, 28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn25830(m, b+12, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+12))
	e = i(*S(p.Add(a, v(u(b))+23)))
	ab = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	q = b + 12
k:
	ac = *I(p.Add(a, v(u(b))+16))
	if e < 0 {
		goto l
	}
	r = e
m:
	ad = Fn9639(m, X, q, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	af = Fn9639(m, ad, 1550077, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	al = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < al {
		goto n
	}
	am = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, am, an&2147483647)
	a = m.M
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	f = *I(p.Add(a, v(u(c))+20))
	ap = base.B2i32(f < 0)
	if f < 0 {
		goto o
	}
	h = f
p:
	if h == 0 {
		goto q
	}
	aq = *I(p.Add(a, v(u(c))+24))
	if f < 0 {
		goto r
	}
	s = c + 24
s:
	k = s
	t = 1
	w = h << 2
t:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if t&1 != 0 {
		goto u
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 6936, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 244, 4)))
	av = Fn9639(m, au+56, 1553880, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
u:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 6936, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 244, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn25814(m, b+12, ar, aA, 9359917)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(b))+12))
	g = i(*S(p.Add(a, v(u(b))+23)))
	aD = base.B2i32(g < 0)
	if g < 0 {
		goto v
	}
	x = b + 12
w:
	aE = *I(p.Add(a, v(u(b))+16))
	if g < 0 {
		goto x
	}
	y = g
y:
	aF = Fn9639(m, az+56, x, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto z
	}
	aL = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < aL {
		goto A
	}
	aM = *I(p.Add(a, v(u(b))+12))
	aN = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
A:
	z = w + -4
	if z != 0 {
		k = k + 4
		t = 0
		w = z
		goto t
	}
q:
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 6936, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 244, 4)))
	aR = Fn9639(m, aQ+56, 9336351, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
b:
	T = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < U {
		goto B
	}
	V = *I(p.Add(a, v(u(b))+12))
	W = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, V, W&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
f:
	n = K
	goto g
h:
	o = N
	goto i
d:
	ah = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ai {
		goto C
	}
	aj = *I(p.Add(a, v(u(b))+12))
	ak = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
j:
	q = aa
	goto k
l:
	r = ac
	goto m
o:
	h = ao
	goto p
r:
	s = aq
	goto s
z:
	aH = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < aI {
		goto D
	}
	aJ = *I(p.Add(a, v(u(b))+12))
	aK = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
v:
	x = aC
	goto w
x:
	y = aE
	goto y
}
func Fn26337(m *base.Module, l0 int32, l1 int32) int32 {
	var A u
	a := m.M
	var aA, aB, c, aC, aD, C, D, S, aE, aF, T, aG, aH, aI, aJ, aK i
	var aL, aM, V, g, aN, W, E, X, F, aO, aP, aQ, G, h, aR, o i
	var aS, Y, aT, Z, aa, H, d, aU, aV, ab, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, e, ac, a5, q, a6, ad, a7, ae, a8, af, a9, J, ag i
	var ba, j, r, K, ah, ai, aj, ak, L, bb, N, s, bc, bd, al, be i
	var bf, t, bg, w, am, O, f, P, l, an, ao, ap, aq, x, y, ar i
	var as, bh, at, bi, au, bj, av, bk, aw, n, bl, ax, Q, ay, R, bm i
	var bn, bo, bp, az, z i
	_, _, _, _, _, _, _ = aM, aP, aS, a6, bc, bk, bn
	aA = 0
	aB = m.G0
	c = aB - 544
	m.G0 = c
	aC = Fn9478(m, 17906176)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = C + D
	aE = Fn65658(m, aD, C, S, 1089853, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if u(aE) < u(D) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i, i) i)(m, T, C, S, 64, c+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if D != aI {
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+4))
	if 4294966783 < u(aC+aL+-511) {
		goto h
	}
b:
	aM = Fn9550(m, 17906692)
	a = m.M
	V = 17820816
i:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	W = 0
	E = g & 2147483647
	if E == 1 {
		goto j
	}
	X = g + -1
k:
	if E == 2147483647 {
		goto l
	}
	F = X
m:
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(g), base.Ui32(F)))
	if g != aO {
		goto i
	}
	if F != 0 {
		goto e
	}
	if aN != 0 {
		goto n
	}
	if -1 < g {
		goto e
	}
n:
	aP = Fn9368(m, V, E)
	a = m.M
e:
	Fn26366(m, l1, 1124, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = aA
c:
	m.G0 = c + 544
	return z
h:
	G = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17906160, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	aS = base.B2i32(o < G)
	if o < G {
		goto o
	}
	Y = o
p:
	if Y == 0 {
		goto q
	}
	aT = *I(p.Add(a, v(u(h))+8))
	if o < G {
		goto r
	}
	Z = h + 8
s:
	aa = h
	H = Z
t:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if aU == 0 {
		e = aa
		goto u
	}
	aV = 0
	ab = *I(p.Add(a, k[8]))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, v(u(l0))+4))
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, v(u(d))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 112, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i, i, i, i) i)(m, ab, aW, aX, aY, aZ, aV)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto v
	}
	a4 = *I(p.Add(a, k[9]))
	e = a4
u:
	ac = H + 4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	q = *I(p.Add(a, v(u(e))+4))
	a6 = base.B2i32(q < 0)
	if q < 0 {
		goto w
	}
	ad = e + 8
x:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if q < 0 {
		goto y
	}
	ae = q
z:
	if ac != ad+ae<<2 {
		aa = e
		H = ac
		goto t
	}
q:
	a8 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+20)) = a8
	*I(p.Add(a, v(u(c))+16)) = 1089853
	af = 16
	a9 = m.G0
	J = a9 - af
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4))) = c + af
	ag = c + 543
	ba = *I(p.Add(a, v(u(J))+12))
	j = c + 32
	r = 17906176
	K = ba
f:
	if j != ag {
		goto A
	}
	L = ag
B:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(bb)
	N = c + 32
	s = L - N
	bc = Fn52139(m, N, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = 52
	be = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = al
	bf = m.G1
	t = bf + 424
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 1
	*I(p.Add(a, u(t))) = 0
	w = 448911
	if s != 0 {
		goto C
	}
	at = 0
D:
	if at != 0 {
		av = w
		goto E
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[10]))), 0, 1))))
	au = w + s + base.B2i32(bi == 58)
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	av = au + base.B2i32(bj == 32)
E:
	bk = Fn9550(m, 17906692)
	a = m.M
	aw = 17820816
F:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	ax = 0
	Q = n & 2147483647
	if Q == 1 {
		goto G
	}
	ay = n + -1
H:
	if Q == 2147483647 {
		goto I
	}
	R = ay
J:
	bm = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(0), 4))), base.Ui32(n), base.Ui32(R)))
	if n != bm {
		goto F
	}
	if R != 0 {
		goto g
	}
	if bl != 0 {
		goto K
	}
	if -1 < n {
		goto g
	}
K:
	bn = Fn9368(m, aw, Q)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+8)) = av
	*I(p.Add(a, v(u(c))+4)) = al
	*I(p.Add(a, u(c))) = c + 32
	Fn26366(m, l1, 1126, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, u(t)))
	if bp != 0 {
		goto L
	}
	z = 0
	goto c
a:
	return 0
j:
	X = W
	goto k
l:
	F = W
	goto m
v:
	bg = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = bg + 1
	z = d
	goto c
o:
	Y = aR
	goto p
r:
	Z = aT
	goto s
w:
	ad = a5
	goto x
y:
	ae = a7
	goto z
M:
	L = j
	goto B
A:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(ah)
	if ah != 0 {
		ai = 1
		j = j + ai
		r = r + ai
		goto f
	}
	aj = K + 4
	*I(p.Add(a, v(u(J))+12)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if ak != 0 {
		r = ak
		K = aj
		goto f
	}
	goto M
C:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))))
	if am != 0 {
		goto N
	}
	ar = w
	as = 0
O:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	at = as - bh
	goto D
N:
	O = c + 33
	f = w
	P = s + -1
	l = am
P:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l&255 != an {
		x = f
		y = l
		goto d
	}
	if an == 0 {
		x = f
		y = l
		goto d
	}
	if P == 0 {
		x = f
		y = l
		goto d
	}
	ao = 1
	ap = f + ao
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aq != 0 {
		O = O + ao
		f = ap
		P = P + -1
		l = aq
		goto P
	}
	x = ap
	y = 0
d:
	ar = x
	as = y & 255
	goto O
G:
	ay = ax
	goto H
I:
	R = ax
	goto J
L:
	az = 0
	*I(p.Add(a, u(t))) = az
	z = az
	goto c
}
func Fn26550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, g, r, s, C, e, af, ag, ah, ai, aj, ak, al, D, am, an i
	var ao, ap, t, aq, c, E, w, ar, F, as, at, G, q, au, av, aw i
	var ax, ay, az, aA, aB, x, K, y, k, n, o, aC, aD, aE, aF, aG i
	var aH, aI, L, aJ, aK, aL, aM, aN, N, O, aO, aP, P, l, Q, R i
	var aQ, S, T, z, aR, d, V, A, aS, W, aT, aU, X, f i
	var Y, aV, Z, aa, ab, aW, ac, ad j
	ae = m.G0
	g = ae - 16
	m.G0 = g
	r = l2 + 56
	s = l0 + 568
	if l2 != 0 {
		goto i
	}
	C = s
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 2 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 672, 4)))
	D = m.T0[al].(func(*base.Module, i) i)(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u(D+-3) < 5 {
		goto k
	}
	if D == 1 {
		goto e
	}
d:
	q = 0
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 116, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 12 {
		f = q
		goto b
	}
	ay = *I(p.Add(a, u(e)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 672, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 14 {
		f = q
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if K == 0 {
		S = x
		goto l
	}
	y = e + 164
	k = K
	n = x
	o = y
m:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 116, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, k)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 2 {
		l = n
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aH = *I(p.Add(a, u(k)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 672, 4)))
	L = m.T0[aI].(func(*base.Module, i) i)(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if u(L+-3) < 5 {
		goto n
	}
	if L == 1 {
		goto f
	}
	l = n
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R != 0 {
		k = R
		n = Q
		o = l
		goto m
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	S = aQ
l:
	if S != 14814388 {
		f = q
		goto b
	}
	if l2 != 0 {
		goto o
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = T
	f = T
b:
	m.G0 = g + 16
	return f
g:
	f = 1
	goto b
i:
	C = r
	goto j
a:
	return 0
e:
	an = Fn26576(m, l1, e, g+15)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto g
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))))
	if ap != 1 {
		goto h
	}
	if l2 != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
h:
	f = 0
	goto b
k:
	if aj == 0 {
		goto d
	}
	goto e
p:
	t = Fn9798(m, 168)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if t == 0 {
		goto q
	}
	Y = 0
	c = Fn12990(m, t)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Y
	E = 1
	*I(p.Add(a, v(u(c))+136)) = E
	*B(p.Add(a, v(u(c))+132)) = b(E)
	w = 0
	*I(p.Add(a, v(u(c))+128)) = w
	*I(p.Add(a, v(u(c))+112)) = w
	ar = 8
	*B(p.Add(a, v(u(c))+98)) = b(ar)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = Y
	aV = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Z = aV * 21
	if base.I32_wrap_i64(j(v(Z)>>32)) != 0 {
		goto r
	}
	F = base.I32_wrap_i64(Z)
s:
	*I(p.Add(a, v(u(c))+80)) = F
	as = 8
	*B(p.Add(a, v(u(c))+98)) = b(as)
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(at)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	aa = 0
	*J(p.Add(a, v(u(c))+144)) = aa
	G = 1
	*I(p.Add(a, v(u(c))+80)) = G
	*H(p.Add(a, v(u(c))+103)) = h(G)
	*I(p.Add(a, u(c))) = 9755912
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = aa
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = t
	goto h
r:
	F = -1
	goto s
f:
	aK = Fn26576(m, l1, k, g+14)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 14, 1))))
	if aM != 1 {
		l = n
		goto c
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	N = aN + -1
	*I(p.Add(a, v(u(e))+172)) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if N == 0 {
		P = y
		goto t
	}
	aP = *I(p.Add(a, v(u(e))+168))
	if aP != O {
		goto u
	}
	P = o
t:
	*I(p.Add(a, v(u(e))+168)) = P
u:
	*I(p.Add(a, u(o))) = aO
	l = o
	goto c
n:
	if aG == 0 {
		l = n
		goto c
	}
	goto f
o:
	z = Fn9798(m, 168)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if z == 0 {
		goto v
	}
	ab = 0
	d = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = ab
	V = 1
	*I(p.Add(a, v(u(d))+136)) = V
	*B(p.Add(a, v(u(d))+132)) = b(V)
	A = 0
	*I(p.Add(a, v(u(d))+128)) = A
	*I(p.Add(a, v(u(d))+112)) = A
	aS = 8
	*B(p.Add(a, v(u(d))+98)) = b(aS)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(A)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = ab
	aW = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ac = aW * 21
	if base.I32_wrap_i64(j(v(ac)>>32)) != 0 {
		goto w
	}
	W = base.I32_wrap_i64(ac)
x:
	*I(p.Add(a, v(u(d))+80)) = W
	aT = 8
	*B(p.Add(a, v(u(d))+98)) = b(aT)
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(aU)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	ad = 0
	*J(p.Add(a, v(u(d))+144)) = ad
	X = 1
	*I(p.Add(a, v(u(d))+80)) = X
	*H(p.Add(a, v(u(d))+103)) = h(X)
	*I(p.Add(a, u(d))) = 9755912
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = ad
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = z
	f = q
	goto b
w:
	W = -1
	goto x
}
func Fn26732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, e, f, O, g, P, q, d, r, s, Q, t, R, S, T, U i
	var V, w, x, W, h, X, y, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, k, z, aj, n, A, ak, C, al, am, an, D, ao, ap, aq i
	var ar, as, E, at, c, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, F, aJ, G, aK, aL, H, aM, aN, K, aO, aP, aQ i
	var l, aR, aS, L, aT, aU, aV, aW, o, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5 j
	_, _, _ = aP, aU, aZ
	N = m.G0
	e = N - 16
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto h
	}
	g = 0
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 1))))
	if P != 0 {
		goto a
	}
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 320, 4)))
	if s == q {
		t = q
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	t = Q
j:
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17818896, 4)))
	if t != R {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 332, 4)))
	switch S {
	case 0, 2:
		goto c
	default:
	}
a:
	m.G0 = e + 16
	return
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = O
	goto i
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	if T == 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(d))+160))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+l2*112)), 6, 1))))
	if V&4 != 0 {
		goto a
	}
k:
	w = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	if 10 < u(x) {
		h = w
		goto d
	}
	if i(1)<<(uint(x)%32)&1248 == 0 {
		h = w
		goto d
	}
	W = *I(p.Add(a, v(u(l1))+112))
	h = base.B2i32(W != 1)
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 4)))
	if X == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(d))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 328, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, y, l2, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa&256 == 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ae = Fn20624(m, ac, ad, l2, 2, 32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(g))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 1024, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if ai&-2 == 74 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if z == 0 {
		goto l
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	n = aj
	A = z
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ak != 0 {
		goto a
	}
	C = A + -1
	if C != 0 {
		n = n + 4
		A = C
		goto m
	}
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	if u(al+-1) < 2 {
		goto a
	}
	am = *I(p.Add(a, u(d)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 444, 4)))
	if l2 != an {
		E = k
		goto n
	}
	D = *I(p.Add(a, v(u(d))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 380, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l0)))
	E = as
n:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 120, 4)))
	c = Fn26733(m, at, d, l2, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 224, 4)))
	m.T0[aw].(func(*base.Module, i))(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 188, 4)))
	a1 = m.T0[az].(func(*base.Module, i) j)(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 8)))
	if a1&a2 == 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l1))+112))
	if h^1|base.B2i32(aC == 0) != 0 {
		goto e
	}
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 188, 4)))
	a3 = m.T0[aE].(func(*base.Module, i) j)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 8)))
	aG = *I(p.Add(a, v(u(l0))+4))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 48, 8)))
	if a3&(a4|a5^-1) == 0 {
		goto e
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aH != 1 {
		l = c
		goto f
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	F = 0
	Fn20661(m, aI, 1012024, 369366, 4, F, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	l = c
f:
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 120, 4)))
	L = Fn26734(m, aS, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = L
	if L == 0 {
		o = l
		goto o
	}
	aU = Fn26731(m, e+12, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = *I(p.Add(a, v(u(e))+12))
	o = aW
o:
	aX = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 120, 4))) = o
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aY != 1 {
		goto a
	}
	aZ = Fn20669(m, l3, 483612, o)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto a
	}
b:
	return
e:
	G = *I(p.Add(a, v(u(d))+4))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 392, 4)))
	H = m.T0[aL].(func(*base.Module, i, i, i) i)(m, G, l2, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if H == c {
		goto g
	}
	aN = *I(p.Add(a, u(l0)))
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 104, 1))) = b(K)
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aO != K {
		goto g
	}
	aP = Fn20669(m, l3, 266591, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
g:
	l = H
	goto f
}
func Fn26854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, c, y, z, A, f, B, C, D, E, F, g, G, K, L i
	var N, O, l, P, Q, R, S, T, n, U, V, d, o, W, X, Y i
	var Z, aa, ab, ac, ad, ae, q, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, r, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, t, aH, aI, aJ, aK, w, aL, aM, aN, aO, e i
	var s, aP j
	_, _, _, _, _, _, _, _, _, _, _ = C, E, K, N, Q, S, ad, aj, an, at, ax
	x = m.G0
	b = x - 64
	m.G0 = b
	c = Fn24176(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = s
	z = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 2))) = h(z)
	*J(p.Add(a, v(u(b))+24)) = s
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+52)) = A
	f = Fn9798(m, 128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	C = Fn14813(m, f, 425186, 10, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(b))+8)) = f
	E = Fn12334(m, b+24, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = Fn9798(m, 128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	K = Fn14813(m, g, 54788, 15, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(b))+8)) = g
	N = Fn12334(m, b+24, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = Fn9798(m, 128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	Q = Fn14813(m, l, 81173, 64, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(b))+8)) = l
	S = Fn12334(m, b+24, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 1
	U = Fn24164(m, l1, b+24, 5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		e = n
		goto b
	}
	d = 10812896
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == 0 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 88, 4)))
	m.T0[X].(func(*base.Module, i))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9478(m, o)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, c, o, Z, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q == 0 {
		goto h
	}
	af = Fn9478(m, q)
	a = m.M
	ag = *I(p.Add(a, k[11]))
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, i) i)(m, c, q, af, ag)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if r == 0 {
		goto j
	}
	ap = Fn9478(m, r)
	a = m.M
	aq = *I(p.Add(a, k[11]))
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i) i)(m, c, r, ap, aq)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 92, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		d = d + 12
		goto f
	}
	e = n
b:
	m.G0 = b + 64
	return e
a:
	return 0
g:
	*I(p.Add(a, v(u(b))+20)) = 10817600
	*I(p.Add(a, v(u(b))+16)) = 15114
	*I(p.Add(a, v(u(b))+8)) = b + 60
	aD = Fn16318(m, l1, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto l
	}
	aK = *I(p.Add(a, v(u(b))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if w == 0 {
		goto m
	}
	aL = *I(p.Add(a, v(u(b))+8))
	m.T0[w].(func(*base.Module, i))(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto n
	}
m:
	if aD != 0 {
		e = n
		goto b
	}
	Fn24192(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = 0
	goto b
h:
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
j:
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 24, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
l:
	aF = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	if t == 0 {
		goto o
	}
	aH = *I(p.Add(a, v(u(b))+8))
	m.T0[t].(func(*base.Module, i))(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
p:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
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
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, b, z, A, ad, l, ae, B, af, C, n, D, E, F, ag, o i
	var ah, ai, aj, ak, al, am, G, an, K, ao, L, N, e, f, ap, O i
	var P, aq, ar, Q, R, as, S, q, r, T, U, at, s, au, av, aw i
	var g, ax, t, ay, az, aA, w, h, aB, aC, V, aD, aE, aF, aG, aH i
	var k, aI, x, aJ, aK, aL, c, aM, aN, aO, W, aP, X, y, Y, aQ i
	var aR, d, Z, aa, ab i
	var aS, aT j
	ac = m.G0
	b = ac - 16
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if z == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l1))+52))
	ad = m.G1
	l = A
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 372, 4)))
	if af == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = 52
	D = B
	E = 0
h:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 120, 4)))
	o = ag + n
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, F, ah, ai)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto i
	}
	G = E + 1
	an = *I(p.Add(a, v(u(l2))+100))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 372, 4)))
	if u(ao) <= u(G) {
		goto b
	}
	n = n + 112
	D = K
	E = G
	goto h
e:
	m.G0 = b + 16
	return ab
d:
	ab = 0
	goto e
b:
	aa = l + 4
	if aa != A+z<<2 {
		l = aa
		goto g
	}
	goto d
i:
	L = o + -36
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		goto b
	}
	e = N
	f = 0
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = ap + f*24
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if aq != 3 {
		d = e
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	if ar == 0 {
		d = e
		goto c
	}
	Q = *I(p.Add(a, v(u(l2))+100))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 364, 4)))
	if as == 0 {
		d = e
		goto c
	}
	S = 0
	q = S
	r = Q
	T = S
	U = R
k:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(at+q)), 0, 4)))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 104, 2))))
	av = *I(p.Add(a, u(O)))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 104, 2))))
	if au != aw {
		X = r
		y = U
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	t = *I(p.Add(a, v(u(g))+4))
	if u(ax-t) < 136 {
		goto l
	}
	*I(p.Add(a, v(u(g))+4)) = t + 136
	w = t
m:
	if w != 0 {
		goto n
	}
	ab = 1
	goto e
a:
	return 0
c:
	Z = f + 1
	if u(Z) < u(d) {
		e = d
		f = Z
		goto j
	}
	goto b
o:
	aR = *I(p.Add(a, u(L)))
	d = aR
	goto c
f:
	Y = T + 1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 364, 4)))
	if u(Y) < u(aQ) {
		q = q + 4
		r = X
		T = Y
		U = y
		goto k
	}
	goto o
l:
	ay = Fn52150(m, g, 136)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		w = ay
		goto m
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = Fn16370(m, w, s, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 0
	aC = *I(p.Add(a, v(u(s))+40))
	*I(p.Add(a, v(u(h))+8)) = aC
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = V
	aD = Fn9478(m, V)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aD
	aE = *I(p.Add(a, v(u(l0))+12))
	aS = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aS
	aF = Fn27046(m, b, f, l1+112, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+4)) = aF
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ad+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	x = *I(p.Add(a, v(u(k))+4))
	if u(aI-x) < 8 {
		goto p
	}
	*I(p.Add(a, v(u(k))+4)) = x + 8
	c = x
q:
	if c != 0 {
		goto r
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = 0
s:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	*J(p.Add(a, v(u(l1))+136)) = aT | 4
	W = *I(p.Add(a, v(u(l2))+100))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = W
	y = aP
	goto f
p:
	aJ = Fn52150(m, k, 8)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		c = aJ
		goto q
	}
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
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	*I(p.Add(a, v(u(l1))+116)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = c
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	*I(p.Add(a, v(u(l1))+120)) = aO + 1
	goto s
}
func Fn27146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, c, Y, k, Z, l, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, z, A, an, ao, s, ap, C, D, e, t, w, E, aq i
	var ar, F, as, at, au, av, aw, ax, d, ay, f, G, g, K, L, az i
	var o, n, N, O, P, aA, aB, aC, aD, Q, x, aE, aF, aG, R, y i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, T, q, aQ, V, W, aR, aS i
	var aT, aU, aV, aW, r i
	var aX, aY, aZ, a0, a1 j
	_, _ = av, aQ
	X = m.G0
	c = X - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*J(p.Add(a, v(u(c))+68)) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	k = Fn11138(m, c+16, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Fn11138(m, c+56, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = Fn46958(m, Y, k, l, c+76)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto e
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
e:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < al {
		goto f
	}
	am = *I(p.Add(a, u(k)))
	Fn9058(m, am)
	a = m.M
f:
	z = 1
	if ab != 0 {
		r = z
		goto b
	}
	A = *I(p.Add(a, v(u(c))+76))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 320, 4)))
	s = m.T0[ao].(func(*base.Module, i) i)(m, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if C == D {
		goto g
	}
	e = C
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = t + 32
	if t != 0 {
		goto i
	}
	E = 0
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+-48)), 0, 4)))
	F = E + ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	aZ = m.T0[at].(func(*base.Module, i) j)(m, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*J(p.Add(a, u(c))) = aZ
	av = Fn9423(m, c+16, 25, 45601, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+12))
	d = Fn16235(m, 424, ax, 9685386)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	f = d + 20
	G = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(G)
	g = 0
l:
	K = f + g
	if g == 192 {
		goto m
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K+7)), 0, 1))) = b(L)
	if L != 0 {
		g = g + 1
		goto l
	}
n:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	o = 0
	n = g + 8
o:
	N = f + n
	if o == 192 {
		goto p
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+G+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(O)
	P = 1
	if O != 0 {
		o = o + P
		n = n + P
		goto o
	}
q:
	aB = n + -5
	*H(p.Add(a, u(f))) = h(aB)
	aC = i(*H(p.Add(a, v(u(f))+2)))
	aD = n - aC + -8
	*H(p.Add(a, v(u(f))+4)) = h(aD)
	*I(p.Add(a, v(u(d))+420)) = 5954
	*I(p.Add(a, v(u(d))+416)) = 515174
	Q = 0
	*I(p.Add(a, v(u(d))+16)) = Q
	*J(p.Add(a, u(d))) = 10
	x = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(d))+8)) = x
	if x == Q {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = d + 8
r:
	*I(p.Add(a, v(u(d))+12)) = c + 72
	*I(p.Add(a, v(u(c))+72)) = d
	aE = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+68)) = aE + 1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+-48)), 0, 4)))
	R = w + aG
	y = Fn11138(m, c+56, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 24, 4)))
	m.T0[aJ].(func(*base.Module, i, i))(m, R, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto s
	}
	aO = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < aO {
		goto t
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, aP)
	a = m.M
t:
	T = e + 4
	q = *I(p.Add(a, v(u(s))+4))
	aQ = base.B2i32(e == q)
	if e == q {
		goto u
	}
	V = T
v:
	if e == q {
		goto w
	}
	W = T
x:
	if W != D {
		e = V
		goto h
	}
g:
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aR = Fn15020(m, l0+776, c+68, a1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		r = z
		goto b
	}
	aT = *I(p.Add(a, v(u(l0))+1028))
	aU = *I(p.Add(a, v(u(c))+76))
	aV = Fn46964(m, aT, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = aV
b:
	m.G0 = c + 80
	return r
a:
	return 0
c:
	ag = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ah {
		goto y
	}
	ai = *I(p.Add(a, u(k)))
	Fn9058(m, ai)
	a = m.M
y:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
d:
	ad = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ae {
		goto z
	}
	af = *I(p.Add(a, u(l)))
	Fn9058(m, af)
	a = m.M
z:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto c
i:
	E = w
	goto j
k:
	r = 1
	goto b
m:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+7)), 0, 1))) = b(az)
	goto n
p:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aA)
	goto q
s:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < aM {
		goto A
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
A:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
u:
	V = e
	goto v
w:
	W = q
	goto x
}
func Fn28155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, s, A, N, O, C, P, D, Q, E, R, k, S, t, T, U i
	var V, d, l, W, F, X, Y, Z, aa, n, ab, w, ac, ad, ae, af i
	var ag, o, e, G, ah, ai, x, H, f, J, q, aj, y, ak, al, am i
	var c, K, L, g, an, ao, r, ap, z, aq, ar, as, h, at, au, av i
	var aw, ax, ay i
	j = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if A != l0+16 {
		goto e
	}
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	C = Fn9798(m, 212)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	return 0
b:
	if l2 != 0 {
		goto g
	}
	f = s
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	if J != 0 {
		g = J
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	y = *I(p.Add(a, v(u(q))+4))
	if u(aj-y) < 16 {
		goto i
	}
	*I(p.Add(a, v(u(q))+4)) = y + 16
	c = y
j:
	if c != 0 {
		goto k
	}
	K = 0
	*I(p.Add(a, v(u(f))+84)) = K
	return K
e:
	if A != l0+24 {
		goto l
	}
	aa = *I(p.Add(a, v(u(l0))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(ab-w) < 16 {
		goto m
	}
	*I(p.Add(a, v(u(n))+4)) = w + 16
	o = s
	e = w
n:
	if e == 0 {
		goto o
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(G)
	*I(p.Add(a, v(u(e))+8)) = o
	*I(p.Add(a, v(u(e))+4)) = G
	*I(p.Add(a, u(e))) = aa
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 180, 4)))
	ai = *I(p.Add(a, v(u(o))+176))
	x = e
	H = (ah - ai) >> 3
	goto b
f:
	D = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 168, 4)))
	E = Fn13122(m, C, l1, Q+256, D, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	t = *I(p.Add(a, v(u(k))+4))
	if u(S-t) < 16 {
		goto p
	}
	*I(p.Add(a, v(u(k))+4)) = t + 16
	d = t
q:
	l = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = E
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 532, 1))))
	if W != 1 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 144, 4))) = l
s:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(F)
	*I(p.Add(a, v(u(d))+8)) = l
	*I(p.Add(a, u(d))) = F
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 364, 4)))
	x = d
	H = Z
	goto b
a:
	return 0
p:
	T = Fn52150(m, k, 16)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = T
		goto q
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = *I(p.Add(a, v(u(l0))+4))
	o = ag
	e = ac
	goto n
l:
	af = *I(p.Add(a, v(u(l0))+60))
	return af
m:
	ac = Fn52150(m, n, 16)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto t
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+380)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	z = *I(p.Add(a, v(u(r))+4))
	if u(ap-z) < 8 {
		goto u
	}
	*I(p.Add(a, v(u(r))+4)) = z + 8
	h = z
v:
	if h != 0 {
		goto w
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 0
x:
	if l2 != 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(f))+84))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	if ax != H {
		goto d
	}
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 1))) = b(ay)
d:
	return x
g:
	f = l2
	goto h
i:
	ak = Fn52150(m, q, 16)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		c = ak
		goto j
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = L
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 1))) = b(L)
	*I(p.Add(a, v(u(f))+84)) = c
	*I(p.Add(a, v(u(c))+4)) = c
	g = c
	goto c
u:
	aq = Fn52150(m, r, 8)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		h = aq
		goto v
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = x
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = h
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, v(u(g))+8)) = av + 1
	goto x
}
func Fn28795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, C, E, F, l, G, aA, K, L, e, f i
	var N, O, n, aB, aC, P, g, Q, R, V, o, W, aD, X, Y, h i
	var k, Z, aa, q, aE i
	var aF, aG, aH, aI, aJ, aK, r, s, t, ab, w, ac, x, y, z, ad j
	var A, ae j
	var aL d
	af = m.G0
	c = af - 16
	m.G0 = c
	switch l1 + -4 {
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
	case 8:
		goto n
	default:
	case 11:
		goto o
	}
	aE = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(aE)
	*I(p.Add(a, u(l0))) = 0
a:
	m.G0 = c + 16
	return
o:
	if l3 != 0 {
		goto p
	}
	aB = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(aB)
	*I(p.Add(a, u(l0))) = 0
	goto a
n:
	C = 0
	if l3 != 0 {
		goto q
	}
	e = 1
	f = C
b:
	if (e|f)&1 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	n = 10
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(n)
	goto a
m:
	if 7 < u(l3) {
		goto s
	}
	ay = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ay)
	*I(p.Add(a, u(l0))) = 0
	goto a
l:
	if 7 < u(l3) {
		goto t
	}
	aw = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(aw)
	*I(p.Add(a, u(l0))) = 0
	goto a
j:
	if 3 < u(l3) {
		goto u
	}
	au = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(au)
	*I(p.Add(a, u(l0))) = 0
	goto a
h:
	if 1 < u(l3) {
		goto v
	}
	as = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(as)
	*I(p.Add(a, u(l0))) = 0
	goto a
k:
	if 7 < u(l3) {
		goto w
	}
	aq = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(aq)
	*I(p.Add(a, u(l0))) = 0
	goto a
i:
	if 3 < u(l3) {
		goto x
	}
	ao = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ao)
	*I(p.Add(a, u(l0))) = 0
	goto a
g:
	if 1 < u(l3) {
		goto y
	}
	am = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(am)
	*I(p.Add(a, u(l0))) = 0
	goto a
f:
	if l3 == 0 {
		ag = 10
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ag)
		*I(p.Add(a, u(l0))) = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	switch ah {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	al = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(al)
	goto a
B:
	ak = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ak)
	goto a
A:
	aj = 7
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(aj)
	goto a
z:
	ai = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ai)
	goto a
y:
	an = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(an)
	aF = j(*T(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	*J(p.Add(a, u(l0))) = aF
	goto a
x:
	ap = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ap)
	aG = j(*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	*J(p.Add(a, u(l0))) = aG
	goto a
w:
	ar = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ar)
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l0))) = aH
	goto a
v:
	at = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(at)
	aI = j(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	*J(p.Add(a, u(l0))) = aI
	goto a
u:
	av = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(av)
	aJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	*J(p.Add(a, u(l0))) = aJ
	goto a
t:
	ax = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(ax)
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l0))) = aK
	goto a
s:
	az = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(az)
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, u(l0))) = aL
	goto a
r:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	O = i(*B(p.Add(a, v(u(c))+11)))
	if u(N) <= u(l3-O) {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	n = 10
	goto d
q:
	E = 5
	if u(l3) < u(E) {
		goto D
	}
	F = E
E:
	r = 0
	l = l2
	s = r
	t = r
	ab = r
F:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	w = base.I64_extend_i32_u(G&127)<<(uint(s)%64) | ab
	if G < 0 {
		goto G
	}
	if v(w) <= 4294967295 {
		goto H
	}
	e = 0
	f = 1
	goto b
D:
	F = l3
	goto E
I:
	e = L
	f = C
	goto b
G:
	L = 1
	ac = t + 1
	if base.I64_extend_i32_u(F) != ac {
		l = l + L
		s = s + 7
		t = ac
		ab = w
		goto F
	}
	goto I
H:
	aA = base.I32_wrap_i64(t) + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))) = b(aA)
	*U(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = u(w)
	K = 0
	e = K
	f = K
	goto b
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = N
	*I(p.Add(a, u(l0))) = l2 + O
	n = 2
	goto d
p:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	P = l2 + 1
	g = l3 + -1
	Q = 0
	if g != 0 {
		goto J
	}
	h = 1
	k = Q
c:
	if (h|k)&1 == 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	q = 10
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(q)
	goto a
K:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aa = i(*B(p.Add(a, v(u(c))+3)))
	if u(Z) <= u(g-aa) {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	q = 10
	goto e
J:
	R = 5
	if u(g) < u(R) {
		goto M
	}
	V = R
N:
	x = 0
	o = P
	y = x
	z = x
	ad = x
O:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	A = base.I64_extend_i32_u(W&127)<<(uint(y)%64) | ad
	if W < 0 {
		goto P
	}
	if v(A) <= 4294967295 {
		goto Q
	}
	h = 0
	k = 1
	goto c
M:
	V = g
	goto N
R:
	h = Y
	k = Q
	goto c
P:
	Y = 1
	ae = z + 1
	if base.I64_extend_i32_u(V) != ae {
		o = o + Y
		y = y + 7
		z = ae
		ad = A
		goto O
	}
	goto R
Q:
	aD = base.I32_wrap_i64(z) + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(aD)
	*U(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = u(A)
	X = 0
	h = X
	k = X
	goto c
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = aC
	*I(p.Add(a, v(u(l0))+12)) = Z
	*I(p.Add(a, u(l0))) = P + aa
	q = 9
	goto e
}
func Fn35211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, f, Q, R, S, T, U, V, W i
	var X, Y, Z, aa, ab, g, ac, ad, h, c, ae, af, ag, ah, ai, aj i
	var e i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az d
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ d
	var k, aK j
	_ = ah
	l = m.G0
	b = l - 144
	m.G0 = b
	if l0 == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	ak = m.T0[o].(func(*base.Module, i) d)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 120, 4)))
	al = m.T0[s].(func(*base.Module, i) d)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = al
	*D(p.Add(a, v(u(b))+128)) = ak
	*I(p.Add(a, v(u(b))+120)) = 10845028
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 148, 4)))
	an = m.T0[B].(func(*base.Module, i, d) d)(m, l0, am)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 148, 4)))
	ap = m.T0[F].(func(*base.Module, i, d) d)(m, l0, ao)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aq = *D(p.Add(a, v(u(l1))+8))
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 148, 4)))
	ar = m.T0[K].(func(*base.Module, i, d) d)(m, l0, aq)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 148, 4)))
	at = m.T0[O].(func(*base.Module, i, d) d)(m, l0, as)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+88)) = ap
	*D(p.Add(a, v(u(b))+80)) = an
	*I(p.Add(a, v(u(b))+64)) = 10841468
	*D(p.Add(a, v(u(b))+112)) = at
	*D(p.Add(a, v(u(b))+104)) = ar
	f = 10841392
	*I(p.Add(a, v(u(b))+72)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 148, 4)))
	av = m.T0[R].(func(*base.Module, i, d) d)(m, l0, au)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 148, 4)))
	ax = m.T0[U].(func(*base.Module, i, d) d)(m, l0, aw)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ay = *D(p.Add(a, v(u(l2))+8))
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 148, 4)))
	az = m.T0[X].(func(*base.Module, i, d) d)(m, l0, ay)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 148, 4)))
	aB = m.T0[aa].(func(*base.Module, i, d) d)(m, l0, aA)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+32)) = ax
	*D(p.Add(a, v(u(b))+24)) = av
	*I(p.Add(a, v(u(b))+8)) = 10841468
	*D(p.Add(a, v(u(b))+56)) = aB
	*D(p.Add(a, v(u(b))+48)) = az
	g = 10841392
	*I(p.Add(a, v(u(b))+16)) = g
	*I(p.Add(a, v(u(b))+40)) = g
	ac = Fn35229(m, b+120, b+8, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
c:
	m.G0 = b + 144
	return e
a:
	ag = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto f
	}
	m.ExcPending = 1
d:
	return 0
b:
	h = 10841228
	*I(p.Add(a, v(u(b))+64)) = h
	c = 10841320
	*I(p.Add(a, v(u(b))+72)) = c
	*I(p.Add(a, v(u(b))+96)) = c
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+88)) = aC
	aD = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+80)) = aD
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, v(u(b))+112)) = aE
	aF = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+104)) = aF
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+40)) = c
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = aG
	aH = *D(p.Add(a, u(l2)))
	*D(p.Add(a, v(u(b))+24)) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(b))+56)) = aI
	aJ = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+48)) = aJ
	ae = Fn35229(m, b+120, b+8, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto c
e:
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = k
	*I(p.Add(a, v(u(b))+120)) = 10845028
	goto b
f:
	m.G0 = b
	ah = Fn9042(m, i(aK))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	e = 0
	goto c
}
func Fn35799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, aH, c, y, ai, aI, aJ, aK, aL, t, e, aM, aN, k, aj, O i
	var P, g, f, aO, aP, aQ, aR, aS, aT, ak, aU, aV, al, aW, aX, am i
	var an, aY, aZ, ao, ap, aq, Q, a0, ar, as, at, a1, a2, a3, a4, a5 i
	var a6, R, au, a7, av, z, a8, a9, ba, bb, S, T, U, bc, n, bd i
	var be, bf, bg, A, aw, C, V, W, X, bh, o, bi, bj, bk, bl, E i
	var ax, F, Y, bm, bn, bo, bp, Z, aa, bq, q, br, bs, bt, bu, G i
	var H, ay, K, ab, ac, bv, r, bw, bx, by, bz, w, L, ad, ae, x i
	var bA, bB, l, af, bC, bD, bE, bF, az, bG, aA, bH, bI, ag, aB, aC i
	var s, aD, bJ, aE, aF, bK, h, aG i
	var ah, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU j
	var bV, bW, bX, bY, bZ, b0, b1, b2 d
	N = 0
	aH = m.G0
	c = aH - 224
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if y == N {
		h = N
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 1))))
	if aI != 1 {
		goto k
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aK = *I(p.Add(a, v(u(ai))+56))
	if aJ == aK {
		goto l
	}
k:
	aL = Fn30044(m, l0)
	a = m.M
	if base.B2i32(aL == 2) == 0 {
		h = N
		goto a
	}
l:
	t = 0
	e = c + 200
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aj = Fn30044(m, l0)
	a = m.M
	O = base.B2i32(aj == 2)
	P = 0
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ah
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	aO = *I(p.Add(a, v(u(k))+164))
	aP = *I(p.Add(a, v(u(k))+168))
	if aO|aP != 0 {
		goto m
	}
	aQ = *I(p.Add(a, u(k)))
	if aQ != 2 {
		goto n
	}
	*I(p.Add(a, u(e))) = 2
	aR = i(*B(p.Add(a, v(u(k))+153)))
	if aR != 0 {
		goto o
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aS = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aS
	aT = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aT
	ak = l3 + 64
	aU = Fn30018(m, aM, ak)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aU)
	aV = Fn30018(m, aN, ak)
	a = m.M
	al = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != al))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != al))
	*B(p.Add(a, v(u(e))+10)) = b(aV)
c:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	a1 = Fn30044(m, l0)
	a = m.M
	if base.B2i32(a1 == 2) == 0 {
		h = t
		goto a
	}
	if y == 1 {
		goto p
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if a2 != 1 {
		h = t
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if a3&1 == 0 {
		goto h
	}
	h = t
a:
	m.G0 = c + 224
	return h
m:
	aq = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aq))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aq))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == Q))
	a0 = base.B2i32(f == Q)
	*B(p.Add(a, v(u(e))+9)) = b(a0)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == Q {
		goto q
	}
	ar = 1
r:
	if aj == 2 {
		goto s
	}
	as = 1
t:
	*I(p.Add(a, u(e))) = as
	goto c
n:
	aY = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, u(e))) = aY
	aZ = Fn29628(m, g, P)
	a = m.M
	ao = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ao))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ao))
	*I(p.Add(a, v(u(e))+4)) = aZ
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ap))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ap))
	goto c
o:
	aW = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aW
	aX = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aX
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != am))
	an = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != an))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != an))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != am))
	goto c
q:
	ar = 3
	goto r
s:
	as = ar
	goto t
h:
	base.MemoryCopy(m, c+40, l2, i(160))
	a6 = *I(p.Add(a, u(k)))
	if u(a6) < 2 {
		goto u
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(R)
	if at&R != 0 {
		goto v
	}
	au = R
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = au
x:
	ag = base.B2i32(y != 1)
	aB = l3 + ag<<4
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(aB+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bN
	aC = 104
	s = l3 + ag*56
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(s+aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bO
	aG = 112
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(s+aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aG)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(s+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bR
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 0
	*I(p.Add(a, v(u(c))+128)) = 2
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 64, 8)))
	*J(p.Add(a, v(u(c))+40)) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+96)) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 8)))
	*J(p.Add(a, v(u(c))+160)) = bU
	if y != 1 {
		goto y
	}
	aD = c + 211
z:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	aE = 3
	*I(p.Add(a, v(u(c))+72)) = aE
	if bJ&1 != 0 {
		goto A
	}
	aF = 4
B:
	*I(p.Add(a, v(u(c))+56)) = aF
	Fn35744(m, l5, c+40)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto C
	}
	h = ag&at ^ 1
	goto a
p:
	a4 = i(*B(p.Add(a, v(u(e))+9)))
	if a4 != 1 {
		h = t
		goto a
	}
	a5 = i(*B(p.Add(a, v(u(e))+10)))
	if a5&1 != 0 {
		h = t
		goto a
	}
	goto h
u:
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bL
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = bM
	a7 = i(*B(p.Add(a, v(u(e))+11)))
	if a7 != 1 {
		goto D
	}
	av = c + 24
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a8 != 0 {
		goto E
	}
	a9 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, a9, l1+16)
	a = m.M
	ba = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ba)
E:
	bb = *I(p.Add(a, v(u(l1))+16))
	S = bb + -24
	T = *I(p.Add(a, v(u(l0))+8))
	U = 0
	bc = m.G0
	n = bc - 16
	m.G0 = n
	bd = Fn29296(m, T, z)
	a = m.M
	if bd != 0 {
		A = U
		goto d
	}
	be = Fn29296(m, T, S)
	a = m.M
	if be != 0 {
		A = U
		goto d
	}
	bf = Fn29296(m, z, S)
	a = m.M
	if bf != 0 {
		A = U
		goto d
	}
	bV = Fn30095(m, z, T, av)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bV
	bW = Fn30095(m, z, S, av)
	a = m.M
	*D(p.Add(a, u(n))) = bW
	bg = Fn30049(m, n+8, n)
	a = m.M
	A = bg
d:
	m.G0 = n + 16
	aw = c + 24
	C = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	bh = m.G0
	o = bh - 16
	m.G0 = o
	bi = Fn29296(m, W, C)
	a = m.M
	if bi != 0 {
		E = X
		goto e
	}
	bj = Fn29296(m, W, V)
	a = m.M
	if bj != 0 {
		E = X
		goto e
	}
	bk = Fn29296(m, C, V)
	a = m.M
	if bk != 0 {
		E = X
		goto e
	}
	bX = Fn30095(m, C, W, aw)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bX
	bY = Fn30095(m, C, V, aw)
	a = m.M
	*D(p.Add(a, u(o))) = bY
	bl = Fn30049(m, o+8, o)
	a = m.M
	E = bl
e:
	m.G0 = o + 16
	ax = c + 24
	F = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	bm = i(*B(p.Add(a, v(u(l1))+32)))
	if bm != 0 {
		goto F
	}
	bn = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bn, l1+16)
	a = m.M
	bo = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bo)
F:
	bp = *I(p.Add(a, v(u(l1))+16))
	Z = bp + -24
	aa = 0
	bq = m.G0
	q = bq - 16
	m.G0 = q
	br = Fn29296(m, Z, F)
	a = m.M
	if br != 0 {
		G = aa
		goto f
	}
	bs = Fn29296(m, Z, Y)
	a = m.M
	if bs != 0 {
		G = aa
		goto f
	}
	bt = Fn29296(m, F, Y)
	a = m.M
	if bt != 0 {
		G = aa
		goto f
	}
	bZ = Fn30095(m, F, Z, ax)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = bZ
	b0 = Fn30095(m, F, Y, ax)
	a = m.M
	*D(p.Add(a, u(q))) = b0
	bu = Fn30049(m, q+8, q)
	a = m.M
	G = bu
f:
	m.G0 = q + 16
	L = E
	ad = G
	ae = A
G:
	x = c + 16
	if ae != 0 {
		goto i
	}
	if L != ad {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
b:
	bA = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bA
	bB = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bB
	*I(p.Add(a, v(u(c))+12)) = 0
	l = c + 40
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(af+-1) < 2 {
		goto H
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(bC+-1) {
		goto I
	}
H:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = bD
I:
	bE = base.B2i32(af != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(bE)
	if af != 3 {
		goto J
	}
	*I(p.Add(a, v(u(l))+32)) = 4
J:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch bF + -2 {
	case 0:
		goto K
	case 1:
		az = 4
		goto j
	default:
	}
L:
	bG = *I(p.Add(a, v(u(c))+72))
	aA = 4
	bH = *I(p.Add(a, v(u(c))+136))
	bI = base.B2i32(bG == aA) & base.B2i32(bH == aA)
	*B(p.Add(a, v(u(c))+132)) = b(bI)
	goto x
v:
	au = 4
	goto w
D:
	H = 0
	ay = c + 24
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, v(u(l0))+8))
	bv = m.G0
	r = bv - 16
	m.G0 = r
	bw = Fn29296(m, ac, K)
	a = m.M
	if bw != 0 {
		w = H
		goto g
	}
	bx = Fn29296(m, ac, ab)
	a = m.M
	if bx != 0 {
		w = H
		goto g
	}
	by = Fn29296(m, K, ab)
	a = m.M
	if by != 0 {
		w = H
		goto g
	}
	b1 = Fn30095(m, K, ac, ay)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b1
	b2 = Fn30095(m, K, ab, ay)
	a = m.M
	*D(p.Add(a, u(r))) = b2
	bz = Fn30049(m, r+8, r)
	a = m.M
	w = bz
g:
	m.G0 = r + 16
	L = w
	ad = H
	ae = w
	goto G
i:
	if ad*L == -1 {
		goto M
	}
	if ae == -1 {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
M:
	if L == -1 {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
j:
	*I(p.Add(a, v(u(l))+96)) = az
	goto L
K:
	az = 1
	goto j
y:
	aD = c + 223
	goto z
A:
	aF = aE
	goto B
C:
	return 0
}
func Fn38397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, aI, c, y, ai, aJ, aK, aL, aM, t, e, aN, aO, k, aj, O i
	var P, g, f, aP, aQ, aR, aS, aT, aU, ak, aV, aW, al, aX, aY, am i
	var an, aZ, a0, ao, ap, aq, Q, a1, ar, as, at, a2, a3, a4, a5, a6 i
	var a7, R, au, a8, av, z, a9, ba, bb, bc, S, T, U, bd, n, be i
	var bf, bg, bh, A, aw, ax, C, V, W, X, bi, o, bj, bk, bl, bm i
	var E, ay, F, Y, bn, bo, bp, bq, Z, aa, br, q, bs, bt, bu, bv i
	var G, H, az, aA, K, ab, ac, bw, r, bx, by, bz, bA, w, L, ad i
	var ae, x, bB, bC, l, af, bD, bE, bF, bG, aB, bH, aC, bI, bJ, ag i
	var aD, s, aE, aF, bK, aG, aH, bL, bM, h i
	var ah, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW j
	var bX, bY, bZ, b0, b1, b2, b3, b4 d
	_ = bL
	N = 0
	aI = m.G0
	c = aI - 224
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if y == N {
		h = N
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 1))))
	if aJ != 1 {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aL = *I(p.Add(a, v(u(ai))+56))
	if aK == aL {
		goto l
	}
k:
	aM = Fn30044(m, l0)
	a = m.M
	if base.B2i32(aM == 2) == 0 {
		h = N
		goto a
	}
l:
	t = 0
	e = c + 200
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aj = Fn30044(m, l0)
	a = m.M
	O = base.B2i32(aj == 2)
	P = 0
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ah
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	aP = *I(p.Add(a, v(u(k))+164))
	aQ = *I(p.Add(a, v(u(k))+168))
	if aP|aQ != 0 {
		goto m
	}
	aR = *I(p.Add(a, u(k)))
	if aR != 2 {
		goto n
	}
	*I(p.Add(a, u(e))) = 2
	aS = i(*B(p.Add(a, v(u(k))+153)))
	if aS != 0 {
		goto o
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aT = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aT
	aU = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aU
	ak = l3 + 64
	aV = Fn30018(m, aN, ak)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aV)
	aW = Fn30018(m, aO, ak)
	a = m.M
	al = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != al))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != al))
	*B(p.Add(a, v(u(e))+10)) = b(aW)
c:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	a2 = Fn30044(m, l0)
	a = m.M
	if base.B2i32(a2 == 2) == 0 {
		h = t
		goto a
	}
	if y == 1 {
		goto p
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if a3 != 1 {
		h = t
		goto a
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if a4&1 == 0 {
		goto h
	}
	h = t
a:
	m.G0 = c + 224
	return h
m:
	aq = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aq))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aq))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == Q))
	a1 = base.B2i32(f == Q)
	*B(p.Add(a, v(u(e))+9)) = b(a1)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == Q {
		goto q
	}
	ar = 1
r:
	if aj == 2 {
		goto s
	}
	as = 1
t:
	*I(p.Add(a, u(e))) = as
	goto c
n:
	aZ = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, u(e))) = aZ
	a0 = Fn29628(m, g, P)
	a = m.M
	ao = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ao))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ao))
	*I(p.Add(a, v(u(e))+4)) = a0
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ap))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ap))
	goto c
o:
	aX = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aX
	aY = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aY
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != am))
	an = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != an))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != an))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != am))
	goto c
q:
	ar = 3
	goto r
s:
	as = ar
	goto t
h:
	base.MemoryCopy(m, c+32, l2, i(168))
	a7 = *I(p.Add(a, u(k)))
	if u(a7) < 2 {
		goto u
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(R)
	if at&R != 0 {
		goto v
	}
	au = R
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = au
x:
	ag = base.B2i32(y != 1)
	aD = l3 + ag<<4
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(aD+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bP
	s = l3 + ag*56
	aE = 104
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(s+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bT
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = 2
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 64, 8)))
	*J(p.Add(a, v(u(c))+32)) = bU
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+88)) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 8)))
	*J(p.Add(a, v(u(c))+152)) = bW
	if y != 1 {
		goto y
	}
	aF = c + 211
z:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	aG = 3
	*I(p.Add(a, v(u(c))+64)) = aG
	if bK&1 != 0 {
		goto A
	}
	aH = 4
B:
	*I(p.Add(a, v(u(c))+48)) = aH
	bL = Fn38401(m, l5, c+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto C
	}
	h = ag&at ^ 1
	goto a
p:
	a5 = i(*B(p.Add(a, v(u(e))+9)))
	if a5 != 1 {
		h = t
		goto a
	}
	a6 = i(*B(p.Add(a, v(u(e))+10)))
	if a6&1 != 0 {
		h = t
		goto a
	}
	goto h
u:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bO
	a8 = i(*B(p.Add(a, v(u(e))+11)))
	if a8 != 1 {
		goto D
	}
	av = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a9 != 0 {
		goto E
	}
	ba = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, ba, l1+16)
	a = m.M
	bb = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bb)
E:
	bc = *I(p.Add(a, v(u(l1))+16))
	S = bc + -24
	T = *I(p.Add(a, v(u(l0))+8))
	U = 0
	bd = m.G0
	n = bd - 16
	m.G0 = n
	be = Fn29296(m, T, z)
	a = m.M
	if be != 0 {
		A = U
		goto d
	}
	bf = Fn29296(m, T, S)
	a = m.M
	if bf != 0 {
		A = U
		goto d
	}
	bg = Fn29296(m, z, S)
	a = m.M
	if bg != 0 {
		A = U
		goto d
	}
	bX = Fn30095(m, z, T, av)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bX
	bY = Fn30095(m, z, S, av)
	a = m.M
	*D(p.Add(a, u(n))) = bY
	bh = Fn30049(m, n+8, n)
	a = m.M
	A = bh
d:
	m.G0 = n + 16
	aw = 16
	ax = c + aw
	C = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	bi = m.G0
	o = bi - aw
	m.G0 = o
	bj = Fn29296(m, W, C)
	a = m.M
	if bj != 0 {
		E = X
		goto e
	}
	bk = Fn29296(m, W, V)
	a = m.M
	if bk != 0 {
		E = X
		goto e
	}
	bl = Fn29296(m, C, V)
	a = m.M
	if bl != 0 {
		E = X
		goto e
	}
	bZ = Fn30095(m, C, W, ax)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bZ
	b0 = Fn30095(m, C, V, ax)
	a = m.M
	*D(p.Add(a, u(o))) = b0
	bm = Fn30049(m, o+8, o)
	a = m.M
	E = bm
e:
	m.G0 = o + 16
	ay = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	bn = i(*B(p.Add(a, v(u(l1))+32)))
	if bn != 0 {
		goto F
	}
	bo = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bo, l1+16)
	a = m.M
	bp = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bp)
F:
	bq = *I(p.Add(a, v(u(l1))+16))
	Z = bq + -24
	aa = 0
	br = m.G0
	q = br - 16
	m.G0 = q
	bs = Fn29296(m, Z, F)
	a = m.M
	if bs != 0 {
		G = aa
		goto f
	}
	bt = Fn29296(m, Z, Y)
	a = m.M
	if bt != 0 {
		G = aa
		goto f
	}
	bu = Fn29296(m, F, Y)
	a = m.M
	if bu != 0 {
		G = aa
		goto f
	}
	b1 = Fn30095(m, F, Z, ay)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b1
	b2 = Fn30095(m, F, Y, ay)
	a = m.M
	*D(p.Add(a, u(q))) = b2
	bv = Fn30049(m, q+8, q)
	a = m.M
	G = bv
f:
	m.G0 = q + 16
	L = E
	ad = G
	ae = A
G:
	x = c + 8
	if ae != 0 {
		goto i
	}
	if L != ad {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
b:
	bB = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = bB
	bC = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = bC
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(af+-1) < 2 {
		goto H
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(bD+-1) {
		goto I
	}
H:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = bE
I:
	bF = base.B2i32(af != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(bF)
	if af != 3 {
		goto J
	}
	*I(p.Add(a, v(u(l))+32)) = 4
J:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch bG + -2 {
	case 0:
		goto K
	case 1:
		aB = 4
		goto j
	default:
	}
L:
	bH = *I(p.Add(a, v(u(c))+64))
	aC = 4
	bI = *I(p.Add(a, v(u(c))+128))
	bJ = base.B2i32(bH == aC) & base.B2i32(bI == aC)
	*B(p.Add(a, v(u(c))+124)) = b(bJ)
	goto x
v:
	au = 4
	goto w
D:
	H = 0
	az = 16
	aA = c + az
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, v(u(l0))+8))
	bw = m.G0
	r = bw - az
	m.G0 = r
	bx = Fn29296(m, ac, K)
	a = m.M
	if bx != 0 {
		w = H
		goto g
	}
	by = Fn29296(m, ac, ab)
	a = m.M
	if by != 0 {
		w = H
		goto g
	}
	bz = Fn29296(m, K, ab)
	a = m.M
	if bz != 0 {
		w = H
		goto g
	}
	b3 = Fn30095(m, K, ac, aA)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b3
	b4 = Fn30095(m, K, ab, aA)
	a = m.M
	*D(p.Add(a, u(r))) = b4
	bA = Fn30049(m, r+8, r)
	a = m.M
	w = bA
g:
	m.G0 = r + 16
	L = w
	ad = H
	ae = w
	goto G
i:
	if ad*L == -1 {
		goto M
	}
	if ae == -1 {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
M:
	if L == -1 {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
j:
	*I(p.Add(a, v(u(l))+96)) = aB
	goto L
K:
	aB = 1
	goto j
y:
	aF = c + 223
	goto z
A:
	aH = aG
	goto B
C:
	return 0
}
func Fn38928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, aI, c, y, ai, aJ, aK, aL, aM, t, e, aN, aO, k, aj, O i
	var P, g, f, aP, aQ, aR, aS, aT, aU, ak, aV, aW, al, aX, aY, am i
	var an, aZ, a0, ao, ap, aq, Q, a1, ar, as, at, a2, a3, a4, a5, a6 i
	var a7, R, au, a8, av, z, a9, ba, bb, bc, S, T, U, bd, n, be i
	var bf, bg, bh, A, aw, ax, C, V, W, X, bi, o, bj, bk, bl, bm i
	var E, ay, F, Y, bn, bo, bp, bq, Z, aa, br, q, bs, bt, bu, bv i
	var G, H, az, aA, K, ab, ac, bw, r, bx, by, bz, bA, w, L, ad i
	var ae, x, bB, bC, l, af, bD, bE, bF, bG, aB, bH, aC, bI, bJ, ag i
	var aD, s, aE, aF, bK, aG, aH, bL, bM, h i
	var ah, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW j
	var bX, bY, bZ, b0, b1, b2, b3, b4 d
	_ = bL
	N = 0
	aI = m.G0
	c = aI - 224
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if y == N {
		h = N
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 1))))
	if aJ != 1 {
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aL = *I(p.Add(a, v(u(ai))+56))
	if aK == aL {
		goto l
	}
k:
	aM = Fn30044(m, l0)
	a = m.M
	if base.B2i32(aM == 2) == 0 {
		h = N
		goto a
	}
l:
	t = 0
	e = c + 200
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aj = Fn30044(m, l0)
	a = m.M
	O = base.B2i32(aj == 2)
	P = 0
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ah
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	aP = *I(p.Add(a, v(u(k))+164))
	aQ = *I(p.Add(a, v(u(k))+168))
	if aP|aQ != 0 {
		goto m
	}
	aR = *I(p.Add(a, u(k)))
	if aR != 2 {
		goto n
	}
	*I(p.Add(a, u(e))) = 2
	aS = i(*B(p.Add(a, v(u(k))+153)))
	if aS != 0 {
		goto o
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aT = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aT
	aU = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aU
	ak = l3 + 64
	aV = Fn30018(m, aN, ak)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aV)
	aW = Fn30018(m, aO, ak)
	a = m.M
	al = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != al))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != al))
	*B(p.Add(a, v(u(e))+10)) = b(aW)
c:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	a2 = Fn30044(m, l0)
	a = m.M
	if base.B2i32(a2 == 2) == 0 {
		h = t
		goto a
	}
	if y == 1 {
		goto p
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if a3 != 1 {
		h = t
		goto a
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if a4&1 == 0 {
		goto h
	}
	h = t
a:
	m.G0 = c + 224
	return h
m:
	aq = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aq))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aq))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == Q))
	a1 = base.B2i32(f == Q)
	*B(p.Add(a, v(u(e))+9)) = b(a1)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == Q {
		goto q
	}
	ar = 1
r:
	if aj == 2 {
		goto s
	}
	as = 1
t:
	*I(p.Add(a, u(e))) = as
	goto c
n:
	aZ = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, u(e))) = aZ
	a0 = Fn29628(m, g, P)
	a = m.M
	ao = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ao))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ao))
	*I(p.Add(a, v(u(e))+4)) = a0
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ap))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ap))
	goto c
o:
	aX = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aX
	aY = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aY
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != am))
	an = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != an))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != an))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != am))
	goto c
q:
	ar = 3
	goto r
s:
	as = ar
	goto t
h:
	base.MemoryCopy(m, c+32, l2, i(168))
	a7 = *I(p.Add(a, u(k)))
	if u(a7) < 2 {
		goto u
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(R)
	if at&R != 0 {
		goto v
	}
	au = R
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = au
x:
	ag = base.B2i32(y != 1)
	aD = l3 + ag<<4
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(aD+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bP
	s = l3 + ag*56
	aE = 104
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(s+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bS
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bT
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = 2
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 64, 8)))
	*J(p.Add(a, v(u(c))+32)) = bU
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+88)) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 8)))
	*J(p.Add(a, v(u(c))+152)) = bW
	if y != 1 {
		goto y
	}
	aF = c + 211
z:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	aG = 3
	*I(p.Add(a, v(u(c))+64)) = aG
	if bK&1 != 0 {
		goto A
	}
	aH = 4
B:
	*I(p.Add(a, v(u(c))+48)) = aH
	bL = Fn38931(m, l5, c+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto C
	}
	h = ag&at ^ 1
	goto a
p:
	a5 = i(*B(p.Add(a, v(u(e))+9)))
	if a5 != 1 {
		h = t
		goto a
	}
	a6 = i(*B(p.Add(a, v(u(e))+10)))
	if a6&1 != 0 {
		h = t
		goto a
	}
	goto h
u:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bO
	a8 = i(*B(p.Add(a, v(u(e))+11)))
	if a8 != 1 {
		goto D
	}
	av = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a9 != 0 {
		goto E
	}
	ba = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, ba, l1+16)
	a = m.M
	bb = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bb)
E:
	bc = *I(p.Add(a, v(u(l1))+16))
	S = bc + -24
	T = *I(p.Add(a, v(u(l0))+8))
	U = 0
	bd = m.G0
	n = bd - 16
	m.G0 = n
	be = Fn29296(m, T, z)
	a = m.M
	if be != 0 {
		A = U
		goto d
	}
	bf = Fn29296(m, T, S)
	a = m.M
	if bf != 0 {
		A = U
		goto d
	}
	bg = Fn29296(m, z, S)
	a = m.M
	if bg != 0 {
		A = U
		goto d
	}
	bX = Fn30095(m, z, T, av)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bX
	bY = Fn30095(m, z, S, av)
	a = m.M
	*D(p.Add(a, u(n))) = bY
	bh = Fn30049(m, n+8, n)
	a = m.M
	A = bh
d:
	m.G0 = n + 16
	aw = 16
	ax = c + aw
	C = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	bi = m.G0
	o = bi - aw
	m.G0 = o
	bj = Fn29296(m, W, C)
	a = m.M
	if bj != 0 {
		E = X
		goto e
	}
	bk = Fn29296(m, W, V)
	a = m.M
	if bk != 0 {
		E = X
		goto e
	}
	bl = Fn29296(m, C, V)
	a = m.M
	if bl != 0 {
		E = X
		goto e
	}
	bZ = Fn30095(m, C, W, ax)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bZ
	b0 = Fn30095(m, C, V, ax)
	a = m.M
	*D(p.Add(a, u(o))) = b0
	bm = Fn30049(m, o+8, o)
	a = m.M
	E = bm
e:
	m.G0 = o + 16
	ay = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	bn = i(*B(p.Add(a, v(u(l1))+32)))
	if bn != 0 {
		goto F
	}
	bo = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bo, l1+16)
	a = m.M
	bp = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bp)
F:
	bq = *I(p.Add(a, v(u(l1))+16))
	Z = bq + -24
	aa = 0
	br = m.G0
	q = br - 16
	m.G0 = q
	bs = Fn29296(m, Z, F)
	a = m.M
	if bs != 0 {
		G = aa
		goto f
	}
	bt = Fn29296(m, Z, Y)
	a = m.M
	if bt != 0 {
		G = aa
		goto f
	}
	bu = Fn29296(m, F, Y)
	a = m.M
	if bu != 0 {
		G = aa
		goto f
	}
	b1 = Fn30095(m, F, Z, ay)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b1
	b2 = Fn30095(m, F, Y, ay)
	a = m.M
	*D(p.Add(a, u(q))) = b2
	bv = Fn30049(m, q+8, q)
	a = m.M
	G = bv
f:
	m.G0 = q + 16
	L = E
	ad = G
	ae = A
G:
	x = c + 8
	if ae != 0 {
		goto i
	}
	if L != ad {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
b:
	bB = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = bB
	bC = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = bC
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(af+-1) < 2 {
		goto H
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(bD+-1) {
		goto I
	}
H:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = bE
I:
	bF = base.B2i32(af != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(bF)
	if af != 3 {
		goto J
	}
	*I(p.Add(a, v(u(l))+32)) = 4
J:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch bG + -2 {
	case 0:
		goto K
	case 1:
		aB = 4
		goto j
	default:
	}
L:
	bH = *I(p.Add(a, v(u(c))+64))
	aC = 4
	bI = *I(p.Add(a, v(u(c))+128))
	bJ = base.B2i32(bH == aC) & base.B2i32(bI == aC)
	*B(p.Add(a, v(u(c))+124)) = b(bJ)
	goto x
v:
	au = 4
	goto w
D:
	H = 0
	az = 16
	aA = c + az
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, v(u(l0))+8))
	bw = m.G0
	r = bw - az
	m.G0 = r
	bx = Fn29296(m, ac, K)
	a = m.M
	if bx != 0 {
		w = H
		goto g
	}
	by = Fn29296(m, ac, ab)
	a = m.M
	if by != 0 {
		w = H
		goto g
	}
	bz = Fn29296(m, K, ab)
	a = m.M
	if bz != 0 {
		w = H
		goto g
	}
	b3 = Fn30095(m, K, ac, aA)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b3
	b4 = Fn30095(m, K, ab, aA)
	a = m.M
	*D(p.Add(a, u(r))) = b4
	bA = Fn30049(m, r+8, r)
	a = m.M
	w = bA
g:
	m.G0 = r + 16
	L = w
	ad = H
	ae = w
	goto G
i:
	if ad*L == -1 {
		goto M
	}
	if ae == -1 {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
M:
	if L == -1 {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
j:
	*I(p.Add(a, v(u(l))+96)) = aB
	goto L
K:
	aB = 1
	goto j
y:
	aF = c + 223
	goto z
A:
	aH = aG
	goto B
C:
	return 0
}
func Fn39054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, aH, c, y, ai, aI, aJ, aK, aL, t, e, aM, aN, k, aj, O i
	var P, g, f, aO, aP, aQ, aR, aS, aT, ak, aU, aV, al, aW, aX, am i
	var an, aY, aZ, ao, ap, aq, Q, a0, ar, as, at, a1, a2, a3, a4, a5 i
	var a6, R, au, a7, av, z, a8, a9, ba, bb, S, T, U, bc, n, bd i
	var be, bf, bg, A, aw, C, V, W, X, bh, o, bi, bj, bk, bl, E i
	var ax, F, Y, bm, bn, bo, bp, Z, aa, bq, q, br, bs, bt, bu, G i
	var H, ay, K, ab, ac, bv, r, bw, bx, by, bz, w, L, ad, ae, x i
	var bA, bB, l, af, bC, bD, bE, bF, az, bG, aA, bH, bI, ag, aB, aC i
	var s, aD, bJ, aE, aF, bK, bL, h, aG i
	var ah, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV j
	var bW, bX, bY, bZ, b0, b1, b2, b3 d
	_ = bK
	N = 0
	aH = m.G0
	c = aH - 224
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if y == N {
		h = N
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 1))))
	if aI != 1 {
		goto k
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aK = *I(p.Add(a, v(u(ai))+56))
	if aJ == aK {
		goto l
	}
k:
	aL = Fn30044(m, l0)
	a = m.M
	if base.B2i32(aL == 2) == 0 {
		h = N
		goto a
	}
l:
	t = 0
	e = c + 200
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aj = Fn30044(m, l0)
	a = m.M
	O = base.B2i32(aj == 2)
	P = 0
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = ah
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	aO = *I(p.Add(a, v(u(k))+164))
	aP = *I(p.Add(a, v(u(k))+168))
	if aO|aP != 0 {
		goto m
	}
	aQ = *I(p.Add(a, u(k)))
	if aQ != 2 {
		goto n
	}
	*I(p.Add(a, u(e))) = 2
	aR = i(*B(p.Add(a, v(u(k))+153)))
	if aR != 0 {
		goto o
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	aS = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aS
	aT = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aT
	ak = l3 + 64
	aU = Fn30018(m, aM, ak)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(aU)
	aV = Fn30018(m, aN, ak)
	a = m.M
	al = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != al))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != al))
	*B(p.Add(a, v(u(e))+10)) = b(aV)
c:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	a1 = Fn30044(m, l0)
	a = m.M
	if base.B2i32(a1 == 2) == 0 {
		h = t
		goto a
	}
	if y == 1 {
		goto p
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if a2 != 1 {
		h = t
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if a3&1 == 0 {
		goto h
	}
	h = t
a:
	m.G0 = c + 224
	return h
m:
	aq = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aq))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aq))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == Q))
	a0 = base.B2i32(f == Q)
	*B(p.Add(a, v(u(e))+9)) = b(a0)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == Q {
		goto q
	}
	ar = 1
r:
	if aj == 2 {
		goto s
	}
	as = 1
t:
	*I(p.Add(a, u(e))) = as
	goto c
n:
	aY = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, u(e))) = aY
	aZ = Fn29628(m, g, P)
	a = m.M
	ao = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ao))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ao))
	*I(p.Add(a, v(u(e))+4)) = aZ
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ap))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ap))
	goto c
o:
	aW = Fn29628(m, g, P)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = aW
	aX = Fn29628(m, f, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = aX
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != am))
	an = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != an))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != an))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != am))
	goto c
q:
	ar = 3
	goto r
s:
	as = ar
	goto t
h:
	base.MemoryCopy(m, c+40, l2, i(160))
	a6 = *I(p.Add(a, u(k)))
	if u(a6) < 2 {
		goto u
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(R)
	if at&R != 0 {
		goto v
	}
	au = R
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = au
x:
	ag = base.B2i32(y != 1)
	aB = l3 + ag<<4
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(aB+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = bO
	aC = 104
	s = l3 + ag*56
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(s+aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 8))) = bP
	aG = 112
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(s+aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aG)), 0, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 0
	*I(p.Add(a, v(u(c))+128)) = 2
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 64, 8)))
	*J(p.Add(a, v(u(c))+40)) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	*J(p.Add(a, v(u(c))+96)) = bU
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 8)))
	*J(p.Add(a, v(u(c))+160)) = bV
	if y != 1 {
		goto y
	}
	aD = c + 211
z:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	aE = 3
	*I(p.Add(a, v(u(c))+72)) = aE
	if bJ&1 != 0 {
		goto A
	}
	aF = 4
B:
	*I(p.Add(a, v(u(c))+56)) = aF
	bK = Fn30000(m, l5, c+40)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto C
	}
	h = ag&at ^ 1
	goto a
p:
	a4 = i(*B(p.Add(a, v(u(e))+9)))
	if a4 != 1 {
		h = t
		goto a
	}
	a5 = i(*B(p.Add(a, v(u(e))+10)))
	if a5&1 != 0 {
		h = t
		goto a
	}
	goto h
u:
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = bM
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = bN
	a7 = i(*B(p.Add(a, v(u(e))+11)))
	if a7 != 1 {
		goto D
	}
	av = c + 24
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if a8 != 0 {
		goto E
	}
	a9 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, a9, l1+16)
	a = m.M
	ba = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ba)
E:
	bb = *I(p.Add(a, v(u(l1))+16))
	S = bb + -24
	T = *I(p.Add(a, v(u(l0))+8))
	U = 0
	bc = m.G0
	n = bc - 16
	m.G0 = n
	bd = Fn29296(m, T, z)
	a = m.M
	if bd != 0 {
		A = U
		goto d
	}
	be = Fn29296(m, T, S)
	a = m.M
	if be != 0 {
		A = U
		goto d
	}
	bf = Fn29296(m, z, S)
	a = m.M
	if bf != 0 {
		A = U
		goto d
	}
	bW = Fn30095(m, z, T, av)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bW
	bX = Fn30095(m, z, S, av)
	a = m.M
	*D(p.Add(a, u(n))) = bX
	bg = Fn30049(m, n+8, n)
	a = m.M
	A = bg
d:
	m.G0 = n + 16
	aw = c + 24
	C = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, v(u(l0))+8))
	X = 0
	bh = m.G0
	o = bh - 16
	m.G0 = o
	bi = Fn29296(m, W, C)
	a = m.M
	if bi != 0 {
		E = X
		goto e
	}
	bj = Fn29296(m, W, V)
	a = m.M
	if bj != 0 {
		E = X
		goto e
	}
	bk = Fn29296(m, C, V)
	a = m.M
	if bk != 0 {
		E = X
		goto e
	}
	bY = Fn30095(m, C, W, aw)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bY
	bZ = Fn30095(m, C, V, aw)
	a = m.M
	*D(p.Add(a, u(o))) = bZ
	bl = Fn30049(m, o+8, o)
	a = m.M
	E = bl
e:
	m.G0 = o + 16
	ax = c + 24
	F = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	bm = i(*B(p.Add(a, v(u(l1))+32)))
	if bm != 0 {
		goto F
	}
	bn = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bn, l1+16)
	a = m.M
	bo = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bo)
F:
	bp = *I(p.Add(a, v(u(l1))+16))
	Z = bp + -24
	aa = 0
	bq = m.G0
	q = bq - 16
	m.G0 = q
	br = Fn29296(m, Z, F)
	a = m.M
	if br != 0 {
		G = aa
		goto f
	}
	bs = Fn29296(m, Z, Y)
	a = m.M
	if bs != 0 {
		G = aa
		goto f
	}
	bt = Fn29296(m, F, Y)
	a = m.M
	if bt != 0 {
		G = aa
		goto f
	}
	b0 = Fn30095(m, F, Z, ax)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b0
	b1 = Fn30095(m, F, Y, ax)
	a = m.M
	*D(p.Add(a, u(q))) = b1
	bu = Fn30049(m, q+8, q)
	a = m.M
	G = bu
f:
	m.G0 = q + 16
	L = E
	ad = G
	ae = A
G:
	x = c + 16
	if ae != 0 {
		goto i
	}
	if L != ad {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
b:
	bA = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bA
	bB = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bB
	*I(p.Add(a, v(u(c))+12)) = 0
	l = c + 40
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(af+-1) < 2 {
		goto H
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(bC+-1) {
		goto I
	}
H:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = bD
I:
	bE = base.B2i32(af != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(bE)
	if af != 3 {
		goto J
	}
	*I(p.Add(a, v(u(l))+32)) = 4
J:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch bF + -2 {
	case 0:
		goto K
	case 1:
		az = 4
		goto j
	default:
	}
L:
	bG = *I(p.Add(a, v(u(c))+72))
	aA = 4
	bH = *I(p.Add(a, v(u(c))+136))
	bI = base.B2i32(bG == aA) & base.B2i32(bH == aA)
	*B(p.Add(a, v(u(c))+132)) = b(bI)
	goto x
v:
	au = 4
	goto w
D:
	H = 0
	ay = c + 24
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, v(u(l0))+8))
	bv = m.G0
	r = bv - 16
	m.G0 = r
	bw = Fn29296(m, ac, K)
	a = m.M
	if bw != 0 {
		w = H
		goto g
	}
	bx = Fn29296(m, ac, ab)
	a = m.M
	if bx != 0 {
		w = H
		goto g
	}
	by = Fn29296(m, K, ab)
	a = m.M
	if by != 0 {
		w = H
		goto g
	}
	b2 = Fn30095(m, K, ac, ay)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b2
	b3 = Fn30095(m, K, ab, ay)
	a = m.M
	*D(p.Add(a, u(r))) = b3
	bz = Fn30049(m, r+8, r)
	a = m.M
	w = bz
g:
	m.G0 = r + 16
	L = w
	ad = H
	ae = w
	goto G
i:
	if ad*L == -1 {
		goto M
	}
	if ae == -1 {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
M:
	if L == -1 {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto b
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto b
j:
	*I(p.Add(a, v(u(l))+96)) = az
	goto L
K:
	az = 1
	goto j
y:
	aD = c + 223
	goto z
A:
	aF = aE
	goto B
C:
	return 0
}
func Fn43006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, g, e, ad, d, K, ae, k, af, L, w, n, o, ag, x, ah i
	var ai, r, c, aj, y, N, O, ak, P, al, Q, R, S, am, an, z i
	var T, A, ao, ap, U, aq, ar, h, as, l, s, V, W, C, at, X i
	var t, Y, au, D, av, aw, E, G, H, ax, ay, Z i
	var az, q, aA j
	var aa, ab f
	_, _ = ap, ay
	ac = m.G0
	g = ac - 16
	m.G0 = g
	e = Fn43008(m, l0+24, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 0 {
		goto i
	}
	r = 0
b:
	c = Fn52206(m, 56, 1040)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	y = 0
	*I(p.Add(a, u(c))) = y
	N = 16
	O = l1 + 8
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 4))) = ak
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = az
	q = 0
	*J(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(O))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l0 + N
	aa = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(P)
	al = *I(p.Add(a, v(u(l0))+20))
	ab = base.F32_convert_i32_u(al + P)
	if d == y {
		goto k
	}
	if base.F32_lt(base.F32_mul(aa, base.F32_convert_i32_u(d)), ab) == 0 {
		l = d
		s = r
		goto c
	}
k:
	Q = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	R = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ab, aa)))
	if u(R) < u(Q) {
		goto l
	}
	S = R
m:
	Fn43004(m, l0, S)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
	h = *I(p.Add(a, v(u(l0))+4))
	if h&(h+-1) != 0 {
		goto o
	}
	l = h
	s = (h + -1) & e
c:
	V = *I(p.Add(a, u(l0)))
	W = V + s<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if C != 0 {
		goto p
	}
	at = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(c))) = at
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, u(W))) = l0 + 12
	X = *I(p.Add(a, u(c)))
	if X == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = l + -1
	if l&Y != 0 {
		goto q
	}
	D = t & Y
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(V+D<<2)), 0, 4))) = c
d:
	aw = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aw + 1
	E = 0
	*I(p.Add(a, v(u(g))+4)) = E
	G = g + 4
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(G))) = E
	if H == E {
		goto r
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 1))))
	if ax != 1 {
		goto s
	}
	ay = Fn43015(m, H+8)
	a = m.M
s:
	Fn9058(m, H)
	a = m.M
r:
	Z = c
t:
	m.G0 = g + 16
	return Z + 24
a:
	return 0
i:
	K = base.I32_popcnt(d)
	if 1 < u(K) {
		goto u
	}
	k = (d + -1) & e
f:
	af = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(af+k<<2)), 0, 4)))
	if L == 0 {
		r = k
		goto b
	}
	w = L
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == 0 {
		r = k
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto v
	}
	if 1 < u(K) {
		goto w
	}
	x = o & (d + -1)
h:
	if x == k {
		w = n
		goto g
	}
	r = k
	goto b
u:
	if u(e) < u(d) {
		k = e
		goto f
	}
	ae = base.I32_rem_u_s(e, d)
	k = ae
	goto f
v:
	ah = Fn43009(m, l0+36, n+8, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		w = n
		goto g
	}
	Z = n
	goto t
w:
	if u(o) < u(d) {
		x = o
		goto h
	}
	ag = base.I32_rem_u_s(o, d)
	x = ag
	goto h
j:
	U = Fn9036(m, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 9706628
	Fn9040(m, U, 9706744, 3542)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	an = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	z = g + 4
	T = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = T
	if A == T {
		goto x
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 1))))
	if ao != 1 {
		goto y
	}
	ap = Fn43015(m, A+8)
	a = m.M
y:
	Fn9058(m, A)
	a = m.M
x:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
l:
	S = Q
	goto m
o:
	if !(u(h) <= u(e)) {
		l = h
		s = e
		goto c
	}
	as = base.I32_rem_u_s(e, h)
	l = h
	s = as
	goto c
p:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(c))) = av
	*I(p.Add(a, u(C))) = c
	goto d
q:
	if u(t) < u(l) {
		D = t
		goto e
	}
	au = base.I32_rem_u_s(t, l)
	D = au
	goto e
}
func Fn43733(m *base.Module, l0 int32, l1 int32) int32 {
	var x u
	a := m.M
	var y, am, c, an, ao, ap, aq, ar, as, at, z, A, n, N, C, au i
	var O, av, P, Q, aw, ax, R, ay, az, aA, o, aB, S, aC, aD, T i
	var q, aE, aF, aG, aH, aI, aJ, W, aK, X, aL, aM, aN, aO, aP, aQ i
	var aR, Y, aS, r, h, aT, Z, D, aa, E, aU, aV, ab, aW, ac, e i
	var aX, aY, ad, aZ, a0, a1, s, a2, ae, d, l, a3, a4, f, af, g i
	var a5, ag, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ah i
	var bj, bk, bl, bm, bn, t, w, bo, ai, bp, bq, br, bs, bt, F, bu i
	var bv, bw, G, H, bx, by, K, L, bz, aj, bA, bB, bC, bD i
	var bE, bF, bG, ak, al, bH, bI, bJ, bK, bL, bM, bN, bO, bP j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = az, aD, aJ, aL, aV, a0, a7, bi, bq, bv, by, bB, bC, bD, bP
	y = 0
	am = m.G0
	c = am - 2256
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9692, 4)))
	ao = Fn43734(m, l0, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto g
	}
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+384)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 1756, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 52, 4)))
	z = 13122
	A = 0
	n = -40
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[2]))), 0, 4)))
	if z < C {
		goto c
	}
	if N+C <= z {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	O = 2
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+(z-C)<<(uint(O)%32)+A<<(uint(O)%32))), 0, 4)))
	Q = av
i:
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 410620
	R = 1
	m.T0[ax].(func(*base.Module, i, i, i, i, i))(m, l1, R, 13122, Q, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bE = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8)))))
	az = Fn43735(m, l0, l1, bE)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = R
b:
	w = l0 + 956
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if bo&15 != 0 {
		goto j
	}
	ai = 0
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if bp == ai {
		goto k
	}
j:
	bq = Fn9547(m, w, 0)
	a = m.M
k:
	br = *I(p.Add(a, v(u(l1))+v(k[12])))
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 7092, 1))) = b(bs)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 8)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8))), v(bN))
	F = l0 + 1012
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if bu != 0 {
		goto l
	}
	bv = Fn9521(m, F, -1)
	a = m.M
m:
	K = *I(p.Add(a, v(u(l1))+v(k[12])))
	L = K + 6992
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+i(k[13]))), 0, 1))))
	if bz&15 != 0 {
		goto n
	}
	aj = 0
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4))), base.Ui32(aj), base.Ui32(i(10))))
	if bA == aj {
		goto o
	}
n:
	bB = Fn9547(m, L, 0)
	a = m.M
o:
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 8)))
	bP = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, K, i(6952), 8))), base.Ui64(bO)))
	*J(p.Add(a, v(u(l0))+1072)) = 0
	bC = Fn9550(m, L)
	a = m.M
	bD = Fn9550(m, w)
	a = m.M
	m.G0 = c + 2256
	return t
g:
	if an != 0 {
		t = y
		goto b
	}
	o = l1 + 1140
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aB&15 != 0 {
		goto p
	}
	S = 0
	aC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(S), base.Ui32(i(10))))
	if aC == S {
		goto q
	}
p:
	aD = Fn9547(m, o, 0)
	a = m.M
q:
	T = *I(p.Add(a, v(u(l1))+3256))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aE == 0 {
		ac = q
		e = T
		goto r
	}
	aF = *I(p.Add(a, v(u(l1))+v(k[12])))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 6888, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = Fn9559(m, aI+4, 0)
	a = m.M
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	W = *I(p.Add(a, v(u(l1))+v(k[12])))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 6888, 4)))
	X = *I(p.Add(a, u(q)))
	aL = Fn44908(m, aK, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(W))+v(k[14])))
	Fn43718(m, aN, X, bF)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l1))+v(k[12])))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 6888, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 32, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aS)
	r = Y + 4
s:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Z = 0
	D = h & 2147483647
	if D == 1 {
		goto t
	}
	aa = h + -1
u:
	if D == 2147483647 {
		goto v
	}
	E = aa
w:
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(h), base.Ui32(E)))
	if h != aU {
		goto s
	}
	if E != 0 {
		goto d
	}
	if aT != 0 {
		goto x
	}
	if -1 < h {
		goto d
	}
x:
	aV = Fn9368(m, r, D)
	a = m.M
d:
	ab = *I(p.Add(a, v(u(l1))+3256))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = aW
	e = ab
r:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 49, 1))))
	if aX != 1 {
		goto y
	}
	bG = Fn61963(m)
	a = m.M
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aY != 0 {
		goto e
	}
	ad = 0
	aZ = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(12), 1)), 255, base.Ui32(ad), base.Ui32(i(1))))
	if aZ == ad {
		goto e
	}
z:
	a0 = Fn9073(m)
	a = m.M
	a1 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if a1 != 0 {
		goto z
	}
e:
	s = *I(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 8))) = bG
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 1))))
	if a2 == 0 {
		goto A
	}
	d = s
B:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1092, 1))) = b(l)
	*I(p.Add(a, v(u(d))+1088)) = l
	*J(p.Add(a, v(u(d))+1080)) = 0
	*B(p.Add(a, v(u(d))+56)) = b(l)
	*I(p.Add(a, v(u(d))+52)) = l
	*I(p.Add(a, u(d))) = l
	base.MemoryFill(m, d+8, i(0), i(42))
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1104, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1112)), 0, 8))) = ak
	*I(p.Add(a, v(u(d))+1096)) = 255
	a3 = *I(p.Add(a, v(u(e))+8))
	if a3 != 0 {
		goto C
	}
	a4 = 0
	base.AtomicStore32_8(m, e, i(12), a4)
C:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1192, 1))) = b(f)
	*I(p.Add(a, v(u(c))+1188)) = f
	*I(p.Add(a, v(u(c))+1136)) = f
	*B(p.Add(a, v(u(c))+1108)) = b(f)
	*I(p.Add(a, v(u(c))+1104)) = f
	*J(p.Add(a, v(u(c))+1096)) = 0
	*B(p.Add(a, v(u(c))+72)) = b(f)
	*I(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+16)) = f
	base.MemoryFill(m, c+24, i(0), i(42))
	af = c + 1128
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = al
	*J(p.Add(a, v(u(c))+1120)) = al
	*I(p.Add(a, v(u(c))+1112)) = 255
	g = *I(p.Add(a, v(u(l1))+3256))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if a5 != 0 {
		goto f
	}
	ag = 0
	a6 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, g, i(12), 1)), 255, base.Ui32(ag), base.Ui32(i(1))))
	if a6 == ag {
		goto f
	}
D:
	a7 = Fn9073(m)
	a = m.M
	a8 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, g, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if a8 != 0 {
		goto D
	}
f:
	a9 = *I(p.Add(a, u(g)))
	base.MemoryCopy(m, c+1136, a9, i(1120))
	ba = *I(p.Add(a, v(u(g))+4))
	base.MemoryCopy(m, c+16, ba, i(1120))
	bb = *I(p.Add(a, v(u(g))+8))
	if bb != 0 {
		goto E
	}
	bc = 0
	base.AtomicStore32_8(m, g, i(12), bc)
E:
	bd = *I(p.Add(a, v(u(c))+1112))
	bH = *J(p.Add(a, v(u(c))+56))
	bI = *J(p.Add(a, v(u(c))+1120))
	bJ = *J(p.Add(a, u(af)))
	be = *I(p.Add(a, v(u(l1))+v(k[12])))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 6888, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 32, 4)))
	Fn43858(m, 18379904, 2, bd, c+16, bH, bI, bJ, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
y:
	bi = Fn9550(m, o)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	bL = j(*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4))))
	bM = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 3168, 4))))
	if v(bM) < v(bK+bL) {
		goto F
	}
	bj = base.AtomicLoad32_8u(m, l1, i(3348))
	if bj != 1 {
		t = y
		goto b
	}
F:
	bk = *I(p.Add(a, v(u(l1))+v(k[15])))
	bl = Fn43665(m, l0, 0, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn45559(m, l1)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		t = base.B2i32(bl != 0)
		goto b
	}
a:
	return 0
G:
	Q = 433701
	goto i
c:
	P = n + 4
	if P != 0 {
		A = N + A
		n = P
		goto h
	}
	goto G
t:
	aa = Z
	goto u
v:
	E = Z
	goto w
A:
	ae = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(e))+4)) = s
	*I(p.Add(a, u(e))) = ae
	d = ae
	goto B
l:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if bw == 0 {
		goto H
	}
	G = l0 + 1020
I:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bx = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(H), base.Ui32(H+1)))
	if H != bx {
		goto I
	}
	by = Fn9368(m, G, 2147483647)
	a = m.M
H:
	goto m
}
func Fn44166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, D, c, E, e, F, G, H, K, L, N, O, P i
	var Q, R, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag i
	var ah, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, at, o, q i
	var au, r, av, aw, ax, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH i
	var aI, aJ, s, t, aK, h, aL, aM, w, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, l, aY, aZ, a0, a1, a2, a3, a4, x, y, a5, z i
	var a6, a7, d i
	var a8 j
	_, _, _, _ = Q, Z, ad, a6
	A = m.G0
	b = A - 640
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	C = Fn44167(m, B, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = 0
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+64))
	E = 0
	a8 = *J(p.Add(a, base.MemoryEA(m, 0, 14770672, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4316, 8))) = a8
	e = *I(p.Add(a, v(u(c))+v(k[16])))
	if e == E {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 108, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3300), 4))), u(H))
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6096, 4))) = 0
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0+N)), 100, 4)))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = Fn44168(m, b+48, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 84, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+64))
	Z = Fn25475(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+64))
	Fn26107(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn52175(m, b+48, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = Fn52174(m, b+48, 0, 285229056, 16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if -1 < n {
		h = n
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+64))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8964, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 600, 4)))
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = Fn52568(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = *I(p.Add(a, v(u(l0))+64))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = at + 76
	if ap < 0 {
		goto f
	}
	o = f
g:
	*I(p.Add(a, v(u(b))+32)) = o
	*I(p.Add(a, v(u(b))+36)) = b + 48
	q = 1
	m.T0[ar].(func(*base.Module, i, i, i, i, i))(m, l1, q, ai, 1491847, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = q
b:
	m.G0 = b + 640
	return d
a:
	return 0
c:
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-12)), 0, 4)))
	w = l0 + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 92, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 96, 4)))
	aP = Fn52246(m, h, aN, aO, 20)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		z = 0
		goto h
	}
	aR = *I(p.Add(a, v(u(l0))+64))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8964, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 600, 4)))
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	l = Fn52568(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l0))+64))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = a4 + 76
	if a0 < 0 {
		goto i
	}
	x = l
j:
	*I(p.Add(a, v(u(b))+16)) = x
	*I(p.Add(a, v(u(b))+20)) = b + 48
	y = 1
	m.T0[a2].(func(*base.Module, i, i, i, i, i))(m, l1, y, aT, 1491704, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	z = y
h:
	a6 = Fn52215(m, h, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = z
	goto b
e:
	r = Fn52214(m, b+48, 285212673, 16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < r {
		h = r
		goto c
	}
	aw = *I(p.Add(a, v(u(l0))+64))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8964, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 600, 4)))
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = Fn52568(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aI = *I(p.Add(a, v(u(l0))+64))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = aJ + 76
	if aF < 0 {
		goto k
	}
	s = g
l:
	*I(p.Add(a, u(b))) = s
	*I(p.Add(a, v(u(b))+4)) = b + 48
	t = 1
	m.T0[aH].(func(*base.Module, i, i, i, i, i))(m, l1, t, ay, 1491797, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = t
	goto b
f:
	o = ao
	goto g
k:
	s = aE
	goto l
i:
	x = aZ
	goto j
}
func Fn45140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var P, c, Q, R, S, y, T, V, W, X, l, z, g, A, C, Y i
	var Z, aa, ab, D, ac, ad, e, ae, af, n, E, ag, o, F, d, G i
	var q, ah, ai, aj, H, f, ak, r, s, al, am, t, w, an, ao, ap i
	var aq, ar, as, at, K, au, av, aw, L, ax, ay, az, h, aA, x, aB i
	var N, aC, aD, aE, aF, aG, aH i
	var O, aI, aJ j
	_, _, _, _, _ = ap, as, av, ax, aA
	P = m.G0
	c = P - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+72)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 0
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = O
	*J(p.Add(a, v(u(c))+32)) = O
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if R != 1 {
		goto i
	}
	Fn45112(m, l0, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	y = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < V {
		l = 1
		goto d
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if W != 1 {
		l = 0
		goto d
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(X == 0)
d:
	z = y
	g = T
j:
	if g == 0 {
		L = 0
		goto e
	}
	A = g + 8
	if l != 0 {
		goto k
	}
	C = Fn26320(m, 0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = C
	if C == 0 {
		goto b
	}
	Fn45121(m, c+32, c+28)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if D == 0 {
		goto b
	}
	ac = m.T0[D].(func(*base.Module, i, i, j) i)(m, c+72, l3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	e = Fn9626(m, c+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	E = Fn64572(m, af, 65536, n, n)
	a = m.M
	if E == n {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 1
m:
	ag = *I(p.Add(a, u(e)))
	o = 0
	F = Fn64572(m, ag, 2, o, o)
	a = m.M
	if F == o {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10207
n:
	d = 31
o:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[17]))), 0, 1))))
	if G == 47 {
		goto f
	}
	if G == 92 {
		goto f
	}
	d = d + -1
	goto o
g:
	aG = *I(p.Add(a, v(u(c))+76))
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(base.B2i32(aG&3 != 2))
	if -1 < h {
		goto p
	}
	aH = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aH)
	a = m.M
p:
	m.G0 = c + 80
	return L
a:
	aD = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < aE {
		goto q
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, aF)
	a = m.M
q:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	return 0
e:
	ax = Fn45111(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+44))
	h = *I(p.Add(a, v(u(c))+36))
	aA = base.B2i32(h < 0)
	if h < 0 {
		goto r
	}
	x = h
s:
	if x == 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(c))+40))
	if h < 0 {
		goto t
	}
	N = c + 40
u:
	Fn26329(m, 0, N, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
v:
	av = Fn9629(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 1
	goto e
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	z = K
	g = au
	goto j
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aa == 0 {
		goto b
	}
	goto l
f:
	q = 0
	if d == 26 {
		goto w
	}
	if d != 16 {
		f = q
		goto c
	}
w:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 1))))
	if ah != 112 {
		f = q
		goto c
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[19]))), 0, 1))))
	if ai != 108 {
		f = q
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[20]))), 0, 1))))
	if aj == 95 {
		goto x
	}
	H = 0
y:
	f = H
c:
	if f == 0 {
		goto h
	}
	ak = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, ak, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	al = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = al
h:
	am = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, am, 256, t, t)
	a = m.M
	if w == t {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 14
	*I(p.Add(a, u(w))) = 69501
z:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(c))) = ao
	ap = Fn45122(m, e, 479152, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto A
	}
	goto v
x:
	H = 305676
	goto y
A:
	ar = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn9629(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
r:
	x = az
	goto s
t:
	N = aB
	goto u
}
func Fn45458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, F, c, q, G, r, H, e, K, L, N, O, P, Q, d, R i
	var S, T, U, s, t, V, W, X, l, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, w, ah, x, ai, aj, ak, al, y, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, n, ax, o, z, ay, az, aA, f, A, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, C, aK, aL, h i
	var D, E, aM, aN, aO, aP, aQ, aR j
	g = 0
	D = 0
	F = m.G0
	c = F - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = g
	*J(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+76)) = g
	if l1 != 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if q == 0 {
		h = g
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+24))
	r = G + 1
	*I(p.Add(a, v(u(l0))+24)) = r
	if u(r) < u(q) {
		h = g
		goto c
	}
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = Fn45500(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6049, 1))) = b(L)
	E = *J(p.Add(a, v(u(e))+1440))
	*J(p.Add(a, v(u(e))+1440)) = E & -262145
	aM = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(c))+24)) = aM
	aN = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(c))+16)) = aN
	aO = *J(p.Add(a, v(u(e))+1432))
	N = *I(p.Add(a, v(u(l0))+76))
	O = *I(p.Add(a, v(u(l0))+8))
	aP = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aP
	aQ = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aQ
	P = Fn45044(m, N, e, c+8, c, O, 11, c+92, c+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+92))
	if P != 0 {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+76))
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn45495(m, R, S, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = 1
	}
b:
	A = *I(p.Add(a, v(u(l0))+76))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))))
	aC = Fn45046(m, A, e, d, c+32, f, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*J(p.Add(a, v(u(e))+1440)) = E
	*J(p.Add(a, v(u(e))+1432)) = aO
	aE = 0
	*B(p.Add(a, v(u(e))+v(k[21]))) = b(aE)
	aF = *I(p.Add(a, v(u(l0))+76))
	Fn45501(m, aF, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = f | aC
	aK = *I(p.Add(a, v(u(c))+36))
	if -1 < aK {
		h = C
		goto c
	}
	aL = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aL)
	a = m.M
	h = C
c:
	m.G0 = c + 96
	return h
a:
	aH = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < aI {
		goto i
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, aJ)
	a = m.M
i:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	f = 1
	goto b
g:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 304, 4)))
	if y == 0 {
		goto j
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	an = *I(p.Add(a, v(u(d))+56))
	base.MemoryCopy(m, am, an, y)
j:
	ao = *I(p.Add(a, v(u(l0))+76))
	ap = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	ar = *I(p.Add(a, v(u(l0))+4))
	as = Fn45499(m, ao, ap, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	au = *I(p.Add(a, v(u(d))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	aw = *I(p.Add(a, v(u(d))+56))
	n = Fn14821(m, au, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	if n == o {
		f = o
		goto b
	}
	if n == 169 {
		f = o
		goto b
	}
	z = *I(p.Add(a, v(u(d))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	m.T0[az].(func(*base.Module, i, i, i))(m, z, n, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = 1
	goto b
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 304, 4)))
	if t == 0 {
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	W = *I(p.Add(a, v(u(s))+128))
	base.MemoryCopy(m, V, W, t)
k:
	X = *I(p.Add(a, u(d)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 356, 4)))
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4)))
	base.MemoryFill(m, Y, i(255), l)
e:
	Z = *I(p.Add(a, v(u(l0))+76))
	aa = *I(p.Add(a, v(u(l0))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = Fn45499(m, Z, aa, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(d))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	w = Fn14820(m, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if w == 0 {
		f = 0
		goto b
	}
	x = *I(p.Add(a, v(u(d))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	m.T0[aj].(func(*base.Module, i, i, i))(m, x, w, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 1
	goto b
}
func Fn45841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, c, ab, K, ac, f, ad, ae, L, af, ag, ah, n, ai, aj, ak i
	var al, o, q, g, N, r, am, O, an, P, Q, ao, ap, aq, h, ar i
	var R, as, at, au, av, aw, b, ax, ay, s, S, az, t, T, d, V i
	var w, aA, aB, aC, W, e, aD, x, y, aE, aF, z, X, l, Y, A i
	var Z, C, aG, D, E, aH, F, G, aI, aJ, aK, aL, aM, aN, aO, H i
	var aP, aQ, aR, aS i
	var aT, aU, aV j
	_, _, _, _, _ = at, aI, aL, aN, aP
	aa = m.G0
	c = aa - 32
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	K = Fn52206(m, 248, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 9664, 8)))
	f = Fn44082(m, K, l1+9146, 0, aT, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9672, 4)))
	if L == 0 {
		goto i
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 220, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = ah
i:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4))) = n
	ai = Fn43737(m, ab+1856, f+112, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto j
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	o = 13122
	q = 0
	g = -40
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 4)))
	if o < r {
		goto d
	}
	if N+r <= o {
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	O = 2
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+(o-r)<<(uint(O)%32)+q<<(uint(O)%32))), 0, 4)))
	Q = an
l:
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 375365
	m.T0[ap].(func(*base.Module, i, i, i, i, i))(m, l1, 1, 13122, Q, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	h = l1 + 1140
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ar&15 != 0 {
		goto m
	}
	R = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(R), base.Ui32(i(10))))
	if as == R {
		goto n
	}
m:
	at = Fn9547(m, h, 0)
	a = m.M
n:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10272, 1))))
	if au != 0 {
		H = n
		goto b
	}
	av = Fn45563(m, l1, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		H = n
		goto b
	}
	b = Fn9626(m, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = 0
	S = Fn64572(m, ay, 65536, s, s)
	a = m.M
	if S == s {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 1
o:
	az = *I(p.Add(a, u(b)))
	t = 0
	T = Fn64572(m, az, 2, t, t)
	a = m.M
	if T == t {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 10552
p:
	d = 35
q:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[22]))), 0, 1))))
	if V == 47 {
		goto e
	}
	if V == 92 {
		goto e
	}
	d = d + -1
	goto q
h:
	ae = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, K)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
a:
	return 0
r:
	Q = 433701
	goto l
d:
	P = g + 4
	if P != 0 {
		q = N + q
		g = P
		goto k
	}
	goto r
b:
	aP = Fn9550(m, h)
	a = m.M
	aQ = *I(p.Add(a, u(f)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	m.T0[aR].(func(*base.Module, i))(m, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.G0 = c + 32
	return H
e:
	w = 0
	if (d+-3)&-5 != 17 {
		e = w
		goto c
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[23]))), 0, 1))))
	if aA != 112 {
		e = w
		goto c
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 1))))
	if aB != 108 {
		e = w
		goto c
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[25]))), 0, 1))))
	if aC == 95 {
		goto s
	}
	W = 0
t:
	e = W
c:
	if e == 0 {
		goto f
	}
	aD = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, aD, 512, x, x)
	a = m.M
	if y == x {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = e
	aE = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aE
f:
	aF = *I(p.Add(a, u(b)))
	z = 0
	X = Fn64572(m, aF, 128, z, z)
	a = m.M
	if X == z {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 3194
u:
	l = 31
v:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[25]))), 0, 1))))
	if Y == 47 {
		goto g
	}
	if Y == 92 {
		goto g
	}
	A = -1
	Z = l + A
	if Z != A {
		l = Z
		goto v
	}
	C = A
w:
	aG = *I(p.Add(a, u(b)))
	D = 0
	E = Fn64572(m, aG, 64, D, D)
	a = m.M
	if E == D {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 30 - C
	*I(p.Add(a, u(E))) = C + 519067
x:
	aH = *I(p.Add(a, u(b)))
	F = 0
	G = Fn64572(m, aH, 256, F, F)
	a = m.M
	if G == F {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 41
	*I(p.Add(a, u(G))) = 342228
y:
	aI = Fn9627(m, b, 10552, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto z
	}
	aN = Fn9629(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 1
	goto b
s:
	W = 305676
	goto t
z:
	aK = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn9629(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
g:
	C = l
	goto w
}
func Fn45945(m *base.Module, l0 int32, l1 int32) int32 {
	var w u
	a := m.M
	var av, d, aw, ax, W, ay, az, aA, aB, n, X, Y, aC, x, aD, y i
	var aE, aF, aG, Z, aH, z, aa, o, aI, ab, ac, q, ad, g, ae, aJ i
	var aK, aL, af, r, h, aM, ag, A, ah, C, aN, aO, c, aP, aQ, D i
	var ai, aR, E, aj, e, ak, F, aS, aT, aU, al, f, aV, G, H, aW i
	var aX, K, am, s, an, L, ao, N, aY, O, P, aZ, Q, R, ap, a0 i
	var a1, a2, a3, a4, aq, ar, t, l, a5, as, S, at, T, a6, a7, a8 i
	var a9, V i
	var au, ba, bb, bc j
	_, _, _, _, _, _, _ = aB, aJ, aO, a0, a3, a7, a8
	av = m.G0
	d = av - 32
	m.G0 = d
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	W = m.T0[ax].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if W == 42 {
		goto j
	}
	if W != 33 {
		V = 0
		goto c
	}
j:
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	aB = Fn9559(m, aA+4, az)
	a = m.M
	n = l0 + 8
	X = l1 + -224
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if -1 < Y {
		y = Y
		goto k
	}
	aC = *I(p.Add(a, k[26]))
	x = Fn44950(m, aC, l1+200)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 4))) = x
	*I(p.Add(a, v(u(l1))+144)) = x
	y = x
k:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	au = m.T0[aF].(func(*base.Module, i) j)(m, X)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Z = 0
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	z = *I(p.Add(a, v(u(n))+40))
	if z < Z {
		goto l
	}
	aa = z
m:
	if aa < y {
		g = Z
		goto b
	}
	o = 0
	aI = *I(p.Add(a, v(u(n))+44))
	if z < o {
		goto n
	}
	ab = l0 + 52
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+y<<2+-4)), 0, 4)))
	if ac == 0 {
		g = o
		goto b
	}
	q = ac
p:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if au < ba {
		g = o
		goto b
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if au < bb {
		goto q
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if ad == 0 {
		g = o
		goto b
	}
	q = ad
	goto p
c:
	m.G0 = d + 32
	return V
a:
	return 0
r:
	a8 = Fn9629(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn9058(m, ap)
	a = m.M
	V = 1
	goto c
s:
	aq = 0
	ar = *I(p.Add(a, k[27]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(aq)
	t = ar + 4
t:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	as = 0
	S = l & 2147483647
	if S == 1 {
		goto u
	}
	at = l + -1
v:
	if S == 2147483647 {
		goto w
	}
	T = at
x:
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(l), base.Ui32(T)))
	if l != a6 {
		goto t
	}
	if T != 0 {
		goto e
	}
	if a5 != 0 {
		goto y
	}
	if -1 < l {
		goto e
	}
y:
	a7 = Fn9368(m, t, S)
	a = m.M
e:
	V = aq
	goto c
z:
	if g == 0 {
		goto s
	}
	ae = 0
	aJ = Fn44923(m, n, d+28, ae, ae)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	af = *I(p.Add(a, k[27]))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(aL)
	r = af + 4
A:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ag = 0
	A = h & 2147483647
	if A == 1 {
		goto B
	}
	ah = h + -1
C:
	if A == 2147483647 {
		goto D
	}
	C = ah
E:
	aN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(h), base.Ui32(C)))
	if h != aN {
		goto A
	}
	if C != 0 {
		goto f
	}
	if aM != 0 {
		goto F
	}
	if -1 < h {
		goto f
	}
F:
	aO = Fn9368(m, r, A)
	a = m.M
f:
	c = Fn9626(m, d+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = 0
	ai = Fn64572(m, aQ, 65536, D, D)
	a = m.M
	if ai == D {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 3
G:
	aR = *I(p.Add(a, u(c)))
	E = 0
	aj = Fn64572(m, aR, 2, E, E)
	a = m.M
	if aj == E {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10378
H:
	e = 49
I:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[28]))), 0, 1))))
	if ak == 47 {
		goto g
	}
	if ak == 92 {
		goto g
	}
	e = e + -1
	goto I
b:
	goto z
l:
	aa = aH
	goto m
n:
	ab = aI
	goto o
q:
	g = 1
	goto b
B:
	ah = ag
	goto C
D:
	C = ag
	goto E
g:
	F = 0
	if (e+-3)&-5 != 17 {
		f = F
		goto d
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[29]))), 0, 1))))
	if aS != 112 {
		f = F
		goto d
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 1))))
	if aT != 108 {
		f = F
		goto d
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 1))))
	if aU == 95 {
		goto J
	}
	al = 0
K:
	f = al
d:
	if f == 0 {
		goto h
	}
	aV = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aV, 512, G, G)
	a = m.M
	if H == G {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = f
	aW = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = aW
h:
	aX = *I(p.Add(a, u(c)))
	K = 0
	am = Fn64572(m, aX, 128, K, K)
	a = m.M
	if am == K {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 219
L:
	s = 45
M:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[31]))), 0, 1))))
	if an == 47 {
		goto i
	}
	if an == 92 {
		goto i
	}
	L = -1
	ao = s + L
	if ao != L {
		s = ao
		goto M
	}
	N = L
N:
	aY = *I(p.Add(a, u(c)))
	O = 0
	P = Fn64572(m, aY, 64, O, O)
	a = m.M
	if P == O {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 44 - N
	*I(p.Add(a, u(P))) = N + 506420
O:
	aZ = *I(p.Add(a, u(c)))
	Q = 0
	R = Fn64572(m, aZ, 256, Q, Q)
	a = m.M
	if R == Q {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 30
	*I(p.Add(a, u(R))) = 78107
P:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, u(d))) = ap
	a0 = Fn9627(m, c, 10378, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto Q
	}
	goto r
J:
	al = 305676
	goto K
Q:
	a2 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a3 = Fn9629(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
i:
	N = s
	goto N
u:
	at = as
	goto v
w:
	T = as
	goto x
}
func Fn47846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, T, b, V, W, y, X, z, Y, Z, aa, ab, o, A, ac, C i
	var D, ad, ae, af, ag, ah, ai, aj, ak, E, al, am, c, an, ao, ap i
	var aq, F, ar, q, as, at, G, au, av, H, aw, r, J, g, K, ax i
	var L, e, N, ay, O, az, aA, aB, h, f, aC, aD, aE, aF, l, P i
	var aG, aH, aI, s, aJ, aK, aL, Q, aM, aN, R, aO, aP, aQ, t, aR i
	var aS, aT, d, w, aU, aV, n i
	var aW, aX, aY j
	_, _, _, _, _, _ = V, Z, ai, ak, aP, aU
	x = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	V = Fn47844(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	X = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if X&15 != 0 {
		goto l
	}
	z = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Y == z {
		goto m
	}
l:
	Z = Fn9547(m, y, 0)
	a = m.M
m:
	ab = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18388448, 4)))
	if o == ab {
		goto e
	}
	A = Fn46970(m, o+64, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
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
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 112, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = af
e:
	ak = Fn9550(m, 18388452)
	a = m.M
	E = 0
	al = *I(p.Add(a, u(l4)))
	if al != 0 {
		n = E
		goto f
	}
	am = *I(p.Add(a, k[32]))
	if am < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn51562(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn47146(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		w = 1
		goto h
	}
	F = Fn48563(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	q = F + 312
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 312, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+-60)), 0, 4)))
	G = q + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	H = m.T0[av].(func(*base.Module, i) i)(m, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	r = c + 16
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if J == 0 {
		goto i
	}
	g = J
	K = r
o:
	ax = Fn25398(m, g+16, H)
	a = m.M
	L = base.I32_extend8_s(ax)
	if L < 0 {
		goto p
	}
	e = g
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		g = N
		K = e
		goto o
	}
	if e == r {
		goto i
	}
	ay = Fn25398(m, H, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ay) {
		O = e
		goto r
	}
i:
	O = r
r:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aA = Fn47999(m, az, l1, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aA != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 56, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aE != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	P = Fn8999(m, l, 10282852, 11023176, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = P
	if P != 0 {
		d = f
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	s = m.T0[aI].(func(*base.Module, i) i)(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if aL < 0 {
		goto s
	}
	Q = s
t:
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 3506, 0, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	m.T0[aS].(func(*base.Module, i))(m, t)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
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
	aU = Fn46829(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aa < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ah = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn12971(m, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
b:
	aO = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = Fn46829(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
p:
	e = K
	goto q
c:
	aN = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if R == 0 {
		goto u
	}
	Fn9018(m, R, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto b
s:
	Q = aK
	goto t
}
func Fn47878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, T, b, V, W, y, X, z, Y, Z, aa, ab, o, A, ac, C i
	var D, ad, ae, af, ag, ah, ai, aj, ak, E, al, am, c, an, ao, ap i
	var aq, ar, as, F, at, q, au, av, G, aw, ax, H, ay, r, J, g i
	var K, az, L, e, N, aA, O, aB, aC, aD, h, f, aE, aF, aG, aH i
	var l, P, aI, aJ, aK, s, aL, aM, aN, Q, aO, aP, R, aQ, aR, aS i
	var t, aT, aU, aV, d, w, aW, aX, n i
	var aY, aZ, a0 j
	_, _, _, _, _, _ = V, Z, ai, ak, aR, aW
	x = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	V = Fn47844(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	X = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if X&15 != 0 {
		goto l
	}
	z = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Y == z {
		goto m
	}
l:
	Z = Fn9547(m, y, 0)
	a = m.M
m:
	ab = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18388424, 4)))
	if o == ab {
		goto e
	}
	A = Fn46937(m, o+64, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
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
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 76, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = af
e:
	ak = Fn9550(m, 18388452)
	a = m.M
	E = 0
	al = *I(p.Add(a, u(l4)))
	if al != 0 {
		n = E
		goto f
	}
	am = *I(p.Add(a, k[32]))
	if am < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn48388(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	Fn47144(m, c, ao+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = Fn47146(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		w = 1
		goto h
	}
	F = Fn48388(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	q = F + 312
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 312, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-60)), 0, 4)))
	G = q + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	H = m.T0[ax].(func(*base.Module, i) i)(m, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	r = c + 16
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if J == 0 {
		goto i
	}
	g = J
	K = r
o:
	az = Fn25398(m, g+16, H)
	a = m.M
	L = base.I32_extend8_s(az)
	if L < 0 {
		goto p
	}
	e = g
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		g = N
		K = e
		goto o
	}
	if e == r {
		goto i
	}
	aA = Fn25398(m, H, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(aA) {
		O = e
		goto r
	}
i:
	O = r
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aC = Fn47999(m, aB, l1, b+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aC != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 56, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	P = Fn8999(m, l, 10282852, 11027088, -1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = P
	if P != 0 {
		d = f
		goto d
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	s = m.T0[aK].(func(*base.Module, i) i)(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if aN < 0 {
		goto s
	}
	Q = s
t:
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 3506, 0, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	m.T0[aU].(func(*base.Module, i))(m, t)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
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
	aW = Fn46829(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aa < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ah = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn12971(m, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
b:
	aQ = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = Fn46829(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
p:
	e = K
	goto q
c:
	aP = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if R == 0 {
		goto u
	}
	Fn9018(m, R, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto b
s:
	Q = aM
	goto t
}
func Fn47896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, T, b, V, W, y, X, z, Y, Z, aa, ab, o, A, ac, C i
	var D, ad, ae, af, ag, ah, ai, aj, ak, E, al, am, c, an, ao, ap i
	var aq, F, ar, q, as, at, G, au, av, H, aw, r, J, g, K, ax i
	var L, e, N, ay, O, az, aA, aB, h, f, aC, aD, aE, aF, l, P i
	var aG, aH, aI, s, aJ, aK, aL, Q, aM, aN, R, aO, aP, aQ, t, aR i
	var aS, aT, d, w, aU, aV, n i
	var aW, aX, aY j
	_, _, _, _, _, _ = V, Z, ai, ak, aP, aU
	x = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	if l3 != 0 {
		goto k
	}
	V = Fn47844(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	y = 18388452
	X = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if X&15 != 0 {
		goto l
	}
	z = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Y == z {
		goto m
	}
l:
	Z = Fn9547(m, y, 0)
	a = m.M
m:
	ab = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18388436, 4)))
	if o == ab {
		goto e
	}
	A = Fn47031(m, o+64, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	if A == o+68 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 196, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	*I(p.Add(a, u(l4))) = af
e:
	ak = Fn9550(m, 18388452)
	a = m.M
	E = 0
	al = *I(p.Add(a, u(l4)))
	if al != 0 {
		n = E
		goto f
	}
	am = *I(p.Add(a, k[32]))
	if am < 4 {
		n = E
		goto f
	}
n:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn50490(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn47146(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		w = 1
		goto h
	}
	F = Fn48497(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	q = F + 312
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 312, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+-60)), 0, 4)))
	G = q + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	H = m.T0[av].(func(*base.Module, i) i)(m, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	r = c + 16
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if J == 0 {
		goto i
	}
	g = J
	K = r
o:
	ax = Fn25398(m, g+16, H)
	a = m.M
	L = base.I32_extend8_s(ax)
	if L < 0 {
		goto p
	}
	e = g
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		g = N
		K = e
		goto o
	}
	if e == r {
		goto i
	}
	ay = Fn25398(m, H, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ay) {
		O = e
		goto r
	}
i:
	O = r
r:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aA = Fn47999(m, az, l1, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if aA != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if h == f {
		d = f
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 56, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, q, c, h, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aE != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	P = Fn8999(m, l, 10282852, 11026760, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = P
	if P != 0 {
		d = f
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	s = m.T0[aI].(func(*base.Module, i) i)(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if aL < 0 {
		goto s
	}
	Q = s
t:
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 3506, 0, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		goto j
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	m.T0[aS].(func(*base.Module, i))(m, t)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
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
	aU = Fn46829(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = w
f:
	m.G0 = b + 64
	return n
k:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if aa < 4 {
		n = x
		goto f
	}
	goto n
a:
	return 0
g:
	ah = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn12971(m, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
b:
	aO = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = Fn46829(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
p:
	e = K
	goto q
c:
	aN = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if R == 0 {
		goto u
	}
	Fn9018(m, R, 4)
	a = m.M
u:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto b
s:
	Q = aK
	goto t
}
func Fn50420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, c, aj, ak, F, al, am, an, ao, ap, aq, G, ar, as, at, H i
	var au, av, aw, ax, ay, K, az, aA, aB, aC, aD, e, d, L, n, o i
	var q, N, aE, aF, O, P, r, s, Q, aG, R, f, t, T, w, aH i
	var aI, aJ, V, W, X, Y, Z, aa, g, h, k, x, ab, aK, y, z i
	var ac, l, A, ad, ae, af, C, aL, ag, aM, aN, ah, aO, aP, aQ, aR i
	var D, E, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1 j
	ai = m.G0
	c = ai - 160
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 48, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 52, 4)))
	aX = m.T0[am].(func(*base.Module, i) j)(m, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = aX
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4)))
	m.T0[ap].(func(*base.Module, i))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = 1
	Fn49284(m, l0, l1, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	aY = m.T0[av].(func(*base.Module, i) j)(m, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = u(aY)
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	aZ = m.T0[aA].(func(*base.Module, i) j)(m, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(base.B2i32(aZ != 0))
	Fn47992(m, c+140, l1, 4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 151, 1))))
	if e < 0 {
		goto g
	}
	d = e
h:
	if 1024 < u(d) {
		D = G
		E = e
		goto b
	}
	if d != 0 {
		goto i
	}
	base.MemoryFill(m, c+12, i(0), i(128))
j:
	X = 3
	Y = i(u(d)>>(uint(X)%32)) & 252
	Z = d & 31
	aa = 0 - (Y<<(uint(X)%32) | Z)
	if aa < -1023 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = Z
	*I(p.Add(a, v(u(c))+152)) = c + 12 + Y
	g = c + 152
	h = aa + 1024
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if x != 0 {
		goto k
	}
	l = h
	A = k
l:
	ad = i(u(l) >> 5)
	if u(l) < 32 {
		goto d
	}
	ae = ad << 2
	if ae == 0 {
		goto d
	}
	base.MemoryFill(m, A, i(0), ae)
d:
	af = l & 31
	if af == 0 {
		goto c
	}
	C = A + ad<<2
	*I(p.Add(a, u(g))) = C
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ag = -1
	*I(p.Add(a, u(C))) = aL & (i(u(ag)>>(uint(32-af)%32)) ^ ag)
c:
	base.MemoryCopy(m, l0+56, c+12, i(128))
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 52, 4)))
	a0 = m.T0[aP].(func(*base.Module, i) j)(m, ah)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto e
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = u(a0)
	aR = i(*B(p.Add(a, v(u(c))+151)))
	D = 0
	E = aR
b:
	if -1 < base.I32_extend8_s(E) {
		goto m
	}
	aS = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, aS)
	a = m.M
m:
	m.G0 = c + 160
	return D
a:
	return 0
n:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aU = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 151, 1))))
	if -1 < aV {
		goto o
	}
	aW = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, aW)
	a = m.M
o:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
p:
	Fn50422(m, 80772)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	goto n
g:
	d = aD
	goto h
i:
	L = *I(p.Add(a, v(u(c))+140))
	if e < 0 {
		goto q
	}
	n = c + 140
r:
	o = n
	q = n
	N = d
s:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aE == 48 {
		goto f
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aF == 49 {
		goto f
	}
	D = 1
	E = e
	goto b
q:
	n = L
	goto r
t:
	base.MemoryFill(m, c+12, i(0), i(128))
	if e < 0 {
		goto u
	}
	r = c + 140
v:
	s = r
	Q = d
w:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aG&254 != 48 {
		goto p
	}
	R = Q + -1
	if R != 0 {
		s = s + 1
		Q = R
		goto w
	}
	f = 0
	t = d
x:
	T = i(1) << (uint(f) % 32)
	w = c + 12 + i(u(f)>>3)&536870908
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+-1+t)), 0, 1))))
	if aH != 49 {
		goto y
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = i(j(aI) | j(T))
z:
	*I(p.Add(a, u(w))) = V
	W = t + -1
	if W != 0 {
		f = f + 1
		t = W
		goto x
	}
	goto j
f:
	O = 1
	P = N + -1
	if P != 0 {
		o = o + O
		q = q + O
		N = P
		goto s
	}
	goto t
u:
	r = L
	goto v
y:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = aJ & i(j(T)^j(i(-1)))
	goto z
k:
	ab = k + 4
	*I(p.Add(a, u(g))) = ab
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = 32 - x
	if u(h) < u(y) {
		goto A
	}
	z = y
B:
	ac = -1
	*I(p.Add(a, u(k))) = aK & (i(base.Ui32(i(-1))>>(uint(y-z)%32))&(ac<<(uint(x)%32)) ^ ac)
	l = h - z
	A = ab
	goto l
A:
	z = h
	goto B
}
func Fn51902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, b, E, F, aa, ab, l, ac, ad, ae, G, af, ag, ah, ai i
	var aj, ak, al, f, am, c, an, ao, n, H, ap, o, K, d, L, q i
	var aq, ar, as, N, e, at, r, s, au, av, t, O, g, P, w, Q i
	var x, aw, y, z, ax, A, C, R, ay, az, T, aA, aB, D, aC, aD i
	var aE, U, aF, aG, aH, aI, aJ, aK, aL, aM, V, aN, aO, W, aP, aQ i
	var X, aR, aS, aT, aU, h i
	var aV j
	_, _, _ = aF, aI, aT
	Y = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 84, 4)))
	l = m.T0[ab].(func(*base.Module, i) i)(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ae < 0 {
		goto h
	}
	G = l
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, E, G, 1007706)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		h = Y
		goto b
	}
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, k[33]))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 136, 4)))
	f = m.T0[al].(func(*base.Module, i, i) i)(m, aj, b+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	c = Fn9626(m, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	H = Fn64572(m, ao, 65536, n, n)
	a = m.M
	if H == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 1
k:
	ap = *I(p.Add(a, u(c)))
	o = 0
	K = Fn64572(m, ap, 2, o, o)
	a = m.M
	if K == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 13241
l:
	d = 46
m:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if L == 47 {
		goto d
	}
	if L == 92 {
		goto d
	}
	d = d + -1
	goto m
b:
	m.G0 = b + 32
	return h
a:
	return 0
h:
	G = ad
	goto i
n:
	aT = Fn9629(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = f
	goto b
j:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if aK == 5 {
		h = f
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	V = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-48)), 0, 4)))
	W = V + aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 20, 4)))
	X = m.T0[aQ].(func(*base.Module, i) i)(m, W)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn51919(m, b+12, aM, X, X)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	h = f
	goto b
d:
	q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&309506080768 == 0 {
		e = q
		goto c
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if aq != 112 {
		e = q
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ar != 108 {
		e = q
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if as == 95 {
		goto o
	}
	N = 0
p:
	e = N
c:
	if e == 0 {
		goto e
	}
	at = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, at, 512, r, r)
	a = m.M
	if s == r {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	au = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = au
e:
	av = *I(p.Add(a, u(c)))
	t = 0
	O = Fn64572(m, av, 128, t, t)
	a = m.M
	if O == t {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 781
q:
	g = 42
r:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[37]))), 0, 1))))
	if P == 47 {
		goto f
	}
	if P == 92 {
		goto f
	}
	w = -1
	Q = g + w
	if Q != w {
		g = Q
		goto r
	}
	x = w
s:
	aw = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aw, 64, y, y)
	a = m.M
	if z == y {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 41 - x
	*I(p.Add(a, u(z))) = x + 507855
t:
	ax = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, ax, 256, A, A)
	a = m.M
	if C == A {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 10
	*I(p.Add(a, u(C))) = 1466707
u:
	R = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-48)), 0, 4)))
	T = R + az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	D = m.T0[aB].(func(*base.Module, i) i)(m, T)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if aE < 0 {
		goto v
	}
	U = D
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = U
	aF = Fn9627(m, c, 13241, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto g
	}
	goto n
o:
	N = 305676
	goto p
g:
	aH = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = Fn9629(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
f:
	x = g
	goto s
v:
	U = aD
	goto w
}
func Fn52138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, E, F, G, e, H, K, w, L, N, x, y, O, o, P i
	var f, Q, R, T, U, z, q, V, W, X, Y, Z, aa, d, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, l, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, h, aF, n i
	var k, r, aG, s, aH, t, aI, aJ, g, A, C, aK i
	var aL, aM j
	_ = L
	D = m.G0
	c = D - 608
	m.G0 = c
	E = Fn52136(m, c+16, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if G != 126 {
		goto e
	}
	e = c + 16 | 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if H != 47 {
		goto f
	}
	K = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	if w == K {
		goto g
	}
	L = Fn9646(m, c, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = e
b:
	aF = *I(p.Add(a, v(u(c))+4))
	n = i(*S(p.Add(a, v(u(c))+11)))
	if n < 0 {
		goto h
	}
	k = n
i:
	if k == 0 {
		goto c
	}
	r = E + (c + 16) - h + 1
	if 512 < u(k+r) {
		goto c
	}
	aG = *I(p.Add(a, u(c)))
	if n < 0 {
		goto j
	}
	s = c
k:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+k+-1)), 0, 1))))
	t = k - base.B2i32(aH == 47)
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, c+16+t, h, r)
l:
	if t == 0 {
		goto c
	}
	base.MemoryCopy(m, c+16, s, t)
c:
	if -1 < n {
		goto e
	}
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
e:
	g = 0
m:
	A = l0 + g
	if g == 511 {
		goto n
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	if C != 0 {
		g = g + 1
		goto m
	}
o:
	m.G0 = c + 608
	return g
a:
	return 0
d:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 607, 1))))
	if -1 < aq {
		goto p
	}
	ar = *I(p.Add(a, v(u(c))+596))
	as = *I(p.Add(a, v(u(c))+604))
	Fn9018(m, ar, as&2147483647)
	a = m.M
p:
	at = i(*S(p.Add(a, v(u(c))+595)))
	if -1 < at {
		goto q
	}
	au = *I(p.Add(a, v(u(c))+584))
	av = *I(p.Add(a, v(u(c))+592))
	Fn9018(m, au, av&2147483647)
	a = m.M
q:
	aw = i(*S(p.Add(a, v(u(c))+583)))
	if -1 < aw {
		goto r
	}
	ax = *I(p.Add(a, v(u(c))+572))
	ay = *I(p.Add(a, v(u(c))+580))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
r:
	az = i(*S(p.Add(a, v(u(c))+563)))
	if -1 < az {
		goto s
	}
	aA = *I(p.Add(a, v(u(c))+552))
	aB = *I(p.Add(a, v(u(c))+560))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
s:
	aC = i(*S(p.Add(a, v(u(c))+551)))
	if -1 < aC {
		goto t
	}
	aD = *I(p.Add(a, v(u(c))+540))
	aE = *I(p.Add(a, v(u(c))+548))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
t:
	if q != 0 {
		h = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	h = l
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	h = e
	goto b
f:
	x = 47
	y = Fn9470(m, e, x)
	a = m.M
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if O == x {
		goto u
	}
	o = 0
v:
	if o != 0 {
		f = o
		goto w
	}
	P = Fn9478(m, e)
	a = m.M
	f = e + P
w:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	R = 0
	*B(p.Add(a, u(f))) = b(R)
	Fn52413(m, c+540, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*B(p.Add(a, u(f))) = b(Q)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 551, 1))))
	if z < 0 {
		goto x
	}
	q = z
y:
	if q == 0 {
		l = e
		goto d
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))))
	if V < 0 {
		goto z
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = W
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 8)))
	*J(p.Add(a, u(c))) = aL
	l = f
	goto d
u:
	o = y
	goto v
x:
	q = U
	goto y
z:
	X = *I(p.Add(a, v(u(c))+584))
	Y = *I(p.Add(a, v(u(c))+588))
	Fn7948(m, c, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = f
		goto d
	}
	aa = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 540
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 67, 1))))
	if -1 < ab {
		goto A
	}
	ac = *I(p.Add(a, v(u(d))+56))
	ad = *I(p.Add(a, v(u(d))+64))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
A:
	ae = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < ae {
		goto B
	}
	af = *I(p.Add(a, v(u(d))+44))
	ag = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, af, ag&2147483647)
	a = m.M
B:
	ah = i(*S(p.Add(a, v(u(d))+43)))
	if -1 < ah {
		goto C
	}
	ai = *I(p.Add(a, v(u(d))+32))
	aj = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
C:
	ak = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < ak {
		goto D
	}
	al = *I(p.Add(a, v(u(d))+12))
	am = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, al, am&2147483647)
	a = m.M
D:
	an = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < an {
		goto E
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
h:
	k = aF
	goto i
j:
	s = aG
	goto k
n:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aK)
	goto o
}
func Fn52913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, o, H, K, q, c, r, s, L, f, N, O, P, Q, R i
	var S, T, d, t, g, w, x, U, y, V, W, X, z, Y, Z, aa i
	var ab, ac, ad, ae, h, j, e, A, l, C, D, af, E, ag, ah, ai i
	var F, aj, ak, n i
	_, _ = Y, aj
	G = m.G0
	b = G - 160
	m.G0 = b
	if l1 == 64 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 372, 4)))
	if K == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 4)))
	c = q + l1*112
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if s == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(r))+12))
	if u(L) <= u(l1) {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+l1<<2)), 0, 4)))
	if f == 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	P = Fn9471(m, N, O)
	a = m.M
	if P == 0 {
		n = f
		goto b
	}
	Fn58989(m, 1087955, 518332, 10659)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	return n
f:
	if h != 0 {
		n = h
		goto b
	}
	e = 50
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[38]))), 0, 1))))
	if A == 47 {
		goto g
	}
	if A == 92 {
		goto g
	}
	l = -1
	C = e + l
	if C != l {
		e = C
		goto i
	}
	D = l
j:
	if j != 0 {
		goto k
	}
	E = 878768
l:
	ag = *I(p.Add(a, v(u(l0))+504))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = E
	F = 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 11044
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = D + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 10679
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1
	*I(p.Add(a, u(b))) = 65536
	aj = Fn16056(m, 1, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	goto b
d:
	aa = *I(p.Add(a, v(u(l0))+504))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	ad = Fn53981(m, ab, ac, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
	j = c
	goto f
e:
	d = 50
m:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[38]))), 0, 1))))
	if t == 47 {
		goto h
	}
	if t == 92 {
		goto h
	}
	g = -1
	w = d + g
	if w != g {
		d = w
		goto m
	}
	x = g
n:
	if q != 0 {
		goto o
	}
	y = 878768
p:
	V = *I(p.Add(a, v(u(l0))+504))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = 11042
	z = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = x + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = 10667
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 2
	*I(p.Add(a, v(u(b))+80)) = 65536
	Y = Fn16056(m, 1, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
c:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 100, 4)))
	h = T
	j = 0
	goto f
a:
	return 0
h:
	x = d
	goto n
o:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	y = U
	goto p
g:
	D = e
	goto j
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	E = af
	goto l
}
func Fn53066(m *base.Module) {
	a := m.M
	var x, c, y, z, A, C, D, g, l, n, d, o, E, F, G, q i
	var H, K, L, N, O, P, Q, R, h, S, r, T, V, W, X, Y i
	var Z, aa, s, ab, ac, ad, ae, af, ag, ah, ai, aj, e, ak, t, al i
	var am, an, ao, ap, aq, ar, as, w, at, au, av, aw, f, ax, ay, az i
	var aA, aB, aC, aD i
	var aE, aF j
	_, _, _, _, _, _, _, _ = K, W, ac, al, av, ay, aA, aC
	x = m.G0
	c = x - 656
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA32(m, 0, 18514680, 18514684)))
	if 2 < u(y) {
		goto g
	}
	z = *I(p.Add(a, k[45]))
	A = Fn57192(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 10 {
		goto h
	}
g:
	D = *I(p.Add(a, k[39]))
	g = D + 72
	l = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA32(m, u(g), 4, 8)))
	if l == n {
		goto i
	}
	d = l
j:
	Fn53616(m, d)
	a = m.M
	Fn53616(m, d+20)
	a = m.M
	Fn53569(m, d+40)
	a = m.M
	o = d + 84
	if o != n {
		d = o
		goto j
	}
i:
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(E))
	F = i(*B(p.Add(a, k[40])))
	if F != 1 {
		goto d
	}
	G = i(*B(p.Add(a, k[42])))
	if G != 1 {
		goto k
	}
	q = Fn52838(m, c+344, 1, 12876)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4))) = 11150416
	K = Fn59015(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*B(p.Add(a, k[40])) = b(N)
d:
	Z = i(*B(p.Add(a, k[41])))
	if Z != 1 {
		goto e
	}
	aa = i(*B(p.Add(a, k[42])))
	if aa != 1 {
		goto l
	}
	s = Fn52838(m, c+184, 1, 13067)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4))) = 11150416
	ac = Fn59015(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	ag = 0
	*B(p.Add(a, k[41])) = b(ag)
e:
	ah = i(*B(p.Add(a, k[42])))
	if ah != 0 {
		goto n
	}
	ai = *I(p.Add(a, k[43]))
	if u(ai) < 2 {
		goto o
	}
n:
	aj = *I(p.Add(a, base.MemoryEA32(m, 0, 18516460, 18516464)))
	*I(p.Add(a, base.MemoryEA32(m, u(aj), 92, 96))) = 4
p:
	m.G0 = c + 656
	return
c:
	aC = Fn20532(m, c+172)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto p
f:
	*I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4))) = 11150336
	aA = Fn59015(m, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
h:
	f = Fn52838(m, c+496, 1, 13396)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(f), 156, 160))) = 4140
	*I(p.Add(a, v(u(f))+152)) = 518332
	*I(p.Add(a, u(f))) = 11200404
	ay = Fn59017(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 340, 344))) = 4158
	*I(p.Add(a, v(u(c))+336)) = 518332
	aE = *J(p.Add(a, v(u(c))+336))
	*J(p.Add(a, v(u(c))+8)) = aE
	Fn52839(m, 18516420, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn58510(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto q
	}
	R = 0
	*B(p.Add(a, k[40])) = b(R)
q:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18516420), 4))), u(h))
	S = base.AtomicLoad32_8u(m, h, i(18516448))
	if S != 1 {
		goto r
	}
	r = 0
	base.AtomicStore32_8(m, r, i(18516448), r)
	T = *I(p.Add(a, base.MemoryEA32(m, 0, 18516424, 18516428)))
	Fn57688(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *I(p.Add(a, k[46]))
	*I(p.Add(a, k[46])) = X + 1
r:
	Fn54954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
l:
	ae = Fn58507(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	goto m
o:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 172, 176))) = 10213084
	*I(p.Add(a, base.MemoryEA32(m, u(c), 176, 180))) = 0
	e = Fn27255(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 180, 184))) = e
	t = *I(p.Add(a, base.MemoryEA32(m, u(e), 6944, 6948)))
	if t == 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+176)) = t
s:
	*I(p.Add(a, v(u(e))+v(k[44]))) = c + 172
	al = Fn54229(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	Fn58561(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = i(*B(p.Add(a, k[47])))
	if ao != 0 {
		goto t
	}
	Fn58989(m, 467305, 518332, 4201)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	au = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn20532(m, c+172)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
t:
	aq = i(*B(p.Add(a, k[48])))
	if aq != 0 {
		goto c
	}
	ar = Fn57438(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto c
	}
	w = Fn52838(m, c+20, 2, 13899)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn53849(m *base.Module, l0 int32) {
	a := m.M
	var av, F, e, aw, ax, ay, G, n, c, az, aA, aB, aC, aD, K, o i
	var q, aE, aF, aG, b, L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, g, r, s, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, N, ba, bb, bc, bd, be i
	var t, bf, bg, O, w, P, bh, Q, R, S, x, T, bi, W, X, y j
	var Y, f, l, d, Z, aa, ab, ac, ad, ae, af, z, bj, ag, ah, ai j
	var bk, bl, A, aj, bm, ak, al, am, C, an, bn, ao, ap, bo, D, aq j
	var E, bp, ar, as, bq, at, au, br j
	_, _, _, _, _ = aE, aT, aV, a0, ba
	av = m.G0
	F = 16
	e = av - F
	m.G0 = e
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 37, 1))))
	if ax&F != 0 {
		goto a
	}
	ay = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if ay != 1 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(216), 4)))))
	if c == 0 {
		goto a
	}
	az = *I(p.Add(a, u(l0)))
	if az != c {
		goto f
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if aA&2 != 0 {
		goto g
	}
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(208), 8)))))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aB != 1 {
		goto d
	}
	if t&281474976710656 != 0 {
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if aC != base.I32_wrap_i64(t) {
		goto d
	}
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 2))))
	K = 65535
	if aD&K != base.I32_wrap_i64(j(v(t)>>32))&K {
		goto d
	}
	bf = *J(p.Add(a, u(c)))
	bg = j(*U(p.Add(a, v(u(c))+24)))
	O = 0
	w = O
	o = 14870720
	P = O
h:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(bg)>>(uint(w)%64)))&255<<6)), 0, 8)))
	Q = bh ^ P
	R = w + 8
	if R != 64 {
		w = R
		o = o + 8
		P = Q
		goto h
	}
	S = 0
	x = S
	q = 14870720
	T = S
i:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(Q^bf)>>(uint(x)%64)))&255<<6)), 0, 8)))
	W = bi ^ T
	X = x + 8
	if X != 64 {
		x = X
		q = q + 8
		T = W
		goto i
	}
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	Y = 0
	f = 4294967295
	l = W & f
	d = 32
	Z = j(v(l) >> (uint(d) % 64))
	aa = j(v(y) >> (uint(d) % 64))
	ab = l & f
	ac = y & f
	ad = ab * ac
	ae = j(v(ad)>>(uint(d)%64)) + ab*aa
	af = ae&f + Z*ac
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = Y*y + Y*l + Z*aa + j(v(ae)>>(uint(d)%64)) + j(v(af)>>(uint(d)%64))
	*J(p.Add(a, u(e))) = af<<(uint(d)%64) | ad&f
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	z = *J(p.Add(a, k[49]))
	bj = *J(p.Add(a, v(u(e))+8))
	ag = l - z*bj
	if v(ag) < v(z) {
		goto j
	}
	ah = z
k:
	b = aG + base.I32_wrap_i64(ag-ah)*192
	L = 536870912
	aH = 0
	aI = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(L), base.Ui32(aH)))
	if aI != L {
		goto l
	}
	aJ = m.G1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(aK))
	aL = 1
	base.AtomicStore32_8(m, b, i(5), aL)
e:
	aW = 1730
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 2))) = h(aW)
	*I(p.Add(a, v(u(b))+44)) = 518928
	aX = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if aX != 1 {
		goto c
	}
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(216), 4)))))
	if aY == 0 {
		goto c
	}
	ai = 0
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	bk = *J(p.Add(a, u(c)))
	bl = j(*U(p.Add(a, v(u(c))+24)))
	r = 14870720
	A = ai
	aj = ai
m:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(r+base.I32_wrap_i64(j(v(bl)>>(uint(A)%64)))&255<<6)), 0, 8)))
	ak = bm ^ aj
	al = A + 8
	if al != 64 {
		r = r + 8
		A = al
		aj = ak
		goto m
	}
	am = 0
	s = 14870720
	C = am
	an = am
n:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(ak^bk)>>(uint(C)%64)))&255<<6)), 0, 8)))
	ao = bn ^ an
	ap = C + 8
	if ap != 64 {
		s = s + 8
		C = ap
		an = ao
		goto n
	}
	a0 = 0
	bo = *J(p.Add(a, k[50]))
	D = 0
	aq = ao & 4294967295
	Fn9611(m, g, bo, D, aq, D)
	a = m.M
	a1 = *I(p.Add(a, k[51]))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	E = *J(p.Add(a, k[49]))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	ar = aq - E*bp
	if v(ar) < v(E) {
		goto o
	}
	as = E
p:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+base.I32_wrap_i64(ar-as)*192)), 128, 4)))
	m.G0 = g + 16
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	a4 = Fn53850(m, G)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn53864(m, a3, bq, G, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		goto c
	}
	a8 = 0
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if a9&16 == a8 {
		goto c
	}
	N = 0
	ba = 18452056
	at = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, N, i(18452056), 8)))))
	au = at + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, N, i(18452056), 8))), v(au))
	br = *J(p.Add(a, base.MemoryEA(m, 0, 18452064, 8)))
	if at < br {
		goto c
	}
	*J(p.Add(a, k[52])) = au
c:
	Fn53829(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	return
g:
	Fn58989(m, 1411894, 518928, 1724)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 37127, 518928, 1723)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn53851(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto a
l:
	aM = base.AtomicLoad32_8u(m, b, i(5))
	if aM != 1 {
		goto a
	}
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4)))))
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+376)), 0, 4)))
	if aN != aP {
		goto a
	}
	aQ = 0
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aR == aQ {
		goto q
	}
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aS != -268435456 {
		goto r
	}
q:
	aT = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto e
j:
	ah = 0
	goto k
r:
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if -536870912 < aU {
		goto a
	}
	aV = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto e
o:
	as = D
	goto p
b:
	return
}
func Fn54114(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, d, f, D, g, E, F, q, G, c, H, K, L, N, O i
	var P, Q, R, T, r, s, U, V, W, h, t, e, X, Y, Z, aa i
	var ab, w, ac, ad, ae, af, ag, ah, ai, x, y, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, l, n i
	var o, z, A, ax, ay, az j
	C = m.G0
	b = C - 96
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if f == 0 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 33, 1))))
	if D&4 == 0 {
		goto c
	}
	o = *J(p.Add(a, v(u(d))+8))
	if 18446744069414584319 < v(o) {
		goto i
	}
	g = -64
j:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[53]))), 0, 8)))
	if o == z {
		goto k
	}
	if g != 0 {
		g = g + 8
		goto j
	}
k:
	if o != z {
		goto l
	}
i:
	E = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = E
	*I(p.Add(a, v(u(b))+16)) = 9359917
	Fn52178(m, 1877, 0, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	l = 195
e:
	*I(p.Add(a, u(l0))) = 0
	n = l
f:
	m.G0 = b + 96
	return n
m:
	ar = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < ar {
		goto n
	}
	as = *I(p.Add(a, v(u(b))+64))
	at = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, as, at&2147483647)
	a = m.M
n:
	au = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < au {
		goto d
	}
	av = *I(p.Add(a, v(u(b))+80))
	aw = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, av, aw&2147483647)
	a = m.M
	goto d
b:
	ak = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < al {
		goto o
	}
	am = *I(p.Add(a, v(u(b))+64))
	an = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, am, an&2147483647)
	a = m.M
o:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < ao {
		goto p
	}
	ap = *I(p.Add(a, v(u(b))+80))
	aq = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
a:
	return 0
q:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ac {
		goto r
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
r:
	af = *I(p.Add(a, v(u(b))+80))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	ah = *I(p.Add(a, v(u(b))+64))
	ai = i(*S(p.Add(a, v(u(b))+75)))
	if ai < 0 {
		goto s
	}
	x = b + 64
t:
	*I(p.Add(a, v(u(b))+36)) = x
	if ag < 0 {
		goto u
	}
	y = b + 80
v:
	*I(p.Add(a, v(u(b))+32)) = y
	Fn52178(m, 1877, 0, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto m
c:
	ay = *J(p.Add(a, v(u(d))+8))
	if 18446744069414584319 < v(ay) {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	R = Fn53374(m, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	r = 197
	s = *I(p.Add(a, u(l0)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 49, 1))))
	if U&32 != 0 {
		l = r
		goto e
	}
	V = *I(p.Add(a, v(u(s))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = V
	Fn52178(m, 1812, 0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = r
	goto e
l:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = q
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = q
	*J(p.Add(a, v(u(b))+64)) = A
	G = *I(p.Add(a, v(u(d))+20))
	c = Fn9646(m, b+52, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn54115(m, c, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto q
	}
	L = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < N {
		goto w
	}
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto b
g:
	h = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 348, 4)))
	if t == h {
		n = h
		goto f
	}
	e = t
x:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if X&4 != 0 {
		goto h
	}
	Y = *I(p.Add(a, v(u(e))+24))
	Z = Fn53374(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	Fn53974(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	if w != 0 {
		e = w
		goto x
	}
	n = h
	goto f
s:
	x = ah
	goto t
u:
	y = af
	goto v
}
func Fn55559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, c, E, F, G, H, l, f, K, o, d, L, q, r, N, s i
	var O, P, Q, R, S, t, g, T, V, W, X, Y, w, Z, aa, ab i
	var ac, x, ad, ae, af, ag, h, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, y, z, au, av, n, aw, ax, ay, az, aA, aB, e i
	var aC, aD, A, aE, C, aF, aG, aH j
	_, _, _, _, _, _ = Q, ai, al, as, au, aA
	D = m.G0
	c = D - 192
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 1109
	*I(p.Add(a, v(u(c))+180)) = 514833
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = l1
	aC = *J(p.Add(a, v(u(c))+180))
	*J(p.Add(a, v(u(c))+8)) = aC
	Fn52839(m, l0, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6748, 4)))
	if F == 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+v(k[54])))
	*I(p.Add(a, v(u(l0))+v(k[54]))) = G + -1
e:
	H = *I(p.Add(a, v(u(l0))+v(k[55])))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = H + -1
	l = l0 + l2*52
	f = l + 68
	Fn55560(m, l0, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if o == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 4)))
	if L == 0 {
		goto c
	}
	aD = *J(p.Add(a, v(u(d))+408))
	A = aD + base.I64_extend_i32_u(o)
	aE = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 420, 4))))
	C = A & (0 - aE)
	*J(p.Add(a, v(u(d))+408)) = A - C
	aF = *J(p.Add(a, v(u(d))+384))
	*J(p.Add(a, v(u(d))+384)) = j(v(C)>>20) + aF
c:
	*I(p.Add(a, v(u(f))+48)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4))) = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(q)
	if q != 0 {
		goto f
	}
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(r))
	N = base.AtomicLoad32_8u(m, l0, i(28))
	if N != 1 {
		e = r
		goto b
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(28), s)
	O = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = R + 1
	e = s
b:
	m.G0 = c + 192
	return e
a:
	return 0
f:
	S = *I(p.Add(a, v(u(l0))+v(k[55])))
	if S == 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+179)) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+32)) = 11163488
	*I(p.Add(a, v(u(c))+28)) = 23453
	g = Fn9012(m, 12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = c + 172
	*I(p.Add(a, v(u(g))+4)) = c + 188
	*I(p.Add(a, v(u(c))+20)) = g
	V = Fn55003(m, 100, 1800, 5, c+20, l0, c+179)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	ac = *I(p.Add(a, v(u(c))+32))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if x == 0 {
		goto h
	}
	ad = *I(p.Add(a, v(u(c))+20))
	m.T0[x].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
h:
	if V != 0 {
		goto j
	}
	ag = i(*B(p.Add(a, v(u(c))+179)))
	if ag != 1 {
		goto d
	}
	h = Fn52838(m, c+20, 3, 11975)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	ai = Fn9639(m, h+4, 58127, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	au = Fn59015(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(n))
	aw = base.AtomicLoad32_8u(m, l0, i(28))
	if aw != 1 {
		e = n
		goto b
	}
	ax = 0
	base.AtomicStore32_8(m, l0, i(28), ax)
	ay = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = aB + 1
	e = n
	goto b
d:
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(an))
	ao = base.AtomicLoad32_8u(m, l0, i(28))
	if ao != 1 {
		goto l
	}
	ap = 0
	base.AtomicStore32_8(m, l0, i(28), ap)
	aq = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = at + 1
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6756, 4)))
	z = y & -2
	e = base.B2i32(y == 13417) | (base.B2i32(z == 1160) | base.B2i32(z == 1158))
	goto b
g:
	X = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if w == 0 {
		goto m
	}
	Z = *I(p.Add(a, v(u(c))+20))
	m.T0[w].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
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
i:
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
k:
	ak = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn59015(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
}
func Fn56418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, c, ab, y, s, ac, n, ad, z, f, A, ae, af, C, ag, D i
	var E, ah, ai, aj, d, t, g, F, G, ak, al, am, K, L, an, ao i
	var ap, N, aq, O, ar, P, Q, as, at, au, R, S, av, T, o, q i
	var aw, ax, W, ay, az, aA, aB, aC, aD, w, aE, X, aF, aG, aH, aI i
	var r, aJ, aK, Y i
	var Z, aL, x, aM, aN, l, e, aO, aP, aQ j
	_, _, _, _, _, _ = ae, ah, ak, an, aH, aJ
	aa = m.G0
	c = aa - 1168
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	Y = 10
f:
	m.G0 = c + 1168
	return Y
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32956, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 100, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ac != 0 {
		goto d
	}
	n = *I(p.Add(a, k[56]))
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(64), 8)))))
	if -1 < Z {
		x = Z
		goto g
	}
	aL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(72), 8)))))
	x = aL
g:
	aM = base.I64_div_u_s(x, j(496))
	aN = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(2752), 8)))))
	if v(x+aM<<4+12) <= v(aN) {
		goto d
	}
	Fn57126(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
d:
	z = c + 32
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	A = c + 44
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = l
	*I(p.Add(a, v(u(c))+28)) = A
	ae = 36
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	C = 1
	ag = af + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(ag))
	D = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	E = c + 588
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = l
	*I(p.Add(a, v(u(c))+572)) = E
	ah = 580
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	aj = ai + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(aj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
	d = c + 24
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	F = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	G = c + 588
	*I(p.Add(a, v(u(d))+548)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	*I(p.Add(a, u(F))) = G
	ak = 556
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	am = al + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(am))
	*J(p.Add(a, u(d))) = e
	K = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	L = c + 44
	*I(p.Add(a, v(u(d))+4)) = L
	*I(p.Add(a, u(K))) = L
	an = 12
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ap = ao + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ap))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 2372
	*I(p.Add(a, v(u(c))+1160)) = 518209
	aO = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = aO
	N = y + 472
	Fn58611(m, N, 0, c+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = Fn53755(m, c+24, 8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 128
	P = 0
	*I(p.Add(a, v(u(c))+20)) = P
	Q = Fn53299(m, c+20, s, l2, P, c+24, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+20))
	if Q&base.B2i32(at == l2) != 0 {
		goto h
	}
	if Q != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+20)) = 0
i:
	Fn57561(m, c+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = 14
	S = *I(p.Add(a, v(u(c))+20))
	if S == 0 {
		r = R
		goto c
	}
	Fn53483(m, s, S)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = R
c:
	aJ = Fn53157(m, c+24)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		Y = r
		goto f
	}
b:
	return 0
a:
	aG = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = Fn53157(m, c+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto b
h:
	if l1 != 0 {
		goto j
	}
	T = 16432
k:
	o = l0 + T
	q = 1
l:
	if u(q) <= u(l2) {
		goto m
	}
	w = 10
n:
	Fn57561(m, c+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+20))
	if X == 0 {
		r = w
		goto c
	}
	Fn53483(m, s, X)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = w
	goto c
j:
	T = 36
	goto k
m:
	*J(p.Add(a, v(u(c))+1160)) = 0
	aw = *I(p.Add(a, v(u(l0))+v(k[57])))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 100, 4)))
	W = Fn54449(m, ax, l1, c+1160, c+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if W != 10 {
		w = W
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16384, 4)))
	if u(az) < 2049 {
		goto o
	}
	Fn58989(m, 805851, 518209, 2296)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(16388), 4)))))
	aC = *I(p.Add(a, v(u(o))+v(k[58])))
	aD = base.I32_rem_u_s(aB+q, aC)
	aP = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+aD<<3)), 0, 8))) = aP
	q = q + 1
	goto l
}
func Fn57124(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, b, N, O, P, w, Q, R, S, T, W, X, x, Y, l, y i
	var e, z, n, A, o, q, Z, f, C, g, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, D, aq, ar, as, at, au i
	var av, aw, c i
	var d, ax, E, h, F, ay, r, az, s, aA, aB, t, G, H, aC, aD j
	var aE, aF, K, aG, aH j
	_, _, _ = W, am, av
	L = m.G0
	b = L - 32
	m.G0 = b
	N = base.AtomicLoad32_8u(m, l0, i(2745))
	if N == 1 {
		goto g
	}
	c = 0
b:
	m.G0 = b + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 828
	*I(p.Add(a, v(u(b))+16)) = 510257
	ax = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ax
	Fn52839(m, l0+2688, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2744, 1))))
	E = *J(p.Add(a, v(u(l0))+2728))
	h = *J(p.Add(a, v(u(l0))+2720))
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(w))
	Q = base.AtomicLoad32_8u(m, l0, i(2716))
	if Q != 1 {
		goto h
	}
	R = 0
	base.AtomicStore32_8(m, l0, i(2716), R)
	S = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = X + 1
h:
	if v(h) <= v(d) {
		c = w
		goto b
	}
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < F {
		r = F
		goto i
	}
	ay = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	r = ay
i:
	az = base.I64_div_u_s(r, j(496))
	s = r + az<<4 + 12
	if v(s) < v(h) {
		goto j
	}
	aA = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2760), 8)))))
	aB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2776), 8)))))
	if v(E) <= v(d) {
		goto e
	}
	if v(h) < v(E) {
		goto e
	}
	c = 1
	goto b
a:
	return 0
k:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2872, 8)))
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(ap))
	D = base.B2i32(999999999 < aF-aH) | base.B2i32(v(K) < v(h))
	aq = base.AtomicLoad32_8u(m, l0, i(1628))
	if aq != 1 {
		c = D
		goto b
	}
	ar = 0
	base.AtomicStore32_8(m, l0, i(1628), ar)
	as = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto l
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = aw + 1
	c = D
	goto b
j:
	Fn58989(m, 260146, 510257, 841)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = aB + aA
	G = base.I64_div_u_s(t, j(496))
	H = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1712), 8)))))
	x = base.B2i32(v(H) <= v(s-d+t+G<<4+12))
	if v(H) <= v(s-d+t+G<<4+12) {
		c = x
		goto b
	}
	if P&1 == 0 {
		c = x
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 869
	*I(p.Add(a, v(u(b))+24)) = 510257
	aC = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = aC
	Fn52839(m, l0+1600, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1648)), 4, 4)))
	y = l0 + 1656
	if l == y {
		C = l
		goto f
	}
	e = l
m:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(d) < v(aD) {
		goto n
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	if v(d) < v(aE) {
		C = e
		goto f
	}
n:
	z = *I(p.Add(a, v(u(e))+4))
	if z == 0 {
		goto o
	}
	n = z
p:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if A != 0 {
		n = A
		goto p
	}
	f = n
q:
	if f != y {
		e = f
		goto m
	}
	g = f
r:
	if g != l0+1656 {
		goto s
	}
	Fn58989(m, 1470443, 510257, 872)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto c
	}
d:
	af = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(ag))
	ah = base.AtomicLoad32_8u(m, l0, i(1628))
	if ah != 1 {
		goto t
	}
	ai = 0
	base.AtomicStore32_8(m, l0, i(1628), ai)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto u
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = an + 1
t:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
s:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	if ab != 1 {
		goto v
	}
	Fn58989(m, 475401, 510257, 873)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	goto c
f:
	g = C
	goto r
o:
	o = e
w:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != Z {
		o = q
		goto w
	}
	f = q
	goto q
v:
	aF = Fn7923(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if v(d) < v(K) {
		goto k
	}
	Fn58989(m, 260729, 510257, 877)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto c
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57884(m *base.Module, l0 int32) {
	a := m.M
	var c, w, x, e, af, y, ag, z, f, A, ah, g, C, ai, aj, ak i
	var D, E, al, h, F, am, j, G, an, H, d, ao, ap, J, aq, ar i
	var k, K, L, as, N, at, au, av, O, aw, ax, ay, P, Q, az, R i
	var l, aA, S, T, n, aB, U, V, o, aC, W, X, q, aD, Y, Z i
	var r, aE, aa, ab, s, aF, ac, ad, t, aG, ae, aH, aI, aJ i
	if l0 == 0 {
		goto b
	}
	c = l0
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch w + -1 {
	case 0, 10, 11, 15, 16, 20, 21, 22, 25, 28:
		goto b
	case 1:
		goto d
	case 2, 4, 6, 13, 14, 17, 18, 19, 23, 24, 27:
		goto e
	case 3:
		goto f
	case 5:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 12:
		goto k
	case 26:
		goto l
	default:
	}
	switch w + -1042 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	case 7:
		goto p
	}
e:
	Fn58989(m, 0, 513991, 504)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 842102, 513991, 398)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	Fn58325(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
p:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if ad == 0 {
		goto b
	}
	t = ad
r:
	Fn57884(m, t)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if ae != 0 {
		t = ae
		goto r
	}
	goto b
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if ab == 0 {
		goto b
	}
	s = ab
s:
	Fn57884(m, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if ac != 0 {
		s = ac
		goto s
	}
	goto b
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if Z == 0 {
		goto b
	}
	r = Z
t:
	Fn57884(m, r)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aa != 0 {
		r = aa
		goto t
	}
	goto b
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if T == 0 {
		goto u
	}
	n = T
v:
	Fn57884(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if U != 0 {
		n = U
		goto v
	}
u:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if V == 0 {
		goto w
	}
	o = V
x:
	Fn57884(m, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if W != 0 {
		o = W
		goto x
	}
w:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if X == 0 {
		goto b
	}
	q = X
y:
	Fn57884(m, q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if Y != 0 {
		q = Y
		goto y
	}
	goto b
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if R == 0 {
		goto b
	}
	l = R
z:
	Fn57884(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if S != 0 {
		l = S
		goto z
	}
	goto b
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if J == 0 {
		goto A
	}
	Fn55925(m, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
A:
	ar = i(*B(p.Add(a, v(u(c))+38)))
	if ar != 1 {
		goto B
	}
	k = c + 56
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 140, 4)))
	Fn9058(m, as)
	a = m.M
	*I(p.Add(a, v(u(L))+140)) = K
	N = *I(p.Add(a, u(k)))
	if N == K {
		goto C
	}
	Fn9058(m, N)
	a = m.M
C:
	*I(p.Add(a, u(k))) = 0
	at = 0
	*B(p.Add(a, v(u(c))+38)) = b(at)
B:
	au = *I(p.Add(a, v(u(c))+44))
	Fn57884(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+48))
	if O == 0 {
		goto D
	}
	Fn57885(m, O)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = 0
D:
	ax = *I(p.Add(a, v(u(c))+52))
	Fn57884(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = 0
	*I(p.Add(a, v(u(c))+52)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if Q == P {
		goto b
	}
	Fn57885(m, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+116)) = 0
	return
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	Fn59059(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if F == 0 {
		goto E
	}
	j = F
F:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	Fn59057(m, h, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		j = G
		goto F
	}
E:
	H = c + 304
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4)))
	if d == 0 {
		goto G
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn57886(m, H, ao)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57886(m, H, ap)
	a = m.M
	Fn9058(m, d)
	a = m.M
G:
	return
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn57884(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(c))+48)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if E == D {
		goto b
	}
	Fn57885(m, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+100)) = 0
	return
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	g = A
H:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C != 0 {
		g = C
		goto H
	}
	goto b
i:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if ag != 8476583 {
		goto q
	}
	*I(p.Add(a, v(u(c))+36)) = 123461526
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if z != 0 {
		c = z
		goto c
	}
	goto b
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if x == 0 {
		goto b
	}
	e = x
I:
	Fn57884(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if y != 0 {
		e = y
		goto I
	}
	goto b
a:
	return
}
func Fn58084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, g, h, j, o, z, q, X, Y, Z, aa, A, C, D, ab, ac i
	var ad, ae, af, e, k, ag, ah, ai, aj, f, E, ak, al, l, am, F i
	var r, G, s, H, J, t, n, an, w, x, K, L, ao, N, O, ap i
	var y, P, Q, aq, R, S, ar, as, c, d, T, U, V, at i
	W = m.G0
	g = W - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = h & 255
	if j != 6 {
		goto e
	}
	o = l3
	z = l4
f:
	q = z + -1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+l1)), 0, 1))) = b(X)
	if q != 0 {
		o = o + 1
		z = q
		goto f
	}
	Y = i(*B(p.Add(a, v(u(l0))+13)))
	if Y&2 != 0 {
		goto g
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	aa = Z ^ 128
	*B(p.Add(a, u(l1))) = b(aa)
g:
	T = l1
	U = l4
	V = l1 + l4
h:
	*I(p.Add(a, v(u(l0))+8)) = U
	at = 0
	*B(p.Add(a, v(u(l0))+4)) = b(at)
	*I(p.Add(a, u(l0))) = T
	m.G0 = g + 16
	return V
e:
	if j == 1 {
		goto i
	}
	if h&247 != 4 {
		goto j
	}
i:
	A = *I(p.Add(a, v(u(l0))+12))
	if A&255 != 15 {
		goto k
	}
	if A&4096 != 0 {
		goto l
	}
	C = 1
m:
	if l2 != 0 {
		goto n
	}
	D = 2
o:
	ab = Fn58081(m, g+12, l3, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(g))+12))
	c = ab
	d = ad
a:
	T = c
	U = d
	V = l1
	goto h
b:
	c = l3
	d = 0
	goto a
j:
	if l5 == 0 {
		goto d
	}
	if j != 13 {
		goto d
	}
	r = i(u(h)>>24) & 31
	G = 5
	s = base.I32_div_u_s(r, G)
	if (r-s*G)&255 != 1 {
		c = l3
		d = l4
		goto a
	}
	if u(r) < 10 {
		c = l3
		d = l4
		goto a
	}
	H = i(u(h) >> 8)
	J = 65535
	t = base.I32_div_u_s(H&J, s)
	if (H-t*s)&J != 0 {
		goto p
	}
	if u(l4) <= u(t) {
		c = l3
		d = l4
		goto a
	}
	n = l4
q:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+n+-1)), 0, 1))))
	if an != 32 {
		c = l3
		d = n
		goto a
	}
	w = n + -1
	if u(t) < u(w) {
		n = w
		goto q
	}
	c = l3
	d = w
	goto a
k:
	ae = base.I32_rem_u_s(i(u(h)>>24)&31, i(5))
	switch ae + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		goto t
	}
	Fn58989(m, 0, 511683, 466)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = 2
	goto m
n:
	D = C
	goto o
c:
	return 0
r:
	if l4 == 0 {
		goto b
	}
	l = l4
u:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+l+-1)), 0, 1))))
	if am != 32 {
		c = l3
		d = l
		goto a
	}
	F = l + -1
	if F == 0 {
		goto b
	}
	l = F
	goto u
s:
	f = l4 & -2
v:
	if f == 0 {
		goto b
	}
	E = l3 + f
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-2)), 0, 1))))
	if ak != 0 {
		c = l3
		d = f
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-1)), 0, 1))))
	if al == 32 {
		f = f + -2
		goto v
	}
	c = l3
	d = f
	goto a
t:
	e = l4 & -4
w:
	if e == 0 {
		goto b
	}
	k = l3 + e
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 1))))
	if ag != 0 {
		c = l3
		d = e
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-3)), 0, 1))))
	if ah != 0 {
		c = l3
		d = e
		goto a
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-2)), 0, 1))))
	if ai != 0 {
		c = l3
		d = e
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-1)), 0, 1))))
	if aj == 32 {
		e = e + -4
		goto w
	}
	c = l3
	d = e
	goto a
p:
	Fn58989(m, 1455831, 511683, 522)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l2 == 0 {
		c = l3
		d = l4
		goto a
	}
	if j != 5 {
		goto x
	}
	x = l4
	K = 0
y:
	L = 8
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+-9+x)), 0, 1))))
	N = K<<(uint(L)%32) | ao
	O = x + -1
	if O != L {
		x = O
		K = N
		goto y
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3+l4+-8)), 0, 4)))
	c = ap
	d = N
	goto a
x:
	if 2 < u(j+-14) {
		c = l3
		d = l4
		goto a
	}
	y = l4
	P = 0
z:
	Q = 8
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+-9+y)), 0, 1))))
	R = P<<(uint(Q)%32) | aq
	S = y + -1
	if S != Q {
		y = S
		P = R
		goto z
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l3+l4+-8)), 0, 4)))
	c = ar
	d = R
	goto a
}
func Fn58193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, d, A, C, c, D, q, E, l, F, G, n, H, r, K i
	var e, L, N, O, P, Q, R, S, T, V, s, W, X, f, Y, Z i
	var g, aa, t, ab, ac, o, ad, w, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, ay, az, aA i
	var x, aB, aC, aD, aE j
	_, _, _, _, _, _, _, _ = F, H, O, Y, ad, al, an, ap
	y = l2
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, A, i(84), 4))), base.Ui32(i(1))))
	c = Fn9055(m, 56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(q)
	*I(p.Add(a, u(c))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = E
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	if l == q {
		goto f
	}
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(i(1))))
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = G
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	if n == 0 {
		goto g
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(i(1))))
g:
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = x
	*I(p.Add(a, v(u(c))+24)) = l0
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(r)
	*I(p.Add(a, v(u(c))+48)) = r
	K = 1
	*B(p.Add(a, v(u(c))+44)) = b(K)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	e = Fn9012(m, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	*I(p.Add(a, u(e))) = 11195540
	*J(p.Add(a, v(u(e))+4)) = 0
	*B(p.Add(a, v(u(c))+4)) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	f = *I(p.Add(a, v(u(l0))+60))
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = e
	*I(p.Add(a, v(u(d))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 951
	*I(p.Add(a, v(u(d))+24)) = 517356
	aD = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, u(d))) = aD
	Fn52839(m, f+8, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	g = Fn9055(m, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if g != 0 {
		goto i
	}
	t = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = Fn9036(m, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9706628
	Fn9040(m, s, 9706744, 3542)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	N = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	if N != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	O = Fn9042(m, i(aB))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn58194(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9045(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		{
			m.ExcTag = u(S)
			m.ExcVals[0] = v(aC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *I(p.Add(a, v(u(d))+20))
	if h == 0 {
		goto d
	}
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if ar != 0 {
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	m.T0[at].(func(*base.Module, i))(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn7929(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if aw != 0 {
		goto k
	}
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	m.T0[ay].(func(*base.Module, i))(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	m.G0 = d + 32
	return
l:
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = aq + 1
	goto c
b:
	ak = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	al = Fn58195(m, d+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn58195(m, d+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	*I(p.Add(a, v(u(g))+8)) = c
	o = 1
	ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o)))
	*I(p.Add(a, v(u(g))+4)) = f + 40
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	*I(p.Add(a, u(g))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = g
	*I(p.Add(a, v(u(f))+40)) = g
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	*I(p.Add(a, v(u(f))+48)) = ae + o
	af = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), u(af))
	ag = base.AtomicLoad32_8u(m, f, i(36))
	if ag != o {
		goto c
	}
	ah = 0
	base.AtomicStore32_8(m, f, i(36), ah)
	ai = *I(p.Add(a, v(u(f))+12))
	Fn57688(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto l
	goto a
}
func Fn58329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, c, f, w, o, Q, d, R, g, S, T, U, V, W, X, Y i
	var x, y, Z, k, aa, e, ab, h, ac, ad, ae, af, ag, ah, ai, z i
	var q, r, aj, ak, l, al, n, am, an, A, ao, C, ap, aq, ar, D i
	var s, E, F, G, as, at, au, av, K, t, L, N, aw, ax, ay, az i
	var O, aA i
	var aB, aC j
	P = m.G0
	c = P - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if w == 0 {
		goto e
	}
	o = w
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if R != 14 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if g == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = T
	U = i(*B(p.Add(a, v(u(g))+16)))
	*B(p.Add(a, v(u(d))+16)) = b(U)
	V = i(*B(p.Add(a, v(u(d))+17)))
	W = i(*B(p.Add(a, v(u(g))+17)))
	X = V&252 | W&3
	*B(p.Add(a, v(u(d))+17)) = b(X)
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	if x != 0 {
		o = x
		goto f
	}
e:
	y = *I(p.Add(a, v(u(l0))+176))
	if y == 0 {
		goto h
	}
	Z = *I(p.Add(a, v(u(l0))+184))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 2))))
	if u(k) <= u(Z) {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+172))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aa+k<<2+-4)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ab != 14 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if h == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	*I(p.Add(a, v(u(e))+20)) = ad
	ae = i(*B(p.Add(a, v(u(h))+16)))
	*B(p.Add(a, v(u(e))+16)) = b(ae)
	af = i(*B(p.Add(a, v(u(e))+17)))
	ag = i(*B(p.Add(a, v(u(h))+17)))
	ah = af&252 | ag&3
	*B(p.Add(a, v(u(e))+17)) = b(ah)
b:
	if k == 0 {
		goto j
	}
	z = 0
	q = z
	r = z
k:
	aj = *I(p.Add(a, v(u(l0))+176))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	l = ak + q
	al = *I(p.Add(a, v(u(l0))+172))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(al+r)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = an
	A = 4
	ao = i(*B(p.Add(a, v(u(n))+16)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+A)), 0, 1))) = b(ao)
	C = l + 5
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aq = i(*B(p.Add(a, v(u(n))+17)))
	ar = ap&252 | aq&3
	*B(p.Add(a, u(C))) = b(ar)
	D = r + A
	if k<<2 != D {
		q = q + 20
		r = D
		goto k
	}
j:
	*I(p.Add(a, v(u(l0))+96)) = 1
	s = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+140)) = s
	E = l0 + 8
	F = *I(p.Add(a, v(u(l0))+156))
	G = *I(p.Add(a, v(u(l0))+176))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 49, 1))))
	if at&128 == 0 {
		goto l
	}
	Fn54359(m, f, F, G, s, E, 512284, 1230, l2, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
m:
	K = 0
	*I(p.Add(a, v(u(l0))+144)) = K
	*B(p.Add(a, v(u(l0))+100)) = b(K)
	*I(p.Add(a, v(u(l0))+136)) = 3
n:
	aA = 1
	*B(p.Add(a, v(u(l0))+169)) = b(aA)
	m.G0 = c + 32
	return
g:
	Fn57876(m, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto c
	}
a:
	return
h:
	t = i(*B(p.Add(a, v(u(l0))+168)))
	if t != 0 {
		goto o
	}
	L = 3
p:
	*I(p.Add(a, v(u(l0))+140)) = L
	*I(p.Add(a, v(u(l0))+96)) = 1
	N = l0 + 8
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 49, 1))))
	if ax&128 == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 565
	*I(p.Add(a, v(u(c))+24)) = 338747
	aB = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = aB
	Fn54362(m, t, f, N, 0, c+16, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	O = 0
	*I(p.Add(a, v(u(l0))+144)) = O
	*B(p.Add(a, v(u(l0))+100)) = b(O)
	*I(p.Add(a, v(u(l0))+136)) = 3
	goto n
i:
	Fn57876(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	Fn54348(m, f, F, G, s, 1, E, l1, 512284, 1230, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto m
o:
	L = 1
	goto p
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 568
	*I(p.Add(a, v(u(c))+24)) = 338747
	aC = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aC
	Fn54360(m, t, f, 1, N, 0, c+8, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn58704(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, c, V, g, y, W, X, Y, n, Z, aa, ab, ac, ad, o, ae i
	var af, ag, e, ah, s, ai, aj, z, ak, al, A, f, C, t, am, D i
	var E, w, F, G, K, d, an, ao, L, ap, aq, x, q, N, ar, as i
	var at, au, av, O, aw, ax, ay, az, aA, aB, aC, r, aD, P, Q, R i
	var aE, aF, aG, aH, aI, l, aJ, aK i
	var S, T, aL j
	_, _, _, _, _, _, _, _, _ = ak, an, ap, as, ax, aA, aE, aH, aJ
	U = m.G0
	c = U - 240
	m.G0 = c
	if 50799999 < u(l0+50800016) {
		g = l0
		goto f
	}
	V = base.I32_rem_u_s(-17-l0, i(127))
	g = V + 1
f:
	y = c + 224
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = S
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = S
	X = 1
	*H(p.Add(a, v(u(c))+212)) = h(X)
	*I(p.Add(a, v(u(c))+208)) = g
	*I(p.Add(a, v(u(c))+204)) = g
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18514344, 4)))
	n = Fn58700(m, c, g, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	*I(p.Add(a, u(y))) = n
	*I(p.Add(a, v(u(c))+200)) = n
	aa = Fn57620(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		e = n
		goto g
	}
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18514356, 4)))
	o = Fn58700(m, c, g, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+200)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = o
	af = Fn57620(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		l = ac
		goto b
	}
	e = o
g:
	if e == 0 {
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	s = Fn57600(m, e, 51, 444, ah, -1, c+199)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*B(p.Add(a, v(u(c))+199)))
	if aj != 0 {
		goto h
	}
	z = 0
	ak = Fn57601(m, e, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = z
b:
	aJ = Fn52847(m, c+204)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		m.G0 = c + 240
		return l
	}
d:
	return 0
c:
	l = 0
	goto b
a:
	aG = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = Fn52847(m, c+204)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto d
h:
	A = 1
	f = *I(p.Add(a, k[59]))
	C = f << (uint(A) % 32)
	t = Fn9060(m, A, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+156)) = t + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = C + -1
	D = c + 156
	E = c + 236
	w = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if u(w) < u(f) {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	G = (F + f + -1) & (0 - f)
	K = G - F
	if u(w-f) < u(K) {
		goto e
	}
	*I(p.Add(a, u(D))) = G
	*I(p.Add(a, u(E))) = w - K
e:
	d = *I(p.Add(a, v(u(c))+156))
	if d != 0 {
		goto j
	}
i:
	an = Fn57604(m, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = 0
	ap = Fn57601(m, e, L)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = L
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = f
	x = d + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = d - t
	q = 0
	*I(p.Add(a, v(u(c))+192)) = q
	T = 0
	*J(p.Add(a, v(u(c))+184)) = T
	*I(p.Add(a, v(u(c))+168)) = q
	*B(p.Add(a, v(u(c))+164)) = b(q)
	*J(p.Add(a, v(u(c))+156)) = 2203318223360
	N = Fn57617(m, c+156, e, s, d, T, f, q, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn57604(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if N == 10 {
		goto k
	}
	au = Fn59013(m, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+236)) = au
	O = Fn52938(m, c+4, 3, 12991, c+200, c+236)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150376
	ax = Fn59015(m, O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+200))
	aA = Fn57602(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(x)))
	Fn9058(m, d-aC)
	a = m.M
	goto c
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aD = *I(p.Add(a, u(x)))
	Fn9058(m, d-aD)
	a = m.M
	P = 24
	Q = 65280
	R = 8
	if r<<(uint(P)%32)|r&Q<<(uint(R)%32)|(i(u(r)>>(uint(R)%32))&Q|i(u(r)>>(uint(P)%32))) != 76845412 {
		l = 1
		goto b
	}
	aE = Fn57602(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn59415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, c, S, T, d, U, e, K, V, ay, r, W, X, s, az, t i
	var Y, Z, w, aA, x, aa, ab, ac, y, aB, ad, h, f, g, aC, A i
	var L, aD, ae, af, ag, N, O, C, l, n, D, ah, aE, ai, E, aj i
	var ak, P, al, o, aF, aG, aH, am, F, Q, an, ao, ap, aq, aI, ar i
	var G, aJ, as, aK, aL, aM, aN, aO, R, H, at, aP, aQ, au, av, aR i
	var aS, aT, z, q, aU, aV, aw, aW, aX i
	var aY, aZ, a0 j
	ax = m.G0
	c = ax - 80
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < S {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if T != 0 {
		goto k
	}
	*I(p.Add(a, u(l3))) = 1
b:
	m.G0 = c + 80
	return
k:
	if S != -124 {
		goto l
	}
	*I(p.Add(a, u(l3))) = 0
l:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	U = l0 + 36
	e = Fn9478(m, d)
	a = m.M
	K = e + 1
	if e != 0 {
		goto m
	}
	P = 0
n:
	if d == U {
		goto o
	}
	al = K
p:
	if P != 0 {
		goto q
	}
	o = e
r:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aG = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, u(l1)))
	am = d
	F = al
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = 0
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))) = b(Q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aF
	*I(p.Add(a, v(u(c))+32)) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = T
	*I(p.Add(a, v(u(c))+40)) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = e - o
	an = am + o
	*I(p.Add(a, v(u(c))+48)) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = an
	*I(p.Add(a, v(u(c))+56)) = 11206124
	ao = F + (o ^ -1)
	if Q < ao {
		goto t
	}
	ap = Q
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ap
	aY = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = aY
	aZ = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = aZ
	a0 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = a0
	aq = Fn60080(m, c+24, c+16, c+8, c+56, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	ar = *I(p.Add(a, u(l3)))
	if ar != 15 {
		goto v
	}
	G = o + 1 + aq
	if G != 0 {
		goto w
	}
	z = 11206224
x:
	q = *I(p.Add(a, v(u(l0))+32))
	if K == 0 {
		goto y
	}
	base.MemoryCopy(m, z, q, K)
y:
	if q == U {
		goto e
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if aU != q {
		goto z
	}
	*I(p.Add(a, v(u(l0))+196)) = z
z:
	if q == 11206224 {
		goto e
	}
	aV = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if aw == aV {
		goto A
	}
	aW = *I(p.Add(a, k[60]))
	m.T0[aw].(func(*base.Module, i, i))(m, aW, q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
e:
	*I(p.Add(a, u(l3))) = 0
	*I(p.Add(a, v(u(l0))+32)) = z
	am = z
	F = G
	goto s
m:
	V = 0
	if d&3 == V {
		goto g
	}
	if e == 0 {
		goto g
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ay != 64 {
		goto B
	}
	l = d
	n = e
d:
	D = l
	ah = n
C:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aE != 64 {
		goto D
	}
	E = D
E:
	if E-d != -1 {
		goto F
	}
	aj = 0
G:
	if E != 0 {
		goto H
	}
	ak = 0
I:
	P = ak
	goto n
f:
	E = 0
	goto E
a:
	if h == 0 {
		goto f
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aC == 64 {
		O = f
		C = g
		goto h
	}
	if u(g) < 4 {
		O = f
		C = g
		goto h
	}
	A = f
	L = g
J:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = aD ^ 1077952576
	af = -2139062144
	if (16843008-ae|ae)&af != af {
		l = A
		n = L
		goto d
	}
	ag = A + 4
	N = L + -4
	if 3 < u(N) {
		A = ag
		L = N
		goto J
	}
	O = ag
	C = N
h:
	if C == 0 {
		goto f
	}
	l = O
	n = C
	goto d
g:
	h = base.B2i32(e != V)
	f = d
	g = e
	goto a
B:
	r = e + -1
	W = 0
	X = base.B2i32(r != W)
	s = d + 1
	if s&3 == W {
		h = X
		f = s
		g = r
		goto a
	}
	if r == 0 {
		h = X
		f = s
		g = r
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if az == 64 {
		l = s
		n = r
		goto d
	}
	t = e + -2
	Y = 0
	Z = base.B2i32(t != Y)
	w = d + 2
	if w&3 == Y {
		h = Z
		f = w
		g = t
		goto a
	}
	if t == 0 {
		h = Z
		f = w
		g = t
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aA == 64 {
		l = w
		n = t
		goto d
	}
	x = e + -3
	aa = 0
	ab = base.B2i32(x != aa)
	ac = 3
	y = d + ac
	if y&ac == aa {
		h = ab
		f = y
		g = x
		goto a
	}
	if x == 0 {
		h = ab
		f = y
		g = x
		goto a
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aB == 64 {
		l = y
		n = x
		goto d
	}
	ad = e + -4
	h = base.B2i32(ad != 0)
	f = d + 4
	g = ad
	goto a
D:
	ai = ah + -1
	if ai != 0 {
		D = D + 1
		ah = ai
		goto C
	}
	goto f
F:
	aj = E
	goto G
H:
	ak = aj
	goto I
o:
	al = 157
	goto p
q:
	o = P - d
	goto r
t:
	ap = ao
	goto u
c:
	return
v:
	if 1 <= ar {
		goto b
	}
	H = aq + o
	if H < 0 {
		goto i
	}
	if F <= H {
		goto K
	}
	at = 0
	aP = *I(p.Add(a, v(u(l0))+32))
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+H)), 0, 1))) = b(at)
	aQ = *I(p.Add(a, u(l3)))
	if aQ == -124 {
		av = at
		goto j
	}
i:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aS = *I(p.Add(a, v(u(l0))+32))
	if aR != aS {
		goto b
	}
	Fn59379(m, l0, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	goto b
w:
	aJ = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if as == aJ {
		goto L
	}
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	aL = m.T0[as].(func(*base.Module, i, i) i)(m, aK, G)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	R = aL
M:
	if R != 0 {
		z = R
		goto x
	}
	*I(p.Add(a, u(l3))) = 7
	goto b
L:
	aN = Fn9055(m, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	R = aN
	goto M
j:
	*I(p.Add(a, u(l3))) = av
	goto i
K:
	if H == F {
		goto N
	}
	au = 15
O:
	av = au
	goto j
N:
	au = -124
	goto O
A:
	Fn9058(m, q)
	a = m.M
	goto e
}
func Fn60669(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, H, c, w, d, J, K, f, e, L, N, O, P, Q, x, R i
	var y, S, T, U, V, W, X, Y, Z, aa, g, r, ab, ac, ad, ae i
	var s, af, ag, h, n, z, ah, ai, aj, ak, l, A, C, D, al, am i
	var an, ao, ap, aq, ar, as, E, at, au, av, aw, ax, F, ay, az, o i
	var q, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, G, a0 i
	var a1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, aj, ay, aA, aC, aE, aG, aI, aK, aM, aO, aQ, aS, aU, aW
	t = 0
	H = m.G0
	c = H - 1056
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4656, 4))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(t)
	w = 1024
	*I(p.Add(a, v(u(c))+24)) = w
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = w
	d = l0 + 4652
	*I(p.Add(a, v(u(c))+12)) = c + 32
	J = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 48, 4)))
	f = K
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != 0 {
		goto j
	}
	L = *I(p.Add(a, v(u(l0))+v(k[61])))
	*I(p.Add(a, v(u(l0))+v(k[61]))) = L + -1
	N = Fn9813(m, d, 10)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+v(k[61])))
	Q = i(*B(p.Add(a, v(u(c))+28)))
	if Q != 1 {
		goto k
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	R = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, R)
	a = m.M
k:
	m.G0 = c + 1056
	return P
l:
	f = f + 4
	goto i
a:
	aY = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aZ != 1 {
		goto m
	}
	G = 0
	*I(p.Add(a, v(u(c))+24)) = G
	*B(p.Add(a, v(u(c))+28)) = b(G)
	a0 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, a0)
	a = m.M
m:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	return 0
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if y == 0 {
		goto n
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if S&T != 0 {
		goto c
	}
e:
	h = e
	n = 0
d:
	z = c + 12
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 76, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, h, z, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	l = *I(p.Add(a, u(f)))
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if C == A {
		goto o
	}
	D = C + A
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	an = al | am
	*B(p.Add(a, u(D))) = b(an)
f:
	E = *I(p.Add(a, u(f)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 80, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto p
	}
	ax = *I(p.Add(a, v(u(c))+16))
	F = *I(p.Add(a, v(u(c))+12))
	ay = Fn9813(m, d, 34)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = F
q:
	if u(F+ax) <= u(o) {
		goto r
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	switch q + -10 {
	case 0:
		goto s
	case 1, 2:
		goto g
	case 3:
		goto t
	default:
	}
	if q == 92 {
		goto u
	}
	if q != 34 {
		goto g
	}
	aA = Fn9813(m, d, 92)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9813(m, d, 34)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	o = o + 1
	goto q
c:
	Y = *I(p.Add(a, u(e)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 148, 4)))
	m.T0[Z].(func(*base.Module, i))(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = *I(p.Add(a, u(f)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if r == 0 {
		goto v
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	ad = ab & (ac ^ -1)
	*B(p.Add(a, u(r))) = b(ad)
	ae = *I(p.Add(a, u(f)))
	h = ae
	n = 1
	goto d
n:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if U != 1 {
		goto w
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if V == 0 {
		goto e
	}
	goto c
w:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1690, 1))))
	if X != 1 {
		goto e
	}
	goto c
v:
	s = 1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if af != s {
		h = g
		n = s
		goto d
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(ag)
	h = g
	n = s
	goto d
o:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ao != 1 {
		goto x
	}
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(ap)
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+384)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = as
x:
	goto f
h:
	aW = Fn9813(m, d, 44)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto l
p:
	aU = Fn28763(m, d, c+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto h
r:
	aS = Fn9813(m, d, 34)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
g:
	aQ = Fn9813(m, d, base.I32_extend8_s(q))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
s:
	aM = Fn9813(m, d, 92)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9813(m, d, 110)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
u:
	aI = Fn9813(m, d, 92)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9813(m, d, 92)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
t:
	aE = Fn9813(m, d, 92)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9813(m, d, 114)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn61146(m *base.Module, l0 int32, l1 int32) int32 {
	var F u
	a := m.M
	var G, n, c, t, H, w, K, L, N, O, P, o, f, Q, R, S i
	var T, V, W, X, Y, Z, x, aa, ab, ac, ad, ae, af, ag, y, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, z, ar, as, at, au, av, aw i
	var ax, ay, az, aA, A, g, C, aB, aC, h, e, aD, D, q, E, r i
	var aE, aF, aG, aH, l, aI, aJ, aK, aL, aM, aN, aO, s, aP, aQ, aR i
	var aS, d i
	var aT, aU, aV, aW, aX, aY, aZ j
	_, _ = S, aF
	G = m.G0
	n = G - 16
	m.G0 = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if c < 0 {
		goto h
	}
	aT = *J(p.Add(a, v(u(l0))+224))
	if aT != -1 {
		goto i
	}
h:
	t = 124
	H = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(H+496)), 0, 4))) = t
	d = t
b:
	m.G0 = n + 16
	return d
i:
	w = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 412, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if L != 2 {
		o = w
		goto j
	}
	N = Fn61077(m, l0, 0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
	P = *I(p.Add(a, u(l0)))
	o = P
j:
	f = K + c*68
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 602, 1))))
	if Q == 1 {
		R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 732, 4)))
		S = Fn9559(m, R+c*36, 0)
		a = m.M
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	if T != 2 {
		goto l
	}
	V = *I(p.Add(a, v(u(l0))+316))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V<<2+i(k[62]))), 0, 4)))
	X = Fn61204(m, l0, c, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto m
	}
	g = 1
c:
	C = *I(p.Add(a, u(l0)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 602, 1))))
	if aB != 1 {
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 732, 4)))
	h = aC + c*36
n:
	F++
	if F&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	D = 0
	q = e & 2147483647
	if q == 1 {
		goto o
	}
	E = e + -1
p:
	if q == 2147483647 {
		goto q
	}
	r = E
r:
	aE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(r)))
	if e != aE {
		goto n
	}
	if r != 0 {
		goto d
	}
	if aD != 0 {
		goto s
	}
	if -1 < e {
		goto d
	}
s:
	aF = Fn9368(m, h, q)
	a = m.M
d:
	aG = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = aG&1025 | 16
	if g != 0 {
		goto t
	}
	aH = m.G1
	l = aH + 496
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aI != 120 {
		s = l
		goto f
	}
	*I(p.Add(a, u(l))) = 137
	s = l
f:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	d = aP
	goto b
u:
	aS = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = aS | 2
	d = 0
	goto b
k:
	aQ = m.G1
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+496)), 0, 4)))
	d = aR
	goto b
a:
	return 0
e:
	g = 0
	goto c
g:
	*J(p.Add(a, v(u(l0))+224)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 137
	goto e
m:
	aA = m.G1
	A = aA + 496
	goto g
l:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 566, 1))))
	if Z != 1 {
		goto v
	}
	x = *I(p.Add(a, v(u(l0))+312))
	if x == 0 {
		goto w
	}
	aa = *I(p.Add(a, v(u(l0))+176))
	ab = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, aa, ab, x)
w:
	ac = 0
	*B(p.Add(a, v(u(l0))+566)) = b(ac)
v:
	ad = *I(p.Add(a, v(u(l0))+168))
	ae = *I(p.Add(a, v(u(l0))+308))
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 124, 4)))
	y = c << 3
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(ag+y)), 0, 8)))
	ah = Fn61167(m, l0, f, ad, ae, 8, aU)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto e
	}
x:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	ak = *I(p.Add(a, v(u(l0))+168))
	al = *I(p.Add(a, v(u(l0))+176))
	am = *I(p.Add(a, v(u(l0))+312))
	an = Fn55796(m, aj, ak, al, am, 1, n+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		ap = m.G1
		A = ap + 496
		goto g
	}
	aV = *J(p.Add(a, v(u(l0))+224))
	aq = *I(p.Add(a, v(u(l0))+4))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 8)))
	if v(aW) <= v(aV) {
		goto y
	}
	z = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if ar == 0 {
		g = z
		goto c
	}
	as = Fn61066(m, l0, c, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		g = z
		goto c
	}
y:
	au = *I(p.Add(a, v(u(l0))+168))
	av = *I(p.Add(a, v(u(l0))+308))
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 124, 4)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(ax+y)), 0, 8)))
	ay = Fn61167(m, l0, f, au, av, 8, aX)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto x
	}
	goto e
o:
	E = D
	goto p
q:
	r = D
	goto r
t:
	if l1 != 0 {
		goto z
	}
	aY = *J(p.Add(a, v(u(l0))+224))
	if aY != -1 {
		d = 0
		goto b
	}
	aJ = m.G1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+496)), 0, 4)))
	d = aK
	goto b
z:
	aZ = *J(p.Add(a, v(u(l0))+224))
	aL = *I(p.Add(a, v(u(l0))+204))
	aM = m.T0[aL].(func(*base.Module, i, j, i) i)(m, l0, aZ, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto u
	}
	aO = m.G1
	s = aO + 496
	goto f
}
func Fn61211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, c, A, X, Y, Z, C, k, g, aa, ab, l, q, ac, ad, D i
	var r, s, t, ae, e, w, af, ag, E, ah, ai, n, F, aj, G, x i
	var ak, K, al, o, L, am, N, an, ao, O, P, ap, aq, Q, ar, as i
	var at, au, av, y, R, aw, h, ax, T, b, ay, az, aA, aB, aC, d i
	var U, aD, aE, z, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 j
	var V, f j
	W = m.G0
	c = W - 16
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 124, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(X+l1<<3)), 0, 8)))
	if U != -1 {
		goto h
	}
	Y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+496)), 0, 4))) = 137
e:
	d = -1
a:
	m.G0 = c + 16
	return d
i:
	d = K
	goto a
j:
	aC = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+496)), 0, 4))) = 120
	d = k
	goto a
f:
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 124, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(as+l1<<3)), 0, 8)))
	if z == -1 {
		d = k
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	au = Fn61133(m, l0, g, z, 3, at, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		d = k
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+164))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if -1 < R {
		goto d
	}
	aw = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 300, 4)))
	if h == 0 {
		goto d
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	if l3+h+2 != R&255<<8&32512|ax {
		goto d
	}
	T = -1
	b = y + h + 2 - h
	switch h + T {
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
	default:
		V = -1
	}
r:
	f = V
c:
	ay = Fn61135(m, l0, g, z, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		d = T
		goto a
	}
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 124, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB+l1<<3)), 0, 8))) = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = 8
	d = 0
	goto a
g:
	Fn9058(m, l)
	a = m.M
	goto f
s:
	if l == 0 {
		goto f
	}
	goto g
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 412, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = C
	k = -1
	g = Z + l1*68
	aa = Fn61212(m, l0, g, l2, l3, U, c+12, c, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	switch aa {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
		d = k
		goto a
	}
v:
	D = c
	r = l
	s = q
	t = 0
w:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 10, 2))))
	e = D - (ae+15)&131056
	m.G0 = e
	w = l + t<<4
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	af = Fn61133(m, l0, g, aD, 3, e, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		goto e
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if -1 < E {
		n = 0
		goto x
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 300, 4)))
	n = ai
x:
	F = e + n + 2
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	G = e + E&255<<8&32512 + aj
	if u(G) <= u(F) {
		goto y
	}
	x = F
z:
	ak = *I(p.Add(a, u(w)))
	K = Fn61209(m, l0, l1, x, l3, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	switch K + 1 {
	case 0:
		goto i
	case 1:
		goto A
	default:
	}
	o = r
	L = s
B:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = am + 1
	N = L + -1
	if N != 0 {
		o = o + 16
		L = N
		goto B
	}
A:
	if n != 0 {
		O = n
		goto C
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 296, 4)))
	O = ao
C:
	P = x + l3 + O
	if u(P) < u(G) {
		x = P
		goto z
	}
y:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8)))
	ap = Fn61135(m, l0, g, aE, 3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		goto e
	}
	Q = t + 1
	if Q == q {
		goto g
	}
	D = e
	r = r + 16
	s = s + -1
	t = Q
	goto w
u:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 124, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+l1<<3)), 0, 8))) = -1
	d = 0
	goto a
t:
	l = *I(p.Add(a, v(u(c))+8))
	q = *I(p.Add(a, u(c)))
	if q == 0 {
		goto s
	}
	goto v
b:
	return 0
k:
	a6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	V = a6 << 10
	goto r
l:
	a4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	a5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	f = a4<<18 | a5<<10
	goto c
m:
	a1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	a2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	a3 = j(*B(p.Add(a, u(b))))
	f = a1<<18 | a2<<10 | a3<<26
	goto c
n:
	aX = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aY = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aZ = j(*B(p.Add(a, v(u(b))+1)))
	a0 = j(*B(p.Add(a, u(b))))
	f = aX<<18 | aY<<10 | aZ<<26 | a0<<34
	goto c
o:
	aS = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	aU = j(*B(p.Add(a, v(u(b))+2)))
	aV = j(*B(p.Add(a, v(u(b))+1)))
	aW = j(*B(p.Add(a, u(b))))
	f = aS<<18 | aT<<10 | aU<<26 | aV<<34 | aW<<42
	goto c
p:
	aM = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	aN = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	aO = j(*B(p.Add(a, v(u(b))+3)))
	aP = j(*B(p.Add(a, v(u(b))+2)))
	aQ = j(*B(p.Add(a, v(u(b))+1)))
	aR = j(*B(p.Add(a, u(b))))
	f = aM<<18 | aN<<10 | aO<<26 | aP<<34 | aQ<<42 | aR<<50
	goto c
q:
	aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	aG = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	aH = j(*B(p.Add(a, v(u(b))+4)))
	aI = j(*B(p.Add(a, v(u(b))+3)))
	aJ = j(*B(p.Add(a, v(u(b))+2)))
	aK = j(*B(p.Add(a, v(u(b))+1)))
	aL = j(*B(p.Add(a, u(b))))
	f = aF<<18 | aG<<10 | aH<<26 | aI<<34 | aJ<<42 | aK<<50 | aL<<58
	goto c
}
func Fn61489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, w, h, x, q, o, c, r, d, y, Q, R, z, A, l, C i
	var S, T, V, f, W, e, X, D, E, Y, Z, F, G, aa, H, K i
	var ab, L, ac, ad, ae, af, ag, ah, N, ai, aj, O, ak i
	var al, am, P, an, n, ao, ap, g, aq, s, ar, as, at, au, av, aw j
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if 16 < u(q) {
		c = t
	} else {
		if h != 0 {
			o = h + 544
		} else {
			o = w + 176
		}
		if i(1)<<(uint(q)%32)&130879 != 0 {
			c = o + 88
		} else {
			if q != 6 {
				c = o + 48
			} else {
				c = o + 8
			}
		}
	}
	if t < l1 {
		r = l1
	} else {
		r = 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = x & 1
	if y == 0 {
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(c))) = ap + 1
		g = 0
	} else {
		al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(c))) = al + 1
		am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		*J(p.Add(a, v(u(c))+8)) = am - P
		an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		n = 0 - P
		if v(an) <= v(n) {
		} else {
			*J(p.Add(a, v(u(c))+16)) = n
		}
		ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
		if v(n) <= v(ao) {
			g = n
		} else {
			*J(p.Add(a, v(u(c))+24)) = n
			g = n
		}
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = aq + base.I64_extend_i32_u(r)
	if x&2 == 0 {
	} else {
		Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		if Q != 0 {
		} else {
			R = 0
			z = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if z == R {
			} else {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				l = A
				for {
					s = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = s
					*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = s
					*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = s
					*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
					C = l + 32
					if u(C) < u(A+z<<5) {
						l = C
						continue
					}
					break
					break
				}
			}
			S = 1
			*B(p.Add(a, v(u(d))+1)) = b(S)
		}
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
		f = T + V<<5
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, u(f))) = ar + 1
		if y == 0 {
		} else {
			as = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			*J(p.Add(a, v(u(f))+8)) = as + g
			at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
			if v(at) <= v(g) {
			} else {
				*J(p.Add(a, v(u(f))+16)) = g
			}
			au = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
			if v(g) <= v(au) {
			} else {
				*J(p.Add(a, v(u(f))+24)) = g
			}
		}
		W = i(*B(p.Add(a, u(l0))))
		if W&4 == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = r
			*J(p.Add(a, v(u(e))+64)) = 0
			av = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 8)))
			*J(p.Add(a, v(u(e))+16)) = av
			if h == 0 {
				D = 0
				*I(p.Add(a, v(u(e))+92)) = D
				*J(p.Add(a, v(u(e))+112)) = 0
				E = D
			} else {
				*I(p.Add(a, v(u(e))+92)) = h
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
				*J(p.Add(a, v(u(e))+112)) = aw
				X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
				E = X & -4
			}
			*I(p.Add(a, v(u(e))+104)) = E
			Y = i(*B(p.Add(a, v(u(d))+438)))
			if Y != 1 {
			} else {
				Z = 0
				F = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if F == Z {
				} else {
					G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
					aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
					H = 136
					base.MemoryCopy(m, aa+G*H, e, H)
					K = G + 1
					if u(K) < u(F) {
						L = K
					} else {
						ab = 1
						*B(p.Add(a, v(u(d))+1360)) = b(ab)
						L = 0
					}
					*I(p.Add(a, v(u(d))+1364)) = L
				}
			}
			ac = i(*B(p.Add(a, v(u(d))+439)))
			if ac != 1 {
			} else {
				ad = 0
				ae = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if ae == ad {
				} else {
					af = 0
					ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, af, i(18691008), 4))), base.Ui32(i(1))))
					ah = *I(p.Add(a, k[63]))
					N = base.I32_rem_u_s(ag, ah)
					if N != 0 {
					} else {
						ai = 1
						*B(p.Add(a, k[64])) = b(ai)
					}
					aj = *I(p.Add(a, k[65]))
					O = 136
					base.MemoryCopy(m, aj+N*O, e, O)
				}
			}
			ak = *I(p.Add(a, v(u(d))+448))
			*I(p.Add(a, v(u(d))+448)) = ak + -136
		}
	}
	return
}
func Fn62827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, n, c, o, e, q, r, f, k, N, O, P, s, Q i
	var t, w, x, R, S, y, T, z, A, V, W, X, C, Y, D, Z i
	var d i
	var E, l, F, G, g, H, aa, h, ab, ac, ad, ae, af, ag, ah, ai j
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax j
	K = m.G0
	b = K - 224
	m.G0 = b
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if L&2 != 0 {
		d = 134
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	c = l0 + 24
	o = l1 + 440
	if c == o {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if 95 < u(e+-1) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = e
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, c, o, e)
b:
	q = l0 + 124
	r = l1 + 540
	if q == r {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	if 254 < u(f+-1) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = f
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, q, r, f)
c:
	k = l2 + 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if N != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = k
d:
	A = 128
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4))) = V
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 11545148
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	base.MemoryFill(m, b+32, i(0), i(192))
	W = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = W
	Fn62236(m, l1, 1, 0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto i
	}
	C = 134
	if n&3 != 2 {
		d = C
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if n != Y {
		d = C
		goto a
	}
	D = l0 + 392
	l = *J(p.Add(a, v(u(b))+8))
	if l == 0 {
		goto j
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	F = *J(p.Add(a, v(u(b))+24))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	if v(G) < v(F) {
		goto k
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = g * G
	*J(p.Add(a, v(u(l0))+408)) = g * F
	H = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+400)) = g * H
	aa = base.I64_div_u_s(H, l)
	*J(p.Add(a, v(u(l0))+416)) = g * aa
l:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 8))) = ai
	aj = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l0))+456)) = aj * 1000000
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 584, 8))) = au * 1000
	av = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8))) = ax
	d = 0
a:
	m.G0 = b + 224
	return d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = 0
	goto c
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	P = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	if s != 0 {
		goto m
	}
	t = 0
n:
	w = *I(p.Add(a, v(u(l2))+156))
	if u(t+-1) < u(O) {
		goto o
	}
	x = k
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = x
	if w == 0 {
		goto d
	}
	R = *I(p.Add(a, v(u(l2))+164))
	S = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	if y != 0 {
		goto q
	}
	z = 0
r:
	if u(z+-1) < u(R) {
		A = 136
		goto h
	}
	goto d
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1968, 4)))
	t = Q
	goto n
o:
	x = w
	goto p
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = T
	goto r
i:
	return 0
j:
	base.MemoryFill(m, D, i(0), i(224))
	d = 0
	goto a
k:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+424)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = h
	goto l
}
func Fn63240(m *base.Module, l0 int32) int32 {
	var z u
	a := m.M
	var d, o, q, r, b, A, e, B, C, s, D, E, F, f, G, H i
	var t, K, L, N, g, O, P, w, Q, R, S, h, T, V, x, W i
	var X, Y, Z, aa, j, ab, ac, y, ad, ae, af, ag, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, v(u(l0))+72)) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(l0))+76)) = o
	q = 137
	if 8 < u(d) {
		n = q
		goto d
	}
	r = d
	b = o
e:
	z++
	if z&2047 == 0 {
		base.SpinRelax()
	}
	switch r + -1 {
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
		c = 0
	}
a:
	k = 1
	*I(p.Add(a, v(u(l0))+76)) = k
	l = c + k
	*I(p.Add(a, v(u(l0))+72)) = l
	if u(l) < 9 {
		r = l
		b = k
		goto e
	}
	n = q
d:
	return n
b:
	n = 0
	goto d
m:
	if b == 1 {
		goto n
	}
	*J(p.Add(a, v(u(l0))+72)) = 4294967305
	return 137
l:
	if b == 1 {
		goto o
	}
	c = 7
	goto a
k:
	if b != 0 {
		goto p
	}
	c = 6
	goto a
j:
	switch b + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		c = 5
		goto a
	}
i:
	if b != 0 {
		goto s
	}
	c = 4
	goto a
h:
	if b != 0 {
		goto t
	}
	c = 3
	goto a
g:
	if b != 0 {
		goto u
	}
	c = 2
	goto a
f:
	if b == 0 {
		c = 1
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	e = *I(p.Add(a, v(u(l0))+72))
	if u(A) < u(b) {
		c = e
		goto a
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	s = C + b<<8 + -256
	if s == B {
		c = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = e
	D = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = D + 1
	Fn63241(m, l0, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
c:
	return 0
u:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	f = *I(p.Add(a, v(u(l0))+72))
	if u(F) < u(b) {
		c = f
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	t = H + b<<8 + -256
	if t == G {
		c = f
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = f
	K = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = K + 1
	Fn63242(m, l0, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto b
t:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	g = *I(p.Add(a, v(u(l0))+72))
	if u(N) < u(b) {
		c = g
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	w = P + b<<8 + -256
	if w == O {
		c = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = g
	Q = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = Q + 1
	Fn63243(m, l0, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
s:
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	h = *I(p.Add(a, v(u(l0))+72))
	if u(S) < u(b) {
		c = h
		goto a
	}
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	x = V + b*320 + -320
	if x == T {
		c = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = h
	W = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = W + 1
	Fn63244(m, l0, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto b
r:
	*J(p.Add(a, v(u(l0))+80)) = 12884901893
	Fn63246(m, l0, 18700224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	goto b
q:
	*J(p.Add(a, v(u(l0))+80)) = 8589934597
	Fn63245(m, l0, 18700032)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto b
p:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	j = *I(p.Add(a, v(u(l0))+72))
	if u(aa) < u(b) {
		c = j
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	y = ac + b*320 + -320
	if y == ab {
		c = j
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = j
	ad = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = ad + 1
	Fn63247(m, l0, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto b
o:
	*J(p.Add(a, v(u(l0))+80)) = 8589934599
	Fn63248(m, l0, 18700416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	goto b
n:
	*J(p.Add(a, v(u(l0))+80)) = 8589934600
	Fn63249(m, l0, 18700608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn63281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, G, H, b, I, ad, c, ae, s, K, L, d, N, af, e, ag j
	var t, O, P, f, Q, ah, g, R, w, x, ai, aj, ak, al, h, y j
	var i, z, S, T, U, V, W, am, an, A, k, B, l, C, X, Y j
	var Z, aa, ab, ao, n, D, ac, E, F, o, ap, q j
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
	if r == 0 {
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if v(H) < v(G) {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b * H
	*J(p.Add(a, v(u(l0))+16)) = b * G
	I = *J(p.Add(a, v(u(l2))+8))
	*J(p.Add(a, v(u(l0))+8)) = b * I
	ad = base.I64_div_u_s(I, r)
	*J(p.Add(a, v(u(l0))+24)) = b * ad
e:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = ae
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	if s == 0 {
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	if v(L) < v(K) {
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = d * L
	*J(p.Add(a, v(u(l0))+64)) = d * K
	N = *J(p.Add(a, v(u(l2))+48))
	*J(p.Add(a, v(u(l0))+56)) = d * N
	af = base.I64_div_u_s(N, s)
	*J(p.Add(a, v(u(l0))+72)) = d * af
f:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = ag
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = t
	if t == 0 {
		goto c
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 8)))
	if v(P) < v(O) {
		goto c
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = f * P
	*J(p.Add(a, v(u(l0))+112)) = f * O
	Q = *J(p.Add(a, v(u(l2))+88))
	*J(p.Add(a, v(u(l0))+104)) = f * Q
	ah = base.I64_div_u_s(Q, t)
	*J(p.Add(a, v(u(l0))+120)) = f * ah
g:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = R
	w = *J(p.Add(a, u(l2)))
	if base.B2i32(w == 0) == 0 {
		goto h
	}
	x = 0
	h = x
	y = x
	i = -1
	z = x
i:
	S = *J(p.Add(a, v(u(l2))+40))
	if S == 0 {
		A = w
		k = h
		B = y
		l = i
		C = z
		goto j
	}
	T = *J(p.Add(a, v(u(l2))+64))
	if v(T) < v(h) {
		goto k
	}
	U = T
l:
	V = *J(p.Add(a, v(u(l2))+56))
	if v(i) < v(V) {
		goto m
	}
	W = V
n:
	am = *J(p.Add(a, v(u(l2))+72))
	an = *J(p.Add(a, v(u(l2))+48))
	A = S + w
	k = U
	B = am + y
	l = W
	C = an + z
j:
	X = *J(p.Add(a, v(u(l2))+80))
	if X == 0 {
		n = A
		D = k
		ac = B
		E = l
		F = C
		goto o
	}
	Y = *J(p.Add(a, v(u(l2))+104))
	if v(Y) < v(k) {
		goto p
	}
	Z = Y
q:
	aa = *J(p.Add(a, v(u(l2))+96))
	if v(l) < v(aa) {
		goto r
	}
	ab = aa
s:
	ao = *J(p.Add(a, v(u(l2))+88))
	n = X + A
	D = Z
	ac = B + R
	E = ab
	F = ao + C
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = n
	if n == 0 {
		goto d
	}
	if v(D) < v(E) {
		goto d
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = o * D
	*J(p.Add(a, v(u(l0))+160)) = o * E
	*J(p.Add(a, v(u(l0))+152)) = o * F
	ap = base.I64_div_u_s(F, n)
	*J(p.Add(a, v(u(l0))+168)) = o * ap
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = ac
	return
a:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	goto e
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = e
	goto f
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = g
	goto g
h:
	ai = *J(p.Add(a, v(u(l2))+32))
	aj = *J(p.Add(a, v(u(l2))+24))
	ak = *J(p.Add(a, v(u(l2))+16))
	al = *J(p.Add(a, v(u(l2))+8))
	h = aj
	y = ai
	i = ak
	z = al
	goto i
k:
	U = h
	goto l
m:
	W = i
	goto n
p:
	Z = k
	goto q
r:
	ab = l
	goto s
d:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = q
	goto t
}
func Fn64026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, G, H, b, I, ad, c, ae, s, K, L, d, N, af, e, ag j
	var t, O, P, f, Q, ah, g, R, w, x, ai, aj, ak, al, h, y j
	var i, z, S, T, U, V, W, am, an, A, k, B, l, C, X, Y j
	var Z, aa, ab, ao, n, D, ac, E, F, o, ap, q j
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
	if r == 0 {
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if v(H) < v(G) {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b * H
	*J(p.Add(a, v(u(l0))+16)) = b * G
	I = *J(p.Add(a, v(u(l2))+8))
	*J(p.Add(a, v(u(l0))+8)) = b * I
	ad = base.I64_div_u_s(I, r)
	*J(p.Add(a, v(u(l0))+24)) = b * ad
e:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = ae
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	if s == 0 {
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	if v(L) < v(K) {
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = d * L
	*J(p.Add(a, v(u(l0))+64)) = d * K
	N = *J(p.Add(a, v(u(l2))+48))
	*J(p.Add(a, v(u(l0))+56)) = d * N
	af = base.I64_div_u_s(N, s)
	*J(p.Add(a, v(u(l0))+72)) = d * af
f:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = ag
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = t
	if t == 0 {
		goto c
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 8)))
	if v(P) < v(O) {
		goto c
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = f * P
	*J(p.Add(a, v(u(l0))+112)) = f * O
	Q = *J(p.Add(a, v(u(l2))+88))
	*J(p.Add(a, v(u(l0))+104)) = f * Q
	ah = base.I64_div_u_s(Q, t)
	*J(p.Add(a, v(u(l0))+120)) = f * ah
g:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = R
	w = *J(p.Add(a, u(l2)))
	if base.B2i32(w == 0) == 0 {
		goto h
	}
	x = 0
	h = x
	y = x
	i = -1
	z = x
i:
	S = *J(p.Add(a, v(u(l2))+40))
	if S == 0 {
		A = w
		k = h
		B = y
		l = i
		C = z
		goto j
	}
	T = *J(p.Add(a, v(u(l2))+64))
	if v(T) < v(h) {
		goto k
	}
	U = T
l:
	V = *J(p.Add(a, v(u(l2))+56))
	if v(i) < v(V) {
		goto m
	}
	W = V
n:
	am = *J(p.Add(a, v(u(l2))+72))
	an = *J(p.Add(a, v(u(l2))+48))
	A = S + w
	k = U
	B = am + y
	l = W
	C = an + z
j:
	X = *J(p.Add(a, v(u(l2))+80))
	if X == 0 {
		n = A
		D = k
		ac = B
		E = l
		F = C
		goto o
	}
	Y = *J(p.Add(a, v(u(l2))+104))
	if v(Y) < v(k) {
		goto p
	}
	Z = Y
q:
	aa = *J(p.Add(a, v(u(l2))+96))
	if v(l) < v(aa) {
		goto r
	}
	ab = aa
s:
	ao = *J(p.Add(a, v(u(l2))+88))
	n = X + A
	D = Z
	ac = B + R
	E = ab
	F = ao + C
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = n
	if n == 0 {
		goto d
	}
	if v(D) < v(E) {
		goto d
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = o * D
	*J(p.Add(a, v(u(l0))+160)) = o * E
	*J(p.Add(a, v(u(l0))+152)) = o * F
	ap = base.I64_div_u_s(F, n)
	*J(p.Add(a, v(u(l0))+168)) = o * ap
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = ac
	return
a:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	goto e
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = e
	goto f
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = g
	goto g
h:
	ai = *J(p.Add(a, v(u(l2))+32))
	aj = *J(p.Add(a, v(u(l2))+24))
	ak = *J(p.Add(a, v(u(l2))+16))
	al = *J(p.Add(a, v(u(l2))+8))
	h = aj
	y = ai
	i = ak
	z = al
	goto i
k:
	U = h
	goto l
m:
	W = i
	goto n
p:
	Z = k
	goto q
r:
	ab = l
	goto s
d:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = q
	goto t
}
func Fn64855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var T, f, n, U, o, V, W, e, X, q, Y, Z, g, aa, r, ab i
	var ac, ad, ae, c, af, ag, d, s, t, ah, ai, aj, w, x, y, ak i
	var al, z, am, A, an, C, D, E, F, ao, G, K, L, N, O, P i
	var ap, Q, l, aq, R, S i
	var ar, as, at j
	T = m.G0
	f = T - 1216
	m.G0 = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(U) <= u(n) {
		S = 65535
		goto b
	}
	if l5 == 1 {
		goto c
	}
	o = 2
d:
	if l5 != 1 {
		goto e
	}
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(V)
e:
	W = *I(p.Add(a, v(u(l0))+4))
	e = W + n*400
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = Fn65624(m, e, 192, X, l1, l2, 16044356, f+1212)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4))) = q
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 1))) = b(Z)
	g = e + 200
	aa = *I(p.Add(a, k[11]))
	r = Fn65624(m, g, 192, aa, l3, l4, 16044356, f+1212)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 396, 4))) = r
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 1))) = b(ac)
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, v(u(l0))+8))
	c = ad + ae*1200
	af = *I(p.Add(a, v(u(e))+196))
	ag = *I(p.Add(a, v(u(e))+396))
	d = Fn15140(m, f+8, e, af, g, ag, g, o)
	a = m.M
	base.MemoryCopy(m, c, d, i(252))
	s = 252
	base.MemoryCopy(m, c+s, d+s, i(128))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = t
	ah = *I(p.Add(a, v(u(d))+380))
	*I(p.Add(a, v(u(c))+380)) = ah
	ai = *I(p.Add(a, v(u(d))+384))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 1))) = b(aj)
	if t != 0 {
		goto f
	}
	w = c + 380
g:
	*I(p.Add(a, v(u(c))+384)) = w
	x = 400
	base.MemoryCopy(m, c+x, d+x, i(210))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = y
	ak = *I(p.Add(a, v(u(d))+612))
	*I(p.Add(a, v(u(c))+612)) = ak
	al = *I(p.Add(a, v(u(d))+616))
	if y != 0 {
		goto h
	}
	z = c + 612
i:
	*I(p.Add(a, v(u(c))+616)) = z
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 624, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 2))) = h(am)
	A = 644
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 4))) = an
	C = 636
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = as
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 654, 1))))
	if u(D+-5) < 4 {
		goto j
	}
	if D != 15 {
		goto k
	}
j:
	E = i(*H(p.Add(a, v(u(d))+648)))
	F = i(*H(p.Add(a, v(u(d))+652)))
	K = E
	L = E + F + 1
	N = F
l:
	O = L & 65535
	if O == 0 {
		goto m
	}
	P = 654
	base.MemoryCopy(m, c+P, d+P, O)
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 2))) = h(K)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 2))) = h(N)
	ap = i(*H(p.Add(a, v(u(d))+650)))
	*H(p.Add(a, v(u(c))+650)) = h(ap)
	at = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1044, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 8))) = at
	Q = 1052
	base.MemoryCopy(m, c+Q, d+Q, i(144))
	*I(p.Add(a, v(u(c))+572)) = 1
	*I(p.Add(a, v(u(c))+536)) = 2
	*J(p.Add(a, u(c))) = 0
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		goto n
	}
	aq = *I(p.Add(a, u(l0)))
	R = aq + l*1200
	*I(p.Add(a, base.MemoryEA(m, v(u(R+-1196)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(R+-1200)), 0, 4))) = c
n:
	*I(p.Add(a, v(u(l0))+8)) = l + 1
	S = l
b:
	m.G0 = f + 1216
	return S
c:
	o = 11
	goto d
a:
	return 0
f:
	w = ai
	goto g
h:
	z = al
	goto i
k:
	ao = i(*H(p.Add(a, v(u(d))+652)))
	G = i(*H(p.Add(a, v(u(d))+648)))
	K = G
	L = G
	N = ao
	goto l
}
func Fn65311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ck, cl, c, a5, cm, cn, r, d, l, a6, am, a7, an, co, cp, cq i
	var cr, N, O, F, a8, q, a9, ba, ao, bb, ap, cs, ct, cu, cv, P i
	var Q, G, R, J, bc, aq, bd, ar, cw, cx, cy, cz, T, U, s, cA i
	var cB, cC, cD, be, cE, cF, cG, V, bf, bg, bh, bi, e, bj, bk, as i
	var bl, at, bm, au, bn, av, bo, t, aw, bp, ax, bq, ay, z, cH, cI i
	var cJ, br, cK, cL, cM, W, bs, bt, bu, bv, f, bw, bx, az, by, aA i
	var bz, aB, bA, aC, bB, w, aD, bC, aE, bD, aF, bE, bF, n, b, bG i
	var aG, bH, aH, cN, cO, cP, cQ, X, Y, K, bI, bJ, bK, aI, bL, aJ i
	var cR, cS, cT, cU, Z, aa, ab, bM, bN, aK, bO, aL, cV, cW, cX, cY i
	var ac, ad, A, o, cZ, bP, aM, bQ, aN, c0, c1, c2, c3, ae, af, L i
	var C, ag, D, aO, j, bR, aP, bS, aQ, c4, c5, c6, c7, ah, ai, E i
	var c8, c9, da, bT, db, dc, dd, aj, bU, bV, bW, bX, g, bY, bZ, aR i
	var b0, aS, b1, aT, b2, aU, b3, x, aV, b4, aW, b5, aX, de, df, dg i
	var b6, dh, di, dj, ak, b7, b8, b9, ca, h, cb, cc, aY, cd, aZ, ce i
	var a0, cf, a1, cg, y, a2, ch, a3, ci, a4, al, cj, dk, k i
	ck = 0
	cl = m.G0
	c = cl - 16
	m.G0 = c
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 23988280, 4)))
	if a5 == ck {
		goto V
	}
	cm = m.T0[a5].(func(*base.Module, i) i)(m, l8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto p
	}
	if cm != 0 {
		goto b
	}
V:
	if l3 == l4 {
		bF = l1
		goto W
	}
	r = 1
	d = l1
	l = l3
X:
	if u(l4) <= u(l) {
		F = 0
		goto q
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	am = a6 & 255
	a7 = 0
	if a7 <= a6 {
		goto r
	}
	an = Fn65293(m, l, l, l4)
	a = m.M
	switch an {
	case 0:
		F = an
		goto q
	case 1:
		goto r
	case 2:
		goto Y
	default:
		N = an
		O = a7
	case 4:
		goto Z
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = O
	F = N
q:
	if F == 0 {
		k = r
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a8 == l7 {
		goto aa
	}
	q = l + F
	a9 = base.B2i32(a8 != l5) | base.B2i32(u(l4) <= u(q))
	if a9 != 0 {
		R = q
		J = F
		goto ab
	}
	if u(l4) <= u(q) {
		G = 0
		goto s
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ao = ba & 255
	bb = 0
	if bb <= ba {
		goto t
	}
	ap = Fn65293(m, q, q, l4)
	a = m.M
	switch ap {
	case 0:
		G = ap
		goto s
	case 1:
		goto t
	case 2:
		goto ac
	default:
		P = ap
		Q = bb
	case 4:
		goto ad
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = Q
	G = P
s:
	if G == 0 {
		k = r
		goto a
	}
	R = q + G
	J = G
ab:
	if u(l2) <= u(d) {
		s = 0
		goto u
	}
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aq = bc & 255
	bd = 0
	if bd <= bc {
		goto v
	}
	ar = Fn65293(m, d, d, l2)
	a = m.M
	switch ar {
	case 0:
		s = ar
		goto u
	case 1:
		goto v
	case 2:
		goto ae
	default:
		T = ar
		U = bd
	case 4:
		goto af
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = U
	s = T
u:
	if s == 0 {
		k = r
		goto a
	}
	cA = *I(p.Add(a, v(u(c))+8))
	if a9&base.B2i32(cA == l6) != 0 {
		goto ag
	}
	if s != 1 {
		goto ah
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB+cC)), 0, 1))))
	ay = cD
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ay
	z = R - J
	if J != 1 {
		goto aj
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cH+cI)), 0, 1))))
	aF = cJ
ak:
	*I(p.Add(a, v(u(c))+8)) = aF
	if ay != aF {
		k = r
		goto a
	}
ag:
	bE = d + s
	if R != l4 {
		d = bE
		l = R
		goto X
	}
	bF = bE
W:
	k = base.B2i32(bF != l2)
a:
	m.G0 = c + 16
	return k
b:
	k = -1
	goto a
p:
	return 0
aa:
	if l == l4 {
		goto f
	}
	n = d
	b = l
w:
	if u(l4) <= u(b) {
		K = 0
		goto x
	}
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	aG = bG & 255
	bH = 0
	if bH <= bG {
		goto y
	}
	aH = Fn65293(m, b, b, l4)
	a = m.M
	switch aH {
	case 0:
		K = aH
		goto x
	case 1:
		goto y
	case 2:
		goto al
	default:
		X = aH
		Y = bH
	case 4:
		goto am
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = Y
	K = X
x:
	if K == 0 {
		k = r
		goto a
	}
	bI = *I(p.Add(a, v(u(c))+8))
	if bI != l7 {
		goto an
	}
	bJ = b + K
	if bJ == l4 {
		goto f
	}
	b = bJ
	goto w
r:
	N = 1
	O = am
	goto c
Z:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	N = 4
	O = cp<<16 | am<<24 | cq<<8 | cr
	goto c
Y:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	N = 2
	O = am<<8 | co
	goto c
t:
	P = 1
	Q = ao
	goto d
ad:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	P = 4
	Q = ct<<16 | ao<<24 | cu<<8 | cv
	goto d
ac:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	P = 2
	Q = ao<<8 | cs
	goto d
v:
	T = 1
	U = aq
	goto e
af:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	T = 4
	U = cx<<16 | aq<<24 | cy<<8 | cz
	goto e
ae:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	T = 2
	U = aq<<8 | cw
	goto e
ah:
	be = -1
	switch s + be {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
		av = 0
	case 3:
		goto aq
	}
z:
	bo = Fn65303(m, l0, d, s, 1)
	a = m.M
	if bo != 0 {
		goto ar
	}
	t = av
as:
	if u(t) < 65536 {
		ax = t
		goto A
	}
	aw = 255
	bp = 10
	ax = t&aw + ((i(u(t)>>24)*bp+i(u(t)>>16)&aw)*126+i(u(t)>>8)&aw)*bp + -18464434
A:
	bq = ax
at:
	ay = bq
	goto ai
h:
	if 32095 < u(e+-33088) {
		goto au
	}
	bj = e & 255
	if 127 < u(bj) {
		goto av
	}
	bk = -64
aw:
	au = (bj+i(u(e)>>8)*190+bk)<<1 + 12953588
B:
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))))
	if bn == 0 {
		av = e
		goto z
	}
	bq = bn | -6291456
	goto at
aq:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bf = 24
	bg = 65280
	bh = 8
	bi = V<<(uint(bf)%32) | V&bg<<(uint(bh)%32) | (i(u(V)>>(uint(bh)%32))&bg | i(u(V)>>(uint(bf)%32)))
	if bi == -29753799 {
		ax = be
		goto A
	}
	e = bi
	goto h
ap:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	e = cF<<8 | cG
	goto h
ao:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = cE
	goto h
au:
	if 16553210 < u(e+2126971592) {
		goto ax
	}
	as = 255
	bl = 10
	au = (e&as+((i(u(e)>>24)*bl+i(u(e)>>16)&as)*126+i(u(e)>>8)&as)*bl)<<1 + 9653212
	goto B
av:
	bk = -65
	goto aw
ax:
	if 50796032 < u(e+1791851978) {
		av = e
		goto z
	}
	at = 255
	bm = 10
	au = (e&at+((i(u(e)>>24)*bm+i(u(e)>>16)&at)*126+i(u(e)>>8)&at)*bm)<<1 + 9182300
	goto B
ar:
	t = bo
	goto as
aj:
	br = -1
	switch J + br {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		aC = 0
	case 3:
		goto aA
	}
C:
	bB = Fn65303(m, l0, z, J, 1)
	a = m.M
	if bB != 0 {
		goto aB
	}
	w = aC
aC:
	if u(w) < 65536 {
		aE = w
		goto D
	}
	aD = 255
	bC = 10
	aE = w&aD + ((i(u(w)>>24)*bC+i(u(w)>>16)&aD)*126+i(u(w)>>8)&aD)*bC + -18464434
D:
	bD = aE
aD:
	aF = bD
	goto ak
i:
	if 32095 < u(f+-33088) {
		goto aE
	}
	bw = f & 255
	if 127 < u(bw) {
		goto aF
	}
	bx = -64
aG:
	aB = (bw+i(u(f)>>8)*190+bx)<<1 + 12953588
E:
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	if bA == 0 {
		aC = f
		goto C
	}
	bD = bA | -6291456
	goto aD
aA:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bs = 24
	bt = 65280
	bu = 8
	bv = W<<(uint(bs)%32) | W&bt<<(uint(bu)%32) | (i(u(W)>>(uint(bu)%32))&bt | i(u(W)>>(uint(bs)%32)))
	if bv == -29753799 {
		aE = br
		goto D
	}
	f = bv
	goto i
az:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
	f = cL<<8 | cM
	goto i
ay:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	f = cK
	goto i
aE:
	if 16553210 < u(f+2126971592) {
		goto aH
	}
	az = 255
	by = 10
	aB = (f&az+((i(u(f)>>24)*by+i(u(f)>>16)&az)*126+i(u(f)>>8)&az)*by)<<1 + 9653212
	goto E
aF:
	bx = -65
	goto aG
aH:
	if 50796032 < u(f+1791851978) {
		aC = f
		goto C
	}
	aA = 255
	bz = 10
	aB = (f&aA+((i(u(f)>>24)*bz+i(u(f)>>16)&aA)*126+i(u(f)>>8)&aA)*bz)<<1 + 9182300
	goto E
aB:
	w = bB
	goto aC
f:
	k = 0
	goto a
aI:
	if n == l2 {
		goto b
	}
	if u(l4) <= u(b) {
		A = 0
		goto F
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	aK = bN & 255
	bO = 0
	if bO <= bN {
		goto G
	}
	aL = Fn65293(m, b, b, l4)
	a = m.M
	switch aL {
	case 0:
		A = aL
		goto F
	case 1:
		goto G
	case 2:
		goto aJ
	default:
		ac = aL
		ad = bO
	case 4:
		goto aK
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = ad
	A = ac
F:
	if A == 0 {
		k = r
		goto a
	}
	o = b + A
	cZ = *I(p.Add(a, v(u(c))+8))
	if cZ != l5 {
		C = A
		ag = o
		goto H
	}
	if u(l4) <= u(o) {
		C = A
		ag = o
		goto H
	}
	if u(l4) <= u(o) {
		L = 0
		goto I
	}
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aM = bP & 255
	bQ = 0
	if bQ <= bP {
		goto J
	}
	aN = Fn65293(m, o, o, l4)
	a = m.M
	switch aN {
	case 0:
		L = aN
		goto I
	case 1:
		goto J
	case 2:
		goto aL
	default:
		ae = aN
		af = bQ
	case 4:
		goto aM
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = af
	L = ae
I:
	if L == 0 {
		k = r
		goto a
	}
	C = L
	ag = o + L
H:
	D = ag - C
	aO = n
aN:
	if aO == l2 {
		goto b
	}
	j = aO
aO:
	if u(l2) <= u(j) {
		E = 0
		goto K
	}
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aP = bR & 255
	bS = 0
	if bS <= bR {
		goto L
	}
	aQ = Fn65293(m, j, j, l2)
	a = m.M
	switch aQ {
	case 0:
		E = aQ
		goto K
	case 1:
		goto L
	case 2:
		goto aP
	default:
		ah = aQ
		ai = bS
	case 4:
		goto aQ
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = ai
	E = ah
K:
	switch E {
	case 0:
		k = 1
		goto a
	case 1:
		goto aR
	default:
	}
	bT = -1
	switch E + bT {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
		aU = 0
	case 3:
		goto aU
	}
M:
	b3 = Fn65303(m, l0, j, E, 1)
	a = m.M
	if b3 != 0 {
		goto aV
	}
	x = aU
aW:
	if u(x) < 65536 {
		aW = x
		goto N
	}
	aV = 255
	b4 = 10
	aW = x&aV + ((i(u(x)>>24)*b4+i(u(x)>>16)&aV)*126+i(u(x)>>8)&aV)*b4 + -18464434
N:
	b5 = aW
aX:
	aX = b5
aY:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aX
	if C != 1 {
		goto aZ
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(de+df)), 0, 1))))
	a4 = dg
a0:
	al = j + E
	*I(p.Add(a, v(u(c))+8)) = a4
	if aX == a4 {
		goto O
	}
	if al == l2 {
		goto b
	}
	j = al
	goto aO
y:
	X = 1
	Y = aG
	goto g
am:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	X = 4
	Y = cO<<16 | aG<<24 | cP<<8 | cQ
	goto g
al:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	X = 2
	Y = aG<<8 | cN
	goto g
an:
	if bI != l6 {
		goto aI
	}
	if u(l2) <= u(n) {
		ab = 0
		goto P
	}
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aI = bK & 255
	bL = 0
	if bL <= bK {
		goto Q
	}
	aJ = Fn65293(m, n, n, l2)
	a = m.M
	switch aJ {
	case 0:
		ab = aJ
		goto P
	case 1:
		goto Q
	case 2:
		goto a1
	default:
		Z = aJ
		aa = bL
	case 4:
		goto a2
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = aa
	ab = Z
P:
	if ab == 0 {
		k = r
		goto a
	}
	bM = b + K
	if bM == l4 {
		goto f
	}
	n = n + ab
	b = bM
	goto w
Q:
	Z = 1
	aa = aI
	goto m
a2:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	Z = 4
	aa = cS<<16 | aI<<24 | cT<<8 | cU
	goto m
a1:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	Z = 2
	aa = aI<<8 | cR
	goto m
G:
	ac = 1
	ad = aK
	goto j
aK:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	ac = 4
	ad = cW<<16 | aK<<24 | cX<<8 | cY
	goto j
aJ:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	ac = 2
	ad = aK<<8 | cV
	goto j
J:
	ae = 1
	af = aM
	goto k
aM:
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	ae = 4
	af = c1<<16 | aM<<24 | c2<<8 | c3
	goto k
aL:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	ae = 2
	af = aM<<8 | c0
	goto k
O:
	cj = Fn65311(m, l0, al, l2, ag, l4, l5, l6, l7, l8+1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto p
	}
	if 1 <= cj {
		aO = al
		goto aN
	}
	k = cj
	goto a
aR:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8+c9)), 0, 1))))
	aX = da
	goto aY
L:
	ah = 1
	ai = aP
	goto l
aQ:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	ah = 4
	ai = c5<<16 | aP<<24 | c6<<8 | c7
	goto l
aP:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	ah = 2
	ai = aP<<8 | c4
	goto l
n:
	if 32095 < u(g+-33088) {
		goto a3
	}
	bY = g & 255
	if 127 < u(bY) {
		goto a4
	}
	bZ = -64
a5:
	aT = (bY+i(u(g)>>8)*190+bZ)<<1 + 12953588
R:
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	if b2 == 0 {
		aU = g
		goto M
	}
	b5 = b2 | -6291456
	goto aX
aU:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bU = 24
	bV = 65280
	bW = 8
	bX = aj<<(uint(bU)%32) | aj&bV<<(uint(bW)%32) | (i(u(aj)>>(uint(bW)%32))&bV | i(u(aj)>>(uint(bU)%32)))
	if bX == -29753799 {
		aW = bT
		goto N
	}
	g = bX
	goto n
aT:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	g = dc<<8 | dd
	goto n
aS:
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	g = db
	goto n
a3:
	if 16553210 < u(g+2126971592) {
		goto a6
	}
	aR = 255
	b0 = 10
	aT = (g&aR+((i(u(g)>>24)*b0+i(u(g)>>16)&aR)*126+i(u(g)>>8)&aR)*b0)<<1 + 9653212
	goto R
a4:
	bZ = -65
	goto a5
a6:
	if 50796032 < u(g+1791851978) {
		aU = g
		goto M
	}
	aS = 255
	b1 = 10
	aT = (g&aS+((i(u(g)>>24)*b1+i(u(g)>>16)&aS)*126+i(u(g)>>8)&aS)*b1)<<1 + 9182300
	goto R
aV:
	x = b3
	goto aW
aZ:
	b6 = -1
	switch C + b6 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
		a1 = 0
	case 3:
		goto a9
	}
S:
	cg = Fn65303(m, l0, D, C, 1)
	a = m.M
	if cg != 0 {
		goto ba
	}
	y = a1
bb:
	if u(y) < 65536 {
		a3 = y
		goto T
	}
	a2 = 255
	ch = 10
	a3 = y&a2 + ((i(u(y)>>24)*ch+i(u(y)>>16)&a2)*126+i(u(y)>>8)&a2)*ch + -18464434
T:
	ci = a3
bc:
	a4 = ci
	goto a0
o:
	if 32095 < u(h+-33088) {
		goto bd
	}
	cb = h & 255
	if 127 < u(cb) {
		goto be
	}
	cc = -64
bf:
	a0 = (cb+i(u(h)>>8)*190+cc)<<1 + 12953588
U:
	cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 2))))
	if cf == 0 {
		a1 = h
		goto S
	}
	ci = cf | -6291456
	goto bc
a9:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	b7 = 24
	b8 = 65280
	b9 = 8
	ca = ak<<(uint(b7)%32) | ak&b8<<(uint(b9)%32) | (i(u(ak)>>(uint(b9)%32))&b8 | i(u(ak)>>(uint(b7)%32)))
	if ca == -29753799 {
		a3 = b6
		goto T
	}
	h = ca
	goto o
a8:
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	h = di<<8 | dj
	goto o
a7:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	h = dh
	goto o
bd:
	if 16553210 < u(h+2126971592) {
		goto bg
	}
	aY = 255
	cd = 10
	a0 = (h&aY+((i(u(h)>>24)*cd+i(u(h)>>16)&aY)*126+i(u(h)>>8)&aY)*cd)<<1 + 9653212
	goto U
be:
	cc = -65
	goto bf
bg:
	if 50796032 < u(h+1791851978) {
		a1 = h
		goto S
	}
	aZ = 255
	ce = 10
	a0 = (h&aZ+((i(u(h)>>24)*ce+i(u(h)>>16)&aZ)*126+i(u(h)>>8)&aZ)*ce)<<1 + 9182300
	goto U
ba:
	y = cg
	goto bb
	goto O
}
func Fn65596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, j, y, d, e, f, k, z, Q, R, A, C, T, D, U, V i
	var W, b, c, l, E, X, F, Y, G, Z, aa, g, o, J, K, L i
	var N, O, P, ab, ac, ad, ae, af, q, ag, ah, ai, aj, aq, ak, al i
	var ar, n, as, am, an, at, r, ao, s, t, w, x, ap i
	h = l3 + l4
	j = l1 + l2
	if l2 == 0 {
		w = l1
		x = l3
		goto c
	}
	if l4 == 0 {
		w = l1
		x = l3
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	e = l3
	f = 0
h:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	z = k & 255
	if k <= -1 {
		goto i
	}
	b = z
	c = 1
a:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	E = l & 255
	if -1 < l {
		g = E
		o = 1
		goto d
	}
	if 4294967263 < u(l) {
		goto j
	}
	if u(l) < 4294967234 {
		goto b
	}
	if u(h) < u(e+2) {
		goto b
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if X&192 != 128 {
		goto b
	}
	g = X&63 | E<<6&1984
	o = 2
d:
	if c < 1 {
		goto b
	}
	if o != 0 {
		goto k
	}
b:
	J = h - e
	K = j - d
	if J < K {
		goto l
	}
	L = K
m:
	N = 0
	if L == N {
		q = N
		goto e
	}
	O = d
	P = e
	ab = L
n:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ac != ad {
		goto o
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		O = O + ae
		P = P + ae
		ab = af
		goto n
	}
	q = N
e:
	if q != 0 {
		goto p
	}
	ag = K - J
q:
	return ag
c:
	if l5 != 0 {
		goto r
	}
	ap = j - w
s:
	return x - h + ap
t:
	w = t
	x = s
	goto c
i:
	if 4294967263 < u(k) {
		goto u
	}
	Q = 0
	if u(k) < 4294967234 {
		b = f
		c = Q
		goto a
	}
	if u(d+2) <= u(j) {
		goto v
	}
	b = f
	c = -102
	goto a
u:
	A = 0
	if 4294967279 < u(k) {
		b = f
		c = A
		goto a
	}
	if u(d+3) <= u(j) {
		goto w
	}
	b = f
	c = -103
	goto a
v:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if R&192 != 128 {
		b = f
		c = Q
		goto a
	}
	b = R&63 | z<<6&1984
	c = 2
	goto a
w:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	if C&49344 != 32896 {
		b = f
		c = A
		goto a
	}
	T = z << 12 & 61440
	D = T | C<<6&4032
	U = D | i(u(C)>>8)&63
	if u(D) < 2048 {
		b = U
		c = A
		goto a
	}
	if u(T) < 57344 {
		goto x
	}
	V = 3
y:
	if 55295 < u(D) {
		goto z
	}
	W = 3
A:
	b = U
	c = W
	goto a
x:
	V = 0
	goto y
z:
	W = V
	goto A
k:
	ah = *I(p.Add(a, v(u(l0))+12))
	ai = 65533
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(aj) < u(b) {
		n = ai
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(b)>>6)&67108860)), 0, 4)))
	if ak != 0 {
		goto B
	}
	n = b
f:
	if u(aj) < u(g) {
		r = ai
		goto g
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(g)>>6)&1020)), 0, 4)))
	if am != 0 {
		goto C
	}
	r = g
g:
	if n == r {
		goto D
	}
	if u(r) < u(n) {
		goto E
	}
	ao = -1
F:
	return ao
j:
	if 4294967279 < u(l) {
		goto b
	}
	if u(h) < u(e+3) {
		goto b
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	if F&49344 != 32896 {
		goto b
	}
	Y = E << 12 & 61440
	G = Y | F<<6&4032
	if u(G) < 2048 {
		goto b
	}
	if u(Y) < 57344 {
		goto G
	}
	Z = 3
H:
	if 55295 < u(G) {
		goto I
	}
	aa = 3
J:
	g = G | i(u(F)>>8)&63
	o = aa
	goto d
G:
	Z = 0
	goto H
I:
	aa = Z
	goto J
l:
	L = J
	goto m
o:
	q = ac - ad
	goto e
p:
	ag = q
	goto q
B:
	if ah&32768 != 0 {
		goto K
	}
	al = 8
L:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ak+b&255*12+al)), 0, 4)))
	n = ar
	goto f
K:
	al = 4
	goto L
C:
	if ah&32768 != 0 {
		goto M
	}
	an = 8
N:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(am+g&255*12+an)), 0, 4)))
	r = at
	goto g
M:
	an = 4
	goto N
D:
	s = e + o
	t = d + c
	if u(j) <= u(t) {
		w = t
		x = s
		goto c
	}
	if u(s) < u(h) {
		d = t
		e = s
		f = n
		goto h
	}
	goto t
E:
	ao = 1
	goto F
r:
	ap = 0
	goto s
}
func Fn66093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, ay, az, aA, e, aB, aC, aD, r, aE, Q, s, aF, R, t, w i
	var T, V, x, W, aG, X, aH, Y, aI, Z, f, aJ, aK, aL, y, aM i
	var aa, z, aN, ab, A, C, ac, ad, D, ae, aO, af, aP, ag, aQ, ah i
	var g, aR, aS, aT, E, aU, ai, F, aV, aj, G, H, ak, al, K, am i
	var aW, an, aX, ao, aY, ap, c, aq, k, aZ, l, a0, L, a1, a2, d i
	var a3, a4, ar i
	var N, n, as, at, O, o, au, av, P, q, aw, ax j
	_ = a0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h&1 == 0 {
		e = l1
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	az = Fn66024(m, l2, 1, ay&-4, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
c:
	if h&2 == 0 {
		w = e
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(e) < u(aB) {
		r = e
		goto e
	}
	aC = Fn66231(m, l2, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = aC
e:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	aE = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aE)
	Q = r + 1
	if 128 <= v(N) {
		goto f
	}
	t = Q
	at = N
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(at)
	w = t + 1
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if T == 0 {
		f = w
		goto h
	}
	V = w
	x = 4
	W = T
i:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aG+x)), 0, 4)))
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(12), 4)))))
	Y = Fn66321(m, 3, X, aH, V, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = W + -1
	if Z != 0 {
		V = Y
		x = x + 4
		W = Z
		goto i
	}
	f = Y
h:
	if h&4 == 0 {
		C = f
		goto j
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(f) < u(aJ) {
		y = f
		goto k
	}
	aK = Fn66231(m, l2, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = aK
k:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	aM = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aM)
	aa = y + 1
	if 128 <= v(O) {
		goto l
	}
	A = aa
	av = O
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(av)
	C = A + 1
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if ac == 0 {
		g = C
		goto n
	}
	ad = C
	D = 4
	ae = ac
o:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aO+D)), 0, 4)))
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(12), 4)))))
	ag = Fn66321(m, 5, af, aP, ad, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ah = ae + -1
	if ah != 0 {
		ad = ag
		D = D + 4
		ae = ah
		goto o
	}
	g = ag
n:
	if h&8 == 0 {
		H = g
		goto p
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(g) < u(aR) {
		E = g
		goto q
	}
	aS = Fn66231(m, l2, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	E = aS
q:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	aU = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aU)
	ai = E + 1
	if 128 <= v(P) {
		goto r
	}
	G = ai
	ax = P
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ax)
	H = G + 1
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if ak == 0 {
		c = H
		goto t
	}
	al = H
	K = 4
	am = ak
u:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(aW+K)), 0, 4)))
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an, i(12), 4)))))
	ao = Fn66321(m, 7, an, aX, al, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ap = am + -1
	if ap != 0 {
		al = ao
		K = K + 4
		am = ap
		goto u
	}
	c = ao
t:
	aq = *I(p.Add(a, v(u(l0))+4))
	if aq&1 == 0 {
		ar = c
		goto b
	}
	k = aq & -2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 15, 1))))
	a0 = base.B2i32(l < 0)
	if l < 0 {
		goto v
	}
	L = k + 4
w:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a2 = *I(p.Add(a, v(u(k))+8))
	if l < 0 {
		goto x
	}
	d = l
y:
	if d <= a1-c {
		goto z
	}
	a3 = Fn66232(m, l2, L, d, c)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		return a3
	}
a:
	return 0
f:
	s = Q
	n = N
A:
	aF = base.I32_wrap_i64(n) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aF)
	R = s + 1
	as = j(v(n) >> 7)
	if 16383 < v(n) {
		s = R
		n = as
		goto A
	}
	t = R
	at = as
	goto g
l:
	z = aa
	o = O
B:
	aN = base.I32_wrap_i64(o) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aN)
	ab = z + 1
	au = j(v(o) >> 7)
	if 16383 < v(o) {
		z = ab
		o = au
		goto B
	}
	A = ab
	av = au
	goto m
r:
	F = ai
	q = P
C:
	aV = base.I32_wrap_i64(q) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aV)
	aj = F + 1
	aw = j(v(q) >> 7)
	if 16383 < v(q) {
		F = aj
		q = aw
		goto C
	}
	G = aj
	ax = aw
	goto s
b:
	return ar
v:
	L = aZ
	goto w
z:
	if d == 0 {
		goto D
	}
	base.MemoryCopy(m, c, L, d)
D:
	ar = c + d
	goto b
x:
	d = a2
	goto y
}
func Fn66265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ce, l, X, aP, C, aQ, r, c, Y, Z, aR, k, D, o, s, cf i
	var aS, cg, ch, aT, e, E, aU, ci, aV, aW, cj, aX, g, ck, F, G i
	var aY, aZ, aa, a0, ab, ac, t, a1, w, a2, a3, a4, a5, cl, cm, a6 i
	var a7, ad, ae, af, a8, a9, ba, bb, bc, q, ag, bd, be, bf, cn, bg i
	var ah, bh, co, ai, bi, aj, cp, bj, bk, H, bl, bm, bn, ak, cq, bo i
	var bp, cr, cs, ct, cu, x, d, al, bq, br, f, bs, bt, bu, bv, K i
	var am, an, bw, bx, by, bz, ao, ap, cv, cw, aq, bA, bB, bC, y, ar i
	var as, bD, bE, bF, bG, cx, bH, cy, cz, at, au, av, bI, cA, cB, aw i
	var ax, ay, az, bJ, bK, bL, aA, bM, bN, bO, aB, aC, aD, cC, aE, cD i
	var cE, cF, cG, n, bP, bQ, bR, aF, L, N, bS, aG, bT, h, bU, bV i
	var cH, cI, bW, aH, cJ, cK, bX, O, bY, cL, cM, cN, cO, bZ, P, cP i
	var cQ, cR, aI, aJ, aK, b0, b1, z, b2, cS, cT, b3, Q, aL, b4, cU i
	var cV, R, S, b5, cW, cX, b6, b7, b8, cY, b9, cZ, aM, T, c0, U i
	var ca, c1, c2, cb, c3 i
	var A, aN, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh j
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, V, W, cc, aO, ds, cd j
	ce = m.G0
	l = ce - 16
	m.G0 = l
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = A
	X = base.I32_wrap_i64(j(v(A) >> 32))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = base.I32_wrap_i64(A)
	if aP != C {
		goto h
	}
	cc = A
	h = aP
	bU = C
	bV = X
i:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if cH != 0 {
		goto b
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 7, 1))))
	if cI == 0 {
		goto j
	}
	bW = 14734920
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = bW
	bX = bW
k:
	*I(p.Add(a, u(l1))) = bX
	O = l1 + 4
	bY = i(*B(p.Add(a, v(u(h))+7)))
	if bY == 0 {
		goto l
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cL != 0 {
		goto b
	}
	b8 = (bY*24 + 15) & 16376
m:
	Fn9018(m, h, b8)
	a = m.M
b:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if cY != 0 {
		aO = cc
		aM = bU
		T = bV
		goto c
	}
	b9 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b9
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 6, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = cZ
n:
	m.G0 = l + 16
	return
c:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 6, 1))))
	if T != c0 {
		cd = aO
		goto o
	}
	*I(p.Add(a, v(u(l))+12)) = T + -1
	U = l + 8
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 7, 1))))
	if c1 == 0 {
		goto p
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	cb = c2 + 1
	*I(p.Add(a, v(u(U))+4)) = cb
	c3 = i(*B(p.Add(a, v(u(ca))+6)))
	if cb < c3 {
		goto q
	}
p:
	Fn66264(m, U)
	a = m.M
q:
	ds = *J(p.Add(a, v(u(l))+8))
	cd = ds
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = cd
	goto n
h:
	aQ = l1 + 4
	aN = A
	r = X
	c = C
	Y = C
	Z = X
	aR = 1
r:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 4 < u(k) {
		aO = aN
		aM = Y
		T = Z
		goto c
	}
	D = *I(p.Add(a, u(c)))
	o = i(*B(p.Add(a, v(u(c))+4)))
	if o == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D+(o+-1)&255<<2+248)), 0, 4)))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6, 1))))
	aS = cf + 1
	if 10 < u(aS+k) {
		goto e
	}
	*I(p.Add(a, v(u(l2))+4)) = r + aS
	Fn66266(m, s, c, aQ)
	a = m.M
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if cg != c {
		goto s
	}
	*I(p.Add(a, v(u(l1))+8)) = s
s:
	*I(p.Add(a, u(l2))) = s
	bP = s
	bQ = 1
t:
	if aR&1 == 0 {
		W = aN
		aF = bP
		L = Y
		N = Z
		goto u
	}
	V = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l))+8)) = V
	bR = base.I32_wrap_i64(V)
	W = V
	aF = bR
	L = bR
	N = base.I32_wrap_i64(j(v(V) >> 32))
u:
	if bQ == 0 {
		aO = W
		aM = L
		T = N
		goto c
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))))
	*I(p.Add(a, v(u(l2))+4)) = bS
	aG = *I(p.Add(a, u(aF)))
	*I(p.Add(a, u(l2))) = aG
	bT = *I(p.Add(a, u(l1)))
	if aG != bT {
		aN = W
		r = bS
		c = aG
		Y = L
		Z = N
		aR = 0
		goto r
	}
	cc = W
	h = bT
	bU = L
	bV = N
	goto i
e:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 6, 1))))
	if u(ch) <= u(o) {
		goto d
	}
	aT = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D+(o+aT)&255<<2+248)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if 10 < u(k+E+aT) {
		goto v
	}
	Fn66266(m, c, e, aQ)
	a = m.M
	aU = 1
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if ci != e {
		n = aU
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = c
	n = aU
a:
	bP = c
	bQ = n
	goto t
d:
	x = 0
	if o == x {
		n = x
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D+(o+-1)&255<<2+248)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if u(al) < 6 {
		n = x
		goto a
	}
	if k == 0 {
		goto w
	}
	if k <= r {
		n = x
		goto a
	}
w:
	bq = (al + -1) & 255
	br = i(u((al-k)&254) >> 1)
	if u(bq) < u(br) {
		goto x
	}
	f = br
y:
	bs = c + 8
	bt = i(*B(p.Add(a, v(u(c))+6)))
	if bt == 0 {
		goto z
	}
	bu = c + -16
	bv = 24
	K = bt * bv
A:
	am = bu + f*bv + K
	an = bu + K
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = dg
	bw = 16
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(an+bw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am+bw)), 0, 8))) = dh
	bx = 8
	di = *J(p.Add(a, base.MemoryEA(m, v(u(an+bx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am+bx)), 0, 8))) = di
	by = K + -24
	if by != 0 {
		K = by
		goto A
	}
z:
	bz = f + -1
	ao = 24
	ap = bs + bz*ao
	cv = *I(p.Add(a, u(d)))
	cw = i(*B(p.Add(a, v(u(d))+4)))
	aq = cv + cw*ao
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = dj
	bA = 16
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(aq+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap+bA)), 0, 8))) = dk
	bB = 8
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(aq+bA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap+bB)), 0, 8))) = dl
	bC = i(*B(p.Add(a, v(u(d))+6)))
	if bz == 0 {
		bH = bC
		goto B
	}
	y = bs
	ar = f * -24
C:
	as = bC*24 + d + 32 + ar
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = dm
	bD = 16
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(as+bD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+bD)), 0, 8))) = dn
	bE = 8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(as+bE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+bE)), 0, 8))) = do
	bF = 24
	bG = ar + bF
	if bG != -24 {
		y = y + bF
		ar = bG
		goto C
	}
	cx = i(*B(p.Add(a, v(u(d))+6)))
	bH = cx
B:
	cy = *I(p.Add(a, u(d)))
	cz = i(*B(p.Add(a, v(u(d))+4)))
	at = 24
	au = cy + cz*at
	av = d + bB + (bH-f)*at
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8))) = dp
	bI = 16
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(av+bI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au+at)), 0, 8))) = dq
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(av+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au+bI)), 0, 8))) = dr
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if cA != 0 {
		goto f
	}
	cB = i(*B(p.Add(a, v(u(c))+6)))
	aw = cB + 1
	ax = aw & 255
	if ax != aw {
		goto D
	}
	ay = ax
	az = ax<<2 + c + 244
	bJ = aw
E:
	bK = f + -1 + ay
	bL = 255
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+248+bK&bL<<2)), 0, 4))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 1))) = b(bK)
	bM = -1
	bN = bJ + bM
	if bN&bL != 0 {
		ay = ay + bM
		az = az + -4
		bJ = bN
		goto E
	}
D:
	if f == 0 {
		goto f
	}
	bO = 248
	aB = c + bO
	aC = 0
F:
	aD = aC + 1
	cC = i(*B(p.Add(a, v(u(d))+6)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d+bO+(aD-f+cC)&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 1))) = b(aC)
	if f != aD {
		aB = aB + 4
		aC = aD
		goto F
	}
f:
	cD = i(*B(p.Add(a, v(u(d))+6)))
	cE = cD - f
	*B(p.Add(a, v(u(d))+6)) = b(cE)
	cF = i(*B(p.Add(a, v(u(c))+6)))
	cG = cF + f
	*B(p.Add(a, v(u(c))+6)) = b(cG)
	*I(p.Add(a, v(u(l2))+4)) = r + f
	n = x
	goto a
v:
	if u(E) < 6 {
		goto d
	}
	if k == 0 {
		goto G
	}
	if r < 1 {
		goto d
	}
G:
	aV = 255
	aW = (E + -1) & aV
	cj = base.I32_div_s(E-k, i(2))
	aX = cj & aV
	if u(aW) < u(aX) {
		goto H
	}
	g = aX
I:
	ck = i(*B(p.Add(a, v(u(c))+6)))
	F = 24
	G = c + ck*F
	aY = *I(p.Add(a, u(c)))
	aZ = i(*B(p.Add(a, v(u(c))+4)))
	aa = aY + aZ*F
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = c4
	a0 = 16
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(aa+a0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+a0)), 0, 8))) = c5
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(aa+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+F)), 0, 8))) = c6
	ab = e + 8
	ac = g + -1
	if ac == 0 {
		a6 = aY
		a7 = aZ
		goto J
	}
	t = G + 32
	a1 = ac * 24
	w = ab
K:
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = c7
	a2 = 16
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(w+a2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+a2)), 0, 8))) = c8
	a3 = 8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(w+a3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+a3)), 0, 8))) = c9
	a4 = 24
	a5 = a1 + -24
	if a5 != 0 {
		t = t + a4
		a1 = a5
		w = w + a4
		goto K
	}
	cl = i(*B(p.Add(a, v(u(c))+4)))
	cm = *I(p.Add(a, u(c)))
	a6 = cm
	a7 = cl
J:
	ad = 24
	ae = a6 + a7*ad
	af = ab + ac*ad
	da = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = da
	a8 = 16
	db = *J(p.Add(a, base.MemoryEA(m, v(u(af+a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+ad)), 0, 8))) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(af+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+a8)), 0, 8))) = dc
	a9 = i(*B(p.Add(a, v(u(e))+6)))
	if a9 == g {
		goto L
	}
	ba = 24
	bb = g * ba
	bc = a9 * ba
	q = ab
M:
	ag = q + bb
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = dd
	bd = 16
	de = *J(p.Add(a, base.MemoryEA(m, v(u(ag+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+bd)), 0, 8))) = de
	be = 8
	df = *J(p.Add(a, base.MemoryEA(m, v(u(ag+be)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+be)), 0, 8))) = df
	bf = bc + -24
	if bb != bf {
		bc = bf
		q = q + 24
		goto M
	}
L:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if cn != 0 {
		goto g
	}
	if g == 0 {
		goto N
	}
	bg = 248
	ah = e + bg
	bh = 0
O:
	co = i(*B(p.Add(a, v(u(c))+6)))
	ai = bh + 1
	bi = co + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bg+bi&255<<2)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 1))) = b(bi)
	if g != ai {
		ah = ah + 4
		bh = ai
		goto O
	}
N:
	cp = i(*B(p.Add(a, v(u(e))+6)))
	if u(cp) < u(g) {
		goto g
	}
	bj = e + 248
	bk = 0
	H = bk
	bl = bk
P:
	bm = 2
	bn = 255
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bj+(H+g)&bn<<(uint(bm)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+bl<<(uint(bm)%32))), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 1))) = b(H)
	cq = i(*B(p.Add(a, v(u(e))+6)))
	bo = H + 1
	bp = bo & bn
	if bp <= cq-g {
		H = bo
		bl = bp
		goto P
	}
g:
	cr = i(*B(p.Add(a, v(u(c))+6)))
	cs = cr + g
	*B(p.Add(a, v(u(c))+6)) = b(cs)
	ct = i(*B(p.Add(a, v(u(e))+6)))
	cu = ct - g
	*B(p.Add(a, v(u(e))+6)) = b(cu)
	n = 0
	goto a
H:
	g = aW
	goto I
x:
	f = bq
	goto y
j:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h+248)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	*I(p.Add(a, u(aH))) = cK
	bX = aH
	goto k
l:
	cM = i(*B(p.Add(a, v(u(h))+6)))
	if cM != 0 {
		goto Q
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cN != 0 {
		goto b
	}
	b8 = 296
	goto m
Q:
	cO = *I(p.Add(a, u(h)))
	bZ = h
R:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+248)), 0, 4)))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 7, 1))))
	if cP == 0 {
		bZ = P
		goto R
	}
	cQ = *I(p.Add(a, u(P)))
	cR = i(*B(p.Add(a, v(u(P))+4)))
	aI = cQ
	aJ = cR
S:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ<<2+248)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 7, 1))))
	if b0 != 0 {
		b3 = aK
		Q = aI
		aL = aJ
		b4 = b0
		goto T
	}
	b1 = aK
U:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b1+248)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 7, 1))))
	if b2 == 0 {
		b1 = z
		goto U
	}
	cS = *I(p.Add(a, u(z)))
	cT = i(*B(p.Add(a, v(u(z))+4)))
	b3 = z
	Q = cS
	aL = cT
	b4 = b2
T:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cU != 0 {
		goto V
	}
	Fn9018(m, b3, (b4*24+15)&16376)
	a = m.M
V:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 6, 1))))
	if u(aL) < u(cV) {
		b6 = Q
		b7 = aL
		goto W
	}
	R = Q
X:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 1))))
	cW = *I(p.Add(a, u(O)))
	if cW != 0 {
		goto Y
	}
	Fn9018(m, R, 296)
	a = m.M
Y:
	if S == cO {
		goto b
	}
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 1))))
	if u(cX) <= u(b5) {
		R = S
		goto X
	}
	b6 = S
	b7 = b5
W:
	aI = b6
	aJ = b7 + 1
	goto S
}
