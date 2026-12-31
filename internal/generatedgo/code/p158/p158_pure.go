package p158

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p157"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, x, V, y, W, z, X, A, Y, C, Z, D, aa, E, ab i
	var F, ac, G, ad, n, ae, af, ag, ah, ai, aj, ak, o, al, am, an i
	var ao, ap, e, K, f, aq, ar, as, g, L, at, N, k, au, av, aw i
	var ax, ay, az, aA, aB, q, aC, O, aD, r, P, aE, s, Q, aF, l i
	var R, aG, aH, t, aI, S, aJ, d, T, U i
	var aK, aL j
	w = -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	switch l1 + -8 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 12, 13, 15:
		d = w
		goto a
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 14:
		goto n
	case 16:
		goto o
	default:
	}
	if l1 == 37 {
		goto p
	}
	if l1 != 0 {
		d = w
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = 0
	x = *I(p.Add(a, u(l0)))
	if x != 0 {
		goto q
	}
	y = 0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = -1
	*J(p.Add(a, v(u(c))+696)) = 4294967295
	*I(p.Add(a, v(u(c))+688)) = l0 + 32
	*I(p.Add(a, v(u(c))+692)) = y
b:
	d = 1
a:
	return d
d:
	U = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4))) = U
	return U
e:
	T = 1
	*I(p.Add(a, v(u(c))+252)) = T
	return T
f:
	return 0
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 4)))
	if R == 0 {
		goto s
	}
	if R != c {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 632, 4))) = l
s:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 688, 4)))
	if aG != l0+32 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 688, 4))) = l3 + 32
	goto b
n:
	q = 0
	if l2 != 13 {
		d = q
		goto a
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l3+5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+53)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 8))) = 0
	*I(p.Add(a, v(u(c))+708)) = 13
	aC = i(*B(p.Add(a, v(u(l0))+59)))
	O = 8
	aD = i(*B(p.Add(a, v(u(l0))+60)))
	r = aC<<(uint(O)%32) | aD
	if u(r) < u(O) {
		d = q
		goto a
	}
	P = r + -8
	aE = *I(p.Add(a, v(u(l0))+8))
	if aE != 0 {
		s = P
		goto u
	}
	if u(P) < 16 {
		d = q
		goto a
	}
	s = r + -24
u:
	Q = 8
	aF = s<<(uint(Q)%32) | i(u(s&65280)>>(uint(Q)%32))
	*H(p.Add(a, v(u(l0))+59)) = h(aF)
	return 16
o:
	k = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4)))
	if au == k {
		d = k
		goto a
	}
	av = *I(p.Add(a, v(u(c))+248))
	if av == 0 {
		d = k
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+8))
	if aw != 0 {
		d = k
		goto a
	}
	if l2 == 0 {
		goto v
	}
	ax = *I(p.Add(a, v(u(c))+688))
	ay = *I(p.Add(a, v(u(c))+692))
	base.MemoryCopy(m, ax+ay-l2, l3, l2)
v:
	az = *I(p.Add(a, v(u(c))+688))
	aA = *I(p.Add(a, v(u(c))+692))
	Fn4084(m, c+256, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	goto e
m:
	o = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4)))
	if al == o {
		d = o
		goto a
	}
	am = *I(p.Add(a, v(u(c))+248))
	if am == 0 {
		d = o
		goto a
	}
	an = *I(p.Add(a, v(u(c))+688))
	ao = *I(p.Add(a, v(u(c))+692))
	Fn4084(m, c+256, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+692))
	if l2 < e {
		goto w
	}
	K = e
x:
	if l2 < 1 {
		goto y
	}
	f = K
z:
	if f == 0 {
		goto A
	}
	aq = *I(p.Add(a, v(u(c))+688))
	base.MemoryCopy(m, l3, aq+e-f, f)
A:
	ar = *I(p.Add(a, v(u(c))+692))
	as = *I(p.Add(a, v(u(c))+688))
	g = 0
B:
	L = ar + as + -1 + g
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	N = at + 1
	*B(p.Add(a, u(L))) = b(N)
	if g == -7 {
		goto e
	}
	if N&255 == 0 {
		g = g + -1
		goto B
	}
	goto e
l:
	if l2 != -1 {
		goto C
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	if G == 0 {
		goto d
	}
	ad = *I(p.Add(a, v(u(c))+688))
	base.MemoryCopy(m, ad, l3, G)
	goto d
j:
	E = 0
	if u(l2+-17) < 4294967280 {
		d = E
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+8))
	if ab == 0 {
		d = E
		goto a
	}
	F = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4)))
	if ac < F {
		d = F
		goto a
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, l3, l0+48, l2)
	goto b
k:
	D = 0
	if u(l2+-17) < 4294967280 {
		d = D
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	if aa != 0 {
		d = D
		goto a
	}
	if l2 == 0 {
		goto D
	}
	base.MemoryCopy(m, l0+48, l3, l2)
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4))) = l2
	goto b
i:
	z = 0
	if l2 < 1 {
		d = z
		goto a
	}
	if u(l2) < 17 {
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	if l2 <= X {
		goto g
	}
	A = *I(p.Add(a, v(u(c))+688))
	if A == l0+32 {
		goto E
	}
	Fn3734(m, A, 523884, 2682)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
E:
	C = Fn3730(m, l2, 523884, 2683)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+688)) = C
	if C == 0 {
		d = z
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4))) = l2
	goto b
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = W
	goto b
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	y = V
	goto r
c:
	return 0
C:
	n = 0
	if l2 < 4 {
		d = n
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	if ae-l2 < 8 {
		d = n
		goto a
	}
	if l2 == 0 {
		goto F
	}
	af = *I(p.Add(a, v(u(c))+688))
	base.MemoryCopy(m, af, l3, l2)
F:
	ag = *I(p.Add(a, v(u(l0))+8))
	if ag == 0 {
		goto d
	}
	ah = *I(p.Add(a, v(u(c))+688))
	ai = *I(p.Add(a, v(u(c))+692))
	aj = Fn4485(m, ah+l2, ai-l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if 1 <= aj {
		goto d
	}
	d = n
	goto a
w:
	K = l2
	goto x
y:
	f = e
	goto z
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4)))
	t = Fn3730(m, aH, 523884, 2782)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 688, 4))) = t
	if t == 0 {
		goto f
	}
	S = *I(p.Add(a, v(u(c))+692))
	if S == 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(c))+688))
	base.MemoryCopy(m, t, aJ, S)
	goto b
}
func Fn4263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, d, g, ar, as, at, V, au, av, aw, F, h, k, G, e, o i
	var H, W, X, q, Y, ax, ay, az, r, aA, J, K, w, f, l, aB i
	var j, Z, aC, aa, n, L, ab, N, aD, O, ac, ad, P, ae, aE, af i
	var aF, ag, aG, aH, aI, aJ, aK, x, y, aL, ah, ai, aj, Q, z, s i
	var t, A, aM, aN, C, D, aO, R, aP, aQ, ak, T, al, aR, am, U i
	var E, an, b, c, aS, aT, ao, aU, aV, aW, aX, aY, aZ, ap i
	_, _, _, _, _ = av, aG, aI, aV, aY
	aq = m.G0
	d = aq - 16
	m.G0 = d
	g = Fn1489(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 524628, 126, 255128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 13, 524295, V, V)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
l:
	ap = -1
m:
	m.G0 = d + 16
	return ap
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	aY = Fn2580(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ap = E
	goto m
k:
	av = Fn2576(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	h = F
	k = F
	G = F
e:
	e = G
	o = 2
c:
	H = e - k
	if u(o) < u(H) {
		f = e
		l = H
		goto f
	}
	W = 524295
	X = 137
	q = o - H
	Y = q + e
	if u(Y) < u(q) {
		b = W
		c = X
		goto b
	}
	ax = Fn1493(m, g, Y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		b = W
		c = X
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	r = Fn1271(m, l0, az+e, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < r {
		goto o
	}
	J = 142
	K = 155
	if e != k {
		b = J
		c = K
		goto b
	}
	if r != 0 {
		b = J
		c = K
		goto b
	}
	if h != 0 {
		b = J
		c = K
		goto b
	}
g:
	aV = Fn2580(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn1490(m, g)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		goto l
	}
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 524628, c, 255128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ao = 0
	Fn2574(m, 13, b, ao, ao)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
p:
	if 0 <= E {
		goto n
	}
	b = 155
	c = 310
	goto b
q:
	if U != 0 {
		h = U
		k = E
		G = an
		goto e
	}
	goto p
f:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = aB + k
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = j
	if 2 <= u(l) {
		goto r
	}
	b = 142
	c = 176
	goto b
o:
	w = r + e
	if !(u(r) <= u(w)) {
		b = 155
		c = 160
		goto b
	}
	if u(r) < u(q) {
		e = w
		o = q
		goto c
	}
	f = w
	l = w - k
	goto f
r:
	Z = j + 1
	*I(p.Add(a, v(u(d))+12)) = Z
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aa = 31
	if aC&aa == aa {
		goto s
	}
	O = Z
	ac = l + -1
t:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if -1 < ad {
		goto h
	}
	P = ad & 127
	if u(P) <= 4 {
		goto u
	}
	b = 155
	c = 213
	goto b
i:
	goto q
v:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(L+1)), 0, 1))))
	if aR < 0 {
		goto w
	}
	am = 2
x:
	e = f
	o = am + n + 1
	goto c
s:
	n = 0
y:
	if n != 5 {
		goto z
	}
	b = 123
	c = 187
	goto b
A:
	O = j + N + 1
	ac = N ^ -1 + l
	goto t
z:
	L = j + n
	if l+-2 == n {
		goto v
	}
	*I(p.Add(a, v(u(d))+12)) = L + 2
	ab = 1
	N = n + ab
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(L+ab)), 0, 1))))
	if aD <= -1 {
		n = N
		goto y
	}
	goto A
h:
	*I(p.Add(a, v(u(d))+12)) = j
	ae = Fn1062(m, d+12, d+8, d+4, d, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ae&128 == 0 {
		goto B
	}
	af = Fn2557(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if af < 0 {
		goto C
	}
	ag = 8388607
D:
	if ag&af != 155 {
		goto g
	}
	aG = Fn2578(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn2576(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
B:
	aK = *I(p.Add(a, v(u(d))+12))
	x = aK - j + k
	if ae&1 == 0 {
		goto E
	}
	if h != -1 {
		goto F
	}
	b = 123
	c = 243
	goto b
u:
	if u(P) <= u(ac+-1) {
		goto h
	}
	e = f
	o = O - j + P + 1
	goto c
C:
	ag = 2147483647
	goto D
E:
	y = *I(p.Add(a, v(u(d))+8))
	if h == 0 {
		goto d
	}
	if y != 0 {
		goto d
	}
	aL = *I(p.Add(a, v(u(d))+4))
	if aL != 0 {
		goto d
	}
	U = h + -1
	E = x
	an = f
	goto i
F:
	h = h + 1
	k = x
	G = f
	goto e
d:
	ah = f - x
	if u(y) <= u(ah) {
		ak = f
		T = y
		goto j
	}
	ai = 155
	aj = 263
	Q = y - ah
	if Q < 0 {
		b = ai
		c = aj
		goto b
	}
	if u(f^-1) < u(Q) {
		b = ai
		c = aj
		goto b
	}
	z = f
	s = Q
	t = 16384
G:
	if s == 0 {
		goto H
	}
	if u(s) < u(t) {
		goto I
	}
	A = t
J:
	aM = Fn1493(m, g, A+z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto K
	}
	b = 524295
	c = 276
	goto b
j:
	al = T + x
	if u(T) <= u(al) {
		U = h
		E = al
		an = ak
		goto i
	}
	b = 155
	c = 298
	goto b
H:
	aQ = *I(p.Add(a, v(u(d))+8))
	ak = z
	T = aQ
	goto j
K:
	C = z
	D = A
L:
	if D == 0 {
		goto M
	}
	aO = *I(p.Add(a, v(u(g))+4))
	R = Fn1271(m, l0, aO+C, D)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if 1 <= R {
		goto N
	}
	b = 142
	c = 283
	goto b
I:
	A = s
	goto J
M:
	z = C
	s = s - A
	t = t << (uint(base.B2i32(u(t) < 1073741823)) % 32)
	goto G
N:
	C = R + C
	D = D - R
	goto L
w:
	am = 3
	goto x
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Y, c, Z, x, aa, ab, ac, y, ad, z, g, ae, af, ag, ah, ai i
	var A, aj, ak, al, am, an, C, o, D, E, q, ao, ap, h, d, aq i
	var ar, r, s, t, as, l, F, at, G, w, H, au, K, L, av, N i
	var aw, ax, ay, az, e, aA, O, f, P, aB, aC, aD, aE, aF, aG, Q i
	var aH, n, R, aI, aJ, aK, aL, aM, aN, aO, aP, S, aQ, T, aR, aS i
	var aT, aU, V, aV, aW, aX, aY, W, X, aZ, a0, a1 i
	var a2, a3, a4, a5 j
	_, _, _, _ = Z, am, aO, aX
	Y = m.G0
	c = Y - 624
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = l1
	*I(p.Add(a, v(u(c))+204)) = 3643
	*I(p.Add(a, v(u(c))+200)) = c + 208
	Z = Fn8422(m, c+192, l4+28)
	a = m.M
	x = *I(p.Add(a, v(u(c))+192))
	*I(p.Add(a, v(u(c))+176)) = 17640408
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if aa == -1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+16)) = c + 176
	*I(p.Add(a, v(u(c))+128)) = c + 16
	Fn7918(m, 17640408, c+128, 3642)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	ac = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	y = ac + -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = *I(p.Add(a, v(u(x))+8))
	if u((ad-z)>>2) <= u(y) {
		goto l
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+y<<2)), 0, 4)))
	if g != 0 {
		goto m
	}
l:
	Fn8163(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = *I(p.Add(a, v(u(c))+620))
	aX = Fn8423(m, c+192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(c))+200))
	X = 0
	*I(p.Add(a, v(u(c))+200)) = X
	if W == X {
		goto n
	}
	aZ = *I(p.Add(a, v(u(c))+204))
	m.T0[aZ].(func(*base.Module, i))(m, W)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto o
	}
n:
	m.G0 = c + 624
	return aW
g:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = aV | 2
	goto d
h:
	if n^base.B2i32(V == -1) != 0 {
		goto d
	}
	goto g
p:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	V = aU
	goto h
q:
	aQ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = T
	if S == T {
		goto r
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	m.T0[aR].(func(*base.Module, i))(m, S)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
b:
	return 0
a:
	aN = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = Fn8423(m, c+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto q
m:
	af = 0
	*B(p.Add(a, v(u(c))+191)) = b(af)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ah = Fn8364(m, c+620, l2, l3, c+192, ag, l5, c+191, g, c+200, c+196, c+608)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto e
	}
	A = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 1029319, 4)))
	*I(p.Add(a, v(u(c))+183)) = aj
	a2 = *J(p.Add(a, k[0]))
	*J(p.Add(a, v(u(c))+176)) = a2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, g, c+176, c+186, c+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+196))
	o = *I(p.Add(a, v(u(c))+200))
	D = C - o
	if D < 393 {
		h = c + 16
		d = A
		goto i
	}
	E = 2
	q = Fn9055(m, i(u(D)>>(uint(E)%32))+E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		e = A
		goto c
	}
	if q != 0 {
		h = q
		d = q
		goto i
	}
	Fn7932(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		e = 0
		goto c
	}
	goto f
e:
	O = 1
	f = *I(p.Add(a, v(u(c))+620))
	if f == 0 {
		n = O
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if P != aB {
		goto t
	}
	aC = *I(p.Add(a, u(f)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 36, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = aE
u:
	if Q == -1 {
		goto v
	}
	aH = *I(p.Add(a, v(u(c))+620))
	n = base.B2i32(aH == 0)
j:
	if l2 != 0 {
		goto w
	}
	if n != 0 {
		goto g
	}
	goto d
x:
	if d == 0 {
		goto e
	}
	Fn9058(m, d)
	a = m.M
	goto e
c:
	aA = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto y
	}
	Fn9058(m, e)
	a = m.M
y:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
i:
	aq = i(*B(p.Add(a, v(u(c))+191)))
	if aq != 1 {
		r = h
		goto z
	}
	ar = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ar)
	r = h + 1
z:
	if u(C) <= u(o) {
		N = r
		goto A
	}
	s = o
	t = r
B:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	l = c + 128
	F = 10
C:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if at != as {
		goto D
	}
	w = l
E:
	if w != 0 {
		goto F
	}
	H = c + 168
G:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+176+(H-(c+128))>>2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(au)
	K = t + 1
	L = s + 4
	av = *I(p.Add(a, v(u(c))+196))
	if u(L) < u(av) {
		s = L
		t = K
		goto B
	}
	N = K
A:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aw)
	*I(p.Add(a, u(c))) = l6
	ax = Fn9425(m, c+16, 358967, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		e = d
		goto c
	}
	if ax == 1 {
		goto x
	}
	Fn7942(m, 211472)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		e = d
		goto c
	}
	goto f
H:
	w = 0
	goto E
D:
	G = F + -1
	if G != 0 {
		l = l + 4
		F = G
		goto C
	}
	goto H
F:
	H = w
	goto G
t:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = aG
	goto u
v:
	*I(p.Add(a, v(u(c))+620)) = 0
	n = O
	goto j
w:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if R != aI {
		goto p
	}
	aJ = *I(p.Add(a, u(l2)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 36, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = aL
	goto h
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9677(m *base.Module) int32 {
	a := m.M
	var L, N, b, O, P, Q, R, T, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, y, al, am, an, ao, ap, aq, ar i
	var as, z, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, d, aF i
	var aG, A, aH, c, aI, aJ, f, C, aK, g, D, aL, h, l, aM, n i
	var E, e, F, o, G, q, aN, r, s, aO, t, w, aP, aQ, aR, aS i
	var aT, H, K, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, x i
	var a6, a7, a8, a9, ba, bb j
	_, _, _, _, _, _, _, _, _, _, _ = P, R, am, ao, aF, aG, aU, aX, a0, a1, a3
	L = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA32(m, 0, 14840043, 14840044))))
	if O < L {
		goto g
	}
	P = 0
	Q = *I(p.Add(a, k[1]))
	*I(p.Add(a, base.MemoryEA32(m, u(b+56), 0, 4))) = Q
	a6 = *J(p.Add(a, k[2]))
	*J(p.Add(a, base.MemoryEA32(m, u(b), 48, 56))) = a6
h:
	X = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17818900, 17818901))))
	Y = Fn27527(m, 17907324, b+48, 14840044, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	ae = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 59, 60))))
	if -1 < ae {
		goto j
	}
	af = *I(p.Add(a, v(u(b))+48))
	ag = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, af, ag&2147483647)
	a = m.M
j:
	if Y != 0 {
		x = 1
		goto d
	}
	ah = 0
	*I(p.Add(a, base.MemoryEA32(m, 0, 17907328, 17907332))) = ah
	ai = i(*B(p.Add(a, k[3])))
	if ai != 0 {
		goto b
	}
	aj = 0
	ak = *I(p.Add(a, k[4]))
	if ak == aj {
		goto b
	}
	*I(p.Add(a, v(u(b))+44)) = 10822208
	y = 0
	al = i(*S(p.Add(a, base.MemoryEA32(m, 0, 17926723, 17926724))))
	if al < y {
		goto k
	}
	am = 0
	an = *I(p.Add(a, k[5]))
	*I(p.Add(a, base.MemoryEA32(m, u(b+40), 0, 4))) = an
	a8 = *J(p.Add(a, k[6]))
	*J(p.Add(a, v(u(b))+32)) = a8
	z = y
l:
	at = Fn27527(m, 17907328, b+32, b+44, z&1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto m
	}
	az = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < az {
		goto n
	}
	aA = *I(p.Add(a, v(u(b))+32))
	aB = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
n:
	if at != 0 {
		goto o
	}
	aC = base.AtomicLoad32_8u(m, i(0), i(17926724))
	if aC != 0 {
		goto b
	}
	aD = 0
	aE = *I(p.Add(a, k[7]))
	d = *I(p.Add(a, base.MemoryEA32(m, u(aE), 0, 4)))
	aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), base.Ui32(i(1))))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if A == aD {
		goto e
	}
	aH = *I(p.Add(a, base.MemoryEA32(m, u(A), 12, 16)))
	if aH == 0 {
		goto e
	}
	c = Fn9626(m, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	f = 0
	C = Fn64572(m, aJ, 65536, f, f)
	a = m.M
	if C == f {
		goto p
	}
	*J(p.Add(a, base.MemoryEA32(m, u(C), 0, 8))) = 0
p:
	aK = *I(p.Add(a, u(c)))
	g = 0
	D = Fn64572(m, aK, 2, g, g)
	a = m.M
	if D == g {
		goto q
	}
	*J(p.Add(a, base.MemoryEA32(m, u(D), 0, 8))) = 13603
q:
	aL = *I(p.Add(a, u(c)))
	h = 0
	l = Fn64572(m, aL, 512, h, h)
	a = m.M
	if l == h {
		goto r
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l), 4, 8))) = 6
	*I(p.Add(a, u(l))) = 224781
r:
	aM = *I(p.Add(a, u(c)))
	n = 0
	E = Fn64572(m, aM, 128, n, n)
	a = m.M
	if E == n {
		goto s
	}
	*J(p.Add(a, base.MemoryEA32(m, u(E), 0, 8))) = 7184
s:
	e = 26
t:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	o = -1
	G = e + o
	if G != o {
		e = G
		goto t
	}
	q = o
u:
	aN = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, aN, 64, r, r)
	a = m.M
	if s == r {
		goto v
	}
	*I(p.Add(a, base.MemoryEA32(m, u(s), 4, 8))) = 25 - q
	*I(p.Add(a, u(s))) = q + 517038
v:
	aO = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, aO, 256, t, t)
	a = m.M
	if w == t {
		goto w
	}
	*I(p.Add(a, base.MemoryEA32(m, u(w), 4, 8))) = 22
	*I(p.Add(a, u(w))) = 279452
w:
	aP = 0
	aQ = *I(p.Add(a, k[6]))
	aR = i(*S(p.Add(a, k[9])))
	aS = *I(p.Add(a, k[2]))
	aT = i(*S(p.Add(a, k[10])))
	if aT < aP {
		goto x
	}
	H = 14840032
y:
	*I(p.Add(a, v(u(b))+4)) = H
	if aR < 0 {
		goto z
	}
	K = 17926712
A:
	*I(p.Add(a, u(b))) = K
	aU = Fn9627(m, c, 13603, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto B
	}
	a1 = Fn9629(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	a3 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), base.Ui32(i(1))))
b:
	a4 = Fn15974(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	x = a4
d:
	m.G0 = b + 64
	return x
g:
	R = 0
	T = *I(p.Add(a, k[2]))
	V = *I(p.Add(a, k[11]))
	Fn7948(m, b+48, T, V)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto h
	}
a:
	return 0
i:
	aa = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 59, 60))))
	if -1 < ab {
		goto C
	}
	ac = *I(p.Add(a, v(u(b))+48))
	ad = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
k:
	ao = 0
	ap = *I(p.Add(a, k[6]))
	aq = *I(p.Add(a, k[12]))
	Fn7948(m, b+32, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = i(*B(p.Add(a, k[3])))
	z = as
	goto l
m:
	av = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 43, 44))))
	if -1 < aw {
		goto D
	}
	ax = *I(p.Add(a, v(u(b))+32))
	ay = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
o:
	x = 1
	goto d
c:
	aZ = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(132), 4))), base.Ui32(i(1))))
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
f:
	q = e
	goto u
x:
	H = aS
	goto y
z:
	K = aQ
	goto A
B:
	aW = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = Fn9629(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto c
}
func Fn11578(m *base.Module, l0 int32) int64 {
	a := m.M
	var an, c, ao, ap, f, G, aq, r, s, ar, as, H, at, au, av, K i
	var aw, ax, L, ay, az, aA, aB, aC, aD, N, aE, O, aF, aG, d, aH i
	var aI, P, Q, aJ, R, aK, aL, aM, S, aN, aO, aP, aQ, aR, T, aS i
	var aT, t, w, g, V, x, aU, W, aV, X, Y, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, y, z, h, Z, A, a7, aa, a8, ab, ac i
	var a9, ba, bb, ad, bc, ae, bd, af, be, bf, bg, bh, bi, C, D, l i
	var ag, E, bj, ah, bk, ai, aj, bl, bm i
	var bn, bo, bp, bq, ak, n, al, o, q, am, e, F j
	an = m.G0
	c = an - 688
	m.G0 = c
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	aq = m.G1
	r = aq + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 19 < u(G) {
		goto d
	}
	if i(1)<<(uint(G)%32)&941184 == 0 {
		goto d
	}
	ar = *I(p.Add(a, u(f)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 232, 4)))
	H = m.T0[as].(func(*base.Module, i, i, i) i)(m, f, c+64, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H != 0 {
		goto e
	}
	bn = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))))
	e = bn
k:
	if 2155 < e {
		goto l
	}
	if 1900 < e {
		F = e
		goto f
	}
	if e == 0 {
		F = e
		goto f
	}
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	bf = Fn9423(m, c+64, 512, 448906, c+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4))) = bf
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1756, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 52, 4)))
	C = 1292
	D = 0
	l = -40
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[13]))), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[14]))), 0, 4)))
	if C < E {
		goto g
	}
	if ag+E <= C {
		goto g
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	ah = 2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+(C-E)<<(uint(ah)%32)+D<<(uint(ah)%32))), 0, 4)))
	aj = bk
n:
	*I(p.Add(a, u(c))) = 833244
	*I(p.Add(a, v(u(c))+4)) = c + 64
	Fn25222(m, s, 1, 1292, aj, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bm)
e:
	F = 0
f:
	m.G0 = c + 688
	return F
d:
	au = *I(p.Add(a, u(f)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 112, 4)))
	K = m.T0[av].(func(*base.Module, i) i)(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K == 0 {
		goto o
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 132, 4)))
	bo = m.T0[az].(func(*base.Module, i) j)(m, L)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+116))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	n = bo
p:
	if n == 0 {
		goto q
	}
	al = n
r:
	if K != 0 {
		goto s
	}
	o = al
t:
	if v(o+-1) < 69 {
		goto u
	}
	q = o
v:
	if v(q+-70) < 30 {
		goto w
	}
	am = q
x:
	e = am
	goto k
a:
	return 0
o:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))) = b(N)
	*I(p.Add(a, v(u(c))+600)) = 80
	*I(p.Add(a, v(u(c))+596)) = 15060140
	*I(p.Add(a, v(u(c))+592)) = N
	*I(p.Add(a, v(u(c))+588)) = c + 605
	aE = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	d = m.T0[aG].(func(*base.Module, i, i) i)(m, O, c+588)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if d != 0 {
		goto y
	}
	aI = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aI)
	ae = 0
	ak = 0
z:
	bd = i(*B(p.Add(a, v(u(c))+604)))
	if bd != 1 {
		goto A
	}
	af = 0
	*I(p.Add(a, v(u(c))+600)) = af
	*B(p.Add(a, v(u(c))+604)) = b(af)
	be = *I(p.Add(a, v(u(c))+588))
	Fn9058(m, be)
	a = m.M
A:
	if ae == 0 {
		goto e
	}
	n = ak
	goto p
c:
	ae = base.B2i32(S == 0)
	ak = bp
	goto z
b:
	ba = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))))
	if bb != 1 {
		goto B
	}
	ad = 0
	*I(p.Add(a, v(u(c))+600)) = ad
	*B(p.Add(a, v(u(c))+604)) = b(ad)
	bc = *I(p.Add(a, v(u(c))+588))
	Fn9058(m, bc)
	a = m.M
B:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Q = *I(p.Add(a, u(d)))
	aJ = *I(p.Add(a, v(u(d))+4))
	R = Q + aJ
	*I(p.Add(a, v(u(c))+584)) = R
	*I(p.Add(a, v(u(c))+580)) = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 96, 4)))
	bp = m.T0[aL].(func(*base.Module, i, i, i, i) j)(m, P, Q, c+584, c+580)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(c))+580))
	if S == 0 {
		goto C
	}
	aN = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, v(u(d))+4))
	aP = *I(p.Add(a, v(u(d))+8))
	aQ = Fn25226(m, c+64, 512, aN, aO, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+576)) = aQ
	T = *I(p.Add(a, u(r)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1756, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 52, 4)))
	t = 1525
	w = 0
	g = -40
D:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[13]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[14]))), 0, 4)))
	if t < x {
		goto h
	}
	if V+x <= t {
		goto h
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	W = 2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+(t-x)<<(uint(W)%32)+w<<(uint(W)%32))), 0, 4)))
	Y = aV
E:
	*I(p.Add(a, v(u(c))+48)) = 833244
	*I(p.Add(a, v(u(c))+52)) = c + 64
	Fn25222(m, T, 1, 1525, Y, c+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aX)
	goto c
C:
	aY = *I(p.Add(a, v(u(c))+584))
	if aY == R {
		goto c
	}
	aZ = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, v(u(d))+4))
	a1 = *I(p.Add(a, v(u(d))+8))
	a2 = Fn25226(m, c+64, 512, aZ, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+576)) = a2
	a4 = *I(p.Add(a, u(r)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 1756, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 52, 4)))
	y = 1292
	z = 0
	h = -40
F:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[13]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[14]))), 0, 4)))
	if y < A {
		goto i
	}
	if Z+A <= y {
		goto i
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	aa = 2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+(y-A)<<(uint(aa)%32)+z<<(uint(aa)%32))), 0, 4)))
	ac = a8
G:
	*I(p.Add(a, v(u(c))+32)) = 833244
	*I(p.Add(a, v(u(c))+36)) = c + 64
	Fn25222(m, s, 1, 1292, ac, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto c
H:
	Y = 433701
	goto E
h:
	X = g + 4
	if X != 0 {
		w = V + w
		g = X
		goto D
	}
	goto H
I:
	ac = 433701
	goto G
i:
	ab = h + 4
	if ab != 0 {
		z = Z + z
		h = ab
		goto F
	}
	goto I
q:
	al = 2000
	goto r
s:
	o = n
	goto t
u:
	q = o + 2000
	goto v
w:
	am = q + 1900
	goto x
j:
	aj = 433701
	goto n
g:
	ai = l + 4
	if ai != 0 {
		D = ag + D
		l = ai
		goto m
	}
	goto j
	goto j
}
func Fn14816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, c, d, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, aa, bE, ab i
	var ac, bF, bG, q, r, bH, ad, ae, af, ag, bI, bJ, s, t, bK, ah i
	var ai, bL, aj, bM, ak, w, e, bN, bO, bP, al, am, bQ, an, x, bR i
	var bS, ao, ap, bT, bU, aq, bV, ar, as, bW, at, y, bX, bY, au, av i
	var bZ, b0, aw, b1, z, ax, b2, A, ay, b3, b4, b5, f, C, az, aA i
	var aB, aC, b6, D, E, b7, aD, aE, aF, aG, aH, b8, b9, F, G, ca i
	var aI, aJ, aK, aL, aM, aN, g, K, aO, aP, aQ, aR, cb, L, N, cc i
	var aS, aT, aU, aV, aW, cd, ce, O, P, cf, aX, aY, aZ, a0, a1, a2 i
	var cg, ch, ci, cj, Q, R, a3, ck, cl, S, a4, l, n, cm, cn, co i
	var a5, cp, cq, cr, cs, a6, ct, cu, T, a7, a8, a9, cv, cw, cx, cy i
	var ba, cz, cA, h, U, bb, bc, bd, be, cB, V, W, cC, bf, bg, bh i
	var bi, bj, cD, cE, X, Y, cF, bk, bl, bm, bn, bo, bp, bq, Z, cG i
	var cH, cI, cJ, cK, br, cL, cM, cN, cO, cP, k i
	var o, cQ, cR, bs, cS j
	_, _ = cG, cJ
	bt = m.G0
	c = bt - 64
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	bu = Fn14817(m, d, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		k = 0
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	bw = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 364, 4)))
	by = Fn52159(m, c+48, 0, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if by != 0 {
		goto h
	}
	bA = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 364, 4)))
	bC = Fn52159(m, c+32, 0, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	if bC == 0 {
		goto i
	}
h:
	aa = 0
	Fn52178(m, 1041, aa, aa)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
d:
	k = 161
b:
	m.G0 = c + 64
	return k
a:
	return 0
c:
	bp = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	if bp == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
i:
	*I(p.Add(a, v(u(c))+20)) = l0
	*I(p.Add(a, v(u(c))+16)) = 9958304
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ac = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+28)) = c + 32
	*I(p.Add(a, v(u(c))+24)) = c + 48
	if u(ab) < u(ac) {
		goto k
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	q = ac
	r = bG
l:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bH
	ad = 4
	ae = q + ad
	if u(ae) <= u(ab) {
		q = ae
		r = r + ad
		goto l
	}
k:
	af = *I(p.Add(a, v(u(c))+32))
	ag = *I(p.Add(a, v(u(c))+44))
	if u(ag) < u(af) {
		goto m
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	s = af
	t = bJ
n:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = bK
	ah = 4
	ai = s + ah
	if u(ai) <= u(ag) {
		s = ai
		t = t + ah
		goto n
	}
m:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1652, 4)))
	if bL != 0 {
		goto e
	}
	aj = *I(p.Add(a, u(l0)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 372, 4)))
	if bM == 0 {
		goto e
	}
	ak = aj
	w = 4
	e = 0
o:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN+w)), 0, 1))))
	if bO&1 == 0 {
		z = ak
		goto p
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	al = *I(p.Add(a, v(u(l0))+160))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+e*112)), 12, 4)))
	if am == 0 {
		goto q
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(al+e*112)), 52, 4)))
	an = am * 24
	x = bQ + 16
r:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	ao = bS + -1
	ap = bR + i(u(ao)>>3)
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	bU = i(j(bT) | j(i(1)<<(uint(ao&7)%32)))
	*B(p.Add(a, u(ap))) = b(bU)
	aq = an + -24
	if aq != 0 {
		an = aq
		x = x + 24
		goto r
	}
q:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	ar = *I(p.Add(a, v(u(l0))+160))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+e*112)), 12, 4)))
	if as == 0 {
		goto s
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ar+e*112)), 52, 4)))
	at = as * 24
	y = bW + 16
t:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	au = bY + -1
	av = bX + i(u(au)>>3)
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	b0 = i(j(bZ) | j(i(1)<<(uint(au&7)%32)))
	*B(p.Add(a, u(av))) = b(b0)
	aw = at + -24
	if aw != 0 {
		at = aw
		y = y + 24
		goto t
	}
s:
	b1 = *I(p.Add(a, u(l0)))
	z = b1
p:
	ax = e + 1
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 372, 4)))
	if u(ax) < u(b2) {
		ak = z
		w = w + 112
		e = ax
		goto o
	}
e:
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+8)) = l2
	A = 0
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+8+A)), 0, 4)))
	if ay == 0 {
		goto v
	}
	b3 = Fn22855(m, l0, d, ay)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto w
	}
	if b3 != 0 {
		goto x
	}
v:
	aN = A + 4
	if aN != 8 {
		A = aN
		goto u
	}
	g = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9958304
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aO = *I(p.Add(a, v(u(g))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 340, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	if u(aR) < u(aQ) {
		goto y
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = cb
	N = aQ
z:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = cc
	aS = 4
	aT = N + aS
	if u(aT) <= u(aR) {
		L = L + aS
		N = aT
		goto z
	}
y:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 344, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	if u(aW) < u(aV) {
		goto A
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	O = ce
	P = aV
B:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = cf
	aX = 4
	aY = P + aX
	if u(aY) <= u(aW) {
		O = O + aX
		P = aY
		goto B
	}
A:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aZ == 0 {
		goto C
	}
	Fn9058(m, aZ)
	a = m.M
	*I(p.Add(a, u(K))) = 0
C:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if a1 == 0 {
		goto D
	}
	Fn9058(m, a1)
	a = m.M
	*I(p.Add(a, u(a0))) = 0
D:
	a2 = 0
	cg = *I(p.Add(a, v(u(l0))+44))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 8964, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 72, 4)))
	if ci == 3 {
		k = a2
		goto b
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5188, 4)))
	if cj != 0 {
		goto E
	}
	cR = *J(p.Add(a, v(u(d))+56))
	*J(p.Add(a, v(u(c))+48)) = base.I64_rotl(cR, j(32))
	Q = 0
F:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c+48+Q)), 0, 4)))
	if R == 0 {
		goto f
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if a3 == 0 {
		goto f
	}
	ck = *I(p.Add(a, u(R)))
	cl = i(*B(p.Add(a, v(u(d))+1770)))
	S = ck
	a4 = a3 << 2
	l = cl
G:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1680, 4)))
	if cm != 1 {
		T = l
		goto g
	}
	cn = Fn14817(m, d, n)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		T = l
		goto g
	}
	a5 = 1
	cp = *I(p.Add(a, v(u(d))+1024))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	if cq == a5 {
		a6 = a5
		goto H
	}
	cr = *I(p.Add(a, v(u(n))+4))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 16, 1))))
	a6 = base.B2i32(cs&1 == 0)
H:
	ct = Fn43755(m, d, n, a6, l&1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto d
	}
	T = 0
g:
	a7 = a4 + -4
	if a7 != 0 {
		S = S + 4
		a4 = a7
		l = T
		goto G
	}
f:
	a8 = Q + 4
	if a8 != 8 {
		Q = a8
		goto F
	}
E:
	a9 = 1
	cv = *I(p.Add(a, v(u(d))+1024))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 4)))
	if cw == a9 {
		ba = a9
		goto I
	}
	cx = *I(p.Add(a, v(u(l0))+4))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 16, 1))))
	ba = base.B2i32(cy&1 == 0)
I:
	cz = m.T0[l3].(func(*base.Module, i, i, i, i, i) i)(m, d, l0, ba, l1, l2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto d
	}
	k = a2
	goto b
x:
	h = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 9958304
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	bb = *I(p.Add(a, v(u(h))+4))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 340, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	if u(be) < u(bd) {
		goto J
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = cB
	W = bd
K:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = cC
	bf = 4
	bg = W + bf
	if u(bg) <= u(be) {
		V = V + bf
		W = bg
		goto K
	}
J:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 344, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 12, 4)))
	if u(bj) < u(bi) {
		goto L
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	X = cE
	Y = bi
M:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = cF
	bk = 4
	bl = Y + bk
	if u(bl) <= u(bj) {
		X = X + bk
		Y = bl
		goto M
	}
L:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if bm == 0 {
		goto N
	}
	Fn9058(m, bm)
	a = m.M
	*I(p.Add(a, u(U))) = 0
N:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if bo == 0 {
		goto O
	}
	Fn9058(m, bo)
	a = m.M
	*I(p.Add(a, u(bn))) = 0
O:
	goto d
w:
	b5 = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9958304
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	az = *I(p.Add(a, v(u(f))+4))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 340, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	if u(aC) < u(aB) {
		goto P
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = b6
	E = aB
Q:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = b7
	aD = 4
	aE = E + aD
	if u(aE) <= u(aC) {
		D = D + aD
		E = aE
		goto Q
	}
P:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 344, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	if u(aH) < u(aG) {
		goto R
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	F = b9
	G = aG
S:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = ca
	aI = 4
	aJ = G + aI
	if u(aJ) <= u(aH) {
		F = F + aI
		G = aJ
		goto S
	}
R:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aK == 0 {
		goto T
	}
	Fn9058(m, aK)
	a = m.M
	*I(p.Add(a, u(C))) = 0
T:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if aM == 0 {
		goto U
	}
	Fn9058(m, aM)
	a = m.M
	*I(p.Add(a, u(aL))) = 0
U:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto c
j:
	bq = i(bs)
	m.G0 = c
	Z = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 9958040
	*I(p.Add(a, u(Z))) = 0
	cG = Fn9026(m, bq)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	if cI != 1 {
		goto V
	}
	cJ = Fn9042(m, bq)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	br = 0
	Fn52178(m, 1041, br, br)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto W
	}
	Fn9043(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	k = 161
	goto b
V:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
W:
	cM = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	cN = m.ExcPending
	if cN == 0 {
		{
			m.ExcTag = u(cM)
			m.ExcVals[0] = v(cS)
			m.ExcPending = 1
		}
		goto a
	}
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
}
func Fn15704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, X, aS, Y, aT, Z, aU, aV, aW, L, aa, d, aX, aY, e i
	var N, f, aZ, ab, a0, a1, x, a2, ac, ad, ae, l, a3, af, a4, a5 i
	var a6, O, ag, g, a7, a8, ah, P, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, ai, aj, bj, c, bk, ak, bl, al, am, an, bm, ao, Q, bn i
	var bo, ap, aq, n, bp, ar, bq, br, bs, R, bt, bu, bv, bw, y, as i
	var at, z, A, bx, B, by, au, bz, C, bA, av, bB, o, bC, q, aw i
	var ax, ay, D, az, aA, r, aB, E, F, bD, G, bE, aC, bF, H, bG i
	var aD, bH, s, bI, t, aE, aF, aG, J, aH, bJ, h, bK, T, bL, bM i
	var aI, bN, aJ, bO, K, bP, bQ, aK, k, bR, bS, aL, U, bT, aM, bU i
	var V, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aN, aO, aP, w i
	var b6, aQ, b7, b8, b9, W i
	var ca, cb, cc j
	_, _, _, _, _ = aV, by, bA, bE, bG
	aR = m.G0
	b = aR - 32
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if X == 0 {
		goto g
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	if aS == 0 {
		goto g
	}
	Y = *I(p.Add(a, v(u(l0))+84))
	aT = *I(p.Add(a, v(u(l0))+80))
	if Y&aT != Y {
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if Z == 0 {
		goto p
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	if aU != 0 {
		goto h
	}
p:
	aV = Fn15676(m, l3, l0+104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
g:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aJ == 0 {
		goto d
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	if bO == 0 {
		goto d
	}
	K = Fn15676(m, l3, l0+104)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	if aK == 0 {
		goto q
	}
	k = aK
r:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	if bS < 0 {
		goto s
	}
	aL = k + 8
t:
	U = Fn9646(m, b+20, aL)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(K))+4))
	if aM == 0 {
		goto i
	}
	bU = *I(p.Add(a, v(u(l0))+84))
	V = Fn15680(m, aM, U)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto u
	}
	if V == 0 {
		goto i
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	*I(p.Add(a, v(u(V))+20)) = b0 & (bU ^ -1)
i:
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < b1 {
		goto v
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	b3 = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
v:
	b4 = *I(p.Add(a, v(u(l0))+84))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	*I(p.Add(a, v(u(l0))+92)) = b4 & (b5 ^ -1)
	aN = *I(p.Add(a, u(k)))
	if aN != 0 {
		k = aN
		goto r
	}
q:
	aO = *I(p.Add(a, v(u(K))+4))
	if aO == 0 {
		goto j
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	if aP == 0 {
		goto j
	}
	w = aP
w:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aQ = b6 & -1
	*I(p.Add(a, v(u(w))+20)) = aQ
	if aQ != 0 {
		goto x
	}
	b7 = *I(p.Add(a, v(u(K))+4))
	b8 = Fn15686(m, b7, w)
	a = m.M
	W = b8
y:
	if W != 0 {
		w = W
		goto w
	}
j:
	goto d
h:
	L = l2 + 4
	aa = 0
	d = Fn15670(m, b+12, l0+104)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(l0))+100))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	N = aY + 8
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if f != 0 {
		goto z
	}
	if e == 0 {
		goto e
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aZ == 0 {
		goto e
	}
	ab = *I(p.Add(a, v(u(e))+8))
	if ab == 0 {
		goto A
	}
	a0 = *I(p.Add(a, v(u(l0))+84))
	a1 = *I(p.Add(a, v(u(l0))+76))
	x = ab
B:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	*I(p.Add(a, v(u(x))+20)) = a2 & (a0&a1 ^ -1)
	ac = *I(p.Add(a, u(x)))
	if ac != 0 {
		x = ac
		goto B
	}
A:
	ad = *I(p.Add(a, v(u(d))+4))
	if ad == 0 {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	if ae == 0 {
		goto l
	}
	l = ae
C:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	af = a3 & -1
	*I(p.Add(a, v(u(l))+20)) = af
	if af != 0 {
		goto D
	}
	a4 = *I(p.Add(a, v(u(d))+4))
	a5 = Fn15686(m, a4, l)
	a = m.M
	O = a5
E:
	if O != 0 {
		l = O
		goto C
	}
l:
	ag = *I(p.Add(a, v(u(e))+8))
	if ag == 0 {
		goto e
	}
	g = ag
F:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if a8 < 0 {
		goto G
	}
	ah = g + 8
H:
	P = Fn9646(m, b+20, ah)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn15679(m, l3, P, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto I
	}
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bg {
		goto J
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bi = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
J:
	ai = *I(p.Add(a, u(g)))
	if ai != 0 {
		g = ai
		goto F
	}
e:
	aj = *I(p.Add(a, v(u(d))+4))
	if aj == 0 {
		goto K
	}
	bj = Fn15674(m, aj)
	a = m.M
	Fn9018(m, bj, 20)
	a = m.M
K:
	*I(p.Add(a, v(u(d))+4)) = 0
	goto d
a:
	return
b:
	bM = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aI == 0 {
		goto L
	}
	bN = Fn15674(m, aI)
	a = m.M
	Fn9018(m, bN, 20)
	a = m.M
L:
	*I(p.Add(a, v(u(d))+4)) = 0
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
z:
	c = f + 8
	if e == 0 {
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if bk == 0 {
		goto f
	}
	ak = Fn15680(m, e, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if ak == 0 {
		goto f
	}
	al = *I(p.Add(a, v(u(l0))+80))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	an = *I(p.Add(a, v(u(l0))+84))
	bm = *I(p.Add(a, v(u(l0))+76))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	Q = Fn15680(m, e, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if Q == 0 {
		goto M
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	*I(p.Add(a, v(u(Q))+20)) = bo & (an&ao ^ -1)
M:
	ap = *I(p.Add(a, v(u(d))+4))
	if ap == 0 {
		goto m
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	if aq == 0 {
		goto m
	}
	n = aq
N:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	ar = bp & -1
	*I(p.Add(a, v(u(n))+20)) = ar
	if ar != 0 {
		goto O
	}
	bq = *I(p.Add(a, v(u(d))+4))
	br = Fn15686(m, bq, n)
	a = m.M
	R = br
P:
	if R != 0 {
		n = R
		goto N
	}
m:
	T = ao&bm&am&al | am&(al^-1)&an
Q:
	if T == 0 {
		N = f
		goto k
	}
	Fn15679(m, l3, c, T)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	N = f
	goto k
D:
	a6 = *I(p.Add(a, u(l)))
	O = a6
	goto E
G:
	ah = a7
	goto H
I:
	bc = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bd {
		goto R
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bf = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, be, bf&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto b
f:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	bu = *I(p.Add(a, v(u(l0))+84))
	if l1 == 0 {
		goto S
	}
	bv = Fn15705(m, l0, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	h = bv
c:
	bK = *I(p.Add(a, v(u(l0))+80))
	T = bu & bt & (bK | h ^ -1)
	goto Q
O:
	bs = *I(p.Add(a, u(n)))
	R = bs
	goto P
S:
	y = 0
	if base.B2i32(l1 == aa)&base.B2i32(l2 != aa) == y {
		h = y
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if as == 0 {
		h = y
		goto c
	}
	at = L
	z = as
T:
	A = z + 16
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	by = base.B2i32(B < 0)
	if B < 0 {
		goto U
	}
	au = A
V:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	bA = base.B2i32(C < 0)
	if C < 0 {
		goto W
	}
	av = c
X:
	bB = *I(p.Add(a, v(u(c))+4))
	if C < 0 {
		goto Y
	}
	o = C
Z:
	bC = *I(p.Add(a, v(u(A))+4))
	if B < 0 {
		goto aa
	}
	q = B
ab:
	if u(o) < u(q) {
		goto ac
	}
	aw = q
ad:
	ax = Fn9463(m, au, av, aw)
	a = m.M
	if ax != 0 {
		D = ax
		goto n
	}
	if q == o {
		D = 0
		goto n
	}
	if u(q) < u(o) {
		goto ae
	}
	ay = 1
af:
	D = ay
n:
	az = 0
	aA = base.I32_extend8_s(base.B2i32(az < D) - base.B2i32(D < az))
	if aA < 0 {
		goto ag
	}
	r = z
ah:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(aA)>>29)&4)), 0, 4)))
	if aB != 0 {
		at = r
		z = aB
		goto T
	}
	if r == L {
		h = y
		goto c
	}
	E = 0
	F = r + 16
	bD = *I(p.Add(a, u(c)))
	G = i(*S(p.Add(a, v(u(c))+11)))
	bE = base.B2i32(G < E)
	if G < E {
		goto ai
	}
	aC = c
aj:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	bG = base.B2i32(H < 0)
	if H < 0 {
		goto ak
	}
	aD = F
al:
	bH = *I(p.Add(a, v(u(F))+4))
	if H < 0 {
		goto am
	}
	s = H
an:
	bI = *I(p.Add(a, v(u(c))+4))
	if G < E {
		goto ao
	}
	t = G
ap:
	if u(s) < u(t) {
		goto aq
	}
	aE = t
ar:
	aF = Fn9463(m, aC, aD, aE)
	a = m.M
	if aF != 0 {
		J = aF
		goto o
	}
	if t == s {
		J = 0
		goto o
	}
	if u(t) < u(s) {
		goto as
	}
	aG = 1
at:
	J = aG
o:
	aH = 0
	if base.I32_extend8_s(base.B2i32(aH < J)-base.B2i32(J < aH)) < 0 {
		h = E
		goto c
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	h = bJ
	goto c
U:
	au = bx
	goto V
W:
	av = bz
	goto X
Y:
	o = bB
	goto Z
aa:
	q = bC
	goto ab
ac:
	aw = o
	goto ad
ae:
	ay = -1
	goto af
ag:
	r = at
	goto ah
ai:
	aC = bD
	goto aj
ak:
	aD = bF
	goto al
am:
	s = bH
	goto an
ao:
	t = bI
	goto ap
aq:
	aE = s
	goto ar
as:
	aG = -1
	goto at
s:
	aL = bR
	goto t
u:
	bW = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bX {
		goto au
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bZ = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
x:
	b9 = *I(p.Add(a, u(w)))
	W = b9
	goto y
}
func Fn18145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, f, R, S, g, T, U, V, W, z, X, Y, Z, aa, ab i
	var ac, A, ad, ae, af, ag, ah, C, ai, aj, ak, al, am, an, ao, ap i
	var aq, D, ar, h, as, at, au, av, E, aw, l, ax, ay, az, aA, aB i
	var aC, F, aD, n, aE, aF, aG, aH, aI, aJ, G, aK, o, aL, aM, aN i
	var aO, aP, aQ, aR, aS, H, aT, q, aU, aV, aW, aX, aY, r, s, e i
	var J, t, aZ, K, a0, L, N, a1, a2, a3, a4, a5, O, a6, a7, w i
	var x, a8, P, y i
	var a9, d j
	Q = m.G0
	c = Q - 208
	m.G0 = c
	f = 1
	R = Fn12006(m, l0, l1, 0, f, f, 15)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		y = f
		goto e
	}
	g = 1
	T = Fn12006(m, l0, l1, g, 2, g, 8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		y = g
		goto e
	}
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 188, 4)))
	a9 = m.T0[Y].(func(*base.Module, i) j)(m, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if a9 != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 1022, 1))))
	if ab&2 == 0 {
		goto i
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 196, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		goto c
	}
i:
	ah = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 132, 4)))
	d = m.T0[aj].(func(*base.Module, i) j)(m, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 106, 1))))
	if an != 0 {
		goto d
	}
	if 255 < d {
		goto j
	}
	if d == 0 {
		goto f
	}
	if d != 224 {
		goto d
	}
	ao = 31
	*B(p.Add(a, v(u(l0))+104)) = b(ao)
	ap = m.G1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = D
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 88, 4)))
	h = ar * 56
	*I(p.Add(a, v(u(l0))+80)) = h
	if 65535 < u(h) {
		goto k
	}
	as = 15
	*B(p.Add(a, v(u(l0))+98)) = b(as)
a:
	a2 = *I(p.Add(a, v(u(l0))+116))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 44, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 4)))
	base.MemoryFill(m, c+12, i(0), i(196))
	O = Fn52009(m, a5, 16, 0, c+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4))) = 4
	if O != 0 {
		goto l
	}
	x = 15060140
m:
	*I(p.Add(a, v(u(w))+44)) = x
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if a8&4096 != 0 {
		goto n
	}
	P = 3
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4))) = P
	y = 0
e:
	m.G0 = c + 208
	return y
b:
	return 0
d:
	aQ = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aQ)
	aR = m.G1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+384)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = H
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 88, 4)))
	q = aT << 6
	*I(p.Add(a, v(u(l0))+80)) = q
	if 65535 < u(q) {
		goto p
	}
	aU = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aU)
g:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	r = 1583
	s = 0
	e = -40
q:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[14]))), 0, 4)))
	if r < t {
		goto h
	}
	if J+t <= r {
		goto h
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	K = 2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+(r-t)<<(uint(K)%32)+s<<(uint(K)%32))), 0, 4)))
	N = a0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1062868
	Fn25222(m, l1, 1, 1583, N, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto a
k:
	if 16777215 < u(h) {
		goto s
	}
	aO = 250
	*B(p.Add(a, v(u(l0))+98)) = b(aO)
	goto a
f:
	aH = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aH)
	aI = m.G1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = G
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 88, 4)))
	o = aK << 6
	*I(p.Add(a, v(u(l0))+80)) = o
	if 65535 < u(o) {
		goto t
	}
	aL = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aL)
	goto a
u:
	aA = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aA)
	aB = m.G1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = F
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	n = aD * 96
	*I(p.Add(a, v(u(l0))+80)) = n
	if 65535 < u(n) {
		goto v
	}
	aE = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aE)
	goto a
c:
	at = 31
	*B(p.Add(a, v(u(l0))+104)) = b(at)
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = E
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 88, 4)))
	l = aw << 7
	*I(p.Add(a, v(u(l0))+80)) = l
	if 65535 < u(l) {
		goto w
	}
	ax = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ax)
	goto a
j:
	if d == 256 {
		goto f
	}
	if d == 384 {
		goto u
	}
	if d != 512 {
		goto d
	}
	goto c
w:
	if !(16777215 < u(l)) {
		ay = 250
		*B(p.Add(a, v(u(l0))+98)) = b(ay)
		goto a
	}
	az = 251
	*B(p.Add(a, v(u(l0))+98)) = b(az)
	goto a
v:
	if !(16777215 < u(n)) {
		aF = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aF)
		goto a
	}
	aG = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aG)
	goto a
t:
	if !(16777215 < u(o)) {
		aM = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aM)
		goto a
	}
	aN = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aN)
	goto a
s:
	aP = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aP)
	goto a
p:
	if !(16777215 < u(q)) {
		aV = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aV)
		goto g
	}
	aW = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aW)
	goto g
x:
	N = 433701
	goto r
h:
	L = e + 4
	if L != 0 {
		s = J + s
		e = L
		goto q
	}
	goto x
l:
	x = O
	goto m
n:
	P = 1
	goto o
}
func Fn19036(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var w, K, aD, aE, aF, aG, aH, aI, aJ, aK, L, aL, aM, aN, aO, aP i
	var aQ, aR, aS, N, aT, aU, aV, aW, aX, aY, aZ, a0, O, a1, a2, b i
	var a3, c, a4, a5, e, a6, h, a7, P, a8, a9, ba, bb, k, bc, Q i
	var bd, be, bf, bg, l, bh, R, bi, bj, bk, bl, n, bm, bn, bo, bp i
	var S, bq, x, T, U, f, V, br, y, o, W, bs, z, A, g, q i
	var X, Y, C, Z, aa, ab, ac, r, ad, ae, D, af, ag, ah, ai, s i
	var aj, ak, al, E, am, an, ao i
	var bt, bu, bv, ap, bw, F, aq, ar, as, t, at, bx, G, au, av, aw j
	var H, ax, by, J, ay, az, aA, aB j
	var aC d
	_ = a5
	w = m.G0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, v(u(l1))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i, i, i) i)(m, K, aD, aE, aF, aG)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if !(0 <= aJ) {
		return d(0)
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i, i) i)(m, L, aL, aM, aN, aO)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aT = *I(p.Add(a, v(u(l0))+20))
	aU = *I(p.Add(a, v(u(l0))+24))
	aV = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, v(u(l0))+4))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 112, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i, i) i)(m, N, aT, aU, aV, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ <= -1 {
		goto c
	}
	return d(1)
a:
	return d(0)
c:
	O = *I(p.Add(a, v(u(l1))+8))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 20, 4)))
	b = m.T0[a2].(func(*base.Module, i, i) i)(m, O, 42)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = Fn9014(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = base.B2i32(b == 0)
	if b == 0 {
		goto h
	}
	base.MemoryFill(m, c, i(0), b)
h:
	e = Fn9014(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if b == 0 {
		goto i
	}
	base.MemoryFill(m, e, i(0), b)
i:
	h = Fn9014(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto e
	}
	if b == 0 {
		goto j
	}
	base.MemoryFill(m, h, i(0), b)
j:
	P = *I(p.Add(a, v(u(l1))+8))
	a8 = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, v(u(l1))+4))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 4)))
	k = m.T0[bb].(func(*base.Module, i, i, i, i, i, i, i) i)(m, P, c, b, b, a8, a9, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l1))+8))
	bd = *I(p.Add(a, u(l0)))
	be = *I(p.Add(a, v(u(l0))+4))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 112, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 16, 4)))
	l = m.T0[bg].(func(*base.Module, i, i, i, i, i, i, i) i)(m, Q, h, b, b, bd, be, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l1))+8))
	bi = *I(p.Add(a, v(u(l0))+20))
	bj = *I(p.Add(a, v(u(l0))+24))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	n = m.T0[bl].(func(*base.Module, i, i, i, i, i, i, i) i)(m, R, e, b, b, bi, bj, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if S != bq {
		z = e
		A = c
		g = 0
		goto f
	}
	if u(l) < u(k) {
		goto k
	}
	x = k
l:
	if u(n) < u(x) {
		goto m
	}
	T = x
n:
	U = S
	f = 0
o:
	if u(T) <= u(f) {
		goto g
	}
	V = 255
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+f)), 0, 1))))
	if U&V != br&V {
		goto g
	}
	y = 1
	o = f + y
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+f+y)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f+y)), 0, 1))))
	if W == bs {
		U = W
		f = o
		goto o
	}
	z = e + o
	A = c + o
	g = o
f:
	q = l - g
	if q != 0 {
		goto p
	}
	aq = 0
q:
	ab = g - l + 8
	ar = aq
r:
	as = ar << 8
	ac = ab + -1
	if ac != 0 {
		ab = ac
		ar = as
		goto r
	}
	t = as
s:
	r = n - g
	if r != 0 {
		goto t
	}
	au = 0
u:
	ah = g - n + 8
	av = au
v:
	aw = av << 8
	ai = ah + -1
	if ai != 0 {
		ah = ai
		av = aw
		goto v
	}
	H = aw
w:
	if H == t {
		aC = d(1)
		goto x
	}
	s = k - g
	if s != 0 {
		goto y
	}
	ay = 0
z:
	an = g - k + 8
	az = ay
A:
	aA = az << 8
	ao = an + -1
	if ao != 0 {
		an = ao
		az = aA
		goto A
	}
	aB = aA
B:
	aC = base.F64_div(base.F64_convert_i64_u(aB-t), base.F64_convert_i64_u(H-t))
x:
	Fn9016(m, h)
	a = m.M
	Fn9016(m, e)
	a = m.M
	Fn9016(m, c)
	a = m.M
	return aC
d:
	bp = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9016(m, c)
	a = m.M
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
e:
	bo = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9016(m, e)
	a = m.M
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto d
b:
	bn = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9016(m, h)
	a = m.M
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto e
k:
	x = l
	goto l
m:
	T = n
	goto n
g:
	z = e + f
	A = c + f
	g = f
	goto f
p:
	X = 8
	if u(q) < u(X) {
		goto C
	}
	Y = X
D:
	C = h + g
	Z = Y
	ap = 0
E:
	bw = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	F = ap<<8 | bw
	aa = Z + -1
	if aa != 0 {
		C = C + 1
		Z = aa
		ap = F
		goto E
	}
	if 8 <= u(q) {
		t = F
		goto s
	}
	aq = F
	goto q
C:
	Y = q
	goto D
t:
	ad = 8
	if u(r) < u(ad) {
		goto F
	}
	ae = ad
G:
	D = z
	af = ae
	at = 0
H:
	bx = j(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	G = at<<8 | bx
	ag = af + -1
	if ag != 0 {
		D = D + 1
		af = ag
		at = G
		goto H
	}
	if 8 <= u(r) {
		H = G
		goto w
	}
	au = G
	goto u
F:
	ae = r
	goto G
y:
	aj = 8
	if u(s) < u(aj) {
		goto I
	}
	ak = aj
J:
	al = ak
	E = A
	ax = 0
K:
	by = j(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	J = ax<<8 | by
	am = al + -1
	if am != 0 {
		al = am
		E = E + 1
		ax = J
		goto K
	}
	if 8 <= u(s) {
		aB = J
		goto B
	}
	ay = J
	goto z
I:
	ak = s
	goto J
}
func Fn19332(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, k, K, at, au, av, L, aw, ax, N, O, ay, az, P, Q, aA i
	var aB, R, aC, aD, aE, S, aF, aG, l, aH, aI, T, aJ, aK, aL, aM i
	var aN, U, aO, aP, aQ, aR, w, aS, V, aT, aU, aV, aW, g, aX, aY i
	var aZ, n, h, a0, W, a1, X, x, a2, a3, Y, a4, a5, a6, a7, o i
	var a8, y, a9, z, d, ba, q, bb, A, bc, Z, C, aa, bd, ab, be i
	var bf, ac, bg, r, bh, D, bi, E, e, bj, s, bk, F, bl, ad, G i
	var ae, bm, af, bn, bo, ag, bp, bq, br, ah, bs, ai, bt, bu, aj, bv i
	var bw, ak, bx, by, bz, al, bA, bB, bC, bD, am, bE, bF, an, bG, bH i
	var bI, bJ, H, bK, bL, bM, bN, bO, ao, bP, bQ, t, bR, bS, ap, bT i
	var bU, bV, f, aq, bW, bX, bY, c i
	var bZ, b0, b1, ar, b2, b3 j
	_, _, _, _ = a8, bb, bh, bk
	as = m.G0
	k = as - 16
	m.G0 = k
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, K, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1200, 4)))
	if L == 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch aw {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
d:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1476, 4)))
	if aM != 0 {
		goto o
	}
	b1 = *J(p.Add(a, v(u(l0))+744))
	Fn20688(m, l0+392, b1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+24))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, U)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto p
	}
o:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 1))) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4))) = w
	aS = 1
	*B(p.Add(a, v(u(l0))+1482)) = b(aS)
	V = *I(p.Add(a, v(u(l0))+28))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 36, 4)))
	m.T0[aU].(func(*base.Module, i))(m, V)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 1))) = b(aW)
	g = l0 + 392
	aX = i(*B(p.Add(a, v(u(l0))+732)))
	if aX != 0 {
		n = w
		goto q
	}
	aY = Fn20684(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
q:
	h = l0 + 40
	a0 = i(*B(p.Add(a, v(u(l0))+380)))
	if a0 != 0 {
		x = n
		goto r
	}
	W = Fn20684(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if u(W) < u(n) {
		goto s
	}
	X = W
t:
	x = X
r:
	a2 = *I(p.Add(a, v(u(l0))+1468))
	a3 = *I(p.Add(a, v(u(l0))+1460))
	Y = a3 + x
	if u(Y) <= u(a2) {
		goto j
	}
	a4 = Fn28751(m, l0+1456, Y, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = x
	Fn52178(m, 1037, 0, k)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
p:
	c = 1
b:
	m.G0 = k + 16
	return c
a:
	return 0
c:
	aq = *I(p.Add(a, v(u(l0))+28))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 36, 4)))
	m.T0[bX].(func(*base.Module, i))(m, aq)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	c = f
	goto b
f:
	c = 0
	goto b
i:
	N = *I(p.Add(a, v(u(l0))+12))
	if N == 0 {
		goto d
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	b0 = *J(p.Add(a, v(u(l0))+16))
	if bZ != b0 {
		goto d
	}
	*J(p.Add(a, v(u(l0))+1440)) = 0
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 1))) = b(O)
	*I(p.Add(a, v(u(l0))+2624)) = O
	*I(p.Add(a, v(u(l0))+1424)) = -1
	ay = *I(p.Add(a, v(u(l0))+1484))
	if ay != 2 {
		goto e
	}
	az = *I(p.Add(a, v(u(l0))+1252))
	P = *I(p.Add(a, v(u(l0))+1244))
	if P < 0 {
		goto u
	}
	Q = P
v:
	if Q != 0 {
		goto e
	}
	aA = *I(p.Add(a, v(u(l0))+1488))
	if aA != 0 {
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	if aB == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = 6
	goto f
n:
	ax = *I(p.Add(a, v(u(l0))+1416))
	if ax != 0 {
		goto d
	}
	goto i
e:
	*I(p.Add(a, v(u(l0))+8)) = 0
	R = *I(p.Add(a, v(u(l0))+28))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 36, 4)))
	m.T0[aD].(func(*base.Module, i))(m, R)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+28))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	l = m.T0[aG].(func(*base.Module, i) i)(m, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	aI = i(*B(p.Add(a, v(u(l0))+1480)))
	if aI&1 == 0 {
		c = l
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+28))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 32, 4)))
	m.T0[aK].(func(*base.Module, i))(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = l
	goto b
u:
	Q = az
	goto v
s:
	X = n
	goto t
j:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	a8 = base.B2i32(o < 0)
	if o < 0 {
		goto w
	}
	y = o
x:
	if y == 0 {
		goto k
	}
	a9 = *I(p.Add(a, v(u(h))+8))
	if o < 0 {
		goto y
	}
	z = l0 + 48
z:
	d = z
A:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = *I(p.Add(a, v(u(d))+8))
	bb = base.B2i32(q < 0)
	if q < 0 {
		goto B
	}
	A = q
C:
	if A == 0 {
		goto g
	}
	bc = *I(p.Add(a, v(u(d))+12))
	if q < 0 {
		goto D
	}
	Z = d + 12
E:
	C = Z + 4
	aa = A << 3
F:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bd == 255 {
		goto G
	}
	ab = aa + -8
	if ab == 0 {
		goto g
	}
	C = C + 8
	aa = ab
	goto F
H:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = *I(p.Add(a, v(u(g))+4))
	bh = base.B2i32(r < 0)
	if r < 0 {
		goto I
	}
	D = r
J:
	if D == 0 {
		goto l
	}
	bi = *I(p.Add(a, v(u(g))+8))
	if r < 0 {
		goto K
	}
	E = l0 + 400
L:
	e = E
M:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = *I(p.Add(a, v(u(e))+8))
	bk = base.B2i32(s < 0)
	if s < 0 {
		goto N
	}
	F = s
O:
	if F == 0 {
		goto h
	}
	bl = *I(p.Add(a, v(u(e))+12))
	if s < 0 {
		goto P
	}
	ad = e + 12
Q:
	G = ad + 4
	ae = F << 3
R:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if bm == 255 {
		goto S
	}
	af = ae + -8
	if af == 0 {
		goto h
	}
	G = G + 8
	ae = af
	goto R
k:
	goto H
w:
	y = a7
	goto x
y:
	z = a9
	goto z
g:
	ac = d + 80
	if ac != z+y*80 {
		d = ac
		goto A
	}
	goto k
B:
	A = ba
	goto C
D:
	Z = bc
	goto E
G:
	be = *I(p.Add(a, u(d)))
	bf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(be)), 1691, 1))) = b(bf)
	goto g
T:
	bp = *I(p.Add(a, v(u(l0))+1416))
	if bp == 0 {
		goto U
	}
	Fn14374(m, l0+1408, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
U:
	ar = 0
	*J(p.Add(a, v(u(l0))+1432)) = ar
	*I(p.Add(a, v(u(l0))+1424)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1440)), 0, 8))) = ar
	b2 = *J(p.Add(a, v(u(l0))+744))
	Fn20688(m, h, b2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = 1
	bs = *I(p.Add(a, v(u(l0))+1476))
	if bs != ah {
		goto V
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	ai = *I(p.Add(a, v(u(l0))+28))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	aj = m.T0[bu].(func(*base.Module, i) i)(m, ai)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aj != 0 {
		goto m
	}
	bw = i(*B(p.Add(a, v(u(l0))+1480)))
	if bw&1 == 0 {
		goto m
	}
	ak = *I(p.Add(a, v(u(l0))+28))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 32, 4)))
	m.T0[by].(func(*base.Module, i))(m, ak)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
m:
	if aj == 0 {
		goto W
	}
	f = 1
	goto c
l:
	goto T
I:
	D = bg
	goto J
K:
	E = bi
	goto L
h:
	ag = e + 80
	if ag != E+D*80 {
		e = ag
		goto M
	}
	goto l
N:
	F = bj
	goto O
P:
	ad = bl
	goto Q
S:
	bn = *I(p.Add(a, u(e)))
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 1691, 1))) = b(bo)
	goto h
V:
	bM = Fn19328(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		c = ah
		goto b
	}
	bO = *I(p.Add(a, v(u(l0))+8))
	if bO == 6 {
		goto f
	}
	ao = *I(p.Add(a, v(u(l0))+28))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	t = m.T0[bQ].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto b
	}
	bS = i(*B(p.Add(a, v(u(l0))+1480)))
	if bS&1 == 0 {
		c = t
		goto b
	}
	ap = *I(p.Add(a, v(u(l0))+28))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 32, 4)))
	m.T0[bU].(func(*base.Module, i))(m, ap)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c = t
	goto b
W:
	al = *I(p.Add(a, v(u(l0))+28))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 12, 4)))
	bC = m.T0[bB].(func(*base.Module, i) i)(m, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	switch bC + 1 {
	case 0:
		goto X
	default:
	case 2:
		f = 1
		goto c
	}
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2629, 1))) = b(am)
	b3 = *J(p.Add(a, v(u(l0))+744))
	Fn20688(m, g, b3)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+8))
	if bF != 6 {
		goto Y
	}
Z:
	f = 0
	goto c
Y:
	an = *I(p.Add(a, v(u(l0))+24))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, an)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		f = am
		goto c
	}
	H = Fn19328(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if H != 0 {
		f = H
		goto c
	}
	bL = *I(p.Add(a, v(u(l0))+8))
	if bL == 6 {
		f = H
		goto c
	}
	goto f
X:
	*I(p.Add(a, v(u(l0))+8)) = 6
	goto Z
}
func Fn19761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, d, ae, C, D, E, F, af, ag, e, ah, ai, aj, G, K, ak i
	var al, n, am, L, an, ao, o, N, q, O, P, Q, ap, R, aq, ar i
	var as, r, at, S, au, av, k, s, l, t, w, aw, x, ax, T, ay i
	var az, U, aA, aB, c, aC, g, y, aD, aE, aF, aG, aH, V, aI, aJ i
	var W, aK, aL, X, aM, aN, Y, aO, aP, z, aQ, aR, Z, f i
	var aa, ab, ac, A, aS j
	_ = aE
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C == D {
		goto c
	}
	E = C - D
	if u(E) < 4 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ae
	F = 0
	Fn52178(m, 1582, F, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	f = F
a:
	m.G0 = d + 32
	return f
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 952, ag, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	switch E + -1 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	if e == 0 {
		f = e
		goto a
	}
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aa
	ai = *I(p.Add(a, v(u(l3))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	G = 2
	K = *I(p.Add(a, v(u(l3))+24))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<(uint(G)%32)+i(u(K)>>6)&67108860)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+K&255<<(uint(G)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = al
	n = Fn19389(m, e, l1, d+8, d+28)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		L = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 946, 1))) = b(L)
		*H(p.Add(a, v(u(n))+944)) = h(L)
		*I(p.Add(a, u(n))) = 10850892
		f = e
		goto a
	}
b:
	return 0
f:
	if e == 0 {
		f = e
		goto a
	}
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ac
	au = *I(p.Add(a, v(u(l3))+20))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = au + av<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+l&x<<(uint(k)%32))), 0, 4)))
	T = l + 1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(T)>>(uint(t)%32))&w)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+T&x<<(uint(k)%32))), 0, 4)))
	U = l + k
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(U)>>(uint(t)%32))&w)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+U&x<<(uint(k)%32))), 0, 4)))
	c = Fn19406(m, e, d+8, ax, az, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(g)
	*I(p.Add(a, v(u(c))+212)) = g
	y = 15060140
	*I(p.Add(a, v(u(c))+208)) = y
	A = 0
	*J(p.Add(a, v(u(c))+200)) = A
	*B(p.Add(a, v(u(c))+196)) = b(g)
	*I(p.Add(a, v(u(c))+192)) = g
	*I(p.Add(a, v(u(c))+188)) = y
	*J(p.Add(a, v(u(c))+180)) = A
	*B(p.Add(a, v(u(c))+176)) = b(g)
	*I(p.Add(a, v(u(c))+172)) = g
	*I(p.Add(a, v(u(c))+168)) = y
	*J(p.Add(a, v(u(c))+160)) = A
	*I(p.Add(a, u(c))) = 10035672
	aD = *I(p.Add(a, v(u(c))+128))
	aE = Fn17274(m, c+220, l1, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto g
	}
	aP = 245
	*B(p.Add(a, v(u(c))+98)) = b(aP)
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 936, 4))) = z
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 16044356
	aQ = 31
	*B(p.Add(a, v(u(c))+104)) = b(aQ)
	*I(p.Add(a, v(u(c))+80)) = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 946, 1))) = b(z)
	*H(p.Add(a, v(u(c))+944)) = h(z)
	*I(p.Add(a, u(c))) = 10850892
	aR = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if aR&4096 != 0 {
		goto h
	}
	Z = 3
i:
	*I(p.Add(a, v(u(c))+52)) = Z
	f = e
	goto a
e:
	if e == 0 {
		f = e
		goto a
	}
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ab
	an = *I(p.Add(a, v(u(l3))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	N = an + ao<<(uint(o)%32)
	q = *I(p.Add(a, v(u(l3))+24))
	O = q + 1
	P = 6
	Q = 67108860
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(O)>>(uint(P)%32))&Q)), 0, 4)))
	R = 255
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+O&R<<(uint(o)%32))), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(q)>>(uint(P)%32))&Q)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+q&R<<(uint(o)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = as
	*I(p.Add(a, v(u(d))+24)) = aq
	r = Fn19549(m, e, l1, d+8, d+28, d+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 946, 1))) = b(S)
	*H(p.Add(a, v(u(r))+944)) = h(S)
	*I(p.Add(a, u(r))) = 10850892
	f = e
	goto a
g:
	aG = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	if aH != 1 {
		goto j
	}
	V = 0
	*I(p.Add(a, v(u(c))+212)) = V
	*B(p.Add(a, v(u(c))+216)) = b(V)
	aI = *I(p.Add(a, v(u(c))+200))
	Fn9058(m, aI)
	a = m.M
	*J(p.Add(a, v(u(c))+200)) = 0
j:
	aJ = i(*B(p.Add(a, v(u(c))+196)))
	if aJ != 1 {
		goto k
	}
	W = 0
	*I(p.Add(a, v(u(c))+192)) = W
	*B(p.Add(a, v(u(c))+196)) = b(W)
	aK = *I(p.Add(a, v(u(c))+180))
	Fn9058(m, aK)
	a = m.M
	*J(p.Add(a, v(u(c))+180)) = 0
k:
	aL = i(*B(p.Add(a, v(u(c))+176)))
	if aL != 1 {
		goto l
	}
	X = 0
	*I(p.Add(a, v(u(c))+172)) = X
	*B(p.Add(a, v(u(c))+176)) = b(X)
	aM = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, aM)
	a = m.M
	*J(p.Add(a, v(u(c))+160)) = 0
l:
	*I(p.Add(a, u(c))) = 9948048
	aN = i(*B(p.Add(a, v(u(c))+40)))
	if aN != 1 {
		goto m
	}
	Y = 0
	*I(p.Add(a, v(u(c))+36)) = Y
	*B(p.Add(a, v(u(c))+40)) = b(Y)
	aO = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aO)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
m:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto b
h:
	Z = 1
	goto i
}
func Fn22280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, f, ab, g, aB, G, ac, h, ad, ae, k, af, H, aC, K, ag i
	var aD, l, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, ah, aN, ai, aj i
	var n, aO, L, ak, o, al, am, q, an, N, aP, O, aQ, e, aR, aS i
	var aT, aU, aV, aW, aX, P, r, aY, Q, ao, s, ap, aq, t, ar, R i
	var aZ, T, U, a0, w, a1, a2, a3, a4, a5, a6, a7, x, a8, V, as i
	var y, at, au, z, av, W, a9, X, ba, A, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, C, bk, Y, aw, D, ax, ay, E, az, Z, bl, aa, bm i
	var F, bn, bo, bp, bq, br, bs, bt, bu, bv, c i
	var bw j
	_, _, _ = aL, bi, bu
	aA = m.G0
	f = aA - 16
	m.G0 = f
	ab = l0 + 8
	g = Fn9646(m, f+4, 10267258)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = l0 + 12
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if ac == 0 {
		goto c
	}
	h = ac
	ad = G
h:
	ae = Fn28863(m, h, h+16, g)
	a = m.M
	if ae != 0 {
		goto i
	}
	k = h
j:
	if ae != 0 {
		goto k
	}
	af = 0
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+af)), 0, 4)))
	if H != 0 {
		h = H
		ad = k
		goto h
	}
	if k == G {
		goto c
	}
	aC = Fn28863(m, H, g, k+16)
	a = m.M
	if aC == 0 {
		K = k
		goto m
	}
c:
	K = G
m:
	ag = l0 + 12
	if K != ag {
		goto n
	}
	l = 0
o:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aE {
		goto p
	}
	aF = *I(p.Add(a, u(g)))
	aG = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
p:
	d = 1
	if l == 0 {
		c = d
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 5 {
		c = d
		goto b
	}
	aL = Fn9696(m, l1+12, l+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ah = 0
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if ai < ah {
		goto q
	}
	aj = ai
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))) = b(base.B2i32(aj == 0))
	n = Fn9646(m, f+4, 10267264)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = l0 + 12
	ak = *I(p.Add(a, v(u(ab))+4))
	if ak == 0 {
		goto d
	}
	o = ak
	al = L
s:
	am = Fn28863(m, o, o+16, n)
	a = m.M
	if am != 0 {
		goto t
	}
	q = o
u:
	if am != 0 {
		goto v
	}
	an = 0
w:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o+an)), 0, 4)))
	if N != 0 {
		o = N
		al = q
		goto s
	}
	if q == L {
		goto d
	}
	aP = Fn28863(m, N, n, q+16)
	a = m.M
	if aP == 0 {
		O = q
		goto x
	}
d:
	O = L
x:
	if O == ag {
		e = ah
		goto y
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	e = aQ
y:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aR {
		goto z
	}
	aS = *I(p.Add(a, u(n)))
	aT = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
z:
	if e == 0 {
		c = d
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 6 {
		c = d
		goto b
	}
	P = e + 8
	r = Fn9646(m, f+4, 10267273)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Q = e + 12
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if ao == 0 {
		goto e
	}
	s = ao
	ap = Q
A:
	aq = Fn28863(m, s, s+16, r)
	a = m.M
	if aq != 0 {
		goto B
	}
	t = s
C:
	if aq != 0 {
		goto D
	}
	ar = 0
E:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+ar)), 0, 4)))
	if R != 0 {
		s = R
		ap = t
		goto A
	}
	if t == Q {
		goto e
	}
	aZ = Fn28863(m, R, r, t+16)
	a = m.M
	if aZ == 0 {
		T = t
		goto F
	}
e:
	T = Q
F:
	U = e + 12
	if T != U {
		goto G
	}
	w = 0
H:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a1 {
		goto I
	}
	a2 = *I(p.Add(a, u(r)))
	a3 = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
I:
	if w == 0 {
		c = d
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, w)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 3 {
		c = d
		goto b
	}
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l1))+24)) = bw
	x = Fn9646(m, f+4, 10267283)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	V = e + 12
	as = *I(p.Add(a, v(u(P))+4))
	if as == 0 {
		goto f
	}
	y = as
	at = V
J:
	au = Fn28863(m, y, y+16, x)
	a = m.M
	if au != 0 {
		goto K
	}
	z = y
L:
	if au != 0 {
		goto M
	}
	av = 0
N:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y+av)), 0, 4)))
	if W != 0 {
		y = W
		at = z
		goto J
	}
	if z == V {
		goto f
	}
	a9 = Fn28863(m, W, x, z+16)
	a = m.M
	if a9 == 0 {
		X = z
		goto O
	}
f:
	X = V
O:
	if X != U {
		goto P
	}
	A = 0
Q:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bb {
		goto R
	}
	bc = *I(p.Add(a, u(x)))
	bd = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
R:
	if A == 0 {
		c = d
		goto b
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, A)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 5 {
		c = d
		goto b
	}
	bi = Fn9696(m, l1+32, A+8)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = Fn9646(m, f+4, 10267288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Y = e + 12
	aw = *I(p.Add(a, v(u(P))+4))
	if aw == 0 {
		goto g
	}
	D = aw
	ax = Y
S:
	ay = Fn28863(m, D, D+16, C)
	a = m.M
	if ay != 0 {
		goto T
	}
	E = D
U:
	if ay != 0 {
		goto V
	}
	az = 0
W:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D+az)), 0, 4)))
	if Z != 0 {
		D = Z
		ax = E
		goto S
	}
	if E == Y {
		goto g
	}
	bl = Fn28863(m, Z, C, E+16)
	a = m.M
	if bl == 0 {
		aa = E
		goto X
	}
g:
	aa = Y
X:
	if aa != U {
		goto Y
	}
	F = 0
Z:
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bn {
		goto aa
	}
	bo = *I(p.Add(a, u(C)))
	bp = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
aa:
	if F == 0 {
		c = d
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, F)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 5 {
		c = d
		goto b
	}
	bu = Fn9696(m, l1+44, F+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = f + 16
	return c
a:
	return 0
i:
	k = ad
	goto j
k:
	af = 4
	goto l
n:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	l = aD
	goto o
q:
	aj = aN
	goto r
t:
	q = al
	goto u
v:
	an = 4
	goto w
B:
	t = ap
	goto C
D:
	ar = 4
	goto E
G:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	w = a0
	goto H
K:
	z = at
	goto L
M:
	av = 4
	goto N
P:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	A = ba
	goto Q
T:
	E = ax
	goto U
V:
	az = 4
	goto W
Y:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	F = bm
	goto Z
}
func Fn23634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, c, ak, al, A, am, an, ao, ap, C, f, aq, ar, g, as, q i
	var D, at, d, e, E, h, F, au, G, av, aw, k, ax, ay, r, H i
	var K, L, l, N, az, aA, O, aB, s, aC, aD, t, P, Q, aE, w i
	var aF, aG, aH, R, aI, S, x, n, aJ, aK, T, y, U, V, aL, aM i
	var aN, aO, W, aP, o, aQ, aR, aS, aT, X, Y, Z, aU, aV, aW i
	var aa, aX, aY, ab, ac, ad, ae, aZ, af, a0, ag, ah, z, ai, a1, a2 j
	var a3 j
	_, _ = aS, aV
	aj = m.G0
	c = aj - 48
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if al != 0 {
		ab = aa
		goto k
	}
	A = Fn9012(m, 24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn23618(m, A, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+28)) = an
	aY = *J(p.Add(a, v(u(l0))+16))
	ab = aY
k:
	C = base.I32_wrap_i64(aa)
	f = i(u(C)>>4) & 31
	*J(p.Add(a, v(u(l0))+16)) = ab | 2199023255552
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = base.I32_wrap_i64(j(v(ac)>>9)) & 1073741823
	if ac&496 != 48 {
		g = ak
		goto m
	}
	aq = Fn23494(m, l1, c+44)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = aq
m:
	if 31 < u(f) {
		goto d
	}
	if i(1)<<(uint(f)%32)&-2147483424 == 0 {
		goto d
	}
	Fn23635(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	ad = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ad | 2199023255552
	q = 0
	D = *I(p.Add(a, v(u(l0))+28))
	if D == q {
		d = q
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	if at == 0 {
		d = q
		goto e
	}
	d = base.I32_wrap_i64(j(v(ad)>>9)) & 1073741823
e:
	e = *I(p.Add(a, v(u(c))+44))
	E = e + 5
	h = 0
	ae = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ae | 2199023255552
	F = *I(p.Add(a, v(u(l0))+28))
	if F == h {
		k = h
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if au == 0 {
		k = h
		goto b
	}
	G = base.I32_wrap_i64(j(v(ae)>>9)) & 1073741823
	if G == 0 {
		k = h
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+8))
	aw = Fn9478(m, av+G)
	a = m.M
	k = aw + 1
b:
	if u(E) < u(k) {
		goto c
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	if r != 0 {
		goto n
	}
	H = ax
o:
	K = E << 1
	L = 256
	if u(L) < u(K) {
		goto p
	}
	l = L
q:
	N = l + d
	az = Fn52207(m, ay, H, N+9, 8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = az + 9
	*I(p.Add(a, v(u(l0))+8)) = O
	if l == 0 {
		goto r
	}
	base.MemoryFill(m, O+d, i(255), l)
r:
	aB = *I(p.Add(a, v(u(l0))+8))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aB+N+-1)), 0, 1))) = b(s)
	aC = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+d)), 0, 4))) = s
	aZ = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = aZ & -9
	aD = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+4))
	if t == s {
		goto f
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	if af&496 != 48 {
		goto f
	}
	*J(p.Add(a, v(u(t))+16)) = af & -457
f:
	if d == 0 {
		goto c
	}
	if r == aD {
		goto c
	}
	P = 0
	if f != 31 {
		w = P
		goto g
	}
	a0 = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = a0 | 2199023255552
	Q = *I(p.Add(a, v(u(l0))+28))
	if Q == 0 {
		w = P
		goto g
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	w = aE
g:
	Fn23617(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+8))
	Fn23538(m, l0, aG, w)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	R = 0
	aI = *I(p.Add(a, v(u(l0))+8))
	if d != 0 {
		goto s
	}
	S = 4
t:
	if f != 31 {
		goto u
	}
	x = 0
v:
	n = aI + d + x
	if C&448 != 64 {
		y = n
		U = R
		goto w
	}
	aJ = *I(p.Add(a, v(u(l1))+16))
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 4))) = i(u(aJ)>>4) & 31
	T = 5
	y = n + T
	U = T
w:
	if e == 0 {
		goto x
	}
	base.MemoryCopy(m, y, g, e)
x:
	V = x + e + U
	if V == 0 {
		goto y
	}
	ag = *J(p.Add(a, v(u(l0))+16))
	ah = 9
	*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_u((V+base.I32_wrap_i64(j(v(ag)>>(uint(ah)%64))))&1073741823)<<(uint(ah)%64) | ag&-4947802324481
y:
	*I(p.Add(a, v(u(c))+8)) = 10277712
	*I(p.Add(a, v(u(c))+16)) = y
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(c))+32)) = aL
	z = *J(p.Add(a, v(u(l1))+16))
	if base.I32_wrap_i64(j(v(z)>>9))&1073741823 == e {
		ai = z
		goto z
	}
	ai = z&-4947802324481 | base.I64_extend_i32_u(e&1073741823)<<9
z:
	*I(p.Add(a, v(u(c))+12)) = l0
	*J(p.Add(a, v(u(c))+24)) = ai | 8
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 108, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, l0, c+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	a1 = *J(p.Add(a, v(u(c))+24))
	if a1&496 != 48 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+28))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	o = Fn23546(m, W, aP+-1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if X == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = o
A:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	if Y == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = o
i:
	if f == 31 {
		goto B
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = aU + 1
B:
	a3 = *J(p.Add(a, v(u(l1))+16))
	if a3&496 != 48 {
		goto j
	}
	if g == 0 {
		goto j
	}
	Fn9058(m, g+-9)
	a = m.M
j:
	aV = Fn23508(m, c+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.G0 = c + 48
	return
l:
	ap = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, A, 24)
	a = m.M
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
a:
	return
n:
	H = r + -9
	goto o
p:
	l = K
	goto q
s:
	S = R
	goto t
u:
	x = S
	goto v
h:
	aR = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = Fn23508(m, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
}
func Fn23975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, w, Q, ap, aq, ar, R, S, r, as, d, e, at, au, av, aw i
	var E, ax, ay, az, g, T, U, V, aA, x, W, aB, q, y, f, aC i
	var aD, aE, aF, X, Y, Z, aG, aH, F, aI, aJ, b, G, aK, h, aL i
	var aM, aN, aO, aP, aa, aQ, k, ab, aR, aS, aT, aU, aV, aW, ac, H i
	var z, aX, A, c, aY, aZ, a0, a1, K, a2, a3, ad, ae, C, a4, a5 i
	var a6, af, ag, ah, a7, a8, L, ai, a9, N, O, l, s, n, ba, bb i
	var bc, bd, aj, ak, o, be, bf, bg, bh, P, bi, al, bj, bk, bl, bm i
	var am, bn, D, bo, bp, t i
	var bq, an, br j
	_, _ = aV, bl
	ao = m.G0
	w = ao - 16
	m.G0 = w
	if l1 != 0 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if ap != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 44, 4))) = 1
	aq = Fn43760(m, l0, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = base.B2i32(aq != 0)
f:
	m.G0 = w + 16
	return t
o:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if R != 0 {
		goto r
	}
	S = 1
	r = Fn13858(m, l0+4, l2<<2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if r == 0 {
		t = S
		goto f
	}
	if l1 == 0 {
		U = r
		goto s
	}
	d = l1
	e = r
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if at != 0 {
		g = e
		goto c
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if au&1 != 0 {
		g = e
		goto c
	}
	av = *I(p.Add(a, v(u(d))+120))
	aw = *I(p.Add(a, v(u(d))+156))
	if av|aw != 0 {
		g = e
		goto c
	}
	E = *I(p.Add(a, v(u(d))+100))
	if E == 0 {
		g = e
		goto c
	}
	ax = i(*B(p.Add(a, v(u(d))+568)))
	if ax != 1 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 332, 4)))
	if az != 0 {
		g = e
		goto c
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = E
	g = e + 4
c:
	T = *I(p.Add(a, v(u(d))+4))
	if T != 0 {
		d = T
		e = g
		goto t
	}
	U = g
s:
	V = Fn23134(m, l0, r, (U-r)>>2, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = V
	if V == 0 {
		t = S
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if W == 0 {
		D = x
		goto k
	}
	aB = *I(p.Add(a, v(u(x))+4))
	if aB == 32 {
		D = x
		goto k
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	y = 2
	if l1 == 0 {
		l = q
		s = y
		goto g
	}
	if l1 == q {
		l = q
		s = y
		goto g
	}
	f = l1
v:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	if aC != 0 {
		goto h
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1070, 1))))
	if aD&1 != 0 {
		goto h
	}
	aE = *I(p.Add(a, v(u(f))+120))
	aF = *I(p.Add(a, v(u(f))+156))
	if aE|aF != 0 {
		goto h
	}
	X = *I(p.Add(a, v(u(f))+100))
	if X == 0 {
		goto h
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 368, 8))) = bq
	Y = *I(p.Add(a, v(u(l0))+1024))
	if Y != 0 {
		goto w
	}
	Z = 0
x:
	aG = Fn23977(m, l0, Z, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto y
	}
h:
	F = *I(p.Add(a, v(u(f))+4))
	if F == 0 {
		l = q
		s = y
		goto g
	}
	if F != q {
		f = F
		goto v
	}
	l = q
	s = y
g:
	if l == 0 {
		goto z
	}
	n = l
A:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if ba != 0 {
		goto i
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1070, 1))))
	if bb&1 != 0 {
		goto i
	}
	bc = *I(p.Add(a, v(u(n))+120))
	bd = *I(p.Add(a, v(u(n))+156))
	if bc|bd != 0 {
		goto i
	}
	aj = *I(p.Add(a, v(u(n))+100))
	if aj == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 368, 8))) = 0
i:
	ak = *I(p.Add(a, v(u(n))+4))
	if ak != 0 {
		n = ak
		goto A
	}
	o = l
B:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	if be != 0 {
		goto d
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1070, 1))))
	if bf&1 != 0 {
		goto d
	}
	bg = *I(p.Add(a, v(u(o))+120))
	bh = *I(p.Add(a, v(u(o))+156))
	if bg|bh != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(o))+100))
	if P == 0 {
		goto d
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 1676, 4)))
	if bi == 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(P))+4))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 260, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, al, 45)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
d:
	am = *I(p.Add(a, v(u(o))+4))
	if am != 0 {
		o = am
		goto B
	}
z:
	*I(p.Add(a, v(u(l0))+64)) = s
	bn = *I(p.Add(a, v(u(l0))+1024))
	D = bn
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4))) = 1
	bo = Fn43760(m, l0, l1)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		t = base.B2i32(bo != 0)
		goto f
	}
a:
	return 0
l:
	t = 1
	goto f
r:
	if l1 == 0 {
		goto p
	}
	if R&-3 != 1 {
		goto p
	}
	b = l1
C:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if G == 0 {
		goto q
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 609, 1))))
	if aK != 0 {
		k = 1
		goto b
	}
	h = 0
	aL = *I(p.Add(a, v(u(b))+144))
	aM = *I(p.Add(a, v(u(b))+172))
	if base.B2i32(aL != h)&base.B2i32(aM == h) != 0 {
		k = h
		goto b
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1070, 1))))
	if aN&1 != 0 {
		k = h
		goto b
	}
	aO = *I(p.Add(a, v(u(b))+120))
	if aO != 0 {
		k = h
		goto b
	}
	aP = *I(p.Add(a, v(u(b))+432))
	if aP == 1 {
		k = h
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+196))
	if aa == 0 {
		k = h
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 608, 1))))
	k = aQ
b:
	if k&1 == 0 {
		goto q
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 320, 4)))
	m.T0[aS].(func(*base.Module, i))(m, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(G))+4))
	aV = Fn14789(m, aU, l0, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
q:
	ac = *I(p.Add(a, v(u(b))+4))
	if ac != 0 {
		b = ac
		goto C
	}
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	if z != 0 {
		goto D
	}
	A = 0
E:
	if l1 == 0 {
		N = H
		O = z
		goto m
	}
	if l1 == A {
		N = H
		O = z
		goto m
	}
	c = l1
F:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if aY != 0 {
		goto e
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1070, 1))))
	if aZ&1 != 0 {
		goto e
	}
	a0 = *I(p.Add(a, v(u(c))+120))
	a1 = *I(p.Add(a, v(u(c))+156))
	if a0|a1 != 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(c))+100))
	if K == 0 {
		goto e
	}
	a2 = *I(p.Add(a, v(u(l0))+64))
	if a2 < 2 {
		goto j
	}
	a3 = *I(p.Add(a, v(u(c))+436))
	if a3 < 6 {
		goto j
	}
	ad = *I(p.Add(a, v(u(l0))+48))
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	C = ad
G:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ae != a4 {
		goto n
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 368, 8)))
	if an == 0 {
		goto n
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 368, 8)))
	if br == an {
		goto n
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = a5
	Fn52178(m, 1442, 0, w)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto l
y:
	aI = *I(p.Add(a, v(u(l0))+56))
	Fn23139(m, l0, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
	goto l
w:
	Z = Y + 4
	goto x
D:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = aX
	goto E
m:
	if O == 0 {
		D = N
		goto k
	}
	l = A
	s = 3
	goto g
H:
	ai = *I(p.Add(a, v(u(l0))+1024))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	N = ai
	O = a9
	goto m
e:
	L = *I(p.Add(a, v(u(c))+4))
	if L == 0 {
		goto I
	}
	if L != A {
		c = L
		goto F
	}
I:
	goto H
j:
	ag = *I(p.Add(a, v(u(l0))+1024))
	if ag != 0 {
		goto J
	}
	ah = 0
K:
	a7 = Fn23977(m, l0, ah, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto l
	}
	goto e
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if af != 0 {
		C = af
		goto G
	}
	goto j
J:
	ah = ag + 4
	goto K
}
func Fn26771(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, O, P, s, Q, t, e, w, d, R, x, T, U, V, W i
	var X, Y, Z, y, aa, ab, ac, ad, ae, af, ag, z, ah, ai, A, aj i
	var ak, al, n, am, an, ao, ap, aq, ar, C, as, at, au, av, aw, ax i
	var D, ay, az, E, aA, aB, aC, o, aD, aE, aF, f, F, aG, aH, q i
	var aI, aJ, aK, aL, aM, aN, l, aO, aP, G, aQ, aR, aS, aT, aU, aV i
	var H, aW, aX, K, aY, g, aZ, a0, r, a1, a2, a3, h i
	var L, a4, a5 j
	N = m.G0
	c = N - 112
	m.G0 = c
	O = m.G1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if P != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	Q = *I(p.Add(a, v(u(l0))+8))
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(t)
	*B(p.Add(a, v(u(c))+84)) = b(t)
	e = 0
	*I(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*I(p.Add(a, v(u(c))+72)) = e
	w = 15060140
	*I(p.Add(a, v(u(c))+68)) = w
	L = 0
	*J(p.Add(a, v(u(c))+60)) = L
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+48)) = w
	*J(p.Add(a, v(u(c))+40)) = L
	d = Fn16395(m, c+8, Q, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	x = 0
	T = Fn17338(m, l0+12, x, 903962, c+60, c+40, c+80, x, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	if T != 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l0))+8))
	W = Fn17406(m, s, V, c+80, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	if W != 0 {
		goto i
	}
	ap = i(*B(p.Add(a, v(u(l0))+16)))
	if ap != 1 {
		goto j
	}
	aq = 1
	*B(p.Add(a, v(u(l0))+17)) = b(aq)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9975824
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if ar != 1 {
		goto k
	}
	C = *I(p.Add(a, v(u(d))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 6944, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	*I(p.Add(a, v(u(C))+v(k[15]))) = at
k:
	au = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < au {
		goto l
	}
	av = *I(p.Add(a, v(u(d))+8))
	aw = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, av, aw&2147483647)
	a = m.M
l:
	ax = i(*B(p.Add(a, v(u(c))+56)))
	if ax != 1 {
		goto m
	}
	D = 0
	*I(p.Add(a, v(u(c))+52)) = D
	*B(p.Add(a, v(u(c))+56)) = b(D)
	ay = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, ay)
	a = m.M
m:
	az = i(*B(p.Add(a, v(u(c))+76)))
	if az != 1 {
		goto n
	}
	E = 0
	*I(p.Add(a, v(u(c))+72)) = E
	*B(p.Add(a, v(u(c))+76)) = b(E)
	aA = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aA)
	a = m.M
n:
	aB = i(*B(p.Add(a, v(u(c))+104)))
	if aB != 1 {
		goto a
	}
	aC = i(*B(p.Add(a, v(u(c))+84)))
	if aC&1 != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+80))
	if o == 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	m.T0[aE].(func(*base.Module, i))(m, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
a:
	f = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if F == 0 {
		goto o
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aG&aH == 0 {
		goto b
	}
	l = 1
e:
	aO = l & 1
	*B(p.Add(a, v(u(l0))+4)) = b(aO)
	h = 0
c:
	m.G0 = c + 112
	return h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9975824
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if aP != 1 {
		goto p
	}
	G = *I(p.Add(a, v(u(d))+20))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6944, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	*I(p.Add(a, v(u(G))+v(k[15]))) = aR
p:
	aS = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < aS {
		goto q
	}
	aT = *I(p.Add(a, v(u(d))+8))
	aU = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
q:
	aV = i(*B(p.Add(a, v(u(c))+56)))
	if aV != 1 {
		goto r
	}
	H = 0
	*I(p.Add(a, v(u(c))+52)) = H
	*B(p.Add(a, v(u(c))+56)) = b(H)
	aW = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aW)
	a = m.M
r:
	aX = i(*B(p.Add(a, v(u(c))+76)))
	if aX != 1 {
		goto s
	}
	K = 0
	*I(p.Add(a, v(u(c))+72)) = K
	*B(p.Add(a, v(u(c))+76)) = b(K)
	aY = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aY)
	a = m.M
s:
	g = 1
	aZ = i(*B(p.Add(a, v(u(c))+104)))
	if aZ != g {
		h = g
		goto c
	}
	a0 = i(*B(p.Add(a, v(u(c))+84)))
	if a0&1 != 0 {
		h = g
		goto c
	}
	r = *I(p.Add(a, v(u(c))+80))
	if r == 0 {
		h = g
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	m.T0[a2].(func(*base.Module, i))(m, r)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	h = g
	goto c
g:
	af = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if ag != 1 {
		goto t
	}
	z = 0
	*I(p.Add(a, v(u(c))+52)) = z
	*B(p.Add(a, v(u(c))+56)) = b(z)
	ah = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, ah)
	a = m.M
t:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if ai != 1 {
		goto u
	}
	A = 0
	*I(p.Add(a, v(u(c))+72)) = A
	*B(p.Add(a, v(u(c))+76)) = b(A)
	aj = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aj)
	a = m.M
u:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if ak != 1 {
		goto f
	}
	al = i(*B(p.Add(a, v(u(c))+84)))
	if al&1 != 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(c))+80))
	if n == 0 {
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	m.T0[an].(func(*base.Module, i))(m, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
f:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
d:
	return 0
h:
	Y = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9975824
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if Z != 1 {
		goto v
	}
	y = *I(p.Add(a, v(u(d))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6944, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(y))+v(k[15]))) = ab
v:
	ac = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < ac {
		goto w
	}
	ad = *I(p.Add(a, v(u(d))+8))
	ae = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto g
b:
	aM = *I(p.Add(a, v(u(l0))+12))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 106, 1))))
	l = aN
	goto e
o:
	q = 1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aI != q {
		goto x
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	if aJ == 0 {
		goto b
	}
	l = q
	goto e
x:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 1690, 1))))
	if aL != 0 {
		l = q
		goto e
	}
	goto b
	goto b
}
func Fn27084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, ag, ah, z, ai, aj, d, ak, j, al, am, A, an, ao, f i
	var ap, B, aq, c, ar, C, k, D, as, at, E, au, av, l, aw, ax i
	var ay, F, az, aA, n, aB, aC, aD, G, aE, aF, aG, aH, g, H, aI i
	var J, h, e, aJ, aK, K, aL, aM, L, aN, aO, aP, aQ, o, aR, aS i
	var aT, aU, aV, N, aW, aX, q, aY, aZ, a0, a1, a2, r, a3, a4, a5 i
	var O, P, Q, a6, R, a7, a8, a9, ba, bb, bc, T, bd, be, s, bf i
	var bg, bh, bi, bj, t, bk, bl, bm, U, V, bn, bo, bp, bq, br, bs i
	var bt, bu, W, X, bv, bw, bx, by, bz, bA, bB, Y, bC, bD, bE, Z i
	var bF, bG, w, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP, bQ, aa, bR i
	var bS, y, bT, bU, bV, ab, ac, ad, bW, ae i
	_, _ = aq, aI
	af = m.G0
	b = af - 96
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-148)), 0, 4)))
	z = l0 + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 112, 4)))
	d = m.T0[aj].(func(*base.Module, i) i)(m, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-148)), 0, 4)))
	A = l0 + am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 112, 4)))
	f = m.T0[ao].(func(*base.Module, i) i)(m, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aq = base.B2i32(d != f)
	if d != f {
		goto g
	}
	if j == B {
		e = j
		goto c
	}
g:
	c = j
d:
	ar = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k != 0 {
		goto h
	}
	D = ar
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+-48)), 0, 4)))
	E = D + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	l = m.T0[av].(func(*base.Module, i) i)(m, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ay < 0 {
		goto j
	}
	F = l
k:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 36, 4)))
	n = m.T0[aA].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if aD < 0 {
		goto l
	}
	G = n
m:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, C, F, G)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		e = c
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	H = c + 4
	aI = base.B2i32(c == g)
	if c == g {
		goto n
	}
	J = H
o:
	if c == g {
		goto p
	}
	h = H
q:
	if d != f {
		c = h
		goto d
	}
	if J != B {
		c = h
		goto d
	}
	e = h
c:
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+-148)), 0, 4)))
	K = l0 + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 112, 4)))
	L = m.T0[aM].(func(*base.Module, i) i)(m, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d != L {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if e != aO {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 36, 4)))
	o = m.T0[aQ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+-48)), 0, 4)))
	N = l1 + aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	q = m.T0[aX].(func(*base.Module, i) i)(m, N)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	a0 = *I(p.Add(a, u(q)))
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 92, 4)))
	r = m.T0[a2].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if aZ < 0 {
		goto r
	}
	O = q
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = O
	if aT < 0 {
		goto t
	}
	P = o
u:
	*I(p.Add(a, u(b))) = P
	if a5 < 0 {
		goto v
	}
	Q = r
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = Q
	Fn52178(m, 3734, 0, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	ae = 1
x:
	m.G0 = b + 96
	return ae
a:
	return 0
h:
	D = k + 32
	goto i
j:
	F = ax
	goto k
l:
	G = aC
	goto m
n:
	J = g
	goto o
p:
	h = c
	goto q
f:
	ae = 0
	goto x
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 200, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, R+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto y
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+-48)), 0, 4)))
	T = l1 + bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	s = m.T0[be].(func(*base.Module, i) i)(m, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	bh = *I(p.Add(a, u(s)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 36, 4)))
	t = m.T0[bj].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if bg < 0 {
		goto z
	}
	U = s
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = U
	if bm < 0 {
		goto B
	}
	V = t
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = V
	Fn52178(m, 3733, 0, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
r:
	O = a0
	goto s
t:
	P = aS
	goto u
v:
	Q = a4
	goto w
y:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 372, 4)))
	if bo == 0 {
		goto f
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 20, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn27063(m, b+72, br)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto b
	}
	W = *I(p.Add(a, u(e)))
	if W != 0 {
		goto D
	}
	X = 0
E:
	bv = Fn27063(m, b+48, X)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	bx = *I(p.Add(a, v(u(l3))+372))
	by = m.T0[bx].(func(*base.Module, i, i, i) i)(m, b+72, b+48, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto f
	}
	bA = *I(p.Add(a, u(l2)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 20, 4)))
	Y = m.T0[bB].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+-48)), 0, 4)))
	Z = Y + bE
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 20, 4)))
	w = m.T0[bG].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	bK = *I(p.Add(a, u(l2)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 36, 4)))
	x = m.T0[bL].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	bO = *I(p.Add(a, u(x)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+-48)), 0, 4)))
	aa = l1 + bQ
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 20, 4)))
	y = m.T0[bS].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if bN < 0 {
		goto F
	}
	ab = x
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = ab
	if bJ < 0 {
		goto H
	}
	ac = w
I:
	*I(p.Add(a, v(u(b))+32)) = ac
	if bV < 0 {
		goto J
	}
	ad = y
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = ad
	Fn52178(m, 3780, 0, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
z:
	U = bh
	goto A
B:
	V = bl
	goto C
D:
	X = W + 32
	goto E
F:
	ab = bO
	goto G
H:
	ac = bI
	goto I
J:
	ad = bU
	goto K
}
func Fn28626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aj, b, z, ak, al, am, an, ao, c, o, h, j, q, A, r, C i
	var D, E, ap, F, aq, ar, as, at, G, au, av, aw, ax, K, ay, az i
	var aA, aB, L, aC, aD, aE, aF, N, aG, aH, aI, aJ, O, aK, aL, aM i
	var aN, e, aO, aP, f, P, aQ, Q, aR, aS, aT, aU, aV, aW, aX, aY i
	var s, k, l, t, R, w, S, T, U, aZ, x, V, a0, a1, a2, W i
	var a3, a4, n, X, a5, a6, a7, g, Y, Z, aa, a8, a9, ba, bb, bc i
	var ab, ac, ad, bd, be, bf, bg, bh, ae, af, ag, ah, bi, y, ai, bj i
	var bk, bl, bm, bn, d i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, am, ao, aS, aT, aV, a9, ba, bc, be, bf, bh, bk, bl, bn
	aj = m.G0
	b = aj - 48
	m.G0 = b
	if l4 != 0 {
		goto h
	}
	z = 2000
	if l0 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = z
	ak = *I(p.Add(a, base.MemoryEA(m, 14841824, 0, 4)))
	al = Fn9472(m, l0+85, ak)
	a = m.M
	am = Fn9472(m, l0+597, 1081172)
	a = m.M
j:
	d = 1
b:
	m.G0 = b + 48
	return d
h:
	base.MemoryFill(m, l4, i(0), i(84))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if l2&512 == 0 {
		goto k
	}
	o = 0
	h = o
	j = o
	q = o
l:
	A = b + h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	if r != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
	C = j
	D = q
n:
	E = h + 4
	if E != 32 {
		h = E
		j = C
		q = D
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aq = Fn52155(m, l1, ap, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4))) = aq
	as = *I(p.Add(a, v(u(l3))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	au = Fn52155(m, l1, at, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l4))+16)) = au
	aw = *I(p.Add(a, v(u(l3))+4))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ay = Fn52155(m, l1, ax, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l4))+8)) = ay
	aA = *I(p.Add(a, v(u(l3))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aC = Fn52155(m, l1, aB, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l4))+12)) = aC
	aE = *I(p.Add(a, v(u(l3))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aG = Fn52155(m, l1, aF, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = aG
	aI = *I(p.Add(a, v(u(l3))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aK = Fn52155(m, l1, aJ, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4))) = F
	*I(p.Add(a, v(u(l4))+4)) = aK
	*I(p.Add(a, v(u(l4))+52)) = G
	*I(p.Add(a, v(u(l4))+48)) = L
	*I(p.Add(a, v(u(l4))+44)) = K
	*I(p.Add(a, v(u(l4))+40)) = O
	*I(p.Add(a, v(u(l4))+36)) = N
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if aM != 12 {
		goto o
	}
	aN = *I(p.Add(a, v(u(l3))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4)))
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 72, 4))) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 4)))
	*I(p.Add(a, v(u(l4))+28)) = aP
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 76, 4))) = f
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 2))))
	*I(p.Add(a, v(u(l4))+64)) = P
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))))
	*I(p.Add(a, v(u(l4))+68)) = aQ
	if 9 < u(f) {
		goto p
	}
	if f != 7 {
		goto e
	}
p:
	if f == 246 {
		goto e
	}
	if f != 13 {
		goto c
	}
e:
	*I(p.Add(a, v(u(l4))+64)) = P | 32768
c:
	y = 0
	*I(p.Add(a, v(u(l4))+32)) = y
	*I(p.Add(a, v(u(l4))+24)) = y
	d = y
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = z
	an = *I(p.Add(a, base.MemoryEA(m, 14841824, 0, 4)))
	ao = Fn9472(m, 18366176, an)
	a = m.M
	goto j
d:
	ai = 2027
	if l0 == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ai
	bj = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	bk = Fn9472(m, l0+85, bj)
	a = m.M
	bl = Fn9472(m, l0+597, 1081172)
	a = m.M
r:
	d = 1
	goto b
k:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if aW == 0 {
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aX == 0 {
		goto d
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if aY == 0 {
		goto d
	}
	s = 0
	k = s
	l = s
	t = s
s:
	R = b + k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	if w != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 0
	S = l
	T = t
u:
	U = k + 4
	if U != 24 {
		k = U
		l = S
		t = T
		goto s
	}
	aZ = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	V = Fn52155(m, l1, aZ, x)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4))) = V
	*I(p.Add(a, v(u(l4))+8)) = V
	a1 = *I(p.Add(a, v(u(l3))+4))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	a3 = Fn52155(m, l1, a2, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = a3
	n = *I(p.Add(a, v(u(l3))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 2, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4))) = a5 | a6<<16
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 4))) = x
	*I(p.Add(a, v(u(l4))+44)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 52, 8))) = 0
	Y = 9359917
	*I(p.Add(a, v(u(l4))+20)) = Y
	*I(p.Add(a, v(u(l4))+16)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 76, 4))) = g
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l2&4 == 0 {
		goto v
	}
	if Z == 3 {
		goto w
	}
	aa = 2027
	if l0 == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = aa
	a8 = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	a9 = Fn9472(m, l0+85, a8)
	a = m.M
	ba = Fn9472(m, l0+597, 1081172)
	a = m.M
y:
	d = 1
	goto b
m:
	if j == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = r + (j ^ -1)
z:
	C = r
	D = A
	goto n
a:
	return 0
o:
	Q = 2027
	if l0 == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = Q
	aR = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	aS = Fn9472(m, l0+85, aR)
	a = m.M
	aT = Fn9472(m, l0+597, 1081172)
	a = m.M
B:
	d = 1
	goto b
A:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = Q
	aU = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	aV = Fn9472(m, 18366176, aU)
	a = m.M
	goto B
t:
	if l == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = w + (l ^ -1)
C:
	S = w
	T = R
	goto u
f:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*I(p.Add(a, v(u(l4))+68)) = bi
	if 9 < u(g) {
		goto D
	}
	if g != 7 {
		goto g
	}
D:
	if g == 246 {
		goto g
	}
	if g != 13 {
		goto c
	}
g:
	*I(p.Add(a, v(u(l4))+64)) = ag | 32768
	goto c
v:
	if Z == 2 {
		goto E
	}
	ad = 2027
	if l0 == 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ad
	bd = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	be = Fn9472(m, l0+85, bd)
	a = m.M
	bf = Fn9472(m, l0+597, 1081172)
	a = m.M
G:
	d = 1
	goto b
w:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	*I(p.Add(a, v(u(l4))+64)) = ac
	ag = ac
	ah = ab + 2
	goto f
x:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = aa
	bb = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	bc = Fn9472(m, 18366176, bb)
	a = m.M
	goto y
E:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	*I(p.Add(a, v(u(l4))+64)) = af
	ag = af
	ah = ae + 1
	goto f
F:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = ad
	bg = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	bh = Fn9472(m, 18366176, bg)
	a = m.M
	goto G
q:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = ai
	bm = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	bn = Fn9472(m, 18366176, bm)
	a = m.M
	goto r
}
func Fn28648(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, c, b, s, t, X, g, l, n, Y, Z, aa, w, x, y, d i
	var ab, z, f, ac, ad, ae, af, ag, A, ah, ai, aj, ak, al, am, o i
	var an, ao, q, C, D, ap, aq, ar, as, r, at, au, E, av, F, aw i
	var G, ax, ay, az, aA, aB, K, aC, aD, aE, aF, L, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, N, aT, aU, aV, O, aW, aX i
	var aY, aZ, a0, P, a1, Q, R, T, a2, a3, a4, a5, a6, U, V, e i
	var a7 j
	_, _, _, _, _, _, _, _, _, _, _ = aj, ak, aJ, aK, aP, aS, aU, aY, a3, a4, a6
	W = m.G0
	c = W - 64
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 896, 4)))
	if s != 0 {
		g = s
		goto e
	}
	t = Fn28607(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+896)) = t
	g = t
e:
	l = *I(p.Add(a, v(u(b))+16))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*I(p.Add(a, v(u(b))+700)) = n
	if n == 10 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 10
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14841852, 4)))
	Fn28603(m, b, 2007, 1081172, Z, c+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Y
b:
	m.G0 = c + 64
	return e
a:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	x = l + 1
	y = Fn9478(m, x)
	a = m.M
	d = x + y
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 4))) = d + 5
	*I(p.Add(a, v(u(b))+680)) = ab
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4))) = z
	*I(p.Add(a, v(u(l0))+432)) = 9
	f = l + w
	if u(f) < u(d+15) {
		goto g
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	*I(p.Add(a, v(u(b))+696)) = ac
g:
	if u(f) < u(d+32) {
		o = z
		goto c
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	*I(p.Add(a, v(u(b))+712)) = ad
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 2))))
	*I(p.Add(a, v(u(b))+708)) = ae
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 2))))
	ag = *I(p.Add(a, v(u(b))+696))
	*I(p.Add(a, v(u(b))+696)) = af<<16 | ag
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if -1 < A {
		o = A
		goto c
	}
	*I(p.Add(a, v(u(b))+80)) = 2027
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 14841932, 4)))
	aj = Fn9465(m, b+85, ai)
	a = m.M
	ak = 0
	al = i(*H(p.Add(a, k[16])))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(al)
	am = *I(p.Add(a, k[17]))
	*I(p.Add(a, v(u(b))+597)) = am
	e = ah
	goto b
c:
	an = Fn28619(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		e = 0
		goto b
	}
	q = b + 624
	C = b + 612
	D = b + 632
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18366160, 4)))
	ar = *I(p.Add(a, v(u(l0))+40))
	as = Fn9478(m, ar)
	a = m.M
	r = 1
	at = *I(p.Add(a, v(u(l0))+4))
	au = Fn9478(m, at)
	a = m.M
	E = *I(p.Add(a, v(u(l0))+24))
	if E == ap {
		F = r
		goto h
	}
	av = Fn9478(m, E)
	a = m.M
	F = av + 1
h:
	aw = *I(p.Add(a, v(u(b))+16))
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = b + 628
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = d - aw + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = au + r
	*I(p.Add(a, v(u(c))+8)) = C
	*I(p.Add(a, v(u(c))+4)) = as + r
	*I(p.Add(a, u(c))) = D
	ax = Fn52147(m, aq, G, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
	az = 0
	aA = *I(p.Add(a, k[18]))
	aB = *I(p.Add(a, v(u(l0))+8))
	K = Fn52209(m, aA, aB, az)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+616)) = K
	if K == 0 {
		goto d
	}
	aD = 0
	aE = *I(p.Add(a, k[18]))
	aF = *I(p.Add(a, v(u(l0))+12))
	L = Fn52209(m, aE, aF, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+620)) = L
	if L != 0 {
		goto i
	}
d:
	*I(p.Add(a, v(u(b))+80)) = 2008
	aH = 0
	aI = *I(p.Add(a, k[19]))
	aJ = Fn9465(m, b+85, aI)
	a = m.M
	aK = 0
	aL = i(*H(p.Add(a, k[16])))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(aL)
	aM = *I(p.Add(a, k[17]))
	*I(p.Add(a, v(u(b))+597)) = aM
	e = aH
	goto b
i:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aO = *I(p.Add(a, v(u(l0))+40))
	aP = Fn9465(m, aN, aO)
	a = m.M
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = Fn9465(m, aQ, aR)
	a = m.M
	N = *I(p.Add(a, v(u(l0))+24))
	if N == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aU = Fn9465(m, aT, N)
	a = m.M
k:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn9058(m, aV)
	a = m.M
	O = 0
	*I(p.Add(a, v(u(g))+4)) = O
	aW = *I(p.Add(a, v(u(b))+628))
	aX = *I(p.Add(a, v(u(b))+16))
	aY = Fn9465(m, aW, aX+1)
	a = m.M
	aZ = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(b))+688)) = aZ
	if u(f) < u(d+45) {
		goto l
	}
	a0 = *I(p.Add(a, v(u(l0))+436))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = a7
	P = d + 24
	*I(p.Add(a, v(u(l0))+436)) = P
	a1 = i(*B(p.Add(a, v(u(b))+698)))
	if a1&8 == 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+432)) = o
	Q = P + o
	*I(p.Add(a, v(u(l0))+440)) = Q
	if u(Q) <= u(f) {
		goto n
	}
	R = 0
	*I(p.Add(a, v(u(l0))+436)) = R
	U = R
	V = 9359917
o:
	*I(p.Add(a, v(u(l0))+440)) = V
	*I(p.Add(a, v(u(l0))+432)) = U
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 15999
	e = 1
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
	goto k
m:
	U = w - y + -25
	V = 441596
	goto o
l:
	T = 2027
	if b == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+80)) = T
	a2 = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	a3 = Fn9472(m, b+85, a2)
	a = m.M
	a4 = Fn9472(m, b+597, 1081172)
	a = m.M
q:
	e = O
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = T
	a5 = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	a6 = Fn9472(m, 18366176, a5)
	a = m.M
	goto q
}
func Fn29128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, e, aB, Y, aC, aD, aE, Z, aF, aa, aG, d, aH, aI, aJ, aK i
	var ab, c, ac, ad, aL, aM, ae, aN, o, w, af, x, y, z, q, ag i
	var ah, aO, ai, A, aj, C, D, E, r, ak, al, aP, am, aQ, F, aR i
	var an, aS, aT, ao, aU, aV, f, aW, ap, aX, n, s, aY, aZ, a0, aq i
	var a1, g, a2, a3, G, ar, a4, H, as, h, at, K, a5, a6, a7, au i
	var l, a8, L, N, a9, ba, O, av, t, aw, P, ax, Q, bb, R, S i
	var bc, T, V, bd, be, bf, bg, bh, bi, bj, W, ay, bk, bl, az, bm i
	var bn, bo, bp, bq, br, bs, X, bt, bu i
	var bv, bw, bx j
	_, _, _, _ = aD, bh, bk, bu
	aA = m.G0
	e = aA - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = 0
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aB&15 != 0 {
		goto j
	}
	Y = 0
	aC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(Y), base.Ui32(i(10))))
	if aC == Y {
		goto k
	}
j:
	aD = Fn9547(m, l0, 0)
	a = m.M
k:
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(aE)
	*I(p.Add(a, v(u(l0))+92)) = 499
	*I(p.Add(a, v(u(l0))+100)) = 70170
	Z = 0
	aF = *I(p.Add(a, v(u(l0))+28))
	if Z < aF {
		X = Z
		goto b
	}
	aa = Fn9012(m, 9272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = Fn24075(m, aa, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto l
	}
	Fn29123(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4500, 4))) = 29
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6224, 4))) = 8
	aK = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aK+544)), 0, 4)))
	if ab == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 2184, 4))) = 29
m:
	c = *I(p.Add(a, v(u(d))+v(k[20])))
	ac = 228328
	ad = 61366
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aM != 1 {
		goto n
	}
	ae = 0
	*I(p.Add(a, v(u(c))+72)) = ae
	*B(p.Add(a, v(u(c))+76)) = b(ae)
	aN = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aN)
	a = m.M
n:
	o = 0
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*I(p.Add(a, v(u(c))+72)) = o
	*I(p.Add(a, v(u(c))+64)) = o
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = aL
	w = Fn9478(m, ac)
	a = m.M
	if w == o {
		goto o
	}
	af = 95
	if u(w) < u(af) {
		goto p
	}
	x = af
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = x
	y = ac
	z = x
	q = c + 100
r:
	if z == 0 {
		goto s
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ag)
	ah = 1
	if ag != 0 {
		y = y + ah
		z = z + -1
		q = q + ah
		goto r
	}
d:
	A = Fn9478(m, ad)
	a = m.M
	if A == 0 {
		goto t
	}
	aj = 255
	if u(A) < u(aj) {
		goto u
	}
	C = aj
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = C
	D = C
	E = ad
	r = c + 564
w:
	if D == 0 {
		goto x
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ak)
	al = 1
	if ak != 0 {
		D = D + -1
		E = E + al
		r = r + al
		goto w
	}
e:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(aQ)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if F == 0 {
		goto f
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4260, 4)))
	if aR != c {
		goto f
	}
	an = 1
	base.AtomicStore32_8(m, F, i(9081), an)
	aS = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, aS, i(9082), an)
f:
	aT = 0
	ao = *I(p.Add(a, k[21]))
	aU = Fn9478(m, ao)
	a = m.M
	aV = *I(p.Add(a, k[22]))
	f = *I(p.Add(a, v(u(d))+v(k[20])))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 1))))
	if aW != 1 {
		goto y
	}
	ap = 0
	*I(p.Add(a, v(u(f))+72)) = ap
	*B(p.Add(a, v(u(f))+76)) = b(ap)
	aX = *I(p.Add(a, v(u(f))+60))
	Fn9058(m, aX)
	a = m.M
y:
	n = 0
	*B(p.Add(a, v(u(f))+76)) = b(n)
	*I(p.Add(a, v(u(f))+72)) = n
	*I(p.Add(a, v(u(f))+64)) = aU
	*I(p.Add(a, v(u(f))+60)) = ao
	*I(p.Add(a, v(u(f))+68)) = aV
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6232, 1))) = b(n)
	*B(p.Add(a, v(u(d))+1716)) = b(n)
	s = Fn52206(m, 8, n)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = l0
	*I(p.Add(a, u(s))) = d
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+28)) = 1
	aZ = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 18367200, 4)))
	aq = Fn61424(m, a0, aZ, e+28, 17704384, 16117, s)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aq
	if aq == 0 {
		X = aT
		goto b
	}
	g = Fn9626(m, e+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = 0
	ar = Fn64572(m, a3, 65536, G, G)
	a = m.M
	if ar == G {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 1
z:
	a4 = *I(p.Add(a, u(g)))
	H = 0
	as = Fn64572(m, a4, 2, H, H)
	a = m.M
	if as == H {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 10049
A:
	h = 0
B:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[23]))), 0, 1))))
	if at == 47 {
		goto g
	}
	if at == 92 {
		goto g
	}
	h = h + -1
	goto B
b:
	bt = 0
	*B(p.Add(a, v(u(l0))+108)) = b(bt)
	*I(p.Add(a, v(u(l0))+96)) = 572
	*I(p.Add(a, v(u(l0))+104)) = 70170
	bu = Fn9550(m, l0)
	a = m.M
	m.G0 = e + 32
	return X
l:
	aI = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, aa, 9272)
	a = m.M
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
a:
	return 0
o:
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = ai
	*B(p.Add(a, v(u(c))+100)) = b(ai)
	goto d
p:
	x = w
	goto q
s:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aO)
	goto d
t:
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = am
	*B(p.Add(a, v(u(c))+564)) = b(am)
	goto e
u:
	C = A
	goto v
x:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aP)
	goto e
g:
	K = 0
	if h != -5 {
		l = K
		goto c
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[24]))), 0, 1))))
	if a5 != 112 {
		l = K
		goto c
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[25]))), 0, 1))))
	if a6 != 108 {
		l = K
		goto c
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[26]))), 0, 1))))
	if a7 == 95 {
		goto C
	}
	au = 0
D:
	l = au
c:
	if l == 0 {
		goto h
	}
	a8 = *I(p.Add(a, u(g)))
	L = 0
	N = Fn64572(m, a8, 512, L, L)
	a = m.M
	if N == L {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = l
	a9 = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = a9
h:
	ba = *I(p.Add(a, u(g)))
	O = 0
	av = Fn64572(m, ba, 128, O, O)
	a = m.M
	if av == O {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 557
E:
	t = 35
F:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[27]))), 0, 1))))
	if aw == 47 {
		goto i
	}
	if aw == 92 {
		goto i
	}
	P = -1
	ax = t + P
	if ax != P {
		t = ax
		goto F
	}
	Q = P
G:
	bb = *I(p.Add(a, u(g)))
	R = 0
	S = Fn64572(m, bb, 64, R, R)
	a = m.M
	if S == R {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 34 - Q
	*I(p.Add(a, u(S))) = Q + 508540
H:
	bc = *I(p.Add(a, u(g)))
	T = 0
	V = Fn64572(m, bc, 256, T, T)
	a = m.M
	if V == T {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 5
	*I(p.Add(a, u(V))) = 70170
I:
	bd = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(e))) = bd
	be = Fn9627(m, g, 10049, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto J
	}
	bx = j(*I(p.Add(a, u(l1))))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	W = 0
	ay = Fn64572(m, bj, 16, W, W)
	a = m.M
	if ay == W {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = bx
K:
	bk = Fn9629(m, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+v(k[28]))) = 349723
	az = Fn24124(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	Fn28731(m, bn+5216)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+28)) = 0
	bp = *I(p.Add(a, v(u(az))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 5216, 4))) = 0
	bq = *I(p.Add(a, u(d)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4)))
	m.T0[br].(func(*base.Module, i))(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9058(m, s)
	a = m.M
	X = 1
	goto b
C:
	au = 305676
	goto D
J:
	bg = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	bh = Fn9629(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
i:
	Q = t
	goto G
}
func Fn34149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var c4, b, c5, b7, bi, c6, c7, b8, bj, c8, c9, b9, bk, da, db, ca i
	var bl, dc, dd, ad, bm, de, S, ae, cb, df, af, bn, dg, T, ag, cc i
	var dh, ah, bo, di, U, ai, cd, dj, aj, bp, dk, dl, ak, bq, dm, dn i
	var al, br, do, ce, bs, cf, cg, aH, am, aI, dp, an, bt, dq, bu, ch i
	var ci, aJ, ao, aK, dr, ap, bv, ds, dt, aq, bw, du, dv, ar, bx, dw i
	var cj, by, ck, cl, aL, as, aM, dx, at, bz, dy, bA, cm, cn, aN, au i
	var aO, bB, co, cp, aP, av, aQ, dz, aw, bC, dA, dB, ax, bD, dC, dD i
	var ay, bE, dE i
	var dF, dG, cq, dH, Y, bF, Z, dI, dJ, dK, dL, aR, I, K, w, bG d
	var x, cr, cs, dM, dN, ct, cu, bH, h, aa, dO, dP, dQ, dR, aS, L d
	var N, y, bI, z, cv, cw, dS, dT, cx, cy, bJ, k, ab, dU, dV, dW d
	var dX, aT, O, P, A, bK, B, cz, cA, dY, dZ, cB, cC, bL, F, d0 d
	var aU, aV, d1, d2, d3, d4, Q, ac, d5, aW, aX, d6, d7, d8, d9, C d
	var ea, aY, aZ, eb, ec, ed, ee, e, bM, bN, az, ef, eg, eh, aA, ei d
	var bO, f, ej, a0, a1, ek, el, em, en, c, E, cD, aB, eo, ep, eq d
	var aC, er, bP, g, es, a2, a3, et, eu, ev, ew, q, ex, a4, a5, ey d
	var ez, eA, eB, R, eC, a6, a7, eD, eE, eF, eG, l, bQ, cE, aD, eH d
	var eI, eJ, aE, eK, bR, n, eL, a8, a9, eM, eN, eO, eP, o, G, eQ d
	var eR, eS, aF, eT, bS, r, bT, cF, bU, H, eU, eV, eW, aG, eX, bV d
	var s, t, eY, ba, bb, eZ, e0, e1, e2, V, e3, bc, bd, e4, e5, e6 d
	var e7, W, cG, cH, e8, e9, fa, cI, fb, fc, cJ, fd, fe, ff, bW, cK d
	var cL, fg, be, bf, fh, fi, fj, fk, X, fl, bX, fm, cM, cN, cO, bg d
	var cP, cQ, bh, bY, cR, cS, bZ, cT, cU, b0, cV, b1 d
	var cW, cX, cY, cZ, b2, c0, b3, c1, b4, c2, b5, c3, b6 j
	c4 = m.G0
	b = c4 - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 4609753056924675352
	c5 = m.G0
	b7 = 16
	bi = c5 - b7
	m.G0 = bi
	c6 = Fn29441(m, l0, b+40, bi+15)
	a = m.M
	m.G0 = bi + b7
	if c6 != 0 {
		goto t
	}
	c7 = m.G0
	b8 = 16
	bj = c7 - b8
	m.G0 = bj
	c8 = Fn29441(m, l1, b+40, bj+15)
	a = m.M
	m.G0 = bj + b8
	if c8 != 0 {
		goto t
	}
	dF = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, v(u(b))+32)) = base.F64_neg(dF)
	c9 = m.G0
	b9 = 16
	bk = c9 - b9
	m.G0 = bk
	da = Fn29441(m, l0, b+32, bk+15)
	a = m.M
	m.G0 = bk + b9
	if da != 0 {
		goto t
	}
	dG = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, v(u(b))+24)) = base.F64_neg(dG)
	db = m.G0
	ca = 16
	bl = db - ca
	m.G0 = bl
	dc = Fn29441(m, l1, b+24, bl+15)
	a = m.M
	m.G0 = bl + ca
	if dc != 0 {
		b1 = d(0)
		goto A
	}
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	Y = base.F64_div(base.F64_sub(cq, dH), cq)
	bF = base.F64_sub(d(1), Y)
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	dd = m.G0
	ad = dd - 16
	m.G0 = ad
	bm = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(Z))>>32)) & 2147483647
	if 1072243195 < u(bm) {
		goto K
	}
	if u(bm) < 1044381696 {
		aR = Z
		goto u
	}
	dI = Fn11988(m, Z, d(0), 0)
	a = m.M
	aR = dI
u:
	m.G0 = ad + 16
	I = base.F64_mul(bF, aR)
	cW = base.I64_reinterpret_f64(I)
	S = base.I32_wrap_i64(j(v(cW)>>32)) & 2147483647
	if u(S) < 1141899264 {
		goto L
	}
	if base.F64_ne(I, I) != 0 {
		bH = I
		goto v
	}
	h = base.F64_copysign(d(1.5707963267948966), I)
B:
	*D(p.Add(a, v(u(b))+32)) = h
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	df = m.G0
	af = df - 16
	m.G0 = af
	bn = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aa))>>32)) & 2147483647
	if 1072243195 < u(bn) {
		goto M
	}
	if u(bn) < 1044381696 {
		aS = aa
		goto w
	}
	dO = Fn11988(m, aa, d(0), 0)
	a = m.M
	aS = dO
w:
	m.G0 = af + 16
	L = base.F64_mul(bF, aS)
	cX = base.I64_reinterpret_f64(L)
	T = base.I32_wrap_i64(j(v(cX)>>32)) & 2147483647
	if u(T) < 1141899264 {
		goto N
	}
	if base.F64_ne(L, L) != 0 {
		bJ = L
		goto x
	}
	k = base.F64_copysign(d(1.5707963267948966), L)
C:
	*D(p.Add(a, v(u(b))+24)) = k
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	dh = m.G0
	ah = dh - 16
	m.G0 = ah
	bo = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ab))>>32)) & 2147483647
	if 1072243195 < u(bo) {
		goto O
	}
	if u(bo) < 1044381696 {
		aT = ab
		goto y
	}
	dU = Fn11988(m, ab, d(0), 0)
	a = m.M
	aT = dU
y:
	m.G0 = ah + 16
	O = base.F64_mul(bF, aT)
	cY = base.I64_reinterpret_f64(O)
	U = base.I32_wrap_i64(j(v(cY)>>32)) & 2147483647
	if u(U) < 1141899264 {
		goto P
	}
	if base.F64_ne(O, O) != 0 {
		bL = O
		goto z
	}
	F = base.F64_copysign(d(1.5707963267948966), O)
D:
	*D(p.Add(a, v(u(b))+16)) = F
	dj = m.G0
	aj = dj - 16
	m.G0 = aj
	bp = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(bp) {
		goto Q
	}
	if u(bp) < 1044816030 {
		Q = d(1)
		goto f
	}
	d0 = Fn11982(m, h, d(0))
	a = m.M
	Q = d0
f:
	m.G0 = aj + 16
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	dl = m.G0
	ak = dl - 16
	m.G0 = ak
	bq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ac))>>32)) & 2147483647
	if 1072243195 < u(bq) {
		goto R
	}
	if u(bq) < 1045430272 {
		C = ac
		goto g
	}
	d5 = Fn11985(m, ac, d(0), 0)
	a = m.M
	C = d5
g:
	m.G0 = ak + 16
	dn = m.G0
	al = dn - 16
	m.G0 = al
	br = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(br) {
		goto S
	}
	if u(br) < 1045430272 {
		e = h
		goto h
	}
	ea = Fn11985(m, h, d(0), 0)
	a = m.M
	e = ea
h:
	m.G0 = al + 16
	ce = base.F64_lt(h, d(0))
	if ce != 0 {
		goto T
	}
	bM = Q
U:
	bN = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(C, C)))
	az = base.F64_mul(bM, bN)
	if base.F64_eq(az, az)&base.F64_eq(e, e) != 0 {
		goto V
	}
	f = base.F64_add(e, az)
a:
	dp = m.G0
	an = dp - 16
	m.G0 = an
	bt = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bt) {
		goto W
	}
	if u(bt) < 1044816030 {
		c = d(1)
		goto i
	}
	ej = Fn11982(m, f, d(0))
	a = m.M
	c = ej
i:
	m.G0 = an + 16
	E = base.F64_mul(bM, C)
	cD = base.F64_mul(e, C)
	aB = base.F64_sqrt(base.F64_add(base.F64_mul(cD, cD), base.F64_mul(bN, bN)))
	if base.F64_eq(aB, aB)&base.F64_eq(E, E) != 0 {
		goto X
	}
	g = base.F64_add(E, aB)
b:
	dr = m.G0
	ap = dr - 16
	m.G0 = ap
	bv = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bv) {
		goto Y
	}
	if u(bv) < 1045430272 {
		q = g
		goto j
	}
	es = Fn11985(m, g, d(0), 0)
	a = m.M
	q = es
j:
	m.G0 = ap + 16
	dt = m.G0
	aq = dt - 16
	m.G0 = aq
	bw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(bw) {
		goto Z
	}
	if u(bw) < 1044816030 {
		R = d(1)
		goto k
	}
	ex = Fn11982(m, k, d(0))
	a = m.M
	R = ex
k:
	m.G0 = aq + 16
	dv = m.G0
	ar = dv - 16
	m.G0 = ar
	bx = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(bx) {
		goto aa
	}
	if u(bx) < 1045430272 {
		l = k
		goto l
	}
	eC = Fn11985(m, k, d(0), 0)
	a = m.M
	l = eC
l:
	m.G0 = ar + 16
	cj = base.F64_lt(k, d(0))
	if cj != 0 {
		goto ab
	}
	bQ = R
ac:
	cE = base.F64_div(E, bQ)
	aD = base.F64_mul(bQ, base.F64_neg(base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(cE, cE)))))
	if base.F64_eq(aD, aD)&base.F64_eq(l, l) != 0 {
		goto ad
	}
	n = base.F64_add(l, aD)
c:
	dx = m.G0
	at = dx - 16
	m.G0 = at
	bz = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(bz) {
		goto ae
	}
	if u(bz) < 1044816030 {
		o = d(1)
		goto m
	}
	eL = Fn11982(m, n, d(0))
	a = m.M
	o = eL
m:
	m.G0 = at + 16
	G = base.F64_mul(q, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(o, o))))
	if base.F64_eq(o, o)&base.F64_eq(G, G) != 0 {
		goto af
	}
	r = base.F64_add(G, o)
d:
	if ce != 0 {
		goto ag
	}
	bT = d(0)
ah:
	if cj != 0 {
		goto ai
	}
	cF = bT
aj:
	bU = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, c)))
	H = base.F64_mul(q, bU)
	if base.F64_eq(c, c)&base.F64_eq(H, H) != 0 {
		goto ak
	}
	s = base.F64_add(H, c)
e:
	t = base.F64_add(cF, base.F64_sub(s, r))
	dz = m.G0
	aw = dz - 16
	m.G0 = aw
	bC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(bC) {
		goto al
	}
	if u(bC) < 1045430272 {
		V = t
		goto n
	}
	eY = Fn11985(m, t, d(0), 0)
	a = m.M
	V = eY
n:
	m.G0 = aw + 16
	*D(p.Add(a, v(u(b))+8)) = V
	dB = m.G0
	ax = dB - 16
	m.G0 = ax
	bD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(bD) {
		goto am
	}
	if u(bD) < 1044816030 {
		W = d(1)
		goto o
	}
	e3 = Fn11982(m, t, d(0))
	a = m.M
	W = e3
o:
	m.G0 = ax + 16
	*D(p.Add(a, u(b))) = W
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	e8 = Fn11986(m, cH)
	a = m.M
	e9 = Fn11987(m, cG)
	a = m.M
	fa = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	cI = Fn11986(m, fa)
	a = m.M
	fb = Fn11987(m, cH)
	a = m.M
	fc = Fn11986(m, cG)
	a = m.M
	cJ = base.F64_mul(cI, base.F64_mul(fb, fc))
	fd = *D(p.Add(a, u(b)))
	fe = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	ff = Fn11981(m, base.F64_sub(base.F64_mul(cJ, fd), base.F64_mul(cI, base.F64_mul(e8, e9))), base.F64_mul(fe, cJ))
	a = m.M
	bW = base.F64_add(ff, d(3.141592653589793))
	cK = *D(p.Add(a, u(l1)))
	cL = *D(p.Add(a, u(l0)))
	dD = m.G0
	ay = dD - 16
	m.G0 = ay
	bE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if 1072243195 < u(bE) {
		goto an
	}
	if u(bE) < 1045430272 {
		X = F
		goto p
	}
	fg = Fn11985(m, F, d(0), 0)
	a = m.M
	X = fg
p:
	m.G0 = ay + 16
	if base.F64_lt(base.F64_mul(cL, cK), d(0)) == 0 {
		bX = bW
		goto E
	}
	fl = *D(p.Add(a, u(l2)))
	if base.F64_gt(base.F64_mul(base.F64_sub(cK, cL), fl), d(0)) == 0 {
		bX = bW
		goto E
	}
	bX = base.F64_sub(d(3.141592653589793), bW)
E:
	fm = *D(p.Add(a, v(u(b))+16))
	if base.F64_ge(fm, d(0)) != 0 {
		goto ao
	}
	cM = base.F64_neg(Y)
ap:
	cN = base.F64_sub(d(2), Y)
	cO = base.F64_mul(Y, cN)
	bg = d(1)
	cP = base.F64_mul(base.F64_sqrt(base.F64_div(cO, base.F64_sub(bg, cO))), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(q, q))))
	cQ = base.F64_sqrt(base.F64_add(base.F64_mul(cP, cP), bg))
	bh = base.F64_div(base.F64_add(cQ, d(-1)), base.F64_add(cQ, bg))
	bY = base.F64_mul(bh, bh)
	cR = d(-0.25)
	cS = base.F64_div(Y, cN)
	bZ = d(0)
	cT = *D(p.Add(a, v(u(b))+40))
	if base.F64_gt(X, bZ) != 0 {
		goto aq
	}
	cU = base.F64_neg(cT)
ar:
	b0 = base.F64_sub(cU, f)
	if base.F64_gt(b0, d(3.141592653589793)) != 0 {
		goto as
	}
	cV = b0
at:
	b1 = base.F64_sub(bX, base.F64_mul(base.F64_mul(cM, q), base.F64_mul(base.F64_add(base.F64_mul(bY, cR), base.F64_sub(bg, base.F64_mul(base.F64_add(base.F64_mul(cS, d(-0.5)), d(0.5)), bh))), base.F64_add(base.F64_mul(base.F64_mul(bY, d(0.0625)), base.F64_sub(bZ, base.F64_mul(bU, base.F64_add(base.F64_mul(c, d(-4)), base.F64_mul(c, base.F64_mul(c, base.F64_mul(c, d(8)))))))), base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(cS, cR), d(0.25)), bh), base.F64_mul(bY, d(0.125))), base.F64_sub(bZ, base.F64_mul(base.F64_add(c, c), bU))), cV)))))
A:
	m.G0 = b + 48
	return b1
t:
	b1 = d(0)
	goto A
K:
	if !(u(bm) < 2146435072) {
		aR = base.F64_sub(Z, Z)
		goto u
	}
	de = Fn11984(m, Z, ad)
	a = m.M
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	dL = Fn11988(m, dJ, dK, de&1)
	a = m.M
	aR = dL
	goto u
v:
	h = bH
	goto B
L:
	if 1071382527 < u(S) {
		goto au
	}
	if 1044381696 <= u(S) {
		w = I
		ae = -1
		goto q
	}
	bH = I
	goto v
q:
	bG = base.F64_mul(w, w)
	x = base.F64_mul(bG, bG)
	cr = base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cs = base.F64_mul(bG, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(S) {
		goto av
	}
	h = base.F64_sub(w, base.F64_mul(w, base.F64_add(cr, cs)))
	goto B
au:
	K = base.F64_abs(I)
	if 1072889855 < u(S) {
		goto aw
	}
	if 1072037887 < u(S) {
		goto ax
	}
	w = base.F64_div(base.F64_add(base.F64_add(K, K), d(-1)), base.F64_add(K, d(2)))
	ae = 0
	goto q
aw:
	if 1073971199 < u(S) {
		goto ay
	}
	w = base.F64_div(base.F64_add(K, d(-1.5)), base.F64_add(base.F64_mul(K, d(1.5)), d(1)))
	ae = 2
	goto q
ax:
	w = base.F64_div(base.F64_add(K, d(-1)), base.F64_add(K, d(1)))
	ae = 1
	goto q
ay:
	w = base.F64_div(d(-1), K)
	ae = 3
	goto q
av:
	cb = ae << 3
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(cb)), 9826080, 8)))
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(cb)), 9826112, 8)))
	ct = base.F64_sub(dM, base.F64_sub(base.F64_sub(base.F64_mul(w, base.F64_add(cr, cs)), dN), w))
	if cW < 0 {
		goto az
	}
	cu = ct
aA:
	bH = cu
	goto v
az:
	cu = base.F64_neg(ct)
	goto aA
M:
	if !(u(bn) < 2146435072) {
		aS = base.F64_sub(aa, aa)
		goto w
	}
	dg = Fn11984(m, aa, af)
	a = m.M
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	dR = Fn11988(m, dP, dQ, dg&1)
	a = m.M
	aS = dR
	goto w
x:
	k = bJ
	goto C
N:
	if 1071382527 < u(T) {
		goto aB
	}
	if 1044381696 <= u(T) {
		y = L
		ag = -1
		goto r
	}
	bJ = L
	goto x
r:
	bI = base.F64_mul(y, y)
	z = base.F64_mul(bI, bI)
	cv = base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cw = base.F64_mul(bI, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(T) {
		goto aC
	}
	k = base.F64_sub(y, base.F64_mul(y, base.F64_add(cv, cw)))
	goto C
aB:
	N = base.F64_abs(L)
	if 1072889855 < u(T) {
		goto aD
	}
	if 1072037887 < u(T) {
		goto aE
	}
	y = base.F64_div(base.F64_add(base.F64_add(N, N), d(-1)), base.F64_add(N, d(2)))
	ag = 0
	goto r
aD:
	if 1073971199 < u(T) {
		goto aF
	}
	y = base.F64_div(base.F64_add(N, d(-1.5)), base.F64_add(base.F64_mul(N, d(1.5)), d(1)))
	ag = 2
	goto r
aE:
	y = base.F64_div(base.F64_add(N, d(-1)), base.F64_add(N, d(1)))
	ag = 1
	goto r
aF:
	y = base.F64_div(d(-1), N)
	ag = 3
	goto r
aC:
	cc = ag << 3
	dS = *D(p.Add(a, base.MemoryEA(m, v(u(cc)), 9826080, 8)))
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(cc)), 9826112, 8)))
	cx = base.F64_sub(dS, base.F64_sub(base.F64_sub(base.F64_mul(y, base.F64_add(cv, cw)), dT), y))
	if cX < 0 {
		goto aG
	}
	cy = cx
aH:
	bJ = cy
	goto x
aG:
	cy = base.F64_neg(cx)
	goto aH
O:
	if !(u(bo) < 2146435072) {
		aT = base.F64_sub(ab, ab)
		goto y
	}
	di = Fn11984(m, ab, ah)
	a = m.M
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	dW = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	dX = Fn11988(m, dV, dW, di&1)
	a = m.M
	aT = dX
	goto y
z:
	F = bL
	goto D
P:
	if 1071382527 < u(U) {
		goto aI
	}
	if 1044381696 <= u(U) {
		A = O
		ai = -1
		goto s
	}
	bL = O
	goto z
s:
	bK = base.F64_mul(A, A)
	B = base.F64_mul(bK, bK)
	cz = base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cA = base.F64_mul(bK, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(U) {
		goto aJ
	}
	F = base.F64_sub(A, base.F64_mul(A, base.F64_add(cz, cA)))
	goto D
aI:
	P = base.F64_abs(O)
	if 1072889855 < u(U) {
		goto aK
	}
	if 1072037887 < u(U) {
		goto aL
	}
	A = base.F64_div(base.F64_add(base.F64_add(P, P), d(-1)), base.F64_add(P, d(2)))
	ai = 0
	goto s
aK:
	if 1073971199 < u(U) {
		goto aM
	}
	A = base.F64_div(base.F64_add(P, d(-1.5)), base.F64_add(base.F64_mul(P, d(1.5)), d(1)))
	ai = 2
	goto s
aL:
	A = base.F64_div(base.F64_add(P, d(-1)), base.F64_add(P, d(1)))
	ai = 1
	goto s
aM:
	A = base.F64_div(d(-1), P)
	ai = 3
	goto s
aJ:
	cd = ai << 3
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(cd)), 9826080, 8)))
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(cd)), 9826112, 8)))
	cB = base.F64_sub(dY, base.F64_sub(base.F64_sub(base.F64_mul(A, base.F64_add(cz, cA)), dZ), A))
	if cY < 0 {
		goto aN
	}
	cC = cB
aO:
	bL = cC
	goto z
aN:
	cC = base.F64_neg(cB)
	goto aO
Q:
	if !(u(bp) < 2146435072) {
		Q = base.F64_sub(h, h)
		goto f
	}
	dk = Fn11984(m, h, aj)
	a = m.M
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	aV = *D(p.Add(a, u(aj)))
	switch dk & 3 {
	default:
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	}
	d1 = Fn11982(m, aV, aU)
	a = m.M
	Q = d1
	goto f
aR:
	d4 = Fn11985(m, aV, aU, 1)
	a = m.M
	Q = d4
	goto f
aQ:
	d3 = Fn11982(m, aV, aU)
	a = m.M
	Q = base.F64_neg(d3)
	goto f
aP:
	d2 = Fn11985(m, aV, aU, 1)
	a = m.M
	Q = base.F64_neg(d2)
	goto f
R:
	if !(u(bq) < 2146435072) {
		C = base.F64_sub(ac, ac)
		goto g
	}
	dm = Fn11984(m, ac, ak)
	a = m.M
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aX = *D(p.Add(a, u(ak)))
	switch dm & 3 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	d6 = Fn11985(m, aX, aW, 1)
	a = m.M
	C = d6
	goto g
aU:
	d9 = Fn11982(m, aX, aW)
	a = m.M
	C = base.F64_neg(d9)
	goto g
aT:
	d8 = Fn11985(m, aX, aW, 1)
	a = m.M
	C = base.F64_neg(d8)
	goto g
aS:
	d7 = Fn11982(m, aX, aW)
	a = m.M
	C = d7
	goto g
S:
	if !(u(br) < 2146435072) {
		e = base.F64_sub(h, h)
		goto h
	}
	do = Fn11984(m, h, al)
	a = m.M
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	aZ = *D(p.Add(a, u(al)))
	switch do & 3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	eb = Fn11985(m, aZ, aY, 1)
	a = m.M
	e = eb
	goto h
aX:
	ee = Fn11982(m, aZ, aY)
	a = m.M
	e = base.F64_neg(ee)
	goto h
aW:
	ed = Fn11985(m, aZ, aY, 1)
	a = m.M
	e = base.F64_neg(ed)
	goto h
aV:
	ec = Fn11982(m, aZ, aY)
	a = m.M
	e = ec
	goto h
T:
	bM = base.F64_neg(Q)
	goto U
V:
	cZ = base.I64_reinterpret_f64(az)
	bs = base.I32_wrap_i64(j(v(cZ) >> 32))
	cf = base.I32_wrap_i64(cZ)
	if bs+-1072693248|cf == 0 {
		ef = Fn11980(m, e)
		a = m.M
		f = ef
		goto a
	}
	cg = i(u(bs)>>30) & 2
	b2 = base.I64_reinterpret_f64(e)
	aH = cg | base.I32_wrap_i64(j(v(b2)>>63))
	am = base.I32_wrap_i64(j(v(b2)>>32)) & 2147483647
	if am|base.I32_wrap_i64(b2) != 0 {
		goto aY
	}
	switch aH {
	default:
		bO = e
	case 2:
		goto aZ
	case 3:
		goto a0
	}
F:
	f = bO
	goto a
aY:
	aI = bs & 2147483647
	if aI|cf != 0 {
		goto a1
	}
	f = base.F64_copysign(d(1.5707963267948966), e)
	goto a
a0:
	f = d(-3.141592653589793)
	goto a
aZ:
	f = d(3.141592653589793)
	goto a
a1:
	if aI != 2146435072 {
		goto a2
	}
	if am == 2146435072 {
		eg = *D(p.Add(a, base.MemoryEA(m, v(u(aH<<3)), 9826144, 8)))
		f = eg
		goto a
	}
	ei = *D(p.Add(a, base.MemoryEA(m, v(u(aH<<3)), 9826176, 8)))
	bO = ei
	goto F
a2:
	if am == 2146435072 {
		goto a3
	}
	if u(am) <= u(aI+67108864) {
		goto a4
	}
a3:
	f = base.F64_copysign(d(1.5707963267948966), e)
	goto a
a4:
	if cg == 0 {
		goto a5
	}
	if u(am+67108864) < u(aI) {
		aA = d(0)
		goto a6
	}
a5:
	eh = Fn11980(m, base.F64_abs(base.F64_div(e, az)))
	a = m.M
	aA = eh
a6:
	switch aH {
	default:
		bO = aA
		goto F
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
	}
	f = base.F64_add(base.F64_add(aA, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
a8:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(aA, d(-1.2246467991473532e-16)))
	goto a
a7:
	f = base.F64_neg(aA)
	goto a
W:
	if !(u(bt) < 2146435072) {
		c = base.F64_sub(f, f)
		goto i
	}
	dq = Fn11984(m, f, an)
	a = m.M
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	a1 = *D(p.Add(a, u(an)))
	switch dq & 3 {
	default:
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	}
	ek = Fn11982(m, a1, a0)
	a = m.M
	c = ek
	goto i
bb:
	en = Fn11985(m, a1, a0, 1)
	a = m.M
	c = en
	goto i
ba:
	em = Fn11982(m, a1, a0)
	a = m.M
	c = base.F64_neg(em)
	goto i
a9:
	el = Fn11985(m, a1, a0, 1)
	a = m.M
	c = base.F64_neg(el)
	goto i
X:
	c0 = base.I64_reinterpret_f64(aB)
	bu = base.I32_wrap_i64(j(v(c0) >> 32))
	ch = base.I32_wrap_i64(c0)
	if bu+-1072693248|ch == 0 {
		eo = Fn11980(m, E)
		a = m.M
		g = eo
		goto b
	}
	ci = i(u(bu)>>30) & 2
	b3 = base.I64_reinterpret_f64(E)
	aJ = ci | base.I32_wrap_i64(j(v(b3)>>63))
	ao = base.I32_wrap_i64(j(v(b3)>>32)) & 2147483647
	if ao|base.I32_wrap_i64(b3) != 0 {
		goto bc
	}
	switch aJ {
	default:
		bP = E
	case 2:
		goto bd
	case 3:
		goto be
	}
G:
	g = bP
	goto b
bc:
	aK = bu & 2147483647
	if aK|ch != 0 {
		goto bf
	}
	g = base.F64_copysign(d(1.5707963267948966), E)
	goto b
be:
	g = d(-3.141592653589793)
	goto b
bd:
	g = d(3.141592653589793)
	goto b
bf:
	if aK != 2146435072 {
		goto bg
	}
	if ao == 2146435072 {
		ep = *D(p.Add(a, base.MemoryEA(m, v(u(aJ<<3)), 9826144, 8)))
		g = ep
		goto b
	}
	er = *D(p.Add(a, base.MemoryEA(m, v(u(aJ<<3)), 9826176, 8)))
	bP = er
	goto G
bg:
	if ao == 2146435072 {
		goto bh
	}
	if u(ao) <= u(aK+67108864) {
		goto bi
	}
bh:
	g = base.F64_copysign(d(1.5707963267948966), E)
	goto b
bi:
	if ci == 0 {
		goto bj
	}
	if u(ao+67108864) < u(aK) {
		aC = d(0)
		goto bk
	}
bj:
	eq = Fn11980(m, base.F64_abs(base.F64_div(E, aB)))
	a = m.M
	aC = eq
bk:
	switch aJ {
	default:
		bP = aC
		goto G
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
	}
	g = base.F64_add(base.F64_add(aC, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
bm:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(aC, d(-1.2246467991473532e-16)))
	goto b
bl:
	g = base.F64_neg(aC)
	goto b
Y:
	if !(u(bv) < 2146435072) {
		q = base.F64_sub(g, g)
		goto j
	}
	ds = Fn11984(m, g, ap)
	a = m.M
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	a3 = *D(p.Add(a, u(ap)))
	switch ds & 3 {
	default:
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	}
	et = Fn11985(m, a3, a2, 1)
	a = m.M
	q = et
	goto j
bp:
	ew = Fn11982(m, a3, a2)
	a = m.M
	q = base.F64_neg(ew)
	goto j
bo:
	ev = Fn11985(m, a3, a2, 1)
	a = m.M
	q = base.F64_neg(ev)
	goto j
bn:
	eu = Fn11982(m, a3, a2)
	a = m.M
	q = eu
	goto j
Z:
	if !(u(bw) < 2146435072) {
		R = base.F64_sub(k, k)
		goto k
	}
	du = Fn11984(m, k, aq)
	a = m.M
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	a5 = *D(p.Add(a, u(aq)))
	switch du & 3 {
	default:
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	}
	ey = Fn11982(m, a5, a4)
	a = m.M
	R = ey
	goto k
bs:
	eB = Fn11985(m, a5, a4, 1)
	a = m.M
	R = eB
	goto k
br:
	eA = Fn11982(m, a5, a4)
	a = m.M
	R = base.F64_neg(eA)
	goto k
bq:
	ez = Fn11985(m, a5, a4, 1)
	a = m.M
	R = base.F64_neg(ez)
	goto k
aa:
	if !(u(bx) < 2146435072) {
		l = base.F64_sub(k, k)
		goto l
	}
	dw = Fn11984(m, k, ar)
	a = m.M
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	a7 = *D(p.Add(a, u(ar)))
	switch dw & 3 {
	default:
	case 1:
		goto bt
	case 2:
		goto bu
	case 3:
		goto bv
	}
	eD = Fn11985(m, a7, a6, 1)
	a = m.M
	l = eD
	goto l
bv:
	eG = Fn11982(m, a7, a6)
	a = m.M
	l = base.F64_neg(eG)
	goto l
bu:
	eF = Fn11985(m, a7, a6, 1)
	a = m.M
	l = base.F64_neg(eF)
	goto l
bt:
	eE = Fn11982(m, a7, a6)
	a = m.M
	l = eE
	goto l
ab:
	bQ = base.F64_neg(R)
	goto ac
ad:
	c1 = base.I64_reinterpret_f64(aD)
	by = base.I32_wrap_i64(j(v(c1) >> 32))
	ck = base.I32_wrap_i64(c1)
	if by+-1072693248|ck == 0 {
		eH = Fn11980(m, l)
		a = m.M
		n = eH
		goto c
	}
	cl = i(u(by)>>30) & 2
	b4 = base.I64_reinterpret_f64(l)
	aL = cl | base.I32_wrap_i64(j(v(b4)>>63))
	as = base.I32_wrap_i64(j(v(b4)>>32)) & 2147483647
	if as|base.I32_wrap_i64(b4) != 0 {
		goto bw
	}
	switch aL {
	default:
		bR = l
	case 2:
		goto bx
	case 3:
		goto by
	}
H:
	n = bR
	goto c
bw:
	aM = by & 2147483647
	if aM|ck != 0 {
		goto bz
	}
	n = base.F64_copysign(d(1.5707963267948966), l)
	goto c
by:
	n = d(-3.141592653589793)
	goto c
bx:
	n = d(3.141592653589793)
	goto c
bz:
	if aM != 2146435072 {
		goto bA
	}
	if as == 2146435072 {
		eI = *D(p.Add(a, base.MemoryEA(m, v(u(aL<<3)), 9826144, 8)))
		n = eI
		goto c
	}
	eK = *D(p.Add(a, base.MemoryEA(m, v(u(aL<<3)), 9826176, 8)))
	bR = eK
	goto H
bA:
	if as == 2146435072 {
		goto bB
	}
	if u(as) <= u(aM+67108864) {
		goto bC
	}
bB:
	n = base.F64_copysign(d(1.5707963267948966), l)
	goto c
bC:
	if cl == 0 {
		goto bD
	}
	if u(as+67108864) < u(aM) {
		aE = d(0)
		goto bE
	}
bD:
	eJ = Fn11980(m, base.F64_abs(base.F64_div(l, aD)))
	a = m.M
	aE = eJ
bE:
	switch aL {
	default:
		bR = aE
		goto H
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
	}
	n = base.F64_add(base.F64_add(aE, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
bG:
	n = base.F64_sub(d(3.141592653589793), base.F64_add(aE, d(-1.2246467991473532e-16)))
	goto c
bF:
	n = base.F64_neg(aE)
	goto c
ae:
	if !(u(bz) < 2146435072) {
		o = base.F64_sub(n, n)
		goto m
	}
	dy = Fn11984(m, n, at)
	a = m.M
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	a9 = *D(p.Add(a, u(at)))
	switch dy & 3 {
	default:
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	}
	eM = Fn11982(m, a9, a8)
	a = m.M
	o = eM
	goto m
bJ:
	eP = Fn11985(m, a9, a8, 1)
	a = m.M
	o = eP
	goto m
bI:
	eO = Fn11982(m, a9, a8)
	a = m.M
	o = base.F64_neg(eO)
	goto m
bH:
	eN = Fn11985(m, a9, a8, 1)
	a = m.M
	o = base.F64_neg(eN)
	goto m
af:
	c2 = base.I64_reinterpret_f64(o)
	bA = base.I32_wrap_i64(j(v(c2) >> 32))
	cm = base.I32_wrap_i64(c2)
	if bA+-1072693248|cm == 0 {
		eQ = Fn11980(m, G)
		a = m.M
		r = eQ
		goto d
	}
	cn = i(u(bA)>>30) & 2
	b5 = base.I64_reinterpret_f64(G)
	aN = cn | base.I32_wrap_i64(j(v(b5)>>63))
	au = base.I32_wrap_i64(j(v(b5)>>32)) & 2147483647
	if au|base.I32_wrap_i64(b5) != 0 {
		goto bK
	}
	switch aN {
	default:
		bS = G
	case 2:
		goto bL
	case 3:
		goto bM
	}
I:
	r = bS
	goto d
bK:
	aO = bA & 2147483647
	if aO|cm != 0 {
		goto bN
	}
	r = base.F64_copysign(d(1.5707963267948966), G)
	goto d
bM:
	r = d(-3.141592653589793)
	goto d
bL:
	r = d(3.141592653589793)
	goto d
bN:
	if aO != 2146435072 {
		goto bO
	}
	if au == 2146435072 {
		eR = *D(p.Add(a, base.MemoryEA(m, v(u(aN<<3)), 9826144, 8)))
		r = eR
		goto d
	}
	eT = *D(p.Add(a, base.MemoryEA(m, v(u(aN<<3)), 9826176, 8)))
	bS = eT
	goto I
bO:
	if au == 2146435072 {
		goto bP
	}
	if u(au) <= u(aO+67108864) {
		goto bQ
	}
bP:
	r = base.F64_copysign(d(1.5707963267948966), G)
	goto d
bQ:
	if cn == 0 {
		goto bR
	}
	if u(au+67108864) < u(aO) {
		aF = d(0)
		goto bS
	}
bR:
	eS = Fn11980(m, base.F64_abs(base.F64_div(G, o)))
	a = m.M
	aF = eS
bS:
	switch aN {
	default:
		bS = aF
		goto I
	case 1:
		goto bT
	case 2:
		goto bU
	case 3:
	}
	r = base.F64_add(base.F64_add(aF, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto d
bU:
	r = base.F64_sub(d(3.141592653589793), base.F64_add(aF, d(-1.2246467991473532e-16)))
	goto d
bT:
	r = base.F64_neg(aF)
	goto d
ag:
	bT = d(3.141592653589793)
	goto ah
ai:
	cF = base.F64_add(bT, d(3.141592653589793))
	goto aj
ak:
	c3 = base.I64_reinterpret_f64(c)
	bB = base.I32_wrap_i64(j(v(c3) >> 32))
	co = base.I32_wrap_i64(c3)
	if bB+-1072693248|co == 0 {
		eU = Fn11980(m, H)
		a = m.M
		s = eU
		goto e
	}
	cp = i(u(bB)>>30) & 2
	b6 = base.I64_reinterpret_f64(H)
	aP = cp | base.I32_wrap_i64(j(v(b6)>>63))
	av = base.I32_wrap_i64(j(v(b6)>>32)) & 2147483647
	if av|base.I32_wrap_i64(b6) != 0 {
		goto bV
	}
	switch aP {
	default:
		bV = H
	case 2:
		goto bW
	case 3:
		goto bX
	}
J:
	s = bV
	goto e
bV:
	aQ = bB & 2147483647
	if aQ|co != 0 {
		goto bY
	}
	s = base.F64_copysign(d(1.5707963267948966), H)
	goto e
bX:
	s = d(-3.141592653589793)
	goto e
bW:
	s = d(3.141592653589793)
	goto e
bY:
	if aQ != 2146435072 {
		goto bZ
	}
	if av == 2146435072 {
		eV = *D(p.Add(a, base.MemoryEA(m, v(u(aP<<3)), 9826144, 8)))
		s = eV
		goto e
	}
	eX = *D(p.Add(a, base.MemoryEA(m, v(u(aP<<3)), 9826176, 8)))
	bV = eX
	goto J
bZ:
	if av == 2146435072 {
		goto b0
	}
	if u(av) <= u(aQ+67108864) {
		goto b1
	}
b0:
	s = base.F64_copysign(d(1.5707963267948966), H)
	goto e
b1:
	if cp == 0 {
		goto b2
	}
	if u(av+67108864) < u(aQ) {
		aG = d(0)
		goto b3
	}
b2:
	eW = Fn11980(m, base.F64_abs(base.F64_div(H, c)))
	a = m.M
	aG = eW
b3:
	switch aP {
	default:
		bV = aG
		goto J
	case 1:
		goto b4
	case 2:
		goto b5
	case 3:
	}
	s = base.F64_add(base.F64_add(aG, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto e
b5:
	s = base.F64_sub(d(3.141592653589793), base.F64_add(aG, d(-1.2246467991473532e-16)))
	goto e
b4:
	s = base.F64_neg(aG)
	goto e
al:
	if !(u(bC) < 2146435072) {
		V = base.F64_sub(t, t)
		goto n
	}
	dA = Fn11984(m, t, aw)
	a = m.M
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	bb = *D(p.Add(a, u(aw)))
	switch dA & 3 {
	default:
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	}
	eZ = Fn11985(m, bb, ba, 1)
	a = m.M
	V = eZ
	goto n
b8:
	e2 = Fn11982(m, bb, ba)
	a = m.M
	V = base.F64_neg(e2)
	goto n
b7:
	e1 = Fn11985(m, bb, ba, 1)
	a = m.M
	V = base.F64_neg(e1)
	goto n
b6:
	e0 = Fn11982(m, bb, ba)
	a = m.M
	V = e0
	goto n
am:
	if !(u(bD) < 2146435072) {
		W = base.F64_sub(t, t)
		goto o
	}
	dC = Fn11984(m, t, ax)
	a = m.M
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	bd = *D(p.Add(a, u(ax)))
	switch dC & 3 {
	default:
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	}
	e4 = Fn11982(m, bd, bc)
	a = m.M
	W = e4
	goto o
cb:
	e7 = Fn11985(m, bd, bc, 1)
	a = m.M
	W = e7
	goto o
ca:
	e6 = Fn11982(m, bd, bc)
	a = m.M
	W = base.F64_neg(e6)
	goto o
b9:
	e5 = Fn11985(m, bd, bc, 1)
	a = m.M
	W = base.F64_neg(e5)
	goto o
an:
	if !(u(bE) < 2146435072) {
		X = base.F64_sub(F, F)
		goto p
	}
	dE = Fn11984(m, F, ay)
	a = m.M
	be = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	bf = *D(p.Add(a, u(ay)))
	switch dE & 3 {
	default:
	case 1:
		goto cc
	case 2:
		goto cd
	case 3:
		goto ce
	}
	fh = Fn11985(m, bf, be, 1)
	a = m.M
	X = fh
	goto p
ce:
	fk = Fn11982(m, bf, be)
	a = m.M
	X = base.F64_neg(fk)
	goto p
cd:
	fj = Fn11985(m, bf, be, 1)
	a = m.M
	X = base.F64_neg(fj)
	goto p
cc:
	fi = Fn11982(m, bf, be)
	a = m.M
	X = fi
	goto p
ao:
	cM = Y
	goto ap
aq:
	cU = cT
	goto ar
as:
	cV = base.F64_add(b0, d(-6.283185307179586))
	goto at
}
func Fn40460(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var X, aU, Y, x, y, aV, aW, aX, aY, Z, aZ, aa, ab, ac, ad, ae d
	var af, a0, a1, a2, a3, a4, q d
	var a5, c, ag, ah, r, a6, a7, s, z, a8, a9, ba, ai, t, aj, A i
	var bb, ak, g, al, C, E, F, G, K, L, N, O, bc, bd, k, n i
	var be, w, P, bf, am, an, ao, bg, ap, bh, aq, e, ar, as, at, bi i
	var bj, Q, R, bk, bl, S, T, bm, bn, au, bo, av, U, bp, aw, ax i
	var ay, az, aA, aB, aC, aD, bq, br, bs, bt, V, l, aE, aF, aG, aH i
	var aI, o, bu, bv, bw, bx, by, bz, aJ, aK, bA, W, aL, aM, aN, bB i
	var aO, f, aP, aQ, aR i
	var aS, aT, bC j
	_, _, _, _ = be, bs, bu, bA
	X = d(0)
	a5 = m.G0
	c = a5 - 224
	m.G0 = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ag == ah {
		q = X
		goto b
	}
	r = ag
e:
	if r == ah {
		goto f
	}
	a6 = Fn40634(m, r, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		r = r + 24
		goto e
	}
	q = X
b:
	m.G0 = c + 224
	return q
f:
	s = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	if s == z {
		goto c
	}
	if s+24 != z {
		goto c
	}
	aU = Fn40368(m, s, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		q = aU
		goto b
	}
a:
	return d(0)
c:
	Fn40479(m, c+8, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn40480(m, c+112, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ai = c + 104
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(t)
	aj = c + 96
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = t
	*I(p.Add(a, v(u(c))+92)) = t
	aS = 0
	*J(p.Add(a, v(u(c))+80)) = aS
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = aS
	A = Fn40461(m, c+204, s, z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aT = 9221120237041090560
	*J(p.Add(a, v(u(c))+192)) = aT
	*J(p.Add(a, v(u(c))+184)) = aT
	*I(p.Add(a, v(u(c))+176)) = 10841320
	ak = c + 8 | 5
	Y = math.Float64frombits(v(0x7ff8000000000000))
	g = 0
	al = 1
	x = Y
	y = Y
	C = g
	E = g
	F = g
	G = g
	K = g
	L = g
	N = g
	O = g
g:
	bc = Fn40499(m, c+8, c+112)
	a = m.M
	if bc^1 != 0 {
		goto h
	}
	V = N
	l = O
	ae = x
	af = y
	aE = C
	aF = E
	aG = F
	aH = G
	aI = K
	o = L
i:
	bu = Fn40475(m, A)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+39)), 0, 1))) = b(bw)
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 1))) = b(bx)
	*D(p.Add(a, v(u(c))+24)) = af
	*D(p.Add(a, v(u(c))+16)) = ae
	*I(p.Add(a, v(u(c))+8)) = 10841320
	*I(p.Add(a, v(u(c))+52)) = aF
	*I(p.Add(a, v(u(c))+48)) = aE
	*B(p.Add(a, v(u(c))+44)) = b(aI)
	by = i(*H(p.Add(a, v(u(c))+108)))
	*H(p.Add(a, v(u(c))+37)) = h(by)
	bz = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+56)) = bz
	*B(p.Add(a, v(u(c))+36)) = b(V)
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+40)) = o
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))) = b(aJ)
	*I(p.Add(a, v(u(c))+68)) = aH
	*I(p.Add(a, v(u(c))+64)) = aG
	aK = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+72)) = aK
	bA = base.B2i32(l == o)
	if l == o {
		goto j
	}
	W = l
k:
	*I(p.Add(a, v(u(c))+112)) = W
	if l == o {
		goto l
	}
	aL = V
m:
	if aL&1 != 0 {
		goto n
	}
	aM = 24
o:
	*I(p.Add(a, v(u(c))+116)) = W + aM
	aN = c + 112
	bB = m.G0
	aO = 48
	f = bB - aO
	m.G0 = f
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a0
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = a1
	aQ = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = aQ
	*I(p.Add(a, u(f))) = aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = a3
	a4 = Fn40483(m, c+8, f, f+24)
	a = m.M
	m.G0 = f + aO
	q = a4
	goto b
d:
	br = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = Fn40475(m, A)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
h:
	bd = *I(p.Add(a, v(u(c))+48))
	k = *I(p.Add(a, v(u(c))+8))
	n = *I(p.Add(a, v(u(c))+16))
	be = base.B2i32(k == n)
	if k == n {
		goto p
	}
	w = k
q:
	*I(p.Add(a, v(u(c))+164)) = w
	P = i(*B(p.Add(a, v(u(c))+12)))
	bf = i(*B(p.Add(a, v(u(c))+52)))
	*I(p.Add(a, v(u(c))+172)) = 1
	if k == n {
		goto r
	}
	am = P
s:
	if am&1 != 0 {
		goto t
	}
	an = 24
u:
	ao = w + an
	*I(p.Add(a, v(u(c))+168)) = ao
	Fn40635(m, A, c+164, c+176)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+168)) = ao
	*I(p.Add(a, v(u(c))+164)) = w
	ap = c + 164
	bh = m.G0
	aq = 48
	e = bh - aq
	m.G0 = e
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aV
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aW
	as = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = as
	*I(p.Add(a, u(e))) = as
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = aX
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = aY
	Z = Fn40483(m, c+176, e, e+24)
	a = m.M
	m.G0 = e + aq
	aZ = *D(p.Add(a, v(u(c))+80))
	if (al|base.F64_lt(Z, aZ))&1 == 0 {
		ac = x
		ad = y
		aw = C
		ax = E
		ay = F
		az = G
		aA = K
		aB = L
		aC = N
		aD = O
		goto v
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 1))) = b(bi)
	*D(p.Add(a, v(u(c))+80)) = Z
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	*H(p.Add(a, v(u(c))+108)) = h(bj)
	Q = *I(p.Add(a, v(u(c))+24))
	R = *I(p.Add(a, v(u(c))+28))
	if Q == R {
		goto w
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))))
	*B(p.Add(a, u(ai))) = b(bk)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	*I(p.Add(a, v(u(c))+100)) = bl
w:
	S = *I(p.Add(a, v(u(c))+40))
	T = *I(p.Add(a, v(u(c))+44))
	if S == T {
		goto x
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))))
	*B(p.Add(a, u(aj))) = b(bm)
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
	*I(p.Add(a, v(u(c))+92)) = bn
x:
	au = i(*B(p.Add(a, v(u(c))+20)))
	aa = *D(p.Add(a, v(u(c))+192))
	ab = *D(p.Add(a, v(u(c))+184))
	bo = m.G0
	av = 16
	U = bo - av
	m.G0 = U
	bp = Fn29441(m, c+80, c+216, U+15)
	a = m.M
	m.G0 = U + av
	if bp != 0 {
		V = P
		l = k
		ae = ab
		af = aa
		aE = Q
		aF = R
		aG = S
		aH = T
		aI = au
		o = n
		goto i
	}
	ac = ab
	ad = aa
	aw = Q
	ax = R
	ay = S
	az = T
	aA = au
	aB = n
	aC = P
	aD = k
v:
	Fn40498(m, c+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
	al = 0
	x = ac
	y = ad
	C = aw
	E = ax
	F = ay
	G = az
	K = aA
	L = aB
	N = aC
	O = aD
	goto g
p:
	w = bd
	goto q
r:
	am = bf
	goto s
t:
	an = 0
	goto u
j:
	W = aK
	goto k
l:
	aL = aJ
	goto m
n:
	aM = 0
	goto o
}
func Fn40933(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var aj, c, ak, al, q, am, an, g, ao, r, L, N, ap, aq, ar, O i
	var P, as, Q, at, R, au, s, f, S, A, l, T, t, h, U, V i
	var C, E, W, X, av, aw, Y, w, ax, x, Z, ay, az, aA, aB, y i
	var aa, aC, aD, ab, ac, ad, k, ae, aE, aF, aG, aH, aI, aJ i
	var aK, aL, z, aM, e, aN, aO, aP, aQ, aR j
	var aS, aT, aU, aV, n, aW, aX, F, aY, G, H, o, K, af, ag, ah d
	var ai d
	_, _, _, _, _ = ar, av, aw, aF, aI
	aj = m.G0
	c = aj - 384
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	al = *I(p.Add(a, v(u(l1))+4))
	q = al
e:
	if q == ak {
		goto f
	}
	am = Fn40882(m, l0, q, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		q = q + 44
		goto e
	}
	ai = d(0)
g:
	m.G0 = c + 384
	return ai
b:
	aH = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn30377(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
a:
	return d(0)
f:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 8))) = aL
	g = Fn40762(m, c+268)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = aT
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 8))) = aU
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8))) = aV
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = *I(p.Add(a, v(u(l1))+8))
	ar = Fn34061(m, c+228, ap, aq)
	a = m.M
	base.MemoryCopy(m, c+328, c+228, i(40))
	O = 1
	n = d(0)
h:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = z
	P = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(c))+172)) = P
	*I(p.Add(a, v(u(c))+168)) = P
	as = Fn34058(m, c+328, c+168)
	a = m.M
	if as^1 == 0 {
		goto i
	}
	Q = c + 112
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4)))
	R = *I(p.Add(a, v(u(c))+336))
	au = *I(p.Add(a, v(u(c))+340))
	if R == au {
		goto j
	}
	s = R
k:
	f = *I(p.Add(a, u(g)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = c + 280
	l = c + 168
	T = f + 24
	if T != S {
		goto l
	}
	aW = Fn40730(m, A, s, f, f)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aW
	C = f
	E = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = E
	*I(p.Add(a, u(Q))) = C
	G = *D(p.Add(a, v(u(c))+168))
	if (O|base.F64_lt(G, n))&1 == 0 {
		H = n
		goto d
	}
	W = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+228)) = W
	X = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+232)) = X
	if W != X {
		goto m
	}
	H = G
d:
	Y = 0
	w = c + 328
	ax = m.G0
	x = ax - 32
	m.G0 = x
	Z = c + 336
	Fn33715(m, Z)
	a = m.M
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn33712(m, x, ay)
	a = m.M
	az = Fn33714(m, Z, x)
	a = m.M
	if az == Y {
		goto n
	}
	aA = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(w))) = aA + 44
	Fn34062(m, w)
	a = m.M
n:
	m.G0 = x + 32
	O = Y
	n = H
	goto h
i:
	aB = *I(p.Add(a, u(g)))
	y = aB
	o = d(0)
	aa = 1
o:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if y == aC {
		goto p
	}
	Fn40408(m, c+112, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+315)), 0, 8))) = e
	ab = c + 320
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+299)), 0, 8))) = e
	ac = c + 304
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = e
	ad = *I(p.Add(a, v(u(l1))+8))
	aN = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+357)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+349)), 0, 8))) = aO
	aP = *J(p.Add(a, v(u(c))+296))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+365)), 0, 8))) = aP
	aQ = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+373)), 0, 8))) = aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+197)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+213)), 0, 8))) = e
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 1))) = b(k)
	*I(p.Add(a, v(u(c))+344)) = k
	*B(p.Add(a, v(u(c))+340)) = b(k)
	*I(p.Add(a, v(u(c))+336)) = k
	*I(p.Add(a, v(u(c))+332)) = ad
	*I(p.Add(a, v(u(c))+328)) = ad
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = k
	*J(p.Add(a, v(u(c))+173)) = e
	*J(p.Add(a, v(u(c))+168)) = e
	ae = 56
	base.MemoryCopy(m, c+ae, c+112, ae)
	base.MemoryCopy(m, c, c+328, i(56))
	Fn40743(m, y, c+56, c, c+280, c+168, c+312)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	K = *D(p.Add(a, v(u(c))+312))
	if base.F64_lt(K, o) != 0 {
		goto q
	}
	af = o
r:
	if aa&1 != 0 {
		goto s
	}
	ag = af
t:
	y = y + 24
	o = ag
	aa = 0
	goto o
j:
	s = at
	goto k
l:
	aX = Fn40730(m, A, s, f, T)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aX
	t = f
	h = f + 48
u:
	if h == S {
		goto v
	}
	U = h + -24
	F = Fn40730(m, A, s, U, h)
	a = m.M
	if base.F64_eq(F, d(0)) != 0 {
		goto w
	}
	aY = *D(p.Add(a, u(l)))
	if base.F64_lt(F, aY) == 0 {
		V = t
		goto x
	}
	*D(p.Add(a, u(l))) = F
	V = U
x:
	t = V
	h = h + 24
	goto u
w:
	*J(p.Add(a, u(l))) = 0
	C = h + -24
	E = h
	goto c
v:
	C = t
	E = t + 24
	goto c
m:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 8))) = aM
	av = Fn34065(m, c+244, c+344)
	a = m.M
	aw = Fn34065(m, c+256, c+356)
	a = m.M
	H = G
	goto d
p:
	aF = Fn30377(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if base.F64_lt(o, n) != 0 {
		goto y
	}
	ah = n
z:
	ai = ah
	goto g
q:
	af = K
	goto r
s:
	ag = K
	goto t
y:
	ah = o
	goto z
}
func Fn42345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aM, b, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, Z i
	var B, aa, ab, P, Q, e, ac, o, ad, ae, af, a0, ag, C, ah, ai i
	var R, S, f, aj, q, ak, al, am, an i
	var ao j
	var c, w, T, ap, aq, ar, E, F, U, as, at, V, au, G, W, H d
	var X, a1, a2, a3, a4, g, r, x, l, av, aw, ax, y, s, ay, I d
	var z, K, L, az, aA, aB, aC, N, aD, aE, aF, aG, aH, aI, O, Y d
	var a5, a6, a7, a8, h, t, A, n, aJ, aK, aL d
	aM = m.G0
	b = aM - 288
	m.G0 = b
	aN = base.AtomicLoad32_8u(m, i(0), i(18373232))
	if aN&1 != 0 {
		goto d
	}
	aO = Fn8947(m, 18373232)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373224, 8))) = 4614256656552045848
	Fn8949(m, 18373232)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	aR = base.AtomicLoad32_8u(m, i(0), i(18373248))
	if aR&1 != 0 {
		goto e
	}
	aS = Fn8947(m, 18373248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373240, 8))) = 4609753056924675352
	Fn8949(m, 18373248)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = base.AtomicLoad32_8u(m, i(0), i(18373264))
	if aV&1 != 0 {
		goto f
	}
	aW = Fn8947(m, 18373264)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373256, 8))) = 4605249457297304856
	Fn8949(m, 18373264)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	if l2 != 0 {
		goto i
	}
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = ao
	*J(p.Add(a, v(u(b))+64)) = ao
	aZ = 0
	c = *D(p.Add(a, base.MemoryEA(m, 0, 18373256, 8)))
	*D(p.Add(a, v(u(b))+8)) = c
	*D(p.Add(a, v(u(b))+192)) = c
	w = *D(p.Add(a, k[29]))
	*D(p.Add(a, v(u(b))+176)) = w
	*D(p.Add(a, v(u(b))+136)) = c
	*D(p.Add(a, v(u(b))+96)) = w
	*D(p.Add(a, v(u(b))+80)) = c
	T = d(-1e-15)
	ap = *D(p.Add(a, k[30]))
	aq = base.F64_sub(T, ap)
	*D(p.Add(a, u(b))) = aq
	ar = base.F64_mul(c, d(-3))
	*D(p.Add(a, v(u(b))+16)) = ar
	E = base.F64_neg(c)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 8))) = E
	*D(p.Add(a, v(u(b))+272)) = aq
	F = base.F64_sub(T, w)
	*D(p.Add(a, v(u(b))+264)) = F
	*D(p.Add(a, v(u(b))+256)) = ar
	U = base.F64_sub(T, c)
	*D(p.Add(a, v(u(b))+248)) = U
	as = base.F64_neg(w)
	*D(p.Add(a, v(u(b))+240)) = as
	*D(p.Add(a, v(u(b))+232)) = F
	*D(p.Add(a, v(u(b))+224)) = E
	*D(p.Add(a, v(u(b))+216)) = U
	*D(p.Add(a, v(u(b))+200)) = F
	*D(p.Add(a, v(u(b))+184)) = U
	*D(p.Add(a, v(u(b))+168)) = F
	at = base.F64_mul(c, d(3))
	*D(p.Add(a, v(u(b))+160)) = at
	*D(p.Add(a, v(u(b))+152)) = E
	V = d(1e-15)
	au = base.F64_add(ap, V)
	*D(p.Add(a, v(u(b))+144)) = au
	*D(p.Add(a, v(u(b))+128)) = au
	G = base.F64_add(w, V)
	*D(p.Add(a, v(u(b))+120)) = G
	*D(p.Add(a, v(u(b))+112)) = at
	W = base.F64_add(c, V)
	*D(p.Add(a, v(u(b))+104)) = W
	*D(p.Add(a, v(u(b))+88)) = G
	*D(p.Add(a, v(u(b))+72)) = W
	*D(p.Add(a, v(u(b))+56)) = G
	*D(p.Add(a, v(u(b))+48)) = E
	*D(p.Add(a, v(u(b))+40)) = W
	*D(p.Add(a, v(u(b))+32)) = as
	*D(p.Add(a, v(u(b))+24)) = G
	Z = 18
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	B = aZ
j:
	if 288 == B {
		goto k
	}
	aa = b + B
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	if base.F64_ne(X, a1) != 0 {
		goto g
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(aa+8)), 0, 8)))
	if base.F64_ne(H, a2) != 0 {
		goto g
	}
	af = 1
l:
	an = af
m:
	m.G0 = b + 288
	return an
a:
	return 0
i:
	y = d(-1e-15)
	a0 = 0
	s = *D(p.Add(a, base.MemoryEA(m, 0, 18373224, 8)))
	ay = base.F64_sub(y, s)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ay
	I = *D(p.Add(a, base.MemoryEA(m, 0, 18373256, 8)))
	z = d(1e-15)
	K = base.F64_add(I, z)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = K
	L = base.F64_sub(y, I)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = L
	*D(p.Add(a, v(u(b))+176)) = ay
	*D(p.Add(a, v(u(b))+168)) = L
	*D(p.Add(a, v(u(b))+120)) = L
	*D(p.Add(a, v(u(b))+104)) = L
	az = base.F64_add(s, z)
	*D(p.Add(a, v(u(b))+96)) = az
	*D(p.Add(a, v(u(b))+88)) = K
	*D(p.Add(a, v(u(b))+80)) = az
	*D(p.Add(a, v(u(b))+72)) = K
	*D(p.Add(a, v(u(b))+24)) = K
	aA = base.F64_add(base.F64_mul(I, d(-3)), y)
	*D(p.Add(a, v(u(b))+152)) = aA
	*D(p.Add(a, v(u(b))+136)) = aA
	aB = base.F64_add(base.F64_mul(I, d(3)), z)
	*D(p.Add(a, v(u(b))+56)) = aB
	*D(p.Add(a, v(u(b))+40)) = aB
	aC = base.F64_convert_i32_s(l4)
	N = *D(p.Add(a, k[29]))
	aD = base.F64_add(base.F64_sub(base.F64_mul(aC, N), s), y)
	*D(p.Add(a, v(u(b))+160)) = aD
	*D(p.Add(a, v(u(b))+144)) = aD
	aE = base.F64_convert_i32_s(l3)
	aF = base.F64_add(base.F64_sub(base.F64_mul(N, aE), s), y)
	*D(p.Add(a, v(u(b))+32)) = aF
	*D(p.Add(a, v(u(b))+16)) = aF
	aG = d(1)
	aH = base.F64_add(base.F64_sub(base.F64_mul(N, base.F64_add(aC, aG)), s), z)
	*D(p.Add(a, v(u(b))+128)) = aH
	*D(p.Add(a, v(u(b))+112)) = aH
	aI = base.F64_add(base.F64_sub(base.F64_mul(N, base.F64_add(aE, aG)), s), z)
	*D(p.Add(a, v(u(b))+64)) = aI
	*D(p.Add(a, v(u(b))+48)) = aI
	ag = 12
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	C = a0
n:
	if 192 == C {
		goto o
	}
	ah = b + C
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	if base.F64_ne(Y, a5) != 0 {
		goto h
	}
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(ah+8)), 0, 8)))
	if base.F64_ne(O, a6) != 0 {
		goto h
	}
	am = 1
p:
	an = am
	goto m
k:
	a3 = *D(p.Add(a, v(u(b))+8))
	a4 = *D(p.Add(a, u(b)))
	ab = 1
	P = ab
	Q = ab
	g = a3
	r = a4
	e = 0
q:
	if Z == Q {
		goto r
	}
	ac = b + P<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	if base.F64_lt(l, g) != 0 {
		goto s
	}
	av = g
t:
	if base.F64_gt(H, av) == 0 {
		o = e
		goto b
	}
	if base.F64_lt(g, l) != 0 {
		goto u
	}
	aw = g
v:
	if base.F64_le(H, aw) == 0 {
		o = e
		goto b
	}
	if base.F64_lt(r, x) != 0 {
		goto w
	}
	ax = r
x:
	if base.F64_le(X, ax) == 0 {
		o = e
		goto b
	}
	if base.F64_eq(g, l) != 0 {
		o = e
		goto b
	}
	if base.F64_eq(r, x) != 0 {
		goto y
	}
	if base.F64_le(X, base.F64_add(r, base.F64_div(base.F64_mul(base.F64_sub(H, g), base.F64_sub(x, r)), base.F64_sub(l, g)))) == 0 {
		o = e
		goto b
	}
y:
	o = e + 1
b:
	ad = P + 1
	if ad == Z {
		goto z
	}
	ae = ad
A:
	P = ae
	Q = Q + 1
	g = l
	r = x
	e = o
	goto q
g:
	B = B + 16
	goto j
r:
	af = e & 1
	goto l
s:
	av = l
	goto t
u:
	aw = l
	goto v
w:
	ax = x
	goto x
z:
	ae = 0
	goto A
o:
	a7 = *D(p.Add(a, v(u(b))+8))
	a8 = *D(p.Add(a, u(b)))
	ai = 1
	R = ai
	S = ai
	h = a7
	t = a8
	f = 0
B:
	if ag == S {
		goto C
	}
	aj = b + R<<4
	A = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	if base.F64_lt(n, h) != 0 {
		goto D
	}
	aJ = h
E:
	if base.F64_gt(O, aJ) == 0 {
		q = f
		goto c
	}
	if base.F64_lt(h, n) != 0 {
		goto F
	}
	aK = h
G:
	if base.F64_le(O, aK) == 0 {
		q = f
		goto c
	}
	if base.F64_lt(t, A) != 0 {
		goto H
	}
	aL = t
I:
	if base.F64_le(Y, aL) == 0 {
		q = f
		goto c
	}
	if base.F64_eq(h, n) != 0 {
		q = f
		goto c
	}
	if base.F64_eq(t, A) != 0 {
		goto J
	}
	if base.F64_le(Y, base.F64_add(t, base.F64_div(base.F64_mul(base.F64_sub(O, h), base.F64_sub(A, t)), base.F64_sub(n, h)))) == 0 {
		q = f
		goto c
	}
J:
	q = f + 1
c:
	ak = R + 1
	if ak == ag {
		goto K
	}
	al = ak
L:
	R = al
	S = S + 1
	h = n
	t = A
	f = q
	goto B
h:
	C = C + 16
	goto n
C:
	am = f & 1
	goto p
D:
	aJ = n
	goto E
F:
	aK = n
	goto G
H:
	aL = A
	goto I
K:
	al = 0
	goto L
}
func Fn42900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bK, c, bp, bL, b, bM, C, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var E, bW, bX, bY, bZ, b0, b1, b2, b3, b4, F, b5, b6, b7, b8, b9 i
	var ca, cb, cc, cd, G, ce, cf, cg, ch, ci, cj, ck, cl, cm, ao, cn i
	var co, cp, cq, cr, cs, T, aW, ct, cu, U, aX, cv, cw, V, aY, cx i
	var cy, W, aZ, cz, cA, X, a0, cB, cC, Y, a1, cD, cE, cF, Z, a2 i
	var cG, cH, aa, a3, cI, a4, bq, br, ap, ab, aq, cJ, ac, a5, cK, cL i
	var cM, cN, cO, cP, ad, a6, cQ, cR, ae, a7, cS, cT, af, a8, cU, a9 i
	var bs, bt, ar, ag, as, cV, ah, ba, cW, cX, ai, bb, cY, bc, bu, bv i
	var at, aj, au i
	var h, bd, k, be, bf, bw, bx, bg, by, f, cZ, av, aw, c0, c1, c2 d
	var c3, s, c4, ax, ay, c5, c6, c7, c8, t, c9, az, aA, da, db, dc d
	var dd, w, de, aB, aC, df, dg, dh, di, x, bz, dj, aD, aE, dk, dl d
	var dm, dn, H, do, aF, aG, dp, dq, dr, ds, K, bA, dt, bB, du, bC d
	var n, dv, aH, aI, dw, dx, dy, dz, L, dA, aJ, aK, dB, dC, dD, dE d
	var N, y, ak, dF, dG, dH, al, dI, bh, e, dJ, aL, aM, dK, dL, dM d
	var dN, B, o, dO, aN, aO, dP, dQ, dR, dS, O, dT, aP, aQ, dU, dV d
	var dW, dX, P, dY, dZ, aR, aS, d0, d1, d2, d3, l, g, z, R, d4 d
	var d5, d6, am, d7, bi, q, bj, bD, bE, d8, aT, aU, d9, ea, eb, ec d
	var Q, ed, ee, ef, eg, aV, eh, bF, bG, bk, A, ei, ej, ek, an, el d
	var bl, r d
	var em, en, eo, ep, eq, bH, bm, er, es, bI, bn, bJ, bo j
	_, _, _ = cq, cr, cN
	bK = m.G0
	c = bK - 32
	m.G0 = c
	bp = Fn9012(m, 432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto x
	}
	b = Fn41958(m, bp, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10974240
	C = Fn9646(m, c+16, 1071258)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	h = Fn41900(m, l1, C)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto y
	}
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bT {
		goto z
	}
	bU = *I(p.Add(a, u(C)))
	bV = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
z:
	E = Fn9646(m, c+16, 1071266)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bd = Fn41900(m, l1, E)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto A
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b2 {
		goto B
	}
	b3 = *I(p.Add(a, u(E)))
	b4 = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
B:
	F = Fn9646(m, c+16, 1062904)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = Fn41900(m, l1, F)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto C
	}
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cb {
		goto D
	}
	cc = *I(p.Add(a, u(F)))
	cd = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
D:
	G = Fn9646(m, c+16, 1062912)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	be = Fn41900(m, l1, G)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto E
	}
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ck {
		goto F
	}
	cl = *I(p.Add(a, u(G)))
	cm = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
F:
	if base.F64_ne(h, k) != 0 {
		goto t
	}
	if base.F64_ne(bd, be) != 0 {
		goto t
	}
	ao = Fn41819(m, c+16, -25)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 403726925958
	*I(p.Add(a, v(u(c))+4)) = 566239
	*I(p.Add(a, u(c))) = 246019
	Fn41820(m, ao, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cP = m.G0
	ad = cP - 16
	m.G0 = ad
	a6 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(a6) {
		goto I
	}
	if u(a6) < 1044816030 {
		O = d(1)
		goto e
	}
	dO = Fn11982(m, o, d(0))
	a = m.M
	O = dO
e:
	m.G0 = ad + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 8))) = O
	cR = m.G0
	ae = cR - 16
	m.G0 = ae
	a7 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(a7) {
		goto J
	}
	if u(a7) < 1045430272 {
		P = o
		goto f
	}
	dT = Fn11985(m, o, d(0), 0)
	a = m.M
	P = dT
f:
	m.G0 = ae + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 408, 8))) = P
	dY = *D(p.Add(a, v(u(b))+296))
	cT = m.G0
	af = cT - 16
	m.G0 = af
	a8 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(a8) {
		goto K
	}
	if u(a8) < 1044816030 {
		l = d(1)
		goto g
	}
	dZ = Fn11982(m, e, d(0))
	a = m.M
	l = dZ
g:
	m.G0 = af + 16
	g = *D(p.Add(a, v(u(b))+376))
	z = base.F64_mul(l, dY)
	R = *D(p.Add(a, v(u(b))+304))
	if base.F64_eq(R, R)&base.F64_eq(z, z) != 0 {
		goto L
	}
	q = base.F64_add(z, R)
b:
	bj = base.F64_sub(q, g)
	if base.F64_le(base.F64_abs(bj), d(3.141592653589793)) != 0 {
		bE = bj
		goto M
	}
	bD = base.F64_add(bj, d(3.141592653589793))
	bE = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bD, d(6.283185307179586))), d(-6.283185307179586)), bD), d(-3.141592653589793))
M:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 8))) = bE
	cV = m.G0
	ah = cV - 16
	m.G0 = ah
	ba = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ba) {
		goto N
	}
	if u(ba) < 1045430272 {
		Q = g
		goto h
	}
	d8 = Fn11985(m, g, d(0), 0)
	a = m.M
	Q = d8
h:
	m.G0 = ah + 16
	*D(p.Add(a, v(u(b))+392)) = base.F64_div(d(0.5), Q)
	cX = m.G0
	ai = cX - 16
	m.G0 = ai
	bb = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bb) {
		goto O
	}
	if u(bb) < 1044381696 {
		aV = g
		goto r
	}
	ed = Fn11988(m, g, d(0), 0)
	a = m.M
	aV = ed
r:
	m.G0 = ai + 16
	*D(p.Add(a, v(u(b))+384)) = aV
	*J(p.Add(a, v(u(b))+32)) = 0
	*I(p.Add(a, u(b))) = 10973776
	eh = *D(p.Add(a, v(u(b))+368))
	bF = d(0.5)
	bG = base.F64_mul(eh, bF)
	*D(p.Add(a, v(u(b))+368)) = bG
	bk = *D(p.Add(a, v(u(b))+360))
	*D(p.Add(a, v(u(b))+360)) = base.F64_mul(bk, bk)
	*D(p.Add(a, v(u(b))+352)) = base.F64_div(bF, bk)
	A = base.F64_mul(B, R)
	if base.F64_eq(l, l)&base.F64_eq(A, A) != 0 {
		goto P
	}
	r = base.F64_add(A, l)
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 8))) = base.F64_sub(base.F64_sub(d(1.5707963267948966), r), bG)
	m.G0 = c + 32
	return b
s:
	cO = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, bp, 432)
	a = m.M
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
x:
	return 0
a:
	cM = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	cN = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(cM)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto s
y:
	bP = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bQ {
		goto Q
	}
	bR = *I(p.Add(a, u(C)))
	bS = *I(p.Add(a, v(u(C))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
	goto a
A:
	bY = i(m.ExcTag)
	en = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < bZ {
		goto R
	}
	b0 = *I(p.Add(a, u(E)))
	b1 = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(en)
		m.ExcPending = 1
	}
	goto a
C:
	b7 = i(m.ExcTag)
	eo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < b8 {
		goto S
	}
	b9 = *I(p.Add(a, u(F)))
	ca = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(eo)
		m.ExcPending = 1
	}
	goto a
E:
	cg = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ch {
		goto T
	}
	ci = *I(p.Add(a, u(G)))
	cj = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
	goto a
t:
	bf = base.F64_mul(base.F64_add(bd, be), d(0.5))
	if base.F64_le(base.F64_abs(bf), d(3.141592653589793)) != 0 {
		bx = bf
		goto U
	}
	bw = base.F64_add(bf, d(3.141592653589793))
	bx = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bw, d(6.283185307179586))), d(-6.283185307179586)), bw), d(-3.141592653589793))
U:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = bx
	bg = base.F64_sub(be, bd)
	if base.F64_le(base.F64_abs(bg), d(3.141592653589793)) != 0 {
		f = bg
		goto V
	}
	by = base.F64_add(bg, d(3.141592653589793))
	f = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(by, d(6.283185307179586))), d(-6.283185307179586)), by), d(-3.141592653589793))
V:
	cs = m.G0
	T = cs - 16
	m.G0 = T
	aW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aW) {
		goto W
	}
	if u(aW) < 1044816030 {
		s = d(1)
		goto i
	}
	cZ = Fn11982(m, k, d(0))
	a = m.M
	s = cZ
i:
	m.G0 = T + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8))) = s
	cu = m.G0
	U = cu - 16
	m.G0 = U
	aX = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aX) {
		goto X
	}
	if u(aX) < 1044816030 {
		t = d(1)
		goto j
	}
	c4 = Fn11982(m, h, d(0))
	a = m.M
	t = c4
j:
	m.G0 = U + 16
	*D(p.Add(a, v(u(b))+296)) = t
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = f
	cw = m.G0
	V = cw - 16
	m.G0 = V
	aY = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aY) {
		goto Y
	}
	if u(aY) < 1045430272 {
		w = h
		goto k
	}
	c9 = Fn11985(m, h, d(0), 0)
	a = m.M
	w = c9
k:
	m.G0 = V + 16
	*D(p.Add(a, v(u(b))+344)) = base.F64_mul(s, w)
	cy = m.G0
	W = cy - 16
	m.G0 = W
	aZ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aZ) {
		goto Z
	}
	if u(aZ) < 1045430272 {
		x = k
		goto l
	}
	de = Fn11985(m, k, d(0), 0)
	a = m.M
	x = de
l:
	m.G0 = W + 16
	*D(p.Add(a, v(u(b))+336)) = base.F64_mul(t, x)
	*D(p.Add(a, v(u(b))+320)) = x
	*D(p.Add(a, v(u(b))+304)) = w
	bz = base.F64_mul(t, s)
	cA = m.G0
	X = cA - 16
	m.G0 = X
	a0 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(a0) {
		goto aa
	}
	if u(a0) < 1045430272 {
		H = f
		goto m
	}
	dj = Fn11985(m, f, d(0), 0)
	a = m.M
	H = dj
m:
	m.G0 = X + 16
	*D(p.Add(a, v(u(b))+328)) = base.F64_mul(bz, H)
	cC = m.G0
	Y = cC - 16
	m.G0 = Y
	a1 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(a1) {
		goto ab
	}
	if u(a1) < 1044816030 {
		K = d(1)
		goto n
	}
	do = Fn11982(m, f, d(0))
	a = m.M
	K = do
n:
	m.G0 = Y + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_add(base.F64_mul(w, x), base.F64_mul(bz, K))
	bA = Fn42122(m, c+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+360)) = bA
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 8))) = base.F64_mul(bA, d(0.5))
	dt = *D(p.Add(a, v(u(b))+320))
	bB = *D(p.Add(a, v(u(b))+296))
	du = *D(p.Add(a, v(u(b))+304))
	bC = *D(p.Add(a, v(u(b))+312))
	n = *D(p.Add(a, v(u(b))+368))
	cF = m.G0
	Z = cF - 16
	m.G0 = Z
	a2 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(a2) {
		goto ac
	}
	if u(a2) < 1044816030 {
		L = d(1)
		goto o
	}
	dv = Fn11982(m, n, d(0))
	a = m.M
	L = dv
o:
	m.G0 = Z + 16
	cH = m.G0
	aa = cH - 16
	m.G0 = aa
	a3 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(a3) {
		goto ad
	}
	if u(a3) < 1045430272 {
		N = n
		goto p
	}
	dA = Fn11985(m, n, d(0), 0)
	a = m.M
	N = dA
p:
	m.G0 = aa + 16
	y = base.F64_mul(bC, N)
	ak = base.F64_sub(base.F64_mul(bB, dt), base.F64_mul(L, base.F64_mul(bC, du)))
	if base.F64_eq(ak, ak)&base.F64_eq(y, y) != 0 {
		goto ae
	}
	e = base.F64_add(y, ak)
d:
	cJ = m.G0
	ac = cJ - 16
	m.G0 = ac
	a5 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(a5) {
		goto af
	}
	if u(a5) < 1045430272 {
		B = e
		goto q
	}
	dJ = Fn11985(m, e, d(0), 0)
	a = m.M
	B = dJ
q:
	m.G0 = ac + 16
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(bB, B)
	o = Fn42012(m, c+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto H
G:
	cp = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 10891920
	cq = Fn8971(m, ao+8)
	a = m.M
	cr = Fn8959(m, ao)
	a = m.M
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(eq)
		m.ExcPending = 1
	}
	goto a
W:
	if !(u(aW) < 2146435072) {
		s = base.F64_sub(k, k)
		goto i
	}
	ct = Fn11984(m, k, T)
	a = m.M
	av = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	aw = *D(p.Add(a, u(T)))
	switch ct & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	c0 = Fn11982(m, aw, av)
	a = m.M
	s = c0
	goto i
ai:
	c3 = Fn11985(m, aw, av, 1)
	a = m.M
	s = c3
	goto i
ah:
	c2 = Fn11982(m, aw, av)
	a = m.M
	s = base.F64_neg(c2)
	goto i
ag:
	c1 = Fn11985(m, aw, av, 1)
	a = m.M
	s = base.F64_neg(c1)
	goto i
X:
	if !(u(aX) < 2146435072) {
		t = base.F64_sub(h, h)
		goto j
	}
	cv = Fn11984(m, h, U)
	a = m.M
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	ay = *D(p.Add(a, u(U)))
	switch cv & 3 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	}
	c5 = Fn11982(m, ay, ax)
	a = m.M
	t = c5
	goto j
al:
	c8 = Fn11985(m, ay, ax, 1)
	a = m.M
	t = c8
	goto j
ak:
	c7 = Fn11982(m, ay, ax)
	a = m.M
	t = base.F64_neg(c7)
	goto j
aj:
	c6 = Fn11985(m, ay, ax, 1)
	a = m.M
	t = base.F64_neg(c6)
	goto j
Y:
	if !(u(aY) < 2146435072) {
		w = base.F64_sub(h, h)
		goto k
	}
	cx = Fn11984(m, h, V)
	a = m.M
	az = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aA = *D(p.Add(a, u(V)))
	switch cx & 3 {
	default:
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	}
	da = Fn11985(m, aA, az, 1)
	a = m.M
	w = da
	goto k
ao:
	dd = Fn11982(m, aA, az)
	a = m.M
	w = base.F64_neg(dd)
	goto k
an:
	dc = Fn11985(m, aA, az, 1)
	a = m.M
	w = base.F64_neg(dc)
	goto k
am:
	db = Fn11982(m, aA, az)
	a = m.M
	w = db
	goto k
Z:
	if !(u(aZ) < 2146435072) {
		x = base.F64_sub(k, k)
		goto l
	}
	cz = Fn11984(m, k, W)
	a = m.M
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aC = *D(p.Add(a, u(W)))
	switch cz & 3 {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	}
	df = Fn11985(m, aC, aB, 1)
	a = m.M
	x = df
	goto l
ar:
	di = Fn11982(m, aC, aB)
	a = m.M
	x = base.F64_neg(di)
	goto l
aq:
	dh = Fn11985(m, aC, aB, 1)
	a = m.M
	x = base.F64_neg(dh)
	goto l
ap:
	dg = Fn11982(m, aC, aB)
	a = m.M
	x = dg
	goto l
aa:
	if !(u(a0) < 2146435072) {
		H = base.F64_sub(f, f)
		goto m
	}
	cB = Fn11984(m, f, X)
	a = m.M
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aE = *D(p.Add(a, u(X)))
	switch cB & 3 {
	default:
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	}
	dk = Fn11985(m, aE, aD, 1)
	a = m.M
	H = dk
	goto m
au:
	dn = Fn11982(m, aE, aD)
	a = m.M
	H = base.F64_neg(dn)
	goto m
at:
	dm = Fn11985(m, aE, aD, 1)
	a = m.M
	H = base.F64_neg(dm)
	goto m
as:
	dl = Fn11982(m, aE, aD)
	a = m.M
	H = dl
	goto m
ab:
	if !(u(a1) < 2146435072) {
		K = base.F64_sub(f, f)
		goto n
	}
	cD = Fn11984(m, f, Y)
	a = m.M
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	aG = *D(p.Add(a, u(Y)))
	switch cD & 3 {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	}
	dp = Fn11982(m, aG, aF)
	a = m.M
	K = dp
	goto n
ax:
	ds = Fn11985(m, aG, aF, 1)
	a = m.M
	K = ds
	goto n
aw:
	dr = Fn11982(m, aG, aF)
	a = m.M
	K = base.F64_neg(dr)
	goto n
av:
	dq = Fn11985(m, aG, aF, 1)
	a = m.M
	K = base.F64_neg(dq)
	goto n
ac:
	if !(u(a2) < 2146435072) {
		L = base.F64_sub(n, n)
		goto o
	}
	cG = Fn11984(m, n, Z)
	a = m.M
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	aI = *D(p.Add(a, u(Z)))
	switch cG & 3 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	dw = Fn11982(m, aI, aH)
	a = m.M
	L = dw
	goto o
aA:
	dz = Fn11985(m, aI, aH, 1)
	a = m.M
	L = dz
	goto o
az:
	dy = Fn11982(m, aI, aH)
	a = m.M
	L = base.F64_neg(dy)
	goto o
ay:
	dx = Fn11985(m, aI, aH, 1)
	a = m.M
	L = base.F64_neg(dx)
	goto o
ad:
	if !(u(a3) < 2146435072) {
		N = base.F64_sub(n, n)
		goto p
	}
	cI = Fn11984(m, n, aa)
	a = m.M
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	aK = *D(p.Add(a, u(aa)))
	switch cI & 3 {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	}
	dB = Fn11985(m, aK, aJ, 1)
	a = m.M
	N = dB
	goto p
aD:
	dE = Fn11982(m, aK, aJ)
	a = m.M
	N = base.F64_neg(dE)
	goto p
aC:
	dD = Fn11985(m, aK, aJ, 1)
	a = m.M
	N = base.F64_neg(dD)
	goto p
aB:
	dC = Fn11982(m, aK, aJ)
	a = m.M
	N = dC
	goto p
ae:
	bH = base.I64_reinterpret_f64(ak)
	a4 = base.I32_wrap_i64(j(v(bH) >> 32))
	bq = base.I32_wrap_i64(bH)
	if a4+-1072693248|bq == 0 {
		dF = Fn11980(m, y)
		a = m.M
		e = dF
		goto d
	}
	br = i(u(a4)>>30) & 2
	bm = base.I64_reinterpret_f64(y)
	ap = br | base.I32_wrap_i64(j(v(bm)>>63))
	ab = base.I32_wrap_i64(j(v(bm)>>32)) & 2147483647
	if ab|base.I32_wrap_i64(bm) != 0 {
		goto aE
	}
	switch ap {
	default:
		bh = y
	case 2:
		goto aF
	case 3:
		goto aG
	}
u:
	e = bh
	goto d
aE:
	aq = a4 & 2147483647
	if aq|bq != 0 {
		goto aH
	}
	e = base.F64_copysign(d(1.5707963267948966), y)
	goto d
aG:
	e = d(-3.141592653589793)
	goto d
aF:
	e = d(3.141592653589793)
	goto d
aH:
	if aq != 2146435072 {
		goto aI
	}
	if ab == 2146435072 {
		dG = *D(p.Add(a, base.MemoryEA(m, v(u(ap<<3)), 9826144, 8)))
		e = dG
		goto d
	}
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(ap<<3)), 9826176, 8)))
	bh = dI
	goto u
aI:
	if ab == 2146435072 {
		goto aJ
	}
	if u(ab) <= u(aq+67108864) {
		goto aK
	}
aJ:
	e = base.F64_copysign(d(1.5707963267948966), y)
	goto d
aK:
	if br == 0 {
		goto aL
	}
	if u(ab+67108864) < u(aq) {
		al = d(0)
		goto aM
	}
aL:
	dH = Fn11980(m, base.F64_abs(base.F64_div(y, ak)))
	a = m.M
	al = dH
aM:
	switch ap {
	default:
		bh = al
		goto u
	case 1:
		goto aN
	case 2:
		goto aO
	case 3:
	}
	e = base.F64_add(base.F64_add(al, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto d
aO:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(al, d(-1.2246467991473532e-16)))
	goto d
aN:
	e = base.F64_neg(al)
	goto d
af:
	if !(u(a5) < 2146435072) {
		B = base.F64_sub(e, e)
		goto q
	}
	cK = Fn11984(m, e, ac)
	a = m.M
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	aM = *D(p.Add(a, u(ac)))
	switch cK & 3 {
	default:
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	}
	dK = Fn11985(m, aM, aL, 1)
	a = m.M
	B = dK
	goto q
aR:
	dN = Fn11982(m, aM, aL)
	a = m.M
	B = base.F64_neg(dN)
	goto q
aQ:
	dM = Fn11985(m, aM, aL, 1)
	a = m.M
	B = base.F64_neg(dM)
	goto q
aP:
	dL = Fn11982(m, aM, aL)
	a = m.M
	B = dL
	goto q
I:
	if !(u(a6) < 2146435072) {
		O = base.F64_sub(o, o)
		goto e
	}
	cQ = Fn11984(m, o, ad)
	a = m.M
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	aO = *D(p.Add(a, u(ad)))
	switch cQ & 3 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	dP = Fn11982(m, aO, aN)
	a = m.M
	O = dP
	goto e
aU:
	dS = Fn11985(m, aO, aN, 1)
	a = m.M
	O = dS
	goto e
aT:
	dR = Fn11982(m, aO, aN)
	a = m.M
	O = base.F64_neg(dR)
	goto e
aS:
	dQ = Fn11985(m, aO, aN, 1)
	a = m.M
	O = base.F64_neg(dQ)
	goto e
J:
	if !(u(a7) < 2146435072) {
		P = base.F64_sub(o, o)
		goto f
	}
	cS = Fn11984(m, o, ae)
	a = m.M
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	aQ = *D(p.Add(a, u(ae)))
	switch cS & 3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	dU = Fn11985(m, aQ, aP, 1)
	a = m.M
	P = dU
	goto f
aX:
	dX = Fn11982(m, aQ, aP)
	a = m.M
	P = base.F64_neg(dX)
	goto f
aW:
	dW = Fn11985(m, aQ, aP, 1)
	a = m.M
	P = base.F64_neg(dW)
	goto f
aV:
	dV = Fn11982(m, aQ, aP)
	a = m.M
	P = dV
	goto f
K:
	if !(u(a8) < 2146435072) {
		l = base.F64_sub(e, e)
		goto g
	}
	cU = Fn11984(m, e, af)
	a = m.M
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	aS = *D(p.Add(a, u(af)))
	switch cU & 3 {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	}
	d0 = Fn11982(m, aS, aR)
	a = m.M
	l = d0
	goto g
a0:
	d3 = Fn11985(m, aS, aR, 1)
	a = m.M
	l = d3
	goto g
aZ:
	d2 = Fn11982(m, aS, aR)
	a = m.M
	l = base.F64_neg(d2)
	goto g
aY:
	d1 = Fn11985(m, aS, aR, 1)
	a = m.M
	l = base.F64_neg(d1)
	goto g
L:
	bI = base.I64_reinterpret_f64(R)
	a9 = base.I32_wrap_i64(j(v(bI) >> 32))
	bs = base.I32_wrap_i64(bI)
	if a9+-1072693248|bs == 0 {
		d4 = Fn11980(m, z)
		a = m.M
		q = d4
		goto b
	}
	bt = i(u(a9)>>30) & 2
	bn = base.I64_reinterpret_f64(z)
	ar = bt | base.I32_wrap_i64(j(v(bn)>>63))
	ag = base.I32_wrap_i64(j(v(bn)>>32)) & 2147483647
	if ag|base.I32_wrap_i64(bn) != 0 {
		goto a1
	}
	switch ar {
	default:
		bi = z
	case 2:
		goto a2
	case 3:
		goto a3
	}
v:
	q = bi
	goto b
a1:
	as = a9 & 2147483647
	if as|bs != 0 {
		goto a4
	}
	q = base.F64_copysign(d(1.5707963267948966), z)
	goto b
a3:
	q = d(-3.141592653589793)
	goto b
a2:
	q = d(3.141592653589793)
	goto b
a4:
	if as != 2146435072 {
		goto a5
	}
	if ag == 2146435072 {
		d5 = *D(p.Add(a, base.MemoryEA(m, v(u(ar<<3)), 9826144, 8)))
		q = d5
		goto b
	}
	d7 = *D(p.Add(a, base.MemoryEA(m, v(u(ar<<3)), 9826176, 8)))
	bi = d7
	goto v
a5:
	if ag == 2146435072 {
		goto a6
	}
	if u(ag) <= u(as+67108864) {
		goto a7
	}
a6:
	q = base.F64_copysign(d(1.5707963267948966), z)
	goto b
a7:
	if bt == 0 {
		goto a8
	}
	if u(ag+67108864) < u(as) {
		am = d(0)
		goto a9
	}
a8:
	d6 = Fn11980(m, base.F64_abs(base.F64_div(z, R)))
	a = m.M
	am = d6
a9:
	switch ar {
	default:
		bi = am
		goto v
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
	}
	q = base.F64_add(base.F64_add(am, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
bb:
	q = base.F64_sub(d(3.141592653589793), base.F64_add(am, d(-1.2246467991473532e-16)))
	goto b
ba:
	q = base.F64_neg(am)
	goto b
N:
	if !(u(ba) < 2146435072) {
		Q = base.F64_sub(g, g)
		goto h
	}
	cW = Fn11984(m, g, ah)
	a = m.M
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	aU = *D(p.Add(a, u(ah)))
	switch cW & 3 {
	default:
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	}
	d9 = Fn11985(m, aU, aT, 1)
	a = m.M
	Q = d9
	goto h
be:
	ec = Fn11982(m, aU, aT)
	a = m.M
	Q = base.F64_neg(ec)
	goto h
bd:
	eb = Fn11985(m, aU, aT, 1)
	a = m.M
	Q = base.F64_neg(eb)
	goto h
bc:
	ea = Fn11982(m, aU, aT)
	a = m.M
	Q = ea
	goto h
O:
	if !(u(bb) < 2146435072) {
		aV = base.F64_sub(g, g)
		goto r
	}
	cY = Fn11984(m, g, ai)
	a = m.M
	ee = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	ef = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	eg = Fn11988(m, ee, ef, cY&1)
	a = m.M
	aV = eg
	goto r
P:
	bJ = base.I64_reinterpret_f64(l)
	bc = base.I32_wrap_i64(j(v(bJ) >> 32))
	bu = base.I32_wrap_i64(bJ)
	if bc+-1072693248|bu == 0 {
		ei = Fn11980(m, A)
		a = m.M
		r = ei
		goto c
	}
	bv = i(u(bc)>>30) & 2
	bo = base.I64_reinterpret_f64(A)
	at = bv | base.I32_wrap_i64(j(v(bo)>>63))
	aj = base.I32_wrap_i64(j(v(bo)>>32)) & 2147483647
	if aj|base.I32_wrap_i64(bo) != 0 {
		goto bf
	}
	switch at {
	default:
		bl = A
	case 2:
		goto bg
	case 3:
		goto bh
	}
w:
	r = bl
	goto c
bf:
	au = bc & 2147483647
	if au|bu != 0 {
		goto bi
	}
	r = base.F64_copysign(d(1.5707963267948966), A)
	goto c
bh:
	r = d(-3.141592653589793)
	goto c
bg:
	r = d(3.141592653589793)
	goto c
bi:
	if au != 2146435072 {
		goto bj
	}
	if aj == 2146435072 {
		ej = *D(p.Add(a, base.MemoryEA(m, v(u(at<<3)), 9826144, 8)))
		r = ej
		goto c
	}
	el = *D(p.Add(a, base.MemoryEA(m, v(u(at<<3)), 9826176, 8)))
	bl = el
	goto w
bj:
	if aj == 2146435072 {
		goto bk
	}
	if u(aj) <= u(au+67108864) {
		goto bl
	}
bk:
	r = base.F64_copysign(d(1.5707963267948966), A)
	goto c
bl:
	if bv == 0 {
		goto bm
	}
	if u(aj+67108864) < u(au) {
		an = d(0)
		goto bn
	}
bm:
	ek = Fn11980(m, base.F64_abs(base.F64_div(A, l)))
	a = m.M
	an = ek
bn:
	switch at {
	default:
		bl = an
		goto w
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
	}
	r = base.F64_add(base.F64_add(an, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
bp:
	r = base.F64_sub(d(3.141592653589793), base.F64_add(an, d(-1.2246467991473532e-16)))
	goto c
bo:
	r = base.F64_neg(an)
	goto c
}
func Fn43684(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var aO, c, aP, e, o, aQ, ab, aR, aS, w, ac, aT, aU, ad, f, g i
	var q, x, ae, af, ag, y, z, ah, ai, A, aj, ak, al, C, D, am i
	var an, E, ao, ap, aV, aW, aX, aY, aZ, d, a0, a1, F, aq, a2, G i
	var ar, H, as, a3, K, at, r, au, L, av, aw, ax, N, a4, O, P i
	var a5, ay, Q, a6, R, a7, a8, a9, ba, bb, bc, az, bd, h, aA, aB i
	var be, aC, bf, bg, bh, bi, S, T, s, aD, V, bj, aE, bk, aF, aG i
	var bl, aH, bm, l, bn, bo, bp, W, bq, br, X, bs, bt, Y, Z, t i
	var aI, aa, bu, aJ, bv, aK, aL, bw, bx, aM, aN, by, bz, bA, bB, n i
	var bC i
	var bD, bE, bF j
	_, _, _, _, _, _ = aS, a8, bb, bm, bA, bC
	aO = m.G0
	c = aO - 1808
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = 0
	*J(p.Add(a, v(u(c))+772)) = 0
	base.MemoryFill(m, c+232, i(0), i(537))
	aP = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aP+384)), 0, 4)))
	o = l0 + 844
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aQ&15 != 0 {
		goto h
	}
	ab = 0
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(ab), base.Ui32(i(10))))
	if aR == ab {
		goto i
	}
h:
	aS = Fn9547(m, o, 0)
	a = m.M
i:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1296, 1))) = b(w)
	ac = Fn43631(m, l0, c+232, w, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ac != 0 {
		n = ac
		goto c
	}
	aU = m.G1
	ad = aU + 496
	f = l0 + 36
	g = 0
j:
	q = c + 232
	x = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ae == x {
		A = x
		goto k
	}
	af = 0
	ag = ae
	y = f
l:
	if ag&255 == 47 {
		goto m
	}
	z = af
n:
	ah = y + 1
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if ai != 0 {
		af = z
		ag = ai
		y = ah
		goto l
	}
	A = z
k:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aj == 0 {
		E = x
		goto o
	}
	ak = 0
	al = aj
	C = q
p:
	if al&255 == 47 {
		goto q
	}
	D = ak
r:
	am = C + 1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if an != 0 {
		ak = D
		al = an
		C = am
		goto p
	}
	E = D
o:
	if A != 0 {
		goto s
	}
	ao = 0
t:
	if E != 0 {
		goto u
	}
	ap = 0
v:
	aV = Fn9471(m, f+ao, q+ap)
	a = m.M
	if aV == 0 {
		goto w
	}
	aW = Fn52202(m, c+232, c+88, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto x
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if aY != 44 {
		goto y
	}
	*I(p.Add(a, u(ad))) = 0
	aC = g
z:
	bf = Fn43632(m, l0, c+232, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		g = aC
		goto j
	}
b:
	bx = i(*B(p.Add(a, v(u(c))+1296)))
	if bx != 0 {
		goto A
	}
	n = 0
c:
	bC = Fn9550(m, o)
	a = m.M
	m.G0 = c + 1808
	return n
a:
	return 0
B:
	bA = Fn9629(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	n = -7
	goto c
C:
	if l2 != 0 {
		goto b
	}
	aH = c + 784
	bm = Fn9465(m, aH, c+232)
	a = m.M
	l = g + 1
D:
	bn = Fn9471(m, f, c+232)
	a = m.M
	if bn == 0 {
		X = l
		goto d
	}
	bo = Fn52202(m, c+232, c+88, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		W = l
		goto E
	}
	bF = *J(p.Add(a, v(u(c))+176))
	if l1 <= bF {
		X = l
		goto d
	}
	W = l + 1
E:
	bq = Fn43632(m, l0, c+232, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		l = W
		goto D
	}
	X = W + 1
d:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 52, 4)))
	Y = 1867
	Z = 0
	t = -40
F:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[13]))), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[14]))), 0, 4)))
	if Y < aa {
		goto e
	}
	if aI+aa <= Y {
		goto e
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	aJ = 2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+(Y-aa)<<(uint(aJ)%32)+Z<<(uint(aJ)%32))), 0, 4)))
	aL = bv
G:
	*I(p.Add(a, v(u(c))+60)) = X
	*I(p.Add(a, v(u(c))+56)) = g
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+48)) = aH
	Fn25222(m, e, 1, 1867, aL, c+48)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
w:
	if l2 != 0 {
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 52, 4)))
	S = 1868
	T = 0
	s = -40
H:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[13]))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[14]))), 0, 4)))
	if S < V {
		goto f
	}
	if aD+V <= S {
		goto f
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	aE = 2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+(S-V)<<(uint(aE)%32)+T<<(uint(aE)%32))), 0, 4)))
	aG = bk
I:
	*I(p.Add(a, u(c))) = c + 232
	Fn25222(m, e, 1, 1868, aG, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
m:
	z = y
	goto n
q:
	D = C
	goto r
s:
	ao = A - f + 1
	goto t
u:
	ap = E - q + 1
	goto v
x:
	bE = *J(p.Add(a, v(u(c))+176))
	if l1 <= bE {
		goto b
	}
	az = Fn43676(m, l0, c+232)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if az != 0 {
		goto C
	}
	h = 0
J:
	aA = c + 1296 + h
	if h == 511 {
		goto K
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+232+h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(aB)
	if aB != 0 {
		h = h + 1
		goto J
	}
L:
	aC = g + 1
	goto z
y:
	if e == 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+32)) = c + 232
	Fn25222(m, e, 1, 1377, 151252, c+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = -7
	goto c
M:
	d = Fn9626(m, c+72)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = 0
	aq = Fn64572(m, a1, 65536, F, F)
	a = m.M
	if aq == F {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 3
N:
	a2 = *I(p.Add(a, u(d)))
	G = 0
	ar = Fn64572(m, a2, 2, G, G)
	a = m.M
	if ar == G {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 10852
O:
	H = 513253
P:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if as == 47 {
		goto Q
	}
	if as != 92 {
		H = H + -1
		goto P
	}
Q:
	a3 = *I(p.Add(a, u(d)))
	K = 0
	at = Fn64572(m, a3, 128, K, K)
	a = m.M
	if at == K {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 6522
R:
	r = 26
S:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[31]))), 0, 1))))
	if au == 47 {
		goto g
	}
	if au == 92 {
		goto g
	}
	L = -1
	av = r + L
	if av != L {
		r = av
		goto S
	}
	aw = L
T:
	ax = aw + 513228
	N = 0
	a4 = *I(p.Add(a, u(d)))
	O = Fn64572(m, a4, 64, N, N)
	a = m.M
	if O == N {
		goto U
	}
	if ax != 0 {
		goto V
	}
	P = 9359917
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	a5 = Fn9478(m, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = a5
U:
	ay = 378111
	Q = 0
	a6 = *I(p.Add(a, u(d)))
	R = Fn64572(m, a6, 256, Q, Q)
	a = m.M
	if R == Q {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = ay
	a7 = Fn9478(m, ay)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = a7
X:
	*I(p.Add(a, v(u(c))+16)) = c + 232
	a8 = Fn9627(m, d, 10852, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto Y
	}
	goto B
g:
	aw = r
	goto T
Y:
	ba = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn9629(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
V:
	P = ax
	goto W
K:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(be)
	goto L
Z:
	aG = 433701
	goto I
f:
	aF = s + 4
	if aF != 0 {
		T = aD + T
		s = aF
		goto H
	}
	goto Z
aa:
	aL = 433701
	goto G
e:
	aK = t + 4
	if aK != 0 {
		Z = aI + Z
		t = aK
		goto F
	}
	goto aa
A:
	aM = 1
	aN = 0
	by = Fn43673(m, l0, c+1296, aM, aN, aM, aN, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	n = by
	goto c
}
func Fn43847(m *base.Module, l0 int32) {
	a := m.M
	var T, b, A, B, C, U, D, V, E, W, F, X, Y, d, G, Z i
	var e, H, o, K, q, r, aa, L, c, ab, N, ac, f, ad, ae, O i
	var af, g, ag, ah, ai, P, aj, ak, Q, s, R, t, w, al, am, h i
	var an, ao, k, ap, aq, l, ar, as, n, at, au i
	var S, x, av, y, aw, ax, z, ay j
	T = m.G0
	b = T - 48
	m.G0 = b
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = S
	A = b + 28
	*I(p.Add(a, v(u(b))+24)) = A
	B = b + 16
	*I(p.Add(a, v(u(b))+12)) = B
	*J(p.Add(a, v(u(b))+16)) = S
	*I(p.Add(a, v(u(b))+4)) = 255
	C = b + 4
	Fn43849(m, b+40, b+24, C, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	D = b + 4
	Fn43849(m, b+40, b+24, D, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 1
	E = b + 4
	Fn43850(m, b+40, b+12, E, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 2
	F = b + 4
	Fn43850(m, b+40, b+12, F, F)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(b))+12))
	d = Y
c:
	if d == B {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Z = *I(p.Add(a, v(u(b))+24))
	e = Z
d:
	if e != A {
		goto f
	}
	H = *I(p.Add(a, v(u(d))+4))
	if H == 0 {
		goto g
	}
	o = H
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K != 0 {
		o = K
		goto h
	}
	d = o
	goto c
e:
	l = *I(p.Add(a, v(u(b))+16))
	if l == 0 {
		goto i
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn43852(m, ar)
	a = m.M
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn43852(m, as)
	a = m.M
	Fn9018(m, l, 20)
	a = m.M
i:
	n = *I(p.Add(a, v(u(b))+28))
	if n == 0 {
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn43853(m, at)
	a = m.M
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn43853(m, au)
	a = m.M
	Fn9018(m, n, 20)
	a = m.M
j:
	m.G0 = b + 48
	return
a:
	am = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if h == 0 {
		goto k
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn43852(m, an)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn43852(m, ao)
	a = m.M
	Fn9018(m, h, 20)
	a = m.M
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if k == 0 {
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn43853(m, ap)
	a = m.M
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn43853(m, aq)
	a = m.M
	Fn9018(m, k, 20)
	a = m.M
l:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	return
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	c = Fn9012(m, 48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	*I(p.Add(a, v(u(c))+8)) = L
	*I(p.Add(a, v(u(c))+4)) = G
	*I(p.Add(a, u(c))) = 10998040
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = x
	N = Fn9012(m, 40)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = Fn9646(m, N, 9359917)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto m
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = y
	O = Fn9012(m, 40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	g = Fn9646(m, O, 9359917)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = z
	*I(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, v(u(b))+4)) = G
	P = b + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = P
	Fn43851(m, b+40, l0+4, P, b+36)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 24, 4))) = c
	Q = *I(p.Add(a, v(u(e))+4))
	if Q == 0 {
		goto o
	}
	s = Q
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if R != 0 {
		s = R
		goto p
	}
	e = s
	goto d
g:
	q = d
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if base.B2i32(q == aa) == 0 {
		q = r
		goto q
	}
	d = r
	goto c
b:
	ai = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 48)
	a = m.M
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
m:
	ae = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, N, 40)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
n:
	ah = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, O, 40)
	a = m.M
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto b
o:
	t = e
r:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if base.B2i32(t == al) == 0 {
		t = w
		goto r
	}
	e = w
	goto d
}
func Fn45334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var R, T, b, U, d, V, r, W, X, s, Y, Z, t, aa, ab, w i
	var ac, ad, x, ae, af, e, ag, f, ah, ai, aj, ak, al, l, n, y i
	var am, an, ao, z, o, q, A, ap, aq, ar, B, c, as, at, au, av i
	var C, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, D, E, F, G, H, aM, aN, g, aO, aP, K, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, L, N, O, P, Q i
	var a5, h, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be j
	_, _, _, _, _ = W, Y, aa, ac, ae
	R = 0
	T = m.G0
	b = T - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l3
	*I(p.Add(a, v(u(b))+116)) = R
	a7 = *J(p.Add(a, base.MemoryEA(m, 0, 11015824, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a7
	a8 = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = a8
	*J(p.Add(a, v(u(b))+108)) = 0
	a9 = *J(p.Add(a, k[33]))
	*J(p.Add(a, v(u(b))+24)) = a9
	Fn45329(m, b+108, b+24, b+48, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = Fn9646(m, b+24, 311452)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		e = b + 24
		goto a
	}
	r = d + 12
	W = Fn9646(m, r, 61394)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		e = r
		goto a
	}
	s = d + 24
	Y = Fn9646(m, s, 67710)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		e = s
		goto a
	}
	t = d + 36
	aa = Fn9646(m, t, 438402)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		e = t
		goto a
	}
	w = d + 48
	ac = Fn9646(m, w, 89730)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		e = w
		goto a
	}
	x = d + 60
	ae = Fn9646(m, x, 404775)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		e = x
		goto a
	}
	*I(p.Add(a, v(u(b))+104)) = 0
	*J(p.Add(a, v(u(b))+96)) = 0
	Fn16335(m, b+96, d, d+72, 6)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	o = 72
f:
	q = b + 24 + o
	A = -1
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+A)), 0, 1))))
	if A < ap {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
g:
	B = o + -12
	if B != 0 {
		o = B
		goto f
	}
	c = Fn45330(m, b+24, l1, l2, b+124, l4, b+120, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = 11015852
	*I(p.Add(a, v(u(b))+16)) = 18884
	*I(p.Add(a, v(u(b))+8)) = 18885
	Fn45333(m, l0, b+108, b+96, c, b+8, l7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	aP = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if K == 0 {
		goto i
	}
	aQ = *I(p.Add(a, v(u(b))+8))
	m.T0[K].(func(*base.Module, i))(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto j
	}
i:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < aT {
		goto k
	}
	aU = *I(p.Add(a, v(u(c))+44))
	aV = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
k:
	aW = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < aW {
		goto l
	}
	aX = *I(p.Add(a, v(u(c))+28))
	aY = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
l:
	aZ = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aZ {
		goto m
	}
	a0 = *I(p.Add(a, v(u(c))+12))
	a1 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
m:
	a2 = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < a2 {
		goto n
	}
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
n:
	*I(p.Add(a, v(u(b))+24)) = b + 96
	L = b + 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		goto o
	}
	Fn14958(m, N, O)
	a = m.M
	P = *I(p.Add(a, u(L)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Fn9018(m, Q, a5-Q)
	a = m.M
o:
	h = *I(p.Add(a, v(u(b))+108))
	if h == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+112)) = h
	a6 = *I(p.Add(a, v(u(b))+116))
	Fn9018(m, h, a6-h)
	a = m.M
p:
	m.G0 = b + 128
	return
b:
	return
d:
	aN = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if g == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = g
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	Fn9018(m, g, aO-g)
	a = m.M
q:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto b
a:
	ag = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if b+24 == e {
		goto r
	}
	f = e + -12
s:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
	if -1 < ah {
		goto t
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
t:
	if f != b+24 {
		f = f + -12
		goto s
	}
r:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto d
e:
	al = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = 72
u:
	n = b + 24 + l
	y = -1
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+y)), 0, 1))))
	if y < am {
		goto v
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	Fn9018(m, an, ao&2147483647)
	a = m.M
v:
	z = l + -12
	if z != 0 {
		l = z
		goto u
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto d
c:
	aL = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b + 96
	D = b + 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		goto w
	}
	Fn14958(m, E, F)
	a = m.M
	G = *I(p.Add(a, u(D)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, H, aM-H)
	a = m.M
w:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto d
h:
	au = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if C == 0 {
		goto x
	}
	aw = *I(p.Add(a, v(u(b))+8))
	m.T0[C].(func(*base.Module, i))(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto y
	}
x:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < az {
		goto z
	}
	aA = *I(p.Add(a, v(u(c))+44))
	aB = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
z:
	aC = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < aC {
		goto A
	}
	aD = *I(p.Add(a, v(u(c))+28))
	aE = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
A:
	aF = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aF {
		goto B
	}
	aG = *I(p.Add(a, v(u(c))+12))
	aH = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
B:
	aI = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aI {
		goto C
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto c
y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, T, c, U, V, W, X, Y, Z, aa, E, ab, F, ac, ad, ae i
	var af, ag, G, ah, ai, aj, ak, al, am, an, H, ao, ap, aq, ar, as i
	var at, au, av, n, aw, d, ax, ay, o, K, az, q, L, e, N, r i
	var aA, aB, aC, O, f, aD, s, t, aE, aF, w, P, l, Q, x, R i
	var y, aG, z, A, aH, C, D, aI, aJ, aK, aL, aM, aN, aO, aP, S i
	var aQ, aR, aS, aT, g, aU, aV i
	var aW, aX, aY j
	_, _, _, _, _, _, _ = U, af, aI, aL, aO, aR, aU
	h = 0
	T = m.G0
	c = T - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 60, 64))) = h
	*I(p.Add(a, v(u(c))+56)) = h
	*I(p.Add(a, v(u(c))+52)) = 9359917
	*B(p.Add(a, v(u(c))+51)) = b(h)
	*B(p.Add(a, v(u(c))+28)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = c + 52
	*I(p.Add(a, v(u(c))+40)) = c + 60
	*I(p.Add(a, v(u(c))+36)) = c + 56
	*I(p.Add(a, v(u(c))+32)) = c + 51
	if l0 == 2 {
		goto e
	}
	U = 0
	V = *I(p.Add(a, base.MemoryEA32(m, 0, 18381780, 18381784)))
	W = *I(p.Add(a, base.MemoryEA32(m, 0, 18381784, 18381788)))
	X = *I(p.Add(a, base.MemoryEA32(m, 0, 18381788, 18381792)))
	Fn45465(m, c+12, V, W, X, 18381800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = i(*B(p.Add(a, v(u(c))+12)))
	if Z != 1 {
		goto e
	}
	aa = 1
	*B(p.Add(a, v(u(c))+51)) = b(aa)
	*I(p.Add(a, v(u(c))+52)) = 156241
	g = 0
b:
	aU = Fn45409(m, c+28)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	m.G0 = c + 64
	return g
h:
	aR = Fn9629(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = 1
	*B(p.Add(a, v(u(c))+51)) = b(aT)
	g = 0
	goto b
i:
	S = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, base.MemoryEA32(m, u(S), 1712, 1716))) = n
	aQ = 1
	*B(p.Add(a, base.MemoryEA32(m, u(n), 177, 178))) = b(aQ)
	g = S
	goto b
a:
	aN = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = Fn45409(m, c+28)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
c:
	return 0
e:
	E = Fn9012(m, 14248)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 1
	ac = Fn45626(m, E, l1, 17703620, 17703624, 17703628, 17703632, 17703636, 17703640, 17703644, 17703648, F, l2, base.B2i32(l0 != F))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+60)) = ac
	af = Fn45406(m, 18381696, l0, c+56)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+56))
	ah = *I(p.Add(a, v(u(c))+60))
	ai = *I(p.Add(a, base.MemoryEA32(m, u(ah), 1512, 1516)))
	aj = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA32(m, u(aj), 20, 24)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, G, ai)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 4 {
		goto k
	}
	an = 1
	*B(p.Add(a, v(u(c))+51)) = b(an)
	*I(p.Add(a, v(u(c))+52)) = 156213
	g = 0
	goto b
j:
	ae = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, E, 14248)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
k:
	H = *I(p.Add(a, v(u(c))+60))
	ao = *I(p.Add(a, v(u(c))+56))
	ap = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA32(m, u(ap), 28, 32)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, H, ao)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		at = 1
		*B(p.Add(a, v(u(c))+51)) = b(at)
		*I(p.Add(a, v(u(c))+52)) = 15285
		g = 0
		goto b
	}
	au = *I(p.Add(a, v(u(c))+60))
	av = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, base.MemoryEA32(m, u(au), 1508, 1512))) = av
	n = Fn45604(m, 18381816, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+52)) = 477170
	d = Fn9626(m, c+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	o = 0
	K = Fn64572(m, ay, 65536, o, o)
	a = m.M
	if K == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA32(m, u(K), 0, 8))) = 1
l:
	az = *I(p.Add(a, u(d)))
	q = 0
	L = Fn64572(m, az, 2, q, q)
	a = m.M
	if L == q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA32(m, u(L), 0, 8))) = 10962
m:
	e = 36
n:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[34]))), 0, 1))))
	if N == 47 {
		goto o
	}
	if N != 92 {
		e = e + -1
		goto n
	}
o:
	r = 0
	if e == 30 {
		goto p
	}
	if e != 16 {
		f = r
		goto d
	}
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[35]))), 0, 1))))
	if aA != 112 {
		f = r
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[36]))), 0, 1))))
	if aB != 108 {
		f = r
		goto d
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[37]))), 0, 1))))
	if aC == 95 {
		goto q
	}
	O = 0
r:
	f = O
d:
	if f == 0 {
		goto f
	}
	aD = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, aD, 512, s, s)
	a = m.M
	if t == s {
		goto f
	}
	*I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4))) = f
	aE = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(t), 4, 8))) = aE
f:
	aF = *I(p.Add(a, u(d)))
	w = 0
	P = Fn64572(m, aF, 128, w, w)
	a = m.M
	if P == w {
		goto s
	}
	*J(p.Add(a, base.MemoryEA32(m, u(P), 0, 8))) = 239
s:
	l = 36
t:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[34]))), 0, 1))))
	if Q == 47 {
		goto g
	}
	if Q == 92 {
		goto g
	}
	x = -1
	R = l + x
	if R != x {
		l = R
		goto t
	}
	y = x
u:
	aG = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, aG, 64, z, z)
	a = m.M
	if A == z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA32(m, u(A), 4, 8))) = 35 - y
	*I(p.Add(a, u(A))) = y + 503060
v:
	aH = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, aH, 256, C, C)
	a = m.M
	if D == C {
		goto w
	}
	*I(p.Add(a, base.MemoryEA32(m, u(D), 4, 8))) = 10
	*I(p.Add(a, u(D))) = 323523
w:
	*I(p.Add(a, u(c))) = l2
	aI = Fn9627(m, d, 10962, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto x
	}
	goto h
q:
	O = 305676
	goto r
x:
	aK = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn9629(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
g:
	y = l
	goto u
}
func Fn45551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cj, z, A, d, Q, h, b, ck, C, e, R, k, l, cl, cm, cn i
	var co, cp, cq, cr, cs, ct, cu, cv, D, am, an, cw, T, cx, aX, cy i
	var U, cz, aY, cA, E, cB, F, aZ, a0, a1, V, a2, cC, cD, ao, ap i
	var aq, s, cE, W, ar, t, cF, a3, cG, a4, cH, a5, as, at, au, a6 i
	var a7, a8, a9, ba, av, cI, X, cJ, bb, cK, Y, cL, bc, cM, G, cN i
	var H, bd, be, bf, Z, bg, cO, cP, aw, ax, cQ, cR, cS, cT, f, g i
	var n, o, cU, aa, cV, bh, cW, bi, cX, bj, ay, az, aA, bk, bl, bm i
	var bn, bo, aB, cY, J, cZ, w, c0, K, c1, bp, c2, bq, c3, br, aC i
	var aD, aE, bs, bt, bu, bv, bw, aF, c4, c5, c6, bx, c7, by, aG, aH i
	var aI, bz, bA, bB, bC, bD, aJ, c8, c9, da, ab, db, bE, dc, ac, dd i
	var bF, de, L, df, N, bG, bH, bI, ad, bJ, dg, dh, bK, bL, di, dj i
	var dk, dl, q, r, x, y, bM, bN, ae, bO, bP, bQ, dm, bR, dn, bS i
	var aK, aL, aM, bT, bU, bV, bW, bX, aN, bY, do, aO, af, dp, aP, bZ i
	var ag, dq, b0, dr, b1, aQ, aR, aS, b2, b3, b4, b5, b6, aT, ds, dt i
	var b7, du, aU, aV, dv, aW, b8, dw, b9, dx, ca, dy, cb, cc, ah, ai i
	var dz, aj, dA, cd, dB, ak, dC, ce, dD, O, dE, P, cf, cg, ch, al i
	var ci, c, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS i
	var dT, dU, dV, dW i
	var dX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cx, cz, cE, cF, cJ, cL, cU, cV, cZ, c1, db, dd, dA, dC
	cj = m.G0
	z = cj - 96
	m.G0 = z
	A = l0 + 40
	d = l0 + 12
	Q = l0 + 24
	h = l0 + 28
	b = Fn45555(m, z+52, A, l0, d, Q, h)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto c
	}
	C = l1 + 40
	e = l1 + 12
	R = l1 + 24
	k = l1 + 28
	l = Fn45555(m, z+8, C, l1, e, R, k)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto o
	}
	D = 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(an) < u(am) {
		c = D
		goto a
	}
	if am != an {
		ao = am
		ap = an
		goto p
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	cx = base.B2i32(T < 0)
	if T < 0 {
		goto q
	}
	aX = l0
r:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	cz = base.B2i32(U < 0)
	if U < 0 {
		goto s
	}
	aY = l1
t:
	cA = *I(p.Add(a, v(u(l1))+4))
	if U < 0 {
		goto u
	}
	E = U
v:
	cB = *I(p.Add(a, v(u(l0))+4))
	if T < 0 {
		goto w
	}
	F = T
x:
	if u(E) < u(F) {
		goto y
	}
	aZ = F
z:
	a0 = Fn9463(m, aX, aY, aZ)
	a = m.M
	if a0 != 0 {
		V = a0
		goto d
	}
	if F == E {
		V = 0
		goto d
	}
	if u(F) < u(E) {
		goto A
	}
	a1 = 1
B:
	V = a1
d:
	a2 = 0
	if 0 < base.I32_extend8_s(base.B2i32(a2 < V)-base.B2i32(V < a2)) {
		c = D
		goto a
	}
	cC = *I(p.Add(a, u(C)))
	cD = *I(p.Add(a, u(A)))
	ao = cD
	ap = cC
p:
	if ao != ap {
		aw = ao
		ax = ap
		goto C
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	cE = base.B2i32(s < 0)
	if s < 0 {
		goto D
	}
	W = s
E:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	cF = base.B2i32(t < 0)
	if t < 0 {
		goto F
	}
	a3 = t
G:
	if W != a3 {
		f = s
		g = t
		n = aq
		o = ar
		goto e
	}
	cG = *I(p.Add(a, u(l0)))
	if s < 0 {
		goto H
	}
	a4 = l0
I:
	cH = *I(p.Add(a, u(l1)))
	if t < 0 {
		goto J
	}
	a5 = l1
K:
	as = 0
	if W == as {
		av = as
		goto f
	}
	at = a4
	au = a5
	a6 = W
L:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if a7 != a8 {
		goto M
	}
	a9 = 1
	ba = a6 + -1
	if ba != 0 {
		at = at + a9
		au = au + a9
		a6 = ba
		goto L
	}
	av = as
f:
	if av != 0 {
		f = s
		g = t
		n = aq
		o = ar
		goto e
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	cJ = base.B2i32(X < 0)
	if X < 0 {
		goto N
	}
	bb = d
O:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	cL = base.B2i32(Y < 0)
	if Y < 0 {
		goto P
	}
	bc = e
Q:
	cM = *I(p.Add(a, v(u(e))+4))
	if Y < 0 {
		goto R
	}
	G = Y
S:
	cN = *I(p.Add(a, v(u(d))+4))
	if X < 0 {
		goto T
	}
	H = X
U:
	if u(G) < u(H) {
		goto V
	}
	bd = H
W:
	be = Fn9463(m, bb, bc, bd)
	a = m.M
	if be != 0 {
		Z = be
		goto g
	}
	if H == G {
		Z = 0
		goto g
	}
	if u(H) < u(G) {
		goto X
	}
	bf = 1
Y:
	Z = bf
g:
	bg = 0
	if 0 < base.I32_extend8_s(base.B2i32(bg < Z)-base.B2i32(Z < bg)) {
		c = D
		goto a
	}
	cO = *I(p.Add(a, u(C)))
	cP = *I(p.Add(a, u(A)))
	aw = cP
	ax = cO
C:
	if aw != ax {
		bK = aw
		bL = ax
		goto Z
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	cS = *I(p.Add(a, v(u(l1))+4))
	cT = *I(p.Add(a, v(u(l0))+4))
	f = cR
	g = cQ
	n = cT
	o = cS
e:
	cU = base.B2i32(base.I32_extend8_s(f) < 0)
	if base.I32_extend8_s(f) < 0 {
		goto aa
	}
	aa = f
ab:
	cV = base.B2i32(base.I32_extend8_s(g) < 0)
	if base.I32_extend8_s(g) < 0 {
		goto ac
	}
	bh = g
ad:
	if aa != bh {
		q = f
		r = g
		x = n
		y = o
		goto b
	}
	cW = *I(p.Add(a, u(l0)))
	if base.I32_extend8_s(f) < 0 {
		goto ae
	}
	bi = l0
af:
	cX = *I(p.Add(a, u(l1)))
	if base.I32_extend8_s(g) < 0 {
		goto ag
	}
	bj = l1
ah:
	ay = 0
	if aa == ay {
		aB = ay
		goto h
	}
	az = bi
	aA = bj
	bk = aa
ai:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if bl != bm {
		goto aj
	}
	bn = 1
	bo = bk + -1
	if bo != 0 {
		az = az + bn
		aA = aA + bn
		bk = bo
		goto ai
	}
	aB = ay
h:
	if aB != 0 {
		q = f
		r = g
		x = n
		y = o
		goto b
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	cZ = base.B2i32(J < 0)
	if J < 0 {
		goto ak
	}
	w = J
al:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	c1 = base.B2i32(K < 0)
	if K < 0 {
		goto am
	}
	bp = K
an:
	if w != bp {
		q = f
		r = g
		x = n
		y = o
		goto b
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if J < 0 {
		goto ao
	}
	bq = d
ap:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if K < 0 {
		goto aq
	}
	br = e
ar:
	aC = 0
	if w == aC {
		aF = aC
		goto i
	}
	aD = bq
	aE = br
	bs = w
as:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if bt != bu {
		goto at
	}
	bv = 1
	bw = bs + -1
	if bw != 0 {
		aD = aD + bv
		aE = aE + bv
		bs = bw
		goto as
	}
	aF = aC
i:
	if aF != 0 {
		goto au
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if u(c5) < u(c4) {
		c = D
		goto a
	}
au:
	c6 = *I(p.Add(a, u(d)))
	if J < 0 {
		goto av
	}
	bx = d
aw:
	c7 = *I(p.Add(a, u(e)))
	if K < 0 {
		goto ax
	}
	by = e
ay:
	aG = 0
	if w == aG {
		aJ = aG
		goto j
	}
	aH = bx
	aI = by
	bz = w
az:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bA != bB {
		goto aA
	}
	bC = 1
	bD = bz + -1
	if bD != 0 {
		aH = aH + bC
		aI = aI + bC
		bz = bD
		goto az
	}
	aJ = aG
j:
	if aJ != 0 {
		q = f
		r = g
		x = n
		y = o
		goto b
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if c8 != c9 {
		q = f
		r = g
		x = n
		y = o
		goto b
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	db = base.B2i32(ab < 0)
	if ab < 0 {
		goto aB
	}
	bE = h
aC:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	dd = base.B2i32(ac < 0)
	if ac < 0 {
		goto aD
	}
	bF = k
aE:
	de = *I(p.Add(a, v(u(k))+4))
	if ac < 0 {
		goto aF
	}
	L = ac
aG:
	df = *I(p.Add(a, v(u(h))+4))
	if ab < 0 {
		goto aH
	}
	N = ab
aI:
	if u(L) < u(N) {
		goto aJ
	}
	bG = N
aK:
	bH = Fn9463(m, bE, bF, bG)
	a = m.M
	if bH != 0 {
		ad = bH
		goto k
	}
	if N == L {
		ad = 0
		goto k
	}
	if u(N) < u(L) {
		goto aL
	}
	bI = 1
aM:
	ad = bI
k:
	bJ = 0
	if 0 < base.I32_extend8_s(base.B2i32(bJ < ad)-base.B2i32(ad < bJ)) {
		c = D
		goto a
	}
	dg = *I(p.Add(a, u(C)))
	dh = *I(p.Add(a, u(A)))
	bK = dh
	bL = dg
Z:
	if bK != bL {
		c = 0
		goto a
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	dk = *I(p.Add(a, v(u(l1))+4))
	dl = *I(p.Add(a, v(u(l0))+4))
	q = dj
	r = di
	x = dl
	y = dk
b:
	bM = 0
	bN = base.I32_extend8_s(q)
	if bN < bM {
		goto aN
	}
	ae = q
aO:
	bO = base.I32_extend8_s(r)
	if bO < 0 {
		goto aP
	}
	bP = r
aQ:
	if ae != bP {
		c = bM
		goto a
	}
	bQ = 0
	dm = *I(p.Add(a, u(l0)))
	if bN < bQ {
		goto aR
	}
	bR = l0
aS:
	dn = *I(p.Add(a, u(l1)))
	if bO < 0 {
		goto aT
	}
	bS = l1
aU:
	aK = 0
	if ae == aK {
		aN = aK
		goto l
	}
	aL = bR
	aM = bS
	bT = ae
aV:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if bU != bV {
		goto aW
	}
	bW = 1
	bX = bT + -1
	if bX != 0 {
		aL = aL + bW
		aM = aM + bW
		bT = bX
		goto aV
	}
	aN = aK
l:
	if aN != 0 {
		c = bQ
		goto a
	}
	bY = 0
	do = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if aO < bY {
		goto aX
	}
	af = aO
aY:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if aP < 0 {
		goto aZ
	}
	bZ = aP
a0:
	if af != bZ {
		c = bY
		goto a
	}
	ag = 0
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aO < ag {
		goto a1
	}
	b0 = d
a2:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aP < 0 {
		goto a3
	}
	b1 = e
a4:
	aQ = 0
	if af == aQ {
		aT = aQ
		goto m
	}
	aR = b0
	aS = b1
	b2 = af
a5:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	if b3 != b4 {
		goto a6
	}
	b5 = 1
	b6 = b2 + -1
	if b6 != 0 {
		aR = aR + b5
		aS = aS + b5
		b2 = b6
		goto a5
	}
	aT = aQ
m:
	if aT != 0 {
		c = ag
		goto a
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ds != dt {
		c = ag
		goto a
	}
	b7 = 0
	du = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if aU < b7 {
		goto a7
	}
	aV = aU
a8:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if aW < 0 {
		goto a9
	}
	b8 = aW
ba:
	if aV != b8 {
		cb = b7
		goto bb
	}
	dw = *I(p.Add(a, u(h)))
	if aU < 0 {
		goto bc
	}
	b9 = h
bd:
	dx = *I(p.Add(a, u(k)))
	if aW < 0 {
		goto be
	}
	ca = k
bf:
	dy = Fn9463(m, b9, ca, aV)
	a = m.M
	cb = base.B2i32(dy == 0)
bb:
	if cb == 0 {
		c = ag
		goto a
	}
	cc = 44
	ah = l0 + cc
	ai = l1 + cc
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 11, 1))))
	dA = base.B2i32(aj < 0)
	if aj < 0 {
		goto bg
	}
	cd = ah
bh:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 11, 1))))
	dC = base.B2i32(ak < 0)
	if ak < 0 {
		goto bi
	}
	ce = ai
bj:
	dD = *I(p.Add(a, v(u(ai))+4))
	if ak < 0 {
		goto bk
	}
	O = ak
bl:
	dE = *I(p.Add(a, v(u(ah))+4))
	if aj < 0 {
		goto bm
	}
	P = aj
bn:
	if u(O) < u(P) {
		goto bo
	}
	cf = P
bp:
	cg = Fn9463(m, cd, ce, cf)
	a = m.M
	if cg != 0 {
		al = cg
		goto n
	}
	if P == O {
		al = 0
		goto n
	}
	if u(P) < u(O) {
		goto bq
	}
	ch = 1
br:
	al = ch
n:
	ci = 0
	c = base.B2i32(0 < base.I32_extend8_s(base.B2i32(ci < al)-base.B2i32(al < ci)))
a:
	dF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 43, 1))))
	if -1 < dF {
		goto bs
	}
	dG = *I(p.Add(a, v(u(l))+32))
	dH = *I(p.Add(a, v(u(l))+40))
	Fn9018(m, dG, dH&2147483647)
	a = m.M
bs:
	dI = i(*S(p.Add(a, v(u(l))+27)))
	if -1 < dI {
		goto bt
	}
	dJ = *I(p.Add(a, v(u(l))+16))
	dK = *I(p.Add(a, v(u(l))+24))
	Fn9018(m, dJ, dK&2147483647)
	a = m.M
bt:
	dL = i(*S(p.Add(a, v(u(l))+15)))
	if -1 < dL {
		goto bu
	}
	dM = *I(p.Add(a, v(u(l))+4))
	dN = *I(p.Add(a, v(u(l))+12))
	Fn9018(m, dM, dN&2147483647)
	a = m.M
bu:
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < dO {
		goto bv
	}
	dP = *I(p.Add(a, v(u(b))+32))
	dQ = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, dP, dQ&2147483647)
	a = m.M
bv:
	dR = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < dR {
		goto bw
	}
	dS = *I(p.Add(a, v(u(b))+16))
	dT = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, dS, dT&2147483647)
	a = m.M
bw:
	dU = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < dU {
		goto bx
	}
	dV = *I(p.Add(a, v(u(b))+4))
	dW = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, dV, dW&2147483647)
	a = m.M
bx:
	m.G0 = z + 96
	return c
c:
	return 0
o:
	cm = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < cn {
		goto by
	}
	co = *I(p.Add(a, v(u(b))+32))
	cp = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, co, cp&2147483647)
	a = m.M
by:
	cq = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cq {
		goto bz
	}
	cr = *I(p.Add(a, v(u(b))+16))
	cs = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, cr, cs&2147483647)
	a = m.M
bz:
	ct = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < ct {
		goto bA
	}
	cu = *I(p.Add(a, v(u(b))+4))
	cv = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
bA:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto c
q:
	aX = cw
	goto r
s:
	aY = cy
	goto t
u:
	E = cA
	goto v
w:
	F = cB
	goto x
y:
	aZ = E
	goto z
A:
	a1 = -1
	goto B
D:
	W = aq
	goto E
F:
	a3 = ar
	goto G
H:
	a4 = cG
	goto I
J:
	a5 = cH
	goto K
M:
	av = a7 - a8
	goto f
N:
	bb = cI
	goto O
P:
	bc = cK
	goto Q
R:
	G = cM
	goto S
T:
	H = cN
	goto U
V:
	bd = G
	goto W
X:
	bf = -1
	goto Y
aa:
	aa = n
	goto ab
ac:
	bh = o
	goto ad
ae:
	bi = cW
	goto af
ag:
	bj = cX
	goto ah
aj:
	aB = bl - bm
	goto h
ak:
	w = cY
	goto al
am:
	bp = c0
	goto an
ao:
	bq = c2
	goto ap
aq:
	br = c3
	goto ar
at:
	aF = bt - bu
	goto i
av:
	bx = c6
	goto aw
ax:
	by = c7
	goto ay
aA:
	aJ = bA - bB
	goto j
aB:
	bE = da
	goto aC
aD:
	bF = dc
	goto aE
aF:
	L = de
	goto aG
aH:
	N = df
	goto aI
aJ:
	bG = L
	goto aK
aL:
	bI = -1
	goto aM
aN:
	ae = x
	goto aO
aP:
	bP = y
	goto aQ
aR:
	bR = dm
	goto aS
aT:
	bS = dn
	goto aU
aW:
	aN = bU - bV
	goto l
aX:
	af = do
	goto aY
aZ:
	bZ = dp
	goto a0
a1:
	b0 = dq
	goto a2
a3:
	b1 = dr
	goto a4
a6:
	aT = b3 - b4
	goto m
a7:
	aV = du
	goto a8
a9:
	b8 = dv
	goto ba
bc:
	b9 = dw
	goto bd
be:
	ca = dx
	goto bf
bg:
	cd = dz
	goto bh
bi:
	ce = dB
	goto bj
bk:
	O = dD
	goto bl
bm:
	P = dE
	goto bn
bo:
	cf = O
	goto bp
bq:
	ch = -1
	goto br
}
func Fn45557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var X, e, c, Y, Z, x, aa, ab, o, ac, q, d, r, ad, y, E i
	var F, ae, af, ag, ah, ai, s, G, K, aj, f, L, N, O, P, Q i
	var R, ak, al, am, an, g, ao, ap, T, aq, n, U, V, W, ar, as i
	var at, au, av, aw, ax, ay, az, aA i
	var z, A, t, C, aB, aC, aD, D, aE, aF, aG, l, aH, aI, aJ, aK j
	var aL, aM, w, aN, aO, aP, aQ, aR, aS j
	_, _, _ = ak, am, az
	X = m.G0
	e = X - 32
	m.G0 = e
	c = Fn45585(m, l0, 841995, l1, l2, l3, l4, l6, l7, l8, l9, l11, l12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6424, 1))) = b(Z)
	x = 0
	*H(p.Add(a, v(u(c))+3348)) = h(x)
	*I(p.Add(a, v(u(c))+3292)) = x
	*I(p.Add(a, v(u(c))+3264)) = l10
	*I(p.Add(a, v(u(c))+3260)) = l5
	*B(p.Add(a, v(u(c))+1966)) = b(x)
	*I(p.Add(a, u(c))) = 11017196
	aa = Fn9646(m, c+6428, 9359917)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 7992, 8))) = 257698041066
	o = 0
	*H(p.Add(a, v(u(c))+v(k[38]))) = h(o)
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8000, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8028, 8))) = 1095216660480
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8676, 1))) = b(o)
	*I(p.Add(a, v(u(c))+v(k[39]))) = o
	*B(p.Add(a, v(u(c))+v(k[40]))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[41]))), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[42]))), 0, 8))) = z
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17697192, 4)))
	*I(p.Add(a, v(u(c))+v(k[43]))) = ac
	base.MemoryFill(m, c+9146, i(0), i(512))
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 9692, 8))) = A
	q = 0
	*B(p.Add(a, v(u(c))+v(k[44]))) = b(q)
	*I(p.Add(a, v(u(c))+v(k[45]))) = q
	*J(p.Add(a, v(u(c))+v(k[46]))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 9700, 8))) = 4294967295
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9716, 1))) = b(q)
	*I(p.Add(a, v(u(c))+v(k[48]))) = q
	*I(p.Add(a, v(u(c))+v(k[49]))) = 11020736
	base.MemoryFill(m, c+9720, i(0), i(537))
	d = 0
	*B(p.Add(a, v(u(c))+v(k[50]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[51]))) = b(d)
	*B(p.Add(a, v(u(c))+1967)) = b(d)
	*B(p.Add(a, v(u(c))+1710)) = b(d)
	*B(p.Add(a, v(u(c))+v(k[52]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[53]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[54]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[55]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[56]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[57]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[58]))) = b(d)
	*B(p.Add(a, v(u(c))+3862)) = b(d)
	*B(p.Add(a, v(u(c))+3350)) = b(d)
	*B(p.Add(a, v(u(c))+2194)) = b(d)
	*B(p.Add(a, v(u(c))+2064)) = b(d)
	*B(p.Add(a, v(u(c))+2740)) = b(d)
	*B(p.Add(a, v(u(c))+2227)) = b(d)
	*B(p.Add(a, v(u(c))+v(k[59]))) = b(d)
	*B(p.Add(a, v(u(c))+2097)) = b(d)
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[60]))), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 10260, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 10276, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[61]))), 0, 8))) = t
	r = Fn9012(m, 72)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = C
	*I(p.Add(a, v(u(c))+v(k[62]))) = r
	y = 0
	*I(p.Add(a, v(u(c))+v(k[63]))) = y
	*I(p.Add(a, v(u(c))+v(k[64]))) = 3
	*B(p.Add(a, v(u(c))+v(k[65]))) = b(y)
	*I(p.Add(a, v(u(c))+v(k[66]))) = 1
	*J(p.Add(a, v(u(c))+v(k[67]))) = C
	E = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(r+E)), 0, 4))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8))) = C
	aB = *J(p.Add(a, k[68]))
	*J(p.Add(a, v(u(c))+v(k[69]))) = aB
	aC = *J(p.Add(a, k[70]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[71]))), 0, 8))) = aC
	F = Fn9012(m, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn44844(m, F, c+1140)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+3292)) = 0
	*I(p.Add(a, v(u(c))+3256)) = af
	ai = m.G0
	s = ai - 32
	G = s + 16
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = D
	K = s + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = D
	aE = *J(p.Add(a, v(u(s))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3268)), 0, 8))) = aE
	aF = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3276)), 0, 8))) = aF
	aG = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3284)), 0, 8))) = aG
	*I(p.Add(a, v(u(c))+3344)) = 0
	aj = m.G0
	f = aj - 48
	L = f + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = l
	N = f + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = l
	O = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = l
	P = f + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = l
	Q = f + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = l
	aH = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3296)), 0, 8))) = aH
	aI = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3304)), 0, 8))) = aI
	aJ = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3312)), 0, 8))) = aJ
	aK = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3320)), 0, 8))) = aK
	aL = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3328)), 0, 8))) = aL
	aM = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3336)), 0, 8))) = aM
	R = c + 1516
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = R
	ak = Fn9423(m, c+8700, 222, 1487427, e+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, u(e))) = R
	am = Fn9423(m, c+8923, 222, 1489297, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = Fn9012(m, 40)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(ap)
	T = g + 4
	base.MemoryFill(m, T, i(0), i(36))
	aq = m.G0
	n = aq - 32
	U = n + 8
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = w
	V = n + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = w
	W = n + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = w
	aN = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aN
	aO = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 8))) = aO
	aP = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 8))) = aP
	aQ = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 8))) = aQ
	*I(p.Add(a, v(u(c))+v(k[72]))) = g
	m.G0 = e + 32
	return c
b:
	return 0
c:
	ay = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	az = Fn45586(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto b
a:
	ar = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 10287, 1))))
	if -1 < as {
		goto e
	}
	at = *I(p.Add(a, v(u(c))+v(k[73])))
	au = *I(p.Add(a, v(u(c))+v(k[61])))
	Fn9018(m, at, au&2147483647)
	a = m.M
e:
	av = i(*S(p.Add(a, v(u(c))+v(k[74]))))
	if -1 < av {
		goto f
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ax = *I(p.Add(a, v(u(c))+v(k[75])))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto c
d:
	ah = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, F, 16)
	a = m.M
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
}
func Fn45855(m *base.Module, l0 int32) int32 {
	a := m.M
	var bS, n, bT, bU, bV, aP, aQ, bW, bX, b, ag, G, aR, H, ah, bY i
	var o, aS, aT, bZ, b0, J, aU, ai, b1, q, aV, aW, b2, aj, e, ak i
	var b3, aX, K, aY, aZ, r, a0, b4, L, b5, b6, a1, al, a2, am, an i
	var b7, b8, b9, ca, a3, cb, c, ao, N, a4, O, ap, cc, s, a5, a6 i
	var cd, ce, P, a7, aq, cf, t, a8, a9, cg, ar, d, as, Q, ba, R i
	var at, ch, w, bb, bc, ci, cj, S, bd, au, ck, x, be, bf, cl, av i
	var h, aw, cm, bg, T, bh, bi, y, bj, cn, U, co, cp, cq, bk, cr i
	var bl, ax, bm, ay, az, cs, bn, f, aA, V, bo, W, aB, ct, z, bp i
	var bq, cu, cv, X, br, aC, cw, A, bs, bt, cx, aD, aE, j, aF, cy i
	var bu, Y, bv, aG, cz, C, bw, bx, cA, Z, by, cB, cC, cD, cE, bz i
	var cF, bA, aH, bB, aI, aJ, cG, bC, bD, g, aK, aa, bE, ab, aL, cH i
	var D, bF, bG, cI, cJ, ac, bH, aM, cK, E, bI, bJ, cL, ad, aN, cM i
	var bK, ae, bL, aO, cN, F, bM, bN, cO, af, bO, cP, cQ, cR, cS, bP i
	var cT, bQ, bR, cU, l i
	_, _, _, _, _, _, _, _, _, _, _, _ = bY, b1, cc, cf, ch, ck, ct, cw, cz, cH, cK, cN
	bS = m.G0
	n = bS - 16
	m.G0 = n
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 904, 1))))
	if bU != 1 {
		goto t
	}
	bV = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18381860, 4)))
	if aP == bV {
		goto u
	}
	aQ = 1
	bW = Fn45790(m, l0, aP, aQ)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		l = aQ
		goto b
	}
u:
	b = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if ag == b {
		goto c
	}
	G = 18381848
	aR = G
	H = ag
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	bY = base.B2i32(ah < b)
	if ah < b {
		goto w
	}
	o = H
x:
	if ah < b {
		goto y
	}
	aS = 0
z:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(H+aS)), 0, 4)))
	if aT != 0 {
		aR = o
		H = aT
		goto v
	}
	if o != G {
		goto A
	}
B:
	J = ag
	aU = G
C:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	b1 = base.B2i32(ai < b)
	if ai < b {
		goto D
	}
	q = J
E:
	if ai < b {
		goto F
	}
	aV = 0
G:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(J+aV)), 0, 4)))
	if aW != 0 {
		J = aW
		aU = q
		goto C
	}
	if q == G {
		goto c
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if b < b2 {
		goto c
	}
	aj = q + 24
m:
	e = aj
d:
	ak = 18382896
	b3 = 0
	aX = *I(p.Add(a, k[76]))
	if aX == b3 {
		L = ak
		goto e
	}
	K = aX
	aY = 18381848
H:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if aZ < 0 {
		goto I
	}
	r = K
J:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(aZ)>>29)&4)), 0, 4)))
	if a0 != 0 {
		K = a0
		aY = r
		goto H
	}
	if r == 18381848 {
		L = ak
		goto e
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if 0 < b4 {
		L = ak
		goto e
	}
	L = r + 24
e:
	if e != L {
		goto K
	}
	bC = 0
L:
	bD = bC
M:
	g = 1
	aK = *I(p.Add(a, k[76]))
	if aK == 0 {
		goto f
	}
	aa = 18381848
	bE = aa
	ab = aK
N:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	cH = base.B2i32(aL < g)
	if aL < g {
		goto O
	}
	D = ab
P:
	if aL < g {
		goto Q
	}
	bF = 0
R:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ab+bF)), 0, 4)))
	if bG != 0 {
		bE = D
		ab = bG
		goto N
	}
	if D != aa {
		goto S
	}
T:
	ac = aK
	bH = aa
U:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	cK = base.B2i32(aM < g)
	if aM < g {
		goto V
	}
	E = ac
W:
	if aM < g {
		goto X
	}
	bI = 0
Y:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac+bI)), 0, 4)))
	if bJ != 0 {
		ac = bJ
		bH = E
		goto U
	}
	if E == aa {
		goto f
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if g < cL {
		goto f
	}
	ad = E + 24
n:
	aN = 18382896
	cM = 0
	bK = *I(p.Add(a, k[76]))
	if bK == cM {
		af = aN
		goto g
	}
	ae = bK
	bL = 18381848
Z:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	cN = base.B2i32(aO < 1)
	if aO < 1 {
		goto aa
	}
	F = ae
ab:
	if aO < 1 {
		goto ac
	}
	bM = 0
ad:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ae+bM)), 0, 4)))
	if bN != 0 {
		ae = bN
		bL = F
		goto Z
	}
	if F == 18381848 {
		af = aN
		goto g
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if 1 < cO {
		af = aN
		goto g
	}
	af = F + 24
g:
	if ad == af {
		l = bD
		goto b
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	cP = Fn23811(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto ae
	}
	bQ = bO
	bR = 881167
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bR
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = bQ + 1516
	Fn52178(m, 3139, 0, n)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	l = 1
b:
	m.G0 = n + 16
	return l
t:
	d = 0
	as = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if as == d {
		goto h
	}
	Q = 18381848
	ba = Q
	R = as
ag:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	ch = base.B2i32(at < d)
	if at < d {
		goto ah
	}
	w = R
ai:
	if at < d {
		goto aj
	}
	bb = 0
ak:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(R+bb)), 0, 4)))
	if bc != 0 {
		ba = w
		R = bc
		goto ag
	}
	if w != Q {
		goto al
	}
am:
	S = as
	bd = Q
an:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	ck = base.B2i32(au < d)
	if au < d {
		goto ao
	}
	x = S
ap:
	if au < d {
		goto aq
	}
	be = 0
ar:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(S+be)), 0, 4)))
	if bf != 0 {
		S = bf
		bd = x
		goto an
	}
	if x == Q {
		goto h
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if d < cl {
		goto h
	}
	av = x + 24
o:
	h = av
p:
	aw = 18382896
	cm = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18381848, 4)))
	if bg == cm {
		U = aw
		goto i
	}
	T = bg
	bh = 18381848
as:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	if bi < 0 {
		goto at
	}
	y = T
au:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(bi)>>29)&4)), 0, 4)))
	if bj != 0 {
		T = bj
		bh = y
		goto as
	}
	if y == 18381848 {
		U = aw
		goto i
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if 0 < cn {
		U = aw
		goto i
	}
	U = y + 24
i:
	if h != U {
		goto av
	}
	bn = 0
aw:
	f = 1
	aA = *I(p.Add(a, k[76]))
	if aA == 0 {
		goto j
	}
	V = 18381848
	bo = V
	W = aA
ax:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	ct = base.B2i32(aB < f)
	if aB < f {
		goto ay
	}
	z = W
az:
	if aB < f {
		goto aA
	}
	bp = 0
aB:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(W+bp)), 0, 4)))
	if bq != 0 {
		bo = z
		W = bq
		goto ax
	}
	if z != V {
		goto aC
	}
aD:
	X = aA
	br = V
aE:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	cw = base.B2i32(aC < f)
	if aC < f {
		goto aF
	}
	A = X
aG:
	if aC < f {
		goto aH
	}
	bs = 0
aI:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(X+bs)), 0, 4)))
	if bt != 0 {
		X = bt
		br = A
		goto aE
	}
	if A == V {
		goto j
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if f < cx {
		goto j
	}
	aD = A + 24
q:
	aE = bn
	j = aD
r:
	aF = 18382896
	cy = 0
	bu = *I(p.Add(a, k[76]))
	if bu == cy {
		Z = aF
		goto k
	}
	Y = bu
	bv = 18381848
aJ:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	cz = base.B2i32(aG < 1)
	if aG < 1 {
		goto aK
	}
	C = Y
aL:
	if aG < 1 {
		goto aM
	}
	bw = 0
aN:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(Y+bw)), 0, 4)))
	if bx != 0 {
		Y = bx
		bv = C
		goto aJ
	}
	if C == 18381848 {
		Z = aF
		goto k
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	if 1 < cA {
		Z = aF
		goto k
	}
	Z = C + 24
k:
	if j == Z {
		l = aE
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	cB = Fn23811(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto aO
	}
	bQ = by
	bR = 881367
	goto af
a:
	return 0
c:
	aj = 18382896
	goto m
w:
	o = aR
	goto x
y:
	aS = 4
	goto z
A:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if b < bZ {
		goto B
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	aj = b0
	goto m
D:
	q = aU
	goto E
F:
	aV = 4
	goto G
I:
	r = aY
	goto J
K:
	b5 = Fn7962(m, e+16, 9359917)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto aP
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if a1 == 0 {
		goto aQ
	}
	al = a1
aR:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if a2 != 0 {
		al = a2
		goto aR
	}
	e = al
	goto d
aP:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	b9 = *I(p.Add(a, v(u(l0))+1024))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 904, 1))))
	a3 = Fn45790(m, l0, b8, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if a3 != 0 {
		bC = a3
		goto L
	}
	c = 0
	ao = *I(p.Add(a, k[76]))
	if ao == c {
		goto l
	}
	N = 18381848
	a4 = N
	O = ao
aS:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	cc = base.B2i32(ap < c)
	if ap < c {
		goto aT
	}
	s = O
aU:
	if ap < c {
		goto aV
	}
	a5 = 0
aW:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(O+a5)), 0, 4)))
	if a6 != 0 {
		a4 = s
		O = a6
		goto aS
	}
	if s != N {
		goto aX
	}
aY:
	P = ao
	a7 = N
aZ:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	cf = base.B2i32(aq < c)
	if aq < c {
		goto a0
	}
	t = P
a1:
	if aq < c {
		goto a2
	}
	a8 = 0
a3:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(P+a8)), 0, 4)))
	if a9 != 0 {
		P = a9
		a7 = t
		goto aZ
	}
	if t == N {
		goto l
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if c < cg {
		goto l
	}
	ar = t + 24
s:
	e = ar
	goto d
aQ:
	am = e
a4:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if base.B2i32(am == b7) == 0 {
		am = an
		goto a4
	}
	e = an
	goto d
l:
	ar = 18382896
	goto s
aT:
	s = a4
	goto aU
aV:
	a5 = 4
	goto aW
aX:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if c < cd {
		goto aY
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	ar = ce
	goto s
a0:
	t = a7
	goto a1
a2:
	a8 = 4
	goto a3
h:
	av = 18382896
	goto o
ah:
	w = ba
	goto ai
aj:
	bb = 4
	goto ak
al:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if d < ci {
		goto am
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	av = cj
	goto o
ao:
	x = bd
	goto ap
aq:
	be = 4
	goto ar
at:
	y = bh
	goto au
av:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	cp = *I(p.Add(a, v(u(l0))+1024))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 904, 1))))
	bk = Fn45790(m, l0, co, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if bk != 0 {
		bn = bk
		goto aw
	}
	bl = *I(p.Add(a, v(u(h))+4))
	if bl == 0 {
		goto a5
	}
	ax = bl
a6:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if bm != 0 {
		ax = bm
		goto a6
	}
	h = ax
	goto p
a5:
	ay = h
a7:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if base.B2i32(ay == cs) == 0 {
		ay = az
		goto a7
	}
	h = az
	goto p
j:
	aD = 18382896
	goto q
ay:
	z = bo
	goto az
aA:
	bp = 4
	goto aB
aC:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if f < cu {
		goto aD
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	aD = cv
	goto q
aF:
	A = br
	goto aG
aH:
	bs = 4
	goto aI
aK:
	C = bv
	goto aL
aM:
	bw = 4
	goto aN
aO:
	cD = *I(p.Add(a, v(u(l0))+1024))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 904, 1))))
	bz = Fn45790(m, l0, by, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if bz != 0 {
		l = bz
		goto b
	}
	bA = *I(p.Add(a, v(u(j))+4))
	if bA == 0 {
		goto a8
	}
	aH = bA
a9:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if bB != 0 {
		aH = bB
		goto a9
	}
	aE = 0
	j = aH
	goto r
a8:
	aI = j
ba:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if base.B2i32(aI == cG) == 0 {
		aI = aJ
		goto ba
	}
	aE = 0
	j = aJ
	goto r
f:
	ad = 18382896
	goto n
O:
	D = bE
	goto P
Q:
	bF = 4
	goto R
S:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	if g < cI {
		goto T
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	ad = cJ
	goto n
V:
	E = bH
	goto W
X:
	bI = 4
	goto Y
aa:
	F = bL
	goto ab
ac:
	bM = 4
	goto ad
ae:
	cR = *I(p.Add(a, v(u(l0))+1024))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR)), 904, 1))))
	bP = Fn45790(m, l0, bO, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bP == 0 {
		bD = 0
		goto M
	}
	l = bP
	goto b
}
func Fn45996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, aw, c, W, ax, ay, az, X, Y, aA, aB, q, aC, Z, aD, e i
	var aE, aF, x, aa, aG, y, ab, f, ac, z, aH, aI, aJ, ad, l, aK i
	var A, C, aL, aM, D, ae, r, af, E, ag, F, aN, G, H, aO, K i
	var L, aP, aQ, aR, aS, aT, aU, ah, aV, aW, aX, aY, aZ, a0, N, o i
	var s, g, a1, t, a2, ai, a3, a4, a5, aj, O, P, Q, ak, al, am i
	var an, ao, R, ap, h, aq, d, a6, a7, a8, w, a9, ar, as, T, at i
	var n, ba, bb, bc, bd, be, U, au, bf, bg, bh, bi, bj, V i
	var bk, bl, bm j
	_, _, _, _, _, _ = aP, aS, aX, a2, bd, bh
	av = 0
	aw = m.G0
	c = aw - 32
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = W
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, 275251, c+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		V = av
		goto d
	}
	X = 0
	Y = *I(p.Add(a, v(u(c))+24))
	if Y == X {
		U = X
		goto f
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aB < 0 {
		goto m
	}
	q = l1
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	Z = m.T0[aC].(func(*base.Module, i, i) i)(m, q, c+20)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if Z == 0 {
		goto o
	}
	e = Fn9626(m, c+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = 0
	aa = Fn64572(m, aF, 65536, x, x)
	a = m.M
	if aa == x {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 1
p:
	aG = *I(p.Add(a, u(e)))
	y = 0
	ab = Fn64572(m, aG, 2, y, y)
	a = m.M
	if ab == y {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 13663
q:
	f = 0
r:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[77]))), 0, 1))))
	if ac == 47 {
		goto g
	}
	if ac == 92 {
		goto g
	}
	f = f + -1
	goto r
d:
	m.G0 = c + 32
	return V
a:
	return 0
f:
	au = *I(p.Add(a, v(u(c))+24))
	if au == 0 {
		V = U
		goto d
	}
	bf = *I(p.Add(a, v(u(c))+28))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, au)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto s
	}
	V = U
	goto d
b:
	U = base.B2i32(Z != 0)
	goto f
t:
	bd = Fn9629(m, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
o:
	a0 = *I(p.Add(a, v(u(c))+20))
	if a0 == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if N == o {
		h = N
		goto h
	}
	s = Fn9478(m, q)
	a = m.M
	g = N
u:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	a2 = base.B2i32(t < 0)
	if t < 0 {
		goto v
	}
	ai = t
w:
	if s != ai {
		goto i
	}
	if s != -1 {
		goto x
	}
	Fn15192(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if ah == 0 {
		goto z
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, ah)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto A
	}
z:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
m:
	q = aA
	goto n
g:
	z = 0
	if f != -14 {
		l = z
		goto e
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[78]))), 0, 1))))
	if aH != 112 {
		l = z
		goto e
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[79]))), 0, 1))))
	if aI != 108 {
		l = z
		goto e
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[80]))), 0, 1))))
	if aJ == 95 {
		goto B
	}
	ad = 0
C:
	l = ad
e:
	if l == 0 {
		goto j
	}
	aK = *I(p.Add(a, u(e)))
	A = 0
	C = Fn64572(m, aK, 512, A, A)
	a = m.M
	if C == A {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = l
	aL = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aL
j:
	aM = *I(p.Add(a, u(e)))
	D = 0
	ae = Fn64572(m, aM, 128, D, D)
	a = m.M
	if ae == D {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 81
D:
	r = 36
E:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[81]))), 0, 1))))
	if af == 47 {
		goto k
	}
	if af == 92 {
		goto k
	}
	E = -1
	ag = r + E
	if ag != E {
		r = ag
		goto E
	}
	F = E
F:
	aN = *I(p.Add(a, u(e)))
	G = 0
	H = Fn64572(m, aN, 64, G, G)
	a = m.M
	if H == G {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 35 - F
	*I(p.Add(a, u(H))) = F + 511915
G:
	aO = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, aO, 256, K, K)
	a = m.M
	if L == K {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 14
	*I(p.Add(a, u(L))) = 358474
H:
	aP = Fn9627(m, e, 13663, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto I
	}
	goto t
B:
	ad = 305676
	goto C
I:
	aR = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = Fn9629(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto c
k:
	F = r
	goto F
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if h == o {
		goto b
	}
	aq = l0 + 8
	if h+12 != o {
		goto J
	}
	as = h
K:
	T = h + (as - h)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if T == at {
		goto L
	}
	n = at + -12
M:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+11)), 0, 1))))
	if -1 < ba {
		goto N
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
N:
	if n != T {
		n = n + -12
		goto M
	}
L:
	*I(p.Add(a, v(u(aq))+4)) = T
	goto b
i:
	ap = g + 12
	if ap != o {
		g = ap
		goto u
	}
	goto b
v:
	ai = a1
	goto w
x:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t < 0 {
		goto O
	}
	aj = g
P:
	O = 0
	if s == O {
		R = O
		goto l
	}
	P = aj
	Q = q
	ak = s
Q:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if al != am {
		goto R
	}
	an = 1
	ao = ak + -1
	if ao != 0 {
		P = P + an
		Q = Q + an
		ak = ao
		goto Q
	}
	R = O
l:
	if R == 0 {
		h = g
		goto h
	}
	goto i
y:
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
O:
	aj = a5
	goto P
R:
	R = al - am
	goto l
J:
	d = h
S:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if -1 < a6 {
		goto T
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
T:
	w = d + 12
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = bm
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = a9
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+23)), 0, 1))) = b(ar)
	*B(p.Add(a, u(w))) = b(ar)
	if d+24 != o {
		d = w
		goto S
	}
	as = w
	goto K
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, c, s, R, am, an, ao, S, ap, aq, ar, C, T, U, t, V i
	var as, h, W, X, w, Y, Z, at, au, aa, av, aw, ax, l, D, ab i
	var ay, az, aA, aB, E, F, n, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, o, aN, aO, e, G, H, aP, aQ, aR, ac, aS, aT, aU, ad i
	var aV, x, aW, ae, aX, aY, aZ, a0, a1, af, a2, a3, a4, a5, q, d i
	var a6, a7, y, a8, ag, f, ah, a9, z, K, ai, ba, L, aj, g, ak i
	var N, O, P, r i
	var A, Q, bb, bc, bd, be j
	_, _, _, _ = as, aH, aL, aN
	al = m.G0
	c = al - 80
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1764, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(s))+1764)) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+-48)), 0, 4)))
	S = l1 + ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	A = m.T0[aq].(func(*base.Module, i) j)(m, S)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+52))
	if C == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	if T == 0 {
		goto b
	}
	U = C + 36
	t = T
	V = U
j:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	as = base.B2i32(v(Q) < v(A))
	if v(Q) < v(A) {
		goto k
	}
	h = t
l:
	if v(Q) < v(A) {
		goto m
	}
	W = 0
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t+W)), 0, 4)))
	if X != 0 {
		t = X
		V = h
		goto j
	}
	if h == U {
		goto b
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(A) < v(bb) {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if w == 0 {
		goto b
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if Z != 0 {
		goto o
	}
	e = w
	G = 0
	H = Y
g:
	aP = *I(p.Add(a, v(u(l0))+132))
	aQ = Fn47861(m, aP, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ac = 1
	if aQ != 0 {
		r = ac
		goto d
	}
	aS = *I(p.Add(a, v(u(l0))+132))
	aT = Fn46703(m, aS, G, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		r = ac
		goto d
	}
	if H != 0 {
		goto p
	}
	ad = l0 + 52
	Fn46849(m, ad, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aW = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aW+-148)), 0, 4)))
	if x == l1+ae {
		goto q
	}
	if x == 0 {
		af = ae
		goto r
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	m.T0[aY].(func(*base.Module, i))(m, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto s
	}
	a0 = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+-148)), 0, 4)))
	af = a1
r:
	*I(p.Add(a, u(e))) = l1 + af
q:
	Fn46858(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn46848(m, ad, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
t:
	q = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, v(u(l0))+4))
	if q == d {
		f = q
		goto h
	}
	a6 = *I(p.Add(a, u(l1)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+-48)), 0, 4)))
	y = q
u:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if a8 == l1+a7 {
		f = y
		goto h
	}
	ag = y + 4
	if ag != d {
		y = ag
		goto u
	}
	g = d
e:
	ak = 0
	if g == d {
		r = ak
		goto d
	}
	N = q + (g - q)
	O = N + (d - g)
	P = d - O
	if d == O {
		goto i
	}
	if P == 0 {
		goto i
	}
	base.MemoryCopy(m, N, O, P)
i:
	*I(p.Add(a, v(u(l0))+4)) = N + P
	r = ak
d:
	*I(p.Add(a, v(u(s))+1764)) = R
	m.G0 = c + 80
	return r
a:
	a5 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 1764, 4))) = R
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
s:
	return 0
c:
	*I(p.Add(a, v(u(l))+1764)) = D
	aN = Fn46843(m, c+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = E
	G = o
	H = 1
	goto g
v:
	*I(p.Add(a, v(u(l))+1764)) = D
	aL = Fn46843(m, c+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = 1
	goto d
o:
	aJ = Fn8999(m, Z, 10282704, 10282752, -1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = w
	G = aJ
	H = Y
	goto g
b:
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+-48)), 0, 4)))
	aa = l1 + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	bc = m.T0[aw].(func(*base.Module, i) j)(m, aa)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = bc
	*I(p.Add(a, v(u(c))+64)) = 11027292
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+12)) = l0
	base.MemoryFill(m, c+16, i(0), i(40))
	l = *I(p.Add(a, v(u(l0))+132))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4)))
	ab = 0
	ay = *I(p.Add(a, k[82]))
	*I(p.Add(a, v(u(l))+1764)) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+56)) = az
	*I(p.Add(a, v(u(l0))+184)) = c + 12
	*B(p.Add(a, v(u(c))+11)) = b(ab)
	*B(p.Add(a, v(u(c))+10)) = b(ab)
	aA = Fn46864(m, l0, c+64, c+60, c+11, c+10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	if aA != 0 {
		goto v
	}
	E = 0
	F = *I(p.Add(a, v(u(c))+60))
	if F == E {
		o = E
		goto c
	}
	n = Fn8999(m, F, 10282704, 10282752, -1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	aD = i(*B(p.Add(a, v(u(c))+11)))
	if aD != 0 {
		o = n
		goto c
	}
	aE = i(*B(p.Add(a, v(u(c))+10)))
	if aE&1 != 0 {
		o = n
		goto c
	}
	if n == 0 {
		o = n
		goto c
	}
	Fn46842(m, c+12, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	o = n
	goto c
k:
	h = V
	goto l
m:
	W = 4
	goto n
f:
	aG = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4))) = D
	aH = Fn46843(m, c+12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
p:
	Fn46963(m, l0, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto t
h:
	if f == d {
		g = f
		goto e
	}
	ah = f + 4
	if ah == d {
		g = f
		goto e
	}
	a9 = *I(p.Add(a, u(l1)))
	z = f
	K = ah
w:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+-48)), 0, 4)))
	if ai == l1+ba {
		L = z
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ai
	L = z + 4
x:
	aj = K + 4
	if aj != d {
		z = L
		K = aj
		goto w
	}
	g = L
	goto e
}
func Fn47522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var N u
	a := m.M
	var a8, d, a9, ba, aq, bb, bc, bd, O, be, bf, bg, P, Q, bh, bi i
	var bj, ar, as, k, R, c, bk, at, au, bl, S, bm, e, w, l, T i
	var av, V, x, aw, y, ax, bn, n, ay, az, aA, bo, z, A, aB, bp i
	var bq, br, C, h, aC, W, aD, aE, f, X, bs, aF, aG, Y, g, aH i
	var bt, Z, bu, aa, aI, D, aJ, E, aK, bv, o, aL, aM, aN, aO, aP i
	var bw, aQ, aR, aS, bx, ab, q, by, ac, r, ad, F, aT, G, aU, bz i
	var s, aV, aW, aX, ae, aY, bA, bB, aZ, bC, af, t, bD, ag, bE, ah i
	var bF, bG, ai, bH, bI, bJ, aj, ak, bK, bL, al, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var am, H, an, b0, a0, a1, a2, a3, K, ao, b1, a4, a5, L, ap, b2 j
	var a6, a7, b3 j
	_, _, _, _, _, _, _, _, _, _ = a9, bf, bi, bn, bv, bz, bI, bL, bW, bY
	a8 = m.G0
	d = a8 - 48
	m.G0 = d
	a9 = Fn47485(m, d+8, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if l2 != 0 {
		goto w
	}
	aq = l0 + 80
	bb = Fn47513(m, aq, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == l0+84 {
		goto b
	}
	Fn47517(m, aq, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	O = l0 + 156
	be = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if be != 0 {
		goto x
	}
	bf = Fn9521(m, O, -1)
	a = m.M
b:
	bY = Fn47490(m, d+8)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		m.G0 = d + 48
		return
	}
c:
	return
y:
	*I(p.Add(a, u(l3))) = bT
	goto b
a:
	bV = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bW = Fn47490(m, d+8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto c
w:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bj == ar {
		goto z
	}
	as = ar + -4
	*I(p.Add(a, v(u(l0))+228)) = as
	k = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 1))) = b(R)
	*B(p.Add(a, v(u(k))+32)) = b(R)
	*B(p.Add(a, v(u(k))+8)) = b(R)
	*J(p.Add(a, u(k))) = 0
	S = k
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = l2
	Fn46858(m, S)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l3)))
	w = e + 16
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	T = i(*B(p.Add(a, v(u(e))+32)))
	av = 0
	V = i(*B(p.Add(a, v(u(e))+8)))
	if V != 0 {
		z = av
		goto g
	}
	x = l0 + 52
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aw == 0 {
		goto h
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	y = aw
	ax = x
B:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	bn = base.B2i32(v(an) < v(H))
	if v(an) < v(H) {
		goto C
	}
	n = y
D:
	if v(an) < v(H) {
		goto E
	}
	ay = 0
F:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y+ay)), 0, 4)))
	if az != 0 {
		y = az
		ax = n
		goto B
	}
	if n == x {
		goto h
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	if v(b0) <= v(H) {
		aA = n
		goto G
	}
h:
	aA = x
G:
	if base.B2i32(aA != x) == 0 {
		z = av
		goto g
	}
	Fn47516(m, l0+48, w)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = 1
g:
	A = e + 40
	if T&1 != 0 {
		C = z
		goto i
	}
	aB = l0 + 80
	bp = Fn47513(m, aB, A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == l0+84 {
		C = z
		goto i
	}
	Fn47517(m, aB, A)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	C = 1
i:
	h = e + 88
	if l&1 != 0 {
		aa = C
		goto j
	}
	aC = l0 + 112
	W = l0 + 116
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	if aD == 0 {
		goto d
	}
	aE = e + 100
	f = aD
	X = W
H:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if v(a1) <= v(a0) {
		goto I
	}
	Y = f + 4
	g = X
k:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aH != 0 {
		f = aH
		X = g
		goto H
	}
	if g == W {
		goto d
	}
	a2 = *J(p.Add(a, v(u(h))+32))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	if v(a2) < v(a3) {
		goto d
	}
	if v(a3) < v(a2) {
		Z = g
		goto l
	}
	bt = Fn25398(m, aE, g+28)
	a = m.M
	if -1 < base.I32_extend8_s(bt) {
		Z = g
		goto l
	}
d:
	Z = W
l:
	if Z == l0+116 {
		aa = C
		goto j
	}
	Fn47519(m, aC, h)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aa = 1
j:
	if V != 0 {
		goto J
	}
	aI = 0
	D = l0 + 36
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aJ == aI {
		goto m
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	E = aJ
	aK = D
K:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	bv = base.B2i32(v(ao) < v(K))
	if v(ao) < v(K) {
		goto L
	}
	o = E
M:
	if v(ao) < v(K) {
		goto N
	}
	aL = 0
O:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(E+aL)), 0, 4)))
	if aM != 0 {
		E = aM
		aK = o
		goto K
	}
	if o == D {
		goto m
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	if v(b1) <= v(K) {
		aN = o
		goto P
	}
m:
	aN = D
P:
	if base.B2i32(aN != D) == 0 {
		ad = aI
		goto Q
	}
J:
	aO = 1
	if T&aO != 0 {
		goto R
	}
	aP = Fn46846(m, l0+64, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aQ = l0 + 68
	aR = base.B2i32(aP != aQ)
	if aP == aQ {
		r = aR
		goto e
	}
	if l&1 == 0 {
		goto n
	}
	r = aR
e:
	if V != 0 {
		ae = r
		goto S
	}
	ad = r
Q:
	F = l0 + 36
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aT == 0 {
		goto o
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	G = aT
	aU = F
T:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bz = base.B2i32(v(ap) < v(L))
	if v(ap) < v(L) {
		goto U
	}
	s = G
V:
	if v(ap) < v(L) {
		goto W
	}
	aV = 0
X:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(G+aV)), 0, 4)))
	if aW != 0 {
		G = aW
		aU = s
		goto T
	}
	if s == F {
		goto o
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(b2) <= v(L) {
		aX = s
		goto Y
	}
o:
	aX = F
Y:
	if aX != F {
		al = ad
		goto p
	}
	ae = ad
S:
	if T&1 != 0 {
		goto Z
	}
	aY = Fn46846(m, l0+64, A)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = base.B2i32(aY != l0+68)
	if aY != l0+68 {
		goto aa
	}
	if l&1 == 0 {
		goto q
	}
aa:
	if bB == 0 {
		goto f
	}
	al = ae
p:
	if al == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47486(m, d+8, d+44)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(l0))+228))
	bO = *I(p.Add(a, v(u(l0))+224))
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bP) < u((bN-bO)>>2) {
		goto ab
	}
	Fn47492(m, l0+224, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
r:
	bT = Fn47512(m, l0, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto y
x:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if bg == 0 {
		goto ac
	}
	P = l0 + 164
ad:
	N++
	if N&16383 == 0 {
		base.SpinRelax()
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bh = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(Q), base.Ui32(Q+1)))
	if Q != bh {
		goto ad
	}
	bi = Fn9368(m, P, 2147483647)
	a = m.M
ac:
	goto b
z:
	c = Fn9013(m, 128, 9685386)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if c == 0 {
		goto ae
	}
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = am
	at = 1
	*B(p.Add(a, v(u(c))+8)) = b(at)
	*J(p.Add(a, u(c))) = am
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(at)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = am
	au = 40
	base.MemoryFill(m, c+au, i(0), au)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	bl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(bl)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = 0
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	S = c
	goto A
C:
	n = ax
	goto D
E:
	ay = 4
	goto F
I:
	if !(v(a0) <= v(a1)) {
		Y = f
		g = f
		goto k
	}
	bs = Fn25398(m, f+28, aE)
	a = m.M
	aF = base.I32_extend8_s(bs)
	if aF < 0 {
		goto af
	}
	aG = f
ag:
	Y = f + i(u(aF)>>29)&4
	g = aG
	goto k
af:
	aG = X
	goto ag
L:
	o = aK
	goto M
N:
	aL = 4
	goto O
n:
	aS = l0 + 96
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	ab = l0 + 100
	q = Fn47778(m, aS, h, bx, ab)
	a = m.M
	if q == ab {
		goto s
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	if v(a4) < v(a5) {
		goto s
	}
	if v(a5) < v(a4) {
		ac = q
		goto t
	}
	by = Fn25398(m, e+100, q+28)
	a = m.M
	if -1 < base.I32_extend8_s(by) {
		ac = q
		goto t
	}
s:
	ac = ab
t:
	r = base.B2i32(ac != l0+100)
	goto e
R:
	if l&1 != 0 {
		r = aO
		goto e
	}
	goto n
U:
	s = aU
	goto V
W:
	aV = 4
	goto X
f:
	Fn47494(m, l0, d+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l3)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	*I(p.Add(a, v(u(ah))+4)) = bF + 1
	Fn47170(m, l0, ah)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ai = l0 + 156
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if bH != 0 {
		goto ah
	}
	bI = Fn9521(m, ai, -1)
	a = m.M
ai:
	goto b
q:
	aZ = l0 + 96
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	af = l0 + 100
	t = Fn47778(m, aZ, h, bC, af)
	a = m.M
	if t == af {
		goto u
	}
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	if v(a6) < v(a7) {
		goto u
	}
	if v(a7) < v(a6) {
		ag = t
		goto v
	}
	bD = Fn25398(m, e+100, t+28)
	a = m.M
	if -1 < base.I32_extend8_s(bD) {
		ag = t
		goto v
	}
u:
	ag = af
v:
	if ag != l0+100 {
		al = ae
		goto p
	}
	goto f
Z:
	if l&1 != 0 {
		goto f
	}
	goto q
ah:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	if bJ == 0 {
		goto aj
	}
	aj = l0 + 164
ak:
	N++
	if N&16383 == 0 {
		base.SpinRelax()
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aj, i(0), 4))), base.Ui32(ak), base.Ui32(ak+1)))
	if ak != bK {
		goto ak
	}
	bL = Fn9368(m, aj, 2147483647)
	a = m.M
aj:
	goto ai
ab:
	bR = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bR
	Fn47488(m, d+24, d+44)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn49207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, N, x, O, P, Q, R, T, U, V, W, o, X, Y i
	var y, Z, aa, q, ab, ac, ad, ae, r, af, ag, ah, z, ai, aj, ak i
	var al, am, an, ao, A, ap, aq, ar, g, as, at, au, av, aw, h, ax i
	var k, ay, C, az, D, d, aA, aB, l, aC, E, aD, F, e, aE, aF i
	var n, aG, G, aH, H, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, t, bd, be, w, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp j
	_, _, _ = ay, aC, aG
	K = m.G0
	c = K - 96
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 52, 4)))
	bi = m.T0[P].(func(*base.Module, i) j)(m, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = bi
	R = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 56, 4)))
	m.T0[T].(func(*base.Module, i))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn47992(m, c+64, l1, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = l0 + 76
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 87, 1))))
	if -1 < X {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
h:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bj
	y = c + 72
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 4))) = Z
	Fn47992(m, c+64, l1, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = l0 + 88
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	if -1 < ab {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, ac)
	a = m.M
i:
	bk = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bk
	ad = *I(p.Add(a, u(y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 4))) = ad
	Fn47992(m, c+64, l1, 5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = l0 + 100
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if -1 < af {
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, ag)
	a = m.M
j:
	bl = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bl
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 4))) = ah
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(z)
	*B(p.Add(a, v(u(c))+68)) = b(z)
	*I(p.Add(a, v(u(c))+64)) = 0
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	al = Fn11016(m, ak, c+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto k
	}
	t = 1
e:
	bd = i(*B(p.Add(a, v(u(c))+88)))
	if bd != 1 {
		goto c
	}
	be = i(*B(p.Add(a, v(u(c))+68)))
	if be&1 != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+64))
	if w == 0 {
		goto c
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	m.T0[bg].(func(*base.Module, i))(m, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	m.G0 = c + 96
	return t
a:
	return 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = aJ
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a3 {
		goto m
	}
	a4 = *I(p.Add(a, u(f)))
	a5 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
m:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a6 {
		goto n
	}
	a7 = *I(p.Add(a, u(e)))
	a8 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
n:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a9 {
		goto o
	}
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
o:
	bc = *I(p.Add(a, v(u(l0))+112))
	t = base.B2i32(bc == 0)
	goto e
b:
	aX = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	if aY != 1 {
		goto d
	}
	aZ = i(*B(p.Add(a, v(u(c))+68)))
	if aZ&1 != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(c))+64))
	if s == 0 {
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	m.T0[a1].(func(*base.Module, i))(m, s)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
k:
	an = i(*B(p.Add(a, v(u(c))+88)))
	if an != 1 {
		goto p
	}
	ao = *I(p.Add(a, v(u(c))+64))
	g = ao
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 6 {
		t = 1
		goto e
	}
	aw = 1
	*B(p.Add(a, v(u(c))+60)) = b(aw)
	*J(p.Add(a, v(u(c))+48)) = 0
	h = 0
	*I(p.Add(a, v(u(c))+56)) = h
	ax = *I(p.Add(a, v(u(l0))+76))
	k = i(*S(p.Add(a, v(u(l0))+87)))
	ay = base.B2i32(k < h)
	if k < h {
		goto r
	}
	C = o
s:
	az = *I(p.Add(a, v(u(l0))+80))
	if k < h {
		goto t
	}
	D = k
u:
	d = Fn9782(m, c+36, C, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+88))
	l = i(*S(p.Add(a, v(u(l0))+99)))
	aC = base.B2i32(l < 0)
	if l < 0 {
		goto v
	}
	E = q
w:
	aD = *I(p.Add(a, v(u(l0))+92))
	if l < 0 {
		goto x
	}
	F = l
y:
	e = Fn9782(m, c+24, E, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = *I(p.Add(a, v(u(l0))+100))
	n = i(*S(p.Add(a, v(u(l0))+111)))
	aG = base.B2i32(n < 0)
	if n < 0 {
		goto z
	}
	G = r
A:
	aH = *I(p.Add(a, v(u(l0))+104))
	if n < 0 {
		goto B
	}
	H = n
C:
	f = Fn9782(m, c+12, G, H)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto g
	}
	aJ = Fn18718(m, l0+36, d, e, f, g, c+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto D
	}
	goto l
p:
	A = Fn28850(m, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 1
	*B(p.Add(a, v(u(c))+88)) = b(aq)
	*I(p.Add(a, v(u(c))+64)) = A
	ar = 0
	*B(p.Add(a, v(u(c))+68)) = b(ar)
	g = A
	goto q
r:
	C = ax
	goto s
t:
	D = az
	goto u
f:
	aT = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aU {
		goto E
	}
	aV = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto b
v:
	E = aB
	goto w
x:
	F = aD
	goto y
g:
	aP = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aQ {
		goto F
	}
	aR = *I(p.Add(a, u(e)))
	aS = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto f
z:
	G = aF
	goto A
B:
	H = aH
	goto C
D:
	aL = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aM {
		goto G
	}
	aN = *I(p.Add(a, u(f)))
	aO = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto g
}
func Fn50128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, C, D, g, E, F, G, h, H, K, L, N, O, P, Q i
	var R, k, c, l, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, n i
	var o, af, ag, ah, ai, q, aj, ak, r, al, am, s, an, ao, ap, aq i
	var t, ar, as, at, au, av, aw, d, w, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, x, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, f, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb i
	var bc, bd, be, y, bf, bg, bh, bi, bj, bk, z, bl, bm, bn, bo j
	_, _ = aK, a0
	A = m.G0
	b = A - 32
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	bc = Fn47993(m, l1, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = Fn51879(m, l0, C, bc)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	bd = m.T0[K].(func(*base.Module, i) j)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = bd
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 4)))
	m.T0[O].(func(*base.Module, i))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l == 0 {
		goto i
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if T&V == 0 {
		goto b
	}
e:
	n = k
	y = -1
j:
	*J(p.Add(a, v(u(l0))+40)) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	bf = m.T0[ag].(func(*base.Module, i) j)(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+48)) = u(bf)
	Fn47992(m, b+20, l1, 5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = l0 + 64
	aj = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < aj {
		goto k
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, ak)
	a = m.M
k:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	r = b + 28
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = al
	Fn47992(m, b+20, l1, 6)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = l0 + 76
	an = i(*S(p.Add(a, v(u(l0))+87)))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, ao)
	a = m.M
l:
	bh = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = bh
	ap = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 4))) = ap
	Fn47992(m, b+20, l1, 7)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = l0 + 88
	ar = i(*S(p.Add(a, v(u(l0))+99)))
	if -1 < ar {
		goto m
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, as)
	a = m.M
m:
	bi = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bi
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 4))) = at
	bj = Fn47993(m, l1, 11)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = bj
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w == 0 {
		goto n
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ax&ay == 0 {
		goto c
	}
f:
	z = -1
o:
	*J(p.Add(a, v(u(l0))+56)) = z
	x = 8
	e = Fn11138(m, b+x, 9359917)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn48761(m, b+20, l1, x, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto g
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 164, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, l0, b+20)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto p
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < aS {
		goto q
	}
	aT = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, aT)
	a = m.M
q:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aU {
		goto r
	}
	aV = *I(p.Add(a, u(e)))
	Fn9058(m, aV)
	a = m.M
r:
	f = Fn11138(m, b+8, 9359917)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn48761(m, b+20, l1, 9, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto h
	}
	aY = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 176, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, l0, b+20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto s
	}
	a8 = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < a8 {
		goto t
	}
	a9 = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, a9)
	a = m.M
t:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ba {
		goto d
	}
	bb = *I(p.Add(a, u(f)))
	Fn9058(m, bb)
	a = m.M
d:
	m.G0 = b + 32
	return g
a:
	return 0
b:
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	be = m.T0[ab].(func(*base.Module, i) j)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	n = ae
	y = be
	goto j
i:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if W != 1 {
		goto u
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if X != 0 {
		goto e
	}
	goto b
u:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 1690, 1))))
	if Z != 0 {
		goto e
	}
	goto b
c:
	aD = *I(p.Add(a, u(d)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 52, 4)))
	bk = m.T0[aE].(func(*base.Module, i) j)(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	z = bk
	goto o
n:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if az != 1 {
		goto v
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	if aA != 0 {
		goto f
	}
	goto c
v:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1690, 1))))
	if aC != 0 {
		goto f
	}
	goto c
g:
	aP = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aQ {
		goto w
	}
	aR = *I(p.Add(a, u(e)))
	Fn9058(m, aR)
	a = m.M
w:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
p:
	aM = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < aN {
		goto x
	}
	aO = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, aO)
	a = m.M
x:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto g
h:
	a5 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a6 {
		goto y
	}
	a7 = *I(p.Add(a, u(f)))
	Fn9058(m, a7)
	a = m.M
y:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
s:
	a2 = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < a3 {
		goto z
	}
	a4 = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, a4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto h
}
func Fn50143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, b, L, N, f, O, P, Q, R, T, g, U, V, W, X i
	var Y, h, Z, aa, ab, ac, ad, o, q, ae, r, af, ag, ah, d, ai i
	var aj, k, ak, s, t, al, w, am, an, ao, e, ap, aq, l, ar, as i
	var at, au, av, x, aw, ax, y, ay, az, aA, z, aB, aC, aD, aE, aF i
	var aG, A, n, B, C, aH, aI, aJ, D, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, E, be, bf, bg, bh, bi, bj, bk, F i
	var G, H i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz j
	_, _, _, _, _, _ = af, am, aR, aT, aV, bd
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11077172
	b = Fn48790(m, l0, 11076512, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+32)) = 11076328
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11076040
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = bl
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = N
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = bm
	f = b + 64
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 75, 1))))
	if O < 0 {
		goto i
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bn
	F = 72
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1+F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 4))) = P
j:
	g = b + 76
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 87, 1))))
	if U < 0 {
		goto k
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l1+76)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bo
	G = 84
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1+G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+G)), 0, 4))) = V
l:
	h = b + 88
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 99, 1))))
	if Z < 0 {
		goto m
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = bp
	H = 96
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1+H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 4))) = aa
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = 11021644
	o = 104
	q = Fn48791(m, b+o, l1+o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	r = 116
	af = Fn48792(m, b+r, l1+r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
	k = b + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = 11021644
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	*I(p.Add(a, v(u(b))+128)) = ak
	s = 136
	t = Fn48791(m, b+s, l1+s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	w = 148
	am = Fn48792(m, b+w, l1+w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto p
	}
	l = b + 132
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = l2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	*I(p.Add(a, v(u(b))+160)) = ar
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 232, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = 0
	if au == x {
		A = x
		goto q
	}
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 232, 4)))
	y = m.T0[ax].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+-48)), 0, 4)))
	z = y + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn51323(m, l2, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = aF
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = A
	n = b + 172
	base.MemoryFill(m, n, i(0), i(72))
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = bs
	B = b + 220
	C = b + 196
	Fn46246(m, n, l1+172, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Fn46243(m, C, l1+196, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn46241(m, B, l1+220, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(b))+164))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 300, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, D)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != 0 {
		goto r
	}
	aO = *I(p.Add(a, v(u(b))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 32
	Fn50113(m, aO+376, c+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
r:
	m.G0 = c + 16
	return b
e:
	return 0
f:
	bc = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = 11076512
	E = *I(p.Add(a, base.MemoryEA(m, 11076512, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = E
	be = *I(p.Add(a, base.MemoryEA(m, v(u(E+-24)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, 11076512, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+be)), 0, 4))) = bf
	bg = *I(p.Add(a, u(b)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+-20)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, 11076512, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+bh)), 0, 4))) = bi
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < bj {
		goto s
	}
	bk = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bk)
	a = m.M
s:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto e
i:
	Q = *I(p.Add(a, v(u(l1))+64))
	R = *I(p.Add(a, v(u(l1))+68))
	Fn16351(m, f, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto j
g:
	a9 = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < ba {
		goto t
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, bb)
	a = m.M
t:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto f
k:
	W = *I(p.Add(a, v(u(l1))+76))
	X = *I(p.Add(a, v(u(l1))+80))
	Fn16351(m, g, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
	goto l
h:
	a6 = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 87, 1))))
	if -1 < a7 {
		goto u
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
u:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto g
m:
	ab = *I(p.Add(a, v(u(l1))+88))
	ac = *I(p.Add(a, v(u(l1))+92))
	Fn16351(m, h, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
	goto n
c:
	a3 = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 99, 1))))
	if -1 < a4 {
		goto v
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, a5)
	a = m.M
v:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto h
o:
	ah = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if d == 0 {
		goto w
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46564(m, q, ai)
	a = m.M
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46564(m, q, aj)
	a = m.M
	Fn46582(m, d+16)
	a = m.M
	Fn9018(m, d, 40)
	a = m.M
w:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto c
d:
	a0 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11021644
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	Fn46572(m, b+116, a1)
	a = m.M
	a2 = *I(p.Add(a, v(u(k))+8))
	Fn46564(m, b+104, a2)
	a = m.M
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto c
p:
	ao = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	if e == 0 {
		goto x
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46564(m, t, ap)
	a = m.M
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46564(m, t, aq)
	a = m.M
	Fn46582(m, e+16)
	a = m.M
	Fn9018(m, e, 40)
	a = m.M
x:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto d
a:
	aX = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11021644
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Fn46572(m, b+148, aY)
	a = m.M
	aZ = *I(p.Add(a, v(u(l))+8))
	Fn46564(m, b+136, aZ)
	a = m.M
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto d
b:
	aQ = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = Fn50109(m, B)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn50110(m, C)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn50111(m, n)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
}
func Fn51967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, q, r, s, F, G, H, K, L, t, h, N, w, O, P i
	var Q, R, k, x, S, T, d, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH i
	var l, aI, y, aJ, aK, aL, n, aM, z, f, aN, A, aO, aP, aQ, o i
	var aR, g, aS, aT, aU, B, aV, aW, aX, aY, aZ, a0, a1, a2, c i
	var C, D j
	_ = O
	E = m.G0
	b = E - 96
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 228, 4)))
	if s != 0 {
		t = s
		goto e
	}
	F = Fn25541(m, q, r+228, b+92)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = 0
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+1024))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 68, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 228, 4)))
	t = L
e:
	h = 0
	if l2 == h {
		w = h
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = N
f:
	O = Fn51982(m, t, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l1))+1024))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 68, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = k
	x = Fn9478(m, k)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = x
	S = Fn28110(m, b+84, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		c = h
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(b))+80)) = d
	*I(p.Add(a, v(u(b))+56)) = d
	*I(p.Add(a, v(u(b))+48)) = l0
	C = 0
	*J(p.Add(a, v(u(b))+72)) = C
	*J(p.Add(a, v(u(b))+64)) = C
	*I(p.Add(a, v(u(b))+52)) = l1
	U = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+60)) = U
	V = Fn51970(m, b+48, 11139560, 11139568)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		c = d
		goto b
	}
	X = Fn51970(m, b+48, 11139576, 11139584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		c = d
		goto b
	}
	Z = Fn51970(m, b+48, 11139592, 11139600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = d
		goto b
	}
	ab = Fn51970(m, b+48, 11139608, 11139616)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		c = d
		goto b
	}
	ad = Fn51970(m, b+48, 11139624, 11139632)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		c = d
		goto b
	}
	af = Fn51970(m, b+48, 11139640, 11139648)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		c = d
		goto b
	}
	ah = Fn51970(m, b+48, 11139656, 11139664)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		c = d
		goto b
	}
	aj = Fn51970(m, b+48, 11139672, 11139680)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = d
		goto b
	}
	al = Fn51970(m, b+48, 11139688, 11139696)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = d
		goto b
	}
	an = Fn51970(m, b+48, 11139704, 11139712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = d
		goto b
	}
	ap = Fn51970(m, b+48, 11139720, 11139728)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = d
		goto b
	}
	ar = Fn51970(m, b+48, 11139736, 11139744)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = d
		goto b
	}
	at = Fn51970(m, b+48, 11139752, 11139760)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = d
		goto b
	}
	av = Fn51970(m, b+48, 11139768, 11139776)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		c = d
		goto b
	}
	ax = Fn51970(m, b+48, 11139784, 11139792)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		c = d
		goto b
	}
	az = Fn51972(m, b+48, 14840796, 11139552)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		c = d
		goto b
	}
	e = 0
	*I(p.Add(a, v(u(b))+44)) = e
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+12)) = l0
	D = 0
	*J(p.Add(a, v(u(b))+36)) = D
	*J(p.Add(a, v(u(b))+28)) = D
	*I(p.Add(a, v(u(b))+16)) = l1
	aB = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+24)) = aB
	aC = Fn51969(m, b+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		c = e
		goto b
	}
	aE = Fn51976(m, b+48, 11139552)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = aE
	aG = Fn24365(m, b+24, b+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		c = e
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = x
	*I(p.Add(a, v(u(b))+4)) = k
	l = Fn51974(m, b+12, 11139568, b+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+40))
	if y != 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+40)) = l
	z = l
h:
	if l2 == 0 {
		g = z
		goto d
	}
	f = Fn51973(m, b+12, 11139584, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if f == 0 {
		c = e
		goto b
	}
	A = *I(p.Add(a, v(u(b))+40))
	if A != 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+40)) = f
	g = f
d:
	if l3 == 0 {
		goto c
	}
	if g != 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+40)) = l3
c:
	aW = Fn51975(m, b+12, 11139568)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		c = e
		goto b
	}
	aY = Fn51975(m, b+12, 11139584)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		c = e
		goto b
	}
	a0 = Fn51977(m, b+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4))) = 126
	c = a0
b:
	m.G0 = b + 96
	return c
a:
	return 0
g:
	aJ = *I(p.Add(a, v(u(b))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = *I(p.Add(a, v(u(b))+12))
	n = Fn24362(m, aK, aL, y, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = n
	if n == 0 {
		c = e
		goto b
	}
	z = n
	goto h
i:
	aO = *I(p.Add(a, v(u(b))+16))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = *I(p.Add(a, v(u(b))+12))
	o = Fn24362(m, aP, aQ, A, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = o
	if o == 0 {
		c = e
		goto b
	}
	g = o
	goto d
j:
	aS = *I(p.Add(a, v(u(b))+16))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	aU = *I(p.Add(a, v(u(b))+12))
	B = Fn24362(m, aT, aU, g, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = B
	if B == 0 {
		c = e
		goto b
	}
	goto c
	goto c
}
func Fn53023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, d, b, K, L, N, h, O, l, P, Q, R, S, T, V, W i
	var f, X, Y, Z, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak i
	var al, am, o, an, ao, ap, aq, ar, as, at, q, r, s, t, w, x i
	var g, au, y, z, av, e, A, aw, ax, C, D, E, n, F, ay, G i
	var az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI j
	_, _ = ab, as
	H = m.G0
	d = H - 16
	m.G0 = d
	b = Fn52812(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	Fn52818(m, b, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if l3 == -1 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4)))
	if N != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6228, 4)))
	if u(h) < 4 {
		goto s
	}
	Fn58989(m, 0, 518332, 18882)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	if n == 0 {
		goto j
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 6240, 4)))
	if F != 0 {
		G = F
		goto t
	}
	ay = *I(p.Add(a, v(u(n))+v(k[83])))
	G = ay
t:
	if G < 1 {
		goto j
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 120, 4))) = 0
j:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(64), 4)))))
	if 1 < u(aA) {
		goto k
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 116, 4)))
	if aC != 5 {
		goto u
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4)))
	if aD == 5 {
		goto k
	}
u:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4)))
	*I(p.Add(a, v(u(b))+428)) = aE + 1
k:
	Fn52819(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto v
	}
	m.G0 = d + 16
	return l2
c:
	A = 2
	aw = *I(p.Add(a, v(u(l0))+8))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 220, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 440, 4)))
	if C == A {
		goto w
	}
	D = 0
x:
	if C == 3 {
		goto y
	}
	E = D
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4))) = E
	goto g
l:
	if l3 == -1 {
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = av
	goto c
m:
	g = *I(p.Add(a, v(u(l0))+504))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	if au != 3 {
		goto A
	}
	y = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4))) = y
	e = g
	goto c
n:
	if c == 9 {
		goto l
	}
	if base.B2i32(l3 != 2)&base.B2i32(l3 != 4) != 0 {
		goto B
	}
	if ad&255 != 0 {
		goto o
	}
B:
	switch l3 + -3 {
	case 0, 2:
		goto o
	default:
	}
	as = base.B2i32(l3 == -1)
	if l3 == -1 {
		goto p
	}
	if c == 0 {
		goto p
	}
o:
	if c == 88 {
		goto h
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	if 1 < u(at) {
		goto q
	}
	switch l3 + -2 {
	case 0, 3:
		goto C
	default:
	}
q:
	s = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = s
	t = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4))) = s
	e = t
	goto c
a:
	ap = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto D
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto d
b:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6329, 1))))
	ae = *I(p.Add(a, v(u(l1))+1024))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if af != 1 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 49, 1))))
	if ai&128 != 0 {
		goto f
	}
	if 9 < u(c) {
		goto E
	}
	if i(1)<<(uint(c)%32)&568 != 0 {
		goto e
	}
E:
	if c == 40 {
		goto e
	}
	if c == 45 {
		goto e
	}
	if l3&-4 != 8 {
		goto F
	}
	if c == 1 {
		goto e
	}
F:
	switch c + -7 {
	case 0, 3:
		goto e
	case 1, 2:
		goto f
	default:
	}
	if c != 2 {
		goto f
	}
e:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	Fn52877(m, aj, 1, 1836, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
s:
	*I(p.Add(a, v(u(b))+220)) = h
	if 1 < u(h) {
		goto b
	}
	l = *I(p.Add(a, v(u(b))+72))
	if l != 1 {
		goto G
	}
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
G:
	if l == 0 {
		goto b
	}
	if l&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 19755
	*I(p.Add(a, v(u(d))+8)) = 518332
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	aH = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = aH
	Fn52839(m, Q+440, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, k[84]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 64, 4)))
	Fn57913(m, T, b+72, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	f = *I(p.Add(a, k[84]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(440), 4))), u(W))
	X = base.AtomicLoad32_8u(m, f, i(468))
	if X != 1 {
		goto b
	}
	Y = 0
	base.AtomicStore32_8(m, f, i(468), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 444, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, k[85]))
	*I(p.Add(a, k[85])) = ac + 1
	goto b
f:
	if l3 != 5 {
		goto n
	}
	if c != 49 {
		goto n
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	o = Fn58468(m, am, 1, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if o == 10 {
		goto m
	}
	if o == 48 {
		goto m
	}
	Fn58989(m, 975220, 518332, 19787)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
D:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = w
	x = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4))) = w
	e = x
	goto c
r:
	if c == 41 {
		goto h
	}
	goto q
p:
	if l3 == -1 {
		goto g
	}
	q = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = q
	r = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4))) = q
	e = r
	goto c
C:
	if 6 < u(c) {
		goto r
	}
	if i(1)<<(uint(c)%32)&82 == 0 {
		goto r
	}
	goto h
A:
	z = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4))) = z
	e = g
	goto c
w:
	D = A
	goto x
y:
	E = 1
	goto z
v:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, ag, b, ah, ai, aj, d, ak, al, c, am, f, A, C, D, g i
	var h, an, E, ao, ap, F, aq, ar, as, at, au, av, aw, ax, ay, r i
	var G, H, az, K, L, N, O, l, P, n, aA, Q, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, o, R, S, T, s, U, aN, aO i
	var aP, t, V, W, aQ, X, aR, aS, q, Y, w, aT, Z, x, y, aa i
	var ab, aU, ac, ad, ae, aV, aW, aX, aY, aZ, af, a0, a1, a2, a3, a4 i
	var z, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd j
	_, _, _, _, _, _, _, _, _, _, _, _ = ao, ar, at, aw, aB, aF, aI, aY, a1, a3, a5, a8
	e = 0
	ag = m.G0
	b = ag - 176
	m.G0 = b
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = e
	*I(p.Add(a, v(u(b))+168)) = ah
	*I(p.Add(a, v(u(b))+20)) = 204
	*I(p.Add(a, v(u(b))+16)) = 509650
	bb = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = bb
	ai = Fn53750(m, b+168, l1, 4, e, e, b+8, l2, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 184, 4)))
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn53289(m, d+38, ak, al, l2, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	A = 24
	C = 65280
	D = 8
	g = f<<(uint(A)%32) | f&C<<(uint(D)%32) | (i(u(f)>>(uint(D)%32))&C | i(u(f)>>(uint(A)%32)))
	if 4294967293 < u(g+-4) {
		goto e
	}
	h = Fn52838(m, b+16, 1, 12243)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	E = h + 4
	ao = Fn9639(m, E, 1525665, 37)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	F = Fn59032(m, E, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = Fn9639(m, F, 1521460, 11)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = Fn8123(m, F, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	a3 = Fn59015(m, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	a5 = Fn9391(m, 1539091, z)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn59095(m, z, c+-50, 200)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9415(m, 10, z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if g == 1 {
		goto c
	}
	Fn58989(m, 0, 509650, 1857)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 176
	return
e:
	ay = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(r) < 32769 {
		goto f
	}
	G = 4194304
g:
	if u(r) < 16385 {
		goto h
	}
	H = G
i:
	az = base.I32_div_u_s(H, r)
	K = base.I32_rem_u_s(ay, az)
	L = K << 1 & 6
	N = i(1) << (uint(L) % 32)
	O = c + 24
	l = O + i(u(K)>>2)
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if N&P == 0 {
		goto j
	}
	n = Fn52838(m, b+16, 1, 12244)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150416
	Q = n + 4
	aB = Fn9639(m, Q, 1525665, 37)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	aD = Fn59032(m, Q, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	aF = Fn9639(m, aD, 1539120, 38)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	aY = Fn59015(m, n)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = *I(p.Add(a, k[86]))
	Fn59095(m, af, c+-50, 200)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn9415(m, 10, af)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		goto c
	}
a:
	return
b:
	av = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn59015(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
j:
	Fn57541(m, l, i(j(N)|j(P)), 1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = i(*B(p.Add(a, u(l))))
	Fn57541(m, l, i(j(i(2)<<(uint(L)%32))|j(aL)), 1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 58, 4)))
	R = 24
	S = 65280
	T = 8
	s = o<<(uint(R)%32) | o&S<<(uint(T)%32) | (i(u(o)>>(uint(T)%32))&S | i(u(o)>>(uint(R)%32)))
	if g != 3 {
		goto k
	}
	U = c + 8
	Fn54504(m, d+94, U, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn57541(m, c+20, 2, 4, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn54500(m, d+78, U, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	t = *I(p.Add(a, k[87]))
	if u(t) < 32769 {
		goto l
	}
	V = 4194304
m:
	if u(t) < 16385 {
		goto n
	}
	W = V
o:
	aQ = base.I32_div_u_s(W, t)
	X = s + aQ + -1
p:
	Fn57541(m, d+58, X, 4, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	q = *I(p.Add(a, k[87]))
	if u(q) < 32769 {
		goto q
	}
	Y = 4194304
r:
	if u(q) < 16385 {
		goto s
	}
	w = Y
t:
	aT = base.I32_div_u_s(w, q)
	if u(w) < u(q) {
		goto u
	}
	Z = 0
	x = aS
	y = Z
	aa = Z
v:
	ab = 2
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(u(y)>>(uint(ab)%32)))), 0, 1))))
	ac = 1
	ad = i(u(aU^-1)>>(uint(x&6)%32))&ac + aa
	ae = y + ac
	if u(ae) < u(aT) {
		x = x + ab
		y = ae
		aa = ad
		goto v
	}
	if ad != 0 {
		goto c
	}
u:
	Fn54504(m, d+78, c+8, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn53322(m, l0, l1, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
f:
	G = 2097152
	goto g
h:
	H = 1048576
	goto i
d:
	aH = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = Fn59015(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
w:
	Fn58989(m, 1084222, 509650, 1891)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if s == 0 {
		goto w
	}
	X = s + -1
	goto p
l:
	V = 2097152
	goto m
n:
	W = 1048576
	goto o
q:
	Y = 2097152
	goto r
s:
	w = 1048576
	goto t
}
func Fn53916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a7, b, a8, a9, ba, t, bb, bc, Q, bd, R, be, S, bf, w, bg i
	var bh, T, bi, bj, V, bk, W, bl, X, x, Y, bm, bn, bo, Z, bp i
	var aa, bq, ab, ac, y, ad, br, bs, ae, bt, bu, af, ag, z, ah, ai i
	var bv, aj, bw, c, A, ak, bx, B, al, by, n, am, bz, bA, bB, bC i
	var an, C, ao, bD, bE, bF, D, ap, bG, bH, bI i
	var e, bJ, aq, E, ar, bK, d, as, F, at, f, au, av, o, aw, ax j
	var ay, az, aA, G, bL, aB, aC, H, aD, g, aE, aF, q, aG, aH, aI j
	var aJ, aK, K, bM, aL, aM, bN, bO, L, aN, h, aO, aP, r, aQ, aR j
	var aS, aT, aU, N, bP, aV, aW, O, aX, l, aY, aZ, s, a0, a1, a2 j
	var a3, a4, P, bQ, a5, a6 j
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = a8 | 2097152
	a9 = *I(p.Add(a, v(u(l0))+20))
	e = Fn53912(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bJ = *J(p.Add(a, v(u(l0))+8))
	aq = 0
	E = aq
	t = 14870720
	ar = aq
f:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(bJ)>>(uint(E)%64)))&255<<6)), 0, 8)))
	d = bK ^ ar
	as = E + 8
	if as != 64 {
		E = as
		t = t + 8
		ar = d
		goto f
	}
	Fn53915(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 4)))
	Fn52871(m, b+72, Q+16, b+95)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	R = b + 48
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	at = 0
	f = 32
	au = j(v(e) >> (uint(f) % 64))
	av = j(v(F) >> (uint(f) % 64))
	o = 4294967295
	aw = e & o
	ax = F & o
	ay = aw * ax
	az = j(v(ay)>>(uint(f)%64)) + aw*av
	aA = az&o + au*ax
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = at*F + at*e + au*av + j(v(az)>>(uint(f)%64)) + j(v(aA)>>(uint(f)%64))
	*J(p.Add(a, u(R))) = aA<<(uint(f)%64) | ay&o
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	G = *J(p.Add(a, v(u(b))+72))
	bL = *J(p.Add(a, v(u(b))+56))
	aB = e - G*bL
	if v(aB) < v(G) {
		goto g
	}
	aC = G
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(be+base.I32_wrap_i64(aB-aC)<<2)), 0, 4)))
	if S == 0 {
		goto c
	}
	bf = *I(p.Add(a, v(u(l0))+20))
	w = S
i:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	bh = Fn9471(m, bg, bf)
	a = m.M
	if bh == 0 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 4)))
	if T == 0 {
		goto c
	}
	w = T
	goto i
a:
	return
c:
	bj = *I(p.Add(a, k[88]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 44, 4)))
	Fn52871(m, b+72, V+16, b+95)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	W = b + 32
	H = *J(p.Add(a, v(u(b))+80))
	aD = 0
	g = 32
	aE = j(v(d) >> (uint(g) % 64))
	aF = j(v(H) >> (uint(g) % 64))
	q = 4294967295
	aG = d & q
	aH = H & q
	aI = aG * aH
	aJ = j(v(aI)>>(uint(g)%64)) + aG*aF
	aK = aJ&q + aE*aH
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = aD*H + aD*d + aE*aF + j(v(aJ)>>(uint(g)%64)) + j(v(aK)>>(uint(g)%64))
	*J(p.Add(a, u(W))) = aK<<(uint(g)%64) | aI&q
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	K = *J(p.Add(a, v(u(b))+72))
	bM = *J(p.Add(a, v(u(b))+40))
	aL = d - K*bM
	if v(aL) < v(K) {
		goto k
	}
	aM = K
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bl+base.I32_wrap_i64(aL-aM)<<2)), 0, 4)))
	if X == 0 {
		goto d
	}
	bN = *J(p.Add(a, v(u(l0))+8))
	x = X
m:
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if bO == bN {
		goto n
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 4)))
	if Y == 0 {
		goto d
	}
	x = Y
	goto m
g:
	aC = 0
	goto h
j:
	Fn58989(m, 204845, 505635, 1208)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = bn
	bo = *I(p.Add(a, k[88]))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 40, 4)))
	Fn52871(m, b+72, Z+16, b+95)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aa = b + 16
	L = *J(p.Add(a, v(u(b))+80))
	aN = 0
	h = 32
	aO = j(v(e) >> (uint(h) % 64))
	aP = j(v(L) >> (uint(h) % 64))
	r = 4294967295
	aQ = e & r
	aR = L & r
	aS = aQ * aR
	aT = j(v(aS)>>(uint(h)%64)) + aQ*aP
	aU = aT&r + aO*aR
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8))) = aN*L + aN*e + aO*aP + j(v(aT)>>(uint(h)%64)) + j(v(aU)>>(uint(h)%64))
	*J(p.Add(a, u(aa))) = aU<<(uint(h)%64) | aS&r
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	N = *J(p.Add(a, v(u(b))+72))
	bP = *J(p.Add(a, v(u(b))+24))
	aV = e - N*bP
	if v(aV) < v(N) {
		goto o
	}
	aW = N
p:
	ab = bq + base.I32_wrap_i64(aV-aW)<<2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac != 0 {
		goto q
	}
	*I(p.Add(a, u(ab))) = l0
r:
	br = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = br
	bs = *I(p.Add(a, k[88]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 44, 4)))
	Fn52871(m, b+72, ae+16, b+95)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	O = *J(p.Add(a, v(u(b))+80))
	aX = 0
	l = 32
	aY = j(v(d) >> (uint(l) % 64))
	aZ = j(v(O) >> (uint(l) % 64))
	s = 4294967295
	a0 = d & s
	a1 = O & s
	a2 = a0 * a1
	a3 = j(v(a2)>>(uint(l)%64)) + a0*aZ
	a4 = a3&s + aY*a1
	*J(p.Add(a, v(u(b))+8)) = aX*O + aX*d + aY*aZ + j(v(a3)>>(uint(l)%64)) + j(v(a4)>>(uint(l)%64))
	*J(p.Add(a, u(b))) = a4<<(uint(l)%64) | a2&s
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	P = *J(p.Add(a, v(u(b))+72))
	bQ = *J(p.Add(a, v(u(b))+8))
	a5 = d - P*bQ
	if v(a5) < v(P) {
		goto s
	}
	a6 = P
t:
	af = bu + base.I32_wrap_i64(a5-a6)<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag != 0 {
		goto u
	}
	*I(p.Add(a, u(af))) = l0
v:
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = ai
	bv = *I(p.Add(a, v(u(l0))+60))
	if l1 != 0 {
		goto w
	}
	aj = ai
x:
	*I(p.Add(a, v(u(l0))+60)) = bv&-1048577 | aj
	bw = 0
	c = *I(p.Add(a, k[88]))
	if l1 == bw {
		goto y
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = A
	if A == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4))) = l0
z:
	*I(p.Add(a, v(u(c))+88)) = l0
	ak = 96
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if bx != 0 {
		n = ak
		goto b
	}
	*I(p.Add(a, v(u(c))+92)) = l0
	n = ak
b:
	am = c + n
	bz = 0
	bA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4)))))
	bB = bA + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4))), u(bB))
	bC = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(148), 4))), u(bC))
	an = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 4)))
	if ao == bz {
		D = C
		goto e
	}
	bD = 0
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ao, i(0), 4)))))
	if bE == bD {
		D = C
		goto e
	}
	bF = *I(p.Add(a, k[87]))
	D = bF + C
e:
	ap = *I(p.Add(a, k[88]))
	bG = *I(p.Add(a, v(u(l0))+20))
	bH = Fn9478(m, bG)
	a = m.M
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	*I(p.Add(a, v(u(ap))+48)) = D + bH + bI + 1
	m.G0 = b + 96
	return
k:
	aM = 0
	goto l
n:
	Fn58989(m, 204845, 505635, 1224)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = ac
A:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	if ad != 0 {
		y = ad
		goto A
	}
	*I(p.Add(a, v(u(y))+88)) = l0
	goto r
o:
	aW = 0
	goto p
u:
	z = ag
B:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 92, 4)))
	if ah != 0 {
		z = ah
		goto B
	}
	*I(p.Add(a, v(u(z))+92)) = l0
	goto v
s:
	a6 = 0
	goto t
w:
	aj = 1048576
	goto x
y:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = B
	if B == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 112, 4))) = l0
C:
	*I(p.Add(a, v(u(c))+100)) = l0
	al = 108
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if by != 0 {
		n = al
		goto b
	}
	*I(p.Add(a, v(u(c))+104)) = l0
	n = al
	goto b
}
func Fn53969(m *base.Module, l0 int32) {
	a := m.M
	var Q, b, A, R, S, T, q, B, V, C, D, E, W, c, X, f i
	var g, h, r, F, d, s, Y, Z, aa, G, ab, t, H, K, e, ac i
	var L, w, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, N, aC, aD, x, aE i
	var y, aF, l, aG, aH, aI, aJ, aK, n, aL, aM, aN, o, aO i
	var aP, aQ, O, aR, aS, aT, aU, z, aV, P, aW, aX, aY, aZ, a0, a1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ae, ag, ai, ak, am, ao, aq, as, au, aw, az, aC, aM
	Q = m.G0
	b = Q - 256
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 4228
	*I(p.Add(a, v(u(b))+84)) = 505635
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	aP = *J(p.Add(a, v(u(b))+84))
	*J(p.Add(a, v(u(b))+8)) = aP
	Fn52839(m, A+12, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	Fn53970(m, b+60, R, aQ, b+72)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+60))
	B = *I(p.Add(a, v(u(b))+64))
	if q == B {
		goto e
	}
	O = 0
	*J(p.Add(a, v(u(b))+48)) = O
	*I(p.Add(a, v(u(b))+40)) = 0
	*J(p.Add(a, v(u(b))+32)) = O
	aR = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+24)) = aR
	aS = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(b))+16)) = aS
	Fn53968(m, q, B-q, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 252, 4))) = C
	*J(p.Add(a, v(u(b))+244)) = 0
	D = *I(p.Add(a, v(u(b))+32))
	E = *I(p.Add(a, v(u(b))+36))
	Fn53971(m, b+244, D, E, (E-D)>>4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = b + 96
	X = *I(p.Add(a, v(u(b))+248))
	f = *I(p.Add(a, v(u(b))+244))
	g = C
	h = f
i:
	if h != X {
		goto j
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	aU = *J(p.Add(a, v(u(b))+24))
	if aT != aU {
		r = g
		goto f
	}
	z = *J(p.Add(a, v(u(b))+48))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	if v(z) <= v(aV) {
		r = g
		goto f
	}
	*J(p.Add(a, v(u(l0))+304)) = z
	*J(p.Add(a, v(u(l0))+288)) = z
	r = 1
f:
	if f == 0 {
		goto k
	}
	Fn9058(m, f)
	a = m.M
k:
	if r&1 == 0 {
		goto l
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = F
	d = *I(p.Add(a, k[89]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(l0))+152)) = s
	if s == F {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4))) = l0
m:
	*I(p.Add(a, v(u(d))+4)) = l0
	Y = *I(p.Add(a, u(d)))
	if Y != 0 {
		goto n
	}
	*I(p.Add(a, u(d))) = l0
n:
	Z = 8
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4)))))
	G = 1
	ab = aa + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(ab))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(148), 4))), u(G))
l:
	t = *I(p.Add(a, v(u(b))+32))
	if t == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+36)) = t
	Fn9058(m, t)
	a = m.M
e:
	aF = 0
	l = *I(p.Add(a, k[89]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4))), u(aF))
	aG = base.AtomicLoad32_8u(m, l, i(40))
	if aG != 1 {
		goto o
	}
	aH = 0
	base.AtomicStore32_8(m, l, i(40), aH)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Fn57688(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto g
	}
	aM = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[85])) = aN + 1
o:
	o = *I(p.Add(a, v(u(b))+60))
	if o == 0 {
		goto p
	}
	*I(p.Add(a, v(u(b))+64)) = o
	aO = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, o, aO-o)
	a = m.M
p:
	m.G0 = b + 256
	return
c:
	return
g:
	aK = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if n == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = n
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	Fn9018(m, n, aL-n)
	a = m.M
q:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
b:
	aE = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if y == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = y
	Fn9058(m, y)
	a = m.M
r:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto g
j:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	H = *I(p.Add(a, u(h)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if K == 0 {
		goto s
	}
	e = K
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if ac != H {
		goto u
	}
	aW = *J(p.Add(a, u(e)))
	if aW == P {
		goto v
	}
u:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	if L != 0 {
		e = L
		goto t
	}
s:
	w = Fn52838(m, b+92, 3, 12009)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150376
	ae = Fn9639(m, c, 1537121, 26)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn8127(m, c, P)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9639(m, c, 1546013, 11)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn8119(m, c, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9639(m, c, 1545360, 11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn54262(m, c, l0+20)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9639(m, c, 1546511, 11)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *J(p.Add(a, v(u(l0))+8))
	as = Fn8127(m, c, aX)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9639(m, c, 473173, 37)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9639(m, c, 1337252, 23)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aC = Fn59015(m, w)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	x = g
h:
	g = x
	h = h + 16
	goto i
v:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N&1024 != 0 {
		x = g
		goto h
	}
	*I(p.Add(a, v(u(e))+32)) = N | 1024
	x = 1
	goto h
d:
	aB = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if f == 0 {
		goto w
	}
	Fn9058(m, f)
	a = m.M
w:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto b
a:
	ay = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn59015(m, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto d
}
func Fn54401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, b, n, aI, aJ, Z, e, x, G, o, aK, aa, ab, aL, aM, K i
	var ac, q, L, y, ad, ae, aN, aO, d, af, ag, ah, aP, r, c, s i
	var z, aQ, A, ai, aj, N, f, O, t, ak, al, am, an, ao, P, ap i
	var aq, ar, as, at, au, av, Q, R, aR, aw, ax, ay, az, S, aA, g i
	var aS, T, aB, aT, aC, V, aD, C, aU, aV, aW, aX, aY, aZ, a0, w i
	var W, D, X, a1, l, a2, a3, a4, a5, aE, a6, a7, a8, a9, ba, E i
	var aF, bb, Y, aG, bc, bd, be, F i
	var bf j
	_, _ = aZ, a7
	aH = m.G0
	b = aH - 32
	m.G0 = b
	if l0 == 0 {
		F = b
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 948
	*I(p.Add(a, v(u(b))+12)) = 518883
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 432, 4)))
	bf = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = bf
	Fn52839(m, aI+4, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	Z = *I(p.Add(a, v(u(l0))+4))
	if Z == 0 {
		goto c
	}
	e = Z
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if x == G {
		goto l
	}
	*I(p.Add(a, v(u(e))+4)) = G + -32
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G+-16)), 0, 4)))
	if o == 0 {
		K = e
		goto m
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 140, 4)))
	Fn9058(m, aK)
	a = m.M
	aa = 0
	*I(p.Add(a, v(u(o))+140)) = aa
	ab = *I(p.Add(a, v(u(o))+76))
	if ab == aa {
		goto n
	}
	Fn54401(m, ab, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	Fn9058(m, o)
	a = m.M
	aM = *I(p.Add(a, v(u(l0))+4))
	K = aM
m:
	if K != 0 {
		e = K
		goto k
	}
c:
	ac = 0
	*I(p.Add(a, v(u(l0))+4)) = ac
	q = *I(p.Add(a, u(l0)))
	if q == ac {
		goto o
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if L == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = L
	Fn9058(m, L)
	a = m.M
p:
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, u(l0))) = 0
o:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto q
	}
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 131344, 4))) = ad
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 131384, 2))) = h(ad)
	ae = *I(p.Add(a, v(u(y))+v(k[90])))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = aN
q:
	if n == 0 {
		w = b
		goto d
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 432, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = af
	ag = b + 20
	*I(p.Add(a, v(u(b))+24)) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(b))+20)) = ag
	if ah == d {
		goto r
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	r = af
	c = ah
	s = aP
s:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if aQ != l0 {
		aw = z
		ax = r
		ay = s
		goto e
	}
	if z != d {
		goto t
	}
	f = z
	O = 1
f:
	if c == f {
		Q = r
		R = s
		goto u
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b+20 == d {
		ar = r
		as = s
		goto v
	}
	ak = 1
	if c == t {
		P = ak
		goto w
	}
	al = c
	am = ak
x:
	an = am + 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if ao != t {
		al = ao
		am = an
		goto x
	}
	P = an
w:
	ap = s - P
	*I(p.Add(a, v(u(d))+8)) = ap
	aq = P + r
	*I(p.Add(a, v(u(b))+28)) = aq
	ar = aq
	as = ap
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	au = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = at
	av = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, u(c))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = c
	*I(p.Add(a, v(u(b))+20)) = t
	*I(p.Add(a, v(u(t))+4)) = b + 20
	Q = ar
	R = as
u:
	if O != 0 {
		aw = f
		ax = Q
		ay = R
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	az = Q
	S = aR
	aA = R
y:
	if S != d {
		r = az
		c = S
		s = aA
		goto s
	}
r:
	g = b + 20
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if aS == 0 {
		goto g
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	T = *I(p.Add(a, v(u(g))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aT = *I(p.Add(a, u(g)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = aB
	if T == g {
		goto g
	}
	V = T
z:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	Fn9058(m, V)
	a = m.M
	if aD != g {
		V = aD
		goto z
	}
g:
	C = *I(p.Add(a, v(u(n))+432))
	aU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), u(aU))
	aV = base.AtomicLoad32_8u(m, C, i(32))
	if aV != 1 {
		w = b
		goto d
	}
	aW = 0
	base.AtomicStore32_8(m, C, i(32), aW)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn57688(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[85])) = a0 + 1
	w = b
d:
	if l1 == 0 {
		F = w
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+8))
	if W == 0 {
		goto A
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 131348, 4)))
	if D == 0 {
		l = W
		goto B
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if X == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = X
	Fn9058(m, X)
	a = m.M
C:
	Fn9058(m, D)
	a = m.M
	a1 = *I(p.Add(a, v(u(l0))+8))
	l = a1
B:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 131160, 4)))
	if a2 == 0 {
		goto h
	}
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if a3 == 9 {
		goto h
	}
	a4 = *I(p.Add(a, v(u(l))+v(k[91])))
	Fn53503(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
h:
	*J(p.Add(a, v(u(l))+v(k[92]))) = -1
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 131168, 4))) = aE
	*I(p.Add(a, v(u(l))+v(k[91]))) = aE
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = Fn58607(m, a6+131192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+8))
	Fn53150(m, a9+131352)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
A:
	E = *I(p.Add(a, v(u(l0))+908))
	if E == 0 {
		goto i
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	Fn59059(m, E)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aF == 0 {
		goto i
	}
	Y = aF
D:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	Fn59057(m, E, Y)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if aG != 0 {
		Y = aG
		goto D
	}
i:
	if q == 0 {
		goto E
	}
	Fn53150(m, l0+12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
E:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 922, 1))))
	if be != 1 {
		F = w
		goto b
	}
	Fn9058(m, l0)
	a = m.M
	F = w
b:
	m.G0 = F + 32
	return
a:
	return
l:
	if x == 0 {
		goto F
	}
	*I(p.Add(a, v(u(e))+4)) = x
	Fn9058(m, x)
	a = m.M
F:
	Fn9058(m, e)
	a = m.M
	goto c
e:
	az = ax
	S = aw
	aA = ay
	goto y
t:
	A = z
G:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aj = base.B2i32(ai == l0)
	if ai != l0 {
		f = A
		O = aj
		goto f
	}
	N = *I(p.Add(a, v(u(A))+4))
	if N != d {
		A = N
		goto G
	}
	f = N
	O = aj
	goto f
}
func Fn54658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, t, b, w, aI, aJ, N, aK, O, aL, P, aM, aN, x, Q i
	var aO, aP, aQ, R, k, y, l, z, aR, aS, A, C, D, S, T, U i
	var V, W, E, X, Y, Z, aT, aa, aU, aV, aW, F, ab, ac, ad, aX i
	var aY, ae, af, ag, c, G, ah, aZ, ai, a0, aj, ak, a1, al, a2, a3 i
	var H, am, a4, g, n, K, h, o, an, a5, a6, q, ao, ap, aq, ar i
	var as, a7, a8, r, a9, L, at, ba, bb, bc, bd, be i
	var d, au, av, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH j
	_ = aP
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if 337 <= u(f) {
		goto f
	}
	t = *I(p.Add(a, v(u(s))+12))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if w != 0 {
		k = w
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aI == 0 {
		goto h
	}
	aJ = *I(p.Add(a, v(u(b))+4))
	x = 0
	Q = aJ
i:
	*I(p.Add(a, v(u(b))+8)) = x + 1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aP = Fn54659(m, Q+aO*x, t, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+8))
	if R == 0 {
		goto j
	}
	k = R
g:
	y = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = y + l*(k+-1)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if f != aR {
		goto c
	}
	aS = *I(p.Add(a, u(z)))
	A = 0
	if f == A {
		E = A
		goto d
	}
	C = aS
	D = t
	S = f
k:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if T != U {
		goto l
	}
	V = 1
	W = S + -1
	if W != 0 {
		C = C + V
		D = D + V
		S = W
		goto k
	}
	E = A
d:
	if E != 0 {
		goto c
	}
	ae = base.B2i32(w == 0)
	af = z
m:
	ag = *I(p.Add(a, v(u(s))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(ah) <= u(G) {
		goto n
	}
	aZ = *I(p.Add(a, v(u(c))+4))
	H = G
	am = aZ
o:
	*I(p.Add(a, v(u(c))+8)) = H + 1
	if ag == 0 {
		goto e
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	g = am + a4*H
	n = ag
	K = 1
p:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if h == -1 {
		goto q
	}
	o = *I(p.Add(a, v(u(n))+12))
	switch K + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
	Fn58989(m, 0, 504776, 422)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1050686, 504776, 427)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 869532, 504776, 398)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 861813, 504776, 449)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *I(p.Add(a, u(b)))
	aK = *I(p.Add(a, v(u(b))+4))
	O = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[aL].(func(*base.Module, i, i, i, i) i)(m, N, aK, O, O)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		*I(p.Add(a, v(u(b))+12)) = 0
		*I(p.Add(a, v(u(b))+4)) = P
		aN = *I(p.Add(a, v(u(b))+8))
		x = aN
		Q = P
		goto i
	}
a:
	return 0
c:
	X = *I(p.Add(a, v(u(b))+12))
	if u(k) < u(X) {
		F = k
		ab = y
		ac = l
		goto v
	}
	Y = *I(p.Add(a, u(b)))
	Z = X << 1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aa = m.T0[aT].(func(*base.Module, i, i, i, i) i)(m, Y, y, k*l, Z*l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = Z
	*I(p.Add(a, v(u(b))+4)) = aa
	aV = *I(p.Add(a, v(u(b))+16))
	aW = *I(p.Add(a, v(u(b))+8))
	F = aW
	ab = aa
	ac = aV
v:
	ad = 1
	*I(p.Add(a, v(u(b))+8)) = F + ad
	aX = Fn54659(m, ab+F*ac, t, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = ad
	af = aX
	goto m
l:
	E = T - U
	goto d
n:
	ai = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, v(u(c))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ak = ah << 1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	al = m.T0[a1].(func(*base.Module, i, i, i, i) i)(m, ai, a0, aj*G, aj*ak)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = ak
	*I(p.Add(a, v(u(c))+4)) = al
	a3 = *I(p.Add(a, v(u(c))+8))
	H = a3
	am = al
	goto o
w:
	if ar != 5 {
		goto e
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	r = a7 + a8
	*I(p.Add(a, v(u(l1))+8)) = r
	if ae == 0 {
		goto x
	}
	L = f + r + 2616
y:
	*I(p.Add(a, v(u(l1))+8)) = L
	at = L
z:
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 18408196, 4)))
	return base.B2i32(u(at) < u(ba))
b:
	ar = K + 1
	as = *I(p.Add(a, v(u(n))+8))
	if as != 0 {
		n = as
		K = ar
		goto p
	}
	goto w
r:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ao = 24
	ap = 65280
	aq = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = q<<(uint(ao)%32) | q&ap<<(uint(aq)%32) | (i(u(q)>>(uint(aq)%32))&ap | i(u(q)>>(uint(ao)%32)))
	goto b
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = h
	*I(p.Add(a, v(u(g))+24)) = h
	an = Fn9055(m, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+16)) = an
	if h == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, an, o, h)
	goto b
t:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aB = 56
	aC = 65280
	aD = 40
	aE = 16711680
	aF = 24
	aG = 4278190080
	aH = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = e<<(uint(aB)%64) | e&aC<<(uint(aD)%64) | (e&aE<<(uint(aF)%64) | e&aG<<(uint(aH)%64)) | (j(v(e)>>(uint(aH)%64))&aG | j(v(e)>>(uint(aF)%64))&aE | (j(v(e)>>(uint(aD)%64))&aC | j(v(e)>>(uint(aB)%64))))
	goto b
s:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	au = 56
	av = 65280
	aw = 40
	ax = 16711680
	ay = 24
	az = 4278190080
	aA = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d<<(uint(au)%64) | d&av<<(uint(aw)%64) | (d&ax<<(uint(ay)%64) | d&az<<(uint(aA)%64)) | (j(v(d)>>(uint(aA)%64))&az | j(v(d)>>(uint(ay)%64))&ax | (j(v(d)>>(uint(aw)%64))&av | j(v(d)>>(uint(au)%64))))
	goto b
x:
	a9 = *I(p.Add(a, v(u(b))+8))
	if u(a9) < 65 {
		at = r
		goto z
	}
	L = r + 40
	goto y
}
func Fn54877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, c, d, au, av, l, aw, A, ax, P, n, Q, ay, az, R, o i
	var aA, q, aB, r, aC, T, e, U, V, C, W, aD, aE, f, X, D i
	var Y, Z, s, aa, ab, ac, E, F, aF, g, k, aG, ad, aH, G, ae i
	var aI, t, w, af, aJ, aK, aL, x, ag, ah, aM, K, aN, ai, aj, ak i
	var y, aO, aP, z, L, al, aQ, am, an, ao, aR, ap, aS, aT, aU, aV i
	var aq, N, aW, aX, aY, aZ, ar, O, a0, a1, a2, a3, a4, as, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl j
	_, _, _, _, _ = aw, aB, aU, aY, a0
	at = m.G0
	c = at - 256
	m.G0 = c
	d = Fn9646(m, c+224, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aw = base.B2i32(l < 0)
	if l < 0 {
		goto i
	}
	A = l
j:
	if A == 0 {
		goto k
	}
	ax = *I(p.Add(a, u(d)))
	if l < 0 {
		goto l
	}
	P = d
m:
	n = P
	Q = A
n:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ay != 92 {
		goto o
	}
	az = 47
	*B(p.Add(a, u(n))) = b(az)
o:
	R = Q + -1
	if R != 0 {
		n = n + 1
		Q = R
		goto n
	}
k:
	o = 0
	aA = *I(p.Add(a, v(u(d))+4))
	q = i(*S(p.Add(a, v(u(d))+11)))
	aB = base.B2i32(q < o)
	if q < o {
		goto p
	}
	r = q
q:
	if r != 0 {
		goto r
	}
	C = 3
e:
	if C != 0 {
		g = 0
		k = 1
		goto b
	}
	W = 0
	aD = *I(p.Add(a, u(d)))
	aE = i(*S(p.Add(a, v(u(d))+11)))
	if aE < W {
		goto s
	}
	f = d
t:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if X == 0 {
		g = W
		k = 1
		goto b
	}
	D = f
	Y = 0
	Z = X
u:
	if Z&255 == 47 {
		goto v
	}
	s = Y
w:
	aa = D + 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if ab != 0 {
		D = aa
		Y = s
		Z = ab
		goto u
	}
	ac = 1
	E = 0
	if s == E {
		g = E
		k = ac
		goto b
	}
	F = s - f + 1
	if F == 0 {
		g = E
		k = ac
		goto b
	}
	Fn53092(m, l0, f, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	g = F
	k = 0
b:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ad = *I(p.Add(a, v(u(l0))+16))
	aH = Fn9478(m, ad)
	a = m.M
	G = aH + 1
	ae = Fn9055(m, G)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if G == 0 {
		goto x
	}
	base.MemoryCopy(m, ae, ad, G)
x:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(t)
	*I(p.Add(a, v(u(c))+48)) = t
	*H(p.Add(a, v(u(c))+44)) = h(t)
	*I(p.Add(a, v(u(c))+40)) = aG
	*I(p.Add(a, v(u(c))+28)) = -1
	*J(p.Add(a, v(u(c))+20)) = 0
	*J(p.Add(a, v(u(c))+12)) = 30064771123
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = ae
	base.MemoryFill(m, c+56, i(0), i(160))
	*I(p.Add(a, v(u(c))+8)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 2
	w = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, v(u(l0))+12))
	if u(af) <= u(w) {
		goto y
	}
	aJ = Fn54836(m, w, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto z
	}
	ar = aJ + 224
	*I(p.Add(a, v(u(l0))+8)) = ar
	O = ar
A:
	*I(p.Add(a, v(u(l0))+8)) = O
	if k != 0 {
		goto B
	}
	a0 = Fn16251(m, d, 0, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
B:
	a2 = *I(p.Add(a, v(u(l0))+24))
	a3 = *I(p.Add(a, u(d)))
	a4 = i(*S(p.Add(a, v(u(d))+11)))
	if a4 < 0 {
		goto C
	}
	as = d
D:
	Fn54862(m, O+-224, a2, as, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn54857(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto E
	}
	bf = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bf {
		goto F
	}
	bg = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
F:
	m.G0 = c + 256
	return 10
d:
	return 0
i:
	A = av
	goto j
l:
	P = ax
	goto m
c:
	a9 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ba {
		goto G
	}
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto d
r:
	aC = *I(p.Add(a, u(d)))
	if q < o {
		goto H
	}
	T = d
I:
	e = o
J:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+e)), 0, 1))))
	if U == 47 {
		goto f
	}
	if U == 92 {
		goto f
	}
	V = e + 1
	if r != V {
		e = V
		goto J
	}
g:
	C = 2
	goto e
p:
	r = aA
	goto q
H:
	T = aC
	goto I
f:
	if r == e {
		goto g
	}
	if e == -1 {
		goto g
	}
	C = base.B2i32(e != 0)
	goto e
s:
	f = aD
	goto t
v:
	s = D
	goto w
a:
	a6 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn54857(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto K
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto c
y:
	x = l0 + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = w - ag
	aM = base.I32_div_s(ah, i(224))
	K = aM + 1
	if u(K) < 19173962 {
		goto L
	}
	Fn54837(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aL = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = w
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = x
	ai = base.I32_div_s(af-ag, i(224))
	aj = ai << 1
	if u(K) < u(aj) {
		goto M
	}
	ak = K
N:
	if u(ai) < 9586980 {
		goto O
	}
	y = 19173961
P:
	if y != 0 {
		goto Q
	}
	z = 0
R:
	*I(p.Add(a, v(u(c))+236)) = z
	L = z + ah
	*I(p.Add(a, v(u(c))+244)) = L
	*I(p.Add(a, v(u(c))+248)) = z + y*224
	*I(p.Add(a, v(u(c))+240)) = L
	al = Fn54836(m, L, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	am = 224
	*I(p.Add(a, v(u(c))+244)) = al + am
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, v(u(l0))+8))
	aR = base.I32_div_s(ao-an, i(-224))
	ap = al + aR*am
	Fn54839(m, x, an, ao, ap)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto h
	}
	aq = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(l0))+8)) = aq
	N = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = ap
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(l0))+12)) = aX
	*I(p.Add(a, v(u(c))+240)) = N
	*I(p.Add(a, v(u(c))+244)) = N
	*I(p.Add(a, v(u(c))+248)) = aW
	*I(p.Add(a, v(u(c))+236)) = N
	aY = Fn54840(m, c+236)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	O = aq
	goto A
Q:
	aO = Fn54838(m, x, y, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = aO
	goto R
M:
	ak = aj
	goto N
O:
	y = ak
	goto P
h:
	aT = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = Fn54840(m, c+236)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
C:
	as = a3
	goto D
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, c, aC, aD, aE, g, q, aF, aG, aH, aI, aJ, aK, F, aL, aM i
	var aN, aO, Y, Z, aP, aQ, aa, aR, aS, G, ab, r, s, aT, aU, d i
	var e, K, ac, L, aV, N, O, aW, ad, P, ae, aX, aY, af, aZ, ag i
	var a0, ah, a1, t, Q, a2, a3, ai, aj, a4, a5, ak, al, a6, w, R i
	var a7, a8, am, x, S, a9, an, y, ba, bb, bc, T, ao, ap, bd, be i
	var bf, aq, bg, z, ar, bh, A, bi, h, bj, bk, bl, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, C, bB, bC, bD, bE i
	var bF, bG, bH, bI, D, bJ, bK, bL, bM, bN, bO, bP, as, bQ, bR, bS i
	var bT, bU, at, bV, l, au, bW, av i
	var bX, bY, n, f, E, V, aw, bZ, b0, ax, ay, W, az, b1, X, aA j
	var o j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, bj, bm, bo, bq, bs, bv, bz, bC, bF, bH, bO, bR
	aB = m.G0
	c = aB - 160
	m.G0 = c
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 1))))
	if aD != 0 {
		av = 0
		goto l
	}
	aE = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 172, 4)))
	if g != 0 {
		goto m
	}
	q = Fn52838(m, c+8, 3, 12411)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	aG = Fn9639(m, q+4, 405829, 43)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto n
	}
	bR = Fn59015(m, q)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	aA = 0
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(bU) {
		l = bT
		o = aA
		goto c
	}
	at = 0
	Fn52178(m, 1467, at, at)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	l = 166
	o = aA
c:
	au = *I(p.Add(a, v(u(l0))+688))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8))) = o
	bW = 1
	*B(p.Add(a, v(u(au))+4)) = b(bW)
	av = l
l:
	m.G0 = c + 160
	return av
m:
	F = 0
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(aL) {
		l = F
		o = 0
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 364, 4)))
	bY = m.T0[aN].(func(*base.Module, i) j)(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+8))
	if Y == 0 {
		goto o
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	if Z != 0 {
		aa = Z
		goto p
	}
o:
	aP = m.G1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+384)), 0, 4)))
	aa = aQ
p:
	Fn52817(m, l0, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(l0))+572))
	if aS == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	ab = 0
	n = 0
	r = ab
	s = ab
q:
	aT = *I(p.Add(a, v(u(l0))+688))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aU+r)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 2))))
	ac = *I(p.Add(a, v(u(d))+56))
	if ac&1072693248 == 0 {
		ae = K
		goto r
	}
	L = i(u(ac)>>20) & 1023
	if L != 0 {
		goto s
	}
	P = 0
g:
	ae = K - P
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 64, 4)))
	af = aY + ae*24
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if aZ&64 == 0 {
		goto t
	}
	ag = -1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	ah = a0 & 1023
	if ah == 0 {
		x = ag
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	t = a1
	Q = 0
u:
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 2))))
	if a2&4095 != 0 {
		goto h
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if a3 != af {
		goto h
	}
	S = Q
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 312, 4))) = S
	Fn53896(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = *J(p.Add(a, v(u(d))+288))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	E = *J(p.Add(a, v(u(d))+304))
	if f == 0 {
		goto j
	}
	if f == E {
		goto j
	}
	if v(E) < v(f) {
		goto v
	}
	V = E
w:
	if v(V) < v(n) {
		goto x
	}
	aw = V
y:
	X = aw
z:
	D = *I(p.Add(a, v(u(d))+284))
	bJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), u(bJ))
	bK = base.AtomicLoad32_8u(m, D, i(28))
	if bK != 1 {
		goto A
	}
	bL = 0
	base.AtomicStore32_8(m, D, i(28), bL)
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn57688(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[85])) = bP + 1
A:
	as = s + 1
	bQ = *I(p.Add(a, v(u(l0))+572))
	if u(bQ) <= u(as) {
		l = F
		o = X
		goto c
	}
	n = X
	r = r + 4
	s = as
	goto q
a:
	return 0
n:
	aI = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59015(m, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
f:
	l = F
	o = 0
	goto c
s:
	aV = *I(p.Add(a, v(u(d))+68))
	N = aV + 12
	O = 0
B:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if u(K) < u(aW&1023) {
		P = O
		goto g
	}
	ad = O + 1
	if L != ad {
		N = N + 40
		O = ad
		goto B
	}
	P = L
	goto g
C:
	S = R
	goto i
d:
	S = x
	goto i
t:
	aj = -1
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if a5&4 != 0 {
		goto D
	}
	ak = 10
E:
	al = i(u(a4)>>(uint(ak)%32)) & 1023
	if al == 0 {
		x = aj
		goto d
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	w = a6
	R = 0
F:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if af != a7 {
		goto G
	}
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))))
	if a8&4095 == 0 {
		goto C
	}
G:
	am = R + 1
	if al != am {
		w = w + 12
		R = am
		goto F
	}
	x = aj
	goto d
h:
	ai = Q + 1
	if ah != ai {
		t = t + 12
		Q = ai
		goto u
	}
	x = ag
	goto d
D:
	ak = 20
	goto E
j:
	if E != 0 {
		ax = f
		goto k
	}
	an = 0
	y = *I(p.Add(a, v(u(l0))+688))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	if u(ba) <= u(s) {
		z = an
		goto e
	}
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 448, 4)))
	ao = *I(p.Add(a, v(u(y))+36))
	if ao == 0 {
		goto H
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	if u(T) < u(ap) {
		goto I
	}
H:
	if T != 64 {
		z = an
		goto e
	}
	bd = *I(p.Add(a, v(u(y))+32))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+r)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 100, 4)))
	z = bf
e:
	ar = Fn58374(m, z, G, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ar == 10 {
		goto J
	}
	if ar != 1500 {
		goto K
	}
	A = Fn52838(m, c+8, 1, 12412)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150416
	h = A + 4
	bj = Fn9639(m, h, 1517325, 86)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = Fn9478(m, G)
	a = m.M
	bm = Fn9639(m, h, G, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = Fn9639(m, h, 1525033, 21)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = Fn54262(m, h, d+20)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bs = Fn9639(m, h, 1215088, 99)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	bz = Fn59015(m, A)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	C = Fn52838(m, c+8, 3, 12413)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150376
	bC = Fn9639(m, C+4, 1288052, 122)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto L
	}
	bH = Fn59015(m, C)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto f
v:
	V = f
	goto w
x:
	aw = n
	goto y
k:
	ay = 1
	W = Fn52810(m, ax, ay, ay, 0, bY)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*J(p.Add(a, v(u(d))+288)) = W
	if v(W) < v(n) {
		goto M
	}
	az = W
N:
	X = az
	goto z
I:
	aq = 2
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap*s<<(uint(aq)%32)+T<<(uint(aq)%32))), 0, 4)))
	z = bg
	goto e
J:
	b0 = *J(p.Add(a, u(c)))
	ax = b0
	goto k
K:
	Fn58989(m, 0, 504723, 762)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = Fn59015(m, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
M:
	az = n
	goto N
L:
	bE = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn59015(m, C)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
}
func Fn56902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, c, aq, f, ar, as, at, C, au, D, av, aw, E, ax, ay, F i
	var s, l, G, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, K, aU, aV, L, aW, aX, N i
	var e, O, aY, aZ, a0, a1, a2, P, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, Q, bg, R, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, t, w, S, n, g, T, q, V, W, X, Y, Z, aa, ab, x j
	var bq, ac, ad, br, y, z, ae, o, h, af, r, ag, ah, ai, aj, ak j
	var al, am, A, bs, an, ao, bt, bu j
	_, _, _, _, _ = aE, aL, bb, bj, bk
	ap = m.G0
	c = ap - 144
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 424, 1))))
	if ar != 0 {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 49, 1))))
	if at&1 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = 635
	*I(p.Add(a, v(u(c))+124)) = 505535
	bp = *J(p.Add(a, v(u(c))+124))
	*J(p.Add(a, v(u(c))+56)) = bp
	C = Fn54415(m, c+132, c+56, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 98392, 4)))
	Fn52871(m, c+72, av+16, c+143)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = c + 32
	w = *J(p.Add(a, v(u(c))+80))
	S = 0
	n = 4294967295
	g = 32
	T = j(v(t) >> (uint(g) % 64))
	q = t&n*1048577 + T ^ 1653893711
	V = j(v(q) >> (uint(g) % 64))
	W = j(v(w) >> (uint(g) % 64))
	X = q & n
	Y = w & n
	Z = X * Y
	aa = j(v(Z)>>(uint(g)%64)) + X*W
	ab = aa&n + V*Y
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = S*w + S*q + V*W + j(v(aa)>>(uint(g)%64)) + j(v(ab)>>(uint(g)%64))
	*J(p.Add(a, u(E))) = ab<<(uint(g)%64) | Z&n
	ax = *I(p.Add(a, v(u(D))+v(k[93])))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 4)))
	x = *J(p.Add(a, v(u(c))+72))
	bq = *J(p.Add(a, v(u(c))+40))
	ac = q - x*bq
	if v(ac) < v(x) {
		goto h
	}
	ad = x
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ay+base.I32_wrap_i64(ac-ad)<<2)), 0, 4)))
	if F == 0 {
		goto j
	}
	s = 0
	l = F
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if az != base.I32_wrap_i64(t) {
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if aA != base.I32_wrap_i64(T) {
		goto g
	}
	if s != 0 {
		goto e
	}
	d = l
l:
	if G != 0 {
		s = d
		l = G
		goto k
	}
	if d != 0 {
		goto m
	}
j:
	aB = Fn56903(m, c+72, l2, l0, 0, 8194)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = 652
	*I(p.Add(a, v(u(c))+64)) = 505535
	br = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = br
	Fn52839(m, f, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn56952(m, aB, f, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(aG))
	aH = base.AtomicLoad32_8u(m, f, i(28))
	if aH != 1 {
		goto d
	}
	aI = 0
	base.AtomicStore32_8(m, f, i(28), aI)
	aJ = *I(p.Add(a, v(u(f))+4))
	Fn57688(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[85])) = aM + 1
d:
	bk = Fn56864(m, C+4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	bm = *I(p.Add(a, k[94]))
	Fn56866(m, bm+64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto n
	}
f:
	m.G0 = c + 144
	return
c:
	return
o:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	bg = *I(p.Add(a, v(u(d))+28))
	if bg == 0 {
		goto p
	}
	if Q&1 != 0 {
		goto d
	}
p:
	R = 1
	bh = Q | R
	*B(p.Add(a, v(u(d))+56)) = b(bh)
	bi = *I(p.Add(a, u(d)))
	bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bi, i(192), 4))), base.Ui32(R)))
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 8))) = bu
	goto d
a:
	ba = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn56864(m, C+4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, bd+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto q
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto c
e:
	y = *J(p.Add(a, u(l0)))
	K = *I(p.Add(a, k[94]))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 98392, 4)))
	Fn52871(m, c+72, aU+16, c+143)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	L = c + 16
	z = *J(p.Add(a, v(u(c))+80))
	ae = 0
	o = 4294967295
	h = 32
	af = j(v(y) >> (uint(h) % 64))
	r = y&o*1048577 + af ^ 1653893711
	ag = j(v(r) >> (uint(h) % 64))
	ah = j(v(z) >> (uint(h) % 64))
	ai = r & o
	aj = z & o
	ak = ai * aj
	al = j(v(ak)>>(uint(h)%64)) + ai*ah
	am = al&o + ag*aj
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = ae*z + ae*r + ag*ah + j(v(al)>>(uint(h)%64)) + j(v(am)>>(uint(h)%64))
	*J(p.Add(a, u(L))) = am<<(uint(h)%64) | ak&o
	aW = *I(p.Add(a, v(u(K))+v(k[93])))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 40, 4)))
	A = *J(p.Add(a, v(u(c))+72))
	bs = *J(p.Add(a, v(u(c))+24))
	an = r - A*bs
	if v(an) < v(A) {
		goto r
	}
	ao = A
s:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aX+base.I32_wrap_i64(an-ao)<<2)), 0, 4)))
	if N == 0 {
		goto t
	}
	e = N
u:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if aY != base.I32_wrap_i64(y) {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if aZ != base.I32_wrap_i64(af) {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if a0 == 0 {
		goto b
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	if a1&1 == 0 {
		goto b
	}
	a2 = *I(p.Add(a, u(e)))
	if a2 != f {
		goto b
	}
	P = *I(p.Add(a, v(u(e))+48))
	if P&2318 != 2 {
		goto b
	}
	if P&16384 != 0 {
		goto d
	}
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 2))))
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if a3 != a4 {
		goto b
	}
	a5 = *I(p.Add(a, v(u(e))+12))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 56, 4)))
	a7 = Fn56892(m, e+60, l1, 0, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto d
	}
b:
	if O != 0 {
		e = O
		goto u
	}
t:
	Fn56899(m, 8194, l0, l2, f, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aN != f {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if aO != 8226 {
		goto e
	}
	aP = *I(p.Add(a, v(u(d))+28))
	if aP == 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(d))+12))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 56, 4)))
	aS = Fn56892(m, d+60, l1, 0, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto o
	}
	goto e
h:
	ad = 0
	goto i
g:
	d = s
	goto l
r:
	ao = 0
	goto s
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, aC, c, T, W, aD, aE, X, aF, Y, Z, aG, aH, aI, A, k i
	var aa, ab, aJ, aK, aL, ac, ad, aM, aN, aO, ae, aP, aQ, aR, n, aS i
	var af, aT, aU, aV, aW, aX, ag, t, aY, aZ, a0, ah, a1, e, a2, ai i
	var C, a3, a4, a5, a6, o, q, r, aj, D, ak, E, al, am, a7, a8 i
	var F, G, d, an, ao, ap, aq, w, a9, K, ba, L, ar, bb, as, at i
	var x, bc, bd, N, O, be, bf, P, au, bg, av, aw, ax, s, y, z i
	var bh, bi, Q, ay, az, bj, bk, bl, aA, bm, R, S, bn, bo, bp, bq i
	var br, bs i
	var l, f, bt, bu, bv, bw, bx, aB, by, bz, bA, bB, bC, bD j
	_, _, _, _, _, _, _, _, _, _, _ = aD, aG, aJ, aM, bp, br, bt, bu, bv, bw, bx
	g = 0
	aC = m.G0
	c = aC - 1136
	m.G0 = c
	T = c + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = g
	W = c + 20
	*I(p.Add(a, u(T))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = g
	*J(p.Add(a, v(u(c))+532)) = l
	*I(p.Add(a, v(u(c))+4)) = W
	aD = 12
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	X = 1
	aF = aE + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aF))
	Y = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = g
	Z = c + 564
	*I(p.Add(a, u(Y))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = g
	*J(p.Add(a, v(u(c))+1076)) = l
	*I(p.Add(a, v(u(c))+548)) = Z
	aG = 556
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aI = aH + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aI))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = g
	*B(p.Add(a, v(u(c))+1090)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = g
	A = 1
	k = 0
	f = 0
	*J(p.Add(a, v(u(c))+544)) = f
	aa = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(A)
	*I(p.Add(a, v(u(c))+1084)) = k
	*J(p.Add(a, v(u(c))+1076)) = f
	ab = c + 564
	*I(p.Add(a, v(u(c))+548)) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = k
	*I(p.Add(a, u(aa))) = ab
	aJ = 556
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aL = aK + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aL))
	*J(p.Add(a, u(c))) = f
	ac = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+540)) = k
	*J(p.Add(a, v(u(c))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = k
	ad = c + 20
	*I(p.Add(a, v(u(c))+4)) = ad
	*I(p.Add(a, u(ac))) = ad
	aM = 12
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aO = aN + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aO))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = f
	*H(p.Add(a, v(u(c))+1088)) = h(k)
	*B(p.Add(a, v(u(c))+1090)) = b(k)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ae = *I(p.Add(a, v(u(c))+1100))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae<<2)), 14862258, 1))))
	if aP != 1 {
		goto f
	}
	*I(p.Add(a, v(u(c))+1100)) = 2
f:
	if ae != 2 {
		goto g
	}
	aQ = i(*B(p.Add(a, v(u(c))+1090)))
	if aQ != 1 {
		goto h
	}
	aR = *I(p.Add(a, v(u(c))+1092))
	n = aR<<6&8128 + 18416584
	aS = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aS + -1 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	}
	bt = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	af = 0
	*I(p.Add(a, v(u(c))+1092)) = af
	*B(p.Add(a, v(u(c))+1090)) = b(af)
h:
	*I(p.Add(a, v(u(c))+1100)) = 2
g:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 28, 4)))
	Fn58191(m, l0, l1, aU, 0, l3, l2, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aW == 0 {
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if aX == ag {
		goto c
	}
	t = ag + -8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if aZ == 0 {
		goto m
	}
	Fn58989(m, 204142, 517356, 1365)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = Fn53157(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	m.G0 = c + 1136
	return
a:
	bo = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = Fn53157(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
d:
	return
l:
	bx = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	bw = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	bv = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	bu = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
c:
	Fn57561(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto n
m:
	ah = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = Fn59055(m, ah, i(u(a1)>>4)+160, ah)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	ai = e + 16
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aB
	C = e + 24
	a3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = a3
	*I(p.Add(a, u(ai))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	a5 = a4 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(a5))
o:
	a6 = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = e
	o = *I(p.Add(a, v(u(l1))+4))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 2))))
	r = i(*H(p.Add(a, v(u(o))+2)))
	aj = (q + r) * 20
	D = aj + 28
	ak = (aj + 35) & 8388600
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	by = j(*U(p.Add(a, v(u(E))+28)))
	if v(base.I64_extend_i32_u(ak)+base.I64_extend_i32_u(al)) <= v(by) {
		F = E
		G = al
		goto p
	}
	am = Fn59052(m, e, D)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4)))
	F = am
	G = a8
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = G + ak
	d = F + G
	if D == 0 {
		goto q
	}
	base.MemoryFill(m, d, i(0), D)
q:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(q)
	*H(p.Add(a, v(u(d))+2)) = h(r)
	an = 0
	*H(p.Add(a, u(d))) = h(an)
	ao = d + 28
	*I(p.Add(a, v(u(d))+8)) = ao
	*H(p.Add(a, v(u(d))+4)) = h(r)
	ap = r * 20
	if q != 0 {
		goto r
	}
	aq = an
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aq
	if r == 0 {
		goto t
	}
	w = 0
u:
	a9 = *I(p.Add(a, v(u(d))+8))
	K = a9 + w
	ba = *I(p.Add(a, v(u(o))+8))
	L = ba + w
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bz
	ar = 16
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L+ar)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+ar)), 0, 4))) = bb
	as = 8
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(L+as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K+as)), 0, 8))) = bA
	at = w + 20
	if ap != at {
		w = at
		goto u
	}
t:
	if q == 0 {
		goto v
	}
	x = 0
w:
	bc = *I(p.Add(a, v(u(d))+8))
	bd = i(*H(p.Add(a, v(u(d))+2)))
	N = 20
	O = bc + bd*N + x
	be = *I(p.Add(a, v(u(o))+8))
	bf = i(*H(p.Add(a, v(u(o))+2)))
	P = be + bf*N + x
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = bB
	au = 16
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P+au)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+au)), 0, 4))) = bg
	av = 8
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(P+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+av)), 0, 8))) = bC
	aw = x + N
	if q*20 != aw {
		x = aw
		goto w
	}
v:
	ax = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4))) = d
	s = d
	y = 0
	z = ax
x:
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 2))))
	if u(bh) <= u(y) {
		goto c
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Q = bi + y*20
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if ay == -1 {
		R = s
		S = z
		goto e
	}
	az = *I(p.Add(a, u(Q)))
	if az == 0 {
		R = s
		S = z
		goto e
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bk = Fn59051(m, bj, az, ay)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, u(Q))) = bk
	aA = *I(p.Add(a, u(t)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	R = bm
	S = aA
e:
	s = R
	y = y + 1
	z = S
	goto x
r:
	aq = ao + ap
	goto s
}
func Fn58527(m *base.Module) {
	a := m.M
	var l, d, f, n, o, q, r, s, t, w, x, y, g, z, A, e i
	var C, c j
	_, _, _, _ = n, q, t, x
	l = m.G0
	d = l - 112
	m.G0 = d
	base.MemoryCopy(m, d+8, i(11198504), i(96))
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = f
	*I(p.Add(a, v(u(d))+104)) = d + f
	C = *J(p.Add(a, v(u(d))+104))
	*J(p.Add(a, u(d))) = C
	n = Fn52780(m, 18459424, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9255(m, 24196, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18514592, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18514600, 4))) = s
	base.MemoryFill(m, i(18514368), i(0), i(216))
	base.MemoryFill(m, i(18514612), i(0), i(48))
	t = Fn9255(m, 24197, 0, 1024)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		g = 16384
		*H(p.Add(a, k[95])) = h(g)
		z = y & 252
		*B(p.Add(a, k[96])) = b(z)
		A = *I(p.Add(a, k[97]))
		*I(p.Add(a, k[97])) = A&-131072 | g
		base.MemoryFill(m, i(18470420), i(0), i(128))
		base.MemoryFill(m, i(18470552), i(0), i(128))
		base.MemoryFill(m, i(18470684), i(0), i(128))
		base.MemoryFill(m, i(18470824), i(0), i(128))
		base.MemoryFill(m, i(18470956), i(0), i(128))
		base.MemoryFill(m, i(18471088), i(0), i(128))
		base.MemoryFill(m, i(18471220), i(0), i(128))
		base.MemoryFill(m, i(18471352), i(0), i(128))
		base.MemoryFill(m, i(18471484), i(0), i(128))
		base.MemoryFill(m, i(18471616), i(0), i(128))
		base.MemoryFill(m, i(18471748), i(0), i(128))
		base.MemoryFill(m, i(18471880), i(0), i(128))
		base.MemoryFill(m, i(18472012), i(0), i(128))
		base.MemoryFill(m, i(18472152), i(0), i(128))
		base.MemoryFill(m, i(18472284), i(0), i(128))
		base.MemoryFill(m, i(18472416), i(0), i(128))
		base.MemoryFill(m, i(18472548), i(0), i(4160))
		base.MemoryFill(m, i(18476712), i(0), i(4160))
		base.MemoryFill(m, i(18480876), i(0), i(4160))
		base.MemoryFill(m, i(18485040), i(0), i(4160))
		base.MemoryFill(m, i(18489204), i(0), i(4160))
		base.MemoryFill(m, i(18493368), i(0), i(4160))
		base.MemoryFill(m, i(18497532), i(0), i(4160))
		base.MemoryFill(m, i(18501696), i(0), i(4160))
		base.MemoryFill(m, i(18505860), i(0), i(4160))
		base.MemoryFill(m, i(18510024), i(0), i(4160))
		e = 0
		c = 0
		*J(p.Add(a, k[98])) = c
		*J(p.Add(a, k[99])) = c
		*J(p.Add(a, k[100])) = c
		*J(p.Add(a, k[101])) = c
		*J(p.Add(a, k[102])) = c
		*J(p.Add(a, k[103])) = c
		*J(p.Add(a, k[104])) = c
		*J(p.Add(a, k[105])) = c
		*J(p.Add(a, k[106])) = c
		*J(p.Add(a, k[107])) = c
		*J(p.Add(a, k[108])) = c
		*J(p.Add(a, k[109])) = c
		*B(p.Add(a, k[110])) = b(e)
		*I(p.Add(a, k[111])) = e
		*B(p.Add(a, k[112])) = b(e)
		*I(p.Add(a, k[113])) = e
		*B(p.Add(a, k[114])) = b(e)
		*I(p.Add(a, k[115])) = e
		*B(p.Add(a, k[116])) = b(e)
		*I(p.Add(a, k[117])) = e
		*I(p.Add(a, k[118])) = e
		m.G0 = d + 112
		return
	}
a:
	return
}
func Fn58805(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var at, c, w, O, g, x, au, av, s, aw, y, P, z, ax, ay, az i
	var d, aA, aB, aC, aD, aE, aF, Q, D, aG, aH, t, R, aI, aJ, E i
	var aK, S, A, T, V, F, aL, aM, aN, W, X, e, G, q, Y, Z i
	var aO, aP, aQ, aa, ab, aR, aS, aT, aU, K, aV, aW, aX, r, aY, aZ i
	var a0, L, a1, ac, C, ad, ae, N, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba i
	var f, bb, bc, l, af, ag, ah, ai, aj, ak, al, n, bd, o, am, an j
	var ao, ap, aq, ar, as, be j
	_, _, _, _, _, _, _, _ = au, ax, aA, aD, aO, aR, a6, a9
	at = m.G0
	c = at - 1168
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	w = c + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = f
	O = c + 32
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = g
	x = c + 36
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = g
	*J(p.Add(a, v(u(c))+548)) = f
	*I(p.Add(a, v(u(c))+20)) = x
	au = 28
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	s = 1
	aw = av + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(aw))
	y = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = f
	P = c + 576
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = g
	z = c + 580
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = g
	*J(p.Add(a, v(u(c))+1092)) = f
	*I(p.Add(a, v(u(c))+564)) = z
	ax = 572
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	az = ay + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(az))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = g
	*B(p.Add(a, v(u(c))+1106)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = g
	d = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	*J(p.Add(a, u(y))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(s)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	*I(p.Add(a, v(u(d))+548)) = z
	*I(p.Add(a, u(P))) = g
	*I(p.Add(a, u(y))) = z
	aA = 556
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aC = aB + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aC))
	*J(p.Add(a, u(d))) = f
	*J(p.Add(a, u(w))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, u(O))) = g
	*I(p.Add(a, v(u(d))+4)) = x
	*I(p.Add(a, u(w))) = x
	aD = 12
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aF = aE + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aF))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 75
	*I(p.Add(a, v(u(c))+1160)) = 501370
	bc = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = bc
	Q = l0 + 44
	D = 0
	aG = Fn53750(m, c+1152, Q, 2, D, D, c+8, c+16, D)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 184, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(t+i(u(R)>>2)&1073741820)), 72, 8)))
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	if v(l1) <= v(l<<(uint(af)%64)|l&ag<<(uint(ah)%64)|(l&ai<<(uint(aj)%64)|l&ak<<(uint(al)%64))|(j(v(l)>>(uint(al)%64))&ak|j(v(l)>>(uint(aj)%64))&ai|(j(v(l)>>(uint(ah)%64))&ag|j(v(l)>>(uint(af)%64))))) {
		goto g
	}
	Fn57561(m, c+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	a6 = Fn53157(m, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	m.G0 = c + 1168
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = Fn53157(m, c+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto h
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
h:
	return
g:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 54, 1))))
	E = 8
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 55, 1))))
	S = aJ<<(uint(E)%32) | aK
	A = *I(p.Add(a, v(u(t))+50))
	T = 24
	V = 65280
	F = A<<(uint(T)%32) | A&V<<(uint(E)%32) | (i(u(A)>>(uint(E)%32))&V | i(u(A)>>(uint(T)%32)))
	if F == -1 {
		goto d
	}
	if 37 < u(S) {
		goto d
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
d:
	if 37 < u((R+-1)&(t+50)) {
		goto i
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
i:
	Fn57561(m, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	W = F
	X = S
j:
	e = c + 16
	G = 1
	q = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = n
	Y = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(G)
	*I(p.Add(a, v(u(e))+1084)) = q
	*J(p.Add(a, v(u(e))+1076)) = n
	Z = c + 580
	*I(p.Add(a, v(u(e))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = q
	*I(p.Add(a, u(Y))) = Z
	aO = 556
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	aQ = aP + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(aQ))
	*J(p.Add(a, u(e))) = n
	aa = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = n
	*I(p.Add(a, v(u(e))+540)) = q
	*J(p.Add(a, v(u(e))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = q
	ab = c + 36
	*I(p.Add(a, v(u(e))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	aR = 12
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	aT = aS + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(aT))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = n
	*H(p.Add(a, v(u(e))+1088)) = h(q)
	*B(p.Add(a, v(u(e))+1090)) = b(q)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*I(p.Add(a, v(u(c))+1156)) = W
	aU = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+1152)) = aU
	*I(p.Add(a, v(u(c))+1164)) = 127
	*I(p.Add(a, v(u(c))+1160)) = 501171
	bd = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = bd
	K = 0
	aV = Fn53750(m, c+1152, Q, 2, K, K, c, c+16, K)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 184, 4)))
	r = aX + X
	o = *J(p.Add(a, base.MemoryEA(m, v(u(r+-26)), 0, 8)))
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	if v(l1) <= v(o<<(uint(am)%64)|o&an<<(uint(ao)%64)|(o&ap<<(uint(aq)%64)|o&ar<<(uint(as)%64))|(j(v(o)>>(uint(as)%64))&ar|j(v(o)>>(uint(aq)%64))&ap|(j(v(o)>>(uint(ao)%64))&an|j(v(o)>>(uint(am)%64))))) {
		goto k
	}
	Fn57561(m, c+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
k:
	Fn58964(m, r+-34)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 10, 1))))
	L = 8
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	ac = a0<<(uint(L)%32) | a1
	C = *I(p.Add(a, v(u(r))+6))
	ad = 24
	ae = 65280
	N = C<<(uint(ad)%32) | C&ae<<(uint(L)%32) | (i(u(C)>>(uint(L)%32))&ae | i(u(C)>>(uint(ad)%32)))
	if N == -1 {
		goto e
	}
	if 37 < u(ac) {
		goto e
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
e:
	a3 = *I(p.Add(a, k[87]))
	if 37 < u((a3+-1)&(r+6)) {
		goto l
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
l:
	Fn57561(m, c+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if N != -1 {
		W = N
		X = ac
		goto j
	}
	goto b
	goto b
}
func Fn59261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, aN, c, A, C, aO, aP, U, aQ, q, aR, aS, k, aT, e, aU i
	var V, aV, aW, aX, W, X, f, Y, aY, Z, aZ, a0, aa, a1, a2, ab i
	var ac, ad, D, ae, E, F, G, t, a3, af, ag, ah, w, J, K, x i
	var a4, ai, aj, L, a5, l, n, a6, a7, ak, a8, a9, al, am, ba, bb i
	var bc, g, bd, an, ao, N, r, d, O, P, ap, be, aq, ar, as, Q i
	var at, au, av, aw, ax, ay, az, bf, aA, aB, bg, aC, aD, aE, R, aF i
	var aG, aH, aI, aJ, aK, bh, bi, bj, bk, s, h, y, bl, bm, bn, aL i
	var bo, bp, bq, aM, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, T, bF, o, bG, bH i
	var bI, bJ j
	_, _, _ = a1, bD, bG
	z = 0
	aN = m.G0
	c = aN - 544
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4))) = z
	A = c + 228
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))) = b(z)
	*I(p.Add(a, v(u(A))+4)) = 40
	*I(p.Add(a, u(A))) = c + 237
	C = 0
	*I(p.Add(a, v(u(c))+280)) = C
	aO = *I(p.Add(a, v(u(c))+228))
	*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))) = b(C)
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C < aP {
		o = z
		goto c
	}
	U = 112
	base.MemoryFill(m, c+U, i(0), U)
	base.MemoryFill(m, c, i(0), i(112))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = Fn60464(m, 0, 207467, aQ, 1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, u(l2)))
	if aS <= 0 {
		goto m
	}
	l = c + 112
	n = c
d:
	Fn60451(m, l, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn60451(m, n, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = 0
	a8 = *I(p.Add(a, u(l2)))
	if ak < a8 {
		goto g
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))))
	if a9 != 0 {
		goto n
	}
	*I(p.Add(a, u(l2))) = 1
g:
	Fn60451(m, q, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = ak
c:
	bG = Fn59114(m, c+228)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	m.G0 = c + 544
	return o
o:
	T = 0
	bF = *I(p.Add(a, u(l2)))
	if T < bF {
		o = T
		goto c
	}
	*I(p.Add(a, u(l2))) = 7
	o = T
	goto c
a:
	bC = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = Fn59114(m, c+228)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto f
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
f:
	return 0
m:
	k = Fn60466(m, q, 156727, c+112, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = Fn60466(m, k, l1, c, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if l2 == 0 {
		goto p
	}
	V = 0
	aV = *I(p.Add(a, u(l2)))
	if V < aV {
		f = V
		goto h
	}
	if e != 0 {
		goto q
	}
	X = 1
r:
	*I(p.Add(a, u(l2))) = X
p:
	f = 0
h:
	Y = *I(p.Add(a, u(l2)))
	aY = *I(p.Add(a, v(u(c))+224))
	if u(aY) < 256 {
		goto s
	}
	Z = 0
	*I(p.Add(a, v(u(c))+224)) = Z
	if Z < Y {
		l = k
		n = e
		goto d
	}
	*I(p.Add(a, u(l2))) = 15
	l = k
	n = e
	goto d
q:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	W = Fn60492(m, aW+20, aX, c+224)
	a = m.M
	if W != 0 {
		f = W
		goto h
	}
	X = 17
	goto r
s:
	if f == 0 {
		l = k
		n = e
		goto d
	}
	if 0 < Y {
		l = k
		n = e
		goto d
	}
	if e != 0 {
		goto t
	}
	*I(p.Add(a, u(l2))) = 1
	aa = 0
u:
	a1 = Fn59301(m, c+228, aa, -1, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if ab == 46 {
		E = f
		goto i
	}
	ac = ab
	ad = f
v:
	if ac&65535 != 0 {
		goto w
	}
	L = 0
j:
	a5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+288+L)), 0, 1))) = b(a5)
	l = k
	n = e
	goto d
t:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	aa = a0
	goto u
i:
	F = 0
	G = E + 2
x:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if 127 < u(t) {
		goto y
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>3)&8188)), 11477312, 4)))
	if i(u(a3)>>(uint(t)%32))&1 != 0 {
		af = t
		goto z
	}
y:
	af = 0
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+284+F)), 0, 1))) = b(af)
	ag = F + 1
	if ag != 4 {
		F = ag
		G = G + 2
		goto x
	}
	ah = 1
	w = (E - f) >> (uint(ah) % 32)
	if w < ah {
		L = w
		goto j
	}
	J = f
	K = 0
A:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	if 127 < u(x) {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>3)&8188)), 11477312, 4)))
	if i(u(a4)>>(uint(x)%32))&1 != 0 {
		ai = x
		goto C
	}
B:
	ai = 0
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+288+K)), 0, 1))) = b(ai)
	aj = K + 1
	if w != aj {
		J = J + 2
		K = aj
		goto A
	}
	L = w
	goto j
D:
	E = D
	goto i
w:
	D = ad + 2
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if ae != 46 {
		ac = ae
		ad = D
		goto v
	}
	goto D
E:
	g = Fn60392(m, 208)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	an = 383717
	ao = i(*S(p.Add(a, base.MemoryEA(m, 383717, 0, 1))))
	N = ao & 255
	if N != 0 {
		goto F
	}
	h = l1
b:
	y = Fn59490(m, g, am, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto G
	}
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 200, 1))) = b(base.B2i32(h != aL))
	bo = *I(p.Add(a, u(l2)))
	if aL < bo {
		goto k
	}
	if q != 0 {
		goto H
	}
	*I(p.Add(a, u(l2))) = 1
	aM = 0
I:
	br = *I(p.Add(a, v(u(c))+228))
	Fn59360(m, aM, y+8, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn59360(m, br, y+4, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l0))+32))
	Fn59360(m, bu, y+12, l2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
k:
	Fn60451(m, q, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	bx = *I(p.Add(a, u(l2)))
	if bx < 1 {
		goto l
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	m.T0[bz].(func(*base.Module, i))(m, g)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	o = 0
	goto c
n:
	al = 0
	am = Fn60035(m, 207467, c+284, c+288, al, al, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, u(l2)))
	if bb < 1 {
		goto E
	}
	goto g
F:
	r = 0
	d = Fn9469(m, l1, ao)
	a = m.M
	if d == r {
		s = r
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, 383717, 1, 1))))
	if O != 0 {
		goto J
	}
	h = d
	goto b
e:
	h = s
	goto b
J:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if P == 0 {
		s = r
		goto e
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, 383717, 2, 1))))
	if ap != 0 {
		goto K
	}
	be = i(*B(p.Add(a, u(d))))
	aq = 8
	ar = be<<(uint(aq)%32) | P
	as = N<<(uint(aq)%32) | O
	if ar != as {
		goto L
	}
	h = d
	goto b
K:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if az == 0 {
		s = r
		goto e
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, 383717, 3, 1))))
	if bf != 0 {
		goto M
	}
	aA = 8
	aB = 16
	bg = i(*B(p.Add(a, u(d))))
	aC = 24
	aD = az<<(uint(aA)%32) | P<<(uint(aB)%32) | bg<<(uint(aC)%32)
	aE = O<<(uint(aB)%32) | N<<(uint(aC)%32) | ap<<(uint(aA)%32)
	if aD != aE {
		goto N
	}
	h = d
	goto b
L:
	Q = d
	at = ar
O:
	au = Q + 1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+2)), 0, 1))))
	aw = av & 255
	if aw == 0 {
		goto P
	}
	ax = at<<8&65280 | aw
	if ax != as {
		Q = au
		at = ax
		goto O
	}
P:
	if av&255 != 0 {
		goto Q
	}
	ay = 0
R:
	h = ay
	goto b
Q:
	ay = au
	goto R
M:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if bh == 0 {
		s = r
		goto e
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, 383717, 4, 1))))
	if bi != 0 {
		goto S
	}
	bj = Fn9490(m, d, an)
	a = m.M
	h = bj
	goto b
N:
	R = d
	aF = aD
T:
	aG = R + 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+3)), 0, 1))))
	aI = aH & 255
	if aI == 0 {
		goto U
	}
	aJ = (aF | aI) << 8
	if aJ != aE {
		R = aG
		aF = aJ
		goto T
	}
U:
	if aH&255 != 0 {
		goto V
	}
	aK = 0
W:
	h = aK
	goto b
V:
	aK = aG
	goto W
S:
	bk = Fn9491(m, d, an)
	a = m.M
	s = bk
	goto e
G:
	bm = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
H:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	aM = bq
	goto I
l:
	if g != 0 {
		o = g
		goto c
	}
	Fn60048(m, am)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto o
	goto f
}
func Fn59896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, r, W, X, Y, e, f, s, d, c, t, b, Z, aa, w, ab i
	var ac, ad, g, l, ae, n, x, y, z, A, C, o, k, D, E, F i
	var G, J, K, L, af, N, ag, ah, q, O, P, Q, R, ai, S, aj i
	var ak, h, T, U i
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	if 55295 < u(l0) {
		goto i
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	e = V<<2 + l0&31
a:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e<<1)), 11302144, 2))))
	if f&8 != 0 {
		goto j
	}
	if f&3 != 1 {
		h = l0
		goto d
	}
	h = l0 + base.I32_extend16_s(f)>>7
d:
	if h == l0 {
		goto k
	}
	T = 0
l:
	return h ^ T
i:
	if 65535 < u(l0) {
		goto m
	}
	if u(l0) < 56320 {
		goto n
	}
	r = 0
o:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+i(u(l0)>>4)&268435454)), 11302144, 2))))
	e = W<<2 + l0&31
	goto a
m:
	if u(l0) <= 1114111 {
		goto p
	}
	e = 3596
	goto a
n:
	r = 640
	goto o
p:
	if !(u(l0) <= 919551) {
		e = 13368
		goto a
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+X<<1)), 11302144, 2))))
	e = Y<<2 + l0&31
	goto a
f:
	return U
q:
	U = 0
	goto f
j:
	s = i(u(f)>>3) & 8190
	d = s + 11298050
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 11298048, 2))))
	if c&16384 == 0 {
		goto r
	}
	if l0 != 105 {
		goto s
	}
	if l4 == 2 {
		U = 304
		goto f
	}
s:
	if l0 != 775 {
		goto e
	}
	if l4 != 3 {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	t = 255
t:
	b = m.T0[l1].(func(*base.Module, i, i) i)(m, l2, base.I32_extend8_s(t))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto u
	}
	if b < 0 {
		goto e
	}
	if 55295 < u(b) {
		goto v
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&268435454)), 11302144, 2))))
	g = aa<<2 + b&31
c:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(g<<1)), 11302144, 2))))
	if l&8 != 0 {
		goto w
	}
	n = l & 96
x:
	if n == 96 {
		t = 0
		goto t
	}
	if n == 32 {
		goto q
	}
e:
	if l0 != 1415 {
		goto b
	}
	if l5 != 0 {
		goto y
	}
	x = 11328894
z:
	if l5 != 0 {
		goto A
	}
	y = 11328906
B:
	if l4 == 6 {
		goto C
	}
	z = y
D:
	*I(p.Add(a, u(l3))) = z
	return 2
b:
	K = 3
	if f&K != 1 {
		goto g
	}
	if c&16 == 0 {
		goto g
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&15)), 11296144, 1))))
	if c&256 != 0 {
		goto E
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+L<<1)), 0, 2))))
	q = af
F:
	if c&1024 != 0 {
		goto G
	}
	O = q
H:
	return O + l0
r:
	if c&128 == 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&127)), 11296144, 1))))
	C = 2
	if c&256 != 0 {
		goto I
	}
	o = d + A<<1
J:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	D = i(u(k) >> 8)
	if l5 != 0 {
		goto K
	}
	E = i(u(k) >> 12)
L:
	F = E & 15
	if F == 0 {
		goto b
	}
	G = 15
	if l5 != 0 {
		goto M
	}
	J = D & G
N:
	*I(p.Add(a, u(l3))) = o + k&G<<1 + i(u(k)>>3)&30 + J<<1 + 2
	return F
u:
	return 0
v:
	if 65535 < u(b) {
		goto O
	}
	if u(b) < 56320 {
		goto P
	}
	w = 0
Q:
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+i(u(b)>>4)&268435454)), 11302144, 2))))
	g = ab<<2 + b&31
	goto c
O:
	if u(b) <= 1114111 {
		goto R
	}
	g = 3596
	goto c
P:
	w = 640
	goto Q
R:
	if !(u(b) <= 919551) {
		g = 13368
		goto c
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>10)&4194302)), 11306304, 2))))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&126+ac<<1)), 11302144, 2))))
	g = ad<<2 + b&31
	goto c
w:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>3)&8190)), 11298048, 2))))
	n = i(u(ae)>>7) & 96
	goto x
y:
	x = 11328888
	goto z
A:
	y = 11328900
	goto B
C:
	z = x
	goto D
I:
	o = d + A<<(uint(C)%32) + C
	goto J
K:
	E = D
	goto L
M:
	J = 0
	goto N
g:
	if l5 != 0 {
		goto S
	}
	if c&8 != 0 {
		P = K
		goto h
	}
S:
	if c&4 != 0 {
		P = 2
		goto h
	}
	return l0 ^ -1
E:
	N = d + L<<2
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 2))))
	q = ag<<16 | ah
	goto F
G:
	O = 0 - q
	goto H
h:
	Q = -1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(Q<<(uint(P)%32))^j(Q))&c)), 11296144, 1))))
	if c&256 == 0 {
		ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+R<<1)), 0, 2))))
		h = ai
		goto d
	}
	S = d + R<<2
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 2))))
	h = aj<<16 | ak
	goto d
k:
	T = -1
	goto l
}
func Fn60943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var aw u
	a := m.M
	var ax, g, ay, az, aA, aB, L, aC, N, O, P, Q, c, o, R, q i
	var r, aD, aE, aF, s, T, d, aG, V, W, aH, aI, aJ, aK, X, Y i
	var t, Z, aL, aa, aM, w, aN, ab, aO, aP, aQ, x, y, ac, h, aR i
	var z, aS, A, aT, ad, C, aU, aV, ae, af, aW, ag, ah, D, ai, aX i
	var aY, aZ, a0, a1, a2, a3, aj, a4, k, a5, a6, a7, ak, a8, a9, al i
	var ba, am, bb, bc, bd, be, bf, bg, an, bh, E, bi, bj, bk, F, ao i
	var bl, ap, bm, e, bn, bo, bp, l, f, bq, aq, G, ar, H, br, bs i
	var as, K, at, n, bt, bu, bv, bw, au, av, bx, by, bz, bA j
	_, _, _ = aB, a8, bs
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 602, 1))))
	if ay == 1 {
		az = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 732, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
		aB = Fn9559(m, az+aA*36, 0)
		a = m.M
	}
	L = l1 + 58
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
	N = l2
	O = aC
i:
	P = O & 255
	Q = P + 57
	c = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 544, 4)))
	q = R + 4
	r = *I(p.Add(a, v(u(l1))+52))
	aD = i(*B(p.Add(a, v(u(l1))+4)))
	if aD&1 != 0 {
		goto j
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 88, 4)))
	s = Q
	T = aF*r + q
k:
	d = l1 + s
	if N&1 == 0 {
		goto l
	}
	aG = *I(p.Add(a, v(u(o))+412))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	W = aG + V*68
	*I(p.Add(a, v(u(l1))+36)) = W
	aH = *I(p.Add(a, v(u(o))+124))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(aH+V<<3)), 0, 8)))
	*J(p.Add(a, v(u(l1))+24)) = as
	aI = Fn61151(m, c, W, l1+57, r, 9, as)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = i(*B(p.Add(a, v(u(l1))+56)))
	x = base.B2i32(aK == 0)
	y = aI
e:
	if y != 0 {
		goto b
	}
	ac = 0
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4)))
	if x == 0 {
		A = ac
		goto f
	}
	aR = *I(p.Add(a, v(u(c))+168))
	z = h - q
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(aR+z)), 0, 1))))
	if 0 <= aS {
		A = z
		goto f
	}
	ad = 1
	C = z
n:
	aU = i(*B(p.Add(a, v(u(l1))+56)))
	if aU != 0 {
		k = h
		goto o
	}
	aV = *I(p.Add(a, v(u(l1))+52))
	ae = aV + -1
	af = h - R + -5
	aW = *I(p.Add(a, v(u(c))+168))
	ag = 1
	ah = aW + ag
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	aX = i(*B(p.Add(a, v(u(l1))+4)))
	if aX&ag != 0 {
		goto p
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i, i) i)(m, D, ah, af, L, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = aZ
q:
	if aj != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(c))+308))
	k = a4
o:
	if u(T) < u(k) {
		goto b
	}
	if k == 0 {
		goto r
	}
	a5 = *I(p.Add(a, v(u(c))+168))
	base.MemoryCopy(m, d, a5, k)
r:
	if s != 57 {
		goto s
	}
	a6 = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(l1))+52)) = a6 - q
s:
	if ad == 0 {
		goto g
	}
	*B(p.Add(a, v(u(l1))+56)) = b(C)
	au = *J(p.Add(a, v(u(c))+224))
	*J(p.Add(a, v(u(l1))+24)) = au
	a7 = *I(p.Add(a, u(c)))
	ak = a7 + 344
	*I(p.Add(a, v(u(l1))+36)) = ak
	a8 = Fn61168(m, c, ak, au)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+308))
	if al == 0 {
		goto g
	}
	ba = *I(p.Add(a, v(u(c))+168))
	base.MemoryCopy(m, d+C, ba, al)
g:
	av = *J(p.Add(a, v(u(c))+224))
	*J(p.Add(a, v(u(l1))+8)) = av
	am = 0
	bb = *I(p.Add(a, v(u(l1))+4))
	if bb&3 != 2 {
		e = am
		goto c
	}
	bc = *I(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 24, 8))) = av
	e = am
c:
	bn = i(*B(p.Add(a, v(u(g))+602)))
	if bn != 1 {
		goto d
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 732, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	l = bo + bp*36
t:
	aw++
	if aw&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aq = 0
	G = f & 2147483647
	if G == 1 {
		goto u
	}
	ar = f + -1
v:
	if G == 2147483647 {
		goto w
	}
	H = ar
x:
	br = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(f), base.Ui32(H)))
	if f != br {
		goto t
	}
	if H != 0 {
		goto d
	}
	if bq != 0 {
		goto y
	}
	if -1 < f {
		goto d
	}
y:
	bs = Fn9368(m, l, G)
	a = m.M
d:
	return e
j:
	s = r + Q
	T = 1112
	goto k
l:
	X = 8
	Y = *I(p.Add(a, v(u(l1))+32))
	if Y == 0 {
		w = X
		goto h
	}
	t = Y
	K = 0
z:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(at) < v(K) {
		goto A
	}
	n = at
B:
	Z = *I(p.Add(a, u(t)))
	if Z != 0 {
		t = Z
		K = n
		goto z
	}
	bt = *J(p.Add(a, v(u(l1))+8))
	if v(n) <= v(bt) {
		w = X
		goto h
	}
	if P != 0 {
		aa = 0
		goto C
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aa = aL + 1
C:
	Fn61159(m, c, d+4+aa, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = 12
h:
	aN = *I(p.Add(a, v(u(l1))+36))
	bu = *J(p.Add(a, v(u(l1))+24))
	ab = Fn61151(m, c, aN, d, 2224, w, bu)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = i(*B(p.Add(a, v(u(l1))+56)))
	if aP != 0 {
		x = 0
		y = ab
		goto e
	}
	aQ = i(*B(p.Add(a, v(u(l1))+4)))
	x = aQ & 1
	y = ab
	goto e
a:
	return 0
A:
	n = K
	goto B
b:
	an = *I(p.Add(a, v(u(l1))+4))
	bh = i(*B(p.Add(a, v(u(l1))+56)))
	if bh == 0 {
		goto D
	}
	if an&1 != 0 {
		goto E
	}
D:
	*J(p.Add(a, v(u(l1))+8)) = -1
	E = 0
	if an&2 == E {
		e = E
		goto c
	}
	bi = *I(p.Add(a, u(l1)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	if bj != 0 {
		e = E
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4))) = 3
	e = 1
	goto c
F:
	bd = *I(p.Add(a, v(u(l1))+36))
	be = *I(p.Add(a, v(u(c))+168))
	bx = *J(p.Add(a, v(u(l1))+24))
	bf = Fn61167(m, c, bd, be, h, 8, bx)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		ac = A
		goto m
	}
	goto b
f:
	bv = *J(p.Add(a, v(u(c))+224))
	aT = *I(p.Add(a, v(u(c))+4))
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 40, 8)))
	if v(bw) <= v(bv) {
		goto F
	}
	ad = 0
	C = A
	goto n
p:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i, i, i, i) i)(m, D, ah, af, L, ae, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = a2
	goto q
E:
	by = *J(p.Add(a, v(u(l1))+24))
	Fn61159(m, c, d+4, by)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bz = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(l1))+8)) = bz
	F = 0
	*B(p.Add(a, v(u(l1))+56)) = b(F)
	ao = *I(p.Add(a, u(c)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 412, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	*I(p.Add(a, v(u(l1))+36)) = bl + ap*68
	bm = *I(p.Add(a, v(u(ao))+124))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(bm+ap<<3)), 0, 8)))
	*J(p.Add(a, v(u(l1))+24)) = bA
	N = F
	O = F
	goto i
u:
	ar = aq
	goto v
w:
	H = aq
	goto x
}
func Fn60996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bq, f, g, t, an, br, bs, bt, bu, bv, bw, bx, by, bz, bA, T i
	var ao, bB, ap, F, aq, bC, bD, bE, bF, bG, ar, G, bH, bI, bJ, bK i
	var V, bL, w, K, as, bM, at, r, au, bN, bO, av, aw, bP, L, ax i
	var bQ, ay, az, bR, aA, W, aB, c, bS, bT, aC, bU, X, bV, N, aD i
	var Y, aE, bW, Z, aF, aa, bX, bY, bZ, O, b0, ab, b1, b2, ac, b3 i
	var x, P, aG, b4, aH, s, aI, b5, b6, aJ, aK, b7, Q, aL, b8, aM i
	var aN, b9, aO, ad, aP, d, ca, aQ, cb, ae, cc, R, aR, af, aS, cd i
	var ag, aT, ah, ce, cf, cg, ch, ci, cj, ck, cl, cm, y, q, cn, co i
	var e, ai, cp, cq, aU, cr, cs, ct, cu, cv, cw, aV, cx, cy, cz, aW i
	var aX, z, aj, ak, cA, cB, cC, aY, cD, cE, cF, cG, cH, cI, cJ, cK i
	var cL, cM, cN, cO, cP, aZ, cQ, cR, cS, cT, cU, cV, a0, a1, cW, cX i
	var cY, A i
	var cZ, c0, c1, n, a2, a3, a4, a5, a6, a7, a8, c2, c3, c4, c5, c6 j
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm j
	var dn, do, dp, dq, dr, ds, k, dt, C, D, a9, ba, bb, al, bc, bd j
	var o, be, bf, bg, bh, bi, bj, bk, du, dv, dw, dx, dy, dz, dA, dB j
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR j
	var dS, dT, dU, l, dV, S, E, bl, bm, bn, am, bo, bp, dW, dX, dY j
	_ = bE
	bq = m.G0
	f = bq - 96
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 1048, 4)))
	if br == 0 {
		goto l
	}
	bs = *I(p.Add(a, v(u(l0))+956))
	bt = Fn55796(m, bs, an+8, l1, 2224, 65, f+88)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 18524, 4)))
	switch bv {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
h:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	ar = bG<<3 + l0 + 600
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(ar))) = c0 + 1
	if bt != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+952))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 6, 2))))
	if bH&1 == 0 {
		goto d
	}
	c1 = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, v(u(g))+8)) = c1 + 1
	bI = *I(p.Add(a, v(u(g))+48))
	bJ = i(*B(p.Add(a, v(u(G))+6)))
	if bJ&40 != 0 {
		goto o
	}
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 14, 2))))
	aA = bK
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 544, 4)))
	c = l1 + aA - (0 + aB)
	switch aB + -2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	default:
		k = 0
	}
b:
	bS = i(*B(p.Add(a, v(u(W))+528)))
	if bS&5 != 0 {
		C = k
		goto x
	}
	dt = j(*U(p.Add(a, v(u(W))+272)))
	C = k * dt
x:
	bT = *I(p.Add(a, v(u(g))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 224, 8))) = C
	aC = f + 64
	bU = m.G0
	X = bU - 16
	m.G0 = X
	if -1 < C {
		D = C
		N = aC
		goto y
	}
	bV = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(bV)
	D = 0 - C
	N = f + 65
y:
	aD = Fn65655(m, X+15, D)
	a = m.M
	Y = N + aD
	if aD&1 != 0 {
		goto z
	}
	Z = Y
	bb = D
A:
	if u(Z) <= u(N) {
		goto B
	}
	aF = Z
	al = bb
C:
	aa = aF + -2
	bc = 100
	bd = base.I64_div_u_s(al, bc)
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(al-bd*bc)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))) = h(bX)
	if u(N) < u(aa) {
		aF = aa
		al = bd
		goto C
	}
B:
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(bY)
	m.G0 = X + 16
	bZ = *I(p.Add(a, v(u(g))+60))
	O = bZ + 8
	b0 = *I(p.Add(a, v(u(g))+48))
	ab = *I(p.Add(a, v(u(l0))+952))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 6, 1))))
	if b1&40 != 0 {
		goto D
	}
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 14, 2))))
	aO = b2
E:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 544, 4)))
	d = O + aO - (0 + aP)
	switch aP + -2 {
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
		l = 0
	}
c:
	ca = i(*B(p.Add(a, v(u(ad))+528)))
	if ca&5 != 0 {
		S = l
		goto M
	}
	dV = j(*U(p.Add(a, v(u(ad))+272)))
	S = l * dV
M:
	aQ = f + 32
	cb = m.G0
	ae = cb - 16
	m.G0 = ae
	if -1 < S {
		E = S
		R = aQ
		goto N
	}
	cc = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(cc)
	E = 0 - S
	R = f + 33
N:
	aR = Fn65655(m, ae+15, E)
	a = m.M
	af = R + aR
	if aR&1 != 0 {
		goto O
	}
	ag = af
	bn = E
P:
	if u(ag) <= u(R) {
		goto Q
	}
	aT = ag
	am = bn
R:
	ah = aT + -2
	bo = 100
	bp = base.I64_div_u_s(am, bo)
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(am-bp*bo)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))) = h(ce)
	if u(R) < u(ah) {
		aT = ah
		am = bp
		goto R
	}
Q:
	cf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(cf)
	m.G0 = ae + 16
	*I(p.Add(a, v(u(f))+20)) = f + 32
	*I(p.Add(a, v(u(f))+16)) = f + 64
	Fn60823(m, t, 171551, f+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, v(u(t))+168))
	*I(p.Add(a, v(u(t))+168)) = ch | 1048576
	ci = *I(p.Add(a, v(u(g))+52))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 171, 1))))
	if cj&16 == 0 {
		goto S
	}
	ck = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	cl = *I(p.Add(a, v(u(l0))+956))
	Fn61017(m, ck, cl, l1, 2224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
S:
	y = *I(p.Add(a, v(u(l0))+960))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 168, 4)))
	if cn&36864 != 32768 {
		goto T
	}
	Fn60820(m, q, 238574, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	A = 1
e:
	m.G0 = f + 96
	return A
d:
	cW = *I(p.Add(a, v(u(g))+60))
	cX = Fn61000(m, l0, cW, l1, -1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	A = cX
	goto e
m:
	bC = *I(p.Add(a, v(u(l0))+956))
	bD = *I(p.Add(a, v(u(g))+60))
	bE = Fn55796(m, bC, bD+8, l1, 2224, 65537, f+88)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
l:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 18524, 4)))
	if bA != 2 {
		goto d
	}
	T = *I(p.Add(a, v(u(l0))+956))
	ao = Fn61008(m, T, l1)
	a = m.M
	if ao == T {
		goto U
	}
	bB = base.I32_div_s(ao-T, i(28))
	ap = bB
	F = l0 + 744
V:
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(F))) = cZ + 1
	aq = ap + -1
	if aq != 0 {
		ap = aq
		F = F + 8
		goto V
	}
U:
	goto d
a:
	return 0
n:
	bw = *I(p.Add(a, v(u(l0))+956))
	bx = *I(p.Add(a, v(u(g))+60))
	by = Fn60980(m, bw, l0+744, bx+8, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4))) = by
	goto h
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 1))))
	if bL != 0 {
		goto W
	}
	ay = V
	az = l1
X:
	bR = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 2))))
	aA = az - l1 + bR
	goto p
W:
	w = V
	K = l1
Y:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+14)), 0, 2))))
	if as&16 != 0 {
		goto Z
	}
	r = K
aa:
	if as&41 == 0 {
		goto ab
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if au == 255 {
		goto ac
	}
	av = au
	aw = 1
ad:
	L = r + aw + av
i:
	ax = w + 28
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+48)), 0, 1))))
	if bQ != 0 {
		w = ax
		K = L
		goto Y
	}
	ay = ax
	az = L
	goto X
Z:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	at = K + 1
	if bM == 0 {
		L = at
		goto i
	}
	r = at
	goto aa
ab:
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 2))))
	L = r + bP
	goto i
ac:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	av = bN<<8 | bO
	aw = 3
	goto ad
q:
	dr = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	ds = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	k = dr<<8 | ds
	goto b
r:
	do = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	dp = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	dq = j(*B(p.Add(a, u(c))))
	k = do<<8 | dp | dq<<16
	goto b
s:
	dk = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	dl = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	dm = j(*B(p.Add(a, v(u(c))+1)))
	dn = j(*B(p.Add(a, u(c))))
	k = dk<<8 | dl | dm<<16 | dn<<24
	goto b
t:
	df = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	dg = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	dh = j(*B(p.Add(a, v(u(c))+2)))
	di = j(*B(p.Add(a, v(u(c))+1)))
	dj = j(*B(p.Add(a, u(c))))
	k = df<<8 | dg | dh<<16 | di<<24 | dj<<32
	goto b
u:
	c9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	da = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	db = j(*B(p.Add(a, v(u(c))+3)))
	dc = j(*B(p.Add(a, v(u(c))+2)))
	dd = j(*B(p.Add(a, v(u(c))+1)))
	de = j(*B(p.Add(a, u(c))))
	k = c9<<8 | da | db<<16 | dc<<24 | dd<<32 | de<<40
	goto b
v:
	c2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	c3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	c4 = j(*B(p.Add(a, v(u(c))+4)))
	c5 = j(*B(p.Add(a, v(u(c))+3)))
	c6 = j(*B(p.Add(a, v(u(c))+2)))
	c7 = j(*B(p.Add(a, v(u(c))+1)))
	c8 = j(*B(p.Add(a, u(c))))
	k = c2<<8 | c3 | c4<<16 | c5<<24 | c6<<32 | c7<<40 | c8<<48
	goto b
w:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	k = n<<(uint(a2)%64) | n&a3<<(uint(a4)%64) | (n&a5<<(uint(a6)%64) | n&a7<<(uint(a8)%64)) | (j(v(n)>>(uint(a8)%64))&a7 | j(v(n)>>(uint(a6)%64))&a5 | (j(v(n)>>(uint(a4)%64))&a3 | j(v(n)>>(uint(a2)%64))))
	goto b
z:
	aE = Y + -1
	a9 = 10
	ba = base.I64_div_u_s(D, a9)
	bW = base.I32_wrap_i64(D-ba*a9) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(bW)
	Z = aE
	bb = ba
	goto A
D:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 1))))
	if b3 != 0 {
		goto ae
	}
	aM = ac
	aN = O
af:
	b9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 2))))
	aO = aN - O + b9
	goto E
ae:
	x = ac
	P = O
ag:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+14)), 0, 2))))
	if aG&16 != 0 {
		goto ah
	}
	s = P
ai:
	if aG&41 == 0 {
		goto aj
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aI == 255 {
		goto ak
	}
	aJ = aI
	aK = 1
al:
	Q = s + aK + aJ
j:
	aL = x + 28
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+48)), 0, 1))))
	if b8 != 0 {
		x = aL
		P = Q
		goto ag
	}
	aM = aL
	aN = Q
	goto af
ah:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	aH = P + 1
	if b4 == 0 {
		Q = aH
		goto j
	}
	s = aH
	goto ai
aj:
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 2))))
	Q = s + b7
	goto j
ak:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	aJ = b5<<8 | b6
	aK = 3
	goto al
F:
	dT = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	dU = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	l = dT<<8 | dU
	goto c
G:
	dQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	dR = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	dS = j(*B(p.Add(a, u(d))))
	l = dQ<<8 | dR | dS<<16
	goto c
H:
	dM = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	dN = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	dO = j(*B(p.Add(a, v(u(d))+1)))
	dP = j(*B(p.Add(a, u(d))))
	l = dM<<8 | dN | dO<<16 | dP<<24
	goto c
I:
	dH = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	dI = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	dJ = j(*B(p.Add(a, v(u(d))+2)))
	dK = j(*B(p.Add(a, v(u(d))+1)))
	dL = j(*B(p.Add(a, u(d))))
	l = dH<<8 | dI | dJ<<16 | dK<<24 | dL<<32
	goto c
J:
	dB = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	dC = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	dD = j(*B(p.Add(a, v(u(d))+3)))
	dE = j(*B(p.Add(a, v(u(d))+2)))
	dF = j(*B(p.Add(a, v(u(d))+1)))
	dG = j(*B(p.Add(a, u(d))))
	l = dB<<8 | dC | dD<<16 | dE<<24 | dF<<32 | dG<<40
	goto c
K:
	du = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	dv = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	dw = j(*B(p.Add(a, v(u(d))+4)))
	dx = j(*B(p.Add(a, v(u(d))+3)))
	dy = j(*B(p.Add(a, v(u(d))+2)))
	dz = j(*B(p.Add(a, v(u(d))+1)))
	dA = j(*B(p.Add(a, u(d))))
	l = du<<8 | dv | dw<<16 | dx<<24 | dy<<32 | dz<<40 | dA<<48
	goto c
L:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	be = 56
	bf = 65280
	bg = 40
	bh = 16711680
	bi = 24
	bj = 4278190080
	bk = 8
	l = o<<(uint(be)%64) | o&bf<<(uint(bg)%64) | (o&bh<<(uint(bi)%64) | o&bj<<(uint(bk)%64)) | (j(v(o)>>(uint(bk)%64))&bj | j(v(o)>>(uint(bi)%64))&bh | (j(v(o)>>(uint(bg)%64))&bf | j(v(o)>>(uint(be)%64))))
	goto c
O:
	aS = af + -1
	bl = 10
	bm = base.I64_div_u_s(E, bl)
	cd = base.I32_wrap_i64(E-bm*bl) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(cd)
	ag = aS
	bn = bm
	goto P
T:
	e = *I(p.Add(a, v(u(y))+48))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 528, 1))))
	if cp&4 == 0 {
		goto am
	}
	Fn60820(m, q, 1558447, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	A = 1
	goto e
am:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 292, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 500, 4)))
	*I(p.Add(a, v(u(e))+292)) = cr
	cs = *I(p.Add(a, v(u(y))+32))
	if cs == 0 {
		goto f
	}
	ct = *I(p.Add(a, v(u(ai))+324))
	cu = *I(p.Add(a, v(u(e))+168))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	dW = *J(p.Add(a, v(u(e))+224))
	cw = *I(p.Add(a, v(u(ai))+492))
	aV = m.T0[cw].(func(*base.Module, i, i, j, i) i)(m, e, cv, dW, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aV == 0 {
		goto k
	}
	if aV == 134 {
		goto k
	}
	Fn60820(m, q, 461973, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
an:
	*I(p.Add(a, v(u(e))+292)) = aU
	A = 1
	goto e
f:
	aZ = 1
	cQ = Fn52085(m, e+368, aZ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		a0 = aZ
		goto ao
	}
	cS = *I(p.Add(a, u(e)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 488, 4)))
	cU = m.T0[cT].(func(*base.Module, i) i)(m, e)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a0 = base.B2i32(cU != 0)
ao:
	*I(p.Add(a, v(u(e))+292)) = aU
	a1 = *I(p.Add(a, v(u(e))+4))
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, u(a1))) = dY + -1
	A = a0
	goto e
k:
	cz = *I(p.Add(a, v(u(y))+32))
	if cz == 0 {
		goto g
	}
	aW = cu + ct
	aX = 0
	z = 1
	aj = aX
	ak = aX
ap:
	cA = *I(p.Add(a, v(u(l0))+1020))
	dX = *J(p.Add(a, v(u(e))+224))
	cB = Fn61062(m, e, z+-1, aW, cA, dX)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aY = *I(p.Add(a, u(e)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 412, 4)))
	cE = *I(p.Add(a, v(u(aY))+124))
	cF = Fn61020(m, e, cD+aj, aW, cB, cE+ak)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto aq
	}
	*I(p.Add(a, u(f))) = z
	Fn60820(m, q, 461927, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto an
g:
	cJ = i(*B(p.Add(a, v(u(l0))+950)))
	if cJ != 1 {
		goto f
	}
	cK = *I(p.Add(a, v(u(l0))+1020))
	cL = *I(p.Add(a, u(e)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 500, 4)))
	cN = m.T0[cM].(func(*base.Module, i, i) i)(m, e, cK)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, v(u(q))+116))
	*I(p.Add(a, v(u(q))+116)) = cP - cN
	goto f
aq:
	cI = *I(p.Add(a, v(u(y))+32))
	if u(z) < u(cI) {
		z = z + 1
		aj = aj + 68
		ak = ak + 8
		goto ap
	}
	goto g
	goto g
}
func Fn61151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var ag, f, ah, D, E, ai, F, k, aj, ak, s, al, G, am, an, g i
	var ao, K, L, ap, c, N, aq, ar, as, at, au, d, O, av, aw, ax i
	var ay, t, az, aA, r, P, aB, aC, aD, w, z, Q, aE, x, aF, aG i
	var aH, R, aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ, aR, aS, aT, aU i
	var aV, T, aW, aX, A, V, e, aY, aZ, a0, C, a1, l i
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh j
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, W, o, bu, bv j
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL j
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, X, q, bW, n, Y, Z j
	var aa, ab, ac, ad, ae, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 j
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn j
	var h, co, af, cp j
	ag = m.G0
	f = ag - 1152
	m.G0 = f
	if l5 != -1 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = -1
	ah = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+496)), 0, 4))) = 120
	if l4&280 != 0 {
		goto l
	}
	D = -1
m:
	l = D
c:
	m.G0 = f + 1152
	return l
k:
	E = -1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	F = i(u(l4^E)>>5) & 1
	k = Fn61133(m, l0, l1, l5, 3, ai, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	s = m.T0[ak].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, k, l2, l3, l4, f+1140, f+16, f+1147)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if s == 32738 {
		l = E
		goto c
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if -1 < G {
		g = 0
		goto n
	}
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 300, 4)))
	g = an
n:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	K = G&255<<8&32512 | ao
	L = k + K + -1
	if s == 0 {
		goto o
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1140, 4)))
	c = ap - g
	switch g + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	default:
		W = -1
	}
w:
	o = W
e:
	N = Fn61151(m, l0, l1, l2, l3, l4, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if N < 1 {
		l = N
		goto c
	}
	if s < 1 {
		goto x
	}
	if l4&272 == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(f))+1140))
	if ar != k+g+2 {
		goto b
	}
y:
	l = 1
	goto c
l:
	D = 1
	goto m
h:
	T = 0
	aW = *I(p.Add(a, v(u(l0))+168))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	A = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 544, 4)))
	e = aW + aX - (T + V)
	switch V + -2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	default:
		h = 0
	}
d:
	aY = i(*B(p.Add(a, v(u(A))+528)))
	if aY&5 != 0 {
		af = h
		goto G
	}
	co = j(*U(p.Add(a, v(u(A))+272)))
	af = h * co
G:
	*J(p.Add(a, v(u(l0))+224)) = af
	*I(p.Add(a, v(u(l0))+196)) = g
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(aZ)
	a0 = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+200)) = a0
	cp = *J(p.Add(a, v(u(l0))+256))
	*J(p.Add(a, v(u(l0))+264)) = cp
	C = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, v(u(l0))+192)) = C + (P - r)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))) = b(base.B2i32(C != r))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1140, 4)))
	*I(p.Add(a, v(u(l0))+188)) = C + (a1 - r)
	l = T
	goto c
g:
	aV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(aV)
	*J(p.Add(a, v(u(l0))+224)) = -1
	l = -1
	goto c
a:
	return 0
b:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	if l5 != bW {
		goto H
	}
	r = k
	P = L
I:
	if l4&272 == 0 {
		goto i
	}
	if s == 0 {
		goto i
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if -1 < aB {
		w = 0
		goto J
	}
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 300, 4)))
	w = aD
J:
	z = *I(p.Add(a, v(u(l0))+168))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1140, 4)))
	aE = i(*B(p.Add(a, v(u(l1))+6)))
	if aE&40 != 0 {
		goto K
	}
	x = i(*H(p.Add(a, v(u(l1))+14)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = x
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, z, Q-x-w, x)
j:
	if l4&16 != 0 {
		goto h
	}
	aQ = *I(p.Add(a, v(u(l1))+32))
	aR = *I(p.Add(a, v(u(l0))+168))
	aS = Fn55796(m, aQ, aR, l2, l3, 1, f+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto h
	}
	aU = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+496)), 0, 4))) = 120
	goto g
o:
	if l4&1 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if l3 != 2224 {
		goto L
	}
	at = i(*H(p.Add(a, v(u(l1))+6)))
	if at&17 == 1 {
		goto b
	}
L:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1140, 4)))
	d = au - g
	switch g + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	default:
		X = -1
	}
T:
	q = X
f:
	O = Fn61151(m, l0, l1, l2, l3, 1, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < O {
		l = O
		goto c
	}
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+496)), 0, 4)))
	if ax != 120 {
		l = -1
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = -1
	goto b
p:
	bt = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	W = bt << 10
	goto w
q:
	br = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bs = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	o = br<<18 | bs<<10
	goto e
r:
	bo = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bp = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bq = j(*B(p.Add(a, u(c))))
	o = bo<<18 | bp<<10 | bq<<26
	goto e
s:
	bk = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bl = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	bm = j(*B(p.Add(a, v(u(c))+1)))
	bn = j(*B(p.Add(a, u(c))))
	o = bk<<18 | bl<<10 | bm<<26 | bn<<34
	goto e
t:
	bf = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	bg = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	bh = j(*B(p.Add(a, v(u(c))+2)))
	bi = j(*B(p.Add(a, v(u(c))+1)))
	bj = j(*B(p.Add(a, u(c))))
	o = bf<<18 | bg<<10 | bh<<26 | bi<<34 | bj<<42
	goto e
u:
	a9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	ba = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	bb = j(*B(p.Add(a, v(u(c))+3)))
	bc = j(*B(p.Add(a, v(u(c))+2)))
	bd = j(*B(p.Add(a, v(u(c))+1)))
	be = j(*B(p.Add(a, u(c))))
	o = a9<<18 | ba<<10 | bb<<26 | bc<<34 | bd<<42 | be<<50
	goto e
v:
	a2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	a3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	a4 = j(*B(p.Add(a, v(u(c))+4)))
	a5 = j(*B(p.Add(a, v(u(c))+3)))
	a6 = j(*B(p.Add(a, v(u(c))+2)))
	a7 = j(*B(p.Add(a, v(u(c))+1)))
	a8 = j(*B(p.Add(a, u(c))))
	o = a2<<18 | a3<<10 | a4<<26 | a5<<34 | a6<<42 | a7<<50 | a8<<58
	goto e
x:
	if l4&8 == 0 {
		goto b
	}
	as = *I(p.Add(a, v(u(f))+1140))
	if u(L) <= u(as) {
		goto y
	}
	goto b
M:
	bV = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	X = bV << 10
	goto T
N:
	bT = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bU = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = bT<<18 | bU<<10
	goto f
O:
	bQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bR = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bS = j(*B(p.Add(a, u(d))))
	q = bQ<<18 | bR<<10 | bS<<26
	goto f
P:
	bM = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bN = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bO = j(*B(p.Add(a, v(u(d))+1)))
	bP = j(*B(p.Add(a, u(d))))
	q = bM<<18 | bN<<10 | bO<<26 | bP<<34
	goto f
Q:
	bH = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bI = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bJ = j(*B(p.Add(a, v(u(d))+2)))
	bK = j(*B(p.Add(a, v(u(d))+1)))
	bL = j(*B(p.Add(a, u(d))))
	q = bH<<18 | bI<<10 | bJ<<26 | bK<<34 | bL<<42
	goto f
R:
	bB = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bC = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bD = j(*B(p.Add(a, v(u(d))+3)))
	bE = j(*B(p.Add(a, v(u(d))+2)))
	bF = j(*B(p.Add(a, v(u(d))+1)))
	bG = j(*B(p.Add(a, u(d))))
	q = bB<<18 | bC<<10 | bD<<26 | bE<<34 | bF<<42 | bG<<50
	goto f
S:
	bu = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bv = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	bw = j(*B(p.Add(a, v(u(d))+4)))
	bx = j(*B(p.Add(a, v(u(d))+3)))
	by = j(*B(p.Add(a, v(u(d))+2)))
	bz = j(*B(p.Add(a, v(u(d))+1)))
	bA = j(*B(p.Add(a, u(d))))
	q = bu<<18 | bv<<10 | bw<<26 | bx<<34 | by<<42 | bz<<50 | bA<<58
	goto f
H:
	ay = *I(p.Add(a, v(u(l0))+164))
	t = Fn61133(m, l0, l1, l5, 3, ay, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1140, 4)))
	*I(p.Add(a, v(u(f))+1140)) = t + (aA - k)
	r = t
	P = t + K + -1
	goto I
i:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	y = m.T0[aN].(func(*base.Module, i, i, i, i) i)(m, l1, g, f+1140, f+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = y
	if y == 0 {
		goto g
	}
	if y == 0 {
		goto h
	}
	aP = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, aP, f+16, y)
	goto h
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1148, 4))) = r + w + 2
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aF)
U:
	aG = *I(p.Add(a, v(u(f))+1148))
	if u(Q) <= u(aG) {
		goto j
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	R = m.T0[aH].(func(*base.Module, i, i, i, i) i)(m, l1, w, f+1148, z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = R
	if R != 0 {
		goto U
	}
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 456, 4)))
	Fn61061(m, 126, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+496)), 0, 4))) = 126
	goto g
z:
	cm = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	cn = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	h = cm<<8 | cn
	goto d
A:
	cj = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	ck = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cl = j(*B(p.Add(a, u(e))))
	h = cj<<8 | ck | cl<<16
	goto d
B:
	cf = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cg = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	ch = j(*B(p.Add(a, v(u(e))+1)))
	ci = j(*B(p.Add(a, u(e))))
	h = cf<<8 | cg | ch<<16 | ci<<24
	goto d
C:
	ca = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	cb = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	cc = j(*B(p.Add(a, v(u(e))+2)))
	cd = j(*B(p.Add(a, v(u(e))+1)))
	ce = j(*B(p.Add(a, u(e))))
	h = ca<<8 | cb | cc<<16 | cd<<24 | ce<<32
	goto d
D:
	b4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	b5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	b6 = j(*B(p.Add(a, v(u(e))+3)))
	b7 = j(*B(p.Add(a, v(u(e))+2)))
	b8 = j(*B(p.Add(a, v(u(e))+1)))
	b9 = j(*B(p.Add(a, u(e))))
	h = b4<<8 | b5 | b6<<16 | b7<<24 | b8<<32 | b9<<40
	goto d
E:
	bX = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	bY = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	bZ = j(*B(p.Add(a, v(u(e))+4)))
	b0 = j(*B(p.Add(a, v(u(e))+3)))
	b1 = j(*B(p.Add(a, v(u(e))+2)))
	b2 = j(*B(p.Add(a, v(u(e))+1)))
	b3 = j(*B(p.Add(a, u(e))))
	h = bX<<8 | bY | bZ<<16 | b0<<24 | b1<<32 | b2<<40 | b3<<48
	goto d
F:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	h = n<<(uint(Y)%64) | n&Z<<(uint(aa)%64) | (n&ab<<(uint(ac)%64) | n&ad<<(uint(ae)%64)) | (j(v(n)>>(uint(ae)%64))&ad | j(v(n)>>(uint(ac)%64))&ab | (j(v(n)>>(uint(aa)%64))&Z | j(v(n)>>(uint(Y)%64))))
	goto d
}
func Fn63169(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var ct, c, P, cu, aB, e, f, d, aC, aD, cv, cw, cx, cy, cz, aE i
	var aF, aG, Q, cA, h, aH, cB, aI, aJ, aK, aL, aM, cC, aN, aO, R i
	var S, cD, cE, T, aP, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aQ, V i
	var cO, j, aR, cP, aS, aT, aU, aV, aW, cQ, aX, aY, W, X, cR, cS i
	var cT, cU, aZ, cV, Y, a0, l, cW, n, cX, cY, a1, a2, a3, cZ, c0 i
	var a4, Z, o, c1, c2, a5, a6, a7, a8, c3, a9, aa, ab, ba, c4, c5 i
	var c6, c7, c8, c9, da, db, bb, ac, bc, q, dc, r, dd, de, bd, be i
	var bf, df, dg, bg, ad, s, dh, di, bh, bi, bj, bk, dj, bl, ae, dk i
	var dl, bm, dm, af, bn, t, dn, w, do, dp, bo, bp, bq, dq, dr, br i
	var ag, x, ds, bs, bt, bu, bv, dt, bw, ah, ai, bx, du, dv, dw, dx i
	var dy, dz, dA, dB, by, aj, bz, y, dC, z, dD, dE, bA, bB, bC, dF i
	var dG, bD, ak, A, dH, bE, bF, bG, bH, dI, bI, al, dJ, dK, bJ, dL i
	var am, bK, B, dM, C, dN, dO, bL, bM, bN, dP, dQ, bO, an, D, dR i
	var dS, bP, bQ, bR, bS, dT, bT, ao, ap, bU, dU, dV, dW, dX, dY, dZ i
	var d0, d1, bV, aq, bW, E, d2, F, d3, d4, bX, bY, bZ, d5, d6, b0 i
	var ar, G, d7, d8, b1, b2, b3, b4, d9, b5, as, ea, eb, b6, ec, at i
	var b7, H, ed, J, ee, ef, b8, b9, ca, eg, eh, cb, au, K, ei, ej i
	var cc, cd, ce, cf, ek, cg, av, aw, ch, el, em, en, eo, ep, eq, er i
	var es, ci, ax, cj, L, et, N, eu, ev, ck, cl, cm, ew, ex, cn, ay i
	var O, ey, ez, co, cp, cq, cr, eA, cs, az, eB, aA, eC, eD, g i
	_, _, _, _, _, _, _, _ = cX, dd, do, dD, dN, d3, ee, eu
	ct = m.G0
	c = ct - 32
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+24)) = cu
	aB = 137
	if 8 < u(P) {
		g = aB
		goto c
	}
	e = l0 + 24
	f = c + 20
	d = c + 16
	aC = P
v:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 32, 4)))
	cx = m.T0[cw].(func(*base.Module, i, i) i)(m, aD, aC)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	cz = *I(p.Add(a, v(u(l0))+20))
	switch cz + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	case 5:
		goto A
	}
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	eB = *I(p.Add(a, v(u(l0))+20))
	aA = eB + 1
	*I(p.Add(a, v(u(l0))+20)) = aA
	if u(aA) < 9 {
		aC = aA
		goto v
	}
	g = aB
c:
	m.G0 = c + 32
	return g
B:
	eC = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = eC
	eD = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = eD + 1
	g = 0
	goto c
a:
	return 0
A:
	b6 = 18569360
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b6
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ec
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(at) {
		goto d
	}
	b7 = at & 255
	H = i(u(at) >> 8)
C:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ed = 0
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+H<<2, i(0), 4)))))
	if J == ed {
		goto d
	}
	ee = 68
	ef = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J, i(68), 4)))))
	b8 = 224
	b9 = b7 * b8
	ca = ef + b9
	eg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J, i(68), 4)))))
	eh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J, i(72), 4)))))
	cb = eg + eh*b8
	if u(cb) <= u(ca) {
		goto m
	}
	au = b9
	K = ca
D:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ei = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K+4, i(0), 4)))))
	if ei&3 != 2 {
		goto E
	}
	ej = base.I32_div_s(au, i(224))
	cc = ej + H<<8
	*I(p.Add(a, u(e))) = cc
	cg = cc + 1
	av = K
F:
	*I(p.Add(a, u(d))) = cg
	if av == 0 {
		goto b
	}
	aw = av
G:
	ch = *I(p.Add(a, v(u(l0))+36))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 28, 4)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, ch, aw)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto H
	}
	ep = *I(p.Add(a, u(l0)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 84, 4)))
	er = m.T0[eq].(func(*base.Module, i, i) i)(m, l0, aw)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto B
	}
H:
	ci = *I(p.Add(a, v(u(c))+12))
	ax = *I(p.Add(a, u(d)))
	if 65535 < u(ax) {
		goto e
	}
	cj = ax & 255
	L = i(u(ax) >> 8)
I:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	et = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ci+148+L<<2, i(0), 4)))))
	if N == et {
		goto e
	}
	eu = 68
	ev = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(68), 4)))))
	ck = 224
	cl = cj * ck
	cm = ev + cl
	ew = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(68), 4)))))
	ex = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(72), 4)))))
	cn = ew + ex*ck
	if u(cn) <= u(cm) {
		goto f
	}
	ay = cl
	O = cm
J:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ey = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+4, i(0), 4)))))
	if ey&3 != 2 {
		goto K
	}
	ez = base.I32_div_s(ay, i(224))
	co = ez + L<<8
	*I(p.Add(a, u(e))) = co
	cs = co + 1
	az = O
L:
	*I(p.Add(a, u(d))) = cs
	if az != 0 {
		aw = az
		goto G
	}
	goto b
z:
	bJ = 18548520
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bJ
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = dL
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16777215 < u(am) {
		goto g
	}
	bK = am & 4095
	B = i(u(am) >> 12)
M:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	dM = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+B<<2, i(0), 4)))))
	if C == dM {
		goto g
	}
	dN = 68
	dO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	bL = 704
	bM = bK * bL
	bN = dO + bM
	dP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	dQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(72), 4)))))
	bO = dP + dQ*bL
	if u(bO) <= u(bN) {
		goto n
	}
	an = bM
	D = bN
N:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	dR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	if dR&3 != 2 {
		goto O
	}
	dS = base.I32_div_s(an, i(704))
	bP = dS + B<<12
	*I(p.Add(a, u(e))) = bP
	bT = bP + 1
	ao = D
P:
	*I(p.Add(a, u(d))) = bT
	if ao == 0 {
		goto b
	}
	ap = ao
Q:
	bU = *I(p.Add(a, v(u(l0))+36))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 24, 4)))
	dW = m.T0[dV].(func(*base.Module, i, i) i)(m, bU, ap)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto R
	}
	dY = *I(p.Add(a, u(l0)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 80, 4)))
	d0 = m.T0[dZ].(func(*base.Module, i, i) i)(m, l0, ap)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto S
	}
R:
	bV = *I(p.Add(a, v(u(c))+12))
	aq = *I(p.Add(a, u(d)))
	if 16777215 < u(aq) {
		goto h
	}
	bW = aq & 4095
	E = i(u(aq) >> 12)
T:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	d2 = 0
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bV+148+E<<2, i(0), 4)))))
	if F == d2 {
		goto h
	}
	d3 = 68
	d4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
	bX = 704
	bY = bW * bX
	bZ = d4 + bY
	d5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
	d6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(72), 4)))))
	b0 = d5 + d6*bX
	if u(b0) <= u(bZ) {
		goto o
	}
	ar = bY
	G = bZ
U:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	d7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	if d7&3 != 2 {
		goto V
	}
	d8 = base.I32_div_s(ar, i(704))
	b1 = d8 + E<<12
	*I(p.Add(a, u(e))) = b1
	b5 = b1 + 1
	as = G
W:
	*I(p.Add(a, u(d))) = b5
	if as != 0 {
		ap = as
		goto Q
	}
	goto b
y:
	bm = 18547316
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bm
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = dm
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(af) {
		goto i
	}
	bn = af & 255
	t = i(u(af) >> 8)
X:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	dn = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18547464+t<<2, i(0), 4)))))
	if w == dn {
		goto i
	}
	do = 68
	dp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	bo = 6
	bp = bn << (uint(bo) % 32)
	bq = dp + bp
	dq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	dr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(72), 4)))))
	br = dq + dr<<(uint(bo)%32)
	if u(br) <= u(bq) {
		goto p
	}
	ag = bp
	x = bq
Y:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ds = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x+4, i(0), 4)))))
	if ds&3 != 2 {
		goto Z
	}
	bs = ag>>6 + t<<8
	*I(p.Add(a, u(e))) = bs
	bw = bs + 1
	ah = x
aa:
	*I(p.Add(a, u(d))) = bw
	if ah == 0 {
		goto b
	}
	ai = ah
ab:
	bx = *I(p.Add(a, v(u(l0))+36))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 20, 4)))
	dw = m.T0[dv].(func(*base.Module, i, i) i)(m, bx, ai)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto ac
	}
	dy = *I(p.Add(a, u(l0)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 76, 4)))
	dA = m.T0[dz].(func(*base.Module, i, i) i)(m, l0, ai)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		goto ad
	}
ac:
	by = *I(p.Add(a, v(u(c))+12))
	aj = *I(p.Add(a, u(d)))
	if 65535 < u(aj) {
		goto j
	}
	bz = aj & 255
	y = i(u(aj) >> 8)
ae:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	dC = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, by+148+y<<2, i(0), 4)))))
	if z == dC {
		goto j
	}
	dD = 68
	dE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	bA = 6
	bB = bz << (uint(bA) % 32)
	bC = dE + bB
	dF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	dG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(72), 4)))))
	bD = dF + dG<<(uint(bA)%32)
	if u(bD) <= u(bC) {
		goto q
	}
	ak = bB
	A = bC
af:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	dH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A+4, i(0), 4)))))
	if dH&3 != 2 {
		goto ag
	}
	bE = ak>>6 + y<<8
	*I(p.Add(a, u(e))) = bE
	bI = bE + 1
	al = A
ah:
	*I(p.Add(a, u(d))) = bI
	if al != 0 {
		ai = al
		goto ab
	}
	goto b
x:
	aZ = 18543040
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aZ
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = cV
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 1048575 < u(Y) {
		goto k
	}
	a0 = Y & 1023
	l = i(u(Y) >> 10)
ai:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	cW = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18543188+l<<2, i(0), 4)))))
	if n == cW {
		goto k
	}
	cX = 68
	cY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	a1 = 72
	a2 = a0 * a1
	a3 = cY + a2
	cZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	c0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	a4 = cZ + c0*a1
	if u(a4) <= u(a3) {
		goto r
	}
	Z = a2
	o = a3
aj:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	c1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+4, i(0), 4)))))
	if c1&3 != 2 {
		goto ak
	}
	c2 = base.I32_div_s(Z, i(72))
	a5 = c2 + l<<10
	*I(p.Add(a, u(e))) = a5
	a9 = a5 + 1
	aa = o
al:
	*I(p.Add(a, u(d))) = a9
	if aa == 0 {
		goto b
	}
	ab = aa
am:
	ba = *I(p.Add(a, v(u(l0))+36))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 16, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, i) i)(m, ba, ab)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto an
	}
	c8 = *I(p.Add(a, u(l0)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 72, 4)))
	da = m.T0[c9].(func(*base.Module, i, i) i)(m, l0, ab)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto ao
	}
an:
	bb = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, u(d)))
	if 1048575 < u(ac) {
		goto l
	}
	bc = ac & 1023
	q = i(u(ac) >> 10)
ap:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	dc = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bb+148+q<<2, i(0), 4)))))
	if r == dc {
		goto l
	}
	dd = 68
	de = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	bd = 72
	be = bc * bd
	bf = de + be
	df = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	dg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	bg = df + dg*bd
	if u(bg) <= u(bf) {
		goto s
	}
	ad = be
	s = bf
aq:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	dh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s+4, i(0), 4)))))
	if dh&3 != 2 {
		goto ar
	}
	di = base.I32_div_s(ad, i(72))
	bh = di + q<<10
	*I(p.Add(a, u(e))) = bh
	bl = bh + 1
	ae = s
as:
	*I(p.Add(a, u(d))) = bl
	if ae != 0 {
		ab = ae
		goto am
	}
	goto b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 18543032
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aE & 16777215
	aF = 24
	*I(p.Add(a, v(u(c))+16)) = i(u(aE) >> (uint(aF) % 32))
	aG = c + 28
	Q = c + aF
	cA = m.G0
	h = cA - 16
	m.G0 = h
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 1 < u(aH) {
		goto t
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aI = aH
	aJ = cB
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI<<2+i(k[119]))), 0, 4)))
	*I(p.Add(a, v(u(h))+8)) = aK
	aL = Fn62382(m, aK, h+12, Q)
	a = m.M
	aM = *I(p.Add(a, u(d)))
	if aL == 0 {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = aM
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(f))) = cC + 1
	S = aL
av:
	m.G0 = h + 16
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	cE = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(e))) = cD<<24 + cE
	if S == 0 {
		goto b
	}
	T = S
aw:
	aP = *I(p.Add(a, v(u(l0))+36))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 12, 4)))
	cH = m.T0[cG].(func(*base.Module, i, i) i)(m, aP, T)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto ax
	}
	cJ = *I(p.Add(a, u(l0)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 68, 4)))
	cL = m.T0[cK].(func(*base.Module, i, i) i)(m, l0, T)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto ay
	}
ax:
	cN = *I(p.Add(a, v(u(c))+12))
	aQ = c + 28
	V = c + 24
	cO = m.G0
	j = cO - 16
	m.G0 = j
	aR = *I(p.Add(a, u(d)))
	if 1 < u(aR) {
		goto u
	}
	cP = *I(p.Add(a, u(f)))
	aS = aR
	aT = cP
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(cN+aS<<2)), 0, 4)))
	*I(p.Add(a, v(u(j))+8)) = aU
	aV = Fn62382(m, aU, j+12, V)
	a = m.M
	aW = *I(p.Add(a, u(d)))
	if aV == 0 {
		goto aA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = aW
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(f))) = cQ + 1
	X = aV
aB:
	m.G0 = j + 16
	cR = *I(p.Add(a, v(u(c))+28))
	cS = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(e))) = cR<<24 + cS
	if X != 0 {
		T = X
		goto aw
	}
	goto b
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = 2
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = R
	S = R
	goto av
au:
	*I(p.Add(a, u(d))) = aM + 1
	aN = 0
	*I(p.Add(a, u(f))) = aN
	aO = *I(p.Add(a, u(d)))
	if u(aO) < 2 {
		aI = aO
		aJ = aN
		goto at
	}
	goto t
ay:
	cT = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = cT
	cU = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = cU + 1
	g = 0
	goto c
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = 2
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = W
	*I(p.Add(a, u(f))) = W
	X = W
	goto aB
aA:
	*I(p.Add(a, u(d))) = aW + 1
	aX = 0
	*I(p.Add(a, u(f))) = aX
	aY = *I(p.Add(a, u(d)))
	if u(aY) < 2 {
		aS = aY
		aT = aX
		goto az
	}
	goto u
k:
	c3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aZ, i(8), 4)))))
	a9 = c3
	aa = 0
	goto al
r:
	a8 = l + 1
	if a8 != 1024 {
		a0 = 0
		l = a8
		goto ai
	}
	goto k
ak:
	a6 = 72
	a7 = o + a6
	if u(a7) < u(a4) {
		Z = Z + a6
		o = a7
		goto aj
	}
	goto r
ao:
	dk = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = dk
	dl = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = dl + 1
	g = 0
	goto c
l:
	dj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bb, i(8), 4)))))
	bl = dj
	ae = 0
	goto as
s:
	bk = q + 1
	if bk != 1024 {
		bc = 0
		q = bk
		goto ap
	}
	goto l
ar:
	bi = 72
	bj = s + bi
	if u(bj) < u(bg) {
		ad = ad + bi
		s = bj
		goto aq
	}
	goto s
i:
	dt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bm, i(8), 4)))))
	bw = dt
	ah = 0
	goto aa
p:
	bv = t + 1
	if bv != 256 {
		bn = 0
		t = bv
		goto X
	}
	goto i
Z:
	bt = 64
	bu = x + bt
	if u(bu) < u(br) {
		ag = ag + bt
		x = bu
		goto Y
	}
	goto p
ad:
	dJ = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = dJ
	dK = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = dK + 1
	g = 0
	goto c
j:
	dI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, by, i(8), 4)))))
	bI = dI
	al = 0
	goto ah
q:
	bH = y + 1
	if bH != 256 {
		bz = 0
		y = bH
		goto ae
	}
	goto j
ag:
	bF = 64
	bG = A + bF
	if u(bG) < u(bD) {
		ak = ak + bF
		A = bG
		goto af
	}
	goto q
g:
	dT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bJ, i(8), 4)))))
	bT = dT
	ao = 0
	goto P
n:
	bS = B + 1
	if bS != 4096 {
		bK = 0
		B = bS
		goto M
	}
	goto g
O:
	bQ = 704
	bR = D + bQ
	if u(bR) < u(bO) {
		an = an + bQ
		D = bR
		goto N
	}
	goto n
S:
	ea = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = ea
	eb = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = eb + 1
	g = 0
	goto c
h:
	d9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bV, i(8), 4)))))
	b5 = d9
	as = 0
	goto W
o:
	b4 = E + 1
	if b4 != 4096 {
		bW = 0
		E = b4
		goto T
	}
	goto h
V:
	b2 = 704
	b3 = G + b2
	if u(b3) < u(b0) {
		ar = ar + b2
		G = b3
		goto U
	}
	goto o
d:
	ek = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b6, i(8), 4)))))
	cg = ek
	av = 0
	goto F
m:
	cf = H + 1
	if cf != 256 {
		b7 = 0
		H = cf
		goto C
	}
	goto d
E:
	cd = 224
	ce = K + cd
	if u(ce) < u(cb) {
		au = au + cd
		K = ce
		goto D
	}
	goto m
e:
	eA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ci, i(8), 4)))))
	cs = eA
	az = 0
	goto L
f:
	cr = L + 1
	if cr != 256 {
		cj = 0
		L = cr
		goto I
	}
	goto e
K:
	cp = 224
	cq = O + cp
	if u(cq) < u(cn) {
		ay = ay + cp
		O = cq
		goto J
	}
	goto f
	goto f
}
func Fn64653(m *base.Module, l0 int32, l1 int32) int32 {
	var L u
	a := m.M
	var aS, s, ai, aT, aj, aU, aV, aW, aX, N, aY, O, C, l, n, aZ i
	var P, a0, a1, a2, a3, ak, c, al, d, a4, a5, a6, a7, a8, a9, ba i
	var am, bb, an, ao, bc, D, Q, bd, R, ap, aq, ar, T, V, E, e i
	var o, t, as, at, W, q, au, av, X, aw, Y, ax, Z, ay, F, G i
	var w, be, bf, bg, bh, bi, bj, bk, az, bl, bm, g, H, aa, aA, ab i
	var aB, bn, ac, aC, h, r, bo, bp, aD, bq, x, aE, aF, aG, br, aH i
	var bs, aI, bt, bu, aJ, aK, aL, ad, ae, aM, aN, f, y, bv, af, aO i
	var z, bw, aP, ag, aQ, ah, bx, by, A, aR i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, K, bJ, bK, bL, bM j
	_, _, _, _, _, _ = aW, a2, a9, be, bo, by
	aS = m.G0
	s = aS - 96
	m.G0 = s
	if l1 == 0 {
		goto d
	}
	ai = -1
	aT = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	if aj == aT {
		A = ai
		goto b
	}
	aU = 0
	aV = i(*B(p.Add(a, k[120])))
	if aV&1 == aU {
		A = ai
		goto b
	}
	aW = Fn9563(m, aj+73744, 0)
	a = m.M
	aX = 0
	N = *I(p.Add(a, k[121]))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if aY == aX {
		goto d
	}
	O = N
	C = N + 4
	l = 0
k:
	n = O + l*144
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if aZ != 2 {
		goto c
	}
	P = n + 16
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	if a0 != 1 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(P))+40))
	if a1 != 1 {
		goto c
	}
	*J(p.Add(a, v(u(P))+40)) = 0
	Fn64568(m, n+24)
	a = m.M
	Fn64568(m, n+64)
	a = m.M
	a2 = Fn9556(m, n+120)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ak = a3 + -1
	if u(ak) <= u(l) {
		ao = ak
		goto l
	}
	c = n + 160
	al = l
m:
	L++
	if L&2047 == 0 {
		base.SpinRelax()
	}
	d = c + -144
	if d == c {
		goto n
	}
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = bz
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-120)), 0, 8))) = bA
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-128)), 0, 8))) = bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-112)), 0, 8))) = bD
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = a4
	a5 = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(d))+40)) = a5
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-72)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-88)), 0, 8))) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 8))) = bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = bI
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = a8
	a9 = 100
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(100), 4))), u(ba))
	base.MemoryCopy(m, c+-40, c+104, i(36))
n:
	am = al + 1
	bb = *I(p.Add(a, u(C)))
	an = bb + -1
	if u(am) < u(an) {
		c = c + 144
		al = am
		goto m
	}
	ao = an
l:
	*I(p.Add(a, u(C))) = ao
	bc = *I(p.Add(a, k[121]))
	D = bc
	Q = l
o:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if u(Q) < u(bd) {
		O = D
		C = D + 4
		l = Q
		goto k
	}
d:
	R = 0
	if l0 == R {
		y = R
		goto e
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ap != 0 {
		goto p
	}
	ad = -1
	ae = l0
f:
	aM = ae
	aN = ad
q:
	if aN < 1 {
		y = R
		goto e
	}
	f = aM
a:
	y = f ^ -1 + l0
e:
	if l1 == 0 {
		A = y
		goto b
	}
	bv = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	if af == bv {
		A = y
		goto b
	}
	aR = af + i(k[122])
	aO = af + 73744
r:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	aP = 0
	ag = z & 2147483647
	if ag == 1 {
		goto s
	}
	aQ = z + -1
t:
	if ag == 2147483647 {
		goto u
	}
	ah = aQ
v:
	bx = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aO, i(0), 4))), base.Ui32(z), base.Ui32(ah)))
	if z != bx {
		goto r
	}
	if ah != 0 {
		goto g
	}
	if bw != 0 {
		goto w
	}
	if -1 < z {
		goto g
	}
w:
	by = Fn9368(m, aO, ag)
	a = m.M
g:
	A = y
b:
	m.G0 = s + 96
	return A
c:
	D = O
	Q = l + 1
	goto o
p:
	aq = ap
	ar = -1
	T = 0
	V = l0
x:
	E = aq
	e = V
	o = V
	t = ar
y:
	as = base.I32_extend8_s(E)
	at = E & 255
	if at == 44 {
		goto h
	}
	if base.B2i32(as == 32)|base.B2i32(u(as+-9) < 5) != 0 {
		goto h
	}
	W = E
	q = 0
z:
	au = base.I32_extend8_s(W)
	if W&255 == 44 {
		goto i
	}
	if base.B2i32(au == 32)|base.B2i32(u(au+-9) < 5) != 0 {
		goto i
	}
	av = 1
	X = q + av
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+q+av)), 0, 1))))
	if aw != 0 {
		W = aw
		q = X
		goto z
	}
	F = o + X
	G = X
A:
	if t == 0 {
		f = e
		goto a
	}
	if 78 < u(G) {
		f = e
		goto a
	}
	w = s + 16
	be = Fn9466(m, w, o, G)
	a = m.M
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+G)), 0, 1))) = b(bf)
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if 9 < u(bg+-48) {
		goto B
	}
	bh = Fn9461(m, w, s+12, 10)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if bk != 0 {
		goto D
	}
	az = bh
E:
	g = az
F:
	if u(g+-1) < 93 {
		goto j
	}
	if g < 10000 {
		f = e
		goto a
	}
	H = -40
	aa = 0
G:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[13]))), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[14]))), 0, 4)))
	if g < ab {
		goto H
	}
	if g < aA+ab {
		goto I
	}
H:
	aB = H + 4
	if aB == 0 {
		f = e
		goto a
	}
	H = aB
	aa = aA + aa
	goto G
J:
	ad = aK
	ae = F
	goto f
i:
	if q != 0 {
		goto K
	}
	aM = e
	aN = t
	goto q
h:
	if at == 44 {
		goto L
	}
	Y = t
M:
	ax = 1
	Z = o + ax
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if ay != 0 {
		E = ay
		e = e + ax
		o = Z
		t = Y
		goto y
	}
	ad = Y
	ae = Z
	goto f
L:
	if t != 0 {
		f = e
		goto a
	}
	Y = 1
	goto M
K:
	F = o + q
	G = q
	goto A
B:
	bl = Fn26976(m, w)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		g = bl
		goto F
	}
C:
	return 0
D:
	az = -1
	goto E
j:
	bn = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	if l1 == bn {
		goto N
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if 511 < u(aC) {
		f = e
		goto a
	}
	h = ac + aC*144
	r = h + 16
	base.MemoryFill(m, r, i(0), i(144))
	bo = 0
	bp = *I(p.Add(a, k[123]))
	aD = bp + 1
	*I(p.Add(a, k[123])) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = 60
	*I(p.Add(a, v(u(h))+16)) = aD
	bq = m.G0
	x = bq - 32
	aE = x + 8
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = K
	aF = x + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = K
	aG = x + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = K
	bJ = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+120)), 0, 8))) = bJ
	bK = *J(p.Add(a, u(aE)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+128)), 0, 8))) = bK
	bL = *J(p.Add(a, u(aF)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+136)), 0, 8))) = bL
	bM = *J(p.Add(a, u(aG)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+144)), 0, 8))) = bM
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = base.I64_extend_i32_u(g)
	*I(p.Add(a, v(u(r))+16)) = 433493
	br = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4))) = br
	*J(p.Add(a, v(u(r))+8)) = 8589934594
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8))) = 4294967297
	aH = *I(p.Add(a, k[121]))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	*I(p.Add(a, v(u(aH))+4)) = bs + 1
	aJ = T
O:
	aK = 0
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aL != 0 {
		aq = aL
		ar = aK
		T = aJ
		V = F
		goto x
	}
	goto J
I:
	if aa+g-ab < 0 {
		f = e
		goto a
	}
	goto j
N:
	aI = T + 1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	bu = *I(p.Add(a, k[124]))
	if u(bt-bu) < u(aI) {
		f = e
		goto a
	}
	aJ = aI
	goto O
s:
	aQ = aP
	goto t
u:
	ah = aP
	goto v
}
func Fn64695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, c, ag, E, ah, F, ai, G, aj, ak, al, am, an, H, ao, l i
	var e, ap, K, f, o, q, aq, w, ar, x, L, r, N, as, O, n i
	var P, at, d, au, av, aw, ax, ay, Q, az, aA, aB, aC, aD, aE, R i
	var aF, aG, y, z, s, T, A, aH, V, aI, W, X, aJ, aK, aL, Y i
	var aM, aN, aO, aP, aQ, Z, aR, aS, aT, aU, aa, ab, aV, aW, aX, aY i
	var aZ, ac, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, t, bp, bq, h i
	var br, bs, bt, bu, bv, C, bw, D i
	var ad, ae, bx, by, bz, bA, bB, bC, bD j
	_, _, _, _, _, _, _, _, _ = ak, aA, aO, a3, a8, bh, bk, bp, bw
	af = m.G0
	c = af - 3168
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3164, 4))) = l0
	ag = i(*B(p.Add(a, base.MemoryEA(m, 0, 23988028, 1))))
	if ag != 0 {
		goto m
	}
	E = 0
	Fn52178(m, 3543, E, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	D = 1
g:
	m.G0 = c + 3168
	return D
d:
	bw = Fn9550(m, 23988000)
	a = m.M
	D = C
	goto g
e:
	bp = Fn64698(m, c+3124)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if h == 0 {
		goto n
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn64686(m, e, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn64686(m, e, bs)
	a = m.M
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if -1 < bt {
		goto o
	}
	bu = *I(p.Add(a, v(u(h))+16))
	bv = *I(p.Add(a, v(u(h))+24))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
o:
	Fn9018(m, h, 40)
	a = m.M
n:
	if ae == 0 {
		C = t
		goto d
	}
	bD = *J(p.Add(a, v(u(l))+1440))
	*J(p.Add(a, v(u(l))+1440)) = bD | 262144
	C = t
	goto d
i:
	t = 1
	goto e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	if bj == 0 {
		goto p
	}
	m.ExcPending = 1
	goto b
m:
	*I(p.Add(a, v(u(c))+3160)) = 517
	*I(p.Add(a, v(u(c))+3156)) = 509324
	*I(p.Add(a, v(u(c))+3152)) = 23988000
	F = 23988000
	ai = i(*B(p.Add(a, base.MemoryEA(m, 23988000, 0, 1))))
	if ai&15 != 0 {
		goto q
	}
	G = 0
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if aj == G {
		goto r
	}
q:
	ak = Fn9547(m, F, 0)
	a = m.M
r:
	al = *I(p.Add(a, v(u(c))+3164))
	am = Fn64678(m, al, 11, c+3148, 8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto j
	}
	if am == 0 {
		goto s
	}
	H = 0
	Fn52178(m, 3543, H, H)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		C = 1
		goto d
	}
j:
	bg = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn12971(m, c+3152)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto c
s:
	l = *I(p.Add(a, v(u(c))+3164))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 1440, 8)))
	*J(p.Add(a, v(u(l))+1440)) = ad & -262145
	ae = ad & 262144
	e = Fn64690(m, c+3136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+3132)) = e
	K = 0
	*B(p.Add(a, v(u(c))+3124)) = b(K)
	*I(p.Add(a, v(u(c))+3128)) = c + 3164
	f = *I(p.Add(a, v(u(c))+3148))
	o = K
t:
	if l2 <= o {
		goto u
	}
	q = l1 + o<<2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	w = Fn9646(m, c+48, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 23988036
	L = *I(p.Add(a, base.MemoryEA(m, 23988032, 4, 4)))
	if L == 0 {
		goto k
	}
	r = L
	N = x
v:
	as = Fn15126(m, r+16, w)
	a = m.M
	O = base.I32_extend8_s(as)
	if O < 0 {
		goto w
	}
	n = r
x:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(O)>>29)&4)), 0, 4)))
	if P != 0 {
		r = P
		N = n
		goto v
	}
	if n == x {
		goto k
	}
	at = Fn15126(m, w, n+16)
	a = m.M
	if -1 < base.I32_extend8_s(at) {
		d = n
		goto y
	}
k:
	d = x
y:
	aC = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aC {
		goto z
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aE = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
z:
	if d != 23988036 {
		goto A
	}
	R = *I(p.Add(a, v(u(c))+3164))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1756, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	y = 3542
	z = 0
	s = -40
B:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[13]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[14]))), 0, 4)))
	if y < A {
		goto l
	}
	if T+A <= y {
		goto l
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	V = 2
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+(y-A)<<(uint(V)%32)+z<<(uint(V)%32))), 0, 4)))
	X = aI
C:
	aJ = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(c))) = aJ
	Fn25222(m, R, 1, 3542, X, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
D:
	o = o + 1
	goto t
f:
	bf = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if ae == 0 {
		goto E
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 1440, 8)))
	*J(p.Add(a, v(u(l))+1440)) = bA | 262144
E:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto j
a:
	a7 = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn64698(m, c+3124)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if g == 0 {
		goto F
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn64686(m, e, ba)
	a = m.M
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn64686(m, e, bb)
	a = m.M
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
	if -1 < bc {
		goto G
	}
	bd = *I(p.Add(a, v(u(g))+16))
	be = *I(p.Add(a, v(u(g))+24))
	Fn9018(m, bd, be&2147483647)
	a = m.M
G:
	Fn9018(m, g, 40)
	a = m.M
F:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto f
u:
	au = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		t = 1
		goto e
	}
	ay = 1
	*B(p.Add(a, v(u(c))+3124)) = b(ay)
	Q = 0
	az = *I(p.Add(a, v(u(c))+3164))
	aA = Fn28316(m, az, Q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = Q
	goto e
w:
	n = N
	goto x
A:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 32, 4)))
	aO = m.T0[aN].(func(*base.Module, i, j, i) i)(m, Y, bx, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn16211(m, c+48, aQ, Z, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(f))+4))
	aU = *I(p.Add(a, v(u(f))+56))
	aa = 0
	ab = Fn14721(m, aT, aU, aa, c+48, -1, aa)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ab == 0 {
		goto H
	}
	aW = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+36)) = ab
	*I(p.Add(a, v(u(c))+32)) = aW
	Fn52178(m, 3544, 0, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
I:
	X = 433701
	goto C
l:
	W = s + 4
	if W != 0 {
		z = T + z
		s = W
		goto B
	}
	goto I
H:
	aY = *I(p.Add(a, v(u(f))+4))
	aZ = *I(p.Add(a, v(u(f))+56))
	ac = Fn14822(m, aY, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ac == 0 {
		goto J
	}
	a1 = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+20)) = ac
	*I(p.Add(a, v(u(c))+16)) = a1
	Fn52178(m, 3544, 0, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
J:
	a3 = Fn64702(m, 23988032, d)
	a = m.M
	a4 = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < a4 {
		goto K
	}
	a5 = *I(p.Add(a, v(u(d))+16))
	a6 = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
K:
	Fn9018(m, d, 40)
	a = m.M
	goto D
p:
	m.G0 = c
	bk = Fn9042(m, i(bC))
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	Fn52473(m, 488121)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	D = 1
	goto g
h:
	return 0
}
func Fn65772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var dx, c, bw, aE, dy, dz, dA, dB, bx, by, bz, aF, R, dC, dD, aG i
	var aH, n, bA, S, aI, aJ, f, bB, bC, aK, bD, bE, x, y, bF, K i
	var U, aL, aM, bG, bH, dE, dF, V, bI, bJ, dG, bK, aN, L, bL, bM i
	var aO, bN, bO, W, bP, bQ, bR, X, Y, aP, aQ, bS, bT, Z, aR, bU i
	var dH, dI, bV, aa, dJ, ab, bW, bX, dK, dL, bY, bZ, b0, aS, o, z i
	var aT, ac, b1, aU, b2, aV, b3, b4, q, b5, ad, g, aW, aX, d, b6 i
	var b7, aY, b8, b9, A, ca, C, cb, ae, dM, cc, cd, N, af, aZ, a0 i
	var ce, cf, dN, dO, ag, cg, ch, ci, dP, cj, a1, O, ck, cl, a2, cm i
	var cn, ah, co, cp, cq, ai, aj, a3, a4, cr, cs, ct, ak, a5, cu, dQ i
	var dR, cv, al, dS, am, cw, cx, dT, dU, cy, cz, cA, cB, cC, a6, r i
	var D, a7, an, cD, a8, cE, cF, a9, cG, ba, dV, cH, cI, cJ, bb, cK i
	var s, cL, ao, l, bc, bd, e, cM, cN, be, cO, cP, E, cQ, F, cR i
	var ap, dW, cS, cT, P, aq, bf, bg, cU, cV, dX, dY, ar, cW, cX, cY i
	var dZ, cZ, bh, Q, c0, c1, bi, c2, c3, as, c4, c5, c6, at, au, bj i
	var bk, c7, c8, c9, av, bl, da, d0, d1, db, aw, d2, ax, dc, dd, d3 i
	var d4, de, df, dg, dh, di, bm, t, G, bn, ay, dj, bo, dk, dl, bp i
	var d5, dm, dn, do, az, bq, d6, d7, d8, d9, br, dp, bs, bt, dq, ea i
	var dr, ds, bu, bv, eb, dt, aA, w i
	var ec, du, aB, dv, aC, dw, aD j
	dx = m.G0
	c = dx - 208
	m.G0 = c
	if l5 == 0 {
		goto l
	}
	if 7 < u(l6) {
		goto m
	}
l:
	if l7 == 2 {
		goto n
	}
	bw = 0
o:
	w = bw
b:
	m.G0 = c + 208
	return w
m:
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4580, 4))) = aE
	*J(p.Add(a, v(u(l0))+v(k[125]))) = 0
	*I(p.Add(a, v(u(l0))+1028)) = aE
	dy = *I(p.Add(a, base.MemoryEA(m, 0, 14722428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[126]))), 0, 4))) = dy
	ec = *J(p.Add(a, k[127]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 8))) = ec
	if l7 != 1 {
		goto p
	}
	Fn65785(m, l1, l2, l3, l4, l5, l6, l8, l9)
	a = m.M
	w = aE
	goto b
n:
	bw = -32
	goto o
p:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if dz == -332356553 {
		goto q
	}
	switch l7 {
	case 0:
		goto r
	default:
	case 2:
		w = -32
		goto b
	}
q:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	if dA != 0 {
		bx = 0
		goto s
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	bx = dB
s:
	by = 1
	*I(p.Add(a, v(u(l0))+1028)) = by
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 31
	*I(p.Add(a, v(u(c))+16)) = 255
	*I(p.Add(a, v(u(c))+136)) = by
	bz = l5 + 8
	aF = l6 + -8
	R = Fn65787(m, l0, c+16, bz, aF, c+136)
	a = m.M
	dC = *I(p.Add(a, v(u(c))+136))
	if dC != 0 {
		goto d
	}
	dD = *I(p.Add(a, v(u(c))+16))
	if dD != 255 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+1028)) = 2
d:
	if 4294967176 < u(R) {
		goto a
	}
	aG = bz + R
	aH = Fn65798(m, c+144, c+140, c+16, aG, aF-R, l0)
	a = m.M
	if 4294967176 < u(aH) {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+16))
	if 9 <= u(n) {
		goto a
	}
	bA = l0 + 1032
	S = c + 144
	aI = 31
	du = 1
	if v((du<<(uint(base.I64_extend_i32_u(n))%64)+base.I64_extend_i32_u(i(33)))<<(uint(du)%64)&-4+8) <= v(base.I64_extend_i32_u(i(8704))) {
		goto t
	}
	aV = -44
u:
	if 4294967176 < u(aV) {
		goto a
	}
	*I(p.Add(a, v(u(c))+136)) = 52
	b3 = aG + aH
	b4 = Fn65798(m, c+16, c+136, c+12, b3, aF-(R+aH), l0)
	a = m.M
	if 4294967176 < u(b4) {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+12))
	if 9 < u(q) {
		goto a
	}
	b5 = l0 + 1804
	ad = c + 16
	g = *I(p.Add(a, v(u(c))+136))
	dv = 1
	aW = g + 2
	if v((dv<<(uint(base.I64_extend_i32_u(q))%64)+base.I64_extend_i32_u(aW))<<(uint(dv)%64)&-4+8) <= v(base.I64_extend_i32_u(i(8704))) {
		goto v
	}
	cF = -44
w:
	if 4294967176 < u(cF) {
		goto a
	}
	a9 = l5 + l6
	if u(aV) < 4294967177 {
		goto x
	}
	cG = aG
y:
	if u(g) < 52 {
		goto e
	}
	ba = 0
z:
	dV = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16+ba)), 0, 2))))
	if dV == 0 {
		goto e
	}
	cH = 2
	cI = ba + cH
	if cI == 106 {
		cJ = cH
		goto f
	}
	ba = cI
	goto z
r:
	Fn65785(m, l1, l2, l3, l4, l5, l6, l8, l9)
	a = m.M
	w = 0
	goto b
A:
	aA = bq - l5
	if u(aA) <= 4294967176 {
		goto B
	}
	w = aA
	goto b
a:
	w = -30
	goto b
t:
	aJ = 1
	f = aJ << (uint(n) % 32)
	bB = 3
	bC = i(u(f) >> (uint(aJ) % 32))
	aK = i(u(f)>>(uint(bB)%32)) + bC + bB
	bD = l0 + 1036
	if n != 0 {
		goto C
	}
	bE = aJ
D:
	x = i(j(f) + j(i(-1)))
	y = l10 + 66
	*H(p.Add(a, base.MemoryEA(m, v(u(bA)), 2, 2))) = h(aI)
	*H(p.Add(a, u(bA))) = h(n)
	bF = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 2))) = h(bF)
	K = l10
	U = x
	aL = bF
	aM = S
E:
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	if bH != 65535 {
		goto F
	}
	dE = bG + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(K+2)), 0, 2))) = h(dE)
	*B(p.Add(a, base.MemoryEA(m, v(u(y+U)), 0, 1))) = b(aL)
	V = U + -1
G:
	bI = 2
	bJ = aL + 1
	if 32 != bJ {
		K = K + bI
		U = V
		aL = bJ
		aM = aM + bI
		goto E
	}
	dG = i(j(f) + j(i(1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l10+64)), 0, 2))) = h(dG)
	if V == x {
		goto H
	}
	bK = 0
	aN = bK
	L = bK
I:
	bL = 1
	bM = i(*T(p.Add(a, base.MemoryEA(m, v(u(S+L<<(uint(bL)%32))), 0, 2))))
	if bM < bL {
		bQ = aN
		goto J
	}
	aO = aN
	bN = 0
K:
	*B(p.Add(a, base.MemoryEA(m, v(u(y+aO)), 0, 1))) = b(L)
	bO = aO
L:
	W = (bO + aK) & x
	if u(V) < u(W) {
		bO = W
		goto L
	}
	bP = bN + 1
	if bP != bM {
		aO = W
		bN = bP
		goto K
	}
	bQ = W
J:
	if base.B2i32(L == aI) == 0 {
		aN = bQ
		L = L + 1
		goto I
	}
M:
	aa = 0
N:
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+aa)), 0, 1))))
	ab = 1
	bW = l10 + dJ<<(uint(ab)%32)
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 2))))
	dK = bX + ab
	*H(p.Add(a, u(bW))) = h(dK)
	dL = i(j(f) + j(aa))
	*H(p.Add(a, base.MemoryEA(m, v(u(bD+bX<<(uint(ab)%32))), 0, 2))) = h(dL)
	bY = aa + ab
	if f != bY {
		aa = bY
		goto N
	}
	bZ = n<<16 - f
	b0 = 32
	aS = S
	o = bD + bE<<2
	z = 0
O:
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 2))))
	switch aT {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if aT != 65535 {
		goto R
	}
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = z + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = bZ
	aU = z + 1
g:
	b2 = b0 + -1
	if b2 != 0 {
		b0 = b2
		aS = aS + 2
		o = o + 8
		z = aU
		goto O
	}
	aV = 0
	goto u
C:
	bE = bC
	goto D
S:
	bT = 0
	Z = bT
	aR = bT
T:
	bU = l10 + i(j(f)+j(i(62))) + aR
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+Z&x)), 0, 1))) = b(dH)
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+(Z+aK)&x)), 0, 1))) = b(dI)
	bV = aR + 2
	if u(bV) < u(f) {
		Z = (Z + aK<<1) & x
		aR = bV
		goto T
	}
	goto M
F:
	dF = bG + bH
	*H(p.Add(a, base.MemoryEA(m, v(u(K+2)), 0, 2))) = h(dF)
	V = U
	goto G
H:
	bR = 0
	X = bR
	Y = bR
	aB = 0
U:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(y)+j(f))+Y)), 0, 8))) = aB
	aP = i(*T(p.Add(a, base.MemoryEA(m, v(u(S+X<<1)), 0, 2))))
	if aP < 9 {
		goto V
	}
	aQ = 8
W:
	*J(p.Add(a, base.MemoryEA(m, v(u(l10+i(j(f)+j(i(62)))+Y+aQ+4)), 0, 8))) = aB
	bS = aQ + 8
	if bS < aP {
		aQ = bS
		goto W
	}
V:
	if base.B2i32(X == aI) == 0 {
		X = X + 1
		Y = Y + aP
		aB = aB + 72340172838076673
		goto U
	}
	goto S
R:
	ac = base.I32_extend16_s(aT)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = z - ac
	b1 = n + -31 + base.I32_clz(ac+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = b1<<16 - ac<<(uint(b1)%32)
	aU = z + ac
	goto g
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = bZ + 65536
	aU = z
	goto g
v:
	aX = 1
	d = aX << (uint(q) % 32)
	b6 = 3
	b7 = i(u(d) >> (uint(aX) % 32))
	aY = i(u(d)>>(uint(b6)%32)) + b7 + b6
	b8 = l0 + 1808
	if q != 0 {
		goto X
	}
	b9 = aX
Y:
	A = i(j(d) + j(i(-1)))
	ca = 1
	C = l10 + g<<(uint(ca)%32) + 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b5)), 2, 2))) = h(g)
	*H(p.Add(a, u(b5))) = h(q)
	cb = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 2))) = h(cb)
	ae = g + ca
	if ae != 0 {
		goto Z
	}
	dM = i(j(d) + j(i(1)))
	*H(p.Add(a, u(l10))) = h(dM)
aa:
	cs = 1
	ct = 0
	ak = ct
	a5 = ct
ab:
	cu = l10 + i(j(d)+j(g<<(uint(cs)%32))) + a5
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C+ak&A)), 0, 1))) = b(dQ)
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C+(ak+aY)&A)), 0, 1))) = b(dR)
	cv = a5 + 2
	if u(cv) < u(d) {
		ak = (ak + aY<<(uint(cs)%32)) & A
		a5 = cv
		goto ab
	}
ac:
	al = 0
ad:
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+al)), 0, 1))))
	am = 1
	cw = l10 + dS<<(uint(am)%32)
	cx = i(*H(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 2))))
	dT = cx + am
	*H(p.Add(a, u(cw))) = h(dT)
	dU = i(j(d) + j(al))
	*H(p.Add(a, base.MemoryEA(m, v(u(b8+cx<<(uint(am)%32))), 0, 2))) = h(dU)
	cy = al + am
	if d != cy {
		al = cy
		goto ad
	}
	cz = 1
	if u(cz) < u(ae) {
		goto ae
	}
	cA = cz
af:
	cB = q<<16 - d
	cC = cA
	a6 = ad
	r = b8 + b9<<2
	D = 0
ag:
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	switch a7 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if a7 != 65535 {
		goto aj
	}
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = D + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = cB
	a8 = D + 1
h:
	cE = cC + -1
	if cE != 0 {
		cC = cE
		a6 = a6 + 2
		r = r + 8
		D = a8
		goto ag
	}
	cF = 0
	goto w
X:
	b9 = b7
	goto Y
Z:
	cc = 2
	if u(cc) < u(aW) {
		goto ak
	}
	cd = cc
al:
	N = l10
	af = A
	aZ = cb
	a0 = ad
am:
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 2))))
	if cf != 65535 {
		goto an
	}
	dN = ce + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(N+2)), 0, 2))) = h(dN)
	*B(p.Add(a, base.MemoryEA(m, v(u(C+af)), 0, 1))) = b(aZ)
	ag = af + -1
ao:
	cg = 2
	ch = aZ + 1
	if cd+-1 != ch {
		N = N + cg
		af = ag
		aZ = ch
		a0 = a0 + cg
		goto am
	}
	ci = 1
	dP = i(j(d) + j(ci))
	*H(p.Add(a, base.MemoryEA(m, v(u(l10+ae<<(uint(ci)%32))), 0, 2))) = h(dP)
	if ag == A {
		goto ap
	}
	cj = 0
	a1 = cj
	O = cj
aq:
	ck = 1
	cl = i(*T(p.Add(a, base.MemoryEA(m, v(u(ad+O<<(uint(ck)%32))), 0, 2))))
	if cl < ck {
		cp = a1
		goto ar
	}
	a2 = a1
	cm = 0
as:
	*B(p.Add(a, base.MemoryEA(m, v(u(C+a2)), 0, 1))) = b(O)
	cn = a2
at:
	ah = (cn + aY) & A
	if u(ag) < u(ah) {
		cn = ah
		goto at
	}
	co = cm + 1
	if co != cl {
		a2 = ah
		cm = co
		goto as
	}
	cp = ah
ar:
	if base.B2i32(O == g) == 0 {
		a1 = cp
		O = O + 1
		goto aq
	}
	goto ac
ak:
	cd = aW
	goto al
an:
	dO = ce + cf
	*H(p.Add(a, base.MemoryEA(m, v(u(N+2)), 0, 2))) = h(dO)
	ag = af
	goto ao
ap:
	cq = 0
	ai = cq
	aj = cq
	aC = 0
au:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(C)+j(d))+aj)), 0, 8))) = aC
	a3 = i(*T(p.Add(a, base.MemoryEA(m, v(u(ad+ai<<1)), 0, 2))))
	if a3 < 9 {
		goto av
	}
	a4 = 8
aw:
	*J(p.Add(a, base.MemoryEA(m, v(u(l10+i(j(d)+j(g<<1))+aj+a4+4)), 0, 8))) = aC
	cr = a4 + 8
	if cr < a3 {
		a4 = cr
		goto aw
	}
av:
	if base.B2i32(ai == g) == 0 {
		ai = ai + 1
		aj = aj + a3
		aC = aC + 72340172838076673
		goto au
	}
	goto aa
ae:
	cA = ae
	goto af
aj:
	an = base.I32_extend16_s(a7)
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = D - an
	cD = q + -31 + base.I32_clz(an+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = cD<<16 - an<<(uint(cD)%32)
	a8 = D + an
	goto h
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = cB + 65536
	a8 = D
	goto h
x:
	cG = b3
	goto y
f:
	*I(p.Add(a, v(u(l0))+v(k[128]))) = cJ
	*I(p.Add(a, v(u(c))+136)) = 35
	bb = cG + b4
	cK = Fn65798(m, c+16, c+136, c+12, bb, a9-bb, l0)
	a = m.M
	if 4294967176 < u(cK) {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+12))
	if 9 < u(s) {
		goto a
	}
	cL = l0 + 3256
	ao = c + 16
	l = *I(p.Add(a, v(u(c))+136))
	dw = 1
	bc = l + 2
	if v((dw<<(uint(base.I64_extend_i32_u(s))%64)+base.I64_extend_i32_u(bc))<<(uint(dw)%64)&-4+8) <= v(base.I64_extend_i32_u(i(8704))) {
		goto ax
	}
	dl = -44
ay:
	if 4294967176 < u(dl) {
		goto a
	}
	if u(l) < 35 {
		goto i
	}
	bp = 0
az:
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16+bp)), 0, 2))))
	if d5 == 0 {
		goto i
	}
	dm = 2
	dn = bp + dm
	if dn == 72 {
		do = dm
		goto j
	}
	bp = dn
	goto az
e:
	cJ = 1
	goto f
ax:
	bd = 1
	e = bd << (uint(s) % 32)
	cM = 3
	cN = i(u(e) >> (uint(bd) % 32))
	be = i(u(e)>>(uint(cM)%32)) + cN + cM
	cO = l0 + 3260
	if s != 0 {
		goto aA
	}
	cP = bd
aB:
	E = i(j(e) + j(i(-1)))
	cQ = 1
	F = l10 + l<<(uint(cQ)%32) + 4
	*H(p.Add(a, base.MemoryEA(m, v(u(cL)), 2, 2))) = h(l)
	*H(p.Add(a, u(cL))) = h(s)
	cR = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 2))) = h(cR)
	ap = l + cQ
	if ap != 0 {
		goto aC
	}
	dW = i(j(e) + j(i(1)))
	*H(p.Add(a, u(l10))) = h(dW)
aD:
	c8 = 1
	c9 = 0
	av = c9
	bl = c9
aE:
	da = l10 + i(j(e)+j(l<<(uint(c8)%32))) + bl
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(da+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+av&E)), 0, 1))) = b(d0)
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(da+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+(av+be)&E)), 0, 1))) = b(d1)
	db = bl + 2
	if u(db) < u(e) {
		av = (av + be<<(uint(c8)%32)) & E
		bl = db
		goto aE
	}
aF:
	aw = 0
aG:
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+aw)), 0, 1))))
	ax = 1
	dc = l10 + d2<<(uint(ax)%32)
	dd = i(*H(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 2))))
	d3 = dd + ax
	*H(p.Add(a, u(dc))) = h(d3)
	d4 = i(j(e) + j(aw))
	*H(p.Add(a, base.MemoryEA(m, v(u(cO+dd<<(uint(ax)%32))), 0, 2))) = h(d4)
	de = aw + ax
	if e != de {
		aw = de
		goto aG
	}
	df = 1
	if u(df) < u(ap) {
		goto aH
	}
	dg = df
aI:
	dh = s<<16 - e
	di = dg
	bm = ao
	t = cO + cP<<2
	G = 0
aJ:
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 2))))
	switch bn {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	if bn != 65535 {
		goto aM
	}
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = G + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4))) = dh
	bo = G + 1
k:
	dk = di + -1
	if dk != 0 {
		di = dk
		bm = bm + 2
		t = t + 8
		G = bo
		goto aJ
	}
	dl = 0
	goto ay
aA:
	cP = cN
	goto aB
aC:
	cS = 2
	if u(cS) < u(bc) {
		goto aN
	}
	cT = cS
aO:
	P = l10
	aq = E
	bf = cR
	bg = ao
aP:
	cU = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 2))))
	if cV != 65535 {
		goto aQ
	}
	dX = cU + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(P+2)), 0, 2))) = h(dX)
	*B(p.Add(a, base.MemoryEA(m, v(u(F+aq)), 0, 1))) = b(bf)
	ar = aq + -1
aR:
	cW = 2
	cX = bf + 1
	if cT+-1 != cX {
		P = P + cW
		aq = ar
		bf = cX
		bg = bg + cW
		goto aP
	}
	cY = 1
	dZ = i(j(e) + j(cY))
	*H(p.Add(a, base.MemoryEA(m, v(u(l10+ap<<(uint(cY)%32))), 0, 2))) = h(dZ)
	if ar == E {
		goto aS
	}
	cZ = 0
	bh = cZ
	Q = cZ
aT:
	c0 = 1
	c1 = i(*T(p.Add(a, base.MemoryEA(m, v(u(ao+Q<<(uint(c0)%32))), 0, 2))))
	if c1 < c0 {
		c5 = bh
		goto aU
	}
	bi = bh
	c2 = 0
aV:
	*B(p.Add(a, base.MemoryEA(m, v(u(F+bi)), 0, 1))) = b(Q)
	c3 = bi
aW:
	as = (c3 + be) & E
	if u(ar) < u(as) {
		c3 = as
		goto aW
	}
	c4 = c2 + 1
	if c4 != c1 {
		bi = as
		c2 = c4
		goto aV
	}
	c5 = as
aU:
	if base.B2i32(Q == l) == 0 {
		bh = c5
		Q = Q + 1
		goto aT
	}
	goto aF
aN:
	cT = bc
	goto aO
aQ:
	dY = cU + cV
	*H(p.Add(a, base.MemoryEA(m, v(u(P+2)), 0, 2))) = h(dY)
	ar = aq
	goto aR
aS:
	c6 = 0
	at = c6
	au = c6
	aD = 0
aX:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(F)+j(e))+au)), 0, 8))) = aD
	bj = i(*T(p.Add(a, base.MemoryEA(m, v(u(ao+at<<1)), 0, 2))))
	if bj < 9 {
		goto aY
	}
	bk = 8
aZ:
	*J(p.Add(a, base.MemoryEA(m, v(u(l10+i(j(e)+j(l<<1))+au+bk+4)), 0, 8))) = aD
	c7 = bk + 8
	if c7 < bj {
		bk = c7
		goto aZ
	}
aY:
	if base.B2i32(at == l) == 0 {
		at = at + 1
		au = au + bj
		aD = aD + 72340172838076673
		goto aX
	}
	goto aD
aH:
	dg = ap
	goto aI
aM:
	ay = base.I32_extend16_s(bn)
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = G - ay
	dj = s + -31 + base.I32_clz(ay+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4))) = dj<<16 - ay<<(uint(dj)%32)
	bo = G + ay
	goto k
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4))) = dh + 65536
	bo = G
	goto k
j:
	*I(p.Add(a, v(u(l0))+v(k[129]))) = do
	az = bb + cK
	bq = az + 12
	if u(a9) < u(bq) {
		goto a
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, v(u(l0))+v(k[130]))) = d6
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[131]))) = d7
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4592, 4))) = d8
	d9 = *I(p.Add(a, v(u(c))+140))
	br = a9 - bq
	dp = 31
	if u(br) < 4294836224 {
		goto a0
	}
	bs = dp
a1:
	if u(d9) < u(bs) {
		bu = 1
		goto c
	}
	bt = c + 144
	dq = bs + 1
a2:
	ea = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	if ea == 0 {
		goto a3
	}
	dr = 2
	ds = dq + -1
	if ds == 0 {
		bu = dr
		goto c
	}
	bt = bt + dr
	dq = ds
	goto a2
i:
	do = 1
	goto j
c:
	*I(p.Add(a, v(u(l0))+v(k[125]))) = bu
	bv = 0
a4:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4584+bv)), 0, 4)))
	if u(br) <= u(eb+-1) {
		goto a
	}
	dt = bv + 4
	if dt == 12 {
		goto A
	}
	bv = dt
	goto a4
a0:
	bs = base.I32_clz(br+131072) ^ dp
	goto a1
a3:
	bu = 1
	goto c
B:
	Fn65785(m, l1, 0, l3, l4, l5+aA, l6-aA, l8, l9)
	a = m.M
	w = bx
	goto b
}
func Fn66154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var l, n, al, am, o, an, ao, ap, aq, ar, d, as, b, f, at, au i
	var av, q, F, aw, r, ax, G, K, L, N, O, g, P, s, Q, R i
	var T, U, t, w, ay, az, aA, aB, e, c, aC, h, aD, aE, aF, x i
	var aG, y, aH, V, W, X, Y, Z, k, aa, z, ab, ac, ad, ae, A i
	var B, C, af, ag, aI, D, ah, ai, aJ, aj, ak, aK, E i
	var aL j
	l = base.I32_wrap_i64(l3)
	n = l & 7
	if n != 2 {
		goto h
	}
	al = Fn66155(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
h:
	o = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 10, 2))))
	if an&448 != 192 {
		goto i
	}
	if n == 1 {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		return ap
	}
a:
	return 0
b:
	return E
c:
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if aj == 0 {
		goto k
	}
	ak = l0 + aj
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = aK | base.I32_wrap_i64(l5)
k:
	E = 0
	goto b
d:
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if ah == 0 {
		E = D
		goto b
	}
	ai = l0 + ah
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ai))) = aJ | base.I32_wrap_i64(l5)
	return D
e:
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if af == 0 {
		E = C
		goto b
	}
	ag = l0 + af
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = aI | base.I32_wrap_i64(l5)
	return C
i:
	if n == 5 {
		goto l
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return az
j:
	ar = *I(p.Add(a, u(o)))
	d = l0 + ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = l1
	f = as
m:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f == at {
		goto n
	}
	q = f
o:
	F = q + 1
	*I(p.Add(a, u(d))) = F
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw+q<<3)), 0, 8))) = aL
	r = b + 8
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(ax) <= u(r) {
		D = r
		goto d
	}
	G = b + 9
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	L = K & 255
	if K <= -1 {
		goto p
	}
	t = G
	w = L
f:
	if w == l {
		b = t
		f = F
		goto m
	}
	C = r
	goto e
n:
	Fn66156(m, d, f, f+1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(d)))
	q = av
	goto o
p:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	O = L + N&255<<7 + -128
	if -1 < N {
		goto q
	}
	g = b + 11
	P = O
	s = 14
r:
	Q = -1
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 1))))
	T = i(j((R&255+Q)<<(uint(s)%32)) + j(P))
	if 0 <= R {
		t = g
		w = T
		goto f
	}
	U = s + 7
	if U == 35 {
		goto c
	}
	g = g + 1
	P = T
	s = U
	goto r
q:
	t = b + 10
	w = O
	goto f
l:
	aB = *I(p.Add(a, u(o)))
	e = l0 + aB
	c = l1
s:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if h != aD {
		x = h
		goto t
	}
	Fn66157(m, e, h, h+1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(e)))
	x = aF
t:
	*I(p.Add(a, u(e))) = x + 1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+x<<2)), 0, 4))) = aC
	y = c + 4
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(aH) <= u(y) {
		D = y
		goto d
	}
	V = c + 5
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	X = W & 255
	if W <= -1 {
		goto u
	}
	A = V
	B = X
g:
	if B == l {
		c = A
		goto s
	}
	C = y
	goto e
u:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	Z = X + Y&255<<7 + -128
	if -1 < Y {
		goto v
	}
	k = c + 7
	aa = Z
	z = 14
w:
	ab = -1
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 1))))
	ad = i(j((ac&255+ab)<<(uint(z)%32)) + j(aa))
	if 0 <= ac {
		A = k
		B = ad
		goto g
	}
	ae = z + 7
	if ae == 35 {
		goto c
	}
	k = k + 1
	aa = ad
	z = ae
	goto w
v:
	A = c + 6
	B = Z
	goto g
}
func Fn66155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var N, b, O, P, q, Q, r, s, t, w, c, g, x, y, h, z i
	var A, C, d, R, D, E, k, l, T, U, n, o, V, F, W, X i
	var Y, Z, e, G, J, aa, K, L, ab, f i
	_ = R
	N = m.G0
	b = N - 16
	m.G0 = b
	if l3&7 == 2 {
		goto d
	}
	O = Fn66154(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
b:
	m.G0 = b + 16
	return f
d:
	q = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 10, 2))))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	s = r & 255
	if r < 0 {
		goto e
	}
	n = l1 + 1
	o = s
f:
	V = *I(p.Add(a, u(q)))
	F = l0 + V
	if Q&448 != 192 {
		goto g
	}
	W = Fn66158(m, l2, n, o, F)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = W
h:
	if e != 0 {
		goto i
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if G == 0 {
		goto j
	}
	J = l0 + G
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(J))) = aa | base.I32_wrap_i64(l5)
j:
	f = 0
	goto b
a:
	return 0
e:
	t = b + 8
	w = s
	c = l1 + 2
	g = 7
k:
	x = -1
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 1))))
	h = i(j((y&255+x)<<(uint(g)%32)) + j(w))
	if 0 <= y {
		k = h
		l = c
		goto c
	}
	z = g + 7
	if z != 28 {
		w = h
		c = c + 1
		g = z
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(A) <= 7 {
		goto l
	}
	C = 0
	k = C
	l = C
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = k
	*I(p.Add(a, u(t))) = l
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	U = *I(p.Add(a, v(u(b))+8))
	n = U
	o = T
	goto f
l:
	d = h + A<<28 + -268435456
	R = base.B2i32(2147483631 < u(d))
	if 2147483631 < u(d) {
		goto m
	}
	D = d
n:
	if 2147483631 < u(d) {
		goto o
	}
	E = l1 + 5
p:
	k = D
	l = E
	goto c
m:
	D = 0
	goto n
o:
	E = 0
	goto p
g:
	Y = Fn66159(m, l2, n, o, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto h
i:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if K == 0 {
		f = e
		goto b
	}
	L = l0 + K
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(L))) = ab | base.I32_wrap_i64(l5)
	f = e
	goto b
}
func Fn66392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, aE, aF, o, F, q, r, aG, S, T, G, g, aH, aI, J, e i
	var K, s, t, c, aJ, V, aK, aL, W, aM, X, aN, k, aO, Y, w i
	var aP, Z, x, aa, aQ, aR, ab, ac, ad, y, l, L, ae, af, d, aS i
	var aT, aU, ag, aV, ah, aW, n, ai, aj, ak, al, am, an, ao, ap, z i
	var f, aX, aY, aZ, a0, a1, a2, aq, ar, j, N, A, C, a3, D, as i
	var a4, at, E, a5, a6, au, av, aw, ax, O, P, a7, ay, az, aA, aB i
	var Q, aC, a8, a9, aD, ba, bb, bc i
	_ = aI
	R = 0
	if l2 == R {
		o = R
		goto g
	}
	aE = 4
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	o = base.B2i32(aF&-3 == aE)
g:
	F = l1 + 12
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	r = i(*B(p.Add(a, v(u(l1))+10)))
	aG = i(*B(p.Add(a, v(u(l1))+9)))
	if aG != 0 {
		goto h
	}
	if r == q {
		goto c
	}
	S = 2
	T = l0 + 4
	G = F + r<<(uint(S)%32)
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if o != 0 {
		goto j
	}
	aH = 4
	aI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(aH)))
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	s = i(*B(p.Add(a, v(u(e))+10)))
	t = K - s
	if u(t) < 6 {
		goto k
	}
	c = Fn9012(m, 36)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 4
	V = 0
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if aK != 3 {
		W = V
		goto l
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))))
	W = aL + 1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	aM = 3
	*B(p.Add(a, v(u(c))+8)) = b(aM)
	*I(p.Add(a, u(l0))) = c
	X = *I(p.Add(a, u(g)))
	aN = 256
	*H(p.Add(a, v(u(c))+10)) = h(aN)
	*B(p.Add(a, v(u(c))+9)) = b(W)
	*I(p.Add(a, u(c))) = X
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		goto m
	}
	am = c
	an = T
	ao = V
	ap = X
	z = e
n:
	f = Fn9012(m, 36)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(f))) = aY + ap
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9, 1))))
	a0 = 512
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 10, 2))) = h(a0)
	a1 = aZ + 1
	*B(p.Add(a, v(u(f))+9)) = b(a1)
	a2 = 3
	*B(p.Add(a, v(u(f))+8)) = b(a2)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = am
	*I(p.Add(a, v(u(f))+12)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = f
	au = ao
o:
	av = au + 2
p:
	aw = av << 2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aw)), 0, 4)))
	if ax == 0 {
		goto q
	}
	O = ax
	P = T + aw
r:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = a7 + J
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if ay != 0 {
		O = ay
		P = P + 4
		goto r
	}
q:
	az = G + 4
	if az != F+q<<(uint(S)%32) {
		G = az
		goto i
	}
c:
	if l2 == 0 {
		goto b
	}
	if o == 0 {
		goto s
	}
	if l1 == 0 {
		goto b
	}
	Fn9018(m, l1, 36)
	a = m.M
	return
h:
	if r == q {
		goto c
	}
	aA = 2
	aB = r << (uint(aA) % 32)
	Q = F + aB
	aC = q<<(uint(aA)%32) - aB
t:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn66392(m, l0, a8, o)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aD = aC + -4
	if aD != 0 {
		Q = Q + 4
		aC = aD
		goto t
	}
	goto c
d:
	if A != 0 {
		goto u
	}
	E = N
e:
	a5 = E + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))) = b(a5)
	a6 = *I(p.Add(a, u(j)))
	*I(p.Add(a, u(j))) = a6 + J
	*I(p.Add(a, base.MemoryEA(m, v(u(j+E&255<<2)), 12, 4))) = aq
	au = ar
	goto o
m:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	ac = i(*B(p.Add(a, v(u(k))+10)))
	ad = ab - ac
	if 6 <= u(ad) {
		goto v
	}
	aq = c
	ar = 0
	j = k
	N = ab
	A = ac
	C = ad
	goto d
k:
	if s != 0 {
		goto w
	}
	x = K
f:
	aa = 1
	aQ = x + aa
	*B(p.Add(a, v(u(e))+11)) = b(aQ)
	aR = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = aR + J
	*I(p.Add(a, base.MemoryEA(m, v(u(e+x&255<<2)), 12, 4))) = g
	av = aa
	goto p
a:
	return
w:
	aO = 0
	*B(p.Add(a, v(u(e))+10)) = b(aO)
	if K == s {
		x = t
		goto f
	}
	Y = t
	w = e + 12
x:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(w+s<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = aP
	Z = Y + -1
	if Z != 0 {
		Y = Z
		w = w + 4
		goto x
	}
	x = t
	goto f
v:
	y = c
	l = l0 + 8
	L = 0
	ae = c + 9
	af = k
y:
	d = Fn9012(m, 36)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 4
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 1))))
	if aT != 3 {
		ag = 0
		goto z
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	ag = aU + 1
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = y
	aV = 3
	*B(p.Add(a, v(u(d))+8)) = b(aV)
	ah = *I(p.Add(a, u(y)))
	aW = 256
	*H(p.Add(a, v(u(d))+10)) = h(aW)
	*B(p.Add(a, v(u(d))+9)) = b(ag)
	*I(p.Add(a, u(d))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto A
	}
	ai = L + 1
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	ak = i(*B(p.Add(a, v(u(n))+10)))
	al = aj - ak
	if 6 <= u(al) {
		y = d
		l = l + 4
		L = ai
		ae = d + 9
		af = n
		goto y
	}
	aq = d
	ar = ai
	j = n
	N = aj
	A = ak
	C = al
	goto d
A:
	am = d
	an = l
	ao = L + 1
	ap = ah
	z = af
	goto n
u:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 10, 1))) = b(a3)
	if N == A {
		E = C
		goto e
	}
	D = j + 12
	as = C
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D+A<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = a4
	at = as + -1
	if at != 0 {
		D = D + 4
		as = at
		goto B
	}
	E = C
	goto e
b:
	return
s:
	ba = 4
	bb = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(ba)))
	if bb&-7 != 0 {
		goto b
	}
	Fn66381(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn66551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aQ, aq, x, y, L, ar, as, Y, c, g, o, Z, N, l, at i
	var z, q, O, au, A, aR, P, av, Q, aw, aa, ax, ab, C, ay, ac i
	var s, r, t, ad, ae, af, az, aA, aB, R, D, S, E, T, U, aC i
	var V, aD, ag, aE, ah, ai, aF, aG, f, n, W, d, X, k, aS, aT i
	var aU, aV, aH, aW, aI, aX, aY, w, F, aj, ak, aJ, aK, aL, al, am i
	var an, aZ, aM, aN, ao, ap, aO, aP, e, G i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	K = -1
	if l0 == 0 {
		G = K
		goto b
	}
	if l3 < 0 {
		G = K
		goto b
	}
	if l3 != 0 {
		goto j
	}
	if l2 != 1 {
		G = K
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aQ != 0 {
		goto k
	}
	aq = 0
l:
	return aq
b:
	return G
j:
	if l2 == 0 {
		G = K
		goto b
	}
	x = l1 + l3
	y = l0 + l2
	L = x + -7
	ar = y + -4
	as = x + -12
	Y = y + -15
	c = l1
	g = l0
c:
	o = g + 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	N = i(u(Z) >> 4)
	if N == 15 {
		goto m
	}
	if u(y+-16) <= u(o) {
		goto f
	}
	if u(x+-32) < u(c) {
		goto f
	}
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(g+9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = a1
	l = c + N
	at = o + N
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))))
	q = l - z
	O = at + 2
	au = 15
	A = Z & au
	if A == au {
		R = q
		D = O
		S = A
		E = l
		T = z
		goto d
	}
	if u(z) < 8 {
		R = q
		D = O
		S = A
		E = l
		T = z
		goto d
	}
	if u(q) < u(l1) {
		f = q
		n = O
		W = A
		d = l
		X = z
		goto e
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = a3
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 2))) = h(aR)
	c = l + A + 4
	g = O
	goto c
k:
	aq = -1
	goto l
a:
	G = e ^ -1 + l0
	goto b
g:
	e = V + 1
	goto a
e:
	if u(f) < u(l1) {
		e = n
		goto a
	}
	k = d + W + 4
	if 7 < u(X) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, u(d))) = b(aS)
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	*B(p.Add(a, v(u(d))+1)) = b(aT)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	*B(p.Add(a, v(u(d))+2)) = b(aU)
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	*B(p.Add(a, v(u(d))+3)) = b(aV)
	aH = X << 2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 14747088, 4)))
	aI = f + aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 14747120, 4)))
	w = aI - aY
o:
	F = d + 8
	if u(k) <= u(as) {
		goto p
	}
	if u(x+-5) < u(k) {
		e = n
		goto a
	}
	if u(L) <= u(F) {
		aL = w
		al = F
		goto q
	}
	aj = F
	ak = w
r:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = a6
	aJ = 8
	aK = aj + aJ
	if u(aK) < u(L) {
		aj = aK
		ak = ak + aJ
		goto r
	}
	aL = w + (L - F)
	al = L
q:
	if u(k) <= u(al) {
		c = k
		g = n
		goto c
	}
	am = aL
	an = al
s:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(aZ)
	aM = 1
	aN = an + aM
	if u(aN) < u(k) {
		am = am + aM
		an = aN
		goto s
	}
	c = k
	g = n
	goto c
d:
	if S != 15 {
		f = R
		n = D
		W = S
		d = E
		X = T
		goto e
	}
	U = D + 1
	if u(U) <= u(ar) {
		goto t
	}
	e = U
	goto a
h:
	t = c + s
	if u(as) < u(t) {
		goto u
	}
	ad = r + s
	if u(ad) <= u(y+-8) {
		goto v
	}
u:
	if r+s != y {
		e = r
		goto a
	}
	if u(x) < u(t) {
		e = r
		goto a
	}
	if s == 0 {
		goto w
	}
	base.MemoryCopy(m, c, r, s)
w:
	return t - l1
f:
	s = N
	r = o
	goto h
m:
	if !(u(o) < u(Y)) {
		e = o
		goto a
	}
	P = g + 2
	if !(u(P) <= u(Y)) {
		e = P
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if av == 255 {
		goto x
	}
	C = P
	ay = av
y:
	ac = ay + 15
	if u(c^-1) < u(ac) {
		e = C
		goto a
	}
	if u(C^-1) < u(ac) {
		e = C
		goto a
	}
	s = ac
	r = C
	goto h
i:
	e = Q + 1
	goto a
x:
	Q = P
	aw = 255
z:
	aa = Q + 1
	if u(Y) < u(aa) {
		goto i
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	ab = aw + ax
	if ab < 0 {
		goto i
	}
	if ax == 255 {
		Q = aa
		aw = ab
		goto z
	}
	C = aa
	ay = ab
	goto y
v:
	ae = c
	af = r
A:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = a4
	az = 8
	aA = ae + az
	if u(aA) < u(t) {
		ae = aA
		af = af + az
		goto A
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	R = t - aB
	D = ad + 2
	S = Z & 15
	E = t
	T = aB
	goto d
t:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aC == 255 {
		goto B
	}
	ai = U
	aF = aC
C:
	aG = aF + 15
	if u(E^-1) < u(aG) {
		e = ai
		goto a
	}
	f = R
	n = ai
	W = aG
	d = E
	X = T
	goto e
B:
	V = U
	aD = 255
D:
	ag = V + 1
	if u(ar) < u(ag) {
		goto g
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	ah = aD + aE
	if ah < 0 {
		goto g
	}
	if aE == 255 {
		V = ag
		aD = ah
		goto D
	}
	ai = ag
	aF = ah
	goto C
n:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = a5
	w = f + 8
	goto o
p:
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = a7
	if u(W) < 13 {
		c = k
		g = n
		goto c
	}
	ao = w + 8
	ap = d + 16
E:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = a8
	aO = 8
	aP = ap + aO
	if u(aP) < u(k) {
		ao = ao + aO
		ap = aP
		goto E
	}
	c = k
	g = n
	goto c
}
