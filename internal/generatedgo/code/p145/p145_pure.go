package p145

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p144"
	"sync/atomic"
	p "unsafe"
)

func Fn911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, d, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, af, t, ag i
	var ah, ai, aj, ak, al, am, g, w, x, an, y, ao, ap, aq, ar, as i
	var at, au, z, av, aw, ax, h, ay, A, az, aA, C, aB, aC, aD, aE i
	var aF, j, aG, aH, aI, aJ, D, aK, aL, E, aM, F, aN, aO, G, aP i
	var aQ, aR, aS, aT, aU, aV, H, aW, aX, aY, aZ, a0, a1, a2, k, J i
	var K, a3, L, a4, a5, a6, a7, e, a8, l, a9, ba, bb, c, n, bc i
	var bd, be, bf, bg, N, bh, bi, O, bj, bk, bl, o, bm, P, bn, bo i
	var Q, bp, bq, br, bs, bt, q, bu, bv, bw, bx, r, by, bz, bA, bB i
	var s, bC, bD, bE, bF, R, bG, bH, S, bI, bJ, b i
	_, _, _, _, _, _ = ac, ai, ap, aS, aY, a5
	T = m.G0
	d = T - 16
	m.G0 = d
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2254, 1))))
	if V != 2 {
		goto m
	}
	W = *I(p.Add(a, v(u(l0))+1880))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 660, 4)))
	if X != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 522379, 1935, 315967)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 47, 350, f, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = f
b:
	m.G0 = d + 16
	return b
d:
	b = 4
	goto b
e:
	b = 0
	goto b
c:
	b = 2
	goto b
m:
	aR = *I(p.Add(a, v(u(l0))+52))
	if aR != 8 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+52)) = 1
o:
	aS = Fn2576(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l0))+1880))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 668, 4)))
	H = Fn196(m, l0, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 0 < H {
		goto f
	}
	aX = *I(p.Add(a, v(u(l0))+1936))
	if aX == 0 {
		goto f
	}
	aY = Fn2580(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 522379, 2125, 378512)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+1968))
	k = 9374796
p:
	J = k + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	if K == 0 {
		goto q
	}
	if K != a2 {
		k = J
		goto p
	}
q:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	L = 0
	Fn863(m, l0, a3, 134, L, L)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b = 0
	goto b
n:
	ab = *I(p.Add(a, v(u(l0))+52))
	if ab != 8 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+52)) = 1
r:
	ac = Fn2576(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+1880))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 660, 4)))
	t = Fn194(m, l0, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if 0 < t {
		goto g
	}
	ah = *I(p.Add(a, v(u(l0))+1936))
	if ah == 0 {
		goto g
	}
	ai = Fn2580(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 522379, 1947, 315967)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+1968))
	g = 9374796
s:
	w = g + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	if x == 0 {
		goto t
	}
	if x != am {
		g = w
		goto s
	}
t:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = 0
	Fn863(m, l0, an, 134, y, y)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		b = 0
		goto b
	}
a:
	return 0
g:
	ap = Fn2578(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if t < 1 {
		goto u
	}
	ar = *I(p.Add(a, v(u(l0))+52))
	if ar == 8 {
		goto d
	}
u:
	as = *I(p.Add(a, v(u(l0))+1880))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 660, 4)))
	au = *I(p.Add(a, v(u(l0))+4))
	z = Fn221(m, at, d+12, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if z != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 522379, 1958, 315967)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 47, 247, h, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = h
	goto b
v:
	A = *I(p.Add(a, v(u(l0))+12))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 1))))
	if aA&8 != 0 {
		goto h
	}
	C = *I(p.Add(a, u(A)))
	if C < 772 {
		goto h
	}
	if C != 65536 {
		goto i
	}
h:
	aB = *I(p.Add(a, v(u(l0))+604))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if aC&aD != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 522379, 1969, 315967)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 47, 351, j, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = j
	goto b
i:
	aH = *I(p.Add(a, v(u(l0))+1880))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 664, 4)))
	Fn5659(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 664, 4))) = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 668, 4)))
	Fn4796(m, aK, 339)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 668, 4))) = 0
	aM = *I(p.Add(a, v(u(l0))+1968))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 672, 4))) = aM
	F = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 1))))
	if aO&8 != 0 {
		goto c
	}
	G = *I(p.Add(a, u(F)))
	if G < 772 {
		goto c
	}
	if G == 65536 {
		goto c
	}
	aP = Fn359(m, l0, l0+1772, 64, l0+1836)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto c
	}
	goto e
f:
	a5 = Fn2578(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if H < 1 {
		goto w
	}
	a7 = *I(p.Add(a, v(u(l0))+52))
	if a7 == 8 {
		goto d
	}
w:
	e = 0
	a8 = *I(p.Add(a, v(u(l0))+1880))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 668, 4)))
	if l == e {
		c = e
		goto j
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if a9 <= e {
		c = 0
		goto j
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+0)), 0, 4)))
	c = bb
j:
	n = Fn5349(m, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if n == 0 {
		goto x
	}
	bd = Fn3226(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto y
	}
x:
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 522379, 2142, 378512)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	N = 0
	Fn863(m, l0, 80, 239, N, N)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b = e
	goto b
y:
	bi = *I(p.Add(a, v(u(l0))+4))
	O = Fn221(m, n, d+8, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if O != 0 {
		goto z
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 522379, 2149, 378512)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 47, 247, o, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = o
	goto b
z:
	P = *I(p.Add(a, v(u(l0))+12))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 1))))
	if bo&8 != 0 {
		goto k
	}
	Q = *I(p.Add(a, u(P)))
	if Q < 772 {
		goto k
	}
	if Q != 65536 {
		goto l
	}
k:
	bp = *I(p.Add(a, v(u(l0))+604))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 20, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if bq&br != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 522379, 2159, 378512)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 47, 383, q, q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	b = q
	goto b
l:
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(112), 4))), base.Ui32(i(1))))
	if 0 < bv {
		goto A
	}
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 522379, 2165, 378512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, 786691, r, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b = r
	goto b
A:
	bz = *I(p.Add(a, v(u(l0))+1880))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 664, 4)))
	Fn5659(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 664, 4))) = c
	bC = *I(p.Add(a, v(u(l0))+1968))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 672, 4))) = bC
	bD = *I(p.Add(a, v(u(s))+660))
	Fn3229(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(bF)), 660, 4))) = 0
	R = *I(p.Add(a, v(u(l0))+12))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 116, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 40, 1))))
	if bH&8 != 0 {
		goto c
	}
	S = *I(p.Add(a, u(R)))
	if S < 772 {
		goto c
	}
	if S == 65536 {
		goto c
	}
	bI = Fn359(m, l0, l0+1772, 64, l0+1836)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, f, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, r, aJ, K, o, L, N, s, aK, aL, l, aM, O, aN, aO, aP i
	var P, t, Q, aQ, R, S, aR, aS, T, w, U, x, V, W, aT, X i
	var Y, Z, aU, aa, k, c, aV, aW, aX, y, z, ab, aY, ac, aZ, A i
	var C, a0, e, a1, a2, a3, D, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, ad, bm, bn, ae, af, bo, E i
	var bp, ag, bq, br, F, ah, ai, bs, bt, bu, bv, bw, bx, g, by, bz i
	var bA, bB, d, bC, bD, bE, bF, aj, bG, bH, bI, bJ, ak, bK, bL, bM i
	var bN, bO, al, am, bP, bQ, bR, n, an, ao, bS, bT, bU, bV, bW, bX i
	var ap, bY, aq, ar, q i
	var bZ, b0, as, b1, G j
	_ = aB
	at = m.G0
	f = at - 16
	m.G0 = f
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	av = Fn108(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 284, 4)))
	az = Fn109(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if u(ay) < u(az) {
		goto a
	}
	aB = base.B2i32(l1 != 22)
	if l1 != 22 {
		goto g
	}
	aC = *I(p.Add(a, v(u(l0))+180))
	if aC != 0 {
		goto g
	}
	aD = *I(p.Add(a, v(u(l0))+176))
	aE = *I(p.Add(a, v(u(l0))+924))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 292, 4)))
	if aD != aF+12 {
		goto a
	}
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	aH = *I(p.Add(a, v(u(l0))+2328))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 84, 4)))
	r = m.T0[aI].(func(*base.Module, i) i)(m, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+52)) = 1
	K = 0
	o = K
	L = K
h:
	N = *I(p.Add(a, v(u(l0))+176))
	if N != 0 {
		goto p
	}
	q = 0
c:
	m.G0 = f + 16
	return q
a:
	q = -1
	goto c
b:
	return 0
p:
	if l1 != 22 {
		l = o
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+180))
	if s == 0 {
		l = o
		goto d
	}
	if o == 0 {
		goto q
	}
	if u(s) < 13 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+176)) = N + 12
	*I(p.Add(a, v(u(l0))+180)) = s + -12
	l = o
d:
	aM = *I(p.Add(a, v(u(l0))+44))
	O = 0
	aN = Fn1277(m, aM, 13, O, O)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(l0))+924))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 284, 4)))
	t = P - (aN + r)
	if u(P) < u(t) {
		goto r
	}
	Q = t
s:
	if 12 < u(Q) {
		w = t
		goto i
	}
	aQ = *I(p.Add(a, v(u(l0))+44))
	R = 0
	S = Fn1277(m, aQ, 11, R, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if 0 < S {
		goto t
	}
	*I(p.Add(a, v(u(l0))+52)) = 2
	q = S
	goto c
q:
	aK = *I(p.Add(a, v(u(l0))+924))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 300, 4)))
	l = aL
	goto d
i:
	U = *I(p.Add(a, v(u(l0))+176))
	if u(U) < u(w) {
		goto u
	}
	x = w
v:
	V = *I(p.Add(a, v(u(l0))+1880))
	if V == 0 {
		goto j
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 760, 1))))
	if 3 < u((W+-1)&255) {
		goto j
	}
	X = i(256) << (uint(W) % 32)
w:
	if u(x) <= u(X) {
		k = x
		goto x
	}
	Y = *I(p.Add(a, v(u(l0))+1880))
	if Y == 0 {
		goto k
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 760, 1))))
	if 3 < u((Z+-1)&255) {
		goto k
	}
	aa = i(256) << (uint(Z) % 32)
y:
	k = aa
x:
	if l1 != 22 {
		goto z
	}
	if u(k) < 12 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = k + -12
	*I(p.Add(a, v(u(c))+300)) = l
	aV = *I(p.Add(a, v(u(l0))+928))
	if aV != 0 {
		goto A
	}
	aW = *I(p.Add(a, v(u(l0))+180))
	aX = *I(p.Add(a, v(u(l0))+168))
	A = aW
	C = aX
l:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	e = a0 + A
	a1 = i(*B(p.Add(a, v(u(c))+288)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(a1)
	a2 = i(*H(p.Add(a, v(u(c))+294)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(a2)
	a3 = *I(p.Add(a, v(u(c))+292))
	D = 8
	a4 = i(u(a3) >> (uint(D) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(a4)
	a5 = *I(p.Add(a, v(u(c))+292))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(a5)
	a6 = i(*B(p.Add(a, v(u(c))+297)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(a6)
	a7 = i(*B(p.Add(a, v(u(c))+296)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(a7)
	a8 = i(*H(p.Add(a, v(u(c))+302)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(a8)
	a9 = *I(p.Add(a, v(u(c))+300))
	ba = i(u(a9) >> (uint(D) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(ba)
	bb = *I(p.Add(a, v(u(c))+300))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(bb)
	bc = i(*H(p.Add(a, v(u(c))+306)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(bc)
	bd = *I(p.Add(a, v(u(c))+304))
	be = i(u(bd) >> (uint(D) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(be)
	bf = *I(p.Add(a, v(u(c))+304))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(bf)
z:
	bg = *I(p.Add(a, v(u(l0))+168))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = *I(p.Add(a, v(u(l0))+180))
	bj = Fn607(m, l0, l1, bh+bi, k, f+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if l1 != 22 {
		goto e
	}
	bl = *I(p.Add(a, v(u(l0))+928))
	if bl == 0 {
		goto e
	}
	ad = *I(p.Add(a, v(u(l0))+180))
	if ad == 0 {
		goto e
	}
	bm = *I(p.Add(a, v(u(l0))+168))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	ae = bn + ad
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = b0
	af = 8
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f+af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 4))) = bo
e:
	if 0 < bj {
		goto B
	}
	if L&1 != 0 {
		goto a
	}
	E = 0
	if l0 == E {
		F = E
		goto f
	}
	bp = *I(p.Add(a, u(l0)))
	if bp != 0 {
		F = E
		goto f
	}
	ag = *I(p.Add(a, v(u(l0))+48))
	if ag == 0 {
		goto C
	}
	bq = Fn1287(m, ag)
	a = m.M
	ah = bq
D:
	ai = 0
	bs = Fn1277(m, ah, 43, ai, ai)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs < 1 {
		goto a
	}
	as = 0
	if l0 == 0 {
		G = as
		goto m
	}
	bu = *I(p.Add(a, u(l0)))
	if bu != 0 {
		G = as
		goto m
	}
	b1 = *J(p.Add(a, v(u(l0))+1984))
	G = b1
m:
	if G&4096 != 0 {
		goto a
	}
	bv = Fn108(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv == 0 {
		goto a
	}
	o = l
	L = 1
	goto h
r:
	Q = 0
	goto s
t:
	aS = *I(p.Add(a, v(u(l0))+924))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 284, 4)))
	if u(T) <= u(r+12) {
		goto a
	}
	w = T - r
	goto i
u:
	x = U
	goto v
j:
	aT = *I(p.Add(a, v(u(l0))+2020))
	X = aT
	goto w
k:
	aU = *I(p.Add(a, v(u(l0))+2020))
	aa = aU
	goto y
A:
	y = *I(p.Add(a, v(u(l0))+168))
	z = *I(p.Add(a, v(u(l0))+180))
	if z == 0 {
		A = 0
		C = y
		goto l
	}
	ab = 8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ac = aY + z
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ab)), 0, 4))) = aZ
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bZ
	A = z
	C = y
	goto l
B:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if k != bx {
		goto a
	}
	if l1 != 22 {
		n = k
		goto n
	}
	g = *I(p.Add(a, v(u(l0))+924))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 372, 4)))
	if by != 0 {
		n = k
		goto n
	}
	bz = *I(p.Add(a, v(u(l0))+168))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	bB = *I(p.Add(a, v(u(l0))+180))
	d = bA + bB
	if l != 0 {
		goto o
	}
	bC = *I(p.Add(a, v(u(l0))+36))
	if bC == 256 {
		goto o
	}
	bD = i(*B(p.Add(a, v(u(g))+288)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(bD)
	bE = i(*H(p.Add(a, v(u(g))+294)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(bE)
	bF = *I(p.Add(a, v(u(g))+292))
	aj = 8
	bG = i(u(bF) >> (uint(aj) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(bG)
	bH = *I(p.Add(a, v(u(g))+292))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(bH)
	bI = i(*B(p.Add(a, v(u(g))+297)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(bI)
	bJ = i(*B(p.Add(a, v(u(g))+296)))
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(ak)
	*H(p.Add(a, v(u(d))+6)) = h(ak)
	*B(p.Add(a, v(u(d))+5)) = b(bJ)
	bK = i(*H(p.Add(a, v(u(g))+294)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(bK)
	bL = *I(p.Add(a, v(u(g))+292))
	bM = i(u(bL) >> (uint(aj) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 1))) = b(bM)
	bN = *I(p.Add(a, v(u(g))+292))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))) = b(bN)
	bO = *I(p.Add(a, v(u(f))+12))
	al = bO
	am = d
E:
	bP = Fn138(m, l0, am, al)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(f))+12))
	n = bR
n:
	an = *I(p.Add(a, v(u(l0))+176))
	if an != n {
		goto F
	}
	ao = *I(p.Add(a, v(u(l0))+928))
	if ao == 0 {
		goto G
	}
	bS = *I(p.Add(a, v(u(l0))+36))
	bT = *I(p.Add(a, v(u(l0))+168))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	bV = *I(p.Add(a, v(u(l0))+180))
	bW = *I(p.Add(a, v(u(l0))+932))
	m.T0[ao].(func(*base.Module, i, i, i, i, i, i, i))(m, 1, bS, l1, bU, bV+n, au, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
G:
	*J(p.Add(a, v(u(l0))+176)) = 0
	q = 1
	goto c
f:
	ah = F
	goto D
C:
	br = *I(p.Add(a, v(u(l0))+44))
	F = br
	goto f
o:
	al = k + -12
	am = d + 12
	goto E
F:
	*I(p.Add(a, v(u(l0))+176)) = an - n
	ap = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 304, 4))) = 0
	bY = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+180)) = bY + n
	aq = n + -12
	*I(p.Add(a, v(u(f))+12)) = aq
	ar = aq + l
	*I(p.Add(a, v(u(ap))+300)) = ar
	o = ar
	goto h
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a7, c, R, S, h, j, k, q, A, e, a8, T, a9, H, U, r i
	var V, ba, bb, bc, W, X, Y, s, Z, d, aa, bd, ab, ac, ad, be i
	var ae, af, ag, bf, ah, ai, aj, bg, ak, al, am, an, bh, ao, ap, aq i
	var ar, bi, as, at, au, bj, av, aw, J, ax, t, w, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, C, D, l, x, f, g, aL i
	var aM, aN, bk, y, bl, aO, bm, K, aP, bn, L, aQ, bo, E, bp, F i
	var bq, br, bs, bt, bu, bv, N, bw, O, bx, by, bz, P, z, aR, bA i
	var Q, bB, G, aS, bC, aT, aU, bD, aV, aW, aX, aY, bE, aZ, a0, bF i
	var a1, a2, bG, a3, n, o, a4, bH, a5, bI, a6, bJ, bK, bL, bM i
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	S = *I(p.Add(a, u(l4)))
	if l5 == 0 {
		goto n
	}
	h = R
	j = S
	k = 0
	q = l2
o:
	A = l0 + k
	e = l1 + k
	if q < 8 {
		goto p
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = a8 ^ j
	T = 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(A+T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = a9 ^ h
	H = 8
	U = 1
	Fn3606(m, c+H, l3, U)
	a = m.M
	r = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(r)
	V = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 4))) = V
	ba = i(u(r) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))) = b(ba)
	bb = i(u(r) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))) = b(bb)
	bc = i(u(r) >> (uint(H) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+U)), 0, 1))) = b(bc)
	h = V
	j = r
	k = k + H
	q = q + -8
	goto o
a:
	m.G0 = c + 16
	return
n:
	C = R
	D = S
	l = 0
	x = l2
q:
	f = l0 + l
	g = l1 + l
	if x < 8 {
		goto r
	}
	aL = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+aL)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aM
	aN = 1
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aN)), 0, 1))))
	y = 8
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	aO = 2
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aO)), 0, 1))))
	K = 16
	aP = 3
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aP)), 0, 1))))
	L = 24
	aQ = bk<<(uint(y)%32) | bl | bm<<(uint(K)%32) | bn<<(uint(L)%32)
	*I(p.Add(a, v(u(c))+8)) = aQ
	Fn3606(m, c+y, l3, 0)
	a = m.M
	bo = *I(p.Add(a, v(u(c))+12))
	E = bo ^ C
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aL)), 0, 1))) = b(E)
	bp = *I(p.Add(a, v(u(c))+8))
	F = bp ^ D
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(F)
	bq = i(u(E) >> (uint(L) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))) = b(bq)
	br = i(u(E) >> (uint(K) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+6)), 0, 1))) = b(br)
	bs = i(u(E) >> (uint(y) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+5)), 0, 1))) = b(bs)
	bt = i(u(F) >> (uint(L) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aP)), 0, 1))) = b(bt)
	bu = i(u(F) >> (uint(K) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aO)), 0, 1))) = b(bu)
	bv = i(u(F) >> (uint(y) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aN)), 0, 1))) = b(bv)
	C = aM
	D = aQ
	l = l + y
	x = x + -8
	goto q
p:
	if l2 != k {
		goto s
	}
	W = 24
	X = 16
	Y = 8
	aD = i(u(j) >> (uint(Y) % 32))
	aE = i(u(j) >> (uint(X) % 32))
	aF = i(u(h) >> (uint(W) % 32))
	aG = h
	aH = j
	aI = i(u(h) >> (uint(X) % 32))
	aJ = i(u(h) >> (uint(Y) % 32))
	aK = i(u(j) >> (uint(W) % 32))
t:
	*B(p.Add(a, v(u(l4))+7)) = b(aF)
	*B(p.Add(a, v(u(l4))+6)) = b(aI)
	*B(p.Add(a, v(u(l4))+5)) = b(aJ)
	*B(p.Add(a, v(u(l4))+4)) = b(aG)
	*B(p.Add(a, v(u(l4))+3)) = b(aK)
	*B(p.Add(a, v(u(l4))+2)) = b(aE)
	*B(p.Add(a, v(u(l4))+1)) = b(aD)
	*B(p.Add(a, u(l4))) = b(aH)
	goto a
s:
	s = A + q
	Z = A + (l2 - k + -8)
	d = 0
	switch q + -1 {
	case 0:
		as = d
		at = s
		au = d
		goto b
	case 1:
		ao = s
		ap = d
		aq = d
		goto c
	case 2:
		ak = s
		al = d
		am = d
		goto d
	case 3:
		ah = s
		ai = d
		goto e
	case 4:
		ae = s
		af = d
		goto f
	case 5:
		ab = d
		ac = 8
		goto g
	case 6:
		goto u
	default:
		av = d
		aw = d
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aw ^ h
	*I(p.Add(a, v(u(c))+8)) = av ^ j
	J = 8
	ax = 1
	Fn3606(m, c+J, l3, ax)
	a = m.M
	t = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(t)
	w = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = w
	ay = 24
	az = i(u(t) >> (uint(ay) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))) = b(az)
	aA = 16
	aB = i(u(t) >> (uint(aA) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))) = b(aB)
	aC = i(u(t) >> (uint(J) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+ax)), 0, 1))) = b(aC)
	aD = aC
	aE = aB
	aF = i(u(w) >> (uint(ay) % 32))
	aG = w
	aH = t
	aI = i(u(w) >> (uint(aA) % 32))
	aJ = i(u(w) >> (uint(J) % 32))
	aK = az
	goto t
b:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+-1)), 0, 1))))
	av = au | bj
	aw = as
	goto v
c:
	ar = ao + -1
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	as = aq
	at = ar
	au = bi<<8 | ap
	goto b
d:
	an = ak + -1
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ao = an
	ap = bh<<16 | al
	aq = am
	goto c
e:
	aj = ah + -1
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	ak = aj
	al = bg << 24
	am = ai
	goto d
f:
	ag = ae + -1
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	ah = ag
	ai = af | bf
	goto e
g:
	ad = Z + ac + -1
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	ae = ad
	af = be<<8 | ab
	goto f
u:
	aa = 7
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+aa)), 0, 1))))
	ab = bd << 16
	ac = aa
	goto g
r:
	if l2 != l {
		goto w
	}
	n = C
	o = D
h:
	*B(p.Add(a, v(u(l4))+4)) = b(n)
	*B(p.Add(a, u(l4))) = b(o)
	a4 = 24
	bH = i(u(n) >> (uint(a4) % 32))
	*B(p.Add(a, v(u(l4))+7)) = b(bH)
	a5 = 16
	bI = i(u(n) >> (uint(a5) % 32))
	*B(p.Add(a, v(u(l4))+6)) = b(bI)
	a6 = 8
	bJ = i(u(n) >> (uint(a6) % 32))
	*B(p.Add(a, v(u(l4))+5)) = b(bJ)
	bK = i(u(o) >> (uint(a4) % 32))
	*B(p.Add(a, v(u(l4))+3)) = b(bK)
	bL = i(u(o) >> (uint(a5) % 32))
	*B(p.Add(a, v(u(l4))+2)) = b(bL)
	bM = i(u(o) >> (uint(a6) % 32))
	*B(p.Add(a, v(u(l4))+1)) = b(bM)
	goto a
w:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = N
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	O = 8
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	P = bw<<(uint(O)%32) | bx | by<<16 | bz<<24
	*I(p.Add(a, v(u(c))+8)) = P
	Fn3606(m, c+O, l3, 0)
	a = m.M
	z = g + x
	aR = g + (l2 - l + -8)
	bA = *I(p.Add(a, v(u(c))+12))
	Q = bA ^ C
	bB = *I(p.Add(a, v(u(c))+8))
	G = bB ^ D
	switch x + -1 {
	case 0:
		a3 = z
	case 1:
		a1 = z
		goto i
	case 2:
		aZ = z
		goto j
	case 3:
		aX = z
		goto k
	case 4:
		aV = z
		goto l
	case 5:
		aT = O
		goto m
	case 6:
		goto x
	default:
		n = N
		o = P
		goto h
	}
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(a3+-1)), 0, 1))) = b(G)
	n = N
	o = P
	goto h
i:
	a2 = a1 + -1
	bG = i(u(G) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))) = b(bG)
	a3 = a2
	goto y
j:
	a0 = aZ + -1
	bF = i(u(G) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(bF)
	a1 = a0
	goto i
k:
	aY = aX + -1
	bE = i(u(G) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(bE)
	aZ = aY
	goto j
l:
	aW = aV + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(Q)
	aX = aW
	goto k
m:
	aU = aR + aT + -1
	bD = i(u(Q) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(bD)
	aV = aU
	goto l
x:
	aS = 7
	bC = i(u(Q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+aS)), 0, 1))) = b(bC)
	aT = aS
	goto m
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bz, d, bA, bB, b, bC, c, bD, r, bE, h, bF, j, bG, bH, bI i
	var bJ, bK, bL, bM, z, bN, bO, bP, s, at, bQ, bR, bS, A, l, bT i
	var au, bU, bV, bW, bX, bY, bZ, b0, b1, Q, b2, b3, av, b4, b5, R i
	var b6, b7, b8, B, b9, ca, S, cb, cc, aw, cd, ce, cf, cg, ch, ci i
	var cj, ck, o, cl, ax, T, cm, cn, co, C, k, cp, cq, cr, cs, ct i
	var cu, cv, ay, cw, cx, t, cy, w, cz, U, az, cA, cB, cC, cD, aA i
	var cE, cF, aB, cG, cH, cI, cJ, aC, cK, cL, D, cM, aD, V, W, cN i
	var cO, cP, E, x, cQ, aE, cR, cS, cT, cU, aF, cV, cW, F, cX, X i
	var cY, cZ, c0, Y, Z, c1, c2, c3, aa, c4, c5, c6, aG, c7, c8, y i
	var c9, aH, n, ab, ac, da, db, dc, G, H, dd, ad, de, df, dg, J i
	var dh, di, dj, aI, dk, dl, aJ, aK, K, aL, ae, aM, aN, aO, q, aP i
	var e, f, L, N, O, af, ag, ah, ai, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, aj, ak, al, am, an, ao, ap, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, g i
	var bl, bm, bn, bo, bp, bq, br, bs, dm, dn, do, dp, dq, dr, bt, ds i
	var bu, dt, aq, bv, bw, bx, ar, as, du, dv, by, dw, dx, dy, dz, P i
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn1416(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	Fn1421(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = Fn4780(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	c = Fn4780(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if c == 0 {
		aP = b
		goto l
	}
	r = Fn1423(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	h = Fn1423(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	j = Fn1423(m, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if j == 0 {
		e = b
		f = c
		goto b
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	*I(p.Add(a, v(u(r))+16)) = bH | 4
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = bI | 4
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	*I(p.Add(a, v(u(j))+16)) = bJ | 4
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bL = Fn1369(m, h, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		e = b
		f = c
		goto b
	}
	z = 0
	if l4 == z {
		s = z
		goto m
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if bN <= z {
		s = 0
		goto m
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO+0)), 0, 4)))
	s = bP
m:
	at = 0
	if l4 == at {
		A = at
		goto n
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if bQ <= 1 {
		A = 0
		goto n
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+4)), 0, 4)))
	A = bS
n:
	l = z
z:
	if l4 != 0 {
		goto A
	}
	au = -1
B:
	if au <= l {
		goto C
	}
	switch l {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	R = 0
	if l4 == R {
		B = R
		goto d
	}
	if l < 0 {
		B = R
		goto d
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if b6 <= l {
		B = 0
		goto d
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7+l<<2)), 0, 4)))
	B = b8
d:
	b9 = Fn1471(m, h, h, B, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		e = b
		f = c
		goto b
	}
	S = Fn1368(m, h)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if S == 0 {
		e = b
		f = c
		goto b
	}
	if b != 0 {
		goto F
	}
	aw = -1
G:
	cd = Fn4785(m, b, S, aw)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		aO = S
		goto o
	}
p:
	l = l + 1
	goto z
q:
	Fn1363(m, bj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn1363(m, bo)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn1363(m, bq)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn1363(m, bs)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn4796(m, bl, 1346)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn4796(m, bm, 1346)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if bt == 0 {
		goto H
	}
	*I(p.Add(a, v(u(g))+36)) = bt + -1
I:
	Fn1420(m, g)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn1360(m, br)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn1360(m, bn)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	Fn1360(m, bp)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	return bk
s:
	bj = a9
	bk = 0
	g = ba
	bl = bb
	bm = bc
	bn = bd
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
	goto q
t:
	a9 = a1
	ba = d
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = 0
	goto s
e:
	a1 = aj
	a2 = ak
	a3 = al
	a4 = am
	a5 = an
	a6 = 0
	a7 = ao
	a8 = ap
	goto t
u:
	aj = aV
	ak = aW
	al = aX
	am = 0
	an = aY
	ao = aZ
	ap = a0
	goto e
v:
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
	a0 = 0
	goto u
f:
	aQ = 0
	aR = af
	aS = ag
	aT = ah
	aU = ai
	goto v
c:
	af = L
	ag = N
	ah = 0
	ai = O
	goto f
b:
	L = e
	N = f
	O = 0
	goto c
l:
	e = aP
	f = 0
	goto b
k:
	aP = 0
	goto l
a:
	return 0
o:
	q = 0
	a9 = q
	ba = d
	bb = b
	bc = c
	bd = q
	be = q
	bf = q
	bg = q
	bh = q
	bi = aO
	goto s
C:
	cf = Fn1439(m, h, s, 9391864)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		e = b
		f = c
		goto b
	}
	ch = Fn1439(m, j, A, 9391864)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		e = b
		f = c
		goto b
	}
	cj = Fn1471(m, r, h, j, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		e = b
		f = c
		goto b
	}
	o = 2
J:
	if l4 != 0 {
		goto K
	}
	ax = -1
L:
	if ax <= o {
		goto M
	}
	T = 0
	if l4 == T {
		C = T
		goto g
	}
	if o < 0 {
		C = T
		goto g
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if cm <= o {
		C = 0
		goto g
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+o<<2)), 0, 4)))
	C = co
g:
	k = Fn1365(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if k == 0 {
		e = b
		f = c
		goto b
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = cq | 4
	cr = Fn1439(m, k, C, 9391864)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		L = b
		N = c
		O = k
		goto c
	}
	ct = Fn1471(m, r, r, k, d)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		L = b
		N = c
		O = k
		goto c
	}
	if c != 0 {
		goto N
	}
	ay = -1
O:
	cw = Fn4785(m, c, k, ay)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		o = o + 1
		goto J
	}
	L = b
	N = c
	O = k
	goto c
A:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	au = bT
	goto B
E:
	b0 = Fn1471(m, h, s, A, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		e = b
		f = c
		goto b
	}
	Q = Fn1368(m, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if Q == 0 {
		e = b
		f = c
		goto b
	}
	if b != 0 {
		goto P
	}
	av = -1
Q:
	b4 = Fn4785(m, b, Q, av)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto p
	}
	aO = Q
	goto o
D:
	bU = Fn1439(m, j, s, 9391864)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		e = b
		f = c
		goto b
	}
	bW = *I(p.Add(a, v(u(j))+16))
	*I(p.Add(a, v(u(j))+16)) = bW | 4
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bY = Fn1452(m, h, j, bX, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		e = b
		f = c
		goto b
	}
	goto p
P:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	av = b3
	goto Q
F:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aw = cc
	goto G
M:
	t = Fn1366(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if t == 0 {
		e = b
		f = c
		goto b
	}
	w = Fn1366(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if w != 0 {
		goto R
	}
	U = 0
	aV = U
	aW = b
	aX = c
	aY = U
	aZ = U
	a0 = t
	goto u
K:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ax = cl
	goto L
N:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ay = cv
	goto O
R:
	az = 0
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cB = Fn1434(m, az, t, cA, h, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		aM = az
		goto S
	}
	if l5 != 0 {
		goto T
	}
	aA = -1
U:
	cE = Fn4785(m, l5, t, aA)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto V
	}
	aM = 0
S:
	aN = 0
	aj = aN
	ak = b
	al = c
	am = w
	an = aN
	ao = aM
	ap = t
	goto e
V:
	aB = 0
	cG = *I(p.Add(a, v(u(l0))+28))
	cH = Fn1434(m, aB, w, cG, j, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		aL = aB
		goto W
	}
	if l5 != 0 {
		goto X
	}
	aC = -1
Y:
	cK = Fn4785(m, l5, w, aC)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto Z
	}
	aL = 0
W:
	ae = 0
	aj = ae
	ak = b
	al = c
	am = w
	an = ae
	ao = aL
	ap = ae
	goto e
T:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aA = cD
	goto U
Z:
	D = 2
aa:
	if l4 != 0 {
		goto ab
	}
	aD = -1
ac:
	if aD <= D {
		goto ad
	}
	V = D + -2
	W = 0
	if c == W {
		E = W
		goto h
	}
	if V < 0 {
		E = W
		goto h
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if cN <= V {
		E = 0
		goto h
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+V<<2)), 0, 4)))
	E = cP
h:
	x = Fn1365(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if x == 0 {
		e = b
		f = c
		goto b
	}
	aE = 0
	cR = *I(p.Add(a, v(u(l0))+28))
	cS = Fn1434(m, aE, x, cR, E, d)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		af = b
		ag = c
		ah = x
		ai = aE
		goto f
	}
	if l5 != 0 {
		goto ae
	}
	aF = -1
af:
	cV = Fn4785(m, l5, x, aF)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		D = D + 1
		goto aa
	}
	af = b
	ag = c
	ah = x
	ai = 0
	goto f
X:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aC = cJ
	goto Y
ad:
	F = Fn1365(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if F == 0 {
		e = b
		f = c
		goto b
	}
	X = 0
	if l4 == X {
		Y = X
		goto w
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if cY <= 1 {
		Y = 0
		goto w
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+4)), 0, 4)))
	Y = c0
w:
	Z = 0
	if l4 == Z {
		aa = Z
		goto x
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if c1 <= Z {
		aa = 0
		goto x
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+0)), 0, 4)))
	aa = c3
x:
	c4 = Fn1452(m, F, Y, aa, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		aK = X
		goto ag
	}
	if l6 != 0 {
		goto ah
	}
	aG = -1
ai:
	c7 = Fn4785(m, l6, F, aG)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto aj
	}
	aK = 0
ag:
	K = 0
	a1 = K
	a2 = b
	a3 = c
	a4 = K
	a5 = K
	a6 = F
	a7 = aK
	a8 = K
	goto t
ab:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aD = cM
	goto ac
ae:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aF = cU
	goto af
aj:
	y = 2
ak:
	if l4 != 0 {
		goto al
	}
	aH = -1
am:
	if y < aH {
		goto an
	}
	n = 0
	bj = n
	bk = 1
	g = d
	bl = b
	bm = c
	bn = n
	bo = n
	bp = n
	bq = n
	br = n
	bs = n
	goto q
ah:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aG = c6
	goto ai
ao:
	aJ = 0
	aQ = H
	aR = b
	aS = c
	aT = aJ
	aU = aJ
	goto v
an:
	ab = y + -2
	ac = 0
	if b == ac {
		G = ac
		goto i
	}
	if ab < 0 {
		G = ac
		goto i
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if da <= ab {
		G = 0
		goto i
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db+ab<<2)), 0, 4)))
	G = dc
i:
	H = Fn1365(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if H == 0 {
		e = b
		f = c
		goto b
	}
	P = 0
	ad = y + P
	if l4 == P {
		J = P
		goto j
	}
	if ad < 0 {
		J = P
		goto j
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if de <= ad {
		J = 0
		goto j
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df+ad<<2)), 0, 4)))
	J = dg
j:
	dh = Fn1452(m, H, G, J, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto ap
	}
	if l6 != 0 {
		goto aq
	}
	aI = -1
ar:
	dk = Fn4785(m, l6, H, aI)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		y = y + 1
		goto ak
	}
ap:
	goto ao
al:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aH = c9
	goto am
aq:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aI = dj
	goto ar
r:
	goto I
H:
	ds = *I(p.Add(a, v(u(g))+24))
	bu = ds + -1
	*I(p.Add(a, v(u(g))+24)) = bu
	dt = *I(p.Add(a, v(u(g))+20))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(dt+bu<<2)), 0, 4)))
	bv = *I(p.Add(a, v(u(g))+32))
	if u(bv) <= u(aq) {
		goto y
	}
	bw = *I(p.Add(a, v(u(g))+12))
	bx = aq - bv
	*I(p.Add(a, v(u(g))+12)) = bw + bx
	ar = bx
	as = (bw + -1) & 15
as:
	if ar == 0 {
		goto y
	}
	if as != 0 {
		goto at
	}
	du = *I(p.Add(a, v(u(g))+4))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 320, 4)))
	*I(p.Add(a, v(u(g))+4)) = dv
	by = 15
au:
	ar = ar + 1
	as = by
	goto as
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = 0
	*I(p.Add(a, v(u(g))+32)) = aq
	goto r
at:
	by = as + -1
	goto au
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aB, bz, d, bA, bB, aj, bC, aC, bD, aD, j, ak, bE, aE, bF, bG i
	var t, bH, bI, bJ, bK, bL, bM, bN, X, Y, Z, aF, bO, aG, aH, bP i
	var al, bQ, aI, aJ, D, b, bR, aK, bS, am, bT, an, l, aL, bU, E i
	var aM, aN, F, bV, G, aO, aP, J, bW, K, aQ, aR, aS, L, bX, aT i
	var n, e, f, bY, aa, ao, bZ, aU, aV, aW, ap, aq, ab, w, x, ac i
	var aX, b0, aY, N, c, b1, ad, o, aZ, b2, O, a0, a1, P, b3, Q i
	var a2, a3, R, b4, T, a4, a5, U, b5, a6, q, g, h, b6, ae, ar i
	var b7, a7, a8, a9, as, at, af, y, z, ag, ba, b8, bb, au, b9, bc i
	var ca, av, cb, A, aw, bd, cc, r, cd, ce, cf, be, ax, ah, cg, bf i
	var bg, k, bh, bi, ch, ci, cj, ck, cl, bj, cm, cn, co, bk, cp, cq i
	var bl, bm, cr, C, bn, bo, bp, cs, s, ct, cu, cv, cw, cx, cy, cz i
	var cA, V, bq, br, ay, bs, cB, cC, bt, cD, cE, ai, bu, cF, az, cG i
	var cH, cI, bv, bw, aA, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, W i
	var bx, by i
	_, _, _ = bQ, cc, cK
	aB = 0
	bz = m.G0
	d = bz - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = aB
	if l1 == aB {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
u:
	if l2 == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
v:
	if l3 == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
w:
	if l4 == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
x:
	if l5 == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
y:
	if l6 == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
z:
	if l8 == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = 0
A:
	if l7 == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 0
B:
	if l0 != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn2573(m, 531214, 79, 304830)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = 0
	Fn2574(m, 61, 786690, aj, aj)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	W = aj
g:
	m.G0 = d + 48
	return W
C:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 127 < u(aC) {
		aD = 0
		goto D
	}
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC<<1)), 9500240, 2))))
	aD = base.B2i32(3&bD != 0)
D:
	if aD == 0 {
		D = l0
		b = l0
		goto h
	}
	j = l0
E:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if ak != 0 {
		goto F
	}
	D = l0
	b = l0
h:
	bR = Fn9473(m, b, 1499131)
	a = m.M
	aK = b + bR
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if bS != 0 {
		goto G
	}
	am = 0
H:
	if am != 0 {
		an = am
		goto I
	}
	bT = Fn9478(m, b)
	a = m.M
	an = b + bT
I:
	l = an - b
	aL = 0
	if b&3 == aL {
		goto l
	}
	if l == 0 {
		goto l
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if bU != 64 {
		goto J
	}
	w = b
	x = l
e:
	ac = w
	aX = x
K:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if b0 != 64 {
		goto L
	}
	N = ac
M:
	if N != 0 {
		goto N
	}
	c = b
O:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if b1 != 91 {
		goto P
	}
	ad = c + 1
	o = c ^ -1 + an
	aZ = 0
	if ad&3 == aZ {
		goto m
	}
	if o == 0 {
		goto m
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if b2 != 93 {
		goto Q
	}
	y = ad
	z = o
f:
	ag = y
	ba = z
R:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if b8 != 93 {
		goto S
	}
	au = ag
T:
	if au == 0 {
		goto n
	}
	A = au + 1
o:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*I(p.Add(a, v(u(d))+32)) = d + 44
	bd = A + 1
	cc = base.B2i32(aw == 58)
	if aw == 58 {
		goto U
	}
	r = 1089314
V:
	cd = Fn9425(m, r, 53951, d+32)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd < 1 {
		goto p
	}
	cf = *I(p.Add(a, v(u(d))+44))
	if 65535 < u(cf) {
		goto p
	}
	if N != 0 {
		goto W
	}
	be = b
X:
	if aw == 58 {
		goto Y
	}
	ax = A
Z:
	ah = 0
aa:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+ah)), 0, 1))))
	if u((cg+-48)&255) < 10 {
		ah = ah + 1
		goto aa
	}
	by = 0
	bf = ah + by
	if r == ax {
		goto ab
	}
	bg = by
ac:
	k = ax + bg
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	bi = bh + -35
	if 28 < u(bi) {
		goto q
	}
	if i(1)<<(uint(bi)%32)&268439553 == 0 {
		goto q
	}
ad:
	cq = Fn9478(m, k)
	a = m.M
	bl = 63
	bm = Fn9470(m, k, bl)
	a = m.M
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	if cr == bl {
		goto ae
	}
	C = 0
af:
	if C != 0 {
		goto ag
	}
	bn = k
ah:
	bo = 35
	bp = Fn9470(m, bn, bo)
	a = m.M
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if cs == bo {
		goto ai
	}
	s = 0
aj:
	ct = Fn5159(m, l1, l0, D)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto b
	}
	cv = Fn5159(m, l3, c, A)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto b
	}
	cx = Fn5159(m, l4, r, bf+r)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	cz = Fn5159(m, l2, b, be)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	V = k + cq
	bq = 0
	br = base.B2i32(l7 == bq) | base.B2i32(C == bq)
	if br != 0 {
		goto ak
	}
	ay = C + 1
al:
	if s != 0 {
		goto am
	}
	bs = V
an:
	cB = Fn5159(m, l7, ay, bs)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto b
	}
	if s != 0 {
		goto ao
	}
	bt = V
ap:
	cD = Fn5159(m, l8, bt, V)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto b
	}
	if br != 0 {
		goto aq
	}
	ai = C
ar:
	if ay == ai {
		goto as
	}
	bu = ai
at:
	if l5 == 0 {
		goto au
	}
	cF = *I(p.Add(a, v(u(d))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = cF
au:
	if s != 0 {
		goto av
	}
	az = ai
aw:
	cG = i(*B(p.Add(a, u(k))))
	if cG != 47 {
		goto ax
	}
	cH = Fn5159(m, l6, k, az)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		W = 1
		goto g
	}
b:
	Fn5160(m, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn5160(m, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn5160(m, l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn5160(m, l4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn5160(m, l6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn5160(m, l7)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn5160(m, l8)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		W = 0
		goto g
	}
a:
	return 0
ay:
	if t != 58 {
		D = l0
		b = l0
		goto h
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+1)), 0, 1))))
	if bP != 47 {
		D = l0
		b = l0
		goto h
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+2)), 0, 1))))
	bQ = base.B2i32(al&255 == 47)
	if al&255 == 47 {
		goto az
	}
	aI = l0
aA:
	if al&255 == 47 {
		goto aB
	}
	aJ = l0
aC:
	D = aJ
	b = aI
	goto h
F:
	if 127 < u(ak) {
		aE = 0
		goto aD
	}
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak<<1)), 9500240, 2))))
	aE = base.B2i32(3&bE != 0)
aD:
	if aE != 0 {
		goto r
	}
	bF = i(*S(p.Add(a, u(j))))
	if u(bF+-48) < 10 {
		goto r
	}
	bG = 1378233
	t = i(*S(p.Add(a, u(j))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, 1378233, 0, 1))))
	if bH != t&255 {
		goto aE
	}
	X = bG
	Y = 4
i:
	Z = X
	aF = Y
aF:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if bO != t&255 {
		goto aG
	}
	aH = Z
aH:
	if aH == 0 {
		goto ay
	}
r:
	j = j + 1
	goto E
aI:
	aH = 0
	goto aH
aJ:
	bN = i(*B(p.Add(a, base.MemoryEA(m, 1378236, 0, 1))))
	if bN != t&255 {
	}
	X = bM
	Y = 1
	goto i
aE:
	bI = 1378234
	bJ = i(*B(p.Add(a, base.MemoryEA(m, 1378234, 0, 1))))
	if bJ == t&255 {
		X = bI
		Y = 3
		goto i
	}
	bK = 1378235
	bL = i(*B(p.Add(a, base.MemoryEA(m, 1378235, 0, 1))))
	if bL == t&255 {
		X = bK
		Y = 2
		goto i
	}
	bM = 1378236
	goto aJ
aG:
	aG = aF + -1
	if aG != 0 {
		Z = Z + 1
		aF = aG
		goto aF
	}
	goto aI
az:
	aI = j + 3
	goto aA
aB:
	aJ = j
	goto aC
G:
	am = aK
	goto H
n:
	Fn2571(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn2573(m, 531214, 189, 304830)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bk = 0
	Fn2574(m, 61, 101, bk, bk)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
P:
	b9 = Fn9473(m, c, 1499130)
	a = m.M
	bc = c + b9
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	if ca != 0 {
		goto aK
	}
	av = 0
aL:
	if av != 0 {
		A = av
		goto o
	}
	cb = Fn9478(m, c)
	a = m.M
	A = c + cb
	goto o
j:
	N = 0
	goto M
c:
	if n == 0 {
		goto j
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bY == 64 {
		aq = e
		ab = f
		goto s
	}
	if u(f) < 4 {
		aq = e
		ab = f
		goto s
	}
	aa = e
	ao = f
aM:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aU = bZ ^ 1077952576
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		w = aa
		x = ao
		goto e
	}
	aW = aa + 4
	ap = ao + -4
	if 3 < u(ap) {
		aa = aW
		ao = ap
		goto aM
	}
	aq = aW
	ab = ap
s:
	if ab == 0 {
		goto j
	}
	w = aq
	x = ab
	goto e
l:
	n = base.B2i32(l != aL)
	e = b
	f = l
	goto c
J:
	E = l + -1
	aM = 0
	aN = base.B2i32(E != aM)
	F = b + 1
	if F&3 == aM {
		n = aN
		e = F
		f = E
		goto c
	}
	if E == 0 {
		n = aN
		e = F
		f = E
		goto c
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bV == 64 {
		w = F
		x = E
		goto e
	}
	G = l + -2
	aO = 0
	aP = base.B2i32(G != aO)
	J = b + 2
	if J&3 == aO {
		n = aP
		e = J
		f = G
		goto c
	}
	if G == 0 {
		n = aP
		e = J
		f = G
		goto c
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if bW == 64 {
		w = J
		x = G
		goto e
	}
	K = l + -3
	aQ = 0
	aR = base.B2i32(K != aQ)
	aS = 3
	L = b + aS
	if L&aS == aQ {
		n = aR
		e = L
		f = K
		goto c
	}
	if K == 0 {
		n = aR
		e = L
		f = K
		goto c
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bX == 64 {
		w = L
		x = K
		goto e
	}
	aT = l + -4
	n = base.B2i32(aT != 0)
	e = b + 4
	f = aT
	goto c
L:
	aY = aX + -1
	if aY != 0 {
		ac = ac + 1
		aX = aY
		goto K
	}
	goto j
N:
	c = N + 1
	goto O
k:
	au = 0
	goto T
d:
	if q == 0 {
		goto k
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if b6 == 93 {
		at = g
		af = h
		goto t
	}
	if u(h) < 4 {
		at = g
		af = h
		goto t
	}
	ae = g
	ar = h
aN:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a7 = b7 ^ 1566399837
	a8 = -2139062144
	if (16843008-a7|a7)&a8 != a8 {
		y = ae
		z = ar
		goto f
	}
	a9 = ae + 4
	as = ar + -4
	if 3 < u(as) {
		ae = a9
		ar = as
		goto aN
	}
	at = a9
	af = as
t:
	if af == 0 {
		goto k
	}
	y = at
	z = af
	goto f
m:
	q = base.B2i32(o != aZ)
	g = ad
	h = o
	goto d
Q:
	O = o + -1
	a0 = 0
	a1 = base.B2i32(O != a0)
	P = c + 2
	if P&3 == a0 {
		q = a1
		g = P
		h = O
		goto d
	}
	if O == 0 {
		q = a1
		g = P
		h = O
		goto d
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if b3 == 93 {
		y = P
		z = O
		goto f
	}
	Q = o + -2
	a2 = 0
	a3 = base.B2i32(Q != a2)
	bx = 3
	R = c + bx
	if R&bx == a2 {
		q = a3
		g = R
		h = Q
		goto d
	}
	if Q == 0 {
		q = a3
		g = R
		h = Q
		goto d
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if b4 == 93 {
		y = R
		z = Q
		goto f
	}
	T = o + -3
	a4 = 0
	a5 = base.B2i32(T != a4)
	U = c + 4
	if U&3 == a4 {
		q = a5
		g = U
		h = T
		goto d
	}
	if T == 0 {
		q = a5
		g = U
		h = T
		goto d
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if b5 == 93 {
		y = U
		z = T
		goto f
	}
	a6 = o + -4
	q = base.B2i32(a6 != 0)
	g = c + 5
	h = a6
	goto d
S:
	bb = ba + -1
	if bb != 0 {
		ag = ag + 1
		ba = bb
		goto R
	}
	goto k
aK:
	av = bc
	goto aL
q:
	if bh == 0 {
		goto ad
	}
	Fn2571(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn2573(m, 531214, 143, 304830)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bj = 0
	Fn2574(m, 61, 125, bj, bj)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto n
p:
	Fn2571(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn2573(m, 531214, 132, 304830)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = r
	Fn2574(m, 61, 123, 202486, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
U:
	r = bd
	goto V
W:
	be = N
	goto X
Y:
	ax = bd
	goto Z
ab:
	bg = bf
	goto ac
ae:
	C = bm
	goto af
ag:
	bn = C
	goto ah
ai:
	s = bp
	goto aj
ak:
	ay = V
	goto al
am:
	bs = s
	goto an
ao:
	bt = s + 1
	goto ap
aq:
	ai = V
	goto ar
as:
	bu = s
	goto at
av:
	az = bu
	goto aw
ax:
	bv = 1
	if l6 == 0 {
		W = bv
		goto g
	}
	bw = az - k + 2
	aA = Fn3730(m, bw, 531214, 182)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = aA
	if aA == 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+16)) = k
	cK = Fn1308(m, aA, bw, 175015, d+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	W = bv
	goto g
}
func Fn7334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, am, b, d, an, ao, F, ap, x, aq, ar, as, y, at, au, av i
	var aw, z, ax, ay, az, A, aA, k, l, n, G, H, K, aB, e, aC i
	var aD, aE, L, aF, B, aG, aH, aI, N, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, O, aT, aU, aV, P, aW, Q, C, aX, R, S, T, aY i
	var aZ, o, a0, q, a1, a2, a3, a4, a5, a6, a7, a8, V, W, a9, ba i
	var bb, X, bc, bd, f, be, bf, bg, bh, Y, bi, Z, aa, ab, r, g i
	var D, s, ac, E, ad, ae, af, t, bj, bk, bl, ag, bm, bn, bo, ah i
	var bp, bq, br, bs, bt, bu, bv, ai, bw, aj, bx, h, by, bz, c, ak i
	var bA, bB, bC i
	var al, bD, bE j
	_, _ = a9, by
	w = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = w
	*I(p.Add(a, u(b))) = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if u(l1) <= u(d) {
		goto g
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 528414, 358, 376290)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 57, 181, F, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = w
b:
	ak = *I(p.Add(a, v(u(b))+4))
	if ak == 0 {
		goto h
	}
	bA = *I(p.Add(a, v(u(l0))+4))
	Fn5707(m, bA, ak, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
h:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	m.G0 = b + 16
	return base.B2i32(bC == 1)
g:
	if l3 != 0 {
		goto i
	}
	x = 29
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if u(x) <= u(aq) {
		goto k
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 528414, 370, 376290)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 195, y, y)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = y
		goto b
	}
a:
	return 0
k:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	switch au {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 528414, 378, 376290)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 185, A, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = A
	goto b
i:
	x = l4
	goto j
l:
	k = *I(p.Add(a, v(u(l0))+76))
	l = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+136)) = 2
	n = *I(p.Add(a, v(u(l0))+80))
	if n == 0 {
		Z = l
		aa = d
		ab = k
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+24))
	H = *I(p.Add(a, v(u(l0))+44))
	if H == 0 {
		goto n
	}
	K = 0
	aB = *I(p.Add(a, v(u(l0))+84))
	e = m.T0[H].(func(*base.Module, i, i, i, i, i) i)(m, G, K, d, n, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 528414, 390, 376290)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 57, 190, L, L)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = K
	goto b
m:
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 528414, 376, 376290)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 192, z, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = z
	goto b
d:
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4)))))
	E = 1
	ad = ac + E
	if u(E) < u(ad) {
		goto p
	}
	ae = E
q:
	if ac != 0 {
		goto r
	}
	af = 0
s:
	*I(p.Add(a, v(u(l0))+124)) = af
	t = Fn7335(m, l0, b, D, r, s, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if u(t) < u(r) {
		goto t
	}
	if u(t) <= u(s) {
		goto u
	}
t:
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 528414, 441, 376290)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = 0
	Fn2574(m, 57, 189, ag, ag)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = g
	goto b
e:
	r = Z
	g = 0
	D = aa
	s = ab
	goto d
n:
	if G == 0 {
		goto v
	}
	aU = *I(p.Add(a, v(u(l0))+84))
	Z = n + l
	aa = i(u(d)>>1) + d
	ab = aU + k
	goto e
o:
	B = Fn3730(m, e, 528414, 393)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = B
	if B != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 528414, 395, 376290)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 57, 190, N, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = e
	goto b
w:
	aK = *I(p.Add(a, v(u(l0))+24))
	aL = *I(p.Add(a, v(u(l0))+64))
	aM = *I(p.Add(a, v(u(l0))+80))
	aN = *I(p.Add(a, v(u(l0))+84))
	aO = *I(p.Add(a, v(u(l0))+44))
	aP = m.T0[aO].(func(*base.Module, i, i, i, i, i) i)(m, aK, B, aL, aM, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if e == aP {
		r = l
		g = e
		D = d
		s = k
		goto d
	}
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 528414, 399, 376290)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 57, 190, O, O)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = e
	goto b
v:
	aV = *I(p.Add(a, v(u(l0))+84))
	P = *I(p.Add(a, v(u(l0))+4))
	if P != 0 {
		goto x
	}
	Q = 0
y:
	C = Fn3499(m, Q, 6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if C == 0 {
		f = 0
		goto f
	}
	R = *I(p.Add(a, v(u(l0))+24))
	if R == 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+44))
	if S == 0 {
		goto c
	}
	T = 0
	aY = *I(p.Add(a, v(u(l0))+80))
	aZ = *I(p.Add(a, v(u(l0))+84))
	o = m.T0[S].(func(*base.Module, i, i, i, i, i) i)(m, R, T, T, aY, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = Fn3730(m, o, 528414, 319)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	a2 = *I(p.Add(a, v(u(l0))+24))
	a3 = *I(p.Add(a, v(u(l0))+80))
	a4 = *I(p.Add(a, v(u(l0))+84))
	a5 = *I(p.Add(a, v(u(l0))+44))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i, i) i)(m, a2, q, 0, a3, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != o {
		goto z
	}
	*I(p.Add(a, v(u(b))+4)) = q
	f = o
f:
	be = *I(p.Add(a, v(u(l0))+80))
	if u(f) < u(be) {
		goto A
	}
	bf = *I(p.Add(a, v(u(l0))+84))
	if u(f) <= u(bf) {
		r = l
		g = f
		D = d
		s = k
		goto d
	}
A:
	Fn2571(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2573(m, 528414, 422, 376290)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = 0
	Fn2574(m, 57, 190, Y, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = f
	goto b
x:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = aW
	goto y
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*I(p.Add(a, v(u(b))+8)) = l0
	V = 4
	W = 1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, C+V, i(0), 4))), base.Ui32(W)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8|V)), 0, 4))) = ba + W
	bb = *I(p.Add(a, v(u(l0))+4))
	X = 8
	bc = Fn5706(m, bb, b+4, n, aV, b+X, X)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	f = bc
	goto f
z:
	Fn3734(m, q, 528414, 326)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
p:
	ae = ad
	goto q
r:
	af = ae
	goto s
u:
	bn = *I(p.Add(a, u(b)))
	bo = *I(p.Add(a, v(u(b))+4))
	if l3 != 0 {
		goto B
	}
	ah = 9670480
C:
	bp = *I(p.Add(a, v(u(l0))+8))
	bq = m.T0[bp].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, bn, t, bo, g, ah, x)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, u(b)))
	Fn7336(m, l0, bs, t)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bq != 0 {
		goto D
	}
	Fn2571(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2573(m, 528414, 448, 376290)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ai = 0
	Fn2574(m, 57, 188, ai, ai)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = g
	goto b
B:
	ah = l3
	goto C
D:
	aj = 1
	*I(p.Add(a, v(u(l0))+96)) = aj
	*I(p.Add(a, v(u(l0))+136)) = aj
	bx = m.G0
	h = bx - 16
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	al = 1000000000
	by = Fn9115(m, 0, al, h+8)
	a = m.M
	bD = *J(p.Add(a, v(u(h))+8))
	bE = base.I64_div_u_s(bD, al)
	m.G0 = h + 16
	*J(p.Add(a, v(u(l0))+104)) = bE
	bz = *I(p.Add(a, v(u(l0))+124))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(bz))
	c = g
	goto b
}
func Fn7651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, E, c, F, G, H, h, q, K, L, N, O, P, Q, k, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, r, ae, af, s i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, l i
	var av, aw, t, w, g, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, n, aK, x, y, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, o, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, z, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, A, bn i
	var bo, bp, bq, br, f, C, bs, bt, D, bu, d i
	var bv j
	e = 0
	E = m.G0
	c = E - 64
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = Fn1358(m, G)
	a = m.M
	h = base.I32_div_s(H+7, i(8))
	q = Fn7739(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
i:
	d = 1
b:
	m.G0 = c + 64
	return d
a:
	return 0
h:
	if u(h) <= u(l3) {
		goto j
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 528226, 693, 23833)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = l3
	Fn2574(m, 57, 179, 44880, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = e
	goto b
j:
	if q == 0 {
		goto k
	}
	if l5 == q {
		goto l
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 528226, 700, 23833)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 166, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = k
	goto b
c:
	C = 0
	if C < f {
		goto m
	}
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 528226, 818, 23833)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 57, 524292, D, D)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = C
	goto b
k:
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	bq = Fn4592(m, l5, l4, l1, bo, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = bq
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	T = Fn2816(m, S, 1063844)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if V == 1 {
		goto o
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 528226, 709, 23833)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2574(m, 57, 168, 1063809, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = e
	goto b
p:
	Fn2571(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2573(m, 528226, 805, 23833)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 168, 461383, A)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = A
	goto b
q:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if x == -1 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+148))
	if y != -1 {
		o = y
		goto f
	}
	aL = *I(p.Add(a, v(u(l0))+20))
	aM = Fn2821(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if x <= aM {
		goto r
	}
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 528226, 762, 23833)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(l0))+152))
	aR = *I(p.Add(a, v(u(l0))+20))
	aS = Fn2821(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aS
	*I(p.Add(a, v(u(c))+32)) = aQ
	Fn2574(m, 57, 172, 494431, c+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = e
	goto b
s:
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 528226, 748, 23833)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 524292, n, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = n
	goto b
g:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	f = aH
	goto c
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	switch af + -1 {
	case 0:
		goto t
	default:
		goto p
	case 4:
		goto u
	case 5:
		goto q
	}
o:
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = Fn4714(m, 0, l4, l5, l1, c+60, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < aa {
		goto g
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 528226, 717, 23833)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 524292, r, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = e
	goto b
t:
	aD = *I(p.Add(a, v(u(l0))+28))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = Fn4719(m, aD, l4, l5, l1, c+60, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 1 {
		goto s
	}
	goto g
u:
	s = l5 + 1
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	ai = Fn1358(m, ah)
	a = m.M
	aj = base.I32_div_s(ai+7, i(8))
	if u(l5) < u(aj) {
		goto v
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 528226, 727, 23833)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	ao = Fn1358(m, an)
	a = m.M
	ap = base.I32_div_s(ao+7, i(8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = s
	*I(p.Add(a, v(u(c))+16)) = ap
	Fn2574(m, 57, 171, 495706, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = e
	goto b
v:
	ar = Fn7659(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 528226, 733, 23833)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 524345, l, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = l
	goto b
w:
	if l5 == 0 {
		goto x
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	base.MemoryCopy(m, aw, l4, l5)
x:
	t = *I(p.Add(a, v(u(l0))+28))
	switch t + -672 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	if t == 64 {
		w = 51
		goto B
	}
	w = -1
B:
	g = w
e:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+l5)), 0, 1))) = b(g)
	ay = *I(p.Add(a, v(u(l0))+164))
	az = *I(p.Add(a, v(u(l0))+8))
	aA = Fn4592(m, s, ay, l1, az, 5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn7668(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = aA
	goto c
A:
	g = 53
	goto e
z:
	g = 54
	goto e
y:
	g = 52
	goto e
d:
	a0 = Fn7659(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		d = e
		goto b
	}
	a2 = *I(p.Add(a, v(u(l0))+148))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = a2
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	a5 = *I(p.Add(a, v(u(l0))+20))
	a6 = *I(p.Add(a, v(u(l0))+88))
	a7 = Fn4701(m, a3, a4, l4, a5, a6, c+60)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn2573(m, 528226, 792, 23833)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 524292, z, z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = e
	goto b
f:
	if o < 0 {
		goto d
	}
	aW = *I(p.Add(a, v(u(l0))+152))
	if aW <= o {
		goto d
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 528226, 774, 23833)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bv = *J(p.Add(a, v(u(l0))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = base.I64_rotl(bv, j(32))
	Fn2574(m, 57, 172, 494758, c+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = e
	goto b
r:
	aV = *I(p.Add(a, v(u(l0))+148))
	o = aV
	goto f
C:
	bc = *I(p.Add(a, v(u(l0))+8))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 20, 4)))
	be = Fn1358(m, bd)
	a = m.M
	bf = base.I32_div_s(be+7, i(8))
	bg = *I(p.Add(a, v(u(l0))+164))
	bh = *I(p.Add(a, v(u(l0))+8))
	bi = Fn4592(m, bf, bg, l1, bh, 3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn7668(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bi
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	goto i
}
func Fn9274(m *base.Module, l0 int32, l1 int32) int32 {
	var w u
	a := m.M
	var bq, cW, c, cX, cY, cZ, c0, c1, c2, c3, c4, br, E, bs, F, bt i
	var bu, G, bv, x, aD, bw, aE, bx, by, bz, aF, aG, bA, aH, bB, ag i
	var bC, l, H, ah, c5, c6, bD, d, aI, c7, bE, K, bF, L, bG, bH i
	var N, bI, y, aJ, bJ, aK, bK, bL, bM, aL, aM, bN, aN, bO, ai, bP i
	var n, O, aj, c8, c9, bQ, e, aO, da, bR, P, bS, Q, bT, bU, R i
	var bV, z, aP, bW, aQ, bX, bY, bZ, aR, aS, b0, aT, b1, ak, b2, o i
	var S, al, db, dc, b3, f, aU, dd, b4, T, b5, V, b6, b7, W, b8 i
	var A, aV, b9, aW, ca, cb, cc, aX, aY, cd, aZ, ce, am, cf, q, X i
	var an, de, df, cg, g, a0, dg, ch, Y, ci, Z, cj, ck, aa, cl, C i
	var a1, cm, a2, cn, co, cp, a3, a4, cq, a5, cr, ao, cs, r, ab, ap i
	var dh, di, ct, h, a6, dj, cu, ac, cv, ad, cw, cx, ae, cy, D, a7 i
	var cz, a8, cA, cB, cC, a9, ba, cD, bb, cE, aq, cF, s, bc, ar, dk i
	var bd, dl, dm, t, as, at, au, av, aw, be, ax, dn, cG, bf, bg, cH i
	var do, cI, bh, bi, cJ, dp, cK, bj, bk, cL, dq, cM, bl, bm, cN, dr i
	var cO, ay, bn, ds, cP, dt, az, du, dv, cQ, cR, bo, dw, cS, dx, aA i
	var dy, dz, dA, bp, cT, dB, aB, dC, dD, cU, cV, dE, aC, dF, dG, af i
	var dH, dI, dJ j
	_, _, _, _, _, _, _ = cX, c4, dm, dv, dz, dD, dG
	bq = 0
	cW = m.G0
	c = cW - 32
	m.G0 = c
	if 6 < u(l0) {
		af = bq
		goto o
	}
	Fn9501(m, 17643632)
	a = m.M
	if l0 != 6 {
		goto G
	}
	if l1 != 0 {
		goto H
	}
	cX = 0
	cY = *I(p.Add(a, base.MemoryEA(m, 0, 17643484, 4)))
	cZ = *I(p.Add(a, k[0]))
	c0 = *I(p.Add(a, k[1]))
	c1 = *I(p.Add(a, k[2]))
	c2 = *I(p.Add(a, k[3]))
	c3 = *I(p.Add(a, k[4]))
	t = c3
	as = cY
	at = c2
	au = cZ
	av = c0
	aw = c1
I:
	if t != 0 {
		goto J
	}
	be = 1005282
K:
	ax = Fn9478(m, be)
	a = m.M
	if ax == 0 {
		goto L
	}
	base.MemoryCopy(m, i(17643696), be, ax)
L:
	dn = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 17643696, 1))) = b(dn)
	cG = ax + 17643697
	if at != 0 {
		goto M
	}
	bf = 1005282
N:
	bg = Fn9478(m, bf)
	a = m.M
	if bg == 0 {
		goto O
	}
	base.MemoryCopy(m, cG, bf, bg)
O:
	cH = cG + bg
	do = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 1))) = b(do)
	cI = cH + 1
	if aw != 0 {
		goto P
	}
	bh = 1005282
Q:
	bi = Fn9478(m, bh)
	a = m.M
	if bi == 0 {
		goto R
	}
	base.MemoryCopy(m, cI, bh, bi)
R:
	cJ = cI + bi
	dp = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 1))) = b(dp)
	cK = cJ + 1
	if av != 0 {
		goto S
	}
	bj = 1005282
T:
	bk = Fn9478(m, bj)
	a = m.M
	if bk == 0 {
		goto U
	}
	base.MemoryCopy(m, cK, bj, bk)
U:
	cL = cK + bk
	dq = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))) = b(dq)
	cM = cL + 1
	if au != 0 {
		goto V
	}
	bl = 1005282
W:
	bm = Fn9478(m, bl)
	a = m.M
	if bm == 0 {
		goto X
	}
	base.MemoryCopy(m, cM, bl, bm)
X:
	cN = cM + bm
	dr = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))) = b(dr)
	cO = cN + 1
	if as != 0 {
		goto Y
	}
	ay = 1005282
Z:
	bn = Fn9478(m, ay)
	a = m.M
	if bn == 0 {
		goto aa
	}
	base.MemoryCopy(m, cO, ay, bn)
aa:
	ds = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cO+bn)), 0, 1))) = b(ds)
	cP = 17643632
	dt = *I(p.Add(a, base.MemoryEA(m, 17643632, 0, 4)))
	if -1 < dt {
		goto p
	}
ab:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	az = *I(p.Add(a, k[5]))
	du = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, cP, i(0), 4))), base.Ui32(az), base.Ui32(az+2147483647)))
	if az != du {
		goto ab
	}
	if az == -2147483647 {
		goto p
	}
	dv = Fn9368(m, cP, 1)
	a = m.M
p:
	if at == t {
		goto ac
	}
	cQ = 1
ad:
	if cQ+base.B2i32(aw == t)+base.B2i32(av == t)+base.B2i32(au == t)+base.B2i32(as == t) == 6 {
		goto ae
	}
	cR = 17643696
af:
	af = cR
o:
	m.G0 = c + 32
	return af
h:
	cV = 17643632
	dE = *I(p.Add(a, base.MemoryEA(m, 17643632, 0, 4)))
	if -1 < dE {
		goto q
	}
ag:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	aC = *I(p.Add(a, k[5]))
	dF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, cV, i(0), 4))), base.Ui32(aC), base.Ui32(aC+2147483647)))
	if aC != dF {
		goto ag
	}
	if aC == -2147483647 {
		goto q
	}
	dG = Fn9368(m, cV, 1)
	a = m.M
q:
	af = 0
	goto o
G:
	if l1 == 0 {
		goto ah
	}
	bo = Fn9271(m, l0, l1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto g
	}
	if bo != -1 {
		goto ai
	}
	cS = 17643632
	dx = *I(p.Add(a, base.MemoryEA(m, 17643632, 0, 4)))
	if -1 < dx {
		goto r
	}
aj:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	aA = *I(p.Add(a, k[5]))
	dy = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, cS, i(0), 4))), base.Ui32(aA), base.Ui32(aA+2147483647)))
	if aA != dy {
		goto aj
	}
	if aA == -2147483647 {
		goto r
	}
	dz = Fn9368(m, cS, 1)
	a = m.M
r:
	af = bq
	goto o
H:
	c4 = 0
	dH = *J(p.Add(a, base.MemoryEA(m, 0, 9715712, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = dH
	dI = *J(p.Add(a, k[6]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = dI
	dJ = *J(p.Add(a, k[7]))
	*J(p.Add(a, u(c))) = dJ
	if l1&3 == 0 {
		x = l1
		goto i
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if br != 0 {
		goto ak
	}
	H = l1
s:
	ah = H - l1
	if 23 < ah {
		d = l1
		goto al
	}
	if ah == 0 {
		goto am
	}
	base.MemoryCopy(m, c, l1, ah)
am:
	c5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 1))) = b(c5)
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if c6 != 0 {
		goto an
	}
	bD = l1
ao:
	d = bD
al:
	aI = Fn9271(m, 0, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto g
	}
	if aI == -1 {
		goto h
	}
	if d&3 == 0 {
		y = d
		goto j
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bE != 0 {
		goto ap
	}
	O = d
t:
	aj = O - d
	if 23 < aj {
		e = d
		goto aq
	}
	if aj == 0 {
		goto ar
	}
	base.MemoryCopy(m, c, d, aj)
ar:
	c8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 1))) = b(c8)
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if c9 != 0 {
		goto as
	}
	bQ = d
at:
	e = bQ
aq:
	aO = Fn9271(m, 1, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto g
	}
	if aO == -1 {
		goto h
	}
	if e&3 == 0 {
		z = e
		goto k
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bR != 0 {
		goto au
	}
	S = e
u:
	al = S - e
	if 23 < al {
		f = e
		goto av
	}
	if al == 0 {
		goto aw
	}
	base.MemoryCopy(m, c, e, al)
aw:
	db = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 1))) = b(db)
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if dc != 0 {
		goto ax
	}
	b3 = e
ay:
	f = b3
av:
	aU = Fn9271(m, 2, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto g
	}
	if aU == -1 {
		goto h
	}
	if f&3 == 0 {
		A = f
		goto l
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if b4 != 0 {
		goto az
	}
	X = f
v:
	an = X - f
	if 23 < an {
		g = f
		goto aA
	}
	if an == 0 {
		goto aB
	}
	base.MemoryCopy(m, c, f, an)
aB:
	de = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+an)), 0, 1))) = b(de)
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if df != 0 {
		goto aC
	}
	cg = f
aD:
	g = cg
aA:
	a0 = Fn9271(m, 3, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto g
	}
	if a0 == -1 {
		goto h
	}
	if g&3 == 0 {
		C = g
		goto m
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ch != 0 {
		goto aE
	}
	ab = g
w:
	ap = ab - g
	if 23 < ap {
		h = g
		goto aF
	}
	if ap == 0 {
		goto aG
	}
	base.MemoryCopy(m, c, g, ap)
aG:
	dh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 1))) = b(dh)
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if di != 0 {
		goto aH
	}
	ct = g
aI:
	h = ct
aF:
	a6 = Fn9271(m, 4, c)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto g
	}
	if a6 == -1 {
		goto h
	}
	if h&3 == 0 {
		D = h
		goto n
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if cu != 0 {
		goto aJ
	}
	bc = h
x:
	ar = bc - h
	if 23 < ar {
		goto aK
	}
	if ar == 0 {
		goto aL
	}
	base.MemoryCopy(m, c, h, ar)
aL:
	dk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 1))) = b(dk)
aK:
	bd = Fn9271(m, 5, c)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto g
	}
	if bd == -1 {
		goto h
	}
	dm = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17643484, 4))) = bd
	*I(p.Add(a, k[0])) = a6
	*I(p.Add(a, k[1])) = a0
	*I(p.Add(a, k[2])) = aU
	*I(p.Add(a, k[3])) = aO
	*I(p.Add(a, k[4])) = aI
	t = aI
	as = bd
	at = aO
	au = a6
	av = a0
	aw = aU
	goto I
a:
	H = l
	goto s
i:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bw = -2139062144
	if (16843008-aD|aD)&bw != bw {
		aH = x
		goto y
	}
	aE = x
	bx = aD
aM:
	by = bx ^ 993737531
	bz = -2139062144
	if (16843008-by|by)&bz != bz {
		aH = aE
		goto y
	}
	aF = aE + 4
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bA = -2139062144
	if (16843008-aG|aG)&bA == bA {
		aE = aF
		bx = aG
		goto aM
	}
	aH = aF
y:
	bB = aH + -1
aN:
	ag = bB + 1
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if bC == 0 {
		l = ag
		goto a
	}
	if bC != 59 {
		bB = ag
		goto aN
	}
	l = ag
	goto a
aO:
	E = l1 + 1
	if E&3 != 0 {
		goto aP
	}
	x = E
	goto i
ak:
	if br != 59 {
		goto aO
	}
	H = l1
	goto s
aP:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bs == 0 {
		l = E
		goto a
	}
	if bs == 59 {
		l = E
		goto a
	}
	F = l1 + 2
	if F&3 == 0 {
		x = F
		goto i
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bt == 0 {
		l = F
		goto a
	}
	if bt == 59 {
		l = F
		goto a
	}
	bu = 3
	G = l1 + bu
	if G&bu == 0 {
		x = G
		goto i
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if bv == 0 {
		l = G
		goto a
	}
	if bv == 59 {
		l = G
		goto a
	}
	x = l1 + 4
	goto i
an:
	bD = H + 1
	goto ao
g:
	return 0
b:
	O = n
	goto t
j:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bJ = -2139062144
	if (16843008-aJ|aJ)&bJ != bJ {
		aN = y
		goto z
	}
	aK = y
	bK = aJ
aQ:
	bL = bK ^ 993737531
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		aN = aK
		goto z
	}
	aL = aK + 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	bN = -2139062144
	if (16843008-aM|aM)&bN == bN {
		aK = aL
		bK = aM
		goto aQ
	}
	aN = aL
z:
	bO = aN + -1
aR:
	ai = bO + 1
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bP == 0 {
		n = ai
		goto b
	}
	if bP != 59 {
		bO = ai
		goto aR
	}
	n = ai
	goto b
aS:
	K = d + 1
	if K&3 != 0 {
		goto aT
	}
	y = K
	goto j
ap:
	if bE != 59 {
		goto aS
	}
	O = d
	goto t
aT:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bF == 0 {
		n = K
		goto b
	}
	if bF == 59 {
		n = K
		goto b
	}
	L = d + 2
	if L&3 == 0 {
		y = L
		goto j
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bG == 0 {
		n = L
		goto b
	}
	if bG == 59 {
		n = L
		goto b
	}
	bH = 3
	N = d + bH
	if N&bH == 0 {
		y = N
		goto j
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bI == 0 {
		n = N
		goto b
	}
	if bI == 59 {
		n = N
		goto b
	}
	y = d + 4
	goto j
as:
	bQ = O + 1
	goto at
c:
	S = o
	goto u
k:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bW = -2139062144
	if (16843008-aP|aP)&bW != bW {
		aT = z
		goto A
	}
	aQ = z
	bX = aP
aU:
	bY = bX ^ 993737531
	bZ = -2139062144
	if (16843008-bY|bY)&bZ != bZ {
		aT = aQ
		goto A
	}
	aR = aQ + 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	b0 = -2139062144
	if (16843008-aS|aS)&b0 == b0 {
		aQ = aR
		bX = aS
		goto aU
	}
	aT = aR
A:
	b1 = aT + -1
aV:
	ak = b1 + 1
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if b2 == 0 {
		o = ak
		goto c
	}
	if b2 != 59 {
		b1 = ak
		goto aV
	}
	o = ak
	goto c
aW:
	P = e + 1
	if P&3 != 0 {
		goto aX
	}
	z = P
	goto k
au:
	if bR != 59 {
		goto aW
	}
	S = e
	goto u
aX:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if bS == 0 {
		o = P
		goto c
	}
	if bS == 59 {
		o = P
		goto c
	}
	Q = e + 2
	if Q&3 == 0 {
		z = Q
		goto k
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if bT == 0 {
		o = Q
		goto c
	}
	if bT == 59 {
		o = Q
		goto c
	}
	bU = 3
	R = e + bU
	if R&bU == 0 {
		z = R
		goto k
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bV == 0 {
		o = R
		goto c
	}
	if bV == 59 {
		o = R
		goto c
	}
	z = e + 4
	goto k
ax:
	b3 = S + 1
	goto ay
d:
	X = q
	goto v
l:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	b9 = -2139062144
	if (16843008-aV|aV)&b9 != b9 {
		aZ = A
		goto B
	}
	aW = A
	ca = aV
aY:
	cb = ca ^ 993737531
	cc = -2139062144
	if (16843008-cb|cb)&cc != cc {
		aZ = aW
		goto B
	}
	aX = aW + 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cd = -2139062144
	if (16843008-aY|aY)&cd == cd {
		aW = aX
		ca = aY
		goto aY
	}
	aZ = aX
B:
	ce = aZ + -1
aZ:
	am = ce + 1
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if cf == 0 {
		q = am
		goto d
	}
	if cf != 59 {
		ce = am
		goto aZ
	}
	q = am
	goto d
a0:
	T = f + 1
	if T&3 != 0 {
		goto a1
	}
	A = T
	goto l
az:
	if b4 != 59 {
		goto a0
	}
	X = f
	goto v
a1:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if b5 == 0 {
		q = T
		goto d
	}
	if b5 == 59 {
		q = T
		goto d
	}
	V = f + 2
	if V&3 == 0 {
		A = V
		goto l
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if b6 == 0 {
		q = V
		goto d
	}
	if b6 == 59 {
		q = V
		goto d
	}
	b7 = 3
	W = f + b7
	if W&b7 == 0 {
		A = W
		goto l
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if b8 == 0 {
		q = W
		goto d
	}
	if b8 == 59 {
		q = W
		goto d
	}
	A = f + 4
	goto l
aC:
	cg = X + 1
	goto aD
e:
	ab = r
	goto w
m:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cm = -2139062144
	if (16843008-a1|a1)&cm != cm {
		a5 = C
		goto C
	}
	a2 = C
	cn = a1
a2:
	co = cn ^ 993737531
	cp = -2139062144
	if (16843008-co|co)&cp != cp {
		a5 = a2
		goto C
	}
	a3 = a2 + 4
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cq = -2139062144
	if (16843008-a4|a4)&cq == cq {
		a2 = a3
		cn = a4
		goto a2
	}
	a5 = a3
C:
	cr = a5 + -1
a3:
	ao = cr + 1
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if cs == 0 {
		r = ao
		goto e
	}
	if cs != 59 {
		cr = ao
		goto a3
	}
	r = ao
	goto e
a4:
	Y = g + 1
	if Y&3 != 0 {
		goto a5
	}
	C = Y
	goto m
aE:
	if ch != 59 {
		goto a4
	}
	ab = g
	goto w
a5:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if ci == 0 {
		r = Y
		goto e
	}
	if ci == 59 {
		r = Y
		goto e
	}
	Z = g + 2
	if Z&3 == 0 {
		C = Z
		goto m
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if cj == 0 {
		r = Z
		goto e
	}
	if cj == 59 {
		r = Z
		goto e
	}
	ck = 3
	aa = g + ck
	if aa&ck == 0 {
		C = aa
		goto m
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if cl == 0 {
		r = aa
		goto e
	}
	if cl == 59 {
		r = aa
		goto e
	}
	C = g + 4
	goto m
aH:
	ct = ab + 1
	goto aI
f:
	bc = s
	goto x
n:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	cz = -2139062144
	if (16843008-a7|a7)&cz != cz {
		bb = D
		goto D
	}
	a8 = D
	cA = a7
a6:
	cB = cA ^ 993737531
	cC = -2139062144
	if (16843008-cB|cB)&cC != cC {
		bb = a8
		goto D
	}
	a9 = a8 + 4
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	cD = -2139062144
	if (16843008-ba|ba)&cD == cD {
		a8 = a9
		cA = ba
		goto a6
	}
	bb = a9
D:
	cE = bb + -1
a7:
	aq = cE + 1
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if cF == 0 {
		s = aq
		goto f
	}
	if cF != 59 {
		cE = aq
		goto a7
	}
	s = aq
	goto f
a8:
	ac = h + 1
	if ac&3 != 0 {
		goto a9
	}
	D = ac
	goto n
aJ:
	if cu != 59 {
		goto a8
	}
	bc = h
	goto x
a9:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if cv == 0 {
		s = ac
		goto f
	}
	if cv == 59 {
		s = ac
		goto f
	}
	ad = h + 2
	if ad&3 == 0 {
		D = ad
		goto n
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if cw == 0 {
		s = ad
		goto f
	}
	if cw == 59 {
		s = ad
		goto f
	}
	cx = 3
	ae = h + cx
	if ae&cx == 0 {
		D = ae
		goto n
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if cy == 0 {
		s = ae
		goto f
	}
	if cy == 59 {
		s = ae
		goto f
	}
	D = h + 4
	goto n
J:
	be = t + 8
	goto K
M:
	bf = at + 8
	goto N
P:
	bh = aw + 8
	goto Q
S:
	bj = av + 8
	goto T
V:
	bl = au + 8
	goto W
Y:
	ay = as + 8
	goto Z
ac:
	cQ = 2
	goto ad
ae:
	cR = ay
	goto af
E:
	cT = 17643632
	dB = *I(p.Add(a, base.MemoryEA(m, 17643632, 0, 4)))
	if -1 < dB {
		goto F
	}
ba:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	aB = *I(p.Add(a, k[5]))
	dC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, cT, i(0), 4))), base.Ui32(aB), base.Ui32(aB+2147483647)))
	if aB != dC {
		goto ba
	}
	if aB == -2147483647 {
		goto F
	}
	dD = Fn9368(m, cT, 1)
	a = m.M
F:
	if bp != 0 {
		goto bb
	}
	cU = 1005282
bc:
	af = cU
	goto o
ah:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 17643464, 4)))
	bp = dA
	goto E
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 17643464, 4))) = bo
	bp = bo
	goto E
bb:
	cU = bp + 8
	goto bc
}
func Fn12403(m *base.Module, l0 int32) int64 {
	a := m.M
	var ad, c, H, q, ae, af, ag, ah, ai, aj, ak, r, al, am, an, s i
	var ao, ap, n, K, aq, L, ar, as, at, au, av, N, aw, O, ax, ay i
	var t, az, aA, aB, f, aC, d, aD, aE, aF, aG, aH, aI, g, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, e, aR, aS, w, P, aT, x, Q, y, R i
	var aU, z, T, o, U, A, V, W, X, C, aV, D, E, aW, Y, F i
	var aX, G, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, h i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, Z, bn, bo, bp i
	var bq, br, bs, bt, bu, aa, bv, bw, bx, by, ab, bz, bA, bB, bC, bD i
	var bE, bF, bG, ac, bH, l i
	var bI, bJ, bK, bL, bM, bN, bO j
	_, _, _, _ = a1, a4, a6, bc
	ad = m.G0
	c = ad - 48
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	if ae != 0 {
		goto l
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(af) < 2 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 106, 1))))
	if ah != 1 {
		goto f
	}
l:
	ai = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
g:
	l = 0
d:
	m.G0 = c + 48
	return base.I64_extend_i32_u(l)
f:
	aj = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
	ak = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ak+384)), 0, 4)))
	al = *I(p.Add(a, u(q)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 132, 4)))
	bI = m.T0[am].(func(*base.Module, i) j)(m, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	s = base.I32_wrap_i64(bI)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 1030, 1))))
	if ap == 1 {
		goto m
	}
	n = base.B2i32(s == 1)
n:
	if n == 0 {
		l = n
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+128))
	if K == 1 {
		l = n
		goto d
	}
	if K != 3 {
		goto e
	}
	aq = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 244, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto e
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1934, 1))))
	if av != 0 {
		goto e
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(N)
	*I(p.Add(a, v(u(c))+40)) = N
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	aw = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 144, 4)))
	t = m.T0[ay].(func(*base.Module, i, i) i)(m, O, c+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if t == 0 {
		goto h
	}
	aA = Fn11009(m, t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	f = Fn11138(m, c+8, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	d = Fn46546(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto o
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aH {
		goto p
	}
	aI = *I(p.Add(a, u(f)))
	Fn9058(m, aI)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	g = Fn11138(m, c+8, 316027)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 40, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i) i)(m, d, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto r
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a8 {
		goto s
	}
	a9 = *I(p.Add(a, u(g)))
	Fn9058(m, a9)
	a = m.M
s:
	if aM == 0 {
		goto t
	}
	ba = 0
	*B(p.Add(a, v(u(c))+27)) = b(ba)
	h = Fn11138(m, c+8, 316027)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn46402(m, d, h, c+27)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto u
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bo {
		goto v
	}
	bp = *I(p.Add(a, u(h)))
	Fn9058(m, bp)
	a = m.M
v:
	bq = i(*B(p.Add(a, v(u(c))+27)))
	if bq != 0 {
		goto w
	}
t:
	br = *I(p.Add(a, u(d)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 64, 4)))
	m.T0[bs].(func(*base.Module, i))(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
h:
	bu = i(*B(p.Add(a, v(u(c))+44)))
	if bu != 1 {
		goto e
	}
	aa = 0
	*I(p.Add(a, v(u(c))+40)) = aa
	*B(p.Add(a, v(u(c))+44)) = b(aa)
	bv = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bv)
	a = m.M
e:
	bw = *I(p.Add(a, v(u(r))+1024))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 1030, 1))))
	if bx != 0 {
		l = 1
		goto d
	}
	by = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 156, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		l = bB ^ 1
		goto d
	}
b:
	return 0
m:
	n = base.B2i32(s == 1) | base.B2i32(s == 4)
	goto n
w:
	bD = *I(p.Add(a, u(d)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 64, 4)))
	m.T0[bE].(func(*base.Module, i))(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = i(*B(p.Add(a, v(u(c))+44)))
	if bG != 1 {
		goto g
	}
	ac = 0
	*I(p.Add(a, v(u(c))+40)) = ac
	*B(p.Add(a, v(u(c))+44)) = b(ac)
	bH = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bH)
	a = m.M
	goto g
c:
	bl = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if bm != 1 {
		goto x
	}
	Z = 0
	*I(p.Add(a, v(u(c))+40)) = Z
	*B(p.Add(a, v(u(c))+44)) = b(Z)
	bn = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bn)
	a = m.M
x:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto b
o:
	aE = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aF {
		goto y
	}
	aG = *I(p.Add(a, u(f)))
	Fn9058(m, aG)
	a = m.M
y:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto c
a:
	bh = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto z
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 64, 4)))
	m.T0[bj].(func(*base.Module, i))(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
z:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto c
q:
	e = Fn9626(m, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	P = Fn64572(m, aS, 65536, w, w)
	a = m.M
	if P == w {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 2
A:
	aT = *I(p.Add(a, u(e)))
	x = 0
	Q = Fn64572(m, aT, 2, x, x)
	a = m.M
	if Q == x {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 13320
B:
	y = 517897
C:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if R == 47 {
		goto i
	}
	if R == 92 {
		goto i
	}
	y = y + -1
	goto C
r:
	aO = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aP {
		goto D
	}
	aQ = *I(p.Add(a, u(g)))
	Fn9058(m, aQ)
	a = m.M
D:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
i:
	aU = *I(p.Add(a, u(e)))
	z = 0
	T = Fn64572(m, aU, 128, z, z)
	a = m.M
	if T == z {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 9343
E:
	o = 29
F:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[8]))), 0, 1))))
	if U == 47 {
		goto j
	}
	if U == 92 {
		goto j
	}
	A = -1
	V = o + A
	if V != A {
		o = V
		goto F
	}
	W = A
G:
	X = W + 517869
	C = 0
	aV = *I(p.Add(a, u(e)))
	D = Fn64572(m, aV, 64, C, C)
	a = m.M
	if D == C {
		goto H
	}
	if X != 0 {
		goto I
	}
	E = 9359917
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = E
	aW = Fn9478(m, E)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = aW
H:
	Y = 77422
	F = 0
	aX = *I(p.Add(a, u(e)))
	G = Fn64572(m, aX, 256, F, F)
	a = m.M
	if G == F {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = Y
	aY = Fn9478(m, Y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = aY
K:
	aZ = Fn11009(m, t)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto k
	}
	*I(p.Add(a, u(c))) = aZ
	a1 = Fn9627(m, e, 13320, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto k
	}
	a6 = Fn9629(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto h
j:
	W = o
	goto G
k:
	a3 = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = Fn9629(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
I:
	E = X
	goto J
u:
	be = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bf {
		goto L
	}
	bg = *I(p.Add(a, u(h)))
	Fn9058(m, bg)
	a = m.M
L:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
	goto b
}
func Fn15073(m *base.Module, l0 int32) {
	a := m.M
	var A, aL, c, C, aM, D, aN, O, aO, ab, P, ac, aP, ad, aQ, n i
	var aR, aS, ae, af, ag, aT, ah, ai, aj, aU, ak, t, E, aV, aW, aX i
	var aY, G, aZ, a0, a1, a2, a3, a4, a5, e, h, a6, d, a7, a8, l i
	var a9, al, am, w, x, ba, Q, an, H, K, ao, bb, R, T, bc, U i
	var ap, bd, aq, be, ar, bf, as, at, y, g, bg, V, au, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, av, aw, br, ax, ay, az, bs, bt, r i
	var aA, bu, bv, bw, bx, by, bz, bA, bB, o, aB, bC, q, z, aC, aD i
	var W, s, bD, aE, L, aF, bE, X, Y, bF, Z, bG, aG, aa, bH, bI i
	var bJ, bK, bL, bM, bN, N, aH, aI i
	var bO, bP, bQ, bR, bS j
	var aJ, aK f
	_, _ = aN, a7
	A = 0
	aL = m.G0
	c = aL - 272
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17822316, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	D = *I(p.Add(a, v(u(C))+4))
	aN = base.B2i32(D < A)
	if D < A {
		goto o
	}
	O = D
p:
	if O == 0 {
		goto q
	}
	aO = *I(p.Add(a, v(u(C))+8))
	if D < A {
		goto r
	}
	ab = C + 8
s:
	P = ab
	ac = O * 232
t:
	Fn15074(m, P)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ad = ac + -232
	if ad != 0 {
		P = P + 232
		ac = ad
		goto t
	}
q:
	aQ = 0
	n = *I(p.Add(a, k[9]))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aR == aQ {
		goto u
	}
	aS = *I(p.Add(a, v(u(n))+8))
	Fn15369(m, n, aS)
	a = m.M
	ae = 0
	*I(p.Add(a, v(u(n))+8)) = ae
	af = *I(p.Add(a, v(u(n))+4))
	if af == ae {
		goto f
	}
	ag = af << 2
	if ag == 0 {
		goto f
	}
	aT = *I(p.Add(a, u(n)))
	base.MemoryFill(m, aT, i(0), ag)
f:
	*I(p.Add(a, v(u(n))+12)) = 0
u:
	ah = *I(p.Add(a, k[10]))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	aj = *I(p.Add(a, v(u(ah))+12))
	aU = base.I32_div_s(ai-aj, i(272))
	if ai == aj {
		goto v
	}
	ak = c + 264
	t = 0
	E = A
w:
	aV = *I(p.Add(a, k[10]))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	base.MemoryCopy(m, c+20, aW+t*272+24, i(232))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if aX != 14771376 {
		goto x
	}
	aY = *I(p.Add(a, k[9]))
	G = Fn9646(m, c+260, 71126)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4))) = G
	Fn15076(m, c+8, aY, G, 9958345, c+256, c+255)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto y
	}
	bK = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK)), 20, 4))) = t
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 271, 1))))
	if -1 < bL {
		N = E
		goto c
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bN = *I(p.Add(a, v(u(c))+268))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
	N = E
c:
	aH = t + 1
	if aH != aU {
		t = aH
		E = N
		goto w
	}
v:
	m.G0 = c + 272
	return
o:
	O = aM
	goto p
r:
	ab = aO
	goto s
a:
	return
x:
	Fn15072(m, c+8, c+20)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = *I(p.Add(a, k[9]))
	h = Fn12247(m, e, c+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if d == 0 {
		y = E
		goto b
	}
	a7 = base.B2i32(1 < u(base.I32_popcnt(d)))
	if 1 < u(base.I32_popcnt(d)) {
		goto z
	}
	l = (d + -1) & h
g:
	a9 = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a9+l<<2)), 0, 4)))
	if al == 0 {
		y = l
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		y = l
		goto b
	}
	w = am
A:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == h {
		goto B
	}
	if 1 < u(base.I32_popcnt(d)) {
		goto C
	}
	Q = x & (d + -1)
h:
	if Q == l {
		goto i
	}
	y = l
b:
	g = Fn9012(m, 24)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = h
	V = 0
	*I(p.Add(a, u(g))) = V
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 1))) = b(V)
	*I(p.Add(a, v(u(c))+264)) = e
	*I(p.Add(a, v(u(c))+260)) = g
	au = g + 8
	bh = i(*S(p.Add(a, v(u(c))+19)))
	if bh < V {
		goto D
	}
	bP = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = bP
	aI = 16
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c+aI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+aI)), 0, 4))) = bi
E:
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = av
	aJ = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aw = 1
	*B(p.Add(a, v(u(c))+268)) = b(aw)
	br = *I(p.Add(a, v(u(e))+12))
	aK = base.F32_convert_i32_u(br + aw)
	if d == av {
		goto F
	}
	if base.F32_lt(base.F32_mul(aJ, base.F32_convert_i32_u(d)), aK) == 0 {
		q = d
		z = y
		goto e
	}
F:
	ax = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	ay = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aK, aJ)))
	if u(ay) < u(ax) {
		goto G
	}
	az = ay
H:
	Fn15078(m, e, az)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto I
	}
	o = *I(p.Add(a, v(u(e))+4))
	aB = o + -1
	if o&aB != 0 {
		goto J
	}
	q = o
	z = aB & h
e:
	aC = *I(p.Add(a, u(e)))
	aD = aC + z<<2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if W != 0 {
		goto K
	}
	s = *I(p.Add(a, v(u(c))+260))
	bD = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = bD
	*I(p.Add(a, v(u(e))+8)) = s
	*I(p.Add(a, u(aD))) = e + 8
	aE = *I(p.Add(a, u(s)))
	if aE == 0 {
		Z = s
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aF = q + -1
	if q&aF != 0 {
		goto L
	}
	X = L & aF
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+X<<2)), 0, 4))) = s
	Z = s
j:
	bG = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = bG + 1
	aG = Z
	aa = z
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4))) = t
	bH = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bH {
		N = aa
		goto c
	}
	bI = *I(p.Add(a, v(u(c))+8))
	bJ = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
	N = aa
	goto c
y:
	a1 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 271, 1))))
	if -1 < a2 {
		goto N
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a4 = *I(p.Add(a, v(u(c))+268))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
z:
	if u(h) < u(d) {
		l = h
		goto g
	}
	a8 = base.I32_rem_u_s(h, d)
	l = a8
	goto g
O:
	y = l
	goto b
i:
	at = *I(p.Add(a, u(w)))
	if at != 0 {
		w = at
		goto A
	}
	goto O
B:
	an = 8
	H = w + an
	K = c + an
	ao = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if R < ao {
		goto P
	}
	T = R
Q:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if U < 0 {
		goto R
	}
	ap = U
S:
	if T != ap {
		as = ao
		goto T
	}
	bd = *I(p.Add(a, u(H)))
	if R < 0 {
		goto U
	}
	aq = H
V:
	be = *I(p.Add(a, u(K)))
	if U < 0 {
		goto W
	}
	ar = K
X:
	bf = Fn9463(m, aq, ar, T)
	a = m.M
	as = base.B2i32(bf == 0)
T:
	if as != 0 {
		aG = w
		aa = l
		goto M
	}
	goto i
C:
	if u(x) < u(d) {
		Q = x
		goto h
	}
	ba = base.I32_rem_u_s(x, d)
	Q = ba
	goto h
P:
	T = bb
	goto Q
R:
	ap = bc
	goto S
U:
	aq = bd
	goto V
W:
	ar = be
	goto X
d:
	by = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bz {
		goto Y
	}
	bA = *I(p.Add(a, v(u(c))+8))
	bB = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
D:
	bj = *I(p.Add(a, v(u(c))+8))
	bk = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, au, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		goto E
	}
	bm = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = 0
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 1))))
	if bn != 1 {
		goto Z
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if -1 < bo {
		goto l
	}
	bp = *I(p.Add(a, v(u(g))+8))
	bq = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
l:
	Fn9018(m, g, 24)
	a = m.M
aa:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto d
Z:
	if g == 0 {
		goto aa
	}
	goto l
I:
	bt = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4)))
	aA = 0
	*I(p.Add(a, v(u(c))+260)) = aA
	if r == aA {
		goto m
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 1))))
	if bu != 1 {
		goto ab
	}
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 19, 1))))
	if -1 < bv {
		goto n
	}
	bw = *I(p.Add(a, v(u(r))+8))
	bx = *I(p.Add(a, v(u(r))+16))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
n:
	Fn9018(m, r, 24)
	a = m.M
m:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
G:
	az = ax
	goto H
ab:
	if r == 0 {
		goto m
	}
	goto n
J:
	if !(u(o) <= u(h)) {
		q = o
		z = h
		goto e
	}
	bC = base.I32_rem_u_s(h, o)
	q = o
	z = bC
	goto e
K:
	Y = *I(p.Add(a, v(u(c))+260))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = bF
	*I(p.Add(a, u(W))) = Y
	Z = Y
	goto j
L:
	if u(L) < u(q) {
		X = L
		goto k
	}
	bE = base.I32_rem_u_s(L, q)
	X = bE
	goto k
}
func Fn15100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c, ao, a3, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, aa i
	var l, E, ap, F, G, be, bf, aq, ar, bg, as, at, bh, H, bi, au i
	var bj, av, bk, K, bl, aw, bm, ax, bn, bo, ay, bp, bq, br, ab, ac i
	var L, s, bs, q, bt, N, bu, O, bv, bw, P, bx, az, by, aA, bz i
	var ad, aB, aC, ae, w, af, C, aD, aE, aF, aG, Q, R, aH, aI, bA i
	var aJ, aK, aL, bB, aM, bC, bD, bE, bF, bG, aN, aO, bH, bI, aP, bJ i
	var bK, aQ, aR, x, r, aS, bL, y, T, U, h, V, bM, z, aT, aU i
	var bN, A, aV, W, bO, ag, X, bP, ah, bQ, ai, aj, Y, bR, Z, bS i
	var ak, aW, bT, bU, aX, bV, t, bW, bX, bY, bZ, b0, f, b1, aY, d i
	var b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var ch, ci, cj, ck, cl, cm, n, cn, co, o, cp, cq, cr, cs, ct, cu i
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK i
	var aZ, cL, cM, cN, cO, D, a0, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd i
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt i
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ i
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, al i
	var am, an, a1, dW, dX, dY, dZ, d0, d1, d2 j
	_, _, _, _, _, _, _, _, _, _ = bi, bl, bu, bx, cq, cE, cF, cM, cQ, cR
	a2 = m.G0
	c = a2 - 176
	m.G0 = c
	ao = 1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	a4 = *I(p.Add(a, u(l2)))
	a5 = Fn15790(m, a3, a4, ao)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if a5 == 0 {
		al = ao
		goto g
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	a8 = *I(p.Add(a, u(l3)))
	if a7 != a8 {
		goto t
	}
	al = 0
g:
	m.G0 = c + 176
	return al & 1
c:
	return 0
t:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = am
	an = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+144)) = an
	a1 = 32
	e = Fn15509(m, c+108, base.I32_wrap_i64(an), base.I32_wrap_i64(j(v(an)>>(uint(a1)%64))), base.I32_wrap_i64(am), base.I32_wrap_i64(j(v(am)>>(uint(a1)%64))))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 17822320, 4)))
	Fn15089(m, c, ba, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+4))
	bd = *I(p.Add(a, u(c)))
	aa = 0
	l = bd
u:
	E = *I(p.Add(a, u(l3)))
	if l == bc {
		goto h
	}
	if aa&1 != 0 {
		goto h
	}
	ap = l + 44
	F = *I(p.Add(a, v(u(l3))+4))
	if E == F {
		as = E
		at = F
		goto v
	}
	G = E
w:
	be = Fn15067(m, ap, G)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		ar = G
		goto x
	}
	aq = G + 16
	if aq != F {
		G = aq
		goto w
	}
	ar = F
x:
	bg = *I(p.Add(a, v(u(l3))+4))
	as = ar
	at = bg
v:
	if as != at {
		ay = 0
		goto y
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 67, 1))))
	bi = base.B2i32(H < 0)
	if H < 0 {
		goto z
	}
	au = H
A:
	bj = *I(p.Add(a, v(u(l))+56))
	if H < 0 {
		goto B
	}
	av = l + 56
C:
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(au)<<32 | base.I64_extend_i32_u(av)
	bk = *I(p.Add(a, v(u(l))+48))
	K = i(*S(p.Add(a, v(u(l))+55)))
	bl = base.B2i32(K < 0)
	if K < 0 {
		goto D
	}
	aw = K
E:
	bm = *I(p.Add(a, v(u(l))+44))
	if K < 0 {
		goto F
	}
	ax = ap
G:
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(aw)<<32 | base.I64_extend_i32_u(ax)
	bn = Fn16263(m, l0, l1, c+144, c, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ay = bn
y:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aa = ay
	l = bp
	goto u
H:
	al = L
	goto g
a:
	dM = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dN = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < dN {
		goto I
	}
	dO = *I(p.Add(a, v(u(e))+24))
	dP = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, dO, dP&2147483647)
	a = m.M
I:
	dQ = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < dQ {
		goto J
	}
	dR = *I(p.Add(a, v(u(e))+12))
	dS = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, dR, dS&2147483647)
	a = m.M
J:
	dT = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < dT {
		goto K
	}
	dU = *I(p.Add(a, u(e)))
	dV = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, dU, dV&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(dM)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto c
h:
	bq = *I(p.Add(a, k[11]))
	Fn15089(m, c, bq, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+4))
	ac = *I(p.Add(a, u(c)))
	L = aa
	s = E
L:
	if L&1 != 0 {
		goto i
	}
	bs = *I(p.Add(a, v(u(l3))+4))
	if s == bs {
		goto i
	}
	if ac == ab {
		aO = ac
		goto j
	}
	q = ac
M:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 55, 1))))
	bu = base.B2i32(N < 0)
	if N < 0 {
		goto N
	}
	O = N
O:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if O != bv {
		goto d
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 67, 1))))
	bx = base.B2i32(P < 0)
	if P < 0 {
		goto P
	}
	az = P
Q:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if az != by {
		goto d
	}
	aA = q + 44
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if N < 0 {
		goto R
	}
	ad = aA
S:
	aB = *I(p.Add(a, u(s)))
	if O != 0 {
		goto T
	}
	aJ = 0
U:
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, k[12]))
	aL = q + 56
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if P < 0 {
		goto V
	}
	aM = aL
W:
	bC = *I(p.Add(a, v(u(s))+8))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 112, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, aK, aM, bC)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		aO = q
		goto j
	}
d:
	aN = *I(p.Add(a, u(q)))
	if aN != ab {
		q = aN
		goto M
	}
X:
	bH = Fn16263(m, l0, l1, c+144, s, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aP = bH
Y:
	L = aP
	s = s + 16
	goto L
z:
	au = bh
	goto A
B:
	av = bj
	goto C
D:
	aw = bk
	goto E
F:
	ax = bm
	goto G
i:
	bJ = *I(p.Add(a, k[11]))
	Fn15089(m, c, bJ, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aQ = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, v(u(c))+4))
	if aQ == aR {
		goto Z
	}
	x = *I(p.Add(a, k[11]))
	r = aQ
aa:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bL = m.G0
	y = bL - 16
	m.G0 = y
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	U = *I(p.Add(a, u(r)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	V = base.I32_popcnt(h)
	if 1 < u(V) {
		goto ab
	}
	z = (h + -1) & T
k:
	aT = *I(p.Add(a, u(x)))
	aU = aT + z<<2
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	A = bN
ac:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aV != r {
		A = aV
		goto ac
	}
	if A == x+8 {
		goto ad
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(V) {
		goto ae
	}
	ag = W & (h + -1)
l:
	if ag == z {
		ai = U
		goto af
	}
ad:
	if U == 0 {
		goto ag
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 1 < u(V) {
		goto ah
	}
	ah = X & (h + -1)
m:
	if ah == z {
		aj = U
		goto n
	}
ag:
	*I(p.Add(a, u(aU))) = 0
	bQ = *I(p.Add(a, u(r)))
	ai = bQ
af:
	if ai != 0 {
		aj = ai
		goto n
	}
	ak = 0
o:
	*I(p.Add(a, u(A))) = ak
	aW = 0
	*I(p.Add(a, u(r))) = aW
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	*I(p.Add(a, v(u(x))+12)) = bT + -1
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 1))) = b(bU)
	*I(p.Add(a, v(u(y))+8)) = x
	*I(p.Add(a, v(u(y))+4)) = aW
	Fn15106(m, y+8, r)
	a = m.M
	m.G0 = y + 16
	if aS != aR {
		r = aS
		goto aa
	}
Z:
	aX = c + 164
	bV = *I(p.Add(a, u(l3)))
	t = bV
ai:
	bW = *I(p.Add(a, v(u(l3))+4))
	if (L|base.B2i32(t == bW))&1 != 0 {
		goto aj
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	f = Fn15509(m, c+72, bX, bY, bZ, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aY = *I(p.Add(a, k[11]))
	d = Fn15512(m, c, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	g = Fn15512(m, c+36, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto ak
	}
	n = Fn9012(m, 80)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	co = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(co)
	*I(p.Add(a, v(u(c))+164)) = aY
	*I(p.Add(a, v(u(c))+160)) = n
	o = Fn15512(m, n+8, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto p
	}
	cq = Fn15512(m, n+44, g)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto al
	}
	cG = 1
	*B(p.Add(a, v(u(c))+168)) = b(cG)
	cH = Fn12247(m, c+175, o)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	cJ = Fn12247(m, c+174, n+20)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	aZ = 1
	*I(p.Add(a, v(u(n))+4)) = i(u(cH^cJ<<(uint(aZ)%32)) >> (uint(aZ) % 32))
	cL = *I(p.Add(a, v(u(c))+160))
	cM = Fn15107(m, aY, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto am
	}
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < dl {
		goto an
	}
	dm = *I(p.Add(a, v(u(g))+24))
	dn = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
an:
	do = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < do {
		goto ao
	}
	dp = *I(p.Add(a, v(u(g))+12))
	dq = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, dp, dq&2147483647)
	a = m.M
ao:
	dr = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < dr {
		goto ap
	}
	ds = *I(p.Add(a, u(g)))
	dt = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ds, dt&2147483647)
	a = m.M
ap:
	du = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < du {
		goto aq
	}
	dv = *I(p.Add(a, v(u(d))+24))
	dw = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, dv, dw&2147483647)
	a = m.M
aq:
	dx = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < dx {
		goto ar
	}
	dy = *I(p.Add(a, v(u(d))+12))
	dz = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, dy, dz&2147483647)
	a = m.M
ar:
	dA = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < dA {
		goto as
	}
	dB = *I(p.Add(a, u(d)))
	dC = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, dB, dC&2147483647)
	a = m.M
as:
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < dD {
		goto at
	}
	dE = *I(p.Add(a, v(u(f))+24))
	dF = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, dE, dF&2147483647)
	a = m.M
at:
	dG = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < dG {
		goto au
	}
	dH = *I(p.Add(a, v(u(f))+12))
	dI = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, dH, dI&2147483647)
	a = m.M
au:
	dJ = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < dJ {
		goto av
	}
	dK = *I(p.Add(a, u(f)))
	dL = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, dK, dL&2147483647)
	a = m.M
av:
	t = t + 16
	goto ai
j:
	if aO != ab {
		aP = 0
		goto Y
	}
	goto X
N:
	O = bt
	goto O
P:
	az = bw
	goto Q
R:
	ad = bz
	goto S
T:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aC != 0 {
		goto aw
	}
	aH = aB
	aI = 0
ax:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	aJ = aI - bA
	goto U
aw:
	ae = ad + 1
	w = aB
	af = O + -1
	C = aC
ay:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if C&255 != aD {
		Q = w
		R = C
		goto f
	}
	if aD == 0 {
		Q = w
		R = C
		goto f
	}
	if af == 0 {
		Q = w
		R = C
		goto f
	}
	aE = 1
	aF = w + aE
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if aG != 0 {
		ae = ae + aE
		w = aF
		af = af + -1
		C = aG
		goto ay
	}
	Q = aF
	R = 0
f:
	aH = Q
	aI = R & 255
	goto ax
V:
	aM = bB
	goto W
ab:
	if u(T) < u(h) {
		z = T
		goto k
	}
	bM = base.I32_rem_u_s(T, h)
	z = bM
	goto k
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if 1 < u(V) {
		goto az
	}
	Z = Y & (h + -1)
q:
	if Z == z {
		ak = aj
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+Z<<2)), 0, 4))) = A
	bS = *I(p.Add(a, u(r)))
	ak = bS
	goto o
ae:
	if u(W) < u(h) {
		ag = W
		goto l
	}
	bO = base.I32_rem_u_s(W, h)
	ag = bO
	goto l
ah:
	if u(X) < u(h) {
		ah = X
		goto m
	}
	bP = base.I32_rem_u_s(X, h)
	ah = bP
	goto m
az:
	if u(Y) < u(h) {
		Z = Y
		goto q
	}
	bR = base.I32_rem_u_s(Y, h)
	Z = bR
	goto q
e:
	db = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dc = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < dc {
		goto aA
	}
	dd = *I(p.Add(a, v(u(f))+24))
	de = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, dd, de&2147483647)
	a = m.M
aA:
	df = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < df {
		goto aB
	}
	dg = *I(p.Add(a, v(u(f))+12))
	dh = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, dg, dh&2147483647)
	a = m.M
aB:
	di = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < di {
		goto aC
	}
	dj = *I(p.Add(a, u(f)))
	dk = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
aC:
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto a
aj:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < ce {
		goto aD
	}
	cf = *I(p.Add(a, v(u(e))+24))
	cg = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
aD:
	ch = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < ch {
		goto aE
	}
	ci = *I(p.Add(a, v(u(e))+12))
	cj = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
aE:
	ck = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < ck {
		goto aF
	}
	cl = *I(p.Add(a, u(e)))
	cm = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
aF:
	goto H
ak:
	b4 = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < b5 {
		goto aG
	}
	b6 = *I(p.Add(a, v(u(d))+24))
	b7 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
aG:
	b8 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < b8 {
		goto aH
	}
	b9 = *I(p.Add(a, v(u(d))+12))
	ca = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
aH:
	cb = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cb {
		goto aI
	}
	cc = *I(p.Add(a, u(d)))
	cd = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
aI:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(dW)
		m.ExcPending = 1
	}
	goto e
b:
	cS = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < cT {
		goto aJ
	}
	cU = *I(p.Add(a, v(u(g))+24))
	cV = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
aJ:
	cW = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < cW {
		goto aK
	}
	cX = *I(p.Add(a, v(u(g))+12))
	cY = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
aK:
	cZ = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < cZ {
		goto aL
	}
	c0 = *I(p.Add(a, u(g)))
	c1 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
aL:
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < c2 {
		goto aM
	}
	c3 = *I(p.Add(a, v(u(d))+24))
	c4 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
aM:
	c5 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < c5 {
		goto aN
	}
	c6 = *I(p.Add(a, v(u(d))+12))
	c7 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
aN:
	c8 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < c8 {
		goto aO
	}
	c9 = *I(p.Add(a, u(d)))
	da = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, c9, da&2147483647)
	a = m.M
aO:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto e
p:
	cC = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 0
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 1))))
	if cD != 1 {
		goto aP
	}
	cE = Fn15513(m, n+44)
	a = m.M
	cF = Fn15513(m, n+8)
	a = m.M
aQ:
	Fn9018(m, n, 80)
	a = m.M
aR:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto b
al:
	cs = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 35, 1))))
	if -1 < ct {
		goto aS
	}
	cu = *I(p.Add(a, v(u(o))+24))
	cv = *I(p.Add(a, v(u(o))+32))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
aS:
	cw = i(*S(p.Add(a, v(u(o))+23)))
	if -1 < cw {
		goto aT
	}
	cx = *I(p.Add(a, v(u(o))+12))
	cy = *I(p.Add(a, v(u(o))+20))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
aT:
	cz = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < cz {
		goto aU
	}
	cA = *I(p.Add(a, u(o)))
	cB = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
aU:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto p
aP:
	if n == 0 {
		goto aR
	}
	goto aQ
am:
	cO = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	a0 = 0
	*I(p.Add(a, v(u(c))+160)) = a0
	if D == a0 {
		goto r
	}
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 1))))
	if cP != 1 {
		goto aV
	}
	cQ = Fn15513(m, D+44)
	a = m.M
	cR = Fn15513(m, D+8)
	a = m.M
s:
	Fn9018(m, D, 80)
	a = m.M
r:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto b
aV:
	if D == 0 {
		goto r
	}
	goto s
	goto s
}
func Fn16134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ag, c, F, ah, q, ai, G, aj, ak, al, am, an, r, ao, K i
	var ap, aq, ar, as, at, s, au, av, aw, ax, ay, az, t, aA, L, e i
	var aB, N, aC, aD, aE, aF, aG, aH, aI, O, w, P, f, aJ, x, aK i
	var aL, k, aM, Q, aN, R, aO, aP, aQ, aR, aS, y, aT, aU, l, aV i
	var T, aW, V, aX, aY, aZ, a0, a1, z, a2, a3, n, a4, W, a5, X i
	var a6, a7, a8, a9, ba, d, bb, o, bc, Y, bd, A, be, Z, bf, aa i
	var bg, ab, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu i
	var bv, bw, ac, bx, by, bz, bA, bB, bC, bD, bE, bF, ad, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, C i
	var D, bQ, E, bR, g, ae, bS j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, am, aq, as, aw, ay, aD, aM, aP, aR, aV, aY, a0, a4, a7, a9
	_ = bi
	af = 0
	D = 0
	ag = m.G0
	c = ag - 144
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = D
	F = 128
	*J(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 8))) = D
	*H(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 2))) = h(af)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = D
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = ah
	q = Fn9798(m, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	G = 4
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ak = Fn11994(m, q, 228499, G, aj, G, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(c))+8)) = q
	am = Fn12334(m, c+112, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = Fn9798(m, 128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	K = 4
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aq = Fn11994(m, r, 61394, K, ap, K, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(c))+8)) = r
	as = Fn12334(m, c+112, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = Fn9798(m, 128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aw = Fn11994(m, s, 441921, 18, av, 4, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(c))+8)) = s
	ay = Fn12334(m, c+112, c+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = Fn9798(m, 128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+12)) = 11
	*I(p.Add(a, v(u(c))+8)) = 208503
	L = 8
	e = Fn12990(m, t)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = 1
	*I(p.Add(a, u(e))) = 9948728
	*B(p.Add(a, v(u(e))+98)) = b(L)
	*I(p.Add(a, v(u(e))+80)) = 12
	aB = i(*B(p.Add(a, v(u(e))+107)))
	if aB&1 != 0 {
		goto h
	}
	*I(p.Add(a, v(u(e))+80)) = 13
h:
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8)))
	N = 1
	*B(p.Add(a, v(u(e))+103)) = b(N)
	*B(p.Add(a, v(u(e))+64)) = b(N)
	*J(p.Add(a, v(u(e))+56)) = bQ
	aC = 1
	*B(p.Add(a, v(u(e))+107)) = b(aC)
	*I(p.Add(a, u(e))) = 9928940
g:
	*I(p.Add(a, v(u(c))+80)) = t
	aD = Fn12334(m, c+112, c+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = E
	aF = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 2))) = h(aF)
	*J(p.Add(a, v(u(c))+80)) = E
	aG = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+108)) = aG
	*I(p.Add(a, v(u(c))+48)) = 10269440
	aH = Fn24164(m, l0, c+112, 5)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		C = 1
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if O == l1 {
		goto i
	}
	w = O
j:
	P = 8
	f = Fn16125(m, c+P, w+P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = Fn9798(m, 128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = i(*S(p.Add(a, v(u(c))+19)))
	aM = base.B2i32(k < 0)
	if k < 0 {
		goto l
	}
	Q = f
m:
	aN = *I(p.Add(a, v(u(c))+12))
	if k < 0 {
		goto n
	}
	R = k
o:
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aP = Fn11994(m, x, Q, R, aO, 4, 3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
k:
	*I(p.Add(a, v(u(c))+4)) = x
	aR = Fn12335(m, c+80, c+4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	y = Fn9798(m, 128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if y == 0 {
		goto p
	}
	aU = *I(p.Add(a, v(u(c))+20))
	l = i(*S(p.Add(a, v(u(c))+31)))
	aV = base.B2i32(l < 0)
	if l < 0 {
		goto q
	}
	T = c + 20
r:
	aW = *I(p.Add(a, v(u(c))+24))
	if l < 0 {
		goto s
	}
	V = l
t:
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aY = Fn11994(m, y, T, V, aX, 4, 3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
p:
	*I(p.Add(a, v(u(c))+4)) = y
	a0 = Fn12335(m, c+80, c+4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	z = Fn9798(m, 128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if z == 0 {
		goto u
	}
	a3 = *I(p.Add(a, v(u(c))+32))
	n = i(*S(p.Add(a, v(u(c))+43)))
	a4 = base.B2i32(n < 0)
	if n < 0 {
		goto v
	}
	W = c + 32
w:
	a5 = *I(p.Add(a, v(u(c))+36))
	if n < 0 {
		goto x
	}
	X = n
y:
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a7 = Fn11994(m, z, W, X, a6, 4, 3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
u:
	*I(p.Add(a, v(u(c))+4)) = z
	a9 = Fn12335(m, c+80, c+4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	d = Fn9798(m, 128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if d == 0 {
		goto z
	}
	bR = j(*U(p.Add(a, v(u(c))+44)))
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = g
	bc = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+bc)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	Y = 15060140
	*I(p.Add(a, v(u(d))+44)) = Y
	*B(p.Add(a, v(u(d))+40)) = b(o)
	*I(p.Add(a, v(u(d))+36)) = o
	*I(p.Add(a, v(u(d))+32)) = Y
	*I(p.Add(a, v(u(d))+28)) = o
	*J(p.Add(a, v(u(d))+20)) = g
	*I(p.Add(a, u(d))) = 9948048
	bd = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(bd)
	*H(p.Add(a, v(u(d))+96)) = h(o)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = g
	A = 1
	*B(p.Add(a, v(u(d))+76)) = b(A)
	*J(p.Add(a, v(u(d))+68)) = g
	*B(p.Add(a, v(u(d))+64)) = b(A)
	*J(p.Add(a, v(u(d))+56)) = g
	be = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if be&4096 != 0 {
		goto A
	}
	Z = 3
B:
	*I(p.Add(a, v(u(d))+52)) = Z
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ae
	bf = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bf+384)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = bg
	*I(p.Add(a, v(u(aa))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = bR
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, v(u(d))+112)) = 0
	ab = 1
	*B(p.Add(a, v(u(d))+107)) = b(ab)
	bh = 8
	*B(p.Add(a, v(u(d))+98)) = b(bh)
	*B(p.Add(a, v(u(d))+103)) = b(ab)
	*I(p.Add(a, v(u(d))+80)) = 10
	*I(p.Add(a, u(d))) = 9928940
z:
	*I(p.Add(a, v(u(c))+4)) = d
	bi = Fn12335(m, c+80, c+4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = Fn22425(m, c+48, l0, c+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto C
	}
	bw = *I(p.Add(a, v(u(c))+92))
	ac = i(u(bw) >> 1)
	*I(p.Add(a, v(u(c))+88)) = ac
	*I(p.Add(a, v(u(c))+84)) = ac
	bx = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bx {
		goto D
	}
	by = *I(p.Add(a, v(u(c))+32))
	bz = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, by, bz&2147483647)
	a = m.M
D:
	bA = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bA {
		goto E
	}
	bB = *I(p.Add(a, v(u(c))+20))
	bC = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
E:
	bD = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bD {
		goto F
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bF = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
F:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ad != l1 {
		w = ad
		goto j
	}
i:
	Fn24192(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	C = 0
c:
	m.G0 = c + 144
	return C
a:
	return 0
C:
	bH = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bH {
		goto G
	}
	bI = *I(p.Add(a, v(u(c))+32))
	bJ = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
G:
	bK = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bK {
		goto H
	}
	bL = *I(p.Add(a, v(u(c))+20))
	bM = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
H:
	bN = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bN {
		goto I
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bP = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
I:
	C = 1
	goto c
b:
	bm = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < bn {
		goto J
	}
	bo = *I(p.Add(a, v(u(f))+24))
	bp = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
J:
	bq = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < bq {
		goto K
	}
	br = *I(p.Add(a, v(u(f))+12))
	bs = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, br, bs&2147483647)
	a = m.M
K:
	bt = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bt {
		goto L
	}
	bu = *I(p.Add(a, u(f)))
	bv = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
l:
	Q = aL
	goto m
n:
	R = aN
	goto o
q:
	T = aU
	goto r
s:
	V = aW
	goto t
v:
	W = a3
	goto w
x:
	X = a5
	goto y
A:
	Z = A
	goto B
}
func Fn19056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, g, aP, aQ, aR, aS, aT, R, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, S, a3, a4, a5, a6, a7, a8, a9, ba, bb, e, bc, bd, be, bf i
	var bg, f, bh, bi, T, bj, U, V, C, o, W, X, h, Y, Z, aa i
	var D, q, ab, bk, ac, E, ad, ae, bl, bm, af, b, r, ag, ah, bn i
	var k, ai, aj, ak, F, s, al, bo, am, G, an, ao, bp, bq, ap, aq i
	var br, bs, t, w, c, ar, as, at, l, bt, H, bu, bv, bw, au, bx i
	var by, bz, bA, bB, K, bC, bD, bE, bF, av, bG, L, aw, bH, bI, bJ i
	var ax, bK, bL, ay, N, O, az, aA, bM, aB, bN, aC, d, bO, bP, bQ i
	var bR, bS, bT, bU, bV, n, bW, aD, aE, x, y, bX, P, Q, bY, bZ i
	var z, b0, aF, A, aG, aH, b1, aI, aJ, aK, aL, aM, B, b2, aN i
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc j
	_, _, _, _ = aR, a0, a9, be
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 668, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 116, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, R)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 1 {
		goto b
	}
	aY = *I(p.Add(a, u(l2)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 668, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l2))+116))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 116, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, S)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 1 {
		goto b
	}
	a7 = *I(p.Add(a, u(l2)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 668, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l2))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	bc = *I(p.Add(a, u(l2)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 668, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(l2))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 24, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	if bi == bj {
		goto b
	}
	U = 156
	V = e + U
	C = f + U
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if W != 0 {
		goto f
	}
	ar = o
	as = 0
	at = o
g:
	if at != ar+as<<4 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	H = *I(p.Add(a, v(u(l))+4))
	if u(bt-H) < 16 {
		goto h
	}
	*I(p.Add(a, v(u(l))+4)) = H + 16
	aC = l
	d = H
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, u(d))) = aC
	Fn19057(m, d, V)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn19057(m, d, C)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, u(e)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 188, 4)))
	b9 = m.T0[bR].(func(*base.Module, i) j)(m, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, u(f)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 188, 4)))
	ca = m.T0[bU].(func(*base.Module, i) j)(m, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n != bW {
		B = n
		goto c
	}
	aD = n << 1
	aE = 20
	if u(aE) < u(aD) {
		goto j
	}
	x = aE
k:
	if u(x) <= u(n) {
		B = n
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	P = *I(p.Add(a, v(u(y))+4))
	Q = x << 4
	if u(bX-P) < u(Q) {
		goto l
	}
	*I(p.Add(a, v(u(y))+4)) = P + Q
	z = P
m:
	if z == 0 {
		goto b
	}
	b0 = *I(p.Add(a, v(u(l0))+8))
	if b0 != 0 {
		goto n
	}
	aM = 0
o:
	*I(p.Add(a, v(u(l0))+12)) = x
	*I(p.Add(a, v(u(l0))+4)) = z
	B = aM
c:
	*I(p.Add(a, v(u(l0))+8)) = B + 1
	b2 = *I(p.Add(a, v(u(l0))+4))
	aN = b2 + B<<4
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8))) = ca | b9
	*I(p.Add(a, u(aN))) = d
b:
	m.G0 = g + 16
	return
a:
	return
p:
	bN = *I(p.Add(a, v(u(l1))+12))
	aC = bN
	d = bu
	goto i
q:
	au = t + w<<4
	if b != au {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn19057(m, bx, V)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, u(e)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 188, 4)))
	b3 = m.T0[bA].(func(*base.Module, i) j)(m, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b3 | b4
	goto b
f:
	X = W << 4
	h = o
	Y = X
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if D == 0 {
		goto d
	}
	q = aa
	ab = D
t:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bk != T {
		goto u
	}
	E = q
v:
	if E != 0 {
		goto w
	}
	ad = aa + D<<2
x:
	ae = *I(p.Add(a, u(h)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	if ad == bl+bm<<2 {
		goto y
	}
	b = h
z:
	r = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, v(u(l0))+8))
	if ag != 0 {
		goto A
	}
	t = r
	w = 0
	c = r
B:
	if b != c {
		goto q
	}
	ar = t
	as = w
	at = b
	goto g
C:
	b = o + X
	goto z
y:
	af = Y + -16
	if af != 0 {
		h = h + 16
		Y = af
		goto s
	}
	goto C
d:
	E = 0
	goto v
u:
	ac = ab + -1
	if ac != 0 {
		q = q + 4
		ab = ac
		goto t
	}
	goto d
w:
	ad = E
	goto x
A:
	ah = ag << 4
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	k = r
	ai = ah
D:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if F == 0 {
		goto e
	}
	s = ak
	al = F
E:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bo != bn {
		goto F
	}
	G = s
G:
	if G != 0 {
		goto H
	}
	an = ak + F<<2
I:
	ao = *I(p.Add(a, u(k)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	if an == bp+bq<<2 {
		goto J
	}
	aq = k
K:
	br = *I(p.Add(a, v(u(l0))+8))
	bs = *I(p.Add(a, v(u(l0))+4))
	t = bs
	w = br
	c = aq
	goto B
L:
	aq = r + ah
	goto K
J:
	ap = ai + -16
	if ap != 0 {
		k = k + 16
		ai = ap
		goto D
	}
	goto L
e:
	G = 0
	goto G
F:
	am = al + -1
	if am != 0 {
		s = s + 4
		al = am
		goto E
	}
	goto e
H:
	an = G
	goto I
h:
	bu = Fn52150(m, l, 16)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		goto p
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c != au {
		goto M
	}
	Fn19057(m, K, C)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, u(f)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 188, 4)))
	b5 = m.T0[bE].(func(*base.Module, i) j)(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = b5 | b6
	goto b
M:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if av == 0 {
		ay = t
		N = w
		goto N
	}
	bG = *I(p.Add(a, v(u(K))+4))
	L = bG
	aw = av << 2
O:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = bH
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn19057(m, bI, g+12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ax = aw + -4
	if ax != 0 {
		L = L + 4
		aw = ax
		goto O
	}
	bK = *I(p.Add(a, v(u(l0))+8))
	bL = *I(p.Add(a, v(u(l0))+4))
	ay = bL
	N = bK
N:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b7 | b8
	O = b + 16
	az = ay + N<<4
	if O == az {
		aB = N
		goto P
	}
	aA = az - O
	if aA == 0 {
		goto Q
	}
	base.MemoryCopy(m, b, O, aA)
Q:
	bM = *I(p.Add(a, v(u(l0))+8))
	aB = bM
P:
	*I(p.Add(a, v(u(l0))+8)) = aB + -1
	goto b
j:
	x = aD
	goto k
l:
	bY = Fn52150(m, y, Q)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	z = bY
	goto m
n:
	aF = 0
	A = aF
	aG = aF
R:
	aH = z + A
	b1 = *I(p.Add(a, v(u(l0))+4))
	aI = b1 + A
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = cb
	aJ = 8
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH+aJ)), 0, 8))) = cc
	aK = aG + 1
	aL = *I(p.Add(a, v(u(l0))+8))
	if u(aK) < u(aL) {
		A = A + 16
		aG = aK
		goto R
	}
	aM = aL
	goto o
}
func Fn22154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ay, az, aA, aB, aC, F, aD, aE, aF, aG, aH, G, K, L, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, N, O, P i
	var Q, R, S, T, aW, U, aX, aY, aZ, a0, a1, V, W, X, Y, Z i
	var aa, ab, a2, ac, a3, a4, a5, a6, a7, ad, ae, af, ag, ah, ai, a8 i
	var c, a9, ba, aj, ak, al, am, d, an, e, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, ao, bm, bn, k, l, n, ap, o, bo, bp, bq i
	var br, bs, aq, ar, as, at, f, au, g, av, bt, bu, bv, bw, bx, by i
	var bz, bA, q, r, bB, s, t, bC, w, x, bD, aw, bE, bF, y, z i
	var bG, A, C, bH, D, E, bI, ax, bJ, bK, bL, b i
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX j
	h = 0
	if l1 == h {
		b = h
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 300, 4)))
	if 50502 < u(aC) {
		b = h
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	if F != aD {
		b = h
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	if aE != aF {
		b = h
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 1))))
	if aG != aH {
		b = h
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+248))
	K = 0
	L = *I(p.Add(a, v(u(l0))+248))
	if base.B2i32(G != K)^base.B2i32(L != K) != 0 {
		goto b
	}
	if F == 2 {
		goto i
	}
	if L == 0 {
		goto b
	}
	if G == 0 {
		goto b
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if aI&1 != 0 {
		goto b
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 1))))
	if aJ != 0 {
		goto b
	}
	aK = i(*B(p.Add(a, v(u(l0))+303)))
	if aK&1 == 0 {
		goto b
	}
	aL = i(*B(p.Add(a, v(u(l1))+303)))
	if aL != 1 {
		goto b
	}
	aM = *I(p.Add(a, v(u(l1))+264))
	aN = *I(p.Add(a, v(u(l0))+264))
	if aM != aN {
		goto b
	}
	aO = *I(p.Add(a, v(u(l1))+44))
	aP = *I(p.Add(a, v(u(l0))+44))
	if aO != aP {
		goto b
	}
	aQ = i(*B(p.Add(a, v(u(l1))+298)))
	aR = i(*B(p.Add(a, v(u(l0))+298)))
	if aQ != aR {
		goto b
	}
j:
	N = 24
	O = l0 + N
	P = l1 + N
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R == 0 {
		goto l
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if T == 0 {
		goto b
	}
	aW = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 112, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 32, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i) i)(m, U, T, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	if aZ == 0 {
		O = Q
		P = S
		goto k
	}
	b = aW
a:
	return b
b:
	return 0
i:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 302, 1))))
	if aS != 1 {
		goto b
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 302, 1))))
	if aT&1 == 0 {
		goto b
	}
	aU = *I(p.Add(a, v(u(l1))+32))
	aV = *I(p.Add(a, v(u(l0))+32))
	if aU != aV {
		goto b
	}
	goto j
l:
	a1 = *I(p.Add(a, v(u(l0))+248))
	if a1 == 0 {
		goto e
	}
	V = 36
	W = l0 + V
	X = l1 + V
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if Z == 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if ab == 0 {
		goto b
	}
	a2 = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 112, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 32, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i) i)(m, ac, ab, Z)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if a5 == 0 {
		W = Y
		X = aa
		goto m
	}
	b = a2
	goto a
d:
	return 0
e:
	a7 = i(*B(p.Add(a, v(u(l0))+296)))
	if a7 != 0 {
		goto n
	}
	ad = *I(p.Add(a, v(u(l0))+260))
	ae = 1
	if u(ae) < u(ad) {
		goto o
	}
	af = ae
p:
	ag = *I(p.Add(a, v(u(l0))+264))
	ah = 1
	if u(ah) < u(ag) {
		goto q
	}
	ai = ah
r:
	a8 = *I(p.Add(a, v(u(l0))+248))
	c = 0
	a9 = *I(p.Add(a, v(u(l0))+244))
	ba = i(*B(p.Add(a, v(u(l0))+298)))
	aj = l0
	ak = l1
	al = c
s:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if d == 0 {
		b = c
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if e == 0 {
		b = c
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	bd = Fn9471(m, bb, bc)
	a = m.M
	if bd != 0 {
		b = c
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if be != 0 {
		b = c
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if bf != 0 {
		b = c
		goto a
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	if bg != bh {
		b = c
		goto a
	}
	bi = i(*B(p.Add(a, v(u(d))+79)))
	bj = i(*B(p.Add(a, v(u(e))+79)))
	if bi != bj {
		b = c
		goto a
	}
	bk = i(*B(p.Add(a, v(u(d))+78)))
	bl = i(*B(p.Add(a, v(u(e))+78)))
	if bk != bl {
		b = c
		goto a
	}
	ao = *I(p.Add(a, v(u(e))+68))
	if ao == 0 {
		goto t
	}
	bm = *I(p.Add(a, v(u(d))+68))
	if bm != ao {
		b = c
		goto a
	}
t:
	if a8 == 0 {
		goto u
	}
	if a9 != 3 {
		goto v
	}
	bn = *I(p.Add(a, v(u(d))+12))
	k = bn
	l = e + 12
w:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if n == 0 {
		goto x
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if o == 0 {
		b = c
		goto a
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bo != 0 {
		goto f
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if bp != 0 {
		goto f
	}
	bM = *J(p.Add(a, u(n)))
	bN = *J(p.Add(a, u(o)))
	if bM != bN {
		b = c
		goto a
	}
f:
	bq = *I(p.Add(a, u(k)))
	k = bq
	l = ap
	goto w
g:
	bL = *I(p.Add(a, v(u(l1))+292))
	b = base.B2i32(bL != 0)
	goto a
n:
	bK = *I(p.Add(a, v(u(l0))+292))
	if bK != 0 {
		b = 0
		goto a
	}
	goto g
o:
	af = ad
	goto p
q:
	ai = ag
	goto r
y:
	bJ = *I(p.Add(a, v(u(l0))+292))
	if bJ == 0 {
		goto g
	}
	b = c
	goto a
c:
	ax = al + 1
	if ax != af {
		aj = am
		ak = an
		al = ax
		goto s
	}
	goto y
u:
	bU = *J(p.Add(a, v(u(d))+32))
	bV = *J(p.Add(a, v(u(e))+32))
	if bU != bV {
		b = c
		goto a
	}
	bW = *J(p.Add(a, v(u(d))+24))
	bX = *J(p.Add(a, v(u(e))+24))
	if bW != bX {
		b = c
		goto a
	}
	bE = i(*H(p.Add(a, v(u(d))+76)))
	bF = i(*H(p.Add(a, v(u(e))+76)))
	if bE != bF {
		b = c
		goto a
	}
	y = *I(p.Add(a, v(u(d))+60))
	z = *I(p.Add(a, v(u(e))+60))
	if y|z == 0 {
		goto z
	}
	if y == 0 {
		b = c
		goto a
	}
	if z == 0 {
		b = c
		goto a
	}
	bG = Fn9471(m, y, z)
	a = m.M
	if bG != 0 {
		b = c
		goto a
	}
z:
	A = *I(p.Add(a, v(u(d))+64))
	C = *I(p.Add(a, v(u(e))+64))
	if A|C == 0 {
		goto A
	}
	if A == 0 {
		b = c
		goto a
	}
	if C == 0 {
		b = c
		goto a
	}
	bH = Fn9471(m, A, C)
	a = m.M
	if bH != 0 {
		b = c
		goto a
	}
A:
	D = *I(p.Add(a, v(u(d))+52))
	E = *I(p.Add(a, v(u(e))+52))
	if D|E == 0 {
		goto c
	}
	if D == 0 {
		b = c
		goto a
	}
	if E == 0 {
		b = c
		goto a
	}
	bI = Fn9471(m, D, E)
	a = m.M
	if bI != 0 {
		b = c
		goto a
	}
	goto c
h:
	if ba&1 != 0 {
		goto c
	}
	aq = e
	ar = d
	as = ai
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	if av == 0 {
		goto C
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if bt != av {
		b = c
		goto a
	}
C:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	bv = *I(p.Add(a, v(u(g))+48))
	bw = Fn9471(m, bu, bv)
	a = m.M
	if bw != 0 {
		b = c
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if bx != 0 {
		b = c
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if by != 0 {
		b = c
		goto a
	}
	bQ = *J(p.Add(a, v(u(f))+32))
	bR = *J(p.Add(a, v(u(g))+32))
	if bQ != bR {
		b = c
		goto a
	}
	bS = *J(p.Add(a, v(u(f))+24))
	bT = *J(p.Add(a, v(u(g))+24))
	if bS != bT {
		b = c
		goto a
	}
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 2))))
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 2))))
	if bz != bA {
		b = c
		goto a
	}
	q = *I(p.Add(a, v(u(f))+60))
	r = *I(p.Add(a, v(u(g))+60))
	if q|r == 0 {
		goto D
	}
	if q == 0 {
		b = c
		goto a
	}
	if r == 0 {
		b = c
		goto a
	}
	bB = Fn9471(m, q, r)
	a = m.M
	if bB != 0 {
		b = c
		goto a
	}
D:
	s = *I(p.Add(a, v(u(f))+64))
	t = *I(p.Add(a, v(u(g))+64))
	if s|t == 0 {
		goto E
	}
	if s == 0 {
		b = c
		goto a
	}
	if t == 0 {
		b = c
		goto a
	}
	bC = Fn9471(m, s, t)
	a = m.M
	if bC != 0 {
		b = c
		goto a
	}
E:
	w = *I(p.Add(a, v(u(f))+52))
	x = *I(p.Add(a, v(u(g))+52))
	if w|x == 0 {
		goto F
	}
	if w == 0 {
		b = c
		goto a
	}
	if x == 0 {
		b = c
		goto a
	}
	bD = Fn9471(m, w, x)
	a = m.M
	if bD != 0 {
		b = c
		goto a
	}
F:
	aw = as + -1
	if aw != 0 {
		aq = au
		ar = at
		as = aw
		goto B
	}
	goto c
v:
	bO = *J(p.Add(a, v(u(e))+40))
	bP = *J(p.Add(a, v(u(d))+40))
	if bO != bP {
		b = c
		goto a
	}
	goto h
x:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	if bs == 0 {
		goto h
	}
	b = c
	goto a
}
func Fn22716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, Y, aw, ax, c, ay, az, r, Z, aA, s i
	var aa, e, ab, t, aB, aC, aD, ac, g, aE, w, x, aF, aG, y, ad i
	var n, ae, z, af, A, aH, C, D, aI, E, F, ag, aJ, aK, aL, aM i
	var aN, aO, aP, ah, l, aQ, aR, aS, aT, aU, o, d, aV, aW, G, ai i
	var aX, H, aj, f, ak, K, aY, aZ, a0, al, h, a1, L, N, a2, a3 i
	var O, am, q, an, P, ao, Q, a4, R, T, a5, U, V, a6, a7, ap i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W i
	var bn, aq, X, bo, bp, bq j
	_, _, _, _, _, _ = aJ, aM, a8, bb, bh, bl
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = *I(p.Add(a, base.MemoryEA(m, 0, 17821152, 4)))
	at = Fn14662(m, l0, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 24, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 256, 4)))
	if Y == 0 {
		goto f
	}
	aw = m.T0[Y].(func(*base.Module) i)(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
	c = Fn9626(m, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	Z = Fn64572(m, az, 65536, r, r)
	a = m.M
	if Z == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 2
o:
	aA = *I(p.Add(a, u(c)))
	s = 0
	aa = Fn64572(m, aA, 2, s, s)
	a = m.M
	if aa == s {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 10970
p:
	e = 57
q:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 1))))
	if ab == 47 {
		goto g
	}
	if ab == 92 {
		goto g
	}
	e = e + -1
	goto q
c:
	m.G0 = b + 32
	return W
r:
	bl = Fn9629(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	W = ag
	goto c
f:
	if l0 != 0 {
		goto s
	}
	X = 0
t:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aP < 0 {
		goto u
	}
	ah = l1
v:
	l = Fn11138(m, b+4, ah)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	if l2 == 0 {
		goto w
	}
	aR = Fn46326(m, l0, l, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	o = aR
x:
	if o == 0 {
		goto i
	}
	d = Fn9626(m, b+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	ai = Fn64572(m, aW, 65536, G, G)
	a = m.M
	if ai == G {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1
y:
	aX = *I(p.Add(a, u(d)))
	H = 0
	aj = Fn64572(m, aX, 2, H, H)
	a = m.M
	if aj == H {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10971
z:
	f = 57
A:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 1))))
	if ak == 47 {
		goto j
	}
	if ak == 92 {
		goto j
	}
	f = f + -1
	goto A
a:
	return 0
g:
	t = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&567489805287424 == 0 {
		g = t
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 1))))
	if aB != 112 {
		g = t
		goto d
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 1))))
	if aC != 108 {
		g = t
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[16]))), 0, 1))))
	if aD == 95 {
		goto B
	}
	ac = 0
C:
	g = ac
d:
	if g == 0 {
		goto k
	}
	aE = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aE, 512, w, w)
	a = m.M
	if x == w {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	aF = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aF
k:
	aG = *I(p.Add(a, u(c)))
	y = 0
	ad = Fn64572(m, aG, 128, y, y)
	a = m.M
	if ad == y {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 126
D:
	n = 53
E:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[16]))), 0, 1))))
	if ae == 47 {
		goto l
	}
	if ae == 92 {
		goto l
	}
	z = -1
	af = n + z
	if af != z {
		n = af
		goto E
	}
	A = z
F:
	aH = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, aH, 64, C, C)
	a = m.M
	if D == C {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 52 - A
	*I(p.Add(a, u(D))) = A + 507718
G:
	aI = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aI, 256, E, E)
	a = m.M
	if F == E {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 22
	*I(p.Add(a, u(F))) = 239717
H:
	ag = 0
	aJ = Fn9627(m, c, 10970, ag)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto I
	}
	goto r
B:
	ac = 305676
	goto C
I:
	aL = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = Fn9629(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
l:
	A = n
	goto F
s:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = aq&-524545 | 524288
	X = aq
	goto t
i:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bj {
		goto J
	}
	bk = *I(p.Add(a, u(l)))
	Fn9058(m, bk)
	a = m.M
J:
	if l0 == 0 {
		W = o
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8))) = X
	W = o
	goto c
K:
	bh = Fn9629(m, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto i
h:
	bg = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l0 == 0 {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8))) = X
L:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
u:
	ah = aO
	goto v
b:
	bd = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < be {
		goto M
	}
	bf = *I(p.Add(a, u(l)))
	Fn9058(m, bf)
	a = m.M
M:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto h
w:
	aT = Fn46324(m, l0, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	o = aT
	goto x
j:
	K = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&567489805287424 == 0 {
		h = K
		goto e
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 1))))
	if aY != 112 {
		h = K
		goto e
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 1))))
	if aZ != 108 {
		h = K
		goto e
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 1))))
	if a0 == 95 {
		goto N
	}
	al = 0
O:
	h = al
e:
	if h == 0 {
		goto m
	}
	a1 = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, a1, 512, L, L)
	a = m.M
	if N == L {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = h
	a2 = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = a2
m:
	a3 = *I(p.Add(a, u(d)))
	O = 0
	am = Fn64572(m, a3, 128, O, O)
	a = m.M
	if am == O {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 137
P:
	q = 53
Q:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[16]))), 0, 1))))
	if an == 47 {
		goto n
	}
	if an == 92 {
		goto n
	}
	P = -1
	ao = q + P
	if ao != P {
		q = ao
		goto Q
	}
	Q = P
R:
	a4 = *I(p.Add(a, u(d)))
	R = 0
	T = Fn64572(m, a4, 64, R, R)
	a = m.M
	if T == R {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 52 - Q
	*I(p.Add(a, u(T))) = Q + 507718
S:
	a5 = *I(p.Add(a, u(d)))
	U = 0
	V = Fn64572(m, a5, 256, U, U)
	a = m.M
	if V == U {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 22
	*I(p.Add(a, u(V))) = 239717
T:
	a6 = *I(p.Add(a, u(l1)))
	a7 = i(*S(p.Add(a, v(u(l1))+11)))
	if a7 < 0 {
		goto U
	}
	ap = l1
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = ap
	a8 = Fn9627(m, d, 10971, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto W
	}
	goto K
N:
	al = 305676
	goto O
W:
	ba = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = Fn9629(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto b
n:
	Q = q
	goto R
U:
	ap = a6
	goto V
}
func Fn23802(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, af, c, G, ag, ah, H, K, ai, aj, ak, al, am, L, an, ao i
	var N, ap, aq, ar, as, O, at, au, av, aw, ax, l, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, P, a3, a4, a5, n i
	var a6, a7, Q, R, a8, T, a9, ba, o, q, f, U, r, bb, V, bc i
	var W, X, bd, d, be, bf, s, Y, bg, t, Z, bh, w, aa, g, ab i
	var x, ac, y, bi, z, A, bj, C, D, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, ad, e, bu, E, bv, h i
	var bw, bx, by, bz, bA, ae j
	_, _, _, _, _, _, _ = aC, aE, aR, aT, bm, bp, bs
	F = 0
	af = m.G0
	c = af - 112
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ag = *I(p.Add(a, k[17]))
	ah = i(*S(p.Add(a, k[18])))
	if ah < F {
		goto i
	}
	H = 14840032
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, G, H, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		O = F
		goto k
	}
	am = 0
	L = *I(p.Add(a, k[12]))
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17926712, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, 0, 17926723, 1))))
	if ao < am {
		goto l
	}
	N = 17926712
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i) i)(m, L, N, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto n
	}
	O = 1
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = O
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4260, 4)))
	Fn15659(m, c+64, au, 859347, 16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if aw != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+48)) = 859347
	Fn52178(m, 1227, 0, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	h = 1
b:
	m.G0 = c + 112
	return h
e:
	ad = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8964, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(bu+-3) < 2 {
		h = l
		goto b
	}
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = ae
	E = 0
	*I(p.Add(a, v(u(e))+588)) = E
	*B(p.Add(a, v(u(e))+76)) = b(E)
	*I(p.Add(a, v(u(e))+72)) = 1
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = ae
	h = E
	goto b
p:
	bs = Fn9629(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
c:
	Q = *I(p.Add(a, v(u(c))+108))
	if Q == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q<<2)), 11582224, 4)))
	a8 = i(*B(p.Add(a, v(u(l0))+16)))
	if a8 != 1 {
		goto q
	}
	T = *I(p.Add(a, v(u(l0))+4))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1756, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 52, 4)))
	o = 3888
	q = 0
	f = -40
r:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 4)))
	if o < r {
		goto f
	}
	if U+r <= o {
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	V = 2
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+(o-r)<<(uint(V)%32)+q<<(uint(V)%32))), 0, 4)))
	X = bc
s:
	*I(p.Add(a, v(u(c))+16)) = R
	Fn25222(m, T, 1, 3888, X, c+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = Fn9626(m, c+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = 0
	Y = Fn64572(m, bf, 65536, s, s)
	a = m.M
	if Y == s {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 2
t:
	bg = *I(p.Add(a, u(d)))
	t = 0
	Z = Fn64572(m, bg, 2, t, t)
	a = m.M
	if Z == t {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 10069
u:
	bh = *I(p.Add(a, u(d)))
	w = 0
	aa = Fn64572(m, bh, 128, w, w)
	a = m.M
	if aa == w {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 2038
v:
	g = 29
w:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[21]))), 0, 1))))
	if ab == 47 {
		goto g
	}
	if ab == 92 {
		goto g
	}
	x = -1
	ac = g + x
	if ac != x {
		g = ac
		goto w
	}
	y = x
x:
	bi = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, bi, 64, z, z)
	a = m.M
	if A == z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 28 - y
	*I(p.Add(a, u(A))) = y + 511084
y:
	bj = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, bj, 256, C, C)
	a = m.M
	if D == C {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 7
	*I(p.Add(a, u(D))) = 372824
z:
	bk = *I(p.Add(a, v(u(c))+108))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk<<2)), 11582224, 4)))
	*I(p.Add(a, u(c))) = bl
	bm = Fn9627(m, d, 10069, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto A
	}
	goto p
h:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
	goto c
B:
	a5 = i(*S(p.Add(a, v(u(c))+107)))
	if 0 <= a5 {
		goto c
	}
	n = c + 96
	goto h
C:
	a4 = i(*S(p.Add(a, v(u(c))+91)))
	if 0 <= a4 {
		goto c
	}
	n = c + 80
	goto h
n:
	P = 0
	Fn52178(m, 1149, P, P)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto d
i:
	H = ag
	goto j
a:
	return 0
l:
	N = an
	goto m
o:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = l
	ay = *I(p.Add(a, v(u(l0))+20))
	switch ay {
	case 0:
		goto D
	case 1:
	default:
		h = l
		goto b
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 17907328, 4)))
	aQ = i(*S(p.Add(a, base.MemoryEA(m, 0, 17926723, 1))))
	if aQ < aO {
		goto E
	}
	aR = 0
	aS = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = aS
	by = *J(p.Add(a, k[23]))
	*J(p.Add(a, v(u(c))+80)) = by
F:
	aX = i(*B(p.Add(a, v(u(l0))+16)))
	Fn27529(m, aP, c+80, 14840016, c+108, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto G
	}
	goto C
D:
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 17907324, 4)))
	aB = i(*S(p.Add(a, k[18])))
	if aB < az {
		goto H
	}
	aC = 0
	aD = *I(p.Add(a, k[24]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = aD
	bw = *J(p.Add(a, k[17]))
	*J(p.Add(a, v(u(c))+96)) = bw
I:
	aI = i(*B(p.Add(a, v(u(l0))+16)))
	Fn27529(m, aA, c+96, 14840044, c+108, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto J
	}
	goto B
H:
	aE = 0
	aF = *I(p.Add(a, k[17]))
	aG = *I(p.Add(a, k[25]))
	Fn7948(m, c+96, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto I
J:
	aK = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < aL {
		goto K
	}
	aM = *I(p.Add(a, v(u(c))+96))
	aN = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
E:
	aT = 0
	aU = *I(p.Add(a, k[23]))
	aV = *I(p.Add(a, k[26]))
	Fn7948(m, c+80, aU, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto F
G:
	aZ = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < a0 {
		goto L
	}
	a1 = *I(p.Add(a, v(u(c))+80))
	a2 = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
q:
	*I(p.Add(a, v(u(c))+32)) = R
	Fn52178(m, 3888, 0, c+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
M:
	X = 433701
	goto s
f:
	W = f + 4
	if W != 0 {
		q = U + q
		f = W
		goto r
	}
	goto M
g:
	y = g
	goto x
A:
	bo = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = Fn9629(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
}
func Fn25187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, ae, e, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, A, f, at, d, au, n, C, D, E, F, av, s, G, H, K i
	var aw, ax, o, ay, t, az, aA, aB, k, aC, aD, aE, aF, L, N, O i
	var P, aG, aH, aI, aJ, g, aK, c, Q, w, aL, R, aM, x, S, T i
	var V, aN, y, W, aO, aP, aQ, aR, q, aS, z, aT, aU, aV, l, aW i
	var aX, aY, X, Y, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var h i
	var br, Z, bs, aa, bt, bu, bv, ab, ac, ad j
	r = 0
	ae = m.G0
	e = ae - 48
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4))) = r
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if af != 0 {
		goto f
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 188, 4)))
	br = m.T0[ah].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if br == 0 {
		h = r
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	if aj&4 != 0 {
		h = r
		goto b
	}
f:
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 116, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 12 {
		goto g
	}
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 672, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	if aq != 14 {
		goto h
	}
	f = Fn9693(m, 200, A, 9685386)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if f != 0 {
		d = Fn10072(m, f)
		a = m.M
		au = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(au)
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(n)
		*B(p.Add(a, v(u(d))+104)) = b(n)
		*J(p.Add(a, v(u(d))+48)) = 4294967301
		*I(p.Add(a, v(u(d))+44)) = 15078284
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4))) = n
		C = 1
		*I(p.Add(a, v(u(d))+80)) = C
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(C)
		D = 14814388
		*I(p.Add(a, v(u(d))+164)) = D
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = n
		*I(p.Add(a, u(d))) = 9761284
		*I(p.Add(a, v(u(d))+188)) = D
		*I(p.Add(a, v(u(d))+184)) = n
		*I(p.Add(a, v(u(d))+168)) = d + 164
		*I(p.Add(a, v(u(d))+192)) = d + 188
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F != 0 {
		goto i
	}
	P = 0
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if P != aG {
		goto k
	}
	*I(p.Add(a, v(u(l1))+84)) = 7
k:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	switch aH {
	case 0:
		h = 0
		goto b
	case 1:
		goto l
	default:
	}
	h = f
b:
	m.G0 = e + 48
	return h
a:
	return 0
c:
	h = 0
	goto b
g:
	aZ = *I(p.Add(a, v(u(l0))+32))
	switch aZ {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	bi = *I(p.Add(a, v(u(l0))+28))
	ad = 4294967800
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ad
	bj = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 300, 4)))
	*J(p.Add(a, v(u(e))+8)) = ad
	bl = m.T0[bk].(func(*base.Module, i, i, i, i) i)(m, l1, e+8, 2, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto c
	}
d:
	bn = *I(p.Add(a, u(l1)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 616, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+84)) = 7
	h = l1
	goto b
h:
	g = Fn9693(m, 184, A, 9685386)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	Z = 0
	c = Fn12990(m, g)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = Z
	Q = 1
	*I(p.Add(a, v(u(c))+136)) = Q
	*B(p.Add(a, v(u(c))+132)) = b(Q)
	w = 0
	*I(p.Add(a, v(u(c))+128)) = w
	*I(p.Add(a, v(u(c))+112)) = w
	aL = 8
	*B(p.Add(a, v(u(c))+98)) = b(aL)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = Z
	bs = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aa = bs * 21
	if base.I32_wrap_i64(j(v(aa)>>32)) != 0 {
		goto p
	}
	R = base.I32_wrap_i64(aa)
q:
	*I(p.Add(a, v(u(c))+80)) = R
	aM = 8
	*B(p.Add(a, v(u(c))+98)) = b(aM)
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(x)
	*B(p.Add(a, v(u(c))+104)) = b(x)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = x
	S = 1
	*I(p.Add(a, v(u(c))+80)) = S
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(S)
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, u(c))) = 9760504
	*I(p.Add(a, v(u(c))+168)) = c + 164
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if V == 0 {
		goto r
	}
	aN = m.G1
	y = V
	W = T
s:
	aO = Fn25187(m, l0, y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 84, 4)))
	if aQ != 7 {
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aN+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = *I(p.Add(a, v(u(q))+4))
	if u(aS-z) < 8 {
		goto t
	}
	*I(p.Add(a, v(u(q))+4)) = z + 8
	l = z
u:
	if l != 0 {
		goto v
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = 0
w:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if Y != 0 {
		y = Y
		W = X
		goto s
	}
r:
	*I(p.Add(a, v(u(l1))+84)) = 7
	h = g
	goto b
i:
	av = m.G1
	s = F
	G = E
	H = 0
x:
	K = Fn25187(m, l0, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	t = *I(p.Add(a, v(u(o))+4))
	if u(ay-t) < 8 {
		goto y
	}
	*I(p.Add(a, v(u(o))+4)) = t + 8
	k = t
z:
	if k != 0 {
		goto A
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = 0
e:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 84, 4)))
	L = H + base.B2i32(aF == 7)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O != 0 {
		s = O
		G = N
		H = L
		goto x
	}
	P = L
	goto j
y:
	az = Fn52150(m, o, 8)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		k = az
		goto z
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = K
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	*I(p.Add(a, v(u(f))+168)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = k
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	*I(p.Add(a, v(u(f))+172)) = aE + 1
	goto e
l:
	aI = *I(p.Add(a, v(u(f))+164))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	h = aJ
	goto b
p:
	R = -1
	goto q
t:
	aT = Fn52150(m, q, 8)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		l = aT
		goto u
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = aO
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	*I(p.Add(a, v(u(g))+168)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = l
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	*I(p.Add(a, v(u(g))+172)) = aY + 1
	goto w
n:
	bd = *I(p.Add(a, v(u(l0))+28))
	ac = 4294967796
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ac
	be = *I(p.Add(a, u(l1)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 300, 4)))
	*J(p.Add(a, v(u(e))+24)) = ac
	bg = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, l1, e+24, 2, bd)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto c
	}
	goto d
m:
	a0 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = a0
	a1 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(e))+40)) = a1
	a2 = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 188, 4)))
	bt = m.T0[a3].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+4))
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 48, 8)))
	if bt&2305843009213693951 == bu {
		goto B
	}
	a6 = *I(p.Add(a, u(l1)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 188, 4)))
	bv = m.T0[a7].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if base.B2i32(bv&-2305843009213693953 == 0) == 0 {
		goto c
	}
B:
	ab = 4294967792
	*J(p.Add(a, v(u(e))+32)) = ab
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 300, 4)))
	*J(p.Add(a, v(u(e))+16)) = ab
	bb = m.T0[ba].(func(*base.Module, i, i, i, i) i)(m, l1, e+16, 2, e+40)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn25258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, e, f, aq, o, ar, as, y, L, at, q, au, av, aw, ax, r i
	var ay, az, aA, aB, aC, aD, aE, aF, k, N, aG, O, P, l, aH, Q i
	var aI, R, z, S, T, A, U, c, aJ, C, V, aK, aL, aM, aN, aO i
	var aP, W, aQ, h, s, t, n, aR, aS, aT, aU, w, aV, aW, aX, aY i
	var aZ, X, Y, a0 i
	var Z, a1, E, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb j
	var bc, bd, be, bf, F, bg, aa, bh, bi, x, ab, ac, ad, G, g, bj d
	var H, ae, af, ag, bk, ah, ai, aj, bl, K, ak, bm, bn, bo, al, bp d
	var bq, br, am, an, bs, ao, bt, bu, bv d
	_, _ = aH, aN
	ap = m.G0
	e = ap - 128
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = 0
	aq = m.G1
	o = aq + 384
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 1024, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 1168, 4)))
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4))) = L
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = Z
	*J(p.Add(a, v(u(e))+24)) = Z
	*B(p.Add(a, v(u(e))+20)) = b(base.B2i32(y != L))
	*I(p.Add(a, v(u(e))+16)) = l1
	*I(p.Add(a, v(u(e))+12)) = e + 24
	*I(p.Add(a, v(u(e))+8)) = e + 52
	Fn25259(m, f, e+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(e))+52))
	if q != 0 {
		goto f
	}
	k = l1
c:
	if y != 0 {
		goto g
	}
	N = k
h:
	aG = *I(p.Add(a, v(u(e))+28))
	X = aG
	Y = N
i:
	if -1 < X {
		goto j
	}
	a0 = *I(p.Add(a, v(u(e))+32))
	Fn9058(m, a0)
	a = m.M
j:
	m.G0 = e + 128
	return Y
b:
	aX = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if -1 < aY {
		goto k
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	Fn9058(m, aZ)
	a = m.M
k:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	return 0
g:
	O = *I(p.Add(a, v(u(e))+32))
	P = e + 32
	l = *I(p.Add(a, v(u(e))+28))
	aH = base.B2i32(l < 0)
	if l < 0 {
		goto l
	}
	Q = P
m:
	aI = *I(p.Add(a, v(u(e))+36))
	if l < 0 {
		goto n
	}
	R = l
o:
	z = l
	S = O
	T = Q + R<<2
p:
	A = T + -4
	if z < 0 {
		goto q
	}
	U = P
r:
	if u(U) <= u(A) {
		goto s
	}
	X = z
	Y = k
	goto i
f:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if au == 21 {
		N = q
		goto h
	}
	if y == 0 {
		r = q
		goto t
	}
	av = *I(p.Add(a, u(o)))
	Fn18667(m, av, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(e))+52))
	r = ax
t:
	bc = *D(p.Add(a, v(u(l1))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = bc
	bd = *D(p.Add(a, v(u(l1))+64))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8))) = bd
	be = *D(p.Add(a, v(u(l1))+72))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8))) = be
	bf = *D(p.Add(a, v(u(l1))+80))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8))) = bf
	a1 = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(f))+40)) = a1
	ay = i(*B(p.Add(a, v(u(l1))+1)))
	*B(p.Add(a, v(u(f))+1)) = b(ay)
	az = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(f))+4)) = az
	aA = i(*B(p.Add(a, v(u(f))+2)))
	aB = i(*B(p.Add(a, v(u(l1))+2)))
	aC = aA&253 | aB&2
	*B(p.Add(a, v(u(f))+2)) = b(aC)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	switch aD + -29 {
	case 0, 1, 4, 5, 9, 15, 16:
	default:
		k = f
		goto c
	case 6:
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4))) = l1
	k = f
	goto c
u:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = l1
	k = f
	goto c
l:
	Q = O
	goto m
n:
	R = aI
	goto o
s:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch aJ + -29 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 9:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	}
a:
	aV = *I(p.Add(a, v(u(e))+32))
	aW = *I(p.Add(a, v(u(e))+28))
	z = aW
	S = aV
	T = A
	goto p
q:
	U = S
	goto r
A:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = ao
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = bt
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = bu
	bv = *D(p.Add(a, v(u(w))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(ao, d(0.1)), bv)
	goto a
z:
	aT = *I(p.Add(a, u(o)))
	Fn18667(m, aT, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*D(p.Add(a, v(u(c))+64)) = an
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = bs
	*D(p.Add(a, v(u(c))+88)) = an
	*D(p.Add(a, v(u(c))+16)) = am
	aR = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, v(u(c))+4)) = aR
	aS = i(*B(p.Add(a, v(u(n))+1)))
	*B(p.Add(a, v(u(c))+1)) = b(aS)
	goto a
C:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = al
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = bp
	bq = *D(p.Add(a, v(u(t))+72))
	*D(p.Add(a, v(u(c))+72)) = bq
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	br = *D(p.Add(a, v(u(t))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(al, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(a9&(ba^-1)))), d(0.1))), br)
	goto a
B:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = ak
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = bm
	bn = *D(p.Add(a, v(u(s))+72))
	*D(p.Add(a, v(u(c))+72)) = bn
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	bo = *D(p.Add(a, v(u(s))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(ak, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(a7&(a8^-1)))), d(0.1))), bo)
	goto a
x:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if base.F64_ge(x, d(0)) == 0 {
		G = d(-1)
		goto d
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	ab = base.F64_convert_i64_u(a3)
	if base.F64_le(x, ab) != 0 {
		G = d(0)
		goto d
	}
	a4 = *J(p.Add(a, v(u(c))+104))
	ac = base.F64_convert_i64_u(a4)
	if base.F64_gt(x, ac) != 0 {
		goto D
	}
	ad = x
E:
	G = base.F64_sub(ad, ab)
d:
	*D(p.Add(a, v(u(c))+56)) = G
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8)))
	if base.F64_lt(g, d(0)) == 0 {
		goto F
	}
	bj = *D(p.Add(a, v(u(h))+64))
	*D(p.Add(a, v(u(c))+64)) = bj
	K = d(-1e+12)
e:
	*D(p.Add(a, v(u(c))+72)) = K
	goto a
w:
	Fn18662(m, l0, c, d(-1))
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto a
v:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = F
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = bg
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = E
	aa = base.F64_mul(F, d(0.1))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = aa
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = aa
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	aK = *I(p.Add(a, u(o)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = F
	*I(p.Add(a, v(u(e))+88)) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = e + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4))) = e + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = 0
	*I(p.Add(a, v(u(e))+120)) = 7831
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 300, 4)))
	a2 = *J(p.Add(a, v(u(e))+120))
	*J(p.Add(a, u(e))) = a2
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, V, e, 2, e+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	bh = *D(p.Add(a, v(u(C))+64))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if aP != 0 {
		goto G
	}
	W = e + 56
H:
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(bh, bi)
	goto a
G:
	W = e + 72
	goto H
D:
	ad = ac
	goto E
F:
	H = *D(p.Add(a, v(u(h))+56))
	if base.F64_lt(H, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = g
		K = g
		goto e
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	ae = base.F64_div(base.F64_convert_i64_u(a5), H)
	af = d(1)
	if base.F64_lt(ae, af) != 0 {
		goto I
	}
	ag = af
J:
	bk = *D(p.Add(a, v(u(h))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(ag, base.F64_sub(bk, g)), g)
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	ah = base.F64_div(base.F64_convert_i64_u(a6), H)
	ai = d(1)
	if base.F64_lt(ah, ai) != 0 {
		goto K
	}
	aj = ai
L:
	bl = *D(p.Add(a, v(u(h))+64))
	K = base.F64_add(base.F64_mul(aj, base.F64_sub(bl, g)), g)
	goto e
I:
	ag = ae
	goto J
K:
	aj = ah
	goto L
}
func Fn25665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, ak, b, al, am, G, an, ao, ap, H, aq, c, s, ar, as, at i
	var au, av, aw, l, K, ax, ay, L, n, az, aA, aB, aC, aD, t, aE i
	var aF, aG, N, aH, aI, aJ, aK, aL, aM, aN, aO, aP, O, aQ, w, aR i
	var P, aS, aT, aU, aV, Q, aW, aX, aY, d, R, S, aZ, a0, a1, T i
	var a2, x, U, a3, V, W, X, Y, a4, a5, a6, Z, g, aa, ab, ac i
	var a7, o, y, h, z, ad, A, a8, ae, a9, ba, af, C, q, k, ag i
	var bb, bc, bd, be, D, E, ah, ai, bf, bg, aj, e, f i
	var r, bh, bi, bj, bk, bl, bm j
	F = 0
	ak = m.G0
	b = ak - 48
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = r
	*I(p.Add(a, v(u(b))+12)) = 4096
	*I(p.Add(a, v(u(b))+8)) = F
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = Fn20626(m, al, am, 1, 256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = *I(p.Add(a, v(u(l1))+4))
	ap = *I(p.Add(a, v(u(l0))+4))
	H = Fn20626(m, ao, ap, 0, 512)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	c = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if s == -2 {
		l = F
		goto h
	}
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+s<<2)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 60, 4)))
	l = aw
h:
	K = -1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if i(j(K<<(uint(ax)%32))^j(ay)) != K {
		L = 16
		goto i
	}
	*I(p.Add(a, v(u(b))+8)) = 128
	L = 144
i:
	n = *I(p.Add(a, v(u(c))+4))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 612, 1))))
	if az != 0 {
		goto j
	}
	aA = *I(p.Add(a, v(u(c))+12))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 56, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = aB
j:
	aC = *I(p.Add(a, v(u(l1))+76))
	if n == aC {
		goto f
	}
	if G|H != 1 {
		goto a
	}
	if u(l2) < u(n) {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aD == 2 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+28))
	if t == -2 {
		goto g
	}
	if t == n {
		goto g
	}
	aE = *I(p.Add(a, v(u(l1))+16))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+t<<2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 112, 4)))
	if aG == 0 {
		goto a
	}
g:
	N = *I(p.Add(a, v(u(c))+36))
	if N == -2 {
		goto k
	}
	aH = *I(p.Add(a, v(u(l1))+16))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+N<<2)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 112, 4)))
	if aJ == 0 {
		goto a
	}
k:
	aK = *I(p.Add(a, v(u(c))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 220, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 120, 4)))
	if aM == 0 {
		goto l
	}
	bh = *J(p.Add(a, v(u(l0))+88))
	if bh != 0 {
		goto a
	}
l:
	switch l + -2 {
	case 0:
		goto a
	case 1:
		goto m
	case 2, 3:
		goto n
	default:
	}
d:
	aT = m.G1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+384)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 1024, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 932, 4)))
	if Q != 0 {
		goto o
	}
	if l != 3 {
		goto e
	}
p:
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 28, 4)))
	if aY != -2 {
		goto a
	}
e:
	d = *I(p.Add(a, u(l0)))
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
	bj = *J(p.Add(a, v(u(l1))+120))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8)))
	if bi&bj&(bk^-1) != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(d))+116))
	if 10 < u(R) {
		goto a
	}
	S = i(1) << (uint(R) % 32)
	if S&30 != 0 {
		goto q
	}
	if S&1248 == 0 {
		goto a
	}
	if G == 0 {
		goto a
	}
	aZ = i(*B(p.Add(a, v(u(l1))+612)))
	if aZ != 0 {
		goto f
	}
	e = 1
	f = 112
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = e
f:
	m.G0 = b + 48
	return
c:
	return
a:
	g = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if ab == -2 {
		goto r
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	a7 = *I(p.Add(a, v(u(g))+4))
	y = a7
	z = ab
	o = y
	h = z
s:
	if o <= h {
		goto t
	}
	ad = o
	A = ac + -4 + o<<2
u:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 112, 4))) = 0
	ae = ad + -1
	if h < ae {
		ad = ae
		A = A + -4
		goto u
	}
t:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac+h<<2)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 36, 4)))
	if af != -2 {
		y = h
		z = af
		o = y
		h = z
		goto s
	}
	e = 0
	f = 112
	goto b
n:
	if s == n {
		goto a
	}
	goto d
m:
	aN = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+384)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 1024, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 932, 4)))
	if O != 0 {
		goto v
	}
w:
	w = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	P = *I(p.Add(a, v(u(w))+4))
	if aR != P {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aS == P {
		goto d
	}
	goto a
v:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if aQ != 0 {
		goto d
	}
	goto w
o:
	if l != 3 {
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	if aW != 0 {
		goto e
	}
	goto p
q:
	if H == 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(l0))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 432, 4)))
	if a1 == 1 {
		goto a
	}
	T = *I(p.Add(a, v(u(d))+44))
	if T == 0 {
		goto x
	}
	a2 = *I(p.Add(a, v(u(d))+72))
	x = a2
	U = T
y:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if a3 != 0 {
		goto a
	}
	V = U + -1
	if V != 0 {
		x = x + 4
		U = V
		goto y
	}
x:
	W = *I(p.Add(a, v(u(d))+8))
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 104, 8)))
	X = *I(p.Add(a, v(u(d))+52))
	if j(v(bl)>>(uint(base.I64_extend_i32_u(X))%64))&1 == 0 {
		goto z
	}
	*I(p.Add(a, v(u(b))+8)) = L
z:
	Y = *I(p.Add(a, v(u(W))+4))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 104, 4)))
	bm = m.T0[a5].(func(*base.Module, i, i, i, i, i, i, i) j)(m, Y, X, 10, 20, b+12, b+8, b+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if bm == -1 {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+8))
	if Z&68 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 2
	e = Z
	f = 128
	goto b
r:
	C = 0
	q = 112
	k = *I(p.Add(a, v(u(g))+20))
	if k == -2 {
		e = C
		f = q
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ag+k<<2)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 60, 4)))
	if be != 3 {
		e = C
		f = q
		goto b
	}
	D = *I(p.Add(a, v(u(g))+4))
	if D <= k {
		e = C
		f = q
		goto b
	}
	E = D<<2 + ag + -4
	ah = D
A:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 20, 4)))
	if bg != k {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 112, 4))) = 0
B:
	aj = ah + -1
	if k < aj {
		E = E + -4
		ah = aj
		goto A
	}
	e = 0
	f = q
	goto b
}
func Fn25859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, e, ah, l, ai, R, S, aj, ak, T, z, al, am, t, an, A i
	var ao, ap, aq, o, ar, as, at, U, C, au, V, w, av, E, aw, ax i
	var ay, c, az, r, aA, aB, W, F, X, aC, aD, G, aE, n, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, x, aR, K, aS, aT, aU i
	var f, q, s, aV, aW, y, aX, L, aY, aZ, a0, g, Y, a1 i
	var N, a2, O, P, Z, Q, a3, a4, a5, aa, a6, k, a7, a8, a9, ba j
	var ab j
	var ac, ad, bb, bc, bd, ae, af, be d
	_ = aP
	ag = m.G0
	e = ag - 96
	m.G0 = e
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8)))
	if N == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l))+36))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	if a2&N != N {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = 14814388
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = R
	S = *I(p.Add(a, v(u(l))+64))
	*I(p.Add(a, v(u(e))+48)) = e + 44
	if S == R {
		goto c
	}
	aj = *I(p.Add(a, v(u(l))+60))
	ak = m.G1
	T = S << 2
	z = aj
d:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	A = *I(p.Add(a, v(u(t))+4))
	if u(an-A) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(t))+4)) = A + 8
	o = A
f:
	if o != 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(e))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 0
h:
	U = T + -4
	if U != 0 {
		T = U
		z = z + 4
		goto d
	}
c:
	C = Fn25244(m, e+44)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	E = *I(p.Add(a, v(u(w))+4))
	if u(av-E) < 136 {
		goto i
	}
	*I(p.Add(a, v(u(w))+4)) = E + 136
	c = E
j:
	if c != 0 {
		goto k
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	F = az & -3
l:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(X)
	*I(p.Add(a, v(u(c))+100)) = C
	*I(p.Add(a, v(u(c))+96)) = V
	aC = 29
	*B(p.Add(a, u(c))) = b(aC)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	G = 2
	aE = aD&G | F
	*B(p.Add(a, v(u(c))+2)) = b(aE)
	n = *I(p.Add(a, u(l3)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = ac
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*D(p.Add(a, v(u(c))+64)) = ad
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = bb
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = bc
	a3 = *J(p.Add(a, v(u(n))+40))
	*J(p.Add(a, v(u(c))+40)) = a3
	aF = i(*B(p.Add(a, v(u(n))+1)))
	*B(p.Add(a, v(u(c))+1)) = b(aF)
	aG = *I(p.Add(a, v(u(n))+4))
	*I(p.Add(a, v(u(c))+4)) = aG
	aH = i(*B(p.Add(a, v(u(n))+2)))
	aI = aH&G | F
	*B(p.Add(a, v(u(c))+2)) = b(aI)
	aJ = *I(p.Add(a, u(l3)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 8)))
	*J(p.Add(a, v(u(c))+24)) = a4
	aK = *I(p.Add(a, u(l3)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = a5
	aL = *I(p.Add(a, u(l2)))
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = base.F64_mul(ac, bd)
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = aa
	*J(p.Add(a, v(u(e))+16)) = aa
	aM = *I(p.Add(a, u(l3)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 56, 8)))
	af = base.F64_mul(ae, d(0.1))
	*D(p.Add(a, v(u(e))+24)) = af
	*D(p.Add(a, v(u(e))+8)) = af
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4))) = e + 8
	*I(p.Add(a, v(u(e))+56)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = e + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4))) = X
	*I(p.Add(a, v(u(e))+88)) = 7831
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 300, 4)))
	a6 = *J(p.Add(a, v(u(e))+88))
	*J(p.Add(a, u(e))) = a6
	aP = m.T0[aO].(func(*base.Module, i, i, i, i) i)(m, C, e, G, e+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	be = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(ad, be)
	x = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	K = *I(p.Add(a, v(u(x))+4))
	if u(aR-K) < 176 {
		goto m
	}
	*I(p.Add(a, v(u(x))+4)) = K + 176
	f = K
n:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4))) = q
	k = 0
	*J(p.Add(a, v(u(f))+92)) = k
	*I(p.Add(a, v(u(f))+84)) = q
	*J(p.Add(a, v(u(f))+76)) = k
	*I(p.Add(a, v(u(f))+68)) = q
	*J(p.Add(a, v(u(f))+60)) = k
	*I(p.Add(a, v(u(f))+52)) = q
	*J(p.Add(a, v(u(f))+44)) = k
	s = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+113)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f+144)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f+136)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8))) = k
	*I(p.Add(a, v(u(f))+104)) = s
	*I(p.Add(a, v(u(f))+88)) = s
	*I(p.Add(a, v(u(f))+72)) = s
	*I(p.Add(a, v(u(f))+56)) = s
	*I(p.Add(a, v(u(f))+40)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4))) = q
	aV = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(f))+160)) = aV
	*J(p.Add(a, v(u(f))+164)) = k
	aW = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(f))) = aW
	a7 = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, v(u(f))+8)) = a7
	a8 = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(f))+16)) = a8
	a9 = *J(p.Add(a, v(u(l))+32))
	*J(p.Add(a, v(u(f))+32)) = a9
	y = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	L = *I(p.Add(a, v(u(y))+4))
	if u(aX-L) < 56 {
		goto o
	}
	*I(p.Add(a, v(u(y))+4)) = L + 56
	g = L
p:
	if g == 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 4607182418800017408
	*I(p.Add(a, u(g))) = f
	Y = *I(p.Add(a, u(l2)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = a1
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 8))) = 4294967295
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 8))) = ab
	*J(p.Add(a, v(u(g))+28)) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4))) = 0
	*J(p.Add(a, v(u(g))+20)) = ba
q:
	*I(p.Add(a, u(l2))) = g
	*I(p.Add(a, u(l3))) = c
b:
	m.G0 = e + 96
	return
e:
	ao = Fn52150(m, t, 8)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		o = ao
		goto f
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = al
	as = *I(p.Add(a, v(u(e))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = o
	*I(p.Add(a, v(u(e))+48)) = o
	at = *I(p.Add(a, v(u(e))+52))
	*I(p.Add(a, v(u(e))+52)) = at + 1
	goto h
i:
	aw = Fn52150(m, w, 136)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		c = aw
		goto j
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = r
	O = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = O
	P = 0
	*J(p.Add(a, v(u(c))+80)) = P
	*J(p.Add(a, v(u(c))+72)) = O
	*J(p.Add(a, v(u(c))+64)) = O
	Z = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = Z
	*I(p.Add(a, v(u(c))+48)) = r
	*J(p.Add(a, v(u(c))+40)) = P
	Q = 1
	*J(p.Add(a, v(u(c))+32)) = Q
	*J(p.Add(a, v(u(c))+24)) = Q
	*J(p.Add(a, v(u(c))+16)) = Z
	*J(p.Add(a, v(u(c))+4)) = P
	aA = 255
	*B(p.Add(a, v(u(c))+3)) = b(aA)
	*I(p.Add(a, v(u(c))+104)) = r
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(r)
	aB = i(*B(p.Add(a, v(u(c))+2)))
	W = aB & -4
	*B(p.Add(a, v(u(c))+2)) = b(W)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = Q
	F = W
	goto l
m:
	aS = Fn52150(m, x, 176)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		f = aS
		goto n
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aY = Fn52150(m, y, 56)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		g = aY
		goto p
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aq, c, L, X, ar, Y, as, d, Z, at, o, aa, au, av, N i
	var ab, z, aw, ax, ay, l, az, n, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, A, ac, O, w, C, aK, aL, e, D, aM, P, aN, aO, q i
	var E, aP, Q, R, aQ, aR, x, aS, aT, ad, aU, aV, aW, aX, aY, aZ i
	var a0, S, ae, T, r, F, af, t, g, ag, a1, a2, a3, a4, a5, f i
	var a6, ah, a7, a8, ai, a9, ba, bb, bc, bd, be, bf, aj, ak, bg, U i
	var bh, y, al, bi, am, an, bj, bk, V, G, bl, bm, bn, ao, bo, bp i
	var bq, br, bs, bt, bu, W, s i
	var ap, bv j
	_, _, _, _, _ = aD, aV, aW, ba, bb
	K = 0
	aq = m.G0
	c = aq - 16
	m.G0 = c
	if l0 == K {
		d = K
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	if L != 0 {
		Y = L
		goto i
	}
	X = Fn28607(m, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+896)) = X
	Y = X
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 4)))
	d = as
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if Z == 0 {
		o = K
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	o = at
j:
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aa
	au = Fn28608(m, l0, aa, c+7, c+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 1 {
		s = 1
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4))) = N
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if N != -1 {
		goto k
	}
	if ab&1 == 0 {
		goto l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if z == 0 {
		goto m
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn52152(m, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(z))+4))
	Fn9058(m, ax)
	a = m.M
	Fn9058(m, z)
	a = m.M
m:
	*I(p.Add(a, u(d))) = 0
l:
	ay = 1
	*B(p.Add(a, v(u(o))+16)) = b(ay)
	s = 0
b:
	m.G0 = c + 16
	return s
a:
	return 0
k:
	if ab&1 == 0 {
		goto e
	}
	l = Fn52206(m, 24, 48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	n = Fn52206(m, 40, 48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = n
	if n != 0 {
		goto o
	}
n:
	*I(p.Add(a, v(u(l0))+80)) = 2008
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	aD = Fn9465(m, l0+85, aC)
	a = m.M
	aE = 0
	aF = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aF)
	aG = *I(p.Add(a, k[28]))
	*I(p.Add(a, v(u(l0))+597)) = aG
	aH = 1
	*B(p.Add(a, v(u(o))+16)) = b(aH)
	if l == aE {
		goto p
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn52152(m, aI)
	a = m.M
	aJ = *I(p.Add(a, v(u(l))+4))
	Fn9058(m, aJ)
	a = m.M
	Fn9058(m, l)
	a = m.M
p:
	s = aB
	goto b
e:
	O = l2 << 2
	w = N
q:
	C = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+8)) = C
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aK == 0 {
		goto r
	}
	aL = i(*B(p.Add(a, v(u(c))+7)))
	if aL&1 == 0 {
		goto s
	}
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = bv + 1
	D = *I(p.Add(a, v(u(e))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	P = *I(p.Add(a, v(u(D))+4))
	if u(aM-P) < 16 {
		goto t
	}
	*I(p.Add(a, v(u(D))+4)) = P + 16
	q = P
u:
	if q == 0 {
		goto v
	}
	E = *I(p.Add(a, v(u(e))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Q = *I(p.Add(a, v(u(E))+4))
	R = (O + 11 + w) & -8
	if u(aP-Q) < u(R) {
		goto w
	}
	*I(p.Add(a, v(u(E))+4)) = Q + R
	x = Q
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = x
	if x != 0 {
		goto y
	}
v:
	if e == 0 {
		goto z
	}
	aS = *I(p.Add(a, v(u(e))+4))
	Fn52152(m, aS)
	a = m.M
	aT = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, aT)
	a = m.M
	Fn9058(m, e)
	a = m.M
z:
	*I(p.Add(a, v(u(l0))+80)) = 2008
	ad = 0
	*I(p.Add(a, u(d))) = ad
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	aV = Fn9465(m, l0+85, aU)
	a = m.M
	aW = 0
	aX = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aX)
	aY = *I(p.Add(a, k[28]))
	*I(p.Add(a, v(u(l0))+597)) = aY
	aZ = 1
	*B(p.Add(a, v(u(o))+16)) = b(aZ)
	s = ad
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8))) = 35184372097024
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 8))) = ap
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 1))) = b(A)
	ac = 18399584
	*I(p.Add(a, v(u(n))+8)) = ac
	*I(p.Add(a, v(u(n))+4)) = ac
	*I(p.Add(a, u(n))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4))) = A
	*I(p.Add(a, v(u(n))+32)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = l2
	*J(p.Add(a, v(u(l))+8)) = ap
	*B(p.Add(a, v(u(o))+16)) = b(A)
	goto e
f:
	*I(p.Add(a, u(d))) = W
	s = W
	goto b
s:
	ao = 0
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4))) = ao
	if u(w) < 2 {
		goto g
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 699, 1))))
	if bp&1 == 0 {
		goto A
	}
	Fn28604(m, l0, w)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	bt = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(l3))) = bt
	bu = 1
	*B(p.Add(a, v(u(o))+16)) = b(bu)
	W = ao
	goto f
B:
	G = *I(p.Add(a, u(d)))
	if G == 0 {
		goto C
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Fn52152(m, bl)
	a = m.M
	bm = *I(p.Add(a, v(u(G))+4))
	Fn9058(m, bm)
	a = m.M
	Fn9058(m, G)
	a = m.M
C:
	bn = 1
	*B(p.Add(a, v(u(o))+16)) = b(bn)
	W = 0
	goto f
t:
	aN = Fn52150(m, D, 16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = aN
	goto u
y:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = q
	*I(p.Add(a, v(u(d))+4)) = q
	S = x + O + 4
	if l2 == 0 {
		am = x
		an = S
		goto D
	}
	ae = S + w + -1
	T = 0
	r = S
	F = l1 + 32
	af = l2
E:
	t = c + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 250 < u(ag) {
		goto F
	}
	*I(p.Add(a, u(t))) = g + 1
	a1 = i(*B(p.Add(a, u(g))))
	f = a1
c:
	a6 = *I(p.Add(a, v(u(q))+4))
	ah = a6 + T
	if f != -1 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 0
	y = r
d:
	al = af + -1
	if al != 0 {
		T = T + 4
		r = y
		F = F + 84
		af = al
		goto E
	}
	bi = *I(p.Add(a, v(u(q))+4))
	am = bi
	an = y
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(am+O)), 0, 4))) = an
	bj = Fn28608(m, l0, 0, c+7, c+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 1 {
		s = 1
		goto b
	}
	V = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l0))+684)) = V
	if V != -1 {
		w = V
		goto q
	}
	goto B
w:
	aQ = Fn52150(m, E, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = aQ
	goto x
F:
	switch ag + -251 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	*I(p.Add(a, u(t))) = g + 9
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 4)))
	f = a5
	goto c
J:
	*I(p.Add(a, u(t))) = g + 4
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	f = a3 | a4<<16
	goto c
I:
	*I(p.Add(a, u(t))) = g + 3
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	f = a2
	goto c
H:
	*I(p.Add(a, u(t))) = g + 1
	f = -1
	goto c
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = r
	if u(ae) < u(r) {
		goto K
	}
	if u(f) <= u(ae-r) {
		goto L
	}
K:
	if e == 0 {
		goto M
	}
	a7 = *I(p.Add(a, v(u(e))+4))
	Fn52152(m, a7)
	a = m.M
	a8 = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, a8)
	a = m.M
	Fn9058(m, e)
	a = m.M
M:
	*I(p.Add(a, v(u(l0))+80)) = 2027
	ai = 0
	*I(p.Add(a, u(d))) = ai
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 14841932, 4)))
	ba = Fn9465(m, l0+85, a9)
	a = m.M
	bb = 0
	bc = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(bc)
	bd = *I(p.Add(a, k[28]))
	*I(p.Add(a, v(u(l0))+597)) = bd
	be = 1
	*B(p.Add(a, v(u(o))+16)) = b(be)
	s = ai
	goto b
L:
	if f == 0 {
		goto N
	}
	bf = *I(p.Add(a, v(u(c))+8))
	base.MemoryCopy(m, r, bf, f)
N:
	aj = r + f
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(ak)
	bg = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = bg + f
	U = aj + 1
	if l1 == ak {
		y = U
		goto d
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if u(f) <= u(bh) {
		y = U
		goto d
	}
	*I(p.Add(a, u(F))) = f
	y = U
	goto d
A:
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = br
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = bs
	goto g
}
func Fn31253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var au, c, av, aw, ax, ay, az, aA, O, aB, s, t, w, P, aC, x i
	var y, z, Q, R, aD, aE, A, S, e, C, T, U, V, g, D, aF i
	var aG, aH, aI, E, W, X, aJ, aK, aL, Y, F, aM, Z, aN, aa, aO i
	var ab, ac, G, aP, aQ, aR, aS, n, aT, aU, aV, aW, aX, aY, aZ, ad i
	var f, K, ae, af, ag, a0, a1, k, a2, a3, L, ah, ai, a4, a5, a6 i
	var aj, N, a7, ak, a8, al, a9, am, ba, bb, bc, bd, be, bf, bg, bh i
	var o, an, bi, q, bj, bk, bl, bm, l, bn, bo, bp, bq, d, br, ao i
	var bs, bt, bu, bv, bw, r, bx, ap, by, aq, bz, bA, ar, bB, bC, as i
	var bD i
	var at, bE, bF j
	_, _ = br, bu
	au = m.G0
	c = au - 416
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if av != 1 {
		goto f
	}
	aw = *I(p.Add(a, v(u(l2))+80))
	ax = *I(p.Add(a, v(u(l2))+84))
	if u(aw+1) < u(ax) {
		goto b
	}
f:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ay != 1 {
		goto g
	}
	az = *I(p.Add(a, v(u(l5))+80))
	aA = *I(p.Add(a, v(u(l5))+84))
	if u(az+1) < u(aA) {
		goto b
	}
g:
	O = *I(p.Add(a, v(u(l2))+16))
	if -1 < O {
		goto h
	}
	s = l1 + 4
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	*I(p.Add(a, v(u(c))+408)) = t
	P = *I(p.Add(a, v(u(l5))+16))
	if -1 < P {
		goto j
	}
	x = l4 + 4
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = z
	*I(p.Add(a, v(u(c))+400)) = y
	Q = *I(p.Add(a, u(l5)))
	R = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aE
	A = 0
	*I(p.Add(a, v(u(c))+388)) = A
	*I(p.Add(a, v(u(c))+384)) = A
	*I(p.Add(a, v(u(c))+380)) = A
	S = c + 408
	e = c + 388
	C = c + 384
	T = c + 380
	U = c + 396
	V = c + 392
	g = 24
	D = l5 + g
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aG = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aF + aG*g
	aH = *I(p.Add(a, u(S)))
	aI = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aH + aI*g + g
	E = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = E + g
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = E
	W = E
l:
	X = *I(p.Add(a, u(e)))
	aJ = *I(p.Add(a, u(T)))
	if X == aJ {
		Y = W
		goto m
	}
	aK = Fn30875(m, R, X, l2+g, D, l9)
	a = m.M
	if aK != 0 {
		goto n
	}
	aL = *I(p.Add(a, u(C)))
	Y = aL
m:
	*I(p.Add(a, u(e))) = Y
	aa = 1
	*B(p.Add(a, v(u(c))+376)) = b(aa)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = t
	aO = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aO
	Fn29670(m, c+364, aa)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ab
	ac = 24
	*I(p.Add(a, v(u(c))+384)) = ab + ac
	G = l2 + ac
	Fn29670(m, c+364, 1)
	a = m.M
o:
	aP = *I(p.Add(a, v(u(c))+384))
	aQ = *I(p.Add(a, v(u(c))+380))
	if aP == aQ {
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+388))
	aS = Fn30875(m, 0-R, aR, G, D, l9)
	a = m.M
	if aS != 0 {
		goto b
	}
	n = 0
	*B(p.Add(a, v(u(c))+360)) = b(n)
	aT = 1
	*B(p.Add(a, v(u(c))+356)) = b(aT)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = t
	aU = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aU
	aV = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+340)) = aV
	aW = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = aW
	aX = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = aX
	*I(p.Add(a, v(u(c))+328)) = l2
	aY = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = aZ
	*I(p.Add(a, v(u(c))+316)) = n
	*I(p.Add(a, v(u(c))+312)) = n
	*I(p.Add(a, v(u(c))+308)) = n
	ad = c + 400
	f = c + 316
	K = c + 312
	ae = c + 308
	af = c + 324
	ag = c + 320
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a0 + a1*k
	a2 = *I(p.Add(a, u(ad)))
	a3 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a2 + a3*k + k
	L = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = L + k
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	ah = L
p:
	ai = *I(p.Add(a, u(f)))
	a4 = *I(p.Add(a, u(ae)))
	if ai == a4 {
		aj = ah
		goto q
	}
	a5 = Fn30875(m, Q, ai, l5+k, G, l9)
	a = m.M
	if a5 != 0 {
		goto r
	}
	a6 = *I(p.Add(a, u(K)))
	aj = a6
q:
	*I(p.Add(a, u(f))) = aj
	al = 1
	*B(p.Add(a, v(u(c))+304)) = b(al)
	*I(p.Add(a, v(u(c))+300)) = z
	*I(p.Add(a, v(u(c))+296)) = y
	a9 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = a9
	Fn29670(m, c+292, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = am
	*I(p.Add(a, v(u(c))+312)) = am + 24
	Fn29670(m, c+292, 1)
	a = m.M
s:
	ba = *I(p.Add(a, v(u(c))+312))
	bb = *I(p.Add(a, v(u(c))+308))
	if ba == bb {
		goto d
	}
	bc = *I(p.Add(a, v(u(c))+316))
	bd = Fn30875(m, 0-Q, bc, D, G, l9)
	a = m.M
	if bd != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	be = *I(p.Add(a, v(u(l2))+12))
	bf = *I(p.Add(a, v(u(l5))+12))
	if be != bf {
		goto a
	}
	bg = *I(p.Add(a, v(u(l2))+16))
	bh = *I(p.Add(a, v(u(l5))+16))
	if bg != bh {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	o = *I(p.Add(a, v(u(c))+324))
	an = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if an < o {
		q = o
		goto e
	}
u:
	if an < o {
		goto a
	}
	r = o
c:
	bx = *I(p.Add(a, v(u(c))+316))
	ap = 24
	*I(p.Add(a, v(u(c))+316)) = bx + ap
	by = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = by + ap
	aq = 1
	*I(p.Add(a, v(u(c))+324)) = r + aq
	Fn29670(m, c+292, aq)
	a = m.M
	bz = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bz + 1
	goto s
b:
	m.G0 = c + 416
	return 1
h:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	s = aB + O*24
	goto i
j:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	x = aC + P*24
	goto k
n:
	F = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = F + 24
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Z = 1
	*I(p.Add(a, u(U))) = aM + Z
	*I(p.Add(a, u(C))) = F
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = aN + Z
	W = F
	goto l
r:
	N = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = N + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a7 + ak
	*I(p.Add(a, u(K))) = N
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a8 + ak
	ah = N
	goto p
d:
	bA = *I(p.Add(a, v(u(c))+388))
	ar = 24
	*I(p.Add(a, v(u(c))+388)) = bA + ar
	bB = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bB + ar
	bC = *I(p.Add(a, v(u(c))+396))
	as = 1
	*I(p.Add(a, v(u(c))+396)) = bC + as
	Fn29670(m, c+364, as)
	a = m.M
	bD = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bD + 1
	goto o
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = y
	bn = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bn
	bo = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+268)) = bo
	bp = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bp
	bq = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bq
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	at = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = at
	*J(p.Add(a, v(u(d))+8)) = at
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	br = Fn31138(m, c+48)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+68)) = ao
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ao
	*I(p.Add(a, v(u(c))+156)) = l3
	bs = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bs
	bE = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bE
	bt = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bt
	bF = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bF
	bu = Fn31264(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto v
	}
	bw = *I(p.Add(a, v(u(c))+324))
	r = bw
	goto c
e:
	bj = *I(p.Add(a, v(u(c))+320))
	bk = *I(p.Add(a, v(u(c))+392))
	if bj == bk+1 {
		r = q
		goto c
	}
	bl = *I(p.Add(a, v(u(c))+396))
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+84))
	if bm+-2 <= q {
		r = q
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+324))
	q = bi
	goto e
v:
	return 0
}
func Fn32904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ar, c, as, at, au, av, aw, ax, n, o, E, ay, q, r, s, F i
	var G, az, aA, t, K, e, w, L, N, O, g, x, aB, aC, aD, aE i
	var y, P, Q, aF, aG, aH, R, z, aI, S, aJ, T, aK, U, V, A i
	var aL, aM, aN, aO, W, k, aP, aQ, aR, aS, aT, aU, aV, X, f, C i
	var Y, Z, aa, aW, aX, D, aY, aZ, ab, ac, ad, a0, a1, ae, a2, af i
	var a3, a4, ag, a5, ah, a6, a7, a8, a9, ba, bb, bc, bd, ai, aj, be i
	var bf, l, bg, bh, bi, ak, bj, d, bk, al, bl, bm, bn, bo, bp, am i
	var bq, br, an, bs, bt, ao, bu, bv, ap, bw i
	var bx, by, bz, bA, aq, bB, bC j
	_, _ = bk, bn
	ar = m.G0
	c = ar - 400
	m.G0 = c
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if as != 1 {
		goto g
	}
	at = *I(p.Add(a, v(u(l2))+80))
	au = *I(p.Add(a, v(u(l2))+84))
	if u(at+1) < u(au) {
		goto b
	}
g:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if av != 1 {
		goto h
	}
	aw = *I(p.Add(a, v(u(l5))+80))
	ax = *I(p.Add(a, v(u(l5))+84))
	if u(aw+1) < u(ax) {
		goto b
	}
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = n
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+392)) = o
	E = *I(p.Add(a, v(u(l5))+16))
	if -1 < E {
		goto i
	}
	q = l4 + 4
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = s
	F = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+380)) = az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+376)) = aA
	t = 0
	*I(p.Add(a, v(u(c))+372)) = t
	*I(p.Add(a, v(u(c))+368)) = t
	*I(p.Add(a, v(u(c))+364)) = t
	K = c + 392
	e = c + 372
	w = c + 368
	L = c + 364
	N = c + 380
	O = c + 376
	g = 24
	x = l5 + g
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aC = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aB + aC*g
	aD = *I(p.Add(a, u(K)))
	aE = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aD + aE*g + g
	y = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = y + g
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	P = y
k:
	Q = *I(p.Add(a, u(e)))
	aF = *I(p.Add(a, u(L)))
	if Q == aF {
		R = P
		goto l
	}
	aG = Fn32925(m, G, Q, l2+g, x, l9)
	a = m.M
	if aG != 0 {
		goto m
	}
	aH = *I(p.Add(a, u(w)))
	R = aH
l:
	*I(p.Add(a, u(e))) = R
	T = 1
	*B(p.Add(a, v(u(c))+360)) = b(T)
	*I(p.Add(a, v(u(c))+356)) = n
	*I(p.Add(a, v(u(c))+352)) = o
	aK = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = aK
	Fn30113(m, c+348, T)
	a = m.M
	U = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = U
	V = 24
	*I(p.Add(a, v(u(c))+368)) = U + V
	A = l2 + V
	Fn30113(m, c+348, 1)
	a = m.M
n:
	aL = *I(p.Add(a, v(u(c))+368))
	aM = *I(p.Add(a, v(u(c))+364))
	if aL == aM {
		goto b
	}
	aN = *I(p.Add(a, v(u(c))+372))
	aO = Fn32925(m, 0-G, aN, A, x, l9)
	a = m.M
	if aO != 0 {
		goto b
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = bx
	W = l8 + 8
	by = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = by
	k = 0
	*B(p.Add(a, v(u(c))+312)) = b(k)
	aP = 1
	*B(p.Add(a, v(u(c))+308)) = b(aP)
	*I(p.Add(a, v(u(c))+304)) = n
	*I(p.Add(a, v(u(c))+300)) = o
	aQ = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = aQ
	aR = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = aR
	aS = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = aS
	aT = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = aT
	*I(p.Add(a, v(u(c))+280)) = l2
	aU = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+276)) = aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+272)) = aV
	*I(p.Add(a, v(u(c))+268)) = k
	*I(p.Add(a, v(u(c))+264)) = k
	*I(p.Add(a, v(u(c))+260)) = k
	X = c + 384
	f = c + 268
	C = c + 264
	Y = c + 260
	Z = c + 276
	aa = c + 272
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aX = *I(p.Add(a, v(u(l5))+72))
	D = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aW + (k-aX)*D
	aY = *I(p.Add(a, u(X)))
	aZ = *I(p.Add(a, v(u(l5))+76))
	ab = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aY + (k-aZ)*D + ab
	ac = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ac + ab
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ac
o:
	ad = *I(p.Add(a, u(f)))
	a0 = *I(p.Add(a, u(Y)))
	if ad == a0 {
		goto c
	}
	a1 = Fn32925(m, F, ad+-24, l5+D, A, l9)
	a = m.M
	if a1 == 0 {
		goto c
	}
	ae = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ae + -24
	*I(p.Add(a, u(C))) = ae
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	af = 1
	*I(p.Add(a, u(Z))) = a2 + af
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = a3 + af
	goto o
b:
	m.G0 = c + 400
	return 1
i:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	q = ay + E*24
	goto j
m:
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = z + 24
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	S = 1
	*I(p.Add(a, u(N))) = aI + S
	*I(p.Add(a, u(w))) = z
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = aJ + S
	P = z
	goto k
p:
	ag = 1
	*B(p.Add(a, v(u(c))+256)) = b(ag)
	*I(p.Add(a, v(u(c))+252)) = r
	*I(p.Add(a, v(u(c))+248)) = s
	a5 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = a5
	Fn30283(m, c+244, ag)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = ah
	*I(p.Add(a, v(u(c))+264)) = ah + -24
	Fn30283(m, c+244, 1)
	a = m.M
q:
	a6 = *I(p.Add(a, v(u(c))+264))
	a7 = *I(p.Add(a, v(u(c))+260))
	if a6 == a7 {
		goto d
	}
	a8 = *I(p.Add(a, v(u(c))+268))
	a9 = Fn32925(m, 0-F, a8+-24, x, A, l9)
	a = m.M
	if a9 != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l2))+12))
	bb = *I(p.Add(a, v(u(l5))+12))
	if ba != bb {
		goto a
	}
	bc = *I(p.Add(a, v(u(l2))+16))
	bd = *I(p.Add(a, v(u(l5))+16))
	if bc != bd {
		goto a
	}
	if l6 == 0 {
		goto r
	}
	ai = *I(p.Add(a, v(u(c))+276))
	aj = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto s
	}
	if aj < ai {
		goto e
	}
s:
	if aj < ai {
		goto a
	}
f:
	bp = *I(p.Add(a, v(u(c))+268))
	am = -24
	*I(p.Add(a, v(u(c))+268)) = bp + am
	bq = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bq + am
	br = *I(p.Add(a, v(u(c))+276))
	an = 1
	*I(p.Add(a, v(u(c))+276)) = br + an
	Fn30283(m, c+244, an)
	a = m.M
	bs = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bs + 1
	goto q
c:
	a4 = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(f))) = a4
	goto p
d:
	bt = *I(p.Add(a, v(u(c))+372))
	ao = 24
	*I(p.Add(a, v(u(c))+372)) = bt + ao
	bu = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bu + ao
	bv = *I(p.Add(a, v(u(c))+380))
	ap = 1
	*I(p.Add(a, v(u(c))+380)) = bv + ap
	Fn30113(m, c+348, ap)
	a = m.M
	bw = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bw + 1
	goto n
a:
	bz = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bz
	bA = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bA
	l = 0
	*B(p.Add(a, v(u(c))+208)) = b(l)
	*B(p.Add(a, v(u(c))+204)) = b(l)
	*I(p.Add(a, v(u(c))+200)) = r
	*I(p.Add(a, v(u(c))+196)) = s
	bg = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bg
	bh = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bh
	bi = *I(p.Add(a, v(u(c))+264))
	ak = -24
	*I(p.Add(a, v(u(c))+188)) = bi + ak
	bj = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bj + ak
	*I(p.Add(a, v(u(c))+176)) = l5
	d = c + 8
	aq = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aq
	*J(p.Add(a, v(u(d))+8)) = aq
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	bk = Fn32926(m, c+48)
	a = m.M
	al = -1
	*I(p.Add(a, v(u(c))+68)) = al
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+132)) = al
	*I(p.Add(a, v(u(c))+116)) = l3
	bl = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bl
	bB = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bB
	bm = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bm
	bC = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+120)) = bC
	bn = Fn32924(m, c+280, c+176, d, l8, l9, l10)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto t
	}
	goto f
e:
	be = *I(p.Add(a, v(u(c))+272))
	bf = *I(p.Add(a, v(u(c))+376))
	if be == bf+1 {
		goto f
	}
	goto a
r:
	if l7 == 0 {
		goto a
	}
	goto e
t:
	return 0
}
func Fn35684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aD, c, L, aE, aF, aG, aH, N, aI, aJ, aK, aL, O, P, s, t i
	var aM, aN, Q, w, x, R, S, aO, aP, y, T, d, z, U, V, W i
	var f, A, aQ, aR, aS, aT, C, X, Y, aU, aV, aW, Z, D, aX, aa i
	var aY, o, aZ, ab, ac, E, a0, a1, a2, a3, q, a4, a5, a6, a7, a8 i
	var a9, ba, ad, e, F, ae, af, ag, bb, bc, g, bd, be, G, ah, ai i
	var bf, bg, bh, aj, K, bi, ak, bj, al, bk, am, bl, bm, bn, bo, bp i
	var bq, br, bs, an, ao, bt, bu, k, bv, bw, bx, by, l, bz, ap, bA i
	var bB, bC, bD, bE, aq, ar, bF, as, r, bG, at, bH, bI, au, av, aw i
	var bJ, bK, ax, ay, bL, bM, az, bN, bO, aA, bP, bQ, aB, bR, bS, aC i
	var bT, n i
	var bU, bV, bW, bX, bY j
	_, _, _ = bz, bD, bG
	aD = m.G0
	c = aD - 352
	m.G0 = c
	L = 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aE != L {
		goto f
	}
	aF = *I(p.Add(a, v(u(l2))+64))
	aG = *I(p.Add(a, v(u(l2))+68))
	if u(aF+1) < u(aG) {
		n = L
		goto b
	}
f:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aH != 1 {
		goto g
	}
	N = 1
	aI = *I(p.Add(a, v(u(l5))+64))
	aJ = *I(p.Add(a, v(u(l5))+68))
	if u(aI+N) < u(aJ) {
		n = N
		goto b
	}
g:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aL = *I(p.Add(a, v(u(l2))+12))
	O = 20
	P = aK + aL*O
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = t
	*I(p.Add(a, v(u(c))+344)) = s
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aN = *I(p.Add(a, v(u(l5))+12))
	Q = aM + aN*O
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(c))+340)) = x
	*I(p.Add(a, v(u(c))+336)) = w
	R = *I(p.Add(a, u(l5)))
	S = *I(p.Add(a, u(l2)))
	aO = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aP
	y = 0
	*I(p.Add(a, v(u(c))+324)) = y
	*I(p.Add(a, v(u(c))+320)) = y
	*I(p.Add(a, v(u(c))+316)) = y
	T = c + 344
	d = c + 324
	z = c + 320
	U = c + 316
	V = c + 332
	W = c + 328
	f = 24
	A = l5 + f
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aR = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aQ + aR*f
	aS = *I(p.Add(a, u(T)))
	aT = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aS + aT*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	X = C
h:
	Y = *I(p.Add(a, u(d)))
	aU = *I(p.Add(a, u(U)))
	if Y == aU {
		Z = X
		goto i
	}
	aV = Fn29510(m, S, Y, l2+f, A, l9)
	a = m.M
	if aV != 0 {
		goto j
	}
	aW = *I(p.Add(a, u(z)))
	Z = aW
i:
	*I(p.Add(a, u(d))) = Z
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = t
	*I(p.Add(a, v(u(c))+304)) = s
	aZ = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = aZ
	Fn29670(m, c+300, o)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = ab
	ac = 24
	*I(p.Add(a, v(u(c))+320)) = ab + ac
	E = l2 + ac
	Fn29670(m, c+300, 1)
	a = m.M
k:
	a0 = *I(p.Add(a, v(u(c))+320))
	a1 = *I(p.Add(a, v(u(c))+316))
	if a0 == a1 {
		n = o
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+324))
	a3 = Fn29510(m, 0-S, a2, E, A, l9)
	a = m.M
	if a3 != 0 {
		n = o
		goto b
	}
	q = 0
	*B(p.Add(a, v(u(c))+296)) = b(q)
	a4 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a4)
	*I(p.Add(a, v(u(c))+288)) = t
	*I(p.Add(a, v(u(c))+284)) = s
	a5 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a5
	a6 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a6
	a7 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a7
	a8 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = a8
	*I(p.Add(a, v(u(c))+264)) = l2
	a9 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = ba
	*I(p.Add(a, v(u(c))+252)) = q
	*I(p.Add(a, v(u(c))+248)) = q
	*I(p.Add(a, v(u(c))+244)) = q
	ad = c + 336
	e = c + 252
	F = c + 248
	ae = c + 244
	af = c + 260
	ag = c + 256
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bc = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bb + bc*g
	bd = *I(p.Add(a, u(ad)))
	be = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bd + be*g + g
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ah = G
l:
	ai = *I(p.Add(a, u(e)))
	bf = *I(p.Add(a, u(ae)))
	if ai == bf {
		aj = ah
		goto m
	}
	bg = Fn29510(m, R, ai, l5+g, E, l9)
	a = m.M
	if bg != 0 {
		goto n
	}
	bh = *I(p.Add(a, u(F)))
	aj = bh
m:
	*I(p.Add(a, u(e))) = aj
	al = 1
	*B(p.Add(a, v(u(c))+240)) = b(al)
	*I(p.Add(a, v(u(c))+236)) = x
	*I(p.Add(a, v(u(c))+232)) = w
	bk = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bk
	Fn29670(m, c+228, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = am
	*I(p.Add(a, v(u(c))+248)) = am + 24
	Fn29670(m, c+228, 1)
	a = m.M
o:
	bl = *I(p.Add(a, v(u(c))+248))
	bm = *I(p.Add(a, v(u(c))+244))
	if bl == bm {
		goto c
	}
	bn = *I(p.Add(a, v(u(c))+252))
	bo = Fn29510(m, 0-R, bn, A, E, l9)
	a = m.M
	if bo != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bp = *I(p.Add(a, v(u(l2))+12))
	bq = *I(p.Add(a, v(u(l5))+12))
	if bp != bq {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+16))
	bs = *I(p.Add(a, v(u(l5))+16))
	if br != bs {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	an = *I(p.Add(a, v(u(c))+260))
	ao = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto q
	}
	if ao < an {
		goto d
	}
q:
	if ao < an {
		goto a
	}
e:
	bM = *I(p.Add(a, v(u(c))+252))
	az = 24
	*I(p.Add(a, v(u(c))+252)) = bM + az
	bN = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bN + az
	bO = *I(p.Add(a, v(u(c))+260))
	aA = 1
	*I(p.Add(a, v(u(c))+260)) = bO + aA
	Fn29670(m, c+228, aA)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bP + 1
	goto o
b:
	m.G0 = c + 352
	return n
j:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aa = 1
	*I(p.Add(a, u(V))) = aX + aa
	*I(p.Add(a, u(z))) = D
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = aY + aa
	X = D
	goto h
r:
	n = 0
	goto b
n:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bi + ak
	*I(p.Add(a, u(F))) = K
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bj + ak
	ah = K
	goto l
c:
	bQ = *I(p.Add(a, v(u(c))+324))
	aB = 24
	*I(p.Add(a, v(u(c))+324)) = bQ + aB
	bR = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bR + aB
	bS = *I(p.Add(a, v(u(c))+332))
	aC = 1
	*I(p.Add(a, v(u(c))+332)) = bS + aC
	Fn29670(m, c+300, aC)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bT + 1
	goto k
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = x
	*I(p.Add(a, v(u(c))+212)) = w
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bv
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+204)) = bw
	bx = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bx
	by = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = by
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bz = Fn29511(m, c+64)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ap
	*I(p.Add(a, v(u(c))+132)) = l3
	bA = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bA
	bU = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bU
	bB = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bB
	bV = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bV
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bD = Fn35339(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto s
	}
	aq = 8
	ar = c + aq
	bF = m.G0
	as = 16
	r = bF - as
	m.G0 = r
	Fn35353(m, r+aq, l10)
	a = m.M
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bW
	bG = Fn35354(m, ar, bC)
	a = m.M
	m.G0 = r + as
	at = *I(p.Add(a, v(u(l10))+4))
	bH = *I(p.Add(a, v(u(l10))+16))
	bI = *I(p.Add(a, v(u(l10))+20))
	au = bH + bI
	av = base.I32_div_u_s(au, i(25))
	aw = at + av<<2
	bJ = *I(p.Add(a, v(u(l10))+8))
	if bJ != at {
		goto t
	}
	ax = 0
u:
	*I(p.Add(a, v(u(c))+4)) = ax
	*I(p.Add(a, u(c))) = aw
	bX = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bX
	bY = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bY
	ay = Fn35352(m, c+16)
	a = m.M
	if ay == 0 {
		goto v
	}
	bL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bL)
v:
	if ay != 0 {
		goto r
	}
	goto e
d:
	bt = *I(p.Add(a, v(u(c))+256))
	bu = *I(p.Add(a, v(u(c))+328))
	if bt == bu+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
s:
	return 0
t:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = bK + (au-av*25)*160
	goto u
}
func Fn40610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, bN, c, Q, E, bO, am, bP, bQ, an, bR, bS, bT, ao, ap, aq i
	var bU, ar, as, at, au, bV, K, R, av, aw, e, A, g, f, bW, bX i
	var bY, bZ, b0, ax, ay, az, b1, b2, aA, aB, aC, b3, aD, aE, b4, aF i
	var aG, aH, aI, L, aJ, b5, aK, aL, W, F, S, b6, b7, b8, b9, ca i
	var aM, aN, aO, cb, aP, cc, cd, ce, w, cf, aQ, aR, X, aS, cg, ch i
	var ci, cj, ck, cl, cm, aT, k, aU, cn, aV, aW, co, cp, cq, cr, aX i
	var l, aY, cs, aZ, a0, ct, cu, cv, x, cw, a1, a2, Y, a3, cx, cy i
	var cz, cA, cB, cC, a4, n, a5, cD, a6, a7, a8, cE, cF, cG, cH, a9 i
	var o, ba, cI, bb, Z, aa, T, bc, ab, N, cJ, cK, G, cL, bd, cM i
	var cN, be, bf, cO, cP, cQ, U, ac, cR, cS, cT, cU, cV, cW, cX, cY i
	var ad, bg, cZ, bh, c0, c1, y, c2, bi, bj, ae, bk, c3, c4, c5, c6 i
	var c7, c8, c9, bl, q, bm, da, bn, bo, db, dc, dd, de, bp, r, bq i
	var df, br, bs, dg, dh, di, z, dj, bt, bu, af, bv, dk, dl, dm, dn i
	var do, dp, bw, s, bx, dq, by, bz, bA, dr, ds, dt, du, bB, t, bC i
	var dv, bD, ag, ah, ai, V, O, dw, dx, C, aj, dy, dz, dA, dB, bE i
	var dC, bF, dD, dE, bG, ak, bH, bI, bJ, H, dF, bK, bL, bM, dG, h i
	var al, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV j
	var dW j
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec d
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es d
	P = 0
	bN = m.G0
	c = bN - 208
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if Q == P {
		h = P
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 1))))
	if bO != 1 {
		goto w
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bP = *I(p.Add(a, v(u(E))+56))
	if am == bP {
		goto x
	}
w:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 81, 1))))
	if bQ != 1 {
		h = P
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bR = *I(p.Add(a, v(u(E))+60))
	if an+1 < bR {
		h = P
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ar = an
	as = l0 + 8
	at = bS
	au = bT
y:
	bV = *I(p.Add(a, v(u(E))+60))
	K = base.B2i32(bV <= ar+1)
	R = as
	av = at
	aw = au
z:
	e = c + 184
	A = l3 + 32
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = al
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 192, 4)))
	f = *I(p.Add(a, v(u(A))+188))
	bW = *I(p.Add(a, v(u(A))+164))
	bX = *I(p.Add(a, v(u(A))+168))
	if bW|bX != 0 {
		goto A
	}
	bY = *I(p.Add(a, u(A)))
	if bY != 2 {
		goto B
	}
	*I(p.Add(a, u(e))) = 2
	bZ = i(*B(p.Add(a, v(u(A))+153)))
	if bZ != 0 {
		goto C
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	b0 = Fn29628(m, f, K)
	a = m.M
	ax = 1
	if g == ax {
		goto D
	}
	ay = ax
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = ay
	*I(p.Add(a, v(u(e))+12)) = b0
	az = l3 + 40
	b1 = Fn29538(m, aw, az)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(b1)
	b2 = Fn29538(m, av, az)
	a = m.M
	aA = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aA))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aA))
	*B(p.Add(a, v(u(e))+10)) = b(b2)
d:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	F = 0
	S = *I(p.Add(a, u(l0)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 80, 1))))
	if b6 != 1 {
		goto e
	}
	b7 = *I(p.Add(a, v(u(l0))+4))
	b8 = *I(p.Add(a, v(u(S))+56))
	if b7 != b8 {
		goto e
	}
	b9 = i(*B(p.Add(a, v(u(e))+8)))
	if b9&1 == 0 {
		goto e
	}
	ca = i(*B(p.Add(a, v(u(e))+10)))
	if ca&1 != 0 {
		U = S
		ac = 0
		goto f
	}
	base.MemoryCopy(m, c+24, l2, i(160))
	aM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = aM
	aN = 1
	*I(p.Add(a, v(u(c))+112)) = aN
	if W&aN == aM {
		goto F
	}
	*I(p.Add(a, v(u(c))+120)) = 1
	aO = 4
	*I(p.Add(a, v(u(c))+56)) = aO
	cb = i(*B(p.Add(a, v(u(e))+11)))
	if cb != 0 {
		goto G
	}
	aP = aO
H:
	*I(p.Add(a, v(u(c))+40)) = aP
I:
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = dH
	bf = 88
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(l3+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bf)), 0, 8))) = dI
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dJ
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = dK
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = dL
	cO = 0
	*B(p.Add(a, v(u(c))+116)) = b(cO)
	dM = *J(p.Add(a, v(u(l3))+40))
	*J(p.Add(a, v(u(c))+24)) = dM
	dN = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, v(u(c))+80)) = dN
	dO = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+144)) = dO
	Fn35345(m, l4, c+24)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto g
	}
	cQ = *I(p.Add(a, u(l0)))
	U = cQ
	ac = 1
f:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 81, 1))))
	if cR != 1 {
		h = F
		goto a
	}
	cS = *I(p.Add(a, v(u(l0))+4))
	cT = *I(p.Add(a, v(u(U))+60))
	if cS+1 < cT {
		h = F
		goto a
	}
	if Q == 1 {
		goto J
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cU != 1 {
		h = F
		goto a
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cV&1 == 0 {
		goto h
	}
	h = F
a:
	m.G0 = c + 208
	return h
x:
	ao = l0 + 8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 81, 1))))
	if bU != 1 {
		K = 0
		R = ao
		av = ap
		aw = aq
		goto z
	}
	ar = am
	as = ao
	at = ap
	au = aq
	goto y
A:
	L = 1
	*I(p.Add(a, v(u(e))+4)) = L
	aJ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aJ))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aJ))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == L))
	b5 = base.B2i32(f == L)
	*B(p.Add(a, v(u(e))+9)) = b(b5)
	if f == L {
		goto K
	}
	aK = L
L:
	if K != 0 {
		goto M
	}
	aL = 1
N:
	*I(p.Add(a, u(e))) = aL
	goto d
B:
	b4 = Fn29628(m, f, K)
	a = m.M
	aF = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aF))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aF))
	*I(p.Add(a, u(e))) = b4
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aG))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aG))
	aH = 1
	if g == aH {
		goto O
	}
	aI = aH
P:
	*I(p.Add(a, v(u(e))+4)) = aI
	goto d
C:
	aB = 1
	if g == aB {
		goto Q
	}
	aC = aB
R:
	*I(p.Add(a, v(u(e))+4)) = aC
	b3 = Fn29628(m, f, K)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = b3
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aD))
	aE = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aE))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aE))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aD))
	goto d
D:
	ay = 3
	goto E
Q:
	aC = 3
	goto R
O:
	aI = 3
	goto P
K:
	aK = 3
	goto L
M:
	aL = aK
	goto N
e:
	U = S
	ac = 0
	goto f
F:
	cc = i(*B(p.Add(a, v(u(e))+11)))
	if cc != 1 {
		goto S
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ce = m.G0
	w = ce - 32
	m.G0 = w
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cf != 0 {
		goto i
	}
	aQ = *I(p.Add(a, v(u(l1))+12))
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8))) = dX
	dY = *D(p.Add(a, v(u(aQ))+8))
	*D(p.Add(a, v(u(w))+16)) = dY
	aR = l1 + 16
	X = 0
T:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(aS+-8)), 0, 8)))
	*D(p.Add(a, v(u(w))+8)) = dZ
	d0 = *D(p.Add(a, base.MemoryEA(m, v(u(aS+-16)), 0, 8)))
	*D(p.Add(a, u(w))) = d0
	cg = Fn29651(m, w+16, w)
	a = m.M
	if cg == 0 {
		goto j
	}
	ch = *I(p.Add(a, u(l1)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 68, 4)))
	if u(ci) <= u(X) {
		goto j
	}
	Fn30872(m, aR)
	a = m.M
	X = X + 1
	goto T
G:
	aP = 3
	goto H
k:
	N = c + 16
	if aa != 0 {
		goto l
	}
	if T != ab {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 17179869188
b:
	cJ = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+56)) = cJ
	cK = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+120)) = cK
	*I(p.Add(a, v(u(c))+12)) = bc
	G = c + 24
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4))) = cL
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	cM = base.B2i32(bd != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 92, 1))) = b(cM)
	if bd != 3 {
		goto U
	}
	*I(p.Add(a, v(u(G))+32)) = 4
U:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch cN + -2 {
	case 0:
		goto V
	case 1:
		be = 4
		goto m
	default:
	}
W:
	goto I
S:
	a8 = 0
	cE = *I(p.Add(a, v(u(l1))+8))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cH = m.G0
	a9 = 32
	o = cH - a9
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	ba = o + 24
	eb = Fn29585(m, cE, cF, cG, ba)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = eb
	*J(p.Add(a, v(u(o))+8)) = 0
	cI = Fn29574(m, o+16, o+8, ba)
	a = m.M
	ec = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + a9
	if base.F64_gt(ec, d(0)) != 0 {
		goto X
	}
	bb = -1
Y:
	if cI != 0 {
		goto Z
	}
	Z = bb
aa:
	aa = Z
	T = Z
	bc = 4
	ab = a8
	goto k
ab:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cm = m.G0
	aT = 32
	k = cm - aT
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	aU = k + 24
	d1 = Fn29585(m, cd, ck+-24, cl, aU)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = d1
	*J(p.Add(a, v(u(k))+8)) = 0
	cn = Fn29574(m, k+16, k+8, aU)
	a = m.M
	d2 = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + aT
	if base.F64_gt(d2, d(0)) != 0 {
		goto ac
	}
	aV = -1
ad:
	if cn != 0 {
		goto ae
	}
	aW = aV
af:
	co = *I(p.Add(a, v(u(l1))+8))
	cp = *I(p.Add(a, v(u(l1))+12))
	cq = *I(p.Add(a, v(u(l0))+12))
	cr = m.G0
	aX = 32
	l = cr - aX
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aY = l + 24
	d3 = Fn29585(m, co, cp, cq, aY)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = d3
	*J(p.Add(a, v(u(l))+8)) = 0
	cs = Fn29574(m, l+16, l+8, aY)
	a = m.M
	d4 = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + aX
	if base.F64_gt(d4, d(0)) != 0 {
		goto ag
	}
	aZ = -1
ah:
	if cs != 0 {
		goto ai
	}
	a0 = aZ
aj:
	ct = *I(p.Add(a, v(u(l1))+8))
	cu = *I(p.Add(a, v(u(l1))+12))
	cv = m.G0
	x = cv - 32
	m.G0 = x
	cw = i(*B(p.Add(a, v(u(l1))+32)))
	if cw != 0 {
		goto n
	}
	a1 = *I(p.Add(a, v(u(l1))+12))
	d5 = *D(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8))) = d5
	d6 = *D(p.Add(a, v(u(a1))+8))
	*D(p.Add(a, v(u(x))+16)) = d6
	a2 = l1 + 16
	Y = 0
ak:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	d7 = *D(p.Add(a, base.MemoryEA(m, v(u(a3+-8)), 0, 8)))
	*D(p.Add(a, v(u(x))+8)) = d7
	d8 = *D(p.Add(a, base.MemoryEA(m, v(u(a3+-16)), 0, 8)))
	*D(p.Add(a, u(x))) = d8
	cx = Fn29651(m, x+16, x)
	a = m.M
	if cx == 0 {
		goto o
	}
	cy = *I(p.Add(a, u(l1)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 68, 4)))
	if u(cz) <= u(Y) {
		goto o
	}
	Fn30872(m, a2)
	a = m.M
	Y = Y + 1
	goto ak
i:
	ck = *I(p.Add(a, v(u(l1))+16))
	m.G0 = w + 32
	goto ab
j:
	cj = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cj)
	goto i
ac:
	aV = 1
	goto ad
ae:
	aW = 0
	goto af
ag:
	aZ = 1
	goto ah
ai:
	a0 = 0
	goto aj
al:
	cC = m.G0
	a4 = 32
	n = cC - a4
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	a5 = n + 24
	d9 = Fn29585(m, ct, cu, cB+-24, a5)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = d9
	*J(p.Add(a, v(u(n))+8)) = 0
	cD = Fn29574(m, n+16, n+8, a5)
	a = m.M
	ea = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + a4
	if base.F64_gt(ea, d(0)) != 0 {
		goto am
	}
	a6 = -1
an:
	if cD != 0 {
		goto ao
	}
	a7 = a6
ap:
	aa = aW
	T = a0
	bc = 3
	ab = a7
	goto k
n:
	cB = *I(p.Add(a, v(u(l1))+16))
	m.G0 = x + 32
	goto al
o:
	cA = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cA)
	goto n
am:
	a6 = 1
	goto an
ao:
	a7 = 0
	goto ap
X:
	bb = 1
	goto Y
Z:
	Z = a8
	goto aa
l:
	if ab*T == -1 {
		goto aq
	}
	if aa == -1 {
		goto ar
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 8589934593
	goto b
aq:
	if T == -1 {
		goto as
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 8589934593
	goto b
ar:
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 4294967298
	goto b
as:
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 4294967298
	goto b
m:
	*I(p.Add(a, v(u(G))+96)) = be
	goto W
V:
	be = 1
	goto m
g:
	return 0
h:
	base.MemoryCopy(m, c+24, l2, i(160))
	cY = *I(p.Add(a, u(A)))
	if u(cY) < 2 {
		goto at
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(ad)
	if W&ad != 0 {
		goto au
	}
	bg = ad
av:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = bg
	cZ = i(*B(p.Add(a, v(u(e))+11)))
	bG = cZ
aw:
	ak = base.B2i32(Q != 1)
	bH = 4
	bI = l3 + ak<<(uint(bH)%32)
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(bI+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = dP
	bJ = 88
	H = l3 + ak*56
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(H+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bJ)), 0, 8))) = dQ
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(H+bJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dR
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(H+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = dS
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(H+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = dT
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = 0
	*I(p.Add(a, v(u(c))+112)) = 2
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	bK = 3
	*I(p.Add(a, v(u(c))+56)) = bK
	if Q != 1 {
		goto ax
	}
	bL = bG
ay:
	if bL&1 != 0 {
		goto az
	}
	bM = bH
aA:
	*I(p.Add(a, v(u(c))+40)) = bM
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 40, 8)))
	*J(p.Add(a, v(u(c))+24)) = dU
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 8)))
	*J(p.Add(a, v(u(c))+80)) = dV
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 8)))
	*J(p.Add(a, v(u(c))+144)) = dW
	Fn35345(m, l4, c+24)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto g
	}
	h = ac | (ak&W ^ 1)
	goto a
J:
	cW = i(*B(p.Add(a, v(u(e))+9)))
	if cW != 1 {
		h = F
		goto a
	}
	cX = i(*B(p.Add(a, v(u(e))+10)))
	if cX&1 != 0 {
		h = F
		goto a
	}
	goto h
at:
	bh = i(*B(p.Add(a, v(u(e))+11)))
	if bh != 1 {
		goto aB
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c1 = m.G0
	y = c1 - 32
	m.G0 = y
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if c2 != 0 {
		goto p
	}
	bi = *I(p.Add(a, v(u(l1))+12))
	ed = *D(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8))) = ed
	ee = *D(p.Add(a, v(u(bi))+8))
	*D(p.Add(a, v(u(y))+16)) = ee
	bj = l1 + 16
	ae = 0
aC:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	ef = *D(p.Add(a, base.MemoryEA(m, v(u(bk+-8)), 0, 8)))
	*D(p.Add(a, v(u(y))+8)) = ef
	eg = *D(p.Add(a, base.MemoryEA(m, v(u(bk+-16)), 0, 8)))
	*D(p.Add(a, u(y))) = eg
	c3 = Fn29651(m, y+16, y)
	a = m.M
	if c3 == 0 {
		goto q
	}
	c4 = *I(p.Add(a, u(l1)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 68, 4)))
	if u(c5) <= u(ae) {
		goto q
	}
	Fn30872(m, bj)
	a = m.M
	ae = ae + 1
	goto aC
au:
	bg = 4
	goto av
r:
	O = c + 16
	if ah != 0 {
		goto s
	}
	if V != ai {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 17179869188
c:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = dw
	dx = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = dx
	*I(p.Add(a, v(u(c))+12)) = 0
	C = c + 24
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if u(aj+-1) < 2 {
		goto aD
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	if 1 < u(dy+-1) {
		goto aE
	}
aD:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(C))+16)) = dz
aE:
	dA = base.B2i32(aj != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 1))) = b(dA)
	if aj != 3 {
		goto aF
	}
	*I(p.Add(a, v(u(C))+32)) = 4
aF:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	switch dB + -2 {
	case 0:
		goto aG
	case 1:
		bE = 4
		goto t
	default:
	}
aH:
	dC = *I(p.Add(a, v(u(c))+56))
	bF = 4
	dD = *I(p.Add(a, v(u(c))+120))
	dE = base.B2i32(dC == bF) & base.B2i32(dD == bF)
	*B(p.Add(a, v(u(c))+116)) = b(dE)
	bG = bh
	goto aw
aB:
	bA = 0
	dr = *I(p.Add(a, v(u(l1))+8))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	du = m.G0
	bB = 32
	t = du - bB
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	bC = t + 24
	er = Fn29585(m, dr, ds, dt, bC)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = er
	*J(p.Add(a, v(u(t))+8)) = 0
	dv = Fn29574(m, t+16, t+8, bC)
	a = m.M
	es = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + bB
	if base.F64_gt(es, d(0)) != 0 {
		goto aI
	}
	bD = -1
aJ:
	if dv != 0 {
		goto aK
	}
	ag = bD
aL:
	ah = ag
	ai = bA
	V = ag
	goto r
aM:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	c9 = m.G0
	bl = 32
	q = c9 - bl
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	bm = q + 24
	eh = Fn29585(m, c0, c7+-24, c8, bm)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = eh
	*J(p.Add(a, v(u(q))+8)) = 0
	da = Fn29574(m, q+16, q+8, bm)
	a = m.M
	ei = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + bl
	if base.F64_gt(ei, d(0)) != 0 {
		goto aN
	}
	bn = -1
aO:
	if da != 0 {
		goto aP
	}
	bo = bn
aQ:
	db = *I(p.Add(a, v(u(l1))+8))
	dc = *I(p.Add(a, v(u(l1))+12))
	dd = *I(p.Add(a, u(R)))
	de = m.G0
	bp = 32
	r = de - bp
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	bq = r + 24
	ej = Fn29585(m, db, dc, dd, bq)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = ej
	*J(p.Add(a, v(u(r))+8)) = 0
	df = Fn29574(m, r+16, r+8, bq)
	a = m.M
	ek = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + bp
	if base.F64_gt(ek, d(0)) != 0 {
		goto aR
	}
	br = -1
aS:
	if df != 0 {
		goto aT
	}
	bs = br
aU:
	dg = *I(p.Add(a, v(u(l1))+8))
	dh = *I(p.Add(a, v(u(l1))+12))
	di = m.G0
	z = di - 32
	m.G0 = z
	dj = i(*B(p.Add(a, v(u(l1))+32)))
	if dj != 0 {
		goto u
	}
	bt = *I(p.Add(a, v(u(l1))+12))
	el = *D(p.Add(a, base.MemoryEA(m, v(u(bt)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 8))) = el
	em = *D(p.Add(a, v(u(bt))+8))
	*D(p.Add(a, v(u(z))+16)) = em
	bu = l1 + 16
	af = 0
aV:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	en = *D(p.Add(a, base.MemoryEA(m, v(u(bv+-8)), 0, 8)))
	*D(p.Add(a, v(u(z))+8)) = en
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(bv+-16)), 0, 8)))
	*D(p.Add(a, u(z))) = eo
	dk = Fn29651(m, z+16, z)
	a = m.M
	if dk == 0 {
		goto v
	}
	dl = *I(p.Add(a, u(l1)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 68, 4)))
	if u(dm) <= u(af) {
		goto v
	}
	Fn30872(m, bu)
	a = m.M
	af = af + 1
	goto aV
p:
	c7 = *I(p.Add(a, v(u(l1))+16))
	m.G0 = y + 32
	goto aM
q:
	c6 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(c6)
	goto p
aN:
	bn = 1
	goto aO
aP:
	bo = 0
	goto aQ
aR:
	br = 1
	goto aS
aT:
	bs = 0
	goto aU
aW:
	dp = m.G0
	bw = 32
	s = dp - bw
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	bx = s + 24
	ep = Fn29585(m, dg, dh, do+-24, bx)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = ep
	*J(p.Add(a, v(u(s))+8)) = 0
	dq = Fn29574(m, s+16, s+8, bx)
	a = m.M
	eq = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + bw
	if base.F64_gt(eq, d(0)) != 0 {
		goto aX
	}
	by = -1
aY:
	if dq != 0 {
		goto aZ
	}
	bz = by
a0:
	ah = bo
	ai = bz
	V = bs
	goto r
u:
	do = *I(p.Add(a, v(u(l1))+16))
	m.G0 = z + 32
	goto aW
v:
	dn = 1
	*B(p.Add(a, v(u(l1))+32)) = b(dn)
	goto u
aX:
	by = 1
	goto aY
aZ:
	bz = 0
	goto a0
aI:
	bD = 1
	goto aJ
aK:
	ag = bA
	goto aL
s:
	if ai*V == -1 {
		goto a1
	}
	if ah == -1 {
		goto a2
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 8589934593
	goto c
a1:
	if V == -1 {
		goto a3
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 8589934593
	goto c
a2:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 4294967298
	goto c
a3:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 4294967298
	goto c
t:
	*I(p.Add(a, v(u(C))+96)) = bE
	goto aH
aG:
	bE = 1
	goto t
ax:
	bL = dF
	goto ay
az:
	bM = bK
	goto aA
}
func Fn40676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, o, R, e, f, q, S, aJ, T, r, aK, aL, aM, U, aN i
	var aO, aP, aQ, aR, V, aS, aT, A, C, aU, aV, W, X, aW, E, F i
	var G, Y, Z, aX, aY, K, aa, g, L, ab, ac, ad, aZ, a0, s, a1 i
	var a2, N, ae, af, a3, a4, a5, ag, O, a6, ah, a7, y, a8, ai, a9 i
	var ba, bb, bc, l, bd, be, bf, bg, bh, bi, bj, aj, k, P, ak, al i
	var am, bk, bl, Q, bm, bn, an, ao, ap, bo, bp, aq, bq, ar, br, bs i
	var as, bt, at, bu, bv, bw, bx, t, by, bz, bA, au, bB, w, bC, av i
	var bD, bE, bF, aw, x, bG, bH, ax, z, bI, ay, bJ, bK, az, aA, aB i
	var bL, bM, aC, aD, bN, bO, aE, bP, bQ, aF, bR, bS, aG, bT, bU, aH i
	var bV, n i
	var bW, bX, bY, bZ, b0, b1, b2, b3 d
	var b4, b5, b6, b7, b8 j
	_, _ = bC, bI
	aI = m.G0
	c = aI - 352
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto b
	}
	bY = *D(p.Add(a, u(e)))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bY, bZ) != 0 {
		q = o
		goto b
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b1 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b0, b1) != 0 {
		q = o
		goto b
	}
	b2 = *D(p.Add(a, v(u(e))+8))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b2, b3) != 0 {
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
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aK = *I(p.Add(a, v(u(l0))+16))
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, u(l0)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aO != S {
		goto e
	}
	aP = *I(p.Add(a, v(u(l1))+64))
	aQ = *I(p.Add(a, v(u(l1))+68))
	if u(aP+1) < u(aQ) {
		n = S
		goto a
	}
e:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aR != 1 {
		goto f
	}
	V = 1
	aS = *I(p.Add(a, v(u(l2))+64))
	aT = *I(p.Add(a, v(u(l2))+68))
	if u(aS+V) < u(aT) {
		n = V
		goto a
	}
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = C
	*I(p.Add(a, v(u(c))+344)) = A
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aV = *I(p.Add(a, v(u(l2))+12))
	W = aU + aV*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto g
	}
	E = W + 4
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = G
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+332)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aY
	K = 0
	*I(p.Add(a, v(u(c))+324)) = K
	*I(p.Add(a, v(u(c))+320)) = K
	*I(p.Add(a, v(u(c))+316)) = K
	aa = c + 344
	g = c + 324
	L = c + 320
	ab = c + 316
	ac = c + 332
	ad = c + 328
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aZ + a0*s
	a1 = *I(p.Add(a, u(aa)))
	a2 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a1 + a2*s + s
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ae = N
i:
	af = *I(p.Add(a, u(g)))
	a3 = *I(p.Add(a, u(ab)))
	if af == a3 {
		ag = ae
		goto j
	}
	a4 = Fn29510(m, Z, af, l1+s, f, r)
	a = m.M
	if a4 != 0 {
		goto k
	}
	a5 = *I(p.Add(a, u(L)))
	ag = a5
j:
	*I(p.Add(a, u(g))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+312)) = b(y)
	*I(p.Add(a, v(u(c))+308)) = C
	*I(p.Add(a, v(u(c))+304)) = A
	a8 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = a8
	Fn29670(m, c+300, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = ai
	*I(p.Add(a, v(u(c))+320)) = ai + 24
	Fn29670(m, c+300, 1)
	a = m.M
l:
	a9 = *I(p.Add(a, v(u(c))+320))
	ba = *I(p.Add(a, v(u(c))+316))
	if a9 == ba {
		n = y
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+324))
	bc = Fn29510(m, 0-Z, bb, e, f, r)
	a = m.M
	if bc != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	bd = 1
	*B(p.Add(a, v(u(c))+292)) = b(bd)
	*I(p.Add(a, v(u(c))+288)) = C
	*I(p.Add(a, v(u(c))+284)) = A
	be = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = be
	bf = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = bf
	bg = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bg
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = bh
	*I(p.Add(a, v(u(c))+264)) = l1
	bi = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bj
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	aj = c + 336
	k = c + 252
	P = c + 248
	ak = c + 244
	al = c + 260
	am = c + 256
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bl = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bk + (l-bl)*Q
	bm = *I(p.Add(a, u(aj)))
	bn = *I(p.Add(a, v(u(l2))+60))
	an = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = bm + (l-bn)*Q + an
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + an
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
m:
	ap = *I(p.Add(a, u(k)))
	bo = *I(p.Add(a, u(ak)))
	if ap == bo {
		goto c
	}
	bp = Fn29510(m, Y, ap+-24, l2+Q, e, r)
	a = m.M
	if bp == 0 {
		goto c
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(al))) = bq + ar
	br = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = br + ar
	goto m
a:
	m.G0 = c + 352
	return n
g:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	E = aW + X*24
	goto h
k:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a6 + ah
	*I(p.Add(a, u(L))) = O
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a7 + ah
	ae = O
	goto i
n:
	n = 0
	goto a
o:
	as = 1
	*B(p.Add(a, v(u(c))+240)) = b(as)
	*I(p.Add(a, v(u(c))+236)) = F
	*I(p.Add(a, v(u(c))+232)) = G
	bt = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bt
	Fn30981(m, c+228, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = at
	*I(p.Add(a, v(u(c))+248)) = at + -24
	Fn30981(m, c+228, 1)
	a = m.M
p:
	bu = *I(p.Add(a, v(u(c))+248))
	bv = *I(p.Add(a, v(u(c))+244))
	if bu == bv {
		goto d
	}
	bw = *I(p.Add(a, v(u(c))+252))
	bx = Fn29510(m, 0-Y, bw+-24, f, e, r)
	a = m.M
	if bx != 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+224)) = b(t)
	*B(p.Add(a, v(u(c))+220)) = b(t)
	*I(p.Add(a, v(u(c))+216)) = F
	*I(p.Add(a, v(u(c))+212)) = G
	by = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = by
	bz = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bz
	bA = *I(p.Add(a, v(u(c))+248))
	au = -24
	*I(p.Add(a, v(u(c))+204)) = bA + au
	bB = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bB + au
	*I(p.Add(a, v(u(c))+192)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bC = Fn29511(m, c+64)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+84)) = av
	*I(p.Add(a, v(u(c))+68)) = aN
	*I(p.Add(a, v(u(c))+148)) = av
	*I(p.Add(a, v(u(c))+132)) = aM
	bD = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bD
	b4 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b4
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bE
	b5 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = b5
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	aw = c + 8
	x = Fn40597(m, c+264, c+192, w, aK, r, T)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto q
	}
	bH = m.G0
	ax = 16
	z = bH - ax
	m.G0 = z
	Fn35353(m, z+8, x)
	a = m.M
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = b6
	bI = Fn35354(m, aw, bF)
	a = m.M
	m.G0 = z + ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	az = bJ + bK
	aA = base.I32_div_u_s(az, i(25))
	aB = ay + aA<<2
	bL = *I(p.Add(a, v(u(x))+8))
	if bL != ay {
		goto r
	}
	aC = 0
s:
	*I(p.Add(a, v(u(c))+4)) = aC
	*I(p.Add(a, u(c))) = aB
	b7 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b7
	b8 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b8
	aD = Fn35352(m, c+16)
	a = m.M
	if aD == 0 {
		goto t
	}
	bN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(bN)
t:
	if aD != 0 {
		goto n
	}
	bO = *I(p.Add(a, v(u(c))+252))
	aE = -24
	*I(p.Add(a, v(u(c))+252)) = bO + aE
	bP = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bP + aE
	bQ = *I(p.Add(a, v(u(c))+260))
	aF = 1
	*I(p.Add(a, v(u(c))+260)) = bQ + aF
	Fn30981(m, c+228, aF)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bR + 1
	goto p
c:
	bs = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bs
	goto o
d:
	bS = *I(p.Add(a, v(u(c))+324))
	aG = 24
	*I(p.Add(a, v(u(c))+324)) = bS + aG
	bT = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bT + aG
	bU = *I(p.Add(a, v(u(c))+332))
	aH = 1
	*I(p.Add(a, v(u(c))+332)) = bU + aH
	Fn29670(m, c+300, aH)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bV + 1
	goto l
q:
	return 0
r:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = bM + (az-aA*25)*160
	goto s
}
func Fn40712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, o, R, e, f, q, S, aJ, T, r, aK, U, aL, aM, aN i
	var aO, aP, aQ, aR, V, aS, aT, aU, aV, W, A, C, X, aW, E, F i
	var G, Y, Z, aX, aY, K, aa, g, L, ab, ac, ad, aZ, a0, s, a1 i
	var a2, N, ae, af, a3, a4, a5, ag, O, a6, ah, a7, y, a8, ai, a9 i
	var ba, bb, bc, l, bd, be, bf, bg, bh, bi, bj, aj, k, P, ak, al i
	var am, bk, bl, Q, bm, bn, an, ao, ap, bo, bp, aq, bq, ar, br, bs i
	var as, bt, at, bu, bv, bw, bx, t, by, bz, bA, au, bB, w, bC, av i
	var bD, bE, bF, aw, x, bG, bH, ax, z, bI, ay, bJ, bK, az, aA, aB i
	var bL, bM, aC, aD, bN, bO, aE, bP, bQ, aF, bR, bS, aG, bT, bU, aH i
	var bV, n i
	var bW, bX, bY, bZ, b0, b1, b2, b3 d
	var b4, b5, b6, b7, b8 j
	_, _ = bC, bI
	aI = m.G0
	c = aI - 352
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto b
	}
	bY = *D(p.Add(a, u(e)))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bY, bZ) != 0 {
		q = o
		goto b
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b1 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b0, b1) != 0 {
		q = o
		goto b
	}
	b2 = *D(p.Add(a, v(u(e))+8))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b2, b3) != 0 {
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
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aK = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aL = *I(p.Add(a, v(u(l0))+8))
	aM = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, u(l0)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aO != S {
		goto e
	}
	aP = *I(p.Add(a, v(u(l1))+64))
	aQ = *I(p.Add(a, v(u(l1))+68))
	if u(aP+1) < u(aQ) {
		n = S
		goto a
	}
e:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aR != 1 {
		goto f
	}
	V = 1
	aS = *I(p.Add(a, v(u(l2))+64))
	aT = *I(p.Add(a, v(u(l2))+68))
	if u(aS+V) < u(aT) {
		n = V
		goto a
	}
f:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aV = *I(p.Add(a, v(u(l1))+12))
	W = aU + aV*20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = C
	*I(p.Add(a, v(u(c))+344)) = A
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto g
	}
	E = U + 4
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = G
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+332)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aY
	K = 0
	*I(p.Add(a, v(u(c))+324)) = K
	*I(p.Add(a, v(u(c))+320)) = K
	*I(p.Add(a, v(u(c))+316)) = K
	aa = c + 344
	g = c + 324
	L = c + 320
	ab = c + 316
	ac = c + 332
	ad = c + 328
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aZ + a0*s
	a1 = *I(p.Add(a, u(aa)))
	a2 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a1 + a2*s + s
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ae = N
i:
	af = *I(p.Add(a, u(g)))
	a3 = *I(p.Add(a, u(ab)))
	if af == a3 {
		ag = ae
		goto j
	}
	a4 = Fn29510(m, Z, af, l1+s, f, r)
	a = m.M
	if a4 != 0 {
		goto k
	}
	a5 = *I(p.Add(a, u(L)))
	ag = a5
j:
	*I(p.Add(a, u(g))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+312)) = b(y)
	*I(p.Add(a, v(u(c))+308)) = C
	*I(p.Add(a, v(u(c))+304)) = A
	a8 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = a8
	Fn29670(m, c+300, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = ai
	*I(p.Add(a, v(u(c))+320)) = ai + 24
	Fn29670(m, c+300, 1)
	a = m.M
l:
	a9 = *I(p.Add(a, v(u(c))+320))
	ba = *I(p.Add(a, v(u(c))+316))
	if a9 == ba {
		n = y
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+324))
	bc = Fn29510(m, 0-Z, bb, e, f, r)
	a = m.M
	if bc != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	bd = 1
	*B(p.Add(a, v(u(c))+292)) = b(bd)
	*I(p.Add(a, v(u(c))+288)) = C
	*I(p.Add(a, v(u(c))+284)) = A
	be = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = be
	bf = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = bf
	bg = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bg
	bh = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = bh
	*I(p.Add(a, v(u(c))+264)) = l1
	bi = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bj
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	aj = c + 336
	k = c + 252
	P = c + 248
	ak = c + 244
	al = c + 260
	am = c + 256
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bl = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bk + (l-bl)*Q
	bm = *I(p.Add(a, u(aj)))
	bn = *I(p.Add(a, v(u(l2))+60))
	an = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = bm + (l-bn)*Q + an
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + an
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
m:
	ap = *I(p.Add(a, u(k)))
	bo = *I(p.Add(a, u(ak)))
	if ap == bo {
		goto c
	}
	bp = Fn29510(m, Y, ap+-24, l2+Q, e, r)
	a = m.M
	if bp == 0 {
		goto c
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(al))) = bq + ar
	br = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = br + ar
	goto m
a:
	m.G0 = c + 352
	return n
g:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	E = aW + X*24
	goto h
k:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a6 + ah
	*I(p.Add(a, u(L))) = O
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a7 + ah
	ae = O
	goto i
n:
	n = 0
	goto a
o:
	as = 1
	*B(p.Add(a, v(u(c))+240)) = b(as)
	*I(p.Add(a, v(u(c))+236)) = F
	*I(p.Add(a, v(u(c))+232)) = G
	bt = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bt
	Fn30981(m, c+228, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = at
	*I(p.Add(a, v(u(c))+248)) = at + -24
	Fn30981(m, c+228, 1)
	a = m.M
p:
	bu = *I(p.Add(a, v(u(c))+248))
	bv = *I(p.Add(a, v(u(c))+244))
	if bu == bv {
		goto d
	}
	bw = *I(p.Add(a, v(u(c))+252))
	bx = Fn29510(m, 0-Y, bw+-24, f, e, r)
	a = m.M
	if bx != 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+224)) = b(t)
	*B(p.Add(a, v(u(c))+220)) = b(t)
	*I(p.Add(a, v(u(c))+216)) = F
	*I(p.Add(a, v(u(c))+212)) = G
	by = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = by
	bz = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bz
	bA = *I(p.Add(a, v(u(c))+248))
	au = -24
	*I(p.Add(a, v(u(c))+204)) = bA + au
	bB = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bB + au
	*I(p.Add(a, v(u(c))+192)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bC = Fn29511(m, c+64)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+84)) = av
	*I(p.Add(a, v(u(c))+68)) = aN
	*I(p.Add(a, v(u(c))+148)) = av
	*I(p.Add(a, v(u(c))+132)) = aL
	bD = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bD
	b4 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b4
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bE
	b5 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = b5
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	aw = c + 8
	x = Fn40597(m, c+264, c+192, w, aK, r, T)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto q
	}
	bH = m.G0
	ax = 16
	z = bH - ax
	m.G0 = z
	Fn35353(m, z+8, x)
	a = m.M
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = b6
	bI = Fn35354(m, aw, bF)
	a = m.M
	m.G0 = z + ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	az = bJ + bK
	aA = base.I32_div_u_s(az, i(25))
	aB = ay + aA<<2
	bL = *I(p.Add(a, v(u(x))+8))
	if bL != ay {
		goto r
	}
	aC = 0
s:
	*I(p.Add(a, v(u(c))+4)) = aC
	*I(p.Add(a, u(c))) = aB
	b7 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b7
	b8 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b8
	aD = Fn35352(m, c+16)
	a = m.M
	if aD == 0 {
		goto t
	}
	bN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(bN)
t:
	if aD != 0 {
		goto n
	}
	bO = *I(p.Add(a, v(u(c))+252))
	aE = -24
	*I(p.Add(a, v(u(c))+252)) = bO + aE
	bP = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bP + aE
	bQ = *I(p.Add(a, v(u(c))+260))
	aF = 1
	*I(p.Add(a, v(u(c))+260)) = bQ + aF
	Fn30981(m, c+228, aF)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bR + 1
	goto p
c:
	bs = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bs
	goto o
d:
	bS = *I(p.Add(a, v(u(c))+324))
	aG = 24
	*I(p.Add(a, v(u(c))+324)) = bS + aG
	bT = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bT + aG
	bU = *I(p.Add(a, v(u(c))+332))
	aH = 1
	*I(p.Add(a, v(u(c))+332)) = bU + aH
	Fn29670(m, c+300, aH)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bV + 1
	goto l
q:
	return 0
r:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = bM + (az-aA*25)*160
	goto s
}
func Fn40723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, o, R, e, f, q, S, aJ, T, r, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, U, aT, aU, aV, aW, V, A, C, aX, aY, W, X i
	var aZ, E, F, G, Y, Z, a0, a1, K, aa, g, L, ab, ac, ad, a2 i
	var a3, s, a4, a5, N, ae, af, a6, a7, a8, ag, O, a9, ah, ba, y i
	var bb, ai, bc, bd, be, bf, l, bg, bh, bi, bj, bk, bl, bm, aj, k i
	var P, ak, al, am, bn, bo, Q, bp, bq, an, ao, ap, br, bs, aq, bt i
	var ar, bu, bv, as, bw, at, bx, by, bz, bA, t, bB, bC, bD, au, bE i
	var w, bF, av, bG, bH, bI, aw, x, bJ, bK, ax, z, bL, ay, bM, bN i
	var az, aA, aB, bO, bP, aC, aD, bQ, bR, aE, bS, bT, aF, bU, bV, aG i
	var bW, bX, aH, bY, n i
	var bZ, b0, b1, b2, b3, b4, b5, b6 d
	var b7, b8, b9, ca, cb j
	_, _ = bF, bL
	aI = m.G0
	c = aI - 352
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bZ, b0) != 0 {
		q = o
		goto b
	}
	b1 = *D(p.Add(a, u(e)))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b1, b2) != 0 {
		q = o
		goto b
	}
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b4 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b3, b4) != 0 {
		q = o
		goto b
	}
	b5 = *D(p.Add(a, v(u(e))+8))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b5, b6) != 0 {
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
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aK = *I(p.Add(a, v(u(l0))+16))
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = *I(p.Add(a, v(u(l0))+8))
	aN = *I(p.Add(a, v(u(l0))+4))
	aO = *I(p.Add(a, u(l0)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aP != S {
		goto e
	}
	aQ = *I(p.Add(a, v(u(l1))+64))
	aR = *I(p.Add(a, v(u(l1))+68))
	if u(aQ+1) < u(aR) {
		n = S
		goto a
	}
e:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aS != 1 {
		goto f
	}
	U = 1
	aT = *I(p.Add(a, v(u(l2))+64))
	aU = *I(p.Add(a, v(u(l2))+68))
	if u(aT+U) < u(aU) {
		n = U
		goto a
	}
f:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	aW = *I(p.Add(a, v(u(l1))+12))
	V = aV + aW*20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = C
	*I(p.Add(a, v(u(c))+344)) = A
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aY = *I(p.Add(a, v(u(l2))+12))
	W = aX + aY*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto g
	}
	E = W + 4
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = G
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+332)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = a1
	K = 0
	*I(p.Add(a, v(u(c))+324)) = K
	*I(p.Add(a, v(u(c))+320)) = K
	*I(p.Add(a, v(u(c))+316)) = K
	aa = c + 344
	g = c + 324
	L = c + 320
	ab = c + 316
	ac = c + 332
	ad = c + 328
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = a2 + a3*s
	a4 = *I(p.Add(a, u(aa)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a4 + a5*s + s
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ae = N
i:
	af = *I(p.Add(a, u(g)))
	a6 = *I(p.Add(a, u(ab)))
	if af == a6 {
		ag = ae
		goto j
	}
	a7 = Fn29510(m, Z, af, l1+s, f, r)
	a = m.M
	if a7 != 0 {
		goto k
	}
	a8 = *I(p.Add(a, u(L)))
	ag = a8
j:
	*I(p.Add(a, u(g))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+312)) = b(y)
	*I(p.Add(a, v(u(c))+308)) = C
	*I(p.Add(a, v(u(c))+304)) = A
	bb = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = bb
	Fn29670(m, c+300, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = ai
	*I(p.Add(a, v(u(c))+320)) = ai + 24
	Fn29670(m, c+300, 1)
	a = m.M
l:
	bc = *I(p.Add(a, v(u(c))+320))
	bd = *I(p.Add(a, v(u(c))+316))
	if bc == bd {
		n = y
		goto a
	}
	be = *I(p.Add(a, v(u(c))+324))
	bf = Fn29510(m, 0-Z, be, e, f, r)
	a = m.M
	if bf != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	bg = 1
	*B(p.Add(a, v(u(c))+292)) = b(bg)
	*I(p.Add(a, v(u(c))+288)) = C
	*I(p.Add(a, v(u(c))+284)) = A
	bh = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = bh
	bi = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = bi
	bj = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bj
	bk = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = bk
	*I(p.Add(a, v(u(c))+264)) = l1
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bm
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	aj = c + 336
	k = c + 252
	P = c + 248
	ak = c + 244
	al = c + 260
	am = c + 256
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bn + (l-bo)*Q
	bp = *I(p.Add(a, u(aj)))
	bq = *I(p.Add(a, v(u(l2))+60))
	an = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = bp + (l-bq)*Q + an
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + an
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
m:
	ap = *I(p.Add(a, u(k)))
	br = *I(p.Add(a, u(ak)))
	if ap == br {
		goto c
	}
	bs = Fn29510(m, Y, ap+-24, l2+Q, e, r)
	a = m.M
	if bs == 0 {
		goto c
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(al))) = bt + ar
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = bu + ar
	goto m
a:
	m.G0 = c + 352
	return n
g:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	E = aZ + X*24
	goto h
k:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a9 + ah
	*I(p.Add(a, u(L))) = O
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = ba + ah
	ae = O
	goto i
n:
	n = 0
	goto a
o:
	as = 1
	*B(p.Add(a, v(u(c))+240)) = b(as)
	*I(p.Add(a, v(u(c))+236)) = F
	*I(p.Add(a, v(u(c))+232)) = G
	bw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bw
	Fn30981(m, c+228, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = at
	*I(p.Add(a, v(u(c))+248)) = at + -24
	Fn30981(m, c+228, 1)
	a = m.M
p:
	bx = *I(p.Add(a, v(u(c))+248))
	by = *I(p.Add(a, v(u(c))+244))
	if bx == by {
		goto d
	}
	bz = *I(p.Add(a, v(u(c))+252))
	bA = Fn29510(m, 0-Y, bz+-24, f, e, r)
	a = m.M
	if bA != 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+224)) = b(t)
	*B(p.Add(a, v(u(c))+220)) = b(t)
	*I(p.Add(a, v(u(c))+216)) = F
	*I(p.Add(a, v(u(c))+212)) = G
	bB = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bB
	bC = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bC
	bD = *I(p.Add(a, v(u(c))+248))
	au = -24
	*I(p.Add(a, v(u(c))+204)) = bD + au
	bE = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bE + au
	*I(p.Add(a, v(u(c))+192)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bF = Fn29511(m, c+64)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+84)) = av
	*I(p.Add(a, v(u(c))+68)) = aO
	*I(p.Add(a, v(u(c))+148)) = av
	*I(p.Add(a, v(u(c))+132)) = aM
	bG = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bG
	b7 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b7
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bH
	b8 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = b8
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	aw = c + 8
	x = Fn40597(m, c+264, c+192, w, aK, r, T)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto q
	}
	bK = m.G0
	ax = 16
	z = bK - ax
	m.G0 = z
	Fn35353(m, z+8, x)
	a = m.M
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = b9
	bL = Fn35354(m, aw, bI)
	a = m.M
	m.G0 = z + ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	az = bM + bN
	aA = base.I32_div_u_s(az, i(25))
	aB = ay + aA<<2
	bO = *I(p.Add(a, v(u(x))+8))
	if bO != ay {
		goto r
	}
	aC = 0
s:
	*I(p.Add(a, v(u(c))+4)) = aC
	*I(p.Add(a, u(c))) = aB
	ca = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = ca
	cb = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = cb
	aD = Fn35352(m, c+16)
	a = m.M
	if aD == 0 {
		goto t
	}
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(bQ)
t:
	if aD != 0 {
		goto n
	}
	bR = *I(p.Add(a, v(u(c))+252))
	aE = -24
	*I(p.Add(a, v(u(c))+252)) = bR + aE
	bS = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bS + aE
	bT = *I(p.Add(a, v(u(c))+260))
	aF = 1
	*I(p.Add(a, v(u(c))+260)) = bT + aF
	Fn30981(m, c+228, aF)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bU + 1
	goto p
c:
	bv = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bv
	goto o
d:
	bV = *I(p.Add(a, v(u(c))+324))
	aG = 24
	*I(p.Add(a, v(u(c))+324)) = bV + aG
	bW = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bW + aG
	bX = *I(p.Add(a, v(u(c))+332))
	aH = 1
	*I(p.Add(a, v(u(c))+332)) = bX + aH
	Fn29670(m, c+300, aH)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bY + 1
	goto l
q:
	return 0
r:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = bP + (az-aA*25)*160
	goto s
}
func Fn43148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, V, e, f, aP, g, W, y, X, E, q, r, z, Y, aQ i
	var Z, aR, aS, aT, aU, aV, aa, aW, aX, F, G, K, L, ab, ac, aY i
	var aZ, N, ad, k, O, ae, af, ag, a0, a1, s, a2, a3, P, ah, ai i
	var a4, a5, a6, aj, Q, a7, ak, a8, A, a9, al, ba, bb, bc, bd, C i
	var be, bf, bg, bh, bi, am, bj, bk, an, l, R, ao, ap, aq, bl, bm i
	var t, bn, bo, S, ar, as, bp, bq, br, at, T, bs, au, bt, av, bu i
	var aw, bv, bw, bx, by, w, bz, bA, bB, bC, x, bD, ax, bE, bF, bG i
	var bH, bI, bJ, bK, bL, ay, bM, n, bN, az, aA, bO, bP, bQ, bR, aB i
	var bS, bT, bU, bV, bW, aC, bX, bY, aD, bZ, b0, aE, b1, b2, aF, b3 i
	var o i
	var aG, aH, aI, U, aJ, b4, aK, aL, aM, aN, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bD, bI
	aO = m.G0
	c = aO - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(U, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b4, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		y = W
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		y = W
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		o = 1
		goto a
	}
	X = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	Y = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != X {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = X
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	aa = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+aa) < u(aX) {
		o = aa
		goto a
	}
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aZ
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ad = c + 392
	k = c + 372
	O = c + 368
	ae = c + 364
	af = c + 380
	ag = c + 376
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a0 + a1*s
	a2 = *I(p.Add(a, u(ad)))
	a3 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a2 + a3*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ah = P
j:
	ai = *I(p.Add(a, u(k)))
	a4 = *I(p.Add(a, u(ae)))
	if ai == a4 {
		aj = ah
		goto k
	}
	a5 = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if a5 != 0 {
		goto l
	}
	a6 = *I(p.Add(a, u(O)))
	aj = a6
k:
	*I(p.Add(a, u(k))) = aj
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	a9 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = a9
	Fn30113(m, c+348, A)
	a = m.M
	al = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = al
	*I(p.Add(a, v(u(c))+368)) = al + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	ba = *I(p.Add(a, v(u(c))+368))
	bb = *I(p.Add(a, v(u(c))+364))
	if ba == bb {
		o = A
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+372))
	bd = Fn29994(m, 0-ac, bc, e, f, r)
	a = m.M
	if bd != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	be = 1
	*B(p.Add(a, v(u(c))+308)) = b(be)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bf = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bf
	bg = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bg
	bh = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bh
	bi = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bi
	*I(p.Add(a, v(u(c))+280)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = b9
	am = z + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = ca
	bj = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bk
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	an = c + 384
	l = c + 268
	R = c + 264
	ao = c + 260
	ap = c + 276
	aq = c + 272
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bm = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bl + bm*t
	bn = *I(p.Add(a, u(an)))
	bo = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bn + bo*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	ar = S
n:
	as = *I(p.Add(a, u(l)))
	bp = *I(p.Add(a, u(ao)))
	if as == bp {
		at = ar
		goto o
	}
	bq = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bq != 0 {
		goto p
	}
	br = *I(p.Add(a, u(R)))
	at = br
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+256)) = b(av)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bu = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bu
	Fn30113(m, c+244, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aw
	*I(p.Add(a, v(u(c))+264)) = aw + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bv = *I(p.Add(a, v(u(c))+264))
	bw = *I(p.Add(a, v(u(c))+260))
	if bv == bw {
		goto e
	}
	bx = *I(p.Add(a, v(u(c))+268))
	by = Fn29994(m, 0-ab, bx, f, e, r)
	a = m.M
	if by != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bz = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bz
	bA = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bA
	bB = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bB
	bC = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bC
	*I(p.Add(a, v(u(c))+176)) = l2
	cb = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cb
	cc = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cc
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bD = Fn29995(m, c+48)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+68)) = ax
	*I(p.Add(a, v(u(c))+52)) = aR
	*I(p.Add(a, v(u(c))+132)) = ax
	*I(p.Add(a, v(u(c))+116)) = aQ
	bE = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bE
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = cd
	bF = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bF
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = ce
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bH = *I(p.Add(a, u(q)))
	bI = Fn29978(m, c+280, c+176, x, z, r, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto r
	}
	bK = *I(p.Add(a, u(q)))
	bL = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bL
	*I(p.Add(a, v(u(c))+8)) = bK + (bG - bH)
	ay = c + 8
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	n = bM
s:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if n == bN {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if az == 2 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aA != 2 {
		goto v
	}
u:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 9, 1))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aN = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a7 + ak
	*I(p.Add(a, u(O))) = Q
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a8 + ak
	ah = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bs + au
	*I(p.Add(a, u(R))) = T
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bt + au
	ar = T
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+372))
	aE = 24
	*I(p.Add(a, v(u(c))+372)) = b0 + aE
	b1 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b1 + aE
	b2 = *I(p.Add(a, v(u(c))+380))
	aF = 1
	*I(p.Add(a, v(u(c))+380)) = b2 + aF
	Fn30113(m, c+348, aF)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b3 + 1
	goto m
r:
	return 0
x:
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+268))
	aC = 24
	*I(p.Add(a, v(u(c))+268)) = bW + aC
	bX = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bX + aC
	bY = *I(p.Add(a, v(u(c))+276))
	aD = 1
	*I(p.Add(a, v(u(c))+276)) = bY + aD
	Fn30113(m, c+244, aD)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bZ + 1
	goto q
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	goto x
v:
	switch az + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aA + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aB))) = b(bT)
	goto b
}
func Fn43479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, V, e, f, aP, g, W, y, X, E, q, r, z, Y, aQ i
	var Z, aR, aS, aT, aU, aV, aa, aW, aX, F, G, K, L, ab, ac, aY i
	var aZ, N, ad, k, O, ae, af, ag, a0, a1, s, a2, a3, P, ah, ai i
	var a4, a5, a6, aj, Q, a7, ak, a8, A, a9, al, ba, bb, bc, bd, C i
	var be, bf, bg, bh, bi, am, bj, bk, an, l, R, ao, ap, aq, bl, bm i
	var t, bn, bo, S, ar, as, bp, bq, br, at, T, bs, au, bt, av, bu i
	var aw, bv, bw, bx, by, w, bz, bA, bB, bC, x, bD, ax, bE, bF, bG i
	var bH, bI, bJ, bK, bL, ay, bM, n, bN, az, aA, bO, bP, bQ, bR, aB i
	var bS, bT, bU, bV, bW, aC, bX, bY, aD, bZ, b0, aE, b1, b2, aF, b3 i
	var o i
	var aG, aH, aI, U, aJ, b4, aK, aL, aM, aN, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bD, bI
	aO = m.G0
	c = aO - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(U, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b4, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		y = W
		goto d
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
		y = W
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		o = 1
		goto a
	}
	X = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	Y = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != X {
		goto h
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = X
		goto a
	}
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto i
	}
	aa = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+aa) < u(aX) {
		o = aa
		goto a
	}
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aZ
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ad = c + 392
	k = c + 372
	O = c + 368
	ae = c + 364
	af = c + 380
	ag = c + 376
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a0 + a1*s
	a2 = *I(p.Add(a, u(ad)))
	a3 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a2 + a3*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ah = P
j:
	ai = *I(p.Add(a, u(k)))
	a4 = *I(p.Add(a, u(ae)))
	if ai == a4 {
		aj = ah
		goto k
	}
	a5 = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if a5 != 0 {
		goto l
	}
	a6 = *I(p.Add(a, u(O)))
	aj = a6
k:
	*I(p.Add(a, u(k))) = aj
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	a9 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = a9
	Fn30113(m, c+348, A)
	a = m.M
	al = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = al
	*I(p.Add(a, v(u(c))+368)) = al + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	ba = *I(p.Add(a, v(u(c))+368))
	bb = *I(p.Add(a, v(u(c))+364))
	if ba == bb {
		o = A
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+372))
	bd = Fn29994(m, 0-ac, bc, e, f, r)
	a = m.M
	if bd != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	be = 1
	*B(p.Add(a, v(u(c))+308)) = b(be)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bf = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bf
	bg = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bg
	bh = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bh
	bi = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bi
	*I(p.Add(a, v(u(c))+280)) = l1
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = b9
	am = z + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = ca
	bj = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bk
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	an = c + 384
	l = c + 268
	R = c + 264
	ao = c + 260
	ap = c + 276
	aq = c + 272
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bm = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bl + bm*t
	bn = *I(p.Add(a, u(an)))
	bo = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bn + bo*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	ar = S
n:
	as = *I(p.Add(a, u(l)))
	bp = *I(p.Add(a, u(ao)))
	if as == bp {
		at = ar
		goto o
	}
	bq = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bq != 0 {
		goto p
	}
	br = *I(p.Add(a, u(R)))
	at = br
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+256)) = b(av)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bu = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bu
	Fn30113(m, c+244, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aw
	*I(p.Add(a, v(u(c))+264)) = aw + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bv = *I(p.Add(a, v(u(c))+264))
	bw = *I(p.Add(a, v(u(c))+260))
	if bv == bw {
		goto e
	}
	bx = *I(p.Add(a, v(u(c))+268))
	by = Fn29994(m, 0-ab, bx, f, e, r)
	a = m.M
	if by != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bz = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bz
	bA = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bA
	bB = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bB
	bC = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bC
	*I(p.Add(a, v(u(c))+176)) = l2
	cb = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cb
	cc = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cc
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bD = Fn29995(m, c+48)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+68)) = ax
	*I(p.Add(a, v(u(c))+52)) = aR
	*I(p.Add(a, v(u(c))+132)) = ax
	*I(p.Add(a, v(u(c))+116)) = aQ
	bE = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bE
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = cd
	bF = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bF
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = ce
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bH = *I(p.Add(a, u(q)))
	bI = Fn39649(m, c+280, c+176, x, z, r, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto r
	}
	bK = *I(p.Add(a, u(q)))
	bL = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bL
	*I(p.Add(a, v(u(c))+8)) = bK + (bG - bH)
	ay = c + 8
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	n = bM
s:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if n == bN {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if az == 2 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aA != 2 {
		goto v
	}
u:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 9, 1))) = b(bP)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aN = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a7 + ak
	*I(p.Add(a, u(O))) = Q
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a8 + ak
	ah = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bs + au
	*I(p.Add(a, u(R))) = T
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bt + au
	ar = T
	goto n
e:
	b0 = *I(p.Add(a, v(u(c))+372))
	aE = 24
	*I(p.Add(a, v(u(c))+372)) = b0 + aE
	b1 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b1 + aE
	b2 = *I(p.Add(a, v(u(c))+380))
	aF = 1
	*I(p.Add(a, v(u(c))+380)) = b2 + aF
	Fn30113(m, c+348, aF)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b3 + 1
	goto m
r:
	return 0
x:
	if bV != 0 {
		goto w
	}
	bW = *I(p.Add(a, v(u(c))+268))
	aC = 24
	*I(p.Add(a, v(u(c))+268)) = bW + aC
	bX = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bX + aC
	bY = *I(p.Add(a, v(u(c))+276))
	aD = 1
	*I(p.Add(a, v(u(c))+276)) = bY + aD
	Fn30113(m, c+244, aD)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bZ + 1
	goto q
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	goto x
v:
	switch az + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aA + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bR != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 245 < u((bS+-58)&255) {
		goto b
	}
	bT = 48
	*B(p.Add(a, u(aB))) = b(bT)
	goto b
}
func Fn44146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, e, aY, aZ, a0, a1, a2, a3, a4, ah, a5, a6, a7, ai, a8, C i
	var a9, ba, bb, bc, E, F, w, aj, G, bd, ak, be, al, am, bf, bg i
	var an, bh, bi, ao, bj, ap, bk, f, aq, bl, K, bm, ar, bn, bo, bp i
	var bq, br, L, N, x, as, O, bs, at, bt, au, av, bu, bv, aw, bw i
	var bx, P, by, l, bz, bA, bB, bC, bD, bE, Q, R, y, ax, T, bF i
	var ay, bG, az, aA, bH, bI, aB, bJ, bK, U, bL, g, bM, bN, bO, V i
	var aC, z, W, s, aD, aE, bP, aF, aG, X, bQ, aH, bR, t, bS, bT i
	var bU, Y, Z, A, aI, aa, bV, aJ, bW, aK, aL, bX, bY, aM, bZ, b0 i
	var b1, ab, b2, b3, ac, b4, b5, b6, b7, b8, aN, b9, ca, cb, cc, cd i
	var o, ce, cf, cg, ch, ci, cj, c, ad, r, ck, cl, cm, cn, co, cp i
	var aO, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, q, aP, aQ, aR i
	var cB, ae, aS, cC, cD, n i
	var cE, cF, cG, aT, aU, af, aV, cH, ag, cI j
	var aW d
	_, _ = a3, cx
	aX = m.G0
	e = aX - 80
	m.G0 = e
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8260, 1))))
	if aY != 1 {
		goto l
	}
	aZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 1))) = b(aZ)
	a0 = m.G1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+384)), 0, 4)))
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 6184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = cE
	a2 = *I(p.Add(a, v(u(l1))+v(k[29])))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4))) = l0 + 120
	a3 = Fn45066(m, a2, e+72)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ah = 0
	a5 = *I(p.Add(a, v(u(e))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 48, 4))) = ah
	n = ah
b:
	m.G0 = e + 80
	return n
l:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 1))))
	if a6 != 1 {
		aT = 0
		goto m
	}
	a7 = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(a7+384)), 0, 4)))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 6184, 8)))
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	*J(p.Add(a, v(u(ai))+v(k[30]))) = cG
	aT = cF
m:
	a8 = *I(p.Add(a, v(u(l0))+112))
	C = Fn52007(m, a8, 16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if C != 0 {
		goto n
	}
	ba = *I(p.Add(a, v(u(l0))+184))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 1756, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 52, 4)))
	E = 13117
	F = 0
	w = -40
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[19]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[20]))), 0, 4)))
	if E < G {
		goto e
	}
	if aj+G <= E {
		goto e
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	ak = 2
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+(E-G)<<(uint(ak)%32)+F<<(uint(ak)%32))), 0, 4)))
	am = be
p:
	bf = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 78536
	an = 1
	m.T0[bg].(func(*base.Module, i, i, i, i, i))(m, l1, an, 13117, am, e)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		n = an
		goto b
	}
a:
	return 0
n:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 4)))
	ao = 1
	*I(p.Add(a, v(u(l1))+v(k[31]))) = bi | ao
	bj = i(*B(p.Add(a, v(u(l0))+116)))
	if bj != ao {
		goto q
	}
	ap = Fn9798(m, 120)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ap == 0 {
		goto f
	}
	f = Fn12990(m, ap)
	a = m.M
	aq = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(aq)
	*I(p.Add(a, u(f))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = 0
	*I(p.Add(a, v(u(f))+48)) = aq
	*I(p.Add(a, v(u(f))+44)) = 15060140
	bl = 257
	*H(p.Add(a, v(u(f))+105)) = h(bl)
	*I(p.Add(a, v(u(f))+80)) = 0
	K = 1
	*B(p.Add(a, v(u(f))+103)) = b(K)
	*B(p.Add(a, v(u(f))+64)) = b(K)
	*J(p.Add(a, v(u(f))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	bm = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bm&4096 != 0 {
		goto r
	}
	ar = 3
s:
	*I(p.Add(a, v(u(f))+52)) = ar
	o = f
c:
	ce = Fn9798(m, 264)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = 0
	cg = *I(p.Add(a, v(u(l0))+92))
	ch = *I(p.Add(a, v(u(l0))+96))
	ci = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, e+64, cg, ch, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	cH = *J(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(e))+8)) = cH
	c = Fn12990(m, ce)
	a = m.M
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ag
	ad = 1
	*I(p.Add(a, v(u(c))+136)) = ad
	*B(p.Add(a, v(u(c))+132)) = b(ad)
	*I(p.Add(a, v(u(c))+128)) = ad
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = r
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(r)
	*I(p.Add(a, v(u(c))+180)) = r
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = r
	*J(p.Add(a, v(u(c))+164)) = ag
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(ck)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(r)
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = cI
	cl = *I(p.Add(a, v(u(l0))+184))
	cm = *I(p.Add(a, u(c)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 44, 4)))
	co = m.T0[cn].(func(*base.Module, i, i, i) i)(m, c, cl, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto t
	}
	n = 1
	goto b
u:
	am = 433701
	goto p
e:
	al = w + 4
	if al != 0 {
		F = aj + F
		w = al
		goto o
	}
	goto u
f:
	o = 0
	goto c
q:
	bn = *I(p.Add(a, v(u(l0))+108))
	switch bn {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		n = 0
		goto b
	case 4:
		goto y
	}
r:
	ar = K
	goto s
v:
	aN = Fn9798(m, 128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aN == 0 {
		goto f
	}
	ca = *I(p.Add(a, v(u(l0))+100))
	cb = *I(p.Add(a, v(u(l0))+104))
	cc = Fn11994(m, aN, ca, cb, C, 4, 3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	o = cc
	goto c
y:
	V = *I(p.Add(a, v(u(l0))+104))
	if u(V) < 3 {
		goto z
	}
	aC = *I(p.Add(a, v(u(l0))+100))
	z = 0
	if u(V) < 2 {
		t = z
		goto d
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 65 < W {
		t = z
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 1, 1))))
	if u(W) < u(s) {
		t = z
		goto d
	}
	if 30 < s {
		t = z
		goto d
	}
	aD = W - s
	aE = 9
	bP = base.I32_div_s(aD, aE)
	aF = base.I32_extend16_s(bP)
	aG = -9
	X = 2
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u((aF*aG+aD)<<(uint(X)%32)+i(k[32]))), 0, 4)))
	aH = base.I32_div_u_s(s, aE)
	bR = *I(p.Add(a, base.MemoryEA(m, v(u((aH*aG+s)<<(uint(X)%32)+i(k[32]))), 0, 4)))
	t = base.B2i32(bQ+(aF+aH)<<(uint(X)%32)+bR <= V+-2)
d:
	if t != 0 {
		goto A
	}
z:
	bS = *I(p.Add(a, v(u(l0))+184))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 1756, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 52, 4)))
	Y = 13117
	Z = 0
	A = -40
B:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[19]))), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[20]))), 0, 4)))
	if Y < aa {
		goto g
	}
	if aI+aa <= Y {
		goto g
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	aJ = 2
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV+(Y-aa)<<(uint(aJ)%32)+Z<<(uint(aJ)%32))), 0, 4)))
	aL = bW
C:
	bX = *I(p.Add(a, u(l1)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 78494
	aM = 1
	m.T0[bY].(func(*base.Module, i, i, i, i, i))(m, l1, aM, 13117, aL, e+48)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	n = aM
	goto b
x:
	bB = *I(p.Add(a, v(u(l0))+104))
	if bB == 8 {
		goto D
	}
	bC = *I(p.Add(a, v(u(l0))+184))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 1756, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 52, 4)))
	Q = 13117
	R = 0
	y = -40
E:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[19]))), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[20]))), 0, 4)))
	if Q < T {
		goto h
	}
	if ax+T <= Q {
		goto h
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	ay = 2
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+(Q-T)<<(uint(ay)%32)+R<<(uint(ay)%32))), 0, 4)))
	aA = bG
F:
	bH = *I(p.Add(a, u(l1)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = 78494
	aB = 1
	m.T0[bI].(func(*base.Module, i, i, i, i, i))(m, l1, aB, 13117, aA, e+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	n = aB
	goto b
w:
	bo = *I(p.Add(a, v(u(l0))+104))
	if bo == 8 {
		goto G
	}
	bp = *I(p.Add(a, v(u(l0))+184))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 1756, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 52, 4)))
	L = 13117
	N = 0
	x = -40
H:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[19]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[20]))), 0, 4)))
	if L < O {
		goto i
	}
	if as+O <= L {
		goto i
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	at = 2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+(L-O)<<(uint(at)%32)+N<<(uint(at)%32))), 0, 4)))
	av = bt
I:
	bu = *I(p.Add(a, u(l1)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 78494
	aw = 1
	m.T0[bv].(func(*base.Module, i, i, i, i, i))(m, l1, aw, 13117, av, e+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	n = aw
	goto b
G:
	bx = *I(p.Add(a, v(u(l0))+100))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = aW
	P = Fn9798(m, 136)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if P != 0 {
		l = Fn12990(m, P)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(l))+44)) = 15078284
		aU = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 8))) = aU
		*D(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8))) = aW
		*J(p.Add(a, v(u(l))+120)) = aU
		*I(p.Add(a, u(l))) = 9950068
		bz = 5
		*B(p.Add(a, v(u(l))+98)) = b(bz)
		bA = 1
		*H(p.Add(a, v(u(l))+103)) = h(bA)
		*I(p.Add(a, v(u(l))+80)) = 17
	}
	*I(p.Add(a, v(u(l0))+104)) = 8
	*I(p.Add(a, v(u(l0))+100)) = e + 72
	o = P
	goto c
J:
	av = 433701
	goto I
i:
	au = x + 4
	if au != 0 {
		N = as + N
		x = au
		goto H
	}
	goto J
D:
	bK = *I(p.Add(a, v(u(l0))+100))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = af
	U = Fn9798(m, 128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if U == 0 {
		goto K
	}
	g = Fn12990(m, U)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	aV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 8))) = aV
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = af
	*I(p.Add(a, u(g))) = 9948728
	bM = 8
	*B(p.Add(a, v(u(g))+98)) = b(bM)
	*I(p.Add(a, v(u(g))+80)) = 21
	if af < aV {
		goto j
	}
	bN = i(*B(p.Add(a, v(u(g))+107)))
	if bN&1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(g))+80)) = 22
j:
	bO = 1
	*B(p.Add(a, v(u(g))+103)) = b(bO)
K:
	*I(p.Add(a, v(u(l0))+104)) = 8
	*I(p.Add(a, v(u(l0))+100)) = e + 72
	o = U
	goto c
L:
	aA = 433701
	goto F
h:
	az = y + 4
	if az != 0 {
		R = ax + R
		y = az
		goto E
	}
	goto L
A:
	b0 = Fn9798(m, 176)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+100))
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 1, 1))))
	ac = Fn13165(m, b0, ab+2, b2, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 152, 4)))
	b7 = m.T0[b6].(func(*base.Module, i, i) i)(m, ac, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+104)) = 56
	*I(p.Add(a, v(u(l0))+100)) = b7
	o = ac
	goto c
M:
	aL = 433701
	goto C
g:
	aK = A + 4
	if aK != 0 {
		Z = aI + Z
		A = aK
		goto B
	}
	goto M
t:
	aO = 1
	cq = *I(p.Add(a, v(u(l0))+184))
	cr = Fn12267(m, c, cq, aO)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		n = aO
		goto b
	}
	ct = *I(p.Add(a, v(u(l0))+100))
	cu = *I(p.Add(a, v(u(l0))+104))
	cv = *I(p.Add(a, v(u(l0))+108))
	cw = i(*B(p.Add(a, v(u(l0))+117)))
	cx = Fn12278(m, c, ct, cu, cv, C, 2, cw&1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = i(*B(p.Add(a, v(u(l0))+252)))
	if cz != 0 {
		goto N
	}
	cA = *I(p.Add(a, v(u(l0))+184))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aP == 0 {
		goto k
	}
	aQ = 0
	*I(p.Add(a, u(q))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = aQ
	aR = 18399584
	*I(p.Add(a, v(u(q))+8)) = aR
	*I(p.Add(a, v(u(q))+4)) = aR
	cB = *I(p.Add(a, v(u(q))+16))
	*I(p.Add(a, v(u(q))+12)) = cB
	ae = aP
O:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn9058(m, ae)
	a = m.M
	if aS != 0 {
		ae = aS
		goto O
	}
k:
	n = 0
	goto b
N:
	cC = m.G1
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC+384)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cD)), 6184, 8))) = aT
	goto k
}
func Fn47099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, aE, b, aF, c, aG, aH, aI, aJ, aK, aL, aM, d, aN, R, aO i
	var aP, aQ, T, aR, aS, U, aT, C, V, w, W, aU, X, f, Y, aV i
	var Z, aW, aX, aY, aa, ab, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, D, E, ac, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, ad, ae, br, F, x, af, e, bs, bt, ag i
	var bu, bv, ah, bw, bx, by, bz, bA, bB, bC, G, bD, bE, bF, bG, bH i
	var bI, ai, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, h i
	var bW, bX, aj, bY, bZ, ak, al, b0, b1, b2, b3, b4, b5, b6, b7, am i
	var y, k, an, l, b8, b9, ao, ca, H, ap, cb, aq, z, n, ar, o i
	var cc, cd, as, ce, K, at, cf, L, cg, ch, ci, N, cj, ck, cl, au i
	var av, A, q, aw, r, cm, cn, ax, co, O, ay, cp, az, B, s, aA i
	var t, cq, cr, aB, cs, P, aC, ct i
	var aD, cu, cv, cw, cx, cy, cz, cA, cB j
	_, _, _, _ = aL, bn, bp, bU
	Q = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = Q
	aD = 0
	*J(p.Add(a, v(u(b))+16)) = aD
	*I(p.Add(a, v(u(b))+12)) = Q
	*J(p.Add(a, v(u(b))+4)) = aD
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = Fn46828(m, b+44, aF, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	Fn48681(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	Fn48603(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aJ = Fn47146(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if aJ == 0 {
		goto r
	}
	aL = Fn46829(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
f:
	au = 1
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = b + 4
	av = b + 44
	A = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if q == 0 {
		goto t
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if q == aw {
		O = q
		ay = A
		goto u
	}
	r = aw + -12
v:
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+11)), 0, 1))))
	if -1 < cm {
		goto w
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, cn)
	a = m.M
w:
	if r != q {
		r = r + -12
		goto v
	}
	ax = *I(p.Add(a, u(av)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	O = co
	ay = ax
u:
	*I(p.Add(a, v(u(A))+4)) = q
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	Fn9018(m, O, cp-O)
	a = m.M
t:
	*I(p.Add(a, v(u(b))+44)) = b + 16
	az = b + 44
	B = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if s == 0 {
		goto x
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if s == aA {
		P = s
		aC = B
		goto y
	}
	t = aA + -12
z:
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+11)), 0, 1))))
	if -1 < cq {
		goto A
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, cr)
	a = m.M
A:
	if t != s {
		t = t + -12
		goto z
	}
	aB = *I(p.Add(a, u(az)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	P = cs
	aC = aB
y:
	*I(p.Add(a, v(u(B))+4)) = s
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	Fn9018(m, P, ct-P)
	a = m.M
x:
	m.G0 = b + 96
	return au
g:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 12, 4)))
	m.T0[ck].(func(*base.Module, i))(m, h)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	au = N
	goto s
h:
	N = 0
	goto g
B:
	if b1 != 0 {
		N = ak
		goto g
	}
	L = *I(p.Add(a, v(u(b))+44))
	if L == 0 {
		goto h
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 8, 4)))
	m.T0[ch].(func(*base.Module, i))(m, L)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto h
c:
	b7 = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = b + 4
	am = b + 92
	y = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if k == 0 {
		goto C
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if k == an {
		H = k
		ap = y
		goto D
	}
	l = an + -12
E:
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if -1 < b8 {
		goto F
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, b9)
	a = m.M
F:
	if l != k {
		l = l + -12
		goto E
	}
	ao = *I(p.Add(a, u(am)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	H = ca
	ap = ao
D:
	*I(p.Add(a, v(u(y))+4)) = k
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	Fn9018(m, H, cb-H)
	a = m.M
C:
	*I(p.Add(a, v(u(b))+4)) = b + 16
	aq = b + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if n == 0 {
		goto G
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if n == ar {
		K = n
		at = z
		goto H
	}
	o = ar + -12
I:
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+11)), 0, 1))))
	if -1 < cc {
		goto J
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, cd)
	a = m.M
J:
	if o != n {
		o = o + -12
		goto I
	}
	as = *I(p.Add(a, u(aq)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	K = ce
	at = as
H:
	*I(p.Add(a, v(u(z))+4)) = n
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn9018(m, K, cf-K)
	a = m.M
G:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
a:
	return 0
i:
	h = Fn48532(m, l1, l2)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+44)) = 0
	bX = *I(p.Add(a, v(u(l0))+132))
	aj = 0
	bY = Fn47918(m, bX, h, aj, aj, b+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto j
	}
	ak = 1
	if bY != 0 {
		N = ak
		goto g
	}
	al = *I(p.Add(a, v(u(b))+44))
	if al == 0 {
		goto h
	}
	b0 = *I(p.Add(a, v(u(l0))+132))
	b1 = Fn47920(m, b0, al)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto j
	}
	goto B
d:
	bT = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = Fn46829(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto c
r:
	d = Fn48458(m, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	R = Fn48455(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+-60)), 0, 4)))
	T = R + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	U = m.T0[aS].(func(*base.Module, i) i)(m, T)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	C = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if V == 0 {
		goto k
	}
	w = V
	W = C
K:
	aU = Fn25398(m, w+16, U)
	a = m.M
	X = base.I32_extend8_s(aU)
	if X < 0 {
		goto L
	}
	f = w
M:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(X)>>29)&4)), 0, 4)))
	if Y != 0 {
		w = Y
		W = f
		goto K
	}
	if f == C {
		goto k
	}
	aV = Fn25398(m, U, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aV) {
		Z = f
		goto N
	}
k:
	Z = C
N:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 0
	aX = Fn48002(m, aW, d, b+92)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+92))
	if aX != 0 {
		D = aa
		E = 1
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(b))+40)) = ab
	g = ab
O:
	if g == 0 {
		goto m
	}
	Fn47992(m, b+28, g, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	Fn46373(m, b+16, b+28)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto P
	}
	a4 = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < a4 {
		goto Q
	}
	a5 = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, a5)
	a = m.M
Q:
	Fn47992(m, b+28, g, 3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	Fn46373(m, b+4, b+28)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto R
	}
	bb = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < bb {
		goto S
	}
	bc = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, bc)
	a = m.M
S:
	bd = *I(p.Add(a, v(u(b))+92))
	be = Fn47997(m, bd, b+40)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be != 0 {
		goto m
	}
	bg = *I(p.Add(a, v(u(b))+40))
	g = bg
	goto O
e:
	bP = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto T
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	m.T0[bR].(func(*base.Module, i))(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
T:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto d
L:
	f = W
	goto M
b:
	bN = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+92, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto e
	}
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto e
l:
	ac = 0
	*I(p.Add(a, v(u(b))+92)) = ac
	if D == ac {
		goto U
	}
	bi = Fn47998(m, D)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	Fn9018(m, bi, 12)
	a = m.M
U:
	if d == 0 {
		goto V
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 12, 4)))
	m.T0[bl].(func(*base.Module, i))(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn46829(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if E == 0 {
		goto n
	}
	goto f
m:
	bh = *I(p.Add(a, v(u(b))+92))
	D = bh
	E = base.B2i32(g != 0)
	goto l
P:
	a1 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < a2 {
		goto W
	}
	a3 = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, a3)
	a = m.M
W:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto b
R:
	a8 = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < a9 {
		goto X
	}
	ba = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, ba)
	a = m.M
X:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto b
n:
	ad = *I(p.Add(a, v(u(b))+16))
	ae = *I(p.Add(a, v(u(b))+20))
	if ad == ae {
		goto i
	}
	*I(p.Add(a, v(u(b))+44)) = 0
	br = *I(p.Add(a, v(u(b))+4))
	F = br
	x = ad
	af = ae
Y:
	if x == af {
		goto i
	}
	e = Fn48456(m, l1, l2, x, F)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = *I(p.Add(a, v(u(l0))+132))
	ag = 0
	bu = Fn47921(m, bt, e, ag, ag, b+44)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto o
	}
	if bu != 0 {
		goto p
	}
	ah = *I(p.Add(a, v(u(b))+44))
	if ah == 0 {
		goto q
	}
	bw = *I(p.Add(a, v(u(l0))+132))
	bx = Fn47923(m, bw, ah)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto o
	}
	if bx != 0 {
		goto p
	}
	G = *I(p.Add(a, v(u(b))+44))
	if G == 0 {
		goto q
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 8, 4)))
	m.T0[bE].(func(*base.Module, i))(m, G)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
q:
	*I(p.Add(a, v(u(b))+44)) = 0
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	m.T0[bH].(func(*base.Module, i))(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ai = 12
	bJ = *I(p.Add(a, v(u(b))+20))
	F = F + ai
	x = x + ai
	af = bJ
	goto Y
V:
	bp = Fn46829(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if E != 0 {
		goto f
	}
	goto n
Z:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	m.T0[bL].(func(*base.Module, i))(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto f
p:
	goto Z
o:
	bz = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 12, 4)))
	m.T0[bB].(func(*base.Module, i))(m, e)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto c
j:
	b3 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	m.T0[b5].(func(*base.Module, i))(m, h)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn49960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, x, f, K, d, g, L, N, O, P, Q, R, l, T, c i
	var U, V, W, X, Y, Z, y, h, k, z, n, aa, e, A, B, ab i
	var C, o, ac, ad, ae, af, ag, ah, ai, aj, ak, al, q, am, an, ao i
	var ap, aq, ar, as, at, au, r, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, D, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, E, F i
	var s, G, t, w, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx j
	_, _, _, _, _, _, _, _, _ = aa, af, ao, ay, aI, aQ, aZ, be, bg
	H = m.G0
	b = H - 192
	m.G0 = b
	x = 4
	f = l2 + x
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = K
	g = 0
e:
	if d == l1+x {
		goto h
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if L < 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = N
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = bo
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = R
	l = Fn11138(m, b+28, 9359917)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	c = Fn46546(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto k
	}
	Y = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if y == 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(b))+188))
	k = y
	z = f
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	aa = base.B2i32(n < h)
	if n < h {
		goto n
	}
	e = k
o:
	if n < h {
		goto p
	}
	A = 0
q:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k+A)), 0, 4)))
	if B != 0 {
		k = B
		z = e
		goto m
	}
	if e == f {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ab <= h {
		C = e
		goto r
	}
f:
	C = f
r:
	o = Fn11138(m, b+28, 311932)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 56, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, c, o, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto s
	}
	ak = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < ak {
		goto t
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, al)
	a = m.M
t:
	q = Fn11138(m, b+28, 124291)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(b))+188))
	ao = Fn27152(m, c, q, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto u
	}
	at = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < at {
		goto v
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, au)
	a = m.M
v:
	r = Fn11138(m, b+28, 358470)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 56, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i) i)(m, c, r, C+20)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto w
	}
	aD = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < aD {
		goto x
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, aE)
	a = m.M
x:
	D = Fn23158(m, b+28)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9639(m, b+36, 302663, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	aI = Fn8117(m, aG, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	Fn23159(m, b+16, b+40, b+4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	m.T0[aM].(func(*base.Module, i, i))(m, b+4, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 56, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, l0, b+16, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto y
	}
	a8 = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < a8 {
		goto z
	}
	a9 = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, a9)
	a = m.M
z:
	ba = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < ba {
		goto A
	}
	bb = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bb)
	a = m.M
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 10274676
	*I(p.Add(a, v(u(b))+92)) = 10274716
	*I(p.Add(a, v(u(b))+40)) = 10275044
	*I(p.Add(a, v(u(b))+36)) = 10274696
	bc = i(*S(p.Add(a, v(u(b))+83)))
	if -1 < bc {
		goto B
	}
	bd = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, bd)
	a = m.M
B:
	*I(p.Add(a, v(u(b))+40)) = 9686480
	be = Fn8423(m, b+44)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = Fn8075(m, b+92)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *I(p.Add(a, u(c)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 64, 4)))
	m.T0[bj].(func(*base.Module, i))(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = i(*S(p.Add(a, v(u(b))+187)))
	if -1 < bl {
		goto C
	}
	bm = *I(p.Add(a, v(u(b))+176))
	Fn9058(m, bm)
	a = m.M
C:
	E = g + 1
	F = *I(p.Add(a, v(u(d))+4))
	if F == 0 {
		goto D
	}
	s = F
E:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if G != 0 {
		s = G
		goto E
	}
	d = s
	g = E
	goto e
d:
	a5 = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < a6 {
		goto F
	}
	a7 = *I(p.Add(a, v(u(b))+176))
	Fn9058(m, a7)
	a = m.M
F:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
b:
	return
h:
	m.G0 = b + 192
	return
i:
	O = *I(p.Add(a, v(u(d))+16))
	P = *I(p.Add(a, v(u(d))+20))
	Fn16351(m, b+176, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto j
k:
	V = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < W {
		goto G
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, X)
	a = m.M
G:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto d
n:
	e = z
	goto o
p:
	A = 4
	goto q
a:
	a1 = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto H
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 64, 4)))
	m.T0[a3].(func(*base.Module, i))(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
H:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto d
s:
	ah = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < ai {
		goto I
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aj)
	a = m.M
I:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
u:
	aq = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < ar {
		goto J
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, as)
	a = m.M
J:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
w:
	aA = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < aB {
		goto K
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
K:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
c:
	aY = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = Fn23160(m, D)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
g:
	aV = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aW {
		goto L
	}
	aX = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aX)
	a = m.M
L:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto c
y:
	aS = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aT {
		goto M
	}
	aU = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, aU)
	a = m.M
M:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto g
D:
	t = d
N:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if base.B2i32(t == bn) == 0 {
		t = w
		goto N
	}
	d = w
	g = E
	goto e
}
func Fn51963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, b, h, Q, R, S, T, U, q, V, W, X, e, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, d, aF i
	var r, aG, aH, s, aI, aJ, aK, aL, t, aM, aN, w, aO, aP, x, aQ i
	var aR, y, aS, aT, z, aU, aV, aW, aX, A, aY, aZ, a0, a1, C, a2 i
	var a3, a4, a5, a6, a7, k, a8, D, a9, ba, bb, E, bc, f, bd, F i
	var be, bf, bg, l, bh, G, g, bi, H, bj, bk, bl, n, bm, o, bn i
	var bo, bp, K, bq, br, bs, L, bt, bu, c i
	var N, O j
	_ = W
	P = m.G0
	b = P - 96
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if h == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = h
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = Q
	q = h
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	W = Fn51982(m, q, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(b))+80)) = e
	*I(p.Add(a, v(u(b))+56)) = e
	*I(p.Add(a, v(u(b))+48)) = l0
	N = 0
	*J(p.Add(a, v(u(b))+72)) = N
	*J(p.Add(a, v(u(b))+64)) = N
	*I(p.Add(a, v(u(b))+52)) = l1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+60)) = Y
	Z = Fn51970(m, b+48, 11138660, 11138668)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = e
		goto b
	}
	ab = Fn51970(m, b+48, 11138676, 11138684)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		c = e
		goto b
	}
	ad = Fn51970(m, b+48, 11138692, 11138700)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		c = e
		goto b
	}
	af = Fn51970(m, b+48, 11138708, 11138716)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		c = e
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 1028, 1))))
	if ai != 1 {
		goto h
	}
	aj = Fn51970(m, b+48, 11138724, 11138732)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = e
		goto b
	}
h:
	al = Fn51970(m, b+48, 11138740, 11138748)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = e
		goto b
	}
	an = Fn51970(m, b+48, 11138756, 11138764)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = e
		goto b
	}
	ap = Fn51970(m, b+48, 11138772, 11138780)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = e
		goto b
	}
	ar = Fn51970(m, b+48, 11138788, 11138796)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = e
		goto b
	}
	at = *I(p.Add(a, v(u(l1))+1024))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1028, 1))))
	if au != 1 {
		goto c
	}
	av = Fn51970(m, b+48, 11138804, 11138812)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		c = e
		goto b
	}
	ax = *I(p.Add(a, v(u(l1))+1024))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1028, 1))))
	if ay != 1 {
		goto c
	}
	az = Fn51970(m, b+48, 11138820, 11138828)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		c = e
		goto b
	}
c:
	aB = Fn51970(m, b+48, 11138836, 11138844)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = e
		goto b
	}
	aD = Fn51972(m, b+48, 14840796, 11138652)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		c = e
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(b))+44)) = d
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+12)) = l0
	O = 0
	*J(p.Add(a, v(u(b))+36)) = O
	*J(p.Add(a, v(u(b))+28)) = O
	*I(p.Add(a, v(u(b))+16)) = l1
	aF = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+24)) = aF
	r = 11138700
	aG = Fn51970(m, b+12, r, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		c = d
		goto b
	}
	s = 11138716
	aI = Fn51970(m, b+12, s, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		c = d
		goto b
	}
	aK = *I(p.Add(a, v(u(l1))+1024))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 1028, 1))))
	if aL != 1 {
		goto i
	}
	t = 11138732
	aM = Fn51970(m, b+12, t, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		c = d
		goto b
	}
i:
	w = 11138748
	aO = Fn51970(m, b+12, w, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		c = d
		goto b
	}
	x = 11138764
	aQ = Fn51970(m, b+12, x, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		c = d
		goto b
	}
	y = 11138780
	aS = Fn51970(m, b+12, y, y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = d
		goto b
	}
	z = 11138796
	aU = Fn51970(m, b+12, z, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		c = d
		goto b
	}
	aW = *I(p.Add(a, v(u(l1))+1024))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 1028, 1))))
	if aX != 1 {
		goto d
	}
	A = 11138812
	aY = Fn51970(m, b+12, A, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		c = d
		goto b
	}
	a0 = *I(p.Add(a, v(u(l1))+1024))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 1028, 1))))
	if a1 != 1 {
		goto d
	}
	C = 11138828
	a2 = Fn51970(m, b+12, C, C)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		c = d
		goto b
	}
d:
	a4 = Fn51976(m, b+48, 11138652)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = a4
	a6 = Fn24365(m, b+24, b+92)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		c = d
		goto b
	}
	k = Fn51974(m, b+12, 11138668, b+84)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	D = *I(p.Add(a, v(u(b))+40))
	if D != 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+40)) = k
k:
	f = Fn51974(m, b+12, 11138684, l2+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	F = *I(p.Add(a, v(u(b))+40))
	if F != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+40)) = f
	G = f
m:
	if l3 == 0 {
		o = G
		goto e
	}
	g = Fn51973(m, b+12, 11138700, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	H = *I(p.Add(a, v(u(b))+40))
	if H != 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+40)) = g
	o = g
e:
	if l4 == 0 {
		goto o
	}
	bn = *I(p.Add(a, v(u(b))+16))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 12, 4)))
	bp = *I(p.Add(a, v(u(b))+12))
	K = Fn24362(m, bo, bp, o, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = K
	if K == 0 {
		c = d
		goto b
	}
o:
	br = Fn51975(m, b+12, 11138844)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		c = d
		goto b
	}
	L = Fn51977(m, b+12)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if L == 0 {
		c = d
		goto b
	}
	bu = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4))) = 13
	c = L
b:
	m.G0 = b + 96
	return c
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	S = Fn25541(m, R, b+84, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		c = 0
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	q = U
	goto g
a:
	return 0
j:
	a9 = *I(p.Add(a, v(u(b))+16))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4)))
	bb = *I(p.Add(a, v(u(b))+12))
	E = Fn24362(m, ba, bb, D, k)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = E
	if E == 0 {
		c = d
		goto b
	}
	goto k
l:
	be = *I(p.Add(a, v(u(b))+16))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 12, 4)))
	bg = *I(p.Add(a, v(u(b))+12))
	l = Fn24362(m, bf, bg, F, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = l
	if l == 0 {
		c = d
		goto b
	}
	G = l
	goto m
n:
	bj = *I(p.Add(a, v(u(b))+16))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bl = *I(p.Add(a, v(u(b))+12))
	n = Fn24362(m, bk, bl, H, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = n
	if n == 0 {
		c = d
		goto b
	}
	o = n
	goto e
}
func Fn52458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, h, g, aK, c, ac, aL, k, aM, ad, ae, s, t, aN, T, z i
	var af, aO, U, V, aP, W, ag, aQ, ah, aR, ai, aS, aj, ak, w, d i
	var aT, al, aU, am, an, aV, ao, ap, r, aW, aX, l, x, aY, A, aq i
	var aZ, a0, X, C, e, a1, Y, ar, a2, a3, a4, as, at, a5, au, a6 i
	var a7, D, E, G, av, a8, H, aw, K, n, L, N, a9, y, O, ba i
	var bb, bc, bd, be, Z, P, ax, o, ay, bf, q, Q, az, aA, aa, bg i
	var aB, R, aC, bh, ab, bi, aD, bj, bk, aE, aF i
	var bl, aG, bm, bn j
	var aH, aI, bo f
	aJ = m.G0
	h = aJ - 16
	m.G0 = h
	g = Fn12247(m, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
c:
	d = Fn9012(m, 28)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aG = 0
	*J(p.Add(a, u(l3))) = aG
	al = l3 + 8
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	am = 0
	*I(p.Add(a, u(d))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = aU
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = l1
	aH = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	an = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(an)
	aV = *I(p.Add(a, v(u(l1))+12))
	aI = base.F32_convert_i32_u(aV + an)
	if c == am {
		goto q
	}
	if base.F32_lt(base.F32_mul(aH, base.F32_convert_i32_u(c)), aI) == 0 {
		q = c
		Q = w
		goto d
	}
q:
	ao = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ap = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aI, aH)))
	if u(ap) < u(ao) {
		goto r
	}
	r = ap
s:
	if r == 1 {
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	l = r
f:
	x = *I(p.Add(a, v(u(l1))+4))
	if u(x) < u(l) {
		e = l
		goto u
	}
	if u(x) <= u(l) {
		goto a
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	bo = *F(p.Add(a, v(u(l1))+16))
	A = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aY), bo)))
	if u(x) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(x)) {
		goto g
	}
	if u(A) < 2 {
		goto v
	}
	aq = i(1) << (uint(32-base.I32_clz(A+-1)) % 32)
w:
	X = aq
x:
	if u(X) < u(l) {
		goto y
	}
	C = X
z:
	if u(x) <= u(C) {
		goto a
	}
	if C == 0 {
		goto A
	}
	e = C
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aE)
	*I(p.Add(a, u(l0))) = aF
	m.G0 = h + 16
	return
p:
	ac = base.I32_popcnt(c)
	if 1 < u(ac) {
		goto C
	}
	k = (c + -1) & g
i:
	aM = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aM+k<<2)), 0, 4)))
	if ad == 0 {
		w = k
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae == 0 {
		w = k
		goto c
	}
	s = ae
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(ac) {
		goto F
	}
	T = t & (c + -1)
j:
	if T != k {
		w = k
		goto c
	}
G:
	ak = *I(p.Add(a, u(s)))
	if ak != 0 {
		s = ak
		goto D
	}
	w = k
	goto c
C:
	if u(g) < u(c) {
		k = g
		goto i
	}
	aL = base.I32_rem_u_s(g, c)
	k = aL
	goto i
E:
	z = s + 8
	af = 0
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if U < af {
		goto H
	}
	V = U
I:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if W < 0 {
		goto J
	}
	ag = W
K:
	if V != ag {
		aj = af
		goto L
	}
	aQ = *I(p.Add(a, u(z)))
	if U < 0 {
		goto M
	}
	ah = z
N:
	aR = *I(p.Add(a, u(l2)))
	if W < 0 {
		goto O
	}
	ai = l2
P:
	aS = Fn9463(m, ah, ai, V)
	a = m.M
	aj = base.B2i32(aS == 0)
L:
	if aj == 0 {
		goto G
	}
	aE = 0
	aF = s
	goto h
F:
	if u(t) < u(c) {
		T = t
		goto j
	}
	aN = base.I32_rem_u_s(t, c)
	T = aN
	goto j
H:
	V = aO
	goto I
J:
	ag = aP
	goto K
M:
	ah = aQ
	goto N
O:
	ai = aR
	goto P
d:
	az = *I(p.Add(a, u(l1)))
	aA = az + Q<<2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if aa != 0 {
		goto Q
	}
	bg = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = bg
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(aA))) = l1 + 8
	aB = *I(p.Add(a, u(d)))
	if aB == 0 {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aC = q + -1
	if q&aC != 0 {
		goto R
	}
	ab = R & aC
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(az+ab<<2)), 0, 4))) = d
k:
	aD = 1
	bj = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = bj + aD
	*I(p.Add(a, v(u(h))+4)) = 0
	Fn52471(m, h+4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	aE = aD
	aF = d
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	ay = o + -1
	if o&ay != 0 {
		goto S
	}
	q = o
	Q = ay & g
	goto d
T:
	au = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ar
	if au == 0 {
		D = ar
		goto U
	}
	a6 = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, au, a6<<2)
	a = m.M
	a7 = *I(p.Add(a, u(l1)))
	D = a7
U:
	*I(p.Add(a, v(u(l1))+4)) = e
	if Y == 0 {
		goto V
	}
	base.MemoryFill(m, D, i(0), Y)
V:
	E = *I(p.Add(a, v(u(l1))+8))
	if E == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	av = base.I32_popcnt(e)
	if 1 < u(av) {
		goto W
	}
	H = G & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(D+H<<2)), 0, 4))) = l1 + 8
	aw = *I(p.Add(a, u(E)))
	if aw == 0 {
		goto a
	}
	K = H
	n = aw
	L = E
X:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(av) {
		goto Y
	}
	y = N & (e + -1)
n:
	if y != K {
		goto Z
	}
	Z = K
	P = n
o:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if ax != 0 {
		K = Z
		n = ax
		L = P
		goto X
	}
	goto a
A:
	as = *I(p.Add(a, u(l1)))
	at = 0
	*I(p.Add(a, u(l1))) = at
	if as == at {
		goto aa
	}
	a5 = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, as, a5<<2)
	a = m.M
aa:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
e:
	a3 = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn52471(m, h+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto b
r:
	r = ao
	goto s
t:
	aW = Fn7927(m, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	l = aW
	goto f
g:
	aZ = Fn7927(m, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	X = aZ
	goto x
v:
	aq = A
	goto w
y:
	C = l
	goto z
B:
	Y = e << 2
	ar = Fn9012(m, Y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	goto T
W:
	if u(G) < u(e) {
		H = G
		goto m
	}
	a8 = base.I32_rem_u_s(G, e)
	H = a8
	goto m
Y:
	if u(N) < u(e) {
		y = N
		goto n
	}
	a9 = base.I32_rem_u_s(N, e)
	y = a9
	goto n
Z:
	O = D + y<<2
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ba == 0 {
		*I(p.Add(a, u(O))) = L
		Z = y
		P = n
		goto o
	}
	bb = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = bb
	bc = *I(p.Add(a, u(O)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	*I(p.Add(a, u(n))) = bd
	be = *I(p.Add(a, u(O)))
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = n
	Z = K
	P = L
	goto o
S:
	if !(u(o) <= u(g)) {
		q = o
		Q = g
		goto d
	}
	bf = base.I32_rem_u_s(g, o)
	q = o
	Q = bf
	goto d
Q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(d))) = bi
	*I(p.Add(a, u(aa))) = d
	goto k
R:
	if u(R) < u(q) {
		ab = R
		goto l
	}
	bh = base.I32_rem_u_s(R, q)
	ab = bh
	goto l
}
func Fn52673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, g, c, aU, ai, t, aV, w, aW, aX, O, x, P, n, f, aY i
	var aZ, a0, Q, R, aj, a1, d, a2, y, o, ak, T, al, am, V, a3 i
	var z, an, ao, ap, a4, a5, a6, a7, aq, a8, a9, A, q, ar, W, as i
	var at, X, ba, C, au, av, aw, bb, bc, bd, be, ax, bf, bg, D, r i
	var ay, Y, az, aA, Z, aB, bh, bi, bj, E, F, bk, G, s, aC, aa i
	var aD, aE, ab, ac, bl, aF, aG, bm, bn, aH, bo, bp, bq, br, K, L i
	var N, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, e i
	var ad, aI, aJ, bC, bD, bE, aK, aL, aM, bF, k, bG, bH, aN, aO, bI j
	var l, bJ, bK, aP, aQ, bL, ae, af, aR, aS, bM, ag, bN, ah, bO, bP j
	aT = m.G0
	g = aT - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	c = Fn52576(m, l0, g+12, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = ai
	*H(p.Add(a, v(u(c))+104)) = h(ai)
	*J(p.Add(a, v(u(c))+96)) = 0
	*I(p.Add(a, u(c))) = 11147656
	t = Fn9646(m, c+112, 9359917)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = 0
	w = Fn9646(m, c+136, 9359917)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	base.MemoryFill(m, c+152, i(0), i(36))
	aX = i(*B(p.Add(a, v(u(c))+82)))
	if aX != 1 {
		goto m
	}
	ad = *J(p.Add(a, v(u(c))+24))
	O = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, v(u(c))+8))
	P = O - x
	aI = base.I64_extend_i32_s(P)
	if v(aI) < v(ad) {
		goto n
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	e = 0
a:
	*B(p.Add(a, v(u(c))+82)) = b(e)
m:
	m.G0 = g + 16
	return c
c:
	return 0
f:
	bB = *I(p.Add(a, v(u(c))+32))
	e = base.B2i32(bB == 0)
	goto a
g:
	*J(p.Add(a, v(u(c))+96)) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	e = f
	goto a
e:
	bx = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < by {
		goto o
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bA = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto c
n:
	n = x + P
	*I(p.Add(a, v(u(c))+12)) = n
	f = 0
	aY = *I(p.Add(a, v(u(c))+32))
	if aY != 0 {
		e = f
		goto a
	}
	aJ = ad - aI
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 18, 1))))
	if a0 != 6 {
		goto p
	}
	if u(O) < u(x) {
		goto h
	}
	if v(aJ) < 4 {
		goto h
	}
	bC = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	Q = 4
	aK = bC
q:
	*J(p.Add(a, v(u(c))+96)) = aK
	R = n + Q
	*I(p.Add(a, v(u(c))+12)) = R
	if 1 < v(ad-base.I64_extend_i32_s(P+Q)) {
		goto r
	}
	aj = 0
	*H(p.Add(a, v(u(c))+104)) = h(aj)
	*I(p.Add(a, v(u(c))+32)) = 163899
	e = aj
	goto a
p:
	if u(O) < u(x) {
		goto g
	}
	if v(aJ) < 6 {
		goto g
	}
	bD = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	bE = j(*H(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 2))))
	Q = 6
	aK = bD | bE<<32
	goto q
h:
	*J(p.Add(a, v(u(c))+96)) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
	e = f
	goto a
r:
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	*H(p.Add(a, v(u(c))+104)) = h(a1)
	*I(p.Add(a, v(u(c))+12)) = R + 2
	d = c + 8
	a2 = m.G0
	y = a2 - 16
	m.G0 = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ak = *I(p.Add(a, u(d)))
	if u(o) < u(ak) {
		goto s
	}
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	aM = base.I64_extend_i32_s(o - ak)
	if aL != aM {
		goto t
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
	k = 0
i:
	m.G0 = y + 16
	*J(p.Add(a, v(u(c))+128)) = k
	a3 = *I(p.Add(a, v(u(c))+32))
	if a3 != 0 {
		e = f
		goto a
	}
	if v(k) < 193 {
		goto u
	}
	*I(p.Add(a, v(u(c))+32)) = 331252
	e = f
	goto a
b:
	bt = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))))
	if -1 < bu {
		goto v
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bw = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto e
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = o
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if T == 253 {
		goto w
	}
	al = 9
x:
	if T == 252 {
		goto y
	}
	am = al
z:
	if u(T) < 252 {
		goto A
	}
	V = am
B:
	if !(v(base.I64_extend_i32_u(V)) <= v(aL-aM)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
		k = 0
		goto i
	}
	bF = Fn52249(m, y+12)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = o + V
	k = bF
	goto i
w:
	al = 4
	goto x
y:
	am = 3
	goto z
A:
	V = 1
	goto B
u:
	z = *I(p.Add(a, v(u(c))+12))
	an = *I(p.Add(a, v(u(c))+8))
	if u(z) < u(an) {
		goto C
	}
	bG = *J(p.Add(a, v(u(c))+24))
	if v(k) < v(bG-base.I64_extend_i32_s(z-an)) {
		goto D
	}
C:
	*I(p.Add(a, v(u(c))+32)) = 163862
	e = f
	goto a
D:
	ao = base.I32_wrap_i64(k)
	*I(p.Add(a, v(u(c))+12)) = z + ao + 1
	ap = Fn9782(m, g, z, ao)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < a5 {
		goto E
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a7 = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
E:
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bH
	aq = 8
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ap+aq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+aq)), 0, 4))) = a8
	a9 = m.G0
	A = a9 - 16
	m.G0 = A
	q = *I(p.Add(a, v(u(d))+4))
	ar = *I(p.Add(a, u(d)))
	if u(q) < u(ar) {
		goto F
	}
	aN = *J(p.Add(a, v(u(d))+16))
	aO = base.I64_extend_i32_s(q - ar)
	if aN != aO {
		goto G
	}
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
	l = 0
j:
	m.G0 = A + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = l
	ba = *I(p.Add(a, v(u(c))+32))
	if ba != 0 {
		e = f
		goto a
	}
	if v(l) < 193 {
		goto H
	}
	*I(p.Add(a, v(u(c))+32)) = 331281
	e = f
	goto a
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = q
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if W == 253 {
		goto I
	}
	as = 9
J:
	if W == 252 {
		goto K
	}
	at = as
L:
	if u(W) < 252 {
		goto M
	}
	X = at
N:
	if !(v(base.I64_extend_i32_u(X)) <= v(aN-aO)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
		l = 0
		goto j
	}
	bI = Fn52249(m, A+12)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = q + X
	l = bI
	goto j
I:
	as = 4
	goto J
K:
	at = 3
	goto L
M:
	X = 1
	goto N
H:
	C = *I(p.Add(a, v(u(c))+12))
	au = *I(p.Add(a, v(u(c))+8))
	if u(C) < u(au) {
		goto O
	}
	bJ = *J(p.Add(a, v(u(c))+24))
	if v(l) < v(bJ-base.I64_extend_i32_s(C-au)) {
		goto P
	}
O:
	*I(p.Add(a, v(u(c))+32)) = 163862
	e = f
	goto a
P:
	av = base.I32_wrap_i64(l)
	*I(p.Add(a, v(u(c))+12)) = C + av + 1
	aw = Fn9782(m, g, C, av)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < bc {
		goto Q
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	be = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, bd, be&2147483647)
	a = m.M
Q:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = bK
	ax = 8
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aw+ax)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+ax)), 0, 4))) = bf
	bg = m.G0
	D = bg - 16
	m.G0 = D
	r = *I(p.Add(a, v(u(d))+4))
	ay = *I(p.Add(a, u(d)))
	if u(r) < u(ay) {
		goto R
	}
	aP = *J(p.Add(a, v(u(d))+16))
	aQ = base.I64_extend_i32_s(r - ay)
	if aP != aQ {
		goto S
	}
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
	ae = 0
k:
	m.G0 = D + 16
	aB = base.I32_wrap_i64(ae)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = aB
	bh = *I(p.Add(a, v(u(c))+32))
	if bh != 0 {
		e = f
		goto a
	}
	Fn52660(m, d, c+164, aB, 16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *I(p.Add(a, v(u(c))+32))
	if bj != 0 {
		e = f
		goto a
	}
	af = *J(p.Add(a, v(u(c))+24))
	E = *I(p.Add(a, v(u(c))+12))
	F = *I(p.Add(a, v(u(c))+8))
	if u(E) < u(F) {
		ah = af
		K = E
		L = F
		goto d
	}
	if af == base.I64_extend_i32_s(E-F) {
		ah = af
		K = E
		L = F
		goto d
	}
	bk = m.G0
	G = bk - 16
	m.G0 = G
	s = *I(p.Add(a, v(u(d))+4))
	aC = *I(p.Add(a, u(d)))
	if u(s) < u(aC) {
		goto T
	}
	aR = *J(p.Add(a, v(u(d))+16))
	aS = base.I64_extend_i32_s(s - aC)
	if aR != aS {
		goto U
	}
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
	ag = 0
l:
	m.G0 = G + 16
	ac = base.I32_wrap_i64(ag)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = ac
	bl = *I(p.Add(a, v(u(c))+32))
	if bl != 0 {
		e = f
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+160))
	if u(ac) <= u(aF<<2) {
		goto V
	}
	*I(p.Add(a, v(u(c))+32)) = 363035
	e = f
	goto a
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = r
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Y == 253 {
		goto W
	}
	az = 9
X:
	if Y == 252 {
		goto Y
	}
	aA = az
Z:
	if u(Y) < 252 {
		goto aa
	}
	Z = aA
ab:
	if !(v(base.I64_extend_i32_u(Z)) <= v(aP-aQ)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
		ae = 0
		goto k
	}
	bL = Fn52249(m, D+12)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = r + Z
	ae = bL
	goto k
W:
	az = 4
	goto X
Y:
	aA = 3
	goto Z
aa:
	Z = 1
	goto ab
d:
	if u(K) < u(L) {
		goto ac
	}
	N = L - K + base.I32_wrap_i64(ah)
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = N
	if N != 0 {
		goto ae
	}
	e = 1
	goto a
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4))) = s
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aa == 253 {
		goto af
	}
	aD = 9
ag:
	if aa == 252 {
		goto ah
	}
	aE = aD
ai:
	if u(aa) < 252 {
		goto aj
	}
	ab = aE
ak:
	if !(v(base.I64_extend_i32_u(ab)) <= v(aR-aS)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 163899
		ag = 0
		goto l
	}
	bM = Fn52249(m, G+12)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = s + ab
	ag = bM
	goto l
af:
	aD = 4
	goto ag
ah:
	aE = 3
	goto ai
aj:
	ab = 1
	goto ak
V:
	aG = 0
	Fn52660(m, d, c+172, ac, aG)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *I(p.Add(a, v(u(c))+32))
	if bn != 0 {
		e = aG
		goto a
	}
	aH = 0
	Fn52660(m, d, c+176, i(u(aF+7)>>3), aH)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	bp = *I(p.Add(a, v(u(c))+32))
	if bp != 0 {
		e = aH
		goto a
	}
	bq = *I(p.Add(a, v(u(c))+8))
	br = *I(p.Add(a, v(u(c))+12))
	bN = *J(p.Add(a, v(u(c))+24))
	ah = bN
	K = br
	L = bq
	goto d
ac:
	N = 0
	goto ad
ae:
	Fn52660(m, d, c+184, N, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn53550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, b, ah, r, G, H, d, s, t, K, L, ai, N, w, x, aj i
	var ak, O, P, e, al, Q, am, an, ao, f, ap, R, aq, T, ar, as i
	var at, au, av, aw, ax, ay, az, aA, U, aB, aC, aD, V, aE, c, aF i
	var aG, g, aH, W, aI, h, aJ, X, aK, l, aL, n, y, z, A, C i
	var Y, Z, aa, ab, ac, D, aM, aN, aO, aP, o, aQ, E, aR, aS, aT i
	var q, aU, ad, aV, ae, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, F i
	var af, bH, bI, bJ, bK, bL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = am, ap, ar, au, aB, aH, aJ, aR, aU, aW, aY, a1, bo, bz
	ag = m.G0
	b = ag - 240
	m.G0 = b
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ah != 0 {
		goto m
	}
	r = *I(p.Add(a, u(l2)))
	if r == 0 {
		goto n
	}
	if l3 == -1 {
		goto o
	}
	if u(l1) <= u(l0+6) {
		F = 0
		goto i
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+232)), 0, 4))) = G
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 4))) = G
	*J(p.Add(a, v(u(b))+208)) = af
	if u(r+50800016) < 50800000 {
		w = 1
		goto j
	}
	H = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if d == H {
		w = H
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, u(d)))
	if s != t {
		goto p
	}
	N = 0
q:
	w = N
j:
	x = Fn53551(m, l0+4, l1, w^1, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if x != 0 {
		goto r
	}
	ak = *I(p.Add(a, v(u(b))+212))
	O = i(*S(p.Add(a, v(u(b))+219)))
	if O < 0 {
		goto s
	}
	P = O
t:
	if P == 0 {
		goto d
	}
	e = Fn52838(m, b+56, 1, 12180)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	Q = e + 4
	am = Fn9639(m, Q, 1544906, 38)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto k
	}
	ao = *I(p.Add(a, v(u(b))+208))
	f = i(*S(p.Add(a, v(u(b))+219)))
	ap = base.B2i32(f < 0)
	if f < 0 {
		goto u
	}
	R = b + 208
v:
	aq = *I(p.Add(a, v(u(b))+212))
	if f < 0 {
		goto w
	}
	T = f
x:
	ar = Fn9639(m, Q, R, T)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto k
	}
	bz = Fn59015(m, e)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
d:
	bB = i(*S(p.Add(a, v(u(b))+219)))
	if -1 < bB {
		goto y
	}
	bC = *I(p.Add(a, v(u(b))+208))
	bD = *I(p.Add(a, v(u(b))+216))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
y:
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 235, 1))))
	if -1 < bE {
		F = x
		goto i
	}
	bF = *I(p.Add(a, v(u(b))+224))
	bG = *I(p.Add(a, v(u(b))+232))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
	F = x
i:
	m.G0 = b + 240
	return F
f:
	bw = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bw {
		goto d
	}
	bx = *I(p.Add(a, v(u(b))+40))
	by = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bx, by&2147483647)
	a = m.M
	goto d
e:
	bq = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < bq {
		goto z
	}
	br = *I(p.Add(a, v(u(b))+12))
	bs = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, br, bs&2147483647)
	a = m.M
z:
	bt = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bt {
		goto f
	}
	bu = *I(p.Add(a, v(u(b))+24))
	bv = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
	goto f
A:
	bo = Fn59015(m, o)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	goto e
o:
	Fn58989(m, 983075, 512239, 10354)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 951427, 512239, 10352)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1088371, 512239, 10349)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	be = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 219, 1))))
	if -1 < bf {
		goto B
	}
	bg = *I(p.Add(a, v(u(b))+208))
	bh = *I(p.Add(a, v(u(b))+216))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
B:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 235, 1))))
	if -1 < bi {
		goto C
	}
	bj = *I(p.Add(a, v(u(b))+224))
	bk = *I(p.Add(a, v(u(b))+232))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
b:
	return 0
p:
	K = Fn9494(m, t, r, (s-t)>>2)
	a = m.M
	if K != 0 {
		goto D
	}
	L = s
E:
	ai = *I(p.Add(a, v(u(d))+4))
	N = base.B2i32(L != ai)
	goto q
D:
	L = K
	goto E
r:
	if l4 != 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	ax = *I(p.Add(a, u(l2)))
	Fn53443(m, b+40, aw+72, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(b))+52))
	if az == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+24)) = 0
	aA = *I(p.Add(a, u(l2)))
	U = 0
	aB = Fn53548(m, aA, U, U, b+24, b+224)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	Fn53432(m, b+12, b+224, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(b))+52))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	c = *I(p.Add(a, u(V)))
	if aE-c == 12 {
		goto F
	}
	Fn58989(m, 1076670, 512239, 10406)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	P = ak
	goto t
k:
	at = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn59015(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
u:
	R = ao
	goto v
w:
	T = aq
	goto x
g:
	a7 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < a8 {
		goto G
	}
	a9 = *I(p.Add(a, v(u(b))+24))
	ba = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
G:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bb {
		goto H
	}
	bc = *I(p.Add(a, v(u(b))+40))
	bd = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
c:
	a3 = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < a4 {
		goto I
	}
	a5 = *I(p.Add(a, v(u(b))+12))
	a6 = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto g
F:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aH = base.B2i32(g < 0)
	if g < 0 {
		goto J
	}
	W = c
K:
	aI = *I(p.Add(a, v(u(b))+12))
	h = i(*S(p.Add(a, v(u(b))+23)))
	aJ = base.B2i32(h < 0)
	if h < 0 {
		goto L
	}
	X = b + 12
M:
	aK = *I(p.Add(a, v(u(b))+16))
	if h < 0 {
		goto N
	}
	l = h
O:
	aL = *I(p.Add(a, v(u(c))+4))
	if g < 0 {
		goto P
	}
	n = g
Q:
	if u(l) < u(n) {
		goto R
	}
	y = n
S:
	z = 0
	if y == z {
		D = z
		goto l
	}
	A = W
	C = X
	Y = y
T:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if Z != aa {
		goto U
	}
	ab = 1
	ac = Y + -1
	if ac != 0 {
		A = A + ab
		C = C + ab
		Y = ac
		goto T
	}
	D = z
l:
	if n != l {
		goto e
	}
	if D != 0 {
		goto e
	}
	aM = *I(p.Add(a, k[33]))
	aN = *I(p.Add(a, u(l2)))
	aO = Fn53533(m, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO == 10 {
		goto e
	}
	o = Fn52838(m, b+56, 3, 12181)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	E = o + 4
	aR = Fn9639(m, E, 1496770, 8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto h
	}
	aT = *I(p.Add(a, v(u(b))+12))
	q = i(*S(p.Add(a, v(u(b))+23)))
	aU = base.B2i32(q < 0)
	if q < 0 {
		goto V
	}
	ad = b + 12
W:
	aV = *I(p.Add(a, v(u(b))+16))
	if q < 0 {
		goto X
	}
	ae = q
Y:
	aW = Fn9639(m, E, ad, ae)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto h
	}
	aY = Fn9639(m, E, 1507706, 9)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	goto A
J:
	W = aG
	goto K
L:
	X = aI
	goto M
N:
	l = aK
	goto O
P:
	n = aL
	goto Q
R:
	y = l
	goto S
U:
	D = Z - aa
	goto l
h:
	a0 = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = Fn59015(m, o)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto c
V:
	ad = aT
	goto W
X:
	ae = aV
	goto Y
}
func Fn54078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, O, t, aJ, P, C, w, Q, aK, aL, aM, R, T, V, x i
	var W, X, Y, D, Z, aa, ab, E, F, G, ac, ad, ae, af, aN, aO i
	var aP, aQ, aR, aS, n, aT, ag, ah, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, o, a4, ai, a5, a6, a7, a8, a9, aj, ba, bb, bc, y, ak i
	var bd, al, be, bf, am, bg, bh, bi, bj, an, bk, bl, bm, bn, ao, bo i
	var z, K, bp, bq, br, bs, bt, bu, bv, bw, bx, by, e, bz, bA, bB i
	var ap, bC, bD, aq, bE, bF, f, bG, bH, ar, A, bI, bJ, bK, as, at i
	var bL, d, q, au, av, bM, bN, aw, bO, ax, ay, bP, bQ, bR, L, r i
	var az, aA, bS, bT, bU, aB, aC, bV, bW, bX, bY, aD, bZ, b0, b1, b2 i
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf, N, cg i
	var ch, ci, g i
	var aF, cj, ck, cl, cm, aG, cn, co, s, l, cp, aH, cq, cr j
	_, _, _, _, _, _, _, _, _ = aK, be, bM, bP, bS, bV, b1, b8, ce
	aI = m.G0
	c = aI - 1168
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if O&4096 == 0 {
		goto m
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = t
	Fn54887(m, t, t, c+1164, l0, t)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+1164))
	if P != -1 {
		goto n
	}
	g = 11
b:
	m.G0 = c + 1168
	return g
c:
	bz = Fn57587(m, e, c+1147, c+1148)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto o
	}
	bB = i(*B(p.Add(a, v(u(c))+1147)))
	if bB != 1 {
		goto p
	}
	Fn9058(m, e)
	a = m.M
	g = 42
	goto b
q:
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bt {
		goto r
	}
	bu = *I(p.Add(a, u(n)))
	bv = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
r:
	bw = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bw {
		e = ah
		goto c
	}
	bx = *I(p.Add(a, v(u(c))+8))
	by = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bx, by&2147483647)
	a = m.M
	e = ah
	goto c
s:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bq {
		e = ai
		goto c
	}
	br = *I(p.Add(a, u(o)))
	bs = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
	e = ai
	goto c
m:
	aj = 10
	if O&384 != 256 {
		g = aj
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 4)))
	bb = Fn52798(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ak = *I(p.Add(a, v(u(l2))+264))
	if ak == 0 {
		goto h
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 6321, 1))))
	if bd == 0 {
		goto h
	}
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18515124, 4)))
	if al != 0 {
		K = al
		goto f
	}
	be = 0
	bf = *I(p.Add(a, k[34]))
	am = Fn58580(m, bf, -1, 3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, k[35])) = am
	z = am
i:
	if z != 0 {
		K = z
		goto f
	}
	g = 23
	goto b
a:
	return 0
n:
	*I(p.Add(a, v(u(l0))+36)) = P
	C = *I(p.Add(a, v(u(l0))+48))
	w = C & 255
	Q = i(u(w)>>1) & 15
	if Q != 0 {
		goto t
	}
	aF = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	V = base.I32_wrap_i64(aF) & 131071
	x = base.I32_wrap_i64(j(v(aF) >> 32))
u:
	W = w & 32
	if w&128 != 0 {
		goto v
	}
	X = i(u(W) >> 5)
w:
	Y = x & 131071
	if Y == 16384 {
		E = 0
		goto x
	}
	D = 10
	Z = 0
y:
	aa = Z + 64
	ab = 1
	if u(ab<<(uint(D)%32)) < u(Y) {
		D = D + ab
		Z = aa
		goto y
	}
	E = aa
x:
	if X != 0 {
		goto z
	}
	F = E
A:
	if x&131072 == 0 {
		af = F
		goto B
	}
	G = 10
	ac = 0
C:
	ad = ac + 2
	ae = 1
	if u(ae<<(uint(G)%32)) < u(V) {
		G = G + ae
		ac = ad
		goto C
	}
	af = ad | F
B:
	if C&64 == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	Fn53926(m, c+1152, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	aO = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aO {
		goto E
	}
	aP = *I(p.Add(a, v(u(c))+8))
	aQ = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
E:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c+1160)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aR
	cj = *J(p.Add(a, v(u(c))+1152))
	*J(p.Add(a, v(u(c))+8)) = cj
	aS = *I(p.Add(a, v(u(l0))+20))
	n = Fn9646(m, c+1152, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto g
	}
	ag = 1
	ah = Fn53440(m, c+8, n, ag, ag)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto F
	}
	goto q
t:
	aK = 0
	aL = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	R = (aL | aM<<16) & 131071
	if R != 0 {
		goto G
	}
	T = 147456
H:
	V = i(512) << (uint(Q) % 32) & 130048
	x = T
	goto u
G:
	T = R | 131072
	goto H
v:
	X = base.B2i32(W != 0) & i(u(x&131072)>>17)
	goto w
z:
	F = E | 33
	goto A
D:
	a3 = *I(p.Add(a, v(u(l0))+20))
	o = Fn9646(m, c+8, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ai = Fn52979(m, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto I
	}
	goto s
g:
	aZ = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < a0 {
		goto J
	}
	a1 = *I(p.Add(a, v(u(c))+8))
	a2 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
F:
	aV = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aW {
		goto K
	}
	aX = *I(p.Add(a, u(n)))
	aY = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto g
I:
	a6 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a7 {
		goto L
	}
	a8 = *I(p.Add(a, u(o)))
	a9 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
f:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, v(u(l0))+36)) = bp
	g = aj
	goto b
h:
	bh = i(*B(p.Add(a, v(u(l0))+49)))
	if bh&128 == 0 {
		goto M
	}
	bi = Fn54080(m, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	z = bi
	goto i
M:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if an != 0 {
		K = an
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515120, 4)))
	bl = *I(p.Add(a, u(y)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 264, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 6208, 4)))
	ao = Fn58580(m, bk, bn, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(y))+16)) = ao
	z = ao
	goto i
j:
	cg = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < cg {
		g = N
		goto b
	}
	ch = *I(p.Add(a, u(f)))
	ci = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
	g = N
	goto b
k:
	ce = Fn53157(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	N = aE
	goto j
o:
	Fn9058(m, e)
	a = m.M
	g = 100
	goto b
p:
	ap = 0
	bC = *I(p.Add(a, k[36]))
	bD = *I(p.Add(a, v(u(c))+1164))
	aq = Fn57175(m, bC, l2, l0, bD, e, ap, ap)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aq != 10 {
		Fn9058(m, e)
		a = m.M
		g = aq
		goto b
	}
	bF = *I(p.Add(a, v(u(l0))+20))
	f = Fn9646(m, c+1152, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn54122(m, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	ar = 7
	if l1 == 0 {
		A = ar
		goto l
	}
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	if aG == 0 {
		A = ar
		goto l
	}
	cn = j(*U(p.Add(a, k[37])))
	co = base.I64_div_u_s(aG, cn)
	A = base.I32_wrap_i64(co)
l:
	bI = *I(p.Add(a, v(u(c))+1164))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if bK < 0 {
		goto N
	}
	as = f
O:
	at = Fn53469(m, bI, as, e, i(u(C)>>3)&8192|(af|w<<4&3072), A)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	Fn9058(m, e)
	a = m.M
	if at != 10 {
		N = at
		goto j
	}
	d = c + 8
	q = 0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	au = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 540, 4))) = q
	*J(p.Add(a, v(u(d))+532)) = s
	av = c + 28
	*I(p.Add(a, v(u(d))+4)) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = q
	*I(p.Add(a, u(au))) = av
	bM = 12
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aw = 1
	bO = bN + aw
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bO))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = s
	ax = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4))) = q
	*J(p.Add(a, v(u(d))+1076)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = q
	ay = c + 572
	*I(p.Add(a, v(u(d))+548)) = ay
	*I(p.Add(a, u(ax))) = ay
	bP = 556
	bQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bR = bQ + aw
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bR))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1092, 4))) = q
	*B(p.Add(a, v(u(d))+1090)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1104, 4))) = q
	L = 1
	r = 0
	l = 0
	*J(p.Add(a, v(u(d))+544)) = l
	az = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(L)
	*I(p.Add(a, v(u(d))+1084)) = r
	*J(p.Add(a, v(u(d))+1076)) = l
	aA = c + 572
	*I(p.Add(a, v(u(d))+548)) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = r
	*I(p.Add(a, u(az))) = aA
	bS = 556
	bT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bU = bT + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bU))
	*J(p.Add(a, u(d))) = l
	aB = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = r
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	aC = c + 28
	*I(p.Add(a, v(u(d))+4)) = aC
	*I(p.Add(a, u(aB))) = aC
	bV = 12
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bX = bW + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bX))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(r)
	*B(p.Add(a, v(u(d))+1090)) = b(r)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bY = *I(p.Add(a, v(u(l0))+36))
	aD = Fn53285(m, bY, A, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	if aD == 0 {
		goto P
	}
	b0 = *I(p.Add(a, v(u(l0))+36))
	if l1 != 0 {
		goto Q
	}
	aH = 0
R:
	b1 = Fn53510(m, b0, aH)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
P:
	Fn57561(m, d)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	if aD == 0 {
		aE = 11
		goto k
	}
	b4 = *I(p.Add(a, v(u(l0))+36))
	b5 = Fn54497(m, b4, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	aE = b5
	goto k
d:
	ca = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < cb {
		goto S
	}
	cc = *I(p.Add(a, u(f)))
	cd = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
N:
	as = bJ
	goto O
e:
	b7 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = Fn53157(m, d)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto d
Q:
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	aH = cp
	goto R
}
func Fn54503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, y, at, K, au, av, aw, ax, d, L, N, z, O, P i
	var A, Q, e, f, R, S, T, g, U, V, W, X, ay, C, az, aA i
	var aB, aC, Y, Z, aa, ab, ac, D, h, c, ad, l, n, aD, E, aE i
	var F, o, ae, af, q, ag, r, aF, aG, aH, ah, s, t, w, G, aI i
	var aJ, ai, aj, ak, al, aK, H, aL, aM, aN, aO, am, an, aP, aQ, aR i
	var aS, aT, aU, aV, aW, x, ao, ap, aq, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7 i
	var a8, a9 j
	ar = m.G0
	b = ar - 48
	m.G0 = b
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	y = 8
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	K = as<<(uint(y)%32) | at
	au = i(*B(p.Add(a, v(u(l0))+3)))
	av = i(*B(p.Add(a, v(u(l0))+2)))
	aw = i(*B(p.Add(a, v(u(l0))+1)))
	ax = i(*B(p.Add(a, u(l0))))
	d = *I(p.Add(a, v(u(l0))+4))
	L = 24
	N = 65280
	z = d<<(uint(L)%32) | d&N<<(uint(y)%32) | (i(u(d)>>(uint(y)%32))&N | i(u(d)>>(uint(L)%32)))
	if z == -1 {
		goto c
	}
	if u(K) <= 37 {
		goto d
	}
c:
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	P = O + -1
	A = l0 + 4
	if u(P&A) <= 37 {
		goto e
	}
	if (aw|ax|av|au)&255 == 0 {
		goto f
	}
	Q = 0 - O
	e = Q & l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	R = 24
	S = 65280
	T = 8
	if z == f<<(uint(R)%32)|f&S<<(uint(T)%32)|(i(u(f)>>(uint(T)%32))&S|i(u(f)>>(uint(R)%32))) {
		aa = Q
		ab = e
		ac = e
		D = P
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 34, 4)))
	U = 24
	V = 65280
	W = 8
	X = g<<(uint(U)%32) | g&V<<(uint(W)%32) | (i(u(g)>>(uint(W)%32))&V | i(u(g)>>(uint(U)%32)))
	Fn53413(m, b+20, X, b+31)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = z
	*I(p.Add(a, v(u(b))+32)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	a8 = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = a8
	C = 0
	az = Fn53750(m, b+32, b+20, 4, C, C, b+8, l2, C)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 184, 4)))
	aC = 0
	Y = *I(p.Add(a, k[37]))
	Z = aC - Y
	aa = Z
	ab = aB
	ac = Z & l1
	D = Y + -1
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	c = ab + K
	ad = aa & c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 34, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	E = 8
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	F = aD<<(uint(E)%32) | aE
	o = *I(p.Add(a, u(c)))
	ae = 24
	af = 65280
	q = o<<(uint(ae)%32) | o&af<<(uint(E)%32) | (i(u(o)>>(uint(E)%32))&af | i(u(o)>>(uint(ae)%32)))
	if q == -1 {
		goto h
	}
	if u(F) <= 37 {
		goto i
	}
h:
	ag = D & c
	if u(ag) <= 37 {
		goto j
	}
	r = D & l1
	if u(r) <= 37 {
		goto k
	}
	Fn57541(m, l1, q, 4, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn57541(m, l1+4, F, 2, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, k[37]))
	ah = l1 + 6
	if u((aH+-1)&ah) <= 37 {
		goto l
	}
	s = 24
	t = 65280
	w = 8
	G = h<<(uint(s)%32) | h&t<<(uint(w)%32) | (i(u(h)>>(uint(w)%32))&t | i(u(h)>>(uint(s)%32)))
	Fn57541(m, ah, l<<(uint(s)%32)|l&t<<(uint(w)%32)|(i(u(l)>>(uint(w)%32))&t|i(u(l)>>(uint(s)%32))), 4, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn57541(m, l1+10, ag, 2, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if q == -1 {
		goto m
	}
	ai = 24
	aj = 65280
	ak = 8
	al = n<<(uint(ai)%32) | n&aj<<(uint(ak)%32) | (i(u(n)>>(uint(ak)%32))&aj | i(u(n)>>(uint(ai)%32)))
	Fn53413(m, b+20, al, b+31)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = q
	*I(p.Add(a, v(u(b))+32)) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	a9 = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = a9
	H = 0
	aL = Fn53750(m, b+32, b+20, 4, H, H, b, l2, H)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, k[37]))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 184, 4)))
	am = aO + F
	an = am + 6
	if u((aN+-1)&an) <= 37 {
		goto n
	}
	Fn57541(m, an, G, 4, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn57541(m, am+10, r, 2, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	aU = *I(p.Add(a, k[37]))
	if u((aU+-1)&c) <= 37 {
		goto o
	}
	Fn57541(m, c, G, 4, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn57541(m, c+4, r, 2, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	ao = 24
	ap = 65280
	aq = 8
	Fn57541(m, l0, x<<(uint(ao)%32)|x&ap<<(uint(aq)%32)|(i(u(x)>>(uint(aq)%32))&ap|i(u(x)>>(uint(ao)%32)))+1, 4, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	m.G0 = b + 48
	return
o:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn54502(m, l0, l1, l2)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto p
	}
a:
	return
m:
	aR = *I(p.Add(a, k[37]))
	if u((aR+-1)&A) <= 37 {
		goto q
	}
	Fn57541(m, A, G, 4, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn57541(m, l0+8, r, 2, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn55347(m *base.Module, l0 int32) {
	a := m.M
	var q, ae, c, x, y, af, ag, z, ah, A, C, ai, aj, ak, t, r i
	var D, E, al, am, an, F, G, ao, ap, aq, ar, as, K, L, N, O i
	var at, au, P, Q, d, e, f, av, R, S, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, g, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, l, a2, T, w i
	var a3, V, a4, W, a5, a6, a7, a8 i
	var s, n, o, X, Y, Z, aa, ab, ac, ad j
	_, _, _, _, _ = af, ai, al, ao, a7
	q = 0
	s = 0
	ae = m.G0
	c = ae - 1136
	m.G0 = c
	x = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
	y = c + 20
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = q
	*J(p.Add(a, v(u(c))+532)) = s
	*I(p.Add(a, v(u(c))+4)) = y
	af = 12
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	z = 1
	ah = ag + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(ah))
	A = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = q
	C = c + 564
	*I(p.Add(a, u(A))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = q
	*J(p.Add(a, v(u(c))+1076)) = s
	*I(p.Add(a, v(u(c))+548)) = C
	ai = 556
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	ak = aj + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(ak))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = q
	*B(p.Add(a, v(u(c))+1090)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = q
	t = 1
	r = 0
	n = 0
	*J(p.Add(a, v(u(c))+544)) = n
	D = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(c))+1084)) = r
	*J(p.Add(a, v(u(c))+1076)) = n
	E = c + 564
	*I(p.Add(a, v(u(c))+548)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = r
	*I(p.Add(a, u(D))) = E
	al = 556
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	an = am + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(an))
	*J(p.Add(a, u(c))) = n
	F = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+540)) = r
	*J(p.Add(a, v(u(c))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = r
	G = c + 20
	*I(p.Add(a, v(u(c))+4)) = G
	*I(p.Add(a, u(F))) = G
	ao = 12
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aq = ap + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aq))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = n
	*H(p.Add(a, v(u(c))+1088)) = h(r)
	*B(p.Add(a, v(u(c))+1090)) = b(r)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ar = 1
	*B(p.Add(a, v(u(c))+1089)) = b(ar)
	as = *I(p.Add(a, v(u(c))+1100))
	K = -3
	if u(K) < u(as+K) {
		goto e
	}
	L = *I(p.Add(a, v(u(c))+552))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 520, 4)))
	if u(N+19) < 513 {
		P = L
		Q = N
		goto f
	}
	O = Fn53450(m, c+544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 520, 4)))
	P = O
	Q = au
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	f = P + Q
	av = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(av)
	R = 1
	S = f + R
	if 127 < u(e) {
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(e)
	k = R
a:
	g = S + k
	if 127 < u(d) {
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(d)
	l = 1
b:
	a2 = *I(p.Add(a, v(u(c))+1096))
	*I(p.Add(a, v(u(c))+1096)) = a2 + 1
	T = g + l
	o = *J(p.Add(a, u(l0)))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = o<<(uint(X)%64) | o&Y<<(uint(Z)%64) | (o&aa<<(uint(ab)%64) | o&ac<<(uint(ad)%64)) | (j(v(o)>>(uint(ad)%64))&ac | j(v(o)>>(uint(ab)%64))&aa | (j(v(o)>>(uint(Z)%64))&Y | j(v(o)>>(uint(X)%64))))
	w = *I(p.Add(a, v(u(c))+552))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 520, 4)))
	V = T - w + 8
	*I(p.Add(a, v(u(w))+520)) = V
	a4 = *I(p.Add(a, v(u(c))+560))
	W = -16777217
	*I(p.Add(a, v(u(c))+560)) = a4 - a3&W + V&W
e:
	Fn57561(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	a7 = Fn53157(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	m.G0 = c + 1136
	return
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if !(16383 < u(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(e)
		aw = i(u(e)>>8) | 128
		*B(p.Add(a, v(u(f))+1)) = b(aw)
		k = 2
		goto a
	}
	if !(2097151 < u(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(e)
		ax = i(u(e) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(ax)
		ay = i(u(e)>>16) | 192
		*B(p.Add(a, v(u(f))+1)) = b(ay)
		k = 3
		goto a
	}
	if !(268435455 < u(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(e)
		az = i(u(e) >> 8)
		*B(p.Add(a, v(u(f))+3)) = b(az)
		aA = i(u(e) >> 16)
		*B(p.Add(a, v(u(f))+2)) = b(aA)
		aB = i(u(e)>>24) | 224
		*B(p.Add(a, v(u(f))+1)) = b(aB)
		k = 4
		goto a
	}
	if !(u(e) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(e)
		aC = i(u(e)>>8) & 251
		*B(p.Add(a, v(u(f))+1)) = b(aC)
		k = 2
		goto a
	}
	if !(u(e) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(e)
		aD = i(u(e) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(aD)
		aE = i(u(e)>>16) & 253
		*B(p.Add(a, v(u(f))+1)) = b(aE)
		k = 3
		goto a
	}
	if !(u(e) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(e)
		aF = 254
		*B(p.Add(a, v(u(f))+1)) = b(aF)
		aG = i(u(e) >> 8)
		*B(p.Add(a, v(u(f))+3)) = b(aG)
		aH = i(u(e) >> 16)
		*B(p.Add(a, v(u(f))+2)) = b(aH)
		k = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))) = b(e)
	aI = 240
	*B(p.Add(a, v(u(f))+1)) = b(aI)
	aJ = i(u(e) >> 8)
	*B(p.Add(a, v(u(f))+4)) = b(aJ)
	aK = i(u(e) >> 16)
	*B(p.Add(a, v(u(f))+3)) = b(aK)
	aL = i(u(e) >> 24)
	*B(p.Add(a, v(u(f))+2)) = b(aL)
	k = 5
	goto a
h:
	if !(16383 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(d)
		aM = i(u(d)>>8) | 128
		*B(p.Add(a, u(g))) = b(aM)
		l = 2
		goto b
	}
	if !(2097151 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(d)
		aN = i(u(d) >> 8)
		*B(p.Add(a, v(u(g))+1)) = b(aN)
		aO = i(u(d)>>16) | 192
		*B(p.Add(a, u(g))) = b(aO)
		l = 3
		goto b
	}
	if !(268435455 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(d)
		aP = i(u(d) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(aP)
		aQ = i(u(d) >> 16)
		*B(p.Add(a, v(u(g))+1)) = b(aQ)
		aR = i(u(d)>>24) | 224
		*B(p.Add(a, u(g))) = b(aR)
		l = 4
		goto b
	}
	if !(u(d) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(d)
		aS = i(u(d)>>8) & 251
		*B(p.Add(a, u(g))) = b(aS)
		l = 2
		goto b
	}
	if !(u(d) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(d)
		aT = i(u(d) >> 8)
		*B(p.Add(a, v(u(g))+1)) = b(aT)
		aU = i(u(d)>>16) & 253
		*B(p.Add(a, u(g))) = b(aU)
		l = 3
		goto b
	}
	if !(u(d) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(d)
		aV = 254
		*B(p.Add(a, u(g))) = b(aV)
		aW = i(u(d) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(aW)
		aX = i(u(d) >> 16)
		*B(p.Add(a, v(u(g))+1)) = b(aX)
		l = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(d)
	aY = 240
	*B(p.Add(a, u(g))) = b(aY)
	aZ = i(u(d) >> 8)
	*B(p.Add(a, v(u(g))+3)) = b(aZ)
	a0 = i(u(d) >> 16)
	*B(p.Add(a, v(u(g))+2)) = b(a0)
	a1 = i(u(d) >> 24)
	*B(p.Add(a, v(u(g))+1)) = b(a1)
	l = 5
	goto b
d:
	return
}
func Fn55825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aH, b, G, H, r, K, l, L, aI, c, s, N, aJ, O, aK, P i
	var Q, aL, R, aM, aN, aO, t, T, U, aP, n, h, aQ, k, aR, aS i
	var aT, aU, aV, o, V, W, w, X, Y, Z, aa, ab, ac, x, ad, ae i
	var af, ag, q, ah, aW, d, y, ai, aX, aj, aY, ak, al, aZ, am, a0 i
	var a1, an, ao, z, a2, ap, aq, ar, as, a3, e, A, at, a4, au, a5 i
	var av, aw, a6, ax, a7, a8, ay, az, C, a9, ba, bb, bc, bd, be, bf i
	var D, bg, bh, bi, bj, bk, aA, bl, bm, aB, bn, bo, bp i
	var aC, bq, E, aD, F, br, bs, g, bt, aE, bu, aF, aG, bv j
	_ = bi
	aH = m.G0
	b = aH - 48
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	if aC == 4294967295 {
		goto c
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	if v(aC) <= v(bq) {
		goto b
	}
c:
	if l5 != 0 {
		goto d
	}
	aG = 0
e:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if aG != bv {
		goto f
	}
g:
	bl = *I(p.Add(a, v(u(l0))+96))
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18408196, 4)))
	if u(bl) <= u(bm) {
		goto h
	}
	aB = 62
i:
	m.G0 = b + 48
	return aB
f:
	Fn58989(m, 457161, 513946, 3060)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 206222, 513946, 3025)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 457101, 513946, 2975)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = 10
	goto i
d:
	E = 0
	H = l4
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aD = 0
	r = H
m:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	F = aD | base.I64_extend_i32_u(K&127)
	l = r + 1
	if -1 < K {
		aD = F << 7
		r = l
		goto m
	}
	if E != 0 {
		goto n
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if F != br {
		goto k
	}
n:
	if l6 == 0 {
		goto o
	}
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l2))+16)) = bs + 1
o:
	g = F + E
	L = 0
	aI = i(*B(p.Add(a, v(u(l0))+136)))
	if aI != 1 {
		o = L
		goto p
	}
	c = *I(p.Add(a, v(u(l0))+172))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(N) <= u(s) {
		goto q
	}
	aJ = *I(p.Add(a, v(u(c))+4))
	t = s
	T = aJ
	U = c
r:
	*I(p.Add(a, v(u(c))+8)) = t + 1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = T + aP*t
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 0
	*J(p.Add(a, u(n))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[aQ].(func(*base.Module, i, i) i)(m, h, 20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 4
	*I(p.Add(a, u(k))) = h
	*J(p.Add(a, v(u(k))+8)) = 274877906944
	aS = *I(p.Add(a, u(h)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, h, 256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = k
	*I(p.Add(a, v(u(k))+4)) = aT
	aV = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = aV + 292
	o = n
p:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if V == 0 {
		ar = l
		as = L
		goto s
	}
	W = 0
	w = V
	X = l
	Y = W
	Z = W
t:
	aa = w & 127
	ab = X + 1
	if base.I32_extend8_s(w) < 0 {
		ag = aa
		q = ab
		goto u
	}
	ac = aa
	x = ab
v:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ae = ac<<7 | ad&127
	af = x + 1
	if -1 < ad {
		ac = ae
		x = af
		goto v
	}
	ag = ae
	q = af
u:
	ah = ag + Z
	*I(p.Add(a, v(u(b))+12)) = ah
	aW = i(*B(p.Add(a, v(u(l0))+136)))
	if aW != 1 {
		goto w
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(ai) <= u(y) {
		goto x
	}
	aX = *I(p.Add(a, v(u(d))+4))
	an = y
	ao = aX
y:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if z == 0 {
		goto z
	}
	base.MemoryCopy(m, ao+z*an, b+12, z)
z:
	a2 = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = a2 + 1
w:
	ap = Y + 1
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aq != 0 {
		w = aq
		X = q
		Y = ap
		Z = ah
		goto t
	}
	ar = q
	as = ap
s:
	*I(p.Add(a, v(u(b))+12)) = -1
	a3 = i(*B(p.Add(a, v(u(l0))+136)))
	if a3 != 1 {
		goto A
	}
	if o == 0 {
		goto j
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(at) <= u(A) {
		goto B
	}
	a4 = *I(p.Add(a, v(u(e))+4))
	ay = A
	az = a4
C:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if C == 0 {
		goto D
	}
	base.MemoryCopy(m, az+C*ay, b+12, C)
D:
	a9 = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = a9 + 1
A:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
	ba = Fn59005(m, G, b+32, b+40)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto E
	}
	bc = *I(p.Add(a, v(u(b))+32))
	D = bc
F:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if bg != 0 {
		goto G
	}
	*I(p.Add(a, v(u(D))+24)) = as
G:
	bh = i(*B(p.Add(a, v(u(l0))+136)))
	if bh != 0 {
		goto H
	}
	bi = Fn55815(m, l0, g, f(0))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn55816(m, l0, g, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
H:
	aE = *J(p.Add(a, v(u(l0))+216))
	if aE == 4294967295 {
		goto I
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	aF = bu + 1
	*J(p.Add(a, v(u(l0))+224)) = aF
	if v(aE) <= v(aF) {
		goto g
	}
I:
	aA = ar + 1
	if u(aA-l4) < u(l5) {
		E = g
		H = aA
		goto l
	}
	aG = g
	goto e
q:
	O = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Q = N << 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	R = m.T0[aL].(func(*base.Module, i, i, i, i) i)(m, O, aK, P*s, P*Q)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		*I(p.Add(a, v(u(c))+12)) = Q
		*I(p.Add(a, v(u(c))+4)) = R
		aN = *I(p.Add(a, v(u(l0))+172))
		aO = *I(p.Add(a, v(u(c))+8))
		t = aO
		T = R
		U = aN
		goto r
	}
a:
	return 0
x:
	aj = *I(p.Add(a, u(d)))
	aY = *I(p.Add(a, v(u(d))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	al = ai << 1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	am = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, aj, aY, ak*y, ak*al)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = al
	*I(p.Add(a, v(u(d))+4)) = am
	a1 = *I(p.Add(a, v(u(d))+8))
	an = a1
	ao = am
	goto y
B:
	au = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, v(u(e))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aw = at << 1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	ax = m.T0[a6].(func(*base.Module, i, i, i, i) i)(m, au, a5, av*A, av*aw)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+12)) = aw
	*I(p.Add(a, v(u(e))+4)) = ax
	a8 = *I(p.Add(a, v(u(e))+8))
	ay = a8
	az = ax
	goto C
E:
	*J(p.Add(a, v(u(b))+24)) = 0
	bt = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = bt
	bd = Fn59001(m, G, b+32, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = bf + 36
	D = bd
	goto F
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = 0
	goto b
}
func Fn56997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, Z, c, A, C, aa, q, D, ab, E, r, ac, F, s, G, H i
	var f, ad, ae, af, K, ag, h, ah, L, g, N, l, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, O, aw, ax, ay, az, aA i
	var P, Q, t, d, aB, aC, aD, aE, w, aF, e, o, aG, aH, R, aI i
	var S, aJ, aK, aL, aM, aN, aO, T, V, aP, x, W, aQ, aR, aS, aT i
	var aU, aV, aW, y, X, aX, aY, n, Y, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh j
	_, _, _, _, _ = au, aV, a5, a7, bb
	z = 0
	Z = m.G0
	c = Z - 64
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 68, 4)))
	if C == z {
		goto m
	}
	aa = *I(p.Add(a, v(u(A))+64))
	q = aa
	D = C * 136
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 4303
	*I(p.Add(a, v(u(c))+56)) = 512797
	bd = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = bd
	Fn58611(m, q, 0, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	E = D + -136
	if E != 0 {
		q = q + 136
		D = E
		goto n
	}
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	if r == 0 {
		F = z
		goto o
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	F = ac
o:
	s = F
	G = r
p:
	if s != 0 {
		goto q
	}
	H = l0 + 344
r:
	f = G
s:
	if f != 0 {
		goto t
	}
	ad = 0
	ae = *I(p.Add(a, k[38]))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 98532, 1))))
	if af == ad {
		goto u
	}
f:
	bb = Fn56859(m, c+47)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		m.G0 = c + 64
		return
	}
e:
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if Y == 0 {
		goto f
	}
	a9 = *I(p.Add(a, k[38]))
	ba = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 98532, 1))) = b(ba)
	goto f
v:
	a7 = 0
	a8 = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = a8 + 1
	goto g
a:
	a4 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn56859(m, c+47)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto e
u:
	if l0 != 0 {
		goto w
	}
	Fn58989(m, 206756, 512797, 4238)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
q:
	H = s + 28
	goto r
x:
	aw = *I(p.Add(a, v(u(f))+28))
	s = f
	G = aw
	goto p
t:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if (l1^1)&base.B2i32(K&254 == 18) != 0 {
		goto h
	}
	if K&256 == 0 {
		goto h
	}
	Fn58989(m, 1429163, 512797, 4311)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	h = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 4208
	*I(p.Add(a, v(u(c))+56)) = 512797
	be = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = be
	Fn52839(m, h, c+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 180, 4)))
	if L == 0 {
		goto i
	}
	g = L
y:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if l&240 != 32 {
		goto z
	}
	ai = *I(p.Add(a, v(u(g))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj != l0 {
		goto c
	}
	if l&256 == 0 {
		goto A
	}
	Fn58989(m, 1429163, 512797, 4215)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
i:
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(ap))
	aq = base.AtomicLoad32_8u(m, h, i(28))
	if aq != 1 {
		goto B
	}
	ar = 0
	base.AtomicStore32_8(m, h, i(28), ar)
	as = *I(p.Add(a, v(u(h))+4))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = av + 1
B:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if O != f {
		f = O
		goto s
	}
	goto x
c:
	if N != 0 {
		g = N
		goto y
	}
	goto i
z:
	if l&16 == 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(g))+20))
	if am != l0 {
		goto c
	}
	if l1 != 0 {
		goto C
	}
	if l&14 == 2 {
		goto c
	}
C:
	if l&256 == 0 {
		goto D
	}
	Fn58989(m, 1429163, 512797, 4221)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
A:
	Fn56958(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
D:
	Fn56998(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 4245
	*I(p.Add(a, v(u(c))+56)) = 512797
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	bf = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = bf
	Fn52839(m, ay+440, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	P = *I(p.Add(a, k[40]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 536, 4)))
	if Q == aA {
		n = P
		Y = 1
		goto j
	}
	t = 0
	d = Q
E:
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if u(aB+-2) < 3 {
		goto F
	}
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
j:
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(440), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, n, i(468))
	if a0 != 1 {
		goto g
	}
	a1 = 0
	base.AtomicStore32_8(m, n, i(468), a1)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 444, 4)))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto v
G:
	aX = 0
	aY = *I(p.Add(a, k[40]))
	n = aY
	Y = base.B2i32(y == aX)
	goto j
F:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 1))))
	if aD != 1 {
		y = t
		goto k
	}
	*I(p.Add(a, v(u(c))+52)) = 4256
	*I(p.Add(a, v(u(c))+48)) = 512797
	bg = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+8)) = bg
	Fn52839(m, d, c+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(d))+176))
	if w == 0 {
		goto l
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	e = w
	o = aF
H:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aG == d {
		goto I
	}
	Fn58989(m, 34154, 512797, 4262)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
k:
	X = *I(p.Add(a, v(u(d))+80))
	if X != 0 {
		t = y
		d = X
		goto E
	}
	goto G
l:
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, d, i(28))
	if aR != 1 {
		goto J
	}
	aS = 0
	base.AtomicStore32_8(m, d, i(28), aS)
	aT = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = aW + 1
J:
	y = t + 1
	goto k
I:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if R&256 == 0 {
		goto K
	}
	Fn58989(m, 1429163, 512797, 4266)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
K:
	S = R & 240
	if S == 16 {
		goto L
	}
	if S == 32 {
		goto M
	}
	Fn58989(m, 0, 512797, 4270)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
d:
	if o != 0 {
		goto N
	}
	T = d + 176
O:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if V != e {
		x = V
		W = o
		goto P
	}
	aP = *I(p.Add(a, v(u(e))+8))
	x = aP
	W = e
P:
	if x != 0 {
		e = x
		o = W
		goto H
	}
	goto l
M:
	aM = *I(p.Add(a, v(u(e))+12))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	if aN != l0 {
		goto d
	}
	Fn56958(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
L:
	aK = *I(p.Add(a, v(u(e))+20))
	if aK != l0 {
		goto d
	}
	Fn56998(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
N:
	T = o + 8
	goto O
}
func Fn57047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, e, x, g, aq, R, h, n, o, ar, as, K, S, at, y i
	var q, r, L, au, av, aw, ax, T, ay, az, bf, aA, aB, aC, U, V i
	var W, X, aD, Y, bg, N, Z, aE, aF, aG, aH, aI, bh, bi, aJ, aK i
	var aa, ab, ac, ad, aL, ae, bj, af, ag, ah, f, z, A, d, bk, bl i
	var bm, aM, aN, aO, ai, s, t, bn, bo, aP, aQ, bp, aR, bq, aj, aS i
	var aT, aU, O, B, w, C, D, ak, k, E, br, bs, aV, bt, bu, aW i
	var P, al, aX, l, aY, aZ, a0, a1, a2, a3, a4, am, Q, an, F, G i
	var H, ao, a5, a6, a7, a8, a9, ba, bb, bc, ap, bd, be, bv i
	var bw, bx, by, bz j
	_, _ = bg, bj
	if l4 == 0 {
		goto a
	}
	c = l0
	b = l1
	e = l2
	x = l3
	g = l4
e:
	if x <= l6 {
		goto c
	}
	if g <= l6 {
		goto c
	}
	if x == 0 {
		goto a
	}
	aq = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = aq
	n = aq - x
f:
	o = c + h
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(ar) < u(R) {
		goto g
	}
	as = n + 1
	if as != 0 {
		h = h + 8
		n = as
		goto f
	}
a:
	return
h:
	if b == e {
		goto a
	}
	Q = 0
i:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(b+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+Q)), 0, 8))) = by
	an = Q + 8
	if b+an != e {
		Q = an
		goto i
	}
	F = b
	G = e + -8
	H = l5 + an
j:
	if F != c {
		goto k
	}
	ao = 0
l:
	a5 = ao + -8
	a6 = H + a5
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+ao)), 0, 8))) = bz
	if a6 != l5 {
		ao = a5
		goto l
	}
	goto a
g:
	aA = 0 - n
	if g <= aA {
		goto m
	}
	aB = base.I32_div_s(g, i(2))
	aC = b + aB<<3
	if o != b {
		goto n
	}
	aE = b
	aF = b
	aG = o
o:
	f = aC
	z = aB
	A = (aE - aF) >> 3
	d = aG
p:
	if d == b {
		l = f
		goto b
	}
	if b == f {
		l = d
		goto b
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = R
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = bm
	*I(p.Add(a, u(b))) = bk
	*I(p.Add(a, v(u(b))+4)) = bl
	aM = 8
	aN = d + aM
	aO = b + aM
	if aO == f {
		O = b
		B = aN
		goto q
	}
	ai = b
	s = aO
	t = aN
r:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(t))) = bo
	aP = 4
	aQ = t + aP
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aR = s + aP
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(aQ))) = bq
	*I(p.Add(a, u(s))) = bn
	*I(p.Add(a, u(aR))) = bp
	if t == ai {
		goto s
	}
	aj = ai
t:
	aS = 8
	aT = t + aS
	aU = s + aS
	if aU != f {
		ai = aj
		s = aU
		t = aT
		goto r
	}
	O = aj
	B = aT
q:
	if B == O {
		l = B
		goto b
	}
	C = B
	ak = O
	E = O
	w = C
	D = ak
	k = E
d:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(w))) = bs
	aV = w + 4
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, u(aV))) = bu
	*I(p.Add(a, u(k))) = br
	*I(p.Add(a, v(u(k))+4)) = bt
	aW = 8
	P = w + aW
	al = k + aW
	if al != f {
		goto u
	}
	if P != D {
		C = P
		E = D
		w = C
		k = E
		goto d
	}
	l = B
b:
	aY = g - z
	aZ = 0 - (A + n)
	a0 = A + z
	if g-a0-n <= a0 {
		goto v
	}
	Fn57047(m, o, d, l, A, z, l5, l6)
	a = m.M
	a1 = l
	a2 = f
	a3 = e
	a4 = aZ
	am = aY
w:
	if am != 0 {
		c = a1
		b = a2
		e = a3
		x = a4
		g = am
		goto e
	}
	goto a
c:
	if g < x {
		goto h
	}
	if c == b {
		goto a
	}
	K = 0
x:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+K)), 0, 8))) = bw
	S = K + 8
	if c+S != b {
		K = S
		goto x
	}
	at = l5 + S
	y = c
	q = b
	r = l5
y:
	if q != e {
		goto z
	}
	L = 0
A:
	au = r + L
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+L)), 0, 8))) = bx
	if at+-8 != au {
		L = L + 8
		goto A
	}
	goto a
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(av) <= u(aw) {
		goto B
	}
	ax = q + 8
	T = r
	ay = av
	az = q
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ay
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4))) = bf
	if at != T {
		y = y + 8
		q = ax
		r = T
		goto y
	}
	goto a
B:
	ax = q
	T = r + 8
	ay = aw
	az = r
	goto C
m:
	if n != -1 {
		goto D
	}
	aH = c + h
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = R
	aI = aH + 4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, u(aI))) = bi
	*I(p.Add(a, u(b))) = ar
	*I(p.Add(a, v(u(b))+4)) = bh
	return
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	V = o
	W = (b - c - h) >> 3
E:
	X = i(u(W) >> 1)
	aD = V + X<<3
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bg = base.B2i32(u(Y) < u(U))
	if u(Y) < u(U) {
		goto F
	}
	N = aD + 8
G:
	if u(Y) < u(U) {
		goto H
	}
	Z = W + (X ^ -1)
I:
	if Z != 0 {
		V = N
		W = Z
		goto E
	}
	aE = N
	aF = c + h
	aG = N
	goto o
F:
	N = V
	goto G
H:
	Z = X
	goto I
D:
	aJ = base.I32_div_s(aA, i(2))
	aK = c + aJ<<3 + h
	if e != b {
		goto J
	}
	ah = b
K:
	f = ah
	z = (ah - b) >> 3
	A = aJ
	d = aK
	goto p
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	ab = (e - b) >> 3
	ac = b
L:
	ad = i(u(ab) >> 1)
	aL = ac + ad<<3
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	bj = base.B2i32(u(aa) < u(ae))
	if u(aa) < u(ae) {
		goto M
	}
	af = ac
N:
	if u(aa) < u(ae) {
		goto O
	}
	ag = ad
P:
	if ag != 0 {
		ab = ag
		ac = af
		goto L
	}
	ah = af
	goto K
M:
	af = aL + 8
	goto N
O:
	ag = ab + (ad ^ -1)
	goto P
s:
	aj = s
	goto t
u:
	if P == D {
		goto Q
	}
	aX = D
R:
	C = P
	ak = aX
	E = al
	w = C
	D = ak
	k = E
	goto d
Q:
	aX = al
	goto R
v:
	Fn57047(m, l, f, e, aZ, aY, l5, l6)
	a = m.M
	a1 = o
	a2 = d
	a3 = l
	a4 = A
	am = z
	goto w
k:
	a7 = -8
	a8 = H + a7
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ba = F + a7
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if u(a9) <= u(bb) {
		goto S
	}
	bc = ba
	ap = H
	bd = bb
	be = F
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = bd
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(be+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+4)), 0, 4))) = bv
	if ap != l5 {
		F = bc
		G = G + -8
		H = ap
		goto j
	}
	goto a
S:
	bc = F
	ap = a8
	bd = a9
	be = H
	goto T
}
func Fn57138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, ay, g, az, c, X, aA, k, aB, Y, Z, aC, s, t, aD, P i
	var aE, aa, w, d, aF, ab, aG, aH, ac, ad, r, aI, aJ, aK, l, n i
	var aL, y, ae, aM, aN, Q, z, aO, e, af, aP, aQ, R, S, aR, ag i
	var aS, aT, aU, ah, aV, aW, ai, T, aj, aX, A, C, D, ak, aY, E i
	var al, o, G, H, J, aZ, x, K, a0, a1, a2, a3, a4, U, L, am i
	var h, an, a5, q, N, ao, ap, V, a6, aq, O, ar, a7, W, a8, as i
	var a9, at, au i
	var av, aw, ba f
	var bb j
	ax = m.G0
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn57144(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto r
	}
	w = 0
c:
	d = Fn9055(m, 12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	ab = 0
	*I(p.Add(a, u(d))) = ab
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = aG
	av = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aH = *I(p.Add(a, v(u(l1))+12))
	aw = base.F32_convert_i32_u(aH + 1)
	if c == ab {
		goto t
	}
	if base.F32_lt(base.F32_mul(av, base.F32_convert_i32_u(c)), aw) == 0 {
		q = c
		N = w
		goto d
	}
t:
	ac = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ad = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aw, av)))
	if u(ad) < u(ac) {
		goto u
	}
	r = ad
v:
	if r == 1 {
		l = c
		n = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto w
	}
	l = c
	n = r
f:
	if u(l) < u(n) {
		e = n
		goto g
	}
	if u(l) <= u(n) {
		h = l
		goto e
	}
	aL = *I(p.Add(a, v(u(l1))+12))
	ba = *F(p.Add(a, v(u(l1))+16))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aL), ba)))
	if u(l) < 3 {
		goto h
	}
	if 1 < u(base.I32_popcnt(l)) {
		goto h
	}
	if u(y) < 2 {
		goto x
	}
	ae = i(1) << (uint(32-base.I32_clz(y+-1)) % 32)
y:
	Q = ae
z:
	if u(Q) < u(n) {
		goto A
	}
	z = Q
B:
	if u(z) < u(l) {
		goto C
	}
	aO = *I(p.Add(a, v(u(l1))+4))
	h = aO
e:
	an = h + -1
	if h&an != 0 {
		goto D
	}
	q = h
	N = an & g
d:
	ao = *I(p.Add(a, u(l1)))
	ap = ao + N<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if V != 0 {
		goto E
	}
	a6 = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = a6
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(ap))) = l1 + 8
	aq = *I(p.Add(a, u(d)))
	if aq == 0 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = q + -1
	if q&ar != 0 {
		goto F
	}
	W = O & ar
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+W<<2)), 0, 4))) = d
i:
	as = 1
	a9 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = a9 + as
	at = as
	au = d
G:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(at)
	*I(p.Add(a, u(l0))) = au
	return
a:
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = base.I32_popcnt(c)
	if 1 < u(X) {
		goto H
	}
	k = (c + -1) & g
l:
	aB = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aB+k<<2)), 0, 4)))
	if Y == 0 {
		w = k
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == 0 {
		w = k
		goto c
	}
	aC = *I(p.Add(a, u(l2)))
	s = Z
I:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto J
	}
	if 1 < u(X) {
		goto K
	}
	P = t & (c + -1)
m:
	if P != k {
		w = k
		goto c
	}
L:
	aa = *I(p.Add(a, u(s)))
	if aa != 0 {
		s = aa
		goto I
	}
	w = k
	goto c
H:
	if u(g) < u(c) {
		k = g
		goto l
	}
	aA = base.I32_rem_u_s(g, c)
	k = aA
	goto l
J:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if aE != aC {
		goto L
	}
	at = 0
	au = s
	goto G
K:
	if u(t) < u(c) {
		P = t
		goto m
	}
	aD = base.I32_rem_u_s(t, c)
	P = aD
	goto m
M:
	aj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = S
	if aj == 0 {
		A = S
		goto N
	}
	Fn9058(m, aj)
	a = m.M
	aX = *I(p.Add(a, u(l1)))
	A = aX
N:
	*I(p.Add(a, v(u(l1))+4)) = e
	if R == 0 {
		goto O
	}
	base.MemoryFill(m, A, i(0), R)
O:
	C = *I(p.Add(a, v(u(l1))+8))
	if C == 0 {
		goto n
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ak = base.I32_popcnt(e)
	if 1 < u(ak) {
		goto P
	}
	E = D & (e + -1)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4))) = l1 + 8
	al = *I(p.Add(a, u(C)))
	if al == 0 {
		goto n
	}
	o = al
	G = E
	H = C
Q:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(ak) {
		goto R
	}
	x = J & (e + -1)
p:
	if x != G {
		goto S
	}
	U = G
	L = o
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if am != 0 {
		o = am
		G = U
		H = L
		goto Q
	}
n:
	h = e
	goto e
T:
	ai = *I(p.Add(a, u(l1)))
	T = 0
	*I(p.Add(a, u(l1))) = T
	if ai == T {
		goto U
	}
	Fn9058(m, ai)
	a = m.M
U:
	*I(p.Add(a, v(u(l1))+4)) = 0
	h = T
	goto e
s:
	ah = Fn9036(m, 4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 9706628
	Fn9040(m, ah, 9706744, 3542)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = ax
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
u:
	r = ac
	goto v
w:
	aI = Fn7927(m, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = *I(p.Add(a, v(u(l1))+4))
	l = aK
	n = aI
	goto f
g:
	if u(e) < 1073741824 {
		goto V
	}
	af = Fn9036(m, 4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = 9706648
	Fn9040(m, af, 9706704, 3542)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto k
h:
	aM = Fn7927(m, y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	Q = aM
	goto z
x:
	ae = y
	goto y
C:
	if z == 0 {
		goto T
	}
	e = z
	goto g
A:
	z = n
	goto B
V:
	R = e << 2
	S = Fn9055(m, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if S != 0 {
		goto M
	}
	ag = Fn9036(m, 4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = 9706628
	Fn9040(m, ag, 9706744, 3542)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto k
P:
	if u(D) < u(e) {
		E = D
		goto o
	}
	aY = base.I32_rem_u_s(D, e)
	E = aY
	goto o
R:
	if u(J) < u(e) {
		x = J
		goto p
	}
	aZ = base.I32_rem_u_s(J, e)
	x = aZ
	goto p
S:
	K = A + x<<2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if a0 == 0 {
		*I(p.Add(a, u(K))) = H
		U = x
		L = o
		goto q
	}
	a1 = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = a1
	a2 = *I(p.Add(a, u(K)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	*I(p.Add(a, u(o))) = a3
	a4 = *I(p.Add(a, u(K)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = o
	U = G
	L = H
	goto q
D:
	if !(u(h) <= u(g)) {
		q = h
		N = g
		goto d
	}
	a5 = base.I32_rem_u_s(g, h)
	q = h
	N = a5
	goto d
E:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(d))) = a8
	*I(p.Add(a, u(V))) = d
	goto i
F:
	if u(O) < u(q) {
		W = O
		goto j
	}
	a7 = base.I32_rem_u_s(O, q)
	W = a7
	goto j
}
func Fn57470(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, b, G, H, g, l, n, K, o, L, q, r, ak, s, N, O i
	var al, am, an, P, c, Q, ao, R, t, d, ap, aq, ar, as, e, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, T, V, aE, aF, aG, aH i
	var aI, w, W, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, X, Y, a2, a3, a4, a5, a6, Z, aa i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, x, bh, bi, ab, bj, bk i
	var h i
	var y, z, A, C, D, bl, bm, bn, ac, ad, E, F, ae, af, ag, ah j
	var ai, bo, bp, bq j
	_, _, _, _, _, _, _, _, _, _ = am, aA, aC, aF, aH, a3, a9, bf, bh, bj
	aj = m.G0
	b = aj - 1712
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2608, 4)))
	if 6 <= u(G) {
		goto l
	}
	H = *I(p.Add(a, v(u(l0))+1652))
	g = l0 + 1656
	if H == g {
		goto f
	}
	l = H
	n = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if K == 0 {
		goto n
	}
	o = K
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if L != 0 {
		o = L
		goto o
	}
	s = o
p:
	N = n + 1
	if s != g {
		l = s
		n = N
		goto m
	}
	if n == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1040, 4))) = G
	O = Fn53425(m, b+1560, 3, 12557, b+1040)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150376
	am = Fn59015(m, O)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if P == 0 {
		goto c
	}
	c = P
q:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Q != 0 {
		c = Q
		goto q
	}
	if c == g {
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if ao != 0 {
		goto c
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	base.MemoryFill(m, b+1040, i(0), i(512))
	*J(p.Add(a, v(u(b))+1032)) = 4294967296
	z = 0
	R = 0
	t = R
	d = R
	A = z
	C = z
	D = z
g:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b+1032+d)), 0, 4)))
	aq = *I(p.Add(a, v(u(c))+24))
	ar = *I(p.Add(a, v(u(c))+28))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	e = Fn57273(m, b+368, aq, ar, 1, as, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = i(*B(p.Add(a, v(u(b))+384)))
	if au == 1 {
		goto r
	}
	ab = 65
s:
	bj = Fn57280(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	h = ab
d:
	m.G0 = b + 1712
	return h
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = Fn57280(m, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	h = x
	goto d
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 11150416
	bf = Fn59015(m, aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = 11
	goto e
u:
	be = *I(p.Add(a, k[41]))
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 96, 8))) = ae
	x = 10
	goto e
l:
	Fn58989(m, 776687, 503985, 824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1068902, 503985, 827)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = l
v:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != ak {
		q = r
		goto v
	}
	s = r
	goto p
a:
	return 0
c:
	Fn58989(m, 1470480, 503985, 834)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aJ = Fn57196(m, l0, c+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 10 {
		h = 11
		goto d
	}
	ag = base.I64_rem_u_s(af, y*base.I64_extend_i32_u(N))
	ah = base.I64_div_u_s(ag, y)
	f = Fn57273(m, b+312, l0+1632, base.I32_wrap_i64(ah), 1, l0+2412, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aM != 0 {
		goto x
	}
	Fn58989(m, 1467706, 503985, 895)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
r:
	av = Fn57291(m, e, ap, b+1040)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto i
	}
	if av == 10 {
		goto y
	}
	ab = 11
	goto s
z:
	if ax != 0 {
		goto A
	}
	aC = Fn57280(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = d + 4
	if T != 8 {
		d = T
		goto g
	}
	if t&1 != 0 {
		ae = C
		af = D
		goto j
	}
	V = Fn52838(m, b+880, 1, 12531)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 11150416
	aF = Fn59015(m, V)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = 11
	goto d
i:
	az = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn57280(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
y:
	ax = Fn57449(m, b+1040, b+312)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto i
	}
	goto z
j:
	goto w
A:
	bm = *J(p.Add(a, v(u(b))+328))
	bn = *J(p.Add(a, v(u(b))+320))
	ac = *J(p.Add(a, v(u(b))+312))
	aH = Fn57280(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = t & base.B2i32(v(ac) <= v(A))
	if w != 0 {
		goto B
	}
	ad = ac
C:
	if w != 0 {
		goto D
	}
	E = bn
E:
	if w != 0 {
		goto F
	}
	F = bm
G:
	W = 4
	if d != W {
		t = 1
		d = d + W
		A = ad
		C = E
		D = F
		goto g
	}
	ae = E
	af = F
	goto j
B:
	ad = A
	goto C
D:
	E = C
	goto E
F:
	F = D
	goto G
b:
	a8 = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = Fn57280(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
x:
	ai = ag - ah*y
	aO = Fn57282(m, f, ai&-512, 512, b+368, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO == 10 {
		goto H
	}
	Fn58989(m, 795263, 503985, 900)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto h
H:
	Fn57271(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, 0, 18469268, 1))))
	if aS != 1 {
		goto k
	}
	aT = i(*B(p.Add(a, v(u(b))+879)))
	aU = i(*B(p.Add(a, v(u(b))+878)))
	aV = i(*B(p.Add(a, v(u(b))+877)))
	aW = i(*B(p.Add(a, v(u(b))+876)))
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18411784), 4)))))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, b+368)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aV<<16|aW<<24|aU<<8|aT == aY {
		goto k
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2612, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2623, 1))))
	if a1 < 0 {
		goto I
	}
	X = l0 + 2612
J:
	*I(p.Add(a, v(u(b))+1032)) = X
	Y = Fn52840(m, b+160, 1, 12525, b+1032, 14862248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150416
	a3 = Fn59015(m, Y)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	x = 11
	goto e
k:
	bo = j(*B(p.Add(a, v(u(b))+372)))
	bp = j(*B(p.Add(a, v(u(b))+373)))
	if ai&511 == bo<<8|bp {
		goto u
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2612, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2623, 1))))
	if a6 < 0 {
		goto K
	}
	Z = l0 + 2612
L:
	*I(p.Add(a, v(u(b))+1032)) = Z
	aa = Fn52840(m, b+8, 1, 12526, b+1032, 14862248)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto t
I:
	X = a0
	goto J
K:
	Z = a5
	goto L
}
func Fn57954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, c, d, Q, t, R, S, T, U, V, W, X, Y, Z i
	var e, aa, w, ab, ac, x, ad, ae, af, ag, ah, ai, aj, ak, f, al i
	var y, am, an, ao, z, A, C, ap, aq, ar, as, at, au, av, g, aw i
	var D, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, h, aH, E, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, k, aS, F, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, l, a3, G, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, n, be, H, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, o i
	var bp, K, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, q, bB, L i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, r, bN, N, bO, bP i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, s, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, T, W, Y, ab, ae, ah, aj, am, ap, as, au, ax, aA, aD, aF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aL, aO, aQ, aT, aW, aZ, a1, a4, a7, ba, bc, bf, bi, bl, bn
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bq, bu, bx, bz, bC, bG, bJ, bL, bO, bR, bU, bW, b0
	O = m.G0
	b = O - 320
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(l2) < u(P) {
		goto m
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = Fn52838(m, b+168, 3, 13996)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	t = d + 4
	R = Fn9639(m, t, 1549531, 11)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	T = Fn8127(m, t, b2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Y = Fn59015(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Fn52838(m, b+168, 3, 13996)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	w = e + 4
	ab = Fn9639(m, w, 1549335, 13)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	ad = Fn9478(m, x)
	a = m.M
	ae = Fn9639(m, w, x, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	aj = Fn59015(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = Fn52838(m, b+168, 3, 13996)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	y = f + 4
	am = Fn9639(m, y, 1549183, 19)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if ao != 0 {
		C = 1
		goto n
	}
	z = *I(p.Add(a, v(u(c))+52))
	A = 1023
	C = base.B2i32(u(i(u(z)>>20)&A) < u(i(u(z)>>10)&A))
n:
	ap = Fn8113(m, y, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	au = Fn59015(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = Fn52838(m, b+168, 3, 13996)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	D = g + 4
	ax = Fn9639(m, D, 1549155, 27)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	az = *I(p.Add(a, v(u(c))+128))
	aA = Fn8113(m, D, base.B2i32(az != 0))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	aF = Fn59015(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = Fn52838(m, b+168, 3, 13996)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	E = h + 4
	aI = Fn9639(m, E, 1549244, 22)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	aK = *I(p.Add(a, v(u(c))+128))
	aL = Fn8119(m, E, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	aQ = Fn59015(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = Fn52838(m, b+168, 3, 13996)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	F = k + 4
	aT = Fn9639(m, F, 1549091, 29)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	aV = *I(p.Add(a, v(u(c))+132))
	aW = Fn8119(m, F, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	a1 = Fn59015(m, k)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = Fn52838(m, b+168, 3, 13996)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	G = l + 4
	a4 = Fn9639(m, G, 1549033, 29)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto h
	}
	a6 = *I(p.Add(a, v(u(c))+136))
	a7 = Fn8119(m, G, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto h
	}
	bc = Fn59015(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = Fn52838(m, b+168, 3, 13996)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	H = n + 4
	bf = Fn9639(m, H, 1549063, 27)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto i
	}
	bh = *I(p.Add(a, v(u(c))+140))
	bi = Fn8119(m, H, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto i
	}
	bn = Fn59015(m, n)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	o = Fn52838(m, b+168, 3, 13996)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	K = o + 4
	bq = Fn9639(m, K, 1548960, 36)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto j
	}
	bs = *I(p.Add(a, v(u(c))+140))
	bt = *I(p.Add(a, v(u(c))+132))
	bu = Fn8119(m, K, bs-bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto j
	}
	bz = Fn59015(m, o)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	q = Fn52838(m, b+168, 3, 13996)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	L = q + 4
	bC = Fn9639(m, L, 1548921, 38)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto k
	}
	bE = *I(p.Add(a, v(u(c))+140))
	bF = *I(p.Add(a, v(u(c))+136))
	bG = Fn8119(m, L, bE-bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto k
	}
	bL = Fn59015(m, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	r = Fn52838(m, b+168, 3, 13996)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150376
	N = r + 4
	bO = Fn9639(m, N, 1549121, 33)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto l
	}
	bQ = *I(p.Add(a, v(u(c))+48))
	bR = Fn8113(m, N, bQ&1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto l
	}
	bW = Fn59015(m, r)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = bY
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8))) = base.I64_extend_i32_u(l2)
	s = Fn57955(m, b+4, b+168, b+164)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 8))) = ce
	*I(p.Add(a, u(s))) = 11200404
	b0 = Fn59017(m, s)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 320
	return
a:
	return
b:
	V = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn59015(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
c:
	ag = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn59015(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
d:
	ar = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn59015(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
e:
	aC = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = Fn59015(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
f:
	aN = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = Fn59015(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
g:
	aY = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = Fn59015(m, k)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
h:
	a9 = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = Fn59015(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
i:
	bk = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = Fn59015(m, n)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
j:
	bw = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = Fn59015(m, o)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
k:
	bI = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = Fn59015(m, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
l:
	bT = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = Fn59015(m, r)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
}
func Fn57989(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, aB, d, aC, aD, aE, c, D, N, O, aF, aG, aH, P, Q, aI i
	var aJ, aK, R, aL, aM, aN, T, aO, E, o, e, aP, aQ, aR, aS, F i
	var w, V, W, X, Y, aT, x, z, aU, q, Z, aa, G, ab, ac, aV i
	var aW, aX, K, r, ad, ae, aY, aZ, a0, af, ag, a1, a2, a3, ah, a4 i
	var a5, a6, ai, a7, a8, a9, ba, bb, bc, aj, bd, be, bf, bg, bh, y i
	var bi, bj, bk, bl, L, s, ak, al, bm, bn, bo, am, an, bp, bq, br i
	var ao, bs, bt, bu, ap, bv, bw, bx, A, aq, ar, as, C, at, au, av i
	var by, bz, bA, bB, bC, aw, bD, ax, ay, bE, t, bF, bG, bH, az i
	var f, bI, bJ, g, bK, bL, aA, l, bM j
	_, _, _, _, _, _, _, _, _, _, _ = aF, aI, aY, a1, a8, bg, bi, bm, bp, bw, bz
	n = 0
	aB = m.G0
	d = aB - 96
	m.G0 = d
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1304, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	c = l0 + 8
	D = 1
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = f
	N = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(c))+1084)) = n
	*J(p.Add(a, v(u(c))+1076)) = f
	O = l0 + 572
	*I(p.Add(a, v(u(c))+548)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = n
	*I(p.Add(a, u(N))) = O
	aF = 556
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aH = aG + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aH))
	*J(p.Add(a, u(c))) = f
	P = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+540)) = n
	*J(p.Add(a, v(u(c))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = n
	Q = l0 + 28
	*I(p.Add(a, v(u(c))+4)) = Q
	*I(p.Add(a, u(P))) = Q
	aI = 12
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aK = aJ + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aK))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = f
	*H(p.Add(a, v(u(c))+1088)) = h(n)
	*B(p.Add(a, v(u(c))+1090)) = b(n)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	R = *I(p.Add(a, v(u(l0))+1108))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 14862258, 1))))
	if aL != 1 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+1108)) = 2
i:
	if R != 2 {
		goto j
	}
	aM = i(*B(p.Add(a, v(u(c))+1090)))
	if aM != 1 {
		goto c
	}
	aN = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, aN)
	a = m.M
	T = 0
	*I(p.Add(a, v(u(c))+1092)) = T
	*B(p.Add(a, v(u(c))+1090)) = b(T)
	aO = *I(p.Add(a, v(u(c))+1100))
	if aO != 2 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
c:
	*I(p.Add(a, v(u(l0))+1108)) = 2
j:
	E = *I(p.Add(a, v(u(l0))+1304))
	*I(p.Add(a, v(u(l0))+1276)) = 1
	*J(p.Add(a, v(u(l0))+1228)) = 8589934592
	o = 0
	*I(p.Add(a, v(u(l0))+1284)) = o
	*B(p.Add(a, v(u(l0))+1236)) = b(o)
	*I(p.Add(a, v(u(l0))+1240)) = o
	*J(p.Add(a, v(u(l0))+1292)) = 0
	*I(p.Add(a, v(u(l0))+1220)) = o
	*I(p.Add(a, v(u(l0))+1252)) = o
	e = l0 + 1144
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 49, 1))))
	if aQ&128 == o {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 565
	*I(p.Add(a, v(u(d))+84)) = 338747
	bI = *J(p.Add(a, v(u(d))+84))
	*J(p.Add(a, v(u(d))+72)) = bI
	Fn54362(m, 1, E, e, 0, d+72, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
l:
	F = 0
	*I(p.Add(a, v(u(l0))+1280)) = F
	*B(p.Add(a, v(u(l0))+1236)) = b(F)
	*I(p.Add(a, v(u(l0))+1272)) = 3
	*I(p.Add(a, v(u(l0))+1296)) = d + 83
	*B(p.Add(a, v(u(d))+83)) = b(F)
d:
	w = *I(p.Add(a, v(u(l0))+1152))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+-2)), 0, 2))))
	W = 8
	X = V<<(uint(W)%32) | i(u(V)>>(uint(W)%32))
	Y = X & 65535
	aT = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	z = (aT - x) & w
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if -1 < aU {
		q = Y
		goto e
	}
	if X&65535 != 0 {
		goto m
	}
	q = 0
e:
	if u(x) <= u(q) {
		goto n
	}
	Z = 0
	*B(p.Add(a, v(u(l0))+1236)) = b(Z)
	aa = z + q
	if q != 0 {
		goto o
	}
	G = Z
p:
	*I(p.Add(a, v(u(l0))+1152)) = G
	if (x+-1)&G&-5 != 112 {
		aj = aa
		goto f
	}
	ab = *I(p.Add(a, u(l0)))
	if ab == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 264, 4)))
	if ac == 0 {
		goto b
	}
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(6288), 4)))))
	if aV == 0 {
		goto b
	}
	aw = 12
q:
	bD = *I(p.Add(a, v(u(l0))+1284))
	Fn9058(m, bD)
	a = m.M
	ax = 0
	*I(p.Add(a, v(u(l0))+1284)) = ax
	ay = *I(p.Add(a, v(u(l0))+1220))
	if ay == ax {
		goto r
	}
	Fn54401(m, ay, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1220)) = 0
r:
	t = 0
	*I(p.Add(a, v(u(l0))+1240)) = t
	*I(p.Add(a, v(u(l0))+1160)) = t
	*I(p.Add(a, v(u(l0))+1152)) = t
	*B(p.Add(a, v(u(l0))+1236)) = b(t)
	*I(p.Add(a, v(u(l0))+1280)) = t
	*I(p.Add(a, v(u(l0))+1272)) = t
	*I(p.Add(a, v(u(l0))+1232)) = 8
	Fn57561(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, v(u(l0))+1296))
	*I(p.Add(a, v(u(l0))+1296)) = 0
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	m.G0 = d + 96
	if bH != 0 {
		goto s
	}
	az = aw
t:
	return az
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 568
	*I(p.Add(a, v(u(d))+84)) = 338747
	bJ = *J(p.Add(a, v(u(d))+84))
	*J(p.Add(a, v(u(d))+64)) = bJ
	Fn54360(m, 1, E, 2, e, 0, d+64, c)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto l
	}
a:
	return 0
u:
	Fn58989(m, 795263, 504628, 2365)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	A = *I(p.Add(a, v(u(z))+34))
	aq = 24
	ar = 65280
	as = 8
	C = *I(p.Add(a, v(u(z))+4))
	at = 24
	au = 65280
	av = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = C<<(uint(at)%32) | C&au<<(uint(av)%32) | (i(u(C)>>(uint(av)%32))&au | i(u(C)>>(uint(at)%32)))
	*I(p.Add(a, v(u(d))+44)) = A<<(uint(aq)%32) | A&ar<<(uint(as)%32) | (i(u(A)>>(uint(as)%32))&ar | i(u(A)>>(uint(aq)%32)))
	*I(p.Add(a, v(u(d))+32)) = q
	*I(p.Add(a, v(u(d))+40)) = w
	*I(p.Add(a, v(u(d))+36)) = (x + -1) & w
	by = *I(p.Add(a, k[42]))
	bz = Fn9386(m, by, 1557723, d+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = (x + -1) & (w + Y)
	goto e
o:
	G = aa
	goto p
f:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+aE&1+-6)), 0, 1))))
	if bd&32 != 0 {
		goto v
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1308, 4)))
	*I(p.Add(a, v(u(l0))+1308)) = be + 1
	goto d
b:
	Fn54330(m, e, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn57561(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	K = 1
	r = 0
	g = 0
	*J(p.Add(a, v(u(c))+544)) = g
	ad = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+1120)) = g
	*B(p.Add(a, v(u(c))+1128)) = b(K)
	*I(p.Add(a, v(u(c))+1084)) = r
	*J(p.Add(a, v(u(c))+1076)) = g
	ae = l0 + 572
	*I(p.Add(a, v(u(c))+548)) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = r
	*I(p.Add(a, u(ad))) = ae
	aY = 556
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	a0 = aZ + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(a0))
	*J(p.Add(a, u(c))) = g
	af = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+540)) = r
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = r
	ag = l0 + 28
	*I(p.Add(a, v(u(c))+4)) = ag
	*I(p.Add(a, u(af))) = ag
	a1 = 12
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	a3 = a2 + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(a3))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = g
	*H(p.Add(a, v(u(c))+1088)) = h(r)
	*B(p.Add(a, v(u(c))+1090)) = b(r)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ah = *I(p.Add(a, v(u(l0))+1108))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah<<2)), 14862258, 1))))
	if a4 != 1 {
		goto w
	}
	*I(p.Add(a, v(u(l0))+1108)) = 2
w:
	if ah != 2 {
		goto x
	}
	a5 = i(*B(p.Add(a, v(u(c))+1090)))
	if a5 != 1 {
		goto g
	}
	a6 = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, a6)
	a = m.M
	ai = 0
	*I(p.Add(a, v(u(c))+1092)) = ai
	*B(p.Add(a, v(u(c))+1090)) = b(ai)
	a7 = *I(p.Add(a, v(u(c))+1100))
	if a7 != 2 {
		goto g
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
g:
	*I(p.Add(a, v(u(l0))+1108)) = 2
x:
	*I(p.Add(a, v(u(d))+88)) = 2340
	*I(p.Add(a, v(u(d))+84)) = 504628
	bK = *J(p.Add(a, v(u(d))+84))
	*J(p.Add(a, v(u(d))+24)) = bK
	a8 = Fn54335(m, e, 2, c, d+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn54206(m, e, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 10 {
		aw = 10
		goto q
	}
	bc = *I(p.Add(a, v(u(l0))+1152))
	aj = bc
	goto f
v:
	Fn54330(m, e, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+88)) = 2357
	*I(p.Add(a, v(u(d))+84)) = 504628
	bL = *J(p.Add(a, v(u(d))+84))
	*J(p.Add(a, v(u(d))+16)) = bL
	bg = Fn54335(m, e, 65569, c, d+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	y = 0
	aA = 0
	bi = Fn54390(m, d+92, y, e, y, y, aA, aA, y, c, e, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	if bk != 10 {
		goto u
	}
	Fn57561(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	L = 1
	s = 0
	l = 0
	*J(p.Add(a, v(u(c))+544)) = l
	ak = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = l
	*J(p.Add(a, v(u(c))+1120)) = l
	*B(p.Add(a, v(u(c))+1128)) = b(L)
	*I(p.Add(a, v(u(c))+1084)) = s
	*J(p.Add(a, v(u(c))+1076)) = l
	al = l0 + 572
	*I(p.Add(a, v(u(c))+548)) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = s
	*I(p.Add(a, u(ak))) = al
	bm = 556
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bo = bn + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bo))
	*J(p.Add(a, u(c))) = l
	am = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+540)) = s
	*J(p.Add(a, v(u(c))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = s
	an = l0 + 28
	*I(p.Add(a, v(u(c))+4)) = an
	*I(p.Add(a, u(am))) = an
	bp = 12
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	br = bq + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(br))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = l
	*H(p.Add(a, v(u(c))+1088)) = h(s)
	*B(p.Add(a, v(u(c))+1090)) = b(s)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ao = *I(p.Add(a, v(u(l0))+1108))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao<<2)), 14862258, 1))))
	if bs != 1 {
		goto y
	}
	*I(p.Add(a, v(u(l0))+1108)) = 2
y:
	if ao != 2 {
		goto z
	}
	bt = i(*B(p.Add(a, v(u(c))+1090)))
	if bt != 1 {
		goto h
	}
	bu = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, bu)
	a = m.M
	ap = 0
	*I(p.Add(a, v(u(c))+1092)) = ap
	*B(p.Add(a, v(u(c))+1090)) = b(ap)
	bv = *I(p.Add(a, v(u(c))+1100))
	if bv != 2 {
		goto h
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
h:
	*I(p.Add(a, v(u(l0))+1108)) = 2
z:
	*I(p.Add(a, v(u(d))+88)) = 2379
	*I(p.Add(a, v(u(d))+84)) = 504628
	bM = *J(p.Add(a, v(u(d))+84))
	*J(p.Add(a, v(u(d))+8)) = bM
	bw = Fn54335(m, e, 2, c, d+8)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
s:
	az = 109
	goto t
}
func Fn58790(m *base.Module) {
	a := m.M
	var af, c, z, ag, ah, ai, aj, h, ak, al, am, an, ao, r, s, ap i
	var aq, ar, as, at, au, H, av, K, l, aw, L, f, d, n, N, ax i
	var t, ay, O, P, o, q, az, A, Q, e, aA, C, aB, aC, aD, aE i
	var aF, aG, aH, aI, D, g, aJ, R, aK, aL, aM, w, aN, aO, x, aP i
	var E, T, aQ, W, aR, aS, aT, aU, F, X, aV, Y, aW, aX, aY, aZ i
	var Z, aa, a0, a1, a2, a3, a4, a5, ab, a6, a7, a8, ac, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, y, bi, bj, bk, bl, bm, bn, bo i
	var bp, G, bq, br, ad, bs, ae, bt, bu, bv j
	_, _, _, _, _ = at, aH, aT, aY, a7
	af = m.G0
	c = af - 880
	m.G0 = c
	z = Fn27255(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 8))) = 0
	ah = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18516788, 4)))
	aj = *I(p.Add(a, k[43]))
	h = aj
i:
	if h != ai {
		goto j
	}
	ak = *I(p.Add(a, k[44]))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	Fn58789(m, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(c))+200))
	ao = *I(p.Add(a, v(u(c))+196))
	r = ao
k:
	if r != an {
		goto l
	}
	s = *I(p.Add(a, v(u(c))+196))
	if s == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+200)) = s
	ap = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, s, ap-s)
	a = m.M
m:
	Fn27256(m, z)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = c + 880
		return
	}
e:
	return
c:
	h = h + 16
	goto i
n:
	bj = i(*S(p.Add(a, v(u(c))+179)))
	if -1 < bj {
		goto o
	}
	bk = *I(p.Add(a, v(u(c))+168))
	bl = *I(p.Add(a, v(u(c))+176))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
o:
	bm = i(*S(p.Add(a, v(u(c))+195)))
	if -1 < bm {
		goto c
	}
	bn = *I(p.Add(a, v(u(c))+184))
	bo = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
	goto c
b:
	bh = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	if y == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = y
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	Fn9018(m, y, bi-y)
	a = m.M
p:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto e
j:
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	G = *J(p.Add(a, u(h)))
	at = 0
	au = *I(p.Add(a, k[40]))
	H = base.I32_wrap_i64(G) & 255 * 192
	bq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, au+H+824, i(0), 8)))))
	if v(G) < v(bq) {
		goto c
	}
	av = *I(p.Add(a, k[40]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = 226
	*I(p.Add(a, v(u(c))+544)) = 500776
	br = *J(p.Add(a, v(u(c))+544))
	*J(p.Add(a, u(c))) = br
	K = av + H
	l = K + 704
	Fn52839(m, l, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+544)) = G
	L = K + 800
	f = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if d == f {
		e = f
		goto d
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8)))
	n = base.I32_wrap_i64(j(v(ad) >> 8))
	N = base.I32_popcnt(d)
	if 1 < u(N) {
		goto q
	}
	t = (d + -1) & n
f:
	ay = *I(p.Add(a, u(L)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ay+t<<2)), 0, 4)))
	if O == 0 {
		e = f
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if P == 0 {
		e = f
		goto d
	}
	o = P
r:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == n {
		goto s
	}
	if 1 < u(N) {
		goto t
	}
	A = q & (d + -1)
g:
	if A != t {
		e = f
		goto d
	}
u:
	Q = *I(p.Add(a, u(o)))
	if Q != 0 {
		o = Q
		goto r
	}
	e = f
d:
	if e != 0 {
		goto v
	}
	C = 0
w:
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(aB))
	aC = base.AtomicLoad32_8u(m, l, i(28))
	if aC != 1 {
		goto x
	}
	aD = 0
	base.AtomicStore32_8(m, l, i(28), aD)
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto y
	}
	aH = 0
	aI = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = aI + 1
x:
	if C == 0 {
		goto c
	}
	D = 0
	g = Fn54112(m, bp, D, D, D, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = R
	ae = 0
	*J(p.Add(a, v(u(c))+184)) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = R
	*J(p.Add(a, v(u(c))+168)) = ae
	Fn54231(m, g, c+168, c+184)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(c))+184))
	aM = i(*S(p.Add(a, v(u(c))+195)))
	if aM < 0 {
		goto z
	}
	w = c + 184
A:
	aN = *I(p.Add(a, v(u(c))+168))
	aO = i(*S(p.Add(a, v(u(c))+179)))
	if aO < 0 {
		goto B
	}
	x = c + 168
C:
	aP = *I(p.Add(a, k[45]))
	if 1 < u(aP+-1) {
		Z = w
		aa = x
		goto D
	}
	E = Fn9478(m, w)
	a = m.M
	if E == 0 {
		goto E
	}
	base.MemoryCopy(m, c+544, w, E)
E:
	T = c + 544
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T+E)), 0, 1))) = b(aQ)
	W = *I(p.Add(a, k[12]))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 108, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, W, T)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	F = Fn9478(m, x)
	a = m.M
	if F == 0 {
		goto F
	}
	base.MemoryCopy(m, c+208, x, F)
F:
	X = c + 208
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X+F)), 0, 1))) = b(aV)
	Y = *I(p.Add(a, k[12]))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 48, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, Y, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = c + 544
	aa = c + 208
D:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1500, 4)))
	a1 = Fn46533(m, z, 4, aa, Z, 0, a0, 2, c+164)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto G
	}
	Fn58989(m, 0, 512156, 819)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn54227(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	r = r + 4
	goto k
q:
	if u(n) < u(d) {
		t = n
		goto f
	}
	ax = base.I32_rem_u_s(n, d)
	t = ax
	goto f
s:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if bs != ad {
		goto u
	}
	e = o
	goto d
t:
	if u(q) < u(d) {
		A = q
		goto g
	}
	az = base.I32_rem_u_s(q, d)
	A = az
	goto g
v:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	C = aA
	goto w
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto n
a:
	ba = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 179, 1))))
	if -1 < bb {
		goto H
	}
	bc = *I(p.Add(a, v(u(c))+168))
	bd = *I(p.Add(a, v(u(c))+176))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
H:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 195, 1))))
	if -1 < be {
		goto I
	}
	bf = *I(p.Add(a, v(u(c))+184))
	bg = *I(p.Add(a, v(u(c))+192))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto b
z:
	w = aL
	goto A
B:
	x = aN
	goto C
G:
	Fn27022(m, c+196, c+164)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn56990(m, g, C)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*U(p.Add(a, v(u(c))+544)) = u(bt)
	ab = Fn58791(m, c+12, 3, 14019, c+544, g+20)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 11150376
	a7 = Fn59015(m, ab)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ac = 0
	Fn53890(m, g, ac, ac)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn58815(m *base.Module, l0 int32) {
	a := m.M
	var r, aC, c, aD, P, Q, aE, aF, R, aG, S, T, aH, aI, aJ, d i
	var F, t, W, X, aK, aL, aM, Y, Z, aN, aO, aP, G, aQ, aR, aS i
	var aT, aU, aV, aW, w, e, K, x, aa, ab, aX, aY, aZ, ac, ad, a0 i
	var a1, a2, L, a3, a4, a5, ae, A, af, ag, ah, ai, C, aj, ak, al i
	var D, a6, am, a7, a8, an, a9, ba, bb, bc, bd, be, bf, bg, ao, bh i
	var bi, E, bj, bk, bl, bm, g, bn, bo, bp, bq, br, y, bs, ap, bt i
	var f, N, z, aq, ar, bu, bv, bw, as, at, bx, by, bz, bA, au, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var s, l, bS, n, av, aw, ax, ay, az, aA, aB, O, o, bT, bU, q j
	var bV j
	_, _, _, _, _, _, _, _, _, _ = aE, aH, aK, aN, aX, a0, bl, bu, bx, bQ
	r = 0
	s = 0
	aC = m.G0
	c = aC - 1184
	m.G0 = c
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aD, i(112), 8))), v(s))
	P = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = r
	Q = c + 52
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4))) = r
	*J(p.Add(a, v(u(c))+564)) = s
	*I(p.Add(a, v(u(c))+36)) = Q
	aE = 44
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4)))))
	R = 1
	aG = aF + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(aG))
	S = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = r
	T = c + 596
	*I(p.Add(a, u(S))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = r
	*J(p.Add(a, v(u(c))+1108)) = s
	*I(p.Add(a, v(u(c))+580)) = T
	aH = 588
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4)))))
	aJ = aI + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4))), u(aJ))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1124, 4))) = r
	*B(p.Add(a, v(u(c))+1122)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1136, 4))) = r
	d = c + 32
	F = 1
	t = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	W = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(F)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = l
	X = c + 596
	*I(p.Add(a, v(u(d))+548)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = t
	*I(p.Add(a, u(W))) = X
	aK = 556
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aM = aL + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aM))
	*J(p.Add(a, u(d))) = l
	Y = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = t
	Z = c + 52
	*I(p.Add(a, v(u(d))+4)) = Z
	*I(p.Add(a, u(Y))) = Z
	aN = 12
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aP = aO + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aP))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 8))) = 21474836480
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 78
	*I(p.Add(a, v(u(c))+1176)) = 500776
	bS = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+24)) = bS
	G = 0
	aQ = Fn53750(m, c+1168, 18514668, 2, G, G, c+24, c+32, G)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 184, 4)))
	aT = *I(p.Add(a, k[37]))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(aS+aT+-476)), 0, 8)))
	Fn57561(m, c+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, k[46]))
	av = 56
	aw = 65280
	ax = 40
	ay = 16711680
	az = 24
	aA = 4278190080
	aB = 8
	O = n<<(uint(av)%64) | n&aw<<(uint(ax)%64) | (n&ay<<(uint(az)%64) | n&aA<<(uint(aB)%64)) | (j(v(n)>>(uint(aB)%64))&aA | j(v(n)>>(uint(az)%64))&ay | (j(v(n)>>(uint(ax)%64))&aw | j(v(n)>>(uint(av)%64))))
	Fn58811(m, aV+80, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = 0
e:
	if 127 < u(w) {
		goto f
	}
	e = c + 32
	K = 1
	x = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = o
	aa = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(K)
	*I(p.Add(a, v(u(e))+1084)) = x
	*J(p.Add(a, v(u(e))+1076)) = o
	ab = c + 596
	*I(p.Add(a, v(u(e))+548)) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = x
	*I(p.Add(a, u(aa))) = ab
	aX = 556
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	aZ = aY + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(aZ))
	*J(p.Add(a, u(e))) = o
	ac = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = o
	*I(p.Add(a, v(u(e))+540)) = x
	*J(p.Add(a, v(u(e))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = x
	ad = c + 52
	*I(p.Add(a, v(u(e))+4)) = ad
	*I(p.Add(a, u(ac))) = ad
	a0 = 12
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	a2 = a1 + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(a2))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = o
	*H(p.Add(a, v(u(e))+1088)) = h(x)
	*B(p.Add(a, v(u(e))+1090)) = b(x)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*J(p.Add(a, v(u(c))+1168)) = 21474836480
	*I(p.Add(a, v(u(c))+1180)) = 78
	*I(p.Add(a, v(u(c))+1176)) = 500776
	bT = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+8)) = bT
	L = 0
	a3 = Fn53750(m, c+1168, 18514668, 2, L, L, c+8, c+32, L)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 184, 4)))
	ae = a5 + w<<3
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 60, 4)))
	af = 24
	ag = 65280
	ah = 8
	ai = A<<(uint(af)%32) | A&ag<<(uint(ah)%32) | (i(u(A)>>(uint(ah)%32))&ag | i(u(A)>>(uint(af)%32)))
	if ai == -1 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ae+56)), 0, 4)))
	aj = 24
	ak = 65280
	al = 8
	D = C<<(uint(aj)%32) | C&ak<<(uint(al)%32) | (i(u(C)>>(uint(al)%32))&ak | i(u(C)>>(uint(aj)%32)))
	if 50799999 < u(D+50800016) {
		am = D
		goto g
	}
	a6 = base.I32_rem_u_s(-17-D, i(127))
	am = a6 + 1
g:
	a7 = Fn58704(m, am)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto b
	}
	an = Fn58806(m, w, D, ai, O, l0, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if ba == w {
		goto h
	}
	Fn58989(m, 71482, 513647, 651)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bP = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn53157(m, c+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto j
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
j:
	return
f:
	bf = *I(p.Add(a, k[47]))
	Fn52827(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ao = *I(p.Add(a, k[47]))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	bi = *I(p.Add(a, u(ao)))
	E = bi
k:
	if E != bh {
		goto l
	}
	bj = *I(p.Add(a, k[47]))
	Fn52836(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn53157(m, c+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.G0 = c + 1184
	return
b:
	Fn57561(m, c+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = w + 1
	goto e
h:
	bc = *I(p.Add(a, k[40]))
	*I(p.Add(a, v(u(c))+1176)) = an
	Fn58812(m, bc+68, c+1176)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 12, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+1180)) = 401
	*I(p.Add(a, v(u(c))+1176)) = 338445
	bU = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+16)) = bU
	Fn58611(m, bo, 0, c+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	y = 0
m:
	if 127 < u(y) {
		goto d
	}
	bs = *I(p.Add(a, u(g)))
	ap = Fn58803(m, bs, y)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ap == -1 {
		goto d
	}
	f = c + 32
	N = 1
	z = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = q
	aq = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(f))+1084)) = z
	*J(p.Add(a, v(u(f))+1076)) = q
	ar = c + 596
	*I(p.Add(a, v(u(f))+548)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = z
	*I(p.Add(a, u(aq))) = ar
	bu = 556
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	bw = bv + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(bw))
	*J(p.Add(a, u(f))) = q
	as = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = q
	*I(p.Add(a, v(u(f))+540)) = z
	*J(p.Add(a, v(u(f))+532)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = z
	at = c + 52
	*I(p.Add(a, v(u(f))+4)) = at
	*I(p.Add(a, u(as))) = at
	bx = 12
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	bz = by + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(bz))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = q
	*H(p.Add(a, v(u(f))+1088)) = h(z)
	*B(p.Add(a, v(u(f))+1090)) = b(z)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	bA = *I(p.Add(a, u(g)))
	au = Fn58806(m, y, bA, ap, O, l0, c+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if bC == y {
		goto n
	}
	Fn58989(m, 71482, 513647, 686)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
d:
	bH = *I(p.Add(a, v(u(g))+28))
	Fn52833(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = i(*B(p.Add(a, v(u(g))+8)))
	if bJ != 0 {
		goto c
	}
	bK = Fn52829(m, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto c
	}
	bM = *I(p.Add(a, v(u(l0))+4))
	bN = *I(p.Add(a, u(l0)))
	if bq-bp != bM-bN {
		goto c
	}
	Fn52835(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
c:
	E = E + 4
	goto k
n:
	bE = *I(p.Add(a, v(u(g))+28))
	*I(p.Add(a, v(u(c))+1176)) = au
	Fn58812(m, bE, c+1176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn57561(m, c+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	y = y + 1
	goto m
}
func Fn61218(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var o, a, al, am, aE, aF, aG, aH, an, q, ao, ap, r, aq, ar, as i
	var aI, aJ, at, au, av, aK, aL, aw, ax, aM, ay, aN, aO, az, aP, aQ i
	var aR, s, t, w, x, y, z, A, C, D, E, F, G, K, L, N i
	var aA, aS, aB, aC i
	var c, e, ak, aD d
	var f, O, P, Q, R, T, U, V, g, h, W, X, Y, Z, aa, ab j
	var ac, k, l, ad, ae, af, ag, ah, ai, aj, n j
	if !(1 <= l2) {
		return d(1)
	}
	o = l0 + 16
	a = l1
	al = l2
	c = d(1)
c:
	am = i(*B(p.Add(b, base.MemoryEA(m, v(u(o+4)), 0, 1))))
	switch am {
	case 0:
		ak = c
		aA = am
		goto b
	default:
		aD = d(-1)
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	}
p:
	return aD
q:
	aD = ak
	goto p
b:
	aS = i(*H(p.Add(b, base.MemoryEA(m, v(u(o)), 0, 2))))
	aB = aS << 1
	aC = aA - aB
	if 0 < aC {
		o = o + 56
		a = a + aB
		al = aC
		c = ak
		goto c
	}
	goto q
a:
	ak = e
	aA = al
	goto b
h:
	l = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	ad = 56
	ae = 65280
	af = 40
	ag = 16711680
	ah = 24
	ai = 4278190080
	aj = 8
	n = *J(p.Add(b, u(a)))
	e = base.F64_mul(c, base.F64_sub(base.F64_reinterpret_i64(l<<(uint(ad)%64)|l&ae<<(uint(af)%64)|(l&ag<<(uint(ah)%64)|l&ai<<(uint(aj)%64))|(j(v(l)>>(uint(aj)%64))&ai|j(v(l)>>(uint(ah)%64))&ag|(j(v(l)>>(uint(af)%64))&ae|j(v(l)>>(uint(ad)%64))))), base.F64_reinterpret_i64(n<<(uint(ad)%64)|n&ae<<(uint(af)%64)|(n&ag<<(uint(ah)%64)|n&ai<<(uint(aj)%64))|(j(v(n)>>(uint(aj)%64))&ai|j(v(n)>>(uint(ah)%64))&ag|(j(v(n)>>(uint(af)%64))&ae|j(v(n)>>(uint(ad)%64)))))))
	goto a
g:
	F = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	G = 24
	K = 65280
	L = 8
	N = *I(p.Add(b, u(a)))
	e = base.F64_mul(c, base.F64_sub(base.F64_promote_f32(base.F32_reinterpret_i32(F<<(uint(G)%32)|F&K<<(uint(L)%32)|(i(u(F)>>(uint(L)%32))&K|i(u(F)>>(uint(G)%32))))), base.F64_promote_f32(base.F32_reinterpret_i32(N<<(uint(G)%32)|N&K<<(uint(L)%32)|(i(u(N)>>(uint(L)%32))&K|i(u(N)>>(uint(G)%32)))))))
	goto a
l:
	h = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	k = *J(p.Add(b, u(a)))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i64_u(h<<(uint(W)%64)|h&X<<(uint(Y)%64)|(h&Z<<(uint(aa)%64)|h&ab<<(uint(ac)%64))|(j(v(h)>>(uint(ac)%64))&ab|j(v(h)>>(uint(aa)%64))&Z|(j(v(h)>>(uint(Y)%64))&X|j(v(h)>>(uint(W)%64))))), base.F64_convert_i64_u(k<<(uint(W)%64)|k&X<<(uint(Y)%64)|(k&Z<<(uint(aa)%64)|k&ab<<(uint(ac)%64))|(j(v(k)>>(uint(ac)%64))&ab|j(v(k)>>(uint(aa)%64))&Z|(j(v(k)>>(uint(Y)%64))&X|j(v(k)>>(uint(W)%64)))))))
	goto a
k:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	T = 24
	U = 4278190080
	V = 8
	g = *J(p.Add(b, u(a)))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i64_s(f<<(uint(O)%64)|f&P<<(uint(Q)%64)|(f&R<<(uint(T)%64)|f&U<<(uint(V)%64))|(j(v(f)>>(uint(V)%64))&U|j(v(f)>>(uint(T)%64))&R|(j(v(f)>>(uint(Q)%64))&P|j(v(f)>>(uint(O)%64))))), base.F64_convert_i64_s(g<<(uint(O)%64)|g&P<<(uint(Q)%64)|(g&R<<(uint(T)%64)|g&U<<(uint(V)%64))|(j(v(g)>>(uint(V)%64))&U|j(v(g)>>(uint(T)%64))&R|(j(v(g)>>(uint(Q)%64))&P|j(v(g)>>(uint(O)%64)))))))
	goto a
j:
	z = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	A = 24
	C = 65280
	D = 8
	E = *I(p.Add(b, u(a)))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i32_u(z<<(uint(A)%32)|z&C<<(uint(D)%32)|(i(u(z)>>(uint(D)%32))&C|i(u(z)>>(uint(A)%32)))), base.F64_convert_i32_u(E<<(uint(A)%32)|E&C<<(uint(D)%32)|(i(u(E)>>(uint(D)%32))&C|i(u(E)>>(uint(A)%32))))))
	goto a
f:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	t = 24
	w = 65280
	x = 8
	y = *I(p.Add(b, u(a)))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i32_s(s<<(uint(t)%32)|s&w<<(uint(x)%32)|(i(u(s)>>(uint(x)%32))&w|i(u(s)>>(uint(t)%32)))), base.F64_convert_i32_s(y<<(uint(t)%32)|y&w<<(uint(x)%32)|(i(u(y)>>(uint(x)%32))&w|i(u(y)>>(uint(t)%32))))))
	goto a
n:
	aM = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 1))))
	ay = 8
	aN = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 5, 1))))
	aO = i(*B(p.Add(b, v(u(a))+3)))
	az = 16
	aP = i(*B(p.Add(b, v(u(a))+1)))
	aQ = i(*B(p.Add(b, v(u(a))+2)))
	aR = i(*B(p.Add(b, u(a))))
	e = base.F64_mul(c, base.F64_convert_i32_s(aM<<(uint(ay)%32)|aN|aO<<(uint(az)%32)-(aP<<(uint(ay)%32)|aQ|aR<<(uint(az)%32))))
	goto a
m:
	as = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 3, 1))))
	aI = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 5, 1))))
	aJ = i(*B(p.Add(b, v(u(a))+4)))
	at = as&255<<16 | aI | aJ<<8
	if as < 0 {
		goto r
	}
	au = at
s:
	av = i(*S(p.Add(b, u(a))))
	aK = i(*B(p.Add(b, v(u(a))+2)))
	aL = i(*B(p.Add(b, v(u(a))+1)))
	aw = av&255<<16 | aK | aL<<8
	if av < 0 {
		goto t
	}
	ax = aw
u:
	e = base.F64_mul(c, base.F64_convert_i32_s(au-ax))
	goto a
i:
	ap = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 2))))
	r = 8
	aq = 65535
	ar = i(*H(p.Add(b, u(a))))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i32_u((ap<<(uint(r)%32)|i(u(ap)>>(uint(r)%32)))&aq), base.F64_convert_i32_u((ar<<(uint(r)%32)|i(u(ar)>>(uint(r)%32)))&aq)))
	goto a
e:
	an = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 2))))
	q = 8
	ao = i(*H(p.Add(b, u(a))))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i32_s(base.I32_extend16_s(an<<(uint(q)%32)|i(u(an)>>(uint(q)%32)))), base.F64_convert_i32_s(base.I32_extend16_s(ao<<(uint(q)%32)|i(u(ao)>>(uint(q)%32))))))
	goto a
d:
	aG = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	aH = i(*B(p.Add(b, u(a))))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i32_u(aG), base.F64_convert_i32_u(aH)))
	goto a
o:
	aE = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	aF = i(*S(p.Add(b, u(a))))
	e = base.F64_mul(c, base.F64_sub(base.F64_convert_i32_s(aE), base.F64_convert_i32_s(aF)))
	goto a
r:
	au = at | -16777216
	goto s
t:
	ax = aw | -16777216
	goto u
}
func Fn66436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ak, al, s, t, w, T, am, an, U, V, k, l, g, ao, aR i
	var aS, W, ap, x, X, aq, Y, h, ar, y, z, as, n, at, au, A i
	var C, D, aT, aU, aV, aW, av, aw, ax, Z, j, E, aa, ay, az, aA i
	var ab, aX, F, e, aY, aZ, o, G, ac, H, J, aB, q, aC, aD, aE i
	var K, L, N, aF, aG, O, P, Q, ad, aH, aI, aJ, ae, a0, aK, aL i
	var r, f, aM, R, a1, af, ag, ah, a2, a3, a4, a5, ai, aj, aN, aO i
	var aP, aQ, c i
	d = 0
	if l0 == l1 {
		c = d
		goto a
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u((ak+-58)&255) < 247 {
		c = d
		goto a
	}
	al = ak + -48
	if l0+1 == l1 {
		U = al
		goto f
	}
	s = -8
	t = al
n:
	w = l0 + s
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(w+9)), 0, 1))))
	if u((T+-58)&255) < 246 {
		goto o
	}
	if s == 0 {
		U = t
		goto f
	}
	am = t*10 + T + -48
	an = s + 1
	if l0+an+9 != l1 {
		s = an
		t = am
		goto n
	}
	U = am
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = U
	return 0
a:
	return c
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	if T != 36 {
		c = d
		goto a
	}
	if w+10 == l1 {
		c = d
		goto a
	}
	V = w + 11
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(w+10)), 0, 1))))
	if 64 < k {
		aK = k
		aL = V
		goto g
	}
	if k <= 48 {
		goto p
	}
	x = k
	X = V
q:
	if u(x) < 58 {
		Y = x
		h = X
		goto h
	}
	r = x
	f = X
b:
	aM = r & 255
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 14735424, 1))))
	if aM != 118 {
		goto r
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if a1 != 0 {
		c = d
		goto a
	}
r:
	if base.I32_extend8_s(R) <= -1 {
		goto s
	}
	aP = f
	aQ = R
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 14, 1))) = b(aQ)
	c = aP
	goto a
g:
	r = aK
	f = aL
	goto b
c:
	if F&255 != 46 {
		aK = F
		aL = e
		goto g
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	aZ = aY | 32
	*B(p.Add(a, v(u(l2))+12)) = b(aZ)
	if e == l1 {
		c = d
		goto a
	}
	o = e + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ac = G + -48
	if 9 < u(ac&255) {
		goto u
	}
	if o == l1 {
		K = G
		L = ac
		N = o
		goto d
	}
	H = 0
	J = ac
v:
	aB = e + H
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(aB+1)), 0, 1))))
	if u((q+-58)&255) < 246 {
		goto w
	}
	if H == 8 {
		K = q
		L = J
		N = e + 10
		goto d
	}
	aC = J*10 + q + -48
	aD = 1
	aE = H + aD
	if e+aE+aD != l1 {
		H = aE
		J = aC
		goto v
	}
	K = q
	L = aC
	N = l1
d:
	*I(p.Add(a, v(u(l2))+8)) = L
	r = K
	f = N
	goto b
x:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	aW = aV | 32
	*B(p.Add(a, v(u(l2))+12)) = b(aW)
	if g == l1 {
		c = d
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u((av+-58)&255) < 247 {
		c = d
		goto a
	}
	aw = av + -48
	ax = g + 1
	if ax == l1 {
		ab = aw
		goto i
	}
	Z = -8
	j = ax
	E = aw
y:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if u((aa+-58)&255) < 246 {
		goto z
	}
	if Z == 0 {
		ab = E
		goto i
	}
	ay = 1
	az = E*10 + aa + -48
	aA = j + ay
	if aA != l1 {
		Z = Z + ay
		j = aA
		E = az
		goto y
	}
	ab = az
i:
	*I(p.Add(a, v(u(l2))+4)) = ab ^ -1
	return 0
h:
	ar = Y&255 + -48
	if h != l1 {
		goto A
	}
	A = Y
	C = h
	D = ar
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = D
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	aU = aT | 32
	*B(p.Add(a, v(u(l2))+12)) = b(aU)
	F = A
	e = C
	goto c
B:
	aq = l & 255
	if aq == 42 {
		goto x
	}
	if aq != 48 {
		F = l
		e = g
		goto c
	}
	Y = l
	h = g
	goto h
p:
	l = k
	g = V
C:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255)), 14735424, 1))))
	if ao&224 != 192 {
		goto B
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	aS = aR | ao&31
	*B(p.Add(a, v(u(l2))+12)) = b(aS)
	if g == l1 {
		c = d
		goto a
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ap = g + 1
	if W < 49 {
		l = W
		g = ap
		goto C
	}
	x = W
	X = ap
	goto q
A:
	y = 0
	z = ar
D:
	as = h + y
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if u((n+-58)&255) < 246 {
		goto E
	}
	if y == 8 {
		A = n
		C = h + 9
		D = z
		goto e
	}
	at = z*10 + n + -48
	au = y + 1
	if h+au != l1 {
		y = au
		z = at
		goto D
	}
	A = n
	C = l1
	D = at
	goto e
E:
	A = n
	C = as + 1
	D = z
	goto e
z:
	*I(p.Add(a, v(u(l2))+4)) = E ^ -1
	if aa != 36 {
		c = d
		goto a
	}
	if j+1 == l1 {
		c = d
		goto a
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+1)), 0, 1))))
	F = aX
	e = j + 2
	goto c
u:
	if G != 42 {
		goto F
	}
	if o == l1 {
		c = d
		goto a
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if u((aF+-58)&255) < 247 {
		c = d
		goto a
	}
	aG = aF + -48
	if e+2 == l1 {
		ae = aG
		goto j
	}
	O = aG
	P = -8
G:
	Q = e + P
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q+10)), 0, 1))))
	if u((ad+-58)&255) < 246 {
		goto H
	}
	if P == 0 {
		ae = O
		goto j
	}
	aH = 10
	aI = O*aH + ad + -48
	aJ = P + 1
	if e+aJ+aH != l1 {
		O = aI
		P = aJ
		goto G
	}
	ae = aI
j:
	*I(p.Add(a, v(u(l2))+8)) = ae ^ -1
	return 0
w:
	K = q
	L = J
	N = aB + 2
	goto d
F:
	*I(p.Add(a, v(u(l2))+8)) = 0
	r = G
	f = o
	goto b
H:
	*I(p.Add(a, v(u(l2))+8)) = O ^ -1
	if ad != 36 {
		c = d
		goto a
	}
	if Q+11 == l1 {
		c = d
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+11)), 0, 1))))
	r = a0
	f = Q + 12
	goto b
s:
	if 191 < u(R&255) {
		c = d
		goto a
	}
	if f == l1 {
		c = d
		goto a
	}
	af = f + 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ah = R & 63
	if ah != 0 {
		goto k
	}
	if ag&255 != 104 {
		goto k
	}
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(a2)
	if af == l1 {
		c = d
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	ai = f + 2
	aj = a3
l:
	aN = aj & 255
	if aN == 118 {
		c = d
		goto a
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(aN)), 14735424, 1))))
	if aO < 0 {
		c = d
		goto a
	}
	aP = ai
	aQ = aO
	goto t
k:
	if ah != 2 {
		goto m
	}
	if ag&255 != 108 {
		goto m
	}
	a4 = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(a4)
	if af == l1 {
		c = d
		goto a
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	ai = f + 2
	aj = a5
	goto l
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(ah)
	ai = af
	aj = ag
	goto l
}
