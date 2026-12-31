package p151

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p150"
	"sync/atomic"
	p "unsafe"
)

func Fn3536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, j, k, s, l, d, e, f, g, n, t, o, w, q, x i
	var y, h i
	r = m.G0
	c = r - 80
	m.G0 = c
	if l0 != 0 {
		l = l0
		goto d
	}
	j = 0
	k = Fn3537(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if k == 0 {
		h = j
		goto a
	}
	l = k
d:
	d = c + 16
	base.MemoryFill(m, d, i(0), i(64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = 64
	if l1 == 0 {
		goto b
	}
	e = d
	f = l1
	g = 63
e:
	if g == 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n == 0 {
		goto b
	}
	t = n & 223
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(t)
	o = 1
	e = e + o
	f = f + o
	g = g + -1
	goto e
a:
	m.G0 = c + 80
	return h
c:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	q = Fn3529(m, w, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if q == 0 {
		h = 0
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	h = y
	goto a
b:
	goto f
}
func Fn3537(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, c, y, z, A, C, D, E, j, F, h, l, n, d, o i
	var G, H, J, q, e, g, r, s, t, K, L, N, O, f, P, Q i
	var R, w, S, T, V, W, X, Y, Z i
	_ = A
	x = m.G0
	b = x - 16
	m.G0 = b
	c = Fn3499(m, l0, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
	if z != 0 {
		goto c
	}
	A = Fn3692(m, 12, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn4125(m, 2, 1048, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn4125(m, 1, 1049, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17636692, 4)))
	if j != 0 {
		goto e
	}
	h = 14
f:
	l = 0
	if l < h {
		goto g
	}
	n = l
h:
	d = 0
i:
	if n == d {
		goto c
	}
	o = 0
	if d < o {
		q = o
		goto d
	}
	if 13 < u(d) {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14758032, 4)))
	e = G
k:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(b))) = g
	r = b + 12
	s = b + 8
	t = b + 4
	if e != 0 {
		goto l
	}
m:
	f = *I(p.Add(a, v(u(b))+12))
	if f == 0 {
		goto b
	}
	P = i(*B(p.Add(a, v(u(b))+4)))
	if P&1 != 0 {
		goto n
	}
	if f != 920 {
		w = f
		goto o
	}
	Fn3541(m, 0, 920, 759962, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+12))
	w = R
o:
	S = *I(p.Add(a, u(b)))
	Fn3541(m, 0, w, S, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	d = d + 1
	goto i
c:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	F = Fn4797(m, j)
	a = m.M
	h = F + 14
	goto f
g:
	n = h
	goto h
d:
	e = q
	goto k
j:
	H = *I(p.Add(a, k[0]))
	J = Fn4798(m, H, d+-14)
	a = m.M
	q = J
	goto d
l:
	if r == 0 {
		goto p
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = K
p:
	if s == 0 {
		goto q
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = L
q:
	if t == 0 {
		goto r
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = N
r:
	if b == 0 {
		goto s
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, u(b))) = O
s:
	goto m
n:
	if f != 1172 {
		goto t
	}
	V = *I(p.Add(a, u(b)))
	Fn3541(m, 0, 1172, V, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
t:
	X = *I(p.Add(a, v(u(b))+8))
	Y = *I(p.Add(a, u(b)))
	Fn3541(m, X, f, Y, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var f, a, g, h, j, k, l, n, o, q, c, r, s, t, u, v i
	var w, d, x, e, y, z, A, B, C, b, D, E i
	_ = D
	f = m.G0
	a = f - 64
	m.G0 = a
	if l0 != 0 {
		goto c
	}
	c = 0
d:
	if l1 == 0 {
		b = c
		goto b
	}
	r = Fn4140(m, l1)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn3544(m, l3, c, r)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn4141(m, l1)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = Fn3544(m, l3, t, v)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn4136(m, l1)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	z = Fn4148(m, a, 50, e, 1)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		b = d
		goto b
	}
	B = Fn3544(m, l3, d, a)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
b:
	if l2 == 0 {
		goto e
	}
	D = Fn3544(m, l3, b, l2)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = a + 64
	return
c:
	g = Fn4140(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn3544(m, l3, 0, g)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn4141(m, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3544(m, l3, j, l)
	q = m.ExcPending
	if q == 0 {
		c = o
		goto d
	}
a:
	return
}
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, j, k, l, n, o, d i
	_ = o
	if l0 != 0 {
		b = l0
		goto c
	}
	e = Fn3537(m, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = e
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if g == 0 {
		d = c
		goto a
	}
	if b == 0 {
		d = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = Fn9564(m, h)
	a = m.M
	if base.B2i32(j == 0) == 0 {
		d = c
		goto a
	}
	k = Fn3545(m, b, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+8))
	o = Fn9562(m, n)
	a = m.M
	d = k
a:
	return d
b:
	return 0
}
func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, c, t, H, j, k, l, K, L, N, d, w, O, e, f, P i
	var Q, R, x, S, T, V, y, W, z, X, A, Y, n, g, Z, o i
	var q, r, s, C, aa, D, ab, E, ac, ad, ae, F, af, h i
	G = m.G0
	c = G - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 8))) = 0
	t = Fn3536(m, l0, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto c
	}
	if l1 < 1 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = l1 + -1
	l = 0
	if j == l {
		d = l
		goto d
	}
	if k < 0 {
		d = l
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if K <= k {
		d = 0
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+k<<2)), 0, 4)))
	d = N
d:
	if d != 0 {
		e = d
		goto f
	}
b:
	h = 0
c:
	m.G0 = c + 96
	return h
a:
	return 0
f:
	f = Fn3747(m, l2, 524769, 234)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	Q = Fn4792(m, e, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	x = 0
	if x < l1 {
		g = l1
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	T = Fn4792(m, S, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 0 {
		goto j
	}
	y = 0
k:
	Fn4796(m, e, 1047)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = y
l:
	Fn3734(m, z, 524769, 251)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	w = Fn4780(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	e = w
	goto f
h:
	Z = 16
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(g))
	o = c + Z
	base.MemoryFill(m, o, i(0), i(64))
	*I(p.Add(a, v(u(c))+12)) = o
	*I(p.Add(a, v(u(c))+8)) = 64
	if l2 == 0 {
		goto e
	}
	q = o
	r = l2
	s = 63
m:
	if s == 0 {
		goto e
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if C == 0 {
		goto e
	}
	aa = C & 223
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aa)
	D = 1
	q = q + D
	r = r + D
	s = s + -1
	goto m
j:
	A = *I(p.Add(a, v(u(l0))+12))
	if A != 0 {
		goto n
	}
	n = -1
o:
	if n == 0 {
		goto b
	}
	g = n
	goto h
g:
	if 0 < l1 {
		z = f
		goto l
	}
	y = f
	goto k
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	n = Y
	goto o
p:
	*I(p.Add(a, v(u(c))+80)) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = Fn3524(m, ab, c+8, c+80, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E == 0 {
		h = x
		goto c
	}
	if 0 < E {
		h = g
		goto c
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 524769, 281, 404788)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 15, 132, F, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
e:
	goto p
}
func Fn8644(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, au, x, g, f, av, o, V, aw, C, W, ax, j, X, D, ay i
	var Y, az, Z, aa, aA, l, d, aB, aC, e, ab, aD, ac, aE, ad, aF i
	var y, E, ae, aG, F, af, q, aH, ag, G, J, ah, r, ai, aj, ak i
	var aI, aJ, aK, K, al, s, aL, am, L, N, n, an, aM, aN, aO, ao i
	var O, z, aP, t, w, ap, A, aQ, P, aR, Q, R, T, aS, aq, aT i
	var aU, aV, ar, aW, aX, as, aY, aZ, a0, at, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, c, ba, bb i
	U = 0
	au = m.G0
	x = au - 16
	m.G0 = x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == f {
		c = U
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if av != 84 {
		c = U
		goto a
	}
	o = g + 1
	*I(p.Add(a, u(l0))) = o
	V = 0
	if o == f {
		l = o
		d = V
		goto c
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aw != 76 {
		l = o
		d = V
		goto c
	}
	C = g + 2
	*I(p.Add(a, u(l0))) = C
	W = 0
	if f == C {
		c = W
		goto a
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if u((ax+-58)&255) < 246 {
		c = W
		goto a
	}
	j = g + 4
	X = 0
i:
	D = j + -1
	*I(p.Add(a, u(l0))) = D
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(j+-2)), 0, 1))))
	Y = X*10 + ay
	if D == f {
		goto j
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if u((az+-48)&255) <= 9 {
		j = j + 1
		X = Y + -48
		goto i
	}
j:
	Z = 0
	aa = j + -1
	if aa == f {
		c = Z
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aA != 95 {
		c = Z
		goto a
	}
	*I(p.Add(a, u(l0))) = j
	l = j
	d = Y + -47
c:
	if l == f {
		c = 0
		goto a
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aB == 95 {
		y = 0
		E = l
		goto k
	}
	aC = i(*B(p.Add(a, u(l))))
	if u((aC+-58)&255) < 246 {
		c = 0
		goto a
	}
	e = l + 1
	ab = 0
l:
	*I(p.Add(a, u(l0))) = e
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	ac = ab*10 + aD
	if e == f {
		goto m
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u((aE+-48)&255) <= 9 {
		e = e + 1
		ab = ac + -48
		goto l
	}
m:
	ad = 0
	if e == f {
		c = ad
		goto a
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aF != 95 {
		c = ad
		goto a
	}
	y = ac + -47
	E = e
k:
	ae = 1
	*I(p.Add(a, u(l0))) = E + ae
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))))
	if aG != ae {
		goto n
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if u(af+-4072) <= 4294963207 {
		goto o
	}
	G = af
	J = F
p:
	ah = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = G + ah
	r = J + G
	ai = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 1))) = b(ai)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 4))) = E - g
	*I(p.Add(a, base.MemoryEA(m, v(u(r+ah)), 0, 4))) = g
	aj = r + ai
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 9696300
	ak = r + 13
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	aJ = aI&61440 | 1344
	*H(p.Add(a, u(ak))) = h(aJ)
	c = aj
a:
	m.G0 = x + 16
	return c
d:
	Fn9185(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8954(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aK = i(*B(p.Add(a, v(u(l0))+389)))
	if aK != 1 {
		goto f
	}
	if d != 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if u(al+-4056) <= 4294963207 {
		goto q
	}
	L = al
	N = K
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = L + 32
	n = N + L
	an = n + 13
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	aN = aM&61440 | 2688
	*H(p.Add(a, u(an))) = h(aN)
	aO = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 1))) = b(aO)
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 1))) = b(ao)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4))) = y
	O = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 9696512
	z = *I(p.Add(a, v(u(l0))+364))
	aP = *I(p.Add(a, v(u(l0))+368))
	if z != aP {
		R = z
		goto s
	}
	t = *I(p.Add(a, v(u(l0))+360))
	w = z - t
	ap = w << 1
	if t != l0+372 {
		goto t
	}
	A = Fn9055(m, ap)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if A == 0 {
		goto d
	}
	if z == t {
		goto g
	}
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, A, t, w)
g:
	*I(p.Add(a, v(u(l0))+360)) = A
	Q = A
u:
	*I(p.Add(a, v(u(l0))+368)) = Q + w>>1<<2
	R = Q + w
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = O
	*I(p.Add(a, v(u(l0))+364)) = R + 4
	c = O
	goto a
o:
	q = Fn9055(m, 4096)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if q == 0 {
		goto e
	}
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ag
	*I(p.Add(a, u(q))) = F
	*I(p.Add(a, v(u(l0))+v(k[1]))) = q
	G = ag
	J = q
	goto p
b:
	return 0
f:
	T = l0 + 332
	aS = *I(p.Add(a, v(u(l0))+336))
	aq = *I(p.Add(a, v(u(l0))+332))
	if u((aS-aq)>>2) <= u(d) {
		goto h
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aq+d<<2)), 0, 4)))
	if aT == 0 {
		goto h
	}
	aU = Fn8680(m, T, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	aX = *I(p.Add(a, u(ar)))
	if u(y) < u((aW-aX)>>2) {
		goto v
	}
h:
	as = 0
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if aY != d {
		c = as
		goto a
	}
	aZ = *I(p.Add(a, v(u(l0))+336))
	a0 = *I(p.Add(a, v(u(l0))+332))
	at = (aZ - a0) >> 2
	if u(at) < u(d) {
		c = as
		goto a
	}
	if d != at {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = 0
	Fn8681(m, T, x+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
w:
	a2 = Fn8621(m, l0, 253162)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	c = a2
	goto a
q:
	s = Fn9055(m, 4096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = am
	*I(p.Add(a, u(s))) = K
	*I(p.Add(a, v(u(l0))+v(k[1]))) = s
	L = am
	N = s
	goto r
t:
	P = Fn9061(m, t, ap)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+360)) = P
	if P == 0 {
		goto d
	}
	Q = P
	goto u
v:
	a4 = Fn8680(m, T, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a7 = Fn8682(m, a6, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	c = a9
	goto a
}
func Fn9254(m *base.Module) {
	var s u
	a := m.M
	var t, e, w, f, c, g, h, x, j, y, z, l, A, b, B, C i
	var D, E, n, o, F, q, r, G, d i
	_, _ = C, G
	t = 0
	Fn9501(m, 17643180)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17643184, 4)))
	if e == t {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17643188, 4)))
	f = e
	c = w
c:
	g = c + -1
	*I(p.Add(a, k[2])) = g
	if c < 1 {
		q = f
		goto d
	}
	h = g
e:
	x = *I(p.Add(a, k[3]))
	j = x + h<<2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j+132)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	l = 17643180
	A = *I(p.Add(a, base.MemoryEA(m, 17643180, 0, 4)))
	if -1 < A {
		goto a
	}
f:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, k[4]))
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(b), base.Ui32(b+2147483647)))
	if b != B {
		goto f
	}
	if b == -2147483647 {
		goto a
	}
	C = Fn9368(m, l, 1)
	a = m.M
a:
	m.T0[z].(func(*base.Module, i))(m, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	Fn9501(m, 17643180)
	a = m.M
	E = 0
	n = *I(p.Add(a, k[2]))
	o = n + -1
	*I(p.Add(a, k[2])) = o
	if E < n {
		h = o
		goto e
	}
	F = *I(p.Add(a, k[3]))
	q = F
d:
	r = 32
	G = 0
	*I(p.Add(a, k[2])) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, k[3])) = d
	if d != 0 {
		f = d
		c = r
		goto c
	}
b:
	return
g:
	return
}
func Fn13912(m *base.Module, l0 int32) {
	c := m.M
	var k, a, f, l, n, g, o, q, r, s, t, w, h, x, y, d i
	var z, A, C, e, D j
	k = m.G0
	a = k - 48
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
	*I(p.Add(c, u(a))) = l0
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*I(p.Add(c, v(u(a))+4)) = a + 8
	switch f + -27 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	if f == 39 {
		goto h
	}
f:
	Fn52199(m)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = *J(p.Add(c, v(u(a))+8))
	*J(p.Add(c, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = e & (D ^ -1)
	m.G0 = a + 48
	return
c:
	C = *J(p.Add(c, v(u(a))+24))
	d = 104
	e = C
	goto b
h:
	Fn13913(m, l0, a)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	*I(p.Add(c, v(u(a))+20)) = a + 24
	y = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 47, 1))) = b(y)
	*I(p.Add(c, v(u(a))+40)) = a + 47
	*I(p.Add(c, v(u(a))+36)) = a + 20
	Fn13914(m, l0, a+36)
	c = m.M
	goto c
e:
	Fn13913(m, l0, a)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 109, 1))) = b(h)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	*I(p.Add(c, v(u(a))+20)) = a + 24
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 47, 1))) = b(h)
	*I(p.Add(c, v(u(a))+40)) = a + 47
	*I(p.Add(c, v(u(a))+36)) = a + 20
	Fn13914(m, l0, a+36)
	c = m.M
	A = *J(p.Add(c, v(u(a))+24))
	d = 112
	e = A
	goto b
g:
	q = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 130, 1))) = b(q)
	Fn13913(m, l0, a)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	*I(p.Add(c, v(u(a))+20)) = a + 24
	s = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 47, 1))) = b(s)
	*I(p.Add(c, v(u(a))+40)) = a + 47
	*I(p.Add(c, v(u(a))+36)) = a + 20
	Fn13914(m, l0, a+36)
	c = m.M
	goto c
d:
	l = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13913(m, l, a)
	c = m.M
	n = m.ExcPending
	if n == 0 {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 116, 1))) = b(g)
		o = *I(p.Add(c, v(u(l0))+96))
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
		*I(p.Add(c, v(u(a))+20)) = a + 24
		*B(p.Add(c, base.MemoryEA(m, v(u(a)), 47, 1))) = b(g)
		*I(p.Add(c, v(u(a))+40)) = a + 47
		*I(p.Add(c, v(u(a))+36)) = a + 20
		Fn13914(m, o, a+36)
		c = m.M
		z = *J(p.Add(c, v(u(a))+24))
		d = 120
		e = z
		goto b
	}
a:
	return
}
func Fn13913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, d, k, K, L, N, l, O, P, n, o, Q, q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, r, s, ac, f, t, ad, ae i
	var w, x, y, af, g, z, ag, ah, A, C, D, ai, h, E, aj, ak i
	var F, e, G, al i
	var am, an, ao, ap, aq, ar j
	H = m.G0
	c = H - 32
	m.G0 = c
	d = l0
n:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K == d {
		goto o
	}
	switch k + -13 {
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
		goto p
	case 15:
		goto q
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		e = 96
		goto d
	case 17:
		goto e
	case 19:
		goto k
	case 21:
		goto r
	case 22:
		goto l
	case 29:
		goto c
	}
a:
	m.G0 = c + 32
	return
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	d = al
	goto n
d:
	G = d + e
	goto m
c:
	e = 100
	goto d
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if D == 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(C))+4))
	h = ai
	E = D << 2
s:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13913(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	F = E + -4
	if F != 0 {
		h = h + 4
		E = F
		goto s
	}
	goto a
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if y == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(x))+4))
	g = af
	z = y << 2
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13913(m, ag, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	A = z + -4
	if A != 0 {
		g = g + 4
		z = A
		goto t
	}
	goto a
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if s == 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(r))+4))
	f = ac
	t = s << 2
u:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13913(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	w = t + -4
	if w != 0 {
		f = f + 4
		t = w
		goto u
	}
	goto a
l:
	G = d + 96
	goto m
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13913(m, aa, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = 108
	goto d
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13913(m, Y, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
w:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13913(m, W, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13913(m, U, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto c
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13913(m, S, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto c
o:
	switch k + -13 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		goto a
	case 12:
		goto i
	case 13:
		goto j
	case 14:
		goto w
	case 15:
		goto v
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		e = 96
		goto d
	case 19:
		goto k
	case 22:
		goto l
	case 29:
		goto c
	}
e:
	Fn13912(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = c + 8
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(Q)
	*I(p.Add(a, v(u(c))+24)) = c + 31
	*I(p.Add(a, v(u(c))+20)) = c + 4
	Fn13914(m, d, c+20)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ar = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(q))) = aq | ar
	goto e
r:
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 1))) = b(O)
	P = *I(p.Add(a, v(u(d))+108))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 220, 4)))
	if n == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	*J(p.Add(a, u(o))) = ao | ap
	goto a
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = c + 8
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(N)
	*I(p.Add(a, v(u(c))+24)) = c + 31
	*I(p.Add(a, v(u(c))+20)) = c + 4
	Fn13914(m, L, c+20)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	an = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l))) = am | an
	goto e
b:
	return
}
func Fn16849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, c, aa, ab, ac, ad, ae, af, ag, ah, s, ai, f, aj, t, l i
	var ak, al, F, G, n, am, an, ao, ap, aq, ar, as, w, at, au, av i
	var aw, K, L, ax, ay, k, az, aA, aB, aC, g, N, o, O, x, aD i
	var aE, aF, y, aG, aH, aI, P, z, Q, aJ, aK, aL, aM, q, A, aN i
	var aO, e, aP, aQ, R, C, aR, aS, aT, aU, aV, aW, aX, S, aY, r i
	var aZ, a0, a1, a2, a3, T, a4, a5, a6, a7, a8, U, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, V, d, D i
	var W, X, Y, E, bq, br, bs j
	_ = a2
	Z = m.G0
	c = Z - 64
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if aa == 0 {
		goto h
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if ab != 0 {
		goto h
	}
	ac = Fn13831(m, l1, l0, l0+164)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	if ac != 0 {
		goto i
	}
	ae = 1
	*B(p.Add(a, v(u(l0))+168)) = b(ae)
h:
	af = Fn16660(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af != 0 {
		goto i
	}
	ah = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ah)
	s = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 76, 4)))
	if f == s {
		t = s
		goto m
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 476, 4)))
	*I(p.Add(a, v(u(f))+476)) = 0
	t = aj
m:
	l = s
n:
	ak = *I(p.Add(a, v(u(l0))+128))
	if u(ak) <= u(l) {
		goto o
	}
	al = *I(p.Add(a, v(u(l0))+116))
	F = l << 2
	G = al + F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 103, 1))))
	if am != 0 {
		w = n
		goto p
	}
	an = *I(p.Add(a, u(n)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 44, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, n, l1, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto j
	}
	ar = *I(p.Add(a, v(u(l0))+116))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+F)), 0, 4)))
	w = as
p:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 544, 4)))
	av = m.T0[au].(func(*base.Module, i, i) i)(m, w, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = 1
	if av == 0 {
		l = l + K
		goto n
	}
	d = K
b:
	if f == 0 {
		D = d
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 476, 4))) = t
	D = d
k:
	m.G0 = c + 64
	return D
i:
	D = 1
	goto k
d:
	return 0
j:
	d = 1
	goto b
e:
	V = 1
	*B(p.Add(a, v(u(l0))+103)) = b(V)
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	d = 0
	goto b
l:
	if bn != 0 {
		d = 1
		goto b
	}
	goto e
a:
	bp = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 476, 4))) = t
q:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto d
o:
	L = 1
	ax = Fn12006(m, l0, l1, 0, -1, L, 15)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		d = L
		goto b
	}
	k = 1
	az = *I(p.Add(a, v(u(l0))+116))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aB = Fn13022(m, l0+44, 100337, az, aA, 11, k, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		d = k
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = g
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1636, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 636, 4))) = N
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	O = *I(p.Add(a, v(u(g))+84))
	x = base.I32_div_u_s(N, O)
	if u(x) < 513 {
		goto r
	}
	aD = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aD)
	aE = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aE)
	W = base.I64_extend_i32_u(o) * base.I64_extend_i32_u(x)
	X = 4294967295
	if v(W) < v(X) {
		goto s
	}
	Y = X
t:
	*I(p.Add(a, v(u(l0))+80)) = o * base.I32_wrap_i64(Y)
f:
	if g == 15060140 {
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+224))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if z == g {
		goto c
	}
	Q = *I(p.Add(a, v(u(P))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	aK = *I(p.Add(a, v(u(g))+16))
	aL = Fn9471(m, aJ, aK)
	a = m.M
	if aL == 0 {
		goto c
	}
	if z != 15060140 {
		goto u
	}
	aM = base.I32_rem_u_s(Q, O)
	if aM == 0 {
		goto c
	}
u:
	q = Q * o
	A = Fn13858(m, l1+4, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if A == 0 {
		d = k
		goto b
	}
	aO = *I(p.Add(a, v(u(l1))+12))
	e = Fn16850(m, 20, aO, 9685386)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if e == 0 {
		d = k
		goto b
	}
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(aQ)
	*I(p.Add(a, v(u(e))+12)) = q
	*I(p.Add(a, v(u(e))+4)) = q
	*I(p.Add(a, u(e))) = A
	R = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(e))+8)) = R
	C = *I(p.Add(a, v(u(l0))+224))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aU = Fn65624(m, A, q, R, aR, aS, aT, c+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+224)) = e
	*I(p.Add(a, v(u(e))+4)) = aU
c:
	aW = Fn16661(m, l0, l1, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		d = k
		goto b
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = E
	S = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 2))) = h(S)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = E
	aY = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = aY
	r = S
v:
	aZ = *I(p.Add(a, v(u(l0))+216))
	if u(aZ) <= u(r) {
		goto w
	}
	a0 = *I(p.Add(a, v(u(l0))+116))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+r<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = a1
	a2 = Fn12335(m, c+32, c+28)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(c))+28))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 188, 4)))
	bq = m.T0[a5].(func(*base.Module, i) j)(m, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if bq != 0 {
		goto g
	}
	a7 = *I(p.Add(a, v(u(l1))+1024))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 1022, 1))))
	if a8&2 != 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(c))+28))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 244, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, U)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto g
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 72, 4)))
	if be == 3 {
		goto j
	}
	bf = 1
	*B(p.Add(a, v(u(l0))+209)) = b(bf)
g:
	r = r + 1
	goto v
r:
	aF = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aF)
	y = o * x
	*I(p.Add(a, v(u(l0))+80)) = y
	if 65535 < u(y) {
		goto x
	}
	aG = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aG)
	goto f
s:
	Y = W
	goto t
x:
	if !(16777215 < u(y)) {
		aH = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aH)
		goto f
	}
	aI = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aI)
	goto f
w:
	bg = *I(p.Add(a, v(u(l0))+212))
	if bg == 0 {
		goto e
	}
	bh = i(*B(p.Add(a, v(u(l0))+209)))
	if bh&1 != 0 {
		goto e
	}
	bi = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, v(u(c))+24)) = bi
	bj = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(c))+20)) = bj
	bk = *I(p.Add(a, v(u(l0))+620))
	bl = *I(p.Add(a, v(u(l0))+220))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	br = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = br
	bn = Fn26511(m, l1, c+8, bm, c+32, bk)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn20445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, b, W, aw, X, Y, ax, ay, Z, aa, az, ab, aA, ac, aB, aC i
	var l, aD, ad, ae, q, aE, af, aF, aG, aH, c, aI, aJ, r, ag, aK i
	var s, ah, e, ai, t, aL, aM, aN, aj, g, aO, w, x, aP, aQ, y i
	var ak, n, al, z, am, A, aR, C, D, aS, E, F, aT, aU, aV, aW i
	var aX, d, aY, aZ, G, an, a0, H, ao, f, ap, K, a1, a2, a3, aq i
	var h, a4, L, N, a5, a6, O, ar, o, as, P, at, Q, a7, R, T i
	var a8, U, V, a9, ba, bb, bc, bd, be, bf, bg, bh, au i
	var bi, bj j
	_, _, _, _, _, _ = aT, aW, a9, bc, be, bg
	av = m.G0
	b = av - 48
	m.G0 = b
	if l1 != 0 {
		goto l
	}
	W = 43
m:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 1))))
	if l1 != 0 {
		goto n
	}
	X = 32
o:
	Y = l0 + X
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 != 0 {
		goto p
	}
	Z = 8
q:
	aa = l0 + Z
	az = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if l1 != 0 {
		goto r
	}
	ab = 19
s:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+ab)), 0, 1))))
	if aA < 0 {
		goto t
	}
	ac = aa
u:
	aB = Fn26359(m, l0, ay, ac)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	if aw < 0 {
		goto v
	}
	l = Y
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l
	if l == 0 {
		ad = 0
		goto x
	}
	aD = Fn9478(m, l)
	a = m.M
	ad = aD
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = ad
	ae = 0
	q = Fn26321(m, ae, b+32, 10)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	if l1 != 0 {
		goto y
	}
	af = 80
z:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+af)), 0, 4))) = aG
	Fn26325(m, 0, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	au = ae
A:
	m.G0 = b + 48
	return au
l:
	W = 55
	goto m
n:
	X = 44
	goto o
d:
	if l1 != 0 {
		goto B
	}
	c = Fn9626(m, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	ag = Fn64572(m, aJ, 65536, r, r)
	a = m.M
	if ag == r {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 1
C:
	aK = *I(p.Add(a, u(c)))
	s = 0
	ah = Fn64572(m, aK, 2, s, s)
	a = m.M
	if ah == s {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 13106
D:
	e = 39
E:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 1))))
	if ai == 47 {
		goto e
	}
	if ai == 92 {
		goto e
	}
	e = e + -1
	goto E
p:
	Z = 20
	goto q
r:
	ab = 31
	goto s
t:
	ac = az
	goto u
a:
	return 0
v:
	l = ax
	goto w
y:
	af = 84
	goto z
f:
	au = 1
	goto A
F:
	bg = Fn9629(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
B:
	d = Fn9626(m, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	an = Fn64572(m, aZ, 65536, G, G)
	a = m.M
	if an == G {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 1
G:
	a0 = *I(p.Add(a, u(d)))
	H = 0
	ao = Fn64572(m, a0, 2, H, H)
	a = m.M
	if ao == H {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 13106
H:
	f = 39
I:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[5]))), 0, 1))))
	if ap == 47 {
		goto g
	}
	if ap == 92 {
		goto g
	}
	f = f + -1
	goto I
e:
	t = 0
	if (e+-3)&-9 != 20 {
		g = t
		goto b
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 1))))
	if aL != 112 {
		g = t
		goto b
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 1))))
	if aM != 108 {
		g = t
		goto b
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 1))))
	if aN == 95 {
		goto J
	}
	aj = 0
K:
	g = aj
b:
	if g == 0 {
		goto h
	}
	aO = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aO, 512, w, w)
	a = m.M
	if x == w {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	aP = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aP
h:
	aQ = *I(p.Add(a, u(c)))
	y = 0
	ak = Fn64572(m, aQ, 128, y, y)
	a = m.M
	if ak == y {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 525
L:
	n = 35
M:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[8]))), 0, 1))))
	if al == 47 {
		goto i
	}
	if al == 92 {
		goto i
	}
	z = -1
	am = n + z
	if am != z {
		n = am
		goto M
	}
	A = z
N:
	aR = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, aR, 64, C, C)
	a = m.M
	if D == C {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 34 - A
	*I(p.Add(a, u(D))) = A + 513522
O:
	aS = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aS, 256, E, E)
	a = m.M
	if F == E {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 11
	*I(p.Add(a, u(F))) = 288008
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 1227104
	aT = Fn9627(m, c, 13106, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto Q
	}
	goto F
J:
	aj = 305676
	goto K
Q:
	aV = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn9629(m, c)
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
i:
	A = n
	goto N
g:
	K = 0
	if (f+-3)&-9 != 20 {
		h = K
		goto c
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 1))))
	if a1 != 112 {
		h = K
		goto c
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 1))))
	if a2 != 108 {
		h = K
		goto c
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 1))))
	if a3 == 95 {
		goto R
	}
	aq = 0
S:
	h = aq
c:
	if h == 0 {
		goto j
	}
	a4 = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, a4, 512, L, L)
	a = m.M
	if N == L {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = h
	a5 = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = a5
j:
	a6 = *I(p.Add(a, u(d)))
	O = 0
	ar = Fn64572(m, a6, 128, O, O)
	a = m.M
	if ar == O {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 528
T:
	o = 35
U:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[8]))), 0, 1))))
	if as == 47 {
		goto k
	}
	if as == 92 {
		goto k
	}
	P = -1
	at = o + P
	if at != P {
		o = at
		goto U
	}
	Q = P
V:
	a7 = *I(p.Add(a, u(d)))
	R = 0
	T = Fn64572(m, a7, 64, R, R)
	a = m.M
	if T == R {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 34 - Q
	*I(p.Add(a, u(T))) = Q + 513522
W:
	a8 = *I(p.Add(a, u(d)))
	U = 0
	V = Fn64572(m, a8, 256, U, U)
	a = m.M
	if V == U {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 11
	*I(p.Add(a, u(V))) = 288008
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 1227061
	a9 = Fn9627(m, d, 13106, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto Y
	}
	be = Fn9629(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
R:
	aq = 305676
	goto S
Y:
	bb = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = Fn9629(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
k:
	Q = o
	goto V
}
func Fn20503(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, P, c, l, Q, w, R, x, g, y, z, T, A, C, D, n i
	var E, o, F, G, q, H, K, L, U, r, V, N, d, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, s, e, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, f, ay, O, h, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, k, a2, a3, a4 i
	var a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg j
	_ = aQ
	t = 0
	P = m.G0
	c = P - 640
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4))) = t
	*I(p.Add(a, v(u(c))+620)) = 9823728
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = Fn9646(m, c+628, Q+1516)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+612)) = 0
	*J(p.Add(a, v(u(c))+604)) = 0
	base.MemoryFill(m, c+64, i(0), i(537))
	x = *I(p.Add(a, v(u(l0))+8))
	g = t
g:
	y = c + 64 + g
	if g == 511 {
		goto h
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+9720+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(z)
	if z != 0 {
		g = g + 1
		goto g
	}
i:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 10248, 8)))
	*J(p.Add(a, v(u(c))+592)) = ba
	A = 0
	C = i(*B(p.Add(a, v(u(c))+64)))
	if C == A {
		q = A
		goto j
	}
	D = 0
	n = c + 64
	E = C
k:
	if E&255 == 47 {
		goto l
	}
	o = D
m:
	F = n + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if G != 0 {
		D = o
		n = F
		E = G
		goto k
	}
	q = o
j:
	*I(p.Add(a, v(u(c))+44)) = 9823728
	*I(p.Add(a, v(u(c))+48)) = 0
	H = c + 64
	if q != 0 {
		goto n
	}
	K = 0
o:
	L = Fn9646(m, c+52, H+K)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	bb = *J(p.Add(a, v(u(c))+592))
	*I(p.Add(a, v(u(c))+20)) = 10836904
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*I(p.Add(a, v(u(c))+40)) = r
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+36)) = V
	*I(p.Add(a, v(u(c))+32)) = r
	*I(p.Add(a, v(u(c))+28)) = c + 32
	N = c + 28
	d = Fn9646(m, c+8, 404162)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+620))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, c+620)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = Fn28845(m, c+20, d, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ah {
		goto p
	}
	ai = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
p:
	s = 1
	if ab != 0 {
		k = s
		goto d
	}
	e = Fn9646(m, c+8, 408685)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+44))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, c+44)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	ap = Fn28845(m, c+20, e, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < av {
		goto q
	}
	aw = *I(p.Add(a, u(e)))
	ax = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
q:
	if ap != 0 {
		k = s
		goto d
	}
	f = Fn9646(m, c+8, 265369)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 16
	h = Fn52206(m, O, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto r
	}
	if h == 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bb
	*I(p.Add(a, u(h))) = 9971128
	*I(p.Add(a, v(u(h))+4)) = 0
s:
	aB = Fn28845(m, c+20, f, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto t
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aH {
		goto u
	}
	aI = *I(p.Add(a, u(f)))
	aJ = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
u:
	if aB != 0 {
		k = s
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	aM = *I(p.Add(a, v(u(c))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, c+20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn28843(m, l, (aL-aK)>>2, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = 0
d:
	a2 = *I(p.Add(a, v(u(c))+32))
	Fn15689(m, N, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < a4 {
		goto v
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a6 = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
v:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 639, 1))))
	if -1 < a7 {
		goto w
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a9 = *I(p.Add(a, v(u(c))+636))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
w:
	m.G0 = c + 640
	return k
b:
	return 0
h:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(T)
	goto i
l:
	o = n
	goto m
c:
	aY = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 639, 1))))
	if -1 < aZ {
		goto x
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a1 = *I(p.Add(a, v(u(c))+636))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto b
n:
	K = q - H + 1
	goto o
a:
	aS = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn15689(m, N, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < aV {
		goto y
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aX = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto c
e:
	ad = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ae {
		goto z
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
f:
	ar = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < as {
		goto A
	}
	at = *I(p.Add(a, u(e)))
	au = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aD = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aE {
		goto B
	}
	aF = *I(p.Add(a, u(f)))
	aG = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
}
func Fn24137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, T, U, V, W, g, n, X, e, Y, Z, E, aa, ab, ac i
	var ad, o, ae, af, ag, ah, ai, q, aj, ak, al, am, an, ao, ap, r i
	var aq, ar, as, at, au, av, aw, s, ax, ay, az, aA, aB, aC, aD, t i
	var aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, aN, aO, aP, aQ, aR, x i
	var aS, aT, aU, aV, aW, aX, aY, y, aZ, a0, a1, a2, a3, a4, a5, z i
	var a6, f, a7, a8, F, a9, ba, bb, bc, bd, be, d, bf, l, bg, G i
	var bh, A, bi, K, bj, L, bk, N, O, bl, bm, bn, bo, bp, bq, br i
	var C, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var D, P, bD, Q, bE, k, R j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ac, af, ah, ak, am, ar, at, ay, aA, aF, aH, aM, aO, aT, aV, a0
	_, _, _, _, _ = a2, bb, bo, bt, bv
	S = m.G0
	c = S - 48
	m.G0 = c
	T = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = D
	W = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 2))) = h(W)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = V
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = Fn9798(m, 128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 2
	*I(p.Add(a, v(u(c))+40)) = 459957
	P = 0
	e = Fn12990(m, n)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = P
	*I(p.Add(a, u(e))) = 9948728
	Y = 8
	*B(p.Add(a, v(u(e))+98)) = b(Y)
	*I(p.Add(a, v(u(e))+80)) = 3
	Z = i(*B(p.Add(a, v(u(e))+107)))
	if Z&1 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(e))+80)) = 4
c:
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	E = 1
	*B(p.Add(a, v(u(e))+103)) = b(E)
	*B(p.Add(a, v(u(e))+64)) = b(E)
	*J(p.Add(a, v(u(e))+56)) = bD
	aa = 1
	*B(p.Add(a, v(u(e))+107)) = b(aa)
	ab = 8
	*B(p.Add(a, v(u(e))+98)) = b(ab)
	*I(p.Add(a, u(e))) = 10284176
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = n
	ac = Fn12334(m, c+8, c+40)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = Fn9798(m, 128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	af = Fn14813(m, o, 389264, 19, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(c))+40)) = o
	ah = Fn12334(m, c+8, c+40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = Fn9798(m, 128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	ak = Fn14813(m, q, 418209, 64, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(c))+4)) = q
	am = Fn12335(m, c+8, c+4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(c))+4))
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 105, 1))) = b(ap)
	r = Fn9798(m, 128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	ar = Fn14813(m, r, 125809, 2105344, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(c))+4)) = r
	at = Fn12335(m, c+8, c+4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(c))+4))
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 105, 1))) = b(aw)
	s = Fn9798(m, 128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	ay = Fn14813(m, s, 392301, 10, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(c))+4)) = s
	aA = Fn12335(m, c+8, c+4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(c))+4))
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 105, 1))) = b(aD)
	t = Fn9798(m, 128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	aF = Fn14813(m, t, 100918, 4096, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(c))+4)) = t
	aH = Fn12335(m, c+8, c+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(c))+4))
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 105, 1))) = b(aK)
	w = Fn9798(m, 128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	aM = Fn14813(m, w, 30181, 64, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	*I(p.Add(a, v(u(c))+4)) = w
	aO = Fn12335(m, c+8, c+4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+4))
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 105, 1))) = b(aR)
	x = Fn9798(m, 128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	aT = Fn14813(m, x, 294459, 4096, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
j:
	*I(p.Add(a, v(u(c))+4)) = x
	aV = Fn12335(m, c+8, c+4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+4))
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 105, 1))) = b(aY)
	y = Fn9798(m, 128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	a0 = Fn14813(m, y, 358431, 1024, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	*I(p.Add(a, v(u(c))+4)) = y
	a2 = Fn12335(m, c+8, c+4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+4))
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 105, 1))) = b(a5)
	z = Fn9798(m, 128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 4
	*I(p.Add(a, v(u(c))+40)) = 102480
	Q = 0
	f = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = Q
	*I(p.Add(a, u(f))) = 9948728
	a7 = 8
	*B(p.Add(a, v(u(f))+98)) = b(a7)
	*I(p.Add(a, v(u(f))+80)) = 10
	a8 = i(*B(p.Add(a, v(u(f))+107)))
	if a8&1 != 0 {
		goto m
	}
	*I(p.Add(a, v(u(f))+80)) = 11
m:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	F = 1
	*B(p.Add(a, v(u(f))+103)) = b(F)
	*B(p.Add(a, v(u(f))+64)) = b(F)
	*J(p.Add(a, v(u(f))+56)) = bE
	a9 = 1
	*B(p.Add(a, v(u(f))+107)) = b(a9)
	ba = 8
	*B(p.Add(a, v(u(f))+98)) = b(ba)
	*I(p.Add(a, u(f))) = 10284176
l:
	*I(p.Add(a, v(u(c))+4)) = z
	bb = Fn12335(m, c+8, c+4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+4))
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 105, 1))) = b(be)
	d = Fn9798(m, 136)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	l = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = k
	bg = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+bg)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	G = 15060140
	*I(p.Add(a, v(u(d))+44)) = G
	*B(p.Add(a, v(u(d))+40)) = b(l)
	*I(p.Add(a, v(u(d))+36)) = l
	*I(p.Add(a, v(u(d))+32)) = G
	*I(p.Add(a, v(u(d))+28)) = l
	*J(p.Add(a, v(u(d))+20)) = k
	*I(p.Add(a, u(d))) = 9948048
	bh = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(bh)
	*H(p.Add(a, v(u(d))+96)) = h(l)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = k
	A = 1
	*B(p.Add(a, v(u(d))+76)) = b(A)
	*J(p.Add(a, v(u(d))+68)) = k
	*B(p.Add(a, v(u(d))+64)) = b(A)
	*J(p.Add(a, v(u(d))+56)) = k
	bi = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bi&4096 != 0 {
		goto o
	}
	K = 3
p:
	*I(p.Add(a, v(u(d))+52)) = K
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = R
	bj = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(bj+384)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = bk
	*I(p.Add(a, v(u(L))+8)) = d
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8))) = 4593556327767445235
	*I(p.Add(a, u(d))) = 9950068
	N = 8
	*I(p.Add(a, v(u(d))+124)) = N
	O = 472608
	*I(p.Add(a, v(u(d))+120)) = O
	bl = 5
	*B(p.Add(a, v(u(d))+98)) = b(bl)
	bm = 1
	*B(p.Add(a, v(u(d))+64)) = b(bm)
	*I(p.Add(a, v(u(d))+60)) = N
	*I(p.Add(a, v(u(d))+56)) = O
	bn = 513
	*H(p.Add(a, v(u(d))+103)) = h(bn)
	*I(p.Add(a, v(u(d))+80)) = 4
n:
	*I(p.Add(a, v(u(c))+4)) = d
	bo = Fn12335(m, c+8, c+4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(c))+4))
	br = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 105, 1))) = b(br)
	C = Fn9798(m, 128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
	bt = Fn14813(m, C, 540008, 255, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	*I(p.Add(a, v(u(c))+40)) = C
	bv = Fn12334(m, c+8, c+40)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(c))+4))
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 105, 1))) = b(by)
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 36, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i, i, i) i)(m, l1, l0, c+8, 5)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		m.G0 = c + 48
		return bB
	}
a:
	return 0
o:
	K = A
	goto p
}
func Fn25206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, L, e, N, f, k, O, P, l, n, Q, R, S, T, U, V i
	var g, h, o, q, r, s, t, w, W, X, Y, Z, aa, ab, x, ac i
	var ad, y, ae, af, z, ag, ah, A, ai, aj, C, ak, al, D, am, an i
	var E, ao, ap, F, aq, ar, G, as, at, H, au, av, K, aw i
	var d, ax j
	_, _, _, _, _ = Q, S, U, W, Y
	c = 0
	L = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = l1
	*I(p.Add(a, v(u(l0))+232)) = l4
	*I(p.Add(a, v(u(l0))+220)) = l2
	*B(p.Add(a, v(u(l0))+216)) = b(c)
	*I(p.Add(a, v(u(l0))+212)) = c
	*I(p.Add(a, v(u(l0))+208)) = 15060140
	d = 0
	*J(p.Add(a, v(u(l0))+200)) = d
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	e = 16044116
	*I(p.Add(a, v(u(l0))+188)) = e
	*J(p.Add(a, v(u(l0))+180)) = d
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = e
	*J(p.Add(a, v(u(l0))+160)) = d
	*B(p.Add(a, v(u(l0))+156)) = b(c)
	*I(p.Add(a, v(u(l0))+152)) = c
	*I(p.Add(a, v(u(l0))+148)) = e
	*J(p.Add(a, v(u(l0))+140)) = d
	*B(p.Add(a, v(u(l0))+136)) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = c
	*I(p.Add(a, v(u(l0))+128)) = e
	*J(p.Add(a, v(u(l0))+120)) = d
	*B(p.Add(a, v(u(l0))+116)) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+108)) = e
	*J(p.Add(a, v(u(l0))+100)) = d
	*B(p.Add(a, v(u(l0))+96)) = b(c)
	*I(p.Add(a, v(u(l0))+92)) = c
	*I(p.Add(a, v(u(l0))+88)) = e
	*J(p.Add(a, v(u(l0))+80)) = d
	*B(p.Add(a, v(u(l0))+76)) = b(c)
	*I(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+68)) = e
	*J(p.Add(a, v(u(l0))+60)) = d
	*B(p.Add(a, v(u(l0))+56)) = b(c)
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+48)) = e
	*J(p.Add(a, v(u(l0))+40)) = d
	*B(p.Add(a, v(u(l0))+36)) = b(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*B(p.Add(a, v(u(l0))+16)) = b(c)
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, u(l0))) = d
	Fn25207(m, l0, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = l0 + 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(l0))+224)) = k
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 1))) = b(O)
	P = 0
	*B(p.Add(a, v(u(l0))+229)) = b(P)
	l = k&255 + -48
	if 24 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&33423391 == 0 {
		goto b
	}
	n = i(*B(p.Add(a, v(u(l0))+225)))
	if u((n+-48)&255) < 10 {
		goto d
	}
	if 25 < u((n+-65)&255) {
		goto b
	}
d:
	Q = Fn28761(m, l0, 1048230, 8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn28761(m, f, 1048230, 8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	return l0
a:
	aa = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = L
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if ab != 1 {
		goto e
	}
	x = 0
	*I(p.Add(a, v(u(l0))+212)) = x
	*B(p.Add(a, v(u(l0))+216)) = b(x)
	ac = *I(p.Add(a, v(u(l0))+200))
	Fn9058(m, ac)
	a = m.M
	*J(p.Add(a, v(u(l0))+200)) = 0
e:
	ad = i(*B(p.Add(a, v(u(l0))+196)))
	if ad != 1 {
		goto f
	}
	y = 0
	*I(p.Add(a, v(u(l0))+192)) = y
	*B(p.Add(a, v(u(l0))+196)) = b(y)
	ae = *I(p.Add(a, v(u(l0))+180))
	Fn9058(m, ae)
	a = m.M
	*J(p.Add(a, v(u(l0))+180)) = 0
f:
	af = i(*B(p.Add(a, v(u(l0))+176)))
	if af != 1 {
		goto g
	}
	z = 0
	*I(p.Add(a, v(u(l0))+172)) = z
	*B(p.Add(a, v(u(l0))+176)) = b(z)
	ag = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, ag)
	a = m.M
	*J(p.Add(a, v(u(l0))+160)) = 0
g:
	ah = i(*B(p.Add(a, v(u(l0))+156)))
	if ah != 1 {
		goto h
	}
	A = 0
	*I(p.Add(a, v(u(l0))+152)) = A
	*B(p.Add(a, v(u(l0))+156)) = b(A)
	ai = *I(p.Add(a, v(u(l0))+140))
	Fn9058(m, ai)
	a = m.M
	*J(p.Add(a, v(u(l0))+140)) = 0
h:
	aj = i(*B(p.Add(a, v(u(l0))+136)))
	if aj != 1 {
		goto i
	}
	C = 0
	*I(p.Add(a, v(u(l0))+132)) = C
	*B(p.Add(a, v(u(l0))+136)) = b(C)
	ak = *I(p.Add(a, v(u(l0))+120))
	Fn9058(m, ak)
	a = m.M
	*J(p.Add(a, v(u(l0))+120)) = 0
i:
	al = i(*B(p.Add(a, v(u(l0))+116)))
	if al != 1 {
		goto j
	}
	D = 0
	*I(p.Add(a, v(u(l0))+112)) = D
	*B(p.Add(a, v(u(l0))+116)) = b(D)
	am = *I(p.Add(a, v(u(l0))+100))
	Fn9058(m, am)
	a = m.M
	*J(p.Add(a, v(u(l0))+100)) = 0
j:
	an = i(*B(p.Add(a, v(u(l0))+96)))
	if an != 1 {
		goto k
	}
	E = 0
	*I(p.Add(a, v(u(l0))+92)) = E
	*B(p.Add(a, v(u(l0))+96)) = b(E)
	ao = *I(p.Add(a, v(u(l0))+80))
	Fn9058(m, ao)
	a = m.M
	*J(p.Add(a, v(u(l0))+80)) = 0
k:
	ap = i(*B(p.Add(a, v(u(l0))+76)))
	if ap != 1 {
		goto l
	}
	F = 0
	*I(p.Add(a, v(u(l0))+72)) = F
	*B(p.Add(a, v(u(l0))+76)) = b(F)
	aq = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, aq)
	a = m.M
	*J(p.Add(a, v(u(l0))+60)) = 0
l:
	ar = i(*B(p.Add(a, v(u(l0))+56)))
	if ar != 1 {
		goto m
	}
	G = 0
	*I(p.Add(a, v(u(l0))+52)) = G
	*B(p.Add(a, v(u(l0))+56)) = b(G)
	as = *I(p.Add(a, v(u(l0))+40))
	Fn9058(m, as)
	a = m.M
	*J(p.Add(a, v(u(l0))+40)) = 0
m:
	at = i(*B(p.Add(a, v(u(l0))+36)))
	if at != 1 {
		goto n
	}
	H = 0
	*I(p.Add(a, v(u(l0))+32)) = H
	*B(p.Add(a, v(u(l0))+36)) = b(H)
	au = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, au)
	a = m.M
	*J(p.Add(a, v(u(l0))+20)) = 0
n:
	av = i(*B(p.Add(a, v(u(l0))+16)))
	if av != 1 {
		goto o
	}
	K = 0
	*I(p.Add(a, v(u(l0))+12)) = K
	*B(p.Add(a, v(u(l0))+16)) = b(K)
	aw = *I(p.Add(a, u(l0)))
	Fn9058(m, aw)
	a = m.M
	*J(p.Add(a, u(l0))) = 0
o:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn28761(m, l0, 868084, 5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = l0 + 226
	h = 1081422
	o = 3
p:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if q != r {
		goto q
	}
	s = 1
	t = o + -1
	if t != 0 {
		g = g + s
		h = h + s
		o = t
		goto p
	}
	w = 0
r:
	if w != 0 {
		goto s
	}
	W = Fn28761(m, f, 1048230, 8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
s:
	Y = Fn28761(m, f, 868084, 5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	w = q - r
	goto r
}
func Fn26684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, am, c, O, an, ao, ap, aq, ar, as, at, au, av, aw, w, P i
	var e, ax, ay, az, aA, x, aB, aC, aD, Q, aE, R, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, S, aU, T, U, V i
	var W, aV, aW, X, Y, h, l, Z, aa, ab, n, aX, aY, aZ, d, o i
	var q, r, a0, a1, a2, y, a3, a4, a5, a6, ac, z, A, C, a7, a8 i
	var a9, ba, bb, D, E, bc, bd, be, bf, bg, bh, ad, bi, bj, s, bk i
	var bl, ae, bm, bn, bo, bp, af, F, bq, br, bs, bt, ag, G, bu, ah i
	var bv, bw, t, bx, by, ai, bz, bA, H, bB, bC, aj, K, bD, bE, bF i
	var bG, ak, bH, bI, L, bJ, bK, bL, bM, bN, bO, g i
	var al, N, bP, bQ, bR j
	_, _, _ = aV, bs, bF
	f = 0
	am = m.G0
	c = am - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28))) = 9976000
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = f
	O = *I(p.Add(a, base.MemoryEA32(m, u(l1), 1024, 1028)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 16, 20))) = O
	an = *I(p.Add(a, base.MemoryEA32(m, u(O), 132, 136)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24))) = an
	*I(p.Add(a, v(u(c))+12)) = 9976296
	*J(p.Add(a, v(u(c))+16)) = 0
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA32(m, u(ao), 48, 52)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		e = f
		goto b
	}
	as = *I(p.Add(a, v(u(l0))+4))
	if as == 0 {
		e = f
		goto b
	}
	at = i(*B(p.Add(a, v(u(l0))+8)))
	if at&1 != 0 {
		e = f
		goto b
	}
	au = *I(p.Add(a, v(u(l0))+16))
	av = i(*B(p.Add(a, base.MemoryEA32(m, u(au), 1042, 1043))))
	if av == 0 {
		goto p
	}
	w = c + 24
q:
	P = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	if P == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA32(m, u(w), 4, 8))) = P
r:
	*I(p.Add(a, v(u(l1))+v(k[9]))) = w
	e = 1
b:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA32(m, u(ax), 56, 60)))
	az = m.T0[ay].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto d
	}
	x = 1
	aB = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, base.MemoryEA32(m, u(aB), 8, 12)))
	aD = i(*B(p.Add(a, v(u(l0))+8)))
	if aD&x != 0 {
		goto s
	}
	Q = 512
t:
	aE = *I(p.Add(a, v(u(l0))+4))
	if aE != 0 {
		goto u
	}
	R = 0
v:
	aF = Fn23978(m, l1, aC, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto w
	}
	aH = *I(p.Add(a, base.MemoryEA32(m, u(l1), 8964, 8968)))
	aI = *I(p.Add(a, base.MemoryEA32(m, u(aH), 72, 76)))
	if aI == 3 {
		goto d
	}
	if e == 0 {
		goto x
	}
	aJ = *I(p.Add(a, v(u(l1))+v(k[9])))
	aK = *I(p.Add(a, base.MemoryEA32(m, u(aJ), 4, 8)))
	*I(p.Add(a, v(u(l1))+v(k[9]))) = aK
x:
	aL = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, base.MemoryEA32(m, u(aL), 64, 68)))
	Fn27414(m, aM, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = x
c:
	m.G0 = c + 32
	return g
a:
	return 0
p:
	aw = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 1434, 1435))))
	if aw&96 == 0 {
		e = f
		goto b
	}
	w = c + 12
	goto q
d:
	aj = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA32(m, u(aj), 1488, 1492)))
	if K == 0 {
		goto y
	}
	bD = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA32(m, u(bD), 0, 4)))
	bF = m.T0[bE].(func(*base.Module, i) i)(m, K)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
y:
	ak = 0
	*I(p.Add(a, v(u(aj))+1488)) = ak
	if e == ak {
		goto z
	}
	bH = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	bI = *I(p.Add(a, base.MemoryEA32(m, u(bH), 4, 8)))
	*I(p.Add(a, v(u(l1))+v(k[9]))) = bI
z:
	L = *I(p.Add(a, v(u(l0))+20))
	if L == 0 {
		goto A
	}
	bJ = *I(p.Add(a, base.MemoryEA32(m, u(L), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA32(m, u(bJ), 60, 64)))
	m.T0[bK].(func(*base.Module, i))(m, L)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
A:
	bM = *I(p.Add(a, v(u(l0))+16))
	bN = *I(p.Add(a, base.MemoryEA32(m, u(bM), 64, 68)))
	Fn27414(m, bN, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	g = 1
	goto c
w:
	aO = *I(p.Add(a, v(u(l0))+16))
	aP = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 1395, 1396))))
	aQ = aP & 1
	*B(p.Add(a, base.MemoryEA32(m, u(aO), 97, 98))) = b(aQ)
	aR = *I(p.Add(a, v(u(l1))+1024))
	aS = Fn25575(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		g = x
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+16))
	aU = *I(p.Add(a, base.MemoryEA32(m, u(S), 428, 432)))
	if aU == 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(S))+420))
	U = *I(p.Add(a, base.MemoryEA32(m, u(T), 4, 8)))
	if U == 0 {
		goto i
	}
	V = T
	W = U
B:
	aV = Fn12267(m, W, l1, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA32(m, u(V), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA32(m, u(X), 4, 8)))
	if Y != 0 {
		V = X
		W = Y
		goto B
	}
i:
	*I(p.Add(a, v(u(c))+8)) = l1
	h = 0
	l = *I(p.Add(a, base.MemoryEA32(m, u(l1), 5884, 5888)))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(l), 16, 20)))
	if Z == 3 {
		d = h
		o = h
		q = h
		r = h
		goto j
	}
	aa = *I(p.Add(a, v(u(l1))+12))
	ab = *I(p.Add(a, v(u(l))+8))
	if aa != ab {
		goto C
	}
	n = 0
	d = n
	o = n
	q = n
	r = n
j:
	a0 = *I(p.Add(a, v(u(l1))+1024))
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(a0), 4, 8)))
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(a1<<2), 17905328, 17905332)))
	y = a2 & 2097152
	if y == 0 {
		N = 0
		goto D
	}
	al = *J(p.Add(a, v(u(l1))+1392))
	*J(p.Add(a, v(u(l1))+1392)) = al | 262144
	N = al
D:
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA32(m, u(a3), 64, 68)))
	a5 = m.T0[a4].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	ac = 0
	if a5 != 0 {
		G = ac
		goto k
	}
	z = i(*B(p.Add(a, v(u(l0))+8)))
	A = *I(p.Add(a, v(u(l0))+4))
	if A == 0 {
		D = z
		E = A
		goto l
	}
	if z&1 != 0 {
		D = z
		E = A
		goto l
	}
	C = *I(p.Add(a, v(u(l0))+20))
	if C == 0 {
		goto m
	}
	a7 = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(a7), 60, 64)))
	m.T0[a8].(func(*base.Module, i))(m, C)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto e
	}
	ba = i(*B(p.Add(a, v(u(l0))+8)))
	bb = *I(p.Add(a, v(u(l0))+4))
	D = ba
	E = bb
l:
	if E != 0 {
		goto m
	}
	if D&1 == 0 {
		goto f
	}
m:
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA32(m, u(bc), 76, 80)))
	be = m.T0[bd].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	if be != 0 {
		G = ac
		goto k
	}
	bo = *I(p.Add(a, v(u(l0))+4))
	if bo == 0 {
		goto f
	}
	bp = i(*B(p.Add(a, v(u(l0))+8)))
	if bp&1 != 0 {
		goto f
	}
	af = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, base.MemoryEA32(m, u(af), 1488, 1492)))
	if F == 0 {
		goto E
	}
	bq = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA32(m, u(bq), 0, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, F)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
E:
	*I(p.Add(a, v(u(af))+1488)) = 0
f:
	ag = 1
	*B(p.Add(a, v(u(l0))+9)) = b(ag)
	G = ag
k:
	if y == 0 {
		goto F
	}
	*J(p.Add(a, v(u(l1))+1392)) = N
F:
	if d == 0 {
		goto G
	}
	bR = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 4, 12))) = bR
	bu = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA32(m, u(d), 16, 20))) = bu
	*I(p.Add(a, v(u(l1))+8)) = r
	*I(p.Add(a, v(u(l1))+20)) = o
	*I(p.Add(a, v(u(l1))+12)) = q
G:
	ah = *I(p.Add(a, base.MemoryEA32(m, u(c+8), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA32(m, u(ah), 8964, 8968)))
	bw = *I(p.Add(a, base.MemoryEA32(m, u(bv), 72, 76)))
	if bw != 3 {
		goto g
	}
	t = *I(p.Add(a, v(u(ah))+1024))
	bx = *I(p.Add(a, base.MemoryEA32(m, u(t), 8, 12)))
	if bx != 0 {
		goto n
	}
	by = i(*B(p.Add(a, base.MemoryEA32(m, u(t), 1041, 1042))))
	if by&1 != 0 {
		goto n
	}
	ai = *I(p.Add(a, v(u(t))+20))
	if ai == 0 {
		goto g
	}
	bz = *I(p.Add(a, base.MemoryEA32(m, u(ai), 20, 24)))
	if bz == 0 {
		goto g
	}
n:
	bA = 1
	*B(p.Add(a, base.MemoryEA32(m, u(t), 1104, 1105))) = b(bA)
g:
	if G == 0 {
		goto d
	}
	H = 0
	if e == H {
		g = H
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	bC = *I(p.Add(a, base.MemoryEA32(m, u(bB), 4, 8)))
	*I(p.Add(a, v(u(l1))+v(k[9]))) = bC
	g = H
	goto c
s:
	Q = 0
	goto t
u:
	R = Q
	goto v
C:
	*I(p.Add(a, v(u(l1))+12)) = ab
	aX = *I(p.Add(a, v(u(l1))+8))
	aY = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, v(u(l1))+8)) = aY
	aZ = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = Z
	d = l
	o = aZ
	q = aa
	r = aX
	goto j
e:
	bg = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if y == 0 {
		goto H
	}
	*J(p.Add(a, base.MemoryEA32(m, u(l1), 1392, 1400))) = N
H:
	if d == 0 {
		goto I
	}
	bQ = *J(p.Add(a, base.MemoryEA32(m, u(l1), 8, 16)))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 4, 12))) = bQ
	bh = *I(p.Add(a, base.MemoryEA32(m, u(l1), 20, 24)))
	*I(p.Add(a, base.MemoryEA32(m, u(d), 16, 20))) = bh
	*I(p.Add(a, v(u(l1))+8)) = r
	*I(p.Add(a, v(u(l1))+20)) = o
	*I(p.Add(a, v(u(l1))+12)) = q
I:
	ad = *I(p.Add(a, base.MemoryEA32(m, u(c+8), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA32(m, u(ad), 8964, 8968)))
	bj = *I(p.Add(a, base.MemoryEA32(m, u(bi), 72, 76)))
	if bj != 3 {
		goto h
	}
	s = *I(p.Add(a, v(u(ad))+1024))
	bk = *I(p.Add(a, base.MemoryEA32(m, u(s), 8, 12)))
	if bk != 0 {
		goto o
	}
	bl = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 1041, 1042))))
	if bl&1 != 0 {
		goto o
	}
	ae = *I(p.Add(a, v(u(s))+20))
	if ae == 0 {
		goto h
	}
	bm = *I(p.Add(a, base.MemoryEA32(m, u(ae), 20, 24)))
	if bm == 0 {
		goto h
	}
o:
	bn = 1
	*B(p.Add(a, base.MemoryEA32(m, u(s), 1104, 1105))) = b(bn)
h:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
}
func Fn28723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, G, c, H, K, o, L, N, h, O, P, q, r, s, Q, t i
	var l, R, S, d, T, U, V, W, X, k, Y, Z, w, aa, ab, ac i
	var ad, x, ae, af, ag, ah, ai, y, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, z, A, at, C, D, au, av, E, aw, ax, ay, F, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, n, e i
	var ba, bb j
	g = 0
	G = m.G0
	c = G - 560
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 620, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if l1 == g {
		h = g
		goto d
	}
	o = *I(p.Add(a, u(l1)))
	if o == 0 {
		h = g
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	switch L + -2 {
	case 0, 3:
		goto g
	default:
		h = g
	case 2:
		goto r
	}
d:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 551, 1))) = b(O)
	P = *I(p.Add(a, v(u(l1))+620))
	q = Fn9478(m, P)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 896, 4)))
	if r != 0 {
		t = r
		goto s
	}
	s = Fn28607(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+896)) = s
	t = s
s:
	l = q + 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 452, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	switch T + -1 {
	case 0:
		goto t
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto u
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto v
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
m:
	e = 0
c:
	m.G0 = c + 560
	return e
g:
	h = 1
	goto d
r:
	N = Fn28640(m, l1)
	a = m.M
	if N == 0 {
		h = g
		goto d
	}
	goto g
a:
	return 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	e = n
	goto c
b:
	n = 0
	goto n
e:
	*I(p.Add(a, v(u(c))+16)) = 441722
	*I(p.Add(a, v(u(c))+20)) = 1209349
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 14842068, 4)))
	Fn28603(m, l1, 2061, 1081172, a8, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = a7
	goto n
v:
	a2 = *I(p.Add(a, v(u(l1))+620))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i, i) i)(m, l0, a2, l, c+556)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 1 {
		e = 1
		goto c
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if a6 <= -1 {
		goto b
	}
	goto l
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1168, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i) i)(m, l0, d+120, aX, c+556)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 1 {
		e = 1
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if a1 <= -1 {
		goto b
	}
	goto l
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1144, 4)))
	if ay != 0 {
		goto o
	}
	F = *I(p.Add(a, v(u(l1))+844))
	if F == 0 {
		goto e
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 29, 1))))
	if az != 1 {
		goto e
	}
	aA = Fn28717(m, l0, d, l2, c+551, c+552)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto w
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4)))
	e = aC
	goto c
u:
	A = Fn28714(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1144, 4))) = A
	if A != 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(l1))+844))
	if C == 0 {
		goto f
	}
	D = 1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 29, 1))))
	if au != D {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, l0, 14842646, 1, c+556)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4))) = E
	if E == 1 {
		e = D
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if ax != 0 {
		goto b
	}
f:
	*I(p.Add(a, v(u(d))+108)) = 5
	goto j
i:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i) i)(m, l0, c+552, c+556)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 1 {
		e = 1
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	switch aq + 1 {
	default:
		goto b
	case 2:
		goto x
	}
h:
	if K&255 != 0 {
		goto y
	}
	w = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, 10836855, w, c+556)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 1 {
		e = w
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if ad != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	goto m
t:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, l0, c+552, c+556)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 1 {
		e = 1
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if X != 21 {
		goto b
	}
	k = *I(p.Add(a, v(u(c))+552))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))))
	if Y != 0 {
		goto b
	}
	ba = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1148, 8))) = ba
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+1164)), 0, 4))) = Z
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1156)), 0, 8))) = bb
	*I(p.Add(a, v(u(d))+108)) = 2
	goto h
y:
	x = 32
	ae = *I(p.Add(a, v(u(l1))+620))
	af = Fn16313(m, c+x, x, ae, q, d+1148, 20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto z
	}
	*I(p.Add(a, u(c))) = 441722
	*I(p.Add(a, v(u(c))+4)) = 412666
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 14842068, 4)))
	Fn28603(m, l1, 2061, 1081172, ah, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
z:
	y = 32
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l0, c+y, y, c+556)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 1 {
		e = 1
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	if am != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+108)) = 3
	goto i
x:
	ar = *I(p.Add(a, v(u(c))+552))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	switch as + -3 {
	case 0:
		goto A
	case 1:
	default:
		goto b
	}
	if h != 0 {
		goto B
	}
	z = 4
C:
	*I(p.Add(a, v(u(d))+108)) = z
	e = 1
	goto c
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	goto m
B:
	z = 7
	goto C
o:
	aE = *I(p.Add(a, v(u(l1))+620))
	aF = Fn28718(m, d, c+32, aE, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+28)) = 1024
	aH = *I(p.Add(a, v(u(d))+1144))
	f = Fn3356(m, aH, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	aJ = Fn2582(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 1 {
		goto q
	}
	aL = Fn4637(m, f, 4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 1 {
		goto q
	}
	aN = Fn2587(m, f, d+120, c+28, c+32, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 < aN {
		goto D
	}
q:
	Fn3351(m, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	aQ = i(*B(p.Add(a, v(u(c))+551)))
	if aQ != 1 {
		goto b
	}
	aR = *I(p.Add(a, v(u(d))+1144))
	Fn3229(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
w:
	aD = *I(p.Add(a, v(u(d))+1144))
	if aD == 0 {
		goto e
	}
	goto o
D:
	Fn3351(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = i(*B(p.Add(a, v(u(c))+551)))
	if aU != 1 {
		goto E
	}
	aV = *I(p.Add(a, v(u(d))+1144))
	Fn3229(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
E:
	*I(p.Add(a, v(u(d))+108)) = 6
	goto k
}
func Fn31001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, b, G, ad, ae, af, ag, by, bz, bA, bB, ah, ai, aj, bC, ak i
	var bD, al, am, an, ao, ap, aq, bE, bF, bG, H, bH, g, t, ar, w i
	var as, at, au, av, aw, ax, bI, ay, az, bJ, aA, bK, aB, l, h, n i
	var aC, bL, bM, bN, aD, bO, bP, bQ, bR, bS, bT, aE, aF, bU, aG, bV i
	var aH, aI, bW, aJ, bX, aK, aL, x, y, aM, bY, d, bZ, b0, b1, b2 i
	var b3, b4, b5, aN, aO, b6, aP, b7, aQ, b8, aR, aS, b9, aT, ca, aU i
	var aV, z, A, B, aW, cb, c, cc, cd, ce, cf, cg, ch, ci, cj, aX i
	var ck, aY, aZ, cl, o, k, q, a0, cm, cn, co, a1, cp, cq, cr, cs i
	var ct, cu, C, cv, K, cw, cx, D, a2, a3, a4, cy, a5, a6, a7, a8 i
	var cz, a9, ba, bb, bc, cA, E, r, cB, bd, be, bf, bg, cC, cD, cE i
	var L, N, bh, cF, cG, e, s, O, bi, bj, cH, cI, bk, cJ, P, bl i
	var bm, bn, bo, cK, cL, cM, Q, cN, F, bp, cO, R, bq, cP, cQ, br i
	var cR, S, T, U, cS, bs, f i
	var cT, cU, cV, cW, cX, cY, cZ, c0, bt, c1, c2, c3, c4, c5, bu, c6 j
	var c7, c8, V, W, X, c9, da, db, dc, bv, dd, de, df, dg, Y, Z j
	var aa, ab, dh, di, dj, bw, dk, dl, dm, dn, do, dp, dq, dr, ds, dt j
	var ac j
	_, _, _, _, _, _, _, _, _ = bI, bU, bV, bZ, b6, b7, b8, ck, cl
	bx = m.G0
	b = bx - 432
	m.G0 = b
	G = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ad != ae {
		goto m
	}
	ah = 0
n:
	switch ah {
	case 0, 1:
		f = G
		goto a
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	aX = b + 328
	dh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = dh
	ck = Fn31002(m, aX, 2)
	a = m.M
	di = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = di
	aY = 1
	aZ = b + 312
	dj = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = dj
	cl = Fn31002(m, aZ, aY)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8)))
	*J(p.Add(a, v(u(b))+304)) = bw
	dk = *J(p.Add(a, v(u(b))+320))
	*J(p.Add(a, v(u(b))+24)) = dk
	dl = *J(p.Add(a, v(u(b))+312))
	*J(p.Add(a, v(u(b))+16)) = dl
	*J(p.Add(a, v(u(b))+8)) = bw
	o = b + 24
	k = b + 16
	q = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	cn = Fn30988(m, l2, a0, cm)
	a = m.M
	co = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	a1 = Fn30988(m, l2, co, a0)
	a = m.M
	if cn != 0 {
		goto s
	}
	if a1 == 0 {
		goto b
	}
	Fn30989(m, k, q)
	a = m.M
	cp = *I(p.Add(a, v(u(k))+4))
	cq = *I(p.Add(a, v(u(o))+4))
	cr = Fn30988(m, l2, cp, cq)
	a = m.M
	if cr == 0 {
		goto b
	}
	Fn30989(m, o, k)
	a = m.M
f:
	dm = *J(p.Add(a, v(u(b))+328))
	*J(p.Add(a, v(u(b))+296)) = dm
	C = b + 296
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	K = *I(p.Add(a, u(C)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cx = base.I32_div_s(cv-cw, i(168))
	D = cx + 1
	if D < 1 {
		goto t
	}
	a2 = 24
	a3 = base.I32_div_u_s(D, a2)
	a4 = K + a3<<2
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a9 = cy + (D-a3*a2)*168
	ba = a4
u:
	*I(p.Add(a, v(u(C))+4)) = a9
	*I(p.Add(a, u(C))) = ba
	bb = b + 152
	bc = b + 136
	cA = *I(p.Add(a, v(u(b))+300))
	E = 0
	r = cA
g:
	cB = *I(p.Add(a, v(u(l1))+4))
	if r == cB {
		f = aY
		goto a
	}
	bd = *I(p.Add(a, v(u(b))+332))
	be = 44
	bf = r + be
	bg = bd + be
	cC = Fn29683(m, bf, bg)
	a = m.M
	if cC == 0 {
		goto v
	}
	L = 1
h:
	if L == 0 {
		S = E
		goto i
	}
	N = *I(p.Add(a, v(u(b))+300))
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = dn
	bh = b + 144
	do = *J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = do
	*I(p.Add(a, v(u(b))+128)) = 10841320
	base.MemoryCopy(m, bb, N+24, i(144))
	cF = *I(p.Add(a, v(u(b))+332))
	cG = *I(p.Add(a, v(u(b))+328))
	dp = *J(p.Add(a, v(u(b))+296))
	*J(p.Add(a, v(u(b))+328)) = dp
	e = cF
	s = cG
w:
	O = *I(p.Add(a, v(u(b))+332))
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = dq
	bi = 16
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(e+bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+bi)), 0, 8))) = dr
	bj = 24
	base.MemoryCopy(m, O+bj, e+bj, i(144))
	*I(p.Add(a, v(u(b))+332)) = e
	*I(p.Add(a, v(u(b))+328)) = s
	cH = *I(p.Add(a, v(u(l0))+4))
	if e == cH {
		F = e
		goto x
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if e != cI {
		P = e
		bl = s
		goto y
	}
	bk = s + -4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	P = cJ + 4032
	bl = bk
y:
	bm = P + -168
	bn = b + 172
	bo = P + -124
	cK = Fn29683(m, bn, bo)
	a = m.M
	if cK == 0 {
		goto z
	}
	Q = 1
j:
	if Q != 0 {
		e = bm
		s = bl
		goto w
	}
	cN = *I(p.Add(a, v(u(b))+332))
	F = cN
x:
	ds = *J(p.Add(a, u(bc)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = ds
	dt = *J(p.Add(a, u(bh)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+16)), 0, 8))) = dt
	base.MemoryCopy(m, F+24, bb, i(144))
	bp = E + 1
	if bp != 8 {
		S = bp
		goto i
	}
	cO = *I(p.Add(a, v(u(b))+300))
	R = cO + 168
	*I(p.Add(a, v(u(b))+300)) = R
	bq = *I(p.Add(a, v(u(b))+296))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	if R-cP != 4032 {
		br = R
		goto A
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4)))
	br = cQ
A:
	cR = *I(p.Add(a, v(u(l1))+4))
	f = base.B2i32(br == cR)
a:
	m.G0 = b + 432
	return f
r:
	c9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = c9
	aN = 1
	aO = b + 360
	da = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = da
	b6 = Fn31002(m, aO, aN)
	a = m.M
	aP = b + 352
	db = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = db
	b7 = Fn31002(m, aP, 2)
	a = m.M
	aQ = b + 344
	dc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = dc
	b8 = Fn31002(m, aQ, 3)
	a = m.M
	aR = *I(p.Add(a, v(u(l1))+4))
	aS = *I(p.Add(a, u(l1)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aR != b9 {
		aU = aR
		goto B
	}
	aT = aS + -4
	*I(p.Add(a, u(l1))) = aT
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = ca + 4032
B:
	*I(p.Add(a, v(u(l1))+4)) = aU + -168
	bv = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+336)) = bv
	dd = *J(p.Add(a, v(u(b))+368))
	*J(p.Add(a, v(u(b))+120)) = dd
	de = *J(p.Add(a, v(u(b))+360))
	*J(p.Add(a, v(u(b))+112)) = de
	df = *J(p.Add(a, v(u(b))+352))
	*J(p.Add(a, v(u(b))+104)) = df
	dg = *J(p.Add(a, v(u(b))+344))
	*J(p.Add(a, v(u(b))+96)) = dg
	*J(p.Add(a, v(u(b))+88)) = bv
	aV = b + 120
	z = b + 112
	A = b + 104
	B = b + 96
	aW = b + 88
	cb = m.G0
	c = cb - 64
	m.G0 = c
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = ab
	*J(p.Add(a, u(c))) = aa
	*J(p.Add(a, v(u(c))+24)) = Y
	*J(p.Add(a, v(u(c))+8)) = Z
	*J(p.Add(a, v(u(c))+48)) = ab
	*J(p.Add(a, v(u(c))+40)) = Z
	*J(p.Add(a, v(u(c))+32)) = aa
	Fn30992(m, c+24, c+16, c+8, c, l2)
	a = m.M
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	cd = Fn30988(m, l2, cc, base.I32_wrap_i64(j(v(aa)>>32)))
	a = m.M
	if cd == 0 {
		goto c
	}
	Fn30989(m, B, aW)
	a = m.M
	ce = *I(p.Add(a, v(u(B))+4))
	cf = Fn30988(m, l2, ce, base.I32_wrap_i64(j(v(Z)>>32)))
	a = m.M
	if cf == 0 {
		goto c
	}
	Fn30989(m, A, B)
	a = m.M
	cg = *I(p.Add(a, v(u(A))+4))
	ch = Fn30988(m, l2, cg, base.I32_wrap_i64(j(v(ab)>>32)))
	a = m.M
	if ch == 0 {
		goto c
	}
	Fn30989(m, z, A)
	a = m.M
	ci = *I(p.Add(a, v(u(z))+4))
	cj = Fn30988(m, l2, ci, base.I32_wrap_i64(j(v(Y)>>32)))
	a = m.M
	if cj == 0 {
		goto c
	}
	Fn30989(m, aV, z)
	a = m.M
c:
	m.G0 = c + 64
	f = aN
	goto a
q:
	c3 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 8))) = c3
	aE = 1
	aF = b + 392
	c4 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = c4
	bU = Fn31002(m, aF, aE)
	a = m.M
	aG = b + 384
	c5 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = c5
	bV = Fn31002(m, aG, 2)
	a = m.M
	aH = *I(p.Add(a, v(u(l1))+4))
	aI = *I(p.Add(a, u(l1)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if aH != bW {
		aK = aH
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, u(l1))) = aJ
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = bX + 4032
C:
	*I(p.Add(a, v(u(l1))+4)) = aK + -168
	bu = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+376)) = bu
	c6 = *J(p.Add(a, v(u(b))+400))
	*J(p.Add(a, v(u(b))+80)) = c6
	c7 = *J(p.Add(a, v(u(b))+392))
	*J(p.Add(a, v(u(b))+72)) = c7
	c8 = *J(p.Add(a, v(u(b))+384))
	*J(p.Add(a, v(u(b))+64)) = c8
	*J(p.Add(a, v(u(b))+56)) = bu
	aL = b + 80
	x = b + 72
	y = b + 64
	aM = b + 56
	bY = m.G0
	d = bY - 48
	m.G0 = d
	V = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(d))+8)) = X
	*J(p.Add(a, v(u(d))+16)) = V
	*J(p.Add(a, u(d))) = W
	*J(p.Add(a, v(u(d))+32)) = X
	*J(p.Add(a, v(u(d))+24)) = W
	bZ = Fn30991(m, d+16, d+8, d, l2)
	a = m.M
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	b1 = Fn30988(m, l2, b0, base.I32_wrap_i64(j(v(W)>>32)))
	a = m.M
	if b1 == 0 {
		goto e
	}
	Fn30989(m, y, aM)
	a = m.M
	b2 = *I(p.Add(a, v(u(y))+4))
	b3 = Fn30988(m, l2, b2, base.I32_wrap_i64(j(v(X)>>32)))
	a = m.M
	if b3 == 0 {
		goto e
	}
	Fn30989(m, x, y)
	a = m.M
	b4 = *I(p.Add(a, v(u(x))+4))
	b5 = Fn30988(m, l2, b4, base.I32_wrap_i64(j(v(V)>>32)))
	a = m.M
	if b5 == 0 {
		goto e
	}
	Fn30989(m, aL, x)
	a = m.M
e:
	m.G0 = d + 48
	f = aE
	goto a
p:
	cZ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 8))) = cZ
	aw = 1
	ax = b + 416
	c0 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = c0
	bI = Fn31002(m, ax, aw)
	a = m.M
	ay = *I(p.Add(a, v(u(l1))+4))
	az = *I(p.Add(a, u(l1)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if ay != bJ {
		aB = ay
		goto D
	}
	aA = az + -4
	*I(p.Add(a, u(l1))) = aA
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = bK + 4032
D:
	*I(p.Add(a, v(u(l1))+4)) = aB + -168
	bt = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+408)) = bt
	c1 = *J(p.Add(a, v(u(b))+424))
	*J(p.Add(a, v(u(b))+48)) = c1
	c2 = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, v(u(b))+40)) = c2
	*J(p.Add(a, v(u(b))+32)) = bt
	l = b + 48
	h = b + 40
	n = b + 32
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bM = Fn30988(m, l2, aC, bL)
	a = m.M
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aD = Fn30988(m, l2, bN, aC)
	a = m.M
	if bM != 0 {
		goto E
	}
	if aD == 0 {
		goto d
	}
	Fn30989(m, h, n)
	a = m.M
	bO = *I(p.Add(a, v(u(h))+4))
	bP = *I(p.Add(a, v(u(l))+4))
	bQ = Fn30988(m, l2, bO, bP)
	a = m.M
	if bQ == 0 {
		goto d
	}
	Fn30989(m, l, h)
	a = m.M
k:
	f = aw
	goto a
o:
	ai = *I(p.Add(a, v(u(l1))+4))
	aj = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ai != bC {
		al = ai
		goto F
	}
	ak = aj + -4
	*I(p.Add(a, u(l1))) = ak
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = bD + 4032
F:
	*I(p.Add(a, v(u(l1))+4)) = al + -168
	am = *I(p.Add(a, v(u(l1))+4))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = 44
	ap = am + ao
	aq = an + ao
	bE = Fn29683(m, ap, aq)
	a = m.M
	if bE == 0 {
		goto G
	}
	H = 1
l:
	if H == 0 {
		f = G
		goto a
	}
	bH = m.G0
	g = bH - 176
	m.G0 = g
	t = *I(p.Add(a, v(u(l1))+4))
	ar = g + 168
	w = *I(p.Add(a, v(u(l0))+4))
	as = w + 16
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = cU
	at = w + 24
	base.MemoryCopy(m, g+8, at, i(144))
	au = t + 16
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(as))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(w))+8)) = cW
	av = t + 24
	base.MemoryCopy(m, at, av, i(144))
	cX = *J(p.Add(a, u(ar)))
	*J(p.Add(a, u(au))) = cX
	cY = *J(p.Add(a, v(u(g))+160))
	*J(p.Add(a, v(u(t))+8)) = cY
	base.MemoryCopy(m, av, g+8, i(144))
	m.G0 = g + 176
	f = G
	goto a
m:
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bz = base.I32_div_s(ad-by, i(168))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bB = base.I32_div_s(ae-bA, i(-168))
	ah = i(u(af-ag)>>2)*24 + bz + bB
	goto n
G:
	bF = Fn29684(m, ap, aq)
	a = m.M
	if bF == 0 {
		H = 0
		goto l
	}
	bG = Fn31003(m, am, an)
	a = m.M
	H = bG
	goto l
d:
	goto k
E:
	if aD != 0 {
		Fn30989(m, l, n)
		a = m.M
		goto k
	}
	Fn30989(m, l, h)
	a = m.M
	bR = *I(p.Add(a, v(u(n))+4))
	bS = *I(p.Add(a, v(u(h))+4))
	bT = Fn30988(m, l2, bR, bS)
	a = m.M
	if bT == 0 {
		goto d
	}
	Fn30989(m, h, n)
	a = m.M
	goto d
b:
	goto f
s:
	if a1 != 0 {
		Fn30989(m, o, q)
		a = m.M
		goto f
	}
	Fn30989(m, o, k)
	a = m.M
	cs = *I(p.Add(a, v(u(q))+4))
	ct = *I(p.Add(a, v(u(k))+4))
	cu = Fn30988(m, l2, cs, ct)
	a = m.M
	if cu == 0 {
		goto b
	}
	Fn30989(m, k, q)
	a = m.M
	goto b
t:
	a5 = 23 - D
	a6 = 24
	a7 = base.I32_div_u_s(a5, a6)
	a8 = K - a7<<2
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = (a7*a6-a5)*168 + cz + 3864
	ba = a8
	goto u
i:
	ac = *J(p.Add(a, v(u(b))+296))
	*J(p.Add(a, v(u(b))+328)) = ac
	T = base.I32_wrap_i64(j(v(ac)>>32)) + 168
	*I(p.Add(a, v(u(b))+300)) = T
	U = base.I32_wrap_i64(ac)
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T-cS != 4032 {
		E = S
		r = T
		goto g
	}
	*I(p.Add(a, v(u(b))+296)) = U + 4
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*I(p.Add(a, v(u(b))+300)) = bs
	E = S
	r = bs
	goto g
v:
	cD = Fn29684(m, bf, bg)
	a = m.M
	if cD == 0 {
		L = 0
		goto h
	}
	cE = Fn31003(m, r, bd)
	a = m.M
	L = cE
	goto h
z:
	cL = Fn29684(m, bn, bo)
	a = m.M
	if cL == 0 {
		Q = 0
		goto j
	}
	cM = Fn31003(m, b+128, bm)
	a = m.M
	Q = cM
	goto j
}
func Fn32357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var an, c, ao, ap, aq, ar, as, at, au, av, E, n, o, q, r, F i
	var G, aw, ax, s, K, d, t, L, N, O, f, w, ay, az, aA, aB i
	var x, P, Q, aC, aD, aE, R, y, aF, S, aG, T, aH, U, V, z i
	var aI, aJ, aK, aL, l, aM, aN, aO, aP, aQ, aR, aS, W, e, A, X i
	var Y, Z, aT, aU, g, aV, aW, C, aa, ab, aX, aY, aZ, ac, D, a0 i
	var ad, a1, ae, a2, af, a3, a4, a5, a6, a7, a8, a9, ba, ag, ah, bb i
	var bc, k, bd, be, bf, bg, bh, ai, bi, bj, bk, bl, bm, aj, bn, bo i
	var ak, bp, bq, al, br, bs, am, bt i
	var bu, bv j
	_, _ = bh, bk
	an = m.G0
	c = an - 320
	m.G0 = c
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ao != 1 {
		goto f
	}
	ap = *I(p.Add(a, v(u(l2))+64))
	aq = *I(p.Add(a, v(u(l2))+68))
	if u(ap+1) < u(aq) {
		goto b
	}
f:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if ar != 1 {
		goto g
	}
	as = *I(p.Add(a, v(u(l5))+64))
	at = *I(p.Add(a, v(u(l5))+68))
	if u(as+1) < u(at) {
		goto b
	}
g:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	av = *I(p.Add(a, v(u(l2))+12))
	E = au + av*20
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = o
	*I(p.Add(a, v(u(c))+312)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = q
	r = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(c))+304)) = r
	F = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+300)) = aw
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = ax
	s = 0
	*I(p.Add(a, v(u(c))+292)) = s
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = s
	K = c + 312
	d = c + 292
	t = c + 288
	L = c + 284
	N = c + 300
	O = c + 296
	f = 24
	w = l5 + f
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	az = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ay + az*f
	aA = *I(p.Add(a, u(K)))
	aB = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aA + aB*f + f
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = x + f
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = x
	P = x
h:
	Q = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, u(L)))
	if Q == aC {
		R = P
		goto i
	}
	aD = Fn29510(m, G, Q, l2+f, w, l9)
	a = m.M
	if aD != 0 {
		goto j
	}
	aE = *I(p.Add(a, u(t)))
	R = aE
i:
	*I(p.Add(a, u(d))) = R
	T = 1
	*B(p.Add(a, v(u(c))+280)) = b(T)
	*I(p.Add(a, v(u(c))+276)) = o
	*I(p.Add(a, v(u(c))+272)) = n
	aH = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aH
	Fn29670(m, c+268, T)
	a = m.M
	U = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = U
	V = 24
	*I(p.Add(a, v(u(c))+288)) = U + V
	z = l2 + V
	Fn29670(m, c+268, 1)
	a = m.M
k:
	aI = *I(p.Add(a, v(u(c))+288))
	aJ = *I(p.Add(a, v(u(c))+284))
	if aI == aJ {
		goto b
	}
	aK = *I(p.Add(a, v(u(c))+292))
	aL = Fn29510(m, 0-G, aK, z, w, l9)
	a = m.M
	if aL != 0 {
		goto b
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	aM = 1
	*B(p.Add(a, v(u(c))+260)) = b(aM)
	*I(p.Add(a, v(u(c))+256)) = o
	*I(p.Add(a, v(u(c))+252)) = n
	aN = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = aN
	aO = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = aO
	aP = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = aP
	aQ = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = aQ
	*I(p.Add(a, v(u(c))+232)) = l2
	aR = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+228)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = aS
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	W = c + 304
	e = c + 220
	A = c + 216
	X = c + 212
	Y = c + 228
	Z = c + 224
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aU = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aT + aU*g
	aV = *I(p.Add(a, u(W)))
	aW = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = aV + aW*g + g
	C = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	aa = C
l:
	ab = *I(p.Add(a, u(e)))
	aX = *I(p.Add(a, u(X)))
	if ab == aX {
		ac = aa
		goto m
	}
	aY = Fn29510(m, F, ab, l5+g, z, l9)
	a = m.M
	if aY != 0 {
		goto n
	}
	aZ = *I(p.Add(a, u(A)))
	ac = aZ
m:
	*I(p.Add(a, u(e))) = ac
	ae = 1
	*B(p.Add(a, v(u(c))+208)) = b(ae)
	*I(p.Add(a, v(u(c))+204)) = q
	*I(p.Add(a, v(u(c))+200)) = r
	a2 = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = a2
	Fn29670(m, c+196, ae)
	a = m.M
	af = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = af
	*I(p.Add(a, v(u(c))+216)) = af + 24
	Fn29670(m, c+196, 1)
	a = m.M
o:
	a3 = *I(p.Add(a, v(u(c))+216))
	a4 = *I(p.Add(a, v(u(c))+212))
	if a3 == a4 {
		goto c
	}
	a5 = *I(p.Add(a, v(u(c))+220))
	a6 = Fn29510(m, 0-F, a5, w, z, l9)
	a = m.M
	if a6 != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l2))+12))
	a8 = *I(p.Add(a, v(u(l5))+12))
	if a7 != a8 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l2))+16))
	ba = *I(p.Add(a, v(u(l5))+16))
	if a9 != ba {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ag = *I(p.Add(a, v(u(c))+228))
	ah = *I(p.Add(a, v(u(c))+300))
	if l7 == 0 {
		goto q
	}
	if ah < ag {
		goto d
	}
q:
	if ah < ag {
		goto a
	}
e:
	bm = *I(p.Add(a, v(u(c))+220))
	aj = 24
	*I(p.Add(a, v(u(c))+220)) = bm + aj
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bn + aj
	bo = *I(p.Add(a, v(u(c))+228))
	ak = 1
	*I(p.Add(a, v(u(c))+228)) = bo + ak
	Fn29670(m, c+196, ak)
	a = m.M
	bp = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bp + 1
	goto o
b:
	m.G0 = c + 320
	return 1
j:
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + 24
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	S = 1
	*I(p.Add(a, u(N))) = aF + S
	*I(p.Add(a, u(t))) = y
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = aG + S
	P = y
	goto h
n:
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ad = 1
	*I(p.Add(a, u(Y))) = a0 + ad
	*I(p.Add(a, u(A))) = D
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = a1 + ad
	aa = D
	goto l
c:
	bq = *I(p.Add(a, v(u(c))+292))
	al = 24
	*I(p.Add(a, v(u(c))+292)) = bq + al
	br = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = br + al
	bs = *I(p.Add(a, v(u(c))+300))
	am = 1
	*I(p.Add(a, v(u(c))+300)) = bs + am
	Fn29670(m, c+268, am)
	a = m.M
	bt = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bt + 1
	goto k
a:
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = q
	*I(p.Add(a, v(u(c))+180)) = r
	bd = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bd
	be = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = be
	bf = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bf
	bg = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bg
	*I(p.Add(a, v(u(c))+160)) = l5
	*H(p.Add(a, v(u(c))+28)) = h(k)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	bh = Fn29511(m, c+32)
	a = m.M
	ai = -1
	*I(p.Add(a, v(u(c))+52)) = ai
	*I(p.Add(a, v(u(c))+36)) = l0
	*I(p.Add(a, v(u(c))+116)) = ai
	*I(p.Add(a, v(u(c))+100)) = l3
	bi = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bi
	bu = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+40)) = bu
	bj = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bj
	bv = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+104)) = bv
	bk = Fn32361(m, c+232, c+160, c, l8, l9, l10)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto r
	}
	goto e
d:
	bb = *I(p.Add(a, v(u(c))+224))
	bc = *I(p.Add(a, v(u(c))+296))
	if bb == bc+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
r:
	return 0
}
func Fn33033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, b, G, ad, ae, af, ag, by, bz, bA, bB, ah, ai, aj, bC, ak i
	var bD, al, am, an, ao, ap, aq, bE, bF, bG, H, bH, g, t, ar, w i
	var as, at, au, av, aw, ax, bI, ay, az, bJ, aA, bK, aB, l, h, n i
	var aC, bL, bM, bN, aD, bO, bP, bQ, bR, bS, bT, aE, aF, bU, aG, bV i
	var aH, aI, bW, aJ, bX, aK, aL, x, y, aM, bY, d, bZ, b0, b1, b2 i
	var b3, b4, b5, aN, aO, b6, aP, b7, aQ, b8, aR, aS, b9, aT, ca, aU i
	var aV, z, A, B, aW, cb, c, cc, cd, ce, cf, cg, ch, ci, cj, aX i
	var ck, aY, aZ, cl, o, k, q, a0, cm, cn, co, a1, cp, cq, cr, cs i
	var ct, cu, C, cv, K, cw, cx, D, a2, a3, a4, cy, a5, a6, a7, a8 i
	var cz, a9, ba, bb, bc, cA, E, r, cB, bd, be, bf, bg, cC, cD, cE i
	var L, N, bh, cF, cG, e, s, O, bi, bj, cH, cI, bk, cJ, P, bl i
	var bm, bn, bo, cK, cL, cM, Q, cN, F, bp, cO, R, bq, cP, cQ, br i
	var cR, S, T, U, cS, bs, f i
	var cT, cU, cV, cW, cX, cY, cZ, c0, bt, c1, c2, c3, c4, c5, bu, c6 j
	var c7, c8, V, W, X, c9, da, db, dc, bv, dd, de, df, dg, Y, Z j
	var aa, ab, dh, di, dj, bw, dk, dl, dm, dn, do, dp, dq, dr, ds, dt j
	var ac j
	_, _, _, _, _, _, _, _, _ = bI, bU, bV, bZ, b6, b7, b8, ck, cl
	bx = m.G0
	b = bx - 432
	m.G0 = b
	G = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ad != ae {
		goto m
	}
	ah = 0
n:
	switch ah {
	case 0, 1:
		f = G
		goto a
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	}
	aX = b + 328
	dh = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = dh
	ck = Fn33034(m, aX, 2)
	a = m.M
	di = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = di
	aY = 1
	aZ = b + 312
	dj = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = dj
	cl = Fn33034(m, aZ, aY)
	a = m.M
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8)))
	*J(p.Add(a, v(u(b))+304)) = bw
	dk = *J(p.Add(a, v(u(b))+320))
	*J(p.Add(a, v(u(b))+24)) = dk
	dl = *J(p.Add(a, v(u(b))+312))
	*J(p.Add(a, v(u(b))+16)) = dl
	*J(p.Add(a, v(u(b))+8)) = bw
	o = b + 24
	k = b + 16
	q = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	cn = Fn33020(m, l2, a0, cm)
	a = m.M
	co = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	a1 = Fn33020(m, l2, co, a0)
	a = m.M
	if cn != 0 {
		goto s
	}
	if a1 == 0 {
		goto b
	}
	Fn33021(m, k, q)
	a = m.M
	cp = *I(p.Add(a, v(u(k))+4))
	cq = *I(p.Add(a, v(u(o))+4))
	cr = Fn33020(m, l2, cp, cq)
	a = m.M
	if cr == 0 {
		goto b
	}
	Fn33021(m, o, k)
	a = m.M
f:
	dm = *J(p.Add(a, v(u(b))+328))
	*J(p.Add(a, v(u(b))+296)) = dm
	C = b + 296
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	K = *I(p.Add(a, u(C)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cx = base.I32_div_s(cv-cw, i(168))
	D = cx + 1
	if D < 1 {
		goto t
	}
	a2 = 24
	a3 = base.I32_div_u_s(D, a2)
	a4 = K + a3<<2
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a9 = cy + (D-a3*a2)*168
	ba = a4
u:
	*I(p.Add(a, v(u(C))+4)) = a9
	*I(p.Add(a, u(C))) = ba
	bb = b + 152
	bc = b + 136
	cA = *I(p.Add(a, v(u(b))+300))
	E = 0
	r = cA
g:
	cB = *I(p.Add(a, v(u(l1))+4))
	if r == cB {
		f = aY
		goto a
	}
	bd = *I(p.Add(a, v(u(b))+332))
	be = 44
	bf = r + be
	bg = bd + be
	cC = Fn29683(m, bf, bg)
	a = m.M
	if cC == 0 {
		goto v
	}
	L = 1
h:
	if L == 0 {
		S = E
		goto i
	}
	N = *I(p.Add(a, v(u(b))+300))
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = dn
	bh = b + 144
	do = *J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = do
	*I(p.Add(a, v(u(b))+128)) = 10841392
	base.MemoryCopy(m, bb, N+24, i(144))
	cF = *I(p.Add(a, v(u(b))+332))
	cG = *I(p.Add(a, v(u(b))+328))
	dp = *J(p.Add(a, v(u(b))+296))
	*J(p.Add(a, v(u(b))+328)) = dp
	e = cF
	s = cG
w:
	O = *I(p.Add(a, v(u(b))+332))
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = dq
	bi = 16
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(e+bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+bi)), 0, 8))) = dr
	bj = 24
	base.MemoryCopy(m, O+bj, e+bj, i(144))
	*I(p.Add(a, v(u(b))+332)) = e
	*I(p.Add(a, v(u(b))+328)) = s
	cH = *I(p.Add(a, v(u(l0))+4))
	if e == cH {
		F = e
		goto x
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if e != cI {
		P = e
		bl = s
		goto y
	}
	bk = s + -4
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	P = cJ + 4032
	bl = bk
y:
	bm = P + -168
	bn = b + 172
	bo = P + -124
	cK = Fn29683(m, bn, bo)
	a = m.M
	if cK == 0 {
		goto z
	}
	Q = 1
j:
	if Q != 0 {
		e = bm
		s = bl
		goto w
	}
	cN = *I(p.Add(a, v(u(b))+332))
	F = cN
x:
	ds = *J(p.Add(a, u(bc)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = ds
	dt = *J(p.Add(a, u(bh)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+16)), 0, 8))) = dt
	base.MemoryCopy(m, F+24, bb, i(144))
	bp = E + 1
	if bp != 8 {
		S = bp
		goto i
	}
	cO = *I(p.Add(a, v(u(b))+300))
	R = cO + 168
	*I(p.Add(a, v(u(b))+300)) = R
	bq = *I(p.Add(a, v(u(b))+296))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	if R-cP != 4032 {
		br = R
		goto A
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4)))
	br = cQ
A:
	cR = *I(p.Add(a, v(u(l1))+4))
	f = base.B2i32(br == cR)
a:
	m.G0 = b + 432
	return f
r:
	c9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = c9
	aN = 1
	aO = b + 360
	da = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = da
	b6 = Fn33034(m, aO, aN)
	a = m.M
	aP = b + 352
	db = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = db
	b7 = Fn33034(m, aP, 2)
	a = m.M
	aQ = b + 344
	dc = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = dc
	b8 = Fn33034(m, aQ, 3)
	a = m.M
	aR = *I(p.Add(a, v(u(l1))+4))
	aS = *I(p.Add(a, u(l1)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aR != b9 {
		aU = aR
		goto B
	}
	aT = aS + -4
	*I(p.Add(a, u(l1))) = aT
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = ca + 4032
B:
	*I(p.Add(a, v(u(l1))+4)) = aU + -168
	bv = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+336)) = bv
	dd = *J(p.Add(a, v(u(b))+368))
	*J(p.Add(a, v(u(b))+120)) = dd
	de = *J(p.Add(a, v(u(b))+360))
	*J(p.Add(a, v(u(b))+112)) = de
	df = *J(p.Add(a, v(u(b))+352))
	*J(p.Add(a, v(u(b))+104)) = df
	dg = *J(p.Add(a, v(u(b))+344))
	*J(p.Add(a, v(u(b))+96)) = dg
	*J(p.Add(a, v(u(b))+88)) = bv
	aV = b + 120
	z = b + 112
	A = b + 104
	B = b + 96
	aW = b + 88
	cb = m.G0
	c = cb - 64
	m.G0 = c
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = ab
	*J(p.Add(a, u(c))) = aa
	*J(p.Add(a, v(u(c))+24)) = Y
	*J(p.Add(a, v(u(c))+8)) = Z
	*J(p.Add(a, v(u(c))+48)) = ab
	*J(p.Add(a, v(u(c))+40)) = Z
	*J(p.Add(a, v(u(c))+32)) = aa
	Fn33024(m, c+24, c+16, c+8, c, l2)
	a = m.M
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	cd = Fn33020(m, l2, cc, base.I32_wrap_i64(j(v(aa)>>32)))
	a = m.M
	if cd == 0 {
		goto c
	}
	Fn33021(m, B, aW)
	a = m.M
	ce = *I(p.Add(a, v(u(B))+4))
	cf = Fn33020(m, l2, ce, base.I32_wrap_i64(j(v(Z)>>32)))
	a = m.M
	if cf == 0 {
		goto c
	}
	Fn33021(m, A, B)
	a = m.M
	cg = *I(p.Add(a, v(u(A))+4))
	ch = Fn33020(m, l2, cg, base.I32_wrap_i64(j(v(ab)>>32)))
	a = m.M
	if ch == 0 {
		goto c
	}
	Fn33021(m, z, A)
	a = m.M
	ci = *I(p.Add(a, v(u(z))+4))
	cj = Fn33020(m, l2, ci, base.I32_wrap_i64(j(v(Y)>>32)))
	a = m.M
	if cj == 0 {
		goto c
	}
	Fn33021(m, aV, z)
	a = m.M
c:
	m.G0 = c + 64
	f = aN
	goto a
q:
	c3 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 8))) = c3
	aE = 1
	aF = b + 392
	c4 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = c4
	bU = Fn33034(m, aF, aE)
	a = m.M
	aG = b + 384
	c5 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = c5
	bV = Fn33034(m, aG, 2)
	a = m.M
	aH = *I(p.Add(a, v(u(l1))+4))
	aI = *I(p.Add(a, u(l1)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if aH != bW {
		aK = aH
		goto C
	}
	aJ = aI + -4
	*I(p.Add(a, u(l1))) = aJ
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = bX + 4032
C:
	*I(p.Add(a, v(u(l1))+4)) = aK + -168
	bu = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+376)) = bu
	c6 = *J(p.Add(a, v(u(b))+400))
	*J(p.Add(a, v(u(b))+80)) = c6
	c7 = *J(p.Add(a, v(u(b))+392))
	*J(p.Add(a, v(u(b))+72)) = c7
	c8 = *J(p.Add(a, v(u(b))+384))
	*J(p.Add(a, v(u(b))+64)) = c8
	*J(p.Add(a, v(u(b))+56)) = bu
	aL = b + 80
	x = b + 72
	y = b + 64
	aM = b + 56
	bY = m.G0
	d = bY - 48
	m.G0 = d
	V = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(d))+8)) = X
	*J(p.Add(a, v(u(d))+16)) = V
	*J(p.Add(a, u(d))) = W
	*J(p.Add(a, v(u(d))+32)) = X
	*J(p.Add(a, v(u(d))+24)) = W
	bZ = Fn33023(m, d+16, d+8, d, l2)
	a = m.M
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	b1 = Fn33020(m, l2, b0, base.I32_wrap_i64(j(v(W)>>32)))
	a = m.M
	if b1 == 0 {
		goto e
	}
	Fn33021(m, y, aM)
	a = m.M
	b2 = *I(p.Add(a, v(u(y))+4))
	b3 = Fn33020(m, l2, b2, base.I32_wrap_i64(j(v(X)>>32)))
	a = m.M
	if b3 == 0 {
		goto e
	}
	Fn33021(m, x, y)
	a = m.M
	b4 = *I(p.Add(a, v(u(x))+4))
	b5 = Fn33020(m, l2, b4, base.I32_wrap_i64(j(v(V)>>32)))
	a = m.M
	if b5 == 0 {
		goto e
	}
	Fn33021(m, aL, x)
	a = m.M
e:
	m.G0 = d + 48
	f = aE
	goto a
p:
	cZ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 8))) = cZ
	aw = 1
	ax = b + 416
	c0 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = c0
	bI = Fn33034(m, ax, aw)
	a = m.M
	ay = *I(p.Add(a, v(u(l1))+4))
	az = *I(p.Add(a, u(l1)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if ay != bJ {
		aB = ay
		goto D
	}
	aA = az + -4
	*I(p.Add(a, u(l1))) = aA
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = bK + 4032
D:
	*I(p.Add(a, v(u(l1))+4)) = aB + -168
	bt = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+408)) = bt
	c1 = *J(p.Add(a, v(u(b))+424))
	*J(p.Add(a, v(u(b))+48)) = c1
	c2 = *J(p.Add(a, v(u(b))+416))
	*J(p.Add(a, v(u(b))+40)) = c2
	*J(p.Add(a, v(u(b))+32)) = bt
	l = b + 48
	h = b + 40
	n = b + 32
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bM = Fn33020(m, l2, aC, bL)
	a = m.M
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aD = Fn33020(m, l2, bN, aC)
	a = m.M
	if bM != 0 {
		goto E
	}
	if aD == 0 {
		goto d
	}
	Fn33021(m, h, n)
	a = m.M
	bO = *I(p.Add(a, v(u(h))+4))
	bP = *I(p.Add(a, v(u(l))+4))
	bQ = Fn33020(m, l2, bO, bP)
	a = m.M
	if bQ == 0 {
		goto d
	}
	Fn33021(m, l, h)
	a = m.M
k:
	f = aw
	goto a
o:
	ai = *I(p.Add(a, v(u(l1))+4))
	aj = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ai != bC {
		al = ai
		goto F
	}
	ak = aj + -4
	*I(p.Add(a, u(l1))) = ak
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = bD + 4032
F:
	*I(p.Add(a, v(u(l1))+4)) = al + -168
	am = *I(p.Add(a, v(u(l1))+4))
	an = *I(p.Add(a, v(u(l0))+4))
	ao = 44
	ap = am + ao
	aq = an + ao
	bE = Fn29683(m, ap, aq)
	a = m.M
	if bE == 0 {
		goto G
	}
	H = 1
l:
	if H == 0 {
		f = G
		goto a
	}
	bH = m.G0
	g = bH - 176
	m.G0 = g
	t = *I(p.Add(a, v(u(l1))+4))
	ar = g + 168
	w = *I(p.Add(a, v(u(l0))+4))
	as = w + 16
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = cU
	at = w + 24
	base.MemoryCopy(m, g+8, at, i(144))
	au = t + 16
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(as))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(w))+8)) = cW
	av = t + 24
	base.MemoryCopy(m, at, av, i(144))
	cX = *J(p.Add(a, u(ar)))
	*J(p.Add(a, u(au))) = cX
	cY = *J(p.Add(a, v(u(g))+160))
	*J(p.Add(a, v(u(t))+8)) = cY
	base.MemoryCopy(m, av, g+8, i(144))
	m.G0 = g + 176
	f = G
	goto a
m:
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bz = base.I32_div_s(ad-by, i(168))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bB = base.I32_div_s(ae-bA, i(-168))
	ah = i(u(af-ag)>>2)*24 + bz + bB
	goto n
G:
	bF = Fn29684(m, ap, aq)
	a = m.M
	if bF == 0 {
		H = 0
		goto l
	}
	bG = Fn33035(m, am, an)
	a = m.M
	H = bG
	goto l
d:
	goto k
E:
	if aD != 0 {
		Fn33021(m, l, n)
		a = m.M
		goto k
	}
	Fn33021(m, l, h)
	a = m.M
	bR = *I(p.Add(a, v(u(n))+4))
	bS = *I(p.Add(a, v(u(h))+4))
	bT = Fn33020(m, l2, bR, bS)
	a = m.M
	if bT == 0 {
		goto d
	}
	Fn33021(m, h, n)
	a = m.M
	goto d
b:
	goto f
s:
	if a1 != 0 {
		Fn33021(m, o, q)
		a = m.M
		goto f
	}
	Fn33021(m, o, k)
	a = m.M
	cs = *I(p.Add(a, v(u(q))+4))
	ct = *I(p.Add(a, v(u(k))+4))
	cu = Fn33020(m, l2, cs, ct)
	a = m.M
	if cu == 0 {
		goto b
	}
	Fn33021(m, k, q)
	a = m.M
	goto b
t:
	a5 = 23 - D
	a6 = 24
	a7 = base.I32_div_u_s(a5, a6)
	a8 = K - a7<<2
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = (a7*a6-a5)*168 + cz + 3864
	ba = a8
	goto u
i:
	ac = *J(p.Add(a, v(u(b))+296))
	*J(p.Add(a, v(u(b))+328)) = ac
	T = base.I32_wrap_i64(j(v(ac)>>32)) + 168
	*I(p.Add(a, v(u(b))+300)) = T
	U = base.I32_wrap_i64(ac)
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T-cS != 4032 {
		E = S
		r = T
		goto g
	}
	*I(p.Add(a, v(u(b))+296)) = U + 4
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*I(p.Add(a, v(u(b))+300)) = bs
	E = S
	r = bs
	goto g
v:
	cD = Fn29684(m, bf, bg)
	a = m.M
	if cD == 0 {
		L = 0
		goto h
	}
	cE = Fn33035(m, r, bd)
	a = m.M
	L = cE
	goto h
z:
	cL = Fn29684(m, bn, bo)
	a = m.M
	if cL == 0 {
		Q = 0
		goto j
	}
	cM = Fn33035(m, b+128, bm)
	a = m.M
	Q = cM
	goto j
}
func Fn35416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, ba, c, G, ab, bb, bc, bd, be, A, e, bf, bg, w, ac, N i
	var O, g, f, bh, bi, bj, bk, bl, bm, ad, bn, bo, ae, bp, bq, af i
	var ag, br, bs, ah, ai, aj, P, bt, ak, al, Q, am, bu, bv, bw, an i
	var bx, by, ao, ap, aq, bz, ar, bA, bB, bC, bD, bE, bF, bG, bH, as i
	var h, at, bI, au, av, bJ, bK, bL, bM, aw, k, ax, bN, ay, az, bO i
	var bP, bQ, bR, bS, bT, bU, aA, l, aB, bV, aC, aD, aE, bW, bX, bY i
	var bZ, aF, n, aG, b0, aH, R, S, H, aI, T, C, b1, b2, y, b3 i
	var aJ, b4, b5, aK, aL, b6, b7, E, b8, b9, ca, cb, cc, cd, U, aM i
	var ce, cf, cg, ch, ci, cj, ck, cl, aN, o, aO, cm, aP, aQ, cn, co i
	var cp, cq, aR, q, aS, cr, aT, aU, cs, ct, cu, cv, cw, cx, cy, aV i
	var r, aW, cz, aX, aY, aZ, cA, cB, cC, cD, a0, s, a1, cE, a2, V i
	var K, W, X, F, cF, cG, x, Y, cH, cI, cJ, cK, a3, cL, a4, cM i
	var cN, Z, a5, a6, z, a7, cO, a8, a9, cP, t i
	var aa, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 j
	var c5 j
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl d
	L = 0
	ba = m.G0
	c = ba - 208
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if G == L {
		t = L
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 1))))
	if bb != 1 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bd = *I(p.Add(a, v(u(ab))+56))
	if bc == bd {
		goto m
	}
l:
	be = Fn29563(m, l0)
	a = m.M
	if base.B2i32(be == 2) == 0 {
		t = L
		goto a
	}
m:
	A = 0
	e = c + 184
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = l3 + 32
	ac = Fn29563(m, l0)
	a = m.M
	N = base.B2i32(ac == 2)
	O = 0
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = aa
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	f = *I(p.Add(a, v(u(w))+188))
	bh = *I(p.Add(a, v(u(w))+164))
	bi = *I(p.Add(a, v(u(w))+168))
	if bh|bi != 0 {
		goto n
	}
	bj = *I(p.Add(a, u(w)))
	if bj != 2 {
		goto o
	}
	*I(p.Add(a, u(e))) = 2
	bk = i(*B(p.Add(a, v(u(w))+153)))
	if bk != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bl = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bl
	bm = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bm
	ad = l3 + 40
	bn = Fn29538(m, bf, ad)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bn)
	bo = Fn29538(m, bg, ad)
	a = m.M
	ae = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ae))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ae))
	*B(p.Add(a, v(u(e))+10)) = b(bo)
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	am = *I(p.Add(a, u(l0)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 80, 1))))
	if bu != 1 {
		E = 0
		goto b
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	bw = *I(p.Add(a, v(u(am))+56))
	if bv != bw {
		E = 0
		goto b
	}
	an = 0
	bx = i(*B(p.Add(a, v(u(e))+8)))
	if bx&1 == an {
		E = an
		goto b
	}
	by = i(*B(p.Add(a, v(u(e))+10)))
	if by&1 != 0 {
		E = 0
		goto b
	}
	base.MemoryCopy(m, c+24, l2, i(160))
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = ao
	ap = 1
	*I(p.Add(a, v(u(c))+112)) = ap
	if Q&ap == ao {
		goto q
	}
	*I(p.Add(a, v(u(c))+120)) = 1
	aq = 4
	*I(p.Add(a, v(u(c))+56)) = aq
	bz = i(*B(p.Add(a, v(u(e))+11)))
	if bz != 0 {
		goto r
	}
	ar = aq
s:
	*I(p.Add(a, v(u(c))+40)) = ar
t:
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cQ
	aL = 88
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(l3+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 8))) = cR
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = cS
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = cU
	b6 = 0
	*B(p.Add(a, v(u(c))+116)) = b(b6)
	cV = *J(p.Add(a, v(u(l3))+40))
	*J(p.Add(a, v(u(c))+24)) = cV
	cW = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, v(u(c))+80)) = cW
	cX = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+144)) = cX
	Fn35345(m, l5, c+24)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
	E = 1
b:
	b8 = Fn29563(m, l0)
	a = m.M
	if base.B2i32(b8 == 2) == 0 {
		t = A
		goto a
	}
	if G == 1 {
		goto u
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if b9 != 1 {
		t = A
		goto a
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if ca&1 == 0 {
		goto g
	}
	t = A
a:
	m.G0 = c + 208
	return t
n:
	aj = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aj))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aj))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == P))
	bt = base.B2i32(f == P)
	*B(p.Add(a, v(u(e))+9)) = b(bt)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == P {
		goto v
	}
	ak = 1
w:
	if ac == 2 {
		goto x
	}
	al = 1
y:
	*I(p.Add(a, u(e))) = al
	goto e
o:
	br = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, u(e))) = br
	bs = Fn29628(m, g, O)
	a = m.M
	ah = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ah))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ah))
	*I(p.Add(a, v(u(e))+4)) = bs
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ai))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ai))
	goto e
p:
	bp = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bp
	bq = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bq
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != af))
	ag = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ag))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != ag))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != af))
	goto e
v:
	ak = 3
	goto w
x:
	al = ak
	goto y
q:
	bA = i(*B(p.Add(a, v(u(e))+11)))
	if bA != 1 {
		goto z
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bC != 0 {
		goto A
	}
	bD = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bD, l1+16)
	a = m.M
	bE = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bE)
A:
	bF = *I(p.Add(a, v(u(l1))+16))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bH = m.G0
	as = 32
	h = bH - as
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	at = h + 24
	c6 = Fn29585(m, bB, bF+-24, bG, at)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = c6
	*J(p.Add(a, v(u(h))+8)) = 0
	bI = Fn29574(m, h+16, h+8, at)
	a = m.M
	c7 = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + as
	if base.F64_gt(c7, d(0)) != 0 {
		goto B
	}
	au = -1
C:
	if bI != 0 {
		goto D
	}
	av = au
E:
	bJ = *I(p.Add(a, v(u(l1))+8))
	bK = *I(p.Add(a, v(u(l1))+12))
	bL = *I(p.Add(a, v(u(l0))+12))
	bM = m.G0
	aw = 32
	k = bM - aw
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ax = k + 24
	c8 = Fn29585(m, bJ, bK, bL, ax)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = c8
	*J(p.Add(a, v(u(k))+8)) = 0
	bN = Fn29574(m, k+16, k+8, ax)
	a = m.M
	c9 = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + aw
	if base.F64_gt(c9, d(0)) != 0 {
		goto F
	}
	ay = -1
G:
	if bN != 0 {
		goto H
	}
	az = ay
I:
	bO = *I(p.Add(a, v(u(l1))+8))
	bP = *I(p.Add(a, v(u(l1))+12))
	bQ = i(*B(p.Add(a, v(u(l1))+32)))
	if bQ != 0 {
		goto J
	}
	bR = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bR, l1+16)
	a = m.M
	bS = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bS)
J:
	bT = *I(p.Add(a, v(u(l1))+16))
	bU = m.G0
	aA = 32
	l = bU - aA
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aB = l + 24
	da = Fn29585(m, bO, bP, bT+-24, aB)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = da
	*J(p.Add(a, v(u(l))+8)) = 0
	bV = Fn29574(m, l+16, l+8, aB)
	a = m.M
	db = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + aA
	if base.F64_gt(db, d(0)) != 0 {
		goto K
	}
	aC = -1
L:
	if bV != 0 {
		goto M
	}
	aD = aC
N:
	S = av
	H = az
	aI = 3
	T = aD
O:
	C = c + 16
	if S != 0 {
		goto h
	}
	if H != T {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 17179869188
c:
	b1 = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+56)) = b1
	b2 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+120)) = b2
	*I(p.Add(a, v(u(c))+12)) = aI
	y = c + 24
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4))) = b3
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	b4 = base.B2i32(aJ != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 92, 1))) = b(b4)
	if aJ != 3 {
		goto P
	}
	*I(p.Add(a, v(u(y))+32)) = 4
P:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	switch b5 + -2 {
	case 0:
		goto Q
	case 1:
		aK = 4
		goto i
	default:
	}
R:
	goto t
r:
	ar = 3
	goto s
z:
	aE = 0
	bW = *I(p.Add(a, v(u(l1))+8))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bZ = m.G0
	aF = 32
	n = bZ - aF
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aG = n + 24
	dc = Fn29585(m, bW, bX, bY, aG)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = dc
	*J(p.Add(a, v(u(n))+8)) = 0
	b0 = Fn29574(m, n+16, n+8, aG)
	a = m.M
	dd = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + aF
	if base.F64_gt(dd, d(0)) != 0 {
		goto S
	}
	aH = -1
T:
	if b0 != 0 {
		goto U
	}
	R = aH
V:
	S = R
	H = R
	aI = 4
	T = aE
	goto O
B:
	au = 1
	goto C
D:
	av = 0
	goto E
F:
	ay = 1
	goto G
H:
	az = 0
	goto I
K:
	aC = 1
	goto L
M:
	aD = 0
	goto N
S:
	aH = 1
	goto T
U:
	R = aE
	goto V
h:
	if T*H == -1 {
		goto W
	}
	if S == -1 {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
W:
	if H == -1 {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
i:
	*I(p.Add(a, v(u(y))+96)) = aK
	goto R
Q:
	aK = 1
	goto i
f:
	return 0
g:
	base.MemoryCopy(m, c+24, l2, i(160))
	cd = *I(p.Add(a, u(w)))
	if u(cd) < 2 {
		goto Z
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(U)
	if Q&U != 0 {
		goto aa
	}
	aM = U
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = aM
ac:
	Z = base.B2i32(G != 1)
	a5 = l3 + Z<<4
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(a5+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cY
	a6 = 88
	z = l3 + Z*56
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(z+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cZ
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = c0
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = c1
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(z+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = c2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = 0
	*I(p.Add(a, v(u(c))+112)) = 2
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 8)))
	*J(p.Add(a, v(u(c))+24)) = c3
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 8)))
	*J(p.Add(a, v(u(c))+80)) = c4
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+144)) = c5
	if G != 1 {
		goto ad
	}
	a7 = c + 195
ae:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	a8 = 3
	*I(p.Add(a, v(u(c))+56)) = a8
	if cO&1 != 0 {
		goto af
	}
	a9 = 4
ag:
	*I(p.Add(a, v(u(c))+40)) = a9
	Fn35345(m, l5, c+24)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto f
	}
	t = E | (Z&Q ^ 1)
	goto a
u:
	cb = i(*B(p.Add(a, v(u(e))+9)))
	if cb != 1 {
		t = A
		goto a
	}
	cc = i(*B(p.Add(a, v(u(e))+10)))
	if cc&1 != 0 {
		t = A
		goto a
	}
	goto g
Z:
	ce = i(*B(p.Add(a, v(u(e))+11)))
	if ce != 1 {
		goto ah
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cg != 0 {
		goto ai
	}
	ch = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, ch, l1+16)
	a = m.M
	ci = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ci)
ai:
	cj = *I(p.Add(a, v(u(l1))+16))
	ck = *I(p.Add(a, v(u(l0))+8))
	cl = m.G0
	aN = 32
	o = cl - aN
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	aO = o + 24
	de = Fn29585(m, cf, cj+-24, ck, aO)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = de
	*J(p.Add(a, v(u(o))+8)) = 0
	cm = Fn29574(m, o+16, o+8, aO)
	a = m.M
	df = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + aN
	if base.F64_gt(df, d(0)) != 0 {
		goto aj
	}
	aP = -1
ak:
	if cm != 0 {
		goto al
	}
	aQ = aP
am:
	cn = *I(p.Add(a, v(u(l1))+8))
	co = *I(p.Add(a, v(u(l1))+12))
	cp = *I(p.Add(a, v(u(l0))+8))
	cq = m.G0
	aR = 32
	q = cq - aR
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aS = q + 24
	dg = Fn29585(m, cn, co, cp, aS)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = dg
	*J(p.Add(a, v(u(q))+8)) = 0
	cr = Fn29574(m, q+16, q+8, aS)
	a = m.M
	dh = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aR
	if base.F64_gt(dh, d(0)) != 0 {
		goto an
	}
	aT = -1
ao:
	if cr != 0 {
		goto ap
	}
	aU = aT
aq:
	cs = *I(p.Add(a, v(u(l1))+8))
	ct = *I(p.Add(a, v(u(l1))+12))
	cu = i(*B(p.Add(a, v(u(l1))+32)))
	if cu != 0 {
		goto ar
	}
	cv = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, cv, l1+16)
	a = m.M
	cw = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cw)
ar:
	cx = *I(p.Add(a, v(u(l1))+16))
	cy = m.G0
	aV = 32
	r = cy - aV
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aW = r + 24
	di = Fn29585(m, cs, ct, cx+-24, aW)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = di
	*J(p.Add(a, v(u(r))+8)) = 0
	cz = Fn29574(m, r+16, r+8, aW)
	a = m.M
	dj = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aV
	if base.F64_gt(dj, d(0)) != 0 {
		goto as
	}
	aX = -1
at:
	if cz != 0 {
		goto au
	}
	aY = aX
av:
	K = aU
	W = aY
	X = aQ
aw:
	F = c + 16
	if X != 0 {
		goto j
	}
	if K != W {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
d:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = cF
	cG = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = cG
	*I(p.Add(a, v(u(c))+12)) = 0
	x = c + 24
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if u(Y+-1) < 2 {
		goto ax
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 1 < u(cH+-1) {
		goto ay
	}
ax:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(x))+16)) = cI
ay:
	cJ = base.B2i32(Y != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 1))) = b(cJ)
	if Y != 3 {
		goto az
	}
	*I(p.Add(a, v(u(x))+32)) = 4
az:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	switch cK + -2 {
	case 0:
		goto aA
	case 1:
		a3 = 4
		goto k
	default:
	}
aB:
	cL = *I(p.Add(a, v(u(c))+56))
	a4 = 4
	cM = *I(p.Add(a, v(u(c))+120))
	cN = base.B2i32(cL == a4) & base.B2i32(cM == a4)
	*B(p.Add(a, v(u(c))+116)) = b(cN)
	goto ac
aa:
	aM = 4
	goto ab
ah:
	aZ = 0
	cA = *I(p.Add(a, v(u(l1))+8))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cC = *I(p.Add(a, v(u(l0))+8))
	cD = m.G0
	a0 = 32
	s = cD - a0
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	a1 = s + 24
	dk = Fn29585(m, cA, cB, cC, a1)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = dk
	*J(p.Add(a, v(u(s))+8)) = 0
	cE = Fn29574(m, s+16, s+8, a1)
	a = m.M
	dl = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + a0
	if base.F64_gt(dl, d(0)) != 0 {
		goto aC
	}
	a2 = -1
aD:
	if cE != 0 {
		goto aE
	}
	V = a2
aF:
	K = V
	W = aZ
	X = V
	goto aw
aj:
	aP = 1
	goto ak
al:
	aQ = 0
	goto am
an:
	aT = 1
	goto ao
ap:
	aU = 0
	goto aq
as:
	aX = 1
	goto at
au:
	aY = 0
	goto av
aC:
	a2 = 1
	goto aD
aE:
	V = aZ
	goto aF
j:
	if W*K == -1 {
		goto aG
	}
	if X == -1 {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aG:
	if K == -1 {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
aI:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
k:
	*I(p.Add(a, v(u(x))+96)) = a3
	goto aB
aA:
	a3 = 1
	goto k
ad:
	a7 = c + 207
	goto ae
af:
	a9 = a8
	goto ag
}
func Fn38087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, bc, c, G, ab, bd, be, bf, bg, A, e, bh, bi, w, ac, N i
	var O, g, f, bj, bk, bl, bm, bn, bo, ad, bp, bq, ae, br, bs, af i
	var ag, bt, bu, ah, ai, aj, P, bv, ak, al, Q, am, bw, bx, by, an i
	var bz, bA, ao, ap, aq, bB, ar, bC, bD, bE, bF, bG, bH, bI, bJ, as i
	var h, at, bK, au, av, bL, bM, bN, bO, aw, k, ax, bP, ay, az, bQ i
	var bR, bS, bT, bU, bV, bW, aA, l, aB, bX, aC, aD, aE, bY, bZ, b0 i
	var b1, aF, n, aG, b2, aH, R, S, H, aI, T, C, b3, b4, y, b5 i
	var aJ, b6, b7, aK, aL, aM, b8, b9, ca, E, cb, cc, cd, ce, cf, cg i
	var U, aN, ch, ci, cj, ck, cl, cm, cn, co, aO, o, aP, cp, aQ, aR i
	var cq, cr, cs, ct, aS, q, aT, cu, aU, aV, cv, cw, cx, cy, cz, cA i
	var cB, aW, r, aX, cC, aY, aZ, a0, cD, cE, cF, cG, a1, s, a2, cH i
	var a3, V, K, W, X, F, cI, cJ, x, Y, cK, cL, cM, cN, a4, cO i
	var a5, cP, cQ, Z, a6, a7, z, a8, a9, cR, ba, bb, cS, cT, t i
	var aa, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 j
	var c9 j
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp d
	_, _ = b9, cS
	L = 0
	bc = m.G0
	c = bc - 208
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if G == L {
		t = L
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 1))))
	if bd != 1 {
		goto l
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bf = *I(p.Add(a, v(u(ab))+56))
	if be == bf {
		goto m
	}
l:
	bg = Fn29563(m, l0)
	a = m.M
	if base.B2i32(bg == 2) == 0 {
		t = L
		goto a
	}
m:
	A = 0
	e = c + 184
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = l3 + 32
	ac = Fn29563(m, l0)
	a = m.M
	N = base.B2i32(ac == 2)
	O = 0
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = aa
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	f = *I(p.Add(a, v(u(w))+188))
	bj = *I(p.Add(a, v(u(w))+164))
	bk = *I(p.Add(a, v(u(w))+168))
	if bj|bk != 0 {
		goto n
	}
	bl = *I(p.Add(a, u(w)))
	if bl != 2 {
		goto o
	}
	*I(p.Add(a, u(e))) = 2
	bm = i(*B(p.Add(a, v(u(w))+153)))
	if bm != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bn = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bn
	bo = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bo
	ad = l3 + 40
	bp = Fn29538(m, bh, ad)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bp)
	bq = Fn29538(m, bi, ad)
	a = m.M
	ae = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ae))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ae))
	*B(p.Add(a, v(u(e))+10)) = b(bq)
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	am = *I(p.Add(a, u(l0)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 80, 1))))
	if bw != 1 {
		E = 0
		goto b
	}
	bx = *I(p.Add(a, v(u(l0))+4))
	by = *I(p.Add(a, v(u(am))+56))
	if bx != by {
		E = 0
		goto b
	}
	an = 0
	bz = i(*B(p.Add(a, v(u(e))+8)))
	if bz&1 == an {
		E = an
		goto b
	}
	bA = i(*B(p.Add(a, v(u(e))+10)))
	if bA&1 != 0 {
		E = 0
		goto b
	}
	base.MemoryCopy(m, c+16, l2, i(168))
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = ao
	ap = 1
	*I(p.Add(a, v(u(c))+104)) = ap
	if Q&ap == ao {
		goto q
	}
	*I(p.Add(a, v(u(c))+112)) = 1
	aq = 4
	*I(p.Add(a, v(u(c))+48)) = aq
	bB = i(*B(p.Add(a, v(u(e))+11)))
	if bB != 0 {
		goto r
	}
	ar = aq
s:
	*I(p.Add(a, v(u(c))+32)) = ar
t:
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cU
	aL = 80
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 8))) = cV
	aM = 88
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 8))) = cW
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = cX
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cY
	b8 = 0
	*B(p.Add(a, v(u(c))+108)) = b(b8)
	cZ = *J(p.Add(a, v(u(l3))+40))
	*J(p.Add(a, v(u(c))+16)) = cZ
	c0 = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, v(u(c))+72)) = c0
	c1 = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+136)) = c1
	b9 = Fn38093(m, l5, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto f
	}
	E = 1
b:
	cb = Fn29563(m, l0)
	a = m.M
	if base.B2i32(cb == 2) == 0 {
		t = A
		goto a
	}
	if G == 1 {
		goto u
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cc != 1 {
		t = A
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cd&1 == 0 {
		goto g
	}
	t = A
a:
	m.G0 = c + 208
	return t
n:
	aj = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aj))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aj))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == P))
	bv = base.B2i32(f == P)
	*B(p.Add(a, v(u(e))+9)) = b(bv)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == P {
		goto v
	}
	ak = 1
w:
	if ac == 2 {
		goto x
	}
	al = 1
y:
	*I(p.Add(a, u(e))) = al
	goto e
o:
	bt = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, u(e))) = bt
	bu = Fn29628(m, g, O)
	a = m.M
	ah = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ah))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ah))
	*I(p.Add(a, v(u(e))+4)) = bu
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ai))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ai))
	goto e
p:
	br = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = br
	bs = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bs
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != af))
	ag = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ag))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != ag))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != af))
	goto e
v:
	ak = 3
	goto w
x:
	al = ak
	goto y
q:
	bC = i(*B(p.Add(a, v(u(e))+11)))
	if bC != 1 {
		goto z
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bE != 0 {
		goto A
	}
	bF = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bF, l1+16)
	a = m.M
	bG = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bG)
A:
	bH = *I(p.Add(a, v(u(l1))+16))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bJ = m.G0
	as = 32
	h = bJ - as
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	at = h + 24
	da = Fn29585(m, bD, bH+-24, bI, at)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = da
	*J(p.Add(a, v(u(h))+8)) = 0
	bK = Fn29574(m, h+16, h+8, at)
	a = m.M
	db = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + as
	if base.F64_gt(db, d(0)) != 0 {
		goto B
	}
	au = -1
C:
	if bK != 0 {
		goto D
	}
	av = au
E:
	bL = *I(p.Add(a, v(u(l1))+8))
	bM = *I(p.Add(a, v(u(l1))+12))
	bN = *I(p.Add(a, v(u(l0))+12))
	bO = m.G0
	aw = 32
	k = bO - aw
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ax = k + 24
	dc = Fn29585(m, bL, bM, bN, ax)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = dc
	*J(p.Add(a, v(u(k))+8)) = 0
	bP = Fn29574(m, k+16, k+8, ax)
	a = m.M
	dd = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + aw
	if base.F64_gt(dd, d(0)) != 0 {
		goto F
	}
	ay = -1
G:
	if bP != 0 {
		goto H
	}
	az = ay
I:
	bQ = *I(p.Add(a, v(u(l1))+8))
	bR = *I(p.Add(a, v(u(l1))+12))
	bS = i(*B(p.Add(a, v(u(l1))+32)))
	if bS != 0 {
		goto J
	}
	bT = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bT, l1+16)
	a = m.M
	bU = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bU)
J:
	bV = *I(p.Add(a, v(u(l1))+16))
	bW = m.G0
	aA = 32
	l = bW - aA
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aB = l + 24
	de = Fn29585(m, bQ, bR, bV+-24, aB)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = de
	*J(p.Add(a, v(u(l))+8)) = 0
	bX = Fn29574(m, l+16, l+8, aB)
	a = m.M
	df = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + aA
	if base.F64_gt(df, d(0)) != 0 {
		goto K
	}
	aC = -1
L:
	if bX != 0 {
		goto M
	}
	aD = aC
N:
	S = av
	H = az
	aI = 3
	T = aD
O:
	C = c + 8
	if S != 0 {
		goto h
	}
	if H != T {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 17179869188
c:
	b3 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+48)) = b3
	b4 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+112)) = b4
	*I(p.Add(a, v(u(c))+4)) = aI
	y = c + 16
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4))) = b5
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	b6 = base.B2i32(aJ != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 92, 1))) = b(b6)
	if aJ != 3 {
		goto P
	}
	*I(p.Add(a, v(u(y))+32)) = 4
P:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	switch b7 + -2 {
	case 0:
		goto Q
	case 1:
		aK = 4
		goto i
	default:
	}
R:
	goto t
r:
	ar = 3
	goto s
z:
	aE = 0
	bY = *I(p.Add(a, v(u(l1))+8))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b1 = m.G0
	aF = 32
	n = b1 - aF
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aG = n + 24
	dg = Fn29585(m, bY, bZ, b0, aG)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = dg
	*J(p.Add(a, v(u(n))+8)) = 0
	b2 = Fn29574(m, n+16, n+8, aG)
	a = m.M
	dh = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + aF
	if base.F64_gt(dh, d(0)) != 0 {
		goto S
	}
	aH = -1
T:
	if b2 != 0 {
		goto U
	}
	R = aH
V:
	S = R
	H = R
	aI = 4
	T = aE
	goto O
B:
	au = 1
	goto C
D:
	av = 0
	goto E
F:
	ay = 1
	goto G
H:
	az = 0
	goto I
K:
	aC = 1
	goto L
M:
	aD = 0
	goto N
S:
	aH = 1
	goto T
U:
	R = aE
	goto V
h:
	if T*H == -1 {
		goto W
	}
	if S == -1 {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
W:
	if H == -1 {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
i:
	*I(p.Add(a, v(u(y))+96)) = aK
	goto R
Q:
	aK = 1
	goto i
f:
	return 0
g:
	base.MemoryCopy(m, c+16, l2, i(168))
	cg = *I(p.Add(a, u(w)))
	if u(cg) < 2 {
		goto Z
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(U)
	if Q&U != 0 {
		goto aa
	}
	aN = U
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = aN
ac:
	Z = base.B2i32(G != 1)
	a6 = l3 + Z<<4
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(a6+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = c2
	a7 = 80
	z = l3 + Z*56
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a7)), 0, 8))) = c3
	a8 = 88
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a8)), 0, 8))) = c4
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = c5
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(z+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = c6
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = 2
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 40, 8)))
	*J(p.Add(a, v(u(c))+16)) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+136)) = c9
	if G != 1 {
		goto ad
	}
	a9 = c + 195
ae:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	ba = 3
	*I(p.Add(a, v(u(c))+48)) = ba
	if cR&1 != 0 {
		goto af
	}
	bb = 4
ag:
	*I(p.Add(a, v(u(c))+32)) = bb
	cS = Fn38093(m, l5, c+16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto f
	}
	t = E | (Z&Q ^ 1)
	goto a
u:
	ce = i(*B(p.Add(a, v(u(e))+9)))
	if ce != 1 {
		t = A
		goto a
	}
	cf = i(*B(p.Add(a, v(u(e))+10)))
	if cf&1 != 0 {
		t = A
		goto a
	}
	goto g
Z:
	ch = i(*B(p.Add(a, v(u(e))+11)))
	if ch != 1 {
		goto ah
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cj != 0 {
		goto ai
	}
	ck = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, ck, l1+16)
	a = m.M
	cl = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cl)
ai:
	cm = *I(p.Add(a, v(u(l1))+16))
	cn = *I(p.Add(a, v(u(l0))+8))
	co = m.G0
	aO = 32
	o = co - aO
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	aP = o + 24
	di = Fn29585(m, ci, cm+-24, cn, aP)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = di
	*J(p.Add(a, v(u(o))+8)) = 0
	cp = Fn29574(m, o+16, o+8, aP)
	a = m.M
	dj = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + aO
	if base.F64_gt(dj, d(0)) != 0 {
		goto aj
	}
	aQ = -1
ak:
	if cp != 0 {
		goto al
	}
	aR = aQ
am:
	cq = *I(p.Add(a, v(u(l1))+8))
	cr = *I(p.Add(a, v(u(l1))+12))
	cs = *I(p.Add(a, v(u(l0))+8))
	ct = m.G0
	aS = 32
	q = ct - aS
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aT = q + 24
	dk = Fn29585(m, cq, cr, cs, aT)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = dk
	*J(p.Add(a, v(u(q))+8)) = 0
	cu = Fn29574(m, q+16, q+8, aT)
	a = m.M
	dl = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aS
	if base.F64_gt(dl, d(0)) != 0 {
		goto an
	}
	aU = -1
ao:
	if cu != 0 {
		goto ap
	}
	aV = aU
aq:
	cv = *I(p.Add(a, v(u(l1))+8))
	cw = *I(p.Add(a, v(u(l1))+12))
	cx = i(*B(p.Add(a, v(u(l1))+32)))
	if cx != 0 {
		goto ar
	}
	cy = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, cy, l1+16)
	a = m.M
	cz = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cz)
ar:
	cA = *I(p.Add(a, v(u(l1))+16))
	cB = m.G0
	aW = 32
	r = cB - aW
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aX = r + 24
	dm = Fn29585(m, cv, cw, cA+-24, aX)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = dm
	*J(p.Add(a, v(u(r))+8)) = 0
	cC = Fn29574(m, r+16, r+8, aX)
	a = m.M
	dn = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aW
	if base.F64_gt(dn, d(0)) != 0 {
		goto as
	}
	aY = -1
at:
	if cC != 0 {
		goto au
	}
	aZ = aY
av:
	K = aV
	W = aZ
	X = aR
aw:
	F = c + 8
	if X != 0 {
		goto j
	}
	if K != W {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
d:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cI
	cJ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = cJ
	*I(p.Add(a, v(u(c))+4)) = 0
	x = c + 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if u(Y+-1) < 2 {
		goto ax
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 1 < u(cK+-1) {
		goto ay
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(x))+16)) = cL
ay:
	cM = base.B2i32(Y != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 1))) = b(cM)
	if Y != 3 {
		goto az
	}
	*I(p.Add(a, v(u(x))+32)) = 4
az:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	switch cN + -2 {
	case 0:
		goto aA
	case 1:
		a4 = 4
		goto k
	default:
	}
aB:
	cO = *I(p.Add(a, v(u(c))+48))
	a5 = 4
	cP = *I(p.Add(a, v(u(c))+112))
	cQ = base.B2i32(cO == a5) & base.B2i32(cP == a5)
	*B(p.Add(a, v(u(c))+108)) = b(cQ)
	goto ac
aa:
	aN = 4
	goto ab
ah:
	a0 = 0
	cD = *I(p.Add(a, v(u(l1))+8))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cF = *I(p.Add(a, v(u(l0))+8))
	cG = m.G0
	a1 = 32
	s = cG - a1
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	a2 = s + 24
	do = Fn29585(m, cD, cE, cF, a2)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = do
	*J(p.Add(a, v(u(s))+8)) = 0
	cH = Fn29574(m, s+16, s+8, a2)
	a = m.M
	dp = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + a1
	if base.F64_gt(dp, d(0)) != 0 {
		goto aC
	}
	a3 = -1
aD:
	if cH != 0 {
		goto aE
	}
	V = a3
aF:
	K = V
	W = a0
	X = V
	goto aw
aj:
	aQ = 1
	goto ak
al:
	aR = 0
	goto am
an:
	aU = 1
	goto ao
ap:
	aV = 0
	goto aq
as:
	aY = 1
	goto at
au:
	aZ = 0
	goto av
aC:
	a3 = 1
	goto aD
aE:
	V = a0
	goto aF
j:
	if W*K == -1 {
		goto aG
	}
	if X == -1 {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aG:
	if K == -1 {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
aI:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
k:
	*I(p.Add(a, v(u(x))+96)) = a4
	goto aB
aA:
	a4 = 1
	goto k
ad:
	a9 = c + 207
	goto ae
af:
	bb = ba
	goto ag
}
func Fn38684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, bc, c, G, ab, bd, be, bf, bg, A, e, bh, bi, w, ac, N i
	var O, g, f, bj, bk, bl, bm, bn, bo, ad, bp, bq, ae, br, bs, af i
	var ag, bt, bu, ah, ai, aj, P, bv, ak, al, Q, am, bw, bx, by, an i
	var bz, bA, ao, ap, aq, bB, ar, bC, bD, bE, bF, bG, bH, bI, bJ, as i
	var h, at, bK, au, av, bL, bM, bN, bO, aw, k, ax, bP, ay, az, bQ i
	var bR, bS, bT, bU, bV, bW, aA, l, aB, bX, aC, aD, aE, bY, bZ, b0 i
	var b1, aF, n, aG, b2, aH, R, S, H, aI, T, C, b3, b4, y, b5 i
	var aJ, b6, b7, aK, aL, aM, b8, b9, ca, E, cb, cc, cd, ce, cf, cg i
	var U, aN, ch, ci, cj, ck, cl, cm, cn, co, aO, o, aP, cp, aQ, aR i
	var cq, cr, cs, ct, aS, q, aT, cu, aU, aV, cv, cw, cx, cy, cz, cA i
	var cB, aW, r, aX, cC, aY, aZ, a0, cD, cE, cF, cG, a1, s, a2, cH i
	var a3, V, K, W, X, F, cI, cJ, x, Y, cK, cL, cM, cN, a4, cO i
	var a5, cP, cQ, Z, a6, a7, z, a8, a9, cR, ba, bb, cS, cT, t i
	var aa, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 j
	var c9 j
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp d
	_, _ = b9, cS
	L = 0
	bc = m.G0
	c = bc - 208
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if G == L {
		t = L
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 1))))
	if bd != 1 {
		goto l
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bf = *I(p.Add(a, v(u(ab))+56))
	if be == bf {
		goto m
	}
l:
	bg = Fn29563(m, l0)
	a = m.M
	if base.B2i32(bg == 2) == 0 {
		t = L
		goto a
	}
m:
	A = 0
	e = c + 184
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = l3 + 32
	ac = Fn29563(m, l0)
	a = m.M
	N = base.B2i32(ac == 2)
	O = 0
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = aa
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	f = *I(p.Add(a, v(u(w))+188))
	bj = *I(p.Add(a, v(u(w))+164))
	bk = *I(p.Add(a, v(u(w))+168))
	if bj|bk != 0 {
		goto n
	}
	bl = *I(p.Add(a, u(w)))
	if bl != 2 {
		goto o
	}
	*I(p.Add(a, u(e))) = 2
	bm = i(*B(p.Add(a, v(u(w))+153)))
	if bm != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bn = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bn
	bo = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bo
	ad = l3 + 40
	bp = Fn29538(m, bh, ad)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bp)
	bq = Fn29538(m, bi, ad)
	a = m.M
	ae = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ae))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ae))
	*B(p.Add(a, v(u(e))+10)) = b(bq)
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	am = *I(p.Add(a, u(l0)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 80, 1))))
	if bw != 1 {
		E = 0
		goto b
	}
	bx = *I(p.Add(a, v(u(l0))+4))
	by = *I(p.Add(a, v(u(am))+56))
	if bx != by {
		E = 0
		goto b
	}
	an = 0
	bz = i(*B(p.Add(a, v(u(e))+8)))
	if bz&1 == an {
		E = an
		goto b
	}
	bA = i(*B(p.Add(a, v(u(e))+10)))
	if bA&1 != 0 {
		E = 0
		goto b
	}
	base.MemoryCopy(m, c+16, l2, i(168))
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = ao
	ap = 1
	*I(p.Add(a, v(u(c))+104)) = ap
	if Q&ap == ao {
		goto q
	}
	*I(p.Add(a, v(u(c))+112)) = 1
	aq = 4
	*I(p.Add(a, v(u(c))+48)) = aq
	bB = i(*B(p.Add(a, v(u(e))+11)))
	if bB != 0 {
		goto r
	}
	ar = aq
s:
	*I(p.Add(a, v(u(c))+32)) = ar
t:
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = cU
	aL = 80
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 8))) = cV
	aM = 88
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 8))) = cW
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = cX
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cY
	b8 = 0
	*B(p.Add(a, v(u(c))+108)) = b(b8)
	cZ = *J(p.Add(a, v(u(l3))+40))
	*J(p.Add(a, v(u(c))+16)) = cZ
	c0 = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, v(u(c))+72)) = c0
	c1 = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+136)) = c1
	b9 = Fn38688(m, l5, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto f
	}
	E = 1
b:
	cb = Fn29563(m, l0)
	a = m.M
	if base.B2i32(cb == 2) == 0 {
		t = A
		goto a
	}
	if G == 1 {
		goto u
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cc != 1 {
		t = A
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cd&1 == 0 {
		goto g
	}
	t = A
a:
	m.G0 = c + 208
	return t
n:
	aj = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aj))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aj))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == P))
	bv = base.B2i32(f == P)
	*B(p.Add(a, v(u(e))+9)) = b(bv)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == P {
		goto v
	}
	ak = 1
w:
	if ac == 2 {
		goto x
	}
	al = 1
y:
	*I(p.Add(a, u(e))) = al
	goto e
o:
	bt = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, u(e))) = bt
	bu = Fn29628(m, g, O)
	a = m.M
	ah = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ah))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ah))
	*I(p.Add(a, v(u(e))+4)) = bu
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ai))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ai))
	goto e
p:
	br = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = br
	bs = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bs
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != af))
	ag = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ag))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != ag))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != af))
	goto e
v:
	ak = 3
	goto w
x:
	al = ak
	goto y
q:
	bC = i(*B(p.Add(a, v(u(e))+11)))
	if bC != 1 {
		goto z
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bE != 0 {
		goto A
	}
	bF = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bF, l1+16)
	a = m.M
	bG = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bG)
A:
	bH = *I(p.Add(a, v(u(l1))+16))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bJ = m.G0
	as = 32
	h = bJ - as
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	at = h + 24
	da = Fn29585(m, bD, bH+-24, bI, at)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = da
	*J(p.Add(a, v(u(h))+8)) = 0
	bK = Fn29574(m, h+16, h+8, at)
	a = m.M
	db = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + as
	if base.F64_gt(db, d(0)) != 0 {
		goto B
	}
	au = -1
C:
	if bK != 0 {
		goto D
	}
	av = au
E:
	bL = *I(p.Add(a, v(u(l1))+8))
	bM = *I(p.Add(a, v(u(l1))+12))
	bN = *I(p.Add(a, v(u(l0))+12))
	bO = m.G0
	aw = 32
	k = bO - aw
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ax = k + 24
	dc = Fn29585(m, bL, bM, bN, ax)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = dc
	*J(p.Add(a, v(u(k))+8)) = 0
	bP = Fn29574(m, k+16, k+8, ax)
	a = m.M
	dd = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + aw
	if base.F64_gt(dd, d(0)) != 0 {
		goto F
	}
	ay = -1
G:
	if bP != 0 {
		goto H
	}
	az = ay
I:
	bQ = *I(p.Add(a, v(u(l1))+8))
	bR = *I(p.Add(a, v(u(l1))+12))
	bS = i(*B(p.Add(a, v(u(l1))+32)))
	if bS != 0 {
		goto J
	}
	bT = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bT, l1+16)
	a = m.M
	bU = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bU)
J:
	bV = *I(p.Add(a, v(u(l1))+16))
	bW = m.G0
	aA = 32
	l = bW - aA
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aB = l + 24
	de = Fn29585(m, bQ, bR, bV+-24, aB)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = de
	*J(p.Add(a, v(u(l))+8)) = 0
	bX = Fn29574(m, l+16, l+8, aB)
	a = m.M
	df = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + aA
	if base.F64_gt(df, d(0)) != 0 {
		goto K
	}
	aC = -1
L:
	if bX != 0 {
		goto M
	}
	aD = aC
N:
	S = av
	H = az
	aI = 3
	T = aD
O:
	C = c + 8
	if S != 0 {
		goto h
	}
	if H != T {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 17179869188
c:
	b3 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+48)) = b3
	b4 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+112)) = b4
	*I(p.Add(a, v(u(c))+4)) = aI
	y = c + 16
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4))) = b5
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	b6 = base.B2i32(aJ != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 92, 1))) = b(b6)
	if aJ != 3 {
		goto P
	}
	*I(p.Add(a, v(u(y))+32)) = 4
P:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	switch b7 + -2 {
	case 0:
		goto Q
	case 1:
		aK = 4
		goto i
	default:
	}
R:
	goto t
r:
	ar = 3
	goto s
z:
	aE = 0
	bY = *I(p.Add(a, v(u(l1))+8))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b1 = m.G0
	aF = 32
	n = b1 - aF
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aG = n + 24
	dg = Fn29585(m, bY, bZ, b0, aG)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = dg
	*J(p.Add(a, v(u(n))+8)) = 0
	b2 = Fn29574(m, n+16, n+8, aG)
	a = m.M
	dh = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + aF
	if base.F64_gt(dh, d(0)) != 0 {
		goto S
	}
	aH = -1
T:
	if b2 != 0 {
		goto U
	}
	R = aH
V:
	S = R
	H = R
	aI = 4
	T = aE
	goto O
B:
	au = 1
	goto C
D:
	av = 0
	goto E
F:
	ay = 1
	goto G
H:
	az = 0
	goto I
K:
	aC = 1
	goto L
M:
	aD = 0
	goto N
S:
	aH = 1
	goto T
U:
	R = aE
	goto V
h:
	if T*H == -1 {
		goto W
	}
	if S == -1 {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
W:
	if H == -1 {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
i:
	*I(p.Add(a, v(u(y))+96)) = aK
	goto R
Q:
	aK = 1
	goto i
f:
	return 0
g:
	base.MemoryCopy(m, c+16, l2, i(168))
	cg = *I(p.Add(a, u(w)))
	if u(cg) < 2 {
		goto Z
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(U)
	if Q&U != 0 {
		goto aa
	}
	aN = U
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = aN
ac:
	Z = base.B2i32(G != 1)
	a6 = l3 + Z<<4
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(a6+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = c2
	a7 = 80
	z = l3 + Z*56
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a7)), 0, 8))) = c3
	a8 = 88
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a8)), 0, 8))) = c4
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = c5
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(z+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = c6
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = 2
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 40, 8)))
	*J(p.Add(a, v(u(c))+16)) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+136)) = c9
	if G != 1 {
		goto ad
	}
	a9 = c + 195
ae:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	ba = 3
	*I(p.Add(a, v(u(c))+48)) = ba
	if cR&1 != 0 {
		goto af
	}
	bb = 4
ag:
	*I(p.Add(a, v(u(c))+32)) = bb
	cS = Fn38688(m, l5, c+16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto f
	}
	t = E | (Z&Q ^ 1)
	goto a
u:
	ce = i(*B(p.Add(a, v(u(e))+9)))
	if ce != 1 {
		t = A
		goto a
	}
	cf = i(*B(p.Add(a, v(u(e))+10)))
	if cf&1 != 0 {
		t = A
		goto a
	}
	goto g
Z:
	ch = i(*B(p.Add(a, v(u(e))+11)))
	if ch != 1 {
		goto ah
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cj != 0 {
		goto ai
	}
	ck = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, ck, l1+16)
	a = m.M
	cl = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cl)
ai:
	cm = *I(p.Add(a, v(u(l1))+16))
	cn = *I(p.Add(a, v(u(l0))+8))
	co = m.G0
	aO = 32
	o = co - aO
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	aP = o + 24
	di = Fn29585(m, ci, cm+-24, cn, aP)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = di
	*J(p.Add(a, v(u(o))+8)) = 0
	cp = Fn29574(m, o+16, o+8, aP)
	a = m.M
	dj = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + aO
	if base.F64_gt(dj, d(0)) != 0 {
		goto aj
	}
	aQ = -1
ak:
	if cp != 0 {
		goto al
	}
	aR = aQ
am:
	cq = *I(p.Add(a, v(u(l1))+8))
	cr = *I(p.Add(a, v(u(l1))+12))
	cs = *I(p.Add(a, v(u(l0))+8))
	ct = m.G0
	aS = 32
	q = ct - aS
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aT = q + 24
	dk = Fn29585(m, cq, cr, cs, aT)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = dk
	*J(p.Add(a, v(u(q))+8)) = 0
	cu = Fn29574(m, q+16, q+8, aT)
	a = m.M
	dl = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aS
	if base.F64_gt(dl, d(0)) != 0 {
		goto an
	}
	aU = -1
ao:
	if cu != 0 {
		goto ap
	}
	aV = aU
aq:
	cv = *I(p.Add(a, v(u(l1))+8))
	cw = *I(p.Add(a, v(u(l1))+12))
	cx = i(*B(p.Add(a, v(u(l1))+32)))
	if cx != 0 {
		goto ar
	}
	cy = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, cy, l1+16)
	a = m.M
	cz = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cz)
ar:
	cA = *I(p.Add(a, v(u(l1))+16))
	cB = m.G0
	aW = 32
	r = cB - aW
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aX = r + 24
	dm = Fn29585(m, cv, cw, cA+-24, aX)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = dm
	*J(p.Add(a, v(u(r))+8)) = 0
	cC = Fn29574(m, r+16, r+8, aX)
	a = m.M
	dn = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aW
	if base.F64_gt(dn, d(0)) != 0 {
		goto as
	}
	aY = -1
at:
	if cC != 0 {
		goto au
	}
	aZ = aY
av:
	K = aV
	W = aZ
	X = aR
aw:
	F = c + 8
	if X != 0 {
		goto j
	}
	if K != W {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
d:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cI
	cJ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = cJ
	*I(p.Add(a, v(u(c))+4)) = 0
	x = c + 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if u(Y+-1) < 2 {
		goto ax
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 1 < u(cK+-1) {
		goto ay
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(x))+16)) = cL
ay:
	cM = base.B2i32(Y != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 1))) = b(cM)
	if Y != 3 {
		goto az
	}
	*I(p.Add(a, v(u(x))+32)) = 4
az:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	switch cN + -2 {
	case 0:
		goto aA
	case 1:
		a4 = 4
		goto k
	default:
	}
aB:
	cO = *I(p.Add(a, v(u(c))+48))
	a5 = 4
	cP = *I(p.Add(a, v(u(c))+112))
	cQ = base.B2i32(cO == a5) & base.B2i32(cP == a5)
	*B(p.Add(a, v(u(c))+108)) = b(cQ)
	goto ac
aa:
	aN = 4
	goto ab
ah:
	a0 = 0
	cD = *I(p.Add(a, v(u(l1))+8))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cF = *I(p.Add(a, v(u(l0))+8))
	cG = m.G0
	a1 = 32
	s = cG - a1
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	a2 = s + 24
	do = Fn29585(m, cD, cE, cF, a2)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = do
	*J(p.Add(a, v(u(s))+8)) = 0
	cH = Fn29574(m, s+16, s+8, a2)
	a = m.M
	dp = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + a1
	if base.F64_gt(dp, d(0)) != 0 {
		goto aC
	}
	a3 = -1
aD:
	if cH != 0 {
		goto aE
	}
	V = a3
aF:
	K = V
	W = a0
	X = V
	goto aw
aj:
	aQ = 1
	goto ak
al:
	aR = 0
	goto am
an:
	aU = 1
	goto ao
ap:
	aV = 0
	goto aq
as:
	aY = 1
	goto at
au:
	aZ = 0
	goto av
aC:
	a3 = 1
	goto aD
aE:
	V = a0
	goto aF
j:
	if W*K == -1 {
		goto aG
	}
	if X == -1 {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aG:
	if K == -1 {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
aI:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
k:
	*I(p.Add(a, v(u(x))+96)) = a4
	goto aB
aA:
	a4 = 1
	goto k
ad:
	a9 = c + 207
	goto ae
af:
	bb = ba
	goto ag
}
func Fn38803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, ba, c, G, ab, bb, bc, bd, be, A, e, bf, bg, w, ac, N i
	var O, g, f, bh, bi, bj, bk, bl, bm, ad, bn, bo, ae, bp, bq, af i
	var ag, br, bs, ah, ai, aj, P, bt, ak, al, Q, am, bu, bv, bw, an i
	var bx, by, ao, ap, aq, bz, ar, bA, bB, bC, bD, bE, bF, bG, bH, as i
	var h, at, bI, au, av, bJ, bK, bL, bM, aw, k, ax, bN, ay, az, bO i
	var bP, bQ, bR, bS, bT, bU, aA, l, aB, bV, aC, aD, aE, bW, bX, bY i
	var bZ, aF, n, aG, b0, aH, R, S, H, aI, T, C, b1, b2, y, b3 i
	var aJ, b4, b5, aK, aL, b6, b7, b8, E, b9, ca, cb, cc, cd, ce, U i
	var aM, cf, cg, ch, ci, cj, ck, cl, cm, aN, o, aO, cn, aP, aQ, co i
	var cp, cq, cr, aR, q, aS, cs, aT, aU, ct, cu, cv, cw, cx, cy, cz i
	var aV, r, aW, cA, aX, aY, aZ, cB, cC, cD, cE, a0, s, a1, cF, a2 i
	var V, K, W, X, F, cG, cH, x, Y, cI, cJ, cK, cL, a3, cM, a4 i
	var cN, cO, Z, a5, a6, z, a7, cP, a8, a9, cQ, cR, t i
	var aa, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 j
	var c7 j
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn d
	_, _ = b7, cQ
	L = 0
	ba = m.G0
	c = ba - 208
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if G == L {
		t = L
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 1))))
	if bb != 1 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bd = *I(p.Add(a, v(u(ab))+56))
	if bc == bd {
		goto m
	}
l:
	be = Fn29563(m, l0)
	a = m.M
	if base.B2i32(be == 2) == 0 {
		t = L
		goto a
	}
m:
	A = 0
	e = c + 184
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = l3 + 32
	ac = Fn29563(m, l0)
	a = m.M
	N = base.B2i32(ac == 2)
	O = 0
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = aa
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	f = *I(p.Add(a, v(u(w))+188))
	bh = *I(p.Add(a, v(u(w))+164))
	bi = *I(p.Add(a, v(u(w))+168))
	if bh|bi != 0 {
		goto n
	}
	bj = *I(p.Add(a, u(w)))
	if bj != 2 {
		goto o
	}
	*I(p.Add(a, u(e))) = 2
	bk = i(*B(p.Add(a, v(u(w))+153)))
	if bk != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bl = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bl
	bm = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bm
	ad = l3 + 40
	bn = Fn29538(m, bf, ad)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bn)
	bo = Fn29538(m, bg, ad)
	a = m.M
	ae = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != ae))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ae))
	*B(p.Add(a, v(u(e))+10)) = b(bo)
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	am = *I(p.Add(a, u(l0)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 80, 1))))
	if bu != 1 {
		E = 0
		goto b
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	bw = *I(p.Add(a, v(u(am))+56))
	if bv != bw {
		E = 0
		goto b
	}
	an = 0
	bx = i(*B(p.Add(a, v(u(e))+8)))
	if bx&1 == an {
		E = an
		goto b
	}
	by = i(*B(p.Add(a, v(u(e))+10)))
	if by&1 != 0 {
		E = 0
		goto b
	}
	base.MemoryCopy(m, c+24, l2, i(160))
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = ao
	ap = 1
	*I(p.Add(a, v(u(c))+112)) = ap
	if Q&ap == ao {
		goto q
	}
	*I(p.Add(a, v(u(c))+120)) = 1
	aq = 4
	*I(p.Add(a, v(u(c))+56)) = aq
	bz = i(*B(p.Add(a, v(u(e))+11)))
	if bz != 0 {
		goto r
	}
	ar = aq
s:
	*I(p.Add(a, v(u(c))+40)) = ar
t:
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cS
	aL = 88
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(l3+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 8))) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l3+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = cU
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l3+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = cW
	b6 = 0
	*B(p.Add(a, v(u(c))+116)) = b(b6)
	cX = *J(p.Add(a, v(u(l3))+40))
	*J(p.Add(a, v(u(c))+24)) = cX
	cY = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, v(u(c))+80)) = cY
	cZ = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+144)) = cZ
	b7 = Fn29517(m, l5, c+24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
	E = 1
b:
	b9 = Fn29563(m, l0)
	a = m.M
	if base.B2i32(b9 == 2) == 0 {
		t = A
		goto a
	}
	if G == 1 {
		goto u
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if ca != 1 {
		t = A
		goto a
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cb&1 == 0 {
		goto g
	}
	t = A
a:
	m.G0 = c + 208
	return t
n:
	aj = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aj))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aj))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == P))
	bt = base.B2i32(f == P)
	*B(p.Add(a, v(u(e))+9)) = b(bt)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == P {
		goto v
	}
	ak = 1
w:
	if ac == 2 {
		goto x
	}
	al = 1
y:
	*I(p.Add(a, u(e))) = al
	goto e
o:
	br = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, u(e))) = br
	bs = Fn29628(m, g, O)
	a = m.M
	ah = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == ah))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == ah))
	*I(p.Add(a, v(u(e))+4)) = bs
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ai))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == ai))
	goto e
p:
	bp = Fn29628(m, g, O)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bp
	bq = Fn29628(m, f, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bq
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != af))
	ag = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != ag))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != ag))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != af))
	goto e
v:
	ak = 3
	goto w
x:
	al = ak
	goto y
q:
	bA = i(*B(p.Add(a, v(u(e))+11)))
	if bA != 1 {
		goto z
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bC != 0 {
		goto A
	}
	bD = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bD, l1+16)
	a = m.M
	bE = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bE)
A:
	bF = *I(p.Add(a, v(u(l1))+16))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bH = m.G0
	as = 32
	h = bH - as
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	at = h + 24
	c8 = Fn29585(m, bB, bF+-24, bG, at)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = c8
	*J(p.Add(a, v(u(h))+8)) = 0
	bI = Fn29574(m, h+16, h+8, at)
	a = m.M
	c9 = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + as
	if base.F64_gt(c9, d(0)) != 0 {
		goto B
	}
	au = -1
C:
	if bI != 0 {
		goto D
	}
	av = au
E:
	bJ = *I(p.Add(a, v(u(l1))+8))
	bK = *I(p.Add(a, v(u(l1))+12))
	bL = *I(p.Add(a, v(u(l0))+12))
	bM = m.G0
	aw = 32
	k = bM - aw
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = 4607182418800017408
	ax = k + 24
	da = Fn29585(m, bJ, bK, bL, ax)
	a = m.M
	*D(p.Add(a, v(u(k))+16)) = da
	*J(p.Add(a, v(u(k))+8)) = 0
	bN = Fn29574(m, k+16, k+8, ax)
	a = m.M
	db = *D(p.Add(a, v(u(k))+16))
	m.G0 = k + aw
	if base.F64_gt(db, d(0)) != 0 {
		goto F
	}
	ay = -1
G:
	if bN != 0 {
		goto H
	}
	az = ay
I:
	bO = *I(p.Add(a, v(u(l1))+8))
	bP = *I(p.Add(a, v(u(l1))+12))
	bQ = i(*B(p.Add(a, v(u(l1))+32)))
	if bQ != 0 {
		goto J
	}
	bR = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, bR, l1+16)
	a = m.M
	bS = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bS)
J:
	bT = *I(p.Add(a, v(u(l1))+16))
	bU = m.G0
	aA = 32
	l = bU - aA
	m.G0 = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = 4607182418800017408
	aB = l + 24
	dc = Fn29585(m, bO, bP, bT+-24, aB)
	a = m.M
	*D(p.Add(a, v(u(l))+16)) = dc
	*J(p.Add(a, v(u(l))+8)) = 0
	bV = Fn29574(m, l+16, l+8, aB)
	a = m.M
	dd = *D(p.Add(a, v(u(l))+16))
	m.G0 = l + aA
	if base.F64_gt(dd, d(0)) != 0 {
		goto K
	}
	aC = -1
L:
	if bV != 0 {
		goto M
	}
	aD = aC
N:
	S = av
	H = az
	aI = 3
	T = aD
O:
	C = c + 16
	if S != 0 {
		goto h
	}
	if H != T {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 17179869188
c:
	b1 = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+56)) = b1
	b2 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+120)) = b2
	*I(p.Add(a, v(u(c))+12)) = aI
	y = c + 24
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4))) = b3
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	b4 = base.B2i32(aJ != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 92, 1))) = b(b4)
	if aJ != 3 {
		goto P
	}
	*I(p.Add(a, v(u(y))+32)) = 4
P:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 4)))
	switch b5 + -2 {
	case 0:
		goto Q
	case 1:
		aK = 4
		goto i
	default:
	}
R:
	goto t
r:
	ar = 3
	goto s
z:
	aE = 0
	bW = *I(p.Add(a, v(u(l1))+8))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bZ = m.G0
	aF = 32
	n = bZ - aF
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 4607182418800017408
	aG = n + 24
	de = Fn29585(m, bW, bX, bY, aG)
	a = m.M
	*D(p.Add(a, v(u(n))+16)) = de
	*J(p.Add(a, v(u(n))+8)) = 0
	b0 = Fn29574(m, n+16, n+8, aG)
	a = m.M
	df = *D(p.Add(a, v(u(n))+16))
	m.G0 = n + aF
	if base.F64_gt(df, d(0)) != 0 {
		goto S
	}
	aH = -1
T:
	if b0 != 0 {
		goto U
	}
	R = aH
V:
	S = R
	H = R
	aI = 4
	T = aE
	goto O
B:
	au = 1
	goto C
D:
	av = 0
	goto E
F:
	ay = 1
	goto G
H:
	az = 0
	goto I
K:
	aC = 1
	goto L
M:
	aD = 0
	goto N
S:
	aH = 1
	goto T
U:
	R = aE
	goto V
h:
	if T*H == -1 {
		goto W
	}
	if S == -1 {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
W:
	if H == -1 {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
i:
	*I(p.Add(a, v(u(y))+96)) = aK
	goto R
Q:
	aK = 1
	goto i
f:
	return 0
g:
	base.MemoryCopy(m, c+24, l2, i(160))
	ce = *I(p.Add(a, u(w)))
	if u(ce) < 2 {
		goto Z
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(U)
	if Q&U != 0 {
		goto aa
	}
	aM = U
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = aM
ac:
	Z = base.B2i32(G != 1)
	a5 = l3 + Z<<4
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(a5+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = c0
	a6 = 88
	z = l3 + Z*56
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(z+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = c1
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(z+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = c2
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = c3
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(z+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = c4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = 0
	*I(p.Add(a, v(u(c))+112)) = 2
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 8)))
	*J(p.Add(a, v(u(c))+24)) = c5
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 8)))
	*J(p.Add(a, v(u(c))+80)) = c6
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+144)) = c7
	if G != 1 {
		goto ad
	}
	a7 = c + 195
ae:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	a8 = 3
	*I(p.Add(a, v(u(c))+56)) = a8
	if cP&1 != 0 {
		goto af
	}
	a9 = 4
ag:
	*I(p.Add(a, v(u(c))+40)) = a9
	cQ = Fn29517(m, l5, c+24)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto f
	}
	t = E | (Z&Q ^ 1)
	goto a
u:
	cc = i(*B(p.Add(a, v(u(e))+9)))
	if cc != 1 {
		t = A
		goto a
	}
	cd = i(*B(p.Add(a, v(u(e))+10)))
	if cd&1 != 0 {
		t = A
		goto a
	}
	goto g
Z:
	cf = i(*B(p.Add(a, v(u(e))+11)))
	if cf != 1 {
		goto ah
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ch != 0 {
		goto ai
	}
	ci = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, ci, l1+16)
	a = m.M
	cj = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cj)
ai:
	ck = *I(p.Add(a, v(u(l1))+16))
	cl = *I(p.Add(a, v(u(l0))+8))
	cm = m.G0
	aN = 32
	o = cm - aN
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = 4607182418800017408
	aO = o + 24
	dg = Fn29585(m, cg, ck+-24, cl, aO)
	a = m.M
	*D(p.Add(a, v(u(o))+16)) = dg
	*J(p.Add(a, v(u(o))+8)) = 0
	cn = Fn29574(m, o+16, o+8, aO)
	a = m.M
	dh = *D(p.Add(a, v(u(o))+16))
	m.G0 = o + aN
	if base.F64_gt(dh, d(0)) != 0 {
		goto aj
	}
	aP = -1
ak:
	if cn != 0 {
		goto al
	}
	aQ = aP
am:
	co = *I(p.Add(a, v(u(l1))+8))
	cp = *I(p.Add(a, v(u(l1))+12))
	cq = *I(p.Add(a, v(u(l0))+8))
	cr = m.G0
	aR = 32
	q = cr - aR
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aS = q + 24
	di = Fn29585(m, co, cp, cq, aS)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = di
	*J(p.Add(a, v(u(q))+8)) = 0
	cs = Fn29574(m, q+16, q+8, aS)
	a = m.M
	dj = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aR
	if base.F64_gt(dj, d(0)) != 0 {
		goto an
	}
	aT = -1
ao:
	if cs != 0 {
		goto ap
	}
	aU = aT
aq:
	ct = *I(p.Add(a, v(u(l1))+8))
	cu = *I(p.Add(a, v(u(l1))+12))
	cv = i(*B(p.Add(a, v(u(l1))+32)))
	if cv != 0 {
		goto ar
	}
	cw = *I(p.Add(a, v(u(l1))+12))
	Fn35446(m, l1, cw, l1+16)
	a = m.M
	cx = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cx)
ar:
	cy = *I(p.Add(a, v(u(l1))+16))
	cz = m.G0
	aV = 32
	r = cz - aV
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aW = r + 24
	dk = Fn29585(m, ct, cu, cy+-24, aW)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = dk
	*J(p.Add(a, v(u(r))+8)) = 0
	cA = Fn29574(m, r+16, r+8, aW)
	a = m.M
	dl = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aV
	if base.F64_gt(dl, d(0)) != 0 {
		goto as
	}
	aX = -1
at:
	if cA != 0 {
		goto au
	}
	aY = aX
av:
	K = aU
	W = aY
	X = aQ
aw:
	F = c + 16
	if X != 0 {
		goto j
	}
	if K != W {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
d:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = cG
	cH = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = cH
	*I(p.Add(a, v(u(c))+12)) = 0
	x = c + 24
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if u(Y+-1) < 2 {
		goto ax
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 1 < u(cI+-1) {
		goto ay
	}
ax:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(x))+16)) = cJ
ay:
	cK = base.B2i32(Y != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 1))) = b(cK)
	if Y != 3 {
		goto az
	}
	*I(p.Add(a, v(u(x))+32)) = 4
az:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	switch cL + -2 {
	case 0:
		goto aA
	case 1:
		a3 = 4
		goto k
	default:
	}
aB:
	cM = *I(p.Add(a, v(u(c))+56))
	a4 = 4
	cN = *I(p.Add(a, v(u(c))+120))
	cO = base.B2i32(cM == a4) & base.B2i32(cN == a4)
	*B(p.Add(a, v(u(c))+116)) = b(cO)
	goto ac
aa:
	aM = 4
	goto ab
ah:
	aZ = 0
	cB = *I(p.Add(a, v(u(l1))+8))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cD = *I(p.Add(a, v(u(l0))+8))
	cE = m.G0
	a0 = 32
	s = cE - a0
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	a1 = s + 24
	dm = Fn29585(m, cB, cC, cD, a1)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = dm
	*J(p.Add(a, v(u(s))+8)) = 0
	cF = Fn29574(m, s+16, s+8, a1)
	a = m.M
	dn = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + a0
	if base.F64_gt(dn, d(0)) != 0 {
		goto aC
	}
	a2 = -1
aD:
	if cF != 0 {
		goto aE
	}
	V = a2
aF:
	K = V
	W = aZ
	X = V
	goto aw
aj:
	aP = 1
	goto ak
al:
	aQ = 0
	goto am
an:
	aT = 1
	goto ao
ap:
	aU = 0
	goto aq
as:
	aX = 1
	goto at
au:
	aY = 0
	goto av
aC:
	a2 = 1
	goto aD
aE:
	V = aZ
	goto aF
j:
	if W*K == -1 {
		goto aG
	}
	if X == -1 {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aG:
	if K == -1 {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto d
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
aI:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto d
k:
	*I(p.Add(a, v(u(x))+96)) = a3
	goto aB
aA:
	a3 = 1
	goto k
ad:
	a7 = c + 207
	goto ae
af:
	a9 = a8
	goto ag
}
func Fn41998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bD, n, bE, bF, H, aE, bG, bH, K, aF, bI, bJ, L, aG, bK, N i
	var bL, O, aH, bM, bd, be, bN, bf, aI, bO, bP, bg, aJ, bQ, bR, P i
	var aK, bS, bT, Q, aL, bU, aM, bV, R, aN, bW, bX, S, aO, bY, aP i
	var bZ, aQ, b0, aR, bh, bi, aa, T, ab, b1, U, aS, b2, aT, bj, bk i
	var ac, V, ad, b3, W, aU, b4, b5, X, aV, b6 i
	var e, g, b7, ae, af, b8, b9, ca, cb, o, cc, ag, ah, cd, ce, cf d
	var cg, w, ch, ai, aj, ci, cj, ck, cl, q, bl, cm, cn, co, aW, cp d
	var cq, cr, cs, ct, ak, al, cu, cv, cw, cx, x, bm, cy, cz, bn, aX d
	var aY, bo, cA, bp, cB, am, an, bq, ao, br, E, cC, cD, cE, cF, ap d
	var aZ, bs, aq, a0, F, cG, cH, cI, cJ, ar, a1, bt, a2, as, bu, f d
	var cK, at, au, cL, cM, cN, cO, r, cP, av, aw, cQ, cR, cS, cT, s d
	var k, y, c, a3, z, ax, G, bv, a4, a5, bw, cU, cV, cW, Y, cX d
	var a6, b, a7, bx, t, a8, cY, ay, az, cZ, c0, c1, c2, A, by, bz d
	var c3, c4, c5, Z, c6, a9, l, h, ba, c7, aA, aB, c8, c9, da, db d
	var B, dc, dd, aC, aD, de, df, dg, dh, C, di d
	var bA, bB, bb, bC, bc j
	bD = m.G0
	n = bD - 32
	m.G0 = n
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bF = m.G0
	H = bF - 16
	m.G0 = H
	aE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aE) {
		goto t
	}
	if u(aE) < 1045430272 {
		o = g
		goto c
	}
	b7 = Fn11985(m, g, d(0), 0)
	a = m.M
	o = b7
c:
	m.G0 = H + 16
	bH = m.G0
	K = bH - 16
	m.G0 = K
	aF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aF) {
		goto u
	}
	if u(aF) < 1044816030 {
		w = d(1)
		goto d
	}
	cc = Fn11982(m, g, d(0))
	a = m.M
	w = cc
d:
	m.G0 = K + 16
	bJ = m.G0
	L = bJ - 16
	m.G0 = L
	aG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aG) {
		goto v
	}
	if u(aG) < 1044816030 {
		q = d(1)
		goto e
	}
	ch = Fn11982(m, e, d(0))
	a = m.M
	q = ch
e:
	m.G0 = L + 16
	switch bE {
	case 0:
		goto w
	case 1:
		bl = q
		goto o
	case 2, 3:
		goto x
	default:
	}
l:
	m.G0 = n + 32
	return
t:
	if !(u(aE) < 2146435072) {
		o = base.F64_sub(g, g)
		goto c
	}
	bG = Fn11984(m, g, H)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	af = *D(p.Add(a, u(H)))
	switch bG & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	b8 = Fn11985(m, af, ae, 1)
	a = m.M
	o = b8
	goto c
A:
	cb = Fn11982(m, af, ae)
	a = m.M
	o = base.F64_neg(cb)
	goto c
z:
	ca = Fn11985(m, af, ae, 1)
	a = m.M
	o = base.F64_neg(ca)
	goto c
y:
	b9 = Fn11982(m, af, ae)
	a = m.M
	o = b9
	goto c
u:
	if !(u(aF) < 2146435072) {
		w = base.F64_sub(g, g)
		goto d
	}
	bI = Fn11984(m, g, K)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ah = *D(p.Add(a, u(K)))
	switch bI & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	cd = Fn11982(m, ah, ag)
	a = m.M
	w = cd
	goto d
D:
	cg = Fn11985(m, ah, ag, 1)
	a = m.M
	w = cg
	goto d
C:
	cf = Fn11982(m, ah, ag)
	a = m.M
	w = base.F64_neg(cf)
	goto d
B:
	ce = Fn11985(m, ah, ag, 1)
	a = m.M
	w = base.F64_neg(ce)
	goto d
v:
	if !(u(aG) < 2146435072) {
		q = base.F64_sub(e, e)
		goto e
	}
	bK = Fn11984(m, e, L)
	a = m.M
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	aj = *D(p.Add(a, u(L)))
	switch bK & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	ci = Fn11982(m, aj, ai)
	a = m.M
	q = ci
	goto e
G:
	cl = Fn11985(m, aj, ai, 1)
	a = m.M
	q = cl
	goto e
F:
	ck = Fn11982(m, aj, ai)
	a = m.M
	q = base.F64_neg(ck)
	goto e
E:
	cj = Fn11985(m, aj, ai, 1)
	a = m.M
	q = base.F64_neg(cj)
	goto e
x:
	if base.F64_lt(base.F64_abs(e), d(1e-10)) == 0 {
		goto p
	}
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(g, cy)), d(1e-10)) == 0 {
		goto p
	}
	bA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bA
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bA
	goto l
o:
	cm = *D(p.Add(a, v(u(l0))+360))
	N = l0 + 312
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	co = *D(p.Add(a, u(l3)))
	aW = base.F64_mul(o, o)
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 8)))
	cq = *D(p.Add(a, v(u(N))+24))
	cr = *D(p.Add(a, v(u(N))+16))
	cs = *D(p.Add(a, v(u(N))+8))
	bL = m.G0
	O = bL - 16
	m.G0 = O
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto H
	}
	if u(aH) < 1045430272 {
		x = e
		goto f
	}
	ct = Fn11985(m, e, d(0), 0)
	a = m.M
	x = ct
f:
	m.G0 = O + 16
	bm = base.F64_abs(base.F64_sub(cm, base.F64_sub(base.F64_mul(cn, co), base.F64_mul(base.F64_mul(o, w), base.F64_add(base.F64_mul(aW, base.F64_add(base.F64_mul(aW, base.F64_add(base.F64_mul(aW, cp), cq)), cr)), cs)))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(x, bm)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(bl, bm)
	goto l
w:
	bl = base.F64_neg(q)
	goto o
H:
	if !(u(aH) < 2146435072) {
		x = base.F64_sub(e, e)
		goto f
	}
	bM = Fn11984(m, e, O)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	al = *D(p.Add(a, u(O)))
	switch bM & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	cu = Fn11985(m, al, ak, 1)
	a = m.M
	x = cu
	goto f
K:
	cx = Fn11982(m, al, ak)
	a = m.M
	x = base.F64_neg(cx)
	goto f
J:
	cw = Fn11985(m, al, ak, 1)
	a = m.M
	x = base.F64_neg(cw)
	goto f
I:
	cv = Fn11982(m, al, ak)
	a = m.M
	x = cv
	goto f
p:
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	bn = base.F64_add(e, cz)
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bn
	bd = l1 + 64
	aX = *D(p.Add(a, v(u(l0))+368))
	aY = *D(p.Add(a, u(l1)))
	be = l1 + 72
	bN = m.G0
	bf = 16
	aI = bN - bf
	m.G0 = aI
	bO = Fn29441(m, be, l3, aI+15)
	a = m.M
	m.G0 = aI + bf
	if bO == 0 {
		bp = bn
		goto L
	}
	bo = d(0)
	bP = m.G0
	bg = 16
	aJ = bP - bg
	m.G0 = aJ
	bQ = Fn29441(m, bd, n+8, aJ+15)
	a = m.M
	m.G0 = aJ + bg
	if bQ != 0 {
		h = bo
		ba = bo
		goto M
	}
	cA = *D(p.Add(a, v(u(n))+8))
	bp = cA
L:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = 0
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	am = base.F64_sub(bp, cB)
	if base.F64_lt(am, d(-3.141592653589793)) != 0 {
		goto N
	}
	an = am
O:
	if base.F64_gt(an, d(3.141592653589793)) != 0 {
		goto P
	}
	bq = an
Q:
	ao = base.F64_div(base.F64_sub(aY, aX), aY)
	br = base.F64_sub(d(1), ao)
	E = *D(p.Add(a, u(l3)))
	bR = m.G0
	P = bR - 16
	m.G0 = P
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto R
	}
	if u(aK) < 1044381696 {
		ap = E
		goto m
	}
	cC = Fn11988(m, E, d(0), 0)
	a = m.M
	ap = cC
m:
	m.G0 = P + 16
	aZ = base.F64_mul(br, ap)
	bs = d(1)
	aq = base.F64_div(bs, base.F64_sqrt(base.F64_add(base.F64_mul(aZ, aZ), bs)))
	a0 = base.F64_mul(aZ, aq)
	F = *D(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	bT = m.G0
	Q = bT - 16
	m.G0 = Q
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto S
	}
	if u(aL) < 1044381696 {
		ar = F
		goto n
	}
	cG = Fn11988(m, F, d(0), 0)
	a = m.M
	ar = cG
n:
	m.G0 = Q + 16
	a1 = base.F64_mul(br, ar)
	bt = d(1)
	a2 = base.F64_div(bt, base.F64_sqrt(base.F64_add(base.F64_mul(a1, a1), bt)))
	as = base.F64_mul(a1, a2)
	bu = base.F64_mul(a2, aq)
	aM = 0
	f = am
T:
	bV = m.G0
	R = bV - 16
	m.G0 = R
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto U
	}
	if u(aN) < 1044816030 {
		r = d(1)
		goto g
	}
	cK = Fn11982(m, f, d(0))
	a = m.M
	r = cK
g:
	m.G0 = R + 16
	bX = m.G0
	S = bX - 16
	m.G0 = S
	aO = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aO) {
		goto V
	}
	if u(aO) < 1045430272 {
		s = f
		goto h
	}
	cP = Fn11985(m, f, d(0), 0)
	a = m.M
	s = cP
h:
	m.G0 = S + 16
	k = base.F64_mul(aq, s)
	y = base.F64_sub(base.F64_mul(a2, a0), base.F64_mul(base.F64_mul(aq, as), r))
	c = base.F64_sqrt(base.F64_add(base.F64_mul(k, k), base.F64_mul(y, y)))
	a3 = base.F64_div(base.F64_mul(bu, s), c)
	*D(p.Add(a, v(u(n))+16)) = base.F64_sub(d(1), base.F64_mul(a3, a3))
	z = base.F64_add(base.F64_mul(as, a0), base.F64_mul(bu, r))
	aP = 16
	bZ = m.G0
	aQ = bZ - aP
	m.G0 = aQ
	b0 = Fn29441(m, n+aP, n+24, aQ+15)
	a = m.M
	m.G0 = aQ + aP
	ax = *D(p.Add(a, v(u(n))+16))
	if b0 != 0 {
		G = d(0)
		goto W
	}
	G = base.F64_sub(z, base.F64_div(base.F64_mul(a0, base.F64_add(as, as)), ax))
W:
	bv = d(4)
	a4 = base.F64_mul(base.F64_mul(base.F64_mul(ao, d(0.0625)), ax), base.F64_add(base.F64_mul(ao, base.F64_add(base.F64_mul(ax, d(-3)), bv)), bv))
	a5 = base.F64_mul(G, G)
	bw = base.F64_add(base.F64_add(a5, a5), d(-1))
	if base.F64_eq(z, z)&base.F64_eq(c, c) != 0 {
		goto X
	}
	b = base.F64_add(c, z)
a:
	a7 = base.F64_add(base.F64_mul(base.F64_mul(a3, base.F64_mul(ao, base.F64_sub(d(1), a4))), base.F64_add(base.F64_mul(base.F64_mul(c, a4), base.F64_add(base.F64_mul(base.F64_mul(z, a4), bw), G)), b)), bq)
	if base.F64_gt(base.F64_abs(base.F64_sub(f, a7)), d(1e-12)) == 0 {
		goto q
	}
	if base.F64_lt(base.F64_abs(a7), d(3.141592653589793)) == 0 {
		goto q
	}
	if u(aM) < 999 {
		aM = aM + 1
		f = a7
		goto T
	}
q:
	bx = base.F64_div(aY, aX)
	t = base.F64_mul(base.F64_add(base.F64_mul(bx, bx), d(-1)), ax)
	a8 = base.F64_mul(base.F64_mul(t, d(0.0009765625)), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(-47)), d(74))), d(-128))), d(256)))
	b1 = m.G0
	U = b1 - 16
	m.G0 = U
	aS = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aS) {
		goto Y
	}
	if u(aS) < 1044816030 {
		A = d(1)
		goto i
	}
	cY = Fn11982(m, b, d(0))
	a = m.M
	A = cY
i:
	m.G0 = U + 16
	by = d(4)
	bz = d(-3)
	if base.F64_eq(y, y)&base.F64_eq(k, k) != 0 {
		goto Z
	}
	l = base.F64_add(k, y)
b:
	h = l
	ba = base.F64_mul(base.F64_mul(aX, base.F64_add(base.F64_mul(base.F64_mul(t, d(6.103515625e-05)), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(-175)), d(320))), d(-768))), d(4096))), d(1))), base.F64_sub(b, base.F64_mul(base.F64_mul(c, a8), base.F64_add(base.F64_mul(base.F64_mul(a8, d(0.25)), base.F64_add(base.F64_mul(A, bw), base.F64_mul(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(c, c), by), bz), base.F64_mul(base.F64_div(a8, d(-6)), G)), base.F64_add(base.F64_mul(a5, by), bz)))), G))))
M:
	b3 = m.G0
	W = b3 - 16
	m.G0 = W
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto aa
	}
	if u(aU) < 1045430272 {
		B = h
		goto j
	}
	c7 = Fn11985(m, h, d(0), 0)
	a = m.M
	B = c7
j:
	m.G0 = W + 16
	dc = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(ba, B), dc)
	b5 = m.G0
	X = b5 - 16
	m.G0 = X
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto ab
	}
	if u(aV) < 1044816030 {
		C = d(1)
		goto k
	}
	dd = Fn11982(m, h, d(0))
	a = m.M
	C = dd
k:
	m.G0 = X + 16
	di = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_div(base.F64_mul(ba, C), di)
	goto l
N:
	an = base.F64_add(am, d(6.283185307179586))
	goto O
P:
	bq = base.F64_add(an, d(-6.283185307179586))
	goto Q
R:
	if !(u(aK) < 2146435072) {
		ap = base.F64_sub(E, E)
		goto m
	}
	bS = Fn11984(m, E, P)
	a = m.M
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	cF = Fn11988(m, cD, cE, bS&1)
	a = m.M
	ap = cF
	goto m
S:
	if !(u(aL) < 2146435072) {
		ar = base.F64_sub(F, F)
		goto n
	}
	bU = Fn11984(m, F, Q)
	a = m.M
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	cJ = Fn11988(m, cH, cI, bU&1)
	a = m.M
	ar = cJ
	goto n
U:
	if !(u(aN) < 2146435072) {
		r = base.F64_sub(f, f)
		goto g
	}
	bW = Fn11984(m, f, R)
	a = m.M
	at = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	au = *D(p.Add(a, u(R)))
	switch bW & 3 {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	}
	cL = Fn11982(m, au, at)
	a = m.M
	r = cL
	goto g
ae:
	cO = Fn11985(m, au, at, 1)
	a = m.M
	r = cO
	goto g
ad:
	cN = Fn11982(m, au, at)
	a = m.M
	r = base.F64_neg(cN)
	goto g
ac:
	cM = Fn11985(m, au, at, 1)
	a = m.M
	r = base.F64_neg(cM)
	goto g
V:
	if !(u(aO) < 2146435072) {
		s = base.F64_sub(f, f)
		goto h
	}
	bY = Fn11984(m, f, S)
	a = m.M
	av = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	aw = *D(p.Add(a, u(S)))
	switch bY & 3 {
	default:
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	}
	cQ = Fn11985(m, aw, av, 1)
	a = m.M
	s = cQ
	goto h
ah:
	cT = Fn11982(m, aw, av)
	a = m.M
	s = base.F64_neg(cT)
	goto h
ag:
	cS = Fn11985(m, aw, av, 1)
	a = m.M
	s = base.F64_neg(cS)
	goto h
af:
	cR = Fn11982(m, aw, av)
	a = m.M
	s = cR
	goto h
X:
	bB = base.I64_reinterpret_f64(z)
	aR = base.I32_wrap_i64(j(v(bB) >> 32))
	bh = base.I32_wrap_i64(bB)
	if aR+-1072693248|bh == 0 {
		cU = Fn11980(m, c)
		a = m.M
		b = cU
		goto a
	}
	bi = i(u(aR)>>30) & 2
	bb = base.I64_reinterpret_f64(c)
	aa = bi | base.I32_wrap_i64(j(v(bb)>>63))
	T = base.I32_wrap_i64(j(v(bb)>>32)) & 2147483647
	if T|base.I32_wrap_i64(bb) != 0 {
		goto ai
	}
	switch aa {
	default:
		a6 = c
	case 2:
		goto aj
	case 3:
		goto ak
	}
r:
	b = a6
	goto a
ai:
	ab = aR & 2147483647
	if ab|bh != 0 {
		goto al
	}
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
ak:
	b = d(-3.141592653589793)
	goto a
aj:
	b = d(3.141592653589793)
	goto a
al:
	if ab != 2146435072 {
		goto am
	}
	if T == 2146435072 {
		cV = *D(p.Add(a, base.MemoryEA(m, v(u(aa<<3)), 9826144, 8)))
		b = cV
		goto a
	}
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(aa<<3)), 9826176, 8)))
	a6 = cX
	goto r
am:
	if T == 2146435072 {
		goto an
	}
	if u(T) <= u(ab+67108864) {
		goto ao
	}
an:
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
ao:
	if bi == 0 {
		goto ap
	}
	if u(T+67108864) < u(ab) {
		Y = d(0)
		goto aq
	}
ap:
	cW = Fn11980(m, base.F64_abs(base.F64_div(c, z)))
	a = m.M
	Y = cW
aq:
	switch aa {
	default:
		a6 = Y
		goto r
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
	}
	b = base.F64_add(base.F64_add(Y, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
as:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(Y, d(-1.2246467991473532e-16)))
	goto a
ar:
	b = base.F64_neg(Y)
	goto a
Y:
	if !(u(aS) < 2146435072) {
		A = base.F64_sub(b, b)
		goto i
	}
	b2 = Fn11984(m, b, U)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	az = *D(p.Add(a, u(U)))
	switch b2 & 3 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	cZ = Fn11982(m, az, ay)
	a = m.M
	A = cZ
	goto i
av:
	c2 = Fn11985(m, az, ay, 1)
	a = m.M
	A = c2
	goto i
au:
	c1 = Fn11982(m, az, ay)
	a = m.M
	A = base.F64_neg(c1)
	goto i
at:
	c0 = Fn11985(m, az, ay, 1)
	a = m.M
	A = base.F64_neg(c0)
	goto i
Z:
	bC = base.I64_reinterpret_f64(y)
	aT = base.I32_wrap_i64(j(v(bC) >> 32))
	bj = base.I32_wrap_i64(bC)
	if aT+-1072693248|bj == 0 {
		c3 = Fn11980(m, k)
		a = m.M
		l = c3
		goto b
	}
	bk = i(u(aT)>>30) & 2
	bc = base.I64_reinterpret_f64(k)
	ac = bk | base.I32_wrap_i64(j(v(bc)>>63))
	V = base.I32_wrap_i64(j(v(bc)>>32)) & 2147483647
	if V|base.I32_wrap_i64(bc) != 0 {
		goto aw
	}
	switch ac {
	default:
		a9 = k
	case 2:
		goto ax
	case 3:
		goto ay
	}
s:
	l = a9
	goto b
aw:
	ad = aT & 2147483647
	if ad|bj != 0 {
		goto az
	}
	l = base.F64_copysign(d(1.5707963267948966), k)
	goto b
ay:
	l = d(-3.141592653589793)
	goto b
ax:
	l = d(3.141592653589793)
	goto b
az:
	if ad != 2146435072 {
		goto aA
	}
	if V == 2146435072 {
		c4 = *D(p.Add(a, base.MemoryEA(m, v(u(ac<<3)), 9826144, 8)))
		l = c4
		goto b
	}
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(ac<<3)), 9826176, 8)))
	a9 = c6
	goto s
aA:
	if V == 2146435072 {
		goto aB
	}
	if u(V) <= u(ad+67108864) {
		goto aC
	}
aB:
	l = base.F64_copysign(d(1.5707963267948966), k)
	goto b
aC:
	if bk == 0 {
		goto aD
	}
	if u(V+67108864) < u(ad) {
		Z = d(0)
		goto aE
	}
aD:
	c5 = Fn11980(m, base.F64_abs(base.F64_div(k, y)))
	a = m.M
	Z = c5
aE:
	switch ac {
	default:
		a9 = Z
		goto s
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
	}
	l = base.F64_add(base.F64_add(Z, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aG:
	l = base.F64_sub(d(3.141592653589793), base.F64_add(Z, d(-1.2246467991473532e-16)))
	goto b
aF:
	l = base.F64_neg(Z)
	goto b
aa:
	if !(u(aU) < 2146435072) {
		B = base.F64_sub(h, h)
		goto j
	}
	b4 = Fn11984(m, h, W)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aB = *D(p.Add(a, u(W)))
	switch b4 & 3 {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	c8 = Fn11985(m, aB, aA, 1)
	a = m.M
	B = c8
	goto j
aJ:
	db = Fn11982(m, aB, aA)
	a = m.M
	B = base.F64_neg(db)
	goto j
aI:
	da = Fn11985(m, aB, aA, 1)
	a = m.M
	B = base.F64_neg(da)
	goto j
aH:
	c9 = Fn11982(m, aB, aA)
	a = m.M
	B = c9
	goto j
ab:
	if !(u(aV) < 2146435072) {
		C = base.F64_sub(h, h)
		goto k
	}
	b6 = Fn11984(m, h, X)
	a = m.M
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aD = *D(p.Add(a, u(X)))
	switch b6 & 3 {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	}
	de = Fn11982(m, aD, aC)
	a = m.M
	C = de
	goto k
aM:
	dh = Fn11985(m, aD, aC, 1)
	a = m.M
	C = dh
	goto k
aL:
	dg = Fn11982(m, aD, aC)
	a = m.M
	C = base.F64_neg(dg)
	goto k
aK:
	df = Fn11985(m, aD, aC, 1)
	a = m.M
	C = base.F64_neg(df)
	goto k
}
func Fn45120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	a := m.M
	var ae, af, c, ag, ah, ai, aj, ak, al, G, H, am, n, K, L, an i
	var ao, g, ap, aq, r, N, s, ar, O, as, at, au, av, P, aw, o i
	var ax, Q, ay, az, aA, aB, aC, aD, R, aE, aF, aG, aH, t, S, h i
	var T, V, aI, aJ, aK, aL, W, aM, aN, e, aO, aP, w, X, aQ, x i
	var Y, d, Z, y, aR, aS, aT, aa, f, aU, z, A, aV, aW, C, D i
	var aX, aY, aZ, a0, a1, a2, a3, ab, a4, a5, a6, E, a7, a8, a9, l i
	var ba, F, bb, ac, bc, bd, be, bf, bg, bh, bi, q i
	var bj, ad, bk, bl j
	_, _, _, _, _, _, _, _ = az, aB, aZ, a2, a5, a7, ba, bd
	ae = l6
	af = m.G0
	c = af - 320
	m.G0 = c
	base.MemoryFill(m, c+80, i(0), i(240))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 17711136
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+72)) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = ah
	ai = *I(p.Add(a, v(u(l1))+1792))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = ai
	aj = *I(p.Add(a, v(u(l1))+1800))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = aj
	base.MemoryCopy(m, c+176, l1+1816, i(33))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = l1 + 1896
	*J(p.Add(a, v(u(c))+224)) = l5
	*I(p.Add(a, v(u(c))+220)) = l4
	*I(p.Add(a, v(u(c))+216)) = l3
	*B(p.Add(a, v(u(c))+232)) = b(ae)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4))) = l1 + 1940
	*I(p.Add(a, v(u(c))+304)) = l1 + 1936
	bj = *J(p.Add(a, v(u(l1))+1808))
	*J(p.Add(a, v(u(c))+168)) = bj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6884, 4)))
	*I(p.Add(a, v(u(c))+292)) = ak
	al = *I(p.Add(a, v(u(l1))+1928))
	*I(p.Add(a, v(u(c))+296)) = al
	G = 1
	H = *I(p.Add(a, v(u(l1))+1024))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if am != G {
		goto k
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 68, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if K == L {
		s = 1
		goto e
	}
	an = *I(p.Add(a, v(u(n))+32))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	g = K
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<2+i(u(g)>>6)&67108860)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+g&255<<2)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 109, 1))))
	if L+-1 == g {
		s = r
		goto e
	}
	N = 1
	if r&N != 0 {
		g = g + N
		goto l
	}
	s = r
e:
	if s&1 == 0 {
		O = G
		goto m
	}
k:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9088, 4)))
	O = base.B2i32(ar != 0)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = l1
	*B(p.Add(a, v(u(c))+312)) = b(O)
	if l2 != 0 {
		goto n
	}
	as = *I(p.Add(a, v(u(l1))+v(k[10])))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+32)), 0, 4)))
	if at != 0 {
		goto o
	}
n:
	*I(p.Add(a, v(u(c))+84)) = 1
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6888, 4))) = 3
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if au != 0 {
		goto p
	}
	av = base.AtomicLoad32_8u(m, l0, i(153))
	if av != 1 {
		goto q
	}
p:
	P = 1
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if aw != 0 {
		q = P
		goto c
	}
	o = l1 + 3128
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ax&15 != 0 {
		goto r
	}
	Q = 0
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if ay == Q {
		goto s
	}
r:
	az = Fn9547(m, o, 0)
	a = m.M
s:
	Fn24131(m, l1, 1053)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto f
	}
	aB = Fn9550(m, o)
	a = m.M
	q = P
c:
	m.G0 = c + 320
	return q
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 0
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ad
	*J(p.Add(a, v(u(c))+32)) = ad
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if aC != 1 {
		goto t
	}
	Fn45112(m, l0, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
t:
	R = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if aF <= 0 {
		goto u
	}
	t = 1
g:
	S = R
	h = aE
v:
	if h == 0 {
		E = 0
		goto h
	}
	T = h + 8
	if t != 0 {
		goto w
	}
	V = Fn26320(m, 0, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = V
	if V == 0 {
		goto b
	}
	Fn45121(m, c+32, c+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
x:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if W == 0 {
		goto b
	}
	aM = m.T0[W].(func(*base.Module, i) i)(m, c+72)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	e = Fn9626(m, c+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	X = Fn64572(m, aP, 65536, w, w)
	a = m.M
	if X == w {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 1
y:
	aQ = *I(p.Add(a, u(e)))
	x = 0
	Y = Fn64572(m, aQ, 2, x, x)
	a = m.M
	if Y == x {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 10207
z:
	d = 31
A:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 1))))
	if Z == 47 {
		goto i
	}
	if Z == 92 {
		goto i
	}
	d = d + -1
	goto A
f:
	return 0
B:
	if -1 < l {
		q = E
		goto c
	}
	bi = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bi)
	a = m.M
	q = E
	goto c
a:
	bf = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < bg {
		goto C
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, bh)
	a = m.M
C:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto f
u:
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if aG != 1 {
		t = 0
		goto g
	}
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	t = base.B2i32(aH == 0)
	goto g
h:
	a7 = Fn45111(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+44))
	l = *I(p.Add(a, v(u(c))+36))
	ba = base.B2i32(l < 0)
	if l < 0 {
		goto D
	}
	F = l
E:
	if F == 0 {
		goto F
	}
	bb = *I(p.Add(a, v(u(c))+40))
	if l < 0 {
		goto G
	}
	ac = c + 40
H:
	Fn26329(m, 0, ac, F)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
F:
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = 18823
	bd = Fn26360(m, l1, c+12, 1, 8, c+72)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto B
I:
	a5 = Fn9629(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	E = 1
	goto h
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	S = ab
	h = a4
	goto v
w:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aK == 0 {
		goto b
	}
	goto x
i:
	y = 0
	if d == 26 {
		goto J
	}
	if d != 16 {
		f = y
		goto d
	}
J:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 1))))
	if aR != 112 {
		f = y
		goto d
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if aS != 108 {
		f = y
		goto d
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if aT == 95 {
		goto K
	}
	aa = 0
L:
	f = aa
d:
	if f == 0 {
		goto j
	}
	aU = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, aU, 512, z, z)
	a = m.M
	if A == z {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = f
	aV = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aV
j:
	aW = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, aW, 256, C, C)
	a = m.M
	if D == C {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 13
	*I(p.Add(a, u(D))) = 86303
M:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	*I(p.Add(a, u(c))) = aY
	aZ = Fn45122(m, e, 479689, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto N
	}
	goto I
K:
	aa = 305676
	goto L
N:
	a1 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn9629(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
D:
	F = a9
	goto E
G:
	ac = bb
	goto H
}
func Fn45256(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, c, e, aK, Q, aL, R, aM, aN, aO, t, aP, aQ, aR, aS, aT i
	var w, aU, d, aV, aW, S, aX, aY, aZ, a0, x, a1, a2, a3, a4, a5 i
	var a6, a7, T, a8, V, a9, ba, W, bb, X, bc, bd, g, Y, Z, be i
	var aa, ab, bf, bg, ac, y, ad, ae, z, af, ag, A, ah, bh, bi, ai i
	var aj, ak, al, bj, am, an, bk, bl, bm, ao, C, ap, aq, D, ar, as i
	var E, at, F, G, K, bn, bo, bp, bq, au, L, f, N, l, av, aw i
	var ax, ay, n, o, az, aA, br, aB, aC, aD, q, bs, aE, bt, bu, bv i
	var bw, bx, aF, by, bz, bA, r, bB, bC, bD, bE, aG, aH, bF, bG, bH i
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, s i
	var O, aI, bS, bT, bU, bV, P j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aZ, a2, a4, ba, bd, bg, bh, bp, bz, bD, bH, bP, bR
	aJ = m.G0
	c = aJ - 1120
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = 0
	*J(p.Add(a, v(u(c))+1108)) = 0
	base.MemoryFill(m, c+568, i(0), i(537))
	e = Fn24176(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = 1
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if aL != Q {
		goto e
	}
	R = 0
	Fn52178(m, 1381, R, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = Q
b:
	m.G0 = c + 1120
	return s
a:
	return 0
e:
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = O
	aN = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 2))) = h(aN)
	*J(p.Add(a, v(u(c))+16)) = O
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+44)) = aO
	t = Fn9798(m, 128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	aQ = Fn14813(m, t, 404305, 255, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(c))+48)) = t
	aS = Fn12334(m, c+16, c+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	w = Fn9798(m, 128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+52)) = 9
	*I(p.Add(a, v(u(c))+48)) = 362377
	aI = 0
	d = Fn12990(m, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = aI
	*I(p.Add(a, u(d))) = 9948728
	aV = 8
	*B(p.Add(a, v(u(d))+98)) = b(aV)
	*I(p.Add(a, v(u(d))+80)) = 20
	aW = i(*B(p.Add(a, v(u(d))+107)))
	if aW&1 != 0 {
		goto h
	}
	*I(p.Add(a, v(u(d))+80)) = 21
h:
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	S = 1
	*B(p.Add(a, v(u(d))+103)) = b(S)
	*B(p.Add(a, v(u(d))+64)) = b(S)
	*J(p.Add(a, v(u(d))+56)) = bS
	aX = 1
	*B(p.Add(a, v(u(d))+107)) = b(aX)
	aY = 8
	*B(p.Add(a, v(u(d))+98)) = b(aY)
	*I(p.Add(a, u(d))) = 10284176
g:
	*I(p.Add(a, v(u(c))+48)) = w
	aZ = Fn12334(m, c+16, c+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = Fn9798(m, 128)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	a2 = Fn14813(m, x, 465869, 3, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	*I(p.Add(a, v(u(c))+48)) = x
	a4 = Fn12334(m, c+16, c+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn24164(m, l0, c+16, 5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		s = 1
		goto b
	}
	T = 18376516
	a8 = i(*B(p.Add(a, base.MemoryEA(m, 18376516, 0, 1))))
	if a8&15 != 0 {
		goto j
	}
	V = 0
	a9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(V), base.Ui32(i(10))))
	if a9 == V {
		goto k
	}
j:
	ba = Fn9547(m, T, 0)
	a = m.M
k:
	W = 18377356
	bb = i(*B(p.Add(a, base.MemoryEA(m, 18377356, 0, 1))))
	if bb&15 != 0 {
		goto l
	}
	X = 0
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, W, i(4), 4))), base.Ui32(X), base.Ui32(i(10))))
	if bc == X {
		goto m
	}
l:
	bd = Fn9547(m, W, 0)
	a = m.M
m:
	g = 0
n:
	Y = c + 568 + g
	if g == 511 {
		goto o
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(Z)
	if Z != 0 {
		g = g + 1
		goto n
	}
p:
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18377256, 4)))
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	*J(p.Add(a, v(u(c))+1096)) = bT
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	*I(p.Add(a, v(u(c))+1112)) = bf
	bg = Fn9550(m, 18376516)
	a = m.M
	ac = i(*B(p.Add(a, v(u(c))+568)))
	if ac == aa {
		A = aa
		goto q
	}
	y = c + 568
	ad = 0
	ae = ac
r:
	if ae&255 == 47 {
		goto s
	}
	z = ad
t:
	af = y + 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if ag != 0 {
		y = af
		ad = z
		ae = ag
		goto r
	}
	A = z
q:
	ah = 0
	bh = Fn52084(m, 18377592, 1, 0, ah, ah)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ai = c + 568
	if A != 0 {
		goto u
	}
	aj = 0
v:
	ak = ai + aj
w:
	al = Fn52073(m, 18377592, c+48, 512)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if u(al) < 2 {
		goto x
	}
	am = 0
	an = al + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+48+an)), 0, 1))) = b(am)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 88, 4)))
	m.T0[bl].(func(*base.Module, i))(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = i(*B(p.Add(a, v(u(c))+48)))
	if ao == 0 {
		E = am
		goto y
	}
	C = c + 48
	ap = 0
	aq = ao
z:
	if aq&255 == 47 {
		goto A
	}
	D = ap
B:
	ar = C + 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if as != 0 {
		C = ar
		ap = D
		aq = as
		goto z
	}
	E = D
y:
	at = c + 48
	if E != 0 {
		goto C
	}
	F = 0
D:
	G = at + F
	K = an - F
	bn = *I(p.Add(a, u(e)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i, i) i)(m, e, G, K, 15060140)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if K != 0 {
		goto E
	}
	aB = 0
F:
	if aB != 0 {
		goto G
	}
	bU = *J(p.Add(a, v(u(c))+1096))
	aC = *I(p.Add(a, v(u(c))+1112))
	r = aC
	P = bU + base.I64_extend_i32_s(aC)
d:
	bB = *I(p.Add(a, u(e)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 40, 4)))
	bD = m.T0[bC].(func(*base.Module, i, j, i, i) i)(m, e, P, 1, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if r != 0 {
		goto H
	}
	aG = 258090
I:
	if r != 0 {
		goto J
	}
	aH = 2
K:
	bF = *I(p.Add(a, u(e)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 48, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i, i, i) i)(m, e, aG, aH, 15060140)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, u(e)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 92, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto w
	}
L:
	bR = Fn9550(m, 18377356)
	a = m.M
	s = 1
	goto b
o:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(be)
	goto p
s:
	z = y
	goto t
u:
	aj = A - ai + 1
	goto v
x:
	bN = 0
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 18377736, 4)))
	if bO == -1 {
		goto L
	}
	bP = Fn9550(m, 18377356)
	a = m.M
	Fn24192(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	s = bN
	goto b
A:
	D = C
	goto B
C:
	F = E - at + 1
	goto D
G:
	aD = 0
	q = Fn52214(m, c+48, 67108864, aD)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 <= q {
		goto M
	}
	r = aD
	P = 0
	goto d
E:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if au != 0 {
		goto N
	}
	az = ak
	aA = 0
O:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	aB = aA - br
	goto F
N:
	L = G + 1
	f = ak
	N = K + -1
	l = au
P:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l&255 != av {
		n = f
		o = l
		goto c
	}
	if av == 0 {
		n = f
		o = l
		goto c
	}
	if N == 0 {
		n = f
		o = l
		goto c
	}
	aw = 1
	ax = f + aw
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if ay != 0 {
		L = L + aw
		f = ax
		N = N + -1
		l = ay
		goto P
	}
	n = ax
	o = 0
c:
	az = n
	aA = o & 255
	goto O
M:
	aE = 0
	bt = Fn52218(m, q, c+12, 4, aE)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 4 {
		aF = aE
		goto Q
	}
	bv = *I(p.Add(a, v(u(c))+12))
	bw = *I(p.Add(a, k[16]))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	aF = base.B2i32(bv == bx)
Q:
	bV = Fn52220(m, q, 0, 2, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn52215(m, q, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	r = aF
	P = bV
	goto d
H:
	aG = 162848
	goto I
J:
	aH = 3
	goto K
}
func Fn45827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, b, q, at, V, W, X, au, av, aw, c, ax, ay, r, Y, az i
	var s, Z, e, aa, t, aA, aB, aC, ab, g, aD, w, x, aE, aF, y i
	var ac, n, ad, z, ae, A, aG, C, D, aH, E, F, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, af, l, ag, aS, ah, d, aT, aU, G, ai i
	var aV, H, aj, ak, f, al, K, aW, aX, aY, am, h, aZ, L, N, a0 i
	var a1, O, an, o, ao, P, ap, Q, a2, R, S, a3, T, U, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, aq, ar i
	var bd, be j
	_, _, _, _, _, _ = aK, aN, aP, a6, a9, bb
	as = m.G0
	b = as - 64
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if at != 3 {
		goto b
	}
	V = q + 76
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 600, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if X != 0 {
		goto k
	}
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = V
	m.T0[av].(func(*base.Module, i, i, i, i, i))(m, l1, 1, W, 202486, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	aR = *I(p.Add(a, v(u(l0))+v(k[17])))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 52, 4)))
	if af != 0 {
		goto l
	}
	ar = 10586
m:
	m.G0 = b + 64
	return ar
k:
	if X == W {
		goto b
	}
	c = Fn9626(m, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	Y = Fn64572(m, ay, 65536, r, r)
	a = m.M
	if Y == r {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 1
n:
	az = *I(p.Add(a, u(c)))
	s = 0
	Z = Fn64572(m, az, 2, s, s)
	a = m.M
	if Z == s {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 10583
o:
	e = 35
p:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[18]))), 0, 1))))
	if aa == 47 {
		goto e
	}
	if aa == 92 {
		goto e
	}
	e = e + -1
	goto p
a:
	return 0
e:
	t = 0
	if (e+-3)&-5 != 17 {
		g = t
		goto c
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
	if aA != 112 {
		g = t
		goto c
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 1))))
	if aB != 108 {
		g = t
		goto c
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[21]))), 0, 1))))
	if aC == 95 {
		goto q
	}
	ab = 0
r:
	g = ab
c:
	if g == 0 {
		goto f
	}
	aD = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aD, 512, w, w)
	a = m.M
	if x == w {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	aE = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aE
f:
	aF = *I(p.Add(a, u(c)))
	y = 0
	ac = Fn64572(m, aF, 128, y, y)
	a = m.M
	if ac == y {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 6944
s:
	n = 31
t:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[21]))), 0, 1))))
	if ad == 47 {
		goto g
	}
	if ad == 92 {
		goto g
	}
	z = -1
	ae = n + z
	if ae != z {
		n = ae
		goto t
	}
	A = z
u:
	aG = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, aG, 64, C, C)
	a = m.M
	if D == C {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 30 - A
	*I(p.Add(a, u(D))) = A + 519067
v:
	aH = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aH, 256, E, E)
	a = m.M
	if F == E {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 24
	*I(p.Add(a, u(F))) = 210634
w:
	aI = *I(p.Add(a, v(u(l0))+v(k[17])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 600, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = aJ
	*I(p.Add(a, v(u(b))+32)) = V
	aK = Fn9627(m, c, 10583, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto x
	}
	aP = Fn9629(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
q:
	ab = 305676
	goto r
x:
	aM = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = Fn9629(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
g:
	A = n
	goto u
l:
	l = af
	ag = 0
y:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 236, 4)))
	d = Fn9626(m, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	ai = Fn64572(m, aU, 65536, G, G)
	a = m.M
	if ai == G {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 2
z:
	aV = *I(p.Add(a, u(d)))
	H = 0
	aj = Fn64572(m, aV, 2, H, H)
	a = m.M
	if aj == H {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10584
A:
	ak = base.B2i32(aS == 1126) | ag
	f = 35
B:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[18]))), 0, 1))))
	if al == 47 {
		goto h
	}
	if al == 92 {
		goto h
	}
	f = f + -1
	goto B
C:
	if ak&1 != 0 {
		goto D
	}
	aq = 10586
E:
	ar = aq
	goto m
h:
	K = 0
	if (f+-3)&-5 != 17 {
		h = K
		goto d
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	if aW != 112 {
		h = K
		goto d
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if aX != 108 {
		h = K
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if aY == 95 {
		goto F
	}
	am = 0
G:
	h = am
d:
	if h == 0 {
		goto i
	}
	aZ = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, aZ, 512, L, L)
	a = m.M
	if N == L {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = h
	a0 = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = a0
i:
	a1 = *I(p.Add(a, u(d)))
	O = 0
	an = Fn64572(m, a1, 128, O, O)
	a = m.M
	if an == O {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 6960
H:
	o = 31
I:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[21]))), 0, 1))))
	if ao == 47 {
		goto j
	}
	if ao == 92 {
		goto j
	}
	P = -1
	ap = o + P
	if ap != P {
		o = ap
		goto I
	}
	Q = P
J:
	a2 = *I(p.Add(a, u(d)))
	R = 0
	S = Fn64572(m, a2, 64, R, R)
	a = m.M
	if S == R {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 30 - Q
	*I(p.Add(a, u(S))) = Q + 519067
K:
	a3 = *I(p.Add(a, u(d)))
	T = 0
	U = Fn64572(m, a3, 256, T, T)
	a = m.M
	if U == T {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 24
	*I(p.Add(a, u(U))) = 210634
L:
	a4 = *I(p.Add(a, v(u(l))+200))
	a5 = *I(p.Add(a, v(u(l))+220))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = a5
	*I(p.Add(a, u(b))) = a4
	a6 = Fn9627(m, d, 10584, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto M
	}
	bb = Fn9629(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ah != 0 {
		l = ah
		ag = ak
		goto y
	}
	goto C
F:
	am = 305676
	goto G
M:
	a8 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = Fn9629(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
j:
	Q = o
	goto J
D:
	aq = 10585
	goto E
}
func Fn46024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, L, c, d, N, O, P, Q, R, e, T, U, V, W, X, f i
	var Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, h, ai, r, aj, ak i
	var al, l, am, an, ao, ap, aq, ar, as, at, au, av, aw, x, ax, ay i
	var az, aA, aB, aC, y, aD, aE, aF, aG, aH, aI, z, n, A, aJ, aK i
	var s, o, C, t, aL, D, aM, E, F, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, G, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, q, bj, H, bk, bl, K i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ i
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT j
	_, _, _, _ = aE, aN, bj, bk
	w = 0
	L = m.G0
	c = L - 160
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(w)
	d = Fn45321(m, c+108, 11)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	e = Fn9782(m, c+84, P, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		G = w
		goto c
	}
	U = *I(p.Add(a, v(u(l1))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	W = *I(p.Add(a, v(u(l1))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	f = Fn9782(m, c+72, V, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	Z = *I(p.Add(a, v(u(l1))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	ab = *I(p.Add(a, v(u(l1))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	g = Fn9782(m, c+60, aa, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(l1))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = *I(p.Add(a, v(u(l1))+12))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	h = Fn9782(m, c+48, af, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l1))+8))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	ak = *I(p.Add(a, v(u(r))+24))
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	al = *I(p.Add(a, v(u(r))+16))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	l = Fn9646(m, c+20, 9359917)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn45337(m, c+32, d, e, h, base.I32_wrap_i64(bM), l, f, g, base.I32_wrap_i64(bL), base.I32_wrap_i64(bK))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto i
	}
	as = i(*B(p.Add(a, v(u(c))+32)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < at {
		goto j
	}
	au = *I(p.Add(a, v(u(c))+96))
	av = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, au, av&2147483647)
	a = m.M
j:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = aw
	bO = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+96)) = bO
	x = 0
	*B(p.Add(a, v(u(c))+36)) = b(x)
	*B(p.Add(a, v(u(c))+47)) = b(x)
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ax {
		goto k
	}
	ay = *I(p.Add(a, u(l)))
	az = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
k:
	if as&1 == 0 {
		goto l
	}
	aA = 1
	*B(p.Add(a, u(l5))) = b(aA)
	aB = *I(p.Add(a, v(u(c))+96))
	aC = i(*S(p.Add(a, v(u(c))+107)))
	if aC < 0 {
		goto m
	}
	y = c + 96
n:
	*I(p.Add(a, v(u(c))+4)) = y
	*I(p.Add(a, u(c))) = 484403
	Fn52178(m, 3200, 0, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	bi = *I(p.Add(a, v(u(c))+96))
	q = i(*S(p.Add(a, v(u(c))+107)))
	bj = base.B2i32(q < 0)
	if q < 0 {
		goto o
	}
	H = c + 96
p:
	bk = Fn9465(m, l2, H)
	a = m.M
	bl = *I(p.Add(a, v(u(c))+100))
	if q < 0 {
		goto q
	}
	K = q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = K
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bm {
		goto s
	}
	bn = *I(p.Add(a, u(h)))
	bo = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
s:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bp {
		goto t
	}
	bq = *I(p.Add(a, u(g)))
	br = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
t:
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bs {
		goto u
	}
	bt = *I(p.Add(a, u(f)))
	bu = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
u:
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bv {
		goto v
	}
	bw = *I(p.Add(a, u(e)))
	bx = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
v:
	by = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < by {
		goto w
	}
	bz = *I(p.Add(a, v(u(c))+96))
	bA = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < bB {
		goto x
	}
	bC = *I(p.Add(a, v(u(d))+36))
	bD = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
x:
	bE = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < bE {
		goto y
	}
	bF = *I(p.Add(a, v(u(d))+20))
	bG = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
y:
	bH = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < bH {
		goto z
	}
	bI = *I(p.Add(a, v(u(d))+8))
	bJ = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
z:
	m.G0 = c + 160
	return l2
b:
	return 0
c:
	a6 = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(G) {
		goto A
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < a9 {
		goto B
	}
	ba = *I(p.Add(a, v(u(d))+36))
	bb = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
B:
	bc = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < bc {
		goto C
	}
	bd = *I(p.Add(a, v(u(d))+20))
	be = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, bd, be&2147483647)
	a = m.M
C:
	bf = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < bf {
		goto D
	}
	bg = *I(p.Add(a, v(u(d))+8))
	bh = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto b
d:
	a1 = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a2 {
		goto E
	}
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
E:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	G = a5
	goto c
e:
	aX = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aY {
		goto F
	}
	aZ = *I(p.Add(a, u(f)))
	a0 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
f:
	aT = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aU {
		goto G
	}
	aV = *I(p.Add(a, u(g)))
	aW = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto e
a:
	aP = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aQ {
		goto H
	}
	aR = *I(p.Add(a, u(h)))
	aS = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto f
i:
	ao = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ap {
		goto I
	}
	aq = *I(p.Add(a, u(l)))
	ar = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
l:
	aE = Fn7950(m, c+96, 1102451, 77)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l1))+12))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	if aH == 0 {
		goto g
	}
	aI = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4)))
	n = 4030
	A = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1756, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 52, 4)))
	s = A
	o = -40
J:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[22]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[23]))), 0, 4)))
	if n < t {
		goto h
	}
	if C+t <= n {
		goto h
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	D = 2
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+(n-t)<<(uint(D)%32)+s<<(uint(D)%32))), 0, 4)))
	F = aM
K:
	aN = Fn24115(m, z, n, A, 1, F, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
m:
	y = aB
	goto n
L:
	F = 433701
	goto K
h:
	E = o + 4
	if E != 0 {
		s = C + s
		o = E
		goto J
	}
	goto L
o:
	H = bi
	goto p
q:
	K = bl
	goto r
}
func Fn47545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var ag u
	a := m.M
	var by, d, bz, bA, D, aE, E, aF, bB, r, aG, aH, aI, bC, ah, bD i
	var bE, bF, ai, aj, bG, bH, bI, aJ, aK, f, ak, c, bJ, al, aL, am i
	var bK, g, F, s, an, aM, ao, G, aN, H, aO, bL, t, aP, aQ, aR i
	var bM, K, L, aS, bN, bO, bP, h, e, aT, aU, k, aV, bQ, N, aW i
	var aX, bR, w, aY, O, aZ, P, a0, bS, x, a1, a2, a3, a4, a5, bT i
	var a6, a7, Q, a8, l, a9, bU, y, ba, bb, bc, z, ap, R, bd, S i
	var be, bV, A, bf, bg, bh, aq, bi, bW, bX, bj, bk, n, bl, bY, T i
	var bm, bn, bZ, ar, b0, b1, as, b2, b3, b4, at, au, b5, b6, av, b7 i
	var b8, b9, ca, cb, cc, cd, bo, bp, bq, V, ce, C, br, bs, aw, o i
	var bt, W, X, Y, Z, cf, ax, bu, cg, bv, bw, ay, aa, bx, ch, ci i
	var cj, ck, cl i
	var ab, az, cm, q, ac, aA, cn, ad, aB, co, ae, aC, cp, af, aD, cq j
	var cr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bL, bQ, bS, bU, bV, bY, b3, b6, ce, ci, ck
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47524(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	D = l0 + 52
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aE == 0 {
		goto h
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	E = aE
	aF = D
u:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	bB = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto v
	}
	r = E
w:
	if v(az) < v(ab) {
		goto x
	}
	aG = 0
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E+aG)), 0, 4)))
	if aH != 0 {
		E = aH
		aF = r
		goto u
	}
	if r == D {
		goto h
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if v(cm) <= v(ab) {
		aI = r
		goto z
	}
h:
	aI = D
z:
	if base.B2i32(aI != D) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ah = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ah, -1)
	a = m.M
b:
	ck = Fn47529(m, d+8)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ci = Fn47529(m, d+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aJ {
		goto C
	}
	aK = aJ + -4
	*I(p.Add(a, v(u(l0))+228)) = aK
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))) = b(ak)
	*B(p.Add(a, v(u(f))+32)) = b(ak)
	*B(p.Add(a, v(u(f))+8)) = b(ak)
	*J(p.Add(a, u(f))) = 0
	am = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = l2
	Fn46882(m, am)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	F = g + 16
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	an = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	ao = i(*B(p.Add(a, v(u(g))+8)))
	if ao != 0 {
		K = aM
		goto i
	}
	G = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	H = aN
	aO = G
E:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	bL = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto F
	}
	t = H
G:
	if v(aA) < v(ac) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H+aP)), 0, 4)))
	if aQ != 0 {
		H = aQ
		aO = t
		goto E
	}
	if t == G {
		goto j
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(cn) <= v(ac) {
		aR = t
		goto J
	}
j:
	aR = G
J:
	if base.B2i32(aR != G) == 0 {
		K = aM
		goto i
	}
	Fn47516(m, l0+48, F)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	K = 1
i:
	L = g + 36
	if an&1 != 0 {
		h = K
		goto k
	}
	aS = l0 + 80
	bN = Fn47546(m, aS, L)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == l0+84 {
		h = K
		goto k
	}
	Fn47547(m, aS, L)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = 1
k:
	e = g + 64
	if s&1 != 0 {
		w = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		w = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bQ = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	N = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = N
		goto K
	}
	if N == aU {
		w = h
		goto d
	}
	if u(e) < u(N+16) {
		w = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	w = 1
d:
	if ao != 0 {
		goto P
	}
	aY = 0
	O = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	P = aZ
	a0 = O
Q:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 8)))
	bS = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto R
	}
	x = P
S:
	if v(aB) < v(ad) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P+a1)), 0, 4)))
	if a2 != 0 {
		P = a2
		a0 = x
		goto Q
	}
	if x == O {
		goto l
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(co) <= v(ad) {
		a3 = x
		goto V
	}
l:
	a3 = O
V:
	if base.B2i32(a3 != O) == 0 {
		ap = aY
		goto W
	}
P:
	a4 = 1
	if an&a4 != 0 {
		goto X
	}
	a5 = Fn46883(m, l0+64, L)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		z = a7
		goto f
	}
	if s&1 == 0 {
		goto m
	}
	z = a7
f:
	if ao != 0 {
		aq = z
		goto Y
	}
	ap = z
W:
	R = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	S = bd
	be = R
Z:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	bV = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aa
	}
	A = S
ab:
	if v(aC) < v(ae) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S+bf)), 0, 4)))
	if bg != 0 {
		S = bg
		be = A
		goto Z
	}
	if A == R {
		goto n
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(cp) <= v(ae) {
		bh = A
		goto ae
	}
n:
	bh = R
ae:
	if bh != R {
		av = ap
		goto o
	}
	aq = ap
Y:
	if an&1 != 0 {
		goto af
	}
	bi = Fn46883(m, l0+64, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if s&1 == 0 {
		goto p
	}
ag:
	if bX == 0 {
		goto c
	}
	av = aq
o:
	if av == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47525(m, d+8, d+44)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+228))
	b9 = *I(p.Add(a, v(u(l0))+224))
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(ca) < u((b8-b9)>>2) {
		goto ah
	}
	Fn47531(m, l0+224, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	r = aF
	goto w
x:
	aG = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ai = l0 + 164
am:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(aj), base.Ui32(aj+1)))
	if aj != bG {
		goto am
	}
	bH = Fn9368(m, ai, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 72, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	al = 1
	*B(p.Add(a, v(u(c))+8)) = b(al)
	*J(p.Add(a, u(c))) = q
	*B(p.Add(a, v(u(c))+32)) = b(al)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(al)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aL
	*J(p.Add(a, v(u(c))+44)) = q
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	am = c
	goto D
F:
	t = aO
	goto G
H:
	aP = 4
	goto I
L:
	N = aV
	goto M
N:
	aW = 4
	goto O
R:
	x = a0
	goto S
T:
	a1 = 4
	goto U
m:
	Q = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = Q
ao:
	bU = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	y = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = y
		goto ao
	}
	if y == Q {
		goto q
	}
	if u(y+16) <= u(e) {
		bc = y
		goto at
	}
q:
	bc = Q
at:
	z = base.B2i32(bc != Q)
	goto f
X:
	if s&1 != 0 {
		z = a4
		goto f
	}
	goto m
ap:
	y = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	A = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47533(m, l0, d+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l3)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	*I(p.Add(a, v(u(ar))+4)) = b0 + 1
	Fn47184(m, l0, ar)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	as = l0 + 156
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if b2 != 0 {
		goto au
	}
	b3 = Fn9521(m, as, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bY = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	T = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = T
		goto aw
	}
	if T == bk {
		goto c
	}
	if u(T+16) <= u(e) {
		av = aq
		goto o
	}
	goto c
af:
	if s&1 != 0 {
		goto c
	}
	goto p
ax:
	T = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	if b4 == 0 {
		goto aB
	}
	at = l0 + 164
aC:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, at, i(0), 4))), base.Ui32(au), base.Ui32(au+1)))
	if au != b5 {
		goto aC
	}
	b6 = Fn9368(m, at, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cc = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cc
	Fn47527(m, d+24, d+44)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	V = bo
aD:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 8)))
	ce = base.B2i32(v(aD) < v(af))
	if v(aD) < v(af) {
		goto aE
	}
	C = V
aF:
	if v(aD) < v(af) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(V+br)), 0, 4)))
	if bs != 0 {
		bq = C
		V = bs
		goto aD
	}
	aw = 0
	if C == bp {
		aa = aw
		goto g
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if v(af) < v(cq) {
		aa = aw
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if o == 0 {
		aa = aw
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		ay = bt
		goto r
	}
	W = *I(p.Add(a, v(u(l0))+208))
	X = *I(p.Add(a, v(u(l0))+212))
	if W == X {
		goto s
	}
	Y = 0
aI:
	Z = W + Y
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if cf != o {
		goto aJ
	}
	ax = X - W - Y + -4
	bu = Z + 4
	if bu != X {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Z + ax
	ay = bv
r:
	*I(p.Add(a, v(u(o))+4)) = ay + 1
	aa = o
g:
	bx = aa
	goto ak
aE:
	C = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	ay = 0
	goto r
aJ:
	bw = Y + 4
	if W+bw != X {
		Y = bw
		goto aI
	}
	goto s
aK:
	if ax == 0 {
		goto aM
	}
	base.MemoryCopy(m, Z, bu, ax)
aM:
	cg = *I(p.Add(a, v(u(o))+4))
	bv = cg
	goto aL
}
func Fn47572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var ag u
	a := m.M
	var by, d, bz, bA, D, aE, E, aF, bB, r, aG, aH, aI, bC, ah, bD i
	var bE, bF, ai, aj, bG, bH, bI, aJ, aK, f, ak, c, bJ, al, aL, am i
	var bK, g, F, s, an, aM, ao, G, aN, H, aO, bL, t, aP, aQ, aR i
	var bM, K, L, aS, bN, bO, bP, h, e, aT, aU, k, aV, bQ, N, aW i
	var aX, bR, w, aY, O, aZ, P, a0, bS, x, a1, a2, a3, a4, a5, bT i
	var a6, a7, Q, a8, l, a9, bU, y, ba, bb, bc, z, ap, R, bd, S i
	var be, bV, A, bf, bg, bh, aq, bi, bW, bX, bj, bk, n, bl, bY, T i
	var bm, bn, bZ, ar, b0, b1, as, b2, b3, b4, at, au, b5, b6, av, b7 i
	var b8, b9, ca, cb, cc, cd, bo, bp, bq, V, ce, C, br, bs, aw, o i
	var bt, W, X, Y, Z, cf, ax, bu, cg, bv, bw, ay, aa, bx, ch, ci i
	var cj, ck, cl i
	var ab, az, cm, q, ac, aA, cn, ad, aB, co, ae, aC, cp, af, aD, cq j
	var cr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bL, bQ, bS, bU, bV, bY, b3, b6, ce, ci, ck
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47551(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	D = l0 + 52
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aE == 0 {
		goto h
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	E = aE
	aF = D
u:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	bB = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto v
	}
	r = E
w:
	if v(az) < v(ab) {
		goto x
	}
	aG = 0
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E+aG)), 0, 4)))
	if aH != 0 {
		E = aH
		aF = r
		goto u
	}
	if r == D {
		goto h
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if v(cm) <= v(ab) {
		aI = r
		goto z
	}
h:
	aI = D
z:
	if base.B2i32(aI != D) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ah = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ah, -1)
	a = m.M
b:
	ck = Fn47556(m, d+8)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ci = Fn47556(m, d+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aJ {
		goto C
	}
	aK = aJ + -4
	*I(p.Add(a, v(u(l0))+228)) = aK
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))) = b(ak)
	*B(p.Add(a, v(u(f))+32)) = b(ak)
	*B(p.Add(a, v(u(f))+8)) = b(ak)
	*J(p.Add(a, u(f))) = 0
	am = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = l2
	Fn46896(m, am)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	F = g + 16
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	an = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	ao = i(*B(p.Add(a, v(u(g))+8)))
	if ao != 0 {
		K = aM
		goto i
	}
	G = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	H = aN
	aO = G
E:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	bL = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto F
	}
	t = H
G:
	if v(aA) < v(ac) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H+aP)), 0, 4)))
	if aQ != 0 {
		H = aQ
		aO = t
		goto E
	}
	if t == G {
		goto j
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(cn) <= v(ac) {
		aR = t
		goto J
	}
j:
	aR = G
J:
	if base.B2i32(aR != G) == 0 {
		K = aM
		goto i
	}
	Fn47516(m, l0+48, F)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	K = 1
i:
	L = g + 36
	if an&1 != 0 {
		h = K
		goto k
	}
	aS = l0 + 80
	bN = Fn47546(m, aS, L)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == l0+84 {
		h = K
		goto k
	}
	Fn47547(m, aS, L)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = 1
k:
	e = g + 64
	if s&1 != 0 {
		w = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		w = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bQ = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	N = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = N
		goto K
	}
	if N == aU {
		w = h
		goto d
	}
	if u(e) < u(N+16) {
		w = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	w = 1
d:
	if ao != 0 {
		goto P
	}
	aY = 0
	O = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	P = aZ
	a0 = O
Q:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 8)))
	bS = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto R
	}
	x = P
S:
	if v(aB) < v(ad) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P+a1)), 0, 4)))
	if a2 != 0 {
		P = a2
		a0 = x
		goto Q
	}
	if x == O {
		goto l
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(co) <= v(ad) {
		a3 = x
		goto V
	}
l:
	a3 = O
V:
	if base.B2i32(a3 != O) == 0 {
		ap = aY
		goto W
	}
P:
	a4 = 1
	if an&a4 != 0 {
		goto X
	}
	a5 = Fn46897(m, l0+64, L)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		z = a7
		goto f
	}
	if s&1 == 0 {
		goto m
	}
	z = a7
f:
	if ao != 0 {
		aq = z
		goto Y
	}
	ap = z
W:
	R = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	S = bd
	be = R
Z:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	bV = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aa
	}
	A = S
ab:
	if v(aC) < v(ae) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S+bf)), 0, 4)))
	if bg != 0 {
		S = bg
		be = A
		goto Z
	}
	if A == R {
		goto n
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(cp) <= v(ae) {
		bh = A
		goto ae
	}
n:
	bh = R
ae:
	if bh != R {
		av = ap
		goto o
	}
	aq = ap
Y:
	if an&1 != 0 {
		goto af
	}
	bi = Fn46897(m, l0+64, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if s&1 == 0 {
		goto p
	}
ag:
	if bX == 0 {
		goto c
	}
	av = aq
o:
	if av == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47552(m, d+8, d+44)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+228))
	b9 = *I(p.Add(a, v(u(l0))+224))
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(ca) < u((b8-b9)>>2) {
		goto ah
	}
	Fn47558(m, l0+224, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	r = aF
	goto w
x:
	aG = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ai = l0 + 164
am:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(aj), base.Ui32(aj+1)))
	if aj != bG {
		goto am
	}
	bH = Fn9368(m, ai, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 72, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	al = 1
	*B(p.Add(a, v(u(c))+8)) = b(al)
	*J(p.Add(a, u(c))) = q
	*B(p.Add(a, v(u(c))+32)) = b(al)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(al)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aL
	*J(p.Add(a, v(u(c))+44)) = q
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	am = c
	goto D
F:
	t = aO
	goto G
H:
	aP = 4
	goto I
L:
	N = aV
	goto M
N:
	aW = 4
	goto O
R:
	x = a0
	goto S
T:
	a1 = 4
	goto U
m:
	Q = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = Q
ao:
	bU = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	y = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = y
		goto ao
	}
	if y == Q {
		goto q
	}
	if u(y+16) <= u(e) {
		bc = y
		goto at
	}
q:
	bc = Q
at:
	z = base.B2i32(bc != Q)
	goto f
X:
	if s&1 != 0 {
		z = a4
		goto f
	}
	goto m
ap:
	y = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	A = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47560(m, l0, d+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l3)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	*I(p.Add(a, v(u(ar))+4)) = b0 + 1
	Fn47196(m, l0, ar)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	as = l0 + 156
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if b2 != 0 {
		goto au
	}
	b3 = Fn9521(m, as, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bY = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	T = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = T
		goto aw
	}
	if T == bk {
		goto c
	}
	if u(T+16) <= u(e) {
		av = aq
		goto o
	}
	goto c
af:
	if s&1 != 0 {
		goto c
	}
	goto p
ax:
	T = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	if b4 == 0 {
		goto aB
	}
	at = l0 + 164
aC:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, at, i(0), 4))), base.Ui32(au), base.Ui32(au+1)))
	if au != b5 {
		goto aC
	}
	b6 = Fn9368(m, at, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cc = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cc
	Fn47554(m, d+24, d+44)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	V = bo
aD:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 8)))
	ce = base.B2i32(v(aD) < v(af))
	if v(aD) < v(af) {
		goto aE
	}
	C = V
aF:
	if v(aD) < v(af) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(V+br)), 0, 4)))
	if bs != 0 {
		bq = C
		V = bs
		goto aD
	}
	aw = 0
	if C == bp {
		aa = aw
		goto g
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if v(af) < v(cq) {
		aa = aw
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if o == 0 {
		aa = aw
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		ay = bt
		goto r
	}
	W = *I(p.Add(a, v(u(l0))+208))
	X = *I(p.Add(a, v(u(l0))+212))
	if W == X {
		goto s
	}
	Y = 0
aI:
	Z = W + Y
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if cf != o {
		goto aJ
	}
	ax = X - W - Y + -4
	bu = Z + 4
	if bu != X {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Z + ax
	ay = bv
r:
	*I(p.Add(a, v(u(o))+4)) = ay + 1
	aa = o
g:
	bx = aa
	goto ak
aE:
	C = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	ay = 0
	goto r
aJ:
	bw = Y + 4
	if W+bw != X {
		Y = bw
		goto aI
	}
	goto s
aK:
	if ax == 0 {
		goto aM
	}
	base.MemoryCopy(m, Z, bu, ax)
aM:
	cg = *I(p.Add(a, v(u(o))+4))
	bv = cg
	goto aL
}
func Fn47600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var R u
	a := m.M
	var a2, d, a3, a4, al, a5, a6, a7, S, a8, a9, ba, T, V, bb, bc i
	var bd, am, an, f, W, c, be, ao, ap, bf, X, bg, g, y, o, Y i
	var aq, Z, z, ar, A, as, bh, q, at, au, av, bi, C, D, aw, bj i
	var bk, bl, h, e, ax, ay, k, az, bm, E, aA, aB, bn, r, aC, F i
	var aD, G, aE, bo, s, aF, aG, aH, aI, aJ, bp, aK, aL, H, aM, l i
	var aN, bq, t, aO, aP, aQ, w, aa, K, aR, L, aS, br, x, aT, aU i
	var aV, ab, aW, bs, bt, aX, aY, n, aZ, bu, N, a0, a1, bv, ac, bw i
	var bx, ad, by, bz, bA, ae, af, bB, bC, ag, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ i
	var ah, O, ai, bR, P, aj, bS, Q, ak, bT, bU j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a9, bc, bh, bm, bo, bq, br, bu, bz, bC, bN, bP
	a2 = m.G0
	d = a2 - 48
	m.G0 = d
	a3 = Fn47575(m, d+8, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	if l2 != 0 {
		goto q
	}
	al = l0 + 80
	a5 = Fn47513(m, al, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == l0+84 {
		goto b
	}
	Fn47517(m, al, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = l0 + 156
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a8 != 0 {
		goto r
	}
	a9 = Fn9521(m, S, -1)
	a = m.M
b:
	bP = Fn47580(m, d+8)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
s:
	*I(p.Add(a, u(l3))) = bK
	goto b
a:
	bM = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bN = Fn47580(m, d+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto e
	}
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto e
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bd == am {
		goto t
	}
	an = am + -4
	*I(p.Add(a, v(u(l0))+228)) = an
	f = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(W)
	*B(p.Add(a, v(u(f))+32)) = b(W)
	*B(p.Add(a, v(u(f))+8)) = b(W)
	*J(p.Add(a, u(f))) = 0
	X = f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = l2
	Fn46948(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	y = g + 16
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	Y = i(*B(p.Add(a, v(u(g))+32)))
	aq = 0
	Z = i(*B(p.Add(a, v(u(g))+8)))
	if Z != 0 {
		C = aq
		goto g
	}
	z = l0 + 52
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if ar == 0 {
		goto h
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	A = ar
	as = z
v:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	bh = base.B2i32(v(ai) < v(O))
	if v(ai) < v(O) {
		goto w
	}
	q = A
x:
	if v(ai) < v(O) {
		goto y
	}
	at = 0
z:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A+at)), 0, 4)))
	if au != 0 {
		A = au
		as = q
		goto v
	}
	if q == z {
		goto h
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(bR) <= v(O) {
		av = q
		goto A
	}
h:
	av = z
A:
	if base.B2i32(av != z) == 0 {
		C = aq
		goto g
	}
	Fn47516(m, l0+48, y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	C = 1
g:
	D = g + 40
	if Y&1 != 0 {
		h = C
		goto i
	}
	aw = l0 + 80
	bj = Fn47513(m, aw, D)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == l0+84 {
		h = C
		goto i
	}
	Fn47517(m, aw, D)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	h = 1
i:
	e = g + 84
	if o&1 != 0 {
		r = h
		goto d
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	if ax == 0 {
		r = h
		goto d
	}
	ay = l0 + 116
	k = ax
	az = ay
B:
	bm = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto C
	}
	E = k
D:
	if u(k+16) < u(e) {
		goto E
	}
	aA = 0
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k+aA)), 0, 4)))
	if aB != 0 {
		k = aB
		az = E
		goto B
	}
	if E == ay {
		r = h
		goto d
	}
	if u(e) < u(E+16) {
		r = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = 1
d:
	if Z != 0 {
		goto G
	}
	aC = 0
	F = l0 + 36
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aD == aC {
		goto j
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	G = aD
	aE = F
H:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bo = base.B2i32(v(aj) < v(P))
	if v(aj) < v(P) {
		goto I
	}
	s = G
J:
	if v(aj) < v(P) {
		goto K
	}
	aF = 0
L:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G+aF)), 0, 4)))
	if aG != 0 {
		G = aG
		aE = s
		goto H
	}
	if s == F {
		goto j
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(bS) <= v(P) {
		aH = s
		goto M
	}
j:
	aH = F
M:
	if base.B2i32(aH != F) == 0 {
		aa = aC
		goto N
	}
G:
	aI = 1
	if Y&aI != 0 {
		goto O
	}
	aJ = Fn46937(m, l0+64, D)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aK = l0 + 68
	aL = base.B2i32(aJ != aK)
	if aJ == aK {
		w = aL
		goto f
	}
	if o&1 == 0 {
		goto k
	}
	w = aL
f:
	if Z != 0 {
		ab = w
		goto P
	}
	aa = w
N:
	K = l0 + 36
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aR == 0 {
		goto l
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = aR
	aS = K
Q:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 8)))
	br = base.B2i32(v(ak) < v(Q))
	if v(ak) < v(Q) {
		goto R
	}
	x = L
S:
	if v(ak) < v(Q) {
		goto T
	}
	aT = 0
U:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+aT)), 0, 4)))
	if aU != 0 {
		L = aU
		aS = x
		goto Q
	}
	if x == K {
		goto l
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(bT) <= v(Q) {
		aV = x
		goto V
	}
l:
	aV = K
V:
	if aV != K {
		ag = aa
		goto m
	}
	ab = aa
P:
	if Y&1 != 0 {
		goto W
	}
	aW = Fn46937(m, l0+64, D)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = base.B2i32(aW != l0+68)
	if aW != l0+68 {
		goto X
	}
	if o&1 == 0 {
		goto n
	}
X:
	if bt == 0 {
		goto c
	}
	ag = ab
m:
	if ag == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47576(m, d+8, d+44)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+228))
	bF = *I(p.Add(a, v(u(l0))+224))
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bG) < u((bE-bF)>>2) {
		goto Y
	}
	Fn47582(m, l0+224, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
o:
	bK = Fn47597(m, l0, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto s
r:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if ba == 0 {
		goto Z
	}
	T = l0 + 164
aa:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(V), base.Ui32(V+1)))
	if V != bb {
		goto aa
	}
	bc = Fn9368(m, T, 2147483647)
	a = m.M
Z:
	goto b
t:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto ab
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ah
	ao = 1
	*B(p.Add(a, v(u(c))+8)) = b(ao)
	*J(p.Add(a, u(c))) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(ao)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ah
	ap = 40
	base.MemoryFill(m, c+ap, i(0), ap)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bf = 1
	*B(p.Add(a, v(u(c))+80)) = b(bf)
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	X = c
	goto u
w:
	q = as
	goto x
y:
	at = 4
	goto z
C:
	E = az
	goto D
E:
	aA = 4
	goto F
I:
	s = aE
	goto J
K:
	aF = 4
	goto L
k:
	H = l0 + 100
	aM = *I(p.Add(a, v(u(l0))+100))
	if aM == 0 {
		goto p
	}
	l = aM
	aN = H
ac:
	bq = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ad
	}
	t = l
ae:
	if u(l+16) < u(e) {
		goto af
	}
	aO = 0
ag:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l+aO)), 0, 4)))
	if aP != 0 {
		l = aP
		aN = t
		goto ac
	}
	if t == H {
		goto p
	}
	if u(t+16) <= u(e) {
		aQ = t
		goto ah
	}
p:
	aQ = H
ah:
	w = base.B2i32(aQ != H)
	goto f
O:
	if o&1 != 0 {
		w = aI
		goto f
	}
	goto k
ad:
	t = aN
	goto ae
af:
	aO = 4
	goto ag
R:
	x = aS
	goto S
T:
	aT = 4
	goto U
c:
	Fn47584(m, l0, d+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l3)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(ac))+4)) = bw + 1
	Fn47208(m, l0, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	ad = l0 + 156
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if by != 0 {
		goto ai
	}
	bz = Fn9521(m, ad, -1)
	a = m.M
aj:
	goto b
n:
	aX = *I(p.Add(a, v(u(l0))+100))
	if aX == 0 {
		goto c
	}
	aY = l0 + 100
	n = aX
	aZ = aY
ak:
	bu = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto al
	}
	N = n
am:
	if u(n+16) < u(e) {
		goto an
	}
	a0 = 0
ao:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+a0)), 0, 4)))
	if a1 != 0 {
		n = a1
		aZ = N
		goto ak
	}
	if N == aY {
		goto c
	}
	if u(N+16) <= u(e) {
		ag = ab
		goto m
	}
	goto c
W:
	if o&1 != 0 {
		goto c
	}
	goto n
al:
	N = aZ
	goto am
an:
	a0 = 4
	goto ao
ai:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if bA == 0 {
		goto ap
	}
	ae = l0 + 164
aq:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), base.Ui32(af), base.Ui32(af+1)))
	if af != bB {
		goto aq
	}
	bC = Fn9368(m, ae, 2147483647)
	a = m.M
ap:
	goto aj
Y:
	bI = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bI
	Fn47578(m, d+24, d+44)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn47627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var R u
	a := m.M
	var a2, d, a3, a4, al, a5, a6, a7, S, a8, a9, ba, T, V, bb, bc i
	var bd, am, an, f, W, c, be, ao, ap, bf, X, bg, g, y, o, Y i
	var aq, Z, z, ar, A, as, bh, q, at, au, av, bi, C, D, aw, bj i
	var bk, bl, h, e, ax, ay, k, az, bm, E, aA, aB, bn, r, aC, F i
	var aD, G, aE, bo, s, aF, aG, aH, aI, aJ, bp, aK, aL, H, aM, l i
	var aN, bq, t, aO, aP, aQ, w, aa, K, aR, L, aS, br, x, aT, aU i
	var aV, ab, aW, bs, bt, aX, aY, n, aZ, bu, N, a0, a1, bv, ac, bw i
	var bx, ad, by, bz, bA, ae, af, bB, bC, ag, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ i
	var ah, O, ai, bR, P, aj, bS, Q, ak, bT, bU j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a9, bc, bh, bm, bo, bq, br, bu, bz, bC, bN, bP
	a2 = m.G0
	d = a2 - 48
	m.G0 = d
	a3 = Fn47602(m, d+8, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	if l2 != 0 {
		goto q
	}
	al = l0 + 80
	a5 = Fn47513(m, al, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == l0+84 {
		goto b
	}
	Fn47517(m, al, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = l0 + 156
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a8 != 0 {
		goto r
	}
	a9 = Fn9521(m, S, -1)
	a = m.M
b:
	bP = Fn47607(m, d+8)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
s:
	*I(p.Add(a, u(l3))) = bK
	goto b
a:
	bM = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bN = Fn47607(m, d+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto e
	}
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto e
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bd == am {
		goto t
	}
	an = am + -4
	*I(p.Add(a, v(u(l0))+228)) = an
	f = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(W)
	*B(p.Add(a, v(u(f))+32)) = b(W)
	*B(p.Add(a, v(u(f))+8)) = b(W)
	*J(p.Add(a, u(f))) = 0
	X = f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = l2
	Fn47018(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	y = g + 16
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	Y = i(*B(p.Add(a, v(u(g))+32)))
	aq = 0
	Z = i(*B(p.Add(a, v(u(g))+8)))
	if Z != 0 {
		C = aq
		goto g
	}
	z = l0 + 52
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if ar == 0 {
		goto h
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	A = ar
	as = z
v:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	bh = base.B2i32(v(ai) < v(O))
	if v(ai) < v(O) {
		goto w
	}
	q = A
x:
	if v(ai) < v(O) {
		goto y
	}
	at = 0
z:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A+at)), 0, 4)))
	if au != 0 {
		A = au
		as = q
		goto v
	}
	if q == z {
		goto h
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(bR) <= v(O) {
		av = q
		goto A
	}
h:
	av = z
A:
	if base.B2i32(av != z) == 0 {
		C = aq
		goto g
	}
	Fn47516(m, l0+48, y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	C = 1
g:
	D = g + 40
	if Y&1 != 0 {
		h = C
		goto i
	}
	aw = l0 + 80
	bj = Fn47513(m, aw, D)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == l0+84 {
		h = C
		goto i
	}
	Fn47517(m, aw, D)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	h = 1
i:
	e = g + 84
	if o&1 != 0 {
		r = h
		goto d
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	if ax == 0 {
		r = h
		goto d
	}
	ay = l0 + 116
	k = ax
	az = ay
B:
	bm = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto C
	}
	E = k
D:
	if u(k+16) < u(e) {
		goto E
	}
	aA = 0
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k+aA)), 0, 4)))
	if aB != 0 {
		k = aB
		az = E
		goto B
	}
	if E == ay {
		r = h
		goto d
	}
	if u(e) < u(E+16) {
		r = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = 1
d:
	if Z != 0 {
		goto G
	}
	aC = 0
	F = l0 + 36
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aD == aC {
		goto j
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	G = aD
	aE = F
H:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bo = base.B2i32(v(aj) < v(P))
	if v(aj) < v(P) {
		goto I
	}
	s = G
J:
	if v(aj) < v(P) {
		goto K
	}
	aF = 0
L:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G+aF)), 0, 4)))
	if aG != 0 {
		G = aG
		aE = s
		goto H
	}
	if s == F {
		goto j
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(bS) <= v(P) {
		aH = s
		goto M
	}
j:
	aH = F
M:
	if base.B2i32(aH != F) == 0 {
		aa = aC
		goto N
	}
G:
	aI = 1
	if Y&aI != 0 {
		goto O
	}
	aJ = Fn47014(m, l0+64, D)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aK = l0 + 68
	aL = base.B2i32(aJ != aK)
	if aJ == aK {
		w = aL
		goto f
	}
	if o&1 == 0 {
		goto k
	}
	w = aL
f:
	if Z != 0 {
		ab = w
		goto P
	}
	aa = w
N:
	K = l0 + 36
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aR == 0 {
		goto l
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = aR
	aS = K
Q:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 8)))
	br = base.B2i32(v(ak) < v(Q))
	if v(ak) < v(Q) {
		goto R
	}
	x = L
S:
	if v(ak) < v(Q) {
		goto T
	}
	aT = 0
U:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+aT)), 0, 4)))
	if aU != 0 {
		L = aU
		aS = x
		goto Q
	}
	if x == K {
		goto l
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(bT) <= v(Q) {
		aV = x
		goto V
	}
l:
	aV = K
V:
	if aV != K {
		ag = aa
		goto m
	}
	ab = aa
P:
	if Y&1 != 0 {
		goto W
	}
	aW = Fn47014(m, l0+64, D)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = base.B2i32(aW != l0+68)
	if aW != l0+68 {
		goto X
	}
	if o&1 == 0 {
		goto n
	}
X:
	if bt == 0 {
		goto c
	}
	ag = ab
m:
	if ag == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47603(m, d+8, d+44)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+228))
	bF = *I(p.Add(a, v(u(l0))+224))
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bG) < u((bE-bF)>>2) {
		goto Y
	}
	Fn47609(m, l0+224, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
o:
	bK = Fn47624(m, l0, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto s
r:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if ba == 0 {
		goto Z
	}
	T = l0 + 164
aa:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(V), base.Ui32(V+1)))
	if V != bb {
		goto aa
	}
	bc = Fn9368(m, T, 2147483647)
	a = m.M
Z:
	goto b
t:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto ab
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ah
	ao = 1
	*B(p.Add(a, v(u(c))+8)) = b(ao)
	*J(p.Add(a, u(c))) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(ao)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ah
	ap = 40
	base.MemoryFill(m, c+ap, i(0), ap)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bf = 1
	*B(p.Add(a, v(u(c))+80)) = b(bf)
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	X = c
	goto u
w:
	q = as
	goto x
y:
	at = 4
	goto z
C:
	E = az
	goto D
E:
	aA = 4
	goto F
I:
	s = aE
	goto J
K:
	aF = 4
	goto L
k:
	H = l0 + 100
	aM = *I(p.Add(a, v(u(l0))+100))
	if aM == 0 {
		goto p
	}
	l = aM
	aN = H
ac:
	bq = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ad
	}
	t = l
ae:
	if u(l+16) < u(e) {
		goto af
	}
	aO = 0
ag:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l+aO)), 0, 4)))
	if aP != 0 {
		l = aP
		aN = t
		goto ac
	}
	if t == H {
		goto p
	}
	if u(t+16) <= u(e) {
		aQ = t
		goto ah
	}
p:
	aQ = H
ah:
	w = base.B2i32(aQ != H)
	goto f
O:
	if o&1 != 0 {
		w = aI
		goto f
	}
	goto k
ad:
	t = aN
	goto ae
af:
	aO = 4
	goto ag
R:
	x = aS
	goto S
T:
	aT = 4
	goto U
c:
	Fn47611(m, l0, d+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l3)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(ac))+4)) = bw + 1
	Fn47220(m, l0, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	ad = l0 + 156
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if by != 0 {
		goto ai
	}
	bz = Fn9521(m, ad, -1)
	a = m.M
aj:
	goto b
n:
	aX = *I(p.Add(a, v(u(l0))+100))
	if aX == 0 {
		goto c
	}
	aY = l0 + 100
	n = aX
	aZ = aY
ak:
	bu = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto al
	}
	N = n
am:
	if u(n+16) < u(e) {
		goto an
	}
	a0 = 0
ao:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+a0)), 0, 4)))
	if a1 != 0 {
		n = a1
		aZ = N
		goto ak
	}
	if N == aY {
		goto c
	}
	if u(N+16) <= u(e) {
		ag = ab
		goto m
	}
	goto c
W:
	if o&1 != 0 {
		goto c
	}
	goto n
al:
	N = aZ
	goto am
an:
	a0 = 4
	goto ao
ai:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if bA == 0 {
		goto ap
	}
	ae = l0 + 164
aq:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), base.Ui32(af), base.Ui32(af+1)))
	if af != bB {
		goto aq
	}
	bC = Fn9368(m, ae, 2147483647)
	a = m.M
ap:
	goto aj
Y:
	bI = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bI
	Fn47605(m, d+24, d+44)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn47657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var R u
	a := m.M
	var a1, d, a2, a3, al, a4, a5, a6, S, a7, a8, a9, T, V, ba, bb i
	var bc, am, an, f, W, c, bd, ao, be, X, bf, g, y, o, Y, ap i
	var Z, z, aq, A, ar, bg, q, as, at, au, bh, C, D, av, bi, bj i
	var bk, h, e, aw, ax, k, ay, bl, E, az, aA, bm, r, aB, F, aC i
	var G, aD, bn, s, aE, aF, aG, aH, aI, bo, aJ, aK, H, aL, l, aM i
	var bp, t, aN, aO, aP, w, aa, K, aQ, L, aR, bq, x, aS, aT, aU i
	var ab, aV, br, bs, aW, aX, n, aY, bt, N, aZ, a0, bu, ac, bv, bw i
	var ad, bx, by, bz, ae, af, bA, bB, ag, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP i
	var ah, O, ai, bQ, P, aj, bR, Q, ak, bS, bT j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a8, bb, bg, bl, bn, bp, bq, bt, by, bB, bM, bO
	a1 = m.G0
	d = a1 - 48
	m.G0 = d
	a2 = Fn47629(m, d+8, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	if l2 != 0 {
		goto q
	}
	al = l0 + 80
	a4 = Fn47652(m, al, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == l0+84 {
		goto b
	}
	Fn47655(m, al, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	S = l0 + 156
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a7 != 0 {
		goto r
	}
	a8 = Fn9521(m, S, -1)
	a = m.M
b:
	bO = Fn47634(m, d+8)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
s:
	*I(p.Add(a, u(l3))) = bJ
	goto b
a:
	bL = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bM = Fn47634(m, d+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto e
q:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bc == am {
		goto t
	}
	an = am + -4
	*I(p.Add(a, v(u(l0))+228)) = an
	f = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 1))) = b(W)
	*B(p.Add(a, v(u(f))+32)) = b(W)
	*B(p.Add(a, v(u(f))+8)) = b(W)
	*J(p.Add(a, u(f))) = 0
	X = f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = l2
	Fn47035(m, X)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	y = g + 16
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 1))))
	Y = i(*B(p.Add(a, v(u(g))+32)))
	ap = 0
	Z = i(*B(p.Add(a, v(u(g))+8)))
	if Z != 0 {
		C = ap
		goto g
	}
	z = l0 + 52
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aq == 0 {
		goto h
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	A = aq
	ar = z
v:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	bg = base.B2i32(v(ai) < v(O))
	if v(ai) < v(O) {
		goto w
	}
	q = A
x:
	if v(ai) < v(O) {
		goto y
	}
	as = 0
z:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A+as)), 0, 4)))
	if at != 0 {
		A = at
		ar = q
		goto v
	}
	if q == z {
		goto h
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(bQ) <= v(O) {
		au = q
		goto A
	}
h:
	au = z
A:
	if base.B2i32(au != z) == 0 {
		C = ap
		goto g
	}
	Fn47516(m, l0+48, y)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = 1
g:
	D = g + 40
	if Y&1 != 0 {
		h = C
		goto i
	}
	av = l0 + 80
	bi = Fn47652(m, av, D)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == l0+84 {
		h = C
		goto i
	}
	Fn47655(m, av, D)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	h = 1
i:
	e = g + 100
	if o&1 != 0 {
		r = h
		goto d
	}
	aw = *I(p.Add(a, v(u(l0))+116))
	if aw == 0 {
		r = h
		goto d
	}
	ax = l0 + 116
	k = aw
	ay = ax
B:
	bl = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto C
	}
	E = k
D:
	if u(k+16) < u(e) {
		goto E
	}
	az = 0
F:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k+az)), 0, 4)))
	if aA != 0 {
		k = aA
		ay = E
		goto B
	}
	if E == ax {
		r = h
		goto d
	}
	if u(e) < u(E+16) {
		r = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	r = 1
d:
	if Z != 0 {
		goto G
	}
	aB = 0
	F = l0 + 36
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aC == aB {
		goto j
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	G = aC
	aD = F
H:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bn = base.B2i32(v(aj) < v(P))
	if v(aj) < v(P) {
		goto I
	}
	s = G
J:
	if v(aj) < v(P) {
		goto K
	}
	aE = 0
L:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(G+aE)), 0, 4)))
	if aF != 0 {
		G = aF
		aD = s
		goto H
	}
	if s == F {
		goto j
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(bR) <= v(P) {
		aG = s
		goto M
	}
j:
	aG = F
M:
	if base.B2i32(aG != F) == 0 {
		aa = aB
		goto N
	}
G:
	aH = 1
	if Y&aH != 0 {
		goto O
	}
	aI = Fn47031(m, l0+64, D)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aJ = l0 + 68
	aK = base.B2i32(aI != aJ)
	if aI == aJ {
		w = aK
		goto f
	}
	if o&1 == 0 {
		goto k
	}
	w = aK
f:
	if Z != 0 {
		ab = w
		goto P
	}
	aa = w
N:
	K = l0 + 36
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aQ == 0 {
		goto l
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = aQ
	aR = K
Q:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 8)))
	bq = base.B2i32(v(ak) < v(Q))
	if v(ak) < v(Q) {
		goto R
	}
	x = L
S:
	if v(ak) < v(Q) {
		goto T
	}
	aS = 0
U:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(L+aS)), 0, 4)))
	if aT != 0 {
		L = aT
		aR = x
		goto Q
	}
	if x == K {
		goto l
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(bS) <= v(Q) {
		aU = x
		goto V
	}
l:
	aU = K
V:
	if aU != K {
		ag = aa
		goto m
	}
	ab = aa
P:
	if Y&1 != 0 {
		goto W
	}
	aV = Fn47031(m, l0+64, D)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = base.B2i32(aV != l0+68)
	if aV != l0+68 {
		goto X
	}
	if o&1 == 0 {
		goto n
	}
X:
	if bs == 0 {
		goto c
	}
	ag = ab
m:
	if ag == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47630(m, d+8, d+44)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+228))
	bE = *I(p.Add(a, v(u(l0))+224))
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bF) < u((bD-bE)>>2) {
		goto Y
	}
	Fn47636(m, l0+224, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	bJ = Fn47651(m, l0, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto s
r:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if a9 == 0 {
		goto Z
	}
	T = l0 + 164
aa:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(V), base.Ui32(V+1)))
	if V != ba {
		goto aa
	}
	bb = Fn9368(m, T, 2147483647)
	a = m.M
Z:
	goto b
t:
	c = Fn9013(m, 104, 9685386)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if c == 0 {
		goto ab
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ah
	ao = 1
	*B(p.Add(a, v(u(c))+8)) = b(ao)
	*J(p.Add(a, u(c))) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(ao)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ah
	base.MemoryFill(m, c+40, i(0), i(56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027920
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11026808
	be = 1
	*B(p.Add(a, v(u(c))+96)) = b(be)
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	X = c
	goto u
w:
	q = ar
	goto x
y:
	as = 4
	goto z
C:
	E = ay
	goto D
E:
	az = 4
	goto F
I:
	s = aD
	goto J
K:
	aE = 4
	goto L
k:
	H = l0 + 100
	aL = *I(p.Add(a, v(u(l0))+100))
	if aL == 0 {
		goto p
	}
	l = aL
	aM = H
ac:
	bp = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ad
	}
	t = l
ae:
	if u(l+16) < u(e) {
		goto af
	}
	aN = 0
ag:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l+aN)), 0, 4)))
	if aO != 0 {
		l = aO
		aM = t
		goto ac
	}
	if t == H {
		goto p
	}
	if u(t+16) <= u(e) {
		aP = t
		goto ah
	}
p:
	aP = H
ah:
	w = base.B2i32(aP != H)
	goto f
O:
	if o&1 != 0 {
		w = aH
		goto f
	}
	goto k
ad:
	t = aM
	goto ae
af:
	aN = 4
	goto ag
R:
	x = aR
	goto S
T:
	aS = 4
	goto U
c:
	Fn47638(m, l0, d+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l3)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(ac))+4)) = bv + 1
	Fn47244(m, l0, ac)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	ad = l0 + 156
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bx != 0 {
		goto ai
	}
	by = Fn9521(m, ad, -1)
	a = m.M
aj:
	goto b
n:
	aW = *I(p.Add(a, v(u(l0))+100))
	if aW == 0 {
		goto c
	}
	aX = l0 + 100
	n = aW
	aY = aX
ak:
	bt = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto al
	}
	N = n
am:
	if u(n+16) < u(e) {
		goto an
	}
	aZ = 0
ao:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n+aZ)), 0, 4)))
	if a0 != 0 {
		n = a0
		aY = N
		goto ak
	}
	if N == aX {
		goto c
	}
	if u(N+16) <= u(e) {
		ag = ab
		goto m
	}
	goto c
W:
	if o&1 != 0 {
		goto c
	}
	goto n
al:
	N = aY
	goto am
an:
	aZ = 4
	goto ao
ai:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if bz == 0 {
		goto ap
	}
	ae = l0 + 164
aq:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), base.Ui32(af), base.Ui32(af+1)))
	if af != bA {
		goto aq
	}
	bB = Fn9368(m, ae, 2147483647)
	a = m.M
ap:
	goto aj
Y:
	bH = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bH
	Fn47632(m, d+24, d+44)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn47684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var R u
	a := m.M
	var a2, d, a3, a4, al, a5, a6, a7, S, a8, a9, ba, T, V, bb, bc i
	var bd, am, an, f, W, c, be, ao, ap, bf, X, bg, g, y, o, Y i
	var aq, Z, z, ar, A, as, bh, q, at, au, av, bi, C, D, aw, bj i
	var bk, bl, h, e, ax, ay, k, az, bm, E, aA, aB, bn, r, aC, F i
	var aD, G, aE, bo, s, aF, aG, aH, aI, aJ, bp, aK, aL, H, aM, l i
	var aN, bq, t, aO, aP, aQ, w, aa, K, aR, L, aS, br, x, aT, aU i
	var aV, ab, aW, bs, bt, aX, aY, n, aZ, bu, N, a0, a1, bv, ac, bw i
	var bx, ad, by, bz, bA, ae, af, bB, bC, ag, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ i
	var ah, O, ai, bR, P, aj, bS, Q, ak, bT, bU j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a9, bc, bh, bm, bo, bq, br, bu, bz, bC, bN, bP
	a2 = m.G0
	d = a2 - 48
	m.G0 = d
	a3 = Fn47659(m, d+8, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	if l2 != 0 {
		goto q
	}
	al = l0 + 80
	a5 = Fn47513(m, al, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == l0+84 {
		goto b
	}
	Fn47517(m, al, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = l0 + 156
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a8 != 0 {
		goto r
	}
	a9 = Fn9521(m, S, -1)
	a = m.M
b:
	bP = Fn47664(m, d+8)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
s:
	*I(p.Add(a, u(l3))) = bK
	goto b
a:
	bM = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bN = Fn47664(m, d+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto e
	}
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto e
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bd == am {
		goto t
	}
	an = am + -4
	*I(p.Add(a, v(u(l0))+228)) = an
	f = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(W)
	*B(p.Add(a, v(u(f))+32)) = b(W)
	*B(p.Add(a, v(u(f))+8)) = b(W)
	*J(p.Add(a, u(f))) = 0
	X = f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = l2
	Fn46910(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	y = g + 16
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 1))))
	Y = i(*B(p.Add(a, v(u(g))+32)))
	aq = 0
	Z = i(*B(p.Add(a, v(u(g))+8)))
	if Z != 0 {
		C = aq
		goto g
	}
	z = l0 + 52
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if ar == 0 {
		goto h
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	A = ar
	as = z
v:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	bh = base.B2i32(v(ai) < v(O))
	if v(ai) < v(O) {
		goto w
	}
	q = A
x:
	if v(ai) < v(O) {
		goto y
	}
	at = 0
z:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A+at)), 0, 4)))
	if au != 0 {
		A = au
		as = q
		goto v
	}
	if q == z {
		goto h
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(bR) <= v(O) {
		av = q
		goto A
	}
h:
	av = z
A:
	if base.B2i32(av != z) == 0 {
		C = aq
		goto g
	}
	Fn47516(m, l0+48, y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	C = 1
g:
	D = g + 40
	if Y&1 != 0 {
		h = C
		goto i
	}
	aw = l0 + 80
	bj = Fn47513(m, aw, D)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == l0+84 {
		h = C
		goto i
	}
	Fn47517(m, aw, D)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	h = 1
i:
	e = g + 84
	if o&1 != 0 {
		r = h
		goto d
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	if ax == 0 {
		r = h
		goto d
	}
	ay = l0 + 116
	k = ax
	az = ay
B:
	bm = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto C
	}
	E = k
D:
	if u(k+16) < u(e) {
		goto E
	}
	aA = 0
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k+aA)), 0, 4)))
	if aB != 0 {
		k = aB
		az = E
		goto B
	}
	if E == ay {
		r = h
		goto d
	}
	if u(e) < u(E+16) {
		r = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = 1
d:
	if Z != 0 {
		goto G
	}
	aC = 0
	F = l0 + 36
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aD == aC {
		goto j
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	G = aD
	aE = F
H:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	bo = base.B2i32(v(aj) < v(P))
	if v(aj) < v(P) {
		goto I
	}
	s = G
J:
	if v(aj) < v(P) {
		goto K
	}
	aF = 0
L:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G+aF)), 0, 4)))
	if aG != 0 {
		G = aG
		aE = s
		goto H
	}
	if s == F {
		goto j
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if v(bS) <= v(P) {
		aH = s
		goto M
	}
j:
	aH = F
M:
	if base.B2i32(aH != F) == 0 {
		aa = aC
		goto N
	}
G:
	aI = 1
	if Y&aI != 0 {
		goto O
	}
	aJ = Fn46876(m, l0+64, D)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aK = l0 + 68
	aL = base.B2i32(aJ != aK)
	if aJ == aK {
		w = aL
		goto f
	}
	if o&1 == 0 {
		goto k
	}
	w = aL
f:
	if Z != 0 {
		ab = w
		goto P
	}
	aa = w
N:
	K = l0 + 36
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aR == 0 {
		goto l
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = aR
	aS = K
Q:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 8)))
	br = base.B2i32(v(ak) < v(Q))
	if v(ak) < v(Q) {
		goto R
	}
	x = L
S:
	if v(ak) < v(Q) {
		goto T
	}
	aT = 0
U:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+aT)), 0, 4)))
	if aU != 0 {
		L = aU
		aS = x
		goto Q
	}
	if x == K {
		goto l
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(bT) <= v(Q) {
		aV = x
		goto V
	}
l:
	aV = K
V:
	if aV != K {
		ag = aa
		goto m
	}
	ab = aa
P:
	if Y&1 != 0 {
		goto W
	}
	aW = Fn46876(m, l0+64, D)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = base.B2i32(aW != l0+68)
	if aW != l0+68 {
		goto X
	}
	if o&1 == 0 {
		goto n
	}
X:
	if bt == 0 {
		goto c
	}
	ag = ab
m:
	if ag == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47660(m, d+8, d+44)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+228))
	bF = *I(p.Add(a, v(u(l0))+224))
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bG) < u((bE-bF)>>2) {
		goto Y
	}
	Fn47666(m, l0+224, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
o:
	bK = Fn47681(m, l0, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto s
r:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if ba == 0 {
		goto Z
	}
	T = l0 + 164
aa:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), base.Ui32(V), base.Ui32(V+1)))
	if V != bb {
		goto aa
	}
	bc = Fn9368(m, T, 2147483647)
	a = m.M
Z:
	goto b
t:
	c = Fn9013(m, 88, 9685386)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto ab
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ah
	ao = 1
	*B(p.Add(a, v(u(c))+8)) = b(ao)
	*J(p.Add(a, u(c))) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(ao)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ah
	ap = 40
	base.MemoryFill(m, c+ap, i(0), ap)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	bf = 1
	*B(p.Add(a, v(u(c))+80)) = b(bf)
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	X = c
	goto u
w:
	q = as
	goto x
y:
	at = 4
	goto z
C:
	E = az
	goto D
E:
	aA = 4
	goto F
I:
	s = aE
	goto J
K:
	aF = 4
	goto L
k:
	H = l0 + 100
	aM = *I(p.Add(a, v(u(l0))+100))
	if aM == 0 {
		goto p
	}
	l = aM
	aN = H
ac:
	bq = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ad
	}
	t = l
ae:
	if u(l+16) < u(e) {
		goto af
	}
	aO = 0
ag:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l+aO)), 0, 4)))
	if aP != 0 {
		l = aP
		aN = t
		goto ac
	}
	if t == H {
		goto p
	}
	if u(t+16) <= u(e) {
		aQ = t
		goto ah
	}
p:
	aQ = H
ah:
	w = base.B2i32(aQ != H)
	goto f
O:
	if o&1 != 0 {
		w = aI
		goto f
	}
	goto k
ad:
	t = aN
	goto ae
af:
	aO = 4
	goto ag
R:
	x = aS
	goto S
T:
	aT = 4
	goto U
c:
	Fn47668(m, l0, d+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l3)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(ac))+4)) = bw + 1
	Fn47256(m, l0, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	ad = l0 + 156
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if by != 0 {
		goto ai
	}
	bz = Fn9521(m, ad, -1)
	a = m.M
aj:
	goto b
n:
	aX = *I(p.Add(a, v(u(l0))+100))
	if aX == 0 {
		goto c
	}
	aY = l0 + 100
	n = aX
	aZ = aY
ak:
	bu = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto al
	}
	N = n
am:
	if u(n+16) < u(e) {
		goto an
	}
	a0 = 0
ao:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+a0)), 0, 4)))
	if a1 != 0 {
		n = a1
		aZ = N
		goto ak
	}
	if N == aY {
		goto c
	}
	if u(N+16) <= u(e) {
		ag = ab
		goto m
	}
	goto c
W:
	if o&1 != 0 {
		goto c
	}
	goto n
al:
	N = aZ
	goto am
an:
	a0 = 4
	goto ao
ai:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if bA == 0 {
		goto ap
	}
	ae = l0 + 164
aq:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), base.Ui32(af), base.Ui32(af+1)))
	if af != bB {
		goto aq
	}
	bC = Fn9368(m, ae, 2147483647)
	a = m.M
ap:
	goto aj
Y:
	bI = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bI
	Fn47662(m, d+24, d+44)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn47736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var ag u
	a := m.M
	var by, d, bz, bA, D, aE, E, aF, bB, r, aG, aH, aI, bC, ah, bD i
	var bE, bF, ai, aj, bG, bH, bI, aJ, aK, f, ak, c, bJ, al, aL, am i
	var bK, g, F, s, an, aM, ao, G, aN, H, aO, bL, t, aP, aQ, aR i
	var bM, K, L, aS, bN, bO, bP, h, e, aT, aU, k, aV, bQ, N, aW i
	var aX, bR, w, aY, O, aZ, P, a0, bS, x, a1, a2, a3, a4, a5, bT i
	var a6, a7, Q, a8, l, a9, bU, y, ba, bb, bc, z, ap, R, bd, S i
	var be, bV, A, bf, bg, bh, aq, bi, bW, bX, bj, bk, n, bl, bY, T i
	var bm, bn, bZ, ar, b0, b1, as, b2, b3, b4, at, au, b5, b6, av, b7 i
	var b8, b9, ca, cb, cc, cd, bo, bp, bq, V, ce, C, br, bs, aw, o i
	var bt, W, X, Y, Z, cf, ax, bu, cg, bv, bw, ay, aa, bx, ch, ci i
	var cj, ck, cl i
	var ab, az, cm, q, ac, aA, cn, ad, aB, co, ae, aC, cp, af, aD, cq j
	var cr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bL, bQ, bS, bU, bV, bY, b3, b6, ce, ci, ck
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47710(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	D = l0 + 52
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aE == 0 {
		goto h
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	E = aE
	aF = D
u:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	bB = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto v
	}
	r = E
w:
	if v(az) < v(ab) {
		goto x
	}
	aG = 0
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E+aG)), 0, 4)))
	if aH != 0 {
		E = aH
		aF = r
		goto u
	}
	if r == D {
		goto h
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if v(cm) <= v(ab) {
		aI = r
		goto z
	}
h:
	aI = D
z:
	if base.B2i32(aI != D) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ah = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ah, -1)
	a = m.M
b:
	ck = Fn47715(m, d+8)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ci = Fn47715(m, d+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aJ {
		goto C
	}
	aK = aJ + -4
	*I(p.Add(a, v(u(l0))+228)) = aK
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))) = b(ak)
	*B(p.Add(a, v(u(f))+32)) = b(ak)
	*B(p.Add(a, v(u(f))+8)) = b(ak)
	*J(p.Add(a, u(f))) = 0
	am = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = l2
	Fn46986(m, am)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	F = g + 16
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	an = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	ao = i(*B(p.Add(a, v(u(g))+8)))
	if ao != 0 {
		K = aM
		goto i
	}
	G = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	H = aN
	aO = G
E:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	bL = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto F
	}
	t = H
G:
	if v(aA) < v(ac) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H+aP)), 0, 4)))
	if aQ != 0 {
		H = aQ
		aO = t
		goto E
	}
	if t == G {
		goto j
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(cn) <= v(ac) {
		aR = t
		goto J
	}
j:
	aR = G
J:
	if base.B2i32(aR != G) == 0 {
		K = aM
		goto i
	}
	Fn47516(m, l0+48, F)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	K = 1
i:
	L = g + 36
	if an&1 != 0 {
		h = K
		goto k
	}
	aS = l0 + 80
	bN = Fn47546(m, aS, L)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == l0+84 {
		h = K
		goto k
	}
	Fn47547(m, aS, L)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = 1
k:
	e = g + 64
	if s&1 != 0 {
		w = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		w = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bQ = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	N = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = N
		goto K
	}
	if N == aU {
		w = h
		goto d
	}
	if u(e) < u(N+16) {
		w = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	w = 1
d:
	if ao != 0 {
		goto P
	}
	aY = 0
	O = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	P = aZ
	a0 = O
Q:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 8)))
	bS = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto R
	}
	x = P
S:
	if v(aB) < v(ad) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P+a1)), 0, 4)))
	if a2 != 0 {
		P = a2
		a0 = x
		goto Q
	}
	if x == O {
		goto l
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(co) <= v(ad) {
		a3 = x
		goto V
	}
l:
	a3 = O
V:
	if base.B2i32(a3 != O) == 0 {
		ap = aY
		goto W
	}
P:
	a4 = 1
	if an&a4 != 0 {
		goto X
	}
	a5 = Fn46970(m, l0+64, L)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		z = a7
		goto f
	}
	if s&1 == 0 {
		goto m
	}
	z = a7
f:
	if ao != 0 {
		aq = z
		goto Y
	}
	ap = z
W:
	R = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	S = bd
	be = R
Z:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	bV = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aa
	}
	A = S
ab:
	if v(aC) < v(ae) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S+bf)), 0, 4)))
	if bg != 0 {
		S = bg
		be = A
		goto Z
	}
	if A == R {
		goto n
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(cp) <= v(ae) {
		bh = A
		goto ae
	}
n:
	bh = R
ae:
	if bh != R {
		av = ap
		goto o
	}
	aq = ap
Y:
	if an&1 != 0 {
		goto af
	}
	bi = Fn46970(m, l0+64, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if s&1 == 0 {
		goto p
	}
ag:
	if bX == 0 {
		goto c
	}
	av = aq
o:
	if av == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47711(m, d+8, d+44)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+228))
	b9 = *I(p.Add(a, v(u(l0))+224))
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(ca) < u((b8-b9)>>2) {
		goto ah
	}
	Fn47717(m, l0+224, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	r = aF
	goto w
x:
	aG = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ai = l0 + 164
am:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(aj), base.Ui32(aj+1)))
	if aj != bG {
		goto am
	}
	bH = Fn9368(m, ai, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 72, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	al = 1
	*B(p.Add(a, v(u(c))+8)) = b(al)
	*J(p.Add(a, u(c))) = q
	*B(p.Add(a, v(u(c))+32)) = b(al)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(al)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aL
	*J(p.Add(a, v(u(c))+44)) = q
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	am = c
	goto D
F:
	t = aO
	goto G
H:
	aP = 4
	goto I
L:
	N = aV
	goto M
N:
	aW = 4
	goto O
R:
	x = a0
	goto S
T:
	a1 = 4
	goto U
m:
	Q = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = Q
ao:
	bU = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	y = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = y
		goto ao
	}
	if y == Q {
		goto q
	}
	if u(y+16) <= u(e) {
		bc = y
		goto at
	}
q:
	bc = Q
at:
	z = base.B2i32(bc != Q)
	goto f
X:
	if s&1 != 0 {
		z = a4
		goto f
	}
	goto m
ap:
	y = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	A = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47719(m, l0, d+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l3)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	*I(p.Add(a, v(u(ar))+4)) = b0 + 1
	Fn47280(m, l0, ar)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	as = l0 + 156
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if b2 != 0 {
		goto au
	}
	b3 = Fn9521(m, as, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bY = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	T = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = T
		goto aw
	}
	if T == bk {
		goto c
	}
	if u(T+16) <= u(e) {
		av = aq
		goto o
	}
	goto c
af:
	if s&1 != 0 {
		goto c
	}
	goto p
ax:
	T = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	if b4 == 0 {
		goto aB
	}
	at = l0 + 164
aC:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, at, i(0), 4))), base.Ui32(au), base.Ui32(au+1)))
	if au != b5 {
		goto aC
	}
	b6 = Fn9368(m, at, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cc = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cc
	Fn47713(m, d+24, d+44)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	V = bo
aD:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 8)))
	ce = base.B2i32(v(aD) < v(af))
	if v(aD) < v(af) {
		goto aE
	}
	C = V
aF:
	if v(aD) < v(af) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(V+br)), 0, 4)))
	if bs != 0 {
		bq = C
		V = bs
		goto aD
	}
	aw = 0
	if C == bp {
		aa = aw
		goto g
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if v(af) < v(cq) {
		aa = aw
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if o == 0 {
		aa = aw
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		ay = bt
		goto r
	}
	W = *I(p.Add(a, v(u(l0))+208))
	X = *I(p.Add(a, v(u(l0))+212))
	if W == X {
		goto s
	}
	Y = 0
aI:
	Z = W + Y
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if cf != o {
		goto aJ
	}
	ax = X - W - Y + -4
	bu = Z + 4
	if bu != X {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Z + ax
	ay = bv
r:
	*I(p.Add(a, v(u(o))+4)) = ay + 1
	aa = o
g:
	bx = aa
	goto ak
aE:
	C = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	ay = 0
	goto r
aJ:
	bw = Y + 4
	if W+bw != X {
		Y = bw
		goto aI
	}
	goto s
aK:
	if ax == 0 {
		goto aM
	}
	base.MemoryCopy(m, Z, bu, ax)
aM:
	cg = *I(p.Add(a, v(u(o))+4))
	bv = cg
	goto aL
}
func Fn47738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var S u
	a := m.M
	var a2, d, a3, a4, am, a5, a6, a7, T, a8, a9, ba, V, W, bb, bc i
	var bd, an, ao, f, X, c, be, Y, ap, Z, bf, g, z, q, aa, aq i
	var ab, A, ar, C, as, bg, r, at, au, av, bh, D, E, aw, bi, bj i
	var bk, h, e, ax, ay, k, az, bl, F, aA, aB, bm, s, aC, G, aD i
	var H, aE, bn, t, aF, aG, aH, aI, aJ, bo, aK, aL, K, aM, l, aN i
	var bp, w, aO, aP, aQ, x, ac, L, aR, N, aS, bq, y, aT, aU, aV i
	var ad, aW, br, bs, aX, aY, n, aZ, bt, O, a0, a1, bu, ae, bv, bw i
	var af, bx, by, bz, ag, ah, bA, bB, ai, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP i
	var o, P, aj, bQ, Q, ak, bR, R, al, bS, bT j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a9, bc, bg, bl, bn, bp, bq, bt, by, bB, bM, bO
	a2 = m.G0
	d = a2 - 48
	m.G0 = d
	a3 = Fn47710(m, d+8, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	if l2 != 0 {
		goto q
	}
	am = l0 + 80
	a5 = Fn47546(m, am, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == l0+84 {
		goto b
	}
	Fn47547(m, am, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	T = l0 + 156
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if a8 != 0 {
		goto r
	}
	a9 = Fn9521(m, T, -1)
	a = m.M
b:
	bO = Fn47715(m, d+8)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
s:
	*I(p.Add(a, u(l3))) = bJ
	goto b
a:
	bL = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bM = Fn47715(m, d+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto e
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bd == an {
		goto t
	}
	ao = an + -4
	*I(p.Add(a, v(u(l0))+228)) = ao
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))) = b(X)
	*B(p.Add(a, v(u(f))+32)) = b(X)
	*B(p.Add(a, v(u(f))+8)) = b(X)
	*J(p.Add(a, u(f))) = 0
	Z = f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = l2
	Fn46986(m, Z)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	z = g + 16
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	aa = i(*B(p.Add(a, v(u(g))+32)))
	aq = 0
	ab = i(*B(p.Add(a, v(u(g))+8)))
	if ab != 0 {
		D = aq
		goto g
	}
	A = l0 + 52
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if ar == 0 {
		goto h
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	C = ar
	as = A
v:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	bg = base.B2i32(v(aj) < v(P))
	if v(aj) < v(P) {
		goto w
	}
	r = C
x:
	if v(aj) < v(P) {
		goto y
	}
	at = 0
z:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(C+at)), 0, 4)))
	if au != 0 {
		C = au
		as = r
		goto v
	}
	if r == A {
		goto h
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if v(bQ) <= v(P) {
		av = r
		goto A
	}
h:
	av = A
A:
	if base.B2i32(av != A) == 0 {
		D = aq
		goto g
	}
	Fn47516(m, l0+48, z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = 1
g:
	E = g + 36
	if aa&1 != 0 {
		h = D
		goto i
	}
	aw = l0 + 80
	bi = Fn47546(m, aw, E)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == l0+84 {
		h = D
		goto i
	}
	Fn47547(m, aw, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	h = 1
i:
	e = g + 64
	if q&1 != 0 {
		s = h
		goto d
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	if ax == 0 {
		s = h
		goto d
	}
	ay = l0 + 116
	k = ax
	az = ay
B:
	bl = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto C
	}
	F = k
D:
	if u(k+16) < u(e) {
		goto E
	}
	aA = 0
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k+aA)), 0, 4)))
	if aB != 0 {
		k = aB
		az = F
		goto B
	}
	if F == ay {
		s = h
		goto d
	}
	if u(e) < u(F+16) {
		s = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = 1
d:
	if ab != 0 {
		goto G
	}
	aC = 0
	G = l0 + 36
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aD == aC {
		goto j
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	H = aD
	aE = G
H:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	bn = base.B2i32(v(ak) < v(Q))
	if v(ak) < v(Q) {
		goto I
	}
	t = H
J:
	if v(ak) < v(Q) {
		goto K
	}
	aF = 0
L:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H+aF)), 0, 4)))
	if aG != 0 {
		H = aG
		aE = t
		goto H
	}
	if t == G {
		goto j
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(bR) <= v(Q) {
		aH = t
		goto M
	}
j:
	aH = G
M:
	if base.B2i32(aH != G) == 0 {
		ac = aC
		goto N
	}
G:
	aI = 1
	if aa&aI != 0 {
		goto O
	}
	aJ = Fn46970(m, l0+64, E)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aK = l0 + 68
	aL = base.B2i32(aJ != aK)
	if aJ == aK {
		x = aL
		goto f
	}
	if q&1 == 0 {
		goto k
	}
	x = aL
f:
	if ab != 0 {
		ad = x
		goto P
	}
	ac = x
N:
	L = l0 + 36
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aR == 0 {
		goto l
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	N = aR
	aS = L
Q:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 8)))
	bq = base.B2i32(v(al) < v(R))
	if v(al) < v(R) {
		goto R
	}
	y = N
S:
	if v(al) < v(R) {
		goto T
	}
	aT = 0
U:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N+aT)), 0, 4)))
	if aU != 0 {
		N = aU
		aS = y
		goto Q
	}
	if y == L {
		goto l
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	if v(bS) <= v(R) {
		aV = y
		goto V
	}
l:
	aV = L
V:
	if aV != L {
		ai = ac
		goto m
	}
	ad = ac
P:
	if aa&1 != 0 {
		goto W
	}
	aW = Fn46970(m, l0+64, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = base.B2i32(aW != l0+68)
	if aW != l0+68 {
		goto X
	}
	if q&1 == 0 {
		goto n
	}
X:
	if bs == 0 {
		goto c
	}
	ai = ad
m:
	if ai == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47711(m, d+8, d+44)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+228))
	bE = *I(p.Add(a, v(u(l0))+224))
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bF) < u((bD-bE)>>2) {
		goto Y
	}
	Fn47717(m, l0+224, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	bJ = Fn47734(m, l0, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto s
r:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if ba == 0 {
		goto Z
	}
	V = l0 + 164
aa:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(W), base.Ui32(W+1)))
	if W != bb {
		goto aa
	}
	bc = Fn9368(m, V, 2147483647)
	a = m.M
Z:
	goto b
t:
	c = Fn9013(m, 72, 9685386)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto ab
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	Y = 1
	*B(p.Add(a, v(u(c))+8)) = b(Y)
	*J(p.Add(a, u(c))) = o
	*B(p.Add(a, v(u(c))+32)) = b(Y)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(Y)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = o
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = ap
	*J(p.Add(a, v(u(c))+44)) = o
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	Z = c
	goto u
w:
	r = as
	goto x
y:
	at = 4
	goto z
C:
	F = az
	goto D
E:
	aA = 4
	goto F
I:
	t = aE
	goto J
K:
	aF = 4
	goto L
k:
	K = l0 + 100
	aM = *I(p.Add(a, v(u(l0))+100))
	if aM == 0 {
		goto p
	}
	l = aM
	aN = K
ac:
	bp = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ad
	}
	w = l
ae:
	if u(l+16) < u(e) {
		goto af
	}
	aO = 0
ag:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l+aO)), 0, 4)))
	if aP != 0 {
		l = aP
		aN = w
		goto ac
	}
	if w == K {
		goto p
	}
	if u(w+16) <= u(e) {
		aQ = w
		goto ah
	}
p:
	aQ = K
ah:
	x = base.B2i32(aQ != K)
	goto f
O:
	if q&1 != 0 {
		x = aI
		goto f
	}
	goto k
ad:
	w = aN
	goto ae
af:
	aO = 4
	goto ag
R:
	y = aS
	goto S
T:
	aT = 4
	goto U
c:
	Fn47719(m, l0, d+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l3)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	*I(p.Add(a, v(u(ae))+4)) = bv + 1
	Fn47280(m, l0, ae)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	af = l0 + 156
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bx != 0 {
		goto ai
	}
	by = Fn9521(m, af, -1)
	a = m.M
aj:
	goto b
n:
	aX = *I(p.Add(a, v(u(l0))+100))
	if aX == 0 {
		goto c
	}
	aY = l0 + 100
	n = aX
	aZ = aY
ak:
	bt = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto al
	}
	O = n
am:
	if u(n+16) < u(e) {
		goto an
	}
	a0 = 0
ao:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+a0)), 0, 4)))
	if a1 != 0 {
		n = a1
		aZ = O
		goto ak
	}
	if O == aY {
		goto c
	}
	if u(O+16) <= u(e) {
		ai = ad
		goto m
	}
	goto c
W:
	if q&1 != 0 {
		goto c
	}
	goto n
al:
	O = aZ
	goto am
an:
	a0 = 4
	goto ao
ai:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	if bz == 0 {
		goto ap
	}
	ag = l0 + 164
aq:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4))), base.Ui32(ah), base.Ui32(ah+1)))
	if ah != bA {
		goto aq
	}
	bB = Fn9368(m, ag, 2147483647)
	a = m.M
ap:
	goto aj
Y:
	bH = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bH
	Fn47713(m, d+24, d+44)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn47763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var ag u
	a := m.M
	var by, d, bz, bA, D, aE, E, aF, bB, r, aG, aH, aI, bC, ah, bD i
	var bE, bF, ai, aj, bG, bH, bI, aJ, aK, f, ak, c, bJ, al, aL, am i
	var bK, g, F, s, an, aM, ao, G, aN, H, aO, bL, t, aP, aQ, aR i
	var bM, K, L, aS, bN, bO, bP, h, e, aT, aU, k, aV, bQ, N, aW i
	var aX, bR, w, aY, O, aZ, P, a0, bS, x, a1, a2, a3, a4, a5, bT i
	var a6, a7, Q, a8, l, a9, bU, y, ba, bb, bc, z, ap, R, bd, S i
	var be, bV, A, bf, bg, bh, aq, bi, bW, bX, bj, bk, n, bl, bY, T i
	var bm, bn, bZ, ar, b0, b1, as, b2, b3, b4, at, au, b5, b6, av, b7 i
	var b8, b9, ca, cb, cc, cd, bo, bp, bq, V, ce, C, br, bs, aw, o i
	var bt, W, X, Y, Z, cf, ax, bu, cg, bv, bw, ay, aa, bx, ch, ci i
	var cj, ck, cl i
	var ab, az, cm, q, ac, aA, cn, ad, aB, co, ae, aC, cp, af, aD, cq j
	var cr j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bB, bE, bH, bL, bQ, bS, bU, bV, bY, b3, b6, ce, ci, ck
	by = m.G0
	d = by - 48
	m.G0 = d
	bz = Fn47740(m, d+8, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if l2 != 0 {
		goto t
	}
	D = l0 + 52
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aE == 0 {
		goto h
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	E = aE
	aF = D
u:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	bB = base.B2i32(v(az) < v(ab))
	if v(az) < v(ab) {
		goto v
	}
	r = E
w:
	if v(az) < v(ab) {
		goto x
	}
	aG = 0
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E+aG)), 0, 4)))
	if aH != 0 {
		E = aH
		aF = r
		goto u
	}
	if r == D {
		goto h
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if v(cm) <= v(ab) {
		aI = r
		goto z
	}
h:
	aI = D
z:
	if base.B2i32(aI != D) == 0 {
		goto b
	}
	Fn47516(m, l0+48, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ah = l0 + 156
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bD != 0 {
		goto A
	}
	bE = Fn9521(m, ah, -1)
	a = m.M
b:
	ck = Fn47745(m, d+8)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
B:
	*I(p.Add(a, u(l3))) = bx
	goto b
a:
	ch = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ci = Fn47745(m, d+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto e
t:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bI == aJ {
		goto C
	}
	aK = aJ + -4
	*I(p.Add(a, v(u(l0))+228)) = aK
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))) = b(ak)
	*B(p.Add(a, v(u(f))+32)) = b(ak)
	*B(p.Add(a, v(u(f))+8)) = b(ak)
	*J(p.Add(a, u(f))) = 0
	am = f
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = l2
	Fn47066(m, am)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	F = g + 16
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	an = i(*B(p.Add(a, v(u(g))+32)))
	aM = 0
	ao = i(*B(p.Add(a, v(u(g))+8)))
	if ao != 0 {
		K = aM
		goto i
	}
	G = l0 + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if aN == 0 {
		goto j
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	H = aN
	aO = G
E:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	bL = base.B2i32(v(aA) < v(ac))
	if v(aA) < v(ac) {
		goto F
	}
	t = H
G:
	if v(aA) < v(ac) {
		goto H
	}
	aP = 0
I:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H+aP)), 0, 4)))
	if aQ != 0 {
		H = aQ
		aO = t
		goto E
	}
	if t == G {
		goto j
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(cn) <= v(ac) {
		aR = t
		goto J
	}
j:
	aR = G
J:
	if base.B2i32(aR != G) == 0 {
		K = aM
		goto i
	}
	Fn47516(m, l0+48, F)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	K = 1
i:
	L = g + 36
	if an&1 != 0 {
		h = K
		goto k
	}
	aS = l0 + 80
	bN = Fn47546(m, aS, L)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == l0+84 {
		h = K
		goto k
	}
	Fn47547(m, aS, L)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = 1
k:
	e = g + 64
	if s&1 != 0 {
		w = h
		goto d
	}
	aT = *I(p.Add(a, v(u(l0))+116))
	if aT == 0 {
		w = h
		goto d
	}
	aU = l0 + 116
	k = aT
	aV = aU
K:
	bQ = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto L
	}
	N = k
M:
	if u(k+16) < u(e) {
		goto N
	}
	aW = 0
O:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+aW)), 0, 4)))
	if aX != 0 {
		k = aX
		aV = N
		goto K
	}
	if N == aU {
		w = h
		goto d
	}
	if u(e) < u(N+16) {
		w = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	w = 1
d:
	if ao != 0 {
		goto P
	}
	aY = 0
	O = l0 + 36
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aZ == aY {
		goto l
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	P = aZ
	a0 = O
Q:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 8)))
	bS = base.B2i32(v(aB) < v(ad))
	if v(aB) < v(ad) {
		goto R
	}
	x = P
S:
	if v(aB) < v(ad) {
		goto T
	}
	a1 = 0
U:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P+a1)), 0, 4)))
	if a2 != 0 {
		P = a2
		a0 = x
		goto Q
	}
	if x == O {
		goto l
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	if v(co) <= v(ad) {
		a3 = x
		goto V
	}
l:
	a3 = O
V:
	if base.B2i32(a3 != O) == 0 {
		ap = aY
		goto W
	}
P:
	a4 = 1
	if an&a4 != 0 {
		goto X
	}
	a5 = Fn47057(m, l0+64, L)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a6 = l0 + 68
	a7 = base.B2i32(a5 != a6)
	if a5 == a6 {
		z = a7
		goto f
	}
	if s&1 == 0 {
		goto m
	}
	z = a7
f:
	if ao != 0 {
		aq = z
		goto Y
	}
	ap = z
W:
	R = l0 + 36
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if bd == 0 {
		goto n
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	S = bd
	be = R
Z:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	bV = base.B2i32(v(aC) < v(ae))
	if v(aC) < v(ae) {
		goto aa
	}
	A = S
ab:
	if v(aC) < v(ae) {
		goto ac
	}
	bf = 0
ad:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S+bf)), 0, 4)))
	if bg != 0 {
		S = bg
		be = A
		goto Z
	}
	if A == R {
		goto n
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if v(cp) <= v(ae) {
		bh = A
		goto ae
	}
n:
	bh = R
ae:
	if bh != R {
		av = ap
		goto o
	}
	aq = ap
Y:
	if an&1 != 0 {
		goto af
	}
	bi = Fn47057(m, l0+64, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = base.B2i32(bi != l0+68)
	if bi != l0+68 {
		goto ag
	}
	if s&1 == 0 {
		goto p
	}
ag:
	if bX == 0 {
		goto c
	}
	av = aq
o:
	if av == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47741(m, d+8, d+44)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+228))
	b9 = *I(p.Add(a, v(u(l0))+224))
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(ca) < u((b8-b9)>>2) {
		goto ah
	}
	Fn47747(m, l0+224, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ai:
	bo = *I(p.Add(a, v(u(l0))+36))
	if bo != 0 {
		goto aj
	}
	bx = 0
ak:
	goto B
v:
	r = aF
	goto w
x:
	aG = 4
	goto y
A:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	if bF == 0 {
		goto al
	}
	ai = l0 + 164
am:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4))), base.Ui32(aj), base.Ui32(aj+1)))
	if aj != bG {
		goto am
	}
	bH = Fn9368(m, ai, 2147483647)
	a = m.M
al:
	goto b
C:
	c = Fn9013(m, 72, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	al = 1
	*B(p.Add(a, v(u(c))+8)) = b(al)
	*J(p.Add(a, u(c))) = q
	*B(p.Add(a, v(u(c))+32)) = b(al)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(al)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = q
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = aL
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aL
	*J(p.Add(a, v(u(c))+44)) = q
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	am = c
	goto D
F:
	t = aO
	goto G
H:
	aP = 4
	goto I
L:
	N = aV
	goto M
N:
	aW = 4
	goto O
R:
	x = a0
	goto S
T:
	a1 = 4
	goto U
m:
	Q = l0 + 100
	a8 = *I(p.Add(a, v(u(l0))+100))
	if a8 == 0 {
		goto q
	}
	l = a8
	a9 = Q
ao:
	bU = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ap
	}
	y = l
aq:
	if u(l+16) < u(e) {
		goto ar
	}
	ba = 0
as:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+ba)), 0, 4)))
	if bb != 0 {
		l = bb
		a9 = y
		goto ao
	}
	if y == Q {
		goto q
	}
	if u(y+16) <= u(e) {
		bc = y
		goto at
	}
q:
	bc = Q
at:
	z = base.B2i32(bc != Q)
	goto f
X:
	if s&1 != 0 {
		z = a4
		goto f
	}
	goto m
ap:
	y = a9
	goto aq
ar:
	ba = 4
	goto as
aa:
	A = be
	goto ab
ac:
	bf = 4
	goto ad
c:
	Fn47749(m, l0, d+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l3)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	*I(p.Add(a, v(u(ar))+4)) = b0 + 1
	Fn47232(m, l0, ar)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	as = l0 + 156
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if b2 != 0 {
		goto au
	}
	b3 = Fn9521(m, as, -1)
	a = m.M
av:
	goto b
p:
	bj = *I(p.Add(a, v(u(l0))+100))
	if bj == 0 {
		goto c
	}
	bk = l0 + 100
	n = bj
	bl = bk
aw:
	bY = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto ax
	}
	T = n
ay:
	if u(n+16) < u(e) {
		goto az
	}
	bm = 0
aA:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n+bm)), 0, 4)))
	if bn != 0 {
		n = bn
		bl = T
		goto aw
	}
	if T == bk {
		goto c
	}
	if u(T+16) <= u(e) {
		av = aq
		goto o
	}
	goto c
af:
	if s&1 != 0 {
		goto c
	}
	goto p
ax:
	T = bl
	goto ay
az:
	bm = 4
	goto aA
au:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	if b4 == 0 {
		goto aB
	}
	at = l0 + 164
aC:
	ag++
	if ag&16383 == 0 {
		base.SpinRelax()
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, at, i(0), 4))), base.Ui32(au), base.Ui32(au+1)))
	if au != b5 {
		goto aC
	}
	b6 = Fn9368(m, at, 2147483647)
	a = m.M
aB:
	goto av
ah:
	cc = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = cc
	Fn47743(m, d+24, d+44)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ai
aj:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bp = l0 + 36
	bq = bp
	V = bo
aD:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 8)))
	ce = base.B2i32(v(aD) < v(af))
	if v(aD) < v(af) {
		goto aE
	}
	C = V
aF:
	if v(aD) < v(af) {
		goto aG
	}
	br = 0
aH:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(V+br)), 0, 4)))
	if bs != 0 {
		bq = C
		V = bs
		goto aD
	}
	aw = 0
	if C == bp {
		aa = aw
		goto g
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	if v(af) < v(cq) {
		aa = aw
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if o == 0 {
		aa = aw
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if bt != 0 {
		ay = bt
		goto r
	}
	W = *I(p.Add(a, v(u(l0))+208))
	X = *I(p.Add(a, v(u(l0))+212))
	if W == X {
		goto s
	}
	Y = 0
aI:
	Z = W + Y
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if cf != o {
		goto aJ
	}
	ax = X - W - Y + -4
	bu = Z + 4
	if bu != X {
		goto aK
	}
	bv = 0
aL:
	*I(p.Add(a, v(u(l0))+212)) = Z + ax
	ay = bv
r:
	*I(p.Add(a, v(u(o))+4)) = ay + 1
	aa = o
g:
	bx = aa
	goto ak
aE:
	C = bq
	goto aF
aG:
	br = 4
	goto aH
s:
	ay = 0
	goto r
aJ:
	bw = Y + 4
	if W+bw != X {
		Y = bw
		goto aI
	}
	goto s
aK:
	if ax == 0 {
		goto aM
	}
	base.MemoryCopy(m, Z, bu, ax)
aM:
	cg = *I(p.Add(a, v(u(o))+4))
	bv = cg
	goto aL
}
func Fn47765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var S u
	a := m.M
	var a2, d, a3, a4, am, a5, a6, a7, T, a8, a9, ba, V, W, bb, bc i
	var bd, an, ao, f, X, c, be, Y, ap, Z, bf, g, z, q, aa, aq i
	var ab, A, ar, C, as, bg, r, at, au, av, bh, D, E, aw, bi, bj i
	var bk, h, e, ax, ay, k, az, bl, F, aA, aB, bm, s, aC, G, aD i
	var H, aE, bn, t, aF, aG, aH, aI, aJ, bo, aK, aL, K, aM, l, aN i
	var bp, w, aO, aP, aQ, x, ac, L, aR, N, aS, bq, y, aT, aU, aV i
	var ad, aW, br, bs, aX, aY, n, aZ, bt, O, a0, a1, bu, ae, bv, bw i
	var af, bx, by, bz, ag, ah, bA, bB, ai, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP i
	var o, P, aj, bQ, Q, ak, bR, R, al, bS, bT j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a9, bc, bg, bl, bn, bp, bq, bt, by, bB, bM, bO
	a2 = m.G0
	d = a2 - 48
	m.G0 = d
	a3 = Fn47740(m, d+8, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	if l2 != 0 {
		goto q
	}
	am = l0 + 80
	a5 = Fn47546(m, am, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == l0+84 {
		goto b
	}
	Fn47547(m, am, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	T = l0 + 156
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if a8 != 0 {
		goto r
	}
	a9 = Fn9521(m, T, -1)
	a = m.M
b:
	bO = Fn47745(m, d+8)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		m.G0 = d + 48
		return
	}
e:
	return
s:
	*I(p.Add(a, u(l3))) = bJ
	goto b
a:
	bL = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bM = Fn47745(m, d+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto e
q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if bd == an {
		goto t
	}
	ao = an + -4
	*I(p.Add(a, v(u(l0))+228)) = ao
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))) = b(X)
	*B(p.Add(a, v(u(f))+32)) = b(X)
	*B(p.Add(a, v(u(f))+8)) = b(X)
	*J(p.Add(a, u(f))) = 0
	Z = f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = l2
	Fn47066(m, Z)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l3)))
	z = g + 16
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	aa = i(*B(p.Add(a, v(u(g))+32)))
	aq = 0
	ab = i(*B(p.Add(a, v(u(g))+8)))
	if ab != 0 {
		D = aq
		goto g
	}
	A = l0 + 52
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 20, 4)))
	if ar == 0 {
		goto h
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	C = ar
	as = A
v:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 8)))
	bg = base.B2i32(v(aj) < v(P))
	if v(aj) < v(P) {
		goto w
	}
	r = C
x:
	if v(aj) < v(P) {
		goto y
	}
	at = 0
z:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(C+at)), 0, 4)))
	if au != 0 {
		C = au
		as = r
		goto v
	}
	if r == A {
		goto h
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if v(bQ) <= v(P) {
		av = r
		goto A
	}
h:
	av = A
A:
	if base.B2i32(av != A) == 0 {
		D = aq
		goto g
	}
	Fn47516(m, l0+48, z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = 1
g:
	E = g + 36
	if aa&1 != 0 {
		h = D
		goto i
	}
	aw = l0 + 80
	bi = Fn47546(m, aw, E)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == l0+84 {
		h = D
		goto i
	}
	Fn47547(m, aw, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	h = 1
i:
	e = g + 64
	if q&1 != 0 {
		s = h
		goto d
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	if ax == 0 {
		s = h
		goto d
	}
	ay = l0 + 116
	k = ax
	az = ay
B:
	bl = base.B2i32(u(k+16) < u(e))
	if u(k+16) < u(e) {
		goto C
	}
	F = k
D:
	if u(k+16) < u(e) {
		goto E
	}
	aA = 0
F:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k+aA)), 0, 4)))
	if aB != 0 {
		k = aB
		az = F
		goto B
	}
	if F == ay {
		s = h
		goto d
	}
	if u(e) < u(F+16) {
		s = h
		goto d
	}
	Fn47548(m, l0+112, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = 1
d:
	if ab != 0 {
		goto G
	}
	aC = 0
	G = l0 + 36
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aD == aC {
		goto j
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	H = aD
	aE = G
H:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 8)))
	bn = base.B2i32(v(ak) < v(Q))
	if v(ak) < v(Q) {
		goto I
	}
	t = H
J:
	if v(ak) < v(Q) {
		goto K
	}
	aF = 0
L:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H+aF)), 0, 4)))
	if aG != 0 {
		H = aG
		aE = t
		goto H
	}
	if t == G {
		goto j
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	if v(bR) <= v(Q) {
		aH = t
		goto M
	}
j:
	aH = G
M:
	if base.B2i32(aH != G) == 0 {
		ac = aC
		goto N
	}
G:
	aI = 1
	if aa&aI != 0 {
		goto O
	}
	aJ = Fn47057(m, l0+64, E)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aK = l0 + 68
	aL = base.B2i32(aJ != aK)
	if aJ == aK {
		x = aL
		goto f
	}
	if q&1 == 0 {
		goto k
	}
	x = aL
f:
	if ab != 0 {
		ad = x
		goto P
	}
	ac = x
N:
	L = l0 + 36
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 4, 4)))
	if aR == 0 {
		goto l
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	N = aR
	aS = L
Q:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 8)))
	bq = base.B2i32(v(al) < v(R))
	if v(al) < v(R) {
		goto R
	}
	y = N
S:
	if v(al) < v(R) {
		goto T
	}
	aT = 0
U:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N+aT)), 0, 4)))
	if aU != 0 {
		N = aU
		aS = y
		goto Q
	}
	if y == L {
		goto l
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	if v(bS) <= v(R) {
		aV = y
		goto V
	}
l:
	aV = L
V:
	if aV != L {
		ai = ac
		goto m
	}
	ad = ac
P:
	if aa&1 != 0 {
		goto W
	}
	aW = Fn47057(m, l0+64, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = base.B2i32(aW != l0+68)
	if aW != l0+68 {
		goto X
	}
	if q&1 == 0 {
		goto n
	}
X:
	if bs == 0 {
		goto c
	}
	ai = ad
m:
	if ai == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l2
	Fn47741(m, d+8, d+44)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+228))
	bE = *I(p.Add(a, v(u(l0))+224))
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(bF) < u((bD-bE)>>2) {
		goto Y
	}
	Fn47747(m, l0+224, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	bJ = Fn47762(m, l0, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto s
r:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if ba == 0 {
		goto Z
	}
	V = l0 + 164
aa:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(W), base.Ui32(W+1)))
	if W != bb {
		goto aa
	}
	bc = Fn9368(m, V, 2147483647)
	a = m.M
Z:
	goto b
t:
	c = Fn9013(m, 72, 9685386)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto ab
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	Y = 1
	*B(p.Add(a, v(u(c))+8)) = b(Y)
	*J(p.Add(a, u(c))) = o
	*B(p.Add(a, v(u(c))+32)) = b(Y)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(Y)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = o
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = ap
	*J(p.Add(a, v(u(c))+44)) = o
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	Z = c
	goto u
w:
	r = as
	goto x
y:
	at = 4
	goto z
C:
	F = az
	goto D
E:
	aA = 4
	goto F
I:
	t = aE
	goto J
K:
	aF = 4
	goto L
k:
	K = l0 + 100
	aM = *I(p.Add(a, v(u(l0))+100))
	if aM == 0 {
		goto p
	}
	l = aM
	aN = K
ac:
	bp = base.B2i32(u(l+16) < u(e))
	if u(l+16) < u(e) {
		goto ad
	}
	w = l
ae:
	if u(l+16) < u(e) {
		goto af
	}
	aO = 0
ag:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l+aO)), 0, 4)))
	if aP != 0 {
		l = aP
		aN = w
		goto ac
	}
	if w == K {
		goto p
	}
	if u(w+16) <= u(e) {
		aQ = w
		goto ah
	}
p:
	aQ = K
ah:
	x = base.B2i32(aQ != K)
	goto f
O:
	if q&1 != 0 {
		x = aI
		goto f
	}
	goto k
ad:
	w = aN
	goto ae
af:
	aO = 4
	goto ag
R:
	y = aS
	goto S
T:
	aT = 4
	goto U
c:
	Fn47749(m, l0, d+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l3)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	*I(p.Add(a, v(u(ae))+4)) = bv + 1
	Fn47232(m, l0, ae)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	af = l0 + 156
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bx != 0 {
		goto ai
	}
	by = Fn9521(m, af, -1)
	a = m.M
aj:
	goto b
n:
	aX = *I(p.Add(a, v(u(l0))+100))
	if aX == 0 {
		goto c
	}
	aY = l0 + 100
	n = aX
	aZ = aY
ak:
	bt = base.B2i32(u(n+16) < u(e))
	if u(n+16) < u(e) {
		goto al
	}
	O = n
am:
	if u(n+16) < u(e) {
		goto an
	}
	a0 = 0
ao:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n+a0)), 0, 4)))
	if a1 != 0 {
		n = a1
		aZ = O
		goto ak
	}
	if O == aY {
		goto c
	}
	if u(O+16) <= u(e) {
		ai = ad
		goto m
	}
	goto c
W:
	if q&1 != 0 {
		goto c
	}
	goto n
al:
	O = aZ
	goto am
an:
	a0 = 4
	goto ao
ai:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	if bz == 0 {
		goto ap
	}
	ag = l0 + 164
aq:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4))), base.Ui32(ah), base.Ui32(ah+1)))
	if ah != bA {
		goto aq
	}
	bB = Fn9368(m, ag, 2147483647)
	a = m.M
ap:
	goto aj
Y:
	bH = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+44)) = bH
	Fn47743(m, d+24, d+44)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn49990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, T, V, W, X, Y, Z, s, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, d, t, aj, ak, al, am, an, ao, l, ap, aq, w, ar, as i
	var at, au, av, x, aw, ax, ay, az, aA, y, aB, aC, aD, aE, aF, z i
	var aG, aH, aI, aJ, A, e, C, aK, aL, aM, aN, aO, aP, n, aQ, D i
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, F, a1, a2, a3, a4 i
	var a5, G, a6, a7, a8, a9, H, f, K, ba, bb, bc, bd, be, bf, o i
	var bg, L, bh, bi, bj, bk, N, g, O, bl, bm, bn, bo, bp, bq, q i
	var br, P, bs, bt, bu, bv, bw, h, Q, bx, by, bz, bA, bB, bC, r i
	var bD, bE, k, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	_, _ = W, bJ
	R = m.G0
	c = R - 32
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	bV = Fn47993(m, l1, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn51879(m, l0, T, bV)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	bW = m.T0[ab].(func(*base.Module, i) j)(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = bW
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 56, 4)))
	m.T0[ae].(func(*base.Module, i))(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if t == 0 {
		goto h
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	l = base.B2i32(aj&ak != 0)
b:
	ap = l & 1
	*B(p.Add(a, v(u(l0))+36)) = b(ap)
	Fn47992(m, c+20, l1, 6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = l0 + 52
	ar = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < ar {
		goto i
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, as)
	a = m.M
i:
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = bX
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 4))) = at
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 52, 4)))
	bY = m.T0[ax].(func(*base.Module, i) j)(m, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+64)) = b(base.B2i32(bY != 0))
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 48, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 52, 4)))
	bZ = m.T0[aC].(func(*base.Module, i) j)(m, y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+65)) = b(base.B2i32(bZ != 0))
	aE = *I(p.Add(a, u(l1)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	b0 = m.T0[aH].(func(*base.Module, i) j)(m, z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+40)) = u(b0)
	aJ = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if C == 0 {
		goto j
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	n = base.B2i32(aK&aL != 0)
c:
	aQ = n & 1
	*B(p.Add(a, v(u(l0))+44)) = b(aQ)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 52, 4)))
	b1 = m.T0[aS].(func(*base.Module, i) j)(m, D)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+48)) = u(b1)
	aU = *I(p.Add(a, u(l1)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 52, 4)))
	b2 = m.T0[aX].(func(*base.Module, i) j)(m, E)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+68)) = u(b2)
	aZ = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 48, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 36, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 52, 4)))
	b3 = m.T0[a2].(func(*base.Module, i) j)(m, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+72)) = u(b3)
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 52, 4)))
	b4 = m.T0[a7].(func(*base.Module, i) j)(m, G)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+76)) = u(b4)
	a9 = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if K == 0 {
		goto k
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	o = base.B2i32(ba&bb != 0)
d:
	bg = o & 1
	*B(p.Add(a, v(u(l0))+80)) = b(bg)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 44, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 52, 4)))
	b5 = m.T0[bi].(func(*base.Module, i) j)(m, L)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+84)) = u(b5)
	bk = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 44, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if O == 0 {
		goto l
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	q = base.B2i32(bl&bm != 0)
e:
	br = q & 1
	*B(p.Add(a, v(u(l0))+88)) = b(br)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 52, 4)))
	b6 = m.T0[bt].(func(*base.Module, i) j)(m, P)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+92)) = u(b6)
	bv = *I(p.Add(a, u(l1)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if Q == 0 {
		goto m
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	r = base.B2i32(bx&by != 0)
f:
	bD = r & 1
	*B(p.Add(a, v(u(l0))+96)) = b(bD)
	b7 = Fn47993(m, l1, 13)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = b7
	k = Fn11138(m, c+8, 9359917)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 14, k)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto g
	}
	bH = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 216, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, l0, c+20)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto n
	}
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bR {
		goto o
	}
	bS = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, bS)
	a = m.M
o:
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bT {
		goto p
	}
	bU = *I(p.Add(a, u(k)))
	Fn9058(m, bU)
	a = m.M
p:
	m.G0 = c + 32
	return 0
a:
	return 0
h:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if al == 1 {
		am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
		l = am
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 1690, 1))))
	l = ao
	goto b
j:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aM == 1 {
		aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
		n = aN
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 1690, 1))))
	n = aP
	goto c
k:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bc == 1 {
		bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
		o = bd
		goto d
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 1690, 1))))
	o = bf
	goto d
l:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bn == 1 {
		bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))))
		q = bo
		goto e
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 1690, 1))))
	q = bq
	goto e
m:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bz == 1 {
		bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))))
		r = bA
		goto f
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 1690, 1))))
	r = bC
	goto f
g:
	bO = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bP {
		goto q
	}
	bQ = *I(p.Add(a, u(k)))
	Fn9058(m, bQ)
	a = m.M
q:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
n:
	bL = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bM {
		goto r
	}
	bN = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, bN)
	a = m.M
r:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto g
}
func Fn54212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, ab, b, ac, G, ad, H, ae, af, ag, r, e, ah, ai, aj, ak i
	var al, am, an, ao, K, ap, L, N, aq, ar, O, P, x, d, y, f i
	var Q, R, T, V, s, t, W, X, as, g, at, au, av, aw, ax, ay i
	var az, aA, Y, Z, z, aB, A, C, D, aC, aD, h, aE, c, aF, w i
	var k, aG, aH, aI, aJ, aK, l, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aa, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, o, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, q, bs, bt, E i
	var bu, bv, bw, bx, by, bz, bA, bB, bC j
	F = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = l0
	*I(p.Add(a, v(u(b))+56)) = 6117
	*I(p.Add(a, v(u(b))+52)) = 517148
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 100, 4)))
	bu = *J(p.Add(a, v(u(b))+52))
	*J(p.Add(a, v(u(b))+8)) = bu
	G = Fn59087(m, l1, ac, F, -1, b+8, b+60)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = Fn48446(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+-60)), 0, 4)))
	r = H + ag
	e = Fn11138(m, b+40, 927083)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, r, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto j
	}
	K = ak + 2
	if K == 0 {
		L = F
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<2)), 8, 4)))
	L = ap & 268435455
k:
	N = l1 + L
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aq {
		goto l
	}
	ar = *I(p.Add(a, u(e)))
	Fn9058(m, ar)
	a = m.M
l:
	O = 11153792
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if P != 0 {
		goto m
	}
	W = O
	X = 0
n:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if X-as != 0 {
		goto g
	}
	g = Fn11138(m, b+40, 1009460)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(r)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 28, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, r, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto o
	}
	Y = G + 8
	Z = 0
	z = aw + 2
	if z == Z {
		A = Z
		goto p
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y+z<<2)), 0, 4)))
	A = aB & 268435455
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y+z<<2+4)), 0, 4)))
	if 0 <= C {
		goto q
	}
	D = 1
h:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aC {
		goto r
	}
	aD = *I(p.Add(a, u(g)))
	Fn9058(m, aD)
	a = m.M
r:
	if D != 0 {
		goto g
	}
	h = Fn11138(m, b+40, l1+A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = Fn46546(m, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	w = 0
	if c == w {
		q = w
		goto c
	}
	k = Fn11138(m, b+28, 459957)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, c, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if aJ == 0 {
		aa = 1
		goto s
	}
	l = Fn11138(m, b+16, 456897)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	aM = *I(p.Add(a, u(c)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 40, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, c, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto t
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aW {
		goto u
	}
	aX = *I(p.Add(a, u(l)))
	Fn9058(m, aX)
	a = m.M
u:
	aa = aO ^ 1
s:
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aY {
		goto v
	}
	aZ = *I(p.Add(a, u(k)))
	Fn9058(m, aZ)
	a = m.M
v:
	if aa == 0 {
		goto w
	}
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 64, 4)))
	m.T0[a1].(func(*base.Module, i))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	q = w
c:
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bs {
		E = q
		goto i
	}
	bt = *I(p.Add(a, u(h)))
	Fn9058(m, bt)
	a = m.M
	E = q
i:
	m.G0 = b + 64
	return E
a:
	return 0
j:
	am = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < an {
		goto x
	}
	ao = *I(p.Add(a, u(e)))
	Fn9058(m, ao)
	a = m.M
x:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
g:
	E = 0
	goto i
m:
	x = N + 1
	d = O
	y = 5
	f = P
y:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if f&255 != Q {
		s = d
		t = f
		goto e
	}
	if Q == 0 {
		s = d
		t = f
		goto e
	}
	if y == 0 {
		s = d
		t = f
		goto e
	}
	R = 1
	T = d + R
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if V != 0 {
		x = x + R
		d = T
		y = y + -1
		f = V
		goto y
	}
	s = T
	t = 0
e:
	W = s
	X = t & 255
	goto n
o:
	ay = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < az {
		goto z
	}
	aA = *I(p.Add(a, u(g)))
	Fn9058(m, aA)
	a = m.M
z:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
q:
	if C&805306368 != 0 {
		D = 0
		goto h
	}
	D = base.B2i32(u(C&268435455-A+1) < 2)
	goto h
A:
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bn {
		goto B
	}
	bo = *I(p.Add(a, u(o)))
	Fn9058(m, bo)
	a = m.M
B:
	bp = *I(p.Add(a, u(c)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 64, 4)))
	m.T0[bq].(func(*base.Module, i))(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = bf ^ 1
	goto c
b:
	bk = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bl {
		goto C
	}
	bm = *I(p.Add(a, u(h)))
	Fn9058(m, bm)
	a = m.M
C:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
d:
	aT = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aU {
		goto D
	}
	aV = *I(p.Add(a, u(k)))
	Fn9058(m, aV)
	a = m.M
D:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
t:
	aQ = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aR {
		goto E
	}
	aS = *I(p.Add(a, u(l)))
	Fn9058(m, aS)
	a = m.M
E:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto d
w:
	n = Fn11138(m, b+28, 459957)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = Fn46405(m, c, n, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto F
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a9 {
		goto G
	}
	ba = *I(p.Add(a, u(n)))
	Fn9058(m, ba)
	a = m.M
G:
	if a4 == 0 {
		goto H
	}
	bb = *I(p.Add(a, u(c)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 64, 4)))
	m.T0[bc].(func(*base.Module, i))(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = w
	goto c
F:
	a6 = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a7 {
		goto I
	}
	a8 = *I(p.Add(a, u(n)))
	Fn9058(m, a8)
	a = m.M
I:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto b
H:
	bA = j(*U(p.Add(a, v(u(b))+16)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = bA
	o = Fn11138(m, b+28, 456897)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = Fn46405(m, c, o, l3)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto A
	}
	bh = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bi {
		goto J
	}
	bj = *I(p.Add(a, u(o)))
	Fn9058(m, bj)
	a = m.M
J:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto b
}
func Fn54765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, V, b, W, d, X, Y, Z, aa, ab, ac, ad, ae, af, w i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, x, au i
	var av, y, aw, z, ax, ay, A, az, aA, aB, aC, g, C, aD, aE, D i
	var aF, E, aG, aH, aI, F, h, l, aJ, aK, G, aL, aM, aN, aO, H i
	var n, K, e, o, L, aP, N, q, aQ, aR, r, O, aS, aT, aU, s i
	var P, aV, aW, aX, aY, aZ, Q, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, f, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, t, R, S, bq, br j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aj, am, aq, ar, au, ax, aD, aN, a3, a6, ba, bb, bk
	T = m.G0
	c = T - 48
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 44, 4)))
	if l1 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 6300
	*I(p.Add(a, v(u(c))+40)) = 505868
	bo = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = bo
	Fn58611(m, b, 0, c+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 6303
	*I(p.Add(a, v(u(c))+40)) = 505868
	bp = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = bp
	d = b + 72
	Fn58611(m, d, 0, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4)))
	if Y != 0 {
		goto h
	}
	Z = Fn54770(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+248)) = Z
h:
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ab != 0 {
		goto i
	}
	ac = 0
	base.AtomicStore32_8(m, b, i(77), ac)
i:
	ad = 0
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ae == ad {
		goto j
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if af != -268435456 {
		goto k
	}
j:
	w = 536870912
	ag = 0
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(w)))
	if ah+w <= ag {
		goto l
	}
	ai = base.AtomicLoad32_8u(m, b, i(76))
	if ai != 1 {
		goto c
	}
	aj = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(76), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ak = *I(p.Add(a, v(u(b))+96))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = an + 1
c:
	as = *I(p.Add(a, v(u(l0))+320))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 36, 4)))
	x = at & 8
	if x != 0 {
		goto d
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 8)))
	*J(p.Add(a, v(u(c))+40)) = t
	if t != 0 {
		S = t
		goto m
	}
	au = Fn54764(m, l0, 0, 1, c+40, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(b))+288)) = R
	S = R
m:
	y = *I(p.Add(a, v(u(b))+248))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if aw != 0 {
		goto n
	}
	z = *I(p.Add(a, v(u(l0))+96))
	if z == 0 {
		goto o
	}
	ax = Fn54785(m, 0, S, z, 2, 23257, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+248))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	e = A
	o = az
p:
	L = *I(p.Add(a, v(u(l0))+320))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, v(u(L))+36)) = aP | 8
	if o == 0 {
		goto d
	}
	N = o
	q = 0
q:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	r = aQ + aR*q
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if O == 0 {
		s = N
		goto r
	}
	aS = *I(p.Add(a, u(r)))
	if aS == 0 {
		goto s
	}
	Fn57887(m, O)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(r))+4)) = 0
	aU = *I(p.Add(a, v(u(e))+8))
	s = aU
r:
	P = q + 1
	if u(P) < u(s) {
		N = s
		q = P
		goto q
	}
d:
	if l1 != 0 {
		goto b
	}
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aV != 0 {
		goto t
	}
	aW = 0
	base.AtomicStore32_8(m, b, i(5), aW)
t:
	aX = 0
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aY == aX {
		goto u
	}
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aZ != -268435456 {
		goto v
	}
u:
	Q = 536870912
	a0 = 0
	a1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(Q)))
	if a1+Q <= a0 {
		goto w
	}
	a2 = base.AtomicLoad32_8u(m, b, i(4))
	if a2 != 1 {
		goto b
	}
	a3 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	a4 = *I(p.Add(a, v(u(b))+24))
	Fn57688(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = a7 + 1
b:
	if x != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+36)) = 6359
	*I(p.Add(a, v(u(c))+32)) = 505868
	br = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = br
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, bc, c+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn54673(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	f = *I(p.Add(a, k[25]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(bf))
	bg = base.AtomicLoad32_8u(m, f, i(28))
	if bg != 1 {
		goto e
	}
	bh = 0
	base.AtomicStore32_8(m, f, i(28), bh)
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 0
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bl + 1
e:
	m.G0 = c + 48
	return 1
a:
	return 0
w:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 421577, 505868, 4957)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = F
	l = 0
x:
	bq = *J(p.Add(a, v(u(c))+40))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	G = aJ + aK*l
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = Fn54785(m, 0, bq, aM, 2, 23258, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = l + 1
	n = *I(p.Add(a, v(u(b))+248))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if u(H) < u(K) {
		h = n
		l = H
		goto x
	}
	e = n
	o = K
	goto p
o:
	Fn58989(m, 37170, 505868, 6328)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ao == -536870912 {
		goto y
	}
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ap != -805306368 {
		goto z
	}
y:
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(536870912))))
	goto c
z:
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	goto c
n:
	aA = *I(p.Add(a, v(u(l0))+320))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 44, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 312, 1))))
	if aC&1 == 0 {
		F = y
		goto f
	}
	g = 0
	C = 1
	aD = Fn54781(m, l0, g, g, g, C, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+248))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if aF != 0 {
		F = D
		goto f
	}
	E = *I(p.Add(a, v(u(l0))+320))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	*I(p.Add(a, v(u(E))+36)) = aG | 8
	goto d
v:
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if a8 == -536870912 {
		goto A
	}
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if a9 != -805306368 {
		goto B
	}
A:
	ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto b
B:
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn55014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, G, H, o, K, q, L, N, c, O, P, Q, R, r, S i
	var T, h, d, V, W, X, Y, Z, aa, ab, s, ac, ad, t, w, ae i
	var af, ag, ah, ai, l, n, aj, ak, al, am, e, an, x, y, ao, z i
	var A, ap, f, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, B, aJ, aK, aL, aM, C, aN, aO, aP, D i
	var aQ, aR, aS, aT, aU, aV, aW, aX, E, aY, aZ, g i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf j
	var bg j
	_, _, _, _, _ = aa, av, aC, aR, aY
	F = m.G0
	b = F - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = 1634
	*I(p.Add(a, v(u(b))+216)) = 339915
	a0 = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, v(u(b))+40)) = a0
	Fn52839(m, l0, b+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if H != 4 {
		goto e
	}
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(o))
	K = base.AtomicLoad32_8u(m, l0, i(28))
	if K != 1 {
		g = o
		goto b
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(28), q)
	L = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	E = q
f:
	aY = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = aZ + 1
	g = E
b:
	m.G0 = b + 224
	return g
a:
	return 0
e:
	*I(p.Add(a, v(u(b))+220)) = 1641
	*I(p.Add(a, v(u(b))+216)) = 339915
	a1 = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, v(u(b))+32)) = a1
	c = l0 + 88
	Fn52839(m, c, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = a2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(P+(Q+-1)&R<<2)), 0, 4)))
	Fn55006(m, l0, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	h = T + -1
	*I(p.Add(a, v(u(l1))+28)) = h
	d = l0 + 160
	if h != 0 {
		goto g
	}
	a3 = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = a3
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8))) = a5
g:
	V = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(V))
	W = base.AtomicLoad32_8u(m, l0, i(116))
	if W != 1 {
		goto h
	}
	X = 0
	base.AtomicStore32_8(m, l0, i(116), X)
	Y = *I(p.Add(a, v(u(l0))+92))
	Fn57688(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = ab + 1
h:
	s = *I(p.Add(a, v(u(l0))+32))
	if h != 0 {
		goto d
	}
	if s == 5 {
		goto d
	}
	Fn55004(m, 9223372036854775807)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+220)) = 1641
	*I(p.Add(a, v(u(b))+216)) = 339915
	a6 = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, v(u(b))+24)) = a6
	Fn52839(m, c, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 2
	*I(p.Add(a, v(u(l0))+32)) = t
	w = l0 + 168
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a8
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = t
	a9 = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = a9
	ba = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = ba
	bb = *J(p.Add(a, v(u(l0))+160))
	*J(p.Add(a, v(u(l0))+160)) = bb + 1
	*I(p.Add(a, v(u(l0))+168)) = 32
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18408952, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+120))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	x = ae
	y = base.B2i32(ai != 0)
i:
	ao = *I(p.Add(a, v(u(l0))+32))
	if ao != 5 {
		f = x
		goto j
	}
	z = 1317
	A = 0
	Fn52178(m, z, A, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = z
j:
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(aq))
	ar = base.AtomicLoad32_8u(m, l0, i(116))
	if ar != 1 {
		goto k
	}
	as = 0
	base.AtomicStore32_8(m, l0, i(116), as)
	at = *I(p.Add(a, v(u(l0))+92))
	Fn57688(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = aw + 1
k:
	ax = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ax))
	ay = base.AtomicLoad32_8u(m, l0, i(28))
	if ay != 1 {
		goto l
	}
	az = 0
	base.AtomicStore32_8(m, l0, i(28), az)
	aA = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = aD + 1
l:
	if y == 0 {
		g = f
		goto b
	}
	*I(p.Add(a, v(u(b))+220)) = 1641
	*I(p.Add(a, v(u(b))+216)) = 339915
	bf = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, v(u(b))+8)) = bf
	Fn52839(m, c, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+212)) = 11158140
	*I(p.Add(a, v(u(b))+208)) = 23316
	*I(p.Add(a, v(u(b))+200)) = l0
	aF = Fn55012(m, b+200)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto m
	}
	aM = *I(p.Add(a, v(u(b))+212))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if C == 0 {
		goto n
	}
	aN = *I(p.Add(a, v(u(b))+200))
	m.T0[C].(func(*base.Module, i))(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto o
	}
n:
	if aF != 0 {
		goto p
	}
	D = Fn52838(m, b+48, 2, 13579)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150336
	aR = Fn59015(m, D)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
p:
	aT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(aT))
	aU = base.AtomicLoad32_8u(m, l0, i(116))
	if aU != 1 {
		g = f
		goto b
	}
	aV = 0
	base.AtomicStore32_8(m, l0, i(116), aV)
	aW = *I(p.Add(a, v(u(l0))+92))
	Fn57688(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = f
	goto f
d:
	l = 0
	if l4 == l {
		e = l
		goto c
	}
	if s == 5 {
		e = 0
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+120))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	ak = *I(p.Add(a, v(u(n))+20))
	if aj != ak {
		e = 0
		goto c
	}
	al = Fn54973(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
c:
	*I(p.Add(a, v(u(b))+220)) = 1641
	*I(p.Add(a, v(u(b))+216)) = 339915
	bc = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, v(u(b))+16)) = bc
	Fn52839(m, c, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = be
	x = e
	y = l
	goto i
m:
	aH = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if B == 0 {
		goto q
	}
	aJ = *I(p.Add(a, v(u(b))+200))
	m.T0[B].(func(*base.Module, i))(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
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
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, U, V, r, aD, W, aE, aF, l, X, aG, s, t, aH, aI i
	var aJ, aK, w, Y, aL, aM, aN, aO, aP, aQ, aR, Z, aa, aS, aT, aU i
	var aV, ab, aW, aX, aY, aZ, ac, a0, x, a1, a2, a3, ad, ae, af, y i
	var a4, n, o, q, a5, z, d, c, ag, e, A, a6, C, a7, ah, ai i
	var aj, h, ak, a8, a9, al, ba, am, bb, bc, bd, an, be, D, k, bf i
	var E, ao, F, f, g, ap, bg, aq, ar, as, at, G, bh, bi, au, bj i
	var H, K, av, aw, L, N, ax, O, ay, bk, bl, az, bm, aA, P i
	var bn, bo, Q, aB, R, aC, bp, bq j
	_ = a1
	S = m.G0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if T == U {
		goto l
	}
	if l1 == 10 {
		goto m
	}
	V = 3
n:
	r = T
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 816, 1))) = b(V)
	W = r + 4
	if W != U {
		r = W
		goto o
	}
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	aF = *I(p.Add(a, v(u(l0))+52))
	l = aF
p:
	if l != aE {
		goto q
	}
	if l1 != 10 {
		P = l1
		goto f
	}
	X = Fn55232(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if X != 10 {
		P = X
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if t == 0 {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 24, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(s))+20))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if aJ == 0 {
		goto r
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	bn = m.T0[aL].(func(*base.Module, i) j)(m, w)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if base.B2i32(bn == 0) == 0 {
		goto g
	}
c:
	ad = 10
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, v(u(l0))+4))
	if ae == af {
		L = ad
		goto h
	}
	y = ae
s:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	n = 0
t:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(a4+668+n*20)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = -1
	R = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	if R == 0 {
		goto u
	}
	a5 = *I(p.Add(a, v(u(l0))+12))
	z = a5 + n<<4
	d = z + 16
	aC = *J(p.Add(a, v(u(o))+16))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z+20)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z+24)), 0, 4)))
	if u(ag) <= u(c) {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = R
	*J(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, u(c))) = q
	K = c + 24
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = K
j:
	av = n + 1
	if av != 6 {
		n = av
		goto t
	}
	aw = y + 4
	if aw != af {
		y = aw
		goto s
	}
	L = ad
h:
	N = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, v(u(l0))+4))
	if N == ax {
		aA = N
		goto w
	}
	O = N
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ay == 0 {
		goto y
	}
	bk = Fn55188(m, ay)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn9058(m, bk)
	a = m.M
y:
	az = O + 4
	if az != ax {
		O = az
		goto x
	}
	bm = *I(p.Add(a, u(l0)))
	aA = bm
w:
	*I(p.Add(a, v(u(l0))+4)) = aA
	P = L
f:
	return P
m:
	V = 1
	goto n
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.ExcPending = 0
	m.G0 = S
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = *I(p.Add(a, v(u(l0))+16))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 32, 4)))
	Z = 0
	aa = Fn54792(m, aR, Z, 1, Z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aa != 10 {
		L = aa
		goto h
	}
	aT = *I(p.Add(a, v(u(l0))+16))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 28, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	ab = *I(p.Add(a, v(u(s))+20))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	Q = m.T0[aX].(func(*base.Module, i) j)(m, ab)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l0))+16))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 32, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 320, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 44, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 288, 8))) = Q
	aB = Q + 1
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 296, 8))) = aB
	*J(p.Add(a, v(u(x))+280)) = aB
	a1 = Fn54761(m, ac, aV, Q, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	goto c
r:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	bo = m.T0[aO].(func(*base.Module, i) j)(m, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if bo == 0 {
		goto c
	}
	goto g
q:
	Fn8049(m, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	l = l + 4
	goto p
a:
	return 0
k:
	k = D + A
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = R
	*J(p.Add(a, v(u(k))+8)) = aC
	*I(p.Add(a, u(k))) = q
	bf = base.I32_div_s(A, i(-24))
	E = 24
	ao = k + bf*E
	F = k + E
	if e == c {
		H = e
		goto z
	}
	f = e
	g = ao
A:
	ap = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ap
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(g))) = bg
	*I(p.Add(a, u(f))) = ap
	aq = 16
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(f+aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+aq)), 0, 8))) = bp
	ar = 8
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(f+ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ar)), 0, 8))) = bq
	as = 24
	at = f + as
	if at != c {
		f = at
		g = g + as
		goto A
	}
	G = e
B:
	bh = Fn55238(m, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	au = 24
	if bh+au != c {
		G = G + au
		goto B
	}
	bj = *I(p.Add(a, u(d)))
	H = bj
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = D + h*E
	*I(p.Add(a, v(u(d))+4)) = F
	*I(p.Add(a, u(d))) = ao
	if H == 0 {
		K = F
		goto i
	}
	Fn9058(m, H)
	a = m.M
	K = F
	goto i
u:
	if q == -1 {
		goto j
	}
	an = Fn9118(m, q)
	a = m.M
	if an != 0 {
		goto C
	}
D:
	goto j
v:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = c - e
	a6 = base.I32_div_s(A, i(24))
	C = a6 + 1
	if u(C) < 178956971 {
		goto E
	}
	Fn55237(m)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		goto d
	}
e:
	m.ExcPending = 0
	m.G0 = S
	Fn8954(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ah = base.I32_div_s(ag-e, i(24))
	ai = ah << 1
	if u(C) < u(ai) {
		goto F
	}
	aj = C
G:
	if u(ah) < 89478485 {
		goto H
	}
	h = 178956970
I:
	if h == 0 {
		D = 0
		goto k
	}
	if u(h) < 178956971 {
		goto J
	}
	ak = Fn9036(m, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 9706648
	Fn9040(m, ak, 9706704, 3542)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto e
	}
	goto d
F:
	aj = ai
	goto G
H:
	h = aj
	goto I
J:
	al = Fn9055(m, h*24)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto e
	}
	if al != 0 {
		D = al
		goto k
	}
	am = Fn9036(m, 4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 9706628
	Fn9040(m, am, 9706744, 3542)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	goto d
C:
	be = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(be+28)), 0, 4))) = an
	goto D
}
func Fn55259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, c, A, d, aj, C, D, ak, al, h, E, F, am, an, G, H i
	var ao, ap, e, q, aq, ar, as, K, k, at, l, au, f, av, aw, g i
	var L, N, ax, ay, O, P, az, Q, aA, aB, r, s, R, aC, S, aD i
	var T, aE, U, aF, aG, V, aH, aI, aJ, t, aK, aL, aM, W, X, aN i
	var Y, aO, aP, w, x, Z, aQ, aa, ab, aR, n, y, aS, ac, aT, aU i
	var aV, aW, o, aX, ad, aY, aZ, a0 i
	var z, a1, a2, ae, af, ag, ah j
	_ = aH
	ai = m.G0
	c = ai - 80
	m.G0 = c
	A = l1 + 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = d
	a1 = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = a2
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+36)) = ae
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(c))+44)) = aj
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(c))+48)) = C
	*I(p.Add(a, v(u(c))+32)) = c + 60
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		goto g
	}
	ak = m.T0[D].(func(*base.Module, i) i)(m, base.I32_wrap_i64(ae))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = ak
g:
	h = d + base.I32_wrap_i64(z)
	E = c + 36
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 47, 1))))
	if an&4 != 0 {
		goto h
	}
	G = 10
i:
	H = i(u(am)>>(uint(G)%32)) & 1023
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ap = *I(p.Add(a, v(u(l0))+16))
	e = ap
	q = 0
j:
	if e == ao {
		goto d
	}
	aq = *I(p.Add(a, v(u(l0))+12))
	if u(aq) <= u(q) {
		goto d
	}
	ar = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = 0
	k = Fn57934(m, ar, as, H, K, c+12, K, 1, 64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	if v(base.I64_extend_i32_u(k+l+2)) < v(z) {
		goto k
	}
	o = 34
c:
	aX = *I(p.Add(a, v(u(c))+48))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if ad == 0 {
		goto l
	}
	aY = *I(p.Add(a, v(u(c))+36))
	m.T0[ad].(func(*base.Module, i))(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto m
	}
l:
	m.G0 = c + 80
	return o
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = 20
	goto i
d:
	t = *I(p.Add(a, v(u(c))+60))
	if u(t) <= u(h) {
		goto n
	}
	Fn58989(m, 445727, 509135, 212)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
k:
	if u(l) <= u(k) {
		goto o
	}
	Fn58989(m, 363065, 509135, 171)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
o:
	f = l + 1
	if 127 < u(f) {
		goto p
	}
	*B(p.Add(a, v(u(c))+10)) = b(f)
	g = 1
q:
	L = *I(p.Add(a, v(u(c))+60))
	N = g + k
	if u(L+N) <= u(h) {
		T = L
		goto f
	}
	ax = *I(p.Add(a, v(u(c))+32))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	af = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = af
	O = ay - base.I32_wrap_i64(af)
	P = O & -4096
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = base.I64_extend_i32_u(P)
	az = *I(p.Add(a, v(u(c))+44))
	Q = m.T0[az].(func(*base.Module, i, i) i)(m, E, c+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if Q != 10 {
		o = Q
		goto c
	}
	aB = *I(p.Add(a, v(u(c))+32))
	r = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = r
	s = O & 4095
	if s == 0 {
		goto r
	}
	base.MemoryCopy(m, r, r+P, s)
r:
	R = *I(p.Add(a, v(u(c))+32))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aC + s
	S = *I(p.Add(a, v(u(c))+60))
	if u(S+N) <= u(h) {
		T = S
		goto f
	}
	Fn58989(m, 445748, 509135, 197)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
p:
	if u(f) < 32768 {
		goto s
	}
	Fn58989(m, 1081221, 509135, 183)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	*B(p.Add(a, v(u(c))+11)) = b(f)
	aw = i(u(f)>>8) | 128
	*B(p.Add(a, v(u(c))+10)) = b(aw)
	g = 2
	goto q
f:
	if g == 0 {
		goto t
	}
	base.MemoryCopy(m, T, c+10, g)
t:
	aE = *I(p.Add(a, v(u(c))+60))
	U = aE + g
	*I(p.Add(a, v(u(c))+60)) = U
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(e)))
	V = 0
	aH = Fn57937(m, U+l, aF, aG, H, V, V, 1, 64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+60)) = aJ + k
	e = e + 4
	q = q + 1
	goto j
n:
	ag = base.I64_extend_i32_u(t-d+1) + 4095
	if v(z) < v(ag&4294963200) {
		goto u
	}
	n = t
	y = base.I32_wrap_i64(ag) & -4096
v:
	if u(n) < u(h) {
		goto w
	}
	Fn58989(m, 445780, 509135, 236)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
u:
	aL = *I(p.Add(a, v(u(c))+32))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	ah = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ah
	W = aM - base.I32_wrap_i64(ah)
	X = W & -4096
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = base.I64_extend_i32_u(X)
	aN = *I(p.Add(a, v(u(c))+44))
	Y = m.T0[aN].(func(*base.Module, i, i) i)(m, E, c+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y != 10 {
		o = Y
		goto c
	}
	aP = *I(p.Add(a, v(u(c))+32))
	w = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = w
	x = W & 4095
	if x == 0 {
		goto x
	}
	base.MemoryCopy(m, w, w+X, x)
x:
	Z = *I(p.Add(a, v(u(c))+32))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = aQ + x
	aa = 4096
	ab = *I(p.Add(a, v(u(c))+60))
	if u(ab-d) < u(aa) {
		n = ab
		y = aa
		goto v
	}
	Fn58989(m, 908447, 509135, 228)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
w:
	ac = d + y - n
	if ac == 0 {
		goto y
	}
	base.MemoryFill(m, n, i(0), ac)
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = base.I64_extend_i32_u(y)
	*I(p.Add(a, v(u(c))+64)) = d
	aT = *I(p.Add(a, v(u(l2))+8))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, l2, c+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = aU
	goto c
e:
	return 0
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55457(m *base.Module, l0 int32) {
	a := m.M
	var K, c, L, e, N, O, P, Q, R, T, U, V, d, W, X, Y i
	var Z, aa, f, ab, g, ac, ad, ae, af, ag, ah, ai, aj, ak, r, al i
	var am, h, an, ao, l, ap, A, aq, C, s, ar, t, D, as, w, at i
	var E, au, av, F, aw, ax, n, ay, x, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, y, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, G, aT i
	var aU, aV, aW, aX, z, aY, aZ, a0, a1, a2, H, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, o, bg, bh, bi, bj, bk, q, bl i
	var bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = O, R, U, ad, ag, ap, aM, a3, a9, bd, bh, bj, bm
	K = m.G0
	c = K - 256
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18409503, 1))))
	if L != 0 {
		goto g
	}
	e = Fn52838(m, c+104, 3, 11977)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	O = Fn9639(m, e+4, 154139, 45)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	U = Fn59015(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	base.MemoryFill(m, c+60, i(0), i(40))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = W
	*I(p.Add(a, v(u(d))+184)) = c + 56
	*I(p.Add(a, v(u(c))+52)) = 0
	*J(p.Add(a, v(u(c))+44)) = 0
	X = Fn46831(m, d, c+44)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		goto i
	}
	Z = *I(p.Add(a, v(u(c))+48))
	aa = *I(p.Add(a, v(u(c))+44))
	f = aa
j:
	if f != Z {
		goto k
	}
	ab = 1
	*B(p.Add(a, k[26])) = b(ab)
	g = Fn52838(m, c+104, 3, 11977)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	ad = Fn9639(m, g+4, 154185, 46)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto l
	}
	bj = Fn59015(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
i:
	q = *I(p.Add(a, v(u(c))+44))
	if q == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+48)) = q
	bl = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, q, bl-q)
	a = m.M
m:
	bm = Fn46843(m, c+56)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
g:
	m.G0 = c + 256
	return
a:
	return
h:
	Q = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn59015(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
c:
	bf = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if o == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = o
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn9018(m, o, bg-o)
	a = m.M
n:
	bh = Fn46843(m, c+56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
k:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = d
	base.MemoryFill(m, c+108, i(0), i(40))
	ai = *I(p.Add(a, v(u(d))+184))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = ai
	*I(p.Add(a, v(u(d))+184)) = c + 104
	*I(p.Add(a, v(u(c))+40)) = 0
	aj = Fn46954(m, d, bq, c+40)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+40))
	if aj|base.B2i32(r == 0) != 0 {
		goto e
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 160, 4)))
	h = m.T0[am].(func(*base.Module, i) i)(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	ap = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	A = h
p:
	*I(p.Add(a, v(u(c))+24)) = A
	aq = *I(p.Add(a, v(u(h))+4))
	if l < 0 {
		goto q
	}
	C = l
r:
	*I(p.Add(a, v(u(c))+28)) = C
	s = Fn26321(m, l0, c+24, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	t = 0
	if s == t {
		w = t
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if D == 0 {
		w = t
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	w = base.B2i32(as == 12)
f:
	Fn26325(m, l0, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(c))+40))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-148)), 0, 4)))
	F = E + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 64, 4)))
	n = m.T0[ax].(func(*base.Module, i) i)(m, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	x = Fn11138(m, c+24, 114855)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 40, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, n, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto s
	}
	aH = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, aI)
	a = m.M
t:
	if aC == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	y = Fn11138(m, c+12, 114855)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, u(n)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 52, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i) i)(m, n, y, c+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto u
	}
	aR = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aR {
		goto v
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, aS)
	a = m.M
v:
	G = *I(p.Add(a, v(u(c))+40))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 304, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, G)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if z == 0 {
		goto w
	}
	aY = *I(p.Add(a, v(u(c))+24))
	aZ = i(*S(p.Add(a, v(u(c))+35)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 100, 4)))
	bt = m.T0[a1].(func(*base.Module, i) j)(m, z+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	if aZ < 0 {
		goto x
	}
	H = c + 24
y:
	a3 = Fn54180(m, d, H, bt)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
w:
	bb = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bb {
		goto e
	}
	bc = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bc)
	a = m.M
e:
	bd = Fn46843(m, c+104)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	f = f + 8
	goto j
l:
	af = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = Fn59015(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto c
b:
	a8 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = Fn46843(m, c+104)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto c
o:
	A = ao
	goto p
q:
	C = aq
	goto r
s:
	aE = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aF {
		goto z
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, aG)
	a = m.M
z:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto b
d:
	a5 = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < a6 {
		goto A
	}
	a7 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, a7)
	a = m.M
A:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto b
u:
	aO = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aP {
		goto B
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, aQ)
	a = m.M
B:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto d
x:
	H = aY
	goto y
}
func Fn55473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, O, P, Q, s, R, f, t, w, x, y, S, n, T i
	var V, d, g, W, z, e, X, Y, Z, aa, ab, l, ac, ad, ae, A i
	var af, o, ag, q, r, ah, C, ai, D, aj, ak, c, al, E, F, G i
	var H, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, h, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, k, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, K, bf, bg, bh, bi, bj, bk j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ah, ap, at, az, aC, aE, aG, aI, aK, aR, aW, aY, a5
	L = m.G0
	b = L - 64
	m.G0 = b
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if N != 0 {
		goto e
	}
	O = i(*B(p.Add(a, v(u(l0))+8)))
	if O&1 == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = *I(p.Add(a, u(l2)))
	s = (P - Q) >> 2
	R = base.I32_div_u_s(s&65535, i(100))
	if 899 < u(s) {
		goto n
	}
	f = R
o:
	*I(p.Add(a, v(u(l0))+4)) = f
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(t))
	w = *I(p.Add(a, u(l2)))
	x = *I(p.Add(a, v(u(l2))+4))
	if w == x {
		goto f
	}
	y = 0
	if f == y {
		d = t
		g = y
		goto g
	}
	S = base.I32_div_u_s((x-w)>>2, f)
	d = f
	g = S
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	Fn53166(m, b+16, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = b + 8
	e = 0
p:
	if u(e) < u(d) {
		goto q
	}
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = X + g*d<<2
	Y = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+4)) = Y
	Fn55501(m, l0, l1, b+32, b+4, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+20))
	ab = *I(p.Add(a, v(u(b))+16))
	l = ab
r:
	if l != aa {
		goto s
	}
	*I(p.Add(a, v(u(b))+32)) = b + 16
	Fn53167(m, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	a9 = 0
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	m.G0 = b + 64
	return base.B2i32(ba != a9)
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if T == V {
		goto f
	}
	d = n
	g = n
	goto g
n:
	f = 8
	goto o
a:
	a7 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = b + 16
	Fn53167(m, b+60)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
c:
	return 0
q:
	ae = *I(p.Add(a, u(l2)))
	A = Fn53168(m, b+32, 0, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, v(u(b))+4)) = o
	if o == 0 {
		goto t
	}
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(i(1))))
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	*I(p.Add(a, v(u(b))+8)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	*I(p.Add(a, v(u(b))+12)) = r
	if r == 0 {
		goto u
	}
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(i(1))))
u:
	C = Fn9012(m, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	D = Fn8057(m, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = D
	c = Fn9012(m, 56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = D
	bc = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = bc
	bd = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = bd
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = e
	E = 2
	F = ae + e*g<<(uint(E)%32)
	*I(p.Add(a, v(u(c))+48)) = F + g<<(uint(E)%32)
	*I(p.Add(a, v(u(c))+44)) = F
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+36)) = l0
	G = 0
	*I(p.Add(a, v(u(c))+32)) = G
	*I(p.Add(a, v(u(c))+28)) = 23435
	be = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, v(u(c))+4)) = be
	*I(p.Add(a, v(u(b))+56)) = G
	K = 0
	*J(p.Add(a, v(u(b))+40)) = K
	*J(p.Add(a, v(u(b))+48)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	H = Fn9533(m, b+28, 0, 23436, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	if H == 0 {
		goto w
	}
	Fn8001(m, H, 476932)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto i
	}
	goto h
s:
	Fn59064(m, l, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = l + 12
	goto r
x:
	aI = Fn8048(m, b+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn8028(m, b+52)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+48))
	if h == 0 {
		goto j
	}
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if aM != 0 {
		goto j
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	m.T0[aO].(func(*base.Module, i))(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	Fn7929(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	aR = Fn8033(m, b+40)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn59063(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto k
	}
	Fn53175(m, b+16, b+4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto k
	}
	k = *I(p.Add(a, v(u(b))+12))
	if k == 0 {
		goto l
	}
	a0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(i(-1))))
	if a0 != 0 {
		goto l
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	m.T0[a2].(func(*base.Module, i))(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	Fn7929(m, k)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
l:
	a5 = Fn8033(m, b+4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = e + 1
	goto p
b:
	aB = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn53173(m, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn8033(m, b+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn53174(m, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
v:
	ak = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, C, 4)
	a = m.M
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto b
w:
	*I(p.Add(a, v(u(b))+60)) = 0
	at = Fn55503(m, b+60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	Fn8050(m, b+28)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto m
	}
	if q == 0 {
		goto y
	}
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if aw == 1 {
		goto x
	}
y:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto m
	}
	goto h
d:
	ar = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+56, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto b
i:
	ao = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = Fn55503(m, b+60)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto d
m:
	ay = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn8048(m, b+28)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto b
k:
	aV = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn53173(m, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn8033(m, b+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
	goto c
}
func Fn55474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, O, P, Q, s, R, f, t, w, x, y, S, n, T i
	var V, d, g, W, z, e, X, Y, Z, aa, ab, l, ac, ad, ae, A i
	var af, o, ag, q, r, ah, C, ai, D, aj, ak, c, al, E, F, G i
	var H, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, h, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, k, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, K, bf, bg, bh, bi, bj, bk j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ah, ap, at, az, aC, aE, aG, aI, aK, aR, aW, aY, a5
	L = m.G0
	b = L - 64
	m.G0 = b
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if N != 0 {
		goto e
	}
	O = i(*B(p.Add(a, v(u(l0))+8)))
	if O&1 == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Q = *I(p.Add(a, u(l2)))
	s = (P - Q) >> 2
	R = base.I32_div_u_s(s&65535, i(100))
	if 899 < u(s) {
		goto n
	}
	f = R
o:
	*I(p.Add(a, v(u(l0))+4)) = f
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(t))
	w = *I(p.Add(a, u(l2)))
	x = *I(p.Add(a, v(u(l2))+4))
	if w == x {
		goto f
	}
	y = 0
	if f == y {
		d = t
		g = y
		goto g
	}
	S = base.I32_div_u_s((x-w)>>2, f)
	d = f
	g = S
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	Fn53166(m, b+16, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = b + 8
	e = 0
p:
	if u(e) < u(d) {
		goto q
	}
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = X + g*d<<2
	Y = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+4)) = Y
	Fn55498(m, l0, l1, b+32, b+4, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+20))
	ab = *I(p.Add(a, v(u(b))+16))
	l = ab
r:
	if l != aa {
		goto s
	}
	*I(p.Add(a, v(u(b))+32)) = b + 16
	Fn53167(m, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	a9 = 0
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	m.G0 = b + 64
	return base.B2i32(ba != a9)
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if T == V {
		goto f
	}
	d = n
	g = n
	goto g
n:
	f = 8
	goto o
a:
	a7 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = b + 16
	Fn53167(m, b+60)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
c:
	return 0
q:
	ae = *I(p.Add(a, u(l2)))
	A = Fn53168(m, b+32, 0, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, v(u(b))+4)) = o
	if o == 0 {
		goto t
	}
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(i(1))))
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	*I(p.Add(a, v(u(b))+8)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	*I(p.Add(a, v(u(b))+12)) = r
	if r == 0 {
		goto u
	}
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(i(1))))
u:
	C = Fn9012(m, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	D = Fn8057(m, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = D
	c = Fn9012(m, 56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = D
	bc = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = bc
	bd = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = bd
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = e
	E = 2
	F = ae + e*g<<(uint(E)%32)
	*I(p.Add(a, v(u(c))+48)) = F + g<<(uint(E)%32)
	*I(p.Add(a, v(u(c))+44)) = F
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+36)) = l0
	G = 0
	*I(p.Add(a, v(u(c))+32)) = G
	*I(p.Add(a, v(u(c))+28)) = 23437
	be = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, v(u(c))+4)) = be
	*I(p.Add(a, v(u(b))+56)) = G
	K = 0
	*J(p.Add(a, v(u(b))+40)) = K
	*J(p.Add(a, v(u(b))+48)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	H = Fn9533(m, b+28, 0, 23438, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	if H == 0 {
		goto w
	}
	Fn8001(m, H, 476932)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto i
	}
	goto h
s:
	Fn59064(m, l, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = l + 12
	goto r
x:
	aI = Fn8048(m, b+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn8028(m, b+52)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+48))
	if h == 0 {
		goto j
	}
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if aM != 0 {
		goto j
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	m.T0[aO].(func(*base.Module, i))(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	Fn7929(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	aR = Fn8033(m, b+40)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn59063(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto k
	}
	Fn53175(m, b+16, b+4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto k
	}
	k = *I(p.Add(a, v(u(b))+12))
	if k == 0 {
		goto l
	}
	a0 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(i(-1))))
	if a0 != 0 {
		goto l
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	m.T0[a2].(func(*base.Module, i))(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	Fn7929(m, k)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
l:
	a5 = Fn8033(m, b+4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = e + 1
	goto p
b:
	aB = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn53173(m, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn8033(m, b+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn53174(m, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
v:
	ak = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, C, 4)
	a = m.M
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto b
w:
	*I(p.Add(a, v(u(b))+60)) = 0
	at = Fn55500(m, b+60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	Fn8050(m, b+28)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto m
	}
	if q == 0 {
		goto y
	}
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if aw == 1 {
		goto x
	}
y:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto m
	}
	goto h
d:
	ar = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+56, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto b
i:
	ao = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = Fn55500(m, b+60)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto d
m:
	ay = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn8048(m, b+28)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto b
k:
	aV = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn53173(m, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn8033(m, b+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
	goto c
}
func Fn55585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, c, ac, t, w, x, y, ad, ae, z, af, A, g, h, ag, C i
	var D, f, E, F, G, H, K, ah, q, L, N, ai, aj, O, ak, al i
	var P, am, an, ao, Q, d, ap, R, aq, ar, as, S, at, au, av, aw i
	var T, ax, ay, az, aA, k, r, U, V, aB, aC, l, aD, aE, aF, W i
	var n, o, aG, aH, aI, aJ, aK, aL, aM, aN, X, aO, aP, aQ, Y, aR i
	var aS, aT, e, aU, Z, aV, aW, aX i
	var aa, s, aY, aZ, a0, a1 j
	_, _, _ = aH, aK, aM
	ab = m.G0
	c = ab - 224
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = l1
	*I(p.Add(a, v(u(c))+212)) = l3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ac == 1 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, v(u(c))+208)) = t
	w = 9916788
	*I(p.Add(a, v(u(c))+204)) = w
	x = 22829
	*I(p.Add(a, v(u(c))+200)) = x
	f = w
	E = t
	F = x
	s = 0
	G = 0
g:
	*I(p.Add(a, v(u(c))+188)) = 0
	*I(p.Add(a, v(u(c))+176)) = F
	*J(p.Add(a, v(u(c))+168)) = s
	*I(p.Add(a, v(u(c))+180)) = f
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H != 0 {
		goto h
	}
	q = base.I32_wrap_i64(s)
i:
	L = l0 + 180
	N = Fn55577(m, L, l1, l3, E, c+168, c+188)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if P == 0 {
		goto k
	}
	m.T0[P].(func(*base.Module, i))(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+184)) = N
	ao = *I(p.Add(a, v(u(c))+188))
	if ao == 0 {
		e = N
		goto b
	}
	Q = 0
	*B(p.Add(a, v(u(c))+167)) = b(Q)
	*I(p.Add(a, v(u(c))+160)) = Q
	*I(p.Add(a, v(u(c))+20)) = 11163864
	*I(p.Add(a, v(u(c))+16)) = 23457
	d = Fn9012(m, 36)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = c + 216
	*I(p.Add(a, v(u(d))+28)) = c + 160
	*I(p.Add(a, v(u(d))+24)) = c + 188
	*I(p.Add(a, v(u(d))+20)) = c + 192
	*I(p.Add(a, v(u(d))+16)) = c + 208
	*I(p.Add(a, v(u(d))+12)) = c + 212
	*I(p.Add(a, v(u(d))+4)) = c + 184
	*I(p.Add(a, u(d))) = c + 220
	*I(p.Add(a, v(u(c))+8)) = d
	R = Fn55003(m, 100, 1800, 5, c+8, 0, c+167)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+184)) = R
	aw = *I(p.Add(a, v(u(c))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	if T == 0 {
		k = R
		goto n
	}
	ax = *I(p.Add(a, v(u(c))+8))
	m.T0[T].(func(*base.Module, i))(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto o
	}
	aA = *I(p.Add(a, v(u(c))+184))
	k = aA
n:
	r = i(*B(p.Add(a, v(u(c))+167)))
	if k != 0 {
		goto p
	}
	U = 0
	if r&1 == U {
		e = U
		goto b
	}
p:
	V = *I(p.Add(a, v(u(c))+220))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 37, 1))))
	if aB == 0 {
		goto q
	}
	W = r
	n = k
r:
	if n != 0 {
		e = n
		goto b
	}
	if W&1 == 0 {
		e = n
		goto b
	}
	o = Fn52838(m, c+8, 3, 11975)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	aH = Fn9639(m, o+4, 57787, 51)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto s
	}
	aM = Fn59015(m, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = 1815
	*I(p.Add(a, u(c))) = 265937
	Fn52178(m, X, 0, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = X
b:
	aU = *I(p.Add(a, v(u(c))+204))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	if Z == 0 {
		goto t
	}
	aV = *I(p.Add(a, v(u(c))+192))
	m.T0[Z].(func(*base.Module, i))(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto u
	}
t:
	m.G0 = c + 224
	return e
a:
	aP = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	if Y == 0 {
		goto v
	}
	aR = *I(p.Add(a, v(u(c))+192))
	m.T0[Y].(func(*base.Module, i))(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
c:
	return 0
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 68, 4)))
	switch ad + -1 {
	case 0:
		A = 2
		goto d
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
z:
	g = 5
e:
	*I(p.Add(a, v(u(c))+208)) = g
	*I(p.Add(a, v(u(c))+204)) = 9916788
	*I(p.Add(a, v(u(c))+200)) = 22829
	h = Fn9012(m, 12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l0
	*I(p.Add(a, v(u(c))+192)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = c + 216
	*I(p.Add(a, v(u(h))+4)) = c + 220
	C = 11163748
	*I(p.Add(a, v(u(c))+204)) = C
	D = 23456
	*I(p.Add(a, v(u(c))+200)) = D
	aa = *J(p.Add(a, v(u(c))+192))
	f = C
	E = g
	F = D
	s = aa
	G = base.I32_wrap_i64(aa)
	goto g
d:
	g = A
	goto e
A:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 11164184, 4)))
	A = af
	goto d
y:
	g = 4
	goto e
x:
	ae = *I(p.Add(a, v(u(y))+4))
	z = ae + -1
	if u(z) < 3 {
		goto A
	}
	goto z
h:
	K = m.T0[H].(func(*base.Module, i) i)(m, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+168)) = K
	q = K
	goto i
j:
	aj = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if O == 0 {
		goto B
	}
	m.T0[O].(func(*base.Module, i))(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto C
	}
B:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
C:
	m.ExcPending = 0
	m.G0 = c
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
m:
	ar = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if S == 0 {
		goto D
	}
	at = *I(p.Add(a, v(u(c))+8))
	m.T0[S].(func(*base.Module, i))(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto E
	}
D:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
E:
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
o:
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
q:
	aC = *I(p.Add(a, v(u(c))+208))
	l = Fn55578(m, L, V, aC, r&1, k, c+188)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+184)) = l
	if l != 0 {
		e = l
		goto b
	}
	aE = *I(p.Add(a, v(u(c))+188))
	if aE == 0 {
		e = l
		goto b
	}
	aF = i(*B(p.Add(a, v(u(c))+167)))
	W = aF
	n = 0
	goto r
s:
	aJ = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn59015(m, o)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Q, aJ, g, w, R, d, n, S, T, x, aK, aL, y, z, V, W i
	var X, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, Y, Z, aa i
	var e, aY, aZ, ab, a0, a1, a2, ac, A, C, a3, a4, a5, a6, a7, ad i
	var a8, a9, ae, ba, bb, bc, bd, be, D, bf, bg, af, bh, bi, bj, E i
	var bk, bl, bm, bn, bo, ag, bp, bq, o, br, bs, bt, bu, ah, bv, bw i
	var bx, by, bz, ai, bA, c, bB, aj, bC, bD, ak, q, bE, bF, F, bG i
	var bH, al, am, an, ao, G, h, J, k, ap, aq, ar, as, r, s, at i
	var au, bI, av, aw, ax, ay, K, bJ, az, L, N, aA, bK, bL, O, aB i
	var aC, l, bM, aD, bN, bO, bP, bQ, f, bR, aE, aF, P, t, bS, bT i
	var aG, aH, bU, bV, bW, bX, aI, bY i
	var bZ j
	Q = l4
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	d = l2 + l3*112
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	S = n * 12
	T = (S + 7) & -8
	bZ = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(R)+base.I64_extend_i32_u(T)) <= v(bZ) {
		y = w
		z = R
		goto e
	}
	x = Fn59052(m, l7, S)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	V = 0
j:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 28, 1))) = b(W)
	*I(p.Add(a, v(u(l6))+24)) = W
	*I(p.Add(a, v(u(l6))+20)) = V
	*I(p.Add(a, v(u(l6))+16)) = n
	*I(p.Add(a, v(u(l6))+12)) = l3
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	aM = Fn9478(m, X)
	a = m.M
	aN = Fn59051(m, l7, X, aM+1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, u(l6))) = aN
	*B(p.Add(a, v(u(l6))+4)) = b(Q)
	aP = i(*B(p.Add(a, v(u(d))+5)))
	if aP&4 == 0 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(l6))+12))
	if aQ == -1 {
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 444, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 304, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	Y = 2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aX+l3<<(uint(Y)%32)+base.B2i32(aS == 64)<<(uint(Y)%32))), 0, 4)))
	if Z == 0 {
		goto c
	}
	aa = 0
	e = Z + 32
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 168, 4)))
	ab = m.T0[aZ].(func(*base.Module, i) i)(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	a2 = *I(p.Add(a, u(ab)))
	if a1 == a2 {
		E = aa
		goto f
	}
	ac = 0
	A = ac
	C = ac
k:
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 168, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(a7+C)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 4)))
	ae = m.T0[a9].(func(*base.Module, i) i)(m, ad+4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 256, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 2 {
		E = A
		goto f
	}
	D = A + 1
	bf = *I(p.Add(a, u(e)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 168, 4)))
	af = m.T0[bg].(func(*base.Module, i) i)(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	bj = *I(p.Add(a, u(af)))
	if u(D) < u((bi-bj)>>2) {
		A = D
		C = C + 4
		goto k
	}
	E = D
f:
	bk = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 168, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bo+E<<2)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 20, 4)))
	o = m.T0[bq].(func(*base.Module, i) i)(m, ag+4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 124, 4)))
	m.T0[bt].(func(*base.Module, i, i))(m, g+8, o)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 29, 1))) = b(ah)
	if ah != 1 {
		ai = aa
		goto l
	}
	bv = *I(p.Add(a, u(o)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 124, 4)))
	m.T0[bw].(func(*base.Module, i, i))(m, g+8, o)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = i(*B(p.Add(a, v(u(g))+12)))
	if by == 0 {
		goto m
	}
	bz = *I(p.Add(a, v(u(g))+8))
	ai = bz
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 4))) = ai
c:
	if l5 == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l6))+8)) = 3
	bA = *I(p.Add(a, v(u(d))+4))
	f = bA
b:
	if n == 0 {
		goto g
	}
	if f&1024 != 0 {
		goto g
	}
	bR = *I(p.Add(a, v(u(l6))+20))
	aE = n
	aF = bR
	P = 0
	t = 9
o:
	bS = *I(p.Add(a, v(u(d))+52))
	Fn56307(m, l0, bS+P, aF+t+-9, Q)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l6))+20))
	aH = aG + t
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-1)), 0, 1))))
	if bU != 1 {
		goto p
	}
	bV = *I(p.Add(a, v(u(l6))+8))
	*I(p.Add(a, v(u(l6))+8)) = bV | 128
p:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bW != 1 {
		goto q
	}
	bX = *I(p.Add(a, v(u(l6))+8))
	*I(p.Add(a, v(u(l6))+8)) = bX | 512
q:
	aI = aE + -1
	if aI != 0 {
		aE = aI
		aF = aG
		P = P + 24
		t = t + 12
		goto o
	}
g:
	m.G0 = g + 16
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + T
	V = y + z
	goto j
i:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = aL
	goto e
a:
	return
m:
	Fn10997(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = *I(p.Add(a, v(u(d))+4))
	if c&128 == 0 {
		goto r
	}
	*I(p.Add(a, v(u(l6))+8)) = 32
	if c&16384 == 0 {
		f = c
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 372, 4)))
	if aj == 0 {
		f = c
		goto b
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	bD = *I(p.Add(a, v(u(d))+56))
	ak = aj
	q = bC + 40
s:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4)))
	bF = Fn9471(m, bE, bD)
	a = m.M
	if bF != 0 {
		goto t
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	*I(p.Add(a, v(u(l6))+24)) = bH
	al = *I(p.Add(a, u(F)))
	am = 303756
	an = *I(p.Add(a, v(u(F))+4))
	if an != 0 {
		goto u
	}
	av = 0
v:
	*B(p.Add(a, v(u(l6))+28)) = b(base.B2i32(av == 0))
	f = c
	goto b
r:
	if c&1024 == 0 {
		goto w
	}
	*I(p.Add(a, v(u(l6))+8)) = 64
	ax = 0
	ay = *I(p.Add(a, v(u(d))+52))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 2))))
	if K == ax {
		aC = ax
		goto x
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	az = K
	L = bJ
	N = 0
y:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	if bK == 0 {
		O = N
		goto z
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 136, 1))))
	O = N + (bL ^ 1)
z:
	aB = az + -1
	if aB != 0 {
		az = aB
		L = L + 4
		N = O
		goto y
	}
	aC = O
x:
	l = *I(p.Add(a, v(u(l6))+20))
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 10, 1))) = b(bM)
	*I(p.Add(a, v(u(l))+4)) = 0
	*I(p.Add(a, u(l))) = K - aC
	aD = *I(p.Add(a, u(ay)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 136, 1))))
	if bN != 0 {
		goto h
	}
	bO = *I(p.Add(a, v(u(aD))+132))
	if bO == 0 {
		goto h
	}
	bP = 1
	*B(p.Add(a, v(u(l))+8)) = b(bP)
	f = c
	goto b
t:
	aw = ak + -1
	if aw != 0 {
		ak = aw
		q = q + 112
		goto s
	}
	f = c
	goto b
u:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if ao != 0 {
		goto A
	}
	at = am
	au = 0
B:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	av = au - bI
	goto v
A:
	G = al + 1
	h = am
	J = an + -1
	k = ao
C:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if k&255 != ap {
		r = h
		s = k
		goto d
	}
	if ap == 0 {
		r = h
		s = k
		goto d
	}
	if J == 0 {
		r = h
		s = k
		goto d
	}
	aq = 1
	ar = h + aq
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if as != 0 {
		G = G + aq
		h = ar
		J = J + -1
		k = as
		goto C
	}
	r = ar
	s = 0
d:
	at = r
	au = s & 255
	goto B
w:
	*I(p.Add(a, v(u(l6))+8)) = c << 1 & 2
	f = c
	goto b
h:
	bQ = 0
	*B(p.Add(a, v(u(l))+8)) = b(bQ)
	f = c
	goto b
}
func Fn56614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var E u
	a := m.M
	var a5, b, F, a6, aa, a7, a8, a9, e, ab, r, G, ba, bb, bc, bd i
	var be, q, ac, bf, ad, bg, bh, ae, bi, af, s, K, c, L, bj, bk i
	var bl, bm, bn, bo, bp, ag, t, N, bq, br, bs, bt, ah, bu, bv, ai i
	var w, aj, bw, bx, ak, by, bz, d, bA, bB, al, O, bC, am, bD, an i
	var P, ao, Q, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, R, ap, x, g, aq, ar, y, as, at, au, av, aw, S, bP j
	var ax, ay, az, bQ, bR, T, aA, f, l, aB, aC, z, aD, aE, aF, aG j
	var aH, V, bS, aI, aJ, aK, W, aL, n, aM, aN, A, aO, aP, aQ, aR j
	var aS, X, bT, aT, aU, bU, bV, Y, aV, C, o, aW, aX, D, aY, aZ j
	var a0, a1, a2, Z, bW, a3, a4 j
	_, _, _, _, _, _, _, _ = a9, be, bj, bn, bp, bs, bG, bK
	a5 = m.G0
	b = a5 - 128
	m.G0 = b
	bN = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	bO = j(*U(p.Add(a, u(l1))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, b+104, F+16, b+127)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = b + 80
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	ap = 0
	x = bN + bO*1048577 ^ 1653893711
	g = 32
	aq = j(v(x) >> (uint(g) % 64))
	ar = j(v(R) >> (uint(g) % 64))
	y = 4294967295
	as = x & y
	at = R & y
	au = as * at
	av = j(v(au)>>(uint(g)%64)) + as*ar
	aw = av&y + aq*at
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8))) = ap*R + ap*x + aq*ar + j(v(av)>>(uint(g)%64)) + j(v(aw)>>(uint(g)%64))
	*J(p.Add(a, u(aa))) = aw<<(uint(g)%64) | au&y
	S = *J(p.Add(a, v(u(b))+104))
	bP = *J(p.Add(a, v(u(b))+88))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	a9 = base.AtomicFence(m)
	ax = x - S*bP
	if v(ax) < v(S) {
		goto e
	}
	ay = S
f:
	e = a8 + (a7+-1)&base.I32_wrap_i64(ax-ay)*72
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if ab < 1 {
		goto g
	}
	r = ab
h:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(r), base.Ui32(r+-1)))
	if G == r {
		goto i
	}
	if 0 < G {
		r = G
		goto h
	}
g:
	az = base.I64_extend_i32_u(i(501420)) | 3921305141248
	*J(p.Add(a, v(u(b))+72)) = az
	*J(p.Add(a, v(u(b))+104)) = az
	Fn58609(m, e, 0, b+72)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
j:
	bQ = j(*U(p.Add(a, v(u(l1))+4)))
	bR = j(*U(p.Add(a, u(l1))))
	q = *I(p.Add(a, v(u(l0))+252))
	ac = q + 16
	Fn52871(m, b+104, ac, b+127)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ad = b + 48
	T = *J(p.Add(a, v(u(b))+112))
	aA = 0
	f = bQ + bR*1048577 ^ 1653893711
	l = 32
	aB = j(v(f) >> (uint(l) % 64))
	aC = j(v(T) >> (uint(l) % 64))
	z = 4294967295
	aD = f & z
	aE = T & z
	aF = aD * aE
	aG = j(v(aF)>>(uint(l)%64)) + aD*aC
	aH = aG&z + aB*aE
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = aA*T + aA*f + aB*aC + j(v(aG)>>(uint(l)%64)) + j(v(aH)>>(uint(l)%64))
	*J(p.Add(a, u(ad))) = aH<<(uint(l)%64) | aF&z
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	bh = *I(p.Add(a, v(u(q))+44))
	V = *J(p.Add(a, v(u(b))+104))
	bS = *J(p.Add(a, v(u(b))+56))
	aI = f - V*bS
	if v(aI) < v(V) {
		goto k
	}
	aJ = V
l:
	ae = bg + (bh+-1)&base.I32_wrap_i64(aI-aJ)*72
	if ae != e {
		goto m
	}
	w = e
n:
	bU = j(*U(p.Add(a, v(u(l1))+4)))
	bV = j(*U(p.Add(a, u(l1))))
	aj = *I(p.Add(a, v(u(l0))+252))
	Fn52871(m, b+104, aj+16, b+127)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Y = *J(p.Add(a, v(u(b))+112))
	aV = 0
	C = bU + bV*1048577 ^ 1653893711
	o = 32
	aW = j(v(C) >> (uint(o) % 64))
	aX = j(v(Y) >> (uint(o) % 64))
	D = 4294967295
	aY = C & D
	aZ = Y & D
	a0 = aY * aZ
	a1 = j(v(a0)>>(uint(o)%64)) + aY*aX
	a2 = a1&D + aW*aZ
	*J(p.Add(a, v(u(b))+8)) = aV*Y + aV*C + aW*aX + j(v(a1)>>(uint(o)%64)) + j(v(a2)>>(uint(o)%64))
	*J(p.Add(a, u(b))) = a2<<(uint(o)%64) | a0&D
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	Z = *J(p.Add(a, v(u(b))+104))
	bW = *J(p.Add(a, v(u(b))+8))
	a3 = C - Z*bW
	if v(a3) < v(Z) {
		goto o
	}
	a4 = Z
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bx+base.I32_wrap_i64(a3-a4)<<2)), 0, 4)))
	if ak == 0 {
		P = 0
		goto b
	}
	by = *I(p.Add(a, v(u(l1))+4))
	bz = *I(p.Add(a, u(l1)))
	d = ak
q:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bA != bz {
		goto r
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if bB == by {
		goto s
	}
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if al != 0 {
		d = al
		goto q
	}
	P = 0
b:
	if l2 != 0 {
		goto t
	}
	ao = 0
u:
	Q = ao
c:
	bE = m.G1
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+376)), 0, 4)))
	bG = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, w, i(20), 4))), base.Ui32(bF)))
	bH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(i(1))))
	if bH|268435456 != -1 {
		goto v
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	Fn57688(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bL + 1
v:
	m.G0 = b + 128
	return Q
a:
	return 0
i:
	bb = 913
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 50, 2))) = h(bb)
	*I(p.Add(a, v(u(e))+40)) = 501420
	bc = m.G1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+376)), 0, 4)))
	be = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(bd)))
	goto j
e:
	ay = 0
	goto f
m:
	aK = base.I64_extend_i32_u(i(501319)) | 597000454144
	bi = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bi+376)), 0, 4)))
	K = e
	L = ae
	s = K
	c = L
w:
	bj = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, s, i(20), 4))), base.Ui32(af)))
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(i(1))))
	if bk|268435456 != -1 {
		goto x
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn57688(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = 0
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = bo + 1
x:
	bp = base.AtomicFence(m)
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ag < 1 {
		goto y
	}
	t = ag
z:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(t), base.Ui32(t+-1)))
	if N == t {
		goto A
	}
	if 0 < N {
		t = N
		goto z
	}
y:
	*J(p.Add(a, v(u(b))+40)) = aK
	*J(p.Add(a, v(u(b))+104)) = aK
	Fn58609(m, c, 0, b+40)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
B:
	Fn52871(m, b+104, ac, b+127)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ah = b + 16
	W = *J(p.Add(a, v(u(b))+112))
	aL = 0
	n = 32
	aM = j(v(f) >> (uint(n) % 64))
	aN = j(v(W) >> (uint(n) % 64))
	A = 4294967295
	aO = f & A
	aP = W & A
	aQ = aO * aP
	aR = j(v(aQ)>>(uint(n)%64)) + aO*aN
	aS = aR&A + aM*aP
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8))) = aL*W + aL*f + aM*aN + j(v(aR)>>(uint(n)%64)) + j(v(aS)>>(uint(n)%64))
	*J(p.Add(a, u(ah))) = aS<<(uint(n)%64) | aQ&A
	bu = *I(p.Add(a, v(u(q))+48))
	bv = *I(p.Add(a, v(u(q))+44))
	X = *J(p.Add(a, v(u(b))+104))
	bT = *J(p.Add(a, v(u(b))+24))
	aT = f - X*bT
	if v(aT) < v(X) {
		goto C
	}
	aU = X
D:
	ai = bu + (bv+-1)&base.I32_wrap_i64(aT-aU)*72
	if ai != c {
		K = c
		L = ai
		s = K
		c = L
		goto w
	}
	w = c
	goto n
k:
	aJ = 0
	goto l
A:
	br = 139
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 2))) = h(br)
	*I(p.Add(a, v(u(c))+40)) = 501319
	bs = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(af)))
	goto B
C:
	aU = 0
	goto D
E:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a4 = 0
	goto p
s:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if u(O+-1) < 2 {
		goto d
	}
	if O == 5 {
		goto d
	}
	if O == 0 {
		goto E
	}
	Fn58989(m, 1434845, 501420, 867)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9112, 4)))
	if u(d) < u(am) {
		Q = d
		goto c
	}
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 14870628, 4)))
	an = 112
	if u(am+bD*an+an) <= u(d) {
		Q = d
		goto c
	}
	P = d
	goto b
t:
	ao = P
	goto u
}
func Fn57669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, c, l, n, t, w, N, O, P, Q, R, S, x, y, T, V i
	var W, X, Y, Z, z, A, aa, ab, ac, ad, ae, af, ag, az, aA, aB i
	var C, aC, ah, aD, aE, aF, aG, aH, aI, D, ai, aj, o, ak, al, am i
	var e, E, aJ, aK, aL, aM, aN, F, aO, an, aP, ao, q, aQ, aR, aS i
	var ap, aT, aU, aV, aW, aq, aX, ar, as, f, r, s, aY, aZ, a0, at i
	var g, a1, a2, a3, a4, a5, a6, a7, G, a8, au, a9, ba, bb, bc, bd i
	var be, av, H, K, h, L, bf, bg, aw, bh, bi, ax, bj, bk, bl, d i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv j
	_, _, _, _, _, _, _ = aD, aF, aH, aR, a9, bb, bd
	ay = m.G0
	c = ay - 272
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = l0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	t = l2
	w = 11179381
	N = 3
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if O != P {
		goto h
	}
	Q = 1
	R = N + -1
	if R != 0 {
		t = t + Q
		w = w + Q
		N = R
		goto g
	}
	S = 0
i:
	if S == 0 {
		D = 0
		goto e
	}
	x = l2
	y = 11179377
	T = 3
j:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if V != W {
		goto k
	}
	X = 1
	Y = T + -1
	if Y != 0 {
		x = x + X
		y = y + X
		T = Y
		goto j
	}
	Z = 0
l:
	if Z != 0 {
		goto m
	}
	D = 1
e:
	ai = 0
	*I(p.Add(a, v(u(c))+112)) = ai
	if l3 == ai {
		goto n
	}
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = aj
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 4)))
	ak = 24
	al = 65280
	am = 8
	e = o<<(uint(ak)%32) | o&al<<(uint(am)%32) | (i(u(o)>>(uint(am)%32))&al | i(u(o)>>(uint(ak)%32)))
	E = l2 + 7
	switch D {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	aU = i(*B(p.Add(a, v(u(l2))+9)))
	aV = i(*B(p.Add(a, v(u(l2))+8)))
	aW = i(*B(p.Add(a, v(u(l2))+7)))
	aq = 0
	Fn57666(m, e, aq, c+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(c))+112))
	if ar == 0 {
		d = aq
		goto b
	}
	if (aV|aW|aU|aT)&255 != 0 {
		goto q
	}
	as = l2 + 11
r:
	f = as
	r = ar
c:
	*I(p.Add(a, v(u(l1))+8)) = e
	s = 0
	aY = Fn52392(m, f, 64, c, r, 32, 2, s, s, s)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+112))
	Fn9058(m, a0)
	a = m.M
	if aY != -1 {
		g = f
		goto f
	}
	d = s
b:
	m.G0 = c + 272
	return d
d:
	d = 0
	goto b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = O - P
	goto i
m:
	z = l2
	A = 11179342
	aa = 3
t:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ab != ac {
		goto u
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		z = z + ad
		A = A + ad
		aa = ae
		goto t
	}
	af = 0
v:
	if af != 0 {
		goto w
	}
	D = 2
	goto e
k:
	Z = V - W
	goto l
w:
	ag = 1
	az = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if az != ag {
		goto x
	}
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 154, 1))))
	if aB != 1 {
		d = ag
		goto b
	}
x:
	C = Fn52838(m, c+116, 1, 12662)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150416
	ah = C + 4
	aD = Fn9639(m, ah, 1409484, 41)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9639(m, ah, 1502714, 32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn59015(m, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
u:
	af = ab - ac
	goto v
f:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 67, 1))))
	a2 = i(*B(p.Add(a, v(u(g))+66)))
	a3 = i(*B(p.Add(a, v(u(g))+65)))
	a4 = i(*B(p.Add(a, v(u(g))+64)))
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, c, 64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a3<<16|a4<<24|a2<<8|a1 == a6 {
		goto y
	}
	G = Fn52838(m, c+116, 1, 12664)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11150416
	au = G + 4
	a9 = Fn9639(m, au, 1409484, 41)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn9639(m, au, 1507739, 48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn59015(m, G)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
n:
	at = l2 + 43
	base.MemoryCopy(m, c, at, i(64))
	g = at
	goto f
p:
	aP = 0
	*B(p.Add(a, v(u(c))+100)) = b(aP)
	base.MemoryCopy(m, c+64, E, i(36))
	ao = l2 + 43
	if e != 0 {
		goto z
	}
	q = Fn9060(m, 1, 32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	bm = *J(p.Add(a, base.MemoryEA(m, 0, 11179360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, 0, 11179368, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = bn
	*I(p.Add(a, v(u(c))+112)) = q
	f = ao
	r = q
	goto c
o:
	aJ = 0
	*B(p.Add(a, v(u(c))+100)) = b(aJ)
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	aL = i(*B(p.Add(a, v(u(l2))+7)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	if aK|aL|aM|aN != 0 {
		goto A
	}
	F = l2 + 11
B:
	base.MemoryCopy(m, c+64, F, i(36))
	Fn57666(m, e, c+64, c+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(c))+112))
	if an == 0 {
		d = aj
		goto b
	}
	f = F + 36
	r = an
	goto c
A:
	F = E
	goto B
z:
	Fn57666(m, e, c+64, c+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(c))+112))
	if ap != 0 {
		f = ao
		r = ap
		goto c
	}
	goto d
q:
	as = E
	goto r
y:
	bo = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bo
	av = 8
	bp = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+av)), 0, 8))) = bp
	H = 24
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+H)), 0, 8))) = bq
	K = 16
	br = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+K)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+H)), 0, 8))) = bs
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+K)), 0, 8))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+av)), 0, 8))) = bu
	bv = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = bv
	h = 1
	if l3 == 0 {
		d = h
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bf = *I(p.Add(a, k[27]))
	if u(L) <= u(bf) {
		aw = L
		goto C
	}
	*I(p.Add(a, k[27])) = L
	base.MemoryCopy(m, i(18424880), c+64, i(36))
	bg = *I(p.Add(a, v(u(l1))+8))
	aw = bg
C:
	if aw != 0 {
		d = h
		goto b
	}
	bh = *I(p.Add(a, v(u(c))+268))
	if bh == -1 {
		d = h
		goto b
	}
	bi = 0
	ax = *I(p.Add(a, k[28]))
	if ax == bi {
		goto D
	}
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ax, i(0), 4)))))
	if bj&-2 == 2 {
		d = h
		goto b
	}
D:
	Fn22735(m, 18424920, c+268)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = h
	goto b
s:
	return 0
}
func Fn57799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, at, au, n, av, aw, ax, ay, az, Q, aA, R, S, aB, y, d i
	var o, aC, aD, T, aE, q, z, f, A, aF, aG, aH, aI, aJ, aK, aL i
	var aM, V, h, W, C, aN, aO, r, D, X, Y, E, aP, aQ, F, G i
	var c, Z, aa, K, ab, s, t, ac, aR, aS, e, aT, aU, aV, aW, g i
	var ad, aX, ae, aY, L, w, aZ, a0, af, N, a1, a2, a3, a4, ag, a5 i
	var a6, ah, a7, a8, a9, ba, bb, O, bc, bd, ai, be, P, aj, bf, ak i
	var al, bg, k, am, bh, bi, bj, bk, bl, bm, bn, bo, bp, an, ao, bq i
	var br, ap, aq, bs, bt, bu, bv, ar, x, bw, bx, by, as, bz, bA, bB i
	var bC i
	var bD j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	Fn57794(m, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4)))
	*J(p.Add(a, v(u(l0))+72)) = 0
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 4))) = n
	*I(p.Add(a, v(u(l0))+60)) = au
	*I(p.Add(a, v(u(l))+8)) = n
	if l1 == n {
		goto j
	}
	Fn57792(m, 0, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 92, 4)))
	y = n
	d = ax
k:
	*I(p.Add(a, v(u(l0))+52)) = d
	*B(p.Add(a, v(u(l0))+37)) = b(y)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	aC = i(*B(p.Add(a, v(u(l0))+36)))
	if aC != 1 {
		goto l
	}
	if o == 0 {
		goto m
	}
	Fn58989(m, 1425443, 506371, 1115)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 44, 4)))
	Q = Fn58323(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8))) = 0
	R = 0
	S = Fn57793(m, Q, l, l2, R, 14862352, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = l0
	y = 1
	d = S
	goto k
b:
	*B(p.Add(a, v(u(l0))+84)) = b(aq)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if bs != 1 {
		goto n
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if bt != 0 {
		goto o
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if bu != 0 {
		goto p
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 1))))
	if bv != 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+92)) = 2
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 90, 1))) = b(ar)
	x = *I(p.Add(a, v(u(d))+68))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 204, 1))) = b(ar)
	bw = *I(p.Add(a, v(u(x))+4))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 32, 1))))
	if bx&64 != 0 {
		as = 8
		goto r
	}
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 244, 1))) = b(by)
	as = 256
r:
	*I(p.Add(a, v(u(l0))+56)) = x + as
	return l0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = 3
	ap = 1
	*B(p.Add(a, v(u(d))+53)) = b(ap)
	aq = ap
	goto b
d:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 53, 1))))
	aq = br
	goto b
e:
	bf = *I(p.Add(a, v(u(l0))+60))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	if ak == 0 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 100, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	k = bg
	am = ak
s:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+41)), 0, 1))))
	if bh&32 == 0 {
		goto t
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 68, 4)))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+bk*40)), 13, 1))))
	if bl&4 == 0 {
		goto g
	}
u:
	ao = 1
v:
	*I(p.Add(a, v(u(l0))+88)) = aj | (ao ^ 1)
	bq = i(*B(p.Add(a, v(u(l0))+37)))
	if bq != 0 {
		goto c
	}
	goto d
w:
	*I(p.Add(a, v(u(l0))+64)) = c
	P = c
	aj = 2
	goto e
x:
	Fn58989(m, 1425553, 506371, 1116)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = 0
	*I(p.Add(a, v(u(l0))+88)) = ai
	if y == ai {
		goto d
	}
	goto c
l:
	if o == 0 {
		goto x
	}
	T = *I(p.Add(a, v(u(l0))+120))
	aE = *I(p.Add(a, v(u(l0))+60))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 100, 4)))
	z = 0
	f = o
	A = 43
y:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57795(m, T, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	Fn57795(m, T, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(f))+40))
	Fn57792(m, 0, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(f))+40))
	Fn57834(m, 1, q, l0+72, 0, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = A + 96
	h = z + 1
	W = *I(p.Add(a, v(u(f))+8))
	if W != 0 {
		z = h
		f = W
		A = V
		goto y
	}
	C = A + 89
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	Y = V & -24
	bD = j(*U(p.Add(a, v(u(D))+28)))
	if v(base.I64_extend_i32_u(X)+base.I64_extend_i32_u(Y)) <= v(bD) {
		F = D
		G = X
		goto z
	}
	E = Fn59052(m, r, C)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if E == 0 {
		c = aN
		goto A
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	F = E
	G = aQ
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = G + Y
	c = F + G
A:
	if C == 0 {
		goto B
	}
	base.MemoryFill(m, c, i(0), C)
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 36
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	Z = 0
	*I(p.Add(a, v(u(c))+4)) = Z
	*I(p.Add(a, u(c))) = r
	if h == Z {
		goto w
	}
	aa = h
	K = c + 124
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = r
	ab = aa + -1
	if ab != 0 {
		aa = ab
		K = K + 96
		goto C
	}
	*I(p.Add(a, v(u(l0))+64)) = c
	s = 0
	t = o
	ac = 2
D:
	aR = *I(p.Add(a, v(u(l0))+64))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 28, 4)))
	e = aS + s*96
	aT = *I(p.Add(a, v(u(l0))+60))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 64, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 84, 4)))
	g = aU + aW*24
	ad = -1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	ae = aX & 1023
	if ae == 0 {
		N = ad
		goto h
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	L = 0
	w = aY
E:
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))))
	if aZ&4095 != 0 {
		goto i
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if a0 != g {
		goto i
	}
	N = L
h:
	Fn53995(m, e, N, q)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	ag = a3&-256 | a4
	*I(p.Add(a, v(u(e))+44)) = ag
	a5 = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(e))+40)) = a5
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 2))))
	ah = a6<<8 | ag&-16776961
	*I(p.Add(a, v(u(e))+44)) = ah
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, v(u(e))+44)) = ah&-520093697 | a7&520093696
	a8 = *I(p.Add(a, v(u(l0))+60))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 48, 4)))
	ba = Fn53940(m, g, a9&1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto F
	}
	O = 0
G:
	bc = *I(p.Add(a, v(u(t))+8))
	if z+0 != s {
		s = s + 1
		t = bc
		ac = O
		goto D
	}
	bd = *I(p.Add(a, v(u(l0))+64))
	P = bd
	aj = O
	goto e
H:
	N = ad
	goto h
i:
	af = L + 1
	if ae != af {
		L = af
		w = w + 12
		goto E
	}
	goto H
F:
	O = ac
	goto G
f:
	ao = 0
	goto v
g:
	an = am + -1
	if an != 0 {
		k = k + 96
		am = an
		goto s
	}
	goto f
t:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 60, 4)))
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm+bn*12)), 0, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 13, 1))))
	if bp&4 != 0 {
		goto u
	}
	goto g
q:
	Fn58989(m, 383121, 506371, 1135)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 203159, 506371, 1134)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 383180, 506371, 1133)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1076379, 506371, 1132)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aR, c, E, q, G, aS, Z, r, l, s, H, aa, ab, J, aT, K i
	var L, N, aU, O, ac, ad, P, t, w, n, x, y, Q, z, ae, af i
	var ag, ah, ai, aj, A, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, h i
	var a5, ak, a6, a7, a8, a9, ba, bb, bc, bd, al, R, am, g, an, be i
	var bf, ao, ap, e, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, S, T i
	var bq, br, bs, bt, k, bu, aq, bv, bw, bx, by, bz, bA, U, ar, bB i
	var bC, as, o, at, C, V, au, av, aw, ax, W, ay, X, Y, az, aA i
	var aB, aC, aD, aE, b i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO d
	var aP, aQ f
	var bD j
	_, _, _, _, _, _, _, _, _, _, _ = aW, aZ, a6, a8, ba, bc, be, bv, bx, bz, bB
	aR = m.G0
	c = aR - 160
	m.G0 = c
	switch l0 + -1 {
	case 0, 1:
		goto m
	default:
	case 4:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11, 12:
		goto e
	case 13, 14, 15:
		goto r
	}
	h = Fn52838(m, c, 1, 12746)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4))) = 376
	*I(p.Add(a, v(u(h))+152)) = 510212
	*I(p.Add(a, u(h))) = 11200404
	ak = h + 4
	a6 = Fn9639(m, ak, 1515296, 25)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto g
	}
	a8 = Fn8123(m, ak, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	bc = Fn59017(m, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 160
	return b
s:
	if u(o) < u(W) {
		goto t
	}
	aE = n
u:
	b = aE
	goto b
d:
	b = 0
	goto b
h:
	if y == 0 {
		aw = x
		goto v
	}
	C = x
	V = y
w:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if au == 48 {
		goto x
	}
	if au != 43 {
		ax = C
		W = V
		goto y
	}
x:
	av = V + -1
	if av != 0 {
		C = C + 1
		V = av
		goto w
	}
	aw = x + y
v:
	ax = aw
	W = 0
y:
	if o != W {
		goto s
	}
	if o == 0 {
		goto d
	}
	ay = o
	X = at
	Y = ax
z:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if az != aA {
		goto A
	}
	aB = 1
	aC = ay + -1
	if aC != 0 {
		ay = aC
		X = X + aB
		Y = Y + aB
		goto z
	}
	goto d
i:
	o = 0
	at = as
	goto h
B:
	bB = Fn59017(m, k)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if l2 != 0 {
		goto C
	}
	ar = 0 - U
D:
	b = ar
	goto b
e:
	ao = 16
	ap = i(u(l1)>>(uint(ao)%32)) & 32767
	e = Fn52007(m, ap, ao)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if e == 0 {
		goto E
	}
	if l1&255 != 254 {
		S = l4
		T = l6
		goto k
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	if bh != 1 {
		S = l4
		T = l6
		goto k
	}
	bi = *I(p.Add(a, v(u(e))+108))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 24, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i, i) i)(m, e, l3, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(e))+108))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 24, 4)))
	bo = m.T0[bn].(func(*base.Module, i, i, i) i)(m, e, l5, l6)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	S = bk
	T = bo
k:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 12, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i, i, i) i)(m, e, l3, S, l5, T)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	U = bs
	goto j
F:
	be = Fn59015(m, A)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
r:
	al = 0
	if u(l4) < 8 {
		g = al
		goto c
	}
	if u(l6) < 8 {
		g = al
		goto c
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_gt(aH, aI) != 0 {
		goto f
	}
	R = -1
	if base.F64_gt(aI, aH) != 0 {
		g = R
		goto c
	}
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_gt(aJ, aK) != 0 {
		goto f
	}
	if base.F64_gt(aK, aJ) != 0 {
		g = R
		goto c
	}
	aL = *D(p.Add(a, v(u(l3))+8))
	aM = *D(p.Add(a, v(u(l5))+8))
	if base.F64_gt(aL, aM) != 0 {
		goto f
	}
	if base.F64_gt(aM, aL) != 0 {
		g = R
		goto c
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 8)))
	if base.F64_gt(aN, aO) != 0 {
		g = 1
		goto c
	}
	if base.F64_gt(aO, aN) != 0 {
		goto G
	}
	am = 0
H:
	g = am
c:
	an = g
I:
	b = an
	goto b
m:
	a1 = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, l3, l4, l5, l6)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	U = a3
	goto j
n:
	if l1&1024 == 0 {
		goto e
	}
	A = Fn52838(m, c, 1, 12745)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150416
	aW = Fn9639(m, A+4, 1504068, 56)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto J
	}
	goto F
o:
	aP = *F(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aQ = *F(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if base.F32_gt(aP, aQ) == 0 {
		goto K
	}
	if l2 != 0 {
		goto L
	}
	ai = -1
M:
	b = ai
	goto b
p:
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_gt(aF, aG) == 0 {
		goto N
	}
	if l2 != 0 {
		goto O
	}
	ag = -1
P:
	b = ag
	goto b
q:
	E = 0
	if l4 == E {
		r = E
		l = l3
		goto l
	}
	q = l3
	G = l4
Q:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aS == 32 {
		goto R
	}
	r = G
	l = q
l:
	if l6 == 0 {
		J = l5
		goto S
	}
	s = l5
	H = l6
T:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aa != 32 {
		K = aa
		L = s
		N = H
		goto U
	}
	ab = H + -1
	if ab != 0 {
		s = s + 1
		H = ab
		goto T
	}
	J = l5 + l6
S:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	K = aT
	L = J
	N = 0
U:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aU != 45 {
		goto V
	}
	if l2 != 0 {
		goto W
	}
	O = 1
X:
	if K&255 != 45 {
		b = O
		goto b
	}
	ac = -1
	ad = 1
	t = r + ac
	w = l + ad
	n = O
	x = L + ad
	y = N + ac
Y:
	if t == 0 {
		as = w
		goto i
	}
	Q = t
	z = w
Z:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ae == 48 {
		goto aa
	}
	if ae != 43 {
		o = Q
		at = z
		goto h
	}
aa:
	af = Q + -1
	if af != 0 {
		Q = af
		z = z + 1
		goto Z
	}
	as = w + t
	goto i
ab:
	r = E
	l = l3 + l4
	goto l
R:
	Z = G + -1
	if Z != 0 {
		q = q + 1
		G = Z
		goto Q
	}
	goto ab
V:
	if l2 != 0 {
		goto ac
	}
	P = -1
ad:
	if K&255 == 45 {
		b = P
		goto b
	}
	t = r
	w = l
	n = P
	x = L
	y = N
	goto Y
W:
	O = -1
	goto X
ac:
	P = 1
	goto ad
N:
	if base.F64_gt(aG, aF) == 0 {
		goto d
	}
	if l2 != 0 {
		goto ae
	}
	ah = 1
af:
	b = ah
	goto b
O:
	ag = 1
	goto P
ae:
	ah = -1
	goto af
K:
	if base.F32_gt(aQ, aP) == 0 {
		goto d
	}
	if l2 != 0 {
		goto ag
	}
	aj = 1
ah:
	b = aj
	goto b
L:
	ai = 1
	goto M
ag:
	aj = -1
	goto ah
a:
	return 0
J:
	aY = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = Fn59015(m, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = c
	ba = Fn59017(m, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 1
	goto I
G:
	am = -1
	goto H
E:
	k = Fn52838(m, c, 1, 12744)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4))) = 114
	*I(p.Add(a, v(u(k))+152)) = 510212
	*I(p.Add(a, u(k))) = 11200404
	aq = k + 4
	bv = Fn9639(m, aq, 1516771, 33)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto ai
	}
	bx = Fn8119(m, aq, ap)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		goto B
	}
ai:
	m.ExcPending = 0
	m.G0 = c
	bz = Fn59017(m, k)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ar = U
	goto D
A:
	if u(aA) < u(az) {
		goto aj
	}
	aD = 0 - n
ak:
	b = aD
	goto b
aj:
	aD = n
	goto ak
t:
	aE = 0 - n
	goto u
}
func Fn58374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, c, A, aj, ak, C, f, D, al, am, E, an, F, G, ao, ap i
	var aq, d, t, g, K, L, ar, as, at, N, O, au, av, aw, ax, k i
	var ay, az, P, aA, Q, aB, R, aC, aD, w, aE, aF, T, aG, V, aH i
	var W, X, aI, aJ, n, aK, Y, Z, aL, aa, aM, aN, x, aO, aP, aQ i
	var y, aR, ab, ac, aS, ad, aT, o, aU, q, z, r, s, aV, ae, aW i
	var aX, aY, aZ, a0, a1, a2, af i
	var l, e, ag, a3, a4, a5, a6, ah, a7 j
	_, _, _, _, _, _ = al, ao, ar, au, aZ, a1
	ai = m.G0
	c = ai - 1584
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ak = Fn9471(m, l1, aj)
	a = m.M
	if ak != 0 {
		af = 1500
		goto g
	}
	C = c + 32
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	D = c + 44
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = l
	*I(p.Add(a, v(u(c))+28)) = D
	al = 36
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	E = 1
	an = am + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(an))
	F = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	G = c + 588
	*I(p.Add(a, u(F))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = l
	*I(p.Add(a, v(u(c))+572)) = G
	ao = 580
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	aq = ap + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(aq))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
	d = c + 24
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	K = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	L = c + 588
	*I(p.Add(a, v(u(d))+548)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	*I(p.Add(a, u(K))) = L
	ar = 556
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	at = as + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(at))
	*J(p.Add(a, u(d))) = e
	N = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	O = c + 44
	*I(p.Add(a, v(u(d))+4)) = O
	*I(p.Add(a, u(N))) = O
	au = 12
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aw = av + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aw))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	base.MemoryFill(m, c+1168, i(0), i(63))
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1240)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1232, 8))) = ag
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 1))) = b(ax)
	base.MemoryFill(m, c+1264, i(0), i(56))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1300, 4))) = 3
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1308, 4))) = k
	*B(p.Add(a, v(u(c))+1260)) = b(k)
	*J(p.Add(a, v(u(c))+1252)) = 4294967296
	*I(p.Add(a, v(u(c))+1264)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1316, 8))) = 0
	*I(p.Add(a, v(u(c))+1244)) = k
	*I(p.Add(a, v(u(c))+1276)) = k
	ay = *I(p.Add(a, v(u(l0))+20))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 49, 1))))
	if az&128 == k {
		goto h
	}
	*I(p.Add(a, v(u(c))+1164)) = 565
	*I(p.Add(a, v(u(c))+1160)) = 338747
	a3 = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+16)) = a3
	P = 0
	Fn54362(m, P, l0, c+1168, P, c+16, c+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	R = 0
	*I(p.Add(a, v(u(c))+1304)) = R
	*B(p.Add(a, v(u(c))+1260)) = b(R)
	*I(p.Add(a, v(u(c))+1296)) = 3
j:
	aC = *I(p.Add(a, v(u(c))+1184))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 184, 4)))
	w = Fn57748(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	T = (aF + -1) & w
	switch T + -99 {
	case 0, 2:
		goto c
	case 1:
		n = w
		goto d
	default:
	}
	switch T + -112 {
	case 0, 4:
		goto c
	default:
		n = w
	}
d:
	aK = *I(p.Add(a, v(u(c))+1308))
	Fn9058(m, aK)
	a = m.M
	Y = 0
	*I(p.Add(a, v(u(c))+1308)) = Y
	Z = *I(p.Add(a, v(u(c))+1244))
	if Z == Y {
		goto k
	}
	Fn54401(m, Z, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
k:
	if n == 0 {
		goto l
	}
	aa = *I(p.Add(a, u(A)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 1))))
	aN = *I(p.Add(a, v(u(aa))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1580, 4))) = 0
	*I(p.Add(a, v(u(c))+1164)) = 6225
	*I(p.Add(a, v(u(c))+1160)) = 512284
	*I(p.Add(a, v(u(c))+1168)) = 100
	a5 = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = a5
	x = Fn59087(m, n, l0, c+1168, 1, c, c+1580)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn57959(m, l0, x, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		ah = 0
		goto m
	}
	y = 0
	aR = i(*B(p.Add(a, v(u(l0))+47)))
	if aR&4 == y {
		q = y
		z = y
		goto e
	}
	ab = 0
	ac = *I(p.Add(a, v(u(l0))+60))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 4)))
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 2))))
	if aT&4095 != 0 {
		goto n
	}
	o = ad & 32767
o:
	if o == 0 {
		q = ab
		z = ab
		goto e
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 8, 4)))
	q = aU & 268435455
	z = o
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x+z<<2+12)), 0, 4)))
	if 0 <= r {
		goto p
	}
	s = -1
b:
	a6 = Fn58304(m, n+q, s, aM, base.B2i32(aN&512 != 0))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = a6
m:
	ae = *I(p.Add(a, v(u(c))+1580))
	if ae == 0 {
		goto q
	}
	Fn58326(m, ae)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
q:
	*J(p.Add(a, u(l2))) = ah
l:
	Fn57561(m, c+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a1 = Fn53157(m, c+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	af = 10
g:
	m.G0 = c + 1584
	return af
a:
	aY = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = Fn53157(m, c+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
f:
	return 0
h:
	*I(p.Add(a, v(u(c))+1164)) = 568
	*I(p.Add(a, v(u(c))+1160)) = 338747
	a4 = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = a4
	Q = 0
	Fn54360(m, Q, l0, 1, c+1168, Q, c+8, c+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
r:
	n = 0
	goto d
c:
	aG = *I(p.Add(a, v(u(c))+1184))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 184, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 42, 1))))
	W = 0
	*B(p.Add(a, v(u(c))+1260)) = b(W)
	if aH < W {
		goto s
	}
	X = 101
t:
	*I(p.Add(a, v(u(c))+1176)) = V + X
	aI = Fn54338(m, c+1168, c+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto j
	}
	goto r
s:
	X = 99
	goto t
n:
	o = i(u(ad) >> 16)
	goto o
p:
	if r&536870912 != 0 {
		s = -2
		goto b
	}
	if r&268435456 != 0 {
		s = -5
		goto b
	}
	s = r&268435455 - q
	goto b
}
func Fn59033(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, f, c, h, C, D, E, e, S, T, U, V, W, X, Y, Z i
	var aa, ab, F, w, x, G, H, j, ac, ad, ae, g, l, n, o, q i
	var r, af, ag, y, ah, ai, aj, ak, J, K, al, am, L, an, ao, s i
	var ap, aq, ar, as, at, au, av, aw, ax, N, ay, az, aA, aB, aC, O i
	var P, aD, aE, aF, aG, z, aH, aI, aJ, aK, aL, aM, aN, aO, aP, Q i
	var aQ, aR, aS, aT, A, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, t, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, bm, d i
	R = m.G0
	f = R - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = 24
	D = 65280
	E = 8
	e = h<<(uint(C)%32) | h&D<<(uint(E)%32) | (i(u(h)>>(uint(E)%32))&D | i(u(h)>>(uint(C)%32)))
	if e != 0 {
		goto d
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	T = i(*B(p.Add(a, v(u(c))+16)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if S|T|U|V|W|X|Y|Z != 0 {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	F = ab & 131071
	if F != 0 {
		goto f
	}
	j = 1
e:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	m.T0[ad].(func(*base.Module, i, i))(m, l0, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = j
b:
	m.G0 = f + 16
	return d
d:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14887108, 4)))
	if g == 4 {
		d = 1
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 4)))
	n = *I(p.Add(a, v(u(c))+4))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = n<<(uint(o)%32) | n&q<<(uint(r)%32) | (i(u(n)>>(uint(r)%32))&q | i(u(n)>>(uint(o)%32)))
	*I(p.Add(a, v(u(f))+8)) = l<<(uint(o)%32) | l&q<<(uint(r)%32) | (i(u(l)>>(uint(r)%32))&q | i(u(l)>>(uint(o)%32)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	y = Fn59035(m, c, c, ag&131071, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 44, 4)))
	m.T0[aj].(func(*base.Module, i, i, i))(m, l0, y, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e == y {
		goto c
	}
	switch g {
	case 0, 1:
		goto g
	case 2, 3:
		goto h
	default:
		d = 0
		goto b
	case 5:
		goto i
	}
f:
	w = c
	x = F + -1
j:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	H = base.B2i32(G == 0)
	if G != 0 {
		j = H
		goto e
	}
	if x != 0 {
		w = w + 1
		x = x + -1
		goto j
	}
	j = H
	goto e
a:
	return 0
c:
	d = 1
	goto b
i:
	a4 = *I(p.Add(a, v(u(l0))+12))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = 0
	t = *I(p.Add(a, v(u(l0))+8))
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i) i)(m, t+4, 12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, k[29]))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, t+24, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, k[29]))
	be = m.T0[bd].(func(*base.Module, i, i) i)(m, t+34, a5&131071+-34)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if e != a8^bb^be {
		goto k
	}
	Fn59034(m, 5, 0, f+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
h:
	if e != -559038737 {
		goto l
	}
	if g != 3 {
		goto c
	}
	Fn59034(m, 3, 4, f+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
g:
	if e != -559038737 {
		goto m
	}
	J = 1
	if g != J {
		d = J
		goto b
	}
	K = 1
	Fn59034(m, K, 4, f+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = K
	goto b
m:
	am = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18517004, 1))))
	if L == am {
		N = y
		goto n
	}
	an = *I(p.Add(a, v(u(l0))+12))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, s+4, 12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, k[29]))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, s+24, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, k[29]))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, s+34, ao&131071+-34)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == aq^at^aw {
		d = 1
		goto b
	}
	N = s
n:
	ay = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, v(u(l0))+12))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = Fn59035(m, N, ay, aA&131071, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if e != aB {
		goto o
	}
	O = 1
	if g != O {
		d = O
		goto b
	}
	P = 1
	Fn59034(m, P, 2, f+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = P
	goto b
o:
	if L != 0 {
		d = 0
		goto b
	}
	aE = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = 0
	z = *I(p.Add(a, v(u(l0))+8))
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i) i)(m, z+4, 12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, k[29]))
	aL = m.T0[aK].(func(*base.Module, i, i) i)(m, z+24, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, k[29]))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, z+34, aF&131071+-34)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if e != aI^aL^aO {
		d = aG
		goto b
	}
	Q = 1
	*B(p.Add(a, k[30])) = b(Q)
	d = Q
	goto b
l:
	aR = *I(p.Add(a, v(u(l0))+12))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = 0
	A = *I(p.Add(a, v(u(l0))+8))
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, A+4, 12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, k[29]))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, A+24, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, k[29]))
	a1 = m.T0[a0].(func(*base.Module, i, i) i)(m, A+34, aS&131071+-34)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e != aV^aY^a1 {
		d = aT
		goto b
	}
	if g != 3 {
		goto c
	}
	Fn59034(m, 3, 0, f+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
k:
	bh = *I(p.Add(a, v(u(l0))+8))
	bi = *I(p.Add(a, v(u(l0))+12))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bk = Fn59035(m, t, bh, bj&131071, 2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if e != bk {
		d = a6
		goto b
	}
	Fn59034(m, 5, 2, f+8)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn59264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, aQ, c, aR, aS, aT, aU, aV, U, aW, aX, w, x, aY, V, aZ i
	var W, a0, a1, a2, a3, a4, a5, a6, l, a7, a8, a9, ba, bb, y, z i
	var X, Y, Z, aa, ab, ac, o, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var f, bl, q, A, C, ad, ae, af, ag, ah, ai, D, E, aj, ak, al i
	var am, an, ao, ap, F, G, aq, ar, as, at, au, av, K, r, bm, bn i
	var bo, bp, e, aw, L, N, ax, ay, az, aA, aB, aC, O, P, aD, aE i
	var aF, aG, aH, aI, Q, bq, R, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, aJ, S, T, aK, aL, aM, aN, aO, aP, s, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, d, bQ, bR, bS, bT, n i
	var bU, bV, t, bW, bX, bY j
	_, _, _, _, _, _, _ = a3, bp, bx, bB, bI, bM, bO
	g = 0
	aQ = m.G0
	c = aQ - 192
	m.G0 = c
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g < aR {
		n = g
		goto d
	}
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	}
	*I(p.Add(a, u(l2))) = 1
	n = g
d:
	m.G0 = c + 192
	return n
b:
	bQ = *I(p.Add(a, u(l2)))
	if 1 <= bQ {
		goto n
	}
	n = d
	goto d
c:
	aw = l0 + 4
	L = aw
	N = 542868
	ax = 3
o:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ay != az {
		goto p
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		L = L + aA
		N = N + aA
		ax = aB
		goto o
	}
	aC = 0
q:
	if aC == 0 {
		goto r
	}
	O = aw
	P = 254868
	aD = 3
s:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aE != aF {
		goto t
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		O = O + aG
		P = P + aG
		aD = aH
		goto s
	}
	aI = 0
u:
	if aI != 0 {
		goto e
	}
r:
	Q = c + 24
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 1))) = b(bq)
	*I(p.Add(a, v(u(Q))+4)) = 40
	*I(p.Add(a, u(Q))) = c + 33
	R = 0
	*I(p.Add(a, v(u(c))+76)) = R
	br = *I(p.Add(a, v(u(c))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))) = b(R)
	if R < e {
		goto f
	}
	*I(p.Add(a, v(u(c))+176)) = 11205956
	bs = *I(p.Add(a, v(u(c))+140))
	*I(p.Add(a, v(u(c))+180)) = c + 24
	if 0 < bs {
		goto f
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if bt == 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+140)) = 1
f:
	bz = Fn59297(m, c+80, c+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto g
	}
	bB = Fn59114(m, c+24)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(c))+140))
	if 0 < bD {
		goto e
	}
	bE = *I(p.Add(a, v(u(c))+132))
	if bE != 6 {
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	S = aJ
	T = 383717
	aK = 6
w:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aL != aM {
		goto x
	}
	aN = 1
	aO = aK + -1
	if aO != 0 {
		S = S + aN
		T = T + aN
		aK = aO
		goto w
	}
	aP = 0
y:
	if aP == 0 {
		s = c + 144
		bF = Fn9478(m, s)
		a = m.M
		bG = 95
		*H(p.Add(a, base.MemoryEA(m, v(u(s+bF)), 0, 2))) = h(bG)
		bH = Fn9478(m, s)
		a = m.M
		bI = Fn9472(m, s+bH, aJ)
		a = m.M
	}
e:
	bJ = Fn59261(m, l0, c+144, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto g
	}
	bO = Fn59114(m, c+80)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d = bJ
	goto b
z:
	f = *I(p.Add(a, v(u(c))+140))
	if 0 < f {
		e = f
		goto c
	}
	bl = *I(p.Add(a, v(u(c))+132))
	switch bl + -5 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		e = f
		goto c
	}
l:
	l = Fn59261(m, l0, 436105, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = t
	*J(p.Add(a, v(u(c))+80)) = t
	*I(p.Add(a, v(u(c))+24)) = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	a9 = Fn60076(m, a8, 117173, c+80, 32, c+24)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 < 1 {
		d = l
		goto b
	}
	bb = *I(p.Add(a, v(u(c))+24))
	if 0 < bb {
		d = l
		goto b
	}
	y = c + 80
	z = 443243
	X = 9
C:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if Y != Z {
		goto D
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		y = y + aa
		z = z + aa
		X = ab
		goto C
	}
	ac = 0
E:
	if ac != 0 {
		d = l
		goto b
	}
	o = Fn59346(m, l0, c+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+24))
	if 0 < bd {
		d = l
		goto b
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i) i)(m, o, l, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, u(o)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, o)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = bg
	goto b
m:
	a5 = Fn59261(m, l0, 407295, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = a5
	goto b
k:
	U = 0
	aW = i(*B(p.Add(a, base.MemoryEA(m, 0, 394630, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 1))) = b(aW)
	aX = *I(p.Add(a, k[31]))
	*I(p.Add(a, v(u(c))+144)) = aX
	*I(p.Add(a, v(u(c))+140)) = U
	w = c + 80
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(U)
	*I(p.Add(a, v(u(w))+4)) = 40
	*I(p.Add(a, u(w))) = c + 89
	x = 0
	*I(p.Add(a, v(u(c))+132)) = x
	aY = *I(p.Add(a, v(u(c))+80))
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 11205956
	V = *I(p.Add(a, v(u(c))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = c + 80
	if x < V {
		e = V
		goto c
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if aZ == 0 {
		goto F
	}
	W = 1
	*I(p.Add(a, v(u(c))+140)) = W
	e = W
	goto c
j:
	aU = Fn59261(m, l0, 442081, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
i:
	aS = Fn59261(m, l0, 397845, l2)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		d = aS
		goto b
	}
a:
	return 0
F:
	*I(p.Add(a, v(u(c))+28)) = 2
	*I(p.Add(a, v(u(c))+24)) = 533226
	a0 = *I(p.Add(a, v(u(l0))+32))
	bU = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = bU
	Fn60077(m, a0, c+16, c+184, c+140)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto z
	}
	a2 = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn59114(m, c+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
D:
	ac = Y - Z
	goto E
h:
	r = c + 144
	bm = Fn9478(m, r)
	a = m.M
	bn = 95
	*H(p.Add(a, base.MemoryEA(m, v(u(r+bm)), 0, 2))) = h(bn)
	bo = Fn9478(m, r)
	a = m.M
	bp = Fn9472(m, r+bo, K)
	a = m.M
	e = f
	goto c
A:
	ap = *I(p.Add(a, v(u(c))+80))
	F = ap
	G = 382679
	aq = 5
G:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ar != as {
		goto H
	}
	at = 1
	au = aq + -1
	if au != 0 {
		F = F + at
		G = G + at
		aq = au
		goto G
	}
	av = 0
I:
	if av != 0 {
		e = f
		goto c
	}
	K = ap
	goto h
B:
	q = *I(p.Add(a, v(u(c))+80))
	A = q
	C = 96813
	ad = 6
J:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if ae != af {
		goto K
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		A = A + ag
		C = C + ag
		ad = ah
		goto J
	}
	ai = 0
L:
	if ai == 0 {
		K = q
		goto h
	}
	D = q
	E = 313861
	aj = 6
M:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ak != al {
		goto N
	}
	am = 1
	an = aj + -1
	if an != 0 {
		D = D + am
		E = E + am
		aj = an
		goto M
	}
	ao = 0
O:
	if ao == 0 {
		K = q
		goto h
	}
	e = f
	goto c
K:
	ai = ae - af
	goto L
N:
	ao = ak - al
	goto O
H:
	av = ar - as
	goto I
g:
	bL = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = Fn59114(m, c+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
p:
	aC = ay - az
	goto q
t:
	aI = aE - aF
	goto u
v:
	*I(p.Add(a, v(u(c))+188)) = 2
	*I(p.Add(a, v(u(c))+184)) = 41532
	bu = *I(p.Add(a, v(u(l0))+32))
	bW = *J(p.Add(a, v(u(c))+184))
	*J(p.Add(a, v(u(c))+8)) = bW
	Fn60077(m, bu, c+8, c+176, c+140)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		goto f
	}
	bw = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = Fn59114(m, c+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto g
x:
	aP = aL - aM
	goto y
n:
	if d == 0 {
		n = g
		goto d
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 4)))
	m.T0[bS].(func(*base.Module, i))(m, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	n = g
	goto d
}
func Fn59668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bA, as, at, bB, D, au, av, aw, ax, ay, az, f, aA, A, aB, E i
	var F, G, J, K, L, aC, aD, aE, l, aF, aG, aH, aI, aJ, aK, C i
	var n, N, d, o, O, q, bC, bD, aL, aM, r, bE, bF, P, bG, aN i
	var bH, aO, aP, W, aQ, aR, bI, X, aS, aT, bJ, aU, bK, aV, bL, Q i
	var c, e, bM, aW, k, w, aX, aY, bN, aZ, a0, bO, a1, Y, Z, a2 i
	var a3, a4, a5, a6, aa, ab, ac, a7, a8, a9, s, R, ba, ad, ae, bb i
	var bc, bP, j, g, bd, be, bf, t, bQ, bR, bg, bh, bi, af, ag, bS i
	var bT, bU, bj, x, S, ah, ai, bV, bk, bl, bm, aj, ak, bn, y, bW i
	var bX, bY, bZ, b0, b1, b2, U, al, b3, am, b4, bo, bp, b5, bq, br i
	var b6, bs, bt, bu, an, bv, ao, ap, aq, b7, bw, bx, by, bz, ar, V i
	var z, b8, b9, ca i
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	as = bA + l2<<1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if as == at {
		goto o
	}
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 2))))
	D = 0
	au = as
	av = at
	aw = bB
	ax = D
	ay = D
	az = D
	f = D
p:
	aA = f + 6
	A = f + 2
	aB = f + 4
	E = au
	F = av
	G = aw
	J = ax
	K = ay
	L = az
c:
	aC = K & 255
	aD = E
	aE = F
	l = G
	aF = J
	aG = L
q:
	aH = l & 65535
	aI = aD
	aJ = aE
	aK = aF
	C = aG
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	N = aI
	d = aJ
	o = aK
s:
	O = N + 2
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if q&63488 == 55296 {
		goto t
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bC+i(u(q)>>5)&2046)), 0, 2))))
	Q = q&63 + bD
	c = O
	e = q
d:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aW = 1
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(bM+Q<<(uint(aW)%32))), 0, 2))))
	if 64511 < u(k) {
		goto u
	}
	w = 0
v:
	aX = w & 255
	if 65024 < u(k) {
		goto a
	}
	if u(k) < u(aH) {
		goto a
	}
	if o == 0 {
		goto a
	}
	aY = 0
	if base.B2i32(aC == aY)|base.B2i32(u(aC) < u(aX)) == aY {
		goto a
	}
	if k != 65024 {
		goto w
	}
	if 4518 < u(e) {
		goto h
	}
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	aZ = bN + -4352
	if 18 < u(aZ&65535) {
		goto h
	}
	a0 = (e+aZ*21)*28 + -15004
	if c == d {
		goto i
	}
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	a1 = bO + -4519
	if 27 < u(a1&65535) {
		goto i
	}
	an = c + 2
	bv = a1 + a0
x:
	ao = c + -2
	*H(p.Add(a, u(f))) = h(bv)
	if u(d) <= u(an) {
		bz = ao
		goto j
	}
	ap = an
	aq = ao
y:
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))) = h(b7)
	bw = 2
	bx = aq + bw
	by = ap + bw
	if u(by) < u(d) {
		ap = by
		aq = bx
		goto y
	}
	ar = ao
	V = bx
z:
	if ar != V {
		N = ar
		d = V
		o = 0
		goto s
	}
	z = V
e:
	b8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))) = b(b8)
	*I(p.Add(a, v(u(l1))+12)) = z
	b9 = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l1))+16)) = z
	ca = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = (b9-z)>>1 + ca
o:
	return
t:
	if q&1024 != 0 {
		goto f
	}
	if O == d {
		goto f
	}
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if aL&64512 != 56320 {
		goto f
	}
	aM = N + 4
	r = q<<10 + aL + -56613888
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if r < bE {
		goto A
	}
	bF = *I(p.Add(a, v(u(n))+12))
	Q = bF + -2
	c = aM
	e = r
	goto d
f:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	Q = bL + -1
	c = O
	e = q
	goto d
A:
	P = *I(p.Add(a, u(n)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 1))))
	if bG != 0 {
		goto B
	}
	aN = 2040
C:
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+r>>14<<1+aN)), 0, 2))))
	aO = i(*T(p.Add(a, base.MemoryEA(m, v(u(P+i(u(r)>>8)&62+bH<<1)), 0, 2))))
	aP = aO & 65535
	W = i(u(r) >> 4)
	aQ = W & 31
	if aO < 0 {
		goto D
	}
	aR = 1
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+aQ<<(uint(aR)%32)+aP<<(uint(aR)%32))), 0, 2))))
	aV = bI
E:
	Q = aV + r&15
	c = aM
	e = r
	goto d
B:
	aN = 128
	goto C
D:
	X = 1
	aS = 2
	aT = P + aP&32767<<(uint(X)%32) + W&24<<(uint(X)%32) + i(u(aQ)>>(uint(aS)%32))&6
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	aU = W & 7 << (uint(X) % 32)
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT+aU)), 2, 2))))
	aV = bJ<<(uint(aU+aS)%32)&196608 | bK
	goto E
u:
	w = i(u(k) >> (uint(aW) % 32))
	goto v
h:
	ar = c
	V = d
	goto z
j:
	z = bz
	goto e
i:
	an = c
	bv = a0
	goto x
a:
	if c == d {
		z = d
		goto e
	}
	if aX != 0 {
		goto F
	}
	bq = 0
	if u((k+1024)&65535) < 1026 {
		E = c
		F = d
		G = l
		J = bq
		K = w
		L = C
		goto c
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if br == 0 {
		E = c
		F = d
		G = l
		J = bq
		K = w
		L = C
		goto c
	}
	b6 = i(*H(p.Add(a, v(u(l0))+22)))
	if u(k) < u(aH) {
		goto G
	}
	bs = k - l + b6
H:
	if u(e) < 65536 {
		goto I
	}
	bt = -4
J:
	au = c
	av = d
	aw = l
	ax = br + bs&65534
	ay = w
	az = base.B2i32(65535 < u(e))
	f = c + bt
	goto p
w:
	if 13311 < e {
		goto K
	}
	Y = e << 1 & 65534
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if u(Y) <= u(Z) {
		ab = o
		ac = Z
		goto L
	}
	a2 = o
	a3 = Z
M:
	a4 = 1
	a5 = a2 + a3&a4<<(uint(a4)%32)
	a6 = a5 + 4
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 2))))
	if u(aa) < u(Y) {
		a2 = a6
		a3 = aa
		goto M
	}
	ab = a6
	ac = aa
L:
	if Y != ac&32766 {
		j = -1
		goto b
	}
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 2, 2))))
	if ac&1 == 0 {
		j = a7
		goto b
	}
	bb = ab
	bc = a7 << 16
N:
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 2))))
	j = bc | bP
b:
	if j < 0 {
		goto a
	}
	g = i(u(j) >> 1)
	bd = g + -65536
	if u(e) < 65536 {
		goto O
	}
	be = -2
P:
	bf = be << 1
	t = c + bf
	if C&255 == 0 {
		goto Q
	}
	if 1048575 < u(bd) {
		goto R
	}
	bQ = g&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(bQ)
	bR = i(u(j)>>11) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(bR)
	x = t
	S = 1
k:
	if u(c) <= u(x) {
		goto S
	}
	if u(d) <= u(c) {
		bz = x
		goto j
	}
	ah = x
	ai = c
T:
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))) = h(bV)
	bk = 2
	bl = ah + bk
	bm = ai + bk
	if u(bm) < u(d) {
		ah = bl
		ai = bm
		goto T
	}
	aj = x
	ak = bl
U:
	bn = 0
	if j&1 == bn {
		aI = aj
		aJ = ak
		aK = bn
		C = S
		goto r
	}
	y = *I(p.Add(a, v(u(l0))+32))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if 65535 < u(g) {
		goto V
	}
	bX = *I(p.Add(a, u(y)))
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(bX+i(u(g)>>5)&134217726)), 0, 2))))
	U = g&63 + bY
g:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(bW+U<<1)), 0, 2))))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	am = i(*H(p.Add(a, v(u(l0))+26)))
	b4 = i(*H(p.Add(a, v(u(l0))+22)))
	if u(al) < u(am) {
		goto W
	}
	bo = al - am + b4
X:
	bp = b3 + bo&65534
	b5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 2))))
	aD = aj
	aE = ak
	l = am
	aF = bp + b5&31<<1 + 2
	aG = S
	goto q
K:
	a8 = e << 6 & 65472
	a9 = (i(u(e)>>9) + 13312) & 65534
	s = o
l:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if u(a9) <= u(R) {
		goto Y
	}
	ba = 1
	s = s + R&ba<<(uint(ba)%32) + 4
	goto l
Z:
	if a8 != ae&65472 {
		j = ad
		goto b
	}
	bb = s
	bc = ae << 16 & 4128768
	goto N
Y:
	ad = -1
	if a9 != R&32766 {
		j = ad
		goto b
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 2))))
	if u(a8) <= u(ae) {
		goto Z
	}
	if base.I32_extend16_s(R) < 0 {
		j = ad
		goto b
	}
	s = s + 6
	goto l
O:
	be = -1
	goto P
m:
	x = bj
	S = 0
	goto k
Q:
	if 1048575 < u(bd) {
		goto aa
	}
	if u(t) <= u(A) {
		goto ab
	}
	af = t
ac:
	ag = af + -2
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))) = h(bS)
	if u(A) < u(ag) {
		af = ag
		goto ac
	}
ab:
	bT = i(u(j)>>11) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(bT)
	bU = g&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(bU)
	x = t + 2
	S = 1
	goto k
R:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(g)
	if u(t) <= u(aB) {
		goto n
	}
	bg = c + bf
	if u(aA) < u(bg) {
		goto ad
	}
	bh = aA
ae:
	bi = (bh-f+-5)&-2 + 2
	if bi == 0 {
		goto n
	}
	base.MemoryCopy(m, A, aB, bi)
n:
	bj = t + -2
	goto m
ad:
	bh = bg
	goto ae
aa:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(g)
	bj = t
	goto m
S:
	if c == d {
		z = d
		goto e
	}
	aj = c
	ak = d
	goto U
V:
	if 1114111 < u(g) {
		goto af
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if g < bZ {
		goto ag
	}
	b0 = *I(p.Add(a, v(u(y))+12))
	U = b0 + -2
	goto g
af:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	U = b2 + -1
	goto g
ag:
	b1 = Fn60021(m, y, g)
	a = m.M
	U = b1
	goto g
W:
	bo = al
	goto X
F:
	if l3 != 0 {
		goto ah
	}
	bu = o
ai:
	E = c
	F = d
	G = l
	J = bu
	K = w
	L = C
	goto c
G:
	bs = k
	goto H
I:
	bt = -2
	goto J
ah:
	bu = 0
	goto ai
}
func Fn61065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, aE, F, W, X, Y, aF, s, aG, c, G, Z, J, x, K, aa i
	var L, g, N, O, ab, aH, aI, ac, aJ, aK, aL, ad, aM, aN, aO, d i
	var ae, af, P, ag, aP, ah, Q, ai, aQ, aj, aR, aS, ak, al, aT, am i
	var aU, aV, an, aW, ao, aX, aY, y, t, aZ, z, ap, a0, a1, k, A i
	var aq, ar, C, a2, D, as, a3, a4, a5, a6, at, a7, au, a8, a9, n i
	var R, av, ba, S, bb, bc, bd, be, bf, aw, bg, bh, l, T, ax, bi i
	var o, bj, bk, w, bl, r, bm, bn, bo, E, ay, bp, U, V, bq, az i
	var aA, aB, br, bs, e, f, aC, q i
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 412, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aE+l1*68)), 32, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 1))))
	if W == 0 {
		goto f
	}
	X = l3 + 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	s = Y + aF
	aG = *I(p.Add(a, v(u(l0))+172))
	G = F
	J = W
	K = Y
	L = F + 20
	N = aG
	c = G
	Z = J
	x = K
	aa = L
	g = N
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if O != 0 {
		goto h
	}
	d = x
	ae = Z
i:
	af = ae & 255
	if af != 19 {
		goto j
	}
	P = i(*H(p.Add(a, v(u(c))+16)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ag == 0 {
		goto k
	}
	aP = i(*H(p.Add(a, v(u(c))+12)))
	ah = l3 + aP
	Q = -1
	ai = i(*B(p.Add(a, v(u(c))+22)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aR = i(j(i(j(i(j(Q<<(uint(ag)%32))^j(Q))<<(uint(ai)%32))^j(Q))&aQ) | j(aj<<(uint(ai)%32)))
	*B(p.Add(a, u(ah))) = b(aR)
	aS = i(*B(p.Add(a, v(u(c))+24)))
	ak = i(*B(p.Add(a, v(u(c))+22)))
	al = aS + ak
	if u(al) < 9 {
		goto l
	}
	aT = i(*H(p.Add(a, v(u(c))+12)))
	am = X + aT
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	aV = i(-1)<<(uint(al+-8)%32)&aU | i(u(aj)>>(uint(8-ak)%32))
	*B(p.Add(a, u(am))) = b(aV)
l:
	y = d + 1
	t = P + -1
c:
	if t == 0 {
		goto m
	}
	aZ = *I(p.Add(a, v(u(c))+4))
	base.MemoryCopy(m, l3+aZ, y, t)
m:
	e = y + t
	f = g
a:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if aC != 0 {
		G = c + 28
		J = aC
		K = e
		L = c + 48
		N = f
		c = G
		Z = J
		x = K
		aa = L
		g = N
		goto g
	}
f:
	q = 0
b:
	return q
d:
	return 1
n:
	if u(s) < u(ay) {
		goto d
	}
	if E == 0 {
		goto o
	}
	br = *I(p.Add(a, v(u(c))+4))
	base.MemoryCopy(m, l3+br, d, E)
o:
	bs = i(*H(p.Add(a, v(u(c))+16)))
	e = d + bs
	f = g
	goto a
e:
	e = aB
	f = g
	goto a
h:
	ab = x + 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aH == 0 {
		aI = *I(p.Add(a, v(u(c))+8))
		ac = l3 + aI
		aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
		aK = aJ | O
		*B(p.Add(a, u(ac))) = b(aK)
		aB = ab
		goto e
	}
	aL = *I(p.Add(a, v(u(c))+8))
	ad = l3 + aL
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	aN = aM & (O ^ -1)
	*B(p.Add(a, u(ad))) = b(aN)
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	d = ab
	ae = aO
	goto i
j:
	z = i(*H(p.Add(a, v(u(c))+14)))
	if z&1 == 0 {
		goto p
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ap == 255 {
		goto q
	}
	k = ap
	A = d + 1
r:
	aq = 1
	ar = i(*H(p.Add(a, v(u(c))+16)))
	if u(ar) < u(k) {
		q = aq
		goto b
	}
	C = A + k
	if u(s) < u(C) {
		q = aq
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+4))
	D = l3 + a2
	if af == 7 {
		goto s
	}
	if k == 0 {
		goto t
	}
	base.MemoryCopy(m, D, A, k)
t:
	as = *I(p.Add(a, u(c)))
	a3 = i(*H(p.Add(a, v(u(c))+16)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 108, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 72, 4)))
	m.T0[a5].(func(*base.Module, i, i, i, i))(m, as, D+k, a3-k, 32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto u
	}
	e = C
	f = g
	goto a
k:
	an = i(*B(p.Add(a, v(u(c))+22)))
	if u(an) < 9 {
		y = d
		t = P
		goto c
	}
	aW = i(*H(p.Add(a, v(u(c))+12)))
	ao = X + aW
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	aY = aX & (i(-1) << (uint(an+-8) % 32))
	*B(p.Add(a, u(ao))) = b(aY)
	y = d
	t = P
	goto c
p:
	if z&8 == 0 {
		goto v
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if au == 255 {
		goto w
	}
	n = au
	R = d + 1
x:
	av = 1
	ba = i(*H(p.Add(a, v(u(c))+16)))
	if u(ba) < u(n) {
		q = av
		goto b
	}
	S = R + n
	if u(s) < u(S) {
		q = av
		goto b
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if bb != 1 {
		goto y
	}
	bc = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+bc)), 0, 1))) = b(n)
z:
	if n == 0 {
		e = S
		f = g
		goto a
	}
	be = *I(p.Add(a, v(u(c))+4))
	bf = i(*B(p.Add(a, v(u(c))+22)))
	base.MemoryCopy(m, l3+be+bf, R, n)
	e = S
	f = g
	goto a
q:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	k = a0<<8 | a1
	A = d + 3
	goto r
s:
	at = ar - k
	if at == 0 {
		goto A
	}
	base.MemoryFill(m, D, i(32), at)
A:
	if k == 0 {
		e = C
		f = g
		goto a
	}
	a7 = i(*H(p.Add(a, v(u(c))+16)))
	base.MemoryCopy(m, D+a7-k, A, k)
	e = C
	f = g
	goto a
u:
	return 0
v:
	if z&32 == 0 {
		goto B
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aw == 255 {
		goto C
	}
	l = aw
	T = d + 1
D:
	ax = 1
	bi = i(*H(p.Add(a, v(u(c))+16)))
	if u(bi) < u(l) {
		q = ax
		goto b
	}
	o = T + l
	if u(s) < u(o) {
		q = ax
		goto b
	}
	if l2 == 0 {
		e = o
		f = g
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+4))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+bj+bk)), 0, 4))) = g
	if l == 0 {
		goto E
	}
	base.MemoryCopy(m, g, T, l)
E:
	w = g + l
	bl = *I(p.Add(a, v(u(c))+4))
	r = l3 + bl
	bm = i(*B(p.Add(a, v(u(c))+22)))
	switch bm + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		e = o
		f = w
		goto a
	}
w:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	n = a8<<8 | a9
	R = d + 3
	goto x
y:
	bd = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+bd)), 0, 2))) = h(n)
	goto z
B:
	E = i(*H(p.Add(a, v(u(c))+16)))
	ay = d + E
	if z&64 == 0 {
		goto n
	}
	if u(s) < u(ay) {
		goto d
	}
	bp = *I(p.Add(a, v(u(c))+4))
	U = d
	V = E
J:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+-1+bp+V)), 0, 1))) = b(bq)
	az = U + 1
	aA = V + -1
	if aA != 0 {
		U = az
		V = aA
		goto J
	}
	aB = az
	goto e
C:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	l = bg<<8 | bh
	T = d + 3
	goto D
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l
	e = o
	f = w
	goto a
H:
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))) = b(bn)
	*B(p.Add(a, u(r))) = b(l)
	bo = i(u(l) >> 8)
	*B(p.Add(a, v(u(r))+1)) = b(bo)
	e = o
	f = w
	goto a
G:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(l)
	e = o
	f = w
	goto a
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(l)
	e = o
	f = w
	goto a
}
func Fn64792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, c, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, r, K, s, aF, n, t, w, L, N, x, aG, y, O, z, aH i
	var o, A, C, P, Q, R, D, aI, E, S, F, aJ, q, G, H, T i
	var U, V, J, aK, k, W, aL, d, aM, aN, aO, aP, X, aQ, Y, aR i
	var e, aS, aT, aU, aV, Z, aW, aa, aX, aY, l, ab, aZ, f, a0, a1 i
	var a2, a3, ac, a4, ad, a5, g, a6, a7, a8, a9, ae, ba, af, bb, bc i
	var bd, be, bf, bg, ag, bh, ah, bi, ai, bj, aj, bk, ak, bl, al, bm i
	var am, bn, an, bo, ao, bp, h i
	var bq, br, bs, bt, bu j
	_, _, _, _, _ = aN, aT, a1, a7, bd
	ap = m.G0
	c = ap - 16
	m.G0 = c
	aq = Fn9471(m, l1, 228499)
	a = m.M
	if aq != 0 {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn15636(m, l0, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	h = 0
c:
	m.G0 = c + 16
	return h
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if an == 0 {
		goto k
	}
	bo = Fn15674(m, an)
	a = m.M
	Fn9018(m, bo, 20)
	a = m.M
k:
	*I(p.Add(a, v(u(d))+4)) = 0
	ao = *I(p.Add(a, v(u(d))+4))
	if ao == 0 {
		goto l
	}
	bp = Fn15674(m, ao)
	a = m.M
	Fn9018(m, bp, 20)
	a = m.M
l:
	*I(p.Add(a, v(u(d))+4)) = 0
	goto b
g:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if al == 0 {
		goto m
	}
	bm = Fn15674(m, al)
	a = m.M
	Fn9018(m, bm, 20)
	a = m.M
m:
	*I(p.Add(a, v(u(e))+4)) = 0
	am = *I(p.Add(a, v(u(e))+4))
	if am == 0 {
		goto n
	}
	bn = Fn15674(m, am)
	a = m.M
	Fn9018(m, bn, 20)
	a = m.M
n:
	*I(p.Add(a, v(u(e))+4)) = 0
	goto b
h:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if aj == 0 {
		goto o
	}
	bk = Fn15674(m, aj)
	a = m.M
	Fn9018(m, bk, 20)
	a = m.M
o:
	*I(p.Add(a, v(u(f))+4)) = 0
	ak = *I(p.Add(a, v(u(f))+4))
	if ak == 0 {
		goto p
	}
	bl = Fn15674(m, ak)
	a = m.M
	Fn9018(m, bl, 20)
	a = m.M
p:
	*I(p.Add(a, v(u(f))+4)) = 0
	goto b
i:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if ah == 0 {
		goto q
	}
	bi = Fn15674(m, ah)
	a = m.M
	Fn9018(m, bi, 20)
	a = m.M
q:
	*I(p.Add(a, v(u(g))+4)) = 0
	ai = *I(p.Add(a, v(u(g))+4))
	if ai == 0 {
		goto r
	}
	bj = Fn15674(m, ai)
	a = m.M
	Fn9018(m, bj, 20)
	a = m.M
r:
	*I(p.Add(a, v(u(g))+4)) = 0
	goto b
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ag)
	h = ag
	goto c
a:
	bc = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	if bc == 0 {
		goto u
	}
	m.ExcPending = 1
	goto d
j:
	au = Fn9471(m, l1, 61394)
	a = m.M
	if au != 0 {
		goto v
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn15637(m, l0, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
v:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if ay != 105 {
		goto e
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if az != 112 {
		goto e
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if aA != 0 {
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn15638(m, l0, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
e:
	aE = Fn9471(m, l1, 227986)
	a = m.M
	if aE != 0 {
		goto w
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if r == 0 {
		goto x
	}
	K = 95
	if u(r) < u(K) {
		goto y
	}
	s = K
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = s
	aF = *I(p.Add(a, u(l2)))
	n = l0 + 100
	t = s
	w = aF
A:
	if t == 0 {
		goto t
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(L)
	N = 1
	if L == 0 {
		goto b
	}
	n = n + N
	t = t + -1
	w = w + N
	goto A
w:
	aG = Fn9471(m, l1, 61064)
	a = m.M
	if aG != 0 {
		goto B
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if y == 0 {
		goto C
	}
	O = 255
	if u(y) < u(O) {
		goto D
	}
	z = O
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = z
	aH = *I(p.Add(a, u(l2)))
	o = l0 + 564
	A = z
	C = aH
F:
	if A == 0 {
		goto G
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(P)
	Q = 1
	if P == 0 {
		goto b
	}
	o = o + Q
	A = A + -1
	C = C + Q
	goto F
x:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = x
	*B(p.Add(a, v(u(l0))+100)) = b(x)
	h = x
	goto c
y:
	s = r
	goto z
B:
	aI = Fn9471(m, l1, 227951)
	a = m.M
	if aI != 0 {
		goto H
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if E == 0 {
		goto I
	}
	S = 356
	if u(E) < u(S) {
		goto J
	}
	F = S
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4))) = F
	aJ = *I(p.Add(a, u(l2)))
	q = l0 + 200
	G = F
	H = aJ
L:
	if G == 0 {
		goto M
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(T)
	U = 1
	if T == 0 {
		goto b
	}
	q = q + U
	G = G + -1
	H = H + U
	goto L
C:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = D
	*B(p.Add(a, v(u(l0))+564)) = b(D)
	h = D
	goto c
D:
	z = y
	goto E
G:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(R)
	h = R
	goto c
H:
	aK = Fn9471(m, l1, 228752)
	a = m.M
	if aK != 0 {
		goto N
	}
	k = l0 + 860
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 824, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aL == 0 {
		goto O
	}
	d = Fn15670(m, c+8, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+824)) = W | 32768
	if k == d {
		goto f
	}
	aN = Fn15676(m, k, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto P
	}
	goto f
I:
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4))) = J
	*B(p.Add(a, v(u(l0))+200)) = b(J)
	h = J
	goto c
J:
	F = E
	goto K
M:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(V)
	h = V
	goto c
N:
	aY = Fn9471(m, l1, 372789)
	a = m.M
	if aY == 0 {
		goto Q
	}
	h = 1
	goto c
O:
	e = Fn15670(m, c+8, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+824)) = W & -32769
	if k == e {
		goto g
	}
	aT = Fn15676(m, k, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto R
	}
	goto g
P:
	aP = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if X == 0 {
		goto S
	}
	aQ = Fn15674(m, X)
	a = m.M
	Fn9018(m, aQ, 20)
	a = m.M
S:
	*I(p.Add(a, v(u(d))+4)) = 0
	Y = *I(p.Add(a, v(u(d))+4))
	if Y == 0 {
		goto T
	}
	aR = Fn15674(m, Y)
	a = m.M
	Fn9018(m, aR, 20)
	a = m.M
T:
	*I(p.Add(a, v(u(d))+4)) = 0
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
R:
	aV = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if Z == 0 {
		goto U
	}
	aW = Fn15674(m, Z)
	a = m.M
	Fn9018(m, aW, 20)
	a = m.M
U:
	*I(p.Add(a, v(u(e))+4)) = 0
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto V
	}
	aX = Fn15674(m, aa)
	a = m.M
	Fn9018(m, aX, 20)
	a = m.M
V:
	*I(p.Add(a, v(u(e))+4)) = 0
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
Q:
	l = l0 + 860
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 824, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aZ == 0 {
		goto W
	}
	f = Fn15670(m, c+8, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+824)) = ab | 262144
	if l == f {
		goto h
	}
	a1 = Fn15676(m, l, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto X
	}
	goto h
W:
	g = Fn15670(m, c+8, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+824)) = ab & -262145
	if l == g {
		goto i
	}
	a7 = Fn15676(m, l, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto Y
	}
	goto i
X:
	a3 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ac == 0 {
		goto Z
	}
	a4 = Fn15674(m, ac)
	a = m.M
	Fn9018(m, a4, 20)
	a = m.M
Z:
	*I(p.Add(a, v(u(f))+4)) = 0
	ad = *I(p.Add(a, v(u(f))+4))
	if ad == 0 {
		goto aa
	}
	a5 = Fn15674(m, ad)
	a = m.M
	Fn9018(m, a5, 20)
	a = m.M
aa:
	*I(p.Add(a, v(u(f))+4)) = 0
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
Y:
	a9 = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if ae == 0 {
		goto ab
	}
	ba = Fn15674(m, ae)
	a = m.M
	Fn9018(m, ba, 20)
	a = m.M
ab:
	*I(p.Add(a, v(u(g))+4)) = 0
	af = *I(p.Add(a, v(u(g))+4))
	if af == 0 {
		goto ac
	}
	bb = Fn15674(m, af)
	a = m.M
	Fn9018(m, bb, 20)
	a = m.M
ac:
	*I(p.Add(a, v(u(g))+4)) = 0
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
u:
	m.G0 = c
	bd = Fn9042(m, i(bu))
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	Fn52473(m, 93010)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	h = 1
	goto c
s:
	return 0
}
func Fn65932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var O, a9, ba, aj, bb, ak, y, P, al, am, an, ao, Q, z, ap, bc i
	var aq, A, c, R, bd, S, ar, t, as, g, C, T, at, D, E, U i
	var be, n, au, V, W, av, X, Y, aw, bf, ax, ay, az, aA, F, Z i
	var bg, aa, aB, aC, aD, aE, bh, aF, aG, d, bi, w, f, k, aH, x i
	var bj, aI, o, q, aJ, aK, aL, aM, aN, aO, r, s, aP, aQ, aR, ab i
	var aS, ac, ad, bk, aT, aU, bl, ae, bm, l, aV, bn, G, aW, bo, e i
	var bp, af, aX, aY, aZ, a0, bq, a1, a2, br, bs, bt, bu, bv, a3, K i
	var ag, ah, L, N, ai, bw, a4, bx, by, a5, a6, a7, a8 i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN j
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
	a9 = *I(p.Add(a, v(u(l1))+16))
	ba = *I(p.Add(a, v(u(l1))+12))
	if u(a9) < u(ba) {
		y = 1
		goto e
	}
	aj = *I(p.Add(a, v(u(l1))+180))
	if aj != 0 {
		goto k
	}
	y = 0
e:
	P = 2
	al = y*40 + O<<(uint(P)%32) + 14722432
	am = O + -3
	if u(P) < u(am) {
		goto l
	}
	an = y*12 + am<<(uint(P)%32) + 14722592
m:
	if l4 != 1 {
		goto n
	}
	ao = an
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if 6 < u(O) {
		goto p
	}
	z = l5 + l6
	if l6 == 0 {
		e = l5
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(bc) <= u(ap) {
		e = l5
		goto a
	}
	aq = *I(p.Add(a, v(u(l1))+200))
	A = z + -32
	c = l5
	R = ap
q:
	bd = *I(p.Add(a, u(l0)))
	S = bd + R*12
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	t = z - c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	g = *I(p.Add(a, v(u(S))+4))
	if u(t) < u(as+g) {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = R + 1
	F = ar
	Z = as
s:
	if F == 0 {
		e = c
		goto a
	}
	bg = *I(p.Add(a, v(u(l1))+4))
	aa = c - bg
	aB = *I(p.Add(a, v(u(l1))+28))
	if u(aa) <= u(aB+1024) {
		goto t
	}
	aC = aa - aB + -1024
	aD = 512
	if u(aC) < u(aD) {
		goto u
	}
	aE = aD
v:
	*I(p.Add(a, v(u(l1))+28)) = aa - aE
t:
	bh = *I(p.Add(a, v(u(l1))+208))
	switch bh + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
f:
	d = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l3, c, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*I(p.Add(a, u(l3))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+4)), 0, 8))) = bz
	w = c + g
	f = w - d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if u(A) < u(w) {
		goto y
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aH = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(f+aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+aH)), 0, 8))) = bB
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = bA
	x = *I(p.Add(a, v(u(l2))+12))
	if 16 < u(d) {
		goto z
	}
	*I(p.Add(a, v(u(l2))+12)) = x + d
	bj = *I(p.Add(a, v(u(l2))+4))
	l = bj
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = F + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))) = h(d)
	aV = Z + -3
	if u(aV) < 65536 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = 2
	bn = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = (l - bn) >> 3
A:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 2))) = h(aV)
	*I(p.Add(a, v(u(l2))+4)) = l + 8
	G = w + Z
	aW = *I(p.Add(a, v(u(l0))+4))
	bo = *I(p.Add(a, v(u(l0))+12))
	if u(bo) <= u(aW) {
		e = G
		goto a
	}
	if u(G) < u(z) {
		c = G
		R = aW
		goto q
	}
	e = G
a:
	bp = *I(p.Add(a, v(u(l1))+4))
	af = e - bp
	aX = *I(p.Add(a, v(u(l1))+28))
	if u(af) <= u(aX+1024) {
		goto B
	}
	aY = af - aX + -1024
	aZ = 512
	if u(aY) < u(aZ) {
		goto C
	}
	a0 = aZ
D:
	*I(p.Add(a, v(u(l1))+28)) = af - a0
B:
	bq = *I(p.Add(a, v(u(l1))+208))
	switch bq + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
h:
	br = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l3, e, z-e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	return br
k:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 108, 4)))
	if bb != 0 {
		goto G
	}
	ak = 2
H:
	y = ak
	goto e
G:
	ak = 3
	goto H
l:
	an = al
	goto m
n:
	ao = al
	goto o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4))) = l0
	bt = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l3, l5, l6)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a3 = bv + l6
	if a3 == 0 {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(ag) < u(K) {
		goto I
	}
	ah = ag
J:
	L = K
	N = a3
	ai = K*12 + 8
K:
	if ah != L {
		goto L
	}
	a6 = ah
M:
	if a6 != ag {
		goto N
	}
i:
	*I(p.Add(a, v(u(l0))+8)) = 0
N:
	return bt
r:
	if t == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, v(u(l0))+12))
	if u(T) < u(C) {
		goto O
	}
	at = T
P:
	D = t
	E = C
	U = C*12 + 16
Q:
	if at == E {
		goto b
	}
	be = *I(p.Add(a, u(l0)))
	n = be + U
	au = n + -12
	V = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if u(V) < u(D) {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4))) = V - D
j:
	if u(t) <= u(g) {
		e = c
		goto a
	}
	az = t - g
	if u(az) < u(aq) {
		goto S
	}
	aA = ar
T:
	F = aA
	Z = az
	goto s
b:
	goto j
O:
	at = C
	goto P
R:
	*I(p.Add(a, u(au))) = 0
	W = D - V
	av = n + -8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if u(X) <= u(W) {
		goto U
	}
	Y = X - W
	*I(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 4))) = Y
	if u(aq) <= u(Y) {
		goto b
	}
	aw = E + 1
	if u(T) <= u(aw) {
		goto V
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = bf + Y
V:
	*I(p.Add(a, v(u(l0))+4)) = aw
	goto j
U:
	*I(p.Add(a, u(av))) = 0
	ax = E + 1
	*I(p.Add(a, v(u(l0))+4)) = ax
	ay = W - X
	if ay != 0 {
		D = ay
		E = ax
		U = U + 12
		goto Q
	}
	goto b
S:
	aA = 0
	goto T
u:
	aE = aC
	goto v
x:
	aG = 0
	Fn65826(m, l1, c, aG, aG)
	a = m.M
	goto f
w:
	aF = 0
	Fn65831(m, l1, c, aF, aF)
	a = m.M
	goto f
d:
	return 0
c:
	bl = *I(p.Add(a, v(u(l2))+12))
	*I(p.Add(a, v(u(l2))+12)) = bl + d
	ae = *I(p.Add(a, v(u(l2))+4))
	if u(d) < 65536 {
		l = ae
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = 1
	bm = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = (ae - bm) >> 3
	l = ae
	goto g
y:
	if u(A) < u(f) {
		ab = f
		aS = k
		goto W
	}
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aM = 8
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(f+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+aM)), 0, 8))) = bJ
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = bI
	aN = A - f
	aO = k + aN
	if aN < 17 {
		goto X
	}
	r = k + 16
	s = c + (g - d) + 32
Y:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(s+-16)), 0, 8)))
	aP = 8
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+aP)), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bK
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(s+aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8))) = bN
	*J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8))) = bM
	aQ = 32
	aR = r + aQ
	if u(aR) < u(aO) {
		r = aR
		s = s + aQ
		goto Y
	}
X:
	ab = A
	aS = aO
W:
	if u(w) <= u(ab) {
		goto c
	}
	ac = ab
	ad = aS
Z:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(bk)
	aT = 1
	aU = ac + aT
	if aU != w {
		ac = aU
		ad = ad + aT
		goto Z
	}
	goto c
z:
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = 24
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(f+aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+aI)), 0, 8))) = bD
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = bC
	if d < 33 {
		goto c
	}
	o = x + 32
	q = c + (g - d) + 48
aa:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(q+-16)), 0, 8)))
	aJ = 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+aJ)), 0, 8))) = bF
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bE
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(q+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = bG
	aK = 32
	aL = o + aK
	if u(aL) < u(x+d) {
		o = aL
		q = q + aK
		goto aa
	}
	goto c
C:
	a0 = aY
	goto D
F:
	a2 = 0
	Fn65826(m, l1, e, a2, a2)
	a = m.M
	goto h
E:
	a1 = 0
	Fn65831(m, l1, e, a1, a1)
	a = m.M
	goto h
I:
	ah = K
	goto J
ab:
	a7 = L + 1
	*I(p.Add(a, v(u(l0))+4)) = a7
	a8 = N - a5
	if a8 != 0 {
		L = a7
		N = a8
		ai = ai + 12
		goto K
	}
	goto i
L:
	bw = *I(p.Add(a, u(l0)))
	a4 = bw + ai
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(a4+-4)), 0, 4)))
	a5 = bx + by
	if u(a5) <= u(N) {
		goto ab
	}
	*I(p.Add(a, v(u(l0))+8)) = N
	a6 = L
	goto M
}
func Fn66544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, aP, aQ, q, aR, R, r, s, S, t, aS, T, w, x, U, V i
	var aT, W, aU, aV, X, Y, Z, y, aa, z, aW, ab, A, C, ac, ad i
	var aX, ae, aY, aZ, af, ag, c, f, a0, D, E, ah, ai, aj, a1, ak i
	var a2, a3, al, F, G, am, g, J, an, ao, K, ap, L, aq, N, ar i
	var as, a4, at, a5, a6, au, av, l, d, a7, O, P, aw, ax, ay, a8 i
	var az, a9, ba, aA, aB, aC, n, e, aD, aE, aF, bb, aG, o, Q, aH i
	var aI, aJ, aK, bc, aL, bd, be, aM, bf, aN i
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5792, 4)))
	if aO != 0 {
		goto b
	}
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5816, 2))))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	aG = aP
	o = aQ
c:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 1026, 2))))
	aH = i(*H(p.Add(a, v(u(l1))+1024)))
	aI = i(j(aG) | j(aH<<(uint(o)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(aI)
	if o <= 16-Q {
		goto d
	}
	aJ = *I(p.Add(a, v(u(l0))+20))
	aK = 1
	*I(p.Add(a, v(u(l0))+20)) = aJ + aK
	bc = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+bc)), 0, 1))) = b(aI)
	aL = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aL + aK
	bd = *I(p.Add(a, v(u(l0))+8))
	be = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL+bd)), 0, 1))) = b(be)
	aM = *I(p.Add(a, v(u(l0))+v(k[35])))
	bf = i(u(aH) >> (uint(16-aM) % 32))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(bf)
	aN = Q + aM + -16
e:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = aN
	return
b:
	q = 0
f:
	aR = *I(p.Add(a, v(u(l0))+v(k[32])))
	R = aR + q
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+2)), 0, 1))))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if s != 0 {
		goto g
	}
	S = l1 + r<<2
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 2))))
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5816, 2))))
	T = i(*H(p.Add(a, u(S))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	x = i(j(aS) | j(T<<(uint(w)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(x)
	if w <= 16-t {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+20))
	V = 1
	*I(p.Add(a, v(u(l0))+20)) = U + V
	aT = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(U+aT)), 0, 1))) = b(x)
	W = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = W + V
	aU = *I(p.Add(a, v(u(l0))+8))
	aV = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W+aU)), 0, 1))) = b(aV)
	X = *I(p.Add(a, v(u(l0))+v(k[35])))
	Y = i(u(T) >> (uint(16-X) % 32))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(Y)
	n = Y
	e = t + X + -16
a:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = e
	aD = n
	aE = e
i:
	aF = q + 3
	bb = *I(p.Add(a, v(u(l0))+v(k[38])))
	if u(aF) < u(bb) {
		q = aF
		goto f
	}
	aG = aD
	o = aE
	goto c
g:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 14744864, 1))))
	y = Z << 2
	aa = l1 + y
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 1030, 2))))
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5816, 2))))
	ab = i(*H(p.Add(a, v(u(aa))+1028)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	C = i(j(aW) | j(ab<<(uint(A)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(C)
	if A <= 16-z {
		goto j
	}
	ac = *I(p.Add(a, v(u(l0))+20))
	ad = 1
	*I(p.Add(a, v(u(l0))+20)) = ac + ad
	aX = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aX)), 0, 1))) = b(C)
	ae = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = ae + ad
	aY = *I(p.Add(a, v(u(l0))+8))
	aZ = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+aY)), 0, 1))) = b(aZ)
	af = *I(p.Add(a, v(u(l0))+v(k[35])))
	ag = i(u(ab) >> (uint(16-af) % 32))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(ag)
	c = z + af + -16
	f = ag
k:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = c
	if 4294967276 <= u(Z+-28) {
		goto l
	}
	am = f
	g = c
m:
	J = s + -1
	if u(s) < 257 {
		goto n
	}
	an = i(u(J)>>7) + 256
o:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 14744352, 1))))
	K = ao << 2
	ap = l2 + K
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 2, 2))))
	aq = i(*H(p.Add(a, u(ap))))
	N = i(j(am) | j(aq<<(uint(g)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(N)
	if g <= 16-L {
		goto p
	}
	ar = *I(p.Add(a, v(u(l0))+20))
	as = 1
	*I(p.Add(a, v(u(l0))+20)) = ar + as
	a4 = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+a4)), 0, 1))) = b(N)
	at = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = at + as
	a5 = *I(p.Add(a, v(u(l0))+8))
	a6 = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at+a5)), 0, 1))) = b(a6)
	au = *I(p.Add(a, v(u(l0))+v(k[35])))
	av = i(u(aq) >> (uint(16-au) % 32))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(av)
	l = av
	d = L + au + -16
q:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = d
	if u(ao) < 4 {
		aD = l
		aE = d
		goto i
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 14746960, 4)))
	O = J - a7
	P = *I(p.Add(a, v(u(K))+v(k[37])))
	if d <= 16-P {
		goto r
	}
	aw = i(j(l) | j(O<<(uint(d)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(aw)
	ax = *I(p.Add(a, v(u(l0))+20))
	ay = 1
	*I(p.Add(a, v(u(l0))+20)) = ax + ay
	a8 = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+a8)), 0, 1))) = b(aw)
	az = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = az + ay
	a9 = *I(p.Add(a, v(u(l0))+8))
	ba = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az+a9)), 0, 1))) = b(ba)
	aA = *I(p.Add(a, v(u(l0))+v(k[35])))
	aB = i(u(O&65535) >> (uint(16-aA) % 32))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(aB)
	n = aB
	e = P + aA + -16
	goto a
h:
	n = x
	e = w + t
	goto a
j:
	c = A + z
	f = C
	goto k
l:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 14746832, 4)))
	D = r - a0
	E = *I(p.Add(a, v(u(y))+v(k[36])))
	if c <= 16-E {
		goto s
	}
	ah = i(j(f) | j(D<<(uint(c)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(ah)
	ai = *I(p.Add(a, v(u(l0))+20))
	aj = 1
	*I(p.Add(a, v(u(l0))+20)) = ai + aj
	a1 = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+a1)), 0, 1))) = b(ah)
	ak = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = ak + aj
	a2 = *I(p.Add(a, v(u(l0))+8))
	a3 = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+a2)), 0, 1))) = b(a3)
	al = *I(p.Add(a, v(u(l0))+v(k[35])))
	F = i(u(D&65535) >> (uint(16-al) % 32))
	G = E + al + -16
t:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = G
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(F)
	am = F
	g = G
	goto m
s:
	F = i(j(f) | j(D<<(uint(c)%32)))
	G = E + c
	goto t
n:
	an = J
	goto o
p:
	l = N
	d = g + L
	goto q
r:
	aC = i(j(l) | j(O<<(uint(d)%32)))
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(aC)
	n = aC
	e = P + d
	goto a
d:
	aN = o + Q
	goto e
}
