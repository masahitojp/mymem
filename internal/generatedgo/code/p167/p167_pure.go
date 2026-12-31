package p167

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p166"
	"sync/atomic"
	p "unsafe"
)

func Fn4445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, w, x, y, q, z, A, r, B, C, D, n, c, d, l i
	var e, f, E, F, G, H, J, K, L, N, O, P, Q, R, S, T i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, g, h, j, k, au, av, aw i
	var s, ax, ay, az, aA, aB, aC, t, aD i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn3731(m, 100, 530216, 81)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn2573(m, 530216, 129, 300604)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = 0
	Fn2574(m, 6, 524294, q, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return 0
e:
	A = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), u(A))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	r = Fn3507(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = r
	if r != 0 {
		goto f
	}
	Fn4447(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	n = 0
	c = n
	d = n
	l = o
	e = n
	f = n
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	switch E {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	default:
		g = c
		h = d
		j = e
		k = f
	}
a:
	c = g
	d = h
	l = l + 8
	e = j
	f = k
	goto g
h:
	if d != 3 {
		goto c
	}
	if c != 3 {
		goto c
	}
	if 1 < u(f) {
		goto c
	}
	if e&-3 == 0 {
		goto B
	}
c:
	Fn4447(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Fn2573(m, 530216, 268, 300604)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	s = 0
	Fn2574(m, 6, 193, s, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	return 0
A:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if as != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+96)) = at
	g = c
	h = d
	j = e
	k = f
	goto a
z:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if aq != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+92)) = ar
	g = c
	h = d
	j = e
	k = f
	goto a
y:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if ao != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+88)) = ap
	g = c
	h = d
	j = e
	k = f
	goto a
x:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if am != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+84)) = an
	g = c
	h = d
	j = e
	k = f
	goto a
w:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if ak != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+80)) = al
	g = c + 1
	h = d
	j = e
	k = f
	goto a
v:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if ai != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+76)) = aj
	g = c
	h = d
	j = e
	k = f
	goto a
u:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if ag != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+72)) = ah
	g = c
	h = d
	j = e
	k = f
	goto a
t:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if ae != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+68)) = af
	g = c
	h = d
	j = e
	k = f
	goto a
s:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if ac != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+64)) = ad
	g = c
	h = d
	j = e
	k = f
	goto a
r:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if aa != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+60)) = ab
	g = c
	h = d
	j = e + 1
	k = f
	goto a
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if Y != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+56)) = Z
	g = c
	h = d
	j = e + 1
	k = f
	goto a
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if W != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = X
	g = c
	h = d
	j = e
	k = f + 1
	goto a
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if T != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = V
	g = c
	h = d
	j = e
	k = f
	goto a
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if R != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = S
	g = c
	h = d
	j = e
	k = f
	goto a
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if P != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = Q
	g = c
	h = d + 1
	j = e
	k = f
	goto a
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if N != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = O
	g = c
	h = d + 1
	j = e
	k = f
	goto a
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if K != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+32)) = L
	g = c
	h = d + 1
	j = e
	k = f
	goto a
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if H != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = J
	g = c + 1
	h = d
	j = e
	k = f
	goto a
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if F != 0 {
		g = c
		h = d
		j = e
		k = f
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = G
	g = c + 1
	h = d
	j = e
	k = f
	goto a
B:
	if l2 == 0 {
		goto d
	}
	ay = Fn3937(m, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto d
	}
	Fn4447(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Fn2573(m, 530216, 274, 300604)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	t = 0
	Fn2574(m, 6, 786691, t, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	return 0
d:
	*I(p.Add(a, u(b))) = l2
	return b
}
func Fn7882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var ah, o, E, F, ai, G, aj, H, ak, K, al, t, L, am, an, N i
	var g, ao, O, ap, P, aq, ar, as, at, Q, w, R, h, au, S, av i
	var aw, T, ax, ay, az, aA, aB, aC, x, e, aD, V, q, r, s, aE i
	var c, aF, W, y, aG, aH, X, z, aI, aJ, d, Y, aK, Z, A, C i
	var aa, aL, aM, ab, f, aN, ac, aO, l, ad, aP, aQ, D, aR, aS, aT i
	var ae, aU, aV, af, b i
	var n, ag j
	_, _, _, _, _, _, _ = ar, as, aw, az, aK, aS, aV
	ah = m.G0
	o = ah - 16
	m.G0 = o
	if l3&1310976 != 0 {
		goto c
	}
	E = 3
	F = l3 & E
	if F == E {
		goto c
	}
	if F == 0 {
		goto c
	}
	if l3&16 == 0 {
		goto k
	}
c:
	ai = m.G1
	G = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+G)), 0, 4))) = G
	b = -1
a:
	m.G0 = o + 16
	return b
k:
	if l2 == 0 {
		goto l
	}
	if l2&4 == 0 {
		goto m
	}
l:
	aj = m.G1
	H = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+H)), 0, 4))) = H
	b = -1
	goto a
m:
	if l1 == 0 {
		ak = m.G1
		K = 28
		*I(p.Add(a, base.MemoryEA(m, v(u(ak+K)), 0, 4))) = K
		b = -1
		goto a
	}
	if !(u(l1) < 2147483647) {
		al = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(al+28)), 0, 4))) = 48
		b = -1
		goto a
	}
	t = l3 & 32
	if t != 0 {
		goto e
	}
	L = -1
	if L < l4 {
		goto n
	}
	am = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(am+28)), 0, 4))) = 8
	b = L
	goto a
e:
	g = (l1 + 65535) & -65536
	if u(l1) <= u(g) {
		goto o
	}
	ao = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+28)), 0, 4))) = 48
	b = -1
	goto a
n:
	if l5&-9223372036854710273 == 0 {
		goto e
	}
	an = m.G1
	N = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(an+N)), 0, 4))) = N
	b = -1
	goto a
o:
	O = 17639936
	ap = i(*B(p.Add(a, base.MemoryEA(m, 17639936, 0, 1))))
	if ap&15 != 0 {
		goto p
	}
	P = 0
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aq == P {
		goto q
	}
p:
	ar = Fn9547(m, O, 0)
	a = m.M
q:
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17639964, 4)))
	Q = at + 2
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17639968, 4)))
	if u(Q) <= u(w) {
		goto r
	}
	if w != 0 {
		goto s
	}
	R = 16
t:
	h = R
u:
	if u(h) < u(Q) {
		h = h << 1
		goto u
	}
	au = *I(p.Add(a, k[0]))
	S = Fn9061(m, au, h*48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	if S == 0 {
		goto v
	}
	aw = 0
	*I(p.Add(a, k[1])) = h
	*I(p.Add(a, k[0])) = S
r:
	if t != 0 {
		goto w
	}
	T = 2
x:
	ax = Fn7883(m, g, T, l2, l3, o+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	if ax == 0 {
		goto y
	}
v:
	az = Fn9550(m, 17639936)
	a = m.M
	aA = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+28)), 0, 4))) = 48
	b = -1
	goto a
y:
	aB = 0
	aC = *I(p.Add(a, k[0]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aC+x*48)), 0, 4)))
	if t != 0 {
		goto b
	}
	aD = m.G1
	V = aD + 28
	q = e
	r = g
	s = aB
	n = l5
z:
	aE = m.G0
	c = aE - 48
	m.G0 = c
	if -1 < n {
		goto A
	}
	aF = m.G1
	W = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+W)), 0, 4))) = W
	d = -1
f:
	m.G0 = c + 48
	if -1 < d {
		goto B
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if Y == 27 {
		Z = q
		A = r
		C = s
		ag = n
		goto g
	}
	Fn7884(m, e, e+g)
	a = m.M
	aK = Fn9550(m, 17639936)
	a = m.M
	*I(p.Add(a, u(V))) = Y
	b = -1
	goto a
s:
	R = w << 1
	goto t
d:
	return 0
w:
	T = 1
	goto x
h:
	aT = m.G1
	ae = aT + 28
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	Fn7884(m, e, e+g)
	a = m.M
	aV = Fn9550(m, 17639936)
	a = m.M
	if f != 0 {
		goto C
	}
	af = 48
D:
	*I(p.Add(a, u(ae))) = af
	b = -1
	goto a
b:
	aS = Fn9550(m, 17639936)
	a = m.M
	b = e
	goto a
i:
	aL = 0
	aM = *I(p.Add(a, k[0]))
	ab = aM + x*48
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4))) = aa
	*J(p.Add(a, v(u(ab))+32)) = l5
	if l2&2 == aL {
		goto b
	}
	if l3&1 == 0 {
		goto b
	}
	f = Fn9055(m, 8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	if f == 0 {
		goto h
	}
	ac = 0
	aO = m.G0
	l = aO - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = ac
	ad = Fn9148(m, l4, l+12)
	a = m.M
	if ad == ac {
		goto E
	}
	aP = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aP+28)), 0, 4))) = ad
	D = -1
F:
	m.G0 = l + 16
	if D < 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 1
	*I(p.Add(a, u(f))) = D
	aR = *I(p.Add(a, k[0]))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+x*48)), 24, 4))) = f
	goto b
G:
	aa = C
	goto i
g:
	if A != 0 {
		q = Z
		r = A
		s = C
		n = ag
		goto z
	}
	goto G
B:
	if d == 0 {
		aa = s
		goto i
	}
	Z = q + d
	A = r - d
	C = d + s
	ag = n + base.I64_extend_i32_u(d)
	goto g
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = r
	*I(p.Add(a, v(u(c))+40)) = q
	y = Fn9124(m, l4, c+40, 1, n, c+36)
	a = m.M
	if y == 0 {
		goto H
	}
	if y != 76 {
		z = y
		goto j
	}
	aG = Fn9120(m, l4, c+8)
	a = m.M
	if aG != 0 {
		z = 76
		goto j
	}
	aH = i(*B(p.Add(a, v(u(c))+16)))
	if aH&2 != 0 {
		goto I
	}
	X = 8
J:
	z = X
j:
	aI = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+28)), 0, 4))) = z
	d = -1
	goto f
H:
	aJ = *I(p.Add(a, v(u(c))+36))
	d = aJ
	goto f
I:
	X = 70
	goto J
E:
	aQ = *I(p.Add(a, v(u(l))+12))
	D = aQ
	goto F
C:
	af = aU
	goto D
}
func Fn8002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, b, c, f, g, h, k, l, n i
	var o, q, r j
	_ = g
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	c = Fn9036(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = q
	g = Fn7998(m, c, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn9040(m, c, 9685964, 3547)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn9697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, ac, b, ad, h, ae, l, af, ag, ah, ai, c, aj, ak, n, R i
	var al, o, S, am, q, r, an, s, T, e, U, t, V, d, ao, ap i
	var w, W, aq, x, X, ar, y, z, as, A, Y, f, Z, C, aa, D i
	var at, E, F, au, G, H, av, aw, ax, ay, az, K, aA, L, N, aB i
	var O, P, aC, aD, aE, aF, aG, aH, ab, aI, aJ, aK, aL, aM, g i
	var aN, aO j
	_, _, _, _, _, _ = av, ay, aC, aF, aJ, aL
	Q = 0
	ac = m.G0
	b = ac - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l0
	ad = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = ad
	h = Fn14657(m, Q, b+40, Q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if l == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	if af == 0 {
		goto c
	}
	ag = *I(p.Add(a, u(l)))
	if ag == 0 {
		goto g
	}
c:
	ah = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if ai != 0 {
		g = ah
		goto b
	}
	c = Fn9626(m, b+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	R = Fn64572(m, ak, 65536, n, n)
	a = m.M
	if R == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 1
h:
	al = *I(p.Add(a, u(c)))
	o = 0
	S = Fn64572(m, al, 2, o, o)
	a = m.M
	if S == o {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 10186
i:
	am = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, am, 512, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 6
	*I(p.Add(a, u(r))) = 224781
j:
	an = *I(p.Add(a, u(c)))
	s = 0
	T = Fn64572(m, an, 128, s, s)
	a = m.M
	if T == s {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 7396
k:
	e = 26
l:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 1))))
	if U == 47 {
		goto d
	}
	if U == 92 {
		goto d
	}
	t = -1
	V = e + t
	if V != t {
		e = V
		goto l
	}
	K = t
m:
	aA = *I(p.Add(a, u(c)))
	L = 0
	N = Fn64572(m, aA, 64, L, L)
	a = m.M
	if N == L {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 25 - K
	*I(p.Add(a, u(N))) = K + 517038
n:
	aB = *I(p.Add(a, u(c)))
	O = 0
	P = Fn64572(m, aB, 256, O, O)
	a = m.M
	if P == O {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 25
	*I(p.Add(a, u(P))) = 394881
o:
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = l1
	aC = Fn9627(m, c, 10186, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto p
	}
	aJ = Fn9629(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 1
b:
	m.G0 = b + 48
	return g
q:
	aL = Fn9629(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = 1
	goto b
g:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = h
	ab = 0
	Fn26325(m, ab, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = ab
	goto b
d:
	K = e
	goto m
f:
	d = Fn9626(m, b+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = 0
	W = Fn64572(m, ap, 65536, w, w)
	a = m.M
	if W == w {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 1
r:
	aq = *I(p.Add(a, u(d)))
	x = 0
	X = Fn64572(m, aq, 2, x, x)
	a = m.M
	if X == x {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10077
s:
	ar = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, ar, 512, y, y)
	a = m.M
	if z == y {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 6
	*I(p.Add(a, u(z))) = 224781
t:
	as = *I(p.Add(a, u(d)))
	A = 0
	Y = Fn64572(m, as, 128, A, A)
	a = m.M
	if Y == A {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 7391
u:
	f = 26
v:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 1))))
	if Z == 47 {
		goto e
	}
	if Z == 92 {
		goto e
	}
	C = -1
	aa = f + C
	if aa != C {
		f = aa
		goto v
	}
	D = C
w:
	at = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, at, 64, E, E)
	a = m.M
	if F == E {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 25 - D
	*I(p.Add(a, u(F))) = D + 517038
x:
	au = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, au, 256, G, G)
	a = m.M
	if H == G {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 25
	*I(p.Add(a, u(H))) = 394881
y:
	*I(p.Add(a, u(b))) = l0
	av = Fn9627(m, d, 10077, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto z
	}
	goto q
a:
	return 0
e:
	D = f
	goto w
z:
	ax = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = Fn9629(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
p:
	aE = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = Fn9629(m, c)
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
}
func Fn13134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, R, c, t, w, S, x, T, U, V, W, X, Y, Z, aa, ab i
	var ac, y, ad, z, ae, af, ag, ah, f, ai, aj, ak, al, am, A, an i
	var C, ao, ap, aq, ar, g, e, d, as, at, au, av, aw, ax, l, D i
	var ay, n, o, q, E, F, G, H, J, r, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, K, L, s, aK, aL, aM, aN, N, aO, aP, O i
	var aQ, aR, P, aS, aT, Q, aU i
	var aV j
	_, _, _, _ = ag, aq, aA, aF
	h = 0
	R = m.G0
	c = R - 560
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 1))) = b(h)
	t = 256
	*I(p.Add(a, v(u(c))+296)) = t
	*I(p.Add(a, v(u(c))+288)) = h
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	*I(p.Add(a, v(u(c))+292)) = w
	*I(p.Add(a, v(u(c))+284)) = c + 301
	*B(p.Add(a, v(u(c))+24)) = b(h)
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+8)) = c + 25
	*I(p.Add(a, v(u(c))+12)) = h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	x = *I(p.Add(a, v(u(l0))+120))
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	switch T + -1 {
	case 0:
		goto i
	case 1:
		goto n
	default:
		g = l5
		e = l4
	}
d:
	if x != 0 {
		goto o
	}
	d = S
p:
	if l5 == 0 {
		goto j
	}
	if d == 0 {
		goto j
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if as == 0 {
		goto e
	}
	if l3&128 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if at == 0 {
		goto b
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 660, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
	l = Fn9478(m, e)
	a = m.M
	if l1 == 0 {
		goto c
	}
	if l3&16 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1072, 4)))
	if D == 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1076, 4)))
	if ay != l {
		goto c
	}
	n = 0
	if l == n {
		r = n
		goto k
	}
	o = e
	q = D
	E = l
q:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F != G {
		goto r
	}
	H = 1
	J = E + -1
	if J != 0 {
		o = o + H
		q = q + H
		E = J
		goto q
	}
	r = n
k:
	if r == 0 {
		goto b
	}
c:
	Fn26873(m, l1, l2, e, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9813(m, l2, 46)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	if l3&256 != 0 {
		goto l
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aC == 0 {
		goto l
	}
	aD = Fn9478(m, g)
	a = m.M
	Fn26873(m, l1, l2, g, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9813(m, l2, 46)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
	aH = Fn9478(m, d)
	a = m.M
	Fn26873(m, l1, l2, d, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	aR = i(*B(p.Add(a, v(u(c))+24)))
	if aR != 1 {
		goto s
	}
	P = 0
	*I(p.Add(a, v(u(c))+20)) = P
	*B(p.Add(a, v(u(c))+24)) = b(P)
	aS = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aS)
	a = m.M
s:
	aT = i(*B(p.Add(a, v(u(c))+300)))
	if aT != 1 {
		goto t
	}
	Q = 0
	*I(p.Add(a, v(u(c))+296)) = Q
	*B(p.Add(a, v(u(c))+300)) = b(Q)
	aU = *I(p.Add(a, v(u(c))+284))
	Fn9058(m, aU)
	a = m.M
t:
	m.G0 = c + 560
	return
a:
	aM = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aN != 1 {
		goto u
	}
	N = 0
	*I(p.Add(a, v(u(c))+20)) = N
	*B(p.Add(a, v(u(c))+24)) = b(N)
	aO = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aO)
	a = m.M
u:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 1))))
	if aP != 1 {
		goto v
	}
	O = 0
	*I(p.Add(a, v(u(c))+296)) = O
	*B(p.Add(a, v(u(c))+300)) = b(O)
	aQ = *I(p.Add(a, v(u(c))+284))
	Fn9058(m, aQ)
	a = m.M
v:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return
i:
	if l3&256 != 0 {
		f = l5
		goto g
	}
	if l5 == 0 {
		f = l5
		goto g
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if Y == 0 {
		f = l5
		goto g
	}
	Z = Fn9478(m, l5)
	a = m.M
	aa = *I(p.Add(a, k[3]))
	ab = Fn28756(m, c+8, l5, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto f
	}
	y = Fn11009(m, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *I(p.Add(a, k[3]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, z, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = y
g:
	if l3&128 != 0 {
		goto h
	}
	if l4 == 0 {
		goto h
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if ai == 0 {
		goto h
	}
	aj = Fn9478(m, l4)
	a = m.M
	ak = *I(p.Add(a, k[3]))
	al = Fn28756(m, c+284, l4, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto f
	}
	A = Fn11009(m, c+284)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *I(p.Add(a, k[3]))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, C, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = f
	e = A
	goto d
n:
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 660, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		g = l5
		e = l4
		goto d
	}
	goto i
h:
	g = f
	e = l4
	goto d
o:
	d = x
	goto p
m:
	aK = Fn9478(m, s)
	a = m.M
	Fn26873(m, l1, l2, s, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
e:
	K = *I(p.Add(a, v(u(l0))+56))
	if K != 0 {
		goto w
	}
	L = 449035
x:
	s = L
	goto m
j:
	if d == 0 {
		goto e
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aJ != 0 {
		s = d
		goto m
	}
	goto e
r:
	r = F - G
	goto k
w:
	L = K
	goto x
}
func Fn16313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, c, d, l, e, n, o, q, r, s, t, w, g, x, y, z i
	var A, C, D, E, F, G, h, H, K, L, N, O, f, P, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	_, _ = at, aD
	k = m.G0
	c = k - 96
	m.G0 = c
	d = Fn9782(m, c+84, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = Fn9782(m, c+72, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if o < 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = q
	aL = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aL
i:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if w < 0 {
		goto j
	}
	g = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4))) = x
	aM = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aM
k:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if C < 0 {
		goto l
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = D
	aN = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aN
m:
	h = c + 44
	H = i(*S(p.Add(a, v(u(c))+11)))
	if H < 0 {
		goto n
	}
	aO = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aO
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = K
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 0
	f = Fn9012(m, 44)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 1))) = b(Q)
	*I(p.Add(a, u(f))) = 9975208
	Fn16303(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 32
	*I(p.Add(a, v(u(c))+60)) = f
	ak = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ak {
		goto q
	}
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
q:
	an = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < an {
		goto r
	}
	ao = *I(p.Add(a, v(u(c))+16))
	ap = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
r:
	aq = Fn16310(m, c+32, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	aD = Fn16309(m, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aF {
		goto t
	}
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
t:
	aI = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aI {
		goto u
	}
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
u:
	m.G0 = c + 96
	return aq
b:
	return 0
c:
	az = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aA {
		goto v
	}
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
a:
	av = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aw {
		goto w
	}
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
h:
	r = *I(p.Add(a, u(d)))
	s = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c+16, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
e:
	ag = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ah {
		goto x
	}
	ai = *I(p.Add(a, v(u(c))+16))
	aj = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
j:
	y = *I(p.Add(a, u(e)))
	z = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	goto k
f:
	ac = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ad {
		goto y
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto e
l:
	E = *I(p.Add(a, v(u(c))+16))
	F = *I(p.Add(a, v(u(c))+20))
	Fn7948(m, c+32, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	goto m
g:
	Y = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < Z {
		goto z
	}
	aa = *I(p.Add(a, v(u(c))+32))
	ab = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto f
n:
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, h, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	goto o
d:
	U = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < V {
		goto A
	}
	W = *I(p.Add(a, v(u(c))+44))
	X = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, W, X&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto g
p:
	T = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, f, 44)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto d
s:
	as = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn16309(m, c+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn18223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b9, c, ca, aR, cb, cc, cd, aS, ce, cf, cg, C, aT, ch, ci, cj i
	var aU, E, ac, ad, aV, l, aW, ck, cl, cm, cn, co, aX, cp, cq, cr i
	var cs, Q, aY, ct, aZ, cu, cv, q, cw, cx, cy, a0, cz, a1, cA, cB i
	var cC, cD, cE, a2, ae, cF, cG, e, cH, cI, af, cJ, a3, a4, x, ag i
	var o, f, cK, a5, cL, a6, t, g, a7, F, y, h, ah, ai, n, a8 i
	var a9, aj, ba, ak, bb, al, cM, cN, bc, bd, be, bf, bg, cO, r, bh i
	var s, bi, am, bj, an, cP, bk, bl, ao, cQ, bm, G, bn, cR, ap, aq i
	var cS, w, bo, ar, bp, bq, br, bs, bt, bu, bv, as, z, R, cT, bw i
	var bx, by, cU, at, bz, bA, bB, bC, au, H, bD, cV, av, aw, T, bE i
	var ax, bF, ay, az, cW, U, bG, aA, bH, bI, bJ, bK, bL, bM, aB, K i
	var L, A, bN, bO, cX, cY, bP, bQ, V, W, X, cZ, c0, bR, c1, c2 i
	var aC, bS, bT, bU, aD, aE, aF, bV, bW, bX, Y, aG, c3, Z, bY, aH i
	var aI, aJ, N, bZ, c4, c5, aK, c6, b0, b1, b2, aL, aM, c7, b3, aN i
	var b4, c8, c9, aO, da, db, b5, dc, aP i
	var dd, b6, O, aa j
	var aQ, de, df, P, b7, b8, ab d
	_, _, _, _, _, _ = cF, cT, cU, cZ, c1, da
	b9 = m.G0
	c = b9 - 752
	m.G0 = c
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 132, 4)))
	dd = m.T0[cc].(func(*base.Module, i) j)(m, aR)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(l0))+116))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 106, 1))))
	if cf != 1 {
		goto t
	}
	cg = 1
	*B(p.Add(a, v(u(l0))+106)) = b(cg)
u:
	aP = 0
k:
	m.G0 = c + 752
	return aP
a:
	return 0
b:
	aP = l1
	goto k
l:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bS = 1
	bT = l + bS
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 1))))
	if aD < bS {
		goto m
	}
	if C < 1 {
		goto v
	}
	aE = bT
w:
	if u(aC) < u(aE+aD+1) {
		goto m
	}
	base.MemoryFill(m, c, i(0), i(686))
	aF = *I(p.Add(a, u(l1)))
	bV = aF + aC - aE
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	bX = aF + base.B2i32(bW == 45)
	Y = c + 684
	if C < 1 {
		Z = Y
		goto n
	}
	aG = Y + (l ^ -1)
	c3 = *I(p.Add(a, v(u(E))+40))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(c3)
	if l == 0 {
		Z = aG
		goto n
	}
	base.MemoryCopy(m, Y-l, bV+1, l)
	Z = aG
n:
	bY = bV + -1
	if u(bY) < u(bX) {
		aN = Z
		goto x
	}
	aH = aD
	aI = bY
	aJ = Z
	N = bU
y:
	if aH != 0 {
		b0 = aH
		b1 = aJ
		b2 = N
		goto z
	}
	bZ = aJ + -1
	c4 = *I(p.Add(a, v(u(E))+44))
	*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 1))) = b(c4)
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	if c5 != 0 {
		goto A
	}
	aK = N
B:
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	b0 = c6
	b1 = bZ
	b2 = aK
z:
	aL = -1
	aM = b1 + aL
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))) = b(c7)
	b3 = aI + aL
	if u(bX) <= u(b3) {
		aH = b0 + aL
		aI = b3
		aJ = aM
		N = b2
		goto y
	}
	aN = aM
x:
	if bW != 45 {
		aO = aN
		goto C
	}
	b4 = aN + -1
	c8 = *I(p.Add(a, u(l1)))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))) = b(c9)
	aO = b4
C:
	da = Fn28756(m, l1, aO, Y-aO, 15078284)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
D:
	e = c + 696
	if l < 1 {
		goto E
	}
	cH = base.I32_div_u_s(l+8, i(9))
	af = cH
F:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	a3 = 8
	a4 = 9
	x = base.I32_div_s(cJ+a3, a4)
	ag = *I(p.Add(a, u(q)))
	o = base.I32_div_s(ag+a3, a4)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto G
	case 1, 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	default:
		t = 0
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	a7 = f - o
	F = o + af
	y = base.B2i32(f < F)
	if f < F {
		goto K
	}
	h = l
L:
	if -1 < h+ag {
		goto M
	}
	ah = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ah
	*B(p.Add(a, v(u(e))+12)) = b(ah)
	*J(p.Add(a, u(e))) = 1
	X = ah
g:
	cZ = Fn28811(m, q, 30, X)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bR = 0
	c1 = Fn28812(m, 30, c+696, bR, bR, l1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto l
N:
	cz = *I(p.Add(a, v(u(l0))+116))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 128, 4)))
	aQ = m.T0[cB].(func(*base.Module, i) d)(m, a1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, v(u(l0))+116))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(a2)
	if a2 != 0 {
		aP = 0
		goto k
	}
	O = base.I64_extend_i32_u(l)
	ae = base.B2i32(-1 < O) | 0
	if ae != 0 {
		goto O
	}
	if v(O) < 18446744073709551308 {
		b8 = d(0)
		goto o
	}
O:
	if ae != 0 {
		goto P
	}
	aa = 0 - O
Q:
	if 308 < v(aa) {
		goto R
	}
	de = *D(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aa)<<3)), 9722720, 8)))
	P = de
S:
	b7 = base.F64_mul(aQ, P)
	if ae&base.B2i32(9218868437227405311 < base.I64_reinterpret_f64(b7)&9223372036854775807) == 0 {
		goto T
	}
	ab = aQ
p:
	cF = Fn28754(m, l1, ab, l, 15078284)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if base.I64_reinterpret_f64(ab)&9223372036854775807 <= 9218868437227405311 {
		goto l
	}
	goto b
t:
	C = base.I32_wrap_i64(dd)
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if aT != 0 {
		aU = aS
		E = aT
		goto U
	}
	ch = Fn18221(m, l0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, v(u(l0))+116))
	aU = cj
	E = ch
U:
	ac = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac < C {
		goto V
	}
	ad = ac
W:
	aV = 30
	if ad < aV {
		goto X
	}
	l = aV
Y:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 84, 4)))
	cm = m.T0[cl].(func(*base.Module, i) i)(m, aW)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 4 {
		goto Z
	}
	co = *I(p.Add(a, v(u(l0))+116))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 84, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, aX)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 2 {
		goto N
	}
Z:
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = Q
	aY = 9
	*I(p.Add(a, v(u(c))+8)) = aY
	*B(p.Add(a, v(u(c))+12)) = b(Q)
	b6 = 1
	*J(p.Add(a, u(c))) = b6
	*I(p.Add(a, v(u(c))+16)) = c + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = Q
	*I(p.Add(a, v(u(c))+712)) = c + 716
	*I(p.Add(a, v(u(c))+704)) = aY
	*B(p.Add(a, v(u(c))+708)) = b(Q)
	*J(p.Add(a, v(u(c))+696)) = b6
	ct = *I(p.Add(a, v(u(l0))+116))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 152, 4)))
	q = m.T0[cv].(func(*base.Module, i, i) i)(m, aZ, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, v(u(l0))+116))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(a0)
	if a0 != 1 {
		goto D
	}
	goto u
V:
	ad = C
	goto W
X:
	l = ad
	goto Y
o:
	ab = b8
	goto p
R:
	df = Fn9793(m, d(10), base.F64_convert_i64_u(aa))
	a = m.M
	P = df
	goto S
P:
	aa = O
	goto Q
T:
	if !(-1 < O) {
		ab = base.F64_mul(P, base.F64_nearest(base.F64_div(aQ, P)))
		goto p
	}
	b8 = base.F64_div(base.F64_nearest(b7), P)
	goto o
E:
	cI = base.I32_div_s(l+1, i(9))
	af = cI
	goto F
G:
	t = 10
	goto d
J:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if cL != 0 {
		goto aa
	}
	a6 = 10
ab:
	t = a6
	goto d
I:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if cK != 0 {
		goto ac
	}
	a5 = 0
ad:
	t = a5
	goto d
H:
	t = 5
	goto d
ac:
	a5 = 10
	goto ad
aa:
	a6 = 0
	goto ab
M:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if f < F {
		goto ae
	}
	n = af
af:
	if e == q {
		bd = ai
		goto ag
	}
	if n < x {
		goto ah
	}
	a8 = n
ai:
	a9 = 2
	aj = a8<<(uint(a9)%32) + o<<(uint(a9)%32)
	if aj < 1 {
		goto aj
	}
	ba = aj + ai
	ak = aj + g + -4
ak:
	bb = -4
	al = ba + bb
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = cM
	if u(ai) < u(al) {
		ba = al
		ak = ak + bb
		goto ak
	}
aj:
	cN = i(*B(p.Add(a, v(u(q))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(cN)
	if f < o {
		goto al
	}
	bc = o
am:
	*I(p.Add(a, u(e))) = bc * 9
	bd = g
ag:
	if n <= x {
		goto an
	}
	if f < F {
		goto ao
	}
	be = F
ap:
	bf = (be - (o + x)) << 2
	if bf == 0 {
		V = y
		W = h
		goto h
	}
	bg = 2
	base.MemoryFill(m, g+o<<(uint(bg)%32)+x<<(uint(bg)%32), i(0), bf)
	V = y
	W = h
h:
	*I(p.Add(a, v(u(e))+4)) = W
	X = V
	goto g
K:
	h = a7 * 9
	goto L
ae:
	n = a7
	goto af
ah:
	a8 = x
	goto ai
al:
	bc = f
	goto am
an:
	cO = *I(p.Add(a, v(u(q))+4))
	if cO <= h {
		V = y
		W = h
		goto h
	}
	r = n + o
	bh = r<<2 + -4
	s = g + bh
	bi = n * 9
	if h != bi {
		goto aq
	}
	am = bd + bh
	if t == 5 {
		goto ar
	}
	if t != 0 {
		goto e
	}
	bj = x - n
	if bj < 1 {
		goto e
	}
	an = am + bj<<2
as:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if cP != 0 {
		goto i
	}
	bk = an + -4
	if u(bk) <= u(am) {
		goto e
	}
	an = bk
	goto as
ao:
	be = f
	goto ap
f:
	if x <= n {
		goto j
	}
	if u(ag+16) < 17 {
		goto at
	}
	bo = r
au:
	if h != 0 {
		goto av
	}
	ar = bo
aw:
	if f <= ar {
		goto j
	}
	bp = 2
	bq = ar << (uint(bp) % 32)
	br = g + bq
	bs = br + 4
	bt = f<<(uint(bp)%32) + g
	if u(bt) < u(bs) {
		goto ax
	}
	bu = bt
ay:
	bv = (g^-1-bq+bu)&-4 + 4
	if bv == 0 {
		goto j
	}
	base.MemoryFill(m, br, i(0), bv)
j:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if 999999999 < as {
		goto az
	}
	if as != 0 {
		K = w
		L = y
		A = h
		goto c
	}
	ay = w
aA:
	if ay == g {
		goto aB
	}
	az = ay + -4
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if cW != 0 {
		K = az
		L = y
		A = h
		goto c
	}
	ay = az
	goto aA
aC:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = cS + 1
	w = s
	goto f
i:
	if 1 <= r {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 1000000000
	w = s + 4
	goto f
aq:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u((bi+(h^-1))<<2+i(k[4]))), 0, 4)))
	G = base.I32_div_s(cQ, bm)
	bn = 10
	cR = base.I32_div_s(G, bn)
	ap = G - cR*bn
	if t < ap {
		goto aD
	}
	if t != 5 {
		aq = G
		goto q
	}
	if ap != 5 {
		aq = G
		goto q
	}
aD:
	aq = G + 10
q:
	*I(p.Add(a, u(s))) = (aq - ap) * bm
	w = s
	goto f
e:
	if n != 0-o {
		w = s
		goto f
	}
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ao
	*B(p.Add(a, v(u(e))+12)) = b(ao)
	*J(p.Add(a, u(e))) = 1
	X = ao
	goto g
ar:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if 599999999 < bl {
		goto i
	}
	if 99999999 < u(bl+-500000000) {
		goto e
	}
	goto i
at:
	bo = 1
	goto au
av:
	ar = r
	goto aw
ax:
	bu = bs
	goto ay
c:
	bN = *I(p.Add(a, u(e)))
	bO = base.I32_rem_s(bN, i(9))
	if bO == 0 {
		goto r
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(bO<<2+i(k[4]))), 0, 4)))
	if cX < cY {
		goto r
	}
	*I(p.Add(a, u(e))) = bN + 1
r:
	bP = 0
	if bP < A {
		goto aE
	}
	bQ = bP
aF:
	V = L
	W = bQ
	goto h
az:
	*I(p.Add(a, u(w))) = as + -1000000000
	z = w + -4
aG:
	if u(z) < u(g) {
		goto aH
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cT = base.B2i32(999999998 < R)
	if 999999998 < R {
		goto aI
	}
	bw = 1
aJ:
	*I(p.Add(a, u(z))) = bw + R
	if 999999998 < R {
		z = z + -4
		goto aG
	}
	K = z + 0
	L = y
	A = h
	goto c
aH:
	bx = o << 2
	by = n + -1
	cU = base.B2i32(r < f)
	if r < f {
		goto aK
	}
	at = by
aL:
	bz = 0
	if bz < at {
		goto aM
	}
	bA = bz
aN:
	bB = bA << 2
	bC = g + bx + bB
	if r < f {
		goto aO
	}
	au = 1
aP:
	if 1 <= bB+bx {
		goto aQ
	}
	T = bC
	bE = au
aR:
	if r < f {
		goto aS
	}
	ax = by * 9
aT:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 1
	bF = *I(p.Add(a, u(e)))
	if bF < f*9 {
		goto aU
	}
	K = T
	L = 2
	A = ax
	goto c
aI:
	bw = -999999999
	goto aJ
aK:
	at = n
	goto aL
aM:
	bA = at
	goto aN
aO:
	au = y
	goto aP
aQ:
	H = bC
	bD = au
aV:
	if u(g+f<<2) <= u(H) {
		av = 2
		goto aW
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(H+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = cV
	av = bD
aW:
	aw = H + -4
	if u(g) < u(aw) {
		H = aw
		bD = av
		goto aV
	}
	T = aw
	bE = av
	goto aR
aS:
	ax = h
	goto aT
aU:
	*I(p.Add(a, u(e))) = bF + 1
	K = T
	L = bE
	A = ax
	goto c
aB:
	U = 0
	*B(p.Add(a, v(u(e))+12)) = b(U)
	*I(p.Add(a, u(e))) = 1
	if U < h {
		goto aX
	}
	bG = U
aY:
	*I(p.Add(a, v(u(e))+4)) = bG
	if n < 0 {
		aB = U
		goto s
	}
	aA = 0
	bH = 2
	bI = r << (uint(bH) % 32)
	bJ = o << (uint(bH) % 32)
	bK = bI - bJ
	if u(g-bJ+bI) < u(bK) {
		goto aZ
	}
	bL = bK
a0:
	bM = bL + 4
	if bM == 0 {
		aB = aA
		goto s
	}
	base.MemoryFill(m, g, i(0), bM)
	aB = aA
s:
	X = aB
	goto g
aX:
	bG = h
	goto aY
aZ:
	bL = aA
	goto a0
aE:
	bQ = A
	goto aF
m:
	if C < 1 {
		goto b
	}
	b5 = *I(p.Add(a, v(u(E))+40))
	if b5 == 46 {
		goto b
	}
	dc = *I(p.Add(a, u(l1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(dc+(aC-bT))), 0, 1))) = b(b5)
	goto b
v:
	aE = 0
	goto w
A:
	aK = N + 1
	goto B
}
func Fn18326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, f, d, z, c, A, B, C, D, E, F, G, H, g i
	var J, K, L, N, h, O, P, l, e, Q, R, T, U, V, W, n i
	var X, Y, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak, q i
	var al, am, an, ao, r, ap, s, t, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW j
	_, _, _, _, _, _, _, _, _, _ = L, Q, T, aa, ah, aj, ar, aC, aP, aR
	x = m.G0
	b = x - 176
	m.G0 = b
	y = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	d = Fn9646(m, b+20, 9359917)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = Fn12430(m, b+32, d, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(d)))
	H = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4260, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 840, 4)))
	K = *I(p.Add(a, v(u(g))+836))
	if J == K {
		goto f
	}
	L = Fn9639(m, c, 747484, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(f))+v(k[5])))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 840, 4)))
	P = *I(p.Add(a, v(u(h))+836))
	l = 1
	e = P
g:
	if e != O {
		goto h
	}
	Q = Fn9639(m, c, 747386, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	q = c + 4
	Fn15195(m, b+20, q, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	an = *I(p.Add(a, v(u(b))+20))
	Fn15195(m, b+8, q, b+175)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if am < 0 {
		goto j
	}
	r = b + 20
k:
	ap = *I(p.Add(a, v(u(b))+12))
	s = i(*S(p.Add(a, v(u(b))+19)))
	if s < 0 {
		goto l
	}
	t = s
m:
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ar = Fn28756(m, l1, r, t, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto n
	}
	aE = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < aE {
		goto o
	}
	aF = *I(p.Add(a, v(u(b))+8))
	aG = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
o:
	aH = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < aH {
		goto p
	}
	aI = *I(p.Add(a, v(u(b))+20))
	aJ = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
p:
	w = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aK)), 0, 4))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < aM {
		goto q
	}
	aN = *I(p.Add(a, v(u(c))+36))
	aO = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
q:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	aP = Fn8423(m, c+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = Fn8075(m, c+56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	m.G0 = b + 176
	return l1
d:
	B = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto r
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
b:
	return 0
a:
	aB = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn15421(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
f:
	aj = Fn9639(m, c, 568895, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto i
h:
	if l&1 != 0 {
		goto s
	}
	T = Fn9639(m, c, 1409934, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
s:
	V = Fn9639(m, c, 1500330, 14)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = Fn9478(m, n)
	a = m.M
	Y = Fn9639(m, V, n, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9639(m, Y, 1409926, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9639(m, c, 1500316, 13)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ae = Fn9478(m, o)
	a = m.M
	af = Fn9639(m, ac, o, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9639(m, af, 10472, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = 0
	e = e + 16
	goto g
c:
	ax = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < ay {
		goto t
	}
	az = *I(p.Add(a, v(u(b))+20))
	aA = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, az, aA&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
n:
	at = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < au {
		goto u
	}
	av = *I(p.Add(a, v(u(b))+8))
	aw = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, av, aw&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto c
j:
	r = an
	goto k
l:
	t = ap
	goto m
}
func Fn20764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, c, V, W, X, z, Y, q, A, Z, aa, ab, C, ac, ad, D i
	var E, F, ae, af, G, ag, H, ah, l, r, e, ai, aj, f, ak, k i
	var K, al, am, an, ao, s, ap, L, aq, ar, as, t, at, au, N, d i
	var O, P, Q, R, S, av, n, aw, w, ax, ay, az, g, aA, aB, aC i
	var T, o, aD, x, aE, aF, aG, y, aH, aI, aJ, aK, aL, aM, aN, h i
	var aO j
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 56, 4)))
	base.MemoryCopy(m, V, i(14776152), i(48))
	if l2 == 0 {
		goto f
	}
	W = Fn20765(m, l2, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if z == 0 {
		goto g
	}
	Y = *I(p.Add(a, v(u(l4))+4))
	q = Y
	A = z << 2
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = Fn20765(m, Z, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	C = A + -4
	if C != 0 {
		q = q + 4
		A = C
		goto h
	}
g:
	if u(l0+-3) < 2 {
		goto i
	}
	ac = *I(p.Add(a, v(u(l5))+56))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad != 3 {
		goto d
	}
i:
	D = l3
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == 0 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ae == 1 {
		D = E
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 234929
	*I(p.Add(a, u(c))) = 36477
	Fn52178(m, 1221, 0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	h = 1
b:
	m.G0 = c + 32
	return h
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = c + 20
	if G == H {
		goto e
	}
	ah = m.G1
	l = 1
	r = G
k:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ai = Fn10178(m, e, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		h = l
		goto b
	}
	f = *I(p.Add(a, v(u(l5))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	K = ak - k
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if al == 0 {
		goto l
	}
	if u(K) < 24 {
		goto m
	}
	*I(p.Add(a, v(u(f))+4)) = k + 24
	s = k
n:
	if s == 0 {
		h = l
		goto b
	}
	ap = *I(p.Add(a, v(u(e))+20))
	L = 0
	d = s
	O = ap
	P = 1
	Q = L
	R = L
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(P)
	*I(p.Add(a, v(u(d))+12)) = O
	*I(p.Add(a, v(u(d))+8)) = R
	*I(p.Add(a, v(u(d))+4)) = Q
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*B(p.Add(a, v(u(d))+1)) = b(base.B2i32(S != 1))
	*B(p.Add(a, u(d))) = b(base.B2i32(S != 3))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(ah+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(aw-w) < 8 {
		goto p
	}
	*I(p.Add(a, v(u(n))+4)) = w + 8
	g = w
q:
	if g != 0 {
		goto r
	}
	aA = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = 0
	h = l
	goto b
e:
	o = *I(p.Add(a, v(u(l5))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	x = *I(p.Add(a, v(u(o))+4))
	if u(aD-x) < 88 {
		goto s
	}
	*I(p.Add(a, v(u(o))+4)) = x + 88
	y = x
t:
	if y == 0 {
		goto c
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = aO
	aH = *I(p.Add(a, v(u(l5))+8))
	aI = *I(p.Add(a, v(u(l5))+56))
	aJ = Fn20766(m, y, aH, l0, c+8, aI, 0, 1, c+20)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = aJ
	aL = *I(p.Add(a, v(u(l5))+52))
	aM = Fn20767(m, aL+32, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = aM
	goto b
l:
	if u(K) < 24 {
		goto u
	}
	*I(p.Add(a, v(u(f))+4)) = k + 24
	t = k
v:
	if t == 0 {
		h = l
		goto b
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	N = 0
	d = t
	O = N
	P = N
	Q = at
	R = au
	goto o
m:
	am = Fn52150(m, f, 24)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		s = am
		goto n
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = Fn52150(m, f, 24)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		t = aq
		goto v
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = Fn52150(m, n, 8)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		g = ax
		goto q
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	aB = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = d
	*I(p.Add(a, v(u(c))+24)) = g
	aC = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = aC + 1
	T = *I(p.Add(a, u(r)))
	if T != H {
		r = T
		goto k
	}
	goto e
s:
	aE = Fn52150(m, o, 88)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		y = aE
		goto t
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, aa, b, c, A, ab, ac, ad, ae, af, ag, ah, ai, d, aj, ak i
	var e, al, am, an, h, ao, ap, aq, l, f, C, n, ar, D, as, E i
	var F, at, au, av, aw, ax, ay, az, aA, aB, o, aC, aD, aE, aF, aG i
	var q, r, g, G, s, aH, H, aI, J, K, L, aJ, N, t, w, aK i
	var aL, O, P, x, Q, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, R, T, aY, y, U, V, z, aZ, W, a0, a1, X, a2, a3, a4 i
	var a5, a6, a7, a8, a9, Y i
	var ba, bb j
	Z = 0
	aa = m.G0
	b = aa - 160
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	if c == Z {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i, i, i) i)(m, c, base.B2i32(A == 512)|base.B2i32(A == 1024), 1, ab, ac, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(l0))+84))
	d = Fn11138(m, b+148, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+100))
	e = Fn11138(m, b+136, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	h = m.T0[an].(func(*base.Module, i, i, i) i)(m, c, d, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	ap = *I(p.Add(a, v(u(l1))+1756))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	l = 0
	f = -40
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	if h < n {
		goto g
	}
	if C+n <= h {
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	D = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+(h-n)<<(uint(D)%32)+l<<(uint(D)%32))), 0, 4)))
	F = as
l:
	at = *I(p.Add(a, v(u(l0))+84))
	au = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = au
	*I(p.Add(a, v(u(b))+116)) = at
	*I(p.Add(a, v(u(b))+112)) = F
	Fn52178(m, 3554, 0, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a6 {
		goto m
	}
	a7 = *I(p.Add(a, u(e)))
	Fn9058(m, a7)
	a = m.M
m:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a8 {
		goto b
	}
	a9 = *I(p.Add(a, u(d)))
	Fn9058(m, a9)
	a = m.M
b:
	Y = 1
n:
	m.G0 = b + 160
	return Y
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	aC = *I(p.Add(a, v(u(l0))+64))
	if o == aC {
		goto o
	}
	aD = *I(p.Add(a, v(u(l0))+72))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	q = 1240
	r = 0
	g = -40
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if q < s {
		goto h
	}
	if G+s <= q {
		goto h
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	H = 2
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+(q-s)<<(uint(H)%32)+r<<(uint(H)%32))), 0, 4)))
	K = aI
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = K
	if aE != 0 {
		goto r
	}
	L = 405456
s:
	*I(p.Add(a, v(u(b))+96)) = L
	Fn52178(m, 1239, 0, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto b
	}
a:
	return 0
e:
	az = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aA {
		goto t
	}
	aB = *I(p.Add(a, u(d)))
	Fn9058(m, aB)
	a = m.M
t:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
f:
	aw = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ax {
		goto u
	}
	ay = *I(p.Add(a, u(e)))
	Fn9058(m, ay)
	a = m.M
u:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto e
v:
	F = 433701
	goto l
g:
	E = f + 4
	if E != 0 {
		l = C + l
		f = E
		goto k
	}
	goto v
o:
	if o == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+60))
	t = N
w:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aK == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = l2
	Fn52178(m, 1215, 0, b+80)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
y:
	K = 433701
	goto q
h:
	J = g + 4
	if J != 0 {
		r = G + r
		g = J
		goto p
	}
	goto y
r:
	L = aD
	goto s
c:
	Y = 0
	goto n
z:
	a4 = *I(p.Add(a, v(u(w))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = a4
	Fn52178(m, 1072, 0, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
A:
	T = *I(p.Add(a, v(u(l0))+124))
	if T == 0 {
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+120))
	y = aY
	U = T << 2
B:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if z != 0 {
		goto C
	}
	W = 0
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = W
	*I(p.Add(a, v(u(b))+148)) = z
	a0 = Fn28111(m, b+148)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto i
	}
	X = U + -4
	if X == 0 {
		goto c
	}
	y = y + 4
	U = X
	goto B
x:
	O = l3
E:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if x == 0 {
		goto z
	}
	Q = *I(p.Add(a, k[9]))
	aM = *I(p.Add(a, v(u(w))+4))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 112, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, Q, aM, aN)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		O = P
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
	if aS == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if aT != 3 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 877477
	Fn52178(m, 3104, 0, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
j:
	R = t + 4
	if R != N+o<<2 {
		t = R
		goto w
	}
	goto A
F:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	switch aV + -2 {
	case 0:
	case 1:
		goto G
	default:
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 949054
	Fn52178(m, 3104, 0, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 877497
	Fn52178(m, 3104, 0, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
i:
	a2 = *I(p.Add(a, v(u(V))+4))
	*I(p.Add(a, v(u(b))+16)) = a2
	Fn52178(m, 1166, 0, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
C:
	aZ = Fn9478(m, z)
	a = m.M
	W = aZ
	goto D
	goto i
}
func Fn22930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, d, ac, ad, z i
	var ae, af, ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, ar, as i
	var A, g, e, at, n, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D i
	var aS, E, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, F, G, H, q i
	var f, r, s, t, w, x, a2, a3, a4, a5, K, h, y, a6, L, a7 i
	var a8, a9, N, O, P, Q, R, b i
	var ba, bb, bc, bd j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *I(p.Add(a, u(l0)))
	aO = Fn22928(m, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aR = *I(p.Add(a, v(u(l0))+4))
	D = Fn22928(m, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	aT = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aT
	*I(p.Add(a, v(u(l0))+4)) = E
	aU = *I(p.Add(a, u(l0)))
	aV = Fn22928(m, E, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	bc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bc, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a4 = Fn22928(m, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = a6
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn22929(m, l0, A, g, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l1 + -4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aw = Fn22928(m, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = az
	*I(p.Add(a, u(n))) = ay
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aC = Fn22928(m, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aG = Fn22928(m, B, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = C
	aJ = *I(p.Add(a, u(l0)))
	aK = Fn22928(m, C, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = c
		goto b
	}
	bb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bb, j(32))
	return 1
h:
	Fn22929(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, u(l0)))
	aa = Fn22928(m, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = l1 + -4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	z = Fn22928(m, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ag
	*I(p.Add(a, u(d))) = af
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, u(l0)))
	aj = Fn22928(m, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		b = c
		goto b
	}
	ba = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(ba, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = Fn22928(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		b = c
		goto b
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(k))) = W
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		al = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = al
		*I(p.Add(a, u(d))) = l
		return 1
	}
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = am
	an = *I(p.Add(a, u(d)))
	ao = Fn22928(m, an, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(d))) = aq
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		aX = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = aX
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = aY
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = Fn22928(m, aZ, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	bd = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bd, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	a8 = Fn22928(m, K, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn22979(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, b, d, n, U, V, e, W, X, Y, Z, aa, ab, ac, c, ad i
	var ae, o, F, af, q, G, f, H, r, ag, ah, ai, K, g, aj, s i
	var t, ak, al, w, L, l, N, x, O, y, am, z, A, an, C, D i
	var ao, ap, P, aq, ar, as, at, au, av, aw, ax, h, ay, az, aA, E i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, Q i
	var R, aQ, aR, aS, aT i
	var aU, aV, aW, aX j
	_, _, _, _, _ = aq, at, av, aw, aC
	T = m.G0
	b = T - 48
	m.G0 = b
	d = l0
	n = l0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	if d == 0 {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = Fn9782(m, b+32, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17902168, 4)))
	Y = Fn22980(m, X, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	Fn22947(m, b+16, aa, e, e, b+44)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, v(u(b))+20)))
	if ac == 0 {
		goto c
	}
	Q = n
	R = 1
i:
	aQ = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aQ {
		goto j
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aS = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
j:
	if R != 0 {
		aT = *I(p.Add(a, v(u(d))+4))
		d = aT
		n = Q
		goto f
	}
k:
	m.G0 = b + 48
	return base.B2i32(d != 0)
a:
	aM = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aN {
		goto l
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aP = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
h:
	return 0
m:
	aw = Fn9629(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = n
n:
	if h != d {
		goto o
	}
	Q = h
	R = 0
	goto i
g:
	av = 0
	aV = *J(p.Add(a, base.MemoryEA(m, 0, 17902160, 8)))
	*J(p.Add(a, k[10])) = aV + 1
	goto k
c:
	c = Fn9626(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	F = Fn64572(m, ae, 65536, o, o)
	a = m.M
	if F == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
p:
	af = *I(p.Add(a, u(c)))
	q = 0
	G = Fn64572(m, af, 2, q, q)
	a = m.M
	if G == q {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 13187
q:
	f = 0
r:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 1))))
	if H == 47 {
		goto s
	}
	if H != 92 {
		f = f + -1
		goto r
	}
s:
	r = 0
	if f != -5 {
		g = r
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 1))))
	if ag != 112 {
		g = r
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 1))))
	if ah != 108 {
		g = r
		goto b
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 1))))
	if ai == 95 {
		goto t
	}
	K = 0
u:
	g = K
b:
	if g == 0 {
		goto d
	}
	aj = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, aj, 512, s, s)
	a = m.M
	if t == s {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = g
	ak = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = ak
d:
	al = *I(p.Add(a, u(c)))
	w = 0
	L = Fn64572(m, al, 128, w, w)
	a = m.M
	if L == w {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 963
v:
	l = 27
w:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[15]))), 0, 1))))
	if N == 47 {
		goto e
	}
	if N == 92 {
		goto e
	}
	x = -1
	O = l + x
	if O != x {
		l = O
		goto w
	}
	y = x
x:
	am = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, am, 64, z, z)
	a = m.M
	if A == z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 26 - y
	*I(p.Add(a, u(A))) = y + 509584
y:
	an = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, an, 256, C, C)
	a = m.M
	if D == C {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 33
	*I(p.Add(a, u(D))) = 290595
z:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ap = i(*S(p.Add(a, v(u(b))+43)))
	if ap < 0 {
		goto A
	}
	P = e
B:
	*I(p.Add(a, u(b))) = P
	aq = Fn9627(m, c, 13187, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto C
	}
	goto m
t:
	K = 305676
	goto u
C:
	as = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn9629(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
e:
	y = l
	goto x
A:
	P = ao
	goto B
o:
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	E = Fn9782(m, b+16, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn22948(m, ay, E)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto D
	}
	aI = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aI {
		goto E
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aK = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
E:
	aL = *I(p.Add(a, v(u(h))+4))
	h = aL
	goto n
D:
	aE = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aF {
		goto F
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aH = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
}
func Fn23254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, d, ac, ad, z i
	var ae, af, ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, ar, as i
	var A, g, e, at, n, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D i
	var aS, E, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, F, G, H, q i
	var f, r, s, t, w, x, a2, a3, a4, a5, K, h, y, a6, L, a7 i
	var a8, a9, N, O, P, Q, R, b i
	var ba, bb, bc, bd j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *I(p.Add(a, u(l0)))
	aO = Fn23252(m, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aR = *I(p.Add(a, v(u(l0))+4))
	D = Fn23252(m, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	aT = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aT
	*I(p.Add(a, v(u(l0))+4)) = E
	aU = *I(p.Add(a, u(l0)))
	aV = Fn23252(m, E, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	bc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bc, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a4 = Fn23252(m, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = a6
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn23253(m, l0, A, g, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l1 + -4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aw = Fn23252(m, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = az
	*I(p.Add(a, u(n))) = ay
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aC = Fn23252(m, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aG = Fn23252(m, B, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = C
	aJ = *I(p.Add(a, u(l0)))
	aK = Fn23252(m, C, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = c
		goto b
	}
	bb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bb, j(32))
	return 1
h:
	Fn23253(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, u(l0)))
	aa = Fn23252(m, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = l1 + -4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	z = Fn23252(m, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ag
	*I(p.Add(a, u(d))) = af
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, u(l0)))
	aj = Fn23252(m, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		b = c
		goto b
	}
	ba = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(ba, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = Fn23252(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		b = c
		goto b
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(k))) = W
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		al = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = al
		*I(p.Add(a, u(d))) = l
		return 1
	}
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = am
	an = *I(p.Add(a, u(d)))
	ao = Fn23252(m, an, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(d))) = aq
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		aX = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = aX
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = aY
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = Fn23252(m, aZ, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	bd = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bd, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	a8 = Fn23252(m, K, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn25248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var o, g, y, Z, z, A, q, k, C, aa, D, E, G, ab, r, s j
	var K, t j
	var ac, d, ad, ae, af, ag, ah, L, w, N, ai, e, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, O, P, aE, aF, aG, aH, Q, aI, l, aJ, x, aK, aL, aM, c i
	var n, aN, aO, aP, aQ, aR, aS, R, aT, aU, S, aV, aW, T, aX, U i
	var aY, aZ, a0, V, a1, a2 i
	var W, X, Y f
	_ = aG
	o = 0
	ac = m.G0
	d = ac - 48
	m.G0 = d
	if l3 == o {
		q = o
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = l3
	y = 0
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+base.I32_wrap_i64(base.I64_ctz(g))*88)), 4, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 8)))
	z = Z | y
	A = (g + -1) & g
	if A != 0 {
		g = A
		y = z
		goto d
	}
	q = z
c:
	if l5 == 0 {
		G = o
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = l5
	C = 0
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(base.I64_ctz(k))*88)), 4, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 8)))
	D = aa | C
	E = (k + -1) & k
	if E != 0 {
		k = E
		C = D
		goto f
	}
	G = D
e:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 4, 4)))
	if ah == 0 {
		goto g
	}
	L = 0
	w = L
	N = L
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ai+w)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 2 {
		goto i
	}
	an = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 116, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 12 {
		goto j
	}
i:
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 672, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 1 {
		goto b
	}
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(av)
	Fn10173(m, e, q, G, 1, d+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	Q = N + 1
	aI = *I(p.Add(a, v(u(l8))+4))
	if u(Q) < u(aI) {
		w = w + 4
		N = Q
		goto h
	}
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	x = *I(p.Add(a, v(u(l))+4))
	if u(aJ-x) < 136 {
		goto k
	}
	*I(p.Add(a, v(u(l))+4)) = x + 136
	c = x
l:
	if c == 0 {
		goto m
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = n
	r = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = r
	s = 0
	*J(p.Add(a, v(u(c))+80)) = s
	*J(p.Add(a, v(u(c))+72)) = r
	*J(p.Add(a, v(u(c))+64)) = r
	K = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = K
	*I(p.Add(a, v(u(c))+48)) = n
	*J(p.Add(a, v(u(c))+40)) = s
	t = 1
	*J(p.Add(a, v(u(c))+32)) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, v(u(c))+16)) = K
	*J(p.Add(a, v(u(c))+4)) = s
	aN = 255
	*B(p.Add(a, v(u(c))+3)) = b(aN)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = t
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(n)
	aO = i(*B(p.Add(a, v(u(c))+2)))
	aP = aO & 252
	*B(p.Add(a, v(u(c))+2)) = b(aP)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = l9
	*I(p.Add(a, v(u(c))+100)) = l4
	*I(p.Add(a, v(u(c))+96)) = l2
	aQ = 27
	*B(p.Add(a, u(c))) = b(aQ)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = aS
	R = 2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 160, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4)))
	S = aT + aU*112
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 88, 4)))
	aW = *I(p.Add(a, v(u(l8))+4))
	T = (aW + -1) << (uint(R) % 32)
	W = *F(p.Add(a, base.MemoryEA(m, v(u(aV+T)), 0, 4)))
	if base.F32_ne(W, f(-1)) != 0 {
		Y = W
		goto n
	}
	aX = *I(p.Add(a, v(u(S))+60))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aX+T)), 0, 4)))
	if U != 0 {
		goto o
	}
	X = f(-1)
p:
	Y = X
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = 0
	aY = 0
	*B(p.Add(a, v(u(c))+116)) = b(aY)
	*F(p.Add(a, v(u(c))+112)) = Y
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if aZ&2 != 0 {
		V = R
		goto q
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 1))))
	V = a0 & 2
q:
	a1 = i(*B(p.Add(a, v(u(c))+2)))
	a2 = a1&253 | V
	*B(p.Add(a, v(u(c))+2)) = b(a2)
	m.G0 = d + 48
	return c
j:
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 116, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 1 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 1064, 4)))
	aC = Fn25717(m, aB, e, d+23)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 1))) = b(O)
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))) = b(P)
	*J(p.Add(a, v(u(d))+24)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = d + 22
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = O
	*I(p.Add(a, v(u(d))+40)) = 4328
	aE = *I(p.Add(a, u(e)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 300, 4)))
	ab = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, v(u(d))+8)) = ab
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, e, d+8, P, d+24)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		goto b
	}
a:
	return 0
k:
	aK = Fn52150(m, l, 136)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		c = aK
		goto l
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	X = base.F32_convert_i32_u(U)
	goto p
}
func Fn25495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, d, R, F, x, bt, at, S, au, T, U, V, bu, W, av, X i
	var aw, Y, ax, ay, az, bv, aA, Z, aa, ab, bw, bx, aB, by, bz, f i
	var bA, bB, bC, aC, bD, bE, ac, bF, bG, bH, ad, ae, G, aD, af, bI i
	var aE, bJ, aF, aG, bK, ag, bL, bM, c, e, aH, aI, bN, aJ, bO, n i
	var g, bP, ah, aK, bQ, ai, aL, bR, J, bS, aM, bT, K, bU, aN, j i
	var aO, aP, aQ, bV, bW, bX, aR, o, y, bY, bZ, aS, b0, b1, b2, aT i
	var q, aU, aV, z, aW, aj, aX, aY, b3, b4, A, aZ, ak, a0, a1, b5 i
	var b6, L, C, al, r, a2, b7, b8, b9, D, ca, cb, a3, cc, a4, cd i
	var a5, am, ce, cf, a6, cg, a7, ch, ci, cj, ck, s, l, cl, cm, cn i
	var co, N, a8, t, a9, cp, ba, an, cq, bb, ao, bc, bd, be, bf, ap i
	var cr, bg, w, bh, bi, cs, ct, cu, bj, cv, cw, cx, cy, cz, cA, cB i
	var bk, bl, bm, bn, aq, O, ar, P, bo, cC, cD, cE, cF, cG, cH, cI i
	var as, Q, cJ, cK, cL, cM, bp, cN, cO, cP, cQ, cR, bq, br, E i
	bs = m.G0
	d = bs - 80
	m.G0 = d
	if l2 != 0 {
		goto v
	}
	R = 10760352
w:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	x = 0
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if u(bt) <= u(l1+-1) {
		f = x
		goto e
	}
	at = *I(p.Add(a, u(R)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(at+l1<<2+-4)), 0, 4)))
	au = S & 255
	if au != 0 {
		goto x
	}
	Y = F
	ax = S
y:
	ay = i(u(ax) >> 16)
	if ay == 823 {
		f = x
		goto e
	}
	az = ay << 4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 10793792, 4)))
	aA = Y - F
	Z = Y
	aa = l1 - aA
	ab = bv + aA
z:
	if aa != 0 {
		goto A
	}
	f = az + 10793792
e:
	if f != 0 {
		goto B
	}
	E = 0
g:
	m.G0 = d + 80
	return E
B:
	bA = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = f
	bB = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4))) = F
	bC = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bC)), 8, 4))) = l1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if aC == 644 {
		goto C
	}
	if aC != 622 {
		goto j
	}
	bD = *I(p.Add(a, u(l0)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 1435, 1))))
	if bE&32 == 0 {
		goto j
	}
	E = 621
	goto g
v:
	R = 10776204
	goto w
x:
	T = F
	U = S
	V = au
D:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 10806960, 1))))
	if u(W) < u(V) {
		f = x
		goto e
	}
	if u(i(u(U)>>8)&255) < u(W) {
		f = x
		goto e
	}
	av = T + 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(at+(i(u(U)>>16)-V+W)<<2)), 0, 4)))
	aw = X & 255
	if aw != 0 {
		T = av
		U = X
		V = aw
		goto D
	}
	Y = av
	ax = X
	goto y
E:
	f = x
	goto e
A:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aB = 1
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 10806960, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 10806960, 1))))
	if by == bz {
		Z = Z + aB
		aa = aa + -1
		ab = ab + aB
		goto z
	}
	goto E
j:
	ag = 0
	bL = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = ag
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if bM&4 == ag {
		goto F
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		a8 = ag
		goto G
	}
	e = *I(p.Add(a, v(u(f))+8))
	aH = *I(p.Add(a, v(u(l0))+12))
	aI = 0
	if e == 411 {
		N = aI
		goto o
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if bN&1 != 0 {
		N = aI
		goto o
	}
	if 528 < e {
		goto H
	}
	if 442 < e {
		goto I
	}
	if 291 < e {
		goto J
	}
	if e == 0 {
		goto K
	}
	aJ = 41
	if e != aJ {
		goto b
	}
	bO = *I(p.Add(a, u(c)))
	n = bO + 2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(n) <= u(g) {
		goto L
	}
k:
	s = aJ
	l = g
f:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(cl) < u(l+2) {
		goto M
	}
	cm = *I(p.Add(a, v(u(c))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(cm+l)), 0, 2))) = h(s)
	cn = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cn + 2
a:
	N = c
o:
	*I(p.Add(a, v(u(l0))+120)) = N
	a8 = N
G:
	t = *I(p.Add(a, v(u(l0))+32))
	a9 = *I(p.Add(a, v(u(l0))+44))
	if u(a9) <= u(t) {
		goto h
	}
	cp = *I(p.Add(a, v(u(l0))+28))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 68, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+an)), 0, 1))))
	if cq == 24 {
		goto N
	}
	bg = an
	w = 0
	bh = 0
O:
	if bg != 47 {
		goto h
	}
	bi = t + w
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 1, 1))))
	if cs != 42 {
		goto h
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 2, 1))))
	if ct != 43 {
		goto h
	}
	cu = *I(p.Add(a, v(u(l0))+4))
	bj = cu + bh
	*I(p.Add(a, v(u(l0))+4)) = bj
	cv = i(*B(p.Add(a, v(u(l0))+56)))
	if cv != 1 {
		bk = bj
		bl = a8
		bm = t
		bn = a9
		goto P
	}
	if w == 0 {
		goto Q
	}
	cw = *I(p.Add(a, v(u(l0))+64))
	base.MemoryCopy(m, cw, t, w)
Q:
	cx = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = cx + w
	cy = *I(p.Add(a, v(u(l0))+120))
	cz = *I(p.Add(a, v(u(l0))+44))
	cA = *I(p.Add(a, v(u(l0))+4))
	cB = *I(p.Add(a, v(u(l0))+32))
	bk = cA
	bl = cy
	bm = cB
	bn = cz
P:
	aq = bm + w
	*I(p.Add(a, v(u(l0))+32)) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = bk
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))) = b(O)
	*I(p.Add(a, v(u(d))+72)) = O
	ar = aq + 3
	*I(p.Add(a, v(u(d))+68)) = ar
	*I(p.Add(a, v(u(d))+64)) = ar
	*I(p.Add(a, v(u(d))+60)) = bl
	*I(p.Add(a, v(u(d))+56)) = O
	*I(p.Add(a, v(u(d))+52)) = ar
	*I(p.Add(a, v(u(d))+48)) = bn
	*I(p.Add(a, v(u(d))+44)) = aq
	P = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(d))+24)) = P
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 1736, 4)))
	*I(p.Add(a, v(u(d))+28)) = bo
	cC = i(*B(p.Add(a, v(u(P))+1432)))
	cD = i(u(cC)>>2) & 1
	*B(p.Add(a, v(u(d))+32)) = b(cD)
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 68, 4)))
	*I(p.Add(a, v(u(d))+40)) = cE + 256
	*I(p.Add(a, v(u(d))+20)) = O
	cF = Fn25578(m, P, d+24, d+20)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto p
	}
	switch cF + -1 {
	case 0:
		goto R
	case 1:
		goto q
	default:
	}
	cH = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, v(u(l0))+4)) = cH
	cI = *I(p.Add(a, v(u(d))+52))
	as = *I(p.Add(a, v(u(l0))+32))
	Q = cI - as
	cJ = i(*B(p.Add(a, v(u(l0))+56)))
	if cJ != 1 {
		bp = as
		goto S
	}
	if Q == 0 {
		goto T
	}
	cK = *I(p.Add(a, v(u(l0))+64))
	base.MemoryCopy(m, cK, as, Q)
T:
	cL = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = cL + Q
	cM = *I(p.Add(a, v(u(l0))+32))
	bp = cM
S:
	*I(p.Add(a, v(u(l0))+32)) = bp + Q
	cN = *I(p.Add(a, v(u(l0))+12))
	cO = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4))) = cO
	cP = *I(p.Add(a, v(u(d))+60))
	*I(p.Add(a, v(u(l0))+120)) = cP
h:
	cQ = 1
	*B(p.Add(a, v(u(l0))+24)) = b(cQ)
F:
	cR = *I(p.Add(a, v(u(f))+8))
	E = cR
	goto g
C:
	ac = *I(p.Add(a, u(l0)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1432, 1))))
	if bF&2 != 0 {
		goto j
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 1756, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 52, 4)))
	ad = 1287
	ae = 0
	G = -40
U:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[7]))), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[8]))), 0, 4)))
	if ad < af {
		goto r
	}
	if aD+af <= ad {
		goto r
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	aE = 2
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+(ad-af)<<(uint(aE)%32)+ae<<(uint(aE)%32))), 0, 4)))
	aG = bJ
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 823011
	*I(p.Add(a, u(d))) = 822991
	Fn25222(m, ac, 1, 1287, aG, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto p
	}
	E = 642
	goto g
W:
	aG = 433701
	goto V
r:
	aF = G + 4
	if aF != 0 {
		ae = aD + ae
		G = aF
		goto U
	}
	goto W
p:
	return 0
q:
	E = 258
	goto g
R:
	bq = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+40)) = bq
	*I(p.Add(a, v(u(l0))+36)) = bq
	br = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+72)) = br
	*I(p.Add(a, v(u(l0))+68)) = br
	goto q
b:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(ch) < u(a7+2) {
		goto X
	}
	ci = *I(p.Add(a, v(u(c))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(ci+a7)), 0, 2))) = h(e)
	cj = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cj + 2
	goto a
K:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(am) < 2 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(ce) < u(am) {
		goto a
	}
	cf = *I(p.Add(a, v(u(c))+48))
	a6 = am + -2
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf+a6)), 0, 2))))
	if cg != 59 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = a6
	goto a
s:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	a2 = r + 4
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(b7) < u(al+a2) {
		goto Y
	}
	b8 = *I(p.Add(a, u(aH)))
	b9 = *I(p.Add(a, v(u(c))+48))
	D = b9 + al
	ca = i(u(r) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 3, 1))) = b(ca)
	*B(p.Add(a, v(u(D))+2)) = b(r)
	cb = 4
	*B(p.Add(a, v(u(D))+1)) = b(cb)
	if e == 1107 {
		goto Z
	}
	a3 = 82
aa:
	*B(p.Add(a, u(D))) = b(a3)
	if r == 0 {
		goto t
	}
	if r == 0 {
		goto t
	}
	base.MemoryCopy(m, D+4, b8, r)
t:
	cc = *I(p.Add(a, v(u(c))+8))
	a4 = cc + a2
	*I(p.Add(a, v(u(c))+8)) = a4
	a5 = a4
ab:
	*I(p.Add(a, u(c))) = a5
	goto a
L:
	aT = g + -2
	if u(aT) < u(n) {
		goto k
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+g+-4)), 0, 2))))
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+aT)), 0, 2))))
	if aV != 1100 {
		goto u
	}
	if aU != 40 {
		goto u
	}
	z = g + -4
	*I(p.Add(a, v(u(c))+8)) = z
	aW = 1102
	if u(z) < u(n) {
		s = aW
		l = z
		goto f
	}
	aj = g + -6
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+aj)), 0, 2))))
	if u(aj) < u(n) {
		goto l
	}
	aY = q + z
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+-3)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+-4)), 0, 1))))
	if b3<<8|b4&254 != 1102 {
		goto l
	}
	if aX != 44 {
		goto l
	}
	L = 1103
	C = g + -8
m:
	*I(p.Add(a, v(u(c))+8)) = C
	s = L
	l = C
	goto f
c:
	K = 76
	bU = *I(p.Add(a, u(c)))
	aN = bU + 2
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(j) < u(aN) {
		o = j
		y = K
		goto i
	}
	aO = j + -2
	if u(aO) < u(aN) {
		o = j
		y = K
		goto i
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aQ = aP + j
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ+-3)), 0, 1))))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ+-4)), 0, 1))))
	if bV<<8|bW&254 != 1100 {
		o = j
		y = K
		goto i
	}
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP+aO)), 0, 2))))
	if bX != 44 {
		o = j
		y = K
		goto i
	}
	aR = j + -4
	*I(p.Add(a, v(u(c))+8)) = aR
	o = aR
	y = 77
i:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if u(bY) < u(o+2) {
		goto ac
	}
	bZ = *I(p.Add(a, v(u(c))+48))
	aS = bZ + o
	b0 = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 1, 1))) = b(b0)
	*B(p.Add(a, u(aS))) = b(y)
	b1 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = b1 + 2
	goto a
d:
	bP = *I(p.Add(a, u(c)))
	ah = bP + 2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(aK) < u(ah) {
		goto c
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	ai = aK
ad:
	aL = bQ + -4 + ai
	bR = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL+2)), 0, 2))))
	J = ai + -2
	if u(J) < u(ah) {
		aM = 1111
		goto ae
	}
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	aM = bS
ae:
	switch bR&65535 + -43 {
	case 0, 2:
		goto af
	default:
		goto c
	}
H:
	if 651 < e {
		goto ag
	}
	if 610 < e {
		goto ah
	}
	if e == 529 {
		goto c
	}
	if e != 545 {
		goto b
	}
	goto d
I:
	switch e + -482 {
	case 0, 2:
		goto s
	case 1:
		goto b
	default:
	}
	if e == 443 {
		goto d
	}
	if e != 474 {
		goto b
	}
	goto d
J:
	if e == 292 {
		goto d
	}
	if e != 377 {
		goto b
	}
	goto d
ag:
	if 848 < e {
		goto ai
	}
	if e == 652 {
		goto c
	}
	if e == 827 {
		goto c
	}
	goto b
ah:
	if e == 611 {
		goto c
	}
	if e != 628 {
		goto b
	}
	goto d
ai:
	if e == 1107 {
		goto s
	}
	if e != 849 {
		goto b
	}
	goto d
af:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM*12)), 10740233, 1))))
	if bT != 1 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = J
	if u(ah) <= u(J) {
		ai = J
		goto ad
	}
	goto c
ac:
	b2 = 1
	*B(p.Add(a, v(u(c))+4)) = b(b2)
	goto a
u:
	if aV != 1101 {
		goto k
	}
	if aU != 40 {
		goto k
	}
	A = g + -4
	*I(p.Add(a, v(u(c))+8)) = A
	aZ = 1104
	if u(A) < u(n) {
		s = aZ
		l = A
		goto f
	}
	ak = g + -6
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+ak)), 0, 2))))
	if u(ak) < u(n) {
		goto n
	}
	a1 = q + A
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+-3)), 0, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+-4)), 0, 1))))
	if b5<<8|b6&254 != 1104 {
		goto n
	}
	if a0 != 44 {
		goto n
	}
	L = 1105
	C = g + -8
	goto m
l:
	if aX != 504 {
		s = aW
		l = z
		goto f
	}
	L = 1110
	C = aj
	goto m
n:
	if a0 != 504 {
		s = aZ
		l = A
		goto f
	}
	L = 1110
	C = ak
	goto m
Y:
	cd = 1
	*B(p.Add(a, v(u(c))+4)) = b(cd)
	a5 = al
	goto ab
Z:
	a3 = 83
	goto aa
X:
	ck = 1
	*B(p.Add(a, v(u(c))+4)) = b(ck)
	goto a
M:
	co = 1
	*B(p.Add(a, v(u(c))+4)) = b(co)
	goto a
N:
	bb = 0
	ao = bb
	bc = an
	bd = bb
aj:
	be = bd + base.B2i32(bc&255 == 10)
	bf = ao + 1
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+1+ao)), 0, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+ap)), 0, 1))))
	if cr == 24 {
		ao = bf
		bc = ap
		bd = be
		goto aj
	}
	bg = ap
	w = bf
	bh = be
	goto O
}
func Fn26094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aC, aD, t, aE, aF, w, aG, d, y, N, aH, aI, O, aJ, z, P i
	var e, A, Q, aK, aL, R, aM, C, D, aN, S, aO, k, T, aP, E i
	var aQ, V, aR, W, aS, F, l, aT, aU, aV, aW, X, aX, x, aY, Y i
	var aZ, Z, aa, a0, ab, a1, f, ac, G, a2, ad, a3, a4, ae, af, ag i
	var ah, ai, aj, a5, ak, a6, c, a7, n, al, K, am, an, a8, g, ao i
	var L, a9, ap, ba, bb, aq, ar, r, o, bc, bd, be, bf, bg, bh, s i
	var as, bi, at, au, bj, av, aw, bk, ax, ay, q, az, bl, aA, aB j
	if l2 == 19 {
		t = 1
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 288, 1))))
	t = aD
h:
	if l3 == 0 {
		goto i
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 105, 1))))
	if aE != 1 {
		goto j
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = Fn9693(m, 168, aF, 9685386)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if t&1 == 0 {
		goto k
	}
	if w == 0 {
		goto b
	}
	as = 0
	d = Fn12990(m, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = as
	y = 1
	*I(p.Add(a, v(u(d))+136)) = y
	*B(p.Add(a, v(u(d))+132)) = b(y)
	*I(p.Add(a, v(u(d))+128)) = y
	N = 0
	*I(p.Add(a, v(u(d))+112)) = N
	*I(p.Add(a, v(u(d))+120)) = l1
	aH = 8
	*B(p.Add(a, v(u(d))+98)) = b(aH)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(N)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(aI)
	bi = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	at = bi * 21
	if base.I32_wrap_i64(j(v(at)>>32)) != 0 {
		goto l
	}
	O = base.I32_wrap_i64(at)
m:
	*I(p.Add(a, v(u(d))+80)) = O
	aJ = 8
	*B(p.Add(a, v(u(d))+98)) = b(aJ)
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(z)
	*B(p.Add(a, v(u(d))+104)) = b(z)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	*B(p.Add(a, v(u(d))+132)) = b(z)
	P = 9759764
	*I(p.Add(a, u(d))) = P
	r = P
	o = d
c:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i) i)(m, o, l0, l5)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto b
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 16, 4)))
	if bg == 3 {
		goto n
	}
	Fn24138(m, l0, l5, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = o
	s = 0
d:
	return s
b:
	return 1
i:
	if l4 != 0 {
		goto e
	}
	ag = 1
	if (t^ag)&ag != 0 {
		goto e
	}
	ah = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 3
	return ah
j:
	if l4 != 0 {
		goto f
	}
	Z = 1
	if (t^Z)&Z != 0 {
		goto f
	}
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 2
	return aa
a:
	return 0
k:
	if w == 0 {
		goto b
	}
	au = 0
	e = Fn12990(m, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = au
	A = 1
	*I(p.Add(a, v(u(e))+136)) = A
	*B(p.Add(a, v(u(e))+132)) = b(A)
	*I(p.Add(a, v(u(e))+128)) = A
	Q = 0
	*I(p.Add(a, v(u(e))+112)) = Q
	*I(p.Add(a, v(u(e))+120)) = l1
	aK = 8
	*B(p.Add(a, v(u(e))+98)) = b(aK)
	*I(p.Add(a, u(e))) = 9918340
	*B(p.Add(a, v(u(e))+104)) = b(Q)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+116)) = e + 120
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(e))+111)) = b(aL)
	bj = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	av = bj * 21
	if base.I32_wrap_i64(j(v(av)>>32)) != 0 {
		goto o
	}
	R = base.I32_wrap_i64(av)
p:
	*I(p.Add(a, v(u(e))+80)) = R
	aM = 8
	*B(p.Add(a, v(u(e))+98)) = b(aM)
	C = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 2))) = h(C)
	*B(p.Add(a, v(u(e))+104)) = b(C)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	D = 1
	*I(p.Add(a, v(u(e))+80)) = D
	*I(p.Add(a, u(e))) = 9753244
	*B(p.Add(a, v(u(e))+132)) = b(C)
	aN = *I(p.Add(a, v(u(l0))+12))
	S = Fn9693(m, 120, aN, 9685386)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if S == 0 {
		s = D
		goto d
	}
	k = Fn12990(m, S)
	a = m.M
	T = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))) = b(T)
	*I(p.Add(a, u(k))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 8))) = 0
	*I(p.Add(a, v(u(k))+48)) = T
	*I(p.Add(a, v(u(k))+44)) = 15060140
	aP = 257
	*H(p.Add(a, v(u(k))+105)) = h(aP)
	*I(p.Add(a, v(u(k))+80)) = 0
	E = 1
	*B(p.Add(a, v(u(k))+103)) = b(E)
	*B(p.Add(a, v(u(k))+64)) = b(E)
	*J(p.Add(a, v(u(k))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	aQ = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aQ&4096 != 0 {
		goto q
	}
	V = 3
r:
	*I(p.Add(a, v(u(k))+52)) = V
	aR = *I(p.Add(a, v(u(l0))+12))
	W = Fn9693(m, 128, aR, 9685386)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if W == 0 {
		s = D
		goto d
	}
	F = 1
	l = Fn12990(m, W)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(l))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = base.I64_extend_i32_s(F)
	*I(p.Add(a, u(l))) = 9948728
	aT = 8
	*B(p.Add(a, v(u(l))+98)) = b(aT)
	*I(p.Add(a, v(u(l))+80)) = F
	aU = i(*B(p.Add(a, v(u(l))+107)))
	if aU&1 != 0 {
		goto s
	}
	*I(p.Add(a, v(u(l))+80)) = 2
s:
	aV = 1
	*B(p.Add(a, v(u(l))+103)) = b(aV)
	aW = *I(p.Add(a, v(u(l0))+12))
	X = Fn9693(m, 168, aW, 9685386)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if X == 0 {
		s = F
		goto d
	}
	x = Fn17569(m, X, e, k, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 160, 4))) = 2
	Y = 9747104
	*I(p.Add(a, u(x))) = Y
	aZ = 0
	*B(p.Add(a, v(u(x))+132)) = b(aZ)
	r = Y
	o = x
	goto c
l:
	O = -1
	goto m
o:
	R = -1
	goto p
q:
	V = E
	goto r
f:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = Fn9693(m, 168, a0, 9685386)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	aw = 0
	f = Fn12990(m, ab)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8))) = aw
	ac = 1
	*I(p.Add(a, v(u(f))+136)) = ac
	*B(p.Add(a, v(u(f))+132)) = b(ac)
	G = 0
	*I(p.Add(a, v(u(f))+128)) = G
	*I(p.Add(a, v(u(f))+112)) = G
	a2 = 8
	*B(p.Add(a, v(u(f))+98)) = b(a2)
	*I(p.Add(a, u(f))) = 9918340
	*B(p.Add(a, v(u(f))+104)) = b(G)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*I(p.Add(a, v(u(f))+116)) = f + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = aw
	bk = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ax = bk * 21
	if base.I32_wrap_i64(j(v(ax)>>32)) != 0 {
		goto t
	}
	ad = base.I32_wrap_i64(ax)
u:
	*I(p.Add(a, v(u(f))+80)) = ad
	a3 = 8
	*B(p.Add(a, v(u(f))+98)) = b(a3)
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(a4)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	ay = 0
	*J(p.Add(a, v(u(f))+144)) = ay
	ae = 1
	*I(p.Add(a, v(u(f))+80)) = ae
	*H(p.Add(a, v(u(f))+103)) = h(ae)
	af = 9755912
	*I(p.Add(a, u(f))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = ay
	r = af
	o = f
	goto c
t:
	ad = -1
	goto u
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l2 == 2 {
		goto g
	}
	aj = 1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 105, 1))))
	if a5&aj == 0 {
		goto g
	}
	ak = Fn9693(m, 296, ai, 9685386)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ak == 0 {
		s = aj
		goto d
	}
	c = Fn10571(m, ak, l1, l1)
	a = m.M
	a7 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(a7)
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(n)
	*B(p.Add(a, v(u(c))+104)) = b(n)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	al = 1
	*I(p.Add(a, v(u(c))+80)) = al
	*I(p.Add(a, u(c))) = 9758276
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(n)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = q
	*B(p.Add(a, v(u(c))+272)) = b(n)
	*I(p.Add(a, v(u(c))+268)) = n
	K = 15060140
	*I(p.Add(a, v(u(c))+264)) = K
	*J(p.Add(a, v(u(c))+256)) = q
	*B(p.Add(a, v(u(c))+252)) = b(n)
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = K
	*J(p.Add(a, v(u(c))+236)) = q
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = K
	*I(p.Add(a, v(u(c))+220)) = n
	*B(p.Add(a, v(u(c))+216)) = b(al)
	am = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+172)) = am + 4
	*I(p.Add(a, u(c))) = 9742324
	*I(p.Add(a, v(u(c))+136)) = 0
	r = 9742324
	o = c
	goto c
g:
	an = Fn9693(m, 168, ai, 9685386)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if an == 0 {
		goto b
	}
	az = 0
	g = Fn12990(m, an)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 8))) = az
	ao = 1
	*I(p.Add(a, v(u(g))+136)) = ao
	*B(p.Add(a, v(u(g))+132)) = b(ao)
	L = 0
	*I(p.Add(a, v(u(g))+128)) = L
	*I(p.Add(a, v(u(g))+112)) = L
	a9 = 8
	*B(p.Add(a, v(u(g))+98)) = b(a9)
	*I(p.Add(a, u(g))) = 9918340
	*B(p.Add(a, v(u(g))+104)) = b(L)
	*J(p.Add(a, v(u(g))+48)) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	*I(p.Add(a, v(u(g))+116)) = g + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 8))) = az
	bl = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aA = bl * 21
	if base.I32_wrap_i64(j(v(aA)>>32)) != 0 {
		goto v
	}
	ap = base.I32_wrap_i64(aA)
w:
	*I(p.Add(a, v(u(g))+80)) = ap
	ba = 8
	*B(p.Add(a, v(u(g))+98)) = b(ba)
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 1))) = b(bb)
	*J(p.Add(a, v(u(g))+48)) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	aB = 0
	*J(p.Add(a, v(u(g))+144)) = aB
	aq = 1
	*I(p.Add(a, v(u(g))+80)) = aq
	*H(p.Add(a, v(u(g))+103)) = h(aq)
	ar = 9756752
	*I(p.Add(a, u(g))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 8))) = aB
	r = ar
	o = g
	goto c
v:
	ap = -1
	goto w
}
func Fn26609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, d, Y, A, n, e, B, k, Z, aa, o, C, h, D, E i
	var q, ab, ac, ad, F, ae, G, af, H, r, K, ag, ah, ai, aj, ak i
	var al, L, N, am, O, P, an, ao, Q, c, ap, R, s, aq, ar, l i
	var as, t, at, au, av, f, aw, ax, ay, S, w, x, T, az, aA, aB i
	var aC, aD, aE, aF, U, aG, y, V, g, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, W, z, aS, aT i
	var aU j
	_, _, _ = ac, ak, aE
	X = m.G0
	b = X - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	n = d + 164
	e = 0
	B = n
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	Z = base.B2i32(k != A)
	if k != A {
		goto e
	}
	aa = m.G1
	o = *I(p.Add(a, v(u(d))+164))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if C == 0 {
		goto f
	}
	h = n
	D = o
	E = C
	q = o + 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+32)) = ab
	ac = Fn25243(m, E, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, v(u(b))+28)) = F
	*J(p.Add(a, v(u(b))+20)) = 0
	ae = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+16)) = ae
	G = *I(p.Add(a, v(u(b))+40))
	if G == F {
		goto h
	}
	af = *I(p.Add(a, v(u(b))+36))
	H = G << 2
	r = af
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = K
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 80, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i) i)(m, e, K, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto j
	}
	ak = Fn13954(m, b+16, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	L = H + -4
	if L != 0 {
		H = L
		r = r + 4
		goto i
	}
	N = *I(p.Add(a, v(u(b))+24))
	if N != 0 {
		goto k
	}
h:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	O = am + -1
	*I(p.Add(a, v(u(d))+172)) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O == 0 {
		Q = n
		goto l
	}
	ao = *I(p.Add(a, v(u(d))+168))
	if ao != P {
		goto m
	}
	Q = h
l:
	*I(p.Add(a, v(u(d))+168)) = Q
m:
	*I(p.Add(a, u(h))) = an
	w = h
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if T != 0 {
		h = w
		D = x
		E = T
		q = x + 4
		goto g
	}
f:
	az = *I(p.Add(a, u(d)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 224, 4)))
	m.T0[aA].(func(*base.Module, i))(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
b:
	m.G0 = b + 48
	return Z
e:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+32)) = aD
	aE = Fn25243(m, aC, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(b))+40))
	if U == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(b))+36))
	y = aG
	V = U << 2
o:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 188, 4)))
	aU = m.T0[aI].(func(*base.Module, i) j)(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aU&4611686018427387904 == 0 {
		goto c
	}
	aK = *I(p.Add(a, u(g)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 116, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 12 {
		goto b
	}
	if e != 0 {
		goto p
	}
	z = g
q:
	aS = Fn26606(m, z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		e = z
		B = k
		goto d
	}
	goto b
a:
	return 0
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 0
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, v(u(c))+168)) = c + 164
	ap = *I(p.Add(a, v(u(b))+20))
	R = N << 2
	s = ap
r:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aa+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	t = *I(p.Add(a, v(u(l))+4))
	if u(as-t) < 8 {
		goto s
	}
	*I(p.Add(a, v(u(l))+4)) = t + 8
	f = t
t:
	if f != 0 {
		goto u
	}
	aw = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = 0
v:
	S = R + -4
	if S != 0 {
		R = S
		s = s + 4
		goto r
	}
	*I(p.Add(a, u(q))) = c
	w = D
	goto n
s:
	at = Fn52150(m, l, 8)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		f = at
		goto t
	}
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
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = aq
	ax = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = f
	ay = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = ay + 1
	goto v
c:
	W = V + -4
	if W != 0 {
		y = y + 4
		V = W
		goto o
	}
	goto b
p:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 80, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, e, g, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		z = e
		goto q
	}
	goto c
	goto c
}
func Fn26946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, U, V, aO, W, aP, k, B, X, C, D, s, Y, Z, aQ, aa i
	var aR, ab, aS, ac, f, t, l, E, g, F, b, c, h, ad, w, ae i
	var x, G, y, af, ag, aT, ah, aU, aV, H, aW, j, ai, aX, aY, aj i
	var aZ, ak, a0, al, a1, am, a2, an, a3, ao, a4, ap, a5, aq, a6, ar i
	var a7, as, a8, at, a9, au, ba, n, z, J, K, o, L, av, aw, ax i
	var N, O, P, q, Q, R, S, ay, az, aA, bb, A, aB, aC, aD, aE i
	var bc, aF, aG, aH, aI, aJ, r, aK, bd, be, T, aL, aM, bf, aN, bg i
	var d i
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	o = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(K) < u(L) {
		goto n
	}
	if u(K) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(l0))+4)) = n
	if u(L) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = n
b:
	av = l0 + 12
	if av == l1 {
		d = e
		goto a
	}
	aw = 8
	N = l0 + aw
	P = aw
	Q = av
	S = 0
	ax = N
	O = P
	q = Q
	R = S
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if u(bb) <= u(az) {
		aH = R
		goto g
	}
	A = O
	aB = aA
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A+4)), 0, 4))) = aB
	if A != 0 {
		goto q
	}
	aF = l0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = ay
	aG = R + 1
	if aG != 8 {
		aH = aG
		goto g
	}
	return base.B2i32(q+4 == l1)
a:
	return d
c:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(be) <= u(bd) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aK
	*I(p.Add(a, u(ac))) = r
	T = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aM = *I(p.Add(a, v(u(l0))+4))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if u(bf) <= u(aL) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aM
	*I(p.Add(a, v(u(l0))+4)) = T
	aN = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if u(bg) <= u(aL) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aN
	*I(p.Add(a, u(l0))) = T
	return 1
h:
	r = f
	goto c
m:
	b = l0 + 4
	c = l0 + 8
	h = l0 + 12
	ad = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(G) < u(af) {
		goto s
	}
	if u(ae) < u(G) {
		goto t
	}
	j = w
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if u(aY) <= u(aX) {
		goto f
	}
	*I(p.Add(a, u(c))) = ai
	*I(p.Add(a, u(h))) = j
	aj = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, u(b)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if u(a0) <= u(aZ) {
		goto f
	}
	*I(p.Add(a, u(b))) = aj
	*I(p.Add(a, u(c))) = ak
	al = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if u(a2) <= u(a1) {
		goto f
	}
	*I(p.Add(a, u(l0))) = al
	*I(p.Add(a, u(b))) = am
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if u(a4) <= u(a3) {
		goto e
	}
	*I(p.Add(a, u(h))) = an
	*I(p.Add(a, u(ad))) = ao
	ap = *I(p.Add(a, u(h)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if u(a6) <= u(a5) {
		goto e
	}
	*I(p.Add(a, u(c))) = ap
	*I(p.Add(a, u(h))) = aq
	ar = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if u(a8) <= u(a7) {
		goto e
	}
	*I(p.Add(a, u(b))) = ar
	*I(p.Add(a, u(c))) = as
	at = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if u(ba) <= u(a9) {
		goto e
	}
	*I(p.Add(a, u(l0))) = at
	*I(p.Add(a, u(b))) = au
e:
	return 1
l:
	ac = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(E) < u(F) {
		goto u
	}
	if u(E) <= u(t) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = f
	if u(F) <= u(t) {
		r = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	r = l
	goto c
k:
	k = l1 + -4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	s = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(D) < u(Y) {
		goto v
	}
	if u(D) <= u(X) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, u(k))) = C
	Z = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if u(aR) <= u(aQ) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aa
	*I(p.Add(a, u(l0))) = Z
	return 1
j:
	U = l1 + -4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if u(aP) <= u(aO) {
		d = e
		goto a
	}
	*I(p.Add(a, u(l0))) = V
	*I(p.Add(a, u(U))) = W
	return 1
v:
	if !(u(D) <= u(X)) {
		*I(p.Add(a, u(l0))) = B
		*I(p.Add(a, u(k))) = s
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = C
	ab = *I(p.Add(a, u(k)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if u(Y) <= u(aS) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(k))) = s
	return 1
u:
	if u(E) <= u(t) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, u(l0))) = f
x:
	r = g
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = l
	if u(F) <= u(t) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = f
	goto x
s:
	if u(G) <= u(ae) {
		goto y
	}
	*I(p.Add(a, u(l0))) = w
z:
	*I(p.Add(a, u(c))) = y
	j = y
	goto d
t:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, u(c))) = x
	ag = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if u(aU) <= u(aT) {
		j = x
		goto d
	}
	*I(p.Add(a, u(l0))) = ag
	*I(p.Add(a, u(b))) = ah
	aV = *I(p.Add(a, u(c)))
	j = aV
	goto d
y:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(b))) = y
	H = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if u(af) <= u(aW) {
		j = H
		goto d
	}
	*I(p.Add(a, u(b))) = H
	goto z
n:
	if !(u(K) <= u(z)) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = n
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = J
	if u(L) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = n
	goto b
A:
	d = 1
	goto a
g:
	aI = 4
	aJ = q + aI
	if aJ != l1 {
		N = q
		P = O + aI
		Q = aJ
		S = aH
		ax = N
		O = P
		q = Q
		R = S
		goto o
	}
	goto A
i:
	aF = aD + 4
	goto r
q:
	aC = A + -4
	aD = aC + l0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if u(az) < u(bc) {
		A = aC
		aB = aE
		goto p
	}
	goto i
	goto i
}
func Fn27524(m *base.Module) {
	a := m.M
	var P, Q, R, f, d, T, U, g, V, W, h, X, Y, k, Z, aa i
	var l, ab, ac, n, ad, ae, o, af, ag, q, ah, ai, r, aj, ak, s i
	var al, am, t, an, ao, w, ap, aq, x, ar, as, y, at, au, z, av i
	var aw, A, ax, ay, B, az, aA, C, aB, aC, D, aD, aE, E, aF, aG i
	var F, aH, aI, G, aJ, aK, H, aL, aM, J, aN, aO, K, aP, aQ, L i
	var aR, aS, N, aT, aU, O, aV, aW, b, c, aX, e, aY, aZ, a0, a1 i
	var a2 i
	var a3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, T, V, X, Z, ab, ad, af, ah, aj, al, an, ap, ar, at, av
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, az, aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT, aV, a1
	P = m.G0
	Q = Fn9646(m, 17906976, 144983)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		b = 17906976
		c = 1
		goto a
	}
	f = 17906988
	d = 0
	T = Fn9646(m, f, 106156)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		b = f
		c = d
		goto a
	}
	g = 17907000
	V = Fn9646(m, g, 111859)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		b = g
		c = d
		goto a
	}
	h = 17907012
	X = Fn9646(m, h, 113814)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		b = h
		c = d
		goto a
	}
	k = 17907024
	Z = Fn9646(m, k, 145007)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		b = k
		c = d
		goto a
	}
	l = 17907036
	ab = Fn9646(m, l, 329002)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		b = l
		c = d
		goto a
	}
	n = 17907048
	ad = Fn9646(m, n, 428020)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		b = n
		c = d
		goto a
	}
	o = 17907060
	af = Fn9646(m, o, 544216)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		b = o
		c = d
		goto a
	}
	q = 17907072
	ah = Fn9646(m, q, 331835)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		b = q
		c = d
		goto a
	}
	r = 17907084
	aj = Fn9646(m, r, 68529)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		b = r
		c = d
		goto a
	}
	s = 17907096
	al = Fn9646(m, s, 232488)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		b = s
		c = d
		goto a
	}
	t = 17907108
	an = Fn9646(m, t, 143976)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		b = t
		c = d
		goto a
	}
	w = 17907120
	ap = Fn9646(m, w, 305134)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		b = w
		c = d
		goto a
	}
	x = 17907132
	ar = Fn9646(m, x, 331718)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		b = x
		c = d
		goto a
	}
	y = 17907144
	at = Fn9646(m, y, 27322)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		b = y
		c = d
		goto a
	}
	z = 17907156
	av = Fn9646(m, z, 283194)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		b = z
		c = d
		goto a
	}
	A = 17907168
	ax = Fn9646(m, A, 106168)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		b = A
		c = d
		goto a
	}
	B = 17907180
	az = Fn9646(m, B, 113867)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		b = B
		c = d
		goto a
	}
	C = 17907192
	aB = Fn9646(m, C, 227469)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		b = C
		c = d
		goto a
	}
	D = 17907204
	aD = Fn9646(m, D, 387319)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		b = D
		c = d
		goto a
	}
	E = 17907216
	aF = Fn9646(m, E, 111814)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		b = E
		c = d
		goto a
	}
	F = 17907228
	aH = Fn9646(m, F, 145971)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		b = F
		c = d
		goto a
	}
	G = 17907240
	aJ = Fn9646(m, G, 428426)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		b = G
		c = d
		goto a
	}
	H = 17907252
	aL = Fn9646(m, H, 102506)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		b = H
		c = d
		goto a
	}
	J = 17907264
	aN = Fn9646(m, J, 362508)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		b = J
		c = d
		goto a
	}
	K = 17907276
	aP = Fn9646(m, K, 104280)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		b = K
		c = d
		goto a
	}
	L = 17907288
	aR = Fn9646(m, L, 155987)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		b = L
		c = d
		goto a
	}
	N = 17907300
	aT = Fn9646(m, N, 57328)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		b = N
		c = d
		goto a
	}
	O = 17907312
	aV = Fn9646(m, O, 9359917)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		b = O
		c = d
		goto a
	}
	a1 = Fn9255(m, 15325, 0, 1024)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	return
a:
	aX = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = P
	if c != 0 {
		goto c
	}
	e = b + -12
d:
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if -1 < aY {
		goto e
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
e:
	if e != 17906976 {
		e = e + -12
		goto d
	}
c:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
b:
	return
}
func Fn29018(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, d, ak, al, am, n, K, L, an, ao, e, N, O, P, Q, R i
	var ap, aq, ar, T, c, V, W, X, Y, as, at, au, g, av, Z, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, b, aG, aH, s, aa, o, aI i
	var ab, f, ac, t, aJ, aK, aL, ad, h, aM, w, x, aN, aO, y, ae i
	var q, af, z, ag, A, aP, C, D, aQ, E, F, aR, aS, aT, aU, aV i
	var aW, aX, ah, aY, ai, aZ, a0, a1, a2, a3, a4, a5, a6, a7, G i
	var a8, H, a9, ba, bb, l, bc, bd, be, bf, bg, bh, r, bi, bj, bk j
	var bl, bm, bn, bo j
	_, _, _, _, _, _, _ = ap, aT, aW, a0, a2, a5, a6
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if ak != 1 {
		G = 0
		goto b
	}
	al = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18367084, 4))) = al
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8)))
	am = m.G0
	n = am - 32
	K = n + 16
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = H
	L = n + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = H
	a9 = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, base.MemoryEA(m, 18367060, 0, 8))) = a9
	ba = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, 18367068, 0, 8))) = ba
	bb = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, 18367076, 0, 8))) = bb
	an = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18367136, 4))) = an
	ao = m.G0
	e = ao - 48
	N = e + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = l
	O = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = l
	P = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = l
	Q = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = l
	R = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	bc = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, 18367088, 0, 8))) = bc
	bd = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, 18367096, 0, 8))) = bd
	be = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, 18367104, 0, 8))) = be
	bf = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, 18367112, 0, 8))) = bf
	bg = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, 18367120, 0, 8))) = bg
	bh = *J(p.Add(a, u(R)))
	*J(p.Add(a, base.MemoryEA(m, 18367128, 0, 8))) = bh
	ap = 18367152
	aq = 0
	ar = m.G0
	T = 48
	c = ar - T
	m.G0 = c
	V = c + 16
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = r
	W = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = r
	X = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = r
	Y = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	bi = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, 18367152, 0, 8))) = bi
	bj = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, 18367160, 0, 8))) = bj
	bk = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, 18367168, 0, 8))) = bk
	bl = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, 18367176, 0, 8))) = bl
	as = *I(p.Add(a, u(Y)))
	*I(p.Add(a, base.MemoryEA(m, 18367184, 0, 4))) = as
	Fn9507(m)
	a = m.M
	at = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[17])) = at
	au = *I(p.Add(a, k[18]))
	*I(p.Add(a, k[19])) = au
	Fn9508(m)
	a = m.M
	m.G0 = c + T
	*I(p.Add(a, base.MemoryEA(m, 18367152, 12, 4))) = 0
	g = Fn9013(m, 20, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = a8
	Z = g + 8
	aw = i(*S(p.Add(a, v(u(l0))+35)))
	if aw < 0 {
		goto h
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = bm
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = ax
i:
	aC = 0
	aD = *I(p.Add(a, k[20]))
	aE = Fn61424(m, aD, aC, 18367056, 18367152, 16091, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto j
	}
	b = Fn9626(m, d+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = 0
	aa = Fn64572(m, aH, 65536, s, s)
	a = m.M
	if aa == s {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 1
k:
	o = 0
	aI = *I(p.Add(a, u(b)))
	ab = Fn64572(m, aI, 2, o, o)
	a = m.M
	if ab == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 13293
l:
	f = o
m:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if ac == 47 {
		goto e
	}
	if ac == 92 {
		goto e
	}
	f = f + -1
	goto m
b:
	m.G0 = d + 32
	return G
d:
	G = 1
	goto b
a:
	return 0
h:
	ay = *I(p.Add(a, v(u(l0))+24))
	az = *I(p.Add(a, v(u(l0))+28))
	Fn7948(m, Z, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto i
	}
	aB = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, g)
	a = m.M
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
n:
	a6 = Fn9629(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
j:
	ah = 18367060
	aY = i(*B(p.Add(a, k[22])))
	if aY&15 != 0 {
		goto o
	}
	ai = 0
	aZ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if aZ == ai {
		goto p
	}
o:
	a0 = Fn9547(m, ah, 0)
	a = m.M
p:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18367148, 1))))
	if a1 != 0 {
		goto q
	}
r:
	a2 = Fn9520(m, 18367088, 18367060, 0)
	a = m.M
	a3 = 0
	a4 = i(*B(p.Add(a, k[23])))
	if a4 == a3 {
		goto r
	}
q:
	a5 = Fn9550(m, 18367060)
	a = m.M
	G = 0
	goto b
e:
	t = 0
	if f != -23 {
		h = t
		goto c
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	if aJ != 112 {
		h = t
		goto c
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[25]))), 0, 1))))
	if aK != 108 {
		h = t
		goto c
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[26]))), 0, 1))))
	if aL == 95 {
		goto s
	}
	ad = 0
t:
	h = ad
c:
	if h == 0 {
		goto f
	}
	aM = *I(p.Add(a, u(b)))
	w = 0
	x = Fn64572(m, aM, 512, w, w)
	a = m.M
	if x == w {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = h
	aN = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aN
f:
	aO = *I(p.Add(a, u(b)))
	y = 0
	ae = Fn64572(m, aO, 128, y, y)
	a = m.M
	if ae == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 1232
u:
	q = 50
v:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[27]))), 0, 1))))
	if af == 47 {
		goto g
	}
	if af == 92 {
		goto g
	}
	z = -1
	ag = q + z
	if ag != z {
		q = ag
		goto v
	}
	A = z
w:
	aP = *I(p.Add(a, u(b)))
	C = 0
	D = Fn64572(m, aP, 64, C, C)
	a = m.M
	if D == C {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 49 - A
	*I(p.Add(a, u(D))) = A + 510710
x:
	aQ = *I(p.Add(a, u(b)))
	E = 0
	F = Fn64572(m, aQ, 256, E, E)
	a = m.M
	if F == E {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 18
	*I(p.Add(a, u(F))) = 489741
y:
	aR = m.G4
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aS
	aT = Fn9627(m, b, 13293, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto z
	}
	goto n
s:
	ad = 305676
	goto t
z:
	aV = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aW = Fn9629(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
g:
	A = q
	goto w
}
func Fn30805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, c, ar, e, E, F, G, as, at, K, f, au, L, l, o, g i
	var w, q, av, aw, ax, ay, az, N, aA, aB, x, aC, O, aD, P, aE i
	var aF, y, Q, aG, aH, R, S, T, aI, z, U, aJ, k, aK, aL, aM i
	var aN, V, n, W, aO, aP, aQ, aR, aS, aT, aU, aV, A, aW, aX, X i
	var Y, Z, aY, aZ, a0, aa, ab, a1, a2, ac, ad, ae, af, ag, ah, a3 i
	var C i
	var r, ai, aj, s, ak, al, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd j
	var be, bf, bg j
	var bh, bi, bj, bk, am, an, bl, bm, ao, ap, t, bn, bo d
	_, _ = aA, aW
	aq = m.G0
	c = aq - 272
	m.G0 = c
	ar = base.I32_div_s(l2-l1, i(24))
	if l2 == l1 {
		goto a
	}
	e = c + 168
	r = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = r
	*J(p.Add(a, v(u(e))+32)) = r
	E = -1
	*I(p.Add(a, v(u(e))+16)) = E
	ai = -1
	*J(p.Add(a, v(u(e))+8)) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = r
	*J(p.Add(a, v(u(e))+56)) = r
	F = 10841320
	*I(p.Add(a, v(u(e))+24)) = F
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = aj
	*J(p.Add(a, v(u(e))+72)) = ai
	*I(p.Add(a, v(u(e))+48)) = F
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 2))) = h(G)
	*I(p.Add(a, v(u(e))+92)) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(G)
	Fn30813(m, c+192)
	a = m.M
	*J(p.Add(a, u(e))) = aj
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 10841320
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bh
	bi = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+152)) = bi
	K = c + 176
	f = c + 192
	au = base.I32_div_s(at-as, i(104))
	L = 1
	l = l1 + 40
	o = L
	g = au
	w = 0
	q = L
f:
	if l+-16 != l2 {
		goto g
	}
	av = *I(p.Add(a, v(u(e))+80))
	if av == 0 {
		x = g
		goto h
	}
	aw = i(*B(p.Add(a, v(u(e))+88)))
	if aw != 0 {
		N = g
		goto i
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = *I(p.Add(a, u(l0)))
	az = base.I32_div_s(ax-ay, i(104))
	N = az
i:
	aA = Fn30808(m, l0, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	x = N
h:
	aC = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, u(l0)))
	aD = base.I32_div_s(aC-O, i(104))
	if u(aD) <= u(x) {
		goto a
	}
	P = O + x*104
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 1))))
	if aE != 0 {
		goto a
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 97, 1))) = b(aF)
a:
	m.G0 = c + 272
	return
g:
	*I(p.Add(a, v(u(c))+120)) = 10841320
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = bj
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
	*D(p.Add(a, v(u(c))+128)) = bk
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+112)) = c + 144
	*J(p.Add(a, v(u(c))+104)) = 0
	y = c + 112
	Q = c + 104
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	aH = *I(p.Add(a, u(y)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	if base.F64_lt(am, an) != 0 {
		goto j
	}
	R = 0
k:
	if base.F64_gt(am, an) != 0 {
		goto l
	}
	S = R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = S
	Fn30814(m, y, Q)
	a = m.M
	T = 0
	aI = *I(p.Add(a, v(u(c))+104))
	if aI != 0 {
		n = T
		goto c
	}
	z = c + 112
	U = 0
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bl
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 8)))
	*D(p.Add(a, u(k))) = bm
	aM = Fn29370(m, k+8, k)
	a = m.M
	if aM == U {
		V = U
		goto n
	}
	aN = Fn30815(m, z)
	a = m.M
	V = aN
n:
	m.G0 = k + 16
	if V == 0 {
		n = T
		goto c
	}
	*J(p.Add(a, v(u(c))+104)) = -420906795107
	n = 1
c:
	W = *I(p.Add(a, v(u(e))+80))
	if W == 0 {
		aa = g
		goto o
	}
	aO = *I(p.Add(a, v(u(c))+104))
	aP = *I(p.Add(a, u(e)))
	if aO != aP {
		goto d
	}
	if u(l6) < u(W) {
		goto d
	}
	aQ = *I(p.Add(a, v(u(c))+108))
	aR = *I(p.Add(a, v(u(e))+4))
	if aQ == aR {
		ae = g
		goto e
	}
d:
	aS = i(*B(p.Add(a, v(u(e))+88)))
	if aS != 0 {
		A = g
		goto p
	}
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = *I(p.Add(a, u(l0)))
	aV = base.I32_div_s(aT-aU, i(104))
	A = aV
p:
	aW = Fn30808(m, l0, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	s = 9221120237041090560
	*J(p.Add(a, v(u(c))+40)) = s
	*J(p.Add(a, v(u(c))+32)) = s
	X = -1
	*I(p.Add(a, v(u(c))+16)) = X
	ak = -1
	*J(p.Add(a, v(u(c))+8)) = ak
	*J(p.Add(a, v(u(c))+64)) = s
	*J(p.Add(a, v(u(c))+56)) = s
	Y = 10841320
	*I(p.Add(a, v(u(c))+24)) = Y
	al = 0
	*J(p.Add(a, v(u(c))+80)) = al
	*J(p.Add(a, v(u(c))+72)) = ak
	*I(p.Add(a, v(u(c))+48)) = Y
	Z = 0
	*H(p.Add(a, v(u(c))+96)) = h(Z)
	*I(p.Add(a, v(u(c))+92)) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(Z)
	Fn30813(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = al
	a4 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = bb
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 2))) = h(aY)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = aZ
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bc
	a0 = *I(p.Add(a, v(u(e))+80))
	if a0 != 0 {
		ae = A
		goto e
	}
	aa = A
o:
	ab = -1
	*I(p.Add(a, v(u(e))+72)) = o + ab
	*I(p.Add(a, v(u(e))+92)) = w
	*B(p.Add(a, v(u(e))+88)) = b(n)
	*I(p.Add(a, v(u(e))+84)) = ar
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bd
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = a1
	if (n|(q^ab))&1 != 0 {
		ac = q
		goto q
	}
	a2 = 1
	*B(p.Add(a, v(u(e))+96)) = b(a2)
	ac = 0
q:
	be = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(e))) = be
	ad = c + 144
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = ap
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = ap
	*D(p.Add(a, v(u(f))+32)) = ao
	Fn30812(m, f, c+120)
	a = m.M
	ag = aa
	ah = ac
r:
	*I(p.Add(a, v(u(e))+76)) = o
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bf
	a3 = *I(p.Add(a, v(u(e))+80))
	C = 1
	*I(p.Add(a, v(u(e))+80)) = a3 + C
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bg
	l = l + 24
	o = o + C
	g = ag
	w = w + (n ^ C)
	q = ah
	goto f
b:
	return
j:
	R = -1
	goto k
l:
	S = 1
	goto m
e:
	af = c + 120
	t = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(t, bn) == 0 {
		goto s
	}
	*D(p.Add(a, v(u(f))+8)) = t
s:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(t, bo) == 0 {
		goto t
	}
	*D(p.Add(a, v(u(f))+32)) = t
t:
	Fn30828(m, f, af)
	a = m.M
	ag = ae
	ah = q
	goto r
}
func Fn31528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, d, U, V, z, c, A, C, W, b, t, D, N, X, g, aF i
	var w, aG, aH, E, aI, aJ, F, aK, aL, Y, aM, aN, Z, aO, aP, aQ i
	var aR, aS, aT, aU, aV, O, aW, aX, aa, aY, h, ab, ac, ad, ae, af i
	var ag, aZ, a0, n, ah, ai, P, q, Q, a1, aj, G, r, ak, al, am i
	var an, a2, a3, o, ao, ap, s, R, S, a4, aq, e, a5, a6, f, a7 i
	var ar, as, a8, at, a9, ba, au, av, aw, ax, bb, ay, k, bc, x, bd i
	var be, H, bf, bg, K, bh, bi, az, bj, bk, aA, bl, bm, bn, bo, bp i
	var bq, br, bs, T, bt, bu, aB, bv, l, bw, L, y, bx, aC, aD, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO j
	var bP, bQ, bR, bS, bT, bU, bV, bW j
	_, _, _, _, _, _, _ = aZ, a6, a7, a8, a9, ba, bb
	aE = m.G0
	d = aE - 80
	m.G0 = d
	U = d + 64
	V = d + 72
	z = l0
	c = l1
	A = l3
	C = l4
d:
	W = c + -80
	b = z
	t = C
	D = 1 - A
k:
	N = c - b
	X = base.I32_div_s(N, i(80))
	switch X {
	case 0, 1:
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
	if 1919 < N {
		goto p
	}
	if t&1 == 0 {
		goto q
	}
	a0 = m.G0
	n = a0 - 80
	m.G0 = n
	if b == c {
		goto e
	}
	ah = n + 24
	ai = n + 8
	P = 0
	q = b
r:
	Q = q + 80
	if Q == c {
		goto e
	}
	a1 = Fn31529(m, l2, Q, q)
	a = m.M
	if a1 == 0 {
		goto s
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = bF
	aj = n + 16
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(q+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = bG
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10841320
	base.MemoryCopy(m, ah, q+104, i(52))
	G = P
t:
	r = b + G
	ak = r + 16
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+96)), 0, 8))) = bH
	al = r + 8
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8))) = bI
	am = r + 24
	base.MemoryCopy(m, r+104, am, i(52))
	if G == 0 {
		goto u
	}
	an = G + -80
	a2 = Fn31529(m, l2, n, an+b)
	a = m.M
	if a2 != 0 {
		G = an
		goto t
	}
u:
	bJ = *J(p.Add(a, u(aj)))
	*J(p.Add(a, u(ak))) = bJ
	bK = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(al))) = bK
	base.MemoryCopy(m, am, ah, i(52))
s:
	P = P + 80
	q = Q
	goto r
v:
	m.G0 = d + 80
	return
a:
	goto v
w:
	Fn31537(m, d+8, b, c, l2)
	a = m.M
	L = 0 - D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if bx != 1 {
		goto f
	}
	aC = Fn31538(m, b, y, l2)
	a = m.M
	aD = y + 80
	by = Fn31538(m, aD, c, l2)
	a = m.M
	if by == 0 {
		goto x
	}
	if aC == 0 {
		z = b
		c = y
		A = L
		C = t
		goto d
	}
	goto a
o:
	Fn31532(m, b, b+80, b+160, b+240, c+-80, l2)
	a = m.M
	goto a
n:
	Fn31531(m, b, b+80, b+160, c+-80, l2)
	a = m.M
	goto a
m:
	aZ = Fn31530(m, b, b+80, c+-80, l2)
	a = m.M
	goto a
l:
	g = c + -80
	aF = m.G0
	w = aF - 16
	m.G0 = w
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	E = Fn29558(m, aG, aH, g)
	a = m.M
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, v(u(l2))+4))
	F = Fn29558(m, aI, aJ, b)
	a = m.M
	if E|F != 0 {
		goto y
	}
	aK = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, v(u(l2))+4))
	Y = Fn29555(m, aK, aL, g)
	a = m.M
	aM = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, v(u(l2))+4))
	Z = Fn29555(m, aM, aN, b)
	a = m.M
	if Y == Z {
		goto z
	}
	h = base.B2i32(Y < Z)
b:
	m.G0 = w + 16
	if h == 0 {
		goto a
	}
	ab = d + 72
	ac = b + 16
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = bz
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = bA
	ad = b + 24
	base.MemoryCopy(m, d+8, ad, i(52))
	ae = c + -72
	af = c + -64
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, u(ac))) = bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = bC
	ag = c + -56
	base.MemoryCopy(m, ad, ag, i(52))
	bD = *J(p.Add(a, u(ab)))
	*J(p.Add(a, u(af))) = bD
	bE = *J(p.Add(a, v(u(d))+64))
	*J(p.Add(a, u(ae))) = bE
	base.MemoryCopy(m, ag, d+8, i(52))
	goto a
y:
	if E != 0 {
		goto g
	}
	aP = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, v(u(l2))+4))
	aR = Fn29555(m, aP, aQ, g)
	a = m.M
	if aR != -1 {
		goto g
	}
	h = 1
	goto b
z:
	aO = Fn31539(m, w+15, g, b)
	a = m.M
	h = aO
	goto b
g:
	if F != 0 {
		goto A
	}
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, v(u(l2))+4))
	aU = Fn29555(m, aS, aT, b)
	a = m.M
	if aU == -1 {
		h = 0
		goto b
	}
A:
	if E != F {
		h = base.B2i32(E < F)
		goto b
	}
	aV = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, aV, g, b)
	a = m.M
	if O == 0 {
		aW = Fn31539(m, w+15, g, b)
		a = m.M
		h = aW
		goto b
	}
	aX = *I(p.Add(a, v(u(l2))+4))
	aa = Fn29558(m, aX, b, g)
	a = m.M
	if O != 0-aa {
		aY = Fn31539(m, w+15, g, b)
		a = m.M
		h = aY
		goto b
	}
	h = base.B2i32(aa < O)
	goto b
p:
	if D != 1 {
		goto B
	}
	if b == c {
		goto C
	}
	a6 = Fn31540(m, b, c, c, l2)
	a = m.M
C:
	goto a
q:
	a3 = m.G0
	o = a3 - 80
	m.G0 = o
	if b == c {
		goto h
	}
	ao = o + 24
	ap = o + 8
	s = b
	R = b + -80
D:
	S = s + 80
	if S == c {
		goto h
	}
	a4 = Fn31529(m, l2, S, s)
	a = m.M
	if a4 == 0 {
		goto E
	}
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = bL
	aq = o + 16
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(s+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = bM
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10841320
	base.MemoryCopy(m, ao, s+104, i(52))
	e = R
F:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+176)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+168)), 0, 8))) = bO
	base.MemoryCopy(m, e+184, e+104, i(52))
	a5 = Fn31529(m, l2, o, e)
	a = m.M
	if a5 != 0 {
		e = e + -80
		goto F
	}
	bP = *J(p.Add(a, u(ap)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = bP
	bQ = *J(p.Add(a, u(aq)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = bQ
	base.MemoryCopy(m, e+104, ao, i(52))
E:
	s = S
	R = R + 80
	goto D
e:
	m.G0 = n + 80
	goto a
h:
	m.G0 = o + 80
	goto a
B:
	f = b + i(u(X)>>1)*80
	if u(N) < 10241 {
		goto G
	}
	a7 = Fn31530(m, b, f, W, l2)
	a = m.M
	ar = 80
	as = f + -80
	a8 = Fn31530(m, b+ar, as, c+-160, l2)
	a = m.M
	at = f + ar
	a9 = Fn31530(m, b+160, at, c+-240, l2)
	a = m.M
	ba = Fn31530(m, as, f, at, l2)
	a = m.M
	au = b + 16
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bS
	av = b + 24
	base.MemoryCopy(m, d+8, av, i(52))
	aw = f + 16
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = bU
	ax = f + 24
	base.MemoryCopy(m, av, ax, i(52))
	bV = *J(p.Add(a, u(V)))
	*J(p.Add(a, u(aw))) = bV
	bW = *J(p.Add(a, u(U)))
	*J(p.Add(a, v(u(f))+8)) = bW
	base.MemoryCopy(m, ax, d+8, i(52))
H:
	ay = t & 1
	if ay != 0 {
		goto i
	}
	k = b + -80
	bc = m.G0
	x = bc - 16
	m.G0 = x
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn29558(m, bd, be, k)
	a = m.M
	bf = *I(p.Add(a, u(l2)))
	bg = *I(p.Add(a, v(u(l2))+4))
	K = Fn29558(m, bf, bg, b)
	a = m.M
	if H|K != 0 {
		goto I
	}
	bh = *I(p.Add(a, u(l2)))
	bi = *I(p.Add(a, v(u(l2))+4))
	az = Fn29555(m, bh, bi, k)
	a = m.M
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, v(u(l2))+4))
	aA = Fn29555(m, bj, bk, b)
	a = m.M
	if az == aA {
		goto J
	}
	l = base.B2i32(az < aA)
c:
	m.G0 = x + 16
	if l != 0 {
		goto i
	}
	bw = Fn31536(m, b, c, l2)
	a = m.M
	b = bw
	t = 0
	D = D + 1
	goto k
G:
	bb = Fn31530(m, f, b, W, l2)
	a = m.M
	goto H
i:
	goto w
I:
	if H != 0 {
		goto j
	}
	bm = *I(p.Add(a, u(l2)))
	bn = *I(p.Add(a, v(u(l2))+4))
	bo = Fn29555(m, bm, bn, k)
	a = m.M
	if bo != -1 {
		goto j
	}
	l = 1
	goto c
J:
	bl = Fn31539(m, x+15, k, b)
	a = m.M
	l = bl
	goto c
j:
	if K != 0 {
		goto K
	}
	bp = *I(p.Add(a, u(l2)))
	bq = *I(p.Add(a, v(u(l2))+4))
	br = Fn29555(m, bp, bq, b)
	a = m.M
	if br == -1 {
		l = 0
		goto c
	}
K:
	if H != K {
		l = base.B2i32(H < K)
		goto c
	}
	bs = *I(p.Add(a, v(u(l2))+4))
	T = Fn29558(m, bs, k, b)
	a = m.M
	if T == 0 {
		bt = Fn31539(m, x+15, k, b)
		a = m.M
		l = bt
		goto c
	}
	bu = *I(p.Add(a, v(u(l2))+4))
	aB = Fn29558(m, bu, b, k)
	a = m.M
	if T != 0-aB {
		bv = Fn31539(m, x+15, k, b)
		a = m.M
		l = bv
		goto c
	}
	l = base.B2i32(aB < T)
	goto c
f:
	Fn31528(m, b, y, l2, L, ay)
	a = m.M
	z = y + 80
	A = L
	C = 0
	goto d
x:
	if aC == 0 {
		goto f
	}
	z = aD
	A = L
	C = t
	goto d
}
func Fn33468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, d, r, s, h, c, k, l, t, b, f, n, q, w, R, S i
	var x, y, z, A, C, D, T, U, V, W, X, Y, Z, aa, e, ab i
	var ac, E, ad, ae, F, af, ag, ah, ai, G, H, K, L, aj, ak, N i
	var al, am, an, ao, ap, o, g, aq, O, ar, P, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG j
	_, _, _, _, _, _, _ = T, Z, ab, ad, af, ah, aj
	Q = m.G0
	d = Q - 80
	m.G0 = d
	r = d + 64
	s = d + 72
	h = l0
	c = l1
	k = l3
	l = l4
c:
	t = c + -80
	b = h
	f = l
	n = 1 - k
f:
	q = c - b
	w = base.I32_div_s(q, i(80))
	switch w {
	case 0, 1:
		goto b
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	if 1919 < q {
		goto k
	}
	if f&1 == 0 {
		goto l
	}
	Fn33473(m, b, c, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = d + 80
	return
m:
	Fn33477(m, d+8, b, c, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = 0 - n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aq != 1 {
		goto d
	}
	O = Fn33478(m, b, g, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = g + 80
	as = Fn33478(m, P, c, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto n
	}
	if O == 0 {
		h = b
		c = g
		k = o
		l = f
		goto c
	}
	goto b
j:
	Fn33472(m, b, b+80, b+160, b+240, c+-80, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	Fn33471(m, b, b+80, b+160, c+-80, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	T = Fn33470(m, b, b+80, c+-80, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	R = Fn33469(m, l2, c+-80, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	x = d + 72
	y = b + 16
	av = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aw
	z = b + 24
	base.MemoryCopy(m, d+8, z, i(52))
	A = c + -72
	C = c + -64
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(y))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = ay
	D = c + -56
	base.MemoryCopy(m, z, D, i(52))
	az = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(C))) = az
	aA = *J(p.Add(a, v(u(d))+64))
	*J(p.Add(a, u(A))) = aA
	base.MemoryCopy(m, D, d+8, i(52))
	goto b
a:
	return
k:
	if n != 1 {
		goto o
	}
	Z = Fn33475(m, b, c, c, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	Fn33474(m, b, c, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	e = b + i(u(w)>>1)*80
	if u(q) < 10241 {
		goto p
	}
	ab = Fn33470(m, b, e, t, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = e + -80
	ad = Fn33470(m, b+80, E, c+-160, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = e + 80
	af = Fn33470(m, b+160, F, c+-240, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn33470(m, E, e, F, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = b + 16
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aC
	H = b + 24
	base.MemoryCopy(m, d+8, H, i(52))
	K = e + 16
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(G))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = aE
	L = e + 24
	base.MemoryCopy(m, H, L, i(52))
	aF = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(K))) = aF
	aG = *J(p.Add(a, u(r)))
	*J(p.Add(a, v(u(e))+8)) = aG
	base.MemoryCopy(m, L, d+8, i(52))
q:
	N = f & 1
	if N != 0 {
		goto e
	}
	al = Fn33469(m, l2, b+-80, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	an = Fn33476(m, b, c, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = an
	f = 0
	n = n + 1
	goto f
p:
	aj = Fn33470(m, e, b, t, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
e:
	goto m
d:
	Fn33468(m, b, g, l2, o, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = g + 80
	k = o
	l = 0
	goto c
n:
	if O == 0 {
		goto d
	}
	h = P
	k = o
	l = f
	goto c
}
func Fn36245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, d, U, V, z, c, A, C, W, b, t, D, N, X, g, aF i
	var w, aG, aH, E, aI, aJ, F, aK, aL, Y, aM, aN, Z, aO, aP, aQ i
	var aR, aS, aT, aU, aV, O, aW, aX, aa, aY, h, ab, ac, ad, ae, af i
	var ag, aZ, a0, n, ah, ai, P, q, Q, a1, aj, G, r, ak, al, am i
	var an, a2, a3, o, ao, ap, s, R, S, a4, aq, e, a5, a6, f, a7 i
	var ar, as, a8, at, a9, ba, au, av, aw, ax, bb, ay, k, bc, x, bd i
	var be, H, bf, bg, K, bh, bi, az, bj, bk, aA, bl, bm, bn, bo, bp i
	var bq, br, bs, T, bt, bu, aB, bv, l, bw, L, y, bx, aC, aD, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO j
	var bP, bQ, bR, bS, bT, bU, bV, bW j
	_, _, _, _, _, _, _ = aZ, a6, a7, a8, a9, ba, bb
	aE = m.G0
	d = aE - 80
	m.G0 = d
	U = d + 64
	V = d + 72
	z = l0
	c = l1
	A = l3
	C = l4
d:
	W = c + -80
	b = z
	t = C
	D = 1 - A
k:
	N = c - b
	X = base.I32_div_s(N, i(80))
	switch X {
	case 0, 1:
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
	if 1919 < N {
		goto p
	}
	if t&1 == 0 {
		goto q
	}
	a0 = m.G0
	n = a0 - 80
	m.G0 = n
	if b == c {
		goto e
	}
	ah = n + 24
	ai = n + 8
	P = 0
	q = b
r:
	Q = q + 80
	if Q == c {
		goto e
	}
	a1 = Fn36246(m, l2, Q, q)
	a = m.M
	if a1 == 0 {
		goto s
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = bF
	aj = n + 16
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(q+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = bG
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10841320
	base.MemoryCopy(m, ah, q+104, i(52))
	G = P
t:
	r = b + G
	ak = r + 16
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+96)), 0, 8))) = bH
	al = r + 8
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8))) = bI
	am = r + 24
	base.MemoryCopy(m, r+104, am, i(52))
	if G == 0 {
		goto u
	}
	an = G + -80
	a2 = Fn36246(m, l2, n, an+b)
	a = m.M
	if a2 != 0 {
		G = an
		goto t
	}
u:
	bJ = *J(p.Add(a, u(aj)))
	*J(p.Add(a, u(ak))) = bJ
	bK = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(al))) = bK
	base.MemoryCopy(m, am, ah, i(52))
s:
	P = P + 80
	q = Q
	goto r
v:
	m.G0 = d + 80
	return
a:
	goto v
w:
	Fn36254(m, d+8, b, c, l2)
	a = m.M
	L = 0 - D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if bx != 1 {
		goto f
	}
	aC = Fn36255(m, b, y, l2)
	a = m.M
	aD = y + 80
	by = Fn36255(m, aD, c, l2)
	a = m.M
	if by == 0 {
		goto x
	}
	if aC == 0 {
		z = b
		c = y
		A = L
		C = t
		goto d
	}
	goto a
o:
	Fn36249(m, b, b+80, b+160, b+240, c+-80, l2)
	a = m.M
	goto a
n:
	Fn36248(m, b, b+80, b+160, c+-80, l2)
	a = m.M
	goto a
m:
	aZ = Fn36247(m, b, b+80, c+-80, l2)
	a = m.M
	goto a
l:
	g = c + -80
	aF = m.G0
	w = aF - 16
	m.G0 = w
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	E = Fn29558(m, aG, aH, g)
	a = m.M
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, v(u(l2))+4))
	F = Fn29558(m, aI, aJ, b)
	a = m.M
	if E|F != 0 {
		goto y
	}
	aK = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, v(u(l2))+4))
	Y = Fn29555(m, aK, aL, g)
	a = m.M
	aM = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, v(u(l2))+4))
	Z = Fn29555(m, aM, aN, b)
	a = m.M
	if Y == Z {
		goto z
	}
	h = base.B2i32(Y < Z)
b:
	m.G0 = w + 16
	if h == 0 {
		goto a
	}
	ab = d + 72
	ac = b + 16
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = bz
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = bA
	ad = b + 24
	base.MemoryCopy(m, d+8, ad, i(52))
	ae = c + -72
	af = c + -64
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, u(ac))) = bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = bC
	ag = c + -56
	base.MemoryCopy(m, ad, ag, i(52))
	bD = *J(p.Add(a, u(ab)))
	*J(p.Add(a, u(af))) = bD
	bE = *J(p.Add(a, v(u(d))+64))
	*J(p.Add(a, u(ae))) = bE
	base.MemoryCopy(m, ag, d+8, i(52))
	goto a
y:
	if E != 0 {
		goto g
	}
	aP = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, v(u(l2))+4))
	aR = Fn29555(m, aP, aQ, g)
	a = m.M
	if aR != -1 {
		goto g
	}
	h = 1
	goto b
z:
	aO = Fn31539(m, w+15, g, b)
	a = m.M
	h = aO
	goto b
g:
	if F != 0 {
		goto A
	}
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, v(u(l2))+4))
	aU = Fn29555(m, aS, aT, b)
	a = m.M
	if aU == -1 {
		h = 0
		goto b
	}
A:
	if E != F {
		h = base.B2i32(F < E)
		goto b
	}
	aV = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, aV, g, b)
	a = m.M
	if O == 0 {
		aW = Fn31539(m, w+15, g, b)
		a = m.M
		h = aW
		goto b
	}
	aX = *I(p.Add(a, v(u(l2))+4))
	aa = Fn29558(m, aX, b, g)
	a = m.M
	if O != 0-aa {
		aY = Fn31539(m, w+15, g, b)
		a = m.M
		h = aY
		goto b
	}
	h = base.B2i32(O < aa)
	goto b
p:
	if D != 1 {
		goto B
	}
	if b == c {
		goto C
	}
	a6 = Fn36256(m, b, c, c, l2)
	a = m.M
C:
	goto a
q:
	a3 = m.G0
	o = a3 - 80
	m.G0 = o
	if b == c {
		goto h
	}
	ao = o + 24
	ap = o + 8
	s = b
	R = b + -80
D:
	S = s + 80
	if S == c {
		goto h
	}
	a4 = Fn36246(m, l2, S, s)
	a = m.M
	if a4 == 0 {
		goto E
	}
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = bL
	aq = o + 16
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(s+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = bM
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10841320
	base.MemoryCopy(m, ao, s+104, i(52))
	e = R
F:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+176)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+168)), 0, 8))) = bO
	base.MemoryCopy(m, e+184, e+104, i(52))
	a5 = Fn36246(m, l2, o, e)
	a = m.M
	if a5 != 0 {
		e = e + -80
		goto F
	}
	bP = *J(p.Add(a, u(ap)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = bP
	bQ = *J(p.Add(a, u(aq)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = bQ
	base.MemoryCopy(m, e+104, ao, i(52))
E:
	s = S
	R = R + 80
	goto D
e:
	m.G0 = n + 80
	goto a
h:
	m.G0 = o + 80
	goto a
B:
	f = b + i(u(X)>>1)*80
	if u(N) < 10241 {
		goto G
	}
	a7 = Fn36247(m, b, f, W, l2)
	a = m.M
	ar = 80
	as = f + -80
	a8 = Fn36247(m, b+ar, as, c+-160, l2)
	a = m.M
	at = f + ar
	a9 = Fn36247(m, b+160, at, c+-240, l2)
	a = m.M
	ba = Fn36247(m, as, f, at, l2)
	a = m.M
	au = b + 16
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bR
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bS
	av = b + 24
	base.MemoryCopy(m, d+8, av, i(52))
	aw = f + 16
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = bU
	ax = f + 24
	base.MemoryCopy(m, av, ax, i(52))
	bV = *J(p.Add(a, u(V)))
	*J(p.Add(a, u(aw))) = bV
	bW = *J(p.Add(a, u(U)))
	*J(p.Add(a, v(u(f))+8)) = bW
	base.MemoryCopy(m, ax, d+8, i(52))
H:
	ay = t & 1
	if ay != 0 {
		goto i
	}
	k = b + -80
	bc = m.G0
	x = bc - 16
	m.G0 = x
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn29558(m, bd, be, k)
	a = m.M
	bf = *I(p.Add(a, u(l2)))
	bg = *I(p.Add(a, v(u(l2))+4))
	K = Fn29558(m, bf, bg, b)
	a = m.M
	if H|K != 0 {
		goto I
	}
	bh = *I(p.Add(a, u(l2)))
	bi = *I(p.Add(a, v(u(l2))+4))
	az = Fn29555(m, bh, bi, k)
	a = m.M
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, v(u(l2))+4))
	aA = Fn29555(m, bj, bk, b)
	a = m.M
	if az == aA {
		goto J
	}
	l = base.B2i32(az < aA)
c:
	m.G0 = x + 16
	if l != 0 {
		goto i
	}
	bw = Fn36253(m, b, c, l2)
	a = m.M
	b = bw
	t = 0
	D = D + 1
	goto k
G:
	bb = Fn36247(m, f, b, W, l2)
	a = m.M
	goto H
i:
	goto w
I:
	if H != 0 {
		goto j
	}
	bm = *I(p.Add(a, u(l2)))
	bn = *I(p.Add(a, v(u(l2))+4))
	bo = Fn29555(m, bm, bn, k)
	a = m.M
	if bo != -1 {
		goto j
	}
	l = 1
	goto c
J:
	bl = Fn31539(m, x+15, k, b)
	a = m.M
	l = bl
	goto c
j:
	if K != 0 {
		goto K
	}
	bp = *I(p.Add(a, u(l2)))
	bq = *I(p.Add(a, v(u(l2))+4))
	br = Fn29555(m, bp, bq, b)
	a = m.M
	if br == -1 {
		l = 0
		goto c
	}
K:
	if H != K {
		l = base.B2i32(K < H)
		goto c
	}
	bs = *I(p.Add(a, v(u(l2))+4))
	T = Fn29558(m, bs, k, b)
	a = m.M
	if T == 0 {
		bt = Fn31539(m, x+15, k, b)
		a = m.M
		l = bt
		goto c
	}
	bu = *I(p.Add(a, v(u(l2))+4))
	aB = Fn29558(m, bu, b, k)
	a = m.M
	if T != 0-aB {
		bv = Fn31539(m, x+15, k, b)
		a = m.M
		l = bv
		goto c
	}
	l = base.B2i32(T < aB)
	goto c
f:
	Fn36245(m, b, y, l2, L, ay)
	a = m.M
	z = y + 80
	A = L
	C = 0
	goto d
x:
	if aC == 0 {
		goto f
	}
	z = aD
	A = L
	C = t
	goto d
}
func Fn36419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, d, r, s, h, c, k, l, t, b, f, n, q, w, R, S i
	var x, y, z, A, C, D, T, U, V, W, X, Y, Z, aa, e, ab i
	var ac, E, ad, ae, F, af, ag, ah, ai, G, H, K, L, aj, ak, N i
	var al, am, an, ao, ap, o, g, aq, O, ar, P, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG j
	_, _, _, _, _, _, _ = T, Z, ab, ad, af, ah, aj
	Q = m.G0
	d = Q - 80
	m.G0 = d
	r = d + 64
	s = d + 72
	h = l0
	c = l1
	k = l3
	l = l4
c:
	t = c + -80
	b = h
	f = l
	n = 1 - k
f:
	q = c - b
	w = base.I32_div_s(q, i(80))
	switch w {
	case 0, 1:
		goto b
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	if 1919 < q {
		goto k
	}
	if f&1 == 0 {
		goto l
	}
	Fn36424(m, b, c, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = d + 80
	return
m:
	Fn36428(m, d+8, b, c, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = 0 - n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aq != 1 {
		goto d
	}
	O = Fn36429(m, b, g, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = g + 80
	as = Fn36429(m, P, c, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto n
	}
	if O == 0 {
		h = b
		c = g
		k = o
		l = f
		goto c
	}
	goto b
j:
	Fn36423(m, b, b+80, b+160, b+240, c+-80, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	Fn36422(m, b, b+80, b+160, c+-80, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	T = Fn36421(m, b, b+80, c+-80, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	R = Fn36420(m, l2, c+-80, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	x = d + 72
	y = b + 16
	av = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aw
	z = b + 24
	base.MemoryCopy(m, d+8, z, i(52))
	A = c + -72
	C = c + -64
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(y))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = ay
	D = c + -56
	base.MemoryCopy(m, z, D, i(52))
	az = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(C))) = az
	aA = *J(p.Add(a, v(u(d))+64))
	*J(p.Add(a, u(A))) = aA
	base.MemoryCopy(m, D, d+8, i(52))
	goto b
a:
	return
k:
	if n != 1 {
		goto o
	}
	Z = Fn36426(m, b, c, c, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	Fn36425(m, b, c, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	e = b + i(u(w)>>1)*80
	if u(q) < 10241 {
		goto p
	}
	ab = Fn36421(m, b, e, t, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = e + -80
	ad = Fn36421(m, b+80, E, c+-160, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = e + 80
	af = Fn36421(m, b+160, F, c+-240, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn36421(m, E, e, F, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = b + 16
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aC
	H = b + 24
	base.MemoryCopy(m, d+8, H, i(52))
	K = e + 16
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(G))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = aE
	L = e + 24
	base.MemoryCopy(m, H, L, i(52))
	aF = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(K))) = aF
	aG = *J(p.Add(a, u(r)))
	*J(p.Add(a, v(u(e))+8)) = aG
	base.MemoryCopy(m, L, d+8, i(52))
q:
	N = f & 1
	if N != 0 {
		goto e
	}
	al = Fn36420(m, l2, b+-80, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	an = Fn36427(m, b, c, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = an
	f = 0
	n = n + 1
	goto f
p:
	aj = Fn36421(m, e, b, t, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
e:
	goto m
d:
	Fn36419(m, b, g, l2, o, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = g + 80
	k = o
	l = 0
	goto c
n:
	if O == 0 {
		goto d
	}
	h = P
	k = o
	l = f
	goto c
}
func Fn38628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, P, Q, d, s, R, t, w, S, x, T, U, o, V, e i
	var W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, f, y, ah, z i
	var ai, aj, ak, g, al, k, am, an, ao, ap, aq, ar, as, at, au, av i
	var h, A, l, C, aw, ax, ay, az, D, aA, aB, aC, E, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, F, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, G, a2, a3, H, q, a4, a5, a6, J i
	var a7, a8, a9, ba, bb, bc, K, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, n, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, L, bF, N, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, O, b0, b1, b2, b3 i
	var b4, b5, b6, b7 i
	_, _, _ = W, al, be
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto o
	}
	d = 1
p:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	s = -4
	if u(s) < u(c+s) {
		goto q
	}
	if c != 4 {
		goto c
	}
	R = *I(p.Add(a, v(u(l2))+16))
	if R != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto r
	}
	x = 1
s:
	if x == 0 {
		goto c
	}
	Fn38643(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if U != 2 {
		goto c
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = base.B2i32(P != Q)
	goto p
c:
	return
q:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	V = *I(p.Add(a, u(l0)))
	switch V + -1 {
	case 0:
		goto t
	default:
		l = o
	case 2:
		goto u
	}
h:
	if c != 2 {
		goto v
	}
	C = l
w:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = *I(p.Add(a, v(u(l0))+8))
	Fn29386(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if D == 70 {
		goto x
	}
	if D != 48 {
		goto y
	}
x:
	aA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aA)
z:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if E != 1 {
		goto j
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aD&1 == 0 {
		goto j
	}
	aE = Fn37831(m, l2, l2+96, l6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if aE == 0 {
		goto A
	}
	aG = *I(p.Add(a, v(u(l1))+12))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 1))))
	if aH != 70 {
		goto B
	}
	aI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aI)
b:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a1)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto c
r:
	S = Fn29698(m, t, w, l2+100)
	a = m.M
	x = S
	goto s
d:
	return
v:
	switch c + -1 {
	case 0, 2:
		goto C
	default:
		goto a
	}
u:
	switch c + -2 {
	case 0:
		goto D
	case 1:
		goto c
	default:
		A = 0
	}
E:
	*I(p.Add(a, u(l0))) = 0
	l = A
	goto h
t:
	e = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	j = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if X != Y {
		f = j
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if Z != aa {
		f = j
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if ab == ac {
		goto F
	}
	ad = Fn29699(m, l2+56)
	a = m.M
	if ad == 0 {
		f = j
		goto e
	}
	ae = *I(p.Add(a, v(u(e))+48))
	af = *I(p.Add(a, v(u(l2))+48))
	if ae+1 != af {
		f = j
		goto e
	}
F:
	ag = Fn29651(m, e, l2)
	a = m.M
	f = ag
e:
	if f != 0 {
		goto G
	}
	y = 0
	*I(p.Add(a, u(l0))) = y
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 2, 1))))
	if z == 70 {
		goto H
	}
	if z != 48 {
		goto I
	}
H:
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
J:
	l = y
	goto h
G:
	if c != 2 {
		l = o
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	C = 1
	goto w
I:
	aj = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aj+-58)&255) {
		goto K
	}
	ak = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ak)
K:
	goto J
D:
	g = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if am != an {
		h = k
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if ao != ap {
		h = k
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aq == ar {
		goto L
	}
	as = Fn29699(m, l2+56)
	a = m.M
	if as == 0 {
		h = k
		goto f
	}
	at = *I(p.Add(a, v(u(g))+48))
	au = *I(p.Add(a, v(u(l2))+48))
	if at+1 != au {
		h = k
		goto f
	}
L:
	av = Fn29651(m, g, l2)
	a = m.M
	h = av
f:
	A = h
	goto E
y:
	aB = i(*B(p.Add(a, u(l1))))
	if 246 < u((aB+-58)&255) {
		goto M
	}
	aC = 49
	*B(p.Add(a, u(l1))) = b(aC)
M:
	goto z
j:
	if C|base.B2i32(ax != aw) != 0 {
		goto b
	}
	if E == 1 {
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aQ&1 != 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 2, 1))))
	if F == 70 {
		goto N
	}
	if F != 48 {
		goto O
	}
N:
	aS = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aS)
P:
	if d == 0 {
		goto b
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aV != 1 {
		goto b
	}
	aW = *I(p.Add(a, v(u(l1))+12))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 5, 1))))
	if aX != 70 {
		goto Q
	}
	aY = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aY)
R:
	goto b
A:
	aL = *I(p.Add(a, v(u(l1))+12))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 3, 1))))
	if aM != 70 {
		goto S
	}
	aN = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aN)
T:
	goto b
B:
	aJ = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aJ+-58)&255) {
		goto U
	}
	aK = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aK)
U:
	goto b
S:
	aO = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((aO+-58)&255) {
		goto V
	}
	aP = 48
	*B(p.Add(a, v(u(l1))+3)) = b(aP)
V:
	goto T
O:
	aT = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aT+-58)&255) {
		goto W
	}
	aU = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aU)
W:
	goto P
Q:
	aZ = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((aZ+-58)&255) {
		goto X
	}
	a0 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a0)
X:
	goto R
C:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	a2 = *I(p.Add(a, v(u(l0))+8))
	a3 = *I(p.Add(a, v(u(l0))+12))
	if a2 != a3 {
		goto Y
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		goto Z
	}
	if G&1 != 0 {
		goto k
	}
Z:
	if H != 0 {
		goto l
	}
	q = 1
	a4 = *I(p.Add(a, v(u(l2))+88))
	if a4 == q {
		n = q
		goto i
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if a5&1 != 0 {
		n = q
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 2, 1))))
	if J == 70 {
		goto aa
	}
	if J != 48 {
		goto ab
	}
aa:
	a7 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a7)
ac:
	n = 1
i:
	bw = *I(p.Add(a, v(u(l2))+16))
	if bw != 2 {
		goto ad
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if by != 70 {
		goto ae
	}
	bz = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bz)
af:
	if d == 0 {
		goto a
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bC == 1 {
		goto m
	}
	goto a
k:
	ba = *I(p.Add(a, v(u(l2))+32))
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, v(u(l0))+12))
	K = Fn29701(m, bb, bc, l2+100)
	a = m.M
	bd = *I(p.Add(a, v(u(l0))+12))
	if K == bd {
		goto n
	}
	be = Fn29702(m, l0+8, K)
	a = m.M
	bf = *I(p.Add(a, v(u(l0))+8))
	bg = *I(p.Add(a, v(u(l0))+12))
	if bf != bg {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = ba
n:
	bh = *I(p.Add(a, v(u(l2))+88))
	if bh != 2 {
		goto ag
	}
	if c != 3 {
		goto a
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bi&1 == 0 {
		goto a
	}
	bj = Fn37831(m, l2, l2+96, l6)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	if bj == 0 {
		goto ah
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 1))))
	if bm != 70 {
		goto ai
	}
	bn = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bn)
aj:
	goto a
l:
	n = 0
	goto i
Y:
	if G&1 != 0 {
		goto k
	}
	goto l
ab:
	a8 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((a8+-58)&255) {
		goto ak
	}
	a9 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(a9)
ak:
	goto ac
ag:
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bv)
	goto a
ah:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 3, 1))))
	if br != 70 {
		goto al
	}
	bs = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bs)
am:
	goto a
ai:
	bo = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bo+-58)&255) {
		goto an
	}
	bp = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bp)
an:
	goto aj
al:
	bt = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bt+-58)&255) {
		goto ao
	}
	bu = 48
	*B(p.Add(a, v(u(l1))+3)) = b(bu)
ao:
	goto am
m:
	b3 = *I(p.Add(a, v(u(l1))+12))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 5, 1))))
	if b4 != 70 {
		goto ap
	}
	b5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b5)
aq:
	goto a
ad:
	bD = *I(p.Add(a, v(u(l2))+88))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	L = Fn37831(m, l2, l2+96, l6)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	N = bE & base.B2i32(u(bD+-1) < 2)
	if N != 1 {
		goto ar
	}
	if L == 0 {
		goto as
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 1))))
	if bH != 70 {
		goto at
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bI)
g:
	if d == 0 {
		goto a
	}
	O = 1
	if n&(base.B2i32(c == 3)|(N^O)) != O {
		goto a
	}
	b0 = *I(p.Add(a, v(u(l2))+88))
	if b0 == 1 {
		goto a
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if b1&1 != 0 {
		goto a
	}
	b2 = i(*B(p.Add(a, u(l5))))
	if b2 != 1 {
		goto a
	}
	goto m
ae:
	bA = i(*B(p.Add(a, u(l1))))
	if 245 < u((bA+-58)&255) {
		goto au
	}
	bB = 48
	*B(p.Add(a, u(l1))) = b(bB)
au:
	goto af
ar:
	if L == 0 {
		goto av
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 1, 1))))
	if bR != 70 {
		goto aw
	}
	bS = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bS)
ax:
	goto g
as:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 3, 1))))
	if bM != 70 {
		goto ay
	}
	bN = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bN)
az:
	goto g
at:
	bJ = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bJ+-58)&255) {
		goto aA
	}
	bK = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bK)
aA:
	goto g
ay:
	bO = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bO+-58)&255) {
		goto aB
	}
	bP = 48
	*B(p.Add(a, v(u(l1))+3)) = b(bP)
aB:
	goto az
av:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	if bW != 70 {
		goto aC
	}
	bX = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bX)
aD:
	goto g
aw:
	bT = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((bT+-58)&255) {
		goto aE
	}
	bU = 48
	*B(p.Add(a, v(u(l1))+1)) = b(bU)
aE:
	goto ax
aC:
	bY = i(*B(p.Add(a, u(l1))))
	if 245 < u((bY+-58)&255) {
		goto aF
	}
	bZ = 48
	*B(p.Add(a, u(l1))) = b(bZ)
aF:
	goto aD
ap:
	b6 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((b6+-58)&255) {
		goto aG
	}
	b7 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(b7)
aG:
	goto aq
}
func Fn38871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, P, Q, d, s, R, t, w, S, x, T, U, o, V, e i
	var W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, f, y, ah, z i
	var ai, aj, ak, g, al, k, am, an, ao, ap, aq, ar, as, at, au, av i
	var h, A, l, C, aw, ax, ay, az, D, aA, aB, aC, E, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, F, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, G, a2, a3, H, q, a4, a5, a6, J i
	var a7, a8, a9, ba, bb, bc, K, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, n, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, L, bF, N, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, O, b0, b1, b2, b3 i
	var b4, b5, b6, b7 i
	_, _, _ = W, al, be
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto o
	}
	d = 1
p:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	s = -4
	if u(s) < u(c+s) {
		goto q
	}
	if c != 4 {
		goto c
	}
	R = *I(p.Add(a, v(u(l2))+16))
	if R != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto r
	}
	x = 1
s:
	if x == 0 {
		goto c
	}
	Fn38886(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if U != 2 {
		goto c
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = base.B2i32(P != Q)
	goto p
c:
	return
q:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	V = *I(p.Add(a, u(l0)))
	switch V + -1 {
	case 0:
		goto t
	default:
		l = o
	case 2:
		goto u
	}
h:
	if c != 2 {
		goto v
	}
	C = l
w:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = *I(p.Add(a, v(u(l0))+8))
	Fn29339(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if D == 70 {
		goto x
	}
	if D != 48 {
		goto y
	}
x:
	aA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aA)
z:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if E != 1 {
		goto j
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aD&1 == 0 {
		goto j
	}
	aE = Fn37794(m, l2, l2+96, l6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if aE == 0 {
		goto A
	}
	aG = *I(p.Add(a, v(u(l1))+12))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 1))))
	if aH != 70 {
		goto B
	}
	aI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aI)
b:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a1)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto c
r:
	S = Fn30137(m, t, w, l2+100)
	a = m.M
	x = S
	goto s
d:
	return
v:
	switch c + -1 {
	case 0, 2:
		goto C
	default:
		goto a
	}
u:
	switch c + -2 {
	case 0:
		goto D
	case 1:
		goto c
	default:
		A = 0
	}
E:
	*I(p.Add(a, u(l0))) = 0
	l = A
	goto h
t:
	e = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	j = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if X != Y {
		f = j
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if Z != aa {
		f = j
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if ab == ac {
		goto F
	}
	ad = Fn29699(m, l2+56)
	a = m.M
	if ad == 0 {
		f = j
		goto e
	}
	ae = *I(p.Add(a, v(u(e))+48))
	af = *I(p.Add(a, v(u(l2))+48))
	if ae+1 != af {
		f = j
		goto e
	}
F:
	ag = Fn30112(m, e, l2)
	a = m.M
	f = ag
e:
	if f != 0 {
		goto G
	}
	y = 0
	*I(p.Add(a, u(l0))) = y
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 2, 1))))
	if z == 70 {
		goto H
	}
	if z != 48 {
		goto I
	}
H:
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
J:
	l = y
	goto h
G:
	if c != 2 {
		l = o
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	C = 1
	goto w
I:
	aj = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aj+-58)&255) {
		goto K
	}
	ak = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ak)
K:
	goto J
D:
	g = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if am != an {
		h = k
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if ao != ap {
		h = k
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aq == ar {
		goto L
	}
	as = Fn29699(m, l2+56)
	a = m.M
	if as == 0 {
		h = k
		goto f
	}
	at = *I(p.Add(a, v(u(g))+48))
	au = *I(p.Add(a, v(u(l2))+48))
	if at+1 != au {
		h = k
		goto f
	}
L:
	av = Fn30112(m, g, l2)
	a = m.M
	h = av
f:
	A = h
	goto E
y:
	aB = i(*B(p.Add(a, u(l1))))
	if 246 < u((aB+-58)&255) {
		goto M
	}
	aC = 49
	*B(p.Add(a, u(l1))) = b(aC)
M:
	goto z
j:
	if C|base.B2i32(ax != aw) != 0 {
		goto b
	}
	if E == 1 {
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aQ&1 != 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 2, 1))))
	if F == 70 {
		goto N
	}
	if F != 48 {
		goto O
	}
N:
	aS = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aS)
P:
	if d == 0 {
		goto b
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aV != 1 {
		goto b
	}
	aW = *I(p.Add(a, v(u(l1))+12))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 5, 1))))
	if aX != 70 {
		goto Q
	}
	aY = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aY)
R:
	goto b
A:
	aL = *I(p.Add(a, v(u(l1))+12))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 3, 1))))
	if aM != 70 {
		goto S
	}
	aN = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aN)
T:
	goto b
B:
	aJ = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aJ+-58)&255) {
		goto U
	}
	aK = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aK)
U:
	goto b
S:
	aO = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((aO+-58)&255) {
		goto V
	}
	aP = 48
	*B(p.Add(a, v(u(l1))+3)) = b(aP)
V:
	goto T
O:
	aT = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aT+-58)&255) {
		goto W
	}
	aU = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aU)
W:
	goto P
Q:
	aZ = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((aZ+-58)&255) {
		goto X
	}
	a0 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a0)
X:
	goto R
C:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	a2 = *I(p.Add(a, v(u(l0))+8))
	a3 = *I(p.Add(a, v(u(l0))+12))
	if a2 != a3 {
		goto Y
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		goto Z
	}
	if G&1 != 0 {
		goto k
	}
Z:
	if H != 0 {
		goto l
	}
	q = 1
	a4 = *I(p.Add(a, v(u(l2))+88))
	if a4 == q {
		n = q
		goto i
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if a5&1 != 0 {
		n = q
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 2, 1))))
	if J == 70 {
		goto aa
	}
	if J != 48 {
		goto ab
	}
aa:
	a7 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a7)
ac:
	n = 1
i:
	bw = *I(p.Add(a, v(u(l2))+16))
	if bw != 2 {
		goto ad
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if by != 70 {
		goto ae
	}
	bz = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bz)
af:
	if d == 0 {
		goto a
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bC == 1 {
		goto m
	}
	goto a
k:
	ba = *I(p.Add(a, v(u(l2))+32))
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, v(u(l0))+12))
	K = Fn30139(m, bb, bc, l2+100)
	a = m.M
	bd = *I(p.Add(a, v(u(l0))+12))
	if K == bd {
		goto n
	}
	be = Fn30140(m, l0+8, K)
	a = m.M
	bf = *I(p.Add(a, v(u(l0))+8))
	bg = *I(p.Add(a, v(u(l0))+12))
	if bf != bg {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = ba
n:
	bh = *I(p.Add(a, v(u(l2))+88))
	if bh != 2 {
		goto ag
	}
	if c != 3 {
		goto a
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bi&1 == 0 {
		goto a
	}
	bj = Fn37794(m, l2, l2+96, l6)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	if bj == 0 {
		goto ah
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 1))))
	if bm != 70 {
		goto ai
	}
	bn = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bn)
aj:
	goto a
l:
	n = 0
	goto i
Y:
	if G&1 != 0 {
		goto k
	}
	goto l
ab:
	a8 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((a8+-58)&255) {
		goto ak
	}
	a9 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(a9)
ak:
	goto ac
ag:
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bv)
	goto a
ah:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 3, 1))))
	if br != 70 {
		goto al
	}
	bs = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bs)
am:
	goto a
ai:
	bo = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bo+-58)&255) {
		goto an
	}
	bp = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bp)
an:
	goto aj
al:
	bt = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bt+-58)&255) {
		goto ao
	}
	bu = 48
	*B(p.Add(a, v(u(l1))+3)) = b(bu)
ao:
	goto am
m:
	b3 = *I(p.Add(a, v(u(l1))+12))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 5, 1))))
	if b4 != 70 {
		goto ap
	}
	b5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b5)
aq:
	goto a
ad:
	bD = *I(p.Add(a, v(u(l2))+88))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	L = Fn37794(m, l2, l2+96, l6)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	N = bE & base.B2i32(u(bD+-1) < 2)
	if N != 1 {
		goto ar
	}
	if L == 0 {
		goto as
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 1))))
	if bH != 70 {
		goto at
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bI)
g:
	if d == 0 {
		goto a
	}
	O = 1
	if n&(base.B2i32(c == 3)|(N^O)) != O {
		goto a
	}
	b0 = *I(p.Add(a, v(u(l2))+88))
	if b0 == 1 {
		goto a
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if b1&1 != 0 {
		goto a
	}
	b2 = i(*B(p.Add(a, u(l5))))
	if b2 != 1 {
		goto a
	}
	goto m
ae:
	bA = i(*B(p.Add(a, u(l1))))
	if 245 < u((bA+-58)&255) {
		goto au
	}
	bB = 48
	*B(p.Add(a, u(l1))) = b(bB)
au:
	goto af
ar:
	if L == 0 {
		goto av
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 1, 1))))
	if bR != 70 {
		goto aw
	}
	bS = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bS)
ax:
	goto g
as:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 3, 1))))
	if bM != 70 {
		goto ay
	}
	bN = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bN)
az:
	goto g
at:
	bJ = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bJ+-58)&255) {
		goto aA
	}
	bK = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bK)
aA:
	goto g
ay:
	bO = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((bO+-58)&255) {
		goto aB
	}
	bP = 48
	*B(p.Add(a, v(u(l1))+3)) = b(bP)
aB:
	goto az
av:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	if bW != 70 {
		goto aC
	}
	bX = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bX)
aD:
	goto g
aw:
	bT = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((bT+-58)&255) {
		goto aE
	}
	bU = 48
	*B(p.Add(a, v(u(l1))+1)) = b(bU)
aE:
	goto ax
aC:
	bY = i(*B(p.Add(a, u(l1))))
	if 245 < u((bY+-58)&255) {
		goto aF
	}
	bZ = 48
	*B(p.Add(a, u(l1))) = b(bZ)
aF:
	goto aD
ap:
	b6 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((b6+-58)&255) {
		goto aG
	}
	b7 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(b7)
aG:
	goto aq
}
func Fn41157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, c, N, e, f, r, l, aq, A, ar, O, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, P, s, Q, aD, C, R, S, T, aE, U i
	var V, W, X, Y, t, w, E, Z, aa, aF, ab, g, aG, F, ac, n i
	var x, aH, aI, aJ, aK, G, ad, ae, aL, af, ag, K, y, ah, ai, aM i
	var aj, k, aN, L, ak, o, z, aO, q, aP, al, aQ, am, aR, aS, an i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 d
	var ao, a5, a6 j
	_, _ = aQ, aR
	ap = m.G0
	c = ap - 272
	m.G0 = c
	N = 24
	e = l1 + N
	f = l2 + N
	r = 1
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(aT, aU) != 0 {
		l = r
		goto b
	}
	aV = *D(p.Add(a, v(u(e))+8))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(aV, aW) != 0 {
		l = r
		goto b
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	aY = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(aX, aY) != 0 {
		l = r
		goto b
	}
	aZ = *D(p.Add(a, v(u(e))+16))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(aZ, a0) != 0 {
		l = r
		goto b
	}
	l = 0
b:
	if l != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, v(u(l0))+16))
	O = *I(p.Add(a, v(u(l0))+12))
	as = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, u(l0)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if av != 1 {
		goto d
	}
	aw = *I(p.Add(a, v(u(l1))+80))
	ax = *I(p.Add(a, v(u(l1))+84))
	if u(aw+1) < u(ax) {
		goto a
	}
d:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if ay != 1 {
		goto e
	}
	az = *I(p.Add(a, v(u(l2))+80))
	aA = *I(p.Add(a, v(u(l2))+84))
	if u(az+1) < u(aA) {
		goto a
	}
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	aC = *I(p.Add(a, v(u(l1))+12))
	P = aB + aC*20
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, v(u(l2))+16))
	if -1 < Q {
		goto f
	}
	C = O + 4
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	S = *I(p.Add(a, v(u(l1))+72))
	T = 24
	aE = *I(p.Add(a, v(u(l1))+76))
	U = aE * T
	V = s + U
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	t = *I(p.Add(a, v(u(C))+4))
	w = S * T
	E = S
h:
	if U != w {
		goto i
	}
	F = V
j:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+264)) = R
	*I(p.Add(a, v(u(c))+260)) = s
	*I(p.Add(a, v(u(c))+256)) = F
	Fn29670(m, c+256, ac)
	a = m.M
	Fn29670(m, c+256, 1)
	a = m.M
	n = F
	x = E
k:
	if n == V {
		goto a
	}
	aH = Fn30875(m, 0-X, n, e, f, A)
	a = m.M
	if aH != 0 {
		goto a
	}
	aI = 0
	*B(p.Add(a, v(u(c))+252)) = b(aI)
	aJ = 1
	*B(p.Add(a, v(u(c))+248)) = b(aJ)
	*I(p.Add(a, v(u(c))+244)) = R
	*I(p.Add(a, v(u(c))+240)) = s
	aK = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+236)) = aK
	G = 24
	ad = n + G
	*I(p.Add(a, v(u(c))+232)) = ad
	*I(p.Add(a, v(u(c))+228)) = n
	*I(p.Add(a, v(u(c))+224)) = x
	*I(p.Add(a, v(u(c))+220)) = l1
	ae = *I(p.Add(a, v(u(l2))+72))
	aL = *I(p.Add(a, v(u(l2))+76))
	af = aL * G
	ag = t + af
	K = ae
	y = ae * G
l:
	if af != y {
		goto m
	}
	L = ag
n:
	ak = 1
	*B(p.Add(a, v(u(c))+216)) = b(ak)
	*I(p.Add(a, v(u(c))+212)) = Y
	*I(p.Add(a, v(u(c))+208)) = t
	*I(p.Add(a, v(u(c))+204)) = L
	Fn29670(m, c+204, ak)
	a = m.M
	o = L
	z = K
o:
	Fn29670(m, c+204, 1)
	a = m.M
	if o == ag {
		goto c
	}
	aO = Fn30875(m, 0-W, o, f, e, A)
	a = m.M
	if aO != 0 {
		goto c
	}
	q = 0
	*B(p.Add(a, v(u(c))+200)) = b(q)
	*B(p.Add(a, v(u(c))+196)) = b(q)
	*I(p.Add(a, v(u(c))+192)) = Y
	*I(p.Add(a, v(u(c))+188)) = t
	aP = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+184)) = aP
	al = o + 24
	*I(p.Add(a, v(u(c))+180)) = al
	*I(p.Add(a, v(u(c))+176)) = o
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = l2
	ao = 9221120237041090560
	*J(p.Add(a, v(u(c))+16)) = ao
	*J(p.Add(a, v(u(c))+8)) = ao
	*H(p.Add(a, v(u(c))+36)) = h(q)
	*I(p.Add(a, v(u(c))+32)) = -1
	*B(p.Add(a, v(u(c))+28)) = b(q)
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, u(c))) = 10841320
	aQ = Fn30876(m, c+40)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+60)) = am
	*I(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, v(u(c))+44)) = au
	*I(p.Add(a, v(u(c))+124)) = am
	*I(p.Add(a, v(u(c))+120)) = z
	*I(p.Add(a, v(u(c))+108)) = as
	a5 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = a5
	a6 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = a6
	aR = Fn41196(m, c+220, c+168, c, ar, A, aq)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto p
	}
	o = al
	z = z + 1
	goto o
a:
	m.G0 = c + 272
	return
f:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	C = aD + Q*24
	goto g
i:
	Z = s + w
	aa = Z + 24
	aF = m.G0
	ab = 32
	g = aF - ab
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 10841320
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = a1
	a2 = *D(p.Add(a, v(u(aa))+8))
	*D(p.Add(a, v(u(g))+16)) = a2
	aG = Fn30899(m, X, g+8, e, f)
	a = m.M
	m.G0 = g + ab
	if aG == 0 {
		F = Z
		goto j
	}
	w = w + 24
	E = E + 1
	goto h
m:
	ah = t + y
	ai = ah + 24
	aM = m.G0
	aj = 32
	k = aM - aj
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = 10841320
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = a3
	a4 = *D(p.Add(a, v(u(ai))+8))
	*D(p.Add(a, v(u(k))+16)) = a4
	aN = Fn30899(m, W, k+8, f, e)
	a = m.M
	m.G0 = k + aj
	if aN == 0 {
		L = ah
		goto n
	}
	K = K + 1
	y = y + 24
	goto l
c:
	an = 1
	Fn29670(m, c+256, an)
	a = m.M
	n = ad
	x = x + an
	goto k
p:
	return
}
func Fn41176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, c, N, e, f, r, l, aq, A, ar, as, at, O, au, av, aw i
	var ax, ay, az, aA, aB, aC, P, s, Q, aD, C, R, S, T, aE, U i
	var V, W, X, Y, t, w, E, Z, aa, aF, ab, g, aG, F, ac, n i
	var x, aH, aI, aJ, aK, G, ad, ae, aL, af, ag, y, K, ah, ai, aM i
	var aj, k, aN, L, ak, o, z, aO, q, aP, al, aQ, am, aR, aS, an i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 d
	var ao, a5, a6 j
	_, _ = aQ, aR
	ap = m.G0
	c = ap - 272
	m.G0 = c
	N = 24
	e = l1 + N
	f = l2 + N
	r = 1
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(aT, aU) != 0 {
		l = r
		goto b
	}
	aV = *D(p.Add(a, v(u(e))+8))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(aV, aW) != 0 {
		l = r
		goto b
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	aY = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(aX, aY) != 0 {
		l = r
		goto b
	}
	aZ = *D(p.Add(a, v(u(e))+16))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(aZ, a0) != 0 {
		l = r
		goto b
	}
	l = 0
b:
	if l != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, v(u(l0))+16))
	as = *I(p.Add(a, v(u(l0))+12))
	at = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, u(l0)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if av != 1 {
		goto d
	}
	aw = *I(p.Add(a, v(u(l1))+80))
	ax = *I(p.Add(a, v(u(l1))+84))
	if u(aw+1) < u(ax) {
		goto a
	}
d:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if ay != 1 {
		goto e
	}
	az = *I(p.Add(a, v(u(l2))+80))
	aA = *I(p.Add(a, v(u(l2))+84))
	if u(az+1) < u(aA) {
		goto a
	}
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	aC = *I(p.Add(a, v(u(l2))+12))
	P = aB + aC*44
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, v(u(l2))+16))
	if -1 < Q {
		goto f
	}
	C = P + 4
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	S = *I(p.Add(a, v(u(l1))+72))
	T = 24
	aE = *I(p.Add(a, v(u(l1))+76))
	U = aE * T
	V = s + U
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	t = *I(p.Add(a, v(u(C))+4))
	w = S * T
	E = S
h:
	if U != w {
		goto i
	}
	F = V
j:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+264)) = R
	*I(p.Add(a, v(u(c))+260)) = s
	*I(p.Add(a, v(u(c))+256)) = F
	Fn29670(m, c+256, ac)
	a = m.M
	Fn29670(m, c+256, 1)
	a = m.M
	n = F
	x = E
k:
	if n == V {
		goto a
	}
	aH = Fn30875(m, 0-X, n, e, f, A)
	a = m.M
	if aH != 0 {
		goto a
	}
	aI = 0
	*B(p.Add(a, v(u(c))+252)) = b(aI)
	aJ = 1
	*B(p.Add(a, v(u(c))+248)) = b(aJ)
	*I(p.Add(a, v(u(c))+244)) = R
	*I(p.Add(a, v(u(c))+240)) = s
	aK = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+236)) = aK
	G = 24
	ad = n + G
	*I(p.Add(a, v(u(c))+232)) = ad
	*I(p.Add(a, v(u(c))+228)) = n
	*I(p.Add(a, v(u(c))+224)) = x
	*I(p.Add(a, v(u(c))+220)) = l1
	ae = *I(p.Add(a, v(u(l2))+72))
	aL = *I(p.Add(a, v(u(l2))+76))
	af = aL * G
	ag = t + af
	y = ae * G
	K = ae
l:
	if af != y {
		goto m
	}
	L = ag
n:
	ak = 1
	*B(p.Add(a, v(u(c))+216)) = b(ak)
	*I(p.Add(a, v(u(c))+212)) = Y
	*I(p.Add(a, v(u(c))+208)) = t
	*I(p.Add(a, v(u(c))+204)) = L
	Fn29670(m, c+204, ak)
	a = m.M
	o = L
	z = K
o:
	Fn29670(m, c+204, 1)
	a = m.M
	if o == ag {
		goto c
	}
	aO = Fn30875(m, 0-W, o, f, e, A)
	a = m.M
	if aO != 0 {
		goto c
	}
	q = 0
	*B(p.Add(a, v(u(c))+200)) = b(q)
	*B(p.Add(a, v(u(c))+196)) = b(q)
	*I(p.Add(a, v(u(c))+192)) = Y
	*I(p.Add(a, v(u(c))+188)) = t
	aP = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+184)) = aP
	al = o + 24
	*I(p.Add(a, v(u(c))+180)) = al
	*I(p.Add(a, v(u(c))+176)) = o
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = l2
	ao = 9221120237041090560
	*J(p.Add(a, v(u(c))+16)) = ao
	*J(p.Add(a, v(u(c))+8)) = ao
	*H(p.Add(a, v(u(c))+36)) = h(q)
	*I(p.Add(a, v(u(c))+32)) = -1
	*B(p.Add(a, v(u(c))+28)) = b(q)
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, u(c))) = 10841320
	aQ = Fn30876(m, c+40)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+60)) = am
	*I(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, v(u(c))+44)) = au
	*I(p.Add(a, v(u(c))+124)) = am
	*I(p.Add(a, v(u(c))+120)) = z
	*I(p.Add(a, v(u(c))+108)) = at
	a5 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = a5
	a6 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = a6
	aR = Fn41196(m, c+220, c+168, c, ar, A, aq)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto p
	}
	o = al
	z = z + 1
	goto o
a:
	m.G0 = c + 272
	return
f:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	C = aD + Q*24
	goto g
i:
	Z = s + w
	aa = Z + 24
	aF = m.G0
	ab = 32
	g = aF - ab
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 10841320
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = a1
	a2 = *D(p.Add(a, v(u(aa))+8))
	*D(p.Add(a, v(u(g))+16)) = a2
	aG = Fn30899(m, X, g+8, e, f)
	a = m.M
	m.G0 = g + ab
	if aG == 0 {
		F = Z
		goto j
	}
	w = w + 24
	E = E + 1
	goto h
m:
	ah = t + y
	ai = ah + 24
	aM = m.G0
	aj = 32
	k = aM - aj
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = 10841320
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = a3
	a4 = *D(p.Add(a, v(u(ai))+8))
	*D(p.Add(a, v(u(k))+16)) = a4
	aN = Fn30899(m, W, k+8, f, e)
	a = m.M
	m.G0 = k + aj
	if aN == 0 {
		L = ah
		goto n
	}
	y = y + 24
	K = K + 1
	goto l
c:
	an = 1
	Fn29670(m, c+256, an)
	a = m.M
	n = ad
	x = x + an
	goto k
p:
	return
}
func Fn44828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, d, ac, ad, z i
	var ae, af, ag, ah, ai, aj, ak, l, al, am, an, ao, ap, aq, ar, as i
	var A, g, e, at, n, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D i
	var aS, E, aT, aU, aV, aW, o, aX, aY, aZ, a0, a1, F, G, H, q i
	var f, r, s, t, w, x, a2, a3, a4, a5, K, h, y, a6, L, a7 i
	var a8, a9, N, O, P, Q, R, b i
	var ba, bb, bc, bd j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *I(p.Add(a, u(l0)))
	aO = Fn44826(m, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aR = *I(p.Add(a, v(u(l0))+4))
	D = Fn44826(m, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	aT = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aT
	*I(p.Add(a, v(u(l0))+4)) = E
	aU = *I(p.Add(a, u(l0)))
	aV = Fn44826(m, E, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	bc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bc, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a4 = Fn44826(m, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = a6
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn44827(m, l0, A, g, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l1 + -4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aw = Fn44826(m, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = az
	*I(p.Add(a, u(n))) = ay
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aC = Fn44826(m, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aG = Fn44826(m, B, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = C
	aJ = *I(p.Add(a, u(l0)))
	aK = Fn44826(m, C, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = c
		goto b
	}
	bb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bb, j(32))
	return 1
h:
	Fn44827(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, u(l0)))
	aa = Fn44826(m, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = l1 + -4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	z = Fn44826(m, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aa != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ag
	*I(p.Add(a, u(d))) = af
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, u(l0)))
	aj = Fn44826(m, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		b = c
		goto b
	}
	ba = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(ba, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = Fn44826(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		b = c
		goto b
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(k))) = W
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		al = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = al
		*I(p.Add(a, u(d))) = l
		return 1
	}
	am = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = am
	an = *I(p.Add(a, u(d)))
	ao = Fn44826(m, an, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(d))) = aq
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		aX = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = aX
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = aY
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = Fn44826(m, aZ, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	bd = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bd, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	a8 = Fn44826(m, K, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn45126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, Q, R, S, T, V, W, X, Y, Z, aa, y, ab, ac, ad i
	var ae, l, g, z, A, C, af, ag, ah, ai, D, aj, ak, al, am, e i
	var an, ao, n, E, ap, o, F, d, G, q, aq, ar, as, H, f, at i
	var r, s, au, av, t, w, aw, ax, ay, az, aA, aB, aC, K, aD, aE i
	var aF, L, aG, aH, aI, h, aJ, x, aK, N, aL, aM, aN, aO, aP, aQ i
	var O, aR, aS j
	_, _, _, _, _ = ay, aB, aE, aG, aJ
	P = m.G0
	c = P - 320
	m.G0 = c
	base.MemoryFill(m, c+80, i(0), i(240))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 17711136
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+72)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = R
	Fn45124(m, l1, c+236, c+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = i(*B(p.Add(a, v(u(l1))+1680)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))) = b(T)
	V = *I(p.Add(a, v(u(l1))+1640))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = V
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17711176, 4)))
	*I(p.Add(a, v(u(c))+256)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = W
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = O
	*J(p.Add(a, v(u(c))+32)) = O
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Z != 1 {
		goto h
	}
	Fn45112(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	y = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ac {
		l = 1
		goto e
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ad != 1 {
		l = 0
		goto e
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ae == 0)
e:
	*I(p.Add(a, v(u(c))+28)) = 0
	g = ab
	z = y
i:
	if g != 0 {
		goto j
	}
	L = 0
k:
	aG = Fn45111(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(c))+44))
	h = *I(p.Add(a, v(u(c))+36))
	aJ = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	x = h
m:
	if x == 0 {
		goto n
	}
	aK = *I(p.Add(a, v(u(c))+40))
	if h < 0 {
		goto o
	}
	N = c + 40
p:
	Fn26329(m, 0, N, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	aP = *I(p.Add(a, v(u(c))+236))
	Fn9058(m, aP)
	a = m.M
	if -1 < h {
		goto q
	}
	aQ = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, aQ)
	a = m.M
q:
	m.G0 = c + 320
	return L
d:
	return 0
a:
	aM = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < aN {
		goto r
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, aO)
	a = m.M
r:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto d
s:
	aE = Fn9629(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = 1
	goto k
j:
	A = g + 8
	if l != 0 {
		goto t
	}
	C = Fn26320(m, 0, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = C
	if C == 0 {
		goto b
	}
	Fn45121(m, c+32, c+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
u:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if D == 0 {
		goto b
	}
	aj = m.T0[D].(func(*base.Module, i, i) i)(m, c+72, c+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	am = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, u(l2))) = al + am
	if aj == 0 {
		goto b
	}
	e = Fn9626(m, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	E = Fn64572(m, ao, 65536, n, n)
	a = m.M
	if E == n {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 1
v:
	ap = *I(p.Add(a, u(e)))
	o = 0
	F = Fn64572(m, ap, 2, o, o)
	a = m.M
	if F == o {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10207
w:
	d = 31
x:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[28]))), 0, 1))))
	if G == 47 {
		goto f
	}
	if G == 92 {
		goto f
	}
	d = d + -1
	goto x
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	g = aD
	z = K
	goto i
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ah == 0 {
		goto b
	}
	goto u
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[29]))), 0, 1))))
	if aq != 112 {
		f = q
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[30]))), 0, 1))))
	if ar != 108 {
		f = q
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[31]))), 0, 1))))
	if as == 95 {
		goto z
	}
	H = 0
A:
	f = H
c:
	if f == 0 {
		goto g
	}
	at = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, at, 512, r, r)
	a = m.M
	if s == r {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	au = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = au
g:
	av = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, av, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 10
	*I(p.Add(a, u(w))) = 307886
B:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, u(c))) = ax
	ay = Fn45122(m, e, 480170, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto C
	}
	goto s
z:
	H = 305676
	goto A
C:
	aA = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
l:
	x = aI
	goto m
o:
	N = aK
	goto p
}
func Fn46602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, c, f, ah, h, ai, N, aj, ak, d, al, O, P, e, l, r i
	var n, Q, R, am, T, U, V, an, W, X, Y, ao, s, t, g, ap i
	var aq, ar, as, at, y, Z, z, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aa, A, aE, aF, C, D, aG, aH, aI, aJ, aK, aL, w, ab, o i
	var x, ac, E, aM, F, ad, ae, q, aN, aO, aP, aQ, aR, aS, aT, aU i
	var G, H, af, aV, K, L, aW, aX, aY, aZ i
	var a0, a1, a2, a3 j
	_, _ = ar, aL
	ag = m.G0
	c = ag - 64
	m.G0 = c
	f = Fn46380(m, c+28, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	h = Fn9013(m, 32, 9685386)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	N = Fn46614(m, h, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4))) = l2
	*I(p.Add(a, v(u(N))+24)) = l3
j:
	d = Fn46614(m, c, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = h
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18385340, 4)))
	if O != 0 {
		goto l
	}
	P = 18385340
	s = P
	t = P
b:
	g = Fn9012(m, 44)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(aq)
	*I(p.Add(a, v(u(c))+56)) = 18385336
	*I(p.Add(a, v(u(c))+52)) = g
	ar = Fn46614(m, g+16, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = s
	aA = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aA
	aB = 1
	*B(p.Add(a, v(u(c))+60)) = b(aB)
	aC = 0
	aD = *I(p.Add(a, k[32]))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if aa == aC {
		goto n
	}
	*I(p.Add(a, k[32])) = aa
n:
	A = 0
	aE = *I(p.Add(a, k[33]))
	Fn13373(m, aE, g)
	a = m.M
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18385344, 4)))
	*I(p.Add(a, k[34])) = aF + 1
	*I(p.Add(a, v(u(c))+52)) = A
	C = c + 52
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(C))) = A
	if D == A {
		goto e
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	if aG != 1 {
		goto o
	}
	Fn46611(m, D+16)
	a = m.M
o:
	Fn9018(m, D, 44)
	a = m.M
e:
	aH = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aH {
		goto p
	}
	aI = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, aI)
	a = m.M
p:
	aJ = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aJ {
		goto q
	}
	aK = *I(p.Add(a, u(d)))
	Fn9058(m, aK)
	a = m.M
q:
	aL = 0
	w = *I(p.Add(a, k[35]))
	ab = *I(p.Add(a, k[36]))
	if u(ab) <= u(w) {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = h
	L = w + 4
f:
	*I(p.Add(a, k[35])) = L
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < aW {
		goto s
	}
	aX = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, aX)
	a = m.M
s:
	aY = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < aY {
		goto t
	}
	aZ = *I(p.Add(a, u(f)))
	Fn9058(m, aZ)
	a = m.M
t:
	m.G0 = c + 64
	return
c:
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = G + x
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = h
	af = H - ac<<2
	if x == 0 {
		goto u
	}
	base.MemoryCopy(m, af, o, x)
u:
	aV = 0
	*I(p.Add(a, k[36])) = G + q<<2
	K = H + 4
	*I(p.Add(a, k[35])) = K
	*I(p.Add(a, k[37])) = af
	if o == aV {
		L = K
		goto f
	}
	Fn9018(m, o, F)
	a = m.M
	L = K
	goto f
a:
	aQ = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < aR {
		goto v
	}
	aS = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, aS)
	a = m.M
v:
	aT = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < aT {
		goto w
	}
	aU = *I(p.Add(a, u(f)))
	Fn9058(m, aU)
	a = m.M
w:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
k:
	ak = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, h)
	a = m.M
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
d:
	av = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < aw {
		goto x
	}
	ax = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, ax)
	a = m.M
x:
	ay = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ay {
		goto y
	}
	az = *I(p.Add(a, u(d)))
	Fn9058(m, az)
	a = m.M
y:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
l:
	l = O
	n = 18385340
	e = l
	r = n
i:
	Q = e + 16
	R = Fn25398(m, d, Q)
	a = m.M
	if R&255 != 0 {
		T = R
		goto z
	}
	am = Fn25398(m, d+12, e+28)
	a = m.M
	T = am
z:
	if -1 < base.I32_extend8_s(T) {
		goto A
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if U != 0 {
		l = U
		n = e
		e = l
		r = n
		goto i
	}
	s = e
	t = e
	goto b
B:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ao != 0 {
		goto e
	}
	s = e
	t = r
	goto b
A:
	V = Fn25398(m, Q, d)
	a = m.M
	if V&255 != 0 {
		W = V
		goto C
	}
	an = Fn25398(m, e+28, d+12)
	a = m.M
	W = an
C:
	if -1 < base.I32_extend8_s(W) {
		goto B
	}
	X = e + 4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if Y != 0 {
		l = Y
		n = X
		e = l
		r = n
		goto i
	}
	s = e
	t = X
	goto b
m:
	at = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = c + 52
	Z = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = Z
	if z == Z {
		goto D
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 1))))
	if au != 1 {
		goto E
	}
	Fn46611(m, z+16)
	a = m.M
E:
	Fn9018(m, z, 44)
	a = m.M
D:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto d
r:
	o = *I(p.Add(a, k[37]))
	x = w - o
	ac = x >> 2
	E = ac + 1
	if u(E) < 1073741824 {
		goto F
	}
	Fn46654(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
F:
	F = ab - o
	ad = F >> 1
	if u(E) < u(ad) {
		goto G
	}
	ae = E
H:
	if u(F) < 2147483644 {
		goto I
	}
	q = 1073741823
J:
	if q == 0 {
		G = 0
		goto h
	}
	if u(q) < 1073741824 {
		goto K
	}
	Fn9770(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
G:
	ae = ad
	goto H
I:
	q = ae
	goto J
K:
	aO = Fn9012(m, q<<2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = aO
	goto h
}
func Fn46791(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, U, b, V, W, X, Y, Z, E, aa, ab, c, ac, ad, n, F i
	var ae, o, G, d, H, q, af, ag, ah, K, e, ai, r, s, aj, ak i
	var t, L, h, N, w, O, x, al, y, z, am, A, C, an, ao, ap i
	var aq, ar, f, as, at, au, P, Q, av, aw, ax, ay, az, R, aA, aB i
	var aC, aD, aE, aF, aG, aH, l, aI, aJ, aK, aL, g, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, D i
	var aW, aX, aY j
	_, _, _ = an, aq, aU
	T = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if V != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4))) = 7
	D = T
d:
	m.G0 = b + 32
	return D
j:
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17821152, 4)))
	X = Fn14662(m, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 256, 4)))
	if E == 0 {
		goto e
	}
	aa = m.T0[E].(func(*base.Module) i)(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto e
	}
	c = Fn9626(m, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	F = Fn64572(m, ad, 65536, n, n)
	a = m.M
	if F == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 2
k:
	ae = *I(p.Add(a, u(c)))
	o = 0
	G = Fn64572(m, ae, 2, o, o)
	a = m.M
	if G == o {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10005
l:
	d = 54
m:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[38]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto m
n:
	aU = Fn9629(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = 0
	goto d
e:
	f = Fn11138(m, b+16, 1084777)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn46667(m, l0, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	P = 1
	if at != 0 {
		l = P
		goto g
	}
	Q = Fn48375(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 32, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, Q, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		l = P
		goto g
	}
	R = Fn48325(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, R, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	l = aD
g:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aI {
		goto o
	}
	aJ = *I(p.Add(a, u(f)))
	Fn9058(m, aJ)
	a = m.M
o:
	aK = Fn46675(m, l0, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = Fn11138(m, b+16, 1076244)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn46667(m, l0, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto p
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aS {
		goto q
	}
	aT = *I(p.Add(a, u(g)))
	Fn9058(m, aT)
	a = m.M
q:
	*I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4))) = 7
	D = l | (aK | aN)
	goto d
a:
	return 0
f:
	q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&72569914916864 == 0 {
		e = q
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[39]))), 0, 1))))
	if af != 112 {
		e = q
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[40]))), 0, 1))))
	if ag != 108 {
		e = q
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[41]))), 0, 1))))
	if ah == 95 {
		goto r
	}
	K = 0
s:
	e = K
c:
	if e == 0 {
		goto h
	}
	ai = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ai, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = aj
h:
	ak = *I(p.Add(a, u(c)))
	t = 0
	L = Fn64572(m, ak, 128, t, t)
	a = m.M
	if L == t {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 645
t:
	h = 50
u:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[41]))), 0, 1))))
	if N == 47 {
		goto i
	}
	if N == 92 {
		goto i
	}
	w = -1
	O = h + w
	if O != w {
		h = O
		goto u
	}
	x = w
v:
	al = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, al, 64, y, y)
	a = m.M
	if z == y {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 49 - x
	*I(p.Add(a, u(z))) = x + 508394
w:
	am = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, am, 256, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 34
	*I(p.Add(a, u(C))) = 129064
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1555618
	*I(p.Add(a, u(b))) = 1007706
	an = Fn9627(m, c, 10005, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto y
	}
	goto n
r:
	K = 305676
	goto s
y:
	ap = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
i:
	x = h
	goto v
b:
	aF = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aG {
		goto z
	}
	aH = *I(p.Add(a, u(f)))
	Fn9058(m, aH)
	a = m.M
z:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
p:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aQ {
		goto A
	}
	aR = *I(p.Add(a, u(g)))
	Fn9058(m, aR)
	a = m.M
A:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn48917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, b, x, y, z, A, C, D, E, F, G, H, K, L, N i
	var O, h, P, Q, R, T, U, V, W, X, Y, k, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, d, ak, al, e, am, l, an, n, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, f i
	var aE, o, aF, q, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, g, aU, r, aV, s, aW, aX, aY, aZ, a0, a1, t, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj j
	_, _, _, _, _, _, _ = am, aE, aU, a0, a4, bb, bd
	w = m.G0
	c = w - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn9639(m, b+8, 1509414, 27)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, y, 1547932, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 60, 4)))
	bf = m.T0[E].(func(*base.Module, i) j)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn8127(m, A, bf)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn9639(m, G, 1536637, 3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9639(m, K, 1548009, 19)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 84, 4)))
	bg = m.T0[Q].(func(*base.Module, i) j)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn8127(m, N, bg)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1536637, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9639(m, V, 1547852, 15)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+88))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 60, 4)))
	bh = m.T0[aa].(func(*base.Module, i) j)(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn8127(m, X, bh)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9639(m, ac, 1536637, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1544644, 8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 68, 4)))
	d = m.T0[aj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	am = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	l = d
d:
	an = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto e
	}
	n = e
f:
	ao = Fn9639(m, ag, l, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9639(m, ao, 1026634, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9639(m, aq, 1543495, 20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+36))
	av = Fn8117(m, as, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9639(m, av, 1536772, 2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9639(m, ax, 1536730, 40)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9639(m, az, 1548451, 21)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+52))
	f = i(*S(p.Add(a, v(u(l0))+63)))
	aE = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	o = l0 + 52
h:
	aF = *I(p.Add(a, v(u(l0))+56))
	if f < 0 {
		goto i
	}
	q = f
j:
	aG = Fn9639(m, aB, o, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9639(m, aG, 1536772, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9639(m, aI, 1545638, 14)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, v(u(l0))+64)))
	aN = Fn8113(m, aK, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn9639(m, aN, 1536772, 2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn9639(m, aP, 1544586, 14)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+68))
	g = i(*S(p.Add(a, v(u(l0))+79)))
	aU = base.B2i32(g < 0)
	if g < 0 {
		goto k
	}
	r = l0 + 68
l:
	aV = *I(p.Add(a, v(u(l0))+72))
	if g < 0 {
		goto m
	}
	s = g
n:
	aW = Fn9639(m, aR, r, s)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9639(m, aW, 1536772, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9639(m, aY, 10484, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = 12
	Fn23159(m, c+t, b+t, c+175)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < a6 {
		goto o
	}
	a7 = *I(p.Add(a, u(l1)))
	Fn9058(m, a7)
	a = m.M
o:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = bj
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = a8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	a9 = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < a9 {
		goto p
	}
	ba = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, ba)
	a = m.M
p:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	bb = Fn8423(m, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = Fn8075(m, b+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	a3 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = Fn23160(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
b:
	return
c:
	l = al
	goto d
e:
	n = an
	goto f
g:
	o = aD
	goto h
i:
	q = aF
	goto j
k:
	r = aT
	goto l
m:
	s = aV
	goto n
}
func Fn49864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, G, K, L, f, N, O, P, Q, R, r, s, T, t, U i
	var V, W, d, X, Y, g, Z, w, x, aa, y, ab, ac, ad, e, ae i
	var af, k, ag, ah, l, ai, aj, ak, al, am, n, an, ao, ap, aq, ar i
	var o, as, at, au, av, aw, z, A, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, B i
	var aU, aV, aW, aX, aY, aZ, a0, C, D, E, F i
	var a1, a2, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, bc, bd, be, bf j
	_, _, _, _ = U, ab, az, aT
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11074044
	b = Fn48790(m, l0, 11073376, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 11073180
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11072892
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 2))) = h(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = L
	f = b + 44
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	if N < 0 {
		goto h
	}
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = a1
	C = 52
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 4))) = O
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 11021644
	r = 60
	s = Fn48791(m, b+r, l1+r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 72
	U = Fn48792(m, b+t, l1+t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	g = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 11021644
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	*I(p.Add(a, v(u(b))+84)) = Z
	w = 92
	x = Fn48791(m, b+w, l1+w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	y = 104
	ab = Fn48792(m, b+y, l1+y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	k = b + 88
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = a4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = ag
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 2))) = h(ah)
	l = b + 132
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 143, 1))))
	if ai < 0 {
		goto l
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+132)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = a5
	D = 140
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 4))) = aj
m:
	n = b + 144
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 155, 1))))
	if an < 0 {
		goto n
	}
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = a6
	E = 152
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 4))) = ao
o:
	o = b + 156
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 167, 1))))
	if as < 0 {
		goto p
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+156)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = a7
	F = 164
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1+F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 4))) = at
q:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+180)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+188)), 0, 8))) = q
	*I(p.Add(a, v(u(b))+168)) = l2
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = a8
	z = 172
	A = b + z
	Fn46226(m, A, l1+z, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto r
	}
	return b
d:
	return 0
e:
	aS = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = 11073376
	B = *I(p.Add(a, base.MemoryEA(m, 11073376, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = B
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(B+-24)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, 11073376, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aU)), 0, 4))) = aV
	aW = *I(p.Add(a, u(b)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+-20)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, 11073376, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aX)), 0, 4))) = aY
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aZ {
		goto s
	}
	a0 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, a0)
	a = m.M
s:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto d
h:
	P = *I(p.Add(a, v(u(l1))+44))
	Q = *I(p.Add(a, v(u(l1))+48))
	Fn16351(m, f, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	goto i
a:
	aP = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < aQ {
		goto t
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, aR)
	a = m.M
t:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto e
j:
	W = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if d == 0 {
		goto u
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46564(m, s, X)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46564(m, s, Y)
	a = m.M
	Fn46582(m, d+16)
	a = m.M
	Fn9018(m, d, 40)
	a = m.M
u:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
b:
	aM = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11021644
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn46572(m, b+72, aN)
	a = m.M
	aO = *I(p.Add(a, v(u(g))+8))
	Fn46564(m, b+60, aO)
	a = m.M
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
k:
	ad = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if e == 0 {
		goto v
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46564(m, x, ae)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46564(m, x, af)
	a = m.M
	Fn46582(m, e+16)
	a = m.M
	Fn9018(m, e, 40)
	a = m.M
v:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
f:
	aJ = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11021644
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	Fn46572(m, b+104, aK)
	a = m.M
	aL = *I(p.Add(a, v(u(k))+8))
	Fn46564(m, b+92, aL)
	a = m.M
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto b
l:
	ak = *I(p.Add(a, v(u(l1))+132))
	al = *I(p.Add(a, v(u(l1))+136))
	Fn16351(m, l, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	goto m
g:
	aG = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 143, 1))))
	if -1 < aH {
		goto w
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aI)
	a = m.M
w:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto f
n:
	ap = *I(p.Add(a, v(u(l1))+144))
	aq = *I(p.Add(a, v(u(l1))+148))
	Fn16351(m, n, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto g
	}
	goto o
c:
	aD = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 155, 1))))
	if -1 < aE {
		goto x
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, aF)
	a = m.M
x:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto g
p:
	au = *I(p.Add(a, v(u(l1))+156))
	av = *I(p.Add(a, v(u(l1))+160))
	Fn16351(m, o, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	goto q
r:
	ay = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn49837(m, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 167, 1))))
	if -1 < aB {
		goto y
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
y:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto c
}
func Fn52376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var bi, c, bj, D, ay, bk, bl, bm, E, bn, F, az, G, aA, bo, K i
	var aB, L, bp, bq, br, bs, t, bt, aC, bu, bv, aD, aE, aF, bw, k i
	var bx, r, d, by, N, O, aG, bz, P, w, Q, R, aH, aI, bA, aJ i
	var aK, S, T, U, aL, bB, V, W, X, bC, Y, x, Z, aa, aM, aN i
	var bD, aO, aP, ab, ac, ad, aQ, aR, bE, ae, aS, aT, n, bF, aU, aV i
	var aW, bG, l, bH, s, e, bI, af, ag, aX, bJ, ah, y, ai, aj, aY i
	var aZ, bK, a0, a1, ak, al, am, a2, bL, an, ao, ap, bM, aq, z, ar i
	var as, a3, a4, bN, a5, a6, at, au, av, a7, a8, bO, aw, a9, ba, bb i
	var bP, bQ, bR, bc, bS i
	var o, bd, be, bf, ax, bg, bh, f, bT, bU, A, g, bV, bW, C, q j
	var bX, bY j
	bi = m.G0
	c = bi - 368
	m.G0 = c
	if l0 == 0 {
		goto o
	}
	bj = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	D = l0
p:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+1+ay)), 0, 1))))
	if bk&8 != 0 {
		D = D + 1
		goto p
	}
	if ay != 45 {
		goto q
	}
o:
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	E = c + 80
	bn = m.G0
	F = bn - 16
	m.G0 = F
	if !(-1 < o) {
	}
	az = Fn65655(m, F+15, o)
	a = m.M
	G = E + az
	if az&1 != 0 {
		goto r
	}
	K = G
	bf = o
s:
	if u(K) <= u(E) {
		goto t
	}
	aB = K
	ax = bf
u:
	L = aB + -2
	bg = 100
	bh = base.I64_div_u_s(ax, bg)
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ax-bh*bg)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(bp)
	if u(E) < u(L) {
		aB = L
		ax = bh
		goto u
	}
t:
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(bq)
	m.G0 = F + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	*I(p.Add(a, u(c))) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 80
	m.T0[bl].(func(*base.Module, i, i, i))(m, 2, 82, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	q = o
c:
	if l1 == 0 {
		goto d
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if bR != 0 {
		goto d
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	if v(bX) <= v(q) {
		goto d
	}
	*J(p.Add(a, u(bc))) = q
d:
	bY = Fn52375(m, q, l2, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	m.G0 = c + 368
	return bY
q:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 0
	f = Fn9458(m, l0, c+352, 10)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bu != 0 {
		goto h
	}
	bv = *I(p.Add(a, u(t)))
	if bv != 0 {
		goto h
	}
	q = f
	goto c
r:
	aA = G + -1
	bd = 10
	be = base.I64_div_u_s(o, bd)
	bo = base.I32_wrap_i64(o-be*bd) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(bo)
	K = aA
	bf = be
	goto s
b:
	return 0
h:
	*J(p.Add(a, v(u(c))+344)) = f
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 359, 1))) = b(aD)
	aE = 0
	*I(p.Add(a, v(u(c))+84)) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = aE
	*I(p.Add(a, v(u(c))+360)) = c + 352
	*I(p.Add(a, v(u(c))+80)) = c + 344
	bT = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+72)) = bT
	bU = *J(p.Add(a, v(u(c))+360))
	*J(p.Add(a, v(u(c))+64)) = bU
	aF = c + 64
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	k = base.I32_wrap_i64(A)
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	r = base.I32_wrap_i64(j(v(A) >> 32))
	d = (bw-k)<<3 + (bx - r)
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+359)), 0, 1))))
	if by != aD {
		goto v
	}
	if 4294967296 <= v(A) {
		goto w
	}
	P = k
	w = d
	Q = 0
x:
	if 32 <= u(w) {
		goto y
	}
	T = w
	U = Q
	aL = P
z:
	if T == 0 {
		ae = U
		goto e
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aS = base.I32_popcnt(bB&i(base.Ui32(i(-1))>>(uint(32-T)%32))) + U
A:
	aT = *I(p.Add(a, u(t)))
	if aT == 68 {
		g = 0
		goto a
	}
	n = i(*B(p.Add(a, u(aC))))
	if 100 < n {
		goto B
	}
	switch n + -69 {
	case 0:
		goto i
	case 1, 3, 4, 5, 7, 9, 10:
		goto f
	case 2:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 11:
		goto m
	default:
	}
	if n == 84 {
		goto n
	}
f:
	*I(p.Add(a, v(u(c))+56)) = l0
	*I(p.Add(a, v(u(c))+52)) = bs
	*I(p.Add(a, v(u(c))+48)) = base.I32_extend8_s(n)
	Fn52183(m, 1, 58, c+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
C:
	*I(p.Add(a, u(l3))) = 1
	q = 0
	goto c
e:
	aS = ae
	goto A
v:
	if 4294967296 <= v(A) {
		goto D
	}
	Y = k
	x = d
	Z = 0
E:
	if 32 <= u(x) {
		goto F
	}
	ac = x
	ad = Z
	aQ = Y
G:
	if ac == 0 {
		ae = ad
		goto e
	}
	aR = -1
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	ae = base.I32_popcnt(i(u(aR)>>(uint(32-ac)%32))&(bE^aR)) + ad
	goto e
w:
	N = 32 - r
	if u(d) < u(N) {
		goto H
	}
	O = N
I:
	aG = -1
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = k + 4
	w = d - O
	Q = base.I32_popcnt(i(u(aG)>>(uint(N-O)%32)) & (aG << (uint(r) % 32)) & bz)
	goto x
H:
	O = d
	goto I
y:
	R = P
	aH = w
	aI = Q
J:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aJ = base.I32_popcnt(bA) + aI
	aK = R + 4
	S = aH + -32
	if 31 < u(S) {
		R = aK
		aH = S
		aI = aJ
		goto J
	}
	T = S
	U = aJ
	aL = aK
	goto z
D:
	V = 32 - r
	if u(d) < u(V) {
		goto K
	}
	W = V
L:
	X = -1
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Y = k + 4
	x = d - W
	Z = base.I32_popcnt(i(u(X)>>(uint(V-W)%32)) & (X << (uint(r) % 32)) & (bC ^ X))
	goto E
K:
	W = d
	goto L
F:
	aa = Y
	aM = x
	aN = Z
M:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aO = base.I32_popcnt(bD^-1) + aN
	aP = aa + 4
	ab = aM + -32
	if 31 < u(ab) {
		aa = aP
		aM = ab
		aN = aO
		goto M
	}
	ac = ab
	ad = aO
	aQ = aP
	goto G
a:
	*J(p.Add(a, v(u(c))+344)) = g
	aU = 1
	*B(p.Add(a, v(u(c))+359)) = b(aU)
	aV = 0
	*I(p.Add(a, v(u(c))+84)) = aV
	*I(p.Add(a, v(u(c))+364)) = aV
	*I(p.Add(a, v(u(c))+360)) = c + 352
	*I(p.Add(a, v(u(c))+80)) = c + 344
	bV = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+40)) = bV
	bW = *J(p.Add(a, v(u(c))+360))
	*J(p.Add(a, v(u(c))+32)) = bW
	aW = c + 32
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	l = base.I32_wrap_i64(C)
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	s = base.I32_wrap_i64(j(v(C) >> 32))
	e = (bG-l)<<3 + (bH - s)
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+359)), 0, 1))))
	if bI != aU {
		goto N
	}
	if 4294967296 <= v(C) {
		goto O
	}
	ah = l
	y = e
	ai = 0
P:
	if 32 <= u(y) {
		goto Q
	}
	al = y
	am = ai
	a2 = ah
R:
	if al == 0 {
		aw = am
		goto g
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a9 = base.I32_popcnt(bL&i(base.Ui32(i(-1))>>(uint(32-al)%32))) + am
S:
	if aS == a9 {
		bb = aT
		goto T
	}
	ba = 68
	*I(p.Add(a, u(t))) = ba
	bb = ba
T:
	if bb != 68 {
		q = g
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = l0
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	m.T0[bP].(func(*base.Module, i, i, i))(m, 1, 79, c+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto C
n:
	g = f << 40
	goto a
k:
	g = f << 10
	goto a
i:
	g = f << 60
	goto a
m:
	g = f << 50
	goto a
U:
	if n != 116 {
		goto f
	}
	goto n
j:
	g = f << 30
	goto a
l:
	g = f << 20
	goto a
B:
	switch n + -101 {
	case 0:
		goto i
	case 1, 3, 4, 5, 7, 9, 10:
		goto f
	case 2:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 11:
		goto m
	default:
		goto U
	}
g:
	a9 = aw
	goto S
N:
	if 4294967296 <= v(C) {
		goto V
	}
	aq = l
	z = e
	ar = 0
W:
	if 32 <= u(z) {
		goto X
	}
	au = z
	av = ar
	a7 = aq
Y:
	if au == 0 {
		aw = av
		goto g
	}
	a8 = -1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	aw = base.I32_popcnt(i(u(a8)>>(uint(32-au)%32))&(bO^a8)) + av
	goto g
O:
	af = 32 - s
	if u(e) < u(af) {
		goto Z
	}
	ag = af
aa:
	aX = -1
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ah = l + 4
	y = e - ag
	ai = base.I32_popcnt(i(u(aX)>>(uint(af-ag)%32)) & (aX << (uint(s) % 32)) & bJ)
	goto P
Z:
	ag = e
	goto aa
Q:
	aj = ah
	aY = y
	aZ = ai
ab:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	a0 = base.I32_popcnt(bK) + aZ
	a1 = aj + 4
	ak = aY + -32
	if 31 < u(ak) {
		aj = a1
		aY = ak
		aZ = a0
		goto ab
	}
	al = ak
	am = a0
	a2 = a1
	goto R
V:
	an = 32 - s
	if u(e) < u(an) {
		goto ac
	}
	ao = an
ad:
	ap = -1
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aq = l + 4
	z = e - ao
	ar = base.I32_popcnt(i(u(ap)>>(uint(an-ao)%32)) & (ap << (uint(s) % 32)) & (bM ^ ap))
	goto W
ac:
	ao = e
	goto ad
X:
	as = aq
	a3 = z
	a4 = ar
ae:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	a5 = base.I32_popcnt(bN^-1) + a4
	a6 = as + 4
	at = a3 + -32
	if 31 < u(at) {
		as = a6
		a3 = at
		a4 = a5
		goto ae
	}
	au = at
	av = a5
	a7 = a6
	goto Y
}
func Fn52446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, b, U, V, B, W, C, s, g, X, d, Y, Z, aa, t, ab i
	var D, E, F, h, ac, G, e, H, ad, ae, l, af, ag, ah, w, K i
	var c, L, N, O, x, y, f, ai, aj, P, ak, al, am, an, ao, ap i
	var aq, Q, ar, as, at, au, av, aw, ax, ay, az, aA, aB, n, aC, aD i
	var o, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, z, q, aQ i
	var aR, r, aS, aT, aU, aV, aW, aX, A i
	var R, aY, aZ, a0 j
	_, _, _ = aH, aL, aV
	T = m.G0
	b = T - 64
	m.G0 = b
	U = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	B = m.T0[V].(func(*base.Module, i, i, i) i)(m, 18402752, 509387, 454)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = C
	R = 0
	*J(p.Add(a, v(u(b))+52)) = R
	s = b + 44
	*I(p.Add(a, v(u(b))+40)) = s
	*J(p.Add(a, v(u(b))+44)) = R
	g = C
j:
	if l1 <= g {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0+g<<2)), 0, 4)))
	d = Fn9646(m, b+28, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = i(*S(p.Add(a, v(u(b))+39)))
	if aa < 0 {
		goto l
	}
	t = d
m:
	*I(p.Add(a, v(u(b))+24)) = t
	ab = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18402792, 4)))
	if D == ab {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	F = 18402792
	h = D
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	G = Fn9471(m, ac, E)
	a = m.M
	if G < 0 {
		goto o
	}
	e = h
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		F = e
		h = H
		goto n
	}
	if e == 18402792 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ae = Fn9471(m, E, ad)
	a = m.M
	if -1 < ae {
		l = e
		goto q
	}
e:
	l = 18402792
q:
	if l != 18402792 {
		goto r
	}
	*I(p.Add(a, u(b))) = t
	Fn52425(m, 3537, 0, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
s:
	aw = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < aw {
		goto t
	}
	ax = *I(p.Add(a, u(d)))
	ay = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
t:
	z = 1
u:
	q = *I(p.Add(a, v(u(b))+44))
	if q == 0 {
		goto v
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn52429(m, aQ)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn52429(m, aR)
	a = m.M
	Fn9018(m, q, 20)
	a = m.M
v:
	r = *I(p.Add(a, v(u(b))+52))
	if r == 0 {
		goto w
	}
	*I(p.Add(a, v(u(b))+56)) = r
	aS = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, r, aS-r)
	a = m.M
w:
	if B != 0 {
		A = z
		goto f
	}
	aT = *I(p.Add(a, k[42]))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 44, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, 18402752, 512737, 71)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto x
	}
	A = z
f:
	m.G0 = b + 64
	return A
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	z = az
	goto u
c:
	aK = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto z
	}
	m.ExcPending = 1
	goto b
d:
	aB = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if n == 0 {
		goto A
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn52429(m, aC)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn52429(m, aD)
	a = m.M
	Fn9018(m, n, 20)
	a = m.M
A:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if o == 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = o
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	Fn9018(m, o, aE-o)
	a = m.M
B:
	if B != 0 {
		goto C
	}
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 44, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i) i)(m, 18402752, 512737, 71)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto D
	}
C:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto c
k:
	az = Fn52421(m, b+52)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	goto y
a:
	as = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < at {
		goto E
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	av = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, au, av&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto d
F:
	ap = *I(p.Add(a, u(d)))
	aq = i(*S(p.Add(a, v(u(b))+39)))
	if aq < 0 {
		goto G
	}
	Q = d
H:
	*I(p.Add(a, v(u(b))+16)) = Q
	Fn52425(m, 3545, 0, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
l:
	t = Z
	goto m
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	*I(p.Add(a, v(u(b))+24)) = ag
	Fn52438(m, b+52, b+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l))+20))
	K = *I(p.Add(a, v(u(b))+44))
	if K == 0 {
		x = s
		y = s
		goto h
	}
	c = K
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(L) <= u(w) {
		goto I
	}
	N = *I(p.Add(a, u(c)))
	if N != 0 {
		c = N
		goto i
	}
	x = c
	y = c
h:
	f = Fn9012(m, 20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = w
	*I(p.Add(a, v(u(f))+8)) = x
	aj = *I(p.Add(a, v(u(b))+40))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if P == 0 {
		goto J
	}
	*I(p.Add(a, v(u(b))+40)) = P
J:
	ak = *I(p.Add(a, v(u(b))+44))
	Fn13373(m, ak, f)
	a = m.M
	al = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, v(u(b))+48)) = al + 1
	am = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < am {
		goto K
	}
	an = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, an, ao&2147483647)
	a = m.M
K:
	g = g + 1
	goto j
o:
	e = F
	goto p
L:
	x = c
	y = c + 4
	goto h
I:
	if u(w) <= u(L) {
		goto F
	}
	O = *I(p.Add(a, v(u(c))+4))
	if O != 0 {
		c = O
		goto i
	}
	goto L
G:
	Q = ap
	goto H
D:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = b
	aL = Fn9042(m, i(a0))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	Fn52473(m, 488121)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	A = 1
	goto f
g:
	return 0
x:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, ah, ai, aj, ak, c, al, g, am, an, F, G, ao, ap, aq i
	var ar, H, s, as, at, au, av, aw, ax, ay, K, L, az, aA, N, aB i
	var aC, aD, O, x, P, aE, aF, Q, aG, h, R, l, S, aH, aI, aJ i
	var T, aK, V, y, aL, aM, n, aN, aO, z, W, X, aP, Y, aQ, aR i
	var aS, aT, aU, aV, e, aW, aX, aY, aZ, a0, a1, Z, a2, a3, o, a4 i
	var A, t, aa, a5, a6, a7, ab, a8, ac, C, a9, ba, q, r, bb, bc i
	var ad, bd, D, be, f, bf, bg, ae, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, bq, br, w, bs, bt i
	var bu, bv, bw, E, af, bx, by j
	_, _, _, _ = aq, aE, be, bf
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	ai = Fn52798(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	Fn52818(m, c, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+504))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 48, 4)))
	F = an & 32768
	if F != 0 {
		goto g
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if G == 0 {
		goto g
	}
	if G == 1 {
		goto n
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if ao&1 == 0 {
		goto g
	}
n:
	ap = *I(p.Add(a, v(u(l0))+508))
	aq = Fn52900(m, l0, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = 149
	s = *I(p.Add(a, v(u(l0))+508))
	if s == 0 {
		w = H
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4584, 4)))
	if as == 0 {
		goto o
	}
	at = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6325, 1))) = b(at)
o:
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6324, 1))) = b(au)
	w = H
h:
	Fn52819(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto p
	}
	m.G0 = d + 16
	return w
c:
	return 0
a:
	bp = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto q
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto c
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if av == c {
		goto r
	}
	Fn58989(m, 34131, 518332, 10191)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if F != 0 {
		goto i
	}
	ax = 0
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if ay&1 == ax {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+8))
	if K == 0 {
		goto s
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	if L != 0 {
		N = L
		goto t
	}
s:
	az = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	N = aA
t:
	Fn52877(m, N, 1, 1836, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = 165
	goto h
i:
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if 1 < u(aC) {
		goto u
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4)))
	*I(p.Add(a, v(u(c))+428)) = aD + 1
u:
	O = *I(p.Add(a, v(u(l0))+8))
	if O == 0 {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	if x == 0 {
		goto j
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 2048, 8)))
	*J(p.Add(a, v(u(x))+2048)) = bu + 1
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	if P != 0 {
		h = g
		R = P
		goto v
	}
	aE = Fn58099(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+504))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 52, 4)))
	h = Q
	R = aG
v:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 36, 1))) = b(l)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 49, 1))))
	if aH&128 != 0 {
		n = l
		goto e
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 412, 1))))
	if aI != 0 {
		n = l
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 264, 4)))
	if T != 0 {
		y = T
		goto w
	}
	aK = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	if V == 0 {
		goto x
	}
	y = V
w:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 5848, 4)))
	if aL != 0 {
		n = l
		goto e
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 6048, 1))))
	if aM != 0 {
		n = l
		goto e
	}
x:
	n = 0
e:
	if n != 0 {
		goto b
	}
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18426996, 4)))
	if aO == aN {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 240, 4)))
	if W == 0 {
		goto y
	}
	*I(p.Add(a, v(u(z))+240)) = W + -1
b:
	a3 = *I(p.Add(a, v(u(l0))+504))
	o = Fn58100(m, l1, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+504))
	t = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 49, 1))))
	if a5&128 != 0 {
		q = t
		goto f
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 412, 1))))
	if a6 != 0 {
		q = t
		goto f
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 264, 4)))
	if ab != 0 {
		C = ab
		goto z
	}
	a8 = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(a8+384)), 0, 4)))
	if ac == 0 {
		goto A
	}
	C = ac
z:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 5848, 4)))
	if a9 != 0 {
		q = t
		goto f
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 6048, 1))))
	if ba != 0 {
		q = t
		goto f
	}
A:
	q = 0
f:
	if q != 0 {
		f = o
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 239, 1))))
	if bb != 1 {
		f = o
		goto d
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 240, 4)))
	if bc != 0 {
		f = o
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 264, 4)))
	if ad == 0 {
		goto B
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 6321, 1))))
	if bd != 0 {
		f = o
		goto d
	}
B:
	D = 0
	*B(p.Add(a, v(u(r))+239)) = b(D)
	*I(p.Add(a, v(u(r))+240)) = D
	be = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, D, i(18426988), 4))), base.Ui32(i(1))))
	f = o
d:
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18404832, 4)))
	ae = bg + 1
	*I(p.Add(a, k[43])) = ae
	if ae&31 != 0 {
		goto k
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bh&1 != 0 {
		goto k
	}
	Fn58504(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
k:
	bj = *I(p.Add(a, v(u(l0))+504))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 48, 1))))
	bm = *I(p.Add(a, v(u(l0))+508))
	bn = Fn52799(m, f, bl, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	w = bn
	goto h
y:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 264, 4)))
	if X == 0 {
		goto l
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 6321, 1))))
	if aP == 0 {
		goto l
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18459620, 4)))
	bv = Fn7923(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aR, i(18426988), 4)))))
	aT = *I(p.Add(a, k[44]))
	if aS < aT {
		goto b
	}
C:
	bw = Fn7923(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	if base.I64_extend_i32_u(Y)*1000000 < bw-bv {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 2000000
	aV = m.G0
	e = aV - 16
	m.G0 = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	if E < 1 {
		goto m
	}
	af = base.I64_div_u_s(E, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = af
	bx = af*3294967296 + E
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(bx)
	aW = m.G1
D:
	aX = Fn9094(m, e, e)
	a = m.M
	if aX != -1 {
		goto m
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aW+28)), 0, 4)))
	if aY == 27 {
		goto D
	}
m:
	m.G0 = e + 16
	aZ = 0
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aZ, i(18426988), 4)))))
	a1 = *I(p.Add(a, k[44]))
	if a1 <= a0 {
		goto C
	}
	goto b
l:
	Z = Fn58481(m, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if Z != 10 {
		f = Z
		goto d
	}
	goto b
q:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, w, ap, N, aq, n, ar, x, y, O, P, as, Q, R, S i
	var T, V, z, at, au, o, W, g, c, h, X, av, q, aw, Y, Z i
	var j, l, ax, A, ay, aa, e, az, d, f, aA, aB, aC, aD, aE, aF i
	var aG, ab, aH, aI, aJ, B, C, D, aK, aL, ac, aM, aN, E, F, G i
	var ad, ae, aO, af, ag, aP, H, J, aQ, aR, aS, ah, ai, K, r, aT i
	var aU, aV, aW, aX, aY, aZ, aj, ak, al, L, s, a0, a1, a2, a3, a4 i
	var a5, a6, am, a7, a8, an, a9, ba, bb, bc, t i
	_, _, _, _, _ = aF, aI, aY, a5, ba
	ao = m.G0
	b = ao - 320
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 4))) = l2
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l1+50800016) {
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ap+l1&3<<2)), 256, 4)))
	Fn53366(m, N, 5411)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = N
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = l1
	W = o + 4
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if c == g {
		e = g
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+316)), 0, 4)))
	X = base.I32_popcnt(c)
	if 1 < u(X) {
		goto i
	}
	q = (c + -1) & h
d:
	aw = *I(p.Add(a, u(W)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aw+q<<2)), 0, 4)))
	if Y == 0 {
		e = g
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == 0 {
		e = g
		goto b
	}
	j = Z
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if h == l {
		goto k
	}
	if 1 < u(X) {
		goto l
	}
	A = l & (c + -1)
e:
	if A != q {
		e = g
		goto b
	}
m:
	aa = *I(p.Add(a, u(j)))
	if aa != 0 {
		j = aa
		goto j
	}
	e = g
b:
	if e != 0 {
		goto n
	}
	d = o
	f = 0
f:
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(88), 4))), u(aA))
	aB = base.AtomicLoad32_8u(m, d, i(116))
	if aB != 1 {
		goto o
	}
	aC = 0
	base.AtomicStore32_8(m, d, i(116), aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	Fn57688(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = aG + 1
o:
	if f != 0 {
		goto p
	}
	ab = Fn53089(m, b+156, 1, 12124, b+312)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 11150416
	aI = Fn59015(m, ab)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = 44
c:
	m.G0 = b + 320
	return t
g:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if n != 0 {
		goto q
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = ar + l1&63<<2
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn53366(m, z, 5411)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if l1 != 0 {
		o = z
		goto h
	}
	au = *I(p.Add(a, k[46]))
	d = z
	f = au
	goto f
a:
	return 0
q:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	y = *I(p.Add(a, u(n)))
	if x != y {
		goto s
	}
	Q = 0
t:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = 2
	if Q != 0 {
		goto u
	}
	T = R + l1&63<<(uint(S)%32)
v:
	V = T
	goto r
s:
	O = Fn9494(m, y, l1, (x-y)>>2)
	a = m.M
	if O != 0 {
		goto w
	}
	P = x
x:
	as = *I(p.Add(a, v(u(n))+4))
	Q = base.B2i32(P != as)
	goto t
w:
	P = O
	goto x
u:
	T = R + l1&3<<(uint(S)%32) + 256
	goto v
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	d = o
	f = az
	goto f
i:
	if u(h) < u(c) {
		q = h
		goto d
	}
	av = base.I32_rem_u_s(h, c)
	q = av
	goto d
k:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if ay != h {
		goto m
	}
	e = j
	goto b
l:
	if u(l) < u(c) {
		A = l
		goto e
	}
	ax = base.I32_rem_u_s(l, c)
	A = ax
	goto e
p:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B == C {
		E = B
		F = C
		goto y
	}
	D = B
z:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn53366(m, aK, 1666)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = D + 4
	if ac != C {
		D = ac
		goto z
	}
	aM = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, u(l0)))
	E = aN
	F = aM
y:
	if E == F {
		goto A
	}
	G = E
B:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = l3
	ae = Fn53398(m, ad+24, b+316)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ae == 0 {
		goto C
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	if af != 0 {
		goto D
	}
C:
	ag = G + 4
	if ag != F {
		G = ag
		goto B
	}
A:
	aP = Fn9478(m, l3)
	a = m.M
	H = aP + 1
	J = Fn9055(m, H)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if H == 0 {
		goto E
	}
	base.MemoryCopy(m, J, l3, H)
E:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Fn53369(m, d, f, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+16)) = J
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(l0))+4))
	if ah == ai {
		goto F
	}
	K = ah
G:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(88), 4))), u(aT))
	aU = base.AtomicLoad32_8u(m, r, i(116))
	if aU != 1 {
		goto H
	}
	aV = 0
	base.AtomicStore32_8(m, r, i(116), aV)
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 4)))
	Fn57688(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = aZ + 1
H:
	aj = K + 4
	if aj != ai {
		K = aj
		goto G
	}
F:
	Fn9058(m, aR)
	a = m.M
	t = 10
	goto c
D:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+4))
	if ak == al {
		goto I
	}
	L = ak
J:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a0 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(88), 4))), u(a0))
	a1 = base.AtomicLoad32_8u(m, s, i(116))
	if a1 != 1 {
		goto K
	}
	a2 = 0
	base.AtomicStore32_8(m, s, i(116), a2)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 4)))
	Fn57688(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = a6 + 1
K:
	am = L + 4
	if am != al {
		L = am
		goto J
	}
I:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if a7 == a8 {
		goto L
	}
	an = Fn53089(m, b+4, 1, 12125, b+308)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = 11150416
	ba = Fn59015(m, an)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = 42
	goto c
L:
	if ad == d {
		t = 10
		goto c
	}
	Fn58989(m, 443188, 512239, 5448)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, c, N, O, P, Q, e, R, T, U, V, W, X, Y, Z, aa i
	var ab, d, ac, t, w, f, ad, n, x, g, y, ae, af, z, ag, ah i
	var ai, o, A, q, k, aj, C, D, l, r, E, ak, al, s, am, an i
	var F, ao, ap, aq, G, ar, as, at, au, K, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS j
	_, _ = ad, aj
	L = m.G0
	c = L - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l0
	N = Fn57620(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if P&1 != 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = Fn9646(m, c+64, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn54129(m, e, 0, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Z {
		goto g
	}
	aa = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
g:
	if T == 0 {
		goto b
	}
	d = Fn9646(m, c+44, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ad = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	n = f
i:
	if n == 0 {
		o = f
		A = w
		q = t
		goto j
	}
	if f < 0 {
		goto k
	}
	x = d
l:
	g = x
	y = n
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ae != 92 {
		goto n
	}
	af = 47
	*B(p.Add(a, u(g))) = b(af)
n:
	z = y + -1
	if z != 0 {
		g = g + 1
		y = z
		goto m
	}
	ag = i(*B(p.Add(a, v(u(d))+11)))
	ah = *I(p.Add(a, v(u(d))+4))
	ai = *I(p.Add(a, u(d)))
	o = ag
	A = ah
	q = ai
j:
	k = base.I32_extend8_s(o)
	aj = base.B2i32(k < 0)
	if k < 0 {
		goto o
	}
	C = d
p:
	if k < 0 {
		goto q
	}
	D = o
r:
	l = D + 1
s:
	if l == 1 {
		goto d
	}
	r = l + -1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+l+-2)), 0, 1))))
	if E == 92 {
		goto t
	}
	if E != 47 {
		l = r
		goto s
	}
t:
	if r == 0 {
		goto d
	}
	Fn7968(m, d, r, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
u:
	F = 0
	*B(p.Add(a, v(u(c))+43)) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = F
	*J(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+20)) = c + 24
	*I(p.Add(a, v(u(c))+16)) = c + 60
	*I(p.Add(a, v(u(c))+12)) = c + 56
	*I(p.Add(a, v(u(c))+8)) = c + 43
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 11150960
	*I(p.Add(a, v(u(c))+72)) = 23058
	*I(p.Add(a, v(u(c))+64)) = c + 8
	Fn57608(m, d, 0, c+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto v
	}
	au = *I(p.Add(a, v(u(c))+76))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if K == 0 {
		goto w
	}
	av = *I(p.Add(a, v(u(c))+64))
	m.T0[K].(func(*base.Module, i))(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto x
	}
w:
	ay = i(*B(p.Add(a, v(u(c))+43)))
	if ay != 1 {
		goto y
	}
	az = *I(p.Add(a, v(u(c))+56))
	Fn53421(m, c+24, az, 0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
y:
	aJ = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aJ {
		goto z
	}
	aK = *I(p.Add(a, v(u(c))+24))
	aL = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
z:
	aM = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aM {
		goto b
	}
	aN = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
b:
	m.G0 = c + 80
	return
a:
	return
f:
	V = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto A
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
h:
	n = w
	goto i
k:
	x = t
	goto l
o:
	C = q
	goto p
q:
	D = A
	goto r
e:
	aF = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aG {
		goto B
	}
	aH = *I(p.Add(a, u(d)))
	aI = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
d:
	if -1 < k {
		goto C
	}
	*I(p.Add(a, v(u(d))+4)) = 2
	s = q
D:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(am)
	an = 12078
	*H(p.Add(a, u(s))) = h(an)
	goto u
C:
	al = 2
	*B(p.Add(a, v(u(d))+11)) = b(al)
	s = d
	goto D
c:
	aB = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aC {
		goto E
	}
	aD = *I(p.Add(a, v(u(c))+24))
	aE = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto e
v:
	ap = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if G == 0 {
		goto F
	}
	ar = *I(p.Add(a, v(u(c))+64))
	m.T0[G].(func(*base.Module, i))(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto G
	}
F:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto c
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, K, e, o, L, N, f, O, t, P, Q, d, R, S, T i
	var g, w, x, y, U, V, W, X, Y, Z, q, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, z, A, r, aB, C, aC, aD, D, aE, aF i
	var aG, h, aH, l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, n, aV, E, aW, aX, F, G, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, s i
	var a9, ba, bb j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, S, U, W, aj, al, as, au, aw, az, aI, aL, aN, aQ, aT, aW
	_, _, _, _, _ = aY, a1, a3, a5, a7
	J = m.G0
	c = J - 176
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if K == 0 {
		goto i
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(o)
	*I(p.Add(a, v(u(c))+164)) = e
	*B(p.Add(a, v(u(c))+160)) = b(o)
	*I(p.Add(a, v(u(c))+156)) = 11152092
	*I(p.Add(a, v(u(c))+168)) = l0 + 8
	if l1 == o {
		goto d
	}
	L = Fn59033(m, c+156)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	f = Fn52838(m, c+4, 1, 11896)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	t = f + 4
	P = Fn9639(m, t, 1519791, 34)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = Fn59032(m, t, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn9639(m, d, 1546603, 11)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 24
	x = 65280
	y = 8
	U = Fn8119(m, d, g<<(uint(w)%32)|g&x<<(uint(y)%32)|(i(u(g)>>(uint(y)%32))&x|i(u(g)>>(uint(w)%32))))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn9639(m, d, 1548575, 9)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(c))+168))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	q = *I(p.Add(a, v(u(c))+164))
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, q+4, 12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, k[47]))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, q+24, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *I(p.Add(a, k[47]))
	ah = m.T0[ag].(func(*base.Module, i, i) i)(m, q+34, Z&131071+-34)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn8119(m, d, ae^ab^ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn9639(m, d, 1546905, 9)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(c))+164))
	ao = *I(p.Add(a, v(u(c))+168))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = Fn59035(m, c, an, ap&131071, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn8119(m, d, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = Fn9639(m, d, 1544421, 8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = Fn8119(m, d, -559038737)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	a7 = Fn59015(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	s = 0
f:
	m.G0 = c + 176
	return s
g:
	if 3 <= u(r+-17853) {
		goto j
	}
	D = 1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aF = Fn57758(m, l0+64, aE, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		s = D
		goto f
	}
	h = Fn52838(m, c+4, 1, 11897)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	l = h + 4
	aI = Fn9639(m, l, 1526549, 27)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = *I(p.Add(a, u(l0)))
	aL = Fn8119(m, l, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	aN = Fn9639(m, l, 1526007, 6)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, v(u(l0))+4))
	aQ = Fn8119(m, l, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	a5 = Fn59015(m, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto e
i:
	Fn58989(m, 1089053, 513838, 3481)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 2))))
	A = 8
	r = (z<<(uint(A)%32) | i(u(z)>>(uint(A)%32))) & 65535
	if 29 < u(r) {
		goto g
	}
	if i(1)<<(uint(r)%32)&1040718633 == 0 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l0))+8))
	C = aB & 131071
	if C == 0 {
		goto k
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	base.MemoryCopy(m, aC, e, C)
k:
	s = 1
	goto f
a:
	return 0
b:
	ay = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn59015(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
j:
	n = Fn52838(m, c+4, 1, 11898)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150416
	E = n + 4
	aW = Fn9639(m, E, 1522022, 29)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto h
	}
	F = i(*H(p.Add(a, v(u(e))+24)))
	G = 8
	aY = Fn8115(m, E, (F<<(uint(G)%32)|i(u(F)>>(uint(G)%32)))&65535)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	a3 = Fn59015(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
c:
	aS = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = Fn59015(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
h:
	a0 = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn59015(m, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
}
func Fn54124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, y, d, e, f, z, A, C, g, D, E, h, F, G i
	var H, K, L, l, N, O, n, P, Q, R, T, U, V, o, q, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, s i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var t, aQ, aR, aS, aT, aU j
	_, _ = H, R
	w = m.G0
	c = w - 80
	m.G0 = c
	Fn54118(m, l0, 1, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if d < 0 {
		goto e
	}
	e = d
f:
	if e == 0 {
		goto d
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = f
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+48)) = t
	Fn54233(m, l3, 1, c+64, c+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if A != 1 {
		goto g
	}
	C = 0
	g = *I(p.Add(a, k[9]))
	D = *I(p.Add(a, v(u(c))+64))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if E < C {
		goto h
	}
	h = c + 64
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, g, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	l = *I(p.Add(a, k[9]))
	N = *I(p.Add(a, v(u(c))+48))
	O = i(*S(p.Add(a, v(u(c))+59)))
	if O < L {
		goto j
	}
	n = c + 48
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, l, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = i(*S(p.Add(a, v(u(l3))+11)))
	if -1 < U {
		goto l
	}
	V = *I(p.Add(a, u(l3)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(l3))+4)) = o
m:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if W < 0 {
		goto n
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = X
	aQ = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+32)) = aQ
o:
	ab = i(*S(p.Add(a, v(u(c))+59)))
	if ab < 0 {
		goto p
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ac
	aR = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = aR
q:
	*I(p.Add(a, v(u(c))+12)) = 9916788
	*I(p.Add(a, v(u(c))+8)) = 18161
	Fn54236(m, c+32, c+16, c, 0, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto r
	}
	aA = *I(p.Add(a, v(u(c))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if s == 0 {
		goto s
	}
	aB = *I(p.Add(a, u(c)))
	m.T0[s].(func(*base.Module, i))(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto t
	}
s:
	aE = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, v(u(c))+16))
	aG = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
u:
	aH = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aH {
		goto v
	}
	aI = *I(p.Add(a, v(u(c))+32))
	aJ = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
v:
	aK = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aK {
		goto w
	}
	aL = *I(p.Add(a, v(u(c))+48))
	aM = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
w:
	aN = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < aN {
		goto d
	}
	aO = *I(p.Add(a, v(u(c))+64))
	aP = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
d:
	m.G0 = c + 80
	return
b:
	return
e:
	e = y
	goto f
a:
	at = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < au {
		goto x
	}
	av = *I(p.Add(a, v(u(c))+48))
	aw = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, av, aw&2147483647)
	a = m.M
x:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < ax {
		goto y
	}
	ay = *I(p.Add(a, v(u(c))+64))
	az = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, ay, az&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto b
h:
	h = D
	goto i
j:
	n = N
	goto k
l:
	q = 0
	*B(p.Add(a, v(u(l3))+11)) = b(q)
	*B(p.Add(a, u(l3))) = b(q)
	goto m
n:
	Y = *I(p.Add(a, v(u(c))+64))
	Z = *I(p.Add(a, v(u(c))+68))
	Fn7948(m, c+32, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
c:
	ap = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aq {
		goto z
	}
	ar = *I(p.Add(a, v(u(c))+32))
	as = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ar, as&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
p:
	ad = *I(p.Add(a, v(u(c))+48))
	ae = *I(p.Add(a, v(u(c))+52))
	Fn7948(m, c+16, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	goto q
r:
	ah = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if r == 0 {
		goto A
	}
	aj = *I(p.Add(a, u(c)))
	m.T0[r].(func(*base.Module, i))(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto B
	}
A:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < am {
		goto C
	}
	an = *I(p.Add(a, v(u(c))+16))
	ao = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, an, ao&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto c
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, Q, R, o, T, f, U, V, W, X, q, Y, Z, r, aa i
	var ab, c, ac, s, h, k, t, ad, ae, w, af, ag, l, ah, ai, aj i
	var x, ak, al, am, an, ao, y, ap, aq, n, ar, d, as, at, au, av i
	var aw, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var z, g, aL, aM, aN, aO, A, aP, aQ, aR, aS, aT, C, aU, aV, aW i
	var aX, D, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, E i
	var F, bb, G, H, J, K, bc, bd, be, bf, bg, bh, bi, bj, L, N i
	var O, bk, bl, bm, bn, bo, bp, bq i
	var br, bs j
	_ = aD
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = Fn52863(m, b+28, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = Q
	o = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if T != 0 {
		goto d
	}
	f = 256
e:
	if l0 == 0 {
		g = f
		goto b
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 50, 1))))
	if U&2 == 0 {
		g = f
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-148)), 0, 4)))
	q = l0 + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 112, 4)))
	r = m.T0[Z].(func(*base.Module, i) i)(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	c = ab
f:
	ac = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = h + 32
	if h != 0 {
		goto g
	}
	t = ac
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-48)), 0, 4)))
	w = t + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	l = m.T0[ag].(func(*base.Module, i) i)(m, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aj < 0 {
		goto i
	}
	x = l
j:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, s, x, V)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if c == ao {
		goto l
	}
	y = c + 4
m:
	c = y
	goto f
a:
	return
d:
	f = o
	goto e
b:
	aL = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 152, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l4)))
	if u(A) < 6 {
		goto n
	}
	if 1 < u(A+-12) {
		C = o
		goto o
	}
n:
	aP = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 308, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	C = aT
o:
	aU = *I(p.Add(a, u(l2)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 108, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aW
	D = 0
	aY = *I(p.Add(a, u(l2)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 168, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 15 {
		F = D
		goto p
	}
	a2 = *I(p.Add(a, u(l2)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 380, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = a6 - a4
	a7 = *I(p.Add(a, u(l2)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 380, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 2 {
		goto q
	}
	E = 0
r:
	F = E
p:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 4)))
	if bb != 0 {
		goto s
	}
	J = D
	K = 0
t:
	bc = *I(p.Add(a, u(l2)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 376, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		L = 0
		goto u
	}
	bg = *I(p.Add(a, u(l2)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 164, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = bi
	L = 16384
u:
	if aN != 0 {
		goto v
	}
	N = 0
w:
	if J != 0 {
		goto x
	}
	O = 0
y:
	bk = *I(p.Add(a, u(l2)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 168, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	bp = Fn54297(m, N|g|F|O|bm|bo, C)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bp
	m.G0 = b + 32
	return
k:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 276, 4)))
	n = m.T0[aq].(func(*base.Module, i) i)(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	d = Fn11138(m, b+16, 418937)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	av = m.T0[au].(func(*base.Module, i, i) i)(m, n, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto z
	}
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aA {
		goto A
	}
	aB = *I(p.Add(a, u(d)))
	Fn9058(m, aB)
	a = m.M
A:
	if av == 0 {
		g = f
		goto b
	}
	e = Fn11138(m, b+16, 418937)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn46402(m, n, e, b+15)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto B
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aI {
		goto C
	}
	aJ = *I(p.Add(a, u(e)))
	Fn9058(m, aJ)
	a = m.M
C:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if aK != 0 {
		goto D
	}
	z = 256
E:
	g = z
	goto b
g:
	t = k
	goto h
i:
	x = ai
	goto j
l:
	y = c
	goto m
z:
	ax = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ay {
		goto F
	}
	az = *I(p.Add(a, u(d)))
	Fn9058(m, az)
	a = m.M
F:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
B:
	aF = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aG {
		goto G
	}
	aH = *I(p.Add(a, u(e)))
	Fn9058(m, aH)
	a = m.M
G:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
D:
	z = 0
	goto E
q:
	E = 4096
	goto r
s:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 1))))
	if G != 0 {
		goto H
	}
	H = 8192
I:
	J = G ^ 1
	K = H
	goto t
H:
	H = 0
	goto I
v:
	N = 1024
	goto w
x:
	O = L | K
	goto y
}
func Fn54171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, c, aZ, a0, U, a1, a2, D, a3, V, W, d, E, b, X, a4 i
	var a5, Y, a6, a7, F, a8, a9, ba, e, Z, aa, G, g, H, n, ab i
	var ac, ad, ae, s, t, af, ag, bb, ah, ai, J, h, K, o, aj, ak i
	var al, am, w, x, an, ao, bc, ap, aq, L, l, N, q, ar, as, at i
	var au, y, z, av, aw, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, O, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, P, bQ, bR i
	var bS, r, bT, bU, bV, ax, bW, bX, bY, A, bZ, b0, b1, b2, b3, b4 i
	var b5, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, Q, b6, aK i
	var b7, b8, b9, f, ca, cb, cc, cd, ce, cf, R, cg, ch, aL, aM, aN i
	var aO, ci, cj, ck, cl, aP, cm, cn, co, cp, aQ, cq, aR, cr, cs, ct i
	var cu, cv, cw, cx, aS, cy, cz, T, cA, cB, cC, aT, cD, aU, cE, aV i
	var C, cF, aW, aX i
	var cG, cH j
	_, _, _ = br, ch, cF
	aY = m.G0
	c = aY - 32
	m.G0 = c
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+-148)), 0, 4)))
	U = l0 + a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 112, 4)))
	D = m.T0[a2].(func(*base.Module, i) i)(m, U)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if V == W {
		goto h
	}
	d = V
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = E + 32
	if E != 0 {
		goto j
	}
	X = 0
k:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+-48)), 0, 4)))
	Y = X + a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	F = m.T0[a7].(func(*base.Module, i) i)(m, Y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if ba < 0 {
		goto l
	}
	e = F
m:
	Z = 964703
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aa != 0 {
		goto n
	}
	af = Z
	ag = 0
o:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if ag-bb == 0 {
		goto c
	}
	ah = 964560
	ai = i(*B(p.Add(a, u(e))))
	if ai != 0 {
		goto p
	}
	an = ah
	ao = 0
q:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if ao-bc == 0 {
		goto c
	}
	ap = 810724
	aq = i(*B(p.Add(a, u(e))))
	if aq != 0 {
		goto r
	}
	av = ap
	aw = 0
s:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aw-bd == 0 {
		goto c
	}
	be = Fn54099(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto c
	}
	bg = Fn54100(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn54099(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto t
	}
	bk = Fn54101(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = -1
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 276, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto g
	}
	O = Fn11138(m, c+16, 124234)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto g
	}
	br = Fn46405(m, bo, O, c+28)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto u
	}
	bx = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bx {
		goto v
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, by)
	a = m.M
v:
	bz = *I(p.Add(a, u(b)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 44, 4)))
	cH = m.T0[bA].(func(*base.Module, i) j)(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn52007(m, base.I32_wrap_i64(cH), 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, u(b)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 60, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, u(b)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 84, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn52890(m, c+16, c+12, c+8, bG, bC, bK)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, u(b)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 60, 4)))
	P = m.T0[bP].(func(*base.Module, i) i)(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, u(b)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 104, 4)))
	r = m.T0[bS].(func(*base.Module, i) i)(m, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, u(b)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 332, 4)))
	ax = m.T0[bV].(func(*base.Module, i) i)(m, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, u(b)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 128, 4)))
	A = m.T0[bY].(func(*base.Module, i) i)(m, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, u(b)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 84, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	switch P + -16 {
	case 0, 8, 9, 10, 11, 12, 13, 14:
		goto w
	case 1:
		goto x
	default:
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	}
	b8 = Fn16348(m, P)
	a = m.M
	b9 = Fn11093(m, b8, r)
	a = m.M
	f = b9
b:
	ca = *I(p.Add(a, u(b)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 60, 4)))
	cc = m.T0[cb].(func(*base.Module, i) i)(m, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 16 {
		aN = f
		aO = 0
		goto B
	}
	ce = *I(p.Add(a, u(b)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 104, 4)))
	R = m.T0[cf].(func(*base.Module, i) i)(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = base.B2i32(255 < u(R))
	if 255 < u(R) {
		goto C
	}
	aL = 0
D:
	if 255 < u(R) {
		goto E
	}
	aM = -1
F:
	aN = aM + f
	aO = aL
B:
	ci = *I(p.Add(a, u(b)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 68, 4)))
	ck = m.T0[cj].(func(*base.Module, i) i)(m, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto G
	}
	aP = 256
H:
	cm = *I(p.Add(a, u(b)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 60, 4)))
	co = m.T0[cn].(func(*base.Module, i) i)(m, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aQ = co + -1
	if 30 < u(aQ) {
		aR = 3
		goto I
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aQ<<2)), 9975628, 4)))
	aR = cq
I:
	cr = *I(p.Add(a, v(u(c))+16))
	cs = *I(p.Add(a, v(u(c))+12))
	ct = *I(p.Add(a, v(u(c))+8))
	cu = Fn54297(m, aP|aO|aR|cr|cs, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, u(b)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+-48)), 0, 4)))
	aS = b + cx
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 20, 4)))
	T = m.T0[cz].(func(*base.Module, i) i)(m, aS)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if cC < 0 {
		goto J
	}
	aT = T
K:
	cD = *I(p.Add(a, v(u(c))+28))
	aU = 255
	Fn59046(m, l1, l2, aT, bM, cu, aN, 0, cD, bg&aU, bk&aU)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
c:
	aV = d + 4
	C = *I(p.Add(a, v(u(D))+4))
	cF = base.B2i32(d == C)
	if d == C {
		goto L
	}
	aW = aV
M:
	if d == C {
		goto N
	}
	aX = aV
O:
	if aX != W {
		d = aW
		goto i
	}
h:
	m.G0 = c + 32
	return
a:
	return
j:
	X = b
	goto k
l:
	e = a9
	goto m
n:
	G = e + 1
	g = Z
	H = 8
	n = aa
P:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n&255 != ab {
		s = g
		t = n
		goto d
	}
	if ab == 0 {
		s = g
		t = n
		goto d
	}
	if H == 0 {
		s = g
		t = n
		goto d
	}
	ac = 1
	ad = g + ac
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ae != 0 {
		G = G + ac
		g = ad
		H = H + -1
		n = ae
		goto P
	}
	s = ad
	t = 0
d:
	af = s
	ag = t & 255
	goto o
p:
	J = e + 1
	h = ah
	K = 8
	o = ai
Q:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o&255 != aj {
		w = h
		x = o
		goto e
	}
	if aj == 0 {
		w = h
		x = o
		goto e
	}
	if K == 0 {
		w = h
		x = o
		goto e
	}
	ak = 1
	al = h + ak
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if am != 0 {
		J = J + ak
		h = al
		K = K + -1
		o = am
		goto Q
	}
	w = al
	x = 0
e:
	an = w
	ao = x & 255
	goto q
r:
	L = e + 1
	l = ap
	N = 10
	q = aq
R:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if q&255 != ar {
		y = l
		z = q
		goto f
	}
	if ar == 0 {
		y = l
		z = q
		goto f
	}
	if N == 0 {
		y = l
		z = q
		goto f
	}
	as = 1
	at = l + as
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if au != 0 {
		L = L + as
		l = at
		N = N + -1
		q = au
		goto R
	}
	y = at
	z = 0
f:
	av = y
	aw = z & 255
	goto s
t:
	Fn58989(m, 1427732, 517148, 3454)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bt = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bu {
		goto S
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, bv)
	a = m.M
S:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
g:
	goto a
y:
	aC = 0
	aD = r - base.B2i32(A != aC) - base.B2i32(r != aC)&(b2^1)
	aE = 65
	if u(aD) < u(aE) {
		goto T
	}
	aF = aE
U:
	aG = aF - A
	aH = 9
	aI = base.I32_div_s(aG, aH)
	aJ = -9
	Q = 2
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u((aI*aJ+aG)<<(uint(Q)%32)+i(k[48]))), 0, 4)))
	aK = base.I32_div_s(A, aH)
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u((aK*aJ+A)<<(uint(Q)%32)+i(k[48]))), 0, 4)))
	f = b6 + (aI+aK)<<(uint(Q)%32) + b7
	goto b
x:
	f = i(u(r+7) >> 3)
	goto b
A:
	az = 8
	aA = base.I32_div_s(ax+7, az)
	if 4 < u(aA) {
		goto V
	}
	aB = aA
W:
	f = aB
	goto b
z:
	if ax < 256 {
		goto X
	}
	ay = 2
Y:
	f = ay
	goto b
w:
	b4 = Fn16348(m, P)
	a = m.M
	b5 = Fn11093(m, b4, r)
	a = m.M
	f = b5
	goto b
X:
	ay = 1
	goto Y
V:
	aB = az
	goto W
T:
	aF = aD
	goto U
C:
	aL = 4096
	goto D
E:
	aM = -2
	goto F
G:
	aP = 0
	goto H
J:
	aT = cB
	goto K
L:
	aW = d
	goto M
N:
	aX = C
	goto O
}
func Fn54177(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var H, c, K, s, L, N, t, O, P, Q, R, k, T, U, w, V i
	var W, l, X, Y, Z, x, aa, ab, n, y, ac, z, ad, ae, o, af i
	var ag, ah, A, ai, aj, ak, al, f, am, an, ao, ap, aq, ar, as, at i
	var au, av, C, aw, ax, ay, az, aA, aB, aC, aD, e, D, q, aE, aF i
	var E, r, aG, aH, g, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, F, aR i
	var G, aS, aT, aU, aV, d i
	var aW, h, aX, aY, aZ, a0, a1 j
	_, _, _ = an, aJ, aU
	H = m.G0
	c = H - 80
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 200, 1))))
	if K == 0 {
		goto g
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = s
	*B(p.Add(a, v(u(c))+75)) = b(s)
	L = Fn46977(m, l0, l1, c+76)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(c))+76))
	if t == 0 {
		goto c
	}
	O = Fn54175(m, t, c+75)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	Q = i(*B(p.Add(a, v(u(c))+75)))
	if Q&1 != 0 {
		goto h
	}
c:
	*J(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, u(c))) = 1526624
	Fn52178(m, 1815, 0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 80
	return d
i:
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < au {
		goto j
	}
	av = *I(p.Add(a, u(f)))
	Fn9058(m, av)
	a = m.M
j:
	C = *I(p.Add(a, v(u(c))+76))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 64, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(c))+76))
	aB = Fn54178(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*B(p.Add(a, v(u(l2))+200)))
	if aD != 1 {
		goto d
	}
	h = *J(p.Add(a, v(u(l2))+192))
	if h == 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(e) < 32769 {
		goto k
	}
	D = 4194304
l:
	if u(e) < 16385 {
		goto m
	}
	q = D
n:
	aE = base.I32_rem_u_s(q, e)
	aF = base.I32_div_u_s(q-aE, e&131071)
	E = aF << 2
	r = E * e
	if 4294967296 < v(h) {
		goto o
	}
	if v(base.I64_extend_i32_u(r)) <= v(h) {
		goto p
	}
o:
	*J(p.Add(a, v(u(c))+40)) = 4096
	*I(p.Add(a, v(u(c))+32)) = i(u(r) >> 20)
	Fn52178(m, 4025, 0, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = 1
	goto b
q:
	Fn58989(m, 206917, 517148, 4203)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 424903, 517148, 4187)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = *I(p.Add(a, v(u(c))+76))
	if k == 0 {
		goto q
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-48)), 0, 4)))
	w = k + U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	l = m.T0[W].(func(*base.Module, i) i)(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if Z < 0 {
		goto r
	}
	x = l
s:
	aa = Fn54125(m, x, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+76))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aa == 0 {
		goto t
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	z = n + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	o = m.T0[ae].(func(*base.Module, i) i)(m, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	*I(p.Add(a, v(u(c))+16)) = 1526314
	if ah < 0 {
		goto u
	}
	A = o
v:
	*I(p.Add(a, v(u(c))+20)) = A
	Fn52178(m, 1815, 0, c+16)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		d = 1
		goto b
	}
a:
	return 0
r:
	x = Y
	goto s
t:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 76, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	f = Fn11138(m, c+56, 459957)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	an = Fn46405(m, ak, f, c+68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto w
	}
	goto i
u:
	A = ag
	goto v
w:
	ap = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aq {
		goto x
	}
	ar = *I(p.Add(a, u(f)))
	Fn9058(m, ar)
	a = m.M
x:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
d:
	aQ = *I(p.Add(a, v(u(c))+76))
	F = Fn46989(m, l0, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aB|F != 0 {
		d = F
		goto b
	}
	G = 0
	aS = i(*B(p.Add(a, v(u(l2))+200)))
	if aS != 1 {
		d = G
		goto b
	}
	aT = *I(p.Add(a, v(u(c))+68))
	a1 = *J(p.Add(a, v(u(l2))+192))
	aU = Fn53510(m, aT, a1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = G
	goto b
e:
	g = Fn11138(m, c+56, 11153776)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aZ = *J(p.Add(a, v(u(l2))+192))
	aJ = Fn27204(m, ay, g, aZ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto y
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aO {
		goto d
	}
	aP = *I(p.Add(a, u(g)))
	Fn9058(m, aP)
	a = m.M
	goto d
k:
	D = 2097152
	goto l
m:
	q = 1048576
	goto n
p:
	aX = base.I64_div_u_s(h, base.I64_extend_i32_u(e))
	aY = base.I64_rem_u_s(aX, base.I64_extend_i32_u(E))
	if aY == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+48)) = i(u(r) >> 20)
	Fn52178(m, 4023, 0, c+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = 1
	goto b
y:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aM {
		goto z
	}
	aN = *I(p.Add(a, u(g)))
	Fn9058(m, aN)
	a = m.M
z:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, Y, b, x, y, z, c, d, e, Z, n, aa, o, f, A, C i
	var g, q, r, D, E, F, G, H, h, ab, ac, ad, K, L, N, O i
	var s, ae, af, P, Q, R, S, ag, t, ah, ai, aj, ak, w, al, am i
	var an, T, ao, ap, aq, ar, as, l, U, V, W, at, au, av, aw, ax i
	var ay, az, aA, aB i
	var aC j
	X = 0
	Y = m.G0
	b = Y - 48
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = X - x
	z = y & l2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 34, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y&l1)), 4, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))))
	n = 8
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	o = Z<<(uint(n)%32) | aa
	f = *I(p.Add(a, v(u(l1))+6))
	A = 24
	C = 65280
	g = f<<(uint(A)%32) | f&C<<(uint(n)%32) | (i(u(f)>>(uint(n)%32))&C | i(u(f)>>(uint(A)%32)))
	if g == -1 {
		goto c
	}
	if u(o) <= 37 {
		goto d
	}
c:
	q = x + -1
	r = l1 + 6
	if u(q&r) <= 37 {
		goto e
	}
	D = 24
	E = 65280
	F = 8
	G = e<<(uint(D)%32) | e&E<<(uint(F)%32) | (i(u(e)>>(uint(F)%32))&E | i(u(e)>>(uint(D)%32)))
	H = q & l1
	if 37 < u(H) {
		goto f
	}
	if G != -1 {
		goto g
	}
f:
	h = q & l2
	if u(h) <= 37 {
		goto h
	}
	Fn57541(m, l2, G, 4, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn57541(m, l2+4, H, 2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, k[49]))
	K = l2 + 6
	if u((ad+-1)&K) <= 37 {
		goto i
	}
	L = 24
	N = 65280
	O = 8
	s = c<<(uint(L)%32) | c&N<<(uint(O)%32) | (i(u(c)>>(uint(O)%32))&N | i(u(c)>>(uint(L)%32)))
	Fn57541(m, K, g, 4, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn57541(m, l2+10, o, 2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g == -1 {
		goto j
	}
	P = 24
	Q = 65280
	R = 8
	S = d<<(uint(P)%32) | d&Q<<(uint(R)%32) | (i(u(d)>>(uint(R)%32))&Q | i(u(d)>>(uint(P)%32)))
	Fn53413(m, b+20, S, b+31)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = g
	*I(p.Add(a, v(u(b))+32)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 57
	*I(p.Add(a, v(u(b))+40)) = 500576
	aC = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = aC
	t = 0
	ah = Fn53750(m, b+32, b+20, 4, t, t, b+8, l3, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, k[49]))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	w = ak + o
	if u((aj+-1)&w) <= 37 {
		goto k
	}
	Fn57541(m, w, s, 4, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn57541(m, w+4, h, 2, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	aq = *I(p.Add(a, k[49]))
	if u((aq+-1)&r) <= 37 {
		goto l
	}
	Fn57541(m, r, s, 4, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn57541(m, l1+10, h, 2, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = 24
	V = 65280
	W = 8
	Fn57541(m, l0, l<<(uint(U)%32)|l&V<<(uint(W)%32)|(i(u(l)>>(uint(W)%32))&V|i(u(l)>>(uint(U)%32)))+1, 4, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = b + 48
	return
l:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	an = *I(p.Add(a, k[49]))
	T = l0 + 10
	if u((an+-1)&T) <= 37 {
		goto m
	}
	Fn57541(m, T, s, 4, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn57541(m, l0+14, h, 2, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, j, D, E, F, k, G, J, K, L, N, q, O, P, Q, R i
	var T, r, U, V, W, X, Y, s, Z, aa, ab, ac, ad, t, ae, af i
	var ag, ah, ai, w, aj, ak, al, am, an, x, ao, ap, aq, ar, as, y i
	var at, au, l, f, z, n, g, A, C, d, e, av, aw, ax, o, ay i
	var az, aA i
	if l1 == l2 {
		goto d
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	j = base.I32_extend8_s(c)
	if 109 < c {
		goto f
	}
	if 96 < c {
		goto g
	}
	if c == 34 {
		goto e
	}
	if c == 47 {
		goto e
	}
	if c != 92 {
		goto c
	}
e:
	if l3 == 0 {
		goto h
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < D {
		goto i
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	E = *I(p.Add(a, u(l3)))
	k = E
j:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(G)
	*B(p.Add(a, u(k))) = b(j)
k:
	return l1 + 1
d:
	Fn17824(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j&-8 != 48 {
		goto d
	}
	l = c + -48
	f = l1 + 1
	if f == l2 {
		d = f
		e = l
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if z&248 != 48 {
		d = f
		e = l
		goto b
	}
	n = l<<3 + z + -48
	g = l1 + 2
	if g == l2 {
		d = g
		e = n
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if A&248 != 48 {
		d = g
		e = n
		goto b
	}
	C = 3
	d = l1 + C
	e = n<<(uint(C)%32) + A + -48
b:
	if l3 == 0 {
		goto l
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < av {
		goto m
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aw = *I(p.Add(a, u(l3)))
	o = aw
n:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(ay)
	*B(p.Add(a, u(o))) = b(e)
	return d
o:
	if l3 == 0 {
		goto p
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aq {
		goto q
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ar = *I(p.Add(a, u(l3)))
	y = ar
r:
	at = 11
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(at)
s:
	return l1 + 1
t:
	if l3 == 0 {
		goto u
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < al {
		goto v
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	am = *I(p.Add(a, u(l3)))
	x = am
w:
	ao = 9
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(ao)
x:
	return l1 + 1
y:
	if l3 == 0 {
		goto z
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ag {
		goto A
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ah = *I(p.Add(a, u(l3)))
	w = ah
B:
	aj = 13
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(aj)
C:
	return l1 + 1
D:
	if l3 == 0 {
		goto E
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ab {
		goto F
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ac = *I(p.Add(a, u(l3)))
	t = ac
G:
	ae = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(ae)
H:
	return l1 + 1
I:
	if l3 == 0 {
		goto J
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < W {
		goto K
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	X = *I(p.Add(a, u(l3)))
	s = X
L:
	Z = 12
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(Z)
M:
	return l1 + 1
N:
	if l3 == 0 {
		goto O
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < Q {
		goto P
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	R = *I(p.Add(a, u(l3)))
	r = R
Q:
	U = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(U)
R:
	return l1 + 1
S:
	if l3 == 0 {
		goto T
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < K {
		goto U
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	L = *I(p.Add(a, u(l3)))
	q = L
V:
	O = 7
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(O)
W:
	return l1 + 1
h:
	Fn17829(m, l0, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
i:
	F = 1
	*B(p.Add(a, v(u(l3))+11)) = b(F)
	k = l3
	goto j
f:
	switch c + -110 {
	case 0:
		goto D
	default:
		goto c
	case 4:
		goto y
	case 6:
		goto t
	case 8:
		goto o
	}
g:
	switch c + -97 {
	case 0:
		goto S
	case 1:
		goto N
	default:
		goto c
	case 5:
		goto I
	}
a:
	return 0
T:
	Fn17829(m, l0, 7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto W
U:
	N = 1
	*B(p.Add(a, v(u(l3))+11)) = b(N)
	q = l3
	goto V
O:
	Fn17829(m, l0, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto R
P:
	T = 1
	*B(p.Add(a, v(u(l3))+11)) = b(T)
	r = l3
	goto Q
J:
	Fn17829(m, l0, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto M
K:
	Y = 1
	*B(p.Add(a, v(u(l3))+11)) = b(Y)
	s = l3
	goto L
E:
	Fn17829(m, l0, 10)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto H
F:
	ad = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ad)
	t = l3
	goto G
z:
	Fn17829(m, l0, 13)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto C
A:
	ai = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ai)
	w = l3
	goto B
u:
	Fn17829(m, l0, 9)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto x
v:
	an = 1
	*B(p.Add(a, v(u(l3))+11)) = b(an)
	x = l3
	goto w
p:
	Fn17829(m, l0, 11)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto s
q:
	as = 1
	*B(p.Add(a, v(u(l3))+11)) = b(as)
	y = l3
	goto r
l:
	Fn17829(m, l0, base.I32_extend8_s(e))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return d
m:
	ax = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ax)
	o = l3
	goto n
}
func Fn55523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, y, n, o, q, z, A, ae, C, r, s, t, D, E, af, Y i
	var Z, x, aa, X, ag, ah, F, c, d, e, G, K, L, N, O, w i
	var ab, ai, f, l i
	var g, P, Q, R, S, T, U, V, k, ac, ad, aj, ak, al, am, an j
	var ao, ap, aq, ar j
	W = 0
	if u(l2) < 62 {
		l = W
		goto a
	}
	if u(l2) < 12 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = 24
	o = 65280
	q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = y<<(uint(n)%32) | y&o<<(uint(q)%32) | (i(u(y)>>(uint(q)%32))&o | i(u(y)>>(uint(n)%32)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = z<<(uint(n)%32) | z&o<<(uint(q)%32) | (i(u(z)>>(uint(q)%32))&o | i(u(z)>>(uint(n)%32)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = A<<(uint(n)%32) | A&o<<(uint(q)%32) | (i(u(A)>>(uint(q)%32))&o | i(u(A)>>(uint(n)%32)))
c:
	if base.B2i32(11 < u(l2)) == 0 {
		l = W
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ae != 4 {
		l = W
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	r = 24
	s = 65280
	t = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = C<<(uint(r)%32) | C&s<<(uint(t)%32) | (i(u(C)>>(uint(t)%32))&s | i(u(C)>>(uint(r)%32)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g<<(uint(P)%64) | g&Q<<(uint(R)%64) | (g&S<<(uint(T)%64) | g&U<<(uint(V)%64)) | (j(v(g)>>(uint(V)%64))&U | j(v(g)>>(uint(T)%64))&S | (j(v(g)>>(uint(R)%64))&Q | j(v(g)>>(uint(P)%64))))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = k<<(uint(P)%64) | k&Q<<(uint(R)%64) | (k&S<<(uint(T)%64) | k&U<<(uint(V)%64)) | (j(v(k)>>(uint(V)%64))&U | j(v(k)>>(uint(T)%64))&S | (j(v(k)>>(uint(R)%64))&Q | j(v(k)>>(uint(P)%64))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = D<<(uint(r)%32) | D&s<<(uint(t)%32) | (i(u(D)>>(uint(t)%32))&s | i(u(D)>>(uint(r)%32)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	af = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(af)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = E<<(uint(r)%32) | E&s<<(uint(t)%32) | (i(u(E)>>(uint(t)%32))&s | i(u(E)>>(uint(r)%32)))
	Y = l2 + -62
	Z = 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 41, 1))))
	ac = base.I64_extend_i32_u(x)
	if x&Z != 0 {
		aa = Z
		goto d
	}
	if ac&2 == 0 {
		goto e
	}
	aa = 2
d:
	*B(p.Add(a, v(u(l0))+36)) = b(aa)
e:
	X = 1
	ag = i(u(x)>>3) & X
	*B(p.Add(a, v(u(l0))+39)) = b(ag)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = i(u(x)>>2) & X
	ah = i(u(x)>>4) & X
	*B(p.Add(a, v(u(l0))+38)) = b(ah)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 42, 4)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, v(u(l0))+48)) = F<<(uint(c)%32) | F&d<<(uint(e)%32) | (i(u(F)>>(uint(e)%32))&d | i(u(F)>>(uint(c)%32)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 46, 4)))
	*I(p.Add(a, v(u(l0))+52)) = G<<(uint(c)%32) | G&d<<(uint(e)%32) | (i(u(G)>>(uint(e)%32))&d | i(u(G)>>(uint(c)%32)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 50, 4)))
	*I(p.Add(a, v(u(l0))+56)) = K<<(uint(c)%32) | K&d<<(uint(e)%32) | (i(u(K)>>(uint(e)%32))&d | i(u(K)>>(uint(c)%32)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 54, 4)))
	*I(p.Add(a, v(u(l0))+60)) = L<<(uint(c)%32) | L&d<<(uint(e)%32) | (i(u(L)>>(uint(e)%32))&d | i(u(L)>>(uint(c)%32)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 58, 4)))
	O = 0
	*I(p.Add(a, v(u(l0))+68)) = O
	w = N<<(uint(c)%32) | N&d<<(uint(e)%32) | (i(u(N)>>(uint(e)%32))&d | i(u(N)>>(uint(c)%32)))
	*I(p.Add(a, v(u(l0))+64)) = w
	if u(Y) < u(w) {
		l = O
		goto a
	}
	if w != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
b:
	ad = ac & 32
	aj = j(v(ad) >> 5)
	*B(p.Add(a, v(u(l0))+40)) = b(aj)
	if ad == 0 {
		goto g
	}
	if u(Y-w) < 64 {
		l = O
		goto a
	}
	f = l1 + w
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(f+86)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(f+78)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(f+70)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 94, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f+102)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(f+110)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(f+118)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8))) = ar
g:
	l = 1
a:
	return l
f:
	ab = l1 + 62
	*I(p.Add(a, v(u(l0))+72)) = ab
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+w+-1)), 0, 1))))
	if ai != 0 {
		l = O
		goto a
	}
	goto b
	goto b
}
func Fn55683(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, c, x, g, o, y, j, z, A, C, ad, ae, D, k, E, af i
	var F, q, ag, ah, r, G, ai, aj, s, K, ak, al, am, an, ao, l i
	var ap, aq, ar, as, at, au, L, d, N, av, aw, ax, ay, az, aA, e i
	var aB, aC, O, t, P, aD, aE, Q, n, R, aF, S, T, V, W, aG i
	var X, w, Y, aH, aI, aJ, aK, aL, aM, aN, aO, Z, aa, aP, aQ, aR i
	var aS, ab, aT, aU, f i
	_ = az
	ac = m.G0
	c = ac - 32
	m.G0 = c
	if l5 == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if x == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	o = g + 20
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	j = x
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if u(y) < u(z) {
		A = j
		goto l
	}
	if u(y) <= u(z) {
		goto m
	}
	A = j + 4
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C != 0 {
		j = C
		goto k
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	l = Fn55684(m, l0, l1, l2, 0, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = l
	if l == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8))) = l3
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ar = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4))) = (aq - ar) >> 2
	Fn55653(m, l0+96, c+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l5 != 0 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	au = *I(p.Add(a, v(u(c))+24))
	L = at + au
	*I(p.Add(a, v(u(l0))+120)) = L
	*I(p.Add(a, v(u(l0))+88)) = L
c:
	if l4 == 0 {
		goto f
	}
o:
	d = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	av = *I(p.Add(a, v(u(l0))+92))
	if u(N) <= u(av) {
		goto p
	}
	*I(p.Add(a, v(u(l0))+92)) = N
p:
	if l5 == 0 {
		goto g
	}
	aw = 1
	*B(p.Add(a, v(u(d))+16)) = b(aw)
	ax = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(d))+20)) = ax
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ay != 4 {
		goto g
	}
	az = Fn55685(m, l0, d+24, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, v(u(d))+56)) = aB
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	*B(p.Add(a, v(u(d))+44)) = b(aC)
	O = d + 84
	base.MemoryCopy(m, O, e+212, i(72))
	t = *I(p.Add(a, v(u(e))+112))
	*I(p.Add(a, v(u(d))+40)) = t
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 1))))
	*B(p.Add(a, v(u(d))+45)) = b(P)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	*I(p.Add(a, v(u(d))+52)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 284, 4)))
	switch aE {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
s:
	if P&1 == 0 {
		goto h
	}
	n = c + 24
	R = *I(p.Add(a, v(u(e))+112))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))))
	S = i(u(R)>>6) & 15
	if S != 0 {
		goto t
	}
	T = 16384
u:
	V = T & 130560
	W = aF<<16&-131072 | V
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = i(u(R)>>1) & 15
	if X != 0 {
		goto v
	}
	w = W & 16645632
	Y = V
w:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(w)
	aH = i(u(w) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))) = b(aH)
	*I(p.Add(a, u(n))) = Y | aG&-131072
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	if aI&2 != 0 {
		goto x
	}
	aJ = i(*B(p.Add(a, v(u(e))+209)))
	if aJ != 0 {
		goto h
	}
x:
	aK = 0
	*B(p.Add(a, v(u(d))+45)) = b(aK)
h:
	if l5 == 0 {
		goto e
	}
	aL = *I(p.Add(a, v(u(l0))+68))
	if aL != 4 {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aM == 0 {
		goto e
	}
	aN = 1
	*B(p.Add(a, v(u(d))+48)) = b(aN)
e:
	aO = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, v(u(c))+8)) = aO
	Z = c + 8
	*I(p.Add(a, v(u(c))+20)) = Z
	aa = l0 + 108
	Fn44266(m, c+24, aa, Z, 9958345, c+20, c+19)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+24))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	if aR != 0 {
		goto f
	}
	aS = *I(p.Add(a, v(u(d))+60))
	ab = c + 8
	*I(p.Add(a, v(u(c))+20)) = ab
	Fn44266(m, c+24, aa, ab, 9958345, c+20, c+19)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4))) = aS + 1
f:
	f = 0
b:
	m.G0 = c + 32
	return f
n:
	f = 1037
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = o
	Fn44266(m, c+24, l0+108, o, 9958345, c+20, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	if D == 0 {
		goto d
	}
	k = 0
	E = D + -1
	af = *I(p.Add(a, v(u(l0))+100))
	F = *I(p.Add(a, v(u(l0))+96))
	if u((af-F)>>2) <= u(E) {
		f = k
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+E<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	if q == 0 {
		f = k
		goto b
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if ag != 3 {
		goto y
	}
	ah = *I(p.Add(a, v(u(l0))+68))
	s = ah
i:
	if s == 4 {
		f = k
		goto b
	}
	K = *I(p.Add(a, v(u(c))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 84, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 212, 4)))
	if ak != al {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 284, 4)))
	if am != 2 {
		goto c
	}
	an = i(*B(p.Add(a, v(u(K))+44)))
	ao = i(*B(p.Add(a, v(u(g))+209)))
	if an == ao {
		f = k
		goto b
	}
	goto o
a:
	return 0
y:
	r = *I(p.Add(a, v(u(l0))+68))
	G = *I(p.Add(a, v(u(c))+12))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 1))))
	if ai != 1 {
		s = r
		goto i
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if u(r) <= u(aj) {
		goto c
	}
	s = r
	goto i
j:
	*I(p.Add(a, v(u(d))+40)) = Q
	goto s
q:
	Q = t | 8192
	goto j
r:
	Q = t & -8193
	goto j
t:
	T = i(512) << (uint(S) % 32)
	goto u
v:
	w = W | 131072
	Y = i(512) << (uint(X) % 32) & 130048
	goto w
}
func Fn55928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, f, L, N, as, w, l, n, O, at, au, x, P, y, Q, z i
	var R, A, av, aw, C, D, c, o, ax, E, F, S, ay, e, T, az i
	var aA, G, V, aB, W, aC, aD, X, aE, Y, aF, aG, aH, aI, aJ, aK i
	var Z, aL, g, aa, ab, aM, aN, q, r, aO, ac, aP, aQ, K, aR, aS i
	var ad, aT, s, ae, t, d, aU, aV, af, aW, aX, aY, ag, aZ, a0, a1 i
	var ah, a2, a3, a4, a5, a6, a7, ai, aj, a8, ak, a9, ba, bb, al, am i
	var bc, an, ao, bd, be, ap, bf, bg, bh i
	var bi, bj, bk, aq j
	_, _ = aX, bd
	ar = m.G0
	f = ar - 16
	m.G0 = f
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(64), 4)))))
	if u(as) <= 1 {
		goto i
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if w != 0 {
		goto j
	}
	l = *I(p.Add(a, v(u(L))+4))
	n = *I(p.Add(a, v(u(l0))+4))
	O = Fn58033(m, 2, l, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 8))) = 0
	*I(p.Add(a, v(u(l0))+8)) = O
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	x = i(u(au)>>10) & 1023
	P = x * 20
	y = P + 28
	Q = (P + 35) & 65528
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	bi = j(*U(p.Add(a, v(u(z))+28)))
	if v(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(R)) <= v(bi) {
		C = z
		D = R
		goto b
	}
	A = Fn59052(m, n, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	c = 0
l:
	if y == 0 {
		goto m
	}
	base.MemoryFill(m, c, i(0), y)
m:
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(o)
	*H(p.Add(a, v(u(c))+2)) = h(x)
	*H(p.Add(a, u(c))) = h(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = o
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(x)
	ax = i(*H(p.Add(a, v(u(c))+2)))
	if ax == o {
		goto n
	}
	E = 16
	F = 4
	S = 0
o:
	ay = *I(p.Add(a, v(u(c))+8))
	e = ay + E
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = -1
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 1))) = b(T)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4))) = T
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	G = aA + F
	V = G + 4
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	W = az&-256 | aB
	*I(p.Add(a, u(e))) = W
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4))) = aC
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+5)), 0, 2))))
	X = aD<<8 | W&-16776961
	*I(p.Add(a, u(e))) = X
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(e))) = X&-520093697 | aE&520093696
	Y = S + 1
	aF = i(*H(p.Add(a, v(u(c))+2)))
	if u(Y) < u(aF) {
		E = E + 20
		F = F + 24
		S = Y
		goto o
	}
n:
	Fn53947(m, c, l)
	a = m.M
	aG = *I(p.Add(a, v(u(l0))+8))
	Fn58034(m, aG, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(l0))+8))
	aJ = Fn57815(m, aI, N, n, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	*I(p.Add(a, v(u(l0))+20)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4))) = 1
	aL = *I(p.Add(a, v(u(l0))+8))
	g = aL
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4))) = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 2))))
	if ab == 0 {
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	aN = *I(p.Add(a, v(u(g))+40))
	q = 0
q:
	r = aM + q
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 1))))
	if aO == 8 {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+13)), 0, 1))))
	if aP&1 == 0 {
		goto e
	}
	if ac != -1 {
		goto e
	}
	ao = 2000
r:
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18409980, 4)))
	ap = be + 1
	*I(p.Add(a, k[50])) = ap
	if ap&31 != 0 {
		goto f
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bf&1 != 0 {
		goto f
	}
	Fn58504(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	m.G0 = f + 16
	return ao
i:
	Fn58989(m, 1411545, 512983, 1099)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4))) = 0
	g = w
	goto p
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4))) = D + Q
	c = C + D
	goto l
k:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	C = A
	D = aw
	goto b
c:
	aT = *I(p.Add(a, v(u(l1))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	ae = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bj
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 60, 4)))
	Fn57890(m, d, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 48, 4)))
	aW = *I(p.Add(a, v(u(g))+44))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 8)))
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = g
	*I(p.Add(a, v(u(d))+56)) = g
	aX = Fn58058(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 296, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ag
	if ag == 10 {
		goto t
	}
	Fn57889(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = 1
	a0 = Fn55983(m, f+12, af, d, f, base.B2i32(18446744069414584319 < v(bk)))
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+68)) = 0
	if a0 != 0 {
		goto s
	}
	ah = *I(p.Add(a, v(u(f))+12))
	if ah != 10 {
		an = ah
		goto u
	}
t:
	Fn57891(m, d, t)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 212, 1))))
	if a3&1 == 0 {
		goto g
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 240, 8)))
	if aq == -1 {
		goto g
	}
	*J(p.Add(a, v(u(s))+240)) = aq + 1
g:
	a4 = i(*B(p.Add(a, v(u(s))+84)))
	a5 = m.G1
	a6 = m.G1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6+504)), 0, 1))))
	if a7 != 0 {
		goto h
	}
	ai = m.G1
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+504)), 0, 1))) = b(aj)
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+512)), 0, 1))))
	if a8&aj != 0 {
		goto h
	}
	ak = m.G1
	a9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+512)), 0, 1))) = b(a9)
	ba = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+508)), 0, 4))) = ba
h:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(a5+508)), 0, 4)))
	if a4 != 0 {
		goto v
	}
	al = 18485040
w:
	am = bb<<6&4032 + al + 64
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = bc + 1
	an = 10
u:
	*I(p.Add(a, v(u(t))+216)) = 9359917
	ao = an
	goto r
d:
	ad = q + 20
	if ab*20 != ad {
		q = ad
		goto q
	}
	goto c
e:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	K = aQ + q
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 4))) = ac
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+4)), 0, 1))) = b(aS)
	goto d
v:
	al = 18501696
	goto w
}
func Fn56436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, U, V, aO, W, aP, k, B, X, C, D, s, Y, Z, aQ, aa i
	var aR, ab, aS, ac, f, t, l, E, g, F, b, c, h, ad, w, ae i
	var x, G, y, af, ag, aT, ah, aU, aV, H, aW, j, ai, aX, aY, aj i
	var aZ, ak, a0, al, a1, am, a2, an, a3, ao, a4, ap, a5, aq, a6, ar i
	var a7, as, a8, at, a9, au, ba, n, z, J, K, o, L, av, aw, ax i
	var N, O, P, q, Q, R, S, ay, az, aA, bb, A, aB, aC, aD, aE i
	var bc, aF, aG, aH, aI, aJ, r, aK, bd, be, T, aL, aM, bf, aN, bg i
	var d i
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 36, 4)))
	o = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if u(K) < u(L) {
		goto n
	}
	if u(K) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(l0))+4)) = n
	if u(L) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = n
b:
	av = l0 + 12
	if av == l1 {
		d = e
		goto a
	}
	aw = 8
	N = l0 + aw
	P = aw
	Q = av
	S = 0
	ax = N
	O = P
	q = Q
	R = S
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 36, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 36, 4)))
	if u(bb) <= u(az) {
		aH = R
		goto g
	}
	A = O
	aB = aA
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A+4)), 0, 4))) = aB
	if A != 0 {
		goto q
	}
	aF = l0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = ay
	aG = R + 1
	if aG != 8 {
		aH = aG
		goto g
	}
	return base.B2i32(q+4 == l1)
a:
	return d
c:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 36, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if u(be) <= u(bd) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aK
	*I(p.Add(a, u(ac))) = r
	T = *I(p.Add(a, v(u(l0))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 4)))
	aM = *I(p.Add(a, v(u(l0))+4))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 36, 4)))
	if u(bf) <= u(aL) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aM
	*I(p.Add(a, v(u(l0))+4)) = T
	aN = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 36, 4)))
	if u(bg) <= u(aL) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aN
	*I(p.Add(a, u(l0))) = T
	return 1
h:
	r = f
	goto c
m:
	b = l0 + 4
	c = l0 + 8
	h = l0 + 12
	ad = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	if u(G) < u(af) {
		goto s
	}
	if u(ae) < u(G) {
		goto t
	}
	j = w
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	if u(aY) <= u(aX) {
		goto f
	}
	*I(p.Add(a, u(c))) = ai
	*I(p.Add(a, u(h))) = j
	aj = *I(p.Add(a, u(c)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	ak = *I(p.Add(a, u(b)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 36, 4)))
	if u(a0) <= u(aZ) {
		goto f
	}
	*I(p.Add(a, u(b))) = aj
	*I(p.Add(a, u(c))) = ak
	al = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 36, 4)))
	am = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 36, 4)))
	if u(a2) <= u(a1) {
		goto f
	}
	*I(p.Add(a, u(l0))) = al
	*I(p.Add(a, u(b))) = am
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 36, 4)))
	ao = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 36, 4)))
	if u(a4) <= u(a3) {
		goto e
	}
	*I(p.Add(a, u(h))) = an
	*I(p.Add(a, u(ad))) = ao
	ap = *I(p.Add(a, u(h)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 36, 4)))
	aq = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 36, 4)))
	if u(a6) <= u(a5) {
		goto e
	}
	*I(p.Add(a, u(c))) = ap
	*I(p.Add(a, u(h))) = aq
	ar = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 36, 4)))
	as = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 36, 4)))
	if u(a8) <= u(a7) {
		goto e
	}
	*I(p.Add(a, u(b))) = ar
	*I(p.Add(a, u(c))) = as
	at = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 36, 4)))
	au = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 36, 4)))
	if u(ba) <= u(a9) {
		goto e
	}
	*I(p.Add(a, u(l0))) = at
	*I(p.Add(a, u(b))) = au
e:
	return 1
l:
	ac = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	g = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if u(E) < u(F) {
		goto u
	}
	if u(E) <= u(t) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = f
	if u(F) <= u(t) {
		r = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	r = l
	goto c
k:
	k = l1 + -4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 36, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	s = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if u(D) < u(Y) {
		goto v
	}
	if u(D) <= u(X) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = B
	*I(p.Add(a, u(k))) = C
	Z = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	aa = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 36, 4)))
	if u(aR) <= u(aQ) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aa
	*I(p.Add(a, u(l0))) = Z
	return 1
j:
	U = l1 + -4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 36, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 36, 4)))
	if u(aP) <= u(aO) {
		d = e
		goto a
	}
	*I(p.Add(a, u(l0))) = V
	*I(p.Add(a, u(U))) = W
	return 1
v:
	if !(u(D) <= u(X)) {
		*I(p.Add(a, u(l0))) = B
		*I(p.Add(a, u(k))) = s
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = C
	ab = *I(p.Add(a, u(k)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 4)))
	if u(Y) <= u(aS) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(k))) = s
	return 1
u:
	if u(E) <= u(t) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, u(l0))) = f
x:
	r = g
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = l
	if u(F) <= u(t) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = f
	goto x
s:
	if u(G) <= u(ae) {
		goto y
	}
	*I(p.Add(a, u(l0))) = w
z:
	*I(p.Add(a, u(c))) = y
	j = y
	goto d
t:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, u(c))) = x
	ag = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 36, 4)))
	ah = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 4)))
	if u(aU) <= u(aT) {
		j = x
		goto d
	}
	*I(p.Add(a, u(l0))) = ag
	*I(p.Add(a, u(b))) = ah
	aV = *I(p.Add(a, u(c)))
	j = aV
	goto d
y:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(b))) = y
	H = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	if u(af) <= u(aW) {
		j = H
		goto d
	}
	*I(p.Add(a, u(b))) = H
	goto z
n:
	if !(u(K) <= u(z)) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = n
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = J
	if u(L) <= u(z) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = n
	goto b
A:
	d = 1
	goto a
g:
	aI = 4
	aJ = q + aI
	if aJ != l1 {
		N = q
		P = O + aI
		Q = aJ
		S = aH
		ax = N
		O = P
		q = Q
		R = S
		goto o
	}
	goto A
i:
	aF = aD + 4
	goto r
q:
	aC = A + -4
	aD = aC + l0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 36, 4)))
	if u(az) < u(bc) {
		A = aC
		aB = aE
		goto p
	}
	goto i
	goto i
}
func Fn56884(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var ac, b, ad, ae, l, af, s, ag, t, ah, w, c, x, ai, aj, y i
	var ak, al, z, am, an, ao, ap, A, aq, ar, f, as, at, au, av, aw i
	var ax, C, n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, D, aO, aP, g, aQ, aR, aS, aT, aU, aV i
	var aW, E, o, F, aX, e, G, q, H, d, K, L, h, N, O, P j
	var Q, R, r, aY, S, T, aZ, W, X, a0, a1, a2, Y, Z, a3, a4 j
	var a5, aa, ab, a6, a7 j
	_, _, _, _, _, _, _, _, _, _ = ak, aq, aw, aB, aH, aO, aU, a1, a4, a7
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 252
	*I(p.Add(a, v(u(b))+48)) = 508227
	aW = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+32)) = aW
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, ad, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = 0
	o = E
	l = 14870720
	F = E
i:
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(l0)>>(uint(o)%64)))&255<<6)), 0, 8)))
	e = aX ^ F
	G = o + 8
	if G != 64 {
		o = G
		l = l + 8
		F = e
		goto i
	}
	af = *I(p.Add(a, k[51]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	Fn52871(m, b+56, s+16, b+79)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = b + 16
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	H = 0
	d = 32
	K = j(v(e) >> (uint(d) % 64))
	L = j(v(q) >> (uint(d) % 64))
	h = 4294967295
	N = e & h
	O = q & h
	P = N * O
	Q = j(v(P)>>(uint(d)%64)) + N*L
	R = Q&h + K*O
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = H*q + H*e + K*L + j(v(Q)>>(uint(d)%64)) + j(v(R)>>(uint(d)%64))
	*J(p.Add(a, u(t))) = R<<(uint(d)%64) | P&h
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	r = *J(p.Add(a, v(u(b))+56))
	aY = *J(p.Add(a, v(u(b))+24))
	S = e - r*aY
	if v(S) < v(r) {
		goto j
	}
	T = r
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ah+base.I32_wrap_i64(S-T)<<2)), 0, 4)))
	if w == 0 {
		goto c
	}
	c = w
l:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if aZ == l0 {
		goto m
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if x != 0 {
		c = x
		goto l
	}
c:
	aP = 0
	g = *I(p.Add(a, k[51]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(aP))
	aQ = base.AtomicLoad32_8u(m, g, i(28))
	if aQ != 1 {
		goto d
	}
	aR = 0
	base.AtomicStore32_8(m, g, i(28), aR)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = aV + 1
d:
	m.G0 = b + 80
	return
a:
	return
j:
	T = 0
	goto k
m:
	ai = 0
	aj = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if aj&16 == ai {
		goto e
	}
	y = 0
	ak = 18427480
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(18427480), 8)))))
	X = W + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, y, i(18427480), 8))), v(X))
	a0 = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if W < a0 {
		goto e
	}
	*J(p.Add(a, k[52])) = X
e:
	a1 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(352), 4)))))
	if al == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+44)) = 257
	*I(p.Add(a, v(u(b))+40)) = 508227
	a2 = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = a2
	z = Fn56888(m, b+56, b+8, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(352), 4)))))
	ao = 0
	ap = i(*B(p.Add(a, k[53])))
	if ap&16 == ao {
		goto f
	}
	A = 0
	aq = 18427480
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8)))))
	Z = Y + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8))), v(Z))
	a3 = *J(p.Add(a, base.MemoryEA(m, 0, 18427496, 8)))
	if a3 < Y {
		goto f
	}
	*J(p.Add(a, k[54])) = Z
f:
	a4 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	ar = 0
	f = *I(p.Add(a, k[51]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(ar))
	as = base.AtomicLoad32_8u(m, f, i(28))
	if as != 1 {
		goto o
	}
	at = 0
	base.AtomicStore32_8(m, f, i(28), at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = ax + 1
o:
	if an == 0 {
		goto g
	}
	C = c + 344
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if n == 0 {
		goto g
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	az = m.T0[ay].(func(*base.Module, i, i) i)(m, l1, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		C = n + 28
		goto p
	}
g:
	aB = Fn56864(m, z+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, k[55]))
	Fn56866(m, aD+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto q
	}
	goto d
n:
	aM = 0
	aN = i(*B(p.Add(a, k[53])))
	if aN&16 == aM {
		goto h
	}
	D = 0
	aO = 18427480
	aa = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, D, i(18427480), 8)))))
	ab = aa + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, D, i(18427480), 8))), v(ab))
	a6 = *J(p.Add(a, base.MemoryEA(m, 0, 18427496, 8)))
	if a6 < aa {
		goto h
	}
	*J(p.Add(a, k[54])) = ab
h:
	a7 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	goto c
b:
	aG = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = Fn56864(m, z+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aJ+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto r
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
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
}
func Fn57489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, q, ab, ac, ad, ae, r, af, ag, s, ah, d, t, w, x i
	var ai, aj, g, e, y, h, z, A, C, ak, D, l, al, am, n, E i
	var an, ao, ap, aq, ar, as, at, au, av, aw, c, F, G, ax, H, K i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, L i
	var aN, aO, N, O, f, P, Q, o, R, aP, aQ, aR, aS, T, aT, aU i
	var aV, V, aW, aX, aY, W, X, aZ, Y, a0, Z, a1, a2 i
	var a3, a4, a5, a6, a7, a8 j
	_, _, _, _, _, _, _, _, _, _, _, _ = ac, ae, ao, ax, ay, aF, aK, aM, aQ, aS, aX, a1
	aa = m.G0
	b = aa - 9024
	m.G0 = b
	q = Fn52838(m, b+664, 1, 12519)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	ac = Fn59015(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4))) = 11200428
	ae = 0
	a3 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18416368, 4))))
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4)))
	a4 = j(*B(p.Add(a, k[56])))
	ag = *I(p.Add(a, k[57]))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 8)))
	s = Fn15420(m, b+516)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 656, 8))) = 12884914408
	d = 12520
	t = 0
	w = *I(p.Add(a, k[58]))
	if w == t {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if ai == 0 {
		goto b
	}
	aj = Fn11504(m, x, d)
	a = m.M
	l = aj
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = l0 - af
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a3
	*I(p.Add(a, u(b))) = l1
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	al = Fn9423(m, b+832, 8192, l, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+824)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 816, 8))) = 0
	if u(al+-1) <= 8190 {
		goto e
	}
	n = 0
	c = n
	F = n
	G = n
f:
	ax = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	H = b + 816
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	K = c & 255
j:
	ay = Fn9639(m, s, H, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto k
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 827, 1))))
	if -1 < aH {
		goto l
	}
	aI = *I(p.Add(a, v(u(b))+816))
	aJ = *I(p.Add(a, v(u(b))+824))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
l:
	*I(p.Add(a, v(u(b))+512)) = 11150376
	aK = Fn59015(m, b+512)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	L = *I(p.Add(a, k[59]))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 76, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	N = *I(p.Add(a, k[60]))
	O = 100
	if u(N) < u(O) {
		goto m
	}
	f = O
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 832, 8))) = base.I64_extend_i32_u(f)
	P = aN + (aO - l0)
	Q = 100
	if u(P) < u(Q) {
		goto o
	}
	o = Q
p:
	*J(p.Add(a, v(u(b))+816)) = base.I64_extend_i32_u(o)
	R = Fn57215(m, b+360, 3, 12521, b+832, b+816)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 11150376
	aQ = Fn59015(m, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	T = *I(p.Add(a, k[61]))
	aT = *I(p.Add(a, k[59]))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 76, 4)))
	aV = *I(p.Add(a, k[60]))
	V = aU + aV
	Fn59095(m, T, V-f, f+l0+o-V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn9415(m, 10, T)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if W != 0 {
		goto q
	}
	X = Fn52838(m, b+208, 3, 12522)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11150376
	Z = X
r:
	a1 = Fn59015(m, Z)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		m.G0 = b + 9024
		return base.B2i32(W != 0)
	}
a:
	return 0
b:
	g = t
	e = -40
s:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if d < h {
		goto t
	}
	if d < y+h {
		goto u
	}
t:
	z = e + 4
	if z != 0 {
		g = y + g
		e = z
		goto s
	}
	l = 0
	goto c
u:
	A = 0
	C = g + d - h
	if C < A {
		D = A
		goto v
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C*24+i(k[62]))), 0, 4)))
	D = ak
v:
	l = D
	goto c
d:
	aE = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = Fn15421(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
e:
	E = b + 832
	an = Fn9478(m, E)
	a = m.M
	ao = Fn7953(m, b+816, E, an)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		au = *I(p.Add(a, v(u(b))+820))
		av = *I(p.Add(a, v(u(b))+816))
		aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 827, 1))))
		c = aw
		F = au
		G = av
		goto f
	}
	aq = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 827, 1))))
	if -1 < ar {
		goto w
	}
	as = *I(p.Add(a, v(u(b))+816))
	at = *I(p.Add(a, v(u(b))+824))
	Fn9018(m, as, at&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto d
k:
	aA = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 827, 1))))
	if -1 < aB {
		goto x
	}
	aC = *I(p.Add(a, v(u(b))+816))
	aD = *I(p.Add(a, v(u(b))+824))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto d
g:
	H = G
	goto h
i:
	K = F
	goto j
m:
	f = N
	goto n
o:
	o = P
	goto p
q:
	Y = Fn53089(m, b+56, 2, 12523, 14853692)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150336
	Z = Y
	goto r
}
func Fn57988(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, b, an, h, ao, ap, aq, D, ar, l, as, d, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, E, aV, aW, aX, F, n, G, aY i
	var aZ, a0, K, L, N, o, O, P, Q, t, R, S, T, w, x, y i
	var V, W, X, Y, a1, a2, a3, a4, a5, a6, k, Z, aa, ab, ac, a7 i
	var e, q, a8, a9, ba, ad, ae, bb, af, ag, f, c, bc, bd, z, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, r, ah, bn, ai, aj, bo, g, s i
	var bp, bq, br, bs, bt, bu, A, ak, C, bv i
	var bw, bx, al, by j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, aw, ay, aA, aC, aF, aH, aK, aN, aY, a1, bf, bh, bk, bt
	am = m.G0
	b = am - 160
	m.G0 = b
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if an == 0 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	ao = *I(p.Add(a, u(l0)))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ao, i(108), 4)))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 93, 1))))
	D = ap + aq
	ar = *I(p.Add(a, v(u(l0))+84))
	if D == ar {
		goto j
	}
	l = Fn52838(m, b+8, 2, 12764)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150336
	d = l + 4
	at = Fn9639(m, d, 1525203, 6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(l0)))
	aw = Fn54262(m, d, av+20)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = Fn9639(m, d, 1521247, 13)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = Fn8123(m, d, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn9639(m, d, 1513977, 32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, v(u(l0))+84))
	aF = Fn8123(m, d, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = Fn9639(m, d, 141829, 8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aN = Fn59015(m, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 308
	*I(p.Add(a, v(u(b))+8)) = 505635
	bx = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = bx
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, aQ, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = i(*B(p.Add(a, v(u(l0))+93)))
	if aS != 1 {
		ad = aP
		goto k
	}
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 36, 4)))
	E = Fn54006(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if E != 0 {
		k = E
		goto l
	}
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 36, 4)))
	F = 1
	n = *I(p.Add(a, v(u(l0))+40))
	G = i(u(n)>>(uint(F)%32)) & 15
	if G != 0 {
		goto m
	}
	al = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	N = base.I32_wrap_i64(al) & 131071
	o = base.I32_wrap_i64(j(v(al) >> 32))
n:
	O = n & 32
	if n&128 != 0 {
		goto o
	}
	P = i(u(O) >> 5)
p:
	Q = o & 131071
	if Q == 16384 {
		w = 0
		goto q
	}
	t = 10
	R = 0
r:
	S = R + 64
	T = 1
	if u(T<<(uint(t)%32)) < u(Q) {
		t = t + T
		R = S
		goto r
	}
	w = S
q:
	if P != 0 {
		goto s
	}
	x = w
t:
	if o&131072 == 0 {
		Y = x
		goto u
	}
	y = 10
	V = 0
v:
	W = V + 2
	X = 1
	if u(X<<(uint(y)%32)) < u(N) {
		y = y + X
		V = W
		goto v
	}
	Y = W | x
u:
	a1 = Fn54086(m, aX, F, Y|n<<4&3072, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	a5 = Fn54006(m, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	k = a5
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if Z == 0 {
		goto w
	}
	Fn9058(m, Z+-16)
	a = m.M
w:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ab = Fn9478(m, aa)
	a = m.M
	ac = Fn9055(m, ab+17)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = ab + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = e
	q = ac + 16
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryFill(m, q, i(0), e)
c:
	*I(p.Add(a, v(u(h))+8)) = q
	if q == 0 {
		goto d
	}
	if e == 0 {
		goto x
	}
	base.MemoryCopy(m, q, aa, e)
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4))) = k
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = a9
	ba = *I(p.Add(a, v(u(h))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4))) = ba
	ad = 1
k:
	ae = 10
	bb = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 100, 4)))
	if af == 0 {
		C = ae
		goto e
	}
	ag = b + 12
	f = ad
	c = af
y:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if bc&8 == 0 {
		goto z
	}
	Fn53974(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = Fn52838(m, b+8, 2, 12765)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150336
	bf = Fn9639(m, ag, 1537148, 20)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	bh = Fn54261(m, ag, c+12)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto f
	}
	bt = Fn59015(m, z)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	A = f
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if ak != 0 {
		f = A
		c = ak
		goto y
	}
	C = ae
e:
	Fn53884(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.G0 = b + 160
	return C
i:
	Fn58989(m, 1082994, 504628, 1655)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	aJ = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn59015(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
d:
	C = 13
	goto e
m:
	aY = 0
	aZ = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	K = (aZ | a0<<16) & 131071
	if K != 0 {
		goto A
	}
	L = 147456
B:
	N = i(512) << (uint(G) % 32) & 130048
	o = L
	goto n
A:
	L = K | 131072
	goto B
o:
	P = base.B2i32(O != 0) & i(u(o&131072)>>17)
	goto p
s:
	x = w | 33
	goto t
z:
	bm = *I(p.Add(a, v(u(l0))+84))
	if u(bm) <= u(f) {
		A = f
		goto g
	}
	r = h + f*72
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if ah == 0 {
		goto C
	}
	Fn9058(m, ah+-16)
	a = m.M
C:
	bn = *I(p.Add(a, v(u(c))+12))
	ai = Fn9478(m, bn)
	a = m.M
	aj = Fn9055(m, ai+17)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = ai + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = g
	s = aj + 16
	if g == 0 {
		goto h
	}
	if g == 0 {
		goto h
	}
	base.MemoryFill(m, s, i(0), g)
h:
	*I(p.Add(a, v(u(r))+8)) = s
	if s == 0 {
		goto d
	}
	if g == 0 {
		goto D
	}
	bp = *I(p.Add(a, v(u(c))+12))
	base.MemoryCopy(m, s, bp, g)
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4))) = c
	bq = *I(p.Add(a, u(l0)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 36, 4)))
	*I(p.Add(a, v(u(c))+24)) = br
	bs = *I(p.Add(a, v(u(r))+16))
	*I(p.Add(a, v(u(c))+28)) = bs
	A = f + 1
	goto g
f:
	bj = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = Fn59015(m, z)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
}
func Fn58041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, c, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, C, D, aD, r i
	var E, f, F, G, s, aE, aF, h, aG, d, t, aH, aI, j, w, J i
	var e, x, K, L, N, g, y, z, aJ, aK, aL, aM, A, aN, O, aO i
	var aP, aQ, aR, aS, l, P, Q, R, n, T, V, W, aT, aU, aV, aW i
	var o, X, Y, Z, q, aa, ab, ac, aX, aY, aZ, a0, a1 i
	_, _, _, _, _, _, _, _, _, _ = ah, al, aq, as, av, aB, aL, aQ, aU, aY
	ad = m.G0
	b = ad - 96
	m.G0 = b
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ae != 0 {
		goto b
	}
	c = *I(p.Add(a, k[63]))
	Fn58036(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn58037(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9391(m, 1523265, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn59010(m, c, l0, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9391(m, 9326364, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn53956(m, c, l0, l1, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = ap
	aq = Fn9386(m, c, 176466, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	as = Fn9391(m, 9325815, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn54513(m, c, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = Fn9391(m, 1523174, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l1))+28))
	Fn59010(m, c, l0, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	*I(p.Add(a, v(u(b))+64)) = aA
	aB = Fn9386(m, c, 9325841, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	C = *I(p.Add(a, k[49]))
	if l2&(C+-1)&-5 == 112 {
		goto g
	}
	z = l2
c:
	aJ = *I(p.Add(a, v(u(l1))+48))
	Fn57948(m, c, z, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = Fn9415(m, 10, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(18406856), 4))), u(A))
	aN = base.AtomicLoad32_8u(m, A, i(18406884))
	if aN != 1 {
		goto b
	}
	O = 0
	base.AtomicStore32_8(m, O, i(18406884), O)
	aO = *I(p.Add(a, k[64]))
	Fn57688(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = aR + 1
b:
	m.G0 = b + 96
	return
d:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 34, 4)))
	X = 24
	Y = 65280
	Z = 8
	q = *I(p.Add(a, v(u(t))+4))
	aa = 24
	ab = 65280
	ac = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = q<<(uint(aa)%32) | q&ab<<(uint(ac)%32) | (i(u(q)>>(uint(ac)%32))&ab | i(u(q)>>(uint(aa)%32)))
	*I(p.Add(a, v(u(b))+44)) = o<<(uint(X)%32) | o&Y<<(uint(Z)%32) | (i(u(o)>>(uint(Z)%32))&Y | i(u(o)>>(uint(X)%32)))
	*I(p.Add(a, v(u(b))+32)) = j
	*I(p.Add(a, v(u(b))+40)) = d
	*I(p.Add(a, v(u(b))+36)) = (f + -1) & d
	aX = *I(p.Add(a, k[61]))
	aY = Fn9386(m, aX, 1557723, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 34, 4)))
	P = 24
	Q = 65280
	R = 8
	n = *I(p.Add(a, v(u(x))+4))
	T = 24
	V = 65280
	W = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = n<<(uint(T)%32) | n&V<<(uint(W)%32) | (i(u(n)>>(uint(W)%32))&V | i(u(n)>>(uint(T)%32)))
	*I(p.Add(a, v(u(b))+12)) = l<<(uint(P)%32) | l&Q<<(uint(R)%32) | (i(u(l)>>(uint(R)%32))&Q | i(u(l)>>(uint(P)%32)))
	*I(p.Add(a, u(b))) = g
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = J & e
	aT = *I(p.Add(a, k[61]))
	aU = Fn9386(m, aT, 1557723, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1088700, 501520, 746)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	D = Fn57716(m, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if D == 0 {
		goto j
	}
	r = 0
	E = (r - C) & l2
	f = *I(p.Add(a, k[49]))
	F = E + (f - D<<1)
	G = F + -8
	s = r - f
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+-7)), 0, 1))))
	h = G&s + aE<<8 + aF
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 42, 1))))
	if aG < r {
		goto k
	}
	if l2 == h {
		goto d
	}
	d = h
l:
	t = d & s
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	j = aH<<8 | aI
	if u(f) <= u(j) {
		goto h
	}
	if j != 0 {
		goto m
	}
	w = 0
n:
	if l2 != w {
		d = w
		goto l
	}
	z = d
	goto c
k:
	if l2 == h {
		goto d
	}
	J = f + -1
	e = h
o:
	x = e & s
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	L = 8
	N = (K<<(uint(L)%32) | i(u(K)>>(uint(L)%32))) & 65535
	if N != 0 {
		goto p
	}
	g = 0
q:
	if u(f) <= u(g) {
		goto i
	}
	if g != 0 {
		goto r
	}
	y = 0
s:
	if l2 != y {
		e = y
		goto o
	}
	z = e
	goto c
m:
	w = t + j
	goto n
p:
	g = J & (e + N)
	goto q
r:
	y = x + g
	goto s
}
func Fn58124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, c, aq, ar, o, C, D, e, E, as, q, d, at, au, av, f i
	var F, aw, G, K, ax, g, L, ay, az, aA, N, O, P, l, Q, R i
	var S, r, T, U, W, s, t, w, X, Y, Z, aa, ab, aB, ac, ad i
	var ae, af, aC, ag, x, ah, aD, ai, aE, aF, aG, aj, aH, aI, aJ, aK i
	var aL, aM, ak, aN, aO, aP, y, n, aQ, al, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, z, A, a7, a8, a9, am i
	var ba, an, bb, bc, bd, be, bf i
	var bg, ao, bh, bi, bj, bk j
	_, _, _, _, _, _, _ = ay, aR, aT, aW, a0, a5, be
	ap = m.G0
	c = ap - 16720
	m.G0 = c
	if u(l2) <= 1 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aq == ar {
		goto g
	}
	base.MemoryFill(m, c+328, i(0), i(16384))
	o = 56
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328+o)), 0, 8))) = 0
	C = o + 64
	if C != 16440 {
		o = C
		goto h
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16712, 4))) = D
	e = 56
	E = D
i:
	switch E + -3 {
	default:
	}
	bg = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c+328+e, i(0), 8))), v(bg))
	if e == 16376 {
		goto j
	}
	as = *I(p.Add(a, v(u(c))+v(k[65])))
	e = e + 64
	E = as
	goto i
c:
	if z != 10 {
		goto d
	}
	*I(p.Add(a, v(u(c))+12)) = 11194984
	*I(p.Add(a, v(u(c))+8)) = 24095
	*I(p.Add(a, u(c))) = l3
	A = 0
k:
	bk = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+384+A, i(0), 8)))))
	a7 = *I(p.Add(a, v(u(c))+8))
	m.T0[a7].(func(*base.Module, i, j))(m, c, bk)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto l
	}
	am = A + 64
	if am != 16384 {
		A = am
		goto k
	}
	ba = *I(p.Add(a, v(u(c))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	if an == 0 {
		goto d
	}
	bb = *I(p.Add(a, u(c)))
	m.T0[an].(func(*base.Module, i))(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto m
	}
d:
	be = Fn58181(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	m.G0 = c + 16720
	return z
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn58181(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
b:
	return 0
n:
	a0 = Fn59015(m, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn58222(m, d, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = a2
	goto c
f:
	Fn58989(m, 1076168, 511683, 4354)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1464559, 511683, 4355)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = c + 16
	d = Fn58196(m, c+168, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(l1))+4))
	av = *I(p.Add(a, u(l1)))
	f = av
o:
	if f == au {
		goto p
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = F
	*J(p.Add(a, u(c))) = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	K = 1
	ax = G & K
	*B(p.Add(a, v(u(c))+12)) = b(ax)
	g = G & 255
	L = i(u(g)>>(uint(K)%32)) & 15
	if L != 0 {
		goto q
	}
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	P = base.I32_wrap_i64(ao) & 131071
	l = base.I32_wrap_i64(j(v(ao) >> 32))
r:
	Q = g & 32
	if g&128 != 0 {
		goto s
	}
	R = i(u(Q) >> 5)
t:
	S = l & 131071
	if S == 16384 {
		s = 0
		goto u
	}
	r = 10
	T = 0
v:
	U = T + 64
	W = 1
	if u(W<<(uint(r)%32)) < u(S) {
		r = r + W
		T = U
		goto v
	}
	s = U
u:
	if R != 0 {
		goto w
	}
	t = s
x:
	if l&131072 == 0 {
		aa = t
		goto y
	}
	w = 10
	X = 0
z:
	Y = X + 2
	Z = 1
	if u(Z<<(uint(w)%32)) < u(P) {
		w = w + Z
		X = Y
		goto z
	}
	aa = Y | t
y:
	ab = aa | g<<4&3072
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	ac = i(u(ab)>>6) & 15
	if ac != 0 {
		goto A
	}
	ad = 16384
B:
	ae = ad & 130560
	af = aB<<16&-131072 | ae
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = i(u(ab)>>1) & 15
	if ag != 0 {
		goto C
	}
	x = af & 16645632
	ah = ae
D:
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 2))) = h(x)
	aD = i(u(x) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(aD)
	*I(p.Add(a, u(q))) = ah | aC&-131072
	*J(p.Add(a, v(u(c))+24)) = -4294967296
	*I(p.Add(a, v(u(c))+164)) = 11194852
	*I(p.Add(a, v(u(c))+160)) = 24094
	*I(p.Add(a, v(u(c))+152)) = c + 328
	ai = Fn58223(m, d, l0, c, c+152)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto E
	}
	aM = *I(p.Add(a, v(u(c))+164))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if ak == 0 {
		goto F
	}
	aN = *I(p.Add(a, v(u(c))+152))
	m.T0[ak].(func(*base.Module, i))(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto G
	}
F:
	if ai == 10 {
		f = f + 4
		goto o
	}
	y = ai
H:
	if y != 121 {
		z = y
		goto c
	}
	n = Fn52838(m, c, 2, 13526)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150336
	al = n + 4
	aR = Fn9639(m, al, 1230696, 59)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	aT = Fn9639(m, al, 1298457, 36)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto e
	}
	goto n
p:
	aK = Fn58222(m, d, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = aK
	goto H
q:
	ay = 0
	az = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	N = (az | aA<<16) & 131071
	if N != 0 {
		goto I
	}
	O = 147456
J:
	P = i(512) << (uint(L) % 32) & 130048
	l = O
	goto r
I:
	O = N | 131072
	goto J
s:
	R = base.B2i32(Q != 0) & i(u(l&131072)>>17)
	goto t
w:
	t = s | 33
	goto x
A:
	ad = i(512) << (uint(ac) % 32)
	goto B
C:
	x = af | 131072
	ah = i(512) << (uint(ag) % 32) & 130048
	goto D
E:
	aF = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	if aj == 0 {
		goto K
	}
	aH = *I(p.Add(a, v(u(c))+152))
	m.T0[aj].(func(*base.Module, i))(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto L
	}
K:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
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
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aV = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = Fn59015(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
}
func Fn58427(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var h, K, L, N, t, O, P, Q, e, R, S, T, U, V, W, X j
	var Y, Z j
	var w, n, aa, o, ab, x, ac, y, ad, z, ae, q, af, k, r, ag i
	var ah, A, C, ai, s, d, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, f, c, D, az, aA, aB, aC, aD, aE, aF i
	var g, E, l, F, G, J i
	h = l2
	w = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 49, 1))))
	if aa&128 != 0 {
		goto e
	}
	o = -3
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	x = i(u(ab)>>10) & 1023
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if ac&64 == 0 {
		goto g
	}
	y = -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = ad & 1023
	if z == 0 {
		s = y
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	q = 24
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	k = af
	r = 0
h:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 2))))
	if ag&4095 != 0 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ah != ae+o*q+x*q+q {
		goto d
	}
	d = r
i:
	if 127 < u(d) {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d)
	f = w
a:
	c = l3 + f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(h)
	K = j(v(h) >> 8)
	*B(p.Add(a, v(u(c))+5)) = b(K)
	L = j(v(h) >> 16)
	*B(p.Add(a, v(u(c))+4)) = b(L)
	N = j(v(h) >> 24)
	*B(p.Add(a, v(u(c))+3)) = b(N)
	t = 32
	O = j(v(h) >> (uint(t) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(O)
	P = j(v(h) >> 40)
	*B(p.Add(a, v(u(c))+1)) = b(P)
	Q = j(v(h) >> 48)
	*B(p.Add(a, u(c))) = b(Q)
	e = j(v(l1) >> (uint(t) % 64))
	D = c + 7
	if 549755813887 < v(l1) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(e)
	g = 1
b:
	E = D + g
	l = base.I32_wrap_i64(l1)
	F = 24
	G = 65280
	J = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = l<<(uint(F)%32) | l&G<<(uint(J)%32) | (i(u(l)>>(uint(J)%32))&G | i(u(l)>>(uint(F)%32)))
	return E + 4
j:
	if 16383 < u(d) {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))) = b(d)
	aj = i(u(d)>>8) | 128
	*B(p.Add(a, u(l3))) = b(aj)
	f = 2
	goto a
e:
	o = -2
	goto f
c:
	d = s
	goto i
g:
	C = 0
	ai = Fn54283(m, l0, x+w+o, C, C)
	a = m.M
	s = ai
	goto c
d:
	A = r + 1
	if z != A {
		k = k + 12
		r = A
		goto h
	}
	s = y
	goto c
l:
	if !(2097151 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))) = b(d)
		ak = i(u(d) >> 8)
		*B(p.Add(a, v(u(l3))+1)) = b(ak)
		al = i(u(d)>>16) | 192
		*B(p.Add(a, u(l3))) = b(al)
		f = 3
		goto a
	}
	if !(268435455 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 3, 1))) = b(d)
		am = i(u(d) >> 8)
		*B(p.Add(a, v(u(l3))+2)) = b(am)
		an = i(u(d) >> 16)
		*B(p.Add(a, v(u(l3))+1)) = b(an)
		ao = i(u(d)>>24) | 224
		*B(p.Add(a, u(l3))) = b(ao)
		f = 4
		goto a
	}
	if !(u(d) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))) = b(d)
		ap = i(u(d)>>8) & 251
		*B(p.Add(a, u(l3))) = b(ap)
		f = 2
		goto a
	}
	if !(u(d) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))) = b(d)
		aq = i(u(d) >> 8)
		*B(p.Add(a, v(u(l3))+1)) = b(aq)
		ar = i(u(d)>>16) & 253
		*B(p.Add(a, u(l3))) = b(ar)
		f = 3
		goto a
	}
	if !(u(d) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 3, 1))) = b(d)
		as = 254
		*B(p.Add(a, u(l3))) = b(as)
		at = i(u(d) >> 8)
		*B(p.Add(a, v(u(l3))+2)) = b(at)
		au = i(u(d) >> 16)
		*B(p.Add(a, v(u(l3))+1)) = b(au)
		f = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))) = b(d)
	av = 240
	*B(p.Add(a, u(l3))) = b(av)
	aw = i(u(d) >> 8)
	*B(p.Add(a, v(u(l3))+3)) = b(aw)
	ax = i(u(d) >> 16)
	*B(p.Add(a, v(u(l3))+2)) = b(ax)
	ay = i(u(d) >> 24)
	*B(p.Add(a, v(u(l3))+1)) = b(ay)
	f = 5
	goto a
k:
	if !(70368744177663 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(e)
		az = base.I32_wrap_i64(j(v(l1)>>40)) | 128
		*B(p.Add(a, v(u(c))+7)) = b(az)
		g = 2
		goto b
	}
	if !(9007199254740991 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(e)
		R = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+8)) = b(R)
		aA = base.I32_wrap_i64(j(v(l1)>>48)) | 192
		*B(p.Add(a, v(u(c))+7)) = b(aA)
		g = 3
		goto b
	}
	if !(1152921504606846975 < v(l1)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(e)
		S = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+9)) = b(S)
		T = j(v(l1) >> 48)
		*B(p.Add(a, v(u(c))+8)) = b(T)
		aB = base.I32_wrap_i64(j(v(l1)>>56)) | 224
		*B(p.Add(a, v(u(c))+7)) = b(aB)
		g = 4
		goto b
	}
	if !(v(l1) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(e)
		aC = base.I32_wrap_i64(j(v(l1)>>40)) & 251
		*B(p.Add(a, v(u(c))+7)) = b(aC)
		g = 2
		goto b
	}
	if !(v(l1) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(e)
		U = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+8)) = b(U)
		aD = base.I32_wrap_i64(j(v(l1)>>48)) & 253
		*B(p.Add(a, v(u(c))+7)) = b(aD)
		g = 3
		goto b
	}
	if !(v(l1) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(e)
		aE = 254
		*B(p.Add(a, v(u(c))+7)) = b(aE)
		V = j(v(l1) >> 40)
		*B(p.Add(a, v(u(c))+9)) = b(V)
		W = j(v(l1) >> 48)
		*B(p.Add(a, v(u(c))+8)) = b(W)
		g = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(e)
	aF = 240
	*B(p.Add(a, v(u(c))+7)) = b(aF)
	X = j(v(l1) >> 40)
	*B(p.Add(a, v(u(c))+10)) = b(X)
	Y = j(v(l1) >> 48)
	*B(p.Add(a, v(u(c))+9)) = b(Y)
	Z = j(v(l1) >> 56)
	*B(p.Add(a, v(u(c))+8)) = b(Z)
	g = 5
	goto b
}
func Fn58936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, W, X, Y, l, C, D, t, Z, aa, ab, ac, f, n, g, b i
	var c, h, ad, w, x, y, ae, af, aQ, E, k, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, o, F, q, at, au, av, G, r i
	var H, K, L, N, O, aw, ax, z, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, s, aH, P, aI, aJ, d i
	var aR, aS, aK, Q, aL, aT, aU, aV, A, R, S, aM, T, aN, aW, aX j
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, B j
	var U, V, aO, bd, be, bf, bg, aP, bh, bi j
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	F = *I(p.Add(a, v(u(l0))+4))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 8)))
	q = *I(p.Add(a, u(l0)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	if v(U) < v(V) {
		goto n
	}
	if v(U) <= v(B) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(l0))+4)) = o
	if v(V) <= v(B) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, u(l0))) = o
b:
	at = l0 + 12
	if at == l1 {
		d = e
		goto a
	}
	au = 8
	G = l0 + au
	H = at
	L = 0
	O = au
	av = G
	r = H
	K = L
	N = O
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 8)))
	if v(bd) <= v(aO) {
		aE = K
		goto g
	}
	z = N
	ay = ax
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+z+4)), 0, 4))) = ay
	if z != 0 {
		goto q
	}
	aC = l0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = aw
	aD = K + 1
	if aD != 8 {
		aE = aD
		goto g
	}
	return base.B2i32(r+4 == l1)
a:
	return d
c:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 8)))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8)))
	if v(bg) <= v(bf) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aH
	*I(p.Add(a, u(ac))) = s
	P = *I(p.Add(a, v(u(l0))+8))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 8)))
	aI = *I(p.Add(a, v(u(l0))+4))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 8)))
	if v(bh) <= v(aP) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = P
	aJ = *I(p.Add(a, u(l0)))
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 8)))
	if v(bi) <= v(aP) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aJ
	*I(p.Add(a, u(l0))) = P
	return 1
h:
	s = f
	goto c
m:
	b = l0 + 4
	c = l0 + 8
	h = l0 + 12
	ad = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 8)))
	if v(T) < v(aN) {
		goto s
	}
	if v(aM) < v(T) {
		goto t
	}
	k = w
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	if v(a0) <= v(aZ) {
		goto f
	}
	*I(p.Add(a, u(c))) = ag
	*I(p.Add(a, u(h))) = k
	ah = *I(p.Add(a, u(c)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 8)))
	ai = *I(p.Add(a, u(b)))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 8)))
	if v(a2) <= v(a1) {
		goto f
	}
	*I(p.Add(a, u(b))) = ah
	*I(p.Add(a, u(c))) = ai
	aj = *I(p.Add(a, u(b)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 48, 8)))
	ak = *I(p.Add(a, u(l0)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 8)))
	if v(a4) <= v(a3) {
		goto f
	}
	*I(p.Add(a, u(l0))) = aj
	*I(p.Add(a, u(b))) = ak
f:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 48, 8)))
	am = *I(p.Add(a, u(h)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 48, 8)))
	if v(a6) <= v(a5) {
		goto e
	}
	*I(p.Add(a, u(h))) = al
	*I(p.Add(a, u(ad))) = am
	an = *I(p.Add(a, u(h)))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 8)))
	ao = *I(p.Add(a, u(c)))
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 8)))
	if v(a8) <= v(a7) {
		goto e
	}
	*I(p.Add(a, u(c))) = an
	*I(p.Add(a, u(h))) = ao
	ap = *I(p.Add(a, u(c)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 8)))
	aq = *I(p.Add(a, u(b)))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 8)))
	if v(ba) <= v(a9) {
		goto e
	}
	*I(p.Add(a, u(b))) = ap
	*I(p.Add(a, u(c))) = aq
	ar = *I(p.Add(a, u(b)))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 8)))
	as = *I(p.Add(a, u(l0)))
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 48, 8)))
	if v(bc) <= v(bb) {
		goto e
	}
	*I(p.Add(a, u(l0))) = ar
	*I(p.Add(a, u(b))) = as
e:
	return 1
l:
	ac = l1 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	n = *I(p.Add(a, v(u(l0))+4))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	g = *I(p.Add(a, u(l0)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	if v(R) < v(S) {
		goto u
	}
	if v(R) <= v(A) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+4)) = f
	if v(S) <= v(A) {
		s = n
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = f
	s = n
	goto c
k:
	l = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 8)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 8)))
	t = *I(p.Add(a, u(l0)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	if v(Q) < v(aL) {
		goto v
	}
	if v(Q) <= v(aK) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, u(l))) = D
	Z = *I(p.Add(a, v(u(l0))+4))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 8)))
	aa = *I(p.Add(a, u(l0)))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 8)))
	if v(aU) <= v(aT) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = aa
	*I(p.Add(a, u(l0))) = Z
	return 1
j:
	W = l1 + -4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 8)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 8)))
	if v(aS) <= v(aR) {
		d = e
		goto a
	}
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(W))) = Y
	return 1
v:
	if !(v(Q) <= v(aK)) {
		*I(p.Add(a, u(l0))) = C
		*I(p.Add(a, u(l))) = t
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, u(l0))) = D
	ab = *I(p.Add(a, u(l)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 8)))
	if v(aL) <= v(aV) {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(l))) = t
	return 1
u:
	if v(R) <= v(A) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, u(l0))) = f
x:
	s = g
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = n
	if v(S) <= v(A) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = f
	goto x
s:
	if v(T) <= v(aM) {
		goto y
	}
	*I(p.Add(a, u(l0))) = w
z:
	*I(p.Add(a, u(c))) = y
	k = y
	goto d
t:
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, u(c))) = x
	ae = *I(p.Add(a, u(b)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 8)))
	af = *I(p.Add(a, u(l0)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 48, 8)))
	if v(aX) <= v(aW) {
		k = x
		goto d
	}
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(b))) = af
	aQ = *I(p.Add(a, u(c)))
	k = aQ
	goto d
y:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(b))) = y
	E = *I(p.Add(a, u(c)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 8)))
	if v(aN) <= v(aY) {
		k = E
		goto d
	}
	*I(p.Add(a, u(b))) = E
	goto z
n:
	if !(v(U) <= v(B)) {
		*I(p.Add(a, v(u(l0))+8)) = q
		*I(p.Add(a, u(l0))) = o
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, u(l0))) = F
	if v(V) <= v(B) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+4)) = o
	goto b
A:
	d = 1
	goto a
g:
	aF = 4
	aG = r + aF
	if aG != l1 {
		G = r
		H = aG
		L = aE
		O = N + aF
		av = G
		r = H
		K = L
		N = O
		goto o
	}
	goto A
i:
	aC = aA + 4
	goto r
q:
	az = z + -4
	aA = az + l0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 8)))
	if v(aO) < v(be) {
		z = az
		ay = aB
		goto p
	}
	goto i
	goto i
}
func Fn59567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, w, e, x, y, z, A, B, C, D, E, F, G, k, H i
	var c, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var d, Z, aa, f, ab, ac, ad, ae, af, ag, g, ah, ai, aj, ak, l i
	var al, am, n, o, an, ao, ap, aq, ar, q, as, at, au, av, aw, r i
	var h, ax, ay, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW j
	_, _, _, _, _ = L, O, X, ae, aH
	t = m.G0
	b = t - 240
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if 0 < w {
		goto d
	}
	e = l3 - l2
	if e < 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if e <= x {
		goto j
	}
i:
	y = Fn60648(m, l4, e, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
j:
	if e < 0 {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if e <= A {
		goto l
	}
k:
	B = Fn60648(m, l5, e, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto d
	}
	D = *I(p.Add(a, u(l6)))
	if D < 1 {
		goto e
	}
d:
	m.G0 = b + 240
	return
b:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4))) = 0
	*I(p.Add(a, v(u(b))+48)) = b + 52
	*I(p.Add(a, v(u(b))+16)) = 11206688
	F = Fn59366(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	k = Fn59367(m, b+16, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	c = Fn59262(m, k, 0, l6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
	O = Fn59370(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, u(l6)))
	if 1 <= Q {
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	m.T0[S].(func(*base.Module, i, i, i))(m, c, l1, l6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l6)))
	if 0 < U {
		goto c
	}
	if l2 == 0 {
		goto o
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, c, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	d = l2
g:
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	f = m.T0[aa].(func(*base.Module, i) i)(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == -1 {
		goto h
	}
	if l3 <= f {
		goto h
	}
	if f <= l2 {
		d = f
		goto g
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	ae = m.T0[ad].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, base.I64_extend_i32_s(d), base.I64_extend_i32_s(f), b+16, 10, l6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l6)))
	if 0 < ag {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if g < -1 {
		goto p
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if g < ah {
		l = g
		goto q
	}
p:
	ai = Fn60648(m, l4, g+1, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto r
	}
	ak = *I(p.Add(a, v(u(l4))+4))
	l = ak
q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(al+l<<2)), 0, 4))) = d
	am = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = am + 1
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = b + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = o
	*I(p.Add(a, v(u(b))+232)) = o
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ao = *I(p.Add(a, v(u(b))+232))
	*I(p.Add(a, v(u(b))+12)) = ao
	ap = m.T0[an].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+236))
	*I(p.Add(a, v(u(b))+8)) = ar
	q = Fn60056(m, n, b+8, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if at <= -1 {
		goto s
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = au
t:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if h < -1 {
		goto u
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if h < ax {
		s = h
		goto v
	}
u:
	ay = Fn60648(m, l5, h+1, l6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto w
	}
	aA = *I(p.Add(a, v(u(l5))+4))
	s = aA
v:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB+s<<2)), 0, 4))) = r
	aC = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, v(u(l5))+4)) = aC + 1
w:
	aD = *I(p.Add(a, u(l6)))
	if aD < 1 {
		d = f
		goto g
	}
c:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	m.T0[aT].(func(*base.Module, i))(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto d
l:
	E = *I(p.Add(a, u(l6)))
	if 0 < E {
		goto d
	}
	goto e
m:
	K = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn59370(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto b
f:
	goto b
n:
	if c == 0 {
		goto d
	}
	goto c
a:
	aO = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
x:
	if l3 <= d {
		goto c
	}
	aE = *I(p.Add(a, u(l6)))
	if 0 < aE {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 28, 4)))
	aH = m.T0[aG].(func(*base.Module, i, j, j, i, i, i) i)(m, l1, base.I64_extend_i32_s(d), base.I64_extend_i32_s(l3), b+16, 10, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, u(l6)))
	if 0 < aJ {
		goto c
	}
	Fn59227(m, l4, d, l6)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn59565(m, l0, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn59227(m, l5, aL, l6)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
h:
	goto x
s:
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 24, 4)))
	r = aw
	goto t
}
func Fn60182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, aA, f, aB, aC, aD, j, D, c, d, E, s, k, Z, F, G i
	var l, aa, ab, ac, ad, J, K, L, N, t, ae, n, af, aE, ag, o i
	var ah, aF, ai, aj, aG, O, P, Q, ak, R, S, w, aH, x, y, T i
	var al, am, b, an, U, q, ao, ap, e, aI, aq, aJ, aK, r, ar, z i
	var as, at, aL, aM, V, A, au, av, aN, aw, ax, W, X, ay, g, aO i
	var az, Y i
	C = 0
	aA = m.G0
	f = aA - 160
	m.G0 = f
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	j = C
	D = l0 + aB + aC<<16 + aD
	c = f + 80
	d = f
	E = C
	s = C
g:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if u(E&65535) < 12 {
		goto h
	}
	Z = 4
	F = i(u(k&240)>>(uint(Z)%32)) | E<<(uint(Z)%32)&48 + 12
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(F)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(j)
	G = F + j
	l = k & 15
	if u(l) <= 11 {
		goto j
	}
	aa = 2
	J = G
	K = c + aa
	L = d + aa
	N = l
	t = s + 1
d:
	ae = D + 1
	if u(t&65535) < 32 {
		j = J
		D = ae
		c = K
		d = L
		E = N
		s = t
		goto g
	}
	if l3 < l2 {
		Y = 1
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	af = l0 + 18
	aE = *I(p.Add(a, u(l0)))
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))))
	o = l2
k:
	ah = o << 1 & 62
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+80+ah)), 0, 2))))
	ai = ae + aF
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+ah)), 0, 2))))
	if l5&-3 == 0 {
		T = aj
		al = ai
		goto l
	}
	if u(ag&65535) < 60 {
		goto m
	}
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 2))))
	if aG != 65535 {
		g = n
		goto a
	}
m:
	O = aj
	P = l5
	Q = ai
n:
	if O&65535 != 0 {
		goto o
	}
	x = 0
	y = Q
f:
	if 1 < P {
		O = x
		P = P + -1
		Q = y
		goto n
	}
	T = x
	al = y
l:
	if T&65535 == 0 {
		g = n
		goto a
	}
	am = T
	b = n
	an = al
p:
	U = am
	q = an
q:
	ao = q + 1
	ap = U + -1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u(e) < u(ag&65535) {
		goto r
	}
	if e == 59 {
		g = b
		goto a
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e != aI {
		goto b
	}
	aw = ap
	ax = ao
s:
	W = b + 1
	X = aw
	ay = ax
t:
	if X&65535 != 0 {
		am = X
		b = W
		an = ay
		goto p
	}
	g = W
a:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aO != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = o
	Y = 0
e:
	m.G0 = f + 160
	return Y
u:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(j)
	ac = k&63 + 12
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(ac)
	ad = 2
	J = j + ac
	K = c + ad
	L = d + ad
	N = 0
	t = s + 1
	goto d
h:
	if 191 < u(k&255) {
		goto u
	}
	F = i(u(k&240) >> 4)
	goto i
j:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))) = h(l)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(G)
	ab = 4
	J = G + l
	K = c + ab
	L = d + ab
	N = l
	t = s + 2
	goto d
v:
	Y = az
	goto e
b:
	az = 1
	if o != l3 {
		o = o + az
		goto k
	}
	goto v
o:
	ak = O
	R = Q
w:
	S = R + 1
	w = ak + -1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if aH == 59 {
		x = w
		y = S
		goto f
	}
	if w&65535 != 0 {
		ak = w
		R = S
		goto w
	}
	x = w
	y = S
	goto f
c:
	g = n
	goto a
x:
	V = l0 + aE + at
	A = b
y:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if au == 0 {
		W = A
		X = r
		ay = z
		goto t
	}
	av = 1
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if au == aN {
		V = V + av
		A = A + av
		goto y
	}
	goto b
r:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+e<<1)), 0, 2))))
	if aq != 65534 {
		r = ap
		ar = aq
		z = ao
		goto z
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+e<<9+aJ<<1)), 0, 2))))
	r = U + -2
	ar = aK
	z = q + 2
z:
	as = 65535
	at = ar & as
	if at != as {
		goto x
	}
	if e == 59 {
		goto A
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e == aL {
		aw = r
		ax = z
		goto s
	}
	goto b
A:
	if base.B2i32(l5 == 2)&base.B2i32(b == n) == 0 {
		g = b
		goto a
	}
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 2))))
	if aM != 65535 {
		goto c
	}
	if r&65535 != 0 {
		U = r
		q = z
		goto q
	}
	goto c
	goto c
}
func Fn61063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ao, ap, F, G, W, aq, J, ar, j, o, w, X, K, f, c, as i
	var x, Y, at, Z, aa, d, e, ab, au, g, L, ac, ad, y, av, N i
	var z, aw, ax, ay, az, ae, q, A, aA, aB, aC, aD, O, k, af, aE i
	var ag, P, C, ah, r, aF, aG, aH, aI, Q, l, ai, aJ, R, aj, S i
	var D, ak, aK, aL, aM, aN, aO, E, s, aP, aQ, aR, aS, al, t, n i
	var T, am, aT, an, U, V i
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 412, 4)))
	F = ap + l1*68
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 1))))
	if W == 0 {
		goto d
	}
	aq = i(*B(p.Add(a, v(u(F))+8)))
	if aq == 2 {
		goto h
	}
	J = l4
i:
	if J == 0 {
		goto d
	}
	ar = i(*H(p.Add(a, v(u(F))+6)))
	j = G
	o = l3
	w = l2
	X = W
	K = J
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 2))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 21, 1))))
	if as == 0 {
		d = o
		e = w
		goto k
	}
	x = 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	at = x - Y
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(at)
	Z = w + x
	aa = o + x
	if Y == x {
		goto l
	}
	d = aa
	e = Z
k:
	if ar&128 != 0 {
		g = c
		goto c
	}
	if f == 0 {
		g = c
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if u(ab) < 2 {
		g = c
		goto c
	}
	au = base.I32_div_u_s(c, ab)
	g = au
c:
	L = i(*H(p.Add(a, v(u(j))+14)))
	if L&1 == 0 {
		goto m
	}
	ac = X & 255
	if ac == 2 {
		ae = c
		goto e
	}
	if ac != 7 {
		goto n
	}
	ad = d + c
	if c == 0 {
		z = d
		goto f
	}
	y = d
o:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if av != 32 {
		z = y
		goto f
	}
	N = y + 1
	if u(N) < u(ad) {
		y = N
		goto o
	}
	z = N
f:
	q = ad - z
	A = z
p:
	if u(q) <= u(g) {
		O = g
		goto q
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i, i) i)(m, f, A, A+q, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = aC
q:
	if u(q) < u(O) {
		goto r
	}
	k = O
s:
	if 255 <= u(k) {
		goto t
	}
	ag = k
	P = e + 1
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ag)
	if k == 0 {
		goto v
	}
	base.MemoryCopy(m, P, A, k)
v:
	t = d
	n = P + k
b:
	T = j + 28
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 1))))
	if am == 0 {
		U = T
		V = n
		goto g
	}
	aT = i(*H(p.Add(a, v(u(j))+16)))
	an = 1
	if u(an) < u(K) {
		j = T
		o = t + aT
		w = n
		X = am
		K = i(u(K) >> (uint(an) % 32))
		goto j
	}
	U = T
	V = n
g:
	if l5 == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = U
w:
	return V - l2
d:
	U = G
	V = l2
	goto g
h:
	J = 15
	goto i
l:
	aS = i(*B(p.Add(a, v(u(j))+14)))
	if aS&40 != 0 {
		goto x
	}
	al = aa
y:
	t = al
	n = Z
	goto b
m:
	if L&40 == 0 {
		goto z
	}
	C = d + 2
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if u(ah) < u(c) {
		goto A
	}
	r = c
B:
	if u(r) <= u(g) {
		Q = g
		goto C
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, f, C, C+r, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = aH
C:
	if u(Q) < u(r) {
		goto D
	}
	l = r
E:
	if 255 <= u(l) {
		goto F
	}
	R = e + 1
	aj = l
G:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aj)
	if l == 0 {
		goto H
	}
	base.MemoryCopy(m, R, C, l)
H:
	t = C
	n = R + l
	goto b
e:
	q = ae
	A = d
	goto p
n:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 24, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i) i)(m, f, d, c)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		ae = ay
		goto e
	}
a:
	return 0
t:
	af = 8
	aE = k<<(uint(af)%32) | i(u(k&65280)>>(uint(af)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(aE)
	ag = 255
	P = e + 3
	goto u
r:
	k = q
	goto s
z:
	if L&64 == 0 {
		goto I
	}
	S = c
	D = e
J:
	if S == 0 {
		t = d
		n = D
		goto b
	}
	ak = S + -1
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aK)
	S = ak
	D = D + 1
	goto J
A:
	r = ah
	goto B
F:
	ai = 8
	aJ = l<<(uint(ai)%32) | i(u(l&65280)>>(uint(ai)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(aJ)
	R = e + 3
	aj = 255
	goto G
D:
	l = Q
	goto E
I:
	if u(c) <= u(g) {
		E = g
		goto K
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, f, d, d+c, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = aN
K:
	if u(E) < u(c) {
		goto L
	}
	s = c
M:
	if s == 0 {
		goto N
	}
	base.MemoryCopy(m, e, d, s)
N:
	if u(c) <= u(E) {
		goto O
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 72, 4)))
	m.T0[aQ].(func(*base.Module, i, i, i, i))(m, f, e+s, c-s, 32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
O:
	t = d
	n = e + c
	goto b
L:
	s = E
	goto M
x:
	al = o + 3
	goto y
}
func Fn62949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, G, H, K, g, w, af, ag, ah, L, ai, N, O, P, aj i
	var ak, Q, al, R, S, am, an, T, ao, V, ap, aq, ar, x, y i
	var c, W, e, z, d, A, B, h, C, k, f, X, Y, Z, aa, as j
	var D, E, F, l, n, at, o, ab, ac, q, ad, au, r, s, av, t j
	_ = aq
	ae = m.G0
	b = ae - 96
	m.G0 = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	H = l0 + 24
	K = l1 + 440
	if H == K {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
	if 254 < u(g+-1) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = g
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, H, K, g)
a:
	w = l2 + 24
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if af != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = w
b:
	S = 128
i:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = am
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*I(p.Add(a, u(b))) = 11545188
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = c
	W = -1
	*J(p.Add(a, v(u(b))+24)) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = c
	*J(p.Add(a, v(u(b))+56)) = W
	an = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = an
	T = 1
	Fn62234(m, l1, T, T, 0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto j
	}
	V = 134
	if G&3 != 2 {
		y = V
		goto c
	}
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if G != ap {
		y = V
		goto c
	}
	e = 0
	z = *J(p.Add(a, v(u(b))+48))
	d = *J(p.Add(a, v(u(b))+40))
	aq = base.B2i32(d == e)
	if d == e {
		goto k
	}
	A = z
l:
	B = *J(p.Add(a, v(u(b))+56))
	if d == e {
		goto m
	}
	h = B
n:
	C = *J(p.Add(a, v(u(b))+64))
	if d == e {
		goto o
	}
	k = C
p:
	f = *J(p.Add(a, v(u(b))+8))
	ar = base.B2i32(f == 0)
	if ar == 0 {
		goto q
	}
	D = A
	E = h
	F = k
	l = d
r:
	x = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = l
	if l == 0 {
		goto d
	}
	if v(F) < v(E) {
		goto d
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8))) = n * F
	*J(p.Add(a, v(u(l0))+312)) = n * E
	*J(p.Add(a, v(u(l0))+304)) = n * D
	at = base.I64_div_u_s(D, l)
	*J(p.Add(a, v(u(l0))+320)) = n * at
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8))) = f
	if f == 0 {
		goto e
	}
	ab = *J(p.Add(a, v(u(b))+24))
	ac = *J(p.Add(a, v(u(b))+32))
	if v(ac) < v(ab) {
		goto e
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8))) = q * ac
	*J(p.Add(a, v(u(l0))+352)) = q * ab
	ad = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+344)) = q * ad
	au = base.I64_div_u_s(ad, f)
	*J(p.Add(a, v(u(l0))+360)) = q * au
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = d
	if d == e {
		goto f
	}
	if v(C) < v(B) {
		goto f
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8))) = s * C
	*J(p.Add(a, v(u(l0))+392)) = s * B
	*J(p.Add(a, v(u(l0))+384)) = s * z
	av = base.I64_div_u_s(z, d)
	*J(p.Add(a, v(u(l0))+400)) = s * av
u:
	y = 0
c:
	m.G0 = b + 96
	return y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = 0
	goto a
h:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	ah = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	if L != 0 {
		goto v
	}
	N = 0
w:
	O = *I(p.Add(a, v(u(l2))+156))
	if u(N+-1) < u(ag) {
		goto x
	}
	P = w
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = P
	if O == 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(l2))+164))
	ak = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ak+384)), 0, 4)))
	if Q != 0 {
		goto z
	}
	R = 0
A:
	if u(R+-1) < u(aj) {
		S = 136
		goto i
	}
	goto b
v:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1968, 4)))
	N = ai
	goto w
x:
	P = O
	goto y
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1968, 4)))
	R = al
	goto A
j:
	return 0
k:
	A = e
	goto l
m:
	h = -1
	goto n
o:
	k = 0
	goto p
q:
	X = *J(p.Add(a, v(u(b))+32))
	if v(X) < v(k) {
		goto B
	}
	Y = X
C:
	Z = *J(p.Add(a, v(u(b))+24))
	if v(h) < v(Z) {
		goto D
	}
	aa = Z
E:
	as = *J(p.Add(a, v(u(b))+16))
	D = as + A
	E = aa
	F = Y
	l = f + d
	goto r
B:
	Y = k
	goto C
D:
	aa = h
	goto E
d:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+320)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+312)), 0, 8))) = o
	goto s
e:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+360)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+352)), 0, 8))) = r
	goto t
f:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 8))) = t
	goto u
}
func Fn62979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, G, H, K, g, w, af, ag, ah, L, ai, N, O, P, aj i
	var ak, Q, al, R, S, am, an, T, ao, V, ap, aq, ar, x, y i
	var c, W, e, z, d, A, B, h, C, k, f, X, Y, Z, aa, as j
	var D, E, F, l, n, at, o, ab, ac, q, ad, au, r, s, av, t j
	_ = aq
	ae = m.G0
	b = ae - 96
	m.G0 = b
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	H = l0 + 24
	K = l1 + 440
	if H == K {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if 95 < u(g+-1) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = g
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, H, K, g)
a:
	w = l2 + 24
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if af != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = w
b:
	S = 128
i:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = am
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*I(p.Add(a, u(b))) = 11545188
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = c
	W = -1
	*J(p.Add(a, v(u(b))+24)) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = c
	*J(p.Add(a, v(u(b))+56)) = W
	an = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = an
	T = 1
	Fn62235(m, l1, T, T, 0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto j
	}
	V = 134
	if G&3 != 2 {
		y = V
		goto c
	}
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if G != ap {
		y = V
		goto c
	}
	e = 0
	z = *J(p.Add(a, v(u(b))+48))
	d = *J(p.Add(a, v(u(b))+40))
	aq = base.B2i32(d == e)
	if d == e {
		goto k
	}
	A = z
l:
	B = *J(p.Add(a, v(u(b))+56))
	if d == e {
		goto m
	}
	h = B
n:
	C = *J(p.Add(a, v(u(b))+64))
	if d == e {
		goto o
	}
	k = C
p:
	f = *J(p.Add(a, v(u(b))+8))
	ar = base.B2i32(f == 0)
	if ar == 0 {
		goto q
	}
	D = A
	E = h
	F = k
	l = d
r:
	x = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = l
	if l == 0 {
		goto d
	}
	if v(F) < v(E) {
		goto d
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = n * F
	*J(p.Add(a, v(u(l0))+152)) = n * E
	*J(p.Add(a, v(u(l0))+144)) = n * D
	at = base.I64_div_u_s(D, l)
	*J(p.Add(a, v(u(l0))+160)) = n * at
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = f
	if f == 0 {
		goto e
	}
	ab = *J(p.Add(a, v(u(b))+24))
	ac = *J(p.Add(a, v(u(b))+32))
	if v(ac) < v(ab) {
		goto e
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = q * ac
	*J(p.Add(a, v(u(l0))+192)) = q * ab
	ad = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+184)) = q * ad
	au = base.I64_div_u_s(ad, f)
	*J(p.Add(a, v(u(l0))+200)) = q * au
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = d
	if d == e {
		goto f
	}
	if v(C) < v(B) {
		goto f
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = s * C
	*J(p.Add(a, v(u(l0))+232)) = s * B
	*J(p.Add(a, v(u(l0))+224)) = s * z
	av = base.I64_div_u_s(z, d)
	*J(p.Add(a, v(u(l0))+240)) = s * av
u:
	y = 0
c:
	m.G0 = b + 96
	return y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = 0
	goto a
h:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	ah = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	if L != 0 {
		goto v
	}
	N = 0
w:
	O = *I(p.Add(a, v(u(l2))+156))
	if u(N+-1) < u(ag) {
		goto x
	}
	P = w
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = P
	if O == 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(l2))+164))
	ak = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ak+384)), 0, 4)))
	if Q != 0 {
		goto z
	}
	R = 0
A:
	if u(R+-1) < u(aj) {
		S = 136
		goto i
	}
	goto b
v:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1968, 4)))
	N = ai
	goto w
x:
	P = O
	goto y
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1968, 4)))
	R = al
	goto A
j:
	return 0
k:
	A = e
	goto l
m:
	h = -1
	goto n
o:
	k = 0
	goto p
q:
	X = *J(p.Add(a, v(u(b))+32))
	if v(X) < v(k) {
		goto B
	}
	Y = X
C:
	Z = *J(p.Add(a, v(u(b))+24))
	if v(h) < v(Z) {
		goto D
	}
	aa = Z
E:
	as = *J(p.Add(a, v(u(b))+16))
	D = as + A
	E = aa
	F = Y
	l = f + d
	goto r
B:
	Y = k
	goto C
D:
	aa = h
	goto E
d:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = o
	goto s
e:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = r
	goto t
f:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = t
	goto u
}
func Fn63116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, c, e, K, L, N, f, O, o, P, Q, R, S, T, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, q, aA i
	var aB, aC, aD, r, aE, aF, aG, aH, s, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, g, aY, aZ, a0, t, a1, a2 i
	var a3, a4, a5, a6, w, x, y, z, A, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, C i
	var bj, bk, D, E, F, bl, bm, bn, G, bo, d, bp, bq, br j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, W, aa, ag, al, ap, at, ax, aC, aG, aL, aP, aT, a5, bh
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == l {
		goto f
	}
	c = n
	e = l3 + 4
g:
	if l4 == 0 {
		goto h
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = K
i:
	switch o & 65535 {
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
	case 8, 18:
		goto c
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	default:
	}
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if C != 0 {
		c = C
		e = e + 4
		goto g
	}
f:
	return 0
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+i(u(f)>>3))), 0, 1))))
	if i(u(O)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	o = f
	goto i
e:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 8)))
	bf = *I(p.Add(a, u(c)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 32, 4)))
	bh = m.T0[bg].(func(*base.Module, i, j, i) i)(m, c, br, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto a
c:
	y = 0
	z = *I(p.Add(a, v(u(c))+12))
	if z == y {
		goto A
	}
	A = z + y
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	a9 = a7 | a8
	*B(p.Add(a, u(A))) = b(a9)
B:
	goto a
z:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4)))
	x = w + -32
	if 25 < u(x) {
		goto C
	}
	if i(1)<<(uint(x)%32)&62914801 != 0 {
		goto e
	}
C:
	if u(w+-25) < 2 {
		goto e
	}
	goto c
y:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4)))
	t = a0 << 3
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[66]))), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[67]))), 0, 4)))
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i, i) i)(m, c, a1, a2, 16044356)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
x:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if bo == 0 {
		goto c
	}
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aV + -1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
	case 7:
		goto H
	}
d:
	goto a
w:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if G == 0 {
		goto c
	}
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 32, 4)))
	aT = m.T0[aS].(func(*base.Module, i, j, i) i)(m, c, G, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
v:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 8)))
	aN = *I(p.Add(a, u(c)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	aP = m.T0[aO].(func(*base.Module, i, j, i) i)(m, c, bn, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto a
u:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if s == 0 {
		goto c
	}
	aI = *I(p.Add(a, v(u(l0))+96))
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, c, aI, s, 16044356)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
t:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 880, 4)))
	if r == 0 {
		goto c
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, c, l0+816, r, 16044356)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
s:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 812, 4)))
	if q == 0 {
		goto c
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 24, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i, i) i)(m, c, l0+300, q, 16044356)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
r:
	Fn63348(m, c, l0+104)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
q:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if bl == 0 {
		goto c
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	ax = m.T0[aw].(func(*base.Module, i, j, i) i)(m, c, bm, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
p:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if F == 0 {
		goto c
	}
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	at = m.T0[as].(func(*base.Module, i, j, i) i)(m, c, F, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
o:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if E == 0 {
		goto c
	}
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, c, E, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, c, l0+896, ai, 16044356)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, c, ac, ad, 16044356)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
l:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if D == 0 {
		goto c
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, c, D+-1, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
k:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	T = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	W = m.T0[V].(func(*base.Module, i, j, i) i)(m, c, bk, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
j:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, c, bj, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto a
	}
b:
	return 0
H:
	aZ = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = d
	goto d
G:
	aY = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = u(d)
	goto d
F:
	g = *I(p.Add(a, v(u(c))+4))
	bp = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(bp)
	bq = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(bq)
	*B(p.Add(a, u(g))) = b(d)
	goto d
E:
	aX = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))) = h(d)
	goto d
D:
	aW = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(d)
	goto d
A:
	ba = i(*B(p.Add(a, v(u(c))+16)))
	if ba != 1 {
		goto I
	}
	bb = 1
	*B(p.Add(a, v(u(c))+17)) = b(bb)
	bc = m.G1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+384)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = be
I:
	goto B
}
func Fn65227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, x, b, g, f, h, y, k, z, A, C, l, D, E, F, G i
	var H, K, L, n, o, N, O, P, Q, R, T, U, V, W, X, Y i
	var Z, aa, ab, d, ac, q, ad, r, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, s i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, t, aL, aM, aN, aO, w i
	var aP, aQ, aR, aS, e i
	var aT, aU, aV, aW, aX, aY, aZ j
	_, _ = ac, ae
	c = 0
	x = m.G0
	b = x - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < c {
		goto f
	}
	h = f
g:
	if h == 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if y&9 != 0 {
		goto c
	}
	if f < 0 {
		goto h
	}
	k = 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4))) = z
	aT = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aT
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	D = i(*S(p.Add(a, v(u(b))+11)))
	if D < 0 {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = E
	aU = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aU
k:
	K = Fn9478(m, l)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if n < 0 {
		goto l
	}
	o = n
m:
	Fn7952(m, b+16, K+o+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	T = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < T {
		goto o
	}
	U = *I(p.Add(a, v(u(b))+48))
	V = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, U, V&2147483647)
	a = m.M
o:
	W = i(*S(p.Add(a, v(u(b))+11)))
	if W < 0 {
		goto p
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = X
	aW = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+32)) = aW
q:
	ab = *I(p.Add(a, v(u(b))+32))
	d = i(*S(p.Add(a, v(u(b))+43)))
	ac = base.B2i32(d < 0)
	if d < 0 {
		goto r
	}
	q = b + 32
s:
	ad = *I(p.Add(a, v(u(b))+36))
	if d < 0 {
		goto t
	}
	r = d
u:
	ae = Fn7953(m, b+16, q, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	Fn65217(m, b+16, l, 307725)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	as = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < as {
		goto v
	}
	at = *I(p.Add(a, v(u(b))+32))
	au = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, at, au&2147483647)
	a = m.M
v:
	av = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < av {
		goto w
	}
	aw = *I(p.Add(a, u(b)))
	ax = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
w:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	az = *I(p.Add(a, v(u(b))+16))
	aA = i(*S(p.Add(a, v(u(b))+27)))
	if aA < 0 {
		goto x
	}
	s = b + 16
y:
	Fn65219(m, ay, s)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto z
	}
	aG = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aG {
		goto c
	}
	aH = *I(p.Add(a, v(u(b))+16))
	aI = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
c:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	if aJ&2 == 0 {
		e = c
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if t == 0 {
		goto A
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aM = m.T0[t].(func(*base.Module, i, i, i) i)(m, l1, aL, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		e = c
		goto d
	}
A:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if w == 0 {
		goto B
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aQ = m.T0[w].(func(*base.Module, i, i, i) i)(m, l1, aP, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		e = c
		goto d
	}
B:
	aS = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aS | 256
	e = l1
d:
	m.G0 = b + 64
	return e
f:
	h = g
	goto g
h:
	A = *I(p.Add(a, u(l0)))
	Fn7948(m, b, A, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
a:
	return 0
b:
	al = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < am {
		goto C
	}
	an = *I(p.Add(a, v(u(b))+16))
	ao = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, an, ao&2147483647)
	a = m.M
C:
	ap = i(*S(p.Add(a, v(u(b))+11)))
	if 0 <= ap {
		goto D
	}
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
j:
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, b+48, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto k
n:
	O = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < P {
		goto E
	}
	Q = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, Q, R&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto b
l:
	o = L
	goto m
p:
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, b+32, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto q
e:
	ah = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ai {
		goto F
	}
	aj = *I(p.Add(a, v(u(b))+32))
	ak = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto b
r:
	q = ab
	goto s
t:
	r = ad
	goto u
z:
	aC = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aD {
		goto G
	}
	aE = *I(p.Add(a, v(u(b))+16))
	aF = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
x:
	s = az
	goto y
}
func Fn65352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var aS, k, l, E, w, aT, aU, z, c, d, q, F, aq, n, aV, aW i
	var A, aX, ar, G, J, K, as, L, at, au, av, aw, N, O, P, o i
	var aY, C, aZ, Q, D, f, R, S, a0, T, U, V, ax, ay, W, a1 i
	var r, X, a2, Y, Z, a3, aa, ab, ac, az, aA, ad, a4, s, ae, a5 i
	var a6, aB, g, aC, af, ag, aD, ah, aE, ai, aj, ak, al, aF, j, t i
	var aG, am, an, aH, aI, aJ, a7, a8, aK, ao, a9, aL, ba, e, aM, aN i
	var bb, aO, aP, aQ, bc, bd, be, bf, bg, x, y, aR, bh, ap i
	_, _ = a1, a4
	aS = m.G0
	k = aS - 16
	m.G0 = k
	l = l7 + l6
	if l2 != 0 {
		goto i
	}
	j = l7
	t = l8
d:
	aG = j - l7
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = aG
	if j == l {
		goto e
	}
	am = j
	an = t
j:
	aH = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(aH)
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(aH)
	aI = 1
	aJ = am + aI
	if aJ != l {
		am = aJ
		an = an + aI
		goto j
	}
e:
	m.G0 = k + 16
	return 0
b:
	a7 = i(*B(p.Add(a, v(u(l0))+12)))
	if a7&16 != 0 {
		goto k
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if a8 != 1 {
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = c - l7
	aK = l - c
	if aK == 0 {
		goto g
	}
	base.MemoryFill(m, c, i(32), aK)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = l6
	ba = i(*B(p.Add(a, v(u(l0))+12)))
	if ba&128 != 0 {
		goto m
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if 255 < u(e) {
		goto n
	}
	aM = E - d
	if aM == 0 {
		goto e
	}
	base.MemoryFill(m, d, e, aM)
	goto e
i:
	E = l8 + l6
	w = l1 + l2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	aU = base.I32_div_u_s(l6, aT)
	z = l1
	c = l7
	d = l8
	q = aU
o:
	if c == l {
		j = c
		t = d
		goto d
	}
	if q == 0 {
		j = c
		t = d
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if F != l3&255 {
		goto p
	}
	aq = z + 1
	if aq != w {
		n = aq
		goto q
	}
p:
	if F == l4&255 {
		goto b
	}
	if F == l5&255 {
		goto b
	}
	n = z
q:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	A = m.T0[aW].(func(*base.Module, i, i, i) i)(m, l0, n, w)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto h
	}
	if u(A) < 2 {
		goto r
	}
	if u(w) < u(n+A) {
		j = c
		t = d
		goto d
	}
	if u(l) < u(c+A) {
		j = c
		t = d
		goto d
	}
	ar = A
	G = c
	J = n
	K = d
s:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(as)
	L = 1
	at = G + L
	au = K + L
	av = J + L
	aw = ar + -1
	if aw != 0 {
		ar = aw
		G = at
		J = av
		K = au
		goto s
	}
	aj = av
	ak = at
	al = au
	aF = q
t:
	if aj != w {
		z = aj
		c = ak
		d = al
		q = aF + -1
		goto o
	}
	j = ak
	t = al
	goto d
r:
	N = *I(p.Add(a, v(u(l0))+52))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	if O == 0 {
		goto c
	}
	P = n + 1
	if u(w) <= u(P) {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+o)), 0, 1))))
	if aY&1 == 0 {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if C == l4&255 {
		goto b
	}
	if C == l5&255 {
		goto b
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+C)), 0, 1))))
	if aZ&2 == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(N))+28))
	D = base.I32_extend8_s(C)
	f = 0
	if Q == f {
		g = f
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R == S {
		g = f
		goto a
	}
	a0 = base.I32_div_s(S-R, i(84))
	T = a0
	U = R
u:
	V = i(u(T) >> 1)
	ax = 84
	ay = U + V*ax
	W = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	a1 = base.B2i32(u(W) < u(o))
	if u(W) < u(o) {
		goto v
	}
	r = U
w:
	if u(W) < u(o) {
		goto x
	}
	X = V
y:
	if X != 0 {
		T = X
		U = r
		goto u
	}
	if r == S {
		g = f
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if a2 != o {
		g = f
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if Y == Z {
		g = f
		goto a
	}
	a3 = base.I32_div_s(Z-Y, i(84))
	aa = Y
	ab = a3
z:
	ac = i(u(ab) >> 1)
	az = 84
	aA = aa + ac*az
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	a4 = base.B2i32(u(ad) < u(D))
	if u(ad) < u(D) {
		goto A
	}
	s = aa
B:
	if u(ad) < u(D) {
		goto C
	}
	ae = ac
D:
	if ae != 0 {
		aa = s
		ab = ae
		goto z
	}
	if s == Z {
		g = f
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if a5 != D {
		g = f
		goto a
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 78, 1))))
	if a6 != 0 {
		goto E
	}
	aB = 0
F:
	g = aB
a:
	if g == 0 {
		goto c
	}
	if q == 1 {
		goto b
	}
	aC = c + 1
	if u(l) <= u(aC) {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(o)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(o)
	af = P
	ag = d + 1
	aD = q + -1
	ah = aC
G:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(aE)
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aE)
	ai = 1
	aj = af + ai
	ak = ah + ai
	al = ag + ai
	aF = aD
	goto t
h:
	return 0
c:
	af = n
	ag = d
	aD = q
	ah = c
	goto G
v:
	r = ay + ax
	goto w
x:
	X = T + (V ^ -1)
	goto y
A:
	s = aA + az
	goto B
C:
	ae = ab + (ac ^ -1)
	goto D
E:
	aB = s + 28
	goto F
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = l6
	ao = c
H:
	a9 = *I(p.Add(a, v(u(l0))+96))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(a9)
	aL = ao + 1
	if aL != l {
		ao = aL
		goto H
	}
	goto g
f:
	y = d
I:
	aR = y + x
	if u(E) < u(aR) {
		goto J
	}
	if x == 0 {
		goto K
	}
	base.MemoryCopy(m, y, k+6, x)
K:
	ap = aR
L:
	if u(ap) < u(E) {
		y = ap
		goto I
	}
	goto e
m:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 36, 4)))
	bf = m.T0[be].(func(*base.Module, i, i, i, i) i)(m, l0, bc, k+6, k+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	x = bf
	goto f
n:
	if !(65535 < u(e)) {
		aN = 8
		bb = e<<(uint(aN)%32) | i(u(e&65280)>>(uint(aN)%32))
		*H(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 2))) = h(bb)
		x = 2
		goto f
	}
	aO = 24
	aP = 65280
	aQ = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 4))) = e<<(uint(aO)%32) | e&aP<<(uint(aQ)%32) | (i(u(e)>>(uint(aQ)%32))&aP | i(u(e)>>(uint(aO)%32)))
	x = 4
	goto f
J:
	bh = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(bh)
	ap = y + 1
	goto L
}
func Fn65708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, bg, s, af, bh, t, w, ag, bi, N, ah, bj, bk, ai, bl, aj i
	var O, ak, P, al, Q, am, an, bm, ao, d, f, bn, bo, ap, aq, n i
	var ar, as, at, x, R, au, av, aw, S, ax, ay, y, z, bp, az, bq i
	var T, aA, br, bs, aB, bt, A, C, V, aC, W, aD, X, aE, Y, aF i
	var aG, bu, aH, e, g, bv, bw, aI, aJ, o, aK, aL, aM, D, Z, aN i
	var aO, aP, aa, aQ, aR, aS, bx, q, r, by, bz, aT, bA, bB, aU, aV i
	var aW, aX, E, aY, aZ, h, bC, ab, a0, bD, bE, bF, bG, bH, a1, bI i
	var c i
	var l, bJ, bK, a2, a3, a4, a5, a6, a7, a8, F, a9, ba, G, bb, bL j
	var bM, bN, bc, bd, H, K, bO, ac, be, bP, bQ, L, ad, bR, bS, ae j
	_ = bG
	bf = 0
	bg = m.G0
	s = bg - 16
	m.G0 = s
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(bf)
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 1))))
	if af != 0 {
		goto f
	}
	l = 1
g:
	switch l1 {
	case 0:
		goto h
	case 1, 2, 9:
		goto i
	case 3, 4:
		goto j
	case 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		goto k
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l1
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	bG = Fn9386(m, bF, 1558299, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto l
	}
	c = 1
a:
	m.G0 = s + 16
	return c
f:
	l = -1
	goto g
b:
	a1 = 1
	if l3 == 0 {
		c = a1
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = bI | 64
	c = a1
	goto a
i:
	aU = *I(p.Add(a, v(u(l2))+4))
	if 2147483646 < u(aU) {
		goto b
	}
	aV = *I(p.Add(a, u(l2)))
	if 357913940 < u(aV) {
		goto b
	}
	bR = j(*U(p.Add(a, v(u(l0))+4)))
	bS = j(*U(p.Add(a, u(l0))))
	ae = l*base.I64_extend_i32_u(aU) + bR + (l*base.I64_extend_i32_u(aV)+bS)*12 + -1
	if 119999 < v(ae) {
		goto b
	}
	aW = base.I32_wrap_i64(ae)
	aX = 12
	E = base.I32_div_u_s(aW, aX)
	*I(p.Add(a, u(l0))) = E
	aY = aW - E*aX
	aZ = aY + 1
	*I(p.Add(a, v(u(l0))+4)) = aZ
	h = 0
	bC = *I(p.Add(a, v(u(l0))+8))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 14721163, 1))))
	if u(bC) <= u(ab) {
		c = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ab
	if aZ != 2 {
		c = h
		goto a
	}
	if E&3 != 0 {
		c = h
		goto a
	}
	a0 = E & 65535
	bD = base.I32_rem_u_s(a0, i(100))
	if bD != 0 {
		goto m
	}
	bE = base.I32_rem_u_s(a0, i(400))
	if v(ae) < 12 {
		c = h
		goto a
	}
	if bE != 0 {
		c = h
		goto a
	}
m:
	*I(p.Add(a, v(u(l0))+8)) = ab + 1
	c = h
	goto a
h:
	aS = *I(p.Add(a, u(l2)))
	if 10000 < u(aS) {
		goto b
	}
	bx = *I(p.Add(a, u(l0)))
	q = bx + aS*base.I32_wrap_i64(l)
	*I(p.Add(a, u(l0))) = q
	if 9999 < u(q) {
		goto b
	}
	r = 0
	by = *I(p.Add(a, v(u(l0))+4))
	if by != 2 {
		c = r
		goto a
	}
	bz = *I(p.Add(a, v(u(l0))+8))
	if bz != 29 {
		c = r
		goto a
	}
	if q&3 != 0 {
		goto c
	}
	aT = q & 65535
	bA = base.I32_rem_u_s(aT, i(100))
	if bA != 0 {
		c = r
		goto a
	}
	bB = base.I32_rem_u_s(aT, i(400))
	if q == 0 {
		goto c
	}
	if bB == 0 {
		c = r
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+8)) = 28
	c = r
	goto a
j:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	bp = *I(p.Add(a, v(u(l0))+8))
	if z|y != 0 {
		goto n
	}
	A = 0
o:
	C = *I(p.Add(a, v(u(l2))+8))
	if af == 0 {
		goto p
	}
	if u(A) < u(C) {
		goto b
	}
	aC = A - C
q:
	ad = base.I64_extend_i32_u(aC)
	W = l0 + 4
	aD = l0 + 8
	if 18446744073705899481 < v(ad+-3652500) {
		goto r
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = X
	*I(p.Add(a, u(l0))) = X
s:
	c = 0
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 1
	bJ = *J(p.Add(a, v(u(l2))+32))
	bK = j(*U(p.Add(a, v(u(l0))+24)))
	a2 = bJ*l + bK
	a3 = base.I64_div_s(a2, j(1000000))
	a4 = j(*U(p.Add(a, v(u(l2))+8)))
	if 3652424 < v(a4) {
		goto b
	}
	a5 = j(*U(p.Add(a, v(u(l2))+12)))
	if 87658176 < v(a5) {
		goto b
	}
	a6 = *J(p.Add(a, v(u(l2))+16))
	if 5259490560 < v(a6) {
		goto b
	}
	a7 = *J(p.Add(a, v(u(l2))+24))
	if 315569433600 < v(a7) {
		goto b
	}
	a8 = 1000000
	F = a2 - a3*a8
	if F < 0 {
		goto t
	}
	a9 = F
u:
	*U(p.Add(a, v(u(l0))+24)) = u(a9)
	ba = 3600
	G = 86400
	bb = 60
	bL = j(*U(p.Add(a, v(u(l0))+12)))
	bh = *I(p.Add(a, v(u(l0))+8))
	bM = j(*U(p.Add(a, v(u(l0))+16)))
	bN = j(*U(p.Add(a, v(u(l0))+20)))
	bc = F>>63 + a3 + (a5*ba+a4*G+a6*bb+a7)*l + bL*ba + base.I64_extend_i32_u(bh+-1)*G + bM*bb + bN
	bd = base.I64_div_s(bc, G)
	H = bd*-86400 + bc
	if H < 0 {
		goto v
	}
	K = H
w:
	bO = base.I64_div_s(K, j(3600))
	*U(p.Add(a, v(u(l0))+12)) = u(bO)
	ac = 60
	be = base.I64_div_s(K, ac)
	bP = base.I64_rem_s(be, ac)
	*U(p.Add(a, v(u(l0))+16)) = u(bP)
	bQ = K - be*ac
	*U(p.Add(a, v(u(l0))+20)) = u(bQ)
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if w|t != 0 {
		goto x
	}
	aj = 0
y:
	L = bd + base.I64_extend_i32_s(aj) + H>>63
	if 3652424 < v(L) {
		goto b
	}
	O = l0 + 4
	ak = l0 + 8
	if 18446744073705899481 < v(L+-3652500) {
		goto z
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	*I(p.Add(a, u(l0))) = P
A:
	c = 0
	goto a
t:
	a9 = F + a8
	goto u
v:
	K = H + G
	goto w
x:
	ag = t*365 + w*31 + -30
	if 2 < u(w) {
		goto B
	}
	N = t + -1
	ah = ag
C:
	bj = base.I32_div_s(N, i(4))
	bk = base.I32_div_s(N, i(100))
	ai = 3
	bl = base.I32_div_s(bk*ai+ai, i(-4))
	aj = bj + ah + bl
	goto y
B:
	bi = base.I32_div_s(w<<2+23, i(-10))
	N = t
	ah = ag + bi
	goto C
z:
	al = 100
	Q = base.I32_div_u_s(base.I32_wrap_i64(L)*al, i(36525))
	am = Q + -1
	an = 2
	bm = base.I32_div_u_s(am&65535, al)
	ao = 3
	d = Q
	f = base.I32_wrap_i64(base.I64_extend_i32_u(Q)*4294966931+L) - i(u(am)>>(uint(an)%32)) + i(u(bm*ao+ao)>>(uint(an)%32))
D:
	bn = base.I32_div_u_s(d, i(100))
	bo = base.I32_div_u_s(d, i(400))
	if d&3 != 0 {
		n = 365
		goto d
	}
	if bn*100 != d {
		n = 366
		goto d
	}
	if bo*400 == d {
		goto E
	}
	ap = 365
F:
	if d != 0 {
		goto G
	}
	aq = 365
H:
	n = aq
d:
	if !(u(f) <= u(n)) {
		d = d + 1
		f = f - n
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 1
	ar = 59
	as = base.B2i32(n == 366) & base.B2i32(u(ar) < u(f))
	at = f + -1
	if as != 0 {
		goto I
	}
	x = f
J:
	if u(x) < 32 {
		ay = x
		goto K
	}
	R = 1
	au = x
	av = 31
L:
	aw = R + 1
	*I(p.Add(a, u(O))) = aw
	S = au - av
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(k[68]))), 0, 1))))
	if u(ax) < u(S) {
		R = aw
		au = S
		av = ax
		goto L
	}
	ay = S
K:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = ay + as&base.B2i32(at == ar)
	goto A
E:
	ap = 366
	goto F
G:
	aq = ap
	goto H
I:
	x = at
	goto J
n:
	az = y*365 + z*31 + bp + -31
	if 2 < u(z) {
		goto M
	}
	T = y + -1
	aA = az
N:
	br = base.I32_div_s(T, i(4))
	bs = base.I32_div_s(T, i(100))
	aB = 3
	bt = base.I32_div_s(bs*aB+aB, i(-4))
	A = br + aA + bt
	goto o
M:
	bq = base.I32_div_s(z<<2+23, i(-10))
	T = y
	aA = az + bq
	goto N
p:
	V = C + A
	if u(V) < u(C) {
		goto b
	}
	if 3652424 < u(V) {
		goto b
	}
	aC = V
	goto q
r:
	aE = 100
	Y = base.I32_div_u_s(base.I32_wrap_i64(ad)*aE, i(36525))
	aF = Y + -1
	aG = 2
	bu = base.I32_div_u_s(aF&65535, aE)
	aH = 3
	e = Y
	g = base.I32_wrap_i64(base.I64_extend_i32_u(Y)*4294966931+ad) - i(u(aF)>>(uint(aG)%32)) + i(u(bu*aH+aH)>>(uint(aG)%32))
O:
	bv = base.I32_div_u_s(e, i(100))
	bw = base.I32_div_u_s(e, i(400))
	if e&3 != 0 {
		o = 365
		goto e
	}
	if bv*100 != e {
		o = 366
		goto e
	}
	if bw*400 == e {
		goto P
	}
	aI = 365
Q:
	if e != 0 {
		goto R
	}
	aJ = 365
S:
	o = aJ
e:
	if !(u(g) <= u(o)) {
		e = e + 1
		g = g - o
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 1
	aK = 59
	aL = base.B2i32(o == 366) & base.B2i32(u(aK) < u(g))
	aM = g + -1
	if aL != 0 {
		goto T
	}
	D = g
U:
	if u(D) < 32 {
		aR = D
		goto V
	}
	Z = 1
	aN = D
	aO = 31
W:
	aP = Z + 1
	*I(p.Add(a, u(W))) = aP
	aa = aN - aO
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+i(k[68]))), 0, 1))))
	if u(aQ) < u(aa) {
		Z = aP
		aN = aa
		aO = aQ
		goto W
	}
	aR = aa
V:
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = aR + aL&base.B2i32(aM == aK)
	goto s
P:
	aI = 366
	goto Q
R:
	aJ = aI
	goto S
T:
	D = aM
	goto U
l:
	return 0
}
func Fn65758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var au, bC, c, l, n, r, av, G, aw, K, s, ax, L, N, bD, ay i
	var O, P, bE, az, bF, aA, Q, R, aB, aC, aD, bG, bH, bI, aE, g i
	var bJ, bK, aF, bL, bM, t, bN, o, S, aG, aH, aI, T, aJ, aK, aL i
	var bO, aM, aN, aO, aP, U, V, aQ, W, X, aR, Y, aS, w, bP, aT i
	var aU, aV, Z, aW, aa, aX, aY, x, d, aZ, bQ, bR, y, bS, j, ab i
	var a0, a1, ac, z, a2, a3, a4, bT, a5, a6, a7, a8, ad, ae, a9, af i
	var ag, ba, ah, bb, A, bU, bc, bd, be, ai, bf, aj, bg, bh, C, e i
	var k, bi, bV, bW, D, bX, q, ak, bj, bk, bl, al, am, bm, bn, bo i
	var bY, bp, bq, br, bs, an, ao, bt, ap, aq, bu, ar, bv, E, bZ, bw i
	var bx, by, as, bz, at, bA, bB, F, f i
	au = 0
	bC = m.G0
	c = bC - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = au
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	n = *I(p.Add(a, v(u(l1))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	av = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, u(l1)))
	if av == G {
		aC = au
		goto k
	}
	aw = 0
	K = n
	s = G
	ax = (av - G) >> 3
	L = r
	N = l
l:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ay = 31 - base.I32_clz(bD)
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+6)), 0, 2))))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 2))))
	if u(P) < 64 {
		goto m
	}
	az = 50 - base.I32_clz(P)
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ay)
	if u(O) < 128 {
		goto o
	}
	aA = 67 - base.I32_clz(O)
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aA)
	if 24 < u(ay) {
		goto q
	}
	Q = aw
r:
	R = 1
	aB = ax + -1
	if aB != 0 {
		aw = Q
		K = K + R
		s = s + 8
		ax = aB
		L = L + R
		N = N + R
		goto l
	}
	aC = Q
k:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if aD != 1 {
		aE = aD
		goto s
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	bH = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(n+bG)), 0, 1))) = b(bH)
	bI = *I(p.Add(a, v(u(l1))+36))
	aE = bI
s:
	g = l4 + 2224
	if aE != 2 {
		goto t
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	bK = 52
	*B(p.Add(a, base.MemoryEA(m, v(u(l+bJ)), 0, 1))) = b(bK)
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 35
	aF = c + 12
	if 1499 < u(l2) {
		goto u
	}
	bL = Fn65808(m, l8, aF, n, l2)
	a = m.M
	t = bL
d:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 3548, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 3548, 4))) = bN
	o = *I(p.Add(a, v(u(c))+12))
	S = 9
	aG = l3 + 2224
	aH = 14722832
	aI = 6
	T = Fn65820(m, l4+3548, l8, o, t, l2, S, aG, aH, aI, 1, l7)
	a = m.M
	*I(p.Add(a, u(l0))) = T
	aJ = l6 - l5
	switch T {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		x = -1
	}
e:
	d = x
a:
	if 4294967176 < u(d) {
		goto z
	}
	if T != 2 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+16)) = d
A:
	*I(p.Add(a, v(u(c))+8)) = 31
	aZ = c + 8
	if 1499 < u(l2) {
		goto B
	}
	bQ = Fn65808(m, l8, aZ, r, l2)
	a = m.M
	y = bQ
f:
	bS = *I(p.Add(a, v(u(l3))+3540))
	*I(p.Add(a, v(u(l4))+3540)) = bS
	j = *I(p.Add(a, v(u(c))+8))
	ab = 8
	a0 = 14722912
	a1 = 5
	ac = Fn65820(m, l4+3540, l8, j, y, l2, ab, l3, a0, a1, base.B2i32(u(j) < 29), l7)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = ac
	z = l5 + d
	a2 = l6 - z
	switch ac {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		C = -1
	}
g:
	e = C
b:
	if 4294967176 < u(e) {
		goto G
	}
	k = l4 + 772
	if ac != 2 {
		goto H
	}
	*I(p.Add(a, v(u(l0))+16)) = e
H:
	*I(p.Add(a, v(u(c))+4)) = 52
	bi = c + 4
	if 1499 < u(l2) {
		goto I
	}
	bV = Fn65808(m, l8, bi, l, l2)
	a = m.M
	D = bV
h:
	bX = *I(p.Add(a, v(u(l3))+3544))
	*I(p.Add(a, v(u(l4))+3544)) = bX
	q = *I(p.Add(a, v(u(c))+4))
	ak = 9
	bj = l3 + 772
	bk = 14722976
	bl = 6
	al = Fn65820(m, l4+3544, l8, q, D, l2, ak, bj, bk, bl, 1, l7)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = al
	am = z + e
	bm = l6 - am
	switch al {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
		F = -1
	}
i:
	f = F
c:
	if 4294967176 < u(f) {
		goto N
	}
	if al != 2 {
		goto O
	}
	*I(p.Add(a, v(u(l0))+16)) = f
O:
	*I(p.Add(a, v(u(l0))+12)) = e + d + f
j:
	m.G0 = c + 16
	return
m:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 14722640, 1))))
	az = bE
	goto n
o:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 14722704, 1))))
	aA = bF
	goto p
q:
	Q = 1
	goto r
u:
	if l9&3 != 0 {
		t = -1
		goto d
	}
	if !(4096 <= u(l10)) {
		t = -66
		goto d
	}
	bM = Fn65810(m, l8, aF, n, l2, 0, l9)
	a = m.M
	t = bM
	goto d
N:
	*I(p.Add(a, v(u(l0))+12)) = f
	goto j
G:
	*I(p.Add(a, v(u(l0))+12)) = e
	goto j
z:
	*I(p.Add(a, v(u(l0))+12)) = d
	goto j
x:
	aO = 32 - base.I32_clz(l2)
	aP = 33 - base.I32_clz(o)
	if u(aO) < u(aP) {
		goto P
	}
	U = aP
Q:
	V = l2 + -1
	aQ = 29 - base.I32_clz(V)
	if u(aQ) < u(S) {
		goto R
	}
	W = S
S:
	if u(W) < u(U) {
		goto T
	}
	X = W
U:
	aR = 5
	if u(aR) < u(X) {
		goto V
	}
	Y = aR
W:
	aS = 12
	if u(Y) < u(aS) {
		goto X
	}
	w = aS
Y:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+n)), 0, 1))))
	aT = 2
	aU = l8 + bP<<(uint(aT)%32)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if u(aV) < u(aT) {
		Z = l2
		goto Z
	}
	*I(p.Add(a, u(aU))) = aV + -1
	Z = V
Z:
	aW = Fn65806(m, l9, w, l8, Z, o, base.B2i32(2047 < u(Z)))
	a = m.M
	if 4294967176 < u(aW) {
		x = aW
		goto e
	}
	aa = Fn65804(m, l5, aJ, l9, o, w)
	a = m.M
	if 4294967176 < u(aa) {
		x = aa
		goto e
	}
	aX = Fn65803(m, g, l9, o, w, l9+108, 1140)
	a = m.M
	if u(aX) < 4294967177 {
		goto aa
	}
	aY = aX
ab:
	x = aY
	goto e
v:
	aM = Fn65803(m, g, aH, 35, aI, l9, l10)
	a = m.M
	if u(aM) < 4294967177 {
		goto ac
	}
	aN = aM
ad:
	d = aN
	goto a
y:
	base.MemoryCopy(m, g, aG, i(1316))
	d = 0
	goto a
w:
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aK
	*H(p.Add(a, u(g))) = h(aK)
	aL = o & 255
	*H(p.Add(a, v(u(g))+2)) = h(aL)
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aL<<3)), 8, 8))) = 0
	if aJ == 0 {
		d = -70
		goto a
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(bO)
	d = 1
	goto a
ac:
	aN = 0
	goto ad
P:
	U = aO
	goto Q
R:
	W = aQ
	goto S
T:
	X = U
	goto U
V:
	Y = X
	goto W
X:
	w = Y
	goto Y
aa:
	aY = aa
	goto ab
B:
	if l9&3 != 0 {
		y = -1
		goto f
	}
	if !(4096 <= u(l10)) {
		y = -66
		goto f
	}
	bR = Fn65810(m, l8, aZ, r, l2, 0, l9)
	a = m.M
	y = bR
	goto f
E:
	a7 = 32 - base.I32_clz(l2)
	a8 = 33 - base.I32_clz(j)
	if u(a7) < u(a8) {
		goto ae
	}
	ad = a8
af:
	ae = l2 + -1
	a9 = 29 - base.I32_clz(ae)
	if u(a9) < u(ab) {
		goto ag
	}
	af = ab
ah:
	if u(af) < u(ad) {
		goto ai
	}
	ag = af
aj:
	ba = 5
	if u(ba) < u(ag) {
		goto ak
	}
	ah = ba
al:
	bb = 12
	if u(ah) < u(bb) {
		goto am
	}
	A = bb
an:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+r)), 0, 1))))
	bc = 2
	bd = l8 + bU<<(uint(bc)%32)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if u(be) < u(bc) {
		ai = l2
		goto ao
	}
	*I(p.Add(a, u(bd))) = be + -1
	ai = ae
ao:
	bf = Fn65806(m, l9, A, l8, ai, j, base.B2i32(2047 < u(ai)))
	a = m.M
	if 4294967176 < u(bf) {
		C = bf
		goto g
	}
	aj = Fn65804(m, z, a2, l9, j, A)
	a = m.M
	if 4294967176 < u(aj) {
		C = aj
		goto g
	}
	bg = Fn65803(m, l4, l9, j, A, l9+108, 1140)
	a = m.M
	if u(bg) < 4294967177 {
		goto ap
	}
	bh = bg
aq:
	C = bh
	goto g
C:
	a5 = Fn65803(m, l4, a0, 28, a1, l9, l10)
	a = m.M
	if u(a5) < 4294967177 {
		goto ar
	}
	a6 = a5
as:
	e = a6
	goto b
F:
	base.MemoryCopy(m, l4, l3, i(772))
	e = 0
	goto b
D:
	a3 = 0
	*I(p.Add(a, v(u(l4))+4)) = a3
	*H(p.Add(a, u(l4))) = h(a3)
	a4 = j & 255
	*H(p.Add(a, v(u(l4))+2)) = h(a4)
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+a4<<3)), 8, 8))) = 0
	if a2 == 0 {
		e = -70
		goto b
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bT)
	e = 1
	goto b
ar:
	a6 = 0
	goto as
ae:
	ad = a7
	goto af
ag:
	af = a9
	goto ah
ai:
	ag = ad
	goto aj
ak:
	ah = ag
	goto al
am:
	A = ah
	goto an
ap:
	bh = aj
	goto aq
I:
	if l9&3 != 0 {
		D = -1
		goto h
	}
	if !(4096 <= u(l10)) {
		D = -66
		goto h
	}
	bW = Fn65810(m, l8, bi, l, l2, 0, l9)
	a = m.M
	D = bW
	goto h
L:
	br = 32 - base.I32_clz(l2)
	bs = 33 - base.I32_clz(q)
	if u(br) < u(bs) {
		goto at
	}
	an = bs
au:
	ao = l2 + -1
	bt = 29 - base.I32_clz(ao)
	if u(bt) < u(ak) {
		goto av
	}
	ap = ak
aw:
	if u(ap) < u(an) {
		goto ax
	}
	aq = ap
ay:
	bu = 5
	if u(bu) < u(aq) {
		goto az
	}
	ar = bu
aA:
	bv = 12
	if u(ar) < u(bv) {
		goto aB
	}
	E = bv
aC:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+l)), 0, 1))))
	bw = 2
	bx = l8 + bZ<<(uint(bw)%32)
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	if u(by) < u(bw) {
		as = l2
		goto aD
	}
	*I(p.Add(a, u(bx))) = by + -1
	as = ao
aD:
	bz = Fn65806(m, l9, E, l8, as, q, base.B2i32(2047 < u(as)))
	a = m.M
	if 4294967176 < u(bz) {
		F = bz
		goto i
	}
	at = Fn65804(m, am, bm, l9, q, E)
	a = m.M
	if 4294967176 < u(at) {
		F = at
		goto i
	}
	bA = Fn65803(m, k, l9, q, E, l9+108, 1140)
	a = m.M
	if u(bA) < 4294967177 {
		goto aE
	}
	bB = bA
aF:
	F = bB
	goto i
J:
	bp = Fn65803(m, k, bk, 52, bl, l9, l10)
	a = m.M
	if u(bp) < 4294967177 {
		goto aG
	}
	bq = bp
aH:
	f = bq
	goto c
M:
	base.MemoryCopy(m, k, bj, i(1452))
	f = 0
	goto c
K:
	bn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = bn
	*H(p.Add(a, u(k))) = h(bn)
	bo = q & 255
	*H(p.Add(a, v(u(k))+2)) = h(bo)
	*J(p.Add(a, base.MemoryEA(m, v(u(k+bo<<3)), 8, 8))) = 0
	if bm == 0 {
		f = -70
		goto c
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(bY)
	f = 1
	goto c
aG:
	bq = 0
	goto aH
at:
	an = br
	goto au
av:
	ap = bt
	goto aw
ax:
	aq = an
	goto ay
az:
	ar = aq
	goto aA
aB:
	E = ar
	goto aC
aE:
	bB = at
	goto aF
}
func Fn65803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, f, E, F, c, W, X, G, Y, Z, g, aa, k, ab, q, aG i
	var ac, ad, n, r, K, L, ae, af, aH, aI, s, ag, ah, ai, aJ, aj i
	var N, o, ak, al, O, am, an, t, ao, ap, aq, w, x, P, Q, ar i
	var as, at, y, R, au, aK, aL, av, z, aM, A, aw, ax, aN, aO, ay i
	var az, aA, aB, aC, S, e, l, U, C, aD, V, aE i
	var aF, D j
	d = l2
	f = l3
	aF = 1
	E = d + 2
	if !(v((aF<<(uint(base.I64_extend_i32_u(f))%64)+base.I64_extend_i32_u(E))<<(uint(aF)%64)&-4+8) <= v(base.I64_extend_i32_u(l5))) {
		return -44
	}
	F = 1
	c = F << (uint(f) % 32)
	W = 3
	X = i(u(c) >> (uint(F) % 32))
	G = i(u(c)>>(uint(W)%32)) + X + W
	Y = l0 + 4
	if f != 0 {
		goto b
	}
	Z = F
c:
	g = i(j(c) + j(i(-1)))
	aa = 1
	k = l4 + d<<(uint(aa)%32) + 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(d)
	*H(p.Add(a, u(l0))) = h(f)
	ab = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))) = h(ab)
	q = d + aa
	if q != 0 {
		goto d
	}
	aG = i(j(c) + j(i(1)))
	*H(p.Add(a, u(l4))) = h(aG)
e:
	as = 1
	at = 0
	y = at
	R = at
f:
	au = l4 + i(j(c)+j(d<<(uint(as)%32))) + R
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+y&g)), 0, 1))) = b(aK)
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+(y+G)&g)), 0, 1))) = b(aL)
	av = R + 2
	if u(av) < u(c) {
		y = (y + G<<(uint(as)%32)) & g
		R = av
		goto f
	}
g:
	z = 0
h:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+z)), 0, 1))))
	A = 1
	aw = l4 + aM<<(uint(A)%32)
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	aN = ax + A
	*H(p.Add(a, u(aw))) = h(aN)
	aO = i(j(c) + j(z))
	*H(p.Add(a, base.MemoryEA(m, v(u(Y+ax<<(uint(A)%32))), 0, 2))) = h(aO)
	ay = z + A
	if c != ay {
		z = ay
		goto h
	}
	az = 1
	if u(az) < u(q) {
		goto i
	}
	aA = az
j:
	aB = f<<16 - c
	aC = aA
	S = l1
	e = Y + Z<<2
	l = 0
k:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	switch U {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if U != 65535 {
		goto n
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = aB
	V = l + 1
a:
	aE = aC + -1
	if aE != 0 {
		aC = aE
		S = S + 2
		e = e + 8
		l = V
		goto k
	}
	return 0
b:
	Z = X
	goto c
d:
	ac = 2
	if u(ac) < u(E) {
		goto o
	}
	ad = ac
p:
	n = l4
	r = g
	K = ab
	L = l1
q:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if af != 65535 {
		goto r
	}
	aH = ae + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 2))) = h(aH)
	*B(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 1))) = b(K)
	s = r + -1
s:
	ag = 2
	ah = K + 1
	if ad+-1 != ah {
		n = n + ag
		r = s
		K = ah
		L = L + ag
		goto q
	}
	ai = 1
	aJ = i(j(c) + j(ai))
	*H(p.Add(a, base.MemoryEA(m, v(u(l4+q<<(uint(ai)%32))), 0, 2))) = h(aJ)
	if s == g {
		goto t
	}
	aj = 0
	N = aj
	o = aj
u:
	ak = 1
	al = i(*T(p.Add(a, base.MemoryEA(m, v(u(l1+o<<(uint(ak)%32))), 0, 2))))
	if al < ak {
		ap = N
		goto v
	}
	O = N
	am = 0
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(k+O)), 0, 1))) = b(o)
	an = O
x:
	t = (an + G) & g
	if u(s) < u(t) {
		an = t
		goto x
	}
	ao = am + 1
	if ao != al {
		O = t
		am = ao
		goto w
	}
	ap = t
v:
	if base.B2i32(o == d) == 0 {
		N = ap
		o = o + 1
		goto u
	}
	goto g
o:
	ad = E
	goto p
r:
	aI = ae + af
	*H(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 2))) = h(aI)
	s = r
	goto s
t:
	aq = 0
	w = aq
	x = aq
	D = 0
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(i(j(k)+j(c))+x)), 0, 8))) = D
	P = i(*T(p.Add(a, base.MemoryEA(m, v(u(l1+w<<1)), 0, 2))))
	if P < 9 {
		goto z
	}
	Q = 8
A:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+i(j(c)+j(d<<1))+x+Q+4)), 0, 8))) = D
	ar = Q + 8
	if ar < P {
		Q = ar
		goto A
	}
z:
	if base.B2i32(w == d) == 0 {
		w = w + 1
		x = x + P
		D = D + 72340172838076673
		goto y
	}
	goto e
i:
	aA = q
	goto j
n:
	C = base.I32_extend16_s(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l - C
	aD = f + -31 + base.I32_clz(C+-1)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = aD<<16 - C<<(uint(aD)%32)
	V = l + C
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = aB + 65536
	V = l
	goto a
}
func Fn65825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var f, gX, ab, g, c3, c4, c5, c6, aP, c7, ac, ad, aQ, c8, c9, e i
	var aR, S, da, d, k, aS, db, gY, aT, dc, dd, de, df, T, aU, aV i
	var ae, gZ, dg, aW, aX, dh, g0, aY, di, dj, dk, dl, dm, aZ, a0, a1 i
	var a2, a3, dn, do, a4, af, g1, dp, a5, a6, g2, a7, dq, dr, ds, dt i
	var a8, g3, du, dv, g4, a9, ba, dw, bb, dx, dy, dz, bc, dA, dB, dC i
	var g5, bd, dD, dE, U, be, bf, ag, g6, dF, bg, bh, dG, g7, bi, dH i
	var dI, dJ, bj, bk, bl, bm, bn, dK, dL, bo, ah, g8, ai, bp, A, g9 i
	var bq, dM, dN, dO, dP, dQ, dR, dS, ha, dT, hb, br, dU, bs, dV, dW i
	var dX, dY, dZ, d0, d1, hc, bt, d2, d3, V, bu, bv, aj, hd, d4, bw i
	var bx, d5, he, by, d6, d7, d8, bz, bA, bB, bC, bD, d9, ea, bE, ak i
	var hf, al, bF, C, hg, bG, eb, ec, ed, ee, ef, eg, hh, eh, hi, bH i
	var ei, bI, ej, ek, el, em, en, eo, D, ep, eq, bJ, er, es, et, hj i
	var bK, bL, eu, bM, ev, ew, bN, bO, am, an, hk, bP, ex, ey, hl, bQ i
	var ez, eA, eB, eC, hm, bR, eD, eE, eF, eG, bS, bT, bU, ao, eH, eI i
	var eJ, bV, bW, bX, W, bY, eK, eL, hn, bZ, eM, eN, eO, ho, b0, eP i
	var eQ, eR, eS, b1, b2, eT, eU, hp, b3, eV, eW, eX, eY, eZ, hq, b4 i
	var b5, e0, b6, e1, e2, e3, e4, e5, b7, o, q, l, e6, e7, e8, b8 i
	var b9, E, e9, ap, r, s, fa, fb, F, fc, fd, fe, G, ff, aq, t i
	var X, ar, w, fg, fh, ca, fi, hr, fj, hs, fk, cb, fl, ht, hu, Y i
	var fm, cc, hv, hw, hx, as, hy, n, hz, hA, hB, J, fn, cd, hC, hD i
	var hE, hF, fo, hG, hH, x, fp, ce, fq, at, fr, fs, ft, au, fu, hI i
	var fv, hJ, fw, cf, fx, av, fy, fz, cg, hK, fA, hL, fB, ch, fC, aw i
	var fD, fE, fF, fG, ci, fH, hM, fI, ax, hN, Z, hO, fJ, c, fK, cj i
	var hP, fL, hQ, hR, fM, fN, ck, fO, K, ay, cl, fP, cm, cn, L, fQ i
	var fR, fS, fT, fU, N, co, fV, az, cp, hS, hT, fW, cq, fX, fY, aA i
	var aB, cr, cs, ct, hU, hV, fZ, hW, hX, aC, cu, cv, f0, cw, f1, f2 i
	var y, aD, f3, aa, aE, aF, cx, cy, z, aG, f4, hY, f5, f6, hZ, f7 i
	var h0, f8, cz, f9, h1, h2, cA, h3, ga, gb, gc, h4, cB, gd, cC, h5 i
	var cD, h6, ge, gf, cE, gg, aH, cF, h7, h8, gh, cG, aI, O, gi, gj i
	var gk, cH, gl, gm, cI, cJ, gn, h9, ia, gp, cK, gq, P, aJ, Q, gr i
	var cL, cM, ib, ic, gs, cN, gt, gu, aK, cO, cP, cQ, aL, id, ie, ig i
	var ih, aM, cR, cS, gv, cT, gw, gx, gy, gz, gA, gB, gC, cU, cV, ii i
	var gD, cW, gE, cX, ij, gF, gG, cY, gH, cZ, ik, gI, gJ, c0, gK, c1 i
	var gL, gM, gN, gO, c2, gP, R, gQ, gR, gS, aN, gT, gU, gV, gW, il i
	var aO i
	f = l3
	if l13 == 0 {
		ab = 3
		goto s
	}
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = gX
s:
	g = l10 + 3
	c3 = l11 + -3
	c4 = l10 + l11
	c5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l15)), 0, 4))) = c5
	if l5 == c5 {
		goto e
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch c6 {
	case 0:
		goto e
	case 1:
		goto t
	default:
	}
	if l13 != 0 {
		goto u
	}
	aP = 0
v:
	if u(l5) < u(1024-aP) {
		goto w
	}
	c7 = 4
x:
	ac = c7 + base.B2i32(u(16384-aP) <= u(l5))
	ad = g + ac
	aQ = 0
	if l13 == aQ {
		e = ad
		aR = aQ
		goto g
	}
	if c6 != 2 {
		e = ad
		aR = aQ
		goto g
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if c8 == 0 {
		goto y
	}
	base.MemoryCopy(m, ad, l1+4, c8)
y:
	c9 = *I(p.Add(a, v(u(l1))+132))
	e = ad + c9
	aR = c9
g:
	S = c4 - e
	if ac != 3 {
		goto z
	}
	da = 0
	if u(S) < 8 {
		b9 = da
		goto h
	}
	d = l0 + 4
	k = e + S + -4
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u(S) < u(i(u(aS*l5)>>3)+8) {
		goto A
	}
	if u(aS) < 12 {
		goto B
	}
A:
	if l5&-2147483647 == 1 {
		goto C
	}
	T = l5
	aU = 0
	aV = 0
	ae = e
D:
	if T&3 == 0 {
		aZ = T
		a0 = aU
		a1 = aV
		a2 = ae
		goto E
	}
	gZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+T+-1)), 0, 1))))
	dg = 2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d+gZ<<(uint(dg)%32))), 0, 4)))
	aX = 255
	dh = T + -2
	g0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+dh)), 0, 1))))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d+g0<<(uint(dg)%32))), 0, 4)))
	di = i(u(i(u(aU)>>(uint(aW&aX)%32))|aW)>>(uint(aY&aX)%32)) | aY&-256
	dj = aW + aV + aY
	dk = dj & aX
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = i(u(di) >> (uint(32-dk) % 32))
	dl = ae + i(u(dk)>>3)
	if u(k) < u(dl) {
		goto F
	}
	dm = dl
G:
	aZ = dh
	a0 = di
	a1 = dj & 7
	a2 = dm
E:
	if aZ < 1 {
		o = a0
		q = a1
		l = a2
		goto a
	}
	a3 = aZ + 4
	dn = a0
	do = a1
	a4 = a2
H:
	af = l4 + a3
	g1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-5)), 0, 1))))
	dp = 2
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+g1<<(uint(dp)%32))), 0, 4)))
	a6 = 255
	g2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-6)), 0, 1))))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d+g2<<(uint(dp)%32))), 0, 4)))
	dq = i(u(i(u(dn)>>(uint(a5&a6)%32))|a5)>>(uint(a7&a6)%32)) | a7&-256
	dr = a5 + do + a7
	ds = dr & a6
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = i(u(dq) >> (uint(32-ds) % 32))
	dt = a4 + i(u(ds)>>3)
	if u(k) < u(dt) {
		goto I
	}
	a8 = dt
J:
	g3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-7)), 0, 1))))
	du = 2
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(d+g3<<(uint(du)%32))), 0, 4)))
	g4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-8)), 0, 1))))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d+g4<<(uint(du)%32))), 0, 4)))
	ba = 255
	dw = a9 + dv
	bb = i(u(dv)>>(uint(a9&ba)%32)) | a9&-256 | i(u(dq)>>(uint(dw&ba)%32))
	dx = dw + dr&7
	dy = dx & ba
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = i(u(bb) >> (uint(32-dy) % 32))
	dz = a8 + i(u(dy)>>3)
	if u(k) < u(dz) {
		goto K
	}
	bc = dz
L:
	dA = dx & 7
	dB = a3 + -4
	if 4 < u(dB) {
		a3 = dB
		dn = bb
		do = dA
		a4 = bc
		goto H
	}
	o = bb
	q = dA
	l = bc
a:
	e6 = q + -2147483647
	e7 = e6 & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = i(u(i(u(o)>>1)|-2147483648) >> (uint(32-e7) % 32))
	e8 = l + i(u(e7)>>3)
	if u(k) < u(e8) {
		goto M
	}
	b8 = e8
N:
	if u(k) <= u(b8) {
		b9 = da
		goto h
	}
	b9 = base.B2i32(e6&7 != 0) - e + b8
h:
	ar = b9
O:
	if 4294967175 < u(ar+-1) {
		goto f
	}
	w = ar + aR
	if l13 != 0 {
		goto P
	}
	if u(l5) <= u(w) {
		goto e
	}
P:
	if 1023 < u(w) {
		goto Q
	}
	fg = 3
R:
	if u(fg+base.B2i32(16383 < u(w))) <= u(ac) {
		goto S
	}
e:
	if 31 < u(l5) {
		goto T
	}
	fh = 1
U:
	ca = fh + base.B2i32(4095 < u(l5))
	fi = ca + l5
	if u(c3) < u(fi) {
		fk = -70
		goto V
	}
	switch ca + -1 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	}
	hr = l5 << 3
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(hr)
i:
	if l5 == 0 {
		goto Y
	}
	base.MemoryCopy(m, g+ca, l4, l5)
Y:
	fk = fi
V:
	Y = fk
Z:
	if u(Y) <= 4294967176 {
		goto aa
	}
	return Y
f:
	return 0
j:
	hy = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l16)), 0, 4))) = 0
	if 4 <= c3-as {
		goto ab
	}
	return -70
t:
	if 31 < u(l5) {
		goto ac
	}
	fm = 1
ad:
	cc = fm + base.B2i32(4095 < u(l5))
	switch cc + -1 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	}
	hv = l5<<3 | 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(hv)
k:
	hx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+cc)), 0, 1))) = b(hx)
	as = cc + 1
	goto j
S:
	cb = l5 << 4
	switch ac + -3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	fl = ab + cb + w<<14
	*H(p.Add(a, base.MemoryEA(m, v(u(l10)), 3, 2))) = h(fl)
	ht = i(u(fl) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 5, 1))) = b(ht)
l:
	*I(p.Add(a, u(l15))) = 1
	Y = e + ar - g
	goto Z
u:
	aP = 200
	goto v
w:
	c7 = 3
	goto x
z:
	E = 0
	if u(S) < 17 {
		t = E
		goto b
	}
	if u(l5) < 12 {
		t = E
		goto b
	}
	e9 = e + 6
	ap = S + -6
	r = i(u(l5+3) >> 2)
	s = Fn65791(m, e9, ap, l4, r, l0)
	a = m.M
	if u(s) <= 4294967176 {
		goto ai
	}
	X = s
c:
	ar = X
	goto O
B:
	switch aS + -8 {
	case 0, 1, 2:
		goto aj
	case 3:
		goto ak
	default:
	}
	D = base.I32_rem_s(l5, i(3))
	if 1 <= D {
		goto al
	}
	ep = 0
	bN = ep
	bO = ep
	am = e
	an = l5
am:
	hk = base.I32_rem_s(an, i(6))
	if hk == 0 {
		bS = bN
		bT = bO
		bU = am
		ao = an
		goto an
	}
	bP = 0
	ex = bN
	ey = bO
ao:
	hl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+(D^-1+(l5+D>>31&D))+bP)), 0, 1))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d+hl<<2)), 0, 4)))
	ez = i(u(ex)>>(uint(bQ&255)%32)) | bQ
	eA = bQ + ey
	eB = bP + -1
	if eB != -2 {
		bP = eB
		ex = ez
		ey = eA
		goto ao
	}
	eC = an + -3
	hm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+eC)), 0, 1))))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d+hm<<2)), 0, 4)))
	eD = 255
	eE = i(u(ez)>>(uint(bR&eD)%32)) | bR
	eF = bR + eA
	eG = eF & eD
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = i(u(eE) >> (uint(32-eG) % 32))
	bS = eE
	bT = eF & 7
	bU = am + i(u(eG)>>3)
	ao = eC
an:
	if ao < 1 {
		o = bS
		q = bT
		l = bU
		goto a
	}
	eH = ao + l4
	eI = bS
	eJ = bT
	bV = bU
	bW = eH + -4
	bX = eH + -1
	W = ao
ap:
	bY = 0
	eK = eI
	eL = eJ
aq:
	hn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX+bY)), 0, 1))))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(d+hn<<2)), 0, 4)))
	eM = i(u(eK)>>(uint(bZ&255)%32)) | bZ
	eN = bZ + eL
	eO = bY + -1
	if eO != -2 {
		bY = eO
		eK = eM
		eL = eN
		goto aq
	}
	ho = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+l4+-3)), 0, 1))))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(d+ho<<2)), 0, 4)))
	eP = 255
	eQ = i(u(eM)>>(uint(b0&eP)%32)) | b0
	eR = b0 + eN
	eS = eR & eP
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4))) = i(u(eQ) >> (uint(32-eS) % 32))
	b1 = 0
	b2 = b1
	eT = b1
	eU = b1
ar:
	hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW+b2)), 0, 1))))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d+hp<<2)), 0, 4)))
	eV = i(u(eU)>>(uint(b3&255)%32)) | b3
	eW = b3 + eT
	eX = b2 + -1
	if eX != -2 {
		b2 = eX
		eT = eW
		eU = eV
		goto ar
	}
	eY = 3
	eZ = bV + i(u(eS)>>(uint(eY)%32))
	hq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+-6+W)), 0, 1))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+hq<<2)), 0, 4)))
	b5 = 255
	e0 = b4 + eW
	b6 = i(u(eV)>>(uint(b4&b5)%32)) | i(u(eQ)>>(uint(e0&b5)%32)) | b4
	e1 = 7
	e2 = e0 + eR&e1
	e3 = e2 & b5
	*I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 4))) = i(u(b6) >> (uint(32-e3) % 32))
	e4 = e2 & e1
	e5 = eZ + i(u(e3)>>(uint(eY)%32))
	b7 = -6
	if 6 < W {
		eI = b6
		eJ = e4
		bV = e5
		bW = bW + b7
		bX = bX + b7
		W = W + b7
		goto ap
	}
	o = b6
	q = e4
	l = e5
	goto a
C:
	db = l5 + -1
	gY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+db)), 0, 1))))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d+gY<<2)), 0, 4)))
	dc = aT & -256
	dd = aT & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = i(u(dc) >> (uint(32-dd) % 32))
	de = e + i(u(dd)>>3)
	if u(k) < u(de) {
		goto as
	}
	df = de
at:
	T = db
	aU = dc
	aV = aT & 7
	ae = df
	goto D
as:
	df = k
	goto at
F:
	dm = k
	goto G
I:
	a8 = k
	goto J
K:
	bc = k
	goto L
aj:
	if l5&-2147483647 == 1 {
		goto au
	}
	V = l5
	bu = 0
	bv = 0
	aj = e
av:
	if V&3 == 0 {
		bz = V
		bA = bu
		bB = bv
		bC = aj
		goto aw
	}
	hd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+V+-1)), 0, 1))))
	d4 = 2
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d+hd<<(uint(d4)%32))), 0, 4)))
	bx = 255
	d5 = V + -2
	he = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+d5)), 0, 1))))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d+he<<(uint(d4)%32))), 0, 4)))
	d6 = i(u(i(u(bu)>>(uint(bw&bx)%32))|bw)>>(uint(by&bx)%32)) | by
	d7 = bw + bv + by
	d8 = d7 & bx
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = i(u(d6) >> (uint(32-d8) % 32))
	bz = d5
	bA = d6
	bB = d7 & 7
	bC = aj + i(u(d8)>>3)
aw:
	if bz < 1 {
		o = bA
		q = bB
		l = bC
		goto a
	}
	bD = bz + 4
	d9 = bA
	ea = bB
	bE = bC
ax:
	ak = l4 + bD
	hf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-5)), 0, 1))))
	al = 2
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(d+hf<<(uint(al)%32))), 0, 4)))
	C = 255
	hg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-6)), 0, 1))))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d+hg<<(uint(al)%32))), 0, 4)))
	eb = i(u(i(u(d9)>>(uint(bF&C)%32))|bF)>>(uint(bG&C)%32)) | bG
	ec = 32
	ed = bF + ea + bG
	ee = ed & C
	*I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4))) = i(u(eb) >> (uint(ec-ee) % 32))
	ef = 3
	eg = bE + i(u(ee)>>(uint(ef)%32))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-7)), 0, 1))))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(d+hh<<(uint(al)%32))), 0, 4)))
	hi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-8)), 0, 1))))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d+hi<<(uint(al)%32))), 0, 4)))
	ei = bH + eh
	bI = i(u(eh)>>(uint(bH&C)%32)) | i(u(eb)>>(uint(ei&C)%32)) | bH
	ej = 7
	ek = ei + ed&ej
	el = ek & C
	*I(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 4))) = i(u(bI) >> (uint(ec-el) % 32))
	em = ek & ej
	en = eg + i(u(el)>>(uint(ef)%32))
	eo = bD + -4
	if 4 < u(eo) {
		bD = eo
		d9 = bI
		ea = em
		bE = en
		goto ax
	}
	o = bI
	q = em
	l = en
	goto a
ak:
	if l5&-2147483647 == 1 {
		goto ay
	}
	U = l5
	be = 0
	bf = 0
	ag = e
az:
	if U&3 == 0 {
		bj = U
		bk = be
		bl = bf
		bm = ag
		goto aA
	}
	g6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+U+-1)), 0, 1))))
	dF = 2
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d+g6<<(uint(dF)%32))), 0, 4)))
	bh = 255
	dG = U + -2
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+dG)), 0, 1))))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d+g7<<(uint(dF)%32))), 0, 4)))
	dH = i(u(i(u(be)>>(uint(bg&bh)%32))|bg)>>(uint(bi&bh)%32)) | bi&-256
	dI = bg + bf + bi
	dJ = dI & bh
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = i(u(dH) >> (uint(32-dJ) % 32))
	bj = dG
	bk = dH
	bl = dI & 7
	bm = ag + i(u(dJ)>>3)
aA:
	if bj < 1 {
		o = bk
		q = bl
		l = bm
		goto a
	}
	bn = bj + 4
	dK = bk
	dL = bl
	bo = bm
aB:
	ah = l4 + bn
	g8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+-5)), 0, 1))))
	ai = 2
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d+g8<<(uint(ai)%32))), 0, 4)))
	A = 255
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+-6)), 0, 1))))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d+g9<<(uint(ai)%32))), 0, 4)))
	dM = -256
	dN = i(u(i(u(dK)>>(uint(bp&A)%32))|bp)>>(uint(bq&A)%32)) | bq&dM
	dO = 32
	dP = bp + dL + bq
	dQ = dP & A
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4))) = i(u(dN) >> (uint(dO-dQ) % 32))
	dR = 3
	dS = bo + i(u(dQ)>>(uint(dR)%32))
	ha = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+-7)), 0, 1))))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(d+ha<<(uint(ai)%32))), 0, 4)))
	hb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+-8)), 0, 1))))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d+hb<<(uint(ai)%32))), 0, 4)))
	dU = br + dT
	bs = i(u(dT)>>(uint(br&A)%32)) | br&dM | i(u(dN)>>(uint(dU&A)%32))
	dV = 7
	dW = dU + dP&dV
	dX = dW & A
	*I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4))) = i(u(bs) >> (uint(dO-dX) % 32))
	dY = dW & dV
	dZ = dS + i(u(dX)>>(uint(dR)%32))
	d0 = bn + -4
	if 4 < u(d0) {
		bn = d0
		dK = bs
		dL = dY
		bo = dZ
		goto aB
	}
	o = bs
	q = dY
	l = dZ
	goto a
ay:
	dC = l5 + -1
	g5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+dC)), 0, 1))))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d+g5<<2)), 0, 4)))
	dD = bd & -256
	dE = bd & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = i(u(dD) >> (uint(32-dE) % 32))
	U = dC
	be = dD
	bf = bd & 7
	ag = e + i(u(dE)>>3)
	goto az
au:
	d1 = l5 + -1
	hc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+d1)), 0, 1))))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d+hc<<2)), 0, 4)))
	d2 = bt & -256
	d3 = bt & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = i(u(d2) >> (uint(32-d3) % 32))
	V = d1
	bu = d2
	bv = bt & 7
	aj = e + i(u(d3)>>3)
	goto av
al:
	eq = 0
	bJ = l5 + l4 + -1
	er = eq
	es = eq
	et = D + 1
aC:
	hj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(d+hj<<2)), 0, 4)))
	bL = i(u(er)>>(uint(bK&255)%32)) | bK&-256
	eu = -1
	bM = bK + es
	ev = et + eu
	if 1 < u(ev) {
		bJ = bJ + eu
		er = bL
		es = bM
		et = ev
		goto aC
	}
	ew = bM & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = i(u(bL) >> (uint(32-ew) % 32))
	bN = bL
	bO = bM & 7
	am = e + i(u(ew)>>3)
	an = l5 - D
	goto am
M:
	b8 = k
	goto N
b:
	X = t
	goto c
ai:
	if u(s+-65536) < 4294901761 {
		t = E
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(s)
	fa = e9 + s
	fb = l4 + r
	F = Fn65791(m, fa, ap-s, fb, r, l0)
	a = m.M
	if !(u(F) <= 4294967176) {
		X = F
		goto c
	}
	if u(F+-65536) < 4294901761 {
		t = E
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))) = h(F)
	fc = fa + F
	fd = F + s
	fe = fb + r
	G = Fn65791(m, fc, ap-fd, fe, r, l0)
	a = m.M
	if !(u(G) <= 4294967176) {
		X = G
		goto c
	}
	if u(G+-65536) < 4294901761 {
		t = E
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(G)
	ff = fd + G
	aq = Fn65791(m, fc+G, ap-ff, fe+r, r*-3+l5, l0)
	a = m.M
	if !(u(aq) <= 4294967176) {
		X = aq
		goto c
	}
	if u(aq+-65536) < 4294901761 {
		t = E
		goto b
	}
	t = ff + aq + 6
	goto b
Q:
	fg = 4
	goto R
T:
	fh = 2
	goto U
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l5<<4 | 12
	goto i
W:
	fj = 4
	hs = l5<<(uint(fj)%32) | fj
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(hs)
	goto i
ah:
	hu = i(u(w) >> 10)
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 7, 1))) = b(hu)
	*I(p.Add(a, v(u(l10))+3)) = ab + cb + w<<22 + 12
	goto l
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ab + cb + w<<18 + 8
	goto l
aa:
	if Y == 0 {
		goto f
	}
	as = Y
	goto j
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l5<<4 | 13
	goto k
ae:
	hw = l5<<4 | 5
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(hw)
	goto k
ac:
	fm = 2
	goto ad
ab:
	n = g + as
	if u(f) < 128 {
		goto aD
	}
	if 32511 < u(f) {
		goto aE
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(f)
	hz = i(u(f)>>8) | 128
	*B(p.Add(a, u(n))) = b(hz)
	J = n + 2
m:
	fn = base.B2i32(25 < u(hy))
	cd = J + 1
	if l14 == 0 {
		goto aF
	}
	hC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	hD = *I(p.Add(a, v(u(l1))+136))
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	hF = hC<<4 + hD<<6 + hE<<2
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(hF)
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 284, 4)))
	if fo == 0 {
		goto aG
	}
	base.MemoryCopy(m, cd, l1+148, fo)
aG:
	hG = *I(p.Add(a, v(u(l1))+284))
	x = cd + hG
aH:
	fp = c4 - x
	if u(fp) < 5 {
		R = -70
		goto n
	}
	ce = l0 + 1808
	fq = 1
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+1804)), 0, 2))))
	if at != 0 {
		goto aI
	}
	fr = fq
aJ:
	fs = ce + fr<<2
	ft = -1
	au = f + ft
	fu = l7 + au
	hI = i(*B(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 1))))
	fv = fs + hI<<3
	hJ = *I(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(fv)), 4, 4)))
	cf = l0 + 1036
	fx = 1
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+1032)), 0, 2))))
	if av != 0 {
		goto aK
	}
	fy = fx
aL:
	fz = cf + fy<<2
	cg = l8 + au
	hK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	fA = fz + hK<<3
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 0, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 4, 4)))
	ch = l0 + 3260
	fC = 1
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+3256)), 0, 2))))
	if aw != 0 {
		goto aM
	}
	fD = fC
aN:
	fE = 2
	fF = ch + fD<<(uint(fE)%32)
	fG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6+au)), 0, 1))))
	ci = 3
	fH = fF + fG<<(uint(ci)%32)
	hM = *I(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 4)))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(fH)), 4, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(fG)), 14727200, 1))))
	hN = *I(p.Add(a, base.MemoryEA(m, v(u(ax<<(uint(fE)%32))), 14727312, 4)))
	Z = l2 + au<<(uint(ci)%32)
	hO = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 2))))
	fJ = hN & hO
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = fJ
	c = x + fp + -4
	fK = x + i(u(ax)>>(uint(ci)%32))
	if u(c) < u(fK) {
		goto aO
	}
	cj = fK
aP:
	hP = i(*B(p.Add(a, u(fu))))
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(hP)), 14727248, 1))))
	hQ = *I(p.Add(a, base.MemoryEA(m, v(u(fL<<2)), 14727312, 4)))
	hR = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 6, 2))))
	fM = ax & 7
	fN = i(j(hQ&hR<<(uint(fM)%32)) | j(i(u(fJ)>>(uint(ax&248)%32))))
	*I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4))) = fN
	ck = fM + fL
	fO = cj + i(u(ck)>>3)
	if u(c) < u(fO) {
		goto aQ
	}
	K = fO
aR:
	ay = i(u(fN) >> (uint(ck&504) % 32))
	cl = 32768
	fP = fI + cl
	cm = -65536
	cn = 16
	L = 1
	fQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ch+(fP&cm-fI)>>(uint(i(u(fP)>>(uint(cn)%32)))%32)<<(uint(L)%32)+hM<<(uint(L)%32))), 0, 2))))
	fR = fB + cl
	fS = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf+(fR&cm-fB)>>(uint(i(u(fR)>>(uint(cn)%32)))%32)<<(uint(L)%32)+hL<<(uint(L)%32))), 0, 2))))
	fT = fw + cl
	fU = i(*H(p.Add(a, base.MemoryEA(m, v(u(ce+(fT&cm-fw)>>(uint(i(u(fT)>>(uint(cn)%32)))%32)<<(uint(L)%32)+hJ<<(uint(L)%32))), 0, 2))))
	N = ck & 7
	if fn == 0 {
		goto aS
	}
	co = 24
	fV = 0
	az = i(*B(p.Add(a, u(cg))))
	if u(co) <= u(az) {
		goto aT
	}
	aA = az
	aB = N
	cr = K
	cs = fV
	ct = ay
o:
	hU = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 14727312, 4)))
	hV = *I(p.Add(a, u(Z)))
	aC = aB + aA
	cu = cr
	cv = i(j(hU&i(u(hV)>>(uint(cs)%32))<<(uint(aB)%32)) | j(ct))
aU:
	*I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4))) = cv
	f0 = cu + i(u(aC)>>3)
	if u(c) < u(f0) {
		goto aV
	}
	cw = f0
aW:
	f1 = aC & 7
	f2 = i(u(cv) >> (uint(aC&504) % 32))
	if u(f) < 2 {
		gz = fQ
		gA = f2
		gB = fS
		gC = fU
		cU = cw
		cV = f1
		goto aX
	}
	y = f<<3 + l2 + -16
	aD = fQ
	f3 = f2
	aa = f + -2
	aE = fS
	aF = fU
	cx = cw
	cy = f1
aY:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8+aa)), 0, 1))))
	aG = 3
	f4 = fz + z<<(uint(aG)%32)
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 4)))
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7+aa)), 0, 1))))
	f6 = fs + f5<<(uint(aG)%32)
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(f6)), 0, 4)))
	f7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6+aa)), 0, 1))))
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(f4)), 4, 4)))
	f8 = 16
	cz = i(u(h0+aE) >> (uint(f8) % 32))
	f9 = 2
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(cz<<(uint(f9)%32))), 14727312, 4)))
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(f6)), 4, 4)))
	cA = i(u(h2+aF) >> (uint(f8) % 32))
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(cA<<(uint(f9)%32))), 14727312, 4)))
	ga = cz + cy
	gb = i(j(i(j(h1&aE<<(uint(cy)%32))|j(f3))) | j(h3&aF<<(uint(ga)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4))) = gb
	gc = fF + f7<<(uint(aG)%32)
	h4 = *I(p.Add(a, base.MemoryEA(m, v(u(gc)), 0, 4)))
	cB = cA + ga
	gd = cx + i(u(cB)>>(uint(aG)%32))
	if u(c) < u(gd) {
		goto aZ
	}
	cC = gd
a0:
	h5 = *I(p.Add(a, base.MemoryEA(m, v(u(gc)), 4, 4)))
	cD = i(u(h5+aD) >> 16)
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(cD<<2)), 14727312, 4)))
	ge = cB & 7
	gf = i(j(h6&aD<<(uint(ge)%32)) | j(i(u(gb)>>(uint(cB&262136)%32))))
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4))) = gf
	cE = cD + ge
	gg = cC + i(u(cE)>>3)
	if u(c) < u(gg) {
		goto a1
	}
	aH = gg
a2:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f7)), 14727200, 1))))
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(cF<<2)), 14727312, 4)))
	h8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 2))))
	gh = cE & 7
	cG = i(j(h7&h8<<(uint(gh)%32)) | j(i(u(gf)>>(uint(cE&131064)%32))))
	aI = gh + cF
	O = 1
	gi = i(*H(p.Add(a, base.MemoryEA(m, v(u(ce+i(u(aF)>>(uint(cA)%32))<<(uint(O)%32)+hZ<<(uint(O)%32))), 0, 2))))
	gj = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf+i(u(aE)>>(uint(cz)%32))<<(uint(O)%32)+hY<<(uint(O)%32))), 0, 2))))
	gk = i(*H(p.Add(a, base.MemoryEA(m, v(u(ch+i(u(aD)>>(uint(cD)%32))<<(uint(O)%32)+h4<<(uint(O)%32))), 0, 2))))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f5)), 14727248, 1))))
	if 25 <= u(cH+cF) {
		goto a3
	}
	cI = aH
	cJ = aI
	gn = cG
a4:
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(cH<<2)), 14727312, 4)))
	ia = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 2))))
	gp = i(j(h9&ia<<(uint(cJ)%32)) | j(gn))
	*I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4))) = gp
	cK = cJ + cH
	gq = cI + i(u(cK)>>3)
	if u(c) < u(gq) {
		goto a5
	}
	P = gq
a6:
	aJ = i(u(gp) >> (uint(cK&1016) % 32))
	Q = cK & 7
	if fn == 0 {
		goto a7
	}
	gr = 0
	if 24 <= u(z) {
		goto a8
	}
	aK = z
	cO = aJ
	cP = gr
	cQ = P
	aL = Q
p:
	id = *I(p.Add(a, base.MemoryEA(m, v(u(aK<<2)), 14727312, 4)))
	ie = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aM = aL + aK
	cR = i(j(id&i(u(ie)>>(uint(cP)%32))<<(uint(aL)%32)) | j(cO))
	cS = cQ
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4))) = cR
	gv = cS + i(u(aM)>>3)
	if u(c) < u(gv) {
		goto ba
	}
	cT = gv
bb:
	gw = aM & 7
	gx = i(u(cR) >> (uint(aM&504) % 32))
	gy = aa + -1
	if u(gy) < u(f) {
		y = y + -8
		aD = gk
		f3 = gx
		aa = gy
		aE = gj
		aF = gi
		cx = cT
		cy = gw
		goto aY
	}
	gz = gk
	gA = gx
	gB = gj
	gC = gi
	cU = cT
	cV = gw
aX:
	ii = *I(p.Add(a, base.MemoryEA(m, v(u(at<<2)), 14727312, 4)))
	gD = i(j(ii&gC<<(uint(cV)%32)) | j(gA))
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = gD
	cW = cV + at
	gE = cU + i(u(cW)>>3)
	if u(c) < u(gE) {
		goto bc
	}
	cX = gE
bd:
	ij = *I(p.Add(a, base.MemoryEA(m, v(u(av<<2)), 14727312, 4)))
	gF = cW & 7
	gG = i(j(i(u(gD)>>(uint(cW&131064)%32))) | j(ij&gB<<(uint(gF)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4))) = gG
	cY = gF + av
	gH = cX + i(u(cY)>>3)
	if u(c) < u(gH) {
		goto be
	}
	cZ = gH
bf:
	ik = *I(p.Add(a, base.MemoryEA(m, v(u(aw<<2)), 14727312, 4)))
	gI = cY & 7
	gJ = i(j(i(u(gG)>>(uint(cY&131064)%32))) | j(ik&gz<<(uint(gI)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4))) = gJ
	c0 = gI + aw
	gK = cZ + i(u(c0)>>3)
	if u(c) < u(gK) {
		goto bg
	}
	c1 = gK
bh:
	gL = 1
	gM = c0 & 7
	*I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4))) = i(j(i(u(gJ)>>(uint(c0&131064)%32))) | j(gL<<(uint(gM)%32)))
	gN = gM + gL
	gO = c1 + i(u(gN)>>3)
	if u(c) < u(gO) {
		goto bi
	}
	c2 = gO
bj:
	if u(c) <= u(c2) {
		goto bk
	}
	gP = c2 + base.B2i32(gN&7 != 0) - x
	if gP != 0 {
		R = gP
		goto n
	}
bk:
	R = -70
n:
	if 4294967176 < u(R) {
		aO = R
		goto d
	}
	if l14 == 0 {
		goto q
	}
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 4)))
	if gQ == 0 {
		goto q
	}
	if u(gQ+R) < 4 {
		goto f
	}
q:
	gR = x + R
	gS = 0
	if gR-J < 4 {
		aO = gS
		goto d
	}
	*I(p.Add(a, u(l16))) = 1
	aN = gR - n
	if u(aN) <= 4294967176 {
		goto bl
	}
	return aN
d:
	return aO
r:
	gU = 3
	gV = as + gT + gU
	gW = l17 + gV<<(uint(gU)%32) + -20
	*H(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 2))) = h(gW)
	il = i(u(gW) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 2, 1))) = b(il)
	aO = gV
	goto d
aD:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(f)
	if f == 0 {
		gT = 1
		goto r
	}
	J = n + 1
	goto m
aE:
	hA = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(hA)
	hB = f + -32512
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 2))) = h(hB)
	J = n + 3
	goto m
aF:
	hH = 252
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(hH)
	x = cd
	goto aH
aI:
	fr = fq << (uint(at+-1) % 32)
	goto aJ
aK:
	fy = fx << (uint(av+ft) % 32)
	goto aL
aM:
	fD = fC << (uint(aw+-1) % 32)
	goto aN
aO:
	cj = c
	goto aP
aQ:
	K = c
	goto aR
aS:
	fZ = i(*B(p.Add(a, u(cg))))
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(fZ<<2)), 14727312, 4)))
	hX = *I(p.Add(a, u(Z)))
	aC = N + fZ
	cu = K
	cv = i(j(hW&hX<<(uint(N)%32)) | j(ay))
	goto aU
aT:
	if az == 24 {
		aA = co
		aB = N
		cr = K
		cs = fV
		ct = ay
		goto o
	}
	cp = az + -24
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(cp<<2)), 14727312, 4)))
	hT = *I(p.Add(a, u(Z)))
	fW = i(j(hS&hT<<(uint(N)%32)) | j(ay))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = fW
	cq = cp + N
	fX = K + i(u(cq)>>3)
	if u(c) < u(fX) {
		goto bm
	}
	fY = fX
bn:
	aA = co
	aB = cq & 7
	cr = fY
	cs = cp
	ct = i(u(fW) >> (uint(cq&-8) % 32))
	goto o
bm:
	fY = c
	goto bn
aV:
	cw = c
	goto aW
aZ:
	cC = c
	goto a0
a1:
	aH = c
	goto a2
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = cG
	gl = aH + i(u(aI)>>3)
	if u(c) < u(gl) {
		goto bo
	}
	gm = gl
bp:
	cI = gm
	cJ = aI & 7
	gn = i(u(cG) >> (uint(aI&504) % 32))
	goto a4
bo:
	gm = c
	goto bp
a5:
	P = c
	goto a6
a7:
	ig = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 14727312, 4)))
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aM = Q + z
	cR = i(j(ig&ih<<(uint(Q)%32)) | j(aJ))
	cS = P
	goto a9
a8:
	cL = 24
	if z == cL {
		aK = cL
		cO = aJ
		cP = gr
		cQ = P
		aL = Q
		goto p
	}
	cM = z + -24
	ib = *I(p.Add(a, base.MemoryEA(m, v(u(cM<<2)), 14727312, 4)))
	ic = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	gs = i(j(ib&ic<<(uint(Q)%32)) | j(aJ))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = gs
	cN = Q + cM
	gt = P + i(u(cN)>>3)
	if u(c) < u(gt) {
		goto bq
	}
	gu = gt
br:
	aK = cL
	cO = i(u(gs) >> (uint(cN&-8) % 32))
	cP = cM
	cQ = gu
	aL = cN & 7
	goto p
bq:
	gu = c
	goto br
ba:
	cT = c
	goto bb
bc:
	cX = c
	goto bd
be:
	cZ = c
	goto bf
bg:
	c1 = c
	goto bh
bi:
	c2 = c
	goto bj
bl:
	if aN == 0 {
		aO = gS
		goto d
	}
	gT = aN
	goto r
}
func Fn66256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, c, bk, bl, k, bm, l, q, as, O, P, at, Q, au, R, z i
	var S, bn, av, aw, r, ax, T, U, ay, V, az, W, A, X, bo, s i
	var Y, C, n, bp, bq, aA, br, aB, aC, bs, bt, Z, aD, f, aE, bu i
	var aa, ab, bv, aF, bw, D, bx, ac, by, E, bz, aG, bA, bB, aH, bC i
	var d, ad, bD, ae, aI, aJ, aK, af, e, bE, F, aL, aM, aN, t, w i
	var aO, aP, aQ, aR, bF, aS, aT, aU, bG, bH, bI, bJ, aV, G, bK, bL i
	var bM, ag, ah, ai, aW, aX, x, aY, bN, bO, aZ, K, aj, a0, bP, bQ i
	var L, N, a1, bR, bS, a2, a3, a4, bT, g, ak, y, a5, al, o, a6 i
	var bU, a7, bV, am, a8, bW, a9, an, bX, ba, bb, bc, bd, ao, be, bf i
	var ap, bg, bY, bh i
	var aq, bi, ar, bZ, b0, b1, b2, b3, b4, b5, b6, b7 j
	bj = m.G0
	c = bj - 16
	m.G0 = c
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if bk == 0 {
		goto g
	}
	bl = *I(p.Add(a, u(l1)))
	l = bl
h:
	q = l1 + 4
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))))
	if as != 0 {
		goto i
	}
	S = 0
j:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if bn != 0 {
		s = l
		Y = S
		goto k
	}
	av = l
	aw = S
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(av+aw&255<<2+248)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	if ax != 0 {
		goto m
	}
	X = 0
n:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 7, 1))))
	if bo == 0 {
		av = r
		aw = X
		goto l
	}
	s = r
	Y = X
k:
	C = Y
	n = s
o:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	if C != bp {
		goto p
	}
	bq = i(*B(p.Add(a, v(u(n))+4)))
	aA = *I(p.Add(a, u(n)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 7, 1))))
	if br == 0 {
		C = bq
		n = aA
		goto o
	}
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_u(Y)<<32 | base.I64_extend_i32_u(s)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 7, 1))))
	if aD != 0 {
		d = s
		ad = aD
		goto r
	}
	f = c + 8
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 7, 1))))
	if bu == 0 {
		goto s
	}
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if -1 < ar {
		goto a
	}
	aa = base.I32_wrap_i64(ar)
t:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if bv != 0 {
		goto u
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 1))))
	*I(p.Add(a, u(f))) = ab
	*I(p.Add(a, v(u(f))+4)) = aF + -1
	if aF == 0 {
		aa = ab
		goto t
	}
a:
	bB = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = bB + 1
	aH = *I(p.Add(a, v(u(c))+8))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 7, 1))))
	d = aH
	ad = bC
r:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if ad&255 != 0 {
		goto v
	}
	ae = 10
w:
	aI = ae & 255
	if bD != aI {
		goto c
	}
	if 9 < u(aI) {
		goto x
	}
	aJ = ae << 1 & 254
	aK = 10
	if u(aJ) < u(aK) {
		goto y
	}
	af = aK
z:
	e = Fn66269(m, q, af*24|8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(af)
	F = 0
	*B(p.Add(a, v(u(e))+6)) = b(F)
	*H(p.Add(a, v(u(e))+4)) = h(F)
	*I(p.Add(a, u(e))) = e
	*I(p.Add(a, v(u(c))+8)) = e
	aL = i(*B(p.Add(a, v(u(d))+6)))
	if aL == F {
		aS = F
		goto A
	}
	aM = 8
	aN = aL * 24
	t = e + aM
	w = d + aM
B:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bZ
	aO = 16
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(w+aO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+aO)), 0, 8))) = b0
	aP = 8
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(w+aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+aP)), 0, 8))) = b1
	aQ = 24
	aR = aN + -24
	if aR != 0 {
		aN = aR
		t = t + aQ
		w = w + aQ
		goto B
	}
	bF = i(*B(p.Add(a, v(u(d))+6)))
	aS = bF
A:
	*B(p.Add(a, v(u(e))+6)) = b(aS)
	aT = 0
	*B(p.Add(a, v(u(d))+6)) = b(aT)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if aU == aT {
		goto C
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bG != 0 {
		goto b
	}
	a4 = (aU*24 + 15) & 16376
D:
	Fn9018(m, d, a4)
	a = m.M
b:
	*I(p.Add(a, u(l1))) = e
	*I(p.Add(a, v(u(l1))+8)) = e
c:
	g = *I(p.Add(a, v(u(c))+8))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	y = i(*B(p.Add(a, v(u(c))+12)))
	if u(ak) <= u(y) {
		a7 = ak
		goto E
	}
	a5 = 24
	al = (ak - y) & 255 * a5
F:
	o = g + y*a5 + al
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = b2
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = b3
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = b4
	a6 = al + -24
	if a6 != 0 {
		al = a6
		goto F
	}
	bU = i(*B(p.Add(a, v(u(g))+6)))
	a7 = bU
E:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	am = g + y*24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8))) = b5
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(a8+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(am+16)), 0, 8))) = b6
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 24, 4))) = bW
	a9 = 1
	an = a7 + a9
	*B(p.Add(a, v(u(g))+6)) = b(an)
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	if bX != 0 {
		goto e
	}
	ba = y + 1
	bb = an & 255
	if u(bb) <= u(ba) {
		goto e
	}
	bc = g + 248
	bd = bb
	ao = an
G:
	be = 2
	bf = ao + -1
	ap = bf & 255
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bc+ap<<(uint(be)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bc+bd<<(uint(be)%32))), 0, 4))) = bg
	*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 1))) = b(ao)
	if u(ba) < u(ap) {
		bd = ap
		ao = bf
		goto G
	}
e:
	b7 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b7
	bY = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = bY + 1
	bh = a9
H:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(bh)
	m.G0 = c + 16
	return
g:
	k = Fn66269(m, l1+4, 32)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 16777216
		*I(p.Add(a, u(k))) = k
		*I(p.Add(a, u(l1))) = k
		*I(p.Add(a, v(u(l1))+8)) = k
		l = k
		goto h
	}
d:
	return
i:
	O = 0
	P = as
I:
	at = 1
	Q = i(u(P+O) >> (uint(at) % 32))
	au = Fn66271(m, l+8+Q*24, l2)
	a = m.M
	if au != 0 {
		goto J
	}
	R = O
K:
	if au != 0 {
		goto L
	}
	z = Q
M:
	if R != z {
		O = R
		P = z
		goto I
	}
	S = z
	goto j
J:
	R = Q + at
	goto K
L:
	z = P
	goto M
m:
	T = 0
	U = ax
N:
	ay = 1
	V = i(u(U+T) >> (uint(ay) % 32))
	az = Fn66271(m, r+8+V*24, l2)
	a = m.M
	if az != 0 {
		goto O
	}
	W = T
P:
	if az != 0 {
		goto Q
	}
	A = V
R:
	if W != A {
		T = W
		U = A
		goto N
	}
	X = A
	goto n
O:
	W = V + ay
	goto P
Q:
	A = U
	goto R
p:
	aB = n + C*24 + 8
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 8)))
	if aq == bi {
		goto S
	}
	Z = base.B2i32(v(aq) < v(bi))
f:
	if Z != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = C
	*I(p.Add(a, u(l0))) = n
	bh = 0
	goto H
S:
	aC = *I(p.Add(a, u(l2)))
	if aC == 0 {
		Z = 0
		goto f
	}
	bs = *I(p.Add(a, u(aB)))
	bt = Fn9463(m, aC, bs, base.I32_wrap_i64(aq))
	a = m.M
	Z = i(u(bt) >> 31)
	goto f
s:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aE+bw<<2+248)), 0, 4)))
	*I(p.Add(a, u(f))) = D
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 7, 1))))
	if bx != 0 {
		aG = D
		goto T
	}
	ac = D
U:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 6, 1))))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ac+by<<2+248)), 0, 4)))
	*I(p.Add(a, u(f))) = E
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 7, 1))))
	if bz == 0 {
		ac = E
		goto U
	}
	aG = E
T:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 6, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = bA + -1
	goto a
u:
	*J(p.Add(a, u(f))) = ar
	goto a
v:
	ae = ad
	goto w
x:
	Fn66272(m, l1, c+8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	goto c
y:
	af = aJ
	goto z
C:
	bH = i(*B(p.Add(a, v(u(d))+6)))
	if bH != 0 {
		goto V
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bI != 0 {
		goto b
	}
	a4 = 296
	goto D
V:
	bJ = *I(p.Add(a, u(d)))
	aV = d
W:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aV+248)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 7, 1))))
	if bK == 0 {
		aV = G
		goto W
	}
	bL = *I(p.Add(a, u(G)))
	bM = i(*B(p.Add(a, v(u(G))+4)))
	ag = bL
	ah = bM
X:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ah<<2+248)), 0, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 7, 1))))
	if aW != 0 {
		aZ = ai
		K = ag
		aj = ah
		a0 = aW
		goto Y
	}
	aX = ai
Z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aX+248)), 0, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 7, 1))))
	if aY == 0 {
		aX = x
		goto Z
	}
	bN = *I(p.Add(a, u(x)))
	bO = i(*B(p.Add(a, v(u(x))+4)))
	aZ = x
	K = bN
	aj = bO
	a0 = aY
Y:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bP != 0 {
		goto aa
	}
	Fn9018(m, aZ, (a0*24+15)&16376)
	a = m.M
aa:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if u(aj) < u(bQ) {
		a2 = K
		a3 = aj
		goto ab
	}
	L = K
ac:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 1))))
	bR = *I(p.Add(a, u(q)))
	if bR != 0 {
		goto ad
	}
	Fn9018(m, L, 296)
	a = m.M
ad:
	if N == bJ {
		goto b
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 6, 1))))
	if u(bS) <= u(a1) {
		L = N
		goto ac
	}
	a2 = N
	a3 = a1
ab:
	ag = a2
	ah = a3 + 1
	goto X
}
func Fn66383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var ai u
	a := m.M
	var aj, f, ak, g, w, x, L, c, N, o, y, z, k, al, am, an i
	var O, ao, ap, aq, ar, l, as, P, Q, R, at, S, T, A, V, au i
	var W, av, X, Y, d, C, r, aw, D, Z, s, ax, aa, t, ay, az i
	var E, ab, aA, ac, F, G, aB, ad, aC, aD, K, q, e, aE, aF, aG i
	var aH, aI, ae, aJ, af, aK, aL, aM, aN, aO, aP, n i
	var aQ, aR, aS, ag, ah j
	_ = av
	aj = m.G0
	f = aj - 16
	m.G0 = f
	if l2 == 0 {
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	g = l2
	w = l2<<2 + l0 + -4
	x = ak
f:
	L = g + -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4+L<<2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch x {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		K = x
	}
c:
	if 1 < u(g) {
		g = L
		w = w + -4
		x = K
		goto f
	}
e:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	q = base.I32_wrap_i64(ah)
	switch base.I32_wrap_i64(j(v(ah) >> 32)) {
	default:
		n = q
	case 1:
		goto j
	case 2:
		goto k
	}
b:
	m.G0 = f + 16
	return n
h:
	aC = *I(p.Add(a, u(l4)))
	Fn66384(m, f+8, c, base.B2i32(g <= N), aC, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, u(l4))) = ag
	K = base.I32_wrap_i64(j(v(ag) >> 32))
	goto c
g:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = aA + l3
	if u(g) < 2 {
		n = c
		goto b
	}
	ac = g
	F = w
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(G))) = aB + l3
	ad = ac + -1
	if 1 < u(ad) {
		ac = ad
		F = F + -4
		goto l
	}
	n = G
	goto b
i:
	o = *I(p.Add(a, u(l4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	z = i(*B(p.Add(a, v(u(c))+10)))
	if u(y-z) < 6 {
		goto m
	}
	k = Fn9012(m, 36)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 4
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))))
	if am != 3 {
		O = 0
		goto n
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 9, 1))))
	O = an + 1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = o
	ao = 3
	*B(p.Add(a, v(u(k))+8)) = b(ao)
	ap = *I(p.Add(a, u(o)))
	aq = 256
	*H(p.Add(a, v(u(k))+10)) = h(aq)
	*B(p.Add(a, v(u(k))+9)) = b(O)
	*I(p.Add(a, u(k))) = ap
	E = 2
	ab = k
o:
	*I(p.Add(a, v(u(l4))+4)) = E
	*I(p.Add(a, u(l4))) = ab
	K = E
	goto c
m:
	if g <= N {
		Y = 0
		d = c
		goto p
	}
	ar = *I(p.Add(a, u(c)))
	l = Fn9012(m, 36)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 4
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aQ
	P = 16
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+P)), 0, 8))) = aR
	Q = 24
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+Q)), 0, 8))) = aS
	R = 32
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+R)), 0, 4))) = at
	if z == y {
		goto q
	}
	S = 2
	T = z << (uint(S) % 32)
	A = c + 12 + T
	V = y<<(uint(S)%32) - T
r:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	W = 4
	av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, au, i(4), 4))), base.Ui32(W)))
	X = V + -4
	if X != 0 {
		A = A + W
		V = X
		goto r
	}
q:
	Y = 1
	d = l
p:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	r = i(*B(p.Add(a, v(u(d))+10)))
	if r != 0 {
		goto s
	}
	t = C
d:
	ay = t + 1
	*B(p.Add(a, v(u(d))+11)) = b(ay)
	az = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = az + l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d+t&255<<2)), 12, 4))) = o
	E = Y
	ab = d
	goto o
a:
	return 0
s:
	aw = 0
	*B(p.Add(a, v(u(d))+10)) = b(aw)
	D = C - r
	if C == r {
		t = D
		goto d
	}
	Z = D
	s = d + 12
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s+r<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = ax
	aa = Z + -1
	if aa != 0 {
		Z = aa
		s = s + 4
		goto t
	}
	t = D
	goto d
j:
	aN = 4
	aO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(aN)))
	if aO&-7 != 0 {
		n = q
		goto b
	}
	Fn66381(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = q
	goto b
k:
	e = Fn9012(m, 36)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = q
	*I(p.Add(a, v(u(e))+12)) = l1
	aF = 3
	*B(p.Add(a, v(u(e))+8)) = b(aF)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aH = 512
	*H(p.Add(a, v(u(e))+10)) = h(aH)
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	ae = aI + 1
	*B(p.Add(a, v(u(e))+9)) = b(ae)
	aJ = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(e))) = aG + aJ
	if !(12 <= u(ae&255)) {
		n = e
		goto b
	}
	af = Fn66385(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 9, 1))))
	if u(aL) < 12 {
		n = af
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 486381
	*I(p.Add(a, u(f))) = 89749
	Fn66502(m, 3, 516136, 280, 195844, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
