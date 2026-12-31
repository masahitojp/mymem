package p200

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p199"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, o, K, q, g, V, W, X, Y, Z, aa, ab, ac, ad i
	var L, ae, N, af, O, ag, P, ah, Q, ai, R, r, s, h, j, S i
	var k, aj, t, ak, al, w, am, an, x, ao, ap, T, aq, y, z, f i
	var A, ar, n, l, B, C, D, aD, as, aE, at, aF, au, aG, E, F i
	var av, G, aw, ax, H, ay, az, J, aA, aB, U, aC, b i
	if 1 <= l3 {
		goto b
	}
	r = 0
c:
	if l4 == 0 {
		b = r
		goto a
	}
	s = l3 << 2
	if -1 < l4 {
		goto d
	}
	h = l2 + s
	j = l4
	S = r
	k = l0 + s
e:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0 - (S + aj)
	if aj != 0 {
		goto f
	}
	t = S
g:
	if j == -1 {
		b = t
		goto a
	}
	ak = 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h+ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+ak)), 0, 4))) = 0 - (t + al)
	if al != 0 {
		goto h
	}
	w = t
i:
	if j == -2 {
		b = w
		goto a
	}
	am = 8
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h+am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+am)), 0, 4))) = 0 - (w + an)
	if an != 0 {
		goto j
	}
	x = w
k:
	if 4294967292 < u(j) {
		b = x
		goto a
	}
	ao = 12
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h+ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+ao)), 0, 4))) = 0 - (x + ap)
	if ap != 0 {
		goto l
	}
	T = x
m:
	if j == -4 {
		b = T
		goto a
	}
	aq = 16
	h = h + aq
	j = j + 4
	S = T
	k = k + aq
	goto e
b:
	c = l0
	d = l1
	e = l2
	o = 0
	K = l3
n:
	if 3 < u(K) {
		goto o
	}
	q = o
	g = 0
p:
	if l3&3<<2 == g {
		r = q
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 4)))
	W = V - q
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4))) = W - X
	q = base.B2i32(u(W) < u(X)) + base.B2i32(u(V) < u(q))
	g = g + 4
	goto p
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = Y - o
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Z - aa
	if u(Y) < u(o) {
		goto q
	}
	ab = 0
r:
	ac = 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 4)))
	L = ab - base.B2i32(u(Z) < u(aa)) + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e+ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = L - ae
	N = 8
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 4)))
	O = af - base.B2i32(u(L) < u(ae)) - base.B2i32(u(ad) < u(L))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 4))) = O - ag
	P = 12
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 4)))
	Q = ah - base.B2i32(u(O) < u(ag)) - base.B2i32(u(af) < u(O))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 4))) = Q - ai
	R = 16
	c = c + R
	d = d + R
	e = e + R
	o = base.B2i32(u(ah) < u(Q)) + base.B2i32(u(Q) < u(ai))
	K = K + -4
	goto n
q:
	ab = -1
	goto r
a:
	return b
d:
	y = l0
	z = l1
	f = l4
	A = r
s:
	if A != 0 {
		goto t
	}
	ar = l3 << 2
	n = 0
	l = f
	B = n
u:
	C = y + ar + B
	D = z + ar + B
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aD
	if u(l) < 2 {
		b = n
		goto a
	}
	as = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D+as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+as)), 0, 4))) = aE
	if l == 2 {
		b = n
		goto a
	}
	at = 8
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(D+at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+at)), 0, 4))) = aF
	if u(l) < 4 {
		b = n
		goto a
	}
	au = 12
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D+au)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+au)), 0, 4))) = aG
	if l == 4 {
		b = n
		goto a
	}
	l = l + -4
	B = B + 16
	goto u
f:
	t = 1
	goto g
h:
	w = 1
	goto i
j:
	x = 1
	goto k
l:
	T = 1
	goto m
t:
	E = y + s
	F = z + s
	av = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = av - A
	if av != 0 {
		goto v
	}
	G = A
w:
	if f < 2 {
		b = G
		goto a
	}
	aw = 4
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F+aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+aw)), 0, 4))) = ax - G
	if ax != 0 {
		goto x
	}
	H = G
y:
	if f == 2 {
		b = H
		goto a
	}
	ay = 8
	az = *I(p.Add(a, base.MemoryEA(m, v(u(F+ay)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+ay)), 0, 4))) = az - H
	if az != 0 {
		goto z
	}
	J = H
A:
	if u(f) < 4 {
		b = J
		goto a
	}
	aA = 12
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(F+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+aA)), 0, 4))) = aB - J
	if aB != 0 {
		goto B
	}
	U = J
C:
	if f == 4 {
		b = U
		goto a
	}
	aC = 16
	y = y + aC
	z = z + aC
	f = f + -4
	A = U
	goto s
v:
	G = 0
	goto w
x:
	H = 0
	goto y
z:
	J = 0
	goto A
B:
	U = 0
	goto C
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, ai, e, n, f, aj, A, C, D, k, b, o, q, E, ak, r i
	var al, am, an, F, G, ao, ap, aq, s, H, J, ar, as, at, au, K i
	var av, aw, ax, L, N, O, ay, az, aA, P, aB, aC, aD, aE, aF, aG i
	var aH, g, t, h, aI, Q, R, S, l, c, w, x, T, aJ, y, aK i
	var aL, aM, U, V, aN, aO, aP, z, W, X, aQ, aR, aS, aT, Y, aU i
	var aV, aW, Z, aa, ab, aX, aY, aZ, ac, j, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, ad, bb, bc, bd, ae, be, bf, bg, bh, bi, af i
	var bj, bk, bl, bm, bn, ag, d i
	_, _ = ak, aJ
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if ah == 0 {
		goto c
	}
f:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = n + -1
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aj&4 == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(e))+8))
	C = 0
	if C < A {
		goto h
	}
	D = C
i:
	k = 0
	b = k
	o = k
	q = k
	E = k
j:
	if D == b {
		goto k
	}
	ak = base.B2i32(f == b)
	if f == b {
		goto l
	}
	r = E
m:
	al = *I(p.Add(a, u(e)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+o)), 0, 4)))
	an = Fn1357(m, am)
	a = m.M
	if f == b {
		goto n
	}
	F = 0
o:
	b = b + 1
	o = o + 4
	q = (r^-1)&32 + q + F
	E = r
	goto j
c:
	return 0
p:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	if N == 0 {
		P = L
		goto q
	}
	O = *I(p.Add(a, v(u(l2))+16))
	ay = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, l0, O, O, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto c
	}
	aA = *I(p.Add(a, u(l0)))
	P = aA
q:
	aB = *I(p.Add(a, v(u(l2))+8))
	aC = *I(p.Add(a, v(u(l3))+8))
	aD = *I(p.Add(a, v(u(l2))+16))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 128, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i, i) i)(m, l0, aB, aC, aD, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto c
	}
r:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = t + -1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aI&4 == 0 {
		goto s
	}
	Q = *I(p.Add(a, v(u(g))+8))
	R = 0
	if R < Q {
		goto t
	}
	S = R
u:
	l = 0
	c = l
	w = l
	x = l
	T = l
v:
	if S == c {
		goto w
	}
	aJ = base.B2i32(h == c)
	if h == c {
		goto x
	}
	y = T
y:
	aK = *I(p.Add(a, u(g)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+w)), 0, 4)))
	aM = Fn1357(m, aL)
	a = m.M
	if h == c {
		goto z
	}
	U = 0
A:
	c = c + 1
	w = w + 4
	x = (y^-1)&32 + x + U
	T = y
	goto v
B:
	aw = *I(p.Add(a, v(u(l2))+16))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	if ax == 0 {
		goto f
	}
	goto p
d:
	H = -1
	J = 0
	ar = Fn1677(m, ai, s+H, H, J, J, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto B
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 526315, 731, 386929)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 16, 524291, K, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return 0
g:
	if n != 0 {
		goto C
	}
	s = 0
	goto d
h:
	D = A
	goto i
k:
	if n != 0 {
		goto D
	}
	G = 0
E:
	s = G
	goto d
l:
	r = -1
	goto m
n:
	F = an
	goto o
D:
	G = q
	goto E
C:
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+f<<2)), 0, 4)))
	aq = Fn1357(m, ap)
	a = m.M
	s = aq + f<<5
	goto d
a:
	return 0
F:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 144, 4)))
	if aa == 0 {
		ac = Z
		goto G
	}
	ab = *I(p.Add(a, v(u(l1))+12))
	aX = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, ab, ab, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
	aZ = *I(p.Add(a, u(l0)))
	ac = aZ
G:
	j = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	a1 = *I(p.Add(a, v(u(l3))+8))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 132, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i, i) i)(m, l0, a0, a1, l4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		d = j
		goto b
	}
	a5 = *I(p.Add(a, v(u(l1))+8))
	a6 = *I(p.Add(a, v(u(l1))+16))
	a7 = *I(p.Add(a, u(l0)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 132, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, l0, a5, a6, l4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		d = j
		goto b
	}
	ad = *I(p.Add(a, v(u(l1))+8))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	bc = Fn1938(m, ad, ad, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		d = j
		goto b
	}
	ae = *I(p.Add(a, v(u(l1))+16))
	be = *I(p.Add(a, v(u(l1))+12))
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 128, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i, i, i) i)(m, l0, ae, ae, be, l4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		d = j
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+8))
	bj = *I(p.Add(a, v(u(l1))+12))
	bk = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 128, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i, i, i, i) i)(m, l0, af, af, bj, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		d = j
		goto b
	}
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = ag
	d = 1
b:
	return d
H:
	aV = *I(p.Add(a, v(u(l1))+12))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if aW == 0 {
		goto r
	}
	goto F
e:
	W = -1
	X = 0
	aQ = Fn1677(m, aH, z+W, W, X, X, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 526315, 746, 386929)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = 0
	Fn2574(m, 16, 524291, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return 0
s:
	if t != 0 {
		goto I
	}
	z = 0
	goto e
t:
	S = Q
	goto u
w:
	if t != 0 {
		goto J
	}
	V = 0
K:
	z = V
	goto e
x:
	y = -1
	goto y
z:
	U = aM
	goto A
J:
	V = x
	goto K
I:
	aN = *I(p.Add(a, u(g)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+h<<2)), 0, 4)))
	aP = Fn1357(m, aO)
	a = m.M
	z = aP + h<<5
	goto e
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, l, A, C, D, E, F, G, k, H, n, K i
	var L, N, O, d, e, P, Q, R, o, g, h, S, q, r, f, T i
	var U, V, W, X, s, Y, c i
	var t, Z, aa, ab, ac j
	w = m.G0
	b = w - 80
	m.G0 = b
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if x&8 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531420, 1038, 348702)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 147, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = b + 80
	return c
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if C != 0 {
		goto e
	}
	D = Fn3368(m, l0, -1, 2048, 4102, l2, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto b
	}
a:
	return 0
e:
	if -1 < l2 {
		goto f
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531420, 1049, 348702)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 221, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = k
	goto b
f:
	if l2 == 0 {
		c = 1
		goto b
	}
	n = Fn3363(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	L = Fn3819(m, n, 256168)
	a = m.M
	if L != 0 {
		goto h
	}
g:
	N = Fn3373(m, l0, 0, 256168, 2048, 4102, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
h:
	d = 0
	e = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = d
	*I(p.Add(a, v(u(e))+8)) = d
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 256168
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = t
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = P
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = aa
	Q = Fn3362(m, l0, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, v(u(b))+48))
	if o == -1 {
		c = d
		goto b
	}
	g = o + l2
	if g == 0 {
		c = d
		goto b
	}
	h = Fn3731(m, g, 531420, 1075)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	q = b + 48
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = g
	*I(p.Add(a, v(u(f))+8)) = h
	*I(p.Add(a, v(u(f))+4)) = 5
	*I(p.Add(a, u(f))) = 256168
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, u(q))) = T
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = ab
	ac = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+32)) = ac
	if r == 0 {
		goto c
	}
	U = Fn3362(m, l0, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	s = 0
i:
	Fn3736(m, h, g, 531420, 1093)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = s
	goto b
c:
	if l2 == 0 {
		goto j
	}
	base.MemoryCopy(m, h+r, l1, l2)
j:
	W = Fn3361(m, l0, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = W
	goto i
}
func Fn3605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, k, z, A, l, e, B, C, D, f, n, E, F, G, H, J i
	var K, L, N, O, P, Q, R, o, S, g, h, q, r, T, U, s i
	var d, V, ae, af, ag, t, W, X, Y, c, ah, w, Z, aa, b, x i
	var ai, aj, ak, ab, ac, al, ad i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = 4
	z = *I(p.Add(a, u(l0)))
	A = (i(u(y)>>(uint(k)%32)) ^ z) & 252645135
	l = A<<(uint(k)%32) ^ y
	e = 18
	B = -859045888
	C = (l<<(uint(e)%32) ^ l) & B
	D = i(u(C)>>(uint(e)%32)) | C ^ l
	f = 1
	n = A ^ z
	E = (n<<(uint(e)%32) ^ n) & B
	F = i(u(E)>>(uint(e)%32)) | E ^ n
	G = 1431655765
	H = (i(u(D)>>(uint(f)%32)) ^ F) & G
	J = H ^ F
	K = 8
	L = H<<(uint(f)%32) ^ D
	N = (i(u(J)>>(uint(K)%32)) ^ L) & 16711935
	O = N ^ L
	P = N<<(uint(K)%32) ^ J
	Q = (i(u(O)>>(uint(f)%32)) ^ P) & G
	R = Q ^ P
	o = Q<<(uint(f)%32) ^ O
	S = 16
	g = l1
	h = 0
	q = R
	r = i(u(R)>>(uint(k)%32))&251658240 | o&65280 | o<<(uint(S)%32)&16711680 | i(u(o)>>(uint(S)%32))&255
	for {
		if h == 16 {
			break
		}
		T = 1
		U = T << (uint(h) % 32) & 33027
		if U != 0 {
			s = T
		} else {
			s = 2
		}
		d = i(u(r) >> (uint(s) % 32))
		V = 2
		ae = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(d)>>7)&3|i(u(d)>>8)&60)<<(uint(V)%32))), 9508208, 4)))
		af = *I(p.Add(a, base.MemoryEA(m, v(u(d&63<<(uint(V)%32))), 9507952, 4)))
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>13)&252)), 9508464, 4)))
		if U != 0 {
			t = 27
		} else {
			t = 26
		}
		W = i(j(d) | j(r<<(uint(t)%32)))
		X = 22
		Y = 48
		c = 2
		ah = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(d)>>21)&15|i(u(W)>>(uint(X)%32))&Y)<<(uint(c)%32))), 9508720, 4)))
		w = ae | af | ag | ah
		Z = 16
		aa = 268435455
		b = i(u(q&aa) >> (uint(s) % 32))
		x = 6
		ai = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>(uint(x)%32))&3|i(u(b)>>7)&60)<<(uint(c)%32))), 9507184, 4)))
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(b&63<<(uint(c)%32))), 9506928, 4)))
		ak = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>13)&15|i(u(b)>>14)&Y)<<(uint(c)%32))), 9507440, 4)))
		ab = 1
		ac = i(j(b) | j(q<<(uint(t)%32)))
		al = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>20)&ab|i(u(b)>>21)&x|i(u(ac)>>(uint(X)%32))&56)<<(uint(c)%32))), 9507696, 4)))
		ad = ai | aj | ak | al
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = base.I32_rotl(w<<(uint(Z)%32), c) | ad&65535<<(uint(c)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = (w&67043328|i(u(ad)>>(uint(Z)%32)))<<(uint(x)%32) | i(u(w)>>26)
		g = g + 8
		h = h + ab
		q = ac
		r = W & aa
		continue
		break
	}
	return
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, f, d, O, l, e, P, Q, R, S, T, U, o, V, W, X i
	var Y, c, Z, y, z, k, q, r, A, n, aa, ab, C, D, ac, ad i
	var E, F, s, ae, af, t, G, H, K, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, j, g, h, aq, ar, L, as, w, x, at, au i
	N = m.G0
	f = N - 16
	m.G0 = f
	d = Fn4184(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		j = 524294
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = 0
	*J(p.Add(a, u(d))) = 206158430208
	l = Fn9478(m, l1)
	a = m.M
	e = 524320
	P = Fn1274(m, l0, 1531819, 11)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 11 {
		j = e
		goto c
	}
	R = Fn1274(m, l0, l1, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != l {
		j = e
		goto c
	}
	T = Fn1274(m, l0, 9330592, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 6 {
		j = e
		goto c
	}
	if l2 == 0 {
		goto d
	}
	o = Fn9478(m, l2)
	a = m.M
	if o < 1 {
		goto d
	}
	V = Fn1274(m, l0, l2, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != o {
		j = e
		goto c
	}
	X = Fn1274(m, l0, 9359890, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 1 {
		j = e
		goto c
	}
d:
	c = Fn3730(m, 8192, 531341, 663)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	y = 0
	w = y
	x = y
e:
	Fn4185(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn3736(m, w, 8192, 531341, 697)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.G0 = f + 16
	return x
b:
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 531341, 695, 255101)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 9, h, L, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = g
	x = 0
	goto e
c:
	g = 0
	h = j
	goto b
a:
	return 0
f:
	z = 0
	k = l4
	q = z
	r = z
g:
	if k < 1 {
		goto h
	}
	A = 5120
	if u(k) < u(A) {
		goto i
	}
	n = A
j:
	aa = Fn4187(m, d, c, f+12, l3+q, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto k
	}
	g = c
	h = 524294
	goto b
h:
	F = *I(p.Add(a, u(d)))
	if F != 0 {
		goto l
	}
	H = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4))) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if K < 1 {
		goto n
	}
	ag = Fn1274(m, l0, c, K)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(f))+12))
	if ag != ai {
		g = c
		h = e
		goto b
	}
n:
	aj = Fn1274(m, l0, 1535129, 9)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 9 {
		g = c
		h = e
		goto b
	}
	al = Fn1274(m, l0, l1, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != l {
		g = c
		h = e
		goto b
	}
	an = Fn1274(m, l0, 9330592, 6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 6 {
		g = c
		h = e
		goto b
	}
	ap = *I(p.Add(a, v(u(f))+12))
	w = c
	x = ap + r
	goto e
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if C != 0 {
		goto o
	}
	E = 0
p:
	k = k - n
	q = n + q
	r = E + r
	goto g
i:
	n = k
	goto j
o:
	D = Fn1274(m, l0, c, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(f))+12))
	if D != ad {
		g = c
		h = e
		goto b
	}
	E = D
	goto p
l:
	s = Fn4188(m, d, c, d+8, F)
	a = m.M
	ae = i(*B(p.Add(a, v(u(d))+92)))
	if ae&1 != 0 {
		t = s
		goto q
	}
	af = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(af)
	t = s + 1
q:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))) = b(G)
	*I(p.Add(a, u(d))) = G
	H = t
	goto m
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var C, c, x, b, D, E, d, j, f, n, y, F, o, q, G, H i
	var J, K, L, N, O, P, Q, R, g, S, T, U, r, V, z, W i
	var X, Y, s, Z, t, w, k, l, aa, ab, ac, ad, ae, af, A, ag i
	var ah, ai, aj, ak, e, al, h, am, B i
	C = m.G0
	c = C - 1024
	m.G0 = c
	if l2 != 0 {
		goto i
	}
	x = 865851
j:
	b = Fn2898(m, l1, 135, x, 256934, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		B = 0
		goto k
	}
	if l5|l7 != 0 {
		d = l5
		j = l6
		f = l7
		goto d
	}
	if l8 != 0 {
		goto l
	}
	d = 0
	j = l6
	f = 1223
d:
	if l3 != -1 {
		goto e
	}
	n = 0
	if b == n {
		o = n
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if y == 0 {
		o = n
		goto f
	}
	F = Fn4797(m, y)
	a = m.M
	o = F
f:
	if o == 0 {
		goto e
	}
	if l4 == 0 {
		goto g
	}
	q = 0
	G = Fn2799(m, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn2895(m, b, G, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = q
		goto c
	}
	if d == 0 {
		goto m
	}
	L = Fn2896(m, b, d, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		h = q
		goto c
	}
m:
	if f == 0 {
		goto g
	}
	O = Fn2897(m, b, f, l8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		h = q
		goto c
	}
g:
	Q = Fn2849(m, b, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = base.B2i32(Q != 0)
c:
	Fn2885(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = h
k:
	m.G0 = c + 1024
	return B
i:
	x = 831768
	goto j
a:
	return 0
l:
	E = Fn9478(m, l8)
	a = m.M
	d = l8
	j = E
	f = 0
	goto d
e:
	g = Fn2906(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 531941, 132, 26891)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 9, 115, r, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = r
b:
	Fn1088(m, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = e
	goto c
n:
	if l3 != -1 {
		goto o
	}
	if l4 == 0 {
		goto p
	}
o:
	if d != 0 {
		t = d
		w = j
		goto h
	}
	z = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, c, 1024, 1, l8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if -1 < z {
		t = c
		w = z
		goto h
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 531941, 139, 26891)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 9, 111, s, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = s
	goto b
p:
	if l2 == 0 {
		goto q
	}
	ah = Fn5573(m, l0, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = ah
	goto b
h:
	k = 0
	l = Fn4252(m, l3, l4, t, w, k, k, k, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t != c {
		goto r
	}
	Fn3737(m, c, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	if l == 0 {
		e = k
		goto b
	}
	if l2 == 0 {
		goto s
	}
	ac = Fn5570(m, l0, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = ac
t:
	Fn4216(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = A
	goto b
s:
	ae = Fn4219(m, l0, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = ae
	goto t
q:
	aj = Fn4220(m, l0, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	goto b
}
func Fn4596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, A, Z, b, aa, ab, ac, ad, ae, k, af, B, C, D, E, ag i
	var h, F, ah, G, ai, l, aj, ak, al, am, an, ao, ap, aq, ar, d i
	var H, as, K, at, n, L, N, O, o, q, au, av, P, aw, ax, r i
	var ay, f, c, az, aA, aB, s, aC, t, aD, aE, Q, aF, aG, aH, w i
	var aI, aJ, aK, aL, R, aM, aN, e, g, S, aO, T, aP, x, U, V i
	var W, y, z, aQ, aR, X, aS, aT, aU i
	var aV, aW j
	if l1 != 0 {
		b = l1
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = Fn1416(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A != 0 {
		b = A
		goto e
	}
	return 0
e:
	Fn1421(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn1423(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 522241, 132, 353944)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 524291, k, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = k
	g = 0
b:
	if b == 0 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if S == 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+36)) = S + -1
m:
	if b == l1 {
		goto n
	}
	Fn1420(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
n:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == aT {
		goto o
	}
	Fn1363(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
o:
	return g
a:
	return 0
k:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if B != 0 {
		f = B
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if C == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if D == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if E == 0 {
		goto d
	}
	Fn1421(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = 0
	F = Fn1423(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = Fn1423(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = Fn1423(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l == 0 {
		d = h
		goto c
	}
	ak = Fn1439(m, G, D, 9391864)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = h
		goto c
	}
	am = Fn1439(m, l, E, 9391864)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = h
		goto c
	}
	ao = Fn1471(m, F, G, l, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		d = h
		goto c
	}
	aq = Fn1452(m, 0, C, F, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
c:
	if b == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if H == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+36)) = H + -1
q:
	if d != 0 {
		f = d
		goto g
	}
d:
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 522241, 139, 353944)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 140, r, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = r
	g = 0
	goto b
g:
	c = Fn1365(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 522241, 150, 353944)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 4, 524291, s, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = f
	g = s
	goto b
h:
	goto q
p:
	as = *I(p.Add(a, v(u(b))+24))
	K = as + -1
	*I(p.Add(a, v(u(b))+24)) = K
	at = *I(p.Add(a, v(u(b))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(at+K<<2)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+32))
	if u(L) <= u(n) {
		goto i
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = n - L
	*I(p.Add(a, v(u(b))+12)) = N + O
	o = O
	q = (N + -1) & 15
s:
	if o == 0 {
		goto i
	}
	if q != 0 {
		goto t
	}
	au = *I(p.Add(a, v(u(b))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = av
	P = 15
u:
	o = o + 1
	q = P
	goto s
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = n
	goto h
t:
	P = q + -1
	goto u
r:
	t = *I(p.Add(a, v(u(l0))+20))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aW
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = 4 | aD&1 | aE&-4 | 2
	Q = 0
	aF = *I(p.Add(a, v(u(l0))+12))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	w = Fn4583(m, Q, f, c, b, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn1363(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if w != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 522241, 161, 353944)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 4, 524291, R, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = f
	g = Q
	goto b
v:
	aN = Fn4033(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4))) = aN
	e = f
	g = w
	goto b
f:
	goto m
l:
	aO = *I(p.Add(a, v(u(b))+24))
	T = aO + -1
	*I(p.Add(a, v(u(b))+24)) = T
	aP = *I(p.Add(a, v(u(b))+20))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aP+T<<2)), 0, 4)))
	U = *I(p.Add(a, v(u(b))+32))
	if u(U) <= u(x) {
		goto j
	}
	V = *I(p.Add(a, v(u(b))+12))
	W = x - U
	*I(p.Add(a, v(u(b))+12)) = V + W
	y = W
	z = (V + -1) & 15
w:
	if y == 0 {
		goto j
	}
	if z != 0 {
		goto x
	}
	aQ = *I(p.Add(a, v(u(b))+4))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = aR
	X = 15
y:
	y = y + 1
	z = X
	goto w
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = x
	goto f
x:
	X = z + -1
	goto y
}
func Fn4758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, k, C, ag, l, e, D, d, f, t, c, E, F, n, G, H i
	var o, I, K, q, L, w, N, O, x, P, Q, R, S, T, U, V i
	var g, W, X, Y, Z, aa, ab, ac, h, r, ad, ah, ae, ai, y, aj i
	var ak, al, af, am i
	var z, A j
	s = l1
	k = l2
	C = base.B2i32(l4 == 0)
d:
	if k == 0 {
		goto a
	}
	if C&1 != 0 {
		goto b
	}
	ag = m.G0
	l = ag - 208
	m.G0 = l
	e = 0
e:
	if 23 < u(e) {
		goto f
	}
	Fn4757(m, l, l0, e)
	a = m.M
	Fn4757(m, l0, l, e+1)
	a = m.M
	e = e + 2
	goto e
c:
	s = c
	k = f
	C = 0
	goto d
a:
	return
b:
	D = 0
	d = D
	f = k
	t = D
g:
	c = s + d
	if u(i(u(l3)>>3)) <= u(t) {
		goto c
	}
	if k == d {
		goto c
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
	E = base.I32_wrap_i64(j(v(z) >> 32))
	F = base.I32_wrap_i64(j(v(z)>>40))&65280 | E&-16777216
	n = 4
	G = -252645136
	H = (i(u(F)>>(uint(n)%32)) | F) & G
	o = 2
	I = -858993460
	K = (i(u(H)>>(uint(o)%32)) | H) & I
	q = 1
	L = -1431655766
	w = base.I32_wrap_i64(z)
	N = 16
	O = i(u(w) >> (uint(N) % 32))
	x = 8
	P = 16711935
	Q = (O<<(uint(x)%32) | O) & P
	R = 252645135
	S = (Q<<(uint(n)%32) | Q) & R
	T = 858993459
	U = (S<<(uint(o)%32) | S) & T
	V = 1431655765
	g = (i(u(K)>>(uint(q)%32))|K)&L | (U<<(uint(q)%32)|U)&V
	W = E << (uint(N) % 32)
	X = (i(u(W)>>(uint(x)%32)) | W) & -16711936
	Y = (i(u(X)>>(uint(n)%32)) | X) & G
	Z = (i(u(Y)>>(uint(o)%32)) | Y) & I
	aa = (w<<(uint(x)%32) | w&255) & P
	ab = (aa<<(uint(n)%32) | aa) & R
	ac = (ab<<(uint(o)%32) | ab) & T
	h = (i(u(Z)>>(uint(q)%32))|Z)&L | (ac<<(uint(q)%32)|ac)&V
	if 7 < u(f) {
		goto h
	}
	r = 0
	A = base.I64_extend_i32_u(g)<<32 | base.I64_extend_i32_u(h)
i:
	if f == r {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(s+d+r)), 0, 1))) = b(A)
	r = r + 1
	A = j(v(A) >> 8)
	goto i
f:
	m.G0 = l + 208
	goto b
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(h)
	ad = 24
	ah = i(u(g) >> (uint(ad) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))) = b(ah)
	ae = 16
	ai = i(u(g) >> (uint(ae) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))) = b(ai)
	y = 8
	aj = i(u(g) >> (uint(y) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))) = b(aj)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(g)
	ak = i(u(h) >> (uint(ad) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(ak)
	al = i(u(h) >> (uint(ae) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(al)
	af = 1
	am = i(u(h) >> (uint(y) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 1))) = b(am)
	d = d + y
	f = f + -8
	t = t + af
	goto g
}
func Fn5303(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, c, l, ak, d, j, n, F, o, al, e, G, L, am, an, ao i
	var t, N, O, ap, aq, ar, as, P, w, at, f, H, Q, au, av, aw i
	var x, R, T, ax, ay, az, aA, U, q, aB, aC, V, W, X, aD, g i
	var J, Y, aE, aF, aG, y, Z, aa, aH, aI, aJ, aK, ab, z, aL, aM i
	var ac, A, C, D, h, K, ad, aN, aO, aP, E, ae, af, aQ, aR, aS i
	var aT, ag, k, aU, aV, aW, aX, aY, aZ, r, s, a0, a1, ah, a2, a3 i
	var a4, a5, ai i
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	l = Fn3747(m, l0, 526028, 324)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = l
	j = l
	n = 0
	F = 1
m:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch o + -10 {
	case 0, 3:
		goto j
	case 1, 2:
		goto n
	default:
	}
	if o == 0 {
		goto j
	}
n:
	if F != 1 {
		goto o
	}
	if o == 44 {
		goto p
	}
	if o == 58 {
		goto q
	}
	A = j
	C = n
	D = 1
d:
	d = d + 1
	j = A
	n = C
	F = D
	goto m
k:
	m.G0 = c + 16
	return ai
b:
	Fn3734(m, l, 526028, 399)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+12))
	Fn4796(m, a4, 459)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		ai = 0
		goto k
	}
a:
	return 0
c:
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 526028, s, 63118)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = 0
	Fn2574(m, 34, r, ah, ah)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
j:
	h = j
r:
	K = 0
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ad == K {
		k = K
		goto e
	}
	aN = Fn3553(m, ad, 8)
	a = m.M
	if aN == 0 {
		goto s
	}
	h = h + 1
	goto r
t:
	aD = 0
	*B(p.Add(a, u(d))) = b(aD)
	g = j
u:
	J = 0
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Y == J {
		z = J
		goto f
	}
	aE = Fn3553(m, Y, 8)
	a = m.M
	if aE == 0 {
		goto v
	}
	g = g + 1
	goto u
l:
	A = W
	C = X
	D = 2
	goto d
o:
	if o == 44 {
		goto t
	}
	W = j
	X = n
	goto l
p:
	at = 0
	*B(p.Add(a, u(d))) = b(at)
	f = j
w:
	H = 0
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if Q == H {
		q = H
		goto g
	}
	au = Fn3553(m, Q, 8)
	a = m.M
	if au == 0 {
		goto x
	}
	f = f + 1
	goto w
q:
	al = 0
	*B(p.Add(a, u(d))) = b(al)
	e = j
y:
	G = 0
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if L == G {
		w = G
		goto h
	}
	am = Fn3553(m, L, 8)
	a = m.M
	if am == 0 {
		goto z
	}
	e = e + 1
	goto y
A:
	W = d + 1
	X = w
	goto l
B:
	if w != 0 {
		goto A
	}
	r = 108
	s = 340
	goto c
h:
	goto B
z:
	an = i(*B(p.Add(a, u(e))))
	if an == 0 {
		w = G
		goto h
	}
	ao = Fn9478(m, e)
	a = m.M
	t = ao
C:
	if t == 1 {
		goto D
	}
	N = -1
	O = t + N
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+t+N)), 0, 1))))
	aq = Fn3553(m, ap, 8)
	a = m.M
	if aq != 0 {
		t = O
		goto C
	}
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+O+1)), 0, 1))) = b(ar)
D:
	as = i(*B(p.Add(a, u(e))))
	if as != 0 {
		goto E
	}
	P = 0
F:
	w = P
	goto h
E:
	P = e
	goto F
G:
	aB = Fn5291(m, q, 0, c+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	V = 1
	A = d + V
	C = q
	D = V
	goto d
H:
	if q != 0 {
		goto G
	}
	r = 108
	s = 349
	goto c
g:
	goto H
x:
	av = i(*B(p.Add(a, u(f))))
	if av == 0 {
		q = H
		goto g
	}
	aw = Fn9478(m, f)
	a = m.M
	x = aw
I:
	if x == 1 {
		goto J
	}
	R = -1
	T = x + R
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+x+R)), 0, 1))))
	ay = Fn3553(m, ax, 8)
	a = m.M
	if ay != 0 {
		x = T
		goto I
	}
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+T+1)), 0, 1))) = b(az)
J:
	aA = i(*B(p.Add(a, u(f))))
	if aA != 0 {
		goto K
	}
	U = 0
L:
	q = U
	goto g
K:
	U = f
	goto L
M:
	aL = Fn5291(m, n, z, c+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	ac = 1
	A = d + ac
	C = 0
	D = ac
	goto d
N:
	if z != 0 {
		goto M
	}
	r = 109
	s = 364
	goto c
f:
	goto N
v:
	aF = i(*B(p.Add(a, u(g))))
	if aF == 0 {
		z = J
		goto f
	}
	aG = Fn9478(m, g)
	a = m.M
	y = aG
O:
	if y == 1 {
		goto P
	}
	Z = -1
	aa = y + Z
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+y+Z)), 0, 1))))
	aI = Fn3553(m, aH, 8)
	a = m.M
	if aI != 0 {
		y = aa
		goto O
	}
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aa+1)), 0, 1))) = b(aJ)
P:
	aK = i(*B(p.Add(a, u(g))))
	if aK != 0 {
		goto Q
	}
	ab = 0
R:
	z = ab
	goto f
Q:
	ab = g
	goto R
S:
	if F != 2 {
		goto T
	}
	if k != 0 {
		goto U
	}
	r = 109
	s = 379
	goto c
e:
	goto S
s:
	aO = i(*B(p.Add(a, u(h))))
	if aO == 0 {
		k = K
		goto e
	}
	aP = Fn9478(m, h)
	a = m.M
	E = aP
V:
	if E == 1 {
		goto W
	}
	ae = -1
	af = E + ae
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+E+ae)), 0, 1))))
	aR = Fn3553(m, aQ, 8)
	a = m.M
	if aR != 0 {
		E = af
		goto V
	}
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+af+1)), 0, 1))) = b(aS)
W:
	aT = i(*B(p.Add(a, u(h))))
	if aT != 0 {
		goto X
	}
	ag = 0
Y:
	k = ag
	goto e
X:
	ag = h
	goto Y
i:
	Fn3734(m, l, 526028, 395)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+12))
	ai = aZ
	goto k
T:
	if k != 0 {
		goto Z
	}
	r = 108
	s = 388
	goto c
U:
	aU = Fn5291(m, n, k, c+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto i
	}
	goto b
Z:
	aW = Fn5291(m, k, 0, c+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
	goto i
}
func Fn5834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, C, c, e, D, f, E, F, G, H, g, K, o, q, L, r i
	var N, O, P, Q, h, R, S, T, s, U, t, V, W, X, Y, w i
	var Z, aa, ab, x, y, ac, ad, k, ae, z, A, af, ag, l, ah, d i
	var ai, aj j
	n = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	e = 1
	if l1 == n {
		d = e
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if D == 0 {
		d = e
		goto b
	}
	f = Fn3819(m, l1, 356095)
	a = m.M
	if f == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if E != 5 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if F == 16 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 521775, 238, 132296)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 103, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = g
b:
	m.G0 = c + 16
	return d
c:
	r = Fn3819(m, l1, 484680)
	a = m.M
	if r == 0 {
		goto d
	}
	N = Fn3829(m, r, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 521775, 249, 132296)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 103, h, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = h
	goto b
g:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	if o&1 != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(f))+8))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, v(u(l0))+124)) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = aj
	L = o | 2
	*B(p.Add(a, v(u(l0))+408)) = b(L)
	goto c
a:
	return 0
d:
	t = Fn3819(m, l1, 293991)
	a = m.M
	if t == 0 {
		goto e
	}
	V = Fn3847(m, t, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	z = 103
	A = 259
j:
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 521775, A, 132296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, z, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = l
	goto b
h:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	T = *I(p.Add(a, v(u(c))+12))
	if T != 0 {
		goto k
	}
	s = 0
l:
	U = S&223 | s
	*B(p.Add(a, v(u(l0))+408)) = b(U)
	goto d
k:
	s = 32
	goto l
e:
	w = Fn3819(m, l1, 294005)
	a = m.M
	if w == 0 {
		d = e
		goto b
	}
	Z = Fn3847(m, w, c+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto m
	}
	x = 103
	y = 273
n:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 521775, y, 132296)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, x, k, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = k
	goto b
i:
	X = *I(p.Add(a, v(u(c))+8))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if X == Y {
		goto e
	}
	z = 105
	A = 264
	goto j
m:
	ab = *I(p.Add(a, v(u(c))+4))
	if ab == 12 {
		d = e
		goto b
	}
	x = 109
	y = 278
	goto n
}
func Fn5903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, E, F, G, H, K, e, f, l, L, s, N, t, g i
	var n, O, o, P, w, Q, x, q, R, y, r, S, z, T, U, k i
	var V, W, X, Y, h, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai i
	var aj, ak, al, d i
	var A, am, an, B, ao, ap j
	C = m.G0
	b = C - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 16
	if l0 != 0 {
		goto d
	}
	d = 0
c:
	m.G0 = b + 96
	return d
d:
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = A
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn2714(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn3067(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+36))
	Fn3085(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(l0))+40)) = e
	*J(p.Add(a, v(u(l0))+32)) = 0
	if l1 == e {
		d = e
		goto c
	}
	if l3 == 0 {
		d = e
		goto c
	}
	if l4 == 0 {
		d = e
		goto c
	}
	f = b + 32
	l = Fn2799(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	if l == s {
		t = s
		goto e
	}
	N = Fn9478(m, l)
	a = m.M
	t = N
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = t
	*I(p.Add(a, v(u(f))+8)) = l
	*I(p.Add(a, v(u(f))+4)) = 4
	*I(p.Add(a, u(f))) = 232944
	g = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = l2
	*I(p.Add(a, v(u(g))+8)) = l1
	*I(p.Add(a, v(u(g))+4)) = 5
	*I(p.Add(a, u(g))) = 30181
	n = b + 28
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = O
	o = b + 20
	am = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = am
	an = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = an
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = B
	*I(p.Add(a, u(n))) = 0
	*J(p.Add(a, u(o))) = B
	P = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = P
	ao = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = ao
	ap = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = ap
	w = Fn2713(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = w
	x = 0
	if w == x {
		c = x
		goto b
	}
	q = Fn3080(m, l5, 1005104, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = q
	y = 0
	if q == y {
		c = y
		goto b
	}
	r = Fn3066(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = r
	z = 0
	if r == z {
		c = z
		goto b
	}
	T = Fn3076(m, r, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		c = 0
		goto b
	}
	k = 0
	V = *I(p.Add(a, v(u(l0))+32))
	W = Fn2735(m, V, l4, k, l1+l2, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = k
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+40))
	h = Fn3068(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if h == 0 {
		c = k
		goto b
	}
	aa = Fn3073(m, h, 9633424, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto f
	}
	ac = Fn3074(m, h, l0, b+92, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
f:
	c = h
b:
	ae = *I(p.Add(a, v(u(l0))+32))
	Fn2714(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
	ag = *I(p.Add(a, v(u(l0))+40))
	Fn3067(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
	Fn3067(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+36))
	Fn3085(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*I(p.Add(a, v(u(l0))+36)) = 0
		d = 0
		goto c
	}
a:
	return 0
g:
	Fn3067(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = 8589934591
	d = 1
	goto c
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, Q, R, k, S, l, E, T, U, n, V, g, o, q, F i
	var W, X, r, Y, s, G, Z, aa, t, ab, w, c, ac, ad, x, ae i
	var y, f, af, H, J, K, h, d, z, A, L, ag, C, ah, ai, aj i
	var N, O, ak, al, am, D, j, an, ao, ap, aq, ar, as, at, au, b i
	_ = ag
	P = m.G0
	e = P - 16
	m.G0 = e
	if l0 == 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 521937, 125, 55869)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 786690, k, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = k
b:
	m.G0 = e + 16
	return b
h:
	if l2&1 != 0 {
		goto i
	}
	l = 0
	if l2&2 == l {
		goto j
	}
	g = l
	o = 30503
d:
	q = 0
	if l2&3 == q {
		s = q
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if F != 0 {
		s = F
		goto e
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 521937, 146, 55869)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 220, r, r)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		b = r
		goto b
	}
a:
	return 0
j:
	g = l
	o = l2 << 29 >> 31 & 119902
	goto d
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if E != 0 {
		g = E
		o = 30488
		goto d
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 521937, 139, 55869)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 221, n, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = n
	goto b
e:
	if l2&4 == 0 {
		w = q
		goto f
	}
	G = l1 + 8
	if G != 0 {
		w = G
		goto f
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 521937, 153, 55869)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 226, t, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = t
	goto b
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 521937, 160, 55869)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 158, x, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = x
	goto b
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = y + -1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if af&4 == 0 {
		goto l
	}
	H = *I(p.Add(a, v(u(c))+8))
	J = 0
	if J < H {
		goto m
	}
	K = J
n:
	h = 0
	d = h
	z = h
	A = h
	L = h
o:
	if K == d {
		goto p
	}
	ag = base.B2i32(f == d)
	if f == d {
		goto q
	}
	C = L
r:
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+z)), 0, 4)))
	aj = Fn1357(m, ai)
	a = m.M
	if f == d {
		goto s
	}
	N = 0
t:
	d = d + 1
	z = z + 4
	A = (C^-1)&32 + A + N
	L = C
	goto o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = D
	*I(p.Add(a, u(e))) = o
	j = 0
	an = Fn1302(m, l0, 9330836, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 1 {
		b = j
		goto b
	}
	if g == 0 {
		goto u
	}
	ap = Fn2864(m, l0, 1026744, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		b = j
		goto b
	}
u:
	if s == 0 {
		goto v
	}
	ar = Fn2864(m, l0, 1546899, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = j
		goto b
	}
v:
	if w == 0 {
		goto w
	}
	at = Fn2866(m, l0, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = j
		goto b
	}
w:
	b = 1
	goto b
l:
	if y != 0 {
		goto x
	}
	D = 0
	goto c
m:
	K = H
	goto n
p:
	if y != 0 {
		goto y
	}
	O = 0
z:
	D = O
	goto c
q:
	C = -1
	goto r
s:
	N = aj
	goto t
y:
	O = A
	goto z
x:
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+f<<2)), 0, 4)))
	am = Fn1357(m, al)
	a = m.M
	D = am + f<<5
	goto c
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, H, J, K, L, d, f, N, O, P, o, Q, R, q i
	var r, g, s, t, S, T, e, h, U, V, W, k, X, w, Y, Z i
	var x, y, z, A, l, aa, ab, ac, n, ad, C, ae, D, af, ag, ah i
	var ai, aj, ak, al, am, c, an, ao, E, ap, aq i
	var ar, as j
	_, _ = G, ab
	F = m.G0
	b = F - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	G = Fn8096(m, b+15, l0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if J != 1 {
		goto f
	}
	if l1 != 2147483647 {
		goto g
	}
h:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24+L)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if f != N {
		goto i
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	o = m.T0[P].(func(*base.Module, i) i)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if o != -1 {
		q = o
		goto d
	}
j:
	c = 2
b:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+-12)), 0, 4)))
	E = l0 + ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	Fn8069(m, E, ap|c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return l0
a:
	return 0
c:
	aa = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
g:
	g = 0
	s = *I(p.Add(a, v(u(l0))+4))
	if l1 <= s {
		c = g
		goto b
	}
	t = s
l:
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+-12)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24+T)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if h != U {
		goto m
	}
	V = *I(p.Add(a, u(e)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	k = m.T0[W].(func(*base.Module, i) i)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if k == -1 {
		goto j
	}
	w = *I(p.Add(a, v(u(l0))+4))
	if w != 2147483647 {
		x = k
		y = w
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	A = k
	l = Y
n:
	if A == l2 {
		c = g
		goto b
	}
	if l1 <= l {
		c = g
		goto b
	}
	t = l
	goto l
o:
	c = 0
	goto b
d:
	r = *I(p.Add(a, v(u(l0))+4))
	if r == 2147483647 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+4)) = r + 1
p:
	if q != l2 {
		goto h
	}
	goto o
i:
	*I(p.Add(a, v(u(d))+12)) = f + 1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	q = R
	goto d
e:
	z = y + 1
	*I(p.Add(a, v(u(l0))+4)) = z
	A = x
	l = z
	goto n
m:
	*I(p.Add(a, v(u(e))+12)) = h + 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	x = Z
	y = t
	goto e
k:
	m.G0 = b
	ab = Fn9042(m, i(ar))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = ad + -12
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = l0 + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	*I(p.Add(a, v(u(D))+16)) = af | n
	ag = *I(p.Add(a, u(C)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+ag)), 20, 1))))
	if ah&n == 0 {
		goto q
	}
	Fn9045(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn9043(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = n
	goto b
r:
	aj = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		{
			m.ExcTag = u(aj)
			m.ExcVals[0] = v(as)
			m.ExcPending = 1
		}
		goto a
	}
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
}
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, d, n, D, E, F, G, H, J, o, K, f, q, r, L, N i
	var O, P, Q, R, j, S, s, b, g, t, T, U, V, W, X, Y i
	var w, Z, aa, ab, ac, c, x, ad, ae, af, ag, ah, y, e, z, ai i
	var aj, ak, al, am, an, A, ao, k, B, ap, aq, ar, as, at, au, C i
	var h, av i
	_ = ag
	l = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		f = l
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if n != D {
		goto h
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
i:
	if o == -1 {
		goto j
	}
	K = *I(p.Add(a, u(l1)))
	f = base.B2i32(K == 0)
c:
	if l2 != 0 {
		goto k
	}
	q = 0
	if f == q {
		b = q
		goto d
	}
	h = 6
b:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = av | h
e:
	return
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = J
	goto i
a:
	return
j:
	*I(p.Add(a, u(l1))) = 0
	f = l
	goto c
l:
	h = 6
	goto b
d:
	g = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if t != T {
		goto m
	}
	U = *I(p.Add(a, u(g)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 36, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = W
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, l4, w, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 37 {
		goto o
	}
	h = 4
	goto b
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if r != L {
		goto p
	}
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 36, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
q:
	S = base.B2i32(j == -1)
	if f == S {
		goto l
	}
	if j == -1 {
		goto r
	}
	s = l2
s:
	b = s
	goto d
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	j = R
	goto q
r:
	s = 0
	goto s
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = Y
	goto n
o:
	c = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if x == ad {
		goto t
	}
	*I(p.Add(a, v(u(c))+12)) = x + 4
	e = c
u:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if z != ai {
		goto v
	}
	aj = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = al
w:
	if A == -1 {
		goto x
	}
	ao = *I(p.Add(a, u(l1)))
	k = base.B2i32(ao == 0)
y:
	if b != 0 {
		goto z
	}
	if k != 0 {
		goto f
	}
	goto e
g:
	k = 1
	goto y
t:
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l1)))
	if y == 0 {
		goto g
	}
	e = y
	goto u
v:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = an
	goto w
x:
	*I(p.Add(a, u(l1))) = 0
	goto g
f:
	h = 2
	goto b
z:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if B != ap {
		goto A
	}
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 36, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = as
B:
	if k^base.B2i32(C == -1) != 0 {
		goto e
	}
	goto f
A:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = au
	goto B
}
func Fn9392(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, k, l, n, o, g, h, q, r, s, e, f, t, w, x, y i
	var z, j, d i
	a = l1
	if l0 == 0 {
		return 0
	}
	if l0 == 0 {
		j = 1
		goto b
	}
	if 127 < u(a) {
		goto c
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	d = 1
a:
	return d
b:
	d = j
	goto a
c:
	k = *I(p.Add(c, base.MemoryEA(m, 0, 17643464, 4)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	l = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 25
f:
	j = -1
	goto b
d:
	if 2047 < u(a) {
		goto g
	}
	n = a&63 | 128
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(n)
	o = i(u(a)>>6) | 192
	*B(p.Add(c, u(l0))) = b(o)
	d = 2
	goto a
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	d = 1
	goto a
g:
	if u(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	g = 63
	h = 128
	q = a&g | h
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(q)
	r = i(u(a)>>12) | 224
	*B(p.Add(c, u(l0))) = b(r)
	s = i(u(a)>>6)&g | h
	*B(p.Add(c, v(u(l0))+1)) = b(s)
	d = 3
	goto a
i:
	if !(1048575 < u(a+-65536)) {
		e = 63
		f = 128
		t = a&e | f
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(t)
		w = i(u(a)>>18) | 240
		*B(p.Add(c, u(l0))) = b(w)
		x = i(u(a)>>6)&e | f
		*B(p.Add(c, v(u(l0))+2)) = b(x)
		y = i(u(a)>>12)&e | f
		*B(p.Add(c, v(u(l0))+1)) = b(y)
		d = 4
		goto a
	}
	z = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(z+28)), 0, 4))) = 25
	goto f
}
func Fn9501(m *base.Module, l0 int32) {
	var O u
	a := m.M
	var P, G, H, d, Q, e, f, g, h, j, l, n, o, q, r, s i
	var t, w, x, y, z, A, C, D, R, F, J, T, c, K, V, W i
	var X, Y, L, Z, aa, ab, E, N i
	_, _, _ = W, Y, aa
	P = 0
	G = i(*S(p.Add(a, base.MemoryEA(m, 0, 17643457, 1))))
	if G == P {
		goto a
	}
	H = 0
	d = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(H), base.Ui32(i(-2147483647))))
	if -1 < G {
		goto c
	}
	Q = 0
	*B(p.Add(a, k[0])) = b(Q)
c:
	if d == H {
		goto a
	}
	if d < 0 {
		goto d
	}
	e = d
e:
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(e), base.Ui32(e+-2147483647)))
	if f == e {
		goto a
	}
	if f < 0 {
		goto f
	}
	g = f
g:
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(g), base.Ui32(g+-2147483647)))
	if h == g {
		goto a
	}
	if h < 0 {
		goto h
	}
	j = h
i:
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(j), base.Ui32(j+-2147483647)))
	if l == j {
		goto a
	}
	if l < 0 {
		goto j
	}
	n = l
k:
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(n), base.Ui32(n+-2147483647)))
	if o == n {
		goto a
	}
	if o < 0 {
		goto l
	}
	q = o
m:
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(q), base.Ui32(q+-2147483647)))
	if r == q {
		goto a
	}
	if r < 0 {
		goto n
	}
	s = r
o:
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(s), base.Ui32(s+-2147483647)))
	if t == s {
		goto a
	}
	if t < 0 {
		goto p
	}
	w = t
q:
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(w), base.Ui32(w+-2147483647)))
	if x == w {
		goto a
	}
	if x < 0 {
		goto r
	}
	y = x
s:
	z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(y), base.Ui32(y+-2147483647)))
	if z == y {
		goto a
	}
	if z < 0 {
		goto t
	}
	A = z
u:
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(A), base.Ui32(A+-2147483647)))
	if C == A {
		goto a
	}
	if C < 0 {
		goto v
	}
	D = C
w:
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(D), base.Ui32(D+-2147483647)))
	if R == D {
		goto a
	}
x:
	O++
	if O&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = F + 1
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(F), base.Ui32(J)))
	if F != T {
		goto x
	}
	c = J
y:
	if c <= -1 {
		goto z
	}
	E = c
A:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(E), base.Ui32(E|-2147483648)))
	if N != E {
		c = N
		goto y
	}
a:
	return
d:
	e = d + 2147483647
	goto e
f:
	g = f + 2147483647
	goto g
h:
	j = h + 2147483647
	goto i
j:
	n = l + 2147483647
	goto k
l:
	q = o + 2147483647
	goto m
n:
	s = r + 2147483647
	goto o
p:
	w = t + 2147483647
	goto q
r:
	y = x + 2147483647
	goto s
t:
	A = z + 2147483647
	goto u
v:
	D = C + 2147483647
	goto w
z:
	K = -100
B:
	V = *I(p.Add(a, u(l0)))
	if V != c {
		goto b
	}
	W = base.AtomicFence(m)
	X = *I(p.Add(a, u(l0)))
	if X != c {
		goto b
	}
	Y = base.AtomicFence(m)
	L = K + 2
	if L != 0 {
		K = L
		goto B
	}
	Z = *I(p.Add(a, u(l0)))
	if Z != c {
		goto b
	}
C:
	aa = Fn9367(m, l0, 0, c, -1)
	a = m.M
	ab = *I(p.Add(a, u(l0)))
	if ab == c {
		goto C
	}
b:
	E = c + 2147483647
	goto A
}
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, C, c, D, d, E, F, x, e, G, H, I, K, L, N, O i
	var f, P, y, Q, g, R, S, T, U, h, V, W, z, X, k, Y i
	var Z, A, aa, l, ab, ac, ad, ae i
	var b, af, ag, n, as, at, au, av, o, ah, ai, aw, ax, ay, az, aA j
	var aB, aC, aD, q, aE, aF, aG, aH, r, aj, ak, aI, aJ, aK, aL, s j
	var al, am, aM, aN, aO, aP, t, an, ao, aQ, aR, aS, aT, w, ap, aq j
	var aU, aV, aW, aX j
	ar = m.G0
	C = ar - 48
	m.G0 = C
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if c == D {
		goto u
	}
	if c == 0 {
		goto v
	}
	if b < 0 {
		goto c
	}
v:
	af = *J(p.Add(a, u(l0)))
	if D == 0 {
		goto m
	}
	if -1 < af {
		goto m
	}
	if c != 0 {
		goto c
	}
l:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if d == c {
		goto w
	}
	if d == 0 {
		goto x
	}
	if n < 0 {
		goto e
	}
x:
	if c == 0 {
		goto n
	}
	if -1 < b {
		goto n
	}
	if d == 0 {
		goto f
	}
e:
	as = *J(p.Add(a, u(l0)))
	at = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = at
	E = 8
	F = l0 + E
	au = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	x = l1 + E
	av = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(F))) = av
	*J(p.Add(a, u(l1))) = as
	*J(p.Add(a, u(x))) = au
	o = *J(p.Add(a, u(l2)))
	e = i(*B(p.Add(a, v(u(l2))+8)))
	G = i(*B(p.Add(a, u(x))))
	if e == G {
		goto y
	}
	if e == 0 {
		goto z
	}
	if o < 0 {
		goto a
	}
z:
	ah = *J(p.Add(a, u(l1)))
	if G == 0 {
		goto o
	}
	if -1 < ah {
		goto o
	}
	if e == 0 {
		goto g
	}
a:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	V = i(*B(p.Add(a, v(u(l2))+8)))
	if h == V {
		goto A
	}
	if h == 0 {
		goto B
	}
	if s < 0 {
		goto b
	}
B:
	al = *J(p.Add(a, u(l2)))
	if V == 0 {
		goto p
	}
	if -1 < al {
		goto p
	}
	if h == 0 {
		goto h
	}
b:
	m.G0 = C + 48
	return
c:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if f == c {
		goto C
	}
	if f == 0 {
		goto D
	}
	if q < 0 {
		goto a
	}
D:
	if c == 0 {
		goto q
	}
	if -1 < b {
		goto q
	}
	if f == 0 {
		goto i
	}
	goto a
m:
	if af <= b {
		goto c
	}
	goto l
u:
	ag = *J(p.Add(a, u(l0)))
	if c == 0 {
		goto E
	}
	if v(ag) <= v(b) {
		goto c
	}
	goto l
E:
	if b < ag {
		goto l
	}
	goto c
f:
	aA = *J(p.Add(a, u(l0)))
	aB = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l0))) = aB
	L = 8
	N = l0 + L
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	O = l2 + L
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = aD
	*J(p.Add(a, u(l2))) = aA
	*J(p.Add(a, u(O))) = aC
	goto a
n:
	if n < b {
		goto f
	}
	goto e
w:
	if d == 0 {
		goto F
	}
	if v(n) < v(b) {
		goto f
	}
	goto e
F:
	if b <= n {
		goto e
	}
	goto f
g:
	aw = *J(p.Add(a, u(l1)))
	ax = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = ax
	H = 8
	I = l1 + H
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	K = l2 + H
	az = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(I))) = az
	*J(p.Add(a, u(l2))) = aw
	*J(p.Add(a, u(K))) = ay
	goto a
y:
	ai = *J(p.Add(a, u(l1)))
	if e == 0 {
		goto G
	}
	if v(o) < v(ai) {
		goto g
	}
	goto a
o:
	if o < ah {
		goto g
	}
	goto a
G:
	if ai <= o {
		goto a
	}
	goto g
i:
	aE = *J(p.Add(a, u(l1)))
	aF = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = aF
	P = 8
	y = l1 + P
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	Q = l2 + P
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, u(y))) = aH
	*J(p.Add(a, u(l2))) = aE
	*J(p.Add(a, u(Q))) = aG
	r = *J(p.Add(a, u(l1)))
	g = i(*B(p.Add(a, u(y))))
	R = i(*B(p.Add(a, v(u(l0))+8)))
	if g == R {
		goto H
	}
	if g == 0 {
		goto I
	}
	if r < 0 {
		goto a
	}
I:
	aj = *J(p.Add(a, u(l0)))
	if R == 0 {
		goto r
	}
	if -1 < aj {
		goto r
	}
	if g == 0 {
		goto j
	}
	goto a
C:
	if f == 0 {
		goto J
	}
	if v(q) < v(b) {
		goto i
	}
	goto a
q:
	if q < b {
		goto i
	}
	goto a
J:
	if b <= q {
		goto a
	}
	goto i
j:
	aI = *J(p.Add(a, u(l0)))
	aJ = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = aJ
	S = 8
	T = l0 + S
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	U = l1 + S
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, u(T))) = aL
	*J(p.Add(a, u(l1))) = aI
	*J(p.Add(a, u(U))) = aK
	goto a
H:
	ak = *J(p.Add(a, u(l0)))
	if g == 0 {
		goto K
	}
	if v(r) < v(ak) {
		goto j
	}
	goto a
r:
	if r < aj {
		goto j
	}
	goto a
K:
	if ak <= r {
		goto a
	}
	goto j
h:
	aM = *J(p.Add(a, u(l2)))
	aN = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = aN
	W = 8
	z = l2 + W
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	X = l3 + W
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(z))) = aP
	*J(p.Add(a, u(l3))) = aM
	*J(p.Add(a, u(X))) = aO
	t = *J(p.Add(a, u(l2)))
	k = i(*B(p.Add(a, u(z))))
	Y = i(*B(p.Add(a, v(u(l1))+8)))
	if k == Y {
		goto L
	}
	if k == 0 {
		goto M
	}
	if t < 0 {
		goto b
	}
M:
	an = *J(p.Add(a, u(l1)))
	if Y == 0 {
		goto s
	}
	if -1 < an {
		goto s
	}
	if k == 0 {
		goto k
	}
	goto b
A:
	am = *J(p.Add(a, u(l2)))
	if h == 0 {
		goto N
	}
	if v(s) < v(am) {
		goto h
	}
	goto b
p:
	if s < al {
		goto h
	}
	goto b
N:
	if am <= s {
		goto b
	}
	goto h
k:
	aQ = *J(p.Add(a, u(l1)))
	aR = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = aR
	Z = 8
	A = l1 + Z
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aa = l2 + Z
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(A))) = aT
	*J(p.Add(a, u(l2))) = aQ
	*J(p.Add(a, u(aa))) = aS
	w = *J(p.Add(a, u(l1)))
	l = i(*B(p.Add(a, u(A))))
	ab = i(*B(p.Add(a, v(u(l0))+8)))
	if l == ab {
		goto O
	}
	if l == 0 {
		goto P
	}
	if w < 0 {
		goto b
	}
P:
	ap = *J(p.Add(a, u(l0)))
	if ab == 0 {
		goto t
	}
	if -1 < ap {
		goto t
	}
	if l == 0 {
		goto d
	}
	goto b
L:
	ao = *J(p.Add(a, u(l1)))
	if k == 0 {
		goto Q
	}
	if v(t) < v(ao) {
		goto k
	}
	goto b
s:
	if t < an {
		goto k
	}
	goto b
Q:
	if ao <= t {
		goto b
	}
	goto k
d:
	aU = *J(p.Add(a, u(l0)))
	aV = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = aV
	ac = 8
	ad = l0 + ac
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	ae = l1 + ac
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(ad))) = aX
	*J(p.Add(a, u(l1))) = aU
	*J(p.Add(a, u(ae))) = aW
	goto b
O:
	aq = *J(p.Add(a, u(l0)))
	if l == 0 {
		goto R
	}
	if v(w) < v(aq) {
		goto d
	}
	goto b
t:
	if w < ap {
		goto d
	}
	goto b
R:
	if aq <= w {
		goto b
	}
	goto d
	goto d
}
func Fn12086(m *base.Module, l0 int32) int64 {
	a := m.M
	var F, r, G, H, J, K, s, L, N, O, P, Q, t, R, S, T i
	var U, V, W, X, w, x, Y, y, z, A, Z, o, aa, C, ab, ac i
	var ad, c, q, h, k, l, n, D, E, ae i
	var f, d, e, g j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	f = m.T0[H].(func(*base.Module, i) j)(m, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = m.G1
	s = K + 384
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8964, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if O != 3 {
		goto h
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
b:
	g = 0
c:
	return g
a:
	return 0
h:
	Q = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	d = m.T0[S].(func(*base.Module, i) j)(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(s)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8964, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 72, 4)))
	if W == 3 {
		X = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(X)
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if Y != 0 {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		g = 0
		goto c
	}
	e = f - d
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 107, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 107, 1))))
	if Z != 1 {
		goto j
	}
	if A&1 == 0 {
		goto k
	}
	if v(d) <= v(f) {
		goto f
	}
	if -1 < e {
		goto d
	}
l:
	c = 0
e:
	q = base.I32_wrap_i64(j(v(e) >> 63))
	h = i(*B(p.Add(a, v(u(l0))+107)))
	if -1 < e {
		k = c
		l = h
		n = q
		goto g
	}
	if c != 0 {
		k = c
		l = h
		n = q
		goto g
	}
	if h&1 != 0 {
		goto m
	}
	k = c
	l = h
	n = q
g:
	if k == 0 {
		g = e
		goto c
	}
	if n == 0 {
		g = e
		goto c
	}
	D = l & 1
	if D != 0 {
		g = e
		goto c
	}
	if D == 0 {
		E = 774777
		goto n
	}
m:
	E = 984066
n:
	Fn13471(m, l0, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
f:
	ad = i(*B(p.Add(a, v(u(l0))+107)))
	k = 1
	l = ad
	n = base.I32_wrap_i64(j(v(e) >> 63))
	goto g
i:
	ac = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	goto b
d:
	aa = i(*B(p.Add(a, v(u(l0))+107)))
	if aa != 0 {
		goto o
	}
	C = 774777
p:
	Fn13471(m, l0, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	if v(f) <= v(d+-1) {
		goto f
	}
	goto d
j:
	if A&1 == 0 {
		goto r
	}
	if v(d) <= v(f^j(-9223372036854775807-1)) {
		goto l
	}
	goto d
k:
	if d < 0 {
		goto q
	}
	c = base.B2i32(v(d) < v(f))
	goto e
r:
	if f < 0 {
		goto s
	}
	if d < 0 {
		goto f
	}
s:
	o = 0
	if -1 < f {
		c = o
		goto e
	}
	if d < 1 {
		c = o
		goto e
	}
	if -1 < e {
		goto d
	}
	c = o
	goto e
o:
	C = 984066
	goto p
}
func Fn12087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, R, c, o, S, q, T, U, k, V, r, W, s, t, X, Y i
	var l, Z, aa, ab, w, ac, ad, ae, af, x, y, ag, z, A, C, n i
	var D, E, F, e, G, ah, H, K, ai, L, aj, ak, f, al, am, g i
	var an, N, ao, ap, aq, ar, O, as, P, h i
	var Q j
	d = 0
	R = m.G0
	c = R - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = d
	o = 9
	*I(p.Add(a, v(u(c))+64)) = o
	*B(p.Add(a, v(u(c))+68)) = b(d)
	Q = 1
	*J(p.Add(a, v(u(c))+56)) = Q
	*I(p.Add(a, v(u(c))+72)) = c + 76
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = c + 20
	*I(p.Add(a, v(u(c))+8)) = o
	*B(p.Add(a, v(u(c))+12)) = b(d)
	*J(p.Add(a, u(c))) = Q
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 152, 4)))
	k = m.T0[U].(func(*base.Module, i, i) i)(m, q, c+56)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 0 {
		h = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 152, 4)))
	l = m.T0[Y].(func(*base.Module, i, i) i)(m, t, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 0 {
		h = d
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if ac != ad {
		goto f
	}
	ae = Fn52037(m, k, l, l1)
	a = m.M
	x = ae
g:
	y = Fn28811(m, l1, 28, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if y&2 != 0 {
		goto h
	}
	A = l1 + 12
	if z&1 != 0 {
		e = A
		goto d
	}
	g = A
c:
	if y != 2 {
		goto i
	}
	an = i(*B(p.Add(a, v(u(l0))+107)))
	if an != 0 {
		goto j
	}
	N = 882979
k:
	Fn13471(m, l0, N)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	ap = i(*B(p.Add(a, v(u(l0))+107)))
	if ap != 1 {
		goto e
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aq != 1 {
		goto e
	}
	Fn13471(m, l0, 984282)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		h = d
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = P
	*B(p.Add(a, v(u(l1))+12)) = b(P)
	*J(p.Add(a, u(l1))) = 1
e:
	h = l1
b:
	m.G0 = c + 112
	return h
a:
	return 0
f:
	af = Fn52036(m, k, l, l1)
	a = m.M
	x = af
	goto g
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ah = *I(p.Add(a, u(l1)))
	H = 8
	K = 9
	ai = base.I32_div_s(ah+H, K)
	L = 2
	aj = *I(p.Add(a, v(u(l1))+4))
	ak = base.I32_div_s(aj+H, K)
	f = G
l:
	if u(G+ai<<(uint(L)%32)+ak<<(uint(L)%32)) <= u(f) {
		goto m
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if al == 0 {
		f = f + 4
		goto l
	}
	g = e
	goto c
h:
	*I(p.Add(a, u(l1))) = 65
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 99
	n = 4
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+n)), 0, 4))) = 999999999
	D = n + 4
	if D != 32 {
		n = D
		goto n
	}
	E = 0
	*I(p.Add(a, v(u(l1))+4)) = E
	F = l1 + 12
	if z&1 == E {
		g = F
		goto c
	}
	e = F
	goto d
m:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(am)
	g = e
	goto c
j:
	N = 984282
	goto k
}
func Fn12302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, f, A, g, h, k, l, C, D, E, F, G, H, d, K, n i
	var L, N, O, P, Q, c, o, R, S, T, V, W, q, X, r, Y i
	var e, Z, aa, ab, ac, ad, ae, s, af, ag, ah, t i
	var w, ai, x, aj, ak, y j
	_, _ = N, Q
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(z)
	f = l0 + 172
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = A + 420
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k != 0 {
		goto d
	}
	w = 2305843009213693952
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = w
	d = l1 + 3128
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if K&15 != 0 {
		goto f
	}
	n = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if L == n {
		goto g
	}
f:
	N = Fn9547(m, d, 0)
	a = m.M
g:
	O = Fn12268(m, l1, f, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = O
	Q = Fn9550(m, d)
	a = m.M
	c = *I(p.Add(a, v(u(l0))+164))
	if c == 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = o
	switch o {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 4:
		goto l
	}
a:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, v(u(l0))+44)) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(l0))+52)) = ag
m:
	t = 0
	*I(p.Add(a, v(u(l0))+164)) = t
	*I(p.Add(a, v(u(l0))+48)) = 2
	return t
n:
	w = j(-9223372036854775807 - 1)
	goto e
d:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 256, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, l, C, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		g = h
		goto c
	}
	goto n
b:
	return 0
h:
	ah = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	goto m
l:
	ac = 30
	*B(p.Add(a, v(u(l0))+104)) = b(ac)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	ad = 246
	*B(p.Add(a, v(u(l0))+98)) = b(ad)
	ae = i(*B(p.Add(a, v(u(l0))+107)))
	ak = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = base.I64_extend_i32_u(ae^67) * ak
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto o
	}
	s = base.I32_wrap_i64(y)
p:
	*I(p.Add(a, v(u(l0))+80)) = s
	goto a
i:
	X = 31
	*B(p.Add(a, v(u(l0))+104)) = b(X)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, v(u(l0))+44)) = r
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aj
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	e = Y * 16777215
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto q
	}
	Z = 15
	*B(p.Add(a, v(u(l0))+98)) = b(Z)
	goto a
k:
	T = 0
	*B(p.Add(a, v(u(l0))+104)) = b(T)
	*I(p.Add(a, v(u(l0))+52)) = 1
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	V = 8
	*B(p.Add(a, v(u(l0))+98)) = b(V)
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(W)
	ai = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	x = ai * 21
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto r
	}
	q = base.I32_wrap_i64(x)
s:
	*I(p.Add(a, v(u(l0))+80)) = q
	goto a
j:
	R = 31
	*B(p.Add(a, v(u(l0))+104)) = b(R)
	S = 5
	*B(p.Add(a, v(u(l0))+98)) = b(S)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*I(p.Add(a, v(u(l0))+52)) = 1
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	goto a
r:
	q = -1
	goto s
q:
	if !(16777215 < u(e)) {
		aa = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aa)
		goto a
	}
	ab = 251
	*B(p.Add(a, v(u(l0))+98)) = b(ab)
	goto a
o:
	s = -1
	goto p
}
func Fn14579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, b, x, g, y, z, A, C, D, E, F, G, H, K, L, l i
	var N, O, P, Q, R, S, T, U, h, n, V, d, W, X, o, Y i
	var Z, e, aa, ab, ac, q, r, c, ad, ae, af, ag, ah, s, t, ai i
	var aj, ak, al, am, f i
	var k j
	w = m.G0
	b = w - 64
	m.G0 = b
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = k
	*J(p.Add(a, v(u(b))+24)) = k
	*I(p.Add(a, v(u(b))+8)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = Fn16413(m, l1, l0, l2, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if z != 0 {
		goto f
	}
	A = Fn52143(m, 17820760)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn52065(m, l3, A, 752877, 65536, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	if F != 0 {
		goto g
	}
	G = Fn52143(m, 17820760)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn52065(m, l4, G, 752877, 65536, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
g:
	l = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, u(l3)))
	Q = *I(p.Add(a, v(u(l3))+28))
	if v(base.I64_extend_i32_s(O+P-Q)+-4294967240) < 18446744069414584320 {
		f = l
		goto c
	}
	*J(p.Add(a, v(u(b))+40)) = base.I64_extend_i32_u(g)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = *I(p.Add(a, u(l4)))
	U = *I(p.Add(a, v(u(l4))+28))
	*J(p.Add(a, v(u(b))+16)) = base.I64_extend_i32_s(S + T - U)
	if g == 0 {
		goto h
	}
	h = 0
	n = g
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(V+h)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if W < 1 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = X
d:
	aa = i(*B(p.Add(a, v(u(l0))+168)))
	if aa != 1 {
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	q = ab + 4
l:
	r = *I(p.Add(a, v(u(l4))+40))
	c = q + e
	ad = *I(p.Add(a, v(u(l4))+44))
	if u(ad) < u(r+c) {
		goto m
	}
	if c == 0 {
		goto n
	}
	base.MemoryCopy(m, r, d, c)
n:
	ae = *I(p.Add(a, v(u(l4))+40))
	*I(p.Add(a, v(u(l4))+40)) = ae + c
o:
	s = n + -1
	if s != 0 {
		h = h + 4
		n = s
		goto i
	}
h:
	t = *I(p.Add(a, v(u(l3))+40))
	ai = *I(p.Add(a, v(u(l3))+44))
	if u(ai) < u(t+56) {
		goto p
	}
	base.MemoryCopy(m, t, b+8, i(56))
	aj = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(l3))+40)) = aj + 56
e:
	f = 0
c:
	m.G0 = b + 64
	return f
a:
	return 0
b:
	f = 1
	goto c
j:
	o = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l0))+48))
	if Y != 0 {
		e = o
		goto d
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	e = o - Z
	goto d
k:
	ac = *I(p.Add(a, v(u(l0))+16))
	q = ac
	goto l
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 92, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, l4, d, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	goto o
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, l3, b+8, 56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		f = l
		goto c
	}
	goto e
	goto e
}
func Fn15309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, N, au, b, av, O, aw, c, ax, P, ay, d, az, e, x, y i
	var z, A, Q, R, T, U, V, f, W, X, g, aA, Y, aB, aC, aD i
	var aE, h, aF, Z, aG, k, aH, aa, aI, l, aJ, n, C, D, E, F i
	var ab, ac, ad, ae, af, o, ag, ah, aK, aL, aM, aN, aO, q, aP, ai i
	var aQ, r, aR, aj, aS, s, aT, t, G, H, K, L, ak, al, am, an i
	var ao, w, ap, aq, ar, aU, as, aV, aW, aX i
	var aY, aZ, a0, a1, a2, a3 j
	_, _, _, _, _, _ = av, ax, aF, aH, aP, aR
	at = m.G0
	N = at - 48
	m.G0 = N
	Fn15312(m, l0, l1, l2)
	a = m.M
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	av = base.B2i32(b < 0)
	if b < 0 {
		goto e
	}
	O = l3
f:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	ax = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	P = l2
h:
	ay = *I(p.Add(a, v(u(l2))+4))
	if c < 0 {
		goto i
	}
	d = c
j:
	az = *I(p.Add(a, v(u(l3))+4))
	if b < 0 {
		goto k
	}
	e = b
l:
	if u(d) < u(e) {
		goto m
	}
	x = e
n:
	y = 0
	if x == y {
		f = y
		goto b
	}
	z = O
	A = P
	Q = x
o:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if R != T {
		goto p
	}
	U = 1
	V = Q + -1
	if V != 0 {
		z = z + U
		A = A + U
		Q = V
		goto o
	}
	f = y
b:
	if f != 0 {
		goto q
	}
	W = base.B2i32(u(e) <= u(d))
r:
	if W != 1 {
		goto a
	}
	aY = *J(p.Add(a, u(l2)))
	aZ = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = aZ
	X = 8
	g = l2 + X
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = l3 + X
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(g))) = aB
	*J(p.Add(a, u(l3))) = aY
	*I(p.Add(a, u(Y))) = aA
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, v(u(l2))+12)) = aD
	*I(p.Add(a, v(u(l3))+12)) = aC
	aE = *I(p.Add(a, u(l2)))
	h = i(*S(p.Add(a, v(u(l2))+11)))
	aF = base.B2i32(h < 0)
	if h < 0 {
		goto s
	}
	Z = l2
t:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	aH = base.B2i32(k < 0)
	if k < 0 {
		goto u
	}
	aa = l1
v:
	aI = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto w
	}
	l = k
x:
	aJ = *I(p.Add(a, v(u(l2))+4))
	if h < 0 {
		goto y
	}
	n = h
z:
	if u(l) < u(n) {
		goto A
	}
	C = n
B:
	D = 0
	if C == D {
		o = D
		goto c
	}
	E = Z
	F = aa
	ab = C
C:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ac != ad {
		goto D
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		E = E + ae
		F = F + ae
		ab = af
		goto C
	}
	o = D
c:
	if o != 0 {
		goto E
	}
	ag = base.B2i32(u(n) <= u(l))
F:
	if ag != 1 {
		goto a
	}
	a0 = *J(p.Add(a, u(l1)))
	a1 = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = a1
	ah = l1 + 8
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aL = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(ah))) = aL
	*J(p.Add(a, u(l2))) = a0
	*I(p.Add(a, u(g))) = aK
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aN = *I(p.Add(a, v(u(l2))+12))
	*I(p.Add(a, v(u(l1))+12)) = aN
	*I(p.Add(a, v(u(l2))+12)) = aM
	aO = *I(p.Add(a, u(l1)))
	q = i(*S(p.Add(a, v(u(l1))+11)))
	aP = base.B2i32(q < 0)
	if q < 0 {
		goto G
	}
	ai = l1
H:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	aR = base.B2i32(r < 0)
	if r < 0 {
		goto I
	}
	aj = l0
J:
	aS = *I(p.Add(a, v(u(l0))+4))
	if r < 0 {
		goto K
	}
	s = r
L:
	aT = *I(p.Add(a, v(u(l1))+4))
	if q < 0 {
		goto M
	}
	t = q
N:
	if u(s) < u(t) {
		goto O
	}
	G = t
P:
	H = 0
	if G == H {
		w = H
		goto d
	}
	K = ai
	L = aj
	ak = G
Q:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if al != am {
		goto R
	}
	an = 1
	ao = ak + -1
	if ao != 0 {
		K = K + an
		L = L + an
		ak = ao
		goto Q
	}
	w = H
d:
	if w != 0 {
		goto S
	}
	ap = base.B2i32(u(t) <= u(s))
T:
	if ap != 1 {
		goto a
	}
	a2 = *J(p.Add(a, u(l0)))
	a3 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = a3
	aq = 8
	ar = l0 + aq
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = l1 + aq
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(ar))) = aV
	*J(p.Add(a, u(l1))) = a2
	*I(p.Add(a, u(as))) = aU
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aX = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = aX
	*I(p.Add(a, v(u(l1))+12)) = aW
a:
	m.G0 = N + 48
	return
e:
	O = au
	goto f
g:
	P = aw
	goto h
i:
	d = ay
	goto j
k:
	e = az
	goto l
m:
	x = d
	goto n
p:
	f = R - T
	goto b
q:
	W = base.B2i32(f < 1)
	goto r
s:
	Z = aE
	goto t
u:
	aa = aG
	goto v
w:
	l = aI
	goto x
y:
	n = aJ
	goto z
A:
	C = l
	goto B
D:
	o = ac - ad
	goto c
E:
	ag = base.B2i32(o < 1)
	goto F
G:
	ai = aO
	goto H
I:
	aj = aQ
	goto J
K:
	s = aS
	goto L
M:
	t = aT
	goto N
O:
	G = s
	goto P
R:
	w = al - am
	goto d
S:
	ap = base.B2i32(w < 1)
	goto T
}
func Fn15924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, X, A, Y, f, B, g, h, C, Z, j, D, c, k, l, b i
	var n, aa, d, E, F, ab, G, t, e, ac, ad, o, ae, H, af, J i
	var ag, q, ah, K, ai, L, aj, ak, al, r, N, O, P, am, w, Q i
	var R, T, an, ao, ap, x, s, y, U, V, W i
	_, _ = ae, ah
	if l1 == 0 {
		goto g
	}
	z = Fn15925(m, l0+8, l1, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = z
	if A == 0 {
		f = z
		goto h
	}
	Fn9058(m, A)
	a = m.M
	Y = *I(p.Add(a, u(l0)))
	f = Y
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	B = l1 << 2
	if B == 0 {
		goto i
	}
	base.MemoryFill(m, f, i(0), B)
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	C = base.I32_popcnt(l1)
	if 1 < u(C) {
		goto j
	}
	j = h & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+j<<2)), 0, 4))) = l0 + 12
	D = *I(p.Add(a, u(g)))
	if D == 0 {
		goto a
	}
	c = f
	k = g
	l = j
	b = D
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(C) {
		goto l
	}
	d = n & (l1 + -1)
d:
	if d != l {
		goto m
	}
	x = c
	s = b
	y = l
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if U != 0 {
		c = x
		k = s
		l = y
		b = U
		goto k
	}
a:
	return
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = 0
	*I(p.Add(a, u(l0))) = W
	if V == W {
		goto n
	}
	Fn9058(m, V)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(h) < u(l1) {
		j = h
		goto c
	}
	Z = base.I32_rem_u_s(h, l1)
	j = Z
	goto c
l:
	if u(n) < u(l1) {
		d = n
		goto d
	}
	aa = base.I32_rem_u_s(n, l1)
	d = aa
	goto d
m:
	E = d << 2
	F = c + E
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ab == 0 {
		goto o
	}
	G = *I(p.Add(a, u(b)))
	if G == 0 {
		goto p
	}
	t = b
	e = G
q:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	ae = base.B2i32(o < 0)
	if o < 0 {
		goto r
	}
	H = b + 8
s:
	af = *I(p.Add(a, v(u(b))+12))
	if o < 0 {
		goto t
	}
	J = o
u:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	ah = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	K = e + 8
w:
	ai = *I(p.Add(a, v(u(e))+12))
	if q < 0 {
		goto x
	}
	L = q
y:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i, i) i)(m, ac, H, J, K, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ak == 0 {
		goto z
	}
	O = r
	P = t
A:
	am = *I(p.Add(a, u(l0)))
	w = am
	Q = O
	R = P
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Q
	T = w + E
	an = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = ao
	ap = *I(p.Add(a, u(T)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = b
	x = w
	s = k
	y = l
	goto e
p:
	w = c
	Q = 0
	R = b
	goto B
o:
	*I(p.Add(a, u(F))) = k
	x = c
	s = b
	y = d
	goto e
f:
	O = 0
	P = r
	goto A
r:
	H = ad
	goto s
t:
	J = af
	goto u
v:
	K = ag
	goto w
x:
	L = ai
	goto y
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if N != 0 {
		t = r
		e = N
		goto q
	}
	goto f
	goto f
}
func Fn15941(m *base.Module) {
	a := m.M
	var e, y, l, z, A, f, n, C, D, E, F, G, K, L, N, O i
	var P, Q, R, o, S, T, q, U, r, V, W, X, Y, Z, aa, c i
	var s, ab, g, d, t, w, ac, ad, ae, af, x i
	var ag j
	_, _, _, _, _, _, _, _, _ = z, C, F, K, N, P, V, X, Z
	e = 0
	y = m.G0
	*J(p.Add(a, base.MemoryEA(m, 0, 17822404, 8))) = 0
	*J(p.Add(a, k[1])) = 2199023256064
	l = 18399584
	*I(p.Add(a, k[2])) = l
	*I(p.Add(a, k[3])) = l
	*I(p.Add(a, base.MemoryEA(m, 0, 17822416, 4))) = 4192
	*I(p.Add(a, k[4])) = e
	*B(p.Add(a, k[5])) = b(e)
	*I(p.Add(a, base.MemoryEA(m, 0, 17822420, 4))) = e
	z = Fn9255(m, 8921, e, 1024)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, k[6])) = 0
	*J(p.Add(a, k[7])) = 2199023256064
	n = 18399584
	*I(p.Add(a, k[8])) = n
	*I(p.Add(a, k[9])) = n
	*I(p.Add(a, k[10])) = 4192
	*I(p.Add(a, k[11])) = f
	*B(p.Add(a, k[12])) = b(f)
	*I(p.Add(a, k[13])) = f
	C = Fn9255(m, 8922, f, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, k[14])) = 17821828
	*J(p.Add(a, k[15])) = 0
	F = Fn9255(m, 8923, E, 1024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = Fn9255(m, 8924, 0, 1024)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 8925, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9255(m, 8926, 0, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	*J(p.Add(a, k[16])) = 4575657221408423936
	*J(p.Add(a, k[17])) = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901636, 4)))
	*I(p.Add(a, k[18])) = o
	*I(p.Add(a, k[19])) = o
	*I(p.Add(a, k[20])) = R
	Fn15797(m, 10)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	V = Fn9255(m, 8927, 0, 1024)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9255(m, 8928, 0, 1024)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.MemoryFill(m, i(17821904), i(0), i(393))
	Z = 17821904
	aa = 13
	*B(p.Add(a, base.MemoryEA(m, 17821904, 6, 1))) = b(aa)
	c = 0
c:
	if c == 192 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[22]))), 0, 1))) = b(s)
	if s != 0 {
		c = c + 1
		goto c
	}
e:
	*H(p.Add(a, k[23])) = h(c)
	g = 0
	d = c + 8
f:
	x = d + i(k[24])
	if g == 192 {
		goto g
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		g = g + w
		d = d + w
		goto f
	}
h:
	ad = d + -5
	*H(p.Add(a, k[24])) = h(ad)
	ae = i(*H(p.Add(a, k[23])))
	af = d - ae + -8
	*H(p.Add(a, k[25])) = h(af)
	return
a:
	return
b:
	T = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	q = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17821848, 4)))
	Fn15744(m, 17821836, U)
	a = m.M
	r = *I(p.Add(a, k[17]))
	*I(p.Add(a, k[17])) = q
	if r == q {
		goto i
	}
	Fn9058(m, r)
	a = m.M
i:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
d:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[22]))), 0, 1))) = b(ab)
	goto e
g:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ac)
	goto h
}
func Fn17651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, d, B, l, C, D, e, E, f, g, F, G, n, K, L i
	var o, q, N, r, k, s, O, t, w i
	var c, x, y, P, Q, R, T, U, z, V, W, X j
	_ = F
	A = m.G0
	b = A - 16
	m.G0 = b
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	switch d&7 + -3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(d)
	V = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = V
	t = 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = W
	w = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = X
a:
	m.G0 = b + 16
	return l0
f:
	if l3 != 0 {
		goto c
	}
	if d != 1029 {
		goto c
	}
	L = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(L)
	P = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = P
	o = 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = Q
	q = 16
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = R
	goto a
e:
	c = *J(p.Add(a, u(l1)))
	l = base.I32_wrap_i64(c) * 24
	if l != 0 {
		goto g
	}
	e = 0
h:
	if c == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(l1))+16))
	f = E
	g = e
	x = c
j:
	F = Fn17651(m, g, f, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 24
	y = x + -1
	if base.B2i32(y == 0) == 0 {
		f = f + n
		g = g + n
		x = y
		goto j
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	K = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(K)
	*I(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, u(l0))) = c
	goto a
d:
	Fn17713(m, l0, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	return 0
g:
	C = Fn9055(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = C
	goto h
c:
	N = *I(p.Add(a, v(u(l1))+16))
	r = d & 4096
	if r != 0 {
		goto k
	}
	k = N
l:
	if k != 0 {
		goto m
	}
	s = 10036784
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	T = j(*S(p.Add(a, v(u(l1))+21)))
	U = *J(p.Add(a, u(l1)))
	if r != 0 {
		goto o
	}
	z = U
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z & 4294967295
	Fn17600(m, l0, b, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
k:
	k = l1
	goto l
m:
	s = k
	goto n
o:
	z = 21 - T
	goto p
}
func Fn17691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, d, B, l, C, D, e, E, f, g, F, G, n, K, L i
	var o, q, N, r, k, s, O, t, w i
	var c, x, y, P, Q, R, T, U, z, V, W, X j
	_ = F
	A = m.G0
	b = A - 16
	m.G0 = b
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	switch d&7 + -3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(d)
	V = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = V
	t = 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = W
	w = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = X
a:
	m.G0 = b + 16
	return l0
f:
	if l3 != 0 {
		goto c
	}
	if d != 1029 {
		goto c
	}
	L = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(L)
	P = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = P
	o = 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = Q
	q = 16
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = R
	goto a
e:
	c = *J(p.Add(a, u(l1)))
	l = base.I32_wrap_i64(c) * 24
	if l != 0 {
		goto g
	}
	e = 0
h:
	if c == 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(l1))+16))
	f = E
	g = e
	x = c
j:
	F = Fn17691(m, g, f, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 24
	y = x + -1
	if base.B2i32(y == 0) == 0 {
		f = f + n
		g = g + n
		x = y
		goto j
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	K = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(K)
	*I(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, u(l0))) = c
	goto a
d:
	Fn17734(m, l0, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	return 0
g:
	C = Fn9055(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = C
	goto h
c:
	N = *I(p.Add(a, v(u(l1))+16))
	r = d & 4096
	if r != 0 {
		goto k
	}
	k = N
l:
	if k != 0 {
		goto m
	}
	s = 10036784
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	T = j(*S(p.Add(a, v(u(l1))+21)))
	U = *J(p.Add(a, u(l1)))
	if r != 0 {
		goto o
	}
	z = U
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z & 4294967295
	Fn17600(m, l0, b, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
k:
	k = l1
	goto l
m:
	s = k
	goto n
o:
	z = 21 - T
	goto p
}
func Fn17713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, f, q, r, d, s, c, e, t, w, g, x, y, k i
	var b, l, n j
	_ = x
	o = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(o)
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = base.I32_wrap_i64(b) * 48
	if f != 0 {
		goto b
	}
	d = 0
c:
	if b == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = s
	e = d
	l = b
e:
	t = Fn17651(m, e, c, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 24
	x = Fn17651(m, t+g, c+g, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 48
	n = l + -1
	if base.B2i32(n == 0) == 0 {
		c = c + k
		e = e + k
		l = n
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+16)) = d
	*J(p.Add(a, u(l0))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	return
b:
	q = Fn9055(m, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
a:
	return
}
func Fn17734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, f, q, r, d, s, c, e, t, w, g, x, y, k i
	var b, l, n j
	_ = x
	o = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(o)
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = base.I32_wrap_i64(b) * 48
	if f != 0 {
		goto b
	}
	d = 0
c:
	if b == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = s
	e = d
	l = b
e:
	t = Fn17691(m, e, c, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 24
	x = Fn17691(m, t+g, c+g, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 48
	n = l + -1
	if base.B2i32(n == 0) == 0 {
		c = c + k
		e = e + k
		l = n
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+16)) = d
	*J(p.Add(a, u(l0))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	return
b:
	q = Fn9055(m, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
a:
	return
}
func Fn18207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, C, c, n, D, E, k, F, G, K, L, N, O, P, d, o i
	var Q, q, R, r, S, T, s, U, V, W, X, Y, l, Z, aa, ab i
	var t, w, ac, x, ad, ae, af, ag, ah, ai, g, aj, ak, al, am, an i
	var y, ao, e, ap, aq, ar, z, as i
	var A, at, au, av, aw, ax j
	_ = X
	f = 0
	C = m.G0
	c = C - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(f)
	*I(p.Add(a, v(u(c))+60)) = f
	n = 15060140
	*I(p.Add(a, v(u(c))+56)) = n
	A = 0
	*J(p.Add(a, v(u(c))+48)) = A
	*B(p.Add(a, v(u(c))+44)) = b(f)
	*I(p.Add(a, v(u(c))+40)) = f
	*I(p.Add(a, v(u(c))+36)) = n
	*J(p.Add(a, v(u(c))+28)) = A
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	k = m.T0[E].(func(*base.Module, i, i) i)(m, l0, c+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if G != 1 {
		goto c
	}
	K = Fn9798(m, 120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 732, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, c+72, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = Fn12990(m, K)
	a = m.M
	o = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(o)
	*I(p.Add(a, u(d))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*I(p.Add(a, v(u(d))+48)) = o
	*I(p.Add(a, v(u(d))+44)) = 15060140
	Q = 257
	*H(p.Add(a, v(u(d))+105)) = h(Q)
	*I(p.Add(a, v(u(d))+80)) = 0
	q = 1
	*B(p.Add(a, v(u(d))+103)) = b(q)
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto d
	}
	r = 3
e:
	*I(p.Add(a, v(u(d))+52)) = r
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, v(u(d))+56)) = at
	S = 1
	*B(p.Add(a, v(u(d))+64)) = b(S)
	*I(p.Add(a, v(u(d))+44)) = l2
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if T&4096 != 0 {
		goto f
	}
	s = 3
g:
	*I(p.Add(a, v(u(d))+52)) = s
	e = d
b:
	ap = i(*B(p.Add(a, v(u(c))+44)))
	if ap != 1 {
		goto h
	}
	aq = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aq)
	a = m.M
h:
	ar = i(*B(p.Add(a, v(u(c))+64)))
	if ar != 1 {
		goto i
	}
	z = 0
	*I(p.Add(a, v(u(c))+60)) = z
	*B(p.Add(a, v(u(c))+64)) = b(z)
	as = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, as)
	a = m.M
i:
	m.G0 = c + 80
	return e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9940452
	ax = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 124, 8))) = ax
	*I(p.Add(a, v(u(g))+36)) = 0
	e = g
	goto b
a:
	ak = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if al != 1 {
		goto k
	}
	am = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, am)
	a = m.M
k:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if an != 1 {
		goto l
	}
	y = 0
	*I(p.Add(a, v(u(c))+60)) = y
	*B(p.Add(a, v(u(c))+64)) = b(y)
	ao = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, ao)
	a = m.M
l:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	return 0
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = Fn28755(m, c+28, U, V, W, l2, c+68)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if Z != 0 {
		e = l
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ab = *I(p.Add(a, v(u(c))+28))
	t = *I(p.Add(a, v(u(c))+32))
	w = Fn52155(m, aa, ab, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w == 0 {
		e = l
		goto b
	}
	x = Fn9798(m, 136)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x == 0 {
		e = l
		goto b
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 732, 4)))
	m.T0[af].(func(*base.Module, i, i))(m, c+16, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+48))
	ai = *I(p.Add(a, v(u(c))+36))
	au = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = au
	av = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = av
	g = Fn12941(m, x, c+8, w, t, ai, ah, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto j
d:
	r = q
	goto e
f:
	s = 1
	goto g
}
func Fn19282(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, c, S, t, f, w, x, g, T, U, y, V, d, W, X, Y i
	var Z, aa, ab, ac, ad, z, A, ae, e, C, h, af, D, k, ag, ah i
	var E, ai, aj, ak, al, l, am, an, F, G, n, ao, ap, aq, ar, as i
	var at, H, au, o, av, aw, ax, ay, az, aA, q, K, aB, L, aC, r i
	var N, aD, aE, aF, aG, aH, aI, aJ, aK, s i
	var O, aL, P, Q j
	_ = aJ
	R = m.G0
	c = R - 16
	m.G0 = c
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if S == 1 {
		goto e
	}
	s = -1
b:
	m.G0 = c + 16
	return s
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 224, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if w == x {
		r = t
		goto f
	}
	g = w
g:
	T = *I(p.Add(a, u(f)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	y = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+U<<(uint(y)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(V+g&255<<(uint(y)%32))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 3 {
		goto c
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 732, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	if A != 0 {
		goto h
	}
	Q = 1
i:
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 1))) = b(aB)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 8))) = Q
c:
	L = g + 1
	if L != x {
		g = L
		goto g
	}
	aC = *I(p.Add(a, v(u(l0))+12))
	r = aC
f:
	N = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aE = Fn25240(m, r+272, aD, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		aG = 0
		*B(p.Add(a, v(u(l0))+8)) = b(aG)
		s = N
		goto b
	}
j:
	s = 1
	goto b
k:
	aH = *I(p.Add(a, u(e)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	aJ = Fn25295(m, aI, q)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		goto j
	}
a:
	return 0
h:
	ae = *I(p.Add(a, v(u(z))+12))
	e = ae
	C = A
	O = 1
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	if af == 5 {
		H = h
		goto d
	}
	D = *I(p.Add(a, v(u(h))+112))
	k = *I(p.Add(a, v(u(h))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 444, 4)))
	if D != ah {
		F = k
		G = D
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 380, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = *I(p.Add(a, u(e)))
	if ak != 0 {
		H = l
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	an = *I(p.Add(a, v(u(l))+8))
	F = an
	G = am
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 132, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, n, c+8, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn14718(m, n, aq, c+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = as
n:
	if q != 0 {
		goto k
	}
	aL = *J(p.Add(a, v(u(c))+8))
	P = aL * O
	K = C + -1
	if K != 0 {
		e = e + 88
		C = K
		O = P
		goto l
	}
	Q = P
	goto i
d:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 128, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, o, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn14718(m, o, ax, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = az
	goto n
}
func Fn20233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, H, q, f, K, L, N, O, P, r, Q, c, d, s, g i
	var R, t, w, x, h, j, S, y, T, U, V, z, W, X, l, n i
	var e, A, o, Y, C, Z, D, E, aa, F, ab, ac i
	_, _ = L, T
	G = m.G0
	b = G - 1504
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = H
	base.MemoryFill(m, b+1204, i(0), i(284))
	q = b + 1332
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1468, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1472, 4))) = q
	*I(p.Add(a, v(u(b))+1464)) = 128
	f = 0
	*I(p.Add(a, v(u(b))+1192)) = f
	*I(p.Add(a, v(u(b))+164)) = l1
	*I(p.Add(a, v(u(b))+160)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1500, 4))) = 11770
	*I(p.Add(a, v(u(b))+1496)) = 11771
	*I(p.Add(a, v(u(b))+1492)) = 11772
	*J(p.Add(a, v(u(b))+1196)) = 3
	*I(p.Add(a, v(u(b))+1488)) = b + 160
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = Fn20226(m, b+1196, K, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = Fn65664(m, b+1196, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(b))+1476))
	d = *I(p.Add(a, v(u(b))+1480))
	if u(d) <= u(c) {
		x = 1
		goto e
	}
	s = 0
	g = c
f:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = s + base.B2i32(R == 10)
	w = g + 1
	if w != d {
		s = t
		g = w
		goto f
	}
	x = t + 1
e:
	h = d
g:
	if u(c) < u(h) {
		goto h
	}
	y = c
i:
	*I(p.Add(a, v(u(b))+16)) = x
	*I(p.Add(a, v(u(b))+24)) = b + 1204
	*I(p.Add(a, v(u(b))+20)) = d - y + 1
	T = Fn9423(m, b+32, 127, 186037, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V+384)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1756, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	l = 1525
	n = 0
	e = -40
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[26]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[27]))), 0, 4)))
	if l < o {
		goto b
	}
	if A+o <= l {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	C = 2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+(l-o)<<(uint(C)%32)+n<<(uint(C)%32))), 0, 4)))
	E = Z
k:
	*I(p.Add(a, u(b))) = 869119
	*I(p.Add(a, v(u(b))+4)) = b + 32
	Fn25222(m, z, 1, 1525, E, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	F = *I(p.Add(a, v(u(b))+1460))
	if F == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 16063700, 4)))
	m.T0[ab].(func(*base.Module, i))(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
l:
	m.G0 = b + 1504
	return base.B2i32(r == 0)
a:
	return 0
m:
	y = j
	goto i
h:
	j = h + -1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if S != 10 {
		h = j
		goto g
	}
	goto m
c:
	E = 433701
	goto k
b:
	D = e + 4
	if D != 0 {
		n = A + n
		e = D
		goto j
	}
	goto c
	goto c
}
func Fn20702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, f, s, t, g, h, k, w, x, y, z, l, A, C, D i
	var E, n, F, G, H, J, K, L, N, O, P, Q, R, o, S, T i
	var U, d, V, W, X, Y, q, Z, aa, ab, e, ac, ad, ae i
	var af, ag j
	_, _, _ = s, J, O
	r = m.G0
	c = r - 160
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != 0 {
		goto f
	}
	s = Fn9646(m, l0, 9359917)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	m.G0 = c + 160
	return
f:
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))) = b(g)
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = f
	h = 0
	*B(p.Add(a, v(u(c))+44)) = b(h)
	*I(p.Add(a, v(u(c))+40)) = 80
	*I(p.Add(a, v(u(c))+28)) = c + 45
	*I(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, v(u(c))+36)) = 16044356
	*I(p.Add(a, v(u(c))+24)) = 9780912
	*I(p.Add(a, v(u(c))+20)) = 5069
	*I(p.Add(a, v(u(c))+12)) = 5070
	k = 1
	w = Fn28891(m, c+128, c+28, k, k, 1469868, 0, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(c))+24))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if n == 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(c))+12))
	m.T0[n].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
h:
	if w == 0 {
		goto j
	}
	J = Fn9646(m, l0, 9359917)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	Y = i(*B(p.Add(a, v(u(c))+44)))
	if Y != 1 {
		goto k
	}
	q = 0
	*I(p.Add(a, v(u(c))+40)) = q
	*B(p.Add(a, v(u(c))+44)) = b(q)
	Z = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, Z)
	a = m.M
k:
	aa = i(*B(p.Add(a, v(u(c))+152)))
	if aa != 1 {
		goto b
	}
	ab = i(*B(p.Add(a, v(u(c))+132)))
	if ab&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+128))
	if e == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, e)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
c:
	return
a:
	Q = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if R != 1 {
		goto l
	}
	o = 0
	*I(p.Add(a, v(u(c))+40)) = o
	*B(p.Add(a, v(u(c))+44)) = b(o)
	S = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, S)
	a = m.M
l:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if T != 1 {
		goto d
	}
	U = i(*B(p.Add(a, v(u(c))+132)))
	if U&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+128))
	if d == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	m.T0[W].(func(*base.Module, i))(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
g:
	y = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if l == 0 {
		goto m
	}
	A = *I(p.Add(a, v(u(c))+12))
	m.T0[l].(func(*base.Module, i))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = *I(p.Add(a, v(u(c))+28))
	N = *I(p.Add(a, v(u(c))+32))
	O = Fn9782(m, l0, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, g, r, O, P, Q, R, A, S, T, l, U, s, V, W, X i
	var e, C, D, E, Y, Z, F, t, G, w, aa, ab, ac, ad, ae, af i
	var ag, n, ah, x, ai, aj, ak, h, al, am, an, H, o, ao, y, ap i
	var aq, ar, c, as, d, q, K, z, k i
	var f, L j
	N = m.G0
	g = N - 16
	m.G0 = g
	r = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = Fn16390(m, O, 20000, g+15)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		k = r
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = l0 + 20
	S = Fn10068(m, R, l1, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		k = r
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	if u(U-s) < 16 {
		goto d
	}
	*I(p.Add(a, v(u(l))+4)) = s + 16
	e = s
e:
	if e == 0 {
		k = r
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = C
	*I(p.Add(a, v(u(e))+4)) = e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E == C {
		goto c
	}
	Y = *I(p.Add(a, v(u(D))+4))
	Z = m.G1
	F = 1
	t = Y
	G = E << 2
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aa = Fn10178(m, w, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		k = F
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(Z+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	x = *I(p.Add(a, v(u(n))+4))
	if u(ah-x) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(n))+4)) = x + 8
	h = x
h:
	if h != 0 {
		goto i
	}
	al = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 0
	k = F
b:
	m.G0 = g + 16
	return k
a:
	return 0
d:
	V = Fn52150(m, l, 16)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		e = V
		goto e
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *I(p.Add(a, v(u(l1))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	y = *I(p.Add(a, v(u(o))+4))
	if u(ao-y) < 336 {
		goto j
	}
	*I(p.Add(a, v(u(o))+4)) = y + 336
	c = y
k:
	if c != 0 {
		as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
		f = 0
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
		*B(p.Add(a, v(u(c))+40)) = b(d)
		*I(p.Add(a, v(u(c))+36)) = d
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(d)
		*B(p.Add(a, v(u(c))+104)) = b(d)
		*B(p.Add(a, v(u(c))+100)) = b(d)
		*I(p.Add(a, v(u(c))+96)) = d
		*I(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(d)
		*I(p.Add(a, v(u(c))+48)) = 14814388
		*J(p.Add(a, v(u(c))+80)) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = as
		*I(p.Add(a, v(u(c))+224)) = e
		q = 1
		*B(p.Add(a, v(u(c))+216)) = b(q)
		*B(p.Add(a, v(u(c))+196)) = b(q)
		*I(p.Add(a, v(u(c))+192)) = d
		*I(p.Add(a, v(u(c))+184)) = d
		*B(p.Add(a, v(u(c))+176)) = b(q)
		*B(p.Add(a, v(u(c))+156)) = b(q)
		*I(p.Add(a, v(u(c))+152)) = d
		*I(p.Add(a, v(u(c))+144)) = d
		*J(p.Add(a, v(u(c))+136)) = 844437815033859
		*B(p.Add(a, v(u(c))+132)) = b(d)
		*I(p.Add(a, v(u(c))+128)) = d
		*I(p.Add(a, v(u(c))+52)) = c + 48
		*J(p.Add(a, base.MemoryEA(m, v(u(c+85)), 0, 8))) = f
		L = *J(p.Add(a, base.MemoryEA(m, 0, 10214672, 8)))
		*J(p.Add(a, v(u(c))+120)) = L
		*J(p.Add(a, v(u(c))+112)) = L
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 8))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4))) = d
		K = 18399584
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4))) = K
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = K
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 8))) = 1099511628032
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 8))) = f
		*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = 4192
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+324)), 0, 8))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = -1
		z = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
		*I(p.Add(a, v(u(c))+232)) = z
		*I(p.Add(a, v(u(c))+308)) = z
		*I(p.Add(a, v(u(c))+312)) = z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	k = base.B2i32(c == 0)
	goto b
g:
	ai = Fn52150(m, n, 8)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		h = ai
		goto h
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = ae
	am = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(e))+4)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = h
	an = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = an + 1
	H = G + -4
	if H != 0 {
		t = t + 4
		G = H
		goto f
	}
	goto c
j:
	ap = Fn52150(m, o, 336)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		c = ap
		goto k
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var T, d, U, V, h, W, X, k, Y, Z, l, w, aa, ab, ac, ad i
	var c, n, x, y, e, z, o, ae, A, af, C, D, E, F, ag, ah i
	var ai, q, r, aj, G, K, L, s, f, N, ak, O, t, al, am, an i
	var P, Q, ao, ap, aq, g, R i
	var S j
	T = l10
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = S
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, u(l0))) = 10270516
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(T)
	*I(p.Add(a, v(u(l0))+100)) = l15
	*I(p.Add(a, v(u(l0))+96)) = l14
	*I(p.Add(a, v(u(l0))+92)) = l13
	*I(p.Add(a, v(u(l0))+88)) = l12
	*I(p.Add(a, v(u(l0))+84)) = l11
	d = 0
	*B(p.Add(a, v(u(l0))+80)) = b(d)
	*I(p.Add(a, v(u(l0))+76)) = l16
	*I(p.Add(a, v(u(l0))+72)) = l9
	*I(p.Add(a, v(u(l0))+60)) = d
	*I(p.Add(a, v(u(l0))+44)) = l7
	*I(p.Add(a, v(u(l0))+40)) = l6
	*I(p.Add(a, v(u(l0))+36)) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = S
	*I(p.Add(a, v(u(l0))+56)) = l8
	*I(p.Add(a, v(u(l0))+12)) = l4
	*I(p.Add(a, v(u(l0))+52)) = d
	*I(p.Add(a, v(u(l0))+64)) = d
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 8, 4)))
	h = *I(p.Add(a, v(u(l9))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 464, 4)))
	k = (X + 7) & -8
	if u(V-h) < u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l9))+4)) = h + k
	l = h
c:
	if l != 0 {
		goto d
	}
	w = 0
	*I(p.Add(a, v(u(l0))+20)) = w
	aa = *I(p.Add(a, v(u(l0))+32))
	E = aa
	F = w
e:
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 340, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	q = ai
	r = F
f:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = aj
	G = 4
	K = r + G
	if u(K) <= u(E) {
		q = q + G
		r = K
		goto f
	}
g:
	L = *I(p.Add(a, v(u(l0))+56))
	if L != 0 {
		goto h
	}
	R = -1
i:
	*I(p.Add(a, v(u(l0))+68)) = R
	return l0
b:
	Y = Fn52150(m, l9, k)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = Y
		goto c
	}
	return 0
d:
	*I(p.Add(a, v(u(l0))+20)) = l
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 364, 4)))
	*I(p.Add(a, v(u(l0))+24)) = ad
	c = l0 + 20
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	x = 7
	y = n + x
	e = i(-2) << (uint(y&x) % 32)
	z = *I(p.Add(a, u(c)))
	if n != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = z
k:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(e)
a:
	ae = *I(p.Add(a, v(u(l0))+24))
	A = i(u(ae+31)>>3) & 536870908
	if A == 0 {
		goto l
	}
	af = *I(p.Add(a, v(u(l0))+20))
	base.MemoryFill(m, af, i(0), A)
l:
	C = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, v(u(l0))+32))
	if u(D) < u(C) {
		goto g
	}
	E = D
	F = C
	goto e
j:
	o = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = z + i(u(n+31)>>(uint(o)%32))&536870908 + -4
	switch i(u(y)>>(uint(o)%32)) & o {
	default:
		goto k
	case 1:
		goto m
	case 2:
		goto n
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(e)
	goto a
n:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(e)
	goto a
m:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(e)
	goto a
h:
	s = L
	f = U
	N = 0
o:
	ak = *I(p.Add(a, v(u(l0))+52))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+14)), 0, 2))))
	*I(p.Add(a, v(u(l0))+52)) = ak + O
	t = N + 1
	if u(s) <= u(t) {
		g = s
		goto p
	}
	al = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = al + O
	am = *I(p.Add(a, v(u(l0))+20))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 104, 2))))
	Q = am + i(u(P)>>3)
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	ap = i(j(ao) | j(i(1)<<(uint(P&7)%32)))
	*B(p.Add(a, u(Q))) = b(ap)
	aq = *I(p.Add(a, v(u(l0))+56))
	g = aq
p:
	if u(t) < u(g) {
		s = g
		f = f + 24
		N = t
		goto o
	}
	R = g + -1
	goto i
}
func Fn22957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, F, G, H, J, K, f, l, L, N, O, P, n, Q, R i
	var g, o, q, S, T, e, U, V, W, X, Y, r, Z, s, t, w i
	var h, x, y, z, A, aa, ab, ac, ad, ae, af, C, ag, k, ah, D i
	var ai, d i
	var aj j
	E = m.G0
	c = E - 624
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if F == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto e
	}
d:
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if l == f {
		d = f
		goto a
	}
	L = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		d = f
		goto a
	}
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 4)))
	if P == 3 {
		d = 1
		goto a
	}
	n = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4))) = n
	*I(p.Add(a, v(u(c))+528)) = n
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+532)) = R
	*I(p.Add(a, v(u(c))+524)) = c + 544
	g = *I(p.Add(a, v(u(l2))+4))
	if g != 0 {
		goto f
	}
	o = 0
	*B(p.Add(a, v(u(c))+540)) = b(o)
	*I(p.Add(a, v(u(c))+536)) = o
	q = 7
	*I(p.Add(a, v(u(c))+528)) = q
	w = q
	h = 780750
g:
	*I(p.Add(a, v(u(c))+524)) = h
	x = 15078284
	*I(p.Add(a, v(u(c))+532)) = x
	y = w
	z = h
	A = x
h:
	aa = Fn25226(m, c+8, 512, z, y, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+520)) = aa
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, u(c))) = ac
	*I(p.Add(a, v(u(c))+4)) = c + 8
	Fn52178(m, 1231, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	k = 1
	ah = i(*B(p.Add(a, v(u(c))+540)))
	if ah != k {
		d = k
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(c))+536)) = D
	*B(p.Add(a, v(u(c))+540)) = b(D)
	ai = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, ai)
	a = m.M
	d = k
a:
	m.G0 = c + 624
	return d
b:
	return 0
c:
	ae = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))))
	if af != 1 {
		goto i
	}
	C = 0
	*I(p.Add(a, v(u(c))+536)) = C
	*B(p.Add(a, v(u(c))+540)) = b(C)
	ag = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, ag)
	a = m.M
i:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 144, 4)))
	e = m.T0[T].(func(*base.Module, i, i) i)(m, g, c+524)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if e != 0 {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		W = *I(p.Add(a, v(u(e))+4))
		X = *I(p.Add(a, u(e)))
		y = W
		z = X
		A = V
		goto h
	}
	Y = i(*B(p.Add(a, v(u(c))+540)))
	if Y != 1 {
		goto j
	}
	r = 0
	*I(p.Add(a, v(u(c))+536)) = r
	*B(p.Add(a, v(u(c))+540)) = b(r)
	Z = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, Z)
	a = m.M
j:
	s = 0
	*B(p.Add(a, v(u(c))+540)) = b(s)
	*I(p.Add(a, v(u(c))+536)) = s
	t = 4
	*I(p.Add(a, v(u(c))+528)) = t
	w = t
	h = 878768
	goto g
}
func Fn23976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, x, y, z, h, e, l, n, A, C, g, D, E, F, G i
	var o, H, K, L, N, O, P, Q, R, S, d, T, V, W, q, X i
	var Y, Z, aa, r, s, ab, ac, t, ad, ae, af, ag, ah, f i
	var ai j
	_ = af
	w = m.G0
	c = w - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	*I(p.Add(a, v(u(c))+16)) = l0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	y = *I(p.Add(a, v(u(l0))+860))
	*I(p.Add(a, v(u(c))+24)) = y
	if l3&2048 != 0 {
		h = 31536000
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	h = z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+36)) = l3
	*I(p.Add(a, v(u(c))+32)) = h
	e = 860
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	if l != 0 {
		goto f
	}
	if e != 876 {
		e = e + 8
		goto e
	}
f:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 45, 1))) = b(n)
	*B(p.Add(a, v(u(c))+44)) = b(base.B2i32(l != n))
	A = i(*B(p.Add(a, v(u(l0))+68)))
	if A&2 != 0 {
		goto g
	}
	C = 0
	ai = *J(p.Add(a, base.MemoryEA(m, 0, 14770152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = ai
	g = *I(p.Add(a, v(u(l0))+v(k[28])))
	if g == C {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(F))
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 4))) = 1
	o = l0 + 776
i:
	H = Fn23938(m, l0, l1, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	L = *I(p.Add(a, v(u(c))+40))
	if L == 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+24))
	Fn15023(m, o, 0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+28))
	Fn15023(m, o, 1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 4))) = 0
	R = Fn23948(m, c+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto i
	}
b:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if ae != 0 {
		goto k
	}
	af = Fn28317(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	Fn23920(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 48
	return f
a:
	return 0
j:
	d = *I(p.Add(a, v(u(l1))+100))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if W != 10 {
		goto l
	}
	q = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 196, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 204, 4)))
	*I(p.Add(a, v(u(c))+8)) = 941413
	*I(p.Add(a, v(u(c))+4)) = Y
	*I(p.Add(a, u(c))) = X
	Fn52178(m, 1347, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	*J(p.Add(a, v(u(l1))+436)) = base.I64_extend_i32_u(l2)
	aa = *I(p.Add(a, v(u(l0))+64))
	if aa == 0 {
		goto m
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	if r != 0 {
		goto n
	}
	s = 0
o:
	ab = Fn23977(m, l0, s, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	f = d
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1716, 4))) = l2
	if l2 == 0 {
		f = d
		goto c
	}
	t = Fn23134(m, l0, l1+100, 1, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = t
	if t != 0 {
		f = d
		goto c
	}
	goto b
n:
	s = r + 4
	goto o
}
func Fn25140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, l, N, O, n, P, Q, R, S, T, o, U, q, r, V i
	var e, s, t, W, w, x, y, X, h, z, Y, A, C, D, Z, j i
	var E, aa, F, G, H, ab, k, J, ac, K, L, ad, ae, af, ag, ah i
	var f, g, ai i
	c = l0
	d = l1
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch l {
	case 0, 2:
		goto e
	default:
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if O != 0 {
		goto a
	}
	n = 96
	switch l + -13 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 12:
		goto i
	case 13:
		goto j
	case 14:
		goto k
	case 15:
		goto l
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		f = d
		g = n
		goto c
	case 19:
		goto m
	case 21:
		goto n
	case 22:
		goto o
	case 29:
		goto b
	}
a:
	return
c:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
	c = ai
	d = f
	goto d
b:
	f = d
	g = 100
	goto c
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 220, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 495, 1))))
	ah = ad | ag
	*B(p.Add(a, u(L))) = b(ah)
	goto a
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if H == 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(G))+4))
	k = ab
	J = H << 2
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn25140(m, ac, d, l2)
	a = m.M
	K = J + -4
	if K != 0 {
		k = k + 4
		J = K
		goto p
	}
	goto a
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if D == 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(C))+4))
	j = Z
	E = D << 2
q:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn25140(m, aa, d, l2)
	a = m.M
	F = E + -4
	if F != 0 {
		j = j + 4
		E = F
		goto q
	}
	goto a
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if y == 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(x))+4))
	h = X
	z = y << 2
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25140(m, Y, d, l2)
	a = m.M
	A = z + -4
	if A != 0 {
		h = h + 4
		z = A
		goto r
	}
	goto a
o:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25140(m, U, d, l2)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r == 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(q))+4))
	e = V
	s = r * 36
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	if t != d {
		goto t
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25140(m, W, t, l2)
	a = m.M
t:
	w = s + -36
	if w != 0 {
		e = e + 36
		s = w
		goto s
	}
	goto a
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if o == d {
		f = o
		g = n
		goto c
	}
	goto a
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25140(m, T, d, l2)
	a = m.M
	f = d
	g = 108
	goto c
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25140(m, S, d, l2)
	a = m.M
	goto b
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25140(m, R, d, l2)
	a = m.M
	goto b
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25140(m, Q, d, l2)
	a = m.M
	goto b
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25140(m, P, d, l2)
	a = m.M
	goto b
}
func Fn25263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32) int32 {
	a := m.M
	var g, A, r, e, C, h, D, E, F, d, G, s, H, t, K, f i
	var L, k, N, O, P, c, l, Q, R, S, T i
	var w, U, V, x, y, n, o, q, z j
	g = l8
	A = l10
	r = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	if u(C-h) < 56 {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = h + 56
	d = h
c:
	if d == 0 {
		goto d
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = w
d:
	if d == l1 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if G == 0 {
		goto f
	}
	*I(p.Add(a, v(u(d))+8)) = 0
f:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(d))) = U
	s = l1 + 8
	V = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = V
	x = 0
	*J(p.Add(a, u(s))) = x
	*J(p.Add(a, u(l1))) = x
	H = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(l1))) = H
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))) = b(g)
	*I(p.Add(a, v(u(d))+32)) = l7
	*I(p.Add(a, v(u(d))+28)) = l6
	*I(p.Add(a, v(u(d))+24)) = l5
	*I(p.Add(a, v(u(d))+20)) = l3
	if g != 0 {
		goto g
	}
	t = l2
h:
	*I(p.Add(a, v(u(d))+16)) = t
	if l3 == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 200, 4)))
	if K != 0 {
		y = -1
		goto j
	}
i:
	y = l9
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))) = b(A)
	*J(p.Add(a, v(u(d))+40)) = y
	f = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(L-k) < 136 {
		goto k
	}
	*I(p.Add(a, v(u(f))+4)) = k + 136
	c = k
l:
	if c == 0 {
		goto m
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(l)
	n = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = n
	*I(p.Add(a, v(u(c))+112)) = l
	o = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = o
	q = 0
	*J(p.Add(a, v(u(c))+80)) = q
	*J(p.Add(a, v(u(c))+72)) = o
	*J(p.Add(a, v(u(c))+64)) = o
	z = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = z
	*I(p.Add(a, v(u(c))+48)) = l
	*J(p.Add(a, v(u(c))+40)) = q
	*J(p.Add(a, v(u(c))+32)) = n
	*J(p.Add(a, v(u(c))+24)) = n
	*J(p.Add(a, v(u(c))+16)) = z
	*J(p.Add(a, v(u(c))+4)) = q
	Q = 255
	*B(p.Add(a, v(u(c))+3)) = b(Q)
	R = i(*B(p.Add(a, v(u(c))+2)))
	S = R & 252
	*B(p.Add(a, v(u(c))+2)) = b(S)
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = -4436860832214679552
	*I(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+96)) = l4
	T = 35
	*B(p.Add(a, u(c))) = b(T)
	*B(p.Add(a, v(u(c))+1)) = b(g)
	return c
b:
	D = Fn52150(m, e, 56)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		d = D
		goto c
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	t = 0
	goto h
k:
	N = Fn52150(m, f, 136)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto l
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25551(m *base.Module, l0 int32) {
	a := m.M
	var d, f, b, e, g, c, h, j, k, l, n, o, q i
	_ = o
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = e
	if e == d {
		goto b
	}
	Fn13779(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, v(u(b))+8))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn25552(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn13780(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn25552(m *base.Module, l0 int32) {
	a := m.M
	var E, F, aG, aH, G, g, aI, K, L, c, aJ, aK, aL, N, d, O i
	var P, Q, k, l, aM, R, S, T, U, V, aN, n, o, aO, W, X i
	var Y, Z, aP, q, r, aQ, aa, ab, aR, aS, aT, aU, e, ac, ad, aV i
	var s, t, aW, ae, af, ag, ah, aX, w, x, aY, ai, aj, f, y, ak i
	var aZ, z, al, am, an, a0, A, ao, ap, aq, ar, C, as, at, au, a1 i
	var D, av, aw, ax, ay, a2, az, aA, aB, aC, a3, aD, aE, a4 i
	var a5, a6, a7, a8, a9, aF j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4)))
	if E == 0 {
		goto e
	}
	F = E << 2
	if F == 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(l0))+364))
	aH = *I(p.Add(a, v(u(l0))+584))
	base.MemoryCopy(m, aG, aH, F)
e:
	G = *I(p.Add(a, v(u(l0))+528))
	if G == 0 {
		goto h
	}
	g = G
i:
	Fn25551(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if K != 0 {
		g = K
		goto i
	}
h:
	L = *I(p.Add(a, v(u(l0))+344))
	if L == 0 {
		goto j
	}
	c = L
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(c))+120))
	if aK != 0 {
		goto a
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1070, 1))))
	if aL&1 != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4)))
	if N == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+100))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 340, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if u(Q) < u(P) {
		goto l
	}
	k = N
	l = P
m:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aM
	R = 4
	S = l + R
	if u(S) <= u(Q) {
		k = k + R
		l = S
		goto m
	}
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if u(V) < u(U) {
		goto n
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4)))
	n = U
	o = aN
o:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = aO
	W = 4
	X = n + W
	if u(X) <= u(V) {
		n = X
		o = o + W
		goto o
	}
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 360, 4)))
	if u(Z) < u(Y) {
		goto p
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4)))
	q = Y
	r = aP
q:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = aQ
	aa = 4
	ab = q + aa
	if u(ab) <= u(Z) {
		q = ab
		r = r + aa
		goto q
	}
p:
	a5 = *J(p.Add(a, v(u(c))+1088))
	*J(p.Add(a, v(u(d))+104)) = a5
	a6 = *J(p.Add(a, v(u(c))+1096))
	*J(p.Add(a, v(u(d))+120)) = a6
	a7 = *J(p.Add(a, v(u(c))+1104))
	*J(p.Add(a, v(u(d))+136)) = a7
	a8 = *J(p.Add(a, v(u(c))+1112))
	*J(p.Add(a, v(u(d))+144)) = a8
	a9 = *J(p.Add(a, v(u(c))+1120))
	*J(p.Add(a, v(u(d))+152)) = a9
	aR = i(*B(p.Add(a, v(u(c))+1128)))
	if aR != 1 {
		goto r
	}
	aS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1688, 1))) = b(aS)
r:
	aT = i(*B(p.Add(a, v(u(c))+1129)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1692, 1))) = b(aT)
	aU = i(*H(p.Add(a, v(u(c))+1130)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1693, 2))) = h(aU)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1800, 4)))
	if e == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	if u(ad) < u(ac) {
		goto s
	}
	aV = *I(p.Add(a, v(u(c))+1132))
	s = ac
	t = aV
t:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aW
	ae = 4
	af = s + ae
	if u(af) <= u(ad) {
		s = af
		t = t + ae
		goto t
	}
s:
	ag = *I(p.Add(a, v(u(e))+132))
	ah = *I(p.Add(a, v(u(e))+144))
	if u(ah) < u(ag) {
		goto b
	}
	aX = *I(p.Add(a, v(u(c))+1132))
	w = ag
	x = aX
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = aY
	ai = 4
	aj = w + ai
	if u(aj) <= u(ah) {
		w = aj
		x = x + ai
		goto u
	}
b:
	f = *I(p.Add(a, v(u(c))+100))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 1))) = b(y)
	*I(p.Add(a, v(u(f))+96)) = y
	aF = 0
	*J(p.Add(a, v(u(f))+88)) = aF
	*I(p.Add(a, v(u(f))+80)) = y
	*J(p.Add(a, v(u(f))+72)) = aF
a:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if ak != 0 {
		c = ak
		goto k
	}
j:
	aZ = *I(p.Add(a, v(u(l0))+408))
	*I(p.Add(a, v(u(l0))+412)) = aZ
	z = *I(p.Add(a, v(u(l0))+168))
	if z == 0 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if al == 0 {
		goto c
	}
	am = al + -1
	if am == 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(z))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	A = an + 4
	ao = am
	ap = a0
v:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = aq
	ar = ao + -1
	if ar != 0 {
		A = A + 4
		ao = ar
		ap = aq
		goto v
	}
c:
	C = *I(p.Add(a, v(u(l0))+152))
	if C == 0 {
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if as == 0 {
		goto d
	}
	at = as + -1
	if at == 0 {
		goto d
	}
	au = *I(p.Add(a, v(u(C))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	D = au + 4
	av = at
	aw = a1
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = ax
	ay = av + -1
	if ay != 0 {
		D = D + 4
		av = ay
		aw = ax
		goto w
	}
d:
	a2 = *I(p.Add(a, v(u(l0))+72))
	if a2 == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(l0))+64))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if aA == 0 {
		goto g
	}
	aB = az
	aC = aA
x:
	Fn13860(m, aC, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if aE != 0 {
		aB = aD
		aC = aE
		goto x
	}
g:
	Fn26567(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		return
	}
f:
	return
}
func Fn25634(m *base.Module) {
	a := m.M
	var N, O, d, P, h, Q, C, R, c, S, T, l, D, U, n, E i
	var e, F, o, V, W, X, G, f, Y, q, r, Z, aa, s, H, g i
	var K, t, L, w, ab, x, y, ac, z, A, ad, ae, af, ag, ah, ai i
	var aj i
	var ak j
	_, _, _ = ad, ag, ai
	N = 0
	O = m.G0
	d = O - 32
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, 0, 17904664, 1))) = b(N)
	P = *I(p.Add(a, k[29]))
	if 4294967293 < u(P+-1) {
		goto b
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = h
	Q = *I(p.Add(a, k[30]))
	C = Fn61424(m, Q, h, d+28, 17704384, 14870, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	c = Fn9626(m, d+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	D = Fn64572(m, T, 65536, l, l)
	a = m.M
	if D == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 2
g:
	U = *I(p.Add(a, u(c)))
	n = 0
	E = Fn64572(m, U, 2, n, n)
	a = m.M
	if E == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10031
h:
	e = 0
i:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 1))))
	if F == 47 {
		goto d
	}
	if F == 92 {
		goto d
	}
	e = e + -1
	goto i
b:
	m.G0 = d + 32
	return
a:
	return
d:
	o = 0
	if e != -5 {
		f = o
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[32]))), 0, 1))))
	if V != 112 {
		f = o
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[33]))), 0, 1))))
	if W != 108 {
		f = o
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[34]))), 0, 1))))
	if X == 95 {
		goto j
	}
	G = 0
k:
	f = G
c:
	if f == 0 {
		goto e
	}
	Y = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, Y, 512, q, q)
	a = m.M
	if r == q {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = f
	Z = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = Z
e:
	aa = *I(p.Add(a, u(c)))
	s = 0
	H = Fn64572(m, aa, 128, s, s)
	a = m.M
	if H == s {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 116
l:
	g = 31
m:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[35]))), 0, 1))))
	if K == 47 {
		goto f
	}
	if K == 92 {
		goto f
	}
	t = -1
	L = g + t
	if L != t {
		g = L
		goto m
	}
	w = t
n:
	ab = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ab, 64, x, x)
	a = m.M
	if y == x {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 30 - w
	*I(p.Add(a, u(y))) = w + 509020
o:
	ac = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, ac, 256, z, z)
	a = m.M
	if A == z {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 20
	*I(p.Add(a, u(A))) = 233797
p:
	*I(p.Add(a, u(d))) = C
	ad = Fn9627(m, c, 10031, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto q
	}
	ai = Fn9629(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	G = 305676
	goto k
q:
	af = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ag = Fn9629(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
f:
	w = g
	goto n
}
func Fn25879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, V, s, t, f, g, W, o, q, X, Y, h, Z, w, k, x i
	var c, aa, d, y, ab, z, A, B, ac, C, l, ad, D, ae, E, F i
	var r, af, ag, G, ah, H, ai, K, L, N, n, aj, b, O, ak, P i
	var Q, al, am, R, an, ao, ap, S, aq i
	var ar, as, at, T, au, av, aw, ax, U, ay j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != V {
		n = e
		goto a
	}
	s = e << 1
	t = 20
	if u(t) < u(s) {
		goto b
	}
	f = t
c:
	if u(f) <= u(e) {
		n = e
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	o = *I(p.Add(a, v(u(g))+4))
	q = f * 56
	if u(W-o) < u(q) {
		goto d
	}
	*I(p.Add(a, v(u(g))+4)) = o + q
	h = o
e:
	if h == 0 {
		goto f
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	if Z != 0 {
		goto g
	}
	N = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = f
	*I(p.Add(a, v(u(l0))+4)) = h
	n = N
a:
	*I(p.Add(a, v(u(l0))+8)) = n + 1
	aj = *I(p.Add(a, v(u(l0))+4))
	b = aj + n*56
	O = 24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1+O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+O)), 0, 4))) = ak
	P = 16
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8))) = av
	Q = 8
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+Q)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ax
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = am
	R = l1 + 36
	an = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = ao
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = U
	*J(p.Add(a, v(u(l1))+28)) = U
	ap = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(l1))+28)) = ap
	S = 52
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+S)), 0, 4))) = aq
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = ay
f:
	return
b:
	f = s
	goto c
d:
	X = Fn52150(m, g, q)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		h = X
		goto e
	}
	return
g:
	w = 0
	k = w
	x = w
i:
	c = h + k
	aa = *I(p.Add(a, v(u(l0))+4))
	d = aa + k
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ar
	y = 24
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = ab
	z = 16
	as = *J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = as
	A = 8
	at = *J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = at
	B = 40
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 4))) = ac
	C = 36
	l = d + C
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4))) = ad
	D = 32
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 4))) = ae
	E = 28
	F = c + E
	r = d + E
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = af
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = T
	ag = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(r))) = ag
	G = 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 4))) = ah
	H = 44
	au = *J(p.Add(a, base.MemoryEA(m, v(u(d+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8))) = au
	ai = *I(p.Add(a, u(l)))
	if ai == 0 {
		goto j
	}
	*I(p.Add(a, u(l))) = 0
j:
	K = x + 1
	L = *I(p.Add(a, v(u(l0))+8))
	if u(K) < u(L) {
		k = k + 56
		x = K
		goto i
	}
	N = L
	goto h
}
func Fn26126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, z, A, f, C, D, g, h, l, d, E, F, G, H i
	var e, J, K, L, N, O, P, Q, R, S, T, V, W, X, Y, Z i
	var aa, ab, ac, n, ad, ae, o, q, af, ag, ah, ai, aj, ak, r, al i
	var am, an, ao, ap, aq, s, ar, t, as, w i
	var at j
	_, _ = am, ao
	x = m.G0
	c = x - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	*I(p.Add(a, v(u(c))+24)) = 10282656
	*I(p.Add(a, v(u(c))+12)) = 10756840
	*I(p.Add(a, v(u(c))+16)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4)))
	*I(p.Add(a, v(u(c))+8)) = y
	z = *I(p.Add(a, v(u(l0))+860))
	*I(p.Add(a, v(u(c))+4)) = z
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6329, 1))) = b(A)
	f = l0 + 776
d:
	C = Fn23960(m, l0, c+28, c, 0, c+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	g = 0
	*B(p.Add(a, v(u(c))+20)) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[36]))) = c + 12
	l = *I(p.Add(a, v(u(c))+28))
	if l != 0 {
		goto f
	}
	o = c + 12
	q = 0
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[36]))) = af
	ag = *I(p.Add(a, u(c)))
	ah = Fn23975(m, l0, q, ag, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	aj = Fn23833(m, l0+6388, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	r = 0
	*B(p.Add(a, v(u(l0))+v(k[37]))) = b(r)
	w = r
h:
	m.G0 = c + 32
	return w
c:
	al = 0
	*B(p.Add(a, v(u(l0))+v(k[37]))) = b(al)
	am = Fn28317(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn28314(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn23920(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	Fn15023(m, f, s, s)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = 1
	Fn15023(m, f, t, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = t
	goto h
i:
	ad = *I(p.Add(a, v(u(l0))+v(k[36])))
	ae = *I(p.Add(a, v(u(c))+28))
	o = ad
	q = ae
	goto g
a:
	return 0
f:
	d = l
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if E != 0 {
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if F&1 != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(d))+120))
	H = *I(p.Add(a, v(u(d))+156))
	if G|H != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(d))+100))
	if e == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 332, 4)))
	if K == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1716, 4))) = 11
b:
	n = *I(p.Add(a, v(u(d))+4))
	if n != 0 {
		d = n
		goto j
	}
	goto i
k:
	L = *I(p.Add(a, v(u(d))+436))
	if L != 2 {
		goto b
	}
	N = i(*B(p.Add(a, v(u(d))+568)))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 21, 1))))
	if P&16 == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1808, 4)))
	at = j(*U(p.Add(a, v(u(l0))+1500)))
	R = Fn15027(m, f, Q, 7, at)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(c))+20)))
	if T != 1 {
		goto l
	}
	V = *I(p.Add(a, v(u(l0))+v(k[36])))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[36]))) = W
	Fn23962(m, l0, c+28, c+4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+28))
	Z = Fn23963(m, l0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	goto c
l:
	if R == 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+v(k[36])))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[36]))) = ac
	goto c
}
func Fn26544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, g, t, d, l, n, R, S, h, T, U, x, o, V, W, y i
	var X, Y, z, Z, aa, ab, ac, ad, A, ae, af, ag, c, C, e, ah i
	var f, ai, D, E, q, aj, r, ak, j, al, k, F, s, G, am, H i
	var an, J, ao, ap, K, L, N, O, P, w i
	_, _, _ = Z, ah, al
	Q = m.G0
	g = Q - 16
	m.G0 = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if n == l {
		o = l
		goto a
	}
	R = *I(p.Add(a, v(u(d))+32))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	h = l
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<2+i(u(h)>>6)&67108860)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+h&255<<2)), 0, 4)))
	if U == l1 {
		o = h
		goto a
	}
	x = h + 1
	if n != x {
		h = x
		goto e
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 364, 4)))
	z = (n - l) << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+z)), 0, 4))) = l1
	Z = Fn9897(m, d+32, g+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(g))+12))
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 109, 1))) = b(ac)
	ad = *I(p.Add(a, v(u(d))+364))
	A = ad + z
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 1024, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 97, 1))))
	if ag != 0 {
		w = 0
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	ah = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	f = e
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if -1 < e {
		goto j
	}
	D = ai
k:
	if f != D {
		goto d
	}
	E = 1
	if f < E {
		goto d
	}
	q = Fn52206(m, f<<3, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if q == 0 {
		w = E
		goto c
	}
	r = 0
	ak = *I(p.Add(a, v(u(c))+12))
	j = *I(p.Add(a, v(u(c))+4))
	al = base.B2i32(j < r)
	if j < r {
		goto l
	}
	k = j
m:
	if k == 0 {
		goto n
	}
	F = c + 8
	s = r
	G = k
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if j < r {
		goto p
	}
	H = F
q:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+s)), 0, 4))) = an
	J = G + -1
	if J != 0 {
		s = s + 4
		G = J
		goto o
	}
n:
	if -1 < j {
		goto r
	}
	ao = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ao)
	a = m.M
r:
	*I(p.Add(a, v(u(c))+16)) = f << 1
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = -1
	N = q + k<<2
	O = k
s:
	*I(p.Add(a, v(u(c))+12)) = O + 1
	P = N
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = A
	w = 0
c:
	m.G0 = g + 16
	return w
a:
	if o == n {
		goto f
	}
	V = *I(p.Add(a, v(u(d))+32))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	y = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<(uint(y)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	A = X + o&255<<(uint(y)%32)
	goto g
b:
	return 0
d:
	ap = *I(p.Add(a, v(u(c))+8))
	if e < 0 {
		goto u
	}
	K = c + 8
v:
	L = K + f<<2
	if e < 0 {
		N = L
		O = C
		goto s
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1
	P = L
	goto t
h:
	f = C
	goto i
j:
	D = 8
	goto k
l:
	k = ak
	goto m
p:
	H = am
	goto q
u:
	K = ap
	goto v
}
func Fn27176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, n, o, q, r, s, t, w, x, d, y, z, A, B, C, D i
	var e, E, F, G, f, H, J, K, L, N, O, P, Q, R, S, b i
	var T, U, g, V, W, X, Y, Z, aa, ab, ac, ad, h, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, j, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, l, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, c, o, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, k[38]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	e = m.T0[D].(func(*base.Module, i, i, i) i)(m, d, z, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if w < 0 {
		goto d
	}
	if -1 < e {
		goto b
	}
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = G
	*I(p.Add(a, u(l2))) = F
	f = *I(p.Add(a, k[38]))
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, f, J, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if -1 < P {
		goto b
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = S
	*I(p.Add(a, u(l1))) = R
b:
	h = *I(p.Add(a, k[38]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, h, af, ah)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if -1 < ak {
		goto c
	}
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = an
	*I(p.Add(a, u(l3))) = am
	j = *I(p.Add(a, k[38]))
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, j, ap, ar)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < au {
		goto c
	}
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ax
	*I(p.Add(a, u(l2))) = aw
	l = *I(p.Add(a, k[38]))
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, l, az, aB)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if -1 < aE {
		goto c
	}
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aH
	*I(p.Add(a, u(l1))) = aG
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if !(-1 < e) {
		T = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = T
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	U = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = U
	*I(p.Add(a, u(l1))) = b
	g = *I(p.Add(a, k[38]))
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, g, W, X)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if -1 < aa {
		goto b
	}
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ad
	*I(p.Add(a, u(l2))) = ac
	goto b
}
func Fn27210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, c, ad, ae, d, af, ag, e, D, E, ah, s, o, F, G, K i
	var ai, aj, ak, al, L, x, y, am, f, N, g, O, P, an, t, q i
	var Q, R, S, ao, ap, aq, ar, T, z, as, l, at, n, V, W, au i
	var w, r, X, Y, Z, av, aw, ax, ay, aa, A, ab, az, aA, aB, aC i
	var aD, C i
	var aE j
	ac = m.G0
	c = ac - 1280
	m.G0 = c
	ad = Fn27228(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		C = 1
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 8))) = 0
	base.MemoryFill(m, c+856, i(0), i(413))
	d = c + 876
	af = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(af)
	e = 0
c:
	D = d + e
	if e == 192 {
		goto d
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+7)), 0, 1))) = b(E)
	if E != 0 {
		e = e + 1
		goto c
	}
e:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	s = 0
	o = e + 8
f:
	F = d + o
	if s == 192 {
		goto g
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(G)
	K = 1
	if G != 0 {
		s = s + K
		o = o + K
		goto f
	}
h:
	aj = o + -5
	*H(p.Add(a, u(d))) = h(aj)
	ak = i(*H(p.Add(a, v(u(d))+2)))
	al = o - ak + -8
	*H(p.Add(a, v(u(d))+4)) = h(al)
	*I(p.Add(a, v(u(c))+1276)) = 202
	*I(p.Add(a, v(u(c))+1272)) = 516717
	L = 0
	*I(p.Add(a, v(u(c))+872)) = L
	*J(p.Add(a, v(u(c))+856)) = 4294967306
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+864)) = x
	y = l1 + 4
	if x == L {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 864
i:
	am = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = am + 1
	*I(p.Add(a, v(u(c))+868)) = y
	*I(p.Add(a, v(u(l1))+4)) = c + 856
	*J(p.Add(a, v(u(c))+848)) = 0
	base.MemoryFill(m, c+432, i(0), i(413))
	f = c + 452
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(N)
	g = N
j:
	O = f + g
	if g == 192 {
		goto k
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(P)
	if P != 0 {
		g = g + 1
		goto j
	}
l:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	t = 0
	q = g + 8
m:
	Q = f + q
	if t == 192 {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	S = 1
	if R != 0 {
		t = t + S
		q = q + S
		goto m
	}
o:
	ap = q + -5
	*H(p.Add(a, u(f))) = h(ap)
	aq = i(*H(p.Add(a, v(u(f))+2)))
	ar = q - aq + -8
	*H(p.Add(a, v(u(f))+4)) = h(ar)
	*I(p.Add(a, v(u(c))+852)) = 207
	*I(p.Add(a, v(u(c))+848)) = 516717
	T = 0
	*I(p.Add(a, v(u(c))+448)) = T
	*J(p.Add(a, v(u(c))+432)) = 0
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+440)) = z
	if z == T {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = c + 440
p:
	as = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = as + 1
	*I(p.Add(a, v(u(c))+444)) = y
	*I(p.Add(a, v(u(l1))+4)) = c + 432
	*J(p.Add(a, v(u(c))+424)) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	l = c + 28
	at = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(at)
	n = 0
q:
	V = l + n
	if n == 192 {
		goto r
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V+7)), 0, 1))) = b(W)
	if W != 0 {
		n = n + 1
		goto q
	}
s:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	w = 0
	r = n + 8
t:
	X = l + r
	if w == 192 {
		goto u
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[21]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(Y)
	Z = 1
	if Y != 0 {
		w = w + Z
		r = r + Z
		goto t
	}
v:
	aw = r + -5
	*H(p.Add(a, u(l))) = h(aw)
	ax = i(*H(p.Add(a, v(u(l))+2)))
	ay = r - ax + -8
	*H(p.Add(a, v(u(l))+4)) = h(ay)
	*I(p.Add(a, v(u(c))+428)) = 213
	*I(p.Add(a, v(u(c))+424)) = 516717
	aa = 0
	*I(p.Add(a, v(u(c))+24)) = aa
	*J(p.Add(a, v(u(c))+8)) = 4294967296
	A = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+16)) = A
	if A == aa {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = c + 16
w:
	ab = 1
	az = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = az + ab
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(l1))+4)) = c + 8
	aE = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aA = Fn15020(m, l0+776, l1, aE)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		C = ab
		goto b
	}
	aC = Fn15141(m, l0, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = aC
b:
	m.G0 = c + 1280
	return C
a:
	return 0
d:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+7)), 0, 1))) = b(ah)
	goto e
g:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ai)
	goto h
k:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(an)
	goto l
n:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ao)
	goto o
r:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V+7)), 0, 1))) = b(au)
	goto s
u:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(av)
	goto v
}
func Fn28093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, B, W, X, C, Y, Z, o, q, b, r, d, aa, g, D, s i
	var E, F, ab, ac, G, ad, ae, af, ag, K, ah, ai, t, L, N, aj i
	var h, ak, al, O, P, am, an, Q, R, ao, ap, S, aq, k, l, f i
	var w, ar, as, at, x, y, au, e, c, av, T, z, n, U, aw, ax i
	var ay, az, aA, V, aB, aC j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if A != 0 {
		goto d
	}
	B = 0
	x = B
	y = B
e:
	if l7 == 0 {
		e = x
		c = y
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = au | 1
	e = x
	c = y
a:
	if u(e) <= u(c) {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	V = base.I64_rotl(j(-2), base.I64_extend_i32_u(l1))
	T = e - c
	z = av + c*24
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*J(p.Add(a, v(u(n))+64)) = aB & V
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 8)))
	*J(p.Add(a, v(u(n))+80)) = aC & V
	U = T + -1
	if U != 0 {
		T = U
		z = z + 24
		goto g
	}
f:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ax = *I(p.Add(a, v(u(l0))+12))
	return aw - ax
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 15 < u(W) {
		e = A
		c = 0
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, v(u(l0))+12))
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	o = 0
	q = C
	b = X + C*24
	r = Y
	d = Z
h:
	if q == 0 {
		goto i
	}
	aa = *I(p.Add(a, v(u(l0))+52))
	g = 12
	D = q
	s = aa
	E = 0
j:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+g+4)), 0, 2))))
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 2))))
	if F != ab {
		t = D
		L = s
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ac+F<<2+-4)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 164, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+52))
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+g)), 0, 2))))
	if af == ah {
		k = b
		l = r
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	t = ai
	L = K
k:
	N = E + 1
	if u(N) < u(t) {
		g = g + 24
		D = t
		s = L
		E = N
		goto j
	}
i:
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))))
	h = r + aj
	if u(h) < 3073 {
		goto l
	}
	ak = *I(p.Add(a, v(u(l2))+12))
	e = ak
	c = o
	goto a
b:
	f = o + 1
	w = *I(p.Add(a, v(u(l2))+12))
	if u(w) <= u(f) {
		x = w
		y = f
		goto e
	}
	ar = *I(p.Add(a, v(u(l0))+16))
	if 15 < u(ar) {
		e = w
		c = f
		goto a
	}
	as = *I(p.Add(a, v(u(l2))+52))
	at = *I(p.Add(a, v(u(l0))+12))
	o = f
	q = at
	b = k
	r = l
	d = as + f*24
	goto h
c:
	return 0
l:
	if l7 == 0 {
		k = b
		l = h
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+4))
	if al&1 != 0 {
		k = b
		l = h
		goto b
	}
	ay = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ay
	O = 15
	az = *J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+O)), 0, 8))) = az
	P = 8
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8))) = aA
	am = *I(p.Add(a, v(u(l0))+16))
	Fn28092(m, l4, l5, l3, l0, l1, am, l6, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	R = Q + 1
	*I(p.Add(a, v(u(l0))+16)) = R
	ao = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = ao + -1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	S = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+Q<<(uint(S)%32))), 0, 4))) = -1082130432
	aq = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+R<<(uint(S)%32)+-4)), 0, 4))) = 0
	k = b + 24
	l = h
	goto b
}
func Fn28802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, f, k, l, n, o, w, q, x, y, z, A, C, E, F i
	var G, H, g, r, K, L, N, O, P, Q, R, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, h, s, ai, aj, ak, al i
	var am, an, e i
	var ao, ap j
	var aq d
	t = m.G0
	c = t - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 15060140
	*I(p.Add(a, v(u(l2))+4)) = 0
	f = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	switch k {
	case 0, 1:
		goto c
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
	case 7, 8:
		goto i
	case 9:
		goto j
	default:
		e = f
	}
a:
	m.G0 = c + 16
	return e
j:
	ac = Fn9813(m, l2, 15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		e = f
		goto a
	}
	ae = i(*S(p.Add(a, v(u(l0))+16)))
	af = Fn9813(m, l2, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		e = f
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+12))
	h = ah
k:
	if u(h) < 128 {
		goto l
	}
	s = -128
m:
	ai = Fn9813(m, l2, h&127|s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		e = f
		goto a
	}
	if 127 < u(h) {
		h = i(u(h) >> 7)
		goto k
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+12))
	am = Fn28764(m, l2, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = am
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9755492
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(base.B2i32(k == 7))
	aa = Fn28785(m, c, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = aa
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9755556
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	Y = Fn28785(m, c, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	*I(p.Add(a, u(c))) = 10035608
	aq = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aq
	W = Fn28785(m, c, l1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = W
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	*I(p.Add(a, u(c))) = 9823668
	ap = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	U = Fn28785(m, c, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = U
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	*I(p.Add(a, u(c))) = 9971128
	ao = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ao
	R = Fn28785(m, c, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	e = R
	goto a
d:
	F = Fn9813(m, l2, 12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		e = f
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+12))
	g = H
n:
	if u(g) < 128 {
		goto o
	}
	r = -128
p:
	K = Fn9813(m, l2, g&127|r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		e = f
		goto a
	}
	if 127 < u(g) {
		g = i(u(g) >> 7)
		goto n
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+12))
	P = Fn28764(m, l2, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P
	goto a
c:
	l = 1
	if k != 0 {
		goto q
	}
	n = l
r:
	if k != 0 {
		goto s
	}
	o = 0
t:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if w != 0 {
		goto u
	}
	q = o
v:
	x = Fn9813(m, l2, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		e = l
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+12))
	C = Fn28764(m, l2, z, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = C
	goto a
q:
	n = 3
	goto r
s:
	o = 2
	goto t
u:
	q = n
	goto v
b:
	return 0
o:
	r = 0
	goto p
l:
	s = 0
	goto m
}
func Fn31124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bw, c, e, bx, o, af, ag, f, ah, by, bz, bA, bB, T, ai, aj i
	var q, bC, bD, ak, r, al, bE, s, h, k, am, an, ao, t, K, ap i
	var bF, U, aq, L, bG, bH, bI, ar, N, as, at, V, au, av, bJ, aw i
	var w, ax, bK, x, l, n, ay, az, aA, y, O, aB, bL, W, aC, P i
	var bM, bN, bO, aD, Q, aE, aF, X, aG, aH, Y, aI, aJ, aK, Z, aL i
	var bP, z, aM, bQ, A, bR, aN, bS, aO, aP, bT, aa, aQ, aR, aS, aT i
	var aU, C, aV, aW, aX, aY, aZ, a0, G, bU, a1, a2, a3, a4, bV, bW i
	var ab, bX, bY, ac, bZ, b0, b1, ad, R, a5, a6, a7, a8, E, a9, g i
	var H, ba, b2, S, b3, bb, bc, bd, b4, be, bf, b5, bg, bh, b6, F i
	var ae i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm j
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, bi, cz, cA, bj, cB, cC, bk, cD, cE, bl, cF, cG, bm, cH d
	var cI, bn, bo, cJ, bp, bq, cK, br, cL, cM, bs, bt, cN, bu, cO, bv d
	_, _, _, _ = bU, b3, b4, b5
	bw = m.G0
	c = bw - 512
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = l5
	e = Fn31125(m, c+248, l0, l1, l3, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 1))))
	if o == 100 {
		F = l5
		goto d
	}
	af = 16
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = b7
	*I(p.Add(a, u(c))) = 10841320
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b8
	ag = 24
	base.MemoryCopy(m, c+ag, l2+ag, i(224))
	f = e + 200
	switch o + -105 {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		goto s
	default:
	}
	switch o + -115 {
	case 0:
		goto t
	case 1:
		goto f
	default:
	}
r:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 201, 1))))
	if o != 99 {
		goto u
	}
	if aL&1 != 0 {
		goto v
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if bP == 0 {
		goto g
	}
	z = e + 32
	aM = 0
	bQ = m.G0
	A = bQ - 16
	m.G0 = A
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aN = *I(p.Add(a, v(u(f))+36))
	if bR*aN != -1 {
		aa = aM
		goto k
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bS != 2 {
		aa = aM
		goto k
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8)))
	if aN == 1 {
		goto w
	}
	aO = l0
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	bm = base.F64_sub(cF, cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 8)))
	bn = base.F64_sub(cH, cI)
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_add(base.F64_mul(bm, bm), base.F64_mul(bn, bn))
	*J(p.Add(a, u(A))) = 0
	bT = Fn29370(m, A+8, A)
	a = m.M
	aa = bT
k:
	m.G0 = A + 16
	if aa != 0 {
		goto y
	}
	aQ = e + 8
	aR = Fn30922(m, z)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 5
	aS = 16
	aT = 24
	aU = z + aR*aT
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aS)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ci
	C = z + aR*56
	aV = 72
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(C+aV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(C+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aV)), 0, 8))) = ck
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(C+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cn
	co = *J(p.Add(a, base.MemoryEA(m, v(u(C+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = co
	aW = 1
	aX = *I(p.Add(a, v(u(f))+36))
	aY = Fn31160(m, aQ)
	a = m.M
	aZ = Fn31146(m, aQ)
	a = m.M
	if aX == aW {
		goto z
	}
	a0 = aZ
A:
	G = aX * a0
	bU = base.B2i32(G == 1)
	if G == 1 {
		goto B
	}
	a1 = aW
C:
	if G != 0 {
		goto D
	}
	a2 = 4
E:
	*I(p.Add(a, v(u(c))+144)) = a2
	if G == 1 {
		goto F
	}
	a3 = 2
G:
	if G != 0 {
		goto H
	}
	a4 = 4
I:
	*I(p.Add(a, v(u(c))+40)) = a4
	if aY != 0 {
		goto J
	}
	bV = Fn30903(m, l0)
	a = m.M
	ab = bV
K:
	bo = *D(p.Add(a, v(u(c))+8))
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	bp = base.F64_sub(bo, cJ)
	bq = *D(p.Add(a, v(u(c))+16))
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	br = base.F64_sub(bq, cK)
	*D(p.Add(a, v(u(c))+88)) = base.F64_add(base.F64_mul(bp, bp), base.F64_mul(br, br))
	if aZ != 0 {
		goto L
	}
	bX = Fn31163(m, l1)
	a = m.M
	cL = *D(p.Add(a, v(u(c))+16))
	cM = *D(p.Add(a, v(u(c))+8))
	ac = bX
	bs = cM
	bt = cL
M:
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	bu = base.F64_sub(bs, cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	bv = base.F64_sub(bt, cO)
	*D(p.Add(a, v(u(c))+192)) = base.F64_add(base.F64_mul(bu, bu), base.F64_mul(bv, bv))
a:
	Fn31137(m, l5, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	F = l5
d:
	m.G0 = c + 512
	return F
e:
	return 0
f:
	Fn31132(m, l0, l1, c, e+32, f, e+8, l3)
	a = m.M
	goto a
q:
	Y = e + 32
	aI = 2
	*I(p.Add(a, v(u(c))+24)) = aI
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = b9
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	*J(p.Add(a, v(u(c))+8)) = ca
	ae = 104
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = cc
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ce
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cg
	aJ = c + 40
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	Z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK != Z)*ae)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK == Z)*ae)), 0, 4))) = aI
	goto a
s:
	q = e + 32
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if bC != 1 {
		goto N
	}
	bD = m.G0
	ak = 16
	r = bD - ak
	m.G0 = r
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	bi = base.F64_sub(cx, cy)
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	bj = base.F64_sub(cz, cA)
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_add(base.F64_mul(bi, bi), base.F64_mul(bj, bj))
	*J(p.Add(a, u(r))) = 0
	bE = Fn29370(m, r+8, r)
	a = m.M
	m.G0 = r + ak
	if bE != 0 {
		goto f
	}
	s = e + 8
	Fn31144(m, c, 4, q, f)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	k = Fn31145(m, s)
	a = m.M
	if h != 0-k {
		goto O
	}
	am = c + 40
	an = -1
	ao = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k == an)*ao)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k != an)*ao)), 0, 4))) = 1
b:
	goto a
t:
	ah = e + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if by != -1 {
		goto P
	}
	bz = Fn31142(m, ah)
	a = m.M
	T = base.B2i32(bz == -1)
Q:
	if T != 0 {
		goto R
	}
	ai = 1
S:
	*I(p.Add(a, v(u(c))+144)) = ai
	if T != 0 {
		goto T
	}
	aj = 2
U:
	*I(p.Add(a, v(u(c))+40)) = aj
V:
	Fn31144(m, c, 7, e+32, f)
	a = m.M
	goto a
P:
	bA = *I(p.Add(a, v(u(f))+4))
	if bA != -1 {
		goto V
	}
	bB = Fn31143(m, ah)
	a = m.M
	T = base.B2i32(bB == 1)
	goto Q
R:
	ai = 2
	goto S
T:
	aj = 1
	goto U
N:
	bJ = m.G0
	aw = 16
	w = bJ - aw
	m.G0 = w
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	bk = base.F64_sub(cB, cC)
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	bl = base.F64_sub(cD, cE)
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.F64_add(base.F64_mul(bk, bk), base.F64_mul(bl, bl))
	*J(p.Add(a, u(w))) = 0
	bK = Fn29370(m, w+8, w)
	a = m.M
	m.G0 = w + aw
	if bK != 0 {
		goto f
	}
	x = e + 20
	Fn31144(m, c, 4, q, f)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	n = Fn31150(m, x)
	a = m.M
	if l != 0-n {
		goto W
	}
	ay = c + 40
	az = -1
	aA = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n != az)*aA)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n == az)*aA)), 0, 4))) = 1
c:
	goto a
O:
	t = Fn31146(m, s)
	a = m.M
	K = Fn31147(m, s)
	a = m.M
	if k&h != -1 {
		goto X
	}
	if t == 1 {
		ap = 2
		*I(p.Add(a, v(u(c))+144)) = ap
		*I(p.Add(a, v(u(c))+40)) = ap
		bF = 1
		*B(p.Add(a, v(u(c))+28)) = b(bF)
		goto b
	}
X:
	if h != 1 {
		goto h
	}
	if k != 1 {
		goto h
	}
	if t != -1 {
		goto h
	}
	U = 1
	*I(p.Add(a, v(u(c))+40)) = U
	*B(p.Add(a, v(u(c))+28)) = b(U)
	if K == -1 {
		goto Y
	}
	aq = 3
Z:
	*I(p.Add(a, v(u(c))+144)) = aq
	goto b
h:
	if h != k {
		goto l
	}
	if h != t {
		goto l
	}
	L = base.B2i32(t == 1) ^ base.B2i32(K == 0)
	if K*h != -1 {
		N = L
		goto m
	}
	bG = Fn31142(m, s)
	a = m.M
	bH = Fn31148(m, s)
	a = m.M
	if bG*bH != 1 {
		N = L
		goto m
	}
	bI = Fn31143(m, s)
	a = m.M
	if bI*K == -1 {
		goto aa
	}
	ar = L
ab:
	N = ar
m:
	as = c + 40
	at = 104
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(as+N*at)), 0, 4))) = V
	*B(p.Add(a, v(u(c))+28)) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(as+(N^V)*at)), 0, 4))) = 2
	goto b
Y:
	aq = U
	goto Z
l:
	if k != 0 {
		goto ac
	}
	if h != t {
		goto ad
	}
	Fn31149(m, l0, l1, l3, 1, 2, c)
	a = m.M
	goto b
aa:
	ar = L ^ 1
	goto ab
ac:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto b
ad:
	*I(p.Add(a, v(u(c))+144)) = 3
	au = 1
	if t == au {
		goto ae
	}
	av = au
af:
	*I(p.Add(a, v(u(c))+40)) = av
	goto b
ae:
	av = 2
	goto af
W:
	y = Fn31151(m, x)
	a = m.M
	O = Fn31152(m, x)
	a = m.M
	if n&l != -1 {
		goto ag
	}
	if y == 1 {
		aB = 2
		*I(p.Add(a, v(u(c))+144)) = aB
		*I(p.Add(a, v(u(c))+40)) = aB
		bL = 1
		*B(p.Add(a, v(u(c))+28)) = b(bL)
		goto c
	}
ag:
	if l != 1 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if y != -1 {
		goto i
	}
	W = 1
	*I(p.Add(a, v(u(c))+144)) = W
	*B(p.Add(a, v(u(c))+28)) = b(W)
	if O == -1 {
		goto ah
	}
	aC = 3
ai:
	*I(p.Add(a, v(u(c))+40)) = aC
	goto c
i:
	if l != n {
		goto n
	}
	if l != y {
		goto n
	}
	P = base.B2i32(y == 1) ^ base.B2i32(O != 0)
	if O*l != -1 {
		Q = P
		goto o
	}
	bM = Fn31153(m, x)
	a = m.M
	bN = Fn31154(m, x)
	a = m.M
	if bM*bN != 1 {
		Q = P
		goto o
	}
	bO = Fn31155(m, x)
	a = m.M
	if bO*O == -1 {
		goto aj
	}
	aD = P
ak:
	Q = aD
o:
	aE = c + 40
	aF = 104
	X = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+Q*aF)), 0, 4))) = X
	*B(p.Add(a, v(u(c))+28)) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+(Q^X)*aF)), 0, 4))) = 2
	goto c
ah:
	aC = W
	goto ai
n:
	if n != 0 {
		goto al
	}
	if l != y {
		goto am
	}
	Fn31156(m, l1, l0, l3, 1, 2, c)
	a = m.M
	goto c
aj:
	aD = P ^ 1
	goto ak
al:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto c
am:
	*I(p.Add(a, v(u(c))+40)) = 3
	aG = 1
	if y == aG {
		goto an
	}
	aH = aG
ao:
	*I(p.Add(a, v(u(c))+144)) = aH
	goto c
an:
	aH = 2
	goto ao
g:
	ad = e + 32
	R = e + 8
	a5 = Fn30922(m, ad)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 6
	a6 = 16
	a7 = 24
	a8 = ad + a5*a7
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a6)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = cq
	E = ad + a5*56
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cr
	a9 = 72
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(E+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a9)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(E+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(E+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	g = Fn31159(m, R)
	a = m.M
	H = Fn31160(m, R)
	a = m.M
	ba = Fn31145(m, R)
	a = m.M
	if H != ba {
		goto p
	}
	b2 = Fn31166(m, R)
	a = m.M
	if b2*g != -1 {
		goto ap
	}
	S = 1
	b3 = base.B2i32(g == S)
	if g == S {
		goto aq
	}
	bb = S
ar:
	*I(p.Add(a, v(u(c))+144)) = bb
	if g == S {
		goto as
	}
	bc = 2
at:
	*I(p.Add(a, v(u(c))+40)) = bc
j:
	if o != 99 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 5
	goto a
y:
	b1 = i(*B(p.Add(a, v(u(e))+201)))
	if b1 != 0 {
		F = l5
		goto d
	}
	goto g
u:
	if o != 101 {
		F = l5
		goto d
	}
	if aL&1 == 0 {
		goto g
	}
	F = l5
	goto d
v:
	Fn31135(m, l0, l1, c, c+508, e, e+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	b0 = *I(p.Add(a, v(u(c))+508))
	F = b0
	goto d
w:
	aO = l1
	goto x
z:
	a0 = aY
	goto A
B:
	a1 = 2
	goto C
D:
	a2 = a1
	goto E
F:
	a3 = 1
	goto G
H:
	a4 = a3
	goto I
J:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = bW
	goto K
L:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = bY
	bs = bo
	bt = bq
	goto M
p:
	if ba*H == -1 {
		goto au
	}
	b4 = base.B2i32(g == -1)
	if g == -1 {
		goto av
	}
	be = 2
aw:
	*I(p.Add(a, v(u(c))+144)) = be
	if g == -1 {
		goto ax
	}
	bf = 1
ay:
	*I(p.Add(a, v(u(c))+40)) = bf
	goto j
ap:
	if g != 0 {
		goto p
	}
	bd = 2
	Fn31149(m, l0, l1, l3, bd, bd, c)
	a = m.M
	goto j
aq:
	bb = 2
	goto ar
as:
	bc = 1
	goto at
au:
	b5 = base.B2i32(H == -1)
	if H == -1 {
		goto az
	}
	bg = 2
aA:
	*I(p.Add(a, v(u(c))+144)) = bg
	if H == -1 {
		goto aB
	}
	bh = 1
aC:
	*I(p.Add(a, v(u(c))+40)) = bh
	goto j
av:
	be = 1
	goto aw
ax:
	bf = 2
	goto ay
az:
	bg = 1
	goto aA
aB:
	bh = 2
	goto aC
}
func Fn31216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bw, c, e, bx, o, af, ag, f, ah, by, bz, bA, bB, T, ai, aj i
	var q, bC, bD, ak, r, al, bE, s, h, k, am, an, ao, t, K, ap i
	var bF, U, aq, L, bG, bH, bI, ar, N, as, at, V, au, av, bJ, aw i
	var w, ax, bK, x, l, n, ay, az, aA, y, O, aB, bL, W, aC, P i
	var bM, bN, bO, aD, Q, aE, aF, X, aG, aH, Y, aI, aJ, aK, Z, aL i
	var bP, z, aM, bQ, A, bR, aN, bS, aO, aP, bT, aa, aQ, aR, aS, aT i
	var aU, C, aV, aW, aX, aY, aZ, a0, G, bU, a1, a2, a3, a4, bV, bW i
	var ab, bX, bY, ac, bZ, b0, b1, ad, R, a5, a6, a7, a8, E, a9, g i
	var H, ba, b2, S, b3, bb, bc, bd, b4, be, bf, b5, bg, bh, b6, F i
	var ae i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm j
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, bi, cz, cA, bj, cB, cC, bk, cD, cE, bl, cF, cG, bm, cH d
	var cI, bn, bo, cJ, bp, bq, cK, br, cL, cM, bs, bt, cN, bu, cO, bv d
	_, _, _, _ = bU, b3, b4, b5
	bw = m.G0
	c = bw - 512
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = l5
	e = Fn31217(m, c+248, l0, l1, l3, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 1))))
	if o == 100 {
		F = l5
		goto d
	}
	af = 16
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = b7
	*I(p.Add(a, u(c))) = 10841320
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b8
	ag = 24
	base.MemoryCopy(m, c+ag, l2+ag, i(224))
	f = e + 200
	switch o + -105 {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		goto s
	default:
	}
	switch o + -115 {
	case 0:
		goto t
	case 1:
		goto f
	default:
	}
r:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 201, 1))))
	if o != 99 {
		goto u
	}
	if aL&1 != 0 {
		goto v
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if bP == 0 {
		goto g
	}
	z = e + 32
	aM = 0
	bQ = m.G0
	A = bQ - 16
	m.G0 = A
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aN = *I(p.Add(a, v(u(f))+36))
	if bR*aN != -1 {
		aa = aM
		goto k
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bS != 2 {
		aa = aM
		goto k
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8)))
	if aN == 1 {
		goto w
	}
	aO = l0
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	bm = base.F64_sub(cF, cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 8)))
	bn = base.F64_sub(cH, cI)
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_add(base.F64_mul(bm, bm), base.F64_mul(bn, bn))
	*J(p.Add(a, u(A))) = 0
	bT = Fn29370(m, A+8, A)
	a = m.M
	aa = bT
k:
	m.G0 = A + 16
	if aa != 0 {
		goto y
	}
	aQ = e + 8
	aR = Fn30922(m, z)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 5
	aS = 16
	aT = 24
	aU = z + aR*aT
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aS)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ci
	C = z + aR*56
	aV = 72
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(C+aV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(C+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aV)), 0, 8))) = ck
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(C+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cn
	co = *J(p.Add(a, base.MemoryEA(m, v(u(C+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = co
	aW = 1
	aX = *I(p.Add(a, v(u(f))+36))
	aY = Fn31237(m, aQ)
	a = m.M
	aZ = Fn31230(m, aQ)
	a = m.M
	if aX == aW {
		goto z
	}
	a0 = aZ
A:
	G = aX * a0
	bU = base.B2i32(G == 1)
	if G == 1 {
		goto B
	}
	a1 = aW
C:
	if G != 0 {
		goto D
	}
	a2 = 4
E:
	*I(p.Add(a, v(u(c))+144)) = a2
	if G == 1 {
		goto F
	}
	a3 = 2
G:
	if G != 0 {
		goto H
	}
	a4 = 4
I:
	*I(p.Add(a, v(u(c))+40)) = a4
	if aY != 0 {
		goto J
	}
	bV = Fn30903(m, l0)
	a = m.M
	ab = bV
K:
	bo = *D(p.Add(a, v(u(c))+8))
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	bp = base.F64_sub(bo, cJ)
	bq = *D(p.Add(a, v(u(c))+16))
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	br = base.F64_sub(bq, cK)
	*D(p.Add(a, v(u(c))+88)) = base.F64_add(base.F64_mul(bp, bp), base.F64_mul(br, br))
	if aZ != 0 {
		goto L
	}
	bX = Fn30903(m, l1)
	a = m.M
	cL = *D(p.Add(a, v(u(c))+16))
	cM = *D(p.Add(a, v(u(c))+8))
	ac = bX
	bs = cM
	bt = cL
M:
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	bu = base.F64_sub(bs, cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	bv = base.F64_sub(bt, cO)
	*D(p.Add(a, v(u(c))+192)) = base.F64_add(base.F64_mul(bu, bu), base.F64_mul(bv, bv))
a:
	Fn31137(m, l5, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	F = l5
d:
	m.G0 = c + 512
	return F
e:
	return 0
f:
	Fn31221(m, l0, l1, c, e+32, f, e+8, l3)
	a = m.M
	goto a
q:
	Y = e + 32
	aI = 2
	*I(p.Add(a, v(u(c))+24)) = aI
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = b9
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	*J(p.Add(a, v(u(c))+8)) = ca
	ae = 104
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = cc
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ce
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cg
	aJ = c + 40
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	Z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK != Z)*ae)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK == Z)*ae)), 0, 4))) = aI
	goto a
s:
	q = e + 32
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if bC != 1 {
		goto N
	}
	bD = m.G0
	ak = 16
	r = bD - ak
	m.G0 = r
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	bi = base.F64_sub(cx, cy)
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	bj = base.F64_sub(cz, cA)
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_add(base.F64_mul(bi, bi), base.F64_mul(bj, bj))
	*J(p.Add(a, u(r))) = 0
	bE = Fn29370(m, r+8, r)
	a = m.M
	m.G0 = r + ak
	if bE != 0 {
		goto f
	}
	s = e + 8
	Fn31144(m, c, 4, q, f)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	k = Fn31229(m, s)
	a = m.M
	if h != 0-k {
		goto O
	}
	am = c + 40
	an = -1
	ao = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k == an)*ao)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k != an)*ao)), 0, 4))) = 1
b:
	goto a
t:
	ah = e + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if by != -1 {
		goto P
	}
	bz = Fn31227(m, ah)
	a = m.M
	T = base.B2i32(bz == -1)
Q:
	if T != 0 {
		goto R
	}
	ai = 1
S:
	*I(p.Add(a, v(u(c))+144)) = ai
	if T != 0 {
		goto T
	}
	aj = 2
U:
	*I(p.Add(a, v(u(c))+40)) = aj
V:
	Fn31144(m, c, 7, e+32, f)
	a = m.M
	goto a
P:
	bA = *I(p.Add(a, v(u(f))+4))
	if bA != -1 {
		goto V
	}
	bB = Fn31228(m, ah)
	a = m.M
	T = base.B2i32(bB == 1)
	goto Q
R:
	ai = 2
	goto S
T:
	aj = 1
	goto U
N:
	bJ = m.G0
	aw = 16
	w = bJ - aw
	m.G0 = w
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	bk = base.F64_sub(cB, cC)
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	bl = base.F64_sub(cD, cE)
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.F64_add(base.F64_mul(bk, bk), base.F64_mul(bl, bl))
	*J(p.Add(a, u(w))) = 0
	bK = Fn29370(m, w+8, w)
	a = m.M
	m.G0 = w + aw
	if bK != 0 {
		goto f
	}
	x = e + 20
	Fn31144(m, c, 4, q, f)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	n = Fn31229(m, x)
	a = m.M
	if l != 0-n {
		goto W
	}
	ay = c + 40
	az = -1
	aA = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n != az)*aA)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n == az)*aA)), 0, 4))) = 1
c:
	goto a
O:
	t = Fn31230(m, s)
	a = m.M
	K = Fn31231(m, s)
	a = m.M
	if k&h != -1 {
		goto X
	}
	if t == 1 {
		ap = 2
		*I(p.Add(a, v(u(c))+144)) = ap
		*I(p.Add(a, v(u(c))+40)) = ap
		bF = 1
		*B(p.Add(a, v(u(c))+28)) = b(bF)
		goto b
	}
X:
	if h != 1 {
		goto h
	}
	if k != 1 {
		goto h
	}
	if t != -1 {
		goto h
	}
	U = 1
	*I(p.Add(a, v(u(c))+40)) = U
	*B(p.Add(a, v(u(c))+28)) = b(U)
	if K == -1 {
		goto Y
	}
	aq = 3
Z:
	*I(p.Add(a, v(u(c))+144)) = aq
	goto b
h:
	if h != k {
		goto l
	}
	if h != t {
		goto l
	}
	L = base.B2i32(t == 1) ^ base.B2i32(K == 0)
	if K*h != -1 {
		N = L
		goto m
	}
	bG = Fn31227(m, s)
	a = m.M
	bH = Fn31232(m, s)
	a = m.M
	if bG*bH != 1 {
		N = L
		goto m
	}
	bI = Fn31228(m, s)
	a = m.M
	if bI*K == -1 {
		goto aa
	}
	ar = L
ab:
	N = ar
m:
	as = c + 40
	at = 104
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(as+N*at)), 0, 4))) = V
	*B(p.Add(a, v(u(c))+28)) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(as+(N^V)*at)), 0, 4))) = 2
	goto b
Y:
	aq = U
	goto Z
l:
	if k != 0 {
		goto ac
	}
	if h != t {
		goto ad
	}
	Fn31233(m, l0, l1, l3, 1, 2, c)
	a = m.M
	goto b
aa:
	ar = L ^ 1
	goto ab
ac:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto b
ad:
	*I(p.Add(a, v(u(c))+144)) = 3
	au = 1
	if t == au {
		goto ae
	}
	av = au
af:
	*I(p.Add(a, v(u(c))+40)) = av
	goto b
ae:
	av = 2
	goto af
W:
	y = Fn31230(m, x)
	a = m.M
	O = Fn31231(m, x)
	a = m.M
	if n&l != -1 {
		goto ag
	}
	if y == 1 {
		aB = 2
		*I(p.Add(a, v(u(c))+144)) = aB
		*I(p.Add(a, v(u(c))+40)) = aB
		bL = 1
		*B(p.Add(a, v(u(c))+28)) = b(bL)
		goto c
	}
ag:
	if l != 1 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if y != -1 {
		goto i
	}
	W = 1
	*I(p.Add(a, v(u(c))+144)) = W
	*B(p.Add(a, v(u(c))+28)) = b(W)
	if O == -1 {
		goto ah
	}
	aC = 3
ai:
	*I(p.Add(a, v(u(c))+40)) = aC
	goto c
i:
	if l != n {
		goto n
	}
	if l != y {
		goto n
	}
	P = base.B2i32(y == 1) ^ base.B2i32(O != 0)
	if O*l != -1 {
		Q = P
		goto o
	}
	bM = Fn31227(m, x)
	a = m.M
	bN = Fn31232(m, x)
	a = m.M
	if bM*bN != 1 {
		Q = P
		goto o
	}
	bO = Fn31228(m, x)
	a = m.M
	if bO*O == -1 {
		goto aj
	}
	aD = P
ak:
	Q = aD
o:
	aE = c + 40
	aF = 104
	X = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+Q*aF)), 0, 4))) = X
	*B(p.Add(a, v(u(c))+28)) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+(Q^X)*aF)), 0, 4))) = 2
	goto c
ah:
	aC = W
	goto ai
n:
	if n != 0 {
		goto al
	}
	if l != y {
		goto am
	}
	Fn31234(m, l1, l0, l3, 1, 2, c)
	a = m.M
	goto c
aj:
	aD = P ^ 1
	goto ak
al:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto c
am:
	*I(p.Add(a, v(u(c))+40)) = 3
	aG = 1
	if y == aG {
		goto an
	}
	aH = aG
ao:
	*I(p.Add(a, v(u(c))+144)) = aH
	goto c
an:
	aH = 2
	goto ao
g:
	ad = e + 32
	R = e + 8
	a5 = Fn30922(m, ad)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 6
	a6 = 16
	a7 = 24
	a8 = ad + a5*a7
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a6)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = cq
	E = ad + a5*56
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cr
	a9 = 72
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(E+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a9)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(E+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(E+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	g = Fn31236(m, R)
	a = m.M
	H = Fn31237(m, R)
	a = m.M
	ba = Fn31229(m, R)
	a = m.M
	if H != ba {
		goto p
	}
	b2 = Fn31240(m, R)
	a = m.M
	if b2*g != -1 {
		goto ap
	}
	S = 1
	b3 = base.B2i32(g == S)
	if g == S {
		goto aq
	}
	bb = S
ar:
	*I(p.Add(a, v(u(c))+144)) = bb
	if g == S {
		goto as
	}
	bc = 2
at:
	*I(p.Add(a, v(u(c))+40)) = bc
j:
	if o != 99 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 5
	goto a
y:
	b1 = i(*B(p.Add(a, v(u(e))+201)))
	if b1 != 0 {
		F = l5
		goto d
	}
	goto g
u:
	if o != 101 {
		F = l5
		goto d
	}
	if aL&1 == 0 {
		goto g
	}
	F = l5
	goto d
v:
	Fn31224(m, l0, l1, c, c+508, e, e+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	b0 = *I(p.Add(a, v(u(c))+508))
	F = b0
	goto d
w:
	aO = l1
	goto x
z:
	a0 = aY
	goto A
B:
	a1 = 2
	goto C
D:
	a2 = a1
	goto E
F:
	a3 = 1
	goto G
H:
	a4 = a3
	goto I
J:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = bW
	goto K
L:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = bY
	bs = bo
	bt = bq
	goto M
p:
	if ba*H == -1 {
		goto au
	}
	b4 = base.B2i32(g == -1)
	if g == -1 {
		goto av
	}
	be = 2
aw:
	*I(p.Add(a, v(u(c))+144)) = be
	if g == -1 {
		goto ax
	}
	bf = 1
ay:
	*I(p.Add(a, v(u(c))+40)) = bf
	goto j
ap:
	if g != 0 {
		goto p
	}
	bd = 2
	Fn31233(m, l0, l1, l3, bd, bd, c)
	a = m.M
	goto j
aq:
	bb = 2
	goto ar
as:
	bc = 1
	goto at
au:
	b5 = base.B2i32(H == -1)
	if H == -1 {
		goto az
	}
	bg = 2
aA:
	*I(p.Add(a, v(u(c))+144)) = bg
	if H == -1 {
		goto aB
	}
	bh = 1
aC:
	*I(p.Add(a, v(u(c))+40)) = bh
	goto j
av:
	be = 1
	goto aw
ax:
	bf = 2
	goto ay
az:
	bg = 1
	goto aA
aB:
	bh = 2
	goto aC
}
func Fn31264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bw, c, e, bx, o, af, ag, f, ah, by, bz, bA, bB, T, ai, aj i
	var q, bC, bD, ak, r, al, bE, s, h, k, am, an, ao, t, K, ap i
	var bF, U, aq, L, bG, bH, bI, ar, N, as, at, V, au, av, bJ, aw i
	var w, ax, bK, x, l, n, ay, az, aA, y, O, aB, bL, W, aC, P i
	var bM, bN, bO, aD, Q, aE, aF, X, aG, aH, Y, aI, aJ, aK, Z, aL i
	var bP, z, aM, bQ, A, bR, aN, bS, aO, aP, bT, aa, aQ, aR, aS, aT i
	var aU, C, aV, aW, aX, aY, aZ, a0, G, bU, a1, a2, a3, a4, bV, bW i
	var ab, bX, bY, ac, bZ, b0, b1, ad, R, a5, a6, a7, a8, E, a9, g i
	var H, ba, b2, S, b3, bb, bc, bd, b4, be, bf, b5, bg, bh, b6, F i
	var ae i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm j
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, bi, cz, cA, bj, cB, cC, bk, cD, cE, bl, cF, cG, bm, cH d
	var cI, bn, bo, cJ, bp, bq, cK, br, cL, cM, bs, bt, cN, bu, cO, bv d
	_, _, _, _ = bU, b3, b4, b5
	bw = m.G0
	c = bw - 512
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = l5
	e = Fn31265(m, c+248, l0, l1, l3, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 1))))
	if o == 100 {
		F = l5
		goto d
	}
	af = 16
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = b7
	*I(p.Add(a, u(c))) = 10841320
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b8
	ag = 24
	base.MemoryCopy(m, c+ag, l2+ag, i(224))
	f = e + 200
	switch o + -105 {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		goto s
	default:
	}
	switch o + -115 {
	case 0:
		goto t
	case 1:
		goto f
	default:
	}
r:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 201, 1))))
	if o != 99 {
		goto u
	}
	if aL&1 != 0 {
		goto v
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if bP == 0 {
		goto g
	}
	z = e + 32
	aM = 0
	bQ = m.G0
	A = bQ - 16
	m.G0 = A
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aN = *I(p.Add(a, v(u(f))+36))
	if bR*aN != -1 {
		aa = aM
		goto k
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bS != 2 {
		aa = aM
		goto k
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8)))
	if aN == 1 {
		goto w
	}
	aO = l0
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	bm = base.F64_sub(cF, cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 8)))
	bn = base.F64_sub(cH, cI)
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_add(base.F64_mul(bm, bm), base.F64_mul(bn, bn))
	*J(p.Add(a, u(A))) = 0
	bT = Fn29370(m, A+8, A)
	a = m.M
	aa = bT
k:
	m.G0 = A + 16
	if aa != 0 {
		goto y
	}
	aQ = e + 8
	aR = Fn30922(m, z)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 5
	aS = 16
	aT = 24
	aU = z + aR*aT
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aS)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ci
	C = z + aR*56
	aV = 72
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(C+aV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(C+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aV)), 0, 8))) = ck
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(C+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cn
	co = *J(p.Add(a, base.MemoryEA(m, v(u(C+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = co
	aW = 1
	aX = *I(p.Add(a, v(u(f))+36))
	aY = Fn31286(m, aQ)
	a = m.M
	aZ = Fn31278(m, aQ)
	a = m.M
	if aX == aW {
		goto z
	}
	a0 = aZ
A:
	G = aX * a0
	bU = base.B2i32(G == 1)
	if G == 1 {
		goto B
	}
	a1 = aW
C:
	if G != 0 {
		goto D
	}
	a2 = 4
E:
	*I(p.Add(a, v(u(c))+144)) = a2
	if G == 1 {
		goto F
	}
	a3 = 2
G:
	if G != 0 {
		goto H
	}
	a4 = 4
I:
	*I(p.Add(a, v(u(c))+40)) = a4
	if aY != 0 {
		goto J
	}
	bV = Fn31163(m, l0)
	a = m.M
	ab = bV
K:
	bo = *D(p.Add(a, v(u(c))+8))
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	bp = base.F64_sub(bo, cJ)
	bq = *D(p.Add(a, v(u(c))+16))
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	br = base.F64_sub(bq, cK)
	*D(p.Add(a, v(u(c))+88)) = base.F64_add(base.F64_mul(bp, bp), base.F64_mul(br, br))
	if aZ != 0 {
		goto L
	}
	bX = Fn31163(m, l1)
	a = m.M
	cL = *D(p.Add(a, v(u(c))+16))
	cM = *D(p.Add(a, v(u(c))+8))
	ac = bX
	bs = cM
	bt = cL
M:
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	bu = base.F64_sub(bs, cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	bv = base.F64_sub(bt, cO)
	*D(p.Add(a, v(u(c))+192)) = base.F64_add(base.F64_mul(bu, bu), base.F64_mul(bv, bv))
a:
	Fn31137(m, l5, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	F = l5
d:
	m.G0 = c + 512
	return F
e:
	return 0
f:
	Fn31269(m, l0, l1, c, e+32, f, e+8, l3)
	a = m.M
	goto a
q:
	Y = e + 32
	aI = 2
	*I(p.Add(a, v(u(c))+24)) = aI
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = b9
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	*J(p.Add(a, v(u(c))+8)) = ca
	ae = 104
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = cc
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ce
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cg
	aJ = c + 40
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	Z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK != Z)*ae)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK == Z)*ae)), 0, 4))) = aI
	goto a
s:
	q = e + 32
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if bC != 1 {
		goto N
	}
	bD = m.G0
	ak = 16
	r = bD - ak
	m.G0 = r
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	bi = base.F64_sub(cx, cy)
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	bj = base.F64_sub(cz, cA)
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_add(base.F64_mul(bi, bi), base.F64_mul(bj, bj))
	*J(p.Add(a, u(r))) = 0
	bE = Fn29370(m, r+8, r)
	a = m.M
	m.G0 = r + ak
	if bE != 0 {
		goto f
	}
	s = e + 8
	Fn31144(m, c, 4, q, f)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	k = Fn31277(m, s)
	a = m.M
	if h != 0-k {
		goto O
	}
	am = c + 40
	an = -1
	ao = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k == an)*ao)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k != an)*ao)), 0, 4))) = 1
b:
	goto a
t:
	ah = e + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if by != -1 {
		goto P
	}
	bz = Fn31275(m, ah)
	a = m.M
	T = base.B2i32(bz == -1)
Q:
	if T != 0 {
		goto R
	}
	ai = 1
S:
	*I(p.Add(a, v(u(c))+144)) = ai
	if T != 0 {
		goto T
	}
	aj = 2
U:
	*I(p.Add(a, v(u(c))+40)) = aj
V:
	Fn31144(m, c, 7, e+32, f)
	a = m.M
	goto a
P:
	bA = *I(p.Add(a, v(u(f))+4))
	if bA != -1 {
		goto V
	}
	bB = Fn31276(m, ah)
	a = m.M
	T = base.B2i32(bB == 1)
	goto Q
R:
	ai = 2
	goto S
T:
	aj = 1
	goto U
N:
	bJ = m.G0
	aw = 16
	w = bJ - aw
	m.G0 = w
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	bk = base.F64_sub(cB, cC)
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	bl = base.F64_sub(cD, cE)
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.F64_add(base.F64_mul(bk, bk), base.F64_mul(bl, bl))
	*J(p.Add(a, u(w))) = 0
	bK = Fn29370(m, w+8, w)
	a = m.M
	m.G0 = w + aw
	if bK != 0 {
		goto f
	}
	x = e + 20
	Fn31144(m, c, 4, q, f)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	n = Fn31277(m, x)
	a = m.M
	if l != 0-n {
		goto W
	}
	ay = c + 40
	az = -1
	aA = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n != az)*aA)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n == az)*aA)), 0, 4))) = 1
c:
	goto a
O:
	t = Fn31278(m, s)
	a = m.M
	K = Fn31279(m, s)
	a = m.M
	if k&h != -1 {
		goto X
	}
	if t == 1 {
		ap = 2
		*I(p.Add(a, v(u(c))+144)) = ap
		*I(p.Add(a, v(u(c))+40)) = ap
		bF = 1
		*B(p.Add(a, v(u(c))+28)) = b(bF)
		goto b
	}
X:
	if h != 1 {
		goto h
	}
	if k != 1 {
		goto h
	}
	if t != -1 {
		goto h
	}
	U = 1
	*I(p.Add(a, v(u(c))+40)) = U
	*B(p.Add(a, v(u(c))+28)) = b(U)
	if K == -1 {
		goto Y
	}
	aq = 3
Z:
	*I(p.Add(a, v(u(c))+144)) = aq
	goto b
h:
	if h != k {
		goto l
	}
	if h != t {
		goto l
	}
	L = base.B2i32(t == 1) ^ base.B2i32(K == 0)
	if K*h != -1 {
		N = L
		goto m
	}
	bG = Fn31275(m, s)
	a = m.M
	bH = Fn31280(m, s)
	a = m.M
	if bG*bH != 1 {
		N = L
		goto m
	}
	bI = Fn31276(m, s)
	a = m.M
	if bI*K == -1 {
		goto aa
	}
	ar = L
ab:
	N = ar
m:
	as = c + 40
	at = 104
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(as+N*at)), 0, 4))) = V
	*B(p.Add(a, v(u(c))+28)) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(as+(N^V)*at)), 0, 4))) = 2
	goto b
Y:
	aq = U
	goto Z
l:
	if k != 0 {
		goto ac
	}
	if h != t {
		goto ad
	}
	Fn31281(m, l0, l1, l3, 1, 2, c)
	a = m.M
	goto b
aa:
	ar = L ^ 1
	goto ab
ac:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto b
ad:
	*I(p.Add(a, v(u(c))+144)) = 3
	au = 1
	if t == au {
		goto ae
	}
	av = au
af:
	*I(p.Add(a, v(u(c))+40)) = av
	goto b
ae:
	av = 2
	goto af
W:
	y = Fn31278(m, x)
	a = m.M
	O = Fn31279(m, x)
	a = m.M
	if n&l != -1 {
		goto ag
	}
	if y == 1 {
		aB = 2
		*I(p.Add(a, v(u(c))+144)) = aB
		*I(p.Add(a, v(u(c))+40)) = aB
		bL = 1
		*B(p.Add(a, v(u(c))+28)) = b(bL)
		goto c
	}
ag:
	if l != 1 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if y != -1 {
		goto i
	}
	W = 1
	*I(p.Add(a, v(u(c))+144)) = W
	*B(p.Add(a, v(u(c))+28)) = b(W)
	if O == -1 {
		goto ah
	}
	aC = 3
ai:
	*I(p.Add(a, v(u(c))+40)) = aC
	goto c
i:
	if l != n {
		goto n
	}
	if l != y {
		goto n
	}
	P = base.B2i32(y == 1) ^ base.B2i32(O != 0)
	if O*l != -1 {
		Q = P
		goto o
	}
	bM = Fn31275(m, x)
	a = m.M
	bN = Fn31280(m, x)
	a = m.M
	if bM*bN != 1 {
		Q = P
		goto o
	}
	bO = Fn31276(m, x)
	a = m.M
	if bO*O == -1 {
		goto aj
	}
	aD = P
ak:
	Q = aD
o:
	aE = c + 40
	aF = 104
	X = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+Q*aF)), 0, 4))) = X
	*B(p.Add(a, v(u(c))+28)) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+(Q^X)*aF)), 0, 4))) = 2
	goto c
ah:
	aC = W
	goto ai
n:
	if n != 0 {
		goto al
	}
	if l != y {
		goto am
	}
	Fn31282(m, l1, l0, l3, 1, 2, c)
	a = m.M
	goto c
aj:
	aD = P ^ 1
	goto ak
al:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto c
am:
	*I(p.Add(a, v(u(c))+40)) = 3
	aG = 1
	if y == aG {
		goto an
	}
	aH = aG
ao:
	*I(p.Add(a, v(u(c))+144)) = aH
	goto c
an:
	aH = 2
	goto ao
g:
	ad = e + 32
	R = e + 8
	a5 = Fn30922(m, ad)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 6
	a6 = 16
	a7 = 24
	a8 = ad + a5*a7
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a6)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = cq
	E = ad + a5*56
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cr
	a9 = 72
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(E+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a9)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(E+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(E+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	g = Fn31285(m, R)
	a = m.M
	H = Fn31286(m, R)
	a = m.M
	ba = Fn31277(m, R)
	a = m.M
	if H != ba {
		goto p
	}
	b2 = Fn31289(m, R)
	a = m.M
	if b2*g != -1 {
		goto ap
	}
	S = 1
	b3 = base.B2i32(g == S)
	if g == S {
		goto aq
	}
	bb = S
ar:
	*I(p.Add(a, v(u(c))+144)) = bb
	if g == S {
		goto as
	}
	bc = 2
at:
	*I(p.Add(a, v(u(c))+40)) = bc
j:
	if o != 99 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 5
	goto a
y:
	b1 = i(*B(p.Add(a, v(u(e))+201)))
	if b1 != 0 {
		F = l5
		goto d
	}
	goto g
u:
	if o != 101 {
		F = l5
		goto d
	}
	if aL&1 == 0 {
		goto g
	}
	F = l5
	goto d
v:
	Fn31272(m, l0, l1, c, c+508, e, e+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	b0 = *I(p.Add(a, v(u(c))+508))
	F = b0
	goto d
w:
	aO = l1
	goto x
z:
	a0 = aY
	goto A
B:
	a1 = 2
	goto C
D:
	a2 = a1
	goto E
F:
	a3 = 1
	goto G
H:
	a4 = a3
	goto I
J:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = bW
	goto K
L:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = bY
	bs = bo
	bt = bq
	goto M
p:
	if ba*H == -1 {
		goto au
	}
	b4 = base.B2i32(g == -1)
	if g == -1 {
		goto av
	}
	be = 2
aw:
	*I(p.Add(a, v(u(c))+144)) = be
	if g == -1 {
		goto ax
	}
	bf = 1
ay:
	*I(p.Add(a, v(u(c))+40)) = bf
	goto j
ap:
	if g != 0 {
		goto p
	}
	bd = 2
	Fn31281(m, l0, l1, l3, bd, bd, c)
	a = m.M
	goto j
aq:
	bb = 2
	goto ar
as:
	bc = 1
	goto at
au:
	b5 = base.B2i32(H == -1)
	if H == -1 {
		goto az
	}
	bg = 2
aA:
	*I(p.Add(a, v(u(c))+144)) = bg
	if H == -1 {
		goto aB
	}
	bh = 1
aC:
	*I(p.Add(a, v(u(c))+40)) = bh
	goto j
av:
	be = 1
	goto aw
ax:
	bf = 2
	goto ay
az:
	bg = 1
	goto aA
aB:
	bh = 2
	goto aC
}
func Fn31619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, v(u(l0))+48))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+28))
	Fn31627(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+32))
	Fn31628(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn31629(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+36))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn31644(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn32068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, v(u(l0))+48))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+28))
	Fn31627(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+32))
	Fn32070(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn32071(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+36))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn32076(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn32427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bw, c, e, bx, o, af, ag, f, ah, by, bz, bA, bB, T, ai, aj i
	var q, bC, bD, ak, r, al, bE, s, h, k, am, an, ao, t, K, ap i
	var bF, U, aq, L, bG, bH, bI, ar, N, as, at, V, au, av, bJ, aw i
	var w, ax, bK, x, l, n, ay, az, aA, y, O, aB, bL, W, aC, P i
	var bM, bN, bO, aD, Q, aE, aF, X, aG, aH, Y, aI, aJ, aK, Z, aL i
	var bP, z, aM, bQ, A, bR, aN, bS, aO, aP, bT, aa, aQ, aR, aS, aT i
	var aU, C, aV, aW, aX, aY, aZ, a0, G, bU, a1, a2, a3, a4, bV, bW i
	var ab, bX, bY, ac, bZ, b0, b1, ad, R, a5, a6, a7, a8, E, a9, g i
	var H, ba, b2, S, b3, bb, bc, bd, b4, be, bf, b5, bg, bh, b6, F i
	var ae i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm j
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, bi, cz, cA, bj, cB, cC, bk, cD, cE, bl, cF, cG, bm, cH d
	var cI, bn, bo, cJ, bp, bq, cK, br, cL, cM, bs, bt, cN, bu, cO, bv d
	_, _, _, _ = bU, b3, b4, b5
	bw = m.G0
	c = bw - 512
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = l5
	e = Fn32428(m, c+248, l0, l1, l3, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 1))))
	if o == 100 {
		F = l5
		goto d
	}
	af = 16
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8))) = b7
	*I(p.Add(a, u(c))) = 10841320
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = b8
	ag = 24
	base.MemoryCopy(m, c+ag, l2+ag, i(224))
	f = e + 200
	switch o + -105 {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		goto s
	default:
	}
	switch o + -115 {
	case 0:
		goto t
	case 1:
		goto f
	default:
	}
r:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 201, 1))))
	if o != 99 {
		goto u
	}
	if aL&1 != 0 {
		goto v
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if bP == 0 {
		goto g
	}
	z = e + 32
	aM = 0
	bQ = m.G0
	A = bQ - 16
	m.G0 = A
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aN = *I(p.Add(a, v(u(f))+36))
	if bR*aN != -1 {
		aa = aM
		goto k
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bS != 2 {
		aa = aM
		goto k
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8)))
	if aN == 1 {
		goto w
	}
	aO = l0
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	bm = base.F64_sub(cF, cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 8)))
	bn = base.F64_sub(cH, cI)
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_add(base.F64_mul(bm, bm), base.F64_mul(bn, bn))
	*J(p.Add(a, u(A))) = 0
	bT = Fn29370(m, A+8, A)
	a = m.M
	aa = bT
k:
	m.G0 = A + 16
	if aa != 0 {
		goto y
	}
	aQ = e + 8
	aR = Fn30922(m, z)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 5
	aS = 16
	aT = 24
	aU = z + aR*aT
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aU+aS)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = ci
	C = z + aR*56
	aV = 72
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(C+aV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(C+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aV)), 0, 8))) = ck
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(C+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cn
	co = *J(p.Add(a, base.MemoryEA(m, v(u(C+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = co
	aW = 1
	aX = *I(p.Add(a, v(u(f))+36))
	aY = Fn32443(m, aQ)
	a = m.M
	aZ = Fn31151(m, aQ)
	a = m.M
	if aX == aW {
		goto z
	}
	a0 = aZ
A:
	G = aX * a0
	bU = base.B2i32(G == 1)
	if G == 1 {
		goto B
	}
	a1 = aW
C:
	if G != 0 {
		goto D
	}
	a2 = 4
E:
	*I(p.Add(a, v(u(c))+144)) = a2
	if G == 1 {
		goto F
	}
	a3 = 2
G:
	if G != 0 {
		goto H
	}
	a4 = 4
I:
	*I(p.Add(a, v(u(c))+40)) = a4
	if aY != 0 {
		goto J
	}
	bV = Fn31163(m, l0)
	a = m.M
	ab = bV
K:
	bo = *D(p.Add(a, v(u(c))+8))
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	bp = base.F64_sub(bo, cJ)
	bq = *D(p.Add(a, v(u(c))+16))
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	br = base.F64_sub(bq, cK)
	*D(p.Add(a, v(u(c))+88)) = base.F64_add(base.F64_mul(bp, bp), base.F64_mul(br, br))
	if aZ != 0 {
		goto L
	}
	bX = Fn30903(m, l1)
	a = m.M
	cL = *D(p.Add(a, v(u(c))+16))
	cM = *D(p.Add(a, v(u(c))+8))
	ac = bX
	bs = cM
	bt = cL
M:
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	bu = base.F64_sub(bs, cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	bv = base.F64_sub(bt, cO)
	*D(p.Add(a, v(u(c))+192)) = base.F64_add(base.F64_mul(bu, bu), base.F64_mul(bv, bv))
a:
	Fn31137(m, l5, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	F = l5
d:
	m.G0 = c + 512
	return F
e:
	return 0
f:
	Fn32432(m, l0, l1, c, e+32, f, e+8, l3)
	a = m.M
	goto a
q:
	Y = e + 32
	aI = 2
	*I(p.Add(a, v(u(c))+24)) = aI
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = b9
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	*J(p.Add(a, v(u(c))+8)) = ca
	ae = 104
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = cc
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ce
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cg
	aJ = c + 40
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	Z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK != Z)*ae)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+base.B2i32(aK == Z)*ae)), 0, 4))) = aI
	goto a
s:
	q = e + 32
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if bC != 1 {
		goto N
	}
	bD = m.G0
	ak = 16
	r = bD - ak
	m.G0 = r
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	bi = base.F64_sub(cx, cy)
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	bj = base.F64_sub(cz, cA)
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_add(base.F64_mul(bi, bi), base.F64_mul(bj, bj))
	*J(p.Add(a, u(r))) = 0
	bE = Fn29370(m, r+8, r)
	a = m.M
	m.G0 = r + ak
	if bE != 0 {
		goto f
	}
	s = e + 8
	Fn31144(m, c, 4, q, f)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	k = Fn31150(m, s)
	a = m.M
	if h != 0-k {
		goto O
	}
	am = c + 40
	an = -1
	ao = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k == an)*ao)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+base.B2i32(k != an)*ao)), 0, 4))) = 1
b:
	goto a
t:
	ah = e + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if by != -1 {
		goto P
	}
	bz = Fn31153(m, ah)
	a = m.M
	T = base.B2i32(bz == -1)
Q:
	if T != 0 {
		goto R
	}
	ai = 1
S:
	*I(p.Add(a, v(u(c))+144)) = ai
	if T != 0 {
		goto T
	}
	aj = 2
U:
	*I(p.Add(a, v(u(c))+40)) = aj
V:
	Fn31144(m, c, 7, e+32, f)
	a = m.M
	goto a
P:
	bA = *I(p.Add(a, v(u(f))+4))
	if bA != -1 {
		goto V
	}
	bB = Fn31155(m, ah)
	a = m.M
	T = base.B2i32(bB == 1)
	goto Q
R:
	ai = 2
	goto S
T:
	aj = 1
	goto U
N:
	bJ = m.G0
	aw = 16
	w = bJ - aw
	m.G0 = w
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	bk = base.F64_sub(cB, cC)
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	bl = base.F64_sub(cD, cE)
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.F64_add(base.F64_mul(bk, bk), base.F64_mul(bl, bl))
	*J(p.Add(a, u(w))) = 0
	bK = Fn29370(m, w+8, w)
	a = m.M
	m.G0 = w + aw
	if bK != 0 {
		goto f
	}
	x = e + 20
	Fn31144(m, c, 4, q, f)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	n = Fn31145(m, x)
	a = m.M
	if l != 0-n {
		goto W
	}
	ay = c + 40
	az = -1
	aA = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n != az)*aA)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+base.B2i32(n == az)*aA)), 0, 4))) = 1
c:
	goto a
O:
	t = Fn31151(m, s)
	a = m.M
	K = Fn31152(m, s)
	a = m.M
	if k&h != -1 {
		goto X
	}
	if t == 1 {
		ap = 2
		*I(p.Add(a, v(u(c))+144)) = ap
		*I(p.Add(a, v(u(c))+40)) = ap
		bF = 1
		*B(p.Add(a, v(u(c))+28)) = b(bF)
		goto b
	}
X:
	if h != 1 {
		goto h
	}
	if k != 1 {
		goto h
	}
	if t != -1 {
		goto h
	}
	U = 1
	*I(p.Add(a, v(u(c))+40)) = U
	*B(p.Add(a, v(u(c))+28)) = b(U)
	if K == -1 {
		goto Y
	}
	aq = 3
Z:
	*I(p.Add(a, v(u(c))+144)) = aq
	goto b
h:
	if h != k {
		goto l
	}
	if h != t {
		goto l
	}
	L = base.B2i32(t == 1) ^ base.B2i32(K == 0)
	if K*h != -1 {
		N = L
		goto m
	}
	bG = Fn31153(m, s)
	a = m.M
	bH = Fn31154(m, s)
	a = m.M
	if bG*bH != 1 {
		N = L
		goto m
	}
	bI = Fn31155(m, s)
	a = m.M
	if bI*K == -1 {
		goto aa
	}
	ar = L
ab:
	N = ar
m:
	as = c + 40
	at = 104
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(as+N*at)), 0, 4))) = V
	*B(p.Add(a, v(u(c))+28)) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(as+(N^V)*at)), 0, 4))) = 2
	goto b
Y:
	aq = U
	goto Z
l:
	if k != 0 {
		goto ac
	}
	if h != t {
		goto ad
	}
	Fn32438(m, l0, l1, l3, 1, 2, c)
	a = m.M
	goto b
aa:
	ar = L ^ 1
	goto ab
ac:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto b
ad:
	*I(p.Add(a, v(u(c))+144)) = 3
	au = 1
	if t == au {
		goto ae
	}
	av = au
af:
	*I(p.Add(a, v(u(c))+40)) = av
	goto b
ae:
	av = 2
	goto af
W:
	y = Fn31146(m, x)
	a = m.M
	O = Fn31147(m, x)
	a = m.M
	if n&l != -1 {
		goto ag
	}
	if y == 1 {
		aB = 2
		*I(p.Add(a, v(u(c))+144)) = aB
		*I(p.Add(a, v(u(c))+40)) = aB
		bL = 1
		*B(p.Add(a, v(u(c))+28)) = b(bL)
		goto c
	}
ag:
	if l != 1 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if y != -1 {
		goto i
	}
	W = 1
	*I(p.Add(a, v(u(c))+144)) = W
	*B(p.Add(a, v(u(c))+28)) = b(W)
	if O == -1 {
		goto ah
	}
	aC = 3
ai:
	*I(p.Add(a, v(u(c))+40)) = aC
	goto c
i:
	if l != n {
		goto n
	}
	if l != y {
		goto n
	}
	P = base.B2i32(y == 1) ^ base.B2i32(O != 0)
	if O*l != -1 {
		Q = P
		goto o
	}
	bM = Fn31142(m, x)
	a = m.M
	bN = Fn31148(m, x)
	a = m.M
	if bM*bN != 1 {
		Q = P
		goto o
	}
	bO = Fn31143(m, x)
	a = m.M
	if bO*O == -1 {
		goto aj
	}
	aD = P
ak:
	Q = aD
o:
	aE = c + 40
	aF = 104
	X = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+Q*aF)), 0, 4))) = X
	*B(p.Add(a, v(u(c))+28)) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+(Q^X)*aF)), 0, 4))) = 2
	goto c
ah:
	aC = W
	goto ai
n:
	if n != 0 {
		goto al
	}
	if l != y {
		goto am
	}
	Fn32439(m, l1, l0, l3, 1, 2, c)
	a = m.M
	goto c
aj:
	aD = P ^ 1
	goto ak
al:
	*I(p.Add(a, v(u(c))+24)) = 8
	goto c
am:
	*I(p.Add(a, v(u(c))+40)) = 3
	aG = 1
	if y == aG {
		goto an
	}
	aH = aG
ao:
	*I(p.Add(a, v(u(c))+144)) = aH
	goto c
an:
	aH = 2
	goto ao
g:
	ad = e + 32
	R = e + 8
	a5 = Fn30922(m, ad)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 6
	a6 = 16
	a7 = 24
	a8 = ad + a5*a7
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cp
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a6)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = cq
	E = ad + a5*56
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = cr
	a9 = 72
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(E+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a9)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(E+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 8)))
	*J(p.Add(a, v(u(c))+168)) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(E+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(E+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cw
	g = Fn32442(m, R)
	a = m.M
	H = Fn32443(m, R)
	a = m.M
	ba = Fn31150(m, R)
	a = m.M
	if H != ba {
		goto p
	}
	b2 = Fn32446(m, R)
	a = m.M
	if b2*g != -1 {
		goto ap
	}
	S = 1
	b3 = base.B2i32(g == S)
	if g == S {
		goto aq
	}
	bb = S
ar:
	*I(p.Add(a, v(u(c))+144)) = bb
	if g == S {
		goto as
	}
	bc = 2
at:
	*I(p.Add(a, v(u(c))+40)) = bc
j:
	if o != 99 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 5
	goto a
y:
	b1 = i(*B(p.Add(a, v(u(e))+201)))
	if b1 != 0 {
		F = l5
		goto d
	}
	goto g
u:
	if o != 101 {
		F = l5
		goto d
	}
	if aL&1 == 0 {
		goto g
	}
	F = l5
	goto d
v:
	Fn32435(m, l0, l1, c, c+508, e, e+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	b0 = *I(p.Add(a, v(u(c))+508))
	F = b0
	goto d
w:
	aO = l1
	goto x
z:
	a0 = aY
	goto A
B:
	a1 = 2
	goto C
D:
	a2 = a1
	goto E
F:
	a3 = 1
	goto G
H:
	a4 = a3
	goto I
J:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = bW
	goto K
L:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = bY
	bs = bo
	bt = bq
	goto M
p:
	if ba*H == -1 {
		goto au
	}
	b4 = base.B2i32(g == -1)
	if g == -1 {
		goto av
	}
	be = 2
aw:
	*I(p.Add(a, v(u(c))+144)) = be
	if g == -1 {
		goto ax
	}
	bf = 1
ay:
	*I(p.Add(a, v(u(c))+40)) = bf
	goto j
ap:
	if g != 0 {
		goto p
	}
	bd = 2
	Fn32438(m, l0, l1, l3, bd, bd, c)
	a = m.M
	goto j
aq:
	bb = 2
	goto ar
as:
	bc = 1
	goto at
au:
	b5 = base.B2i32(H == -1)
	if H == -1 {
		goto az
	}
	bg = 2
aA:
	*I(p.Add(a, v(u(c))+144)) = bg
	if H == -1 {
		goto aB
	}
	bh = 1
aC:
	*I(p.Add(a, v(u(c))+40)) = bh
	goto j
av:
	be = 1
	goto aw
ax:
	bf = 2
	goto ay
az:
	bg = 1
	goto aA
aB:
	bh = 2
	goto aC
}
func Fn32559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, v(u(l0))+48))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+28))
	Fn32560(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+32))
	Fn31628(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn32561(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+36))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn32566(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn32705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, v(u(l0))+48))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+28))
	Fn32560(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+32))
	Fn32070(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn32706(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+36))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn32711(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn33554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	C = *I(p.Add(a, v(u(l0))+68))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+48))
	Fn33562(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+56))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+52))
	Fn33563(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn33564(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+56))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn33579(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn34018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	C = *I(p.Add(a, v(u(l0))+68))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+48))
	Fn33562(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+56))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+52))
	Fn34020(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn34021(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+56))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn34026(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn34543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	C = *I(p.Add(a, v(u(l0))+68))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+48))
	Fn34544(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+56))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+52))
	Fn33563(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn34545(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+56))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn34550(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn34689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, b, n, R, S, o, q, T, r, d, e, s, t, w, x, y i
	var z, f, U, A, C, l, V, W, X, Y, Z, D, aa, ab, ac, E i
	var ad, ae, F, af, ag, ah, ai, aj, ak, G, H, K, al, am, an, L i
	var ao, g, ap, N, aq, h, ar, as, at, au, av, k, O, aw, P, ax i
	var c i
	var ay, az j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = S + o
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(q)>>2)&1073741820)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = T + q&15*248 + r*104
	e = d + 40
	s = -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if s < t {
		z = t
		f = s
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	if -1 < x {
		z = x
		f = w
		goto c
	}
f:
	if l6 != 0 {
		goto g
	}
	y = 2
h:
	c = y
a:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, u(l3))) = z
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ay
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = U
	az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = az
	if f < 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	C = *I(p.Add(a, v(u(l0))+68))
	l = d + 44
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if V != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+48))
	Fn34544(m, W, l, f, C, A, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	D = *I(p.Add(a, v(u(l0))+56))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ac = *I(p.Add(a, u(l3)))
	E = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(E)>>2)&1073741820)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+E&15*248)), 36, 1))))
	if ae != 1 {
		goto j
	}
	if l6 != 0 {
		goto k
	}
	F = 4
l:
	c = F
	goto a
g:
	y = 1
	goto h
i:
	Y = *I(p.Add(a, v(u(l0))+52))
	Fn34020(m, Y, l, f, C, A, l5)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto d
	}
b:
	return 0
j:
	if l6 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 1
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn34690(m, l0, l1, l2, l3, l4, r, o, b+8, l6, base.B2i32(1 < u(ah)))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto n
	}
	if l6 != 0 {
		goto o
	}
	G = 2
p:
	c = G
	goto a
k:
	F = 3
	goto l
n:
	H = 5
	K = *I(p.Add(a, v(u(l0))+56))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	an = *I(p.Add(a, u(l3)))
	L = am + an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(L)>>2)&1073741820)), 0, 4)))
	g = ao + L&15*248
	ap = *I(p.Add(a, u(l4)))
	N = g + ap*104
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 141, 1))))
	if aq != 0 {
		c = H
		goto a
	}
	h = N + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	if ar == 2 {
		c = H
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, l5, g, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(h)))
	if av != 4 {
		goto q
	}
	k = 0
r:
	if k == 208 {
		goto e
	}
	O = g + 136 + k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aw != 0 {
		goto s
	}
	*I(p.Add(a, u(O))) = 2
s:
	k = k + 104
	goto r
o:
	G = 1
	goto p
t:
	c = 0
	goto a
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if P < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(h))+80))
	Fn34695(m, l0, P, ax)
	a = m.M
u:
	goto t
q:
	*I(p.Add(a, v(u(h))+96)) = 2
	goto e
}
func Fn36694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, g, E, F, G, n, H, J, o, K, L, q, r, s, N i
	var O, P, t, Q, R, S, T, U, h, w, V, W, X, Y, Z, j i
	var aa, ab, ac, ad, ae, af, ag, f, x, ah, y, ai, aj, ak, al, k i
	var am, an, ao, ap, aq, ar, z, as, at, au, av, A, C, aw, ax, l i
	var e, ay, az, aA, aB, aC, c i
	D = m.G0
	d = D - 16
	m.G0 = d
	g = 1
	E = Fn18138(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = g
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	switch G + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = g
	}
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 664, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = aA
	*I(p.Add(a, u(d))) = e
	Fn52178(m, 3064, 0, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = 1
	goto b
d:
	x = 0
	ah = *I(p.Add(a, v(u(l0))+116))
	y = f << 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+y)), 0, 4)))
	aj = Fn36688(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = x
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(al+y)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	an = *I(p.Add(a, u(k)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 116, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 19 {
		A = 1
		goto h
	}
	ar = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ar+f<<2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 116, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = base.B2i32(au == 6)
h:
	C = 330326
	aw = *I(p.Add(a, v(u(l0))+116))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+f<<2)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 98, 1))))
	if 15 < u(l) {
		goto i
	}
	if i(1)<<(uint(l)%32)&33550 != 0 {
		goto j
	}
i:
	if 6 <= u(l+-249) {
		e = C
		goto c
	}
j:
	if base.B2i32(am != 15060140)|A != 0 {
		c = x
		goto b
	}
	e = C
	goto c
g:
	T = Fn36686(m, l0, l1, 0, 3, 8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 105, 1))))
	if V != 0 {
		j = 1
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 105, 1))))
	if X != 0 {
		j = 1
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 105, 1))))
	j = Z
e:
	aa = j & 1
	*B(p.Add(a, v(u(l0))+105)) = b(aa)
	ab = Fn36689(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto k
	}
	e = 427705
	goto c
f:
	n = 1
	H = Fn36686(m, l0, l1, 0, n, 255)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		c = n
		goto b
	}
	o = 1
	K = Fn36686(m, l0, l1, o, 2, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = o
		goto b
	}
	q = 1
	r = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 105, 1))))
	if N != 0 {
		t = q
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 105, 1))))
	t = P
l:
	Q = t & 1
	*B(p.Add(a, v(u(l0))+105)) = b(Q)
	R = Fn36687(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = q
		goto d
	}
	e = 76623
	goto c
k:
	ad = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	af = Fn36689(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		f = 2
		goto d
	}
	e = 427675
	goto c
}
func Fn36801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, K, c, L, N, l, O, P, n, Q, R, T, U, V, W, o i
	var X, Y, Z, aa, t, ab, ac, w, ad, ae, af, ag, ah, ai, x, aj i
	var ak, q, al, am, an, ao, e, ap, y, aq, ar, f, as, z, at, k i
	var r, au, av, aw, A, g, ax, C, ay, E, h, az, F, aA i
	var G, aB, aC, aD j
	var aE, aF, aG, H d
	s = 0
	K = m.G0
	c = K - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(s)
	*I(p.Add(a, v(u(c))+88)) = s
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	l = m.T0[N].(func(*base.Module, i, i) i)(m, l0, c+76)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if P != 0 {
		E = 1
		goto f
	}
	G = 0
	*J(p.Add(a, v(u(c))+64)) = G
	n = 0
	*I(p.Add(a, v(u(c))+60)) = n
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = G
	*B(p.Add(a, v(u(c))+56)) = b(n)
	*I(p.Add(a, v(u(c))+52)) = n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	U = Fn28755(m, c+40, Q, R, T, 16005200, c+60)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+60))
	if U|base.B2i32(W != 0) != 1 {
		goto g
	}
	o = 0
	Fn52178(m, 3950, o, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = o
h:
	g = c + 40
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ax != 1 {
		goto i
	}
	C = 0
	*I(p.Add(a, v(u(g))+12)) = C
	*B(p.Add(a, v(u(g))+16)) = b(C)
	ay = *I(p.Add(a, u(g)))
	Fn9058(m, ay)
	a = m.M
	*J(p.Add(a, u(g))) = 0
i:
	E = A
f:
	h = c + 76
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if az != 1 {
		goto j
	}
	F = 0
	*I(p.Add(a, v(u(h))+12)) = F
	*B(p.Add(a, v(u(h))+16)) = b(F)
	aA = *I(p.Add(a, u(h)))
	Fn9058(m, aA)
	a = m.M
	*J(p.Add(a, u(h))) = 0
j:
	m.G0 = c + 96
	return E
b:
	r = c + 28
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < au {
		goto k
	}
	av = *I(p.Add(a, u(r)))
	aw = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
k:
	A = k
	goto h
d:
	ar = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 76
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if as != 1 {
		goto l
	}
	z = 0
	*I(p.Add(a, v(u(f))+12)) = z
	*B(p.Add(a, v(u(f))+16)) = b(z)
	at = *I(p.Add(a, u(f)))
	Fn9058(m, at)
	a = m.M
	*J(p.Add(a, u(f))) = 0
l:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
e:
	k = x
	goto b
a:
	ao = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 40
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ap != 1 {
		goto m
	}
	y = 0
	*I(p.Add(a, v(u(e))+12)) = y
	*B(p.Add(a, v(u(e))+16)) = b(y)
	aq = *I(p.Add(a, u(e)))
	Fn9058(m, aq)
	a = m.M
	*J(p.Add(a, u(e))) = 0
m:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto d
g:
	Y = *I(p.Add(a, v(u(c))+40))
	Z = *I(p.Add(a, v(u(c))+44))
	Fn7947(m, c+28, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l1 != 0 {
		goto n
	}
	t = 0
	ab = *I(p.Add(a, v(u(c))+28))
	ac = i(*S(p.Add(a, v(u(c))+39)))
	if ac < t {
		goto o
	}
	w = c + 28
p:
	*I(p.Add(a, v(u(c))+4)) = w
	*I(p.Add(a, u(c))) = l2
	Fn52178(m, 3882, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		k = t
		goto b
	}
c:
	ak = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = c + 28
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < al {
		goto q
	}
	am = *I(p.Add(a, u(q)))
	an = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
n:
	ae = Fn43011(m, c+28, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae == 0 {
		goto r
	}
	k = 0
	goto b
o:
	w = ab
	goto p
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 124, 4)))
	aE = m.T0[ah].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aG = *D(p.Add(a, v(u(c))+64))
	H = base.F64_mul(aF, base.F64_div(aE, aG))
	*D(p.Add(a, u(l3))) = H
	if base.F64_eq(base.F64_abs(H), math.Float64frombits(v(0x7ff0000000000000))) == 0 {
		k = 2
		goto b
	}
	x = 0
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, v(u(c))+16)) = 84157
	Fn52178(m, 1690, x, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn37092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, R, S, T, s, f, t, w, x, U, h, V, y, z i
	var A, k, C, W, X, Y, d, Z, D, E, F, l, n, aa, G, e i
	var c, g, ab, H, o, q, ac, ad, K, L, N, O, r, ae, af, ag i
	var ah j
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+12)) = Q + R
	Fn37430(m, b+24, l0+8, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if T != 1 {
		goto d
	}
	*J(p.Add(a, v(u(b))+16)) = 0
	s = b + 16
	*I(p.Add(a, v(u(b))+12)) = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(t) <= u(f) {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	*I(p.Add(a, u(f))) = f + 4
	r = f + 12
b:
	*I(p.Add(a, v(u(l0))+24)) = r
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 4, 4)))
	Fn37438(m, ae)
	a = m.M
	af = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = af + 1
d:
	ag = *I(p.Add(a, v(u(b))+24))
	m.G0 = b + 32
	return ag
a:
	return 0
e:
	w = *I(p.Add(a, v(u(l0))+20))
	x = f - w
	U = base.I32_div_s(x, i(12))
	h = U + 1
	if u(h) < 357913942 {
		goto f
	}
	Fn37426(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = C + x
	Z = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	D = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = D
	E = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = E
	F = d + 4
	if E != 0 {
		goto h
	}
	*I(p.Add(a, u(d))) = F
i:
	l = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, v(u(l0))+20))
	aa = base.I32_div_s(l-n, i(-12))
	G = d + aa*12
	e = G
	c = n
j:
	if c != l {
		goto k
	}
	g = n
l:
	if g == l {
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn37438(m, ab)
	a = m.M
	g = g + 12
	goto l
c:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 4, 4)))
	Fn37438(m, Y)
	a = m.M
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
f:
	y = base.I32_div_s(t-w, i(12))
	z = y << 1
	if u(h) < u(z) {
		goto n
	}
	A = h
o:
	if u(y) < 178956970 {
		goto p
	}
	k = 357913941
q:
	C = Fn37427(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto g
n:
	A = z
	goto o
p:
	k = A
	goto q
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = F
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = s
	goto i
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ad
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = L
	N = e + 4
	if L != 0 {
		goto r
	}
	*I(p.Add(a, u(e))) = N
s:
	O = 12
	e = e + O
	c = c + O
	goto j
m:
	H = 12
	o = d + H
	*I(p.Add(a, v(u(l0))+24)) = o
	q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = G
	ac = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = C + k*H
	if q == 0 {
		r = o
		goto b
	}
	Fn9018(m, q, ac-q)
	a = m.M
	r = o
	goto b
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4))) = N
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = c + 4
	goto s
}
func Fn37122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, R, S, T, s, f, t, w, x, U, h, V, y, z i
	var A, k, C, W, X, Y, d, Z, D, E, F, l, n, aa, G, e i
	var c, g, ab, H, o, q, ac, ad, K, L, N, O, r, ae, af, ag i
	var ah j
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+12)) = Q + R
	Fn37274(m, b+24, l0+8, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if T != 1 {
		goto d
	}
	*J(p.Add(a, v(u(b))+16)) = 0
	s = b + 16
	*I(p.Add(a, v(u(b))+12)) = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(t) <= u(f) {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	*I(p.Add(a, u(f))) = f + 4
	r = f + 12
b:
	*I(p.Add(a, v(u(l0))+24)) = r
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 4, 4)))
	Fn37283(m, ae)
	a = m.M
	af = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = af + 1
d:
	ag = *I(p.Add(a, v(u(b))+24))
	m.G0 = b + 32
	return ag
a:
	return 0
e:
	w = *I(p.Add(a, v(u(l0))+20))
	x = f - w
	U = base.I32_div_s(x, i(12))
	h = U + 1
	if u(h) < 357913942 {
		goto f
	}
	Fn37270(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = C + x
	Z = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	D = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = D
	E = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = E
	F = d + 4
	if E != 0 {
		goto h
	}
	*I(p.Add(a, u(d))) = F
i:
	l = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, v(u(l0))+20))
	aa = base.I32_div_s(l-n, i(-12))
	G = d + aa*12
	e = G
	c = n
j:
	if c != l {
		goto k
	}
	g = n
l:
	if g == l {
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn37283(m, ab)
	a = m.M
	g = g + 12
	goto l
c:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 4, 4)))
	Fn37283(m, Y)
	a = m.M
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
f:
	y = base.I32_div_s(t-w, i(12))
	z = y << 1
	if u(h) < u(z) {
		goto n
	}
	A = h
o:
	if u(y) < 178956970 {
		goto p
	}
	k = 357913941
q:
	C = Fn37271(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto g
n:
	A = z
	goto o
p:
	k = A
	goto q
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = F
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = s
	goto i
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ad
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = L
	N = e + 4
	if L != 0 {
		goto r
	}
	*I(p.Add(a, u(e))) = N
s:
	O = 12
	e = e + O
	c = c + O
	goto j
m:
	H = 12
	o = d + H
	*I(p.Add(a, v(u(l0))+24)) = o
	q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = G
	ac = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = C + k*H
	if q == 0 {
		r = o
		goto b
	}
	Fn9018(m, q, ac-q)
	a = m.M
	r = o
	goto b
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4))) = N
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = c + 4
	goto s
}
func Fn39780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, c, V, W, X, Y, Z, z, e, n, A, o, aa, ab, q, ac i
	var ad, ae, af, x, r, ag, ah, f, C, ai, E, F, aj, G, K, ak i
	var L, al, am, k, an, ao, ap, aq, s, ar, as, g, at, au, av, aw i
	var ax, ay, l, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var t, N, O, y, P, Q, aI j
	var R, S, aJ, T, w, aK, aL, aM d
	_, _, _ = aB, aE, aG
	U = m.G0
	c = U - 208
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	m.T0[W].(func(*base.Module, i))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Y == Z {
		goto c
	}
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = t
	*J(p.Add(a, v(u(c))+48)) = t
	z = 10841320
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, v(u(c))+40)) = z
	e = c + 16
	N = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = N
	O = 9218868437227405311
	*J(p.Add(a, v(u(e))+8)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = N
	*J(p.Add(a, v(u(e))+16)) = O
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+8))
	if n == A {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = S
	*D(p.Add(a, v(u(e))+40)) = S
	*D(p.Add(a, v(u(e))+32)) = R
	o = n + 24
f:
	if o == A {
		goto d
	}
	Fn30812(m, e, o)
	a = m.M
	o = o + 24
	goto f
b:
	return
c:
	m.G0 = c + 208
	return
g:
	aJ = *D(p.Add(a, v(u(c))+24))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = base.F64_abs(T)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(aJ, w)
	aK = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aK, w)
	aL = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+48)) = base.F64_add(w, aL)
	aM = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(w, aM)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	aa = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aa)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	P = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = P
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = Q
	*J(p.Add(a, v(u(c))+168)) = Q
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = T
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	ab = *I(p.Add(a, v(u(l0))+4))
	q = ab
h:
	ac = *I(p.Add(a, v(u(l0))+8))
	if q == ac {
		goto i
	}
	Fn39766(m, q, c+64, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = q + 24
	goto h
d:
	goto g
j:
	aG = Fn39775(m, c+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto c
a:
	aD = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn39775(m, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
i:
	Fn39767(m, c+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	ag = *I(p.Add(a, v(u(x))+16))
	ah = *I(p.Add(a, v(u(x))+12))
	f = ah
k:
	if f == ag {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if ai != 1 {
		goto m
	}
	E = 28
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*E)), 25, 1))) = b(F)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aj*E)), 25, 1))) = b(F)
n:
	f = f + 280
	goto k
l:
	L = c + 64
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	am = *I(p.Add(a, v(u(L))+12))
	k = am
o:
	if k == al {
		goto p
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if an != 0 {
		goto q
	}
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))) = b(ao)
q:
	k = k + 280
	goto o
m:
	G = 28
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*G)), 26, 1))) = b(K)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+ak*G)), 26, 1))) = b(K)
	goto n
p:
	Fn39771(m, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn39772(m, c+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = c + 64
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	as = *I(p.Add(a, v(u(s))+32))
	g = as
r:
	if g != ar {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	au = *I(p.Add(a, v(u(s))+68))
	l = au
t:
	if l != at {
		az = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
		Fn31897(m, az, aA)
		a = m.M
		l = l + 24
		goto t
	}
u:
	aB = Fn39774(m, c+64, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if av != 0 {
		goto e
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aw&1 != 0 {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, ax, ay)
	a = m.M
e:
	g = g + 28
	goto r
	goto u
}
func Fn39783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, V, W, X, Y, Z, z, e, n, A, o, aa, ab, q, ac i
	var ad, ae, af, x, r, ag, ah, f, C, ai, E, F, aj, G, K, ak i
	var L, al, am, k, an, ao, ap, aq, s, ar, as, g, at, au, av, aw i
	var ax, ay, l, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var t, N, O, y, P, Q, aI j
	var R, S, aJ, T, w, aK, aL, aM d
	_, _, _ = aB, aE, aG
	U = m.G0
	c = U - 208
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	m.T0[W].(func(*base.Module, i))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Y == Z {
		goto c
	}
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = t
	*J(p.Add(a, v(u(c))+48)) = t
	z = 10841320
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, v(u(c))+40)) = z
	e = c + 16
	N = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = N
	O = 9218868437227405311
	*J(p.Add(a, v(u(e))+8)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = N
	*J(p.Add(a, v(u(e))+16)) = O
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+8))
	if n == A {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = S
	*D(p.Add(a, v(u(e))+40)) = S
	*D(p.Add(a, v(u(e))+32)) = R
	o = n + 24
f:
	if o == A {
		goto d
	}
	Fn30812(m, e, o)
	a = m.M
	o = o + 24
	goto f
b:
	return
c:
	m.G0 = c + 208
	return
g:
	aJ = *D(p.Add(a, v(u(c))+24))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = base.F64_abs(T)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(aJ, w)
	aK = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aK, w)
	aL = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+48)) = base.F64_add(w, aL)
	aM = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(w, aM)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	aa = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aa)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	P = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = P
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = Q
	*J(p.Add(a, v(u(c))+168)) = Q
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = T
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	ab = *I(p.Add(a, v(u(l0))+4))
	q = ab
h:
	ac = *I(p.Add(a, v(u(l0))+8))
	if q == ac {
		goto i
	}
	Fn39776(m, q, c+64, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = q + 24
	goto h
d:
	goto g
j:
	aG = Fn39775(m, c+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto c
a:
	aD = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn39775(m, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
i:
	Fn39767(m, c+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	ag = *I(p.Add(a, v(u(x))+16))
	ah = *I(p.Add(a, v(u(x))+12))
	f = ah
k:
	if f == ag {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if ai != 1 {
		goto m
	}
	E = 28
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*E)), 25, 1))) = b(F)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aj*E)), 25, 1))) = b(F)
n:
	f = f + 280
	goto k
l:
	L = c + 64
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	am = *I(p.Add(a, v(u(L))+12))
	k = am
o:
	if k == al {
		goto p
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if an != 0 {
		goto q
	}
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))) = b(ao)
q:
	k = k + 280
	goto o
m:
	G = 28
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*G)), 26, 1))) = b(K)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+ak*G)), 26, 1))) = b(K)
	goto n
p:
	Fn39771(m, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn39772(m, c+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = c + 64
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	as = *I(p.Add(a, v(u(s))+32))
	g = as
r:
	if g != ar {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	au = *I(p.Add(a, v(u(s))+68))
	l = au
t:
	if l != at {
		az = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
		Fn31897(m, az, aA)
		a = m.M
		l = l + 24
		goto t
	}
u:
	aB = Fn39774(m, c+64, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if av != 0 {
		goto e
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aw&1 != 0 {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, ax, ay)
	a = m.M
e:
	g = g + 28
	goto r
	goto u
}
func Fn39787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, c, V, W, X, Y, Z, z, e, n, A, o, aa, ab, q, ac i
	var ad, ae, af, x, r, ag, ah, f, C, ai, E, F, aj, G, K, ak i
	var L, al, am, k, an, ao, ap, aq, s, ar, as, g, at, au, av, aw i
	var ax, ay, l, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var t, N, O, y, P, Q, aI j
	var R, S, aJ, T, w, aK, aL, aM d
	_, _, _ = aB, aE, aG
	U = m.G0
	c = U - 208
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	m.T0[W].(func(*base.Module, i))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Y == Z {
		goto c
	}
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = t
	*J(p.Add(a, v(u(c))+48)) = t
	z = 10841320
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, v(u(c))+40)) = z
	e = c + 16
	N = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = N
	O = 9218868437227405311
	*J(p.Add(a, v(u(e))+8)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = N
	*J(p.Add(a, v(u(e))+16)) = O
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+8))
	if n == A {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = S
	*D(p.Add(a, v(u(e))+40)) = S
	*D(p.Add(a, v(u(e))+32)) = R
	o = n + 24
f:
	if o == A {
		goto d
	}
	Fn30812(m, e, o)
	a = m.M
	o = o + 24
	goto f
b:
	return
c:
	m.G0 = c + 208
	return
g:
	aJ = *D(p.Add(a, v(u(c))+24))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = base.F64_abs(T)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(aJ, w)
	aK = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aK, w)
	aL = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+48)) = base.F64_add(w, aL)
	aM = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(w, aM)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	aa = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aa)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	P = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = P
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = Q
	*J(p.Add(a, v(u(c))+168)) = Q
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = T
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	ab = *I(p.Add(a, v(u(l0))+4))
	q = ab
h:
	ac = *I(p.Add(a, v(u(l0))+8))
	if q == ac {
		goto i
	}
	Fn39766(m, q, c+64, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = q + 24
	goto h
d:
	goto g
j:
	aG = Fn39775(m, c+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto c
a:
	aD = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn39775(m, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
i:
	Fn39767(m, c+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	ag = *I(p.Add(a, v(u(x))+16))
	ah = *I(p.Add(a, v(u(x))+12))
	f = ah
k:
	if f == ag {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if ai != 1 {
		goto m
	}
	E = 28
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*E)), 25, 1))) = b(F)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aj*E)), 25, 1))) = b(F)
n:
	f = f + 280
	goto k
l:
	L = c + 64
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	am = *I(p.Add(a, v(u(L))+12))
	k = am
o:
	if k == al {
		goto p
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if an != 0 {
		goto q
	}
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))) = b(ao)
q:
	k = k + 280
	goto o
m:
	G = 28
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*G)), 26, 1))) = b(K)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+ak*G)), 26, 1))) = b(K)
	goto n
p:
	Fn39771(m, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn39772(m, c+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = c + 64
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	as = *I(p.Add(a, v(u(s))+32))
	g = as
r:
	if g != ar {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	au = *I(p.Add(a, v(u(s))+68))
	l = au
t:
	if l != at {
		az = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
		Fn31897(m, az, aA)
		a = m.M
		l = l + 24
		goto t
	}
u:
	aB = Fn39774(m, c+64, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if av != 0 {
		goto e
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aw&1 != 0 {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, ax, ay)
	a = m.M
e:
	g = g + 28
	goto r
	goto u
}
func Fn39920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, t, O, f, k, P, l, w, x, y, z, g, A i
	var Q, c, B, C, D, R, S, E, h, d, e, F, G, H, K, T i
	var L, N, n, o, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	r = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = X
	*I(p.Add(a, u(b))) = 10841320
	s = 24
	base.MemoryCopy(m, b+s, l1+s, i(240))
	t = 272
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = O
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = Y
	o = b + 280
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	Fn9770(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn39945(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *I(p.Add(a, u(l0)))
	k = b - f
	P = base.I32_div_s(k, i(280))
	l = P + 1
	if 15339169 <= u(l) {
		goto e
	}
	w = q - f
	x = base.I32_div_s(w, i(280))
	y = x << 1
	if u(l) < u(y) {
		goto f
	}
	z = l
g:
	if u(x) < 7669584 {
		goto h
	}
	g = 15339168
i:
	if 15339169 <= u(g) {
		goto d
	}
	A = Fn9012(m, g*280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = A + k
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Z
	*I(p.Add(a, u(c))) = 10841320
	B = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 8))) = aa
	C = 24
	base.MemoryCopy(m, c+C, l1+C, i(240))
	D = 272
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 4))) = R
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = ab
	S = base.I32_div_s(k, i(-280))
	E = c + S*280
	h = 0
j:
	d = f + h
	if d == b {
		goto k
	}
	e = E + h
	F = 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = ac
	G = 8
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10841320
	H = 24
	base.MemoryCopy(m, e+H, d+H, i(240))
	K = 272
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+K)), 0, 4))) = T
	L = 264
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 8))) = ae
	h = h + 280
	goto j
f:
	z = y
	goto g
h:
	g = z
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = E
	N = 280
	n = c + N
	*I(p.Add(a, v(u(l0))+4)) = n
	*I(p.Add(a, v(u(l0))+8)) = A + g*N
	if f == 0 {
		o = n
		goto b
	}
	Fn9018(m, f, w)
	a = m.M
	o = n
	goto b
}
func Fn39971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, c, n, aQ, o, aR, Q, aS, aT, R, S, T, aU, U, aV, aW i
	var V, aX, aY, aZ, a0, C, W, a1, X, a2, Y, Z, e, f, D, a3 i
	var aa, a4, r, a5, ab, a6, s, ac, a7, ad, a8, a9, ae, ba, af, bb i
	var ag, bc, ah, ai, g, h, k, E, bd, aj, be, t, bf, ak, bg, w i
	var al, bh, am, bi, bj, an, bk, x, bl, ao, bm, y, ap, bn, aq, bo i
	var bp, ar, as, at, b, F, q, G, H, K, L, N, bq, au, br, bs i
	var av, aw, ax, bt, ay, bu, bv, az, bw, bx, by, bz, O, aA, aB, bA i
	var aC, aD, z, l, bB, aE, A, bC, aF, bD, bE, aG, aH, aI, bF, aJ i
	var bG, bH, aK, bI, bJ, bK, bL, P, B, bM, aL, aM, aN, aO, d i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 j
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci j
	var cj, ck, cl, cm, cn, co j
	aP = m.G0
	c = aP - 48
	m.G0 = c
	n = 1
	aQ = base.I32_div_s(l1-l0, i(20))
	switch aQ {
	case 0, 1:
		d = n
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	as = l0 + 40
	Fn39970(m, l0, l0+20, as)
	a = m.M
	at = 0
	F = l0 + 60
	G = as
	K = at
	N = at
	b = F
	q = G
	H = K
	L = N
l:
	if b == l1 {
		d = 1
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	au = 4
	br = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	bs = Fn29684(m, bq+au, br+au)
	a = m.M
	av = *I(p.Add(a, v(u(q))+16))
	aw = *I(p.Add(a, v(u(b))+16))
	if bs != 0 {
		goto m
	}
	ax = 4
	bt = Fn29683(m, aw+ax, av+ax)
	a = m.M
	O = bt
d:
	if O == 0 {
		aN = L
		goto e
	}
	aA = 16
	aB = c + aA
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = bA
	aC = 8
	aD = c + aC
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = cj
	ck = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ck
	z = H
n:
	l = l0 + z
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+76)), 0, 4))) = bB
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+68)), 0, 8))) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+60)), 0, 8))) = cm
	if z != -40 {
		goto o
	}
	B = l0
p:
	cn = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = cn
	bM = *I(p.Add(a, u(aB)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+16)), 0, 4))) = bM
	aL = 8
	co = *J(p.Add(a, u(aD)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B+aL)), 0, 8))) = co
	aM = L + 1
	if aM != aL {
		aN = aM
		goto e
	}
	d = base.B2i32(b+20 == l1)
a:
	m.G0 = c + 48
	return d
i:
	Fn39970(m, l0, l0+20, l1+-20)
	a = m.M
	d = n
	goto a
k:
	g = l0 + 20
	h = l0 + 40
	k = l0 + 60
	E = l1 + -20
	bd = m.G0
	aj = bd - 96
	m.G0 = aj
	Fn39967(m, l0, g, h, k)
	a = m.M
	be = Fn39966(m, E, k)
	a = m.M
	if be == 0 {
		goto b
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(k))) = b4
	t = l0 + 76
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ak = l1 + -4
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(t))) = bg
	w = l0 + 68
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	al = l1 + -12
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(w))) = b6
	*J(p.Add(a, u(E))) = b3
	*I(p.Add(a, u(ak))) = bf
	*J(p.Add(a, u(al))) = b5
	bh = Fn39966(m, k, h)
	a = m.M
	if bh == 0 {
		goto b
	}
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	b8 = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(h))) = b8
	am = l0 + 56
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bj = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(am))) = bj
	an = l0 + 48
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ca = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(an))) = ca
	*J(p.Add(a, u(k))) = b7
	*I(p.Add(a, u(t))) = bi
	*J(p.Add(a, u(w))) = b9
	bk = Fn39966(m, h, g)
	a = m.M
	if bk == 0 {
		goto b
	}
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	cc = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(g))) = cc
	x = l0 + 36
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ao = l0 + 56
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(x))) = bm
	y = l0 + 28
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ap = l0 + 48
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(y))) = ce
	*J(p.Add(a, u(h))) = cb
	*I(p.Add(a, u(ao))) = bl
	*J(p.Add(a, u(ap))) = cd
	bn = Fn39966(m, g, l0)
	a = m.M
	if bn == 0 {
		goto b
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cg = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(l0))) = cg
	aq = l0 + 16
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bp = *I(p.Add(a, u(x)))
	*I(p.Add(a, u(aq))) = bp
	ar = l0 + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	ci = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(ar))) = ci
	*J(p.Add(a, u(g))) = cf
	*I(p.Add(a, u(x))) = bo
	*J(p.Add(a, u(y))) = ch
b:
	m.G0 = aj + 96
	d = n
	goto a
j:
	e = l0 + 20
	f = l0 + 40
	D = l1 + -20
	a3 = m.G0
	aa = a3 - 80
	m.G0 = aa
	Fn39970(m, l0, e, f)
	a = m.M
	a4 = Fn39966(m, D, f)
	a = m.M
	if a4 == 0 {
		goto c
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, u(f))) = bS
	r = l0 + 56
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ab = l1 + -4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(r))) = a6
	s = l0 + 48
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ac = l1 + -12
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(s))) = bU
	*J(p.Add(a, u(D))) = bR
	*I(p.Add(a, u(ab))) = a5
	*J(p.Add(a, u(ac))) = bT
	a7 = Fn39966(m, f, e)
	a = m.M
	if a7 == 0 {
		goto c
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bW = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(e))) = bW
	ad = l0 + 36
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a9 = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(ad))) = a9
	ae = l0 + 28
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	bY = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(ae))) = bY
	*J(p.Add(a, u(f))) = bV
	*I(p.Add(a, u(r))) = a8
	*J(p.Add(a, u(s))) = bX
	ba = Fn39966(m, e, l0)
	a = m.M
	if ba == 0 {
		goto c
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b0 = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(l0))) = b0
	af = l0 + 16
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = l0 + 36
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(af))) = bc
	ah = l0 + 8
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 28
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, u(ah))) = b2
	*J(p.Add(a, u(e))) = bZ
	*I(p.Add(a, u(ag))) = bb
	*J(p.Add(a, u(ai))) = b1
c:
	m.G0 = aa + 80
	d = n
	goto a
h:
	o = l1 + -20
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	Q = 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aT = Fn29684(m, aR+Q, aS+Q)
	a = m.M
	R = *I(p.Add(a, v(u(l0))+16))
	S = *I(p.Add(a, v(u(o))+16))
	if aT != 0 {
		goto q
	}
	T = 4
	aU = Fn29683(m, S+T, R+T)
	a = m.M
	C = aU
f:
	if C == 0 {
		d = n
		goto a
	}
	bN = *J(p.Add(a, u(l0)))
	bO = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(l0))) = bO
	W = l0 + 16
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = l1 + -4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(W))) = a2
	Y = l0 + 8
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	Z = l1 + -12
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = bQ
	*J(p.Add(a, u(o))) = bN
	*I(p.Add(a, u(X))) = a1
	*J(p.Add(a, u(Z))) = bP
	d = n
	goto a
q:
	U = 24
	aV = Fn29687(m, S+U, R+U)
	a = m.M
	if aV == 0 {
		aW = *I(p.Add(a, v(u(o))+16))
		V = 24
		aX = *I(p.Add(a, v(u(l0))+16))
		aY = Fn29606(m, aW+V, aX+V)
		a = m.M
		C = aY
		goto f
	}
	aZ = *I(p.Add(a, u(o)))
	a0 = *I(p.Add(a, u(l0)))
	C = base.B2i32(u(aZ) < u(a0))
	goto f
e:
	aO = 20
	F = b + aO
	G = b
	K = H + aO
	N = aN
	b = F
	q = G
	H = K
	L = N
	goto l
m:
	ay = 24
	bu = Fn29687(m, aw+ay, av+ay)
	a = m.M
	if bu == 0 {
		bv = *I(p.Add(a, v(u(b))+16))
		az = 24
		bw = *I(p.Add(a, v(u(q))+16))
		bx = Fn29606(m, bv+az, bw+az)
		a = m.M
		O = bx
		goto d
	}
	by = *I(p.Add(a, u(b)))
	bz = *I(p.Add(a, u(q)))
	O = base.B2i32(u(by) < u(bz))
	goto d
r:
	B = l0 + aE + 60
	goto p
o:
	aE = z + -20
	A = l + 20
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = 4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	bE = Fn29684(m, bC+aF, bD+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(A))+16))
	aH = *I(p.Add(a, v(u(c))+16))
	if bE != 0 {
		goto s
	}
	aI = 4
	bF = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	P = bF
g:
	if P != 0 {
		z = aE
		goto n
	}
	goto r
s:
	aJ = 24
	bG = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if bG == 0 {
		bH = *I(p.Add(a, v(u(c))+16))
		aK = 24
		bI = *I(p.Add(a, v(u(A))+16))
		bJ = Fn29606(m, bH+aK, bI+aK)
		a = m.M
		P = bJ
		goto g
	}
	bK = *I(p.Add(a, u(c)))
	bL = *I(p.Add(a, u(A)))
	P = base.B2i32(u(bK) < u(bL))
	goto g
}
func Fn39983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, f, G, g, h, b, H, k, K, l, c, n, L, o, N, O i
	var q, r, s, P, t, Q, w, x, y, z, A, R, d, S, B, C i
	var e, T, U, D, V, E i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am, an, ao, ap j
	F = m.G0
	f = F - 128
	m.G0 = f
	G = Fn39979(m, l3, l1, l0)
	a = m.M
	g = Fn39979(m, l3, l2, l1)
	a = m.M
	if G != 0 {
		if g == 0 {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = aj
			z = 16
			A = l0 + z
			R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			d = l1 + z
			S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(A))) = S
			B = 8
			C = l0 + B
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			e = l1 + B
			al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, u(C))) = al
			*J(p.Add(a, u(l1))) = ai
			*I(p.Add(a, u(d))) = R
			*J(p.Add(a, u(e))) = ak
			T = Fn39979(m, l3, l2, l1)
			a = m.M
			if T == 0 {
			} else {
				am = *J(p.Add(a, u(l1)))
				an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = an
				U = *I(p.Add(a, u(d)))
				D = l2 + 16
				V = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
				*I(p.Add(a, u(d))) = V
				ao = *J(p.Add(a, u(e)))
				E = l2 + 8
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				*J(p.Add(a, u(e))) = ap
				*J(p.Add(a, u(l2))) = am
				*I(p.Add(a, u(D))) = U
				*J(p.Add(a, u(E))) = ao
			}
		} else {
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			af = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = af
			r = 16
			s = l0 + r
			P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			t = l2 + r
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			*I(p.Add(a, u(s))) = Q
			w = 8
			x = l0 + w
			ag = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			y = l2 + w
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			*J(p.Add(a, u(x))) = ah
			*J(p.Add(a, u(l2))) = ae
			*I(p.Add(a, u(t))) = P
			*J(p.Add(a, u(y))) = ag
		}
	} else {
		if g == 0 {
		} else {
			W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = X
			h = 16
			b = l1 + h
			H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			k = l2 + h
			K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(b))) = K
			l = 8
			c = l1 + l
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			n = l2 + l
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, u(c))) = Z
			*J(p.Add(a, u(l2))) = W
			*I(p.Add(a, u(k))) = H
			*J(p.Add(a, u(n))) = Y
			L = Fn39979(m, l3, l1, l0)
			a = m.M
			if L == 0 {
			} else {
				aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ab = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ab
				o = l0 + 16
				N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				O = *I(p.Add(a, u(b)))
				*I(p.Add(a, u(o))) = O
				q = l0 + 8
				ac = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				ad = *J(p.Add(a, u(c)))
				*J(p.Add(a, u(q))) = ad
				*J(p.Add(a, u(l1))) = aa
				*I(p.Add(a, u(b))) = N
				*J(p.Add(a, u(c))) = ac
			}
		}
	}
	m.G0 = f + 128
	return
}
func Fn40059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, c, ac, ad, ae, af, k, r, s, H, J, t, w, ag, K, ah i
	var ai, L, x, y, aj, e, ak, N, O, P, z, A, Q, R, C, h i
	var E, l, j, S, al, f, n, am, T, an, ao, F, ap, aq, U, ar i
	var V, G, o, as, at, W, au, av, aw, ax, g, ay, az, aA, aB, aC i
	var X i
	var Y, aD, aE, Z, aF, aG, q, aH, aI, aa d
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if ac == ad {
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 268, 1))))
	if ae != 1 {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 270, 1))))
	if af&1 != 0 {
		goto b
	}
	k = l2 + 16
	r = 0
	Y = *D(p.Add(a, v(u(l1))+8))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_ge(Y, aD) == r {
		s = r
		goto d
	}
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	if base.F64_le(Y, aE) == 0 {
		s = r
		goto d
	}
	Z = *D(p.Add(a, v(u(l1))+16))
	aF = *D(p.Add(a, v(u(k))+16))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	s = base.F64_ge(Z, aF) & base.F64_le(Z, aG)
d:
	if s == 0 {
		goto b
	}
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(H)
	*I(p.Add(a, v(u(c))+8)) = H
	J = *I(p.Add(a, u(l2)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	w = *I(p.Add(a, v(u(l2))+64))
	if t != w {
		goto f
	}
	ag = *I(p.Add(a, v(u(l2))+4))
	L = ag
g:
	x = J
h:
	y = x + 24
	if y == L {
		goto c
	}
	aj = Fn30696(m, l1, x, y, c+8)
	a = m.M
	if aj != 0 {
		x = y
		goto h
	}
c:
	W = i(*B(p.Add(a, v(u(c))+12)))
	if W != 0 {
		goto i
	}
	au = *I(p.Add(a, v(u(c))+8))
	if au == 0 {
		goto b
	}
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = *I(p.Add(a, v(u(l1))+264))
	g = aw + ax*280
	if W == 0 {
		goto j
	}
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 268, 1))) = b(ay)
j:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 1))))
	if az != 1 {
		goto k
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 272, 4)))
	*I(p.Add(a, v(u(g))+272)) = aA + -1
b:
	m.G0 = c + 16
	return
l:
	q = *D(p.Add(a, v(u(l1))+8))
	e = w
m:
	if e == t {
		goto c
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	if ak != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(e))+64))
	O = *I(p.Add(a, v(u(e))+68))
	if O <= N {
		goto a
	}
	aH = *D(p.Add(a, v(u(e))+24))
	if base.F64_ge(q, aH) == 0 {
		goto a
	}
	aI = *D(p.Add(a, v(u(e))+48))
	if base.F64_le(q, aI) == 0 {
		goto a
	}
	P = 24
	z = O * P
	A = *I(p.Add(a, u(l2)))
	Q = N * P
	R = A + Q
	C = *I(p.Add(a, u(e)))
	if C == 0 {
		goto n
	}
	h = R
	E = z - Q
o:
	if E == 0 {
		goto a
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.B2i32(C == 1)&base.F64_lt(q, aa) != 0 {
		goto a
	}
	if base.B2i32(C == -1)&base.F64_gt(q, aa) != 0 {
		goto a
	}
	l = h + 24
	j = c + 8
	S = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(S)
	*B(p.Add(a, v(u(f))+14)) = b(S)
	n = Fn30697(m, l1, h, l, j, f+15, f+14)
	a = m.M
	switch n + 1 {
	case 0, 2:
		goto p
	case 1:
		goto e
	default:
	}
	ao = Fn29558(m, h, l, l1)
	a = m.M
	F = ao
q:
	if F == 0 {
		goto r
	}
	if F*n < 1 {
		goto e
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(j))) = ap + n
e:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 1))))
	V = aq ^ 1
s:
	m.G0 = f + 16
	if V&1 != 0 {
		h = l
		E = E + -24
		goto o
	}
	goto c
f:
	K = *I(p.Add(a, v(u(l2))+4))
	ah = base.I32_div_s(K-J, i(24))
	ai = base.I32_div_s(t-w, i(-96))
	if 15 < u(ah+ai) {
		goto l
	}
	L = K
	goto g
a:
	e = e + 96
	goto m
n:
	G = R
t:
	o = G + 24
	as = base.B2i32(o == A+z+24)
	if o == A+z+24 {
		goto u
	}
	at = Fn30696(m, l1, G, o, c+8)
	a = m.M
	if at != 0 {
		G = o
		goto t
	}
u:
	if as == 0 {
		goto c
	}
	goto a
r:
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = U
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 1))) = b(ar)
	V = U
	goto s
p:
	am = i(*B(p.Add(a, v(u(f))+15)))
	if am != 0 {
		goto v
	}
	T = l
w:
	an = Fn30698(m, l1, T, n)
	a = m.M
	F = an
	goto q
v:
	T = h
	goto w
k:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 77, 1))))
	if aB == 1 {
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 272, 4)))
		*I(p.Add(a, v(u(g))+272)) = aC + 1
		goto b
	}
	X = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 272, 4))) = X
	*B(p.Add(a, v(u(g))+270)) = b(X)
	goto b
}
func Fn40174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, t, O, f, k, P, l, w, x, y, z, g, A i
	var Q, c, B, C, D, R, S, E, h, d, e, F, G, H, K, T i
	var L, N, n, o, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	r = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = X
	*I(p.Add(a, u(b))) = 10841392
	s = 24
	base.MemoryCopy(m, b+s, l1+s, i(240))
	t = 272
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = O
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = Y
	o = b + 280
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	Fn9770(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn40196(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *I(p.Add(a, u(l0)))
	k = b - f
	P = base.I32_div_s(k, i(280))
	l = P + 1
	if 15339169 <= u(l) {
		goto e
	}
	w = q - f
	x = base.I32_div_s(w, i(280))
	y = x << 1
	if u(l) < u(y) {
		goto f
	}
	z = l
g:
	if u(x) < 7669584 {
		goto h
	}
	g = 15339168
i:
	if 15339169 <= u(g) {
		goto d
	}
	A = Fn9012(m, g*280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = A + k
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Z
	*I(p.Add(a, u(c))) = 10841392
	B = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 8))) = aa
	C = 24
	base.MemoryCopy(m, c+C, l1+C, i(240))
	D = 272
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 4))) = R
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = ab
	S = base.I32_div_s(k, i(-280))
	E = c + S*280
	h = 0
j:
	d = f + h
	if d == b {
		goto k
	}
	e = E + h
	F = 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8))) = ac
	G = 8
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10841392
	H = 24
	base.MemoryCopy(m, e+H, d+H, i(240))
	K = 272
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+K)), 0, 4))) = T
	L = 264
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 8))) = ae
	h = h + 280
	goto j
f:
	z = y
	goto g
h:
	g = z
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = E
	N = 280
	n = c + N
	*I(p.Add(a, v(u(l0))+4)) = n
	*I(p.Add(a, v(u(l0))+8)) = A + g*N
	if f == 0 {
		o = n
		goto b
	}
	Fn9018(m, f, w)
	a = m.M
	o = n
	goto b
}
func Fn40226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, c, n, aQ, o, aR, Q, aS, aT, R, S, T, aU, U, aV, aW i
	var V, aX, aY, aZ, a0, C, W, a1, X, a2, Y, Z, e, f, D, a3 i
	var aa, a4, r, a5, ab, a6, s, ac, a7, ad, a8, a9, ae, ba, af, bb i
	var ag, bc, ah, ai, g, h, k, E, bd, aj, be, t, bf, ak, bg, w i
	var al, bh, am, bi, bj, an, bk, x, bl, ao, bm, y, ap, bn, aq, bo i
	var bp, ar, as, at, b, F, q, G, H, K, L, N, bq, au, br, bs i
	var av, aw, ax, bt, ay, bu, bv, az, bw, bx, by, bz, O, aA, aB, bA i
	var aC, aD, z, l, bB, aE, A, bC, aF, bD, bE, aG, aH, aI, bF, aJ i
	var bG, bH, aK, bI, bJ, bK, bL, P, B, bM, aL, aM, aN, aO, d i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 j
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci j
	var cj, ck, cl, cm, cn, co j
	aP = m.G0
	c = aP - 48
	m.G0 = c
	n = 1
	aQ = base.I32_div_s(l1-l0, i(20))
	switch aQ {
	case 0, 1:
		d = n
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	as = l0 + 40
	Fn40225(m, l0, l0+20, as)
	a = m.M
	at = 0
	F = l0 + 60
	G = as
	K = at
	N = at
	b = F
	q = G
	H = K
	L = N
l:
	if b == l1 {
		d = 1
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	au = 4
	br = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	bs = Fn29684(m, bq+au, br+au)
	a = m.M
	av = *I(p.Add(a, v(u(q))+16))
	aw = *I(p.Add(a, v(u(b))+16))
	if bs != 0 {
		goto m
	}
	ax = 4
	bt = Fn29683(m, aw+ax, av+ax)
	a = m.M
	O = bt
d:
	if O == 0 {
		aN = L
		goto e
	}
	aA = 16
	aB = c + aA
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = bA
	aC = 8
	aD = c + aC
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = cj
	ck = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ck
	z = H
n:
	l = l0 + z
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+76)), 0, 4))) = bB
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+68)), 0, 8))) = cl
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+60)), 0, 8))) = cm
	if z != -40 {
		goto o
	}
	B = l0
p:
	cn = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = cn
	bM = *I(p.Add(a, u(aB)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+16)), 0, 4))) = bM
	aL = 8
	co = *J(p.Add(a, u(aD)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B+aL)), 0, 8))) = co
	aM = L + 1
	if aM != aL {
		aN = aM
		goto e
	}
	d = base.B2i32(b+20 == l1)
a:
	m.G0 = c + 48
	return d
i:
	Fn40225(m, l0, l0+20, l1+-20)
	a = m.M
	d = n
	goto a
k:
	g = l0 + 20
	h = l0 + 40
	k = l0 + 60
	E = l1 + -20
	bd = m.G0
	aj = bd - 96
	m.G0 = aj
	Fn40222(m, l0, g, h, k)
	a = m.M
	be = Fn40221(m, E, k)
	a = m.M
	if be == 0 {
		goto b
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(k))) = b4
	t = l0 + 76
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ak = l1 + -4
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(t))) = bg
	w = l0 + 68
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	al = l1 + -12
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(w))) = b6
	*J(p.Add(a, u(E))) = b3
	*I(p.Add(a, u(ak))) = bf
	*J(p.Add(a, u(al))) = b5
	bh = Fn40221(m, k, h)
	a = m.M
	if bh == 0 {
		goto b
	}
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	b8 = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(h))) = b8
	am = l0 + 56
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bj = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(am))) = bj
	an = l0 + 48
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ca = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(an))) = ca
	*J(p.Add(a, u(k))) = b7
	*I(p.Add(a, u(t))) = bi
	*J(p.Add(a, u(w))) = b9
	bk = Fn40221(m, h, g)
	a = m.M
	if bk == 0 {
		goto b
	}
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	cc = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(g))) = cc
	x = l0 + 36
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ao = l0 + 56
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(x))) = bm
	y = l0 + 28
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ap = l0 + 48
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(y))) = ce
	*J(p.Add(a, u(h))) = cb
	*I(p.Add(a, u(ao))) = bl
	*J(p.Add(a, u(ap))) = cd
	bn = Fn40221(m, g, l0)
	a = m.M
	if bn == 0 {
		goto b
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cg = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(l0))) = cg
	aq = l0 + 16
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bp = *I(p.Add(a, u(x)))
	*I(p.Add(a, u(aq))) = bp
	ar = l0 + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	ci = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(ar))) = ci
	*J(p.Add(a, u(g))) = cf
	*I(p.Add(a, u(x))) = bo
	*J(p.Add(a, u(y))) = ch
b:
	m.G0 = aj + 96
	d = n
	goto a
j:
	e = l0 + 20
	f = l0 + 40
	D = l1 + -20
	a3 = m.G0
	aa = a3 - 80
	m.G0 = aa
	Fn40225(m, l0, e, f)
	a = m.M
	a4 = Fn40221(m, D, f)
	a = m.M
	if a4 == 0 {
		goto c
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, u(f))) = bS
	r = l0 + 56
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ab = l1 + -4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(r))) = a6
	s = l0 + 48
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ac = l1 + -12
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(s))) = bU
	*J(p.Add(a, u(D))) = bR
	*I(p.Add(a, u(ab))) = a5
	*J(p.Add(a, u(ac))) = bT
	a7 = Fn40221(m, f, e)
	a = m.M
	if a7 == 0 {
		goto c
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bW = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(e))) = bW
	ad = l0 + 36
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a9 = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(ad))) = a9
	ae = l0 + 28
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	bY = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(ae))) = bY
	*J(p.Add(a, u(f))) = bV
	*I(p.Add(a, u(r))) = a8
	*J(p.Add(a, u(s))) = bX
	ba = Fn40221(m, e, l0)
	a = m.M
	if ba == 0 {
		goto c
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b0 = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(l0))) = b0
	af = l0 + 16
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = l0 + 36
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(af))) = bc
	ah = l0 + 8
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 28
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, u(ah))) = b2
	*J(p.Add(a, u(e))) = bZ
	*I(p.Add(a, u(ag))) = bb
	*J(p.Add(a, u(ai))) = b1
c:
	m.G0 = aa + 80
	d = n
	goto a
h:
	o = l1 + -20
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	Q = 4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aT = Fn29684(m, aR+Q, aS+Q)
	a = m.M
	R = *I(p.Add(a, v(u(l0))+16))
	S = *I(p.Add(a, v(u(o))+16))
	if aT != 0 {
		goto q
	}
	T = 4
	aU = Fn29683(m, S+T, R+T)
	a = m.M
	C = aU
f:
	if C == 0 {
		d = n
		goto a
	}
	bN = *J(p.Add(a, u(l0)))
	bO = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(l0))) = bO
	W = l0 + 16
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = l1 + -4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(W))) = a2
	Y = l0 + 8
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	Z = l1 + -12
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = bQ
	*J(p.Add(a, u(o))) = bN
	*I(p.Add(a, u(X))) = a1
	*J(p.Add(a, u(Z))) = bP
	d = n
	goto a
q:
	U = 24
	aV = Fn29687(m, S+U, R+U)
	a = m.M
	if aV == 0 {
		aW = *I(p.Add(a, v(u(o))+16))
		V = 24
		aX = *I(p.Add(a, v(u(l0))+16))
		aY = Fn29606(m, aW+V, aX+V)
		a = m.M
		C = aY
		goto f
	}
	aZ = *I(p.Add(a, u(o)))
	a0 = *I(p.Add(a, u(l0)))
	C = base.B2i32(u(aZ) < u(a0))
	goto f
e:
	aO = 20
	F = b + aO
	G = b
	K = H + aO
	N = aN
	b = F
	q = G
	H = K
	L = N
	goto l
m:
	ay = 24
	bu = Fn29687(m, aw+ay, av+ay)
	a = m.M
	if bu == 0 {
		bv = *I(p.Add(a, v(u(b))+16))
		az = 24
		bw = *I(p.Add(a, v(u(q))+16))
		bx = Fn29606(m, bv+az, bw+az)
		a = m.M
		O = bx
		goto d
	}
	by = *I(p.Add(a, u(b)))
	bz = *I(p.Add(a, u(q)))
	O = base.B2i32(u(by) < u(bz))
	goto d
r:
	B = l0 + aE + 60
	goto p
o:
	aE = z + -20
	A = l + 20
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = 4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	bE = Fn29684(m, bC+aF, bD+aF)
	a = m.M
	aG = *I(p.Add(a, v(u(A))+16))
	aH = *I(p.Add(a, v(u(c))+16))
	if bE != 0 {
		goto s
	}
	aI = 4
	bF = Fn29683(m, aH+aI, aG+aI)
	a = m.M
	P = bF
g:
	if P != 0 {
		z = aE
		goto n
	}
	goto r
s:
	aJ = 24
	bG = Fn29687(m, aH+aJ, aG+aJ)
	a = m.M
	if bG == 0 {
		bH = *I(p.Add(a, v(u(c))+16))
		aK = 24
		bI = *I(p.Add(a, v(u(A))+16))
		bJ = Fn29606(m, bH+aK, bI+aK)
		a = m.M
		P = bJ
		goto g
	}
	bK = *I(p.Add(a, u(c)))
	bL = *I(p.Add(a, u(A)))
	P = base.B2i32(u(bK) < u(bL))
	goto g
}
func Fn40238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, f, G, g, h, b, H, k, K, l, c, n, L, o, N, O i
	var q, r, s, P, t, Q, w, x, y, z, A, R, d, S, B, C i
	var e, T, U, D, V, E i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am, an, ao, ap j
	F = m.G0
	f = F - 128
	m.G0 = f
	G = Fn40234(m, l3, l1, l0)
	a = m.M
	g = Fn40234(m, l3, l2, l1)
	a = m.M
	if G != 0 {
		if g == 0 {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = aj
			z = 16
			A = l0 + z
			R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			d = l1 + z
			S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(A))) = S
			B = 8
			C = l0 + B
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			e = l1 + B
			al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, u(C))) = al
			*J(p.Add(a, u(l1))) = ai
			*I(p.Add(a, u(d))) = R
			*J(p.Add(a, u(e))) = ak
			T = Fn40234(m, l3, l2, l1)
			a = m.M
			if T == 0 {
			} else {
				am = *J(p.Add(a, u(l1)))
				an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = an
				U = *I(p.Add(a, u(d)))
				D = l2 + 16
				V = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
				*I(p.Add(a, u(d))) = V
				ao = *J(p.Add(a, u(e)))
				E = l2 + 8
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				*J(p.Add(a, u(e))) = ap
				*J(p.Add(a, u(l2))) = am
				*I(p.Add(a, u(D))) = U
				*J(p.Add(a, u(E))) = ao
			}
		} else {
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			af = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = af
			r = 16
			s = l0 + r
			P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			t = l2 + r
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			*I(p.Add(a, u(s))) = Q
			w = 8
			x = l0 + w
			ag = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			y = l2 + w
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			*J(p.Add(a, u(x))) = ah
			*J(p.Add(a, u(l2))) = ae
			*I(p.Add(a, u(t))) = P
			*J(p.Add(a, u(y))) = ag
		}
	} else {
		if g == 0 {
		} else {
			W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = X
			h = 16
			b = l1 + h
			H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			k = l2 + h
			K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(b))) = K
			l = 8
			c = l1 + l
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			n = l2 + l
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, u(c))) = Z
			*J(p.Add(a, u(l2))) = W
			*I(p.Add(a, u(k))) = H
			*J(p.Add(a, u(n))) = Y
			L = Fn40234(m, l3, l1, l0)
			a = m.M
			if L == 0 {
			} else {
				aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ab = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ab
				o = l0 + 16
				N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				O = *I(p.Add(a, u(b)))
				*I(p.Add(a, u(o))) = O
				q = l0 + 8
				ac = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				ad = *J(p.Add(a, u(c)))
				*J(p.Add(a, u(q))) = ad
				*J(p.Add(a, u(l1))) = aa
				*I(p.Add(a, u(b))) = N
				*J(p.Add(a, u(c))) = ac
			}
		}
	}
	m.G0 = f + 128
	return
}
func Fn40375(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aj, c, k, n, ak, A, al, am, C, an, ao, ap, o, aq, E, F i
	var q, h, g, G, r, s, ar, t, H, as, e, K, L, N, at, O i
	var w, au, av, aw, ax, l, x, ay, az, P, Q, aA, R, f, S, T i
	var U, V, W, X i
	var aB, Y, y, z, aC, aD, aE, aF, Z, aG, aa, ab, ac, ad, aH, aI d
	var aJ, aK, aL, ae, af, ag d
	var ah, ai, aM j
	_, _ = aw, ay
	aj = m.G0
	c = aj - 80
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == n {
		goto b
	}
	if k+24 != n {
		goto b
	}
	aB = Fn40366(m, k, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ag = aB
d:
	m.G0 = c + 80
	return ag
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	al = *I(p.Add(a, u(l1)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 44, 4)))
	C = m.T0[am].(func(*base.Module, i) i)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn32197(m, c, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = ah
	ap = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = ah
	o = Fn40461(m, c+60, k, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ai = 9221120237041090560
	*J(p.Add(a, v(u(c))+24)) = ai
	*J(p.Add(a, v(u(c))+16)) = ai
	*I(p.Add(a, v(u(c))+8)) = 10841320
	E = 0
	F = base.B2i32(u(C) < 2)
	if u(C) < 2 {
		goto e
	}
	q = 24
f:
	Y = math.Float64frombits(v(0x7ff8000000000000))
	h = A
	g = A
	G = 1
	r = 0
	s = E
	y = Y
	z = Y
g:
	if g == ap {
		l = r
		x = s
		ac = y
		ad = z
		goto h
	}
	*I(p.Add(a, v(u(c))+56)) = 1
	*I(p.Add(a, v(u(c))+48)) = h
	*I(p.Add(a, v(u(c))+52)) = q + h
	Fn40635(m, o, c+48, c+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+52)) = g + q
	*I(p.Add(a, v(u(c))+48)) = g
	t = 48
	H = c + t
	as = m.G0
	e = as - t
	m.G0 = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aC
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aD
	L = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = L
	*I(p.Add(a, u(e))) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = aF
	Z = Fn40483(m, c+8, e, e+24)
	a = m.M
	m.G0 = e + t
	aG = *D(p.Add(a, v(u(c))+40))
	if (G|base.F64_lt(Z, aG))&1 == 0 {
		V = r
		W = s
		ae = y
		af = z
		goto c
	}
	*D(p.Add(a, v(u(c))+40)) = Z
	aa = *D(p.Add(a, v(u(c))+24))
	ab = *D(p.Add(a, v(u(c))+16))
	at = m.G0
	O = 16
	w = at - O
	m.G0 = w
	au = Fn29441(m, c+40, c+72, w+15)
	a = m.M
	m.G0 = w + O
	if au == 0 {
		V = g
		W = F
		ae = ab
		af = aa
		goto c
	}
	l = h
	x = F
	ac = ab
	ad = aa
h:
	ay = Fn40475(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+24)) = ad
	*D(p.Add(a, v(u(c))+16)) = ac
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+8)) = 10841320
	*B(p.Add(a, v(u(c))+36)) = b(x)
	*I(p.Add(a, v(u(c))+60)) = l
	if x&1 != 0 {
		goto j
	}
	P = 24
k:
	*I(p.Add(a, v(u(c))+64)) = l + P
	Q = c + 60
	aA = m.G0
	R = 48
	f = aA - R
	m.G0 = f
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aI
	T = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = T
	*I(p.Add(a, u(f))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = aK
	aL = Fn40483(m, c+8, f, f+24)
	a = m.M
	m.G0 = f + R
	ag = aL
	goto d
a:
	return d(0)
e:
	q = E
	goto f
c:
	X = 24
	h = h + X
	g = g + X
	G = 0
	r = V
	s = W
	y = ae
	z = af
	goto g
i:
	av = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn40475(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
j:
	P = 0
	goto k
}
func Fn40885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, T, c, z, A, C, g, E, U, e, q, V, h, k, W, F i
	var G, X, Y, Z, aa, f, ab, ac, r, n, ad, H, ae, o, s, t i
	var w, x, y, K, af, ag, ah, L, N, ai, aj, O, P, ak, Q, R i
	var S i
	var al, am, an, ao, ap, aq, ar, as j
	var at, au d
	_, _ = W, Z
	l = 0
	T = m.G0
	c = T - 128
	m.G0 = c
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = al
	z = 8
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l3+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 8))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l
	*J(p.Add(a, v(u(l0))+16)) = 0
	A = l2 - l1
	C = 24
	g = base.I32_div_s(A, C)
	if A < C {
		Q = l
		R = l
		S = l
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	*J(p.Add(a, v(u(c))+116)) = 0
	E = Fn40417(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = c + 116
	q = 0
	V = m.G0
	h = V - 16
	m.G0 = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = g
	*I(p.Add(a, v(u(h))+8)) = e
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if k == q {
		goto b
	}
	if k == q {
		goto b
	}
	F = q - k
	if F == 0 {
		goto b
	}
	base.MemoryCopy(m, E, k, F)
b:
	G = 0
	*I(p.Add(a, v(u(h))+4)) = G
	if k == G {
		goto e
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, X, Y*24)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = g
	*I(p.Add(a, u(e))) = E
	Z = Fn40903(m, h+4)
	a = m.M
	m.G0 = h + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = an
	aa = 0
	*B(p.Add(a, v(u(c))+104)) = b(aa)
	ao = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+88)) = ao
	f = l1
f:
	if f == l2 {
		goto g
	}
	Fn40889(m, c+56, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*I(p.Add(a, v(u(c))+24)) = f
	*D(p.Add(a, v(u(c))+16)) = au
	*D(p.Add(a, v(u(c))+8)) = at
	ac = *I(p.Add(a, v(u(c))+116))
	r = *I(p.Add(a, v(u(c))+120))
	n = ac + r*24
	ad = *I(p.Add(a, v(u(c))+124))
	if r == ad {
		goto h
	}
	ap = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ap
	H = 16
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+H)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = ar
	*I(p.Add(a, v(u(c))+120)) = r + 1
i:
	f = f + 24
	goto f
c:
	*I(p.Add(a, v(u(l0))+20)) = Q
	*I(p.Add(a, v(u(l0))+16)) = R
	*I(p.Add(a, v(u(l0))+24)) = S
	m.G0 = c + 128
	return l0
d:
	aj = *I(p.Add(a, v(u(c))+40))
	O = c + 116
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if P == 0 {
		goto j
	}
	ak = *I(p.Add(a, u(O)))
	Fn9018(m, ak, P*24)
	a = m.M
j:
	Q = t
	R = g
	S = aj
	goto c
a:
	ah = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = c + 116
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if N == 0 {
		goto k
	}
	ai = *I(p.Add(a, u(L)))
	Fn9018(m, ai, N*24)
	a = m.M
k:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	return 0
g:
	s = 8
	w = 0
	y = 1
	o = s
	t = w
	x = y
l:
	if u(g) <= u(o) {
		goto m
	}
	s = o << 3
	w = t + 1
	y = o
	o = s
	t = w
	x = y
	goto l
h:
	Fn40420(m, c+48, c+116, n, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto i
m:
	*I(p.Add(a, v(u(c))+48)) = x
	*I(p.Add(a, v(u(c))+52)) = i(u(x) >> 2)
	K = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+4)) = K
	af = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, u(c))) = K + af*24
	Fn40890(m, c+8, c+4, c, c+56, g, c+48, l0, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn41667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, f, G, g, h, b, H, k, K, l, c, n, L, o, N, O i
	var q, r, s, P, t, Q, w, x, y, z, A, R, d, S, B, C i
	var e, T, U, D, V, E i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am, an, ao, ap j
	F = m.G0
	f = F - 128
	m.G0 = f
	G = Fn41663(m, l3, l1, l0)
	a = m.M
	g = Fn41663(m, l3, l2, l1)
	a = m.M
	if G != 0 {
		if g == 0 {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = aj
			z = 16
			A = l0 + z
			R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			d = l1 + z
			S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(A))) = S
			B = 8
			C = l0 + B
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			e = l1 + B
			al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, u(C))) = al
			*J(p.Add(a, u(l1))) = ai
			*I(p.Add(a, u(d))) = R
			*J(p.Add(a, u(e))) = ak
			T = Fn41663(m, l3, l2, l1)
			a = m.M
			if T == 0 {
			} else {
				am = *J(p.Add(a, u(l1)))
				an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = an
				U = *I(p.Add(a, u(d)))
				D = l2 + 16
				V = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
				*I(p.Add(a, u(d))) = V
				ao = *J(p.Add(a, u(e)))
				E = l2 + 8
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				*J(p.Add(a, u(e))) = ap
				*J(p.Add(a, u(l2))) = am
				*I(p.Add(a, u(D))) = U
				*J(p.Add(a, u(E))) = ao
			}
		} else {
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			af = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = af
			r = 16
			s = l0 + r
			P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			t = l2 + r
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			*I(p.Add(a, u(s))) = Q
			w = 8
			x = l0 + w
			ag = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			y = l2 + w
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			*J(p.Add(a, u(x))) = ah
			*J(p.Add(a, u(l2))) = ae
			*I(p.Add(a, u(t))) = P
			*J(p.Add(a, u(y))) = ag
		}
	} else {
		if g == 0 {
		} else {
			W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = X
			h = 16
			b = l1 + h
			H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			k = l2 + h
			K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(b))) = K
			l = 8
			c = l1 + l
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			n = l2 + l
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, u(c))) = Z
			*J(p.Add(a, u(l2))) = W
			*I(p.Add(a, u(k))) = H
			*J(p.Add(a, u(n))) = Y
			L = Fn41663(m, l3, l1, l0)
			a = m.M
			if L == 0 {
			} else {
				aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ab = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ab
				o = l0 + 16
				N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				O = *I(p.Add(a, u(b)))
				*I(p.Add(a, u(o))) = O
				q = l0 + 8
				ac = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				ad = *J(p.Add(a, u(c)))
				*J(p.Add(a, u(q))) = ad
				*J(p.Add(a, u(l1))) = aa
				*I(p.Add(a, u(b))) = N
				*J(p.Add(a, u(c))) = ac
			}
		}
	}
	m.G0 = f + 128
	return
}
func Fn41756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, f, G, g, h, b, H, k, K, l, c, n, L, o, N, O i
	var q, r, s, P, t, Q, w, x, y, z, A, R, d, S, B, C i
	var e, T, U, D, V, E i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am, an, ao, ap j
	F = m.G0
	f = F - 128
	m.G0 = f
	G = Fn41752(m, l3, l1, l0)
	a = m.M
	g = Fn41752(m, l3, l2, l1)
	a = m.M
	if G != 0 {
		if g == 0 {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = aj
			z = 16
			A = l0 + z
			R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			d = l1 + z
			S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(A))) = S
			B = 8
			C = l0 + B
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			e = l1 + B
			al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, u(C))) = al
			*J(p.Add(a, u(l1))) = ai
			*I(p.Add(a, u(d))) = R
			*J(p.Add(a, u(e))) = ak
			T = Fn41752(m, l3, l2, l1)
			a = m.M
			if T == 0 {
			} else {
				am = *J(p.Add(a, u(l1)))
				an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = an
				U = *I(p.Add(a, u(d)))
				D = l2 + 16
				V = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
				*I(p.Add(a, u(d))) = V
				ao = *J(p.Add(a, u(e)))
				E = l2 + 8
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				*J(p.Add(a, u(e))) = ap
				*J(p.Add(a, u(l2))) = am
				*I(p.Add(a, u(D))) = U
				*J(p.Add(a, u(E))) = ao
			}
		} else {
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			af = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = af
			r = 16
			s = l0 + r
			P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			t = l2 + r
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			*I(p.Add(a, u(s))) = Q
			w = 8
			x = l0 + w
			ag = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			y = l2 + w
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			*J(p.Add(a, u(x))) = ah
			*J(p.Add(a, u(l2))) = ae
			*I(p.Add(a, u(t))) = P
			*J(p.Add(a, u(y))) = ag
		}
	} else {
		if g == 0 {
		} else {
			W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = X
			h = 16
			b = l1 + h
			H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			k = l2 + h
			K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(b))) = K
			l = 8
			c = l1 + l
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			n = l2 + l
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			*J(p.Add(a, u(c))) = Z
			*J(p.Add(a, u(l2))) = W
			*I(p.Add(a, u(k))) = H
			*J(p.Add(a, u(n))) = Y
			L = Fn41752(m, l3, l1, l0)
			a = m.M
			if L == 0 {
			} else {
				aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ab = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ab
				o = l0 + 16
				N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				O = *I(p.Add(a, u(b)))
				*I(p.Add(a, u(o))) = O
				q = l0 + 8
				ac = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				ad = *J(p.Add(a, u(c)))
				*J(p.Add(a, u(q))) = ad
				*J(p.Add(a, u(l1))) = aa
				*I(p.Add(a, u(b))) = N
				*J(p.Add(a, u(c))) = ac
			}
		}
	}
	m.G0 = f + 128
	return
}
func Fn42419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, aG, aH, aI, aJ, t, S, aK, aL, w, T, aM, x, ae, aN, af i
	var o, y, ag, aO, z, U, aP, aQ, A, V, aR i
	var ah, q, aS, F, G, aT, aU, aV, aW, r, e, ai, aj, aX, ak, s d
	var aY, aZ, a0, a1, H, a2, a3, I, a4, a5, a6, al, am, an, a7, a8 d
	var B, W, a9, ba, bb, bc, bd, ao, be, ap, b, n, f, X, g, aq d
	var ar, bf, bg, as, at, Y, Z, au, c, bh, K, L, bi, bj, bk, bl d
	var h, bm, N, O, bn, bo, bp, bq, l, br, aa, bs, P, ab, av, Q d
	var aw, R, bt, ax, C, E, bu, ay, az, aA, aB, bv, aC, bw, bx, by d
	var ac, ad, bz, aD, aE j
	_ = aN
	aF = base.AtomicLoad32_8u(m, i(0), i(18374528))
	if aF&1 != 0 {
		goto h
	}
	aG = Fn8947(m, 18374528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto i
	}
	if aG == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374520, 8))) = 4605249457297304856
	Fn8949(m, 18374528)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto i
	}
h:
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aJ = m.G0
	t = aJ - 16
	m.G0 = t
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto k
	}
	if u(S) < 1045430272 {
		r = q
		goto a
	}
	aS = Fn11985(m, q, d(0), 0)
	a = m.M
	r = aS
a:
	m.G0 = t + 16
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	ai = base.F64_mul(ah, r)
	aj = d(1)
	aX = Fn9283(m, base.F64_div(base.F64_add(ai, aj), base.F64_sub(aj, ai)))
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, 0, 18374520, 8)))
	s = base.F64_add(base.F64_mul(q, d(0.5)), ak)
	aL = m.G0
	w = aL - 16
	m.G0 = w
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto l
	}
	if u(T) < 1044381696 {
		H = s
		goto f
	}
	aY = Fn11988(m, s, d(0), 0)
	a = m.M
	H = aY
f:
	m.G0 = w + 16
	a2 = Fn9283(m, H)
	a = m.M
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	I = base.F64_add(a3, base.F64_sub(base.F64_mul(e, a2), base.F64_mul(aX, base.F64_mul(e, base.F64_mul(ah, d(0.5))))))
	ac = base.I64_reinterpret_f64(I)
	x = base.I32_wrap_i64(j(v(ac)>>52)) & 2047
	if 63 <= u(x+-969) {
		goto m
	}
	ae = x
n:
	aN = 0
	a6 = *D(p.Add(a, k[39]))
	al = *D(p.Add(a, k[40]))
	am = base.F64_add(base.F64_mul(I, a6), al)
	an = base.F64_sub(am, al)
	a7 = *D(p.Add(a, k[41]))
	a8 = *D(p.Add(a, k[42]))
	B = base.F64_add(base.F64_mul(an, a7), base.F64_add(base.F64_mul(an, a8), I))
	W = base.F64_mul(B, B)
	a9 = *D(p.Add(a, k[43]))
	ba = *D(p.Add(a, k[44]))
	bb = *D(p.Add(a, k[45]))
	bc = *D(p.Add(a, k[46]))
	ad = base.I64_reinterpret_f64(am)
	af = base.I32_wrap_i64(ad) << 4 & 2032
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 9729496, 8)))
	ao = base.F64_add(base.F64_mul(base.F64_mul(W, W), base.F64_add(base.F64_mul(B, a9), ba)), base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(B, bb), bc)), base.F64_add(bd, B)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(af+i(k[47]))), 0, 8)))
	aD = bz + ad<<45
	if ae != 0 {
		goto o
	}
	be = Fn11977(m, ao, aD, ad)
	a = m.M
	b = be
b:
	aE = base.I64_reinterpret_f64(b)
	o = base.I32_wrap_i64(j(v(aE)>>32)) & 2147483647
	if u(o) < 1141899264 {
		goto p
	}
	if base.F64_ne(b, b) != 0 {
		Y = b
		goto g
	}
	Z = base.F64_copysign(d(1.5707963267948966), b)
j:
	au = base.F64_sub(Z, ak)
	c = base.F64_add(au, au)
	aO = m.G0
	z = aO - 16
	m.G0 = z
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto q
	}
	if u(U) < 1044816030 {
		h = d(1)
		goto c
	}
	bh = Fn11982(m, c, d(0))
	a = m.M
	h = bh
c:
	m.G0 = z + 16
	aQ = m.G0
	A = aQ - 16
	m.G0 = A
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto r
	}
	if u(V) < 1045430272 {
		l = c
		goto d
	}
	bm = Fn11985(m, c, d(0), 0)
	a = m.M
	l = bm
d:
	m.G0 = A + 16
	br = *D(p.Add(a, v(u(l0))+312))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bs = *D(p.Add(a, v(u(l0))+304))
	P = base.F64_mul(aa, aa)
	ab = base.F64_mul(e, h)
	av = base.F64_mul(e, base.F64_mul(e, ab))
	Q = base.F64_mul(h, h)
	aw = base.F64_mul(Q, d(5))
	R = base.F64_mul(l, l)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(aa, bs), base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_mul(av, base.F64_div(base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(aw, Q), base.F64_mul(R, base.F64_add(R, base.F64_mul(Q, d(-18)))))), d(120)))), base.F64_div(base.F64_mul(base.F64_sub(Q, R), av), d(6)))), ab))
	bt = *D(p.Add(a, v(u(l0))+304))
	ax = base.F64_mul(l, base.F64_mul(base.F64_mul(e, d(0.5)), ab))
	C = base.F64_mul(bt, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_div(base.F64_mul(base.F64_sub(aw, R), base.F64_mul(e, base.F64_mul(e, ax))), d(12))), ax)), base.F64_sub(c, br)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = C
	E = *D(p.Add(a, u(l4)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	ay = d(3)
	az = base.F64_mul(C, C)
	aA = base.F64_mul(E, E)
	aB = base.F64_sub(base.F64_mul(base.F64_mul(E, ay), az), base.F64_mul(E, aA))
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	aC = base.F64_sub(base.F64_mul(C, az), base.F64_mul(base.F64_mul(aA, ay), C))
	*D(p.Add(a, u(l4))) = base.F64_add(E, base.F64_add(base.F64_mul(bu, aB), base.F64_mul(bv, aC)))
	bw = *D(p.Add(a, u(l5)))
	bx = *D(p.Add(a, v(u(l0))+336))
	by = *D(p.Add(a, v(u(l0))+344))
	*D(p.Add(a, u(l5))) = base.F64_add(bw, base.F64_sub(base.F64_mul(bx, aC), base.F64_mul(by, aB)))
	return
i:
	return
k:
	if !(u(S) < 2146435072) {
		r = base.F64_sub(q, q)
		goto a
	}
	aK = Fn11984(m, q, t)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	G = *D(p.Add(a, u(t)))
	switch aK & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	aT = Fn11985(m, G, F, 1)
	a = m.M
	r = aT
	goto a
u:
	aW = Fn11982(m, G, F)
	a = m.M
	r = base.F64_neg(aW)
	goto a
t:
	aV = Fn11985(m, G, F, 1)
	a = m.M
	r = base.F64_neg(aV)
	goto a
s:
	aU = Fn11982(m, G, F)
	a = m.M
	r = aU
	goto a
l:
	if !(u(T) < 2146435072) {
		H = base.F64_sub(s, s)
		goto f
	}
	aM = Fn11984(m, s, w)
	a = m.M
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	a1 = Fn11988(m, aZ, a0, aM&1)
	a = m.M
	H = a1
	goto f
m:
	if !(969 <= u(x)) {
		b = d(1)
		goto b
	}
	if u(x) < 1033 {
		ae = 0
		goto n
	}
	if ac == -4503599627370496 {
		b = d(0)
		goto b
	}
	if x == 2047 {
		b = base.F64_add(I, d(1))
		goto b
	}
	if !(-1 < ac) {
		a4 = Fn9792(m, 0)
		a = m.M
		b = a4
		goto b
	}
	a5 = Fn9791(m, 0)
	a = m.M
	b = a5
	goto b
o:
	ap = base.F64_reinterpret_i64(aD)
	b = base.F64_add(base.F64_mul(ap, ao), ap)
	goto b
g:
	Z = Y
	goto j
p:
	if 1071382527 < u(o) {
		goto v
	}
	if 1044381696 <= u(o) {
		f = b
		y = -1
		goto e
	}
	Y = b
	goto g
e:
	X = base.F64_mul(f, f)
	g = base.F64_mul(X, X)
	aq = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ar = base.F64_mul(X, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(o) {
		goto w
	}
	Z = base.F64_sub(f, base.F64_mul(f, base.F64_add(aq, ar)))
	goto j
v:
	n = base.F64_abs(b)
	if 1072889855 < u(o) {
		goto x
	}
	if 1072037887 < u(o) {
		goto y
	}
	f = base.F64_div(base.F64_add(base.F64_add(n, n), d(-1)), base.F64_add(n, d(2)))
	y = 0
	goto e
x:
	if 1073971199 < u(o) {
		goto z
	}
	f = base.F64_div(base.F64_add(n, d(-1.5)), base.F64_add(base.F64_mul(n, d(1.5)), d(1)))
	y = 2
	goto e
y:
	f = base.F64_div(base.F64_add(n, d(-1)), base.F64_add(n, d(1)))
	y = 1
	goto e
z:
	f = base.F64_div(d(-1), n)
	y = 3
	goto e
w:
	ag = y << 3
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 9826080, 8)))
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 9826112, 8)))
	as = base.F64_sub(bf, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(aq, ar)), bg), f))
	if aE < 0 {
		goto A
	}
	at = as
B:
	Y = at
	goto g
A:
	at = base.F64_neg(as)
	goto B
q:
	if !(u(U) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	aP = Fn11984(m, c, z)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	L = *D(p.Add(a, u(z)))
	switch aP & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	bi = Fn11982(m, L, K)
	a = m.M
	h = bi
	goto c
E:
	bl = Fn11985(m, L, K, 1)
	a = m.M
	h = bl
	goto c
D:
	bk = Fn11982(m, L, K)
	a = m.M
	h = base.F64_neg(bk)
	goto c
C:
	bj = Fn11985(m, L, K, 1)
	a = m.M
	h = base.F64_neg(bj)
	goto c
r:
	if !(u(V) < 2146435072) {
		l = base.F64_sub(c, c)
		goto d
	}
	aR = Fn11984(m, c, A)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	O = *D(p.Add(a, u(A)))
	switch aR & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	bn = Fn11985(m, O, N, 1)
	a = m.M
	l = bn
	goto d
H:
	bq = Fn11982(m, O, N)
	a = m.M
	l = base.F64_neg(bq)
	goto d
G:
	bp = Fn11985(m, O, N, 1)
	a = m.M
	l = base.F64_neg(bp)
	goto d
F:
	bo = Fn11982(m, O, N)
	a = m.M
	l = bo
	goto d
}
func Fn43919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, f, O, h, P, c, w, k, Q, R, l, x, y, z, n, T i
	var V, o, A, C, D, E, W, X, Y, Z, q, aa, ab, e, r, F i
	var G, ac, ad, d, g, s, ae, af, ag, ah, ai, aj, ak, H, K, t i
	var al, am, an, ao, ap, aq, ar, L i
	var as, at j
	_, _, _, _, _, _ = ae, aj, al, am, ao, aq
	N = m.G0
	f = N - 16
	m.G0 = f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	h = l1 + 32
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if P < 0 {
		goto b
	}
	c = h
c:
	w = *I(p.Add(a, v(u(l1))+8))
	if w != 0 {
		goto d
	}
	k = -1
	l = k
	x = k
	y = k
e:
	z = *I(p.Add(a, v(u(l1))+20))
	if z != 0 {
		goto f
	}
	n = -1
	o = n
	A = n
	C = n
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	E = l0 + 32
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < W {
		goto h
	}
	X = *I(p.Add(a, v(u(l0))+32))
	Y = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, X, Y&2147483647)
	a = m.M
h:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = as
	L = 40
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 4))) = Z
	q = 0
	*B(p.Add(a, v(u(l1))+43)) = b(q)
	*B(p.Add(a, v(u(l1))+32)) = b(q)
	aa = *I(p.Add(a, v(u(l0))+32))
	ab = i(*S(p.Add(a, v(u(l0))+43)))
	if ab < q {
		goto i
	}
	e = E
j:
	if l == -1 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+16)) = e + y
	*I(p.Add(a, v(u(l0))+12)) = e + x
	*I(p.Add(a, v(u(l0))+8)) = e + l
k:
	if D != 0 {
		goto l
	}
	r = -1
m:
	if o == -1 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+28)) = e + C
	F = e + o
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(l0))+24)) = F + A
n:
	if r == -1 {
		goto o
	}
	G = e + r
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = G
	ac = *I(p.Add(a, v(u(l1))+32))
	ad = i(*S(p.Add(a, v(u(l1))+43)))
	if ad < 0 {
		goto q
	}
	d = h
r:
	*I(p.Add(a, v(u(l1))+24)) = d
	*I(p.Add(a, v(u(l1))+16)) = d
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, v(u(l1))+44)) = d
	*I(p.Add(a, v(u(l1))+28)) = d
	*I(p.Add(a, v(u(l1))+20)) = d
	g = f + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = s
	if s == 17640232 {
		goto s
	}
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(i(1))))
s:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, l0, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto t
	}
	H = f + 12
	K = l0 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = t
	if t == 17640232 {
		goto u
	}
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(i(1))))
u:
	am = Fn8424(m, K, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn8423(m, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn8423(m, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = f + 16
	return
b:
	c = O
	goto c
d:
	Q = *I(p.Add(a, v(u(l1))+16))
	R = *I(p.Add(a, v(u(l1))+12))
	l = w - c
	x = R - c
	y = Q - c
	goto e
f:
	T = *I(p.Add(a, v(u(l1))+28))
	V = *I(p.Add(a, v(u(l1))+24))
	o = z - c
	A = V - c
	C = T - c
	goto g
i:
	e = aa
	goto j
l:
	r = D - c
	goto m
o:
	G = 0
	goto p
q:
	d = ac
	goto r
t:
	ai = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aj = Fn8423(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
a:
	return
}
func Fn44345(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var s, d, t, w, x, y, z, A, C, D, h, k, E, F, l, G i
	var n, e, g, o, H, K, c, L, N, O, P, Q, R, T, U, V i
	var q, W, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, f, ak, al, am j
	_, _, _, _, _ = A, N, Q, af, ah
	s = m.G0
	d = s - 192
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = l1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))))
	if t != 0 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+180)))
	if w&1 != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l2+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = d + 16
	A = Fn44340(m, l0+8, d+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+180)))
	if D != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+200))
	k = *I(p.Add(a, u(l2)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	E = *I(p.Add(a, v(u(l0))+196))
	if u(E) < u(h+i(u((64-base.I32_wrap_i64(base.I64_clz(aj)))*575)>>12)+1) {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+192))
	l = F + h
	G = m.G0
	n = G - 16
	f = *J(p.Add(a, u(k)))
	e = i(u((64-base.I32_wrap_i64(base.I64_clz(f)))*575) >> 12)
	g = e + 1
	o = -1
	H = base.I32_wrap_i64(f<<(uint(base.I64_extend_i32_u(g))%64)) | i(j(o<<(uint(e)%32))^j(o))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(H)
	if v(f) < 128 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = j(v(f) >> (uint(base.I64_extend_i32_u(i(u(e+8)>>4)-e+7)) % 64))
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l+1, n+8, e)
c:
	K = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, v(u(l0))+200)) = g + K
	if g != 0 {
		goto b
	}
d:
	c = Fn43633(m, d+16, 273571, 244823, 46, 304192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 1
	N = Fn8150(m, l0+16, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	T = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < T {
		goto f
	}
	U = *I(p.Add(a, v(u(l0))+164))
	V = *I(p.Add(a, v(u(l0))+172))
	Fn9018(m, U, V&2147483647)
	a = m.M
f:
	al = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = al
	q = 0
	*B(p.Add(a, v(u(c))+148)) = b(q)
	W = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+176)) = W
	am = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+184)) = am
	r = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = r
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 4))) = X
	*B(p.Add(a, v(u(c))+159)) = b(q)
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 1))) = b(Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 4))) = aa
	*I(p.Add(a, v(u(c))+12)) = 9686584
	ab = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = ab
	ac = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ac {
		goto g
	}
	ad = *I(p.Add(a, v(u(c))+44))
	ae = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	af = Fn8423(m, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn8075(m, c+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = d + 192
	return
a:
	return
e:
	P = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Q = Fn43635(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
}
func Fn44346(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var s, d, t, w, x, y, z, A, C, D, h, k, E, F, G, l i
	var H, n, f, e, g, o, K, L, c, N, O, P, Q, R, T, U i
	var V, W, q, X, r, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj i
	var ak, al, am j
	_, _, _, _, _ = A, O, R, ag, ai
	s = m.G0
	d = s - 192
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = l1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))))
	if t != 0 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+180)))
	if w&1 != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l2+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = d + 16
	A = Fn44340(m, l0+8, d+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+180)))
	if D != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+200))
	k = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = *I(p.Add(a, v(u(l0))+196))
	if u(F) < u(h+i(u((32-base.I32_clz(E))*575)>>12)+1) {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+192))
	l = G + h
	H = m.G0
	n = H - 16
	f = *I(p.Add(a, u(k)))
	e = i(u((32-base.I32_clz(f))*575) >> 12)
	g = e + 1
	o = -1
	K = i(j(f<<(uint(g)%32)) | j(i(j(o<<(uint(e)%32))^j(o))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(K)
	if u(f) < 128 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = j(v(base.I64_extend_i32_u(f)) >> (uint(base.I64_extend_i32_u(7-e)) % 64))
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l+1, n+8, e)
c:
	L = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, v(u(l0))+200)) = g + L
	if g != 0 {
		goto b
	}
d:
	c = Fn43633(m, d+16, 273571, 244823, 46, 304192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 1
	O = Fn8150(m, l0+16, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	U = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < U {
		goto f
	}
	V = *I(p.Add(a, v(u(l0))+164))
	W = *I(p.Add(a, v(u(l0))+172))
	Fn9018(m, V, W&2147483647)
	a = m.M
f:
	al = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = al
	q = 0
	*B(p.Add(a, v(u(c))+148)) = b(q)
	X = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+176)) = X
	am = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+184)) = am
	r = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = r
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 4))) = Y
	*B(p.Add(a, v(u(c))+159)) = b(q)
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aa)), 0, 4))) = ab
	*I(p.Add(a, v(u(c))+12)) = 9686584
	ac = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = ac
	ad = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ad {
		goto g
	}
	ae = *I(p.Add(a, v(u(c))+44))
	af = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ae, af&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ag = Fn8423(m, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn8075(m, c+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = d + 192
	return
a:
	return
e:
	Q = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	R = Fn43635(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
}
func Fn44994(m *base.Module, l0 int32) int32 {
	var e u
	a := m.M
	var an, c, d, ao, A, ap, n, aq, ar, o, P, Q, as, at, au, av i
	var R, aw, ax, S, ay, T, az, aA, f, V, aB, q, aC, r, W, X i
	var aD, Y, C, s, aE, aF, aG, aH, Z, t, g, aI, aa, D, ab, E i
	var aJ, aK, F, aL, aM, aN, ac, aO, ad, w, h, aP, ae, G, af, H i
	var aQ, aR, aS, ag, x, l, aT, ah, K, ai, L, aU, aV, aW, aX, aY i
	var aj, aZ, a0, ak, N, y, a1, a2, al, a3, a4, am, O i
	var z, a5 j
	_, _, _, _, _, _, _, _, _ = ar, au, aw, aC, aK, aR, aV, aX, a1
	an = m.G0
	c = an - 1696
	m.G0 = c
	d = Fn44939(m, c+1632, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1584)), 0, 8))) = z
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1620)), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1568, 4))) = d
	*I(p.Add(a, v(u(c))+1564)) = A
	*I(p.Add(a, v(u(c))+1536)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1576, 8))) = z
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+1572)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1624, 8))) = z
	*J(p.Add(a, v(u(c))+1612)) = z
	n = c + 1536
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aq == 0 {
		goto h
	}
	ar = Fn9546(m, c+1540)
	a = m.M
h:
	o = c + 16
	P = 63
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = o + 8
	Q = P + -1
	if Q != 0 {
		o = o + 24
		P = Q
		goto i
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1512)), 16, 4))) = as
	*I(p.Add(a, v(u(n))+76)) = c
	at = *I(p.Add(a, u(n)))
	if at == 0 {
		goto j
	}
	au = Fn9550(m, c+1540)
	a = m.M
j:
	av = 0
	R = *I(p.Add(a, k[48]))
	aw = Fn9563(m, R+4, av)
	a = m.M
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ax)
	S = Fn44920(m, c+1536, l0+168)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	T = l0 + 360
	Fn44921(m, c+1536, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn44921(m, c+1536, l0+264)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = 0
	V = base.B2i32(S != f)
	aB = *I(p.Add(a, v(u(c))+1584))
	q = *I(p.Add(a, v(u(c))+1576))
	aC = base.B2i32(q < f)
	if q < f {
		goto l
	}
	r = q
m:
	W = 0
	if W < r {
		goto n
	}
	X = W
o:
	aD = *I(p.Add(a, v(u(c))+1580))
	if q < f {
		goto p
	}
	Y = c + 1580
q:
	C = Y
	s = f
r:
	if X == s {
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aE == 0 {
		C = C + 4
		s = s + 1
		goto r
	}
	if r <= s {
		goto d
	}
	aF = Fn44920(m, T, c+1536)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	Z = *I(p.Add(a, k[48]))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aH)
	t = Z + 4
s:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aa = 0
	D = g & 2147483647
	if D == 1 {
		goto t
	}
	ab = g + -1
u:
	if D == 2147483647 {
		goto v
	}
	E = ab
w:
	aJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(g), base.Ui32(E)))
	if g != aJ {
		goto s
	}
	if E != 0 {
		goto e
	}
	if aI != 0 {
		goto x
	}
	if -1 < g {
		goto e
	}
x:
	aK = Fn9368(m, t, D)
	a = m.M
e:
	if aF != 0 {
		goto y
	}
	F = V
z:
	if F != 0 {
		y = F
		goto c
	}
	aL = *I(p.Add(a, k[49]))
	aM = Fn44890(m, aL, c+1536, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto A
	}
	ac = 0
B:
	y = ac
c:
	a1 = Fn44910(m, c+1536)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	al = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn44942(m, d+48, a3)
	a = m.M
	a4 = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, a4)
	a = m.M
	am = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = al
	if am == al {
		goto C
	}
	Fn9058(m, am)
	a = m.M
C:
	O = *I(p.Add(a, v(u(d))+4))
	if O == 0 {
		goto D
	}
	*I(p.Add(a, v(u(d))+8)) = O
	Fn9058(m, O)
	a = m.M
D:
	m.G0 = c + 1696
	return y
b:
	return 0
a:
	aW = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn44910(m, c+1536)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aj = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn44942(m, d+48, aZ)
	a = m.M
	a0 = *I(p.Add(a, v(u(d))+32))
	Fn44947(m, d+20, a0)
	a = m.M
	ak = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = aj
	if ak == aj {
		goto E
	}
	Fn9058(m, ak)
	a = m.M
E:
	N = *I(p.Add(a, v(u(d))+4))
	if N == 0 {
		goto F
	}
	*I(p.Add(a, v(u(d))+8)) = N
	Fn9058(m, N)
	a = m.M
F:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
k:
	aS = 0
	ag = *I(p.Add(a, k[48]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(aS)
	x = ag + 4
G:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ah = 0
	K = l & 2147483647
	if K == 1 {
		goto H
	}
	ai = l + -1
I:
	if K == 2147483647 {
		goto J
	}
	L = ai
K:
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(l), base.Ui32(L)))
	if l != aU {
		goto G
	}
	if L != 0 {
		goto f
	}
	if aT != 0 {
		goto L
	}
	if -1 < l {
		goto f
	}
L:
	aV = Fn9368(m, x, K)
	a = m.M
f:
	y = 1
	goto c
l:
	r = aB
	goto m
n:
	X = r
	goto o
p:
	Y = aD
	goto q
d:
	aO = 0
	ad = *I(p.Add(a, k[48]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(aO)
	w = ad + 4
M:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ae = 0
	G = h & 2147483647
	if G == 1 {
		goto N
	}
	af = h + -1
O:
	if G == 2147483647 {
		goto P
	}
	H = af
Q:
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(h), base.Ui32(H)))
	if h != aQ {
		goto M
	}
	if H != 0 {
		goto g
	}
	if aP != 0 {
		goto R
	}
	if -1 < h {
		goto g
	}
R:
	aR = Fn9368(m, w, G)
	a = m.M
g:
	y = V
	goto c
t:
	ab = aa
	goto u
v:
	E = aa
	goto w
y:
	F = 13108
	goto z
A:
	ac = 10015
	goto B
N:
	af = ae
	goto O
P:
	H = ae
	goto Q
H:
	ai = ah
	goto I
J:
	L = ah
	goto K
}
func Fn45022(m *base.Module, l0 int32) {
	a := m.M
	var H, c, K, L, N, b, O, P, g, z, Q, h, A, d, C, l i
	var R, S, T, D, e, U, n, o, V, W, q, E, f, F, r, G i
	var s, X, t, w, Y, x, y, Z, aa, ab, ac, ad, ae, af i
	var ag j
	_, _, _ = Z, ac, ae
	H = m.G0
	c = H - 48
	m.G0 = c
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	if L == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0
	Fn52178(m, 3787, 0, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	return
f:
	b = Fn9626(m, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	z = Fn64572(m, P, 65536, g, g)
	a = m.M
	if z == g {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 1
h:
	Q = *I(p.Add(a, u(b)))
	h = 0
	A = Fn64572(m, Q, 2, h, h)
	a = m.M
	if A == h {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 13281
i:
	d = 38
j:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[50]))), 0, 1))))
	if C == 47 {
		goto c
	}
	if C == 92 {
		goto c
	}
	d = d + -1
	goto j
a:
	return
c:
	l = 0
	if d == 27 {
		goto k
	}
	if d != 16 {
		e = l
		goto b
	}
k:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[51]))), 0, 1))))
	if R != 112 {
		e = l
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[52]))), 0, 1))))
	if S != 108 {
		e = l
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[53]))), 0, 1))))
	if T == 95 {
		goto l
	}
	D = 0
m:
	e = D
b:
	if e == 0 {
		goto d
	}
	U = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, U, 512, n, n)
	a = m.M
	if o == n {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	V = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = V
d:
	W = *I(p.Add(a, u(b)))
	q = 0
	E = Fn64572(m, W, 128, q, q)
	a = m.M
	if E == q {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 969
n:
	f = 38
o:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[50]))), 0, 1))))
	if F == 47 {
		goto e
	}
	if F == 92 {
		goto e
	}
	r = -1
	G = f + r
	if G != r {
		f = G
		goto o
	}
	s = r
p:
	X = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, X, 64, t, t)
	a = m.M
	if w == t {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 37 - s
	*I(p.Add(a, u(w))) = s + 510619
q:
	Y = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, Y, 256, x, x)
	a = m.M
	if y == x {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 29
	*I(p.Add(a, u(y))) = 210767
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	Z = Fn9627(m, b, 13281, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto s
	}
	ae = Fn9629(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
l:
	D = 305676
	goto m
s:
	ab = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = Fn9629(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
e:
	s = f
	goto p
}
func Fn45666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, c, s, t, w, x, y, z, A, C, D, E, F, G, H i
	var K, L, N, O, P, Q, R, T, U, V, W, X, Y, Z, e, aa i
	var g, ab, h, ac, ad, ae, af, ag, f, ah, l, ai, n, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, o, q, aD, aE, aF, aG, aH, aI, aJ, aK, b i
	var aL, aM, aN j
	_, _ = aa, ah
	r = m.G0
	d = r - 16
	m.G0 = d
	c = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = c
		goto b
	}
	y = Fn45574(m, l1, 14)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		b = c
		goto b
	}
	A = Fn45575(m, l1, l0+5284)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		b = c
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5800, 4)))
	E = Fn45576(m, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		b = c
		goto b
	}
	G = Fn45575(m, l1, l0+6368)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		b = c
		goto b
	}
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6880, 8)))
	K = Fn45576(m, l1, base.I32_wrap_i64(aL))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = c
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14184, 4)))
	O = Fn45574(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		b = c
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[54])))
	R = Fn45576(m, l1, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		b = c
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+1512))
	V = Fn45574(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = c
		goto b
	}
	X = Fn45575(m, l1, l0+1516)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		b = c
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+v(k[55])))
	e = i(*S(p.Add(a, v(u(l0))+v(k[56]))))
	aa = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	g = e
e:
	if g == 0 {
		goto f
	}
	ab = *I(p.Add(a, v(u(l0))+v(k[57])))
	if e < 0 {
		goto g
	}
	h = l0 + 6904
h:
	ac = Fn45580(m, l1, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	b = c
b:
	m.G0 = d + 16
	return b
a:
	return 0
c:
	ag = *I(p.Add(a, v(u(l0))+v(k[58])))
	f = i(*S(p.Add(a, v(u(l0))+v(k[59]))))
	ah = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	l = f
j:
	if l == 0 {
		goto k
	}
	ai = *I(p.Add(a, v(u(l0))+v(k[60])))
	if f < 0 {
		goto l
	}
	n = l0 + 6916
m:
	aj = Fn45580(m, l1, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		b = c
		goto b
	}
n:
	an = i(*B(p.Add(a, v(u(l0))+v(k[61]))))
	ao = Fn45574(m, l1, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+v(k[62])))
	ar = Fn45576(m, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		b = c
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+1716))
	au = Fn45576(m, l1, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		b = c
		goto b
	}
	aw = i(*S(p.Add(a, v(u(l0))+1731)))
	if aw < 0 {
		goto o
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1728)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ax
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0+1720)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aM
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aC < 0 {
		goto q
	}
	o = d
r:
	q = Fn45580(m, l1, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto s
	}
	aI = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aI {
		b = q
		goto b
	}
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
	b = q
	goto b
f:
	ae = Fn45655(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		b = c
		goto b
	}
	goto c
d:
	g = Z
	goto e
g:
	h = ab
	goto h
k:
	al = Fn45655(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		b = c
		goto b
	}
	goto n
i:
	l = ag
	goto j
l:
	n = ai
	goto m
o:
	ay = *I(p.Add(a, v(u(l0))+1720))
	az = *I(p.Add(a, v(u(l0))+1724))
	Fn7948(m, d, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
s:
	aE = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aF {
		goto t
	}
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
q:
	o = aB
	goto r
}
func Fn46280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, y, z, e, A, B, C, D, E, F, G, f, H, J, K i
	var L, N, g, h, O, P, j, Q, R, S, k, T, U, V, l, W i
	var X, Y, n, Z, aa, ab, o, q, ac, ad, r, ae, af, ag, ah, ai i
	var aj, ak, s, al, am, an, ao, ap, aq, ar, b, as, at, t, au, av i
	var w, aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	e = m.T0[z].(func(*base.Module, i) i)(m, d+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 176, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	f = m.T0[G].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 176, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	j = m.T0[P].(func(*base.Module, i) i)(m, h+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 176, 4)))
	k = m.T0[S].(func(*base.Module, i) i)(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	l = m.T0[V].(func(*base.Module, i) i)(m, g+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 176, 4)))
	n = m.T0[Y].(func(*base.Module, i) i)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if u(D) < u(L) {
		goto c
	}
	if u(n) <= u(k) {
		goto b
	}
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ab
	*I(p.Add(a, u(l2))) = aa
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	r = m.T0[ad].(func(*base.Module, i) i)(m, q+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 176, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	s = m.T0[ak].(func(*base.Module, i) i)(m, o+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 176, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u(ao) <= u(ah) {
		goto b
	}
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ar
	*I(p.Add(a, u(l1))) = aq
	return
a:
	return
b:
	return
c:
	b = *I(p.Add(a, u(l0)))
	if !(u(n) <= u(k)) {
		as = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = as
		*I(p.Add(a, u(l2))) = b
		return
	}
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = at
	*I(p.Add(a, u(l1))) = b
	t = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	w = m.T0[av].(func(*base.Module, i) i)(m, t+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 176, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	x = m.T0[aC].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 176, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if u(aG) <= u(az) {
		goto b
	}
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = aJ
	*I(p.Add(a, u(l2))) = aI
	goto b
}
func Fn46324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, f, y, z, g, A, n, C, o, e, D, E, F, G, H i
	var J, K, L, q, N, O, P, r, Q, d, R, T, s, t, w, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, l, an, ao, ap, h, aq, ar i
	var as, at, au, av j
	_, _, _, _, _ = A, X, Z, al, aq
	x = m.G0
	c = x - 80
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	base.MemoryFill(m, c+36, i(0), i(40))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = y
	*I(p.Add(a, v(u(f))+184)) = c + 32
	*I(p.Add(a, v(u(c))+28)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	A = base.B2i32(g < 0)
	if g < 0 {
		goto h
	}
	n = l1
i:
	C = *I(p.Add(a, v(u(l1))+4))
	if g < 0 {
		goto j
	}
	o = g
k:
	e = Fn18321(m, c+16, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn47054(m, f, e, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
m:
	q = 1
	if E != 0 {
		h = q
		goto d
	}
	N = *I(p.Add(a, v(u(c))+28))
	if N == 0 {
		goto n
	}
	O = *I(p.Add(a, u(l1)))
	P = i(*S(p.Add(a, v(u(l1))+11)))
	if P < 0 {
		goto o
	}
	r = l1
p:
	*I(p.Add(a, u(c))) = r
	Fn52178(m, 3650, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = q
d:
	aq = Fn46843(m, c+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	m.G0 = c + 80
	return h
e:
	*B(p.Add(a, v(u(l0))+v(k[63]))) = b(s)
	*B(p.Add(a, v(u(l0))+v(k[64]))) = b(w)
	if d == 0 {
		h = l
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	m.T0[ao].(func(*base.Module, i))(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	h = l
	goto d
f:
	l = 1
	goto e
a:
	ak = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn46843(m, c+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
b:
	return 0
h:
	n = z
	goto i
j:
	o = C
	goto k
l:
	G = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < H {
		goto q
	}
	J = *I(p.Add(a, u(e)))
	Fn9058(m, J)
	a = m.M
q:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
n:
	d = Fn46433(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn46325(m, d, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))))
	t = 1
	*B(p.Add(a, v(u(l0))+v(k[63]))) = b(t)
	w = i(*B(p.Add(a, v(u(l0))+v(k[64]))))
	*B(p.Add(a, v(u(l0))+v(k[64]))) = b(t)
	U = *I(p.Add(a, v(u(l0))+1028))
	V = Fn47067(m, U, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V == 0 {
		goto r
	}
	X = Fn28317(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = Fn28314(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto f
o:
	r = O
	goto p
g:
	ag = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto s
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
s:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
c:
	af = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))) = b(s)
	*B(p.Add(a, v(u(l0))+v(k[64]))) = b(w)
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto g
r:
	ab = Fn28316(m, l0, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto f
	}
	ad = Fn28312(m, l0, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	l = ad
	goto e
	goto b
}
func Fn46346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aN, e, aO, aP, K, aQ, L, aR, aS, aT, aU, aV, N, aW, aX i
	var f, aY, aZ, q, l, a0, n, O, P, a1, Q, a2, R, r, s, t i
	var T, U, V, W, X, w, a3, a4, x, Y, Z, y, g, b, z, A i
	var aa, a5, ab, ac, ad, C, ae, af, ag, ah, ai, aj, ak, a6, al, am i
	var a7, an, ao, ap, D, aq, ar, as, at, au, av, a8, a9, ba, bb, h i
	var d, E, bc, F, aw, bd, ax, be, bf, ay, az, aA, G, aB, H, aC i
	var aD, bg, aE, bh, J, o, aF, aG, bi, aH, bj, aI, aJ, aK, aL, bk i
	var bl, aM, bm, c i
	j = 0
	aN = m.G0
	e = aN - 32
	m.G0 = e
	aO = Fn46585(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	K = Fn46347(m, aO, l1, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i) i)(m, L, l1, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		c = j
		goto a
	}
	if K == 0 {
		goto i
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aV == 6 {
		c = j
		goto a
	}
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if N == 512 {
		c = j
		goto a
	}
	if N == 1024 {
		c = j
		goto a
	}
	aW = 0
	aX = *I(p.Add(a, k[65]))
	f = Fn11138(m, e+20, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if q < 0 {
		goto j
	}
	l = q
k:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if n < 0 {
		goto l
	}
	O = n
m:
	if l != O {
		E = aW
		goto e
	}
	P = 0
	a1 = *I(p.Add(a, u(l1)))
	if q < P {
		goto n
	}
	Q = l1
o:
	a2 = *I(p.Add(a, u(f)))
	if n < 0 {
		goto p
	}
	R = f
q:
	r = 0
	if l == r {
		w = r
		goto f
	}
	s = Q
	t = R
	T = l
r:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if U != V {
		goto s
	}
	W = 1
	X = T + -1
	if X != 0 {
		s = s + W
		t = t + W
		T = X
		goto r
	}
	w = r
f:
	if w != 0 {
		E = P
		goto e
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if a4 < 0 {
		goto t
	}
	x = l2
u:
	Y = 305589
	Z = i(*S(p.Add(a, base.MemoryEA(m, 305589, 0, 1))))
	y = Z & 255
	if y != 0 {
		goto v
	}
	d = x
b:
	E = base.B2i32(d != 0)
e:
	if -1 < n {
		goto w
	}
	bc = *I(p.Add(a, u(f)))
	Fn9058(m, bc)
	a = m.M
w:
	F = 0
	if E != 0 {
		c = F
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if aw == 0 {
		goto x
	}
	bd = 0
	ax = *I(p.Add(a, k[66]))
	be = Fn9471(m, aw, ax)
	a = m.M
	if be == bd {
		aL = ax
		goto g
	}
x:
	bf = *I(p.Add(a, v(u(l0))+1024))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 324, 4)))
	if ay == 0 {
		c = F
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if aA == 0 {
		c = F
		goto a
	}
	G = *I(p.Add(a, k[66]))
	aB = az
	H = aA
y:
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	if aD == aC {
		aE = aC
		goto z
	}
	bg = Fn9471(m, aD, G)
	a = m.M
	aE = base.B2i32(bg == 0)
z:
	bh = *I(p.Add(a, u(H)))
	J = bh
	o = aE
A:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if aF == 0 {
		goto h
	}
	if o != 0 {
		goto h
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	if aG != 0 {
		goto B
	}
	aH = 0
C:
	bj = *I(p.Add(a, u(J)))
	J = bj
	o = aH
	goto A
c:
	return 0
a:
	m.G0 = e + 32
	return c
j:
	l = aZ
	goto k
l:
	O = a0
	goto m
n:
	Q = a1
	goto o
p:
	R = a2
	goto q
s:
	w = U - V
	goto f
t:
	x = a3
	goto u
v:
	g = 0
	b = Fn9469(m, x, Z)
	a = m.M
	if b == g {
		h = g
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, 305589, 1, 1))))
	if z != 0 {
		goto D
	}
	d = b
	goto b
d:
	d = h
	goto b
D:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if A == 0 {
		h = g
		goto d
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, 305589, 2, 1))))
	if aa != 0 {
		goto E
	}
	a5 = i(*B(p.Add(a, u(b))))
	ab = 8
	ac = a5<<(uint(ab)%32) | A
	ad = y<<(uint(ab)%32) | z
	if ac != ad {
		goto F
	}
	d = b
	goto b
E:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if ak == 0 {
		h = g
		goto d
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, 305589, 3, 1))))
	if a6 != 0 {
		goto G
	}
	al = 8
	am = 16
	a7 = i(*B(p.Add(a, u(b))))
	an = 24
	ao = ak<<(uint(al)%32) | A<<(uint(am)%32) | a7<<(uint(an)%32)
	ap = z<<(uint(am)%32) | y<<(uint(an)%32) | aa<<(uint(al)%32)
	if ao != ap {
		goto H
	}
	d = b
	goto b
F:
	C = b
	ae = ac
I:
	af = C + 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+2)), 0, 1))))
	ah = ag & 255
	if ah == 0 {
		goto J
	}
	ai = ae<<8&65280 | ah
	if ai != ad {
		C = af
		ae = ai
		goto I
	}
J:
	if ag&255 != 0 {
		goto K
	}
	aj = 0
L:
	d = aj
	goto b
K:
	aj = af
	goto L
G:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if a8 == 0 {
		h = g
		goto d
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 305589, 4, 1))))
	if a9 != 0 {
		goto M
	}
	ba = Fn9490(m, b, Y)
	a = m.M
	d = ba
	goto b
H:
	D = b
	aq = ao
N:
	ar = D + 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+3)), 0, 1))))
	at = as & 255
	if at == 0 {
		goto O
	}
	au = (aq | at) << 8
	if au != ap {
		D = ar
		aq = au
		goto N
	}
O:
	if as&255 != 0 {
		goto P
	}
	av = 0
Q:
	d = av
	goto b
P:
	av = ar
	goto Q
M:
	bb = Fn9491(m, b, Y)
	a = m.M
	h = bb
	goto d
g:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = aL
	if bl < 0 {
		goto R
	}
	aM = l2
S:
	*I(p.Add(a, u(e))) = aM
	Fn52178(m, 3723, 0, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	c = 1
	goto a
T:
	aK = 0
	if o == aK {
		c = aK
		goto a
	}
	aL = G
	goto g
h:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if aJ == 0 {
		goto U
	}
	if o == 0 {
		aB = aI
		H = aJ
		goto y
	}
U:
	goto T
B:
	bi = Fn9471(m, aG, G)
	a = m.M
	aH = base.B2i32(bi == 0)
	goto C
R:
	aM = bk
	goto S
}
func Fn48020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, t, w, x, y, z, A, d, B, C, e, D, h i
	var E, k, F, G, H, l, g, K, n, L, N, f, O, o, P, q i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am i
	var an, ao, ap, aq j
	_, _, _, _, _, _ = D, O, Q, af, aj, al
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn23158(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn9639(m, c+8, 1529498, 62)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9639(m, t, 1347443, 19)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	d = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	h = d
e:
	E = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto f
	}
	k = e
g:
	F = Fn9639(m, x, h, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn48021(m, b+4, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 4
	g = Fn12957(m, b+l, 0, 1529939, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	n = g + 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = L
	an = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = an
	*J(p.Add(a, u(g))) = 0
	*I(p.Add(a, u(n))) = 0
	N = *I(p.Add(a, v(u(b))+16))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	O = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	o = b + 16
i:
	P = *I(p.Add(a, v(u(b))+20))
	if f < 0 {
		goto j
	}
	q = f
k:
	Q = Fn9639(m, F, o, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto l
	}
	Z = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < Z {
		goto m
	}
	aa = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aa)
	a = m.M
m:
	ab = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < ab {
		goto n
	}
	ac = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, ac)
	a = m.M
n:
	Fn23159(m, l0, c+12, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	ah = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ah {
		goto o
	}
	ai = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, ai)
	a = m.M
o:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	aj = Fn8423(m, c+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn8075(m, c+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	ae = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn23160(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
b:
	return
d:
	h = C
	goto e
f:
	k = E
	goto g
c:
	W = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < X {
		goto p
	}
	Y = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, Y)
	a = m.M
p:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
l:
	T = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, V)
	a = m.M
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
h:
	o = N
	goto i
j:
	q = P
	goto k
}
func Fn49476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, C, D, E j
	var F, G, r, H, K, L, N, O, e, n, P, Q, R, T, U, V i
	var W, X, h, s, Y, Z, aa, ab, t, ac, ad, ae, af, ag, f, o i
	var ah, ai, aj, ak, al, am, an, ao, k, d, ap, aq, ar, as, at, au i
	var av, w, x, aw, ax, ay, az, g, q, aA, aB, aC, aD, aE, aF, aG i
	var aH, l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var c i
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	F = Fn47984(m, l1, 0, y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = 1
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 84, 4)))
	z = m.T0[K].(func(*base.Module, i) j)(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if n == 0 {
		goto f
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	R = P & (Q ^ -1)
	*B(p.Add(a, u(n))) = b(R)
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	h = V
c:
	s = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, h, z, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = s
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+96))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 60, 4)))
	A = m.T0[ad].(func(*base.Module, i) j)(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if o == 0 {
		goto g
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aj = ah & (ai ^ -1)
	*B(p.Add(a, u(o))) = b(aj)
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	k = am
d:
	d = 1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	ar = m.T0[aq].(func(*base.Module, i, j, i) i)(m, k, A, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = d
		goto b
	}
	at = Fn47988(m, l1, 3, l0+16, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = d
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+52))
	w = i(*S(p.Add(a, v(u(l0))+59)))
	if w < 0 {
		goto h
	}
	x = w
i:
	aw = Fn47988(m, l1, 4, l0+48, base.B2i32(x == 0))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		c = d
		goto b
	}
	C = j(*I(p.Add(a, v(u(l0))+36)))
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if q == 0 {
		goto j
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	aC = aA & (aB ^ -1)
	*B(p.Add(a, u(q))) = b(aC)
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 20, 4)))
	l = aF
e:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, j, i) i)(m, l, C, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		c = d
		goto b
	}
	D = j(*I(p.Add(a, v(u(l0))+40)))
	aM = Fn47989(m, l1, 6, D, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		c = d
		goto b
	}
	E = j(*I(p.Add(a, v(u(l0))+44)))
	aO = Fn47989(m, l1, 7, E, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		c = d
		goto b
	}
	aQ = Fn47988(m, l1, 8, l0+60, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		c = d
		goto b
	}
	aS = Fn47988(m, l1, 9, l0+72, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = d
		goto b
	}
	aU = Fn47988(m, l1, 10, l0+84, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = aU
b:
	return c
a:
	return 0
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if W != 1 {
		h = e
		goto c
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(X)
	h = e
	goto c
g:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if an != 1 {
		k = f
		goto d
	}
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ao)
	k = f
	goto d
h:
	x = av
	goto i
j:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aG != 1 {
		l = g
		goto e
	}
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(aH)
	l = g
	goto e
}
func Fn49855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, o, e, af, ag, q, ah, ai, aj, ak, r, s, al, am, an, ao i
	var t, w, ap, aq, ar, x, as, at, au, av, aw, ax, ay, az, y, aA i
	var aB, aC, z, A, aD, C, D, E, aE, aF, aG, F, G, aH, K, L i
	var N, aI, aJ, aK, aL, O, P, aM, aN, aO, aP, Q, aQ, aR, aS, aT i
	var aU, aV, R, aW, S, c, aX, T, aY, aZ, a0, a1, V, a2, d, a3 i
	var W, a4, X, a5, a6, g, Y, f, a7, Z, a8, k, l, a9, ba, aa i
	var bb, bc, bd, be, bf, ab, bg, bh i
	var bi, bj, bk, bl, ac, ad, n j
	_, _, _, _, _, _, _ = af, au, aw, ay, aQ, aS, aU
	ae = m.G0
	o = 16
	e = ae - o
	m.G0 = e
	af = Fn48773(m, l0+o, l2, 406314)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = 296120
	ah = Fn17637(m, l2, q)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aj = *I(p.Add(a, u(l2)))
	if ah == ai+aj*48 {
		goto c
	}
	ak = Fn25611(m, l2, q)
	a = m.M
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 22, 2))))
	if r&8 == 0 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 1))) = b(base.B2i32(r == 10))
c:
	s = 468594
	al = Fn17637(m, l2, s)
	a = m.M
	am = *I(p.Add(a, v(u(l2))+16))
	an = *I(p.Add(a, u(l2)))
	if al == am+an*48 {
		goto d
	}
	ao = Fn25611(m, l2, s)
	a = m.M
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 22, 2))))
	if t&8 == 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+37)), 0, 1))) = b(base.B2i32(t == 10))
d:
	w = 265285
	ap = Fn17637(m, l2, w)
	a = m.M
	aq = *I(p.Add(a, v(u(l2))+16))
	ar = *I(p.Add(a, u(l2)))
	if ap == aq+ar*48 {
		goto e
	}
	x = Fn25611(m, l2, w)
	a = m.M
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 22, 1))))
	if as&64 == 0 {
		goto e
	}
	at = *I(p.Add(a, u(x)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = at
e:
	au = Fn48773(m, l0+44, l2, 81146)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn48776(m, l0+56, l2, 125390)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn48776(m, l0+88, l2, 537621)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	y = 392301
	aA = Fn17637(m, l2, y)
	a = m.M
	aB = *I(p.Add(a, v(u(l2))+16))
	aC = *I(p.Add(a, u(l2)))
	if aA != aB+aC*48 {
		goto h
	}
	D = 1
i:
	if D != 0 {
		goto j
	}
	bj = *J(p.Add(a, v(u(e))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = u(bj)
j:
	*J(p.Add(a, v(u(e))+8)) = 0
	E = 301455
	aE = Fn17637(m, l2, E)
	a = m.M
	aF = *I(p.Add(a, v(u(l2))+16))
	aG = *I(p.Add(a, u(l2)))
	if aE != aF+aG*48 {
		goto k
	}
	L = 1
l:
	if L != 0 {
		goto m
	}
	bl = *J(p.Add(a, v(u(e))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = u(bl)
m:
	N = 87487
	aI = Fn17637(m, l2, N)
	a = m.M
	aJ = *I(p.Add(a, v(u(l2))+16))
	aK = *I(p.Add(a, u(l2)))
	if aI == aJ+aK*48 {
		goto f
	}
	aL = Fn25611(m, l2, N)
	a = m.M
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 22, 2))))
	if O&8 == 0 {
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 1))) = b(base.B2i32(O == 10))
f:
	P = 413237
	aM = Fn17637(m, l2, P)
	a = m.M
	aN = *I(p.Add(a, v(u(l2))+16))
	aO = *I(p.Add(a, u(l2)))
	if aM == aN+aO*48 {
		goto g
	}
	aP = Fn25611(m, l2, P)
	a = m.M
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 22, 2))))
	if Q&8 == 0 {
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+129)), 0, 1))) = b(base.B2i32(Q == 10))
g:
	aQ = Fn48773(m, l0+132, l2, 396023)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn48773(m, l0+144, l2, 373102)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn48773(m, l0+156, l2, 373007)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = 110997
	aW = m.G0
	S = 32
	c = aW - S
	m.G0 = c
	aX = Fn9478(m, R)
	a = m.M
	T = c + 24
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = ac
	*I(p.Add(a, u(T))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ac
	aY = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 2))) = h(aY)
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(aX)
	Fn17639(m, c+4, l2, c+8)
	a = m.M
	aZ = *I(p.Add(a, v(u(c))+4))
	m.G0 = c + S
	a0 = *I(p.Add(a, v(u(l2))+16))
	a1 = *I(p.Add(a, u(l2)))
	if aZ == a0+a1*48 {
		goto b
	}
	V = 110997
	a2 = m.G0
	d = a2 - 32
	m.G0 = d
	a3 = Fn9478(m, V)
	a = m.M
	W = d + 16
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = ad
	*I(p.Add(a, u(W))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ad
	a4 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))) = h(a4)
	*J(p.Add(a, u(d))) = base.I64_extend_i32_u(a3)
	Fn17639(m, d+28, l2, d)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	a5 = *I(p.Add(a, v(u(l2))+16))
	a6 = *I(p.Add(a, u(l2)))
	if X == a5+a6*48 {
		goto n
	}
	f = X + 24
o:
	m.G0 = d + 32
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	if a7 != 4 {
		goto b
	}
	Z = *I(p.Add(a, u(f)))
	if Z == 0 {
		goto b
	}
	a8 = *I(p.Add(a, v(u(f))+16))
	k = a8
	l = Z*24 + -24
p:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 228, 4)))
	aa = m.T0[ba].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 68, 4)))
	be = m.T0[bd].(func(*base.Module, i, i, i) i)(m, aa, l1, k)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto b
	}
	if l != 0 {
		k = k + 24
		l = l + -24
		goto p
	}
b:
	ab = Fn49856(m, l1, l0+200, l2, 404744)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ab != 0 {
		goto q
	}
	Fn46685(m, l1+112, l0+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
q:
	m.G0 = e + 16
	return ab
a:
	return 0
h:
	z = 1
	A = Fn25611(m, l2, y)
	a = m.M
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 23, 1))))
	if aD&z == 0 {
		C = z
		goto r
	}
	bi = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = bi
	C = 0
r:
	D = C
	goto i
k:
	F = 1
	G = Fn25611(m, l2, E)
	a = m.M
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 23, 1))))
	if aH&F == 0 {
		K = F
		goto s
	}
	bk = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = bk
	K = 0
s:
	L = K
	goto l
n:
	g = m.G1
	Y = g + 400
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(g+416)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(g+408)), 0, 8))) = n
	f = Y
	goto o
}
func Fn51976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, c, z, A, C, n, D, h, E, F, f, G, o, q, H i
	var K, e, L, r, k, N, s, d, O, t, l, P, Q, g i
	var R, S, T, U, w, V, W, X, Y, Z, aa j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	c = Fn13828(m, 80, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, u(l0)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(D)
	*I(p.Add(a, u(c))) = 10229060
	h = 0
	*I(p.Add(a, v(u(c))+36)) = h
	*I(p.Add(a, v(u(c))+32)) = C
	*J(p.Add(a, v(u(c))+24)) = 137438953472
	*I(p.Add(a, v(u(c))+20)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = S
	T = *J(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = U
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = w
	*I(p.Add(a, v(u(c))+60)) = A
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	f = Fn13828(m, 36, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9941168
	o = *I(p.Add(a, u(l0)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = W
	*I(p.Add(a, u(f))) = 10229116
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = q
	*I(p.Add(a, v(u(f))+20)) = c
	*J(p.Add(a, v(u(f))+24)) = 0
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	e = Fn13828(m, 32, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		g = q
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9941168
	r = *I(p.Add(a, u(l0)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = Y
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(k)
	*I(p.Add(a, u(e))) = 10229172
	*I(p.Add(a, v(u(e))+24)) = k
	*I(p.Add(a, v(u(e))+20)) = f
	N = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	d = Fn13828(m, 52, s, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		g = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	t = *I(p.Add(a, u(l0)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = aa
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(l)
	*I(p.Add(a, v(u(d))+20)) = l
	*I(p.Add(a, u(d))) = 10214544
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = l
	*I(p.Add(a, v(u(d))+36)) = s
	P = 1
	*B(p.Add(a, v(u(e))+28)) = b(P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(d))+32)) = Q
	g = d
b:
	return g
a:
	return 0
}
func Fn52344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, c, r, s, d, h, o, F, G, H, k, J, t, g, K, w i
	var L, N, O, P, Q, R, S, x, T, U, y, z, V, W, X, Y i
	var Z, l, A, aa, ab, ac, q, ad, C, ae, af, n, D, ag, ah, e i
	var f i
	var ai, aj j
	_, _, _, _ = O, P, ae, aj
	E = m.G0
	c = E - 4112
	m.G0 = c
	if l3 != 0 {
		goto e
	}
	r = l1 + -1
	s = 0
	d = s
	h = 22576
	o = s
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = Fn9382(m, l1, 4096, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	k = Fn9478(m, l1)
	a = m.M
	if o != 0 {
		goto g
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+k)), 0, 1))))
	if J == 10 {
		w = l1
		goto h
	}
g:
	if k == 0 {
		goto c
	}
	t = k + o
	g = Fn9055(m, t+1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	w = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 22576
	*I(p.Add(a, u(l0))) = w
	if d == 0 {
		goto d
	}
	m.T0[h].(func(*base.Module, i))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
d:
	m.G0 = c + 4112
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = f
	goto d
c:
	e = h
	f = d
	goto b
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ai = Fn9400(m, U)
	a = m.M
	if ai != 0 {
		goto k
	}
	y = 0
	z = *I(p.Add(a, u(l2)))
	V = Fn9398(m, z, 4, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	aj = Fn9400(m, z)
	a = m.M
l:
	X = *I(p.Add(a, u(l2)))
	Y = Fn52192(m, X, 18402608, 20, 16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 20 {
		e = 22576
		f = y
		goto b
	}
k:
	l = 22576
	A = 0
	aa = *I(p.Add(a, u(l2)))
	ab = Fn52192(m, aa, c+12, 4, 16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 4 {
		e = l
		f = A
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 4096 < q {
		e = l
		f = A
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	C = 16
	ae = Fn52192(m, ad, c+C, q, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = 0
	D = Fn52392(m, c+16, q, l1, 18402608, 20, n, n, 1, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D < 0 {
		e = l
		f = n
		goto b
	}
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 1))) = b(ah)
	e = l
	f = l1
	goto b
a:
	return
i:
	if d != 0 {
		goto m
	}
	O = Fn9465(m, g, l1)
	a = m.M
n:
	x = 3644
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+k)), 0, 1))))
	if T != 10 {
		d = g
		h = x
		o = t
		goto f
	}
	e = x
	f = g
	goto b
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = d
	P = Fn9424(m, g, 172730, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.T0[h].(func(*base.Module, i))(m, d)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto n
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, f, ag, ah, ai, aj, h, ak, G, al, c, am, E, H, e, k i
	var s, l, g, an, t, ao, K, ap, w, aq, L, ar, n, as, o, N i
	var O, P, x, Q, R, at, y, au, T, av, z, aw, U, ax, q, ay i
	var r, V, W, X, A, Y, Z, aa, az, C, D, d, aA, ab, aB, aC i
	var F, ac, ad, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, ae, aT, aU, aV, aW, aX i
	var aY, aZ, a0 j
	_, _, _, _ = ao, aq, au, aw
	af = m.G0
	f = af - 32
	m.G0 = f
	Fn53914(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn53915(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn52798(m, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = Fn9012(m, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = l0
	c = Fn9646(m, f+4, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G
	E = h + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if H != 0 {
		goto j
	}
	C = E
	D = E
b:
	d = Fn9055(m, 32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if d != 0 {
		goto k
	}
	ab = Fn9036(m, 4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 9706628
	Fn9040(m, ab, 9706744, 3542)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aV = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aV {
		goto l
	}
	aW = *I(p.Add(a, u(c)))
	aX = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
l:
	m.G0 = f + 32
	return
j:
	k = H
	l = E
	e = k
	s = l
e:
	g = e + 16
	an = *I(p.Add(a, u(c)))
	t = i(*S(p.Add(a, v(u(c))+11)))
	ao = base.B2i32(t < 0)
	if t < 0 {
		goto m
	}
	K = c
n:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	aq = base.B2i32(w < 0)
	if w < 0 {
		goto o
	}
	L = g
p:
	ar = *I(p.Add(a, v(u(g))+4))
	if w < 0 {
		goto q
	}
	n = w
r:
	as = *I(p.Add(a, v(u(c))+4))
	if t < 0 {
		goto s
	}
	o = t
t:
	if u(n) < u(o) {
		goto u
	}
	N = o
v:
	O = Fn9463(m, K, L, N)
	a = m.M
	if O != 0 {
		x = O
		goto f
	}
	if o == n {
		x = 0
		goto f
	}
	if u(o) < u(n) {
		goto w
	}
	P = 1
x:
	x = P
f:
	Q = 0
	if -1 < base.I32_extend8_s(base.B2i32(Q < x)-base.B2i32(x < Q)) {
		goto y
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if R != 0 {
		k = R
		l = e
		e = k
		s = l
		goto e
	}
	C = e
	D = e
	goto b
z:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if az != 0 {
		goto d
	}
	C = e
	D = s
	goto b
y:
	at = *I(p.Add(a, u(g)))
	y = i(*S(p.Add(a, v(u(g))+11)))
	au = base.B2i32(y < 0)
	if y < 0 {
		goto A
	}
	T = g
B:
	av = *I(p.Add(a, u(c)))
	z = i(*S(p.Add(a, v(u(c))+11)))
	aw = base.B2i32(z < 0)
	if z < 0 {
		goto C
	}
	U = c
D:
	ax = *I(p.Add(a, v(u(c))+4))
	if z < 0 {
		goto E
	}
	q = z
F:
	ay = *I(p.Add(a, v(u(g))+4))
	if y < 0 {
		goto G
	}
	r = y
H:
	if u(q) < u(r) {
		goto I
	}
	V = r
J:
	W = Fn9463(m, T, U, V)
	a = m.M
	if W != 0 {
		A = W
		goto g
	}
	if r == q {
		A = 0
		goto g
	}
	if u(r) < u(q) {
		goto K
	}
	X = 1
L:
	A = X
g:
	Y = 0
	if -1 < base.I32_extend8_s(base.B2i32(Y < A)-base.B2i32(A < Y)) {
		goto z
	}
	Z = e + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa != 0 {
		k = aa
		l = Z
		e = k
		s = l
		goto e
	}
	C = e
	D = Z
	goto b
m:
	K = an
	goto n
o:
	L = ap
	goto p
q:
	n = ar
	goto r
s:
	o = as
	goto t
u:
	N = n
	goto v
w:
	P = -1
	goto x
A:
	T = at
	goto B
C:
	U = av
	goto D
E:
	q = ax
	goto F
G:
	r = ay
	goto H
I:
	V = q
	goto J
K:
	X = -1
	goto L
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = d
	aR = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if ae == 0 {
		goto M
	}
	*I(p.Add(a, u(F))) = ae
M:
	aT = *I(p.Add(a, v(u(h))+8))
	Fn13373(m, aT, d)
	a = m.M
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = aU + 1
	goto d
c:
	aN = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aO {
		goto N
	}
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
k:
	F = h + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = F
	ac = d + 16
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))) = b(ad)
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if !(aD < ad) {
		aY = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = aY
		aE = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = aE
		goto h
	}
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, ac, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		goto h
	}
	aI = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 0
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 4, 1))))
	if aJ != 1 {
		goto i
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < aK {
		goto i
	}
	aL = *I(p.Add(a, v(u(d))+16))
	aM = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
i:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto c
}
func Fn53242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, c, s, d, t, g, w, x, y, z, A, C, D, E i
	var F, G, H, e, K, h, L, N, O, P, Q, R, S, T, V, W i
	var X, Y, f, Z, n, aa, ab, ac, ad, ae, af, ag, l, ah, o, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, y, A, E, L, O, Q, T, aa, ac, af, ak, am, ao, aq
	q = m.G0
	b = q - 176
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870644, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if r == c {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if s != 1 {
		goto f
	}
	d = Fn52838(m, b+24, 2, 12403)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	g = d + 4
	w = Fn9639(m, g, 1515769, 39)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = Fn8123(m, g, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = Fn9639(m, g, 428682, 23)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	aq = Fn59015(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
f:
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if H == G {
		goto g
	}
	e = Fn52838(m, b+24, 2, 12404)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	h = e + 4
	L = Fn9639(m, h, 1515769, 39)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = Fn8123(m, h, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = Fn9639(m, h, 1082223, 34)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	ao = Fn59015(m, e)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto b
	}
a:
	return
c:
	D = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn59015(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 21732
	*I(p.Add(a, v(u(b))+16)) = 518332
	au = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = au
	Fn52839(m, 18516420, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn58825(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto h
	}
	f = Fn52838(m, b+24, 2, 12405)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150336
	n = f + 4
	aa = Fn9639(m, n, 1515809, 42)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	ac = Fn8123(m, n, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	am = Fn59015(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
d:
	S = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn59015(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
h:
	l = 0
	*I(p.Add(a, k[67])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18516420), 4))), u(l))
	ah = base.AtomicLoad32_8u(m, l, i(18516448))
	if ah != 1 {
		goto b
	}
	o = 0
	base.AtomicStore32_8(m, o, i(18516448), o)
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18516424, 4)))
	Fn57688(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	al = *I(p.Add(a, k[68]))
	*I(p.Add(a, k[68])) = al + 1
	goto b
e:
	ae = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn59015(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
}
func Fn53499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, G, b, H, K, L, t, N, O, w, P, Q, R, T, U, V i
	var W, X, Y, c, Z, e, aa, f, ab, g, ac, x, ad, y, k, l i
	var n, o, z, A, C, D, E, q, r, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, F, as, at, h, au, av, aw, d i
	var ax, ay, az, aA j
	_, _ = Z, ab
	s = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	H = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if H != 0 {
		d = s
		goto a
	}
	K = Fn53182(m, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		d = s
		goto a
	}
	t = 0
	N = Fn54129(m, l0, t, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		d = t
		goto a
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	P = Fn53459(m, l0, l1, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		h = w
		goto d
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if R < 0 {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = T
	ax = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+16)) = ax
h:
	Fn54239(m, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(b))+20))
	c = i(*S(p.Add(a, v(u(b))+27)))
	Z = base.B2i32(c < 0)
	if c < 0 {
		goto i
	}
	e = c
j:
	aa = *I(p.Add(a, v(u(b))+36))
	f = i(*S(p.Add(a, v(u(b))+43)))
	ab = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	g = f
l:
	ac = *I(p.Add(a, v(u(b))+16))
	if c < 0 {
		goto m
	}
	x = b + 16
n:
	ad = *I(p.Add(a, v(u(b))+32))
	if f < 0 {
		goto o
	}
	y = b + 32
p:
	if u(g) < u(e) {
		goto q
	}
	k = e
r:
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = x
	o = y
	z = k
s:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if A != C {
		goto t
	}
	D = 1
	E = z + -1
	if E != 0 {
		n = n + D
		o = o + D
		z = E
		goto s
	}
	q = l
f:
	r = base.B2i32(e != g) | base.B2i32(q != 0)
	if r != 1 {
		F = c
		goto u
	}
	Fn53460(m, b+4, l0, b+32, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < an {
		goto v
	}
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
v:
	aA = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, u(l2))) = aA
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = aq
	ar = i(*B(p.Add(a, v(u(b))+27)))
	F = ar
u:
	if -1 < base.I32_extend8_s(F) {
		h = r
		goto d
	}
	as = *I(p.Add(a, v(u(b))+16))
	at = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, as, at&2147483647)
	a = m.M
	h = r
d:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < au {
		d = h
		goto a
	}
	av = *I(p.Add(a, v(u(b))+32))
	aw = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, av, aw&2147483647)
	a = m.M
	d = h
a:
	m.G0 = b + 48
	return d
b:
	return 0
c:
	aj = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ak {
		goto w
	}
	al = *I(p.Add(a, v(u(b))+32))
	am = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, al, am&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto b
g:
	U = *I(p.Add(a, v(u(b))+32))
	V = *I(p.Add(a, v(u(b))+36))
	Fn7948(m, b+16, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto h
e:
	af = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ag {
		goto x
	}
	ah = *I(p.Add(a, v(u(b))+16))
	ai = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto c
i:
	e = Y
	goto j
k:
	g = aa
	goto l
m:
	x = ac
	goto n
o:
	y = ad
	goto p
q:
	k = g
	goto r
t:
	q = A - C
	goto f
}
func Fn53541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, q, r, s, t, d, w, x, y, z, A, e, B, C i
	var D, E, F, f, G, H, K, L, N, g, O, P, Q, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, h i
	var k, l, n i
	var ak, al, am, an, ao, ap, aq, ar, as j
	b = m.G0
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto d
	}
	ak = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ak
	c = 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = q
e:
	d = l0 + 12
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if w < 0 {
		goto f
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = al
	h = 20
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = x
g:
	e = l0 + 24
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if B < 0 {
		goto h
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = am
	k = 32
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = C
i:
	f = l0 + 36
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if G < 0 {
		goto j
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = an
	l = 44
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = H
k:
	g = l0 + 48
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 59, 1))))
	if O < 0 {
		goto l
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ao
	n = 56
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = P
	return l0
d:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
m:
	return 0
n:
	return l0
a:
	ag = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < ah {
		goto o
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto m
f:
	y = *I(p.Add(a, v(u(l1))+12))
	z = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, d, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
b:
	ac = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < ad {
		goto p
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, ae, af&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
h:
	D = *I(p.Add(a, v(u(l1))+24))
	E = *I(p.Add(a, v(u(l1))+28))
	Fn7948(m, e, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto i
c:
	Y = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < Z {
		goto q
	}
	aa = *I(p.Add(a, v(u(l0))+24))
	ab = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto b
j:
	K = *I(p.Add(a, v(u(l1))+36))
	L = *I(p.Add(a, v(u(l1))+40))
	Fn7948(m, f, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto k
l:
	Q = *I(p.Add(a, v(u(l1))+48))
	R = *I(p.Add(a, v(u(l1))+52))
	Fn7948(m, g, Q, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto n
	}
	U = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < V {
		goto r
	}
	W = *I(p.Add(a, v(u(l0))+36))
	X = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, W, X&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
}
func Fn54122(m *base.Module, l0 int32) {
	a := m.M
	var d, s, c, t, w, x, e, y, g, h, z, l, A, C, D, E i
	var F, n, G, H, o, K, L, N, O, P, Q, q, r, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am i
	var f, an j
	_, _, _ = y, D, N
	d = 0
	s = m.G0
	c = s - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = d
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+16)) = f
	*B(p.Add(a, v(u(c))+15)) = b(d)
	Fn54124(m, l0, c+48, c+32, c+16, c+15)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if w != 1 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+52))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	y = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	g = e
d:
	if g == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = *I(p.Add(a, v(u(c))+48))
	if e < 0 {
		goto e
	}
	l = c + 48
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, h, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	n = *I(p.Add(a, k[38]))
	G = *I(p.Add(a, v(u(c))+32))
	H = i(*S(p.Add(a, v(u(c))+43)))
	if H < F {
		goto g
	}
	o = c + 32
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, n, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, u(l0)))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(q)
	*I(p.Add(a, v(u(l0))+4)) = q
j:
	R = i(*B(p.Add(a, v(u(c))+15)))
	Fn54117(m, c+48, c+32, c+16, R, 0, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ae = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, v(u(c))+16))
	ag = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, af, ag&2147483647)
	a = m.M
k:
	ah = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ah {
		goto l
	}
	ai = *I(p.Add(a, v(u(c))+32))
	aj = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
l:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ak {
		goto m
	}
	al = *I(p.Add(a, v(u(c))+48))
	am = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, al, am&2147483647)
	a = m.M
m:
	m.G0 = c + 64
	return
a:
	U = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < V {
		goto n
	}
	W = *I(p.Add(a, v(u(c))+16))
	X = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, W, X&2147483647)
	a = m.M
n:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < Y {
		goto o
	}
	Z = *I(p.Add(a, v(u(c))+32))
	aa = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
o:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ab {
		goto p
	}
	ac = *I(p.Add(a, v(u(c))+48))
	ad = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	return
c:
	g = x
	goto d
e:
	l = z
	goto f
g:
	o = G
	goto h
i:
	r = 0
	*B(p.Add(a, v(u(l0))+11)) = b(r)
	*B(p.Add(a, u(l0))) = b(r)
	goto j
}
func Fn54477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.M
	var o, a, e, q, r, s, t, w, x, y, z, h, A, C, D, E i
	var k, F, G, H, K, f, l, L, g, n, N, O, P, Q i
	var d j
	o = m.G0
	a = o - 1472
	m.G0 = a
	base.MemoryFill(m, a+1376, i(0), i(63))
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+1448)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 1440, 8))) = d
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1460, 4))) = e
	q = 1
	*B(p.Add(c, v(u(a))+1456)) = b(q)
	*I(p.Add(c, v(u(a))+1368)) = e
	*I(p.Add(c, v(u(a))+960)) = 100
	*I(p.Add(c, v(u(a))+956)) = a + 960
	*J(p.Add(c, base.MemoryEA(m, v(u(a+28)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+33)), 0, 8))) = d
	*B(p.Add(c, v(u(a))+48)) = b(e)
	*I(p.Add(c, v(u(a))+44)) = e
	*J(p.Add(c, v(u(a))+20)) = d
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 33, 1))))
	if r&16 != 0 {
		goto d
	}
	s = *I(p.Add(c, v(u(l1))+20))
	t = i(*B(p.Add(c, base.MemoryEA(m, v(u(s)), 49, 1))))
	if t&128 == 0 {
		goto e
	}
	Fn54359(m, l1, l2, l3, 4, a+1376, 507366, 1971, l5, 1)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	k = l0 | 7
	F = Fn54364(m, k, a+1376, a+956, a+1368, l3, a+1372, a+1468, 0, l5)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 1000 {
		goto f
	}
	H = Fn54370(m, k, a+1376, a+956, a+1368, l3, a+1372, a+1468, 0, l5)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 10 {
		goto g
	}
f:
	f = *I(p.Add(c, v(u(a))+1368))
	if f == 0 {
		goto c
	}
	l = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	c = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	g = l
h:
	n = *I(p.Add(c, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto h
	}
c:
	O = i(*B(p.Add(c, v(u(l1))+33)))
	if O&16 == 0 {
		goto i
	}
	Fn54401(m, a+8, 1)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = a + 1472
	return
d:
	h = 0
	Fn54413(m, a+8, h, a+1376, l1, h)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4)))
	D = *I(p.Add(c, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(c, v(u(a))+1452)) = a + 8
	Fn54348(m, l1, l2, l3, 12, 34, a+1376, 0, C, D, l5)
	c = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	x = *I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(c, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn54348(m, l1, l2, l3, 4, 34, a+1376, 0, x, y, l5)
	c = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
g:
	Fn58989(m, 795263, 507366, 1999)
	c = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55171(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, c, W, l, X, d, e, A, n, B, o, C, D, Y, Z, q i
	var r, b, E, F, G, K, f, aa, s, ab, t, L, ac, N, O, g i
	var ad, ae, w, x, af, ag, y, P, ah, Q, R, k, ai, aj, ak, z i
	var S, T, al, am, an, ao i
	var ap, aq, ar, as, at j
	V = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if c != 0 {
		goto c
	}
	Fn58989(m, 205425, 503434, 531)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = V
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if l != 0 {
		goto f
	}
	Fn58989(m, 205995, 503434, 532)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
f:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))))
	e = i(*H(p.Add(a, v(u(c))+2)))
	A = (d + e) * 20
	n = A + 28
	B = (A + 35) & 8388600
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	ap = j(*U(p.Add(a, v(u(o))+28)))
	if v(base.I64_extend_i32_u(B)+base.I64_extend_i32_u(C)) <= v(ap) {
		q = o
		r = C
		goto g
	}
	D = Fn59052(m, l, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	q = D
	r = Z
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = r + B
	b = q + r
	if n == 0 {
		goto h
	}
	base.MemoryFill(m, b, i(0), n)
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(d)
	*H(p.Add(a, v(u(b))+2)) = h(e)
	E = 0
	*H(p.Add(a, u(b))) = h(E)
	F = b + 28
	*I(p.Add(a, v(u(b))+8)) = F
	*H(p.Add(a, v(u(b))+4)) = h(e)
	G = e * 20
	if d != 0 {
		goto i
	}
	K = E
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = K
	if e == 0 {
		goto k
	}
	f = 0
l:
	aa = *I(p.Add(a, v(u(b))+8))
	s = aa + f
	ab = *I(p.Add(a, v(u(c))+8))
	t = ab + f
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aq
	L = 16
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+L)), 0, 4))) = ac
	N = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(t+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+N)), 0, 8))) = ar
	O = f + 20
	if G != O {
		f = O
		goto l
	}
k:
	if d == 0 {
		goto m
	}
	g = 0
n:
	ad = *I(p.Add(a, v(u(b))+8))
	ae = i(*H(p.Add(a, v(u(b))+2)))
	w = 20
	x = ad + ae*w + g
	af = *I(p.Add(a, v(u(c))+8))
	ag = i(*H(p.Add(a, v(u(c))+2)))
	y = af + ag*w + g
	as = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = as
	P = 16
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 4))) = ah
	Q = 8
	at = *J(p.Add(a, base.MemoryEA(m, v(u(y+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+Q)), 0, 8))) = at
	R = g + w
	if d*20 != R {
		g = R
		goto n
	}
m:
	k = 0
o:
	ai = *I(p.Add(a, v(u(l0))+68))
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 2, 2))))
	if u(aj) <= u(k) {
		goto p
	}
	ak = *I(p.Add(a, v(u(b))+8))
	z = ak + k*20
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if S == -1 {
		goto b
	}
	T = *I(p.Add(a, u(z)))
	if T == 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+168))
	am = Fn59051(m, al, T, S)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, u(z))) = am
b:
	k = k + 1
	goto o
i:
	K = F + G
	goto j
p:
	return b
e:
	return 0
}
func Fn56539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, k, l, n, f, g, G, o, e, b, q, H, K, L, N i
	var O, P, Q, R, r, S, T, U, V, W, s, X, Y, Z, aa, ab i
	var t, ac, ad, ae, af, ag, ah, w, x, ai, aj, y, ak, al, am, an i
	var ao, ap, aq, z, ar, as, A, at, au, av, aw, ax, C, ay, az, aA i
	var aB, aC, aD, aE i
	var D, aF, E j
	var F d
	_ = aD
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	h = i(u(c)>>1) & 15
	if h != 0 {
		goto d
	}
	D = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	k = base.I32_wrap_i64(D) & 131071
	l = base.B2i32(D&562949953421312 == 0)
	n = 499718
e:
	f = 302373
	g = *I(p.Add(a, v(u(l1))+36))
	if g == 0 {
		e = f
		goto c
	}
	if u(g+51200015) < 399999 {
		e = f
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if g == G {
		e = f
		goto c
	}
	if c&128 != 0 {
		goto f
	}
	o = 412285
g:
	e = o
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aF = *J(p.Add(a, v(u(l1))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, q, aF, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	P = *I(p.Add(a, v(u(l1))+20))
	Q = Fn56519(m, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = i(*B(p.Add(a, v(u(l1))+48)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	V = m.T0[U].(func(*base.Module, i, d) i)(m, r, base.F64_convert_i32_u(S))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	aa = m.T0[Z].(func(*base.Module, i, d) i)(m, s, base.F64_convert_i32_u(i(u(X)>>10)&1023))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	ac = *I(p.Add(a, v(u(l1))+36))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	af = m.T0[ae].(func(*base.Module, i, d) i)(m, t, base.F64_convert_i32_u(ac))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if c&32 != 0 {
		goto h
	}
	w = 98840
i:
	if c&1 != 0 {
		goto j
	}
	x = 83834
k:
	ai = Fn56519(m, ah, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if l != 0 {
		goto l
	}
	E = base.I64_extend_i32_u(k)
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, j, i) i)(m, y, E, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ap = Fn56519(m, ao, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if ar != 1 {
		F = d(0)
		goto n
	}
	as = i(*B(p.Add(a, v(u(l1))+49)))
	if as&128 != 0 {
		goto o
	}
	A = -3
p:
	at = *I(p.Add(a, v(u(l1))+52))
	F = base.F64_convert_i32_u((A + i(u(at)>>20)&1023) & 65535)
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 28, 4)))
	aw = m.T0[av].(func(*base.Module, i, d) i)(m, z, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	ay = *I(p.Add(a, v(u(l1))+128))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 28, 4)))
	aB = m.T0[aA].(func(*base.Module, i, d) i)(m, C, base.F64_convert_i32_u(ay))
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	aD = Fn26892(m, l0, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	return
d:
	k = i(512) << (uint(h) % 32) & 130048
	l = 0
	n = 470880
	goto e
f:
	o = 312922
	goto g
a:
	return
h:
	w = n
	goto i
j:
	x = w
	goto k
l:
	E = 0
	goto m
o:
	A = -2
	goto p
}
func Fn56592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, G, c, q, r, K, L, s, N, t, w, O, P, Q, R, S i
	var d, o, g, x, y, T, W, X, z, A, Y, Z, aa, ab, ac, ad i
	var ae, af, n, ag, C, D, ah, ai, aj, ak, E, al, am, an, l, ao i
	var F, ap, aq, ar, as, at, au, av i
	var k, e, aw, ax, ay, az, aA, aB, aC j
	_, _, _, _, _, _, _, _, _, _, _ = K, O, T, Y, as, au, ax, ay, az, aA, aB
	f = 0
	G = m.G0
	c = G - 1168
	m.G0 = c
	q = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	r = c + 36
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = r
	K = 28
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	s = 1
	N = L + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(N))
	t = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	w = c + 580
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = w
	O = 572
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	Q = P + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(Q))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 2))))
	if S != 0 {
		goto e
	}
	d = c + 16
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	x = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	y = c + 580
	*I(p.Add(a, v(u(d))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(x))) = y
	T = 556
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	X = W + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(X))
	*J(p.Add(a, u(d))) = e
	z = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	A = c + 36
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	Y = 12
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aa = Z + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aa))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ab = *I(p.Add(a, u(l0)))
	ac = Fn53374(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = 776
	*I(p.Add(a, v(u(c))+1152)) = 513745
	ae = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+4))
	n = 0
	ag = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = af&(n-ag&131071) + 1
	aw = *J(p.Add(a, v(u(c))+1152))
	*J(p.Add(a, v(u(c))+8)) = aw
	C = 8
	D = l0 + C
	ah = Fn53750(m, c+1160, D, 2, n, n, c+C, c+16, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 73, 1))))
	if 1 < u((ak+-1)&255) {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+1116))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 14862258, 1))))
	if al != 1 {
		goto f
	}
	*I(p.Add(a, v(u(c))+1116)) = 2
f:
	if E != 2 {
		goto c
	}
	am = i(*B(p.Add(a, v(u(c))+1106)))
	if am != 1 {
		goto g
	}
	an = *I(p.Add(a, v(u(c))+1108))
	l = an<<6&8128 + 18416584
	ao = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ao + -1 {
	case 0, 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	ax = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	F = 0
	*I(p.Add(a, v(u(c))+1108)) = F
	*B(p.Add(a, v(u(c))+1106)) = b(F)
g:
	*I(p.Add(a, v(u(c))+1116)) = 2
c:
	Fn56593(m, aj, l0, D, 0, l1, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	au = Fn53157(m, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	m.G0 = c + 1168
	return
a:
	ar = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn53157(m, c+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
d:
	return
k:
	aB = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	aA = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	az = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	ay = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
}
func Fn56627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, b, o, L, N, q, O, P, Q, r, R, T, U, s, V, W i
	var X, d, Y, Z, aa, ab, ac, e, t, w, x, y, ad, f, g, ae i
	var z, c, A, af, h, ag, ah, ai, l, B, C, D, n, E, F, G i
	var aj, ak, al i
	var am j
	_, _, _, _ = T, W, ah, aj
	K = m.G0
	b = K - 512
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4))) = 3804
	*I(p.Add(a, v(u(b))+496)) = 513745
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 508, 4))) = l0
	am = *J(p.Add(a, v(u(b))+496))
	*J(p.Add(a, v(u(b))+24)) = am
	o = Fn54335(m, l4, l3, l5, b+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	q = Fn53429(m, N, l0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4))) = 8
	Fn57561(m, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 128, 4))) = 1
c:
	m.G0 = b + 512
	return o
d:
	Fn53430(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = Fn56629(m, b+344, b+508, b+504)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150416
	T = Fn59015(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = Fn52838(m, b+192, 1, 15117)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	W = Fn59015(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = *I(p.Add(a, k[69]))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	Fn57945(m, d, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 96, 4)))
	Fn57945(m, d, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn54513(m, d, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l4))+8))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	ad = 0
	f = *I(p.Add(a, k[70]))
	g = (ad - f) & e
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if ae <= -1 {
		goto e
	}
	c = y
b:
	if u(f) <= u(c) {
		goto f
	}
	if c != 0 {
		goto g
	}
	A = 0
h:
	Fn57945(m, d, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = Fn52838(m, b+32, 1, 12447)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4))) = 3822
	*I(p.Add(a, v(u(h))+152)) = 513745
	*I(p.Add(a, u(h))) = 11200404
	ah = Fn59017(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	z = 0
	if x&65535 == z {
		c = z
		goto b
	}
	c = (f + -1) & (e + y)
	goto b
f:
	l = *I(p.Add(a, v(u(g))+34))
	B = 24
	C = 65280
	D = 8
	n = *I(p.Add(a, v(u(g))+4))
	E = 24
	F = 65280
	G = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = n<<(uint(E)%32) | n&F<<(uint(G)%32) | (i(u(n)>>(uint(G)%32))&F | i(u(n)>>(uint(E)%32)))
	*I(p.Add(a, v(u(b))+12)) = l<<(uint(B)%32) | l&C<<(uint(D)%32) | (i(u(l)>>(uint(D)%32))&C | i(u(l)>>(uint(B)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = (f + -1) & e
	aj = Fn9386(m, d, 1557723, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = g + c
	goto h
}
func Fn56882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, d, r, s, t, e, f, w, x, y, g, z i
	var A, C, D, E, F, G, H, K, L, N, O, P, Q, R, h, S i
	var T, U, V, W, X, k i
	var Y, Z, aa j
	l = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(l)
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = c + 15
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch o {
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
	default:
	}
	Fn58989(m, 0, 508227, 172)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	return k
l:
	X = *I(p.Add(a, u(l0)))
	k = base.B2i32(X == 5)
	goto d
b:
	W = i(*B(p.Add(a, v(u(c))+15)))
	if W != 1 {
		goto e
	}
	goto l
m:
	R = *I(p.Add(a, v(u(c))+28))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if h == 0 {
		goto n
	}
	S = *I(p.Add(a, v(u(c))+16))
	m.T0[h].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto o
	}
n:
	V = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = V + 1
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = Q + 1
	goto b
h:
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	O = Fn56885(m, l0, N+98408, c+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	goto c
i:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	K = Fn56885(m, l0, H+98392, c+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	goto b
j:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	E = Fn56885(m, l0, D+98376, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	goto c
k:
	k = 1
	goto d
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if (t-e)>>3 == f {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 11175844
	*I(p.Add(a, v(u(c))+24)) = 23882
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(e+f<<3)), 0, 8)))
	*I(p.Add(a, v(u(c))+16)) = c + 4
	Fn56884(m, Z, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto p
	}
	goto m
f:
	Fn53945(m, c+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, d, r-d)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
q:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(l0))+4)) = s
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = Y
	goto c
a:
	return 0
p:
	x = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if g == 0 {
		goto r
	}
	z = *I(p.Add(a, v(u(c))+16))
	m.T0[g].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57178(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, s, t, w j
	var x, c, d, y, g, z, l, A, e, C, D, E, F, G, H, K i
	var L, N, h, O, n, P, Q, R, S, T, V, W, X, Y, Z, aa i
	var ab, ac, ad, f, ae, o, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as i
	_, _, _, _, _, _, _, _, _, _ = G, R, T, Y, af, ah, ak, an, ap, ar
	q = l1
	x = m.G0
	c = x - 224
	m.G0 = c
	d = Fn58867(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 1))) = b(g)
	*I(p.Add(a, v(u(d))+428)) = g
	Fn58903(m, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 1
	*B(p.Add(a, v(u(d))+236)) = b(l)
	A = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(A))
	C = base.AtomicLoad32_8u(m, e, i(28))
	if C != l {
		goto e
	}
	D = 0
	base.AtomicStore32_8(m, e, i(28), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[68])) = H + 1
e:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(K)
	*I(p.Add(a, v(u(c))+216)) = 0
	*J(p.Add(a, v(u(c))+208)) = 0
	*J(p.Add(a, v(u(c))+200)) = 4294967295
	*J(p.Add(a, v(u(c))+192)) = -1
	*I(p.Add(a, v(u(c))+184)) = l2
	*U(p.Add(a, v(u(c))+176)) = u(q)
	*I(p.Add(a, v(u(c))+188)) = l3
	*I(p.Add(a, v(u(c))+180)) = 3
	Fn57158(m, c+176, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn57159(m, c+176, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = Fn57161(m, c+16, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = Fn57164(m, h, c+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	T = Fn57162(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+172)) = 1150
	*I(p.Add(a, v(u(c))+168)) = 512443
	W = *I(p.Add(a, k[71]))
	s = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = s
	Fn52839(m, W, c+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn58906(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = d
	Fn58874(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn58876(m, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if n != 10 {
		goto c
	}
	ac = 0
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459668, 1))))
	if ad&1 == ac {
		goto c
	}
	f = Fn52838(m, c+16, 3, 12474)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	o = f + 4
	af = Fn9639(m, o, 1549015, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	ah = Fn57160(m, c+176, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	ap = Fn59015(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
c:
	ar = Fn57157(m, c+176)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		m.G0 = c + 224
		return n
	}
b:
	return 0
a:
	am = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = Fn57157(m, c+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
f:
	Q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn57162(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
d:
	aj = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn59015(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn57184(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var r, l, s, t, w, x j
	var y, c, d, z, g, A, n, C, e, D, E, F, G, H, K, L i
	var N, O, h, P, o, Q, R, S, T, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, f, af, q, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at i
	_, _, _, _, _, _, _, _, _, _ = H, S, V, Z, ag, ai, al, ao, aq, as
	r = l1
	y = m.G0
	c = y - 224
	m.G0 = c
	d = Fn58867(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 1))) = b(g)
	*I(p.Add(a, v(u(d))+428)) = g
	Fn58903(m, d, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(d))+236)) = b(n)
	C = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(C))
	D = base.AtomicLoad32_8u(m, e, i(28))
	if D != n {
		goto e
	}
	E = 0
	base.AtomicStore32_8(m, e, i(28), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[68])) = K + 1
e:
	l = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = l
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(L)
	*I(p.Add(a, v(u(c))+216)) = 0
	*J(p.Add(a, v(u(c))+208)) = 0
	*U(p.Add(a, v(u(c))+176)) = u(r)
	*J(p.Add(a, v(u(c))+200)) = l3
	*I(p.Add(a, v(u(c))+180)) = 5
	*I(p.Add(a, v(u(c))+184)) = l2
	Fn57158(m, c+176, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn57159(m, c+176, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = Fn57161(m, c+16, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = Fn57164(m, h, c+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	V = Fn57162(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+172)) = 1376
	*I(p.Add(a, v(u(c))+168)) = 512443
	X = *I(p.Add(a, k[71]))
	t = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = t
	Fn52839(m, X, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn58906(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = d
	Fn58874(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn58876(m, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o != 10 {
		goto c
	}
	ad = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459668, 1))))
	if ae&1 == ad {
		goto c
	}
	f = Fn52838(m, c+16, 3, 12476)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	q = f + 4
	ag = Fn9639(m, q, 1549015, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = Fn57160(m, c+176, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	aq = Fn59015(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
c:
	as = Fn57157(m, c+176)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = c + 224
		return o
	}
b:
	return 0
a:
	an = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn57157(m, c+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto b
f:
	R = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn57162(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
d:
	ak = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn59015(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn57285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, o, q, r, s, t, w, x j
	var H, y, n, K, c, z, A, B, C, L, N, D, O, d, e, f i
	var g, h, P, k, Q, E, F, G, R, T, U, V, W, X i
	_ = O
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l) <= 8191 {
		goto b
	}
	if 9223372036854775807 <= v(l) {
		goto c
	}
	if base.B2i32(l&511 == 0) == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if y < 0 {
		goto e
	}
	n = y
f:
	if n == 0 {
		goto g
	}
	if 32 <= u(n) {
		goto h
	}
	K = *I(p.Add(a, u(l0)))
	if 7 <= u(K) {
		goto i
	}
	base.MemoryFill(m, l1, i(0), i(512))
	c = *I(p.Add(a, u(l0)))
	z = 24
	A = 65280
	B = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c<<(uint(z)%32) | c&A<<(uint(B)%32) | (i(u(c)>>(uint(B)%32))&A | i(u(c)>>(uint(z)%32)))
	b = *J(p.Add(a, v(u(l0))+8))
	o = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	w = 4278190080
	x = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = b<<(uint(o)%64) | b&q<<(uint(r)%64) | (b&s<<(uint(t)%64) | b&w<<(uint(x)%64)) | (j(v(b)>>(uint(x)%64))&w | j(v(b)>>(uint(t)%64))&s | (j(v(b)>>(uint(r)%64))&q | j(v(b)>>(uint(o)%64))))
	C = 16
	L = *I(p.Add(a, v(u(l0))+16))
	N = i(*S(p.Add(a, v(u(l0))+27)))
	if N < 0 {
		goto j
	}
	D = l0 + C
k:
	O = Fn9466(m, l1+C, D, 31)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = 24
	f = 65280
	g = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = d<<(uint(e)%32) | d&f<<(uint(g)%32) | (i(u(d)>>(uint(g)%32))&f | i(u(d)>>(uint(e)%32)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l1))+4)) = h<<(uint(e)%32) | h&f<<(uint(g)%32) | (i(u(h)>>(uint(g)%32))&f | i(u(h)>>(uint(e)%32)))
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	k = m.T0[P].(func(*base.Module, i, i) i)(m, l1, 508)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	E = 24
	F = 65280
	G = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 508, 4))) = k<<(uint(E)%32) | k&F<<(uint(G)%32) | (i(u(k)>>(uint(G)%32))&F | i(u(k)>>(uint(E)%32)))
	return
i:
	Fn58989(m, 1446432, 510431, 450)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 887396, 510431, 448)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1464921, 510431, 447)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1086316, 510431, 445)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 763462, 510431, 444)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 843745, 510431, 443)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = H
	goto f
j:
	D = L
	goto k
a:
	return
}
func Fn57426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var t, b, w, n, x, y, o, z, A, B, q, C, D, c, E, F i
	var g, G, H, K, L, r, N, O, P, Q, R, S, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af i
	var s, e, ag, h, ah, ai, l, aj, d, f j
	_, _ = W, ae
	t = m.G0
	b = t - 16
	m.G0 = b
	s = 1
	w = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	if n == 0 {
		f = s
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y != 0 {
		goto f
	}
	o = 0
	Fn52178(m, 1138, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = s
c:
	m.G0 = b + 16
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = Fn52798(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, v(u(l1))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1720
	*I(p.Add(a, v(u(b))+8)) = 518255
	ag = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ag
	Fn52839(m, c+1600, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 1
	if q == 0 {
		d = h
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18416192, 4)))
	if F != q {
		d = h
		goto b
	}
	g = *I(p.Add(a, k[72]))
	if g != 0 {
		goto g
	}
	Fn58989(m, 207174, 518255, 1726)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	goto e
a:
	return 0
b:
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(Y))
	Z = base.AtomicLoad32_8u(m, c, i(1628))
	if Z != 1 {
		f = d
		goto c
	}
	aa = 0
	base.AtomicStore32_8(m, c, i(1628), aa)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[68])) = af + 1
	f = d
	goto c
i:
	*J(p.Add(a, v(u(r))+16)) = l
	d = 0
	goto b
d:
	O = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, c, i(1628))
	if Q != 1 {
		goto j
	}
	R = 0
	base.AtomicStore32_8(m, c, i(1628), R)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1604, 4)))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[68])) = X + 1
j:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	ah = m.T0[K].(func(*base.Module, i) j)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if v(e) < v(ah) {
		d = h
		goto b
	}
	r = *I(p.Add(a, k[72]))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if e&511 == 0 {
		goto l
	}
	l = e
m:
	if v(ai) <= v(l) {
		goto i
	}
	Fn58989(m, 261153, 508444, 50)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	goto e
l:
	l = e | 12
	goto m
k:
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
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58011(m *base.Module, l0 int32) {
	a := m.M
	var aa, c, ab, f, A, ac, s, C, g, D, E, t, ad, ae, j, af i
	var d, w, ag, ah, l, x, F, e, y, G, J, K, h, z, L, ai i
	var aj, n, N, O, P, o, Q, R, T, ak, al, am, an, q, U, V i
	var W, r, X, Y, Z, ao, ap, aq, ar, as i
	_, _ = al, ap
	aa = m.G0
	c = aa - 64
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = Fn57716(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	s = 0
	C = (s - ab) & f
	g = *I(p.Add(a, k[70]))
	D = C + (g - A<<1)
	E = D + -8
	t = s - g
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-7)), 0, 1))))
	j = E&t + ad<<8 + ae
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if af < s {
		goto d
	}
	if f == j {
		goto b
	}
	d = j
e:
	w = d & t
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	l = ag<<8 | ah
	if u(g) <= u(l) {
		goto f
	}
	if l != 0 {
		goto g
	}
	x = 0
h:
	if f != x {
		d = x
		goto e
	}
	L = d
i:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(ai)
	*I(p.Add(a, v(u(l0))+8)) = L
	m.G0 = c + 64
	return
b:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 34, 4)))
	U = 24
	V = 65280
	W = 8
	r = *I(p.Add(a, v(u(w))+4))
	X = 24
	Y = 65280
	Z = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = r<<(uint(X)%32) | r&Y<<(uint(Z)%32) | (i(u(r)>>(uint(Z)%32))&Y | i(u(r)>>(uint(X)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = q<<(uint(U)%32) | q&V<<(uint(W)%32) | (i(u(q)>>(uint(W)%32))&V | i(u(q)>>(uint(U)%32)))
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+36)) = (g + -1) & d
	ao = *I(p.Add(a, k[69]))
	ap = Fn9386(m, ao, 1557723, c+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 34, 4)))
	N = 24
	O = 65280
	P = 8
	o = *I(p.Add(a, v(u(y))+4))
	Q = 24
	R = 65280
	T = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = o<<(uint(Q)%32) | o&R<<(uint(T)%32) | (i(u(o)>>(uint(T)%32))&R | i(u(o)>>(uint(Q)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n<<(uint(N)%32) | n&O<<(uint(P)%32) | (i(u(n)>>(uint(P)%32))&O | i(u(n)>>(uint(N)%32)))
	*I(p.Add(a, u(c))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = F & e
	ak = *I(p.Add(a, k[69]))
	al = Fn9386(m, ak, 1557723, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088700, 501520, 746)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if f == j {
		goto b
	}
	F = g + -1
	e = j
k:
	y = e & t
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	J = 8
	K = (G<<(uint(J)%32) | i(u(G)>>(uint(J)%32))) & 65535
	if K != 0 {
		goto l
	}
	h = 0
m:
	if u(g) <= u(h) {
		goto j
	}
	if h != 0 {
		goto n
	}
	z = 0
o:
	if f != z {
		e = z
		goto k
	}
	L = e
	goto i
g:
	x = w + l
	goto h
l:
	h = F & (e + K)
	goto m
n:
	z = y + h
	goto o
}
func Fn58430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, bt, r, aa, ab, ac, ad, c, s, x, ae, af, bu, ag, ah, bv i
	var bw, ai, aj, bx, by, bz, ak, al, C, am, an, ao, ap, aq, bA, ar i
	var as, bB, bC, at, au, bD, bE, bF, l, f, bG, av, L, N, aw, ax i
	var O, bH, bI, P, Q, q, ay, R, az, aA, T, aB, bJ, aC, aD, d i
	var t, y, aE, aF, bK, aG, aH, bL, bM, aI, aJ, bN, bO, bP, aK, aL i
	var D, aM, aN, aO, aP, aQ, bQ, aR, aS, bR, bS, aT, aU, bT, bU, bV i
	var n, k, bW, z, bX, bY, aV, bZ, aW, b0, aX, b1, E, V, b2, b3 i
	var aY, aZ, b4, b5, a0, a1, b6, W, X, b7, a2, F, Y, a3, a4, a5 i
	var e, w, A, a6, a7, b8, a8, a9, b9, ca, ba, bb, cb, cc, cd, bc i
	var bd, G, be, bf, bg, bh, bi, ce, bj, bk, cf, cg, bl, bm, ch, ci i
	var cj, o, g, J, bn, ck, cl, cm, cn, bo, bp, bq, br, co, bs, K i
	var cp j
	Z = 0
	bt = m.G0
	r = bt - 16
	m.G0 = r
	aa = l0 + 1
	if u(l1) < u(aa) {
		K = Z
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = aa
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	ac = r + 12
	ad = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(l1) <= u(c) {
		l = ad
		f = ad
		goto a
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	x = s & 255
	if s < 0 {
		goto k
	}
	l = c + 1
	f = x
a:
	*I(p.Add(a, u(ac))) = l
	bG = *I(p.Add(a, v(u(r))+12))
	if bG == 0 {
		K = Z
		goto e
	}
	av = f * 96
	L = av + 36
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	ax = (av + 43) & -24
	cp = j(*U(p.Add(a, v(u(N))+28)))
	if v(base.I64_extend_i32_u(aw)+base.I64_extend_i32_u(ax)) <= v(cp) {
		P = N
		Q = aw
		goto g
	}
	O = Fn59052(m, l2, L)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto h
	}
	if O != 0 {
		goto l
	}
	q = 0
m:
	if L == 0 {
		goto n
	}
	base.MemoryFill(m, q, i(0), L)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4))) = q + 36
	*I(p.Add(a, v(u(q))+24)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4))) = f
	ay = 0
	*I(p.Add(a, v(u(q))+4)) = ay
	*I(p.Add(a, u(q))) = l2
	if f == ay {
		goto o
	}
	R = q + 124
	az = f
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = l2
	aA = az + -1
	if aA != 0 {
		R = R + 96
		az = aA
		goto p
	}
	*I(p.Add(a, v(u(q))+8)) = ab
	T = 36
	aB = f
q:
	bJ = *I(p.Add(a, v(u(q))+28))
	aC = r + 12
	aD = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if u(l1) <= u(d) {
		n = aD
		k = aD
		goto b
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	y = t & 255
	if t < 0 {
		goto r
	}
	n = d + 1
	k = y
b:
	*I(p.Add(a, u(aC))) = n
	bW = *I(p.Add(a, v(u(r))+12))
	if bW == 0 {
		goto f
	}
	z = bJ + T
	if u(k) < 1023 {
		a3 = k
		goto s
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 68, 4)))
	aV = bY + (k+-1023)*40
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 1))))
	if bZ&64 == 0 {
		goto t
	}
	aW = -1
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	aX = b0 & 1023
	if aX == 0 {
		F = aW
		goto d
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	E = b1
	V = 0
u:
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 2))))
	if b2&4095 != 0 {
		goto i
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if b3 != aV {
		goto i
	}
	Y = V
j:
	a3 = Y
s:
	*H(p.Add(a, base.MemoryEA(m, v(u(z+-36)), 0, 2))) = h(a3)
	a4 = r + 12
	a5 = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if u(l1) <= u(e) {
		o = a5
		g = a5
		goto c
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	A = w & 255
	if w < 0 {
		goto v
	}
	o = e + 1
	g = A
c:
	*I(p.Add(a, u(a4))) = o
	J = *I(p.Add(a, v(u(r))+12))
	if J == 0 {
		goto f
	}
	bn = z + -8
	if g == -1 {
		goto w
	}
	if u(l1) < u(J+g) {
		goto f
	}
	ck = Fn59051(m, l2, J, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = ck
	cm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 1))) = b(cm)
	cn = *I(p.Add(a, v(u(r))+12))
	bo = cn + g
	*I(p.Add(a, v(u(r))+12)) = bo
	bq = bo
x:
	br = aB + -1
	if br != 0 {
		T = T + 96
		aB = br
		goto q
	}
	bs = bq
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	K = bs
e:
	m.G0 = r + 16
	return K
k:
	if 4294967231 < u(s) {
		goto z
	}
	ae = 0
	af = c + 2
	if u(l1) < u(af) {
		l = ae
		f = ae
		goto a
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	l = af
	f = x<<8&16128 | bu
	goto a
z:
	if 4294967263 < u(s) {
		goto A
	}
	ag = 0
	ah = c + 3
	if u(l1) < u(ah) {
		l = ag
		f = ag
		goto a
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	l = ah
	f = bv<<8 | x<<16&2031616 | bw
	goto a
A:
	if 4294967279 < u(s) {
		goto B
	}
	ai = 0
	aj = c + 4
	if u(l1) < u(aj) {
		l = ai
		f = ai
		goto a
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	l = aj
	f = bx<<16 | x<<24&251658240 | by<<8 | bz
	goto a
B:
	if 4294967287 < u(s) {
		goto C
	}
	ak = 0
	al = c + 5
	if u(l1) < u(al) {
		l = ak
		f = ak
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
	am = 24
	an = 65280
	ao = 8
	l = al
	f = C<<(uint(am)%32) | C&an<<(uint(ao)%32) | (i(u(C)>>(uint(ao)%32))&an | i(u(C)>>(uint(am)%32)))
	goto a
C:
	if 4294967291 < u(s) {
		goto D
	}
	ap = 0
	aq = c + 2
	if u(l1) < u(aq) {
		l = ap
		f = ap
		goto a
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	l = aq
	f = x<<8 | bA | -1024
	goto a
D:
	if 4294967293 < u(s) {
		goto E
	}
	ar = 0
	as = c + 3
	if u(l1) < u(as) {
		l = ar
		f = ar
		goto a
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	l = as
	f = x<<16 | bB<<8 | bC | -131072
	goto a
E:
	at = 0
	au = c + 4
	if u(l1) < u(au) {
		l = at
		f = at
		goto a
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	l = au
	f = bD<<16 | bE<<8 | bF | -16777216
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4))) = Q + ax
	q = P + Q
	goto m
l:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	P = O
	Q = bI
	goto g
h:
	return 0
f:
	K = 0
	goto e
o:
	*I(p.Add(a, v(u(q))+8)) = ab
	co = *I(p.Add(a, v(u(r))+12))
	bs = co
	goto y
r:
	if 4294967231 < u(t) {
		goto F
	}
	aE = 0
	aF = d + 2
	if u(l1) < u(aF) {
		n = aE
		k = aE
		goto b
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	n = aF
	k = y<<8&16128 | bK
	goto b
F:
	if 4294967263 < u(t) {
		goto G
	}
	aG = 0
	aH = d + 3
	if u(l1) < u(aH) {
		n = aG
		k = aG
		goto b
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	n = aH
	k = bL<<8 | y<<16&2031616 | bM
	goto b
G:
	if 4294967279 < u(t) {
		goto H
	}
	aI = 0
	aJ = d + 4
	if u(l1) < u(aJ) {
		n = aI
		k = aI
		goto b
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	n = aJ
	k = bN<<16 | y<<24&251658240 | bO<<8 | bP
	goto b
H:
	if 4294967287 < u(t) {
		goto I
	}
	aK = 0
	aL = d + 5
	if u(l1) < u(aL) {
		n = aK
		k = aK
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	aM = 24
	aN = 65280
	aO = 8
	n = aL
	k = D<<(uint(aM)%32) | D&aN<<(uint(aO)%32) | (i(u(D)>>(uint(aO)%32))&aN | i(u(D)>>(uint(aM)%32)))
	goto b
I:
	if 4294967291 < u(t) {
		goto J
	}
	aP = 0
	aQ = d + 2
	if u(l1) < u(aQ) {
		n = aP
		k = aP
		goto b
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	n = aQ
	k = y<<8 | bQ | -1024
	goto b
J:
	if 4294967293 < u(t) {
		goto K
	}
	aR = 0
	aS = d + 3
	if u(l1) < u(aS) {
		n = aR
		k = aR
		goto b
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	n = aS
	k = y<<16 | bR<<8 | bS | -131072
	goto b
K:
	aT = 0
	aU = d + 4
	if u(l1) < u(aU) {
		n = aT
		k = aT
		goto b
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	n = aU
	k = bT<<16 | bU<<8 | bV | -16777216
	goto b
L:
	Y = X
	goto j
d:
	Y = F
	goto j
t:
	aZ = -1
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if b5&4 != 0 {
		goto M
	}
	a0 = 10
N:
	a1 = i(u(b4)>>(uint(a0)%32)) & 1023
	if a1 == 0 {
		F = aZ
		goto d
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	W = b6
	X = 0
O:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aV != b7 {
		goto P
	}
	goto L
i:
	aY = V + 1
	if aX != aY {
		E = E + 12
		V = aY
		goto u
	}
	F = aW
	goto d
M:
	a0 = 20
	goto N
Q:
	F = aZ
	goto d
P:
	a2 = X + 1
	if a1 != a2 {
		W = W + 12
		X = a2
		goto O
	}
	goto Q
v:
	if 4294967231 < u(w) {
		goto R
	}
	a6 = 0
	a7 = e + 2
	if u(l1) < u(a7) {
		o = a6
		g = a6
		goto c
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	o = a7
	g = A<<8&16128 | b8
	goto c
R:
	if 4294967263 < u(w) {
		goto S
	}
	a8 = 0
	a9 = e + 3
	if u(l1) < u(a9) {
		o = a8
		g = a8
		goto c
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	o = a9
	g = b9<<8 | A<<16&2031616 | ca
	goto c
S:
	if 4294967279 < u(w) {
		goto T
	}
	ba = 0
	bb = e + 4
	if u(l1) < u(bb) {
		o = ba
		g = ba
		goto c
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	o = bb
	g = cb<<16 | A<<24&251658240 | cc<<8 | cd
	goto c
T:
	if 4294967287 < u(w) {
		goto U
	}
	bc = 0
	bd = e + 5
	if u(l1) < u(bd) {
		o = bc
		g = bc
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
	be = 24
	bf = 65280
	bg = 8
	o = bd
	g = G<<(uint(be)%32) | G&bf<<(uint(bg)%32) | (i(u(G)>>(uint(bg)%32))&bf | i(u(G)>>(uint(be)%32)))
	goto c
U:
	if 4294967291 < u(w) {
		goto V
	}
	bh = 0
	bi = e + 2
	if u(l1) < u(bi) {
		o = bh
		g = bh
		goto c
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	o = bi
	g = A<<8 | ce | -1024
	goto c
V:
	if 4294967293 < u(w) {
		goto W
	}
	bj = 0
	bk = e + 3
	if u(l1) < u(bk) {
		o = bj
		g = bj
		goto c
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	o = bk
	g = A<<16 | cf<<8 | cg | -131072
	goto c
W:
	bl = 0
	bm = e + 4
	if u(l1) < u(bm) {
		o = bl
		g = bl
		goto c
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	o = bm
	g = ch<<16 | ci<<8 | cj | -16777216
	goto c
w:
	bp = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 1))) = b(bp)
	bq = J
	goto x
}
func Fn59042(m *base.Module, l0 int32) {
	a := m.M
	var R, S, T, V, W, s, X, t, Y, w, Z, x, y, aa, z, ab i
	var A, e, ac, ad, C, f, ae, af, ag, D, E, F, h, ah, b, ai i
	var j, G, aj, H, k, J, ak, l, K, c, al, n, L, am, N, o i
	var O, d, g, an, q, P, ao, r, Q, ap i
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if R&14 == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if S == 0 {
		goto d
	}
	Fn54675(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn54730(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	if W != 2 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	if s == 0 {
		goto b
	}
	Fn53150(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	if t == 0 {
		goto b
	}
	Fn9058(m, t)
	a = m.M
b:
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(280), 4)))))
	if Y != 2 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if w == 0 {
		goto e
	}
	Fn53150(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+284))
	if x == 0 {
		goto e
	}
	Fn9058(m, x)
	a = m.M
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if y == 0 {
		goto c
	}
	Fn53150(m, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+296))
	if z == 0 {
		goto c
	}
	Fn9058(m, z)
	a = m.M
c:
	Fn53885(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = l0 + 176
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if e == 0 {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn53921(m, A, ac)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn53921(m, A, ad)
	a = m.M
	Fn9058(m, e)
	a = m.M
h:
	C = l0 + 188
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if f == 0 {
		goto i
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn53921(m, C, ae)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn53921(m, C, af)
	a = m.M
	Fn9058(m, f)
	a = m.M
i:
	ag = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, ag)
	a = m.M
	D = 0
	*I(p.Add(a, v(u(l0))+20)) = D
	E = *I(p.Add(a, v(u(l0))+56))
	if E&1072693248 == D {
		goto j
	}
	F = E
	h = 0
k:
	ah = *I(p.Add(a, v(u(l0))+68))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(ah+h*40)), 36, 4)))
	if b == 0 {
		l = F
		goto l
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if ai == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	j = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aj = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = G
	if j == b {
		goto f
	}
	k = j
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn9058(m, k)
	a = m.M
	if J != b {
		k = J
		goto m
	}
f:
	Fn9058(m, b)
	a = m.M
	ak = *I(p.Add(a, v(u(l0))+56))
	l = ak
l:
	K = h + 1
	if u(K) < u(i(u(l)>>20)&1023) {
		F = l
		h = K
		goto k
	}
j:
	c = *I(p.Add(a, v(u(l0))+72))
	if c == 0 {
		goto n
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if al == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	n = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = L
	if n == c {
		goto g
	}
	o = n
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn9058(m, o)
	a = m.M
	if O != c {
		o = O
		goto o
	}
g:
	Fn9058(m, c)
	a = m.M
n:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	if d == 0 {
		goto p
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, g, an-g)
	a = m.M
q:
	Fn9058(m, d)
	a = m.M
p:
	q = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	Fn59059(m, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if P == 0 {
		goto r
	}
	r = P
s:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn59057(m, q, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if Q != 0 {
		r = Q
		goto s
	}
r:
	return
a:
	return
}
func Fn59062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, k, aL, aM, aN, bP, aO, aP, aQ, aR, l, ak, bQ, bR, aS, bS i
	var c, aT, aU, n, bT, bU, bV, al, S, bW, aV, E, F, T, aW, aX i
	var am, d, o, w, an, U, r, aY, G, x, V, aZ, K, bX, W, a0 i
	var X, a1, ao, a2, ap, L, a3, aq, z, y, A, ar, as, at, a4, a5 i
	var a6, Y, N, Z, O, aa, ab, a7, ac, a8, au, a9, av, aw, ba, bb i
	var g, s, ad, e, ae, q, bY, bZ, b0, b1, bc, b2, bd, b3, b4, C i
	var P, ax, ay, be, bf, bg, az, aA, aB, b5, bh, bi, aC, aD, bj, bk i
	var f, Q, aE, af, aF, ag, bl, bm, bn, aG, bo, bp, bq, br, aH, D i
	var aI, R, bs, bt, bu, bv, aJ, bw, bx, by, bz, bA, bB, ah, bC, ai i
	var bD, b6, bE, bF, bG, bH, aj, b7, bI, b8, b9, bJ, bK, ca, cb, cc i
	var cd, ce, cf, cg, bL, bM, bN, aK, t i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq j
	_, _, _, _ = b8, ca, cd, cf
	bO = m.G0
	k = bO - 160
	m.G0 = k
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 2))))
	aM = 8
	if (aL<<(uint(aM)%32)|i(u(aL)>>(uint(aM)%32)))&65535 != 14 {
		goto g
	}
	aN = 39
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 26, 1))))
	if 1 < u((bP+-1)&255) {
		t = aN
		goto b
	}
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 30, 2))))
	aP = 8
	aQ = aO<<(uint(aP)%32) | i(u(aO)>>(uint(aP)%32))
	if 61448 < u((aQ+-4050)&65535) {
		t = aN
		goto b
	}
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 2))))
	l = aQ & 65535
	ak = i(*B(p.Add(a, v(u(l1))+27)))
	bQ = i(*B(p.Add(a, v(u(l1))+29)))
	bR = i(*B(p.Add(a, v(u(l1))+28)))
	if l2 == 0 {
		goto j
	}
	if u(l+38) <= u(l3) {
		goto j
	}
	t = 1001
b:
	m.G0 = k + 160
	return t
g:
	t = 10
	goto b
j:
	if l2 != 0 {
		c = l2
		goto k
	}
	aS = Fn9055(m, i(u(l)>>1)+l)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	if aS != 0 {
		c = aS
		goto k
	}
	t = 13
	goto b
k:
	aT = 8
	aU = aR<<(uint(aT)%32) | i(u(aR)>>(uint(aT)%32))
	n = l1 + 38
	switch ak + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	aj = Fn52838(m, k+4, 1, 12566)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 11150416
	bI = aj + 4
	b8 = Fn9639(m, bI, 1542866, 39)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto l
	}
	if ak != 0 {
		goto w
	}
	bJ = 393945
x:
	if ak != 0 {
		goto y
	}
	bK = 4
z:
	ca = Fn9639(m, bI, bJ, bK)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto l
	}
	cf = Fn59015(m, aj)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	bL = 48
	if l2 == 0 {
		bN = bL
		goto m
	}
	t = bL
	goto b
c:
	return 0
n:
	if aK == 0 {
		goto A
	}
	base.MemoryCopy(m, n, c, aK)
A:
	*B(p.Add(a, v(u(l1))+25)) = b(bQ)
	*B(p.Add(a, v(u(l1))+24)) = b(bR)
	if l2 != 0 {
		goto g
	}
	Fn9058(m, c)
	a = m.M
	goto g
m:
	Fn9058(m, c)
	a = m.M
	t = bN
	goto b
o:
	bM = 101
	if l2 != 0 {
		t = bM
		goto b
	}
	bN = bM
	goto m
v:
	if l0 == 0 {
		goto B
	}
	al = aU & 65535
	S = -1
	if n == 0 {
		Q = S
		goto d
	}
	if l < 0 {
		Q = S
		goto d
	}
	if l != 0 {
		goto C
	}
	if al != 1 {
		Q = S
		goto d
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bW != 0 {
		goto D
	}
	aV = 0
E:
	aE = aV
p:
	bH = aE
F:
	if -1 < bH {
		aK = l
		goto n
	}
	goto o
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4))) = aU & 65535
	bT = Fn66547(m, c, k+4, n, k+156)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	if bT != 0 {
		goto o
	}
	bV = *I(p.Add(a, v(u(k))+4))
	aK = bV
	goto n
B:
	af = c + l
	aF = n
	ag = c
G:
	bl = aF + 1
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	bn = i(u(bm) >> 4)
	if bn == 15 {
		goto H
	}
	aH = bl
	D = bn
I:
	if u(af-ag) < u(D) {
		goto e
	}
	if D == 0 {
		goto J
	}
	base.MemoryCopy(m, ag, aH, D)
J:
	aI = aH + D
	R = ag + D
	bs = af - R
	if 11 < u(bs) {
		goto K
	}
	if R != af {
		goto e
	}
	bG = aI - n
L:
	bH = bG
	goto F
d:
	aE = Q
	goto p
C:
	if al == 0 {
		Q = S
		goto d
	}
	E = c + l
	F = n + al
	T = E + -7
	aW = F + -4
	aX = E + -12
	am = F + -15
	d = c
	o = n
f:
	w = o + 1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	U = i(u(an) >> 4)
	if U == 15 {
		goto M
	}
	if u(F+-16) <= u(w) {
		goto q
	}
	if u(E+-32) < u(d) {
		goto q
	}
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ch
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(o+9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ci
	r = d + U
	aY = w + U
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	x = r - G
	V = aY + 2
	aZ = 15
	K = an & aZ
	if K == aZ {
		Y = x
		N = V
		Z = K
		O = r
		aa = G
		goto h
	}
	if u(G) < 8 {
		Y = x
		N = V
		Z = K
		O = r
		aa = G
		goto h
	}
	if u(x) < u(c) {
		g = x
		s = V
		ad = K
		e = r
		ae = G
		goto i
	}
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = ck
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 2))) = h(bX)
	d = r + K + 4
	o = V
	goto f
D:
	aV = -1
	goto E
a:
	Q = f ^ -1 + n
	goto d
r:
	f = ac + 1
	goto a
i:
	if u(g) < u(c) {
		f = s
		goto a
	}
	q = e + ad + 4
	if 7 < u(ae) {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, u(e))) = b(bY)
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	*B(p.Add(a, v(u(e))+1)) = b(bZ)
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	*B(p.Add(a, v(u(e))+2)) = b(b0)
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	*B(p.Add(a, v(u(e))+3)) = b(b1)
	bc = ae << 2
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 14747088, 4)))
	bd = g + b2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = b3
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 14747120, 4)))
	C = bd - b4
O:
	P = e + 8
	if u(q) <= u(aX) {
		goto P
	}
	if u(E+-5) < u(q) {
		f = s
		goto a
	}
	if u(T) <= u(P) {
		bg = C
		az = P
		goto Q
	}
	ax = P
	ay = C
R:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = cn
	be = 8
	bf = ax + be
	if u(bf) < u(T) {
		ax = bf
		ay = ay + be
		goto R
	}
	bg = C + (T - P)
	az = T
Q:
	if u(q) <= u(az) {
		d = q
		o = s
		goto f
	}
	aA = bg
	aB = az
S:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(b5)
	bh = 1
	bi = aB + bh
	if u(bi) < u(q) {
		aA = aA + bh
		aB = bi
		goto S
	}
	d = q
	o = s
	goto f
h:
	if Z != 15 {
		g = Y
		s = N
		ad = Z
		e = O
		ae = aa
		goto i
	}
	ab = N + 1
	if u(ab) <= u(aW) {
		goto T
	}
	f = ab
	goto a
s:
	A = d + z
	if u(aX) < u(A) {
		goto U
	}
	ar = y + z
	if u(ar) <= u(F+-8) {
		goto V
	}
U:
	if y+z != F {
		f = y
		goto a
	}
	if u(E) < u(A) {
		f = y
		goto a
	}
	if z == 0 {
		goto W
	}
	base.MemoryCopy(m, d, y, z)
W:
	aE = A - c
	goto p
q:
	z = U
	y = w
	goto s
M:
	if !(u(w) < u(am)) {
		f = w
		goto a
	}
	W = o + 2
	if !(u(W) <= u(am)) {
		f = W
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if a0 == 255 {
		goto X
	}
	L = W
	a3 = a0
Y:
	aq = a3 + 15
	if u(d^-1) < u(aq) {
		f = L
		goto a
	}
	if u(L^-1) < u(aq) {
		f = L
		goto a
	}
	z = aq
	y = L
	goto s
t:
	f = X + 1
	goto a
X:
	X = W
	a1 = 255
Z:
	ao = X + 1
	if u(am) < u(ao) {
		goto t
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	ap = a1 + a2
	if ap < 0 {
		goto t
	}
	if a2 == 255 {
		X = ao
		a1 = ap
		goto Z
	}
	L = ao
	a3 = ap
	goto Y
V:
	as = d
	at = y
aa:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = cl
	a4 = 8
	a5 = as + a4
	if u(a5) < u(A) {
		as = a5
		at = at + a4
		goto aa
	}
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))))
	Y = A - a6
	N = ar + 2
	Z = an & 15
	O = A
	aa = a6
	goto h
T:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if a7 == 255 {
		goto ab
	}
	aw = ab
	ba = a7
ac:
	bb = ba + 15
	if u(O^-1) < u(bb) {
		f = aw
		goto a
	}
	g = Y
	s = aw
	ad = bb
	e = O
	ae = aa
	goto i
ab:
	ac = ab
	a8 = 255
ad:
	au = ac + 1
	if u(aW) < u(au) {
		goto r
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	av = a8 + a9
	if av < 0 {
		goto r
	}
	if a9 == 255 {
		ac = au
		a8 = av
		goto ad
	}
	aw = au
	ba = av
	goto ac
N:
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = cm
	C = g + 8
	goto O
P:
	co = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = co
	if u(ad) < 13 {
		d = q
		o = s
		goto f
	}
	aC = C + 8
	aD = e + 16
ae:
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = cp
	bj = 8
	bk = aD + bj
	if u(bk) < u(q) {
		aC = aC + bj
		aD = bk
		goto ae
	}
	d = q
	o = s
	goto f
af:
	bG = -1
	goto L
H:
	aG = bl
	bo = 0
ag:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	bq = bo + bp
	br = aG + 1
	if bp == 255 {
		aG = br
		bo = bq
		goto ag
	}
	aH = br
	D = bq + 15
	goto I
e:
	goto af
K:
	bt = aI + 2
	bu = 15
	bv = bm & bu
	if bv == bu {
		goto ah
	}
	bA = bt
	bB = bv
ai:
	ah = bB + 4
	if u(bs) < u(ah) {
		goto e
	}
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 2))))
	if u(R-c) < u(bC) {
		goto e
	}
	if ah == 0 {
		goto aj
	}
	ai = R
	bD = ah
ak:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+(0-bC))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(b6)
	bE = bD + -1
	if bE != 0 {
		ai = ai + 1
		bD = bE
		goto ak
	}
aj:
	bF = R + ah
	if 5 <= u(af-bF) {
		aF = bA
		ag = bF
		goto G
	}
	goto e
ah:
	aJ = bt
	bw = 0
al:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	by = bw + bx
	bz = aJ + 1
	if bx == 255 {
		aJ = bz
		bw = by
		goto al
	}
	bA = bz
	bB = by + 15
	goto ai
l:
	cc = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	cd = Fn59015(m, aj)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto c
w:
	bJ = 1017866
	goto x
y:
	bK = 9
	goto z
}
func Fn60702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, q, F, G, H, c, s, d, t, e, w, x, l, K, L i
	var N, O, P, y, z, A, Q, r, C, R, D, S, f i
	var n, h, g, T, U j
	o = m.G0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	q = *I(p.Add(a, v(u(l3))+4))
	if u(E-q) < 12928 {
		goto c
	}
	*I(p.Add(a, v(u(l3))+4)) = q + 12928
	c = q
d:
	if c == 0 {
		goto e
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	s = 0
	*I(p.Add(a, v(u(c))+8)) = s
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = 9958364
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = n
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = n
	base.MemoryFill(m, c+80, i(0), i(36))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = d
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = h
	*I(p.Add(a, v(u(c))+280)) = 8
	*J(p.Add(a, v(u(c))+272)) = 274877907008
	*B(p.Add(a, v(u(c))+264)) = b(d)
	*I(p.Add(a, v(u(c))+260)) = d
	*B(p.Add(a, v(u(c))+257)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+240)) = d
	*I(p.Add(a, v(u(c))+220)) = d
	*J(p.Add(a, v(u(c))+144)) = -4616189618054758400
	*J(p.Add(a, v(u(c))+284)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c+292)), 0, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = d
	*J(p.Add(a, v(u(c))+392)) = h
	*I(p.Add(a, v(u(c))+384)) = d
	*I(p.Add(a, v(u(c))+368)) = d
	*J(p.Add(a, v(u(c))+360)) = h
	*I(p.Add(a, v(u(c))+304)) = 64
	base.MemoryFill(m, c+312, i(0), i(44))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4))) = t
	*B(p.Add(a, v(u(c))+464)) = b(t)
	*J(p.Add(a, v(u(c))+456)) = 2
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 8))) = g
	*I(p.Add(a, u(c))) = 11535768
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4640, 4))) = e
	*J(p.Add(a, v(u(c))+500)) = g
	*J(p.Add(a, v(u(c))+492)) = 4294967295
	*J(p.Add(a, v(u(c))+512)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12900, 8))) = 35184372097024
	w = 18399584
	*I(p.Add(a, v(u(c))+v(k[73]))) = w
	*I(p.Add(a, v(u(c))+v(k[74]))) = w
	*I(p.Add(a, v(u(c))+v(k[75]))) = e
	*B(p.Add(a, v(u(c))+v(k[76]))) = b(e)
	*J(p.Add(a, v(u(c))+v(k[77]))) = 512
	*B(p.Add(a, v(u(c))+v(k[78]))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12908, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+480)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[79]))), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12920, 4))) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12924, 4))) = e
	*I(p.Add(a, v(u(c))+v(k[80]))) = c + 544
	x = 4096
	*I(p.Add(a, v(u(c))+v(k[81]))) = x
	*I(p.Add(a, v(u(c))+v(k[82]))) = x
	*B(p.Add(a, v(u(c))+v(k[83]))) = b(e)
	*I(p.Add(a, v(u(c))+v(k[84]))) = 15060140
	*I(p.Add(a, v(u(c))+v(k[85]))) = c + 4672
	f = c + i(k[75])
	l = Fn9012(m, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = 4096
	*J(p.Add(a, v(u(l))+8)) = 0
	L = Fn52206(m, 4096, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+v(k[86]))) = l
	*I(p.Add(a, v(u(l))+4)) = L
e:
	return c
c:
	F = Fn52150(m, l3, 12928)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto d
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if y == 0 {
		goto g
	}
	z = 0
	*I(p.Add(a, u(f))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = z
	A = 18399584
	*I(p.Add(a, v(u(f))+8)) = A
	*I(p.Add(a, v(u(f))+4)) = A
	Q = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+12)) = Q
	r = y
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if C != 0 {
		r = C
		goto h
	}
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4668, 1))))
	if R != 1 {
		goto i
	}
	D = 0
	*I(p.Add(a, v(u(c))+v(k[81]))) = D
	*B(p.Add(a, v(u(c))+v(k[83]))) = b(D)
	S = *I(p.Add(a, v(u(c))+v(k[80])))
	Fn9058(m, S)
	a = m.M
	*J(p.Add(a, v(u(c))+v(k[80]))) = 0
i:
	*I(p.Add(a, u(c))) = 9958364
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
f:
	O = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn9018(m, l, 32)
	a = m.M
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn61233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, c, f, K, l, L, N, O, P, Q, R, S, T, U, V, W i
	var d, n, e, o, q, X, Y, x, Z, aa, y, g, z, r, ab, ac i
	var A, s, C, D, t, E, F, ad, ae, af, ag, G, h, ah, ai, k i
	var w j
	_, _ = X, Z
	H = m.G0
	c = H - 192
	m.G0 = c
	base.MemoryFill(m, c+8, i(0), i(56))
	base.MemoryFill(m, c+88, i(0), i(52))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = w
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = f
	*B(p.Add(a, v(u(c))+148)) = b(f)
	*J(p.Add(a, v(u(c))+140)) = 4294967295
	*J(p.Add(a, v(u(c))+152)) = w
	*J(p.Add(a, v(u(c))+172)) = w
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if K < 31 {
		k = 0
		goto b
	}
	l = 1
	L = Fn52085(m, l5, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		k = l
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	P = Fn52143(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+960))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 52, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 708, 4)))
	U = Fn52065(m, c+8, P, 770387, 65536, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		k = l
		goto b
	}
	W = *I(p.Add(a, u(l4)))
	if W < 31 {
		h = c + 8
		goto d
	}
	n = c + 8
	o = l5
	d = n
	e = o
e:
	q = 0
	X = Fn52084(m, e, 1, 0, q, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Z = Fn52084(m, d, 2, 0, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l4)))
	if y < 22 {
		D = q
		t = l3
		E = y
		goto f
	}
	g = l3
	z = 0
	r = l3
g:
	ab = Fn61234(m, l0, l1, e, d, l2, r, g, g+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	A = r + 32
	s = z + 15
	C = *I(p.Add(a, u(l4)))
	if s <= C+-22 {
		g = g + 480
		z = s
		r = A
		goto g
	}
	D = s
	t = A
	E = C
f:
	F = 5
	ad = Fn61234(m, l0, l1, e, d, l2, t, l3+D<<(uint(F)%32), l3+E<<(uint(F)%32))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto c
	}
	af = Fn52085(m, d, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	G = (t + 32 - l3) >> 5
	*I(p.Add(a, u(l4))) = G + -1
	if 31 < G {
		n = e
		o = d
		d = n
		e = o
		goto e
	}
	h = e
d:
	Fn52066(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if h != l5 {
		goto h
	}
	base.MemoryCopy(m, l5, c+8, i(180))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 52, 4))) = l5 + 44
	*I(p.Add(a, v(u(l5))+48)) = l5 + 40
h:
	ai = *I(p.Add(a, u(l4)))
	k = base.B2i32(30 < ai)
b:
	m.G0 = c + 192
	return k
a:
	return 0
c:
	h = d
	goto d
}
func Fn61970(m *base.Module) {
	a := m.M
	var o, e, l, n i
	var d, f, g, c, h j
	o = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699208, 8))) = d
	*J(p.Add(a, k[87])) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699224, 8))) = d
	f = -1
	*J(p.Add(a, k[88])) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18699272, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699280, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699296, 8))) = d
	*J(p.Add(a, k[89])) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18699304, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699312, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699328, 8))) = d
	*J(p.Add(a, k[90])) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18699336, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699344, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699352, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, 0, 18699360, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699368, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699376, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699392, 8))) = d
	*J(p.Add(a, k[91])) = f
	*B(p.Add(a, k[92])) = b(o)
	e = -320
	for {
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[93]))), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[94]))), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[95]))), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[96]))), 0, 8))) = -1
		l = e + 32
		if l != 0 {
			e = l
			continue
		}
		break
		break
	}
	n = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699784, 8))) = c
	*J(p.Add(a, k[94])) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699800, 8))) = c
	h = -1
	*J(p.Add(a, k[96])) = h
	*J(p.Add(a, base.MemoryEA(m, 0, 18699840, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699848, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699864, 8))) = c
	*J(p.Add(a, k[97])) = h
	*J(p.Add(a, base.MemoryEA(m, 0, 18699872, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699880, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699896, 8))) = c
	*J(p.Add(a, k[98])) = h
	*J(p.Add(a, base.MemoryEA(m, 0, 18699904, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699912, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699920, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18699968, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18701184, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18701192, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18701212, 8))) = c
	*J(p.Add(a, k[99])) = c
	*J(p.Add(a, base.MemoryEA(m, 0, 18701296, 8))) = c
	*J(p.Add(a, k[100])) = c
	*I(p.Add(a, k[101])) = n
	*I(p.Add(a, k[102])) = n
	return
}
func Fn62560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32, l11 int64, l12 int64, l13 int64, l14 int32) {
	a := m.M
	var O, b, d, k, l, n, y, e, z, A, B, P, o, C, D, E i
	var q, Q, F, r, R, s, S, G, t, T, H, w, f, V, c, g i
	var h, W, X, Y, Z, aa, ab, ac, ad, K, ae, af, L, ag, ah, ai i
	var x i
	var N j
	_, _, _, _, _ = W, X, Y, Z, ab
	O = m.G0
	b = O - 336
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(268))
	base.MemoryFill(m, b+272, i(0), i(64))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	d = b | 4
	if l9 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	k = 128
	l = k - l10
	n = k - l4
	if u(l|n) < u(k) {
		goto g
	}
b:
	base.MemoryFill(m, d, i(0), i(264))
h:
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = N
	*J(p.Add(a, v(u(b))+320)) = l13
	*J(p.Add(a, v(u(b))+312)) = l12
	*J(p.Add(a, v(u(b))+304)) = l11
	*J(p.Add(a, v(u(b))+296)) = N
	*J(p.Add(a, v(u(b))+288)) = l7
	*J(p.Add(a, v(u(b))+280)) = l6
	*J(p.Add(a, v(u(b))+272)) = l5
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(z) <= u(e) {
		goto i
	}
	base.MemoryCopy(m, e, b, i(336))
	x = e + 336
c:
	*I(p.Add(a, v(u(l0))+12)) = x
	m.G0 = b + 336
	return
g:
	if l4 == 0 {
		goto j
	}
	base.MemoryCopy(m, d, l3, l4)
j:
	if 127 < u(l4) {
		goto d
	}
	if n == 0 {
		goto d
	}
	base.MemoryFill(m, d+l4, i(0), n)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4))) = l4
	y = d + 132
	if l10 == 0 {
		goto k
	}
	base.MemoryCopy(m, y, l9, l10)
k:
	if 127 < u(l10) {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryFill(m, y+l10, i(0), l)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = l10
	goto h
i:
	A = *I(p.Add(a, v(u(l0))+8))
	B = e - A
	P = base.I32_div_s(B, i(336))
	o = P + 1
	if 12782641 <= u(o) {
		goto l
	}
	C = base.I32_div_s(z-A, i(336))
	D = C << 1
	if u(o) < u(D) {
		goto m
	}
	E = o
n:
	if u(C) < 6391320 {
		goto o
	}
	q = 12782640
p:
	if 12782641 <= u(q) {
		goto q
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = q * 336
	r = Fn61767(m, Q, F, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r == 0 {
		goto r
	}
	s = r + B
	base.MemoryCopy(m, s, b, i(336))
	S = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, v(u(l0))+8))
	t = S - G
	T = base.I32_div_s(t, i(-336))
	H = s + T*336
	if t == 0 {
		goto s
	}
	base.MemoryCopy(m, H, G, t)
s:
	w = s + 336
	*I(p.Add(a, v(u(l0))+12)) = w
	f = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = H
	V = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = r + F
	if f == 0 {
		x = w
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+20))
	g = V - f
	if f == 0 {
		goto f
	}
	Fn9058(m, f)
	a = m.M
	h = 1
	base.AtomicStore32_8(m, c, i(192), h)
	W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(h)))
	X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(h)))
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(g)))
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(g)))
	aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(h)))
	if aa != 0 {
		goto t
	}
	ab = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
t:
	ac = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(g)))
	if u(g) <= u(ac) {
		goto f
	}
	ad = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(ad))
f:
	x = w
	goto c
l:
	Fn62561(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = Fn9036(m, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706648
	Fn9040(m, L, 9706704, 3542)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	E = D
	goto n
o:
	q = E
	goto p
r:
	K = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn65534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, ae, b, e, f, x, g, h, af, ag, O, ah, ai, aj, P, ak i
	var y, z, A, C, D, E, Q, R, S, T, U, o, V, q, W, al i
	var X, am, F, G, r, an, Y, ao, H, J, Z, s, t, j, k, l i
	var n, ap, K, w, L, N, aq, ar, aa, as, ab, ac, ad, d i
	_ = ap
	c = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	e = l3 + l4
	f = l1 + l2
	if l2 == c {
		j = l1
		k = l3
		goto b
	}
	if l4 == 0 {
		j = l1
		k = l3
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	g = l1
	h = l3
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	O = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, g, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+108))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	P = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, h, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if O < 1 {
		goto h
	}
	if 0 < P {
		goto i
	}
h:
	y = e - h
	z = f - g
	if y < z {
		goto j
	}
	A = z
k:
	C = 0
	if A == C {
		o = C
		goto d
	}
	D = g
	E = h
	Q = A
l:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if R != S {
		goto m
	}
	T = 1
	U = Q + -1
	if U != 0 {
		D = D + T
		E = E + T
		Q = U
		goto l
	}
	o = C
d:
	if o != 0 {
		goto n
	}
	V = z - y
o:
	d = V
a:
	m.G0 = b + 16
	return d
b:
	l = f - j
	n = e - k
	if l == n {
		d = c
		goto a
	}
	ap = base.B2i32(u(l) < u(n))
	if u(l) < u(n) {
		goto p
	}
	K = j
q:
	if u(l) < u(n) {
		goto r
	}
	w = f
s:
	if u(w) <= u(K) {
		d = c
		goto a
	}
	if u(l) < u(n) {
		goto t
	}
	L = 1
u:
	N = K
v:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	aa = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, N, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if aa < 1 {
		d = c
		goto a
	}
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 32 {
		goto w
	}
	if u(ab) < 32 {
		goto x
	}
	ac = L
y:
	d = ac
	goto a
z:
	j = t
	k = s
	goto b
c:
	return 0
i:
	q = *I(p.Add(a, v(u(b))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if u(W) < u(q) {
		F = 65533
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(u(q)>>6)&67108860)), 0, 4)))
	if X != 0 {
		goto A
	}
	G = q
B:
	r = *I(p.Add(a, v(u(b))+8))
	if u(W) < u(r) {
		H = 65533
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(an+i(u(r)>>6)&67108860)), 0, 4)))
	if Y != 0 {
		goto C
	}
	J = r
D:
	if G == J {
		goto E
	}
	if u(J) < u(G) {
		goto F
	}
	Z = -1
G:
	d = Z
	goto a
j:
	A = y
	goto k
m:
	o = R - S
	goto d
n:
	V = o
	goto o
e:
	*I(p.Add(a, v(u(b))+12)) = F
	G = F
	goto B
A:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(X+q&255*12)), 8, 4)))
	F = am
	goto e
f:
	*I(p.Add(a, v(u(b))+8)) = H
	J = H
	goto D
C:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Y+r&255*12)), 8, 4)))
	H = ao
	goto f
E:
	s = h + P
	t = g + O
	if u(f) <= u(t) {
		j = t
		k = s
		goto b
	}
	if u(s) < u(e) {
		g = t
		h = s
		goto g
	}
	goto z
F:
	Z = 1
	goto G
p:
	K = k
	goto q
r:
	w = e
	goto s
t:
	L = -1
	goto u
H:
	d = c
	goto a
w:
	ad = N + aa
	if u(ad) < u(w) {
		N = ad
		goto v
	}
	goto H
x:
	ac = 0 - L
	goto y
}
func Fn66307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, d, c, q, z, k, A, r, C, D, l, n, ab, ac, o, ad i
	var E, ae, F, G, af, ag, H, e, s, K, ah, ai, aj, ak, g, al i
	var t, L, N, am, an, O, P, h, ao, Q, ap, f, R, w, T, aq i
	var ar, x, U, y, V, W, as, X, at, au, av, Y, aw, ax i
	var Z, ay, az, aA, aB j
	_, _ = ad, aw
	aa = m.G0
	d = aa - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	k = z + l1
	if q < k {
		goto f
	}
	Y = c + z<<2 + 4
g:
	m.G0 = d + 32
	return Y
h:
	aw = Fn66345(m, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = 1
	r = *I(p.Add(a, u(l0)))
	if k < A {
		s = A
		goto c
	}
	if q <= 1073741821 {
		goto i
	}
	Z = 2147483647
j:
	n = Fn66324(m, Z, 1073741822, 1459380)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	ad = base.B2i32(o < 0)
	if o < 0 {
		goto k
	}
	E = o
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = E
	ae = *I(p.Add(a, u(n)))
	if o < 0 {
		goto m
	}
	F = n
n:
	*I(p.Add(a, v(u(d))+16)) = F
	ay = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(d))+8)) = ay
	G = Fn66344(m, d+24, 517064, 64, d+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = m.G0
	H = 16
	e = ag - H
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 47
	*I(p.Add(a, v(u(e))+8)) = 1138703
	az = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = az
	Fn66331(m, G, e)
	a = m.M
	m.G0 = e + H
	goto h
c:
	K = s << 2
	if r == 0 {
		goto o
	}
	ah = Fn66127(m, r, (K+11)&-8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
p:
	*I(p.Add(a, v(u(l0))+12)) = g
	al = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = s
	if c == 0 {
		goto q
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t < 1 {
		O = g
		P = t
		goto r
	}
	L = t << 2
	if L == 0 {
		goto s
	}
	N = 4
	base.MemoryCopy(m, g+N, c+N, L)
s:
	am = *I(p.Add(a, v(u(l0))+12))
	an = *I(p.Add(a, u(c)))
	O = am
	P = an
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	h = al<<2 + 4
	if r != 0 {
		goto t
	}
	Fn9018(m, c, h)
	a = m.M
b:
	au = *I(p.Add(a, v(u(l0))+12))
	av = *I(p.Add(a, v(u(l0))+4))
	Y = au + av<<2 + 4
	goto g
i:
	C = 1
	D = q<<(uint(C)%32) | C
	if k < D {
		goto u
	}
	l = k
v:
	if u(l) <= 1073741822 {
		s = l
		goto c
	}
	Z = base.I64_extend_i32_u(l)
	goto j
u:
	l = D
	goto v
a:
	return 0
k:
	E = ac
	goto l
m:
	F = ae
	goto n
o:
	aj = Fn9012(m, K+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto p
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	goto b
t:
	ao = m.G1
	Q = ao + 576
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ap = *I(p.Add(a, u(l0)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	if aA != aB {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if u(h) < 16 {
		goto d
	}
	R = 27 - base.I32_clz(h)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if u(R) < u(w) {
		goto w
	}
	if w != 0 {
		goto x
	}
	x = 0
y:
	U = i(u(h) >> 2)
	y = h&-4 - x
	if y < 1 {
		goto e
	}
	if y == 0 {
		goto e
	}
	base.MemoryFill(m, c+x, i(0), y)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))) = c
	V = 64
	if u(U) < u(V) {
		goto z
	}
	W = V
A:
	*B(p.Add(a, v(u(f))+32)) = b(W)
B:
	goto b
d:
	goto B
w:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	X = as + R<<2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(c))) = at
	*I(p.Add(a, u(X))) = c
	goto d
x:
	T = w << 2
	if T == 0 {
		goto C
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	base.MemoryCopy(m, c, aq, T)
C:
	ar = i(*B(p.Add(a, v(u(f))+32)))
	x = ar << 2
	goto y
z:
	W = U
	goto A
}
func Fn66404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aZ, c, a0, K, a1, a2, L, l, N, w, O, a3, n, o, P, Q i
	var R, S, q, T, x, U, a4, y, a5, d, f, V, z, W, a6, X i
	var Y, Z, aa, ab, ac, ad, ae, r, af, ag, A, ah, a7, ai, aj, ak i
	var al, g, a8, a9, ba, e, am, C, an, bb, ao, ap, aq, ar, as, at i
	var au, av, s, aw, ax, D, ay, bc, az, aA, aB, aC, k, bd, E, t i
	var F, G, aD, be, bf, bg, bh, bi, aE i
	var bj, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT j
	var aU, aV, aW, aX, aY, bk, bl j
	aZ = m.G0
	c = aZ - 96
	m.G0 = c
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch a0 {
	default:
	case 1, 16, 17:
		goto g
	case 2, 3, 18:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8, 9, 10, 11, 12, 13, 14, 15:
		goto m
	}
	K = 8
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4))) = a1
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bj
	Fn66400(m, base.I32_extend8_s(l0), c, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	aE = 1
n:
	m.G0 = c + 96
	return aE
c:
	aD = F - G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = aD
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if be != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+40)) = aD
	bf = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+36)) = bf
	bk = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+16)) = bk
	Fn66401(m, l2, c+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = t
	F = E
	G = t
	goto c
j:
	e = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = e
	if 99 < u(l0) {
		goto p
	}
	am = i(u(l0*103) >> 10)
	C = 8
	an = (l0 + -10) >> (uint(C) % 32)
	bb = i(u((am*16777206+l0)<<(uint(C)%32)+am+12336) >> (uint(an&C) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(bb)
	k = e + an + 2
e:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(bd)
	F = k
	G = e
	goto c
g:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a9 = Fn66414(m, base.F64_convert_i32_s(l0), l1, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aE = a9
	goto n
h:
	y = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = y
	if l0 <= -1 {
		goto q
	}
	d = l0
	f = y
r:
	if 99 < u(d) {
		goto s
	}
	V = i(u(d*103) >> 10)
	z = 8
	W = (d + -10) >> (uint(z) % 32)
	a6 = i(u((V*16777206+d)<<(uint(z)%32)+V+12336) >> (uint(W&z) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(a6)
	g = f + W + 2
f:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(a8)
	F = g
	G = y
	goto c
l:
	S = c + 96
	q = l0
	T = S
t:
	x = T + -1
	U = 15
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&U)), 905700, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(a4)
	if u(U) < u(q) {
		q = i(u(q) >> 4)
		T = x
		goto t
	}
	E = S
	t = x
	goto d
k:
	n = l0
	o = c + 97
u:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(n<<1&510)), 14735952, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+-3)), 0, 2))) = h(P)
	Q = o + -2
	if 255 < u(n) {
		n = i(u(n) >> 8)
		o = Q
		goto u
	}
	if P&255 == 48 {
		goto v
	}
	R = o + -3
w:
	E = c + 96
	t = R
	goto d
i:
	L = c + 96
	l = l0
	N = L
x:
	w = N + -1
	O = 7
	a3 = l&O | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(a3)
	if u(O) < u(l) {
		l = i(u(l) >> 3)
		N = w
		goto x
	}
	E = L
	t = w
	goto d
a:
	return 0
v:
	R = Q
	goto w
q:
	a5 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(a5)
	d = 0 - l0
	f = c + 53
	goto r
s:
	if !(9999 < u(d)) {
		X = i(u(d*10486) >> 20)
		Y = (X*-100+d)<<16 | X
		Z = i(u(Y*103)>>10) & 983055
		aa = (Z*16777206+Y)<<8 + Z
		ab = base.I32_ctz(aa)
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = i(u(aa+808464432) >> (uint(ab&24) % 32))
		g = f - i(u(ab)>>3) + 4
		goto f
	}
	if !(99999999 < u(d)) {
		ac = 10000
		ad = base.I32_div_u_s(d, ac)
		aF = base.I64_extend_i32_u(d-ad*ac)<<32 | base.I64_extend_i32_u(ad)
		aG = j(v(aF*10486)>>20) & 545460846719
		aH = (aG*281474976710556+aF)<<16 + aG
		aI = j(v(aH*103)>>10) & 4222189076152335
		aJ = (aI*72057594037927926+aH)<<8 + aI
		aK = base.I64_ctz(aJ)
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = j(v(aJ+3472328296227680304) >> (uint(aK&56) % 64))
		g = f - i(u(base.I32_wrap_i64(aK))>>3) + 8
		goto f
	}
	ae = 100000000
	r = base.I32_div_u_s(d, ae)
	af = 10
	ag = i(u(r*103) >> (uint(af) % 32))
	A = 8
	ah = (r + -10) >> (uint(A) % 32)
	a7 = i(u((ag*16777206+r)<<(uint(A)%32)|ag+12336) >> (uint(ah&A) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(a7)
	ai = f + ah
	aj = d - r*ae
	ak = 10000
	al = base.I32_div_u_s(aj, ak)
	aL = base.I64_extend_i32_u(aj-al*ak)<<32 | base.I64_extend_i32_u(al)
	aM = j(v(aL*10486)>>20) & 545460846719
	aN = (aM*281474976710556+aL)<<16 + aM
	aO = j(v(aN*103)>>10) & 4222189076152335
	*J(p.Add(a, base.MemoryEA(m, v(u(ai+2)), 0, 8))) = (aO*72057594037927926+aN)<<8 + aO + 3472328296227680304
	g = ai + af
	goto f
p:
	if !(9999 < u(l0)) {
		ao = i(u(l0*10486) >> 20)
		ap = (ao*-100+l0)<<16 | ao
		aq = i(u(ap*103)>>10) & 983055
		ar = (aq*16777206+ap)<<8 + aq
		as = base.I32_ctz(ar)
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = i(u(ar+808464432) >> (uint(as&24) % 32))
		k = e - i(u(as)>>3) + 4
		goto e
	}
	if !(99999999 < u(l0)) {
		at = 10000
		au = base.I32_div_u_s(l0, at)
		aP = base.I64_extend_i32_u(l0-au*at)<<32 | base.I64_extend_i32_u(au)
		aQ = j(v(aP*10486)>>20) & 545460846719
		aR = (aQ*281474976710556+aP)<<16 + aQ
		aS = j(v(aR*103)>>10) & 4222189076152335
		aT = (aS*72057594037927926+aR)<<8 + aS
		aU = base.I64_ctz(aT)
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = j(v(aT+3472328296227680304) >> (uint(aU&56) % 64))
		k = e - i(u(base.I32_wrap_i64(aU))>>3) + 8
		goto e
	}
	av = 100000000
	s = base.I32_div_u_s(l0, av)
	aw = 10
	ax = i(u(s*103) >> (uint(aw) % 32))
	D = 8
	ay = (s + -10) >> (uint(D) % 32)
	bc = i(u((ax*16777206+s)<<(uint(D)%32)|ax+12336) >> (uint(ay&D) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(bc)
	az = e + ay
	aA = l0 - s*av
	aB = 10000
	aC = base.I32_div_u_s(aA, aB)
	aV = base.I64_extend_i32_u(aA-aC*aB)<<32 | base.I64_extend_i32_u(aC)
	aW = j(v(aV*10486)>>20) & 545460846719
	aX = (aW*281474976710556+aV)<<16 + aW
	aY = j(v(aX*103)>>10) & 4222189076152335
	*J(p.Add(a, base.MemoryEA(m, v(u(az+2)), 0, 8))) = (aY*72057594037927926+aX)<<8 + aY + 3472328296227680304
	k = az + aw
	goto e
o:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = bh
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = bl
	Fn66402(m, c+44, c+24, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
	goto b
}
